//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp0 ·gcasmH0
#define Hp1 ·gcasmH1
#define Hp10 ·gcasmH10
#define Hp219 ·gcasmH219
#define Hp236 ·gcasmH236
#define Hp55 ·gcasmH55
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

#define A MOVD
#define C MOVW
#define a (RSP)
#define D MOVWU
#define E R0
#define F R4
#define G R3
#define H R1
#define I ADD
#define J R2
#define K R5
#define L NO_LOCAL_POINTERS
#define M R6
#define N CBNZW
#define O CALL
#define P R7
#define Q JMP
#define R CMPW
#define S STPW
#define T R10
#define U CBZW
#define V SUB
#define W R8
#define X R11
#define Y RET
#define Z R30
#define c R12
#define d MOVBU
#define f R9
#define g ZR
#define j BNE
#define k R13
#define l R15
#define n R14
#define q LDP
#define r R16
#define s CMP
#define t MOVB
#define u BEQ
#define v R26
#define w AND
#define y R17
#define z CSEL
#define AA MOVHU
#define AB BHS
#define AC R19
#define AD EOR
#define AE CMNW
#define AF UBFX
#define AG CSET
#define AH MOVH
#define AI FMOVD
#define AJ R20
#define AK WORD
#define AL RORW
#define AM TBNZ
#define AN BGE
#define AO ORR
#define AP R27
#define AQ BGT
#define AR HINT
#define AS BLE
#define AT MADDW
#define AU TBZ
#define AV BHI
#define AW LSL
#define AY TSTW
#define AZ MULW
#define Aa FCMPD
#define Ac R21
#define Ad BLS
#define Af BLO
#define Ag MUL
#define Ah BLT
#define Aj FMOVS
#define Ak LSR
#define Al CMN
#define Am CBZ
#define An SDIV
#define Aq MSUBW
#define Ar FCVTZSDW
#define As CBNZ
#define At FCVTSD
#define Au SCVTFWD
#define Av UDIVW
TEXT ·Fn10065(SB),$48-12
L
A m+0(FP),E
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a7;a0:A	32(E),F;V$32,G,G;C	G,80(E);A	·_consts+832(SB),G;C(F)(G),G;U	G,a2;q	56(E),(F,K);s	K,G;AB	a6;I	G<<4,F,G;q(G),(G,v);A	Ty0(SB),H;s	H,G;j	a5
A	E,m+0(FP)
A(v),H;O(H)
A	m+0(FP),H
C	40(H),J;N	J,a1;A	32(H),F;Q	a3;a1:A	g,E
C E,r0+8(FP)
Y(Z)
a2:A	E,H;A	g,E;a3:A	·_consts+840(SB),J;d(F)(J),J;AU$2,J,a4;A	·_consts+848(SB),J;C	g,(F)(J);A	·_consts+856(SB),J;t	g,(F)(J);A	·_consts+864(SB),J;A$1,G;C	G,(F)(J);A	·_consts+872(SB),J;A	g,(F)(J);A	·_consts+880(SB),J;A	g,(F)(J);A	·_consts+888(SB),J;C	g,(F)(J);A	·_consts+896(SB),J;A$1,G;t	G,(F)(J);a4:C	80(H),J;I$32,J,J;C	J,80(H)
C E,r0+8(FP)
Y(Z)
a5:A	G,E;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:AR$0;Q	a7

TEXT ·Fn10077(SB),$144-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),M;C	80(E),P;C	P,76a;V$32,P,K;C	K,80(E);A	·_consts+904(SB),W;C(M)(W),W;U	W,a3
C	H,l0+8(FP)
C	J,l1+12(FP)
A	M,128a;C	K,108a;I$16,J,f;D	f,f;C(M)(f),f;AE$20,J;u	a1;I$20,J,T;N	f,a0;A$5381,X;Q	ak;a0:A	T,G;A$5381,F;Q	aj;a1:D	W,f;I$12,W,W;D	W,W;C(M)(f),f;C(M)(W),W;N	W,a2;C	f,116a;C	W,112a;O Hp1(SB)
C	l1+12(FP),E
AE$20,E
A	m+0(FP),E
C	l0+8(FP),H
C	l1+12(FP),J
C	108a,K;A	128a,M;C	76a,P;C	112a,W;C	116a,f;a2:U	W,ah;A$-1237862857,T;Av	W,T,T;MNEGW	T,W,W;A$1237862857,T;V	T,W,W;I	W<<2,f,W;A	g,G;A	g,F;Q	a6;a3:D	K,P;I$20,J,W;C	W,(M)(P);A$2,H;A$10,J;A	g,G;A$9444130,F;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn9927(SB)
A	m+0(FP),M
C	40(M),P;N	P,a5;A	g,E;a4:C	76a,H;C	H,80(M)
C E,r0+16(FP)
Y(Z)
a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:D	W,W;C(M)(W),W;D	W,W;C(M)(W),W;U	W,a7;C	F,96a;C	G,88a;Q	a9;a7:A	g,G;a8:U	G,a3;V$8,P,K;D	K,K;C	J,(M)(K);V$16,P,K;D	K,K;C(M)(K),K;V$4,P,W;D	W,W;C	K,(M)(W);V$12,P,K;D	K,K;C	H,(M)(K);I$24,H,K;D	K,K;C(M)(K),H;V$12,P,J;A$7709,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn9891(SB)
A	m+0(FP),K
C	40(K),M;N	M,a5;A	K,M;A$1,E;Q	a4;a9:D	W,f;C(M)(f),f;I$12,f,T;D	T,T;C(M)(T),T;j	aa;U	T,ae;I$4,f,T;D	T,T;C(M)(T),T;R	T,F;u	ag;AE$20,J;Q	ae;aa:R$1,T;j	ab;AE$20,J;Q	ae;ab:I$8,f,T;D	T,T;C(M)(T),T;R	T,G;u	ac;AE$20,J;Q	ae;ac:D	F,T;d(M)(T),T;I$4,f,X;D	X,X;C(M)(X),X;D	X,c;d(M)(c),c;R	T,c;u	ad;AE$20,J;Q	ae;ad:C	W,84a;C	f,100a;A	F,H;A	X,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),K
C	l1+12(FP),M
AE$20,M;U	E,af;A	F,E
C	l0+8(FP),H
A	M,J;C	88a,G;C	96a,F;C	76a,P;C	84a,W;A	K,M;C	108a,K;ae:I$8,W,W;D	W,W;C(M)(W),W;N	W,a9;A	g,G;Q	a8;af:A	F,E
C	l0+8(FP),H
A	M,J;C	76a,P;C	100a,f;A	K,M;C	108a,K;ag:D	f,W;C(M)(W),W;V$16,P,f;D	f,f;C	W,(M)(f);A$1,G;Q	a8;ah:O	Tdiv(SB);ai:A	X,F;aj:D	T,X;t(M)(X),X;I	F<<5,F,c;AD	c,X,X;I$1,T,T;I	f,J,c;I$20,c,c;R	T,c;AV	ai;AE$20,J;A	G,T;ak:D	W,c;I$12,W,W;D	W,W;C(M)(c),c;C(M)(W),W;N	W,al;C	T,104a;C	f,92a;C	c,124a;C	W,120a;C	X,80a;O Hp1(SB)
C	l1+12(FP),E
AE$20,E
A	m+0(FP),E
C	l0+8(FP),H
C	l1+12(FP),J
C	108a,K;A	128a,M;C	76a,P;C	120a,W;C	92a,f;C	104a,T;C	80a,X;C	124a,c;al:U	W,am;Av	W,X,k;Aq	W,X,k,X;I	X<<2,c,W;A	f,G;A	T,F;Q	a6;am:O	Tdiv(SB);AR$0

TEXT ·Fn10149(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,76a;V$32,K,G;C	G,80(E);V$8,K,M;D	M,M;A$2,P;A	P,(F)(M);A	·_consts+840(SB),P;d(F)(P),P;AM$0,P,a0;D	G,K;A$8690115,M;C	M,(F)(K);A$2,H;A$9565637,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),F
C	40(F),K;U	K,a8;Q	a1;a0:
C	J,l1+12(FP)
A	M,80a;I$28,H,M;D	M,M;C(F)(M),H;V$16,K,M;D	M,M;V$8,K,P;C	P,(F)(M);V$16,K,G;A$8784403,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a2;a1:
Y(Z)
a2:AE$1,E;u	a8;A	32(F),E;A	80a,H;C(E)(H),H;AU$31,H,a3;A	g,H;Q	a7;a3:A	·_consts+912(SB),J;C(E)(J),J;N	J,a4;A	g,H;Q	a7;a4:I$4,J,G;D	G,G;C(E)(G),G;R	H,G;AV	a5;A	g,H;Q	a7;a5:MVN	H,H;I	G,H,H;R	H,G;AV	a6;A	g,H;Q	a7;a6:I$12,J,G;D	G,G;C(E)(G),G;I$8,J,J;D	J,J;C(E)(J),J;AT	J,G,H,H;a7:U	H,a8;I$68,H,H;D	H,H;C(E)(H),H
C	l1+12(FP),J
I$8,J,G;D	G,G;A$4,K;C	K,(E)(G);D	J,J;A	H,(E)(J);a8:C	76a,E;C	E,80(F)
Y(Z)

TEXT ·Fn10206(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),H;C	H,76a;V$32,H,H;C	H,84a;C	H,80(E);A E,8a;O ·gcasmFwdFn9959(SB);A 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a0;A	32(H),F;A	·_consts+920(SB),K;A(F)(K),K;C	76a,M;V$16,M,P;D	P,P;V	K,E,K;V$16,M,G;UCVTFD	K,F0;AI	·gcf64_41cdcd6500000000(SB),F1;FDIVD	F1,F0,F0;AI	F0,(F)(P);A	H,E
C	l0+8(FP),H
A$9608831,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn9948(SB)
A	m+0(FP),E
C	40(E),F;N	F,a0;A	32(E),F;A	·_consts+928(SB),K;C(F)(K),K;I$8,K,K;D	K,K;C(F)(K),K;C	84a,G;D	G,M;C	K,(F)(M)
C	l0+8(FP),H
A$9603936,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn9948(SB)
A	m+0(FP),E
C	40(E),F;N	F,a0;A	32(E),F
C	l1+12(FP),K
I$28,K,K;D	K,K;AA(F)(K),M;R$2,M;Af	a1;A	K,104a;A	g,H;Q	a6;a0:
Y(Z)
a1:
C	l0+8(FP),K
I$4,K,M;D	M,M;A	M,104a;C(F)(M),P;U	P,a2;D	K,W;C(F)(W),W;U	W,a2;V$1,P,f;I$5,W,T;R	T,f;AB	a3;a2:I$1029,P,J;I$8,K,G;D	G,G;A	G,96a;C(F)(G),H;A E,8a;S(H,J),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	96a,K;C	E,(F)(K);A	104a,K;C(F)(K),M;I$1029,M,M;C	M,(F)(K)
C	l0+8(FP),K
D	K,M;C(F)(M),M;N	M,a4;D	E,M;t	g,(F)(M);A	g,M;Q	a4;a3:I$8,K,M;D	M,M;C(F)(M),M;A	E,G;A	M,E;A	W,M;a4:A	F,112a;I	M,E,H;A	G,E;A$9610951,J;A$5,G;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB)
C	l0+8(FP),F
I$8,F,K;D	K,K;A	112a,M;C(M)(K),K;D	F,F;C(M)(F),P;I	K,P,K;I$5,K,K;D	K,K;t	g,(M)(K);C(M)(F),K;I$5,K,K;C	K,(M)(F);C	76a,F
A	m+0(FP),K
C	F,80(K)
Y(Z)
a5:
A	m+0(FP),E
A	M,F;A	K,H;A	P,K;a6:C	H,80a
C	l0+8(FP),M
I$4,M,P;D	P,P;A	P,96a;C(F)(P),W;U	W,a7;D	M,f;C(F)(f),f;U	f,a7;V$1,W,T;I$2,f,X;R	X,T;AB	a9;a7:I$8,M,G;D	G,G;A	G,88a;C(F)(G),H;I$1026,W,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	88a,K;C	E,(F)(K);A	96a,K;C(F)(K),M;I$1026,M,M;C	M,(F)(K)
C	l0+8(FP),K
D	K,M;C(F)(M),M;U	M,a8;A	E,P;A	M,f;A	G,E;Q	aa;a8:D	E,M;t	g,(F)(M);A	E,P;A	g,f;A	G,E;Q	aa;a9:I$8,M,P;D	P,P;C(F)(P),P;aa:A	F,112a;I	f,P,H;A$9718109,J;A$2,G;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB)
C	l0+8(FP),F
I$8,F,K;D	K,K;A	112a,M;C(M)(K),K;D	F,P;C(M)(P),W;I	K,W,K;I$2,K,K;D	K,K;t	g,(M)(K);C(M)(P),K;I$2,K,K;C	K,(M)(P);C	80a,K;I$1,K,K;A	104a,P;AA(M)(P),W;AF$1,W,$15,W;R	K,W;AV	a5
A	m+0(FP),E
A	M,F;Q	a1

TEXT ·Fn10275(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),K;C	96(E),M;V	M,K,M;R$65536,M;AN	a0;O Hp0(SB);Q	a9;a0:
A	E,m+0(FP)
C	K,80a;A	32(E),M;V$16,K,F;C	F,80(E);I$28,H,P;D	P,P;C(M)(P),P;N	P,a1;I$36,H,P;D	P,P;C(M)(P),W;U	W,a4
C	H,l0+8(FP)
A	P,96a;D	F,P;C	J,(M)(P);V$12,K,P;D	P,P;C	G,(M)(P);V$4,K,H;A	g,J;A$9357742,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn13850(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),J
C	l0+8(FP),G
I$8,G,G;D	G,G;C	80a,F;V$4,F,F;D	F,F;A	F,88a;C(J)(F),H;C	H,84a;C(J)(G),J;C	J,76a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;A	96a,F;C(G)(F),G;q	56(J),(F,K);s	K,G;AB	a8;I	G<<4,F,F;q(F),(F,v);A	Ty2(SB),H;s	H,F;j	a7;A(v),F;C	76a,H;A	E,G;A	J,E;C	84a,J;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a2;A	32(E),J;A	88a,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),J
C	40(J),G;N	G,a2;A	J,E;C	80a,K;Q	a4;a1:I$8,H,F;D	F,F;q	56(E),(W,f);C(M)(F),H;s	f,P;AB	a6;I	P<<4,W,F;q(F),(F,v);A	Ty2(SB),M;s	M,F;j	a5;A(v),F;O(F)
A	m+0(FP),F
C	40(F),K;U	K,a3;a2:
Y(Z)
a3:A	F,E;C	80a,K;a4:C	K,80(E)
Y(Z)
a5:A	F,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	F,E;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn10285(SB),$144-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),M;U	F,a3;D	F,P;C(M)(P),W;A$28085400,f;R	f,W;u	a2;A	P,128a;I$8,J,W;D	W,W;A(M)(W),f;As	f,a0;A	W,120a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),M;A	120a,J;A(M)(J),f
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),K
A	128a,P;a0:q	·_consts+936(SB),(W,T);C(M)(W),W;C(M)(T),T;AO	T,f,T;I	T<<2,W,T;D	T,T;C(M)(T),T;AE$1,T;u	a1;I	W,T,T;I$24,T,X;D	X,X;C(M)(X),X;R	X,J;u	ag;C	W,92a;A	f,112a;Q	ah;a1:A	g,W;Q	af;a2:I$4,F,P;D	P,P;C(M)(P),M;U	M,a7;Q	a9;a3:I$8,J,P;D	P,P;A(M)(P),W;As	W,a4;A	P,128a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),M;A	128a,J;A(M)(J),W
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),K
a4:q	·_consts+936(SB),(P,f);C(M)(P),P;C(M)(f),f;AO	f,W,f;I	f<<2,P,f;D	f,f;C(M)(f),f;AE$1,f;u	a5;I	P,f,f;I$24,f,T;D	T,T;C(M)(T),T;R	T,J;u	aa;C	P,88a;A	W,104a;Q	ab;a5:A	g,P;a6:U	P,a7;D	P,F;C(M)(F),M;Q	a9;a7:A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn13554(SB);C 40a,E
A	m+0(FP),M
C	40(M),M;N	M,a8
C E,r0+32(FP)
Y(Z)
a8:A	g,E
C E,r0+32(FP)
Y(Z)
a9:V$16,H,H;A	M,J;A	K,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn10325(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a8;AE$1,E;A$28089048,H
C	l4+24(FP),J
z	EQ,H,J,E
C E,r0+32(FP)
Y(Z)
aa:A	f,P;Q	a6;ab:I$16,f,X;D	X,X;A(M)(X),X;s	X,W;j	ac;U	T,ac;I$16,T,X;D	X,X;C(M)(X),X;I$16,J,c;D	c,c;C(M)(c),c;R	X,c;j	ac;C	f,96a;I$20,T,H;I$20,J,J;A	X,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;U	E,ae;A	F,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	88a,P;A	104a,W;C	96a,f;A	K,M
C	l4+24(FP),K
ac:I$12,f,f;D	f,f;C(M)(f),f;AE$1,f;u	ad;I	P,f,f;I$24,f,T;D	T,T;C(M)(T),T;R	T,J;j	ab;Q	aa;ad:A	g,P;Q	a6;ae:A	F,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
A	K,M;C	96a,f
C	l4+24(FP),K
Q	aa;af:U	W,a7;D	W,W;C(M)(W),W;I$4,F,F;D	F,F;C	W,(M)(F);A$28085400,F;C	F,(M)(P);A	W,M;Q	a9;ag:A	T,W;Q	af;ah:I$16,T,c;D	c,c;A(M)(c),c;s	c,f;j	ai;U	X,ai;I$16,X,c;D	c,c;C(M)(c),c;I$16,J,k;D	k,k;C(M)(k),k;R	c,k;j	ai;C	T,100a;I$20,X,H;I$20,J,J;A	c,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;U	E,ak;A	F,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
A	128a,P;C	92a,W;A	112a,f;C	100a,T;A	K,M
C	l4+24(FP),K
ai:I$12,T,T;D	T,T;C(M)(T),T;AE$1,T;u	aj;I	W,T,T;I$24,T,X;D	X,X;C(M)(X),X;R	X,J;j	ah;Q	ag;aj:A	g,W;Q	af;ak:A	F,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
A	128a,P;A	K,M;C	100a,T
C	l4+24(FP),K
Q	ag

TEXT ·Fn10297(SB),$48-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),F;N	F,a7;I$16,H,E;D	E,E;C(G)(E),E;V$16,E,E;D	E,E;C(G)(E),E;U	E,a5;I$8,E,H;D	H,H;C(G)(H),H;R$2,H;j	a0;I$128,E,E;D	E,E;C(G)(E),E;R$0,E;AG	EQ,E;Q	a4;a0:R$4,H;j	a1;I$148,E,H;D	H,H;C(G)(H),H;R$0,H;AG	EQ,E;Q	a4;a1:I$20,E,E;D	E,E;C(G)(E),E;N	E,a2;A	g,E;Q	a4;a2:I$104,E,H;D	H,H;C(G)(H),H;R$1,H;u	a3;A	g,E;Q	a4;a3:I$100,E,E;D	E,E;C(G)(E),E;a4:R$1,E;u	a6;a5:I$8,J,E;D	E,E;A$2,H;C	H,(G)(E)
Y(Z)
a6:I$8,J,E;D	E,E;A$3,H;C	H,(G)(E)
Y(Z)
a7:
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;N	H,a8
Y(Z)
a8:
Y(Z)

TEXT ·Fn10372(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),G;U	G,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;N	H,a5
Y(Z)
a0:
C	H,l0+8(FP)
C	J,l1+12(FP)
A E,8a;O ·gcasmFwdFn11434(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a5;C	E,100a;A	32(H),K;D	E,M;A	g,(K)(M);A$7932,J;A	E,G;A	g,F;A	H,E;A$7931,H;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn15561(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a5;N	E,a1;A	K,E;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a5;Q	a4;a1:C	E,96a;A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn16081(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a5;U	E,a3;C	E,92a;A	32(J),M
C	l0+8(FP),P
I$16,P,P;D	P,P;C(M)(P),M;A	J,E
C	l1+12(FP),H
A	M,J;A	g,G;A	g,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn11548(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a5;U	E,a2;A	M,E;C	92a,H;A E,8a;C H,16a;O ·gcasmFwdFn16088(SB)
A	m+0(FP),J
C	40(J),J;N	J,a5
Y(Z)
a2:A	32(M),E
C	l1+12(FP),H
D	H,H;C(E)(H),H;V$4,H,J;D	J,J;C	100a,G;C	G,(E)(J);V$8,H,H;D	H,H;C	92a,J;C	J,(E)(H)
Y(Z)
a3:A	J,E;C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn15550(SB);C 24a,E
A	m+0(FP),E
C	40(E),J;N	J,a5;a4:A	g,H;A$8658443,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;U	F,a6;a5:
Y(Z)
a6:
Y(Z)

TEXT ·Fn10389(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),P;C	96(E),W;V	W,P,W;R$65536,W;AN	a0;O Hp0(SB);Q	ad;a0:
A	E,m+0(FP)
A	32(E),W;V$32,P,P;C	P,80(E);A	·_consts+952(SB),P;C(W)(P),P;U	P,a6;N	H,a1;A	g,P;Q	a3;a1:I$12,H,P;D	P,P;C(W)(P),P;N	P,a2;A	g,P;Q	a3;a2:I$100,P,P;D	P,P;C(W)(P),P;a3:N	P,a4;A$9724488,G;Q	a7;a4:I$132,P,P;D	P,P;C(W)(P),P;N	P,a5;A$9729172,G;Q	a7;a5:I$44,P,f;D	f,f;C(W)(f),K;I$32,P,P;A	J,G;A	g,F;A$8008,M;A	H,J;A	P,H;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn1863(SB)
A	m+0(FP),P
C	40(P),W;U	W,aa;Q	a8;a6:A$9774871,G;a7:q	·_consts+960(SB),(F,K);C(W)(K),K;q	56(E),(M,P);C(W)(F),F;s	P,K;AB	ac;I	K<<4,M,K;q(K),(K,v);A	Ty2(SB),M;s	M,K;j	ab
C	H,l0+8(FP)
C	J,l1+12(FP)
A(v),K;A	F,H;A	G,J;A	g,G;O(K)
A	m+0(FP),E
C	40(E),F;N	F,a8
C	l0+8(FP),H
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn1856(SB)
A	m+0(FP),G
C	40(G),F;U	F,a9;a8:
Y(Z)
a9:A	G,P;aa:C	80(P),E;I$32,E,E;C	E,80(P)
Y(Z)
ab:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn10391(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),P;C	96(E),W;V	W,P,W;R$65536,W;AN	a0;O Hp0(SB);Q	ad;a0:
A	E,m+0(FP)
A	32(E),W;V$32,P,P;C	P,80(E);A	·_consts+952(SB),P;C(W)(P),P;U	P,a6;N	H,a1;A	g,P;Q	a3;a1:I$12,H,P;D	P,P;C(W)(P),P;N	P,a2;A	g,P;Q	a3;a2:I$100,P,P;D	P,P;C(W)(P),P;a3:N	P,a4;A$9724488,G;Q	a7;a4:I$132,P,P;D	P,P;C(W)(P),P;N	P,a5;A$9729172,G;Q	a7;a5:I$44,P,f;D	f,f;C(W)(f),K;I$32,P,P;A	J,G;A$1,F;A$8008,M;A	H,J;A	P,H;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn1863(SB)
A	m+0(FP),P
C	40(P),W;U	W,aa;Q	a8;a6:A$9774871,G;a7:q	·_consts+960(SB),(F,K);C(W)(K),K;q	56(E),(M,P);C(W)(F),F;s	P,K;AB	ac;I	K<<4,M,K;q(K),(K,v);A	Ty2(SB),M;s	M,K;j	ab
C	H,l0+8(FP)
C	J,l1+12(FP)
A(v),K;A	F,H;A	G,J;A	g,G;O(K)
A	m+0(FP),E
C	40(E),F;N	F,a8
C	l0+8(FP),H
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn1856(SB)
A	m+0(FP),G
C	40(G),F;U	F,a9;a8:
Y(Z)
a9:A	G,P;aa:C	80(P),E;I$32,E,E;C	E,80(P)
Y(Z)
ab:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn10406(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),M;C	96(E),P;V	P,M,P;R$65536,P;AN	a0;O Hp0(SB);Q	ad;a0:
A	E,m+0(FP)
A	32(E),P;V$32,M,M;C	M,80(E);A	·_consts+952(SB),M;C(P)(M),M;U	M,a6;N	H,a1;A	g,M;Q	a3;a1:I$12,H,M;D	M,M;C(P)(M),M;N	M,a2;A	g,M;Q	a3;a2:I$100,M,M;D	M,M;C(P)(M),M;a3:N	M,a4;A$9724488,G;Q	a7;a4:I$132,M,M;D	M,M;C(P)(M),M;N	M,a5;A$9729172,G;Q	a7;a5:I$44,M,W;D	W,W;C(P)(W),F;I$32,M,M;A	J,G;A$8008,K;A	H,J;A	M,H;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn1866(SB)
A	m+0(FP),M
C	40(M),P;U	P,aa;Q	a8;a6:A$9774871,G;a7:q	·_consts+960(SB),(F,K);C(P)(K),K;q	56(E),(M,W);C(P)(F),F;s	W,K;AB	ac;I	K<<4,M,K;q(K),(K,v);A	Ty2(SB),M;s	M,K;j	ab
C	H,l0+8(FP)
C	J,l1+12(FP)
A(v),K;A	F,H;A	G,J;A	g,G;O(K)
A	m+0(FP),E
C	40(E),F;N	F,a8
C	l0+8(FP),H
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn1856(SB)
A	m+0(FP),G
C	40(G),F;U	F,a9;a8:
Y(Z)
a9:A	G,M;aa:C	80(M),E;I$32,E,E;C	E,80(M)
Y(Z)
ab:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn10425(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;C	80(E),M;C	M,68a;V$32,M,F;C	F,80(E);D	H,P;C(K)(P),P;D	P,W;C(K)(W),W;R$1,W;u	a2;R$6,W;u	a1;R$7,W;j	a0;I$4,P,P;D	P,P;C(K)(P),P;V$16,M,W;D	W,W;C	P,(K)(W);V$16,M,F;A	g,H;A$2,J;A$8623389,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),M;N	M,a4;Q	a3;a0:A	g,H;A$2,J;A$8647445,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),M;N	M,a4;Q	a3;a1:I$4,P,M;D	M,M;C(K)(M),M;D	F,P;C	M,(K)(P);A	g,H;A$2,J;A$8623407,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),M;N	M,a4;Q	a3;a2:A	g,H;A$2,J;A$8842862,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),M;N	M,a4;a3:C	68a,E;C	E,80(K)
Y(Z)
a4:
Y(Z)

TEXT ·Fn10462(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,68a;V$16,K,G;C	G,80(E);I$28,H,M;D	M,M;C(F)(M),H;D	G,M;V$4,K,K;C	K,(F)(M);A$8685424,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;u	a4;A	32(F),K;C	68a,M;V$4,M,M;D	M,M;C(K)(M),M;D	M,M;C(K)(M),H;A	·_consts+976(SB),M;C(K)(M),G;A	F,E;A$8399737,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13504(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;U	E,a4;A	32(F),H;D	E,J;C(H)(J),J;U	J,a2;I$72,E,J;D	J,J;A	·_consts+984(SB),G;d(H)(G),G;A(H)(J),J;AM$2,G,a0;q	·_consts+992(SB),(G,K);C(H)(G),G;C(H)(K),K;AO	J,K,K;I	K<<2,G,K;D	K,K;C(H)(K),K;AE$1,K;j	a8;A	g,J;Q	a6;a0:A	·_consts+1008(SB),G;D(H)(G),G;s	J,G;Ad	a1;A	·_consts+992(SB),G;C(H)(G),G;I	J<<4,G,J;I$8,J,G;D	G,G;d(H)(G),G;N	G,a6;a1:A	g,J;Q	a6;a2:A$2,E;Q	a5;a3:
Y(Z)
a4:C	68a,E;C	E,80(F)
Y(Z)
a5:
C	l1+12(FP),J
I$8,J,J;D	J,J;C	E,(H)(J);Q	a4;a6:N	J,a7;A$2,E;Q	a5;a7:I$40,E,J;D	J,J;A(H)(J),J
C	l1+12(FP),G
D	G,K;A	J,(H)(K);A$4,E;Q	a5;a8:I	G,K,K;I$16,K,M;D	M,M;A(H)(M),M;s	J,M;j	a9;I$24,K,M;D	M,M;C(H)(M),M;U	M,aa;a9:I$12,K,K;D	K,K;C(H)(K),K;AE$1,K;j	a8;A	g,J;Q	a6;aa:A	K,J;Q	a6

TEXT ·Fn10463(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,68a;V$16,K,G;C	G,80(E);I$28,H,M;D	M,M;C(F)(M),H;D	G,M;V$4,K,K;C	K,(F)(M);A$8685424,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;u	a4;A	32(F),K;C	68a,M;V$4,M,M;D	M,M;C(K)(M),M;D	M,M;C(K)(M),H;A	·_consts+976(SB),M;C(K)(M),G;A	F,E;A$8399737,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13504(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;U	E,a4;A	32(F),H;D	E,J;C(H)(J),J;U	J,a2;I$72,E,J;D	J,J;A	·_consts+984(SB),G;d(H)(G),G;A(H)(J),J;AM$2,G,a0;q	·_consts+992(SB),(G,K);C(H)(G),G;C(H)(K),K;AO	J,K,K;I	K<<2,G,K;D	K,K;C(H)(K),K;AE$1,K;j	a8;A	g,J;Q	a6;a0:A	·_consts+1008(SB),G;D(H)(G),G;s	J,G;Ad	a1;A	·_consts+992(SB),G;C(H)(G),G;I	J<<4,G,J;I$8,J,G;D	G,G;d(H)(G),G;N	G,a6;a1:A	g,J;Q	a6;a2:A$2,E;Q	a5;a3:
Y(Z)
a4:C	68a,E;C	E,80(F)
Y(Z)
a5:
C	l1+12(FP),J
I$8,J,J;D	J,J;C	E,(H)(J);Q	a4;a6:N	J,a7;A$2,E;Q	a5;a7:I$32,E,J;D	J,J;A(H)(J),J
C	l1+12(FP),G
D	G,K;A	J,(H)(K);A$4,E;Q	a5;a8:I	G,K,K;I$16,K,M;D	M,M;A(H)(M),M;s	J,M;j	a9;I$24,K,M;D	M,M;C(H)(M),M;U	M,aa;a9:I$12,K,K;D	K,K;C(H)(K),K;AE$1,K;j	a8;A	g,J;Q	a6;aa:A	K,J;Q	a6

TEXT ·Fn10530(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;A	·_consts+1016(SB),G;d(J)(G),J;C	J,68a;I$8,H,G;R$0,J;z	NE,G,H,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;C	68a,F;R$0,F;N	G,a5;U	F,a4;A	32(J),H;D	E,J
C	l0+8(FP),G
C	G,(H)(J);A	·_consts+1024(SB),J;d(H)(J),J;R$1,J;u	a0;R$0,F;Q	a4;a0:A	·_consts+1032(SB),J;C(H)(J),J;R$0,F;U	J,a4;D	J,K;C(H)(K),K;R$65,K;u	a2;I$528,J,M;D	M,M;A(H)(M),P;I$1,P,P;A	P,(H)(M);R$66,K;j	a1;R$0,F;Q	a4;a1:R$0,F;Q	a3;a2:R$0,F;a3:I$536,J,J;D	J,J;A(H)(J),F;D	G,G;I	F,G,G;A	G,(H)(J);a4:A$8,H;z	NE,H,g,H;R$0,E;z	NE,H,g,H;I	E,H,E
C E,r0+16(FP)
Y(Z)
a5:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1066(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),H;C	H,48a;V$64,H,H;C	H,52a;C	H,80(E);A E,8a;O ·gcasmFwdFn9005(SB)
A	m+0(FP),E
C	40(E),H;N	H,a0;A	32(E),G;C	48a,F;V$12,F,K;D	K,K;A$9067000,M;C	M,(G)(K);V$16,F,K;D	K,K;A$8467885,M;C	M,(G)(K);V$16,F,J;A$2,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),G;N	G,a0;A	32(E),G;C	48a,F;V$28,F,K;D	K,K;A$9439326,M;C	M,(G)(K);V$32,F,K;D	K,K;A$8466417,M;C	M,(G)(K);V$32,F,J;A$2,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),G;N	G,a0;A	32(E),G;C	48a,F;V$44,F,K;D	K,K;A$8544322,M;C	M,(G)(K);V$48,F,K;D	K,K;A$8466367,M;C	M,(G)(K);V$48,F,J;A$2,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),G;N	G,a0;A	32(E),G;C	48a,F;V$60,F,F;D	F,F;A$9364353,K;C	K,(G)(F);C	52a,J;D	J,F;A$8743735,K;C	K,(G)(F);A$2,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn9007(SB)
A	m+0(FP),E
C	40(E),G;N	G,a0;A E,8a;O ·gcasmFwdFn9008(SB)
A	m+0(FP),H
C	40(H),J;U	J,a1;a0:
Y(Z)
a1:C	48a,E;C	E,80(H)
Y(Z)

TEXT ·Fn10787(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	ae;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
A	32(E),F;V$32,G,G;C	G,80(E);I$20,H,G;D	G,G;A	G,32a;C(F)(G),K;U	K,a1;I$4,K,M;D	M,M;C(F)(M),M;I$28,M,M;D	M,M;C(F)(M),F;q	56(E),(M,P);s	P,F;AB	ad;I	F<<4,M,F;q(F),(F,v);A	Ty3(SB),M;s	M,F;j	ac;A(v),J;A	K,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),F;A	32a,G;C	g,(F)(G)
C	l0+8(FP),H
C	l1+12(FP),J
a1:I$8,H,K;D	K,K;I$116,H,M;D	M,M;C(F)(M),M;q	56(E),(P,W);C(F)(K),F;s	W,M;AB	ab;I	M<<4,P,K;q(K),(K,v);A	Ty4(SB),M;s	M,K;j	aa;A(v),G;A	F,J;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),F;A	32a,K;C	E,(F)(K);I$4,E,M;D	M,M;C(F)(M),M;I$20,M,M;D	M,M;C(F)(M),F;q	56(G),(M,P);s	P,F;AB	a9;I	F<<4,M,F;q(F),(F,v);A	Ty5(SB),H;s	H,F;j	a8;A(v),F;A	E,H
C	l1+12(FP),J
A	G,E
C	l0+8(FP),G
O(F)
A	m+0(FP),F
C	40(F),K;N	K,a2;R$1,E;j	a4;A	32(F),G;A	32a,K;C(G)(K),H;I$4,H,M;D	M,M;C(G)(M),M;I$28,M,M;D	M,M;C(G)(M),G;q	56(F),(M,P);s	P,G;AB	a7;I	G<<4,M,G;q(G),(E,v);A	Ty3(SB),G;s	G,E;j	a6;A(v),J;A	F,E;O(J)
A	m+0(FP),J
C	40(J),G;U	G,a3;a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:A	32(J),H;A	32a,G;C	g,(H)(G);A$1,E;Q	a5;a4:A	F,J;A	g,E;a5:C	80(J),H;I$32,H,H;C	H,80(J)
C E,r0+16(FP)
Y(Z)
a6:A	G,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);ae:Q	ae

TEXT ·Fn1097(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,64a;V$48,K,M;C	M,68a;C	M,80(E);I$28,H,M;D	M,M;C(F)(M),H;V$32,K,M;D	M,M;V$8,K,P;C	P,(F)(M);V$32,K,G;A$8805266,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;u	a5;A	32(F),K;C	64a,M;V$8,M,P;D	P,P;A(K)(P),P;A$78435229598420,W;V	W,P,W;A$78435229598419,f;Al	f,W;AB	a0;A	g,P;A	g,W;A	g,f;Q	a2;a0:AW$2,P,P;A$128179,W;I	W,P,f;A$-1897111711448462412,T;UMULH	T,f,f;Ak$17,f,T;A$146097,X;MSUB	T,P,X,P;I	W,P,P;AO$3,P,P;D	P,W;A$3010298776,X;Ag	X,W,W;A$21474836,X;V	W>>42,X,X;D	X,X;s	f>>17,X;AB	a1;A	g,P;A	g,W;A	g,f;Q	a2;a1:Ak$42,W,W;A$1461,f;Aq	f,P,W,P;A$100,f;AT	f,W,T,W;AF$2,P,$30,f;I	f<<2,f,f;I$2,f,T;UBFIZ$32,T,$16,X;w$65535,T,T;A$2891383213,c;Ag	c,T,T;V	T,X,X;I	X>>1,T,T;Ak$39,T,X;A$153,c;Aq	c,f,X,f;I$2,f,f;w$255,f,f;A$3435973837,X;Ag	X,f,f;Ak$34,f,f;I$1,f,f;R$1223,P;AG	HI,P;A$-9,X;A$3,c;z	HI,X,c,X;I	P,W,P;I	T>>39,X,W;A$4801,T;R	T,P;A$-4801,T;A$-4800,X;z	LT,T,X,T;I	P,T,P;a2:V$12,M,T;D	T,T;C	P,(K)(T);V$16,M,P;D	P,P;C	W,(K)(P);V$20,M,P;D	P,P;C	f,(K)(P);V$16,M,P;D	P,P;C(K)(P),P;C	68a,G;D	G,W;C	P,(K)(W);V$20,M,P;D	P,P;C(K)(P),P;V$44,M,W;D	W,W;C	P,(K)(W);V$12,M,P;D	P,P;C(K)(P),P;V$40,M,M;D	M,M;C	P,(K)(M);A	F,E;A	g,H;A$8821570,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13852(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:
Y(Z)
a4:A	32(F),H
C	l1+12(FP),J
I$8,J,G;D	G,G;A$262,K;C	K,(H)(G);D	J,J;C	E,(H)(J);a5:C	64a,E;C	E,80(F)
Y(Z)

TEXT ·Fn1099(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,64a;V$48,K,M;C	M,68a;C	M,80(E);I$28,H,M;D	M,M;C(F)(M),H;V$32,K,M;D	M,M;V$8,K,P;C	P,(F)(M);V$32,K,G;A$8805266,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;AE$1,E;u	a4;A	32(F),K;C	64a,M;V$8,M,P;D	P,P;A(K)(P),P;A$784368370350,W;V	W,P,W;A$784368370349,f;Al	f,W;Af	a0;AW$2,P,P;A$128331,W;I	W,P,f;A$7411525510792270225,T;UMULH	T,f,T;V	T,f,f;I	f>>1,T,f;Ak$10,f,T;A$1461,X;MSUB	T,P,X,P;I	W,P,P;Ak$2,P,W;I	W<<2,W,W;I$2,W,T;UBFIZ$32,T,$16,X;w$65535,T,T;A$2891383213,c;Ag	T,c,T;V	T,X,X;I	X>>1,T,T;Ak$39,T,X;A$153,c;Aq	c,W,X,W;I$2,W,W;w$255,W,W;A$3435973837,X;Ag	X,W,W;Ak$34,W,W;I$1,W,W;s$1223,P;AG	HI,P;A$-9,X;A$3,c;z	HI,X,c,X;I	f>>10,P,P;I	T>>39,X,f;A$4801,T;R	T,P;A$-4801,T;A$-4800,X;z	LO,T,X,T;I	P,T,P;Q	a1;a0:A	g,P;A	g,f;A	g,W;a1:V$12,M,T;D	T,T;C	P,(K)(T);V$16,M,P;D	P,P;C	f,(K)(P);V$20,M,P;D	P,P;C	W,(K)(P);V$16,M,P;D	P,P;C(K)(P),P;C	68a,G;D	G,W;C	P,(K)(W);V$20,M,P;D	P,P;C(K)(P),P;V$44,M,W;D	W,W;C	P,(K)(W);V$12,M,P;D	P,P;C(K)(P),P;V$40,M,M;D	M,M;C	P,(K)(M);A	F,E;A	g,H;A$8821570,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13852(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a3;a2:
Y(Z)
a3:A	32(F),H
C	l1+12(FP),J
I$8,J,G;D	G,G;A$262,K;C	K,(H)(G);D	J,J;C	E,(H)(J);a4:C	64a,E;C	E,80(F)
Y(Z)

TEXT ·Fn1104(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,64a;V$48,K,M;C	M,68a;C	M,80(E);I$28,H,M;D	M,M;C(F)(M),H;V$32,K,M;D	M,M;V$8,K,P;C	P,(F)(M);V$32,K,G;A$8805266,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;AE$1,E;u	a4;A	32(F),K;C	64a,M;V$8,M,P;D	P,P;A(K)(P),P;A$2380953,W;V	W,P,W;A$5113,f;Al	f,W;Af	a0;AW$2,P,P;I$823,P,W;w$65535,W,W;A$3010298776,f;Ag	f,W,W;Ak$42,W,W;A$1461,f;Aq	W,P,f,P;I$823,P,P;w$65535,P,f;AF$2,f,$30,T;w$65535,P,P;AF$2,f,$30,f;A$2290649225,X;Ag	X,P,P;Ak$38,P,P;Ag	X,f,f;Ak$36,f,f;AW$5,f,X;V	f<<1,X,f;V	f,T,f;I$1,f,f;I$1,P,P;Q	a1;a0:A	g,W;A	g,P;A	g,f;a1:V$12,M,T;D	T,T;C	W,(K)(T);V$16,M,W;D	W,W;C	P,(K)(W);V$20,M,P;D	P,P;C	f,(K)(P);V$16,M,P;D	P,P;C(K)(P),P;C	68a,G;D	G,W;C	P,(K)(W);V$20,M,P;D	P,P;C(K)(P),P;V$44,M,W;D	W,W;C	P,(K)(W);V$12,M,P;D	P,P;C(K)(P),P;V$40,M,M;D	M,M;C	P,(K)(M);A	F,E;A	g,H;A$8821570,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13852(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a3;a2:
Y(Z)
a3:A	32(F),H
C	l1+12(FP),J
I$8,J,G;D	G,G;A$262,K;C	K,(H)(G);D	J,J;C	E,(H)(J);a4:C	64a,E;C	E,80(F)
Y(Z)

TEXT ·Fn11080(SB),$144-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;Ah	a3;A	32(E),F;V$16,G,K;C	K,80(E);A	·_consts+1040(SB),K;C(F)(K),K;U	K,a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,84a;U	J,a1
C	J,l1+12(FP)
C	K,92a;D	H,M;d(F)(M),M;U	M,a0;I$1,H,P;V$1,J,W;A$9166596,f;Q	aj;a0:A$9166596,F;Q	ag;a1:A	g,F;Q	a6;a2:A	g,H;Q	a5;a3:O Hp0(SB);a4:AR$0;Q	a4;a5:C	G,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a6:N	F,a7;A	g,H;Q	a5;a7:q	56(E),(F,M);s	M,K;AB	af;I	K<<4,F,F;q(F),(F,v);A	Ty4(SB),K;s	K,F;j	ae;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;N	F,aa;N	E,a8;A	G,E;C	84a,G;A	g,H;Q	a5;a8:A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn11471(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,aa;A	32(J),G;C	84a,F;V$4,F,K;D	K,K;C	E,(G)(K);A	·_consts+1048(SB),M;C(G)(M),G;N	G,a9;A	F,G;A	E,H;A	J,E;Q	a5;a9:A	K,128a;C	G,88a;A	E,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),J
q	56(J),(G,F);C	88a,K;s	F,K;AB	ad;I	K<<4,G,M;q(M),(M,v);A	Ty6(SB),H;s	H,M;j	ac;A(v),M;C	84a,P;V$4,P,G;A$3,H;A	E,F;A	g,K;A	J,E
C	l0+8(FP),J
O(M)
A	m+0(FP),M
C	40(M),P;U	P,ab;aa:A	g,E
C E,r0+16(FP)
Y(Z)
ab:A	32(M),J;A	128a,F;C(J)(F),H;A	M,E;C	84a,G;Q	a5;ac:A	M,E;A	Ty1(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);af:O	Tbnd(SB);ag:A	g,M;ah:C	F,108a;A	M,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,120a
A	m+0(FP),E
A	32(E),J;C	108a,G;D	G,G;d(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	120a,J;V	E,J,F
A	m+0(FP),E
C	l0+8(FP),H
C	l1+12(FP),J
C	84a,G;C	92a,K;Q	a6;ai:I$1,P,P;V$1,W,W;aj:D	f,T;d(F)(T),T;U	T,an;U	W,am;R	T,M;u	ak;C	f,116a;C	T,96a;C	P,104a;C	M,112a;C	W,100a;A	M,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,124a
A	m+0(FP),E
C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	124a,J;R	J,E;j	al
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),H
C	l1+12(FP),J
C	84a,G;C	92a,K;C	104a,P;C	100a,W;C	116a,f;ak:D	P,M;d(F)(M),M;I$1,f,f;N	M,ai;A	f,F;Q	ag;al:
A	m+0(FP),E
C	112a,M;C	116a,F;Q	ah;am:A	f,F;Q	ah;an:A	f,F;Q	ah

TEXT ·Fn11108(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a0
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),J;I$20,H,G;D	G,G;C(J)(G),G;U	G,a1;I$8,H,F;D	F,F;I$16,H,K;D	K,K;C(J)(F),F;C	F,44a;C(J)(K),K;Q	a5;a0:
Y(Z)
a1:A E,8a;C H,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;A	32(E),J
C	l0+8(FP),H
I$56,H,G;D	G,G;d(J)(G),J;R$1,J;u	a2;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3;Q	a0;a2:A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
Y(Z)
a3:
Y(Z)
a4:AW$2,F,M;w$16,M,M;V	M,K,M;I$32,M,K;V$1,G,G;a5:I$8,K,M;D	M,M;d(J)(M),M;U	M,a7;C	K,52a;C	G,48a;D	K,M;I$56,H,P;D	P,P;d(J)(P),P;C(J)(M),J;R$1,P;j	a6;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),J
C	l0+8(FP),H
C	48a,G;C	44a,F;C	52a,K;Q	a7;a6:A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;A	32(E),J
C	l0+8(FP),H
C	48a,G;C	44a,F;C	52a,K;a7:R$1,G;j	a4;Q	a1

TEXT ·Fn11167(SB),$128-36
L
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),J
C l2+24(FP),G
C l3+28(FP),F
A	32(E),f;I$4,H,T;D	T,T;C(f)(T),T;I$8,T,X;D	X,X;d(f)(X),X;AM$5,X,a2;I$116,H,T;D	T,T;C(f)(T),T;U	T,a0;I$20,T,T;D	T,T;C(f)(T),f;Q	a1;a0:A	g,f;a1:A	g,H;A	f,J;A$8,G;A$2,F;A$1,K;A$6,M;A$8782214,P;A	g,W;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·gcasmFwdFn11192(SB)
A	m+0(FP),f
C	40(f),f;N	f,a5;A$-1,E
C E,r0+32(FP)
Y(Z)
a2:
C	F,l3+28(FP)
I$4,T,K;D	K,K;C(f)(K),H;AM$31,H,a4;A E,8a;C H,16a;A J,24a;C G,32a;O ·gcasmFwdFn14067(SB);A 40a,E;Al$1,E;u	a3
A	m+0(FP),H
A	32(H),H
C	l3+28(FP),J
D	J,J;A	E,(H)(J);A	g,E
C E,r0+32(FP)
Y(Z)
a3:A$-1,E
C E,r0+32(FP)
Y(Z)
a4:D	T,F;A	F,112a;C(f)(F),H;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37948(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;C	E,108a;A	32(F),J;A	112a,G;C(J)(G),H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37949(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a6;a5:A	g,E
C E,r0+32(FP)
Y(Z)
a6:A	32(J),H
C	l3+28(FP),J
D	J,J;C	E,G;A	G,(H)(J);C	108a,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn11174(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C	80(E),P;C	96(E),W;V	W,P,W;A	32(E),f;R$65536,W;AN	a0;O Hp0(SB);Q	af;a0:
A	E,m+0(FP)
V$32,P,P;C	P,80(E);AU$12,F,a1;A	·_consts+1056(SB),P;C(f)(P),P;I$16,P,P;D	P,P;C(f)(P),P;q	56(E),(W,f);s	f,P;AB	ae;I	P<<4,W,P;q(P),(P,v);A	Ty7(SB),H;s	H,P;j	ad;A(v),P;A$23672848,H;O(P)
A	m+0(FP),P
C	40(P),W;U	W,ac;Q	a8;a1:
C	G,l2+16(FP)
AM$10,F,a2
C	J,l1+12(FP)
A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn10881(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a8;N	E,aa;A	J,E
C	l1+12(FP),J
a2:C	80(E),M;C	M,92a;V$16,M,P;C	P,80(E);V$4,M,M;A	J,H;A	M,J;A$28254700,G;A$28254704,F;A$1,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn14097(SB);C 40a,E
A	m+0(FP),M
A	32(M),P;AE$1,E;j	a3;A	·_consts+1072(SB),K;A$44,W;C	W,(P)(K);A	g,E;Q	a6;a3:A	·_consts+1064(SB),F;C(P)(F),J;A	E,H;A$67117060,G;A	M,E;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37757(SB);C 32a,E;AE$1,E;j	a4;A	g,E;Q	a5;a4:C	E,96a;A	E,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn14072(SB);C 24a,E;N	E,a5
A	m+0(FP),E
C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn14042(SB);C 24a,E;A	g,E;a5:
A	m+0(FP),M
a6:C	92a,K;C	K,80(M);N	E,a7;A	M,J;Q	aa;a7:C	E,100a;A$23673068,H;A	E,J;A	g,G
C	l2+16(FP),F
A	M,E;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn11205(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a9;a8:A	g,E
C E,r0+32(FP)
Y(Z)
a9:N	E,ab;A	32(K),J;C	100a,G;D	G,F;C(J)(F),F;C	F,88a;I$16,G,G;D	G,G;C(J)(G),H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),J;C	100a,G;I$32,G,G;D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	88a,H;A E,8a;C H,16a;O ·gcasmFwdFn14042(SB);C 24a,E
A	m+0(FP),J
aa:A	J,K;A	g,E;ab:A	K,P;ac:C	80(P),H;I$32,H,H;C	H,80(P)
C E,r0+32(FP)
Y(Z)
ad:A	P,E;A	Ty1(SB),J;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn11175(SB),$160-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;C	80(E),M;C	M,148a;V$272,M,P;C	P,124a;C	P,80(E);D	J,W;d(K)(W),W;U	W,a0;I$1,J,f;A$9439286,T;A$6,X;Q	ac;a0:A$9439286,K;a1:A	g,W;a2:C	K,120a;A	W,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,140a
A	m+0(FP),E
A	32(E),J;C	120a,G;D	G,G;d(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	140a,J;R	J,E;A$7,J;z	EQ,J,g,J
C	l1+12(FP),G
I	G,J,H;C	H,104a
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn10881(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a8;U	E,a3;A	g,E;Q	aa;a3:C	80(J),M;C	M,136a;V$16,M,P;C	P,80(J);V$4,M,M;A	J,E;C	104a,H;A	M,J;A$28254700,G;A$28254704,F;A$1,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn14097(SB);C 40a,E
A	m+0(FP),M
A	32(M),P;AE$1,E;j	a4;A	·_consts+1072(SB),F;A$44,K;C	K,(P)(F);A$-1,E;Q	a5;a4:A	·_consts+1064(SB),G;C(P)(G),J;A	E,H;A	M,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn37760(SB);C 24a,E
A	m+0(FP),G
A	32(G),P;A	G,M;a5:C	136a,F;C	F,80(M);AE$1,E;j	a7
C	l2+16(FP),E
AM$3,E,a6;A	M,J;A	g,E;Q	aa;a6:A	·_consts+1072(SB),F;C(P)(F),H;C	148a,F;V$256,F,J;A	M,E;A$256,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn10949(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a8;A	32(F),f;C	124a,W;D	W,T;C	E,(f)(T);A	F,E
C	l0+8(FP),H
C	l3+20(FP),J
C	l2+16(FP),G
A$2,F;A$1,K;A$24,M;A$8635152,P;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·gcasmFwdFn11192(SB)
A	m+0(FP),f
C	40(f),T;N	T,a8;A	f,J;A	g,E;Q	aa;a7:A	M,E;A$1,H;A	g,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn8856(SB)
A	m+0(FP),F
C	40(F),K;U	K,a9;a8:A	g,E
C E,r0+24(FP)
Y(Z)
a9:A	F,J;A$1,E;aa:C	148a,H;C	H,80(J)
C E,r0+24(FP)
Y(Z)
ab:I$1,f,f;V$1,X,X;ac:D	T,c;d(K)(c),c;U	c,ag;U	X,af;R	c,W;u	ad;C	T,132a;C	c,108a;C	f,116a;C	W,128a;C	X,112a;A	W,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,144a
A	m+0(FP),E
C	108a,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	144a,J;R	J,E;j	ae
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	148a,M;C	124a,P;C	116a,f;C	132a,T;C	112a,X;ad:D	f,W;d(K)(W),W;I$1,T,T;N	W,ab;A	T,K;Q	a1;ae:
A	m+0(FP),E
C	128a,W;C	132a,K;Q	a2;af:A	T,K;Q	a2;ag:A	T,K;Q	a2

TEXT ·Fn11479(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;C	80(E),M;C	M,68a;V$16,M,P;C	P,80(E);A	·_consts+928(SB),W;C(K)(W),W;I$172,W,W;D	W,W;UMULL	J,G,f;D	F,T;I	f,T,f;d(K)(W),T;t	T,67a;A$1,X;t	X,(K)(W);A$4294967296,W;s	W,f;Af	a0;V$8,M,W;D	W,W;C	F,(K)(W);V$12,M,F;D	F,F;C	G,(K)(F);D	P,F;C	J,(K)(F);A$1,H;A$9513995,J;A	P,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11410(SB)
A	m+0(FP),F
C	40(F),K;N	K,a1;A	32(F),H;A	g,E;Q	a3;a0:A	f,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11463(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a2;a1:A	g,E
C E,r0+24(FP)
Y(Z)
a2:A	32(G),H;A	G,F;a3:A	·_consts+928(SB),J;C(H)(J),J;I$172,J,J;D	J,J;d	67a,G;t	G,(H)(J);C	68a,H;C	H,80(F)
C E,r0+24(FP)
Y(Z)

TEXT ·Fn11492(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	F,72a;V$16,F,G;UMULL	J,H,K;A	32(E),M;C	G,80(E);Ak$32,K,P;Am	P,a0;A	·_consts+928(SB),K;C(M)(K),K;I$172,K,K;D	K,K;d(M)(K),K;D	G,P;C	H,(M)(P);V$12,F,P;D	P,P;C	J,(M)(P);V$8,F,F;D	F,F;C	g,(M)(F);A	K,H;A$9513995,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11410(SB)
A	m+0(FP),F
C	40(F),K;N	K,a4;A	g,E;Q	a2;a0:A	K,80a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;R$0,E;A	80a,G;z	EQ,G,g,J;N	J,a3;N	G,a1
A	m+0(FP),F
Q	a2;a1:C	E,76a;A	E,H;A	g,J
A	m+0(FP),E
A E,8a;S(H,J),16a;C G,24a;O Hp55(SB)
A	m+0(FP),F
C	76a,E;a2:C	72a,H;C	H,80(F)
C E,r0+16(FP)
Y(Z)
a3:
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn11422(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4;O Hp0(SB);Q	a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:Q	a5

TEXT ·Fn11550(SB),$112-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A l3+24(FP),F
A	32(E),K;C	80(E),M;C	M,100a;V$32,M,P;C	P,80(E);V$16,M,P;D	P,P;A$4,W;C	W,(K)(P);V$24,M,P;D	P,P;A	F,(K)(P);D	H,P;D	J,W;t(K)(W),f;C(K)(P),H;R$57,f;AQ	a3;R$47,f;AQ	a0;R$45,f;j	a3;I$1,J,P;D	P,P;d(K)(P),P;V$58,P,P;w$255,P,P;R$246,P;Af	a3;a0:d(K)(W),P;R$45,P;AG	EQ,f;I	f,J,T;D	T,X;t(K)(X),X;R$1,G;AG	HI,c;s$48,X;AG	EQ,k;AY	k,c;j	a2;V	f,G,c;R$19,c;AQ	a1;R$45,P;A$2,P;A$1,c;z	EQ,P,c,P;V$8,M,c;V$48,X,X;D	c,c;A	X,(K)(c);R	P,G;u	a7;MVN	f,P;I	G,P,P;I$1,T,f;Q	ac;a1:A	g,F;Q	a6;a2:A	g,F;Q	a6;a3:V$24,M,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn13293(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a5;a4:C	100a,E;C	E,80(K)
Y(Z)
a5:
Y(Z)
a6:U	F,a3;V$8,M,F;D	F,F;A(K)(F),J;V$24,M,G;A E,8a;C H,16a;A J,24a;C G,32a;O ·gcasmFwdFn13303(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;A	F,K;Q	a4;a7:d(K)(W),P;R$45,P;j	a9;s$1,X;BPL	a8;A	g,F;Q	a6;a8:A	g,P;V	X,P,P;A	P,(K)(c);Q	aa;a9:AU$63,X,aa;A	g,F;Q	a6;aa:A$1,F;Q	a6;ab:V$1,P,P;I$1,f,f;A	T,X;ac:D	f,T;d(K)(T),T;V$48,T,T;w$255,T,k;R$9,k;AV	ad;I	X,X,X;I	X<<2,X,X;w$255,T,T;I	X,T,T;A	T,(K)(c);R$1,P;j	ab;A	T,X;Q	a7;ad:A	g,F;Q	a6

TEXT ·Fn11552(SB),$112-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;C	80(E),M;C	M,100a;V$32,M,P;C	P,80(E);V$16,M,P;D	P,P;D	H,W;D	J,f;R$0,F;A$3,T;A$2,X;z	NE,T,X,T;C	T,(K)(P);t(K)(f),P;C(K)(W),H;R$57,P;AQ	a3;R$47,P;AQ	a0;R$45,P;j	a3;I$1,J,P;D	P,P;d(K)(P),P;V$58,P,P;w$255,P,P;R$246,P;Af	a3;a0:d(K)(f),P;R$45,P;AG	EQ,W;I	W,J,T;D	T,c;t(K)(c),c;R$1,G;AG	HI,k;s$48,c;AG	EQ,n;AY	n,k;j	a2;V	W,G,k;R$19,k;AQ	a1;R$45,P;A$1,P;z	EQ,X,P,P;V$8,M,X;V$48,c,c;D	X,X;A	c,(K)(X);R	P,G;u	a7;MVN	W,P;I	G,P,P;I$1,T,W;Q	ac;a1:A	g,F;Q	a6;a2:A	g,F;Q	a6;a3:V$24,M,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn13293(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a5;a4:C	100a,E;C	E,80(K)
Y(Z)
a5:
Y(Z)
a6:U	F,a3;V$8,M,F;D	F,F;A(K)(F),J;V$24,M,G;A E,8a;C H,16a;A J,24a;C G,32a;O ·gcasmFwdFn13303(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;A	F,K;Q	a4;a7:d(K)(f),P;R$45,P;j	a9;s$1,c;BPL	a8;A	g,F;Q	a6;a8:A	g,P;V	c,P,P;A	P,(K)(X);Q	aa;a9:AU$63,c,aa;A	g,F;Q	a6;aa:A$1,F;Q	a6;ab:V$1,P,P;I$1,W,W;A	T,c;ac:D	W,T;d(K)(T),T;V$48,T,T;w$255,T,k;R$9,k;AV	ad;I	c,c,c;I	c<<2,c,c;w$255,T,T;I	c,T,T;A	T,(K)(X);R$1,P;j	ab;A	T,c;Q	a7;ad:A	g,F;Q	a6

TEXT ·Fn11553(SB),$112-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
AI l3+24(FP),F0
A	32(E),K;C	80(E),M;C	M,100a;V$32,M,P;C	P,80(E);V$16,M,P;D	P,P;A$5,W;C	W,(K)(P);V$24,M,P;D	P,P;AI	F0,(K)(P);D	H,P;D	J,W;t(K)(W),f;C(K)(P),H;R$57,f;AQ	a3;R$47,f;AQ	a0;R$45,f;j	a3;I$1,J,P;D	P,P;d(K)(P),P;V$58,P,P;w$255,P,P;R$246,P;Af	a3;a0:d(K)(W),P;R$45,P;AG	EQ,f;I	f,J,T;D	T,X;t(K)(X),X;R$1,G;AG	HI,c;s$48,X;AG	EQ,k;AY	k,c;j	a2;V	f,G,c;R$19,c;AQ	a1;R$45,P;A$2,P;A$1,c;z	EQ,P,c,P;V$8,M,c;V$48,X,X;D	c,c;A	X,(K)(c);R	P,G;u	a7;MVN	f,P;I	G,P,P;I$1,T,f;Q	ac;a1:A	g,F;Q	a6;a2:A	g,F;Q	a6;a3:V$24,M,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn13293(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a5;a4:C	100a,E;C	E,80(K)
Y(Z)
a5:
Y(Z)
a6:U	F,a3;V$8,M,F;D	F,F;A(K)(F),J;V$24,M,G;A E,8a;C H,16a;A J,24a;C G,32a;O ·gcasmFwdFn13303(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;A	F,K;Q	a4;a7:d(K)(W),P;R$45,P;j	a9;s$1,X;BPL	a8;A	g,F;Q	a6;a8:A	g,P;V	X,P,P;A	P,(K)(c);Q	aa;a9:AU$63,X,aa;A	g,F;Q	a6;aa:A$1,F;Q	a6;ab:V$1,P,P;I$1,f,f;A	T,X;ac:D	f,T;d(K)(T),T;V$48,T,T;w$255,T,k;R$9,k;AV	ad;I	X,X,X;I	X<<2,X,X;w$255,T,T;I	X,T,T;A	T,(K)(c);R$1,P;j	ab;A	T,X;Q	a7;ad:A	g,F;Q	a6

TEXT ·Fn11747(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,72a;V$16,K,G;C	G,80(E);V$4,K,M;D	M,M;A	M,80a;C	g,(F)(M);I$28,H,M;D	M,M;C(F)(M),H;D	G,M;V$4,K,K;C	K,(F)(M);A$9324597,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;AE$1,E;u	a3;A	F,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a2;A	32(H),K
C	l1+12(FP),F
I$8,F,M;D	M,M;A$775,P;C	P,(K)(M);D	F,M;C	E,(K)(M);A	80a,M;C(K)(M),P;I$17,P,W;D	W,W;d(K)(W),W;AM$4,W,a0;A	H,E;A	P,H;A E,8a;C H,16a;O ·gcasmFwdFn11543(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a2;N	E,a1;A	32(J),K;A	J,H
C	l1+12(FP),F
A	80a,M;a0:A	·_consts+952(SB),P;C(K)(P),P;N	P,a6;Q	a4;a1:A	J,F;Q	a3;a2:
Y(Z)
a3:C	72a,E;C	E,80(F)
Y(Z)
a4:A	g,E;a5:C	E,76a;C(K)(M),J;A	g,G;A	E,K;A	H,E;A	K,H;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn11748(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K;A	80a,M;C(K)(M),J;C	76a,H;A$1,G
C	l1+12(FP),F
A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn11748(SB)
A	m+0(FP),K
C	40(K),M;N	M,a2;A	K,F;Q	a3;a6:I$12,P,W;D	W,W;C(K)(W),W;U	W,a7;I$12,W,f;D	f,f;D	W,W;d(K)(W),W;C(K)(f),f;R$1,W;j	a9;N	f,a8;a7:I$32,P,P;D	P,P;C(K)(P),P;N	P,a6;Q	a4;a8:A	f,E;Q	a5;a9:A	f,E;Q	a5

TEXT ·Fn11967(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),M;C	80(E),P;C	P,64a;V$16,P,W;C	W,80(E);V$4,P,P;D	P,P;C	K,(M)(P);A	g,H;A	F,J;A	K,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13851(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;C	E,68a;A	32(F),K;A	·_consts+1080(SB),M;d(K)(M),M;R$1,M;j	a0
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
A	E,K;A	F,E;A	K,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn13613(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K;C	68a,E
A	m+0(FP),F
a0:A	·_consts+1088(SB),M;C(K)(M),K;q	56(F),(M,P);s	P,K;AB	a6;I	K<<4,M,K;q(K),(K,v);A	Ty8(SB),H;s	H,K;j	a5;A(v),K
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
A	E,M;A	F,E;A	M,F;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),J;C	68a,H;I$4,H,G;D	G,G;C(J)(G),G;AM$6,G,a4;D	H,F;C(J)(F),K;V$1,K,M;C	M,(J)(F);R$1,K;j	a4;AU$7,G,a1;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
Q	a4;a1:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),J
C	40(J),G;U	G,a3;a2:
Y(Z)
a3:A	J,E;a4:C	64a,H;C	H,80(E)
Y(Z)
a5:A	K,E;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);AR$0

TEXT ·Fn12015(SB),$16-12
L
A m+0(FP),E
A	32(E),H;A	·_consts+1096(SB),J;C(H)(J),J;N	J,a0;A	·_consts+952(SB),J;C(H)(J),J;N	J,a1;A	g,J;a0:A	J,E
C E,r0+8(FP)
Y(Z)
a1:I$12,J,G;D	G,G;C(H)(G),G;U	G,a2;D	G,F;d(H)(F),F;R$1,F;j	a3;a2:I$32,J,J;D	J,J;C(H)(J),J;N	J,a1;Q	a4;a3:I$104,G,G;D	G,G;C(H)(G),J;Q	a0;a4:A	g,J;Q	a0

TEXT ·Fn12048(SB),$80-40
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
A	32(E),f;C	80(E),T;V$16,T,X;C	X,80(E);I$8,H,X;D	X,X;C(f)(X),X;D	F,F;I$20,X,X;C	X,(f)(F);I$12,H,F;D	F,F;C(f)(F),X;U	X,a0;D	K,K;A$9362338,X;C	X,(f)(K);C(f)(F),K;I$4,K,K;D	K,K;C(f)(K),K;I$20,K,K;Q	a1;a0:D	K,X;A$9844351,K;C	K,(f)(X);a1:
A	E,m+0(FP)
C	T,68a;D	M,G;C	K,(f)(G);C(f)(F),G;I$4,J,F;D	F,F;A(f)(F),F;V$8,T,K;D	K,K;A	F,(f)(K);V$8,T,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11832(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,al;A	32(G),H
C	l6+32(FP),J
D	J,J;C	E,(H)(J)
C	l2+16(FP),E
U	E,aj;I$8,E,J;D	J,J;d(H)(J),J;R$10,J;j	a2;D	E,E;C(H)(E),E;I$16,E,F;D	F,F;d(H)(F),J;I$8,E,E;a2:w$255,J,J;V$2,J,J;C	J,J;s$17,J;AV	ai;A$·Fn12048_jt304(SB),F;D J,AP;A(F)(AP<<3),AP;Q(AP);AK$0xD28C11BB;AK$0xF2A3319B;AK$0xF2DE5FFB;Q a3;AK$0xD2894D5B;AK$0xF2A3313B;AK$0xF2CDDFFB;Q a4;AK$0xD28688FB;AK$0xF2A330DB;AK$0xF2DD5FFB;Q a5;AK$0xD281381B;AK$0xF2A3307B;AK$0xF2CB5FFB;Q a6;AK$0xD29C303B;AK$0xF2A3301B;AK$0xF2CC5FFB;Q a7;AK$0xD28804FB;AK$0xF2A3353B;AK$0xF2DDDFFB;Q a8;AK$0xD284671B;AK$0xF2A334DB;AK$0xF2CCDFFB;Q a9;AK$0xD28F41FB;AK$0xF2A143DB;AK$0xF2CCBFFB;Q aa;AK$0xD29EF0BB;AK$0xF2A1419B;AK$0xF2DCBFFB;Q af;AK$0xD28C0DDB;AK$0xF2A142BB;AK$0xF2DE3FFB;Q ab;AK$0xD28A92BB;AK$0xF2A1431B;AK$0xF2CC3FFB;Q ac;AK$0xD280021B;AK$0xF2A1421B;AK$0xF2CC3FFB;Q ad;AK$0xD29B52DB;AK$0xF2A1413B;AK$0xF2CBBFFB;Q ae;AK$0xD29E513B;AK$0xF2A1E11B;AK$0xF2C11FFB;Q ag;AK$0xD29B8CDB;AK$0xF2A1E0BB;AK$0xF2D09FFB;Q ah;a3:A$8905609,E;Q	ak;a4:A$8879606,E;Q	ak;a5:A$8482294,E;Q	ak;a6:A$8524692,E;Q	ak;a7:A$8850815,E;Q	ak;a8:A$8423666,E;Q	ak;a9:D	E,E;C(H)(E),E;I$16,E,E;D	E,E;C(H)(E),E;I$4,E,E;D	E,E;C(H)(E),E;I$20,E,E;Q	ak;aa:A$8987399,E;Q	ak;ab:A$8952984,E;Q	ak;ac:A$8952703,E;Q	ak;ad:A$9017202,E;Q	ak;ae:A$9023364,E;Q	ak;af:O Hp0(SB);Q	am;ag:A$8787396,E;Q	ak;ah:A$8524527,E;Q	ak;ai:A$8793884,E;Q	ak;aj:A$8926596,E;ak:
C	l7+36(FP),J
D	J,J;C	E,(H)(J);C	68a,E;C	E,80(G)
Y(Z)
al:
Y(Z)
am:Q	am

TEXT ·Fn12141(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),K;I$8,J,M;D	M,M;C(K)(M),M;I$4,J,P;D	P,P;C(K)(P),G;I$8,G,P;D	P,P;C(K)(P),P;I	H,M,F;R$4,P;j	a0;I$8,F,M;D	M,M;C(K)(M),M;R$4,M;u	a1;a0:A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn12140(SB);C 32a,E
A	m+0(FP),K
C	40(K),K;N	K,a3
C E,r0+16(FP)
Y(Z)
a1:I$12,J,M;D	M,M;D	F,F;A(K)(F),F;I$1,F,P;C(K)(M),M;s$1,P;AV	a5;R$1,P;u	a2;A	g,G;Q	a7;a2:A E,8a;S(H,J),16a;O ·gcasmFwdFn12142(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;U	G,a4;a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:
C E,r0+16(FP)
Y(Z)
a5:D	G,G;A(K)(G),G;Al$1,F;j	a6;A	g,G;Q	a7;a6:REM	F,G,G;a7:I	H,M,H;I$8,H,F;D	F,F;A$4,M;C	M,(K)(F);D	H,H;A	G,(K)(H);I$28,J,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12143(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),K;I$8,J,M;D	M,M;I$4,J,P;D	P,P;C(K)(P),P;I	H,P,G;I$8,G,P;D	P,P;C(K)(P),P;C(K)(M),F;R$4,P;j	a0;I$8,F,M;D	M,M;C(K)(M),M;R$4,M;u	a1;a0:A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn12140(SB);C 32a,E
A	m+0(FP),K
C	40(K),K;N	K,a3
C E,r0+16(FP)
Y(Z)
a1:I$12,J,M;D	M,M;D	F,F;A(K)(F),F;I$1,F,P;C(K)(M),M;s$1,P;AV	a5;R$1,P;u	a2;A	g,G;Q	a7;a2:A E,8a;S(H,J),16a;O ·gcasmFwdFn12142(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;U	G,a4;a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:
C E,r0+16(FP)
Y(Z)
a5:D	G,G;A(K)(G),G;Al$1,F;j	a6;A	g,G;Q	a7;a6:REM	F,G,G;a7:I	H,M,H;I$8,H,F;D	F,F;A$4,M;C	M,(K)(F);D	H,H;A	G,(K)(H);I$28,J,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12380(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),M;D	H,P;C	J,(M)(P);I$4,J,W;D	W,W;C(M)(W),f;I	H,f,f;I$8,f,T;D	T,T;d(M)(T),T;R$12,T;j	a0;D	f,T;C(M)(T),f;a0:A	P,80a;A	W,72a;I$8,J,T;D	T,T;I$32,J,X;D	X,X;C(M)(X),X;I	H,X,G;I$8,G,X;D	X,X;d(M)(X),c;C(M)(T),T;N	c,a1;A$1,c;C	c,(M)(X);a1:
A	E,m+0(FP)
C	H,l0+8(FP)
A	J,F;A	H,K;A	f,H;A	T,J;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn12379(SB)
A	m+0(FP),E
C	40(E),M;N	M,a2;A	32(E),J;A	72a,G;C(J)(G),G
C	l0+8(FP),F
I	F,G,G;I$9,G,F;D	F,F;d(J)(F),F;U	F,a4;D	G,G;C(J)(G),F;D	F,F;C(J)(F),K;V$1,K,M;C	M,(J)(F);R$1,K;j	a4;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),J
C	40(J),G;U	G,a3;a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:A	32(J),J;a4:A	80a,H;C(J)(H),H;I$56,H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12392(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),M;D	H,P;A	P,80a;C	J,(M)(P);I$8,J,W;D	W,W;C(M)(W),W;I	H,W,f;I$8,f,T;D	T,T;d(M)(T),T;N	T,a0
C	J,l1+12(FP)
A	H,J;A	W,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn12090(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),M
C	l0+8(FP),H
C	l1+12(FP),J
A	80a,P;A$28089048,f;a0:I$32,J,W;D	W,W;A	W,72a;C(M)(W),T;I	H,T,T;I$8,T,X;D	X,X;d(M)(X),X;R$12,X;j	a1;D	T,X;C(M)(X),T;a1:I$16,H,M;A	T,G;A	J,F;A	H,K;A	M,H;A	f,J;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn12390(SB)
A	m+0(FP),E
C	40(E),M;N	M,a2;A	32(E),J;A	72a,G;C(J)(G),G
C	l0+8(FP),F
I	F,G,G;I$9,G,F;D	F,F;d(J)(F),F;U	F,a4;D	G,G;C(J)(G),F;D	F,F;C(J)(F),K;V$1,K,M;C	M,(J)(F);R$1,K;j	a4;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),J
C	40(J),G;U	G,a3;a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:A	32(J),J;a4:A	80a,H;C(J)(H),H;I$56,H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12463(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$4,J,F;D	F,F;C(G)(F),F;I$8,J,K;D	K,K;C(G)(K),K;I	H,K,K;I$8,K,M;D	M,M;d(G)(M),P;I	H,F,F;R$6,P;j	a1;D	K,H;C(G)(H),H;I$4,H,K;D	K,K;d(G)(K),K;AM$6,K,a0;D	H,K;C(G)(K),M;I$1,M,M;C	M,(G)(K);a0:I$16,J,K;D	K,K;C(G)(K),K;I	K<<2,F,F;D	F,F;C	H,(G)(F);Q	a3;a1:
A	E,m+0(FP)
C	J,l1+12(FP)
C	F,56a;D	H,P;A	P,64a;C	J,(G)(P);d(G)(M),G;N	G,a2;C	K,60a;A E,8a;C H,16a;O ·gcasmFwdFn12086(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;C	60a,K;a2:A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn13655(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a4;A	32(J),H
C	l1+12(FP),G
I$16,G,G;D	G,G;C(H)(G),G;C	56a,F;I	G<<2,F,G;D	G,G;C	E,(H)(G);A	64a,G;C(H)(G),J;a3:I$28,J,E
C E,r0+16(FP)
Y(Z)
a4:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12738(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;D	H,K;A	K,64a;C	J,(F)(K);I$4,J,M;D	M,M;C(F)(M),M;I	M,H,M;I$8,M,P;D	P,P;d(F)(P),P;R$8,P;u	a4;R$10,P;j	a0;D	M,M;C(F)(M),M;I$16,M,P;D	P,P;d(F)(P),P;R$8,P;u	a3;a0:N	P,a1;A E,8a;C H,16a;O ·gcasmFwdFn12084(SB)
A	m+0(FP),E
C	40(E),J;N	J,a6;A	32(E),F;A	·_consts+544(SB),K;C(F)(K),K;N	K,a2;a1:A	g,H;A$8542591,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a6;A	32(F),F;a2:A	64a,H;C(F)(H),E
C E,r0+16(FP)
Y(Z)
a3:I$8,M,M;a4:I$9,M,J;D	J,J;d(F)(J),J;U	J,a5;D	M,J;C(F)(J),J;D	J,J;C(F)(J),G;I$1,G,G;C	G,(F)(J);a5:A	M,H;A E,8a;C H,16a;O ·gcasmFwdFn11994(SB)
A	m+0(FP),J
C	40(J),G;U	G,a7;a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A	32(J),H;A	64a,J;C(H)(J),E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12931(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;D	H,F;C	J,(G)(F);I$8,H,K;D	K,K;C(G)(K),K;I$204,K,M;D	M,M;d(G)(M),G;AU$1,G,a0;A E,8a;S(H,J),16a;O ·gcasmFwdFn12917(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;N	G,a1
C E,r0+16(FP)
Y(Z)
a0:
C	H,l0+8(FP)
C	J,l1+12(FP)
A	F,64a;C	K,60a;I$56,K,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1;C	60a,J;I$72,J,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),J
C	40(J),G;U	G,a2;a1:A	g,E
C E,r0+16(FP)
Y(Z)
a2:A	32(J),H;C	60a,J;I$80,J,G;D	G,G;A$4,F;C	F,(H)(G);I$64,J,G;D	G,G;A$1,E;C	E,(H)(G);I$112,J,G;D	G,G;A(H)(G),F;I$1,F,F;I$72,J,K;D	K,K;A	F,(H)(K);A	F,(H)(G)
C	l1+12(FP),G
I$27,G,F;D	F,F;d(H)(F),F;U	F,a3;I$12,G,F;D	F,F;C(H)(F),F
C	l0+8(FP),K
I	F,K,F;I$104,J,J;D	J,J;C	F,(H)(J);I$8,F,J;D	J,J;C	E,(H)(J);Q	a4;a3:I$104,J,J;D	J,J;C	g,(H)(J);a4:A	64a,J;C	G,(H)(J)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn13022(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$4,J,F;D	F,F;C(G)(F),F;I$8,F,F;D	F,F;d(G)(F),F;R$2,F;AB	a6;I$12,J,F;D	F,F;I$16,J,K;D	K,K;C(G)(K),K;C(G)(F),F;w$3,K,K;N	K,a0;A$1,K;Q	a2;a0:R$1,K;j	a1;A$2,K;Q	a2;a1:A$3,K;a2:
A	E,m+0(FP)
I	F,H,F;I$8,F,F;D	F,F;C	K,(G)(F);A	·_consts+1104(SB),F;C(G)(F),K;V$1,K,M;C	M,(G)(F);I$8,J,F;D	F,F;C(G)(F),J;R$1,K;j	a3
C	H,l0+8(FP)
C	J,68a;A	·_consts+1104(SB),J;A$65536,F;C	F,(G)(J);q	120(E),(J,G);A	712(J),J;A	E,H;A	G,E;O(J)
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),H
C	68a,J;a3:A	·_consts+1112(SB),F;d(G)(F),G;R$1,G;j	a4;A E,8a;S(H,J),16a;O ·gcasmFwdFn12112(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;N	G,a5;A	E,J;a4:A	J,E
C E,r0+16(FP)
Y(Z)
a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:I$28,J,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn13023(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$4,J,F;D	F,F;C(G)(F),F;I	H,F,F;I$8,F,F;D	F,F;d(G)(F),F;R$2,F;AB	a6;I$12,J,F;D	F,F;I$16,J,K;D	K,K;C(G)(K),K;C(G)(F),F;w$3,K,K;N	K,a0;A$1,K;Q	a2;a0:R$1,K;j	a1;A$2,K;Q	a2;a1:A$3,K;a2:
A	E,m+0(FP)
I	H,F,F;I$8,F,F;D	F,F;C	K,(G)(F);A	·_consts+1104(SB),F;C(G)(F),K;V$1,K,M;C	M,(G)(F);I$8,J,F;D	F,F;C(G)(F),J;R$1,K;j	a3
C	H,l0+8(FP)
C	J,68a;A	·_consts+1104(SB),J;A$65536,F;C	F,(G)(J);q	120(E),(J,G);A	712(J),J;A	E,H;A	G,E;O(J)
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),H
C	68a,J;a3:A	·_consts+1112(SB),F;d(G)(F),G;R$1,G;j	a4;A E,8a;S(H,J),16a;O ·gcasmFwdFn12112(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;N	G,a5;A	E,J;a4:A	J,E
C E,r0+16(FP)
Y(Z)
a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:I$28,J,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1316(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,64a;V$32,K,M;C	M,68a;C	M,80(E);I$28,H,M;D	M,M;C(F)(M),H;V$12,K,M;D	M,M;V$8,K,P;C	P,(F)(M);V$16,K,M;D	M,M;V$4,K,P;C	P,(F)(M);V$16,K,G;A$8635180,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;A	32(F),K;AE$1,E;u	a3
C	l0+8(FP),M
I$16,M,M;D	M,M;C(K)(M),M;V$16,M,P;D	P,P;C(K)(P),P;N	P,a0;I$16,M,M;D	M,M;C(K)(M),M;I$4,M,M;D	M,M;C(K)(M),M;C	68a,G;D	G,P;C	M,(K)(P);A	F,E;A	g,H;A$9202913,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a1;A	32(F),K;Q	a3;a0:D	P,M;C(K)(M),H;C	64a,M;V$4,M,P;D	P,P;C(K)(P),J;V$8,M,M;D	M,M;C(K)(M),G;A	F,E;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn15445(SB)
A	m+0(FP),F
C	40(F),K;U	K,a2;a1:
Y(Z)
a2:A	32(F),K;a3:
C	l1+12(FP),E
I$8,E,E;D	E,E;A$3,H;C	H,(K)(E);C	64a,E;C	E,80(F)
Y(Z)

TEXT ·Fn13274(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$20,H,F;D	F,F;I$8,H,K;D	K,K;d(G)(K),K;C(G)(F),F;AU$2,K,a0;R	F,J;AB	a1;I$16,H,H;D	H,H;C(G)(H),H;I	J<<4,H,H;I$8,H,H;Q	a6;a0:R	F,J;AB	a1;I$16,H,H;D	H,H;C(G)(H),H;I	J<<5,H,H;I$8,H,H;Q	a3;a1:A	J,E
C E,r0+16(FP)
Y(Z)
a2:I$32,H,H;a3:D	H,K;d(G)(K),K;N	K,a1;I$1,J,J;R	J,F;j	a2;a4:A	F,J;Q	a1;a5:I$16,H,H;a6:D	H,K;d(G)(K),K;N	K,a1;I$1,J,J;R	J,F;j	a5;Q	a4

TEXT ·Fn1331(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;N	H,a0;A	g,F;Q	a2;a0:D	H,F;C(G)(F),F;N	F,a1;A	g,F;Q	a2;a1:D	F,F;C(G)(F),F;a2:
A	E,m+0(FP)
U	F,a5;I$60,F,F;D	F,F;C(G)(F),H;U	H,a4
C	J,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,J;w$-8,J,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a6;A	32(J),F;I$16,E,K;D	K,K;C	76a,G;C	G,(F)(K);I$8,E,K;D	K,K;A	g,(F)(K);D	E,K;A$94489280513,M;A	M,(F)(K);U	G,a3;C	E,72a;A	F,80a;I$20,E,H;A	J,E;C	68a,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);C	72a,E;C	76a,G;A	80a,F;a3:
C	l1+12(FP),H
I$8,H,J;D	J,J;A$262,K;C	K,(F)(J);D	H,H;C	E,(F)(H);I	G,E,H;I$20,H,H;D	H,H;t	g,(F)(H);A	g,E
C E,r0+16(FP)
Y(Z)
a4:I$8,J,H;D	H,H;A$1,J;C	J,(G)(H);A	g,E
C E,r0+16(FP)
Y(Z)
a5:A$11,H;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),G
C	40(G),G;U	G,a7;a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1333(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	ac;a0:V$32,G,G;A	32(E),F;C	G,80(E);N	H,a1;A	g,G;Q	a3;a1:D	H,G;C(F)(G),G;N	G,a2;A	g,G;Q	a3;a2:D	G,G;C(F)(G),G;a3:
A	E,m+0(FP)
U	G,a7;I$8,J,K;D	K,K;d(F)(K),K;R$1,K;u	a4;C	G,76a;D	J,J;C(F)(J),J;I$20,J,H;C	H,72a;A E,8a;C H,16a;O ·gcasmFwdFn15124(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a9;N	E,a5;A	J,E;a4:A$8856294,H;A	g,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn13880(SB)
A	m+0(FP),G
C	40(G),F;N	F,a9;A$-1,E;Q	a8;a5:A	E,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn15129(SB)
A	m+0(FP),E
C	40(E),J;N	J,a9;A	32(E),G;C	76a,F;I$60,F,F;D	F,F;A	F,80a;C(G)(F),H;U	H,a6;A	·_consts+16(SB),K;C(G)(K),G;q	56(E),(K,M);s	M,G;AB	ab;I	G<<4,K,G;q(G),(G,v);A	Ty3(SB),K;s	K,G;j	aa;A(v),J;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a9;a6:C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a9;A	32(J),H;A	80a,G;C	E,(H)(G);A	J,G;A	g,E;Q	a8;a7:A$11,H;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),G
C	40(G),F;N	F,a9;A$-1,E;a8:C	80(G),H;I$32,H,H;C	H,80(G)
C E,r0+16(FP)
Y(Z)
a9:A	g,E
C E,r0+16(FP)
Y(Z)
aa:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:Q	ac

TEXT ·Fn1336(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;N	H,a0;A	g,F;Q	a2;a0:D	H,F;C(G)(F),F;N	F,a1;A	g,F;Q	a2;a1:D	F,F;C(G)(F),F;a2:
A	E,m+0(FP)
U	F,a5;I$56,F,F;D	F,F;C(G)(F),H;U	H,a4
C	J,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,J;w$-8,J,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a6;A	32(J),F;I$16,E,K;D	K,K;C	76a,G;C	G,(F)(K);I$8,E,K;D	K,K;A	g,(F)(K);D	E,K;A$94489280513,M;A	M,(F)(K);U	G,a3;C	E,72a;A	F,80a;I$20,E,H;A	J,E;C	68a,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);C	72a,E;C	76a,G;A	80a,F;a3:
C	l1+12(FP),H
I$8,H,J;D	J,J;A$262,K;C	K,(F)(J);D	H,H;C	E,(F)(H);I	G,E,H;I$20,H,H;D	H,H;t	g,(F)(H);A	g,E
C E,r0+16(FP)
Y(Z)
a4:I$8,J,H;D	H,H;A$1,J;C	J,(G)(H);A	g,E
C E,r0+16(FP)
Y(Z)
a5:A$11,H;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),G
C	40(G),G;U	G,a7;a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn13417(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a1;A	32(E),J;I$16,H,G;D	G,G;C(J)(G),G;R$4,G;j	a2;A$8879586,F;R	F,H;j	a0;A	g,F;Q	au;a0:I$20,H,F;A$8879606,E;A$4,K;Q	as;a1:A	g,E
C E,r0+16(FP)
Y(Z)
a2:R$3,G;j	a4;A$8578796,F;R	F,H;j	a3;A	g,F;Q	aq;a3:I$20,H,F;A$8578816,E;A$3,K;Q	ao;a4:R$2,G;j	aa;A$8746093,G;R	G,H;j	a5;A	g,G;Q	a9;a5:I$20,H,G;A$8746113,E;A$2,F;Q	a7;a6:V$1,F,F;I$1,G,G;I$1,E,E;a7:D	G,K;d(J)(K),K;A	·_consts+1120(SB),M;I	M,K,K;D	K,K;d(J)(K),K;D	E,P;d(J)(P),P;I	M,P,M;D	M,M;d(J)(M),M;R	K,M;j	a8;R$1,F;j	a6;A	g,G;Q	a9;a8:V	M,K,G;a9:U	G,ab;aa:I$20,H,H;Q	ad;ab:A$1,E
C E,r0+16(FP)
Y(Z)
ac:A	G,H;ad:I$1,H,G;D	H,F;t(J)(F),F;w$255,F,K;R$32,K;j	ae;A	G,H;Q	ad;ae:V$14,F,M;AE$6,M;AV	ac;R$43,K;j	af;A$1,E;Q	ag;af:R$45,K;j	ah;A	g,E;ag:D	G,K;t(J)(K),F;Q	ai;ah:A	H,G;A$1,E;ai:V$48,F,H;R$9,H;AV	aj;I$1,G,G;A	g,F;Q	am;aj:A	g,H;ak:A	g,J;V	H,J,J;R$0,E;z	NE,J,H,H;R$0,H;AG	NE,E
C E,r0+16(FP)
Y(Z)
al:I$1,G,G;A	F,K;A	H,F;A	K,H;am:I	F,F,F;I	F<<2,F,F;V	H,F,H;D	G,F;t(J)(F),F;V$48,F,F;R$10,F;Af	al;Q	ak;an:V$1,K,K;I$1,F,F;I$1,E,E;ao:D	F,M;d(J)(M),M;A	·_consts+1120(SB),P;I	P,M,M;D	M,M;d(J)(M),M;D	E,W;d(J)(W),W;I	P,W,P;D	P,P;d(J)(P),P;R	M,P;j	ap;R$1,K;j	an;A	g,F;Q	aq;ap:V	P,M,F;aq:N	F,a4;A$1,E
C E,r0+16(FP)
Y(Z)
ar:V$1,K,K;I$1,F,F;I$1,E,E;as:D	F,M;d(J)(M),M;A	·_consts+1120(SB),P;I	P,M,M;D	M,M;d(J)(M),M;D	E,W;d(J)(W),W;I	P,W,P;D	P,P;d(J)(P),P;R	M,P;j	at;R$1,K;j	ar;A	g,F;Q	au;at:V	P,M,F;au:N	F,a2;A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn13424(SB),$48-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;Ah	a3;V$16,G,F;A	32(E),K;C	F,80(E);R$1,J;j	a0;I$38,H,M;D	M,M;d(K)(M),M;R$1,M;u	a1;a0:I$20,H,M;D	M,M;C(K)(M),M;N	M,a2;Q	ah;a1:I$24,H,P;D	P,P;C(K)(P),M;a2:I$20,M,M;A	M,H;Q	a6;a3:O Hp0(SB);a4:AR$0;Q	a4;a5:A	P,M;a6:I$1,M,P;D	M,W;t(K)(W),W;w$255,W,f;R$32,f;j	a7;A	P,M;Q	a6;a7:V$14,W,T;AE$6,T;AV	a5;R$43,f;j	a8;A$1,J;Q	a9;a8:R$45,f;j	aa;A	g,J;a9:D	P,f;t(K)(f),W;Q	ab;aa:A	M,P;A$1,J;ab:V$48,W,M;R$9,M;AV	ac;I$1,P,P;A	g,W;Q	an;ac:A	g,M;ad:
A	E,m+0(FP)
C	G,36a;A	g,P;V	M,P,P;R$0,J;z	NE,P,M,M;AE$1,M;j	ae;A	·_consts+792(SB),F;C(K)(F),F;q	56(E),(K,M);s	M,F;AB	al;I	F<<4,K,F;q(F),(F,v);A	Ty4(SB),H;s	H,F;j	ak;A(v),G;A$9035563,H;A$9,J;O(G)
A	m+0(FP),G
C	40(G),F;N	F,af;A	G,E;C	36a,G;Q	ah;ae:D	F,M;C	H,(K)(M);A	·_consts+1128(SB),M;C(K)(M),K;q	56(E),(M,P);s	P,K;AB	aj;I	K<<4,M,K;q(K),(K,v);A	Ty4(SB),H;s	H,K;j	ai;A(v),G;A$8635152,H;A	F,J;O(G)
A	m+0(FP),G
C	40(G),F;U	F,ag;af:
Y(Z)
ag:A	G,E;C	36a,G;ah:C	G,80(E)
Y(Z)
ai:A	K,E;A	Ty1(SB),J;O	Tsig(SB);aj:O	Tbnd(SB);ak:A	F,E;A	Ty1(SB),J;O	Tsig(SB);al:O	Tbnd(SB);am:I$1,P,P;A	W,f;A	M,W;A	f,M;an:I	W,W,W;I	W<<2,W,W;V	M,W,M;D	P,W;t(K)(W),W;V$48,W,W;R$10,W;Af	am;Q	ad

TEXT ·Fn13450(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
A	32(E),K;V$32,F,F;C	F,80(E);I$28,H,F;D	F,F;C(K)(F),F;N	F,a3;I$16,H,F;D	F,F;C(K)(F),F;I$48,F,M;D	M,M;C(K)(M),H;U	H,a2;I$52,F,F;D	F,F;A$1,P;t	P,(K)(F);I$64,H,F;D	F,F;C(K)(F),F;I$20,F,F;D	F,F;C(K)(F),F;N	F,a1;I$72,H,F;D	F,F;A(K)(F),F;Am	F,a4;A	g,H;A$8858025,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a5;A	F,E;Q	a4;a1:q	56(E),(G,K);s	K,F;AB	a7;I	F<<4,G,G;q(G),(G,v);A	Ty3(SB),F;s	F,G;j	a6;A	M,64a;A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a5;A	32(J),E;A	64a,H;C(E)(H),H;I$72,H,H;D	H,H;A	g,(E)(H);A	J,E;Q	a4;a2:A	g,H;A$9022345,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a5;A	F,E;Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),J;N	J,a5;A	H,E;a4:C	80(E),H;I$32,H,H;C	H,80(E)
Y(Z)
a5:
Y(Z)
a6:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn13503(SB),$64-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),K;V$32,K,M;A	32(E),P;C	M,80(E);U	H,a1;I$16,H,W;D	W,W;C(P)(W),W;R	W,G;j	a0;I$20,H,H;D	H,H;C(P)(H),H;Q	aj;a0:R	W,F;u	ai;a1:N	J,a2;A	g,H;Q	aj;a2:A	·_consts+952(SB),G;V$4,K,F;C(P)(G),G;N	G,a3;R$4,K;j	a5;A$9844351,G;Q	aa;a3:I$12,G,W;D	W,W;C(P)(W),W;D	W,f;d(P)(f),f;R$1,f;u	a7;D	G,G;C(P)(G),G;I$24,G,T;D	T,T;d(P)(T),T;w$252,T,T;R$204,T;j	a4;A	·_consts+1136(SB),T;C(P)(T),T;I$16,G,G;D	G,G;C(P)(G),G;I	G<<2,T,G;D	G,G;C(P)(G),W;D	W,G;d(P)(G),f;a4:V$1,f,G;w$255,G,G;R$1,G;Ad	a7;R$4,K;u	a6;a5:D	F,G;A$9844351,F;C	F,(P)(G);A$9844351,G;Q	aa;a6:A$9844351,G;Q	aa;a7:I$12,W,G;D	G,G;C(P)(G),G;R$4,K;u	a8;D	F,F;R$0,G;A$9362338,W;A$9844351,f;z	NE,W,f,W;C	W,(P)(F);a8:N	G,a9;A$9844351,G;Q	aa;a9:I$4,G,G;D	G,G;C(P)(G),G;I$20,G,G;aa:V$4,K,F;D	F,F;A	·_consts+952(SB),W;C(P)(F),F;C(P)(W),W;N	W,ab;A	g,W;Q	ag;ab:I$12,W,f;D	f,f;C(P)(f),f;D	f,T;d(P)(T),T;R$1,T;u	ad;D	W,W;C(P)(W),W;I$24,W,X;D	X,X;d(P)(X),X;w$252,X,X;R$204,X;j	ac;A	·_consts+1136(SB),X;C(P)(X),X;I$16,W,W;D	W,W;C(P)(W),W;I	W<<2,X,W;D	W,W;C(P)(W),f;D	f,W;d(P)(W),T;ac:R$1,T;j	ae;ad:I$8,f,W;D	W,W;C(P)(W),W;I$20,W,W;Q	ag;ae:R$2,T;j	af;I$8,f,W;D	W,W;C(P)(W),W;I$20,W,f;R$0,W;A$8749315,W;z	NE,f,W,W;Q	ag;af:A	g,W;ag:
A	E,m+0(FP)
C	K,52a;V$20,K,f;D	f,f;C	J,(P)(f);V$24,K,f;D	f,f;C	W,(P)(f);V$28,K,K;D	K,K;C	F,(P)(K);D	M,F;C	G,(P)(F);A$8987082,H;A	M,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn13878(SB)
A	m+0(FP),G
C	40(G),F;N	F,ah;A	G,E;C	52a,K;A	g,H;Q	aj;ah:A	g,E
C E,r0+24(FP)
Y(Z)
ai:I$20,H,H;D	H,H;C(P)(H),H;aj:C	K,80(E);A	H,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn13760(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),F;I$28,H,K;D	K,K;A	g,(F)(K);I$36,H,M;D	M,M;C	g,(F)(M);I$20,H,M;D	M,M;A	g,(F)(M);I$12,H,P;D	P,P;A	g,(F)(P);I$4,H,P;D	P,P;A	g,(F)(P);D	H,P;C	J,(F)(P);A$1,J;t	J,(F)(K);N	G,a0;A	g,E;Q	a2;a0:
A	E,m+0(FP)
C	G,l2+16(FP)
A	M,72a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,68a;I$28,E,J;w$-8,J,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a3;A	32(J),F;I$16,E,K;D	K,K;C	68a,G;C	G,(F)(K);I$8,E,K;D	K,K;A	g,(F)(K);D	E,K;A$94489280513,M;A	M,(F)(K);U	G,a1;C	E,64a;A	F,80a;I$20,E,H;A	J,E
C	l2+16(FP),J
A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);C	64a,E;C	68a,G;A	80a,F;a1:I	G,E,H;I$20,H,H;D	H,H;t	g,(F)(H);A	72a,M;a2:C	E,(F)(M)
Y(Z)
a3:
Y(Z)

TEXT ·Fn13761(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$32,H,F;D	F,F;A	g,(G)(F);I$24,H,F;D	F,F;A	g,(G)(F);I$16,H,F;D	F,F;A	g,(G)(F);I$8,H,F;D	F,F;A	g,(G)(F);D	H,F;A	g,(G)(F);U	J,a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,J;w$-8,J,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a1;A	32(J),F;I$16,E,K;D	K,K;C	76a,G;C	G,(F)(K);I$8,E,K;D	K,K;A	g,(F)(K);D	E,K;A$94489280513,M;A	M,(F)(K);U	G,a0;C	E,72a;A	F,80a;I$20,E,H;A	J,E
C	l1+12(FP),J
A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);C	72a,E;C	76a,G;A	80a,F;a0:I	G,E,H;I$20,H,H;D	H,H;t	g,(F)(H)
C	l0+8(FP),H
I$20,H,H;D	H,H;C	E,(F)(H)
Y(Z)
a1:
Y(Z)
a2:I$20,H,E;D	E,E;C	g,(G)(E)
Y(Z)

TEXT ·Fn13868(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
D	H,F;AI	F,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;AI	F0,F;A	32(E),E;R$1,F;j	a1;RBITW	H,H;CLZW	H,H;R$14,H;AV	a1;C	H,H;w$31,H,H;A$1,F;AW	H,F,H;A$30671,F;AY	F,H;u	a1;A	·_consts+1144(SB),H;d(E)(H),H;N	H,a0;A	·_consts+952(SB),H;C(E)(H),H;U	H,a1;A	·_consts+1096(SB),F;C(E)(F),F;N	F,a9;N	H,a5;A	g,F;Q	a9;a0:A	·_consts+1160(SB),H;C(E)(H),H;D	J,F;C	H,(E)(F);A	·_consts+1168(SB),H;C(E)(H),H;Q	a4;a1:D	G,H;C	g,(E)(H);D	J,H;C	g,(E)(H);a2:A	·_consts+736(SB),H;C(E)(H),H;I$44,H,H;D	H,H;C(E)(H),H;D	J,J;C	H,(E)(J);a3:
Y(Z)
a4:D	G,G;C	H,(E)(G);D	J,H;C(E)(H),H;U	H,a2;Q	a3;a5:I$12,H,F;D	F,F;C(E)(F),F;U	F,a6;D	F,K;d(E)(K),K;R$1,K;j	a7;a6:I$32,H,H;D	H,H;C(E)(H),H;N	H,a5;Q	a8;a7:I$104,F,H;D	H,H;C(E)(H),F;Q	a9;a8:A	g,F;a9:D	J,H;C	F,(E)(H);A	·_consts+1152(SB),H;A(E)(H),H;Al$1,H;j	a4;A	·_consts+952(SB),H;C(E)(H),H;N	H,aa;A	g,H;Q	a4;aa:I$12,H,F;D	F,F;C(E)(F),F;U	F,ab;D	F,K;d(E)(K),K;R$1,K;j	ac;ab:I$32,H,H;D	H,H;C(E)(H),H;N	H,aa;Q	ag;ac:D	H,H;C(E)(H),H;N	H,ad;I$68,F,F;D	F,F;C(E)(F),F;I$20,F,F;D	F,F;C(E)(F),H;Q	a4;ad:A	·_consts+544(SB),F;C(E)(F),F;U	F,ae;I$24,H,F;D	F,F;d(E)(F),F;R$149,F;j	ae;I$20,H,F;D	F,F;C(E)(F),F;N	F,ae;A	·_consts+1176(SB),F;C(E)(F),F;N	F,af;ae:I$20,H,F;D	F,F;C(E)(F),H;Q	a4;af:I$20,F,F;D	F,F;C(E)(F),H;Q	a4;ag:A	g,H;Q	a4

TEXT ·Fn13948(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),K;I$20,H,M;D	M,M;C(K)(M),M;I$228,M,P;D	P,P;A	P,72a;A	·_consts+1184(SB),W;A(K)(W),W;C(K)(P),f;s$0,W;AS	a0;I	G,f,T;R	T,W;Af	a3;a0:
A	E,m+0(FP)
C	G,l2+16(FP)
I$224,M,M;D	M,M;A	M,64a;C(K)(M),H;A$1,J;A	G,F;A	f,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn11468(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a2;A	32(K),F;A	64a,M;C	E,(F)(M)
C	l2+16(FP),H
U	H,a1;A	F,80a;A	72a,M;C(F)(M),F;I	F,E,F;A	K,E
C	l1+12(FP),J
A	H,G;A	F,H;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB)
C	l2+16(FP),H
A	80a,F;a1:A	72a,J;C(F)(J),G;I	H,G,H;C	H,(F)(J);A	g,E
C E,r0+24(FP)
Y(Z)
a2:A	g,E
C E,r0+24(FP)
Y(Z)
a3:I$44,M,J;D	J,J;A$257,G;AH	G,(K)(J);I$14,H,J;D	J,J;AA(K)(J),J;I$12,H,H;D	H,H;AA(K)(H),H;I$68,M,G;D	G,G;A$100,F;AT	H,J,F,H;C	H,(K)(G);A$1,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn14012(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;R$16,H;AB	a1;A	·_consts+1192(SB),K;d(F)(K),K;N	K,a0
C	H,l0+8(FP)
C	J,l1+12(FP)
A	F,64a;A$28118064,H;A$255,J;A$256,G;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);A	·_consts+1200(SB),F;A$1024,K;A	64a,M;A	K,(M)(F);A	·_consts+1208(SB),F;A	K,(M)(F);A	·_consts+1216(SB),F;A$8388608,K;A	K,(M)(F);A	·_consts+1224(SB),F;A	K,(M)(F);A	·_consts+1192(SB),F;A$1,K;t	K,(M)(F)
C	l0+8(FP),H
C	l1+12(FP),J
A	M,F;a0:A	·_consts+1232(SB),G;I	H<<4,G,G;D	G,G;A(F)(G),G;I$8,J,K;D	K,K;A	G,(F)(K);A	·_consts+1240(SB),G;I	H<<4,G,H;D	H,H;A(F)(H),H;D	J,J;A	H,(F)(J);A	g,E
C E,r0+16(FP)
Y(Z)
a1:A	·_consts+1072(SB),H;A$28,J;C	J,(F)(H);A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn14079(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),M;C	80(E),P;C	P,68a;V$32,P,K;C	K,76a;C	K,80(E);V$4,P,W;D	W,W;A	W,80a;C	g,(M)(W);V$16,P,f;D	f,f;A	g,(M)(f);V$24,P,f;D	f,f;A	g,(M)(f);D	K,f;A	g,(M)(f);Q	a1;a0:A	H,E;C	76a,K;C	68a,P;a1:q	120(E),(M,W);A	368(M),M;V$4,P,F;A	E,H;A$-1,J;A	g,G;A	W,E;O(M);AE$27,E;j	a3;C	E,72a
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn14117(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a2;N	E,a0;A	32(H),J;C	72a,E;Q	a4;a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:
A	m+0(FP),H
A	32(H),J;AM$31,E,a4
C	l0+8(FP),G
U	G,a5;U	E,a5;A	80a,F;C(J)(F),F;D	G,G;C	F,(J)(G);Q	a5;a4:A	·_consts+1072(SB),G;A	g,F;V	E,F,F;C	F,(J)(G);A$-1,E;a5:C	68a,J;C	J,80(H)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1409(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,72a;V$32,K,M;C	M,76a;C	M,80(E);V$4,K,M;D	M,M;A	M,80a;C	g,(F)(M);I$28,H,M;D	M,M;C(F)(M),H;V$12,K,M;D	M,M;V$4,K,P;C	P,(F)(M);V$16,K,M;D	M,M;V$8,K,P;C	P,(F)(M);V$16,K,G;A$9511338,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AE$1,E;u	a2;A	32(F),K
C	l0+8(FP),M
I$16,M,M;D	M,M;C(K)(M),M;V$16,M,H;D	H,P;C(K)(P),P;N	P,a0;I$16,M,M;D	M,M;C(K)(M),M;I$4,M,M;D	M,M;C(K)(M),M;C	76a,G;D	G,P;C	M,(K)(P);A	F,E;A	g,H;A$9202913,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a1;Q	a2;a0:C	72a,M;V$8,M,M;D	M,M;C(K)(M),J;A	80a,M;C(K)(M),G;A	F,E;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn1722(SB)
A	m+0(FP),F
C	40(F),K;U	K,a2;a1:
Y(Z)
a2:C	72a,E;C	E,80(F)
Y(Z)

TEXT ·Fn14150(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;A	32(E),K;R$65536,F;AN	a0;O Hp0(SB);Q	ac;a0:
A	E,m+0(FP)
V$32,G,G;C	G,80(E);AF$30,H,$2,G;As	G,a6;A	·_consts+1248(SB),G;C(K)(G),G;UBFIZ$2,H,$32,H;A$10090,F;R	F,G;u	a1;q	56(E),(F,K);s	K,G;AB	ab;I	G<<4,F,G;q(G),(G,v);A	Ty9(SB),F;s	F,G;j	aa;A	H,80a;A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a7;A	80a,H;U	H,a4;C	E,68a;A	H,G;A	E,H;A	J,E;A	g,J;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB)
A	m+0(FP),J
C	68a,E;Q	a4;a1:R$1,H;A$1,J;z	LS,J,H,H;C	H,72a;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;N	E,a2
A	m+0(FP),F
Q	a3;a2:
A	m+0(FP),F
A	32(F),K;V$4,E,M;D	M,M;d(K)(M),K;AY$3,K;u	a3;C	72a,H;U	H,a3;C	E,76a;A	g,J;A	H,G;A	E,H;A	F,E;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);C	76a,E
A	m+0(FP),F
a3:U	E,a5;A	F,J;a4:C	80(J),H;I$32,H,H;C	H,80(J)
C E,r0+16(FP)
Y(Z)
a5:A	F,E;A$9722699,H;A E,8a;C H,16a;O ·gcasmFwdFn14149(SB)
A	m+0(FP),J
C	40(J),J;N	J,a7;O Hp0(SB);Q	a9;a6:A E,8a;O ·gcasmFwdFn14151(SB)
A	m+0(FP),H
C	40(H),H;N	H,a7;O Hp0(SB);Q	a8;a7:A	g,E
C E,r0+16(FP)
Y(Z)
a8:Q	a8;a9:Q	a9;aa:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:Q	ac

TEXT ·Fn142(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),M;C	80(E),P;C	P,100a;V$16,P,K;C	K,80(E);V$8,H,W;D	W,W;d(M)(W),M;N	M,a0;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn13588(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a6;Q	a5;a0:
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
A$3,G;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn147(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,a5;A$28089048,K;R	K,E;u	a4
C	l2+16(FP),H
N	H,a1;A	32(M),H;I$8,E,J;D	J,J;d(H)(J),H;R$1,H;AG	NE,E;A	M,K;Q	a6;a1:R$1,H;u	a3;R$2,H;j	a2;A	M,K;A$1,E;Q	a6;a2:A	M,K;A	g,E;Q	a6;a3:A	E,H;A	M,E;A E,8a;C H,16a;O ·gcasmFwdFn13668(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a5;A	J,K;Q	a6;a4:A	M,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn13588(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a6;a5:A	g,E
C E,r0+24(FP)
Y(Z)
a6:C	100a,H;C	H,80(K)
C E,r0+24(FP)
Y(Z)

TEXT ·Fn14509(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;Ah	a0
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),K;V$32,F,F;C	F,80(E);A	·_consts+1256(SB),F;I	F,H,F;D	F,F;C(K)(F),F;V$4,F,F;AE$3,F;Af	a2;I$20,J,F;D	F,F;C(K)(F),F;N	F,ad;Q	a7;a0:O Hp0(SB);a1:AR$0;Q	a1;a2:I$12,J,G;D	G,G;C(K)(G),G;N	G,a5;a3:C	80(E),H;I$32,H,H;C	H,80(E)
Y(Z)
a4:
C	l0+8(FP),H
a5:C	G,68a;A	G,J;A E,8a;S(H,J),16a;O ·Fn14509(SB)
A	m+0(FP),E
C	40(E),G;N	G,a6;A	32(E),G;C	68a,F;I$8,F,F;D	F,F;C(G)(F),G;N	G,a4;Q	a3;a6:
Y(Z)
a7:A	g,G;a8:U	G,a2;I$24,G,F;D	F,F;C(K)(F),F;N	F,aa;Q	a2;a9:I$1,F,F;aa:D	F,M;t(K)(M),M;U	M,a2;R$127,M;AV	ab;A	·_consts+1264(SB),P;I	M<<2,P,M;D	M,M;C(K)(M),M;AF$3,M,$1,M;Q	ac;ab:A	g,M;ac:N	M,a9
C	J,l1+12(FP)
A$723,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn14610(SB)
A	m+0(FP),E
C	40(E),F;N	F,a6;A	32(E),K
C	l0+8(FP),H
C	l1+12(FP),J
Q	a2;ad:I$4,F,M;D	M,M;C(K)(M),M;U	M,ae;D	M,M;C(K)(M),M;R$145,M;u	af;ae:D	F,F;C(K)(F),F;N	F,ad;Q	a7;af:A	F,G;Q	a8

TEXT ·Fn14520(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;A	·_consts+1256(SB),K;I	H,K,K;D	K,K;C(F)(K),K;V$4,K,K;AE$3,K;Af	a5;I$28,J,K;D	K,K;C(F)(K),K;U	K,a5;D	K,K;C(F)(K),F;V$52,F,K;R$1,K;AQ	a1;R$52,F;j	a0;A$685,G;Q	a4;a0:R$53,F;j	a2;A$689,G;Q	a4;a1:R$23,K;AS	a5;R$76,F;j	a2;A$687,G;Q	a4;a2:R$94,F;j	a3;A$688,G;Q	a4;a3:R$6,F;j	a5;A$686,G;a4:
A	E,m+0(FP)
A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn14610(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6;a5:
Y(Z)
a6:
Y(Z)

TEXT ·Fn14586(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),K;C	96(E),M;V	M,K,M;R$65536,M;AN	a0;O Hp0(SB);Q	ad;a0:V$32,K,K;C	K,80(E);N	J,a1;A	g,H;Q	a9;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
Q	a3;a2:A	F,E
C	l0+8(FP),H
C	l2+16(FP),G
C	l3+20(FP),F
A	K,J;a3:q	56(E),(K,M);C	G,P;s	M,P;AB	ac;I	P<<4,K,K;q(K),(K,v);A	Ty5(SB),M;s	M,K;j	ab;C	J,68a;A(v),K;A	F,G;O(K)
A	m+0(FP),F
C	40(F),K;N	K,aa;A	32(F),K;C	68a,M;I$12,M,P;D	P,P;C(K)(P),J;U	J,a4;AY$-3,E;j	a4;A	F,E
C	l0+8(FP),H
C	l2+16(FP),G
C	l3+20(FP),F
A E,8a;S(H,J),16a;S(G,F),24a;O ·Fn14586(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,aa;A	32(K),F;C	68a,M;A	F,K
A	m+0(FP),F
a4:V$2,E,P;R$1,P;Ad	a8;R$4,E;j	a5;A	M,J;Q	a6;a5:R$5,E;u	a7;I$8,M,J;a6:D	J,M;C(K)(M),K;N	K,a2;A	F,E;A	g,H;Q	a9;a7:A	F,E;A$5,H;Q	a9;a8:A	F,E;A	g,H;a9:C	80(E),J;I$32,J,J;C	J,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
aa:A	g,E
C E,r0+24(FP)
Y(Z)
ab:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn15091(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
t(E),AP;N	H,a0;A$115,E;Q	a5;a0:N	J,a1;A$115,E;Q	a5;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
AM$31,G,a2;A	32(E),F;Q	a3;a2:A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),J
A	32(J),F;R$0,E;z	GT,E,g,G;A	J,E
C	l0+8(FP),H
C	l1+12(FP),J
a3:U	G,a8;C	G,76a;I$8,H,K;D	K,K;C(F)(K),K;I$4,H,M;D	M,M;A	M,88a;C(F)(M),P;V	P,K,K;R	K,G;Af	a4;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn15090(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;AM$31,E,a6;A	32(G),F;A	88a,K;C(F)(K),P;A	G,E
C	l0+8(FP),H
C	l1+12(FP),J
C	76a,G;a4:A	F,96a;D	H,K;A	K,80a;C(F)(K),F;I	F,P,H;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);A	88a,F;A	96a,K;C(K)(F),M;C	76a,P;I	M,P,M;C	M,(K)(F);A	80a,F;C(K)(F),F;I	F,M,F;D	F,F;t	g,(K)(F);A	g,E;a5:
C E,r0+24(FP)
Y(Z)
a6:A$2,E
C E,r0+24(FP)
Y(Z)
a7:A	g,E
C E,r0+24(FP)
Y(Z)
a8:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn15273(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a4;A	32(E),M;I$172,H,P;D	P,P;A$-1,W;C	W,(M)(P);I$84,H,P;D	P,P;A$2,W;C	W,(M)(P);I$212,H,P;D	P,P;C	W,(M)(P);I$12,H,P;D	P,P;C	g,(M)(P);I$496,H,P;D	P,P;C(M)(P),P;U	P,a0;A$500,J;A	g,G;Q	a3;a0:D	H,P;C(M)(P),P;I$108,P,W;D	W,W;C(M)(W),W;A$554844497,f;AE	f,W;j	a1;I$124,P,W;D	W,W;C(M)(W),W;U	W,a1;A	g,P;Q	a2;a1:I$88,P,P;D	P,P;C(M)(P),P;A	g,W;a2:A$4,J;A	P,G;A	W,P;a3:I	J,H,W;D	W,W;C(M)(W),M;I$384,H,K;A	P,H;A	G,J;A	M,G;A$1,F;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),M
C	40(M),M;N	M,a5
Y(Z)
a4:A	g,H;A	g,J;A	g,G;A$1,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),M
C	40(M),M;U	M,a6;a5:
Y(Z)
a6:
Y(Z)

TEXT ·Fn15362(SB),$16-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;I$20,H,J;D	J,J;C(E)(J),G;U	G,a3;I$4,H,F;D	F,F;C(E)(F),F;R$2,F;j	a0;I$44,G,G;D	G,G;C(E)(G),F;R	F,H;j	a2;I$24,H,F;D	F,F;C(E)(F),F;C	F,(E)(G);Q	a2;a0:I$12,G,F;D	F,F;C(E)(F),K;R	K,H;j	a1;I$24,H,K;D	K,K;C(E)(K),K;C	K,(E)(F);a1:I$16,G,G;D	G,G;C(E)(G),F;R	F,H;j	a2;I$28,H,F;D	F,F;C(E)(F),F;C	F,(E)(G);a2:C	g,(E)(J);a3:I$28,H,J;D	J,J;I$24,H,H;D	H,H;C(E)(J),J;C(E)(H),G;U	G,a4;I$28,G,F;D	F,F;C	J,(E)(F);a4:U	J,a5;I$24,J,J;D	J,J;C	G,(E)(J);a5:A	g,(E)(H)
Y(Z)

TEXT ·Fn15383(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
t(E),AP;N	H,a0;A	g,E;Q	a9;a0:N	G,a1;A	g,E;Q	a9;a1:A	32(E),K;I$4,H,M;D	M,M;C(K)(M),M;V$1,M,P;R$8,P;AQ	a3;R$1,M;j	a2;N	J,a4;I$36,H,M;D	M,M;C(K)(M),J;Q	a4;a2:R$9,M;u	a4;Q	a8;a3:R$11,M;u	a4;R$13,M;j	a8;a4:
A	E,m+0(FP)
C	H,l0+8(FP)
I$32,H,M;D	M,M;C(K)(M),H;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn15380(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a7;N	E,a5;A	g,E;Q	a9;a5:A	32(K),H;I$20,E,J;D	J,J
C	l0+8(FP),G
C	G,(H)(J);I$12,G,J;D	J,J;C(H)(J),F;N	F,a6;I$16,G,G;D	G,G;C	E,(H)(G);C	E,(H)(J);Q	a9;a6:I$16,G,J;D	J,J;C(H)(J),G;I$24,G,F;D	F,F;C	E,(H)(F);I$28,E,F;D	F,F;C	G,(H)(F);C	E,(H)(J);Q	a9;a7:A	g,E
C E,r0+24(FP)
Y(Z)
a8:A	g,E;a9:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn15597(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;U	H,a1;R$0,J;AS	a0;A	32(E),G;A	H,E;Q	a4;a0:A	g,E;Q	a2;a1:A	g,E;a2:
C E,r0+16(FP)
Y(Z)
a3:V$1,J,J;a4:D	H,F;d(G)(F),F;A	F,K;U	K,a8;I$1,H,H;t	F,F;AU$31,F,a7;AU$6,K,a7;Q	a6;a5:I	K,K,K;a6:D	H,F;d(G)(F),F;U	F,a7;I$1,H,H;AM$5,K,a5;a7:R$1,J;AQ	a3;a8:V	E,H,H;R$0,H;z	GT,H,g,E;Q	a2

TEXT ·Fn15599(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;U	H,a2;AM$31,J,a1;U	J,a0;A	32(E),G;Q	a5;a0:A	H,E
C E,r0+16(FP)
Y(Z)
a1:A	g,E;Q	a3;a2:A	g,E;a3:
C E,r0+16(FP)
Y(Z)
a4:V$1,J,J;a5:D	H,F;d(G)(F),F;A	F,K;U	K,aa;I$1,H,H;t	F,M;AU$31,M,a8;w$192,F,F;R$192,F;u	a7;Q	a9;a6:I	K,K,K;I$1,H,H;a7:AU$6,K,a8;D	H,F;t(G)(F),F;AE$64,F;Ah	a6;Q	ab;a8:R$1,J;j	a4;Q	ac;a9:A	g,E
C E,r0+16(FP)
Y(Z)
aa:A	g,E
C E,r0+16(FP)
Y(Z)
ab:A	g,E
C E,r0+16(FP)
Y(Z)
ac:A	H,E;Q	a3

TEXT ·Fn15616(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),F;V$32,F,K;A	32(E),M;C	K,80(E);U	H,a9;U	J,a8;I$4,J,K;D	K,K;C(M)(K),K;R$18,K;u	a1;D	H,G;C(M)(G),G;R$0,G;AS	a0;I$8,H,H;D	H,H;C(M)(H),H;Q	ak;a0:A	g,H;Q	aa;a1:I$16,J,K;D	K,K;A(M)(K),K;V$8,F,P;D	P,P;A	K,(M)(P);I$8,J,K;D	K,K;A(M)(K),K;V$16,F,P;D	P,P;A	K,(M)(P);D	J,K;A(M)(K),K;V$24,F,P;D	P,P;A	K,(M)(P);N	G,a2;A	g,G;Q	a3;a2:I$4,G,K;D	K,K;C(M)(K),K;R$2,K;j	a3;I$20,G,K;D	K,K;C(M)(K),G;a3:C	G,(M)(P);R$24,F;u	a7;V$20,F,G;D	G,G;C(M)(G),G;V$24,F,K;R$18,G;u	a5;D	H,J;C(M)(J),J;R$0,J;AS	a4;I$8,H,H;D	H,H;C(M)(H),H;Q	ah;a4:A	g,H;Q	aa;a5:D	H,G;C(M)(G),P;R$0,P;AS	a6
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,72a;C	K,68a;A	G,80a;A	g,J;A	g,W;Q	ac;a6:A	g,H;Q	aa;a7:A	g,H;Q	aa;a8:A$1,H;Q	aa;a9:A$1,H;aa:C	F,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
ab:I$4,J,J;ac:I$8,H,f;D	f,f;C(M)(f),f;I	f,J,f;D	f,f;C(M)(f),f;I$4,f,T;D	T,T;C(M)(T),T;R$18,T;j	ad;R	K,f;u	af;D	K,T;C(M)(T),T;U	T,ad;D	f,X;C(M)(X),X;R	T,X;j	ad;C	J,64a;C	W,76a;V$12,F,G;D	G,G;C(M)(G),H;I$12,f,G;D	G,G;C(M)(G),J;A E,8a;S(H,J),16a;O ·gcasmFwdFn15581(SB);C 24a,E;N	E,ae
A	m+0(FP),E
A	32(E),M;A	80a,G;C(M)(G),P
C	l0+8(FP),H
C	64a,J;C	72a,F;C	68a,K;C	76a,W;ad:I$1,W,W;R	W,P;AQ	ab;A	g,H;Q	aa;ae:
A	m+0(FP),E
C	72a,F;A$1,H;Q	aa;af:A$1,H;Q	aa;ag:V$1,J,J;I$4,H,H;ah:D	H,G;C(M)(G),G;R	K,G;u	ai;R$1,J;j	ag;A	g,H;Q	aa;ai:A$1,H;Q	aa;aj:V$1,G,G;I$4,H,H;ak:D	H,K;C(M)(K),K;R	K,J;u	al;R$1,G;j	aj;A	g,H;Q	aa;al:A$1,H;Q	aa

TEXT ·Fn15720(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a5;A	32(E),J;I$64,H,G;D	G,G;C(J)(G),G;U	G,a4;I$68,H,F;D	F,F;C(J)(F),F;N	F,a0;A	G,F;a0:I$4,F,G;D	G,G;C(J)(G),G;R$1,G;j	a3;I$16,H,H;D	H,H;C(J)(H),H;R$2,H;u	a2;R$4,H;u	a2;I$44,F,H;D	H,H;C(J)(H),H;N	H,a1;A	g,G;Q	a9;a1:A	g,E;Q	a8;a2:A	g,E;Q	a6;a3:A	g,E;Q	a6;a4:A	g,E;Q	a6;a5:A$-1,E
C E,r0+16(FP)
Y(Z)
a6:
C E,r0+16(FP)
Y(Z)
a7:A	G,E;a8:I$1,E,G;I$24,H,H;D	H,H;C(J)(H),H;N	H,a7;a9:I$48,F,H;V$1,G,G;aa:I$1,G,G;D	H,H;C(J)(H),H;N	H,aa;A	G,E;Q	a6

TEXT ·Fn15840(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;U	H,a1;U	J,a0;A	32(E),F;I$84,H,K;D	K,K;C(F)(K),K;N	K,a4;A$-1,E;Q	a2;a0:A$-1,E;Q	a2;a1:A$-1,E;a2:
C E,r0+16(FP)
Y(Z)
a3:I$1,J,J;a4:D	J,M;d(F)(M),M;R$10,M;AQ	a5;U	M,a6;R$9,M;AN	a3;Q	a7;a5:R$13,M;u	a3;R$32,M;u	a3;Q	a7;a6:A$1,E;Q	a2;a7:
A	E,m+0(FP)
C	H,l0+8(FP)
A$8450980,J;A	H,G;A	K,H;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn15741(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a9;AM$31,E,a8;A$1,E;Q	a2;a8:A	F,E
C	l0+8(FP),H
A$39,J;A$9608182,G;A	g,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn15828(SB)
A	m+0(FP),M
C	40(M),M;U	M,aa;a9:A	g,E
C E,r0+16(FP)
Y(Z)
aa:A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn15891(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	aa;a0:V$32,F,F;C	F,80(E);U	H,a7
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
A$9716496,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a5;A	E,H;A	J,E
C	l2+16(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn15592(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;A	E,H;A$9822789,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn15592(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;A	32(G),X
C	l0+8(FP),H
D	H,c;C(X)(c),c;R$1,c;j	a1;A$3069,J;Q	a2;a1:R$2,c;j	a3;A$1818,J;a2:C	E,116a;A	g,F;A	g,K;A	E,M
C	l1+12(FP),P
A	g,W;A	g,f;A	g,T;A	G,E;A	J,G;A$2,J;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;S(f,T),48a;O ·gcasmFwdFn15894(SB)
A	m+0(FP),E
C	40(E),X;N	X,a5;A	32(E),X;C	116a,E
A	m+0(FP),G
a3:N	E,a4;A	G,E;Q	a7;a4:A	·_consts+16(SB),F;C(X)(F),F;q	56(G),(K,M);s	M,F;AB	a9;I	F<<4,K,F;q(F),(F,v);A	Ty3(SB),H;s	H,F;j	a8;A(v),J;A	E,H;A	G,E;O(J)
A	m+0(FP),J
C	40(J),G;U	G,a6;a5:
Y(Z)
a6:A	J,E;a7:C	80(E),H;I$32,H,H;C	H,80(E)
Y(Z)
a8:A	F,E;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn15900(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),F;D	H,K;A	K,64a;C(F)(K),H;U	H,a0;A	·_consts+16(SB),M;C(F)(M),F;q	56(E),(M,P);s	P,F;AB	a9;I	F<<4,M,F;q(F),(F,v);A	Ty3(SB),M;s	M,F;j	a8;A(v),J;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),G;A	64a,F;C	g,(G)(F)
C	l1+12(FP),J
C	l2+16(FP),G
A	F,K;a0:N	J,a1;N	G,a7;A	g,H;Q	a2;a1:A$8391101,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a4;A	32(J),G;A	64a,F;C	E,(G)(F);A	E,H;A	J,E
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn15592(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;A	32(G),F;A	64a,K;C	E,(F)(K);A	E,H;A$8390771,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn15592(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;A	32(G),F;A	64a,K;C	E,(F)(K)
C	l2+16(FP),H
N	H,a3;A	E,H;A	G,E;a2:A$9542285,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn15592(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;A	32(G),H;Q	a6;a3:A	H,J;A	E,H;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn15592(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a5;a4:A	g,E
C E,r0+24(FP)
Y(Z)
a5:A	32(G),H;a6:A	64a,J;C	E,(H)(J);A	E,G;a7:A	G,E
C E,r0+24(FP)
Y(Z)
a8:A	F,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);AR$0

TEXT ·Fn15940(SB),$160-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;R$14,J;u	a6;R$17,J;j	a5;U	H,a4;U	G,a3;I$4,H,M;D	M,M;C(K)(M),M;R	M,F;j	a0;A$1,J;Q	ag;a0:N	F,a1;A	g,J;Q	ag;a1:N	M,a2;A	g,J;Q	ag;a2:A	F,J;Q	ae;a3:A	g,E
C E,r0+24(FP)
Y(Z)
a4:A	g,E
C E,r0+24(FP)
Y(Z)
a5:A	g,E;Q	ac;a6:N	H,a7;A	g,E;Q	ac;a7:N	G,a8;A	g,E;Q	ac;a8:I$4,H,G;D	G,G;C(K)(G),J;A	F,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn15581(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a9
C	l0+8(FP),K
I$40,K,K;D	K,K;C(F)(K),H;A	G,E
C	l2+16(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn15177(SB);C 24a,E;N	E,ac
A	m+0(FP),E
A	32(E),F;A	E,G;a9:
C	l0+8(FP),J
I$48,J,J;D	J,J;A	J,144a;C(F)(J),H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn15184(SB);C 24a,E;R$2,E;AN	aa;A	g,E;Q	ac;aa:
A	m+0(FP),E
A	32(E),G;A	144a,F;C(G)(F),H
C	l3+20(FP),G
R$0,G;A$9582942,F;z	NE,G,F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn15177(SB);C 24a,E;N	E,ab;A	g,E;Q	ac;ab:
A	m+0(FP),G
A	32(G),F;I$52,E,K;D	K,K;C(F)(K),K;I$40,K,K;D	K,K;C(F)(K),H;A	G,E
C	l2+16(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn15177(SB);C 24a,E;ac:
C E,r0+24(FP)
Y(Z)
ad:I$1,F,F;I$1,M,M;ae:D	F,P;d(K)(P),P;D	M,W;d(K)(W),W;R	P,W;j	af;N	P,ad;A	J,F;A$1,J;Q	ag;af:A	J,F;A	g,J;ag:U	J,aj;I$56,H,M;D	M,M;C(K)(M),M;N	M,ah;A	g,M;Q	c3;ah:I$4,M,P;D	P,P;C(K)(P),P;N	P,ai;A	g,M;Q	c3;ai:I$16,M,W;D	W,W;C(K)(W),W;D	G,f;d(K)(f),f;A$15104,T;AD	T,W,T;AL$17,W,W;U	f,bq;I$1,G,X;Q	c5;aj:I$48,H,M;D	M,M;C(K)(M),M;N	M,ak;A$-1,P;Q	al;ak:I$8,M,P;D	P,P;C(K)(P),P;al:R$2,P;Ah	aq;N	F,am;A$9582942,F;am:N	M,an;A$81,X;A	g,F;Q	b4;an:N	F,ao;A$81,X;A	g,F;Q	b4;ao:I$4,M,P;D	P,P;C(K)(P),P;N	P,ap;A$81,X;A	g,F;Q	b4;ap:I$16,M,W;D	W,W;C(K)(W),W;D	F,f;d(K)(f),f;A$15104,T;AD	T,W,T;AL$17,W,W;U	f,ar;I$1,F,X;Q	bp;aq:A	g,E
C E,r0+24(FP)
Y(Z)
ar:D	M,f;C(K)(f),f;A$81,X;AZ	T,X,c;I	T<<3,T,T;I	W,T,W;V$1,P,P;AL$25,W,W;I	W<<2,W,W;I	c,W,W;AL$25,W,W;I	W<<2,W,W;AD	W,c,T;AL$18,W,c;I	c,T,T;AD	W,T,W;AL$6,T,c;I	c,W,W;AD	W,T,T;AL$27,W,c;I	c,T,T;AD	W,T,W;AL$8,T,T;I	T,W,W;w	W,P,T;AW$2,T,c;I	c<<2,c,c;I	c,f,c;D	c,k;C(K)(k),k;N	k,as;A	g,F;Q	b4;as:C	M,120a;C	f,116a;C	W,112a;C	P,132a;C	T,108a;C	F,64a;A	g,H;Q	au;at:A	n,k;A	l,H;au:AO$-2147483648,W,n;R	n,k;j	ay;C	c,72a;C	H,128a;I$4,c,k;D	k,k;I$12,M,n;D	n,n;C(K)(k),k;C(K)(n),n;U	n,av;R	k,F;j	av;I$8,c,n;D	n,n;C(K)(n),n;N	n,av;I$12,c,n;D	n,n;C(K)(n),n;U	n,b3;av:A	k,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,aw;A	G,E;C	128a,H
C	l2+16(FP),G
C	120a,M;C	132a,P;C	112a,W;C	116a,f;C	108a,T;A$81,X;C	72a,c;A	F,K;C	64a,F;Q	ay;aw:C	72a,K;I$8,K,M;D	M,M;C(F)(M),M;U	M,ax;A	G,E;C	128a,H
C	l2+16(FP),G
C	120a,M;C	132a,P;C	112a,W;C	116a,f;C	108a,T;A$81,X;A	K,c;A	F,K;C	64a,F;Q	ay;ax:I$12,K,M;D	M,M;C(F)(M),M;U	M,b2;A	G,E;C	128a,H
C	l2+16(FP),G
C	120a,M;C	132a,P;C	112a,W;C	116a,f;C	108a,T;A$81,X;A	K,c;A	F,K;C	64a,F;ay:I	H,T,k;I$1,k,n;AY	P,n;u	az;I$20,c,c;Q	b0;az:A	f,c;b0:D	c,n;C(K)(n),n;U	n,b1;I$1,H,l;V	n,k,k;I$1,k,k;w	P,k,k;R	l,k;AB	at;A	g,F;Q	b4;b1:A	g,F;Q	b4;b2:A	G,E
C	l2+16(FP),G
A$81,X;A	K,c;A	F,K;b3:I$16,c,F;D	F,F;C(K)(F),F;b4:U	F,b7;I$52,F,F;D	F,F;C(K)(F),F;I$56,F,F;D	F,F;C(K)(F),F;U	F,b6;I$4,F,M;D	M,M;C(K)(M),M;U	M,b5;I$16,F,P;D	P,P;C(K)(P),P;D	G,W;d(K)(W),W;A$15104,f;AD	f,P,f;AL$17,P,P;U	W,b9;I$1,G,T;Q	bn;b5:A	g,E;Q	b8;b6:A	g,E;Q	b8;b7:A	g,E;Q	ac;b8:
C E,r0+24(FP)
Y(Z)
b9:D	F,W;C(K)(W),W;AZ	f,X,T;I	f<<3,f,f;I	P,f,P;V$1,M,M;AL$25,P,P;I	P<<2,P,P;I	P,T,P;AL$25,P,P;I	P<<2,P,P;AD	P,T,f;AL$18,P,T;I	T,f,f;AD	P,f,P;AL$6,f,T;I	T,P,P;AD	P,f,f;AL$27,P,T;I	T,f,f;AD	P,f,P;AL$8,f,f;I	f,P,P;w	P,M,f;AW$2,f,T;I	T<<2,T,T;I	T,W,T;D	T,X;C(K)(X),X;U	X,ba;C	F,56a;C	W,84a;C	P,80a;C	M,124a;C	f,76a;A	g,H;Q	bc;ba:A	g,E;Q	b8;bb:A	c,X;A	k,H;bc:AO$-2147483648,P,c;R	c,X;j	bg;C	T,68a;C	H,104a;I$4,T,X;D	X,X;I$12,F,c;D	c,c;C(K)(X),X;C(K)(c),c;U	c,bd;R	X,G;j	bd;I$8,T,c;D	c,c;C(K)(c),c;N	c,bd;I$12,T,c;D	c,c;C(K)(c),c;U	c,bk;bd:A	X,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,be;A	G,E;C	104a,H
C	l2+16(FP),G
C	124a,M;C	80a,P;C	84a,W;C	76a,f;C	68a,T;A	F,K;C	56a,F;Q	bg;be:C	68a,K;I$8,K,M;D	M,M;C(F)(M),M;U	M,bf;A	G,E;C	104a,H
C	l2+16(FP),G
C	124a,M;C	80a,P;C	84a,W;C	76a,f;A	K,T;A	F,K;C	56a,F;Q	bg;bf:I$12,K,M;D	M,M;C(F)(M),M;U	M,bl;A	G,E;C	104a,H
C	l2+16(FP),G
C	124a,M;C	80a,P;C	84a,W;C	76a,f;A	K,T;A	F,K;C	56a,F;bg:I	H,f,X;I$1,X,c;AY	M,c;u	bh;I$20,T,T;Q	bi;bh:A	W,T;bi:D	T,c;C(K)(c),c;U	c,bj;I$1,H,k;V	c,X,X;I$1,X,X;w	M,X,X;R	k,X;AB	bb;A	g,E;Q	b8;bj:A	g,E;Q	b8;bk:A	K,F;A	T,K;bl:I$16,K,H;D	H,H;C(F)(H),E;Q	b8;bm:I$1,T,T;A	f,H;A	W,f;A	H,W;bn:w$255,W,W;I	f,W,W;I	W<<3,W,W;I	P,W,P;D	T,f;d(K)(f),f;AL$25,P,P;I	P<<2,P,P;N	f,bm;A	W,f;Q	b9;bo:I$1,X,X;A	T,H;A	f,T;A	H,f;bp:w$255,f,f;I	T,f,f;I	f<<3,f,f;I	W,f,W;D	X,T;d(K)(T),T;AL$25,W,W;I	W<<2,W,W;N	T,bo;A	f,T;Q	ar;bq:D	M,f;C(K)(f),f;A$81,X;AZ	T,X,c;I	T<<3,T,T;I	W,T,W;V$1,P,P;AL$25,W,W;I	W<<2,W,W;I	W,c,W;AL$25,W,W;I	W<<2,W,W;AD	W,c,T;AL$18,W,c;I	c,T,T;AD	W,T,W;AL$6,T,c;I	c,W,W;AD	W,T,T;AL$27,W,c;I	c,T,T;AD	W,T,W;AL$8,T,T;I	T,W,W;w	W,P,T;AW$2,T,c;I	c<<2,c,c;I	f,c,c;D	c,k;C(K)(k),k;N	k,br;A	g,M;Q	c3;br:C	M,60a;C	f,100a;C	W,96a;C	P,140a;C	T,92a;A	g,J;Q	bt;bs:A	n,k;A	l,J;bt:AO$-2147483648,W,n;R	n,k;j	bx;C	c,88a;C	J,136a;I$4,c,k;D	k,k;I$12,M,n;D	n,n;C(K)(k),k;C(K)(n),n;U	n,bu;R	k,G;j	bu;I$8,c,n;D	n,n;C(K)(n),n;N	n,bu;I$12,c,n;D	n,n;C(K)(n),n;U	n,c2;bu:A	k,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,bv;A	G,E
C	l0+8(FP),H
C	136a,J
C	l2+16(FP),G
C	60a,M;C	140a,P;C	96a,W;C	100a,f;C	92a,T;A$81,X;C	88a,c;A	F,K
C	l3+20(FP),F
Q	bx;bv:C	88a,K;I$8,K,M;D	M,M;C(F)(M),M;U	M,bw;A	G,E
C	l0+8(FP),H
C	136a,J
C	l2+16(FP),G
C	60a,M;C	140a,P;C	96a,W;C	100a,f;C	92a,T;A$81,X;A	K,c;A	F,K
C	l3+20(FP),F
Q	bx;bw:I$12,K,M;D	M,M;C(F)(M),M;U	M,c1;A	G,E
C	l0+8(FP),H
C	136a,J
C	l2+16(FP),G
C	60a,M;C	140a,P;C	96a,W;C	100a,f;C	92a,T;A$81,X;A	K,c;A	F,K
C	l3+20(FP),F
bx:I	J,T,k;I$1,k,n;AY	P,n;u	by;I$20,c,c;Q	bz;by:A	f,c;bz:D	c,n;C(K)(n),n;U	n,c0;I$1,J,l;V	n,k,k;I$1,k,k;w	P,k,k;R	l,k;AB	bs;A	g,M;Q	c3;c0:A	g,M;Q	c3;c1:A	G,E
C	l0+8(FP),H
C	l2+16(FP),G
A$81,X;A	K,c;A	F,K
C	l3+20(FP),F
c2:I$16,c,M;D	M,M;C(K)(M),M;c3:U	M,aj;A	M,E;Q	ac;c4:I$1,X,X;A	T,J;A	f,T;A	J,f;c5:w$255,f,f;I	T,f,f;I	f<<3,f,f;I	W,f,W;D	X,T;d(K)(T),T;AL$25,W,W;I	W<<2,W,W;N	T,c4;A	f,T;Q	bq

TEXT ·Fn15963(SB),$80-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;I$176,H,M;D	M,M;C(K)(M),P;AE$1,P;u	a1;I$96,H,W;D	W,W;C(K)(W),f;R	P,f;AQ	a0;A$-1,P;C	P,(K)(M);Q	a1;a0:V$1,f,E;C	E,(K)(W)
Y(Z)
a1:I$108,H,M;D	M,M;C(K)(M),M;I$12,M,P;D	P,P;C(K)(P),P;R	P,J;j	a2;A$1,J;Q	a7;a2:N	P,a3;A	g,J;Q	a7;a3:N	J,a5;A	g,J;Q	a7;a4:I$1,P,P;I$1,J,J;a5:D	P,W;d(K)(W),W;D	J,f;d(K)(f),f;R	W,f;j	a6;N	W,a4;A$1,J;Q	a7;a6:A	g,J;a7:
A	E,m+0(FP)
C	H,l0+8(FP)
U	J,aa;I$16,M,M;D	M,M;C(K)(M),M;R	M,F;u	a9;U	M,a8;N	F,ah;A	g,J;Q	af;a8:A	g,J;Q	af;a9:A$1,J;Q	af;aa:A$8603626,J;A$8831898,G;A E,8a;S(H,J),16a;C G,24a;O ·Fn15891(SB)
A	m+0(FP),E
C	40(E),F;N	F,ac;ab:
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn15960(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,ac;AU$31,E,ae;A	J,E
C	l0+8(FP),H
A$8603626,J;A$9554963,G;A E,8a;S(H,J),16a;C G,24a;O ·Fn15891(SB)
A	m+0(FP),F
C	40(F),K;U	K,ad;ac:
Y(Z)
ad:A	32(F),E
C	l0+8(FP),H
I$52,H,J;D	J,J;A$-1,G;C	G,(E)(J);I$40,H,H;D	H,H;C(E)(H),H;U	H,ae;I$212,H,J;D	J,J;A$2,G;C	G,(E)(J);I$84,H,J;D	J,J;C(E)(J),G;N	G,ae;I$388,H,G;D	G,G;A$111,F;C	F,(E)(G);C	F,(E)(J);I$12,H,H;D	H,H;C	g,(E)(H);ae:
Y(Z)
af:N	J,ab;Q	aa;ag:I$1,M,M;I$1,F,F;ah:D	M,P;d(K)(P),P;D	F,W;d(K)(W),W;R	P,W;j	ai;N	P,ag;A$1,J;Q	af;ai:A	g,J;Q	af

TEXT ·Fn16069(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;D	J,F;D	H,K;C(G)(K),K;C	K,60a;I$1,K,H;C	H,56a;C(G)(F),G;C	G,68a;A$9433450,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,a0
A	m+0(FP),E
A	32(E),G;Q	a1;a0:C	68a,G;I$1,G,H
A	m+0(FP),E
A$9433450,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,a4
A	m+0(FP),E
A	32(E),G;a1:C	60a,F;D	F,F;d(G)(F),F;C	68a,K;D	K,M;d(G)(M),M;R	F,M;j	a3
C	l0+8(FP),M
I$4,M,M;D	M,M;C(G)(M),M
C	l1+12(FP),P
I$4,P,P;D	P,P;C(G)(P),G;R$45,F;A$-1,F;A$1,P;z	EQ,F,P,F;R	M,G;u	a2;V	G,M,H;AZ	H,F,E
C E,r0+16(FP)
Y(Z)
a2:C	F,64a;I$1,K,J;C	56a,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E;C	64a,G;AZ	E,G,E
C E,r0+16(FP)
Y(Z)
a3:V	F,M,E
C E,r0+16(FP)
Y(Z)
a4:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn16281(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a2;A	32(E),J;D	H,G;C(J)(G),G;N	G,a2
A	E,m+0(FP)
C	H,l0+8(FP)
I$940,H,G;D	G,G;A	G,80a;C(J)(G),F;U	F,a0;A E,8a;C H,16a;O ·gcasmFwdFn16282(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;A	32(E),J;A	80a,G;C(J)(G),G;I$272,G,G;D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn16307(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;A	32(E),J;A	80a,G;C(J)(G),G;I$276,G,G;D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn16307(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;A	32(E),J
C	l0+8(FP),H
A	80a,G;a0:I$2776,H,F;D	F,F;C(J)(F),J;U	J,a1;A	F,72a;I$2708,H,H;A E,8a;C H,16a;O ·gcasmFwdFn16659(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;A	32(E),J;A	72a,G;C(J)(G),G;I$4,G,G;D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn16307(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;A	32(E),F;A	72a,K;C(F)(K),H;A$9135660,J;A$47,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),J;A	72a,G;C	g,(J)(G)
C	l0+8(FP),H
a1:A E,8a;C H,16a;O ·gcasmFwdFn16323(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;A	32(E),F;A	80a,K;C(F)(K),H;A$9134311,J;A$161,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),K;N	K,a3;A	32(F),E;A	80a,H;C	g,(E)(H);a2:
Y(Z)
a3:
Y(Z)

TEXT ·Fn16457(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),K;V$16,K,M;A	32(E),P;C	M,80(E);U	H,a0;D	H,M;C(P)(M),M;R$0,M;z	EQ,H,g,M;Q	a1;a0:A	g,M;a1:
A	E,m+0(FP)
C	K,64a;AU$31,G,a3;C	M,68a;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9133944,H;A$2479,J;A$9089741,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$20,H;A$271,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;N	M,a4;C	68a,E;N	E,a2;C	64a,J;A$-1,H;Q	a6;a2:A	32(K),H;I$124,E,J;D	J,J;A$1,G;C	G,(H)(J);C	64a,J;A$-1,H;Q	a6;a3:V$4,K,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn16453(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a5;a4:A	g,E
C E,r0+24(FP)
Y(Z)
a5:A	32(K),H;C	64a,J;V$4,J,G;D	G,G;C(H)(G),H;R$0,E;z	GT,H,E,H;a6:C	J,80(K);A	H,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn16460(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),K;V$16,K,M;A	32(E),P;C	M,80(E);U	H,a0;D	H,M;C(P)(M),M;R$0,M;z	EQ,H,g,M;Q	a1;a0:A	g,M;a1:
A	E,m+0(FP)
C	K,64a;AU$31,G,a3;C	M,68a;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9133944,H;A$2821,J;A$8889860,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$20,H;A$271,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;N	M,a4;C	68a,E;N	E,a2;C	64a,J;A$-1,H;Q	a6;a2:A	32(K),H;I$124,E,J;D	J,J;A$1,G;C	G,(H)(J);C	64a,J;A$-1,H;Q	a6;a3:V$4,K,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn16459(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a5;a4:A	g,E
C E,r0+24(FP)
Y(Z)
a5:A	32(K),H;C	64a,J;V$4,J,G;D	G,G;C(H)(G),H;R$0,E;z	GT,H,E,H;a6:C	J,80(K);A	H,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn16539(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;N	H,a0;A	g,E;Q	a5;a0:A	32(E),K;D	H,M;C(K)(M),K;U	K,a1;A	g,E;Q	a5;a1:
A	E,m+0(FP)
N	J,a2;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9134436,H;A$41,J;A$8897613,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$20,H;A$786690,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a4;A	g,E
C E,r0+16(FP)
Y(Z)
a2:
C	H,l0+8(FP)
C	J,l1+12(FP)
A	J,G;A$1,F;A	g,J;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn16638(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a4;R$1,E;u	a3;C	E,68a;A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9134436,H;A$47,J;A$8897613,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$20,H;C	68a,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a4;A	g,E
C E,r0+16(FP)
Y(Z)
a3:A	32(K),F
C	l0+8(FP),M
I$1784,M,P;D	P,P;C(F)(P),H;I$4,M,M;D	M,M;C(F)(M),G;A	K,E
C	l1+12(FP),J
A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn16540(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;U	F,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn16631(SB),$144-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),F;A$9328761,K;Q	a1;a0:C	124a,M;I$1,M,M;C	104a,P;I$1,P,K;A	J,E;A	G,F;A	M,G;a1:C	G,124a;C	K,104a;D	G,J;A	J,128a;t(F)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,100a
A	m+0(FP),E
A	32(E),J;C	104a,G;D	G,G;t(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	100a,F;R	F,E;j	a2;A	128a,K;d(G)(K),K;N	K,a0;A	F,E;Q	a3;a2:A	E,H;A	F,E;A	H,F;a3:R	F,E;u	a4
C	l2+16(FP),E
A$9207618,H;Q	a6;a4:
C	l0+8(FP),E
D	E,E;A$6,H;C	H,(G)(E)
Y(Z)
a5:C	120a,F;I$1,F,E;C	96a,F;I$1,F,H;a6:C	E,120a;C	H,96a;D	E,F;A	F,128a;t(G)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,92a
A	m+0(FP),E
A	32(E),J;C	96a,G;D	G,G;t(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	92a,F;R	F,E;j	a7;A	128a,K;d(G)(K),K;N	K,a5;A	F,E;Q	a8;a7:A	E,H;A	F,E;A	H,F;a8:R	F,E;u	a9
C	l2+16(FP),E
A$9207622,H;Q	ab;a9:
C	l0+8(FP),E
D	E,E;A$912,H;C	H,(G)(E)
Y(Z)
aa:C	116a,F;I$1,F,E;C	88a,F;I$1,F,H;ab:C	E,116a;C	H,88a;D	E,F;A	F,128a;t(G)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,84a
A	m+0(FP),E
A	32(E),J;C	88a,G;D	G,G;t(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	84a,F;R	F,E;j	ac;A	128a,K;d(G)(K),K;N	K,aa;A	F,E;Q	ad;ac:A	E,H;A	F,E;A	H,F;ad:R	F,E;u	a9
C	l2+16(FP),E
A$9328846,H;Q	af;ae:C	112a,F;I$1,F,E;C	80a,F;I$1,F,H;af:C	E,112a;C	H,80a;D	E,F;A	F,128a;t(G)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,76a
A	m+0(FP),E
A	32(E),J;C	80a,G;D	G,G;t(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	76a,F;R	F,E;j	ag;A	128a,K;d(G)(K),K;N	K,ae;A	F,E;Q	ah;ag:A	E,H;A	F,E;A	H,F;ah:R	F,E;u	ai
C	l2+16(FP),E
A$9328844,H;Q	ak;ai:
C	l0+8(FP),E
D	E,E;A$116,H;C	H,(G)(E)
Y(Z)
aj:C	108a,F;I$1,F,E;C	72a,F;I$1,F,H;ak:C	E,108a;C	H,72a;D	E,F;A	F,128a;t(G)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,68a
A	m+0(FP),E
A	32(E),J;C	72a,G;D	G,G;t(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	68a,F;R	F,E;j	al;A	128a,K;d(G)(K),K;N	K,aj;A	F,E;Q	am;al:A	E,H;A	F,E;A	H,F;am:R	F,E;u	aq;A	J,E
C	l2+16(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn19060(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,an;A	32(J),G
C	l1+12(FP),F
D	F,F;C	E,(G)(F);N	E,ap;A	F,128a;A	J,E
C	l2+16(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn19061(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,ao;an:
Y(Z)
ao:A	32(J),H;A	128a,J;C	E,(H)(J);ap:
Y(Z)
aq:
C	l0+8(FP),E
D	E,E;A$408,H;C	H,(G)(E)
Y(Z)

TEXT ·Fn16755(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),J;I$60,H,F;D	F,F;C(J)(F),F;N	F,a3;I$2008,H,F;D	F,F;A(J)(F),J;AU$2,J,a0;A$1,E;Q	aa;a0:U	G,a1;A$1,E;Q	aa;a1:AU$18,J,a2;A$1,E;Q	aa;a2:A$1183,J;Q	a7;a3:I$2608,H,F;D	F,F;C(J)(F),F;N	F,a4;A$1,E;Q	aa;a4:U	G,a5;A$1,E;Q	aa;a5:I$2008,H,G;D	G,G;A(J)(G),J;AU$18,J,a6;A$1,E;Q	aa;a6:A$1195,J;a7:
A	E,m+0(FP)
C	J,84a;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a8;A$9123030,H;C	84a,J;A$8894663,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a8
C	l0+8(FP),H
A$40,J;A$338,G;A	g,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),M
C	40(M),M;U	M,a9;a8:A	g,E
C E,r0+24(FP)
Y(Z)
a9:A	g,E;aa:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn16758(SB),$48-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	ac;a0:A	32(E),F;V$32,G,G;C	G,80(E);I$1896,H,G;D	G,G;C(F)(G),K;U	K,a7;I$768,K,K;D	K,K;d(F)(K),M;R$255,M;j	a1;t	g,(F)(K);Q	a7;a1:V$1,M,K;w$255,K,K;R$3,K;AV	a7;I$2728,H,K;D	K,K;I$2720,H,P;D	P,P;C(F)(P),P;I$80,P,P;D	P,P;C(F)(P),P;q	56(E),(W,f);C	M,M;w$31,M,M;C(F)(K),F;A$256,K;AW	M,K,J;s	f,P;AB	ab;I	P<<4,W,K;q(K),(K,v);A	Ty10(SB),M;s	M,K;j	aa
A	E,m+0(FP)
C	H,l0+8(FP)
A	G,32a;A(v),G;A	F,H;O(G)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),G
C	l0+8(FP),F
I$2724,F,K;D	K,K;C(G)(K),K;I$80,K,K;D	K,K;I$2732,F,M;D	M,M;C(G)(K),K;C(G)(M),H;A	32a,M;C(G)(M),M;U	M,a2;I$768,M,M;D	M,M;d(G)(M),M;V$1,M,P;w$255,P,P;R$3,P;Ad	a3;a2:I$2044,F,F;D	F,F;C(G)(F),G;Q	a4;a3:C	M,F;w$31,F,F;A$256,M;AW	F,M,G;a4:q	56(E),(F,M);s	M,K;AB	a9;I	K<<4,F,F;q(F),(F,v);A	Ty10(SB),K;s	K,F;j	a8;A(v),F;A	G,J;O(F)
A	m+0(FP),G
C	40(G),F;U	F,a6;a5:A	g,E
C E,r0+24(FP)
Y(Z)
a6:A	G,E;a7:C	80(E),H;I$32,H,H;C	H,80(E);A$1,E
C E,r0+24(FP)
Y(Z)
a8:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:AR$0;Q	ac

TEXT ·Fn16786(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),F;I$60,H,K;D	K,K;C(F)(K),K;U	K,a4;N	H,a0;A	g,K;Q	a2;a0:D	H,K;C(F)(K),K;U	K,a1;A	g,K;Q	a2;a1:I$2000,H,K;D	K,K;C(F)(K),K;N	K,a2;I$4,H,K;D	K,K;C(F)(K),K;I$184,K,K;D	K,K;C(F)(K),K;a2:U	K,a4;C	K,96a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;U	E,a3;A	J,E
C	l0+8(FP),H
C	l1+12(FP),J
C	96a,K;A	G,F;Q	a7;a3:A	J,E
C	l0+8(FP),H
C	l1+12(FP),J
A	G,F;a4:N	H,a5;A	g,K;Q	a7;a5:D	H,K;C(F)(K),K;U	K,a6;A	g,K;Q	a7;a6:I$1996,H,K;D	K,K;C(F)(K),K;N	K,a7;I$4,H,K;D	K,K;C(F)(K),K;I$180,K,K;D	K,K;C(F)(K),K;a7:N	K,a8;A$2,E;Q	af;a8:D	K,M;C(F)(M),F;N	F,a9;A$2,E;Q	af;a9:C	K,100a;A	J,H;A$47,J;A$2,G;A E,8a;C H,16a;A J,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,ad;N	E,aa;A$1567,E;Q	ac;aa:A	F,E
C	l1+12(FP),H
A$2,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn18859(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,ad;N	E,ab;A	G,F;A$1567,E;Q	ac;ab:A	G,E
C	l0+8(FP),H
C	100a,J
C	l1+12(FP),G
A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn16969(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,ad;U	E,ah;A	F,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn18860(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,ad;N	E,ag;A	J,F;A$1577,E;ac:C	E,92a;A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,ad;A$9123030,H;C	92a,J;A$8594439,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,ad
C	l0+8(FP),H
A$80,J;A$786691,G;A	g,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),M
C	40(M),M;U	M,ae;ad:A	g,E
C E,r0+32(FP)
Y(Z)
ae:A	g,E;af:
C E,r0+32(FP)
Y(Z)
ag:A$1,E
C E,r0+32(FP)
Y(Z)
ah:A	g,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn16868(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),F;I$2576,H,K;D	K,K;C(F)(K),K;R$1,K;u	a0;A$2,E;Q	a7;a0:
C	H,l0+8(FP)
I$952,H,K;D	K,K;C(F)(K),K;U	K,a3;I$12,H,K;D	K,K;C(F)(K),K;I$116,K,M;D	M,M;C(F)(M),M;I$40,M,M;D	M,M;d(F)(M),M;AU$3,M,a1;A$2,E;Q	a7;a1:D	K,K;C(F)(K),F;R$772,F;AN	a2;A$2,E;Q	a7;a2:R$65536,F;j	a3;A$2,E;Q	a7;a3:
A	E,m+0(FP)
C	J,l1+12(FP)
A	J,H;A	g,J;A$2,G;A E,8a;C H,16a;A J,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;U	E,a4;A	F,E
C	l1+12(FP),H
A	g,J;A$2,G;A E,8a;C H,16a;A J,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;U	E,a4;A$1,E;Q	a7;a4:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;A$9123752,H;A$1621,J;A$8935591,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5
C	l0+8(FP),H
A$80,J;A$786691,G;A	g,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),M
C	40(M),M;U	M,a6;a5:A	g,E
C E,r0+32(FP)
Y(Z)
a6:A	g,E;a7:
C E,r0+32(FP)
Y(Z)

TEXT ·Fn1720(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),F;I$4,H,K;D	K,K;A	K,80a;C(F)(K),M;N	M,a0;A	·_consts+24(SB),M;C(F)(M),F;Q	a3;a0:I$24,M,M;D	M,M;d(F)(M),M;w$255,M,M;R$2,M;j	a1;A$27972648,M;Q	a2;a1:A$27972584,M;a2:D	M,M;C(F)(M),F;a3:
A	E,m+0(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
A	J,H;A	G,J;A	F,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn1721(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a8;N	E,a9;A	32(F),K
C	l0+8(FP),E
N	E,a4;A	g,M;Q	a6;a4:D	E,M;C(K)(M),M;N	M,a5;A	g,M;Q	a6;a5:D	M,M;C(K)(M),M;a6:A	80a,P;C(K)(P),H;U	H,a7;I$8,H,W;D	W,W;C(K)(W),f;AE$1,f;u	a7;I$1,f,f;C	f,(K)(W);a7:C	M,76a;A	F,E;A	M,J
C	l1+12(FP),G
C	l2+16(FP),F
A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn1715(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a8;U	E,a9;A	32(K),M;A	80a,P;C(M)(P),H;A	E,J;C	76a,G;A	g,F;A	K,E;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn1717(SB);C 32a,E
A	m+0(FP),K
C	40(K),K;U	K,a9;a8:
Y(Z)
a9:
Y(Z)

TEXT ·Fn17590(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	J,H;A$9137603,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn17250(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;N	E,a1;A	G,E;A E,8a;O ·gcasmFwdFn17921(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a2;C	E,80a;A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;C	80a,F;R$0,F;A$2147483647,K;A$8388607,M;z	LT,K,M,K;w	K,F,F;R$128,F;j	a0;A$9130627,H;A$179,J;A$9077761,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A$14,H;A$114,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a2;A	g,E
C E,r0+24(FP)
Y(Z)
a0:A$9130627,H;A$181,J;A$9077761,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A$14,H;A$524290,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a2;A	g,E
C E,r0+24(FP)
Y(Z)
a1:C	E,84a
C	l0+8(FP),H
A	E,J;A	G,E
C	l2+16(FP),G
A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17580(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;C	E,76a;A	F,E;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn17198(SB);C 24a,E
A	m+0(FP),J
C	40(J),J;U	J,a3;a2:A	g,E
C E,r0+24(FP)
Y(Z)
a3:C	76a,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn17592(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),F;C	F,76a;V$16,F,F;C	F,84a;C	F,80(E);A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17569(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;N	E,a3;C	E,80a;A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a1
C	l0+8(FP),H
N	H,a0;A$9134044,H;A$313,J;A$8847020,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A$14,H;A$106,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;N	M,a1;C	80a,E;A	K,F;Q	a3;a0:A$9134044,H;A$316,J;A$8847020,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),K;C	76a,M;V$12,M,M;D	M,M
C	l2+16(FP),P
C	P,(K)(M);C	84a,F;D	F,M
C	l1+12(FP),P
R$0,P;A$9844351,W;z	NE,P,W,P;C	P,(K)(M);A$14,H;A$108,J;A$8607876,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;U	M,a2;a1:A	g,E
C E,r0+24(FP)
Y(Z)
a2:C	80a,E;A	K,F;a3:C	76a,H;C	H,80(F)
C E,r0+24(FP)
Y(Z)

TEXT ·Fn1767(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),J;C	96(E),G;V	G,J,G;A	32(E),F;R$65536,G;Ah	a0;V$32,J,J;C	J,80(E);U	H,a2
A	E,m+0(FP)
Q	a4;a0:O Hp0(SB);a1:AR$0;Q	a1;a2:C	80(E),H;I$32,H,H;C	H,80(E)
Y(Z)
a3:A	J,H;a4:I$24,H,J;D	J,J;C(F)(J),J;C	J,40a;D	H,G;C(F)(G),G;U	G,a5;I$8,G,G;D	G,G;C(F)(G),G;N	G,a9;a5:I$4,H,G;D	G,G;C(F)(G),K;R$5,K;u	aa;C	H,44a;A	G,48a;I$12,H,J;D	J,J;C(F)(J),H;A E,8a;C H,16a;O ·Fn1767(SB)
A	m+0(FP),E
C	40(E),J;N	J,ab;A	32(E),J;A	48a,G;C(J)(G),G;A	G,F;w$31,F,F;A$1,K;AW	F,K,F;A$214028,K;AY	K,F;u	a6;R$17,G;AG	LS,G;Q	a7;a6:A	g,G;a7:U	G,a8;A	J,F;C	40a,J;Q	aa;a8:C	44a,G;I$44,G,G;D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·Fn1767(SB)
A	m+0(FP),E
C	40(E),J;N	J,ab;A	32(E),F;C	40a,J;Q	aa;a9:A E,8a;C H,16a;O ·gcasmFwdFn15401(SB)
A	m+0(FP),E
C	40(E),J;N	J,ab;A	32(E),F;C	40a,J;aa:N	J,a3;Q	a2;ab:
Y(Z)

TEXT ·Fn17729(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a2;A	32(E),G;I$8,H,F;D	F,F;C(G)(F),F;U	F,a2;D	H,F;C(G)(F),F;I$32,F,F;D	F,F;C(G)(F),G;U	G,a0;q	56(E),(F,K);s	K,G;AB	a6;I	G<<4,F,G;q(G),(G,v);A	Ty9(SB),F;s	F,G;j	a5
C	H,l0+8(FP)
A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a3;R$1,E;j	a1;A	32(J),H
C	l0+8(FP),J
I$52,J,J;D	J,J;C(H)(J),G;I$1,G,G;C	G,(H)(J);A$1,E
C E,r0+16(FP)
Y(Z)
a0:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9118823,H;A$202,J;A$8413865,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$16,H;A$152,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a3;A	g,E;a1:
C E,r0+16(FP)
Y(Z)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9118823,H;A$190,J;A$8413865,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$16,H;A$786690,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a4;a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);AR$0

TEXT ·Fn18001(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
t(E),AP;A$24,H;A$9121063,J;A$107,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;N	E,a0;A	g,E;Q	a7;a0:C	E,76a;A	32(F),K;I$8,E,M;D	M,M;A	M,80a;C(K)(M),P;AO$1,P,P;C	P,(K)(M);A	E,H
C	l4+24(FP),J
A	g,G;A	F,E;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17987(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;N	E,a1;A	32(F),G;A	g,K;Q	a3;a1:A	F,E;C	76a,H
C	l0+8(FP),J
C	l1+12(FP),G
A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17992(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;N	E,a2;A	32(F),G;A	g,K;Q	a3;a2:A	F,E;C	76a,H
C	l2+16(FP),J
C	l3+20(FP),G
A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17994(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;A	32(F),G;R$0,E;AG	NE,K;a3:C	K,72a;A	80a,M;C(G)(M),M;AM$10,M,a4;C	76a,J;I$12,J,J;D	J,J;A	J,80a;C(G)(J),H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn18622(SB)
A	m+0(FP),E
C	40(E),J;N	J,a5;A	32(E),G;A	80a,F;C	g,(G)(F);A	E,F;a4:A	F,E;C	76a,H;A	g,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn17980(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;C	76a,H;A$24,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn18832(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;C	76a,H;A$9121063,J;A$116,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,a6;a5:A	g,E
C E,r0+32(FP)
Y(Z)
a6:C	72a,E;a7:
C E,r0+32(FP)
Y(Z)

TEXT ·Fn18056(SB),$128-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
A	32(E),f;C	80(E),T;C	T,108a;V$64,T,X;C	X,80(E);V$20,T,X;D	X,X;A	X,112a;C	g,(f)(X);V$40,T,X;D	X,X;C	H,(f)(X);V$40,T,H;A	J,G;A	g,F;A	P,W;A	g,J;A	M,P;A	K,M;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·gcasmFwdFn18052(SB);C 48a,E
A	m+0(FP),E
C	40(E),f;N	f,a1;A	32(E),F;C	108a,K;V$44,K,M;D	M,M
C	l3+20(FP),P
C	P,(F)(M);V$48,K,M;D	M,M
C	l2+16(FP),P
C	P,(F)(M);V$52,K,M;D	M,M
C	l1+12(FP),P
C	P,(F)(M);A	112a,M;C(F)(M),H;U	H,a0;V$52,K,G;A$11331,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn19226(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;a0:
C	l0+8(FP),H
A	g,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn18739(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;C	108a,F;V$52,F,F;A	E,H;A$11331,J;A	G,E;A	F,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn19226(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),J;A	112a,G;C(J)(G),H;U	H,a3;A E,8a;C H,16a;O ·gcasmFwdFn19216(SB)
A	m+0(FP),J
C	40(J),G;U	G,a2;a1:
Y(Z)
a2:A	J,E;a3:C	108a,H;C	H,80(E)
Y(Z)

TEXT ·Fn1809(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;A E,8a;C H,16a;O ·gcasmFwdFn13600(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),J
C	l0+8(FP),G
V$16,G,H;D	H,F;C(J)(F),F;U	F,a5;C	H,68a;D	F,K;I$4,F,M;D	M,M;C(J)(M),P;V$1,P,W;C(J)(K),f;C	W,(J)(M);R$1,P;j	a2;C(J)(K),K;U	K,a0;D	K,K;C	g,(J)(K);a0:C	f,64a;C	P,60a;I$8,F,K;D	K,K;C(J)(K),K;U	K,a1;D	K,K;C	g,(J)(K);a1:A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;C	60a,G;R$1,G;N	J,a4;C	68a,H
C	l0+8(FP),G
C	64a,f;a2:j	a3;A	f,H;A E,8a;C H,16a;O ·gcasmFwdFn447(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;C	68a,H;a3:A E,8a;C H,16a;O ·gcasmFwdFn446(SB);C 24a,E
A	m+0(FP),E
C	40(E),J;N	J,a4
C	l0+8(FP),J
V$80,J,H;A E,8a;C H,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),J
C	l0+8(FP),G
V$24,G,G;D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),J
C	40(J),J;U	J,a5;a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn18173(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),P;D	H,W;A	W,96a;C(P)(W),P;N	P,a4
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	M,l5+28(FP)
A E,8a;O ·gcasmFwdFn17309(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a5;A	32(H),P;A	96a,W;C	E,(P)(W);N	E,a0;A	g,E;Q	a8;a0:A	H,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
A	H,F;A	H,K
C	l5+28(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn18169(SB);C 40a,E
A	m+0(FP),P
C	40(P),W;N	W,a5;A	32(P),J;N	E,a7;A	96a,G;C(J)(G),H;N	H,a1;A	g,E;Q	a8;a1:
C	l5+28(FP),F
I$20,F,F;D	F,F;d(J)(F),J;AM$0,J,a2;A	P,E;A E,8a;C H,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),J
C	40(J),G;N	G,a5;A	32(J),H;Q	a3;a2:A	P,E;A E,8a;C H,16a;O ·gcasmFwdFn17305(SB)
A	m+0(FP),J
C	40(J),G;N	G,a5;A	32(J),H;a3:A	96a,J;C	g,(H)(J);A	g,E
C E,r0+32(FP)
Y(Z)
a4:A	H,F;A	H,K;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn18169(SB);C 40a,E
A	m+0(FP),P
C	40(P),W;U	W,a6;a5:A	g,E
C E,r0+32(FP)
Y(Z)
a6:U	E,a9;A	32(P),J;a7:A	96a,H;C(J)(H),H;I$16,H,H;D	H,H;C(J)(H),G;AO$4,G,G;C	G,(J)(H);A$1,E;a8:
C E,r0+32(FP)
Y(Z)
a9:A	g,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn18293(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$64,J,F;D	F,F;I$4,J,K;D	K,K;C(G)(K),H;I$8,J,K;D	K,K;C(G)(K),J;C(G)(F),G;C	G,64a;A E,8a;S(H,J),16a;O ·gcasmFwdFn17752(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;N	E,a0;A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9128758,H;A$603,J;A$8773342,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$16,H;A$524304,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a4;A	g,E
C E,r0+16(FP)
Y(Z)
a0:C	E,68a;A	E,H
C	l0+8(FP),J
A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn17719(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;U	E,a3;A	G,E;C	68a,H
C	l0+8(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn17720(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;U	E,a3;A	G,E;C	68a,H
C	l0+8(FP),J
A$1,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17718(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;N	E,a1;A	F,G;Q	a3;a1:A	F,E;C	64a,H;A$408,J;C	68a,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18579(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;U	E,a2;A$1,E;Q	a6;a2:A	F,G;a3:A	G,E;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn17726(SB)
A	m+0(FP),J
C	40(J),J;U	J,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	g,E;a6:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1840(SB),$144-40
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
t(E),AP;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn15124(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a8;C	E,112a
C	l0+8(FP),H
A	g,G;A	E,F;A	J,E;A	F,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn15558(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a8;N	E,a0;A	F,E;C	112a,H;A E,8a;C H,16a;O ·gcasmFwdFn15129(SB)
A	m+0(FP),J
C	40(J),J;N	J,a8;A$-1,E
A E,r0+32(FP)
Y(Z)
a0:C	E,124a;A	32(F),K;I$4,E,M;D	M,M;C(K)(M),H;D	E,M;C(K)(M),J;C	J,108a;A	F,E
C	l4+24(FP),G
A$32,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn15666(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a8;A	32(K),P;U	E,a6
C	l2+16(FP),H
N	H,a1;A	g,W;Q	a3;a1:D	H,W;C(P)(W),W;N	W,a2;A	g,W;Q	a3;a2:I$8,W,W;D	W,W;C(P)(W),W;a3:U	W,a4;I$4,W,W;D	W,W;C(P)(W),W;I$12,W,W;D	W,W;C(P)(W),P;Q	a5;a4:A	g,P;a5:C	E,120a;C	124a,J;A	H,G
C	l3+20(FP),F
A	P,M;A	E,H;A	K,E;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn1845(SB);C 40a,E
A	m+0(FP),P
C	40(P),W;N	W,a8;C	E,104a;A	P,E;C	124a,H;A E,8a;C H,16a;O ·gcasmFwdFn15551(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a8;C	E,100a;A	J,E;C	120a,H;A E,8a;C H,16a;O ·gcasmFwdFn15681(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a8;C	100a,G;C	104a,F;AO	F,G,G;A	32(J),P;AO	G,E,G;Q	a7;a6:A	K,J;A$-1,G;a7:C	G,116a;C	108a,G;I$120,G,G;D	G,G;A(P)(G),G;A	G,128a;A	J,E;C	124a,H;A E,8a;C H,16a;O ·gcasmFwdFn15550(SB);C 24a,E
A	m+0(FP),J
C	40(J),J;U	J,a9;a8:A	g,E
A E,r0+32(FP)
Y(Z)
a9:C	116a,E;AU$31,E,aa;A	E,H;Q	ab;aa:A	128a,J;w$4294967295,J,H;ab:A	H,E
A E,r0+32(FP)
Y(Z)

TEXT ·Fn18520(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),J;I$24,G,G;D	G,G;A	G,80a;C(J)(G),H;C	H,76a;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a5;R$116,E;u	a1;R$28,E;j	a0;A	J,E;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn18583(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a5;A	32(J),F;I$8,E,K;D	K,K;C(F)(K),K;Q	a2;a0:A	J,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;A$9131175,H;A$1748,J;A$8696247,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$6,H;A$224,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5;A	g,E
C E,r0+24(FP)
Y(Z)
a1:A	J,E;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn18581(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a5;A	32(J),F;I$8,E,M;D	M,M;C(F)(M),K;a2:N	K,a3;A	g,E;Q	a6;a3:
C	l2+16(FP),G
I$32,G,M;D	M,M;C(F)(M),M;I$4,M,M;D	M,M;C(F)(M),M;R$2,M;u	a4;A	g,E;Q	a6;a4:A	80a,M;C	K,(F)(M);A	J,E
C	l0+8(FP),H
C	l1+12(FP),J
A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;U	F,a6;a5:A	g,E
C E,r0+24(FP)
Y(Z)
a6:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn18528(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),J;C	80(E),F;C	F,68a;V$48,F,F;C	F,84a;C	F,80(E);I$24,G,G;D	G,G;A	G,96a;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a7;A	32(J),G;R$6,E;u	a1;A	96a,F;C(G)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a7;R$912,E;u	a0;A	g,E;Q	aa;a0:A	32(J),G;a1:A	96a,F;C(G)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a7;A	32(J),G;I$72,E,F;D	F,F;A	F,88a;C(G)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;R$0,E;z	GT,E,g,J;N	J,a2
A	m+0(FP),J
Q	a9;a2:
A	m+0(FP),E
A	32(E),J;A	88a,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;R$0,E;AS	a3;C	E,72a;A	g,H;C	84a,F;Q	ac;a3:A	g,E;a4:U	E,a9;C	84a,F;D	F,F;C(G)(F),F;N	F,a5;A	g,E;Q	aa;a5:
C	l2+16(FP),K
I$32,K,M;D	M,M;C(G)(M),M;I$4,M,M;D	M,M;C(G)(M),M;R$2,M;u	a6;A	g,E;Q	aa;a6:A	96a,M;C	F,(G)(M);A	J,E
C	l0+8(FP),H
C	l1+12(FP),J
A	K,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a8;a7:A	g,E
C E,r0+24(FP)
Y(Z)
a8:A	F,J;Q	aa;a9:A	g,E;aa:C	68a,H;C	H,80(J)
C E,r0+24(FP)
Y(Z)
ab:I$4,M,M;A	G,J;A	K,H;A	F,G;A	M,F;ac:C	H,76a;C	F,80a;A	88a,F;C(G)(F),G;A	J,E;A	H,J;A	G,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;D	E,K;C(F)(K),K;C	80a,M;D	M,P;C	K,(F)(P);C	76a,K;I$1,K,K;C	72a,P;R	K,P;j	ab;A	G,J;A	F,G;A$1,E;Q	a4

TEXT ·Fn18562(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,88a;V$16,K,M;C	M,80(E);V$8,K,M;D	M,M;A	M,96a;A	g,(F)(M);V$8,K,G;A	J,H;A$11586,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18437(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;U	E,a2;A	32(F),M;C	88a,P;V$4,P,W;D	W,W;C(M)(W),W;N	W,a2;A	96a,W;C(M)(W),G;N	G,a0;A$-1,E;Q	a1;a0:C	G,92a;A	F,E;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	92a,G
A	m+0(FP),F
a1:
C	l0+8(FP),H
A	g,J
C	l1+12(FP),K
A	E,M;A	F,E;A	M,F;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn18561(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;U	P,a5;Q	a3;a2:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9133819,H;A$1614,J;A$8495742,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$6,H;A$786691,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;U	M,a4;a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:A	K,M;A	g,E;a5:C	88a,H;C	H,80(M)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn18642(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;N	H,a0;A	g,G;Q	a2;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A$16,H;A$9133619,J;A$39,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;N	E,a1;A	g,G;Q	a2;a1:C	E,68a;A	32(F),H;D	E,J;A$1,G;C	G,(H)(J);A	F,E;A E,8a;O ·gcasmFwdFn19029(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a4;A	32(H),J;C	68a,G;I$4,G,F;D	F,F;C	E,(J)(F);U	E,a3
C	l0+8(FP),H
I$16,H,F;D	F,F;C(J)(F),K;I$1,K,K;C	K,(J)(F);I$12,G,F;D	F,F;C	H,(J)(F);a2:A	G,E
C E,r0+16(FP)
Y(Z)
a3:A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9133619,H;A$47,J;A$9107820,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$6,H;A$524303,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	g,H;A E,8a;C H,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;C	68a,H;A$9133619,J;A$60,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn18665(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
t(E),AP;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18664(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,ae;U	E,ad;A	32(F),J
C	l2+16(FP),G
D	G,G;C(J)(G),K;U	K,a0;A$1,E;Q	ag;a0:
C	l0+8(FP),K
I$4,K,M;D	M,M;C(J)(M),J;N	J,a1;A$1,E;Q	ag;a1:A	G,112a;A	M,104a;A	F,E;A	g,H;A E,8a;C H,16a;O ·gcasmFwdFn17281(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,ae;N	E,a2;A	g,E;Q	ag;a2:C	E,100a;A	E,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn17286(SB)
A	m+0(FP),E
C	40(E),J;N	J,ae;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn17288(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,ae;A	32(J),M;N	E,a3;A	g,E;Q	a9;a3:C	E,96a;A	104a,P;C(M)(P),G
C	l0+8(FP),P
D	P,P;C(M)(P),F;A	E,H;C	100a,K;A	J,E
C	l1+12(FP),J
A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn17298(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,ae;A	32(M),J;N	E,a4;A	J,M;A	g,E
A	m+0(FP),J
Q	a9;a4:C	96a,G;I$4,G,F;D	F,F;C(J)(F),F;R$1,F;u	a5;A	g,G;Q	a7;a5:D	G,F;C(J)(F),F;D	F,F;C(J)(F),F;R$1,F;u	a6;A	g,G;Q	a7;a6:I$12,G,G;D	G,G;C(J)(G),G;R$0,G;AG	EQ,G;a7:U	G,a8;A	J,M;A$1,E
A	m+0(FP),J
Q	a9;a8:A	112a,G;C(J)(G),F;AO$4,F,F;C	F,(J)(G);A	J,M;A$1,E
A	m+0(FP),J
a9:C	E,92a;C	100a,H;I$36,H,G;D	G,G;C(M)(G),F;N	F,ac;I$24,H,G;D	G,G;C(M)(G),F;V$1,F,F;C	F,(M)(G);I$32,H,G;D	G,G;C(M)(G),K;I$20,H,P;D	P,P;C(M)(P),P;I	F<<2,P,F;D	F,F;C(M)(F),F;R	K,F;AB	ah;I$12,H,P;D	P,P;C(M)(P),W;I	F,W,f;V	K,f,f;C	f,(M)(P);V$1,W,P;w$15,P,P;V	F,K,W;AU$0,W,ab;V$1,W,W;U	P,aa;V$1,P,P;Q	ab;aa:I$4,H,f;D	f,f;C(M)(f),T;I$320,T,T;D	T,T;C(M)(T),T;C	T,(M)(f);A$15,P;ab:I$1,F,f;R	f,K;j	aj;Q	ah;ac:V$1,F,F;C	F,(M)(G);Q	af;ad:A	g,E
C E,r0+24(FP)
Y(Z)
ae:A	g,E
C E,r0+24(FP)
Y(Z)
af:A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn17285(SB)
A	m+0(FP),J
C	40(J),J;N	J,ae;C	92a,E;ag:
C E,r0+24(FP)
Y(Z)
ah:I$40,H,K;D	K,K;C	g,(M)(K);C	F,(M)(G);Q	af;ai:V$2,W,W;A	K,P;aj:N	P,ak;I$4,H,K;D	K,K;C(M)(K),P;I$320,P,P;D	P,P;C(M)(P),P;C	P,(M)(K);A$15,K;Q	al;ak:V$1,P,K;al:U	K,am;V$1,K,K;Q	an;am:I$4,H,P;D	P,P;C(M)(P),f;I$320,f,f;D	f,f;C(M)(f),f;C	f,(M)(P);A$15,K;an:R$2,W;j	ai;Q	ah

TEXT ·Fn18701(SB),$144-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;A$9380530,G;Q	a1;a0:C	124a,F;I$1,F,H;C	104a,F;I$1,F,F;A	J,E;A	G,J;A	F,G;a1:C	H,124a;C	G,104a;D	H,G;A	G,128a;t(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,100a
A	m+0(FP),E
A	32(E),J;C	104a,G;D	G,G;t(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	100a,F;R	F,E;j	a2;A	128a,K;d(G)(K),K;N	K,a0;A	F,E;Q	a3;a2:A	E,H;A	F,E;A	H,F;a3:R	F,E;u	a4
C	l0+8(FP),E
A$9392426,H;Q	a6;a4:A$24243824,E
C E,r0+16(FP)
Y(Z)
a5:C	120a,F;I$1,F,E;C	96a,F;I$1,F,H;a6:C	E,120a;C	H,96a;D	E,F;A	F,128a;t(G)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,92a
A	m+0(FP),E
A	32(E),J;C	96a,G;D	G,G;t(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	92a,F;R	F,E;j	a7;A	128a,K;d(G)(K),K;N	K,a5;A	F,E;Q	a8;a7:A	E,H;A	F,E;A	H,F;a8:R	F,E;u	a9
C	l0+8(FP),E
A$9422879,H;Q	ab;a9:A$24243860,E
C E,r0+16(FP)
Y(Z)
aa:C	116a,F;I$1,F,E;C	88a,F;I$1,F,H;ab:C	E,116a;C	H,88a;D	E,F;A	F,128a;t(G)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,84a
A	m+0(FP),E
A	32(E),J;C	88a,G;D	G,G;t(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	84a,F;R	F,E;j	ac;A	128a,K;d(G)(K),K;N	K,aa;A	F,E;Q	ad;ac:A	E,H;A	F,E;A	H,F;ad:R	F,E;u	ae
C	l0+8(FP),E
A$9364157,H;Q	ag;ae:A$24243896,E
C E,r0+16(FP)
Y(Z)
af:C	112a,F;I$1,F,E;C	80a,F;I$1,F,H;ag:C	E,112a;C	H,80a;D	E,F;A	F,128a;t(G)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,76a
A	m+0(FP),E
A	32(E),J;C	80a,G;D	G,G;t(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	76a,F;R	F,E;j	ah;A	128a,K;d(G)(K),K;N	K,af;A	F,E;Q	ai;ah:A	E,H;A	F,E;A	H,F;ai:R	F,E;u	aj
C	l0+8(FP),E
A$9368451,H;Q	al;aj:A$24243932,E
C E,r0+16(FP)
Y(Z)
ak:C	108a,F;I$1,F,F;C	72a,K;I$1,K,H;A	E,J;A	F,E;al:C	E,108a;C	H,72a;D	E,F;A	F,128a;t(G)(F),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	E,68a
A	m+0(FP),E
A	32(E),J;C	72a,G;D	G,G;t(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18778(SB);C 24a,E;C	68a,J;R	J,E;j	am
A	m+0(FP),E
A	32(E),G;A	128a,F;d(G)(F),F;N	F,ak;A	J,H;Q	an;am:A	J,H;A	E,J
A	m+0(FP),E
an:R	J,H;u	aq;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,ao;A$9127827,H;A$168,J;A$8873701,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,ao;A$57,H;A$176,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,ap;ao:A	g,E
C E,r0+16(FP)
Y(Z)
ap:A	g,E
C E,r0+16(FP)
Y(Z)
aq:A$24243968,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn18805(SB),$48-8
L
A m+0(FP),E
t(E),AP;A E,8a;O ·gcasmFwdFn19029(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a0;A	32(H),J;A	·_consts+1272(SB),G;C	E,(J)(G);U	E,a1;A	H,E;A E,8a;O ·gcasmFwdFn19029(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a0;A	32(H),J;A	·_consts+1280(SB),G;C	E,(J)(G);U	E,a1;A	g,E;A$-2048,G;A$3,F;Q	a4;a0:
Y(Z)
a1:A	·_consts+1272(SB),G;C(J)(G),J;A	H,E;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),E
C	40(E),J;N	J,a0;A	32(E),J;A	·_consts+1272(SB),G;C	g,(J)(G);A	·_consts+1280(SB),G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),J
C	40(J),G;N	G,a0;A	32(J),J;A	·_consts+1280(SB),E;C	g,(J)(E);A	g,E;a2:A	·_consts+1328(SB),H;C	E,(J)(H)
Y(Z)
a3:I$32,G,G;I$4,F,F;I$4,E,E;a4:A	·_consts+1288(SB),K;I	G,K,K;D	K,K;d(J)(K),K;AW$3,E,M;U	K,a8;A	·_consts+1296(SB),K;I	G,K,K;D	K,K;d(J)(K),K;U	K,a7;A	·_consts+1304(SB),K;I	G,K,K;D	K,K;d(J)(K),K;U	K,a6;A	·_consts+1312(SB),K;I	G,K,K;D	K,K;d(J)(K),K;U	K,a5;AE$32,G;j	a3;A$1,M;A	g,E;Q	aa;a5:A$28164088,K;I	G,K,G;Q	a9;a6:V$1,F,F;A$28162032,K;I	K,M,G;Q	a9;a7:V$2,F,F;A$28162024,K;I	K,M,G;Q	a9;a8:V$3,F,F;A$28162016,K;I	K,M,G;a9:I$4,G,K;D	K,K;A$1,M;t	M,(J)(K);A	·_consts+1336(SB),K;C	F,(J)(K);D	G,G;C	g,(J)(G);A$1,E;aa:U	E,a1;A	g,E;A$-2048,G;A$3,F;Q	ac;ab:I$32,G,G;I$4,F,F;I$4,E,E;ac:A	·_consts+1288(SB),K;I	G,K,K;D	K,K;d(J)(K),K;AW$3,E,P;U	K,ag;A	·_consts+1296(SB),K;I	G,K,K;D	K,K;d(J)(K),K;U	K,af;A	·_consts+1304(SB),K;I	G,K,K;D	K,K;d(J)(K),K;U	K,ae;A	·_consts+1312(SB),K;I	G,K,K;D	K,K;d(J)(K),K;U	K,ad;AE$32,G;j	ab;A	g,E;Q	ai;ad:A$28164088,K;I	G,K,G;Q	ah;ae:V$1,F,F;A$28162032,K;I	K,P,G;Q	ah;af:V$2,F,F;A$28162024,K;I	K,P,G;Q	ah;ag:V$3,F,F;A$28162016,K;I	K,P,G;ah:I$4,G,K;D	K,K;t	M,(J)(K);A	·_consts+1344(SB),K;C	F,(J)(K);D	G,G;C	g,(J)(G);A$1,E;ai:U	E,a1;A	·_consts+1320(SB),H;t	M,(J)(H);A$1,E;Q	a2

TEXT ·Fn18821(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;A$28161988,H;A$11641,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn19032(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;U	E,a3;A	32(G),F;A	·_consts+1352(SB),K;C(F)(K),K;U	K,a3;A	·_consts+1360(SB),K;C(F)(K),K;U	K,a3;I$4,K,M;D	M,M;C(F)(M),M;D	M,M;C(F)(M),M;R$1,M;j	a3;D	K,K;C(F)(K),K;N	K,a0;A$-1,M;Q	a1;a0:D	K,M;C(F)(M),M;a1:R$0,M;AS	a3
C	l0+8(FP),M
A	g,E;Q	a5;a2:
Y(Z)
a3:
Y(Z)
a4:A	W,E;a5:N	K,a6;A	g,P;Q	a9;a6:AU$31,E,a7;A	g,P;Q	a9;a7:D	K,P;C(F)(P),P;R	P,E;Ah	a8;A	g,P;Q	a9;a8:I$4,K,P;D	P,P;C(F)(P),P;I	E<<2,P,P;D	P,P;C(F)(P),P;a9:R	P,M;u	ac;N	K,aa;A$-1,P;Q	ab;aa:D	K,P;C(F)(P),P;ab:I$1,E,W;R	W,P;AQ	a4;Q	a3;ac:U	K,a3;AM$31,E,a3;D	K,M;C(F)(M),P;R	P,E;AN	a3;I$4,K,W;D	W,W;C(F)(W),W;V$1,P,f;I	E<<2,W,H;R	f,E;u	ae;MVN	E,W;I	P,W,P;AW$2,P,P;U	P,ad;A	F,80a;C	K,68a;A	M,72a;I$4,H,J;A	G,E;A	P,G;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);A	80a,F;C	68a,K;A	72a,M;ad:C(F)(M),P;V$1,P,E;ae:C	E,(F)(M);I$8,K,E;D	E,E;C(F)(E),H;R$0,H;AG	NE,H;R$3,P;AG	LT,J;AO	J,H,H;C	H,(F)(E);Q	a3

TEXT ·Fn18923(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;U	H,a4;A	32(E),G;I$16,H,F;D	F,F;C	g,(G)(F);N	J,a0;A	g,K;Q	a1;a0:
C	H,l0+8(FP)
C	J,l1+12(FP)
A	F,64a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),J
A	32(J),G
C	l0+8(FP),H
C	l1+12(FP),J
A	64a,F;A	E,K
A	m+0(FP),E
a1:I$4,H,M;D	M,M;C(G)(M),M;R$6,M;j	a3;C	K,(G)(F);I$8,H,H;D	H,H;C(G)(H),H;U	H,a2;D	H,H;C	J,(G)(H);a2:A$1,E
C E,r0+16(FP)
Y(Z)
a3:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;A$9123201,H;A$1513,J;A$8802052,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$15,H;A$129,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5;A	g,E
C E,r0+16(FP)
Y(Z)
a4:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;A$9123201,H;A$1525,J;A$8636362,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$15,H;A$786690,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a6;a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn18939(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
t(E),AP;R$0,J;z	NE,H,g,K;U	K,a1
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
A	32(E),K;D	H,M;A	M,80a;C(K)(M),P;R$1,P;j	a0;I$4,H,M;D	M,M;C(K)(M),M;I$8,H,P;D	P,P;C(K)(P),J;A	M,H;A$9131314,G;A$21,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K
C	l0+8(FP),H
a0:I$16,H,M;D	M,M;C(K)(M),M;I$20,H,P;D	P,P;A	P,72a;C(K)(P),J;A	M,H;A$9131314,G;A$29,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),K
C	40(K),M;N	M,a2;A	32(K),H;A	72a,J;C	g,(H)(J)
C	l0+8(FP),J
I$12,J,G;D	G,G;A	g,(H)(G);I$8,J,G;D	G,G
C	l2+16(FP),F
C	F,(H)(G);I$4,J,J;D	J,J
C	l1+12(FP),G
C	G,(H)(J);A	80a,J;A$2,G;C	G,(H)(J);A$1,E
C E,r0+24(FP)
Y(Z)
a1:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A$9131314,H;A$55,J;A$9140140,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A$15,H;A$786690,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a3;a2:A	g,E
C E,r0+24(FP)
Y(Z)
a3:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn18940(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
t(E),AP;R$0,J;z	NE,H,g,K;U	K,a1
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
A	32(E),K;D	H,M;A	M,80a;C(K)(M),P;R$1,P;j	a0;I$4,H,M;D	M,M;C(K)(M),M;I$8,H,P;D	P,P;C(K)(P),J;A	M,H;A$9131314,G;A$21,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K
C	l0+8(FP),H
a0:I$16,H,M;D	M,M;C(K)(M),M;I$20,H,P;D	P,P;A	P,72a;C(K)(P),J;A	M,H;A$9131314,G;A$29,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),K
C	40(K),M;N	M,a2;A	32(K),H;A	72a,J;C	g,(H)(J)
C	l0+8(FP),J
I$12,J,G;D	G,G;A	g,(H)(G);I$8,J,G;D	G,G
C	l2+16(FP),F
C	F,(H)(G);I$4,J,J;D	J,J
C	l1+12(FP),G
C	G,(H)(J);A	80a,J;A$3,G;C	G,(H)(J);A$1,E
C E,r0+24(FP)
Y(Z)
a1:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A$9131314,H;A$69,J;A$9140091,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A$15,H;A$786690,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a3;a2:A	g,E
C E,r0+24(FP)
Y(Z)
a3:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn19235(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a7;a0:A	32(E),F;V$32,G,G;C	G,80(E);I$8,J,G;D	G,G;C(F)(G),K;AD	K<<13,K,K;D	K,M;AD	M>>17,K,K;AD	K<<5,K,M;C	M,(F)(G);AM$0,K,a1;I$4,J,H;D	H,H;C(F)(H),J;I$1,J,J;C	J,(F)(H);Q	a3;a1:
A	E,m+0(FP)
D	J,G;C(F)(G),G;A	H,J;A	G,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn18715(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;N	E,a2;A	G,E;Q	a3;a2:A	32(G),F;I$8,E,K;D	K,K;I$16,E,M;D	M,M;C(F)(M),M;q	56(G),(P,W);C(F)(K),H;s	W,M;AB	a6;I	M<<4,P,F;q(F),(F,v);A	Ty3(SB),K;s	K,F;j	a5;C	E,68a;A(v),J;A	G,E;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a4;C	68a,H;A$9118368,J;A$232,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),K;N	K,a4;A	F,E;a3:C	80(E),H;I$32,H,H;C	H,80(E)
Y(Z)
a4:
Y(Z)
a5:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn19299(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;N	J,a0;A	g,H;Q	a3;a0:
A	E,m+0(FP)
A	32(E),G;I$20,H,F;D	F,F;C(G)(F),F;I$4,H,K;D	K,K;C(G)(K),M;V	M,F,F;R	F,J;AV	a4;D	H,F;C(G)(F),G;N	G,a1;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;A$9127656,H;A$363,J;A$8747731,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$36,H;A$786691,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5;A	g,E
C E,r0+16(FP)
Y(Z)
a1:A	K,80a;A	F,72a;A E,8a;S(H,J),16a;O ·gcasmFwdFn19297(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;N	E,a2;A	g,H;Q	a3;a2:A	32(G),H;A	72a,J;C(H)(J),J;A	80a,G;C(H)(G),H;I	H,J,H;a3:A	H,E
C E,r0+16(FP)
Y(Z)
a4:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a5;A$9127656,H;A$358,J;A$8747731,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A$36,H;A$125,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a6;a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1944(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$12,H,F;D	F,F;C(G)(F),F;R	F,J;AB	a1;I$8,H,K;D	K,K;C(G)(K),K;R	F,K;u	a0;I$20,H,F;D	F,F;C(G)(F),F;R	F,J;Af	a0;R	K,F;AB	a1;D	H,H;C(G)(H),H;I	F<<5,H,M;Q	a2;a0:D	H,H;C(G)(H),H;I	J<<5,H,E
C E,r0+16(FP)
Y(Z)
a1:A	g,E
C E,r0+16(FP)
Y(Z)
a2:I$8,M,P;D	P,P;d(G)(P),P;U	P,a3;R	F,J;u	a4;I$1,F,F;a3:I$32,M,M;I	K<<5,H,P;R	M,P;AV	a2;Q	a1;a4:A	M,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn19707(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;C	80(E),M;C	M,76a;V$16,M,P;C	P,80(E);V$12,M,M;D	M,M;A$9844351,W;C	W,(K)(M);D	P,M;C	F,(K)(M);A	G,H;A$8605332,J;A	P,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17237(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F
C	l1+12(FP),K
D	K,M;C(F)(M),P;U	P,a0;A	M,80a
C	l2+16(FP),H
A$9613865,J;A$12,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17210(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),G;A	80a,F;C(G)(F),J
C	l2+16(FP),H
A E,8a;S(H,J),16a;O ·gcasmFwdFn17487(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),F
C	l1+12(FP),K
I$4,K,M;D	M,M;C(F)(M),M;U	M,a0
C	l2+16(FP),H
A$9716809,J;A$2,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17210(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),F
C	l1+12(FP),K
a0:I$4,K,K;D	K,K;C(F)(K),F;U	F,a3;A	K,80a
C	l2+16(FP),H
A$9612872,J;A$11,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17210(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a1;A	32(E),G;A	80a,F;C(G)(F),J
C	l2+16(FP),H
A E,8a;S(H,J),16a;O ·gcasmFwdFn17487(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a2;a1:A	g,E
C E,r0+24(FP)
Y(Z)
a2:A	G,E;a3:C	76a,H;C	H,80(E);A$1,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn19723(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$40,H,F;D	F,F;C(G)(F),H;I$28,J,F;D	F,F;A	F,64a;C(G)(F),J;A E,8a;S(H,J),16a;O ·gcasmFwdFn19817(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;U	E,a0;A$29,E;Q	a8;a0:A	G,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn19715(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a7;N	E,a1;A$1,E;Q	a8;a1:A	J,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn19715(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a7;N	E,a2;A$1,E;Q	a8;a2:A	32(J),G
C	l1+12(FP),F
C	l0+8(FP),K
R	K,F;u	aa;I$28,K,F;D	F,F;C(G)(F),H;A	64a,F;C(G)(F),G;A	J,E;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn19817(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;A	32(G),F;U	E,a3
C	l0+8(FP),H
C	l1+12(FP),M
Q	a6;a3:
C	l0+8(FP),H
I$8,H,K;D	K,K;C(F)(K),K;w$256,K,K
C	l1+12(FP),M
I$8,M,P;D	P,P;C(F)(P),P;w$256,P,P;R	K,P;u	a4;R$0,K;A$-1,K;A$1,P;z	NE,K,P,K;Q	a5;a4:C	K,60a;I$4,H,H;I$4,M,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn17056(SB);C 24a,E;A	g,G;V	E,G,F
A	m+0(FP),K
A	32(K),M;C	60a,P;R$0,P;z	NE,F,E,F
C	l0+8(FP),H
A	K,G;A	F,K;A	M,F
C	l1+12(FP),M
a5:U	K,a9;a6:I$152,M,K;D	K,K;C(F)(K),J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn19716(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;N	E,a8;A	G,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn19828(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a7;A	E,H;A	J,E
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn19717(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;U	G,a8;a7:A	g,E
C E,r0+16(FP)
Y(Z)
a8:
C E,r0+16(FP)
Y(Z)
a9:A	H,K;A	F,G;aa:I$133,K,H;D	H,H;d(G)(H),H;w$32,H,H;R$0,H;A$7,H;z	EQ,H,g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn19787(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
U	J,a5
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,l2+16(FP)
A	J,H;A	g,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn17003(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a3;C	E,84a;N	E,a0;A$524301,H;A$189,J;Q	a1;a0:A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn19784(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a3;N	E,a2;A	J,G;A$524322,H;A$191,J;a1:C	H,76a;C	J,72a;A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9127126,H;C	72a,J;A$9232727,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$34,H;C	76a,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3
Y(Z)
a2:C	E,80a;A	J,E;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;C	80a,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
C	l0+8(FP),H
C	80a,J;A	E,G
C	l2+16(FP),F
A	m+0(FP),E
A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn19781(SB);C 32a,E
A	m+0(FP),E
C	40(E),J;N	J,a3;C	80a,H;A$9127126,J;A$262,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,a4;a3:
Y(Z)
a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn20038(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;U	J,a2;D	J,F;C(G)(F),F;U	F,a2;Q	a1;a0:A	G,E;A	M,F;A	K,J;a1:C	J,68a;A$8939413,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a3;C	68a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,a0;A	G,E
C	l1+12(FP),J
A	F,G;a2:A	g,H;Q	a4;a3:A	G,E
C	l1+12(FP),J
C	68a,H;A	F,G;a4:U	H,a5;A$8677041,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,a6;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;a5:U	J,a9;D	J,F;C(G)(F),F;U	F,a9;Q	a8;a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A	G,E;A	M,F;A	K,J;a8:C	J,64a;A$8742621,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,aa;C	64a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,a7;A	G,E
C	l1+12(FP),J
A	F,G;a9:A	g,H;Q	ab;aa:A	G,E
C	l1+12(FP),J
C	64a,H;A	F,G;ab:U	H,ac;A$9402502,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,ad;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;ac:U	J,ag;D	J,F;C(G)(F),F;U	F,ag;Q	af;ad:A	g,E
C E,r0+16(FP)
Y(Z)
ae:A	G,E;A	M,F;A	K,J;af:C	J,60a;A$8701694,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,ah;C	60a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,ae;A	G,E
C	l1+12(FP),J
A	F,G;ag:A	g,H;Q	ai;ah:A	G,E
C	l1+12(FP),J
C	60a,H;A	F,G;ai:U	H,aj;A$9402502,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,ak;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;aj:U	J,an;D	J,F;C(G)(F),G;U	G,an;Q	am;ak:A	g,E
C E,r0+16(FP)
Y(Z)
al:A	F,J;am:C	J,56a;A$8530283,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,ao
A	m+0(FP),E
A	32(E),G;C	56a,F;I$20,F,F;D	F,K;C(G)(K),G;N	G,al;an:A	g,H;Q	ap;ao:
A	m+0(FP),E
C	56a,H;ap:U	H,as;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn18897(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;U	G,ar;aq:A	g,E
C E,r0+16(FP)
Y(Z)
ar:U	E,at;as:A$1,E
C E,r0+16(FP)
Y(Z)
at:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn20042(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;U	J,a2;D	J,F;C(G)(F),F;U	F,a2;Q	a1;a0:A	G,E;A	M,F;A	K,J;a1:C	J,68a;A$8939413,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a3;C	68a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,a0;A	G,E
C	l1+12(FP),J
A	F,G;a2:A	g,H;Q	a4;a3:A	G,E
C	l1+12(FP),J
C	68a,H;A	F,G;a4:U	H,a5;A$8676994,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,a6;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;a5:U	J,a9;D	J,F;C(G)(F),F;U	F,a9;Q	a8;a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A	G,E;A	M,F;A	K,J;a8:C	J,64a;A$8742621,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,aa;C	64a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,a7;A	G,E
C	l1+12(FP),J
A	F,G;a9:A	g,H;Q	ab;aa:A	G,E
C	l1+12(FP),J
C	64a,H;A	F,G;ab:U	H,ac;A$9402502,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,ad;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;ac:U	J,ag;D	J,F;C(G)(F),F;U	F,ag;Q	af;ad:A	g,E
C E,r0+16(FP)
Y(Z)
ae:A	G,E;A	M,F;A	K,J;af:C	J,60a;A$8701694,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,ah;C	60a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,ae;A	G,E
C	l1+12(FP),J
A	F,G;ag:A	g,H;Q	ai;ah:A	G,E
C	l1+12(FP),J
C	60a,H;A	F,G;ai:U	H,aj;A$9402502,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,ak;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;aj:U	J,an;D	J,F;C(G)(F),G;U	G,an;Q	am;ak:A	g,E
C E,r0+16(FP)
Y(Z)
al:A	F,J;am:C	J,56a;A$8530283,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,ao
A	m+0(FP),E
A	32(E),G;C	56a,F;I$20,F,F;D	F,K;C(G)(K),G;N	G,al;an:A	g,H;Q	ap;ao:
A	m+0(FP),E
C	56a,H;ap:U	H,as;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn18897(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;U	G,ar;aq:A	g,E
C E,r0+16(FP)
Y(Z)
ar:U	E,at;as:A$1,E
C E,r0+16(FP)
Y(Z)
at:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn20047(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;U	J,a2;D	J,F;C(G)(F),F;U	F,a2;Q	a1;a0:A	G,E;A	M,F;A	K,J;a1:C	J,68a;A$8939413,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a3;C	68a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,a0;A	G,E
C	l1+12(FP),J
A	F,G;a2:A	g,H;Q	a4;a3:A	G,E
C	l1+12(FP),J
C	68a,H;A	F,G;a4:U	H,a5;A$8676970,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,a6;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;a5:U	J,a9;D	J,F;C(G)(F),F;U	F,a9;Q	a8;a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A	G,E;A	M,F;A	K,J;a8:C	J,64a;A$8742621,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,aa;C	64a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,a7;A	G,E
C	l1+12(FP),J
A	F,G;a9:A	g,H;Q	ab;aa:A	G,E
C	l1+12(FP),J
C	64a,H;A	F,G;ab:U	H,ac;A$9402502,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,ad;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;ac:U	J,ag;D	J,F;C(G)(F),F;U	F,ag;Q	af;ad:A	g,E
C E,r0+16(FP)
Y(Z)
ae:A	G,E;A	M,F;A	K,J;af:C	J,60a;A$8701694,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,ah;C	60a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,ae;A	G,E
C	l1+12(FP),J
A	F,G;ag:A	g,H;Q	ai;ah:A	G,E
C	l1+12(FP),J
C	60a,H;A	F,G;ai:U	H,aj;A$9402502,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,ak;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;aj:U	J,an;D	J,F;C(G)(F),G;U	G,an;Q	am;ak:A	g,E
C E,r0+16(FP)
Y(Z)
al:A	F,J;am:C	J,56a;A$8530283,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,ao
A	m+0(FP),E
A	32(E),G;C	56a,F;I$20,F,F;D	F,K;C(G)(K),G;N	G,al;an:A	g,H;Q	ap;ao:
A	m+0(FP),E
C	56a,H;ap:U	H,as;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn18897(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;U	G,ar;aq:A	g,E
C E,r0+16(FP)
Y(Z)
ar:U	E,at;as:A$1,E
C E,r0+16(FP)
Y(Z)
at:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn20051(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;U	J,a2;D	J,F;C(G)(F),F;U	F,a2;Q	a1;a0:A	G,E;A	M,F;A	K,J;a1:C	J,68a;A$8939413,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a3;C	68a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,a0;A	G,E
C	l1+12(FP),J
A	F,G;a2:A	g,H;Q	a4;a3:A	G,E
C	l1+12(FP),J
C	68a,H;A	F,G;a4:U	H,a5;A$8677019,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,a6;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;a5:U	J,a9;D	J,F;C(G)(F),F;U	F,a9;Q	a8;a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A	G,E;A	M,F;A	K,J;a8:C	J,64a;A$8742621,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,aa;C	64a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,a7;A	G,E
C	l1+12(FP),J
A	F,G;a9:A	g,H;Q	ab;aa:A	G,E
C	l1+12(FP),J
C	64a,H;A	F,G;ab:U	H,ac;A$9402502,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,ad;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;ac:U	J,ag;D	J,F;C(G)(F),F;U	F,ag;Q	af;ad:A	g,E
C E,r0+16(FP)
Y(Z)
ae:A	G,E;A	M,F;A	K,J;af:C	J,60a;A$8701694,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,ah;C	60a,K;I$20,K,K;D	K,M;C(F)(M),M;N	M,ae;A	G,E
C	l1+12(FP),J
A	F,G;ag:A	g,H;Q	ai;ah:A	G,E
C	l1+12(FP),J
C	60a,H;A	F,G;ai:U	H,aj;A$9402502,J;A E,8a;S(H,J),16a;O ·Fn18923(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aq;U	E,ak;A	32(G),F;A	G,E
C	l1+12(FP),J
A	F,G;aj:U	J,an;D	J,F;C(G)(F),G;U	G,an;Q	am;ak:A	g,E
C E,r0+16(FP)
Y(Z)
al:A	F,J;am:C	J,56a;A$8530283,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,ao
A	m+0(FP),E
A	32(E),G;C	56a,F;I$20,F,F;D	F,K;C(G)(K),G;N	G,al;an:A	g,H;Q	ap;ao:
A	m+0(FP),E
C	56a,H;ap:U	H,as;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn18897(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;U	G,ar;aq:A	g,E
C E,r0+16(FP)
Y(Z)
ar:U	E,at;as:A$1,E
C E,r0+16(FP)
Y(Z)
at:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn2009(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;I$76,H,G;D	G,G;d(J)(G),G;R$1,G;j	a0;I$48,H,G;D	G,G;A(J)(G),G;A	·_consts+32(SB),F;A	G,(J)(F);I$40,H,G;D	G,G;A(J)(G),G;A	·_consts+40(SB),F;A	G,(J)(F);I$32,H,G;D	G,G;A(J)(G),G;A	·_consts+48(SB),F;A	G,(J)(F);I$24,H,G;D	G,G;A(J)(G),G;A	·_consts+56(SB),F;A	G,(J)(F);I$16,H,G;D	G,G;A(J)(G),G;A	·_consts+64(SB),F;A	G,(J)(F);I$8,H,G;D	G,G;A(J)(G),G;A	·_consts+72(SB),F;A	G,(J)(F);I$56,H,G;D	G,G;A(J)(G),G;A	·_consts+80(SB),F;A	G,(J)(F);I$64,H,G;D	G,G;A(J)(G),G;A	·_consts+88(SB),F;A	G,(J)(F);I$72,H,H;D	H,H;C(J)(H),H;A	·_consts+96(SB),G;C	H,(J)(G);A$1263,E;Q	a1;a0:A$1262,E;a1:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn20240(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),K;V$32,F,F;C	F,80(E);I$4,H,F;D	F,F;d(K)(F),P;AO$1,P,P;t	P,(K)(F);U	J,a3;I$8,H,F;D	F,F;C(K)(F),F;R	F,G;j	a2;I$80,H,F;D	F,F;C(K)(F),F;D	F,F;C(K)(F),F;q	56(E),(K,P);s	P,F;AB	a9;I	F<<4,K,F;q(F),(F,v);A	Ty5(SB),K;s	K,F;j	a8
C	H,l0+8(FP)
C	M,l5+28(FP)
A(v),F;O(F)
A	m+0(FP),F
C	40(F),K;N	K,a4;N	E,a1;A	g,E;Q	a6;a1:A	F,E
C	l0+8(FP),H
C	l5+28(FP),M
Q	a3;a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9120612,H;A$91,J;A$8498916,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$57,H;A$105,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;N	M,a4;A	g,E;Q	a7;a3:A	M,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn20241(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a5;a4:A	g,E
C E,r0+32(FP)
Y(Z)
a5:A	G,F;a6:A	F,K;a7:C	80(K),H;I$32,H,H;C	H,80(K)
C E,r0+32(FP)
Y(Z)
a8:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn20242(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),K;V$32,F,F;C	F,80(E);I$4,H,F;D	F,F;d(K)(F),P;w$254,P,P;t	P,(K)(F);U	J,a3;I$8,H,F;D	F,F;C(K)(F),F;R	F,G;j	a2;I$80,H,F;D	F,F;C(K)(F),F;D	F,F;C(K)(F),F;q	56(E),(K,P);s	P,F;AB	a9;I	F<<4,K,F;q(F),(F,v);A	Ty5(SB),K;s	K,F;j	a8
C	H,l0+8(FP)
C	M,l5+28(FP)
A(v),F;O(F)
A	m+0(FP),F
C	40(F),K;N	K,a4;N	E,a1;A	g,E;Q	a6;a1:A	F,E
C	l0+8(FP),H
C	l5+28(FP),M
Q	a3;a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9120612,H;A$91,J;A$8498916,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$57,H;A$105,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;N	M,a4;A	g,E;Q	a7;a3:A	M,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn20241(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a5;a4:A	g,E
C E,r0+32(FP)
Y(Z)
a5:A	G,F;a6:A	F,K;a7:C	80(K),H;I$32,H,H;C	H,80(K)
C E,r0+32(FP)
Y(Z)
a8:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn20311(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),F;AF$1,G,$31,K;I$80,H,M;D	M,M;d(F)(M),M;I$128,H,P;C	P,64a;AW$3,K,K;C	K,68a;AU$1,M,a7;U	J,an;AE$128,H;u	an;R$128,K;u	a1;R$256,K;j	a0;R$128,K;Q	a1;a0:R$192,K;j	an;R$128,K;a1:j	a2;I$368,H,M;D	M,M;A$10,W;C	W,(F)(M);Q	a4;a2:R$192,K;j	a3;I$368,H,M;D	M,M;A$12,W;C	W,(F)(M);R$128,K;A$10,W;Q	a4;a3:I$368,H,M;D	M,M;A$14,W;C	W,(F)(M);R$128,K;A$10,W;a4:D	J,M;C(F)(M),M;D	P,f;I$4,J,T;D	T,T;I$132,H,X;D	X,X;I$8,J,c;D	c,c;I$136,H,k;D	k,k;I$12,J,n;D	n,n;I$140,H,l;D	l,l;AL$16,M,r;AD	r,M,r;A$4278255360,y;w	y,r,r;AL$8,M,M;AD	r>>8,M,M;C	M,(F)(f);C(F)(T),f;AL$16,f,T;AD	T,f,T;w	y,T,T;AL$8,f,f;AD	T>>8,f,f;C	f,(F)(X);C(F)(c),T;AL$16,T,X;AD	X,T,X;w	y,X,X;AL$8,T,T;AD	X>>8,T,T;C	T,(F)(k);C(F)(n),X;AL$16,X,c;AD	c,X,c;w	y,c,c;AL$8,X,X;AD	c>>8,X,X;C	X,(F)(l);j	a5;A$-160,E;A$24399120,f;Q	at;a5:I$16,J,c;D	c,c;C(F)(c),c;I$144,H,k;D	k,k;I$20,J,n;D	n,n;I$148,H,l;D	l,l;AL$16,c,r;AD	r,c,r;w	y,r,r;AL$8,c,c;AD	r>>8,c,c;C	c,(F)(k);C(F)(n),c;AL$16,c,k;AD	k,c,k;w	y,k,k;AL$8,c,c;AD	k>>8,c,c;C	c,(F)(l);R$192,K;j	a6;A$-168,E;A$24399120,k;Q	ar;a6:I$24,J,c;D	c,c;C(F)(c),c;I$152,H,k;D	k,k;I$28,J,n;D	n,n;I$156,H,l;D	l,l;AL$16,c,r;AD	r,c,r;w	y,r,r;AL$8,c,c;AD	r>>8,c,c;C	c,(F)(k);C(F)(n),c;AL$16,c,k;AD	k,c,k;w	y,k,k;AL$8,c,c;AD	k>>8,c,c;C	c,(F)(l);R$256,K;j	an;A$-192,E;A$24399120,k;Q	ap;a7:
A	E,m+0(FP)
A	J,H;A	K,J;A	P,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn20155(SB);C 32a,E
A	m+0(FP),F
A	32(F),F;A$12492,E;a8:
C	l2+16(FP),H
D	H,H
C	l0+8(FP),J
I$632,J,G;D	G,G;C	E,(F)(G);I$376,J,G
C	l1+12(FP),K
I	H>>1,K,H;U	H,ag;AE$376,J;u	ag;C	68a,K;R$128,K;u	aa;R$256,K;j	a9;R$128,K;Q	aa;a9:R$192,K;j	ag;R$128,K;aa:j	ab;I$616,J,M;D	M,M;A$10,P;C	P,(F)(M);Q	ad;ab:R$192,K;j	ac;I$616,J,M;D	M,M;A$12,P;C	P,(F)(M);R$128,K;Q	ad;ac:I$616,J,M;D	M,M;A$14,P;C	P,(F)(M);R$128,K;ad:D	H,M;C(F)(M),M;D	G,P;I$4,H,W;D	W,W;I$380,J,f;D	f,f;I$8,H,T;D	T,T;I$384,J,X;D	X,X;I$12,H,c;D	c,c;I$388,J,k;D	k,k;AL$16,M,n;AD	n,M,n;A$4278255360,l;w	l,n,n;AL$8,M,M;AD	n>>8,M,M;C	M,(F)(P);C(F)(W),P;AL$16,P,W;AD	W,P,W;w	l,W,W;AL$8,P,P;AD	W>>8,P,P;C	P,(F)(f);C(F)(T),W;AL$16,W,f;AD	f,W,f;w	l,f,f;AL$8,W,W;AD	f>>8,W,W;C	W,(F)(X);C(F)(c),f;AL$16,f,T;AD	T,f,T;w	l,T,T;AL$8,f,f;AD	T>>8,f,f;C	f,(F)(k);j	ae;A$-160,E;A$24399120,H;Q	am;ae:I$16,H,T;D	T,T;C(F)(T),T;I$392,J,X;D	X,X;I$20,H,c;D	c,c;I$396,J,k;D	k,k;AL$16,T,n;AD	n,T,n;w	l,n,n;AL$8,T,T;AD	n>>8,T,T;C	T,(F)(X);C(F)(c),T;AL$16,T,X;AD	X,T,X;w	l,X,X;AL$8,T,T;AD	X>>8,T,T;C	T,(F)(k);R$192,K;j	af;A$-168,E;A$24399120,H;Q	ak;af:I$24,H,T;D	T,T;C(F)(T),T;I$400,J,X;D	X,X;I$28,H,H;D	H,H;I$404,J,c;D	c,c;AL$16,T,k;AD	k,T,k;w	l,k,k;AL$8,T,T;AD	k>>8,T,T;C	T,(F)(X);C(F)(H),H;AL$16,H,T;AD	T,H,T;w	l,T,T;AL$8,H,H;AD	T>>8,H,H;C	H,(F)(c);R$256,K;j	ag;A$-192,E;A$24399120,K;Q	ai;ag:I$640,J,H;D	H,H;C	g,(F)(H);I$628,J,H;D	H,H;C	G,(F)(H);I$624,J,H;D	H,H;C	64a,G;C	G,(F)(H);I$636,J,H;D	H,H;A$12432,J;C	J,(F)(H);A$1,E
C E,r0+24(FP)
Y(Z)
ah:w$255,f,X;q	·_consts+1368(SB),(c,k);I	X<<2,c,X;D	X,X;d(F)(X),X;I$584,T,c;D	c,c;C(F)(c),c;AF$22,f,$10,n;w$1020,n,n;I	n,k,k;D	k,k;d(F)(k),k;AF$14,f,$18,n;w$1020,n,n;q	·_consts+1384(SB),(l,r);I	n,l,n;D	n,n;d(F)(n),n;AF$6,f,$26,l;w$1020,l,l;I	l,r,l;D	l,l;d(F)(l),l;AD	k<<24,c,c;AD	n<<16,c,c;AD	l<<8,c,c;AD	X,c,X;I$616,T,c;D	c,c;C	X,(F)(c);I$588,T,c;D	c,c;C(F)(c),c;AD	X,c,X;I$620,T,c;D	c,c;C	X,(F)(c);I$592,T,c;D	c,c;C(F)(c),c;AD	X,c,X;I$624,T,c;D	c,c;C	X,(F)(c);AD	H,X,H;I$628,T,T;D	T,T;C	H,(F)(T);I$32,E,E;I$4,K,K;ai:I	E,J,T;D	K,X;C(F)(X),X;AF$22,H,$10,c;w$1020,c,c;q	·_consts+1368(SB),(k,n);I	c,k,c;D	c,c;d(F)(c),c;AF$14,H,$18,k;w$1020,k,k;I	n,k,k;D	k,k;d(F)(k),k;AF$6,H,$26,n;w$1020,n,n;q	·_consts+1384(SB),(l,r);I	n,l,n;D	n,n;d(F)(n),n;w$255,H,l;I	l<<2,r,l;D	l,l;d(F)(l),l;AD	k<<24,M,M;AD	n<<16,M,M;AD	l<<8,M,M;AD	c,M,M;AD	M,X,M;I$600,T,X;D	X,X;C	M,(F)(X);AD	P,M,P;I$604,T,X;D	X,X;C	P,(F)(X);AD	P,W,W;I$608,T,X;D	X,X;C	W,(F)(X);AD	W,f,f;I$612,T,X;D	X,X;C	f,(F)(X);N	E,ah;Q	ag;aj:I$560,K,X;D	X,X;C(F)(X),X;AD	f,X,X;I$584,K,c;D	c,c;C	X,(F)(c);AD	T,X,T;I$588,K,K;D	K,K;C	T,(F)(K);I$24,E,E;I$4,H,H;ak:I	E,J,K;D	H,X;C(F)(X),X;AF$22,T,$10,c;w$1020,c,c;q	·_consts+1368(SB),(k,n);I	c,k,c;D	c,c;d(F)(c),c;AF$14,T,$18,k;w$1020,k,k;I	n,k,k;D	k,k;d(F)(k),k;AF$6,T,$26,n;w$1020,n,n;q	·_consts+1384(SB),(l,r);I	n,l,n;D	n,n;d(F)(n),n;w$255,T,l;I	l<<2,r,l;D	l,l;d(F)(l),l;AD	k<<24,M,M;AD	n<<16,M,M;AD	l<<8,M,M;AD	c,M,M;AD	M,X,M;I$568,K,X;D	X,X;C	M,(F)(X);AD	P,M,P;I$572,K,X;D	X,X;C	P,(F)(X);AD	P,W,W;I$576,K,X;D	X,X;C	W,(F)(X);AD	W,f,f;I$580,K,X;D	X,X;C	f,(F)(X);N	E,aj;Q	ag;al:I$16,E,E;I$4,H,H;am:I	E,J,K;D	H,P;C(F)(P),P;I$548,K,W;D	W,W;C(F)(W),W;AF$14,W,$18,f;w$1020,f,f;AF$6,W,$26,T;w$1020,T,T;q	·_consts+1384(SB),(X,c);I	T,X,T;D	T,T;d(F)(T),T;w$255,W,X;I	X<<2,c,X;D	X,X;d(F)(X),X;AF$22,W,$10,c;w$1020,c,c;q	·_consts+1368(SB),(k,n);I	f,n,f;D	f,f;d(F)(f),f;I	c,k,c;D	c,c;d(F)(c),c;AD	f<<24,M,M;AD	T<<16,M,M;AD	X<<8,M,M;AD	c,M,M;AD	M,P,M;I$552,K,P;D	P,P;C	M,(F)(P);I$540,K,P;D	P,P;C(F)(P),P;AD	M,P,P;I$556,K,f;D	f,f;C	P,(F)(f);I$544,K,f;D	f,f;C(F)(f),f;AD	P,f,P;I$560,K,f;D	f,f;C	P,(F)(f);I$564,K,K;D	K,K;AD	P,W,P;C	P,(F)(K);AE$16,E;j	al;Q	ag;an:A$12432,E;Q	a8;ao:w$255,X,l;q	·_consts+1368(SB),(r,y);I	l<<2,r,l;D	l,l;d(F)(l),l;I$336,n,r;D	r,r;C(F)(r),r;AF$22,X,$10,AC;w$1020,AC,AC;I	AC,y,y;D	y,y;d(F)(y),y;AF$14,X,$18,AC;w$1020,AC,AC;q	·_consts+1384(SB),(AJ,Ac);I	AC,AJ,AC;D	AC,AC;d(F)(AC),AC;AF$6,X,$26,AJ;w$1020,AJ,AJ;I	AJ,Ac,AJ;D	AJ,AJ;d(F)(AJ),AJ;AD	y<<24,r,r;AD	AC<<16,r,r;AD	AJ<<8,r,r;AD	l,r,l;I$368,n,r;D	r,r;C	l,(F)(r);I$340,n,r;D	r,r;C(F)(r),r;AD	l,r,l;I$372,n,r;D	r,r;C	l,(F)(r);I$344,n,r;D	r,r;C(F)(r),r;AD	l,r,l;I$376,n,r;D	r,r;C	l,(F)(r);AD	c,l,c;I$380,n,n;D	n,n;C	c,(F)(n);I$32,E,E;I$4,k,k;ap:I	E,H,n;D	k,l;C(F)(l),l;AF$22,c,$10,r;w$1020,r,r;q	·_consts+1368(SB),(y,AC);I	r,y,r;D	r,r;d(F)(r),r;AF$14,c,$18,y;w$1020,y,y;I	AC,y,y;D	y,y;d(F)(y),y;AF$6,c,$26,AC;w$1020,AC,AC;q	·_consts+1384(SB),(AJ,Ac);I	AC,AJ,AC;D	AC,AC;d(F)(AC),AC;w$255,c,AJ;I	AJ<<2,Ac,AJ;D	AJ,AJ;d(F)(AJ),AJ;AD	y<<24,M,M;AD	AC<<16,M,M;AD	AJ<<8,M,M;AD	r,M,M;AD	M,l,M;I$352,n,l;D	l,l;C	M,(F)(l);AD	f,M,f;I$356,n,l;D	l,l;C	f,(F)(l);AD	f,T,T;I$360,n,l;D	l,l;C	T,(F)(l);AD	T,X,X;I$364,n,l;D	l,l;C	X,(F)(l);N	E,ao;Q	an;aq:I$312,n,l;D	l,l;C(F)(l),l;AD	X,l,l;I$336,n,r;D	r,r;C	l,(F)(r);AD	c,l,c;I$340,n,n;D	n,n;C	c,(F)(n);I$24,E,E;I$4,k,k;ar:I	E,H,n;D	k,l;C(F)(l),l;AF$22,c,$10,r;w$1020,r,r;q	·_consts+1368(SB),(y,AC);I	r,y,r;D	r,r;d(F)(r),r;AF$14,c,$18,y;w$1020,y,y;I	AC,y,y;D	y,y;d(F)(y),y;AF$6,c,$26,AC;w$1020,AC,AC;q	·_consts+1384(SB),(AJ,Ac);I	AC,AJ,AC;D	AC,AC;d(F)(AC),AC;w$255,c,AJ;I	AJ<<2,Ac,AJ;D	AJ,AJ;d(F)(AJ),AJ;AD	y<<24,M,M;AD	AC<<16,M,M;AD	AJ<<8,M,M;AD	r,M,M;AD	M,l,M;I$320,n,l;D	l,l;C	M,(F)(l);AD	f,M,f;I$324,n,l;D	l,l;C	f,(F)(l);AD	f,T,T;I$328,n,l;D	l,l;C	T,(F)(l);AD	T,X,X;I$332,n,l;D	l,l;C	X,(F)(l);N	E,aq;Q	an;as:I$16,E,E;I$4,f,f;at:I	E,H,T;D	f,X;C(F)(X),X;I$300,T,c;D	c,c;C(F)(c),c;AF$14,c,$18,k;w$1020,k,k;AF$6,c,$26,n;w$1020,n,n;q	·_consts+1384(SB),(l,r);I	n,l,n;D	n,n;d(F)(n),n;w$255,c,l;I	l<<2,r,l;D	l,l;d(F)(l),l;AF$22,c,$10,r;w$1020,r,r;q	·_consts+1368(SB),(y,AC);I	k,AC,k;D	k,k;d(F)(k),k;I	r,y,r;D	r,r;d(F)(r),r;AD	k<<24,M,M;AD	n<<16,M,M;AD	l<<8,M,M;AD	r,M,M;AD	M,X,M;I$304,T,X;D	X,X;C	M,(F)(X);I$292,T,X;D	X,X;C(F)(X),X;AD	M,X,X;I$308,T,k;D	k,k;C	X,(F)(k);I$296,T,k;D	k,k;C(F)(k),k;AD	X,k,X;I$312,T,k;D	k,k;C	X,(F)(k);I$316,T,T;D	T,T;AD	X,c,X;C	X,(F)(T);AE$16,E;j	as;Q	an

TEXT ·Fn20405(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C	80(E),P;C	96(E),W;V	W,P,W;R$65536,W;AN	a0;O Hp0(SB);Q	a9;a0:A	32(E),W;V$32,P,P;C	P,80(E);I$696,H,P;D	P,P;C(W)(P),P;R$3,P;u	a4;N	M,a1;D	G,H;C	g,(W)(H);A$1,H;Q	a6;a1:
A	E,m+0(FP)
I$112,H,P;D	P,P;C(W)(P),P;R	F,M;AV	a2;I$12,P,P;D	P,P;C(W)(P),P;q	56(E),(W,f);s	f,P;AB	a8;I	P<<4,W,P;q(P),(P,v);A	Ty6(SB),W;s	W,P;j	a7;A(v),P;A	K,F;A	M,K;O(P)
A	m+0(FP),M
C	40(M),P;N	P,a3;R$0,E;AG	NE,H;Q	a5;a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9134896,H;A$295,J;A$8667158,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$57,H;A$106,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;N	M,a3;A	K,E;A	g,H;Q	a6;a3:A	g,E
C E,r0+32(FP)
Y(Z)
a4:A	E,M;A	g,H;a5:A	M,E;a6:C	80(E),J;I$32,J,J;C	J,80(E);A	H,E
C E,r0+32(FP)
Y(Z)
a7:A	P,E;A	W,H;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn20406(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),M;C	96(E),P;V	P,M,P;R$65536,P;AN	a0;O Hp0(SB);Q	a9;a0:
A	E,m+0(FP)
A	32(E),P;V$32,M,M;C	M,80(E);I$112,H,M;D	M,M;I$80,H,W;D	W,W;d(P)(W),W;C(P)(M),M;AM$1,W,a1;I$684,H,W;D	W,W;C(P)(W),W;U	W,a3;a1:I$12,M,M;D	M,M;C(P)(M),M;q	56(E),(P,W);s	W,M;AB	a8;I	M<<4,P,M;q(M),(M,v);A	Ty6(SB),P;s	P,M;j	a7
C	H,l0+8(FP)
C	G,l2+16(FP)
A(v),M;A	g,F;A	g,K;O(M)
A	m+0(FP),M
C	40(M),P;N	P,a4;R$0,E;AS	a2;A	32(M),H
C	l0+8(FP),J
I$696,J,J;D	J,J;A$3,G;C	G,(H)(J)
C	l2+16(FP),J
D	J,J;C	g,(H)(J);a2:AG	GT,H;Q	a6;a3:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9134896,H;A$337,J;A$8803310,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A$57,H;A$119,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;U	M,a5;a4:A	g,E
C E,r0+24(FP)
Y(Z)
a5:A	K,M;A	g,H;a6:C	80(M),J;I$32,J,J;C	J,80(M);A	H,E
C E,r0+24(FP)
Y(Z)
a7:A	M,E;A	P,H;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn2078(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,64a;V$32,K,M;C	M,68a;C	M,80(E);V$8,K,M;D	M,M;A	M,80a;A	g,(F)(M);I$28,H,M;D	M,M;C(F)(M),H;V$16,K,M;D	M,M;V$8,K,P;C	P,(F)(M);V$16,K,G;A$8805266,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AE$1,E;u	a3;A	32(F),K;A	80a,M;A(K)(M),P;AU$63,P,a0;C	68a,G;D	G,M;C	P,(K)(M);A	·_consts+104(SB),M;C(K)(M),H;A	F,E;A$8758513,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn1920(SB)
A	m+0(FP),F
C	40(F),K;N	K,a1;Q	a3;a0:
C	l0+8(FP),J
I$16,J,J;D	J,J;A	J,72a;C(K)(J),J;V$8,J,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn1922(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),G;A	72a,F;C(G)(F),F;V$8,F,F;D	F,F;C(G)(F),H;A	80a,F;A(G)(F),J;A E,8a;C H,16a;A J,24a;O ·gcasmFwdFn1924(SB)
A	m+0(FP),G
C	40(G),F;U	F,a2;a1:
Y(Z)
a2:A	G,F;a3:C	64a,E;C	E,80(F)
Y(Z)

TEXT ·Fn20880(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),K;I$8,J,M;D	M,M;C(K)(M),M;N	M,a1;I$12,J,F;D	F,F;C(K)(F),F;I$12,H,M;D	M,M;C	F,(K)(M);I$8,H,F;D	F,F;C(K)(F),F;N	F,a0;I$16,H,J;D	J,J;C	g,(K)(J);A	g,E;Q	a5;a0:A	E,K;Q	a2;a1:
C	J,l1+12(FP)
A	M,H;A$112,J;A$9129270,G;A$506,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn18843(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a3;A	32(K),F
C	l0+8(FP),M
I$8,M,P;D	P,P;C	E,(F)(P);U	E,a7
C	l1+12(FP),P
I$12,P,P;D	P,P;C(F)(P),P;I$12,M,W;D	W,W;C	P,(F)(W);a2:A	K,E;A$216,H;A$9129270,J;A$517,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:A	32(F),H
C	l0+8(FP),J
I$16,J,G;D	G,G;C	E,(H)(G);U	E,a6;A$216,E;A	H,K;A	J,H;a5:I$20,H,H;D	H,H;C	E,(K)(H);A$1,E
C E,r0+16(FP)
Y(Z)
a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn2125(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$28,H,K;D	K,K;C(F)(K),K;N	K,a1;I$16,H,K;D	K,K;C(F)(K),K;V$8,K,K;D	K,K;C(F)(K),K;D	K,K;C(F)(K),K;I$12,K,M;D	M,M;C(F)(M),M;V$1,M,P;R	P,M;Ad	a3;I$8,K,W;D	W,W;C(F)(W),W;R	M,W;u	a0;I$20,K,M;D	M,M;C(F)(M),M;R	P,M;AV	a0;R	W,M;AB	a3;D	K,K;C(F)(K),K;I	M<<5,K,f;Q	a7;a0:D	K,K;C(F)(K),K;I	P<<5,K,K;Q	a4;a1:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;N	H,a2
Y(Z)
a2:
Y(Z)
a3:A	g,K;a4:N	K,a5
C	J,l1+12(FP)
C	K,68a;A	·_consts+112(SB),K;C(F)(K),H;A$8891695,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn1920(SB)
A	m+0(FP),F
C	40(F),K;N	K,a2;A	32(F),F
C	l1+12(FP),J
C	68a,K;a5:U	K,a6;D	K,E;C(F)(E),E;I$4,K,H;D	H,H;C(F)(H),H;I$8,K,G;D	G,G;C(F)(G),G;I$8,J,K;D	K,K;C	G,(F)(K);I$4,J,K;D	K,K;C	H,(F)(K);D	J,H;C	E,(F)(H);AY$65280,G;u	a6;D	E,E;C(F)(E),H;I$1,H,H;C	H,(F)(E);a6:
Y(Z)
a7:I$8,f,T;D	T,T;d(F)(T),T;U	T,a8;R	P,M;u	a9;I$1,M,M;a8:I$32,f,f;I	W<<5,K,T;R	f,T;AV	a7;Q	a3;a9:A	f,K;Q	a4

TEXT ·Fn21368(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),K;C	80(E),M;C	M,76a;V$16,M,P;C	P,80(E);I$4,H,W;D	W,W;I$144,H,f;D	f,f;C(K)(W),W;C	W,80a;C(K)(f),H;U	H,a2;U	J,a0
C	J,l1+12(FP)
I$52,W,M;D	M,M;C(K)(M),J;A$9123696,G;A$282,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn18843(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a4;A	32(K),H
C	l1+12(FP),J
D	J,J;C	E,(H)(J);U	E,a1;A	K,E;C	76a,M;C	80a,W;A	H,K;a0:I$52,W,H;D	H,H;C(K)(H),H;Q	a3;a1:A	K,E;C	76a,M;A	g,H;Q	a3;a2:C	P,84a;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a4;A$9123696,H;A$277,J;A$8413130,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),K;C	80a,M;D	M,M;C(K)(M),M;C	84a,F;D	F,P;C	M,(K)(P);A$57,H;A$220,J;A$8954404,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),M;N	M,a4;A	K,E;C	76a,M;A	g,H;a3:C	M,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a4:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn21401(SB),$96-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
t(E),AP;N	F,a8;AY$3,K;j	a0;A	g,E;Q	a7;a0:
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	K,l4+24(FP)
A E,8a;O ·gcasmFwdFn18566(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a9;N	E,a1;A	g,J;Q	a6;a1:C	E,84a
C	l2+16(FP),J
A	E,G;A	H,E;A	G,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn18582(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;N	E,a2;C	84a,E;A	G,H;A	g,J;Q	a6;a2:A	32(G),F
C	l0+8(FP),K
D	K,K;C(F)(K),H;A	G,E
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn20062(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;N	E,a3;C	84a,E;A	G,H;A	g,J;Q	a6;a3:C	E,80a
C	l4+24(FP),H
AM$0,H,a4;A	E,H;C	84a,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn21050(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;Q	a5;a4:A	E,H;C	84a,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn21048(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;a5:C	E,72a;A	G,E;C	80a,H;A E,8a;C H,16a;O ·gcasmFwdFn17198(SB);C 24a,E
A	m+0(FP),E
C	40(E),J;N	J,a9;C	84a,E
A	m+0(FP),H
C	72a,J;a6:C	J,76a;A	E,J;A	H,E;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn18570(SB)
A	m+0(FP),J
C	40(J),J;N	J,a9;C	76a,E;a7:
C E,r0+40(FP)
Y(Z)
a8:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a9;A$9123217,H;A$230,J;A$8982970,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a9;A$57,H;A$524550,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,aa;a9:A	g,E
C E,r0+40(FP)
Y(Z)
aa:A	g,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn21404(SB),$96-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
t(E),AP;N	F,a8;AY$3,K;j	a0;A	g,E;Q	a7;a0:
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	K,l4+24(FP)
A E,8a;O ·gcasmFwdFn18566(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a9;N	E,a1;A	g,J;Q	a6;a1:C	E,84a
C	l2+16(FP),J
A	E,G;A	H,E;A	G,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn18490(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;N	E,a2;C	84a,E;A	G,H;A	g,J;Q	a6;a2:A	32(G),F
C	l0+8(FP),K
D	K,K;C(F)(K),H;A	G,E
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn20062(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;N	E,a3;C	84a,E;A	G,H;A	g,J;Q	a6;a3:C	E,80a
C	l4+24(FP),H
AM$0,H,a4;A	E,H;C	84a,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn21050(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;Q	a5;a4:A	E,H;C	84a,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn21048(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;a5:C	E,72a;A	G,E;C	80a,H;A E,8a;C H,16a;O ·gcasmFwdFn17198(SB);C 24a,E
A	m+0(FP),E
C	40(E),J;N	J,a9;C	84a,E
A	m+0(FP),H
C	72a,J;a6:C	J,76a;A	E,J;A	H,E;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn18570(SB)
A	m+0(FP),J
C	40(J),J;N	J,a9;C	76a,E;a7:
C E,r0+40(FP)
Y(Z)
a8:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a9;A$9123217,H;A$234,J;A$8982952,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a9;A$57,H;A$524550,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,aa;a9:A	g,E
C E,r0+40(FP)
Y(Z)
aa:A	g,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn21476(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;N	J,a0;A	g,E;Q	a7;a0:N	H,a1;A	g,E;Q	a7;a1:
A	E,m+0(FP)
A	32(E),G;I$4,H,F;D	F,F;C(G)(F),F;AE$8,J;u	a9;AE$8,F;u	a9
C	H,l0+8(FP)
C	J,l1+12(FP)
C	F,76a;I$8,J,K;I$8,F,F;I$12,J,M;D	M,M;A	M,80a;D	K,K;C(G)(K),H;D	F,F;C(G)(F),J;C(G)(M),G;C	G,72a;A E,8a;S(H,J),16a;O ·gcasmFwdFn17326(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a2;A	g,K;Q	a5;a2:
C	l1+12(FP),K
I$16,K,K;D	K,K;C(F)(K),H;C	76a,K;I$16,K,K;D	K,K;C(F)(K),J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn17326(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a3;A	g,K;Q	a5;a3:C	72a,E;N	E,a4;A$1,K;Q	a5;a4:A	80a,K;C(F)(K),H;C	76a,K;I$12,K,K;D	K,K;C(F)(K),J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn17326(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;R$0,E;AG	EQ,K;a5:U	K,a8
C	l1+12(FP),J
I$84,J,K;D	K,K;C(F)(K),M;I$1,M,P;C	P,(F)(K);R$0,M;AQ	a6;A	g,E;Q	a7;a6:
C	l0+8(FP),J
I$8,J,J;D	J,J;A	J,80a;C(F)(J),H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn18147(SB)
A	m+0(FP),J
C	40(J),G;N	G,aa;A	32(J),H;A	80a,J
C	l1+12(FP),G
C	G,(H)(J);A$1,E;a7:
C E,r0+16(FP)
Y(Z)
a8:A	G,E;a9:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,aa;A$9129468,H;A$168,J;A$8569737,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,aa;A$57,H;A$203,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,ab;aa:A	g,E
C E,r0+16(FP)
Y(Z)
ab:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn21546(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	F,76a;V$32,F,K;A	32(E),M;C	K,80(E);N	H,a0;A	g,K;Q	a1;a0:I$4,H,K;D	K,K;C(M)(K),K;a1:
A	E,m+0(FP)
C	K,80a;A$68,H;A$9130851,J;A$110,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a6;N	E,a2;A	F,K;A	g,J;Q	a8;a2:C	E,84a;A	32(F),K;D	E,M
C	l0+8(FP),P
C	P,(K)(M)
C	l1+12(FP),H
N	H,a3;A	g,J;Q	a4;a3:A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),J
A	32(J),K
C	l1+12(FP),H
A	J,F;A	E,J;C	84a,E;a4:C	76a,M;V$20,M,P;V$4,M,W;D	W,W;A$-1,f;C	f,(K)(W);V$8,M,W;D	W,W;C	J,(K)(W);V$12,M,W;D	W,W;C	H,(K)(W);V$16,M,M;D	M,M;A$4,W;C	W,(K)(M);D	P,M;A$8464842,W;C	W,(K)(M);I$8,E,H;A	F,E;A	P,J;A	g,G;C	80a,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn20070(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a6;U	E,a5;A	32(K),H;C	84a,J;I$64,J,G;D	G,G;A$1,F;C	F,(H)(G);Q	a8;a5:A	K,E;C	84a,H;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn21534(SB)
A	m+0(FP),E
C	40(E),G;N	G,a6;C	84a,H;A$9130851,J;A$123,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),K;U	K,a7;a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A	F,K;A	g,J;a8:C	76a,H;C	H,80(K);A	J,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn21640(SB),$128-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;D	H,G;A	G,112a;I$4,H,F;D	F,F;A	F,104a;C(J)(F),H;C(J)(G),J;C	J,76a;A E,8a;C H,16a;O ·gcasmFwdFn18459(SB)
A	m+0(FP),E
C	40(E),J;N	J,a0
C	l0+8(FP),J
I$8,J,H;A E,8a;C H,16a;O ·gcasmFwdFn20067(SB)
A	m+0(FP),E
C	40(E),J;N	J,a0;A	32(E),K
C	l0+8(FP),M
I$16,M,P;D	P,P;C(K)(P),H;I$20,M,M;D	M,M;A	M,96a;C(K)(M),J;A$9130650,G;A$374,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),K
C	l0+8(FP),M
I$24,M,P;D	P,P;C(K)(P),H;I$28,M,M;D	M,M;A	M,88a;C(K)(M),J;A$9130650,G;A$375,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),K;N	K,a0;A	32(E),K
C	l0+8(FP),M
I$32,M,P;D	P,P;C(K)(P),H;I$36,M,M;D	M,M;A	M,80a;C(K)(M),J;A$9130650,G;A$376,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),K
C	40(K),M;U	M,a1;a0:
Y(Z)
a1:A	32(K),E
C	l0+8(FP),H
I$44,H,J;D	J,J;C	g,(E)(J);A	80a,J;A	g,(E)(J);A	88a,J;A	g,(E)(J);A	96a,J;A	g,(E)(J);I$12,H,H;D	H,H;A	g,(E)(H);A	104a,H;A	g,(E)(H);A	112a,H;C	76a,J;C	J,(E)(H)
Y(Z)

TEXT ·Fn21694(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),J;I$8,H,G;D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn17770(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	40(J),F;N	F,a3;A	G,80a;I$7,E,E;A$8,H;U H,gcasmdivs96;AE$1,H;u gcasmdivs96;SDIVW H,E,E;B gcasmdivd96;gcasmdivs96:S(E,H),8a;O Hp219(SB);C 16a,E;gcasmdivd96:
C	l4+24(FP),J
R	J,E;AG	EQ,G
C	l3+20(FP),F
R	F,E;AG	LS,F;AY	F,G;j	a0
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a3;A$9126502,H;A$523,J;A$8775071,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A$57,H;A$142,J;A$9017709,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;N	K,a3;A	g,E
C E,r0+32(FP)
Y(Z)
a0:
C	l1+12(FP),J
I$44,J,J;D	J,J;A	80a,G;C(G)(J),H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn17281(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a3;N	E,a1;A	g,H;Q	a5;a1:C	E,76a
C	l1+12(FP),H
A	E,G;A	J,E;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn17736(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a3;C	E,72a;A	G,E;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn17285(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;C	72a,H;N	H,a2;A	g,H;Q	a5;a2:A	32(E),K
C	l1+12(FP),M
I$12,M,M;D	M,M;C(K)(M),G
C	l2+16(FP),H
C	l4+24(FP),J
C	l0+8(FP),F
A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17753(SB);C 32a,E
A	m+0(FP),K
C	40(K),K;U	K,a4;a3:A	g,E
C E,r0+32(FP)
Y(Z)
a4:R$0,E;AG	GT,H;a5:A	H,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn21808(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
t(E),AP;AM$2,J,a0;A	g,M;Q	a7;a0:N	H,a1;A	g,M;Q	a7;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn17719(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;A	32(G),F
C	l0+8(FP),H
I$8,H,K;D	K,K;C(F)(K),K;N	K,a2;A	g,M;Q	a7;a2:I$16,K,K;D	K,K;C(F)(K),F;R$1172,F;AG	EQ,F
C	l3+20(FP),K
R	F,K;u	a3;A	g,M;Q	a7;a3:R$0,E;AG	NE,F
C	l1+12(FP),K
AY$3,K;AG	EQ,M;w	F,M,F;u	a4;U	E,a4;w$1,K,F;A	G,E
C	l2+16(FP),J
A	F,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17718(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;R$0,E;AG	NE,G
C	l0+8(FP),H
C	l1+12(FP),K
A	G,F
A	m+0(FP),G
a4:AY$128,K;AG	EQ,M;w	M,F,M;AU$7,K,a7;U	F,a7;A	G,E
C	l2+16(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn17720(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;U	G,a6;a5:A	g,E
C E,r0+24(FP)
Y(Z)
a6:R$0,E;AG	NE,H;A	H,M;a7:A	M,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn2188(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$28,H,K;D	K,K;C(F)(K),K;N	K,a3;I$16,H,K;D	K,K;C(F)(K),K;V$80,K,K;D	K,K;C(F)(K),K;I$8,K,M;D	M,M;C(F)(M),M;U	M,a0;D	K,E;C(F)(E),E;Q	a1;a0:
C	J,l1+12(FP)
A	·_consts+112(SB),K;C(F)(K),H;A$8891695,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn1920(SB)
A	m+0(FP),F
C	40(F),K;N	K,a4;A	32(F),F
C	l1+12(FP),J
A	g,E;a1:U	E,a2;D	E,H;C(F)(H),H;I$4,E,G;D	G,G;C(F)(G),G;I$8,E,E;D	E,E;C(F)(E),E;I$8,J,K;D	K,K;C	E,(F)(K);I$4,J,K;D	K,K;C	G,(F)(K);D	J,J;C	H,(F)(J);AY$65280,E;u	a2;D	H,E;C(F)(E),H;I$1,H,H;C	H,(F)(E);a2:
Y(Z)
a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,a5;a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn22077(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),F;C	80(E),K;C	K,68a;V$64,K,M;C	M,80(E);V$16,K,M;D	M,M;A	g,(F)(M);V$24,K,M;D	M,M;A	g,(F)(M);V$32,K,M;D	M,M;A	M,96a;A	g,(F)(M);V$40,K,M;D	M,M;A	M,88a;A	g,(F)(M);V$48,K,M;D	M,M;A	g,(F)(M);V$52,K,M;D	M,M;A	M,80a;C	g,(F)(M);I$4,H,M;D	M,M;A	M,72a;C(F)(M),H;V$52,K,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18039(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;N	E,a0;A	g,E;Q	a4;a0:A	32(F),G;A	80a,K;A$16,M;C	M,(G)(K);A	96a,K;A$-1,P;C	P,(G)(K);C	68a,K;V$48,K,J;V$36,K,P;D	P,P;C	M,(G)(P);A	88a,M
C	l1+12(FP),P
C	P,(G)(M);V$44,K,K;D	K,K;A$5,M;C	M,(G)(K);D	J,K;A$8862253,M;C	M,(G)(K);A	72a,K;C(G)(K),H;A	F,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn18046(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a2;a1:A	g,E
C E,r0+24(FP)
Y(Z)
a2:N	E,a3;A	G,F;A	g,E;Q	a4;a3:A	32(G),H;A	80a,J;C(H)(J),J
C	l2+16(FP),F
D	F,F;C	J,(H)(F);A	G,F;A$1,E;a4:C	68a,H;C	H,80(F)
C E,r0+24(FP)
Y(Z)

TEXT ·Fn22242(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),F;V$80,F,K;A	32(E),M;C	K,80(E);N	H,a0;A	g,H;Q	a6;a0:I$16,H,K;D	K,K;d(M)(K),P;AU$0,P,a1;A	g,H;Q	a6;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,60a;A	K,64a;V$48,F,K;V$32,F,P;D	P,P;A$-1,W;C	W,(M)(P);V$36,F,P;D	P,P;C	G,(M)(P);V$40,F,G;D	G,G;C	J,(M)(G);V$44,F,G;D	G,G;A$5,P;C	P,(M)(G);D	K,G;A$8909969,P;C	P,(M)(G);V$68,F,G;V$52,F,P;D	P,P;C	g,(M)(P);V$60,F,W;D	G,G;V$12,F,f;D	f,f;D	W,W;A	g,(M)(W);A	g,(M)(G);C(M)(P),G;C	G,(M)(f);A(M)(W),G;V$20,F,P;D	P,P;A	G,(M)(P);V$68,F,G;D	G,G;A(M)(G),G;V$28,F,F;D	F,F;A	G,(M)(F);A	K,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn22235(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a3;N	E,a2;A	32(G),H;A	g,E;Q	a5;a2:A	G,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn22236(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a4;a3:A	g,E
C E,r0+24(FP)
Y(Z)
a4:A	32(J),H;A	J,G;a5:A	64a,J;d(H)(J),F;AO$2,F,F;t	F,(H)(J);C	60a,F;A	E,H;A	G,E;a6:C	F,80(E);A	H,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn22303(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;C	80(E),K;V$80,K,M;C	M,80(E);V$68,K,M;D	M,M;C	g,(F)(M);N	H,a0;A	g,H;Q	a6;a0:I$336,H,P;D	P,P;C(F)(P),F;N	F,a1;A	g,H;Q	a6;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,88a;A	M,96a;V$64,K,J;C	J,92a;V$68,K,G;A	F,H;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17994(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;N	E,a2;A	F,E;C	88a,K;A	g,H;Q	a6;a2:A	32(F),M
C	l0+8(FP),P
I$348,P,W;D	W,W;I$344,P,f;D	f,f;I$340,P,T;D	T,T;C(M)(T),T;A	96a,X;C(M)(X),J;C(M)(W),W;C(M)(f),G;R	T,J;z	NE,T,g,f;U	f,a3;A	F,E;C	88a,K;A	g,H;Q	a6;a3:I$8,P,P;D	P,P;C(M)(P),K;A	F,E;C	92a,H;A	W,F;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn17808(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;U	P,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:C	88a,K;A	E,H;A	M,E;a6:C	K,80(E);A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn22368(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;A$532,H;A$9129973,J;A$794,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;N	E,a0;A	g,F;Q	a6;a0:C	E,76a;A	32(F),K;A	K,80a;A	E,H
C	l0+8(FP),J
A$532,G;A	F,E;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);C	76a,F;I$4,F,K;D	K,K;A	80a,M;C	g,(M)(K)
C	l0+8(FP),P
I$4,P,P;D	P,P;C(M)(P),W;U	W,a4;I$80,W,H;D	H,H;C(M)(H),J;I$1,J,G;C	G,(M)(H);R$0,J;AS	a1;C(M)(P),H;Q	a5;a1:
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A$9129973,H;A$802,J;A$8425279,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a2;A$57,H;A$786691,J;A	g,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	g,H;A E,8a;C H,16a;O ·gcasmFwdFn18343(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2;C	76a,H;A$9129973,J;A$783,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;U	F,a3;a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:A	g,H;a5:C	H,(M)(K);a6:A	F,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn22371(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;U	J,a0;D	J,M;d(K)(M),M;N	M,a6;a0:
C	F,l3+20(FP)
N	G,a1;I$4,H,M;D	M,M;C(K)(M),K;N	K,a4;a1:
C	H,l0+8(FP)
A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn22363(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;N	E,a2;A	g,E;Q	a5;a2:A	32(G),F
C	l0+8(FP),H
I$4,H,K;D	K,K;C(F)(K),K;I$76,K,K;D	K,K;C(F)(K),K;R$2,K;u	a3;A	g,E;Q	a5;a3:I$268,H,K;D	K,K;A$1,M;C	M,(F)(K);I$272,H,K;D	K,K;d(F)(K),M;w$224,M,M;t	M,(F)(K);A	G,E
C	l3+20(FP),F
a4:A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn22364(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;N	G,a7;a5:
C E,r0+24(FP)
Y(Z)
a6:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a7;A$9129973,H;A$716,J;A$8498611,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$57,H;A$122,J;A$8563597,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a8;a7:A	g,E
C E,r0+24(FP)
Y(Z)
a8:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn22389(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;U	J,a0;D	J,M;d(K)(M),M;N	M,a6;a0:
C	F,l3+20(FP)
N	G,a1;I$4,H,M;D	M,M;C(K)(M),K;N	K,a4;a1:
C	H,l0+8(FP)
A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn22363(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;N	E,a2;A	g,E;Q	a5;a2:A	32(G),F
C	l0+8(FP),H
I$4,H,K;D	K,K;C(F)(K),K;I$76,K,K;D	K,K;C(F)(K),K;R$3,K;u	a3;A	g,E;Q	a5;a3:I$268,H,K;D	K,K;A$4,M;C	M,(F)(K);I$272,H,K;D	K,K;d(F)(K),M;A$228,P;w	P,M,M;t	M,(F)(K);A	G,E
C	l3+20(FP),F
a4:A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn22364(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;N	G,a7;a5:
C E,r0+24(FP)
Y(Z)
a6:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;N	H,a7;A$9129973,H;A$750,J;A$8498642,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;N	F,a7;A$57,H;A$122,J;A$8563597,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;U	K,a8;a7:A	g,E
C E,r0+24(FP)
Y(Z)
a8:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn22451(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),F;V$80,F,K;A	32(E),M;C	K,80(E);N	H,a0;A	g,H;Q	a6;a0:I$16,H,K;D	K,K;d(M)(K),P;AU$0,P,a1;A	g,H;Q	a6;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,60a;A	K,64a;V$48,F,K;V$32,F,P;D	P,P;A$-1,W;C	W,(M)(P);V$36,F,P;D	P,P;C	G,(M)(P);V$40,F,G;D	G,G;C	J,(M)(G);V$44,F,G;D	G,G;A$5,P;C	P,(M)(G);D	K,G;A$8909969,P;C	P,(M)(G);V$68,F,G;V$52,F,P;D	P,P;C	g,(M)(P);V$60,F,W;D	G,G;V$12,F,f;D	f,f;D	W,W;A	g,(M)(W);A	g,(M)(G);C(M)(P),G;C	G,(M)(f);A(M)(W),G;V$20,F,P;D	P,P;A	G,(M)(P);V$68,F,G;D	G,G;A(M)(G),G;V$28,F,F;D	F,F;A	G,(M)(F);A	K,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn22441(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a3;N	E,a2;A	32(G),H;A	g,E;Q	a5;a2:A	G,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn22442(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a4;a3:A	g,E
C E,r0+24(FP)
Y(Z)
a4:A	32(J),H;A	J,G;a5:A	64a,J;d(H)(J),F;AO$2,F,F;t	F,(H)(J);C	60a,F;A	E,H;A	G,E;a6:C	F,80(E);A	H,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn22836(SB),$64-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),M;C	96(E),P;V	P,M,P;R$65536,P;AN	a0;O Hp0(SB);Q	ab;a0:A	32(E),P;V$32,M,M;C	M,80(E);I$68,H,M;D	M,M;C(P)(M),M;R	M,F;Af	a2
A	E,m+0(FP)
I$52,H,W;D	W,W;C(P)(W),W;U	W,a1;I$116,H,M;D	M,M;I$80,H,f;D	f,f;q	56(E),(T,X);C(P)(M),M;d(P)(f),P;s	X,W;AB	aa;I	W<<4,T,W;q(W),(W,v);A	Ty11(SB),H;s	H,W;j	a9;A(v),W;AF$1,P,$1,K;A	G,H;A	F,G;A	M,F;O(W)
A	m+0(FP),M
C	40(M),P;U	P,a3;Q	a6;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	M,48a;A	g,K;Q	a5;a2:A	E,M;a3:C	80(M),H;I$32,H,H;C	H,80(M);A$1,E
C E,r0+24(FP)
Y(Z)
a4:A	32(E),P
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
A	K,M;A	F,K
C	l3+20(FP),F
a5:I$116,H,W;D	W,W;I$48,H,f;D	f,f;C(P)(f),f;q	56(E),(T,X);C(P)(W),P;s	X,f;AB	a8;I	f<<4,T,W;q(W),(W,v);A	Ty2(SB),f;s	f,W;j	a7;C	K,52a;A(v),F;I	G,K,H;I	J,K,J;A	P,G;O(F)
A	m+0(FP),E
C	40(E),F;N	F,a6;C	52a,F;C	48a,K;I	K,F,F
C	l3+20(FP),M
V	K,M,P;R	F,P;AB	a4;Q	a2;a6:A	g,E
C E,r0+24(FP)
Y(Z)
a7:A	W,E;A	f,H;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	W,E;A	Ty1(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:Q	ab

TEXT ·Fn22903(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a5
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),G;D	H,F;I$136,H,K;D	K,K;A(G)(K),K;C(G)(F),G;C	G,68a;s$0,K;AS	a0;A	H,J;A	G,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn22910(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4
C	l0+8(FP),H
a0:A E,8a;C H,16a;O ·gcasmFwdFn22911(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a4;A	32(J),G
C	l0+8(FP),F
I$36,F,K;D	K,K;C	g,(G)(K);I$151,F,K;D	K,K;A$1,M;t	M,(G)(K);I$40,F,K;D	K,K;A	g,(G)(K);I$148,F,K;D	K,K;A$-254,M;AH	M,(G)(K);I$28,F,K;D	K,K;A$-4294967295,M;A	M,(G)(K);I$64,F,K;D	K,K;A	g,(G)(K);I$48,F,F;D	F,F;C	g,(G)(F);N	E,a1;C	68a,H;I$87,H,F;D	F,F;d(G)(F),G;N	G,a2;A	g,E;Q	a3;a1:C	68a,H;a2:A	E,G;A	J,E;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn22912(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;N	G,a4;a3:
C E,r0+16(FP)
Y(Z)
a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn23001(SB),$48-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	aa;a0:A	32(E),F;V$32,G,G;C	G,80(E);V$8,H,H;D	H,G;A(F)(G),K;s$2,K;Af	a1;V$1,K,H;A	H,(F)(G);Q	a5;a1:
A	E,m+0(FP)
A	·_consts+1400(SB),G;C(F)(G),G;U	G,a2;A	·_consts+1408(SB),G;C(F)(G),G;q	56(E),(F,K);s	K,G;AB	a9;I	G<<4,F,G;q(G),(G,v);A	Ty9(SB),F;s	F,G;j	a8;C	H,36a;A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a3;A	32(J),F;A	·_consts+1416(SB),G;C(F)(G),K;V	E,K,K;C	K,(F)(G);A	·_consts+1424(SB),G;C(F)(G),K;V$1,K,K;C	K,(F)(G);A	J,E;C	36a,H;a2:A	·_consts+1432(SB),G;C(F)(G),G;q	56(E),(F,K);s	K,G;AB	a7;I	G<<4,F,G;q(G),(G,v);A	Ty3(SB),F;s	F,G;j	a6;A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;U	G,a4;a3:
Y(Z)
a4:A	J,E;a5:C	80(E),H;I$32,H,H;C	H,80(E)
Y(Z)
a6:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn23019(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;U	H,a7
A	E,m+0(FP)
A	32(E),G;I$120,H,F;D	F,F;C(G)(F),F;U	F,a0;I$144,H,K;D	K,K;AA(G)(K),K;R	K,J;Af	a1;a0:
C	H,l0+8(FP)
D	H,F;C(G)(F),H;I$64,H,F;D	F,F;A$25,J;C	J,(G)(F);A E,8a;S(H,J),16a;O ·gcasmFwdFn22921(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A	32(E),G
C	l0+8(FP),H
A$24564760,F;Q	a2;a1:AW$3,J,K;I	K<<2,K,K;I	K,F,F;a2:I$16,F,F;D	F,F;AA(G)(F),F;w$63,F,F;A	·_consts+1440(SB),K;I	F,K,F;D	F,F;D	H,K;I$36,H,M;D	M,M;A	M,64a;d(G)(F),F;t	F,63a;C(G)(K),H;C(G)(M),J;N	J,a3;I$87,H,K;D	K,K;d(G)(K),K;N	K,a3;A	g,E;Q	a6;a3:A E,8a;S(H,J),16a;O ·gcasmFwdFn22912(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	32(G),G;d	63a,F;A	64a,M;a6:C	E,(G)(M);A	F,E
C E,r0+16(FP)
Y(Z)
a7:A$5,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn23183(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	aa;a0:A	32(E),F;V$32,G,G;C	G,80(E);I$12,H,G;D	G,G;C(F)(G),G;U	G,a1
A	E,m+0(FP)
Q	a3;a1:C	80(E),H;I$32,H,H;C	H,80(E);A	g,E
C E,r0+16(FP)
Y(Z)
a2:A	32(E),F;A	H,G;a3:D	G,K;C(F)(K),K;C	K,32a;A	·_consts+1400(SB),M;C(F)(M),M;U	M,a4;A	·_consts+1408(SB),M;C(F)(M),F;q	56(E),(M,P);s	P,F;AB	a9;I	F<<4,M,F;q(F),(F,v);A	Ty9(SB),H;s	H,F;j	a8;C	G,36a;A(v),J;A	G,H;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a5;A	32(J),F;A	·_consts+1416(SB),G;C(F)(G),K;V	E,K,K;C	K,(F)(G);A	·_consts+1424(SB),G;C(F)(G),K;V$1,K,K;C	K,(F)(G);A	J,E;C	36a,G;C	32a,K;a4:A	·_consts+1432(SB),M;C(F)(M),F;q	56(E),(M,P);s	P,F;AB	a7;I	F<<4,M,F;q(F),(F,v);A	Ty3(SB),H;s	H,F;j	a6;A(v),J;A	G,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a5;C	32a,H;N	H,a2;Q	a1;a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:A	F,E;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn23315(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;Ah	ae;A	32(E),F;V$32,G,K;C	K,80(E);D	H,K;C(F)(K),M;U	M,ac;R$2,J;Ah	ab;C	96(E),M;V	M,G,M;V$32,M,M;R$65536,M;Ah	aa
A	E,m+0(FP)
C	H,l0+8(FP)
A	K,96a;V$64,G,G;C	G,80(E);V$1,J,G;C(F)(K),M;N	M,a0;A	g,M;Q	a3;a0:R$2,G;AN	a1;I$8,M,P;D	P,P;C(F)(P),W;C	W,(F)(K);A	g,(F)(P);Q	a3;a1:
C	J,l1+12(FP)
C	G,72a;V$2,J,J;C	J,68a;A E,8a;S(H,J),16a;O ·Fn23315(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	96a,K;C(F)(K),M;N	M,a2
C	l0+8(FP),H
C	l1+12(FP),J
C	72a,G;A	E,M
A	m+0(FP),E
Q	a3;a2:C	M,84a;I$12,M,P;D	P,P;C	E,(F)(P);I$8,M,M;D	M,M;A	M,88a;C(F)(M),M;C	M,(F)(K);A	G,E
C	l0+8(FP),H
C	68a,J;A E,8a;S(H,J),16a;O ·Fn23315(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	88a,K;C	E,(F)(K);A	G,E
C	l0+8(FP),H
C	l1+12(FP),J
C	72a,G;A	96a,K;C	84a,M;a3:C	80(E),P;I$32,P,P;C	P,80(E);C(F)(K),P;U	P,a9;I$12,P,W;D	W,W;C	M,(F)(W);I$8,P,M;D	M,M;C(F)(M),W;C	W,(F)(K);C	80(E),W;C	96(E),f;V	f,W,f;R$65536,f;AN	a4;O Hp0(SB);Q	ah;a4:V$32,W,W;C	W,80(E);C(F)(K),W;N	W,a5;A	g,W;Q	a8;a5:R$2,G;AN	a6;I$8,W,H;D	H,H;C(F)(H),J;C	J,(F)(K);A	g,(F)(H);Q	a8;a6:C	P,80a;A	M,88a;V$2,J,J;C	J,64a;A E,8a;S(H,J),16a;O ·Fn23315(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	96a,K;C(F)(K),M;N	M,a7;A	88a,M;C	80a,P;A	E,W;A	G,E;Q	a8;a7:C	M,76a;I$12,M,P;D	P,P;C	E,(F)(P);I$8,M,M;D	M,M;A	M,96a;C(F)(M),M;C	M,(F)(K);A	G,E
C	l0+8(FP),H
C	64a,J;A E,8a;S(H,J),16a;O ·Fn23315(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	96a,K;C	E,(F)(K);A	G,E;A	88a,M;C	80a,P;C	76a,W;a8:C	80(E),H;I$32,H,H;C	H,80(E);C	W,(F)(M);Q	ad;a9:A	M,P;Q	ad;aa:O Hp0(SB);Q	ag;ab:I$8,M,H;D	H,H;C(F)(H),J;C	J,(F)(K);A	g,(F)(H);A	M,P;Q	ad;ac:A	g,P;ad:C	80(E),H;I$32,H,H;C	H,80(E);A	P,E
C E,r0+16(FP)
Y(Z)
ae:O Hp0(SB);af:AR$0;Q	af;ag:Q	ag;ah:Q	ah

TEXT ·Fn23326(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a5;a0:
A	E,m+0(FP)
A	32(E),F;V$32,G,G;C	G,80(E);I$4,H,G;D	G,G;C(F)(G),G;D	H,K;C(F)(K),K;I$4,G,M;D	M,M;C	K,(F)(M);D	G,G;C(F)(G),G;I$228,G,G;D	G,G;C(F)(G),G;I$24,G,K;D	K,K;C	J,(F)(K);A	·_consts+1448(SB),K;I$52,G,M;D	M,M;C(F)(K),K;C(F)(M),H;AU$31,J,a1;C	K,68a;C	H,64a;I$36,G,K;D	K,K;C(F)(K),K;I$32,G,G;D	G,G;C(F)(G),G;I	G,K,G;C	J,J;A	g,F;V	J<<10,F,E;C	G,H;Am H,gcasmdivs212;Al$1,H;u gcasmdivs212;An H,E,E;B gcasmdivd212;gcasmdivs212:STP(E,H),8a;O Hp236(SB);A 24a,E;gcasmdivd212:A$1000000000,J;s	J,E;A$1000000000,J;z	GE,J,E,J
A	m+0(FP),E
C	64a,H;C	68a,K;a1:q	56(E),(G,F);s	F,K;AB	a4;I	K<<4,G,G;q(G),(G,v);A	Ty10(SB),F;s	F,G;j	a3;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a2
Y(Z)
a2:C	80(G),E;I$32,E,E;C	E,80(G)
Y(Z)
a3:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a4:O	Tbnd(SB);a5:Q	a5

TEXT ·Fn2339(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,80a;V$16,K,G;C	G,80(E);I$28,H,M;D	M,M;C(F)(M),H;V$12,K,M;D	M,M;V$4,K,P;C	P,(F)(M);D	G,M;V$8,K,K;C	K,(F)(M);A$8635180,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a0;AE$1,E;u	a1;A	32(F),G;C	80a,K;V$8,K,M;D	M,M;C(G)(M),J;C	J,76a;A$-252,E;Q	a3;a0:
Y(Z)
a1:C	80a,E;C	E,80(F)
Y(Z)
a2:I$12,K,E;C	76a,J;A	F,G
A	m+0(FP),F
a3:C	E,84a;A	·_consts+120(SB),K;I	E,K,K;D	K,K;C(G)(K),H;A	F,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a4;C	84a,K;AE$12,K;j	a2
C	l1+12(FP),H
A$2,E;Q	a5;a4:A	·_consts+128(SB),E;C	84a,H;I	H,E,E;D	E,E;C(F)(E),E
C	l1+12(FP),H
D	H,J;A	E,(F)(J);A$4,E;a5:I$8,H,H;D	H,H;C	E,(F)(H);A	G,F;Q	a1

TEXT ·Fn23731(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;D	J,F;d(G)(F),F;R$168,F;j	a4;I$24,H,H;D	H,H;C(G)(H),H;I$16,H,F;D	F,F;C(G)(F),F;I$28,J,K;D	K,K;C(G)(K),K;R	F,K;j	a4;I$32,J,F;D	F,F;AH(G)(F),F;A	F,K;AM$31,K,a4;I$44,J,J;D	J,J;C(G)(J),J;I$28,J,M;D	M,M;d(G)(M),M;AY$96,M;u	a0;I$4,J,M;D	M,M;C(G)(M),M;SBFIZ$2,F,$16,F;I	F<<1,F,F;I	F,M,F;I$10,F,F;D	F,F;d(G)(F),F;AY$96,F;j	a1;a0:R$63,K;A$63,J;z	HS,J,K,J;D	J,J;A$1,F;AW	J,F,J;Q	a3;a1:I$34,J,J;D	J,J;AH(G)(J),J;s$63,J;AS	a2;A$-1,J;Q	a3;a2:A$-1,F;AW	J,F,J;MVN	J,J;a3:I$24,H,H;D	H,H;A(G)(H),F;AO	F,J,J;A	J,(G)(H);a4:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn2390(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,68a;V$32,K,G;C	G,80(E);I$28,H,M;D	M,M;C(F)(M),H;A	·_consts+136(SB),M;C(F)(M),M;V$28,K,P;D	P,P;C	M,(F)(P);D	G,M;V$4,K,P;C	P,(F)(M);V$24,K,M;D	M,M;V$5,K,K;C	K,(F)(M);A$9140414,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AE$1,E;u	a3;A	32(F),K;C	68a,M;V$4,M,P;D	P,P;C(K)(P),P;D	P,P;C(K)(P),P;V$8,P,P;D	P,P;C(K)(P),H;N	H,a0;A	·_consts+144(SB),M;C(K)(M),H;A	F,E;A$9048492,J;A	g,G;A E,8a;S(H,J),16a;A G,24a;O ·gcasmFwdFn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;Q	a3;a0:V$5,M,G;D	G,G;d(K)(G),J;A	F,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn2422(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a2;a1:
Y(Z)
a2:A	32(G),H
C	l1+12(FP),J
I$8,J,J;D	J,J;R$0,E;A$3,E;A$2,F;z	NE,E,F,E;C	E,(H)(J);A	G,F;a3:C	68a,E;C	E,80(F)
Y(Z)

TEXT ·Fn24049(SB),$48-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;A	32(E),K;R$65536,F;AN	a0;O Hp0(SB);Q	ae;a0:V$32,G,G;C	G,80(E);U	H,a6;I$32,H,G;D	G,G;D	H,F;C(K)(G),G;C(K)(F),F;U	F,a1;A$24,J;Q	a2;a1:A$8,J;a2:I	H,J,F;D	F,F;C(K)(F),F;q	56(E),(K,M);s	M,F;AB	ad;I	F<<4,K,F;q(F),(F,v);A	Ty3(SB),K;s	K,F;j	ac
A	E,m+0(FP)
C	H,l0+8(FP)
A(v),J;A	G,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a5;A	32(E),G;A	·_consts+1400(SB),F;C(G)(F),F;U	F,a3;A	·_consts+1408(SB),F;C(G)(F),G;q	56(E),(F,K);s	K,G;AB	ab;I	G<<4,F,G;q(G),(G,v);A	Ty9(SB),H;s	H,G;j	aa;A(v),J
C	l0+8(FP),H
O(J)
A	m+0(FP),J
C	40(J),G;N	G,a5;A	32(J),G;A	·_consts+1416(SB),F;C(G)(F),K;V	E,K,K;C	K,(G)(F);A	·_consts+1424(SB),F;C(G)(F),K;V$1,K,K;C	K,(G)(F);Q	a4;a3:A	E,J;a4:A	·_consts+1432(SB),F;C(G)(F),G;q	56(J),(F,K);s	K,G;AB	a9;I	G<<4,F,G;q(G),(E,v);A	Ty3(SB),H;s	H,E;j	a8;A(v),G;A	J,E
C	l0+8(FP),H
O(G)
A	m+0(FP),J
C	40(J),G;U	G,a7;a5:
Y(Z)
a6:A	E,J;a7:C	80(J),E;I$32,E,E;C	E,80(J)
Y(Z)
a8:A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	G,E;A	Ty1(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);ae:AR$0;Q	ae

TEXT ·Fn24328(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),M;C	80(E),P;V$16,P,W;C	W,80(E);I$192,J,W;D	W,W;C(M)(W),W;N	W,a1;A	g,H;a0:C	P,80(E);w$255,H,E
C E,r0+16(FP)
Y(Z)
a1:D	W,f;C(M)(f),f;I$4,f,T;D	T,T;C(M)(T),T;AM$4,T,a3;AY$3,T;j	a2;I$4,W,W;D	W,W;C(M)(W),W;N	W,a1;A	g,H;Q	a0;a2:A	g,H;Q	a0;a3:V$4,P,T;D	T,T;C	g,(M)(T);I$52,f,f;D	f,f;C(M)(f),M;q	56(E),(f,X);s	X,M;AB	a6;I	M<<4,f,M;q(M),(M,v);A	Ty6(SB),f;s	f,M;j	a5
A	E,m+0(FP)
C	P,44a;A	T,48a;A(v),M;V$4,P,F;A	H,J;A$9,G;A	g,K;A	W,H;O(M)
A	m+0(FP),M
C	40(M),P;N	P,a4;A	32(M),J;A	48a,G;C(J)(G),J;R$255,J;z	LS,J,g,J;R$0,E;z	EQ,J,g,H;A	M,E;C	44a,P;Q	a0;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	M,E;A	f,H;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);AR$0

TEXT ·Fn24426(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;C	80(E),M;V$16,M,P;C	P,80(E);V$12,M,P;V$8,M,W;D	W,W;A	g,(K)(W);D	P,P;C	J,(K)(P);D	J,f;C(K)(f),f;U	f,a3;V$4,M,T;D	T,T;C(K)(T),X;U	X,a0;D	X,X;C(K)(X),X;C	X,(K)(T);N	X,a5;a0:C(K)(W),X;I$16,J,c;D	c,c;C(K)(c),c;R	X,c;Ad	a3;I	X<<2,f,f;Q	a2;a1:I$4,f,f;a2:D	f,k;C(K)(k),k;N	k,a4;I$1,X,X;R	X,c;j	a1;a3:A	g,X;Q	a5;a4:C	k,(K)(T);I$1,X,f;C	f,(K)(W);A	k,X;a5:U	X,a6
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	M,48a;A	W,64a;A	P,56a;Q	a9;a6:A	g,H;a7:C	M,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a8:A	k,X;a9:I$4,X,f;D	f,f;C(K)(P),T;D	T,X;C(K)(f),f;C(K)(X),X;U	X,ad;V$4,M,c;D	c,c;C(K)(c),k;U	k,aa;D	k,k;C(K)(k),k;C	k,(K)(c);N	k,af;aa:C(K)(W),k;I$16,T,T;D	T,T;C(K)(T),T;R	k,T;Ad	ad;I	k<<2,X,X;Q	ac;ab:I$4,X,X;ac:D	X,n;C(K)(n),n;N	n,ae;I$1,k,k;R	k,T;j	ab;ad:A	g,k;Q	af;ae:C	n,(K)(c);I$1,k,T;C	T,(K)(W);A	n,k;af:C	k,52a;D	f,f;C(K)(f),f;Q	ah;ag:A	32(K),T;A	K,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	48a,M;A	56a,P;A	64a,W;C	52a,k;C	44a,f;A	T,K;ah:U	f,ai;I$4,f,T;D	T,T;I$12,f,f;D	f,f;q	56(E),(X,c);C	F,n;C(K)(T),T;C(K)(f),K;s	c,n;AB	an;I	n<<4,X,f;q(f),(f,v);A	Ty12(SB),X;s	X,f;j	am;C	K,44a;A(v),K;A	G,F;A	T,G;A	H,M;A	J,H;A	M,J;O(K)
A	m+0(FP),K
C	40(K),M;N	M,ak;R$1,E;j	ag;Q	aj;ai:N	k,a8;Q	al;aj:A	K,E;C	48a,M;A$1,H;Q	a7;ak:A	g,E
C E,r0+24(FP)
Y(Z)
al:A	g,H;Q	a7;am:A	f,E;A	X,H;A	Ty1(SB),J;O	Tsig(SB);an:O	Tbnd(SB);AR$0

TEXT ·Fn24464(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a2
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),J;I$4,H,G;D	G,G;A	G,72a;D	H,F;C(J)(G),K;C	K,68a;C(J)(F),J;U	J,a0;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn25480(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1
C	l0+8(FP),H
a0:I$8,H,H;A E,8a;C H,16a;O ·gcasmFwdFn24276(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1
C	l0+8(FP),J
I$40,J,H;A E,8a;C H,16a;O ·gcasmFwdFn24276(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1
C	l0+8(FP),J
I$72,J,H;A E,8a;C H,16a;O ·gcasmFwdFn24796(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),J
C	l0+8(FP),G
I$76,G,G;D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn24599(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1
C	l0+8(FP),J
I$80,J,H;A E,8a;C H,16a;O ·gcasmFwdFn24276(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1
C	l0+8(FP),J
I$112,J,H;A E,8a;C H,16a;O ·gcasmFwdFn24276(SB)
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),G
C	l0+8(FP),F
I$144,F,K;D	K,K;A	·_consts+1456(SB),M;C(G)(M),M;q	56(E),(P,W);C(G)(K),H;s	W,M;AB	a6;I	M<<4,P,G;q(G),(G,v);A	Ty3(SB),K;s	K,G;j	a5;A(v),J;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a1;A	32(E),F;A	F,80a
C	l0+8(FP),H
A	g,J;A$176,G;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);A	72a,F;C	68a,K;A	80a,M;C	K,(M)(F);A	·_consts+1456(SB),F;C(M)(F),F
A	m+0(FP),E
q	56(E),(K,M);s	M,F;AB	a4;I	F<<4,K,G;q(G),(G,v);A	Ty3(SB),H;s	H,G;j	a3;A(v),J
C	l0+8(FP),H
O(J)
A	m+0(FP),J
C	40(J),J;U	J,a2;a1:
Y(Z)
a2:
Y(Z)
a3:A	G,E;A	Ty1(SB),J;O	Tsig(SB);a4:O	Tbnd(SB);a5:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);AR$0

TEXT ·Fn24466(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),P;C	80(E),W;C	W,96a;V$16,W,f;C	f,80(E);I$8,K,f;D	f,f;C(P)(f),f;C	f,100a;I$4,f,T;D	T,T;I$40,f,H;V$4,W,M;C(P)(T),P;C	P,92a;A$16171,F;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn24288(SB);C 40a,E
A	m+0(FP),P
C	40(P),W;N	W,a1;A	32(P),F;U	E,a3;R$81,E;j	a0;C	100a,H;I$172,H,H;D	H,H;d(F)(H),J;AO$8,J,J;t	J,(F)(H);C	96a,H;A$-504,J;Q	a5;a0:A	P,E;C	92a,H;A$9147739,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn24486(SB)
A	m+0(FP),F
C	40(F),K;U	K,a2;a1:A	g,E
C E,r0+32(FP)
Y(Z)
a2:C	96a,H;A	F,P;A$-902,J;Q	a5;a3:C	96a,H;V$4,H,J;D	J,J;C(F)(J),J;N	J,a4;A$-504,J;Q	a5;a4:R$0,J;A$-902,G;z	LT,G,J,J;a5:C	H,80(P);A	J,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn24541(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;D	H,G;C(J)(G),G;D	G,F;C(J)(F),F;U	F,a1;I$8,H,K;D	K,K;C(J)(K),M;U	M,a0;D	M,M;C(J)(M),M;C	M,(J)(K);N	M,a2;a0:I$4,H,H;D	H,H;C(J)(H),M;I$16,G,G;D	G,G;C(J)(G),G;R	M,G;Ad	a1;I	M<<2,F,F;Q	a4;a1:A	g,M;a2:A	M,E
C E,r0+16(FP)
Y(Z)
a3:I$4,F,F;a4:D	F,P;C(J)(P),E;N	E,a5;I$1,M,M;R	M,G;j	a3;Q	a1;a5:C	E,(J)(K);I$1,M,G;C	G,(J)(H)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn24651(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$4,H,F;D	F,F;I$4,J,K;D	K,K;C(G)(K),K;C(G)(F),F;U	F,a0;A$1,M;Q	a1;a0:R$0,K;AG	EQ,M;V$1,M,M;a1:I$20,H,P;D	P,P;I$20,J,W;D	W,W;C(G)(P),P;C(G)(W),W;U	F,a6;U	K,a6
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	P,68a;C	W,64a;D	H,F;C(G)(F),H;D	J,F;C(G)(F),J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E;U	E,a2;A	E,F;Q	a5;a2:C	68a,E;U	E,a3;C	64a,G;A$1,F;Q	a4;a3:C	64a,G;R$0,G;AG	EQ,F;V$1,F,F;a4:U	E,a5;U	G,a5
C	l0+8(FP),G
I$16,G,G
C	l1+12(FP),F
I$16,F,F
A	m+0(FP),E
A	32(E),K;D	G,G;C(K)(G),H;D	F,G;C(K)(G),J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E;A	E,F;a5:A	F,M;a6:A	M,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn24883(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),E;I$12,H,F;D	F,F;AH	g,(E)(F);I$4,H,F;D	F,F;A	g,(E)(F);D	H,F;C	G,(E)(F);I$16,H,F;D	F,F;AH	g,(E)(F);I$32,G,G;D	G,G;AA(E)(G),G;I$14,H,F;D	F,F;AH	G,(E)(F);I$304,J,J;D	J,J;C(E)(J),J;I$18,H,H;D	H,H;d(E)(H),G;w$248,G,G;AO$1,G,G;t	G,(E)(H);R$1,J;u	a0;AW$2,J,H;AW$3,J,G;w$64,G,G;w$1,J,K;A	g,M;V	K,M,K;w$3,K,K;w$8,H,M;AO	K,M,K;AO	K,G,G;w$64,J,J;AO$384,G,K;w$16,H,H;R$0,J;z	NE,K,G,J;AO	J,H,H;U	H,a0;AH	H,(E)(F);a0:
Y(Z)

TEXT ·Fn24908(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),G;C	80(E),F;C	F,64a;V$32,F,F;C	F,68a;C	F,80(E);I$16,H,F;D	F,F;C(G)(F),H;A$8746239,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn25192(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),K
C	l2+16(FP),M
I$4,M,M;D	M,M;C(K)(M),M;N	E,a0;A$2,E;Q	a4;a0:U	M,a1;D	M,P;d(K)(P),P;C	64a,W;V$16,W,f;D	f,f
C	l1+12(FP),T
C	T,(K)(f);V$12,W,f;D	f,f;V$16,W,F;R$0,P;A$9359020,P;z	NE,M,P,M;C	M,(K)(f)
C	l0+8(FP),H
A	E,J;A	G,E;A$8612899,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn24897(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a2;A	K,G;Q	a4;a1:C	68a,F;D	F,M
C	l1+12(FP),P
C	P,(K)(M)
C	l0+8(FP),H
A	E,J;A	G,E;A$8620404,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn24897(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a3;a2:A	g,E
C E,r0+24(FP)
Y(Z)
a3:A	K,G;a4:C	64a,H;C	H,80(G)
C E,r0+24(FP)
Y(Z)

TEXT ·Fn24944(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),G;C	80(E),F;C	F,64a;V$32,F,F;C	F,68a;C	F,80(E);I$16,H,F;D	F,F;C(G)(F),H;A$8746280,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn25192(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),K
C	l2+16(FP),M
I$4,M,M;D	M,M;C(K)(M),M;N	E,a0;A$2,E;Q	a4;a0:U	M,a1;D	M,P;d(K)(P),P;C	64a,W;V$16,W,f;D	f,f
C	l1+12(FP),T
C	T,(K)(f);V$12,W,f;D	f,f;V$16,W,F;R$0,P;A$9359020,P;z	NE,M,P,M;C	M,(K)(f)
C	l0+8(FP),H
A	E,J;A	G,E;A$8612888,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn24833(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a2;A	K,G;Q	a4;a1:C	68a,F;D	F,M
C	l1+12(FP),P
C	P,(K)(M)
C	l0+8(FP),H
A	E,J;A	G,E;A$8620378,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn24833(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a3;a2:A	g,E
C E,r0+24(FP)
Y(Z)
a3:A	K,G;a4:C	64a,H;C	H,80(G)
C E,r0+24(FP)
Y(Z)

TEXT ·Fn24965(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),E;I$72,H,F;D	F,F;d(E)(F),K;w$1,K,M;R	M,J;u	a1;I$8,G,M;D	M,M;A(E)(M),P;I$64,H,W;D	W,W;A	P,(E)(W);D	G,G;A(E)(G),P;I$56,H,f;D	f,f;A	P,(E)(f);w$254,K,K;AO	J,K,K;t	K,(E)(F);U	J,a0;I$40,H,H;D	H,H;A	g,(E)(H);Q	a1;a0:I$48,H,J;D	J,J;A	g,(E)(J);I$32,H,J;D	J,J;A$1000000,F;A	F,(E)(J);D	H,J;A(E)(J),J;I$16,H,F;D	F,F;A	J,(E)(F);I$8,H,F;D	F,F;A(E)(F),F;I$24,H,K;D	K,K;A	F,(E)(K);I$40,H,F;D	F,F;A	J,(E)(F);I$56,H,H;A(E)(G),J;D	H,H;A	J,(E)(H);A(E)(M),H;A	H,(E)(W)
Y(Z)
a1:
Y(Z)

TEXT ·Fn24977(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	ab;a0:A	32(E),F;V$32,G,G;C	G,80(E);A	·_consts+1464(SB),G;C(F)(G),G;q	56(E),(F,K);s	K,G;AB	aa;I	G<<4,F,G;q(G),(G,v);A	Ty4(SB),F;s	F,G;j	a9
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
A(v),G;A$1,H;A$32,J;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a4;N	E,a1;A$27,H;Q	a6;a1:A	32(G),K;I$12,E,M;D	M,M;A$1000000,P;C	P,(K)(M);I$8,E,M;D	M,M;C	g,(K)(M);D	E,M;A	g,(K)(M)
C	l1+12(FP),H
A$8746218,J;A$16375,F;A	E,K;A	G,E;A	K,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn25190(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a4;U	E,a2;A	K,G;A$27,H;Q	a6;a2:A	32(K),G;A	·_consts+1464(SB),F;C(G)(F),G;q	56(K),(F,M);s	M,G;AB	a8;I	G<<4,F,G;q(G),(E,v);A	Ty4(SB),H;s	H,E;j	a7;A(v),G;A	K,E;A$1,H;A$8,J;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a4;N	E,a3;A$27,H;Q	a6;a3:
C	l0+8(FP),H
A$8398601,J;A$16376,F;A	E,K;A	G,E;A	K,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn24522(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:R$0,E;A$27,H;z	NE,H,g,H;A	K,G;a6:C	80(G),J;I$32,J,J;C	J,80(G);A	H,E
C E,r0+16(FP)
Y(Z)
a7:A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:AR$0;Q	ab

TEXT ·Fn25089(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),G;C	80(E),F;C	F,64a;V$32,F,F;C	F,68a;C	F,80(E);I$16,H,F;D	F,F;C(G)(F),H;A$8746156,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn25192(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),K
C	l2+16(FP),M
I$4,M,M;D	M,M;C(K)(M),M;N	E,a0;A$2,E;Q	a4;a0:U	M,a1;D	M,P;d(K)(P),P;C	64a,W;V$16,W,f;D	f,f
C	l1+12(FP),T
C	T,(K)(f);V$12,W,f;D	f,f;V$16,W,F;R$0,P;A$9359020,P;z	NE,M,P,M;C	M,(K)(f)
C	l0+8(FP),H
A	E,J;A	G,E;A$8612888,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn24833(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a2;A	K,G;Q	a4;a1:C	68a,F;D	F,M
C	l1+12(FP),P
C	P,(K)(M)
C	l0+8(FP),H
A	E,J;A	G,E;A$8620378,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn24833(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a3;a2:A	g,E
C E,r0+24(FP)
Y(Z)
a3:A	K,G;a4:C	64a,H;C	H,80(G)
C E,r0+24(FP)
Y(Z)

TEXT ·Fn25099(SB),$48-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C	80(E),M;C	96(E),P;V	P,M,P;R$65536,P;AN	a0;O Hp0(SB);Q	a8;a0:V$32,M,M;A	32(E),P;C	M,80(E);R$11,G;j	a1;I$8,H,M;D	M,M;C(P)(M),M;U	M,a2;I$36,M,H;D	H,H;C(P)(H),H;I$20,H,J;D	J,J;AA(P)(J),J;D	F,G;C	J,(P)(G);I$4,H,H;D	H,H;C(P)(H),H;D	K,J;C	H,(P)(J);A	g,H;Q	a4;a1:R$15,G;j	a2;D	K,H;C	g,(P)(H);A	g,H;Q	a4;a2:I$4,H,M;D	M,M;C(P)(M),H;N	H,a3;A$48,H;Q	a4;a3:D	H,M;C(P)(M),M;I$52,M,M;D	M,M;C(P)(M),M;q	56(E),(P,W);s	W,M;AB	a7;I	M<<4,P,M;q(M),(M,v);A	Ty6(SB),P;s	P,M;j	a6
A	E,m+0(FP)
A(v),M;O(M)
A	m+0(FP),M
C	40(M),P;N	P,a5;A	E,H;A	M,E;a4:C	80(E),J;I$32,J,J;C	J,80(E);A	H,E
C E,r0+32(FP)
Y(Z)
a5:A	g,E
C E,r0+32(FP)
Y(Z)
a6:A	M,E;A	P,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:AR$0;Q	a8

TEXT ·Fn25158(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$8,H,F;D	F,F;C(G)(F),K;I$4,H,M;D	M,M;C(G)(M),M;R	K,M;Ad	a0;D	H,H;C(G)(H),H;I	K<<3,H,H;A	g,P;V	K<<6,P,W;Q	a3;a0:A$-1,E;A$-1,H;A	g,K;a1:D	J,J;C	E,(G)(J);C	H,(G)(F);A	K,E
C E,r0+16(FP)
Y(Z)
a2:I$8,H,H;V$64,W,W;a3:D	H,f;A(G)(f),f;As	f,a4;I$1,K,K;R	K,M;j	a2;Q	a0;a4:RBIT	f,M;CLZ	M,M;V	W,M,E;A	K,H;A$1,K;Q	a1

TEXT ·Fn25193(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;I$4,H,G;D	G,G;C(J)(G),G;U	G,a3;I$20,H,G;D	G,G;C(J)(G),G;N	G,a0;I$44,H,G;D	G,G;C(J)(G),G;U	G,a2;a0:I$144,G,G;D	G,G;C(J)(G),E;R	E,H;u	a1;I$432,H,G;D	G,G;A(J)(G),G;I$432,E,F;D	F,F;A	G,(J)(F);I$440,H,G;D	G,G;A(J)(G),G;I$440,E,F;D	F,F;A	G,(J)(F);I$1000,H,G;D	G,G;A(J)(G),G;I$1000,E,F;D	F,F;A	G,(J)(F);I$952,H,G;D	G,G;A(J)(G),G;I$952,E,F;D	F,F;A	G,(J)(F);I$976,H,G;D	G,G;A(J)(G),G;I$976,E,F;D	F,F;A	G,(J)(F);I$1076,H,H;D	H,H;C(J)(H),H;I$1076,E,G;D	G,G;C(J)(G),F;w$-3,F,F;w$2,H,H;AO	H,F,H;C	H,(J)(G);a1:
C E,r0+16(FP)
Y(Z)
a2:A	H,E
C E,r0+16(FP)
Y(Z)
a3:A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn25346(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),K;V$32,K,M;A	32(E),P;C	M,80(E);N	G,a0;A	g,W;Q	a5;a0:D	G,W;d(P)(W),W;U	W,a5
A	E,m+0(FP)
C	K,76a;R$47,W;u	a1
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	M,84a;A	G,H;A	g,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37794(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;N	E,a2
C	l3+20(FP),K
D	K,K;A$1,M;t	M,(F)(K);A	G,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	76a,K;C	84a,M;A	F,P;a1:V$28,K,F;D	F,F;C	G,(P)(F);D	M,F;C	J,(P)(F);A$8610180,J;A	M,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn25396(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;C	76a,K;A	E,W;A	F,E;Q	a5;a2:C	E,80a;C	76a,K;V$12,K,M;D	M,M;C	E,(F)(M);V$16,K,M;D	M,M
C	l1+12(FP),P
C	P,(F)(M);V$16,K,F;A	G,E
C	l0+8(FP),H
A$8610180,J;A	F,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn25396(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:A	g,E
C E,r0+24(FP)
Y(Z)
a4:C	E,72a;A	F,E;C	80a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	76a,K;C	72a,W;a5:C	K,80(E);A	W,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn25347(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),F;C	80(E),K;V$64,K,M;C	M,80(E);I$4,G,P;D	P,P;C(F)(P),W;U	W,a4
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,l2+16(FP)
C	K,72a;C	M,76a;A	P,80a;V$48,K,M;D	M,M;C	J,(F)(M);V$48,K,G;A$9510123,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn25396(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a7;U	E,a0;C	72a,K;A	E,H;A	F,E;Q	a6;a0:A	32(F),K
C	l2+16(FP),M
D	M,M;C(K)(M),J;A	80a,M;C(K)(M),G;C	72a,K;V$32,K,H;A	F,E;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn25063(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a7;U	E,a1;C	72a,K;A	E,H;A	F,E;Q	a6;a1:A	32(F),K;A	g,E;Q	a3;a2:A	32(F),M;I$1,K,E;A	M,K;a3:C	E,68a;C	72a,M;I	M,E,M;V$32,M,M;D	M,M;d(K)(M),M;C	76a,G;D	G,P;C	M,(K)(P);A	F,E
C	l0+8(FP),H
A$8432604,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn25396(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a7;N	E,a5;C	68a,K;R$31,K;j	a2;A	F,E;C	72a,K;a4:A	g,H;Q	a6;a5:C	72a,K;A	E,H;A	F,E;a6:C	K,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a7:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn25365(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),G;I$16,H,F;D	F,F;A	F,80a;C(G)(F),H;A$8746260,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn25192(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;A	32(G),F
C	l1+12(FP),H
N	H,a0;U	E,a0
C	l0+8(FP),H
A	E,J;A	G,E;A$52,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn25384(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),F;A	E,G;a0:A	80a,K;C(F)(K),H;A	G,E;A$8746260,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn25192(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;C	E,76a;A	G,E
C	l0+8(FP),H
A$8398643,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn24524(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;C	76a,H;N	H,a1;A$2,E;Q	a7;a1:N	E,a2;A$2,E;Q	a7;a2:
C	l1+12(FP),J
N	J,a3;A	H,J;A	g,F
C	l0+8(FP),H
A	E,K;A	G,E;A	K,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn25366(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a4;A	K,G;A	E,J;a3:C	J,72a;A	G,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn24803(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a5;a4:A	g,E
C E,r0+24(FP)
Y(Z)
a5:U	E,a6;A$42,E;Q	a7;a6:A	32(J),H
C	l0+8(FP),G
I$199,G,G;D	G,G;d(H)(G),F;w$252,F,F;t	F,(H)(G);C	72a,E;a7:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn25424(SB),$16-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;I$4,H,J;D	J,J;C(E)(J),G;U	G,a0;D	H,H;C(E)(H),F;V$1,G,G;Q	a2;a0:
Y(Z)
a1:V$1,G,G;a2:D	F,K;d(E)(K),K;R$32,K;AG	NE,M;R$9,K;AG	NE,K;AY	M,K;j	a3;C	G,(E)(J);I$1,F,F;C	F,(E)(H);N	G,a1;Q	a0;a3:C(E)(H),H;Q	a5;a4:V$1,G,G;a5:I	H,G,F;D	F,F;d(E)(F),F;R$32,F;AG	NE,K;R$9,F;AG	NE,F;AY	K,F;j	a0;C	G,(E)(J);N	G,a4;Q	a0

TEXT ·Fn25509(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),K;I$56,H,M;D	M,M;C(K)(M),M;U	M,a0;D	J,P;C(K)(P),P;I$1623,P,P;D	P,P;d(K)(P),P;R$0,P;AG	EQ,P;AD	M,P,P;AU$0,P,a1;a0:I$12,J,P;D	P,P;C(K)(P),P;U	P,a6;Q	a2;a1:I$12,J,P;D	P,P;C(K)(P),P;N	P,a6;a2:I$92,H,P;D	P,P;d(K)(P),P;AM$1,P,a6;I$8,J,P;D	P,P;C(K)(P),P;R	M,P;AN	a6;I$40,H,M;D	M,M;C(K)(M),P;N	P,a4;I$4,J,J;D	J,J;C(K)(J),G;U	G,a3;C	G,(K)(M);a3:C	H,(K)(J);Q	a6;a4:
A	E,m+0(FP)
A$9260152,H;A$9125777,J;A$2447,G;A$9108566,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;N	K,a5;O Hp0(SB);Q	a7;a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:Q	a7

TEXT ·Fn25600(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;I$76,H,G;D	G,G;C(J)(G),G;I$328,G,G;D	G,G;C(J)(G),G;N	G,a2;a0:A	g,E
C E,r0+16(FP)
Y(Z)
a1:A	F,G;a2:D	G,F;C(J)(F),F;I$16,G,K;D	K,K;C(J)(K),K;R$5,K;Af	a4;I$12,G,M;D	M,M;C(J)(M),M;I$1,M,P;D	P,P;C(J)(P),P;D	M,M;d(J)(M),M;AL$16,P,W;AD	P,W,W;A$4278255360,f;w	f,W,W;AL$8,P,P;AD	W>>8,P,P;R$94,M;j	a3;I$28,H,M;D	M,M;C(J)(M),M;R	P,M;j	a4;Q	a5;a3:R$95,M;j	a4;I$28,H,M;D	M,M;C(J)(M),M;R	P,M;j	a4;I$66,H,M;D	M,M;d(J)(M),M;R$2,M;u	a5;a4:N	F,a1;Q	a0;a5:I$20,G,H;D	H,H;C(J)(H),H;V	H,K,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn25671(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	aa;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
V$32,F,G;C	G,80(E);A$56,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn25725(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;U	E,a4;C	E,68a;A	32(G),F;I$36,E,K;D	K,K;A$16614,M;C	M,(F)(K);I$32,E,K;D	K,K;A$16615,M;C	M,(F)(K);I$40,E,K;D	K,K
C	l0+8(FP),M
C	M,(F)(K)
C	l1+12(FP),H
U	H,a1;A	E,H;A$-1,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn14993(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;A	32(G),F;Q	a2;a1:A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn15007(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a5;A	32(J),F;A	J,G;a2:U	E,a3
C	l0+8(FP),J
I$12,J,K;D	K,K;C(F)(K),F;q	56(G),(K,M);s	M,F;AB	a9;I	F<<4,K,F;q(F),(E,v);A	Ty10(SB),H;s	H,E;j	a8;A(v),F;A	G,E;C	68a,H;O(F)
A	m+0(FP),G
C	40(G),F;N	F,a5;A$-40,E;Q	a7;a3:
C	l2+16(FP),H
D	H,H;C	68a,J;C	J,(F)(H);A	g,E;Q	a7;a4:A	G,E
C	l0+8(FP),H
A$-6,J;A$8738681,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn25714(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a6;a5:A	g,E
C E,r0+24(FP)
Y(Z)
a6:A	F,G;a7:C	80(G),H;I$32,H,H;C	H,80(G)
C E,r0+24(FP)
Y(Z)
a8:A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn25877(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),F;C	F,72a;V$16,F,K;C	K,80(E);U	H,a2;V$9,F,J;C	J,76a;A$9,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn25836(SB)
A	m+0(FP),E
C	40(E),F;N	F,a3;A	32(E),F
C	l0+8(FP),H
I$220,H,K;D	K,K;I$391,H,M;D	M,M;d(F)(M),M;C(F)(K),K;AU$5,M,a0;w$768,K,K;R$768,K;AG	NE,K;Q	a1;a0:AY$2048,K;AG	EQ,K;a1:U	K,a2;I$416,H,K;D	K,K;A	K,80a;C(F)(K),H;C	76a,J;A$9,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn14991(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;A	80a,M;C	E,(K)(M);A	F,E
C	l0+8(FP),H
a2:A	g,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn25846(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:A	g,E
C E,r0+24(FP)
Y(Z)
a4:N	E,a6;A	32(F),H;C	72a,J;V$9,J,G;D	G,G;V$5,J,K;D	K,K;V$1,J,M;D	M,M;C(H)(G),G;C(H)(K),K;d(H)(M),M
C	l0+8(FP),E
U	E,a5
C	l1+12(FP),E
U	E,a5;I$160,E,P;D	P,P;t	M,(H)(P);I$156,E,M;D	M,M;I$152,E,P;D	P,P;I$8,E,W;D	W,W;AL$16,K,f;AD	f,K,f;A$4278255360,T;w	T,f,f;AL$8,K,K;AD	f>>8,K,K;AL$16,G,f;AD	f,G,f;w	T,f,f;AL$8,G,G;AD	f>>8,G,G;C	K,(H)(M);C	G,(H)(P);C(H)(W),G;AO$128,G,G;C	G,(H)(W);a5:A$3,E;Q	a7;a6:C	72a,J;A	g,E;a7:C	J,80(F)
C E,r0+24(FP)
Y(Z)

TEXT ·Fn26004(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;V$16,K,G;C	G,80(E);D	H,M;C(F)(M),M;I$4,M,P;D	P,P;C(F)(P),P;I$4,H,W;D	W,W;C(F)(W),f;V	f,P,P;R$3,P;Ad	a0;D	M,H;C(F)(H),H;I	f,H,H;D	H,H;C(F)(H),H;D	J,J;C	H,(F)(J);C(F)(W),G;I$4,G,G;C	G,(F)(W);AL$16,H,G;AD	H,G,G;A$4278255360,M;w	M,G,G;AL$8,H,H;AD	G>>8,H,H;C	H,(F)(J);A$1,H;Q	a1;a0:
A	E,m+0(FP)
C	K,68a;I$12,H,M;D	M,M;C(F)(M),M;I$16,H,P;D	P,P;C(F)(P),P;V$12,K,K;D	K,K;A$4,W;C	W,(F)(K);D	G,K;C	P,(F)(K);A	M,H;A$9334741,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn25952(SB)
A	m+0(FP),F
C	40(F),K;N	K,a2;A	F,E;C	68a,K;A	g,H;a1:C	K,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a2:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn26021(SB),$144-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$4,H,F;D	F,F;C(G)(F),K;AE$1,K;j	a0;A$26,E;Q	aa;a0:D	H,M;C(G)(M),P;I$4,P,W;D	W,W;C(G)(W),f;R	K,f;AV	a9;I$1,K,T;w$1048575,T,T;A$1048576,X;V	T,X,X;R$0,T;z	NE,X,g,T;MVN	T,X;R	X,K;Af	a1;A$26,E;Q	aa;a1:I	K,T,K;I$1,K,H;R	H,f;u	a7
A	E,m+0(FP)
C	J,l1+12(FP)
A	F,120a;A	M,112a;A	W,104a;AE$1,K;j	a2;A	g,H;A	g,K;Q	a6;a2:C	P,88a;C	H,84a;C	K,92a;A E,8a;C H,16a;O ·gcasmFwdFn25953(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;N	E,a3
C	l1+12(FP),J
A	120a,F;A	112a,M;A$26,E;Q	a8;a3:A	104a,F;C(G)(F),K;N	K,a4;C	88a,P;C	84a,H;A	E,K;A	J,E;Q	a6;a4:C	84a,M;R	M,K;C	92a,P;CSINC	LO,K,P,K;N	K,a5;C	88a,P;A	M,H;A	E,K;A	J,E;Q	a6;a5:C	E,80a;A	G,128a;C	88a,F;D	F,F;C(G)(F),F;A	E,H;A	K,G;A	J,E;A	F,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB)
A	m+0(FP),E
C	88a,P;A	128a,G;C	84a,H;C	80a,K;a6:C	H,76a;C	K,72a;D	P,J;A	J,96a;C(G)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),J
A	32(J),G;A	104a,J;C	76a,F;C	F,(G)(J);A	96a,J;C	72a,F;C	F,(G)(J)
C	l1+12(FP),J
A	120a,F;A	112a,M;a7:A	g,E;a8:N	E,aa;C(G)(M),P;C(G)(F),K;a9:D	P,H;C(G)(H),H;I	K,H,H;D	H,H;t	J,(G)(H);C(G)(F),H;I$1,H,H;C	H,(G)(F);A	g,E;aa:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn26022(SB),$144-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$4,H,F;D	F,F;C(G)(F),K;AE$3,K;Ad	a0;A$26,E;Q	aa;a0:I$2,K,M;D	H,P;C(G)(P),W;I$4,W,f;D	f,f;C(G)(f),T;R	M,T;AB	a9;w$1048575,M,X;A$1048576,c;V	X,c,c;R$0,X;z	NE,c,g,X;MVN	X,c;R	M,c;AB	a1;A$26,E;Q	aa;a1:I	K,X,K;I$2,K,H;R	H,T;u	a7
A	E,m+0(FP)
C	J,l1+12(FP)
A	F,120a;A	P,112a;A	f,104a;AE$2,K;j	a2;A	g,M;A	g,H;Q	a6;a2:C	W,88a;C	H,92a;A E,8a;C H,16a;O ·gcasmFwdFn25953(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;N	E,a3
C	l1+12(FP),J
A	120a,F;A	112a,P;A$26,E;Q	a8;a3:A	104a,F;C(G)(F),K;N	K,a4;C	88a,W;C	92a,M;A	E,H;A	J,E;Q	a6;a4:C	92a,M;R	M,K;z	LO,K,M,K;N	K,a5;C	88a,W;A	E,H;A	J,E;Q	a6;a5:C	E,84a;A	G,128a;C	88a,F;D	F,F;C(G)(F),F;A	E,H;A	K,G;A	J,E;A	F,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB)
A	m+0(FP),E
C	88a,W;A	128a,G;C	92a,M;C	84a,H;a6:C	M,80a;C	H,76a;D	W,J;A	J,96a;C(G)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),J
A	32(J),G;A	104a,J;C	80a,F;C	F,(G)(J);A	96a,J;C	76a,F;C	F,(G)(J)
C	l1+12(FP),J
A	120a,F;A	112a,P;a7:A	g,E;a8:N	E,aa;a9:AF$8,J,$24,H;AO	J<<8,H,H;C(G)(P),J;D	J,J;C(G)(J),J;C(G)(F),K;I	K,J,J;D	J,J;AH	H,(G)(J);C(G)(F),H;I$2,H,H;C	H,(G)(F);A	g,E;aa:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn26023(SB),$144-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$4,H,F;D	F,F;C(G)(F),K;AE$5,K;Ad	a0;A$26,E;Q	aa;a0:I$4,K,M;D	H,P;C(G)(P),W;I$4,W,f;D	f,f;C(G)(f),T;R	M,T;AB	a9;w$1048575,M,X;A$1048576,c;V	X,c,c;R$0,X;z	NE,c,g,X;MVN	X,c;R	M,c;AB	a1;A$26,E;Q	aa;a1:I	K,X,K;I$4,K,H;R	H,T;u	a7
A	E,m+0(FP)
C	J,l1+12(FP)
A	F,120a;A	P,112a;A	f,104a;AE$4,K;j	a2;A	g,M;A	g,H;Q	a6;a2:C	W,88a;C	H,92a;A E,8a;C H,16a;O ·gcasmFwdFn25953(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;N	E,a3
C	l1+12(FP),J
A	120a,F;A	112a,P;A$26,E;Q	a8;a3:A	104a,F;C(G)(F),K;N	K,a4;C	88a,W;C	92a,M;A	E,H;A	J,E;Q	a6;a4:C	92a,M;R	M,K;z	LO,K,M,K;N	K,a5;C	88a,W;A	E,H;A	J,E;Q	a6;a5:C	E,84a;A	G,128a;C	88a,F;D	F,F;C(G)(F),F;A	E,H;A	K,G;A	J,E;A	F,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB)
A	m+0(FP),E
C	88a,W;A	128a,G;C	92a,M;C	84a,H;a6:C	M,80a;C	H,76a;D	W,J;A	J,96a;C(G)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),J
A	32(J),G;A	104a,J;C	80a,F;C	F,(G)(J);A	96a,J;C	76a,F;C	F,(G)(J)
C	l1+12(FP),J
A	120a,F;A	112a,P;a7:A	g,E;a8:N	E,aa;a9:C(G)(P),H;D	H,H;C(G)(H),H;C(G)(F),K;I	K,H,H;D	H,H;AL$16,J,K;AD	K,J,K;A$4278255360,M;w	M,K,K;AL$8,J,J;AD	K>>8,J,J;C	J,(G)(H);C(G)(F),H;I$4,H,H;C	H,(G)(F);A	g,E;aa:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn26024(SB),$144-28
L
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),J
A	32(E),G;I$4,H,F;D	F,F;C(G)(F),K;AE$9,K;Ad	a0;A$26,E;Q	aa;a0:I$8,K,M;D	H,P;C(G)(P),W;I$4,W,f;D	f,f;C(G)(f),T;R	M,T;AB	a9;w$1048575,M,X;A$1048576,c;V	X,c,c;R$0,X;z	NE,c,g,X;MVN	X,c;R	M,c;AB	a1;A$26,E;Q	aa;a1:I	K,X,K;I$8,K,H;R	H,T;u	a7
A	E,m+0(FP)
A	J,l1+16(FP)
A	F,120a;A	P,112a;A	f,104a;AE$8,K;j	a2;A	g,M;A	g,H;Q	a6;a2:C	W,88a;C	H,92a;A E,8a;C H,16a;O ·gcasmFwdFn25953(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;N	E,a3
A	l1+16(FP),J
A	120a,F;A	112a,P;A$26,E;Q	a8;a3:A	104a,F;C(G)(F),K;N	K,a4;C	88a,W;C	92a,M;A	E,H;A	J,E;Q	a6;a4:C	92a,M;R	M,K;z	LO,K,M,K;N	K,a5;C	88a,W;A	E,H;A	J,E;Q	a6;a5:C	E,84a;A	G,128a;C	88a,F;D	F,F;C(G)(F),F;A	E,H;A	K,G;A	J,E;A	F,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB)
A	m+0(FP),E
C	88a,W;A	128a,G;C	92a,M;C	84a,H;a6:C	M,80a;C	H,76a;D	W,J;A	J,96a;C(G)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),J
A	32(J),G;A	104a,J;C	80a,F;C	F,(G)(J);A	96a,J;C	76a,F;C	F,(G)(J)
A	l1+16(FP),J
A	120a,F;A	112a,P;a7:A	g,E;a8:N	E,aa;a9:C(G)(P),H;D	H,H;C(G)(H),H;C(G)(F),K;I	K,H,H;D	H,H;w$65280,J,K;AW$40,K,K;AO	J<<56,K,K;w$16711680,J,M;w$4278190080,J,P;AW$8,P,P;AO	M<<24,P,M;AO	K,M,K;Ak$8,J,M;w$4278190080,M,M;Ak$24,J,P;w$16711680,P,P;AO	M,P,M;Ak$40,J,P;w$65280,P,P;AO	J>>56,P,J;AO	M,J,J;AO	J,K,J;A	J,(G)(H);C(G)(F),H;I$8,H,H;C	H,(G)(F);A	g,E;aa:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn26214(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;D	G,M;C(K)(M),P;N	P,a3
C	J,l1+12(FP)
C	F,l3+20(FP)
A	·_consts+1472(SB),P;I	H,P,P;D	P,P;C(K)(P),P;D	P,W;A$2147418093,f;s	f,W;Ad	a0;A	g,G;Q	a2;a0:A	M,80a;I$19,P,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;N	E,a1;A	J,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l3+20(FP),F
A	80a,M;A	G,K;A	g,G;Q	a2;a1:I$19,E,M;w$-16,M,M;V$4,M,P;D	P,P;C	E,(G)(P);A	J,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l3+20(FP),F
A	G,K;A	M,G;A	80a,M;a2:C	G,(K)(M);N	G,a3;I$44,H,M;D	M,M;C(K)(M),H;A$2,J;A$8863582,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn26098(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K
C	l0+8(FP),H
C	l1+12(FP),J
C	l3+20(FP),F
a3:A$14172,G;I	G,H,G;Q	a6;a4:
Y(Z)
a5:I$4,J,J;I$4,G,G;V$1,F,F;a6:U	F,a8;D	J,M;C(K)(M),P;N	P,a5;C	F,68a;A	M,80a;C	G,72a;C	J,76a;D	G,G;C(K)(G),J;A$8,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn26111(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	80a,K;C	E,(F)(K);U	E,a7;A	G,E
C	l0+8(FP),H
C	76a,J;C	72a,G;A	F,K;C	68a,F;Q	a5;a7:
C	l0+8(FP),K
I$44,K,K;D	K,K;C(F)(K),H;A	G,E;A$2,J;A$9160231,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn26098(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),K
C	l0+8(FP),H
C	76a,J;C	72a,G;C	68a,F;Q	a5;a8:
Y(Z)

TEXT ·Fn26323(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),E;A	g,M;Q	a1;a0:I	J<<2,P,H;I$64,G,G;I$2,M,M;a1:R	M,K;Ad	a4;A	H,P;A	g,W;Q	a3;a2:I	J<<1,H,f;D	f,T;AA(E)(T),T;I$2,H,X;D	X,X;AA(E)(X),X;D	H,c;AA(E)(c),c;I$2,f,f;D	f,f;AA(E)(f),f;I	c,X,X;I	T,X,T;I	T,f,f;I	f,f,f;I	W,G,T;D	T,T;AH	f,(E)(T);I$4,H,H;I$2,W,W;a3:R	W,F;AV	a2;Q	a0;a4:
Y(Z)

TEXT ·Fn26372(SB),$96-40
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
A	32(E),f;A	g,T;A	g,X;Q	a1;a0:I	T,K,c;D	c,c;d(f)(c),c;I	X,c,X;I$1,T,T;a1:R	T,G;j	a0;A	F,K;Q	a3;a2:D	M,T;d(f)(T),T;I	X,T,X;I$1,M,M;V$1,F,F;a3:N	F,a2
A	E,m+0(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	K,84a
C	P,l6+32(FP)
C	W,l7+36(FP)
C	X,80a;A	K,F;Q	a5;a4:I	H,J,H;V$1,K,K;a5:U	K,a6;U	G,a4;C	H,76a;C	K,72a;I	G,F,F;D	F,F;I	F>>1,X,F;D	F,F;C	P,K;w$31,K,K;Ak	K,F,F;AZ	W,F,F;AF$16,F,$16,J;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB)
A	m+0(FP),E
C	76a,H
C	l1+12(FP),J
C	l2+16(FP),G
C	84a,F;C	72a,K
C	l6+32(FP),P
C	l7+36(FP),W
C	80a,X;Q	a4;a6:
Y(Z)

TEXT ·Fn26519(SB),$16-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),E;I	F,M,M;V$1,M,M;D	M,M;d(E)(M),M;A	g,P;Q	a1;a0:I	H,J,H;I$1,P,P;a1:R	P,F;u	a4;I	P,F,W;A$24792236,f;I	W,f,W;D	W,W;d(E)(W),W;A	g,f;Q	a3;a2:I	K,f,T;D	T,T;d(E)(T),T;A	g,X;V	W,X,c;w$255,c,c;AZ	M,c,c;AT	T,c,W,T;I$128,T,T;AF$8,T,$24,T;I	H,f,c;D	c,c;t	T,(E)(c);I$1,f,f;a3:R	f,G;j	a2;Q	a0;a4:
Y(Z)

TEXT ·Fn26685(SB),$32-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),E;A	F,M;A	g,P;Q	a1;a0:D	K,W;AA(E)(W),W;I	P,W,P;I$2,K,K;V$1,F,F;a1:N	F,a0;D	M,F;I	F>>1,P,F;N	M,a2
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	M,12a;A	E,16a;C	F,8a;O Hp1(SB);A	16a,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	8a,F;C	12a,M;a2:U	M,a8;Av	M,F,F;A	g,K;Q	a4;a3:I	J<<1,H,H;I$1,K,K;a4:R	K,M;u	a7;A	g,P;Q	a6;a5:I	H,P,W;D	W,W;AH	F,(E)(W);I$2,P,P;a6:I	G,G,W;R	W,P;j	a5;Q	a3;a7:
Y(Z)
a8:O	Tdiv(SB);AR$0

TEXT ·Fn26725(SB),$32-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),E;A	G,M;A	g,P;Q	a1;a0:D	K,W;AA(E)(W),W;I	P,W,P;I$2,K,K;V$1,G,G;a1:N	G,a0;D	M,G;I	G>>1,P,G;N	M,a2
C	H,l0+8(FP)
C	J,l1+12(FP)
C	M,12a
C	F,l3+20(FP)
A	E,16a;C	G,8a;O Hp1(SB);A	16a,E
C	l0+8(FP),H
C	l1+12(FP),J
C	8a,G
C	l3+20(FP),F
C	12a,M;a2:U	M,a8;Av	M,G,G;A	g,K;Q	a4;a3:I	J<<1,H,H;I$1,K,K;a4:R	K,F;u	a7;A	g,P;Q	a6;a5:I	H,P,W;D	W,W;AH	G,(E)(W);I$2,P,P;a6:I	M,M,W;R	W,P;j	a5;Q	a3;a7:
Y(Z)
a8:O	Tdiv(SB);AR$0

TEXT ·Fn2676(SB),$16-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),M;U	G,a0;D	G,P;C	g,(M)(P);a0:U	F,a1;D	F,P;C	g,(M)(P);a1:U	K,a2;D	K,P;C	g,(M)(P);a2:U	H,a4;D	H,H;C(M)(H),H;U	H,a3;N	J,ab;Q	a6;a3:A$-6,E;Q	a5;a4:A$-6,E;a5:
C E,r0+32(FP)
Y(Z)
a6:U	G,a7;D	H,J;C(M)(J),J;D	G,G;C	J,(M)(G);a7:U	F,a8;I$4,H,J;D	J,J;C(M)(J),J;D	F,G;C	J,(M)(G);a8:N	K,a9;A	g,E;Q	a5;a9:I$8,H,H;D	H,H;C(M)(H),H;D	K,J;C	H,(M)(J);A	g,E;Q	a5;aa:V$1,J,J;ab:I$12,H,H;D	H,H;C(M)(H),H;U	H,ac;R$1,J;j	aa;Q	a6;ac:A$-6,E;Q	a5

TEXT ·Fn26818(SB),$16-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
V	F,G,G;C	G,f;V	K,F,T;C	T,X;V	M,P,c;C	c,k;V	P,W,W;C	W,n;V	P,F,F;C	F,P;V	M,K,K;C	K,M;AD	f->31,G,G;V	f->31,G,G;AD	X->31,T,f;V	X->31,f,f;AD	k->31,c,T;V	k->31,T,T;AD	n->31,W,W;V	n->31,W,W;AD	P->31,F,F;V	P->31,F,F;AF$1,F,$31,F;AD	M->31,K,K;V	M->31,K,K;I	K<<1,F,F;R	G,H;AG	HS,G;R	f,H;AG	HS,K;w	K,G,G;R	T,H;AG	HS,K;w	K,G,G;R	W,H;AG	HS,H;w	H,G,H;R	F,J;AG	HS,J;w	H,J,H;A	g,J;V	H,J,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn26834(SB),$192-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),P;A	g,W;Q	a1;a0:C	F,88a;C	124a,K;V	F,K,H;A	G,E
C	l5+28(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;C	E,K;A	168a,M;I	M,K,K;A	152a,M;AH	K,(F)(M);C	88a,F;C	128a,K;I	K,F,H;A	G,E
C	l5+28(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);C 24a,E
A	m+0(FP),G
A	32(G),P;C	E,F;A	168a,K;I	K,F,F;A	144a,K;AH	F,(P)(K);C	92a,F;I$2,F,W;A	G,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),K
C	l5+28(FP),M
a1:R$8,W;u	a3;C	W,92a;D	F,F;d(P)(F),F;D	G,G;d(P)(G),G;V	J<<2,H,f;I	f,W,f;V	J<<1,H,T;I	T,W,T;D	T,T;A	T,160a;AA(P)(T),T;I	H,W,X;I	J<<1,H,c;I	c,W,W;D	W,W;A	W,152a;AA(P)(W),W;C	W,80a;V$8,M,c;C	c,c;w$31,c,c;AW	c,F,F;D	K,K;d(P)(K),K;D	f,f;A	f,144a;AA(P)(f),f;C	f,84a;V	W,f,k;C	k,n;V	T,f,l;C	l,r;A$128,y;AW	c,y,y;C	y,96a;V	y,f,f;V	y,W,AC;AW	c,K,K;D	X,X;A	X,176a;AA(P)(X),P;V	P,T,T;C	T,X;V	P,W,P;C	P,W;AD	n->31,k,k;V	n->31,k,k;AF$1,k,$31,k;AD	X->31,T,T;V	X->31,T,T;I	T<<1,k,T;C	T,140a;AW	c,G,G;AD	r->31,l,T;V	r->31,T,T;C	T,136a;AD	W->31,P,P;V	W->31,P,P;C	P,132a;C	y,P;A	P,168a;AH	F,F;C	F,76a;AH	f,F;C	F,128a;AH	AC,P;C	P,124a;V	P,F,H;AH	K,F;C	F,120a;AH	G,G;C	G,72a;A	M,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	160a,K;AA(F)(K),K;C	84a,M;V	K,M,M;C	M,P;A	176a,W;AA(F)(W),F;C	80a,W;V	F,W,W;C	W,f;AD	P->31,M,M;V	P->31,M,M;AD	f->31,W,P;V	f->31,P,P;C	96a,W;V	W,F,F;V	W,K,K;AH	F,F;C	F,116a;AH	K,K;C	K,112a;V	K,F,F;I	F<<1,F,F;C	120a,K;R	M,K;AG	GE,M;t	M,71a;R	P,K;AG	GE,K;t	K,70a;w	M,K,K;R$0,K;z	EQ,E,g,K;I	F,K,H;A	G,E
C	l5+28(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);C 24a,E;C	72a,G;C	140a,F;R	F,G;AG	GE,G;C	76a,F;C	136a,K;R	K,F;AG	GE,K;C	132a,M;R	M,F;AG	GE,F;w	K,F,F;w	G,F,G;A	g,F;V	G,F,G;w	E,G,G;C	G,108a;I$4,G,H
A	m+0(FP),E
C	l5+28(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);C 24a,E;C	E,104a;C	108a,G;I$3,G,H
A	m+0(FP),E
C	l5+28(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);C 24a,E;C	E,100a;C	104a,G;C	116a,F;V	G->3,F,H
A	m+0(FP),E
C	l5+28(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;C	E,K;A	168a,M;I	K,M,K;A	176a,M;AH	K,(F)(M);C	100a,F;C	112a,K;I	F->3,K,H;A	G,E
C	l5+28(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn26837(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;C	E,K;A	168a,M;I	M,K,K;A	160a,P;AH	K,(F)(P);d	71a,F;d	70a,K;AY	K,F;u	a2;C	104a,F;SBFX$3,F,$29,F;I$1,F,F;SBFX$1,F,$31,F;Q	a0;a2:A	g,F;Q	a0;a3:
Y(Z)

TEXT ·Fn26890(SB),$16-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),E;R$0,K;z	GT,K,g,K;R$0,M;z	GT,M,g,M;A	g,P;Q	a1;a0:I	J<<1,W,H;I	F<<1,f,G;I$1,P,P;A	T,M;a1:R	K,P;u	a4;A	H,W;A	G,f;A	M,T;Q	a3;a2:D	G,X;AA(E)(X),X;D	H,c;AH	X,(E)(c);I$2,G,G;V$1,M,M;I$2,H,H;a3:N	M,a2;Q	a0;a4:
Y(Z)

TEXT ·Fn26891(SB),$176-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),c;I$480,J,k;D	k,k;A	·_consts+1480(SB),n;I	J,n,n;D	n,n;C(c)(n),n;I$28,n,l;D	l,l;d(c)(l),l;I$77,n,n;D	n,n;d(c)(n),n;C(c)(k),k;C	k,132a;C	l,128a;I$24,G,r;I$40,H,y;R$0,n;A$1,n;A$3,AC;z	NE,n,AC,n;R$3,n;z	GE,AC,n,n;C	n,144a;A	g,F;Q	a1;a0:D	y,k;C(c)(k),G;V$4,r,k;D	k,k;C(c)(k),T;D	r,k;C(c)(k),X;I$4,r,k;I$1336,r,n;C	n,156a;I$1,F,n;C	n,152a;I$4,y,n;C	n,140a;R$0,F;AG	GT,n;I	n<<2,H,n;I$16,n,r;D	r,r;C(c)(r),F;I$24,n,r;D	r,r;C(c)(r),K;I$32,n,n;D	n,n;C(c)(n),M;A	k,H;A	l,J;A	g,P;A	g,W;A	g,f;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;S(f,T),48a;C X,56a;O ·gcasmFwdFn26793(SB)
A	m+0(FP),E
A	32(E),c
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	132a,k;C	144a,n;C	128a,l;C	152a,F;C	156a,r;C	140a,y;a1:R	n,F;j	a0;A	c,160a;I$15,k,E;A$16,H;U H,gcasmdivs344;AE$1,H;u gcasmdivs344;SDIVW H,E,E;B gcasmdivd344;gcasmdivs344:S(E,H),8a;O Hp219(SB);C 16a,E;gcasmdivd344:R$0,E;z	GT,E,g,J;C	J,136a;A	g,E;A	160a,H;Q	a3;a2:A	32(E),H;C	148a,f;I$1,f,f;C	136a,J;A	f,E;a3:R	J,E;u	a4;C	E,148a;A	·_consts+1488(SB),f
C	l1+12(FP),T
I	T,f,f;D	f,f;C(H)(f),K;A$14156,f;I	T,f,G;A$14144,f;I	T,f,F;A	T,H
C	l2+16(FP),J
A	E,M;A$17315,P;A	g,W
A	m+0(FP),E
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·gcasmFwdFn26888(SB)
A	m+0(FP),E
C	40(E),f;U	f,a2
Y(Z)
a4:
Y(Z)

TEXT ·Fn27159(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),M;A	·_consts+1496(SB),P;I	H,P,P;D	P,P;d(M)(P),P;U	P,a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,l2+16(FP)
I$484,H,P;D	P,P;I$4,J,W;D	W,W;I$480,H,f;D	f,f;D	J,T;C(M)(P),P;C	P,100a;C(M)(W),P;C	P,84a;C(M)(f),P;C	P,72a;C(M)(T),M;C	M,80a;A	F,G;A	K,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn27179(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a0;C	E,76a;A	32(K),F
C	l0+8(FP),M
I$216,M,M;D	M,M;C(F)(M),M;I$80,M,M;D	M,M;C(F)(M),M;C	100a,P;C	84a,W;V	W,P,f;q	·_consts+1504(SB),(T,X)
C	l2+16(FP),c
I	c,T,T;D	T,T;d(F)(T),T;C	72a,k;C	80a,n;V	n,k,k;I	c,X,X;D	X,X;d(F)(X),F;AT	P,W,n,W;I	M,W,M;R	f,T;z	GT,f,T,G;C	G,96a;R	k,F;z	GT,k,F,F;R$0,F;z	GT,F,g,F;Q	a3;a0:A	g,E
C E,r0+32(FP)
Y(Z)
a1:A	g,E
C E,r0+32(FP)
Y(Z)
a2:I	M,P,M;V$1,F,F;a3:U	F,a4;U	G,a2;C	M,92a;C	F,88a;w$255,E,J;A	K,E;A	M,H;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);C	76a,E;C	96a,G;C	88a,F
A	m+0(FP),K
C	92a,M;C	100a,P;Q	a2;a4:
C E,r0+32(FP)
Y(Z)

TEXT ·Fn27181(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),P;A	·_consts+1480(SB),W;I	H,W,W;D	W,W;C(P)(W),W;I$32,W,f;D	f,f;C(P)(f),f;V$1,f,f;AO	M,K,K;D	F,M;d(P)(M),M;I$28,W,W;D	W,W;d(P)(W),W;w	K,f,K;R	M,W;j	a0;I$132,F,F;D	F,F;d(P)(F),F;N	F,a2;U	K,a1;Q	a2;a0:N	K,a2;a1:
A	E,m+0(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
I$8,J,H;C	H,100a;A	G,J;A$4,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn27039(SB);C 32a,E
A	m+0(FP),F
A	32(F),K
C	l1+12(FP),H
I$32,H,M;D	M,M;d(K)(M),M;U	M,a3
C	l2+16(FP),G
I$8,G,J;D	J,J;AA(K)(J),M;AF$4,M,$28,P;I$5,P,P;A	g,W;Q	aa;a2:A	g,E
C E,r0+32(FP)
Y(Z)
a3:R$3,E;Ah	a4;A$3,E;A	g,J;Q	a6;a4:U	E,a2;C	E,96a;A	F,E;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn27037(SB);C 24a,E;A	g,J;C	96a,G;V	G,J,J;R$0,E;z	NE,J,G,E
C E,r0+32(FP)
Y(Z)
a5:C	E,92a;C	J,88a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn27066(SB);C 24a,E;C	88a,J;C	92a,G;V$1,G,G;C	G,F;w$31,F,F;AW	F,E,F;C	F,F;AO	F,J,J
C	l1+12(FP),H
A	m+0(FP),F
A	G,E;a6:R$0,E;AQ	a5;I$1,J,J;C	J,76a;A	J,E;A	g,G;Q	a8;a7:C	J,84a;C	G,80a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn27066(SB);C 24a,E;C	80a,J;C	84a,G;V$1,G,G;C	G,F;w$31,F,F;AW	F,E,F;C	F,F;AO	F,J,J;C	76a,E
C	l1+12(FP),H
A	m+0(FP),F
A	J,K;A	G,J;A	K,G;a8:R$0,J;AQ	a7;C	G,J;C	E,G;w$31,G,G;A$1,K;AW	G,K,G;C	G,G;I	G,J,J;I$1,J,E;Q	a4;a9:I$1,W,W;I$2,G,G;aa:D	G,f;AA(K)(f),T;t	E,X;R	X,W;AN	ab;A$32768,X;V	T,X,c;C	c,c;C	P,k;w$31,k,k;ASR	k,c,c;I	T,c,T;Q	ac;ab:D	T,X;C	P,c;w$31,c,c;Ak	c,X,X;V	X,T,T;A$32768,X;ac:AH	T,(K)(f);R$2,W;j	a9;AA(K)(J),G;R$32,M;AG	LO,M;I	G,M,G;AH	G,(K)(J);Q	a3

TEXT ·Fn27375(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;D	J,J;C(G)(J),J;D	J,F;C(G)(F),F;AU$31,F,a0;A$8,E;Q	a6;a0:I$4,J,J;D	J,J;C(G)(J),J;AU$31,J,a1;A$8,E;Q	a6;a1:I$2824,H,H;D	H,H;C(G)(H),H;A	·_consts+1520(SB),K;I	H,K,K;D	K,K;C(G)(K),K;R	F,K;AQ	a2;A$8,E;Q	a6;a2:A	·_consts+1528(SB),K;I	H,K,K;D	K,K;C(G)(K),K;R	J,K;AQ	a3;A$8,E;Q	a6;a3:I$228,H,H;D	H,H;C(G)(H),H;A	·_consts+1536(SB),K;I	H,K,K;D	K,K;C(G)(K),K;R	F,K;AQ	a4;A$8,E;Q	a6;a4:A	·_consts+1544(SB),K;I	H,K,K;D	K,K;C(G)(K),K;R	J,K;AQ	a5;A$8,E;Q	a6;a5:A	·_consts+1552(SB),K;I	H,K,K;D	K,K;C	J,(G)(K);A	·_consts+1560(SB),K;I	H,K,K;D	K,K;C	F,(G)(K);A	·_consts+1568(SB),K;I	H,K,K;D	K,K;C	J,(G)(K);A	·_consts+1576(SB),J;I	H,J,H;D	H,H;C	F,(G)(H);A	g,E;a6:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn27393(SB),$160-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$2824,H,F;D	F,F;C(G)(F),F;I$228,F,K;D	K,K;C(G)(K),K;A	·_consts+1584(SB),M;I	K,M,M;D	M,M;C(G)(M),M;U	M,a0;A	g,M;Q	a4;a0:D	K,M;C(G)(M),M;A	·_consts+1592(SB),P;I	M,P,M;D	M,M;C(G)(M),M;U	M,a1;A	·_consts+1600(SB),M;I	M,K,M;D	M,M;d(G)(M),M;R$1,M;u	a1;A	g,M;Q	a4;a1:A	·_consts+1608(SB),M;I	K,M,M;D	M,M;C(G)(M),M;U	M,a2;A	g,M;Q	a4;a2:A	·_consts+1600(SB),M;I	M,K,M;D	M,M;d(G)(M),M;R$1,M;j	a3;A$1,M;Q	a4;a3:A	·_consts+1536(SB),M;I	K,M,M;D	M,M;C(G)(M),M;R$1,M;AG	GT,M;a4:N	M,a5;A$8,E;Q	av;a5:A	·_consts+1616(SB),M;I	K,M,M;D	M,M;C(G)(M),M;R$1,M;u	a6;A$8,E;Q	av;a6:D	K,M;C(G)(M),P;A	·_consts+1624(SB),W;I	P,W,P;D	P,P;C(G)(P),P;U	P,a7;A$8,E;Q	av;a7:I$208,F,P;D	P,P;C(G)(P),P;R$1,P;u	a8;A$8,E;Q	av;a8:I$232,F,P;D	P,P;C(G)(P),P;U	P,a9;A$8,E;Q	av;a9:
A	E,m+0(FP)
A	G,144a;C	F,80a;C	K,84a;A	M,136a;D	J,J;C(G)(J),J;I$308,H,F;D	F,F;C	J,(G)(F);A	·_consts+1632(SB),F;I	K,F,F;D	F,F;A$1000,M;AZ	J,M,J;C	J,J;A	J,(G)(F);q	·_consts+1632(SB),(J,F);I	K,J,J;D	J,J;A(G)(J),J;A	J,112a;I	K,F,F;D	F,F;A(G)(F),G;Ag	J,G,E;A$1000,H;Am H,gcasmdivs508;Al$1,H;u gcasmdivs508;An H,E,E;B gcasmdivd508;gcasmdivs508:STP(E,H),8a;O Hp236(SB);A 24a,E;gcasmdivd508:A	·_consts+1648(SB),J;C	80a,G;I	G,J,J;D	J,J;A	144a,F;A	E,(F)(J);q	·_consts+1656(SB),(J,K);C	84a,M;I	M,J,J;D	J,J;I	M,K,K;D	K,K;A(F)(J),J;A	J,128a;A(F)(K),K;As	K,aa;A	112a,E;A$8,H;Am H,gcasmdivs596;Al$1,H;u gcasmdivs596;An H,E,E;B gcasmdivd596;gcasmdivs596:STP(E,H),8a;O Hp236(SB);A 24a,E;gcasmdivd596:Q	ab;aa:A	112a,J;Ag	J,K,E;A$1000,H;Am H,gcasmdivs616;Al$1,H;u gcasmdivs616;An H,E,E;B gcasmdivd616;gcasmdivs616:STP(E,H),8a;O Hp236(SB);A 24a,E;gcasmdivd616:ab:A	·_consts+1672(SB),J;C	80a,G;I	G,J,J;D	J,J;A	144a,F;A	E,(F)(J);A	128a,E;As	E,ac;A	112a,E;A$8,H;Am H,gcasmdivs664;Al$1,H;u gcasmdivs664;An H,E,E;B gcasmdivd664;gcasmdivs664:STP(E,H),8a;O Hp236(SB);A 24a,E;gcasmdivd664:Q	ad;ac:A	112a,J;Ag	J,E,E;A$1000,H;Am H,gcasmdivs684;Al$1,H;u gcasmdivs684;An H,E,E;B gcasmdivd684;gcasmdivs684:STP(E,H),8a;O Hp236(SB);A 24a,E;gcasmdivd684:ad:A	·_consts+1680(SB),G;C	80a,F;I	F,G,G;D	G,G;A	144a,K;A	E,(K)(G);A	·_consts+1688(SB),G;I	F,G,G;D	G,G;A(K)(G),M;s	M,E;z	GT,M,E,M;A	M,(K)(G);A	·_consts+1696(SB),G;I	F,G,G;D	G,G;A(K)(G),F;s	F,E;z	GT,F,E,F;A	F,(K)(G);A	·_consts+1704(SB),G;C	84a,F;I	F,G,G;D	G,G;AI(K)(G),F0;AI	·gcf64_3fb999999999999a(SB),F1;Aa	F1,F0;BPL	ae;AI$(30.0),F0;ae:AI	F0,(K)(G);q	·_consts+1712(SB),(G,M);I	F,G,G;D	G,G;C(K)(G),H;I	F,M,G;D	G,G;C(K)(G),J
A	m+0(FP),E
A E,8a;S(H,J),16a;O ·gcasmFwdFn26207(SB);C 24a,E;C	E,88a
A	m+0(FP),E
A	32(E),G;q	·_consts+1728(SB),(F,K);C	84a,M;I	M,F,F;D	F,F;C(G)(F),F;C	F,72a;I	M,K,K;D	K,K;C	F,(G)(K);A	·_consts+1632(SB),F;I	M,F,F;D	F,F;A(G)(F),F;A	·_consts+1704(SB),K;I	M,K,K;D	K,K;AI(G)(K),F0;AI	F0,104a;SCVTFD	F,F1;FDIVD	F0,F1,F0;A E,8a;AI F0,16a;O ·gcasmFwdFn37889(SB);AI 24a,F0;AI	·gcf64_41dfffffffc00000(SB),F1;Aa	F0,F1;AV	af;AI	·gcf64_41dfffffffc00000(SB),F0;af:Aa	F0,F0;u	ag;A	g,J;Q	aj;ag:AI	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F0;AV	ah;A$-2147483648,J;Q	aj;ah:AI	·gcf64_41e0000000000000(SB),F1;Aa	F0,F1;AV	ai;A$2147483647,J;Q	aj;ai:Ar	F0,J;aj:
A	m+0(FP),G
A	32(G),G;A	G,144a;A	·_consts+1744(SB),F;C	84a,K;I	K,F,F;D	F,F;C	J,(G)(F);A	·_consts+1752(SB),F;I	K,F,F;D	F,F;C(G)(F),G;A$250,F;C	88a,K;AZ	K,F,F;C	F,100a;C	J,J;A	J,120a;Ag	J,G,E;A$100,H;Am H,gcasmdivs1168;Al$1,H;u gcasmdivs1168;An H,E,E;B gcasmdivd1168;gcasmdivs1168:STP(E,H),8a;O Hp236(SB);A 24a,E;gcasmdivd1168:A	·_consts+1760(SB),J;C	84a,G;I	G,J,J;D	J,J;A$2147483647,F;s	F,E;A$2147483647,F;z	GE,F,E,F;R$200,F;A$200,K;z	LE,K,F,F;A	144a,K;C	F,(K)(J);A	·_consts+1768(SB),J;I	G,J,J;D	J,J;C(K)(J),J;A	120a,G;Ag	G,J,E;A$100,H;Am H,gcasmdivs1260;Al$1,H;u gcasmdivs1260;An H,E,E;B gcasmdivd1260;gcasmdivs1260:STP(E,H),8a;O Hp236(SB);A 24a,E;gcasmdivd1260:A	·_consts+1776(SB),J;C	84a,H;I	H,J,J;D	J,J;A$2147483647,G;s	G,E;A$2147483647,G;z	GE,G,E,G;C	100a,F;R	F,G;z	LT,F,G,G;A$2025000,F;R	F,G;A$2025000,F;z	LE,F,G,G;A	144a,F;C	G,(F)(J);A	·_consts+1784(SB),J;I	H,J,J;D	J,J;C(F)(J),J;N	J,ak;q	·_consts+1832(SB),(G,K);I	H,G,G;D	G,G;C(F)(G),G;I	H,K,K;D	K,K;C(F)(K),J
A	m+0(FP),E
A	G,H;AI	104a,F0;A E,8a;S(H,J),16a;AI F0,24a;O ·gcasmFwdFn29488(SB);C 32a,E
A	m+0(FP),G
A	32(G),F;C	84a,H;A	E,J;ak:C	72a,E;N	E,ap;AI	104a,F0;AI$(0.75),F1;FMULD	F1,F0,F0;Aa	F0,F0;u	al;A	g,G;Q	ao;al:AI	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F0;AV	am;A$-2147483648,G;Q	ao;am:AI	·gcf64_41e0000000000000(SB),F1;Aa	F0,F1;AV	an;A$2147483647,G;Q	ao;an:Ar	F0,G;ao:A	·_consts+1736(SB),K;I	H,K,K;D	K,K;R$32,G;A$32,M;z	GE,M,G,G;w$1,G,P;I	P,G,G;R	G,J;z	LT,G,J,G;R$32,G;z	LE,M,G,G;C	G,(F)(K);Q	aq;ap:A	E,G;aq:A	136a,K;C(F)(K),M;A	·_consts+1592(SB),P;I	M,P,M;D	M,M;C(F)(M),M;A	·_consts+1792(SB),P;I	H,P,P;D	P,P;R$0,M;A$250,M;CSINC	EQ,M,G,M;C	M,(F)(P);R	M,G;AS	ar;A	·_consts+1736(SB),P;I	H,P,P;D	P,P;C	M,(F)(P);Q	as;ar:A	G,M;as:A	·_consts+1800(SB),G;I	H,G,G;D	G,G;R	J,M;z	GT,J,M,J;C	J,(F)(G);A	·_consts+1808(SB),J;I	H,J,J;D	J,J;C(F)(J),J;A	·_consts+1536(SB),G;I	H,G,G;D	G,G;C(F)(G),G;R	J,G;AB	au;C(F)(K),J;A	·_consts+1624(SB),G;I	J,G,G;D	G,G;C(F)(G),G;U	G,at
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn29684(SB);Q	au;at:C	J,76a;A	F,144a;A	·_consts+1816(SB),J;I	H,J,J;D	J,J;C(F)(J),J;SBFX$1,J,$31,J;C	J,96a;A	·_consts+1744(SB),J;I	H,J,J;D	J,J;C(F)(J),E;C	E,92a;A$3,H;U H,gcasmdivs1864;AE$1,H;u gcasmdivs1864;SDIVW H,E,E;B gcasmdivd1864;gcasmdivs1864:S(E,H),8a;O Hp219(SB);C 16a,E;gcasmdivd1864:C	96a,J;R	J,E;AG	LE,G;C	92a,F;R	J,F;AG	GE,J;AY	J,G;j	au;A	·_consts+1824(SB),H;C	84a,J;I	J,H,H;D	H,H;A	144a,J;A	g,(J)(H);A	·_consts+1672(SB),H;C	76a,G;I	G,H,H;D	H,H;A(J)(H),H;A	·_consts+1688(SB),F;I	G,F,F;D	F,F;A	H,(J)(F);A	·_consts+1696(SB),F;I	G,F,G;D	G,G;A	H,(J)(G);au:A	g,E;av:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn274(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),F;N	F,a3;I$16,H,F;D	F,F;C(G)(F),F;V$20,F,K;D	K,K;C(G)(K),M;U	M,a2
C	J,l1+12(FP)
A	K,88a;V$28,F,F;D	F,F;C(G)(F),G;A	J,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11547(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a4;A	32(E),H
C	l1+12(FP),J
D	J,J;C(H)(J),H;C	H,76a;A E,8a;O ·gcasmFwdFn368(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a4;C	76a,F;V$8,F,F;A	32(H),K;A	K,96a;D	F,F;A	F,80a;C	E,(K)(F);A	88a,F;C(K)(F),J;A$224,G;A	E,F;A	H,E;A	F,H;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);A	88a,F;A	96a,K;C(K)(F),M;I$60,M,P;D	P,P;C(K)(P),H;N	H,a0;A	80a,H;Q	a1;a0:
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11471(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a4;A	32(J),K;A	80a,H;C(K)(H),J;I$60,J,J;D	J,J;C	E,(K)(J);A	88a,E;C(K)(E),M;a1:I$64,M,E;D	E,E;C(K)(E),E;U	E,a2;C(K)(H),H;I$64,H,H;D	H,H;C	E,(K)(H);a2:
Y(Z)
a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,a5;a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn27433(SB),$16-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),E;R$0,F;z	GT,F,g,F;R$0,K;z	GT,K,g,K;A	g,P;Q	a1;a0:C	M,c;w$31,c,c;AH	X,X;ASR	c,X,X;AH	X,(E)(W);I$1,f,J;I$1,P,P;A	T,K;a1:R	F,P;u	a4;I	P<<1,H,W;D	W,W;AH	g,(E)(W);A	J,f;A	K,T;A	g,X;Q	a3;a2:D	J,c;d(E)(c),c;I	X,c,X;AH	X,(E)(W);I	J,G,J;V$1,K,K;a3:N	K,a2;Q	a0;a4:
Y(Z)

TEXT ·Fn27596(SB),$16-40
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
A	32(E),E;R$0,H;z	GT,H,g,H;R$0,J;z	GT,J,g,J;A	g,f;Q	a1;a0:I	F<<1,T,G;I	K,M,K;I	P,W,P;I$1,f,f;a1:R	H,f;u	a4;A	G,T;A	g,X;Q	a3;a2:I	K,X,c;D	c,c;d(E)(c),c;I	P,X,k;D	k,k;d(E)(k),k;V	k,c,c;D	G,k;AH	c,(E)(k);I$1,X,X;I$2,G,G;a3:R	J,X;j	a2;Q	a0;a4:
Y(Z)

TEXT ·Fn27599(SB),$176-40
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
A	32(E),r;q	·_consts+1848(SB),(y,AC);I	M<<2,y,y;D	y,y;C(r)(y),y;I	M<<2,AC,AC;D	AC,AC;C(r)(AC),AC;AW$3,J,AJ;I	AJ<<3,AJ,AJ;I	H,AJ,AJ;D	AJ,Ac;C(r)(Ac),Ac;A	·_consts+1864(SB),R22;I	R22,G,R22;D	R22,R22;d(r)(R22),R22;I$24,AJ,R23;D	R23,R23;C(r)(R23),R23;I$40,AJ,AJ;D	AJ,AJ;C(r)(AJ),AJ;A$1336,R24;AT	R24,H,J,R24;I$252,R24,R25;D	R25,R25;C(r)(R25),R25;I$268,R24,R24;D	R24,R24;C(r)(R24),f;AT	R22,F,K,r;I	r<<3,Ac,r;AT	AJ,F,K,Ac;I	Ac<<2,R23,M;AT	f,F,K,Ac;I	Ac<<2,R25,Ac;A	J,T;A	G,X;A	F,c;A	K,k;A	P,n;A	W,l;A	y,J;A	AC,G;A	r,F;A	R22,K;A	AJ,P;A	Ac,W;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;S(f,T),48a;S(X,c),56a;S(k,n),64a;C l,72a;O ·gcasmFwdFn27598(SB)
Y(Z)

TEXT ·Fn27634(SB),$16-40
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
A	32(E),E;R$0,M;z	GT,M,g,M;R$0,K;z	GT,K,g,K;A	g,f;A	g,T;A	g,X;Q	a1;a0:I	H,J,H;I	G,F,G;I$1,f,f;a1:R	M,f;u	a4;A	g,c;Q	a3;a2:I	H,c,k;D	k,k;d(E)(k),k;I	G,c,n;D	n,n;d(E)(n),n;V	n,k,k;I	X,k,X;AT	k,T,k,T;I$1,c,c;a3:R	K,c;j	a2;Q	a0;a4:D	W,H;C	X,(E)(H);D	P,H;C	T,(E)(H)
Y(Z)

TEXT ·Fn27639(SB),$112-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
C	80(E),f;A$65792,T;V	T,f,T;A	32(E),X;C	T,80(E);A$33024,c;V	c,f,c;A	c,k;A	g,n;Q	a1;a0:I	H,J,l;V$128,l,H;I$256,c,c;I$1,n,n;a1:R$129,n;u	a4;A	g,l;Q	a3;a2:q	·_consts+1872(SB),(r,y);I	G<<1,r,r;D	r,r;d(X)(r),r;D	H,AC;d(X)(AC),AC;I	G<<1,y,y;D	y,y;d(X)(y),y;AZ	r,AC,r;I	l,c,AC;D	AC,AC;I$1,H,H;D	H,AJ;d(X)(AJ),AJ;AT	AJ,r,y,r;I$64,r,r;AF$7,r,$25,r;AH	r,(X)(AC);I$2,l,l;a3:R$256,l;j	a2;Q	a0;a4:A$49408,n;V	n,f,n;A	n,H;A	g,J;Q	a6;a5:I$128,n,n;I$1,J,J;a6:R$128,J;u	a9;A	g,G;Q	a8;a7:D	k,c;AA(X)(c),c;q	·_consts+1872(SB),(l,r);I	F<<1,l,l;D	l,l;d(X)(l),l;I$256,k,y;D	y,y;AA(X)(y),y;I	F<<1,r,r;D	r,r;d(X)(r),r;AZ	l,c,c;AT	y,c,r,c;I$64,c,c;AF$7,c,$25,c;I	G,n,l;D	l,l;t	c,(X)(l);I$2,k,k;I$1,G,G;a8:R$128,G;j	a7;Q	a5;a9:A	T,J;A	g,G;Q	ab;aa:I$128,T,T;I$128,W,W;I$128,H,H;I$1,G,G;ab:R$128,G;u	ae;A	g,F;Q	ad;ac:I	W,F,c;D	c,c;d(X)(c),c;I	H,F,k;D	k,k;d(X)(k),k;I	k,c,c;I$1,c,c;AF$1,c,$31,c;I	T,F,k;D	k,k;t	c,(X)(k);I$1,F,F;ad:R$128,F;j	ac;Q	aa;ae:
A	E,m+0(FP)
C	P,l6+32(FP)
C	f,100a;C	80(E),f;C	f,96a;V$16,f,T;C	T,80(E);V$4,f,W;A	J,H;A$128,J;A	K,G;A	M,F;A	J,K;A	J,M;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·Fn27634(SB)
A	m+0(FP),f
A	32(f),T;C	96a,X;V$4,X,X;D	X,X;C(T)(X),X
C	l6+32(FP),c
D	c,c;C(T)(c),T;C	100a,c;C	c,80(f);Ag	X,X,f;V	f>>14,T,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn27643(SB),$112-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
C	80(E),f;A$33024,T;V	T,f,T;A	32(E),X;C	T,80(E);A$16640,c;V	c,f,c;A	c,k;A	g,n;Q	a1;a0:I	H,J,l;V$128,l,H;I$256,c,c;I$1,n,n;a1:R$65,n;u	a4;A	g,l;Q	a3;a2:q	·_consts+1872(SB),(r,y);I	G<<1,r,r;D	r,r;d(X)(r),r;D	H,AC;d(X)(AC),AC;I	G<<1,y,y;D	y,y;d(X)(y),y;AZ	r,AC,r;I	l,c,AC;D	AC,AC;I$1,H,H;D	H,AJ;d(X)(AJ),AJ;AT	AJ,r,y,r;I$64,r,r;AF$7,r,$25,r;AH	r,(X)(AC);I$2,l,l;a3:R$256,l;j	a2;Q	a0;a4:A$24832,n;V	n,f,n;A	n,H;A	g,J;Q	a6;a5:I$128,n,n;I$1,J,J;a6:R$64,J;u	a9;A	g,G;Q	a8;a7:D	k,c;AA(X)(c),c;q	·_consts+1872(SB),(l,r);I	F<<1,l,l;D	l,l;d(X)(l),l;I$256,k,y;D	y,y;AA(X)(y),y;I	F<<1,r,r;D	r,r;d(X)(r),r;AZ	l,c,c;AT	y,c,r,c;I$64,c,c;AF$7,c,$25,c;I	G,n,l;D	l,l;t	c,(X)(l);I$2,k,k;I$1,G,G;a8:R$128,G;j	a7;Q	a5;a9:A	T,J;A	g,G;Q	ab;aa:I$128,T,T;I$128,W,W;I$128,H,H;I$1,G,G;ab:R$64,G;u	ae;A	g,F;Q	ad;ac:I	W,F,c;D	c,c;d(X)(c),c;I	H,F,k;D	k,k;d(X)(k),k;I	k,c,c;I$1,c,c;AF$1,c,$31,c;I	T,F,k;D	k,k;t	c,(X)(k);I$1,F,F;ad:R$128,F;j	ac;Q	aa;ae:
A	E,m+0(FP)
C	P,l6+32(FP)
C	f,100a;C	80(E),f;C	f,96a;V$16,f,T;C	T,80(E);V$4,f,W;A	J,H;A$128,J;A	K,G;A	M,F;A	J,K;A$64,M;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·Fn27634(SB)
A	m+0(FP),f
A	32(f),T;C	96a,X;V$4,X,X;D	X,X;C(T)(X),X
C	l6+32(FP),c
D	c,c;C(T)(c),T;C	100a,c;C	c,80(f);Ag	X,X,f;V	f>>13,T,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn27646(SB),$112-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
C	80(E),f;A$32896,T;V	T,f,T;A	32(E),X;C	T,80(E);A$16512,c;V	c,f,c;A	c,k;A	g,n;Q	a1;a0:I	H,J,l;V$64,l,H;I$128,c,c;I$1,n,n;a1:R$129,n;u	a4;A	g,l;Q	a3;a2:q	·_consts+1872(SB),(r,y);I	G<<1,r,r;D	r,r;d(X)(r),r;D	H,AC;d(X)(AC),AC;I	G<<1,y,y;D	y,y;d(X)(y),y;AZ	r,AC,r;I	l,c,AC;D	AC,AC;I$1,H,H;D	H,AJ;d(X)(AJ),AJ;AT	AJ,r,y,r;I$64,r,r;AF$7,r,$25,r;AH	r,(X)(AC);I$2,l,l;a3:R$128,l;j	a2;Q	a0;a4:A$24704,n;V	n,f,n;A	n,H;A	g,J;Q	a6;a5:I$64,n,n;I$1,J,J;a6:R$128,J;u	a9;A	g,G;Q	a8;a7:D	k,c;AA(X)(c),c;q	·_consts+1872(SB),(l,r);I	F<<1,l,l;D	l,l;d(X)(l),l;I$128,k,y;D	y,y;AA(X)(y),y;I	F<<1,r,r;D	r,r;d(X)(r),r;AZ	c,l,c;AT	y,c,r,c;I$64,c,c;AF$7,c,$25,c;I	G,n,l;D	l,l;t	c,(X)(l);I$2,k,k;I$1,G,G;a8:R$64,G;j	a7;Q	a5;a9:A	T,J;A	g,G;Q	ab;aa:I$64,T,T;I$64,W,W;I$64,H,H;I$1,G,G;ab:R$128,G;u	ae;A	g,F;Q	ad;ac:I	W,F,c;D	c,c;d(X)(c),c;I	H,F,k;D	k,k;d(X)(k),k;I	k,c,c;I$1,c,c;AF$1,c,$31,c;I	T,F,k;D	k,k;t	c,(X)(k);I$1,F,F;ad:R$64,F;j	ac;Q	aa;ae:
A	E,m+0(FP)
C	P,l6+32(FP)
C	f,100a;C	80(E),f;C	f,96a;V$16,f,T;C	T,80(E);V$4,f,W;A	J,H;A$64,J;A	K,G;A	M,F;A	J,K;A$128,M;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·Fn27634(SB)
A	m+0(FP),f
A	32(f),T;C	96a,X;V$4,X,X;D	X,X;C(T)(X),X
C	l6+32(FP),c
D	c,c;C(T)(c),T;C	100a,c;C	c,80(f);Ag	X,X,f;V	f>>13,T,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn27758(SB),$112-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
C	80(E),f;A$12416,T;V	T,f,T;A	32(E),X;C	T,80(E);I	H,H,c;A$4224,k;V	k,f,k;A	k,H;A	g,n;Q	a1;a0:I	J<<1,c,r;I	l,r,l;V$128,l,c;I$128,k,k;I$1,n,n;a1:R$33,n;u	a4;A	g,l;A$64,r;Q	a3;a2:q	·_consts+1872(SB),(y,AC);I	G<<1,y,y;D	y,y;d(X)(y),y;I	l,c,AJ;D	AJ,Ac;AA(X)(Ac),Ac;I	G<<1,AC,AC;D	AC,AC;d(X)(AC),AC;I$2,AJ,AJ;D	AJ,AJ;AA(X)(AJ),AJ;AZ	y,Ac,y;AT	AJ,y,AC,y;I$64,y,y;AF$7,y,$25,y;I	k,l,AC;D	AC,AC;AH	y,(X)(AC);I$2,l,l;V$1,r,r;a3:N	r,a2;Q	a0;a4:A$8320,c;V	c,f,c;A	c,J;A	g,G;Q	a6;a5:I	k,H,H;I$128,c,c;I$1,G,G;a6:R$32,G;u	a9;A	g,k;A$64,n;Q	a8;a7:q	·_consts+1872(SB),(l,r);I	F<<1,l,l;D	l,l;d(X)(l),l;I	k,H,y;D	y,AC;AA(X)(AC),AC;I	F<<1,r,r;D	r,r;d(X)(r),r;I$128,y,y;D	y,y;AA(X)(y),y;AZ	l,AC,l;AT	y,l,r,l;I$64,l,l;AF$7,l,$25,l;I	c,k,r;D	r,r;AH	l,(X)(r);I$2,k,k;V$1,n,n;a8:N	n,a7;Q	a5;a9:AF$1,T,$31,H;w$-2,J,T;I	W,W,c;I	H,H,k;A	g,J;Q	ab;aa:I$128,T,T;I$128,c,c;I$128,k,k;I$1,J,J;ab:R$32,J;u	ae;A	g,G;A$64,F;Q	ad;ac:I	c,G,n;D	n,n;AA(X)(n),n;I	T,G,l;D	l,l;AA(X)(l),l;I	l,n,n;I$1,n,n;AF$1,n,$31,n;I	k,G,l;D	l,l;AH	n,(X)(l);I$2,G,G;V$1,F,F;ad:N	F,ac;Q	aa;ae:
A	E,m+0(FP)
C	P,l6+32(FP)
C	f,100a;C	80(E),f;C	f,96a;V$16,f,T;C	T,80(E);V$4,f,W;A$64,J;A	K,G;A	M,F;A	J,K;A$32,M;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·gcasmFwdFn27713(SB)
A	m+0(FP),f
A	32(f),T;C	96a,X;V$4,X,X;D	X,X;C(T)(X),X
C	l6+32(FP),c
D	c,c;C(T)(c),T;C	100a,c;C	c,80(f);Ag	X,X,f;V	f>>11,T,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn27759(SB),$112-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
C	80(E),f;A$12416,T;V	T,f,T;A	32(E),X;C	T,80(E);I	H,H,c;A$4224,k;V	k,f,k;A	k,H;A	g,n;Q	a1;a0:I	J<<1,c,r;I	l,r,l;V$128,l,c;I$128,k,k;I$1,n,n;a1:R$33,n;u	a4;A	g,l;A$64,r;Q	a3;a2:q	·_consts+1872(SB),(y,AC);I	G<<1,y,y;D	y,y;d(X)(y),y;I	l,c,AJ;D	AJ,Ac;AA(X)(Ac),Ac;I	G<<1,AC,AC;D	AC,AC;d(X)(AC),AC;I$2,AJ,AJ;D	AJ,AJ;AA(X)(AJ),AJ;AZ	y,Ac,y;AT	AJ,y,AC,y;I$64,y,y;AF$7,y,$25,y;I	k,l,AC;D	AC,AC;AH	y,(X)(AC);I$2,l,l;V$1,r,r;a3:N	r,a2;Q	a0;a4:A$8320,c;V	c,f,c;A	c,J;A	g,G;Q	a6;a5:I	k,H,H;I$128,c,c;I$1,G,G;a6:R$32,G;u	a9;A	g,k;A$64,n;Q	a8;a7:q	·_consts+1872(SB),(l,r);I	F<<1,l,l;D	l,l;d(X)(l),l;I	k,H,y;D	y,AC;AA(X)(AC),AC;I	F<<1,r,r;D	r,r;d(X)(r),r;I$128,y,y;D	y,y;AA(X)(y),y;AZ	l,AC,l;AT	y,l,r,l;I$64,l,l;AF$7,l,$25,l;I	c,k,r;D	r,r;AH	l,(X)(r);I$2,k,k;V$1,n,n;a8:N	n,a7;Q	a5;a9:AF$1,T,$31,H;w$-2,J,T;I	W,W,c;I	H,H,k;A	g,J;Q	ab;aa:I$128,T,T;I$128,c,c;I$128,k,k;I$1,J,J;ab:R$32,J;u	ae;A	g,G;A$64,F;Q	ad;ac:I	c,G,n;D	n,n;AA(X)(n),n;I	T,G,l;D	l,l;AA(X)(l),l;I	l,n,n;I$1,n,n;AF$1,n,$31,n;I	k,G,l;D	l,l;AH	n,(X)(l);I$2,G,G;V$1,F,F;ad:N	F,ac;Q	aa;ae:
A	E,m+0(FP)
C	P,l6+32(FP)
C	f,100a;C	80(E),f;C	f,96a;V$16,f,T;C	T,80(E);V$4,f,W;A$64,J;A	K,G;A	M,F;A	J,K;A$32,M;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·gcasmFwdFn27715(SB)
A	m+0(FP),f
A	32(f),T;C	96a,X;V$4,X,c;D	c,c;C(T)(c),c
C	l6+32(FP),k
D	k,k;D(T)(k),T;C	X,80(f);Ag	c,c,X;V	X>>11,T,T;AU$63,T,af;A	g,T;af:C	100a,H;C	H,80(f);A	T,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn27760(SB),$112-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
C	80(E),f;A$12416,T;V	T,f,T;A	32(E),X;C	T,80(E);I	H,H,c;A$4224,k;V	k,f,k;A	k,H;A	g,n;Q	a1;a0:I	J<<1,c,r;I	l,r,l;V$128,l,c;I$128,k,k;I$1,n,n;a1:R$33,n;u	a4;A	g,l;A$64,r;Q	a3;a2:q	·_consts+1872(SB),(y,AC);I	G<<1,y,y;D	y,y;d(X)(y),y;I	l,c,AJ;D	AJ,Ac;AA(X)(Ac),Ac;I	G<<1,AC,AC;D	AC,AC;d(X)(AC),AC;I$2,AJ,AJ;D	AJ,AJ;AA(X)(AJ),AJ;AZ	y,Ac,y;AT	AJ,y,AC,y;I$64,y,y;AF$7,y,$25,y;I	k,l,AC;D	AC,AC;AH	y,(X)(AC);I$2,l,l;V$1,r,r;a3:N	r,a2;Q	a0;a4:A$8320,c;V	c,f,c;A	c,J;A	g,G;Q	a6;a5:I	k,H,H;I$128,c,c;I$1,G,G;a6:R$32,G;u	a9;A	g,k;A$64,n;Q	a8;a7:q	·_consts+1872(SB),(l,r);I	F<<1,l,l;D	l,l;d(X)(l),l;I	k,H,y;D	y,AC;AA(X)(AC),AC;I	F<<1,r,r;D	r,r;d(X)(r),r;I$128,y,y;D	y,y;AA(X)(y),y;AZ	l,AC,l;AT	y,l,r,l;I$64,l,l;AF$7,l,$25,l;I	c,k,r;D	r,r;AH	l,(X)(r);I$2,k,k;V$1,n,n;a8:N	n,a7;Q	a5;a9:AF$1,T,$31,H;w$-2,J,T;I	W,W,c;I	H,H,k;A	g,J;Q	ab;aa:I$128,T,T;I$128,c,c;I$128,k,k;I$1,J,J;ab:R$32,J;u	ae;A	g,G;A$64,F;Q	ad;ac:I	c,G,n;D	n,n;AA(X)(n),n;I	T,G,l;D	l,l;AA(X)(l),l;I	l,n,n;I$1,n,n;AF$1,n,$31,n;I	k,G,l;D	l,l;AH	n,(X)(l);I$2,G,G;V$1,F,F;ad:N	F,ac;Q	aa;ae:
A	E,m+0(FP)
C	P,l6+32(FP)
C	f,100a;C	80(E),f;C	f,96a;V$16,f,T;C	T,80(E);V$4,f,W;A$64,J;A	K,G;A	M,F;A	J,K;A$32,M;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·gcasmFwdFn27717(SB)
A	m+0(FP),f
A	32(f),T;C	96a,X;V$4,X,c;D	c,c;C(T)(c),c
C	l6+32(FP),k
D	k,k;D(T)(k),T;C	X,80(f);Ag	c,c,X;V	X>>11,T,T;AU$63,T,af;A	g,T;af:C	100a,H;C	H,80(f);A	T,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn27911(SB),$112-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
C	80(E),f;A$6272,T;V	T,f,T;A	32(E),X;C	T,80(E);I	H,H,c;V$2176,f,k;A	k,H;A	g,n;Q	a1;a0:I	J<<1,c,r;I	l,r,l;V$128,l,c;I$128,k,k;I$1,n,n;a1:R$17,n;u	a4;A	g,l;A$64,r;Q	a3;a2:q	·_consts+1872(SB),(y,AC);I	G<<1,y,y;D	y,y;d(X)(y),y;I	l,c,AJ;D	AJ,Ac;AA(X)(Ac),Ac;I	G<<1,AC,AC;D	AC,AC;d(X)(AC),AC;I$2,AJ,AJ;D	AJ,AJ;AA(X)(AJ),AJ;AZ	y,Ac,y;AT	AJ,y,AC,y;I$64,y,y;AF$7,y,$25,y;I	k,l,AC;D	AC,AC;AH	y,(X)(AC);I$2,l,l;V$1,r,r;a3:N	r,a2;Q	a0;a4:A$4224,c;V	c,f,c;A	c,J;A	g,G;Q	a6;a5:I	k,H,H;I$128,c,c;I$1,G,G;a6:R$16,G;u	a9;A	g,k;A$64,n;Q	a8;a7:q	·_consts+1872(SB),(l,r);I	F<<1,l,l;D	l,l;d(X)(l),l;I	k,H,y;D	y,AC;AA(X)(AC),AC;I	F<<1,r,r;D	r,r;d(X)(r),r;I$128,y,y;D	y,y;AA(X)(y),y;AZ	l,AC,l;AT	y,l,r,l;I$64,l,l;AF$7,l,$25,l;I	c,k,r;D	r,r;AH	l,(X)(r);I$2,k,k;V$1,n,n;a8:N	n,a7;Q	a5;a9:AF$1,T,$31,H;w$-2,J,T;I	W,W,c;I	H,H,k;A	g,J;Q	ab;aa:I$128,T,T;I$128,c,c;I$128,k,k;I$1,J,J;ab:R$16,J;u	ae;A	g,G;A$64,F;Q	ad;ac:I	c,G,n;D	n,n;AA(X)(n),n;I	T,G,l;D	l,l;AA(X)(l),l;I	l,n,n;I$1,n,n;AF$1,n,$31,n;I	k,G,l;D	l,l;AH	n,(X)(l);I$2,G,G;V$1,F,F;ad:N	F,ac;Q	aa;ae:
A	E,m+0(FP)
C	P,l6+32(FP)
C	f,100a;C	80(E),f;C	f,96a;V$16,f,T;C	T,80(E);V$4,f,W;A$64,J;A	K,G;A	M,F;A	J,K;A$16,M;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·gcasmFwdFn27713(SB)
A	m+0(FP),f
A	32(f),T;C	96a,X;V$4,X,X;D	X,X;C(T)(X),X
C	l6+32(FP),c
D	c,c;C(T)(c),T;C	100a,c;C	c,80(f);Ag	X,X,f;V	f>>10,T,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn27912(SB),$112-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
C	80(E),f;A$6272,T;V	T,f,T;A	32(E),X;C	T,80(E);I	H,H,c;V$2176,f,k;A	k,H;A	g,n;Q	a1;a0:I	J<<1,c,r;I	l,r,l;V$128,l,c;I$128,k,k;I$1,n,n;a1:R$17,n;u	a4;A	g,l;A$64,r;Q	a3;a2:q	·_consts+1872(SB),(y,AC);I	G<<1,y,y;D	y,y;d(X)(y),y;I	l,c,AJ;D	AJ,Ac;AA(X)(Ac),Ac;I	G<<1,AC,AC;D	AC,AC;d(X)(AC),AC;I$2,AJ,AJ;D	AJ,AJ;AA(X)(AJ),AJ;AZ	y,Ac,y;AT	AJ,y,AC,y;I$64,y,y;AF$7,y,$25,y;I	k,l,AC;D	AC,AC;AH	y,(X)(AC);I$2,l,l;V$1,r,r;a3:N	r,a2;Q	a0;a4:A$4224,c;V	c,f,c;A	c,J;A	g,G;Q	a6;a5:I	k,H,H;I$128,c,c;I$1,G,G;a6:R$16,G;u	a9;A	g,k;A$64,n;Q	a8;a7:q	·_consts+1872(SB),(l,r);I	F<<1,l,l;D	l,l;d(X)(l),l;I	k,H,y;D	y,AC;AA(X)(AC),AC;I	F<<1,r,r;D	r,r;d(X)(r),r;I$128,y,y;D	y,y;AA(X)(y),y;AZ	l,AC,l;AT	y,l,r,l;I$64,l,l;AF$7,l,$25,l;I	c,k,r;D	r,r;AH	l,(X)(r);I$2,k,k;V$1,n,n;a8:N	n,a7;Q	a5;a9:AF$1,T,$31,H;w$-2,J,T;I	W,W,c;I	H,H,k;A	g,J;Q	ab;aa:I$128,T,T;I$128,c,c;I$128,k,k;I$1,J,J;ab:R$16,J;u	ae;A	g,G;A$64,F;Q	ad;ac:I	c,G,n;D	n,n;AA(X)(n),n;I	T,G,l;D	l,l;AA(X)(l),l;I	l,n,n;I$1,n,n;AF$1,n,$31,n;I	k,G,l;D	l,l;AH	n,(X)(l);I$2,G,G;V$1,F,F;ad:N	F,ac;Q	aa;ae:
A	E,m+0(FP)
C	P,l6+32(FP)
C	f,100a;C	80(E),f;C	f,96a;V$16,f,T;C	T,80(E);V$4,f,W;A$64,J;A	K,G;A	M,F;A	J,K;A$16,M;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·gcasmFwdFn27715(SB)
A	m+0(FP),f
A	32(f),T;C	96a,X;V$4,X,c;D	c,c;C(T)(c),c
C	l6+32(FP),k
D	k,k;D(T)(k),T;C	X,80(f);Ag	c,c,X;V	X>>10,T,T;AU$63,T,af;A	g,T;af:C	100a,H;C	H,80(f);A	T,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn27913(SB),$112-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
C l7+36(FP),W
C	80(E),f;A$6272,T;V	T,f,T;A	32(E),X;C	T,80(E);I	H,H,c;V$2176,f,k;A	k,H;A	g,n;Q	a1;a0:I	J<<1,c,r;I	l,r,l;V$128,l,c;I$128,k,k;I$1,n,n;a1:R$17,n;u	a4;A	g,l;A$64,r;Q	a3;a2:q	·_consts+1872(SB),(y,AC);I	G<<1,y,y;D	y,y;d(X)(y),y;I	l,c,AJ;D	AJ,Ac;AA(X)(Ac),Ac;I	G<<1,AC,AC;D	AC,AC;d(X)(AC),AC;I$2,AJ,AJ;D	AJ,AJ;AA(X)(AJ),AJ;AZ	y,Ac,y;AT	AJ,y,AC,y;I$64,y,y;AF$7,y,$25,y;I	k,l,AC;D	AC,AC;AH	y,(X)(AC);I$2,l,l;V$1,r,r;a3:N	r,a2;Q	a0;a4:A$4224,c;V	c,f,c;A	c,J;A	g,G;Q	a6;a5:I	k,H,H;I$128,c,c;I$1,G,G;a6:R$16,G;u	a9;A	g,k;A$64,n;Q	a8;a7:q	·_consts+1872(SB),(l,r);I	F<<1,l,l;D	l,l;d(X)(l),l;I	k,H,y;D	y,AC;AA(X)(AC),AC;I	F<<1,r,r;D	r,r;d(X)(r),r;I$128,y,y;D	y,y;AA(X)(y),y;AZ	l,AC,l;AT	y,l,r,l;I$64,l,l;AF$7,l,$25,l;I	c,k,r;D	r,r;AH	l,(X)(r);I$2,k,k;V$1,n,n;a8:N	n,a7;Q	a5;a9:AF$1,T,$31,H;w$-2,J,T;I	W,W,c;I	H,H,k;A	g,J;Q	ab;aa:I$128,T,T;I$128,c,c;I$128,k,k;I$1,J,J;ab:R$16,J;u	ae;A	g,G;A$64,F;Q	ad;ac:I	c,G,n;D	n,n;AA(X)(n),n;I	T,G,l;D	l,l;AA(X)(l),l;I	l,n,n;I$1,n,n;AF$1,n,$31,n;I	k,G,l;D	l,l;AH	n,(X)(l);I$2,G,G;V$1,F,F;ad:N	F,ac;Q	aa;ae:
A	E,m+0(FP)
C	P,l6+32(FP)
C	f,100a;C	80(E),f;C	f,96a;V$16,f,T;C	T,80(E);V$4,f,W;A$64,J;A	K,G;A	M,F;A	J,K;A$16,M;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·gcasmFwdFn27717(SB)
A	m+0(FP),f
A	32(f),T;C	96a,X;V$4,X,c;D	c,c;C(T)(c),c
C	l6+32(FP),k
D	k,k;D(T)(k),T;C	X,80(f);Ag	c,c,X;V	X>>10,T,T;AU$63,T,af;A	g,T;af:C	100a,H;C	H,80(f);A	T,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn2834(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,64a;V$48,K,M;C	M,68a;C	M,80(E);I$28,H,M;D	M,M;C(F)(M),H;A	·_consts+152(SB),M;C(F)(M),M;V$28,K,P;D	P,P;C	M,(F)(P);V$32,K,M;D	M,M;V$4,K,P;C	P,(F)(M);V$24,K,M;D	M,M;V$16,K,P;C	P,(F)(M);V$32,K,G;A$8805101,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AE$1,E;u	a3;A	32(F),K;C	64a,M;V$16,M,P;D	P,P;A(K)(P),J;A$137438953408,P;s	P,J;Af	a0;C	68a,G;D	G,M;A$277025390591,P;A	P,(K)(M);A	F,E;A$2,H;A$9106312,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),F
C	40(F),K;N	K,a1;Q	a3;a0:V$4,M,G;D	G,G;C(K)(G),G;D	G,G;C(K)(G),G;V$16,G,H;A	F,E;A E,8a;C H,16a;A J,24a;O ·gcasmFwdFn14184(SB)
A	m+0(FP),G
C	40(G),F;U	F,a2;a1:
Y(Z)
a2:A	G,F;a3:C	64a,E;C	E,80(F)
Y(Z)

TEXT ·Fn29114(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),E;V$1,G,F;I	G<<1,H,K;D	K,K;AA(E)(K),M;D	M,P;R$1,F;A$1,W;z	LE,W,F,F;R$3,G;AG	GT,G;I	P>>4,G,G;I$4,G,G;A	g,P;Q	a1;a0:I$2,H,H;a1:D	H,W;AA(E)(W),f;R	P,J;AS	a2;A$32768,T;V	f,T,X;C	X,X;C	G,c;w$31,c,c;ASR	c,X,X;I	f,X,f;Q	a3;a2:D	f,T;C	G,X;w$31,X,X;Ak	X,T,T;V	T,f,f;A$32768,T;a3:AH	f,(E)(W);I$1,P,P;R	P,F;j	a0;AA(E)(K),H;R$32,M;AG	LO,J;I	H,J,H;AH	H,(E)(K)
Y(Z)

TEXT ·Fn29116(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
t(E),AP;U	G,a0;A	32(E),F;D	J,J;C(F)(J),J;R$0,G;z	GT,G,g,G;A	g,E;Q	a3;a0:A	g,E;a1:w$255,E,E
C E,r0+24(FP)
Y(Z)
a2:I$2,J,J;V$1,G,G;A	K,E;a3:U	G,a5;D	J,K;AH(F)(K),K;I	K<<2,H,K;D	K,K;C(F)(K),K;U	K,a4;A	K,M;AD	M->31,K,K;V	M->31,K,K;I	E,K,K;R$7,K;AS	a2;Q	a6;a4:A	E,K;Q	a2;a5:A	E,K;a6:D	H,H;C(F)(H),H;R$7,K;A$7,J;z	GE,J,K,J;I$16,J,G;AO$8,J,F;R$0,H;z	NE,G,J,H;z	LT,F,H,E;Q	a1

TEXT ·Fn29253(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
t(E),AP;U	H,a4;A	32(E),F;I	G<<4,H,G;AM$31,J,a1;I$8,G,K;D	K,K;C(F)(K),K;R	K,J;Ah	a0;A	g,M;Q	a3;a0:I$12,G,G;D	G,G;C(F)(G),G;I	G,J,J;D	H,G;C(F)(G),G;R	J,G;z	LE,G,g,G;V	G,J,J;Q	a2;a1:I$48,H,K;D	K,K;d(F)(K),K;A	g,M;V	J,M,P;R	P,K;Af	a3;I$12,G,G;D	G,G;C(F)(G),G;I	G,J,J;AU$31,J,a2;D	H,G;C(F)(G),G;I	G,J,J;a2:I$40,H,H;D	H,H;C(F)(H),H;A$176,G;AT	J,H,G,H;A	H,M;a3:A	M,E
C E,r0+24(FP)
Y(Z)
a4:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn29315(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I	J<<1,H,H;D	H,F;AA(G)(F),F;U	J,a0;V$2,H,H;D	H,H;AA(G)(H),H;A$-32768,J;V	H,J,H;w$65535,H,H;Q	a1;a0:A$-32768,J;A	g,H;a1:V	F,J,J;w$65535,J,J;V	H,J,H;R$4,H;AQ	a2;A$4,H;a2:w$65535,H,H;A$32767,J;R	J,H;Af	a3;A$32767,H;a3:A	·_consts+1888(SB),J;CLZW	H,F;AD$31,F,F;A$14,K;V	F,K,F;C	F,K;w$31,K,K;AW	K,H,H;AW$8,H,H;I$16384,H,H;D	H,H;A$255,K;V	H>>15,K,K;AF$23,K,$9,K;AO	H>>15,K,H;w$255,H,H;I	H<<1,J,H;D	H,H;AA(G)(H),H;I	F<<9,H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn29323(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;C	80(E),M;V$64,M,P;C	P,80(E);I$49,H,P;D	P,P;A	P,88a;d(K)(P),W;V$32,M,f;C	f,76a;I$16,H,T;R$0,G;AQ	a0;R$0,W;z	NE,W,g,J;A	f,X;Q	aq;a0:
C	J,l1+12(FP)
C	G,l2+16(FP)
A	K,96a;C	M,80a;C	T,72a;C	W,84a;V$48,M,H;A	g,J;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);C	80a,F;V$96,F,K;V$72,F,M;D	M,M;A	96a,P;A	g,(P)(M);V$80,F,M;D	M,M;A	g,(P)(M);V$88,F,M;D	M,M;A	g,(P)(M);D	K,M;A	g,(P)(M);C	84a,M;R$0,M;z	NE,M,g,W
C	l2+16(FP),G
C	72a,f
C	l1+12(FP),T
A	g,E;A	g,H;Q	a2;a1:I$1,E,E;A	X,K;A	J,W;A	c,f;a2:R	E,G;AG	GT,J;R	M,H;AG	LT,X;AY	X,J;u	a6;A	W,J;A	K,X;A	f,c;Q	a4;a3:V$1,W,W;I$4,K,K;I$2,f,f;a4:U	W,a5;D	f,k;AA(P)(k),k;I	E<<1,T,n;D	n,n;AA(P)(n),n;R	k,n;j	a3;D	K,K;A$1,W;C	W,(P)(K);I	E,F,K;V$48,K,K;D	K,K;A$1,f;t	f,(P)(K);I$1,H,H;Q	a1;a5:A$1,W;A$1,f;Q	a1;a6:A	g,E;Q	a8;a7:I$2,f,f;I$4,K,K;V$1,W,W;a8:U	W,a9;D	K,H;C(P)(H),H;N	H,a7;D	f,H;AA(P)(H),H;I	E<<2,F,J;V$32,J,J;D	J,J;C	H,(P)(J);I$1,E,E;Q	a7;a9:R$0,E;AQ	aa
A	m+0(FP),H
C	l3+20(FP),W
A$1,c;A	g,k;Q	aj;aa:R$1,E;j	ab
A	m+0(FP),H
C	l3+20(FP),W
A$1,c;A	W,k;Q	aj;ab:
A	m+0(FP),H
C	80(H),J;V$1,E,K;A	K,E;A	g,W;A	g,f;Q	ad;ac:I	F,f,T;V$32,T,X;V$28,T,T;D	T,T;C(P)(T),T;D	X,X;C(P)(X),X;V	X,T,T;I	J,f,X;V$32,X,X;D	X,X;C	T,(P)(X);I$4,f,f;V$1,K,K;R	T,W;z	LT,T,W,W;ad:N	K,ac;I$1,W,K;R$2,K;Ah	ae;CLZW	W,K;I$32,K,K;A$64,W;V	K,W,K;Q	af;ae:A	g,K;af:
C	l3+20(FP),W
V$3,W,f;C	76a,T;D	T,T;C(P)(T),T;A	W,X;w$31,X,X;A$1,c;AW	X,c,X;V$32,J,J;I$2,W,k;V	T,X,T;R	f,K;z	GT,K,f,f;Q	ah;ag:I	f,k,k;V$1,E,E;I$4,J,J;R	f,T;z	GT,f,T,f;A	K,T;ah:U	E,aj;D	J,K;C(P)(K),K;V	K,T,K;R$2,K;Ah	ai;V$1,K,T;CLZW	T,T;I$32,T,T;A$64,X;V	T,X,T;Q	ag;ai:A	g,T;Q	ag;aj:V$52,F,J;V$56,F,K;A	88a,f;d(P)(f),f;D	K,K;V$4,W,T;C	T,(P)(K);D	J,J;C	g,(P)(J)
C	l0+8(FP),T
I$32,T,T;R$1,f;z	LS,c,f,f;V$1,f,f;A	g,E;A	g,X;Q	al;ak:V$1,f,f;R	T,E;z	LT,T,E,E;A	n,T;al:U	f,am;I$2,T,n;D	n,l;AA(P)(l),l;D	T,T;AA(P)(T),T;V	T,l,T;C	T,l;AD	l->31,T,T;V	l->31,T,T;A	W,l;w$31,l,l;AW	l,c,l;V	T,l,l;R	l,T;z	LT,T,l,T;N	T,ak;I$1,X,X;C	X,(P)(J);Q	ak;am:R$0,E;AS	an;CLZW	E,J;I$32,J,J;A$64,f;V	J,f,J;Q	ao;an:A	g,J;ao:C(P)(K),K;V$52,F,f;D	f,f;C(P)(f),P;C	F,80(H);V	P,W,H;V$1,M,F;AZ	M,W,M;I	G,k,G;R	K,J;z	GT,J,K,J;I$1,J,J;AT	F,H,J,H;I$2,H,H;R	H,M;z	GT,H,M,H;I	H,G,H;AW$9,H,H;I$512,H,E
C E,r0+24(FP)
Y(Z)
ap:D	T,c;AA(K)(c),c;D	f,k;C	c,(K)(k);I$2,T,T;I$4,f,f;V$1,J,J;aq:N	J,ap;A	M,F;A	W,M;A	K,P;A	M,E;Q	a9

TEXT ·Fn29366(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),E;V$2,G,F;I	G<<1,H,K;D	K,K;AA(E)(K),M;D	M,P;R	F,G;z	HS,F,g,F;R$3,G;AG	HI,G;I	P>>4,G,G;I$4,G,G;A	g,P;Q	a1;a0:I$2,H,H;a1:D	H,W;AA(E)(W),f;R	P,J;AS	a2;A$32768,T;V	f,T,X;C	X,X;C	G,c;w$31,c,c;ASR	c,X,X;I	f,X,f;Q	a3;a2:D	f,T;C	G,X;w$31,X,X;Ak	X,T,T;V	T,f,f;A$32768,T;a3:AH	f,(E)(W);I$1,P,P;I$1,F,W;R	P,W;j	a0;AA(E)(K),H;R$32,M;AG	LO,J;I	H,J,H;AH	H,(E)(K)
Y(Z)

TEXT ·Fn29379(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),E;I	G<<5,J,F;I$24,F,K;D	K,K;A(E)(K),K;I$24,H,M;D	M,M;A	K,(E)(M);I$16,F,K;D	K,K;A(E)(K),K;I$16,H,M;D	M,M;A	K,(E)(M);I$8,F,K;D	K,K;A(E)(K),K;I$8,H,M;D	M,M;A	K,(E)(M);D	F,F;A(E)(F),F;D	H,K;A	F,(E)(K);I	G<<3,J,F;I$928,F,F;D	F,F;A(E)(F),F;I$32,H,K;D	K,K;A	F,(E)(K);I	G<<1,J,F;I$1224,F,F;D	F,F;AA(E)(F),F;I$76,H,K;D	K,K;AH	F,(E)(K);I	J,G,G;I$1160,G,G;D	G,G;d(E)(G),G;I$40,H,F;D	F,F;t	G,(E)(F);I$1192,J,G;D	G,G;A(E)(G),G;I$44,H,F;D	F,F;A	G,(E)(F);I$1200,J,G;D	G,G;A(E)(G),G;I$52,H,F;D	F,F;A	G,(E)(F);I$1208,J,G;D	G,G;A(E)(G),G;I$60,H,F;D	F,F;A	G,(E)(F);I$1216,J,J;D	J,J;A(E)(J),J;I$68,H,H;D	H,H;A	J,(E)(H)
Y(Z)

TEXT ·Fn29398(SB),$16-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),E;I$16,H,P;D	P,P;C	M,(E)(P);I$12,H,M;D	M,M;C	K,(E)(M);I$8,H,K;D	K,K;C	F,(E)(K);I$4,H,F;D	F,F;C	G,(E)(F);D	H,F;C	g,(E)(F);I$20,H,H;R$0,G;z	GT,G,g,G;U	J,a4;Q	a1;a0:D	J,F;C(E)(F),F;D	H,K;C	F,(E)(K);I$4,H,H;I$4,J,J;V$1,G,G;a1:N	G,a0;a2:
Y(Z)
a3:D	H,J;C	g,(E)(J);I$4,H,H;V$1,G,G;a4:N	G,a3;Q	a2

TEXT ·Fn294(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C	80(E),K;V$16,K,M;A	32(E),P;C	M,80(E);U	J,a1;A	·_consts(SB),W;C(P)(W),W;N	W,a0;A$10236884,W;a0:
A	E,m+0(FP)
C	K,64a;I$4,W,f;D	f,f;C(P)(f),f;U	f,a3
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	M,80a;C	W,76a;V$1,f,f;A	g,H;Q	a7;a1:I	G,F,H;D	H,H;I$20,J,G;R$0,J;z	NE,G,g,J;C	J,(P)(H);A	g,H;a2:C	K,80(E);A	H,E
C E,r0+32(FP)
Y(Z)
a3:A	g,H;a4:N	H,a1;D	M,W;C	J,(P)(W);A	·_consts+8(SB),W;C(P)(W),W;V$12,K,K;D	K,K;R$0,W;A$9320635,f;z	NE,W,f,W;C	W,(P)(K);A	g,H;A$2,J;A$9089348,G;A	M,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),M;N	M,a5;A	K,E;C	64a,K;A$-1,H;Q	a2;a5:A	g,E
C E,r0+32(FP)
Y(Z)
a6:A	G,E
C	l1+12(FP),J
C	76a,W;A	F,P;a7:C	H,72a;C	f,68a;I$8,W,G;D	G,G;C(P)(G),G;I	f,H,F;AF$1,F,$31,F;C	F,84a;I	F<<3,G,G;D	G,G;C(P)(G),G;I$20,J,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn382(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;AU$31,E,a8;D	84a,K;V$1,K,f;C	72a,H;Q	a9;a8:U	E,aa;D	84a,K;I$1,K,H;C	68a,f;a9:R	H,f;AN	a6;A	G,E
C	l1+12(FP),J
C	l2+16(FP),G
C	64a,K;C	80a,M;A	F,P
C	l3+20(FP),F
Q	a3;aa:A	G,E
C	l1+12(FP),J
C	l2+16(FP),G
C	64a,K;C	80a,M;A	F,P;A$1,H
C	l3+20(FP),F
Q	a4

TEXT ·Fn29418(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	ag;a0:
A	E,m+0(FP)
C	J,l1+12(FP)
V$32,F,F;A	32(E),K;C	F,80(E);Q	a2;a1:
A	m+0(FP),E
C	80(E),F;I$32,F,F;C	F,80(E);C	76a,F;I$16,F,F;D	F,F;C(M)(F),H
C	l1+12(FP),J
A	M,K;a2:C	H,76a;A	K,112a;I$24,J,F;D	F,F;A	F,104a;A(K)(F),F;I$44,H,M;D	M,M;A	F,(K)(M);I$16,J,F;D	F,F;A	F,96a;A(K)(F),F;I$36,H,M;D	M,M;A	F,(K)(M);I$8,J,F;D	F,F;A	F,88a;A(K)(F),F;I$28,H,M;D	M,M;A	F,(K)(M);D	J,F;A	F,80a;A(K)(F),F;I$20,H,M;D	M,M;A	F,(K)(M);I$52,H,H;A	g,J;A$48,G;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);C	76a,F;D	F,K;A	112a,M;d(M)(K),K;R$3,K;Af	aa;I$4,F,K;D	K,K
A	m+0(FP),E
C	80(E),P;C	96(E),W;V	W,P,W;C(M)(K),K;R$65536,W;Ah	a9;V$32,P,P;C	P,80(E);Q	a4;a3:I$4,F,G;D	G,G;C(M)(G),H
A	m+0(FP),E
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·Fn29418(SB)
A	m+0(FP),E
A	32(E),G;C	72a,F;I$8,F,F;D	F,F;C(G)(F),H
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·Fn29418(SB)
A	m+0(FP),E
A	32(E),G;C	72a,F;I$12,F,F;D	F,F;C(G)(F),H
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·Fn29418(SB)
A	m+0(FP),E
A	32(E),M;C	72a,G;I$16,G,G;D	G,G;C(M)(G),K;a4:C	K,72a;A	M,112a;A	104a,F;A(M)(F),F;I$44,K,P;D	P,P;A	F,(M)(P);A	96a,F;A(M)(F),F;I$36,K,P;D	P,P;A	F,(M)(P);A	88a,F;A(M)(F),F;I$28,K,P;D	P,P;A	F,(M)(P);A	80a,F;A(M)(F),F;I$20,K,P;D	P,P;A	F,(M)(P);I$52,K,H;A	g,J;A$48,G;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);C	72a,F;D	F,K;A	112a,M;d(M)(K),K;R$3,K;AB	a3
A	m+0(FP),E
C	80(E),F;I$32,F,K;C	K,80(E);C	76a,K;I$8,K,P;D	P,P;C	96(E),W;V	W,F,W;I$32,W,W;C(M)(P),P;R$65536,W;Ah	ac;C	F,80(E);Q	a6;a5:I$4,F,G;D	G,G;C(M)(G),H
A	m+0(FP),E
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·Fn29418(SB)
A	m+0(FP),E
A	32(E),G;C	68a,F;I$8,F,F;D	F,F;C(G)(F),H
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·Fn29418(SB)
A	m+0(FP),E
A	32(E),G;C	68a,F;I$12,F,F;D	F,F;C(G)(F),H
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·Fn29418(SB)
A	m+0(FP),E
A	32(E),M;C	68a,G;I$16,G,G;D	G,G;C(M)(G),P;a6:C	P,68a;A	M,112a;A	104a,F;A(M)(F),F;I$44,P,K;D	K,K;A	F,(M)(K);A	96a,F;A(M)(F),F;I$36,P,K;D	K,K;A	F,(M)(K);A	88a,F;A(M)(F),F;I$28,P,K;D	K,K;A	F,(M)(K);A	80a,F;A(M)(F),F;I$20,P,K;D	K,K;A	F,(M)(K);I$52,P,H;A	g,J;A$48,G;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);C	68a,F;D	F,K;A	112a,M;d(M)(K),K;R$3,K;AB	a5
A	m+0(FP),E
C	80(E),F;I$32,F,K;C	K,80(E);C	76a,K;I$12,K,P;D	P,P;C	96(E),W;V	W,F,W;I$32,W,W;C(M)(P),P;R$65536,W;Ah	ae;C	F,80(E);Q	a8;a7:I$4,F,G;D	G,G;C(M)(G),H
A	m+0(FP),E
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·Fn29418(SB)
A	m+0(FP),E
A	32(E),G;C	64a,F;I$8,F,F;D	F,F;C(G)(F),H
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·Fn29418(SB)
A	m+0(FP),E
A	32(E),G;C	64a,F;I$12,F,F;D	F,F;C(G)(F),H
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·Fn29418(SB)
A	m+0(FP),E
A	32(E),M;C	64a,G;I$16,G,G;D	G,G;C(M)(G),P;a8:C	P,64a;A	M,112a;A	104a,F;A(M)(F),F;I$44,P,K;D	K,K;A	F,(M)(K);A	96a,F;A(M)(F),F;I$36,P,K;D	K,K;A	F,(M)(K);A	88a,F;A(M)(F),F;I$28,P,K;D	K,K;A	F,(M)(K);A	80a,F;A(M)(F),F;I$20,P,K;D	K,K;A	F,(M)(K);I$52,P,H;A	g,J;A$48,G;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);C	64a,F;D	F,K;A	112a,M;d(M)(K),K;R$3,K;AB	a7;Q	a1;a9:O Hp0(SB);Q	ab;aa:
A	m+0(FP),E
C	80(E),H;I$32,H,H;C	H,80(E)
Y(Z)
ab:Q	ab;ac:O Hp0(SB);ad:AR$0;Q	ad;ae:O Hp0(SB);af:AR$0;Q	af;ag:Q	ag

TEXT ·Fn2943(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),E;I$72,H,J;D	J,J;A	g,(E)(J);I$64,H,J;D	J,J;A	g,(E)(J);I$56,H,J;D	J,J;A$5167115440072839076,G;A	G,(E)(J);I$48,H,J;D	J,J;A$-2662702644619276377,G;A	G,(E)(J);I$40,H,J;D	J,J;A$-8163818279084223215,G;A	G,(E)(J);I$32,H,J;D	J,J;A$7436329637833083697,G;A	G,(E)(J);I$24,H,J;D	J,J;A$1526699215303891257,G;A	G,(E)(J);I$16,H,J;D	J,J;A$-7973340178411365097,G;A	G,(E)(J);I$8,H,J;D	J,J;A$7105036623409894663,G;A	G,(E)(J);D	H,H;A$-3766243637369397544,J;A	J,(E)(H)
Y(Z)

TEXT ·Fn29447(SB),$48-52
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
AI l5+32(FP),F0
AI l6+40(FP),F1
t(E),AP;R	G,F;AS	a3;AI	·gcf64_3feff7ced916872b(SB),F2;Aa	F0,F2;AV	a2;AI	·gcf64_3feccccccccccccd(SB),F0;Aa	F0,F1;BPL	a1;A	32(E),G;A	·_consts+1896(SB),F;I	H,F,F;D	F,F;C(G)(F),F;V	J,F,M;R	F,J;z	LT,M,g,F;R	F,K;AQ	a0
C	H,l0+8(FP)
C	J,l1+12(FP)
C	K,l4+24(FP)
A	G,32a;R$0,K;z	GT,K,g,F;C	F,24a;A	g,E;Q	a6;a0:A	g,E;Q	a4;a1:A	g,E;Q	a4;a2:A	g,E;Q	a4;a3:A	g,E;a4:
C E,r0+48(FP)
Y(Z)
a5:I$1,E,E;a6:R	F,E;u	ad;I	J,E,M;A	·_consts+1904(SB),P;I	H,P,P;D	P,P;C(G)(P),P;A	g,W;V	P,W,P;R	M,P;AS	a7;A	g,M;Q	ac;a7:A	·_consts+1896(SB),P;I	H,P,P;D	P,P;C(G)(P),P;R	M,P;AQ	a8;A	g,M;Q	ac;a8:q	·_consts+1912(SB),(P,f);I	H,P,P;D	P,P;I	H,f,f;D	f,f;C(G)(f),f;A	·_consts+1928(SB),T;I	H,T,T;D	T,T;C(G)(P),P;I	f,M,M;C(G)(T),f;N	f,a9;C	E,28a;C	P,20a;C	f,16a;C	M,12a;O Hp1(SB);C	28a,E
C	l0+8(FP),H
C	l1+12(FP),J
A	32a,G;C	24a,F
C	l4+24(FP),K
C	12a,M;C	20a,P;A	g,W;C	16a,f;AI	·gcf64_3feff7ced916872b(SB),F2;a9:AE$1,f;j	aa;A	g,M;Q	ab;aa:U	f,af;REMW	f,M,M;ab:AW$8,M,f;V	M<<4,f,M;I	P,M,M;ac:I$56,M,P;D	P,P;AI(G)(P),F0;I$64,M,M;D	M,M;AI(G)(M),F1;FSUBD	F1,F0,F0;Aa	F2,F0;BPL	a5;Q	ae;ad:A	F,E;ae:R	E,K;AG	EQ,E;Q	a4;af:O	Tdiv(SB);AR$0

TEXT ·Fn29449(SB),$128-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;A	K,112a;C	80(E),M;C	M,92a;V$16,M,P;C	P,80(E);V$4,M,P;D	P,P;A	P,104a;C	g,(K)(P);A	g,W;Q	a1;a0:C(K)(P),W;a1:D	J,f;A	f,96a;C(K)(f),T;R	T,W;AN	a9;R$2,T;Ah	a9;AW$6,W,X;V	W<<3,X,X;I	H,X,X;I$4,X,c;D	c,c;C(K)(c),c;D	X,k;C(K)(k),k;V	k,c,c;I$1,c,c;R	c,F;AS	a2;I$48,X,X;D	X,X;C(K)(X),X;R	X,G;u	a3;a2:I$1,W,W;C	W,(K)(P);Q	a1;a3:V$4,M,W;D	W,W;C(K)(W),X;V$1,T,T;AW$6,X,c;V	X<<3,c,c;I	H,c,c;R	T,X;A$2,T;z	NE,T,g,k;R$0,X;A$1,n;z	NE,k,n,k;R$2,k;z	EQ,T,n,l;R$1,k;j	a4;D	c,r;C(K)(r),r;I$56,c,c;D	c,c;C	r,(K)(c);I$1,X,X;R$1,k;Q	a6;a4:R$2,k;j	a5;I$60,c,r;D	r,r;C(K)(r),r;V$52,c,c;D	c,c;C	r,(K)(c);R$1,k;Q	a6;a5:I$4,c,r;D	r,r;C(K)(r),r;V$52,c,c;D	c,c;C	r,(K)(c);R$1,k;a6:C	l,80a;C	X,(K)(W);AG	EQ,X;C(K)(f),c;V	l,c,c;C	c,(K)(f);C(K)(W),W;V	X,W,W;AW$6,W,X;V	W<<3,X,X;I	H,X,X;Q	a8;a7:C	W,76a;C	X,84a;AW$6,l,F;V	l<<3,F,F;I	X,F,J;A	X,H;A$56,G;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);A	96a,f;A	112a,K;C(K)(f),c;C	84a,F;I$56,F,X;C	76a,F;I$1,F,W
A	m+0(FP),E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	92a,M;A	104a,P;A$2,T;A$1,n;C	80a,l;a8:R	c,W;Ah	a7;Q	a0;a9:C	80(E),P;C	P,88a;V$16,P,W;C	W,80(E);V$4,P,W;D	W,W;A	W,104a;C	g,(K)(W);A	g,G;Q	ab;aa:I$1,G,G;C	G,(K)(W);ab:C(K)(f),T;R	T,G;AN	ae;R$0,G;AS	ac;AW$6,G,T;V	G<<3,T,T;I	T,H,T;V$8,T,X;D	X,X;C(K)(X),X;I$48,T,T;D	T,T;C(K)(T),T;R	X,T;j	ac;R$2,T;j	ad;ac:AW$6,G,T;V	G<<3,T,T;I	T,H,T;I$4,T,X;D	X,X;C(K)(X),X;D	T,T;C(K)(T),T;R	X,T;AS	aa;ad:V$4,P,F;A	J,G;A	H,J;A	g,H;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn29452(SB)
A	m+0(FP),E
A	32(E),K;A	104a,W;C(K)(W),G
C	l0+8(FP),H
C	l1+12(FP),J
C	92a,M;C	88a,P;A	96a,f;Q	ab;ae:C	M,80(E)
Y(Z)

TEXT ·Fn2947(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),E;I$72,H,J;D	J,J;A	g,(E)(J);I$64,H,J;D	J,J;A	g,(E)(J);I$56,H,J;D	J,J;A$6620516959819538809,G;A	G,(E)(J);I$48,H,J;D	J,J;A$2270897969802886507,G;A	G,(E)(J);I$40,H,J;D	J,J;A$-7276294671716946913,G;A	G,(E)(J);I$32,H,J;D	J,J;A$5840696475078001361,G;A	G,(E)(J);I$24,H,J;D	J,J;A$-6534734903238641935,G;A	G,(E)(J);I$16,H,J;D	J,J;A$4354685564936845355,G;A	G,(E)(J);I$8,H,J;D	J,J;A$-4942790177534073029,G;A	G,(E)(J);D	H,H;A$7640891576956012808,J;A	J,(E)(H)
Y(Z)

TEXT ·Fn2948(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),E;I$72,H,J;D	J,J;A	g,(E)(J);I$64,H,J;D	J,J;A	g,(E)(J);I$56,H,J;D	J,J;A$1060366662362279074,G;A	G,(E)(J);I$48,H,J;D	J,J;A$3098927326965381290,G;A	G,(E)(J);I$40,H,J;D	J,J;A$-4729309413028513390,G;A	G,(E)(J);I$32,H,J;D	J,J;A$-7626776825740460061,G;A	G,(E)(J);I$24,H,J;D	J,J;A$-7622211418569250115,G;A	G,(E)(J);I$16,H,J;D	J,J;A$2563595384472711505,G;A	G,(E)(J);I$8,H,J;D	J,J;A$-6965556091613846334,G;A	G,(E)(J);D	H,H;A$2463787394917988140,J;A	J,(E)(H)
Y(Z)

TEXT ·Fn2949(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),E;I$72,H,J;D	J,J;A	g,(E)(J);I$64,H,J;D	J,J;A	g,(E)(J);I$56,H,J;D	J,J;A$1230299281376055969,G;A	G,(E)(J);I$48,H,J;D	J,J;A$4583966954114332360,G;A	G,(E)(J);I$40,H,J;D	J,J;A$8638871050018654530,G;A	G,(E)(J);I$32,H,J;D	J,J;A$1111592415079452072,G;A	G,(E)(J);I$24,H,J;D	J,J;A$7466358040605728719,G;A	G,(E)(J);I$16,H,J;D	J,J;A$2160240930085379202,G;A	G,(E)(J);I$8,H,J;D	J,J;A$8350123849800275158,G;A	G,(E)(J);D	H,H;A$-8341449602262348382,J;A	J,(E)(H)
Y(Z)

TEXT ·Fn29505(SB),$80-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;A	·_consts+1936(SB),M;I	H,M,M;D	M,M;C	J,(K)(M);A	·_consts+1712(SB),M;I	H,M,M;D	M,M;C(K)(M),M;A	·_consts+1944(SB),P;I	H,P,P;D	P,P;C(K)(P),P;R	M,P;u	a0;A$1,M;Q	a2;a0:A	·_consts+1952(SB),P;I	H,P,P;D	P,P;C(K)(P),P;R	M,P;u	a1;A$1,M;Q	a2;a1:q	·_consts+1960(SB),(M,P);I	H,M,M;D	M,M;C(K)(M),M;I	H,P,P;D	P,P;C(K)(P),P;R	M,P;AG	NE,M;a2:
C	H,l0+8(FP)
A	K,64a;U	M,a8;A	·_consts+1616(SB),M;I	H,M,M;D	M,M;C(K)(M),M;R$1,M;u	a8;q	·_consts+1832(SB),(M,P);I	H,P,P;D	P,P;C(K)(P),P;I	H,M,M;D	M,M;C(K)(M),M;AZ	M,P,M;AZ	G,F,P;Au	M,F0;Au	P,F1;FDIVD	F1,F0,F0;Au	J,F1;FMULD	F1,F0,F0;AI	·gcf64_41dfffffffc00000(SB),F1;Aa	F0,F1;AV	a3;AI	·gcf64_41dfffffffc00000(SB),F0;a3:Aa	F0,F0;u	a4;A	g,J;Q	a7;a4:AI	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F0;AV	a5;A$-2147483648,J;Q	a7;a5:AI	·gcf64_41e0000000000000(SB),F1;Aa	F0,F1;AV	a6;A$2147483647,J;Q	a7;a6:Ar	F0,J;a7:A	·_consts+1936(SB),M;I	H,M,M;D	M,M;C	J,(K)(M);a8:SBFIZ$12,J,$32,E;AZ	G,F,J;C	J,H;Am H,gcasmdivs412;Al$1,H;u gcasmdivs412;An H,E,E;B gcasmdivd412;gcasmdivs412:STP(E,H),8a;O Hp236(SB);A 24a,E;gcasmdivd412:A	·_consts+1976(SB),J
C	l0+8(FP),G
I	G,J,J;D	J,J;A$2147483647,G;s	G,E;A$2147483647,G;z	GE,G,E,G;A	64a,F;C	G,(F)(J)
Y(Z)

TEXT ·Fn29542(SB),$16-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
A	32(E),E;R	G,F;z	HI,F,G,F;Q	a1;a0:I$1,G,G;A	W,K;a1:R	F,G;u	a5;A	K,W;Q	a3;a2:C	T,(E)(f);I$1,K,K;a3:w$255,K,f;R	f,M;Af	a0;I	G<<2,H,T;A$676,X;AT	f,T,X,f;D	f,f;C(E)(f),T;R	G,J;u	a4;I$1,T,c;R	c,P;CSINC	LE,P,T,T;Q	a2;a4:A	T,c;V	c->4,T,T;Q	a2;a5:
Y(Z)

TEXT ·Fn29595(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),F;I$24,J,K;D	K,K;d(F)(K),K;R$1,K;j	a0;A	·_consts+1984(SB),J;I	H,J,H;D	H,H;Aj(F)(H),F0;At	F0,F0;AI	·gcf64_4059000000000000(SB),F1;FDIVD	F1,F0,F0;Q	a8;a0:R$2,K;j	a1;A	·_consts+1992(SB),J;I	H,J,H;D	H,H;Aj(F)(H),F1;At	F1,F1;AI	·gcf64_4059000000000000(SB),F2;FDIVD	F2,F1,F0;Q	a8;a1:I$2,J,K;D	K,K;d(F)(K),K;R$23,K;AG	NE,M;R$15,K;AG	NE,K;AY	K,M;j	ad;A	·_consts+2000(SB),K;I	H,K,K;D	K,K;Aj(F)(K),F0;FCMPS$(0.0),F0;AV	a2;Aj	g,F0;Q	a7;a2:A	·_consts+2008(SB),K;I	H,K,K;D	K,K;d(F)(K),K;U	K,a3;Aj	g,F0;Q	a7;a3:
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
Aj	F0,68a;I$16,J,G;D	G,G;t(F)(G),G;SBFIZ$2,G,$8,G;I	G<<3,G,G;I	H,G,G;A$258792,K;I	K,G,G;D	G,G;d(F)(G),G;A	J,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn29617(SB);C 24a,E;U	E,a4;Aj	68a,F0;Aj	·gcf32_42c80000(SB),F1;FDIVS	F1,F0,F0
C	l2+16(FP),G
Q	a7;a4:
A	m+0(FP),E
A	32(E),G
C	l1+12(FP),H
I$17,H,F;D	F,F;t(G)(F),F;A	F,K;R$0,K;AQ	a5
C	l2+16(FP),G
Aj	g,F0;Q	a7;a5:SBFIZ$2,F,$8,F;I	F<<3,F,F
C	l0+8(FP),K
I	K,F,F;A$258792,K;I	K,F,F;D	F,F;d(G)(F),J;A E,8a;S(H,J),16a;O ·gcasmFwdFn29617(SB);C 24a,E;N	E,a6
C	l2+16(FP),G
Aj	g,F0;Q	a7;a6:Aj	68a,F0;Aj	·gcf32_42c80000(SB),F1;FDIVS	F1,F0,F0
C	l2+16(FP),G
a7:At	F0,F0;a8:Aa$(0.0),F0;Ad	ad;Au	G,F1;FMULD	F1,F0,F0;AI$(0.5),F1;FADDD	F1,F0,F0;Aa	F0,F0;u	a9;A	g,H;Q	ac;a9:AI	·gcf64_c1e0000000000000(SB),F1;Aa	F1,F0;AV	aa;A$-2147483648,H;Q	ac;aa:AI	·gcf64_41e0000000000000(SB),F1;Aa	F0,F1;AV	ab;A$2147483647,H;Q	ac;ab:Ar	F0,H;ac:I	G,H,G;ad:A	G,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn29685(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;D	H,G;C(J)(G),G;A	·_consts+1624(SB),F;I	G,F,F;D	F,F;C(J)(F),F;U	F,a0;A$590000,E;Q	a1;a0:A$243760,E;a1:I	H,E,H;D	H,H;C(J)(H),H;A	g,E;A$2147483647,F;Q	a3;a2:I$4,E,E;a3:R$28,E;u	a4;I	E,G,K;A	·_consts+2016(SB),M;I	K,M,M;D	M,M;C(J)(M),M;U	M,a2;A	·_consts+2024(SB),M;I	K,M,K;D	K,K;C(J)(K),K;I	K<<2,G,K;A$80348,M;I	M,K,K;D	K,K;C(J)(K),K;V	K,H,K;I$1,K,M;R	M,F;CSINC	LE,F,K,F;Q	a2;a4:A	F,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn29692(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
t(E),AP;N	K,a0;A$1,E;Q	aa;a0:U	M,a1;A$1,E;Q	aa;a1:
C	G,l2+16(FP)
C	F,l3+20(FP)
A	32(E),G;A	G,64a;I$8,J,F;D	F,F;D	J,J;A(G)(J),J;I$16,H,K;D	K,K;C(G)(K),K;I$63,K,E;I$24,H,K;D	K,K;A	K,56a;SCVTFS	J,F0;Aj	F0,40a;A(G)(F),J;A	J,48a;A$64,H;U H,gcasmdivs132;AE$1,H;u gcasmdivs132;SDIVW H,E,E;B gcasmdivd132;gcasmdivs132:S(E,H),8a;O Hp219(SB);C 16a,E;gcasmdivd132:C	E,44a;A	56a,J;A	64a,G;C(G)(J),J;I$63,J,E;A$64,H;U H,gcasmdivs160;AE$1,H;u gcasmdivs160;SDIVW H,E,E;B gcasmdivd160;gcasmdivs160:S(E,H),8a;O Hp219(SB);C 16a,E;gcasmdivd160:C	44a,J;AZ	E,J,J;R$1,J;A$1,G;z	LE,G,J,J;D	J,J;SCVTFS	J,F0;Aj	40a,F1;FDIVS	F0,F1,F1
C	l3+20(FP),J
R$8,J;j	a2;A$25074960,E;Q	a4;a2:R$10,J;j	a3;A$25075472,E;Q	a4;a3:R$12,J;j	a7;A$25075984,E;a4:
C	l2+16(FP),H
R$0,H;AQ	a5;A	g,H;a5:R$255,H;Ah	a6;A$255,H;a6:I	H<<1,E,H;D	H,H;A	64a,J;AA(J)(H),H;Q	a8;a7:A$65535,H;a8:AH	H,H;SCVTFWS	H,F2;Aj	·gcf32_3f333333(SB),F3;FMULS	F2,F3,F3;FMULS	F3,F2,F2;FCMPS	F2,F1;BPL	a9;A	48a,H;SCVTFS	H,F2;FDIVS	F0,F2,F0;FMULS	F1,F1,F2;FSUBS	F2,F0,F0;FSQRTS	F0,F0;At	F0,F0;At	F1,F1;AI	·gcf64_3ff3333333333333(SB),F2;FMULD	F2,F1,F1;Aa	F1,F0;BPL	a9;A$1,E;Q	aa;a9:A	g,E;aa:
C E,r0+32(FP)
Y(Z)

TEXT ·Fn29705(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;A	·_consts+2032(SB),M;I	F<<2,M,F;D	F,F;D	H,M;AH(K)(M),M;I$2,H,H;D	H,H;AH(K)(H),H;C(K)(F),F;R$0,G;z	GT,G,g,G;Q	a1;a0:I$8,J,J;V$1,G,G;a1:U	G,a2;I$2,J,P;D	P,P;AH(K)(P),P;V	H,P,P;C	P,W;AD	W->31,P,P;V	W->31,P,P;R	P,F;AS	a0;D	J,P;AH(K)(P),P;V	M,P,P;C	P,W;AD	W->31,P,P;V	W->31,P,P;R	P,F;Ad	a0;A$1,E;Q	a3;a2:A	g,E;a3:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn29805(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;C	80(E),F;V$32,F,K;C	K,80(E);V$8,F,K;D	K,K;A	g,(G)(K);V$16,F,M;D	M,M;A	g,(G)(M);V$20,F,P;D	P,P;C	H,(G)(P);V$6,J,P;I$80,H,H;R$3,P;AQ	a1;R$6,J;j	a0;A	g,J;Q	ai;a0:V$7,J,P;R$1,P;Ad	a4;R$9,J;j	a3;A	g,J;Q	ag;a1:R$6,P;AQ	a2;R$5,P;AS	a4;R$12,J;j	a3;A	g,J;Q	ae;a2:R$8,P;AS	a4;R$15,J;j	a3;V$16,F,J;A	g,P;Q	ac;a3:R$3,J;u	a5;a4:A	g,J;Q	aa;a5:A	g,J;Q	a7;a6:I	J,F,P;V$16,P,P;D	P,P;C	H,(G)(P);I$144,H,H;I$4,J,J;a7:R$16,J;j	a6;a8:C(G)(M),H;V$12,F,J;D	J,J;C(G)(J),J;V$20,F,M;D	M,M;C(G)(M),M;I$16,M,P;I$8,H,W;I$24,M,f;D	f,f;I$4,H,T;D	T,T;I$20,M,X;D	X,X;D	J,c;D	P,P;V$4,F,k;D	k,k;I$32,M,n;I$40,M,l;D	l,l;I$36,M,r;D	r,r;D	n,n;I$48,M,y;D	W,W;C(G)(W),AC;I$1,AC,AC;C	AC,(G)(f);C(G)(T),f;D	H,H;I$64,M,AC;I$8,J,AJ;D	AJ,AJ;I$72,M,Ac;D	Ac,Ac;I$4,J,J;D	J,J;C(G)(J),R22;I	f,R22,f;C	f,(G)(X);C(G)(c),f;C(G)(H),X;I	f,X,f;C	f,(G)(P);C(G)(K),K;C(G)(k),P;I$8,K,f;D	f,f;C(G)(f),f;I$1,f,f;C	f,(G)(l);I$4,P,f;D	f,f;C(G)(f),X;I$4,K,k;D	k,k;C(G)(k),l;I	l,X,X;C	X,(G)(r);D	K,K;C(G)(K),X;D	P,P;C(G)(P),l;I	l,X,X;C	X,(G)(n);C(G)(W),W;I$1,W,W;D	AC,X;I$56,M,n;D	n,n;C	W,(G)(n);C(G)(k),W;C(G)(T),T;I	T,W,W;I$8,M,T;D	T,T;I$68,M,k;D	k,k;I$52,M,l;D	l,l;C	W,(G)(l);C(G)(K),K;C(G)(H),H;I	K,H,H;I$4,M,K;D	K,K;D	y,W;C	H,(G)(W);C(G)(AJ),H;I$1,H,H;C	H,(G)(Ac);C(G)(f),H;C(G)(J),J;I	J,H,H;C	H,(G)(k);C(G)(P),H;C(G)(c),J;I	H,J,H;C	H,(G)(X);C(G)(n),H;I$1,H,H;C	H,(G)(T);C(G)(k),H;C(G)(l),J;I	H,J,H;C	H,(G)(K);C(G)(X),H;C(G)(W),J;D	M,K;I	H,J,H;C	H,(G)(K);C	F,80(E)
Y(Z)
a9:I	J,F,P;V$16,P,P;D	P,P;C	H,(G)(P);I$16,H,H;I$4,J,J;aa:R$16,J;j	a9;Q	a8;ab:D	H,W;C(G)(W),W;D	J,f;I	P,W,W;C	W,(G)(f);A$43664,W;I	P,W,P;I$4,J,J;ac:A$174656,W;R	W,P;j	ab;Q	a8;ad:I	J,F,P;V$16,P,P;D	P,P;C	H,(G)(P);A$10896,P;I	H,P,H;I$4,J,J;ae:R$16,J;j	ad;Q	a8;af:I	J,F,P;V$16,P,P;D	P,P;C	H,(G)(P);I$2704,H,H;I$4,J,J;ag:R$16,J;j	af;Q	a8;ah:I	J,F,P;V$16,P,P;D	P,P;C	H,(G)(P);I$656,H,H;I$4,J,J;ai:R$16,J;j	ah;Q	a8

TEXT ·Fn29859(SB),$64-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
t(E),AP;R$0,M;AS	a1
A	E,m+0(FP)
A	32(E),W;R$1,M;u	a0
C	J,l1+12(FP)
C	F,l3+20(FP)
C	K,l4+24(FP)
C	M,l5+28(FP)
C	P,l6+32(FP)
w$2147483646,M,f;Q	a6;a0:A	·_consts+2040(SB),M;C(W)(M),M;q	56(E),(W,f);s	f,M;AB	a4;I	M<<4,W,M;q(M),(M,v);A	Ty8(SB),W;s	W,M;j	a3;A(v),M;A	G,J;A	K,G;A	P,F;O(M)
A	m+0(FP),K
C	40(K),K;N	K,a2;a1:
Y(Z)
a2:
Y(Z)
a3:A	M,E;A	W,H;A	Ty1(SB),J;O	Tsig(SB);a4:O	Tbnd(SB);a5:V$2,T,T;A	W,J;A	M,F
C	l5+28(FP),M
A	K,W;A	P,G;A	f,H;A	T,f
C	l4+24(FP),K
C	l6+32(FP),P
a6:A	·_consts+2040(SB),T;C(W)(T),W;q	56(E),(T,X);s	X,W;AB	aa;I	W<<4,T,W;q(W),(W,v);A	Ty8(SB),T;s	T,W;j	a9;C	f,44a;C	G,48a;C	H,52a;A(v),M;A	G,J;A	K,G;A	P,F;O(M)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K;A	·_consts+2040(SB),M;C(K)(M),K;q	56(E),(M,P)
C	l1+12(FP),W
C	52a,f;I	f,W,H
C	l3+20(FP),f
C	48a,T;I	T,f,J;s	P,K;AB	a8;I	K<<4,M,K;q(K),(K,v);A	Ty8(SB),M;s	M,K;j	a7;C	H,40a;C	J,36a;A(v),K
C	l4+24(FP),G
C	l6+32(FP),F
O(K)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K
C	l3+20(FP),M
C	36a,P;I	P,M,P
C	l1+12(FP),W
C	40a,f;I	f,W,f;C	44a,T;R$2,T;j	a5
C	l5+28(FP),H
AU$0,H,a1;A	K,W;A	P,G;A	f,H
C	l4+24(FP),K
C	l6+32(FP),P
Q	a0;a7:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	W,E;A	T,H;A	Ty1(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);AR$0

TEXT ·Fn29956(SB),$16-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
t(E),AP;R$0,G;AS	a0;A	32(E),E;V$4,J,J;Q	a2;a0:
Y(Z)
a1:V$1,G,G;I$4,H,H;I$4,F,F;A	K,J;a2:I$4,J,K;D	K,M;C(E)(M),M;D	J,J;C(E)(J),J;AD	J,M,P;AF$1,P,$31,P;A$2139062143,W;w	W,P,P;w	M,J,J;I	P,J,J;D	H,M;C(E)(M),M;D	F,P;A$-16711936,W;w	W,J,f;w	M,W,T;I	f,T,f;w	W,f,W;A$16711935,f;w	f,J,J;w	M,f,M;I	J,M,J;w	f,J,J;AO	J,W,J;C	J,(E)(P);R$1,G;j	a1;Q	a0

TEXT ·Fn29957(SB),$16-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
t(E),AP;R$0,G;AS	a0;A	32(E),E;V$4,F,K;D	K,K;C(E)(K),K;Q	a2;a0:
Y(Z)
a1:V$1,G,G;I$4,H,H;I$4,J,J;I$4,F,F;a2:D	J,M;C(E)(M),M;AD	K,M,P;AF$1,P,$31,P;A$2139062143,W;w	P,W,P;w	K,M,K;I	P,K,K;D	H,M;C(E)(M),M;A$-16711936,P;w	P,K,W;w	M,P,f;I	W,f,W;w	P,W,P;A$16711935,W;w	W,K,K;w	M,W,M;I	K,M,K;w	W,K,K;AO	K,P,K;D	F,M;C	K,(E)(M);R$1,G;j	a1;Q	a0

TEXT ·Fn30057(SB),$16-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;I$40,H,J;D	J,J;C(E)(J),J;I$96,H,G;D	G,G;C(E)(G),G;I$92,H,F;D	F,F;C(E)(F),F;I$100,H,K;D	K,K;C(E)(K),K;I$104,H,M;D	M,M;C(E)(M),M;I$108,H,P;D	P,P;C(E)(P),P;I$112,H,W;D	W,W;C(E)(W),W;I$116,H,f;D	f,f;C(E)(f),f;I$120,H,T;D	T,T;C(E)(T),T;I$124,H,X;D	X,X;C(E)(X),X;I$128,H,c;D	c,c;C(E)(c),c;I$132,H,k;D	k,k;C(E)(k),k;I$136,H,n;D	n,n;C(E)(n),n;I$144,H,l;D	l,l;C(E)(l),l;I$152,H,H;D	H,H;C(E)(H),H;D	J,J;AW$13,G,G;AO	F<<12,G,G;AO	K<<14,G,G;AO	M<<15,G,G;AO	P<<18,G,G;AO	W<<19,G,G;AO	f<<22,G,G;AO	T<<23,G,G;AO	X<<24,G,G;AO	c<<3,G,G;AO	k<<7,G,G;AO	n<<11,G,G;AO	l<<17,G,G;AO	H<<21,G,H;C	H,(E)(J)
Y(Z)

TEXT ·Fn30068(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
t(E),AP;R$0,G;AS	a0;A	32(E),E;I$2,H,F;D	F,F;t(E)(F),F;I$1,H,K;D	K,K;t(E)(K),K;D	H,H;t(E)(H),H;Q	a2;a0:
Y(Z)
a1:V$1,G,G;I$4,J,J;a2:D	J,M;C(E)(M),P;AF$16,P,$16,W;SBFX$8,P,$8,f;AZ	H,f,T;D	T,T;V	T>>5,W,T;UBFIZ$16,T,$8,T;A$-16711936,X;w	X,P,X;AO	T,X,T;AZ	K,f,f;AF$5,f,$27,f;t	W,W;AZ	F,W,W;D	W,W;I	W>>5,f,W;V	W,P,P;w$255,P,P;AO	T,P,P;C	P,(E)(M);R$1,G;j	a1;Q	a0

TEXT ·Fn30077(SB),$80-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;R$0,J;AS	a0
A	E,m+0(FP)
A	g,F;A	g,K;Q	a3;a0:A	g,E;A	g,H;a1:A	·_consts+2048(SB),J;I	E<<3,J,J;D	J,J;A(G)(J),J;V	H,J,E
A E,r0+16(FP)
Y(Z)
a2:V$1,J,J;I$4,H,H;a3:D	H,M;C(G)(M),M;U	M,a6;R$255,M;AV	a4;A	·_consts+2048(SB),P;I	M<<3,P,P;D	P,P;A(G)(P),P;Q	a5;a4:A	·_consts+2056(SB),P;C(G)(P),G;q	56(E),(P,W);s	W,G;AB	ad;I	G<<4,P,G;q(G),(G,v);A	Ty13(SB),P;s	P,G;j	ac;C	H,48a;C	M,52a;A	K,56a;C	F,44a;C	J,40a;A(v),J;A	M,H;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a7;A	32(J),G;C	48a,H;C	40a,J;C	44a,F;A	56a,K;C	52a,M;A	E,P
A	m+0(FP),E
a5:I	M,F,F;I	K,P,K;a6:R$1,J;j	a2;R$255,F;Ad	a9;A	·_consts+2056(SB),M;C(G)(M),G;q	56(E),(M,P);s	P,G;AB	ab;I	G<<4,M,G;q(G),(G,v);A	Ty13(SB),H;s	H,G;j	aa;A	K,64a;A(v),J;A	F,H;O(J)
A	m+0(FP),J
C	40(J),J;U	J,a8;a7:A	g,E
A E,r0+16(FP)
Y(Z)
a8:A	64a,H;V	H,E,E
A E,r0+16(FP)
Y(Z)
a9:A	F,E;A	K,H;Q	a1;aa:A	G,E;A	Ty1(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	G,E;A	P,H;A	Ty1(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);AR$0

TEXT ·Fn30114(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;R$0,H;AQ	a0;A$4432,J;Q	a1;a0:C	H,J;w$31,J,J;A$4,G;AW	J,G,J;C	J,J;A$4432,G;I	G,J,J;a1:
C	H,l0+8(FP)
C	J,G;Am	G,a3;A	32(E),F;A$2147418112,K;UDIV	G,K,K;A$4294967295,M;s	M,G;Ad	a2;A	g,E;Q	a4;a2:As	K,a3;A	g,E;Q	a4;a3:
A	E,m+0(FP)
A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),J
A	32(J),F
C	l0+8(FP),H
a4:U	E,a5;I$3240,E,J;D	J,J;A$-1,G;A	G,(F)(J);I$3236,E,J;D	J,J;C	H,(F)(J);I$3248,E,H;D	H,H;A$-1,J;AH	J,(F)(H);I$3304,E,H;D	H,H;A$16843009,J;C	J,(F)(H);I$3308,E,H;D	H,H;A$1,J;t	J,(F)(H);I$3256,E,H;D	H,H;A	g,(F)(H);I$3264,E,H;D	H,H;A	g,(F)(H);I$3272,E,H;D	H,H;A	g,(F)(H);I$3280,E,H;D	H,H;A	g,(F)(H);I$3288,E,H;D	H,H;A	g,(F)(H);I$3296,E,H;D	H,H;A	g,(F)(H);D	E,H;I$3312,E,J;C	J,(F)(H);a5:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn3016(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,H;D	H,H;C(G)(H),H;U	H,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;N	H,a1
Y(Z)
a0:
C	J,l1+12(FP)
A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a1;A	32(H),G
C	l1+12(FP),F
I$8,F,K;D	K,K;A$775,M;C	M,(G)(K);D	F,K;C	E,(G)(K);A	·_consts+160(SB),K;C(G)(K),K;U	K,a2;A	·_consts+168(SB),M;C(G)(M),M;I$24,M,M;AW$5,K,K;Q	a4;a1:
Y(Z)
a2:
Y(Z)
a3:V$32,K,K;I$32,M,M;a4:V$16,M,P;D	P,P;d(G)(P),P;U	P,a6;C	M,52a;C	K,48a;D	M,P;C(G)(P),J;I$4,J,P;D	P,P;d(G)(P),P;AM$6,P,a5;D	J,P;C(G)(P),W;I$1,W,W;C	W,(G)(P);a5:A	H,E;A	F,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn11570(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),G;A	E,H
C	l1+12(FP),F
C	48a,K;C	52a,M;a6:R$32,K;j	a3;Q	a2

TEXT ·Fn30161(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$16,H,K;D	K,K;A	g,(F)(K);I$8,H,M;D	M,M;A$-34359738368,P;A	P,(F)(M);D	H,M;A$254,P;A	P,(F)(M);I$24,H,M;D	M,M;A	g,(F)(M);U	J,a4
A	E,m+0(FP)
A	K,88a;A	M,80a;R$1024,J;A$1024,P;z	LS,P,J,P;C	P,72a;D	P,W;A$2147418112,f;s	f,W;Ad	a0;A	g,J;Q	a1;a0:
C	H,l0+8(FP)
A	P,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),J
A	32(J),F
C	l0+8(FP),H
A	88a,K;A	80a,M;C	72a,P;A	E,J
A	m+0(FP),E
a1:U	J,a3;C	J,76a;I$20,H,W;D	W,W;C(F)(W),G;U	G,a2;A	F,96a;I$16,H,K;D	K,K;C(F)(K),F;A	J,H;A	F,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB)
A	m+0(FP),E
A	96a,F;A	88a,K;a2:C(F)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),J
A	32(J),J;A	80a,G;C	72a,F;C	F,(J)(G);A	88a,G;C	76a,F;C	F,(J)(G);Q	a4;a3:I$28,H,H;D	H,H;A$1,J;C	J,(F)(H);A	g,E
C E,r0+16(FP)
Y(Z)
a4:A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn3031(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	H,G;A$21323536,H;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13406(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A$9511182,H;A$21324724,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11119(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a1;AE$1,E;j	a0;A$-1,E;Q	a3;a0:A	G,E;A$9257369,H;A$10,J;A$8707918,G;A$1,F
C	l1+12(FP),K
A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn11939(SB);C 40a,E
A	m+0(FP),E
C	40(E),M;N	M,a1;A$9247308,H;A$13,J;A$8707918,G;A$1,F
C	l1+12(FP),K
A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn11939(SB);C 40a,E
A	m+0(FP),E
C	40(E),M;N	M,a1;A$9196266,H;A$24,J;A$1,G;A$1,F
C	l1+12(FP),K
A E,8a;S(H,J),16a;A G,24a;S(F,K),32a;O ·gcasmFwdFn11936(SB);C 40a,E
A	m+0(FP),E
C	40(E),M;N	M,a1;A$9227013,H;A$35,J;A$2,G;A$1,F
C	l1+12(FP),K
A E,8a;S(H,J),16a;A G,24a;S(F,K),32a;O ·gcasmFwdFn11936(SB);C 40a,E
A	m+0(FP),E
C	40(E),M;N	M,a1;A$8663311,H;A$16,J;A$2081,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn10983(SB)
A	m+0(FP),E
C	40(E),F;N	F,a1;A$8663311,H;A$16,J;A$2082,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn10982(SB)
A	m+0(FP),F
C	40(F),F;U	F,a2;a1:A	g,E
C E,r0+16(FP)
Y(Z)
a2:A	g,E;a3:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn30526(SB),$80-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),W;C	96(E),f;V	f,W,f;R$65536,f;AN	a0;O Hp0(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),f;V$32,W,W;C	W,80(E);I$424,H,W;D	W,W;C(f)(W),W;C	W,60a;I$56,W,T;D	T,T;A	T,64a;C(f)(T),X;N	X,a1;I$428,H,K;D	K,K;C(f)(K),K;I$12,K,K;D	K,K;C(f)(K),K;q	56(E),(M,P);s	P,K;AB	a9;I	K<<4,M,K;q(K),(K,v);A	Ty4(SB),M;s	M,K;j	a8
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
A(v),G;I$16,W,J;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a2;U	E,a5;A	32(G),f;A	64a,W;A$1,T;C	T,(f)(W);A	G,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	60a,W;A	64a,T;a1:I$316,H,X;D	X,X;I$432,H,c;D	c,c;C(f)(c),c;I$4,c,c;D	c,c;C(f)(c),c;q	56(E),(k,n);C(f)(X),f;s	n,c;AB	a7;I	c<<4,k,X;q(X),(X,v);A	Ty14(SB),c;s	c,X;j	a6;C	f,56a;A(v),T;I$16,W,X;I$60,W,W;A	J,K;A	G,M;A	F,P;A	X,J;A	W,G;A	f,F;O(T)
A	m+0(FP),W
C	40(W),f;U	f,a3;a2:
Y(Z)
a3:A	32(W),E;C	60a,H;I$60,H,H;D	H,H;C(E)(H),H;C	56a,J;R	J,H;AB	a4;A	W,G;Q	a5;a4:A	64a,H;A	g,(E)(H);A	W,G;a5:C	80(G),E;I$32,E,E;C	E,80(G)
Y(Z)
a6:A	X,E;A	c,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn30530(SB),$80-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),W;C	96(E),f;V	f,W,f;R$65536,f;AN	a0;O Hp0(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),f;V$32,W,W;C	W,80(E);I$424,H,W;D	W,W;C(f)(W),W;C	W,60a;I$56,W,T;D	T,T;A	T,64a;C(f)(T),X;N	X,a1;I$428,H,K;D	K,K;C(f)(K),K;I$16,K,K;D	K,K;C(f)(K),K;q	56(E),(M,P);s	P,K;AB	a9;I	K<<4,M,K;q(K),(K,v);A	Ty4(SB),M;s	M,K;j	a8
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
A(v),G;I$16,W,J;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a2;U	E,a5;A	32(G),f;A	64a,W;A$1,T;C	T,(f)(W);A	G,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	60a,W;A	64a,T;a1:I$316,H,X;D	X,X;I$432,H,c;D	c,c;C(f)(c),c;I$8,c,c;D	c,c;C(f)(c),c;q	56(E),(k,n);C(f)(X),f;s	n,c;AB	a7;I	c<<4,k,X;q(X),(X,v);A	Ty14(SB),c;s	c,X;j	a6;C	f,56a;A(v),T;I$16,W,X;I$60,W,W;A	J,K;A	G,M;A	F,P;A	X,J;A	W,G;A	f,F;O(T)
A	m+0(FP),W
C	40(W),f;U	f,a3;a2:
Y(Z)
a3:A	32(W),E;C	60a,H;I$60,H,H;D	H,H;C(E)(H),H;C	56a,J;R	J,H;AB	a4;A	W,G;Q	a5;a4:A	64a,H;A	g,(E)(H);A	W,G;a5:C	80(G),E;I$32,E,E;C	E,80(G)
Y(Z)
a6:A	X,E;A	c,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn30534(SB),$80-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),W;C	96(E),f;V	f,W,f;R$65536,f;AN	a0;O Hp0(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),f;V$32,W,W;C	W,80(E);I$424,H,W;D	W,W;C(f)(W),W;C	W,60a;I$56,W,T;D	T,T;A	T,64a;C(f)(T),X;N	X,a1;I$428,H,K;D	K,K;C(f)(K),K;I$20,K,K;D	K,K;C(f)(K),K;q	56(E),(M,P);s	P,K;AB	a9;I	K<<4,M,K;q(K),(K,v);A	Ty4(SB),M;s	M,K;j	a8
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
A(v),G;I$16,W,J;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a2;U	E,a5;A	32(G),f;A	64a,W;A$1,T;C	T,(f)(W);A	G,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	60a,W;A	64a,T;a1:I$316,H,X;D	X,X;I$432,H,c;D	c,c;C(f)(c),c;I$12,c,c;D	c,c;C(f)(c),c;q	56(E),(k,n);C(f)(X),f;s	n,c;AB	a7;I	c<<4,k,X;q(X),(X,v);A	Ty14(SB),c;s	c,X;j	a6;C	f,56a;A(v),T;I$16,W,X;I$60,W,W;A	J,K;A	G,M;A	F,P;A	X,J;A	W,G;A	f,F;O(T)
A	m+0(FP),W
C	40(W),f;U	f,a3;a2:
Y(Z)
a3:A	32(W),E;C	60a,H;I$60,H,H;D	H,H;C(E)(H),H;C	56a,J;R	J,H;AB	a4;A	W,G;Q	a5;a4:A	64a,H;A	g,(E)(H);A	W,G;a5:C	80(G),E;I$32,E,E;C	E,80(G)
Y(Z)
a6:A	X,E;A	c,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn30594(SB),$16-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),E;I$312,H,J;D	J,J;C(E)(J),K;R$0,K;AS	a0;D	F,F;C(E)(F),F;A	g,M;Q	a1;a0:
Y(Z)
a1:I$112,H,P;D	P,P;C(E)(P),P;U	P,a2;I	M<<2,F,K;D	K,K;I	M<<2,G,W;D	W,W;C(E)(K),K;C(E)(W),W;A	K,f;Q	a4;a2:I$1,M,M;R	M,K;AQ	a1;Q	a0;a3:I$1,W,W;a4:D	W,T;d(E)(T),T;I$1,K,X;D	X,X;t	T,(E)(X);D	K,X;t	T,(E)(X);I$2,K,K;I	P,f,T;R	T,K;Af	a3;C(E)(J),K;Q	a2

TEXT ·Fn30764(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;U	H,a0;U	J,a0;A	32(E),E;I$4,H,G;D	G,G;C(E)(G),F;I$12,J,K;D	K,K;C(E)(K),K;Ag	F,K,K;D	H,H;C(E)(H),M;I$8,J,P;D	P,P;C(E)(P),P;Ag	M,P,P;I	K->63,K,K;I$32768,K,K;Ak$16,K,K;I	P->63,P,P;I$32768,P,P;I	P>>16,K,K;C	K,(E)(G);I$4,J,G;D	G,G;C(E)(G),G;Ag	F,G,G;D	J,J;C(E)(J),J;Ag	M,J,J;I	G->63,G,G;I$32768,G,G;Ak$16,G,G;I	J->63,J,J;I$32768,J,J;I	J>>16,G,J;C	J,(E)(H);a0:
Y(Z)

TEXT ·Fn30936(SB),$16-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;D	H,J;C(E)(J),J;I$176,J,G;D	G,G;d(E)(G),G;AU$3,G,a0;I$56,H,G;D	G,G;C(E)(G),G;I$70,J,F;D	F,F;AH(E)(F),F;Ag	G,F,F;I$60,H,K;D	K,K;I	F->63,F,F;I$32768,F,F;Ak$16,F,F;I$32,F,F;w$-64,F,F;C	F,(E)(K);I$72,J,F;D	F,F;AH(E)(F),F;Ag	G,F,F;I$64,H,K;D	K,K;I	F->63,F,F;I$32768,F,F;Ak$16,F,F;I$32,F,F;w$-64,F,F;C	F,(E)(K);I$74,J,J;D	J,J;AH(E)(J),J;Ag	G,J,J;I$68,H,H;D	H,H;I	J->63,J,J;I$32768,J,J;Ak$16,J,J;I$32,J,J;w$-64,J,J;C	J,(E)(H);a0:
Y(Z)

TEXT ·Fn30976(SB),$112-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	ag;a0:A	32(E),F;V$32,G,G;C	G,80(E);I$40,H,G;D	G,G;C(F)(G),K;D	K,K;C(F)(K),K;U	K,a3
A	E,m+0(FP)
A	G,96a;D	H,K;C(F)(K),K;I$552,K,M;D	M,M;I$96,K,K;D	K,K;C(F)(K),K;I$4,K,K;D	K,K;C(F)(M),M;C(F)(K),K;N	K,a1;A	g,H;Q	a7;a1:I$16,K,P;D	P,P;C(F)(P),P;N	P,a2;A	g,H;Q	a7;a2:C	M,84a;C	K,92a;C	P,80a;I$20,K,W;Q	a5;a3:C	80(E),H;I$32,H,H;C	H,80(E)
Y(Z)
a4:A	G,E;A	K,W;a5:C	W,88a;D	W,G;C(F)(G),G;C	G,76a;D	G,G;C(F)(G),G;I$8,G,G;D	G,G;C(F)(G),H;A$8657792,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a6;C	88a,K;I$4,K,K;C	92a,M;C	80a,P;I	P<<2,M,W;I$20,W,W;R	K,W;AV	a4;A	G,E;A	96a,G;C	84a,M;A	g,H;Q	a7;a6:A	G,E;A	96a,G;C	84a,M;C	76a,H;a7:U	H,ab;U	M,ab;D	M,K;C(F)(K),K;U	K,ab;q	56(E),(F,M);s	M,K;AB	af;I	K<<4,F,F;q(F),(F,v);A	Ty9(SB),K;s	K,F;j	ae;A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a9;A	32(J),G;N	E,a8;A	J,E;A	G,F;A	96a,G;Q	ab;a8:A	96a,F;C(G)(F),K;D	K,K;I$8,E,M;D	M,M;C(G)(M),M;q	56(J),(P,W);C(G)(K),H;s	W,M;AB	ad;I	M<<4,P,G;q(G),(E,v);A	Ty3(SB),G;s	G,E;j	ac;A(v),G;A	J,E;O(G)
A	m+0(FP),J
C	40(J),G;U	G,aa;a9:
Y(Z)
aa:A	32(J),F;A	J,E;A	96a,G;ab:C(F)(G),H;D	H,H;C	g,(F)(H);Q	a3;ac:A	G,H;A	Ty1(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);af:O	Tbnd(SB);ag:Q	ag

TEXT ·Fn3098(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;N	H,a0;A$27981276,H;a0:C	H,96a;A	32(E),J;I$4,H,G;D	G,G;C(J)(G),G;R$31,G;AV	a1;A	·_consts+176(SB),F;I	G<<2,F,G;D	G,G;C(J)(G),J;Q	a9;a1:I$128,G,F;R$8,F;AV	a2;A	·_consts+184(SB),F;I	G<<2,F,G;D	G,G;C(J)(G),J;Q	a9;a2:V$65536,G,F;R$34,F;AV	a3;A	·_consts+192(SB),F;I	G<<2,F,G;D	G,G;C(J)(G),J;Q	a9;a3:A$65792,F;V	F,G,F;R$32,F;AV	a4;A	·_consts+200(SB),F;I	G<<2,F,G;D	G,G;C(J)(G),J;Q	a9;a4:A$66048,F;V	F,G,F;R$13,F;AV	a5;A	·_consts+208(SB),F;I	G<<2,F,G;D	G,G;C(J)(G),J;Q	a9;a5:A$66304,F;V	F,G,F;R$21,F;AV	a6;A	·_consts+216(SB),F;I	G<<2,F,G;D	G,G;C(J)(G),J;Q	a9;a6:A$66560,F;V	F,G,F;R$8,F;AV	a7;A	·_consts+224(SB),F;I	G<<2,F,G;D	G,G;C(J)(G),J;Q	a9;a7:w$-2,G,F;A$66816,K;R	K,F;j	a8;A	·_consts+232(SB),F;I	G<<2,F,G;D	G,G;C(J)(G),J;Q	a9;a8:A$9160398,J;a9:
A	E,m+0(FP)
C	J,108a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	96a,F;D	F,F;C(G)(F),F;U	F,aa;I$16,F,P;D	P,P;C(G)(P),P;I$20,F,H;A$9614983,G;A$2,F;C	108a,K;A	E,M;A	J,E;A	P,J;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn13786(SB);C 40a,E
A	m+0(FP),P
C	40(P),P;N	P,ab
C E,r0+16(FP)
Y(Z)
aa:C	E,104a;I$28,E,G;w$-8,G,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,ac;ab:A	g,E
C E,r0+16(FP)
Y(Z)
ac:A	32(J),F;I$16,E,K;D	K,K;C	104a,G;C	G,(F)(K);I$8,E,K;D	K,K;A	g,(F)(K);D	E,K;A$94489280513,M;A	M,(F)(K);U	G,ad;C	E,100a;A	F,112a;I$20,E,H;A	J,E;C	108a,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);C	100a,E;C	104a,G;A	112a,F;ad:I	G,E,H;I$20,H,H;D	H,H;t	g,(F)(H)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn31101(SB),$112-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	ag;a0:A	32(E),F;V$32,G,G;C	G,80(E);I$40,H,G;D	G,G;C(F)(G),K;D	K,K;C(F)(K),K;U	K,a3
A	E,m+0(FP)
A	G,96a;D	H,K;C(F)(K),K;I$320,K,M;D	M,M;I$96,K,K;D	K,K;C(F)(K),K;I$4,K,K;D	K,K;C(F)(M),M;C(F)(K),K;N	K,a1;A	g,H;Q	a7;a1:I$16,K,P;D	P,P;C(F)(P),P;N	P,a2;A	g,H;Q	a7;a2:C	M,84a;C	K,92a;C	P,80a;I$20,K,W;Q	a5;a3:C	80(E),H;I$32,H,H;C	H,80(E)
Y(Z)
a4:A	G,E;A	K,W;a5:C	W,88a;D	W,G;C(F)(G),G;C	G,76a;D	G,G;C(F)(G),G;I$8,G,G;D	G,G;C(F)(G),H;A$8657792,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,a6;C	88a,K;I$4,K,K;C	92a,M;C	80a,P;I	P<<2,M,W;I$20,W,W;R	K,W;AV	a4;A	G,E;A	96a,G;C	84a,M;A	g,H;Q	a7;a6:A	G,E;A	96a,G;C	84a,M;C	76a,H;a7:U	H,ab;U	M,ab;D	M,K;C(F)(K),K;U	K,ab;q	56(E),(F,M);s	M,K;AB	af;I	K<<4,F,F;q(F),(F,v);A	Ty9(SB),K;s	K,F;j	ae;A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a9;A	32(J),G;N	E,a8;A	J,E;A	G,F;A	96a,G;Q	ab;a8:A	96a,F;C(G)(F),K;D	K,K;I$8,E,M;D	M,M;C(G)(M),M;q	56(J),(P,W);C(G)(K),H;s	W,M;AB	ad;I	M<<4,P,G;q(G),(E,v);A	Ty3(SB),G;s	G,E;j	ac;A(v),G;A	J,E;O(G)
A	m+0(FP),J
C	40(J),G;U	G,aa;a9:
Y(Z)
aa:A	32(J),F;A	J,E;A	96a,G;ab:C(F)(G),H;D	H,H;C	g,(F)(H);Q	a3;ac:A	G,H;A	Ty1(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);af:O	Tbnd(SB);ag:Q	ag

TEXT ·Fn31119(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$16,H,F;D	F,F;C(G)(F),F;U	F,a0;I$20,H,H;D	H,H;C(G)(H),H;AF$1,F,$31,K;A	g,E;Q	a2;a0:A	g,E
C E,r0+16(FP)
Y(Z)
a1:A	P,K;a2:I	K<<4,H,M;D	M,M;C(G)(M),M;R	M,J;u	a8;AV	a3;A	K,F;a3:Ad	a4;I$1,K,E;a4:V	E,F,P;D	P,P;V	M,J,M;I	K,M,K;I	P>>1,E,M;R	K,E;Ad	a5;A	M,P;Q	a6;a5:A	M,P;A	K,M;a6:R	K,F;Ad	a7;A	M,P;a7:R	F,E;Af	a1;Q	a0;a8:I$1,K,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn3115(SB),$144-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),K;C	K,100a;V$16,K,M;A	32(E),P;C	M,80(E);AU$31,G,a0;D	F,J;A$15,G;C	G,(P)(J);Q	a6;a0:
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
I$1,G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn35525(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;A	32(G),W
C	l3+20(FP),P
D	P,f;A	f,128a;C	g,(W)(f);C	100a,f;V$4,f,T;D	T,T;A	T,120a;C	g,(W)(T)
C	l0+8(FP),T
I$12,T,X;D	X,X;A	X,112a;C(W)(X),X;I$4,T,T;D	T,T;A	T,104a;AA(W)(T),W;w$2,W,W;V$4,f,f;R$0,W;A$29,W;z	NE,W,X,J;A	E,H
C	l1+12(FP),F
C	l2+16(FP),K
A$-1,M;A	G,E;A	f,G;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;C P,40a;O ·gcasmFwdFn35784(SB)
A	m+0(FP),E
A	32(E),W;A	120a,f;C(W)(f),f;AE$1,f;Ah	a4;A	104a,J;AA(W)(J),G;A	G,F;AU$4,F,a4;A	112a,K;C(W)(K),K;w$2,G,M;R$0,M;A$29,M;z	NE,M,K,K;AE$1,f;j	a3
C	l0+8(FP),H
I$16,H,M;D	M,M;C(W)(M),M;AU$1,F,a1;I$6,H,M;a1:R$0,K;AS	a2;A	M,P;Q	ae;a2:A	M,K;Q	ad;a3:R	f,K;z	GT,f,K,K;Q	aa;a4:A	128a,J;C(W)(J),J;R$0,J;AQ	a5;A	g,H;Q	a9;a5:
C	l0+8(FP),H
a6:A E,8a;C H,16a;O ·gcasmFwdFn35503(SB)
A	m+0(FP),J
C	40(J),G;U	G,a8;a7:A	g,E
C E,r0+24(FP)
Y(Z)
a8:A	J,E;A$-1,H;a9:C	100a,J;C	J,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
aa:R$1023,K;AQ	ab;w$31,G,G;AO	K<<5,G,G
C	l0+8(FP),H
Q	ac;ab:
C	l0+8(FP),H
I$8,H,M;D	M,M;C	K,(W)(M);AO$-32,F,G;ac:A$65519,F;w	F,G,G;AH	G,(W)(J);Q	a4;ad:V	K,M,M;SBFX$1,M,$31,K;Q	aa;ae:D	M,f;AA(W)(f),f;U	f,af;I$2,M,M;I	K<<1,P,f;R	M,f;AV	ae;A	P,K;Q	ad;af:A	P,K;Q	ad

TEXT ·Fn31200(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$16,H,F;D	F,F;C(G)(F),F;U	F,a0;I$20,H,H;D	H,H;C(G)(H),H;AF$1,F,$31,K;A	g,E;Q	a2;a0:A	g,E
C E,r0+16(FP)
Y(Z)
a1:A	K,F;A	P,K;a2:I	K<<3,H,M;D	M,P;C(G)(P),P;R	P,J;u	a9;Af	a3;I$1,K,E;a3:AB	a4;A	K,F;Q	a5;a4:A	F,M;A	K,F;A	M,K;a5:I	K,E,M;V	P,J,P;I	F,P,F;AF$1,M,$31,M;R	F,E;Ad	a6;A	M,P;Q	a7;a6:A	M,P;A	F,M;a7:R	F,K;Ad	a8;A	M,P;a8:R	E,K;AV	a1;Q	a0;a9:I$4,M,H;D	H,H;AA(G)(H),H;I$1,H,H;w$65535,H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn3153(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
V$32,G,J;C	J,80(E);A	g,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),J
C	l0+8(FP),G
I$28,G,F;D	F,F;C(J)(F),F;U	F,a1;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),J;N	J,a4;Q	a6;a1:I$16,G,G;D	G,G;C(J)(G),J;C	J,68a;V$16,J,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),F;C	68a,K;V$8,K,K;D	K,K;C(F)(K),H;U	H,a3;I$64,H,G;D	G,G;C(F)(G),G;I$12,G,G;D	G,G;C(F)(G),G;U	G,a2;q	56(E),(F,K);s	K,G;AB	a8;I	G<<4,F,G;q(G),(G,v);A	Ty10(SB),F;s	F,G;j	a7;A(v),G
C	l1+12(FP),J
O(G)
A	m+0(FP),G
C	40(G),F;N	F,a4;A	G,H;Q	a6;a2:I$72,H,H;D	H,H;A(F)(H),H
C	l1+12(FP),J
I$8,J,G;D	G,G;A$4,K;C	K,(F)(G);D	J,J;A	H,(F)(J);A	E,H;Q	a6;a3:A	g,H;A$8641336,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;U	K,a5;a4:
Y(Z)
a5:A	F,H;a6:C	80(H),E;I$32,E,E;C	E,80(H)
Y(Z)
a7:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn31600(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;D	H,G;C(J)(G),G;U	G,a1;I$12,H,H;D	H,H;C(J)(H),H;R$0,G;AQ	a0;A	g,F;Q	a5;a0:A	H,E;A	g,F;Q	a3;a1:A	g,E
C E,r0+16(FP)
Y(Z)
a2:I$4,H,H;a3:D	H,K;C(J)(K),K;N	K,a4;I$1,F,F;R	F,G;j	a2;A	E,H;A	G,F;Q	a5;a4:A	E,H;a5:AW$5,F,G;I	F<<2,H,H;D	H,H;V	F<<2,G,G;C(J)(H),H;AM$0,H,a6;Q	a8;a6:A	G,E
C E,r0+16(FP)
Y(Z)
a7:AF$4,H,$28,H;a8:A	·_consts+2064(SB),F;w$15,H,K;I	K<<2,F,F;D	F,F;C(J)(F),F;I	F,G,G;U	K,a7;Q	a6

TEXT ·Fn31621(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;R$0,J;AS	a2;A	32(E),F;D	H,K;C(F)(K),M;R	M,J;AN	a0;I$12,H,M;D	M,M;C(F)(M),M;A	g,H;Q	a4;a0:C	g,(F)(K);I$8,H,K;D	K,K;C	g,(F)(K);I$4,H,K;D	K,K;C(F)(K),K;R$0,K;AS	a1;AW$2,K,G;U	G,a1;I$12,H,K;D	K,K;C(F)(K),H;A	g,J;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);a1:
Y(Z)
a2:
Y(Z)
a3:A	P,H;a4:I	J<<2,M,P;D	P,P;C(F)(P),P;D	M,W;C	P,(F)(W);I$4,M,M;I$1,H,P;C(F)(K),W;V	J,W,f;R	P,f;AQ	a3;V	H,W,P;V$1,P,P;R$0,P;AS	a6;AW$2,P,G;U	G,a5
C	J,l1+12(FP)
A	F,80a;A	K,72a;A	M,H;A	g,J;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB)
C	l1+12(FP),J
A	80a,F;A	72a,K;a5:C(F)(K),W;a6:V	J,W,E;C	E,(F)(K);Q	a2

TEXT ·Fn31681(SB),$64-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a9;a0:A	32(E),F;V$32,G,G;C	G,80(E);D	J,G;C(F)(G),K;R$0,K;AS	a1;A	E,G;AI	g,F1;Q	a6;a1:I$140,H,K;D	K,K;d(F)(K),M;AM$0,M,a5;D	H,M;C(F)(M),M;I$124,M,M;D	M,M;C(F)(M),F;q	56(E),(M,P);s	P,F;AB	a8;I	F<<4,M,F;q(F),(F,v);A	Ty10(SB),M;s	M,F;j	a7
A	E,m+0(FP)
C	H,l0+8(FP)
A	G,48a;A	K,40a;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a4;A	32(G),E;A	48a,H;C(E)(H),J;R$0,J;AS	a2;AI	g,F1;Q	a6;a2:A	40a,J;d(E)(J),F;A	F,K;A$20,M;w	F,M,F;R$4,F;A$-10,F;A$-12,M;z	EQ,F,M,F;w	K,F,F;AO$1,F,F;t	F,(E)(J);C(E)(H),H;R$0,H;AS	a3;AI	g,F1;Q	a6;a3:
C	l0+8(FP),H
A	E,F;A	G,E;Q	a5;a4:AI	g,F0
AI F0,r0+16(FP)
Y(Z)
a5:I$128,H,H;D	H,H;AI(F)(H),F1;A	E,G;a6:C	80(G),E;I$32,E,E;C	E,80(G);AI	F1,F0
AI F0,r0+16(FP)
Y(Z)
a7:A	F,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:AR$0;Q	a9

TEXT ·Fn3179(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),F;I$28,J,K;D	K,K;C(F)(K),K;R$1,K;j	a3
C	H,l0+8(FP)
C	G,l2+16(FP)
I$16,J,K;D	K,K;I$56,J,M;D	M,M;d(F)(M),M;C(F)(K),K;C	K,80a;I$48,J,P;R$6,M;j	a0;D	P,J;C(F)(J),J;Q	a1;a0:C	P,84a;A	P,H;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;U	E,a2;C	80a,K;A	E,J;A	G,E;a1:C	J,76a;V$8,K,H;A E,8a;C H,16a;O ·gcasmFwdFn3105(SB)
A	m+0(FP),E
C	40(E),J;N	J,a5;C	80a,F;V$56,F,H;C	76a,F;I$20,F,G
C	l0+8(FP),J
A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn3180(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;A	32(F),H
C	l2+16(FP),J
I$8,J,J;D	J,J;R$0,E;A$3,E;A$2,G;z	NE,E,G,E;C	E,(H)(J)
Y(Z)
a2:A	G,E;A$9,H;A$1,J;A$4,G;C	84a,F;Q	a4;a3:A$1,H;A	H,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A$1,H;A	g,J;A	g,G;A	g,F;a4:A	F,K;A	G,F;A	g,G;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a5
Y(Z)
a5:
Y(Z)

TEXT ·Fn31806(SB),$96-40
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C	80(E),F;C	96(E),K;V	K,F,K;A	32(E),M;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:V$32,F,F;C	F,80(E);AM$31,G,a1;D	G,F;A$2643056798,K;Ag	K,F,F;Ak$35,F,F;A$13,K;Aq	F,G,K,G;Q	a2;a1:MVN	G,K;D	K,P;A$2643056798,W;Ag	W,P,P;MVN	P>>35,W;Ak$35,P,P;A$13,f;AZ	f,P,P;V	K,P,K;I$12,K,G;C	W,F;a2:D	H,K;C(M)(K),K;I$228,K,K;D	K,K;C(M)(K),K;q	56(E),(M,P);C	J,W;I	W,F,F;s	P,K;AB	a7;I	K<<4,M,K;q(K),(K,v);A	Ty9(SB),M;s	M,K;j	a6
A	E,m+0(FP)
A	F,80a;C	G,76a;A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a5;C	E,72a;A	80a,H;AM$63,H,a3;A	H,E;A$4,H;Am H,gcasmdivs280;Al$1,H;u gcasmdivs280;An H,E,E;B gcasmdivd280;gcasmdivs280:STP(E,H),8a;O Hp236(SB);A 24a,E;gcasmdivd280:Q	a4;a3:I$1,H,E;A$4,H;Am H,gcasmdivs296;Al$1,H;u gcasmdivs296;An H,E,E;B gcasmdivd296;gcasmdivs296:STP(E,H),8a;O Hp236(SB);A 24a,E;gcasmdivd296:V$1,E,E;a4:
A	m+0(FP),H
C	80(H),J;I$32,J,J;C	J,80(H);C	76a,H;AW$5,H,J;V	H<<1,J,H;D	H,H;A	80a,J;A$365,G;MADD	J,H,G,H;C	72a,J;I	J,H,H;I	H,E,H;V$1,H,E
A E,r0+32(FP)
Y(Z)
a5:A	g,E
A E,r0+32(FP)
Y(Z)
a6:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:AR$0;Q	a8

TEXT ·Fn31849(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;A	32(E),K;R$65536,F;AN	a0;O Hp0(SB);Q	ae;a0:V$32,G,G;C	G,80(E);R	H,J;j	a1;A$1,H;Q	a9;a1:D	H,G;C(K)(G),G;V$4,G,G;D	G,G;C(K)(G),G;I$4,G,G;D	G,G;C(K)(G),G;D	J,F;C(K)(F),F;V$4,F,F;D	F,F;C(K)(F),F;I$4,F,F;D	F,F;C(K)(F),F;R	G,F;j	a8;I$76,H,G;D	G,G;C(K)(G),G;N	G,a2;A	g,H;Q	a9;a2:I$76,J,F;D	F,F;D	G,M;C(K)(M),M;I$20,M,M;D	M,M;C(K)(M),M;q	56(E),(P,W);C(K)(F),F;s	W,M;AB	ad;I	M<<4,P,K;q(K),(K,v);A	Ty4(SB),M;s	M,K;j	ac
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
A(v),K;A	G,H;A	F,J;O(K)
A	m+0(FP),G
C	40(G),F;N	F,a5;N	E,a3;A	G,E;A	g,H;Q	a9;a3:A	32(G),F
C	l0+8(FP),K
I$80,K,M;D	M,M;C(F)(M),H;N	H,a4;A	G,E;A	g,H;Q	a9;a4:
C	l1+12(FP),M
I$80,M,P;D	P,P;D	H,W;C(F)(W),W;I$12,W,W;D	W,W;C(F)(W),W;q	56(G),(f,T);C(F)(P),J;s	T,W;AB	ab;I	W<<4,f,F;q(F),(E,v);A	Ty4(SB),F;s	F,E;j	aa;A(v),F;A	G,E;O(F)
A	m+0(FP),G
C	40(G),F;U	F,a6;a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:N	E,a7;A	G,E;A	g,H;Q	a9;a7:A	32(G),H
C	l0+8(FP),J
I$88,J,J;D	J,J;C(H)(J),J
C	l1+12(FP),F
I$88,F,F;D	F,F;C(H)(F),H;R	J,H;AG	EQ,H;A	G,E;Q	a9;a8:A	g,H;a9:C	80(E),J;I$32,J,J;C	J,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
aa:A	F,H;A	Ty1(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);ae:AR$0;Q	ae

TEXT ·Fn31870(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	ab;a0:A	32(E),K;V$16,F,M;C	M,80(E);I$76,H,M;D	M,M;C(K)(M),M;U	M,a1;I$140,M,M;D	M,M;d(K)(M),M;V$4,F,P;D	P,P;C	g,(K)(P);AF$4,M,$4,M;AM$0,M,a2;A	g,H;Q	a6;a1:V$4,F,M;D	M,M;C	g,(K)(M);a2:D	H,M;C(K)(M),P;I$112,P,P;D	P,P;C(K)(P),K;q	56(E),(P,W);s	W,K;AB	aa;I	K<<4,P,K;q(K),(K,v);A	Ty5(SB),P;s	P,K;j	a9
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,40a;A	M,48a;A(v),K;V$4,F,G;C	G,44a;A	g,J;O(K)
A	m+0(FP),F
C	40(F),K;N	K,a4;N	E,a3;A	F,E;C	40a,F;A	g,H;Q	a6;a3:A	32(F),K;A	48a,M;C(K)(M),M;I$112,M,M;D	M,M;C(K)(M),K;q	56(F),(M,P);s	P,K;AB	a8;I	K<<4,M,K;q(K),(E,v);A	Ty5(SB),H;s	H,E;j	a7;A(v),K;A	F,E
C	l0+8(FP),H
A$1,J;C	44a,G;O(K)
A	m+0(FP),F
C	40(F),K;U	K,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:R$0,E;AG	NE,H;A	F,E;C	40a,F;a6:C	F,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a7:A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	K,E;A	P,H;A	Ty1(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:AR$0;Q	ab

TEXT ·Fn31901(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;D	J,K;D	H,M;C(F)(M),M;I$4,M,P;D	P,P;AA(F)(P),P;C(F)(K),K;A	P,W;AU$0,W,a0;I$4,K,H;D	H,H;AA(F)(H),H;A	H,F;Q	a3;a0:I$4,K,W;D	W,W;AA(F)(W),W;A	W,f;AU$0,f,a1;A	g,F;Q	a3;a1:I$8,M,f;D	f,f;C(F)(f),f;I$8,K,T;D	T,T;C(F)(T),T;AH	P,X;AF$5,X,$27,c;AH	W,W;AF$5,W,$27,k;R$0,X;z	LT,f,c,f;R$0,W;z	LT,T,k,T;R	f,T;u	a2;A	g,F;Q	a3;a2:I$16,K,T;D	T,T;C(F)(T),T;w$2,W,W;I$6,K,K;I$16,M,X;D	X,X;C(F)(X),F;w$2,P,P;I$6,M,M;I	f,f,G;R$0,W;z	NE,K,T,J;R$0,P;z	NE,M,F,H;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E;R$0,E;AG	EQ,F;a3:w$1,F,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn32007(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;Ah	a0
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;V$32,G,G;C	G,80(E);D	H,G;A$25840664,K;C	K,(F)(G);A	g,J;Q	a3;a0:O Hp0(SB);a1:AR$0;Q	a1;a2:I$8,J,J;a3:C	J,44a;I	H,J,G;I$4,G,K;D	K,K;C(F)(K),M;U	M,a4;D	M,P;C(F)(P),P;I$4,P,P;D	P,P;C(F)(P),F;q	56(E),(P,W);s	W,F;AB	aa;I	F<<4,P,F;q(F),(F,v);A	Ty3(SB),P;s	P,F;j	a9;C	G,40a;A	K,48a;A(v),J;A	M,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a6;A	32(E),F;A	48a,G;C	g,(F)(G)
C	l0+8(FP),H
C	44a,J;C	40a,G;a4:I$8,G,G;D	G,G;C(F)(G),K;U	K,a5;D	K,M;C(F)(M),M;I$4,M,M;D	M,M;C(F)(M),F;q	56(E),(M,P);s	P,F;AB	a8;I	F<<4,M,F;q(F),(F,v);A	Ty3(SB),M;s	M,F;j	a7;A	G,48a;A(v),J;A	K,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a6;A	32(E),F;A	48a,G;C	g,(F)(G)
C	l0+8(FP),H
C	44a,J;a5:R$200,J;j	a2;C	80(E),J;I$32,J,J;C	J,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A	F,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,E;A	P,H;A	Ty1(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);AR$0

TEXT ·Fn32108(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;U	J,a3;A	32(E),E;I$16,H,G;D	G,G;C(E)(G),G;R$0,G;AQ	a3;I$12,H,H;D	H,H;C(E)(H),G;I$4,G,F;D	F,F;C(E)(F),F;R$0,F;AS	a3;I$16,G,G;D	G,G;C(E)(G),G;V$1,F,K;I	K<<2,G,G;D	G,G;C(E)(G),K;I	K,J,K;C	K,(E)(G);V$2,F,G;C(E)(H),H;R$1,F;j	a0;A	g,F;Q	a2;a0:I$4,H,F;D	F,F;C(E)(F),F;R	G,F;AQ	a1;A	g,F;Q	a2;a1:I$16,H,F;D	F,F;C(E)(F),F;I	G<<2,F,F;D	F,F;C(E)(F),F;a2:AM$31,G,a3;I$4,H,K;D	K,K;C(E)(K),K;R	G,K;AS	a3;I$16,H,H;D	H,H;C(E)(H),H;I	G<<2,H,H;D	H,H;I	J,F,J;C	J,(E)(H);a3:
Y(Z)

TEXT ·Fn32244(SB),$64-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),K;C	96(E),M;V	M,K,M;R$65536,M;AN	a0;O Hp0(SB);Q	ac;a0:A	32(E),M;V$16,K,P;C	P,80(E);D	F,F;C(M)(F),W;R$0,W;AS	a1;A	g,H;Q	a8;a1:D	H,W;C(M)(W),W;I$228,W,W;D	W,W;C(M)(W),M;q	56(E),(W,f);s	f,M;AB	ab;I	M<<4,W,M;q(M),(M,v);A	Ty9(SB),W;s	W,M;j	aa
A	E,m+0(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	K,40a;C	P,44a;A	F,48a;A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a9;A	32(J),H;C	40a,G;V$8,G,F;D	F,F;C	g,(H)(F);C	44a,K;D	K,K;A	g,(H)(K);A	·_consts+2072(SB),M;A	48a,P;C(H)(P),W;C(H)(M),M;R$0,W;AQ	a4;I$8,M,W;D	W,W;C(H)(W),W;R	W,E;Ah	a2;V	W,E,W;I$4,M,f;D	f,f;C(H)(f),f;R	W,f;AS	a2;D	M,M;C(H)(M),M;I	W<<2,M,M;D	M,M;C(H)(M),M;N	M,a3;a2:A$1,M;C	M,(H)(P);Q	a4;a3:w$255,M,W;C	W,(H)(F);V$12,G,W;D	W,W;AF$8,M,$8,f;C	f,(H)(W);SBFX$16,M,$16,W;A$2147483391,f;AE	f,M;A$-1,M;z	EQ,M,W,M;C	M,(H)(K);a4:C(H)(P),M;R$0,M;AS	a5;A	J,E;A	G,K;A	g,H;Q	a8;a5:C(H)(K),K
C	l1+12(FP),M
R	K,M;u	a6;A	J,E;A	G,K;A$1,H;Q	a8;a6:V$12,G,K;D	K,K;C(H)(K),K;V$1,K,K
C	l2+16(FP),M
R	K,M;u	a7;A	J,E;A	G,K;A$1,H;Q	a8;a7:C(H)(F),H;A	J,E;A	G,K;a8:C	K,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a9:A	g,E
C E,r0+24(FP)
Y(Z)
aa:A	M,E;A	W,H;A	Ty1(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:AR$0;Q	ac

TEXT ·Fn32268(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
t(E),AP;A$284,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a2;A	32(J),G;N	E,a0
C	l0+8(FP),E
D	E,H;C	g,(G)(H)
C	l2+16(FP),H
D	H,H;C(G)(H),J;R$0,J;AQ	a4;A$7,J;C	J,(G)(H)
C E,r0+24(FP)
Y(Z)
a0:C	E,88a;D	E,F;A	F,96a;A$25842336,K;C	K,(G)(F);I$4,E,H;C	H,92a;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn32068(SB);C 24a,E
A	m+0(FP),E
A	32(E),J;C	88a,G;I$280,G,F;D	F,F;C	g,(J)(F);I$148,G,F;D	F,F;t	g,(J)(F);I$144,G,F;D	F,F;A$8,K;C	K,(J)(F);I$140,G,F;D	F,F;I$152,G,K;C	K,(J)(F);I$136,G,F;D	F,F;t	g,(J)(F)
C	l0+8(FP),F
D	F,K;C	G,(J)(K);A	96a,M;A$25849244,P;C	P,(J)(M)
C	l2+16(FP),M
D	M,P;C(J)(P),P;R$0,P;AS	a1;A	F,E;Q	a4;a1:A	K,96a;I$132,G,P;D	P,P;C(J)(P),J;C	92a,H
C	l1+12(FP),G
A$49,F;A	M,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn32077(SB);C 40a,E
A	m+0(FP),E
C	40(E),M;N	M,a2;A	32(E),P;A	96a,W;C(P)(W),H
C	l1+12(FP),W
I$8,W,f;D	f,f;C(P)(f),f;I$4,W,W;D	W,W;AH(P)(W),P;AF$5,P,$27,W;R$0,P;z	LT,f,W,K;A$4099,J;A	g,G;A$-1,F
C	l2+16(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn32096(SB)
A	m+0(FP),P
C	40(P),P;U	P,a3;a2:A	g,E
C E,r0+24(FP)
Y(Z)
a3:
C	l0+8(FP),E
a4:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn324(SB),$16-40
L
A m+0(FP),E
A l0+8(FP),H
A l1+16(FP),J
A l2+24(FP),G
t(E),AP;A$-6640827866535438581,F;SMULH	F,H,F;I	F,H,F;ASR$6,F,K;V	H->63,K,K;ASR$8,F,F;V	H->63,F,F;A$100,M;MSUB	M,H,K,K;A$400,M;MSUB	M,H,F,F;TST$3,H;j	a1;Am	K,a0;A$9854368,H;Q	a2;a0:As	F,a1;A$9854368,H;Q	a2;a1:A$9854432,H;a2:A	32(E),M;I	J<<2,H,H;D	H,H;C(M)(H),H;ASR$63,K,J;A$100,M;w	J,M,J;I	K,J,J;ASR$63,F,K;A$400,M;w	K,M,K;I	F,K,F;I	J,G,G;I	J>>2,G,J;AF$1,F,$15,G;A$2748779070,F;Ag	F,G,G;Ak$37,G,G;UBFIZ$1,G,$31,G;V	G,J,J;I	H,J,H;I$6,H,J;A$5270498306774157605,G;SMULH	G,J,G;ASR$1,G,G;V	J->63,G,J;I	J,H,H;V	J<<3,H,H;I$6,H,J;ASR$63,J,J;w$7,J,J;I	H,J,H;I$6,H,E
A E,r0+32(FP)
Y(Z)

TEXT ·Fn32433(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$56,H,F;D	F,F;d(G)(F),K;R$1,K;j	a4;I$52,H,K;D	K,K;C(G)(K),M;R$0,M;AQ	a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
A	F,96a;A	K,88a;C	M,76a;A$2,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a3;C	E,72a;A	32(J),F
C	l0+8(FP),K
I$48,K,M;D	M,M;A	M,80a;C(F)(M),H;C	H,68a;C	76a,G;U	G,a0;A	E,F;A	J,E;A	H,K;A	F,H;A	K,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);C	72a,E;C	68a,H
A	m+0(FP),J
C	76a,G
C	l0+8(FP),K
A	80a,M;a0:A$1,F;V	G,F,F;U	F,a1;I	E,G,H;A	J,E;A	g,J;A	F,G;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);C	68a,H
A	m+0(FP),J
a1:A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),J
C	40(J),G;N	G,a3;A	32(J),G;A	88a,E;A$2,H;C	H,(G)(E);A	80a,E;C	72a,H;C	H,(G)(E)
C	l0+8(FP),H
C	l1+12(FP),J
A	96a,F;a2:A$1,E;t	E,(G)(F);I$48,H,E;D	E,E;C(G)(E),E;D	E,E;t	J,(G)(E)
Y(Z)
a3:
Y(Z)
a4:I$48,H,E;D	E,E;A(G)(E),H;w$-16,H,H;C	J,J;AO	H,J,H;A	H,(G)(E)
Y(Z)

TEXT ·Fn32543(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),M;C	80(E),P;C	P,92a;V$16,P,W;C	W,80(E);I$84,J,W;D	W,W;d(M)(W),W;AM$0,W,a0;I$80,J,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn35514(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,aa;A	G,M;C	92a,G;Q	ac;a0:
C	H,l0+8(FP)
V$4,P,W;D	W,W;A	W,112a;C	g,(M)(W);I$16,J,H;C	H,96a;I$24,J,W;D	W,W;C(M)(W),J;V$4,P,F;A	G,K;A	g,G;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn35199(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;N	P,aa;C	96a,J;R	J,E;u	a9;A	32(M),J;C	92a,G;V$8,G,F;D	F,F;C	E,(J)(F)
C	l0+8(FP),K
I$4,K,P;D	P,P;D	K,W;V$8,G,f;D	f,f;A	112a,T;C(J)(T),T;A$8,X;AH	X,(J)(P);A$26254004,X;C	X,(J)(W);C(J)(f),H;N	H,a1;A$2,E;AH	E,(J)(P);Q	a8;a1:AE$1,T;Ah	a2;u	a4;I	T<<1,H,E;D	E,E;AA(J)(E),E;U	E,a3;a2:A$1,E;AH	E,(J)(P);I$12,K,E;D	E,E;A	g,(J)(E);Q	a8;a3:A$8,E;Q	a5;a4:A	F,112a;A	P,104a;C	H,100a;A	M,E;A E,8a;C H,16a;O ·gcasmFwdFn35766(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;A	104a,F;AA(G)(F),K;C	100a,H;A	J,M;A	F,P;A	E,T;A	G,J;A	K,E;C	92a,G;A	112a,F
C	l0+8(FP),K
a5:R$1023,T;AQ	a6;w$31,E,E;AO	T<<5,E,E;Q	a7;a6:I$8,K,W;D	W,W;C	T,(J)(W);AO$-32,E,E;a7:I$16,K,W;D	W,W;C	H,(J)(W);AH	E,(J)(P);I$12,K,E;D	E,E;I$1,T,H;C	H,(J)(E);a8:C(J)(F),E;V$12,G,H;D	H,H;C	E,(J)(H);Q	ac;a9:A	M,E
C	l0+8(FP),H
A$3,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn35508(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,ab;aa:
Y(Z)
ab:C	92a,G;A	F,M;ac:C	G,80(M)
Y(Z)

TEXT ·Fn32574(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	af;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;V$32,G,G;C	G,80(E);D	H,G;A$25857312,K;C	K,(F)(G);I$4,H,G;D	G,G;C(F)(G),G;U	G,a1;D	G,K;C(F)(K),K;I$4,K,K;D	K,K;C(F)(K),F;q	56(E),(K,M);s	M,F;AB	ae;I	F<<4,K,F;q(F),(F,v);A	Ty3(SB),K;s	K,F;j	ad;A(v),J;A	G,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),F
C	l0+8(FP),H
a1:I$8,H,G;D	G,G;C(F)(G),G;U	G,a2;D	G,K;C(F)(K),K;I$4,K,K;D	K,K;C(F)(K),F;q	56(E),(K,M);s	M,F;AB	ac;I	F<<4,K,F;q(F),(F,v);A	Ty3(SB),K;s	K,F;j	ab;A(v),J;A	G,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),F
C	l0+8(FP),H
a2:I$12,H,G;D	G,G;C(F)(G),G;U	G,a3;D	G,K;C(F)(K),K;I$4,K,K;D	K,K;C(F)(K),F;q	56(E),(K,M);s	M,F;AB	aa;I	F<<4,K,F;q(F),(F,v);A	Ty3(SB),K;s	K,F;j	a9;A(v),J;A	G,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),F
C	l0+8(FP),H
a3:I$16,H,G;D	G,G;C(F)(G),G;U	G,a6;D	G,K;C(F)(K),K;I$4,K,K;D	K,K;C(F)(K),F;q	56(E),(K,M);s	M,F;AB	a8;I	F<<4,K,F;q(F),(F,v);A	Ty3(SB),K;s	K,F;j	a7;A(v),J;A	G,H;O(J)
A	m+0(FP),J
C	40(J),G;U	G,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	J,E
C	l0+8(FP),H
a6:C	80(E),J;I$32,J,J;C	J,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a7:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn32630(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;I$12,H,G;D	G,G;t	g,(J)(G);I$8,H,G;D	G,G;A$25858472,F;C	F,(J)(G);I$4,H,G;D	G,G;A$25858428,F;C	F,(J)(G);D	H,G;A$25858376,F;C	F,(J)(G);I$44,H,H;A E,8a;C H,16a;O ·gcasmFwdFn31830(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a0;A	g,E
C E,r0+16(FP)
Y(Z)
a0:A	32(J),H
C	l0+8(FP),E
I$116,E,J;D	J,J;C	g,(H)(J);I$68,E,J;D	J,J;A$40,G;C	G,(H)(J);I$64,E,J;D	J,J;I$73,E,G;C	G,(H)(J);I$268,E,J;D	J,J;A$2,G;AH	G,(H)(J);I$264,E,J;D	J,J;A$26254004,F;C	F,(H)(J);I$188,E,J;D	J,J;AH	G,(H)(J);I$184,E,J;D	J,J;C	F,(H)(J);I$124,E,J;D	J,J;AH	G,(H)(J);I$120,E,J;D	J,J;C	F,(H)(J);I$72,E,J;D	J,J;AH	g,(H)(J)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn32695(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;I$8,J,M;D	M,M;C(K)(M),P;I$12,J,W;D	W,W;C(K)(W),f;D	G,T;C(K)(T),X;I$8,X,X;D	X,X;C(K)(X),K;q	56(E),(X,c);I	P,f,P;s	c,K;AB	ad;I	K<<4,X,K;q(K),(K,v);A	Ty4(SB),f;s	f,K;j	ac
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
A	M,112a;A	W,104a;C	P,92a;A	T,96a;V$1,P,J;A(v),F;A	G,H;O(F)
A	m+0(FP),G
C	40(G),F;N	F,a4;C	E,80a;A	32(G),F;C	80(G),K;V$16,K,M;C	M,80(G);A	104a,M;C(F)(M),P;U	P,a1;C	K,68a;A	112a,K;C(F)(K),H
C	l1+12(FP),F
I$8,F,F;A	E,J;A	G,E;A	F,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn34595(SB);C 32a,E;C	E,64a
A	m+0(FP),E
A	32(E),F
C	l1+12(FP),K
I$32,K,M;D	M,M;C(F)(M),H;I$32,K,G;C	80a,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn34595(SB);C 32a,E;C	64a,F;AO	F,E,F;AY$255,F;u	a0
A	m+0(FP),G
C	68a,K;Q	a1;a0:
A	m+0(FP),E
A	32(E),F;A	112a,K;C(F)(K),H;A	104a,K;C(F)(K),J;C	68a,F;V$4,F,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn34595(SB);C 32a,E
A	m+0(FP),G
C	68a,K;a1:C	K,80(G);A	G,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l3+20(FP),G
A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn32696(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),G;A	104a,F;C(G)(F),K;U	K,a9
C	l3+20(FP),M
D	M,P;C(G)(P),P;R$0,P;AQ	a8;A	112a,P;C(G)(P),W;I	K,W,K;V$1,K,K;C	92a,J;C	80a,W;I	W,J,f;V$1,f,f;R	K,f;u	a7;A	96a,K;C(G)(K),K;I$8,K,K;D	K,K;C(G)(K),G;q	56(E),(K,f);s	f,G;AB	ab;I	G<<4,K,G;q(G),(G,v);A	Ty4(SB),H;s	H,G;j	aa;A(v),G
C	l2+16(FP),H
O(G)
A	m+0(FP),G
C	40(G),F;N	F,a4;C	80a,F;R	F,E;u	a6;C	E,76a;A	32(G),K;C	80(G),M;V$16,M,P;C	P,80(G);V	F,E,J;A	104a,F;C(K)(F),P;U	P,a3;C	J,72a;C	M,88a;A	112a,F;C(K)(F),H
C	l1+12(FP),F
I$8,F,F;A	G,E;A	F,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn34595(SB);C 32a,E;C	E,84a
A	m+0(FP),E
A	32(E),F
C	l1+12(FP),K
I$32,K,M;D	M,M;C(F)(M),H;I$32,K,G;C	72a,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn34595(SB);C 32a,E;C	84a,F;AO	F,E,F;AY$255,F;u	a2
A	m+0(FP),G
C	88a,M;Q	a3;a2:
A	m+0(FP),E
A	32(E),F;A	112a,K;C(F)(K),H;A	104a,K;C(F)(K),J;C	88a,F;V$4,F,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn34595(SB);C 32a,E
A	m+0(FP),G
C	88a,M;a3:C	M,80(G);A	G,E
C	l0+8(FP),H
C	l1+12(FP),J
C	l3+20(FP),G
A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn32696(SB)
A	m+0(FP),F
C	40(F),F;U	F,a5;a4:A	g,E
C E,r0+24(FP)
Y(Z)
a5:C	76a,E
C E,r0+24(FP)
Y(Z)
a6:A	F,E
C E,r0+24(FP)
Y(Z)
a7:A	W,E
C E,r0+24(FP)
Y(Z)
a8:C	80a,E
C E,r0+24(FP)
Y(Z)
a9:C	80a,E
C E,r0+24(FP)
Y(Z)
aa:A	G,E;A	Ty1(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	K,E;A	f,H;A	Ty1(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);AR$0

TEXT ·Fn32916(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;R	H,J;u	a8;A	32(E),G;D	H,F;C(G)(F),F;V$4,F,F;D	F,F;C(G)(F),F;I$4,F,F;D	F,F;C(G)(F),F;D	J,K;C(G)(K),K;V$4,K,K;D	K,K;C(G)(K),K;I$4,K,K;D	K,K;C(G)(K),K;R	F,K;u	a0;A	g,H;Q	a7;a0:I$4,H,F;D	F,F;C(G)(F),F;I$4,J,K;D	K,K;C(G)(K),K;R	F,K;u	a1;A	g,H;Q	a7;a1:I$8,H,F;D	F,F;C(G)(F),F;I$8,J,K;D	K,K;C(G)(K),K;R	F,K;u	a2;A	g,H;Q	a7;a2:I$12,H,F;D	F,F;C(G)(F),F;I$12,J,K;D	K,K;C(G)(K),K;R	F,K;u	a3;A	g,H;Q	a7;a3:I$16,H,F;D	F,F;C(G)(F),F;I$16,J,K;D	K,K;C(G)(K),K;R	F,K;u	a4;A	g,H;Q	a7;a4:I$20,H,F;D	F,F;C(G)(F),F;I$20,J,K;D	K,K;C(G)(K),K;R	F,K;u	a5;A	g,H;Q	a7;a5:I$24,H,F;D	F,F;C(G)(F),F;I$24,J,K;D	K,K;C(G)(K),K;R	F,K;u	a6;A	g,H;Q	a7;a6:I$28,H,H;D	H,H;C(G)(H),H;I$28,J,J;D	J,J;C(G)(J),J;R	H,J;AG	EQ,H;a7:A	H,E
C E,r0+16(FP)
Y(Z)
a8:A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn32980(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	aa;a0:A	32(E),F;V$32,G,G;C	G,80(E);D	H,G;C(F)(G),G;V$4,G,G;D	G,G;C(F)(G),G;I$4,G,G;D	G,G;C(F)(G),G;D	J,K;C(F)(K),K;V$4,K,K;D	K,K;C(F)(K),K;I$4,K,K;D	K,K;C(F)(K),K;R	G,K;u	a1;A	E,G;A	g,E;Q	a5;a1:I$4,H,G;D	G,G;C(F)(G),G;I$4,J,K;D	K,K;C(F)(K),K;R	G,K;u	a2;A	E,G;A	g,E;Q	a5;a2:I$8,H,G;D	G,G;C(F)(G),G;I$8,J,K;D	K,K;C(F)(K),K;R$0,G;AG	EQ,G;R$0,K;AG	NE,K;R	K,G;j	a3;A	E,G;A	g,E;Q	a5;a3:I$12,J,G;D	G,G;I$12,H,K;D	K,K;C(F)(G),J;C(F)(K),H;N	H,a4;R$0,J;AG	EQ,H;Q	a6;a4:D	H,G;C(F)(G),G;I$12,G,G;D	G,G;C(F)(G),G;q	56(E),(F,K);s	K,G;AB	a9;I	G<<4,F,G;q(G),(G,v);A	Ty4(SB),F;s	F,G;j	a8
A	E,m+0(FP)
A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a7;a5:A	E,H;A	G,E;a6:C	80(E),J;I$32,J,J;C	J,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a7:A	g,E
C E,r0+16(FP)
Y(Z)
a8:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:AR$0;Q	aa

TEXT ·Fn3320(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	aa;a0:A	32(E),F;V$32,G,G;C	G,80(E);I$16,H,G;D	G,G;A	·_consts+240(SB),K;C(F)(K),K;I$292,K,K;D	K,K;C(F)(K),K;q	56(E),(M,P);C(F)(G),G;s	P,K;AB	a9;I	K<<4,M,F;q(F),(F,v);A	Ty9(SB),K;s	K,F;j	a8
A	E,m+0(FP)
C	H,l0+8(FP)
A(v),J;A	G,H;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a3;C	E,68a;A	E,H;A	J,E
C	l0+8(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn13604(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),F
C	l0+8(FP),K
V$8,K,K;D	K,K;C(F)(K),H;U	H,a2;D	H,G;C(F)(G),G;I$12,G,G;D	G,G;C(F)(G),G;q	56(E),(F,K);s	K,G;AB	a7;I	G<<4,F,G;q(G),(G,v);A	Ty9(SB),F;s	F,G;j	a6;A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a3;U	E,a1;A	32(J),H;C	68a,G;V$8,G,F;D	F,F;C	E,(H)(F);Q	a5;a1:A	J,E;A	g,H;A$8684670,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a3;A	F,J;C	68a,G;Q	a5;a2:A	g,H;A$8684699,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;U	K,a4;a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:A	F,J;C	68a,G;a5:C	80(J),H;I$32,H,H;C	H,80(J);A	G,E
C E,r0+16(FP)
Y(Z)
a6:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:AR$0;Q	aa

TEXT ·Fn33409(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;I$24,H,G;D	G,G;C(J)(G),F;I$28,H,H;D	H,H;C(J)(H),H;R	F,H;j	a0;A$-1,P;Q	a2;a0:I$2,F,K;C	K,(J)(G);D	F,M;AA(J)(M),M;A	M,P;N	H,a1;U	P,a3;a1:w$64512,M,M;A$55296,W;R	W,M;j	a2;R	K,H;u	a2;D	K,H;AA(J)(H),H;w$64512,H,K;A$56320,M;R	M,K;j	a2;I$4,F,F;C	F,(J)(G);I	P<<10,H,H;A$56613888,J;V	J,H,P;a2:A	P,E
C E,r0+16(FP)
Y(Z)
a3:C	g,(J)(G);A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn33529(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	aa;a0:A	32(E),K;V$32,F,F;C	F,80(E);D	G,F;C(K)(F),M;R$0,M;AQ	a2;w$-256,J,M;R$256,M;u	a1;A$1,M;C	M,(K)(F);Q	a2;a1:I$88,H,M;D	M,M;C	J,(K)(M);a2:C(K)(F),M;R$0,M;AQ	a7;V$258,J,M;R$2,M;AV	a7;I$356,H,M;D	M,M;C(K)(M),P;N	P,a7
A	E,m+0(FP)
A	F,80a;A	M,72a;C	g,(K)(F);I$284,H,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn34212(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;A	32(G),F;A	72a,K;C	E,(F)(K);A	80a,M;C(F)(M),M;R$0,M;AQ	a3;A	G,E;Q	a7;a3:U	E,a6;D	E,M;C(F)(M),M;I$4,M,M;D	M,M;C(F)(M),F;q	56(G),(M,P);s	P,F;AB	a9;I	F<<4,M,F;q(F),(F,v);A	Ty3(SB),H;s	H,F;j	a8;A(v),J;A	E,H;A	G,E;O(J)
A	m+0(FP),J
C	40(J),G;U	G,a5;a4:
Y(Z)
a5:A	32(J),F;A	J,G;A	72a,K;a6:C	g,(F)(K);A	G,E;a7:C	80(E),H;I$32,H,H;C	H,80(E)
Y(Z)
a8:A	F,E;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn33658(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),J;C	96(E),G;V	G,J,G;R$65536,G;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),G;V$32,J,J;C	J,80(E);D	H,J;A$25886316,F;C	F,(G)(J);A$28249056,H;A E,8a;C H,16a;O ·gcasmFwdFn35368(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),G
C	l0+8(FP),F
I$4,F,K;D	K,K;C(G)(K),M;U	M,a5;I$4,M,P;D	P,P;C(G)(P),W;R$1,W;AQ	a4;D	M,P;C(G)(P),H;U	H,a1;D	H,M;C(G)(M),M;I$4,M,M;D	M,M;C(G)(M),G;q	56(E),(M,P);s	P,G;AB	a7;I	G<<4,M,G;q(G),(G,v);A	Ty3(SB),M;s	M,G;j	a6;A	K,48a;A(v),J;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),J;A	48a,G;C(J)(G),M;a1:A	M,H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),J;U	J,a3;a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:A	32(E),G;Q	a5;a4:V$1,W,J;C	J,(G)(P);a5:A	·_consts+2080(SB),J;C(G)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn37808(SB)
A	m+0(FP),J
C	80(J),G;I$32,G,G;C	G,80(J)
C	l0+8(FP),E
C E,r0+16(FP)
Y(Z)
a6:A	G,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn33659(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),J;C	96(E),G;V	G,J,G;R$65536,G;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),G;V$32,J,J;C	J,80(E);D	H,J;A$25886316,F;C	F,(G)(J);A$28249056,H;A E,8a;C H,16a;O ·gcasmFwdFn35368(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),G
C	l0+8(FP),F
I$4,F,K;D	K,K;C(G)(K),M;U	M,a3;I$4,M,P;D	P,P;C(G)(P),W;R$1,W;AQ	a2;D	M,P;C(G)(P),H;U	H,a1;D	H,M;C(G)(M),M;I$4,M,M;D	M,M;C(G)(M),G;q	56(E),(M,P);s	P,G;AB	a7;I	G<<4,M,G;q(G),(G,v);A	Ty3(SB),M;s	M,G;j	a6;A	K,48a;A(v),J;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),J;A	48a,G;C(J)(G),M;a1:A	M,H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),G;Q	a3;a2:V$1,W,J;C	J,(G)(P);a3:A	·_consts+2080(SB),J;C(G)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn37808(SB)
A	m+0(FP),E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),J
C	40(J),G;U	G,a5;a4:
Y(Z)
a5:C	80(J),E;I$32,E,E;C	E,80(J)
Y(Z)
a6:A	G,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn33712(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
AI l2+16(FP),F0
C l3+24(FP),G
t(E),AP;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn34199(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a0;U	E,a1;A	32(J),P;I$4,E,W;D	W,W;C(P)(W),W;R$0,W;AS	a1
AI	l2+16(FP),F0
A	g,H;Q	a4;a0:A	g,E
C E,r0+32(FP)
Y(Z)
a1:A	J,E
C	l3+24(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn35503(SB)
A	m+0(FP),J
C	40(J),J;N	J,a0;a2:
C	l3+24(FP),E
C E,r0+32(FP)
Y(Z)
a3:A	f,H;a4:AU$31,H,a5;A	g,f;Q	a7;a5:R	W,H;Ah	a6;A	g,f;Q	a7;a6:I$12,E,f;D	f,f;C(P)(f),f;I	H<<2,f,f;D	f,f;C(P)(f),f;a7:I$8,f,T;D	T,T;AI(P)(T),F1;Aa	F0,F1;AV	a8;I$16,f,T;D	T,T;AI(P)(T),F1;Aa	F1,F0;BMI	a9;a8:I$1,H,f;R	f,W;AQ	a3;Q	a1;a9:D	f,W
C	l3+24(FP),H
I$4,H,f;D	f,f;d(P)(f),T;C(P)(W),F;AU$0,T,aa;A$2,W;AH	W,(P)(f);aa:I$8,H,W;D	W,W;C(P)(W),W;AH(P)(f),P;AF$5,P,$27,f;R$0,P;z	LT,W,f,G;A	J,E;A	g,J;A	g,K;A$-1,M;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn35518(SB);C 40a,E
A	m+0(FP),P
C	40(P),P;U	P,a2;Q	a0

TEXT ·Fn3374(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	G,68a;V$80,G,F;C	F,80(E);R$0,J;AS	a0;A	J,H;A$8897031,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn3101(SB)
A	m+0(FP),G
C	40(G),F;N	F,a5;A	g,H;Q	a7;a0:
C	H,l0+8(FP)
C	F,72a;A E,8a;O ·gcasmFwdFn166(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a5;C	68a,G;V$72,G,F;A	32(H),K;D	E,M;D	F,F;C(K)(M),M;C	M,(K)(F);N	M,a1;V$68,G,M;D	M,M;C	g,(K)(M);Q	a2;a1:A	F,80a;A	H,E;A	M,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),J
A	32(J),K;C	68a,G;V$68,G,F;D	F,F;C	E,(K)(F);A	J,H;A	80a,F;a2:A(K)(F),F;C	72a,J;D	J,M;A	F,(K)(M);V$64,G,G;C	G,76a;A	H,E;A	G,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn35523(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),G;C	68a,F;V$60,F,K;D	K,K;d(G)(K),G;t	G,67a;AU$0,G,a3;A$1,H;A$9551156,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn3101(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;Q	a4;a3:C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn33567(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a5
C	l0+8(FP),H
A	E,G;A	J,E;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn31676(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;a4:C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a6;a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:d	67a,H;AY$1,H;AG	EQ,H;A	J,G;a7:C	68a,J;C	J,80(G);A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn33966(SB),$112-12
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;A$5,H;A$22007,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn33793(SB)
A	m+0(FP),E
C	40(E),G;N	G,a0;A$56,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a0;A	32(J),M;U	E,a5;D	E,P;C	g,(M)(P)
C	l0+8(FP),K
D	K,W;C(M)(W),f;R$0,f;AQ	a4;C	E,84a;A	P,96a;A	W,88a;I$4,E,H;C	H,80a;A	J,E;A$20619,J;A$20620,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn35243(SB)
A	m+0(FP),M
C	40(M),P;U	P,a1;a0:
Y(Z)
a1:A	32(M),E;A	88a,H;C(E)(H),H;R$0,H;AS	a2;A	96a,H;C	84a,J;A$20621,F;Q	a3;a2:A	96a,H;C	80a,J;C	J,(E)(H);C	84a,J;I$20,J,G;D	G,G;A$20621,F;C	F,(E)(G);a3:A	H,P;A	E,M;A	J,E;a4:A	·_consts+2088(SB),H;C	E,(M)(H);C(M)(P),E;I$20,E,E;D	E,E;A$20621,H;C	H,(M)(E)
Y(Z)
a5:
C	l0+8(FP),E
D	E,E;A$7,H;C	H,(M)(E);A	·_consts+2088(SB),E;C	g,(M)(E)
Y(Z)

TEXT ·Fn33980(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a7;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,64a;A	32(E),F;V$160,G,K;C	K,80(E);V$152,G,K;C	K,76a;V$128,G,M;D	M,M;A	g,(F)(M);V$132,G,M;D	M,M;t	g,(F)(M);V$140,G,M;D	M,M;A$4294967321,P;A	P,(F)(M);V$120,G,M;D	M,M;A	g,(F)(M);V$112,G,M;D	M,M;A	g,(F)(M);V$104,G,M;D	M,M;A$4785074604081152,P;A	P,(F)(M);V$144,G,M;D	M,M;V$100,G,P;C	P,(F)(M);V$148,G,G;D	G,G;A$26253776,M;C	M,(F)(G);D	K,G;A$26253720,K;C	K,(F)(G);A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn35438(SB);C 24a,E
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),G
C	l0+8(FP),F
I$80,F,K;D	K,K;C(G)(K),M;R$0,M;AS	a1;A	K,80a;A	g,H;A	g,J;Q	a4;a1:C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a2;C	64a,H;C	H,80(J)
C	l1+12(FP),E
C E,r0+16(FP)
Y(Z)
a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:C	72a,M;I$4,M,H;A	F,J
C	l0+8(FP),F
a4:I$76,F,M;D	M,M;C(G)(M),M;I	M,H,M;D	M,M;C(G)(M),M;D	M,P;C(G)(P),P;I$64,P,P;D	P,P;C(G)(P),G;q	56(E),(P,W);s	W,G;AB	a6;I	G<<4,P,G;q(G),(G,v);A	Ty4(SB),P;s	P,G;j	a5;C	H,72a;C	J,68a;A(v),G;A	M,H;C	76a,J;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a2
C	l1+12(FP),H
A	E,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn35434(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),G;C	68a,F;I$1,F,F;A	80a,K;C(G)(K),M;R	F,M;AQ	a3;Q	a1;a5:A	G,E;A	P,H;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn34028(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C	80(E),K;C	96(E),M;V	M,K,M;R$65536,M;AN	a0;O Hp0(SB);Q	aa;a0:
A	E,m+0(FP)
C	K,76a;A	32(E),M;V$64,K,P;C	P,84a;C	P,80(E);I$84,H,W;D	W,W;C(M)(W),f;AU$31,f,a1;A	g,H;Q	a3;a1:I$88,H,T;D	T,T;C(M)(T),X;R	f,X;j	a2;A	g,H;Q	a3;a2:D	J,c;C(M)(c),c;I$20,c,c;D	c,c;C(M)(c),M;q	56(E),(c,k);s	k,M;AB	a9;I	M<<4,c,M;q(M),(M,v);A	Ty8(SB),H;s	H,M;j	a8
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
A	W,96a;A	T,88a;A(v),K;A	J,H;A	f,J;A	X,G;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),M;A	88a,K;C(M)(K),K;A	96a,P;C(M)(P),P;V	P,K,K
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	84a,P;A	K,H;C	76a,K;a3:V$60,K,W;D	W,W;A$2,f;AH	f,(M)(W);D	P,W;A$26254004,f;C	f,(M)(W);D	J,W;C(M)(W),W;I$16,W,W;D	W,W;C(M)(W),M;q	56(E),(W,f);s	f,M;AB	a7;I	M<<4,W,M;q(M),(M,v);A	Ty8(SB),W;s	W,M;j	a6;C	H,80a;A(v),K;A	J,H;A	G,J;A	F,G;A	P,F;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a5;a4:A	g,E
C E,r0+32(FP)
Y(Z)
a5:C	76a,H;C	H,80(J);C	80a,E
C E,r0+32(FP)
Y(Z)
a6:A	M,E;A	W,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	M,E;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn34029(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C	80(E),K;C	96(E),M;V	M,K,M;R$65536,M;AN	a0;O Hp0(SB);Q	aa;a0:
A	E,m+0(FP)
C	K,76a;A	32(E),M;V$64,K,P;C	P,84a;C	P,80(E);I$76,H,W;D	W,W;C(M)(W),f;AU$31,f,a1;A	g,H;Q	a3;a1:I$80,H,T;D	T,T;C(M)(T),X;R	f,X;j	a2;A	g,H;Q	a3;a2:D	J,c;C(M)(c),c;I$20,c,c;D	c,c;C(M)(c),M;q	56(E),(c,k);s	k,M;AB	a9;I	M<<4,c,M;q(M),(M,v);A	Ty8(SB),H;s	H,M;j	a8
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
A	W,96a;A	T,88a;A(v),K;A	J,H;A	f,J;A	X,G;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;A	32(E),M;A	88a,K;C(M)(K),K;A	96a,P;C(M)(P),P;V	P,K,K
C	l1+12(FP),J
C	l2+16(FP),G
C	l3+20(FP),F
C	84a,P;A	K,H;C	76a,K;a3:V$60,K,W;D	W,W;A$2,f;AH	f,(M)(W);D	P,W;A$26254004,f;C	f,(M)(W);D	J,W;C(M)(W),W;I$16,W,W;D	W,W;C(M)(W),M;q	56(E),(W,f);s	f,M;AB	a7;I	M<<4,W,M;q(M),(M,v);A	Ty8(SB),W;s	W,M;j	a6;C	H,80a;A(v),K;A	J,H;A	G,J;A	F,G;A	P,F;O(K)
A	m+0(FP),E
C	40(E),K;N	K,a4;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a5;a4:A	g,E
C E,r0+32(FP)
Y(Z)
a5:C	76a,H;C	H,80(J);C	80a,E
C E,r0+32(FP)
Y(Z)
a6:A	M,E;A	W,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	M,E;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn34164(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),J;C	J,100a;V$16,J,J;C	J,80(E);A$148,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a0;U	E,a3;C	E,104a;A	E,H;A	J,E
C	l0+8(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn34168(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a0;C	E,108a;A	32(G),F;D	E,K;A$25894216,M;C	M,(F)(K);I$80,E,H
C	l0+8(FP),F
I$80,F,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn35514(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a0;A	32(E),M
C	l0+8(FP),P
I$144,P,P;D	P,P;C(M)(P),P;C	108a,W;I$144,W,W;D	W,W;C	P,(M)(W);C	100a,P;V$4,P,W;D	W,W;A	W,112a;C	g,(M)(W);V$4,P,K;A$20423,H;A$20424,J;A	g,G;A$7,F;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn35242(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;U	P,a1;a0:A	g,E
C E,r0+16(FP)
Y(Z)
a1:A	32(M),H;C	108a,J;I$76,J,J;D	J,J;C	E,(H)(J);A	112a,J;C(H)(J),J;R$0,J;AQ	a2;I$20,E,J;D	J,J;A$22208,G;C	G,(H)(J);a2:C	104a,E;A	M,J;a3:C	100a,H;C	H,80(J)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn3417(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),K;C	80(E),M;C	M,76a;V$16,M,F;C	F,80(E);I$28,H,P;D	P,P;C(K)(P),P;I$24,H,W;D	W,W;d(K)(W),W;V$4,M,f;D	f,f;A	f,80a;C	g,(K)(f);A	·_consts+248(SB),f;C(K)(f),f;V$12,M,T;D	T,T;C	f,(K)(T);D	F,f;V$4,M,M;C	M,(K)(f);I$16,H,K;R$8,W;z	EQ,K,g,J;A	P,H;A$9242667,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a0;AE$1,E;u	a2;A	32(K),J;A	80a,G;C(J)(G),G;D	G,G;C(J)(G),J;V$32,J,H;A	K,E;A E,8a;C H,16a;O ·Fn3098(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a1;a0:
Y(Z)
a1:A	32(J),H
C	l1+12(FP),G
D	G,F;C	E,(H)(F);I$4,E,E;D	E,E;C(H)(E),E;w$64,E,E;I$8,G,G;D	G,G;R$0,E;A$6,E;A$262,F;z	NE,E,F,E;C	E,(H)(G);A	J,K;a2:C	76a,E;C	E,80(K)
Y(Z)

TEXT ·Fn34265(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$8,H,K;D	K,K;d(F)(K),M;U	M,a0
A	E,m+0(FP)
A	K,72a;D	H,J;C(F)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;A	32(E),F
C	l0+8(FP),H
C	l1+12(FP),J
A	72a,K;a0:I$4,J,M;D	M,M;C(F)(M),G;I$4,H,P;D	P,P;C	G,(F)(P);I$8,J,P;D	P,P;d(F)(P),W;t	W,(F)(K);D	J,K;C(F)(K),W;I$9,J,f;R	f,W;j	a1;I$9,H,K;D	H,M;C	K,(F)(M);U	G,a2;A	F,80a;A	K,H;A	f,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB)
C	l0+8(FP),H
C	l1+12(FP),J
A	80a,F;Q	a2;a1:D	H,E;C	W,(F)(E);t	g,(F)(P);A$40,E;C	E,(F)(M);C	f,(F)(K);a2:I$52,J,E;D	E,E;C(F)(E),J;I$52,H,H;D	H,H;C	J,(F)(H);C	g,(F)(E)
Y(Z)
a3:
Y(Z)

TEXT ·Fn34301(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	aa;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;V$32,G,G;C	G,80(E);D	H,G;A$25895844,K;C	K,(F)(G);I$112,H,G;D	G,G;C(F)(G),K;I$12,K,M;D	M,M;C(F)(M),P;V$1,P,W;C	W,(F)(M);R$1,P;AQ	a1;D	K,M;C(F)(M),M;I$4,M,M;D	M,M;C(F)(M),F;q	56(E),(M,P);s	P,F;AB	a9;I	F<<4,M,F;q(F),(F,v);A	Ty3(SB),M;s	M,F;j	a8;A	G,64a;A(v),J;A	K,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),F
C	l0+8(FP),H
A	64a,G;a1:C	g,(F)(G);I$120,H,G;D	G,G;C(F)(G),G;U	G,a2;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn35801(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),F
C	l0+8(FP),H
a2:I$116,H,G;D	G,G;C(F)(G),G;U	G,a3;D	G,K;C(F)(K),K;I$4,K,K;D	K,K;C(F)(K),F;q	56(E),(K,M);s	M,F;AB	a7;I	F<<4,K,F;q(F),(F,v);A	Ty3(SB),K;s	K,F;j	a6;A(v),J;A	G,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a4
C	l0+8(FP),H
a3:A E,8a;C H,16a;O ·gcasmFwdFn34215(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:C	80(J),H;I$32,H,H;C	H,80(J)
C E,r0+16(FP)
Y(Z)
a6:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn34302(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	aa;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;V$32,G,G;C	G,80(E);D	H,G;A$25895844,K;C	K,(F)(G);I$112,H,G;D	G,G;C(F)(G),K;I$12,K,M;D	M,M;C(F)(M),P;V$1,P,W;C	W,(F)(M);R$1,P;AQ	a1;D	K,M;C(F)(M),M;I$4,M,M;D	M,M;C(F)(M),F;q	56(E),(M,P);s	P,F;AB	a9;I	F<<4,M,F;q(F),(F,v);A	Ty3(SB),M;s	M,F;j	a8;A	G,64a;A(v),J;A	K,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),F
C	l0+8(FP),H
A	64a,G;a1:C	g,(F)(G);I$120,H,G;D	G,G;C(F)(G),G;U	G,a2;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn35801(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4;A	32(E),F
C	l0+8(FP),H
a2:I$116,H,G;D	G,G;C(F)(G),G;U	G,a3;D	G,K;C(F)(K),K;I$4,K,K;D	K,K;C(F)(K),F;q	56(E),(K,M);s	M,F;AB	a7;I	F<<4,K,F;q(F),(F,v);A	Ty3(SB),K;s	K,F;j	a6;A(v),J;A	G,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a4
C	l0+8(FP),H
a3:A E,8a;C H,16a;O ·gcasmFwdFn34215(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a4;A	E,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),J
C	40(J),G;U	G,a5;a4:
Y(Z)
a5:C	80(J),E;I$32,E,E;C	E,80(J)
Y(Z)
a6:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn34369(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),W;C	80(E),f;V$16,f,T;C	T,80(E);V$4,f,T;D	T,T;A	T,112a;C	g,(W)(T);V$8,f,X;D	X,X;A	X,104a;C	g,(W)(X);D	H,c;I$8,H,k;D	k,k;d(W)(k),k;C(W)(c),c;U	k,a2;R$1,k;u	a1;R$2,k;u	a0;O Hp0(SB);Q	a9;a0:I$32,H,k;D	k,k;C(W)(k),k;I$4,k,k;D	k,k;C(W)(k),W;R$0,W;A$9844351,k;z	NE,W,k,W;Q	a3;a1:I$23,H,W;Q	a3;a2:A$9844351,W;a3:
A	E,m+0(FP)
C	f,100a;V$8,f,M;V$4,f,P;A	c,H;A	F,K;A	G,F;A	J,G;A	W,J;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;C P,40a;O ·gcasmFwdFn34460(SB);C 48a,E
A	m+0(FP),W
C	40(W),f;N	f,a6;A	32(W),P;A	112a,f;C(P)(f),f;R$0,f;AQ	a5
C	l4+24(FP),H
I$4,H,f;D	f,f;d(P)(f),T;A	104a,X;C(P)(X),M;AU$0,T,a4;A$2,T;AH	T,(P)(f);a4:I$8,H,T;D	T,T;C(P)(T),T;AH(P)(f),P;AF$5,P,$27,f;R$0,P;z	LT,T,f,G;A	g,J;A	E,F;A	g,K;A	W,E;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn35518(SB);C 40a,E
A	m+0(FP),P
C	40(P),W;N	W,a6;Q	a8;a5:A	W,E
C	l4+24(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn35503(SB)
A	m+0(FP),J
C	40(J),G;U	G,a7;a6:
Y(Z)
a7:A	J,P;a8:C	100a,E;C	E,80(P)
Y(Z)
a9:Q	a9

TEXT ·Fn34436(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;A E,8a;C H,16a;O ·gcasmFwdFn35245(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),G
C	l0+8(FP),F
I$52,F,K;D	K,K;C(G)(K),H;U	H,a1;I$8,H,J;D	J,J;d(G)(J),J;U	J,a0;C	H,60a;D	H,J;C(G)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2;C	60a,H;a0:A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),G
C	l0+8(FP),F
a1:I$56,F,K;D	K,K;C(G)(K),M;R$0,M;AS	a3;A	K,64a;A	g,H;A	g,J;Q	a6;a2:
Y(Z)
a3:I$68,F,J;D	J,J;d(G)(J),J;U	J,a4;I$60,F,J;D	J,J;C(G)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),J
C	40(J),J;N	J,a2;a4:
Y(Z)
a5:I$4,H,H;A	P,J;a6:I$60,F,P;D	P,P;C(G)(P),P;I	P,H,P;D	P,P;C(G)(P),P;U	P,a7;D	P,M;C(G)(M),M;I$4,M,M;D	M,M;C(G)(M),G;q	56(E),(M,W);s	W,G;AB	a9;I	G<<4,M,G;q(G),(G,v);A	Ty3(SB),M;s	M,G;j	a8;C	H,56a;C	J,52a;A(v),J;A	P,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),G;A	64a,F;C(G)(F),M;C	56a,H;C	52a,J
C	l0+8(FP),F
A	64a,K;a7:I$1,J,P;R	P,M;AQ	a5;Q	a3;a8:A	G,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a9:O	Tbnd(SB);AR$0

TEXT ·Fn34499(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;D	H,G;C(J)(G),F;R$0,F;AS	a0;A	g,H;Q	a7;a0:A	·_consts+2096(SB),F;C(J)(F),F;R$2,F;u	a1
A	E,m+0(FP)
C	H,l0+8(FP)
A	G,64a;A$28250084,H;A E,8a;C H,16a;O ·gcasmFwdFn35370(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a3;N	E,a2;A	32(J),J;A	64a,G;a1:A	·_consts+2104(SB),H;C(J)(H),H;R$0,H;AS	a5;C	H,(J)(G);Q	a5;a2:A	J,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn34495(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a3;A	32(J),G;A	·_consts+2112(SB),F;C	E,(G)(F);A	J,E;A$15,H;A$22369,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn34999(SB)
A	m+0(FP),E
C	40(E),G;N	G,a3;A	32(E),J;A	64a,G;C(J)(G),G;A	·_consts+2104(SB),F;C	G,(J)(F);A$28250084,H;A E,8a;C H,16a;O ·gcasmFwdFn35371(SB)
A	m+0(FP),J
C	40(J),G;U	G,a4;a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:A	32(J),J;a5:A	·_consts+2112(SB),H;C(J)(H),H;N	H,a6;A	g,H;Q	a7;a6:D	H,H;C(J)(H),H;a7:A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn34607(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a6;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;V$32,G,G;C	G,80(E);D	H,G;A	G,64a;A$25983160,K;C	K,(F)(G);I$764,H,K;D	K,K;C(F)(K),K;U	K,a1;D	K,M;C(F)(M),M;I$4,M,M;D	M,M;C(F)(M),F;q	56(E),(M,P);s	P,F;AB	a5;I	F<<4,M,F;q(F),(F,v);A	Ty3(SB),M;s	M,F;j	a4;A(v),J;A	K,H;O(J)
A	m+0(FP),E
C	40(E),J;N	J,a2
C	l0+8(FP),H
a1:I$612,H,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),J;N	J,a2
C	l0+8(FP),J
I$460,J,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),J;N	J,a2
C	l0+8(FP),J
I$308,J,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),J;N	J,a2
C	l0+8(FP),J
I$156,J,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),J;A	64a,G;A$25983124,F;C	F,(J)(G)
C	l0+8(FP),J
I$4,J,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),E
C	40(E),J;N	J,a2
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),J
C	40(J),G;U	G,a3;a2:
Y(Z)
a3:C	80(J),E;I$32,E,E;C	E,80(J)
Y(Z)
a4:A	F,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:Q	a6

TEXT ·Fn34777(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a7;a0:
A	E,m+0(FP)
C	J,l1+12(FP)
C	G,76a;A	32(E),F;V$16,G,K;C	K,80(E);I$204,H,K;D	K,K;d(F)(K),M;AM$0,M,a1;D	H,M;C(F)(M),M;I$36,M,M;D	M,M;C(F)(M),F;q	56(E),(M,P);s	P,F;AB	a6;I	F<<4,M,F;q(F),(F,v);A	Ty4(SB),M;s	M,F;j	a5
C	H,l0+8(FP)
A	K,80a;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),K;A	·_consts+2120(SB),M;AA(K)(M),M;C	76a,P;V$2,P,W;D	W,W;AH	M,(K)(W);V$2,P,J;A	E,H;A$1,F;A	G,E;A	g,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn35502(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a2;A	32(K),M
C	l0+8(FP),P
I$208,P,W;D	W,W;C(M)(W),W;A	80a,f;AH(M)(f),M;AF$5,M,$27,f;I$200,P,J;R$0,M;z	LT,W,f,F;A	E,H;A	g,G;A	K,E;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn35560(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a4;Q	a2;a1:A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn35503(SB)
A	m+0(FP),J
C	40(J),G;U	G,a3;a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:A	J,K;a4:C	76a,H;C	H,80(K)
C	l1+12(FP),E
C E,r0+16(FP)
Y(Z)
a5:A	F,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn34786(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),K;C	96(E),M;V	M,K,M;R$65536,M;AN	a0;O Hp0(SB);Q	ad;a0:A	32(E),M;V$48,K,P;C	P,80(E);D	H,P;C(M)(P),W;I$24,W,W;D	W,W;C(M)(W),M;q	56(E),(W,f);s	f,M;AB	ac;I	M<<4,W,M;q(M),(M,v);A	Ty5(SB),W;s	W,M;j	ab
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	K,80a;A	P,96a;A(v),K;A	F,G;O(K)
A	m+0(FP),F
C	40(F),K;N	K,a2;N	E,a1;A	g,E;Q	a4;a1:A	32(F),G
C	l1+12(FP),H
D	H,K;C(G)(K),M;I$40,M,M;D	M,M;C(G)(M),G;q	56(F),(M,P);s	P,G;AB	aa;I	G<<4,M,G;q(G),(E,v);A	Ty9(SB),G;s	G,E;j	a9;A	K,88a;A(v),J;A	F,E;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a2;C	E,76a;C	80a,G;V$36,G,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn34399(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a2;A	32(J),G;A	88a,F;C(G)(F),F;I$48,F,F;D	F,F;C(G)(F),G;q	56(J),(F,K);s	K,G;AB	a8;I	G<<4,F,G;q(G),(G,v);A	Ty4(SB),H;s	H,G;j	a7;C	E,84a;A(v),G
C	l1+12(FP),H
A	E,F;A	J,E;A	F,J;O(G)
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),M;A	96a,P;C(M)(P),P;I$28,P,P;D	P,P;C(M)(P),M;q	56(E),(P,W);s	W,M;AB	a6;I	M<<4,P,M;q(M),(M,v);A	Ty6(SB),H;s	H,M;j	a5;A(v),M
C	l0+8(FP),H
C	84a,J;C	76a,G
C	l2+16(FP),F
C	l3+20(FP),K
O(M)
A	m+0(FP),M
C	40(M),P;N	P,a2;C	E,72a;A	M,E;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a3;a2:A	g,E
C E,r0+24(FP)
Y(Z)
a3:A	J,F;C	72a,E;a4:C	80a,H;C	H,80(F)
C E,r0+24(FP)
Y(Z)
a5:A	M,E;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	G,E;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,H;A	Ty1(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	M,E;A	W,H;A	Ty1(SB),J;O	Tsig(SB);ac:O	Tbnd(SB);ad:AR$0;Q	ad

TEXT ·Fn3481(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$112,H,F;D	F,F;A	F,64a;C(G)(F),H;A E,8a;S(H,J),16a;O ·gcasmFwdFn35788(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),F;U	E,a5;A	64a,K;C(F)(K),H;I$40,H,M;D	M,M;C(F)(M),M;I$44,H,P;D	P,P;C(F)(P),P;R	M,P;AS	a0;I$48,H,P;D	P,P;C(F)(P),P;I	M<<1,P,P;D	P,P;AA(F)(P),P;A$55295,W;R	W,P;Ad	a1;a0:A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn35795(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a2;A	32(J),F;A	64a,G;C(F)(G),H;I$40,H,G;D	G,G;C(F)(G),M;A	J,G;A	E,P;a1:
C	l0+8(FP),K
I$116,K,K;D	K,K;C	P,(F)(K);I$28,H,K;D	K,K;C(F)(K),K;R	K,M;AS	a4;I$52,H,K;D	K,K;C(F)(K),K;I$40,K,K;D	K,K;C(F)(K),F;q	56(G),(K,M);s	M,F;AB	a7;I	F<<4,K,F;q(F),(E,v);A	Ty13(SB),F;s	F,E;j	a6;A(v),J;A	G,E;O(J)
A	m+0(FP),J
C	40(J),J;U	J,a3;a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:
C E,r0+16(FP)
Y(Z)
a4:I$32,H,H;D	H,H;A(F)(H),H;D	M,J;I	J,H,E
C E,r0+16(FP)
Y(Z)
a5:
C	l0+8(FP),H
I$116,H,H;D	H,H;A$-1,E;C	E,(F)(H)
C E,r0+16(FP)
Y(Z)
a6:A	F,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);AR$0

TEXT ·Fn34993(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;I$8,H,G;D	G,G;C(J)(G),F;I$16,H,K;D	K,K;C(J)(K),K;R	F,K;AQ	a0;A$65535,P;Q	a1;a0:I$1,F,M;C	M,(J)(G);I$20,H,H;D	H,H;C(J)(H),H;I	F<<1,H,P;D	P,P;AA(J)(P),P;w$64512,P,W;A$55296,f;R	f,W;j	a1;R	M,K;u	a1;I	M<<1,H,H;D	H,H;AA(J)(H),H;w$64512,H,K;A$56320,M;R	M,K;j	a1;I$2,F,F;C	F,(J)(G);I	P<<10,H,H;A$56613888,J;V	J,H,P;a1:A	P,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn35184(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),E;I$75,H,G;D	G,G;t(E)(G),F;A	F,K;a0:R$0,F;AQ	a1;A$7,F;Q	a2;a1:V$1,F,F;a2:I	H,F,M;I$76,M,M;D	M,M;d(E)(M),M;w$255,J,P;R	P,M;j	a0;R$7,F;u	a3;I$1,F,M;Q	a4;a3:A	g,M;a4:R	K,M;j	a7;a5:I	H,F,H;I$76,H,H;D	H,H;t	J,(E)(H)
Y(Z)
a6:A	M,K;A	F,M;A	K,F;a7:I	H,M,K;I$76,K,K;D	K,K;d(E)(K),K;I	H,F,F;I$76,F,F;D	F,F;t	K,(E)(F);R$7,M;u	a8;I$1,M,F;Q	a9;a8:A	g,F;a9:t(E)(G),K;R	K,F;j	a6;A	M,F;Q	a5

TEXT ·Fn35205(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$8,H,F;D	F,F;C(G)(F),F;I$8,J,K;D	K,K;C(G)(K),K;R	F,K;z	GT,F,K,M;R$0,M;AS	a0;I$4,J,J;D	J,J;I$4,H,H;D	H,H;C(G)(J),J;C(G)(H),H;Q	a5;a0:R	F,K;a1:AQ	a2;AG	LT,H;Q	a3;a2:A$-1,E
C E,r0+16(FP)
Y(Z)
a3:A	H,E
C E,r0+16(FP)
Y(Z)
a4:V$1,M,M;I$2,H,H;I$2,J,J;a5:D	H,P;AA(G)(P),P;D	J,W;AA(G)(W),W;R	P,W;AV	a7;Af	a6;R$1,M;j	a4;R	F,K;Q	a1;a6:A$1,E
C E,r0+16(FP)
Y(Z)
a7:A$-1,H;Q	a3

TEXT ·Fn3553(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;C	80(E),M;V$16,M,P;C	P,80(E);I$104,H,P;D	P,P;d(K)(P),W;I$96,H,f;N	W,a7
A	E,m+0(FP)
C	H,l0+8(FP)
C	M,68a;C	f,72a;A	P,96a;V$4,M,P;D	P,P;A	P,88a;C	g,(K)(P);I$80,H,P;D	P,P;C(K)(P),P;C	P,76a;I$8,P,W;D	W,W;C(K)(W),W;I$120,H,f;D	f,f;C(K)(f),J;I$12,P,P;D	P,P;A	P,80a;C(K)(P),G;V$4,M,F;A	W,H;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn35653(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a4;A	32(K),G;A	80a,F;C	E,(G)(F);A	88a,F;C(G)(F),F;R$0,F;AQ	a6
C	l0+8(FP),F
I$84,F,M;D	M,M;d(G)(M),M;R$1,M;j	a2;N	E,a0;A	g,J;Q	a1;a0:D	E,J;C(G)(J),J;a1:A	K,E;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn11471(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a4;A	32(J),G
C	l0+8(FP),F
I$112,F,F;D	F,F;C	E,(G)(F);Q	a3;a2:A	K,J;a3:A	J,E;C	72a,H;C	76a,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn3558(SB)
A	m+0(FP),G
C	40(G),F;U	F,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	G,E;C	68a,M;C	72a,f;Q	a7;a6:A	96a,H;C	g,(G)(H);A	K,E;C	68a,M;C	72a,f;a7:C	M,80(E);A	f,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn35822(SB),$16-24
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;I$80,H,G;D	G,G;A(J)(G),F;AU$63,F,a1;I$60,H,F;D	F,F;C(J)(F),F;I$16,H,K;D	K,K;A(J)(K),M;I	M<<1,F,F;D	F,P;AA(J)(P),P;U	P,a0;I$2,F,F;A	M,E;Q	a4;a0:A	M,E;Q	a2;a1:A	F,E
A E,r0+16(FP)
Y(Z)
a2:I$44,H,K;D	K,K;C	M,(J)(K);A	E,(J)(G);I$28,H,G;D	G,G;C	M,(J)(G);I$8,H,H;D	H,H;C(J)(H),G;w$-3,G,G;C	G,(J)(H);A	E,F;Q	a1;a3:I$2,F,F;A	P,E;a4:I$1,M,M;I$1,E,P;D	F,W;AA(J)(W),W;N	W,a3;A	P,(J)(K);A	P,E;Q	a2

TEXT ·Fn35884(SB),$48-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;AM$31,J,a0;A	32(E),G;I$4,H,F;D	F,F;C(G)(F),K;R	K,J;AN	a0;I$12,H,M;D	M,M;C(G)(M),P;I	J<<2,P,P;D	P,P;V$1,K,K;C(G)(P),P;R	K,J;AB	a1;AW$2,J,K;Q	a5;a0:
Y(Z)
a1:C	K,(G)(F);U	P,a0;I$16,H,F;D	F,F;C(G)(F),G;U	G,a0;q	56(E),(F,K);s	K,G;AB	a3;I	G<<4,F,G;q(G),(G,v);A	Ty3(SB),H;s	H,G;j	a2
A	E,m+0(FP)
A(v),J;A	P,H;O(J)
A	m+0(FP),J
C	40(J),J;U	J,a0
Y(Z)
a2:A	G,E;A	Ty1(SB),J;O	Tsig(SB);a3:O	Tbnd(SB);a4:I$4,K,K;A	W,J;a5:C(G)(M),W;I	W,K,W;I$4,W,f;D	f,f;C(G)(f),f;D	W,W;C	f,(G)(W);I$1,J,W;C(G)(F),f;V$1,f,f;R	W,f;AQ	a4;A	f,K;Q	a1

TEXT ·Fn35956(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;U	H,a2;A	32(E),K;D	H,M;C(K)(M),M;I$48,M,M;D	M,M;AA(K)(M),M;R$2,M;j	a1;U	J,a0;I$4,J,H;D	H,H;C(K)(H),H;R$100,H;j	a9;Q	a7;a0:A$9260606,H;A$9118395,J;A$36,G;A$8399015,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;N	K,a3;O Hp0(SB);Q	a6;a1:A$9560263,H;A$9118395,J;A$35,G;A$8399015,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;N	K,a3;O Hp0(SB);Q	a5;a2:A$9260851,H;A$9118395,J;A$34,G;A$8399015,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;N	K,a3;O Hp0(SB);Q	a4;a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:Q	a4;a5:Q	a5;a6:Q	a6;a7:A	J,E
C E,r0+16(FP)
Y(Z)
a8:A	H,J;a9:I$12,J,H;D	H,H;C(K)(H),H;U	H,aa;I$4,H,J;D	J,J;C(K)(J),J;R$100,J;j	a8;A	H,J;Q	a7;aa:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn36051(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;U	H,a4;U	J,a3;A	32(E),G;D	H,F;d(G)(F),F;V$127,F,K;w$255,K,K;R$162,K;Af	a2;R$58,F;u	a1;R$60,F;u	a1;I	H,J,J;V$1,J,J;D	J,J;d(G)(J),J;V$33,J,J;w$255,J,J;R$93,J;AV	a0;I$1,H,H;Q	a7;a0:A$1,E;Q	a5;a1:A$1,E;Q	a5;a2:A$1,E;Q	a5;a3:A$-1,E;Q	a5;a4:A$-1,E;a5:
C E,r0+16(FP)
Y(Z)
a6:I$1,H,H;A	J,F;a7:V$32,F,J;w$255,J,J;R$95,J;AB	a8;D	H,J;d(G)(J),J;N	J,a6;A	g,E;Q	a5;a8:A$1,E;Q	a5

TEXT ·Fn36096(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;U	H,a1
C	H,l0+8(FP)
U	J,a0;A	32(E),G;A	g,F;Q	a7;a0:A$1,J;A	g,G;Q	a3;a1:A E,8a;O ·gcasmFwdFn36077(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a2;A	32(H),H;D	E,J;A$1,G;C	G,(H)(J);A	g,E
C E,r0+16(FP)
Y(Z)
a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:C	G,76a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;U	E,a5;C	76a,H;U	H,a4;C	E,72a;A	G,80a;A	H,G;A	E,H;A	J,E
C	l0+8(FP),J
A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);C	72a,E;C	76a,H;A	80a,G;a4:I	E,H,H;D	H,H;t	g,(G)(H);Q	a6;a5:A	J,E;A E,8a;O ·gcasmFwdFn36077(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a2;A	32(H),H;D	E,J;A$2,G;C	G,(H)(J);A	g,E
C E,r0+16(FP)
Y(Z)
a6:
C E,r0+16(FP)
Y(Z)
a7:I	H,F,K;D	K,K;d(G)(K),K;U	K,a8;I$1,F,F;R	F,J;j	a7;Q	a9;a8:A	F,J;a9:AE$1,J;j	aa;A	g,E;Q	a6;aa:I$1,J,F;A	J,G;A	F,J;Q	a3

TEXT ·Fn36131(SB),$48-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),F;C	96(E),K;V	K,F,K;A	32(E),M;R$65536,K;AN	a0;O Hp0(SB);Q	ae;a0:V$32,F,F;C	F,80(E);R	J,G;AV	a1;A	g,H;Q	a8;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
A	J,F;Q	a3;a2:A	32(J),M;A	J,E
C	l0+8(FP),H
C	l1+12(FP),F
A	G,J
C	l2+16(FP),G
a3:I$20,H,K;D	K,K;C(M)(K),K;q	56(E),(M,P);s	P,K;AB	ad;I	K<<4,M,K;q(K),(K,v);A	Ty4(SB),M;s	M,K;j	ac;C	J,36a;A(v),F;A	J,H;A	G,J;O(F)
A	m+0(FP),G
C	40(G),F;N	F,a9;w$-33,E,F;V$65,F,F;R$26,F;AB	a4;C	36a,H
C	l1+12(FP),F
Q	a5;a4:V$48,E,F;R$95,E;AG	NE,K;R$9,F;AG	HI,F;AY	F,K;j	a7
C	l1+12(FP),F
C	36a,H;R	H,F;j	a5;R$58,E;Af	a6;a5:A	32(G),K
C	l0+8(FP),M
D	M,P;C(K)(P),K;q	56(G),(P,W);s	W,K;AB	ab;I	K<<4,P,K;q(K),(E,v);A	Ty9(SB),K;s	K,E;j	aa;A(v),J;A	G,E;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a9;C	36a,G;I	E,G,G
C	l2+16(FP),F
R	G,F;AV	a2;A	J,E;A$1,H;Q	a8;a6:A	G,E;A	g,H;Q	a8;a7:A	G,E;A	g,H;a8:C	80(E),J;I$32,J,J;C	J,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a9:A	g,E
C E,r0+24(FP)
Y(Z)
aa:A	K,H;A	Ty1(SB),J;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	K,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);ad:O	Tbnd(SB);ae:Q	ae

TEXT ·Fn36244(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;Ah	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
V$32,G,G;A	32(E),F;C	G,80(E);A	J,G;Q	a3;a0:O Hp0(SB);a1:AR$0;Q	a1;a2:A	32(J),F;C	36a,K;I	K,E,K;A	J,E
C	l0+8(FP),H
C	l1+12(FP),G
A	K,J;a3:D	J,K;d(F)(K),K;N	K,a4;I$12,H,K;D	K,K;C(F)(K),K;R$1,K;u	a7;R$2,K;Ah	a4;I$1,J,M;I$1,K,K;Q	a9;a4:D	H,K;C(F)(K),F;q	56(E),(K,M);s	M,F;AB	a6;I	F<<4,K,F;q(F),(F,v);A	Ty9(SB),K;s	K,F;j	a5;C	J,36a;A(v),G;A	J,H;O(G)
A	m+0(FP),J
C	40(J),G;U	G,a2;A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	80(E),H;I$32,H,H;C	H,80(E);V	G,J,E
C E,r0+16(FP)
Y(Z)
a8:I$1,M,M;a9:D	M,P;d(F)(P),P;N	P,a4;V$1,K,K;R$2,K;AQ	a8;Q	a7

TEXT ·Fn36245(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C	80(E),K;C	96(E),M;V	M,K,M;R$65536,M;AN	a0;O Hp0(SB);Q	a9;a0:
A	E,m+0(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	K,36a;V$16,K,M;A	32(E),P;C	M,80(E);A$-208,H;Q	a2;a1:A	32(K),P;I$8,M,H;A	K,E
C	l1+12(FP),J
C	l2+16(FP),G
C	36a,K;a2:A	·_consts+2128(SB),M;I	H,M,M;D	M,M;C(P)(M),M;V$4,K,W;D	W,W;C	M,(P)(W);A	·_consts+2136(SB),f;I	H,f,f;D	f,f;q	56(E),(T,X);C	J,c;C(P)(f),P;s	X,c;AB	a8;I	c<<4,T,f;q(f),(f,v);A	Ty12(SB),T;s	T,f;j	a7;C	H,48a;C	M,44a;A	W,64a;C	P,40a;A	c,56a;A(v),M;V$4,K,J;C	J,52a;A	P,H;A	G,F;A$1,G;O(M)
A	m+0(FP),K
C	40(K),M;N	M,a4;N	E,a3;A	32(K),M;A	64a,P;C	40a,W;C	W,(M)(P);q	56(K),(M,P);A	56a,W;s	P,W;AB	a6;I	W<<4,M,M;q(M),(E,v);A	Ty12(SB),H;s	H,E;j	a5;A(v),M;A	K,E;C	44a,H;C	52a,J;A$1,G
C	l2+16(FP),F
O(M)
A	m+0(FP),K
C	40(K),M;N	M,a4;N	E,a3;C	48a,M;AE$8,M;j	a1;A	g,E;a3:C	36a,H;C	H,80(K)
C E,r0+24(FP)
Y(Z)
a4:A	g,E
C E,r0+24(FP)
Y(Z)
a5:A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	f,E;A	T,H;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn36330(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a7;a0:A	32(E),F;V$32,G,G;C	G,80(E);A	·_consts+2144(SB),G;C(F)(G),G;q	56(E),(F,K);s	K,G;AB	a6;I	G<<4,F,G;q(G),(G,v);A	Ty9(SB),F;s	F,G;j	a5
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a1;A	32(J),H
C	l0+8(FP),G
D	G,F;d(H)(F),F;R$1,E;u	a2;R$2,E;Ah	a2;I$1,G,K
C	l1+12(FP),M
R	K,M;Ad	a2;A	g,K;Q	a4;a1:A	g,E
C E,r0+16(FP)
Y(Z)
a2:C	80(J),H;I$32,H,H;C	H,80(J);A	F,E
C E,r0+16(FP)
Y(Z)
a3:I$1,K,K;a4:I	K,G,P;I$1,P,W;D	W,W;d(H)(W),W;AO	F<<8,W,F;I$2,K,W;R	W,E;AS	a2;I$2,P,P;R	P,M;AV	a3;Q	a2;a5:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:AR$0;Q	a7

TEXT ·Fn36332(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a7;a0:V$32,G,G;A	32(E),F;C	G,80(E);AY$16711680,H;u	a1;AF$8,H,$24,G;I$1,J,K;D	K,K;t	G,(F)(K);AF$16,H,$16,G;D	J,K;t	G,(F)(K);I$2,J,G;A	G,K;A	J,G;A	K,J;Q	a3;a1:AY$65280,H;j	a2;A	J,G;Q	a3;a2:AF$8,H,$24,G;D	J,K;t	G,(F)(K);I$1,J,G;A	G,K;A	J,G;A	K,J;a3:D	J,K;t	H,(F)(K);A	·_consts+2144(SB),K;C(F)(K),F;q	56(E),(K,M);V	G,J,P;s	M,F;AB	a6;I	F<<4,K,F;q(F),(F,v);A	Ty9(SB),H;s	H,F;j	a5
A	E,m+0(FP)
C	P,36a;A(v),J;A	G,H;O(J)
A	m+0(FP),J
C	40(J),G;U	G,a4;A	g,E
C E,r0+16(FP)
Y(Z)
a4:C	36a,H;I$1,H,G;C	80(J),F;I$32,F,F;C	F,80(J);R	G,E;A$-400,J;CSINC	NE,J,H,E
C E,r0+16(FP)
Y(Z)
a5:A	F,E;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:AR$0;Q	a7

TEXT ·Fn36341(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a7;a0:A	32(E),F;V$32,G,G;C	G,80(E);A	·_consts+2152(SB),G;C(F)(G),G;q	56(E),(F,K);s	K,G;AB	a6;I	G<<4,F,G;q(G),(G,v);A	Ty9(SB),F;s	F,G;j	a5
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a1;A	32(J),H
C	l0+8(FP),G
D	G,F;d(H)(F),F;R$1,E;u	a2;R$2,E;Ah	a2;I$1,G,K
C	l1+12(FP),M
R	K,M;Ad	a2;A	g,K;Q	a4;a1:A	g,E
C E,r0+16(FP)
Y(Z)
a2:C	80(J),H;I$32,H,H;C	H,80(J);A	F,E
C E,r0+16(FP)
Y(Z)
a3:I$1,K,K;a4:I	K,G,P;I$1,P,W;D	W,W;d(H)(W),W;AO	F<<8,W,F;I$2,K,W;R	W,E;AS	a2;I$2,P,P;R	P,M;AV	a3;Q	a2;a5:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:AR$0;Q	a7

TEXT ·Fn36348(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;A	32(E),K;R$65536,F;Ah	a1;V$32,G,G;C	G,80(E);R	H,J;Ad	a3;D	J,G;d(K)(G),G;A	·_consts+2160(SB),F;I	F,G,G;D	G,G;d(K)(G),G;U	G,a0;A	J,G;Q	aa;a0:A	J,H;Q	a4;a1:O Hp0(SB);a2:AR$0;Q	a2;a3:C	80(E),H;I$32,H,H;C	H,80(E);A	J,E
C E,r0+16(FP)
Y(Z)
a4:A	·_consts+2152(SB),G;C(K)(G),G;q	56(E),(F,K);s	K,G;AB	a8;I	G<<4,F,G;q(G),(G,v);A	Ty9(SB),F;s	F,G;j	a7
A	E,m+0(FP)
C	H,36a;C	J,32a;A(v),G;A	J,H;O(G)
A	m+0(FP),J
C	40(J),G;N	G,a6;C	32a,H;I	E,H,G;C	36a,F;R	G,F;Af	a5;V	G,F,H;w$-2,H,H;I	G,H,H;a5:A	J,E;A	H,J;Q	a3;a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,J;aa:V$1,J,F;D	F,M;d(K)(M),M;A	·_consts+2168(SB),P;I	M<<2,P,M;D	M,M;C(K)(M),M;R$1,M;AS	ab;R	F,H;Af	a9;A	G,H;A	F,J;Q	a4;ab:A	G,H;Q	a4

TEXT ·Fn36424(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;A	32(E),K;R$65536,F;Ah	a1;V$32,G,G;C	G,80(E);R	H,J;Ad	a3;D	J,G;d(K)(G),G;A	·_consts+2176(SB),F;I	F,G,G;D	G,G;d(K)(G),G;U	G,a0;A	J,G;Q	aa;a0:A	J,H;Q	a4;a1:O Hp0(SB);a2:AR$0;Q	a2;a3:C	80(E),H;I$32,H,H;C	H,80(E);A	J,E
C E,r0+16(FP)
Y(Z)
a4:A	·_consts+2184(SB),G;C(K)(G),G;q	56(E),(F,K);s	K,G;AB	a8;I	G<<4,F,G;q(G),(G,v);A	Ty9(SB),F;s	F,G;j	a7
A	E,m+0(FP)
C	H,36a;C	J,32a;A(v),G;A	J,H;O(G)
A	m+0(FP),J
C	40(J),G;N	G,a6;C	32a,H;I	E,H,G;C	36a,F;R	G,F;Af	a5;V	G,F,H;w$-2,H,H;I	G,H,H;a5:A	J,E;A	H,J;Q	a3;a6:A	g,E
C E,r0+16(FP)
Y(Z)
a7:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,J;aa:V$1,J,F;D	F,M;d(K)(M),M;I$95,M,M;w$255,M,M;R$94,M;AB	ab;R	F,H;Af	a9;A	G,H;A	F,J;Q	a4;ab:A	G,H;Q	a4

TEXT ·Fn36609(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),G;C	G,64a;V$16,G,G;C	G,68a;C	G,80(E);A$8464049,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E;N	E,a0
A	m+0(FP),H
A	32(H),J
C	l1+12(FP),G
D	G,G;A$196610,F;C	F,(J)(G);A$1,E;Q	a3;a0:
A	m+0(FP),E
C	l0+8(FP),H
A$9433049,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E;N	E,a1
A	m+0(FP),H
A	32(H),J
C	l1+12(FP),G
D	G,G;A$196608,F;C	F,(J)(G);A$1,E;Q	a3;a1:
A	m+0(FP),E
C	l0+8(FP),H
A$9412165,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;N	E,a2
C	l1+12(FP),H
D	H,H;A$196610,J;C	J,(F)(H);A	G,H;A$1,E;Q	a3;a2:C	64a,K;V$12,K,K;D	K,K
C	l0+8(FP),M
C	M,(F)(K);C	68a,K;D	K,M
C	l3+20(FP),P
C	P,(F)(M);A	G,E
C	l2+16(FP),H
A$9594108,J;A	K,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn36713(SB)
A	m+0(FP),F
C	40(F),K;N	K,a4;A	F,H;A	g,E;a3:C	64a,J;C	J,80(H)
C E,r0+24(FP)
Y(Z)
a4:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn36765(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;C	80(E),K;C	K,68a;V$16,K,G;C	G,80(E);I$24,H,M;D	M,M;C(F)(M),M;U	M,a0;I$20,H,K;D	K,K;C(F)(K),K;D	G,M;C	K,(F)(M);I$4,H,H;A$8850325,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn36745(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),F
C	l0+8(FP),K
I$4,K,M;D	M,M;C(F)(M),M;D	K,P;C	M,(F)(P);A	K,H;C	68a,K;a0:I$16,H,M;D	M,M;C(F)(M),P;I$1,P,P;C	P,(F)(M);R$9,P;Ah	a1;I$4,H,H;A$9028173,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn36745(SB)
A	m+0(FP),F
C	40(F),K;N	K,a4;A	32(F),H
C	l0+8(FP),J
I$4,J,G;D	G,G;C(H)(G),G;D	J,K;C	G,(H)(K);A	F,E;C	68a,K;A	H,F;A	J,H;a1:I$12,H,J;D	J,J;C(F)(J),J;U	J,a2;D	H,H;C(F)(H),H;R$0,H;A$23,H;z	NE,H,g,H;Q	a3;a2:A$23,H;a3:C	K,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a4:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn3678(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
C l6+32(FP),P
A	32(E),W;C	80(E),f;C	f,68a;V$16,f,T;C	T,80(E);V$8,f,T;D	T,T;C	G,(W)(T);V$12,f,T;D	T,T;C	F,(W)(T);V$4,f,T;D	T,T;C	J,(W)(T);AM$31,J,a0
C	G,l2+16(FP)
C	M,l5+28(FP)
A$3,J;A	K,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn35998(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a3;C	68a,F;V$4,F,G
C	l0+8(FP),H
A$3,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn35999(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a3
C	l0+8(FP),H
C	l2+16(FP),G
C	l3+20(FP),F
C	l5+28(FP),M
C	l6+32(FP),P
C	68a,f;a0:AM$31,G,a1;A$4,J;A	M,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn35998(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a3;C	68a,F;V$8,F,G
C	l0+8(FP),H
A$4,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn35999(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a3
C	l0+8(FP),H
C	l3+20(FP),F
C	l6+32(FP),P
C	68a,f;a1:AM$31,F,a2;A$2,J;A	P,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn35998(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;N	F,a3;C	68a,F;V$12,F,G
C	l0+8(FP),H
A$2,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn35999(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;A	F,E;C	68a,f;a2:C	f,80(E)
Y(Z)
a3:
Y(Z)

TEXT ·Fn36840(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;R$0,J;AS	a0;A	32(E),G;A	H,E;Q	a2;a0:A	H,E;a1:V	E,H,E
C E,r0+16(FP)
Y(Z)
a2:D	H,F;t(G)(F),F;AM$31,F,a3;U	F,a1;A$1,K;Q	a6;a3:AE$113,F;j	a4;A$3,K;Q	a5;a4:A$2,K;a5:R	J,K;AV	a1;I$1,H,M;D	M,M;d(G)(M),M;I$95,M,M;w$255,M,M;R$94,M;AB	a1;AE$113,F;j	a6;I$2,H,F;D	F,F;d(G)(F),F;I$95,F,F;w$255,F,F;R$94,F;AB	a1;a6:V	K,J,J;I	H,K,H;R$0,J;AQ	a2;Q	a1

TEXT ·Fn36862(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;C	80(E),M;C	M,76a;V$32,M,P;C	P,80(E);V$12,M,P;D	P,P;A	g,(K)(P);V$4,M,P;D	P,P;A	P,96a;t	g,(K)(P);V$25,M,P;V$20,M,W;D	W,W;A	W,88a;V$24,M,f;D	f,f;A	f,80a;V$16,M,T;D	T,T;V$24,M,M;R$0,J;z	NE,H,P,P;C	P,(K)(W);C	P,(K)(f);R$1,J;A$1,W;z	LS,W,J,W;I	P,W,P;V$1,P,P;C	P,(K)(T);A	M,H;A	G,J;A	F,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn36863(SB)
A	m+0(FP),F
C	40(F),K;N	K,a2;A	32(F),H;A	80a,J;C(H)(J),J;D	J,G;t	g,(H)(G);C	76a,G;V$8,G,K;D	K,K;A	96a,M;d(H)(M),M;A	88a,P;C(H)(P),P;C(H)(K),H;C	G,80(F);U	M,a0;A$-1,H;Q	a1;a0:V	P,J,J;I	H,J,H;a1:A	H,E
C E,r0+24(FP)
Y(Z)
a2:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn36955(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;AU$2,J,a1;D	H,J;C(G)(J),J;U	J,a3;I$4,J,J;D	J,J;C(G)(J),J;I$16,H,F;D	F,F;C(G)(F),F;C	80(E),K;V$4,K,K;D	K,K;C	J,(G)(K);AW$10,F,J;U	J,a3;R$4,J;Af	a0;A	g,F;Q	aa;a0:A	g,J;A	g,F;Q	a9;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
I$4,H,J;D	J,J;A	J,48a;C(G)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),J;A	48a,G;C	g,(J)(G)
C	l0+8(FP),G
D	G,G;A	G,48a;C(J)(G),H;U	H,a2;D	H,F;C(J)(F),J;U	J,a2;C	H,44a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	44a,H;a2:A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),J
A	32(J),J;A	48a,G;C	g,(J)(G)
Y(Z)
a3:I$4,H,J;D	J,J;C(G)(J),J;U	J,a1;I$20,H,F;D	F,F;C(G)(F),F;C	80(E),K;V$4,K,K;D	K,K;C	J,(G)(K);AW$3,F,J;U	J,a1;R$4,J;Af	a4;A	g,F;Q	a7;a4:A	g,J;A	g,F;Q	a6;a5:V$1,F,F;I$1,J,J;a6:C(G)(K),M;I	J,M,M;D	M,M;t	g,(G)(M);R$1,F;j	a5;Q	a1;a7:C(G)(K),M;I	M,F,M;D	M,M;t	g,(G)(M);C(G)(K),M;I	F,M,M;I$1,M,M;D	M,M;t	g,(G)(M);C(G)(K),M;I	F,M,M;I$2,M,M;D	M,M;t	g,(G)(M);C(G)(K),M;I	F,M,M;I$3,M,M;D	M,M;t	g,(G)(M);I$4,F,F;w$-4,J,M;R	F,M;j	a7;Q	a1;a8:V$1,F,F;I$1,J,J;a9:C(G)(K),M;I	J,M,M;D	M,M;t	g,(G)(M);R$1,F;j	a8;Q	a3;aa:C(G)(K),M;I	M,F,M;D	M,M;t	g,(G)(M);C(G)(K),M;I	F,M,M;I$1,M,M;D	M,M;t	g,(G)(M);C(G)(K),M;I	F,M,M;I$2,M,M;D	M,M;t	g,(G)(M);C(G)(K),M;I	F,M,M;I$3,M,M;D	M,M;t	g,(G)(M);I$4,F,F;w$-4,J,M;R	F,M;j	aa;Q	a3

TEXT ·Fn37066(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),E;A$-1024,G;Q	a1;a0:I$32,G,G;a1:I	H,G,F;I$1024,F,K;D	K,K;A(E)(K),M;I	J,G,P;I$1024,P,W;D	W,W;A(E)(W),W;AD	W,M,M;A	M,(E)(K);I$1032,F,K;D	K,K;A(E)(K),M;I$1032,P,W;D	W,W;A(E)(W),W;AD	W,M,M;A	M,(E)(K);I$1040,F,K;D	K,K;A(E)(K),M;I$1040,P,W;D	W,W;A(E)(W),W;AD	W,M,M;A	M,(E)(K);I$1048,F,F;D	F,F;A(E)(F),K;I$1048,P,M;D	M,M;A(E)(M),M;AD	M,K,K;A	K,(E)(F);AE$32,G;j	a0
Y(Z)

TEXT ·Fn3707(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,68a;V$16,K,G;C	G,80(E);I$28,H,M;D	M,M;C(F)(M),H;A	·_consts+256(SB),M;C(F)(M),M;V$12,K,P;D	P,P;C	M,(F)(P);D	G,M;V$8,K,K;C	K,(F)(M);A$9242667,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;U	E,a0;C	68a,H;Q	a4;a0:A	32(F),K;C	68a,M;V$8,M,P;D	P,P;C(K)(P),P;D	P,P;C(K)(P),P;V$24,P,P;D	P,P;C(K)(P),H;N	H,a1;A	F,E;A	g,H;A$9048938,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a2;C	68a,H;Q	a4;a1:V$4,M,G;A	F,E;A$49,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn35998(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;U	K,a3;a2:
Y(Z)
a3:A	32(F),E;C	68a,H;V$4,H,J;D	J,J;C(E)(J),J
C	l1+12(FP),G
I$8,G,K;D	K,K;A$4,M;C	M,(E)(K);D	G,G;A	J,(E)(G);a4:C	H,80(F)
Y(Z)

TEXT ·Fn37140(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a6;A	32(E),J;I$236,H,G;D	G,G;C(J)(G),G;D	G,F;C(J)(F),K;U	K,a0;I$24,K,H;D	H,H;C(J)(H),M;C	M,(J)(F);A	g,(J)(H);I$4,G,H;D	H,H;C(J)(H),G;R$0,G;AS	a5;V$1,G,G;C	G,(J)(H);A	K,E
C E,r0+16(FP)
Y(Z)
a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	g,H;A E,8a;C H,16a;O ·gcasmFwdFn15365(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a3;N	E,a1;A	g,K;Q	a5;a1:C	E,68a;A	32(J),G
C	l0+8(FP),F
I$204,F,F;D	F,F;I$80,E,K;D	K,K;C(G)(F),F;C	F,(G)(K);U	F,a2;D	F,F;C(G)(F),K;I$1,K,K;C	K,(G)(F);a2:A	J,E;A$8497659,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a4;a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:A	32(J),H;C	68a,J;I$8,J,G;D	G,G;C	E,(H)(G);I$20,J,G;D	G,G;C	g,(H)(G);I$32,J,G;D	G,G;C	J,(H)(G);A	J,K;a5:A	K,E
C E,r0+16(FP)
Y(Z)
a6:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn37162(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	ab;a0:
A	E,m+0(FP)
C	J,l1+12(FP)
V$32,G,G;C	G,80(E);A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;A	·_consts+2192(SB),F;C(G)(F),G;q	56(J),(F,K);s	K,G;AB	aa;I	G<<4,F,G;q(G),(G,v);A	Ty9(SB),H;s	H,G;j	a9;I$1,E,H;C	H,80a;A(v),G;A	J,E;O(G)
A	m+0(FP),J
C	40(J),G;N	G,a4;N	E,a1;A	J,E;A	g,H;A	g,J;A	g,G;A$9742451,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn37099(SB)
A	m+0(FP),M
C	40(M),P;N	P,a4;A	g,E;Q	a6;a1:C	E,84a;A	J,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	80a,J;R	J,E;AB	a2;C	E,76a
A	m+0(FP),E
C	84a,H
C	l1+12(FP),J
A E,8a;S(H,J),16a;O ·gcasmFwdFn37991(SB);C 24a,E;C	76a,G;C	80a,F;R	F,G;a2:AB	a3
A	m+0(FP),M
C	84a,E;Q	a6;a3:
A	m+0(FP),E
A	g,H;A	g,J;A	g,G;A$9767916,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn37099(SB)
A	m+0(FP),E
C	40(E),M;N	M,a4;A	32(E),G;A	·_consts+16(SB),F;C(G)(F),G;q	56(E),(F,K);s	K,G;AB	a8;I	G<<4,F,G;q(G),(G,v);A	Ty3(SB),H;s	H,G;j	a7;A(v),J;C	84a,H;O(J)
A	m+0(FP),J
C	40(J),G;U	G,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	J,M;A	g,E;a6:C	80(M),H;I$32,H,H;C	H,80(M)
C E,r0+16(FP)
Y(Z)
a7:A	G,E;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,E;A	Ty1(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:Q	ab

TEXT ·Fn37223(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
t(E),AP;U	H,a2;U	G,a2
A	E,m+0(FP)
U	F,a3;A	32(E),M;I$224,H,P;D	P,P;C(M)(P),W;N	W,a0;A	g,J;A$9811956,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn37099(SB)
A	m+0(FP),M
C	40(M),M;N	M,a4
Y(Z)
a0:
C	H,l0+8(FP)
C	J,l1+12(FP)
A	P,80a;I$4,W,F;D	F,F;C(M)(F),G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37131(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;U	E,a1;A	32(F),M;I$32,E,P;D	P,P;A	80a,W;C(M)(W),f;C	f,76a;C	E,(M)(W);C(M)(P),G
C	l0+8(FP),H
C	l1+12(FP),J
A	g,K;A	E,M;A	F,E;A	M,F;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn37241(SB)
A	m+0(FP),M
C	40(M),P;N	P,a4;A	32(M),E;A	80a,H;C	76a,J;C	J,(E)(H)
Y(Z)
a1:A	F,E
C	l0+8(FP),H
C	l1+12(FP),J
A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37240(SB)
A	m+0(FP),F
C	40(F),F;N	F,a4;a2:
Y(Z)
a3:A	g,J;A$9814792,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn37099(SB)
A	m+0(FP),M
C	40(M),M;U	M,a5;a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn37226(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
t(E),AP;U	F,a6;A	32(E),M;I$12,G,P;D	P,P;C(M)(P),P;U	P,a6
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,l2+16(FP)
Q	a1;a0:A	G,E
C	l0+8(FP),H
C	l2+16(FP),G
a1:I$4,P,W;D	W,W;C(M)(W),f;V$3,f,f;R$2,f;AB	a7;C	P,76a;A	W,80a;I$80,H,G;D	G,G;C(M)(G),H;I$40,P,G;D	G,G;C(M)(G),J;A E,8a;S(H,J),16a;O ·gcasmFwdFn15368(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a8;A	32(G),M;A	80a,P;C(M)(P),P;R$4,P;j	a2;U	E,a5;Q	a3;a2:I$8,E,F;D	F,F;A$24056021,K;C	K,(M)(F);a3:
C	l0+8(FP),F
I$84,F,K;D	K,K;C(M)(K),H;N	H,a4;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn15359(SB)
A	m+0(FP),E
C	40(E),J;N	J,a8;A	32(E),M;A	E,G;Q	a5;a4:A	E,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn15399(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a8;A	32(E),M;A	E,G;a5:C	76a,P;I$24,P,P;D	P,P;C(M)(P),P;N	P,a0;a6:
Y(Z)
a7:A	g,J;A$9747777,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn37099(SB)
A	m+0(FP),M
C	40(M),M;U	M,a9;a8:
Y(Z)
a9:
Y(Z)

TEXT ·Fn37376(SB),$176-28
L
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),J
A	32(E),K;I$48,H,M;D	M,M;A(K)(M),M;s	M,J;AB	a7;I$24,H,M;D	M,M;d(K)(M),M;I$8,H,F;AM$1,M,a5
A	E,m+0(FP)
C	H,l0+8(FP)
A	J,l1+16(FP)
C	F,108a;A	g,G;A E,8a;C H,16a;A J,24a;S(G,F),32a;O ·gcasmFwdFn37387(SB);C 40a,E
A	m+0(FP),K
A	32(K),M;N	E,a0;A	g,E;Q	a1;a0:I$48,E,P;D	P,P;C(M)(P),H;A	K,E;A	g,J;A	g,G;C	108a,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn37517(SB);C 32a,E
A	m+0(FP),K
A	32(K),M;a1:U	E,a4
C	l0+8(FP),F
I$92,F,P;D	P,P;C(M)(P),P;U	P,a3;I$8,P,W;D	W,W;A(M)(W),f;Am	f,ae;D	E,f;d(M)(f),f;N	f,a2;A$5381,f;Q	ai;a2:I$1,E,T;A$5381,H;Q	ah;a3:A	K,E;C	108a,H;A$18,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37398(SB);A	g,E;Q	aa;a4:A$-1,E;Q	a9;a5:AE$8,H;u	a6;I$12,H,H;D	H,H;C	g,(K)(H);D	F,H;A$25,J;C	J,(K)(H);a6:A$-1,E
C E,r0+24(FP)
Y(Z)
a7:AE$8,H;u	a8;I$8,H,J;I$12,H,H;D	H,H;C	g,(K)(H);D	J,H;A$18,J;C	J,(K)(H);a8:A$-1,E
C E,r0+24(FP)
Y(Z)
a9:
C E,r0+24(FP)
Y(Z)
aa:N	E,ab;A$-1,E;Q	a9;ab:
A	m+0(FP),E
C	l0+8(FP),H
A	l1+16(FP),J
A$1,G;A E,8a;C H,16a;A J,24a;C G,32a;O ·gcasmFwdFn37522(SB);C 40a,E
A	m+0(FP),F
C	40(F),K;N	K,ad;U	E,ac;A$-1,E;Q	a9;ac:A	32(F),H
C	l0+8(FP),J
I$64,J,J;D	J,J;C(H)(J),J
A	l1+16(FP),G
I	G<<4,J,J;I$12,J,J;D	J,J;A$1,G;t	G,(H)(J);A	g,E;Q	a9;ad:A	g,E
C E,r0+24(FP)
Y(Z)
ae:A	K,E;C	108a,H;A$9,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37398(SB);af:A	g,E;Q	aa;ag:I$1,T,T;A	f,H;A	X,f;ah:I	H<<5,H,X;w$255,f,f;I	f,X,f;D	T,X;d(M)(X),X;N	X,ag;ai:C	E,104a;A	W,152a;C	f,100a;I$16,P,T;D	T,T;A	T,144a;D	P,P;A	P,136a;C(M)(T),X;C(M)(P),c;N	c,aj;C	X,120a;C	c,116a;A	M,160a;O Hp1(SB);C	104a,E
C	l0+8(FP),F
A	m+0(FP),K
A	160a,M;A	136a,P;A	152a,W;C	100a,f;A	144a,T;C	120a,X;C	116a,c;aj:U	c,b0;Av	c,f,k;Aq	c,f,k,c;I	c<<2,X,X;D	X,X;C(M)(X),c;U	c,ae;A	X,128a;A	g,H;Q	al;ak:A	c,H;A	k,c;al:I$28,c,k;D	k,k;C(M)(k),k;R	k,f;j	am;C	c,112a;C	H,96a;D	c,G;C(M)(G),J;A	E,H;A	K,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;U	E,an;C	104a,E;A	G,K;A	136a,P;A	152a,W;C	100a,f;A	144a,T;A	128a,X;C	112a,c;A	F,M
C	l0+8(FP),F
am:I$24,c,k;D	k,k;C(M)(k),k;N	k,ak;Q	ae;an:C	112a,H;I$8,H,K;D	K,K;A(F)(K),K;Al$1,K;j	ar;I$24,H,J;D	J,J;C(F)(J),J;C	96a,E;U	E,ao;I$24,E,K;D	K,K;C	J,(F)(K);Q	ap;ao:A	128a,K;C	J,(F)(K);ap:A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),J;A	152a,G;A(J)(G),F;V$1,F,F;A	F,(J)(G);A	136a,K;C(J)(K),J;R$257,J;Af	as;UCVTFD	F,F0;D	J,F;SCVTFD	F,F1;AI	·gcf64_3f847ae147ae147b(SB),F2;FMULD	F2,F1,F1;Aa	F0,F1;Ad	as;AF$1,J,$31,H;R	H,J;u	av;C	J,92a;C	H,124a;A$4,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn38024(SB);C 24a,E;U	E,aq;C	E,88a
A	m+0(FP),J
A	32(J),G;A	144a,F;C(G)(F),H;A	152a,K;A(G)(K),K;Am	K,au;C	92a,K;D	124a,M;A	g,P;Q	aw;aq:
A	m+0(FP),E
C	108a,H;A$14,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37398(SB);A	g,E;Q	at;ar:I$16,H,K;D	K,K;A$-1,M;A	M,(F)(K);A	G,E;as:A$1,E;Q	aa;at:U	E,af
A	m+0(FP),E
Q	as;au:A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),J;A	136a,G;D	124a,F;C	F,(J)(G);A	144a,G;C	88a,F;C	F,(J)(G);av:A$1,E;Q	at;aw:I	P<<2,H,W;D	W,W;C(G)(W),W;N	W,az;ax:I$1,P,P;R	P,K;j	aw;Q	au;ay:A	c,W;az:I$24,W,f;D	f,f;I$28,W,T;D	T,T;C(G)(T),T;Av	M,T,X;Aq	M,T,X,T;I	T<<2,E,T;D	T,T;C(G)(T),X;C(G)(f),c;C	X,(G)(f);C	W,(G)(T);N	c,ay;Q	ax;b0:O	Tdiv(SB);AR$0

TEXT ·Fn3744(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;I$8,H,K;D	K,K;C(F)(K),M;I$4,H,P;D	P,P;C(F)(P),W;R	M,W;Ad	a0;D	H,P;C(F)(P),P;Q	a3;a0:AE$129,M;Ad	a1;A	g,H;Q	a4;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
A	K,96a;A	P,88a;D	H,G;A	G,80a;C(F)(G),G;I$128,M,K;C	K,72a;I$12,H,M;D	M,M;C(F)(M),F;AZ	F,K,F;AW$2,F,J;A	G,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn4328(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;N	E,a2;A	g,H;Q	a4;a2:A	32(G),F;A	88a,K;C	72a,P;C	P,(F)(K);A	80a,K;C	E,(F)(K);A	96a,K;C(F)(K),M
C	l0+8(FP),H
A	E,P;A	G,E;a3:I$1,M,W;C	W,(F)(K);I$12,H,K;D	K,K;C(F)(K),G;AT	M,P,G,H;U	G,a4;C	H,76a;A	g,J;A E,8a;S(H,J),16a;C G,24a;O Hp55(SB);C	76a,H;a4:A	H,E
C E,r0+16(FP)
Y(Z)
a5:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn37445(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a3
A	E,m+0(FP)
A	32(E),G;I$4,H,F;D	F,F;C(G)(F),F;U	F,a1;I$32,H,K;D	K,K;AI(G)(K),F1;I$48,H,K;D	K,K;AI(G)(K),F2;I$56,H,K;D	K,K;AI(G)(K),F3;I$40,H,K;D	K,K;AI(G)(K),F4;FSUBD	F2,F3,F3;FADDD	F3,F2,F0;FSUBD	F4,F0,F2;Aa	F2,F1;BMI	a0;AI$(1.0),F1;Aa	F1,F4;BPL	a1;Aa	F1,F0;j	a1;a0:D	H,M;I$12,H,P;D	P,P;q	56(E),(W,f);C(G)(M),M;C(G)(P),J;s	f,F;AB	a7;I	F<<4,W,G;q(G),(G,v);A	Ty15(SB),F;s	F,G;j	a6
C	H,l0+8(FP)
AI	F0,40a;A	K,48a;A(v),G;A	M,H;O(G)
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),G;A	48a,F;AI	40a,F0;AI	F0,(G)(F)
C	l0+8(FP),H
a1:I$16,H,F;D	F,F;C(G)(F),F;U	F,a3;D	H,K;I$24,H,M;D	M,M;q	56(E),(P,W);C(G)(K),H;C(G)(M),J;s	W,F;AB	a5;I	F<<4,P,G;q(G),(G,v);A	Ty4(SB),F;s	F,G;j	a4;A(v),G;O(G)
A	m+0(FP),G
C	40(G),G;U	G,a3;a2:
Y(Z)
a3:
Y(Z)
a4:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);AR$0

TEXT ·Fn37678(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;U	H,a0;A	32(E),J;Q	a1;a0:
A	E,m+0(FP)
A$312,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn37541(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a3;U	E,a2;A	32(G),J;A	E,H;a1:I$8,H,G;D	G,G;A	g,(J)(G);D	H,G;C	g,(J)(G);I$16,H,G;D	G,G;A	g,(J)(G);I$24,H,G;D	G,G;A	g,(J)(G);I$32,H,G;D	G,G;A	g,(J)(G);I$144,H,G;D	G,G;A	g,(J)(G);I$152,H,G;D	G,G;A	g,(J)(G);I$160,H,G;D	G,G;A	g,(J)(G);I$168,H,G;D	G,G;A	g,(J)(G);I$288,H,G;D	G,G;A	g,(J)(G);I$296,H,G;D	G,G;A	g,(J)(G);I$304,H,G;D	G,G;A	g,(J)(G);I$136,H,G;D	G,G;A	g,(J)(G);A	·_consts+2200(SB),G;A(J)(G),G;I$128,H,F;D	F,F;A	G,(J)(F);A	·_consts+2208(SB),G;A(J)(G),G;I$120,H,F;D	F,F;A	G,(J)(F);A	·_consts+2216(SB),G;A(J)(G),G;I$112,H,F;D	F,F;A	G,(J)(F);A	·_consts+2224(SB),G;A(J)(G),G;I$104,H,F;D	F,F;A	G,(J)(F);I$272,H,G;D	G,G;A	g,(J)(G);A	·_consts+2200(SB),G;A(J)(G),G;I$264,H,F;D	F,F;A	G,(J)(F);A	·_consts+2208(SB),G;A(J)(G),G;I$256,H,F;D	F,F;A	G,(J)(F);A	·_consts+2216(SB),G;A(J)(G),G;I$248,H,F;D	F,F;A	G,(J)(F);A	·_consts+2224(SB),G;A(J)(G),G;I$240,H,F;D	F,F;A	G,(J)(F);A	H,E
C E,r0+16(FP)
Y(Z)
a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn378(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;I$12,H,G;D	G,G;C(J)(G),F;R$0,F;AS	a0;A	G,64a;A$12,F;A	g,K;Q	a6;a0:I$4,H,G;D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),J
C	l0+8(FP),G
I$8,G,F;D	F,F;C(J)(F),K;R$0,K;AS	a1;A	F,64a;A$12,H;A	g,K;Q	a4;a1:D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),J
C	40(J),J;N	J,a2
Y(Z)
a2:
Y(Z)
a3:C	56a,M;I$16,M,H;A	G,K
C	l0+8(FP),G
a4:C	H,56a;C	K,48a;D	G,G;C(J)(G),G;I	H,G,G;D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),J;C	48a,G;I$1,G,G;A	64a,F;C(J)(F),K;R	G,K;AQ	a3
C	l0+8(FP),G
Q	a1;a5:C	60a,M;I$16,M,M
C	l0+8(FP),H
A	M,F;A	G,K;a6:C	F,60a;C	K,52a;I$4,H,G;D	G,G;C(J)(G),G;I	F,G,G;D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),J;C	52a,G;I$1,G,G;A	64a,F;C(J)(F),K;R	G,K;AQ	a5
C	l0+8(FP),H
Q	a0

TEXT ·Fn37955(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;A	·_consts+2232(SB),K;C(F)(K),K;AM$31,K,a4
C	H,l0+8(FP)
A	·_consts+2240(SB),M;C(F)(M),M;A$28255056,P;R	P,M;u	a0;C	K,68a;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),H
C	68a,K;a0:A	·_consts+2248(SB),M;C(F)(M),M;w$-1073741825,K,K;R	K,M;u	a3;A	·_consts+2232(SB),K;C(F)(K),P;R$0,P;z	NE,P,M,W;C	W,(F)(K);U	P,a2;A	·_consts+2232(SB),K;AO$1073741824,M,M;C(F)(K),P;R$0,P;z	NE,P,M,W;C	W,(F)(K);U	P,a1;C	M,76a;Q	ac;a1:A$1,J;Q	a5;a2:A$1,J;Q	a5;a3:A	g,J;Q	a5;a4:A	g,J;a5:C	J,72a;A$27963360,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37943(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;A	32(G),F;AM$31,E,aa;A	·_consts+2256(SB),K;C(F)(K),K;R$10,K;u	a6;q	·_consts+2264(SB),(K,M);C(F)(K),P;C(F)(M),M;R	P,M;j	a9;a6:A	G,E;A$27963360,H;A$10,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn37941(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a8;a7:
Y(Z)
a8:A	32(G),F;Q	aa;a9:I$1,P,E;C	E,(F)(K);D	P,E;A$10,H;t	H,(F)(E);aa:C	72a,E;U	E,ab;A	·_consts+2232(SB),E;C	g,(F)(E);ab:
Y(Z)
ac:AM$30,P,ad;AO$1073741824,P,K;A	·_consts+2232(SB),W;C(F)(W),f;R	f,P;z	EQ,K,f,P;C	P,(F)(W);j	ai;Q	ae;ad:A	P,K;ae:C	80(E),P;V$16,P,W;C	W,80(E);A$-100,J;Q	ag;af:I$4,J,J;ag:A	·_consts+2232(SB),W;C(F)(W),W;R	W,K;j	ah;V$4,P,W;D	W,W;C	g,(F)(W);A	·_consts+2232(SB),f;C(F)(f),f;R	f,K;j	ah;C	g,(F)(W);A	·_consts+2232(SB),f;C(F)(f),f;R	f,K;j	ah;C	g,(F)(W);A	·_consts+2232(SB),f;C(F)(f),f;R	f,K;j	ah;C	g,(F)(W);AE$4,J;j	af;A	·_consts+2232(SB),W;C(F)(W),W;R	W,K;j	ah;C	P,84a;C	K,80a;Q	ak;ah:C	P,80(E);ai:A	·_consts+2232(SB),K;C(F)(K),P;R$0,P;z	NE,P,M,W;C	W,(F)(K);N	P,ac;A$1,J;Q	a5;aj:A	J,K;ak:A$27963428,H;A	K,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn38010(SB);C 32a,E
A	m+0(FP),E
A	32(E),F;A	·_consts+2232(SB),K;C(F)(K),K;C	80a,J;R	K,J;u	aj
C	l0+8(FP),H
C	76a,M;C	84a,P;Q	ah

TEXT ·Fn37962(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;AE$1,H;u	a5
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
A	32(E),F;I$68,J,K;D	K,K;C(F)(K),K;AM$31,K,a4;A	·_consts+2240(SB),M;C(F)(M),M;A$28255056,P;R	P,M;u	a0;C	K,92a;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),H
C	l1+12(FP),J
C	92a,K;a0:A	·_consts+2248(SB),M;C(F)(M),M;w$-1073741825,K,K;R	K,M;u	a3;I$68,J,K;D	K,P;C(F)(P),W;R$0,W;z	NE,W,M,f;C	f,(F)(P);U	W,a2;AO$1073741824,M,M;R$0,f;z	NE,f,M,W;C	W,(F)(P);U	f,a1;C	K,84a;A	P,96a;C	M,72a;Q	ac;a1:A$1,G;Q	a6;a2:A$1,G;Q	a6;a3:A	g,G;Q	a6;a4:A	g,G;Q	a6;a5:
Y(Z)
a6:I$4,J,K;D	K,K;C(F)(K),M;N	M,a8;C	G,76a;A	K,96a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn37928(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,aa;A	32(J),E;A	96a,H;C(E)(H),J;N	J,a7
C	l1+12(FP),J
C	76a,G;A	E,F;Q	a9;a7:C	76a,G;A	H,K;A	E,F;A	J,M
C	l0+8(FP),H
C	l1+12(FP),J
a8:I$40,J,E;D	E,E;C(F)(E),E;V$8,E,E;R	E,M;Ad	a9;V$1,M,E;C	E,(F)(K);D	E,E;t	H,(F)(E);D	J,E;C(F)(E),H;w$-17,H,H;C	H,(F)(E);U	G,a5;I$68,J,E;D	E,E;C	g,(F)(E);Q	a5;a9:U	G,a5;I$68,J,E;D	E,E;C	g,(F)(E)
Y(Z)
aa:
Y(Z)
ab:A	W,f;ac:AM$30,f,ad;AO$1073741824,f,W;C(F)(P),T;R	T,f;z	EQ,W,T,f;C	f,(F)(P);j	ai;Q	ae;ad:A	f,W;ae:C	80(E),f;V$16,f,T;C	T,80(E);A$-100,G;Q	ag;af:I$4,G,G;ag:C(F)(P),T;R	T,W;j	ah;V$4,f,T;D	T,T;C	g,(F)(T);C(F)(P),X;R	X,W;j	ah;C	g,(F)(T);C(F)(P),X;R	X,W;j	ah;C	g,(F)(T);C(F)(P),X;R	X,W;j	ah;C	g,(F)(T);AE$4,G;j	af;C(F)(P),T;R	T,W;j	ah;C	f,88a;C	W,80a;Q	ak;ah:C	f,80(E);ai:C(F)(P),W;R$0,W;z	NE,W,M,f;C	f,(F)(P);N	W,ab;A$1,G;Q	a6;aj:C	84a,K;A	J,W;ak:A	K,H;A	W,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn38010(SB);C 32a,E
A	m+0(FP),E
A	32(E),F;A	96a,K;C(F)(K),M;C	80a,J;R	M,J;u	aj
C	l0+8(FP),H
C	l1+12(FP),J
C	84a,K;C	72a,M;A	96a,P;C	88a,f;Q	ah

TEXT ·Fn3822(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),G;I$4,H,F;D	F,F;A	F,80a;I$8,H,K;D	K,K;A	K,72a;C(G)(K),K;I$4,K,K;D	K,K;C(G)(K),H;C(G)(F),G;C	G,64a;A$12,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn3779(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;N	E,a0;A	32(G),H
C	l0+8(FP),J
I$160,J,G;D	G,G;t	g,(H)(G);I$164,J,G;D	G,G;A$2,F;C	F,(H)(G);Q	a4;a0:C	E,68a
C	l0+8(FP),H
C	l1+12(FP),J
A	E,F;A	G,E;A	F,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn3862(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;A	32(F),G
C	l0+8(FP),K
I$164,K,M;D	M,M;C	E,(G)(M);N	E,a1;C	64a,H;I$4,H,H;D	H,H;C(G)(H),H;I$4,H,H;D	H,H;C(G)(H),H;I$28,H,H;D	H,H;C	68a,J;C	J,(G)(H);I$8,J,H;D	H,H;C	g,(G)(H);A	K,J;A	G,H;Q	a4;a1:A	72a,K;C(G)(K),K;I$4,K,K;D	K,K;C(G)(K),H;A	F,E;C	68a,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn3782(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a3;a2:A	g,E
C E,r0+24(FP)
Y(Z)
a3:A	32(G),G
C	l0+8(FP),J
A	G,H;a4:A	80a,G;C(H)(G),G;D	G,F;C	g,(H)(F);I$164,J,F;D	F,F;C(H)(F),F;U	F,a5;I$4,G,G;D	G,G;C	g,(H)(G);I$20,J,J;D	J,J;C(H)(J),J;I$51,J,G;D	G,G;A$1,F;t	F,(H)(G);I$28,J,G;D	G,G;C(H)(G),G;D	G,G;C(H)(G),G;I$4,J,J;D	J,J;C	G,(H)(J);A$1,E
C E,r0+24(FP)
Y(Z)
a5:I$20,J,J;D	J,J;C(H)(J),J;I$4,J,J;D	J,J;A$2682,G;C	G,(H)(J);A$1,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn4227(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),F;I$72,H,K;D	K,K;C(F)(K),M;I$68,H,P;D	P,P;C(F)(P),W;I$1,W,f;R	f,M;AB	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
A	K,96a;A	P,88a;C	W,72a;I$64,H,G;D	G,G;A	G,80a;C(F)(G),H;C	H,68a;V	H,M,G;C	G,76a;A$4097,F;I	F,G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn4328(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),H;A	80a,J;C	E,(H)(J);U	E,a1;C	76a,J;I	J,E,J;A$4097,G;I	G,J,J;A	96a,G;C	J,(H)(G);C	72a,J;C	68a,G;V	G,J,J;I	E,J,W
C	l1+12(FP),J
A	88a,P;A	H,F
C	l0+8(FP),H
a0:D	W,G;A$10,K;t	K,(F)(G);I$1,W,G;C	G,(F)(P);D	J,G;d(F)(G),G;I$4,H,K;D	K,K;C(F)(K),K;D	H,H;C	K,(F)(H);R$10,G;AG	EQ,H;I	J,H,E
C E,r0+24(FP)
Y(Z)
a1:
C	l0+8(FP),J
I$124,J,J;D	J,J;A$2,G;C	G,(H)(J)
C	l2+16(FP),E
C E,r0+24(FP)
Y(Z)
a2:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn4287(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$20,H,K;D	K,K;C(F)(K),M;I$8,M,P;D	P,P;C(F)(P),P;U	P,a0;D	M,M;C(F)(M),M;A	P,H;A	g,G;Q	a2;a0:
Y(Z)
a1:V$1,P,P;V$4,G,G;a2:I	H<<2,M,W;I	W,G,W;V$4,W,f;D	f,T;C(F)(T),T;R	T,J;u	a3;R$1,P;j	a1;Q	a0;a3:A	g,M;V	G,M,G;U	G,a4;A	F,80a;A	K,72a;A	f,H;A	W,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);A	80a,F;A	72a,K;a4:C(F)(K),E;I$8,E,E;D	E,E;C(F)(E),H;V$1,H,H;C	H,(F)(E);Q	a0

TEXT ·Fn4319(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$16,H,K;D	K,K;C(F)(K),M;I$8,M,P;D	P,P;C(F)(P),P;U	P,a0;D	M,M;C(F)(M),M;A	P,H;A	g,G;Q	a2;a0:
Y(Z)
a1:V$1,P,P;V$4,G,G;a2:I	H<<2,M,W;I	W,G,W;V$4,W,f;D	f,T;C(F)(T),T;R	T,J;u	a3;R$1,P;j	a1;Q	a0;a3:A	g,M;V	G,M,G;U	G,a4;A	F,80a;A	K,72a;A	f,H;A	W,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);A	80a,F;A	72a,K;a4:C(F)(K),E;I$8,E,E;D	E,E;C(F)(E),H;V$1,H,H;C	H,(F)(E);Q	a0

TEXT ·Fn4325(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
A	32(E),F;I$16,H,H;D	H,H;C(F)(H),H;I$8,H,K;D	K,K;C(F)(K),K;U	K,a0;D	H,H;C(F)(H),H;I	K<<2,H,H;V$4,H,H;A$1,M;V	K,M,K;Q	a5;a0:N	G,a1;A	g,H;Q	a3;a1:A	g,E;A	g,H;a2:D	G,J;C	E,(F)(J);a3:A	H,E
C E,r0+24(FP)
Y(Z)
a4:I$1,K,K;V$4,H,H;a5:D	H,M;C(F)(M),M;I$4,M,P;D	P,P;C(F)(P),P;R	P,J;j	a6;I$12,M,P;D	P,P;C(F)(P),P;R$2,P;u	a7;a6:N	K,a4;Q	a0;a7:N	G,a8;A	M,H;Q	a3;a8:A	g,J;V	K,J,E;A	M,H;Q	a2

TEXT ·Fn4365(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$52,J,F;D	F,F;A	F,88a;C(G)(F),K;U	K,a0
C	H,l0+8(FP)
I$84,J,F;D	F,F;C(G)(F),G;I$52,J,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn3790(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A	32(E),G
C	l1+12(FP),F
I$64,F,K;D	K,K;t	g,(G)(K);I$56,F,K;D	K,K;A	g,(G)(K)
C	l0+8(FP),H
A	F,J;A	88a,F;a0:I$64,H,K;D	K,K;d(G)(K),K;I$64,J,M;D	M,M;t	K,(G)(M);I$52,H,K;D	K,K;C(G)(K),M;U	M,a2;A	K,80a;I$60,H,F;D	F,F;C(G)(F),F;I$60,J,K;D	K,K;C	F,(G)(K);I$84,J,F;D	F,F;C(G)(F),F;I$56,H,K;D	K,K;A	K,72a;C(G)(K),G;I$1,G,J;A	F,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn3779(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;A	32(G),F;A	88a,K;C	E,(F)(K);U	E,a3;A	72a,K;C(F)(K),M;AE$1,M;u	a1;A	F,96a;I$1,M,K;A	80a,M;C(F)(M),J;A	E,H;A	G,E;A	K,G;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);A	96a,F;A	72a,K;a1:C(F)(K),H
C	l1+12(FP),J
I$56,J,J;D	J,J;C	H,(F)(J);a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:A$2,E
C E,r0+16(FP)
Y(Z)
a4:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn4394(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),H;C	96(E),J;V	J,H,J;R$65536,J;AN	a0;O Hp0(SB);Q	a6;a0:
A	E,m+0(FP)
A	32(E),J;V$32,H,H;C	H,80(E);q	·_consts+264(SB),(H,G);C(J)(H),H;C	H,(J)(G);q	·_consts+280(SB),(H,G);C(J)(H),H;C	H,(J)(G);q	·_consts+296(SB),(H,G);A(J)(H),H;A	H,(J)(G);A	·_consts+312(SB),H;C	g,(J)(H);A E,8a;O ·gcasmFwdFn4395(SB)
A	m+0(FP),E
C	40(E),H;N	H,a2;A	32(E),K;A	·_consts+320(SB),M;C(K)(M),M;U	M,a1;I$16,M,H;A	g,J;A$3321,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn13253(SB)
A	m+0(FP),E
C	40(E),K;N	K,a2;A	32(E),K;a1:A	·_consts+264(SB),G;A	·_consts+328(SB),F;C(K)(F),F;q	56(E),(M,P);C(K)(G),H;s	P,F;AB	a5;I	F<<4,M,G;q(G),(G,v);A	Ty9(SB),F;s	F,G;j	a4;A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;U	G,a3;a2:A	g,E
C E,r0+16(FP)
Y(Z)
a3:C	80(J),H;I$32,H,H;C	H,80(J);A	g,E
C E,r0+16(FP)
Y(Z)
a4:A	G,E;A	F,H;A	Ty1(SB),J;O	Tsig(SB);a5:O	Tbnd(SB);a6:Q	a6

TEXT ·Fn448(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a7
A	E,m+0(FP)
A	32(E),J;D	H,G;C(J)(G),F;U	F,a4;I$4,F,K;D	K,K;C(J)(K),M;V$1,M,P;C	P,(J)(K);R$1,M;j	a2;D	F,K;C(J)(K),K;U	K,a0;D	K,M;C	g,(J)(M);a0:
C	H,l0+8(FP)
A	G,64a;C	K,60a;I$8,F,M;D	M,M;C(J)(M),M;U	M,a1;D	M,M;C	g,(J)(M);a1:A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a5;C	60a,H;A E,8a;C H,16a;O ·gcasmFwdFn447(SB)
A	m+0(FP),E
C	40(E),J;N	J,a5;A	32(E),J
C	l0+8(FP),H
A	64a,G;Q	a3;a2:I$8,F,F;D	F,F;C(J)(F),K;R	K,H;j	a3;C	g,(J)(F);a3:C	g,(J)(G);a4:I$4,H,G;D	G,G;C(J)(G),H;U	H,a7;A	G,64a;A E,8a;C H,16a;O ·gcasmFwdFn416(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a6;a5:
Y(Z)
a6:A	32(J),E;A	64a,H;C	g,(E)(H);a7:
Y(Z)

TEXT ·Fn4498(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
t(E),AP;U	H,a1;A	32(E),J;D	H,G;d(J)(G),G;U	G,a0
A	E,m+0(FP)
C	H,l0+8(FP)
A$22570104,G;A$22569872,F;Q	a4;a0:A$-1,E;Q	a2;a1:A$-1,E;a2:
C E,r0+16(FP)
Y(Z)
a3:I$8,F,F;a4:D	G,K;d(J)(K),K;U	K,a5;C	F,88a;Q	a7;a5:I$8,F,G;D	G,G;C(J)(G),G;N	G,a3;A$-1,E;Q	a2;a6:A	J,E
C	l0+8(FP),H
A	G,J;A	F,G;C	88a,F;a7:C	G,100a;D	G,K;d(J)(K),K;U	K,a8;I$1,G,M;A	H,P;Q	ad;a8:A	g,J;a9:C	H,84a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,68a
A	m+0(FP),E
A	32(E),J;C	84a,G;D	G,G;d(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	68a,J;R	J,E;u	aa
A	m+0(FP),E
C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;C	100a,F;I	E,F,F;I$1,F,F;D	F,K;d(G)(K),K;N	K,a6;A	J,E
C	l0+8(FP),H
C	88a,F;A	G,J;Q	a5;aa:C	88a,H;I$4,H,H;D	H,H
A	m+0(FP),J
A	32(J),J;C(J)(H),H;N	H,ab;A$-1,E;Q	a2;ab:A	·_consts+320(SB),G;C(J)(G),G;D	G,G;C	H,(J)(G);A	g,E;Q	a2;ac:I$1,M,M;A	W,H;ad:D	H,W;d(J)(W),W;U	W,ag;R	W,K;u	ae;C	H,96a;C	W,76a;C	M,80a;C	K,92a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,72a
A	m+0(FP),E
C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	72a,J;R	J,E;j	af
A	m+0(FP),E
A	32(E),J;C	96a,H;C	100a,G;C	88a,F;C	80a,M
C	l0+8(FP),P
ae:D	M,K;d(J)(K),K;I$1,H,W;N	K,ac;A	g,J;A	W,H;Q	a9;af:
A	m+0(FP),E
C	92a,J;C	96a,H;Q	a9;ag:A	K,J;Q	a9

TEXT ·Fn4523(SB),$16-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),K;D	H,H;C(K)(H),M;D	J,J;C(K)(J),P;I	P,M,W;U	P,a1;U	F,a0;A	G,E;Q	a3;a0:A	G,E;Q	a2;a1:A	G,E;a2:C	M,(K)(H);V	M,W,H;C	H,(K)(J);V	E,G,H;SBFX$2,H,$30,E
C E,r0+32(FP)
Y(Z)
a3:D	M,P;t(K)(P),P;w$255,P,f;D	G,T;I$4,G,G;I$1,M,M;R$0,P;A$-1,P;z	LT,P,f,f;C	f,(K)(T);R	W,M;AB	a2;I	F<<2,E,f;R	G,f;AV	a3;Q	a2

TEXT ·Fn4558(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;D	G,M;C(K)(M),P;D	J,W;C(K)(W),f;V	f,P,f;R	f,F;AV	a0;A	g,E;Q	a1;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	M,96a;A	W,88a;I$24,H,M;D	M,M;A	M,80a;C(K)(M),H;V	H,P,K;V$20,K,M;AF$1,M,$31,M;R	M,F;z	LO,M,F,M;I	K,M,K;C	K,76a;V$20,K,G;A$1,J;A$21,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·Fn11479(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a3;A	32(K),H;N	E,a2;A	88a,J;C(H)(J),J
C	l0+8(FP),G
D	G,F;C	J,(H)(F);A	96a,J;C(H)(J),J;I$4,G,G;D	G,G;C	J,(H)(G);A$-1,E;a1:
C E,r0+24(FP)
Y(Z)
a2:A	88a,J;C(H)(J),G;A	80a,F;C(H)(F),K;V	K,G,G;I	G,E,G;C	G,(H)(J);C	E,(H)(F);C	76a,J;I	J,E,J;A	96a,G;C	J,(H)(G);A	g,E
C E,r0+24(FP)
Y(Z)
a3:A	g,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn490(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;D	H,H;A	g,(J)(H);A E,8a;O ·gcasmFwdFn18736(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a5;A	32(H),F
C	l0+8(FP),K
I$12,K,K;D	K,K;C	E,(F)(K);A	H,E;A$164,H;A$9120782,J;A$486,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;N	E,a0;A	32(F),K;Q	a2;a0:C	E,68a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn18734(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a5;U	E,a1;A	32(J),K;A	J,F;C	68a,E;Q	a3;a1:A	J,E;C	68a,H;A$9120782,J;A$489,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;N	F,a5;A	32(E),K;A	E,F;a2:A	g,E;a3:
C	l0+8(FP),M
I$16,M,P;D	P,P;C	E,(K)(P);N	E,a4;I$12,M,E;Q	a7;a4:A	E,H;A	g,J;A	g,G;A	F,E;A$50,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn17610(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;U	M,a6;a5:
Y(Z)
a6:A	32(K),K
C	l0+8(FP),H
I$16,H,E;A	H,M;a7:I$8,M,H;I$20,M,J;D	J,J;C	g,(K)(J);D	E,E;C(K)(E),E;D	H,H;C	E,(K)(H)
Y(Z)

TEXT ·Fn4921(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,72a;V$16,K,G;C	G,80(E);A	·_consts+336(SB),M;d(F)(M),M;V$1,K,P;D	P,P;A	P,80a;t	M,(F)(P);I$16,H,M;D	M,M;I$28,H,P;D	P,P;C(F)(P),H;D	G,P;V$1,K,K;C(F)(M),M;C	M,76a;C	K,(F)(P);q	·_consts+344(SB),(K,M);d(F)(K),K;t	K,71a;d(F)(M),F;t	F,70a;A$9136266,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AE$1,E;u	a0;A	32(F),E;A	80a,H;d(E)(H),H;C	76a,J;V$7,J,G;D	G,G;d	70a,K;t	K,(E)(G);V$8,J,G;D	G,G;d	71a,K;t	K,(E)(G);V$16,J,J;D	J,J;A	H,(E)(J);a0:C	72a,E;C	E,80(F)
Y(Z)
a1:
Y(Z)

TEXT ·Fn5099(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,68a;V$16,K,G;C	G,80(E);I$28,H,M;D	M,M;C(F)(M),M;N	M,a3;I$16,H,M;D	M,M;C(F)(M),M;V$8,M,P;D	P,P;C(F)(P),P;U	P,a0;I$8,P,W;D	W,W;C(F)(W),W;R$1,W;Ad	a2;D	P,H;C(F)(H),G;U	G,a0;I$36,G,G;D	G,G;C(F)(G),G;N	G,a1;a0:I$8,J,H;D	H,H;A$2,J;C	J,(F)(H);Q	a4;a1:C	G,(F)(H);I$8,J,H;D	H,H;A$3,J;C	J,(F)(H);Q	a4;a2:I$16,M,K;D	K,K;C(F)(K),K;I$4,K,K;D	K,K;C(F)(K),K;D	G,M;C	K,(F)(M);A	g,H;A$9022407,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a5;A	F,E;C	68a,K;Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),J;N	J,a5;A	H,E;C	68a,K;a4:C	K,80(E)
Y(Z)
a5:
Y(Z)

TEXT ·Fn5130(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;C	80(E),K;V$16,K,G;C	G,80(E);I$8,H,M;D	M,M;d(F)(M),M;R$8,M;j	a2;D	H,M;C(F)(M),M;I$16,M,P;D	P,P;C(F)(P),P;A	·_consts+360(SB),W;C(F)(W),W;R	P,W;u	a4;I$16,W,f;D	f,f;d(F)(f),f;AU$0,f,a1;I$312,P,f;D	f,f;C(F)(f),f;U	f,a0;I$328,P,T;D	T,T;C(F)(T),T;V$1,f,f;Q	ac;a0:A	g,f;Q	aa;a1:A	P,H;Q	a8;a2:A	g,H;a3:C	K,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a4:V$8,M,M;D	M,M;C(F)(M),M;U	M,a6;D	M,H;C(F)(H),H;N	H,a5;A	g,H;Q	a3;a5:D	H,J;C(F)(J),H;Q	a3;a6:
A	E,m+0(FP)
C	K,68a;I$4,P,K;D	K,K;C(F)(K),K;D	G,M;C	K,(F)(M);A	g,H;A$9048228,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a7;A	F,E;C	68a,K;A	g,H;Q	a3;a7:A	g,E
C E,r0+16(FP)
Y(Z)
a8:I$8,P,P;D	P,P;C(F)(P),P;R	W,P;AG	EQ,f;u	a9;N	P,a8;a9:A	H,P;aa:N	f,a4;A	g,H;Q	a3;ab:I$4,T,T;V$1,f,f;ac:D	T,X;C(F)(X),X;R	W,X;AG	EQ,X;u	ad;N	f,ab;A	P,H;A	X,f;Q	a9;ad:A	P,H;A	X,f;Q	a9

TEXT ·Fn5439(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;C	80(E),M;V$16,M,F;C	F,80(E);I$8,H,P;D	P,P;d(K)(P),P;R$8,P;j	a1;D	H,P;C(K)(P),P;I$16,P,W;D	W,W;C(K)(W),W;A	·_consts+368(SB),f;C(K)(f),f;R	W,f;u	a3;I$16,f,T;D	T,T;d(K)(T),T;AU$0,T,a6;I$312,W,T;D	T,T;C(K)(T),T;U	T,a0;I$328,W,W;D	W,W;C(K)(W),W;V$1,T,T;Q	a9;a0:A	g,T;Q	a7;a1:A	g,H;a2:C	M,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a3:V$8,P,P;D	P,P;C(K)(P),P;I$60,P,W;D	W,W;C(K)(W),W;A$23284448,f;R	f,W;j	a4;I$4,P,J;D	J,J;C(K)(J),J;D	J,J;C(K)(J),H;Q	a2;a4:
A	E,m+0(FP)
C	M,68a;D	W,M;C(K)(M),M;D	F,P;C	M,(K)(P);A	g,H;A$2,J;A$8611372,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),M;N	M,a5;A	K,E;C	68a,M;A	g,H;Q	a2;a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:I$8,W,W;D	W,W;C(K)(W),W;R	f,W;AG	EQ,T;u	a7;N	W,a6;a7:N	T,a3;A	g,H;Q	a2;a8:I$4,W,W;V$1,T,T;a9:D	W,X;C(K)(X),X;R	f,X;AG	EQ,X;u	aa;N	T,a8;A	X,T;Q	a7;aa:A	X,T;Q	a7

TEXT ·Fn5580(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;V$32,G,F;A	32(E),K;C	F,80(E);U	H,a2;A	·_consts+376(SB),M;d(K)(M),M;AM$0,M,a2
A	E,m+0(FP)
C	G,68a;C	F,76a;I$8,H,M;D	M,M;A	M,80a;C(K)(M),K;N	K,a0
C	J,l1+12(FP)
A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a3;A	32(H),J;A	80a,G;C	E,(J)(G);A	H,E
C	l1+12(FP),J
a0:A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn5583(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a3;A	32(J),K;A	·_consts+384(SB),M;d(K)(M),M;R$1,M;j	a1;C	E,72a;C	76a,F;D	F,M;C	E,(K)(M);A	J,E;A	g,H;A$8,J;A$9204975,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),E
C	40(E),K;N	K,a3;A	32(E),K;C	72a,E
A	m+0(FP),J
a1:C	68a,G;V$16,G,F;D	F,F;C	E,(K)(F);I$4,E,F;D	F,F;C(K)(F),F;w$64,F,F;V$8,G,M;D	M,M;V$16,G,G;R$0,F;A$6,F;A$262,P;z	NE,F,P,F;C	F,(K)(M);A	80a,F;C(K)(F),H;A	J,E;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a3;A	G,E;C	68a,G;a2:C	G,80(E)
Y(Z)
a3:
Y(Z)

TEXT ·Fn5689(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A l2+16(FP),G
A	32(E),F;C	80(E),K;C	K,76a;V$16,K,M;C	M,80(E);D	H,P;C(F)(P),F;I$20,F,F;AU$10,G,a0;A	J,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn36635(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;U	E,a5;A$1,E;Q	a9;a0:C	M,80a;A	J,H;A	F,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn36649(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a7;A	32(G),K;N	E,a1;A$7,M;Q	a2;a1:I$28,E,M;D	M,M;C(K)(M),M;a2:R$1,M;u	a6;C	E,84a;N	E,a3;A$9844351,M;Q	a4;a3:I$128,E,M;D	M,M;C(K)(M),M;R$0,M;A$9844351,P;z	NE,M,P,M;a4:C	80a,F;D	F,P;C	M,(K)(P);A	G,E;A	g,H;A$2,J;A$8635152,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),E
C	40(E),K;N	K,a7;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn36628(SB)
A	m+0(FP),J
C	40(J),G;N	G,a7;A	J,G;a5:A	g,E;Q	a9;a6:A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn36628(SB)
A	m+0(FP),J
C	40(J),G;U	G,a8;a7:A	g,E
C E,r0+24(FP)
Y(Z)
a8:A	J,G;A$1,E;a9:C	76a,H;C	H,80(G)
C E,r0+24(FP)
Y(Z)

TEXT ·Fn5717(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+400(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+400(SB),W;C(P)(W),P;A	F,E;A	g,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5719(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+408(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+408(SB),W;C(P)(W),P;A	F,E;A$1,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5720(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+416(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+416(SB),W;C(P)(W),P;A	F,E;A$2,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5721(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+424(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+424(SB),W;C(P)(W),P;A	F,E;A$3,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5722(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+432(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+432(SB),W;C(P)(W),P;A	F,E;A$4,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5723(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+440(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+440(SB),W;C(P)(W),P;A	F,E;A$5,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5724(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+448(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+448(SB),W;C(P)(W),P;A	F,E;A$6,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5725(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+456(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+456(SB),W;C(P)(W),P;A	F,E;A$7,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5726(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+464(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+464(SB),W;C(P)(W),P;A	F,E;A$8,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5727(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+472(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+472(SB),W;C(P)(W),P;A	F,E;A$9,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5728(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+480(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+480(SB),W;C(P)(W),P;A	F,E;A$10,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5729(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+488(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+488(SB),W;C(P)(W),P;A	F,E;A$11,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5730(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+496(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+496(SB),W;C(P)(W),P;A	F,E;A$15,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5731(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+504(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+504(SB),W;C(P)(W),P;A	F,E;A$13,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5734(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+512(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+512(SB),W;C(P)(W),P;A	F,E;A$16,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5735(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	F,84a;A	32(E),K;V$16,F,G;C	G,80(E);A	·_consts+392(SB),M;d(K)(M),M;N	M,a1;A	·_consts+520(SB),G;C(K)(G),G;q	56(E),(K,M);s	M,G;AB	a7;I	G<<4,K,G;q(G),(G,v);A	Ty10(SB),K;s	K,G;j	a6;A(v),G;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a5;Q	a3;a1:
C	H,l0+8(FP)
C	J,l1+12(FP)
I$28,H,M;D	M,M;C(K)(M),H;V$12,F,M;D	M,M;V$8,F,P;C	P,(K)(M);D	G,M;V$4,F,F;C	F,(K)(M);A$8696614,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a3;AE$1,E;j	a2;A	F,G;Q	a5;a2:A	32(F),P;C	84a,W;V$4,W,f;D	f,f;C(P)(f),H;V$8,W,W;D	W,W;C(P)(W),J;A	·_consts+520(SB),W;C(P)(W),P;A	F,E;A$17,G;A	P,F
C	l0+8(FP),K
C	l1+12(FP),M
A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn5718(SB)
A	m+0(FP),P
C	40(P),W;U	W,a4;a3:
Y(Z)
a4:A	P,G;a5:C	84a,E;C	E,80(G)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn5827(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;C	80(E),G;C	G,40a;V$16,G,F;C	F,80(E);I$16,H,K;D	K,K;C(J)(K),M;U	M,a2;I$4,M,P;D	P,P;C(J)(P),P;AM$6,P,a1;D	M,W;C(J)(W),f;V$1,f,T;C	T,(J)(W);R$1,f;j	a1
C	H,l0+8(FP)
C	F,44a;A	K,48a;AU$7,P,a0;A	M,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),J
C	l0+8(FP),H
C	40a,G;C	44a,F;A	48a,K;Q	a1;a0:A	M,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a3;A	32(E),J
C	l0+8(FP),H
C	40a,G;C	44a,F;A	48a,K;a1:C	g,(J)(K);a2:I$8,H,K;D	K,K;d(J)(K),M;U	M,a5;C(J)(K),M;C	g,(J)(K);V$8,G,G;D	G,G;C	M,(J)(G);D	H,G;A(J)(G),G;D	F,K;A	G,(J)(K);A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),J
C	40(J),G;U	G,a4;a3:
Y(Z)
a4:A	J,E;C	40a,G;a5:C	G,80(E)
Y(Z)

TEXT ·Fn5887(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;I$269,H,G;D	G,G;d(J)(G),F;AU$0,F,a0;A	·_consts+528(SB),F;C(J)(F),F;I$264,H,K;D	K,K;C(J)(K),K;AW$2,K,K;I	K<<1,K,K;I	K,F,F;Q	a1;a0:I$220,H,F;a1:D	F,F;C(J)(F),F;N	F,a5
A	E,m+0(FP)
C	H,l0+8(FP)
A	G,96a;D	H,G;A	G,88a;C(J)(G),J;I$20,J,H;A E,8a;C H,16a;O ·gcasmFwdFn10881(SB);C 24a,E
A	m+0(FP),J
C	40(J),G;N	G,a3;U	E,a2;A	g,F;Q	a5;a2:A	32(J),M;A	88a,P;C(M)(P),M;I$20,M,H;A	J,E;A$9137603,J;A$18,G;A	g,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn11241(SB);C 40a,E
A	m+0(FP),M
C	40(M),P;U	P,a4;a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:A	32(M),H;A	96a,J;d(H)(J),J;AU$0,J,a6;A	·_consts+528(SB),J;C(H)(J),J
C	l0+8(FP),G
I$264,G,G;D	G,G;C(H)(G),G;AW$2,G,G;I	G<<1,G,G;I	G,J,J;D	J,J;C	E,(H)(J);A	E,F;a5:A	F,E
C E,r0+16(FP)
Y(Z)
a6:
C	l0+8(FP),J
I$220,J,J;D	J,J;C	E,(H)(J)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn5956(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	G,60a;V$16,G,F;C	F,68a;C	F,80(E);A$8,K;Q	a1;a0:I$4,G,K
C	l0+8(FP),H
a1:C	K,64a;I	H,K,H;A$4,J;A E,8a;S(H,J),16a;O ·Fn5988(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;A	32(G),F;C	68a,J;D	J,K;A	K,80a;C	E,(F)(K);I$4,E,K;D	K,K;C(F)(K),K;w$64,K,K;C	60a,M;V$8,M,M;D	M,M;A	M,72a;R$0,K;A$6,K;A$262,P;z	NE,K,P,K;C	K,(F)(M);A	G,E
C	l1+12(FP),H
A E,8a;S(H,J),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a2;C	64a,G;R$2500,G;j	a0;A	32(E),G;A	72a,F;A$4,K;C	K,(G)(F)
C	l0+8(FP),F
D	F,F;D(G)(F),F;A	80a,K;A	F,(G)(K)
C	l1+12(FP),H
C	68a,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),G;A	72a,F;A$4,K;C	K,(G)(F)
C	l0+8(FP),F
I$4,F,F;D	F,F;D(G)(F),F;A	80a,K;A	F,(G)(K)
C	l1+12(FP),H
C	68a,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a2;C	60a,H;C	H,80(G);A$1,E
C E,r0+16(FP)
Y(Z)
a2:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn5964(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;C	80(E),F;V$16,F,K;C	K,80(E);D	J,M;A(G)(M),P;I$8,J,J;D	J,J;A(G)(J),W;Ak$32,P,f;w$4294967295,P,T;A$2681009733,X;Ag	X,T,c;Ak$32,c,k;MADD	X,k,f,X;w$4294967295,X,k;A$1132846948,n;MADD	n,k,T,T;V$8,F,k;D	k,k;A$2549297995355413924,l;Ag	P,l,P;A$4865540595714422341,l;MADD	l,P,W,P;MADD	n,P,f,P;I	X>>32,P,P;I	T>>32,P,P;A	P,(G)(k);D	K,K;w$4294967295,c,P;AO	T<<32,P,P;A	P,(G)(K);I$8,H,P;D	P,P;A$8,W;A	W,(G)(P);A(G)(K),K;A$1442695040888963407,P;I	K,P,P;A	P,(G)(M);A(G)(k),M;D	H,H;s	P,K;AG	HI,K;D	K,K;I	M,K,K;A$6364136223846793005,M;I	K,M,K;A	K,(G)(J);AD	P,K,J;NEG	K>>58,K;NEG	K,K;ROR	K,J,J;A	J,(G)(H);C	F,80(E)
Y(Z)

TEXT ·Fn5966(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;C	80(E),F;C	F,68a;V$32,F,K;C	K,80(E);I$8,H,K;D	K,K;A(G)(K),K;V$8,F,M;D	M,M;A	M,96a;A	K,(G)(M);V$8,F,H;C	H,76a;A$8,J;A E,8a;S(H,J),16a;O ·Fn5988(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a0;A	32(G),F;C	68a,K;V$24,K,M;D	M,M;A	M,88a;C	E,(F)(M);I$4,E,M;D	M,M;C(F)(M),M;w$64,M,M;V$16,K,P;D	P,P;A	P,80a;V$24,K,J;C	J,72a;R$0,M;A$6,K;A$262,M;z	NE,K,M,K;C	K,(F)(P);A	G,E
C	l1+12(FP),H
A E,8a;S(H,J),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;N	G,a0;A	32(E),G
C	l0+8(FP),F
D	F,F;A(G)(F),F;A	96a,K;A	F,(G)(K);C	76a,H;A$8,J;A E,8a;S(H,J),16a;O ·Fn5988(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a0;A	32(G),F;A	88a,K;C	E,(F)(K);I$4,E,K;D	K,K;C(F)(K),K;w$64,K,K;R$0,K;A$6,K;A$262,M;z	NE,K,M,K;A	80a,M;C	K,(F)(M);A	G,E
C	l1+12(FP),H
C	72a,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;U	F,a1;a0:A	g,E
C E,r0+16(FP)
Y(Z)
a1:C	68a,H;C	H,80(G);A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn5985(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a7;a0:A	32(E),F;V$32,G,G;C	G,80(E);I$16,H,G;D	G,G;C(F)(G),G;I$292,G,K;D	K,K;C(F)(K),F;q	56(E),(K,M);s	M,F;AB	a6;I	F<<4,K,F;q(F),(F,v);A	Ty9(SB),K;s	K,F;j	a5
A	E,m+0(FP)
C	H,l0+8(FP)
A(v),J;A	G,H;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a3;C	E,68a;A	32(J),F
C	l0+8(FP),K
V$8,K,M;D	M,M;C(F)(M),M;V$8,E,P;D	P,P;C	M,(F)(P);V$4,K,P;D	P,P;C(F)(P),P;U	P,a2;V$4,E,W;D	W,W;D	M,M;C(F)(W),H;C(F)(M),G;U	G,a1;A	F,80a;A	W,72a;C	H,64a;A	J,E;A	P,J;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);C	68a,E;C	64a,H
A	m+0(FP),J
A	80a,F
C	l0+8(FP),K
A	72a,W;a1:C	H,(F)(W);a2:A	E,H;A	J,E;A	K,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn13604(SB)
A	m+0(FP),G
C	40(G),F;U	F,a4;a3:A	g,E
C E,r0+16(FP)
Y(Z)
a4:C	80(G),H;I$32,H,H;C	H,80(G);C	68a,E
C E,r0+16(FP)
Y(Z)
a5:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:AR$0;Q	a7

TEXT ·Fn5988(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;A	J,H;A$2,J;A$24,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11465(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;A	32(F),H;I$16,E,J;D	J,J
C	l1+12(FP),G
I	G,G,F;C	F,(H)(J);I$8,E,J;D	J,J;A	g,(H)(J);D	E,J;A$94489280513,F;A	F,(H)(J);U	G,a0
C	l0+8(FP),F
A	g,J;Q	a4;a0:A	g,J;Q	a2;a1:A	g,E
C E,r0+16(FP)
Y(Z)
a2:I	E,J,J;I$20,J,J;D	J,J;t	g,(H)(J)
C E,r0+16(FP)
Y(Z)
a3:V$1,G,G;I$1,F,F;a4:I	J,E,K;D	F,M;d(H)(M),M;A	M,P;w$15,M,M;A	·_consts+536(SB),W;I	W,M,M;D	M,M;d(H)(M),M;I$21,K,W;D	W,W;t	M,(H)(W);D	P,M;A	·_consts+536(SB),P;I	M>>4,P,M;D	M,M;d(H)(M),M;I$20,K,K;D	K,K;t	M,(H)(K);I$2,J,J;R$1,G;j	a3;Q	a2

TEXT ·Fn6012(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
C	G,64a;A	32(E),F;V$16,G,K;C	K,80(E);I$28,H,M;D	M,M;C(F)(M),M;N	M,a3;I$16,H,M;D	M,M;C(F)(M),M;V$12,M,P;D	P,P;V$16,M,M;D	M,M;C(F)(M),M;I$4,M,M;D	M,M;C(F)(M),M;q	56(E),(W,f);C(F)(P),F;s	f,M;AB	a7;I	M<<4,W,M;q(M),(M,v);A	Ty10(SB),H;s	H,M;j	a6
C	J,l1+12(FP)
C	K,68a;A(v),G;A	K,H;A	F,J;O(G)
A	m+0(FP),E
C	40(E),G;N	G,a5;A	32(E),F;A	·_consts+544(SB),K;C(F)(K),K;U	K,a1;C	64a,K;Q	a4;a1:C	64a,K;V$8,K,M;D	M,M;C(F)(M),M;R$9,M;AB	a2
C	l1+12(FP),H
I$8,H,J;D	J,J;A$4,G;C	G,(F)(J);C	68a,J;D	J,J;A(F)(J),J;D	H,H;Ak$1,J,J;A	J,(F)(H);Q	a4;a2:A	·_consts+552(SB),K;C(F)(K),H;A$8482053,J;A	g,G;A E,8a;S(H,J),16a;A G,24a;O ·gcasmFwdFn11970(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a5;A	F,E;C	64a,K;Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),J;N	J,a5;A	H,E;C	64a,K;a4:C	K,80(E)
Y(Z)
a5:
Y(Z)
a6:A	M,E;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn6354(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),F;C	80(E),K;C	K,96a;V$48,K,M;C	M,100a;C	M,80(E);I$28,H,M;D	M,M;C(F)(M),H;V$24,K,M;D	M,M;V$12,K,P;C	P,(F)(M);V$28,K,M;D	M,M;V$8,K,P;C	P,(F)(M);V$32,K,M;D	M,M;V$4,K,P;C	P,(F)(M);V$32,K,G;A$8391577,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AE$1,E;j	a0;A$-1,E;Q	a3;a0:A	32(F),P;C	96a,W;V$4,W,f;D	f,f;C(P)(f),f;C	100a,M;D	M,T;C	f,(P)(T);V$8,W,f;D	f,f;C(P)(f),f;V$44,W,T;D	T,T;C	f,(P)(T);V$12,W,f;D	f,f;C(P)(f),f;V$40,W,W;D	W,W;C	f,(P)(W);A	F,E
C	l1+12(FP),H
C	l5+28(FP),J
C	l3+20(FP),G
C	l2+16(FP),F
A$8437987,K;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn6514(SB);C 40a,E
A	m+0(FP),P
C	40(P),W;U	W,a2;a1:A	g,E
C E,r0+32(FP)
Y(Z)
a2:A	32(P),H
C	l4+24(FP),J
D	J,J;C	E,(H)(J);A	P,F;A	g,E;a3:C	96a,H;C	H,80(F)
C E,r0+32(FP)
Y(Z)

TEXT ·Fn6363(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
C l5+28(FP),M
A	32(E),F;C	80(E),K;C	K,96a;V$48,K,M;C	M,100a;C	M,80(E);I$28,H,M;D	M,M;C(F)(M),H;V$24,K,M;D	M,M;V$16,K,P;C	P,(F)(M);V$28,K,M;D	M,M;V$8,K,P;C	P,(F)(M);V$32,K,M;D	M,M;V$4,K,P;C	P,(F)(M);V$32,K,G;A$8997911,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AE$1,E;j	a0;A$-1,E;Q	a3;a0:A	32(F),P;C	96a,W;V$4,W,f;D	f,f;C(P)(f),f;C	100a,M;D	M,T;C	f,(P)(T);V$8,W,f;D	f,f;C(P)(f),f;V$44,W,T;D	T,T;C	f,(P)(T);V$16,W,f;D	f,f;AI(P)(f),F0;V$40,W,W;D	W,W;AI	F0,(P)(W);A	F,E
C	l1+12(FP),H
C	l5+28(FP),J
C	l3+20(FP),G
C	l2+16(FP),F
A$8866463,K;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;O ·gcasmFwdFn6514(SB);C 40a,E
A	m+0(FP),P
C	40(P),W;U	W,a2;a1:A	g,E
C E,r0+32(FP)
Y(Z)
a2:A	32(P),H
C	l4+24(FP),J
D	J,J;C	E,(H)(J);A	P,F;A	g,E;a3:C	96a,H;C	H,80(F)
C E,r0+32(FP)
Y(Z)

TEXT ·Fn6525(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),K
A	32(E),M;I$136,F,F;D	F,F;C(M)(F),P;C	P,76a;U	P,a2
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	K,l4+24(FP)
A	F,88a;I$16,P,F;D	F,F;C(M)(F),F;I	F,G,G;C	G,72a;I$1,G,H;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11470(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;C	E,80a;A	32(G),F;A	F,96a;A	88a,K;C(F)(K),K;I$16,K,M;D	M,M;C(F)(M),M;U	M,a0;C	M,68a;I$20,K,J;A	E,H;A	G,E;A	M,G;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB);C	80a,E
A	m+0(FP),G
A	96a,F;C	68a,M;a0:
C	l2+16(FP),H
N	H,a1;A	G,E
C	l0+8(FP),H
C	l4+24(FP),K
C	76a,P;A	F,M;C	72a,G;C	80a,J;Q	a2;a1:I	M,E,F;A	G,E
C	l1+12(FP),J
A	H,G;A	F,H;A E,8a;S(H,J),16a;C G,24a;O Hp10(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	l4+24(FP),K
C	76a,P;A	96a,M;C	72a,G;C	80a,J;a2:U	K,a5;R$0,G;AQ	a3;A	g,F;Q	a8;a3:A	g,F;Q	a7;a4:
Y(Z)
a5:C	J,84a;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn6484(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;C	76a,H;U	H,a6;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4;a6:
Y(Z)
a7:I	J,F,W;D	W,W;d(M)(W),W;R$123,W;u	a8;I$1,F,F;R	F,G;j	a7;R$0,G;Q	a9;a8:R	G,F;j	ac;R$0,G;a9:AS	ab;R$1,G;u	aa;w$2147483646,G,F;A	J,W;A	g,f;Q	ax;aa:A	J,F;A	g,W;Q	av;ab:A	g,F;Q	am;ac:I$1,F,W;R	W,G;AQ	ad;R$0,G;Q	aj;ad:A	g,W;ae:I	J,F,f;I	f,W,T;I$1,T,T;D	T,T;d(M)(T),T;R$125,T;u	af;I$1,W,W;MVN	F,f;I	f,G,f;R	f,W;j	ae;R$0,G;Q	aj;af:MVN	F,F;I	F,G,F;R	F,W;j	ag;R$0,G;Q	aj;ag:R$0,G;U	W,aj;R$0,W;AS	ai;R$1,W;u	ah;w$2147483646,W,F;A	g,T;Q	at;ah:A	g,F;Q	ar;ai:A	g,F;Q	am;aj:AS	al;R$1,G;u	ak;w$2147483646,G,F;A	J,W;A	g,f;Q	ap;ak:A	J,F;A	g,W;Q	an;al:A	g,F;am:w$16383,F,F;D	K,K;AH	F,(M)(K);Q	a5;an:D	J,f;d(M)(f),f;w$65280,W,T;AD	T>>8,f,f;A	·_consts+560(SB),T;I	f<<1,T,f;D	f,f;AA(M)(f),f;AD	W<<8,f,W;A	F,J;A	W,F;Q	am;ao:V$2,F,F;A	T,J;ap:I$1,J,T;D	T,T;d(M)(T),T;D	J,X;d(M)(X),X;w$65280,f,c;AD	c>>8,X,X;A	·_consts+560(SB),c;I	X<<1,c,X;D	X,X;AA(M)(X),X;AD	f<<8,X,f;w$65280,f,f;AD	f>>8,T,f;I	f<<1,c,f;D	f,f;AA(M)(f),f;AD	X<<8,f,f;I$2,J,T;R$2,F;j	ao;AM$0,G,aq;A	W,J;A	f,F;Q	am;aq:A	W,F;A	f,W;A	T,J;Q	an;ar:I$1,f,W;D	W,W;d(M)(W),W;w$65280,F,f;AD	f>>8,W,W;A	·_consts+560(SB),f;I	W<<1,f,W;D	W,W;AA(M)(W),W;AD	F<<8,W,F;Q	am;as:V$2,F,F;at:I$1,f,X;D	X,X;d(M)(X),X;w$65280,T,c;AD	c>>8,X,X;A	·_consts+560(SB),c;I	X<<1,c,X;D	X,X;AA(M)(X),X;I$2,f,f;D	f,k;d(M)(k),k;AD	T<<8,X,T;w$65280,T,T;AD	T>>8,k,T;I	T<<1,c,T;D	T,T;AA(M)(T),T;AD	X<<8,T,T;R$2,F;j	as;AM$0,W,au;A	T,F;Q	am;au:A	T,F;Q	ar;av:D	J,f;d(M)(f),f;w$65280,W,T;AD	T>>8,f,f;A	·_consts+560(SB),T;I	f<<1,T,f;D	f,f;AA(M)(f),f;AD	W<<8,f,W;A	F,J;A	W,F;Q	am;aw:V$2,F,F;A	T,J;ax:I$1,J,T;D	T,T;d(M)(T),T;D	J,X;d(M)(X),X;w$65280,f,c;AD	c>>8,X,X;A	·_consts+560(SB),c;I	X<<1,c,X;D	X,X;AA(M)(X),X;AD	f<<8,X,f;w$65280,f,f;AD	f>>8,T,f;I	f<<1,c,f;D	f,f;AA(M)(f),f;AD	X<<8,f,f;I$2,J,T;R$2,F;j	aw;AM$0,G,ay;A	W,J;A	f,F;Q	am;ay:A	W,F;A	f,W;A	T,J;Q	av

TEXT ·Fn6549(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
C	80(E),K;C	96(E),M;V	M,K,M;R$65536,M;AN	a0;O Hp0(SB);Q	ab;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	K,80a;V$16,K,G;C	G,80(E);V$4,K,G;A	J,H;A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn6501(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;A	32(G),F;N	E,a1;A	g,E;Q	a4;a1:D	E,J;d(F)(J),J;t	J,79a;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a6;d	79a,G;A	32(E),F;R$43,G;AG	EQ,G
C	l3+20(FP),H
N	H,a2;A	G,E
A	m+0(FP),G
Q	a4;a2:u	a3;A	G,E
A	m+0(FP),G
Q	a4;a3:q	56(E),(G,F);A	H,K;s	F,K;AB	aa;I	K<<4,G,G;q(G),(G,v);A	Ty3(SB),H;s	H,G;j	a9;A(v),J
C	l1+12(FP),H
O(J)
A	m+0(FP),E
C	40(E),J;N	J,a6;A	32(E),F;A	E,G;A$1,E;a4:
C	l1+12(FP),K
I$148,K,K;D	K,K;AA(F)(K),K;N	K,a5
C	l0+8(FP),H
I$8,H,H;D	H,H;R$0,E;A$3,J;A$2,K;z	NE,J,K,J;C	J,(F)(H);Q	a8;a5:C	E,84a
C	l2+16(FP),H
A	E,J;A	G,E;A E,8a;S(H,J),16a;O ·gcasmFwdFn11567(SB)
A	m+0(FP),G
C	40(G),F;U	F,a7;a6:A	g,E
C E,r0+24(FP)
Y(Z)
a7:C	84a,E;a8:C	80a,H;C	H,80(G);V$1,E,E
C E,r0+24(FP)
Y(Z)
a9:A	G,E;A	Ty1(SB),J;O	Tsig(SB);aa:O	Tbnd(SB);ab:Q	ab

TEXT ·Fn6994(SB),$80-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
t(E),AP;A$559038242,K;AE	K,F;j	a3;A	32(E),F;D	G,K;C(F)(K),K;I$148,K,K;D	K,K;A	·_consts+568(SB),M;I	G,M,M;D	M,M;C(F)(M),M;AA(F)(K),K;R$58,M;u	a1;w$65535,K,K;R$1,K;j	a0;A$81960,F;I	F,G,H;A	g,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11567(SB)
A	m+0(FP),G
C	40(G),G;N	G,a4
Y(Z)
a0:I$8,J,E;D	E,E;A$2,H;C	H,(F)(E)
Y(Z)
a1:w$65535,K,K;R$1,K;j	a2;A	·_consts+576(SB),K;I	K,G,K;D	K,K;A(F)(K),J;A$81960,F;I	F,G,H;A E,8a;C H,16a;A J,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),G
C	40(G),G;N	G,a4
Y(Z)
a2:A	·_consts+576(SB),E;I	E,G,E;D	E,E;A(F)(E),E;I$8,J,H;D	H,H;A$4,G;C	G,(F)(H);D	J,H;A	E,(F)(H)
Y(Z)
a3:A	G,H;A	H,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn6976(SB)
A	m+0(FP),K
C	40(K),K;U	K,a5;a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn7023(SB),$80-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;A	·_consts+568(SB),M;I	G,M,M;D	M,M;C(K)(M),M;R$58,M;j	a3;D	F,M;C(K)(M),P;A	·_consts+576(SB),W;I	G,W,W;D	W,W;A(K)(W),W;D	P,P;A(K)(P),f;I	W,f,W;A	W,(K)(P);I$8,F,P;D	P,P;AA(K)(P),P;U	P,a2;D	G,P;C(K)(P),P;I$148,P,P;D	P,P;AA(K)(P),P;R$1,P;u	a0;C(K)(M),G;D	G,G;A(K)(G),G;I$8,J,P;D	P,P;A$4,W;C	W,(K)(P);D	J,J;A	G,(K)(J);Q	a1;a0:A	M,64a;C(K)(M),F;D	F,F;A(K)(F),J;A$81960,F;I	F,G,H;A E,8a;C H,16a;A J,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),E
C	40(E),G;N	G,a4;A	32(E),K;A	64a,M;a1:C(K)(M),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a4
C	l3+20(FP),F
a2:A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
Y(Z)
a3:A	g,H;A$2,J;A$9008149,G;A	g,F;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),E
C	40(E),K;N	K,a4
C	l3+20(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),J
C	40(J),J;U	J,a5;a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn7063(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),M;I$28,H,P;D	P,P;C(M)(P),P;N	P,a4;I$16,H,P;D	P,P;C(M)(P),P;V$16,P,W;D	W,W;C(M)(W),W;N	W,a1;A	·_consts+544(SB),F;C(M)(F),F;U	F,a0;I$16,F,F;D	F,F;C(M)(F),F;A	·_consts+584(SB),K;C(M)(K),K;R	F,K;u	a2;a0:A	g,H;A$8521472,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a5
Y(Z)
a1:V$24,P,f;D	f,f;d(M)(f),f;N	f,a3;A	J,H;A	W,J;A	g,G;A	g,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn11813(SB)
A	m+0(FP),M
C	40(M),M;N	M,a5;a2:
Y(Z)
a3:V$32,P,E;D	E,E;C(M)(E),E;D	E,H;C(M)(H),G;I$1,G,G;C	G,(M)(H);I$8,J,H;D	H,H;A$776,G;C	G,(M)(H);D	J,H;C	E,(M)(H)
Y(Z)
a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,a6;a5:
Y(Z)
a6:
Y(Z)

TEXT ·Fn7071(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$28,H,K;D	K,K;C(F)(K),K;N	K,a5;I$16,H,K;D	K,K;C(F)(K),K;V$16,K,K;D	K,K;C(F)(K),K;N	K,a1;A	·_consts+544(SB),K;C(F)(K),K;U	K,a0;I$16,K,K;D	K,K;C(F)(K),K;A	·_consts+584(SB),M;C(F)(M),F;R	K,F;u	a4;a0:A	g,H;A$8521472,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6
Y(Z)
a1:I$40,K,E;D	E,E;C(F)(E),E;U	E,a3;D	J,H;C	E,(F)(H);I$4,E,H;D	H,H;d(F)(H),H;AM$6,H,a2;D	E,E;C(F)(E),H;I$1,H,H;C	H,(F)(E);I$8,J,E;D	E,E;A$262,H;C	H,(F)(E)
Y(Z)
a2:I$8,J,E;D	E,E;A$6,H;C	H,(F)(E)
Y(Z)
a3:I$8,J,E;D	E,E;A$2,H;C	H,(F)(E);a4:
Y(Z)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,a7;a6:
Y(Z)
a7:
Y(Z)

TEXT ·Fn7145(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$28,H,K;D	K,K;C(F)(K),K;N	K,a6;I$16,H,K;D	K,K;C(F)(K),K;V$16,K,M;D	M,M;C(F)(M),M;N	M,a1;A	·_consts+544(SB),K;C(F)(K),K;U	K,a0;I$16,K,K;D	K,K;C(F)(K),K;A	·_consts+584(SB),M;C(F)(M),F;R	K,F;u	a5;a0:A	g,H;A$8521472,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a7
Y(Z)
a1:I$6,M,E;D	E,E;d(F)(E),E;AM$5,E,a2;A$2,E;Q	a4;a2:V$12,K,E;D	E,E;C(F)(E),E;I$228,E,E;D	E,E;C(F)(E),E;N	E,a3;A$2,E;Q	a4;a3:I$12,E,E;D	E,E;C(F)(E),E;I$12,M,H;D	H,H;C(F)(H),H;R	E,H;A$3,E;A$2,H;z	EQ,E,H,E;a4:I$8,J,H;D	H,H;C	E,(F)(H);a5:
Y(Z)
a6:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,a8;a7:
Y(Z)
a8:
Y(Z)

TEXT ·Fn7155(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$28,H,K;D	K,K;C(F)(K),K;N	K,a5;I$16,H,K;D	K,K;C(F)(K),K;I$40,K,M;D	M,M;d(F)(M),P;U	P,a4;C(F)(M),E;I$32,K,H;AY$65280,E;j	a0;A	H,E;Q	a3;a0:w$255,E,E;R$10,E;j	a1;D	H,E;C(F)(E),E;I$17,E,H;D	H,H;d(F)(H),H;I$8,E,E;U	H,a3;Q	a2;a1:A	H,E;a2:D	E,G;C(F)(G),G;D	G,G;C(F)(G),K;I$1,K,K;C	K,(F)(G);a3:D	E,H;A(F)(H),H;I$8,E,E;D	E,E;C(F)(E),E;I$8,J,G;D	G,G;C	E,(F)(G);D	J,E;A	H,(F)(E)
Y(Z)
a4:A	g,H;A$8726406,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6
Y(Z)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,a7;a6:
Y(Z)
a7:
Y(Z)

TEXT ·Fn7156(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,68a;V$16,K,M;C	M,80(E);I$28,H,M;D	M,M;C(F)(M),M;N	M,a3;I$16,H,M;D	M,M;C(F)(M),M;V$16,M,M;D	M,M;C(F)(M),M;N	M,a1;A	·_consts+544(SB),M;C(F)(M),M;U	M,a0;I$16,M,M;D	M,M;C(F)(M),M;A	·_consts+584(SB),P;C(F)(P),F;R	M,F;u	a4;a0:A	g,H;A$8521472,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a5;A	F,E;C	68a,K;Q	a4;a1:I$32,M,P;D	P,P;C(F)(P),P;AY$33554431,P;j	a2;I$8,J,H;D	H,H;A$1,J;C	J,(F)(H);Q	a4;a2:I$28,M,M;D	M,M;A(F)(M),M;V$8,K,P;D	P,P;A	M,(F)(P);V$8,K,H;A$1,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn7101(SB)
A	m+0(FP),F
C	40(F),K;N	K,a5;A	F,E;C	68a,K;Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),J;N	J,a5;A	H,E;C	68a,K;a4:C	K,80(E)
Y(Z)
a5:
Y(Z)

TEXT ·Fn7165(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$28,H,K;D	K,K;C(F)(K),K;N	K,a5;I$16,H,K;D	K,K;C(F)(K),K;V$16,K,K;D	K,K;C(F)(K),K;N	K,a1;A	·_consts+544(SB),K;C(F)(K),K;U	K,a0;I$16,K,K;D	K,K;C(F)(K),K;A	·_consts+584(SB),M;C(F)(M),F;R	K,F;u	a4;a0:A	g,H;A$8521472,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6
Y(Z)
a1:I$16,K,E;D	E,E;C(F)(E),E;U	E,a3;D	J,H;C	E,(F)(H);I$4,E,H;D	H,H;d(F)(H),H;AM$6,H,a2;D	E,E;C(F)(E),H;I$1,H,H;C	H,(F)(E);I$8,J,E;D	E,E;A$262,H;C	H,(F)(E)
Y(Z)
a2:I$8,J,E;D	E,E;A$6,H;C	H,(F)(E)
Y(Z)
a3:I$8,J,E;D	E,E;A$2,H;C	H,(F)(E);a4:
Y(Z)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,a7;a6:
Y(Z)
a7:
Y(Z)

TEXT ·Fn7184(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$28,H,K;D	K,K;C(F)(K),K;N	K,a5;I$16,H,K;D	K,K;C(F)(K),K;V$16,K,K;D	K,K;C(F)(K),K;N	K,a1;A	·_consts+544(SB),K;C(F)(K),K;U	K,a0;I$16,K,K;D	K,K;C(F)(K),K;A	·_consts+584(SB),M;C(F)(M),F;R	K,F;u	a4;a0:A	g,H;A$8521472,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6
Y(Z)
a1:I$356,K,E;D	E,E;C(F)(E),E;U	E,a3;D	J,H;C	E,(F)(H);I$4,E,H;D	H,H;d(F)(H),H;AM$6,H,a2;D	E,E;C(F)(E),H;I$1,H,H;C	H,(F)(E);I$8,J,E;D	E,E;A$262,H;C	H,(F)(E)
Y(Z)
a2:I$8,J,E;D	E,E;A$6,H;C	H,(F)(E)
Y(Z)
a3:I$8,J,E;D	E,E;A$2,H;C	H,(F)(E);a4:
Y(Z)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,a7;a6:
Y(Z)
a7:
Y(Z)

TEXT ·Fn7194(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,68a;V$16,K,G;C	G,80(E);I$28,H,M;D	M,M;C(F)(M),H;D	G,M;V$4,K,K;C	K,(F)(M);A$9223099,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a4;AE$1,E;u	a5;A	32(F),K
C	l0+8(FP),M
I$16,M,M;D	M,M;C(K)(M),M;V$16,M,M;D	M,M;C(K)(M),M;U	M,a2;C	68a,P;V$4,P,W;D	W,W;C(K)(W),H;C	H,84a;I$8,H,W;D	W,W;A(K)(W),f;As	f,a0;C	M,72a;A	W,96a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),K;A	96a,J;A(K)(J),f;C	84a,H;A	E,F;C	72a,M;C	68a,P;a0:I$176,M,W;D	W,W;C(K)(W),W;I$172,M,M;D	M,M;C(K)(M),M;AO	f,M,M;I	M<<2,W,M;D	M,M;C(K)(M),M;AE$1,M;u	a1;I	W,M,M;I$24,M,T;D	T,T;C(K)(T),T;R	H,T;u	a7;C	W,76a;A	f,88a;Q	a8;a1:A	g,E;Q	a6;a2:A	·_consts+544(SB),M;C(K)(M),M;U	M,a3;I$16,M,M;D	M,M;C(K)(M),M;A	·_consts+584(SB),P;C(K)(P),K;R	M,K;u	a5;a3:A	F,E;A	g,H;A$8521472,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;U	K,a5;a4:
Y(Z)
a5:C	68a,E;C	E,80(F)
Y(Z)
a6:
C	l1+12(FP),H
I$8,H,H;D	H,H;R$0,E;A$3,E;A$2,J;z	NE,E,J,E;C	E,(K)(H);Q	a5;a7:A	M,E;Q	a6;a8:I$16,M,X;D	X,X;A(K)(X),X;s	X,f;j	a9;U	T,a9;I$16,T,X;D	X,X;C(K)(X),G;I$16,H,X;D	X,X;C(K)(X),X;R	G,X;j	a9;C	M,80a;I$20,T,K;I$20,H,J;A	F,E;A	K,H;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),K;U	E,ab;C	84a,H;C	80a,M;C	68a,P;C	76a,W;A	88a,f;a9:I$12,M,M;D	M,M;C(K)(M),M;AE$1,M;u	aa;I	W,M,M;I$24,M,T;D	T,T;C(K)(T),T;R	H,T;j	a8;Q	a7;aa:A	g,E;Q	a6;ab:C	68a,P;C	80a,M;Q	a7

TEXT ·Fn731(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;D	H,G;C(J)(G),G;U	G,a0
A	E,m+0(FP)
C	G,52a;I$4,G,F;D	F,F;C(J)(F),H;U	H,a1;I$16,G,F;D	F,F;C(J)(F),F;AE$1,F;u	a3;C	H,48a;I$1,F,F;A	H,K;Q	a5;a0:
Y(Z)
a1:D	G,G;C(J)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn641(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2;C	52a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);Q	a0;a2:
Y(Z)
a3:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),J;C	52a,G;Q	a1;a4:V$1,F,F;I$4,H,H;a5:D	H,M;C(J)(M),M;U	M,a6;I$4,M,P;D	P,P;d(J)(P),P;AM$6,P,a6;D	M,P;C(J)(P),W;V$1,W,f;C	f,(J)(P);R$1,W;j	a6;C	H,44a;C	F,40a;A	M,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),J;N	J,a2;A	32(E),J;C	44a,H;C	52a,G;C	40a,F;C	48a,K;a6:R$1,F;j	a4;A	K,H;Q	a3

TEXT ·Fn7330(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$28,H,K;D	K,K;C(F)(K),K;N	K,a3;I$16,H,K;D	K,K;C(F)(K),K;V$16,K,K;D	K,K;C(F)(K),K;N	K,a1;A	·_consts+544(SB),K;C(F)(K),K;U	K,a0;I$16,K,K;D	K,K;C(F)(K),K;A	·_consts+584(SB),M;C(F)(M),F;R	K,F;u	a2;a0:A	g,H;A$8521472,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a4
Y(Z)
a1:D	K,E;C(F)(E),E;I$4,K,H;D	H,H;C(F)(H),H;I$8,K,G;D	G,G;C(F)(G),G;I$8,J,K;D	K,K;C	G,(F)(K);I$4,J,K;D	K,K;C	H,(F)(K);D	J,H;C	E,(F)(H);AY$65280,G;u	a2;D	E,E;C(F)(E),H;I$1,H,H;C	H,(F)(E);a2:
Y(Z)
a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,a5;a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn7331(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;I$28,H,K;D	K,K;C(F)(K),K;N	K,a5;I$16,H,K;D	K,K;C(F)(K),K;V$16,K,K;D	K,K;C(F)(K),K;N	K,a1;A	·_consts+544(SB),K;C(F)(K),K;U	K,a0;I$16,K,K;D	K,K;C(F)(K),K;A	·_consts+584(SB),M;C(F)(M),F;R	K,F;u	a4;a0:A	g,H;A$8521472,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a6
Y(Z)
a1:I$20,K,E;D	E,E;C(F)(E),E;U	E,a3;D	J,H;C	E,(F)(H);I$4,E,H;D	H,H;d(F)(H),H;AM$6,H,a2;D	E,E;C(F)(E),H;I$1,H,H;C	H,(F)(E);I$8,J,E;D	E,E;A$262,H;C	H,(F)(E)
Y(Z)
a2:I$8,J,E;D	E,E;A$6,H;C	H,(F)(E)
Y(Z)
a3:I$8,J,E;D	E,E;A$2,H;C	H,(F)(E);a4:
Y(Z)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,a7;a6:
Y(Z)
a7:
Y(Z)

TEXT ·Fn7494(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;D	H,K;C(F)(K),K;C	K,72a;V$72,K,H;C	H,76a;D	H,M;A	M,80a;C(F)(M),P;U	P,a0;D	P,P;C(F)(P),P;N	P,a1;a0:A	g,H;A$9022258,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),E
C	40(E),F;N	F,a4;A	32(E),F;C	76a,H;C	72a,K;A	80a,M;A	g,P;a1:V$44,K,K;D	K,K;C(F)(K),K;U	K,a6;C(F)(M),M;U	M,a3;D	M,M;C(F)(M),M;U	M,a3;R$3,K;AV	a2;A	·_consts+592(SB),P;I	P,K,K;D	K,K;d(F)(K),K;I	M,K,K;D	K,K;C(F)(K),M;a2:A	M,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn7461(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;N	F,a4;Q	a7;a3:A	g,H;A$9022258,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;U	F,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:A	P,E;a7:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn7717(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,64a;V$16,K,G;C	G,80(E);I$28,H,M;D	M,M;C(F)(M),H;D	G,M;V$4,K,K;C	K,(F)(M);A$8707474,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a2;AE$1,E;j	a0;C	64a,H;A	F,J;Q	a4;a0:A	32(F),K
C	l0+8(FP),M
I$16,M,M;D	M,M;C(K)(M),M;V$8,M,M;D	M,M;C(K)(M),M;N	M,a1;A	F,E;A	g,H;A$8520821,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a2;C	64a,H;A	F,J;Q	a4;a1:C	M,68a;I$56,M,J;D	J,J;A$3,G;C	G,(K)(J);I$32,M,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),J
C	40(J),G;U	G,a3;a2:
Y(Z)
a3:A	32(J),E;C	64a,H;V$4,H,G;D	G,G;C(E)(G),G;D	G,G;C(E)(G),G;D	G,F;C(E)(F),K;I$1,K,K;C	K,(E)(F);C	68a,F;I$40,F,K;D	K,K;A$776,M;C	M,(E)(K);I$32,F,F;D	F,F;C	G,(E)(F);a4:C	H,80(J)
Y(Z)

TEXT ·Fn8091(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),f;C	80(E),T;C	T,96a;V$16,T,F;C	F,80(E);V$8,H,X;D	X,X;C(f)(X),X;U	X,a3;C	F,100a;I$16,H,T;D	T,T;C(f)(T),G;A	H,J;A	g,K;A	g,M;A	g,P;A	g,W;A	X,H;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;O ·gcasmFwdFn12023(SB)
A	m+0(FP),E
C	40(E),f;N	f,a4;A	32(E),G;C	96a,F;V$8,F,K;D	K,K;d(G)(K),K;N	K,a0
C	l1+12(FP),H
D	H,H;A	g,(G)(H);A$-1,H;Q	a7;a0:R$4,K;j	a1;C	100a,H;D	H,J;A(G)(J),J;Q	a2;a1:C	100a,H;A	g,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn13641(SB);A 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a4;A	32(G),J;C	100a,H;A	J,G;A	E,J
A	m+0(FP),E
a2:
C	l1+12(FP),F
D	F,F;A	J,(G)(F);A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),J
C	40(J),G;U	G,a6;Q	a4;a3:V$56,H,H;A E,8a;C H,16a;O ·gcasmFwdFn8063(SB);A 24a,E
A	m+0(FP),J
C	40(J),G;U	G,a5;a4:A	g,E
C E,r0+16(FP)
Y(Z)
a5:A	32(J),H
C	l1+12(FP),G
D	G,G;A	E,(H)(G);a6:A	J,E;C	96a,F;A	g,H;a7:C	F,80(E);A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn8191(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,100a;V$32,K,G;C	G,80(E);I$16,H,M;D	M,M;V$4,K,P;D	P,P;A	P,112a;V$16,K,W;D	W,W;A	W,104a;I$28,H,f;D	f,f;D	G,T;V$16,K,X;V$28,K,c;D	c,c;V$4,K,K;C(F)(M),M;C	M,96a;C	g,(F)(P);A	g,(F)(W);C(F)(f),H;C	X,(F)(T);C	K,(F)(c);A$8391123,J;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a1;AE$1,E;u	a3;A	32(F),M;C	96a,P;A$4128,W;V	W,P,P;D	P,P;C(M)(P),H;N	H,a0;A	F,E;A	g,H;A$9022530,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a1;Q	a3;a0:A	104a,P;A(M)(P),J;A	112a,P;C(M)(P),M;A	F,E;A$1,G;A	M,F
C	l1+12(FP),K
A E,8a;C H,16a;A J,24a;S(G,F),32a;C K,40a;O ·gcasmFwdFn8806(SB)
A	m+0(FP),M
C	40(M),P;U	P,a2;a1:
Y(Z)
a2:A	M,F;a3:C	100a,E;C	E,80(F)
Y(Z)

TEXT ·Fn8248(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C l2+16(FP),G
t(E),AP;U	G,a0;A	g,H;A$8989971,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),F;N	F,a1;A	g,E
C E,r0+24(FP)
Y(Z)
a0:A	32(E),H;D	J,J;A	J,80a;C(H)(J),H;C	H,72a;A E,8a;O ·gcasmFwdFn11443(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a1;C	E,76a;A	E,J;A	H,E;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn13459(SB)
A	m+0(FP),J
C	40(J),G;U	G,a2;a1:A	g,E
C E,r0+24(FP)
Y(Z)
a2:A	32(J),H;A	80a,J;C(H)(J),J;D	J,G;C(H)(G),F;I$1,F,F;C	F,(H)(G);C	76a,E;I$56,E,G;D	G,G;A$776,F;C	F,(H)(G);I$48,E,G;D	G,G;C	J,(H)(G);I$64,E,J;D	J,J;A$23406112,G;C	G,(H)(J);C	72a,J;V$16,J,G;D	G,G;C(H)(G),G;I$84,E,F;D	F,F;C	G,(H)(F);V$20,J,G;D	G,G;I$80,E,F;D	F,F;V$12,J,J;D	J,J;I$88,E,K;D	K,K;C(H)(G),G;C	G,(H)(F);C(H)(J),J;w$3,J,J;C	J,(H)(K);U	G,a3;I$20,G,J;D	J,J;C(H)(J),G;I$1,G,G;C	G,(H)(J);a3:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn8317(SB),$48-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),F;N	F,a3;I$16,H,E;D	E,E;C(G)(E),E;V$16,E,E;D	E,E;C(G)(E),E;I$16,E,H;D	H,H;C(G)(H),H;U	H,a2;D	E,E;C(G)(E),E;I$8,E,H;D	H,H;C(G)(H),H;AY$65280,H;u	a1;w$255,H,H;R$10,H;j	a0;D	E,E;C(G)(E),E;I$17,E,H;D	H,H;d(G)(H),H;I$8,E,E;U	H,a1;a0:D	E,H;C(G)(H),H;D	H,H;C(G)(H),F;I$1,F,F;C	F,(G)(H);a1:D	E,H;A(G)(H),H;I$8,E,E;D	E,E;C(G)(E),E;I$8,J,F;D	F,F;C	E,(G)(F);D	J,E;A	H,(G)(E)
Y(Z)
a2:I$8,J,E;D	E,E;A$1,H;C	H,(G)(E)
Y(Z)
a3:
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4
Y(Z)
a4:
Y(Z)

TEXT ·Fn8387(SB),$144-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),T;C	80(E),X;C	X,120a;V$16,X,M;C	M,80(E);I$28,H,c;D	c,c;C(T)(c),c;N	c,a1;I$16,H,c;D	c,c;C(T)(c),k;V$56,k,n;D	n,n;C(T)(n),n;AE$1,n;j	a0;A	g,H;A$9057933,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a3;A	F,E;C	120a,P;Q	a2;a0:
C	J,l1+12(FP)
C	M,124a;A	c,128a;V$128,k,X;D	X,X;C(T)(X),H;V$112,k,X;D	X,X;C(T)(X),J;A	g,G;A$8761118,F;A$11,K;A	g,P;A	g,W;A	g,f;A E,8a;S(H,J),16a;S(G,F),24a;S(K,M),32a;S(P,W),40a;C f,48a;O ·gcasmFwdFn13433(SB);C 56a,E
A	m+0(FP),E
C	40(E),T;N	T,a3;A	32(E),M;C	120a,P;V$8,P,W;D	W,W;d(M)(W),W;U	W,a2;A	128a,P;C(M)(P),P;I$16,P,P;D	P,P;C(M)(P),J
C	l1+12(FP),H
A$1,G;C	124a,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn11548(SB);C 40a,E
A	m+0(FP),E
C	40(E),M;N	M,a3;C	124a,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),J
C	40(J),G;N	G,a3;A	J,E;C	120a,P;Q	a2;a1:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),J;N	J,a3;A	H,E;C	120a,P;a2:C	P,80(E)
Y(Z)
a3:
Y(Z)

TEXT ·Fn8474(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),F;C	80(E),K;C	K,76a;V$16,K,M;C	M,80(E);A	·_consts+600(SB),P;C(F)(P),P;N	P,a4;I$72,H,P;D	P,P;d(F)(P),P;AM$2,P,a0;I$8,J,G;D	G,G;D(F)(G),J;A E,8a;C H,16a;A J,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;Q	a5;a0:
C	H,l0+8(FP)
C	M,84a;A	J,G;A	H,J;A	M,H;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn8471(SB);C 32a,E
A	m+0(FP),F
C	40(F),K;N	K,a6;AE$1,E;j	a1;A	F,G;A$-1,E;Q	a5;a1:A	32(F),G;C	76a,K;V$8,K,M;D	M,M;C(G)(M),J;U	J,a2;A	F,E
C	l0+8(FP),H
A E,8a;S(H,J),16a;O ·gcasmFwdFn13309(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;Q	a3;a2:C	84a,K;D	K,K;A(G)(K),J;A	F,E
C	l0+8(FP),H
A E,8a;C H,16a;A J,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),G
C	40(G),F;N	F,a6;a3:C	E,80a;A	G,E;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn8472(SB)
A	m+0(FP),J
C	40(J),G;N	G,a6;A	J,G;C	80a,E;Q	a5;a4:A	g,H;A$9035678,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a6;A	F,G;A$-1,E;a5:C	76a,H;C	H,80(G)
C E,r0+16(FP)
Y(Z)
a6:A	g,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn8652(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
A	32(E),F;V$32,G,G;C	G,80(E);D	J,G;D	H,K;C(F)(G),G;C(F)(K),K;A	g,H;Q	a2;a1:C	44a,M;I$32,M,M;I$32,K,K;C	48a,P;I$4,P,H;A	G,E;A	M,G;a2:A	·_consts+608(SB),M;C(F)(M),M;I	M,H,M;D	M,M;C(F)(M),F;q	56(E),(M,P);s	P,F;AB	a7;I	F<<4,M,F;q(F),(F,v);A	Ty4(SB),M;s	M,F;j	a6;C	H,48a;C	G,44a;C	K,52a;A(v),F;A	K,H;A	G,J;O(F)
A	m+0(FP),G
C	40(G),F;N	F,a5;N	E,a3;A	32(G),F;C	52a,K;I$40,K,M;D	M,M;d(F)(M),M;N	M,a1;I$44,K,H;D	H,H;C(F)(H),H;C	44a,J;I$44,J,J;D	J,J;C(F)(J),J;R	H,J;AG	LO,H;AG	HI,J;V	J,H,H;Q	a4;a3:R$0,E;A$-1,J;A$1,F;z	LE,J,F,H;a4:C	80(G),J;I$32,J,J;C	J,80(G);A	H,E
C E,r0+16(FP)
Y(Z)
a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:A	F,E;A	M,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn8687(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),F;R$1,F;j	a3
C	J,l1+12(FP)
I$56,H,F;D	F,F;d(G)(F),F;I$48,H,H;R$6,F;j	a0;D	H,F;C(G)(F),F;Q	a1;a0:C	H,84a;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;U	E,a2;A	32(G),F;A	F,G;A	E,F
A	m+0(FP),E
a1:I$16,F,K;D	K,K;C(G)(K),J;I$20,F,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn8685(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;A	32(G),H
C	l1+12(FP),J
D	J,G;C	E,(H)(G);I$4,E,E;D	E,E;C(H)(E),E;w$64,E,E;I$8,J,J;D	J,J;R$0,E;A$6,E;A$262,G;z	NE,E,G,E;C	E,(H)(J)
Y(Z)
a2:A	G,E;A$9,H;A$1,J;A$4,G;C	84a,F;Q	a4;a3:A$1,H;A	H,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A$1,H;A	g,J;A	g,G;A	g,F;a4:A	F,K;A	G,F;A	g,G;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a5
Y(Z)
a5:
Y(Z)

TEXT ·Fn9031(SB),$48-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),F;N	F,a6;A	·_consts+616(SB),E;d(G)(E),E;I$16,H,H;D	H,H;C(G)(H),H;V$8,H,H;D	H,H;C(G)(H),H;R$1,H;u	a3;AM$0,E,a0;A	g,E;Q	a5;a0:A	·_consts+624(SB),E;C(G)(E),E;N	E,a1;A	g,E;Q	a5;a1:V$2,H,E;A	·_consts+632(SB),H;C(G)(H),H;R	E,H;u	a2;A	g,E;Q	a5;a2:A	·_consts+640(SB),E;d(G)(E),E;Q	a5;a3:A	·_consts+624(SB),H;C(G)(H),H;R$0,H;AG	NE,H;AY	E,H;j	a4;A	g,E;Q	a5;a4:A	·_consts+640(SB),E;d(G)(E),E;a5:w$1,E,E;I$8,J,H;D	H,H;R$0,E;A$3,E;A$2,J;z	NE,E,J,E;C	E,(G)(H)
Y(Z)
a6:
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,a7
Y(Z)
a7:
Y(Z)

TEXT ·Fn9149(SB),$48-16
L
A m+0(FP),E
t(E),AP;A E,8a;O ·gcasmFwdFn11079(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a3;A	32(H),J;A	·_consts+648(SB),G;A(J)(G),F;Al$1,F;u	a0;A	·_consts+656(SB),K;A(J)(K),K;Al$1,K;j	a1;a0:N	E,a2;A	H,E;A E,8a;O ·gcasmFwdFn14085(SB);C 16a,E
A	m+0(FP),H
A	32(H),J;A	·_consts+648(SB),G;D	E,F;A	F,(J)(G);A	H,E;A E,8a;O ·gcasmFwdFn14086(SB);C 16a,E
A	m+0(FP),H
A	32(H),H;A	·_consts+656(SB),J;D	E,G;A	G,(H)(J);A	·_consts+648(SB),J;A(H)(J),F;a1:A	F,E
A E,r0+8(FP)
Y(Z)
a2:I$28,E,H;D	H,H;D(J)(H),H;A	H,(J)(G);I$32,E,G;D	G,G;D(J)(G),G;A	·_consts+656(SB),F;A	G,(J)(F);I$8,E,G;D	G,G;A(J)(G),G;A	·_consts+664(SB),F;A	G,(J)(F);I$88,E,G;D	G,G;A(J)(G),G;A	·_consts+672(SB),F;A	G,(J)(F);A	H,E
A E,r0+8(FP)
Y(Z)
a3:A	g,E
A E,r0+8(FP)
Y(Z)

TEXT ·Fn9158(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
t(E),AP;I$20,H,H;I$20,J,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn8767(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;U	E,a4;A	32(G),J
C	l1+12(FP),F
I$16,F,K;D	K,K;C(J)(K),K;R$12,K;Ad	a1;I$16,E,M;D	M,M;C(J)(M),M;R	K,M;j	a0;A	g,H;A	g,K;Q	ab;a0:A$-1,H;Q	a7;a1:I$4,E,F;D	F,F;C(J)(F),J;AU$6,J,a2;A	g,E;Q	a6;a2:AM$7,J,a3;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),J
C	40(J),J;N	J,a5;A	g,E
C E,r0+16(FP)
Y(Z)
a3:A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);A	g,E
C E,r0+16(FP)
Y(Z)
a4:A	g,E;Q	a6;a5:A	g,E
C E,r0+16(FP)
Y(Z)
a6:
C E,r0+16(FP)
Y(Z)
a7:I$4,E,F;D	F,F;C(J)(F),J;AM$6,J,a9;C	H,68a;AU$7,J,a8;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);C	68a,H;Q	a9;a8:A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),J
C	40(J),J;N	J,a5;C	68a,H;a9:R$0,H;AG	EQ,E;Q	a6;aa:A	P,H;ab:I	H,E,P;I$20,P,W;D	W,W;d(J)(W),W;I	H,F,f;I$20,f,T;D	T,T;d(J)(T),T;I$21,P,P;D	P,P;d(J)(P),P;I$21,f,f;D	f,f;d(J)(f),f;AD	W,T,W;AO	W,K,K;AD	P,f,P;AO	P,K,K;I$2,H,P;w$-2,M,W;R	P,W;j	aa;AU$0,M,ac;I	E,P,M;I$20,M,M;D	M,M;d(J)(M),M;I	F,P,F;I$20,F,F;D	F,F;d(J)(F),F;AD	M,F,F;AO	K,F,K;ac:A	K,H;Q	a7

TEXT ·Fn9174(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,H;D	H,H;C(G)(H),H;U	H,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;N	H,a1
Y(Z)
a0:
C	J,l1+12(FP)
A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a1;A	32(H),G
C	l1+12(FP),F
I$8,F,K;D	K,K;A$775,M;C	M,(G)(K);D	F,K;C	E,(G)(K);A	·_consts+680(SB),K;C(G)(K),K;U	K,a2;A	·_consts+688(SB),M;C(G)(M),M;I$24,M,M;AW$5,K,K;Q	a4;a1:
Y(Z)
a2:
Y(Z)
a3:V$32,K,K;I$32,M,M;a4:V$16,M,P;D	P,P;d(G)(P),P;U	P,a6;C	M,52a;C	K,48a;D	M,P;C(G)(P),J;I$4,J,P;D	P,P;d(G)(P),P;AM$6,P,a5;D	J,P;C(G)(P),W;I$1,W,W;C	W,(G)(P);a5:A	H,E;A	F,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn11570(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),G;A	E,H
C	l1+12(FP),F
C	48a,K;C	52a,M;a6:R$32,K;j	a3;Q	a2

TEXT ·Fn9206(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,H;D	H,H;C(G)(H),H;U	H,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;N	H,a1
Y(Z)
a0:
C	J,l1+12(FP)
A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a1;A	32(H),G
C	l1+12(FP),F
I$8,F,K;D	K,K;A$775,M;C	M,(G)(K);D	F,K;C	E,(G)(K);A	·_consts+696(SB),K;C(G)(K),K;U	K,a2;A	·_consts+704(SB),M;C(G)(M),M;I$24,M,M;AW$5,K,K;Q	a4;a1:
Y(Z)
a2:
Y(Z)
a3:V$32,K,K;I$32,M,M;a4:V$16,M,P;D	P,P;d(G)(P),P;U	P,a6;C	M,52a;C	K,48a;D	M,P;C(G)(P),J;I$4,J,P;D	P,P;d(G)(P),P;AM$6,P,a5;D	J,P;C(G)(P),W;I$1,W,W;C	W,(G)(P);a5:A	H,E;A	F,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn11570(SB)
A	m+0(FP),E
C	40(E),G;N	G,a1;A	32(E),G;A	E,H
C	l1+12(FP),F
C	48a,K;C	52a,M;a6:R$32,K;j	a3;Q	a2

TEXT ·Fn9207(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,H;D	H,H;C(G)(H),H;U	H,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;N	H,a2
Y(Z)
a0:
C	J,l1+12(FP)
A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,a2;A	32(H),G
C	l1+12(FP),F
I$8,F,K;D	K,K;A$775,M;C	M,(G)(K);D	F,K;C	E,(G)(K);A	·_consts+712(SB),K;C(G)(K),K;N	K,a1;A$28087856,K;a1:I$20,K,M;D	M,M;C(G)(M),M;U	M,a3;I$16,K,K;D	K,K;C(G)(K),K;I$24,K,K;AW$5,M,M;Q	a5;a2:
Y(Z)
a3:
Y(Z)
a4:V$32,M,M;I$32,K,K;a5:V$16,K,P;D	P,P;d(G)(P),P;U	P,a7;D	K,P;C(G)(P),J;U	J,a7;C	K,52a;C	M,48a;I$4,J,P;D	P,P;d(G)(P),P;AM$6,P,a6;D	J,P;C(G)(P),W;I$1,W,W;C	W,(G)(P);a6:A	H,E;A	F,H;A E,8a;S(H,J),16a;O ·gcasmFwdFn11570(SB)
A	m+0(FP),E
C	40(E),G;N	G,a2;A	32(E),G;A	E,H
C	l1+12(FP),F
C	52a,K;C	48a,M;a7:R$32,M;j	a4;Q	a3

TEXT ·Fn9270(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),F;R$1,F;j	a3
C	J,l1+12(FP)
I$56,H,F;D	F,F;d(G)(F),F;I$48,H,H;R$6,F;j	a0;D	H,F;C(G)(F),G;Q	a1;a0:C	H,84a;A$1,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;U	E,a2;A	E,G
A	m+0(FP),E
a1:A	G,H;A	g,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn13712(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a5;A	32(G),H
C	l1+12(FP),J
D	J,G;C	E,(H)(G);I$4,E,E;D	E,E;C(H)(E),E;w$64,E,E;I$8,J,J;D	J,J;R$0,E;A$6,E;A$262,G;z	NE,E,G,E;C	E,(H)(J)
Y(Z)
a2:A	G,E;A$9,H;A$1,J;A$4,G;C	84a,F;Q	a4;a3:A$1,H;A	H,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,a5;A$1,H;A	g,J;A	g,G;A	g,F;a4:A	F,K;A	G,F;A	g,G;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;N	M,a5
Y(Z)
a5:
Y(Z)

TEXT ·Fn9364(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),F;R$1,F;j	ac
C	J,l1+12(FP)
I$56,H,F;D	F,F;d(G)(F),F;V$1,F,F;C	F,F;s$8,F;AV	a9;A$·Fn9364_jt84(SB),K;D F,AP;A(K)(AP<<3),AP;Q(AP);AK$0xD282813B;AK$0xF2B10EDB;AK$0xF2D37D7B;Q a0;AK$0xD287307B;AK$0xF2B10F9B;AK$0xF2D3FD7B;Q a1;AK$0xD29077DB;AK$0xF2B10FDB;AK$0xF2D57D7B;Q a2;AK$0xD29FB7BB;AK$0xF2B1119B;AK$0xF2D5FD7B;Q a3;AK$0xD29F0D7B;AK$0xF2AF4F3B;AK$0xF2C5DD7B;Q a4;AK$0xD287119B;AK$0xF2AF505B;AK$0xF2C45D7B;Q a5;AK$0xD28BC0DB;AK$0xF2AF511B;AK$0xF2C4DD7B;Q a6;AK$0xD28389FB;AK$0xF2AF4C7B;AK$0xF2C45D7B;Q a7;a0:A	·_consts+736(SB),H;C(G)(H),H;I$168,H,H;D	H,H;C(G)(H),H;Q	aa;a1:A	·_consts+736(SB),F;C(G)(F),F;I$172,F,F;D	F,F;C(G)(F),H;Q	aa;a2:A	·_consts+736(SB),F;C(G)(F),F;I$176,F,F;D	F,F;C(G)(F),H;Q	aa;a3:A	·_consts+736(SB),F;C(G)(F),F;I$180,F,F;D	F,F;C(G)(F),H;Q	aa;a4:A	·_consts+736(SB),F;C(G)(F),F;I$120,F,F;D	F,F;C(G)(F),H;Q	aa;a5:A	·_consts+736(SB),F;C(G)(F),F;I$184,F,F;D	F,F;C(G)(F),H;Q	aa;a6:A	·_consts+736(SB),F;C(G)(F),F;I$16,F,F;D	F,F;C(G)(F),H;Q	aa;a7:I$48,H,J;D	J,J;C(G)(J),H;A E,8a;C H,16a;O ·gcasmFwdFn13513(SB);C 24a,E
A	m+0(FP),J
A	32(J),G;A	·_consts+736(SB),F;C(G)(F),F;U	E,a8;I$188,F,F;D	F,F;C(G)(F),H;A	J,E
C	l1+12(FP),J
Q	aa;a8:I$192,F,H;D	H,H;C(G)(H),H;A	J,E
C	l1+12(FP),J
Q	aa;a9:A	g,H;aa:N	H,ab;A E,8a;O ·gcasmFwdFn11438(SB);C 16a,E
A	m+0(FP),H
C	40(H),J;N	J,ad;A	32(H),H;I$16,E,J;D	J,J;A$12,G;C	G,(H)(J);I$8,E,J;D	J,J;A	g,(H)(J);D	E,J;A$94489280513,G;A	G,(H)(J);I$32,E,J;D	J,J;t	g,(H)(J)
C	l1+12(FP),J
I$8,J,G;D	G,G;A$262,F;C	F,(H)(G);D	J,J;C	E,(H)(J);A	·_consts+720(SB),J;A(H)(J),J;I$20,E,G;D	G,G;A	J,(H)(G);A	·_consts+728(SB),J;C(H)(J),J;I$28,E,E;D	E,E;C	J,(H)(E)
Y(Z)
ab:I$8,J,E;D	E,E;A$6,F;C	F,(G)(E);D	J,E;C	H,(G)(E)
Y(Z)
ac:A$1,H;A	H,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;N	G,ad;A$1,H;A	g,J;A	g,G;A	g,F;A	g,K;A E,8a;S(H,J),16a;S(G,F),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),M
C	40(M),M;U	M,ae;ad:
Y(Z)
ae:
Y(Z)

TEXT ·Fn941(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),F;C	96(E),K;V	K,F,K;R$65536,K;AN	a0;O Hp0(SB);Q	a8;a0:
A	E,m+0(FP)
A	32(E),K;V$32,F,F;C	F,80(E);I$28,H,F;D	F,F;C(K)(F),F;N	F,a3;I$16,H,F;D	F,F;C(K)(F),F;V$96,F,H;D	H,M;AA(K)(M),M;U	M,a2;V$68,F,G;D	G,G;C(K)(G),M;I$8,M,M;D	M,M;C(K)(M),M;V$60,F,P;D	P,P;C(K)(P),P;R	M,P;j	a1;V$80,F,F;D	F,F;C(K)(F),F;q	56(E),(K,M);s	M,F;AB	a7;I	F<<4,K,F;q(F),(F,v);A	Ty9(SB),K;s	K,F;j	a6
C	J,l1+12(FP)
A	G,64a;A(v),J;O(J)
A	m+0(FP),J
C	40(J),G;N	G,a5;A	32(J),K;A	J,E
C	l1+12(FP),J
A	64a,G;a1:C(K)(G),H;I$8,H,H;D	H,H;C(K)(H),H;I$8,J,J;D	J,J;R$0,H;A$3,H;A$2,G;z	NE,H,G,H;C	H,(K)(J);Q	a4;a2:A	g,H;A$8641966,J;A	g,G;A E,8a;S(H,J),16a;C G,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),F
C	40(F),K;N	K,a5;A	F,E;Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),J;N	J,a5;A	H,E;a4:C	80(E),H;I$32,H,H;C	H,80(E)
Y(Z)
a5:
Y(Z)
a6:A	F,E;A	K,H;A	Ty1(SB),J;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn9546(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),K;C	80(E),M;C	M,68a;V$16,M,F;C	F,80(E);I$28,H,P;D	P,P;C(K)(P),P;I$24,H,W;D	W,W;d(K)(W),W;A	·_consts+744(SB),f;C(K)(f),f;V$12,M,T;D	T,T;C	f,(K)(T);D	F,f;V$4,M,M;C	M,(K)(f);I$16,H,K;R$8,W;z	EQ,K,g,J;A	P,H;A$9242667,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a4;N	E,a2;A	32(K),E;C	68a,H;V$4,H,J;D	J,J;C(E)(J),J;D	J,J;C(E)(J),J;V$4,J,J;D	J,J;C(E)(J),J;D	J,J;C(E)(J),J;U	J,a0;A	·_consts+752(SB),G;I	J,G,J;D	J,J;C(E)(J),J;Q	a1;a0:A$-1,J;a1:
C	l1+12(FP),G
I$8,G,F;D	F,F;A$4,M;C	M,(E)(F);D	G,G;D	J,J;A	J,(E)(G);Q	a3;a2:C	68a,H;a3:C	H,80(K)
Y(Z)
a4:
Y(Z)

TEXT ·Fn9547(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),K;C	80(E),M;C	M,68a;V$16,M,F;C	F,80(E);I$28,H,P;D	P,P;C(K)(P),P;I$24,H,W;D	W,W;d(K)(W),W;A	·_consts+744(SB),f;C(K)(f),f;V$12,M,T;D	T,T;C	f,(K)(T);D	F,f;V$4,M,M;C	M,(K)(f);I$16,H,K;R$8,W;z	EQ,K,g,J;A	P,H;A$9242667,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a4;N	E,a2;A	32(K),E;C	68a,H;V$4,H,J;D	J,J;C(E)(J),J;D	J,J;C(E)(J),J;V$4,J,J;D	J,J;C(E)(J),J;D	J,J;C(E)(J),J;U	J,a0;A	·_consts+760(SB),G;I	J,G,J;D	J,J;C(E)(J),J;Q	a1;a0:A$-1,J;a1:
C	l1+12(FP),G
I$8,G,F;D	F,F;A$4,M;C	M,(E)(F);D	G,G;D	J,J;A	J,(E)(G);Q	a3;a2:C	68a,H;a3:C	H,80(K)
Y(Z)
a4:
Y(Z)

TEXT ·Fn9548(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),K;C	80(E),M;C	M,68a;V$16,M,F;C	F,80(E);I$28,H,P;D	P,P;C(K)(P),P;I$24,H,W;D	W,W;d(K)(W),W;A	·_consts+744(SB),f;C(K)(f),f;V$12,M,T;D	T,T;C	f,(K)(T);D	F,f;V$4,M,M;C	M,(K)(f);I$16,H,K;R$8,W;z	EQ,K,g,J;A	P,H;A$9242667,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a4;N	E,a2;A	32(K),E;C	68a,H;V$4,H,J;D	J,J;C(E)(J),J;D	J,J;C(E)(J),J;V$4,J,J;D	J,J;C(E)(J),J;D	J,J;C(E)(J),J;U	J,a0;A	·_consts+768(SB),G;I	J,G,J;D	J,J;C(E)(J),J;Q	a1;a0:A$-1,J;a1:
C	l1+12(FP),G
I$8,G,F;D	F,F;A$4,M;C	M,(E)(F);D	G,G;D	J,J;A	J,(E)(G);Q	a3;a2:C	68a,H;a3:C	H,80(K)
Y(Z)
a4:
Y(Z)

TEXT ·Fn9549(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),K;C	80(E),M;C	M,68a;V$16,M,F;C	F,80(E);I$28,H,P;D	P,P;C(K)(P),P;I$24,H,W;D	W,W;d(K)(W),W;A	·_consts+744(SB),f;C(K)(f),f;V$12,M,T;D	T,T;C	f,(K)(T);D	F,f;V$4,M,M;C	M,(K)(f);I$16,H,K;R$8,W;z	EQ,K,g,J;A	P,H;A$9242667,G;A E,8a;S(H,J),16a;S(G,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),M;N	M,a4;N	E,a2;A	32(K),E;C	68a,H;V$4,H,J;D	J,J;C(E)(J),J;D	J,J;C(E)(J),J;V$4,J,J;D	J,J;C(E)(J),J;D	J,J;C(E)(J),J;U	J,a0;A	·_consts+776(SB),G;I	J,G,J;D	J,J;C(E)(J),J;Q	a1;a0:A$-1,J;a1:
C	l1+12(FP),G
I$8,G,F;D	F,F;A$4,M;C	M,(E)(F);D	G,G;D	J,J;A	J,(E)(G);Q	a3;a2:C	68a,H;a3:C	H,80(K)
Y(Z)
a4:
Y(Z)

TEXT ·Fn9613(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),F;N	F,a8;I$16,H,F;D	F,F;C(G)(F),F;V$4,F,F;D	F,F;C(G)(F),F;I$16,F,K;D	K,K;C(G)(K),K;N	K,a0;A$1,E;Q	a7;a0:I$20,F,K;D	K,K;C(G)(K),K;N	K,a1;A$1,E;Q	a7;a1:
C	J,l1+12(FP)
A	·_consts+784(SB),K;I$24,F,M;D	M,M;C(G)(K),H;C(G)(M),K;U	K,a2;A$1,G;Q	a6;a2:I$28,F,K;D	K,K;C(G)(K),K;U	K,a3;A$2,G;Q	a6;a3:I$32,F,K;D	K,K;C(G)(K),K;U	K,a4;I$36,F,F;D	F,F;C(G)(F),G;N	G,a5;a4:A$4,G;Q	a6;a5:A$3,G;a6:A	G,J;A E,8a;S(H,J),16a;O ·gcasmFwdFn11960(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;N	F,a9;A	32(G),G;D	E,H;C(G)(H),J;I$1,J,J;C	J,(G)(H)
C	l1+12(FP),H
D	H,J;C	E,(G)(J);A	H,J;A$776,E;a7:I$8,J,H;D	H,H;C	E,(G)(H)
Y(Z)
a8:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;U	H,aa;a9:
Y(Z)
aa:
Y(Z)

TEXT ·Fn9815(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a9;a0:
A	E,m+0(FP)
V$32,G,G;A	32(E),F;C	G,80(E);R$1,J;j	a1;I$38,H,G;D	G,G;d(F)(G),G;N	G,a2;a1:I$20,H,G;D	G,G;C(F)(G),G;N	G,a2;A	·_consts+792(SB),G;C(F)(G),G;q	56(E),(F,K);s	K,G;AB	a8;I	G<<4,F,G;q(G),(G,v);A	Ty4(SB),H;s	H,G;j	a7;A(v),G;A$9335841,H;A$1,J;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a3;Q	a4;a2:q	·_consts+792(SB),(J,G);C(F)(J),J;C	J,64a;C(F)(G),J;A	·_consts+808(SB),G;I	J<<2,G,J;D	J,J;C(F)(J),H;C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),J
q	56(J),(G,F);C	64a,K;s	F,K;AB	a6;I	K<<4,G,G;q(G),(G,v);A	Ty4(SB),H;s	H,G;j	a5;A(v),G;C	68a,H;A	E,F;A	J,E;A	F,J;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a4;a3:
Y(Z)
a4:C	80(G),E;I$32,E,E;C	E,80(G)
Y(Z)
a5:A	G,E;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	G,E;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn9816(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),J
C	80(E),G;C	96(E),F;V	F,G,F;R$65536,F;AN	a0;O Hp0(SB);Q	a9;a0:
A	E,m+0(FP)
V$32,G,G;A	32(E),F;C	G,80(E);R$1,J;j	a1;I$38,H,G;D	G,G;d(F)(G),G;N	G,a2;a1:I$20,H,G;D	G,G;C(F)(G),G;N	G,a2;A	·_consts+792(SB),G;C(F)(G),G;q	56(E),(F,K);s	K,G;AB	a8;I	G<<4,F,G;q(G),(G,v);A	Ty4(SB),H;s	H,G;j	a7;A(v),G;A$9335841,H;A$1,J;O(G)
A	m+0(FP),G
C	40(G),F;N	F,a3;Q	a4;a2:A	·_consts+792(SB),J;C(F)(J),J;C	J,64a;q	·_consts+816(SB),(J,G);C(F)(J),J;I	J<<2,G,J;D	J,J;C(F)(J),H;C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),J
q	56(J),(G,F);C	64a,K;s	F,K;AB	a6;I	K<<4,G,G;q(G),(G,v);A	Ty4(SB),H;s	H,G;j	a5;A(v),G;C	68a,H;A	E,F;A	J,E;A	F,J;O(G)
A	m+0(FP),G
C	40(G),F;U	F,a4;a3:
Y(Z)
a4:C	80(G),E;I$32,E,E;C	E,80(G)
Y(Z)
a5:A	G,E;A	Ty1(SB),J;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	G,E;A	Ty1(SB),J;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

DATA ·gcf64_41cdcd6500000000+0(SB)/8,$0x41cdcd6500000000
GLOBL ·gcf64_41cdcd6500000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb999999999999a+0(SB)/8,$0x3fb999999999999a
GLOBL ·gcf64_3fb999999999999a(SB),RODATA|NOPTR,$8
DATA ·gcf64_41dfffffffc00000+0(SB)/8,$0x41dfffffffc00000
GLOBL ·gcf64_41dfffffffc00000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3feff7ced916872b+0(SB)/8,$0x3feff7ced916872b
GLOBL ·gcf64_3feff7ced916872b(SB),RODATA|NOPTR,$8
DATA ·gcf64_3feccccccccccccd+0(SB)/8,$0x3feccccccccccccd
GLOBL ·gcf64_3feccccccccccccd(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_42c80000+0(SB)/4,$0x42c80000
GLOBL ·gcf32_42c80000(SB),RODATA|NOPTR,$4
DATA ·gcf32_3f333333+0(SB)/4,$0x3f333333
GLOBL ·gcf32_3f333333(SB),RODATA|NOPTR,$4
DATA ·gcf64_3ff3333333333333+0(SB)/8,$0x3ff3333333333333
GLOBL ·gcf64_3ff3333333333333(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f847ae147ae147b+0(SB)/8,$0x3f847ae147ae147b
GLOBL ·gcf64_3f847ae147ae147b(SB),RODATA|NOPTR,$8
TEXT ·Fn12048_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn12048(SB),E
A E,ret+0(FP)
Y
TEXT ·Fn9364_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn9364(SB),E
A E,ret+0(FP)
Y
