//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp10 ·gcasmH10
#define Hp18 ·gcasmH18
#define Hp20 ·gcasmH20
#define Hp233 ·gcasmH233
#define Hp277 ·gcasmH277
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
#define G R4
#define H R1
#define I ADD
#define J R3
#define K R2
#define L R5
#define M CALL
#define N R6
#define O CBNZW
#define P CMPW
#define Q R30
#define R RET
#define S JMP
#define T CBZW
#define U R10
#define V STPW
#define W SUB
#define X R7
#define Y R11
#define Z R12
#define c MOVBU
#define d R13
#define f R8
#define g ZR
#define j R14
#define k R9
#define l EOR
#define n AND
#define q MOVB
#define r BNE
#define s R15
#define t R26
#define u UBFX
#define v MOVHU
#define w LDP
#define y R17
#define z R16
#define AA FMOVD
#define AB CSEL
#define AC CMP
#define AD R25
#define AE BEQ
#define AF EXTRW
#define AG ORR
#define AH BHS
#define AI R27
#define AJ CSET
#define AK HINT
#define AL R20
#define AM R21
#define AN R23
#define AO RORW
#define AP R19
#define AQ R22
#define AR CMNW
#define AS WORD
#define AT BGE
#define AU BHI
#define AV MOVH
#define AW BLO
#define AY LSL
#define AZ TBZ
#define Aa R24
#define Ac TBNZ
#define Ad TSTW
#define Af BGT
#define Ag BLS
#define Ah FCMPD
#define Aj MADDW
#define Ak BLE
#define Al MULW
#define Am FMULD
#define An LSR
#define Aq UBFIZ
#define Ar MUL
#define As SCVTFWD
#define At FSTPD
#define Au SCVTFD
#define Av SBFX
#define Aw BLT
#define Ay MVN
#define Az MSUBW
#define BA SDIVW
#define BB VUADDLV
#define BC FCVTZSDW
#define BD FADDD
TEXT ·Fn1002(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;P$4,H;AE	a1;O	K,a0;C$9025821,H;C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn13880(SB)
C	m+0(FP),J
A	40(J),J;O	J,a2
R(Q)
a0:C	K,H;C$9025821,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn11511(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2
R(Q)
a1:C	32(F),L;C	·_consts+128(SB),N;A(L)(N),H;C	g,K;C$8698736,J;C	g,G;C F,8a;A H,16a;C K,24a;V(J,G),32a;M ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),L;T	L,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn10038(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;I$12,H,L;D	L,L;A(J)(L),L;C	·_consts+760(SB),N;A(J)(N),N;I	N<<2,L,L;I$132,L,L;D	L,L;A(J)(G),G;A(J)(L),L;O	L,a0;C	·_consts+768(SB),L;c(J)(L),L;AZ$0,L,a0
A	H,l0+8(FP)
A	G,68a;C F,8a;A H,16a;M ·gcasmFwdFn10036(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J
A	l0+8(FP),H
A	68a,G;a0:I$24,G,G;D	G,G;c(J)(G),J;C	H,K;C	J,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn9916(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:
A F,r0+16(FP)
R(Q)

TEXT ·Fn10136(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+720(SB),L;c(G)(L),L;AZ$0,L,a1;C	·_consts+776(SB),L;c(G)(L),L;O	L,a0;C$8,H;C$9033822,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·Fn13870(SB)
C	m+0(FP),G
A	40(G),L;O	L,a2;C	32(G),G;a0:C	·_consts+776(SB),F;q	g,(G)(F)
R(Q)
a1:C$2,H;C$9572076,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·Fn13870(SB)
C	m+0(FP),G
A	40(G),G;T	G,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn10161(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+720(SB),L;c(G)(L),L;AZ$0,L,a0;C	·_consts+784(SB),F;A(G)(F),F;I$4,F,F;D	F,F;A(G)(F),F;W$1,F,F;D	F,F;S	a1;a0:
C	F,m+0(FP)
A	K,l1+12(FP)
C$2,H;C$9572076,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·Fn13870(SB)
C	m+0(FP),G
A	40(G),L;O	L,a2;C	32(G),G
A	l1+12(FP),K
C	g,F;a1:I$8,K,H;D	H,H;C$4,J;A	J,(G)(H);D	K,H;C	F,(G)(H)
R(Q)
a2:
R(Q)

TEXT ·Fn10194(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;C$12,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,80a
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn10209(SB);A 32a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),J;A	80a,H;D	H,G;A	F,(J)(G);T	F,a0;I$4,H,G;D	G,G;C$16,L;A	L,(J)(G);C	K,F;C$20,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,84a
C	m+0(FP),K
C	32(K),J;I$16,F,G;D	G,G;A	g,(J)(G);I$8,F,G;D	G,G;A	g,(J)(G);I$4,F,G;D	G,G;C$7770,L;A	L,(J)(G);I$12,F,G;D	G,G;C$64,L;A	L,(J)(G);C	K,F;C$256,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;A	84a,G;D	G,L;A	F,(J)(L);C$64,H;S	a3;a0:C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);C	g,F
A F,r0+24(FP)
R(Q)
a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:W$1,L,H;I$4,G,F;a3:A	H,72a;A	F,76a;C	K,F;C$7674,H;C F,8a;A H,16a;M ·gcasmFwdFn9921(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;A	76a,G;D	G,L;A	F,(J)(L);A	72a,L;P$1,L;r	a2;A	80a,F;I$8,F,H;D	H,H;A	84a,K;A	K,(J)(H)
A F,r0+24(FP)
R(Q)

TEXT ·Fn10195(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;C$12,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,80a
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn10209(SB);A 32a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),J;A	80a,H;D	H,G;A	F,(J)(G);T	F,a0;I$4,H,G;D	G,G;C$32,L;A	L,(J)(G);C	K,F;C$20,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,84a
C	m+0(FP),K
C	32(K),J;I$16,F,G;D	G,G;A	g,(J)(G);I$8,F,G;D	G,G;A	g,(J)(G);I$4,F,G;D	G,G;C$7770,L;A	L,(J)(G);I$12,F,G;D	G,G;C$64,L;A	L,(J)(G);C	K,F;C$256,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;A	84a,G;D	G,L;A	F,(J)(L);C$64,H;S	a3;a0:C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);C	g,F
A F,r0+24(FP)
R(Q)
a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:W$1,L,H;I$4,G,F;a3:A	H,72a;A	F,76a;C	K,F;C$7674,H;C F,8a;A H,16a;M ·gcasmFwdFn9921(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;A	76a,G;D	G,L;A	F,(J)(L);A	72a,L;P$1,L;r	a2;A	80a,F;I$8,F,H;D	H,H;A	84a,K;A	K,(J)(H)
A F,r0+24(FP)
R(Q)

TEXT ·Fn10221(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$24,H,J;D	J,J;C	J,80a;A(K)(J),J;I$16,H,G;D	G,G;A(K)(G),K;Ay	K,K;u$30,K,$1,K;W	K,J,K;AY$4,K,K;I$336,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a3;A	F,76a;C	F,H;C$288,J;C	K,F;C	g,K;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,G;I$288,G,H;A	H,72a
C	m+0(FP),F
A	l0+8(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),L;O	L,a3;C	32(G),H;A	76a,K;I$312,K,J;D	J,J;A	g,(H)(J);C	80a,J;A(H)(J),J;T	J,a4
A	l0+8(FP),G
I$19,G,L;D	L,L;c(H)(L),L;AZ$1,L,a0;I$216,G,L;D	L,L;A(H)(L),L;O	L,a1;a0:I$32,G,L;S	a2;a1:C	·_consts(SB),N;A(H)(N),N;I	L,N,N;D	N,N;A(H)(N),L;a2:D	L,L;A(H)(L),L;D	G,G;c(H)(G),G;I$320,K,K;I	J<<4,L,N;P$1,G;r	ab;n$3,J,G;O	G,a9;S	a5;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:A	72a,F
A F,r0+16(FP)
R(Q)
a5:W$1,J,J;n$268435455,J,J;P$3,J;AH	a7;S	a4;a6:I$64,K,K;C	J,L;a7:I$8,L,J;D	J,J;C(H)(J),J;I$8,K,G;D	G,G;C	J,(H)(G);D	L,J;C(H)(J),J;D	K,G;C	J,(H)(G);I$24,L,J;D	J,J;C(H)(J),J;I$24,K,G;D	G,G;C	J,(H)(G);I$16,L,J;D	J,J;C(H)(J),J;I$16,K,G;D	G,G;C	J,(H)(G);I$40,L,J;D	J,J;C(H)(J),J;I$40,K,G;D	G,G;C	J,(H)(G);I$32,L,J;D	J,J;C(H)(J),J;I$32,K,G;D	G,G;C	J,(H)(G);I$48,L,J;D	J,J;C(H)(J),J;I$48,K,G;D	G,G;C	J,(H)(G);I$56,L,J;D	J,J;C(H)(J),J;I$56,K,G;D	G,G;C	J,(H)(G);I$64,L,J;P	J,N;r	a6;S	a4;a8:W$1,G,G;a9:I$8,L,X;D	X,X;C(H)(X),X;I$8,K,f;D	f,f;C	X,(H)(f);D	L,X;C(H)(X),X;D	K,f;C	X,(H)(f);I$16,K,K;I$16,L,L;P$1,G;r	a8;S	a5;aa:I$16,K,K;C	J,L;ab:I$4,L,J;D	J,J;A(H)(J),J;D	L,G;A(H)(G),G;I$8,L,X;D	X,X;A(H)(X),X;I$8,K,f;D	f,f;A	X,(H)(f);I$4,K,f;D	f,f;A	J,(H)(f);D	K,J;A	G,(H)(J);Ad$65280,X;AE	ac;D	G,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);ac:I$12,L,J;D	J,J;A(H)(J),J;I$12,K,G;D	G,G;A	J,(H)(G);I$16,L,J;P	J,N;r	aa;S	a4

TEXT ·Fn10268(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;I$12,H,N;D	N,N;C	N,64a;A(L)(N),H;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn15253(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a5;O	F,a4;C	32(L),H;C	64a,K;A(H)(K),K;T	K,a1;I$388,K,J;D	J,J;A(H)(J),J;T	J,a0;I$384,K,K;S	a2;a0:C	g,K;S	a2;a1:C	g,K;a2:O	K,a3;C$1,F
A F,r0+24(FP)
R(Q)
a3:I$12,K,K;D	K,K;A(H)(K),H;P$2,H;AJ	LO,F
A F,r0+24(FP)
R(Q)
a4:C	g,F
A F,r0+24(FP)
R(Q)
a5:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn1035(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;C	·_consts+136(SB),J;D	K,K;u$1,H,$31,G;C$2748779070,L;Ar	L,G,G;I	G>>37,J,L;D	L,L;c(F)(L),L;AG	L<<4,L,L;C$3855,N;n	N,L,L;An$37,G,G;C$100,X;Az	G,H,X,H;I	J,H,H;D	H,H;c(F)(H),H;AG	H<<4,H,H;n	N,H,H;AG	H<<16,L,H;A	H,(F)(K)
R(Q)

TEXT ·Fn10435(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;W$28,H,N;D	N,N;A(L)(N),N;T	N,a2
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
I$8,K,X;D	X,X;C(L)(X),f;CBNZ	f,a0;A	N,80a;C	X,96a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),L;C	96a,K;C(L)(K),f
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	80a,N;a0:I$16,N,X;D	X,X;A(L)(X),X;I$12,N,N;D	N,N;A(L)(N),N;AG	f,N,N;I	N<<2,X,N;D	N,N;A(L)(N),N;AR$1,N;AE	a1;I	X,N,N;I$24,N,k;D	k,k;A(L)(k),k;P	k,K;AE	a4;A	X,76a;C	f,88a;S	a6;a1:C	g,N;S	a4;a2:C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn13568(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a3;C	g,F
A F,r0+24(FP)
R(Q)
a3:
A F,r0+24(FP)
R(Q)
a4:T	N,a2;T	G,a5;I$8,G,H;D	H,H;A	g,(L)(H);D	G,H;C	g,(L)(H);a5:C	g,F
A F,r0+24(FP)
R(Q)
a6:I$16,N,U;D	U,U;C(L)(U),U;AC	U,f;r	a7;T	k,a7;I$16,k,U;D	U,U;A(L)(U),U;I$16,K,Y;D	Y,Y;A(L)(Y),Y;P	U,Y;r	a7;A	N,84a;I$20,k,H;I$20,K,K;C	U,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),G
C	32(G),L;T	F,a9;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	84a,N;A	76a,X;C	88a,f;a7:I$12,N,N;D	N,N;A(L)(N),N;AR$1,N;AE	a8;I	X,N,N;I$24,N,k;D	k,k;A(L)(k),k;P	k,K;r	a6;S	a4;a8:C	g,N;S	a4;a9:C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	84a,N;S	a4

TEXT ·Fn10472(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;A	80(F),N;A	N,100a;W$16,N,G;A	G,80(F);I$28,H,X;D	X,X;A(L)(X),X;T	X,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),K;T	K,a3;S	a1;a0:I$16,H,N;D	N,N;A(L)(N),N;I$16,N,N;D	N,N;A(L)(N),N;I$4,N,N;D	N,N;A(L)(N),N;D	G,X;A	N,(L)(X);C	g,H;C	g,K;C$8503261,J;C F,8a;A H,16a;C K,24a;V(J,G),32a;M ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),N;T	N,a2;a1:
R(Q)
a2:C	L,H;a3:A	100a,F;A	F,80(H)
R(Q)

TEXT ·Fn10474(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;I$28,H,J;D	J,J;A(K)(J),J;O	J,a2;I$16,H,J;D	J,J;A(K)(J),J;W$32,J,G;D	G,G;A(K)(G),G;T	G,a0;D	G,G;A(K)(G),G;O	G,a1;a0:W$8,J,F;D	F,F;C	g,(K)(F)
R(Q)
a1:I$8,G,H;C F,8a;A H,16a;M ·gcasmFwdFn37396(SB)
R(Q)
a2:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a3
R(Q)
a3:
R(Q)

TEXT ·Fn10562(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),Z;I$8,H,d;D	d,d;A(Z)(d),d;I$136,H,j;D	j,j;I$88,H,s;D	s,s;I$788,H,z;D	z,z;I$864,H,y;D	y,y;A(Z)(y),y;I$180,y,y;D	y,y;I$72,d,AP;D	AP,AP;A(Z)(AP),AP;w	56(F),(AL,AM);A(Z)(j),X;A(Z)(s),f;A(Z)(z),k;A(Z)(y),U;AC	AM,AP;AH	a2;I	AP<<4,AL,Z;w(Z),(Z,t);C	Ty0(SB),j;AC	j,Z;r	a1
C	F,m+0(FP)
C(t),Z;I$700,H,N;C$1,K;C	g,J;C	g,G;C	K,L;C	H,Y;C	d,H;M(Z)
C	m+0(FP),Z
A	40(Z),Z;T	Z,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:
A F,r0+16(FP)
R(Q)
a1:C	Z,F;C	j,H;C	Ty1(SB),K;M	Tsig(SB);a2:C	AP,F;C	AM,H;M	Tbnd(SB);AK$0

TEXT ·Fn10564(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),Z;I$8,H,d;D	d,d;A(Z)(d),d;D	K,j;I$4,K,s;D	s,s;I$136,H,z;D	z,z;I$88,H,y;D	y,y;I$788,H,AP;D	AP,AP;I$864,H,AL;D	AL,AL;A(Z)(AL),AL;I$180,AL,AL;D	AL,AL;I$72,d,AM;D	AM,AM;A(Z)(AM),AM;w	56(F),(AQ,AN);A(Z)(j),j;A(Z)(s),G;A(Z)(z),X;A(Z)(y),f;A(Z)(AP),k;A(Z)(AL),U;AC	AN,AM;AH	a2;I	AM<<4,AQ,Z;w(Z),(Z,t);C	Ty0(SB),s;AC	s,Z;r	a1
C	F,m+0(FP)
C(t),Z;I$700,H,N;C$17,K;C	J,L;C	H,Y;C	d,H;C	j,J;M(Z)
C	m+0(FP),Z
A	40(Z),Z;T	Z,a0;C	g,F
A F,r0+24(FP)
R(Q)
a0:
A F,r0+24(FP)
R(Q)
a1:C	Z,F;C	s,H;C	Ty1(SB),K;M	Tsig(SB);a2:C	AM,F;C	AN,H;M	Tbnd(SB);AK$0

TEXT ·Fn10566(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),Z;I$8,H,d;D	d,d;A(Z)(d),d;D	K,j;I$4,K,s;D	s,s;I$136,H,z;D	z,z;I$88,H,y;D	y,y;I$788,H,AP;D	AP,AP;I$864,H,AL;D	AL,AL;A(Z)(AL),AL;I$180,AL,AL;D	AL,AL;I$72,d,AM;D	AM,AM;A(Z)(AM),AM;w	56(F),(AQ,AN);A(Z)(j),J;A(Z)(s),G;A(Z)(z),X;A(Z)(y),f;A(Z)(AP),k;A(Z)(AL),U;AC	AN,AM;AH	a2;I	AM<<4,AQ,Z;w(Z),(Z,t);C	Ty0(SB),j;AC	j,Z;r	a1
C	F,m+0(FP)
C(t),Z;I$700,H,N;C$22,K;C	g,L;C	H,Y;C	d,H;M(Z)
C	m+0(FP),Z
A	40(Z),Z;T	Z,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:
A F,r0+16(FP)
R(Q)
a1:C	Z,F;C	j,H;C	Ty1(SB),K;M	Tsig(SB);a2:C	AM,F;C	AN,H;M	Tbnd(SB);AK$0

TEXT ·Fn10567(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),Z;I$8,H,d;D	d,d;A(Z)(d),d;D	K,j;I$4,K,s;D	s,s;I$136,H,z;D	z,z;I$88,H,y;D	y,y;I$788,H,AP;D	AP,AP;I$864,H,AL;D	AL,AL;A(Z)(AL),AL;I$180,AL,AL;D	AL,AL;I$72,d,AM;D	AM,AM;A(Z)(AM),AM;w	56(F),(AQ,AN);A(Z)(j),J;A(Z)(s),G;A(Z)(z),X;A(Z)(y),f;A(Z)(AP),k;A(Z)(AL),U;AC	AN,AM;AH	a2;I	AM<<4,AQ,Z;w(Z),(Z,t);C	Ty0(SB),j;AC	j,Z;r	a1
C	F,m+0(FP)
C(t),Z;I$700,H,N;C$23,K;C	g,L;C	H,Y;C	d,H;M(Z)
C	m+0(FP),Z
A	40(Z),Z;T	Z,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:
A F,r0+16(FP)
R(Q)
a1:C	Z,F;C	j,H;C	Ty1(SB),K;M	Tsig(SB);a2:C	AM,F;C	AN,H;M	Tbnd(SB);AK$0

TEXT ·Fn10568(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),Z;I$8,H,d;D	d,d;A(Z)(d),d;D	K,j;I$4,K,s;D	s,s;I$136,H,z;D	z,z;I$88,H,y;D	y,y;I$788,H,AP;D	AP,AP;I$864,H,AL;D	AL,AL;A(Z)(AL),AL;I$180,AL,AL;D	AL,AL;I$72,d,AM;D	AM,AM;A(Z)(AM),AM;w	56(F),(AQ,AN);A(Z)(j),J;A(Z)(s),G;A(Z)(z),X;A(Z)(y),f;A(Z)(AP),k;A(Z)(AL),U;AC	AN,AM;AH	a2;I	AM<<4,AQ,Z;w(Z),(Z,t);C	Ty0(SB),j;AC	j,Z;r	a1
C	F,m+0(FP)
C(t),Z;I$700,H,N;C$28,K;C	g,L;C	H,Y;C	d,H;M(Z)
C	m+0(FP),Z
A	40(Z),Z;T	Z,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:
A F,r0+16(FP)
R(Q)
a1:C	Z,F;C	j,H;C	Ty1(SB),K;M	Tsig(SB);a2:C	AM,F;C	AN,H;M	Tbnd(SB);AK$0

TEXT ·Fn10570(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),Z;I$8,H,d;D	d,d;A(Z)(d),d;D	K,j;I$4,K,s;D	s,s;I$136,H,z;D	z,z;I$88,H,y;D	y,y;I$788,H,AP;D	AP,AP;I$864,H,AL;D	AL,AL;A(Z)(AL),AL;I$180,AL,AL;D	AL,AL;I$72,d,AM;D	AM,AM;A(Z)(AM),AM;w	56(F),(AQ,AN);A(Z)(j),J;A(Z)(s),G;A(Z)(z),X;A(Z)(y),f;A(Z)(AP),k;A(Z)(AL),U;AC	AN,AM;AH	a2;I	AM<<4,AQ,Z;w(Z),(Z,t);C	Ty0(SB),j;AC	j,Z;r	a1
C	F,m+0(FP)
C(t),Z;I$700,H,N;C$24,K;C	g,L;C	H,Y;C	d,H;M(Z)
C	m+0(FP),Z
A	40(Z),Z;T	Z,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:
A F,r0+16(FP)
R(Q)
a1:C	Z,F;C	j,H;C	Ty1(SB),K;M	Tsig(SB);a2:C	AM,F;C	AN,H;M	Tbnd(SB);AK$0

TEXT ·Fn10627(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),L;W$32,G,G;A	G,80(F);I$864,H,G;D	G,G;A(L)(G),G;I$12,G,G;D	G,G;A(L)(G),G;w	56(F),(L,N);P$0,K;C$9421284,X;C$9428113,f;AB	NE,X,f,K;AC	N,G;AH	a3;I	G<<4,L,G;w(G),(G,t);C	Ty2(SB),L;AC	L,G;r	a2
C	F,m+0(FP)
C(t),G;C$16,J;M(G)
C	m+0(FP),G
A	40(G),L;T	L,a1;C	g,F
A F,r0+16(FP)
R(Q)
a1:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
R(Q)
a2:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn10682(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$32,H,K;D	K,K;C(F)(K),K;C	·_consts+792(SB),J;C	K,(F)(J);I$24,H,K;D	K,K;C(F)(K),K;C	·_consts+800(SB),J;C	K,(F)(J);I$16,H,K;D	K,K;C(F)(K),K;C	·_consts+808(SB),J;C	K,(F)(J);I$8,H,K;D	K,K;C(F)(K),K;C	·_consts+816(SB),J;C	K,(F)(J);D	H,H;C(F)(H),H;C	·_consts+824(SB),K;C	H,(F)(K)
R(Q)

TEXT ·Fn10695(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),L;W$16,G,N;A	N,80(F);C	·_consts+832(SB),N;C(L)(N),N;W$4,G,X;D	X,X;A	N,(L)(X);I$8,H,N;D	N,N;A(L)(N),N;I$40,N,N;D	N,N;A(L)(N),L;w	56(F),(N,X);AC	X,L;AH	a3;I	L<<4,N,L;w(L),(L,t);C	Ty2(SB),N;AC	N,L;r	a2
C	F,m+0(FP)
A	G,36a;C(t),L;W$4,G,J;C$202,K;M(L)
C	m+0(FP),G
A	40(G),L;T	L,a1
R(Q)
a1:A	36a,F;A	F,80(G)
R(Q)
a2:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn10700(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;A	80(F),N;A	N,68a;W$16,N,X;A	X,80(F);D	K,X;C	X,80a;A(L)(X),X;W$4,N,f;D	f,f;C	f,72a;A	X,(L)(f);W$4,N,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn15023(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a1;O	F,a0;C	32(L),H;C	72a,K;A(H)(K),K;C	80a,J;A	K,(H)(J);a0:A	68a,H;A	H,80(L);P$0,F;AJ	NE,F
A F,r0+24(FP)
R(Q)
a1:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn10720(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;C	32(F),L;P$65536,G;AT	a0;M Hp18(SB);S	a7;a0:W$32,J,J;A	J,80(F);O	H,a1;C	F,K;S	a3;a1:D	H,J;A(L)(J),J;O	J,a2;C	F,K;S	a3;a2:C	·_consts+840(SB),J;A(L)(J),J;w	56(F),(G,L);AC	L,J;AH	a6;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),H;AC	H,J;r	a5
C	F,m+0(FP)
C(t),J;C	K,H;M(J)
C	m+0(FP),K
A	40(K),J;O	J,a4;a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:
R(Q)
a5:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AK$0;S	a7

TEXT ·Fn10763(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$12,H,L;D	L,L;A(G)(L),N;P	N,K;AU	a1;T	K,a0
A	H,l0+8(FP)
A	K,l1+12(FP)
C	G,80a;C	L,72a;D	H,L;A(G)(L),L;I$4,H,N;D	N,N;A(G)(N),G;I	G,L,G;C	J,H;C	K,J;C	G,K;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l0+8(FP),H
A	l1+12(FP),K
C	80a,G;C	72a,L;a0:I$4,H,F;D	F,F;A(G)(F),H;I	H,K,H;A	H,(G)(F);A(G)(L),F;W	K,F,F;A	F,(G)(L);a1:
R(Q)

TEXT ·Fn10782(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$20,H,J;D	J,J;A(G)(J),H;O	H,a1;C	g,H;S	a2;a1:I$4,H,J;D	J,J;A(G)(J),J;I$16,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn10783(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$20,H,J;D	J,J;A(G)(J),H;O	H,a1;C	g,H;S	a2;a1:I$4,H,J;D	J,J;A(G)(J),J;I$12,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a3;C	F,H;C	K,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn10784(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$20,H,J;D	J,J;A(G)(J),H;O	H,a1;C	g,H;S	a2;a1:I$4,H,J;D	J,J;A(G)(J),J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a3;C	F,H;C	K,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn10785(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$20,H,J;D	J,J;A(G)(J),H;O	H,a1;C	g,H;S	a2;a1:I$4,H,J;D	J,J;A(G)(J),J;I$4,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn10786(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$20,H,J;D	J,J;A(G)(J),H;O	H,a1;C	g,H;S	a2;a1:I$4,H,J;D	J,J;A(G)(J),J;I$8,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a3;C	F,H;C	K,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn10802(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	J,68a;W$16,J,G;A	G,80(F);T	K,a0;C$1,H;C$1312,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11492(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),H;S	a3;a0:C$1,H;C$1312,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a2;a1:
R(Q)
a2:C	32(J),H;a3:D	F,K;C$163,G;A	G,(H)(K)
A	l0+8(FP),K
D	K,K;A	F,(H)(K);A	68a,F;A	F,80(J)
R(Q)

TEXT ·Fn10826(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$8,H,K;D	K,K;C	g,(F)(K);I$48,H,J;D	J,J;A	g,(F)(J);I$40,H,J;D	J,J;C	g,(F)(J);I$32,H,J;D	J,J;C	g,(F)(J);I$24,H,J;D	J,J;C	g,(F)(J);I$16,H,J;D	J,J;C	g,(F)(J);D	H,H;C	g,(F)(H);C$27830332,H;A	H,(F)(K)
R(Q)

TEXT ·Fn10853(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$36,H,J;D	J,J;A(G)(J),H;T	H,a2;C	·_consts+840(SB),L;A(G)(L),G;w	56(F),(L,N);AC	N,G;AH	a5;I	G<<4,L,G;w(G),(G,t);C	Ty3(SB),L;AC	L,G;r	a4
C	F,m+0(FP)
C	J,32a;C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),F;C	32a,H;A	g,(F)(H);S	a3;a1:
R(Q)
a2:C	F,K;a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn10856(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$48,H,J;D	J,J;A(G)(J),H;T	H,a2;C	·_consts+840(SB),L;A(G)(L),G;w	56(F),(L,N);AC	N,G;AH	a5;I	G<<4,L,G;w(G),(G,t);C	Ty3(SB),L;AC	L,G;r	a4
C	F,m+0(FP)
C	J,32a;C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),F;C	32a,H;C	g,(F)(H);S	a3;a1:
R(Q)
a2:C	F,K;a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn10861(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$12,H,J;D	J,J;A(G)(J),H;T	H,a2;C	·_consts+840(SB),L;A(G)(L),G;w	56(F),(L,N);AC	N,G;AH	a5;I	G<<4,L,G;w(G),(G,t);C	Ty3(SB),L;AC	L,G;r	a4
C	F,m+0(FP)
C	J,32a;C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),F;C	32a,H;C	g,(F)(H);S	a3;a1:
R(Q)
a2:C	F,K;a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn10895(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),L;A	L,76a;W$16,L,N;A	N,80(F);W$4,L,N;D	N,N;A	K,(G)(N);W$8,L,G;C	K,J;C	H,K;C	G,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13849(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a0;C	32(G),J;A	76a,L;W$8,L,L;D	L,L;C	L,80a;A(J)(L),H;C	F,K;C	G,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn10962(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;A	F,72a;C	32(J),K;C	80a,G;A(K)(G),H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:A	76a,H;A	H,80(K);A	72a,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn10929(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
C	32(F),G;I$20,K,H;A	H,68a;I$16,K,L;D	L,L;A(G)(L),J;C	g,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn37982(SB);A 32a,F;T	F,a0;C$-1,F;S	a2;a0:
C	m+0(FP),F
A	68a,H;C$9836296,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37992(SB);A 24a,F
C	m+0(FP),J
C	32(J),J
A	l1+12(FP),G
I	F,G,L;I$20,L,L;D	L,N;c(J)(N),N;P$0,N;AB	NE,L,g,L;T	L,a1;C$-1,F;S	a2;a1:
A	l3+20(FP),H
A	l2+16(FP),K
I	K,H,H;D	H,H;P$0,G;A	68a,K;AB	NE,K,g,K;A	K,(J)(H);C	g,F;a2:
A F,r0+32(FP)
R(Q)

TEXT ·Fn10932(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
q(F),AI;P$1,N;r	a0;C	32(F),H;I$20,K,K;S	ae;a0:
C	F,m+0(FP)
A	K,l1+12(FP)
A	N,l5+28(FP)
C F,8a;M ·gcasmFwdFn12034(SB)
C	m+0(FP),F
C	32(F),H
A	l1+12(FP),K
I$20,K,K;S	a2;a1:C	J,K;a2:I$1,K,J;D	K,G;q(H)(G),G;n$255,G,L;P$32,L;r	a3;C	J,K;S	a2;a3:W$14,G,N;AR$6,N;AU	a1;P$43,L;r	a4;C$1,K;S	a5;a4:P$45,L;r	a6;C	g,K;a5:D	J,L;q(H)(L),G;S	a7;a6:C	K,J;C$1,K;a7:W$48,G,G;P$9,G;AU	a8;I$1,J,J;C	g,L;S	ac;a8:C	g,J;a9:C	·_consts+848(SB),G;C	g,L;W	J,L,L;P$0,K;AB	NE,L,J,K;C	K,(H)(G)
A	l5+28(FP),J
P$8,J;AE	aa;C	K,H;STP(F,H),8a;M ·gcasmFwdFn12033(SB);aa:C	g,F
A F,r0+32(FP)
R(Q)
ab:I$1,J,J;C	G,L;C	N,G;ac:I	L,L,L;I	L<<2,L,L;D	J,N;q(H)(N),N;W$48,N,N;D	G,G;W	G,L,G;P$10,N;AW	ab;C	G,J;S	a9;ad:C	J,K;ae:I$1,K,J;D	K,G;q(H)(G),G;n$255,G,L;P$32,L;r	af;C	J,K;S	ae;af:W$14,G,N;AR$6,N;AU	ad;P$43,L;r	ag;C$1,F;S	ah;ag:P$45,L;r	ai;C	g,F;ah:D	J,L;q(H)(L),G;S	aj;ai:C	K,J;C$1,F;aj:W$48,G,K;P$9,K;AU	ak;I$1,J,J;C	g,G;S	an;ak:C	g,K;al:C	·_consts+848(SB),J;C	g,G;W	K,G,G;P$0,F;AB	NE,G,K,K;C	K,(H)(J);C	g,F
A F,r0+32(FP)
R(Q)
am:I$1,J,J;C	K,G;C	L,K;an:I	G,G,G;I	G<<2,G,G;D	J,L;q(H)(L),L;W$48,L,L;D	K,K;W	K,G,K;P$10,L;AW	am;S	al

TEXT ·Fn10951(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	G,64a;W$16,G,G;A	G,68a;A	G,80(F);C$3,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn14043(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a0;C	32(G),L;A	68a,J;D	J,N;n$-5,F,X
A	l1+12(FP),f
P$0,f;C$4,K;AB	EQ,K,g,f;AG	f,X,X;A	X,(L)(N);C	G,F
A	l0+8(FP),H
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn14043(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:A	64a,H;A	H,80(G);AR$1,F;CSETM	EQ,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn10952(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;A	80(F),N;A	N,68a;W$16,N,G;A	G,80(F);W$12,N,X;D	X,X;A	H,(L)(X);D	G,X;C$1024,f;A	f,(L)(X);W$8,N,N;D	N,N;n$-1024,H,X;I$1024,X,X;A	X,(L)(N);C	g,H;C$2,K;C$9472097,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),N;T	N,a0
R(Q)
a0:A	68a,F;A	F,80(L)
R(Q)

TEXT ·Fn10961(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);C	·_consts+856(SB),J;A(G)(J),J;AZ$20,J,a1;C$28086996,J;S	a2;a1:C$27830616,J;a2:D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;T	G,a3
R(Q)
a3:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn10976(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
T	H,a0;C$112,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn10977(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a1;S	a2;a0:C$23672256,H;C$8496,J;C	K,G;C$112,L;C$22,K;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn10974(SB);A 40a,F
C	m+0(FP),N
A	40(N),X;O	X,a2;C	N,G;a1:A	F,100a;C	F,H;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn10975(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a2;T	F,a4;A	100a,F;T	F,a3;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn10958(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;T	K,a3;a2:
R(Q)
a3:
R(Q)
a4:
R(Q)

TEXT ·Fn10989(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;I$28,H,N;D	N,N;A(L)(N),N;O	N,a1
A	K,l1+12(FP)
C	·_consts+864(SB),N;A(L)(N),L;O	L,a0;C$8786758,H;C$8,K;C$8828662,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),N;O	N,a2;C	32(L),F
A	l1+12(FP),H
I$8,H,H;D	H,H;C$2,K;A	K,(F)(H)
R(Q)
a0:C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn10967(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a2;C	32(K),H
A	l1+12(FP),K
I$8,K,K;D	K,K;P$0,F;C$3,F;C$2,J;AB	NE,F,J,F;A	F,(H)(K)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn10990(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;I$28,H,N;D	N,N;A(L)(N),N;O	N,a1
A	K,l1+12(FP)
C	·_consts+864(SB),N;A(L)(N),L;O	L,a0;C$8786758,H;C$8,K;C$8890730,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),N;O	N,a2;C	32(L),F
A	l1+12(FP),H
I$8,H,H;D	H,H;C$2,K;A	K,(F)(H)
R(Q)
a0:C$16,H;C F,8a;A H,16a;M ·gcasmFwdFn10967(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a2;C	32(K),H
A	l1+12(FP),K
I$8,K,K;D	K,K;P$0,F;C$3,F;C$2,J;AB	NE,F,J,F;A	F,(H)(K)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn11002(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,H;D	H,H;A(J)(H),H;O	H,a2;C	·_consts+872(SB),F;A(J)(F),F;T	F,a0;I$16,F,F;D	F,F;A	g,(J)(F);a0:C	·_consts+880(SB),F;A(J)(F),F;T	F,a1;I$16,F,F;D	F,F;A	g,(J)(F);a1:I$8,K,F;D	F,F;C$3,H;A	H,(J)(F)
R(Q)
a2:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3
R(Q)
a3:
R(Q)

TEXT ·Fn11072(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),J;A	80(F),L;A	L,68a;W$16,L,N;A	N,80(F);W$12,L,X;D	X,X;A	K,(J)(X);D	N,X;A	H,(J)(X);W$8,L,L;D	L,L;C	g,(J)(L);l$1,G,H;C	N,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11073(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0
A	l2+16(FP),H
O	H,a2;A	F,64a;C	J,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:C	g,F
A F,r0+24(FP)
R(Q)
a1:A	64a,F;C	K,J;a2:A	68a,H;A	H,80(J)
A F,r0+24(FP)
R(Q)

TEXT ·Fn11079(SB),$80-12
E
C m+0(FP),F
C	32(F),J;C	·_consts+888(SB),G;A(J)(G),G;T	G,a0;w	56(F),(J,L);AC	L,G;AH	a5;I	G<<4,J,J;w(J),(J,t);C	Ty6(SB),H;AC	H,J;r	a4;C(t),H;M(H)
C	m+0(FP),H
A	40(H),H;O	H,a1
A F,r0+8(FP)
R(Q)
a0:C	·_consts+896(SB),G;A(J)(G),H;T	H,a3;C$28087280,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn14104(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a2;a1:C	g,F
A F,r0+8(FP)
R(Q)
a2:AR$1,F;C$28087280,H;AB	NE,H,g,F
A F,r0+8(FP)
R(Q)
a3:C	g,F
A F,r0+8(FP)
R(Q)
a4:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AK$0

TEXT ·Fn11086(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;A	80(F),N;A	N,68a;W$16,N,X;A	X,80(F);W$4,N,N;D	N,N;A	G,(L)(N);C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn11087(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a1
A	l1+12(FP),H
P	H,F;AW	a0;C	32(L),K
A	l0+8(FP),J
I	J,H,J;W$1,J,J;D	J,J;q	g,(K)(J);W$1,H,F;a0:A	68a,H;A	H,80(L)
A F,r0+24(FP)
R(Q)
a1:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn11096(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;Ac$6,J,a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
I$20,H,J;D	J,J;A(L)(J),J;D	J,J;A(L)(J),H;A	K,K;C F,8a;A H,16a;C K,24a;M ·gcasmFwdFn13327(SB);A 32a,F
C	m+0(FP),J
C	32(J),J;O	F,a0;C	g,H;S	a1;a0:D	F,H;A(J)(H),H;a1:O	H,a2
A	l0+8(FP),H
I$8,H,H;D	H,H;C$5,K;A	K,(J)(H);C$-1,F
A F,r0+24(FP)
R(Q)
a2:I$8,H,K;D	K,K
A	l3+20(FP),G
A	G,(J)(K);I$4,H,H;D	H,H
A	l2+16(FP),K
A	K,(J)(H);C	g,F
A F,r0+24(FP)
R(Q)
a3:I$8,H,H;D	H,H;C$11,K;A	K,(L)(H);C$-1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn1110(SB),$16-40
E
C m+0(FP),F
C l0+8(FP),H
C l1+16(FP),K
C l2+24(FP),J
W$15,H,G;CMN$14,G;AH	a0;C	g,H;S	a3;a0:W$14,K,G;CMN$13,G;AH	a1;C	g,H;S	a3;a1:W$31,J,G;CMN$30,G;AH	a2;C	g,H;S	a3;a2:AY$5,K,G;W	K<<1,G,K;C$1461,G;Ar	H,G,H;I	H>>2,K,H;I	J,H,H;C$2375444,K;I	H,K,H;a3:C	H,F
C F,r0+32(FP)
R(Q)

TEXT ·Fn11102(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;AR$1,H;AE	a5;C	32(F),J;C	·_consts+904(SB),G;c(J)(G),G;O	G,a0;C	g,F;S	a3;a0:C	·_consts+912(SB),G;A(J)(G),G;O	G,a1;C	g,F;S	a3;a1:C	·_consts+920(SB),G;A(J)(G),G;P	G,H;AE	a2;C	g,F;S	a3;a2:C	·_consts+928(SB),G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a7;I	J<<4,G,J;w(J),(J,t);C	Ty6(SB),H;AC	H,J;r	a6
C	F,m+0(FP)
C(t),H;M(H)
C	m+0(FP),H
A	40(H),H;O	H,a4;a3:
A F,r0+16(FP)
R(Q)
a4:C	g,F
A F,r0+16(FP)
R(Q)
a5:C$1,F
A F,r0+16(FP)
R(Q)
a6:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);AK$0

TEXT ·Fn11110(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,H,G;D	G,G;c(J)(G),G;A	K,L;Ac$2,G,a0;I$16,H,G;D	G,G;A(J)(G),G;I$12,H,N;D	N,N;A(J)(N),N;AG	K,N,K;I	K<<2,G,K;D	K,K;A(J)(K),K;AR$1,K;r	a8;C	g,K;S	a2;a0:I$20,H,G;D	G,G;D(J)(G),G;AC	L,G;Ag	a1;I$16,H,G;D	G,G;A(J)(G),G;I	K<<4,G,K;I$8,K,G;D	G,G;c(J)(G),G;O	G,a2;a1:C	g,K;a2:T	K,a7
C	F,m+0(FP)
A	H,l0+8(FP)
C	L,64a;D	K,K;I$56,H,G;D	G,G;c(J)(G),G;A(J)(K),K;P$1,G;r	a3;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
S	a4;a3:C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a5;a4:
A	l0+8(FP),H
C	64a,K;C F,8a;A H,16a;C K,24a;M ·gcasmFwdFn13312(SB);A 32a,F
C	m+0(FP),J
A	40(J),J;T	J,a6;a5:C	g,F
A F,r0+16(FP)
R(Q)
a6:P$0,F;AJ	EQ,F
A F,r0+16(FP)
R(Q)
a7:C	g,F
A F,r0+16(FP)
R(Q)
a8:I	G,K,K;I$16,K,N;D	N,N;C(J)(N),N;AC	N,L;r	a9;I$24,K,N;D	N,N;A(J)(N),N;T	N,a2;a9:I$12,K,K;D	K,K;A(J)(K),K;AR$1,K;r	a8;C	g,K;S	a2

TEXT ·Fn11149(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$4,H,L;D	L,L;A(G)(L),L;D	L,L;A(G)(L),G;T	G,a1
C	F,m+0(FP)
A	H,l0+8(FP)
C	L,64a;C	G,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn11211(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+24(FP)
R(Q)
a0:C	32(G),H
A	l0+8(FP),K
I$80,K,K;D	K,K;v(H)(K),J;C	64a,G;A(H)(G),G;I$80,G,G;D	G,G;v(H)(G),G;C$65527,L;n	L,J,J;n$8,G,G;AG	G,J,J;AV	J,(H)(K)
A F,r0+24(FP)
R(Q)
a1:C$-1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn11150(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),G;A	G,68a;D	G,L;A(J)(L),H;O	H,a0;C	g,H;S	a1;a0:P$0,K;C$3,J;C$7,G;AB	NE,J,G,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11206(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;A	68a,G;C	F,H;C	J,F;a1:A	H,64a;I$16,G,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),K;A	68a,H;I$32,H,J;D	J,J;A(K)(J),K;T	K,a2;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;A	68a,H;a2:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;T	K,a4;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:A	64a,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn11237(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;C	g,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn11236(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a3;O	F,a0;C	g,F;S	a4;a0:C	32(G),N;D	F,X;A(N)(X),X;O	X,a1;C	g,F;S	a4;a1:I$32,X,X;D	X,X;A(N)(X),N;O	N,a2;C	g,F;S	a4;a2:w	56(G),(X,f);AC	f,N;AH	a6;I	N<<4,X,N;w(N),(N,t);C	Ty7(SB),H;AC	H,N;r	a5;C(t),N;C	F,H
A	l0+8(FP),K
A	l1+12(FP),J
A	l3+20(FP),L
C	G,F
A	l2+16(FP),G
M(N)
C	m+0(FP),N
A	40(N),N;T	N,a4;a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:
A F,r0+24(FP)
R(Q)
a5:C	N,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);AK$0

TEXT ·Fn11242(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$116,H,G;D	G,G;A(J)(G),L;T	L,a0;I$20,L,L;D	L,L;A(J)(L),L;S	a1;a0:C	g,L;a1:T	K,a2;I$24,K,K;D	K,K;A(J)(K),K;D	K,N;A(J)(N),X;I$1,X,X;A	X,(J)(N);S	a3;a2:C	g,K;a3:A	K,(J)(G);T	L,a4
C	F,m+0(FP)
I$24,L,K;D	K,K;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn13499(SB)
C	m+0(FP),K
A	40(K),K;O	K,a5;a4:
R(Q)
a5:
R(Q)

TEXT ·Fn11372(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A	80(F),L;A	96(F),N;W	N,L,N;P$65536,N;AT	a0;M Hp18(SB);S	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
W$32,L,L;A	L,80(F);C	K,H;C	J,K;C	G,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn11851(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a1;C$-1,F;S	a3;a1:C	32(G),L;C	·_consts+936(SB),N
A	l1+12(FP),X
I	X<<2,N,N;D	N,N;A(L)(N),L;w	56(G),(N,X);AC	X,L;AH	a5;I	L<<4,N,L;w(L),(F,t);C	Ty2(SB),H;AC	H,F;r	a4;C(t),L;C	G,F
A	l0+8(FP),H
A	l2+16(FP),K
A	l3+20(FP),J
M(L)
C	m+0(FP),G
A	40(G),L;T	L,a3;a2:C	g,F
A F,r0+24(FP)
R(Q)
a3:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+24(FP)
R(Q)
a4:C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:S	a6

TEXT ·Fn1138(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$24,H,J;D	J,J;C	J,80a;A(K)(J),J;I$16,H,G;D	G,G;A(K)(G),K;Ay	K,K;u$30,K,$1,K;W	K,J,K;AY$4,K,K;I$552,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a3;A	F,76a;C	F,H;C$504,J;C	K,F;C	g,K;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,G;I$504,G,H;A	H,72a
C	m+0(FP),F
A	l0+8(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),L;O	L,a3;C	32(G),H;A	76a,K;I$528,K,J;D	J,J;A	g,(H)(J);C	80a,J;A(H)(J),J;T	J,a4
A	l0+8(FP),G
I$19,G,L;D	L,L;c(H)(L),L;AZ$1,L,a0;I$216,G,L;D	L,L;A(H)(L),L;O	L,a1;a0:I$32,G,L;S	a2;a1:C	·_consts(SB),N;A(H)(N),N;I	L,N,N;D	N,N;A(H)(N),L;a2:D	L,L;A(H)(L),L;D	G,G;c(H)(G),G;I$536,K,K;I	J<<4,L,N;P$1,G;r	ab;n$3,J,G;O	G,a9;S	a5;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:A	72a,F
A F,r0+16(FP)
R(Q)
a5:W$1,J,J;n$268435455,J,J;P$3,J;AH	a7;S	a4;a6:I$64,K,K;C	J,L;a7:I$8,L,J;D	J,J;C(H)(J),J;I$8,K,G;D	G,G;C	J,(H)(G);D	L,J;C(H)(J),J;D	K,G;C	J,(H)(G);I$24,L,J;D	J,J;C(H)(J),J;I$24,K,G;D	G,G;C	J,(H)(G);I$16,L,J;D	J,J;C(H)(J),J;I$16,K,G;D	G,G;C	J,(H)(G);I$40,L,J;D	J,J;C(H)(J),J;I$40,K,G;D	G,G;C	J,(H)(G);I$32,L,J;D	J,J;C(H)(J),J;I$32,K,G;D	G,G;C	J,(H)(G);I$48,L,J;D	J,J;C(H)(J),J;I$48,K,G;D	G,G;C	J,(H)(G);I$56,L,J;D	J,J;C(H)(J),J;I$56,K,G;D	G,G;C	J,(H)(G);I$64,L,J;P	J,N;r	a6;S	a4;a8:W$1,G,G;a9:I$8,L,X;D	X,X;C(H)(X),X;I$8,K,f;D	f,f;C	X,(H)(f);D	L,X;C(H)(X),X;D	K,f;C	X,(H)(f);I$16,K,K;I$16,L,L;P$1,G;r	a8;S	a5;aa:I$16,K,K;C	J,L;ab:I$4,L,J;D	J,J;A(H)(J),J;D	L,G;A(H)(G),G;I$8,L,X;D	X,X;A(H)(X),X;I$8,K,f;D	f,f;A	X,(H)(f);I$4,K,f;D	f,f;A	J,(H)(f);D	K,J;A	G,(H)(J);Ad$65280,X;AE	ac;D	G,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);ac:I$12,L,J;D	J,J;A(H)(J),J;I$12,K,G;D	G,G;A	J,(H)(G);I$16,L,J;P	J,N;r	aa;S	a4

TEXT ·Fn11506(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;A	80(F),L;W$16,L,N;A	N,80(F);C	·_consts+944(SB),X;A(G)(X),X;O	X,aj;I$8,J,X;D	X,X;c(G)(X),X;P$10,X;r	a0;D	J,f;A(G)(f),f;I$16,f,k;D	k,k;c(G)(k),X;I$8,f,J;a0:n$255,X,X;W$2,X,X;A	X,X;AC$17,X;AU	ag;C$·Fn11506_jt120(SB),f;D X,AI;C(f)(AI<<3),AI;S(AI);AS$0xD284385B;AS$0xF2A5FB9B;AS$0xF2DF6EDB;S a1;AS$0xD29DD0FB;AS$0xF2A5FDFB;AS$0xF2D0EEDB;S a2;AS$0xD29C87BB;AS$0xF2A5FD3B;AS$0xF2D26EDB;S a3;AS$0xD294F35B;AS$0xF2A5FCFB;AS$0xF2D1EEDB;S a4;AS$0xD287BFFB;AS$0xF2A5FF7B;AS$0xF2DF6EDB;S a5;AS$0xD2893B1B;AS$0xF2A5FF1B;AS$0xF2D16EDB;S a6;AS$0xD298B5DB;AS$0xF2A6A51B;AS$0xF2C54EDB;S a7;AS$0xD28FD83B;AS$0xF2A6A41B;AS$0xF2C64EDB;S a8;AS$0xD280B7DB;AS$0xF2A74D5B;AS$0xF2DB2EDB;S ad;AS$0xD286B19B;AS$0xF2A6A2FB;AS$0xF2D44EDB;S a9;AS$0xD28975FB;AS$0xF2A6A35B;AS$0xF2C4CEDB;S aa;AS$0xD291ACDB;AS$0xF2A6A7FB;AS$0xF2C54EDB;S ab;AS$0xD2837C3B;AS$0xF2A74DBB;AS$0xF2CBAEDB;S ac;AS$0xD283127B;AS$0xF2A74E7B;AS$0xF2C92EDB;S ae;AS$0xD286409B;AS$0xF2A74E1B;AS$0xF2DC2EDB;S af;a1:C$8905609,J;S	ah;a2:C$8879606,J;S	ah;a3:C$8482294,J;S	ah;a4:C$8524692,J;S	ah;a5:C$8850815,J;S	ah;a6:C$8423666,J;S	ah;a7:D	J,X;A(G)(X),X;I$16,X,X;D	X,X;A(G)(X),X;I$4,X,X;D	X,X;A(G)(X),X;I$20,X,X;C	X,J;S	ah;a8:C$8987399,J;S	ah;a9:C$8952984,J;S	ah;aa:C$8952703,J;S	ah;ab:C$9017202,J;S	ah;ac:C$9023364,J;S	ah;ad:M Hp18(SB);S	ak;ae:C$8787396,J;S	ah;af:C$8524527,J;S	ah;ag:C$8793884,J;ah:
C	F,m+0(FP)
A	L,68a;W$12,L,L;D	L,L;A	J,(G)(L);D	N,L;A	K,(G)(L);C$8754513,K;C	N,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn11510(SB)
C	m+0(FP),G
A	40(G),L;O	L,ai;C	G,F;A	68a,L;S	aj;ai:
R(Q)
aj:A	L,80(F)
R(Q)
ak:S	ak

TEXT ·Fn11507(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;A	80(F),L;W$16,L,N;A	N,80(F);C	·_consts+944(SB),X;A(G)(X),X;O	X,aj;I$8,J,X;D	X,X;c(G)(X),X;P$10,X;r	a0;D	J,f;A(G)(f),f;I$16,f,k;D	k,k;c(G)(k),X;I$8,f,J;a0:n$255,X,X;W$2,X,X;A	X,X;AC$17,X;AU	ag;C$·Fn11507_jt120(SB),f;D X,AI;C(f)(AI<<3),AI;S(AI);AS$0xD280F8BB;AS$0xF2B87E1B;AS$0xF2CB681B;S a1;AS$0xD284969B;AS$0xF2B87E7B;AS$0xF2DC681B;S a2;AS$0xD28E15DB;AS$0xF2B87F1B;AS$0xF2CCE81B;S a3;AS$0xD291B3BB;AS$0xF2B87F7B;AS$0xF2DDE81B;S a4;AS$0xD281679B;AS$0xF2B87A1B;AS$0xF2DAE81B;S a5;AS$0xD2842BFB;AS$0xF2B87A7B;AS$0xF2CB681B;S a6;AS$0xD284D63B;AS$0xF2BA3CDB;AS$0xF2DB881B;S a7;AS$0xD28D235B;AS$0xF2BA3DFB;AS$0xF2CD081B;S a8;AS$0xD2801FBB;AS$0xF2B9A03B;AS$0xF2D8281B;S ad;AS$0xD293747B;AS$0xF2BA3EFB;AS$0xF2CA881B;S a9;AS$0xD291899B;AS$0xF2BA3E9B;AS$0xF2DA881B;S aa;AS$0xD298FD3B;AS$0xF2BA3FBB;AS$0xF2CB881B;S ab;AS$0xD297B1DB;AS$0xF2B99FDB;AS$0xF2D7281B;S ac;AS$0xD2914F9B;AS$0xF2B99F1B;AS$0xF2D5A81B;S ae;AS$0xD29413FB;AS$0xF2B99F7B;AS$0xF2C6281B;S af;a1:C$8905609,J;S	ah;a2:C$8879606,J;S	ah;a3:C$8482294,J;S	ah;a4:C$8524692,J;S	ah;a5:C$8850815,J;S	ah;a6:C$8423666,J;S	ah;a7:D	J,X;A(G)(X),X;I$16,X,X;D	X,X;A(G)(X),X;I$4,X,X;D	X,X;A(G)(X),X;I$20,X,X;C	X,J;S	ah;a8:C$8987399,J;S	ah;a9:C$8952984,J;S	ah;aa:C$8952703,J;S	ah;ab:C$9017202,J;S	ah;ac:C$9023364,J;S	ah;ad:M Hp18(SB);S	ak;ae:C$8787396,J;S	ah;af:C$8524527,J;S	ah;ag:C$8793884,J;ah:
C	F,m+0(FP)
A	L,68a;W$12,L,L;D	L,L;A	J,(G)(L);D	N,L;A	K,(G)(L);C$8754309,K;C	N,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn11510(SB)
C	m+0(FP),G
A	40(G),L;O	L,ai;C	G,F;A	68a,L;S	aj;ai:
R(Q)
aj:A	L,80(F)
R(Q)
ak:S	ak

TEXT ·Fn11698(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;I$28,H,N;D	N,N;A(L)(N),N;P$1,N;AE	a0;C$1,H;C	H,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C$1,H;C	g,K;C	g,J;C	g,G;C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;O	N,a1
R(Q)
a0:w	·_consts+952(SB),(N,X);A(L)(N),N;I$16,H,f;D	f,f;A(L)(f),K;A(L)(X),X;I$92,X,X;D	X,X;A(L)(X),J;I$48,H,G;C	N,H;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn11630(SB)
C	m+0(FP),L
A	40(L),L;T	L,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn11813(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
q(F),AI;C$1,N;C	g,X;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;A X,40a;M ·gcasmFwdFn11794(SB)
C	m+0(FP),f
A	40(f),k;O	k,a1;C	32(f),F
A	l0+8(FP),H
D	H,H;A(F)(H),H;I$52,H,K;D	K,K;A(F)(K),J;AG$8388608,J,J;A	J,(F)(K);I$204,H,K;D	K,K;A(F)(K),K;O	K,a0;I$4,H,H;D	H,H;A(F)(H),K;AG$16,K,K;A	K,(F)(H);a0:
R(Q)
a1:
R(Q)

TEXT ·Fn11863(SB),$80-8
E
C m+0(FP),F
C	32(F),G;A	80(F),L;W$16,L,J;A	J,80(F);w	·_consts+968(SB),(L,N);A(G)(L),L;A(G)(N),N;W	N,L,X;D	J,f;P	L,N;AB	LO,X,g,L;A	L,(G)(f);C$64,H;C$8738367,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13872(SB)
C	m+0(FP),G
A	40(G),G;O	G,a0;M Hp18(SB);S	a1;a0:
R(Q)
a1:S	a1

TEXT ·Fn11929(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;A(K)(J),H;D	H,J;c(K)(J),J;P$1,J;r	a0;I$17,H,J;D	J,J;c(K)(J),J;T	J,a0;I$8,H,J;D	J,J;A(K)(J),G;D	G,G;A(K)(G),L;W$1,L,N;A	N,(K)(G);P$1,L;r	a0;A	H,52a;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn13802(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;A	52a,H;a0:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;T	K,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn12009(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$12,H,J;D	J,J;A(K)(J),J;D	J,G;c(K)(G),G;P$1,G;AE	a0;D	H,H;A(K)(H),H;I$24,H,G;D	G,G;c(K)(G),G;n$252,G,G;P$204,G;r	a0;C	·_consts+984(SB),G;A(K)(G),G;I$16,H,H;D	H,H;A(K)(H),H;I	H<<2,G,H;D	H,H;A(K)(H),J;a0:C	J,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn12052(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;A	80(F),N;A	N,68a;W$16,N,X;A	X,80(F);I$20,H,X;D	X,X;A(L)(X),X;I$4,X,X;D	X,X;I$8,H,f;D	f,f;A(L)(f),H;W$4,N,K;W$8,N,J;A(L)(X),L;A	L,64a;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn11837(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;O	L,a0;C	32(F),J;A	68a,G;W$8,G,G;D	G,G;A(J)(G),K;A	64a,J;I$20,J,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn12053(SB)
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:A	68a,F;A	F,80(J)
R(Q)

TEXT ·Fn12077(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;A	80(F),L;A	L,68a;W$16,L,J;A	J,80(F);I$8,H,N;D	N,N;A(G)(N),N;I$12,H,X;D	X,X;A(G)(X),X;I$4,X,X;D	X,X;A(G)(X),X;D	J,f;A	X,(G)(f);W$12,L,L;D	L,L;A	N,(G)(L);C	·_consts+992(SB),L;A(G)(L),H;C$8409122,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;T	L,a0
R(Q)
a0:A	68a,F;A	F,80(G)
R(Q)

TEXT ·Fn12099(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	·_consts+1000(SB),G;q	g,(J)(G);C	·_consts+1008(SB),G;c(J)(G),G;P$1,G;AE	a2;C	·_consts+1016(SB),G;A(J)(G),G;O	G,a1;C	·_consts+1024(SB),G;A(J)(G),J;T	J,a0;w	56(F),(G,L);AC	L,J;AH	a6;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),G;AC	G,J;r	a5;C(t),K;M(K)
C	m+0(FP),K
A	40(K),K;O	K,a3;a0:
R(Q)
a1:C F,8a;M ·gcasmFwdFn11491(SB)
C	m+0(FP),H
A	40(H),H;O	H,a3
R(Q)
a2:C F,8a;M ·gcasmFwdFn12022(SB)
C	m+0(FP),H
A	40(H),H;O	H,a3;M Hp18(SB);S	a4;a3:
R(Q)
a4:S	a4;a5:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);AK$0

TEXT ·Fn12184(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$4,K,L;D	L,L;A(G)(L),J;I$8,J,L;D	L,L;A(G)(L),L;P$4,L;AE	a1
C	F,m+0(FP)
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn12185(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:
A F,r0+16(FP)
R(Q)
a1:D	J,J;C(G)(J),J;I$12,K,L;D	L,L;A(G)(L),L;I	L,H,H;I$8,H,L;D	L,L;C$4,N;A	N,(G)(L);D	H,H;Ay	J,J;C	J,(G)(H);I$28,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn12388(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),N;D	H,X;C	X,80a;A	K,(N)(X);I$8,K,f;D	f,f;I$32,K,k;D	k,k;A(N)(k),k;I	k,H,J;I$8,J,k;D	k,k;c(N)(k),U;A(N)(f),f;O	U,a0;C$1,U;A	U,(N)(k);a0:
C	F,m+0(FP)
I$16,H,N;C	K,G;C	H,L;C	N,H;C	f,K;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn12387(SB)
C	m+0(FP),N
A	40(N),X;T	X,a1;C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(N),H;C	80a,K;A(H)(K),H;I$56,H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn1239(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;I$40,H,J;D	J,J;c(K)(J),K;AZ$5,K,a0;C$24,H;C F,8a;A H,16a;M ·gcasmFwdFn11413(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),H;S	a3;a0:C F,8a;M ·gcasmFwdFn11436(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;T	K,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	32(H),H;a3:I$8,F,K;D	K,K;C	g,(H)(K)
A	l0+8(FP),J
D	J,G;A	F,(H)(G);D	F,G;C	g,(H)(G);I$16,F,G;D	G,G;C	g,(H)(G);I$12,J,J;D	J,J;A(H)(J),J;A	J,(H)(K);C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn12461(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,K,G;D	G,G;A(J)(G),G;I$16,K,L;D	L,L;A(J)(L),L;I$8,K,N;D	N,N;A(J)(N),N;D	N,X;A(J)(X),X;I	G,H,H;I	L<<2,H,H;D	H,H;A	X,(J)(H);I$9,N,H;D	H,H;c(J)(H),H;T	H,a0;D	X,H;A(J)(H),G;I$1,G,G;A	G,(J)(H);a0:I$28,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn12470(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),L;A	L,76a;W$16,L,J;A	J,80(F);D	H,L;C	L,80a;A	K,(G)(L);I$8,K,L;D	L,L;A(G)(L),L;D	L,L;A(G)(L),L;D	J,N;A	L,(G)(N);C	g,H;C$9557515,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:C	32(G),H;C	80a,K;A(H)(K),F;A	76a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn12669(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),N;I$4,H,X;D	X,X;A(N)(X),X;I$24,X,X;D	X,X;A(N)(X),X;AZ$31,X,a0;C F,8a;V(H,K),16a;M ·gcasmFwdFn12665(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,a1
A F,r0+16(FP)
R(Q)
a0:D	H,X;C	X,80a;A	K,(N)(X);I$4,K,X;D	X,X;A(N)(X),X;I$8,K,f;D	f,f;A(N)(f),N;I	N,H,N;C$8,J;C	K,G;C	H,L;C	X,H;C	N,K;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn12572(SB)
C	m+0(FP),N
A	40(N),X;T	X,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	32(N),H;C	80a,K;A(H)(K),H;I$28,H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn1267(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	·_consts+144(SB),G;I$104,H,L;D	L,L;C	L,80a;A(J)(G),N;A	N,76a;A	g,(J)(G);A(J)(L),G;I$8,G,G;D	G,G;C(J)(G),K;C$28089512,H;C F,8a;A H,16a;C K,24a;M ·gcasmFwdFn13312(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),K;C	·_consts+144(SB),J;A	76a,G;A	G,(K)(J);C	80a,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:
R(Q)
a1:C	32(K),F;C	80a,H;A	g,(F)(H)
R(Q)

TEXT ·Fn12677(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),N;I$4,H,X;D	X,X;A(N)(X),X;I$24,X,X;D	X,X;A(N)(X),X;AZ$31,X,a0;D	H,X;C	X,80a;A	K,(N)(X);I$4,K,X;D	X,X;A(N)(X),X;I$8,K,f;D	f,f;A(N)(f),N;I	X,H,X;C$1,J;C	K,G;C	H,L;C	X,H;C	N,K;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn12598(SB)
C	m+0(FP),N
A	40(N),X;O	X,a1;C	32(N),H;C	80a,K;A(H)(K),H;I$28,H,F
A F,r0+16(FP)
R(Q)
a0:C F,8a;V(H,K),16a;M ·gcasmFwdFn12579(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:
A F,r0+16(FP)
R(Q)

TEXT ·Fn12681(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),G;I$24,G,G;D	G,G;A(J)(G),G;AZ$31,G,a0;C F,8a;V(H,K),16a;M ·gcasmFwdFn12665(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,a1
A F,r0+16(FP)
R(Q)
a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
D	H,G;C	G,64a;A	K,(J)(G);I$4,K,G;D	G,G;A(J)(G),H;I$8,K,G;D	G,G;A(J)(G),K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11496(SB)
C	m+0(FP),J
A	40(J),G;T	G,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	32(J),H
A	l1+12(FP),K
I$12,K,K;D	K,K;A(H)(K),K
A	l0+8(FP),J
I	K,J,K;I$8,K,K;D	K,K;C$1,J;A	J,(H)(K);C	64a,K;A(H)(K),H;I$28,H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn12725(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,H,H;D	H,H;A(J)(H),H;I$24,H,G;D	G,G;A(J)(G),L;I$12,H,H;D	H,H;A(J)(H),H;D	H,H;A(J)(H),H;I$8,K,N;D	N,N;A(J)(N),N;D	H,H;I	N,N,N;I$6,N,N;A	N,N;n$31,N,N;An	N,H,H;n$3,H,H;n$2147483647,L,L;I$28,K,F;P$0,H;C$-2147483648,H;AB	NE,H,g,H;AG	H,L,H;A	H,(J)(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn129(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$24,H,J;D	J,J;C	J,64a;A(K)(J),J;I$16,H,G;D	G,G;A(K)(G),K;Ay	K,K;u$30,K,$1,K;W	K,J,K;AY$4,K,K;I$56,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a3;A	F,60a;C	32(K),J;D	F,G;C	g,(J)(G);I$8,F,H;A	H,56a;C	K,F
A	l0+8(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	32(J),H;A	60a,K;I$32,K,J;D	J,J;A	g,(H)(J);C	64a,J;A(H)(J),J;T	J,a4
A	l0+8(FP),G
I$19,G,L;D	L,L;c(H)(L),L;AZ$1,L,a0;I$216,G,L;D	L,L;A(H)(L),L;O	L,a1;a0:I$32,G,L;S	a2;a1:C	·_consts(SB),N;A(H)(N),N;I	L,N,N;D	N,N;A(H)(N),L;a2:D	L,L;A(H)(L),L;D	G,G;c(H)(G),G;I$40,K,K;I	J<<4,L,N;P$1,G;r	ab;n$3,J,G;O	G,a9;S	a5;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:A	56a,F
A F,r0+16(FP)
R(Q)
a5:W$1,J,J;n$268435455,J,J;P$3,J;AH	a7;S	a4;a6:I$64,K,K;C	J,L;a7:I$8,L,J;D	J,J;C(H)(J),J;I$8,K,G;D	G,G;C	J,(H)(G);D	L,J;C(H)(J),J;D	K,G;C	J,(H)(G);I$24,L,J;D	J,J;C(H)(J),J;I$24,K,G;D	G,G;C	J,(H)(G);I$16,L,J;D	J,J;C(H)(J),J;I$16,K,G;D	G,G;C	J,(H)(G);I$40,L,J;D	J,J;C(H)(J),J;I$40,K,G;D	G,G;C	J,(H)(G);I$32,L,J;D	J,J;C(H)(J),J;I$32,K,G;D	G,G;C	J,(H)(G);I$48,L,J;D	J,J;C(H)(J),J;I$48,K,G;D	G,G;C	J,(H)(G);I$56,L,J;D	J,J;C(H)(J),J;I$56,K,G;D	G,G;C	J,(H)(G);I$64,L,J;P	J,N;r	a6;S	a4;a8:W$1,G,G;a9:I$8,L,X;D	X,X;C(H)(X),X;I$8,K,f;D	f,f;C	X,(H)(f);D	L,X;C(H)(X),X;D	K,f;C	X,(H)(f);I$16,K,K;I$16,L,L;P$1,G;r	a8;S	a5;aa:I$16,K,K;C	J,L;ab:I$4,L,J;D	J,J;A(H)(J),J;D	L,G;A(H)(G),G;I$8,L,X;D	X,X;A(H)(X),X;I$8,K,f;D	f,f;A	X,(H)(f);I$4,K,f;D	f,f;A	J,(H)(f);D	K,J;A	G,(H)(J);Ad$65280,X;AE	ac;D	G,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);ac:I$12,L,J;D	J,J;A(H)(J),J;I$12,K,G;D	G,G;A	J,(H)(G);I$16,L,J;P	J,N;r	aa;S	a4

TEXT ·Fn13052(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,K,G;D	G,G;A(J)(G),G;I	H,G,G;D	G,G;C(J)(G),G;I$4,K,L;D	L,L;A(J)(L),L;I	H,L,L;D	L,L;C(J)(L),L;I$12,K,N;D	N,N;A(J)(N),N;I	H,N,H;I$8,H,N;D	N,N;C$4,X;A	X,(J)(N);D	H,H;I	L,G,G;C	G,(J)(H);I$28,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn13056(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,K,G;D	G,G;A(J)(G),G;I	H,G,G;D	G,G;AA(J)(G),F0;I$4,K,G;D	G,G;A(J)(G),G;I	H,G,G;D	G,G;AA(J)(G),F1;I$12,K,G;D	G,G;A(J)(G),G;I	H,G,H;I$8,H,G;D	G,G;C$5,L;A	L,(J)(G);D	H,H;I$28,K,F;BD	F0,F1,F0;AA	F0,(J)(H)
A F,r0+16(FP)
R(Q)

TEXT ·Fn13059(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,K,G;D	G,G;A(J)(G),G;I	H,G,G;D	G,G;C(J)(G),G;I$4,K,L;D	L,L;A(J)(L),L;I	H,L,L;D	L,L;C(J)(L),L;I$12,K,N;D	N,N;A(J)(N),N;I	H,N,H;I$8,H,N;D	N,N;C$4,X;A	X,(J)(N);D	H,H;W	G,L,G;C	G,(J)(H);I$28,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn13065(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,K,G;D	G,G;A(J)(G),G;I	H,G,G;D	G,G;AA(J)(G),F0;I$4,K,G;D	G,G;A(J)(G),G;I	H,G,G;D	G,G;AA(J)(G),F1;I$12,K,G;D	G,G;A(J)(G),G;I	H,G,H;I$8,H,G;D	G,G;C$5,L;A	L,(J)(G);D	H,H;I$28,K,F;FSUBD	F0,F1,F0;AA	F0,(J)(H)
A F,r0+16(FP)
R(Q)

TEXT ·Fn13067(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,K,G;D	G,G;A(J)(G),G;I	H,G,G;D	G,G;C(J)(G),G;I$4,K,L;D	L,L;A(J)(L),L;I	H,L,L;D	L,L;C(J)(L),L;I$12,K,N;D	N,N;A(J)(N),N;I	H,N,H;I$8,H,N;D	N,N;C$4,X;A	X,(J)(N);D	H,H;Ar	L,G,G;C	G,(J)(H);I$28,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn13071(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,K,G;D	G,G;A(J)(G),G;I	H,G,G;D	G,G;AA(J)(G),F0;I$4,K,G;D	G,G;A(J)(G),G;I	H,G,G;D	G,G;AA(J)(G),F1;I$12,K,G;D	G,G;A(J)(G),G;I	H,G,H;I$8,H,G;D	G,G;C$5,L;A	L,(J)(G);D	H,H;I$28,K,F;Am	F0,F1,F0;AA	F0,(J)(H)
A F,r0+16(FP)
R(Q)

TEXT ·Fn1311(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	J,64a;W$16,J,G;A	G,80(F);W$1,J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn449(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;C	32(J),G
A	l1+12(FP),L
P	L,F;AE	a2;T	F,a1;T	L,a0;C	F,H;S	a9;a0:C	g,H;S	a4;a1:C	g,H;S	a4;a2:C$1,H;S	a4;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:A	64a,L;W$1,L,N;D	N,N;c(G)(N),N;P$1,N;r	a5;C	·_consts+152(SB),N;A(G)(N),G;w	56(J),(N,X);AC	X,G;AH	a7;I	G<<4,N,G;w(G),(G,t);C	Ty3(SB),N;AC	N,G;r	a6;A	H,68a;C(t),K;C	F,H;C	J,F;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a3;A	68a,H;C	K,J;A	64a,L;a5:A	L,80(J);P$0,H;AJ	NE,F
A F,r0+16(FP)
R(Q)
a6:C	G,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:I$1,F,F;I$1,L,L;a9:D	F,N;c(G)(N),N;D	L,X;c(G)(X),X;P	N,X;r	aa;O	N,a8;C	H,F;C$1,H;S	a4;aa:C	H,F;C	g,H;S	a4

TEXT ·Fn13136(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,K,G;D	G,G;A(J)(G),G;I	H,G,H;D	H,G;C(J)(G),L;I$1,L,N;AC	N,L;Ak	a0;I$8,H,H;D	H,H;C$5,L;A	L,(J)(H);C$4890909195324358656,N;a0:C	N,(J)(G);I$28,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn1314(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;O	H,a0;C	g,G;S	a2;a0:D	H,G;A(J)(G),G;O	G,a1;C	g,G;S	a2;a1:D	G,G;A(J)(G),G;a2:T	G,a5;I$40,G,H;D	H,H;A(J)(H),H;T	H,a4;D	H,G;c(J)(G),G;T	G,a3;C	g,F;S	aa;a3:C	g,F;S	a8;a4:C	g,F;S	a7;a5:
C	F,m+0(FP)
C$11,H;C$1,K;C F,8a;V(H,K),16a;M ·Fn1428(SB)
C	m+0(FP),J
A	40(J),J;O	J,a6;C$-1,F
A F,r0+16(FP)
R(Q)
a6:C	g,F
A F,r0+16(FP)
R(Q)
a7:I$8,K,H;D	H,H;C$4,G;A	G,(J)(H);D	K,H;C	F,(J)(H);C	g,F
A F,r0+16(FP)
R(Q)
a8:A	F,F;S	a7;a9:C	G,F;C	H,G;C	L,H;aa:I$1,H,L;q	G,N;AZ$31,N,ad;D	L,L;q(J)(L),L;AR$65,L;Af	ai;n$224,G,L;I$2,H,N;P$224,L;AE	ab;C	N,L;S	ad;ab:D	N,L;q(J)(L),L;AR$65,L;Af	ah;n$240,G,L;P$240,L;r	ac;n$248,G,G;P$240,G;r	af;I$3,H,G;D	G,G;q(J)(G),G;AR$65,G;Af	ae;I$4,H,L;S	ad;ac:I$3,H,L;ad:D	L,H;c(J)(H),H;I$1,F,G;O	H,a9;S	ag;ae:C$-1,H;S	aj;af:C$-1,H;S	aj;ag:P$0,G;AB	GT,G,g,H;S	aj;ah:C$-1,H;S	aj;ai:C$-1,H;aj:C	H,F;S	a8

TEXT ·Fn13140(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,K,G;D	G,G;A(J)(G),G;I	H,G,H;D	H,G;C(J)(G),L;W$1,L,N;AC	N,L;Af	a0;I$8,H,H;D	H,H;C$5,L;A	L,(J)(H);C$-4332462841530417152,N;a0:C	N,(J)(G);I$28,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn13142(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,K,G;D	G,G;A(J)(G),G;I	H,G,G;D	G,G;C(J)(G),L;I$12,K,N;D	N,N;A(J)(N),N;I	H,N,H;I$8,H,N;D	N,N;C$4,X;A	X,(J)(N);D	H,H;C	L,(J)(H);C(J)(G),H;I$1,H,H;C	H,(J)(G);I$28,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn13144(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,K,G;D	G,G;A(J)(G),G;I	H,G,G;D	G,G;C(J)(G),L;I$12,K,N;D	N,N;A(J)(N),N;I	H,N,H;I$8,H,N;D	N,N;C$4,X;A	X,(J)(N);D	H,H;C	L,(J)(H);C(J)(G),H;W$1,H,H;C	H,(J)(G);I$28,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn13173(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),G;A	96(F),L;W	L,G,L;C	32(F),N;P$65536,L;AT	a0;M Hp18(SB);S	a7;a0:W$32,G,G;A	G,80(F);P$2,K;AE	a1;C	F,J;S	a3;a1:I$36,H,G;D	G,G;A(N)(G),G;O	G,a2;C	F,J;S	a3;a2:D	J,L;I$4,J,J;D	J,J;w	56(F),(X,f);A(N)(L),H;A(N)(J),K;AC	f,G;AH	a6;I	G<<4,X,J;w(J),(J,t);C	Ty8(SB),G;AC	G,J;r	a5
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a4;a3:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a4:
R(Q)
a5:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AK$0;S	a7

TEXT ·Fn13179(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	·_consts+1032(SB),J;A(K)(J),J;P$5,J;Af	a1;C	·_consts+1040(SB),J;c(K)(J),J;O	J,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;C$28095636,H
A	l0+8(FP),K
C	F,J
C	m+0(FP),F
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn9138(SB)
C	m+0(FP),F
C$8948397,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;C$28095636,H;C$8948397,K;C	F,J
C	m+0(FP),F
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn9138(SB)
C	m+0(FP),F
C$28095636,H;C$28093064,K;C$4,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn9138(SB)
C	m+0(FP),K
C	32(K),K;a0:C	·_consts+1032(SB),H;A(K)(H),J;I$1,J,G;A	G,(K)(H);S	a2;a1:C$-1,J;a2:C	J,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn13181(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$72,H,J;D	J,J;A(G)(J),J;T	J,a2;D	K,L;w	56(F),(N,X);A(G)(L),H;AC	X,J;AH	a5;I	J<<4,N,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
A	K,l1+12(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),H
A	l1+12(FP),J
I$4,J,J;D	J,J;A(H)(J),G;I	G,F,F;A	F,(H)(J);S	a3;a1:
R(Q)
a2:C	F,K;a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn13200(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,H;D	H,H;A(J)(H),H;O	H,a1;C	·_consts+1048(SB),F;A(J)(F),F;O	F,a0;I$8,K,F;D	F,F;C$1,H;A	H,(J)(F)
R(Q)
a0:D	F,H;A(J)(H),G;I$1,G,G;A	G,(J)(H);I$8,K,H;D	H,H;C$776,G;A	G,(J)(H);D	K,H;A	F,(J)(H)
R(Q)
a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a2
R(Q)
a2:
R(Q)

TEXT ·Fn13414(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+1056(SB),L;A(G)(L),G;C	K,J;C	H,K;C	G,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13251(SB);A 32a,F;T	F,a0
C	m+0(FP),H
C	32(H),H;D	F,K;A(H)(K),K;I$20,K,K;D	K,K;A(H)(K),K;C	·_consts+1064(SB),J;A(H)(J),H;P$0,K;AB	NE,K,H,H;S	a1;a0:C	g,H;a1:I$20,H,K;P$0,H;AB	NE,K,g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn13438(SB),$112-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),k;I$96,H,U;D	U,U;c(k)(U),Y;T	Y,a0
A	H,l0+8(FP)
C	U,96a;I$88,H,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),k;C	96a,U;A	g,(k)(U)
A	l0+8(FP),H
a0:I$80,H,U;D	U,U;A(k)(U),U;I$284,U,U;D	U,U;A(k)(U),U;I$16,U,U;D	U,U;A(k)(U),U;I$48,H,Y;D	Y,Y;A(k)(Y),K;I$16,K,Y;D	Y,Y;A(k)(Y),J;C	U,H;C	g,G;C	g,L;C	g,N;C	g,X;C	g,f;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;M ·gcasmFwdFn12023(SB)
C	m+0(FP),k
A	40(k),k;O	k,a1
R(Q)
a1:
R(Q)

TEXT ·Fn13439(SB),$112-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),k;I$96,H,U;D	U,U;c(k)(U),Y;T	Y,a0
A	H,l0+8(FP)
C	U,96a;I$88,H,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),k;C	96a,U;A	g,(k)(U)
A	l0+8(FP),H
a0:I$80,H,U;D	U,U;A(k)(U),U;I$284,U,U;D	U,U;A(k)(U),U;I$20,U,U;D	U,U;A(k)(U),U;I$48,H,Y;D	Y,Y;A(k)(Y),K;I$16,K,Y;D	Y,Y;A(k)(Y),J;C	U,H;C	g,G;C	g,L;C	g,N;C	g,X;C	g,f;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;M ·gcasmFwdFn12023(SB)
C	m+0(FP),k
A	40(k),k;O	k,a1
R(Q)
a1:
R(Q)

TEXT ·Fn13524(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;A	80(F),L;W$16,L,N;A	N,80(F);C	·_consts+1072(SB),N;A(G)(N),N;T	N,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	L,64a;S	a2;a0:A	L,80(F)
R(Q)
a1:
A	l0+8(FP),H
C	L,N;A	64a,L;a2:A	N,68a;W$4,L,L;D	L,L;A	H,(G)(L);I$8,N,G;C$2,K;C	H,J;C	G,H;C F,8a;V(H,K),16a;A J,24a;M ·Fn13173(SB)
C	m+0(FP),F
A	40(F),G;O	G,a3;C	32(F),G;A	68a,L;D	L,L;A(G)(L),L;O	L,a1;A	64a,L;S	a0;a3:
R(Q)

TEXT ·Fn13550(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	·_consts+1080(SB),J;A(K)(J),J;O	J,a0;C	·_consts+1088(SB),J;A(K)(J),J;O	J,ad;S	ab;a0:I$20,H,G;D	G,G;A(K)(G),G;P	G,J;AE	a4;I$5,H,G;D	G,G;c(K)(G),G;AZ$3,G,a3;I$32,H,H;D	H,H;A(K)(H),H;I$20,H,H;D	H,H;A(K)(H),H;T	J,a2;P	H,J;AE	a1;C	H,F;S	a6;a1:C$1,F;S	a5;a2:C	g,F;S	a5;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C$1,F
A F,r0+16(FP)
R(Q)
a5:
A F,r0+16(FP)
R(Q)
a6:I$8,H,H;D	H,H;A(K)(H),H;T	H,a7;P	H,J;r	a6;a7:T	H,a9;C$1,F;S	a5;a8:C	H,J;a9:I$8,J,H;D	H,H;A(K)(H),H;P	F,H;AE	aa;O	H,a8;aa:P$0,H;AJ	NE,F;S	a5;ab:C	g,F;ac:C	F,J;S	a0;ad:I$12,J,G;D	G,G;A(K)(G),G;T	G,ae;I$12,G,L;D	L,L;D	G,G;c(K)(G),G;A(K)(L),L;P$1,G;r	ag;O	L,af;ae:I$32,J,J;D	J,J;A(K)(J),J;O	J,ad;S	ab;af:C	L,F;S	ac;ag:C	L,F;S	ac

TEXT ·Fn13590(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),L;I$16,H,N;D	N,N;A(L)(N),N;C	·_consts+960(SB),X;A(L)(X),X;I$100,X,X;D	X,X;A(L)(X),X;I$64,N,f;D	f,f;A(L)(f),f;I$60,N,k;D	k,k;A(L)(k),k;I$8,X,U;D	U,U;C(L)(U),U;AG	U,k,k;I	k<<2,f,k;D	k,k;A(L)(k),k;AR$1,k;AE	a0;I	f,k,k;I$24,k,Y;D	Y,Y;A(L)(Y),Y;P	X,Y;AE	a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
A	N,64a;A	X,76a;A	f,68a;C	U,80a;S	a4;a0:C	g,F;a1:O	F,a2;C$-1,F
A F,r0+32(FP)
R(Q)
a2:D	F,X;A(L)(X),X;D	K,K;A	N,(L)(K);D	J,K;A	X,(L)(K);D	G,K;A	H,(L)(K);C	g,F
A F,r0+32(FP)
R(Q)
a3:C	k,F;S	a1;a4:I$16,k,Z;D	Z,Z;C(L)(Z),Z;AC	U,Z;r	a5;T	Y,a5;I$16,Y,Z;D	Z,Z;A(L)(Z),Z;I$16,X,d;D	d,d;A(L)(d),d;P	Z,d;r	a5;A	k,72a;I$20,Y,H;I$20,X,K;C	Z,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),G
C	32(G),L;T	F,a7;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	64a,N;A	76a,X;A	68a,f;A	72a,k;C	80a,U;a5:I$12,k,k;D	k,k;A(L)(k),k;AR$1,k;AE	a6;I	f,k,k;I$24,k,Y;D	Y,Y;A(L)(Y),Y;P	X,Y;r	a4;S	a3;a6:C	g,F;S	a1;a7:
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	64a,N;A	72a,k;S	a3

TEXT ·Fn13801(SB),$112-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;C	·_consts+1040(SB),N;c(L)(N),L;O	L,ag
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;C	·_consts+1096(SB),G;A(J)(G),L;I	L,F,N;n$536870911,N,N;A	N,(J)(G);C	·_consts+1104(SB),G;A(J)(G),X;D	F,f;P	N,L;AJ	HI,N;I	N,X,N;I	f>>29,N,N;A	N,(J)(G);n$63,L,J;T	J,a1;C$64,G;W	J,G,G;C$28095660,L;I	L,J,H;P	G,F;AH	a0;T	F,a5;C	F,J;C	K,F
A	l0+8(FP),K
C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
C	m+0(FP),K
S	a5;a0:A	F,92a;A	J,72a;C	K,F
A	l0+8(FP),K
C	G,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
C	m+0(FP),F
C$28095636,H;C$28095660,K;C$64,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn9135(SB);A 32a,F
A	l0+8(FP),G
A	72a,L;W	L,G,G;A	92a,N;I	L,N,L;I$64,G,H;W$64,L,F;S	a2;a1:
A	l0+8(FP),H
a2:P$64,F;AW	a3;A	F,84a;n$-64,F,J
C	m+0(FP),F
C	H,K;C$28095636,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn9135(SB);A 32a,F;A	84a,G;n$63,G,G;C	F,H;C	G,F;a3:O	F,a4
C	m+0(FP),K
S	a5;a4:C	H,K;C	F,J
C	m+0(FP),F
C$28095660,H;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
C	m+0(FP),K
a5:C	K,F
A	l1+12(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;C	·_consts+1096(SB),G;A(J)(G),L;I	L,F,N;n$536870911,N,N;A	N,(J)(G);C	·_consts+1104(SB),G;A(J)(G),X;D	F,f;P	N,L;AJ	HI,N;I	N,X,N;I	f>>29,N,N;A	N,(J)(G);n$63,L,G;T	G,a7;C$64,L;W	G,L,N;C$28095660,X;I	X,G,H;P	N,F;AH	a6;T	F,ab;C	J,96a;C	F,J;C	K,F
A	l1+12(FP),K
C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
C	m+0(FP),K
C$64,L;C	96a,J;S	ab;a6:A	F,88a;A	G,68a;C	K,F
A	l1+12(FP),K
C	N,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
C	m+0(FP),F
C$28095636,H;C$28095660,K;C$64,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn9135(SB);A 32a,F
A	l1+12(FP),G
A	68a,L;W	L,G,G;A	88a,N;I	L,N,L
C	m+0(FP),F
C	32(F),J;I$64,G,K;W$64,L,G;S	a8;a7:C	F,G
A	l1+12(FP),K
C	m+0(FP),F
a8:P$64,G;AW	a9;A	G,80a;n$-64,G,J;C$28095636,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn9135(SB);A 32a,F
C	m+0(FP),G
C	32(G),J;A	80a,L;n$63,L,L;C	L,G;C	F,K
C	m+0(FP),F
a9:O	G,aa;C	F,K;C$64,L;S	ab;aa:C	J,96a;C$28095660,H;C	G,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
C	m+0(FP),K
C$64,L;C	96a,J;ab:
A	l3+20(FP),F
T	F,ag;C	·_consts+1096(SB),G;A(J)(G),N;I	N,F,X;n$536870911,X,X;A	X,(J)(G);C	·_consts+1104(SB),G;A(J)(G),f;D	F,k;P	X,N;AJ	HI,X;I	X,f,X;I	k>>29,X,X;A	X,(J)(G);n$63,N,G;T	G,ad;W	G,L,J;C$28095660,L;I	L,G,H;P	J,F;AH	ac;C	F,J;C	K,F
A	l2+16(FP),K
C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);S	ag;ac:A	G,64a;C	K,F
A	l2+16(FP),K
C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
C	m+0(FP),F
C$28095636,H;C$28095660,K;C$64,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn9135(SB);A 32a,F
A	l2+16(FP),G
A	64a,L;W	L,G,G
A	l3+20(FP),N
I	L,N,L;I$64,G,J;W$64,L,G;S	ae;ad:C	F,G
A	l2+16(FP),J
ae:P$64,G;AW	af;A	G,76a;n$-64,G,G
C	m+0(FP),F
C$28095636,H;C	J,K;C	G,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn9135(SB);A 32a,F;A	76a,G;n$63,G,G;C	F,J;af:T	G,ag
C	m+0(FP),F
C$28095660,H;C	J,K;C	G,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);ag:
R(Q)

TEXT ·Fn13835(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	·_consts+1112(SB),J;A(K)(J),J;I$24,J,G;D	G,G;A(K)(G),G;I$16,J,J;D	J,J;A(K)(J),K;Ay	K,K;u$30,K,$1,K;W	K,G,K;AY$4,K,K;I$56,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;C	32(K),J;D	F,G;C	g,(J)(G);I$8,F,H;A	H,68a;C	·_consts+1112(SB),G;A(J)(G),J;C	K,F;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),J
A	40(J),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:A	68a,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn13867(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;A	N,76a;W$16,N,X;C	32(F),f;A	X,80(F);O	K,a6;D	H,X;AA	X,F0;VCNT	V0.B8,V0.B8;BB	V0.B8,V0;AA	F0,X;W$4,N,k;W$12,N,U;P$1,X;r	a1;RBITW	H,X;CLZW	X,X;P$14,X;AU	a1;A	X,X;n$31,X,X;C$1,Y;AY	X,Y,X;C$30671,Y;Ad	Y,X;AE	a1;C	·_consts+1120(SB),X;c(f)(X),X;T	X,a0;C	·_consts+1128(SB),X;A(f)(X),X;D	k,Y;A	X,(f)(Y);C	·_consts+1136(SB),X;A(f)(X),X;S	a3;a0:
A	H,l0+8(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
A	L,l4+24(FP)
A	k,84a;A	U,80a;C F,8a;M ·gcasmFwdFn12007(SB);A 16a,F;O	F,a2
C	m+0(FP),F
C	32(F),f
A	l0+8(FP),H
A	l2+16(FP),J
A	l3+20(FP),G
A	l4+24(FP),L
A	76a,N;A	84a,k;A	80a,U;a1:D	U,X;A	g,(f)(X);D	k,X;A	g,(f)(X);S	a4;a2:
C	m+0(FP),F
C F,8a;M ·gcasmFwdFn12015(SB);A 16a,F
C	m+0(FP),H
C	32(H),K;A	84a,J;D	J,J;A	F,(K)(J);C	H,F;C F,8a;M ·gcasmFwdFn12016(SB);A 16a,F
C	m+0(FP),H
C	32(H),f
A	l0+8(FP),H
A	l2+16(FP),J
A	l3+20(FP),G
A	l4+24(FP),L
A	76a,N;A	84a,k;A	80a,U;C	F,X
C	m+0(FP),F
a3:D	U,U;A	X,(f)(U);D	k,X;A(f)(X),X;O	X,a5;a4:C	·_consts+960(SB),X;A(f)(X),X;I$44,X,X;D	X,X;A(f)(X),X;D	k,k;A	X,(f)(k);a5:W$4,N,X;D	X,X;A(f)(X),K;a6:W$8,N,N;D	N,N;A	L,(f)(N);C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn13869(SB)
C	m+0(FP),N
A	40(N),X;T	X,a7
R(Q)
a7:A	76a,F;A	F,80(N)
R(Q)

TEXT ·Fn13870(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),N;A	N,76a;W$16,N,X;D	H,f;AA	f,F0;VCNT	V0.B8,V0.B8;BB	V0.B8,V0;AA	F0,f;C	32(F),k;A	X,80(F);W$4,N,X;W$8,N,U;P$1,f;r	a1;RBITW	H,f;CLZW	f,f;P$14,f;AU	a1;A	f,f;n$31,f,f;C$1,Y;AY	f,Y,f;C$30671,Y;Ad	Y,f;AE	a1;C	·_consts+1120(SB),f;c(k)(f),f;T	f,a0;C	·_consts+1128(SB),f;A(k)(f),f;D	X,Y;A	f,(k)(Y);C	·_consts+1136(SB),f;A(k)(f),f;S	a3;a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	X,84a;A	U,80a;C F,8a;M ·gcasmFwdFn12007(SB);A 16a,F;O	F,a2
C	m+0(FP),F
C	32(F),k
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	76a,N;A	84a,X;A	80a,U;a1:D	U,f;A	g,(k)(f);D	X,f;A	g,(k)(f);S	a4;a2:
C	m+0(FP),F
C F,8a;M ·gcasmFwdFn12015(SB);A 16a,F
C	m+0(FP),H
C	32(H),K;A	84a,J;D	J,J;A	F,(K)(J);C	H,F;C F,8a;M ·gcasmFwdFn12016(SB);A 16a,F
C	m+0(FP),H
C	32(H),k
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	76a,N;A	84a,X;A	80a,U;C	F,f
C	m+0(FP),F
a3:D	U,U;A	f,(k)(U);D	X,f;A(k)(f),f;O	f,a5;a4:C	·_consts+960(SB),f;A(k)(f),f;I$44,f,f;D	f,f;A(k)(f),f;D	X,X;A	f,(k)(X);a5:W$12,N,X;D	X,X;A	J,(k)(X);W$4,N,X;D	X,X;A(k)(X),X;W$8,N,N;D	N,N;A(k)(N),N;C	K,G;C	J,L;C	X,K;C	N,J;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn13869(SB)
C	m+0(FP),N
A	40(N),X;T	X,a6
R(Q)
a6:A	76a,F;A	F,80(N)
R(Q)

TEXT ·Fn13871(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A	80(F),N;W$16,N,X;C	32(F),f;A	X,80(F);O	H,a5;C	·_consts+1120(SB),X;c(f)(X),X;W$4,N,k;W$12,N,U;T	X,a0;C	·_consts+1128(SB),X;A(f)(X),X;D	k,Y;A	X,(f)(Y);C	·_consts+1136(SB),X;A(f)(X),X;S	a2;a0:
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
A	N,76a;A	k,84a;A	U,80a;C F,8a;M ·gcasmFwdFn12007(SB);A 16a,F;O	F,a1
C	m+0(FP),F
C	32(F),N;A	80a,X;D	X,X;A	g,(N)(X);A	84a,X;D	X,f;A	g,(N)(f)
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
C	X,k;C	N,f;A	76a,N;S	a3;a1:
C	m+0(FP),F
C F,8a;M ·gcasmFwdFn12015(SB);A 16a,F
C	m+0(FP),H
C	32(H),K;A	84a,J;D	J,J;A	F,(K)(J);C	H,F;C F,8a;M ·gcasmFwdFn12016(SB);A 16a,F
C	m+0(FP),H
C	32(H),f
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	76a,N;A	84a,k;A	80a,U;C	F,X;C	H,F;a2:D	U,U;A	X,(f)(U);D	k,X;A(f)(X),X;O	X,a4;a3:C	·_consts+960(SB),X;A(f)(X),X;I$44,X,X;D	X,X;A(f)(X),X;D	k,k;A	X,(f)(k);a4:W$4,N,X;D	X,X;A(f)(X),H;a5:W$8,N,N;D	N,N;A	G,(f)(N);C	G,L;C	J,G;C	K,J;C	H,K;C$64,H;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn13869(SB)
C	m+0(FP),N
A	40(N),N;O	N,a6;M Hp18(SB);S	a7;a6:
R(Q)
a7:S	a7

TEXT ·Fn13893(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
C	32(F),J;T	K,a3
C	F,m+0(FP)
D	H,G;A(J)(G),J;C	K,H;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn13420(SB);C 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;AZ$63,F,a2;C	J,F;C$2,H;C$8679763,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·Fn13870(SB)
C	m+0(FP),G
A	40(G),G;T	G,a1;a0:C	g,F
A F,r0+32(FP)
R(Q)
a1:C$-1,F
A F,r0+32(FP)
R(Q)
a2:C	32(J),H;C	·_consts+1144(SB),K;A	F,(H)(K);C	g,F
A F,r0+32(FP)
R(Q)
a3:C	·_consts+1144(SB),H;C$524288,K;A	K,(J)(H);C	g,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn13968(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),N;C	·_consts+1152(SB),X;I	H,X,X;D	X,X;A(N)(X),X;T	X,a0
C	F,m+0(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
S	a1;a0:
R(Q)
a1:I$16,X,f;D	f,f;A(N)(f),f;T	f,a2;I$8,X,k;D	k,k;I$4,X,U;D	U,U;I$12,X,Y;D	Y,Y;w	56(F),(Z,d);A	K,j;A(N)(k),H;A(N)(U),k;A(N)(Y),G;AC	d,j;AH	a5;I	j<<4,Z,N;w(N),(N,t);C	Ty9(SB),U;AC	U,N;r	a4;A	X,52a;C(t),N;C	k,K;C	J,L;C	f,J;M(N)
C	m+0(FP),F
A	40(F),N;O	N,a3;C	32(F),N
A	l1+12(FP),K
A	l2+16(FP),J
A	52a,X;a2:I$24,X,X;D	X,X;A(N)(X),X;O	X,a1;S	a0;a3:
R(Q)
a4:C	N,F;C	U,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AK$0

TEXT ·Fn14014(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;AZ$31,H,a0;C	g,H;S	a3;a0:C	32(F),K;C	·_consts+1160(SB),J;A(K)(J),J;P	J,H;Aw	a1;C	g,H;S	a3;a1:C	·_consts+1168(SB),J;A(K)(J),J;AY$2,H,H;I	H<<1,H,H;I	H,J,H;D	H,J;c(K)(J),J;P$1,J;AE	a2;C	g,H;S	a3;a2:I$2,H,H;D	H,H;c(K)(H),H;P$0,H;C$2,H;C$1,K;AB	NE,H,K,H;a3:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn14091(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),f;A	f,100a;W$16,f,k;A	k,80(F);W$4,f,X;C	H,K;C	g,J;C$28120268,G;C$28120304,L;C$4096,N;C$1,H;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;A X,40a;M ·gcasmFwdFn14089(SB);A 48a,F
C	m+0(FP),f
A	40(f),k;T	k,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:C	32(f),H;C	·_consts+1176(SB),K;A	F,(H)(K);A	100a,K;W$4,K,J;D	J,J;A(H)(J),F;A	K,80(f)
A F,r0+16(FP)
R(Q)

TEXT ·Fn14092(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),f;A	f,100a;W$16,f,k;A	k,80(F);W$4,f,X;C	g,K;C	H,J;C$28120268,G;C$28120304,L;C$4096,N;C$2,H;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;A X,40a;M ·gcasmFwdFn14089(SB);A 48a,F
C	m+0(FP),f
A	40(f),k;T	k,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:C	32(f),H;C	·_consts+1176(SB),K;A	F,(H)(K);A	100a,K;W$4,K,J;D	J,J;A(H)(J),F;A	K,80(f)
A F,r0+16(FP)
R(Q)

TEXT ·Fn141(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$24,H,J;D	J,J;C	J,64a;A(K)(J),J;I$16,H,G;D	G,G;A(K)(G),K;Ay	K,K;u$30,K,$1,K;W	K,J,K;AY$4,K,K;I$64,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a3;A	F,60a;C	32(K),J;I$8,F,G;D	G,G;C	g,(J)(G);D	F,G;C	g,(J)(G);I$16,F,H;A	H,56a;C	K,F
A	l0+8(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	32(J),H;A	60a,K;I$40,K,J;D	J,J;A	g,(H)(J);C	64a,J;A(H)(J),J;T	J,a4
A	l0+8(FP),G
I$19,G,L;D	L,L;c(H)(L),L;AZ$1,L,a0;I$216,G,L;D	L,L;A(H)(L),L;O	L,a1;a0:I$32,G,L;S	a2;a1:C	·_consts(SB),N;A(H)(N),N;I	L,N,N;D	N,N;A(H)(N),L;a2:D	L,L;A(H)(L),L;D	G,G;c(H)(G),G;I$48,K,K;I	J<<4,L,N;P$1,G;r	ab;n$3,J,G;O	G,a9;S	a5;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:A	56a,F
A F,r0+16(FP)
R(Q)
a5:W$1,J,J;n$268435455,J,J;P$3,J;AH	a7;S	a4;a6:I$64,K,K;C	J,L;a7:I$8,L,J;D	J,J;C(H)(J),J;I$8,K,G;D	G,G;C	J,(H)(G);D	L,J;C(H)(J),J;D	K,G;C	J,(H)(G);I$24,L,J;D	J,J;C(H)(J),J;I$24,K,G;D	G,G;C	J,(H)(G);I$16,L,J;D	J,J;C(H)(J),J;I$16,K,G;D	G,G;C	J,(H)(G);I$40,L,J;D	J,J;C(H)(J),J;I$40,K,G;D	G,G;C	J,(H)(G);I$32,L,J;D	J,J;C(H)(J),J;I$32,K,G;D	G,G;C	J,(H)(G);I$48,L,J;D	J,J;C(H)(J),J;I$48,K,G;D	G,G;C	J,(H)(G);I$56,L,J;D	J,J;C(H)(J),J;I$56,K,G;D	G,G;C	J,(H)(G);I$64,L,J;P	J,N;r	a6;S	a4;a8:W$1,G,G;a9:I$8,L,X;D	X,X;C(H)(X),X;I$8,K,f;D	f,f;C	X,(H)(f);D	L,X;C(H)(X),X;D	K,f;C	X,(H)(f);I$16,K,K;I$16,L,L;P$1,G;r	a8;S	a5;aa:I$16,K,K;C	J,L;ab:I$4,L,J;D	J,J;A(H)(J),J;D	L,G;A(H)(G),G;I$8,L,X;D	X,X;A(H)(X),X;I$8,K,f;D	f,f;A	X,(H)(f);I$4,K,f;D	f,f;A	J,(H)(f);D	K,J;A	G,(H)(J);Ad$65280,X;AE	ac;D	G,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);ac:I$12,L,J;D	J,J;A(H)(J),J;I$12,K,G;D	G,G;A	J,(H)(G);I$16,L,J;P	J,N;r	aa;S	a4

TEXT ·Fn1410(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;I$28,H,J;D	J,J;A(K)(J),K;T	K,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a6
R(Q)
a0:
A	H,l0+8(FP)
C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn15381(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a6;T	F,a5;C	32(K),G
A	l0+8(FP),L
I$16,L,L;D	L,L;A(G)(L),L;W$16,L,J;P$16,L;r	a1;C	g,G;S	a3;a1:D	J,L;A(G)(L),L;O	L,a2;C	g,G;S	a3;a2:D	L,L;A(G)(L),G;a3:T	G,a4;A	F,64a;A	J,68a;C	K,F;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn448(SB)
C	m+0(FP),F
A	40(F),K;O	K,a6;A	64a,F
C	m+0(FP),K
A	68a,J;a4:C	J,H;C	F,G;C	K,F;C	G,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn443(SB)
C	m+0(FP),G
A	40(G),G;O	G,a6
R(Q)
a5:C	K,F;C$11,H;C$1,K;C F,8a;V(H,K),16a;M ·Fn1428(SB)
C	m+0(FP),J
A	40(J),J;T	J,a7;a6:
R(Q)
a7:
R(Q)

TEXT ·Fn14125(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
W$1025,K,J;C	32(F),G;AR$1025,J;AU	a0;C	·_consts+1176(SB),H;C$28,K;A	K,(G)(H);C$-1,F
A F,r0+16(FP)
R(Q)
a0:W$1,K,K;D	K,J;I	J>>3,H,H;D	H,H;c(G)(H),J;A	J,J;n$7,K,K;C$1,L;AY	K,L,K;A	K,K;AG	K,J,K;q	K,(G)(H);C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn14260(SB),$48-8
E
C m+0(FP),F
C	32(F),K;C	·_consts+1184(SB),J;A	g,(K)(J);C	·_consts+1192(SB),J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;C	·_consts+1192(SB),J;A	g,(K)(J);C	·_consts+1200(SB),J;c(K)(J),G;P$1,G;r	a0;q	g,(K)(J);C F,8a;M ·gcasmFwdFn14259(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn1428(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
W$1,H,G;C	32(F),L;P$15,G;AU	a0;C	·_consts+160(SB),N;I	G<<2,N,G;D	G,G;A(L)(G),G;S	a1;a0:C$8650395,G;a1:
C	F,m+0(FP)
T	K,a2;C	·_consts+168(SB),N;A(L)(N),L;D	H,J;C	L,H;C	G,K;C F,8a;V(H,K),16a;C J,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;O	G,a3
R(Q)
a2:C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn420(SB)
C	m+0(FP),K
A	40(K),K;T	K,a4;a3:
R(Q)
a4:
R(Q)

TEXT ·Fn14312(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$8,H,J;D	J,J;c(K)(J),G;O	G,a0;D	H,G;A(K)(G),L;I$4,H,H;D	H,H;A(K)(H),H;P	L,H;AE	a0;D	L,H;c(K)(H),H;I$1,L,J;A	J,(K)(G);S	a1;a0:C$1,G;q	G,(K)(J);C	g,H;a1:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn14313(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$8,H,J;D	J,J;c(K)(J),G;O	G,a0;I$4,H,G;D	G,G;A(K)(G),G;D	H,H;A(K)(H),L;W	L,G,G;P$3,G;Ag	a0;D	L,J;A(K)(J),F;I$4,L,J;A	J,(K)(H)
A F,r0+16(FP)
R(Q)
a0:C$1,H;q	H,(K)(J);C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn14314(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$8,H,J;D	J,J;c(K)(J),G;O	G,a0;I$4,H,G;D	G,G;A(K)(G),G;D	H,H;A(K)(H),L;W	L,G,G;P$7,G;Ag	a0;D	L,J;C(K)(J),F;I$8,L,J;A	J,(K)(H)
C F,r0+16(FP)
R(Q)
a0:C$1,H;q	H,(K)(J);C	g,F
C F,r0+16(FP)
R(Q)

TEXT ·Fn14325(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;C	·_consts+1208(SB),G;A(J)(G),G;T	G,a2;I$8,H,H;D	H,H;D(J)(H),H;I$8,G,L;D	L,L;c(J)(L),L;C	H,N;Ac$2,L,a0;I$16,G,L;D	L,L;A(J)(L),L;I$12,G,G;D	G,G;A(J)(G),G;AG	H,G,H;I	H<<2,L,H;D	H,H;A(J)(H),H;AR$1,H;r	a8;C	g,H;S	a7;a0:I$20,G,L;D	L,L;D(J)(L),L;AC	N,L;Ag	a1;I$16,G,G;D	G,G;A(J)(G),G;I	H<<4,G,H;I$8,H,G;D	G,G;c(J)(G),G;O	G,a7;a1:C	g,F;S	a4;a2:C	g,F;a3:
A F,r0+16(FP)
R(Q)
a4:P$0,F;AJ	NE,H;O	K,a5;C	H,F;S	a3;a5:O	F,a6;C	H,F;S	a3;a6:D	F,H;C(J)(H),H;D	K,K;C	H,(J)(K);C$1,F;S	a3;a7:C	H,F;S	a4;a8:I	L,H,H;I$16,H,G;D	G,G;C(J)(G),G;AC	G,N;r	a9;I$24,H,G;D	G,G;A(J)(G),G;T	G,aa;a9:I$12,H,H;D	H,H;A(J)(H),H;AR$1,H;r	a8;C	g,H;S	a7;aa:C	H,F;S	a4

TEXT ·Fn14335(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C	·_consts+1216(SB),L;A(J)(G),H;A	H,68a;A(J)(L),G;T	G,a0;I$8,H,L;D	L,L;c(J)(L),L;P$8,L;r	a0;D	H,L;A(J)(L),L;I$8,L,L;D	L,L;D(J)(L),K;C	G,H;C F,8a;A H,16a;C K,24a;M ·gcasmFwdFn13312(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;O	J,a1;A	68a,H;a0:C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;T	K,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn14427(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;C	32(F),L;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:W$32,J,J;A	J,80(F);T	K,a2
C	F,m+0(FP)
C	·_consts+1224(SB),J;A(L)(J),J;T	J,a1;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),H;AC	H,J;r	a4;C(t),J;C	K,H;M(J)
C	m+0(FP),K
A	40(K),J;T	J,a3
R(Q)
a1:C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),K
S	a3;a2:C	F,K;a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:S	a6

TEXT ·Fn14461(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$12,H,J;D	J,J;A(K)(J),G;T	G,a2;T	G,a0;W$1,G,L;A	L,(K)(J);I$8,H,H;D	H,H;A(K)(H),H;I	H,G,H;W$1,H,H;D	H,H;c(K)(H),H;S	a1;a0:C$-1,H;a1:C	H,F
A F,r0+16(FP)
R(Q)
a2:
C	F,m+0(FP)
D	H,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn37930(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;T	K,a3;C	g,F
A F,r0+16(FP)
R(Q)
a3:
A F,r0+16(FP)
R(Q)

TEXT ·Fn14531(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;D	K,J;A	H,(F)(J);I$12,H,J;D	J,J;A(F)(J),G;O	G,a0;I$16,H,H;D	H,H;A	K,(F)(H);S	a1;a0:I$4,G,H;D	H,H;A	K,(F)(H);a1:I$4,K,H;D	H,H;A	g,(F)(H);I$8,K,H;D	H,H;A	G,(F)(H);A	K,(F)(J)
R(Q)

TEXT ·Fn14547(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$68,H,L;D	L,L;A(G)(L),N;I$28,N,N;D	N,N;A(G)(N),G;T	G,a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	L,64a;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn14735(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;T	F,a1;C	32(J),G;I$44,F,L;D	L,L;A(G)(L),L;P$6,L;r	a2;I$28,F,L;D	L,L;A(G)(L),L
A	l1+12(FP),N
I$28,N,N;D	N,N;A(G)(N),N;P	L,N;r	a2
A	l0+8(FP),H
C	F,K;C	J,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn14716(SB)
C	m+0(FP),J
A	40(J),J;T	J,a1;a0:
R(Q)
a1:
R(Q)
a2:C	64a,F;A(G)(F),F;I$12,F,F;D	F,F;C$1,H;A	H,(G)(F)
R(Q)

TEXT ·Fn14655(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),L;T	J,a0;I$24,J,N;D	N,N;A(L)(N),N;O	N,a1;I$4,J,N;D	N,N;A(L)(N),N;T	N,a0;D	N,N;A(L)(N),N;P$163,N;AE	a1;a0:I$76,H,N;D	N,N;A(L)(N),L;O	L,a1
C	F,m+0(FP)
C$598,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn14611(SB)
C	m+0(FP),L
A	40(L),L;O	L,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn14723(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$124,H,G;D	G,G;A(J)(G),G;D	G,L;A(J)(L),L;D	L,L;A(J)(L),J;w	56(F),(L,N);AC	N,J;AH	a2;I	J<<4,L,J;w(J),(J,t);C	Ty4(SB),L;AC	L,J;r	a1
C	F,m+0(FP)
A	H,l0+8(FP)
C(t),J;C	G,H;C$68,K;M(J)
C	m+0(FP),J
A	40(J),G;T	G,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	F,76a;C	32(J),G;C	G,80a;C	F,H;C	g,K;C	J,F;C$68,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F;I$44,F,G;D	G,G;C$4,L;C	80a,N;A	L,(N)(G)
A	l0+8(FP),G
D	G,L;C(N)(L),L;I$48,F,X;D	X,X;C	L,(N)(X);I$48,G,G;D	G,G;C(N)(G),G;I$36,F,L;D	L,L;C	G,(N)(L)
A F,r0+16(FP)
R(Q)
a1:C	J,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a2:M	Tbnd(SB);AK$0

TEXT ·Fn14727(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),K;I$12,H,H;D	H,H;A(K)(H),H;O	H,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:I$28,H,J;D	J,J;A(K)(J),J;T	J,a2;D	J,J;A(K)(J),J;P$48,J;AE	a3;a2:I$8,H,H;D	H,H;A(K)(H),H;O	H,a1;S	a0;a3:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn14738(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$68,H,G;D	G,G;A(J)(G),G;I$124,G,L;D	L,L;A(J)(L),H;D	H,L;A(J)(L),L;D	L,L;A(J)(L),J;w	56(F),(L,N);AC	N,J;AH	a2;I	J<<4,L,J;w(J),(J,t);C	Ty4(SB),L;AC	L,J;r	a1
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,72a;C(t),J;C$68,K;M(J)
C	m+0(FP),J
A	40(J),G;T	G,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	F,76a;C	32(J),G;C	G,80a;C	F,H;C	g,K;C	J,F;C$68,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F;I$44,F,G;D	G,G
A	l1+12(FP),L
C	80a,N;A	L,(N)(G);A	72a,G;D	G,L;C(N)(L),L;I$48,F,X;D	X,X;C	L,(N)(X);I$48,G,G;D	G,G;C(N)(G),G;I$36,F,L;D	L,L;C	G,(N)(L)
A F,r0+16(FP)
R(Q)
a1:C	J,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a2:M	Tbnd(SB);AK$0

TEXT ·Fn14755(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	32(F),J;I$300,H,G;D	G,G;I$312,H,L;D	L,L;C	·_consts+1232(SB),N;I	H,N,N;D	N,N;A(J)(N),K;A(J)(G),G;A	G,68a;A(J)(L),J;A	J,64a;C F,8a;V(H,K),16a;M ·gcasmFwdFn14464(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),H
A	l1+12(FP),K
A	64a,J;A	68a,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn14470(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;T	N,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(L),H;C	·_consts+1232(SB),K
A	l0+8(FP),J
I	J,K,K;D	K,K;A	F,(H)(K);P$0,F;C$-48,H;AB	EQ,H,g,F
A F,r0+16(FP)
R(Q)
a2:C$-28,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn14809(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	G,64a;C	g,K;C$88,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB)
A	l0+8(FP),G
I$32,G,L;D	L,L;C$7046029288634856825,N;C	64a,X;C	N,(X)(L);I$24,G,L;D	L,L;C	g,(X)(L);I$16,G,L;D	L,L;C$-4417276706812531889,N;C	N,(X)(L);I$8,G,G;D	G,G;C$6983438078262162902,L;C	L,(X)(G)
R(Q)

TEXT ·Fn14976(SB),$112-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;W$48,G,L;C	32(F),N;A	L,80(F);O	H,a0;O	K,al;a0:P$5,K;AH	a4;O	K,a1;C$5,H;S	aj;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	N,96a;A	G,80a;A	L,76a;W$52,G,L;D	L,L;C	L,88a;C$-47205080,X;A	X,(N)(L);W$52,G,G;A	G,84a;C	K,J;C	H,K;C	G,H;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);C	88a,G;C	96a,L;A(L)(G),N;C$47205080,X;AR	X,N;r	a2
C	m+0(FP),F
A	80a,G;C	L,N;C$5,H;A	76a,L;S	aj;a2:C$407710288,N;A	N,(L)(G)
C	m+0(FP),F
A	84a,H
A	l0+8(FP),K
A	l1+12(FP),J
C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);C	88a,G;C	96a,L;A(L)(G),G;n$-16,G,G;C$407710288,N;P	N,G;r	a3
C	m+0(FP),F
A	80a,G;C	L,N;C$5,H;A	76a,L;S	aj;a3:
C	m+0(FP),F
A	80a,G;C	L,N;C$-10,Z;A	76a,L;S	am;a4:W$8,G,J;D	J,J;C	g,(N)(J);W$16,G,J;D	J,J;C	g,(N)(J);W$24,G,X;D	X,X;C	g,(N)(X);W$32,G,f;D	f,f;C	g,(N)(f);W$40,G,k;D	k,k;C	g,(N)(k);D	L,U;C	g,(N)(U);D	H,Y;A(N)(Y),Z;C$47205080,d;AR	d,Z;r	ah;I$4,H,Y;D	Y,Y;c(N)(Y),Z;n$3,Z,d;w	·_consts+1240(SB),(j,s);I	d<<2,j,d;D	d,d;A(N)(d),d;u$6,Z,$2,j;I	j<<2,s,s;D	s,s;A(N)(s),s;n$32,Z,z;n$32,Z,Z;u$5,z,$27,z;I	s,d,d;P$0,z;AJ	EQ,s;I	s,d,d;P$0,j;AJ	EQ,j;n	Z>>5,j,Z;I	d,Z,Z;I$5,Z,Z;P	Z,K;AW	am;A	Z,(N)(X);c(N)(Y),K;C	K,X;AZ$3,X,a5;C$-14,Z;S	am;a5:Ac$5,K,a7;I$5,H,Y;D	Y,Y;c(N)(Y),Y;C	Y,Z;P$167,Z;Ag	a6;C$-16,Z;S	am;a6:u$3,Z,$29,Z;I$10,Z,Z;D	Z,Z;C$1,d;AY	Z,d,Z;An$3,Z,d;n$7,Y,Y;MADD	Y,Z,d,Y;C$6,Z;S	a8;a7:C$5,Z;C	g,Y;a8:n$3,K,d;P$1,d;r	a9;I	H,Z,j;D	j,j;c(N)(j),d;I$1,Z,Z;S	ab;a9:P$2,d;r	aa;I	H,Z,j;D	j,j;v(N)(j),d;I$2,Z,Z;S	ab;aa:P$3,d;r	ab;I	H,Z,j;D	j,j;A(N)(j),d;I$4,Z,Z;ab:u$6,X,$26,j;P$1,j;r	ac;I	H,Z,H;D	H,H;v(N)(H),H;I$256,H,H;S	ag;ac:P$2,j;r	ad;I	H,Z,Z;D	Z,Z;D(N)(Z),H;S	ag;ad:P$3,j;r	ae;I	H,Z,Z;D	Z,Z;C(N)(Z),H;S	ag;ae:Ac$5,K,af;C$-1,H;S	ag;af:I	H,Z,Z;D	Z,Z;c(N)(Z),H;ag:n$32,K,K;u$2,X,$1,X;A	X,(N)(J);W$20,G,J;D	J,J;A	d,(N)(J);C	H,(N)(U);W$28,G,J;D	J,J;A	g,(N)(J);P$0,K;AB	NE,H,Y,H;C	H,(N)(k);AC$131072,H;C$131072,K;AB	HS,K,H,H;A	H,(N)(f);C	g,H;S	aj;ah:n$-16,Z,J;C$407710288,f;P	f,J;AE	ai;C$-10,Z;S	am;ai:P$8,K;AH	ak;C$8,H;aj:C	H,Z;S	am;ak:W$28,G,K;D	K,K;C$1,J;A	J,(N)(K);A(N)(Y),K;C$8,J;A	J,(N)(X);W$20,G,J;D	J,J;W	f,K,K;A	K,(N)(J);I$4,H,H;D	H,H;D(N)(H),H;C	H,(N)(U);C	g,Z;S	am;al:C$-1,Z;am:W$28,G,H;D	H,H;A(N)(H),H;D	L,K;C(N)(K),K;A	G,80(F);P$1,H;AB	NE,K,g,H;P$0,Z;C$-2,K;AB	NE,K,H,F
C F,r0+16(FP)
R(Q)

TEXT ·Fn15040(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;A	80(F),N;A	N,64a;W$16,N,N;A	N,80(F);C	·_consts+1256(SB),N;A(L)(N),G;A	G,68a;C$9613576,H;C$11,K;C$1,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn37951(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;O	L,a0;C	32(F),G;A	64a,L;W$4,L,L;D	L,L
A	l1+12(FP),J
A	J,(G)(L);A	68a,H
A	l0+8(FP),K
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn38011(SB);A 32a,F
C	m+0(FP),F
A	40(F),G;O	G,a0;C$10,H;A	68a,K;C F,8a;V(H,K),16a;M ·Fn37942(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,a0;M Hp18(SB);S	a1;a0:
R(Q)
a1:S	a1

TEXT ·Fn15053(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;P$1,H;AU	a1;C$1,H;S	a1;a0:A	68a,H;a1:A	H,68a;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;O	F,a4
C	m+0(FP),F
C	32(F),J;C	·_consts+1264(SB),G;A(J)(G),J;T	J,a2;w	56(F),(G,L);AC	L,J;AH	a7;I	J<<4,G,J;w(J),(J,t);C	Ty10(SB),H;AC	H,J;r	a6;C(t),H;M(H)
C	m+0(FP),F
A	40(F),H;T	H,a0;S	a3;a2:C$8970841,H;C	g,K;C F,8a;V(H,K),16a;M ·Fn15040(SB)
C	m+0(FP),J
A	40(J),J;O	J,a3;M Hp18(SB);S	a5;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:
A F,r0+16(FP)
R(Q)
a5:S	a5;a6:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);AK$0

TEXT ·Fn15063(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;C$256,F;C	g,G;S	a1;a0:C	L,F;a1:I	F,G,L;Av$1,L,$31,L;I	L<<2,K,N;D	N,N;A(J)(N),N;P	N,H;AT	a2;C	L,F;S	a3;a2:C	F,N;C	L,F;C	N,L;a3:Aw	a4;C	F,G;a4:W	G,L,N;P$1,N;r	a0;C	G,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn15265(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
Ac$31,K,a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C F,8a;M ·gcasmFwdFn15305(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a1;T	F,a2;A	F,68a
A	l0+8(FP),K
A	l1+12(FP),J
C	g,G;C	F,L;C	H,F;C	L,H;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn15297(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a1;T	F,a0;A	F,64a;A	68a,H;C	F,K;C	L,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn15192(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;AZ$31,F,a3;C	J,F;A	64a,H;C F,8a;A H,16a;M ·gcasmFwdFn15292(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	F,L;a0:C	L,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn15304(SB)
C	m+0(FP),K
A	40(K),K;T	K,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:A	68a,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn15306(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;C F,8a;M ·gcasmFwdFn15344(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C	32(F),J;C	·_consts+1272(SB),G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),H;AC	H,J;r	a3;C(t),K;C$520,H;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a0;T	F,a1;A	F,68a;C	F,H;C$520,J;C	K,F;C	g,K;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB)
C	m+0(FP),F
A	68a,H
A	l0+8(FP),K
A	l1+12(FP),J
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn15303(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a0;AZ$31,F,a2;C	G,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn15304(SB)
C	m+0(FP),K
A	40(K),K;T	K,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:A	68a,F
A F,r0+16(FP)
R(Q)
a3:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AK$0

TEXT ·Fn15354(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;T	G,a0;C	·_consts+152(SB),L;A(J)(L),J;w	56(F),(L,N);AC	N,J;AH	a9;I	J<<4,L,J;w(J),(J,t);C	Ty3(SB),L;AC	L,J;r	a8;C(t),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),J
A	l0+8(FP),H
a0:I$12,H,G;D	G,G;A(J)(G),G;T	G,a1;C	·_consts+152(SB),L;A(J)(L),J;w	56(F),(L,N);AC	N,J;AH	a7;I	J<<4,L,J;w(J),(J,t);C	Ty3(SB),L;AC	L,J;r	a6;C(t),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),J
A	l0+8(FP),H
a1:C	·_consts+152(SB),G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),G;AC	G,J;r	a4;C(t),K;M(K)
C	m+0(FP),K
A	40(K),K;T	K,a3;a2:
R(Q)
a3:
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	J,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:C	J,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a9:M	Tbnd(SB);AK$0

TEXT ·Fn15451(SB),$48-12
E
C m+0(FP),F
C	32(F),J;C	·_consts+1272(SB),G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a3;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),H;AC	H,J;r	a2
C	F,m+0(FP)
C(t),K;C$44,H;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a1;T	F,a0;C	32(K),H;I$40,F,K;D	K,K;A	g,(H)(K);I$32,F,K;D	K,K;C	g,(H)(K);I$24,F,K;D	K,K;C	g,(H)(K);I$16,F,K;D	K,K;C	g,(H)(K);I$8,F,K;D	K,K;C	g,(H)(K);D	F,K;C	g,(H)(K);a0:
A F,r0+8(FP)
R(Q)
a1:C	g,F
A F,r0+8(FP)
R(Q)
a2:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);AK$0

TEXT ·Fn1549(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
q(F),AI;C F,8a;M ·gcasmFwdFn1792(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a0;T	F,a3;A	F,100a;C	32(H),f
A	l0+8(FP),k
I$36,k,k;D	k,k;A(f)(k),f;C	F,K;C	K,J
A	l2+16(FP),G
A	l3+20(FP),L
C	g,N
A	l4+24(FP),X
C	H,F;C	f,H;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;A X,40a;M ·gcasmFwdFn1550(SB);A 48a,F
C	m+0(FP),f
A	40(f),k;O	k,a0;T	F,a2;A	F,96a;C	f,F
A	l4+24(FP),H
A	100a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn1799(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn15366(SB)
C	m+0(FP),K
A	40(K),K;T	K,a1;a0:C	g,F
A F,r0+32(FP)
R(Q)
a1:A	96a,F
A F,r0+32(FP)
R(Q)
a2:C	32(f),H
A	l1+12(FP),K
D	K,K;A	100a,J;A	J,(H)(K);C	g,F
A F,r0+32(FP)
R(Q)
a3:C$4,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn15565(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$4,H,L;D	L,L;A(G)(L),N;P	N,J;AB	LO,J,N,J;T	J,a0
A	H,l0+8(FP)
C	G,80a;C	L,72a;A	J,68a;D	H,L;A(G)(L),G;C	K,H;C	G,K;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l0+8(FP),H
A	68a,J;C	80a,G;C	72a,L;a0:D	H,H;A(G)(H),K;I	J,K,K;A	K,(G)(H);A(G)(L),H;W	J,H,H;A	H,(G)(L);C	J,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn15687(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0
C	F,m+0(FP)
C	32(F),J;S	a2;a0:
R(Q)
a1:C	32(F),J;a2:D	H,G;A(J)(G),G;A	G,32a;I$20,H,L;D	L,L;A(J)(L),L;T	L,a3;C	·_consts+152(SB),N;A(J)(N),J;w	56(F),(N,X);AC	X,J;AH	a8;I	J<<4,N,J;w(J),(J,t);C	Ty3(SB),N;AC	N,J;r	a7;A	H,36a;C(t),K;C	L,H;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a4;C	32(F),J;A	36a,H;A	32a,G;a3:C	·_consts+152(SB),L;A(J)(L),J;w	56(F),(L,N);AC	N,J;AH	a6;I	J<<4,L,J;w(J),(J,t);C	Ty3(SB),L;AC	L,J;r	a5;C(t),K;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a4;A	32a,H;O	H,a1;S	a0;a4:
R(Q)
a5:C	J,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:C	J,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a8:M	Tbnd(SB);AK$0

TEXT ·Fn15710(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a7;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$272,H,J;D	J,J;A(G)(J),J;O	J,a1;C	F,J;S	a3;a1:I$36,J,J;D	J,J;A(G)(J),J;O	J,a2;C	F,J;S	a3;a2:w	56(F),(G,L);AC	L,J;AH	a6;I	J<<4,G,J;w(J),(J,t);C	Ty8(SB),G;AC	G,J;r	a5
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a4;a3:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a4:
R(Q)
a5:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AK$0;S	a7

TEXT ·Fn15731(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a4;C	32(F),K;I$64,H,J;D	J,J;A(K)(J),J;O	J,a0;C	g,H;S	a3;a0:I$68,H,H;D	H,H;A(K)(H),H;O	H,a1;C	J,H;a1:I$4,H,H;D	H,H;A(K)(H),H;W$2,H,J;P$16,J;Ag	a2;C	g,H;S	a3;a2:C	·_consts+1280(SB),J;I	H,J,H;W$2,H,H;D	H,H;c(K)(H),H;a3:C	H,F
A F,r0+16(FP)
R(Q)
a4:C$-1,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn15776(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;O	H,a0;C$-1,F;S	a2;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
C F,8a;A H,16a;M ·gcasmFwdFn15771(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a3;AZ$31,F,a1;C$-1,F;S	a2;a1:C	32(K),H
A	l0+8(FP),K
I$68,K,K;D	K,K;A(H)(K),K;I	F<<3,K,K;I$4,K,J;D	J,J
A	l2+16(FP),G
A	G,(H)(J);D	K,K
A	l1+12(FP),J
A	J,(H)(K);a2:
A F,r0+24(FP)
R(Q)
a3:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn15953(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),N;I$52,H,X;D	X,X;C$2,f;A	f,(N)(X);I$56,H,X;D	X,X;A(N)(X),f;I$1,f,f;A	f,(N)(X);I$4,H,X;D	X,X;I$16,H,f;D	f,f;I$8,H,k;D	k,k;A(N)(X),X;A(N)(f),f;A(N)(k),N;S	a1;a0:C	g,f;C	g,N;C	g,X;a1:
C	F,m+0(FP)
C	f,H;C	N,K;C	X,J;C$17,G;C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),N
A	40(N),N;T	N,a2
R(Q)
a2:
R(Q)

TEXT ·Fn15954(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;C	32(F),L;P$65536,G;AT	a0;M Hp18(SB);S	a7;a0:W$32,J,J;A	J,80(F);T	H,a1
C	F,m+0(FP)
S	a3;a1:A	80(F),H;I$32,H,H;A	H,80(F)
R(Q)
a2:C	32(F),L;a3:D	H,J;A(L)(J),J;C	·_consts+152(SB),G;A(L)(G),G;w	56(F),(L,N);AC	N,G;AH	a6;I	G<<4,L,G;w(G),(G,t);C	Ty3(SB),L;AC	L,G;r	a5;A	J,36a;C(t),K;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a4;A	36a,H;O	H,a2;S	a1;a4:
R(Q)
a5:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:S	a7

TEXT ·Fn1596(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;O	H,a0;C	g,G;S	a2;a0:D	H,G;A(J)(G),G;O	G,a1;C	g,G;S	a2;a1:D	G,G;A(J)(G),G;a2:
C	F,m+0(FP)
O	G,a3;C$11,H;C$1,K;C F,8a;V(H,K),16a;M ·Fn1428(SB)
C	m+0(FP),J
A	40(J),J;O	J,a4;C$-1,F
A F,r0+16(FP)
R(Q)
a3:
A	H,l0+8(FP)
A	K,l1+12(FP)
C	·_consts+176(SB),G;A(J)(G),J;C	K,H;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a4;C	32(F),X
A	l1+12(FP),f
D	f,f;A(X)(f),X;W$16,X,K
A	l0+8(FP),H
C	g,J;C	g,G;C	g,L;C$10399728,N;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn1672(SB)
C	m+0(FP),X
A	40(X),X;T	X,a5;a4:C	g,F
A F,r0+16(FP)
R(Q)
a5:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn1597(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;O	H,a0;C	g,G;S	a2;a0:D	H,G;A(J)(G),G;O	G,a1;C	g,G;S	a2;a1:D	G,G;A(J)(G),G;a2:
C	F,m+0(FP)
O	G,a3;C$11,H;C$1,K;C F,8a;V(H,K),16a;M ·Fn1428(SB)
C	m+0(FP),J
A	40(J),J;O	J,a4;C$-1,F
A F,r0+16(FP)
R(Q)
a3:
A	H,l0+8(FP)
A	K,l1+12(FP)
C	·_consts+184(SB),G;A(J)(G),J;C	K,H;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a4;C	32(F),X
A	l1+12(FP),f
D	f,f;A(X)(f),X;W$16,X,K
A	l0+8(FP),H
C	g,J;C	g,G;C	g,L;C$10399728,N;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn1672(SB)
C	m+0(FP),X
A	40(X),X;T	X,a5;a4:C	g,F
A F,r0+16(FP)
R(Q)
a5:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn15993(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),N;I$16,H,X;D	X,X;C$2,f;A	f,(N)(X);I$20,H,X;D	X,X;A(N)(X),f;I$1,f,f;A	f,(N)(X);I$4,H,X;D	X,X;I$24,H,f;D	f,f;I$8,H,k;D	k,k;A(N)(X),X;A(N)(f),f;A(N)(k),N;S	a1;a0:C	g,f;C	g,N;C	g,X;a1:
C	F,m+0(FP)
C	f,H;C	N,K;C	X,J;C$16,G;C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),N
A	40(N),N;T	N,a2
R(Q)
a2:
R(Q)

TEXT ·Fn15994(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a0;T	K,a0;C	32(F),J;I$44,H,H;D	H,H;A(J)(H),H;O	H,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:I$36,H,G;D	G,G;A(J)(G),G;O	G,a8;I$8,H,G;D	G,G;A(J)(G),G;P	G,K;r	a2;C$1,F;S	a7;a2:O	G,a3;C	g,F;S	a7;a3:C	K,F;S	a5;a4:I$1,G,G;I$1,K,K;a5:D	G,L;c(J)(L),L;D	K,N;c(J)(N),N;P	L,N;r	a6;O	L,a4;C	F,K;C$1,F;S	a7;a6:C	F,K;C	g,F;a7:O	F,a9;a8:I$24,H,H;D	H,H;A(J)(H),H;O	H,a1;S	a0;a9:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn16032(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a7;C	32(F),K;I$16,H,J;D	J,J;A(K)(J),G;T	G,a6;I$12,H,G;D	G,G;A(K)(G),L;T	L,a5;D	L,L;A(K)(L),L;W$6,L,L;P$2,L;AU	a4;A	80(F),L;A	96(F),N;W	N,L,N;P$65536,N;Aw	a3;W$32,L,L;A	L,80(F);A(K)(G),G;T	G,a2;A(K)(J),J;T	J,a1;I$12,G,J;D	J,J;A(K)(J),J;T	J,a0
C	F,m+0(FP)
A	G,64a;S	ab;a0:C$1,H;S	aa;a1:C$1,H;S	aa;a2:C$1,H;S	aa;a3:M Hp18(SB);S	a9;a4:C	g,F;S	a8;a5:C$1,F;S	a8;a6:C$1,F;S	a8;a7:C$1,F;a8:
A F,r0+16(FP)
R(Q)
a9:S	a9;aa:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F;S	a8;ab:I$12,J,L;D	L,L;A(K)(L),L;D	L,L;A(K)(L),L;P$2,L;AE	ac;P$14,L;r	ad;ac:I$16,J,L;D	L,L;A(K)(L),L;P$0,L;AJ	NE,L;S	ae;ad:A	J,68a;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn16025(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;P$0,F;AJ	EQ,L;C	K,F;A	64a,G;C	J,K;A	68a,J;ae:D	G,N;A(K)(N),N;P$7,N;r	af;O	L,ag;S	ah;af:O	L,aj;ag:I$8,J,J;D	J,J;A(K)(J),J;O	J,ab;S	ai;ah:C$1,H;S	aa;ai:AJ	NE,H;S	aa;aj:C	g,H;S	aa

TEXT ·Fn16085(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;P	H,K;AE	a2;T	H,a4;T	K,a1;C	32(F),J;D	H,G;A(J)(G),G;D	K,L;A(J)(L),L;P	G,L;AE	a5;T	G,a0;O	L,a8;C$1,F;S	a6;a0:C$-1,F;S	a6;a1:C$1,F
A F,r0+16(FP)
R(Q)
a2:C	g,F;a3:
A F,r0+16(FP)
R(Q)
a4:C$-1,F;S	a3;a5:C	g,F;a6:O	F,a4;I$8,H,H;D	H,H;A(J)(H),H;I$8,K,K;D	K,K;A(J)(K),K;P	H,K;r	a4;C	g,F;S	a3;a7:I$1,G,G;I$1,L,L;a8:D	G,N;c(J)(N),N;D	L,X;c(J)(X),X;W	X,N,N;O	N,a9;O	X,a7;S	a5;a9:C	N,F;S	a6

TEXT ·Fn16127(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$124,H,G;D	G,G;A(J)(G),G;O	G,a2;D	H,G;A(J)(G),K;T	K,a2;I$108,H,G;D	G,G;A(J)(G),J;P$0,J;Ak	a2;P$50,J;AH	a0;C$100,G;W	J<<1,G,J;S	a1;a0:C	g,J;a1:
C	F,m+0(FP)
I	H,J,J;I$4,J,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn37943(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn16178(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a3
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn15408(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;T	F,a2;A	F,76a;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn16149(SB);AA 24a,F0
C	m+0(FP),F
C	32(F),K;C	·_consts+152(SB),J;A(K)(J),K;w	56(F),(J,G);AC	G,K;AH	a5;I	K<<4,J,J;w(J),(J,t);C	Ty3(SB),H;AC	H,J;r	a4;AA	F0,80a;C(t),K;A	76a,H;M(K)
C	m+0(FP),K
A	40(K),K;T	K,a1;a0:AA	g,F0
AA F0,r0+16(FP)
R(Q)
a1:AA	80a,F0
AA F0,r0+16(FP)
R(Q)
a2:C	32(K),F;C	·_consts+1288(SB),H;AA(F)(H),F0
AA F0,r0+16(FP)
R(Q)
a3:C	32(F),F;C	·_consts+1288(SB),H;AA(F)(H),F0
AA F0,r0+16(FP)
R(Q)
a4:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AK$0

TEXT ·Fn16331(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$12,H,L;D	L,L;A(G)(L),L;n$-16777216,L,N;C$50331648,X;P	X,N;AE	a0;C	g,F;S	a1;a0:
C	F,m+0(FP)
A	J,l2+16(FP)
n$65535,L,G;C	K,H;C	G,K;C$2,J;C F,8a;A H,16a;C K,24a;A J,32a;M ·gcasmFwdFn18870(SB);A 40a,F
C	m+0(FP),G
A	40(G),L;O	L,a3;T	F,a2;C	32(G),G
A	l2+16(FP),J
C$2,F;a1:D	J,H;A	F,(G)(H);C$1,F
A F,r0+24(FP)
R(Q)
a2:C	g,F
A F,r0+24(FP)
R(Q)
a3:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn16360(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
O	J,a0;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn16359(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;O	G,a3
A F,r0+24(FP)
R(Q)
a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn19833(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a3;O	F,a1;C	g,F;S	a5;a1:A	F,68a
A	l0+8(FP),H
C	F,J;C	K,F
A	l1+12(FP),K
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn16359(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a3;T	F,a2;C$1,F;S	a5;a2:C	G,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn19522(SB)
C	m+0(FP),K
A	40(K),K;T	K,a4;a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:C	g,F;a5:
A F,r0+24(FP)
R(Q)

TEXT ·Fn16383(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),f;A	96(F),k;W	k,f,k;P$65536,k;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),k;W$32,f,f;A	f,80(F);I$32,H,f;D	f,f;I$1784,H,U;D	U,U;A(k)(U),U;I$84,U,Y;D	Y,Y;I$76,U,U;D	U,U;A(k)(U),U;w	56(F),(Z,d);A(k)(f),H;A(k)(Y),X;AC	d,U;AH	a3;I	U<<4,Z,f;w(f),(f,t);C	Ty11(SB),k;AC	k,f;r	a2
C	F,m+0(FP)
C(t),f;C	L,N;C	G,L;C	J,G;C	K,J;C	g,K;M(f)
C	m+0(FP),f
A	40(f),k;T	k,a1;C	g,F
A F,r0+32(FP)
R(Q)
a1:A	80(f),H;I$32,H,H;A	H,80(f)
A F,r0+32(FP)
R(Q)
a2:C	f,F;C	k,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn16429(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),K;D	H,J;A(K)(J),J;O	J,a0;I$124,H,H;D	H,H;C$1,J;A	J,(K)(H);a0:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9133944,H;C$5244,K;C$8720505,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$20,H;C$786689,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;T	L,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn16442(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$12,H,J;D	J,J;A(G)(J),J;I$100,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a3;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a2
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;T	J,a1;C	g,F
A F,r0+16(FP)
R(Q)
a1:A	80(K),H;I$32,H,H;A	H,80(K);C$2147483647,H;P	H,F;C$2147483647,H;AB	HS,H,F,F
A F,r0+16(FP)
R(Q)
a2:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn16452(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;T	H,a0;D	H,J;A(K)(J),J;P$0,J;AB	EQ,H,g,J;S	a1;a0:C	g,J;a1:
C	F,m+0(FP)
A	J,68a;I$72,J,G;D	G,G;A	g,(K)(G);I$60,J,G;D	G,G;A	g,(K)(G);C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn16895(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K
A	l0+8(FP),J
I$12,J,J;D	J,J;A(K)(J),J;I$44,J,J;D	J,J;A(K)(J),J;A	68a,G;I$56,G,L;D	L,L;A	J,(K)(L);I$2708,G,H;C F,8a;A H,16a;M ·gcasmFwdFn16667(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;T	K,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn16455(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$96,H,J;D	J,J;A(K)(J),J;P$1,J;r	a2;I$124,H,H;D	H,H;A(K)(H),K;O	K,a2
C	F,m+0(FP)
C	H,32a;C F,8a;M ·gcasmFwdFn17920(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a3;T	F,a0;n$-8388608,F,K;C$16777216,J;P	J,K;C$2,K;C$1,J;AB	EQ,K,J,J;P$0,F;AB	LT,K,J,F;S	a1;a0:C$2,F;a1:C	32(H),H;C	32a,K;A	F,(H)(K);a2:
R(Q)
a3:
R(Q)

TEXT ·Fn16471(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$584,H,L;D	L,L;A(G)(L),J;I$588,H,K;P$3,J;AU	a1;A	80(F),L;W$4,L,N;D	N,N;A	g,(G)(N);T	J,a0;C	G,80a;A	L,76a;W$4,L,H;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);C	80a,G;A	76a,L;a0:W$4,L,K;a1:D	K,H;A(G)(H),F
A F,r0+16(FP)
R(Q)

TEXT ·Fn16472(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,G;A(J)(G),G;D	K,L;A(J)(L),L;P	G,L;r	a2;I$584,H,G;D	G,G;A(J)(G),G;I$584,K,L;D	L,L;A(J)(L),L;P	G,L;r	a1;T	G,a0;I$588,H,H;I$588,K,K;S	a5;a0:C	g,F;S	a3;a1:C$1,F;S	a3;a2:C$1,F;a3:
A F,r0+16(FP)
R(Q)
a4:W$1,G,G;I$1,H,H;I$1,K,K;a5:D	H,L;c(J)(L),L;D	K,N;c(J)(N),N;P	L,N;r	a6;P$1,G;r	a4;C	g,F;S	a3;a6:W	N,L,F;S	a3

TEXT ·Fn16567(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$1896,H,G;D	G,G;A(J)(G),K;O	K,a0;C	g,F;S	ab;a0:I$72,H,G;D	G,G;c(J)(G),G;AZ$0,G,a1;C	g,F;S	ab;a1:O	H,a2;C	g,G;S	a4;a2:D	H,G;A(J)(G),G;T	G,a3;C	g,G;S	a4;a3:I$128,H,G;D	G,G;A(J)(G),G;a4:T	G,a5;C	g,F;S	ab;a5:O	H,a6;C	g,G;S	a9;a6:D	H,G;A(J)(G),G;T	G,a7;C	g,G;S	a9;a7:I$116,H,G;D	G,G;A(J)(G),G;T	G,a8;C	g,G;S	a9;a8:I$96,H,G;D	G,G;A(J)(G),G;P$0,G;AJ	EQ,G;a9:T	G,aa;C	g,F;S	ab;aa:
C	F,m+0(FP)
I$2596,H,G;D	G,G;A(J)(G),H;C F,8a;V(H,K),16a;M ·gcasmFwdFn16565(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,ac;C$1,F;ab:
A F,r0+16(FP)
R(Q)
ac:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn16585(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),J;W	J,K,J;P$65536,J;AT	a0;M Hp18(SB);S	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn16322(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a2;O	F,a1;C	g,H;S	a4;a1:C	32(K),J
A	l0+8(FP),H
I$12,H,G;D	G,G;A(J)(G),G;I$32,G,G;D	G,G;A(J)(G),J;w	56(K),(G,L);AC	L,J;AH	a6;I	J<<4,G,J;w(J),(F,t);C	Ty5(SB),J;AC	J,F;r	a5;C(t),J;C	K,F;M(J)
C	m+0(FP),K
A	40(K),J;T	J,a3;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:P$0,F;AJ	NE,H;a4:A	80(K),J;I$32,J,J;A	J,80(K);C	H,F
A F,r0+16(FP)
R(Q)
a5:C	J,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:S	a7

TEXT ·Fn16592(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$980,H,G;D	G,G;A(J)(G),G;T	G,a0;I$976,H,H;D	H,H;A(J)(H),H;S	a3;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:W$1,G,G;I$40,H,H;a3:I$16,H,L;D	L,L;v(J)(L),L;P	L,K;AE	a4;P$1,G;r	a2;C	g,F;S	a1;a4:C	H,F;S	a1

TEXT ·Fn1662(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;A	80(F),N;A	N,100a;W$16,N,G;A	G,80(F);I$28,H,X;D	X,X;A(L)(X),X;T	X,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),K;T	K,a3;S	a1;a0:I$16,H,N;D	N,N;A(L)(N),N;I$16,N,N;D	N,N;A(L)(N),N;I$4,N,N;D	N,N;A(L)(N),N;D	G,X;A	N,(L)(X);C	g,H;C	g,K;C$8547529,J;C F,8a;A H,16a;C K,24a;V(J,G),32a;M ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),N;T	N,a2;a1:
R(Q)
a2:C	L,H;a3:A	100a,F;A	F,80(H)
R(Q)

TEXT ·Fn16628(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$12,H,L;D	L,L;A(G)(L),L;I$116,L,L;D	L,L;A(G)(L),L;I$40,L,L;D	L,L;c(G)(L),L;AZ$1,L,a2;I$1784,H,L;D	L,L;A(G)(L),G;T	G,a1
C	F,m+0(FP)
P$0,J;C$728,G;C$724,L;AB	NE,G,L,G;C$736,L;C$732,N;AB	NE,L,N,L;I	H,G,G;I	H,L,J;C	K,H;C	G,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn16627(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a0;C	g,F
A F,r0+24(FP)
R(Q)
a0:
A F,r0+24(FP)
R(Q)
a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:C$1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn1663(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;A	80(F),N;A	N,100a;W$16,N,G;A	G,80(F);I$28,H,X;D	X,X;A(L)(X),X;T	X,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),K;T	K,a3;S	a1;a0:I$16,H,N;D	N,N;A(L)(N),N;I$16,N,N;D	N,N;A(L)(N),N;I$4,N,N;D	N,N;A(L)(N),N;D	G,X;A	N,(L)(X);C	g,H;C	g,K;C$8547427,J;C F,8a;A H,16a;C K,24a;V(J,G),32a;M ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),N;T	N,a2;a1:
R(Q)
a2:C	L,H;a3:A	100a,F;A	F,80(H)
R(Q)

TEXT ·Fn16687(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$2476,H,J;D	J,J;A(K)(J),J;O	J,a0;C$13,J;S	a6;a0:D	J,J;A(K)(J),J;O	J,a1;C	g,G;S	a2;a1:I$16,J,G;D	G,G;A(K)(G),G;C$983047,L;n	L,G,G;a2:P$2,G;AE	a3;C$13,J;S	a6;a3:O	J,a4;C	g,J;S	a5;a4:I$4,J,J;D	J,J;A(K)(J),J;a5:I$13,J,J;a6:I$2612,H,G;D	G,G;A(K)(G),G;I$2484,H,H;D	H,H;A(K)(H),H;I	H,J,H;I	G,H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn16688(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;I$2472,H,N;D	N,N;A(L)(N),N;O	N,a0;C	g,N;C	g,X;S	a1;a0:D	K,N;c(L)(N),N;P$23,N;AJ	EQ,N;C$1116,X;AB	EQ,X,g,X;I	J,N,J;a1:
C	F,m+0(FP)
D	G,G;A	N,(L)(G);C	J,K;C	X,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn16700(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a2;C	g,F
A F,r0+24(FP)
R(Q)
a2:P$0,F;AJ	NE,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn16765(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$908,H,L;D	L,L;C	L,64a;A(G)(L),H;C$9123030,K;C$1434,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C	32(F),G;C	64a,L;C	g,(G)(L)
A	l0+8(FP),L
I$60,L,N;D	N,N;A(G)(N),N;T	N,a2;I$916,L,L;D	L,L;C	L,64a;A(G)(L),H;C$9123030,K;C$1438,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),L;T	L,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(G),H;C	64a,K;C	g,(H)(K);a2:C$1,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn16777(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
P$2048,K;AE	a0;C$1,F;S	a4;a0:T	J,a1;C$1,F;S	a4;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a2;C$9123030,H;C$1623,K;C$8564287,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2
A	l0+8(FP),H
C$109,K;C$420,J;C	g,G;C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn16899(SB)
C	m+0(FP),N
A	40(N),N;T	N,a3;a2:C	g,F
A F,r0+24(FP)
R(Q)
a3:C	g,F;a4:
A F,r0+24(FP)
R(Q)

TEXT ·Fn16785(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
q(F),AI;C F,8a;V(H,K),16a;M ·gcasmFwdFn16966(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;T	F,a3;C	32(J),H
A	l1+12(FP),K
I$8,K,K;D	K,K;A(H)(K),H;T	H,a2;C	J,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C$9123030,H;C$1591,K;C$8594477,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0
A	l0+8(FP),H
C$50,K;C$110,J;C	g,G;C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn16899(SB)
C	m+0(FP),N
A	40(N),N;T	N,a1;a0:C	g,F
A F,r0+32(FP)
R(Q)
a1:C	g,F
A F,r0+32(FP)
R(Q)
a2:C$1,F
A F,r0+32(FP)
R(Q)
a3:C	g,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn16827(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),K;I$2008,H,J;D	J,J;c(K)(J),J;Ac$0,J,a0;I$224,H,J;D	J,J;A(K)(J),G;AG$512,G,G;A	G,(K)(J);I$952,H,J;D	J,J;A(K)(J),J;O	J,a0;I$1896,H,H;D	H,H;A(K)(H),H;I$784,H,H;D	H,H;A(K)(H),J;AG$1,J,J;A	J,(K)(H);a0:C$1,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn16908(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$96,H,J;D	J,J;A(K)(J),J;O	J,a0;C	g,H;S	a3;a0:I$332,H,J;D	J,J;A(K)(J),J;O	J,a1;C	g,H;S	a3;a1:I$324,H,J;D	J,J;A(K)(J),J;O	J,a2;C	g,H;S	a3;a2:I$116,H,J;D	J,J;I$60,H,H;D	H,H;A(K)(J),J;A(K)(H),H;O	H,a4;P$13,J;AJ	EQ,H;a3:C	H,F
A F,r0+16(FP)
R(Q)
a4:P$0,J;AJ	EQ,H;P$22,J;AJ	EQ,K;AG	K,H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn16952(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	K,H;C$1,K;C$1,J;C F,8a;A H,16a;C K,24a;A J,32a;M ·gcasmFwdFn18870(SB);A 40a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;T	F,a0;C$1,F;S	a3;a0:C	G,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9133899,H;C$964,K;C$9116070,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1
A	l0+8(FP),H
C$80,K;C$786691,J;C	g,G;C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn16899(SB)
C	m+0(FP),N
A	40(N),N;T	N,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	g,F;a3:
A F,r0+16(FP)
R(Q)

TEXT ·Fn17056(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,G;A(J)(G),G;D	K,L;A(J)(L),L;W	L,G,L;O	L,a0;T	G,a1;I$8,H,L;D	L,L;I$8,K,N;D	N,N;A(J)(L),L;A(J)(N),N;S	a3;a0:C	L,F
A F,r0+16(FP)
R(Q)
a1:I$4,H,H;D	H,H;A(J)(H),H;I$4,K,K;D	K,K;A(J)(K),K;W	K,H,L;S	a0;a2:W$1,G,G;I$1,L,L;I$1,N,N;a3:D	L,X;c(J)(X),X;D	N,f;c(J)(f),f;P	X,f;r	a4;P$1,G;r	a2;C	g,G;S	a5;a4:W	f,X,G;a5:T	G,a1;C	G,L;S	a0

TEXT ·Fn17072(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
C	32(F),J;D	H,G;A(J)(G),H;C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn17000(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;O	F,a0;C	g,F;S	a5;a0:C	32(J),L
A	l0+8(FP),N
I$4,N,N;D	N,N;A(L)(N),H;C	J,F
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17141(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a3;O	F,a1;C	g,F;S	a5;a1:
A	l4+24(FP),F
O	F,a2;C$1,F;S	a5;a2:C	32(L),G
A	l0+8(FP),N
I$8,N,N;D	N,N;A(G)(N),H;C	F,K
A	l5+28(FP),J
C	L,F;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17053(SB)
C	m+0(FP),G
A	40(G),G;T	G,a4;a3:C	g,F
A F,r0+32(FP)
R(Q)
a4:C$1,F;a5:
A F,r0+32(FP)
R(Q)

TEXT ·Fn17073(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),N;T	H,a0;I$4,L,X;D	X,X;A(N)(X),X;D	X,X;A(N)(X),X;D	H,H;A	X,(N)(H);a0:T	K,a1;I$8,L,H;D	H,H;A(N)(H),X;I$8,X,X;D	X,X;A(N)(X),X;D	K,K;A	X,(N)(K);A(N)(H),H;D	H,H;A(N)(H),H;D	J,K;A	H,(N)(K);a1:T	G,a2;I$4,L,H;D	H,H;A(N)(H),H;D	G,K;A	H,(N)(K);a2:C$1,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn17099(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),N;A	80(F),X;A	X,92a;W$16,X,f;A	f,80(F);W$4,X,f;D	f,f;C	f,96a;A	g,(N)(f);W$4,X,N;C	H,K;C	g,J;C	g,G;C	g,L;C	N,H;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn17100(SB);A 40a,F
C	m+0(FP),N
A	40(N),X;T	X,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:C	32(N),H;C	96a,K;A(H)(K),H;A	92a,K;A	K,80(N);P$0,F;AB	NE,H,g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn17163(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),J;D	H,H;A(J)(H),H;D	H,H;I$20,G,G;D	G,G;A(J)(H),H;A(J)(G),G;AZ$0,G,a0;O	H,a0;C$-1,F;S	aa;a0:D	G,G;C	g,L;W	H,L,N;A	80(F),X;P$0,H;AJ	LT,f;n	G>>1,f,G;P$0,G;AB	NE,N,H,H;D	H,H;C$7,F;S	a2;a1:W$1,F,F;C	f,H;C	N,L;a2:I	F,X,N;W$8,N,N;D	N,N;q	H,(J)(N);I$1,L,N;An$8,H,f;CBNZ	f,a1;AR$1,L;AE	a8;O	G,a3;q	H,H;P$0,H;AJ	LT,H;C	g,F;S	ac;a3:n$255,H,H;P$128,H;Ag	a4;C$1,H;C$255,F;S	ac;a4:AE	a5;C	g,H;C$255,F;S	ac;a5:P$2,N;AW	a7;W$1,L,H;n$3,L,G;P$3,H;AW	a6;W	L,X,H;I$3,H,H;C	g,F;C	g,f;S	ao;a6:C$1,F;C	g,H;S	aj;a7:C	g,F;S	ab;a8:O	K,a9;C$1,F;S	aa;a9:D	K,H;q	g,(J)(H);C$1,F;aa:
A F,r0+24(FP)
R(Q)
ab:C	g,H;W	F,H,H;C	H,G;C	F,H;C	G,F;ac:I	H,L,G;I$1,G,G;T	K,ag;D	K,f;q	F,(J)(f);n$1,F,f;I	H,K,H;AZ$0,N,ad;I	H,L,H;W$1,X,K;D	K,K;c(J)(K),K;n$255,F,N;l	K,N,K;I	K,f,K;D	H,N;q	K,(J)(N);u$8,K,$24,f;W$1,X,X;C	L,K;S	ae;ad:I	H,L,K;I$1,K,H;C	L,K;C	N,L;ae:T	K,af;W$2,X,K;W$2,H,H;S	ai;af:C	G,F;S	aa;ag:C	G,F;S	aa;ah:u$8,N,$24,f;W$2,L,L;W$2,K,K;W$2,H,H;ai:I$1,K,N;D	N,N;c(J)(N),N;l	N,F,N;n$255,N,N;I	f,N,N;I$1,H,X;D	X,X;q	N,(J)(X);D	K,X;c(J)(X),X;l	X,F,X;n$255,X,X;D	N,N;I	N>>8,X,N;D	H,X;q	N,(J)(X);P$2,L;r	ah;C	G,F;S	aa;aj:I	F,X,f;W	L,f,f;W$1,f,f;S	al;ak:W$1,G,G;I$1,f,f;al:D	f,k;c(J)(k),k;AG	k,H,H;P$1,G;r	ak;am:P$0,H;AJ	NE,F;S	ab;an:I$4,H,H;C	k,F;ao:D	H,k;c(J)(k),k;W$1,H,U;D	U,U;c(J)(U),U;W$2,H,Y;D	Y,Y;c(J)(Y),Y;W$3,H,Z;D	Z,Z;c(J)(Z),Z;AG	Z,f,f;AG	Y,f,f;AG	U,f,f;AG	f,k,f;I$4,F,k;n$-4,L,U;P	k,U;r	an;O	G,ap;C	f,H;S	am;ap:I$5,F,F;C	f,H;S	aj

TEXT ·Fn17164(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),G;A	80(F),L;A	L,68a;W$16,L,L;A	L,80(F);I$20,J,N;D	N,N;A(G)(N),N;D	K,X;A(G)(X),X;D	X,X;A(G)(X),X;D	L,f;A	X,(G)(f);n$2,N,G;P$0,G;C$9773439,G;C$9724437,N;AB	NE,G,N,K;C	L,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17237(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+32(FP)
R(Q)
a0:A	68a,H;A	H,80(G)
A F,r0+32(FP)
R(Q)

TEXT ·Fn17169(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),J;D	H,H;A(J)(H),H;D	H,H;I$20,G,G;D	G,G;C(J)(H),H;A(J)(G),G;AZ$0,G,a0;CBNZ	H,a0;C$-1,F;S	aa;a0:D	G,G;C	g,L;W	H,L,L;A	80(F),N;AC$0,H;AJ	LT,X;n	G>>1,X,G;P$0,G;AB	NE,L,H,H;C	g,F;C$7,L;S	a2;a1:W$1,L,L;C	f,H;C	X,F;a2:I	L,N,X;W$8,X,X;D	X,X;q	H,(J)(X);I$1,F,X;An$8,H,f;CBNZ	f,a1;AR$1,F;AE	a8;O	G,a3;q	H,H;P$0,H;AJ	LT,H;C	g,G;S	ac;a3:n$255,H,H;P$128,H;Ag	a4;C$1,H;C$255,G;S	ac;a4:AE	a5;C	g,H;C$255,G;S	ac;a5:P$2,X;AW	a7;W$1,F,H;n$3,F,G;P$3,H;AW	a6;W	F,N,H;I$3,H,H;C	g,L;C	g,f;S	ao;a6:C$1,H;C	g,L;S	aj;a7:C	g,H;S	ab;a8:O	K,a9;C$1,F;S	aa;a9:D	K,H;q	g,(J)(H);C$1,F;aa:
A F,r0+24(FP)
R(Q)
ab:C	g,G;W	H,G,G;ac:I	H,F,L;I$1,L,L;T	K,ag;D	K,f;q	G,(J)(f);n$1,G,f;I	H,K,H;AZ$0,X,ad;I	H,F,H;W$1,N,K;D	K,K;c(J)(K),K;n$255,G,X;l	K,X,K;I	K,f,K;D	H,X;q	K,(J)(X);u$8,K,$24,f;W$1,N,N;C	F,K;S	ae;ad:I	H,F,K;I$1,K,H;C	F,K;C	X,F;ae:T	K,af;W$2,N,K;W$2,H,H;S	ai;af:C	L,F;S	aa;ag:C	L,F;S	aa;ah:u$8,N,$24,f;W$2,F,F;W$2,K,K;W$2,H,H;ai:I$1,K,N;D	N,N;c(J)(N),N;l	N,G,N;n$255,N,N;I	f,N,N;I$1,H,X;D	X,X;q	N,(J)(X);D	K,X;c(J)(X),X;l	X,G,X;n$255,X,X;D	N,N;I	N>>8,X,N;D	H,X;q	N,(J)(X);P$2,F;r	ah;C	L,F;S	aa;aj:I	H,N,H;W	F,H,H;W$1,H,H;S	al;ak:W$1,G,G;I$1,H,H;al:D	H,f;c(J)(f),f;AG	f,L,L;P$1,G;r	ak;am:P$0,L;AJ	NE,H;S	ab;an:I$4,H,H;C	k,L;ao:D	H,k;c(J)(k),k;W$1,H,U;D	U,U;c(J)(U),U;W$2,H,Y;D	Y,Y;c(J)(Y),Y;W$3,H,Z;D	Z,Z;c(J)(Z),Z;AG	Z,f,f;AG	Y,f,f;AG	U,f,f;AG	f,k,f;I$4,L,k;n$-4,F,U;P	k,U;r	an;O	G,ap;C	f,L;S	am;ap:I$5,L,H;C	f,L;S	aj

TEXT ·Fn17170(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),G;A	80(F),L;A	L,68a;W$16,L,L;A	L,80(F);I$20,J,N;D	N,N;A(G)(N),N;D	K,X;A(G)(X),X;D	X,X;C(G)(X),X;D	L,f;C	X,(G)(f);n$2,N,G;P$0,G;C$9764125,G;C$9724124,N;AB	NE,G,N,K;C	L,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17237(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+32(FP)
R(Q)
a0:A	68a,H;A	H,80(G)
A F,r0+32(FP)
R(Q)

TEXT ·Fn17210(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),L;W$16,L,N;A	N,80(F);P$0,J;Af	a0;C	g,H;S	a1;a0:
C	F,m+0(FP)
A	L,68a;W$4,L,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17211(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a2;C	32(L),H;A	68a,K;W$4,K,J;D	J,J;A(H)(J),H;P$0,F;AB	GT,H,F,H;C	L,F;C	K,L;a1:A	L,80(F);C	H,F
A F,r0+24(FP)
R(Q)
a2:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn17217(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
P$0,K;AB	GT,K,g,G;P	G,J;AB	GT,G,J,J;T	J,a0
C	F,m+0(FP)
A	H,l0+8(FP)
S	a2;a0:C$1,F
A F,r0+24(FP)
R(Q)
a1:W$1,G,G;C	J,F
A	l0+8(FP),H
C	G,J;a2:A	J,68a;C$9718121,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn17213(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a4;P$1,F;r	a3;A	68a,G;P$1,G;r	a1;C$1,F
A F,r0+24(FP)
R(Q)
a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn17220(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a0;C	32(F),L;C	H,J;S	a2;a0:C	K,F
A F,r0+16(FP)
R(Q)
a1:C	X,H;a2:I$44,H,N;D	N,N;A(L)(N),X;O	X,a1;A	K,(L)(N);T	K,a3;I$48,K,N;D	N,N;A	H,(L)(N);a3:
C	F,m+0(FP)
A	J,68a;C$6,K;C	H,G;C	J,H;C	g,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17205(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a4;C	g,F
A F,r0+16(FP)
R(Q)
a4:A	68a,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn17283(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$52,H;C$9119283,K;C$126,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;T	F,a0;C	32(G),H;I$24,F,K;D	K,K;C	g,(H)(K);I$16,F,K;D	K,K;C	g,(H)(K);I$8,F,K;D	K,K;C	g,(H)(K);D	F,K;C	g,(H)(K);I$48,F,K;D	K,K
A	l0+8(FP),J
A	J,(H)(K);I$44,F,K;D	K,K;C$8,J;A	J,(H)(K);a0:
A F,r0+16(FP)
R(Q)
a1:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn17316(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;P$0,G;Af	a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C$1,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn17310(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;O	F,a0;C	g,F;S	a2;a0:C	32(J),J
A	l0+8(FP),H
A	l1+12(FP),K
a1:I$12,H,G;D	G,G;A	g,(J)(G);D	H,G;A(J)(G),G;D	G,G;A	K,(J)(G);I$4,H,H;D	H,H;P$0,K;AJ	NE,K;A	K,(J)(H);C$1,F;a2:
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn17369(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn17286(SB)
C	m+0(FP),F
A	40(F),K;O	K,a6
A	l3+20(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn17288(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a6;O	F,a0;C	32(K),H;C	g,F;S	a2;a0:A	F,68a;C	F,H;C	K,F
A	l1+12(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a6;O	F,a1;C	32(J),H;C	g,F;S	a2;a1:C	J,F
A	l0+8(FP),H
A	68a,K
A	l2+16(FP),J
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17368(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a6;C	32(G),H;a2:
A	l3+20(FP),K
T	K,a7;I$36,K,J;D	J,J;A(H)(J),G;T	G,a3;W$1,G,K;A	K,(H)(J);S	a7;a3:I$24,K,J;D	J,J;A(H)(J),G;W$1,G,G;A	G,(H)(J);I$32,K,J;D	J,J;A(H)(J),L;I$20,K,N;D	N,N;A(H)(N),N;I	G<<2,N,G;D	G,G;A(H)(G),G;P	L,G;AH	aj;I$12,K,N;D	N,N;A(H)(N),X;I	G,X,f;W	L,f,f;A	f,(H)(N);W$1,X,N;n$15,N,N;W	G,L,X;AZ$0,X,a5;W$1,X,X;T	N,a4;W$1,N,N;S	a5;a4:I$4,K,f;D	f,f;A(H)(f),k;I$320,k,k;D	k,k;A(H)(k),k;A	k,(H)(f);C$15,N;a5:I$1,G,f;P	f,L;AE	aj;S	ae;a6:C	g,F
A F,r0+24(FP)
R(Q)
a7:
A	l0+8(FP),K
I$4,K,J;D	J,J;A(H)(J),G;P$0,G;Ak	a8;D	K,L;A(H)(L),L;I	G<<2,L,L;W$4,L,L;S	ab;a8:O	G,a9;I$12,K,K;D	K,K;A	g,(H)(K);a9:
A F,r0+24(FP)
R(Q)
aa:W$1,G,G;W$4,L,L;ab:D	L,N;A(H)(N),N;O	N,ac;P$1,G;Af	aa;C	g,G;ac:A	G,(H)(J);S	a8;ad:W$2,X,X;C	L,N;ae:O	N,af;I$4,K,L;D	L,L;A(H)(L),N;I$320,N,N;D	N,N;A(H)(N),N;A	N,(H)(L);C$15,L;S	ag;af:W$1,N,L;ag:T	L,ah;W$1,L,L;S	ai;ah:I$4,K,N;D	N,N;A(H)(N),f;I$320,f,f;D	f,f;A(H)(f),f;A	f,(H)(N);C$15,L;ai:P$2,X;r	ad;aj:I$40,K,K;D	K,K;A	g,(H)(K);A	G,(H)(J);S	a7

TEXT ·Fn17372(SB),$80-12
E
C m+0(FP),F
q(F),AI;C$76,H;C$9121342,K;C$231,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;T	F,a0;C	32(G),H;I$68,F,K;D	K,K;A	g,(H)(K);I$16,F,K;D	K,K;A	g,(H)(K);I$8,F,K;D	K,K;C	g,(H)(K);D	F,K;C	g,(H)(K);I$20,F,K;I$36,F,J;D	J,J;A	g,(H)(J);I$28,F,J;D	J,J;C	g,(H)(J);D	K,K;C	g,(H)(K);I$40,F,K;I$56,F,J;D	J,J;A	g,(H)(J);I$48,F,J;D	J,J;C	g,(H)(J);D	K,K;C	g,(H)(K);I$72,F,K;D	K,K;C$1,J;A	J,(H)(K);I$60,F,K;D	K,K;C	g,(H)(K);a0:
A F,r0+8(FP)
R(Q)
a1:C	g,F
A F,r0+8(FP)
R(Q)

TEXT ·Fn17383(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,K,G;D	G,G;A(J)(G),J;O	J,a0;C	g,F;S	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	G,64a;C F,8a;V(H,K),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a5;T	F,a4;C	32(J),H
A	l0+8(FP),K
I$24,K,J;D	J,J;A	g,(H)(J);I$32,K,J;D	J,J;A	g,(H)(J);C	64a,J;A(H)(J),J
A	l1+12(FP),G
I$16,G,L;D	L,L;c(H)(L),L;W$1,J,N;AZ$2,L,a2;I$8,G,L;D	L,L;A(H)(L),L;P$0,L;Ak	a1;D	G,G;A(H)(G),G;C	g,F;C	g,X;S	aa;a1:C	g,F;S	a8;a2:O	J,a3;C	g,J;S	a7;a3:D	G,J;A(H)(J),J;I	N<<2,J,J;D	J,J;A(H)(J),J;u$16,J,$16,G;P$0,G;C$16,L;AB	NE,L,g,L;AB	NE,G,J,G;u$8,G,$24,X;P$0,X;C$8,f;AB	NE,f,g,f;AB	NE,X,G,G;u$4,G,$28,X;P$0,X;C$4,k;AB	NE,k,g,k;AB	NE,X,G,G;u$2,G,$30,X;P$0,X;C$2,U;AB	NE,U,g,U;AB	NE,X,G,G;P$0,J;AJ	NE,J;AG	N<<5,J,J;AG	L,J,J;AG	f,J,J;AG	k,J,J;AG	U,J,J;P$1,G;AJ	HI,G;I	G,J,J;S	a7;a4:C	g,F;S	a6;a5:C	g,F
A F,r0+16(FP)
R(Q)
a6:
A F,r0+16(FP)
R(Q)
a7:I$44,K,G;D	G,G;A	g,(H)(G);I$40,K,K;D	K,K;A	J,(H)(K);C$1,F;S	a6;a8:P$0,J;AB	NE,F,g,J;S	a7;a9:W$1,L,L;I$4,G,G;W$1,N,N;C	Y,F;aa:D	G,f;A(H)(f),f;u$16,f,$16,k;P$0,N;C$-1,U;AB	NE,F,U,Y;P$0,k;AB	NE,k,f,Z;u$8,Z,$24,d;P$0,d;AB	NE,d,Z,Z;u$4,Z,$28,j;P$0,j;AB	NE,j,Z,Z;u$2,Z,$30,s;P$0,s;AB	NE,s,Z,Z;P$0,k;T	N,ab;C	g,f;S	ac;ab:C$16,k;AB	NE,k,g,z;P$0,d;C$8,d;AB	NE,d,g,y;P$0,j;C$4,j;AB	NE,j,g,AP;P$0,s;C$2,s;AB	NE,s,g,AL;P$0,f;AJ	NE,f;AG	f,z,f;AG	y,f,f;AG	AP,f,f;AG	AL,f,f;P$1,Z;AJ	HI,Z;I	Z,f,f;ac:Ay	Y,k;n$32,k,k;I	X,k,X;I	X,f,X;P$1,L;r	a9;C	X,F;S	a8

TEXT ·Fn17387(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;AZ$31,J,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9122319,H;C$86,K;C$8505005,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$3,H;C$119,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	g,F
A F,r0+24(FP)
R(Q)
a0:
A	H,l0+8(FP)
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17388(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;C	32(G),H
A	l0+8(FP),K
I$4,K,J;D	J,J;A(H)(J),G;P$0,G;Ak	a2;D	K,L;A(H)(L),L;I	G<<2,L,L;W$4,L,L;S	a5;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:O	G,a3;I$12,K,K;D	K,K;A	g,(H)(K);a3:
A F,r0+24(FP)
R(Q)
a4:W$1,G,G;W$4,L,L;a5:D	L,N;A(H)(N),N;O	N,a6;P$1,G;Af	a4;C	g,G;a6:A	G,(H)(J);S	a2

TEXT ·Fn17389(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;AZ$31,J,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9122319,H;C$155,K;C$8504981,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$3,H;C$119,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	g,F
A F,r0+24(FP)
R(Q)
a0:
A	H,l0+8(FP)
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17390(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;C	32(G),H
A	l0+8(FP),K
I$4,K,J;D	J,J;A(H)(J),G;P$0,G;Ak	a2;D	K,L;A(H)(L),L;I	G<<2,L,L;W$4,L,L;S	a5;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:O	G,a3;I$12,K,K;D	K,K;A	g,(H)(K);a3:
A F,r0+24(FP)
R(Q)
a4:W$1,G,G;W$4,L,L;a5:D	L,N;A(H)(N),N;O	N,a6;P$1,G;Af	a4;C	g,G;a6:A	G,(H)(J);S	a2

TEXT ·Fn1740(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;W$8,H,N;D	N,N;A(L)(N),N;T	N,a2
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
I$8,K,X;D	X,X;C(L)(X),f;CBNZ	f,a0;A	N,80a;C	X,96a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),L;C	96a,K;C(L)(K),f
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	80a,N;a0:I$16,N,X;D	X,X;A(L)(X),X;I$12,N,N;D	N,N;A(L)(N),N;AG	f,N,N;I	N<<2,X,N;D	N,N;A(L)(N),N;AR$1,N;AE	a1;I	X,N,N;I$24,N,k;D	k,k;A(L)(k),k;P	k,K;AE	a4;A	X,76a;C	f,88a;S	a6;a1:C	g,N;S	a4;a2:C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn13568(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a3;C	g,F
A F,r0+24(FP)
R(Q)
a3:
A F,r0+24(FP)
R(Q)
a4:T	N,a2;T	G,a5;I$8,G,H;D	H,H;A	g,(L)(H);D	G,H;C	g,(L)(H);a5:C	g,F
A F,r0+24(FP)
R(Q)
a6:I$16,N,U;D	U,U;C(L)(U),U;AC	U,f;r	a7;T	k,a7;I$16,k,U;D	U,U;A(L)(U),U;I$16,K,Y;D	Y,Y;A(L)(Y),Y;P	U,Y;r	a7;A	N,84a;I$20,k,H;I$20,K,K;C	U,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),G
C	32(G),L;T	F,a9;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	84a,N;A	76a,X;C	88a,f;a7:I$12,N,N;D	N,N;A(L)(N),N;AR$1,N;AE	a8;I	X,N,N;I$24,N,k;D	k,k;A(L)(k),k;P	k,K;r	a6;S	a4;a8:C	g,N;S	a4;a9:C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	84a,N;S	a4

TEXT ·Fn1745(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C F,8a;A H,16a;M ·gcasmFwdFn1744(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;A	F,60a;C	32(K),J;I$56,F,G;D	G,G;c(J)(G),J;T	J,a0;C	G,64a;I$48,F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J;C	64a,G;A	g,(J)(G);A	60a,F
C	m+0(FP),K
a0:W$16,F,H;C	K,F;C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn1440(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;I$8,F,L;D	L,L;c(G)(L),G;T	G,a3;C	L,64a;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	32(K),H;C	64a,K;A	g,(H)(K);a3:A	60a,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn17461(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;O	G,a0;C	g,F;S	a2;a0:C	32(F),L;D	G,G;A(L)(G),G;O	G,a1;C	g,F;S	a2;a1:
C	F,m+0(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
I$20,G,G;D	G,G;C	G,64a;A(L)(G),H;C$9130604,K;C$171,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),L;O	L,a3;C	32(G),H;C	64a,K;A	g,(H)(K)
A	l2+16(FP),K
D	K,K;A	g,(H)(K)
A	l1+12(FP),K
D	K,K;A	g,(H)(K);C$1,F;a2:
A F,r0+24(FP)
R(Q)
a3:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn17512(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$8,H,J;D	J,J;A(K)(J),J;O	J,a0;C$24,F;S	a2;a0:P$1,J;r	a1;C$20,F;S	a2;a1:P$5,J;r	a3;I$4,H,J;D	J,J;A(K)(J),H;C$36,F;a2:I$4,H,H;D	H,H;A(K)(H),H;I	F,H,H;D	H,H;A(K)(H),H;S	a4;a3:C	g,H;a4:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn17515(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;T	G,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9120591,H;C$520,K;C$8412421,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$46,H;C$124,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1
R(Q)
a0:
A	K,l1+12(FP)
I$4,H,K;D	K,K;C	K,64a;A(J)(K),K;I$20,K,K;D	K,K;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn18570(SB)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:
R(Q)
a2:C	32(K),F;C	64a,H;A(F)(H),H;I$20,H,H;D	H,H
A	l1+12(FP),K
A	K,(F)(H)
R(Q)

TEXT ·Fn17597(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a0;C	32(F),G;D	H,L;A(G)(L),L;I$36,L,L;D	L,L;A(G)(L),G;w	56(F),(L,N);AC	N,G;AH	a4;I	G<<4,L,G;w(G),(G,t);C	Ty2(SB),L;AC	L,G;r	a3;C(t),G;C	g,J;M(G)
C	m+0(FP),G
A	40(G),G;O	G,a1
A F,r0+16(FP)
R(Q)
a0:C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9134044,H;C$254,K;C$9077791,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$14,H;C$105,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;T	L,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AK$0

TEXT ·Fn17616(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;I$8,H,L;D	L,L;A(G)(L),H;C$9129746,K;C$294,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C	32(F),K
A	l0+8(FP),J
I$44,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn18570(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),G
A	l0+8(FP),L
I$4,L,L;D	L,L;A(G)(L),H;C$9129746,K;C$296,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1
A	l0+8(FP),H
C$9129746,K;C$297,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;O	G,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn17644(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$4,H,K;D	K,K;A(F)(K),K;I$8,H,J;D	J,J;A(F)(J),G;P	K,G;Ak	a0;D	H,H;A(F)(H),H;I	K<<2,H,H;S	a2;a0:
R(Q)
a1:I$4,H,H;a2:D	H,G;A	g,(F)(G);I$1,K,K;A(F)(J),G;P	K,G;Af	a1;S	a0

TEXT ·Fn1771(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a0;T	K,a0;C	32(F),J;I$32,K,G;D	G,G;A(J)(G),G;I$32,H,L;D	L,L;A(J)(L),L;P	G,L;r	a0;I$4,K,G;D	G,G;A(J)(G),G;P$9,G;r	a1;C$-1,F
A F,r0+16(FP)
R(Q)
a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:P	H,K;AE	a2;I$20,H,H;D	H,H;A(J)(H),H;O	H,a1;S	a0;a2:C$-1,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn17757(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a4
C	F,m+0(FP)
C	32(F),L;D	H,N;A(L)(N),N;I$52,N,X;D	X,X;A(L)(X),X;O	X,a0;I$48,N,N;D	N,N;A(L)(N),L;T	L,a2;S	a1;a0:C	X,L;a1:w	56(F),(J,G);A	L,L;AC	G,L;AH	a6;I	L<<4,J,J;w(J),(J,t);C	Ty3(SB),G;AC	G,J;r	a5
A	H,l0+8(FP)
C(t),K;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a3
A	l0+8(FP),H
a2:C$24,K;C$9134136,J;C$793,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),L
A	40(L),L;T	L,a4;a3:
R(Q)
a4:
R(Q)
a5:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);AK$0

TEXT ·Fn17814(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),N;I$80,H,X;D	X,X;A(N)(X),N;O	N,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9121321,H;C$200,K;C$8784666,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$16,H;C$111,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	g,F
A F,r0+32(FP)
R(Q)
a0:C	K,H;C	J,K;C	G,J;C	N,G;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn17366(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;T	N,a2;a1:C	g,F
A F,r0+32(FP)
R(Q)
a2:
A F,r0+32(FP)
R(Q)

TEXT ·Fn17815(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),N;I$80,H,X;D	X,X;A(N)(X),N;O	N,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9121321,H;C$211,K;C$8637542,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$16,H;C$111,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	g,F
A F,r0+24(FP)
R(Q)
a0:C	K,H;C	J,K;C	G,L;C	N,G;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn17366(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;T	N,a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:
A F,r0+24(FP)
R(Q)

TEXT ·Fn17817(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;I$80,H,N;D	N,N;A(L)(N),L;O	L,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9121321,H;C$271,K;C$8982861,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$16,H;C$111,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	g,F
A F,r0+24(FP)
R(Q)
a0:C	K,H;C	J,K;C	L,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17342(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:
A F,r0+24(FP)
R(Q)

TEXT ·Fn17818(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;I$80,H,N;D	N,N;A(L)(N),L;O	L,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9121321,H;C$282,K;C$8983560,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$16,H;C$111,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	g,F
A F,r0+24(FP)
R(Q)
a0:C	K,H;C	J,K;C	L,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·Fn17369(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:
A F,r0+24(FP)
R(Q)

TEXT ·Fn17819(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),J;I$84,H,G;D	G,G;A(J)(G),J;O	J,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9121321,H;C$293,K;C$8927037,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$16,H;C$111,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	g,F
A F,r0+24(FP)
R(Q)
a0:C	K,H;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:P$0,F;AJ	NE,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn1785(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;T	K,a0;C	32(F),L;I$8,K,N;D	N,N;A(L)(N),L;S	a1;a0:C	g,L;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l2+16(FP)
C	J,K;C	L,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn15437(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a3;T	F,a2;C	32(G),L;I$4,F,N;D	N,N;A(L)(N),N;P$16,N;AE	a2;I$12,F,K;D	K,K;A(L)(K),H;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn1767(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	F,G;a2:C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn15420(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a4;a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:
A F,r0+24(FP)
R(Q)

TEXT ·Fn17853(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a3;C	32(F),K;D	H,J;A(K)(J),G;W$1,G,L;A	L,(K)(J);P$1,G;Ak	a0;C$1,F;S	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
I$4,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a2;A	F,68a;C	K,F
A	l0+8(FP),H
C$9125165,K;C$50,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2;A	68a,F;a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:C$1,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn17895(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;O	K,a0;C	g,G;S	a1;a0:C	32(F),G;I$40,K,L;D	L,L;A(G)(L),G;a1:
C	F,m+0(FP)
C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn18764(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a3;C	32(K),J
A	l0+8(FP),G
D	G,G;A(J)(G),J;C	F,H;C	K,F;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn18772(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;O	F,a2;C	32(J),H;S	a5;a2:C	F,H
A	l0+8(FP),K
C	J,F
A	l1+12(FP),J
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17882(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a4;a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:O	F,a6;C	32(G),H;a5:
A	l2+16(FP),K
I$20,K,K;D	K,K;c(H)(K),J;AG$1,J,J;q	J,(H)(K);C	g,F;a6:
A F,r0+24(FP)
R(Q)

TEXT ·Fn17932(SB),$48-12
E
C m+0(FP),F
q(F),AI;C F,8a;M ·gcasmFwdFn17915(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a3;O	F,a0;C	g,H;S	a2;a0:C	32(H),H;I$576,F,K;D	K,K;A(H)(K),K;I$580,F,J;D	J,J;A(H)(J),J;P	K,J;AE	a1;I	K<<2,F,K;I$64,K,K;D	K,K;A(H)(K),J;I$1,J,J;A	J,(H)(K);a1:AJ	NE,H;a2:C	H,F
A F,r0+8(FP)
R(Q)
a3:C	g,F
A F,r0+8(FP)
R(Q)

TEXT ·Fn1796(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$72,H,G;D	G,G;A(J)(G),G;T	G,a2;I$8,G,L;D	L,L;c(J)(L),L;D	K,N;ROR$4,N,X;Ac$2,L,a0;I$16,G,L;D	L,L;A(J)(L),L;I$12,G,f;D	f,f;A(J)(f),f;AG	N@>4,f,N;I	N<<2,L,N;D	N,N;A(J)(N),N;AR$1,N;r	a6;C	g,L;S	a5;a0:I$20,G,L;D	L,L;D(J)(L),L;AC	X,L;Ag	a1;I$16,G,L;D	L,L;A(J)(L),L;I	X<<4,L,L;I$8,L,N;D	N,N;c(J)(N),N;O	N,a5;a1:C	g,K;S	a3;a2:
R(Q)
a3:T	K,a2
C	F,m+0(FP)
A	H,l0+8(FP)
D	K,L;A(J)(L),J;A	J,52a;C	G,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn13308(SB)
C	m+0(FP),F
A	40(F),J;O	J,a4
A	l0+8(FP),H
A	52a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn1799(SB)
C	m+0(FP),F
A	40(F),J;O	J,a4;A	52a,H;C F,8a;A H,16a;M ·gcasmFwdFn15359(SB)
C	m+0(FP),K
A	40(K),K;T	K,a2;a4:
R(Q)
a5:C	L,K;S	a3;a6:I	L,N,N;I$16,N,f;D	f,f;C(J)(f),f;AC	X,f;r	a7;I$24,N,f;D	f,f;A(J)(f),f;T	f,a8;a7:I$12,N,N;D	N,N;A(J)(N),N;AR$1,N;r	a6;C	g,L;S	a5;a8:C	N,K;S	a3

TEXT ·Fn17985(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;Ac$10,G,a0;I$12,H,K;D	K,K;C	K,64a;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn18622(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J;C	64a,G;A	g,(J)(G)
A	l0+8(FP),H
a0:C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn17980(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
C$24,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
C$9121063,K;C$116,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;T	G,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn17990(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a1
A	H,l0+8(FP)
A	K,l1+12(FP)
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;Ac$10,G,a0;I$12,H,K;D	K,K;C	K,64a;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn18622(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),J;C	64a,G;A	g,(J)(G)
A	l0+8(FP),H
a0:C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn17980(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2
A	l0+8(FP),H
C$24,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2
A	l0+8(FP),H
A	l1+12(FP),K
a1:C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17987(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a3;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:
A F,r0+16(FP)
R(Q)

TEXT ·Fn17993(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17994(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1
A	l0+8(FP),H
T	H,a3;A	F,76a;C	32(G),J;I$8,H,L;D	L,L;A(J)(L),L;Ac$10,L,a0;I$12,H,K;D	K,K;C	K,80a;A(J)(K),H;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn18622(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J;C	80a,G;A	g,(J)(G)
A	l0+8(FP),H
C	F,G;a0:C	G,F;C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn17980(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
C$24,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),J
A	40(J),J;T	J,a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:A	76a,F;a3:
A F,r0+24(FP)
R(Q)

TEXT ·Fn18057(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),L;W$32,G,G;A	G,80(F);D	J,G;A(L)(G),G;n$255,H,N;P	N,G;r	a1;I$8,J,G;D	G,G;I$4,J,J;D	J,J;A(L)(J),J;w	56(F),(N,X);A(L)(G),G;AC	X,J;AH	a4;I	J<<4,N,J;w(J),(J,t);C	Ty8(SB),H;AC	H,J;r	a3
C	F,m+0(FP)
C(t),J;C	K,H;C	G,K;M(J)
C	m+0(FP),J
A	40(J),G;T	G,a2
R(Q)
a1:C	F,J;a2:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a3:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn18110(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a2
A	H,l0+8(FP)
C	32(F),J;I$12,H,G;D	G,G;A(J)(G),G;T	G,a0;I$24,G,L;D	L,L;C$11357,N;A	N,(J)(L);a0:
C	F,m+0(FP)
C	G,H;C$11358,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),G
A	l0+8(FP),L
I$24,L,L;D	L,L;A(G)(L),H;C$9128963,K;C$700,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1
A	l0+8(FP),K
I$28,K,H;C F,8a;A H,16a;M ·gcasmFwdFn18937(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9128963,K;C$702,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;T	G,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn18152(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$12,H,J;D	J,J;A(K)(J),J;T	J,a3;I$4,J,G;D	G,G;A(K)(G),G;I$16,J,L;D	L,L;c(K)(L),L;W$1,G,N;AZ$2,L,a1;I$8,J,L;D	L,L;A(K)(L),L;P$0,L;Ak	a0;D	J,J;A(K)(J),J;C	g,F;C	g,X;S	aq;a0:C	g,F;S	ao;a1:O	G,a2;C	g,J;S	an;a2:D	J,J;A(K)(J),J;I	N<<2,J,J;D	J,J;A(K)(J),J;u$16,J,$16,G;P$0,G;C$16,L;AB	NE,L,g,X;AB	NE,G,J,G;u$8,G,$24,f;P$0,f;C$8,k;AB	NE,k,g,U;AB	NE,f,G,G;u$4,G,$28,f;P$0,f;C$4,Y;AB	NE,Y,g,Z;AB	NE,f,G,G;u$2,G,$30,f;P$0,f;C$2,d;AB	NE,d,g,j;AB	NE,f,G,G;P$0,J;AJ	NE,J;AG	N<<5,J,J;AG	X,J,J;AG	U,J,J;AG	Z,J,J;AG	j,J,J;P$1,G;AJ	HI,G;I	G,J,J;S	an;a3:I$64,H,J;D	J,J;A(K)(J),J;P$0,J;C$-1,F;AB	NE,J,F,J;a4:I$8,H,H;D	H,H;A(K)(H),H;T	H,a8;I$4,H,G;D	G,G;A(K)(G),G;I$16,H,L;D	L,L;c(K)(L),L;W$1,G,N;AZ$2,L,a6;I$8,H,L;D	L,L;A(K)(L),L;P$0,L;Ak	a5;D	H,H;A(K)(H),H;C	g,X;C	g,f;S	ak;a5:C	g,F;S	ai;a6:O	G,a7;C	g,H;S	a9;a7:D	H,H;A(K)(H),H;I	N<<2,H,H;D	H,H;A(K)(H),H;u$16,H,$16,K;P$0,K;C$16,G;AB	NE,G,g,G;AB	NE,K,H,K;u$8,K,$24,L;P$0,L;C$8,X;AB	NE,X,g,X;AB	NE,L,K,K;u$4,K,$28,L;P$0,L;C$4,f;AB	NE,f,g,f;AB	NE,L,K,K;u$2,K,$30,L;P$0,L;C$2,k;AB	NE,k,g,k;AB	NE,L,K,K;P$0,H;AJ	NE,H;AG	N<<5,H,H;AG	G,H,H;AG	X,H,H;AG	f,H,H;AG	k,H,H;P$1,K;AJ	HI,K;I	K,H,H;S	a9;a8:
A F,r0+16(FP)
R(Q)
a9:C$15359,K;P	K,H;Ak	aa;C$256,F;S	af;aa:C$7679,K;P	K,H;Ak	ab;C$192,F;S	af;ab:P$3071,H;Ak	ac;C$128,F;S	af;ac:P$2047,H;Ak	ad;C$112,F;S	af;ad:P$1024,H;AT	ae;C	g,F;S	ah;ae:C$80,F;af:AR$1,J;AE	ah;P$160,J;AT	ag;C	g,F;S	ah;ag:u$1,J,$31,H;P	H,F;AB	HI,H,F,F;ah:
A F,r0+16(FP)
R(Q)
ai:P$0,G;AB	NE,F,g,H;S	a9;aj:W$1,L,L;I$4,H,H;W$1,N,N;ak:D	H,k;A(K)(k),k;u$16,k,$16,U;P$0,N;AB	NE,X,F,X;P$0,U;AB	NE,U,k,Y;u$8,Y,$24,Z;P$0,Z;AB	NE,Z,Y,Y;u$4,Y,$28,d;P$0,d;AB	NE,d,Y,Y;u$2,Y,$30,j;P$0,j;AB	NE,j,Y,Y;P$0,U;T	N,al;C	g,k;S	am;al:C$16,U;AB	NE,U,g,s;P$0,Z;C$8,Z;AB	NE,Z,g,z;P$0,d;C$4,d;AB	NE,d,g,y;P$0,j;C$2,j;AB	NE,j,g,AP;P$0,k;AJ	NE,k;AG	k,s,k;AG	k,z,k;AG	k,y,k;AG	k,AP,k;P$1,Y;AJ	HI,Y;I	Y,k,k;am:Ay	X,U;n$32,U,U;I	f,U,f;I	f,k,f;P$1,L;r	aj;C	f,F;S	ai;an:C$-1,F;S	a4;ao:P$0,G;AB	NE,F,g,J;S	an;ap:W$1,L,L;I$4,J,J;W$1,N,N;C	Y,F;aq:D	J,f;A(K)(f),f;u$16,f,$16,k;P$0,N;C$-1,U;AB	NE,F,U,Y;P$0,k;AB	NE,k,f,Z;u$8,Z,$24,d;P$0,d;AB	NE,d,Z,Z;u$4,Z,$28,j;P$0,j;AB	NE,j,Z,Z;u$2,Z,$30,s;P$0,s;AB	NE,s,Z,Z;P$0,k;T	N,ar;C	g,f;S	as;ar:C$16,k;AB	NE,k,g,z;P$0,d;C$8,d;AB	NE,d,g,y;P$0,j;C$4,j;AB	NE,j,g,AP;P$0,s;C$2,s;AB	NE,s,g,AL;P$0,f;AJ	NE,f;AG	f,z,f;AG	f,y,f;AG	f,AP,f;AG	f,AL,f;P$1,Z;AJ	HI,Z;I	Z,f,f;as:Ay	Y,k;n$32,k,k;I	X,k,X;I	X,f,X;P$1,L;r	ap;C	X,F;S	ao

TEXT ·Fn18189(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$12,H,G;D	G,G;C	G,80a;A(J)(G),G;A	G,68a;I$8,G,G;I$12,K,L;D	L,L;C	L,72a;A(J)(L),L;A	L,64a;I$8,L,L;I$8,H,N;D	N,N;D	G,G;A(J)(G),H;D	L,G;A(J)(G),K;A(J)(N),J;A	J,60a;C F,8a;V(H,K),16a;M ·gcasmFwdFn17326(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;T	F,a0;C	g,J;S	a3;a0:A	68a,L;I$16,L,L;D	L,L;A(G)(L),H;A	64a,L;I$16,L,L;D	L,L;A(G)(L),K;C	J,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn17326(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;T	F,a1;C	g,J;S	a3;a1:A	60a,L;C$24179644,N;P	N,L;AE	a2;C$1,J;S	a3;a2:A	68a,L;I$12,L,L;D	L,L;A(G)(L),H;A	64a,L;I$12,L,L;D	L,L;A(G)(L),K;C	J,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn17326(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;P$0,F;AJ	EQ,J;a3:T	J,a7;C	72a,H;A(G)(H),H;I$68,H,H;D	H,H;A(G)(H),H;C	80a,K;A(G)(K),K;I$68,K,K;D	K,K;A(G)(K),K;P$0,K;AB	NE,H,g,J;T	J,a5;I$12,H,J;D	J,J;A(G)(J),J;I$12,K,L;D	L,L;A(G)(L),L;P$0,J;C$-1,N;C$1,X;AB	NE,N,X,f;P	J,L;r	a9;I$4,H,L;D	L,L;A(G)(L),L;I$4,K,k;D	k,k;A(G)(k),k;P	L,k;Aw	a9;P$0,J;AB	NE,X,N,J;P	L,k;Af	aa;P$0,L;Ak	a4;D	H,H;A(G)(H),H;D	K,K;A(G)(K),K;I	L<<2,H,H;I	L<<2,K,K;W$4,H,H;W$4,K,K;I$1,L,L;S	ac;a4:C	g,H;S	a8;a5:T	H,a6;C$-1,H;S	a8;a6:AJ	NE,H;S	a8;a7:C	g,F
A F,r0+16(FP)
R(Q)
a8:P$0,H;AJ	EQ,F
A F,r0+16(FP)
R(Q)
a9:C	f,H;S	a8;aa:C	J,f;S	a9;ab:W$4,H,H;W$4,K,K;ac:D	H,N;A(G)(N),N;D	K,X;A(G)(X),X;P	N,X;AW	a9;AU	aa;W$1,L,L;P$2,L;AT	ab;C	g,H;S	a8

TEXT ·Fn18205(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$12,H,G;D	G,G;A(J)(G),H;I$68,H,G;D	G,G;A(J)(G),K;O	K,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9128737,H;C$433,K;C$8810416,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$5,H;C$125,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	g,F
A F,r0+16(FP)
R(Q)
a0:C F,8a;V(H,K),16a;M ·gcasmFwdFn18135(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:
A F,r0+16(FP)
R(Q)

TEXT ·Fn18237(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;T	H,a2;P$2,H;AE	a0;C$1,F;S	a1;a0:C	32(F),J;D	K,K;C	K,64a;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn18226(SB)
C	m+0(FP),K
A	40(K),J;O	J,a3;C	32(K),H;C	64a,K;A	g,(H)(K);C$2,F;a1:
A F,r0+24(FP)
R(Q)
a2:
A	K,l1+12(FP)
C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn18225(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;T	J,a4;a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:C	32(K),H
A	l1+12(FP),K
D	K,K;A	F,(H)(K);P$0,F;C$2,H;AB	NE,H,g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn18265(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$12,K,L;D	L,L;A(G)(L),G;O	G,a0;C	g,K;S	a1;a0:
A	H,l0+8(FP)
C	G,H;C$135,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn18239(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;T	F,a3
A	l0+8(FP),H
C	F,K;C	J,F;a1:A	K,68a;C	K,J;C$116,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;O	F,a4;C	G,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn18226(SB)
C	m+0(FP),K
A	40(K),K;T	K,a3;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:C	g,F;a4:
A F,r0+16(FP)
R(Q)

TEXT ·Fn18290(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$12,H,G;D	G,G;A(J)(G),G;I$8,G,G;D	G,G;A(J)(G),H;O	H,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$9128758,H;C$447,K;C$8810223,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$16,H;C$124,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	g,F
A F,r0+16(FP)
R(Q)
a0:C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn17633(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:
A F,r0+16(FP)
R(Q)

TEXT ·Fn1833(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$48,H,J;D	J,J;A(K)(J),K;A	K,52a;W$80,K,H;C F,8a;A H,16a;M ·gcasmFwdFn1813(SB)
C	m+0(FP),K
A	40(K),J;O	J,a3;C	32(K),F
A	l0+8(FP),H
I$80,H,K;D	K,K;A	52a,J;W$60,J,G;D	G,G;W$72,J,L;D	L,L;c(F)(L),N;A(F)(K),K;A(F)(G),G;AZ$2,N,a1;P	K,G;AU	a0;C	K,N;S	a7;a0:W$64,J,N;D	N,N;A(F)(N),N;I	K<<4,N,N;I$8,N,N;C	K,X;S	aq;a1:P	K,G;AU	a2;C	K,N;S	a7;a2:W$64,J,N;D	N,N;A(F)(N),N;I	K<<5,N,N;I$8,N,N;C	K,X;S	a5;a3:
R(Q)
a4:I$32,N,N;a5:D	N,f;c(F)(f),f;O	f,a6;I$1,K,K;P	K,G;r	a4;S	ao;a6:C	X,N;a7:I$80,H,H;P	N,K;r	a9;D	H,H;A(F)(H),K;A(F)(L),L;AZ$2,L,a8;P	G,K;AH	aa;W$64,J,N;D	N,N;A(F)(N),N;I	K<<4,N,N;I$8,N,N;S	an;a8:P	G,K;AH	aa;W$64,J,N;D	N,N;A(F)(N),N;I	K<<5,N,N;I$8,N,N;S	ac;a9:D	H,H;A	K,(F)(H)
R(Q)
aa:
R(Q)
ab:I$32,N,N;ac:D	N,X;c(F)(X),X;O	X,ad;I$1,K,K;P	K,G;r	ab;S	aa;ad:P	G,K;AH	aa;W$1,G,N;AZ$2,L,ae;P	N,K;AE	af;W$64,J,J;D	J,J;A(F)(J),J;I	K<<4,J,J;I$24,J,J;I$1,K,K;S	ak;ae:P	N,K;AE	af;W$64,J,J;D	J,J;A(F)(J),J;I	K<<5,J,J;I$40,J,J;I$1,K,K;S	ah;af:A	G,(F)(H);S	aa;ag:I$32,J,J;ah:D	J,L;c(F)(L),L;O	L,ai;I$1,K,K;P	K,G;r	ag;S	af;ai:C	K,G;S	af;aj:I$16,J,J;ak:D	J,L;c(F)(L),L;O	L,al;I$1,K,K;P	K,G;r	aj;S	af;al:C	K,G;S	af;am:I$16,N,N;an:D	N,X;c(F)(X),X;O	X,ad;I$1,K,K;P	K,G;r	am;S	aa;ao:C	X,N;C	G,K;S	a7;ap:I$16,N,N;aq:D	N,f;c(F)(f),f;O	f,ar;I$1,K,K;P	K,G;r	ap;S	ao;ar:C	X,N;S	a7

TEXT ·Fn18403(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A	80(F),L;A	96(F),N;W	N,L,N;C	32(F),X;P$65536,N;AT	a0;M Hp18(SB);S	a6;a0:W$32,L,L;A	L,80(F);O	H,a1;C	g,H;S	a2;a1:I$4,H,L;D	L,L;D	H,N;A(X)(N),N;I$36,N,N;D	N,N;A(X)(N),N;w	56(F),(f,k);A(X)(L),H;AC	k,N;AH	a5;I	N<<4,f,L;w(L),(L,t);C	Ty12(SB),N;AC	N,L;r	a4
C	F,m+0(FP)
C(t),L;M(L)
C	m+0(FP),L
A	40(L),N;O	N,a3;C	F,H;C	L,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+24(FP)
R(Q)
a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn18404(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);D	H,J;A(G)(J),J;I$60,J,J;D	J,J;A(G)(J),J;O	J,a1;C$1,H;S	a2;a1:I$4,H,L;D	L,L;w	56(F),(N,X);A(G)(L),H;AC	X,J;AH	a5;I	J<<4,N,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn18408(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a8;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$44,H,J;D	J,J;A(G)(J),J;O	J,a1;C	g,H;S	a4;a1:D	H,L;A(G)(L),L;O	L,a2;C	g,G;S	a3;a2:I$108,L,L;D	L,L;A(G)(L),G;a3:w	56(F),(L,N);AC	N,J;AH	a7;I	J<<4,L,J;w(J),(J,t);C	Ty4(SB),H;AC	H,J;r	a6
C	F,m+0(FP)
C(t),J;C	g,H;C	G,K;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a5;C	F,H;C	J,F;a4:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a5:C	g,F
A F,r0+16(FP)
R(Q)
a6:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AK$0;S	a8

TEXT ·Fn18409(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a8;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$48,H,J;D	J,J;A(G)(J),J;O	J,a1;C	g,H;S	a4;a1:D	H,L;A(G)(L),L;O	L,a2;C	g,G;S	a3;a2:I$108,L,L;D	L,L;A(G)(L),G;a3:w	56(F),(L,N);AC	N,J;AH	a7;I	J<<4,L,J;w(J),(J,t);C	Ty4(SB),H;AC	H,J;r	a6
C	F,m+0(FP)
C(t),J;C	g,H;C	G,K;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a5;C	F,H;C	J,F;a4:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a5:C	g,F
A F,r0+16(FP)
R(Q)
a6:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AK$0;S	a8

TEXT ·Fn18426(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$48,H,J;D	J,J;A(G)(J),J;O	J,a1;C	g,H;S	a2;a1:I$52,H,L;D	L,L;I$96,J,J;D	J,J;A(G)(J),J;w	56(F),(N,X);A(G)(L),H;AC	X,J;AH	a5;I	J<<4,N,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn18445(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;A	96(F),X;W	X,N,X;P$65536,X;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),X;W$32,N,N;A	N,80(F);I$120,H,N;D	N,N;A(X)(N),N;O	N,a1;C	g,H;S	a2;a1:w	56(F),(X,f);AC	f,N;AH	a5;I	N<<4,X,N;w(N),(N,t);C	Ty12(SB),H;AC	H,N;r	a4
C	F,m+0(FP)
C(t),N;C	K,H;C	J,K;C	G,J;C	L,G;M(N)
C	m+0(FP),L
A	40(L),N;O	N,a3;C	F,H;C	L,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+32(FP)
R(Q)
a3:C	g,F
A F,r0+32(FP)
R(Q)
a4:C	N,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn18465(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);D	H,J;A(G)(J),J;I$64,J,J;D	J,J;A(G)(J),J;O	J,a1;C$1,H;S	a2;a1:I$4,H,L;D	L,L;w	56(F),(N,X);A(G)(L),H;AC	X,J;AH	a5;I	J<<4,N,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn18471(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a8;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$52,H,J;D	J,J;A(G)(J),J;O	J,a1;C	g,H;S	a4;a1:D	H,L;A(G)(L),L;O	L,a2;C	g,G;S	a3;a2:I$108,L,L;D	L,L;A(G)(L),G;a3:w	56(F),(L,N);AC	N,J;AH	a7;I	J<<4,L,J;w(J),(J,t);C	Ty4(SB),H;AC	H,J;r	a6
C	F,m+0(FP)
C(t),J;C	g,H;C	G,K;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a5;C	F,H;C	J,F;a4:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a5:C	g,F
A F,r0+16(FP)
R(Q)
a6:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AK$0;S	a8

TEXT ·Fn18491(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;A(K)(J),K;P$6,K;AE	a0;P$912,K;r	a1;a0:C F,8a;A H,16a;M ·gcasmFwdFn18580(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;O	K,a2
A F,r0+16(FP)
R(Q)
a1:C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a2;C$9119184,H;C$43,K;C$8481675,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C$6,H;C$127,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;T	L,a3;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn1853(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,G;A(J)(G),G;T	G,a2
A	H,l0+8(FP)
A	K,l1+12(FP)
C	G,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn15573(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;AZ$31,F,a0;C$-1,F;S	a4;a0:C	J,F
A	l0+8(FP),H
C$1,K;C$9362624,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn15539(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a3;AZ$31,F,a1;C$-1,F;S	a4;a1:C	32(G),J;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
a2:I$4,K,G;D	G,G;A(J)(G),K;C F,8a;V(H,K),16a;M ·gcasmFwdFn15573(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a4;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:
A F,r0+16(FP)
R(Q)

TEXT ·Fn18569(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;O	H,a0;C	g,F;S	a3;a0:
C	F,m+0(FP)
C	32(F),J;I$48,H,G;D	G,G;A(J)(G),G;O	G,a4;I$8,H,G;D	G,G;A(J)(G),G;O	G,a1;C	g,F;S	a3;a1:I$68,G,G;D	G,G;A(J)(G),J;O	J,a2;C	g,F;S	a3;a2:w	56(F),(G,L);AC	L,J;AH	a8;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a7;C(t),K;M(K)
C	m+0(FP),K
A	40(K),K;O	K,a5;a3:
A F,r0+16(FP)
R(Q)
a4:C$4,K;C F,8a;V(H,K),16a;M ·Fn18426(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a6;a5:C	g,F
A F,r0+16(FP)
R(Q)
a6:P$0,F;AJ	EQ,F
A F,r0+16(FP)
R(Q)
a7:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a8:M	Tbnd(SB);AK$0

TEXT ·Fn18662(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;O	H,a0;C	g,F;S	a2;a0:O	K,a1;C	g,F;S	a2;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	32(F),L;I$16,K,N;D	N,N;A(L)(N),N;I$20,K,X;D	X,X;A(L)(X),J;I$24,K,X;D	X,X;A(L)(X),G;C	N,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn18669(SB)
C	m+0(FP),L
A	40(L),N;O	N,a3;C	32(L),H
A	l0+8(FP),K
I$28,K,J;D	J,J;A	g,(H)(J)
A	l1+12(FP),J
I$12,J,J;D	J,J;A(H)(J),J;I$52,K,K;D	K,K;A	J,(H)(K);C$1,F;a2:
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn18678(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;D	H,L;A(G)(L),L;D	K,N;A(G)(N),N;P$0,N;AB	NE,L,g,X;O	X,a1;T	L,a0;C$-1,L;S	a9;a0:AJ	NE,L;S	a9;a1:I$12,L,X;D	X,X;A(G)(X),X;I$12,N,f;D	f,f;A(G)(f),f;P$0,X;C$-1,k;C$1,U;AB	NE,k,U,Y;P	X,f;AE	a2;C	Y,X;S	a8;a2:I$4,L,f;D	f,f;A(G)(f),f;I$4,N,Z;D	Z,Z;A(G)(Z),Z;P	f,Z;AT	a3;C	Y,X;S	a8;a3:P$0,X;AB	NE,U,k,X;P	f,Z;Af	a8;P$0,f;Af	a4;C	g,L;S	a9;a4:D	L,L;A(G)(L),L;D	N,N;A(G)(N),N;I	f<<2,L,L;I	f<<2,N,N;W$4,L,L;W$4,N,N;I$1,f,f;S	a6;a5:W$4,L,L;W$4,N,N;a6:D	L,Z;A(G)(Z),Z;D	N,d;A(G)(d),d;P	Z,d;AW	a7;AU	a8;W$1,f,f;P$2,f;AT	a5;C	g,L;S	a9;a7:C	Y,X;a8:C	X,L;a9:O	L,af;I$8,H,L;D	L,L;A(G)(L),L;I$8,K,N;D	N,N;A(G)(N),N;P$0,N;AB	NE,L,g,X;O	X,ab;T	L,aa;C$-1,L;S	al;aa:AJ	NE,L;S	al;ab:I$12,L,X;D	X,X;A(G)(X),X;I$12,N,f;D	f,f;A(G)(f),f;P$0,X;C$-1,k;C$1,U;AB	NE,k,U,Y;P	X,f;AE	ac;C	Y,X;S	ak;ac:I$4,L,f;D	f,f;A(G)(f),f;I$4,N,Z;D	Z,Z;A(G)(Z),Z;P	f,Z;AT	ad;C	Y,X;S	ak;ad:P$0,X;AB	NE,U,k,X;P	f,Z;Af	ak;P$0,f;Af	ae;C	g,L;S	al;ae:D	L,L;A(G)(L),L;D	N,N;A(G)(N),N;I	f<<2,L,L;I	f<<2,N,N;W$4,L,L;W$4,N,N;I$1,f,f;S	ai;af:C	g,F;ag:
A F,r0+24(FP)
R(Q)
ah:W$4,L,L;W$4,N,N;ai:D	L,Z;A(G)(Z),Z;D	N,d;A(G)(d),d;P	Z,d;AW	aj;AU	ak;W$1,f,f;P$2,f;AT	ah;C	g,L;S	al;aj:C	Y,X;ak:C	X,L;al:O	L,aq;O	J,ap;I$4,H,H;D	H,H;A(G)(H),H;I$4,K,K;D	K,K;A(G)(K),K;P$0,K;AB	NE,H,g,J;T	J,an;I$12,H,J;D	J,J;A(G)(J),J;I$12,K,L;D	L,L;A(G)(L),L;P$0,J;C$-1,N;C$1,X;AB	NE,N,X,f;P	J,L;r	as;I$4,H,L;D	L,L;A(G)(L),L;I$4,K,k;D	k,k;A(G)(k),k;P	L,k;Aw	as;P$0,J;AB	NE,X,N,J;P	L,k;Af	at;P$0,L;Ak	am;D	H,H;A(G)(H),H;D	K,K;A(G)(K),K;I	L<<2,H,H;I	L<<2,K,K;W$4,H,H;W$4,K,K;I$1,L,L;S	av;am:C	g,H;S	ar;an:T	H,ao;C$-1,H;S	ar;ao:AJ	NE,H;S	ar;ap:C$1,F;S	ag;aq:C	g,F;S	ag;ar:P$0,H;AJ	EQ,F;S	ag;as:C	f,H;S	ar;at:C	J,f;S	as;au:W$4,H,H;W$4,K,K;av:D	H,N;A(G)(N),N;D	K,X;A(G)(X),X;P	N,X;AW	as;AU	at;W$1,L,L;P$2,L;AT	au;C	g,H;S	ar

TEXT ·Fn18703(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;W$1,H,H;n$65535,H,H;P$3,H;AW	a2
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C$9127827,H;C$210,K;C$9020967,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C$57,H;C$232,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;T	L,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	32(F),K;C	·_consts+1296(SB),J;I	H<<2,J,H;D	H,H;A(K)(H),F
A F,r0+16(FP)
R(Q)

TEXT ·Fn18724(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
u$22,H,$10,G;CBZ	G,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C$8835436,H;C$44,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C$15,H;C$127,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1;C	g,F
A F,r0+16(FP)
R(Q)
a0:Aq$10,H,$32,H;C$8835436,K;C$44,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:
A F,r0+16(FP)
R(Q)

TEXT ·Fn18744(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),H;T	H,a3
C	F,m+0(FP)
A	H,68a;C$58,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37989(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;D	F,L;c(G)(L),G;P$58,G;AB	EQ,F,g,G;T	G,a0;A	68a,H;W	H,G,L;S	a1;a0:C	J,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	68a,H
C	m+0(FP),J
C	F,L;a1:C	J,F;C	L,K;C$9126246,J;C$197,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn18841(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a2;C	g,F
A F,r0+16(FP)
R(Q)
a2:
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn18791(SB),$64-8
E
C m+0(FP),F
C	32(F),K;C	·_consts+1304(SB),J;c(K)(J),G;T	G,a0;C	g,H;S	ab;a0:C	g,H;S	a2;a1:I$1,H,H;a2:C	·_consts+1304(SB),J;I	J,H,J;D	J,J;c(K)(J),J;T	J,a3;P$511,H;r	a1;C$9114570,J;S	a6;a3:P$511,H;AE	a4;C	g,J;S	a8;a4:C$28161887,H;C$9114570,J;a5:D	H,G;q	g,(K)(G);a6:C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),K;C	·_consts+1312(SB),J;C$28161376,G;A	G,(K)(J)
R(Q)
a7:C	L,J;a8:I	H,J,G;C	·_consts+1328(SB),L;I	J,L,L;D	L,L;c(K)(L),L;C$28161376,N;I	N,G,N;C	L,X;T	X,a9;D	N,N;q	L,(K)(N);I$1,J,L;Ay	H,N;I$512,N,N;P	L,N;r	a7;C$9114571,L;I	J,L,J;C$28161377,L;I	L,G,H;S	a5;a9:C$9114570,G;I	J,G,J;C	N,H;S	a5;aa:I$1,H,H;ab:I	J,H,G;D	G,G;c(K)(G),G;T	G,ac;P$511,H;r	aa;C$9718121,J;S	af;ac:P$511,H;AE	ad;C	g,J;S	ah;ad:C$28161887,H;C$9718121,J;ae:D	H,G;q	g,(K)(G);af:C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),F
C	32(F),K;S	a0;ag:C	L,J;ah:I	H,J,G;C	·_consts+1320(SB),L;I	J,L,L;D	L,L;c(K)(L),L;C$28161376,N;I	N,G,N;C	L,X;T	X,ai;D	N,N;q	L,(K)(N);I$1,J,L;Ay	H,N;I$512,N,N;P	L,N;r	ag;C$9718122,L;I	J,L,J;C$28161377,L;I	L,G,H;S	ae;ai:C$9718121,G;I	J,G,J;C	N,H;S	ae

TEXT ·Fn18838(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;T	H,a0;D	H,J;A(K)(J),G;T	G,a0
C	F,m+0(FP)
C	J,80a;D	G,J;A(K)(J),J;A	J,76a;D	J,G;A(K)(G),G;A	G,72a;I$16,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;A	76a,J;I$32,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	76a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	72a,H;C F,8a;A H,16a;M ·gcasmFwdFn14042(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C	32(F),K;C	80a,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);A	68a,K;AR$1,K;AE	a2;T	K,a1
C	m+0(FP),F
C	32(F),K;a0:C	·_consts+1176(SB),F;C$28,H;A	H,(K)(F);a1:
R(Q)
a2:
R(Q)

TEXT ·Fn18842(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	K,a0;C	32(F),J;C	H,F;C	K,G;S	a3;a0:C	H,F;a1:W	F,H,F
A F,r0+16(FP)
R(Q)
a2:W$1,K,K;I$1,H,H;a3:D	H,L;c(J)(L),L;T	L,a1;P$1,K;r	a2;I	F,G,H;S	a1

TEXT ·Fn18866(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;D	H,L;A	g,(G)(L);I$4,H,L;D	L,L;C	g,(G)(L);I$12,H,L;D	L,L;C$-4294967296,N;C	N,(G)(L);I$24,H,L;D	L,L;c(G)(L),N;AG$1,N,N;q	N,(G)(L);C$20,H;C$9122434,K;C$110,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:C	32(G),H
A	l0+8(FP),K
I$20,K,K;D	K,K;A	F,(H)(K);P$0,F;AJ	NE,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn18868(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$20,H,L;D	L,L;A(G)(L),K;O	K,a0;C	g,F;S	a5;a0:D	K,N;A(G)(N),G;T	G,a1;C	g,F;S	a5;a1:
C	F,m+0(FP)
C	L,64a;C$1,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18858(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a3;O	F,a2;C	g,F;S	a5;a2:C	32(G),L;C	64a,N;A(L)(N),H;C	G,F;C$9122434,K;C$360,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),L;T	L,a4;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	32(G),H;C	64a,K;A	g,(H)(K);C$1,F;a5:
A F,r0+16(FP)
R(Q)

TEXT ·Fn18877(SB),$80-12
E
C m+0(FP),F
q(F),AI;C$12,H;C$9132556,K;C$93,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;T	F,a2;A	F,68a;C	G,F;C F,8a;M ·gcasmFwdFn19435(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a1;C	32(H),G;T	F,a0;I$24,F,L;D	L,L;C$11647,N;A	N,(G)(L);a0:A	68a,L;I$8,L,N;D	N,N;A	F,(G)(N);O	F,a3;C	H,F;C	L,H;C$9132556,K;C$98,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;T	G,a2;a1:C	g,F
A F,r0+8(FP)
R(Q)
a2:C	g,F
A F,r0+8(FP)
R(Q)
a3:C	L,F
A F,r0+8(FP)
R(Q)

TEXT ·Fn18893(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a2;T	K,a2;C	32(F),J;D	H,G;A(J)(G),J;T	J,a2
C	F,m+0(FP)
A	K,l1+12(FP)
S	a1;a0:
A	l1+12(FP),K
C	G,H;a1:A	H,68a;C	K,H;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37990(SB);A 24a,F;T	F,a3
C	m+0(FP),F
C	32(F),J;A	68a,G;I$20,G,G;D	G,L;A(J)(L),J;O	J,a0;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:A	68a,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn18987(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;u$23,K,$9,L;P$0,K;C$2,N;AB	LT,N,L,L;T	L,a0;C$2147483647,N;C$8388607,X;AB	LT,N,X,N;n	K,N,K;C	L,H;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17931(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1
R(Q)
a0:C	32(F),L;I$48,H,N;D	N,N;A(L)(N),H;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17931(SB)
C	m+0(FP),L
A	40(L),L;T	L,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn19007(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;O	K,a2;C	32(F),J;I$8,H,G;D	G,G;A(J)(G),L;I$1,L,L;A	L,(J)(G);I$104,H,G;D	G,G;c(J)(G),J;AZ$0,J,a1
A	H,l0+8(FP)
A	L,68a;C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn18952(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;T	F,a0;A	68a,L;S	a1;a0:C	J,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),K
A	40(K),K;O	K,a3;C	g,L;a1:C	L,F
A F,r0+16(FP)
R(Q)
a2:C$1,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18973(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a4;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:
A F,r0+16(FP)
R(Q)

TEXT ·Fn19008(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
T	K,a3;O	H,a0;C	g,F;S	a6;a0:
A	H,l0+8(FP)
C$1,K;C	K,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18961(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a4;AZ$31,F,a1;C	g,F;S	a6;a1:T	F,a2;C$1,F;S	a6;a2:C	G,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn18962(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;O	K,a4
A F,r0+16(FP)
R(Q)
a3:C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),K
A	40(K),K;T	K,a5;a4:C	g,F
A F,r0+16(FP)
R(Q)
a5:C$1,F;a6:
A F,r0+16(FP)
R(Q)

TEXT ·Fn19045(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),L;A	80(F),N;A	N,68a;W$16,N,X;A	X,80(F);W$4,N,X;D	X,X;A	J,(L)(X);W$8,N,X;D	X,X;A	K,(L)(X);W$12,N,X;D	X,X;A	H,(L)(X);C	·_consts+1336(SB),X;A(L)(X),H;W$12,N,G;C$11729,K;C$11730,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn18718(SB)
C	m+0(FP),L
A	40(L),N;T	N,a0
R(Q)
a0:A	68a,F;A	F,80(L)
R(Q)

TEXT ·Fn19046(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),G;W$32,J,J;A	J,80(F);D	H,J;A(G)(J),J;D	K,L;A(G)(L),L;P	J,L;r	a1;I$8,K,J;D	J,J;I$4,K,L;D	L,L;A(G)(L),L;w	56(F),(N,X);A(G)(J),K;AC	X,L;AH	a4;I	L<<4,N,J;w(J),(J,t);C	Ty8(SB),G;AC	G,J;r	a3
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;T	G,a2
R(Q)
a1:C	F,J;a2:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a3:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn1911(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
P$8,H;AW	a0;W$1,H,H;D	H,K;AG	K>>1,H,H;D	H,K;AG	K>>2,H,H;D	H,K;AG	K>>4,H,H;D	H,K;AG	K>>8,H,H;D	H,K;AG	K>>16,H,H;I$1,H,H;S	a1;a0:C$8,H;a1:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn1913(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	G,64a;W$16,G,G;A	G,68a;A	G,80(F);C	K,J;C	H,K;C	G,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13684(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;O	F,a3;C	32(G),J;A	64a,L;W$8,L,N;D	N,N;c(J)(N),N;P$4,N;r	a0;A	68a,H;D	H,H;C(J)(H),H;S	a4;a0:C	G,F;A	68a,H;C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn13641(SB);C 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	J,G;A	64a,L;C	F,H;S	a4;a3:A	64a,L;C	g,H;a4:A	L,80(G);C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn19190(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C$4,H;C F,8a;A H,16a;M ·gcasmFwdFn17054(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a3;O	F,a0;C	g,F;S	a5;a0:A	F,68a;C	F,H
A	l2+16(FP),J
C	K,F
A	l1+12(FP),K
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17049(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a3;T	F,a2;C	G,F
A	l0+8(FP),H
C$51,K;C$4,J;A	68a,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn19197(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a3;T	F,a1;C$1,F;S	a5;a1:C	L,G;a2:C	G,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17052(SB)
C	m+0(FP),K
A	40(K),K;T	K,a4;a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:C	g,F;a5:
A F,r0+24(FP)
R(Q)

TEXT ·Fn19204(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;O	H,a0;C	g,H;S	a6;a0:C	32(F),K;I$20,H,J;D	J,J;A(K)(J),G;O	G,a1;C	g,H;S	a6;a1:
C	F,m+0(FP)
C	J,64a;I$16,H,J;D	J,J;C	J,56a;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn19065(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a2;C	32(K),J;P$22,F;AE	a5;C	56a,G;A(J)(G),H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn19065(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;T	J,a3;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:P$24,F;AE	a4;C	g,H;S	a6;a4:C	32(K),J;a5:C	64a,H;A(J)(H),H;I$16,H,H;D	H,H;A(J)(H),H;a6:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn19220(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;C	32(F),L;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:W$32,J,J;A	J,80(F);T	H,a2;I$8,H,J;D	J,J;I$16,H,G;D	G,G;A(L)(G),G;w	56(F),(N,X);A(L)(J),J;AC	X,G;AH	a5;I	G<<4,N,G;w(G),(G,t);C	Ty3(SB),L;AC	L,G;r	a4
C	F,m+0(FP)
A	H,l0+8(FP)
C(t),K;C	J,H;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9118368,K;C$232,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),L;T	L,a3;a1:
R(Q)
a2:C	F,G;a3:A	80(G),F;I$32,F,F;A	F,80(G)
R(Q)
a4:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn19221(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;C	32(F),L;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:W$32,J,J;A	J,80(F);T	H,a2;I$8,H,J;D	J,J;I$16,H,G;D	G,G;A(L)(G),G;w	56(F),(N,X);A(L)(J),J;AC	X,G;AH	a5;I	G<<4,N,G;w(G),(G,t);C	Ty3(SB),L;AC	L,G;r	a4
C	F,m+0(FP)
A	H,l0+8(FP)
C(t),K;C	J,H;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9118368,K;C$224,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),L;T	L,a3;a1:
R(Q)
a2:C	F,G;a3:A	80(G),F;I$32,F,F;A	F,80(G)
R(Q)
a4:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn19234(SB),$96-24
E
C m+0(FP),F
C l0+8(FP),H
A l1+16(FP),K
A l2+20(FP),J
C	32(F),L;I$8,K,N;D	N,N;C	N,80a;A(L)(N),N;I$48,N,X;D	X,X;D	J,f;A(L)(X),k;A	k,76a;A	N,(L)(f);A	g,(L)(X);A(L)(f),H;C$11839,K;C	J,G;C$11840,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn18718(SB)
C	m+0(FP),L
A	40(L),N;T	N,a0
R(Q)
a0:C	32(L),F;C	80a,H;A(F)(H),H;I$48,H,H;D	H,H;A	76a,K;A	K,(F)(H)
R(Q)

TEXT ·Fn1932(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),J
q(F),AI;AZ$63,K,a0;C	g,H;S	a2;a0:C	32(F),G;I$32,H,L;D	L,L;C(G)(L),L;AC	L,K;Aw	a1;C	g,H;S	a2;a1:
C	F,m+0(FP)
D	H,L;A(G)(L),L;I$8,H,N;D	N,N;C(G)(N),N;I$16,H,X;D	X,X;C(G)(X),G;W$1,N,N;I	G,K,G;n	G,N,G;I	G<<4,L,H;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn1915(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,a3;P$0,F;AJ	NE,H;a2:C	H,F
A F,r0+32(FP)
R(Q)
a3:C	g,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn19352(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),K;C$24342612,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn17040(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;T	F,a3;C	32(J),K;I$4,F,G;D	G,G;A(K)(G),H;T	H,a2;A	F,68a;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn17149(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;C	32(K),J;A	68a,H;I$16,H,G;D	G,G;A	F,(J)(G);O	F,a1;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn19337(SB)
C	m+0(FP),K
A	40(K),K;T	K,a3;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	H,F
A F,r0+16(FP)
R(Q)
a2:
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn19357(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;D	H,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17307(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K
A	l0+8(FP),J
I$4,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17307(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K
A	l0+8(FP),J
I$8,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17307(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K
A	l0+8(FP),J
I$12,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17307(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K
A	l0+8(FP),J
I$36,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn19031(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9132351,K;C$88,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;O	G,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn19377(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$72,H,H;D	H,H;A(J)(H),G;O	G,a0;C$-1,G;S	a1;a0:D	G,G;A(J)(G),G;a1:P$0,G;Ak	a2;C	g,F;S	a4;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:I$4,K,K;C	L,F;a4:A(J)(H),L;O	L,a5;C	g,L;S	a8;a5:AZ$31,F,a6;C	g,L;S	a8;a6:D	L,N;A(J)(N),N;P	N,F;Aw	a7;C	g,L;S	a8;a7:I$4,L,L;D	L,L;A(J)(L),L;I	F<<2,L,L;D	L,L;A(J)(L),L;a8:D	L,L;A(J)(L),L;D	K,N;A	L,(J)(N);I$1,F,L;P	L,G;r	a3;C$1,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn19412(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;O	H,a0;C$1,F
A F,r0+16(FP)
R(Q)
a0:C	32(F),K;I$16,H,J;D	J,J;A(K)(J),J;w	·_consts+1344(SB),(G,L);A(K)(G),G;D	H,N;C(K)(N),N;C(K)(L),L;I$8,H,H;D	H,H;C(K)(H),H;C	·_consts+1360(SB),X;C(K)(X),K;l	G,J,J;l	N,L,G;l	H,K,H;AG	H,G,H;D	J,K;AG	H,K,H;AC$0,H;AJ	EQ,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn19440(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
T	H,a1;Ac$31,K,a0;C$1,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn19437(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;O	G,a2
A F,r0+16(FP)
R(Q)
a0:C$1,F
A F,r0+16(FP)
R(Q)
a1:C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a2;C$9128290,H;C$235,K;C$8873972,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C$15,H;C$786690,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;T	L,a3;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn19455(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a1;C	32(F),L;I$8,H,N;D	N,N;A(L)(N),X;O	X,a1;I$16,H,X;D	X,X;A(L)(X),G;T	G,a1;D	H,X;A(L)(X),K;P$2,K;Aw	a0
C	F,m+0(FP)
C	N,64a;I$4,H,N;D	N,N;A(L)(N),H;C$4,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn37972(SB)
C	m+0(FP),L
A	40(L),N;O	N,a2;C	32(L),L;C	64a,N;a0:C$1,F;A	F,(L)(N);a1:
R(Q)
a2:
R(Q)

TEXT ·Fn19473(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),G;I$44,H,L;D	L,L;A(G)(L),L;T	L,a0;I$60,H,K;D	K,K;A(G)(K),J;W$1,J,N;A	N,(G)(K);P$1,J;Af	a2
A	H,l0+8(FP)
C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
a0:C$9129079,K;C$39,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;T	G,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn19480(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a0;C	32(F),G;I$44,H,L;D	L,L;A(G)(L),L;T	L,a0;I$60,H,K;D	K,K;A(G)(K),J;W$1,J,N;A	N,(G)(K);P$1,J;Af	a2
A	H,l0+8(FP)
C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
a0:C$9129079,K;C$39,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;T	G,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn19532(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;C	32(F),L;P$65536,G;AT	a0;M Hp18(SB);S	a7;a0:W$32,J,J;A	J,80(F);O	K,a1;C	F,J;S	a3;a1:I$20,H,J;D	J,J;A(L)(J),J;I$12,J,J;D	J,J;A(L)(J),J;O	J,a2;C	F,J;S	a3;a2:I$24,H,G;D	G,G;w	56(F),(N,X);A(L)(G),H;AC	X,J;AH	a6;I	J<<4,N,J;w(J),(J,t);C	Ty8(SB),G;AC	G,J;r	a5
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a4;a3:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a4:
R(Q)
a5:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AK$0;S	a7

TEXT ·Fn19610(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,H;A(J)(H),H;D	H,H;A(J)(H),H;I$8,H,G;D	G,G;D	K,K;A(J)(K),K;D	K,K;A(J)(K),K;I$8,K,L;D	L,L;D	H,H;A(J)(H),H;D	K,K;A(J)(K),K;A(J)(G),G;A(J)(L),L;P	H,K;AB	GT,H,K,N;O	N,a2;C	g,F;a0:W	K,H,H;P$0,F;AB	NE,F,H,F
A F,r0+16(FP)
R(Q)
a1:W$1,N,N;I$1,G,G;I$1,L,L;a2:D	G,X;c(J)(X),X;D	L,f;c(J)(f),f;P	X,f;r	a3;P$1,N;r	a1;C	g,F;S	a0;a3:W	f,X,F;S	a0

TEXT ·Fn1964(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$64,H,J;D	J,J;A(G)(J),J;I$8,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a3
C	F,m+0(FP)
A	K,l1+12(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),G
A	l1+12(FP),L
D	L,L;A(G)(L),H;C	g,J;C	F,G;C	K,F;C	G,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn1955(SB)
C	m+0(FP),G
A	40(G),L;T	L,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:A	80(G),H;I$32,H,H;A	H,80(G);C	g,F
A F,r0+16(FP)
R(Q)
a3:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn1977(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),J;D	H,G;A(J)(G),J;A	J,68a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn1942(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;A	68a,H;C	F,J;C	K,F
A	l1+12(FP),K
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn1943(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;I$16,F,L;P$0,F;AB	NE,L,g,L;T	L,a0;C	L,F;S	a3;a0:
A	l2+16(FP),F
O	F,a3;C	32(G),L;C	·_consts+192(SB),N;A(L)(N),H;C	G,F;C$9001928,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn1920(SB)
C	m+0(FP),G
A	40(G),G;T	G,a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:C	g,F;a3:
A F,r0+24(FP)
R(Q)

TEXT ·Fn1985(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$8,H,J;D	J,J;A(K)(J),G;T	G,a0;C	J,48a;C	g,G;C	g,L;S	a3;a0:D	H,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1
R(Q)
a1:
R(Q)
a2:A	44a,N;I$16,N,N
A	l0+8(FP),H
C	N,G;C	J,L;a3:A	G,44a;A	L,40a;D	H,J;A(K)(J),K;I	K,G,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K;A	40a,J;I$1,J,J;C	48a,G;A(K)(G),L;P	J,L;AU	a2
A	l0+8(FP),H
S	a0

TEXT ·Fn19850(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a1
A	H,l0+8(FP)
C	32(F),G;D	H,L;A(G)(L),L;P$1,L;AE	a0;P$2,L;r	a1;I$4,H,K;D	K,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn19968(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2
A	l0+8(FP),H
S	a1;a0:I$4,H,K;D	K,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn20024(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2
A	l0+8(FP),H
a1:C$9120737,K;C$686,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2
R(Q)
a2:
R(Q)

TEXT ·Fn19889(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a1
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;I$4,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17014(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),J
A	l0+8(FP),G
D	G,L;c(J)(L),L;Ac$2,L,a0;I$8,G,G;D	G,G;A(J)(G),H;C$12234,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J
A	l0+8(FP),G
a0:I$12,G,G;D	G,G;A(J)(G),H;C$12028,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2
A	l0+8(FP),H
C$9134375,K;C$27,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn1990(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),G;W$32,J,J;A	J,80(F);D	K,J;I$64,H,L;D	L,L;A(G)(L),L;I$8,L,L;D	L,L;A(G)(L),L;w	56(F),(N,X);A(G)(J),J;AC	X,L;AH	a4;I	L<<4,N,G;w(G),(G,t);C	Ty5(SB),L;AC	L,G;r	a3
C	F,m+0(FP)
A	K,l1+12(FP)
A	J,68a;C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),G
A	l1+12(FP),L
I$4,L,L;D	L,L;A(G)(L),J;A	68a,H;C	F,G;C	K,F;C	G,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn1987(SB)
C	m+0(FP),G
A	40(G),L;T	L,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:A	80(G),H;I$32,H,H;A	H,80(G);C	g,F
A F,r0+16(FP)
R(Q)
a3:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn19905(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a1;C	32(F),K;I$144,H,J;D	J,J;A(K)(J),K;T	K,a0;C F,8a;A H,16a;M ·gcasmFwdFn19900(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;O	K,a2
A F,r0+16(FP)
R(Q)
a0:C F,8a;A H,16a;M ·gcasmFwdFn19901(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;O	K,a2
A F,r0+16(FP)
R(Q)
a1:C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a2;C$9118514,H;C$310,K;C$8470409,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C$11,H;C$786690,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;T	L,a3;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:C$-1,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn19942(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,H;A(J)(H),H;I$4,H,G;D	G,G;A(J)(G),G;D	K,K;A(J)(K),K;I$4,K,L;D	L,L;A(J)(L),L;P	G,L;AU	a1;AW	a0;D	H,H;D	K,K;A(J)(H),H;A(J)(K),K;O	L,a4;C	g,F;S	a2;a0:C$1,F
A F,r0+16(FP)
R(Q)
a1:C$-1,F
A F,r0+16(FP)
R(Q)
a2:
A F,r0+16(FP)
R(Q)
a3:W$1,L,L;I$1,H,H;I$1,K,K;a4:D	H,G;c(J)(G),G;D	K,N;c(J)(N),N;P	G,N;r	a5;P$1,L;r	a3;C	g,F;S	a2;a5:W	N,G,F;S	a2

TEXT ·Fn19943(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$80,H,L;D	L,L;A(G)(L),H;T	K,a0;I$80,K,N;D	N,N;A(G)(N),N;S	a1;a0:C	g,N;a1:P	H,N;AE	a2
C	F,m+0(FP)
A	K,l1+12(FP)
C	L,80a;A	N,76a;C$9126223,K;C$835,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),L;O	L,a4;C	32(G),G;C	80a,F;A	76a,H;A	H,(G)(F)
A	l1+12(FP),K
a2:T	K,a3;I$80,K,F;D	F,F;A	g,(G)(F);a3:
R(Q)
a4:
R(Q)

TEXT ·Fn19953(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$72,H,G;A	G,100a;I$20,H,L;D	G,G;A(J)(G),H;D	L,G;A(J)(G),K;C F,8a;V(H,K),16a;M ·gcasmFwdFn19073(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;T	F,a0
A	l0+8(FP),k
S	a2;a0:
A	l0+8(FP),k
I$76,k,U;D	U,U;A(G)(U),H;I$24,k,U;D	U,U;A(G)(U),K;AG	K,H,U;O	U,a1;C	g,F;S	a2;a1:C	J,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn17038(SB);A 24a,F
C	m+0(FP),J
C	32(J),G
A	l0+8(FP),k
a2:T	F,a3;C	g,F;S	a4;a3:I$212,k,U;D	U,U;A(G)(U),L;I$216,k,U;D	U,U;A(G)(U),X;I$220,k,U;D	U,U;A(G)(U),f;I$80,k,U;C	J,F;C$24363480,H;A	100a,K;C	U,J;C	k,G
A	l1+12(FP),N
C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;M ·gcasmFwdFn17552(SB);A 48a,F
C	m+0(FP),k
A	40(k),k;O	k,a5;a4:
A F,r0+16(FP)
R(Q)
a5:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn19984(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,G;A(J)(G),J;P	J,K;AE	a3
C	F,m+0(FP)
C	G,64a;C$24362904,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn17136(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;T	F,a2;A	F,60a;C	32(J),G;C	64a,L;A(G)(L),H;C	J,F;C$24362904,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn17094(SB)
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(J),H;C	64a,K;A	60a,J;A	J,(H)(K);C$1,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:P$0,K;AJ	NE,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20002(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C F,8a;A H,16a;M ·gcasmFwdFn20001(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;T	F,a3;C	32(K),H;I$20,F,J;D	J,J;A(H)(J),G;I$1,G,L;A	L,(H)(J);P$0,G;Af	a2;C	K,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C$9118740,H;C$466,K;C$8515631,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C$11,H;C$786691,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;T	L,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	g,F;a2:
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20007(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),N;T	H,a0;D	L,X;A(N)(X),X;D	X,X;A(N)(X),X;D	H,H;A	X,(N)(H);a0:T	K,a1;I$4,L,H;D	H,H;A(N)(H),H;I$8,H,X;D	X,X;A(N)(X),X;D	K,K;A	X,(N)(K);D	H,H;A(N)(H),H;D	J,K;A	H,(N)(K);a1:T	G,a2;D	L,H;A(N)(H),H;D	G,K;A	H,(N)(K);a2:C$1,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn20057(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$40,H,J;D	J,J;C	·_consts+1368(SB),L;A(G)(J),H;A(G)(L),J;O	J,a1;C$-1,H;S	a2;a1:w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn20158(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),F;D	H,N;C	g,(F)(N);I$8,H,X;D	X,X;C	g,(F)(X);I$44,H,X;D	X,X;A	G,(F)(X);I$40,H,G;D	G,G;A	L,(F)(G);I$32,H,H;D	H,H;C	g,(F)(H);W$1,J,H;n$7,H,H;AY$2,K,K;I$56,K,K;n$56,K,K;AG	K,H,H;q	H,(F)(N)
R(Q)

TEXT ·Fn20161(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$128,H,L;T	K,a7;AR$128,H;AE	a7;AY$3,J,J;P$128,J;AE	a1;P$256,J;r	a0;P$128,J;S	a1;a0:P$192,J;r	a7;P$128,J;a1:r	a2;I$368,H,N;D	N,N;C$10,X;A	X,(G)(N);S	a4;a2:P$192,J;r	a3;I$368,H,N;D	N,N;C$12,X;A	X,(G)(N);P$128,J;S	a4;a3:I$368,H,N;D	N,N;C$14,X;A	X,(G)(N);P$128,J;a4:D	K,N;A(G)(N),N;D	L,X;I$4,K,f;D	f,f;I$132,H,k;D	k,k;I$8,K,U;D	U,U;I$136,H,Y;D	Y,Y;I$12,K,Z;D	Z,Z;I$140,H,d;D	d,d;AO$16,N,j;l	j,N,j;C$4278255360,s;n	s,j,j;AO$8,N,N;l	j>>8,N,N;A	N,(G)(X);A(G)(f),X;AO$16,X,f;l	f,X,f;n	s,f,f;AO$8,X,X;l	f>>8,X,X;A	X,(G)(k);A(G)(U),f;AO$16,f,k;l	k,f,k;n	s,k,k;AO$8,f,f;l	k>>8,f,f;A	f,(G)(Y);A(G)(Z),k;AO$16,k,U;l	U,k,U;n	s,U,U;AO$8,k,k;l	U>>8,k,k;A	k,(G)(d);r	a5;C$-160,F;C$24399120,K;S	ad;a5:I$16,K,U;D	U,U;A(G)(U),U;I$144,H,Y;D	Y,Y;I$20,K,Z;D	Z,Z;I$148,H,d;D	d,d;AO$16,U,j;l	j,U,j;n	s,j,j;AO$8,U,U;l	j>>8,U,U;A	U,(G)(Y);A(G)(Z),U;AO$16,U,Y;l	Y,U,Y;n	s,Y,Y;AO$8,U,U;l	Y>>8,U,U;A	U,(G)(d);P$192,J;r	a6;C$-168,F;C$24399120,K;S	ab;a6:I$24,K,U;D	U,U;A(G)(U),U;I$152,H,Y;D	Y,Y;I$28,K,K;D	K,K;I$156,H,Z;D	Z,Z;AO$16,U,d;l	d,U,d;n	s,d,d;AO$8,U,U;l	d>>8,U,U;A	U,(G)(Y);A(G)(K),K;AO$16,K,U;l	U,K,U;n	s,U,U;AO$8,K,K;l	U>>8,K,K;A	K,(G)(Z);P$256,J;r	a7;C$-192,F;C$24399120,J;S	a9;a7:I$56,H,K;I$8,H,J;D	J,J;A(G)(J),J;I$4,H,N;D	N,N;A(G)(N),N;D	K,K;C	g,(G)(K);I$64,H,X;D	X,X;C	g,(G)(X);I$100,H,X;D	X,X;A	L,(G)(X);I$96,H,L;D	L,L;C$12432,X;A	X,(G)(L);I$88,H,L;D	L,L;C	g,(G)(L);W$1,N,L;n$7,L,L;AY$2,J,J;I$56,J,J;n$56,J,J;AG	L,J,J;q	J,(G)(K);I$104,H,K;D	K,K;A	g,(G)(K);D	H,H;c(G)(H),K;AG$2,K,K;q	K,(G)(H);C$1,F
A F,r0+24(FP)
R(Q)
a8:n$255,k,Y;w	·_consts+1376(SB),(Z,d);I	Y<<2,Z,Y;D	Y,Y;c(G)(Y),Y;I$336,U,Z;D	Z,Z;A(G)(Z),Z;u$22,k,$10,j;n$1020,j,j;I	j,d,d;D	d,d;c(G)(d),d;u$14,k,$18,j;n$1020,j,j;w	·_consts+1392(SB),(s,z);I	j,s,j;D	j,j;c(G)(j),j;u$6,k,$26,s;n$1020,s,s;I	z,s,s;D	s,s;c(G)(s),s;l	d<<24,Z,Z;l	j<<16,Z,Z;l	s<<8,Z,Z;l	Y,Z,Y;I$368,U,Z;D	Z,Z;A	Y,(G)(Z);I$340,U,Z;D	Z,Z;A(G)(Z),Z;l	Y,Z,Y;I$372,U,Z;D	Z,Z;A	Y,(G)(Z);I$344,U,Z;D	Z,Z;A(G)(Z),Z;l	Y,Z,Y;I$376,U,Z;D	Z,Z;A	Y,(G)(Z);l	K,Y,K;I$380,U,U;D	U,U;A	K,(G)(U);I$32,F,F;I$4,J,J;a9:I	F,H,U;D	J,Y;A(G)(Y),Y;u$22,K,$10,Z;n$1020,Z,Z;w	·_consts+1376(SB),(d,j);I	Z,d,Z;D	Z,Z;c(G)(Z),Z;u$14,K,$18,d;n$1020,d,d;I	j,d,d;D	d,d;c(G)(d),d;u$6,K,$26,j;n$1020,j,j;w	·_consts+1392(SB),(s,z);I	j,s,j;D	j,j;c(G)(j),j;n$255,K,s;I	s<<2,z,s;D	s,s;c(G)(s),s;l	d<<24,N,N;l	j<<16,N,N;l	s<<8,N,N;l	Z,N,N;l	N,Y,N;I$352,U,Y;D	Y,Y;A	N,(G)(Y);l	X,N,X;I$356,U,Y;D	Y,Y;A	X,(G)(Y);l	X,f,f;I$360,U,Y;D	Y,Y;A	f,(G)(Y);l	f,k,k;I$364,U,Y;D	Y,Y;A	k,(G)(Y);O	F,a8;S	a7;aa:I$312,J,Y;D	Y,Y;A(G)(Y),Y;l	Y,k,Y;I$336,J,Z;D	Z,Z;A	Y,(G)(Z);l	U,Y,U;I$340,J,J;D	J,J;A	U,(G)(J);I$24,F,F;I$4,K,K;ab:I	F,H,J;D	K,Y;A(G)(Y),Y;u$22,U,$10,Z;n$1020,Z,Z;w	·_consts+1376(SB),(d,j);I	Z,d,Z;D	Z,Z;c(G)(Z),Z;u$14,U,$18,d;n$1020,d,d;I	j,d,d;D	d,d;c(G)(d),d;u$6,U,$26,j;n$1020,j,j;w	·_consts+1392(SB),(s,z);I	j,s,j;D	j,j;c(G)(j),j;n$255,U,s;I	s<<2,z,s;D	s,s;c(G)(s),s;l	d<<24,N,N;l	j<<16,N,N;l	s<<8,N,N;l	Z,N,N;l	N,Y,N;I$320,J,Y;D	Y,Y;A	N,(G)(Y);l	X,N,X;I$324,J,Y;D	Y,Y;A	X,(G)(Y);l	X,f,f;I$328,J,Y;D	Y,Y;A	f,(G)(Y);l	f,k,k;I$332,J,Y;D	Y,Y;A	k,(G)(Y);O	F,aa;S	a7;ac:I$16,F,F;I$4,K,K;ad:I	F,H,J;D	K,X;A(G)(X),X;I$300,J,f;D	f,f;A(G)(f),f;u$14,f,$18,k;n$1020,k,k;u$6,f,$26,U;n$1020,U,U;w	·_consts+1392(SB),(Y,Z);I	U,Y,U;D	U,U;c(G)(U),U;n$255,f,Y;I	Y<<2,Z,Y;D	Y,Y;c(G)(Y),Y;u$22,f,$10,Z;n$1020,Z,Z;w	·_consts+1376(SB),(d,j);I	j,k,k;D	k,k;c(G)(k),k;I	Z,d,Z;D	Z,Z;c(G)(Z),Z;l	k<<24,N,N;l	U<<16,N,N;l	Y<<8,N,N;l	Z,N,N;l	N,X,N;I$304,J,X;D	X,X;A	N,(G)(X);I$292,J,X;D	X,X;A(G)(X),X;l	N,X,X;I$308,J,k;D	k,k;A	X,(G)(k);I$296,J,k;D	k,k;A(G)(k),k;l	X,k,X;I$312,J,k;D	k,k;A	X,(G)(k);I$316,J,J;D	J,J;l	X,f,X;A	X,(G)(J);AR$16,F;r	ac;S	a7

TEXT ·Fn20179(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;I$648,H,G;T	K,a7;AR$648,H;AE	a7;AY$3,J,L;P$128,L;AE	a1;P$256,L;r	a0;P$128,L;S	a1;a0:P$192,L;r	a7;P$128,L;a1:C	32(F),N;r	a2;I$888,H,X;D	X,X;C$10,f;A	f,(N)(X);S	a4;a2:P$192,L;r	a3;I$888,H,X;D	X,X;C$12,f;A	f,(N)(X);P$128,L;S	a4;a3:I$888,H,X;D	X,X;C$14,f;A	f,(N)(X);P$128,L;a4:D	K,X;A(N)(X),X;D	G,f;I$4,K,k;D	k,k;I$652,H,U;D	U,U;I$8,K,Y;D	Y,Y;I$656,H,Z;D	Z,Z;I$12,K,d;D	d,d;I$660,H,j;D	j,j;AO$16,X,s;l	s,X,s;C$4278255360,z;n	z,s,s;AO$8,X,X;l	s>>8,X,X;A	X,(N)(f);A(N)(k),f;AO$16,f,k;l	k,f,k;n	z,k,k;AO$8,f,f;l	k>>8,f,f;A	f,(N)(U);A(N)(Y),k;AO$16,k,U;l	U,k,U;n	z,U,U;AO$8,k,k;l	U>>8,k,k;A	k,(N)(Z);A(N)(d),U;AO$16,U,Y;l	Y,U,Y;n	z,Y,Y;AO$8,U,U;l	Y>>8,U,U;A	U,(N)(j);r	a5;C$-160,K;C$24399120,J;S	ae;a5:I$16,K,Y;D	Y,Y;A(N)(Y),Y;I$664,H,Z;D	Z,Z;I$20,K,d;D	d,d;I$668,H,j;D	j,j;AO$16,Y,s;l	s,Y,s;n	z,s,s;AO$8,Y,Y;l	s>>8,Y,Y;A	Y,(N)(Z);A(N)(d),Y;AO$16,Y,Z;l	Z,Y,Z;n	z,Z,Z;AO$8,Y,Y;l	Z>>8,Y,Y;A	Y,(N)(j);P$192,L;r	a6;C$-168,K;C$24399120,J;S	ac;a6:I$24,K,Y;D	Y,Y;A(N)(Y),Y;I$672,H,Z;D	Z,Z;I$28,K,d;D	d,d;I$676,H,j;D	j,j;AO$16,Y,s;l	s,Y,s;n	z,s,s;AO$8,Y,Y;l	s>>8,Y,Y;A	Y,(N)(Z);A(N)(d),Y;AO$16,Y,Z;l	Z,Y,Z;n	z,Z,Z;AO$8,Y,Y;l	Z>>8,Y,Y;A	Y,(N)(j);P$256,L;r	a7;C$-192,K;C$24399120,J;S	aa;a7:
C	F,m+0(FP)
A	H,l0+8(FP)
I$208,H,H;C	G,K;C$12432,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn20175(SB)
C	m+0(FP),G
A	40(G),L;T	L,a8;C	g,F
A F,r0+24(FP)
R(Q)
a8:C	32(G),H
A	l0+8(FP),K
I$640,K,J;D	J,J;A	g,(H)(J);I$52,K,K;D	K,K;c(H)(K),J;AG$4,J,J;q	J,(H)(K);C$1,F
A F,r0+24(FP)
R(Q)
a9:n$255,U,Z;w	·_consts+1376(SB),(d,j);I	Z<<2,d,Z;D	Z,Z;c(N)(Z),Z;I$856,L,d;D	d,d;A(N)(d),d;u$22,U,$10,s;n$1020,s,s;I	s,j,j;D	j,j;c(N)(j),j;u$14,U,$18,s;n$1020,s,s;w	·_consts+1392(SB),(z,y);I	s,z,s;D	s,s;c(N)(s),s;u$6,U,$26,z;n$1020,z,z;I	y,z,z;D	z,z;c(N)(z),z;l	j<<24,d,d;l	s<<16,d,d;l	z<<8,d,d;l	Z,d,Z;I$888,L,d;D	d,d;A	Z,(N)(d);I$860,L,d;D	d,d;A(N)(d),d;l	Z,d,Z;I$892,L,d;D	d,d;A	Z,(N)(d);I$864,L,d;D	d,d;A(N)(d),d;l	Z,d,Z;I$896,L,d;D	d,d;A	Z,(N)(d);l	Y,Z,Y;I$900,L,L;D	L,L;A	Y,(N)(L);I$32,K,K;I$4,J,J;aa:I	K,H,L;D	J,Z;A(N)(Z),Z;u$22,Y,$10,d;n$1020,d,d;w	·_consts+1376(SB),(j,s);I	d,j,d;D	d,d;c(N)(d),d;u$14,Y,$18,j;n$1020,j,j;I	s,j,j;D	j,j;c(N)(j),j;u$6,Y,$26,s;n$1020,s,s;w	·_consts+1392(SB),(z,y);I	s,z,s;D	s,s;c(N)(s),s;n$255,Y,z;I	z<<2,y,z;D	z,z;c(N)(z),z;l	j<<24,X,X;l	s<<16,X,X;l	z<<8,X,X;l	d,X,X;l	X,Z,X;I$872,L,Z;D	Z,Z;A	X,(N)(Z);l	f,X,f;I$876,L,Z;D	Z,Z;A	f,(N)(Z);l	f,k,k;I$880,L,Z;D	Z,Z;A	k,(N)(Z);l	k,U,U;I$884,L,Z;D	Z,Z;A	U,(N)(Z);O	K,a9;S	a7;ab:I$832,L,Z;D	Z,Z;A(N)(Z),Z;l	Z,U,Z;I$856,L,d;D	d,d;A	Z,(N)(d);l	Y,Z,Y;I$860,L,L;D	L,L;A	Y,(N)(L);I$24,K,K;I$4,J,J;ac:I	K,H,L;D	J,Z;A(N)(Z),Z;u$22,Y,$10,d;n$1020,d,d;w	·_consts+1376(SB),(j,s);I	d,j,d;D	d,d;c(N)(d),d;u$14,Y,$18,j;n$1020,j,j;I	s,j,j;D	j,j;c(N)(j),j;u$6,Y,$26,s;n$1020,s,s;w	·_consts+1392(SB),(z,y);I	s,z,s;D	s,s;c(N)(s),s;n$255,Y,z;I	z<<2,y,z;D	z,z;c(N)(z),z;l	j<<24,X,X;l	s<<16,X,X;l	z<<8,X,X;l	d,X,X;l	X,Z,X;I$840,L,Z;D	Z,Z;A	X,(N)(Z);l	f,X,f;I$844,L,Z;D	Z,Z;A	f,(N)(Z);l	f,k,k;I$848,L,Z;D	Z,Z;A	k,(N)(Z);l	k,U,U;I$852,L,Z;D	Z,Z;A	U,(N)(Z);O	K,ab;S	a7;ad:I$16,K,K;I$4,J,J;ae:I	K,H,L;D	J,f;A(N)(f),f;I$820,L,k;D	k,k;A(N)(k),k;u$14,k,$18,U;n$1020,U,U;u$6,k,$26,Y;n$1020,Y,Y;w	·_consts+1392(SB),(Z,d);I	Y,Z,Y;D	Y,Y;c(N)(Y),Y;n$255,k,Z;I	Z<<2,d,Z;D	Z,Z;c(N)(Z),Z;u$22,k,$10,d;n$1020,d,d;w	·_consts+1376(SB),(j,s);I	s,U,U;D	U,U;c(N)(U),U;I	d,j,d;D	d,d;c(N)(d),d;l	U<<24,X,X;l	Y<<16,X,X;l	Z<<8,X,X;l	d,X,X;l	X,f,X;I$824,L,f;D	f,f;A	X,(N)(f);I$812,L,f;D	f,f;A(N)(f),f;l	X,f,f;I$828,L,U;D	U,U;A	f,(N)(U);I$816,L,U;D	U,U;A(N)(U),U;l	f,U,f;I$832,L,U;D	U,U;A	f,(N)(U);I$836,L,L;D	L,L;l	f,k,f;A	f,(N)(L);AR$16,K;r	ad;S	a7

TEXT ·Fn20181(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$416,H;C$9120663,K;C$35,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a4;T	F,a2;C	32(G),H;I$24,F,K;D	K,K;C$16,J;A	J,(H)(K);I$4,F,K;D	K,K;C$24404608,J;A	J,(H)(K)
A	l0+8(FP),K
O	K,a0;C	g,J;S	a1;a0:I$4,K,J;D	J,J;A(H)(J),J;a1:I$16,F,G;D	G,G;A	K,(H)(G);I$12,F,K;D	K,K;A	J,(H)(K);S	a3;a2:C	g,F;a3:
A F,r0+16(FP)
R(Q)
a4:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20194(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$416,H;C$9120663,K;C$35,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a4;T	F,a2;C	32(G),H;I$24,F,K;D	K,K;C$24,J;A	J,(H)(K);I$4,F,K;D	K,K;C$24404608,J;A	J,(H)(K)
A	l0+8(FP),K
O	K,a0;C	g,J;S	a1;a0:I$4,K,J;D	J,J;A(H)(J),J;a1:I$16,F,G;D	G,G;A	K,(H)(G);I$12,F,K;D	K,K;A	J,(H)(K);S	a3;a2:C	g,F;a3:
A F,r0+16(FP)
R(Q)
a4:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20196(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$416,H;C$9120663,K;C$35,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a4;T	F,a2;C	32(G),H;I$24,F,K;D	K,K;C$32,J;A	J,(H)(K);I$4,F,K;D	K,K;C$24404608,J;A	J,(H)(K)
A	l0+8(FP),K
O	K,a0;C	g,J;S	a1;a0:I$4,K,J;D	J,J;A(H)(J),J;a1:I$16,F,G;D	G,G;A	K,(H)(G);I$12,F,K;D	K,K;A	J,(H)(K);S	a3;a2:C	g,F;a3:
A F,r0+16(FP)
R(Q)
a4:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn2020(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$84,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn1923(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K
A	l0+8(FP),J
I$80,J,J;D	J,J;A(K)(J),H;D	H,J;A(K)(J),G;W$1,G,L;A	L,(K)(J);P$1,G;AE	a1;I$4,H,J;D	J,J;A(K)(J),K;C$-1008,J;Ad	J,K;r	a0;C F,8a;A H,16a;M ·gcasmFwdFn13207(SB)
C	m+0(FP),K
A	40(K),K;O	K,a2;a0:
R(Q)
a1:C F,8a;A H,16a;M ·gcasmFwdFn13596(SB)
C	m+0(FP),K
A	40(K),K;T	K,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn20216(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$848,H;C$9134324,K;C$311,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a0;C	32(G),H;I$112,F,K;D	K,K;C$24405280,J;A	J,(H)(K);I$56,F,K;D	K,K;C$65539,J;A	J,(H)(K);I$64,F,K;D	K,K;C$12,J;A	J,(H)(K);I$60,F,K;D	K,K;C$32,J;A	J,(H)(K);I$68,F,K;D	K,K;C$16,J;A	J,(H)(K);I$80,F,K;D	K,K;c(H)(K),G;AG$1,G,G;q	G,(H)(K);I$784,F,K;D	K,K;A	J,(H)(K);S	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20221(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;I$80,H,N;D	N,N;c(L)(N),L;I$624,H,H;AZ$1,L,a0;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn20213(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;O	L,a1;O	F,a3;C	g,F
A F,r0+24(FP)
R(Q)
a0:C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn20214(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:T	F,a4;a3:C$1,F
A F,r0+24(FP)
R(Q)
a4:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn20232(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$848,H;C$9134324,K;C$311,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a0;C	32(G),H;I$112,F,K;D	K,K;C$24405280,J;A	J,(H)(K);I$56,F,K;D	K,K;C$65539,J;A	J,(H)(K);I$64,F,K;D	K,K;C$12,J;A	J,(H)(K);I$60,F,K;D	K,K;C$24,J;A	J,(H)(K);I$68,F,K;D	K,K;C$16,J;A	J,(H)(K);I$80,F,K;D	K,K;c(H)(K),G;AG$1,G,G;q	G,(H)(K);I$784,F,K;D	K,K;A	J,(H)(K);S	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20234(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$848,H;C$9134324,K;C$311,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a0;C	32(G),H;I$112,F,K;D	K,K;C$24405280,J;A	J,(H)(K);I$56,F,K;D	K,K;C$65539,J;A	J,(H)(K);I$64,F,K;D	K,K;C$12,J;A	J,(H)(K);I$60,F,K;D	K,K;C$16,J;A	J,(H)(K);I$68,F,K;D	K,K;A	J,(H)(K);I$80,F,K;D	K,K;c(H)(K),G;AG$1,G,G;q	G,(H)(K);I$784,F,K;D	K,K;A	J,(H)(K);S	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20238(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;C	32(F),L;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:W$32,J,J;A	J,80(F);T	H,a2;I$80,H,J;D	J,J;A(L)(J),J;I$16,J,J;D	J,J;A(L)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
A	H,l0+8(FP)
C(t),K;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$88,K;C$9120612,J;C$56,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),L
A	40(L),N;T	N,a3;a1:
R(Q)
a2:C	F,L;a3:A	80(L),F;I$32,F,F;A	F,80(L)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn20343(SB),$416-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
AY$3,J,K;A	K,116a;I$256,K,K;C	32(F),J;C	J,400a;C	K,F;C$32,H;T H,gcasmdivs68;AR$1,H;AE gcasmdivs68;BA H,F,F;B gcasmdivd68;gcasmdivs68:V(F,H),8a;M Hp233(SB);A 16a,F;gcasmdivd68:
A	l0+8(FP),K
I$112,K,J
A	l1+12(FP),H
T	H,a6;AR$112,K;AE	a6;A	116a,G;P$128,G;AE	a0;P$256,G;AE	a0;P$192,G;r	a6;a0:I$384,K,L;D	L,L;C	400a,N;A	F,(N)(L);I$13,H,L;D	L,L;c(N)(L),L;I$12,H,X;D	X,X;c(N)(X),X;q	X,35a;Aq$24,X,$8,f;AG	L<<16,f,L;A	L,112a;I$15,H,f;D	f,f;c(N)(f),f;A	f,100a;I$14,H,k;D	k,k;c(N)(k),k;AG	k<<8,f,k;AG	L,k,k;W$128,G,U;D	U,U;w	·_consts+1408(SB),(Y,Z);I	U>>2,Y,Y;D	Y,Y;A(N)(Y),Y;l	k,Y,Y;u$14,Y,$18,d;n$1020,d,d;I	d,Z,d;D	d,d;A(N)(d),d;u$22,Y,$10,j;n$1020,j,j;w	·_consts+1424(SB),(s,z);I	j,s,j;D	j,j;A(N)(j),j;u$6,Y,$26,y;n$1020,y,y;I	y,z,y;D	y,y;A(N)(y),y;n$255,Y,Y;l	j,d,d;l	d,y,d;I$9,H,j;D	j,j;c(N)(j),j;I$8,H,y;D	y,y;c(N)(y),y;q	y,34a;Aq$24,y,$8,AP;AG	j<<16,AP,j;A	j,108a;I$11,H,AP;D	AP,AP;c(N)(AP),AP;I$10,H,AL;D	AL,AL;c(N)(AL),AL;AG	AL<<8,AP,AL;AG	j,AL,AL;I$1,H,AM;D	AM,AM;c(N)(AM),AM;D	H,AQ;c(N)(AQ),AQ;Aq$24,AQ,$8,AN;AG	AM<<16,AN,AM;I$3,H,AN;D	AN,AN;c(N)(AN),AN;I$2,H,Aa;D	Aa,Aa;c(N)(Aa),Aa;AG	Aa<<8,AN,Aa;AG	AM,Aa,Aa;w	·_consts+1456(SB),(AD,t);I	U>>2,AD,AD;D	AD,AD;A(N)(AD),AD;l	Aa,AD,AD;u$14,AD,$18,Q;n$1020,Q,Q;I	Q,Z,Q;D	Q,Q;A(N)(Q),Q;u$22,AD,$10,F;n$1020,F,F;I	s,F,F;D	F,F;A(N)(F),F;u$6,AD,$26,j;n$1020,j,j;I	z,j,j;D	j,j;A(N)(j),j;n$255,AD,AD;w	·_consts+1440(SB),(y,f);I	Y<<2,y,Y;D	Y,Y;A(N)(Y),Y;l	Y,d,Y;I	U>>2,f,f;D	f,f;A(N)(f),f;l	AL,f,f;u$14,f,$18,d;n$1020,d,d;I	d,Z,d;D	d,d;A(N)(d),d;u$22,f,$10,L;n$1020,L,L;I	s,L,L;D	L,L;A(N)(L),L;u$6,f,$26,X;n$1020,X,X;I	X,z,X;D	X,X;A(N)(X),X;n$255,f,f;I	f<<2,y,f;D	f,f;A(N)(f),f;l	L,d,L;l	L,X,L;l	f,L,L;l	Y,L,X;I	AD<<2,y,f;D	f,f;A(N)(f),f;l	F,Q,d;l	d,j,d;l	f,d,f;l	X,f,d;I$5,H,j;D	j,j;c(N)(j),j;I$4,H,AD;D	AD,AD;c(N)(AD),AD;Aq$24,AD,$8,Q;AG	j<<16,Q,j;A	j,104a;I$7,H,Q;D	Q,Q;c(N)(Q),Q;I$6,H,F;D	F,F;c(N)(F),F;AG	F<<8,Q,F;AG	j,F,F;I	U>>2,t,t;D	t,t;A(N)(t),t;l	F,t,t;u$14,t,$18,j;n$1020,j,j;I	j,Z,Z;D	Z,Z;A(N)(Z),Z;u$22,t,$10,j;n$1020,j,j;I	s,j,j;D	j,j;A(N)(j),j;u$6,t,$26,s;n$1020,s,s;I	z,s,s;D	s,s;A(N)(s),s;n$255,t,z;I	z<<2,y,z;D	z,z;A(N)(z),z;l	j,Z,Z;l	Z,s,Z;l	z,Z,Z;l	L,Z,L;l	f,L,f;l	f,X,X;AY$8,d,Z;C$-16711936,j;n	j,Z,Z;u$8,d,$24,d;C$16711935,s;n	s,d,d;AG	Z,d,Z;l	Y,L,L;AO$16,X,X;l	Z,X,Y;l	f,Y,Z;AO$16,L,d;l	L,d,d;C$4278255360,z;n	z,d,d;AO$8,L,L;l	d>>8,L,L;l	X,L,X;l	Z,X,d;l	L,Y,L;P$129,G;AH	a1;C	g,y;C	g,Y;S	a3;a1:q	AD,33a;I$20,H,Y;D	Y,Y;A(N)(Y),Y;I$16,H,y;D	y,y;A(N)(y),y;AO$16,Y,t;l	t,Y,t;n	z,t,t;AO$8,Y,Y;AO$16,y,AD;l	AD,y,AD;n	z,AD,AD;AO$8,y,y;l	t>>8,Y,Y;l	AD>>8,y,y;P$193,G;AH	a2;P$129,G;c	33a,AD;S	a3;a2:I$28,H,AD;D	AD,AD;A(N)(AD),AD;I$24,H,H;D	H,H;A(N)(H),H;AO$16,H,t;l	t,H,t;n	z,t,t;AO$8,H,H;l	t>>8,H,H;AO$16,AD,t;l	t,AD,t;n	z,t,t;AO$8,AD,AD;l	t>>8,AD,AD;l	d,H,d;l	AD,L,L;P$129,G;c	33a,AD;a3:A	J,84a;A	k,40a;A	AP,96a;A	AL,36a;A	AN,92a;A	Aa,124a;A	Q,88a;A	F,120a;A	d,80a;A	L,76a;C	U,392a;I$312,K,H;D	H,H;AF$1,L,d,t;l	AL,t,t;A	t,(N)(H);I$244,K,H;D	H,H;AF$3,L,d,t;l	F,t,t;A	t,(N)(H);I$188,K,H;D	H,H;AF$31,L,d,t;l	k,t,t;A	t,(N)(H);I$124,K,H;D	H,H;AF$19,L,d,t;l	k,t,t;A	t,(N)(H);l	Z,y,H;A	H,72a;I$316,K,Z;D	Z,Z;AF$1,H,L,y;l	k,y,y;A	y,(N)(Z);I$248,K,Z;D	Z,Z;AF$3,H,L,y;l	AL,y,y;A	y,(N)(Z);I$176,K,Z;D	Z,Z;AF$31,H,L,y;l	Aa,y,y;A	y,(N)(Z);D	J,Z;AF$19,H,L,y;l	Aa,y,y;A	y,(N)(Z);l	f,Y,f;l	X,f,X;A	X,68a;I$308,K,f;D	f,f;AF$1,d,X,Y;l	F,Y,Y;A	Y,(N)(f);I$304,K,f;D	f,f;AF$1,X,H,Y;l	Aa,Y,Y;A	Y,(N)(f);I$252,K,f;D	f,f;AF$3,X,H,Y;l	k,Y,Y;A	Y,(N)(f);I$240,K,f;D	f,f;AF$3,d,X,Y;l	Aa,Y,Y;A	Y,(N)(f);I$184,K,f;D	f,f;AF$31,d,X,Y;l	AL,Y,Y;A	Y,(N)(f);I$180,K,f;D	f,f;AF$31,X,H,Y;l	F,Y,Y;A	Y,(N)(f);I$120,K,f;D	f,f;AF$19,d,X,Y;l	AL,Y,Y;A	Y,(N)(f);I$116,K,f;D	f,f;AF$19,X,H,Y;l	F,Y,Y;A	Y,(N)(f);w	·_consts+1472(SB),(f,Y);I	U>>2,f,f;D	f,f;A(N)(f),f;l	f,L,f;u$14,f,$18,Z;n$1020,Z,Z;u$22,f,$10,y;n$1020,y,y;u$6,f,$26,t;n$1020,t,t;n$255,f,f;I	U>>2,Y,Y;D	Y,Y;A(N)(Y),Y;l	Y,d,Y;u$14,Y,$18,G;n$1020,G,G;u$22,Y,$10,J;n$1020,J,J;w	·_consts+1432(SB),(d,L);I	Z,L,Z;D	Z,Z;A(N)(Z),Z;I	y,d,y;D	y,y;A(N)(y),y;l	Z,y,Z;I	G,L,G;D	G,G;A(N)(G),G;I	J,d,J;D	J,J;A(N)(J),J;u$6,Y,$26,y;n$1020,y,y;n$255,Y,Y;w	·_consts+1416(SB),(z,Aa);I	t,Aa,t;D	t,t;A(N)(t),t;I	f<<2,z,f;D	f,f;A(N)(f),f;l	Z,t,Z;l	f,Z,f;I	y,Aa,Z;D	Z,Z;A(N)(Z),Z;I	Y<<2,z,Y;D	Y,Y;A(N)(Y),Y;l	G,J,J;l	J,Z,J;l	Y,J,J;l	f,J,G;w	·_consts+1488(SB),(Y,Z);I	U>>2,Y,Y;D	Y,Y;A(N)(Y),Y;l	Y,H,Y;u$14,Y,$18,y;n$1020,y,y;I	y,L,y;D	y,y;A(N)(y),y;u$22,Y,$10,t;n$1020,t,t;I	d,t,t;D	t,t;A(N)(t),t;u$6,Y,$26,H;n$1020,H,H;I	H,Aa,H;D	H,H;A(N)(H),H;n$255,Y,Y;I	Y<<2,z,Y;D	Y,Y;A(N)(Y),Y;l	y,t,y;l	y,H,H;l	Y,H,H;l	G,H,Y;I	U>>2,Z,Z;D	Z,Z;A(N)(Z),Z;l	Z,X,Z;u$14,Z,$18,y;n$1020,y,y;I	y,L,L;D	L,L;A(N)(L),L;u$22,Z,$10,y;n$1020,y,y;I	d,y,d;D	d,d;A(N)(d),d;u$6,Z,$26,y;n$1020,y,y;I	y,Aa,y;D	y,y;A(N)(y),y;n$255,Z,Z;I	Z<<2,z,Z;D	Z,Z;A(N)(Z),Z;l	L,d,L;l	L,y,L;l	Z,L,L;l	J,L,J;l	H,J,H;l	H,G,G;l	J,f,J;AY$8,J,L;n	j,L,L;u$8,J,$24,J;n	s,J,J;AG	L,J,J;l	G,J,L;I$268,K,f;D	f,f;I$264,K,Z;D	Z,Z;I$196,K,d;D	d,d;I$192,K,z;D	z,z;I$132,K,y;D	y,y;I$128,K,Aa;D	Aa,Aa;I$260,K,t;D	t,t;I$256,K,s;D	s,s;I$204,K,j;D	j,j;I$200,K,U;D	U,U;C	U,384a;I$140,K,U;D	U,U;C	U,376a;I$136,K,U;D	U,U;C	U,368a;I$288,K,U;D	U,U;C	U,360a;AF$3,AL,Q,Q;A	Q,172a;I$224,K,U;D	U,U;C	U,352a;u$7,AQ,$1,AQ;AG	k<<1,AQ,AQ;A	AQ,168a;I$160,K,U;D	U,U;C	U,344a;AF$19,AM,k,AM;A	AM,164a;I$300,K,U;D	U,U;C	U,336a;AF$3,F,AN,AN;A	AN,160a;I$292,K,U;D	U,U;C	U,328a;AF$3,k,AP,AP;A	AP,156a;I$236,K,U;D	U,U;C	U,320a;c	35a,U;u$7,U,$1,U;AG	AL<<1,U,U;A	U,152a;I$228,K,U;D	U,U;C	U,312a;u$7,AD,$1,AD;A	124a,U;AG	U<<1,AD,AD;A	AD,148a;I$172,K,AD;D	AD,AD;C	AD,304a;A	112a,AD;AF$19,AD,AL,AD;A	AD,144a;I$164,K,AD;D	AD,AD;C	AD,296a;A	104a,AD;AF$19,AD,U,AD;A	AD,140a;I$296,K,AD;D	AD,AD;C	AD,288a;A	100a,AD;AF$3,U,AD,AD;A	AD,136a;I$232,K,AD;D	AD,AD;C	AD,280a;c	34a,AD;u$7,AD,$1,AD;AG	F<<1,AD,AD;A	AD,132a;I$168,K,AD;D	AD,AD;C	AD,272a;A	108a,AD;AF$19,AD,F,AD;A	AD,128a;I$284,K,AD;D	AD,AD;C	AD,264a;I$280,K,AD;D	AD,AD;C	AD,256a;I$212,K,AD;D	AD,AD;C	AD,248a;I$208,K,AD;D	AD,AD;C	AD,240a;I$148,K,AD;D	AD,AD;C	AD,232a;I$144,K,AD;D	AD,AD;C	AD,224a;I$276,K,AD;D	AD,AD;C	AD,216a;I$272,K,AD;D	AD,AD;C	AD,208a;I$220,K,AD;D	AD,AD;C	AD,200a;I$216,K,AD;D	AD,AD;C	AD,192a;I$156,K,AD;D	AD,AD;C	AD,184a;I$152,K,K;D	K,K;C	K,176a;AO$16,Y,K;l	K,Y,K;C$4278255360,AD;n	AD,K,K;AO$8,Y,Y;l	K>>8,Y,K;l	G,K,K;l	k,K,G;l	J,G,J;AO$16,H,H;l	H,K,K;l	U,K,G;A	G,64a;l	F,H,H;l	L,H,H;A	H,60a;AF$3,H,G,Y;A	76a,U;l	U,Y,Y;AF$3,G,J,F;A	80a,k;l	k,F,F;AF$31,H,G,AP;l	X,AP,AP;AF$31,G,J,AN;A	72a,AD;l	AD,AN,AN;AF$19,H,G,AM;l	X,AM,AM;AF$19,G,J,AQ;l	AD,AQ,AQ;l	AL,K,K;l	L,K,K;A	K,56a;AF$3,J,K,L;l	X,L,L;AF$3,K,H,AL;l	AL,AD,AL;AF$31,J,K,Q;l	U,Q,Q;AF$31,K,H,AD;l	AD,k,AD;AF$19,J,K,X;l	U,X,X;AF$19,K,H,U;l	U,k,U;A	Y,(N)(f);A	F,(N)(Z);A	AP,(N)(d);A	AN,(N)(z);A	AM,(N)(y);A	AQ,(N)(Aa);A	L,(N)(t);A	AL,(N)(s);A	Q,(N)(j);C	384a,L;A	AD,(N)(L);C	376a,L;A	X,(N)(L);C	368a,L;A	U,(N)(L);w	·_consts+1504(SB),(L,X);C	392a,f;I	f>>2,L,L;D	L,L;A(N)(L),L;l	L,J,L;u$14,L,$18,U;n$1020,U,U;u$22,L,$10,Y;n$1020,Y,Y;u$6,L,$26,Z;n$1020,Z,Z;n$255,L,L;I	f>>2,X,X;D	X,X;A(N)(X),X;l	X,K,X;u$14,X,$18,d;n$1020,d,d;w	·_consts+1416(SB),(j,s);I	U,j,U;D	U,U;A(N)(U),U;I	Y,s,Y;D	Y,Y;A(N)(Y),Y;l	U,Y,U;I	d,j,Y;D	Y,Y;A(N)(Y),Y;u$22,X,$10,d;n$1020,d,d;I	d,s,d;D	d,d;A(N)(d),d;u$6,X,$26,z;n$1020,z,z;w	·_consts+1432(SB),(y,AP);I	Z,y,Z;D	Z,Z;A(N)(Z),Z;I	L<<2,AP,L;D	L,L;A(N)(L),L;l	Z,U,U;l	U,L,L;I	z,y,U;D	U,U;A(N)(U),U;n$255,X,X;I	X<<2,AP,X;D	X,X;A(N)(X),X;l	Y,d,Y;l	U,Y,U;l	U,X,X;l	L,X,U;w	·_consts+1520(SB),(Y,Z);I	f>>2,Y,Y;D	Y,Y;A(N)(Y),Y;l	Y,G,Y;u$14,Y,$18,d;n$1020,d,d;I	j,d,d;D	d,d;A(N)(d),d;u$22,Y,$10,z;n$1020,z,z;I	z,s,z;D	z,z;A(N)(z),z;u$6,Y,$26,AL;n$1020,AL,AL;I	y,AL,AL;D	AL,AL;A(N)(AL),AL;n$255,Y,Y;I	Y<<2,AP,Y;D	Y,Y;A(N)(Y),Y;l	d,z,d;l	AL,d,d;l	d,Y,Y;l	U,Y,d;I	f>>2,Z,f;D	f,f;A(N)(f),f;l	f,H,f;u$14,f,$18,Z;n$1020,Z,Z;I	j,Z,Z;D	Z,Z;A(N)(Z),Z;u$22,f,$10,j;n$1020,j,j;I	s,j,j;D	j,j;A(N)(j),j;u$6,f,$26,s;n$1020,s,s;I	y,s,s;D	s,s;A(N)(s),s;n$255,f,f;I	f<<2,AP,f;D	f,f;A(N)(f),f;l	Z,j,Z;l	s,Z,Z;l	Z,f,f;l	X,f,X;l	Y,X,f;l	f,U,U;AY$8,d,Y;C$-16711936,Z;n	Z,Y,Y;u$8,d,$24,Z;C$16711935,d;n	d,Z,Z;AG	Y,Z,Y;l	L,X,L;A	68a,X;l	f,X,Z;AO$16,U,U;l	Y,U,Y;l	f,Y,f;A	72a,d;l	f,d,j;A	j,52a;A	172a,s;l	j,s,s;A	168a,z;l	z,j,z;A	164a,y;l	y,j,y;AO$16,L,AP;l	L,AP,AP;C$4278255360,AL;n	AL,AP,AP;AO$8,L,L;l	AP>>8,L,L;A	76a,AP;l	AP,L,AL;l	Y,AL,Y;A	Y,48a;A	160a,AL;l	AL,Y,AL;l	U,L,L;l	Z,L,U;A	U,44a;A	156a,Z;l	U,Z,Z;A	152a,AM;l	AM,Y,AM;A	148a,AQ;l	U,AQ,AQ;A	144a,AN;l	AN,Y,AN;A	140a,Aa;l	U,Aa,Aa;l	L,k,L;l	f,L,L;A	136a,f;l	L,f,f;A	132a,AD;l	AD,L,AD;A	128a,t;l	t,L,t;AF$3,U,j,Q;l	Q,J,Q;AF$3,j,Y,F;l	F,K,F;AF$31,U,j,d;l	d,H,d;AF$31,j,Y,X;l	X,G,X;AF$19,U,j,k;l	k,H,k;AF$19,j,Y,AP;l	AP,G,AP;AF$3,Y,L,j;l	j,H,j;AF$3,L,U,H;l	H,G,H;AF$31,Y,L,G;l	G,J,G;A	G,172a;AF$31,L,U,G;l	G,K,G;AF$19,Y,L,Y;l	Y,J,Y;AF$19,L,U,U;l	U,K,U;C	360a,K;A	s,(N)(K);C	352a,K;A	z,(N)(K);C	344a,K;A	y,(N)(K);C	336a,K;A	AL,(N)(K);C	328a,K;A	Z,(N)(K);C	320a,K;A	AM,(N)(K);C	312a,K;A	AQ,(N)(K);C	304a,K;A	AN,(N)(K);C	296a,K;A	Aa,(N)(K);C	288a,K;A	f,(N)(K);C	280a,K;A	AD,(N)(K);C	272a,K;A	t,(N)(K);C	264a,K;A	Q,(N)(K);C	256a,K;A	F,(N)(K);C	248a,K;A	d,(N)(K);C	240a,K;A	X,(N)(K);C	232a,K;A	k,(N)(K);C	224a,K;A	AP,(N)(K);C	216a,K;A	j,(N)(K);C	208a,K;A	H,(N)(K);C	200a,H;A	172a,K;A	K,(N)(H);C	192a,H;A	G,(N)(H);C	184a,H;A	Y,(N)(H);C	176a,H;A	U,(N)(H);AH	a4
A	l0+8(FP),K
A	84a,J;S	a6;a4:
A	l0+8(FP),H
I$348,H,K;D	K,K;A	48a,G;A	52a,X;AF$1,X,G,f;l	f,J,f;A	f,(N)(K);I$344,H,K;D	K,K;AF$1,G,L,f;A	56a,k;l	f,k,f;A	f,(N)(K);I$340,H,K;D	K,K;A	44a,f;AF$1,L,f,U;A	60a,Y;l	U,Y,U;A	U,(N)(K);I$336,H,K;D	K,K;AF$1,f,X,U;A	64a,Z;l	U,Z,U;A	U,(N)(K);I$332,H,K;D	K,K;AF$1,Z,J,U;A	76a,d;l	d,U,U;A	U,(N)(K);I$328,H,K;D	K,K;AF$1,J,k,J;A	80a,U;l	U,J,J;A	J,(N)(K);I$324,H,K;D	K,K;AF$1,k,Y,J;A	68a,k;l	J,k,J;A	J,(N)(K);I$320,H,K;D	K,K;AF$1,Y,Z,J;A	72a,Y;l	Y,J,J;A	J,(N)(K);A	116a,K;P$193,K;AH	a5;C	H,K;A	84a,J;S	a6;a5:I$380,H,K;D	K,K;AF$13,Y,d,J;A	40a,Z;l	Z,J,J;A	J,(N)(K);I$376,H,K;D	K,K;AF$13,d,U,J;A	36a,d;l	d,J,J;A	J,(N)(K);I$372,H,K;D	K,K;AF$13,U,k,J;A	120a,U;l	U,J,J;A	J,(N)(K);I$368,H,K;D	K,K;AF$13,k,Y,J;A	124a,k;l	k,J,J;A	J,(N)(K);I$364,H,K;D	K,K;A	100a,J;AF$1,k,J,J;l	J,G,J;A	J,(N)(K);I$360,H,K;D	K,K;A	96a,J;AF$1,Z,J,J;l	L,J,J;A	J,(N)(K);I$356,H,K;D	K,K;A	88a,J;AF$1,d,J,J;l	f,J,J;A	J,(N)(K);I$352,H,K;D	K,K;A	92a,J;AF$1,U,J,J;l	X,J,J;A	J,(N)(K);C	H,K;A	84a,J;a6:I$56,K,H;I$8,K,G;D	G,G;C	400a,L;A(L)(G),G;I$4,K,N;D	N,N;A(L)(N),N;I$64,K,X;D	X,X;I$100,K,f;D	f,f;I$96,K,k;D	k,k;I$88,K,U;D	U,U;W$1,N,N;n$7,N,N;AY$2,G,G;I$56,G,G;n$56,G,G;AG	N,G,G;D	H,H;C	g,(L)(H);C	g,(L)(X);A	J,(L)(f);C$12647,J;A	J,(L)(k);C	g,(L)(U);q	G,(L)(H);I$104,K,H;D	H,H;A	g,(L)(H);D	K,H;c(L)(H),K;AG$2,K,K;q	K,(L)(H);C$1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn20349(SB),$448-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
AY$3,J,K;A	K,148a;I$256,K,K;C	32(F),J;C	J,432a;C	K,F;C$32,H;T H,gcasmdivs72;AR$1,H;AE gcasmdivs72;BA H,F,F;B gcasmdivd72;gcasmdivs72:V(F,H),8a;M Hp233(SB);A 16a,F;gcasmdivd72:
A	l0+8(FP),K
I$648,K,J
A	l1+12(FP),H
T	H,a6;AR$648,K;AE	a6;A	148a,G;P$128,G;AE	a0;P$256,G;AE	a0;P$192,G;r	a6;a0:I$920,K,L;D	L,L;C	432a,N;A	F,(N)(L);I$13,H,L;D	L,L;c(N)(L),L;I$12,H,X;D	X,X;c(N)(X),X;q	X,67a;Aq$24,X,$8,f;AG	L<<16,f,L;A	L,144a;I$15,H,f;D	f,f;c(N)(f),f;A	f,132a;I$14,H,k;D	k,k;c(N)(k),k;AG	k<<8,f,k;AG	L,k,k;W$128,G,U;D	U,U;w	·_consts+1408(SB),(Y,Z);I	U>>2,Y,Y;D	Y,Y;A(N)(Y),Y;l	k,Y,Y;u$14,Y,$18,d;n$1020,d,d;I	d,Z,d;D	d,d;A(N)(d),d;u$22,Y,$10,j;n$1020,j,j;w	·_consts+1424(SB),(s,z);I	j,s,j;D	j,j;A(N)(j),j;u$6,Y,$26,y;n$1020,y,y;I	y,z,y;D	y,y;A(N)(y),y;n$255,Y,Y;l	j,d,d;l	y,d,d;I$9,H,j;D	j,j;c(N)(j),j;I$8,H,y;D	y,y;c(N)(y),y;q	y,66a;Aq$24,y,$8,AP;AG	j<<16,AP,j;A	j,140a;I$11,H,AP;D	AP,AP;c(N)(AP),AP;I$10,H,AL;D	AL,AL;c(N)(AL),AL;AG	AL<<8,AP,AL;AG	j,AL,AL;I$1,H,AM;D	AM,AM;c(N)(AM),AM;D	H,AQ;c(N)(AQ),AQ;Aq$24,AQ,$8,AN;AG	AM<<16,AN,AM;I$3,H,AN;D	AN,AN;c(N)(AN),AN;I$2,H,Aa;D	Aa,Aa;c(N)(Aa),Aa;AG	Aa<<8,AN,Aa;AG	AM,Aa,Aa;w	·_consts+1456(SB),(AD,t);I	U>>2,AD,AD;D	AD,AD;A(N)(AD),AD;l	Aa,AD,AD;u$14,AD,$18,Q;n$1020,Q,Q;I	Q,Z,Q;D	Q,Q;A(N)(Q),Q;u$22,AD,$10,F;n$1020,F,F;I	s,F,F;D	F,F;A(N)(F),F;u$6,AD,$26,j;n$1020,j,j;I	z,j,j;D	j,j;A(N)(j),j;n$255,AD,AD;w	·_consts+1440(SB),(y,f);I	Y<<2,y,Y;D	Y,Y;A(N)(Y),Y;l	Y,d,Y;I	U>>2,f,f;D	f,f;A(N)(f),f;l	AL,f,f;u$14,f,$18,d;n$1020,d,d;I	d,Z,d;D	d,d;A(N)(d),d;u$22,f,$10,L;n$1020,L,L;I	s,L,L;D	L,L;A(N)(L),L;u$6,f,$26,X;n$1020,X,X;I	X,z,X;D	X,X;A(N)(X),X;n$255,f,f;I	f<<2,y,f;D	f,f;A(N)(f),f;l	L,d,L;l	X,L,L;l	f,L,L;l	Y,L,X;I	AD<<2,y,f;D	f,f;A(N)(f),f;l	F,Q,d;l	j,d,d;l	f,d,f;l	X,f,d;I$5,H,j;D	j,j;c(N)(j),j;I$4,H,AD;D	AD,AD;c(N)(AD),AD;Aq$24,AD,$8,Q;AG	j<<16,Q,j;A	j,136a;I$7,H,Q;D	Q,Q;c(N)(Q),Q;I$6,H,F;D	F,F;c(N)(F),F;AG	F<<8,Q,F;AG	j,F,F;I	U>>2,t,t;D	t,t;A(N)(t),t;l	F,t,t;u$14,t,$18,j;n$1020,j,j;I	j,Z,Z;D	Z,Z;A(N)(Z),Z;u$22,t,$10,j;n$1020,j,j;I	s,j,j;D	j,j;A(N)(j),j;u$6,t,$26,s;n$1020,s,s;I	z,s,s;D	s,s;A(N)(s),s;n$255,t,z;I	z<<2,y,z;D	z,z;A(N)(z),z;l	j,Z,Z;l	s,Z,Z;l	z,Z,Z;l	L,Z,L;l	f,L,f;l	f,X,X;AY$8,d,Z;C$-16711936,j;n	j,Z,Z;u$8,d,$24,d;C$16711935,s;n	s,d,d;AG	Z,d,Z;l	L,Y,L;AO$16,X,X;l	Z,X,Y;l	f,Y,Z;AO$16,L,d;l	L,d,d;C$4278255360,z;n	z,d,d;AO$8,L,L;l	d>>8,L,L;l	X,L,X;l	Z,X,d;l	L,Y,L;P$129,G;AH	a1;C	g,y;C	g,Y;S	a3;a1:q	AD,65a;I$20,H,Y;D	Y,Y;A(N)(Y),Y;I$16,H,y;D	y,y;A(N)(y),y;AO$16,Y,t;l	t,Y,t;n	z,t,t;AO$8,Y,Y;AO$16,y,AD;l	AD,y,AD;n	z,AD,AD;AO$8,y,y;l	t>>8,Y,Y;l	AD>>8,y,y;P$193,G;AH	a2;P$129,G;c	65a,AD;S	a3;a2:I$28,H,AD;D	AD,AD;A(N)(AD),AD;I$24,H,t;D	t,t;A(N)(t),t;AO$16,t,H;l	H,t,H;n	z,H,H;AO$8,t,t;l	H>>8,t,t;AO$16,AD,H;l	H,AD,H;n	z,H,H;AO$8,AD,AD;l	H>>8,AD,AD;l	d,t,d;l	AD,L,L;P$129,G;c	65a,AD;a3:A	J,116a;A	k,72a;A	AP,128a;A	AL,68a;A	AN,124a;A	Aa,156a;A	Q,120a;A	F,152a;A	d,112a;A	L,108a;C	U,424a;I$848,K,t;D	t,t;AF$1,L,d,H;l	AL,H,H;A	H,(N)(t);I$780,K,t;D	t,t;AF$3,L,d,H;l	F,H,H;A	H,(N)(t);I$724,K,t;D	t,t;AF$31,L,d,H;l	k,H,H;A	H,(N)(t);I$660,K,t;D	t,t;AF$19,L,d,H;l	k,H,H;A	H,(N)(t);l	Z,y,Z;A	Z,104a;I$852,K,y;D	y,y;AF$1,Z,L,t;l	k,t,t;A	t,(N)(y);I$784,K,y;D	y,y;AF$3,Z,L,t;l	AL,t,t;A	t,(N)(y);I$712,K,y;D	y,y;AF$31,Z,L,t;l	Aa,t,t;A	t,(N)(y);D	J,y;AF$19,Z,L,t;l	Aa,t,t;A	t,(N)(y);l	f,Y,f;l	X,f,X;A	X,100a;I$844,K,f;D	f,f;AF$1,d,X,Y;l	F,Y,Y;A	Y,(N)(f);I$840,K,f;D	f,f;AF$1,X,Z,Y;l	Aa,Y,Y;A	Y,(N)(f);I$788,K,f;D	f,f;AF$3,X,Z,Y;l	k,Y,Y;A	Y,(N)(f);I$776,K,f;D	f,f;AF$3,d,X,Y;l	Aa,Y,Y;A	Y,(N)(f);I$720,K,f;D	f,f;AF$31,d,X,Y;l	AL,Y,Y;A	Y,(N)(f);I$716,K,f;D	f,f;AF$31,X,Z,Y;l	F,Y,Y;A	Y,(N)(f);I$656,K,f;D	f,f;AF$19,d,X,Y;l	AL,Y,Y;A	Y,(N)(f);I$652,K,f;D	f,f;AF$19,X,Z,Y;l	F,Y,Y;A	Y,(N)(f);w	·_consts+1472(SB),(f,Y);I	U>>2,f,f;D	f,f;A(N)(f),f;l	f,L,f;u$14,f,$18,y;n$1020,y,y;u$22,f,$10,t;n$1020,t,t;u$6,f,$26,H;n$1020,H,H;n$255,f,f;I	U>>2,Y,Y;D	Y,Y;A(N)(Y),Y;l	Y,d,Y;u$14,Y,$18,G;n$1020,G,G;u$22,Y,$10,J;n$1020,J,J;w	·_consts+1432(SB),(d,L);I	y,L,y;D	y,y;A(N)(y),y;I	t,d,t;D	t,t;A(N)(t),t;l	y,t,y;I	G,L,G;D	G,G;A(N)(G),G;I	J,d,t;D	t,t;A(N)(t),t;u$6,Y,$26,J;n$1020,J,J;n$255,Y,Y;w	·_consts+1416(SB),(z,Aa);I	H,Aa,H;D	H,H;A(N)(H),H;I	f<<2,z,f;D	f,f;A(N)(f),f;l	H,y,y;l	y,f,f;I	J,Aa,y;D	y,y;A(N)(y),y;I	Y<<2,z,Y;D	Y,Y;A(N)(Y),Y;l	G,t,G;l	y,G,G;l	G,Y,G;l	G,f,Y;w	·_consts+1488(SB),(y,t);I	U>>2,y,y;D	y,y;A(N)(y),y;l	y,Z,y;u$14,y,$18,H;n$1020,H,H;I	H,L,H;D	H,H;A(N)(H),H;u$22,y,$10,J;n$1020,J,J;I	d,J,J;D	J,J;A(N)(J),J;u$6,y,$26,Z;n$1020,Z,Z;I	Z,Aa,Z;D	Z,Z;A(N)(Z),Z;n$255,y,y;I	y<<2,z,y;D	y,y;A(N)(y),y;l	H,J,H;l	H,Z,Z;l	y,Z,Z;l	Z,Y,y;I	U>>2,t,t;D	t,t;A(N)(t),t;l	t,X,t;u$14,t,$18,H;n$1020,H,H;I	H,L,L;D	L,L;A(N)(L),L;u$22,t,$10,H;n$1020,H,H;I	d,H,d;D	d,d;A(N)(d),d;u$6,t,$26,H;n$1020,H,H;I	H,Aa,Aa;D	Aa,Aa;A(N)(Aa),Aa;n$255,t,t;I	t<<2,z,z;D	z,z;A(N)(z),z;l	L,d,L;l	L,Aa,L;l	z,L,L;l	G,L,G;l	Z,G,L;l	L,Y,Y;l	f,G,G;AY$8,G,f;n	j,f,f;u$8,G,$24,G;n	s,G,G;AG	f,G,G;l	Y,G,f;I$804,K,Z;D	Z,Z;I$800,K,d;D	d,d;I$732,K,z;D	z,z;I$728,K,Aa;D	Aa,Aa;I$668,K,t;D	t,t;I$664,K,H;D	H,H;I$796,K,J;D	J,J;I$792,K,s;D	s,s;I$740,K,j;D	j,j;I$736,K,U;D	U,U;C	U,416a;I$676,K,U;D	U,U;C	U,408a;I$672,K,U;D	U,U;C	U,400a;I$824,K,U;D	U,U;C	U,392a;AF$3,AL,Q,Q;A	Q,204a;I$760,K,U;D	U,U;C	U,384a;u$7,AQ,$1,AQ;AG	k<<1,AQ,AQ;A	AQ,200a;I$696,K,U;D	U,U;C	U,376a;AF$19,AM,k,AM;A	AM,196a;I$836,K,U;D	U,U;C	U,368a;AF$3,F,AN,AN;A	AN,192a;I$828,K,U;D	U,U;C	U,360a;AF$3,k,AP,AP;A	AP,188a;I$772,K,U;D	U,U;C	U,352a;c	67a,U;u$7,U,$1,U;AG	AL<<1,U,U;A	U,184a;I$764,K,U;D	U,U;C	U,344a;u$7,AD,$1,AD;A	156a,U;AG	U<<1,AD,AD;A	AD,180a;I$708,K,AD;D	AD,AD;C	AD,336a;A	144a,AD;AF$19,AD,AL,AD;A	AD,176a;I$700,K,AD;D	AD,AD;C	AD,328a;A	136a,AD;AF$19,AD,U,AD;A	AD,172a;I$832,K,AD;D	AD,AD;C	AD,320a;A	132a,AD;AF$3,U,AD,AD;A	AD,168a;I$768,K,AD;D	AD,AD;C	AD,312a;c	66a,AD;u$7,AD,$1,AD;AG	F<<1,AD,AD;A	AD,164a;I$704,K,AD;D	AD,AD;C	AD,304a;A	140a,AD;AF$19,AD,F,AD;A	AD,160a;I$820,K,AD;D	AD,AD;C	AD,296a;I$816,K,AD;D	AD,AD;C	AD,288a;I$748,K,AD;D	AD,AD;C	AD,280a;I$744,K,AD;D	AD,AD;C	AD,272a;I$684,K,AD;D	AD,AD;C	AD,264a;I$680,K,AD;D	AD,AD;C	AD,256a;I$812,K,AD;D	AD,AD;C	AD,248a;I$808,K,AD;D	AD,AD;C	AD,240a;I$756,K,AD;D	AD,AD;C	AD,232a;I$752,K,AD;D	AD,AD;C	AD,224a;I$692,K,AD;D	AD,AD;C	AD,216a;I$688,K,K;D	K,K;C	K,208a;AO$16,y,K;l	K,y,K;C$4278255360,AD;n	AD,K,K;AO$8,y,y;l	K>>8,y,y;l	Y,y,Y;l	k,Y,y;l	G,y,G;AO$16,L,L;l	L,Y,Y;l	U,Y,y;A	y,96a;l	F,L,L;l	f,L,L;A	L,92a;AF$3,L,y,K;A	108a,U;l	U,K,K;AF$3,y,G,F;A	112a,k;l	k,F,F;AF$31,L,y,AP;l	X,AP,AP;AF$31,y,G,AN;A	104a,AD;l	AD,AN,AN;AF$19,L,y,AM;l	X,AM,AM;AF$19,y,G,AQ;l	AD,AQ,AQ;l	AL,Y,Y;l	f,Y,f;A	f,88a;AF$3,G,f,Y;l	X,Y,Y;AF$3,f,L,AL;l	AL,AD,AL;AF$31,G,f,Q;l	U,Q,Q;AF$31,f,L,AD;l	AD,k,AD;AF$19,G,f,X;l	U,X,X;AF$19,f,L,U;l	U,k,U;A	K,(N)(Z);A	F,(N)(d);A	AP,(N)(z);A	AN,(N)(Aa);A	AM,(N)(t);A	AQ,(N)(H);A	Y,(N)(J);A	AL,(N)(s);A	Q,(N)(j);C	416a,Y;A	AD,(N)(Y);C	408a,Y;A	X,(N)(Y);C	400a,X;A	U,(N)(X);w	·_consts+1504(SB),(X,U);C	424a,Y;I	Y>>2,X,X;D	X,X;A(N)(X),X;l	X,G,X;u$14,X,$18,Z;n$1020,Z,Z;u$22,X,$10,d;n$1020,d,d;u$6,X,$26,j;n$1020,j,j;n$255,X,X;I	Y>>2,U,U;D	U,U;A(N)(U),U;l	U,f,U;u$14,U,$18,s;n$1020,s,s;w	·_consts+1416(SB),(z,AP);I	Z,z,Z;D	Z,Z;A(N)(Z),Z;I	d,AP,d;D	d,d;A(N)(d),d;l	Z,d,Z;I	s,z,d;D	d,d;A(N)(d),d;u$22,U,$10,s;n$1020,s,s;I	s,AP,s;D	s,s;A(N)(s),s;u$6,U,$26,AL;n$1020,AL,AL;w	·_consts+1432(SB),(AM,AQ);I	j,AM,j;D	j,j;A(N)(j),j;I	X<<2,AQ,X;D	X,X;A(N)(X),X;l	Z,j,Z;l	X,Z,X;I	AL,AM,Z;D	Z,Z;A(N)(Z),Z;n$255,U,U;I	U<<2,AQ,U;D	U,U;A(N)(U),U;l	d,s,d;l	d,Z,Z;l	U,Z,U;l	X,U,Z;w	·_consts+1520(SB),(d,j);I	Y>>2,d,d;D	d,d;A(N)(d),d;l	d,y,d;u$14,d,$18,s;n$1020,s,s;I	z,s,s;D	s,s;A(N)(s),s;u$22,d,$10,AL;n$1020,AL,AL;I	AL,AP,AL;D	AL,AL;A(N)(AL),AL;u$6,d,$26,AN;n$1020,AN,AN;I	AM,AN,AN;D	AN,AN;A(N)(AN),AN;n$255,d,d;I	d<<2,AQ,d;D	d,d;A(N)(d),d;l	s,AL,s;l	s,AN,s;l	d,s,d;l	Z,d,s;I	Y>>2,j,Y;D	Y,Y;A(N)(Y),Y;l	Y,L,Y;u$14,Y,$18,j;n$1020,j,j;I	z,j,j;D	j,j;A(N)(j),j;u$22,Y,$10,z;n$1020,z,z;I	AP,z,z;D	z,z;A(N)(z),z;u$6,Y,$26,AP;n$1020,AP,AP;I	AM,AP,AP;D	AP,AP;A(N)(AP),AP;n$255,Y,Y;I	Y<<2,AQ,Y;D	Y,Y;A(N)(Y),Y;l	j,z,j;l	j,AP,j;l	Y,j,Y;l	U,Y,U;l	d,U,Y;l	Y,Z,Z;AY$8,s,d;C$-16711936,j;n	j,d,d;u$8,s,$24,j;C$16711935,s;n	s,j,j;AG	d,j,d;l	U,X,X;A	100a,U;l	Y,U,j;AO$16,Z,Z;l	d,Z,d;l	Y,d,Y;A	104a,s;l	Y,s,z;A	z,84a;A	204a,AP;l	z,AP,AP;A	200a,AL;l	AL,z,AL;A	196a,AM;l	AM,z,AM;AO$16,X,AQ;l	X,AQ,AQ;C$4278255360,AN;n	AN,AQ,AQ;AO$8,X,X;l	AQ>>8,X,X;A	108a,AQ;l	AQ,X,AN;l	d,AN,d;A	d,80a;A	192a,AN;l	AN,d,AN;l	Z,X,X;l	j,X,Z;A	Z,76a;A	188a,j;l	Z,j,j;A	184a,Aa;l	Aa,d,Aa;A	180a,AD;l	Z,AD,AD;A	176a,t;l	t,d,t;A	172a,Q;l	Z,Q,Q;l	X,k,X;l	Y,X,X;A	168a,Y;l	X,Y,Y;A	164a,s;l	s,X,s;A	160a,U;l	U,X,U;AF$3,Z,z,K;l	K,G,K;AF$3,z,d,J;l	J,f,J;AF$31,Z,z,F;l	F,L,F;AF$31,z,d,H;l	H,y,H;AF$19,Z,z,k;l	k,L,k;AF$19,z,d,AQ;l	AQ,y,AQ;AF$3,d,X,z;l	z,L,z;AF$3,X,Z,L;l	L,y,L;AF$31,d,X,y;l	y,G,y;A	y,204a;AF$31,X,Z,y;l	y,f,y;AF$19,d,X,d;l	d,G,d;AF$19,X,Z,Z;l	Z,f,Z;C	392a,f;A	AP,(N)(f);C	384a,f;A	AL,(N)(f);C	376a,f;A	AM,(N)(f);C	368a,f;A	AN,(N)(f);C	360a,f;A	j,(N)(f);C	352a,f;A	Aa,(N)(f);C	344a,f;A	AD,(N)(f);C	336a,f;A	t,(N)(f);C	328a,f;A	Q,(N)(f);C	320a,f;A	Y,(N)(f);C	312a,f;A	s,(N)(f);C	304a,f;A	U,(N)(f);C	296a,f;A	K,(N)(f);C	288a,f;A	J,(N)(f);C	280a,f;A	F,(N)(f);C	272a,f;A	H,(N)(f);C	264a,f;A	k,(N)(f);C	256a,f;A	AQ,(N)(f);C	248a,f;A	z,(N)(f);C	240a,f;A	L,(N)(f);C	232a,L;A	204a,f;A	f,(N)(L);C	224a,L;A	y,(N)(L);C	216a,L;A	d,(N)(L);C	208a,L;A	Z,(N)(L);AH	a4
A	l0+8(FP),K
A	116a,J;S	a6;a4:
A	l0+8(FP),L
I$884,L,f;D	f,f;A	80a,k;A	84a,U;AF$1,U,k,Y;l	Y,G,Y;A	Y,(N)(f);I$880,L,f;D	f,f;AF$1,k,X,Y;A	88a,Z;l	Y,Z,Y;A	Y,(N)(f);I$876,L,f;D	f,f;A	76a,Y;AF$1,X,Y,d;A	92a,j;l	d,j,d;A	d,(N)(f);I$872,L,f;D	f,f;AF$1,Y,U,d;A	96a,s;l	d,s,d;A	d,(N)(f);I$868,L,f;D	f,f;AF$1,s,G,d;A	108a,z;l	z,d,d;A	d,(N)(f);I$864,L,f;D	f,f;AF$1,G,Z,G;A	112a,d;l	d,G,G;A	G,(N)(f);I$860,L,G;D	G,G;AF$1,Z,j,f;A	100a,Z;l	f,Z,f;A	f,(N)(G);I$856,L,G;D	G,G;AF$1,j,s,f;A	104a,j;l	j,f,f;A	f,(N)(G);A	148a,G;P$193,G;AH	a5;C	L,K;A	116a,J;S	a6;a5:I$916,L,G;D	G,G;AF$13,j,z,f;A	72a,s;l	s,f,f;A	f,(N)(G);I$912,L,G;D	G,G;AF$13,z,d,f;A	68a,z;l	z,f,f;A	f,(N)(G);I$908,L,G;D	G,G;AF$13,d,Z,f;A	152a,d;l	d,f,f;A	f,(N)(G);I$904,L,G;D	G,G;AF$13,Z,j,f;A	156a,Z;l	Z,f,f;A	f,(N)(G);I$900,L,G;D	G,G;A	132a,f;AF$1,Z,f,f;l	f,k,f;A	f,(N)(G);I$896,L,G;D	G,G;A	128a,f;AF$1,s,f,f;l	X,f,X;A	X,(N)(G);I$892,L,G;D	G,G;A	120a,X;AF$1,z,X,X;l	Y,X,X;A	X,(N)(G);I$888,L,G;D	G,G;A	124a,X;AF$1,d,X,X;l	U,X,X;A	X,(N)(G);C	L,K;A	116a,J;a6:I$208,K,H
C	m+0(FP),F
C	J,K;C$12647,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn20175(SB)
C	m+0(FP),G
A	40(G),L;T	L,a7;C	g,F
A F,r0+24(FP)
R(Q)
a7:C	32(G),H
A	l0+8(FP),K
I$640,K,J;D	J,J;A	g,(H)(J);I$52,K,K;D	K,K;c(H)(K),J;AG$4,J,J;q	J,(H)(K);C$1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn20447(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),J;I$12,K,G;D	G,G;A(J)(G),G;I$8,K,L;D	L,L;A(J)(L),L;I$4,K,N;D	N,N;A(J)(N),N;D	K,K;A(J)(K),K;AO$16,G,X;l	X,G,X;C$4278255360,f;n	f,X,X;AO$8,G,G;l	X>>8,G,G;AO$16,L,X;l	X,L,X;n	f,X,X;AO$8,L,L;l	X>>8,L,L;AO$16,N,X;l	X,N,X;n	f,X,X;AO$8,N,N;l	X>>8,N,N;AO$16,K,X;l	X,K,X;n	f,X,X;AO$8,K,K;l	X>>8,K,K;C$-1301273892,X;l	G,X,G;C$1736282519,X;l	L,X,L;C$1453994832,X;l	N,X,N;C$-1548633402,X;l	K,X,K;C	g,F;C$-4,X;S	a1;a0:I$16,F,F;a1:I	F,H,f;I$112,f,k;w	·_consts+1536(SB),(U,Y);I	U,F,U;D	U,U;A(J)(U),U;l	U,G,U;l	U,L,U;l	U,N,U;u$16,U,$8,Z;I	Y,Z,Z;D	Z,Z;c(J)(Z),Z;D	U,d;I	d>>24,Y,d;D	d,d;c(J)(d),d;u$8,U,$8,j;I	Y,j,j;D	j,j;c(J)(j),j;n$255,U,U;I	Y,U,U;D	U,U;c(J)(U),U;Aq$24,d,$8,Y;AG	Z<<16,Y,Y;AG	j<<8,Y,Y;AG	U,Y,U;D	k,k;I$116,f,Y;D	Y,Y;I$120,f,Z;D	Z,Z;I$124,f,f;D	f,f;I$4,X,X;AO$19,U,d;l	K,d,K;AO$9,U,d;l	d,K,K;l	U,K,K;A	K,(J)(k);w	·_consts+1544(SB),(k,U);I	U,F,U;D	U,U;A(J)(U),U;l	U,G,U;l	U,L,U;l	U,K,U;u$16,U,$8,d;I	k,d,d;D	d,d;c(J)(d),d;D	U,j;I	j>>24,k,j;D	j,j;c(J)(j),j;u$8,U,$8,s;I	k,s,s;D	s,s;c(J)(s),s;n$255,U,U;I	k,U,k;D	k,k;c(J)(k),k;Aq$24,j,$8,U;AG	d<<16,U,U;AG	s<<8,U,U;AG	k,U,k;AO$19,k,U;AO$9,k,d;l	U,d,U;l	U,N,N;l	k,N,N;A	N,(J)(Y);C	·_consts+1560(SB),k;I	F,k,k;D	k,k;A(J)(k),k;l	k,G,k;l	k,K,k;l	N,k,k;u$16,k,$8,U;D	k,Y;u$8,k,$8,d;n$255,k,k;C	·_consts+1544(SB),j;I	U,j,U;D	U,U;c(J)(U),U;I	Y>>24,j,Y;D	Y,Y;c(J)(Y),Y;I	d,j,d;D	d,d;c(J)(d),d;I	k,j,k;D	k,k;c(J)(k),k;Aq$24,Y,$8,Y;AG	U<<16,Y,U;AG	d<<8,U,U;AG	k,U,k;AO$19,k,U;AO$9,k,Y;l	U,Y,U;l	U,L,L;l	k,L,L;A	L,(J)(Z);C	·_consts+1568(SB),k;I	F,k,k;D	k,k;A(J)(k),k;l	k,K,k;l	N,k,k;l	L,k,k;u$16,k,$8,U;D	k,Y;u$8,k,$8,Z;n$255,k,k;C	·_consts+1544(SB),d;I	U,d,U;D	U,U;c(J)(U),U;I	Y>>24,d,Y;D	Y,Y;c(J)(Y),Y;I	Z,d,Z;D	Z,Z;c(J)(Z),Z;I	k,d,k;D	k,k;c(J)(k),k;Aq$24,Y,$8,Y;AG	U<<16,Y,U;AG	Z<<8,U,U;AG	k,U,k;AO$19,k,U;AO$9,k,Y;l	U,Y,U;l	U,G,G;l	k,G,G;A	G,(J)(f);P$28,X;AW	a0;I$112,H,K;I$56,H,G;I$8,H,L;D	L,L;A(J)(L),L;I$4,H,N;D	N,N;A(J)(N),N;I$64,H,X;D	X,X;I$100,H,f;D	f,f;I$96,H,k;D	k,k;I$88,H,U;D	U,U;W$1,N,N;n$7,N,N;AY$2,L,L;I$56,L,L;n$56,L,L;AG	N,L,L;D	G,G;C	g,(J)(G);C	g,(J)(X);A	K,(J)(f);C$12783,K;A	K,(J)(k);C	g,(J)(U);q	L,(J)(G);I$104,H,K;D	K,K;A	g,(J)(K);D	H,H;c(J)(H),K;AG$2,K,K;q	K,(J)(H);C$1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn20560(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;I$20,K,L;D	L,L;C$-1,N;A	N,(F)(L);D	K,L;C$6,N;A	N,(F)(L);I$8,K,L;D	L,L;C$-4294967284,N;C	N,(F)(L);I$204,K,L;D	L,L;A	G,(F)(L);I$4,K,G;D	G,G;u$3,J,$29,J;A	J,(F)(G);I$52,K,J;D	J,J;c(F)(J),G;AG$2,G,G;q	G,(F)(J);O	H,a0;C	g,H;S	a1;a0:I$4,H,H;D	H,H;A(F)(H),H;a1:I$200,K,K;D	K,K;A	H,(F)(K)
R(Q)

TEXT ·Fn2057(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;W$8,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;I$12,H,L;D	L,L;A(G)(L),L;O	L,a0;C	g,L;C	g,H;S	a1;a0:I$8,H,L;D	L,L;A(G)(L),L;D	H,H;A(G)(H),H;I	L,L,L;a1:D	J,J;A	L,(G)(J);D	K,K;A	H,(G)(K);C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn20592(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$4,H,K;D	K,K;C	g,(F)(K);D	H,K;C$16842816,J;A	J,(F)(K);I$12,H,K;D	K,K;C	g,(F)(K);I$20,H,K;D	K,K;C	g,(F)(K);I$28,H,K;D	K,K;C	g,(F)(K);I$36,H,K;D	K,K;C	g,(F)(K);I$44,H,K;D	K,K;C	g,(F)(K);I$52,H,K;D	K,K;C	g,(F)(K);I$60,H,H;D	H,H;A	g,(F)(H)
R(Q)

TEXT ·Fn20609(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;O	G,a0;C	32(F),H;C$1,K;S	a2;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
C F,8a;A H,16a;M ·gcasmFwdFn20607(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a4;O	F,a1;C	g,K;S	a3;a1:C	32(K),G
A	l0+8(FP),L
I$8,L,L;D	L,L;A(G)(L),H;C	K,F
A	l1+12(FP),K
A	l3+20(FP),J
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17997(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a4;C	32(G),H;P$0,F;AJ	NE,K
A	l2+16(FP),J
A	l3+20(FP),G
a2:T	J,a3;T	K,a3;D	J,J;A	G,(H)(J);C$1,K;a3:C	K,F
A F,r0+24(FP)
R(Q)
a4:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn2073(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),L;A	L,64a;W$16,L,N;A	N,80(F);W$80,H,X;D	X,X;D	K,f;W$4,H,k;D	k,k;A(G)(X),X;C$1,U;A	U,(G)(f);c(G)(k),f;P$1,f;r	a0;W$32,H,f;D	f,f;C(G)(f),f;C	·_consts+200(SB),k;C	f,(G)(k);W$40,H,f;D	f,f;C(G)(f),f;C	·_consts+208(SB),k;C	f,(G)(k);W$48,H,f;D	f,f;C(G)(f),f;C	·_consts+216(SB),k;C	f,(G)(k);W$56,H,f;D	f,f;C(G)(f),f;C	·_consts+224(SB),k;C	f,(G)(k);W$64,H,f;D	f,f;C(G)(f),f;C	·_consts+232(SB),k;C	f,(G)(k);W$72,H,f;D	f,f;C(G)(f),f;C	·_consts+240(SB),k;C	f,(G)(k);W$24,H,f;D	f,f;C(G)(f),f;C	·_consts+248(SB),k;C	f,(G)(k);W$16,H,f;D	f,f;C(G)(f),f;C	·_consts+256(SB),k;C	f,(G)(k);W$8,H,f;D	f,f;A(G)(f),f;C	·_consts+264(SB),k;A	f,(G)(k);C$1263,H;S	a1;a0:C$1262,H;a1:
C	F,m+0(FP)
A	N,68a;C	N,K;C	H,J;C	X,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn1991(SB)
C	m+0(FP),G
A	40(G),L;T	L,a2;C	g,F
A F,r0+16(FP)
R(Q)
a2:C	32(G),H;A	68a,K;D	K,K;A(H)(K),F;A	64a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn20788(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$400,H;C$9120309,K;C$751,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;O	F,a0;C	g,F;S	a1;a0:A	F,76a;C	32(G),L;C	L,80a;C	F,H;C	g,K;C$200,J;C	G,F;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F;I$396,F,G;D	G,G;C	80a,L;A	g,(L)(G);I$376,F,G;D	G,G;A	g,(L)(G);I$380,F,G;D	G,G;C$6,N;q	N,(L)(G);I$372,F,G;D	G,G;C$28,N;A	N,(L)(G);I$368,F,G;D	G,G;C$144,N;A	N,(L)(G);C	·_consts+1576(SB),G;A(L)(G),G;I$392,F,N;D	N,N;A	G,(L)(N);C	·_consts+1584(SB),G;C(L)(G),G;I$384,F,N;D	N,N;C	G,(L)(N);a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20800(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$400,H;C$9120309,K;C$753,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;O	F,a0;C	g,F;S	a1;a0:A	F,76a;C	32(G),L;C	L,80a;C	F,H;C	g,K;C$200,J;C	G,F;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F;I$396,F,G;D	G,G;C	80a,L;A	g,(L)(G);I$376,F,G;D	G,G;A	g,(L)(G);I$380,F,G;D	G,G;C$6,N;q	N,(L)(G);I$372,F,G;D	G,G;C$32,N;A	N,(L)(G);I$368,F,G;D	G,G;C$136,N;A	N,(L)(G);C	·_consts+1576(SB),G;A(L)(G),G;I$392,F,N;D	N,N;A	G,(L)(N);C	·_consts+1584(SB),G;C(L)(G),G;I$384,F,N;D	N,N;C	G,(L)(N);a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20804(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$400,H;C$9120309,K;C$755,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;O	F,a0;C	g,F;S	a1;a0:A	F,76a;C	32(G),L;C	L,80a;C	F,H;C	g,K;C$200,J;C	G,F;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F;I$396,F,G;D	G,G;C	80a,L;A	g,(L)(G);I$376,F,G;D	G,G;A	g,(L)(G);I$380,F,G;D	G,G;C$6,N;q	N,(L)(G);I$372,F,G;D	G,G;C$48,N;A	N,(L)(G);I$368,F,G;D	G,G;C$104,N;A	N,(L)(G);C	·_consts+1576(SB),G;A(L)(G),G;I$392,F,N;D	N,N;A	G,(L)(N);C	·_consts+1584(SB),G;C(L)(G),G;I$384,F,N;D	N,N;C	G,(L)(N);a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20808(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$400,H;C$9120309,K;C$757,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;O	F,a0;C	g,F;S	a1;a0:A	F,76a;C	32(G),L;C	L,80a;C	F,H;C	g,K;C$200,J;C	G,F;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F;I$396,F,G;D	G,G;C	80a,L;A	g,(L)(G);I$376,F,G;D	G,G;A	g,(L)(G);I$380,F,G;D	G,G;C$6,N;q	N,(L)(G);I$372,F,G;D	G,G;C$64,N;A	N,(L)(G);I$368,F,G;D	G,G;C$72,N;A	N,(L)(G);C	·_consts+1576(SB),G;A(L)(G),G;I$392,F,N;D	N,N;A	G,(L)(N);C	·_consts+1584(SB),G;C(L)(G),G;I$384,F,N;D	N,N;C	G,(L)(N);a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20812(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$400,H;C$9120309,K;C$759,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;O	F,a0;C	g,F;S	a1;a0:A	F,76a;C	32(G),L;C	L,80a;C	F,H;C	g,K;C$200,J;C	G,F;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F;I$396,F,G;D	G,G;C	80a,L;A	g,(L)(G);I$376,F,G;D	G,G;A	g,(L)(G);I$380,F,G;D	G,G;C$1,N;q	N,(L)(G);I$372,F,G;D	G,G;C$28,N;A	N,(L)(G);I$368,F,G;D	G,G;C$144,N;A	N,(L)(G);C	·_consts+1576(SB),G;A(L)(G),G;I$392,F,N;D	N,N;A	G,(L)(N);C	·_consts+1584(SB),G;C(L)(G),G;I$384,F,N;D	N,N;C	G,(L)(N);a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20815(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$400,H;C$9120309,K;C$761,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;O	F,a0;C	g,F;S	a1;a0:A	F,76a;C	32(G),L;C	L,80a;C	F,H;C	g,K;C$200,J;C	G,F;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F;I$396,F,G;D	G,G;C	80a,L;A	g,(L)(G);I$376,F,G;D	G,G;A	g,(L)(G);I$380,F,G;D	G,G;C$1,N;q	N,(L)(G);I$372,F,G;D	G,G;C$32,N;A	N,(L)(G);I$368,F,G;D	G,G;C$136,N;A	N,(L)(G);C	·_consts+1576(SB),G;A(L)(G),G;I$392,F,N;D	N,N;A	G,(L)(N);C	·_consts+1584(SB),G;C(L)(G),G;I$384,F,N;D	N,N;C	G,(L)(N);a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20818(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$400,H;C$9120309,K;C$763,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;O	F,a0;C	g,F;S	a1;a0:A	F,76a;C	32(G),L;C	L,80a;C	F,H;C	g,K;C$200,J;C	G,F;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F;I$396,F,G;D	G,G;C	80a,L;A	g,(L)(G);I$376,F,G;D	G,G;A	g,(L)(G);I$380,F,G;D	G,G;C$1,N;q	N,(L)(G);I$372,F,G;D	G,G;C$48,N;A	N,(L)(G);I$368,F,G;D	G,G;C$104,N;A	N,(L)(G);C	·_consts+1576(SB),G;A(L)(G),G;I$392,F,N;D	N,N;A	G,(L)(N);C	·_consts+1584(SB),G;C(L)(G),G;I$384,F,N;D	N,N;C	G,(L)(N);a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20821(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$400,H;C$9120309,K;C$765,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;O	F,a0;C	g,F;S	a1;a0:A	F,76a;C	32(G),L;C	L,80a;C	F,H;C	g,K;C$200,J;C	G,F;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F;I$396,F,G;D	G,G;C	80a,L;A	g,(L)(G);I$376,F,G;D	G,G;A	g,(L)(G);I$380,F,G;D	G,G;C$1,N;q	N,(L)(G);I$372,F,G;D	G,G;C$64,N;A	N,(L)(G);I$368,F,G;D	G,G;C$72,N;A	N,(L)(G);C	·_consts+1576(SB),G;A(L)(G),G;I$392,F,N;D	N,N;A	G,(L)(N);C	·_consts+1584(SB),G;C(L)(G),G;I$384,F,N;D	N,N;C	G,(L)(N);a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn20884(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
C	32(F),G;I$16,H,L;D	L,L;A(G)(L),L;A	L,68a;I$8,H,N;D	N,N;A(G)(N),K;C	L,H;C$112,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
C	m+0(FP),F
A	68a,H
A	l2+16(FP),K
C$22,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn20708(SB);A 32a,F
C	m+0(FP),F
A	68a,H
A	l3+20(FP),K
A	l4+24(FP),J
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn20708(SB);A 32a,F
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),L
D	L,L;A(G)(L),L;I$144,L,L;D	L,L;A(G)(L),L;I$12,L,L;D	L,L;A(G)(L),L;A	68a,K;I$108,K,N;D	N,N;A	L,(G)(N)
A	l5+28(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn20710(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;T	G,a0;C	g,F
A F,r0+40(FP)
R(Q)
a0:C$1,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn20907(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;I$8,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17981(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K
A	l0+8(FP),J
I$12,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17981(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K
A	l0+8(FP),J
I$16,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17981(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K
A	l0+8(FP),J
I$20,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17981(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn20904(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9126479,K;C$1779,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;O	G,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn21052(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),f;A	80(F),k;A	k,100a;W$16,k,U;A	U,80(F);W$4,k,U;D	U,U;C$1,Y;A	Y,(f)(U);W$8,k,U;D	U,U;A	g,(f)(U);W$4,k,f;W$8,k,k;C	G,N;C	L,X;C	f,G;C	k,L;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;A X,40a;M ·gcasmFwdFn21053(SB);A 48a,F
C	m+0(FP),f
A	40(f),k;T	k,a0;C	g,F
A F,r0+32(FP)
R(Q)
a0:A	100a,H;A	H,80(f)
A F,r0+32(FP)
R(Q)

TEXT ·Fn21055(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),f;A	80(F),k;A	k,100a;W$16,k,U;A	U,80(F);W$4,k,U;D	U,U;A	g,(f)(U);W$8,k,U;D	U,U;A	g,(f)(U);W$4,k,f;W$8,k,k;C	G,N;C	L,X;C	f,G;C	k,L;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;A X,40a;M ·gcasmFwdFn21053(SB);A 48a,F
C	m+0(FP),f
A	40(f),k;T	k,a0;C	g,F
A F,r0+32(FP)
R(Q)
a0:A	100a,H;A	H,80(f)
A F,r0+32(FP)
R(Q)

TEXT ·Fn212(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,H;D	H,H;A(J)(H),H;O	H,a1;C	·_consts+8(SB),H;A(J)(H),H;T	H,a0
A	K,l1+12(FP)
C F,8a;M ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a2;C	32(H),J
A	l1+12(FP),G
I$8,G,L;D	L,L;C$775,N;A	N,(J)(L);D	G,L;A	F,(J)(L);C	·_consts+8(SB),L;A(J)(L),K;C	H,F;C	G,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn213(SB)
C	m+0(FP),J
A	40(J),J;O	J,a2
R(Q)
a0:I$8,K,F;D	F,F;C$2,H;A	H,(J)(F)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn2140(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,G;D	G,G;A(J)(G),G;T	G,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1
R(Q)
a0:
A	K,l1+12(FP)
I$16,H,K;D	K,K;A(J)(K),K;W$8,K,K;D	K,K;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn1974(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;T	F,a3;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2014(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:
R(Q)
a2:C	32(K),H
A	l1+12(FP),K
I$8,K,J;D	J,J;C$776,G;A	G,(H)(J);D	K,K;A	F,(H)(K)
R(Q)
a3:C	32(K),F
A	l1+12(FP),H
I$8,H,H;D	H,H;C$1,K;A	K,(F)(H)
R(Q)

TEXT ·Fn21472(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;O	K,a0;C	g,F;S	a4;a0:O	H,a1;C	g,F;S	a4;a1:C	32(F),G;I$84,K,L;D	L,L;A(G)(L),N;I$1,N,X;A	X,(G)(L);P$0,N;Af	a2;C	g,F;S	a4;a2:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
I$4,H,K;D	K,K;C	K,64a;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn18147(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),J
A	l0+8(FP),H
I$16,H,G;D	G,G;A	g,(J)(G);C	64a,G
A	l1+12(FP),L
A	L,(J)(G)
A	l2+16(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn21473(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a4;a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:
A F,r0+24(FP)
R(Q)

TEXT ·Fn21489(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$4,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17726(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C	32(F),K
A	l0+8(FP),J
I$8,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17726(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C	32(F),K
A	l0+8(FP),J
I$20,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17981(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C	32(F),L
A	l0+8(FP),N
I$24,N,X;D	X,X;A(L)(X),H;I$28,N,N;D	N,N;A(L)(N),K;C$9129421,J;C$192,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;O	L,a0
A	l0+8(FP),H
C$9129421,K;C$194,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;T	G,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn21509(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$4,H,J;D	J,J;A(G)(J),J;D	J,L;A(G)(L),L;I$56,L,L;D	L,L;A(G)(L),L;T	L,a1;I$4,J,J;D	J,J;w	56(F),(N,X);A(G)(J),H;AC	X,L;AH	a4;I	L<<4,N,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a3
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;T	G,a2;C	g,F
A F,r0+16(FP)
R(Q)
a1:C	F,J;C$1,F;a2:A	80(J),H;I$32,H,H;A	H,80(J)
A F,r0+16(FP)
R(Q)
a3:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn2167(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,G;D	G,G;A(J)(G),G;T	G,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1
R(Q)
a0:
A	K,l1+12(FP)
I$16,H,K;D	K,K;A(J)(K),K;W$8,K,K;D	K,K;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn1974(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;T	F,a3;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn1997(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:
R(Q)
a2:C	32(K),H
A	l1+12(FP),K
I$8,K,J;D	J,J;C$776,G;A	G,(H)(J);D	K,K;A	F,(H)(K)
R(Q)
a3:C	32(K),F
A	l1+12(FP),H
I$8,H,H;D	H,H;C$1,K;A	K,(F)(H)
R(Q)

TEXT ·Fn21718(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),J;I$24,K,G;D	G,G;A(J)(G),G;O	G,a2
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C$9126335,H;C$83,K;C$8499445,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C$57,H;C$128,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;T	L,a1;a0:C	g,F
A F,r0+24(FP)
R(Q)
a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:I$8,H,G;D	G,G;C$4096,L;A	L,(J)(G);I$4,H,H;D	H,H;A	K,(J)(H);C$1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn21720(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),J;I$24,K,G;D	G,G;A(J)(G),G;P$1,G;AU	a2
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a0;C$9126335,H;C$95,K;C$8499494,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0;C$57,H;C$128,K;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;T	L,a1;a0:C	g,F
A F,r0+24(FP)
R(Q)
a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:I$8,H,G;D	G,G;C$8192,L;A	L,(J)(G);I$4,H,H;D	H,H;A	K,(J)(H);C$1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn22009(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;O	H,a0;C	g,G;S	a1;a0:C	32(F),G;I$4,H,L;D	L,L;A(G)(L),G;a1:
C	F,m+0(FP)
A	G,64a;C$112,H;C$9122042,K;C$282,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a3;A	F,68a;C	32(G),J;I$4,F,L;D	L,L;A	64a,N;A	N,(J)(L);C	F,H
A	l2+16(FP),K
C	G,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn22010(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;O	F,a4;C	J,F;A	68a,H;C$9122042,K;C$285,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;T	G,a3;a2:C	g,F
A F,r0+24(FP)
R(Q)
a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:A	68a,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn22061(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$16,H;C$9120084,K;C$65,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;T	F,a0;A	F,68a;C	G,F;C F,8a;M ·gcasmFwdFn22057(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a1;C	32(H),G;A	68a,L;I$4,L,N;D	N,N;A	F,(G)(N);O	F,a3;C	L,F;C	H,G;a0:C	F,H;C$9120084,K;C$67,J;C	G,F;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;T	G,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:D	L,H
A	l0+8(FP),K
A	K,(G)(H);C	L,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22083(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;I$4,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn18694(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),K
I$8,K,H;C F,8a;A H,16a;M ·gcasmFwdFn20067(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),L
A	l0+8(FP),N
I$16,N,X;D	X,X;A(L)(X),H;I$20,N,N;D	N,N;A(L)(N),K;C$9119998,J;C$103,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;O	L,a1
A	l0+8(FP),H
C$9119998,K;C$104,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;O	G,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn22095(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;I$4,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·Fn17985(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),K
I$8,K,H;C F,8a;A H,16a;M ·gcasmFwdFn20067(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J
A	l0+8(FP),G
I$20,G,L;D	L,L;A(J)(L),K;I$32,G,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J
A	l0+8(FP),G
I$24,G,L;D	L,L;A(J)(L),K;I$704,G,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1
A	l0+8(FP),H
C$9119955,K;C$155,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;O	G,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn22148(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$140,H,G;D	G,G;A(J)(G),J;A	J,52a;I$28,J,H;C$32,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;A	52a,J;I$60,J,H;C$16,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;A	52a,J;I$76,J,H;C$16,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),J;O	J,a0;A	52a,J;I$96,J,H;C$48,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(J),H;A	52a,K;I$92,K,K;D	K,K;A	g,(H)(K)
A	l0+8(FP),K
I$136,K,K;D	K,K;A	g,(H)(K);C$1,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22156(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
C	32(F),X;D	H,f;A(X)(f),f;T	f,a0;D	f,f;A(X)(f),X;P$1,X;r	a1;a0:
C	F,m+0(FP)
C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn22131(SB);A 40a,F
C	m+0(FP),X
A	40(X),X;T	X,a2;C	g,F
A F,r0+32(FP)
R(Q)
a1:C	g,F;a2:
A F,r0+32(FP)
R(Q)

TEXT ·Fn22166(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),K;I$140,H,J;D	J,J;A(K)(J),J;T	J,a0
A	H,l0+8(FP)
A	J,68a;I$8,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·Fn17985(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn20067(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;A	68a,H;C$352,K;C$9129296,J;C$478,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn18836(SB)
C	m+0(FP),F
A	40(F),L;O	L,a1
A	l0+8(FP),H
a0:C F,8a;A H,16a;M ·gcasmFwdFn22139(SB)
C	m+0(FP),K
A	40(K),K;T	K,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn22187(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),K;I$140,H,J;D	J,J;A(K)(J),J;T	J,a0
A	H,l0+8(FP)
A	J,68a;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn18459(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;A	68a,K;I$4,K,H;C F,8a;A H,16a;M ·gcasmFwdFn20067(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;A	68a,H;C$144,K;C$9133386,J;C$370,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn18836(SB)
C	m+0(FP),F
A	40(F),L;O	L,a1
A	l0+8(FP),H
a0:C F,8a;A H,16a;M ·gcasmFwdFn22139(SB)
C	m+0(FP),K
A	40(K),K;T	K,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn22190(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),k;I$140,H,U;D	U,U;A(k)(U),H;A	H,100a;C	L,N;C	g,X;C	g,f;C	G,L;C	J,G;C	K,J;C	g,K;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;M ·gcasmFwdFn22183(SB);A 48a,F
C	m+0(FP),k
A	40(k),U;O	U,a0;T	F,a2
A	l2+16(FP),G
A	l4+24(FP),N
AG	N,G,U;T	U,a1;C	k,F;A	100a,H;C$1,K
A	l1+12(FP),J
A	l3+20(FP),L
C	g,X;C	g,f;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;M ·gcasmFwdFn22183(SB);A 48a,F
C	m+0(FP),k
A	40(k),k;T	k,a3;a0:C	g,F
A F,r0+32(FP)
R(Q)
a1:C$1,F
A F,r0+32(FP)
R(Q)
a2:C	g,F;a3:
A F,r0+32(FP)
R(Q)

TEXT ·Fn22206(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
C	32(F),K;I$4,H,H;D	H,H;A(K)(H),K;P$1,K;r	a0;C$1,F;S	a1;a0:
C	F,m+0(FP)
C	H,64a;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;O	H,a2;C$9132964,H;C$140,K;C$9072103,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),G;O	G,a2;C	32(F),L;C	64a,N;A(L)(N),L;P$2,L;C$192,L;C$193,N;AB	EQ,L,N,K;C$57,H;C	g,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;O	L,a2;C	g,F;a1:
A F,r0+32(FP)
R(Q)
a2:C	g,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn22212(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;I$20,H,L;D	L,L;A(G)(L),H;C$9129765,K;C$78,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C	32(F),G
A	l0+8(FP),L
I$24,L,L;D	L,L;A(G)(L),H;C$9129765,K;C$79,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),G;O	G,a1;C	32(F),K
A	l0+8(FP),J
I$40,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn19031(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C$9129765,K;C$81,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),G
A	40(G),G;O	G,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn22213(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
q(F),AI;C	N,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn22214(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;O	F,a0;C	g,H;S	a2;a0:C	32(J),H
A	l0+8(FP),K
I$12,K,J;D	J,J;A(H)(J),J
A	l1+12(FP),G
P	J,G;AU	a1;I$44,K,J;D	J,J;C$221953166,G;A	G,(H)(J);I$32,K,J;D	J,J;A	g,(H)(J);I$8,K,K;D	K,K;C$1,J;A	J,(H)(K);a1:AJ	LS,H;a2:C	H,F
A F,r0+32(FP)
R(Q)
a3:C	g,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn22410(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;C$596,H;C$9130069,K;C$99,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a4;T	F,a2;C	32(G),H
A	l0+8(FP),K
O	K,a0;C	g,K;S	a1;a0:I$4,K,K;D	K,K;A(H)(K),K;a1:I$312,F,J;D	J,J;C$1457,G;A	G,(H)(J);I$304,F,J;D	J,J;C$1,G;A	G,(H)(J);I$4,F,J;D	J,J;A	K,(H)(J);S	a3;a2:C	g,F;a3:
A F,r0+16(FP)
R(Q)
a4:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22427(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;C$596,H;C$9130069,K;C$99,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a4;T	F,a2;C	32(G),H
A	l0+8(FP),K
O	K,a0;C	g,K;S	a1;a0:I$4,K,K;D	K,K;A(H)(K),K;a1:I$312,F,J;D	J,J;C$1458,G;A	G,(H)(J);I$304,F,J;D	J,J;C$1,G;A	G,(H)(J);I$4,F,J;D	J,J;A	K,(H)(J);S	a3;a2:C	g,F;a3:
A F,r0+16(FP)
R(Q)
a4:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22428(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;C$596,H;C$9130069,K;C$99,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a4;T	F,a2;C	32(G),H
A	l0+8(FP),K
O	K,a0;C	g,K;S	a1;a0:I$4,K,K;D	K,K;A(H)(K),K;a1:I$312,F,J;D	J,J;C$1459,G;A	G,(H)(J);I$304,F,J;D	J,J;C$1,G;A	G,(H)(J);I$4,F,J;D	J,J;A	K,(H)(J);S	a3;a2:C	g,F;a3:
A F,r0+16(FP)
R(Q)
a4:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn2264(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;T	J,a0;C	32(F),G;S	a2;a0:C	g,F
A F,r0+24(FP)
R(Q)
a1:W$1,J,J;I$1,H,H;I$2,K,K;a2:D	H,L;q(G)(L),L;D	K,N;v(G)(N),N;P	L,N;r	a3;P$1,J;r	a1;S	a0;a3:n$255,L,H;W	N,H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn22697(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$392,H;C$9135405,K;C$284,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a0;C	32(G),H;I$112,F,K;D	K,K;C$24534988,J;A	J,(H)(K);I$56,F,K;D	K,K;C$1,J;A	J,(H)(K);I$64,F,K;D	K,K;A	g,(H)(K);I$60,F,K;D	K,K;C$16,J;A	J,(H)(K);I$68,F,K;D	K,K;C$8,J;A	J,(H)(K);I$80,F,K;D	K,K;c(H)(K),J;C$33,G;AG	G,J,J;q	J,(H)(K);I$384,F,K;D	K,K;C$128,J;A	J,(H)(K);S	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22706(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$392,H;C$9135405,K;C$286,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a0;C	32(G),H;I$112,F,K;D	K,K;C$24534976,J;A	J,(H)(K);I$56,F,K;D	K,K;C$2,J;A	J,(H)(K);I$64,F,K;D	K,K;C$8,J;A	J,(H)(K);I$60,F,K;D	K,K;C$16,G;A	G,(H)(K);I$68,F,K;D	K,K;A	J,(H)(K);I$80,F,K;D	K,K;c(H)(K),J;C$33,G;AG	G,J,J;q	J,(H)(K);I$384,F,K;D	K,K;C$128,J;A	J,(H)(K);S	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22707(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$392,H;C$9135405,K;C$288,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a0;C	32(G),H;I$112,F,K;D	K,K;C$24534976,J;A	J,(H)(K);I$56,F,K;D	K,K;C$2,J;A	J,(H)(K);I$64,F,K;D	K,K;C$8,J;A	J,(H)(K);I$60,F,K;D	K,K;C$5,G;A	G,(H)(K);I$68,F,K;D	K,K;A	J,(H)(K);I$80,F,K;D	K,K;c(H)(K),J;C$33,G;AG	G,J,J;q	J,(H)(K);I$384,F,K;D	K,K;C$40,J;A	J,(H)(K);S	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22709(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$392,H;C$9135405,K;C$290,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a0;C	32(G),H;I$112,F,K;D	K,K;C$24534976,J;A	J,(H)(K);I$56,F,K;D	K,K;C$2,J;A	J,(H)(K);I$64,F,K;D	K,K;C$8,J;A	J,(H)(K);I$60,F,K;D	K,K;A	J,(H)(K);I$68,F,K;D	K,K;A	J,(H)(K);I$80,F,K;D	K,K;c(H)(K),J;C$33,G;AG	G,J,J;q	J,(H)(K);I$384,F,K;D	K,K;C$64,J;A	J,(H)(K);S	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22711(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$392,H;C$9135405,K;C$293,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a0;C	32(G),H;I$112,F,K;D	K,K;C$24535000,J;A	J,(H)(K);I$56,F,K;D	K,K;C$4,J;A	J,(H)(K);I$64,F,K;D	K,K;C$8,J;A	J,(H)(K);I$60,F,K;D	K,K;C$16,J;A	J,(H)(K);I$68,F,K;D	K,K;C$1,J;A	J,(H)(K);I$80,F,K;D	K,K;c(H)(K),J;C$33,G;AG	G,J,J;q	J,(H)(K);I$384,F,K;D	K,K;C$128,J;A	J,(H)(K);S	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22712(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$392,H;C$9135405,K;C$295,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a0;C	32(G),H;I$112,F,K;D	K,K;C$24535012,J;A	J,(H)(K);I$56,F,K;D	K,K;C$3,J;A	J,(H)(K);I$64,F,K;D	K,K;C$8,J;A	J,(H)(K);I$60,F,K;D	K,K;C$16,J;A	J,(H)(K);I$68,F,K;D	K,K;C$1,J;A	J,(H)(K);I$80,F,K;D	K,K;c(H)(K),J;C$33,G;AG	G,J,J;q	J,(H)(K);I$384,F,K;D	K,K;C$128,J;A	J,(H)(K);S	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22778(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$32,H;C$9120403,K;C$56,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;T	F,a0;C	32(G),H
A	l0+8(FP),K
I$24,K,J;D	J,J;C(H)(J),J;I$24,F,G;D	G,G;C	J,(H)(G);I$16,K,J;D	J,J;C(H)(J),J;I$16,F,G;D	G,G;C	J,(H)(G);I$8,K,J;D	J,J;C(H)(J),J;I$8,F,G;D	G,G;C	J,(H)(G);D	K,K;C(H)(K),K;D	F,J;C	K,(H)(J);S	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22832(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;I$52,H,N;D	N,N;c(L)(N),L;I$208,H,H;AZ$0,L,a0;C	J,L;C	G,J;C	L,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn20176(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;O	L,a1;T	F,a3;C	g,F
A F,r0+24(FP)
R(Q)
a0:C	J,L;C	G,J;C	L,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn20177(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:O	F,a4;a3:C$1,F
A F,r0+24(FP)
R(Q)
a4:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn22864(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;A	80(F),J;W$16,J,G;A	G,80(F);W$8,J,G;D	G,G;C	g,(K)(G);I$8,H,L;D	L,L;I$12,H,N;D	N,N;I$18,H,H;D	H,H;c(K)(H),H;C	H,X;A(K)(L),L;A(K)(N),N;P$1,X;r	a0;C	L,H;C	g,k;C$1,X;S	a3;a0:C$3,f;W	X,f,X;n$-2,N,N;P	X,N;Af	a1;C	g,k;S	a2;a1:I	L,X,f;D	f,f;c(K)(f),f;P$0,f;AJ	NE,k;O	f,a2;I$2,X,X;P	X,N;Af	a1;a2:n$1,H,H;l$1,X,N;I	L,H,H;C$2,X;C	H,f;C	L,H;C	f,L;a3:I	N,H,H;P	H,L;AW	a4;C$1,N;S	a8;a4:D	L,N;c(K)(N),N;C	·_consts+1592(SB),f;I	N,f,f;D	f,f;c(K)(f),f;AZ$0,f,a5;I	L,X,L;P	H,L;AW	a4;S	a7;a5:P$43,N;r	a6;I	L,X,L;S	a7;a6:P$45,N;r	a7;I	L,X,L;C	g,N;S	a8;a7:C$1,N;a8:P	H,L;AW	a9;C	L,f;S	ab;a9:C	L,f;aa:D	L,U;c(K)(U),U;P$48,U;r	ab;I	X,L,L;P	H,L;AW	aa;ab:P	H,L;AW	ac;C	g,Y;C	g,U;C$1,k;S	af;ac:C	g,U;C	g,Y;ad:I	L,U,Z;D	Z,Z;q(K)(Z),Z;W$48,Z,Z;P$9,Z;AU	ae;I	Y,Y,Y;I	Y<<2,Y,Y;I	X,U,U;I	U,L,d;D	Z,Z;I	Z,Y,Y;P	H,d;AW	ad;C$1,k;ae:Ac$63,Y,ag;af:C	g,Z;W	Y,Z,Z;P$0,N;AB	NE,Y,Z,Y;S	ah;ag:P$0,N;C$9223372036854775807,Z;C$-9223372036854775808,d;AB	NE,Z,d,Y;ah:W$8,J,Z;D	Z,Z;C	Y,(K)(Z);O	U,ai;P	f,L;AE	aj;ai:O	k,aj;I	U,L,f;S	ar;aj:C$19,H;Al	X,H,H;P	H,U;AW	al;AU	ak;C	L,H;C	g,f;S	an;ak:P$0,N;C$9223372036854775807,H;C$-9223372036854775808,L;AB	NE,H,L,H;C	H,(K)(Z);al:C(K)(G),H;A	J,80(F);C	H,F
C F,r0+16(FP)
R(Q)
am:I	L,X,L;I$1,f,f;an:D	L,k;c(K)(k),k;C	k,U;C	·_consts+1600(SB),Y;I	f,Y,Y;D	Y,Y;c(K)(Y),Y;C	Y,d;P	U,d;r	ao;P$17,f;AW	am;P	U,d;ao:AE	ap;q	k,H;q	Y,L;W	L,H,H;I	H,H,H;I	H<<2,H,H;S	aq;ap:I	X,X,L;I	L<<3,L,L;I	H,L,L;D	L,L;q(K)(L),L;W$56,L,H;aq:Ac$31,H,al;P$0,N;C$9223372036854775807,H;C$-9223372036854775808,L;AB	NE,H,L,H;C	H,(K)(Z);S	al;ar:D	f,k;c(K)(k),k;C	·_consts+1592(SB),Y;I	k,Y,k;D	k,k;c(K)(k),k;AZ$0,k,aj;I	X,f,f;P	H,f;AW	ar;S	aj

TEXT ·Fn22893(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;C	J,64a;A	80(F),J;A	J,56a;W$16,J,J;A	J,60a;A	J,80(F);C	K,F;C$1000000,H;T H,gcasmdivs72;AR$1,H;AE gcasmdivs72;BA H,F,F;B gcasmdivd72;gcasmdivs72:V(F,H),8a;M Hp233(SB);A 16a,F;gcasmdivd72:A	60a,H;D	H,K;A	56a,J;W$8,J,J;D	J,J
A	l1+12(FP),G
C$1000000,L;Az	F,G,L,G;C$1000,L;Al	G,L,G;A	F,L;C	64a,N;C	L,(N)(K);A	G,(N)(J)
C	m+0(FP),F
C F,8a;A H,16a;M ·gcasmFwdFn37735(SB);A 24a,F;T	F,a0
C	m+0(FP),H
C	32(H),K;C	·_consts+1176(SB),J;A	F,(K)(J);S	a1;a0:
C	m+0(FP),H
a1:A	56a,K;A	K,80(H)
A	l1+12(FP),F
A F,r0+16(FP)
R(Q)

TEXT ·Fn22984(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$16,H,J;D	J,J;v(K)(J),J;Ac$3,J,a3;C$36,G;Ad	J,G;r	a2;C$18,K;Ad	J,K;AE	a1
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn22865(SB);AA 24a,F0
C	m+0(FP),K
A	40(K),K;T	K,a0;AA	g,F0
AA F0,r0+16(FP)
R(Q)
a0:
AA F0,r0+16(FP)
R(Q)
a1:AA	g,F0
AA F0,r0+16(FP)
R(Q)
a2:D	H,F;C(K)(F),F;Au	F,F0
AA F0,r0+16(FP)
R(Q)
a3:D	H,F;AA(K)(F),F0
AA F0,r0+16(FP)
R(Q)

TEXT ·Fn2310(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	K,a0;W$7,H,K;n$255,K,J;P$53,J;AU	a0;D	K,K;C$15199858582094655,G;An	K,G,K;AZ$0,K,a0;C	32(F),K;C	·_consts+272(SB),G;I	G,J,J;D	J,J;c(K)(J),H;a0:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn23164(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),J
A l3+28(FP),G
C	32(F),L;I$4,H,H;D	H,H;A(L)(H),H;D	H,N;C(L)(N),N;A	J,J;I	J,K,J;AC	J,N;AT	a0;C	g,H;S	a2;a0:I$36,H,J;D	J,J;c(L)(J),J;AZ$1,J,a1;C	g,H;S	a2;a1:I$32,H,J;D	J,J;A(L)(J),N;I$1,N,N;A	N,(L)(J);I$24,H,H;D	H,H;A(L)(H),H;I	H,K,H;a2:D	G,K;A	H,(L)(K);C	g,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn23458(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;T	G,a0;C	32(F),L;D	G,N;c(L)(N),L;P$122,L;AE	a1;a0:C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn23421(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;O	L,a2
A F,r0+24(FP)
R(Q)
a1:
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
C$15642,K;C	G,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn23516(SB);A 32a,F
C	m+0(FP),F
A	40(F),G;O	G,a2
A	l1+12(FP),G
P$45,G;C$51,G;C$52,L;AB	EQ,G,L,K
A	l0+8(FP),H
A	l2+16(FP),J
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn23457(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a3;a2:C	g,F
A F,r0+24(FP)
R(Q)
a3:
A F,r0+24(FP)
R(Q)

TEXT ·Fn23483(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$120,H,G;D	G,G;A(J)(G),G;O	G,a0;C	H,G;a0:I$92,G,L;D	L,L;A(J)(L),N;A	K,X;n$31,X,X;C$1,f;AY	X,f,X;Ad	X,N;r	a1;A	X,X;AG	X,N,N;A	N,(J)(L);P$1,K;r	a1
C	F,m+0(FP)
C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn22931(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;O	K,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn23542(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$12,H,L;D	L,L;A(G)(L),L;I$64,L,N;D	N,N;A(G)(N),N;I$68,L,X;D	X,X;A(G)(X),X;Ay	K,J;AR	X,N;BPL	a1
C	F,m+0(FP)
C	H,K;C	L,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn23618(SB)
C	m+0(FP),G
A	40(G),G;T	G,a0
R(Q)
a0:
R(Q)
a1:I$72,L,F;D	F,F;A(G)(F),F;I$108,H,H;D	H,H;A(G)(H),H;I	J<<2,F,F;D	F,F;A	H,(G)(F)
R(Q)

TEXT ·Fn23587(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,G;c(J)(G),G;P$168,G;r	a2;I$32,K,K;D	K,K;AV(J)(K),K;AZ$31,K,a0;C$2,F;S	a1;a0:I$24,H,G;D	G,G;A(J)(G),G;I	K<<2,G,K;D	K,K;A(J)(K),K;Ac$31,K,a2;C$1,F;a1:I$20,H,H;D	H,H;v(J)(H),K;AG	K,F,K;AV	K,(J)(H);a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn23588(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;D	H,L;A(G)(L),L;I$87,L,N;D	N,N;c(G)(N),N;T	N,a1
C	F,m+0(FP)
C	L,H;C	K,G;C	J,K;C	G,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn23059(SB)
C	m+0(FP),G
A	40(G),G;T	G,a0
R(Q)
a0:
R(Q)
a1:I$104,H,F;D	F,F;A(G)(F),F;I$108,H,H;D	H,H;A(G)(H),H;AY$2,H,H;I	H<<2,H,H;I	F,H,F;W$4,F,H;D	H,H;A	K,(G)(H);W$19,F,F;D	F,F;q	J,(G)(F)
R(Q)

TEXT ·Fn23632(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;A	80(F),L;A	L,68a;W$16,L,J;A	J,80(F);W$12,L,L;D	L,L;A	K,(G)(L);D	J,L;A	K,(G)(L);C$9580904,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn23496(SB)
C	m+0(FP),F
A	40(F),G;O	G,a0
A	l2+16(FP),H
O	H,a2
A	l0+8(FP),H
C$9581051,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn23496(SB)
C	m+0(FP),G
A	40(G),L;T	L,a1;a0:
R(Q)
a1:C	G,F;a2:A	68a,H;A	H,80(F)
R(Q)

TEXT ·Fn23663(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;D	H,H;A(F)(H),H;I$276,H,H;D	H,H;A(F)(H),J;T	J,a0;I$44,K,J;D	J,J;A(F)(J),J;T	J,a2;a0:
R(Q)
a1:C	J,K;a2:I$48,K,J;D	J,J;A(F)(J),J;O	J,a1;I$56,K,K;D	K,K;A(F)(K),K;T	K,a0;I$8,K,K;D	K,K;A(F)(K),K;A	K,(F)(H);S	a0

TEXT ·Fn23695(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),H;I$7,K,J;D	J,J;c(H)(J),J;AZ$0,J,a1;I$44,K,K;D	K,K;A(H)(K),K;I$32,K,J;D	J,J;A(H)(J),G;T	G,a1;I$36,K,K;D	K,K;D	G,L;A(H)(K),K;A	K,(H)(L);T	K,a0;I$32,K,K;D	K,K;A	G,(H)(K);a0:A	g,(H)(J);a1:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn23799(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;I$16,G,L;D	L,L;AV(J)(L),L;AZ$31,L,a0;I$8,G,G;D	G,G;A(J)(G),G;S	a1;a0:
A	H,l0+8(FP)
C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;C	32(J),L
A	l0+8(FP),H
C	F,G;C	L,J
C	m+0(FP),F
a1:T	G,a2;I$16,G,L;D	L,L;v(J)(L),J;T	J,a2;C	G,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn23002(SB)
C	m+0(FP),J
A	40(J),J;O	J,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn23801(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;D	J,J;A(G)(J),J;I$17,J,L;D	L,L;c(G)(L),L;AZ$3,L,a0;I$19,J,J;D	J,J;c(G)(J),J;S	a1;a0:C	g,J;a1:D	H,L;A(G)(L),H;I$17,H,L;D	L,L;c(G)(L),L;C$144,N;Ad	N,L;AE	a3
C	F,m+0(FP)
C	J,K;C F,8a;A H,16a;C K,24a;M ·gcasmFwdFn22916(SB)
C	m+0(FP),J
A	40(J),J;T	J,a2
R(Q)
a2:
R(Q)
a3:I$16,H,F;D	F,F;C$4,K;AV	K,(G)(F);D	H,F;C	J,(G)(F)
R(Q)

TEXT ·Fn23891(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;I$16,G,L;D	L,L;AV(J)(L),L;AZ$31,L,a0;I$8,G,G;D	G,G;A(J)(G),G;S	a1;a0:
A	H,l0+8(FP)
C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;C	32(J),L
A	l0+8(FP),H
C	F,G;C	L,J
C	m+0(FP),F
a1:T	G,a2;D	G,G;A(J)(G),K;T	K,a2;C F,8a;V(H,K),16a;M ·gcasmFwdFn23002(SB)
C	m+0(FP),J
A	40(J),J;O	J,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn24292(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$4,H,J;D	J,J;A(G)(J),H;O	H,a1;C	g,H;S	a2;a1:D	H,J;A(G)(J),J;I$28,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn24295(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),L;W$32,G,G;A	G,80(F);I$4,H,G;D	G,G;A(L)(G),H;O	H,a1;C	g,H;S	a2;a1:D	H,G;A(L)(G),G;I$44,G,G;D	G,G;A(L)(G),G;w	56(F),(L,N);AC	N,G;AH	a5;I	G<<4,L,G;w(G),(G,t);C	Ty2(SB),L;AC	L,G;r	a4
C	F,m+0(FP)
C(t),G;M(G)
C	m+0(FP),G
A	40(G),L;O	L,a3;C	F,H;C	G,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+24(FP)
R(Q)
a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn24296(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$4,H,J;D	J,J;A(G)(J),H;O	H,a1;C	g,H;S	a2;a1:D	H,J;A(G)(J),J;I$48,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn24297(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;A	96(F),X;W	X,N,X;P$65536,X;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),X;W$32,N,N;A	N,80(F);I$4,H,N;D	N,N;A(X)(N),H;O	H,a1;C$48,H;S	a2;a1:D	H,N;A(X)(N),N;I$52,N,N;D	N,N;A(X)(N),N;w	56(F),(X,f);AC	f,N;AH	a5;I	N<<4,X,N;w(N),(N,t);C	Ty7(SB),X;AC	X,N;r	a4
C	F,m+0(FP)
C(t),N;M(N)
C	m+0(FP),N
A	40(N),X;O	X,a3;C	F,H;C	N,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+32(FP)
R(Q)
a3:C	g,F
A F,r0+32(FP)
R(Q)
a4:C	N,F;C	X,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn24315(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),N;I$192,K,X;D	X,X;A(N)(X),X;T	X,a0
C	F,m+0(FP)
A	H,l0+8(FP)
S	a1;a0:
R(Q)
a1:D	X,f;A(N)(f),f;I$40,f,f;D	f,f;A(N)(f),f;C$16107,k;P	k,f;AE	a2;w	56(F),(N,k);AC	k,f;AH	a5;I	f<<4,N,N;w(N),(N,t);C	Ty7(SB),f;AC	f,N;r	a4;A	X,52a;C(t),N;C	H,K;C$259,J;C	g,G;C	g,L;C	X,H;M(N)
C	m+0(FP),F
A	40(F),N;O	N,a3;C	32(F),N
A	l0+8(FP),H
A	52a,X;a2:I$4,X,X;D	X,X;A(N)(X),X;O	X,a1;S	a0;a3:
R(Q)
a4:C	N,F;C	f,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AK$0

TEXT ·Fn24323(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),K;I$192,H,H;D	H,H;A(K)(H),H;O	H,a2;C	g,F;S	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:D	H,J;A(K)(J),J;I$4,J,J;D	J,J;A(K)(J),J;Ad$7,J;r	a3;I$4,H,H;D	H,H;A(K)(H),H;O	H,a2;a3:n$4,J,H;u$2,H,$30,F;S	a1

TEXT ·Fn24344(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$4,H,K;D	K,K;v(F)(K),K;T	K,a0;D	H,H;A(F)(H),H;T	H,a0;D	H,J;A(F)(J),J;C$1059136595,G;AR	G,J;r	a0;I$24,H,H;D	H,H;v(F)(H),J;P	K,J;AW	a0;W$1,K,K;AV	K,(F)(H);a0:
R(Q)

TEXT ·Fn2436(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;W$8,H,J;D	J,J;A(K)(J),G;T	G,a1
A	H,l0+8(FP)
C	J,48a;I$16,G,L;D	L,L;A(K)(L),K;T	K,a0;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K;C	48a,J;A(K)(J),G;a0:C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K;C	48a,J;A	g,(K)(J)
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),K
A	40(K),K;T	K,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn244(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,G;D	G,G;A(J)(G),G;O	G,a1;I$16,H,G;D	G,G;A(J)(G),G;W$8,G,L;D	L,L;A(J)(L),L;O	L,a0;I$16,G,K;D	K,K;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn195(SB)
C	m+0(FP),K
A	40(K),K;O	K,a2
R(Q)
a0:I$48,L,F;D	F,F;C(J)(F),F;I$8,K,H;D	H,H;C$4,G;A	G,(J)(H);D	K,H;C	F,(J)(H)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn24447(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;I$40,H,N;D	N,N;A(L)(N),N;T	N,a2;I$4,N,X;D	X,X;A(L)(X),X;D	X,X;A	K,f;n$31,f,f;An	f,X,X;AZ$0,X,a0;I$40,N,X;D	X,X;A(L)(X),X;T	X,a0;I$48,N,N;D	N,N;w	56(F),(f,k);A(L)(N),G;AC	k,X;AH	a4;I	X<<4,f,L;w(L),(L,t);C	Ty13(SB),N;AC	N,L;r	a3
C	F,m+0(FP)
C(t),L;C$2,J;M(L)
C	m+0(FP),L
A	40(L),L;O	L,a1;a0:
R(Q)
a1:
R(Q)
a2:
R(Q)
a3:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AK$0

TEXT ·Fn24452(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	96(F),J;W	J,K,J;P$65536,J;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),J;W$32,K,K;A	K,80(F);I$8,H,K;D	K,K;A(J)(K),H;T	H,a1
C	F,m+0(FP)
A	H,52a;C F,8a;A H,16a;M ·gcasmFwdFn24276(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),J;C	·_consts+1608(SB),G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),H;AC	H,J;r	a3;C(t),K;A	52a,H;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a2;C	K,F;a1:A	80(F),H;I$32,H,H;A	H,80(F)
R(Q)
a2:
R(Q)
a3:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:S	a5

TEXT ·Fn24525(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),K;C$24595216,F;S	a2;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	J,F;a2:I$4,F,J;D	J,J;A(K)(J),J;P	J,H;r	a3;I$12,F,J;D	J,J;c(K)(J),J;AZ$0,J,a4;a3:I$16,F,J;D	J,G;A(K)(G),G;O	G,a1;S	a0;a4:
A F,r0+16(FP)
R(Q)

TEXT ·Fn24538(SB),$32-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;T	K,a0;C	32(F),G;C	H,F;C$5381,L;S	a3;a0:O	J,a1;M Hp277(SB)
A	l2+16(FP),J
a1:T	J,a2;C$5381,H;UDIVW	J,H,H;MNEGW	H,J,H;C$5381,K;I	H,K,F
A F,r0+24(FP)
R(Q)
a2:M	Tdiv(SB);a3:D	H,N;q(G)(N),N;I	L<<5,L,L;l	L,N,L;I$1,H,H;I	F,K,N;P	N,H;AW	a3;O	J,a4;A	L,20a;M Hp277(SB)
A	l2+16(FP),J
A	20a,L;a4:T	J,a5;UDIVW	J,L,H;Az	J,L,H,F
A F,r0+24(FP)
R(Q)
a5:M	Tdiv(SB);AK$0

TEXT ·Fn24551(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$1996,H,G;D	G,G;A(J)(G),L;T	L,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,48a;S	a2;a0:I$2004,H,F;D	F,F;A	g,(J)(F);I$2008,H,F;D	F,F;A	g,(J)(F);C	g,(J)(G)
R(Q)
a1:
A	l0+8(FP),H
C	48a,G;A	44a,L;a2:I$4,L,N;D	N,N;I$12,L,L;D	L,L;A(J)(L),L;C	·_consts+1608(SB),X;A(J)(X),X;w	56(F),(f,k);A(J)(N),J;AC	k,X;AH	a5;I	X<<4,f,N;w(N),(N,t);C	Ty3(SB),X;AC	X,N;r	a4;A	L,44a;C(t),K;C	J,H;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),J;A	44a,H;O	H,a1
A	l0+8(FP),H
C	48a,G;S	a0;a3:
R(Q)
a4:C	N,F;C	X,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AK$0

TEXT ·Fn24616(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A	80(F),L;W$16,L,N;C	32(F),X;A	N,80(F);T	G,a0;I$8,G,G;D	G,G;A(X)(G),G;I$4,G,G;D	G,G;A(X)(G),G;S	a1;a0:C	g,G;a1:
C	F,m+0(FP)
A	L,68a;W$12,L,L;D	L,L;A	K,(X)(L);D	N,L;A	J,(X)(L);C	G,H;C$8605243,K;C	N,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn24486(SB)
C	m+0(FP),G
A	40(G),L;T	L,a2;C	g,F
A F,r0+24(FP)
R(Q)
a2:A	68a,H;A	H,80(G);C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn24656(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,K,K;D	K,K;A(J)(K),K;I$277,H,H;D	H,H;v(J)(H),G;AG$4096,G,G;AV	G,(J)(H);I$24,K,H;D	H,H;C	g,(J)(H);I$48,K,H;D	H,H;q	g,(J)(H);I$32,K,H;I$44,K,G;D	G,G;C$4096,L;A	L,(J)(G);I$40,K,G;D	G,G;A	g,(J)(G);D	H,H;C	g,(J)(H);I$66,K,H;D	H,H;c(J)(H),K;n$252,K,K;q	K,(J)(H);C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn24692(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;T	J,a4
C	F,m+0(FP)
C	32(F),L;I$36,G,N;D	N,N;A(L)(N),X;O	X,a0
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
C	N,64a;I$16,G,J;D	J,J;A(L)(J),H;C$9137603,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37934(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),L;C	64a,N;A	F,(L)(N);T	F,a3
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
C	F,X
C	m+0(FP),F
a0:C	X,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn37944(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:
A F,r0+24(FP)
R(Q)
a3:C$-1,F
A F,r0+24(FP)
R(Q)
a4:C$-2,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn24708(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;T	H,a3;C	32(F),G;T	K,a2;D	H,L;c(G)(L),L;T	J,a1;T	L,a0;I$1,H,N;C	J,F;S	ab;a0:C	J,F;S	a8;a1:C	J,F;S	a8;a2:AG	K,H,K;P$0,K;AJ	EQ,K;P$0,J;AJ	NE,L;n	L,K,K;S	a5;a3:C	g,F;a4:n$1,F,F
A F,r0+24(FP)
R(Q)
a5:O	K,a6;C	g,F;S	a4;a6:I	H,J,H;D	H,H;c(G)(H),H;P$59,H;Ag	a7;C	g,F;S	a4;a7:D	H,H;C$576460756598400513,K;An	H,K,F;S	a4;a8:O	J,a9;C	F,J;C$1,K;S	a5;a9:C	·_consts+1616(SB),N;I	L,N,L;D	L,L;c(G)(L),L;D	K,X;c(G)(X),X;I	N,X,N;D	N,N;c(G)(N),N;P	L,N;AJ	EQ,K;C	F,J;S	a5;aa:I$1,N,N;C	X,J;ab:C	·_consts+1616(SB),X;I	L,X,L;D	L,L;c(G)(L),L;D	K,f;c(G)(f),f;I	X,f,X;D	X,X;c(G)(X),X;P	L,X;r	ad;D	N,L;c(G)(L),L;I$1,K,K;W$1,J,X;T	L,ac;P$1,J;r	aa;C	X,J;S	a8;ac:C	X,J;S	a8;ad:C	F,J;C	g,K;S	a5

TEXT ·Fn24722(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,K,G;D	G,G;A(J)(G),L;I$8,K,N;D	N,N;A(J)(N),N;P	L,N;Ag	a0;D	K,K;A(J)(K),L;I$1,L,N;A	N,(J)(K);D	L,K;q	H,(J)(K);A(J)(G),H;I$1,H,H;A	H,(J)(G);a0:AJ	LS,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn24750(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$16,H,H;D	H,H;A(F)(H),K;T	K,a0;I$444,K,J;D	J,J;A(F)(J),G;T	G,a0;W$1,G,L;A	L,(F)(J);P$1,G;r	a0;I$8,K,K;D	K,K;A	g,(F)(K);a0:A	g,(F)(H)
R(Q)

TEXT ·Fn24796(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),H;T	H,a1;A	g,(J)(G);I$12,H,G;D	G,G;A(J)(G),L;T	L,a0;W$1,L,N;A	N,(J)(G);P$1,L;r	a1;a0:C	·_consts+1608(SB),G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),G;AC	G,J;r	a3
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),K;O	K,a2;a1:
R(Q)
a2:
R(Q)
a3:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AK$0

TEXT ·Fn2481(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$32,H,L;D	L,L;A(G)(L),N;P$8192,N;r	a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	L,64a;I$28,H,L;D	L,L;A(G)(L),G;I$36,H,K;C	G,H;C$8192,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn11217(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;C	32(G),G
A	l0+8(FP),H
A	l1+12(FP),K
C	64a,L;C	g,N;a0:I	H,N,F;I$36,F,F;D	F,F;q	K,(G)(F);I$1,N,F;A	F,(G)(L)
R(Q)
a1:
R(Q)

TEXT ·Fn24812(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	J,64a;W$48,J,G;A	G,68a;A	G,80(F);W$32,J,K;C$26781864,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn37733(SB);A 24a,F;O	F,a0
C	m+0(FP),K
C	32(K),K;C	K,80a;A	64a,J;W$32,J,G;D	G,G;W$24,J,J;D	J,J;A(K)(J),F;C(K)(G),K;C	K,72a;C$1000,H;T H,gcasmdivs124;AR$1,H;AE gcasmdivs124;BA H,F,F;B gcasmdivd124;gcasmdivs124:V(F,H),8a;M Hp233(SB);A 16a,F;gcasmdivd124:A	64a,G;C	80a,K;C	F,L;C	72a,J
C	m+0(FP),F
S	a1;a0:
C	m+0(FP),F
A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn37732(SB);A 24a,F
C	m+0(FP),F
C	32(F),K;A	68a,J;D	J,J;A	64a,G;W$40,G,L;D	L,L;C(K)(J),J;A(K)(L),L;a1:W$16,G,N
A	l0+8(FP),H
I$1096,H,X;I$1104,H,f;D	f,f;A	L,(K)(f);D	X,L;C	J,(K)(L);A	N,80(F);C(K)(f),L;W$8,G,G;D	G,G;C	L,(K)(G);I$1096,H,G;D	G,G;C(K)(G),G;D	N,L;C	G,(K)(L)
A	l1+12(FP),K
C	N,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn24811(SB)
C	m+0(FP),G
A	40(G),L;T	L,a2
R(Q)
a2:A	64a,F;A	F,80(G)
R(Q)

TEXT ·Fn24841(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a7;a0:C	32(F),L;W$32,G,G;A	G,80(F);I$4,J,G;D	G,G;C	·_consts+1608(SB),N;A(L)(N),N;w	56(F),(X,f);A(L)(G),H;AC	f,N;AH	a6;I	N<<4,X,L;w(L),(L,t);C	Ty3(SB),N;AC	N,L;r	a5
C	F,m+0(FP)
A	J,l2+16(FP)
C	G,32a;C(t),K;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J;C	32a,G;A	g,(J)(G);C	·_consts+1608(SB),G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),H;AC	H,J;r	a3;C(t),K
A	l2+16(FP),H
M(K)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:
R(Q)
a2:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a3:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AK$0;S	a7

TEXT ·Fn24845(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:
C	F,m+0(FP)
W$32,J,J;C	32(F),G;A	J,80(F);T	H,a1;D	H,J;A(G)(J),J;T	J,a1
A	H,l0+8(FP)
C F,8a;A H,16a;M ·gcasmFwdFn24736(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),G
A	l0+8(FP),H
a1:C	·_consts+1608(SB),J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),G;AC	G,J;r	a4;C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;T	J,a3;a2:
R(Q)
a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:S	a6

TEXT ·Fn24901(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$16,H,G;D	G,G;A(J)(G),H;C$8746239,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;C	32(J),L
A	l1+12(FP),N
D	N,N;q	g,(L)(N);T	F,a2;A	F,76a;C	N,80a
A	l0+8(FP),H
C	F,K;C	g,G;C	J,F;C	g,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn24830(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;T	N,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(L),H;A	76a,K;I$128,K,K;D	K,K;A(H)(K),K;P$0,K;AJ	EQ,K;C	80a,J;q	K,(H)(J)
A F,r0+16(FP)
R(Q)
a2:C$2,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn24914(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:
C	F,m+0(FP)
A	J,l2+16(FP)
W$32,K,K;A	K,80(F);C	J,H;C F,8a;A H,16a;M ·Fn25153(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l2+16(FP),K
I$16,K,H;C F,8a;A H,16a;M ·Fn25153(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J;C	·_consts+1608(SB),G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),H;AC	H,J;r	a3;C(t),K
A	l2+16(FP),H
M(K)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:
R(Q)
a2:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a3:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:S	a5

TEXT ·Fn24926(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;C	G,112a;A	80(F),G;A	G,72a;W$96,G,L;A	L,80(F);W$92,G,L;A	L,76a;W$76,G,H;C	g,K;C$76,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	72a,G;W$84,G,L;D	L,L;C$1167088121787636990,N;C	112a,X;C	N,(X)(L);A	76a,K;D	K,L;C$-1167088121787636991,N;C	N,(X)(L)
A	l2+16(FP),F
T	F,a5;W$72,G,L;D	L,L;A(X)(L),N;W$76,G,f;D	f,f;A(X)(f),k;I	F<<3,k,U;A	U,(X)(f);D	F,f;W$4,G,Y;D	Y,Y;C	Y,104a;P	U,k;CSINC	LS,N,N,N;I	f>>29,N,N;A	N,(X)(L);A(X)(Y),L;T	L,a2;I	L,G,N;I	F,L,f;AG	F,f,k;W$68,N,H;P$64,k;AW	a1;A	L,88a;A	f,100a;C$64,N;W	L,N,J;T	J,a0
C	m+0(FP),F
A	l1+12(FP),K
C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);A	76a,K;A	72a,G;a0:W$68,G,G;A	G,80a
C	m+0(FP),F
C	K,H;C	G,K;C$1,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn20622(SB)
A	l1+12(FP),G
A	88a,L;W	L,G,G;A	G,96a
C	m+0(FP),F
C	32(F),G;C	G,112a;A	80a,H;C	g,K;C$68,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	96a,G;I$64,G,K;A	100a,G;W$64,G,J;A	72a,G;C	104a,Y;C	J,F;C	K,H;C	112a,X;A	76a,K;S	a3;a1:
A	l1+12(FP),K
C	F,J
C	m+0(FP),F
C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);C	104a,G;C	112a,L;A(L)(G),N
A	l2+16(FP),X
I	X,N,N;A	N,(L)(G);A	76a,K;S	a5;a2:
A	l1+12(FP),H
a3:u$6,F,$26,J;T	J,a4;A	F,92a;A	H,84a
C	m+0(FP),F
C	H,G;C	K,H;C	G,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn20622(SB);A	92a,G;n$-64,G,L
C	m+0(FP),F
C	32(F),X;A	84a,N;I	N,L,H;n$63,G,G;A	76a,K;C	104a,Y;C	G,F;A	72a,G;a4:T	F,a5;A	F,(X)(Y);W$68,G,G;C	H,K;C	F,J
C	m+0(FP),F
C	G,H;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);A	76a,K;a5:
C	m+0(FP),F
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn20624(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a6;C	g,F
A F,r0+24(FP)
R(Q)
a6:A	72a,H;A	H,80(J);C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn24976(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$278,H,J;D	J,J;c(K)(J),J;Ac$0,J,a0;I$212,H,J;D	J,J;A(K)(J),G;T	G,a2;I$220,H,L;D	L,L;A(K)(L),N;S	a4;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:
C	F,m+0(FP)
I$216,H,J;D	J,J;A	g,(K)(J);I$277,H,J;D	J,J;v(K)(J),G;AG$512,G,G;AV	G,(K)(J);I$199,H,J;D	J,J;c(K)(J),G;C$253,L;n	L,G,G;q	G,(K)(J);C F,8a;A H,16a;M ·gcasmFwdFn24970(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;T	K,a1;C	g,F
A F,r0+16(FP)
R(Q)
a3:C	G,N;C	f,G;a4:D	G,X;A(K)(X),f;A	N,(K)(X);O	f,a3;A	G,(K)(L);A	g,(K)(J);S	a2

TEXT ·Fn25017(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;A	96(F),X;W	X,N,X;P$65536,X;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),X;W$32,N,N;A	N,80(F);I$4,K,N;D	N,N;A(X)(N),K;O	K,a1;C$23,H;S	a2;a1:D	K,N;A(X)(N),N;I$16,N,N;D	N,N;A(X)(N),N;w	56(F),(X,f);AC	f,N;AH	a5;I	N<<4,X,N;w(N),(N,t);C	Ty7(SB),X;AC	X,N;r	a4
C	F,m+0(FP)
C(t),N;M(N)
C	m+0(FP),N
A	40(N),X;O	X,a3;C	F,H;C	N,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+32(FP)
R(Q)
a3:C	g,F
A F,r0+32(FP)
R(Q)
a4:C	N,F;C	X,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn25018(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$4,K,J;D	J,J;A(G)(J),K;O	K,a1;C$23,H;S	a2;a1:D	K,J;A(G)(J),J;I$20,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn25022(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;C	32(F),L;P$65536,G;AT	a0;M Hp18(SB);S	a8;a0:W$32,J,J;A	J,80(F);T	K,a2;D	K,J;A(L)(J),J;I$24,J,J;D	J,J;A(L)(J),J;w	56(F),(G,L);AC	L,J;AH	a7;I	J<<4,G,J;w(J),(J,t);C	Ty8(SB),G;AC	G,J;r	a6
C	F,m+0(FP)
A	K,l1+12(FP)
C(t),J;M(J)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;C	·_consts+1608(SB),G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),H;AC	H,J;r	a4;C(t),K
A	l1+12(FP),H
M(K)
C	m+0(FP),K
A	40(K),J;T	J,a3;a1:
R(Q)
a2:C	F,K;a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AK$0;S	a8

TEXT ·Fn25028(SB),$48-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$4,K,J;D	J,J;A(G)(J),K;O	K,a1;C$-1,H;S	a2;a1:D	K,J;A(G)(J),J;I$20,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty14(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
C F,r0+16(FP)
R(Q)
a3:C	g,F
C F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn25058(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
O	J,a0;C	g,G;S	a2;a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;C$8000000,K;P	K,F;Ag	a1;C$43,F;S	a3;a1:
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
C	F,G
C	m+0(FP),F
a2:I$804,H,H;n$255,K,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn25168(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;O	L,a4;a3:
A F,r0+24(FP)
R(Q)
a4:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn25081(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$16,H,G;D	G,G;A(J)(G),H;C$8746156,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;C	32(J),L
A	l1+12(FP),N
D	N,N;q	g,(L)(N);T	F,a2;A	F,76a;C	N,80a
A	l0+8(FP),H
C	F,K;C	g,G;C	J,F;C	g,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn24830(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;T	N,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(L),H;A	76a,K;I$108,K,K;D	K,K;A(H)(K),K;P$0,K;AJ	EQ,K;C	80a,J;q	K,(H)(J)
A F,r0+16(FP)
R(Q)
a2:C$2,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn25115(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:
C	F,m+0(FP)
A	J,l2+16(FP)
C	32(F),G;W$32,K,K;A	K,80(F);C	·_consts+1624(SB),K;I	K,J,K;D	K,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn25070(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l2+16(FP),K
C$7196,J;I	J,K,H;C F,8a;A H,16a;M ·Fn25153(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J;C	·_consts+1608(SB),G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),H;AC	H,J;r	a3;C(t),K
A	l2+16(FP),H
M(K)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:
R(Q)
a2:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a3:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:S	a5

TEXT ·Fn25153(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),G;W$32,J,J;A	J,80(F);D	H,J;C	·_consts+1608(SB),L;A(G)(L),L;w	56(F),(N,X);A(G)(J),G;AC	X,L;AH	a3;I	L<<4,N,L;w(L),(L,t);C	Ty3(SB),N;AC	N,L;r	a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,32a;C(t),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),J;T	J,a1
R(Q)
a1:C	32(K),F
A	l0+8(FP),H
I$8,H,H;D	H,H;A	g,(F)(H);C	32a,H;C	g,(F)(H);A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a2:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn25161(SB),$32-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,G;A(J)(G),G;T	G,a1;I$8,H,H;D	H,H;A(J)(H),H;O	H,a0
A	K,l1+12(FP)
C	J,16a;A	G,12a;A	H,8a;M Hp277(SB);A	8a,H
A	l1+12(FP),K
C	16a,J;A	12a,G;a0:T	H,a5;UDIVW	H,K,L;Az	H,K,L,H;I	H<<2,G,H;S	a3;a1:C	g,F;a2:
A F,r0+16(FP)
R(Q)
a3:D	H,H;A(J)(H),H;T	H,a4;I$8,H,G;D	G,G;A(J)(G),G;P	G,K;r	a3;I$4,H,H;D	H,H;A(J)(H),F;S	a2;a4:C	g,F;S	a2;a5:M	Tdiv(SB);AK$0

TEXT ·Fn25171(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),K;C	g,F;S	a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:I$32,H,J;D	J,J;C(K)(J),J;I$24,H,G;D	G,G;C(K)(G),G;I$16,H,L;D	L,L;C(K)(L),L;I$8,H,N;D	N,N;C(K)(N),N;D	H,H;AA	J,F0;VCNT	V0.B8,V0.B8;BB	V0.B8,V0;AA	F0,J;AA	G,F0;VCNT	V0.B8,V0.B8;BB	V0.B8,V0;AA	F0,G;AA	L,F0;VCNT	V0.B8,V0.B8;BB	V0.B8,V0;AA	F0,L;AA	N,F0;VCNT	V0.B8,V0.B8;BB	V0.B8,V0;AA	F0,N;I	F,N,N;I	L,N,L;I	G,L,G;I	G,J,F;A(K)(H),H;O	H,a1
A F,r0+16(FP)
R(Q)

TEXT ·Fn25208(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:
C	F,m+0(FP)
A	J,l2+16(FP)
W$32,K,K;A	K,80(F);I$96,J,H;C F,8a;A H,16a;M ·gcasmFwdFn24276(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l2+16(FP),K
I$128,K,H;C F,8a;A H,16a;M ·gcasmFwdFn24276(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J;C	·_consts+1608(SB),G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),H;AC	H,J;r	a3;C(t),K
A	l2+16(FP),H
M(K)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:
R(Q)
a2:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a3:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:S	a5

TEXT ·Fn25264(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),L;D	K,N;q	g,(L)(N);I$4,H,N;D	N,N;A(L)(N),N;P$1,N;r	a0;C$4,G;S	a1;a0:P$2,N;r	a2;C$8,G;a1:
C	F,m+0(FP)
I$24,H,X;D	X,X;A(L)(X),L;I	G,L,L;C	N,H;C	J,G;C	K,J;C	L,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn25400(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a2
R(Q)
a2:
R(Q)

TEXT ·Fn25265(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;A	80(F),J;W$48,J,G;A	G,80(F);D	G,L;q	g,(K)(L);D	H,N;c(K)(N),X;O	X,a0;C	g,X;S	ae;a0:I$1,H,f;C	G,k;C	g,U;C	g,Y;C	g,Z;S	a2;a1:I$1,f,f;C	X,d;C	Z,X;C	d,Z;a2:W$48,X,d;n$255,d,d;P$9,d;AU	a4;Ad$255,Z;AJ	EQ,d;P$0,Y;AJ	NE,j;Ad	d,j;r	a8;Aq$1,Z,$8,Z;I	Z<<2,Z,Z;n$255,X,X;I	Z,X,X;W$48,X,X;P$255,X;AU	a7;D	G,Z;q	X,(K)(Z);T	Y,a3;C$1,Y;S	a5;a3:P$3,U;Af	a6;I$1,U,U;C$1,Y;S	a5;a4:n$255,X,X;P$46,X;r	ad;T	Y,ac;P$4,U;AE	ab;I$1,G,X;D	X,X;q	g,(K)(X);I$1,G,G;C	g,X;C	g,Y;a5:D	f,Z;c(K)(Z),Z;O	Z,a1;S	a9;a6:C	k,G;C	g,X;S	ae;a7:C	k,G;C	g,X;S	ae;a8:C	k,G;C	g,X;S	ae;a9:P$4,U;AT	aa;C	k,G;C	g,X;S	ae;aa:W$4,J,G;A(K)(L),X;D	G,G;A	X,(K)(G);C	k,G;C$1,X;S	ae;ab:C	k,G;C	g,X;S	ae;ac:C	k,G;C	g,X;S	ae;ad:C	k,G;C	g,X;ae:W$32,J,f;A	f,80(F);P$0,X;Af	ag;A	G,80(F);W$40,J,G;D	G,G;C	g,(K)(G);C	g,(K)(L);c(K)(N),N;T	N,ai;P$58,N;r	af;I$1,H,X;D	X,X;c(K)(X),X;P$58,X;r	c1;I$1,H,H;af:C	g,X;C	g,k;S	ak;ag:C$1,H;ah:A	J,80(F);C	H,F
A F,r0+16(FP)
R(Q)
ai:A	f,80(F);P$0,N;AJ	GT,H;S	ah;aj:C	Z,k;ak:I	X,J,U;W$48,N,Y;n$255,Y,Y;n$255,N,N;W$48,U,Z;P$10,Y;AW	au;W$46,N,Y;P$12,Y;Af	at;P$46,N;AE	bi;P$58,N;r	c0;O	k,bh;I$1,H,N;D	N,N;c(K)(N),N;C	N,k;T	k,c2;W$48,k,Y;n$255,Y,Y;I$1,H,d;P$10,Y;AW	al;n$255,N,N;P$46,N;AE	bg;W$65,N,Y;P$5,Y;Ag	al;W$97,N,N;P$5,N;AU	bf;al:C	·_consts+1632(SB),N;I	k,N,k;D	k,k;c(K)(k),k;I$2,H,Y;D	Y,Y;c(K)(Y),Y;n$15,k,k;C	Y,j;T	j,bd;W$48,j,s;n$255,s,s;P$10,s;AW	an;n$255,Y,Y;W$46,Y,s;P$12,s;Af	am;P$46,Y;AE	b2;P$58,Y;r	bc;I$3,H,H;S	as;am:W$65,Y,s;P$5,s;Ag	an;W$97,Y,Y;P$5,Y;AU	bc;an:I	j,N,Y;D	Y,Y;c(K)(Y),Y;n$15,Y,Y;I$3,H,j;D	j,j;c(K)(j),j;AG	k<<4,Y,k;C	j,Y;T	Y,bb;W$48,Y,s;n$255,s,s;P$10,s;AW	ap;n$255,j,j;W$46,j,s;P$12,s;Af	ao;P$46,j;AE	b3;P$58,j;r	ba;I$4,H,H;S	as;ao:W$65,j,s;P$5,s;Ag	ap;W$97,j,j;P$5,j;AU	ba;ap:I	Y,N,Y;D	Y,Y;c(K)(Y),Y;n$15,Y,Y;I$4,H,j;D	j,j;c(K)(j),j;AG	k<<4,Y,k;C	j,Y;T	Y,b9;W$48,Y,s;n$255,s,s;P$10,s;AW	ar;n$255,j,j;W$46,j,s;P$12,s;Af	aq;P$46,j;AE	b4;P$58,j;r	b8;I$5,H,H;S	as;aq:W$65,j,s;P$5,s;Ag	ar;W$97,j,j;P$5,j;AU	b8;ar:I	Y,N,N;D	N,N;c(K)(N),N;n$15,N,N;I$5,H,Y;D	Y,Y;c(K)(Y),Y;AG	k<<4,N,N;C	Y,k;T	k,be;W$48,k,k;n$255,k,k;P$10,k;AW	b7;n$255,Y,k;P$58,k;r	b5;I$6,H,H;C	N,k;as:C	Z,N;S	b1;at:W$65,N,Y;P$5,Y;Ag	au;W$97,N,Y;P$5,Y;AU	c0;au:C	·_consts+1632(SB),Y;I	Y,N,N;D	N,N;c(K)(N),N;I$1,H,d;D	d,d;c(K)(d),d;n$15,N,N;C	d,j;T	j,by;W$48,j,s;n$255,s,s;P$10,s;AW	aw;n$255,d,d;W$46,d,s;P$12,s;Af	av;P$46,d;AE	bj;P$58,d;r	bx;I$2,H,H;C	N,Y;C	Z,N;C	k,Z;C	Y,k;S	b1;av:W$65,d,s;P$5,s;Ag	aw;W$97,d,d;P$5,d;AU	bx;aw:I	j,Y,d;D	d,d;c(K)(d),d;n$15,d,d;I$2,H,j;D	j,j;c(K)(j),j;AG	N<<4,d,N;C	j,d;T	d,bw;W$48,d,s;n$255,s,s;P$10,s;AW	ay;n$255,j,j;W$46,j,s;P$12,s;Af	ax;P$46,j;AE	bk;P$58,j;r	bv;I$3,H,H;C	N,Y;C	Z,N;C	k,Z;C	Y,k;S	b1;ax:W$65,j,s;P$5,s;Ag	ay;W$97,j,j;P$5,j;AU	bv;ay:I	d,Y,d;D	d,d;c(K)(d),d;n$15,d,d;I$3,H,j;D	j,j;c(K)(j),j;AG	N<<4,d,N;C	j,d;T	d,bu;W$48,d,s;n$255,s,s;P$10,s;AW	b0;n$255,j,j;W$46,j,s;P$12,s;Af	az;P$46,j;AE	bl;P$58,j;r	bt;I$4,H,H;C	N,Y;C	Z,N;C	k,Z;C	Y,k;S	b1;az:W$65,j,s;P$5,s;Ag	b0;W$97,j,j;P$5,j;AU	bt;b0:I	d,Y,Y;D	Y,Y;c(K)(Y),Y;n$15,Y,Y;I$4,H,d;D	d,d;c(K)(d),d;AG	N<<4,Y,N;C	d,Y;T	Y,bs;W$48,Y,Y;n$255,Y,Y;P$10,Y;AW	br;n$255,d,Y;P$58,Y;r	bm;I$5,H,H;C	N,Y;C	Z,N;C	k,Z;C	Y,k;b1:P$14,X;AU	c1;u$8,k,$24,Y;D	N,N;q	Y,(K)(N);W$47,U,N;D	N,N;q	k,(K)(N);D	H,N;c(K)(N),N;I$2,X,X;O	N,aj;S	c2;b2:C	Z,H;S	bn;b3:C	Z,H;S	bn;b4:C	Z,H;S	bn;b5:P$46,k;r	b6;C	Z,H;S	bn;b6:C	g,N;S	ai;b7:C	g,N;S	ai;b8:C	g,N;S	ai;b9:C	k,N;S	be;ba:C	g,N;S	ai;bb:C	k,N;S	be;bc:C	g,N;S	ai;bd:C	k,N;be:C	Z,H;S	bz;bf:C	g,N;S	ai;bg:C	Z,H;S	bn;bh:C	g,N;S	ai;bi:C	H,d;C	Z,H;C	k,Z;S	bn;bj:C	H,d;C	Z,H;C	k,Z;S	bn;bk:C	H,d;C	Z,H;C	k,Z;S	bn;bl:C	H,d;C	Z,H;C	k,Z;S	bn;bm:P$46,Y;r	bq;C	H,d;C	Z,H;C	k,Z;bn:P$12,X;AU	bp;A	80(F),N;W$4,N,k;D	k,k;q	g,(K)(k);D	d,U;c(K)(U),U;O	U,bo;C	g,H;S	co;bo:I$1,d,Y;W$4,N,N;C	g,d;C	g,j;C	g,s;S	cc;bp:C	g,N;S	ai;bq:C	g,N;S	ai;br:C	g,N;S	ai;bs:C	Z,H;C	k,Z;S	bz;bt:C	g,N;S	ai;bu:C	Z,H;C	k,Z;S	bz;bv:C	g,N;S	ai;bw:C	Z,H;C	k,Z;S	bz;bx:C	g,N;S	ai;by:C	Z,H;C	k,Z;bz:P$14,X;AU	c1;u$8,N,$24,k;D	H,H;q	k,(K)(H);W$47,U,H;D	H,H;q	N,(K)(H);I$2,X,X;S	c2;c0:C	g,N;S	ai;c1:C	g,N;S	ai;c2:T	Z,c4;P$16,X;AE	c1;I	X,J,H;W	Z,H,N;W$48,N,N;P$0,N;Ak	c5;W	H,Z,X;I$48,X,X;n$3,N,k;AR$4,X;AU	c3;C$-1,X;S	ca;c3:C$1,N;S	c6;c4:P$16,X;r	c1;c5:W$20,J,H;C(K)(G),G;W$12,J,X;D	X,X;C	G,(K)(X);C(K)(L),G;D	H,H;C	G,(K)(H);C$1,N;S	ai;c6:W	N,J,X;W	N,H,H;W$32,X,N;W$48,H,H;S	c8;c7:W$1,k,k;W$1,N,N;W$1,H,H;c8:D	N,X;D	H,U;c(K)(U),Y;q	Y,(K)(X);q	g,(K)(U);P$1,k;r	c7;S	c5;c9:W$4,X,X;ca:I	J,X,U;W$32,U,Y;I	H,X,Z;W$48,Z,d;D	Y,Y;D	d,d;c(K)(d),j;q	j,(K)(Y);q	g,(K)(d);W$49,Z,Y;W$33,U,d;D	d,d;D	Y,Y;c(K)(Y),j;q	j,(K)(d);q	g,(K)(Y);W$50,Z,Y;D	Y,Y;c(K)(Y),d;W$34,U,j;D	j,j;q	d,(K)(j);q	g,(K)(Y);W$51,Z,Y;W$35,U,U;D	U,U;D	Y,Y;c(K)(Y),Z;q	Z,(K)(U);q	g,(K)(Y);n$2147483644,N,U;I	U,X,U;P$3,U;r	c9;T	k,c5;C$4,U;W	X,U,N;S	c6;cb:I$1,Y,Y;C	U,z;C	s,U;C	z,s;cc:W$48,U,z;n$255,z,z;P$9,z;AU	ce;Ad$255,s;AJ	EQ,z;Ad	z,j;r	ci;Aq$1,s,$8,s;I	s<<2,s,s;I	U,s,U;W$48,U,U;P$255,U;AU	ch;D	N,s;q	U,(K)(s);T	j,cd;C$1,j;S	cf;cd:P$3,d;Af	cg;I$1,d,d;C$1,j;S	cf;ce:T	j,cn;P$46,U;r	cm;P$4,d;AE	cl;I$1,N,U;D	U,U;q	g,(K)(U);I$1,N,N;C	g,U;C	g,j;cf:D	Y,s;c(K)(s),s;O	s,cb;S	cj;cg:C	g,H;S	co;ch:C	g,H;S	co;ci:C	g,H;S	co;cj:P$4,d;AT	ck;C	g,H;S	co;ck:A(K)(k),N;D	H,H;A	N,(K)(H);C$1,H;S	co;cl:C	g,H;S	co;cm:C	g,H;S	co;cn:C	g,H;co:T	H,cp;I$4,X,X;S	c2;cp:C	g,N;S	ai

TEXT ·Fn25279(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
AZ$31,K,a0;C	g,F;S	a4;a0:T	J,a1;C	g,F;S	a4;a1:O	G,a2;C	g,F;S	a4;a2:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l3+20(FP)
C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;n$2147483647,F,K
A	l1+12(FP),J
P	K,J;Af	a3;C	g,F;S	a4;a3:A	K,68a;I$1,K,J
C	m+0(FP),F
A	l0+8(FP),H
A	l3+20(FP),K
C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);A	68a,F;a4:
A F,r0+24(FP)
R(Q)

TEXT ·Fn25423(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;D	H,L;C	L,64a;A	80(F),N;A	N,56a;W$32,N,X;D	J,f;A(G)(L),H;A	H,60a;A	X,80(F);c(G)(f),f;C	f,k;T	k,a0;I$1,J,U;D	U,U;c(G)(U),U;T	U,a0;W$8,N,f;D	f,f;C	g,(G)(f);W$16,N,f;D	f,f;C	g,(G)(f);W$24,N,f;D	f,f;C	g,(G)(f);D	X,X;C	g,(G)(X);I$1,J,J;S	a4;a0:
C	F,m+0(FP)
q	f,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37989(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;a1:A	56a,H;A	H,80(J);A	60a,H;W	H,F,K;T	K,a2
A	l1+12(FP),J
D	J,L;A	H,(G)(L);C	64a,H;A	F,(G)(H);I$4,J,H;D	H,H;A	K,(G)(H);C	g,F
A F,r0+24(FP)
R(Q)
a2:
A	l1+12(FP),H
D	H,K;A	g,(G)(K);I$4,H,H;D	H,H;A	g,(G)(H);C$2,F
A F,r0+24(FP)
R(Q)
a3:I$1,J,J;C	X,k;a4:u$3,k,$29,X;n$28,X,X;I	N,X,X;W$32,X,X;D	X,X;A(G)(X),f;A	k,k;n$31,k,k;C$1,U;AY	k,U,k;A	k,k;AG	k,f,f;A	f,(G)(X);D	J,X;c(G)(X),X;O	X,a3;D	H,J;c(G)(J),J;T	J,a5;C	H,X;S	a6;a5:C	F,J;C	H,F;S	a1;a6:u$3,J,$29,f;n$28,f,f;I	N,f,f;W$32,f,f;D	f,f;A(G)(f),f;D	f,f;A	J,J;n$31,J,J;An	J,f,J;Ac$0,J,a7;I$1,H,H;D	H,J;c(G)(J),J;O	J,a6;C	F,J;C	H,F;S	a1;a7:C	F,J;C	H,F;S	a1

TEXT ·Fn25442(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;S	a1;a0:C	32(K),J;C	K,F
A	l0+8(FP),H
A	l1+12(FP),K
a1:I$4,H,G;D	G,G;A(J)(G),G;I$8,G,L;D	L,L;A(J)(L),L;I$16,G,G;D	G,G;A(J)(G),N;P	L,N;r	a3;C F,8a;A H,16a;M ·gcasmFwdFn25441(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a2;T	F,a0;S	a4;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:I$1,N,H;A	H,(J)(G);D	N,H;q	K,(J)(H);C	g,F;a4:
A F,r0+16(FP)
R(Q)

TEXT ·Fn25525(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;W$1,K,L;A	L,N;n$31,N,N;C$447,X;An	N,X,N;P$8,L;AJ	LS,X;n	N,X,N;Ac$0,N,a1
C	F,m+0(FP)
C$9436744,H;C$9125777,K;C$8120,J;C$8575462,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;O	L,a0;M Hp18(SB);S	a2;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(F),K;C	·_consts+1640(SB),J;I	L<<1,J,J;D	J,J;v(K)(J),J;I	H,J,H;D	H,H;A(K)(H),F
A F,r0+16(FP)
R(Q)
a2:S	a2

TEXT ·Fn25541(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	K,a0;C	32(F),J;S	a2;a0:C$1,F
A F,r0+16(FP)
R(Q)
a1:W$1,K,K;I$1,H,H;a2:D	H,G;c(J)(G),G;C	·_consts+1648(SB),L;I	L,G,G;D	G,G;c(J)(G),G;T	G,a3;P$1,K;r	a1;C$1,F;S	a4;a3:C	g,F;a4:
A F,r0+16(FP)
R(Q)

TEXT ·Fn25623(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a0;C	32(H),K
A	l0+8(FP),J
D	J,J;A	F,(K)(J);T	F,a3;A	F,60a;C	J,64a;C	H,F;C$9419206,H;C F,8a;A H,16a;M ·gcasmFwdFn18477(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;A	60a,H;C	F,J;C	K,F;C	J,K;C F,8a;V(H,K),16a;M ·Fn17990(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;O	F,a2;C	32(J),K;C	64a,G;A(K)(G),H;C	J,F;C F,8a;A H,16a;M ·Fn17985(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(K),H;C	64a,K;A	g,(H)(K);C	g,F
A F,r0+16(FP)
R(Q)
a2:C$1,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn25626(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a0;C	32(H),K
A	l0+8(FP),J
D	J,J;A	F,(K)(J);T	F,a3;A	F,60a;C	J,64a;C	H,F;C$9376522,H;C F,8a;A H,16a;M ·gcasmFwdFn18477(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;A	60a,H;C	F,J;C	K,F;C	J,K;C F,8a;V(H,K),16a;M ·Fn17990(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;O	F,a2;C	32(J),K;C	64a,G;A(K)(G),H;C	J,F;C F,8a;A H,16a;M ·Fn17985(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(K),H;C	64a,K;A	g,(H)(K);C	g,F
A F,r0+16(FP)
R(Q)
a2:C$1,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn25627(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a0;C	32(H),K
A	l0+8(FP),J
D	J,J;A	F,(K)(J);T	F,a3;A	F,60a;C	J,64a;C	H,F;C$9390429,H;C F,8a;A H,16a;M ·gcasmFwdFn18477(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;A	60a,H;C	F,J;C	K,F;C	J,K;C F,8a;V(H,K),16a;M ·Fn17990(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;O	F,a2;C	32(J),K;C	64a,G;A(K)(G),H;C	J,F;C F,8a;A H,16a;M ·Fn17985(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(K),H;C	64a,K;A	g,(H)(K);C	g,F
A F,r0+16(FP)
R(Q)
a2:C$1,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn25628(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a0;C	32(H),K
A	l0+8(FP),J
D	J,J;A	F,(K)(J);T	F,a3;A	F,60a;C	J,64a;C	H,F;C$9409314,H;C F,8a;A H,16a;M ·gcasmFwdFn18477(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;A	60a,H;C	F,J;C	K,F;C	J,K;C F,8a;V(H,K),16a;M ·Fn17990(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;O	F,a2;C	32(J),K;C	64a,G;A(K)(G),H;C	J,F;C F,8a;A H,16a;M ·Fn17985(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(K),H;C	64a,K;A	g,(H)(K);C	g,F
A F,r0+16(FP)
R(Q)
a2:C$1,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn25629(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a0;C	32(H),K
A	l0+8(FP),J
D	J,J;A	F,(K)(J);T	F,a3;A	F,60a;C	J,64a;C	H,F;C$9384801,H;C F,8a;A H,16a;M ·gcasmFwdFn18477(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;A	60a,H;C	F,J;C	K,F;C	J,K;C F,8a;V(H,K),16a;M ·Fn17990(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;O	F,a2;C	32(J),K;C	64a,G;A(K)(G),H;C	J,F;C F,8a;A H,16a;M ·Fn17985(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(K),H;C	64a,K;A	g,(H)(K);C	g,F
A F,r0+16(FP)
R(Q)
a2:C$1,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn25659(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),F;T	J,a0;D	J,G;A(F)(G),G;I$48,H,L;D	L,L;A	G,(F)(L);I$4,J,J;D	J,J;A(F)(J),J;S	a1;a0:I$48,H,G;D	G,G;A	g,(F)(G);C	g,J;a1:I$52,H,G;D	G,G;A	J,(F)(G);D	K,J;A(F)(J),J;I$56,H,G;D	G,G;A	J,(F)(G);I$4,K,K;D	K,K;A(F)(K),K;I$60,H,H;D	H,H;A	K,(F)(H)
R(Q)

TEXT ·Fn25706(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),G;W$32,J,J;A	J,80(F);D	K,J;A(G)(J),L;T	L,a2;I$12,H,N;D	N,N;A(G)(N),G;w	56(F),(N,X);AC	X,G;AH	a4;I	G<<4,N,G;w(G),(G,t);C	Ty8(SB),N;AC	N,G;r	a3
C	F,m+0(FP)
C	J,32a;C(t),J;C	H,K;C	L,H;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),G;C	J,F;C	32a,J;S	a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:A	g,(G)(J);A	80(F),H;I$32,H,H;A	H,80(F);C	g,F
A F,r0+16(FP)
R(Q)
a3:C	G,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn25724(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;D	H,K;I$4,H,J;D	J,J;A(F)(K),K;A(F)(J),J;T	J,a0;D	J,G;A	K,(F)(G);S	a1;a0:I$8,H,G;D	G,G;A(F)(G),G;I$4,G,G;D	G,G;A	K,(F)(G);a1:T	K,a2;I$4,K,H;D	H,H;A	J,(F)(H)
R(Q)
a2:I$8,H,H;D	H,H;A(F)(H),H;D	H,H;A	J,(F)(H)
R(Q)

TEXT ·Fn2574(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;W$16,J,G;C	32(F),L;A	G,80(F);T	H,a3;P$34,H;Ag	a0;C$8650082,N;S	a1;a0:C	·_consts+280(SB),N;I	H<<2,N,N;D	N,N;A(L)(N),N;a1:
C	F,m+0(FP)
A	J,52a;W$12,J,J;D	J,J;A	N,(L)(J);D	G,J;A	K,(L)(J);C$9740180,H;C	G,K;C F,8a;V(H,K),16a;M ·Fn2708(SB)
C	m+0(FP),J
A	40(J),G;O	G,a2;C	J,F;A	52a,J;C$1,H;S	a4;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:C	g,H;a4:A	J,80(F);C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn25771(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$92,H,L;D	L,L;A	K,(G)(L);I$560,H,L;D	L,L;C(G)(L),N;I$48,H,X;D	X,X;D	J,J;I	J,N,J;C	J,(G)(L);A(G)(X),J;T	J,a0;I$16,H,J;D	J,J;A(G)(J),J;I$24,H,H;D	H,H;A(G)(H),H;P	J,H;r	a0;A	g,(G)(X);a0:W$1,K,H;P$3,H;AB	LO,K,g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn25787(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;T	J,a8;C	32(F),F;I$220,H,G;D	G,G;I$391,H,L;D	L,L;c(F)(L),L;A(F)(G),G;AZ$5,L,a0;n$768,G,G;P$768,G;AJ	NE,G;S	a1;a0:Ad$2048,G;AJ	EQ,G;a1:T	G,a8;I$416,H,H;D	H,H;A(F)(H),G;T	K,a7;Ay	G,L;P$23,J;AW	aa;Ad$3,K;AE	a5;D	K,N;c(F)(N),N;EON	G,N,G;n$255,G,G;C	·_consts+1656(SB),N;I	G<<2,N,G;D	G,G;A(F)(G),G;D	L,L;I$1,K,X;l	L>>8,G,G;Ad$3,X;r	a2;W$1,J,J;C	X,K;C	G,L;S	a5;a2:I$1,K,L;D	L,L;c(F)(L),L;l	G,L,L;n$255,L,L;I	L<<2,N,L;D	L,L;A(F)(L),L;D	G,G;I$2,K,X;l	G>>8,L,G;Ad$3,X;r	a3;W$2,J,J;C	X,K;C	G,L;S	a5;a3:I$2,K,L;D	L,L;c(F)(L),L;l	G,L,L;n$255,L,L;I	L<<2,N,L;D	L,L;A(F)(L),L;D	G,G;I$3,K,X;l	G>>8,L,G;Ad$3,X;r	a4;W$3,J,J;C	X,K;C	G,L;S	a5;a4:I$3,K,X;D	X,X;c(F)(X),X;l	G,X,X;n$255,X,X;I	X<<2,N,N;D	N,N;A(F)(N),N;D	G,G;I$4,K,K;W$4,J,J;l	G>>8,N,L;a5:D	J,G;C$3435973837,N;Ar	N,G,G;An$36,G,G;P$1,G;r	a6;C	g,Y;C	g,U;C	g,k;C	g,f;S	an;a6:W$1,G,N;C	K,X;C	g,f;C	g,k;C	g,U;C	g,Y;S	am;a7:C	g,K;S	a9;a8:
R(Q)
a9:A	K,(F)(H);S	a8;aa:P$8,J;AH	ak;ab:T	J,ai;D	K,G;c(F)(G),G;l	G,L,G;n$255,G,G;C	·_consts+1656(SB),N;I	G<<2,N,G;D	G,G;A(F)(G),G;D	L,L;l	L>>8,G,G;P$1,J;r	ac;C	G,L;S	ai;ac:I$1,K,L;D	L,L;c(F)(L),L;l	G,L,L;n$255,L,L;I	L<<2,N,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;P$2,J;r	ad;C	G,L;S	ai;ad:I$2,K,L;D	L,L;c(F)(L),L;l	G,L,L;n$255,L,L;I	L<<2,N,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;P$3,J;r	ae;C	G,L;S	ai;ae:I$3,K,L;D	L,L;c(F)(L),L;l	G,L,L;n$255,L,L;I	L<<2,N,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;P$4,J;r	af;C	G,L;S	ai;af:I$4,K,L;D	L,L;c(F)(L),L;l	G,L,L;n$255,L,L;I	L<<2,N,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;P$5,J;r	ag;C	G,L;S	ai;ag:I$5,K,L;D	L,L;c(F)(L),L;l	G,L,L;n$255,L,L;I	L<<2,N,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;P$6,J;r	ah;C	G,L;S	ai;ah:I$6,K,K;D	K,K;c(F)(K),K;l	G,K,K;n$255,K,K;I	K<<2,N,K;D	K,K;A(F)(K),K;D	G,J;l	J>>8,K,L;ai:Ay	L,K;S	a9;aj:C	G,L;ak:D	K,G;c(F)(G),G;l	G,L,G;n$255,G,G;D	L,L;I$1,K,N;D	N,N;c(F)(N),N;I$2,K,X;D	X,X;c(F)(X),X;I$3,K,f;D	f,f;c(F)(f),f;I$4,K,k;D	k,k;c(F)(k),k;C	·_consts+1656(SB),U;I	G<<2,U,G;D	G,G;A(F)(G),G;l	L>>8,G,G;l	G,N,L;n$255,L,L;I	L<<2,U,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;l	G,X,L;n$255,L,L;I	L<<2,U,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;l	G,f,L;n$255,L,L;I	L<<2,U,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;l	G,k,L;n$255,L,L;I	L<<2,U,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;I$5,K,L;D	L,L;c(F)(L),L;l	G,L,L;n$255,L,L;I	L<<2,U,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;I$6,K,L;D	L,L;c(F)(L),L;l	G,L,L;n$255,L,L;I	L<<2,U,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;I$7,K,L;D	L,L;c(F)(L),L;l	G,L,L;n$255,L,L;I	L<<2,U,L;D	L,L;A(F)(L),L;D	G,G;l	G>>8,L,G;I$8,K,K;W$8,J,J;P$7,J;AU	aj;C	G,L;S	ab;al:W$1,N,N;I$20,K,K;am:D	K,Z;A(F)(Z),Z;l	Z,L,L;u$22,L,$10,Z;n$1020,Z,Z;u$14,L,$18,d;n$1020,d,d;u$6,L,$26,j;n$1020,j,j;n$255,L,L;I$16,K,s;D	s,s;A(F)(s),s;l	f,s,f;u$22,f,$10,s;n$1020,s,s;u$14,f,$18,z;n$1020,z,z;u$6,f,$26,y;n$1020,y,y;n$255,f,f;I$12,K,AP;D	AP,AP;A(F)(AP),AP;l	k,AP,k;u$22,k,$10,AP;n$1020,AP,AP;u$14,k,$18,AL;n$1020,AL,AL;u$6,k,$26,AM;n$1020,AM,AM;w	·_consts+1680(SB),(AQ,AN);I	j,AQ,j;D	j,j;A(F)(j),j;I	L<<2,AN,L;D	L,L;A(F)(L),L;l	j,L,L;I	y,AQ,j;D	j,j;A(F)(j),j;I	f<<2,AN,f;D	f,f;A(F)(f),f;l	j,f,f;I	AM,AQ,j;D	j,j;A(F)(j),j;n$255,k,k;I	k<<2,AN,k;D	k,k;A(F)(k),k;l	j,k,k;I$8,K,j;D	j,j;A(F)(j),j;l	U,j,U;u$22,U,$10,j;n$1020,j,j;u$14,U,$18,y;n$1020,y,y;u$6,U,$26,AM;n$1020,AM,AM;I	AQ,AM,AM;D	AM,AM;A(F)(AM),AM;n$255,U,U;I	U<<2,AN,U;D	U,U;A(F)(U),U;l	AM,U,U;I$4,K,AM;D	AM,AM;A(F)(AM),AM;l	Y,AM,Y;u$22,Y,$10,AM;n$1020,AM,AM;w	·_consts+1664(SB),(Aa,AD);I	Z,Aa,Z;D	Z,Z;A(F)(Z),Z;I	d,AD,d;D	d,d;A(F)(d),d;l	d,L,L;l	Z,L,L;I	s,Aa,Z;D	Z,Z;A(F)(Z),Z;I	z,AD,d;D	d,d;A(F)(d),d;l	d,f,f;l	Z,f,f;I	AP,Aa,Z;D	Z,Z;A(F)(Z),Z;I	AL,AD,d;D	d,d;A(F)(d),d;l	d,k,k;l	Z,k,k;I	j,Aa,Z;D	Z,Z;A(F)(Z),Z;I	y,AD,d;D	d,d;A(F)(d),d;l	d,U,U;l	Z,U,U;I	AM,Aa,Z;D	Z,Z;A(F)(Z),Z;u$14,Y,$18,d;n$1020,d,d;I	d,AD,d;D	d,d;A(F)(d),d;u$6,Y,$26,j;n$1020,j,j;I	AQ,j,j;D	j,j;A(F)(j),j;n$255,Y,Y;I	Y<<2,AN,Y;D	Y,Y;A(F)(Y),Y;l	j,Y,Y;l	d,Y,Y;l	Z,Y,Y;P$1,N;r	al;AY$2,G,N;I	N<<2,N,N;I	N,X,N;W$20,N,K;an:I$16,K,N;D	N,N;A(F)(N),N;I$12,K,X;D	X,X;A(F)(X),X;I$8,K,Z;D	Z,Z;A(F)(Z),Z;I$4,K,d;D	d,d;A(F)(d),d;D	K,j;A(F)(j),j;l	j,L,j;n$255,j,s;D	j,j;C	·_consts+1656(SB),z;I	s<<2,z,s;D	s,s;A(F)(s),s;l	j>>8,s,j;n$255,j,s;I	s<<2,z,s;D	s,s;A(F)(s),s;D	j,j;l	j>>8,s,j;n$255,j,s;I	s<<2,z,s;D	s,s;A(F)(s),s;D	j,j;l	j>>8,s,j;n$255,j,s;I	s<<2,z,s;D	s,s;A(F)(s),s;l	s,Y,Y;l	Y,d,Y;D	j,d;l	d>>8,Y,Y;n$255,Y,d;I	d<<2,z,d;D	d,d;A(F)(d),d;D	Y,Y;l	Y>>8,d,Y;n$255,Y,d;I	d<<2,z,d;D	d,d;A(F)(d),d;D	Y,Y;l	Y>>8,d,Y;n$255,Y,d;I	d<<2,z,d;D	d,d;A(F)(d),d;D	Y,Y;l	Y>>8,d,Y;n$255,Y,d;I	d<<2,z,d;D	d,d;A(F)(d),d;l	d,U,U;l	U,Z,U;D	Y,Y;l	Y>>8,U,U;n$255,U,Y;I	Y<<2,z,Y;D	Y,Y;A(F)(Y),Y;D	U,U;l	U>>8,Y,U;n$255,U,Y;I	Y<<2,z,Y;D	Y,Y;A(F)(Y),Y;D	U,U;l	U>>8,Y,U;n$255,U,Y;I	Y<<2,z,Y;D	Y,Y;A(F)(Y),Y;D	U,U;l	U>>8,Y,U;n$255,U,Y;I	Y<<2,z,Y;D	Y,Y;A(F)(Y),Y;l	Y,k,k;l	k,X,X;D	U,k;l	k>>8,X,X;n$255,X,k;I	k<<2,z,k;D	k,k;A(F)(k),k;D	X,X;l	X>>8,k,X;n$255,X,k;I	k<<2,z,k;D	k,k;A(F)(k),k;D	X,X;l	X>>8,k,X;n$255,X,k;I	k<<2,z,k;D	k,k;A(F)(k),k;D	X,X;l	X>>8,k,X;n$255,X,k;I	k<<2,z,k;D	k,k;A(F)(k),k;l	k,f,f;l	f,N,N;D	X,X;l	X>>8,N,N;n$255,N,X;I	X<<2,z,X;D	X,X;A(F)(X),X;D	N,N;l	N>>8,X,N;n$255,N,X;I	X<<2,z,X;D	X,X;A(F)(X),X;D	N,N;l	N>>8,X,N;n$255,N,X;I	X<<2,z,X;D	X,X;A(F)(X),X;D	N,N;l	N>>8,X,N;n$255,N,X;I	X<<2,z,X;D	X,X;A(F)(X),X;D	N,N;I$20,K,K;C$-20,f;Aj	f,J,G,J;l	N>>8,X,L;S	aa

TEXT ·Fn25790(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a1;T	K,a1;C	32(F),L;D	K,N;A(L)(N),K;T	K,a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,68a;A	g,(L)(N);C$65535,J;C$-1,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn25791(SB)
C	m+0(FP),F
A	40(F),L;O	L,a0;A	68a,H;C	g,K;C$276,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	68a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn25824(SB)
C	m+0(FP),G
A	40(G),G;T	G,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn25795(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
As	H,F0;AA	·gcf64_4202a05f20000000(SB),F1;FDIVD	F0,F1,F0;AA$(0.5),F1;BD	F1,F0,F0;FRINTMD	F0,F0;AA	·gcf64_c1e0000000000000(SB),F1;Ah	F0,F1;AU	a3;Ah	F0,F0;AE	a0;C	g,H;S	a4;a0:Ah	F1,F0;AU	a1;C$-2147483648,H;S	a4;a1:AA	·gcf64_41e0000000000000(SB),F1;Ah	F0,F1;AU	a2;C$2147483647,H;S	a4;a2:BC	F0,H;S	a4;a3:C	g,H;a4:AA	·gcf64_41dfffffffc00000(SB),F1;Ah	F1,F0;AB	LS,H,g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn25830(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn25788(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a0;T	F,a2;A	F,68a;C	32(G),L;I$828,F,N;D	N,N;C$8192,X;A	X,(L)(N);I$216,F,N;D	N,N;C$32768,X;A	X,(L)(N);I$220,F,N;D	N,N;A(L)(N),X;AG$3145728,X,X;A	X,(L)(N);C	F,H;C	g,K;C	g,J;C	G,F;C F,8a;V(H,K),16a;A J,24a;M ·Fn25838(SB)
C	m+0(FP),G
A	40(G),G;T	G,a1;a0:C	g,F
A F,r0+24(FP)
R(Q)
a1:A	68a,F;a2:
A F,r0+24(FP)
R(Q)

TEXT ·Fn25838(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;T	H,a2;C	32(F),G;I$196,H,L;D	L,L;A	K,(G)(L);I$192,H,L;D	L,L;I$188,H,N;D	N,N;P$0,J;C$16658,X;AB	NE,J,X,J;A	J,(G)(L);A(G)(N),J;T	J,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	g,(G)(N);C$8908608,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn25808(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),G
A	l0+8(FP),H
a0:I$480,H,F;D	F,F;A	g,(G)(F);S	a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn25839(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a2;C	32(F),J;I$220,H,G;D	G,G;A(J)(G),L;Ac$6,L,a0;AG$16384,L,F;A	F,(J)(G);I$224,H,F;D	F,F;A(J)(F),H;AG$1024,H,H;A	H,(J)(F);S	a2;a0:
C	F,m+0(FP)
C$8702279,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn25815(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1
R(Q)
a1:
R(Q)
a2:
R(Q)

TEXT ·Fn25840(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a2;C	32(F),J;I$220,H,G;D	G,G;A(J)(G),L;Ac$6,L,a0;AG$16384,L,F;A	F,(J)(G);I$224,H,F;D	F,F;A(J)(F),H;C$33558528,K;AG	K,H,H;A	H,(J)(F);S	a2;a0:
C	F,m+0(FP)
C$8702279,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn25815(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1
R(Q)
a1:
R(Q)
a2:
R(Q)

TEXT ·Fn25841(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a2;C	32(F),J;I$220,H,G;D	G,G;A(J)(G),L;Ac$6,L,a0;AG$16384,L,F;A	F,(J)(G);I$224,H,F;D	F,F;A(J)(F),H;C$20480,K;AG	K,H,H;A	H,(J)(F);S	a2;a0:
C	F,m+0(FP)
C$8702279,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn25815(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1
R(Q)
a1:
R(Q)
a2:
R(Q)

TEXT ·Fn25925(SB),$96-12
E
C m+0(FP),F
q(F),AI;C$164,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;T	F,a0;A	F,76a
C	m+0(FP),G
C	32(G),L;C	L,80a;I$20,F,H;C	G,F;C	g,K;C$144,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F;I$80,F,G;D	G,G;C$2,L;C	80a,N;AV	L,(N)(G);I$76,F,G;D	G,G;C$131074,L;A	L,(N)(G);I$16,F,G;D	G,G;C$1,L;A	L,(N)(G);D	F,G;C	g,(N)(G);I$8,F,G;D	G,G;C	g,(N)(G);a0:
A F,r0+8(FP)
R(Q)

TEXT ·Fn25952(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),L;W$16,L,N;C	32(F),X;A	N,80(F);T	H,a0;D	H,N;c(X)(N),N;O	N,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	L,68a;W$4,L,L;D	L,L;A	J,(X)(L);C	J,G;C	K,J;C$256,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn37964(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a1;C	32(L),F
A	l0+8(FP),H
I$255,H,H;D	H,H;q	g,(F)(H);C	L,F;A	68a,L;a0:A	L,80(F)
R(Q)
a1:
R(Q)

TEXT ·Fn2607(SB),$112-32
E
C m+0(FP),F
AA l0+8(FP),F0
AA l1+16(FP),F1
A	80(F),K;A	K,88a;W$16,K,H;A	H,92a;AA	·gcf64_401921fb54442d18(SB),F2;Am	F0,F2,F2;AA	F2,J;u$32,J,$31,J;A	H,80(F);C$1072243195,G;P	G,J;AU	a1;C$1044816030,L;P	L,J;AH	a0;AA$(1.0),F1;S	a8;a0:AA	F2,F0;AA	g,F1;C F,8a;At(F0,F1),16a;M ·gcasmFwdFn37863(SB);AA 32a,F0
C	m+0(FP),F
A	92a,H;A	88a,K;C$1072243195,G;AA	F0,F1
AA	l0+8(FP),F0
S	a8;a1:C$2146435072,L;P	L,J;AW	a2;FSUBD	F2,F2,F2;S	a7;a2:AA	F2,F0;C F,8a;AA F0,16a;A H,24a;M ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),K
C	32(K),J;A	88a,G;W$8,G,L;D	L,L;A	92a,N;D	N,X;n$3,F,f;AA(J)(L),F1;AA(J)(X),F0;P$1,f;AE	a5;P$2,f;AE	a4;P$3,f;r	a3;C	K,F;C$1,H;C F,8a;At(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);AA 40a,F0;S	a6;a3:C	K,F;C F,8a;At(F0,F1),16a;M ·gcasmFwdFn37863(SB);AA 32a,F0;S	a6;a4:C	K,F;C F,8a;At(F0,F1),16a;M ·gcasmFwdFn37863(SB);AA 32a,F0;AA	F0,H;l$-9223372036854775808,H,H;AA	H,F0;S	a6;a5:C	K,F;C$1,H;C F,8a;At(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);AA 40a,F0;AA	F0,K;l$-9223372036854775808,K,K;AA	K,F0;a6:
C	m+0(FP),F
A	92a,H;A	88a,K;C$1072243195,G;AA	F0,F2
AA	l0+8(FP),F0
a7:AA	F2,F1;a8:AA	F1,96a;AA	·gcf64_400921fb54442d18(SB),F2;Am	F0,F2,F0;AA	F0,J;u$32,J,$31,J;A	H,80(F);P	G,J;AU	aa;C$1044816030,H;P	H,J;AH	a9;AA$(1.0),F0;S	ah;a9:AA	g,F1;C F,8a;At(F0,F1),16a;M ·gcasmFwdFn37863(SB);AA 32a,F0
C	m+0(FP),F
A	88a,K;AA	96a,F1;S	ah;aa:C$2146435072,G;P	G,J;AW	ab;FSUBD	F0,F0,F2;S	ag;ab:C F,8a;AA F0,16a;A H,24a;M ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),K
C	32(K),J;A	88a,G;W$8,G,L;D	L,L;A	92a,N;D	N,N;n$3,F,X;AA(J)(L),F1;AA(J)(N),F0;P$1,X;AE	ae;P$2,X;AE	ad;P$3,X;r	ac;C	K,F;C$1,H;C F,8a;At(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);AA 40a,F0;S	af;ac:C	K,F;C F,8a;At(F0,F1),16a;M ·gcasmFwdFn37863(SB);AA 32a,F0;S	af;ad:C	K,F;C F,8a;At(F0,F1),16a;M ·gcasmFwdFn37863(SB);AA 32a,F0;AA	F0,H;l$-9223372036854775808,H,H;AA	H,F0;S	af;ae:C	K,F;C$1,H;C F,8a;At(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);AA 40a,F0;AA	F0,K;l$-9223372036854775808,K,K;AA	K,F0;af:
C	m+0(FP),F
A	88a,K;AA	96a,F1;AA	F0,F2;ag:AA	F2,F0;ah:A	K,80(F);AA	·gcf64_3fb47ae140000000(SB),F2;Am	F2,F1,F1;AA$(0.5),F2;Am	F2,F0,F2;AA	·gcf64_3fdae147a0000000(SB),F3;BD	F2,F3,F2;BD	F2,F1,F0
AA F0,r0+24(FP)
R(Q)

TEXT ·Fn26084(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$4,H,J;D	J,J;C	J,48a;A(K)(J),G;D	G,L;A(K)(L),L;T	L,a0;I$4,G,H;C F,8a;A H,16a;M ·gcasmFwdFn26094(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K;C	48a,J;A(K)(J),G;a0:I$40,G,L;D	L,L;A(K)(L),K;T	K,a1;I$44,G,H;C F,8a;A H,16a;M ·gcasmFwdFn26094(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K;C	48a,J;A(K)(J),G;a1:C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
R(Q)
a2:
R(Q)

TEXT ·Fn26098(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;A	80(F),N;A	N,68a;W$16,N,X;A	X,80(F);W$4,N,N;D	N,N;A	G,(L)(N);C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn26097(SB)
C	m+0(FP),F
A	40(F),L;O	L,a0;C	32(F),J
A	l0+8(FP),G
I$208,G,L;D	L,L;A(J)(L),L;T	L,a1;D	G,L;A(J)(L),K;I$212,G,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn14365(SB)
C	m+0(FP),J
A	40(J),J;O	J,a0;M Hp18(SB);S	a2;a0:
R(Q)
a1:A	68a,H;A	H,80(F)
R(Q)
a2:S	a2

TEXT ·Fn26110(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$8,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,76a;O	F,a0
C	m+0(FP),G
S	a1;a0:
C	m+0(FP),G
C	32(G),L;W$4,F,N;D	N,N;c(L)(N),L;Ad$3,L;AE	a1;C	F,H;C	g,K;C$8,J;C	G,F;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F
C	m+0(FP),G
a1:T	F,a6
A	l0+8(FP),H
T	H,a5;AG$4,H,K;Aq$2,H,$32,J;P$65536,K;AW	a2;u$30,H,$2,K;P$0,K;C$-1,K;AB	NE,K,J,J;a2:A	J,72a;C	G,F;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;T	F,a3;W$4,F,G;D	G,G;c(J)(G),G;Ad$3,G;AE	a3;A	72a,H;T	H,a3;A	F,68a;C	J,80a;C	H,J;C	F,H;C	K,F;C	g,K;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	68a,F
C	m+0(FP),K
C	80a,J;a3:A	76a,H;I$4,H,G;D	G,G;A	F,(J)(G);O	F,a4;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);C	g,F
A F,r0+16(FP)
R(Q)
a4:D	H,K
A	l0+8(FP),G
A	G,(J)(K);S	a7;a5:C	F,H;S	a7;a6:C	g,H;a7:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn26210(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,K;A(J)(K),G;T	G,a0;C	K,48a;W$4,G,K;D	K,K;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
C	48a,K;a0:A	g,(J)(K);C	g,K;S	a2;a1:A	g,(J)(G);I$4,K,K;a2:P$12,K;AE	a3;I	H,K,G;D	G,G;A(J)(G),L;T	L,a1;C	G,48a;A	K,44a;W$4,L,K;D	K,K;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
A	44a,K;C	48a,G;S	a1;a3:
R(Q)

TEXT ·Fn26218(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;Aw	a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;W$32,J,J;A	J,80(F);I$520,H,J;D	J,J;A(G)(J),J;T	J,a0;w	56(F),(G,L);AC	L,J;AH	ad;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),G;AC	G,J;r	ac;C(t),K;I$468,H,H;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),G
A	l0+8(FP),H
a0:C	·_consts+1696(SB),K;I	H,K,K;D	K,K;A(G)(K),K;C$15912,J;I	J,H,J;A	J,52a;P$0,K;AB	GT,K,g,K;A	K,64a;C	g,L;S	a5;a1:
R(Q)
a2:M Hp18(SB);a3:AK$0;S	a3;a4:I$1,L,L;C	N,K;C	X,J;a5:C	·_consts+1704(SB),N;I	H,N,N;D	N,N;A(G)(N),N;P	N,L;AT	ab;A	L,76a;C	K,N;C	J,X;S	a7;a6:A	K,56a;C	f,80a;A	J,68a;I	L<<2,k,K;D	K,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn26114(SB)
C	m+0(FP),F
C	32(F),G;C	80a,K;A(G)(K),K;A	76a,L;I	L<<2,K,K;D	K,K;A	g,(G)(K);A	68a,K;I$4,K,J;A	56a,K;W$1,K,K
A	l0+8(FP),H
A	64a,N;A	52a,X;a7:T	K,a8;D	J,f;A(G)(f),k;O	k,a6;a8:C	·_consts+1712(SB),K;I	H,K,K;D	K,K;A(G)(K),K;T	K,a9;I	L<<2,K,K;D	K,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn26114(SB)
C	m+0(FP),F
C	32(F),G;C	·_consts+1712(SB),K
A	l0+8(FP),J
I	J,K,K;D	K,K;A(G)(K),K;A	76a,L;I	L<<2,K,K;D	K,K;A	g,(G)(K);C	J,H;A	64a,N;A	52a,X;a9:C	·_consts+1720(SB),K;I	H,K,K;D	K,K;A(G)(K),K;T	K,a4;I	L<<2,K,K;D	K,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn26114(SB)
C	m+0(FP),F
C	32(F),G;C	·_consts+1720(SB),K
A	l0+8(FP),J
I	J,K,K;D	K,K;A(G)(K),K;A	76a,L;I	L<<2,K,K;D	K,K;A	g,(G)(K);C	J,H;A	64a,N;A	52a,X;S	a4;aa:A	K,60a;A	J,72a;D	J,K;C	K,80a;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn26114(SB)
C	m+0(FP),F
C	32(F),G;C	80a,K;A	g,(G)(K);A	72a,K;I$4,K,J;A	60a,K;W$1,K,K
A	l0+8(FP),H
ab:O	K,aa;C	·_consts+1712(SB),K;I	H,K,K;D	K,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn26114(SB)
C	m+0(FP),F
C	32(F),K;C	·_consts+1712(SB),J
A	l0+8(FP),G
I	G,J,J;D	J,J;A	g,(K)(J);C	·_consts+1720(SB),J;I	G,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn26114(SB)
C	m+0(FP),K
C	32(K),J;C	·_consts+1704(SB),G
A	l0+8(FP),L
I	L,G,G;D	G,G;C	g,(J)(G);C	·_consts+1720(SB),G;I	L,G,G;D	G,G;C	g,(J)(G);A	80(K),J;I$32,J,J;A	J,80(K)
R(Q)
ac:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);ad:M	Tbnd(SB);AK$0

TEXT ·Fn2627(SB),$112-32
E
C m+0(FP),F
AA l0+8(FP),F0
AA l1+16(FP),F1
q(F),AI;AA	F0,K;n$9223372036854775807,K,K;AA	K,F2;AA$(1.0),F3;Ah	F3,F2;AU	a9
C	F,m+0(FP)
A	80(F),K;A	K,96a;W$16,K,H;AA	·gcf64_400921fb54442d18(SB),F2;Am	F0,F2,F0;AA	F0,J;u$32,J,$31,J;A	H,80(F);C$1072243195,G;P	G,J;AU	a1;C$1044816030,H;P	H,J;AH	a0;AA$(1.0),F0;S	a8;a0:AA	g,F1;C F,8a;At(F0,F1),16a;M ·gcasmFwdFn37863(SB);AA 32a,F0
C	m+0(FP),F
A	96a,K;AA$(1.0),F3;S	a8;a1:C$2146435072,G;P	G,J;AW	a2;FSUBD	F0,F0,F1;S	a7;a2:A	H,100a;C F,8a;AA F0,16a;A H,24a;M ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),K
C	32(K),J;A	96a,G;W$8,G,L;D	L,L;A	100a,N;D	N,N;n$3,F,X;AA(J)(L),F1;AA(J)(N),F0;P$1,X;AE	a5;P$2,X;AE	a4;P$3,X;r	a3;C	K,F;C$1,H;C F,8a;At(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);AA 40a,F0;S	a6;a3:C	K,F;C F,8a;At(F0,F1),16a;M ·gcasmFwdFn37863(SB);AA 32a,F0;S	a6;a4:C	K,F;C F,8a;At(F0,F1),16a;M ·gcasmFwdFn37863(SB);AA 32a,F0;AA	F0,H;l$-9223372036854775808,H,H;AA	H,F0;S	a6;a5:C	K,F;C$1,H;C F,8a;At(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);AA 40a,F0;AA	F0,K;l$-9223372036854775808,K,K;AA	K,F0;a6:
C	m+0(FP),F
A	96a,K;AA$(1.0),F3;AA	F0,F1;a7:AA	F1,F0;a8:A	K,80(F);BD	F3,F0,F1;AA$(0.5),F2;Am	F1,F2,F1;S	aa;a9:AA	g,F1;aa:AA	F1,F0
AA F0,r0+24(FP)
R(Q)

TEXT ·Fn2632(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$32,H,J;D	J,J;A(K)(J),K;A	K,44a;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K;A	44a,H;D	H,J;A(K)(J),G;T	G,a0;I$20,H,L;D	L,L;A(K)(L),L;T	L,a0;C	J,48a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K;C	48a,J;A	g,(K)(J);A	44a,H;a0:I$4,H,J;D	J,J;C	g,(K)(J);C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;T	K,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn26368(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),F;AZ$0,K,a0;C	·_consts+1728(SB),K;I	H,K,K;D	K,K;A(F)(K),K;T	K,a0;D	G,K;A(F)(K),G;I$1,G,G;A	G,(F)(K);a0:AZ$0,J,a1;C	·_consts+1736(SB),K;I	H,K,H;D	H,H;A(F)(H),H;T	H,a1;D	L,H;A(F)(H),K;I$1,K,K;A	K,(F)(H);a1:
R(Q)

TEXT ·Fn26441(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;C	g,J;S	a1;a0:I	J,G,L;D	L,L;c(F)(L),L;C$72340172838076673,N;Ar	N,L,L;I$8,H,X;D	X,X;C	L,(F)(X);D	H,X;C	L,(F)(X);I	H,K,H;I$1,J,J;a1:P$16,J;r	a0
R(Q)

TEXT ·Fn26453(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;C	g,J;S	a1;a0:I	J,G,L;D	L,L;c(F)(L),L;C$72340172838076673,N;Ar	N,L,L;I$8,H,X;D	X,X;C	L,(F)(X);D	H,X;C	L,(F)(X);I	H,K,H;I$1,J,J;a1:P$8,J;r	a0
R(Q)

TEXT ·Fn26454(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;C	g,J;S	a1;a0:I	J,G,L;D	L,L;c(F)(L),L;C$72340172838076673,N;Ar	N,L,L;I$8,H,X;D	X,X;C	L,(F)(X);D	H,X;C	L,(F)(X);I	H,K,H;I$1,J,J;a1:P$32,J;r	a0
R(Q)

TEXT ·Fn26459(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;C	g,J;S	a1;a0:I	J,G,L;D	L,L;c(F)(L),L;C$72340172838076673,N;Ar	N,L,L;I$8,H,X;D	X,X;C	L,(F)(X);D	H,X;C	L,(F)(X);I	H,K,H;I$1,J,J;a1:P$4,J;r	a0
R(Q)

TEXT ·Fn2646(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a7;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$8,K,J;D	J,J;A(G)(J),G;w	56(F),(L,N);AC	N,G;AH	a6;I	G<<4,L,G;w(G),(G,t);C	Ty8(SB),L;AC	L,G;r	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	J,32a;C(t),J;u$8,H,$8,G;C	K,H;C	G,K;M(J)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;C	32a,G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty8(SB),H;AC	H,J;r	a3;C(t),J
A	l0+8(FP),G
n$255,G,K
A	l1+12(FP),H
M(J)
C	m+0(FP),J
A	40(J),G;T	G,a2;a1:
R(Q)
a2:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a3:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AK$0;S	a7

TEXT ·Fn2651(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,G;A(J)(G),J;w	56(F),(L,N);AC	N,J;AH	a9;I	J<<4,L,J;w(J),(J,t);C	Ty5(SB),L;AC	L,J;r	a8
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	G,48a;C(t),J;C	K,H;M(J)
C	m+0(FP),K
A	40(K),J;O	J,a1;AR$1,F;r	a0;C	g,F;S	a5;a0:C	32(K),J;C	48a,G;A(J)(G),J;w	56(K),(G,L);AC	L,J;AH	a7;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),H;AC	H,J;r	a6;A	F,44a;C(t),J;C	K,F
A	l1+12(FP),H
M(J)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:AR$1,F;r	a3;C	g,F;S	a5;a3:
A	l0+8(FP),H
O	H,a4;C$1,F;S	a5;a4:C	32(K),K;A	44a,J;AG	F<<8,J,J;D	H,H;AV	J,(K)(H);C$1,F;a5:
A F,r0+16(FP)
R(Q)
a6:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:C	J,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a9:M	Tbnd(SB);AK$0

TEXT ·Fn26641(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;C$16,J;S	a1;a0:I$8,H,G;D	G,G;C$-9187201950435737472,L;C	L,(F)(G);D	H,G;C	L,(F)(G);I	H,K,H;W$1,J,J;a1:O	J,a0
R(Q)

TEXT ·Fn26653(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;C$8,J;S	a1;a0:I$8,H,G;D	G,G;C$-9187201950435737472,L;C	L,(F)(G);D	H,G;C	L,(F)(G);I	H,K,H;W$1,J,J;a1:O	J,a0
R(Q)

TEXT ·Fn26654(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;C$32,J;S	a1;a0:I$8,H,G;D	G,G;C$-9187201950435737472,L;C	L,(F)(G);D	H,G;C	L,(F)(G);I	H,K,H;W$1,J,J;a1:O	J,a0
R(Q)

TEXT ·Fn26659(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;C$4,J;S	a1;a0:I$8,H,G;D	G,G;C$-9187201950435737472,L;C	L,(F)(G);D	H,G;C	L,(F)(G);I	H,K,H;W$1,J,J;a1:O	J,a0
R(Q)

TEXT ·Fn26662(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;C$64,J;S	a1;a0:I$8,H,G;D	G,G;C$-9187201950435737472,L;C	L,(F)(G);D	H,G;C	L,(F)(G);I	H,K,H;W$1,J,J;a1:O	J,a0
R(Q)

TEXT ·Fn2673(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
AA l1+16(FP),F0
AA l2+24(FP),F1
C	32(F),K;I$8,H,J;D	J,J;C	g,(K)(J);D	H,J;C$4607182418800017408,G;C	G,(K)(J);I$16,H,J;D	J,J;C	g,(K)(J);I$40,H,J;D	J,J;AA	F1,(K)(J);I$32,H,J;D	J,J;AA	F0,(K)(J);I$24,H,H;D	H,H;C	G,(K)(H);C$1,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn26778(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
W$91,H,K;C	32(F),J;P$88,K;Ag	a2;W$181,H,K;P$88,K;AU	a0;C$270,K;W	H,K,H;C	·_consts+1752(SB),K;I	H<<1,K,H;D	H,H;AV(J)(H),H;S	a1;a0:C$1,H;a1:C	H,F
A F,r0+16(FP)
R(Q)
a2:C	·_consts+1744(SB),K;I	H<<1,K,H;D	H,H;AV(J)(H),F
A F,r0+16(FP)
R(Q)

TEXT ·Fn26790(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;W$1,K,J;n$255,J,J;P$7,J;Ag	a0;C	g,H;S	a2;a0:C	32(F),J;I	K<<2,H,K;I$216,K,K;D	K,K;A(J)(K),K;AR$1,K;r	a1;C	g,H;S	a2;a1:I	K<<2,H,H;I$396,H,H;D	H,H;A(J)(H),H;a2:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn26813(SB),$176-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),X;C	g,N;S	a1;a0:A	N,164a;D	G,f;c(X)(f),f;D	J,k;c(X)(k),k;W	K<<1,H,U;I	U,N,U;A	U,148a;D	U,U;c(X)(U),J;W	K,H,U;I	U,N,U;A	U,144a;D	U,U;c(X)(U),G;I	H,N,U;A	U,140a;D	U,U;c(X)(U),L;I	H,K,U;I	U,N,U;A	U,136a;D	U,U;c(X)(U),N;C	f,H;C	k,K;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26810(SB);A 40a,F
C	m+0(FP),X
C	32(X),f
A	l4+24(FP),k
D	k,k;c(f)(k),K;C	F,H;A	148a,J;A	144a,G;A	140a,L;A	136a,N;C	X,F;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26811(SB)
C	m+0(FP),F
C	32(F),X;A	164a,f;I$1,f,N
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	l4+24(FP),L
a1:P$4,N;r	a0;C	g,N;S	a3;a2:A	N,160a;D	G,f;c(X)(f),f;D	J,k;c(X)(k),k;W	K<<1,H,U;I	U,N,U;I$4,U,U;A	U,132a;D	U,U;c(X)(U),J;W	K,H,U;I	U,N,U;I$4,U,U;A	U,128a;D	U,U;c(X)(U),G;I	H,N,U;I$4,U,U;A	U,124a;D	U,U;c(X)(U),L;I	H,K,U;I	U,N,U;I$4,U,U;A	U,120a;D	U,U;c(X)(U),N;C	f,H;C	k,K;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26810(SB);A 40a,F
C	m+0(FP),X
C	32(X),f
A	l4+24(FP),k
D	k,k;c(f)(k),K;C	F,H;A	132a,J;A	128a,G;A	124a,L;A	120a,N;C	X,F;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26811(SB)
C	m+0(FP),F
C	32(F),X;A	160a,f;I$1,f,N
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	l4+24(FP),L
a3:P$4,N;r	a2;C	g,N;S	a5;a4:A	N,156a;D	G,f;c(X)(f),f;D	J,k;c(X)(k),k;W	K<<1,H,U;I	U,N,U;I$8,U,U;A	U,116a;D	U,U;c(X)(U),J;W	K,H,U;I	U,N,U;I$8,U,U;A	U,112a;D	U,U;c(X)(U),G;I	H,N,U;I$8,U,U;A	U,108a;D	U,U;c(X)(U),L;I	H,K,U;I	U,N,U;I$8,U,U;A	U,104a;D	U,U;c(X)(U),N;C	f,H;C	k,K;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26810(SB);A 40a,F
C	m+0(FP),X
C	32(X),f
A	l4+24(FP),k
D	k,k;c(f)(k),K;C	F,H;A	116a,J;A	112a,G;A	108a,L;A	104a,N;C	X,F;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26811(SB)
C	m+0(FP),F
C	32(F),X;A	156a,f;I$1,f,N
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	l4+24(FP),L
a5:P$4,N;r	a4;C	g,N;S	a7;a6:A	N,152a;D	G,f;c(X)(f),f;D	J,k;c(X)(k),k;W	K<<1,H,U;I	U,N,U;I$12,U,U;A	U,100a;D	U,U;c(X)(U),J;W	K,H,U;I	U,N,U;I$12,U,U;A	U,96a;D	U,U;c(X)(U),G;I	H,N,U;I$12,U,U;A	U,92a;D	U,U;c(X)(U),L;I	H,K,U;I	U,N,U;I$12,U,U;A	U,88a;D	U,U;c(X)(U),N;C	f,H;C	k,K;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26810(SB);A 40a,F
C	m+0(FP),X
C	32(X),f
A	l4+24(FP),k
D	k,k;c(f)(k),K;C	F,H;A	100a,J;A	96a,G;A	92a,L;A	88a,N;C	X,F;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26811(SB)
C	m+0(FP),F
C	32(F),X;A	152a,f;I$1,f,N
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	l4+24(FP),L
a7:P$4,N;r	a6
R(Q)

TEXT ·Fn26822(SB),$272-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),k;C	g,N;S	a1;a0:A	N,168a;D	G,U;c(k)(U),U;D	J,Y;c(k)(Y),Y;W	K<<2,K,Z;I	Z,H,Z;I	Z,N,Z;A	Z,152a;D	Z,d;c(k)(d),J;A	J,136a;I	K,Z,Z;D	Z,d;c(k)(d),G;A	G,132a;I	K,Z,Z;D	Z,d;c(k)(d),L;A	L,128a;I	K,Z,Z;D	Z,d;c(k)(d),N;A	N,124a;I	K,Z,Z;D	Z,d;c(k)(d),X;A	X,120a;I	K,Z,Z;A	Z,116a;D	Z,Z;c(k)(Z),f;A	f,112a;C	U,H;C	Y,K;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;M ·gcasmFwdFn26818(SB);A 48a,F;A	F,172a
C	m+0(FP),F
C	32(F),k
A	l4+24(FP),U
D	U,U;c(k)(U),k;q	k,111a;A	136a,H;A	132a,K;A	128a,J;A	124a,G;A	120a,L;A	112a,N;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26819(SB);A 40a,F;c	111a,K;A	116a,k
A	l1+12(FP),U
W	U<<2,k,L;I	U,L,N;I	U,N,X;I	U,X,f;I	U,f,k;A	172a,H;C	F,J;A	152a,G
C	m+0(FP),F
C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;A k,48a;M ·gcasmFwdFn26820(SB)
C	m+0(FP),F
C	32(F),k;A	168a,U;I$1,U,N
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	l4+24(FP),L
a1:P$4,N;r	a0;C	g,N;S	a3;a2:A	N,164a;D	G,U;c(k)(U),U;D	J,Y;c(k)(Y),Y;W	K<<2,K,Z;I	Z,H,Z;I	Z,N,Z;I$4,Z,d;A	d,148a;D	d,d;c(k)(d),J;A	J,256a;I	K,Z,Z;I$4,Z,d;D	d,d;c(k)(d),G;A	G,252a;I	K,Z,Z;I$4,Z,d;D	d,d;c(k)(d),L;A	L,248a;I	K,Z,Z;I$4,Z,d;D	d,d;c(k)(d),N;A	N,244a;I	K,Z,Z;I$4,Z,d;D	d,d;c(k)(d),X;A	X,240a;I	K,Z,Z;A	Z,260a;I$4,Z,Z;D	Z,Z;c(k)(Z),f;A	f,236a;C	U,H;C	Y,K;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;M ·gcasmFwdFn26818(SB);A 48a,F;A	F,216a
C	m+0(FP),F
C	32(F),k
A	l4+24(FP),U
D	U,U;c(k)(U),k;q	k,111a;A	256a,H;A	252a,K;A	248a,J;A	244a,G;A	240a,L;A	236a,N;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26819(SB);A 40a,F;c	111a,K;A	260a,k
A	l1+12(FP),U
W	U<<2,k,k;I$4,k,L;I	U,k,k;I$4,k,N;I	U,k,k;I$4,k,X;I	U,k,k;I$4,k,f;I	U,k,k;I$4,k,k;A	216a,H;C	F,J;A	148a,G
C	m+0(FP),F
C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;A k,48a;M ·gcasmFwdFn26820(SB)
C	m+0(FP),F
C	32(F),k;A	164a,U;I$1,U,N
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	l4+24(FP),L
a3:P$4,N;r	a2;C	g,N;S	a5;a4:A	N,160a;D	G,U;c(k)(U),U;D	J,Y;c(k)(Y),Y;W	K<<2,K,Z;I	Z,H,Z;I	Z,N,Z;I$8,Z,d;A	d,144a;D	d,d;c(k)(d),J;A	J,232a;I	K,Z,Z;I$8,Z,d;D	d,d;c(k)(d),G;A	G,228a;I	K,Z,Z;I$8,Z,d;D	d,d;c(k)(d),L;A	L,224a;I	K,Z,Z;I$8,Z,d;D	d,d;c(k)(d),N;A	N,220a;I	K,Z,Z;I$8,Z,d;D	d,d;c(k)(d),X;A	X,204a;I	K,Z,Z;A	Z,260a;I$8,Z,Z;D	Z,Z;c(k)(Z),f;A	f,200a;C	U,H;C	Y,K;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;M ·gcasmFwdFn26818(SB);A 48a,F;A	F,212a
C	m+0(FP),F
C	32(F),k
A	l4+24(FP),U
D	U,U;c(k)(U),k;q	k,111a;A	232a,H;A	228a,K;A	224a,J;A	220a,G;A	204a,L;A	200a,N;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26819(SB);A 40a,F;c	111a,K;A	260a,k
A	l1+12(FP),U
W	U<<2,k,k;I$8,k,L;I	U,k,k;I$8,k,N;I	U,k,k;I$8,k,X;I	U,k,k;I$8,k,f;I	U,k,k;I$8,k,k;A	212a,H;C	F,J;A	144a,G
C	m+0(FP),F
C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;A k,48a;M ·gcasmFwdFn26820(SB)
C	m+0(FP),F
C	32(F),k;A	160a,U;I$1,U,N
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	l4+24(FP),L
a5:P$4,N;r	a4;C	g,N;S	a7;a6:A	N,156a;D	G,U;c(k)(U),U;D	J,Y;c(k)(Y),Y;W	K<<2,K,Z;I	Z,H,Z;I	Z,N,Z;I$12,Z,d;A	d,140a;D	d,d;c(k)(d),J;A	J,196a;I	K,Z,Z;I$12,Z,d;D	d,d;c(k)(d),G;A	G,192a;I	K,Z,Z;I$12,Z,d;D	d,d;c(k)(d),L;A	L,188a;I	K,Z,Z;I$12,Z,d;D	d,d;c(k)(d),N;A	N,184a;I	K,Z,Z;I$12,Z,d;D	d,d;c(k)(d),X;A	X,180a;I	K,Z,Z;A	Z,260a;I$12,Z,Z;D	Z,Z;c(k)(Z),f;A	f,176a;C	U,H;C	Y,K;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;M ·gcasmFwdFn26818(SB);A 48a,F;A	F,208a
C	m+0(FP),F
C	32(F),k
A	l4+24(FP),U
D	U,U;c(k)(U),k;q	k,111a;A	196a,H;A	192a,K;A	188a,J;A	184a,G;A	180a,L;A	176a,N;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn26819(SB);A 40a,F;c	111a,K;A	260a,k
A	l1+12(FP),U
W	U<<2,k,k;I$12,k,L;I	U,k,k;I$12,k,N;I	U,k,k;I$12,k,X;I	U,k,k;I$12,k,f;I	U,k,k;I$12,k,k;A	208a,H;C	F,J;A	140a,G
C	m+0(FP),F
C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;V(X,f),40a;A k,48a;M ·gcasmFwdFn26820(SB)
C	m+0(FP),F
C	32(F),k;A	156a,U;I$1,U,N
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
A	l4+24(FP),L
a7:P$4,N;r	a6
R(Q)

TEXT ·Fn2686(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
P$0,H;Af	a0;C$9722731,H;S	a3;a0:P$0,K;Af	a1;C$9722731,H;S	a3;a1:C$2147483647,G;UDIVW	K,G,G;P	G,H;AU	a2;C	g,F;S	a4;a2:C$9722834,H;a3:
C	F,m+0(FP)
C	H,K;C	g,J;C$4,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn2709(SB)
C	m+0(FP),G
A	40(G),G;O	G,a5;C$1,F;a4:
A F,r0+16(FP)
R(Q)
a5:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn26893(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a1
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;I$20,H,L;D	L,L;A(G)(L),L;T	L,a0;W$4,L,K;D	K,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
a0:C	g,K;S	a3;a1:
R(Q)
a2:I$4,K,K;a3:P$12,K;AE	a4;I	H,K,L;D	L,L;A(G)(L),L;T	L,a2;A	K,68a;W$4,L,K;D	K,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
A	68a,K;S	a2;a4:I$28,H,L;D	L,L;A(G)(L),L;T	L,a5;W$4,L,K;D	K,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	l0+8(FP),H
a5:C	g,K;C$44,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);S	a1

TEXT ·Fn26927(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;O	K,a0;C$8,H;S	a3;a0:O	J,a1;C$8,H;S	a3;a1:C	32(F),L;C	·_consts+1760(SB),N;I	H,N,N;D	N,N;A(L)(N),N;O	N,a2;C	·_consts+1768(SB),X;I	H,X,X;D	X,X;A	J,(L)(X);C	·_consts+1776(SB),J;I	H,J,J;D	J,J;A	K,(L)(J);C	·_consts+1784(SB),K;I	H,K,H;D	H,H;A	G,(L)(H);a2:P$0,N;AJ	NE,H;a3:C	H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn26953(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,K;A(J)(K),K;T	K,a1;C	·_consts+1760(SB),G;I	H,G,H;D	H,H;A(J)(H),H;O	H,a0;C$1,F
A F,r0+16(FP)
R(Q)
a0:I$16,H,H;D	H,H;A(J)(H),H;D	H,H;A(J)(H),H;C	·_consts+1792(SB),G;I	H,G,G;D	G,G;A(J)(G),G;D	K,L;A	G,(J)(L);C	·_consts+1800(SB),G;I	H,G,H;D	H,H;A(J)(H),H;I$4,K,K;D	K,K;A	H,(J)(K);C	g,F
A F,r0+16(FP)
R(Q)
a1:C$8,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn26954(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,K;A(J)(K),K;T	K,a1;C	·_consts+1760(SB),G;I	H,G,H;D	H,H;A(J)(H),H;O	H,a0;C$1,F
A F,r0+16(FP)
R(Q)
a0:I$16,H,H;D	H,H;A(J)(H),H;D	H,H;A(J)(H),H;C	·_consts+1808(SB),G;I	H,G,G;D	G,G;A(J)(G),G;D	K,L;A	G,(J)(L);C	·_consts+1816(SB),G;I	H,G,H;D	H,H;A(J)(H),H;I$4,K,K;D	K,K;A	H,(J)(K);C	g,F
A F,r0+16(FP)
R(Q)
a1:C$8,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn26958(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,K;A(J)(K),K;T	K,a1;C	·_consts+1760(SB),G;I	H,G,H;D	H,H;A(J)(H),H;O	H,a0;C$1,F
A F,r0+16(FP)
R(Q)
a0:I$16,H,H;D	H,H;A(J)(H),H;D	H,H;A(J)(H),H;C	·_consts+1824(SB),G;I	H,G,G;D	G,G;A(J)(G),G;D	K,L;A	G,(J)(L);C	·_consts+1832(SB),G;I	H,G,H;D	H,H;C(J)(H),H;I$4,K,K;D	K,K;ROR$32,H,H;C	H,(J)(K);C	g,F
A F,r0+16(FP)
R(Q)
a1:C$8,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn26965(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,K;A(J)(K),K;T	K,a1;C	·_consts+1760(SB),G;I	H,G,H;D	H,H;A(J)(H),H;O	H,a0;C$1,F
A F,r0+16(FP)
R(Q)
a0:I$16,H,H;D	H,H;A(J)(H),H;D	H,H;A(J)(H),H;C	·_consts+1840(SB),G;I	H,G,G;D	G,G;c(J)(G),G;D	K,L;A	G,(J)(L);C	·_consts+1848(SB),G;I	H,G,H;D	H,H;c(J)(H),H;I$4,K,K;D	K,K;A	H,(J)(K);C	g,F
A F,r0+16(FP)
R(Q)
a1:C$8,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn26973(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,K;A(J)(K),K;SMULL	H,K,H;AY$3,K,K;W$131072,K,K;A	K,K;I	K,H,H;AZ$63,H,a0;C$128,K;W	H,K,H;C	g,K;W	H>>8,K,H;S	a1;a0:I$128,H,K;An$8,K,H;a1:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn26974(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,K,K;D	K,K;A(J)(K),K;SMULL	H,K,H;AY$3,K,K;W$131072,K,K;A	K,K;I	K,H,H;AZ$63,H,a0;C$128,K;W	H,K,H;C	g,K;W	H>>8,K,H;S	a1;a0:I$128,H,K;An$8,K,H;a1:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn27000(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;D	G,N;A(L)(N),N;I	N,J,J;D	H,N;A(L)(N),N;P	J,N;Ak	a0;C	g,H;S	a3;a0:I$4,G,G;D	G,G;A(L)(G),G;I	G,K,K;I$8,H,G;D	G,G;A(L)(G),G;P	K,G;Ak	a1;C	g,H;S	a3;a1:I$4,H,G;D	G,G;A(L)(G),G;P	J,G;Af	a2;C	g,H;S	a3;a2:I$12,H,H;D	H,H;A(L)(H),H;P	K,H;AJ	GT,H;a3:C	H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn27009(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;C	·_consts+1856(SB),J;I	J,H,J;D	J,J;q	g,(F)(J);C$6861,J;I	J,H,H;P$2,K;C$2,K;C$4,J;AB	LT,K,J,K;S	a1;a0:D	H,J;q	g,(F)(J);I$1,H,H;W$1,K,K;a1:O	K,a0
R(Q)

TEXT ·Fn27037(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$16,H,J;D	J,J;A(K)(J),G;I$20,H,L;D	L,L;v(K)(L),N;n$65280,N,X;u$1,X,$31,X;I$4,X,X;AY$16,X,f;P	f,G;AW	a0;C	N,k;n$65280,N,N;W	N>>1,k,N;W$4,N,X;a0:AB	HS,f,g,N;I$22,H,k;D	k,k;W	N,G,N;I$1,N,N;CLZW	X,U;l$31,U,U;C$15,Y;W	U,Y,Y;A	Y,Y;n$31,Y,Y;AY	Y,X,X;AY	Y,N,N;W$1,N,N;AV	X,(K)(L);v(K)(k),L;I	L,U,L;W$15,L,L;AV	L,(K)(k);A	N,(K)(J);AV	L,K;AZ$31,K,a1;A	G,52a;A	f,48a;C F,8a;A H,16a;M ·gcasmFwdFn27036(SB);A	52a,K;A	48a,J;P	J,K;a1:AJ	LO,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn27038(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),F;I$20,H,G;D	G,G;I$22,H,L;D	L,L;I$16,H,N;D	N,N;I$1,K,K;CLZW	J,X;l$31,X,X;C$15,f;W	X,f,f;A	f,f;n$31,f,f;AY	f,J,J;AY	f,K,K;W$1,K,K;AV	J,(F)(G);v(F)(L),J;I	X,J,J;W$15,J,J;AV	J,(F)(L);A	K,(F)(N);AV	J,J;AZ$31,J,a0;AV(F)(L),J;I$8,H,G;D	G,G;I$12,H,X;D	X,X;A(F)(G),G;A(F)(X),f;C$8,k;W	J,k,k;S	a2;a0:
R(Q)
a1:D	f,U;c(F)(U),U;A	k,Y;n$31,Y,Y;AY	Y,U,U;A	U,U;A	K,Y;l	Y,U,K;I$1,f,f;I$8,J,J;W$8,k,k;a2:Ac$31,k,a3;P	G,f;AW	a1;a3:P	G,f;AW	a4;I$4,H,H;D	H,H;A(F)(H),G;AV	J,k;W	k,G,G;I$16384,G,G;A	G,(F)(H);C$16384,J;a4:AV	J,(F)(L);A	K,(F)(N);A	f,(F)(X);S	a0

TEXT ·Fn2707(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;A	80(F),L;A	L,76a;W$16,L,N;A	N,80(F);W$8,L,N;D	N,N;A	J,(G)(N);W$4,L,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13849(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a0;C	32(G),L;A	76a,N;W$4,N,X;D	X,X
A	l0+8(FP),H
I$12,H,f;D	f,f;A(L)(f),f;w	56(G),(k,U);A(L)(X),K;AC	U,f;AH	a3;I	f<<4,k,L;w(L),(L,t);C	Ty2(SB),f;AC	f,L;r	a2;C	X,80a;C(t),L;C	F,J;C	G,F;M(L)
C	m+0(FP),F
A	40(F),G;O	G,a0;C	32(F),K;C	80a,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:
R(Q)
a1:A	76a,F;A	F,80(K)
R(Q)
a2:C	L,F;C	f,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);AK$0

TEXT ·Fn2708(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),L;W$16,G,N;A	N,80(F);W$4,G,N;D	N,N;A	K,(L)(N);C	·_consts+288(SB),N;A(L)(N),L;T	L,a2;w	56(F),(N,X);AC	X,L;AH	a4;I	L<<4,N,L;w(L),(L,t);C	Ty15(SB),N;AC	N,L;r	a3
C	F,m+0(FP)
A	G,36a;C(t),G;C	K,J;C	H,K;C$4,H;M(G)
C	m+0(FP),G
A	40(G),L;O	L,a1;C	G,F;A	36a,G;S	a2;a1:
R(Q)
a2:A	G,80(F)
R(Q)
a3:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn27151(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;w	·_consts+1864(SB),(J,G);I	H,J,J;D	J,J;c(K)(J),J;I	H,G,G;D	G,G;c(K)(G),G;w	·_consts+1880(SB),(L,N);I	H,L,L;D	L,L;c(K)(L),L;I	H,N,N;D	N,N;c(K)(N),N;I	L,N,L;I	L,G,G;I	G,J,J;w	·_consts+1896(SB),(G,L);I	H,G,G;D	G,G;c(K)(G),G;I	H,L,L;D	L,L;c(K)(L),L;C	·_consts+1912(SB),N;I	H,N,H;D	H,H;c(K)(H),H;I	L,H,H;I	H,G,H;P	J,H;C$2,H;AB	LS,H,g,H;C$1,K;AB	EQ,K,H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn27197(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;I$8,K,L;D	L,L;A(J)(L),L;P	G,L;AE	a0;C	g,H;S	a3;a0:D	H,G;A(J)(G),G;D	K,L;A(J)(L),L;P	G,L;AE	a1;C	g,H;S	a3;a1:I$12,H,G;D	G,G;A(J)(G),G;I$12,K,L;D	L,L;A(J)(L),L;P	G,L;AE	a2;C	g,H;S	a3;a2:I$4,H,H;D	H,H;A(J)(H),H;I$4,K,K;D	K,K;A(J)(K),K;P	H,K;AJ	EQ,H;a3:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn27208(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,H;v(J)(H),G;u$1,G,$31,L;u$12,G,$20,N;D	G,X;l	X>>3,N,N;l	N,G,G;l	X>>1,G,G;AG	G<<15,L,G;AV	G,(J)(H);A	K,H;n$31,H,H;C$-1,J;AY	H,J,H;A	H,H;n$65535,G,J;C$16,G;W	K,G,K;A	K,K;n$31,K,K;An	K,J,K;BIC	H,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn27258(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$588,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27259(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$584,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27260(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$580,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27261(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$572,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27262(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$564,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27267(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$540,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27268(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$536,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27269(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$532,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27270(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$528,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27272(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$484,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27273(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$480,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27275(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$476,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27276(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$472,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27277(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$468,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27278(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$464,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27279(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$460,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27280(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$456,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27281(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$452,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27282(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$448,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27283(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$444,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27284(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$440,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27285(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$436,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27286(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$432,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27287(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$428,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27288(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$424,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27289(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$420,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27290(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$416,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27291(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$412,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27292(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$408,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27293(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$340,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27294(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$336,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27295(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$316,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27296(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$312,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27297(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$308,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27298(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$304,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27299(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$300,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27300(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$404,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27301(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$400,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27302(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$296,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27303(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$292,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27304(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$288,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27305(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$284,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27306(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$280,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27307(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$276,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27308(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$272,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27309(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$268,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27310(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$264,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27311(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$260,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27312(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$256,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27313(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$252,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27314(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$248,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27315(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$244,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27316(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$240,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27317(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$236,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27318(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$232,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27319(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$228,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27320(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$224,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27321(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$220,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27322(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$216,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27323(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$212,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27324(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$208,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27325(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$204,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27326(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$200,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27327(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$196,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27328(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$192,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27329(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$188,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27330(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$184,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27331(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$180,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27332(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$176,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27334(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$148,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27335(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$144,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27336(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$140,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27337(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$136,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27338(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$128,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27339(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$80,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27340(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$76,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27341(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$72,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27342(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$395,N,N;D	N,N;q	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27343(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$392,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27344(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$388,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27345(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$384,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27346(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$380,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27347(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$320,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27348(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$376,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27349(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$372,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27350(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$368,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27351(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$364,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27352(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$360,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27353(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$576,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27354(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$524,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27355(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$520,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27356(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$516,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27357(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$512,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27359(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$348,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27360(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$344,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27363(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$496,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27365(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$332,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27368(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$168,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27369(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$164,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27370(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$324,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27371(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$64,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27373(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$88,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27374(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$84,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27381(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$124,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27382(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$60,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27383(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$16,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27384(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$68,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27386(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$132,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27387(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$48,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27389(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$40,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27390(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$28,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27399(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$160,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27400(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$12,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27401(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$568,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27403(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$8,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27411(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$156,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27412(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,80a;A	80(F),G;A	G,72a;W$592,G,L;A	L,80(F);W$588,G,G;A	G,76a;I$1076,H,K;C	G,H;C$588,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l1+12(FP),G
D	G,G;C	80a,L;A(L)(G),G;A	72a,N;W$152,N,N;D	N,N;A	G,(L)(N)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:A	72a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

TEXT ·Fn27431(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;P$0,K;AB	GT,K,g,K;C	g,F;S	a1;a0:D	H,G;A(J)(G),G;C	G,L;l	L->31,G,G;W	L->31,G,G;I	F,G,F;I$4,H,H;W$1,K,K;a1:O	K,a0
A F,r0+16(FP)
R(Q)

TEXT ·Fn27432(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;P$0,K;AB	GT,K,g,K;C	g,F;S	a1;a0:D	H,G;AV(J)(G),G;A	G,L;l	L->31,G,G;W	L->31,G,G;I	F,G,F;I$2,H,H;W$1,K,K;a1:O	K,a0
A F,r0+16(FP)
R(Q)

TEXT ·Fn27437(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;C	·_consts+1920(SB),G;I	K,G,K;D	K,K;A(J)(K),K;I$140,K,K;D	K,K;A(J)(K),K;u$3,K,$1,K;C$16384,J;AY	K,J,K;A	K,K;I$35,K,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;O	F,a0;C	g,L;S	a1;a0:I$35,F,L;n$-32,L,L;W$4,L,N;D	N,N;A	F,(J)(N);a1:C	·_consts+1928(SB),N
A	l1+12(FP),X
I	X,N,N;D	N,N;A	L,(J)(N);O	L,a2
A	l0+8(FP),L
I$44,L,L;D	L,L;A(J)(L),H;C	K,F;C$2,K;C$8863723,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·Fn26098(SB)
C	m+0(FP),L
A	40(L),L;O	L,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn27493(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),K;A	80(F),J;A	J,68a;W$16,J,G;A	G,80(F);W$4,J,J;D	J,J;C	J,80a;A	g,(K)(J);D	H,H;C	H,72a;STP(F,H),8a;M ·gcasmFwdFn26906(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;P$8,F;AU	a3;A	68a,H;P$4,H;AE	a2
A	l1+12(FP),G
T	G,a1
A	l2+16(FP),L
P	L,F;AU	a0;C	72a,N;C	g,X;S	a6;a0:C$-1,F;S	a4;a1:C$-1,F;S	a4;a2:C$-1,F;S	a4;a3:C$-1,F;a4:C	80a,H;A(J)(H),H;A	68a,J;A	J,80(K);P$0,F;AJ	NE,K
A	l2+16(FP),J
P	H,J;AJ	NE,H;AG	H,K,F
A F,r0+24(FP)
R(Q)
a5:n$127,N,f;I	G,X,k;D	k,k;An$7,N,N;I$1,X,X;AC$0,N;C$-128,U;AB	NE,U,g,Y;AG	f,Y,f;q	f,(J)(k);a6:P	X,F;r	a5;W$4,H,G;D	G,G;A	F,(J)(G);C	g,F;S	a4

TEXT ·Fn2751(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,G;A(J)(G),G;D	K,L;A(J)(L),L;P	G,L;AE	a0;C	g,H;S	a3;a0:I$4,H,G;D	G,G;A(J)(G),G;I$4,K,L;D	L,L;A(J)(L),L;P	G,L;AE	a1;C	g,H;S	a3;a1:I$8,H,G;D	G,G;A(J)(G),G;I$8,K,L;D	L,L;A(J)(L),L;P	G,L;AE	a2;C	g,H;S	a3;a2:I$12,H,H;D	H,H;A(J)(H),H;I$12,K,K;D	K,K;A(J)(K),K;P	H,K;AJ	EQ,H;a3:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn27530(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$4048,H,L;D	L,L;A(G)(L),L;D	L,L;A(G)(L),L;I$155,L,L;D	L,L;v(G)(L),L;n$7,L,L;I	L<<2,H,H;C	·_consts+1936(SB),L;I	H,L,H;D	H,H;A(G)(H),H;T	H,a0;C	g,H;S	a6;a0:C	·_consts+1944(SB),H;I	K,H,H;D	H,H;c(G)(H),H;T	J,a5;n$255,H,H;W$11,H,K;P$5,K;Af	a2;P$1,K;AU	a1;C$3,H;S	a5;a1:P$2,K;AT	a5;S	a4;a2:P$17,H;r	a3;C$9,H;S	a5;a3:P$18,H;r	a4;C$10,H;S	a5;a4:P$4,H;r	a5;C$3,H;S	a5;a5:n$255,H,H;a6:C	H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn27553(SB),$144-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
AA l2+16(FP),F0
C	32(F),L;w	·_consts+1952(SB),(N,X);I	H,N,N;D	N,N;I	H,X,X;D	X,X;c(L)(X),X;A	X,116a;A(L)(N),L;A	L,108a;C	K,J;AA$(1.0),F0;C	g,G;C	X,K;C F,8a;V(H,K),16a;A J,24a;AA F0,32a;A G,40a;M ·gcasmFwdFn29486(SB);A 48a,F;A	F,124a
C	m+0(FP),L
C	32(L),N;w	·_consts+1968(SB),(X,f)
A	l0+8(FP),H
I	H,X,X;D	X,X;I	H,f,f;D	f,f;A(N)(X),X;A(N)(f),f;S	a1;a0:
C	m+0(FP),k
C	32(k),U;P	f,F;A	128a,Y;AB	GT,Y,X,X;C	L,F
A	l0+8(FP),H
C	k,L;C	N,f;C	U,N;a1:A	f,132a;P	X,f;AT	a9;A	X,128a;I	X,f,N;Av$1,N,$31,J;A	J,120a;C	L,F;A	116a,K;AA$(1.0),F0;C	g,G;C F,8a;V(H,K),16a;A J,24a;AA F0,32a;A G,40a;M ·gcasmFwdFn29486(SB);A 48a,F;A	124a,L;As	L,F1
AA	l2+16(FP),F2
Am	F1,F2,F1;Ah	F1,F1;AE	a2;C	g,N;S	a5;a2:AA	·gcf64_c1e0000000000000(SB),F3;Ah	F3,F1;AU	a3;C$-2147483648,N;S	a5;a3:AA	·gcf64_41e0000000000000(SB),F4;Ah	F1,F4;AU	a4;C$2147483647,N;S	a5;a4:BC	F1,N;a5:P	N,F;A	132a,N;A	120a,X;CSINC	LE,N,X,N;Ah	F1,F1;AE	a6;C	g,f;S	a0;a6:AA	·gcf64_c1e0000000000000(SB),F3;Ah	F3,F1;AU	a7;C$-2147483648,f;S	a0;a7:AA	·gcf64_41e0000000000000(SB),F3;Ah	F1,F3;AU	a8;C$2147483647,f;S	a0;a8:BC	F1,f;S	a0;a9:A	108a,K;I$8,K,K;D	K,K;A(N)(K),K
A	l1+12(FP),J
Al	J,K,F;A	F,112a;C$100,H;T H,gcasmdivs468;AR$1,H;AE gcasmdivs468;BA H,F,F;B gcasmdivd468;gcasmdivs468:V(F,H),8a;M Hp233(SB);A 16a,F;gcasmdivd468:
A	l1+12(FP),K
A	132a,J;W	J,K,G;W	K,J,K;P	G,F;AT	aa;C	g,K;A	112a,J;W	J,K,F;C$100,H;T H,gcasmdivs512;AR$1,H;AE gcasmdivs512;BA H,F,F;B gcasmdivd512;gcasmdivs512:V(F,H),8a;M Hp233(SB);A 16a,F;gcasmdivd512:C	F,K;aa:C	K,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn28062(SB),$16-40
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
A	80(F),k;W$16,k,U;C	32(F),Y;A	U,80(F);AY$2,L,Z;I	H,H,H;C	g,d;C	g,j;C	g,s;S	a1;a0:I	L<<2,J,J;I	L<<2,G,G;I	K<<1,z,H;I$1,d,d;a1:P	d,N;AE	a5;C	H,z;C	g,y;S	a3;a2:Al	AP,AP,AQ;D	AQ,AQ;A	AP,AP;I	s,AQ,s;I	j,AP,j;I$2,H,H;I$4,y,y;a3:P	Z,y;AE	a0;I	J,y,AP;D	AP,AP;A(Y)(AP),AP;I	G,y,AL;D	AL,AL;A(Y)(AL),AL;D	H,AM;v(Y)(AM),AM;Az	AM,AP,AL,AP;AZ$31,AP,a4;C$2048,AL;W	AP,AL,AP;D	AP,AP;C	g,AM;W	AP>>12,AM,AP;S	a2;a4:I$2048,AP,AL;u$12,AL,$20,AP;C$2048,AL;C	g,AM;S	a2;a5:D	U,H;C	s,(Y)(H);W$8,k,K;D	K,K;C	j,(Y)(K);W$8,k,K;D	K,K;C(Y)(K),K;D	f,J;A	K,(Y)(J);C(Y)(H),H;D	X,K;A	H,(Y)(K);A	k,80(F)
R(Q)

TEXT ·Fn28202(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$16384,N,X;C	32(F),f;A	X,80(F);C	X,k;C	g,U;S	a1;a0:I	J,G,J;I$128,X,X;I$128,L,L;I$1,U,U;a1:P$128,U;AE	a4;C	g,Y;S	a3;a2:I	L,Y,Z;D	Z,Z;c(f)(Z),Z;I	J,Y,d;D	d,d;c(f)(d),d;I	d,Z,Z;I$1,Z,Z;u$1,Z,$31,Z;I	X,Y,d;D	d,d;q	Z,(f)(d);I$1,Y,Y;a3:P$128,Y;r	a2;S	a0;a4:C	g,J;C	g,G;S	a6;a5:I	H,K,H;I$128,k,k;I$1,J,J;a6:P$128,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;c(f)(X),X;I	k,L,U;D	U,U;c(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$1,L,L;a8:P$128,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28208(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$8192,N,X;C	32(F),f;A	X,80(F);C	X,k;C	g,U;S	a1;a0:I	J,G,J;I$128,X,X;I$128,L,L;I$1,U,U;a1:P$64,U;AE	a4;C	g,Y;S	a3;a2:I	L,Y,Z;D	Z,Z;c(f)(Z),Z;I	J,Y,d;D	d,d;c(f)(d),d;I	d,Z,Z;I$1,Z,Z;u$1,Z,$31,Z;I	X,Y,d;D	d,d;q	Z,(f)(d);I$1,Y,Y;a3:P$128,Y;r	a2;S	a0;a4:C	g,J;C	g,G;S	a6;a5:I	H,K,H;I$128,k,k;I$1,J,J;a6:P$64,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;c(f)(X),X;I	k,L,U;D	U,U;c(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$1,L,L;a8:P$128,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28214(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$8192,N,X;C	32(F),f;A	X,80(F);C	X,k;C	g,U;S	a1;a0:I	J,G,J;I$64,X,X;I$64,L,L;I$1,U,U;a1:P$128,U;AE	a4;C	g,Y;S	a3;a2:I	L,Y,Z;D	Z,Z;c(f)(Z),Z;I	J,Y,d;D	d,d;c(f)(d),d;I	d,Z,Z;I$1,Z,Z;u$1,Z,$31,Z;I	X,Y,d;D	d,d;q	Z,(f)(d);I$1,Y,Y;a3:P$64,Y;r	a2;S	a0;a4:C	g,J;C	g,G;S	a6;a5:I	H,K,H;I$64,k,k;I$1,J,J;a6:P$128,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;c(f)(X),X;I	k,L,U;D	U,U;c(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$1,L,L;a8:P$64,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28220(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$4096,N,X;C	32(F),f;A	X,80(F);C	X,k;C	g,U;S	a1;a0:I	J,G,J;I$64,X,X;I$64,L,L;I$1,U,U;a1:P$64,U;AE	a4;C	g,Y;S	a3;a2:I	L,Y,Z;D	Z,Z;c(f)(Z),Z;I	J,Y,d;D	d,d;c(f)(d),d;I	d,Z,Z;I$1,Z,Z;u$1,Z,$31,Z;I	X,Y,d;D	d,d;q	Z,(f)(d);I$1,Y,Y;a3:P$64,Y;r	a2;S	a0;a4:C	g,J;C	g,G;S	a6;a5:I	H,K,H;I$64,k,k;I$1,J,J;a6:P$64,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;c(f)(X),X;I	k,L,U;D	U,U;c(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$1,L,L;a8:P$64,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28226(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$2048,N,X;C	32(F),f;A	X,80(F);C	X,k;C	g,U;S	a1;a0:I	J,G,J;I$64,X,X;I$64,L,L;I$1,U,U;a1:P$32,U;AE	a4;C	g,Y;S	a3;a2:I	L,Y,Z;D	Z,Z;c(f)(Z),Z;I	J,Y,d;D	d,d;c(f)(d),d;I	d,Z,Z;I$1,Z,Z;u$1,Z,$31,Z;I	X,Y,d;D	d,d;q	Z,(f)(d);I$1,Y,Y;a3:P$64,Y;r	a2;S	a0;a4:C	g,J;C	g,G;S	a6;a5:I	H,K,H;I$64,k,k;I$1,J,J;a6:P$32,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;c(f)(X),X;I	k,L,U;D	U,U;c(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$1,L,L;a8:P$64,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28304(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$1024,N,X;C	32(F),f;A	X,80(F);C	X,k;C	g,U;S	a1;a0:I	J,G,J;I$64,X,X;I$64,L,L;I$1,U,U;a1:P$16,U;AE	a4;C	g,Y;S	a3;a2:I	L,Y,Z;D	Z,Z;c(f)(Z),Z;I	J,Y,d;D	d,d;c(f)(d),d;I	d,Z,Z;I$1,Z,Z;u$1,Z,$31,Z;I	X,Y,d;D	d,d;q	Z,(f)(d);I$1,Y,Y;a3:P$64,Y;r	a2;S	a0;a4:C	g,J;C	g,G;S	a6;a5:I	H,K,H;I$64,k,k;I$1,J,J;a6:P$16,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;c(f)(X),X;I	k,L,U;D	U,U;c(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$1,L,L;a8:P$64,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28340(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$4096,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$128,L,L;I$128,X,X;I$1,U,U;a1:P$32,U;AE	a4;C	g,Y;C$64,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$128,k,k;I$1,J,J;a6:P$32,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$128,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28346(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$4096,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$64,L,L;I$64,X,X;I$1,U,U;a1:P$64,U;AE	a4;C	g,Y;C$32,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$64,k,k;I$1,J,J;a6:P$64,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$64,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28352(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$2048,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$64,L,L;I$64,X,X;I$1,U,U;a1:P$32,U;AE	a4;C	g,Y;C$32,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$64,k,k;I$1,J,J;a6:P$32,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$64,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28358(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$1024,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$64,L,L;I$64,X,X;I$1,U,U;a1:P$16,U;AE	a4;C	g,Y;C$32,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$64,k,k;I$1,J,J;a6:P$16,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$64,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28364(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$1024,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$32,L,L;I$32,X,X;I$1,U,U;a1:P$32,U;AE	a4;C	g,Y;C$16,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$32,k,k;I$1,J,J;a6:P$32,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$32,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28370(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$512,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$32,L,L;I$32,X,X;I$1,U,U;a1:P$16,U;AE	a4;C	g,Y;C$16,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$32,k,k;I$1,J,J;a6:P$16,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$32,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28376(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$256,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$32,L,L;I$32,X,X;I$1,U,U;a1:P$8,U;AE	a4;C	g,Y;C$16,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$32,k,k;I$1,J,J;a6:P$8,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$32,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28380(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$256,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$16,L,L;I$16,X,X;I$1,U,U;a1:P$16,U;AE	a4;C	g,Y;C$8,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$16,k,k;I$1,J,J;a6:P$16,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$16,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28386(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$128,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$16,L,L;I$16,X,X;I$1,U,U;a1:P$8,U;AE	a4;C	g,Y;C$8,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$16,k,k;I$1,J,J;a6:P$8,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$16,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28405(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$512,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$16,L,L;I$16,X,X;I$1,U,U;a1:P$32,U;AE	a4;C	g,Y;C$8,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$16,k,k;I$1,J,J;a6:P$32,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$16,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28410(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$512,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$64,L,L;I$64,X,X;I$1,U,U;a1:P$8,U;AE	a4;C	g,Y;C$32,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$64,k,k;I$1,J,J;a6:P$8,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$64,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28413(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$2048,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$32,L,L;I$32,X,X;I$1,U,U;a1:P$64,U;AE	a4;C	g,Y;C$16,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$32,k,k;I$1,J,J;a6:P$64,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$32,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28418(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;W$2048,N,X;C	32(F),f;A	X,80(F);I	J,J,J;I	L,L,L;n$-2,X,X;C	X,k;C	g,U;S	a1;a0:I	G<<1,J,J;I$128,L,L;I$128,X,X;I$1,U,U;a1:P$16,U;AE	a4;C	g,Y;C$64,Z;S	a3;a2:I	L,Y,d;D	d,d;v(f)(d),d;I	J,Y,j;D	j,j;v(f)(j),j;I	j,d,d;I$1,d,d;u$1,d,$31,d;I	X,Y,j;D	j,j;AV	d,(f)(j);I$2,Y,Y;W$1,Z,Z;a3:O	Z,a2;S	a0;a4:I	H,H,H;C	g,J;C	g,G;S	a6;a5:I	K<<1,H,H;I$128,k,k;I$1,J,J;a6:P$16,J;AE	a9;C	g,L;S	a8;a7:I	H,L,X;D	X,X;v(f)(X),X;I	k,L,U;D	U,U;v(f)(U),U;W	U,X,X;A	X,U;l	U->31,X,X;W	U->31,X,X;I	G,X,G;I$2,L,L;a8:P$128,L;r	a7;S	a5;a9:A	N,80(F);C	G,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn28428(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;C	g,F;C	g,f;S	a7;a0:C	g,F;C	g,f;S	a2;a1:I	H,K,H;I	J,G,J;I	N,X,N;I$128,L,L;I$1,F,F;a2:P$128,F;AE	a5;C	g,U;S	a4;a3:I	J,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	L,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a4:P$128,U;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	H,K,H;I	J,G,J;I	N,X,N;I$128,L,L;I$1,F,F;a7:P$128,F;AE	aa;C	g,U;S	a9;a8:I	L,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	J,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a9:P$128,U;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28430(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;C	g,F;C	g,f;S	a7;a0:C	g,F;C	g,f;S	a2;a1:I	H,K,H;I	J,G,J;I	N,X,N;I$128,L,L;I$1,F,F;a2:P$64,F;AE	a5;C	g,U;S	a4;a3:I	J,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	L,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a4:P$128,U;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	H,K,H;I	J,G,J;I	N,X,N;I$128,L,L;I$1,F,F;a7:P$64,F;AE	aa;C	g,U;S	a9;a8:I	L,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	J,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a9:P$128,U;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28431(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;C	g,F;C	g,f;S	a7;a0:C	g,F;C	g,f;S	a2;a1:I	H,K,H;I	J,G,J;I	N,X,N;I$64,L,L;I$1,F,F;a2:P$128,F;AE	a5;C	g,U;S	a4;a3:I	J,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	L,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a4:P$64,U;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	H,K,H;I	J,G,J;I	N,X,N;I$64,L,L;I$1,F,F;a7:P$128,F;AE	aa;C	g,U;S	a9;a8:I	L,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	J,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a9:P$64,U;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28432(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;C	g,F;C	g,f;S	a7;a0:C	g,F;C	g,f;S	a2;a1:I	H,K,H;I	J,G,J;I	N,X,N;I$64,L,L;I$1,F,F;a2:P$64,F;AE	a5;C	g,U;S	a4;a3:I	J,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	L,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a4:P$64,U;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	H,K,H;I	J,G,J;I	N,X,N;I$64,L,L;I$1,F,F;a7:P$64,F;AE	aa;C	g,U;S	a9;a8:I	L,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	J,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a9:P$64,U;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28433(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;C	g,F;C	g,f;S	a7;a0:C	g,F;C	g,f;S	a2;a1:I	H,K,H;I	J,G,J;I	N,X,N;I$64,L,L;I$1,F,F;a2:P$32,F;AE	a5;C	g,U;S	a4;a3:I	J,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	L,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a4:P$64,U;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	H,K,H;I	J,G,J;I	N,X,N;I$64,L,L;I$1,F,F;a7:P$32,F;AE	aa;C	g,U;S	a9;a8:I	L,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	J,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a9:P$64,U;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28450(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;C	g,F;C	g,f;S	a7;a0:C	g,F;C	g,f;S	a2;a1:I	H,K,H;I	J,G,J;I	N,X,N;I$64,L,L;I$1,F,F;a2:P$16,F;AE	a5;C	g,U;S	a4;a3:I	J,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	L,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a4:P$64,U;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	H,K,H;I	J,G,J;I	N,X,N;I$64,L,L;I$1,F,F;a7:P$16,F;AE	aa;C	g,U;S	a9;a8:I	L,U,Y;D	Y,Y;c(k)(Y),Y;I	N,U,Z;D	Z,Z;c(k)(Z),Z;I	J,U,d;D	d,d;c(k)(d),d;I	H,U,j;D	j,j;c(k)(j),j;C$64,s;W	Z,s,z;Al	Z,d,Z;Aj	z,Z,Y,Y;AY$10,Y,Y;I$32768,Y,Y;Av$16,Y,$16,Y;W	j,Y,Y;A	Y,Z;l	Z->31,Y,Y;W	Z->31,Y,Y;I	f,Y,f;I$1,U,U;a9:P$64,U;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28451(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	J,J,J;I	L,L,L;C	g,F;C	g,f;S	a7;a0:I	H,H,H;I	L,L,L;I	J,J,J;C	g,F;C	g,f;S	a2;a1:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$256,L,L;I$1,F,F;a2:P$128,F;AE	a5;C	N,U;C	g,Y;S	a4;a3:D	N,Z;c(k)(Z),Z;I	L,Y,d;D	d,d;v(k)(d),d;I	J,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	d,Z,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a4:P$256,Y;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$256,L,L;I$1,F,F;a7:P$128,F;AE	aa;C	N,U;C	g,Y;S	a9;a8:D	N,Z;c(k)(Z),Z;I	J,Y,d;D	d,d;v(k)(d),d;I	L,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	d,Z,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a9:P$256,Y;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28453(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	J,J,J;I	L,L,L;C	g,F;C	g,f;S	a7;a0:I	H,H,H;I	L,L,L;I	J,J,J;C	g,F;C	g,f;S	a2;a1:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$256,L,L;I$1,F,F;a2:P$64,F;AE	a5;C	N,U;C	g,Y;S	a4;a3:D	N,Z;c(k)(Z),Z;I	L,Y,d;D	d,d;v(k)(d),d;I	J,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	d,Z,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a4:P$256,Y;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$256,L,L;I$1,F,F;a7:P$64,F;AE	aa;C	N,U;C	g,Y;S	a9;a8:D	N,Z;c(k)(Z),Z;I	J,Y,d;D	d,d;v(k)(d),d;I	L,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	d,Z,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a9:P$256,Y;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28454(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	J,J,J;I	L,L,L;C	g,F;C	g,f;S	a7;a0:I	H,H,H;I	L,L,L;I	J,J,J;C	g,F;C	g,f;S	a2;a1:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$128,L,L;I$1,F,F;a2:P$128,F;AE	a5;C	N,U;C	g,Y;S	a4;a3:D	N,Z;c(k)(Z),Z;I	L,Y,d;D	d,d;v(k)(d),d;I	J,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	d,Z,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a4:P$128,Y;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$128,L,L;I$1,F,F;a7:P$128,F;AE	aa;C	N,U;C	g,Y;S	a9;a8:D	N,Z;c(k)(Z),Z;I	J,Y,d;D	d,d;v(k)(d),d;I	L,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	Z,d,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a9:P$128,Y;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28455(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	J,J,J;I	L,L,L;C	g,F;C	g,f;S	a7;a0:I	H,H,H;I	L,L,L;I	J,J,J;C	g,F;C	g,f;S	a2;a1:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$128,L,L;I$1,F,F;a2:P$64,F;AE	a5;C	N,U;C	g,Y;S	a4;a3:D	N,Z;c(k)(Z),Z;I	L,Y,d;D	d,d;v(k)(d),d;I	J,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	d,Z,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a4:P$128,Y;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$128,L,L;I$1,F,F;a7:P$64,F;AE	aa;C	N,U;C	g,Y;S	a9;a8:D	N,Z;c(k)(Z),Z;I	J,Y,d;D	d,d;v(k)(d),d;I	L,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	d,Z,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a9:P$128,Y;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28456(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	J,J,J;I	L,L,L;C	g,F;C	g,f;S	a7;a0:I	H,H,H;I	L,L,L;I	J,J,J;C	g,F;C	g,f;S	a2;a1:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$128,L,L;I$1,F,F;a2:P$32,F;AE	a5;C	N,U;C	g,Y;S	a4;a3:D	N,Z;c(k)(Z),Z;I	L,Y,d;D	d,d;v(k)(d),d;I	J,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	d,Z,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a4:P$128,Y;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$128,L,L;I$1,F,F;a7:P$32,F;AE	aa;C	N,U;C	g,Y;S	a9;a8:D	N,Z;c(k)(Z),Z;I	J,Y,d;D	d,d;v(k)(d),d;I	L,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	d,Z,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a9:P$128,Y;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28473(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
A l7+36(FP),f
C	32(F),k;O	f,a0;I	H,H,H;I	J,J,J;I	L,L,L;C	g,F;C	g,f;S	a7;a0:I	H,H,H;I	L,L,L;I	J,J,J;C	g,F;C	g,f;S	a2;a1:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$128,L,L;I$1,F,F;a2:P$16,F;AE	a5;C	N,U;C	g,Y;S	a4;a3:D	N,Z;c(k)(Z),Z;I	L,Y,d;D	d,d;v(k)(d),d;I	J,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	d,Z,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a4:P$128,Y;r	a3;S	a1;a5:C	f,F
A F,r0+40(FP)
R(Q)
a6:I	K<<1,H,H;I	G<<1,J,J;I	U,X,N;I$128,L,L;I$1,F,F;a7:P$16,F;AE	aa;C	N,U;C	g,Y;S	a9;a8:D	N,Z;c(k)(Z),Z;I	J,Y,d;D	d,d;v(k)(d),d;I	L,Y,j;D	j,j;v(k)(j),j;I	H,Y,s;D	s,s;v(k)(s),s;Al	d,Z,d;C$64,z;W	Z,z,Z;Aj	Z,d,j,Z;I$32,Z,Z;u$6,Z,$16,Z;W	s,Z,Z;A	Z,d;l	d->31,Z,Z;W	d->31,Z,Z;I	f,Z,f;I$1,N,N;I$2,Y,Y;a9:P$128,Y;r	a8;S	a6;aa:C	f,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn28567(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),F;P$0,J;AB	GT,J,g,J;S	a1;a0:D	H,G;FMOVS(F)(G),F0;D	K,G;FMOVS(F)(G),F1;FMULS	F1,F0,F0;FMOVS	F0,(F)(G);I$4,H,H;I$4,K,K;W$1,J,J;a1:O	J,a0
R(Q)

TEXT ·Fn28597(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;C$-1,F;S	a1;a0:C	L,F;a1:A	K,L;AG	L->31,K,L;P	L,F;AE	aa;I$1,F,L;O	H,a2;C	g,N;S	a9;a2:I	J<<4,H,N;Ac$31,L,a5;I$8,N,X;D	X,X;A(G)(X),X;P	L,X;Af	a3;C	g,N;S	a9;a3:I$12,N,N;D	N,N;A(G)(N),N;I	N,F,N;I$1,N,X;D	H,f;A(G)(f),f;P	X,f;Ak	a4;C	g,f;a4:W	f,N,N;I$1,N,N;S	a8;a5:I$48,H,X;D	X,X;c(G)(X),X;C$-1,f;W	F,f,k;P	k,X;AH	a6;C	g,N;S	a9;a6:I$12,N,N;D	N,N;A(G)(N),N;I	N,F,N;I$1,N,X;Ac$31,X,a7;C	X,N;S	a8;a7:D	H,k;A(G)(k),k;I	k,N,N;I$1,N,X;C	X,N;a8:I$40,H,X;D	X,X;A(G)(X),X;C$176,f;Aj	N,X,f,N;a9:T	N,aa;I$172,N,N;D	N,N;A(G)(N),N;P$1,N;r	a0;C	L,F
A F,r0+24(FP)
R(Q)
aa:C$-1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn28599(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$4,K,L;C	g,N;S	a1;a0:I$1,N,N;I$8,L,L;a1:P$8,N;AE	a2;D	L,X;A(G)(X),X;AR$1,X;r	a0;S	a3;a2:C$-1,N;a3:AR$1,N;r	a8
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
D	H,K;A(G)(K),K;A	K,68a;C F,8a;A H,16a;M ·gcasmFwdFn27568(SB);A 24a,F
C	m+0(FP),K
C	32(K),K;O	F,a4;C	g,H;S	a7;a4:C	·_consts+1984(SB),H
A	l0+8(FP),J
I	J,H,H;D	H,H;A(K)(H),H;T	H,a5;C	g,H;S	a7;a5:C	·_consts+1992(SB),H;I	J,H,H;D	H,H;c(K)(H),H;P$1,H;r	a6;C$1,H;S	a7;a6:C	·_consts+2000(SB),H;I	J,H,H;D	H,H;A(K)(H),H;P$1,H;AJ	GT,H;a7:A	68a,J
A	l2+16(FP),G
I	G<<2,J,L;C	·_consts+2008(SB),N;I	L,N,L;D	L,L;A(K)(L),L
A	l1+12(FP),N
C	g,F;C$-1,X;C$-1,f;C$2147483647,k;C$2147483647,U;S	aa;a8:C	N,F
A F,r0+24(FP)
R(Q)
a9:I$1,F,F;aa:P$8,F;AE	ad;I	F<<3,N,Y;I$4,Y,Z;D	Z,Z;A(K)(Z),Z;AR$1,Z;AE	a9;W$3,L,d;P	d,Z;Af	a9;D	Y,Y;A(K)(Y),Y;l$1,H,d;T	d,ab;C	g,d;C	g,j;S	ah;ab:P$1,Y;r	ac;P	Z,U;AB	GT,Z,U,U;AB	GT,F,f,f;S	a9;ac:P	Z,k;AB	GT,Z,k,k;AB	GT,F,X,X;S	a9;ad:AZ$31,X,ae;AZ$31,f,af;AR$1,X;C$-1,H;AB	NE,H,f,f;S	af;ae:C	X,f;af:C	f,N;S	a8;ag:I$4,d,d;ah:P$32,d;AE	ai;I	G<<5,J,s;I	d,s,s;C$14024,z;I	s,z,s;D	s,s;A(K)(s),s;P	Z,s;C$1,z;AB	NE,j,z,j;AR$1,s;AE	aj;P	Z,s;r	ag;S	aj;ai:C$1,z;aj:O	j,a9;S	ab

TEXT ·Fn28600(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$4,H,H;C	g,F;S	a1;a0:I$1,F,F;I$8,H,H;a1:P$8,F;AE	a2;D	H,J;A(K)(J),J;AR$1,J;r	a0;S	a3;a2:C$-1,F;a3:
A F,r0+16(FP)
R(Q)

TEXT ·Fn28609(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;A(K)(J),J;C	·_consts+2016(SB),G;I	J,G,J;D	J,J;A(K)(J),J;O	J,a0;C	g,H;S	a4;a0:C	·_consts+2024(SB),J;I	H,J,J;D	J,J;A(K)(J),J;P$1,J;r	a1;C	g,H;S	a4;a1:C	·_consts+2032(SB),J;I	H,J,J;D	J,J;c(K)(J),J;P$1,J;r	a2;C	g,H;S	a4;a2:C	·_consts+2040(SB),J;I	H,J,J;D	J,J;A(K)(J),J;O	J,a3;C	g,H;S	a4;a3:C	·_consts+2048(SB),J;I	H,J,H;D	H,H;c(K)(H),H;l$1,H,H;a4:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn2861(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),F;D	H,H;A(F)(H),G;T	J,a0;C	K,L;S	a1;a0:A	G,(F)(H)
R(Q)
a1:D	K,N;c(F)(N),N;C$16777619,X;Al	X,G,G;l	G,N,G;I$1,K,K;I	L,J,N;P	N,K;AW	a1;S	a0

TEXT ·Fn28612(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;C	g,F;S	a1;a0:I$4,F,F;a1:P$32,F;AE	a4;I	H,F,G;D	G,G;A(J)(G),G;P	G,K;Aw	a2;C	g,L;W	K,L,N;P	N,G;AT	a0;S	a3;a2:C	g,L;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C$1,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn2863(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),F;D	H,H;A(F)(H),G;T	J,a0;C	K,L;S	a1;a0:A	G,(F)(H)
R(Q)
a1:D	K,N;c(F)(N),N;l	N,G,G;C$16777619,N;Al	N,G,G;I$1,K,K;I	L,J,X;P	X,K;AW	a1;S	a0

TEXT ·Fn2865(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),F;D	H,H;C(F)(H),G;T	J,a0;C	K,L;S	a1;a0:C	G,(F)(H)
R(Q)
a1:D	K,N;c(F)(N),N;C$1099511628211,X;Ar	X,G,G;l	G,N,G;I$1,K,K;I	L,J,N;P	N,K;AW	a1;S	a0

TEXT ·Fn2867(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),F;D	H,H;C(F)(H),G;T	J,a0;C	K,L;S	a1;a0:C	G,(F)(H)
R(Q)
a1:D	K,N;c(F)(N),N;l	N,G,G;C$1099511628211,N;Ar	N,G,G;I$1,K,K;I	L,J,X;P	X,K;AW	a1;S	a0

TEXT ·Fn2873(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),J
q(F),AI;AC$2,K;AE	a0;C$-1,F;S	a1;a0:
C	F,m+0(FP)
C	32(F),G;I$4,H,L;D	L,L;A(G)(L),G;A	G,68a;C	J,K;C$9407563,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn3001(SB);A 32a,F;O	F,a1
C	m+0(FP),H
C	32(H),H;A	68a,K;I$72,K,K;D	K,K;c(H)(K),H;P$32,H;C$-2000,H;AB	HS,H,g,F;a1:
A F,r0+32(FP)
R(Q)

TEXT ·Fn29053(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;C	J,64a;A(K)(J),G;T	G,a0;W$4,G,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),H
C	64a,J;a0:I$4,H,G;D	G,G;A(K)(G),G;T	G,a1;W$4,G,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),H
C	64a,J;a1:I$8,H,G;D	G,G;C	G,56a;A(K)(G),L;T	L,a2;W$4,L,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),H
C	64a,J;C	56a,G;a2:I$12,H,L;D	L,L;A(K)(L),L;T	L,a3;W$4,L,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),H
C	64a,J;C	56a,G;a3:I$16,H,L;D	L,L;A(K)(L),N;T	N,a4;C	L,48a;W$4,N,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),K;C	64a,J;C	56a,G;C	48a,L;a4:A	g,(K)(L);C	g,(K)(G);C	g,(K)(J)
R(Q)

TEXT ·Fn29083(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	·_consts+2056(SB),J;I	H,J,J;D	J,J;A(K)(J),J;O	J,a0;C	g,H;S	a3;a0:C	·_consts+2064(SB),G;I	H,G,G;D	G,G;A(K)(G),G;O	G,a1;C	g,H;S	a3;a1:C	·_consts+2072(SB),L;I	H,L,L;D	L,L;A(K)(L),L;P	J,L;AE	a2;C$1,H;S	a3;a2:C	·_consts+2080(SB),J;I	H,J,H;D	H,H;A(K)(H),H;P	G,H;AJ	NE,H;a3:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn2909(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),J
q(F),AI;AC$2,K;AE	a0;C$-1,F;S	a1;a0:
C	F,m+0(FP)
C	32(F),G;I$4,H,L;D	L,L;A(G)(L),G;A	G,68a;C	J,K;C$9479713,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn3001(SB);A 32a,F;O	F,a1
C	m+0(FP),H
C	32(H),H;A	68a,K;I$80,K,K;D	K,K;c(H)(K),H;P$16,H;C$-2000,H;AB	HS,H,g,F;a1:
A F,r0+32(FP)
R(Q)

TEXT ·Fn29127(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	g,K;C	g,G;S	a1;a0:C	32(F),J;A	36a,L;I$1,L,K;A	32a,L;I$28,L,G
A	l0+8(FP),H
a1:C	·_consts+2088(SB),L;I	H,L,L;D	L,L;A(J)(L),L;P	L,K;AT	a2;w	·_consts+2096(SB),(L,N);I	L,H,L;D	L,L;A(J)(N),N;w	56(F),(X,f);A(J)(L),J;AC	f,N;AH	a4;I	N<<4,X,L;w(L),(L,t);C	Ty3(SB),N;AC	N,L;r	a3;A	K,36a;A	G,32a;C(t),K;I	J,G,H;M(K)
C	m+0(FP),F
A	40(F),K;T	K,a0
R(Q)
a2:
R(Q)
a3:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AK$0

TEXT ·Fn29140(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),F;P$0,J;AB	GT,J,g,J;C	g,G;S	a1;a0:D	H,L;A	G,(F)(L);I$1,G,L;I$4,H,H;W$1,J,J;P	L,K;AB	NE,L,g,G;a1:O	J,a0
R(Q)

TEXT ·Fn29156(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),F;I$12,H,G;D	G,G;A(F)(G),L;I$1,L,L;A	L,(F)(G);P	L,J;r	a1;I$8,H,J;D	J,J;A(F)(J),L;I$1,L,L;A	L,(F)(J);P	L,K;AE	a0;A	g,(F)(G);S	a1;a0:I$4,H,H;D	H,H;C$1,K;A	K,(F)(H)
R(Q)
a1:
R(Q)

TEXT ·Fn29182(SB),$32-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;C	·_consts+2112(SB),G;I	H,G,G;D	G,G;A(J)(G),G;C	g,L;W	G,L,G;P	G,K;AT	a0;C	g,H;S	a5;a0:C	·_consts+2120(SB),G;I	H,G,G;D	G,G;A(J)(G),G;P	G,K;Aw	a1;C	g,H;S	a5;a1:w	·_consts+2128(SB),(G,N);I	H,G,G;D	G,G;I	H,N,N;D	N,N;A(J)(N),N;C	·_consts+2144(SB),X;I	H,X,H;D	H,H;A(J)(G),G;I	N,K,K;A(J)(H),H;O	H,a2;A	G,20a;A	H,16a;A	K,12a;M Hp277(SB);A	16a,H;A	12a,K;A	20a,G;C	g,L;a2:AR$1,H;r	a3;C	g,H;S	a4;a3:T	H,a6;REMW	H,K,H;a4:AY$8,H,K;W	H<<4,K,H;I	G,H,H;a5:C	H,F
A F,r0+16(FP)
R(Q)
a6:M	Tdiv(SB);AK$0

TEXT ·Fn29186(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,G;A(J)(G),G;D	K,L;A(J)(L),L;P	G,L;AT	a0;C$-1,H;S	a3;a0:Ak	a1;C$1,H;S	a3;a1:I$8,H,H;D	H,H;AA(J)(H),F0;I$8,K,H;D	H,H;AA(J)(H),F1;Ah	F1,F0;BPL	a2;C$-1,H;S	a3;a2:Ah	F0,F1;AJ	MI,H;a3:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn29231(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;C	g,J;S	a1;a0:I	H,J,G;D	G,G;A(F)(G),G;C$11586,L;Ar	L,G,G;I$2048,G,G;An$12,G,G;I	K,J,N;D	N,N;A	G,(F)(N);I$4,J,J;a1:P$64,J;r	a0
R(Q)

TEXT ·Fn29264(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;D	J,L;A(G)(L),L;D	H,N;AV(G)(N),N;I	N<<2,L,L;D	L,L;A(G)(L),L;T	N,a0;C$8,F;S	a1;a0:C	g,F;a1:I$2,H,H;D	H,H;AV(G)(H),H;I	K,F,K;I$4,J,J;D	J,J;A(G)(J),J;I	H<<2,J,J;D	J,J;A(G)(J),J;P$0,H;AJ	NE,H;I	H<<2,K,H;D	H,H;A(G)(H),H;I	H,L,H;I	J,H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn29271(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$2,K,G;D	G,G;AV(J)(G),G;D	H,L;A(J)(L),L;P	L,G;AT	a0;C	g,H;S	a3;a0:I$4,H,L;D	L,L;A(J)(L),L;P	L,G;Ak	a1;C	g,H;S	a3;a1:D	K,K;AV(J)(K),K;I$8,H,G;D	G,G;A(J)(G),G;P	G,K;AT	a2;C	g,H;S	a3;a2:I$12,H,H;D	H,H;A(J)(H),H;P	H,K;AJ	LE,H;a3:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn29287(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;O	H,a0;C	g,F;S	a2;a0:C	32(F),G;I	J<<2,H,H;D	H,J;v(G)(J),L;D	K,N;v(G)(N),X;P	L,X;r	a1;I$2,H,H;D	H,H;v(G)(H),H;I$2,K,K;D	K,K;v(G)(K),K;P	H,K;r	a1;C$1,F;S	a2;a1:A(G)(N),H;A	H,(G)(J);C	g,F;a2:
A F,r0+24(FP)
R(Q)

TEXT ·Fn29321(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;A	80(F),N;W$48,N,X;A	X,80(F);I$48,H,f;D	f,f;c(L)(f),f;W$32,N,k;A	k,68a;P$0,J;Af	a0;P$0,f;AB	NE,f,g,K;C	k,X;S	am;a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
C	L,80a;A	N,76a;A	f,72a;C	X,H;C	g,K;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,G;W$80,G,L;W$56,G,N;D	N,N;C	80a,X;C	g,(X)(N);W$64,G,N;D	N,N;C	g,(X)(N);W$72,G,N;D	N,N;C	g,(X)(N);D	L,N;C	g,(X)(N);A	72a,N;P$0,N;AB	NE,N,g,f
A	l2+16(FP),J
A	l0+8(FP),k
A	l1+12(FP),U
C	g,F;C	g,H;S	a2;a1:I$1,F,F;C	Y,L;C	K,f;C	Z,k;a2:P	F,J;AJ	GT,K;P	N,H;AJ	LT,Y;Ad	Y,K;AE	a6;C	f,K;C	L,Y;C	k,Z;S	a4;a3:W$1,f,f;I$4,L,L;I$2,k,k;a4:T	f,a5;D	k,d;v(X)(d),d;I	F<<1,U,j;D	j,j;v(X)(j),j;P	d,j;r	a3;D	L,L;C$1,f;A	f,(X)(L);I	F,G,L;W$48,L,L;D	L,L;C$1,k;q	k,(X)(L);I$1,H,H;S	a1;a5:C$1,f;C$1,k;S	a1;a6:C	g,F;S	a8;a7:I$2,k,k;I$4,L,L;W$1,f,f;a8:T	f,a9;D	L,H;A(X)(H),H;O	H,a7;D	k,H;v(X)(H),H;I	F<<2,G,K;W$32,K,K;D	K,K;A	H,(X)(K);I$1,F,F;S	a7;a9:P$0,F;Ak	ab;P$1,F;AE	aa
C	m+0(FP),H
A	80(H),K;W$1,F,L;C	L,F;C	g,N;C	g,f;S	ae;aa:
A	l3+20(FP),F
S	ac;ab:C	g,F;ac:
C	m+0(FP),H
A	G,80(H);I	J,F,H;AY$9,H,F
A F,r0+24(FP)
R(Q)
ad:I	G,f,k;W$32,k,U;W$28,k,k;D	k,k;A(X)(k),k;D	U,U;A(X)(U),U;W	U,k,k;I	K,f,U;W$32,U,U;D	U,U;A	k,(X)(U);I$4,f,f;W$1,L,L;P	k,N;AB	LT,k,N,N;ae:O	L,ad;P$2,N;Aw	af;W$1,N,L;CLZW	L,L;I$32,L,L;C$64,N;W	L,N,L;S	ag;af:C	g,L;ag:
A	l3+20(FP),N
W$3,N,f;A	68a,k;D	k,k;A(X)(k),k;C	N,U;n$31,U,U;C$1,Y;AY	U,Y,U;W	k,U,k;W$32,K,K;I$2,N,N;W$1,k,k;P	f,L;AB	GT,L,f,f;S	ai;ah:I	f,N,N;W$1,F,F;I$4,K,K;P	f,k;AB	GT,f,k,f;C	L,k;ai:T	F,ak;D	K,L;A(X)(L),L;W	L,k,L;P$2,L;Aw	aj;W$1,L,k;CLZW	k,k;I$32,k,k;C$64,U;W	k,U,k;S	ah;aj:C	g,k;S	ah;ak:C	N,F;S	ac;al:D	H,U;v(L)(U),U;D	k,Y;A	U,(L)(Y);I$2,H,H;I$4,k,k;W$1,K,K;am:O	K,al;C	N,G;C	L,X;C	f,F;S	a9

TEXT ·Fn29413(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
W$6,H,K;P$3,K;Af	a1;P$6,H;AE	a0;W$7,H,K;P$1,K;Ag	a4;P$9,H;r	a3;C$2,F
A F,r0+16(FP)
R(Q)
a0:C$3,F
A F,r0+16(FP)
R(Q)
a1:P$6,K;Af	a2;P$5,K;Ak	a4;P$12,H;r	a3;C$1,F
A F,r0+16(FP)
R(Q)
a2:P$8,K;Ak	a4;P$15,H;r	a3;C	g,F;S	a5;a3:P$3,H;AE	a6;a4:C$-1,F;a5:
A F,r0+16(FP)
R(Q)
a6:C$4,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn29430(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;A(K)(J),J;w	·_consts+2152(SB),(G,L);I	H,G,G;D	G,G;c(K)(G),G;I	G<<2,J,G;I	L,G,G;D	G,G;C	·_consts+2024(SB),L;I	H,L,L;D	L,L;A(K)(G),G;A(K)(L),L;T	L,a0;C	g,J;S	a2;a0:C	·_consts+2168(SB),L;I	J,L,J;D	J,J;A(K)(J),J;O	J,a1;C$1,J;S	a2;a1:C	·_consts+1992(SB),J;I	H,J,J;D	J,J;c(K)(J),J;P$1,J;AJ	EQ,J;a2:T	J,ab
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,76a;w	·_consts+2072(SB),(J,L);I	H,J,J;D	J,J;I	H,L,L;D	L,L;C	·_consts+2176(SB),N;I	H,N,N;D	N,N;C$243744,X;I	X,H,H;A(K)(J),J;A	J,72a;A(K)(L),J;A	J,68a;A	G,(K)(N);C F,8a;A H,16a;M ·gcasmFwdFn29500(SB);A 24a,F
C	m+0(FP),K
C	32(K),K;C	K,80a;O	F,a3;A	68a,L;A	72a,N;A	76a,X;S	aa;a3:C	·_consts+2184(SB),J
A	l0+8(FP),G
I	G,J,J;D	J,J;A(K)(J),J;P$1,J;r	a4;A	76a,J;A	68a,L;A	72a,N;C	J,X;S	aa;a4:w	·_consts+2192(SB),(J,L);I	G,J,J;D	J,J;A(K)(J),J;I	G,L,L;D	L,L;A(K)(L),L;Al	J,L,J;A	68a,L;A	72a,N;Al	N,L,X;As	J,F0;As	X,F1;FDIVD	F1,F0,F0;A	76a,J;As	J,F1;Am	F1,F0,F0;AA	·gcf64_41dfffffffc00000(SB),F1;Ah	F0,F1;AU	a5;AA	·gcf64_41dfffffffc00000(SB),F0;a5:Ah	F0,F0;AE	a6;C	g,X;S	a9;a6:AA	·gcf64_c1e0000000000000(SB),F1;Ah	F1,F0;AU	a7;C$-2147483648,X;S	a9;a7:AA	·gcf64_41e0000000000000(SB),F1;Ah	F0,F1;AU	a8;C$2147483647,X;S	a9;a8:BC	F0,X;a9:C	·_consts+2176(SB),f;I	G,f,f;D	f,f;A	X,(K)(f);aa:SBFIZ$12,X,$32,F;Al	N,L,K;A	K,H;CBZ H,gcasmdivs548;CMN$1,H;AE gcasmdivs548;SDIV H,F,F;B gcasmdivd548;gcasmdivs548:STP(F,H),8a;M ·gcasmH324(SB);C 24a,F;gcasmdivd548:C	·_consts+2208(SB),K
A	l0+8(FP),J
I	J,K,K;D	K,K;C$2147483647,G;AC	G,F;C$2147483647,G;AB	GE,G,F,G;C	80a,L;A	G,(L)(K);C	J,H;A	76a,G;C	L,K;ab:C	·_consts+2216(SB),F;I	H,F,F;D	F,F;A	G,(K)(F)
R(Q)

TEXT ·Fn29460(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;C	·_consts+2224(SB),J;I	H,J,J;D	J,J;A(K)(J),J;T	J,a0;W$4,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),H
a0:C	·_consts+2224(SB),J;I	H,J,J;D	J,J;A	g,(K)(J);C	·_consts+2232(SB),J;I	H,J,J;D	J,J;A(K)(J),J;T	J,a1;W$4,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),H
a1:C	·_consts+2232(SB),J;I	H,J,J;D	J,J;A	g,(K)(J);C	·_consts+2240(SB),J;I	H,J,J;D	J,J;A(K)(J),J;T	J,a2;W$4,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),K
A	l0+8(FP),H
a2:C	·_consts+2240(SB),F;I	H,F,F;D	F,F;A	g,(K)(F);a3:
R(Q)

TEXT ·Fn29471(SB),$96-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
C	32(F),N;D	J,X;A(N)(X),K;I$8,J,X;D	X,X;A(N)(X),X;I$216,X,f;D	f,f;A(N)(f),f;I$16,J,k;D	k,k;A(N)(k),G;C	·_consts+2248(SB),k;I	X,k,X;D	X,X;A(N)(X),X;I$76,X,X;D	X,X;c(N)(X),L;I$1228,f,J;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn29472(SB);C 40a,F
C	m+0(FP),N
C	32(N),N
A	l2+16(FP),X
I$56,X,f;D	f,f;C	F,(N)(f);I$88,X,X;D	X,X;C(N)(X),f;I	f,F,f;C	f,(N)(X)
R(Q)

TEXT ·Fn29508(SB),$96-36
E
C m+0(FP),F
AA l0+8(FP),F0
A l1+16(FP),H
A l2+20(FP),K
A l3+24(FP),J
S	a1;a0:Ah	F0,F1;CSINC	PL,K,G,K;AB	MI,J,G,J;a1:P	K,J;Ak	a6;A	K,76a;A	J,72a;I	J,K,G;Av$1,G,$31,G;P$8,H;AE	a4;P$10,H;AE	a3;P$12,H;AE	a2;AA$(-1.0),F1;S	a0;a2:AA	·gcf64_3f90000000000000(SB),F1;S	a5;a3:AA	·gcf64_3fb0000000000000(SB),F1;S	a5;a4:AA$(0.25),F1;a5:A	G,68a;AA	F1,80a;C	g,K;C	H,J;C	G,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn27029(SB);A 32a,F;As	F,F0;AA	80a,F1;Am	F0,F1,F0
C	m+0(FP),F
A	l1+16(FP),H
A	76a,K;A	72a,J;A	68a,G;AA	F0,F1
AA	l0+8(FP),F0
S	a0;a6:C	K,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn2951(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	J,48a;W$64,J,H;A	H,52a;A	H,80(F);C F,8a;V(H,K),16a;M ·gcasmFwdFn2950(SB)
C	m+0(FP),J
C	32(J),G;A	48a,L;W$40,L,N;D	N,N;C(G)(N),N
A	l0+8(FP),X
I$24,X,f;D	f,f;C	N,(G)(f);W$48,L,N;D	N,N;C(G)(N),N;I$16,X,f;D	f,f;C	N,(G)(f);W$56,L,N;D	N,N;C(G)(N),N;I$8,X,f;D	f,f;C	N,(G)(f);A	52a,N;D	N,N;C(G)(N),N;D	X,X;C	N,(G)(X);A	L,80(J)
R(Q)

TEXT ·Fn29512(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
C	32(F),J;C	·_consts+2256(SB),G;I	H,G,G;D	G,G;A(J)(G),G;T	G,a0
A	H,l0+8(FP)
C	K,l1+16(FP)
C	J,64a;C	·_consts+2264(SB),K;I	H,K,K;D	K,K;A(J)(K),K;D	G,J;Ar	J,K,F;C$100,H;CBZ H,gcasmdivs96;CMN$1,H;AE gcasmdivs96;SDIV H,F,F;B gcasmdivd96;gcasmdivs96:STP(F,H),8a;M ·gcasmH324(SB);C 24a,F;gcasmdivd96:
C	l1+16(FP),K
AC	K,F;AB	GT,K,F,K
A	l0+8(FP),H
C	64a,J;a0:C	·_consts+2272(SB),G;I	H,G,H;D	H,H;A(J)(H),H;AC	H,K;AB	LT,K,H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn29518(SB),$96-52
E
C m+0(FP),F
AA l0+8(FP),F0
AA l1+16(FP),F1
AA l2+24(FP),F2
AA l3+32(FP),F3
A l4+40(FP),H
Am	F0,F1,F1;BD	F1,F2,F1;Am	F0,F1,F1;BD	F1,F3,F1;Am	F0,F1,F1;Ah	F0,F1;BMI	a0;AA	F0,F1;a0:AA	·gcf64_4000000000000000(SB),F0;Ah	F0,F1;Ag	a1
C	F,m+0(FP)
A	H,l4+40(FP)
AA	F1,80a;C	g,K;C$255,J;S	a4;a1:C	g,F;a2:
A F,r0+48(FP)
R(Q)
a3:A	J,72a;A	K,76a;I	J,K,J;Av$1,J,$31,J;A	J,68a;C	H,K;C	J,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn29485(SB);AA 24a,F0;AK$0;AA	80a,F1;Ah	F1,F0;A	76a,J;A	68a,G;CSINC	PL,J,G,K;A	72a,J;AB	MI,J,G,J
C	m+0(FP),F
A	l4+40(FP),H
a4:P	J,K;Aw	a3;C	K,F;S	a2

TEXT ·Fn2952(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	J,48a;W$64,J,H;A	H,52a;A	H,80(F);C F,8a;V(H,K),16a;M ·gcasmFwdFn2950(SB)
C	m+0(FP),J
C	32(J),G;A	48a,L;W$40,L,N;D	N,N;A(G)(N),N
A	l0+8(FP),X
I$24,X,f;D	f,f;A	N,(G)(f);W$48,L,N;D	N,N;C(G)(N),N;I$16,X,f;D	f,f;C	N,(G)(f);W$56,L,N;D	N,N;C(G)(N),N;I$8,X,f;D	f,f;C	N,(G)(f);A	52a,N;D	N,N;C(G)(N),N;D	X,X;C	N,(G)(X);A	L,80(J)
R(Q)

TEXT ·Fn29521(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	g,J;S	a1;a0:D	H,N;A	L,(G)(N);I$4,H,H;I$1,J,J;a1:P$256,J;AE	aa;A	H,72a;P$8,K;AE	a4;P$10,K;AE	a3;P$12,K;AE	a2;AA$(-1.0),F0;S	a6;a2:AA	·gcf64_3f90000000000000(SB),F0;S	a5;a3:AA	·gcf64_3fb0000000000000(SB),F0;S	a5;a4:AA$(0.25),F0;a5:A	J,76a;AA	F0,80a;C	J,H;C	K,J;C	g,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn27029(SB);A 32a,F;As	F,F0;AA	80a,F1;Am	F0,F1,F0
C	m+0(FP),F
C	32(F),G;A	72a,H
A	l1+12(FP),K
A	76a,J;a6:AA	·gcf64_3fa566cf41f212d7(SB),F1;Am	F0,F1,F0;AA	·gcf64_4003491d14e3bcd3(SB),F2;BD	F2,F0,F0;Ah	F0,F0;AE	a7;C	g,L;S	a0;a7:AA	·gcf64_c1e0000000000000(SB),F3;Ah	F3,F0;AU	a8;C$-2147483648,L;S	a0;a8:AA	·gcf64_41e0000000000000(SB),F4;Ah	F0,F4;AU	a9;C$2147483647,L;S	a0;a9:BC	F0,L;S	a0;aa:
R(Q)

TEXT ·Fn29532(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;D	H,N;c(L)(N),N;C$253,X;Ad	X,N;r	a0;C$1,H;S	a2;a0:T	J,a1;P$2,G;AJ	LT,H;S	a2;a1:I$16,H,G;D	G,G;A(L)(G),G;n$7,G,G;P$1,G;AJ	EQ,H;a2:P$0,J;C$1,J;AB	NE,H,J,G;P$0,K;AB	NE,G,H,H;P$1,K;AB	EQ,J,H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn29536(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;I$76,K,N;D	N,N;C	·_consts+2280(SB),X;I	H,X,X;D	X,X;c(L)(X),X;A(L)(N),N;T	X,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,l3+20(FP)
C	L,80a;A	N,76a;I$72,K,G;D	G,G;A(L)(G),K;C	J,H;C	X,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l3+20(FP),G
C	80a,L;A	76a,N;a0:C	·_consts+2288(SB),X;I	H,X,X;D	X,X;c(L)(X),J;T	J,a1;C	G,H;C	N,K;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);a1:
R(Q)

TEXT ·Fn29579(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	K,a2;C	32(F),J;I$16,K,G;P$7,H;Ak	a0;D	G,G;q(J)(G),G;I$17,K,K;D	K,K;q(J)(K),K;P$0,K;Ak	a3;P$5,G;AJ	LT,L;P$5,K;AJ	HS,N;Ad	N,L;r	a4;C	g,F;S	a6;a0:n$255,H,H;D	G,G;c(J)(G),G;P	H,G;AE	a1;I$17,K,K;D	K,K;c(J)(K),K;P	H,K;AJ	EQ,F
A F,r0+16(FP)
R(Q)
a1:C$1,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:q	G,K;P	K,H;AJ	EQ,F
A F,r0+16(FP)
R(Q)
a4:I	K<<2,G,K;W$13,K,G;S	a3;a5:I$1,F,F;a6:P$9,F;AE	a4;C	·_consts+2296(SB),L;I	F,L,L;D	L,L;c(J)(L),L;n$255,G,N;P	N,L;r	a5;C	·_consts+2304(SB),L;I	F,L,L;D	L,L;c(J)(L),L;n$255,K,N;P	N,L;r	a5;I$20,F,G;S	a3

TEXT ·Fn29591(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,H,G;D	G,G;C(J)(G),G;I$8,K,L;D	L,L;C(J)(L),L;AC	G,L;r	a1;D	H,H;A(J)(H),H;D	K,K;A(J)(K),K;P	H,K;r	a0;C	g,H;S	a2;a0:C$1,H;C$-1,K;AB	LT,H,K,F
A F,r0+16(FP)
R(Q)
a1:C$1,H;C$-1,K;AB	LT,H,K,H;a2:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn29602(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$4056,H,J;D	J,J;I$4060,H,H;D	H,H;A(K)(J),J;A(K)(H),H;T	H,a0;I$155,H,H;D	H,H;v(K)(H),H;u$6,H,$1,H;S	a1;a0:C	g,H;a1:T	J,a2;I$155,J,J;D	J,J;v(K)(J),K;u$6,K,$1,K;S	a3;a2:C	g,K;a3:I	H,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn29635(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$8,H,H;C	g,F;S	a1;a0:I$1,F,F;I$12,H,H;a1:P$3,F;AE	a2;D	H,J;A(K)(J),G;O	G,a0;C$1,H;A	H,(K)(J)
A F,r0+16(FP)
R(Q)
a2:C$-1,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn2966(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	G,64a;I$24,H,H;C	g,K;C$80,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB)
A	l0+8(FP),G
I$16,G,L;D	L,L;C$-1110518062304271993,N;C	64a,X;C	N,(X)(L);I$8,G,L;D	L,L;C$-81985529216486896,N;C	N,(X)(L);D	G,L;C$81985529216486895,N;C	N,(X)(L);I$100,G,G;D	G,G;C$1,L;q	L,(X)(G)
R(Q)

TEXT ·Fn2972(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),J
q(F),AI;AC$2,K;AE	a0;C$-1,F;S	a1;a0:
C	F,m+0(FP)
C	32(F),G;I$4,H,L;D	L,L;A(G)(L),G;A	G,68a;C	J,K;C$8805131,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn3001(SB);A 32a,F;O	F,a1
C	m+0(FP),H
C	32(H),H;A	68a,K;I$96,K,K;D	K,K;A(H)(K),H;P$64,H;C$-2000,H;AB	HS,H,g,F;a1:
A F,r0+32(FP)
R(Q)

TEXT ·Fn2981(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),H;I$40,K,G;D	G,G;C(H)(G),G;I$40,J,L;D	L,L;C	G,(H)(L);I$32,K,G;D	G,G;C(H)(G),G;I$32,J,L;D	L,L;C	G,(H)(L);I$24,K,G;D	G,G;C(H)(G),G;I$24,J,L;D	L,L;C	G,(H)(L);I$16,K,G;D	G,G;C(H)(G),G;I$16,J,L;D	L,L;C	G,(H)(L);I$8,K,G;D	G,G;C(H)(G),G;I$8,J,L;D	L,L;C	G,(H)(L);D	K,K;C(H)(K),K;D	J,J;C	K,(H)(J);C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn2982(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),J
q(F),AI;AC$2,K;AE	a0;C$-1,F;S	a1;a0:
C	F,m+0(FP)
C	32(F),G;I$4,H,L;D	L,L;A(G)(L),G;A	G,68a;C	J,K;C$8794541,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn3001(SB);A 32a,F;O	F,a1
C	m+0(FP),H
C	32(H),H;A	68a,K;I$40,K,K;D	K,K;A(H)(K),H;P$16,H;C$-2000,H;AB	HS,H,g,F;a1:
A F,r0+32(FP)
R(Q)

TEXT ·Fn29839(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$2404,H,J;D	J,J;C	J,56a;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;C	56a,J;C	g,(K)(J)
A	l0+8(FP),J
I$2388,J,J;D	J,J;A(K)(J),H;T	H,a1;C	J,56a;I$20,H,G;D	G,G;A(K)(G),L;T	L,a0;A	H,52a;C	G,64a;A	L,48a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn29818(SB)
C	m+0(FP),F
A	48a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;A	52a,H;C	64a,G;a0:A	g,(K)(G);C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),K;C	56a,J;a1:A	g,(K)(J)
R(Q)

TEXT ·Fn29868(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;P$0,K;Ak	a0;C	32(F),J;I$1,K,K;S	a3;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:I$1,H,H;a3:D	H,G;c(J)(G),G;P$255,G;r	a4;W$1,K,K;P$2,K;AT	a2;C	g,F;S	a1;a4:C$1,F;S	a1

TEXT ·Fn29869(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;P$0,K;Ak	a0;C	32(F),J;I$1,K,K;S	a3;a0:C	g,F;a1:
A F,r0+16(FP)
R(Q)
a2:I$4,H,H;a3:D	H,G;c(J)(G),G;P$255,G;r	a4;W$1,K,K;P$2,K;AT	a2;C	g,F;S	a1;a4:C$1,F;S	a1

TEXT ·Fn2987(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),J
q(F),AI;AC$2,K;AE	a0;C$-1,F;S	a1;a0:
C	F,m+0(FP)
C	32(F),G;I$4,H,L;D	L,L;A(G)(L),G;A	G,68a;C	J,K;C$8685600,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn3001(SB);A 32a,F;O	F,a1
C	m+0(FP),H
C	32(H),H;A	68a,K;I$72,K,K;D	K,K;A(H)(K),H;P$32,H;C$-2000,H;AB	HS,H,g,F;a1:
A F,r0+32(FP)
R(Q)

TEXT ·Fn29887(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),F;w	·_consts+2312(SB),(N,X);w	·_consts+2328(SB),(f,k);A(F)(N),N;A(F)(X),X;A(F)(f),f;A(F)(k),k;I$4,H,U;C$17,Y;S	a1;a0:I	U,K,U;a1:W$2,U,Z;D	Z,Z;c(F)(Z),d;I$1,U,j;D	j,j;c(F)(j),s;W	s,d,z;I	k,z,y;D	y,y;c(F)(y),y;W$1,U,AP;D	AP,AP;c(F)(AP),AL;D	U,AM;c(F)(AM),AQ;W	AQ,AL,AN;I	k,AN,AN;D	AN,AN;c(F)(AN),AN;I	J,J,Aa;AG$1,Aa,Aa;I	AN<<2,y,y;P	Aa,y;Af	a3;W$4,U,y;D	y,y;c(F)(y),y;W$3,U,AN;D	AN,AN;c(F)(AN),AN;W	AN,y,y;I	k,y,y;D	y,y;c(F)(y),y;P	y,G;Aw	a3;W	d,AN,y;I	k,y,y;D	y,y;c(F)(y),y;P	y,G;AW	a3;W	AL,d,y;I	k,y,y;D	y,y;c(F)(y),y;P	y,G;AW	a3;I$3,U,AN;D	AN,AN;c(F)(AN),AN;I$2,U,AD;D	AD,AD;c(F)(AD),AD;W	AD,AN,AN;I	k,AN,AN;D	AN,AN;c(F)(AN),AN;P	AN,G;AW	a3;W	s,AD,AN;I	k,AN,AN;D	AN,AN;c(F)(AN),AN;P	AN,G;AW	a3;W	AQ,s,AN;I	k,AN,AN;D	AN,AN;c(F)(AN),AN;P	AN,G;AW	a3;W	AL,AQ,AD;I	AD<<1,AD,AD;P	y,L;AJ	GE,y;P	AN,L;AJ	HS,AN;Ad	y,AN;r	a2;I	N,z,Z;D	Z,Z;q(F)(Z),Z;I	Z,AD,Z;I$4,Z,d;A	d,d;I	d->3,f,d;D	d,d;q(F)(d),d;I$3,Z,Z;A	Z,Z;I	Z->3,f,Z;D	Z,Z;q(F)(Z),Z;I	X,AL,j;I	j,Z,Z;D	Z,Z;c(F)(Z),Z;q	Z,(F)(AP);W	d,AQ,Z;I	X,Z,Z;D	Z,Z;c(F)(Z),Z;q	Z,(F)(AM);S	a3;a2:I$3,AD,z;A	z,z;I	z->3,f,z;D	z,z;q(F)(z),z;I$4,AD,y;A	y,y;I	y->3,f,y;D	y,y;q(F)(y),y;I$1,y,AN;A	AN,AN;I	AN->1,X,AD;I	d,AD,d;D	d,d;c(F)(d),d;q	d,(F)(Z);I	X,AL,Z;I	Z,z,Z;D	Z,Z;c(F)(Z),Z;q	Z,(F)(AP);W	y,AQ,Z;I	X,Z,Z;D	Z,Z;c(F)(Z),Z;q	Z,(F)(AM);W	AN->1,s,Z;I	Z,X,Z;D	Z,Z;c(F)(Z),Z;q	Z,(F)(j);a3:W$1,Y,Y;P$1,Y;AU	a0;w	·_consts+2312(SB),(J,N);w	·_consts+2328(SB),(X,f);A(F)(J),J;A(F)(N),N;A(F)(X),X;A(F)(f),f;I$8,H,k;C$17,U;S	a5;a4:I	k,K,k;a5:W$2,k,Y;D	Y,Y;c(F)(Y),Z;I$1,k,d;D	d,d;c(F)(d),j;W	j,Z,s;I	f,s,z;D	z,z;c(F)(z),z;W$1,k,y;D	y,y;c(F)(y),AP;D	k,AL;c(F)(AL),AM;W	AM,AP,AQ;I	f,AQ,AQ;D	AQ,AQ;c(F)(AQ),AQ;I	AQ<<2,z,z;P	Aa,z;Af	a7;W$4,k,z;D	z,z;c(F)(z),z;W$3,k,AQ;D	AQ,AQ;c(F)(AQ),AQ;W	AQ,z,z;I	f,z,z;D	z,z;c(F)(z),z;P	z,G;Aw	a7;W	Z,AQ,z;I	f,z,z;D	z,z;c(F)(z),z;P	z,G;AW	a7;W	AP,Z,z;I	f,z,z;D	z,z;c(F)(z),z;P	z,G;AW	a7;I$3,k,AQ;D	AQ,AQ;c(F)(AQ),AQ;I$2,k,AN;D	AN,AN;c(F)(AN),AN;W	AN,AQ,AQ;I	f,AQ,AQ;D	AQ,AQ;c(F)(AQ),AQ;P	AQ,G;AW	a7;W	j,AN,AQ;I	f,AQ,AQ;D	AQ,AQ;c(F)(AQ),AQ;P	AQ,G;AW	a7;W	AM,j,AQ;I	f,AQ,AQ;D	AQ,AQ;c(F)(AQ),AQ;P	AQ,G;AW	a7;W	AP,AM,AN;I	AN<<1,AN,AN;P	z,L;AJ	GE,z;P	AQ,L;AJ	HS,AQ;Ad	z,AQ;r	a6;I	J,s,Y;D	Y,Y;q(F)(Y),Y;I	Y,AN,Y;I$4,Y,Z;A	Z,Z;I	Z->3,X,Z;D	Z,Z;q(F)(Z),Z;I$3,Y,Y;A	Y,Y;I	Y->3,X,Y;D	Y,Y;q(F)(Y),Y;I	N,AP,d;I	d,Y,Y;D	Y,Y;c(F)(Y),Y;q	Y,(F)(y);W	Z,AM,Y;I	N,Y,Y;D	Y,Y;c(F)(Y),Y;q	Y,(F)(AL);S	a7;a6:I$3,AN,s;A	s,s;I	s->3,X,s;D	s,s;q(F)(s),s;I$4,AN,z;A	z,z;I	z->3,X,z;D	z,z;q(F)(z),z;I$1,z,AQ;A	AQ,AQ;I	AQ->1,N,AN;I	Z,AN,Z;D	Z,Z;c(F)(Z),Z;q	Z,(F)(Y);I	N,AP,Y;I	Y,s,Y;D	Y,Y;c(F)(Y),Y;q	Y,(F)(y);W	z,AM,Y;I	N,Y,Y;D	Y,Y;c(F)(Y),Y;q	Y,(F)(AL);W	AQ->1,j,Y;I	Y,N,Y;D	Y,Y;c(F)(Y),Y;q	Y,(F)(d);a7:W$1,U,U;P$1,U;AU	a4;w	·_consts+2312(SB),(J,N);w	·_consts+2328(SB),(X,f);A(F)(J),J;A(F)(N),N;A(F)(X),X;A(F)(f),f;I$12,H,H;C$17,k;S	a9;a8:I	H,K,H;a9:W$2,H,U;D	U,U;c(F)(U),Y;I$1,H,Z;D	Z,Z;c(F)(Z),d;W	d,Y,j;I	f,j,s;D	s,s;c(F)(s),s;W$1,H,z;D	z,z;c(F)(z),y;D	H,AP;c(F)(AP),AL;W	AL,y,AM;I	f,AM,AM;D	AM,AM;c(F)(AM),AM;I	AM<<2,s,s;P	Aa,s;Af	ab;W$4,H,s;D	s,s;c(F)(s),s;W$3,H,AM;D	AM,AM;c(F)(AM),AM;W	AM,s,s;I	f,s,s;D	s,s;c(F)(s),s;P	s,G;Aw	ab;W	Y,AM,s;I	f,s,s;D	s,s;c(F)(s),s;P	s,G;AW	ab;W	y,Y,s;I	f,s,s;D	s,s;c(F)(s),s;P	s,G;AW	ab;I$3,H,AM;D	AM,AM;c(F)(AM),AM;I$2,H,AQ;D	AQ,AQ;c(F)(AQ),AQ;W	AQ,AM,AM;I	f,AM,AM;D	AM,AM;c(F)(AM),AM;P	AM,G;AW	ab;W	d,AQ,AM;I	f,AM,AM;D	AM,AM;c(F)(AM),AM;P	AM,G;AW	ab;W	AL,d,AM;I	f,AM,AM;D	AM,AM;c(F)(AM),AM;P	AM,G;AW	ab;W	y,AL,AQ;I	AQ<<1,AQ,AQ;P	s,L;AJ	GE,s;P	AM,L;AJ	HS,AM;Ad	s,AM;r	aa;I	J,j,U;D	U,U;q(F)(U),U;I	U,AQ,U;I$4,U,Y;A	Y,Y;I	Y->3,X,Y;D	Y,Y;q(F)(Y),Y;I$3,U,U;A	U,U;I	U->3,X,U;D	U,U;q(F)(U),U;I	N,y,Z;I	Z,U,U;D	U,U;c(F)(U),U;q	U,(F)(z);W	Y,AL,U;I	N,U,U;D	U,U;c(F)(U),U;q	U,(F)(AP);S	ab;aa:I$3,AQ,j;A	j,j;I	j->3,X,j;D	j,j;q(F)(j),j;I$4,AQ,s;A	s,s;I	s->3,X,s;D	s,s;q(F)(s),s;I$1,s,AM;A	AM,AM;I	AM->1,N,AQ;I	Y,AQ,Y;D	Y,Y;c(F)(Y),Y;q	Y,(F)(U);I	N,y,U;I	U,j,U;D	U,U;c(F)(U),U;q	U,(F)(z);W	s,AL,U;I	N,U,U;D	U,U;c(F)(U),U;q	U,(F)(AP);W	AM->1,d,U;I	U,N,U;D	U,U;c(F)(U),U;q	U,(F)(Z);ab:W$1,k,k;P$1,k;AU	a8
R(Q)

TEXT ·Fn29928(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,K,G;D	G,G;A(J)(G),G;D	H,H;A(J)(H),H;l	H,G,L;u$1,L,$31,L;n	G,H,H;D	K,K;A(J)(K),K;C$2139062143,J;n	J,L,G;I	G,H,H;l	K,H,G;u$1,G,$31,G;n	J,G,J;n	K,H,H;I	J,H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn30082(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;P$0,J;Ak	a0;C	32(F),G;C	g,F;S	a3;a0:C	g,F;a1:
A F,r0+24(FP)
R(Q)
a2:I$4,H,H;I$4,K,K;C	L,F;a3:D	H,L;A(G)(L),L;D	K,N;A(G)(N),N;P	L,N;r	a1;I$1,F,L;P	L,J;r	a2;C	J,F;S	a1

TEXT ·Fn30104(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$4,H,K;D	K,K;A(F)(K),J;D	J,J;A(F)(J),J;O	J,a0;C	g,L;C	g,G;S	a1;a0:I$4,J,G;D	G,G;A(F)(G),G;I$8,J,L;D	L,L;A(F)(L),L;I	L<<3,G,L;a1:I$8,H,N;D	N,N;A	L,(F)(N);D	H,H;A	G,(F)(H);A	J,(F)(K)
R(Q)

TEXT ·Fn30136(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;AR$56,H;AE	a0
A	H,l0+8(FP)
I$56,H,J;A	J,48a;I$72,H,J;D	J,J;C	J,64a;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),J
I$80,J,G;D	G,G;C	g,(K)(G);C	64a,G;C	g,(K)(G);I$64,J,G;D	G,G;C	g,(K)(G);A	48a,G;D	G,G;C	g,(K)(G);C	J,H;a0:I$52,H,J;D	J,J;A(K)(J),G;P$0,G;Ak	a1;C	J,64a;I$88,H,G;C	g,H;S	a3;a1:
R(Q)
a2:I$32,G,G;C	L,H;a3:T	G,a4;A	H,44a;A	G,52a;I$16,G,J;D	J,J;C	J,56a;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;A	52a,J;I$24,J,G;D	G,G;C	g,(K)(G);C	56a,G;C	g,(K)(G);I$8,J,G;D	G,G;C	g,(K)(G);D	J,G;C	g,(K)(G);A	44a,H;C	J,G;C	64a,J;a4:I$1,H,L;A(K)(J),N;P	L,N;Af	a2;S	a1

TEXT ·Fn30188(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$64,H,J;D	J,J;A(K)(J),G;I$56,H,L;D	L,L;A(K)(L),N;P	G,N;Af	a0;C	g,G;S	a4;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,64a;C	L,56a;C	g,G;S	a2;a1:
A	l0+8(FP),H
C	X,G;a2:I$24,H,N;D	N,N;A(K)(N),K;P$0,K;Af	a4;A	G,52a;C F,8a;A H,16a;M ·gcasmFwdFn29970(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),K;C	64a,J;A(K)(J),G;C	56a,L;A(K)(L),N;A	52a,X;I$1,X,X;P	G,N;Af	a1;C	X,G;S	a4;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	G,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn30193(SB),$64-28
E
C m+0(FP),F
C l0+8(FP),H
A l1+16(FP),K
CBZ	H,a1;D	K,J;Ar	J,H,G;C$2147418112,L;UDIV	H,L,L;C$4294967295,N;AC	N,G;Ag	a0;C	g,F;S	a2;a0:AC	L,J;Ag	a1;C	g,F;S	a2;a1:Al	H,K,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;a2:
A F,r0+24(FP)
R(Q)

TEXT ·Fn30194(SB),$80-28
E
C m+0(FP),F
C l0+8(FP),H
A l1+16(FP),K
q(F),AI;CBZ	H,a1;D	K,J;Ar	J,H,G;C$2147418112,L;UDIV	H,L,L;C$4294967295,N;AC	N,G;Ag	a0;C	g,F;S	a4;a0:AC	L,J;Ag	a1;C	g,F;S	a4;a1:O	H,a2;C	g,K;S	a3;a2:AG	K,H,J;UMULL	K,H,K;P$65536,J;AW	a3;An$32,K,J;P$0,J;C$-1,J;AB	NE,J,K,K;a3:
C	F,m+0(FP)
A	K,68a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;T	F,a4
C	m+0(FP),G
C	32(G),L;W$4,F,N;D	N,N;c(L)(N),L;Ad$3,L;AE	a4;A	68a,H;T	H,a4;A	F,64a;C	g,K;C	H,J;C	F,H;C	G,F;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	64a,F;a4:
A F,r0+24(FP)
R(Q)

TEXT ·Fn30354(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),L;W$32,G,G;A	G,80(F);I$4,H,G;D	G,G;A(L)(G),G;D	G,G;A(L)(G),G;w	56(F),(L,N);AC	N,G;AH	a3;I	G<<4,L,G;w(G),(G,t);C	Ty2(SB),L;AC	L,G;r	a2
C	F,m+0(FP)
C(t),G;C	g,K;C$280,J;M(G)
C	m+0(FP),G
A	40(G),L;T	L,a1;C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(G),H;I$276,F,K;D	K,K;A	g,(H)(K);A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+16(FP)
R(Q)
a2:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn3055(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
C	32(F),L;I$16,K,X;D	X,X;A(L)(X),X;P$63,X;AU	a2;C$20,X;Ad	X,N;AE	a0
C	F,m+0(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
C$8437640,H;C$8192,K;C$9043985,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),N;O	N,a1;C	32(L),L
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
a0:I	J,G,H;D	H,H;I$20,K,J;P$0,K;AB	NE,J,g,K;A	K,(L)(H);C	g,F;S	a3;a1:C	g,F
A F,r0+32(FP)
R(Q)
a2:C$-1,F;a3:
A F,r0+32(FP)
R(Q)

TEXT ·Fn3056(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
C	32(F),L;I$16,K,X;D	X,X;A(L)(X),X;P$63,X;AU	a2;C$20,X;Ad	X,N;AE	a0
C	F,m+0(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
C$8437640,H;C$8192,K;C$9043942,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),N;O	N,a1;C	32(L),L
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
a0:I	J,G,H;D	H,H;I$20,K,J;P$0,K;AB	NE,J,g,K;A	K,(L)(H);C	g,F;S	a3;a1:C	g,F
A F,r0+32(FP)
R(Q)
a2:C$-1,F;a3:
A F,r0+32(FP)
R(Q)

TEXT ·Fn3057(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
C	32(F),L;I$16,K,X;D	X,X;A(L)(X),X;P$63,X;AU	a2;C$20,X;Ad	X,N;AE	a0
C	F,m+0(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
C$8437640,H;C$8192,K;C$9044027,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),N;O	N,a1;C	32(L),L
A	l1+12(FP),K
A	l2+16(FP),J
A	l3+20(FP),G
a0:I	J,G,H;D	H,H;I$20,K,J;P$0,K;AB	NE,J,g,K;A	K,(L)(H);C	g,F;S	a3;a1:C	g,F
A F,r0+32(FP)
R(Q)
a2:C$-1,F;a3:
A F,r0+32(FP)
R(Q)

TEXT ·Fn30738(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,H;A(K)(H),H;D	H,J;c(K)(J),J;T	J,a0;I$1,H,H;C	g,F;S	a2;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:I$1,H,H;C	L,J;a2:AY$5,F,G;W	F,G,G;D	H,L;c(K)(L),L;q	J,J;I	J,G,F;O	L,a1
A F,r0+16(FP)
R(Q)

TEXT ·Fn30823(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$36,H,J;D	J,J;A(K)(J),J;I$32,H,H;D	H,H;A(K)(H),G;I$1,G,L;P	L,J;Ag	a0;D	G,J;v(K)(J),J;u$8,J,$24,L;AG	J<<8,L,J;I$2,G,G;S	a1;a0:C	g,J;a1:A	G,(K)(H);n$65535,J,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn30825(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$36,H,J;D	J,J;A(K)(J),J;I$32,H,H;D	H,H;A(K)(H),G;I$3,G,L;P	L,J;Ag	a0;D	G,J;A(K)(J),J;AO$16,J,L;l	J,L,L;C$4278255360,N;n	N,L,L;AO$8,J,J;l	L>>8,J,J;I$4,G,G;S	a1;a0:C	g,J;a1:A	G,(K)(H);C	J,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn30843(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a1;T	K,a1;C	32(F),J;D	H,G;A(J)(G),L;T	L,a0
C	F,m+0(FP)
A	K,l1+12(FP)
C	G,48a;S	a3;a0:C	g,(J)(G);a1:
R(Q)
a2:
A	l1+12(FP),K
C	48a,G;C	H,L;a3:I$4,L,N;D	N,N;A(J)(N),N;I$8,K,X;D	X,X;A(J)(X),J;w	56(F),(X,f);AC	f,J;AH	a6;I	J<<4,X,J;w(J),(J,t);C	Ty8(SB),H;AC	H,J;r	a5;A	N,44a;C(t),J;C	K,H;C	L,K;M(J)
C	m+0(FP),F
A	40(F),J;O	J,a4;C	32(F),J;A	44a,H;O	H,a2;C	48a,G;S	a0;a4:
R(Q)
a5:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);AK$0

TEXT ·Fn30851(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$72,K,L;D	L,L;A(G)(L),L;C$1651078259,N;P	N,L;r	a1;I$100,K,L;D	L,L;C(G)(L),L;I$20,H,N;D	N,N;C	L,(G)(N);D	H,L;A(G)(L),L;I$28,H,J;AR$28,H;AE	a0;I$44,H,N;D	N,N;C	g,(G)(N);I$36,H,N;D	N,N;C	g,(G)(N);D	J,N;C	g,(G)(N);a0:
C	F,m+0(FP)
I$76,K,K;C	L,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn30849(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a2;C	g,F
A F,r0+16(FP)
R(Q)
a1:C$18,F;a2:
A F,r0+16(FP)
R(Q)

TEXT ·Fn30854(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;I$20,H,J;D	J,J;A(F)(J),J;D	K,G;AY$6,J,L;A	L,(F)(G);I$24,H,G;D	G,G;A(F)(G),G;I$12,K,L;D	L,L;AY$6,G,N;A	N,(F)(L);I$32,H,L;D	L,L;A(F)(L),L;I$8,K,N;D	N,N;I	L,J,J;AY$6,J,J;A	J,(F)(N);I$28,H,H;D	H,H;A(F)(H),H;I$4,K,K;D	K,K;W	H,G,H;AY$6,H,H;A	H,(F)(K)
R(Q)

TEXT ·Fn30908(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;C$1,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn30909(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a1;O	F,a2
A	l1+12(FP),F
T	F,a0;C	32(L),H
A	l2+16(FP),J
S	a4;a0:C	g,F;S	a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:
A F,r0+24(FP)
R(Q)
a3:W$1,F,F;I$4,J,J;a4:D	J,K;A(H)(K),K;O	K,a5;P$1,F;r	a3;C	g,F;S	a2;a5:C$-2,F;S	a2

TEXT ·Fn30938(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$936,H,G;D	G,G;A(J)(G),L;T	L,a0
C	F,m+0(FP)
C	G,48a;A	L,44a;I$44,L,G;D	G,G;q	g,(J)(G);I$40,L,G;D	G,G;A	g,(J)(G);I$100,H,G;D	G,G;I$104,H,N;D	N,N;A(J)(N),H;I$48,L,K;A(J)(G),J;A	J,40a;C F,8a;V(H,K),16a;M ·gcasmFwdFn30820(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;A	40a,H;A	44a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn30730(SB)
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),F;C	48a,H;A	g,(F)(H);a0:
R(Q)
a1:
R(Q)

TEXT ·Fn3094(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a4;C	32(F),J;A	80(F),G;W$16,G,L;A	L,80(F);W$4,G,L;D	L,L;A	g,(J)(L);W$4,G,L;D	L,L;A(J)(L),N;P$0,N;Af	a0;I$4,H,N;D	N,N;A(J)(N),N;C$657779934,X;P	X,N;AE	a1;C$3,N;A	N,(J)(L);a0:C	g,H;a1:T	H,a3;D	H,L;A(J)(L),L;I$4,L,L;D	L,L;A(J)(L),J;w	56(F),(L,N);AC	N,J;AH	a6;I	J<<4,L,J;w(J),(J,t);C	Ty3(SB),L;AC	L,J;r	a5
C	F,m+0(FP)
A	G,36a;C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a2;C	K,F;A	36a,G;S	a3;a2:
R(Q)
a3:A	G,80(F);a4:
R(Q)
a5:C	J,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);AK$0

TEXT ·Fn31063(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$600,H,J;D	J,J;A(G)(J),J;O	J,a1;C$11,H;S	a2;a1:I$4,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn31065(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$600,H,J;D	J,J;A(G)(J),J;O	J,a1;C	g,H;S	a2;a1:I$12,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;P$0,F;AJ	NE,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn31081(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;D	H,N;c(L)(N),N;T	N,a2;I$8,H,N;D	N,N;A(L)(N),N;P	N,K;r	a1;I$12,H,K;D	K,K;A(L)(K),K;P	K,J;r	a0;T	J,a4;I$16,H,H;D	H,H;A(L)(H),H;AY$2,J,K;O	K,a7;C	g,F;S	a5;a0:C$1,F;S	a3;a1:C$1,F;S	a3;a2:C$1,F;a3:
A F,r0+24(FP)
R(Q)
a4:C	g,F;S	a3;a5:T	F,a4;C$1,F;S	a3;a6:W$1,K,K;I$1,G,G;I$1,H,H;a7:D	G,J;c(L)(J),J;D	H,N;c(L)(N),N;P	J,N;r	a8;P$1,K;r	a6;C	g,F;S	a5;a8:W	N,J,F;S	a5

TEXT ·Fn31141(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;A	80(F),G;A	G,68a;W$16,G,L;A	L,80(F);D	H,L;A(J)(L),L;I$504,L,L;D	L,L;A(J)(L),H;W$4,G,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn30771(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;O	F,a0;C	32(J),H;A	68a,K;W$4,K,G;D	G,G
A	l0+8(FP),L
I$44,L,L;D	L,L;A(H)(G),G;A	G,(H)(L);T	G,a1;D	G,L;A(H)(L),L;T	L,a1;I$96,L,N;D	N,N;A(H)(N),N;T	N,a1;I$88,L,L;D	L,L;A	G,(H)(L);S	a1;a0:A	68a,K;a1:A	K,80(J)
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn31170(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,G;A(J)(G),G;I$88,G,L;D	L,L;A(J)(L),L;I$32,G,N;D	N,N;A(J)(N),N;I	K<<4,N,K;I$8,K,N;D	N,N;A(J)(N),N;I$32,N,X;u$6,X,$26,X;I$12,L,f;D	f,f;AV	X,(J)(f);I$12,K,X;D	X,X;A(J)(X),X;I$32,X,f;u$6,f,$26,f;I$14,L,k;D	k,k;AV	f,(J)(k);I$8,G,f;D	f,f;c(J)(f),f;AZ$0,f,a2;I$68,G,K;D	K,K;v(J)(K),K;C	K,f;CBNZ	f,a0;u$31,X,$1,K;P$0,N;C$-2147483647,N;C$2147483647,X;AB	LT,N,X,N;S	a1;a0:u$1,K,$15,k;C	N,U;C	g,Y;W	U,Y,Z;C	X,d;W	d,Y,Y;u$31,X,$1,K;P$0,N;AB	LT,Z,U,U;AG	U<<16,k,U;UDIV	f,U,U;C	g,F;W	U,F,Z;AB	LT,Z,U,N;P$0,X;AB	LT,Y,d,X;AG	X<<16,k,X;UDIV	f,X,X;a1:I$16,L,f;D	f,f;A	N,(J)(f);C	g,F;W	X,F,f;I$20,L,k;D	k,k;I$72,G,U;D	U,U;I$28,L,Y;D	Y,Y;I$70,G,Z;D	Z,Z;I$24,L,d;D	d,d;I$74,G,j;D	j,j;I$32,L,s;D	s,s;I$76,G,z;D	z,z;I$36,L,L;D	L,L;A	N,N;P$0,K;AB	NE,f,X,K;A	K,(J)(k);AV(J)(U),X;A	K,K;Ar	K,X,X;I	X->63,X,X;I$32768,X,X;An$16,X,X;n$-64,X,X;A	X,(J)(Y);AV(J)(Z),X;Ar	K,X,X;I	X->63,X,X;I$32768,X,X;An$16,X,X;I$63,X,X;n$-64,X,X;A	X,(J)(d);AV(J)(j),X;Ar	K,X,K;I	K->63,K,K;I$32768,K,K;An$16,K,K;I$32,K,K;n$-64,K,K;A	K,(J)(s);AV(J)(z),K;Ar	K,N,K;I	K->63,K,K;I$32768,K,K;An$16,K,K;I$32,K,K;n$-64,K,K;A	K,(J)(L);S	a3;a2:I$28,L,f;D	f,f;A	g,(J)(f);I$24,L,f;D	f,f;A	X,(J)(f);I$16,L,X;D	X,X;C$281474976776192,f;C	f,(J)(X);D	K,K;AV(J)(K),K;I$32,L,X;D	X,X;SBFIZ$6,K,$16,K;A	K,(J)(X);I$36,L,K;D	K,K;A	N,(J)(K);C	g,F;a3:I$204,G,K;D	K,K;A(J)(K),K;I$24,H,L;D	L,L;AY$6,K,K;A	K,(J)(L);I$236,G,K;D	K,K;AV(J)(K),K;I$36,H,L;D	L,L;SBFIZ$6,K,$16,K;A	K,(J)(L);I$208,G,K;D	K,K;A(J)(K),K;I$28,H,H;D	H,H;W	K<<6,F,K;A	K,(J)(H)
A F,r0+16(FP)
R(Q)

TEXT ·Fn31186(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;O	H,a0;C	g,H;S	a5;a0:O	K,a1;C	g,H;S	a5;a1:C	32(F),J;I$68,H,G;D	G,G;A(J)(G),G;O	G,a2;C	g,H;S	a5;a2:D	K,G;c(J)(G),G;O	G,a3;C	g,H;S	a5;a3:
C	F,m+0(FP)
A	H,l0+8(FP)
I$88,H,G;D	G,G;A(J)(G),J;C	K,H;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn30744(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a6;O	F,a4;C	g,H;S	a5;a4:C	32(J),H
A	l0+8(FP),K
I$76,K,K;D	K,K;A(H)(K),K;D	F,J;A(H)(J),H;I	H<<4,K,H;a5:C	H,F
A F,r0+16(FP)
R(Q)
a6:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn31262(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$24,H,J;D	J,J;A(G)(J),J;I$12,H,L;D	L,L;A	J,(G)(L);I$8,J,J;D	J,J;A(G)(J),J;T	J,a1;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),G;AC	G,J;r	a3
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;T	J,a2
R(Q)
a1:C	F,K;a2:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a3:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn31271(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$24,H,J;D	J,J;A(G)(J),J;I$48,J,J;D	J,J;A(G)(J),J;O	J,a1;C$150,H;S	a2;a1:w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn31338(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;O	H,a0;C	g,G;S	a1;a0:C	32(F),G;I$196,H,L;D	L,L;A(G)(L),G;a1:
C	F,m+0(FP)
A	J,l2+16(FP)
A	G,68a;C	G,H;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn30819(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a6;C	32(J),G;O	F,a3
A	l2+16(FP),F
T	F,a2;A	68a,L;I$32,L,L;D	L,L;A(G)(L),K
A	l1+12(FP),H
C	F,G;C	J,F;C	G,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
C	m+0(FP),J
a2:C	J,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn30821(SB)
C	m+0(FP),K
A	40(K),K;O	K,a6
R(Q)
a3:
A	l0+8(FP),F
O	F,a4;C	g,L;S	a5;a4:I$184,F,L;D	L,L;A(G)(L),L;a5:D	L,L;C$84,N;A	N,(G)(L);C	F,H;C	g,K;C	J,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn25806(SB)
C	m+0(FP),J
A	40(J),J;O	J,a6;M Hp18(SB);S	a7;a6:
R(Q)
a7:S	a7

TEXT ·Fn31352(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$12,H,J;D	J,J;A(G)(J),J;I$48,J,J;D	J,J;A(G)(J),J;O	J,a1;C$150,H;S	a2;a1:w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	F,H;C	J,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn31357(SB),$160-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$24,K,G;D	G,G;A(J)(G),G;I$28,H,L;D	L,L;A	G,(J)(L);I$16,K,G;D	G,G;C(J)(G),G;I$20,H,L;D	L,L;C	G,(J)(L);I$8,K,G;D	G,G;C(J)(G),G;I$12,H,L;D	L,L;C	G,(J)(L);D	K,G;C(J)(G),G;I$4,H,L;D	L,L;C	G,(J)(L);I$12,K,G;D	G,G;I$4,K,L;D	L,L;A(J)(L),L;I$492,H,N;D	N,N;A(J)(N),X;A(J)(G),G;P	L,X;r	a0;I$496,H,X;D	X,X;A(J)(X),X;P	G,X;AE	a6;a0:I$48,H,X;I$496,H,f;D	f,f;A	G,(J)(f);A	L,(J)(N);I$52,H,N;D	N,N;A	G,(J)(N);D	X,N;A	L,(J)(N);I$264,H,N;D	N,N;A(J)(N),X;T	X,a6
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,76a;A	L,72a;C	N,144a;C	L,f;C	f,104a;C	H,k;C	g,U;S	a2;a1:I$28,H,H;a2:I$292,H,Y;D	Y,Y;A(J)(Y),Z;n$-2,Z,Z;A	Z,(J)(Y);I$276,H,Z;I$268,H,d;D	d,d;A(J)(d),d;D	Z,Z;I$272,H,j;D	j,j;I$288,H,s;I$280,H,z;D	z,z;D	s,s;I$284,H,y;D	y,y;C	d,AP;Ar	f,AP,AP;I	AP->63,AP,AP;I$32768,AP,AP;I	AP>>16,G,AP;A	AP,(J)(Z);A	AP,(J)(j);A(J)(z),j;W	j,d,d;Ar	f,j,j;I	j->63,j,j;I$32768,j,j;I	j>>16,G,j;A	d,d;Ar	d,f,d;I	d->63,d,d;I$32768,d,d;An$16,d,d;I$48,d,d;A	j,(J)(s);A	j,(J)(y);P$96,d;AU	a5;A	H,84a;C	Y,136a;C	Z,128a;C	z,120a;C	s,112a;A	U,92a;I$32,AP,G;n$-64,G,H;A	H,(J)(Z);C	L,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn30780(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;C	136a,L;A(G)(L),N;AG$1,N,N;A	N,(G)(L);C	120a,L;A(G)(L),L;W	L,F,L;A	L,N;l	N->31,L,X;W	N->31,X,N;D	N,N;C	104a,X;Ar	X,N,N;I	N->63,N,N;I$32768,N,N;An$16,N,N;C	128a,f;A(G)(f),f;P$32,N;Aw	a3;I$32,N,N;n$2147483584,N,N;S	a4;a3:C	g,N;a4:C	g,k;W	N,k,U;P$0,L;AB	LT,N,U,L;I	f,L,L;C	112a,N;A	L,(G)(N);C	144a,L;A(G)(L),N;C	J,F;A	84a,H
A	l1+12(FP),K
A	72a,L;C	X,f
A	l0+8(FP),k
A	92a,U;C	N,X;C	G,J;A	76a,G;C	144a,N;a5:I$1,U,U;P	U,X;AU	a1;C	k,H;a6:I$16,K,G;D	G,G;I$8,K,L;D	L,L;A(J)(L),K;I$944,H,L;D	L,L;A(J)(L),N;A(J)(G),G;P	K,N;r	a7;I$948,H,N;D	N,N;A(J)(N),N;P	G,N;AE	a8;a7:I$500,H,N;I$948,H,X;D	X,X;A	G,(J)(X);A	K,(J)(L);I$504,H,L;D	L,L;A	G,(J)(L);D	N,L;A	K,(J)(L);I$716,H,L;D	L,L;A(J)(L),N;T	N,a8;A	G,68a;A	K,64a;C	L,144a;I$452,H,X;C	K,f;C	f,96a;C	g,H;S	aa;a8:
R(Q)
a9:I$28,X,X;C	k,H;aa:I$292,X,k;D	k,k;A(J)(k),U;n$-2,U,U;A	U,(J)(k);I$276,X,U;I$268,X,Y;D	Y,Y;A(J)(Y),Y;D	U,U;I$272,X,Z;D	Z,Z;I$288,X,d;I$280,X,j;D	j,j;D	d,d;I$284,X,s;D	s,s;C	Y,z;Ar	f,z,z;I	z->63,z,z;I$32768,z,z;I	z>>16,G,z;A	z,(J)(U);A	z,(J)(Z);A(J)(j),Z;W	Z,Y,Y;Ar	f,Z,Z;I	Z->63,Z,Z;I$32768,Z,Z;I	Z>>16,G,Z;A	Y,Y;Ar	Y,f,Y;I	Y->63,Y,Y;I$32768,Y,Y;An$16,Y,Y;I$48,Y,Y;A	Z,(J)(d);A	Z,(J)(s);P$96,Y;AU	ad;A	X,80a;C	k,136a;C	U,128a;C	j,120a;C	d,112a;A	H,88a;I$32,z,G;n$-64,G,H;A	H,(J)(U);C F,8a;V(H,K),16a;M ·gcasmFwdFn30780(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;C	136a,L;A(G)(L),N;AG$1,N,N;A	N,(G)(L);C	120a,L;A(G)(L),L;W	L,F,L;A	L,N;l	N->31,L,X;W	N->31,X,N;D	N,N;C	96a,X;Ar	X,N,N;I	N->63,N,N;I$32768,N,N;An$16,N,N;C	128a,f;A(G)(f),f;P$32,N;Aw	ab;I$32,N,N;n$2147483584,N,N;S	ac;ab:C	g,N;ac:C	g,k;W	N,k,U;P$0,L;AB	LT,N,U,L;I	f,L,L;C	112a,f;A	L,(G)(f);C	144a,L;A(G)(L),N;C	J,F;A	88a,H;A	64a,K;A	80a,X;C	96a,f;C	G,J;A	68a,G;ad:I$1,H,k;P	k,N;AU	a9;S	a8

TEXT ·Fn31369(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$2756,H,G;D	G,G;A	K,(J)(G);I$28,K,G;D	G,G;A(J)(G),G;I$2748,H,L;D	L,L;A	G,(J)(L);I$8,K,G;D	G,G;A(J)(G),G;I$4,H,L;D	L,L;A	G,(J)(L);I$12,K,G;D	G,G;A(J)(G),G;I$12,H,L;D	L,L;A	G,(J)(L);I$16,K,G;D	G,G;A(J)(G),G;I$8,H,L;D	L,L;A	G,(J)(L);I$20,K,K;D	K,K;A(J)(K),K;I$16,H,H;D	H,H;A	K,(J)(H);C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn31390(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$48,H,J;D	J,J;C$2333,G;C	G,(K)(J);I$40,H,J;D	J,J;C$1181116008067,G;C	G,(K)(J);I$32,H,J;D	J,J;C$1181116007400,G;C	G,(K)(J);I$24,H,J;D	J,J;C$1717986918900,G;C	G,(K)(J);I$20,H,J;D	J,J;C$1,G;q	G,(K)(J);I$12,H,H;D	H,H;C$128849018966,J;C	J,(K)(H);C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn31409(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0
C	F,m+0(FP)
C	32(F),J;I$1960,H,G;D	G,G;A	g,(J)(G);I$1444,H,G;D	G,G;A	g,(J)(G);I$928,H,G;D	G,G;A	g,(J)(G);I$412,H,G;D	G,G;A	g,(J)(G);I$208,H,G;D	G,G;A	g,(J)(G);I$4,H,G;D	G,G;A	g,(J)(G);D	H,G;A(J)(G),J;C	H,K;C	J,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn30730(SB)
C	m+0(FP),J
A	40(J),J;O	J,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn31424(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	G,68a;W$16,G,L;A	L,80(F);W$4,G,J;C$4,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn30728(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;C	32(G),H;A	68a,K;W$4,K,J;D	J,J;A(H)(J),J;O	J,a0;D	F,L
A	l0+8(FP),N
A	N,(H)(L);a0:
A	l1+12(FP),L
D	L,L;A	F,(H)(L);A	K,80(G);C	J,F
A F,r0+16(FP)
R(Q)
a1:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn31602(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;A(K)(J),J;T	J,a2;W$1,J,G;AY$5,J,L;I$12,H,H;D	H,H;A(K)(H),H;I	G<<2,H,H;D	H,H;W	J<<2,L,J;A(K)(H),H;T	H,a0;I$32,J,K;CLZW	H,H;I$32,H,H;W	H,K,H;I$4,H,H;S	a1;a0:W$28,J,H;a1:C	H,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn31605(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),G;W$16,G,L;A	L,80(F);W$4,G,L;D	L,L;A	K,(J)(L);T	H,a0
C	F,m+0(FP)
A	G,44a;C	L,48a;S	a2;a0:A	G,80(F)
R(Q)
a1:C	K,H;a2:C F,8a;A H,16a;M ·gcasmFwdFn31597(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),K;C	48a,J;A(K)(J),G;I$4,G,L;A	L,(K)(J);D	G,G;A(K)(G),K;O	K,a1;A	44a,G;S	a0;a3:
R(Q)

TEXT ·Fn3171(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K
A	l0+8(FP),J
W$8,J,G;D	G,G;A(K)(G),H;T	H,a0;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K
A	l0+8(FP),J
a0:P$32,J;AE	a3;W$24,J,G;D	G,G;A(K)(G),H;T	H,a1;C	G,48a;C F,8a;A H,16a;M ·gcasmFwdFn32794(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K
A	l0+8(FP),J
C	48a,G;a1:A	g,(K)(G);W$32,J,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),K
A	40(K),K;T	K,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn31732(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),N;D	H,X;A(N)(X),f;I$160,f,f;D	f,f;A(N)(f),N;w	56(F),(f,k);AC	k,N;AH	a7;I	N<<4,f,N;w(N),(N,t);C	Ty16(SB),f;AC	f,N;r	a6
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
C	X,48a;C(t),N;I$1,K,K;C	g,G;C	J,L;C	g,J;M(N)
C	m+0(FP),N
A	40(N),X;O	X,a0;C	32(N),X;C	48a,f;A(X)(f),f;I$160,f,f;D	f,f;A(X)(f),X;w	56(N),(f,k);AC	k,X;AH	a5;I	X<<4,f,X;w(X),(X,t);C	Ty16(SB),H;AC	H,X;r	a4;C	F,40a;C(t),X;C	N,F
A	l0+8(FP),H
A	l1+12(FP),K
C	g,J;C	g,G
A	l2+16(FP),L
M(X)
C	m+0(FP),N
A	40(N),X;T	X,a1;a0:C	g,F
A F,r0+24(FP)
R(Q)
a1:C	32(N),H
A	l2+16(FP),K
D	K,K;A(H)(K),H;P$0,H;Af	a2;C	40a,H;W	F,H,H;S	a3;a2:C	g,H;a3:C	H,F
A F,r0+24(FP)
R(Q)
a4:C	X,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	N,F;C	f,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);AK$0

TEXT ·Fn31736(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,K;A(J)(K),K;P$0,K;Af	a2;I$123,H,K;D	K,K;q(J)(K),K;T	K,a0;I$102,H,G;D	G,G;q(J)(G),G;P$0,G;AB	GT,G,g,G;P	K,G;AT	a0;C$96,F;S	a1;a0:C$12,F;a1:I	F,H,H;D	H,H;A(J)(H),H;S	a3;a2:C	g,H;a3:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn31749(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;P	H,K;AE	a0;D	H,G;A(J)(G),G;W$4,G,G;D	G,G;A(J)(G),G;I$4,G,G;D	G,G;A(J)(G),G;D	K,L;A(J)(L),L;W$4,L,L;D	L,L;A(J)(L),L;I$4,L,L;D	L,L;A(J)(L),L;P	G,L;AE	a0;C	g,J;S	a7;a0:I$16,K,G;D	G,G;c(J)(G),G;O	G,a1;C$9844351,G;S	a3;a1:P$1,G;r	a2;I$31,K,G;S	a3;a2:P$2,G;r	a8;I$40,K,L;D	L,L;A(J)(L),L;I$4,L,L;D	L,L;A(J)(L),L;P$0,L;C$9844351,N;AB	NE,L,N,G;a3:I$16,H,L;D	L,L;c(J)(L),L;T	L,a5;P$1,L;AE	a4;P$2,L;r	a8;I$40,H,L;D	L,L;A(J)(L),L;I$4,L,L;D	L,L;A(J)(L),J;P$0,J;C$9844351,L;AB	NE,J,L,J;S	a6;a4:I$31,H,J;S	a6;a5:C$9844351,J;a6:C	G,H;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37990(SB);A 24a,F;P$0,F;AJ	EQ,J;a7:C	J,F
A F,r0+16(FP)
R(Q)
a8:M Hp18(SB);a9:AK$0;S	a9

TEXT ·Fn3176(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;A	80(F),N;A	N,64a;W$1040,N,X;A	X,80(F);W$1028,N,X;D	X,X;A	G,(L)(X);W$1024,N,H;A	H,68a;C$1024,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn11087(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;O	L,a0
A	l0+8(FP),G
I$48,G,L;P$0,G;AB	NE,L,g,H
A	l1+12(FP),K
A	68a,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn3102(SB)
C	m+0(FP),G
A	40(G),L;T	L,a1;a0:
R(Q)
a1:A	64a,F;A	F,80(G)
R(Q)

TEXT ·Fn31777(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;D	J,L;A(G)(L),G;P$0,G;Ak	a0;C	g,H;S	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
C	L,96a;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn31796(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;A	F,92a
A	l1+12(FP),L
I$25,L,L;As	L,F0;C	G,F
A	l0+8(FP),H
C$1,K
A	l2+16(FP),J
C F,8a;A H,16a;AA F0,24a;V(K,J),32a;M ·gcasmFwdFn31771(SB);A 40a,F
C	m+0(FP),G
A	40(G),L;O	L,a2
A	l0+8(FP),H
C	F,K
A	l2+16(FP),J
C	G,F;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn31796(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;C	32(G),H;C	96a,K;A(H)(K),H;A	92a,K;P	K,F;AJ	EQ,K;P$0,H;AJ	LE,H;n	H,K,H;a1:C	H,F
A F,r0+24(FP)
R(Q)
a2:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn31787(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),L;W$32,G,G;A	G,80(F);D	H,G;A(L)(G),G;I$88,G,G;D	G,G;A(L)(G),G;w	56(F),(L,N);AC	N,G;AH	a3;I	G<<4,L,G;w(G),(G,t);C	Ty2(SB),L;AC	L,G;r	a2
C	F,m+0(FP)
A	K,l1+12(FP)
C(t),G;C	K,J;C$6,K;M(G)
C	m+0(FP),G
A	40(G),L;T	L,a1;C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(G),H
A	l1+12(FP),K
D	K,K;A(H)(K),H;A	80(G),K;I$32,K,K;A	K,80(G);P$360,F;AJ	GT,K;P$0,H;AJ	LE,H;n	H,K,F
A F,r0+16(FP)
R(Q)
a2:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn31860(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$76,H,J;D	J,J;A(G)(J),H;T	H,a2;D	H,L;A(G)(L),L;I$4,L,L;D	L,L;A(G)(L),G;w	56(F),(L,N);AC	N,G;AH	a4;I	G<<4,L,G;w(G),(G,t);C	Ty3(SB),L;AC	L,G;r	a3
C	F,m+0(FP)
A	K,l1+12(FP)
C	J,32a;C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),G;C	K,F
A	l1+12(FP),K
C	32a,J;S	a2;a1:
R(Q)
a2:A	K,(G)(J);A	80(F),H;I$32,H,H;A	H,80(F)
R(Q)
a3:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn31861(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a8;a0:C	32(F),G;W$32,J,J;A	J,80(F);D	K,J;A(G)(J),J;I$12,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a7;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a6
C	F,m+0(FP)
A	H,l0+8(FP)
C(t),J;C	K,H;M(J)
C	m+0(FP),K
A	40(K),J;O	J,a1;T	F,a2;C	32(K),J
A	l0+8(FP),H
D	H,G;A(J)(G),G;I$68,G,G;D	G,G;A(J)(G),J;w	56(K),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty8(SB),G;AC	G,J;r	a4;C(t),J;C	F,G;C	K,F;C	G,K;M(J)
C	m+0(FP),J
A	40(J),G;T	G,a3;a1:
R(Q)
a2:C	K,J;a3:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AK$0;S	a8

TEXT ·Fn31864(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a8;a0:C	32(F),G;W$32,J,J;A	J,80(F);D	K,J;A(G)(J),J;I$16,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a7;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a6
C	F,m+0(FP)
A	H,l0+8(FP)
C(t),J;C	K,H;M(J)
C	m+0(FP),K
A	40(K),J;O	J,a1;T	F,a2;C	32(K),J
A	l0+8(FP),H
D	H,G;A(J)(G),G;I$80,G,G;D	G,G;A(J)(G),J;w	56(K),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty8(SB),G;AC	G,J;r	a4;C(t),J;C	F,G;C	K,F;C	G,K;M(J)
C	m+0(FP),J
A	40(J),G;T	G,a3;a1:
R(Q)
a2:C	K,J;a3:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AK$0;S	a8

TEXT ·Fn3196(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,G;D	G,G;A(J)(G),G;T	G,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1
R(Q)
a0:
A	K,l1+12(FP)
I$16,H,K;D	K,K;A(J)(K),K;W$8,K,H;C F,8a;A H,16a;M ·gcasmFwdFn3098(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:
R(Q)
a2:C	32(K),H;T	F,a3
A	l1+12(FP),K
D	K,J;A	F,(H)(J);I$4,F,F;D	F,F;A(H)(F),F;n$64,F,F;I$8,K,K;D	K,K;P$0,F;C$6,F;C$262,J;AB	NE,F,J,F;A	F,(H)(K)
R(Q)
a3:
A	l1+12(FP),F
I$8,F,F;D	F,F;C$1,K;A	K,(H)(F)
R(Q)

TEXT ·Fn32037(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$32,H,J;D	J,J;C$2,G;AV	G,(K)(J);I$24,H,J;D	J,J;C$2,G;A	G,(K)(J);I$8,H,J;D	J,J;C	g,(K)(J);I$16,H,J;D	J,J;C	g,(K)(J);I$28,H,J;D	J,J;C$26254004,G;A	G,(K)(J);D	H,J;C$25842148,G;A	G,(K)(J);I$28,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35503(SB)
C	m+0(FP),K
A	40(K),K;T	K,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:
A	l0+8(FP),F
A F,r0+16(FP)
R(Q)

TEXT ·Fn32042(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;I$32,H,J;D	J,J;C$2,G;AV	G,(K)(J);I$24,H,J;D	J,J;C$2,G;A	G,(K)(J);I$8,H,J;D	J,J;C	g,(K)(J);I$16,H,J;D	J,J;C	g,(K)(J);I$28,H,J;D	J,J;C$26254004,G;A	G,(K)(J);D	H,J;C$25842148,G;A	G,(K)(J);I$28,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35503(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),H
A	l1+12(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn32041(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:
A F,r0+16(FP)
R(Q)

TEXT ·Fn32086(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;C$25842336,G;A	G,(K)(J);I$4,H,J;I$128,H,G;D	G,G;C$20,L;C	L,(K)(G);D	J,J;q	g,(K)(J);I$280,H,J;D	J,J;A	g,(K)(J);I$148,H,J;D	J,J;q	g,(K)(J);I$144,H,J;D	J,J;C$8,G;A	G,(K)(J);I$140,H,J;D	J,J;I$152,H,G;A	G,(K)(J);I$136,H,J;D	J,J;q	g,(K)(J);C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn32098(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$24,H,L;D	L,L;c(G)(L),L;T	L,a2;P$1,L;AE	a1;P$2,L;AE	a0;M Hp18(SB);S	a4;a0:I$20,H,L;D	L,L;A(G)(L),L;I$8,H,H;D	H,H;A(G)(H),H;P	L,K;AJ	EQ,K;P	H,J;AJ	EQ,H;n	H,K,F
A F,r0+24(FP)
R(Q)
a1:I$20,H,H;D	H,H;A(G)(H),H;P	H,K;AJ	EQ,H;S	a3;a2:C$1,H;a3:C	H,F
A F,r0+24(FP)
R(Q)
a4:S	a4

TEXT ·Fn32101(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),F;I$8,H,L;D	L,L;A(F)(L),L;I$4,L,N;D	N,N;A(F)(N),N;P	N,K;r	a1;I$12,H,K;D	K,K;c(F)(K),K;T	K,a0;I$13,H,K;D	K,K;c(F)(K),K;O	K,a1;a0:I$13,H,K;D	K,K;C$1,N;q	N,(F)(K);I$4,H,H;D	H,H;A(F)(H),H;I$12,L,K;D	K,K;I	H,G,G;A	G,(F)(K);I$8,L,K;D	K,K;I	H,J,H;A	H,(F)(K);a1:
R(Q)

TEXT ·Fn32102(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	K,a0;C	32(F),F;I$8,H,H;D	H,H;A(F)(H),H;I$4,H,J;D	J,J;A(F)(J),J;AR$1,J;AE	a0;I$8,H,J;D	J,J;A(F)(J),G;AR$1,G;AE	a0;I	K,G,G;A	G,(F)(J);I$12,H,H;D	H,H;A(F)(H),J;I	K,J,K;A	K,(F)(H);a0:
R(Q)

TEXT ·Fn32177(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),H;D	J,J;A(H)(J),H;P$0,H;Af	a2;I$78,K,H;Ad$3,H;r	a1;A	H,H;C$2748779070,J;Ar	H,J,J;ASR$38,J,G;W	H->63,G,G;C$100,L;Az	L,K,G,G;AR$78,G;r	a0;ASR$40,J,J;W	H->63,J,H;C$400,J;Az	J,K,H,H;AR$78,H;C$365,H;C$366,K;AB	NE,H,K,H;S	a3;a0:C$366,F
A F,r0+24(FP)
R(Q)
a1:C$365,F
A F,r0+24(FP)
R(Q)
a2:C	g,H;a3:C	H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn32196(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;I$101,H,J;D	J,J;q(K)(J),J;I$119,H,G;D	G,G;q(K)(G),G;P	J,G;C$1,J;C$19,G;AB	LT,J,G,J;P$19,J;r	a1;I$119,H,J;D	J,J;q(K)(J),J;P$0,J;Af	a0;C$1,H;S	a4;a0:C$80,F;S	a3;a1:I$101,H,J;D	J,J;q(K)(J),J;P$0,J;Af	a2;C$1,H;S	a4;a2:C$8,F;a3:I	H,F,H;D	H,H;A(K)(H),H;a4:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn32204(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),L;W$32,G,G;A	G,80(F);D	H,G;A(L)(G),G;I$88,G,G;D	G,G;A(L)(G),G;w	56(F),(L,N);AC	N,G;AH	a3;I	G<<4,L,G;w(G),(G,t);C	Ty2(SB),L;AC	L,G;r	a2
C	F,m+0(FP)
A	K,l1+12(FP)
C(t),G;C	K,J;C$6,K;M(G)
C	m+0(FP),G
A	40(G),L;T	L,a1;C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(G),H
A	l1+12(FP),K
D	K,K;A(H)(K),H;A	80(G),K;I$32,K,K;A	K,80(G);P$355,F;AJ	EQ,K;P$0,H;AJ	LE,H;n	H,K,F
A F,r0+16(FP)
R(Q)
a2:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn32241(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	K,64a;W$16,K,K;A	K,80(F);C$256,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;T	F,a2;A	F,68a;C	F,H;C	K,F
A	l0+8(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn32116(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;C	32(J),K;D	F,G;C$25848816,L;A	L,(K)(G);A	64a,G;W$4,G,L;D	L,L;A	g,(K)(L);W$4,G,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn32239(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:A	68a,F;a2:A	64a,H;A	H,80(K)
A F,r0+16(FP)
R(Q)

TEXT ·Fn32263(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;C$25849160,G;A	G,(K)(J);I$196,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),K
I$132,K,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),K
I$68,K,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),K
I$4,K,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),K;T	K,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn32274(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;A	80(F),J;W$16,J,G;A	G,80(F);I$4,H,G;D	G,G;v(K)(G),L;P$32,L;AW	ae;W$4,J,L;D	L,L;A	g,(K)(L);I$8,H,L;D	L,L;A(K)(L),L;AV(K)(G),G;u$5,G,$27,N;P$0,G;AB	LT,L,N,L;O	L,a0;C$65535,H;S	a2;a0:I$16,H,N;D	N,N;A(K)(N),N;AZ$1,G,a1;I$6,H,N;a1:D	N,H;v(K)(H),H;n$63488,H,G;C$55296,X;P	X,G;r	a2;Ac$10,H,a2;P$1,L;AE	a2;I$2,N,G;D	G,G;v(K)(G),G;n$64512,G,L;C$56320,N;P	N,L;r	a2;I	H<<10,G,H;C$56613888,G;W	G,H,H;a2:P$4,J;r	a3;C$-1,H;S	ad;a3:W$4,J,G;D	G,G;A(K)(G),L;P$0,L;Ak	a4;C$-1,H;S	ad;a4:P$1114112,H;AW	a5;C$1,H;A	H,(K)(G);C$-1,H;S	ad;a5:C$55295,G;P	G,H;AU	a6;u$4,H,$28,G;n$268435454,G,G;C$26129888,L;I	L,G,G;S	aa;a6:C$56320,G;P	G,H;AH	a7;C$640,G;S	a8;a7:C	g,G;a8:C$65535,L;P	L,H;AU	a9;u$4,H,$28,L;n$268435454,L,L;I	L,G,L;C$26129888,N;I	N,L,G;S	aa;a9:u$10,H,$22,L;n$4194302,L,L;C	·_consts+320(SB),N;I	L,N,L;D	L,L;v(K)(L),L;u$4,H,$28,N;n$126,N,N;I	L<<1,N,L;C$26129888,N;I	N,L,G;aa:D	G,G;v(K)(G),G;Aq$3,G,$16,G;n$31,H,H;I	H<<1,G,H;C	·_consts+328(SB),G;I	H,G,H;D	H,H;v(K)(H),H;C	·_consts+2344(SB),G;I	H<<2,G,H;D	H,H;A(K)(H),H;n$4095,H,G;n$1023,H,H;P$1024,G;AW	ad;P$2048,G;AH	ab;C	g,H;S	ad;ab:P$3072,G;AH	ac;C$1,H;S	ad;ac:C	·_consts+2352(SB),G;I	H<<1,G,G;D	G,G;v(K)(G),H;ad:P$19,H;AJ	NE,H;S	af;ae:C	g,H;af:A	J,80(F);C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn32275(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;C	J,64a;C$25849456,G;A	G,(K)(J);I$212,H,H;C F,8a;A H,16a;M ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),K
I$144,K,H;C F,8a;A H,16a;M ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a0;C	32(F),K;C	64a,J;C$25849596,G;A	G,(K)(J)
A	l0+8(FP),K
I$72,K,H;C F,8a;A H,16a;M ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),K
I$4,K,H;C F,8a;A H,16a;M ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;T	K,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:
A	l0+8(FP),F
A F,r0+16(FP)
R(Q)

TEXT ·Fn32305(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),J;D	H,G;C$25852212,L;A	L,(J)(G);I$8,H,H;C F,8a;V(H,K),16a;M ·Fn32042(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;C	32(J),H
A	l0+8(FP),K
I$104,K,K;D	K,K
A	l2+16(FP),J
A	J,(H)(K)
A	l3+20(FP),K
D	K,K;A(H)(K),G;P$0,G;Af	a2;I$24,F,F;D	F,F;D(H)(F),F;C	F,G;AC$6,G;AH	a0;Aq$3,F,$32,F;C$1099511693568,G;An	F,G,F;S	a1;a0:C	g,F;a1:n$1,F,F;P$0,F;AB	NE,J,g,F;O	F,a2;C$1,F;A	F,(H)(K);a2:
R(Q)
a3:
R(Q)

TEXT ·Fn32344(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,K;A(J)(K),K;P$0,K;Ak	a0;C	g,H;S	a4;a0:I$108,H,K;D	K,K;A(J)(K),G;I$112,H,H;D	H,H;A(J)(H),H;I$4,H,L;D	L,L;A(J)(L),N;P	G,N;Af	a1;C	g,H;S	a4;a1:I$1,G,N;A	N,(J)(K);AZ$31,G,a2;C	g,H;S	a4;a2:A(J)(L),K;P	G,K;Af	a3;C	g,H;S	a4;a3:I$12,H,H;D	H,H;A(J)(H),H;I	G<<2,H,H;D	H,H;A(J)(H),H;a4:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn32424(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$12,H,G;D	G,G;A(J)(G),G;O	G,a1;D	H,G;A(J)(G),G;I$16,G,G;D	G,G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a3;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a2
C	F,m+0(FP)
A	H,l0+8(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;T	J,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:C	32(K),H
A	l0+8(FP),K
I$16,K,K;D	K,K;c(H)(K),H;n$1,H,H;P$0,H;C$3,H;AB	EQ,H,g,H;C$1,K;C$2,J;AB	NE,K,J,K;P$0,F;AB	NE,H,K,F
A F,r0+16(FP)
R(Q)
a1:I$16,H,H;D	H,H;c(J)(H),H;n$1,H,H;P$0,H;C$3,H;AB	EQ,H,g,F
A F,r0+16(FP)
R(Q)
a2:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);AK$0

TEXT ·Fn32441(SB),$64-12
E
C m+0(FP),F
C	32(F),K;C	·_consts+2360(SB),J;A(K)(J),K;P$2,K;AE	a1
C	F,m+0(FP)
C$28248000,H;C F,8a;A H,16a;M ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;T	F,a1;C	K,F;C$28247264,H;C F,8a;A H,16a;M ·gcasmFwdFn32438(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C	32(F),K;C	·_consts+2368(SB),J;A	g,(K)(J);C$28248000,H;C F,8a;A H,16a;M ·gcasmFwdFn35371(SB)
C	m+0(FP),K
A	40(K),K;T	K,a1;a0:C	g,F
A F,r0+8(FP)
R(Q)
a1:C$28247264,F
A F,r0+8(FP)
R(Q)

TEXT ·Fn32495(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;D	G,N;A(L)(N),X;P$0,X;Af	a2;D	H,X;A(L)(X),H;T	H,a1;D	H,N;A(L)(N),N;I$8,N,N;D	N,N;A(L)(N),L;w	56(F),(N,X);AC	X,L;AH	a4;I	L<<4,N,L;w(L),(L,t);C	Ty13(SB),N;AC	N,L;r	a3
C	F,m+0(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
C(t),L;M(L)
C	m+0(FP),F
A	40(F),L;O	L,a0
A	l2+16(FP),G
I$148,G,H
A	l1+12(FP),K
A	l3+20(FP),J
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn32505(SB)
C	m+0(FP),G
A	40(G),G;T	G,a2;a0:
R(Q)
a1:C$5,F;A	F,(L)(N)
R(Q)
a2:
R(Q)
a3:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AK$0

TEXT ·Fn32496(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;T	K,a0;C	K,L;S	a4;a0:C	32(F),L;I$428,H,N;D	N,N;A(L)(N),L;O	L,a4
C	F,m+0(FP)
C	N,80a;C	J,H;C	G,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn33114(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),G;C	80a,L;A(G)(L),H;T	H,a3;D	H,N;A(G)(N),N;I$4,N,N;D	N,N;A(G)(N),G;w	56(J),(N,X);AC	X,G;AH	a6;I	G<<4,N,G;w(G),(G,t);C	Ty3(SB),N;AC	N,G;r	a5;A	F,76a;C(t),K;C	J,F;M(K)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:C	32(K),G;A	76a,F;C	80a,L;a3:A	F,(G)(L);C	F,L;a4:C	L,F
A F,r0+24(FP)
R(Q)
a5:C	G,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);AK$0

TEXT ·Fn32517(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;I	J<<6,K,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;C	32(J),G;I$4,F,L;D	L,L;c(G)(L),G;AZ$0,G,a2;C	L,64a
A	l1+12(FP),G
I$320,G,K;C	F,H;C	J,F;C F,8a;V(H,K),16a;M ·Fn35527(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),F;C	64a,H;c(F)(H),H;AZ$0,H,a2
A	l3+20(FP),H
D	H,H;C$5,K;A	K,(F)(H);a2:
R(Q)

TEXT ·Fn32550(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;AZ$9,K,a0;C$196,J;S	a1;a0:C$68,J;a1:AZ$8,K,a2;C$4,J;a2:n$768,K,K;P$768,K;r	a3;C$132,J;a3:C	32(F),K;I	J,H,H;I$8,H,J;D	J,J;A(K)(J),J;I$4,H,H;D	H,H;AV(K)(H),H;u$5,H,$27,K;P$0,H;AB	LT,J,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn32558(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),L;W$32,G,G;A	G,80(F);n$255,K,G;Aq$8,K,$8,N;I	G<<3,N,G;I	H,G,G;I$4,G,N;D	N,N;A(L)(N),N;I$8,N,N;D	N,N;A(L)(N),L;w	56(F),(N,X);AC	X,L;AH	a3;I	L<<4,N,L;w(L),(L,t);C	Ty2(SB),H;AC	H,L;r	a2
C	F,m+0(FP)
C(t),L;I$4,G,H;M(L)
C	m+0(FP),G
A	40(G),L;T	L,a1;C	g,F
A F,r0+24(FP)
R(Q)
a1:A	80(G),H;I$32,H,H;A	H,80(G)
A F,r0+24(FP)
R(Q)
a2:C	L,F;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn32559(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),G;W$32,J,J;A	J,80(F);n$255,K,J;Aq$8,K,$8,L;I	J<<3,L,J;I	H,J,J;I$4,J,L;D	L,L;A(G)(L),L;I$12,L,L;D	L,L;A(G)(L),G;w	56(F),(L,N);AC	N,G;AH	a3;I	G<<4,L,G;w(G),(G,t);C	Ty4(SB),H;AC	H,G;r	a2
C	F,m+0(FP)
C(t),G;I$4,J,H;M(G)
C	m+0(FP),J
A	40(J),G;T	G,a1;C	g,F
A F,r0+16(FP)
R(Q)
a1:A	80(J),H;I$32,H,H;A	H,80(J)
A F,r0+16(FP)
R(Q)
a2:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn32560(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),L;W$32,G,G;A	G,80(F);n$255,J,G;Aq$8,J,$8,N;I	G<<3,N,G;I	K,G,G;I$4,G,N;D	N,N;A(L)(N),N;I$16,N,N;D	N,N;A(L)(N),L;w	56(F),(N,X);AC	X,L;AH	a3;I	L<<4,N,L;w(L),(L,t);C	Ty15(SB),N;AC	N,L;r	a2
C	F,m+0(FP)
C(t),L;I$4,G,K;M(L)
C	m+0(FP),G
A	40(G),L;T	L,a1
R(Q)
a1:A	80(G),F;I$32,F,F;A	F,80(G)
R(Q)
a2:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn32569(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;C$25857024,G;A	G,(K)(J);I$196,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),K
I$132,K,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),K
I$68,K,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),K
I$4,K,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),K;T	K,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn32578(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$80,H,J;D	J,J;A	g,(K)(J);I$72,H,J;D	J,J;C$-4294967296,G;C	G,(K)(J);I$68,H,J;D	J,J;AV	g,(K)(J);I$8,H,J;D	J,J;C$2,G;AV	G,(K)(J);I$4,H,J;D	J,J;C$26254004,G;A	G,(K)(J);D	H,J;C$25857368,G;A	G,(K)(J);I$84,H,J;D	J,J;A	g,(K)(J);C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn326(SB),$16-40
E
C m+0(FP),F
C l0+8(FP),H
C l1+16(FP),K
C l2+24(FP),J
q(F),AI;TST$3,H;r	a1;C$-6640827866535438581,G;SMULH	G,H,G;I	G,H,G;ASR$6,G,L;W	H->63,L,L;C$100,N;Ar	L,N,L;AC	L,H;AE	a0;C$9854112,H;S	a2;a0:ASR$8,G,G;W	H->63,G,G;C$400,L;Ar	G,L,G;AC	G,H;r	a1;C$9854112,H;S	a2;a1:C$9854176,H;a2:C	32(F),G;I	K<<2,H,H;D	H,H;A(G)(H),H;I	J,H,H;W$1,H,F
C F,r0+32(FP)
R(Q)

TEXT ·Fn32619(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
W$1,J,G;C	32(F),F;P$998,G;AU	a0;I$4,K,G;D	G,G;v(F)(G),G;I$8,K,K;D	K,K;D(F)(K),K;I$4,H,L;D	L,L;D	H,H;Aq$16,J,$16,J;AG	K<<32,J,K;AG	K,G,K;C	K,(F)(L);A	g,(F)(H)
R(Q)
a0:I$4,H,K;D	K,K;C$65810,J;A	J,(F)(K);D	H,H;C$3,K;A	K,(F)(H)
R(Q)

TEXT ·Fn327(SB),$16-32
E
C m+0(FP),F
C l0+8(FP),H
C l1+16(FP),K
q(F),AI;TST$3,H;r	a1;C$-6640827866535438581,J;SMULH	J,H,J;I	J,H,J;ASR$6,J,G;W	H->63,G,G;C$100,L;Ar	G,L,G;AC	G,H;AE	a0;C$9854240,H;S	a2;a0:ASR$8,J,J;W	H->63,J,J;C$400,G;Ar	J,G,J;AC	J,H;r	a1;C$9854240,H;S	a2;a1:C$9854304,H;a2:C	32(F),J;I	K<<2,H,H;D	H,H;A(J)(H),F
C F,r0+24(FP)
R(Q)

TEXT ·Fn32723(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;P	H,K;AE	a2;C	32(F),J;D	H,G;A(J)(G),L;T	L,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	G,48a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),J
A	l0+8(FP),H
A	l1+12(FP),K
C	48a,G;a0:D	K,F;A(J)(F),L;A	L,(J)(G);I$4,K,G;D	G,G;v(J)(G),G;I$4,H,L;D	L,L;AV	G,(J)(L);I$8,K,K;D	K,K;A(J)(K),K;I$8,H,H;D	H,H;A	K,(J)(H);A	g,(J)(F);S	a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn3275(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),L;A	L,68a;W$16,L,J;A	J,80(F);I$28,H,N;D	N,N;A(G)(N),N;T	N,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),K;T	K,a3;S	a1;a0:I$16,H,L;D	L,L;A(G)(L),L;I$16,L,L;D	L,L;A(G)(L),L;I$4,L,L;D	L,L;A(G)(L),L;D	J,N;I$20,L,L;A	L,(G)(N);C	g,H;C$9082095,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),L;T	L,a2;a1:
R(Q)
a2:C	G,H;a3:A	68a,F;A	F,80(H)
R(Q)

TEXT ·Fn32755(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C F,8a;A H,16a;M ·gcasmFwdFn32060(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;T	J,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:C	32(K),H;I$108,F,K;D	K,K;C$256,J;A	J,(H)(K);I$88,F,K;D	K,K;C$3,J;C	J,(H)(K);I$80,F,K;D	K,K;C$6294967296,J;C	J,(H)(K);I$76,F,K;D	K,K;C$1,J;q	J,(H)(K);D	F,K;C$25861952,J;A	J,(H)(K);I$96,F,K;D	K,K;A	g,(H)(K)
A F,r0+16(FP)
R(Q)

TEXT ·Fn32764(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;A	96(F),X;W	X,N,X;P$65536,X;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),X;W$32,N,N;A	N,80(F);D	L,L;A(X)(L),L;P$0,L;Af	a1;D	H,L;A(X)(L),L;I$44,L,L;D	L,L;A(X)(L),L;w	56(F),(N,X);AC	X,L;AH	a4;I	L<<4,N,L;w(L),(L,t);C	Ty12(SB),N;AC	N,L;r	a3
C	F,m+0(FP)
C(t),L;M(L)
C	m+0(FP),L
A	40(L),N;T	N,a2;C	g,F
A F,r0+32(FP)
R(Q)
a1:C	F,L;C	J,F;a2:A	80(L),H;I$32,H,H;A	H,80(L)
A F,r0+32(FP)
R(Q)
a3:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn32790(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$98,H,L;D	L,L;v(G)(L),L;T	L,a0;I$98,H,F;C	K,H;C$3,J;S	a5;a0:
C	F,m+0(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
C$1,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn32066(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a2;O	F,a1;C	G,F;C F,8a;M ·gcasmFwdFn34392(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a2;C	H,G;a1:C	F,H
A	l1+12(FP),K
C$4,J;C	G,F
A	l2+16(FP),G
C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn35198(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a3;a2:
R(Q)
a3:
R(Q)
a4:I$2,K,K;I$2,F,F;W$1,J,J;a5:D	F,L;v(G)(L),L;D	K,N;AV	L,(G)(N);T	L,a6;P$1,J;AU	a4;a6:I$6,H,F;D	F,F;AV	g,(G)(F)
R(Q)

TEXT ·Fn32852(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;C$25863940,G;A	G,(K)(J);I$40,H,G;D	G,G;c(K)(G),G;T	G,a0;C	J,48a;I$32,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K
A	l0+8(FP),H
C	48a,J;a0:C$25862932,G;A	G,(K)(J);I$12,H,J;D	J,J;c(K)(J),J;T	J,a1;I$4,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
R(Q)
a2:
R(Q)

TEXT ·Fn32905(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,H,G;D	G,G;C$2,L;AV	L,(J)(G);I$4,H,G;D	G,G;C$26254004,L;A	L,(J)(G);D	H,G;C$25866104,L;A	L,(J)(G);I$4,H,H;I$4,K,K;C F,8a;V(H,K),16a;M ·Fn35527(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:C	32(J),H
A	l1+12(FP),K
I$74,K,J;D	J,J;C(H)(J),J
A	l0+8(FP),F
I$74,F,G;D	G,G;C	J,(H)(G);I$68,K,K;D	K,K;C(H)(K),K;I$68,F,J;D	J,J;C	K,(H)(J)
A F,r0+16(FP)
R(Q)

TEXT ·Fn32914(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
C	32(F),X;I$28,H,f;D	f,f;A	N,(X)(f);I$24,H,N;D	N,N;C$1,f;A	f,(X)(N);I$20,H,N;D	N,N;A	L,(X)(N);I$16,H,L;D	L,L;A	J,(X)(L);I$12,H,J;D	J,J;A	G,(X)(J);I$8,H,J;D	J,J;A	g,(X)(J);I$4,H,J;D	J,J;A	K,(X)(J);D	H,K;C$25866260,J;A	J,(X)(K);C	H,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn32915(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A l6+32(FP),X
C	32(F),f;I$28,H,k;D	k,k;A	X,(f)(k);I$20,H,X;D	X,X;A	N,(f)(X);I$16,H,N;D	N,N;A	g,(f)(N);I$12,H,N;D	N,N;A	G,(f)(N);I$8,H,G;D	G,G;A	J,(f)(G);I$4,H,J;D	J,J;A	K,(f)(J);D	H,K;C$25866260,J;A	J,(f)(K);I$24,H,K;D	K,K;P$0,L;C$2,J;C$3,G;AB	NE,J,G,J;A	J,(f)(K);C	H,F
A F,r0+40(FP)
R(Q)

TEXT ·Fn32936(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:
C	F,m+0(FP)
C	32(F),G;W$32,J,J;A	J,80(F);I$100,H,J;D	J,J;A(G)(J),J;T	J,a1;D	J,L;A(G)(L),L;I$52,L,L;D	L,L;A(G)(L),G;w	56(F),(L,N);AC	N,G;AH	a5;I	G<<4,L,G;w(G),(G,t);C	Ty5(SB),H;AC	H,G;r	a4;C(t),K;C	J,H;M(K)
C	m+0(FP),K
A	40(K),J;T	J,a3;S	a2;a1:C F,8a;A H,16a;M ·gcasmFwdFn33586(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;T	J,a3;a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(Q)
a4:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:S	a6

TEXT ·Fn32937(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
AA l1+16(FP),F0
A l2+24(FP),K
C	32(F),N;A	80(F),X;W$16,X,f;A	f,80(F);D	H,f;A(N)(f),f;I$24,f,f;D	f,f;A(N)(f),N;w	56(F),(f,k);AC	k,N;AH	a2;I	N<<4,f,N;w(N),(N,t);C	Ty17(SB),f;AC	f,N;r	a1
C	F,m+0(FP)
A	X,52a;C(t),N;W$4,X,J;W$8,X,G;C	K,L;C	g,K;M(N)
C	m+0(FP),N
A	40(N),X;T	X,a0;C	g,F
A F,r0+32(FP)
R(Q)
a0:C	32(N),H;A	52a,K;W$8,K,J;D	J,J;A(H)(J),H;A	K,80(N);P$0,H;AJ	NE,F
A F,r0+32(FP)
R(Q)
a1:C	N,F;C	f,H;C	Ty1(SB),K;M	Tsig(SB);a2:M	Tbnd(SB);AK$0

TEXT ·Fn33033(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
I$1,H,F;A	F,32a;C$18,H;T H,gcasmdivs40;AR$1,H;AE gcasmdivs40;BA H,F,F;B gcasmdivd40;gcasmdivs40:V(F,H),8a;M Hp233(SB);A 16a,F;gcasmdivd40:I	F,F,K;I	K<<3,K,K
A	l0+8(FP),J
W	K,J,K;AY$4,K,J;W	K<<1,J,K;I$16,K,K;A	F,J;C$2164392969,G;Ar	G,J,G;ASR$39,G,G;W	J->63,G,J;AY$8,J,G;W	J<<1,G,J;W	J,F,J;AY$8,J,J;I$512,J,J;AG	K,J,K;A	K,36a;A	32a,F;C$4572,H;T H,gcasmdivs136;AR$1,H;AE gcasmdivs136;BA H,F,F;B gcasmdivd136;gcasmdivs136:V(F,H),8a;M Hp233(SB);A 16a,F;gcasmdivd136:A	F,K;C$2190262207,J;Ar	J,K,J;ASR$39,J,J;W	K->63,J,K;C$251,J;Az	J,F,K,K;AY$16,K,K;I$262144,K,K;A	36a,J;AG	J,K,K;AG$-33554432,K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn33037(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,G;A(J)(G),L;P$0,L;Af	a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	G,64a;S	a1;a0:C	J,F
A	l1+12(FP),K
a1:C F,8a;V(H,K),16a;M ·gcasmFwdFn33062(SB);C 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a4;C	32(J),G;C$4311744768,L;AC	L,F;AE	a2
A	l0+8(FP),H
I$16,H,L;D	L,L;A(G)(L),L;I$360,H,N;D	N,N;A	L,(G)(N);C	64a,L;A(G)(L),N;P$0,N;Ak	a0;C	G,J;S	a3;a2:
A	l0+8(FP),H
C	G,J;a3:I$16,H,H;D	H,H;A(J)(H),F
A F,r0+16(FP)
R(Q)
a4:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn33149(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,G;D	G,G;A(J)(G),G;P	G,K;AH	a0;I$32,H,H;D	H,H;A(J)(H),H;S	a2;a0:C	K,F
A F,r0+16(FP)
R(Q)
a1:I$4,H,H;a2:D	H,G;A(J)(G),G;AG$65535,K,L;P	L,G;Ag	a1;I	G<<24,K,K;S	a0

TEXT ·Fn3317(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,G;A(J)(G),G;I$8,G,G;D	G,G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C(t),J;C	K,H;M(J)
C	m+0(FP),K
A	40(K),J;O	J,a2;C$28247130,J;P	J,F;r	a0;C$27982172,F;S	a1;a0:C$27982168,F;a1:C	32(K),J;D	F,G;A(J)(G),J;C	K,F
A	l0+8(FP),H
C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11547(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),K
A	l0+8(FP),J
D	J,J;A(K)(J),K;A	K,68a;W$16,K,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),K
A	40(K),J;T	J,a3;a2:
R(Q)
a3:C	32(K),F;A	68a,H;W$8,H,H;D	H,H
A	l1+12(FP),K
A	K,(F)(H)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AK$0

TEXT ·Fn33177(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),L;A	96(F),N;W	N,L,N;P$65536,N;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),N;W$16,L,X;A	X,80(F);W$4,L,X;D	X,X;A	g,(N)(X);D	H,X;A(N)(X),X;I$28,X,X;D	X,X;A(N)(X),N;w	56(F),(X,f);AC	f,N;AH	a3;I	N<<4,X,N;w(N),(N,t);C	Ty12(SB),X;AC	X,N;r	a2
C	F,m+0(FP)
A	L,36a;C(t),N;W$4,L,G;M(N)
C	m+0(FP),L
A	40(L),N;T	N,a1;C	g,F
A F,r0+24(FP)
R(Q)
a1:A	36a,H;A	H,80(L)
A F,r0+24(FP)
R(Q)
a2:C	N,F;C	X,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn33178(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A	80(F),N;A	96(F),X;W	X,N,X;P$65536,X;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),X;W$16,N,f;A	f,80(F);W$4,N,f;D	f,f;A	g,(X)(f);D	H,f;A(X)(f),f;I$36,f,f;D	f,f;A(X)(f),X;w	56(F),(f,k);AC	k,X;AH	a3;I	X<<4,f,X;w(X),(X,t);C	Ty7(SB),f;AC	f,X;r	a2
C	F,m+0(FP)
A	N,52a;C(t),X;W$4,N,L;M(X)
C	m+0(FP),N
A	40(N),X;T	X,a1;C	g,F
A F,r0+24(FP)
R(Q)
a1:A	52a,H;A	H,80(N)
A F,r0+24(FP)
R(Q)
a2:C	X,F;C	f,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn33184(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),L;W$16,G,N;A	N,80(F);W$4,G,N;D	N,N;A	g,(L)(N);D	H,N;A(L)(N),N;I$96,N,N;D	N,N;A(L)(N),L;w	56(F),(N,X);AC	X,L;AH	a3;I	L<<4,N,L;w(L),(L,t);C	Ty2(SB),N;AC	N,L;r	a2
C	F,m+0(FP)
A	G,36a;C(t),L;W$4,G,J;C$5,K;M(L)
C	m+0(FP),G
A	40(G),L;T	L,a1;C	g,F
A F,r0+16(FP)
R(Q)
a1:A	36a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)
a2:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn33185(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),L;A	96(F),N;W	N,L,N;P$65536,N;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),N;W$16,L,X;A	X,80(F);W$4,L,X;D	X,X;A	g,(N)(X);D	H,X;A(N)(X),X;I$92,X,X;D	X,X;A(N)(X),N;w	56(F),(X,f);AC	f,N;AH	a3;I	N<<4,X,N;w(N),(N,t);C	Ty13(SB),X;AC	X,N;r	a2
C	F,m+0(FP)
A	L,36a;C(t),N;W$4,L,G;C	K,J;C$5,K;M(N)
C	m+0(FP),L
A	40(L),N;T	N,a1
R(Q)
a1:A	36a,F;A	F,80(L)
R(Q)
a2:C	N,F;C	X,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn33192(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;A	80(F),N;A	N,80a;W$64,N,X;A	X,84a;A	X,80(F);W$60,N,N;D	N,N;C$2,f;AV	f,(L)(N);D	X,N;C$26254004,f;A	f,(L)(N);P$0,J;AB	NE,J,X,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn34757(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a0;A	F,76a;C	L,F;A	84a,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:C	g,F
A F,r0+24(FP)
R(Q)
a1:A	80a,H;A	H,80(K);A	76a,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn332(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),J
A l3+28(FP),G
q(F),AI;C$9223372035,L;AC	L,K;AU	a1;C$999999999,L;P	L,J;Ag	a0;C$11,F
A F,r0+32(FP)
R(Q)
a0:C	32(F),L;I$8,H,N;D	N,N;A	J,(L)(N);D	H,N;C	K,(L)(N);I$12,H,H;D	H,H;P$0,J;AJ	NE,J;AC$0,K;AJ	NE,K;AG	K,J,K;n	G,K,K;q	K,(L)(H);C	g,F
A F,r0+32(FP)
R(Q)
a1:C$10,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn33284(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$192,H,J;D	J,J;A(G)(J),H;O	H,a1;C	g,H;S	a2;a1:D	H,J;A(G)(J),J;I$20,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a3;C	F,H;C	K,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn33300(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$4,H,L;D	L,L;C$2,N;AV	N,(G)(L);D	H,L;C$26254004,N;A	N,(G)(L);I$124,K,L;D	L,L;A(G)(L),L;T	L,a0;I$121,L,N;D	N,N;c(G)(N),G;O	G,a1;a0:C F,8a;A H,16a;M ·gcasmFwdFn35503(SB)
C	m+0(FP),K
A	40(K),K;O	K,a2
R(Q)
a1:I$4,L,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn35515(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn33338(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	K,K;A(J)(K),K;P$0,K;Ak	a0;C	g,K;S	a6;a0:I$112,H,K;D	K,K;A(J)(K),K;O	K,a1;C	g,K;S	a6;a1:I$108,H,H;D	H,H;A(J)(H),G;AZ$31,G,a2;C	g,K;S	a4;a2:I$4,K,L;D	L,L;A(J)(L),L;P	G,L;Af	a3;C	g,K;S	a4;a3:I$12,K,K;D	K,K;A(J)(K),K;I	G<<2,K,K;D	K,K;A(J)(K),K;a4:O	K,a5;C	g,K;S	a6;a5:I$1,G,G;A	G,(J)(H);a6:C	K,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn33366(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$8,H,J;D	J,J;A(K)(J),G;T	G,a0;C	J,64a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn34825(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K;C	64a,J;A	g,(K)(J)
A	l0+8(FP),H
a0:I$16,H,J;D	J,J;A(K)(J),K;T	K,a1;C	J,64a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn34825(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K;C	64a,J;A	g,(K)(J)
A	l0+8(FP),H
a1:I$20,H,H;C F,8a;A H,16a;M ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;O	K,a2
A	l0+8(FP),F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn33418(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),G;I$8,G,L;D	L,L;A(J)(L),L;I$12,G,N;D	N,N;A(J)(N),N;P	L,N;Af	a0;I$8,H,X;D	X,X;A	K,(J)(X);I$16,G,K;D	K,K;A(J)(K),K;I$12,H,H;D	H,H;W	N,L,G;I	G,K,K;A	K,(J)(H);a0:AJ	LE,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn33526(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$324,H,J;D	J,J;A(G)(J),H;T	H,a2;D	H,L;A(G)(L),L;I$4,L,L;D	L,L;A(G)(L),G;w	56(F),(L,N);AC	N,G;AH	a4;I	G<<4,L,G;w(G),(G,t);C	Ty3(SB),L;AC	L,G;r	a3
C	F,m+0(FP)
A	K,l1+12(FP)
C	J,32a;C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),G;C	K,F
A	l1+12(FP),K
C	32a,J;S	a2;a1:
R(Q)
a2:A	K,(G)(J);A	80(F),H;I$32,H,H;A	H,80(F)
R(Q)
a3:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn33628(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A	80(F),X;A	96(F),f;W	f,X,f;P$65536,f;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),f;W$32,X,X;A	X,80(F);D	H,X;A(f)(X),X;I$36,X,X;D	X,X;A(f)(X),X;w	56(F),(f,k);AC	k,X;AH	a4;I	X<<4,f,X;w(X),(X,t);C	Ty18(SB),f;AC	f,X;r	a3
C	F,m+0(FP)
A	J,l2+16(FP)
C(t),X;C	K,J;C$1,L;C	g,N;C	g,K;M(X)
C	m+0(FP),X
A	40(X),f;O	f,a1
A	l2+16(FP),H
C	F,K;C	X,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn32055(SB)
C	m+0(FP),J
A	40(J),G;T	G,a2;a1:
R(Q)
a2:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a3:C	X,F;C	f,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn33638(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$188,H,G;D	G,G;A(J)(G),G;T	G,a0;D	G,L;A(J)(L),L;I$4,L,L;D	L,L;A(J)(L),J;w	56(F),(L,N);AC	N,J;AH	a7;I	J<<4,L,J;w(J),(J,t);C	Ty3(SB),L;AC	L,J;r	a6;C(t),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),J
A	l0+8(FP),H
a0:I$40,H,G;D	G,G;A(J)(G),G;T	G,a1;D	G,L;A(J)(L),L;I$4,L,L;D	L,L;A(J)(L),J;w	56(F),(L,N);AC	N,J;AH	a5;I	J<<4,L,J;w(J),(J,t);C	Ty3(SB),L;AC	L,J;r	a4;C(t),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),J
A	l0+8(FP),H
a1:I$44,H,K;D	K,K;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K
A	l0+8(FP),J
I$48,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn35245(SB)
C	m+0(FP),K
A	40(K),K;T	K,a3;a2:
R(Q)
a3:
R(Q)
a4:C	J,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	J,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);AK$0

TEXT ·Fn33649(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:
C	F,m+0(FP)
C	32(F),G;W$32,J,J;A	J,80(F);D	H,J;A(G)(J),J;T	J,a1;D	J,L;A(G)(L),L;I$4,L,L;D	L,L;A(G)(L),G;w	56(F),(L,N);AC	N,G;AH	a5;I	G<<4,L,G;w(G),(G,t);C	Ty3(SB),L;AC	L,G;r	a4
A	H,l0+8(FP)
C(t),K;C	J,H;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),J;T	J,a3;a2:
R(Q)
a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:S	a6

TEXT ·Fn33652(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$8,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;T	F,a2;A	F,60a;C	32(K),J;I$4,F,G;D	G,G;C	G,64a;A	g,(J)(G);D	F,G;C$25886168,L;A	L,(J)(G);C	K,F;C$28249012,H;C F,8a;A H,16a;M ·gcasmFwdFn35368(SB)
C	m+0(FP),F
A	40(F),K;T	K,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(F),K
A	l0+8(FP),J
I$4,J,J;D	J,J;A(K)(J),J;C	64a,G;A	J,(K)(G);I$4,J,J;D	J,J;A(K)(J),G;I$1,G,G;A	G,(K)(J);C	·_consts+2376(SB),J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn37808(SB);A	60a,F;a2:
A F,r0+16(FP)
R(Q)

TEXT ·Fn33671(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),N;A	96(F),X;W	X,N,X;P$65536,X;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),X;W$32,N,N;A	N,80(F);I$4,H,N;D	N,N;A(X)(N),N;D	N,N;A(X)(N),H;D	H,N;A(X)(N),N;I$60,N,N;D	N,N;A(X)(N),N;w	56(F),(X,f);AC	f,N;AH	a3;I	N<<4,X,N;w(N),(N,t);C	Ty7(SB),X;AC	X,N;r	a2
C	F,m+0(FP)
C(t),N;M(N)
C	m+0(FP),N
A	40(N),X;T	X,a1;C	g,F
A F,r0+32(FP)
R(Q)
a1:A	80(N),H;I$32,H,H;A	H,80(N)
A F,r0+32(FP)
R(Q)
a2:C	N,F;C	X,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn33690(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
q(F),AI;C$28249088,H;C F,8a;A H,16a;M ·gcasmFwdFn35368(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J
A	l0+8(FP),H
I$20,H,G;D	G,G;A(J)(G),G;T	G,a0
A	l4+24(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn33689(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;a0:C	·_consts+2384(SB),K;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn37808(SB)
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),H
I$8,H,J;D	J,J;A(K)(J),K;T	K,a2
A	l1+12(FP),J
A	l2+16(FP),G
C	G,L
A	l3+20(FP),N
A	l4+24(FP),X
C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;A X,40a;M ·gcasmFwdFn33691(SB)
C	m+0(FP),f
A	40(f),f;T	f,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn33723(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;C	32(F),L;P$65536,G;AT	a0;M Hp18(SB);S	a7;a0:W$32,J,J;A	J,80(F);C$25887388,J;P	J,H;r	a1;C	F,K;S	a3;a1:O	H,a2;C	F,K;S	a3;a2:D	H,J;A(L)(J),J;I$4,J,J;D	J,J;A(L)(J),J;w	56(F),(G,L);AC	L,J;AH	a6;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),G;AC	G,J;r	a5
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a4;a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:
R(Q)
a5:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AK$0;S	a7

TEXT ·Fn33738(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;C	32(F),L;P$65536,G;AT	a0;M Hp18(SB);S	a7;a0:W$32,J,J;A	J,80(F);C$25886724,J;P	J,H;r	a1;C	F,K;S	a3;a1:O	H,a2;C	F,K;S	a3;a2:D	H,J;A(L)(J),J;I$4,J,J;D	J,J;A(L)(J),J;w	56(F),(G,L);AC	L,J;AH	a6;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),G;AC	G,J;r	a5
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a4;a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:
R(Q)
a5:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AK$0;S	a7

TEXT ·Fn33753(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$76,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;T	F,a2;A	F,60a;C	32(K),J;D	F,G;C	G,64a;C$25887556,L;A	L,(J)(G);I$4,F,H
A	l0+8(FP),J
I$4,J,J;C	K,F;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(J),H;C	64a,K;C$25887608,J;A	J,(H)(K)
A	l0+8(FP),K
I$68,K,K;D	K,K;C(H)(K),K;A	60a,F;I$68,F,J;D	J,J;C	K,(H)(J);a2:
A F,r0+16(FP)
R(Q)

TEXT ·Fn33773(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;C$25887716,G;A	G,(K)(J);I$84,H,G;D	G,G;A(K)(G),G;T	G,a0;I$88,H,L;P	L,G;AE	a0;C	J,64a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K
A	l0+8(FP),H
C	64a,J;a0:C$25887556,G;A	G,(K)(J);I$4,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;T	K,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:
A	l0+8(FP),F
A F,r0+16(FP)
R(Q)

TEXT ·Fn33851(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),L;A	80(F),N;A	N,68a;W$16,N,X;A	X,80(F);D	J,X;A(L)(X),X;D	K,f;A(L)(f),f;W$4,N,k;D	k,k;A	g,(L)(k);I$8,f,L;I$8,X,K;W$4,N,G;C	H,J;C	L,H;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn33861(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;T	N,a0;C	g,F
A F,r0+24(FP)
R(Q)
a0:A	68a,H;A	H,80(L);C	g,H;W	F,H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn33893(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;D	J,J;A(G)(J),L;P$0,L;Af	a1;P$224,K;AH	a0;u$3,K,$29,J;n$536870908,J,J;I	J,H,H;D	H,H;A(G)(H),H;D	H,H;A	K,K;n$31,K,K;An	K,H,H;n$1,H,H;S	a2;a0:C$1,H;A	H,(G)(J);C	g,F
A F,r0+24(FP)
R(Q)
a1:C	g,H;a2:C	H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn33894(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),F;D	J,J;A(F)(J),G;P$0,G;Af	a1;P$224,K;AH	a0;u$3,K,$29,J;n$536870908,J,J;I	J,H,H;D	H,H;A(F)(H),J;A	K,K;n$31,K,K;C$1,G;AY	K,G,K;A	K,K;AG	K,J,K;A	K,(F)(H);S	a1;a0:C$1,H;A	H,(F)(J)
R(Q)
a1:
R(Q)

TEXT ·Fn33900(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),G;W$16,G,L;A	L,80(F);W$4,G,L;D	L,L;A	g,(J)(L);W$4,G,L;D	L,L;A(J)(L),N;P$0,N;Af	a8;O	H,a0;C$1,H;S	a7;a0:I$4,H,N;D	N,N;A(J)(N),N;C$944111087,X;P	X,N;AE	a1;C$3,H;S	a7;a1:I$12,H,N;D	N,N;A(J)(N),N;T	N,a9;D	N,N;A(J)(N),N;O	N,a2;C$3,H;S	a7;a2:D	N,f;A(J)(f),f;P	X,f;AE	a3;C$3,H;S	a7;a3:I$4,N,X;D	X,X;c(J)(X),X;P$2,X;AE	a4;C$3,H;S	a7;a4:I$5,N,X;D	X,X;c(J)(X),X;T	X,a5;C$3,H;S	a7;a5:I$6,N,X;D	X,X;c(J)(X),X;T	X,a6;C$3,H;S	a7;a6:I$7,N,N;D	N,N;c(J)(N),N;T	N,a9;C$3,H;a7:A	H,(J)(L);a8:C	g,H;a9:T	H,aa;I$24,H,L;D	L,L;A	K,(J)(L);I$8,H,H;D	H,H;A(J)(H),K;AG$16,K,K;A	K,(J)(H);aa:A	G,80(F)
R(Q)

TEXT ·Fn33932(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;I$360,H,J;D	J,J;A	g,(F)(J);I$16,H,J;D	J,J;A	g,(F)(J);I$364,H,J;D	J,J;A(F)(J),J;T	J,a0;I$132,J,G;D	G,G;A	g,(F)(G);I$8,J,J;D	J,J;v(F)(J),G;n$1,G,L;n$30,G,G;P$0,L;C$2,L;AB	NE,L,G,G;AV	G,(F)(J);a0:I$472,H,J;D	J,J;C$1,G;q	G,(F)(J);I$400,H,J;D	J,J;A(F)(J),J;I$384,H,G;D	G,G;A	J,(F)(G);I$388,H,J;D	J,J;A(F)(J),J;I	K<<1,J,K;I$392,H,J;D	J,J;A	K,(F)(J);I$380,H,J;D	J,J;A	K,(F)(J);I$376,H,H;D	H,H;A	K,(F)(H)
R(Q)

TEXT ·Fn34088(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$140,H,J;D	J,J;A(K)(J),K;T	K,a0;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3
A	l0+8(FP),H
a0:I$116,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35874(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),K
A	l0+8(FP),J
I$60,J,G;D	G,G;A(K)(G),H;T	H,a1;C F,8a;A H,16a;M ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),K
A	l0+8(FP),J
a1:I$4,J,G;D	G,G;A(K)(G),H;T	H,a2;C F,8a;A H,16a;M ·gcasmFwdFn35245(SB)
C	m+0(FP),K
A	40(K),K;O	K,a3
A	l0+8(FP),J
a2:C	J,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn34125(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$148,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a0;T	F,a2;A	F,68a;C	F,H;C	K,F
A	l0+8(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn34168(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;C	32(J),G;I$76,F,L;D	L,L;C	g,(G)(L);D	F,L;C$25892712,N;A	N,(G)(L);I$84,F,H
A	l0+8(FP),G
I$84,G,K;C	J,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:A	68a,F;a2:
A F,r0+16(FP)
R(Q)

TEXT ·Fn34171(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a7;a0:C	32(F),G;W$32,J,J;A	J,80(F);D	K,J;A(G)(J),J;I$32,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a6;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C(t),J;C	K,H;M(J)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),L
A	l0+8(FP),H
D	H,N;A(L)(N),N;I$16,N,N;D	N,N;A(L)(N),L;w	56(K),(N,X);AC	X,L;AH	a4;I	L<<4,N,L;w(L),(L,t);C	Ty12(SB),N;AC	N,L;r	a3;C(t),L;C	g,J;C	F,G;C	K,F
A	l1+12(FP),K
M(L)
C	m+0(FP),L
A	40(L),N;T	N,a2;a1:
R(Q)
a2:A	80(L),F;I$32,F,F;A	F,80(L)
R(Q)
a3:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AK$0;S	a7

TEXT ·Fn34214(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;D	H,G;C$25894868,L;A	L,(J)(G);I$4,H,H;I$4,K,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),J
I$40,J,H
A	l1+12(FP),J
I$40,J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l0+8(FP),J
I$76,J,H
A	l1+12(FP),J
I$76,J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:
A	l0+8(FP),F
A F,r0+16(FP)
R(Q)

TEXT ·Fn34284(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),K;C	H,F;S	a2;a0:C	H,F
A F,r0+16(FP)
R(Q)
a1:I$1,H,H;a2:D	H,J;c(K)(J),G;W$65,G,L;n$255,L,L;AG$32,G,N;P$26,L;AB	LO,N,G,G;q	G,(K)(J);Ad$255,G;r	a1;C	F,H;S	a0

TEXT ·Fn34285(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0;C	32(F),K;C	H,F;S	a2;a0:C	H,F
A F,r0+16(FP)
R(Q)
a1:I$1,H,H;a2:D	H,J;c(K)(J),G;W$97,G,L;n$255,L,L;W$32,G,N;P$26,L;AB	LO,N,G,G;q	G,(K)(J);Ad$255,G;r	a1;C	F,H;S	a0

TEXT ·Fn34350(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;a0:I$8,H,J;D	J,J;A(K)(J),G;I$1,G,L;A	L,(K)(J);I$4,H,J;D	J,J;A(K)(J),J;D	J,J;A(K)(J),J;D	J,J;A(K)(J),J;AY$2,G,G;I	G<<1,G,G;I	J,G,J;D	J,J;A(K)(J),F;T	F,a0;I$12,H,H;D	H,H;A(K)(H),J;I$1,J,J;A	J,(K)(H)
A F,r0+16(FP)
R(Q)

TEXT ·Fn34391(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$4,H,J;D	J,J;c(K)(J),J;T	J,a2;P$1,J;AE	a1;P$2,J;AE	a0;M Hp18(SB);S	a4;a0:I$28,H,H;D	H,H;A(K)(H),H;I$4,H,H;D	H,H;A(K)(H),H;P$0,H;C$9844351,K;AB	NE,H,K,F
A F,r0+16(FP)
R(Q)
a1:I$19,H,H;S	a3;a2:C$9844351,H;a3:C	H,F
A F,r0+16(FP)
R(Q)
a4:S	a4

TEXT ·Fn34485(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;D	K,J;A(F)(J),J;P$12,J;AE	a2;P$13,J;r	a0;I$88,H,H;D	H,H;A(F)(H),H;I$10,K,K;D	K,K;AV(F)(K),K;I	K<<3,H,H;D	H,H;AA(F)(H),F1;S	a1;a0:AA	·gcf64_c19d6f3454000000(SB),F1;a1:AA	F1,F0
AA F0,r0+16(FP)
R(Q)
a2:I$10,K,H;D	H,H;AV(F)(H),F;As	F,F0
AA F0,r0+16(FP)
R(Q)

TEXT ·Fn34486(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;I$76,H,J;D	J,J;A(F)(J),J;I	K<<4,J,K;D	K,J;A(F)(J),J;n$-2,J,G;P$12,G;r	a1;P$12,J;AE	a0;I$88,H,H;D	H,H;A(F)(H),H;I$10,K,K;D	K,K;AV(F)(K),K;I	K<<3,H,H;D	H,H;AA(F)(H),F1;S	a2;a0:I$10,K,H;D	H,H;AV(F)(H),F;As	F,F0
AA F0,r0+16(FP)
R(Q)
a1:AA	g,F1;a2:AA	F1,F0
AA F0,r0+16(FP)
R(Q)

TEXT ·Fn34540(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;D	G,N;A(L)(N),X;P$0,X;Af	a2;P	K,J;r	a0;C$1,H;A	H,(L)(N);S	a2;a0:
C	F,m+0(FP)
A	K,l1+12(FP)
I$8,J,N;D	N,N;A(L)(N),N;I$4,J,X;D	X,X;AV(L)(X),L;u$5,L,$27,X;P$0,L;AB	LT,N,X,G;C	K,H;C	J,K;C	g,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn35560(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a1;C	g,F
A F,r0+24(FP)
R(Q)
a1:
A	l1+12(FP),F
A F,r0+24(FP)
R(Q)
a2:C	K,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn34590(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;P$212,H;Ag	a0;C	g,H;S	a3;a0:C	32(F),K;C	·_consts+2392(SB),J;I	H<<2,J,H;D	H,H;A(K)(H),H;O	H,a1;C	g,H;S	a3;a1:C	·_consts+2400(SB),J;I	H,J,J;D	J,J;q(K)(J),J;P$0,J;Af	a2;C	g,H;S	a3;a2:C	·_consts+2408(SB),J;I	H,J,J;D	J,J;c(K)(J),K;C$25958449,J;I	J,H,H;P$0,K;AB	NE,H,g,H;a3:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn34670(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),J;W	J,K,J;P$65536,J;AT	a0;M Hp18(SB);S	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
W$32,K,K;A	K,80(F);I$112,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35791(SB);C 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),J
A	l0+8(FP),H
D	H,G;A(J)(G),G;I$68,G,G;D	G,G;A(J)(G),J;w	56(K),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty4(SB),G;AC	G,J;r	a3;C	F,64a;C(t),J;C	F,G;C	K,F;C	G,K;M(J)
C	m+0(FP),J
A	40(J),G;T	G,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:A	80(J),H;I$32,H,H;A	H,80(J);C	64a,F
A F,r0+16(FP)
R(Q)
a3:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:S	a5

TEXT ·Fn34842(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;D	K,N;A(L)(N),N;I$4,K,K;D	K,K;A(L)(K),K;D	H,X;I$4,H,f;D	f,f;P	K,J;AB	LT,J,K,k;P$0,J;AB	GE,k,g,J;I	J,N,N;A	N,(L)(X);W	J,K,K;P	K,G;AB	LT,G,K,K;P$0,G;AB	GE,K,g,K;A	K,(L)(f);C	H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn34940(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;P$65536,K;Aw	ag;u$10,K,$22,N;I$8,H,X;D	X,X;C$55232,f;I	f,N,N;A(L)(X),f;O	f,a0;C	g,N;S	ae;a0:D	f,k;v(L)(k),k;I$12,H,U;D	U,U;n$65535,N,G;I$2,f,N;C	k,J;A(L)(U),Y;Ac$31,Y,a3;P	G,J;r	a7;A	N,(L)(X);W$1,Y,X;A	X,(L)(U);T	Y,a1;C$1,J;S	aa;a1:D	N,N;v(L)(N),N;P$64,N;AH	a2;C$1,J;S	aa;a2:u$15,N,$17,N;l$3,N,N;S	ae;a3:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
P$48,J;AW	ad;P$64,J;AW	a6;AV	k,Y;Ac$31,Y,a7;C$16448,Y;P	Y,J;AW	a5;C$32704,N;P	N,J;AW	a4;I$6,f,N;S	a5;a4:I$4,f,N;a5:n$63,k,J;P$47,J;Ag	ac;a6:D	N,f;v(L)(f),f;P	G,f;AE	a8;a7:A	g,(L)(X);C	g,J;S	aa;a8:I$2,N,N;A	N,(L)(X);W$49,J,X;A	X,(L)(U);P$48,J;AE	a9;C$1,J;S	aa;a9:D	N,N;v(L)(N),N;P$64,N;AH	ab;C$1,J;aa:C	J,N;S	ae;ab:u$15,N,$17,N;l$3,N,N;S	ae;ac:C	N,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn34938(SB);A 32a,F
C	m+0(FP),L
C	32(L),N
A	l0+8(FP),H
A	l1+12(FP),K
C	F,J;C	L,F;C	N,L;C	J,N;S	ae;ad:C	N,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn34938(SB);A 32a,F
C	m+0(FP),L
C	32(L),N
A	l0+8(FP),H
A	l1+12(FP),K
C	F,J;C	L,F;C	N,L;C	J,N;ae:Ac$0,N,af;C	g,H;S	av;af:n$1023,K,N;C$56320,X;AG	X,N,K;ag:I$8,H,N;D	N,N;A(L)(N),X;O	X,ah;C	g,H;S	av;ah:D	X,f;v(L)(f),f;I$12,H,k;D	k,k;I$2,X,U;C	f,J;A(L)(k),Y;Ac$31,Y,ak;P	J,K;r	ao;A	U,(L)(N);W$1,Y,H;A	H,(L)(k);T	Y,ai;C$1,F;S	ar;ai:D	U,H;v(L)(H),H;P$64,H;AH	aj;C$1,F;S	ar;aj:u$15,H,$17,H;l$3,H,H;S	av;ak:P$48,J;AW	au;P$64,J;AW	an;AV	f,Y;Ac$31,Y,ao;C$16448,Y;P	Y,J;AW	am;C$32704,U;P	U,J;AW	al;I$6,X,U;S	am;al:I$4,X,U;am:n$63,f,J;P$47,J;Ag	at;an:D	U,H;v(L)(H),H;P	H,K;AE	ap;ao:A	g,(L)(N);C	g,F;S	ar;ap:I$2,U,H;A	H,(L)(N);W$49,J,K;A	K,(L)(k);P$48,J;AE	aq;C$1,F;S	ar;aq:D	H,H;v(L)(H),H;P$64,H;AH	as;C$1,F;ar:C	F,H;S	av;as:u$15,H,$17,H;l$3,H,H;S	av;at:C	K,G;C	U,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn34938(SB);A 32a,F;C	F,H;S	av;au:C	K,G;C	U,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn34938(SB);A 32a,F;C	F,H;av:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn34967(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:
C	F,m+0(FP)
C	32(F),G;W$32,J,J;A	J,80(F);I$96,H,J;D	J,J;A(G)(J),J;T	J,a1;D	J,L;A(G)(L),L;I$4,L,L;D	L,L;A(G)(L),G;w	56(F),(L,N);AC	N,G;AH	a5;I	G<<4,L,G;w(G),(G,t);C	Ty3(SB),L;AC	L,G;r	a4
A	H,l0+8(FP)
C(t),K;C	J,H;M(K)
C	m+0(FP),F
A	40(F),K;O	K,a2
A	l0+8(FP),H
a1:I$24,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;T	J,a3;a2:
R(Q)
a3:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a4:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:S	a6

TEXT ·Fn34970(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a7;a0:C	32(F),L;W$32,G,G;A	G,80(F);D	H,G;A(L)(G),N;I$96,N,N;D	N,N;A(L)(N),L;w	56(F),(N,X);AC	X,L;AH	a6;I	L<<4,N,L;w(L),(L,t);C	Ty2(SB),N;AC	N,L;r	a5
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,32a;C(t),G;C	g,K;C	g,J;M(G)
C	m+0(FP),F
A	40(F),G;O	G,a1;C	32(F),J;C	32a,G;A(J)(G),G;I$20,G,G;D	G,G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),H;AC	H,J;r	a3;C(t),K
A	l0+8(FP),H
M(K)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(Q)
a3:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AK$0;S	a7

TEXT ·Fn34971(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a7;a0:C	32(F),L;W$32,G,G;A	G,80(F);D	H,G;A(L)(G),N;I$96,N,N;D	N,N;A(L)(N),L;w	56(F),(N,X);AC	X,L;AH	a6;I	L<<4,N,L;w(L),(L,t);C	Ty2(SB),N;AC	N,L;r	a5
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,32a;C(t),G;C	g,K;C	g,J;M(G)
C	m+0(FP),F
A	40(F),G;O	G,a1;C	32(F),J;C	32a,G;A(J)(G),G;I$24,G,G;D	G,G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),H;AC	H,J;r	a3;C(t),K
A	l0+8(FP),H
M(K)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(Q)
a3:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	L,F;C	N,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AK$0;S	a7

TEXT ·Fn34976(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$24,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;T	F,a0;C	32(K),H;D	F,K;C$26224340,J;A	J,(H)(K)
A	l0+8(FP),J
I$4,J,G;D	G,G;C(H)(G),G;I$4,F,L;D	L,L;C	G,(H)(L);I$12,J,G;D	G,G;C(H)(G),G;I$12,F,L;D	L,L;C	G,(H)(L);C$26224548,G;A	G,(H)(K);I$20,J,K;D	K,K;A(H)(K),K;I$20,F,J;D	J,J;A	K,(H)(J);a0:
A F,r0+16(FP)
R(Q)
a1:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn34978(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$12,H,J;D	J,J;A(K)(J),J;I$8,H,G;D	G,G;A	J,(K)(G);I$16,H,L;D	L,L;A(K)(L),L;P	J,L;Ak	a0;I$1,J,L;A	L,(K)(G);I$20,H,H;D	H,H;A(K)(H),H;I	J<<1,H,H;D	H,H;v(K)(H),H;S	a1;a0:C$65535,H;a1:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn34979(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$16,H,J;D	J,J;A(K)(J),J;I$8,H,G;D	G,G;A	J,(K)(G);I$12,H,L;D	L,L;A(K)(L),L;P	J,L;AT	a0;W$1,J,J;A	J,(K)(G);I$20,H,H;D	H,H;A(K)(H),H;I	J<<1,H,H;D	H,H;v(K)(H),H;S	a1;a0:C$65535,H;a1:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn34982(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$8,H,J;D	J,J;A(K)(J),G;I$1,G,G;I$16,H,L;D	L,L;A(K)(L),L;P	G,L;Ak	a0;I$20,H,H;D	H,H;A(K)(H),H;I	G<<1,H,H;D	H,H;v(K)(H),H;S	a1;a0:C	L,G;C$65535,H;a1:A	G,(K)(J);C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn34985(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$8,H,J;D	J,J;A(K)(J),G;I$12,H,L;D	L,L;A(K)(L),L;P	G,L;AT	a0;W$1,G,G;A	G,(K)(J);I$20,H,H;D	H,H;A(K)(H),H;I	G<<1,H,H;D	H,H;v(K)(H),H;S	a1;a0:C$65535,H;a1:n$65535,H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn35046(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$8,H,J;D	J,J;A(K)(J),G;T	G,a0
C	F,m+0(FP)
C	J,48a;A	G,40a;C	g,H;S	a2;a0:
R(Q)
a1:I$4,H,H;a2:I	G,H,L;D	L,L;A(K)(L),L;T	L,a3;A	H,44a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn35031(SB)
C	m+0(FP),F
A	40(F),K;O	K,a4;C	32(F),K;A	44a,H;C	48a,J;A	40a,G;a3:P$76,H;r	a1;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),J;O	J,a4;C	32(K),F;C	48a,H;A	g,(F)(H);S	a0;a4:
R(Q)

TEXT ·Fn35206(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;P$0,K;Ak	a0
A	H,l0+8(FP)
C	32(F),J;I$12,H,G;S	a3;a0:C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1
R(Q)
a1:
R(Q)
a2:W$1,K,K;I$16,G,G;a3:D	G,L;c(J)(L),L;AZ$0,L,a4;A	G,52a;A	K,48a;W$8,G,K;D	K,K;A(J)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),J
A	l0+8(FP),H
A	48a,K;A	52a,G;a4:P$1,K;r	a2;S	a0

TEXT ·Fn35208(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;D	J,L;A(G)(L),N;P$0,N;Af	a4
C	F,m+0(FP)
T	K,a1;P$1,K;AE	a0;C$16,H;A	H,(G)(L);S	a4;a0:C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn35207(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a2;C	32(J),H;I$8,F,K;D	K,K;A(H)(K),F
A F,r0+24(FP)
R(Q)
a1:C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn35207(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a3;a2:C	g,F
A F,r0+24(FP)
R(Q)
a3:C	32(J),H;D	F,K;A(H)(K),F
A F,r0+24(FP)
R(Q)
a4:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn35289(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0
C	F,m+0(FP)
C	32(F),K;I$4,H,J;D	J,J;A(K)(J),J;T	J,a1
A	H,l0+8(FP)
S	a4;a0:
R(Q)
a1:C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),K;T	K,a0;a2:
R(Q)
a3:C	32(F),K
A	l0+8(FP),H
A	48a,J;a4:I$4,J,G;D	G,G;A(K)(G),G;A	G,48a;I$12,J,L;D	L,L;c(K)(L),L;T	L,a5;A	J,52a;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;A	52a,J;a5:C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;A	48a,H;O	H,a3
A	l0+8(FP),H
S	a1

TEXT ·Fn35326(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),G;I$4,G,G;D	G,G;A(J)(G),H;D	H,L;c(J)(L),L;O	L,a0;C	g,F;C	g,H;S	a1;a0:
C	F,m+0(FP)
A	K,l1+12(FP)
C	G,64a;A	H,60a;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;A	60a,K;I	K,F,G;I$1,G,G;C	64a,L;A	G,(J)(L)
A	l1+12(FP),K
A	60a,H;a1:T	K,a2;D	K,K;A	F,(J)(K);a2:C	H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn35445(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$24,H,J;D	J,J;A(K)(J),J;I$48,H,G;D	G,G;A(K)(G),G;AG	G,J,J;O	J,a2;I$44,H,J;D	J,J;A(K)(J),J;T	J,a2;I$4,J,G;D	G,G;A(K)(G),K;T	K,a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn35875(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C	32(F),K
A	l0+8(FP),J
I$36,J,J;D	J,J;A(K)(J),H;T	H,a2;C	J,48a;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:
R(Q)
a1:C	32(K),F;C	48a,H;C	g,(F)(H);a2:
R(Q)

TEXT ·Fn35466(SB),$64-12
E
C m+0(FP),F
C	32(F),K;C	·_consts+2416(SB),J;A(K)(J),J;T	J,a0
C	F,m+0(FP)
A	J,52a;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn35230(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K;A	52a,J;I$4,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;A	52a,H;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),K;a0:C	·_consts+2424(SB),H;A	g,(K)(H);C	·_consts+2416(SB),H;A	g,(K)(H);C$1,F
A F,r0+8(FP)
R(Q)
a1:C	g,F
A F,r0+8(FP)
R(Q)

TEXT ·Fn35523(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;A	80(F),G;A	G,52a;W$16,G,L;A	L,80(F);I$4,H,N;D	N,N;C$2,X;AV	X,(J)(N);D	H,N;C$26254004,X;A	X,(J)(N);D	K,N;C(J)(N),N;W$8,G,G;D	G,G;C	N,(J)(G);D	L,G;C	N,(J)(G);C	L,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn35524(SB)
C	m+0(FP),J
A	40(J),G;T	G,a0
R(Q)
a0:A	52a,F;A	F,80(J)
R(Q)

TEXT ·Fn35527(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn35515(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:
A F,r0+16(FP)
R(Q)

TEXT ·Fn35530(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,K,G;D	G,G;A(J)(G),G;I$4,K,L;D	L,L;AV(J)(L),L;u$5,L,$27,N;P$0,L;AB	LT,G,N,G;P	G,H;AH	a1;I$16,K,G;D	G,G;A(J)(G),G;AZ$1,L,a0;I$6,K,G;a0:I	H<<1,G,H;D	H,H;v(J)(H),H;S	a2;a1:C$65535,H;a2:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn35537(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$8,H,G;D	G,G;A(J)(G),G;I$4,H,L;D	L,L;AV(J)(L),L;u$5,L,$27,N;P$0,L;AB	LT,G,N,G;P	G,K;AH	a1;I$16,H,G;D	G,G;A(J)(G),G;AZ$1,L,a0;I$6,H,G;a0:I	K<<1,G,H;D	H,H;v(J)(H),H;S	a2;a1:C$65535,H;a2:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn3555(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$120,H,J;D	J,J;C(K)(J),G;I$1,G,G;C	G,(K)(J);I$104,H,J;D	J,J;c(K)(J),G;T	G,a0
A	H,l0+8(FP)
C	J,48a;I$96,H,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K;C	48a,J;A	g,(K)(J)
A	l0+8(FP),H
a0:I$112,H,J;D	J,J;A(K)(J),H;T	H,a1;C	J,48a;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),J;O	J,a2;C	32(K),F;C	48a,H;A	g,(F)(H);a1:
R(Q)
a2:
R(Q)

TEXT ·Fn35571(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;A(K)(J),J;T	J,a3;I$16,J,G;D	G,G;I$4,J,L;D	L,L;AV(K)(L),L;A(K)(G),G;AZ$1,L,a0;I$6,J,G;a0:I$8,J,J;D	J,J;A(K)(J),J;u$5,L,$27,N;P$0,L;AB	LT,J,N,J;O	G,a1;C	g,F;S	a4;a1:C	K,48a;A	J,40a;A	G,44a;W$32,J,F;C$32,H;T H,gcasmdivs128;AR$1,H;AE gcasmdivs128;BA H,F,F;B gcasmdivd128;gcasmdivs128:V(F,H),8a;M Hp233(SB);A 16a,F;gcasmdivd128:A	40a,K;P$0,K;Ak	a2;A	44a,G;C	48a,H;C	G,J;C	g,L;S	a5;a2:C	g,F;S	a4;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:P$1,F;C$1,H;AB	LS,H,F,F
A F,r0+16(FP)
R(Q)
a5:D	G,N;v(H)(N),N;C$37,X;Aj	L,N,X,L;I	F<<1,G,G;I$2,G,G;I	K<<1,J,N;P	G,N;AU	a5;C	L,F;S	a4

TEXT ·Fn35624(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;W$1568,K,H;P$684,H;AH	a0;C$25991328,H;C$-1568,J;S	a2;a0:C$68288,H;W	H,K,H;P$1031,H;Ag	a1;C	g,H;S	a3;a1:C$25992016,H;C$-68288,J;a2:C	32(F),G;I	H,K,H;I	J,H,H;D	H,H;c(G)(H),H;a3:C	H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn35644(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;T	J,ae;C	32(F),G;D	J,J;A(G)(J),L;P$0,L;Ak	a0;C	g,H;S	af;a0:T	H,ac;I$4,H,L;D	L,L;I$88,H,N;D	N,N;A(G)(N),N;n$-268435456,N,X;A(G)(L),L;C$1610612736,f;P	f,X;r	a6;n$268435455,N,N;I$48,L,X;D	X,X;A(G)(X),X;P	N,X;Ak	a1;I$44,L,L;D	L,L;A(G)(L),L;I	N<<1,L,L;S	a2;a1:I$28,L,f;D	f,f;A(G)(f),f;W	X,N,N;I	N<<1,f,L;a2:D	L,N;v(G)(N),N;n$64512,N,X;C$56320,f;P	f,X;r	a5;C	N,H;C$57326,X;P	X,H;AU	a3;I$2,L,H;n$1023,N,L;S	aa;a3:C$57342,N;P	N,H;AU	a4;I$2,L,N;D	N,N;v(G)(N),N;AG	H<<16,N,H;I$4,L,L;C$537985024,N;I	N,H,H;C	H,F;C	L,H;C	F,L;S	aa;a4:I$4,L,H;D	H,H;v(G)(H),H;I$2,L,N;D	N,N;v(G)(N),N;I$6,L,L;AG	N<<16,H,H;C	H,F;C	L,H;C	F,L;S	aa;a5:
C	F,m+0(FP)
A	K,l1+12(FP)
C	J,64a;A	L,60a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn35766(SB);A 24a,F
C	m+0(FP),K
C	32(K),G
A	l1+12(FP),K
C	64a,J;A	60a,H;C	F,L;S	aa;a6:C$268435455,H;P	H,N;Ag	a7;C	g,H;C	g,L;S	aa;a7:T	N,a8;I$24,L,H;D	H,H;A(G)(H),H;I	N<<2,H,H;S	a9;a8:C$26272368,H;a9:D	H,L;A(G)(L),L;I$4,H,H;aa:T	K,ab;D	K,K;A	L,(G)(K);ab:O	H,af;C$17,F;S	ad;ac:C$1,F;ad:A	F,(G)(J);ae:C	g,H;af:C	H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn3573(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F
A	l1+12(FP),G
C$1,K;S	a3;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K
A	l1+12(FP),G
D	G,L;C	K,(H)(L);C$4,K;a3:I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn35774(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;P$0,J;Ak	a0;C	32(F),F;S	a2;a0:
R(Q)
a1:I$2,H,H;I$2,K,K;W$1,J,J;a2:D	K,G;v(F)(G),G;D	H,L;AV	G,(F)(L);T	G,a0;P$1,J;AU	a1;S	a0

TEXT ·Fn35777(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;P$0,J;Ak	a0;C	32(F),G;C	H,F;S	a3;a0:C	g,F;a1:
A F,r0+24(FP)
R(Q)
a2:I$2,K,K;a3:D	H,L;v(G)(L),L;D	K,N;v(G)(N),N;W	N,L,L;O	L,a4;I$2,H,H;I	J<<1,F,L;P	H,L;AU	a2;S	a0;a4:C	L,F;S	a1

TEXT ·Fn3579(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F
A	l1+12(FP),K
C$1,G;S	au;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;C$55295,G;P	G,K;AU	a3;u$4,K,$28,G;n$268435454,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,K;I	G<<2,K,K;S	a8;a3:C$65535,G;P	G,K;AU	a6;C$56320,G;P	G,K;AH	a4;C$640,G;S	a5;a4:C	g,G;a5:u$4,K,$28,L;n$268435454,L,L;I	L,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;S	a8;a6:C$1114111,G;P	G,K;Ag	a7;C$4756,K;S	a8;a7:u$10,K,$22,G;n$4194302,G,G;w	·_consts+296(SB),(L,N);I	G,L,G;D	G,G;v(H)(G),G;u$4,K,$28,L;n$126,L,L;I	G<<1,L,G;I	G,N,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;a8:C	·_consts+304(SB),G;I	K<<1,G,K;D	K,K;v(H)(K),K;u$6,K,$26,G;O	G,a9;AA	·gcf64_c19d6f3454000000(SB),F0;S	at;a9:P$703,K;AU	aa;W$1,G,K;D	K,K;Au	K,F0;S	at;aa:P$1343,K;AU	ab;W$11,G,K;D	K,K;Au	K,F0;S	at;ab:C$11263,L;P	L,K;AU	ac;W$21,G,K;D	K,K;Au	K,F0;S	at;ac:C$30719,L;P	L,K;AU	ad;u$10,K,$22,G;W$12,G,G;u$6,K,$4,K;I$1,K,K;As	G,F1;D	K,K;Au	K,F2;FDIVD	F2,F1,F0;S	at;ad:C$49151,L;P	L,K;AU	ap;u$11,K,$21,G;W$14,G,G;u$6,K,$5,K;D	G,G;Au	G,F0;P$2,K;AH	ae;I$2,K,K;S	am;ae:AA	·gcf64_40c3880000000000(SB),F1;Am	F0,F1,F0;P$6,K;AH	af;W$2,K,K;S	am;af:Am	F1,F0,F0;P$10,K;AH	ag;W$6,K,K;S	am;ag:Am	F1,F0,F0;P$14,K;AH	ah;W$10,K,K;S	am;ah:Am	F1,F0,F0;P$18,K;AH	ai;W$14,K,K;S	am;ai:Am	F1,F0,F0;P$22,K;AH	aj;W$18,K,K;S	am;aj:Am	F1,F0,F0;P$26,K;AH	ak;W$22,K,K;S	am;ak:Am	F1,F0,F0;P$30,K;AH	al;W$26,K,K;S	am;al:Am	F0,F1,F0;W$30,K,K;am:P$1,K;r	an;AA$(10.0),F1;Am	F1,F0,F0;S	at;an:P$2,K;r	ao;AA	·gcf64_4059000000000000(SB),F1;Am	F1,F0,F0;S	at;ao:P$3,K;r	at;AA	·gcf64_408f400000000000(SB),F1;Am	F1,F0,F0;S	at;ap:C$51455,L;P	L,K;AU	aq;u$4,K,$28,G;n$12,G,G;C	·_consts+312(SB),L;I	G,L,G;D	G,G;A(H)(G),G;u$8,K,$24,K;W$191,K,K;Al	K,G,K;D	K,K;Au	K,F0;S	at;aq:C$52991,L;P	L,K;AU	ar;Aq$1,G,$2,K;AG$1,K,K;W$804,G,G;u$2,G,$30,G;A	G,G;n$31,G,G;C$20,L;AY	G,L,G;D	K,K;Au	K,F1;D	G,K;Au	K,F2;FDIVD	F2,F1,F0;S	at;ar:C$54015,L;P	L,K;Ag	as;AA	·gcf64_c19d6f3454000000(SB),F0;S	at;as:Aq$1,G,$2,K;AG$1,K,K;W$828,G,G;u$2,G,$30,G;A	G,G;n$31,G,G;C$32,L;AY	G,L,G;D	K,K;Au	K,F1;D	G,K;Au	K,F2;FDIVD	F2,F1,F0;at:
A	l1+12(FP),K
D	K,G;AA	F0,(H)(G);C$5,G;au:I$8,K,K;D	K,K;A	G,(H)(K);A	F,80(J)
R(Q)

TEXT ·Fn3582(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,60a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	60a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),G;AR$1,F;r	a2;C$1,F;S	a3;a2:A	60a,L;W$4,L,L;D	L,L;A(G)(L),G
A	l1+12(FP),L
D	L,L;C	L,64a;u$4,G,$28,L;P$1114112,G;AB	LO,L,G,K;C	J,F;C$26081620,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn35193(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	F,L;C	64a,N;C	L,(G)(N);C$4,F;a3:
A	l1+12(FP),H
I$8,H,H;D	H,H;A	F,(G)(H);A	60a,F;A	F,80(J)
R(Q)

TEXT ·Fn35829(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$72,H,J;D	J,J;A(G)(J),H;T	H,a2;D	H,L;A(G)(L),L;I$4,L,L;D	L,L;A(G)(L),G;w	56(F),(L,N);AC	N,G;AH	a4;I	G<<4,L,G;w(G),(G,t);C	Ty3(SB),L;AC	L,G;r	a3
C	F,m+0(FP)
C	J,32a;C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),G;C	K,F;C	32a,J;S	a2;a1:
R(Q)
a2:A	g,(G)(J);A	80(F),H;I$32,H,H;A	H,80(F)
R(Q)
a3:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn35846(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;I$48,H,J;D	J,J;c(K)(J),J;T	J,a0;I$40,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K
A	l0+8(FP),H
a0:I$52,H,J;D	J,J;A(K)(J),G;T	G,a1;C	J,48a;C	·_consts+2432(SB),J;I	G,J,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),K;C	48a,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),K;T	K,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn35891(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),f;A	80(F),k;W$16,k,U;A	U,80(F);W$4,k,U;D	U,U;A	K,(f)(U);D	J,U;A(f)(U),U;P$0,U;Af	a0
C	F,m+0(FP)
A	k,100a;I$12,H,U;D	U,U;A(f)(U),U;I$4,H,Y;D	Y,Y;A(f)(Y),K;W$4,k,L;C	U,H;C$23081,G;C	g,N;C	J,X;C$4,J;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;A X,40a;M ·gcasmFwdFn34868(SB)
C	m+0(FP),f
A	40(f),k;O	k,a1;C	f,F;A	100a,k;a0:A	k,80(F)
R(Q)
a1:
R(Q)

TEXT ·Fn35894(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;I$4,H,J;D	J,J;C	g,(K)(J);I$12,H,J;D	J,J;C	g,(K)(J);D	H,J;C$26276456,G;A	G,(K)(J);C$32,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),H
A	l0+8(FP),K
I$16,K,J;D	J,J;A	F,(H)(J);O	F,a0
A	l1+12(FP),J
D	J,J;C$7,G;A	G,(H)(J);C	K,F
A F,r0+16(FP)
R(Q)
a0:I$8,K,J;D	J,J;C$8,G;A	G,(H)(J);C	K,F
A F,r0+16(FP)
R(Q)
a1:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn35904(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;I$4,H,J;D	J,J;C	g,(K)(J);I$12,H,J;D	J,J;C	g,(K)(J);D	H,J;C$26276508,G;A	G,(K)(J);C$64,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),H
A	l0+8(FP),K
I$16,K,J;D	J,J;A	F,(H)(J);O	F,a0
A	l1+12(FP),F
D	F,F;C$7,K;A	K,(H)(F)
R(Q)
a0:I$8,K,F;D	F,F;C$8,K;A	K,(H)(F)
R(Q)
a1:
R(Q)

TEXT ·Fn3600(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F;C$1,K;S	a9;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;C$55295,G;P	G,K;AU	a3;u$4,K,$28,G;n$268435454,G,G;C	·_consts+328(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,K;I	G<<2,K,K;S	a8;a3:C$65535,G;P	G,K;AU	a6;C$56320,G;P	G,K;AH	a4;C$640,G;S	a5;a4:C	g,G;a5:u$4,K,$28,L;n$268435454,L,L;I	L,G,G;C	·_consts+328(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;S	a8;a6:C$1114111,G;P	G,K;Ag	a7;C$6052,K;S	a8;a7:u$10,K,$22,G;n$4194302,G,G;w	·_consts+320(SB),(L,N);I	L,G,G;D	G,G;v(H)(G),G;u$4,K,$28,L;n$126,L,L;I	G<<1,L,G;I	N,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;a8:w	·_consts+328(SB),(G,L);I	K<<1,G,K;D	K,K;v(H)(K),K;I	K<<2,L,K;D	K,K;A(H)(K),K;n$1,K,K;P$0,K;C$3,K;C$2,G;AB	NE,K,G,K;a9:
A	l1+12(FP),G
I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn36002(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a0
C	F,m+0(FP)
C	32(F),J;D	H,G;A(J)(G),J;T	J,a1
A	H,l0+8(FP)
I$4,H,G;S	a4;a0:
R(Q)
a1:C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn36083(SB)
C	m+0(FP),J
A	40(J),J;T	J,a0;a2:
R(Q)
a3:I$4,G,G;a4:A	G,52a;C	J,H;C	g,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn36083(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C	32(F),J;A	52a,G;D	G,L;A(J)(L),J;O	J,a3
A	l0+8(FP),H
S	a1

TEXT ·Fn3601(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F;C$1,K;S	a9;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;C$55295,G;P	G,K;AU	a3;u$4,K,$28,G;n$268435454,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,K;I	G<<2,K,K;S	a8;a3:C$65535,G;P	G,K;AU	a6;C$56320,G;P	G,K;AH	a4;C$640,G;S	a5;a4:C	g,G;a5:u$4,K,$28,L;n$268435454,L,L;I	L,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;S	a8;a6:C$1114111,G;P	G,K;Ag	a7;C$4756,K;S	a8;a7:u$10,K,$22,G;n$4194302,G,G;w	·_consts+296(SB),(L,N);I	G,L,G;D	G,G;v(H)(G),G;u$4,K,$28,L;n$126,L,L;I	G<<1,L,G;I	G,N,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;a8:C	·_consts+304(SB),G;I	K<<1,G,K;D	K,K;v(H)(K),K;n$31,K,K;P$2,K;C$3,K;C$2,G;AB	EQ,K,G,K;a9:
A	l1+12(FP),G
I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn3604(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F;C$1,K;S	a9;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;C$55295,G;P	G,K;AU	a3;u$4,K,$28,G;n$268435454,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,K;I	G<<2,K,K;S	a8;a3:C$65535,G;P	G,K;AU	a6;C$56320,G;P	G,K;AH	a4;C$640,G;S	a5;a4:C	g,G;a5:u$4,K,$28,L;n$268435454,L,L;I	L,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;S	a8;a6:C$1114111,G;P	G,K;Ag	a7;C$4756,K;S	a8;a7:u$10,K,$22,G;n$4194302,G,G;w	·_consts+296(SB),(L,N);I	G,L,G;D	G,G;v(H)(G),G;u$4,K,$28,L;n$126,L,L;I	G<<1,L,G;I	G,N,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;a8:C	·_consts+304(SB),G;I	K<<1,G,K;D	K,K;v(H)(K),K;n$31,K,K;P$9,K;C$3,K;C$2,G;AB	EQ,K,G,K;a9:
A	l1+12(FP),G
I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn36055(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a0;C	32(F),J;I	H,K,G;I$12,G,G;D	G,G;c(J)(G),G;T	G,a2;S	a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	H,F
A F,r0+16(FP)
R(Q)
a2:I	K<<2,H,H;I$4,H,H;D	H,H;A(J)(H),H;I	K,H,G;I$12,G,G;D	G,G;c(J)(G),G;T	G,a2;S	a1

TEXT ·Fn3607(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F;C$1,K;S	ac;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;W$97,K,G;W$65,K,L;AR$26,G;AJ	LO,G;P$37,L;AJ	LS,L;Ad	G,L;AE	a3;C$1,K;S	ab;a3:C$65345,G;W	G,K,G;C$65313,L;W	L,K,L;AR$26,G;AJ	LO,G;P$37,L;AJ	LS,L;Ad	G,L;AE	a4;C$1,K;S	ab;a4:C$55295,G;P	G,K;AU	a5;u$4,K,$28,G;n$268435454,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,K;I	G<<2,K,K;S	aa;a5:C$65535,G;P	G,K;AU	a8;C$56320,G;P	G,K;AH	a6;C$640,G;S	a7;a6:C	g,G;a7:u$4,K,$28,L;n$268435454,L,L;I	L,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;S	aa;a8:C$1114111,G;P	G,K;Ag	a9;C$4756,K;S	aa;a9:u$10,K,$22,G;n$4194302,G,G;w	·_consts+296(SB),(L,N);I	G,L,G;D	G,G;v(H)(G),G;u$4,K,$28,L;n$126,L,L;I	G<<1,L,G;I	G,N,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;aa:C	·_consts+304(SB),G;I	K<<1,G,K;D	K,K;v(H)(K),K;n$31,K,K;P$9,K;AJ	EQ,K;ab:P$0,K;C$3,K;C$2,G;AB	NE,K,G,K;ac:
A	l1+12(FP),G
I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn36094(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a2
A	H,l0+8(FP)
O	K,a0;C$8,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;T	F,a1
A	l0+8(FP),H
C	F,K
C	m+0(FP),F
a0:A	K,68a;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),K;A	68a,J;D	J,G;A	F,(K)(G);I$4,J,J;D	J,J
A	l0+8(FP),G
A	G,(K)(J)
R(Q)
a1:
C	m+0(FP),F
C F,8a;M ·gcasmFwdFn36077(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a3;C	32(H),H;D	F,F;C$2,K;A	K,(H)(F)
R(Q)
a2:C F,8a;M ·gcasmFwdFn36077(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;T	K,a4;a3:
R(Q)
a4:C	32(H),H;D	F,F;C$1,K;A	K,(H)(F)
R(Q)

TEXT ·Fn36097(SB),$64-12
E
C m+0(FP),F
q(F),AI;C$24,H;C F,8a;A H,16a;M ·gcasmFwdFn36088(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;T	F,a0;C	32(K),H;D	F,K;C$3,J;A	J,(H)(K);I$8,F,K;D	K,K;C$-4294967296,J;C	J,(H)(K);C	·_consts+2440(SB),K;A(H)(K),K;I$4,F,J;D	J,J;A	K,(H)(J);I$20,F,K;D	K,K;c(H)(K),J;n$252,J,J;q	J,(H)(K);a0:
A F,r0+8(FP)
R(Q)
a1:C	g,F
A F,r0+8(FP)
R(Q)

TEXT ·Fn3610(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F;C$1,K;S	ab;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;P$159,K;AU	a3;P$9,K;AJ	EQ,G;P$32,K;AJ	EQ,K;AG	K,G,K;S	aa;a3:C$55295,G;P	G,K;AU	a4;u$4,K,$28,G;n$268435454,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,K;I	G<<2,K,K;S	a9;a4:C$65535,G;P	G,K;AU	a7;C$56320,G;P	G,K;AH	a5;C$640,G;S	a6;a5:C	g,G;a6:u$4,K,$28,L;n$268435454,L,L;I	L,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;S	a9;a7:C$1114111,G;P	G,K;Ag	a8;C$4756,K;S	a9;a8:u$10,K,$22,G;n$4194302,G,G;w	·_consts+296(SB),(L,N);I	G,L,G;D	G,G;v(H)(G),G;u$4,K,$28,L;n$126,L,L;I	G<<1,L,G;I	G,N,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;a9:C	·_consts+304(SB),G;I	K<<1,G,G;D	G,G;v(H)(G),G;n$31,G,G;P$12,G;AJ	EQ,K;aa:P$0,K;C$3,K;C$2,G;AB	NE,K,G,K;ab:
A	l1+12(FP),G
I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn36116(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),G;A	96(F),L;W	L,G,L;P$65536,L;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),L;W$32,G,G;A	G,80(F);I$16,H,G;D	G,G;A(L)(G),H;O	H,a1;C	g,H;S	a2;a1:I$8,H,G;D	G,G;A(L)(G),G;I$8,G,G;D	G,G;A(L)(G),G;w	56(F),(L,N);AC	N,G;AH	a5;I	G<<4,L,G;w(G),(G,t);C	Ty2(SB),L;AC	L,G;r	a4
C	F,m+0(FP)
C(t),G;M(G)
C	m+0(FP),G
A	40(G),L;O	L,a3;C	F,H;C	G,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+24(FP)
R(Q)
a3:C	g,F
A F,r0+24(FP)
R(Q)
a4:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn3612(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F;C$1,K;S	ac;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;C$55295,G;P	G,K;AU	a3;u$4,K,$28,G;n$268435454,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,G;S	a8;a3:C$65535,G;P	G,K;AU	a6;C$56320,G;P	G,K;AH	a4;C$640,G;S	a5;a4:C	g,G;a5:u$4,K,$28,L;n$268435454,L,L;I	L,G,L;C	·_consts+304(SB),N;I	N,L,L;D	L,L;v(H)(L),L;n$31,K,N;I	L<<2,N,G;S	a8;a6:C$1114111,G;P	G,K;Ag	a7;C$4756,G;S	a8;a7:u$10,K,$22,L;n$4194302,L,L;w	·_consts+296(SB),(N,X);I	L,N,L;D	L,L;v(H)(L),L;u$4,K,$28,N;n$126,N,N;I	L<<1,N,L;I	L,X,L;D	L,L;v(H)(L),L;n$31,K,N;I	L<<2,N,G;a8:C	·_consts+304(SB),L;I	G<<1,L,G;D	G,G;v(H)(G),G;A	G,G;n$31,G,G;C$1,L;AY	G,L,G;Ad$28672,G;AE	a9;C$1,K;S	ab;a9:P$159,K;Ak	aa;C	g,K;S	ab;aa:n$-4,K,G;W$9,K,L;P$28,G;AJ	EQ,G;P$133,K;AJ	EQ,K;AG	G,K,K;P$5,L;AJ	LO,G;AG	K,G,K;ab:P$0,K;C$3,K;C$2,G;AB	NE,K,G,K;ac:
A	l1+12(FP),G
I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn3613(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F;C$1,K;S	a9;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;C$55295,G;P	G,K;AU	a3;u$4,K,$28,G;n$268435454,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,K;I	G<<2,K,K;S	a8;a3:C$65535,G;P	G,K;AU	a6;C$56320,G;P	G,K;AH	a4;C$640,G;S	a5;a4:C	g,G;a5:u$4,K,$28,L;n$268435454,L,L;I	L,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;S	a8;a6:C$1114111,G;P	G,K;Ag	a7;C$4756,K;S	a8;a7:u$10,K,$22,G;n$4194302,G,G;w	·_consts+296(SB),(L,N);I	G,L,G;D	G,G;v(H)(G),G;u$4,K,$28,L;n$126,L,L;I	G<<1,L,G;I	G,N,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;a8:C	·_consts+304(SB),G;I	K<<1,G,K;D	K,K;v(H)(K),K;A	K,K;n$31,K,K;C$28672,G;An	K,G,K;n$1,K,K;P$0,K;C$3,K;C$2,G;AB	NE,K,G,K;a9:
A	l1+12(FP),G
I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn3614(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F;C$1,K;S	ad;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;C$55295,G;P	G,K;AU	a3;u$4,K,$28,G;n$268435454,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,G;S	a8;a3:C$65535,G;P	G,K;AU	a6;C$56320,G;P	G,K;AH	a4;C$640,G;S	a5;a4:C	g,G;a5:u$4,K,$28,L;n$268435454,L,L;I	L,G,L;C	·_consts+304(SB),N;I	N,L,L;D	L,L;v(H)(L),L;n$31,K,N;I	L<<2,N,G;S	a8;a6:C$1114111,G;P	G,K;Ag	a7;C$4756,G;S	a8;a7:u$10,K,$22,L;n$4194302,L,L;w	·_consts+296(SB),(N,X);I	L,N,L;D	L,L;v(H)(L),L;u$4,K,$28,N;n$126,N,N;I	L<<1,N,L;I	L,X,L;D	L,L;v(H)(L),L;n$31,K,N;I	L<<2,N,G;a8:C	·_consts+304(SB),L;I	G<<1,L,G;D	G,G;v(H)(G),G;A	G,G;n$31,G,G;C$1,L;AY	G,L,G;Ad$28672,G;AE	aa;P$160,K;AE	a9;C$8239,G;P	G,K;AE	a9;C$8199,G;P	G,K;AE	a9;C$1,K;S	ac;a9:C	g,K;S	ac;aa:W$9,K,G;P$22,G;Ag	ab;C	g,K;S	ac;ab:W$28,K,K;AR$14,K;AJ	LO,K;ac:P$0,K;C$3,K;C$2,G;AB	NE,K,G,K;ad:
A	l1+12(FP),G
I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn36180(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$388,H,J;D	J,J;A(K)(J),K;O	K,a0
C	F,m+0(FP)
C	J,64a;C$24,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;T	F,a1
C	m+0(FP),H
C	32(H),H;I$16,F,J;D	J,J;C	g,(H)(J);I$8,F,J;D	J,J;C	g,(H)(J);D	F,J;C	g,(H)(J);C	64a,J;A	F,(H)(J);C	F,K;a0:C	K,F
A F,r0+16(FP)
R(Q)
a1:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn3619(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F;C$1,K;S	a9;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;C$55295,G;P	G,K;AU	a3;u$4,K,$28,G;n$268435454,G,G;C	·_consts+352(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,K;I	G<<2,K,K;S	a8;a3:C$65535,G;P	G,K;AU	a6;C$56320,G;P	G,K;AH	a4;C$640,G;S	a5;a4:C	g,G;a5:u$4,K,$28,L;n$268435454,L,L;I	L,G,G;C	·_consts+352(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;S	a8;a6:C$1114111,G;P	G,K;Ag	a7;C$3796,K;S	a8;a7:u$10,K,$22,G;n$4194302,G,G;w	·_consts+344(SB),(L,N);I	G,L,G;D	G,G;v(H)(G),G;u$4,K,$28,L;n$126,L,L;I	G<<1,L,G;I	G,N,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;a8:C	·_consts+352(SB),G;I	K<<1,G,K;D	K,K;v(H)(K),K;u$12,K,$1,K;P$0,K;C$3,K;C$2,G;AB	NE,K,G,K;a9:
A	l1+12(FP),G
I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn3620(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),G;AR$1,F;r	a2;C$1,F;S	a3;a2:A	68a,L;W$4,L,L;D	L,L;A(G)(L),H;C	J,F;C$1,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn34921(SB);A 24a,F;u$24,F,$1,J
C	m+0(FP),G
C	32(G),L;P$0,J;C$3,J;C$2,N;AB	NE,J,N,J;C	J,F;C	G,J;C	L,G;a3:
A	l1+12(FP),H
I$8,H,H;D	H,H;A	F,(G)(H);A	68a,F;A	F,80(J)
R(Q)

TEXT ·Fn3621(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),G;AR$1,F;r	a2;C$1,F;S	a3;a2:A	68a,L;W$4,L,L;D	L,L;A(G)(L),H;C	J,F;C$1,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn34921(SB);A 24a,F;u$25,F,$1,J
C	m+0(FP),G
C	32(G),L;P$0,J;C$3,J;C$2,N;AB	NE,J,N,J;C	J,F;C	G,J;C	L,G;a3:
A	l1+12(FP),H
I$8,H,H;D	H,H;A	F,(G)(H);A	68a,F;A	F,80(J)
R(Q)

TEXT ·Fn3625(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F
A	l1+12(FP),G
C$1,K;S	a9;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;C$55295,G;P	G,K;AU	a3;u$4,K,$28,G;n$268435454,G,G;C	·_consts+352(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,K;I	G<<2,K,K;S	a8;a3:C$65535,G;P	G,K;AU	a6;C$56320,G;P	G,K;AH	a4;C$640,G;S	a5;a4:C	g,G;a5:u$4,K,$28,L;n$268435454,L,L;I	L,G,G;C	·_consts+352(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;S	a8;a6:C$1114111,G;P	G,K;Ag	a7;C$3796,K;S	a8;a7:u$10,K,$22,G;n$4194302,G,G;w	·_consts+344(SB),(L,N);I	G,L,G;D	G,G;v(H)(G),G;u$4,K,$28,L;n$126,L,L;I	G<<1,L,G;I	G,N,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;a8:C	·_consts+352(SB),G;I	K<<1,G,K;D	K,K;v(H)(K),K
A	l1+12(FP),G
D	G,L;n$31,K,K;C	K,(H)(L);C$4,K;a9:I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn36258(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;Ad$65280,K;AE	a0;u$8,K,$24,L;D	J,N;q	L,(G)(N);I$1,J,L;S	a1;a0:C	J,L;a1:D	L,N;q	K,(G)(N);D	H,N;A(G)(N),G;w	56(F),(N,X);W	J,L,L;AC	X,G;AH	a4;I	G<<4,N,G;w(G),(G,t);C	Ty5(SB),H;AC	H,G;r	a3
C	F,m+0(FP)
A	L,36a;C(t),K;C	J,H;M(K)
C	m+0(FP),K
A	40(K),K;T	K,a2;C	g,F
A F,r0+24(FP)
R(Q)
a2:A	36a,H;I$1,H,K;P	K,F;C$-400,K;CSINC	NE,K,H,F
A F,r0+24(FP)
R(Q)
a3:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AK$0

TEXT ·Fn3626(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F
A	l1+12(FP),G
C$1,K;S	a9;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;C$55295,G;P	G,K;AU	a3;u$4,K,$28,G;n$268435454,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,K;I	G<<2,K,K;S	a8;a3:C$65535,G;P	G,K;AU	a6;C$56320,G;P	G,K;AH	a4;C$640,G;S	a5;a4:C	g,G;a5:u$4,K,$28,L;n$268435454,L,L;I	L,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;S	a8;a6:C$1114111,G;P	G,K;Ag	a7;C$4756,K;S	a8;a7:u$10,K,$22,G;n$4194302,G,G;w	·_consts+296(SB),(L,N);I	G,L,G;D	G,G;v(H)(G),G;u$4,K,$28,L;n$126,L,L;I	G<<1,L,G;I	G,N,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;a8:C	·_consts+304(SB),G;I	K<<1,G,K;D	K,K;v(H)(K),K
A	l1+12(FP),G
D	G,L;n$31,K,K;C	K,(H)(L);C$4,K;a9:I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn36263(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;P$0,J;Ak	a0;C	32(F),G;S	a3;a0:C	g,F;a1:
A F,r0+24(FP)
R(Q)
a2:W$1,J,J;I$4,H,H;I$4,K,K;a3:D	H,L;A(G)(L),L;D	K,N;A(G)(N),N;P	L,N;r	a4;P$1,J;r	a2;C	g,F;S	a1;a4:C$-1,F;S	a1

TEXT ·Fn3627(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;C	32(J),K;AR$1,F;r	a0;C$1,F;C	K,H;C	J,K
A	l1+12(FP),J
S	a3;a0:A	68a,G;W$4,G,G;D	G,G;A(K)(G),H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn34501(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:
R(Q)
a2:C	32(K),H
A	l1+12(FP),J
D	J,G;D	F,F;C	F,(H)(G);C$4,F;a3:I$8,J,J;D	J,J;A	F,(H)(J);A	68a,F;A	F,80(K)
R(Q)

TEXT ·Fn3628(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;A	68a,J;W$4,J,K
A	l0+8(FP),H
C F,8a;V(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:
R(Q)
a1:C	32(J),H;AR$1,F;r	a2;A	68a,F
A	l1+12(FP),G
C$1,K;S	ab;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;C$55295,G;P	G,K;AU	a3;u$4,K,$28,G;n$268435454,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,K;I	G<<2,K,K;S	a8;a3:C$65535,G;P	G,K;AU	a6;C$56320,G;P	G,K;AH	a4;C$640,G;S	a5;a4:C	g,G;a5:u$4,K,$28,L;n$268435454,L,L;I	L,G,G;C	·_consts+304(SB),L;I	L,G,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;S	a8;a6:C$1114111,G;P	G,K;Ag	a7;C$4756,K;S	a8;a7:u$10,K,$22,G;n$4194302,G,G;w	·_consts+296(SB),(L,N);I	G,L,G;D	G,G;v(H)(G),G;u$4,K,$28,L;n$126,L,L;I	G<<1,L,G;I	G,N,G;D	G,G;v(H)(G),G;n$31,K,L;I	G<<2,L,K;a8:C	·_consts+304(SB),G;I	K<<1,G,K;D	K,K;v(H)(K),K;P$704,K;AW	a9;C$-1,K;S	aa;a9:u$6,K,$26,K;W$1,K,K;aa:
A	l1+12(FP),G
D	G,L;A	K,K;C	K,(H)(L);C$4,K;ab:I$8,G,G;D	G,G;A	K,(H)(G);A	F,80(J)
R(Q)

TEXT ·Fn36291(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),N;D	K,X;A(N)(X),f;D	f,f;q(N)(f),f;AZ$31,f,a1
C	F,m+0(FP)
C	G,L;C	J,G;C	K,J;C	H,K;C$27952760,H;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn36274(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;T	N,a0;C	g,F
A F,r0+24(FP)
R(Q)
a0:
A F,r0+24(FP)
R(Q)
a1:C	·_consts+2448(SB),H;I	H,f,H;D	H,H;c(N)(H),H;D	G,K;q	H,(N)(K);A(N)(X),H;I$1,H,H;A	H,(N)(X);C$1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn36367(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),J;D	K,K;A(J)(K),L;D	L,L;c(J)(L),L;AZ$0,H,a0;q	L,H;Ac$31,H,a1;a0:C	·_consts+2456(SB),N;I	N,L,L;D	L,L;c(J)(L),H;a1:D	G,G;q	H,(J)(G);A(J)(K),H;I$1,H,H;A	H,(J)(K);C$1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn36372(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),J;D	K,K;A(J)(K),L;D	L,L;c(J)(L),L;AZ$0,H,a0;q	L,H;Ac$31,H,a1;a0:C	·_consts+2464(SB),N;I	N,L,L;D	L,L;c(J)(L),H;a1:D	G,G;q	H,(J)(G);A(J)(K),H;I$1,H,H;A	H,(J)(K);C$1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn36413(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C$65535,K;P	K,H;Ag	a0;C$-400,F;S	a4;a0:P$256,H;AW	a2;u$8,H,$24,H;W$161,H,H;P$94,H;AW	a1;C$-400,F;S	a4;a1:C$2,F
A F,r0+16(FP)
R(Q)
a2:W$255,H,H;AR$94,H;AW	a3;C$-400,F;S	a4;a3:C$1,F;a4:
A F,r0+16(FP)
R(Q)

TEXT ·Fn36427(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),J;D	K,K;A(J)(K),L;D	L,L;c(J)(L),L;AZ$0,H,a0;q	L,H;Ac$31,H,a1;a0:C	·_consts+2472(SB),N;I	N,L,L;D	L,L;c(J)(L),H;a1:D	G,G;q	H,(J)(G);A(J)(K),H;I$1,H,H;A	H,(J)(K);C$1,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn36451(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;O	H,a1;O	K,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:D	K,H;C$38,K;A	K,(J)(H);C	g,F
A F,r0+16(FP)
R(Q)
a1:T	K,a2;D	K,K;A	g,(J)(K);a2:I$544,H,H;D	H,H;A(J)(H),H;O	H,a3;C	g,F
A F,r0+16(FP)
R(Q)
a3:I$8,H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn36464(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),N;W$16,N,X;C	32(F),f;A	X,80(F);O	K,a0;C	g,H;S	a1;a0:
C	F,m+0(FP)
A	N,76a;W$4,N,X;D	X,X;C	X,80a;C$26,k;A	k,(f)(X);W$4,N,N;C	J,G;C	K,L;C	g,K;C	N,J;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn36457(SB)
C	m+0(FP),N
A	40(N),X;O	X,a2;C	32(N),H;C	80a,K;A(H)(K),H;C	N,F;A	76a,N;a1:A	N,80(F);C	H,F
A F,r0+24(FP)
R(Q)
a2:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn36483(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,H,G;D	G,G;A(J)(G),G;I$4,K,L;D	L,L;A(J)(L),L;P	G,L;r	a1;D	H,H;A(J)(H),H;D	K,K;A(J)(K),K;P	H,K;r	a0;C	g,H;S	a2;a0:C$1,H;C$-1,K;AB	LO,H,K,F
A F,r0+16(FP)
R(Q)
a1:C$1,H;C$-1,K;AB	LO,H,K,H;a2:C	H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn36522(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;I$4,H,K;D	K,K;C	K,72a;C$96,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;C	72a,G;A	F,(J)(G);O	F,a0;C	·_consts+1176(SB),F;C$48,H;A	H,(J)(F)
A	l0+8(FP),F
A	F,(J)
R(Q)
a0:A	F,68a;C	J,80a;I$4,F,H;C	K,F;C	g,K;C$92,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	68a,G;D	G,G
A	l0+8(FP),L
C	80a,N;A	L,(N)(G)
R(Q)

TEXT ·Fn36684(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;T	H,a6
C	F,m+0(FP)
C	32(F),X;I$320,H,f;D	f,f;A(X)(f),f;O	f,a4;AR$884,H;AE	a3;I$884,H,f;D	f,f;A(X)(f),k;C$26626304,U;P	U,k;AE	a0;I$888,H,f;D	f,f;A	g,(X)(f);D	k,f;q	g,(X)(f);S	a3;a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
A	J,l2+16(FP)
A	G,l3+20(FP)
C	f,96a;C$256,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;C	96a,G;A	F,(J)(G);O	F,a1;C$26626304,X;A	X,(J)(G);C	g,F;S	a2;a1:D	F,X;q	g,(J)(X);C$256,F;a2:
A	l0+8(FP),H
I$888,H,f;D	f,f;A	g,(J)(f);I$892,H,f;D	f,f;A	F,(J)(f);C	K,F
A	l1+12(FP),K
A	l3+20(FP),G
C	J,X
A	l2+16(FP),J
a3:I$896,H,f;D	f,f;A	g,(X)(f);a4:I$748,H,f;D	f,f;c(X)(f),L;I$628,H,f;D	f,f;A(X)(f),X;C$89999,f;P	f,X;AJ	GT,N;C F,8a;V(H,K),16a;V(J,G),24a;V(L,N),32a;M ·gcasmFwdFn36685(SB);A 40a,F
C	m+0(FP),X
A	40(X),X;T	X,a5;C	g,F
A F,r0+24(FP)
R(Q)
a5:
A F,r0+24(FP)
R(Q)
a6:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn36697(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$804,K,G;D	G,G;A(J)(G),L;I$808,K,N;D	N,N;A(J)(N),N;P	L,N;Ak	a0;I$1,L,N;A	N,(J)(G);I$792,K,K;D	K,K;A(J)(K),K;I	L,K,K;D	K,K;c(J)(K),K;D	H,H;q	K,(J)(H);C	g,F;S	a1;a0:C$-1,F;a1:
A F,r0+16(FP)
R(Q)

TEXT ·Fn36698(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$828,K,G;D	G,G;A(J)(G),L;I$1,L,L;I$816,K,N;D	N,N;A(J)(N),X;P	L,X;AH	a0;C	X,f;S	a4;a0:C	g,F;a1:T	F,a2;C$-1,F;S	a3;a2:I$812,K,K;D	K,K;A(J)(K),K;A(J)(G),L;I	L,K,K;D	K,K;q	H,(J)(K);A(J)(G),H;I$1,H,H;A	H,(J)(G);C	g,F;a3:
A F,r0+16(FP)
R(Q)
a4:I	X,X,X;P$0,X;Ak	a5;P	L,X;AW	a4;a5:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	G,96a;C	N,88a;P	L,X;AW	a8;P$0,X;Ak	a8;A	L,76a;A	X,72a;I$812,K,G;D	G,G;C	G,80a;A(J)(G),H;C	X,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn38025(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;O	F,a6;C	88a,L;A(G)(L),X;C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
A	76a,L;C	88a,N;C	G,J;C	X,f;C	96a,G;S	a8;a6:C	88a,L;A	72a,N;A	N,(G)(L);C	80a,L;A	F,(G)(L)
A	l0+8(FP),H
A	l1+12(FP),K
C	G,J;C	g,F;C	96a,G;S	a1;a7:C	X,f;a8:I$8192,f,X;P$0,X;Ak	a9;P	L,X;AW	a7;a9:P	L,X;AW	aa;P$0,X;Ak	aa;A	X,68a;I$812,K,G;D	G,G;C	G,80a;A(J)(G),H;C	X,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn38025(SB);A 24a,F;O	F,ab
C	m+0(FP),F
A	l1+12(FP),K
aa:I$884,K,H;C$9742989,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn36746(SB)
C	m+0(FP),J
C	32(J),J
A	l0+8(FP),H
A	l1+12(FP),K
C	96a,G;C$-1,F;S	a1;ab:
C	m+0(FP),L
C	32(L),J;C	88a,L;A	68a,N;A	N,(J)(L);C	80a,L;A	F,(J)(L)
A	l0+8(FP),H
A	l1+12(FP),K
C	96a,G;C	g,F;S	a1

TEXT ·Fn36747(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;T	H,a3;I$8,H,L;D	L,L;A(G)(L),N;T	N,a2
C	F,m+0(FP)
A	K,l1+12(FP)
C	L,88a;I$4,H,X;D	X,X;C	X,80a;A(G)(X),f;l$2147483647,f,k;P	k,J;AH	a0;I	J,f,f;I$1,f,f;P	f,N;AW	a9;C$1,L;S	a4;a0:D	H,N;A(G)(N),f;C$26626304,k;P	k,f;AE	a1;C	N,72a;C	f,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
C	88a,L;C	72a,N;C	80a,X;a1:A	g,(G)(X);C$26626304,X;A	X,(G)(N);S	a7;a2:C	g,L;S	a4;a3:C	g,L;a4:T	L,a6;T	J,a5;C	G,96a;D	H,L;A(G)(L),L;I$4,H,N;D	N,N;A(G)(N),G;I	G,L,H;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l0+8(FP),H
A	l2+16(FP),J
C	96a,G;a5:I$4,H,F;D	F,F;A(G)(F),K;I	J,K,K;A	K,(G)(F);D	H,F;A(G)(F),F;I	F,K,F;D	F,F;q	g,(G)(F);a6:
R(Q)
a7:C	g,N;C	g,X;a8:A	N,(G)(L);C	X,L;S	a4;a9:I	N,N,N;P	f,N;AW	a9;D	H,J;C	J,72a;A(G)(J),H;C$2147483647,J;P	J,N;C$2147483647,J;AB	HS,J,N,K;A	K,68a;C F,8a;V(H,K),16a;M ·gcasmFwdFn38025(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;T	F,aa;C	72a,f;A	F,(G)(f);C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
C	88a,L;A	68a,N;C$1,X;S	a8;aa:C	72a,L;A(G)(L),H;C$26626304,N;P	N,H;AE	ab;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G;C	F,J;C	72a,L;ab:C	80a,N;A	g,(G)(N);C$26626304,N;A	N,(G)(L);C	J,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
C	88a,L;S	a7

TEXT ·Fn36755(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$40,H,L;D	L,L;A(G)(L),H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn36731(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;C	32(G),H
A	l0+8(FP),K
I$28,K,K;D	K,K;A(H)(K),J;n$-16,J,J;A	J,(H)(K);AZ$31,F,a0;C	·_consts+1176(SB),G;A(H)(G),G;P$27,G;AJ	NE,L;P$6,G;AJ	NE,G;Ad	G,L;r	a0;C$10,G;AG	G,J,J;A	J,(H)(K);a0:
A F,r0+24(FP)
R(Q)
a1:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn36777(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;P$3,H;r	a0;O	K,a5;S	a1;a0:O	K,a3;a1:
R(Q)
a2:
C	m+0(FP),G
C	32(G),J;C	G,F;A	52a,K;a3:A	K,44a;I$28,K,G;D	G,G;I$24,K,K;D	K,K;A(J)(K),H;A(J)(G),K;A	K,52a;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	44a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);A	52a,F;O	F,a2;S	a1;a4:
C	m+0(FP),G
C	32(G),J;C	G,F;A	52a,K;a5:A	K,48a;I$28,K,G;D	G,G;I$20,K,K;D	K,K;A(J)(K),H;A(J)(G),K;A	K,52a;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	48a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);A	52a,F;O	F,a4;S	a1

TEXT ·Fn36830(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,H;c(K)(H),H;C	H,K;I$95,K,K;n$255,K,K;P$63,K;AW	a1;q	H,K;AZ$31,K,a0;C$2,F
A F,r0+16(FP)
R(Q)
a0:n$255,H,H;P$127,H;C$-1,K;C$1,J;AB	EQ,K,J,J;P$32,H;AB	LO,K,J,K;P$0,H;AB	NE,K,g,F
A F,r0+16(FP)
R(Q)
a1:C$1,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn36845(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$16,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,76a
C	m+0(FP),K
C	32(K),J;T	F,a0;W$4,F,G;D	G,G;c(J)(G),G;Ad$3,G;AE	a0;C	J,80a;C	F,H;C$16,J;C	K,F;C	g,K;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F
C	m+0(FP),K
C	80a,J;a0:T	F,a3;D	F,H
A	l0+8(FP),G
A	G,(J)(H);C	K,F;C F,8a;M ·gcasmFwdFn17914(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;T	K,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	32(H),G;A	76a,L;I$12,L,N;D	N,N;A	F,(G)(N);O	F,a4;C	H,F;C	L,H;C	g,K;C$16,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB)
C	m+0(FP),F
A	76a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	L,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn36850(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a1;C	32(F),K;I$8,H,J;D	J,J;A(K)(J),J;O	J,a0;I$4,H,H;D	H,H;A(K)(H),H;P$1,H;C$8795351,K;C$8546690,G;AB	EQ,K,G,K;P$2,H;C$8911985,H;AB	EQ,H,K,J;a0:C	J,F
A F,r0+16(FP)
R(Q)
a1:C$8402340,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn36851(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$16,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,76a
C	m+0(FP),K
C	32(K),J;T	F,a0;W$4,F,G;D	G,G;c(J)(G),G;Ad$3,G;AE	a0;C	J,80a;C	F,H;C$16,J;C	K,F;C	g,K;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,F
C	m+0(FP),K
C	80a,J;a0:T	F,a3;I$4,F,H;D	H,H
A	l0+8(FP),G
A	G,(J)(H);C	K,F;C F,8a;M ·gcasmFwdFn17914(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C F,8a;M ·gcasmFwdFn18693(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;T	K,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	32(H),G;A	76a,L;D	L,N;A	F,(G)(N);O	F,a4;C	H,F;C	L,H;C	g,K;C$16,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB)
C	m+0(FP),F
A	76a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	L,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn36856(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;T	H,a1;C	32(F),K;I$12,H,J;D	J,J;A(K)(J),J;O	J,a0;I$8,H,H;D	H,H;A(K)(H),H;P$1,H;C$8795351,K;C$8546690,G;AB	EQ,K,G,K;P$2,H;C$8911985,H;AB	EQ,H,K,J;a0:C	J,F
A F,r0+16(FP)
R(Q)
a1:C$8402340,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn36888(SB),$128-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),L;A	L,100a;W$768,L,N;A	N,92a;A	N,80(F);I$72,H,X;D	X,X;C	X,104a;A(G)(X),f;u$3,f,$7,f;I	H,f,k;I$80,H,U;A	U,76a;I$80,k,k;P$112,f;AW	a0;C$128,G;W	f,G,J;C	k,H;C$26718608,K;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);A	100a,G;W$128,G,G
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;A	92a,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn36910(SB)
C	m+0(FP),F
C	32(F),G;C	G,112a;A	76a,H;C	g,K;C$112,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);C	112a,F;S	a1;a0:C	G,112a;C$112,G;W	f,G,J;C	k,H;C$26718608,K;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);C	112a,F;a1:
A	l0+8(FP),H
I$64,H,L;D	L,L;C(F)(L),L;I$192,H,N;D	N,N;AY$56,L,X;n$65280,L,f;AG	f<<40,X,X;n$16711680,L,f;n$4278190080,L,k;AY$8,k,k;AG	f<<24,k,f;AG	f,X,X;An$8,L,f;n$4278190080,f,f;An$24,L,k;n$16711680,k,k;AG	k,f,f;An$40,L,k;n$65280,k,k;AG	L>>56,k,L;AG	f,L,L;AG	X,L,L;C	L,(F)(N);C	104a,L;C(F)(L),L;I$200,H,N;D	N,N;AY$56,L,X;n$65280,L,f;AG	f<<40,X,X;n$16711680,L,f;n$4278190080,L,k;AY$8,k,k;AG	f<<24,k,f;AG	f,X,X;An$8,L,f;n$4278190080,f,f;An$24,L,k;n$16711680,k,k;AG	k,f,f;An$40,L,k;n$65280,k,k;AG	L>>56,k,L;AG	f,L,L;AG	X,L,L;C	L,(F)(N);A	100a,L;W$128,L,G
C	m+0(FP),F
A	76a,K;A	92a,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn36910(SB)
C	m+0(FP),F
C	32(F),L
A	l0+8(FP),H
A	100a,N;C	g,K;S	a3;a2:I$8,K,K;a3:I	H,K,J;D	J,J;C(L)(J),J;I	N,K,G;W$64,G,G;D	G,G;AY$56,J,X;n$65280,J,f;AG	f<<40,X,X;n$16711680,J,f;n$4278190080,J,k;AY$8,k,k;AG	f<<24,k,f;AG	f,X,X;An$8,J,f;n$4278190080,f,f;An$24,J,k;n$16711680,k,k;AG	k,f,f;An$40,J,k;n$65280,k,k;AG	J>>56,k,J;AG	f,J,J;AG	X,J,J;C	J,(L)(G);P$56,K;r	a2;A	92a,H;C$704,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37037(SB)
C	m+0(FP),F
A	l0+8(FP),H
C$208,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37037(SB);A	100a,J;W$64,J,K;A	K,80a
C	m+0(FP),F
A	K,80(F)
A	l0+8(FP),J
I$208,J,H;A	H,84a;C$64,J;C F,8a;V(H,K),16a;C J,24a;M ·gcasmFwdFn36909(SB)
C	m+0(FP),F
C	32(F),J;A	80(F),G;A	G,96a;W$704,G,L;A	L,88a;A	L,80(F)
A	l0+8(FP),N
I$280,N,X;D	X,X;C	X,104a;A(J)(X),f;u$3,f,$7,f;I	N,f,k;I$288,N,U;A	U,72a;I$288,k,H;P$112,f;AW	a4;C$128,G;W	f,G,J;C$26718608,K;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);A	96a,G;W$64,G,G
C	m+0(FP),F
A	84a,H;A	72a,K;A	88a,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn36910(SB)
C	m+0(FP),F
C	32(F),G;C	G,112a;A	72a,H;C	g,K;C$112,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);C	112a,F;S	a5;a4:C	J,112a;C$112,G;W	f,G,J;C$26718608,K;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);C	112a,F;a5:
A	l0+8(FP),L
I$272,L,N;D	N,N;C(F)(N),N;I$400,L,X;D	X,X;AY$56,N,f;n$65280,N,k;AG	k<<40,f,f;n$16711680,N,k;n$4278190080,N,U;AY$8,U,U;AG	k<<24,U,k;AG	k,f,f;An$8,N,k;n$4278190080,k,k;An$24,N,U;n$16711680,U,U;AG	U,k,k;An$40,N,U;n$65280,U,U;AG	N>>56,U,N;AG	k,N,N;AG	f,N,N;C	N,(F)(X);C	104a,N;C(F)(N),N;I$408,L,L;D	L,L;AY$56,N,X;n$65280,N,f;AG	f<<40,X,X;n$16711680,N,f;n$4278190080,N,k;AY$8,k,k;AG	f<<24,k,f;AG	f,X,X;An$8,N,f;n$4278190080,f,f;An$24,N,k;n$16711680,k,k;AG	k,f,f;An$40,N,k;n$65280,k,k;AG	N>>56,k,N;AG	f,N,N;AG	X,N,N;C	N,(F)(L);A	96a,L;W$64,L,G
C	m+0(FP),F
A	84a,H;A	72a,K;A	88a,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn36910(SB)
C	m+0(FP),F
C	32(F),L
A	l0+8(FP),N
A	l1+12(FP),X
C	g,H;S	a7;a6:I$8,H,H;a7:I	N,H,J;I$208,J,J;D	J,J;C(L)(J),J;I	X,H,G;D	G,G;AY$56,J,f;n$65280,J,k;AG	k<<40,f,f;n$16711680,J,k;n$4278190080,J,U;AY$8,U,U;AG	k<<24,U,k;AG	k,f,f;An$8,J,k;n$4278190080,k,k;An$24,J,U;n$16711680,U,U;AG	U,k,k;An$40,J,U;n$65280,U,U;AG	J>>56,U,J;AG	k,J,J;AG	f,J,J;C	J,(L)(G);P$56,H;r	a6;A	88a,H;C$704,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37037(SB)
C	m+0(FP),F
A	84a,H;C$208,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37037(SB)
C	m+0(FP),J
C	32(J),G;A	96a,L;A	L,80(J);W$4,L,L;D	L,L;A	80a,N;A	N,(G)(L);C	g,F;S	a9;a8:I$4,F,F;a9:A(G)(L),H;I	H,F,H;D	H,H;q	g,(G)(H);A(G)(L),H;I	H,F,H;I$1,H,H;D	H,H;q	g,(G)(H);A(G)(L),H;I	H,F,H;I$2,H,H;D	H,H;q	g,(G)(H);A(G)(L),H;I	H,F,H;I$3,H,H;D	H,H;q	g,(G)(H);P$60,F;r	a8;A	100a,F;A	F,80(J)
R(Q)

TEXT ·Fn36889(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),G;A	G,68a;W$32,G,H;A	H,64a;A	H,80(F);C	K,G;C	J,K;C	G,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn36996(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;O	F,a0;C	32(G),H;w	·_consts+2480(SB),(K,J);w	·_consts+2496(SB),(L,N);A	68a,X;W$4,X,f;D	f,f;W$8,X,k;D	k,k;W$12,X,U;D	U,U;W$16,X,Y;D	Y,Y;W$20,X,Z;D	Z,Z;W$24,X,d;D	d,d;W$28,X,j;D	j,j;A	64a,s;D	s,z;A(H)(K),K;A(H)(J),J;A(H)(L),L;A(H)(f),f;A(H)(k),k;A(H)(U),U;A(H)(Y),Y;A(H)(Z),Z;A(H)(d),d;A(H)(j),j;A(H)(N),N;A(H)(z),z;C$857760878,F;C$2036477234,y;C$1797285236,AP;C$1634760805,AL;C$22,AM;S	a4;a0:C$-1,F;S	a2;a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:A	68a,H;A	H,80(G)
A F,r0+24(FP)
R(Q)
a3:C	k,F;C	y,AL;C	AN,k;C	f,y;C	t,f;a4:I	U,AL,AQ;I	Y,AP,AN;I	y,N,Aa;I	F,z,AD;W$2,AM,AM;AO$25,AQ,AQ;l	AQ,Z,Z;I	Z,AL,AQ;AO$23,AQ,AQ;l	AQ,J,J;I	Z,J,AQ;AO$19,AQ,AQ;l	AQ,U,U;I	J,U,AQ;AO$25,AN,AN;l	AN,d,d;I	d,AP,AN;AO$23,AN,AN;l	AN,L,L;I	d,L,AN;AO$19,AN,AN;l	AN,Y,Y;I	L,Y,AN;AO$14,AN,AN;l	AN,AP,AP;AO$25,Aa,AN;l	AN,f,f;I	f,AP,AN;I	f,y,Aa;AO$25,AN,AN;l	AN,U,U;I	U,AP,AN;AO$25,AD,AD;l	AD,K,K;I	K,F,AD;AO$23,AD,AD;l	AD,k,k;I	K,k,AD;AO$23,AN,AN;l	AN,k,AN;I	U,AN,t;AO$19,t,t;l	t,f,t;I	AN,t,Q;AO$14,Q,Q;l	Q,AP,AP;AO$23,Aa,Aa;l	Aa,j,j;I	f,j,f;AO$19,f,f;l	f,N,N;I	j,N,f;AO$14,f,f;l	f,y,f;I	K,f,y;AO$25,y,y;l	y,Y,Y;I	Y,f,y;AO$23,y,y;l	y,J,J;I	Y,J,y;AO$19,y,y;l	y,K,K;I	J,K,y;AO$14,y,y;l	y,f,f;AO$19,AD,y;l	y,z,z;I	k,z,k;AO$14,k,k;l	k,F,k;I	Z,k,y;AO$25,y,y;l	y,N,N;I	N,k,y;AO$23,y,y;l	y,L,L;I	N,L,y;AO$19,y,y;l	y,Z,Z;I	L,Z,y;AO$14,y,y;l	y,k,k;AO$14,AQ,y;l	y,AL,y;I	d,y,AL;AO$25,AL,AL;l	AL,z,z;I	z,y,AL;AO$23,AL,AL;l	AL,j,j;I	z,j,AL;AO$19,AL,AL;l	AL,d,d;I	j,d,AL;AO$14,AL,AL;l	AL,y,y;P$2,AM;AU	a3
A	l0+8(FP),U
D	U,Y;A	y,(H)(Y);I$28,U,Y;D	Y,Y;A	K,(H)(Y);I$24,U,K;D	K,K;A	J,(H)(K);I$20,U,K;D	K,K;A	L,(H)(K);I$16,U,K;D	K,K;A	N,(H)(K);I$12,U,K;D	K,K;A	AP,(H)(K);I$8,U,K;D	K,K;A	f,(H)(K);I$4,U,K;D	K,K;A	k,(H)(K);A	80(G),K;W$4,K,K;D	K,K;A	s,(H)(K);C	g,F;S	a6;a5:I$4,F,F;a6:A(H)(K),J;I	J,F,J;D	J,J;q	g,(H)(J);A(H)(K),J;I	J,F,J;I$1,J,J;D	J,J;q	g,(H)(J);A(H)(K),J;I	J,F,J;I$2,J,J;D	J,J;q	g,(H)(J);A(H)(K),J;I	J,F,J;I$3,J,J;D	J,J;q	g,(H)(J);P$28,F;r	a5;C	g,F;S	a2

TEXT ·Fn37006(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C l2+16(FP),J
A l3+24(FP),G
A l4+28(FP),L
A l5+32(FP),N
q(F),AI;I$63,J,X;C$4294967296,f;W	X>>6,f,X;D	L,f;AC	X,f;AU	a0;C$4294967296,X;AC	X,J;AW	a2;a0:
C	F,m+0(FP)
C F,8a;M ·Fn37036(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1;M Hp18(SB);S	a5;a1:
R(Q)
a2:C	32(F),X;C	·_consts+2512(SB),f;A(X)(f),X;w	56(F),(f,k);AC	k,X;AH	a4;I	X<<4,f,X;w(X),(X,t);C	Ty19(SB),f;AC	f,X;r	a3;C(t),X;M(X)
R(Q)
a3:C	X,F;C	f,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:S	a5

TEXT ·Fn37028(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
W$32,J,H;A	H,80(F);C F,8a;M ·gcasmFwdFn37027(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1
A	l1+12(FP),H
T	H,a2;C	32(F),J;C	·_consts+2520(SB),G;A(J)(G),G;I$16,G,G;D	G,G;A(J)(G),J;w	56(F),(G,L);AC	L,J;AH	a5;I	J<<4,G,J;w(J),(J,t);C	Ty8(SB),G;AC	G,J;r	a4;C(t),J;C	H,K
A	l0+8(FP),H
M(J)
C	m+0(FP),J
A	40(J),G;T	G,a3;a1:
R(Q)
a2:C	F,J;a3:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:S	a6

TEXT ·Fn37036(SB),$48-8
E
C m+0(FP),F
C	32(F),J;A	80(F),G;W$16,G,L;A	L,80(F);C	·_consts+2528(SB),N;A	g,(J)(N);C	·_consts+2528(SB),N;C$1,X;A	X,(J)(N);W$8,G,G;D	G,G;C	g,(J)(G);D	L,G;C	g,(J)(G);C	·_consts+2536(SB),G;A(J)(G),J;T	J,a0;w	56(F),(G,L);AC	L,J;AH	a3;I	J<<4,G,J;w(J),(J,t);C	Ty10(SB),H;AC	H,J;r	a2
C	F,m+0(FP)
C(t),H;M(H)
C	m+0(FP),H
A	40(H),H;T	H,a0
R(Q)
a0:M Hp18(SB);a1:AK$0;S	a1;a2:C	J,F;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);AK$0

TEXT ·Fn37050(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;I$32,H,K;D	K,K;C	g,(F)(K);C	·_consts+2544(SB),K;C(F)(K),K;D	H,J;C	K,(F)(J);C	·_consts+2552(SB),K;C(F)(K),K;I$8,H,J;D	J,J;C	K,(F)(J);C	·_consts+2560(SB),K;C(F)(K),K;I$16,H,J;D	J,J;C	K,(F)(J);C	·_consts+2568(SB),K;C(F)(K),K;I$24,H,H;D	H,H;C	K,(F)(H)
R(Q)

TEXT ·Fn371(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$1,H;C$224,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;A	F,76a;C	32(J),G;C	G,80a;C	F,H
A	l0+8(FP),K
C	J,F;C$224,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
A	l0+8(FP),G
I$60,G,L;D	L,L;C	80a,N;A(N)(L),H;T	H,a2
C	m+0(FP),F
C F,8a;A H,16a;M ·gcasmFwdFn11471(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(K),G;A	76a,H;I$60,H,K;D	K,K;A	F,(G)(K);C	G,N
A	l0+8(FP),G
a2:I$64,G,H;D	H,H;A(N)(H),H;T	H,a3;A	76a,F;I$64,F,K;D	K,K;A	H,(N)(K);S	a4;a3:A	76a,F;a4:
A F,r0+16(FP)
R(Q)

TEXT ·Fn37121(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;O	H,a0;C$-1,F;S	a3;a0:O	K,a1;C$-1,F;S	a3;a1:T	J,a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
S	a5;a2:C	g,F;a3:
A F,r0+24(FP)
R(Q)
a4:C	N,F
A	l0+8(FP),H
A	l1+12(FP),K
C	X,J;a5:A	J,100a;C	g,G;C	g,L;C	K,N;C	J,K;C	N,J;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn37122(SB);A 40a,F
C	m+0(FP),N
A	40(N),X;O	X,a7;P$1,F;AE	a6;C	32(N),X;A	100a,f;D	f,f;A(X)(f),X;O	X,a4;S	a2;a6:C$1,F;S	a3;a7:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn37165(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;T	H,a2;T	K,a2;T	J,a2
C	F,m+0(FP)
C	32(F),L;I$48,H,N;D	N,N;A(L)(N),L;O	L,a0
A	K,l1+12(FP)
A	J,l2+16(FP)
C	N,64a;C$10,H;C F,8a;A H,16a;M ·gcasmFwdFn15163(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),L;C	64a,N;A	F,(L)(N);T	F,a2
A	l1+12(FP),K
A	l2+16(FP),J
C	F,L
C	m+0(FP),F
a0:C	L,H;C	J,G;C$8772801,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn15173(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn37172(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;T	H,a0;C	32(F),J;I$88,H,H;D	H,H;A(J)(H),H;T	H,a0;O	K,a1;C$8497076,K;S	a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:I$4,H,G;D	G,G;A(J)(G),G;P	G,K;r	a2;C$1,F;S	a8;a2:O	K,a3;C	g,F;S	a8;a3:O	G,a4;C	g,F;S	a8;a4:C	K,F;S	a6;a5:I$1,K,K;I$1,G,G;a6:D	K,L;c(J)(L),L;D	G,N;c(J)(N),N;P	L,N;r	a7;O	L,a5;C	F,K;C$1,F;S	a8;a7:C	F,K;C	g,F;a8:O	F,a9;D	H,H;A(J)(H),H;O	H,a1;S	a0;a9:C$1,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn37284(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),G;A	96(F),L;W	L,G,L;C	32(F),N;P$65536,L;AT	a0;M Hp18(SB);S	a7;a0:W$32,G,G;A	G,80(F);T	J,a3
C	F,m+0(FP)
I$4,J,G;D	G,G;A(N)(G),H;T	H,a1
A	J,l2+16(FP)
C F,8a;A H,16a;M ·gcasmFwdFn16142(SB)
C	m+0(FP),F
A	40(F),K;O	K,a2;C	32(F),N
A	l2+16(FP),J
a1:C	·_consts+152(SB),G;A(N)(G),G;w	56(F),(L,N);AC	N,G;AH	a6;I	G<<4,L,G;w(G),(G,t);C	Ty3(SB),H;AC	H,G;r	a5;C(t),K;C	J,H;M(K)
C	m+0(FP),K
A	40(K),J;T	J,a4;a2:
R(Q)
a3:C	F,K;a4:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a5:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:S	a7

TEXT ·Fn37399(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;O	K,a0;T	H,a2;D	H,K;C$18,J;A	J,(F)(K);C	g,K;S	a1;a0:T	H,a2;I$12,K,J;D	J,J;A(F)(J),J;D	H,G;A	J,(F)(G);I$16,K,K;D	K,K;A(F)(K),K;a1:I$4,H,H;D	H,H;A	K,(F)(H);a2:
R(Q)

TEXT ·Fn37505(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;D	H,N;A(L)(N),N;T	N,a1;AR$12,H;AE	a0;I$12,H,K;I$16,H,H;D	H,H;A	g,(L)(H);D	K,H;C$28,K;A	K,(L)(H);a0:C$-1,F
C F,r0+16(FP)
R(Q)
a1:I$36,H,N;D	N,N;A(L)(N),N;P$1,N;AE	a3;AR$12,H;AE	a2;I$12,H,K;I$16,H,H;D	H,H;A	g,(L)(H);D	K,H;C$18,K;A	K,(L)(H);a2:C$-1,F
C F,r0+16(FP)
R(Q)
a3:
C	F,m+0(FP)
C	g,K;C	g,J;C$13,G;C F,8a;V(H,K),16a;C J,24a;A G,32a;M ·gcasmFwdFn37455(SB);C 40a,F
C	m+0(FP),L
A	40(L),L;T	L,a4;C	g,F
C F,r0+16(FP)
R(Q)
a4:
C F,r0+16(FP)
R(Q)

TEXT ·Fn37526(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$164,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn37923(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a5;C	32(K),J;AZ$31,F,a0;C$6,F;S	a2;a0:
A	l0+8(FP),G
I$160,G,L;D	L,L;A(J)(L),H;I$24,G,G;D	G,G;A(J)(G),J;C	K,F;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37778(SB);A 24a,F;Ac$31,F,a1;C	g,F;S	a4;a1:
C	m+0(FP),H
C	32(H),J;C$2,F;a2:C	·_consts+1176(SB),H;A(J)(H),H
A	l0+8(FP),K
T	K,a3;I$4,K,G;D	G,G;A	H,(J)(G);D	K,H;A	F,(J)(H);a3:C$-1,F;a4:
C F,r0+16(FP)
R(Q)
a5:C	g,F
C F,r0+16(FP)
R(Q)

TEXT ·Fn37534(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;C$64,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;T	F,a0
C	m+0(FP),H
C	32(H),H;I$60,F,K;D	K,K;A	g,(H)(K);I$52,F,K;D	K,K;C	g,(H)(K);I$12,F,K;D	K,K;q	g,(H)(K);I$4,F,K;D	K,K;C$1,J;q	J,(H)(K);D	F,K
A	l2+16(FP),J
A	J,(H)(K)
A	l1+12(FP),K
W$1,K,J;I$8,F,G;D	G,G;P$9,J;C$9,J;AB	HS,J,K,K;A	K,(H)(G);a0:
A F,r0+24(FP)
R(Q)

TEXT ·Fn37540(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;C$64,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;T	F,a0
C	m+0(FP),H
C	32(H),H;I$60,F,K;D	K,K;A	g,(H)(K);I$52,F,K;D	K,K;C	g,(H)(K);I$12,F,K;D	K,K;q	g,(H)(K);I$4,F,K;D	K,K;q	g,(H)(K);D	F,K
A	l2+16(FP),J
A	J,(H)(K)
A	l1+12(FP),K
W$1,K,J;I$8,F,G;D	G,G;P$9,J;C$9,J;AB	HS,J,K,K;A	K,(H)(G);a0:
A F,r0+24(FP)
R(Q)

TEXT ·Fn37688(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;P$1,G;r	a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l2+16(FP)
C$32,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn37541(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;O	F,a0;C$5,F
A F,r0+24(FP)
R(Q)
a0:C	32(J),H;D	F,K;A	g,(H)(K)
A	l2+16(FP),K
D	K,K;c(H)(K),K
A	l0+8(FP),J
D	J,J;A	F,(H)(J);I$4,F,J;D	J,J;I$1,K,K;A	K,(H)(J);C	g,F
A F,r0+24(FP)
R(Q)
a1:C	g,F
A F,r0+24(FP)
R(Q)
a2:C$8,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn37711(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C l2+16(FP),J
C	32(F),G;C$4294967295,L;AC	L,J;AU	a0;I$44,H,L;D	L,L;A(G)(L),N;I$40,H,X;D	X,X;A(G)(X),f;P	N,f;r	a0;A	g,(G)(L);A	J,(G)(X);I$36,H,H;D	H,H;A	K,(G)(H);C$1,F
A F,r0+24(FP)
R(Q)
a0:D	H,H;A(G)(H),H;T	H,a1;I$4,H,K;D	K,K;A	g,(G)(K);D	H,H;C$18,K;A	K,(G)(H);a1:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn37716(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),N;A	80(F),X;A	X,92a;W$16,X,f;A	f,80(F);W$4,X,f;D	f,f;C	f,96a;A	g,(N)(f);W$4,X,N;C	K,G;C$16,L;C	J,K;C	N,J;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn18036(SB);A 40a,F
C	m+0(FP),N
A	40(N),X;T	X,a0;C	g,F
A F,r0+24(FP)
R(Q)
a0:C	32(N),H;C	96a,K;A(H)(K),H;A	92a,K;A	K,80(N);P$1,F;AJ	EQ,K;P$16,H;AJ	EQ,H;n	H,K,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn37803(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;P$2,H;AU	a2;C	32(F),F;C	·_consts+2576(SB),J;A(F)(J),G;C$28255056,L;P	L,G;AE	a0;C$28255056,G;A	G,(F)(J);C	·_consts+2584(SB),J;A	g,(F)(J);C	·_consts+2592(SB),J;C$8388608,L;A	L,(F)(J);C	·_consts+2600(SB),J;A	L,(F)(J);w	·_consts+2608(SB),(J,N);A(F)(J),J;A	J,(F)(N);C	·_consts+2624(SB),J;A	L,(F)(J);C	·_consts+2632(SB),J;A	G,(F)(J);C	·_consts+2640(SB),J;A	G,(F)(J);a0:T	K,a1;C	·_consts+2648(SB),J;c(F)(J),J;D	K,K;A	J,(F)(K);a1:C	·_consts+2648(SB),K;q	H,(F)(K);a2:
R(Q)

TEXT ·Fn37824(SB),$80-12
E
C m+0(FP),F
A	80(F),J;A	J,68a;W$16,J,G;A	G,80(F);S	a1;a0:C	G,J;a1:W$4,J,H;C$4,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37754(SB);A 24a,F;O	F,a2
C	m+0(FP),F
C	32(F),J;A	68a,G;W$4,G,L;D	L,L;A(J)(L),J;P$4,J;AW	a0;A	G,80(F);u$1,J,$31,H;C$2216757315,K;Ar	K,H,H;An$36,H,H;AY$6,H,K;W	H<<1,K,H;W	H,J,F
A F,r0+8(FP)
R(Q)
a2:M Hp18(SB);a3:AK$0;S	a3

TEXT ·Fn37922(SB),$112-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$68,H,L;D	L,L;A(G)(L),L;Ac$31,L,a4
C	F,m+0(FP)
A	H,l0+8(FP)
C	·_consts+2576(SB),N;A(G)(N),N;C$28255056,X;P	X,N;AE	a0;A	L,76a;C F,8a;M ·gcasmFwdFn37797(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
A	76a,L;a0:C	·_consts+2656(SB),N;A(G)(N),N;n$-1073741825,L,L;P	L,N;AE	a3;I$68,H,L;D	L,X;A(G)(X),f;P$0,f;AB	NE,f,N,k;A	k,(G)(X);T	f,a2;AG$1073741824,N,N;P$0,k;AB	NE,k,N,f;A	f,(G)(X);T	k,a1;A	L,88a;C	X,96a;A	N,80a;S	a8;a1:C$1,F;S	a6;a2:C$1,F;S	a6;a3:C	g,F;S	a6;a4:D	H,F;A(G)(F),H;n$-49,H,H;A	H,(G)(F);a5:
R(Q)
a6:D	H,K;A(G)(K),J;n$-49,J,J;A	J,(G)(K);T	F,a5;I$68,H,F;D	F,F;A	g,(G)(F)
R(Q)
a7:C	f,k;a8:Ac$30,k,a9;AG$1073741824,k,f;A(G)(X),U;P	U,k;AB	EQ,f,U,k;A	k,(G)(X);r	ae;S	aa;a9:C	k,f;aa:A	80(F),k;W$16,k,U;A	U,80(F);C$-100,K;S	ac;ab:I$4,K,K;ac:A(G)(X),U;P	U,f;r	ad;W$4,k,U;D	U,U;A	g,(G)(U);A(G)(X),Y;P	Y,f;r	ad;A	g,(G)(U);A(G)(X),Y;P	Y,f;r	ad;A	g,(G)(U);A(G)(X),Y;P	Y,f;r	ad;A	g,(G)(U);AR$4,K;r	ab;A(G)(X),U;P	U,f;r	ad;A	k,92a;A	f,84a;S	ag;ad:A	k,80(F);ae:A(G)(X),f;P$0,f;AB	NE,f,N,k;A	k,(G)(X);O	f,a7;C$1,F;S	a6;af:A	88a,L;C	K,f;ag:C	L,H;C	f,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·Fn38010(SB);A 32a,F
C	m+0(FP),F
C	32(F),G;C	96a,L;A(G)(L),N;A	84a,K;P	N,K;AE	af
A	l0+8(FP),H
A	88a,L;A	80a,N;C	96a,X;A	92a,k;S	ad

TEXT ·Fn37924(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$68,H,L;D	L,L;A(G)(L),L;Ac$31,L,a4
C	F,m+0(FP)
A	H,l0+8(FP)
C	·_consts+2576(SB),N;A(G)(N),N;C$28255056,X;P	X,N;AE	a0;A	L,92a;C F,8a;M ·gcasmFwdFn37797(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
A	92a,L;a0:C	·_consts+2656(SB),N;A(G)(N),N;n$-1073741825,L,L;P	L,N;AE	a3;I$68,H,L;D	L,X;A(G)(X),f;P$0,f;AB	NE,f,N,k;A	k,(G)(X);T	f,a2;AG$1073741824,N,N;P$0,k;AB	NE,k,N,f;A	f,(G)(X);T	k,a1;A	L,84a;C	X,96a;A	N,76a;S	a9;a1:C$1,F;S	a6;a2:C$1,F;S	a6;a3:C	g,F;S	a6;a4:D	H,H;A(G)(H),H;a5:u$4,H,$1,F
A F,r0+16(FP)
R(Q)
a6:D	H,K;A(G)(K),K;O	F,a7;C	K,H;S	a5;a7:I$68,H,J;D	J,J;A	g,(G)(J);C	K,H;S	a5;a8:C	f,k;a9:Ac$30,k,aa;AG$1073741824,k,f;A(G)(X),U;P	U,k;AB	EQ,f,U,k;A	k,(G)(X);r	af;S	ab;aa:C	k,f;ab:A	80(F),k;W$16,k,U;A	U,80(F);C$-100,K;S	ad;ac:I$4,K,K;ad:A(G)(X),U;P	U,f;r	ae;W$4,k,U;D	U,U;A	g,(G)(U);A(G)(X),Y;P	Y,f;r	ae;A	g,(G)(U);A(G)(X),Y;P	Y,f;r	ae;A	g,(G)(U);A(G)(X),Y;P	Y,f;r	ae;A	g,(G)(U);AR$4,K;r	ac;A(G)(X),U;P	U,f;r	ae;A	k,88a;A	f,80a;S	ah;ae:A	k,80(F);af:A(G)(X),f;P$0,f;AB	NE,f,N,k;A	k,(G)(X);O	f,a8;C$1,F;S	a6;ag:A	84a,L;C	K,f;ah:C	L,H;C	f,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·Fn38010(SB);A 32a,F
C	m+0(FP),F
C	32(F),G;C	96a,L;A(G)(L),N;A	80a,K;P	N,K;AE	ag
A	l0+8(FP),H
A	84a,L;A	76a,N;C	96a,X;A	88a,k;S	ae

TEXT ·Fn37925(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$68,H,L;D	L,L;A(G)(L),L;Ac$31,L,a4
C	F,m+0(FP)
A	H,l0+8(FP)
C	·_consts+2576(SB),N;A(G)(N),N;C$28255056,X;P	X,N;AE	a0;A	L,92a;C F,8a;M ·gcasmFwdFn37797(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
A	92a,L;a0:C	·_consts+2656(SB),N;A(G)(N),N;n$-1073741825,L,L;P	L,N;AE	a3;I$68,H,L;D	L,X;A(G)(X),f;P$0,f;AB	NE,f,N,k;A	k,(G)(X);T	f,a2;AG$1073741824,N,N;P$0,k;AB	NE,k,N,f;A	f,(G)(X);T	k,a1;A	L,84a;C	X,96a;A	N,76a;S	a9;a1:C$1,F;S	a6;a2:C$1,F;S	a6;a3:C	g,F;S	a6;a4:D	H,H;A(G)(H),H;a5:u$5,H,$1,F
A F,r0+16(FP)
R(Q)
a6:D	H,K;A(G)(K),K;O	F,a7;C	K,H;S	a5;a7:I$68,H,J;D	J,J;A	g,(G)(J);C	K,H;S	a5;a8:C	f,k;a9:Ac$30,k,aa;AG$1073741824,k,f;A(G)(X),U;P	U,k;AB	EQ,f,U,k;A	k,(G)(X);r	af;S	ab;aa:C	k,f;ab:A	80(F),k;W$16,k,U;A	U,80(F);C$-100,K;S	ad;ac:I$4,K,K;ad:A(G)(X),U;P	U,f;r	ae;W$4,k,U;D	U,U;A	g,(G)(U);A(G)(X),Y;P	Y,f;r	ae;A	g,(G)(U);A(G)(X),Y;P	Y,f;r	ae;A	g,(G)(U);A(G)(X),Y;P	Y,f;r	ae;A	g,(G)(U);AR$4,K;r	ac;A(G)(X),U;P	U,f;r	ae;A	k,88a;A	f,80a;S	ah;ae:A	k,80(F);af:A(G)(X),f;P$0,f;AB	NE,f,N,k;A	k,(G)(X);O	f,a8;C$1,F;S	a6;ag:A	84a,L;C	K,f;ah:C	L,H;C	f,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·Fn38010(SB);A 32a,F
C	m+0(FP),F
C	32(F),G;C	96a,L;A(G)(L),N;A	80a,K;P	N,K;AE	ag
A	l0+8(FP),H
A	84a,L;A	76a,N;C	96a,X;A	88a,k;S	ae

TEXT ·Fn37938(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a6;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$76,H,J;D	J,J;A(G)(J),J;I$16,J,L;D	L,L;A(G)(L),L;O	L,a1;C	g,H;S	a2;a1:D	J,J;w	56(F),(N,X);A(G)(J),H;AC	X,L;AH	a5;I	L<<4,N,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a4
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;O	J,a3;C	F,H;C	K,F;a2:A	80(F),K;I$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AK$0;S	a6

TEXT ·Fn37942(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;n$255,H,G;I$72,K,L;D	L,L;A(J)(L),L;P	G,L;AE	a0;I$20,K,L;D	L,L;A(J)(L),N;I$16,K,X;D	X,X;A(J)(X),X;P	N,X;r	a2;a0:
C	F,m+0(FP)
C	K,H;C	G,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn37941(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;O	J,a1
A F,r0+16(FP)
R(Q)
a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:I$1,N,K;A	K,(J)(L);D	N,K;q	H,(J)(K);C	G,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn38010(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A	80(F),G;W$16,G,L;n$-3,J,J;n$3,H,N;C	32(F),X;A	L,80(F);AG	N,J,J;O	J,a1;D	H,H;A(X)(H),H;P	H,K;r	a0;M Hp18(SB);S	a3;a0:C$-6,H;S	a2;a1:C$-28,H;a2:A	G,80(F);C	H,F
A F,r0+24(FP)
R(Q)
a3:S	a3

TEXT ·Fn3859(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),J;I$56,K,K;D	K,K;A(J)(K),K;P$10,K;AE	a1;P$28,K;AE	a0;I$20,H,H;D	H,H;A(J)(H),H;I$51,H,K;D	K,K;C$1,G;q	G,(J)(K);I$28,H,K;D	K,K;A(J)(K),K;D	K,K;A(J)(K),K;I$4,H,H;D	H,H;A	K,(J)(H);a0:C$1,F
A F,r0+24(FP)
R(Q)
a1:
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn3865(SB)
C	m+0(FP),K
A	40(K),K;O	K,a2;C$1,F
A F,r0+24(FP)
R(Q)
a2:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn3889(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
q(F),AI;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn3881(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a3;T	F,a2;C	32(L),H
A	l3+20(FP),K
P	K,F;AH	a0;D	F,K;c(H)(K),K;P$40,K;AE	a1;a0:
A	l1+12(FP),K
I$56,K,K;D	K,K;C$1,J;A	J,(H)(K)
A F,r0+24(FP)
R(Q)
a1:
A	l1+12(FP),K
I$56,K,K;D	K,K;C$2,J;A	J,(H)(K);I$1,F,F
A F,r0+24(FP)
R(Q)
a2:C	g,F
A F,r0+24(FP)
R(Q)
a3:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn3920(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$60,H,J;D	J,J;I$16,H,G;D	G,G;A(K)(J),J;A	J,68a;A(K)(G),K;A	K,64a;C F,8a;A H,16a;M ·gcasmFwdFn3941(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;A	68a,H;T	H,a2;C	32(F),J;D	H,G;A(J)(G),K;T	K,a0;A	64a,G;I$88,G,G;D	G,G;A(J)(G),H;C F,8a;V(H,K),16a;M ·gcasmFwdFn3782(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;A	68a,H;a0:A	64a,G;I$84,G,G;D	G,G;A(J)(G),J;C	H,K;C	J,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn3782(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;T	J,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn3939(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$84,H,G;D	G,G;A(J)(G),H;C$52,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn3780(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;T	F,a3;A	F,76a;C	32(J),G;I$44,F,L;D	L,L;A	g,(G)(L)
A	l0+8(FP),L
I$16,L,L;D	L,L;A(G)(L),L;I$16,F,N;D	N,N;C	N,80a;A	L,(G)(N);C	F,H
A	l1+12(FP),K
C	J,F;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn3940(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a0;T	F,a1;C	32(G),J;C	80a,L;A(J)(L),L;I$76,L,L;D	L,L;A(J)(L),J;w	56(G),(L,N);AC	N,J;AH	a5;I	J<<4,L,J;w(J),(F,t);C	Ty5(SB),H;AC	H,F;r	a4;C(t),K;C	G,F;A	76a,H;M(K)
C	m+0(FP),K
A	40(K),K;T	K,a2;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:A	76a,F;a2:
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AK$0

TEXT ·Fn3942(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;I$36,H,J;D	J,J;A(F)(J),G;T	G,a0;I$20,G,L;D	L,L;A	K,(F)(L);S	a1;a0:I$32,H,L;D	L,L;A	K,(F)(L);a1:I$24,K,L;D	L,L;A	G,(F)(L);I$20,K,G;D	G,G;A	g,(F)(G);I$28,K,G;D	G,G;A	H,(F)(G);A	K,(F)(J)
R(Q)

TEXT ·Fn419(SB),$80-12
E
C m+0(FP),F
C	32(F),G;C	·_consts+16(SB),L;c(G)(L),L;O	L,a1;C	·_consts+32(SB),H;A(G)(H),H;O	H,a0;C F,8a;M ·gcasmFwdFn11243(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a2;C	32(H),K;C	·_consts+32(SB),J;A	F,(K)(J);C	F,H;a0:C	H,F
A F,r0+8(FP)
R(Q)
a1:C	·_consts+24(SB),L;A(G)(L),J;C$27964128,H;C$8450230,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13505(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a3;a2:C	g,F
A F,r0+8(FP)
R(Q)
a3:
A F,r0+8(FP)
R(Q)

TEXT ·Fn4275(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;C$2,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn4268(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;T	F,a0;C	32(G),H
A	l0+8(FP),K
D	K,J;A(H)(J),J
A	l1+12(FP),G
I$40,G,G;D	G,G;A(H)(G),G;I$60,J,L;D	L,L;A	G,(H)(L);D	J,J;C$3090,G;A	G,(H)(J);I$48,K,J;D	J,J;A(H)(J),G;C$3183,L;A	L,(H)(J);I$52,K,K;D	K,K;A	G,(H)(K);a0:
A F,r0+16(FP)
R(Q)
a1:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn433(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,G;D	G,G;A(J)(G),G;O	G,a3;C	·_consts+40(SB),G;A(J)(G),G;T	G,a0;I$4,G,L;D	L,L;A(J)(L),L;I$24,G,G;D	G,G;A	L,(J)(G);I$8,L,G;P$0,L;AB	NE,G,g,G;S	a1;a0:C	·_consts+48(SB),L;A(J)(L),L;P$0,L;C$28159940,L;AB	NE,L,g,G;a1:T	G,a2;C	K,H;C	G,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn434(SB)
C	m+0(FP),J
A	40(J),J;O	J,a4
R(Q)
a2:I$8,K,F;D	F,F;C$2,H;A	H,(J)(F)
R(Q)
a3:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a5;a4:
R(Q)
a5:
R(Q)

TEXT ·Fn4333(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),L;I	K,J,N;W$1,N,N;D	N,N;c(L)(N),N;w	·_consts+360(SB),(X,f);I	N,X,N;D	N,N;c(L)(N),N;D	K,k;c(L)(k),k;I	X,k,X;D	X,X;c(L)(X),X;Al	X,X,X;Aj	X,J,N,N;A(L)(f),X;O	X,a0;C	L,80a;A	X,72a;A	N,68a;M Hp277(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
C	80a,L;A	68a,N;A	72a,X;a0:T	X,ac;C	·_consts+376(SB),f;UDIVW	X,N,k;Az	X,N,k,N;I	N<<4,f,X;D	X,X;A(L)(X),X;T	X,a1;AY$4,N,N;C$21700320,f;I	N,f,N;S	a8;a1:C	g,G;a2:O	G,a6;C	·_consts+392(SB),N;A(L)(N),L;C	J,G;C	K,J;C	L,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn3771(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a5;T	F,a3;C	32(L),H;I$28,F,K;D	K,K;A	F,(H)(K);S	a4;a3:C	g,F;a4:
A F,r0+24(FP)
R(Q)
a5:C	g,F
A F,r0+24(FP)
R(Q)
a6:I$4,G,H;D	H,H;A(L)(H),F
A F,r0+24(FP)
R(Q)
a7:AY$4,N,f;C$21700304,k;I	f,k,N;a8:I$8,N,f;D	f,f;A(L)(f),f;P	f,J;AE	a9;AH	aa;S	a1;a9:A	N,76a;C	X,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn3799(SB);A 32a,F
C	m+0(FP),G
C	32(G),L;O	F,ab;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	76a,N;aa:I$12,N,N;D	N,N;A(L)(N),N;C	·_consts+384(SB),X;I	N<<4,X,X;D	X,X;A(L)(X),X;O	X,a7;S	a1;ab:C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),J
A	76a,G;S	a2;ac:M	Tdiv(SB);AK$0

TEXT ·Fn470(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$28,H,L;D	L,L;A(G)(L),L;O	L,a4;I$16,H,L;D	L,L;A(G)(L),L;W$8,L,L;D	L,L;A(G)(L),L;T	L,a3;I$664,L,F;D	F,F;A(G)(F),F;T	F,a0;C	g,F;S	a2;a0:I$584,L,F;D	F,F;A(G)(F),F;T	F,a1;C$1,F;S	a2;a1:I$744,L,F;D	F,F;A(G)(F),F;P$0,F;AJ	NE,F;a2:I$8,K,H;D	H,H;P$0,F;C$3,F;C$2,K;AB	NE,F,K,F;A	F,(G)(H)
R(Q)
a3:C	·_consts+56(SB),L;A(G)(L),H;C$9019099,K;C	g,J;C F,8a;V(H,K),16a;C J,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;O	G,a5
R(Q)
a4:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a6;a5:
R(Q)
a6:
R(Q)

TEXT ·Fn475(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$28,H,L;D	L,L;A(G)(L),L;O	L,a1;I$16,H,L;D	L,L;A(G)(L),L;W$8,L,L;D	L,L;A(G)(L),L;O	L,a0;C	·_consts+56(SB),L;A(G)(L),H;C$9019099,K;C	g,J;C F,8a;V(H,K),16a;C J,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;O	G,a2
R(Q)
a0:I$744,L,F;D	F,F;A(G)(F),F;I$8,K,H;D	H,H;P$0,F;C$3,F;C$2,K;AB	NE,F,K,F;A	F,(G)(H)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn4788(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
A	80(F),H;A	H,80a;W$16,H,H;A	H,84a;A	H,80(F);C F,8a;M ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a0;C	32(H),N;A	80a,X;W$8,X,X;D	X,X;C$775,f;A	f,(N)(X);A	84a,L;D	L,X;A	F,(N)(X);C	H,F
A	l1+12(FP),H
A	l2+16(FP),K
A	l3+20(FP),J
A	l4+24(FP),G
C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn4786(SB)
C	m+0(FP),F
A	40(F),N;O	N,a0;C	32(F),J
A	l5+28(FP),G
D	G,G;A(J)(G),H;A	84a,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn13301(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a1;a0:C	g,F
A F,r0+32(FP)
R(Q)
a1:A	80a,H;A	H,80(J);C$1,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn4841(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$20,H,J;D	J,J;A(K)(J),H;T	H,a4
C	F,m+0(FP)
C	J,48a;I$104,H,J;D	J,J;A(K)(J),K;A	K,44a;C F,8a;A H,16a;M ·gcasmFwdFn36509(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K;A	44a,H;D	H,J;c(K)(J),K;P$1,K;r	a0;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),K;S	a3;a0:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:
R(Q)
a2:C	32(K),K;a3:C	48a,F;A	g,(K)(F);a4:
R(Q)

TEXT ·Fn4844(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$24,H,G;D	G,G;C	G,64a;A(J)(G),G;I$16,H,L;D	L,L;A(J)(L),J;Ay	J,J;u$30,J,$1,J;W	J,G,J;AY$4,J,J;I$64,J,K;C$1,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;A	F,60a;I$16,F,H;A	H,56a;C	J,F
A	l0+8(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	32(J),H;A	60a,K;I$40,K,J;D	J,J;A	g,(H)(J);C	64a,J;A(H)(J),J;T	J,a4
A	l0+8(FP),G
I$19,G,L;D	L,L;c(H)(L),L;AZ$1,L,a0;I$216,G,L;D	L,L;A(H)(L),L;O	L,a1;a0:I$32,G,L;S	a2;a1:C	·_consts(SB),N;A(H)(N),N;I	L,N,N;D	N,N;A(H)(N),L;a2:D	L,L;A(H)(L),L;D	G,G;c(H)(G),G;I$48,K,N;I	J<<4,L,X;P$1,G;r	ab;n$3,J,G;O	G,a9;S	a5;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:I$36,K,K;D	K,K;C$27984056,J;A	J,(H)(K);A	56a,F
A F,r0+16(FP)
R(Q)
a5:W$1,J,J;n$268435455,J,J;P$3,J;AH	a7;S	a4;a6:I$64,N,N;C	J,L;a7:I$8,L,J;D	J,J;C(H)(J),J;I$8,N,G;D	G,G;C	J,(H)(G);D	L,J;C(H)(J),J;D	N,G;C	J,(H)(G);I$24,L,J;D	J,J;C(H)(J),J;I$24,N,G;D	G,G;C	J,(H)(G);I$16,L,J;D	J,J;C(H)(J),J;I$16,N,G;D	G,G;C	J,(H)(G);I$40,L,J;D	J,J;C(H)(J),J;I$40,N,G;D	G,G;C	J,(H)(G);I$32,L,J;D	J,J;C(H)(J),J;I$32,N,G;D	G,G;C	J,(H)(G);I$48,L,J;D	J,J;C(H)(J),J;I$48,N,G;D	G,G;C	J,(H)(G);I$56,L,J;D	J,J;C(H)(J),J;I$56,N,G;D	G,G;C	J,(H)(G);I$64,L,J;P	J,X;r	a6;S	a4;a8:W$1,G,G;a9:I$8,L,f;D	f,f;C(H)(f),f;I$8,N,k;D	k,k;C	f,(H)(k);D	L,f;C(H)(f),f;D	N,k;C	f,(H)(k);I$16,N,N;I$16,L,L;P$1,G;r	a8;S	a5;aa:I$16,N,N;C	J,L;ab:I$4,L,J;D	J,J;A(H)(J),J;D	L,G;A(H)(G),G;I$8,L,f;D	f,f;A(H)(f),f;I$8,N,k;D	k,k;A	f,(H)(k);I$4,N,k;D	k,k;A	J,(H)(k);D	N,J;A	G,(H)(J);Ad$65280,f;AE	ac;D	G,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);ac:I$12,L,J;D	J,J;A(H)(J),J;I$12,N,G;D	G,G;A	J,(H)(G);I$16,L,J;P	J,X;r	aa;S	a4

TEXT ·Fn4856(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$28,H,L;D	L,L;A(G)(L),L;O	L,a1;I$16,H,L;D	L,L;A(G)(L),L;W$16,L,L;D	L,L;A(G)(L),L;O	L,a0;C	g,H;C$9058008,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2
R(Q)
a0:I$104,L,F;D	F,F;A(G)(F),F;D	F,F;c(G)(F),F;I$8,K,H;D	H,H;P$0,F;C$3,F;C$2,K;AB	NE,F,K,F;A	F,(G)(H)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn4918(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;I$24,H,G;D	G,G;C	G,64a;A(J)(G),G;I$16,H,L;D	L,L;A(J)(L),J;Ay	J,J;u$30,J,$1,J;W	J,G,J;AY$4,J,J;I$64,J,K;C$1,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a3;A	F,60a;I$16,F,H;A	H,56a;C	J,F
A	l0+8(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),J
A	40(J),G;O	G,a3;C	32(J),H;A	60a,K;I$40,K,J;D	J,J;A	g,(H)(J);C	64a,J;A(H)(J),J;T	J,a4
A	l0+8(FP),G
I$19,G,L;D	L,L;c(H)(L),L;AZ$1,L,a0;I$216,G,L;D	L,L;A(H)(L),L;O	L,a1;a0:I$32,G,L;S	a2;a1:C	·_consts(SB),N;A(H)(N),N;I	L,N,N;D	N,N;A(H)(N),L;a2:D	L,L;A(H)(L),L;D	G,G;c(H)(G),G;I$48,K,N;I	J<<4,L,X;P$1,G;r	ab;n$3,J,G;O	G,a9;S	a5;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:I$36,K,K;D	K,K;C$27984184,J;A	J,(H)(K);A	56a,F
A F,r0+16(FP)
R(Q)
a5:W$1,J,J;n$268435455,J,J;P$3,J;AH	a7;S	a4;a6:I$64,N,N;C	J,L;a7:I$8,L,J;D	J,J;C(H)(J),J;I$8,N,G;D	G,G;C	J,(H)(G);D	L,J;C(H)(J),J;D	N,G;C	J,(H)(G);I$24,L,J;D	J,J;C(H)(J),J;I$24,N,G;D	G,G;C	J,(H)(G);I$16,L,J;D	J,J;C(H)(J),J;I$16,N,G;D	G,G;C	J,(H)(G);I$40,L,J;D	J,J;C(H)(J),J;I$40,N,G;D	G,G;C	J,(H)(G);I$32,L,J;D	J,J;C(H)(J),J;I$32,N,G;D	G,G;C	J,(H)(G);I$48,L,J;D	J,J;C(H)(J),J;I$48,N,G;D	G,G;C	J,(H)(G);I$56,L,J;D	J,J;C(H)(J),J;I$56,N,G;D	G,G;C	J,(H)(G);I$64,L,J;P	J,X;r	a6;S	a4;a8:W$1,G,G;a9:I$8,L,f;D	f,f;C(H)(f),f;I$8,N,k;D	k,k;C	f,(H)(k);D	L,f;C(H)(f),f;D	N,k;C	f,(H)(k);I$16,N,N;I$16,L,L;P$1,G;r	a8;S	a5;aa:I$16,N,N;C	J,L;ab:I$4,L,J;D	J,J;A(H)(J),J;D	L,G;A(H)(G),G;I$8,L,f;D	f,f;A(H)(f),f;I$8,N,k;D	k,k;A	f,(H)(k);I$4,N,k;D	k,k;A	J,(H)(k);D	N,J;A	G,(H)(J);Ad$65280,f;AE	ac;D	G,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);ac:I$12,L,J;D	J,J;A(H)(J),J;I$12,N,G;D	G,G;A	J,(H)(G);I$16,L,J;P	J,X;r	aa;S	a4

TEXT ·Fn5140(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
W$32,J,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn5143(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a2;C	32(K),J;T	F,a1
A	l1+12(FP),F
I$8,F,F;D	F,F;C$3,H;A	H,(J)(F);S	a4;a1:C	·_consts+400(SB),G;A(J)(G),J;w	56(K),(G,L);AC	L,J;AH	a6;I	J<<4,G,J;w(J),(F,t);C	Ty8(SB),H;AC	H,F;r	a5;C(t),J;C	K,F
A	l0+8(FP),H
A	l1+12(FP),K
M(J)
C	m+0(FP),J
A	40(J),G;T	G,a3;a2:
R(Q)
a3:C	J,K;a4:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a5:C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:S	a7

TEXT ·Fn5141(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
W$32,J,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn5143(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a2;C	32(K),J;T	F,a1
A	l1+12(FP),F
I$8,F,F;D	F,F;C$3,H;A	H,(J)(F);S	a4;a1:C	·_consts+408(SB),G;A(J)(G),J;w	56(K),(G,L);AC	L,J;AH	a6;I	J<<4,G,J;w(J),(F,t);C	Ty8(SB),H;AC	H,F;r	a5;C(t),J;C	K,F
A	l0+8(FP),H
A	l1+12(FP),K
M(J)
C	m+0(FP),J
A	40(J),G;T	G,a3;a2:
R(Q)
a3:C	J,K;a4:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a5:C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:S	a7

TEXT ·Fn5142(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
W$32,J,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn5143(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a2;C	32(K),J;T	F,a1
A	l1+12(FP),F
I$8,F,F;D	F,F;C$3,H;A	H,(J)(F);S	a4;a1:C	·_consts+416(SB),G;A(J)(G),J;w	56(K),(G,L);AC	L,J;AH	a6;I	J<<4,G,J;w(J),(F,t);C	Ty8(SB),H;AC	H,F;r	a5;C(t),J;C	K,F
A	l0+8(FP),H
A	l1+12(FP),K
M(J)
C	m+0(FP),J
A	40(J),G;T	G,a3;a2:
R(Q)
a3:C	J,K;a4:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a5:C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:S	a7

TEXT ·Fn5152(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),L;A	L,68a;W$16,L,J;A	J,80(F);I$28,H,N;D	N,N;A(G)(N),H;C	·_consts+424(SB),N;A(G)(N),N;W$12,L,X;D	X,X;A	N,(G)(X);D	J,N;W$4,L,L;A	L,(G)(N);C$9242667,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a0
R(Q)
a0:A	68a,F;A	F,80(G)
R(Q)

TEXT ·Fn5202(SB),$80-8
E
C m+0(FP),F
C	32(F),K;C	·_consts+432(SB),J;A(K)(J),H;T	H,a0;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K;C	·_consts+432(SB),J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),H;C	·_consts+432(SB),K;A	g,(H)(K);a0:C F,8a;M ·gcasmFwdFn11440(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a1;C	32(H),L;C	·_consts+432(SB),N;A	F,(L)(N);C$8,K;C	g,J;C	g,G;C	F,L;C	H,F;C	L,H;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn13253(SB)
C	m+0(FP),L
A	40(L),L;O	L,a1
R(Q)
a1:
R(Q)

TEXT ·Fn522(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),L;A	L,68a;W$16,L,J;A	J,80(F);I$28,H,N;D	N,N;A(G)(N),H;C	·_consts+64(SB),N;A(G)(N),N;W$12,L,X;D	X,X;A	N,(G)(X);D	J,N;W$4,L,L;A	L,(G)(N);C$9242667,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a0
R(Q)
a0:A	68a,F;A	F,80(G)
R(Q)

TEXT ·Fn5283(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;C$3922,H;C F,8a;A H,16a;M ·gcasmFwdFn11029(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C$27990432,H;C$16,K;C$501,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn13253(SB)
C	m+0(FP),L
A	40(L),N;T	N,a1;a0:C	g,F
A F,r0+16(FP)
R(Q)
a1:C	32(L),H;C	·_consts+440(SB),K;C	g,(H)(K);C	·_consts+448(SB),K;C	g,(H)(K);C	·_consts+456(SB),K;C$65,J;AV	J,(H)(K);C	·_consts+464(SB),K;q	g,(H)(K);C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn5407(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$24,H,J;D	J,J;C	J,80a;A(K)(J),J;I$16,H,G;D	G,G;A(K)(G),K;Ay	K,K;u$30,K,$1,K;W	K,J,K;AY$4,K,K;I$144,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a3;A	F,76a;C	F,H;C$96,J;C	K,F;C	g,K;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,G;I$96,G,H;A	H,72a
C	m+0(FP),F
A	l0+8(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),L;O	L,a3;C	32(G),H;A	76a,K;I$120,K,J;D	J,J;A	g,(H)(J);C	80a,J;A(H)(J),J;T	J,a4
A	l0+8(FP),G
I$19,G,L;D	L,L;c(H)(L),L;AZ$1,L,a0;I$216,G,L;D	L,L;A(H)(L),L;O	L,a1;a0:I$32,G,L;S	a2;a1:C	·_consts(SB),N;A(H)(N),N;I	L,N,N;D	N,N;A(H)(N),L;a2:D	L,L;A(H)(L),L;D	G,G;c(H)(G),G;I$128,K,K;I	J<<4,L,N;P$1,G;r	ab;n$3,J,G;O	G,a9;S	a5;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:A	72a,F
A F,r0+16(FP)
R(Q)
a5:W$1,J,J;n$268435455,J,J;P$3,J;AH	a7;S	a4;a6:I$64,K,K;C	J,L;a7:I$8,L,J;D	J,J;C(H)(J),J;I$8,K,G;D	G,G;C	J,(H)(G);D	L,J;C(H)(J),J;D	K,G;C	J,(H)(G);I$24,L,J;D	J,J;C(H)(J),J;I$24,K,G;D	G,G;C	J,(H)(G);I$16,L,J;D	J,J;C(H)(J),J;I$16,K,G;D	G,G;C	J,(H)(G);I$40,L,J;D	J,J;C(H)(J),J;I$40,K,G;D	G,G;C	J,(H)(G);I$32,L,J;D	J,J;C(H)(J),J;I$32,K,G;D	G,G;C	J,(H)(G);I$48,L,J;D	J,J;C(H)(J),J;I$48,K,G;D	G,G;C	J,(H)(G);I$56,L,J;D	J,J;C(H)(J),J;I$56,K,G;D	G,G;C	J,(H)(G);I$64,L,J;P	J,N;r	a6;S	a4;a8:W$1,G,G;a9:I$8,L,X;D	X,X;C(H)(X),X;I$8,K,f;D	f,f;C	X,(H)(f);D	L,X;C(H)(X),X;D	K,f;C	X,(H)(f);I$16,K,K;I$16,L,L;P$1,G;r	a8;S	a5;aa:I$16,K,K;C	J,L;ab:I$4,L,J;D	J,J;A(H)(J),J;D	L,G;A(H)(G),G;I$8,L,X;D	X,X;A(H)(X),X;I$8,K,f;D	f,f;A	X,(H)(f);I$4,K,f;D	f,f;A	J,(H)(f);D	K,J;A	G,(H)(J);Ad$65280,X;AE	ac;D	G,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);ac:I$12,L,J;D	J,J;A(H)(J),J;I$12,K,G;D	G,G;A	J,(H)(G);I$16,L,J;P	J,N;r	aa;S	a4

TEXT ·Fn5432(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;A(K)(J),H;I$4,H,J;D	J,J;A(K)(J),J;Ac$6,J,a0;D	H,G;A(K)(G),L;W$1,L,N;A	N,(K)(G);P$1,L;r	a0;Ac$7,J,a2
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
R(Q)
a1:
R(Q)
a2:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
R(Q)

TEXT ·Fn5453(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$4,H,J;D	J,J;A(G)(J),J;D	J,J;A(G)(J),J;D	J,J;A(G)(J),H;I$864,H,J;D	J,J;A(G)(J),J;I$48,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a3;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a2
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;T	J,a1;C	g,F
A F,r0+16(FP)
R(Q)
a1:A	80(K),H;I$32,H,H;A	H,80(K);P$0,F;CSETM	NE,F
A F,r0+16(FP)
R(Q)
a2:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn5454(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$4,H,J;D	J,J;A(G)(J),J;D	J,J;A(G)(J),J;T	J,a1;D	J,J;A(G)(J),H;I$864,H,J;D	J,J;A(G)(J),J;I$176,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty3(SB),G;AC	G,J;r	a3
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;T	J,a2
R(Q)
a1:C	F,K;a2:A	80(K),F;I$32,F,F;A	F,80(K)
R(Q)
a3:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn5455(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a4;a0:C	32(F),G;W$32,J,J;A	J,80(F);I$4,H,J;D	J,J;A(G)(J),J;D	J,J;A(G)(J),J;D	J,J;A(G)(J),H;I$864,H,J;D	J,J;A(G)(J),J;I$136,J,J;D	J,J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a3;I	J<<4,G,J;w(J),(J,t);C	Ty5(SB),G;AC	G,J;r	a2
C	F,m+0(FP)
C(t),K;M(K)
C	m+0(FP),K
A	40(K),J;T	J,a1;C	g,F
A F,r0+16(FP)
R(Q)
a1:A	80(K),H;I$32,H,H;A	H,80(K);n$1,F,F
A F,r0+16(FP)
R(Q)
a2:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AK$0;S	a4

TEXT ·Fn5754(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$28,H,L;D	L,L;A(G)(L),L;O	L,a1;I$16,H,L;D	L,L;A(G)(L),L;I$20,L,N;D	N,N;A(G)(N),N;D	N,N;A(G)(N),N;W	N,L,L;D	L,L;A(G)(L),K;T	K,a0;I$269,K,L;D	L,L;c(G)(L),G;AZ$0,G,a0;C$27992456,H;C$4,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13311(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;O	G,a2;a0:
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn5860(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),J;W	J,K,J;P$65536,J;AT	a0;M Hp18(SB);S	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn5891(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a1;O	F,a2;C	32(K),J;C	·_consts+472(SB),G;A(J)(G),J;w	56(K),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(F,t);C	Ty5(SB),H;AC	H,F;r	a3;C(t),J;C	K,F
A	l0+8(FP),H
M(J)
C	m+0(FP),K
A	40(K),J;T	J,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:A	80(K),H;I$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(Q)
a3:C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:S	a5

TEXT ·Fn594(SB),$80-20
E
C m+0(FP),F
C l0+8(FP),H
q(F),AI;AC$7,H;Ag	a0;C	g,F;S	a2;a0:
C	F,m+0(FP)
C	32(F),J;C	·_consts+72(SB),G;I	H<<2,G,G;D	G,G;A(J)(G),H;A	H,68a;C$2,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn19043(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;O	F,a2;C	32(J),G;w	·_consts+80(SB),(L,N);A(G)(L),H;A(G)(N),G;C	J,F;A	68a,K;C	G,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn18049(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:
A F,r0+16(FP)
R(Q)

TEXT ·Fn5992(SB),$80-32
E
C m+0(FP),F
C l0+8(FP),H
C l1+16(FP),K
C	32(F),G;w	·_consts+480(SB),(L,N);c(G)(N),N;A(G)(L),L;O	N,a0
C	H,l0+8(FP)
C	K,l1+16(FP)
A	L,68a;C	·_consts+496(SB),H;A	g,(G)(H);C F,8a;M ·gcasmFwdFn5958(SB)
C	m+0(FP),F
A	40(F),H;O	H,a1;C	32(F),G;C	·_consts+488(SB),L;C$1,N;q	N,(G)(L)
C	l0+8(FP),H
C	l1+16(FP),K
A	68a,L;a0:w	56(F),(G,N);AC	N,L;AH	a3;I	L<<4,G,G;w(G),(G,t);C	Ty20(SB),L;AC	L,G;r	a2;C(t),G;C	K,J;C	H,K;C$27992992,H;M(G)
C	m+0(FP),G
A	40(G),G;O	G,a1
C F,r0+24(FP)
R(Q)
a1:C	g,F
C F,r0+24(FP)
R(Q)
a2:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);AK$0

TEXT ·Fn6039(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,H;D	H,H;A(J)(H),H;O	H,a1;C	·_consts+504(SB),H;c(J)(H),H;T	H,a0
A	K,l1+12(FP)
C F,8a;M ·Fn14260(SB)
C	m+0(FP),F
A	40(F),H;O	H,a2;C$27996072,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),K
A	40(K),J;O	J,a2;C	32(K),F;C	·_consts+504(SB),H;A	g,(F)(H)
A	l1+12(FP),H
I$8,H,H;D	H,H;C$3,K;A	K,(F)(H)
R(Q)
a0:I$8,K,F;D	F,F;C$2,H;A	H,(J)(F)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn6279(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$24,H,L;D	L,L;c(G)(L),L;P$8,L;r	a0;I$16,H,L;D	L,L;A(G)(L),L;W$8,L,L;D	L,L;A(G)(L),J;T	J,a0;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn6475(SB)
C	m+0(FP),G
A	40(G),G;O	G,a1
R(Q)
a0:C	·_consts+512(SB),L;A(G)(L),H;C$8421528,K;C	g,J;C F,8a;V(H,K),16a;C J,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a2;a1:
R(Q)
a2:C	32(G),F
A	l1+12(FP),H
I$8,H,H;D	H,H;C$2,K;A	K,(F)(H)
R(Q)

TEXT ·Fn6281(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$24,H,L;D	L,L;c(G)(L),L;P$8,L;r	a0;I$16,H,L;D	L,L;A(G)(L),L;W$8,L,L;D	L,L;A(G)(L),J;T	J,a0;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn6477(SB)
C	m+0(FP),G
A	40(G),G;O	G,a1
R(Q)
a0:C	·_consts+512(SB),L;A(G)(L),H;C$8421528,K;C	g,J;C F,8a;V(H,K),16a;C J,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a2;a1:
R(Q)
a2:C	32(G),F
A	l1+12(FP),H
I$8,H,H;D	H,H;C$2,K;A	K,(F)(H)
R(Q)

TEXT ·Fn6282(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$24,H,L;D	L,L;c(G)(L),L;P$8,L;r	a0;I$16,H,L;D	L,L;A(G)(L),L;W$8,L,L;D	L,L;A(G)(L),J;T	J,a0;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn6478(SB)
C	m+0(FP),G
A	40(G),G;O	G,a1
R(Q)
a0:C	·_consts+512(SB),L;A(G)(L),H;C$8421528,K;C	g,J;C F,8a;V(H,K),16a;C J,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a2;a1:
R(Q)
a2:C	32(G),F
A	l1+12(FP),H
I$8,H,H;D	H,H;C$2,K;A	K,(F)(H)
R(Q)

TEXT ·Fn6489(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;C	g,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn6486(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a0;O	F,a3;C	32(G),L
A	l0+8(FP),N
D	N,N;A(L)(N),H;C	G,F
A	l1+12(FP),K
A	l2+16(FP),J
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn11217(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a1;a0:C	g,F
A F,r0+24(FP)
R(Q)
a1:P$0,F;Ak	a2;C	32(G),H
A	l0+8(FP),K
I$192,K,K;D	K,K;A(H)(K),J;I	F,J,J;A	J,(H)(K);a2:
A	l2+16(FP),H
P	H,F;AE	a4;a3:C$-1,H;a4:C	H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn6533(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
T	L,a0;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn6503(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;T	N,a2;S	a1;a0:C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn6497(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;T	N,a2;a1:C	g,F
A F,r0+32(FP)
R(Q)
a2:
A F,r0+32(FP)
R(Q)

TEXT ·Fn6534(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
T	L,a0;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn6497(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;T	N,a2;S	a1;a0:C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn6535(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;T	N,a2;a1:C	g,F
A F,r0+32(FP)
R(Q)
a2:
A F,r0+32(FP)
R(Q)

TEXT ·Fn6539(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
T	L,a0;C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn6528(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;T	N,a2;S	a1;a0:C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn6507(SB);A 40a,F
C	m+0(FP),N
A	40(N),N;T	N,a2;a1:C	g,F
A F,r0+32(FP)
R(Q)
a2:
A F,r0+32(FP)
R(Q)

TEXT ·Fn682(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;S	a1;a0:I$1,H,H;I$1,K,K;a1:D	H,G;c(J)(G),G;D	K,L;c(J)(L),L;AG	L,G,N;T	N,a2;P	G,L;AE	a0;C$1,H;C$-1,K;AB	LO,H,K,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn683(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;T	J,a0;C	32(F),G;S	a2;a0:C	g,F
A F,r0+24(FP)
R(Q)
a1:W$1,J,J;I$1,H,H;I$1,K,K;a2:D	H,L;c(G)(L),L;D	K,N;c(G)(N),N;P	L,N;r	a3;P$1,J;r	a1;S	a0;a3:C$1,H;C$-1,K;AB	LO,H,K,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn6980(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C$559038242,N;AR	N,G;AE	a1;T	G,a0;C	K,H;C	J,K;C$1,J;C$5283,G;C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn6982(SB)
C	m+0(FP),N
A	40(N),N;O	N,a2
R(Q)
a0:C	g,H;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn6976(SB)
C	m+0(FP),L
A	40(L),L;O	L,a2
R(Q)
a1:C	K,H;C	J,K;C$1,J;C$5282,G;C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn6982(SB)
C	m+0(FP),N
A	40(N),N;T	N,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn7034(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;I$8,H,N;D	N,N;C(L)(N),X;CBNZ	X,a0;C	N,80a;C F,8a;A H,16a;M ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),L;C	80a,K;C(L)(K),X
A	l0+8(FP),H
a0:w	·_consts+520(SB),(N,f);A(L)(N),N;A(L)(f),f;AG	X,f,f;I	f<<2,N,f;D	f,f;A(L)(f),f;AR$1,f;AE	a1;I	N,f,f;I$24,f,k;D	k,k;A(L)(k),k;P	k,H;AE	a6;A	N,64a;C	X,72a;S	a7;a1:C	g,H;a2:T	H,a5;D	H,N;A(L)(N),N;I$16,N,X;D	X,X;A(L)(X),X;C	·_consts+536(SB),f;A(L)(f),f;P	X,f;AE	a4;C	g,H;C$2,K;C$8987338,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;T	L,a3;C	g,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:I$20,N,H;D	H,H;A(L)(H),F
A F,r0+16(FP)
R(Q)
a5:C	g,F
A F,r0+16(FP)
R(Q)
a6:C	f,H;S	a2;a7:I$16,f,U;D	U,U;C(L)(U),U;AC	U,X;r	a8;T	k,a8;I$16,k,U;D	U,U;A(L)(U),J;I$16,H,U;D	U,U;A(L)(U),U;P	J,U;r	a8;A	f,68a;I$20,k,G;I$20,H,K;C	G,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),G
C	32(G),L;T	F,aa;C	G,F
A	l0+8(FP),H
A	64a,N;C	72a,X;A	68a,f;a8:I$12,f,f;D	f,f;A(L)(f),f;AR$1,f;AE	a9;I	N,f,f;I$24,f,k;D	k,k;A(L)(k),k;P	k,H;r	a7;S	a6;a9:C	g,H;S	a2;aa:C	G,F;A	68a,f;S	a6

TEXT ·Fn7398(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;C	H,J;C	K,H;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn13408(SB)
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),G;C	·_consts+544(SB),L;A	g,(G)(L);C	·_consts+552(SB),L;A(G)(L),N;C$5592,X;P	X,N;r	a0;A	g,(G)(L);a0:C	·_consts+560(SB),L;A	g,(G)(L);C$27822984,H;C	g,K;C$120,J;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);C	g,F
A F,r0+16(FP)
R(Q)
a1:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn7455(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),L;A	L,68a;W$16,L,J;A	J,80(F);I$28,H,N;D	N,N;A(G)(N),H;C	·_consts+568(SB),N;A(G)(N),N;W$12,L,X;D	X,X;A	N,(G)(X);D	J,N;W$4,L,L;A	L,(G)(N);C$9242667,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a0
R(Q)
a0:A	68a,F;A	F,80(G)
R(Q)

TEXT ·Fn746(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,H;D	H,H;A(J)(H),H;T	H,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1
R(Q)
a0:
A	K,l1+12(FP)
C F,8a;M ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a1;C	32(H),L
A	l1+12(FP),N
I$8,N,X;D	X,X;C$775,f;A	f,(L)(X);D	N,X;A	F,(L)(X);C	H,F;C	N,H;C$8851052,K;C$13,J;C$24559936,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn11555(SB)
C	m+0(FP),F
A	40(F),L;O	L,a1
A	l1+12(FP),H
C$8680251,K;C$13,J;C$3053004,G;C F,8a;V(H,K),16a;A J,24a;C G,32a;M ·gcasmFwdFn11550(SB)
C	m+0(FP),L
A	40(L),L;T	L,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn7507(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
C	32(F),N;A	80(F),X;A	X,100a;W$16,X,f;A	f,80(F);D	f,k;A	K,(N)(k);I$4,K,k;D	k,k;A(N)(k),k;n$64,k,k;W$8,X,X;D	X,X;P$0,k;C$6,k;C$262,U;AB	NE,k,U,k;A	k,(N)(X);C	f,K;C	J,G;C	g,J;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn7515(SB);A 40a,F
C	m+0(FP),N
A	40(N),X;T	X,a0;C	g,F
A F,r0+32(FP)
R(Q)
a0:A	100a,H;A	H,80(N)
A F,r0+32(FP)
R(Q)

TEXT ·Fn7509(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0
A	l0+8(FP),K
W$72,K,H;C F,8a;A H,16a;M ·gcasmFwdFn7492(SB)
C	m+0(FP),F
A	40(F),K;O	K,a0;C	32(F),K
A	l0+8(FP),J
W$64,J,J;D	J,J;A(K)(J),H;T	H,a1;I$4,H,J;D	J,J;c(K)(J),J;Ac$6,J,a1;D	H,J;A(K)(J),G;W$1,G,L;A	L,(K)(J);P$1,G;r	a1;C F,8a;A H,16a;M ·gcasmFwdFn13315(SB)
C	m+0(FP),K
A	40(K),K;T	K,a1;a0:
R(Q)
a1:
R(Q)

TEXT ·Fn7533(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;I$32,G,N;D	N,N;A(L)(N),H;C	g,K;C$9205761,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn15378(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a0;A	F,68a
A	l3+20(FP),H
C	F,K;C	L,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn15399(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0
A	l2+16(FP),J
P$1,J;r	a1;A	68a,H;C$8991167,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn7534(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a0;A	68a,H;C	F,K;C$8879606,G;C	J,F;C$8796988,J;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn15420(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;T	L,a1;a0:C	g,F
A F,r0+24(FP)
R(Q)
a1:A	68a,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn7618(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;A(K)(J),H;A	H,52a;D	H,J;A(K)(J),J;W$1,J,G;P$2,G;Ag	a0;P$4,J;r	a2;I$12,H,J;S	a1;a0:I$12,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),K;A	52a,G;I$12,G,J;a1:D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;A	52a,H;a2:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;O	K,a3
R(Q)
a3:
R(Q)

TEXT ·Fn7627(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;A(K)(J),H;A	H,52a;D	H,J;A(K)(J),J;W$1,J,G;P$2,G;Ag	a0;P$4,J;r	a2;I$12,H,J;S	a1;a0:I$12,H,J;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),K;A	52a,G;I$12,G,J;a1:D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	52a,H;a2:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
R(Q)
a3:
R(Q)

TEXT ·Fn7637(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;C$27997528,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13251(SB);A 32a,F
C	m+0(FP),G
C	32(G),L;O	F,a3
A	l0+8(FP),F
O	F,a0;C	g,H;S	a4;a0:I$64,F,N;D	N,N;A(L)(N),H;O	H,a1;C	g,H;S	a4;a1:C	G,F
A	l1+12(FP),K
A	l2+16(FP),J
C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13251(SB);A 32a,F;O	F,a2;C	g,H;S	a4;a2:
C	m+0(FP),H
C	32(H),L;a3:D	F,H;A(L)(H),H;a4:C	H,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn7669(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,J;A(K)(J),H;A	H,44a;D	H,J;A(K)(J),J;T	J,a0;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),K;A	44a,H;a0:I$4,H,J;D	J,J;A(K)(J),J;T	J,a1;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),K;A	44a,H;a1:I$24,H,J;D	J,J;A(K)(J),K;T	K,a2;C	J,48a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;C	32(F),K;C	48a,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a3;A	44a,H;a2:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;O	K,a3
R(Q)
a3:
R(Q)

TEXT ·Fn7685(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$8,H,L;D	L,L;A(G)(L),G;O	G,a0;C	g,L;S	a2;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l2+16(FP)
C	G,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn37990(SB);A 24a,F;T	F,a1;C	g,L;S	a2;a1:
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),G
I$36,G,G;D	G,G;A(J)(G),G
A	l2+16(FP),K
AG	G,K,L;P$0,L;AJ	EQ,L;T	K,a2;T	G,a2;I$8,G,G;D	G,G;A(J)(G),H;C F,8a;V(H,K),16a;M ·gcasmFwdFn37990(SB);A 24a,F;P$0,F;AJ	EQ,L;a2:C	L,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn7692(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;I$1,F,J
C	m+0(FP),F
A	l0+8(FP),H
C$58,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn37984(SB);A 32a,F;O	F,a0
A	l0+8(FP),H
S	a1;a0:
A	l0+8(FP),H
P	H,F;r	a2;a1:
C	m+0(FP),F
C	32(F),F
A	l1+12(FP),K
D	K,K;A	H,(F)(K)
A	l2+16(FP),H
D	H,H;A	g,(F)(H)
R(Q)
a2:A	F,68a;W	H,F,K
C	m+0(FP),F
C F,8a;V(H,K),16a;M ·gcasmFwdFn11472(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;T	G,a3
R(Q)
a3:C	32(J),H
A	l2+16(FP),K
D	K,K;A	F,(H)(K)
A	l1+12(FP),F
D	F,F;A	68a,K;I$1,K,K;A	K,(H)(F)
R(Q)

TEXT ·Fn7872(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$24,H,J;D	J,J;C	J,80a;A(K)(J),J;I$16,H,G;D	G,G;A(K)(G),K;Ay	K,K;u$30,K,$1,K;W	K,J,K;AY$4,K,K;I$304,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a3;A	F,76a;C	F,H;C$256,J;C	K,F;C	g,K;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,G;I$256,G,H;A	H,72a
C	m+0(FP),F
A	l0+8(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),L;O	L,a3;C	32(G),H;A	76a,K;I$280,K,J;D	J,J;A	g,(H)(J);C	80a,J;A(H)(J),J;T	J,a4
A	l0+8(FP),G
I$19,G,L;D	L,L;c(H)(L),L;AZ$1,L,a0;I$216,G,L;D	L,L;A(H)(L),L;O	L,a1;a0:I$32,G,L;S	a2;a1:C	·_consts(SB),N;A(H)(N),N;I	L,N,N;D	N,N;A(H)(N),L;a2:D	L,L;A(H)(L),L;D	G,G;c(H)(G),G;I$288,K,K;I	J<<4,L,N;P$1,G;r	ab;n$3,J,G;O	G,a9;S	a5;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:A	72a,F
A F,r0+16(FP)
R(Q)
a5:W$1,J,J;n$268435455,J,J;P$3,J;AH	a7;S	a4;a6:I$64,K,K;C	J,L;a7:I$8,L,J;D	J,J;C(H)(J),J;I$8,K,G;D	G,G;C	J,(H)(G);D	L,J;C(H)(J),J;D	K,G;C	J,(H)(G);I$24,L,J;D	J,J;C(H)(J),J;I$24,K,G;D	G,G;C	J,(H)(G);I$16,L,J;D	J,J;C(H)(J),J;I$16,K,G;D	G,G;C	J,(H)(G);I$40,L,J;D	J,J;C(H)(J),J;I$40,K,G;D	G,G;C	J,(H)(G);I$32,L,J;D	J,J;C(H)(J),J;I$32,K,G;D	G,G;C	J,(H)(G);I$48,L,J;D	J,J;C(H)(J),J;I$48,K,G;D	G,G;C	J,(H)(G);I$56,L,J;D	J,J;C(H)(J),J;I$56,K,G;D	G,G;C	J,(H)(G);I$64,L,J;P	J,N;r	a6;S	a4;a8:W$1,G,G;a9:I$8,L,X;D	X,X;C(H)(X),X;I$8,K,f;D	f,f;C	X,(H)(f);D	L,X;C(H)(X),X;D	K,f;C	X,(H)(f);I$16,K,K;I$16,L,L;P$1,G;r	a8;S	a5;aa:I$16,K,K;C	J,L;ab:I$4,L,J;D	J,J;A(H)(J),J;D	L,G;A(H)(G),G;I$8,L,X;D	X,X;A(H)(X),X;I$8,K,f;D	f,f;A	X,(H)(f);I$4,K,f;D	f,f;A	J,(H)(f);D	K,J;A	G,(H)(J);Ad$65280,X;AE	ac;D	G,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);ac:I$12,L,J;D	J,J;A(H)(J),J;I$12,K,G;D	G,G;A	J,(H)(G);I$16,L,J;P	J,N;r	aa;S	a4

TEXT ·Fn8036(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;C	·_consts+576(SB),J;A(K)(J),H;T	H,a2;I$4,H,J;D	J,J;c(K)(J),J;Ac$6,J,a0;D	H,J;A(K)(J),G;W$1,G,L;A	L,(K)(J);P$1,G;r	a0
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),K;a0:C	·_consts+576(SB),H;A	g,(K)(H);S	a2;a1:C	g,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn8101(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
q(F),AI;C F,8a;M ·gcasmFwdFn11443(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;O	K,a0;A	F,52a;C	F,K;C	H,F;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn13459(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:C	g,F
A F,r0+24(FP)
R(Q)
a1:C	32(K),H
A	l1+12(FP),K
D	K,K;A(H)(K),K;D	K,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);A	52a,F;I$80,F,J;D	J,J;I$64,F,G;D	G,G;I$56,F,L;D	L,L;I$48,F,N;D	N,N
A	l2+16(FP),X
P$0,X;AJ	NE,X;q	X,(H)(J);C$23400128,J;A	J,(H)(G);C$776,J;A	J,(H)(L);A	K,(H)(N)
A F,r0+24(FP)
R(Q)

TEXT ·Fn8116(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$28,H,L;D	L,L;A(G)(L),L;O	L,a1;I$16,H,L;D	L,L;A(G)(L),L;C$4128,N;W	N,L,N;D	N,N;A(G)(N),N;O	N,a0;C	g,H;C$9022530,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2
R(Q)
a0:C$4100,F;W	F,L,F;D	F,F;c(G)(F),F;I$8,K,H;D	H,H;P$0,F;C$3,F;C$2,K;AB	NE,F,K,F;A	F,(G)(H)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn8196(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$28,H,L;D	L,L;A(G)(L),L;O	L,a1;I$16,H,L;D	L,L;A(G)(L),L;C$4128,N;W	N,L,L;D	L,L;A(G)(L),H;O	H,a0;C	g,H;C$9022530,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2
R(Q)
a0:
A	K,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn11228(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a2;C	32(K),H
A	l1+12(FP),K
I$8,K,J;D	J,J;C$4,G;A	G,(H)(J);D	K,K;A	F,F;C	F,(H)(K)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn8318(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$28,H,L;D	L,L;A(G)(L),L;O	L,a1;I$16,H,L;D	L,L;A(G)(L),L;W$16,L,N;D	N,N;A(G)(N),N;I$16,N,X;D	X,X;A(G)(X),X;T	X,a0;D	N,N;A(G)(N),N;W$12,L,L;D	L,L;A(G)(L),J;C	K,H;C	N,K;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn8303(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2
R(Q)
a0:I$8,K,F;D	F,F;C$1,H;A	H,(G)(F)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn8341(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;I$48,H,L;D	L,L;A(G)(L),L;W$16,L,L;D	L,L;A(G)(L),L;I$20,L,N;D	N,N;c(G)(N),N;Ac$0,N,a1;I$16,L,H;D	H,H;A(G)(H),H;O	H,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:D	L,H;A(G)(H),F
A F,r0+16(FP)
R(Q)
a1:
C	F,m+0(FP)
C	·_consts+584(SB),L;A(G)(L),H;C$9477748,K;C	g,J;C F,8a;V(H,K),16a;C J,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;T	G,a2;C	g,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn8377(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$28,H,L;D	L,L;A(G)(L),L;O	L,a1;I$16,H,L;D	L,L;A(G)(L),L;W$56,L,N;D	N,N;A(G)(N),N;AR$1,N;r	a0;C	g,H;C$9057933,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2
R(Q)
a0:W$88,L,F;D	F,F;c(G)(F),F;I$8,K,H;D	H,H;P$0,F;C$3,F;C$2,K;AB	NE,F,K,F;A	F,(G)(H)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn841(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$24,H,J;D	J,J;C	J,80a;A(K)(J),J;I$16,H,G;D	G,G;A(K)(G),K;Ay	K,K;u$30,K,$1,K;W	K,J,K;AY$4,K,K;I$136,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),J;O	J,a3;A	F,76a;C	F,H;C$88,J;C	K,F;C	g,K;C F,8a;V(H,K),16a;A J,24a;M Hp10(SB);A	76a,G;I$88,G,H;A	H,72a
C	m+0(FP),F
A	l0+8(FP),K
C F,8a;V(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),L;O	L,a3;C	32(G),H;A	76a,K;I$112,K,J;D	J,J;A	g,(H)(J);C	80a,J;A(H)(J),J;T	J,a4
A	l0+8(FP),G
I$19,G,L;D	L,L;c(H)(L),L;AZ$1,L,a0;I$216,G,L;D	L,L;A(H)(L),L;O	L,a1;a0:I$32,G,L;S	a2;a1:C	·_consts(SB),N;A(H)(N),N;I	L,N,N;D	N,N;A(H)(N),L;a2:D	L,L;A(H)(L),L;D	G,G;c(H)(G),G;I$120,K,K;I	J<<4,L,N;P$1,G;r	ab;n$3,J,G;O	G,a9;S	a5;a3:C	g,F
A F,r0+16(FP)
R(Q)
a4:A	72a,F
A F,r0+16(FP)
R(Q)
a5:W$1,J,J;n$268435455,J,J;P$3,J;AH	a7;S	a4;a6:I$64,K,K;C	J,L;a7:I$8,L,J;D	J,J;C(H)(J),J;I$8,K,G;D	G,G;C	J,(H)(G);D	L,J;C(H)(J),J;D	K,G;C	J,(H)(G);I$24,L,J;D	J,J;C(H)(J),J;I$24,K,G;D	G,G;C	J,(H)(G);I$16,L,J;D	J,J;C(H)(J),J;I$16,K,G;D	G,G;C	J,(H)(G);I$40,L,J;D	J,J;C(H)(J),J;I$40,K,G;D	G,G;C	J,(H)(G);I$32,L,J;D	J,J;C(H)(J),J;I$32,K,G;D	G,G;C	J,(H)(G);I$48,L,J;D	J,J;C(H)(J),J;I$48,K,G;D	G,G;C	J,(H)(G);I$56,L,J;D	J,J;C(H)(J),J;I$56,K,G;D	G,G;C	J,(H)(G);I$64,L,J;P	J,N;r	a6;S	a4;a8:W$1,G,G;a9:I$8,L,X;D	X,X;C(H)(X),X;I$8,K,f;D	f,f;C	X,(H)(f);D	L,X;C(H)(X),X;D	K,f;C	X,(H)(f);I$16,K,K;I$16,L,L;P$1,G;r	a8;S	a5;aa:I$16,K,K;C	J,L;ab:I$4,L,J;D	J,J;A(H)(J),J;D	L,G;A(H)(G),G;I$8,L,X;D	X,X;A(H)(X),X;I$8,K,f;D	f,f;A	X,(H)(f);I$4,K,f;D	f,f;A	J,(H)(f);D	K,J;A	G,(H)(J);Ad$65280,X;AE	ac;D	G,J;A(H)(J),G;I$1,G,G;A	G,(H)(J);ac:I$12,L,J;D	J,J;A(H)(J),J;I$12,K,G;D	G,G;A	J,(H)(G);I$16,L,J;P	J,N;r	aa;S	a4

TEXT ·Fn8425(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;I$28,H,L;D	L,L;A(G)(L),L;O	L,a1;I$16,H,L;D	L,L;A(G)(L),L;W$56,L,N;D	N,N;A(G)(N),N;AR$1,N;r	a0;C	g,H;C$9057933,K;C	g,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),G
A	40(G),G;O	G,a2
R(Q)
a0:W$24,L,F;D	F,F;c(G)(F),F;I$8,K,H;D	H,H;P$0,F;C$3,F;C$2,K;AB	NE,F,K,F;A	F,(G)(H)
R(Q)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;T	H,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn8708(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,H;D	H,H;A(J)(H),H;T	H,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1
R(Q)
a0:
A	K,l1+12(FP)
C F,8a;M ·gcasmFwdFn10899(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;T	K,a2;a1:
R(Q)
a2:C	32(H),H
A	l1+12(FP),K
D	K,J;A	F,(H)(J);I$4,F,J;D	J,J;c(H)(J),J;AZ$6,J,a3;I$8,K,F;D	F,F;C$6,K;A	K,(H)(F)
R(Q)
a3:D	F,F;A(H)(F),J;I$1,J,J;A	J,(H)(F);I$8,K,F;D	F,F;C$262,K;A	K,(H)(F)
R(Q)

TEXT ·Fn874(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	g,K;S	a1;a0:I$16,K,K;a1:C	·_consts+96(SB),G;I	G,K,G;D	G,G;A(J)(G),G;T	G,a2;A	K,68a;C	H,K;C	G,H;C F,8a;V(H,K),16a;M ·gcasmFwdFn37990(SB);A 24a,F;T	F,a3
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
A	68a,K;a2:P$240,K;r	a0;C	g,F
A F,r0+16(FP)
R(Q)
a3:A	68a,H;C$27969728,K;I	K,H,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn8938(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$4,H,G;D	G,G;C	G,80a;A(J)(G),L;A	L,68a;I$4,L,N;D	N,N;A(J)(N),H;T	H,a0;C	N,72a;C$3,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11207(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),J;C	72a,G;A	g,(J)(G);A	68a,L;a0:D	L,G;C	G,72a;A(J)(G),H;C$3,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11207(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a1;C	32(F),K;C	72a,J;A	g,(K)(J);A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),J;O	J,a1;C	32(K),H;C	80a,K;A	g,(H)(K);C	g,F
A F,r0+16(FP)
R(Q)
a1:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn8980(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A	H,K;n$31,K,K;C$2091007,J;An	K,J,K;C	32(F),J;P$20,H;AJ	LS,G;n	K,G,K;Ac$0,K,a2;C	·_consts+600(SB),K;c(J)(K),K;A	H,G;Ac$2,K,a0;w	·_consts+608(SB),(K,L);A(J)(K),K;A(J)(L),L;AG	H,L,H;I	H<<2,K,H;D	H,H;A(J)(H),H;AR$1,H;r	a6;C	g,H;S	a5;a0:C	·_consts+624(SB),K;D(J)(K),K;AC	G,K;Ag	a1;C	·_consts+608(SB),K;A(J)(K),K;I	H<<4,K,H;I$8,H,K;D	K,K;c(J)(K),K;O	K,a5;a1:C	g,F;S	a3;a2:C	·_consts+592(SB),K;I	H<<2,K,H;D	H,H;A(J)(H),F
A F,r0+16(FP)
R(Q)
a3:O	F,a4;C$8781707,F
A F,r0+16(FP)
R(Q)
a4:D	F,H;A(J)(H),H;D	H,H;A(J)(H),F
A F,r0+16(FP)
R(Q)
a5:C	H,F;S	a3;a6:I	K,H,H;I$16,H,L;D	L,L;C(J)(L),L;AC	L,G;r	a7;I$24,H,L;D	L,L;A(J)(L),L;T	L,a8;a7:I$12,H,H;D	H,H;A(J)(H),H;AR$1,H;r	a6;C	g,H;S	a5;a8:C	H,F;S	a3

TEXT ·Fn899(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A l5+28(FP),N
C	32(F),J;D	H,G;A(J)(G),J;C	K,H;C	J,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn13420(SB);C 24a,F
C	m+0(FP),J
A	40(J),G;O	G,a1;AC$0,F;Ak	a4;C$1048575,L;AC	L,F;Ag	a0;C	32(J),H;S	a3;a0:C	F,64a;C	J,F;C	g,H;C$2,K;C$8592368,J;C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),N;T	N,a2;a1:C	g,F
A F,r0+32(FP)
R(Q)
a2:C	32(L),H;C	64a,K;AY$20,K,F;a3:C	·_consts+104(SB),K;C	F,(H)(K);C	g,F
A F,r0+32(FP)
R(Q)
a4:C$-1,F
A F,r0+32(FP)
R(Q)

TEXT ·Fn9004(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),L;A	L,76a;W$16,L,N;A	N,80(F);W$8,L,N;D	N,N;A	K,(G)(N);W$4,L,G;C	K,J;C	H,K;C	G,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn13849(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a0;C	32(G),J;A	76a,L;W$4,L,L;D	L,L;C	L,80a;A(J)(L),H;C	F,K;C	G,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn10962(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),K;C	80a,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),J;T	J,a1;a0:
R(Q)
a1:A	76a,F;A	F,80(K)
R(Q)

TEXT ·Fn9018(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
q(F),AI;C$3,J;C$9370286,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn8956(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a0;A	F,68a;C	32(L),J;I$16,F,G;D	G,G;A(J)(G),K;I$20,F,H;C	L,F;C F,8a;V(H,K),16a;M ·gcasmFwdFn10962(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;O	J,a0;C	32(F),K;A	68a,H;I$4,H,J;D	J,J;A(K)(J),K;Ac$6,K,a2;Ac$7,K,a1;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;T	K,a2;a0:
R(Q)
a1:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
R(Q)
a2:
R(Q)

TEXT ·Fn9063(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;I$4,H,N;D	N,N;A(L)(N),N;T	N,a3
C	F,m+0(FP)
D	N,N;A(L)(N),H;w	·_consts+632(SB),(N,X);A(L)(N),J;A(L)(X),G;C	g,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn13503(SB);A 32a,F
C	m+0(FP),L
A	40(L),N;O	N,a2;T	F,a0;C	32(L),H;I$144,F,K;D	K,K;C(H)(K),K;I$136,F,J;D	J,J;C(H)(J),H;AC	K,H;AJ	LT,H;S	a1;a0:C	g,H;a1:C	H,F
A F,r0+16(FP)
R(Q)
a2:C	g,F
A F,r0+16(FP)
R(Q)
a3:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn912(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
C	32(F),G;I$16,K,L;D	L,L;C(G)(L),L;AC$0,L;Af	a0;D	H,H;A(G)(H),H;I$4,K,L;D	L,L;A(G)(L),L;W	H,J,J;I	H,L,L;D	L,L;A	J,(G)(L);D	K,K;A(G)(K),K;T	K,a0;I	H,K,H;I$4,H,H;D	H,H;A	J,(G)(H);a0:AJ	LE,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn9209(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;I$28,H,J;D	J,J;A(K)(J),J;O	J,a0;C	·_consts+648(SB),J;A(K)(J),J;O	J,a4;S	a2;a0:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;O	H,a1
R(Q)
a1:
R(Q)
a2:C	·_consts+648(SB),F;C	g,(K)(F)
R(Q)
a3:C	H,J;a4:A	J,48a;I$8,J,G;D	G,G;A(K)(G),G;A	G,52a;D	J,J;A(K)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn11183(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;A	48a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1;C	32(F),K;A	52a,H;O	H,a3;S	a2

TEXT ·Fn934(SB),$112-16
E
C m+0(FP),F
C	32(F),G;C	·_consts+112(SB),L;c(G)(L),L;P$1,L;r	a5;C	·_consts+120(SB),H;C(G)(H),H;CBNZ	H,a6;C F,8a;M ·gcasmFwdFn11081(SB);AA 16a,F0
C	m+0(FP),H
A	40(H),K;O	K,a4;Ah	F0,F0;AE	a0;C	g,K;S	a3;a0:AA	·gcf64_c3e0000000000000(SB),F1;Ah	F1,F0;AU	a1;C$-9223372036854775808,K;S	a3;a1:AA	·gcf64_43e0000000000000(SB),F1;Ah	F0,F1;AU	a2;C$9223372036854775807,K;S	a3;a2:FCVTZSD	F0,K;a3:C	32(H),H;C	·_consts+120(SB),J;C	K,(H)(J);C	K,F
C F,r0+8(FP)
R(Q)
a4:C	g,F
C F,r0+8(FP)
R(Q)
a5:A	80(F),L;A	L,92a;W$16,L,N;A	N,80(F);W$8,L,N;D	N,N;C	N,96a;C	g,(G)(N);W$8,L,J;C	g,H;C$1000000000,K;C F,8a;A H,16a;C K,24a;A J,32a;M ·gcasmFwdFn37745(SB);A 40a,F
C	m+0(FP),G
C	32(G),L;C	96a,N;C(L)(N),L;An$1,L,L;C$-8543223759426509416,N;UMULH	N,L,L;A	92a,N;A	N,80(G);An$28,L,H;a6:C	H,F
C F,r0+8(FP)
R(Q)

TEXT ·Fn9382(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;I$28,H,G;D	G,G;A(J)(G),G;P$1,G;r	a1;I$56,H,F;D	F,F;c(J)(F),F;W$2,F,F;n$255,F,F;P$4,F;AU	a0;I$8,K,F;D	F,F;C$3,H;A	H,(J)(F)
R(Q)
a0:I$8,K,F;D	F,F;C$2,H;A	H,(J)(F)
R(Q)
a1:
C	F,m+0(FP)
C$1,H;C	H,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),J;O	J,a2;C$1,H;C	g,K;C	g,J;C	g,G;C	g,L;C F,8a;V(H,K),16a;V(J,G),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),N
A	40(N),N;T	N,a3;a2:
R(Q)
a3:
R(Q)

TEXT ·Fn9459(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	·_consts+656(SB),J;A(K)(J),J;O	J,a0;C	·_consts+664(SB),J;A(K)(J),G;W$1,G,L;A	L,(K)(J);P$1,G;r	a2;C	·_consts+672(SB),J;A	g,(K)(J);a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;O	K,a1
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;T	K,a2;a1:
R(Q)
a2:
R(Q)

TEXT ·Fn9728(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
A l4+24(FP),L
A	80(F),G;A	G,64a;W$16,G,L;A	L,80(F);W$1,G,J;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn9401(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a0
A	l4+24(FP),H
O	H,a2;O	F,a2;A	F,68a;C	32(G),L;C	·_consts+680(SB),N;A(L)(N),H;C	G,F;C$9057375,K;C	g,J;C F,8a;V(H,K),16a;C J,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;T	L,a1;a0:C	g,F
A F,r0+32(FP)
R(Q)
a1:A	68a,F;a2:A	64a,H;A	H,80(G)
A F,r0+32(FP)
R(Q)

TEXT ·Fn9766(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;W$96,G,L;A	L,80(F);T	H,a0;T	K,a0
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,64a;W$84,G,G;A	G,68a;C	H,K;C$84,J;C	G,H;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB)
C	m+0(FP),F
A	68a,H;C	g,K
A	l1+12(FP),J
C	g,G;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn9765(SB);A 32a,F
C	m+0(FP),G
A	40(G),L;O	L,a1;C	G,F;A	64a,G;a0:A	G,80(F)
R(Q)
a1:
R(Q)

TEXT ·Fn9841(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),J;A	96(F),G;W	G,J,G;P$65536,G;AT	a0;M Hp18(SB);S	a5;a0:C	32(F),G;W$32,J,J;A	J,80(F);C	·_consts+688(SB),J;c(G)(J),J;O	J,a1;C	·_consts+696(SB),J;A(G)(J),J;w	56(F),(G,L);AC	L,J;AH	a4;I	J<<4,G,J;w(J),(J,t);C	Ty8(SB),G;AC	G,J;r	a3
C	F,m+0(FP)
C(t),J;M(J)
C	m+0(FP),J
A	40(J),G;T	G,a2
R(Q)
a1:I$8,K,H;D	H,H;C$2,K;A	K,(G)(H);C	F,J;a2:A	80(J),F;I$32,F,F;A	F,80(J)
R(Q)
a3:C	J,F;C	G,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AK$0;S	a5

TEXT ·Fn9854(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),J
A l3+20(FP),G
C	32(F),L;A	80(F),N;W$16,N,G;A	G,80(F);C	·_consts+704(SB),X;c(L)(X),X;O	X,a0
C	F,m+0(FP)
A	N,100a;D	H,N;A(L)(N),N;I$16,N,N;D	N,N;A(L)(N),N;I$4,N,N;D	N,N;A(L)(N),N;D	G,X;I$20,N,N;A	N,(L)(X);C	g,H;C	g,K;C$9024310,J;C F,8a;A H,16a;C K,24a;V(J,G),32a;M ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),N;O	N,a1;C	L,F;A	100a,N;a0:A	N,80(F);C$-1,F
A F,r0+24(FP)
R(Q)
a1:C	g,F
A F,r0+24(FP)
R(Q)

TEXT ·Fn9899(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;I$4,H,J;D	J,J;A(K)(J),J;Ac$6,J,a0;D	H,G;A(K)(G),L;W$1,L,N;A	N,(K)(G);P$1,L;r	a0;Ac$7,J,a2
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;O	K,a1;a0:
R(Q)
a1:
R(Q)
a2:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
R(Q)

TEXT ·Fn9904(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	·_consts+712(SB),J;A(K)(J),J;P$2,J;r	a0;C$1,F;S	a2;a0:P$16,H;r	a1;P$1,J;r	a1;C	·_consts+720(SB),H;c(K)(H),H;AZ$4,H,a1;C$1,F;S	a2;a1:C	g,F;a2:
A F,r0+16(FP)
R(Q)

TEXT ·Fn9908(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
q(F),AI;C$20,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,84a
C	m+0(FP),K
C	32(K),J;I$16,F,G;D	G,G;A	g,(J)(G);I$4,F,G;D	G,G;C$7678,L;A	L,(J)(G);I$12,F,G;D	G,G;C$32,L;A	L,(J)(G);C	K,F;C$128,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;A	84a,G;D	G,L;A	F,(J)(L);C$32,H;S	a1;a0:W$1,L,H;I$4,G,F;a1:A	F,80a;A	H,72a;C	K,F;C$7674,H;C F,8a;A H,16a;M ·gcasmFwdFn9921(SB);A 24a,F
C	m+0(FP),K
C	32(K),J;A	80a,G;D	G,L;A	F,(J)(L);A	72a,L;P$1,L;r	a0;A	84a,F;I$8,F,L;D	L,L;C$7679,N;A	N,(J)(L)
A	l0+8(FP),L
D	L,L;A(J)(L),L;O	L,a4;a2:
A F,r0+16(FP)
R(Q)
a3:A	84a,F
C	m+0(FP),K
C	L,J;C	N,L;a4:A	L,76a;D	L,L;A(J)(L),G;I$8,G,L;D	L,L;A(J)(L),L;D	G,N;A(J)(N),N;I$12,G,X;D	X,X;A(J)(X),f;I$1,f,f;A	f,(J)(X);C	F,H;C	N,J;C	K,F;C	L,K;C F,8a;V(H,K),16a;V(J,G),24a;M ·gcasmFwdFn9887(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;O	L,a5;C	32(F),L;A	76a,N;I$8,N,N;D	N,N;A(L)(N),N;O	N,a3;A	84a,F;S	a2;a5:C	g,F
A F,r0+16(FP)
R(Q)

TEXT ·Fn9914(SB),$128-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),J;C	·_consts+728(SB),G;A(J)(G),G;D	G,L;A(J)(L),L;P	L,H;AH	a0;I$4,G,G;D	G,G;A(J)(G),G;D	H,L;I	L>>3,G,G;D	G,G;c(J)(G),G;n$7,H,L;C$1,N;AY	L,N,L;n	G,L,G;S	a1;a0:C$1,N;C	g,G;a1:T	G,a2;M Hp18(SB);S	a9;a2:n$255,H,G;w	·_consts+736(SB),(L,X);I	G<<2,L,L;D	L,L;A(J)(L),L;I	H<<2,X,X;D	X,X;A	L,(J)(X);C	·_consts+728(SB),L;A(J)(L),L;D	L,X;A(J)(X),f;P	f,H;AW	a7;I$8,L,k;D	k,k;c(J)(k),k;T	k,a7;I$1,H,k;D	k,U;D	f,Y;Ad$7,k;AJ	NE,Z;I	U>>3,Z,U;Ad$7,f;AJ	NE,Z;I	Y>>3,Z,Y;P	U,Y;AE	a6
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,96a;A	L,100a;C	X,112a;A	f,92a;A	k,84a;A	Y,80a;C	N,H;C	U,K;C F,8a;V(H,K),16a;M ·gcasmFwdFn38024(SB);A 24a,F;A	F,76a
C	m+0(FP),J
C	32(J),G;A	100a,L;I$4,L,N;D	N,N;C	N,104a;A(G)(N),H;A	92a,K;T	K,a3;T	H,a5;A	80a,K;T	K,a4;A	H,88a;C	F,G;C	J,F;C	H,L;C	G,H;C	K,N;C	L,K;C	N,J;C F,8a;V(H,K),16a;A J,24a;M Hp20(SB);A	88a,H
C	m+0(FP),J
S	a4;a3:T	H,a5;a4:C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),G;A	76a,F;A	100a,L;C	104a,N;a5:A	F,(G)(N)
A	l0+8(FP),H
A	l1+12(FP),K
C$1,N;C	112a,X;A	84a,k;C	G,J;A	96a,G;a6:A	k,(J)(X);a7:I$4,L,F;D	F,F;A(J)(F),F;D	H,L;I	L>>3,F,F;D	F,F;c(J)(F),L;A	L,L;n$7,H,H;AY	H,N,H;A	H,H;AG	H,L,H;q	H,(J)(F);P$150,G;AE	a8;C	·_consts+736(SB),F;I	G<<2,F,F;D	F,F;A	K,(J)(F);C	·_consts+752(SB),F;I	F,G,F;D	F,F;P$0,K;C$-106,H;AB	NE,H,G,H;q	H,(J)(F);a8:
R(Q)
a9:S	a9

TEXT ·Fn9949(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),L;A	L,76a;W$32,L,N;A	N,80(F);W$4,L,N;D	N,N;A	K,(G)(N);W$8,L,N;D	N,N;A	g,(G)(N);W$16,L,N;D	N,N;C	N,80a;C	g,(G)(N);W$24,L,N;D	N,N;C	g,(G)(N);W$24,L,G;C	K,J;C	H,K;C	G,H;C F,8a;V(H,K),16a;A J,24a;M ·gcasmFwdFn9947(SB)
C	m+0(FP),G
A	40(G),L;T	L,a0;C	g,F
A F,r0+16(FP)
R(Q)
a0:C	32(G),H;C	80a,K;A(H)(K),F;A	76a,H;A	H,80(G)
A F,r0+16(FP)
R(Q)

DATA ·gcf64_4202a05f20000000+0(SB)/8,$0x4202a05f20000000
GLOBL ·gcf64_4202a05f20000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41dfffffffc00000+0(SB)/8,$0x41dfffffffc00000
GLOBL ·gcf64_41dfffffffc00000(SB),RODATA|NOPTR,$8
DATA ·gcf64_401921fb54442d18+0(SB)/8,$0x401921fb54442d18
GLOBL ·gcf64_401921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_400921fb54442d18+0(SB)/8,$0x400921fb54442d18
GLOBL ·gcf64_400921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb47ae140000000+0(SB)/8,$0x3fb47ae140000000
GLOBL ·gcf64_3fb47ae140000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fdae147a0000000+0(SB)/8,$0x3fdae147a0000000
GLOBL ·gcf64_3fdae147a0000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f90000000000000+0(SB)/8,$0x3f90000000000000
GLOBL ·gcf64_3f90000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb0000000000000+0(SB)/8,$0x3fb0000000000000
GLOBL ·gcf64_3fb0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4000000000000000+0(SB)/8,$0x4000000000000000
GLOBL ·gcf64_4000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fa566cf41f212d7+0(SB)/8,$0x3fa566cf41f212d7
GLOBL ·gcf64_3fa566cf41f212d7(SB),RODATA|NOPTR,$8
DATA ·gcf64_4003491d14e3bcd3+0(SB)/8,$0x4003491d14e3bcd3
GLOBL ·gcf64_4003491d14e3bcd3(SB),RODATA|NOPTR,$8
DATA ·gcf64_c19d6f3454000000+0(SB)/8,$0xc19d6f3454000000
GLOBL ·gcf64_c19d6f3454000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_40c3880000000000+0(SB)/8,$0x40c3880000000000
GLOBL ·gcf64_40c3880000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_408f400000000000+0(SB)/8,$0x408f400000000000
GLOBL ·gcf64_408f400000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn11506_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn11506(SB),F
C F,ret+0(FP)
R
TEXT ·Fn11507_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn11507(SB),F
C F,ret+0(FP)
R
