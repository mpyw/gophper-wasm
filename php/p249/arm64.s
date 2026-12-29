//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp16 ·gcasmH16
#define Hp19 ·gcasmH19
#define Hp338 ·gcasmH338
#define Hp48 ·gcasmH48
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
#define J R5
#define K R2
#define L R6
#define M CBNZW
#define N NO_LOCAL_POINTERS
#define O CALL
#define P CMPW
#define Q JMP
#define R R7
#define S R10
#define T STPW
#define U R8
#define V CBZW
#define W SUB
#define X R11
#define Y R9
#define Z MOVBU
#define c ZR
#define d R12
#define f R30
#define g RET
#define j R13
#define k BNE
#define l R15
#define n R14
#define q MOVB
#define r R17
#define s AND
#define t FMOVD
#define u BEQ
#define v R16
#define w CSEL
#define y CMP
#define z R26
#define AA LDP
#define AB MOVHU
#define AC WORD
#define AD UBFX
#define AE BHS
#define AF CSET
#define AG R19
#define AH BGT
#define AI TBZ
#define AJ CMNW
#define AK TBNZ
#define AL ORR
#define AM R20
#define AN TSTW
#define AO MOVH
#define AP R21
#define AQ BHI
#define AR BLE
#define AS EOR
#define AT BLO
#define AU R22
#define AV R23
#define AW BGE
#define AY LSL
#define AZ FADDD
#define Aa R24
#define Ac EXTRW
#define Ad BLS
#define Af R27
#define Ag MULW
#define Ah HINT
#define Aj LSR
#define Ak RORW
#define Al FCMPD
#define Am R25
#define An MADD
#define Aq BLT
#define Ar UBFIZ
#define As SDIVW
#define At SBFX
#define Au MADDW
#define Av MUL
#define Aw UMULH
TEXT ·Fn10151(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,72a;W$32,J,G;C	G,80(E);W$1,J,L;D	L,L;q	c,(F)(L);A	·_consts+448(SB),R;Z(F)(R),R;AK$0,R,a0;D	G,J;A$8690115,L;C	L,(F)(J);A$2,H;A$9565637,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),F
C	40(F),J;V	J,a3;Q	a4;a0:
C	K,l1+12(FP)
A	L,80a;I$28,H,L;D	L,L;C(F)(L),H;W$16,J,L;D	L,L;W$1,J,R;C	R,(F)(L);W$16,J,G;A$9136266,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;AJ$1,E;u	a3;A	F,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a4;A	32(H),G
C	l1+12(FP),F
I$8,F,J;D	J,J;A$775,L;C	L,(G)(J);D	F,J;C	E,(G)(J);A	·_consts+456(SB),J;C(G)(J),J;D	J,J;C(G)(J),J;M	J,a6;a1:A	80a,F;Z(G)(F),F;P$1,F;u	a2;A	H,F;Q	a3;a2:A	·_consts+456(SB),F;C(G)(F),G;A	H,E;A	G,H;A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn9926(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$16,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;I$8,E,F;D	F,F;A$7669,J;C	J,(G)(F);I$12,E,F;D	F,F;C	c,(G)(F);D	E,F;A	c,(G)(F);A	·_consts+456(SB),F;C	E,(G)(F);A	K,F;a3:C	72a,E;C	E,80(F)
g(f)
a4:
g(f)
a5:A	E,H;A	F,J
C	l1+12(FP),F
a6:C	J,76a;D	J,J;C(G)(J),K;A	H,E;A	F,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn11571(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A	32(E),G;C	76a,F;I$8,F,F;D	F,F;C(G)(F),F;M	F,a5;A	E,H;Q	a1

TEXT ·Fn10304(SB),$48-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),F;M	F,ac;I$16,H,E;D	E,E;C(G)(E),E;W$16,E,E;D	E,E;C(G)(E),E;V	E,aa;I$64,E,H;D	H,H;C(G)(H),H;M	H,a0;A$-1,E;Q	a9;a0:I$4,H,F;D	F,F;C(G)(F),F;P$1,F;u	a1;A	c,E;Q	a9;a1:I$68,E,E;D	E,E;C(G)(E),F;M	F,a2;I$48,H,F;D	F,F;C(G)(F),F;M	F,a7;Q	a5;a2:I$4,F,J;D	J,J;C(G)(J),J;P$2,J;k	a4;I$24,F,H;D	H,H;C(G)(H),H;M	H,a3;A	c,E;Q	a9;a3:A	H,F;Q	a7;a4:P$18,J;k	a8;D	F,F;C(G)(F),F;M	F,a7;a5:I$44,H,H;D	H,H;C(G)(H),H;M	H,a6;A	c,E;Q	a9;a6:A	H,F;a7:C	F,(G)(E);A$1,E;Q	a9;a8:A	c,E;a9:P$1,E;u	ab;aa:I$8,K,E;D	E,E;A$2,H;C	H,(G)(E)
g(f)
ab:I$8,K,E;D	E,E;A$3,H;C	H,(G)(E)
g(f)
ac:
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;M	H,ad
g(f)
ad:
g(f)

TEXT ·Fn10400(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,64a;W$16,J,G;C	G,80(E);I$28,H,L;D	L,L;C(F)(L),H;W$12,J,L;D	L,L;W$8,J,R;C	R,(F)(L);D	G,L;W$4,J,J;C	J,(F)(L);A$9237720,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;AJ$1,E;u	a4;A	32(F),G;C	64a,J;W$4,J,L;D	L,L;C(G)(L),H;W$8,J,J;D	J,J;C(G)(J),K;A	F,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn10399(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a3;V	E,a2;C	E,84a;A	32(G),F
C	l0+8(FP),J
I$16,J,J;D	J,J;C(F)(J),J;W$52,J,J;D	J,J;I$8,E,L;D	L,L;C(F)(J),J;A(F)(L),R;CBNZ	R,a0;C	J,68a;A	L,96a;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),F;A	96a,K;A(F)(K),R;C	84a,E
A	m+0(FP),G
C	68a,J;a0:I$16,J,L;D	L,L;C(F)(L),L;I$12,J,J;D	J,J;C(F)(J),J;AL	R,J,J;I	J<<2,L,J;D	J,J;C(F)(J),J;AJ$1,J;u	a1;I	L,J,J;I$24,J,U;D	U,U;C(F)(U),U;P	U,E;u	aa;C	L,72a;A	R,88a;Q	ab;a1:A	c,H;Q	a5;a2:A	G,F;Q	a4;a3:
g(f)
a4:C	64a,E;C	E,80(F)
g(f)
a5:I$4,E,K;D	K,K;Z(F)(K),K;AK$6,K,a6;D	E,K;C(F)(K),J;W$1,J,L;C	L,(F)(K);P$1,J;k	a6;C	H,76a;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;M	G,a3;A	32(K),F;C	76a,H;A	K,G;a6:M	H,a7
C	l1+12(FP),H
A$2,E;Q	a9;a7:D	H,E;C(F)(E),E
C	l1+12(FP),H
D	H,K;C	E,(F)(K);I$4,E,K;D	K,K;Z(F)(K),K;AI$6,K,a8;A$6,E;Q	a9;a8:D	E,E;C(F)(E),K;I$1,K,K;C	K,(F)(E);A$262,E;a9:I$8,H,H;D	H,H;C	E,(F)(H);A	G,F;Q	a4;aa:A	J,H;Q	a5;ab:I$16,J,Y;D	Y,Y;A(F)(Y),Y;y	Y,R;k	ac;V	U,ac;I$16,U,Y;D	Y,Y;C(F)(Y),Y;I$16,E,S;D	S,S;C(F)(S),S;P	Y,S;k	ac;C	J,80a;I$20,U,H;I$20,E,K;A	G,E;A	Y,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;V	E,ae;C	84a,E;A	F,G;C	72a,L;A	88a,R;A	J,F;C	80a,J;ac:I$12,J,J;D	J,J;C(F)(J),J;AJ$1,J;u	ad;I	L,J,J;I$24,J,U;D	U,U;C(F)(U),U;P	U,E;k	ab;Q	aa;ad:A	c,H;Q	a5;ae:C	84a,E;A	F,G;A	J,F;C	80a,J;Q	aa

TEXT ·Fn10503(SB),$144-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,104a;W$48,J,G;C	G,80(E);W$24,J,L;D	L,L;A	c,(F)(L);I$28,H,L;D	L,L;C(F)(L),H;D	G,L;W$8,J,R;C	R,(F)(L);W$44,J,L;D	L,L;W$16,J,R;C	R,(F)(L);W$40,J,L;D	L,L;W$24,J,J;C	J,(F)(L);A$8784345,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ad;AJ$1,E;u	af;A	32(F),J
C	l0+8(FP),L
I$16,L,L;D	L,L;C(J)(L),L;W$32,L,L;D	L,L;C(J)(L),L;V	L,ac;D	L,R;C(J)(R),R;V	R,ac;I$14,L,L;D	L,L;Z(J)(L),L;P$1,L;k	a0;A	F,E;A	c,H;A$9049254,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,ad;Q	af;a0:C	R,108a;C	104a,L;W$8,L,U;D	U,U;W$16,L,L;D	L,L;A(J)(L),H;C	80(F),L;C	L,112a;W$16,L,Y;W$8,L,S;D	S,S;W$12,L,K;I$8,R,G;C	G,116a;A(J)(U),L;A	L,120a;C	Y,80(F);A	H,(J)(S);A	F,E;STP(E,H),8a;T(K,G),24a;O ·gcasmFwdFn37388(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;AI$31,E,a1;C	112a,E;A	J,L;A$-1,H;A	F,J;Q	ab;a1:C	112a,L;W$12,L,R;D	R,R;W$10,L,L;D	L,L;AB(J)(R),R;AO	R,102a;AB(J)(L),J;AO	J,100a;A	F,E;C	108a,H;A	120a,K;A	c,G;A	c,F;A E,8a;C H,16a;A K,24a;T(G,F),32a;O ·gcasmFwdFn37387(SB);C 40a,E
A	m+0(FP),J
A	32(J),L;V	E,aa;C	108a,F;I$24,F,R;D	R,R;C(L)(R),R;AK$1,R,a9;AK$3,R,a8;I$64,F,F;D	F,F;C(L)(F),F;A	120a,R;I	R<<4,F,F;D	F,R;C(L)(R),H;V	H,a3;I$84,H,R;D	R,R;AB(L)(R),R;P$1,R;k	a3;I$4,F,R;D	R,R;C(L)(R),R;V	R,a2;D	R,R;Z(L)(R),R;AK$6,R,a3;a2:I$8,F,R;D	R,R;C(L)(R),R;V	R,a7;a3:I$4,F,K;D	K,K;C(L)(K),G;M	G,a4;A	K,128a;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn37381(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;A	128a,F;C	E,(G)(F);V	E,a6;A	K,J;A	G,L;A	E,G;a4:I$22,G,E;D	E,E;AB	100a,H;AO	H,(L)(E);I$20,G,E;D	E,E;AB	102a,H;AO	H,(L)(E);C	112a,E;P$8,E;u	a5;W$8,E,H;D	H,H;A(L)(H),H;I$96,G,K;D	K,K;A	H,(L)(K);a5:AF	NE,H;I$7,G,K;D	K,K;q	H,(L)(K);D	G,H;C(L)(H),K;AL$32,K,K;C	K,(L)(H);A	c,H;Q	ab;a6:A	K,E;C	116a,H;A$14,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37398(SB)
A	m+0(FP),F
A	32(F),J;C	112a,E;A	J,L;A$-1,H;A	F,J;Q	ab;a7:A	J,E;C	116a,H;A$28,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37398(SB)
A	m+0(FP),F
A	32(F),J;C	112a,E;A	J,L;A$-1,H;A	F,J;Q	ab;a8:A	J,E;C	116a,H;A$34,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37398(SB)
A	m+0(FP),F
A	32(F),J;C	112a,E;A	J,L;A$-1,H;A	F,J;Q	ab;a9:A	J,E;C	116a,H;A$25,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37398(SB)
A	m+0(FP),F
A	32(F),J;C	112a,E;A	J,L;A$-1,H;A	F,J;Q	ab;aa:C	112a,E;A$-1,H;ab:C	E,80(J)
C	l1+12(FP),E
I$8,E,E;D	E,E;P$0,H;A$2,H;A$3,K;w	NE,H,K,H;C	H,(L)(E);A	J,F;Q	af;ac:A	F,E;A$8521288,H;A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn13880(SB)
A	m+0(FP),G
C	40(G),F;V	F,ae;ad:
g(f)
ae:A	G,F;af:C	104a,E;C	E,80(F)
g(f)

TEXT ·Fn10661(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	ad;a0:A	32(E),F;W$32,G,G;C	G,80(E);AA	·_consts+464(SB),(G,J);C(F)(J),J;AA	56(E),(L,R);C(F)(G),G;y	R,J;AE	ac;I	J<<4,L,F;AA(F),(F,z);A	Ty0(SB),J;y	J,F;k	ab
A	E,m+0(FP)
C	H,l0+8(FP)
A(z),F;AY$2,G,G;I$8,G,K;A$1,H;O(F)
A	m+0(FP),G
C	40(G),F;M	F,a1;A	32(G),F;A	·_consts+480(SB),J;C(F)(J),F;AA	56(G),(J,L);y	L,F;AE	aa;I	F<<4,J,F;AA(F),(F,z);A	Ty1(SB),H;y	H,F;k	a9;C	E,64a;A(z),H;A	G,E;O(H)
A	m+0(FP),H
C	40(H),K;M	K,a1;A	32(H),G;C	64a,F;I$4,F,J;D	J,J;C	E,(G)(J);A	·_consts+472(SB),J;C(G)(J),G;AA	56(H),(J,L);y	L,G;AE	a8;I	G<<4,J,G;AA(G),(E,z);A	Ty0(SB),G;y	G,E;k	a7;A(z),G;A	H,E;A$1,H;A$712,K;O(G)
A	m+0(FP),G
C	40(G),F;M	F,a1;C	E,68a;A	32(G),F;C	64a,J;D	J,J;C	E,(F)(J);I$92,E,H;C	H,60a;A	G,E;A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn10579(SB)
A	m+0(FP),E
C	40(E),G;M	G,a1;A	32(E),K;C	68a,G;I$88,G,F;D	F,F;C	60a,J;C	J,(K)(F);I$56,G,H;C	H,56a;A E,8a;C H,16a;O ·gcasmFwdFn10576(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),G;C	68a,F;I$704,F,J;D	J,J;A$4096,H;C	H,(G)(J);I$24,F,J;D	J,J;C	c,(G)(J);I$52,F,J;D	J,J;C	56a,L;C	L,(G)(J);A	·_consts+488(SB),J;C(G)(J),G;AA	56(E),(J,L);y	L,G;AE	a6;I	G<<4,J,G;AA(G),(G,z);A	Ty2(SB),J;y	J,G;k	a5;A(z),K;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a1;A	32(K),G;C	68a,F;I$700,F,J;D	J,J;C	E,(G)(J)
C	l0+8(FP),H
I$864,H,J;D	J,J;C(G)(J),J;I$164,J,J;D	J,J;C(G)(J),G;AA	56(K),(J,L);y	L,G;AE	a4;I	G<<4,J,G;AA(G),(E,z);A	Ty2(SB),G;y	G,E;k	a3;A(z),G;A	K,E;O(G)
A	m+0(FP),K
C	40(K),G;V	G,a2;a1:A	c,E
C E,r0+16(FP)
g(f)
a2:A	32(K),H;C	68a,G;D	G,G;C	E,(H)(G);C	80(K),H;I$32,H,H;C	H,80(K);C	64a,E
C E,r0+16(FP)
g(f)
a3:A	G,H;A	Ty3(SB),K;O	Tsig(SB);a4:O	Tbnd(SB);a5:A	G,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	G,H;A	Ty3(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,E;A	Ty3(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	F,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:Ah$0;Q	ad

TEXT ·Fn10662(SB),$64-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	96(E),J;W	J,F,J;P$65536,J;AW	a0;O Hp16(SB);Q	aa;a0:A	32(E),J;W$32,F,F;C	F,80(E);A	·_consts+464(SB),F;A	·_consts+496(SB),L;C(J)(L),L;AA	56(E),(R,U);C(J)(F),F;y	U,L;AE	a9;I	L<<4,R,J;AA(J),(J,z);A	Ty4(SB),L;y	L,J;k	a8
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
AY$2,F,J;I$20,J,J;s$-8,J,J;C	J,36a;A(z),L;I	F<<2,J,F;I$72,F,K;A	H,G;A$1,H;O(L)
A	m+0(FP),F
C	40(F),J;M	J,a1;V	E,a3;A	32(F),G;I$12,E,J;D	J,J
C	l0+8(FP),L
q	L,(G)(J);C	36a,J;I	E,J,J;I$26,J,R;D	R,R;q	L,(G)(R);I$8,E,L;D	L,L;C	J,(G)(L);A	·_consts+504(SB),R;C(G)(R),G;AA	56(F),(R,U);y	U,G;AE	a7;I	G<<4,R,G;AA(G),(G,z);A	Ty1(SB),H;y	H,G;k	a6;C	E,44a;C	J,40a;A	L,48a;A(z),H;A	F,E;O(H)
A	m+0(FP),H
C	40(H),K;M	K,a1;A	32(H),F;I$32,E,J;D	J,J;A(F)(J),J;C	40a,L;I$60,L,R;D	R,R;A	J,(F)(R);I$24,E,J;D	J,J;A(F)(J),J;I$52,L,R;D	R,R;A	J,(F)(R);I$16,E,J;D	J,J;A(F)(J),J;I$44,L,R;D	R,R;A	J,(F)(R);I$8,E,J;D	J,J;A(F)(J),J;I$36,L,R;D	R,R;A	J,(F)(R);D	E,J;A(F)(J),J;I$28,L,L;D	L,L;A	J,(F)(L);A	48a,J;C(F)(J),J;I$28,J,J;D	J,J;C(F)(J),F;AA	56(H),(J,L);y	L,F;AE	a5;I	F<<4,J,F;AA(F),(E,z);A	Ty5(SB),F;y	F,E;k	a4;A(z),F;A	H,E;C	44a,H
C	l1+12(FP),K
C	l2+16(FP),G
O(F)
A	m+0(FP),F
C	40(F),J;V	J,a2;a1:A	c,E
C E,r0+24(FP)
g(f)
a2:C	44a,E;a3:C	80(F),H;I$32,H,H;C	H,80(F)
C E,r0+24(FP)
g(f)
a4:A	F,H;A	Ty3(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	G,E;A	Ty3(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	J,E;A	L,H;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Ah$0;Q	aa

TEXT ·Fn11011(SB),$128-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;A	F,112a;C	80(E),F;C	F,96a;A$4304,J;W	J,F,J;C	J,100a;C	J,80(E);W$144,F,H;C	H,108a;A	c,K;A$144,G;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB);C	100a,F;D	F,J
C	l0+8(FP),L
A	112a,R;C	L,(R)(J);C	96a,J;A$4300,L;W	L,J,L;D	L,L;A$47,U;C	U,(R)(L);A$4296,L;W	L,J,L;D	L,L
C	l1+12(FP),U
C	U,(R)(L);A$4240,L;W	L,J,H;C	H,104a
A	m+0(FP),E
A$4096,K;A$8607028,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11088(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;M	F,a2;C	104a,H;C	108a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn14104(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a2;V	E,a0;C	96a,L;Q	a4;a0:A	32(G),F;A	·_consts+512(SB),J;C	96a,L;I	L,J,J;A$4304,R;W	R,J,J;D	J,J;C(F)(J),F;s$61440,F,F;P$32768,F;k	a4;A	G,E;C	104a,H;A$8685424,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37934(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a2;C	96a,F;A$4280,J;W	J,F,H;C	H,108a;A	E,K;A	G,E;C	104a,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13760(SB)
A	m+0(FP),E
C	40(E),F;M	F,a2;A	32(E),L;C	96a,R;A$4280,U;W	U,R,U;D	U,U;C(L)(U),U;V	U,a1;A	·_consts+520(SB),R;q	c,(L)(R);A	·_consts+528(SB),R;C	c,(L)(R);C	108a,H;A$1,K;A	c,G;A$8505,F
C	l2+16(FP),J
A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn13390(SB);C 40a,E
A	m+0(FP),E
C	40(E),L;M	L,a2;a1:C	108a,H;A E,8a;C H,16a;O ·gcasmFwdFn13768(SB)
A	m+0(FP),K
C	40(K),G;V	G,a3;a2:
g(f)
a3:A	K,G;C	96a,L;a4:C	L,80(G)
g(f)

TEXT ·Fn11022(SB),$96-12
N
A m+0(FP),E
A	32(E),G;A	·_consts+536(SB),F;C(G)(F),F;M	F,a7
A	E,m+0(FP)
A	·_consts+544(SB),F;C(G)(F),F;V	F,a1;I$16,F,J;D	J,J;C(G)(J),K;P$2,K;AT	a0;I	F,K,J;I$19,J,J;D	J,J;Z(G)(J),G;P$47,G;k	a6;I$20,F,H;W$1,K,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11472(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a9;A	32(G),H;Q	a8;a0:V	K,a1;I$20,F,J;D	J,J;Z(G)(J),G;P$47,G;k	a6;a1:A E,8a;O ·gcasmFwdFn37763(SB)
A	m+0(FP),E
A$9229386,H;A$61,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),H
A	32(H),K;A$9229386,G;P	G,E;u	a5;A	·_consts+552(SB),F;I	E,F,F;W	G,F,F;D	F,F;Z(K)(F),F;W	G,E,G;M	F,a4;A	·_consts+560(SB),F;C(K)(F),F;V	F,a3;D	F,J;C(K)(J),J;V	J,a2;C	E,68a;C	G,80a;I$4,F,F;Q	ae;a2:A	c,E;Q	aa;a3:A	c,E;Q	aa;a4:A	c,E;Q	aa;a5:A	c,E;Q	aa;a6:I$20,F,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn11472(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a9;A	32(G),H;Q	a8;a7:A	F,E
C E,r0+8(FP)
g(f)
a8:A	·_consts+536(SB),K;C	E,(H)(K);A	E,F;Q	a7;a9:A	c,E
C E,r0+8(FP)
g(f)
aa:V	E,ab;D	E,G;Z(K)(G),K;M	K,ac;ab:A	H,E;A$8690538,H;A E,8a;C H,16a;O ·gcasmFwdFn11471(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a9;A	32(K),H;Q	a8;ac:C	E,84a;A	E,K;A	H,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	84a,H;I	E,H,F;W$1,F,F;D	F,F;Z(G)(F),G;P$47,G;AF	EQ,G;W	G,E,G;A	K,E;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11472(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a9;A	32(K),H;Q	a8;ad:I$4,L,L;A	F,H;C	80a,G;A	U,J;A	L,F;ae:C	J,76a;C	F,72a;A	H,E;A$9229386,H;A	J,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn38000(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;M	E,af;C	76a,L;C	68a,R;I	R,L,L;A$9229386,U;W	U,L,U;D	U,U;Z(J)(U),U;P$61,U;k	ag;Q	ah;af:C	68a,R;ag:C	72a,L;D	L,U;C(J)(U),U;M	U,ad;Q	ai;ah:A$9229385,G;W	G,L,E;A	F,H;A	J,K;Q	aa;ai:A	F,H;A	J,K;A	c,E;Q	aa

TEXT ·Fn11163(SB),$128-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),J;C	80(E),L;C	L,100a;W$272,L,R;C	R,80(E);I$4,H,U;D	U,U;C(J)(U),U;I$4,U,Y;D	Y,Y;C(J)(Y),Y;AK$31,Y,a1
C	H,l0+8(FP)
C	G,l2+16(FP)
C	R,116a;A	Y,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn14037(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;A	32(F),J;AI$31,E,a2;A	·_consts+304(SB),L;C(J)(L),H;P$6,H;k	a0;A	c,E;Q	a5;a0:P$27,H;u	a5
C	l0+8(FP),L
I$101,L,R;D	R,R;Z(J)(R),R;AK$0,R,a2;C	E,112a;C	H,104a;C	100a,J;W$256,J,K;A	F,E;A$256,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn10949(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;A	32(F),U;C	100a,Y;W$264,Y,S;D	S,S;C	E,(U)(S);W$268,Y,Y;D	Y,Y;C	104a,S;C	S,(U)(Y);C	116a,R;D	R,Y
C	l2+16(FP),S
C	S,(U)(Y);A	F,E
C	l0+8(FP),H
A	c,K;A$8,G;A	c,F;A$4,J;A$8619279,L;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;C R,40a;O ·gcasmFwdFn11193(SB)
A	m+0(FP),E
C	40(E),U;M	U,a3;A	32(E),J;A	E,F;C	112a,E;Q	a2;a1:D	U,L;C(J)(L),F;A	K,H;A$1,K;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn37951(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a3;A	32(J),F;A	F,J
A	m+0(FP),F
a2:A	·_consts+568(SB),L;Z(J)(L),J;P$1,J;k	a5;C	E,108a;A	F,E;A	c,H;A	c,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn8856(SB)
A	m+0(FP),F
C	40(F),J;V	J,a4;a3:A	c,E
C E,r0+24(FP)
g(f)
a4:C	108a,E;a5:C	100a,H;C	H,80(F)
C E,r0+24(FP)
g(f)

TEXT ·Fn11220(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;M	K,a0;I$128,H,J;D	J,J;C(F)(J),J;I$136,H,L;D	L,L;A(F)(L),L;I$144,H,R;D	R,R;A(F)(R),R;I	L,J,J;W	L,R,L;Q	a1;a0:I$16,K,R;D	R,R;C(F)(R),L;I$20,K,J;a1:I$100,H,R;D	R,R;C(F)(R),F;AK$2,F,a3;AI$3,F,a2;A	J,H;A$13,K;A	L,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37982(SB);C 32a,E
C E,r0+16(FP)
g(f)
a2:A	J,H;A$10,K;A	L,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37982(SB);C 32a,E
C E,r0+16(FP)
g(f)
a3:
A	E,m+0(FP)
A	R,80a;C	F,68a;C	L,72a;C	J,76a;A	J,H;A$13,K;A	L,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37982(SB);C 32a,E;C	E,64a
A	m+0(FP),E
C	76a,H;A$10,K;C	72a,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37982(SB);C 32a,E
A	m+0(FP),F
A	32(F),F;C	64a,H;V	H,a4;I$1,H,K;P	K,E;k	a5;a4:M	E,a6;A	c,E
C E,r0+16(FP)
g(f)
a5:P	H,E;w	LO,E,c,K;V	K,a7;a6:C	68a,H;s$-5,H,H;A	80a,K;C	H,(F)(K)
C E,r0+16(FP)
g(f)
a7:C	68a,K;s$-13,K,K;AL$8,K,K;A	80a,G;C	K,(F)(G);A	H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn11232(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),K;C	K,72a;W$16,K,K;C	K,84a;C	K,80(E);A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;V	E,a0
C	l0+8(FP),H
A	H,F;A	E,J;Q	a7;a0:A	·_consts+576(SB),F;C(G)(F),F;AA	56(K),(J,L);y	L,F;AE	a5;I	F<<4,J,F;AA(F),(F,z);A	Ty4(SB),H;y	H,F;k	a4;A(z),F
C	l0+8(FP),H
A$1,G;A	E,J;A	K,E;A	J,K;O(F)
A	m+0(FP),F
C	40(F),J;M	J,a1;C	E,80a;A	32(F),J;C	72a,L;W$8,L,L;D	L,L;A$13,R;C	R,(J)(L);C	84a,G;D	G,L
C	l1+12(FP),R
C	R,(J)(L);A$28087856,H;A	E,K;A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13284(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,a2;a1:A	c,E
C E,r0+16(FP)
g(f)
a2:A	32(F),K;C	80a,H;I$4,H,G;D	G,G;Z(K)(G),G;P$0,E;CSETM	EQ,J;AK$6,G,a3;D	H,G;C(K)(G),L;W$1,L,R;C	R,(K)(G);P$1,L;k	a3;C	J,76a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),F
C	76a,J;a3:C	72a,H;C	H,80(F);A	J,E
C E,r0+16(FP)
g(f)
a4:A	F,E;A	Ty3(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:W$1,E,E;I$1,H,H;a7:D	H,L;Z(G)(L),L;W$48,L,R;AL$32,L,U;W$97,U,U;P$10,R;AF	LO,R;P$26,U;AF	LO,U;AL	U,R,R;M	R,a8;W$43,L,R;P$3,R;AQ	a9;P$44,L;u	a9;a8:P$1,E;k	a6;Q	aa;a9:A	K,F;A$-1,J;Q	a3;aa:A	J,E;Q	a0

TEXT ·Fn11349(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),J;C	J,76a;W$16,J,G;C	G,80(E);D	G,J;C	K,(F)(J);A	·_consts+584(SB),J;C(F)(J),H;C	H,80a;A$8391047,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37939(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;M	F,a0;A	32(E),J
C	l0+8(FP),H
I$44,H,L;D	L,L;C(J)(L),R;I$60,H,U;D	U,U;C(J)(U),Y;A	c,S;W	Y,S,X;P	X,R;u	a1;A	L,96a;A	U,88a
C	l2+16(FP),X
A$1,K;Q	a2;a0:
g(f)
a1:A$9720376,H;A$2,K;A$1,G;C	80a,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn37951(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a0;C	76a,E;C	E,80(J)
g(f)
a2:AD$3,S,$29,d;s$536870904,d,d;I	X,d,d;D	d,d;A(J)(d),d;D	S,j;Aj	j,d,d;AI$0,d,a4;C	S,84a;M	K,a3;A$9716809,H;A$2,K;A$1,G;C	80a,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn37951(SB);C 32a,E
A	m+0(FP),E
C	40(E),J;M	J,a0
C	l0+8(FP),H
C	84a,S;a3:A$8,K;A	S,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11341(SB)
A	m+0(FP),E
C	40(E),F;M	F,a0;A	32(E),J;A	88a,L;C(J)(L),Y;A	96a,U;C(J)(U),R
C	l0+8(FP),H
A	U,L;A	88a,U;C	84a,S
C	l2+16(FP),X
A	c,K;a4:I$1,S,S;I	Y,R,d;P	d,S;AT	a2;Q	a1

TEXT ·Fn11377(SB),$64-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$25,K,F;D	F,F;Z(G)(F),F;P$8,F;k	a0;I$24,K,E;D	E,E;A$49,H;q	H,(G)(E);I$26,K,E;D	E,E;AO	c,(G)(E);I$8,K,E;D	E,E;A$-1,H;A	H,(G)(E);A$16,E;A	c,H;Q	a3;a0:AN$6,F;u	a1;I$24,K,E;D	E,E;A$70,H;q	H,(G)(E);I$26,K,E;D	E,E;AO	c,(G)(E);I$8,K,E;D	E,E;A$-1,H;A	H,(G)(E);A$16,E;A	c,H;Q	a3;a1:I$124,H,F;D	F,F;C(G)(F),J;I$4,K,L;D	L,L;C(G)(L),R;I	R<<4,J,R;I$9,R,U;D	U,U;Z(G)(U),U;V	U,a2;D	R,R;C(G)(R),U;D	U,U;C(G)(U),Y;W$1,Y,S;C	S,(G)(U);P$1,Y;k	a2
A	E,m+0(FP)
C	K,l1+12(FP)
A	F,48a;A	L,40a;C(G)(R),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	32(K),G;A	48a,E;C(G)(E),J
C	l1+12(FP),K
A	40a,L;a2:C(G)(L),E;I	E<<4,J,E;I$8,E,E;D	E,E;A$1,H;C	H,(G)(E);I$24,K,E;D	E,E;C	c,(G)(E);A$-1,E;A	E,(G)(L);A$12,E;A$-1,H;a3:I	E,K,E;D	E,E;C	H,(G)(E)
g(f)
a4:
g(f)

TEXT ·Fn11434(SB),$80-12
N
A m+0(FP),E
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),F;W$32,G,G;C	G,80(E);A	·_consts+592(SB),G;C(F)(G),H;D	H,G;C(F)(G),G;V	G,a1;I$216,H,G;D	G,G;C(F)(G),G;AA	56(E),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),H;y	H,G;k	a8;A(z),K;A$8,H;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	E,G;A	K,E;Q	a6;a1:I$8,H,G;D	G,G;C(F)(G),J;I$8,J,J;C	J,(F)(G);I$12,H,G;D	G,G;C(F)(G),L;I$20,H,R;D	R,R;P	J,L;w	HI,L,J,J;C	J,(F)(G);C(F)(R),G;V	G,a3;D	G,K;C(F)(K),K;V	K,a2;I$16,H,J;D	J,J;C(F)(J),J;I$4,G,L;D	L,L;C(F)(L),L;I$4,G,U;AS	L,U,L;AS	J,L,J;Ak$16,J,L;AS	J,L,L;A$4278255360,U;s	U,L,L;Ak$8,J,J;AS	L>>8,J,J;P	J,K;u	a2;A$9034478,H;A E,8a;C H,16a;O ·gcasmFwdFn11412(SB)
A	m+0(FP),K
C	40(K),K;M	K,a4;O Hp16(SB);Q	a7;a2:C	K,(F)(R);Q	a6;a3:A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11424(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a5;a4:A	c,E
C E,r0+8(FP)
g(f)
a5:A	E,H;A	G,E;A	H,G;a6:C	80(E),H;I$32,H,H;C	H,80(E);A	G,E
C E,r0+8(FP)
g(f)
a7:Q	a7;a8:A	G,E;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn11435(SB),$80-12
N
A m+0(FP),E
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),F;W$32,G,G;C	G,80(E);A	·_consts+592(SB),G;C(F)(G),H;D	H,G;C(F)(G),G;V	G,a1;I$216,H,G;D	G,G;C(F)(G),G;AA	56(E),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),H;y	H,G;k	a8;A(z),K;A$16,H;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	E,G;A	K,E;Q	a6;a1:I$8,H,G;D	G,G;C(F)(G),J;I$16,J,J;C	J,(F)(G);I$12,H,G;D	G,G;C(F)(G),L;I$24,H,R;D	R,R;P	J,L;w	HI,L,J,J;C	J,(F)(G);C(F)(R),G;V	G,a3;D	G,K;C(F)(K),K;V	K,a2;I$16,H,J;D	J,J;C(F)(J),J;I$12,G,L;D	L,L;C(F)(L),L;I$12,G,U;AS	L,U,L;AS	J,L,J;Ak$16,J,L;AS	J,L,L;A$4278255360,U;s	U,L,L;Ak$8,J,J;AS	L>>8,J,J;P	J,K;u	a2;A$9034478,H;A E,8a;C H,16a;O ·gcasmFwdFn11412(SB)
A	m+0(FP),K
C	40(K),K;M	K,a4;O Hp16(SB);Q	a7;a2:C	K,(F)(R);Q	a6;a3:A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11424(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a5;a4:A	c,E
C E,r0+8(FP)
g(f)
a5:A	E,H;A	G,E;A	H,G;a6:C	80(E),H;I$32,H,H;C	H,80(E);A	G,E
C E,r0+8(FP)
g(f)
a7:Q	a7;a8:A	G,E;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn11436(SB),$80-12
N
A m+0(FP),E
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),F;W$32,G,G;C	G,80(E);A	·_consts+592(SB),G;C(F)(G),H;D	H,G;C(F)(G),G;V	G,a1;I$216,H,G;D	G,G;C(F)(G),G;AA	56(E),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),H;y	H,G;k	a8;A(z),K;A$24,H;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	E,G;A	K,E;Q	a6;a1:I$8,H,G;D	G,G;C(F)(G),J;I$24,J,J;C	J,(F)(G);I$12,H,G;D	G,G;C(F)(G),L;I$28,H,R;D	R,R;P	J,L;w	HI,L,J,J;C	J,(F)(G);C(F)(R),G;V	G,a3;D	G,K;C(F)(K),K;V	K,a2;I$16,H,J;D	J,J;C(F)(J),J;I$20,G,L;D	L,L;C(F)(L),L;I$20,G,U;AS	L,U,L;AS	J,L,J;Ak$16,J,L;AS	J,L,L;A$4278255360,U;s	U,L,L;Ak$8,J,J;AS	L>>8,J,J;P	J,K;u	a2;A$9034478,H;A E,8a;C H,16a;O ·gcasmFwdFn11412(SB)
A	m+0(FP),K
C	40(K),K;M	K,a4;O Hp16(SB);Q	a7;a2:C	K,(F)(R);Q	a6;a3:A$2,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11424(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a5;a4:A	c,E
C E,r0+8(FP)
g(f)
a5:A	E,H;A	G,E;A	H,G;a6:C	80(E),H;I$32,H,H;C	H,80(E);A	G,E
C E,r0+8(FP)
g(f)
a7:Q	a7;a8:A	G,E;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn11437(SB),$80-12
N
A m+0(FP),E
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),F;W$32,G,G;C	G,80(E);A	·_consts+592(SB),G;C(F)(G),H;D	H,G;C(F)(G),G;V	G,a1;I$216,H,G;D	G,G;C(F)(G),G;AA	56(E),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),H;y	H,G;k	a8;A(z),K;A$32,H;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	E,G;A	K,E;Q	a6;a1:I$8,H,G;D	G,G;C(F)(G),J;I$32,J,J;C	J,(F)(G);I$12,H,G;D	G,G;C(F)(G),L;I$32,H,R;D	R,R;P	J,L;w	HI,L,J,J;C	J,(F)(G);C(F)(R),G;V	G,a3;D	G,K;C(F)(K),K;V	K,a2;I$16,H,J;D	J,J;C(F)(J),J;I$28,G,L;D	L,L;C(F)(L),L;I$28,G,U;AS	L,U,L;AS	L,J,J;Ak$16,J,L;AS	J,L,L;A$4278255360,U;s	U,L,L;Ak$8,J,J;AS	L>>8,J,J;P	J,K;u	a2;A$9034478,H;A E,8a;C H,16a;O ·gcasmFwdFn11412(SB)
A	m+0(FP),K
C	40(K),K;M	K,a4;O Hp16(SB);Q	a7;a2:C	K,(F)(R);Q	a6;a3:A$3,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11424(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a5;a4:A	c,E
C E,r0+8(FP)
g(f)
a5:A	E,H;A	G,E;A	H,G;a6:C	80(E),H;I$32,H,H;C	H,80(E);A	G,E
C E,r0+8(FP)
g(f)
a7:Q	a7;a8:A	G,E;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn11438(SB),$80-12
N
A m+0(FP),E
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),F;W$32,G,G;C	G,80(E);A	·_consts+592(SB),G;C(F)(G),H;D	H,G;C(F)(G),G;V	G,a1;I$216,H,G;D	G,G;C(F)(G),G;AA	56(E),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),H;y	H,G;k	a8;A(z),K;A$40,H;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	E,G;A	K,E;Q	a6;a1:I$8,H,G;D	G,G;C(F)(G),J;I$40,J,J;C	J,(F)(G);I$12,H,G;D	G,G;C(F)(G),L;I$36,H,R;D	R,R;P	J,L;w	HI,L,J,J;C	J,(F)(G);C(F)(R),G;V	G,a3;D	G,K;C(F)(K),K;V	K,a2;I$16,H,J;D	J,J;C(F)(J),J;I$36,G,L;D	L,L;C(F)(L),L;I$36,G,U;AS	L,U,L;AS	J,L,J;Ak$16,J,L;AS	J,L,L;A$4278255360,U;s	U,L,L;Ak$8,J,J;AS	L>>8,J,J;P	J,K;u	a2;A$9034478,H;A E,8a;C H,16a;O ·gcasmFwdFn11412(SB)
A	m+0(FP),K
C	40(K),K;M	K,a4;O Hp16(SB);Q	a7;a2:C	K,(F)(R);Q	a6;a3:A$4,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11424(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a5;a4:A	c,E
C E,r0+8(FP)
g(f)
a5:A	E,H;A	G,E;A	H,G;a6:C	80(E),H;I$32,H,H;C	H,80(E);A	G,E
C E,r0+8(FP)
g(f)
a7:Q	a7;a8:A	G,E;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn11439(SB),$80-12
N
A m+0(FP),E
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),F;W$32,G,G;C	G,80(E);A	·_consts+592(SB),G;C(F)(G),H;D	H,G;C(F)(G),G;V	G,a1;I$216,H,G;D	G,G;C(F)(G),G;AA	56(E),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),H;y	H,G;k	a8;A(z),K;A$48,H;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	E,G;A	K,E;Q	a6;a1:I$8,H,G;D	G,G;C(F)(G),J;I$48,J,J;C	J,(F)(G);I$12,H,G;D	G,G;C(F)(G),L;I$40,H,R;D	R,R;P	J,L;w	HI,L,J,J;C	J,(F)(G);C(F)(R),G;V	G,a3;D	G,K;C(F)(K),K;V	K,a2;I$16,H,J;D	J,J;C(F)(J),J;I$44,G,L;D	L,L;C(F)(L),L;I$44,G,U;AS	L,U,L;AS	J,L,J;Ak$16,J,L;AS	J,L,L;A$4278255360,U;s	U,L,L;Ak$8,J,J;AS	L>>8,J,J;P	J,K;u	a2;A$9034478,H;A E,8a;C H,16a;O ·gcasmFwdFn11412(SB)
A	m+0(FP),K
C	40(K),K;M	K,a4;O Hp16(SB);Q	a7;a2:C	K,(F)(R);Q	a6;a3:A$5,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11424(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a5;a4:A	c,E
C E,r0+8(FP)
g(f)
a5:A	E,H;A	G,E;A	H,G;a6:C	80(E),H;I$32,H,H;C	H,80(E);A	G,E
C E,r0+8(FP)
g(f)
a7:Q	a7;a8:A	G,E;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn11440(SB),$80-12
N
A m+0(FP),E
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),F;W$32,G,G;C	G,80(E);A	·_consts+592(SB),G;C(F)(G),H;D	H,G;C(F)(G),G;V	G,a1;I$216,H,G;D	G,G;C(F)(G),G;AA	56(E),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),H;y	H,G;k	a8;A(z),K;A$56,H;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	E,G;A	K,E;Q	a6;a1:I$8,H,G;D	G,G;C(F)(G),J;I$56,J,J;C	J,(F)(G);I$12,H,G;D	G,G;C(F)(G),L;I$44,H,R;D	R,R;P	J,L;w	HI,L,J,J;C	J,(F)(G);C(F)(R),G;V	G,a3;D	G,K;C(F)(K),K;V	K,a2;I$16,H,J;D	J,J;C(F)(J),J;I$52,G,L;D	L,L;C(F)(L),L;I$52,G,U;AS	L,U,L;AS	J,L,J;Ak$16,J,L;AS	J,L,L;A$4278255360,U;s	U,L,L;Ak$8,J,J;AS	L>>8,J,J;P	J,K;u	a2;A$9034478,H;A E,8a;C H,16a;O ·gcasmFwdFn11412(SB)
A	m+0(FP),K
C	40(K),K;M	K,a4;O Hp16(SB);Q	a7;a2:C	K,(F)(R);Q	a6;a3:A$6,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11424(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a5;a4:A	c,E
C E,r0+8(FP)
g(f)
a5:A	E,H;A	G,E;A	H,G;a6:C	80(E),H;I$32,H,H;C	H,80(E);A	G,E
C E,r0+8(FP)
g(f)
a7:Q	a7;a8:A	G,E;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn11441(SB),$80-12
N
A m+0(FP),E
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	aa;a0:
A	E,m+0(FP)
A	32(E),F;W$32,G,G;C	G,80(E);A	·_consts+592(SB),G;C(F)(G),H;D	H,G;C(F)(G),G;V	G,a1;I$216,H,G;D	G,G;C(F)(G),G;AA	56(E),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),H;y	H,G;k	a8;A(z),K;A$64,H;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	E,G;A	K,E;Q	a6;a1:I$8,H,G;D	G,G;C(F)(G),J;I$64,J,J;C	J,(F)(G);I$12,H,G;D	G,G;C(F)(G),L;I$48,H,R;D	R,R;P	J,L;w	HI,L,J,J;C	J,(F)(G);C(F)(R),G;V	G,a3;D	G,K;C(F)(K),K;V	K,a2;I$16,H,J;D	J,J;C(F)(J),J;I$60,G,L;D	L,L;C(F)(L),L;I$60,G,U;AS	L,U,L;AS	J,L,J;Ak$16,J,L;AS	J,L,L;A$4278255360,U;s	U,L,L;Ak$8,J,J;AS	L>>8,J,J;P	J,K;u	a2;A$9034478,H;A E,8a;C H,16a;O ·gcasmFwdFn11412(SB)
A	m+0(FP),K
C	40(K),K;M	K,a4;O Hp16(SB);Q	a7;a2:C	K,(F)(R);Q	a6;a3:A$7,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11424(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a5;a4:A	c,E
C E,r0+8(FP)
g(f)
a5:A	E,H;A	G,E;A	H,G;a6:C	80(E),H;I$32,H,H;C	H,80(E);A	G,E
C E,r0+8(FP)
g(f)
a7:Q	a7;a8:A	G,E;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn11528(SB),$80-24
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;W$16,J,G;C	G,80(E);I$8,H,L;D	L,L;Z(F)(L),L;P$4,L;u	a9
A	E,m+0(FP)
C	J,64a;P$6,L;u	a4;P$2,L;AQ	a2;P$1,L;k	a1;A$8524692,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn11522(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a5;M	E,a0;A$9221120237041090560,E;t	E,F1;A	G,E;C	64a,J;Q	aa;a0:A	G,E;C	64a,J;a1:t	c,F1;Q	aa;a2:P$3,L;k	a3;t$(1.0),F1;Q	aa;a3:A$9221120237041090560,H;t	H,F1;Q	aa;a4:C	G,68a;D	H,L;C(F)(L),H;W$8,J,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13703(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,a6;a5:t	c,F0
t F0,r0+16(FP)
g(f)
a6:A	32(F),H;P$5,E;u	a8;V	E,a7;C	64a,E;W$8,E,K;D	K,K;A(H)(K),H;SCVTFD	H,F1;A	E,J;A	F,E;Q	aa;a7:A$9221120237041090560,E;t	E,F1;A	F,E;C	64a,J;Q	aa;a8:C	68a,E;D	E,E;t(H)(E),F1;A	F,E;C	64a,J;Q	aa;a9:D	H,H;A(F)(H),H;SCVTFD	H,F1;aa:C	J,80(E);t	F1,F0
t F0,r0+16(FP)
g(f)

TEXT ·Fn11632(SB),$112-24
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),J;C	96(E),L;W	L,J,L;P$65536,L;AW	a0;O Hp16(SB);Q	a7;a0:
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	J,76a;A	32(E),K;W$16,J,G;C	G,80a;C	G,80(E);A	·_consts+600(SB),G;W$8,J,J;D	J,J;I$28,F,F;s$-8,F,F;C(K)(G),L;C	L,72a;C	H,(K)(G);A$1,G;C	G,(K)(J);A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a2;C	E,84a;A	32(K),J;I$16,E,L;D	L,L
C	l3+20(FP),G
C	G,(J)(L);I$8,E,L;D	L,L;A	c,(J)(L);D	E,L;A	L,88a;A$94489280513,R;A	R,(J)(L);V	G,a1;A	J,96a;I$20,E,H;A	K,E
C	l2+16(FP),K
A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	84a,E
A	m+0(FP),K
C	l3+20(FP),G
A	96a,J;A	88a,L;a1:I	G,E,R;I$20,R,R;D	R,R;q	c,(J)(R)
C	l1+12(FP),H
I$20,H,R;D	R,R;C(J)(R),R;I$24,R,R;D	R,R;C(J)(R),J;AA	56(K),(R,U);y	U,J;AE	a6;I	J<<4,R,J;AA(J),(J,z);A	Ty6(SB),R;y	R,J;k	a5;A(z),J;C	80a,G;A	c,F;A	E,L;A	K,E;A	L,K;O(J)
A	m+0(FP),E
C	40(E),J;M	J,a2;A	32(E),K;C	84a,H;I$4,H,G;D	G,G;Z(K)(G),G;AK$6,G,a4;A	88a,G;C(K)(G),F;W$1,F,J;C	J,(K)(G);P$1,F;k	a4;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;V	G,a3;a2:
g(f)
a3:A	32(K),E;A	E,H;A	K,E;A	H,K;a4:A	·_consts+600(SB),H;C	72a,G;C	G,(K)(H);C	76a,H;C	H,80(E)
g(f)
a5:A	J,E;A	R,H;A	Ty3(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn11652(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;A	·_consts+608(SB),F;C(G)(F),F;I$4,F,J;D	J,J;C(G)(J),J;D	F,L;C(G)(L),R;W	R,J,U;P$16,U;AT	a0;I$16,R,F;C	F,(G)(L);Q	a1;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,68a;W	F,J,K;P$32,K;A$32,G;w	LS,G,K,H;C	H,64a;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),G;I$8,E,H;D	H,H;C	68a,K;C	K,(G)(H);A	·_consts+608(SB),H;C	E,(G)(H);I$4,E,H;D	H,H;C	64a,K;I	K,E,K;C	K,(G)(H);D	E,H;I$32,E,K;C	K,(G)(H);I$16,E,R
C	l0+8(FP),H
C	l1+12(FP),K
a1:I$8,R,F;D	F,F;C	K,(G)(F);I$2,R,F;D	F,F;AO	c,(G)(F);D	R,F;AO	H,(G)(F);M	K,a2;A$28088592,H;Q	a5;a2:D	K,H;AB(G)(H),H;P$64,H;k	a3;I$20,K,H;Q	a5;a3:P$65,H;k	a4;I$20,K,H;Q	a5;a4:I$4,K,H;a5:D	H,H;C(G)(H),H;I$4,R,K;D	K,K;C	H,(G)(K);A	R,E
C E,r0+16(FP)
g(f)
a6:A	c,E
C E,r0+16(FP)
g(f)

TEXT ·Fn11766(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,76a;W$32,J,G;C	G,80(E);W$8,J,L;D	L,L;A	L,80a;A$1024,R;A	R,(F)(L);I$28,H,L;D	L,L;C(F)(L),H;W$28,J,L;D	L,L;W$8,J,R;C	R,(F)(L);D	G,L;W$12,J,J;C	J,(F)(L);A$8784381,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;AJ$1,E;u	a2;A	32(F),J;A	80a,L;A(J)(L),R;t	R,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;t	F0,U;y$1,U;k	a1;RBIT	R,U;CLZ	U,U;W$8,U,Y;y$6,Y;AQ	a1;W$9,U,S;P$1,S;Ad	a0;W$11,U,U;P$2,U;Ad	a1;P$6,Y;u	a0;A	F,E;A$8192,H;A$9081688,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),J;A	·_consts+320(SB),L;C(J)(L),L;M	L,a4;A	80a,L;A(J)(L),R;A	E,F;a0:A	·_consts+616(SB),L;C(J)(L),L;M	L,a9;A	·_consts+624(SB),L;C(J)(L),L;M	L,a5;A	c,L;Q	a9;a1:A	F,E;A$2,H;A$9315983,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),F
C	40(F),J;M	J,a3;A	F,E;Q	a4;a2:A	F,E;Q	a4;a3:
g(f)
a4:C	76a,H;C	H,80(E)
g(f)
a5:I$12,L,U;D	U,U;C(J)(U),U;V	U,a6;D	U,Y;Z(J)(Y),Y;P$1,Y;k	a7;a6:I$32,L,L;D	L,L;C(J)(L),L;M	L,a5;Q	a8;a7:I$104,U,U;D	U,U;C(J)(U),L;Q	a9;a8:A	c,L;a9:A	·_consts+632(SB),U;A(J)(U),U;CMN$1,U;k	aa;A	·_consts+624(SB),U;C(J)(U),U;M	U,ac;A	c,E;Q	ab;aa:C	76a,Y;W$12,Y,Y;D	Y,Y;C(J)(Y),J;A	F,E;A	R,H;A	L,K;A	U,G;A	J,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn13865(SB)
A	m+0(FP),J
C	40(J),L;M	L,a3;A	32(J),H
C	l1+12(FP),K
I$8,K,K;D	K,K;A$3,G;C	G,(H)(K);A	J,E;Q	a4;ab:A	E,U;Q	aa;ac:I$12,U,Y;D	Y,Y;C(J)(Y),Y;V	Y,ad;D	Y,S;Z(J)(S),S;P$1,S;k	ae;ad:I$32,U,U;D	U,U;C(J)(U),U;M	U,ac;Q	ai;ae:D	U,U;C(J)(U),U;M	U,af;I$68,Y,Y;D	Y,Y;C(J)(Y),Y;I$20,Y,Y;D	Y,Y;C(J)(Y),U;Q	aa;af:A	·_consts+320(SB),Y;C(J)(Y),Y;V	Y,ag;I$24,U,Y;D	Y,Y;Z(J)(Y),Y;P$149,Y;k	ag;I$20,U,Y;D	Y,Y;C(J)(Y),Y;M	Y,ag;A	·_consts+640(SB),Y;C(J)(Y),Y;M	Y,ah;ag:I$20,U,U;D	U,U;C(J)(U),E;Q	ab;ah:I$20,Y,Y;D	Y,Y;C(J)(Y),U;Q	aa;ai:A	c,E;Q	ab

TEXT ·Fn11778(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,76a;W$16,F,J;C	J,80(E);I$28,H,H;D	H,H;C(G)(H),H;M	H,a5;A	·_consts+624(SB),H;C(G)(H),H;I$27,H,H;D	H,H;Z(G)(H),H;AI$1,H,a3;C	J,80a;A E,8a;O ·gcasmFwdFn12010(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a7;C	E,84a;A	32(H),F;I$16,E,J;D	J,J;C(F)(J),J;C	76a,L;W$12,L,L;D	L,L;I$20,E,R;C	R,(F)(L);C	80a,G;D	G,L;C	J,(F)(L);A	H,E;A	c,H;A$8409371,K;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),E
C	40(E),F;M	F,a7;A	32(E),K;C	84a,H;I$4,H,G;D	G,G;C(K)(G),G;AI$6,G,a0;A	E,H;Q	a6;a0:D	H,F;C(K)(F),J;W$1,J,L;C	L,(K)(F);P$1,J;u	a1;A	E,H;Q	a6;a1:AI$7,G,a2;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),H
Q	a6;a2:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;M	G,a7;A	K,H;Q	a6;a3:
C	K,l1+12(FP)
A E,8a;O ·gcasmFwdFn12041(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a7;M	E,a4;A	32(H),E
C	l1+12(FP),K
I$8,K,G;D	G,G;A$7,F;C	F,(E)(G);D	K,K;A$23707240,G;C	G,(E)(K);Q	a6;a4:A	E,K;A	H,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn13279(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;A	32(K),H
C	l1+12(FP),G
I$8,G,F;D	F,F;A$775,J;C	J,(H)(F);D	G,G;C	E,(H)(G);A	K,H;Q	a6;a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;M	K,a7;a6:C	76a,E;C	E,80(H)
g(f)
a7:
g(f)

TEXT ·Fn11802(SB),$48-20
N
A m+0(FP),E
C l0+8(FP),H
q(E),Af;A E,8a;O ·gcasmFwdFn11446(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a1;A	32(H),H;D	E,K
C	l0+8(FP),G
I$96,G,F;D	F,F;I$48,E,J;D	J,J;I$88,G,L;D	L,L;I$40,E,R;D	R,R;I$80,G,U;D	U,U;I$32,E,Y;D	Y,Y;I$72,G,S;D	S,S;I$24,E,X;D	X,X;I$64,G,d;D	d,d;I$16,E,j;D	j,j;I$56,G,n;D	n,n;I$8,E,l;D	l,l;I$52,G,v;D	v,v;I$4,E,r;D	r,r;I$48,G,G;D	G,G;A(H)(G),AG;A	AG,(H)(K);A(H)(F),F;A	F,(H)(J);A(H)(L),F;A	F,(H)(R);A(H)(U),F;A	F,(H)(Y);A(H)(S),F;A	F,(H)(X);A(H)(d),F;A	F,(H)(j);A(H)(n),F;A	F,(H)(l);A$1,F;q	F,(H)(K);C(H)(v),K;s$30720,K,F;A$786433,J;AL	F,J,J;C	J,(H)(r);Z(H)(G),G;AN$67108864,K;AF	EQ,K;P$1,G;AF	EQ,G;AN	G,K;k	a0;A$67895297,K;AL	F,K,K;C	K,(H)(r);a0:I$60,E,K;D	K,K;C	c,(H)(K);C	c,(H)(R);I$56,E,K;D	K,K;A$8739,G;C	G,(H)(K);A	·_consts+648(SB),K;C(H)(K),K;I$12,E,G;D	G,G;C	K,(H)(G);A	·_consts+656(SB),K;C(H)(K),K;I$100,K,K;D	K,K;C(H)(K),K;C	K,(H)(l)
C E,r0+16(FP)
g(f)
a1:A	c,E
C E,r0+16(FP)
g(f)

TEXT ·Fn11845(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$24,H,H;D	H,H;Z(K)(H),H;W$16,H,K;P$105,K;AH	a1;P$32,K;AH	a0;P$5,K;Ad	a4;W$22,H,K;P$25,K;Ad	a6;P$48,H;u	a4;Q	a5;a0:P$97,K;AR	a6;W$114,H,G;P$1,G;Ad	a4;P$100,K;AW	a6;Q	a5;a1:P$122,K;AH	a2;P$107,K;AR	a4;W$124,H,K;P$13,K;Ad	a6;P$138,H;u	a4;Q	a5;a2:P$132,K;AH	a3;P$131,K;AR	a6;P$148,H;u	a4;Q	a5;a3:P$137,K;AR	a6;P$154,H;k	a5;a4:A$1,E;Q	a7;a5:W$180,H,H;P$16,H;AQ	a6;C	H,H;s$31,H,H;A$1,K;AY	H,K,H;A$82433,K;AN	K,H;u	a6;A$1,E;Q	a7;a6:A	c,E;a7:
C E,r0+16(FP)
g(f)

TEXT ·Fn11977(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;C	80(E),R;C	R,100a;W$16,R,J;C	J,80(E);I$28,H,U;D	U,U;C(L)(U),U;M	U,a1
C	K,l1+12(FP)
I$16,H,U;D	U,U;C(L)(U),U;I$16,U,Y;D	Y,Y;C(L)(Y),Y;A	·_consts+664(SB),S;C(L)(S),S;P	Y,S;u	a4;I$16,S,X;D	X,X;Z(L)(X),X;AI$0,X,a7;I$312,Y,X;D	X,X;C(L)(X),X;V	X,a0;I$328,Y,Y;D	Y,Y;C(L)(Y),Y;W$1,X,X;Q	ac;a0:A	c,X;Q	a8;a1:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;V	K,a3;a2:
g(f)
a3:C	100a,E;C	E,80(H)
g(f)
a4:A	·_consts+656(SB),R;C(L)(R),R;D	R,R;C(L)(R),G;A	S,H;A	U,K;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11639(SB);C 40a,E
A	m+0(FP),L
C	40(L),R;M	R,a2;A	32(L),K;I$8,E,G;D	G,G;Z(K)(G),G;P$6,G;k	a5;D	E,E;C(K)(E),E;I$4,E,H;D	H,H;Z(K)(H),H;AK$6,H,a6;D	E,H;C(K)(H),G;I$1,G,G;C	G,(K)(H);Q	a6;a5:A	E,H;A	L,E;A E,8a;C H,16a;O ·gcasmFwdFn13655(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a2;A	32(K),H;A	K,L;A	H,K;a6:
C	l1+12(FP),G
D	G,F;C	E,(K)(F);I$4,E,E;D	E,E;C(K)(E),E;s$64,E,E;I$8,G,G;D	G,G;P$0,E;A$6,E;A$262,F;w	NE,E,F,E;C	E,(K)(G);A	L,H;Q	a3;a7:I$8,Y,Y;D	Y,Y;C(L)(Y),Y;P	S,Y;AF	EQ,X;u	a8;M	Y,a7;a8:AI$0,X,a9;A$28091028,H;Q	aa;a9:A$28091152,H;aa:D	H,Y;C(L)(Y),S;Q	a4;ab:I$4,Y,Y;W$1,X,X;ac:D	Y,d;C(L)(d),d;P	S,d;AF	EQ,d;u	ad;M	X,ab;A	d,X;Q	a8;ad:A	d,X;Q	a8

TEXT ·Fn11979(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;C	80(E),R;C	R,100a;W$16,R,J;C	J,80(E);I$28,H,U;D	U,U;C(L)(U),U;M	U,a1
C	K,l1+12(FP)
I$16,H,U;D	U,U;C(L)(U),U;I$16,U,Y;D	Y,Y;C(L)(Y),Y;A	·_consts+664(SB),S;C(L)(S),S;P	Y,S;u	a4;I$16,S,X;D	X,X;Z(L)(X),X;AI$0,X,a7;I$312,Y,X;D	X,X;C(L)(X),X;V	X,a0;I$328,Y,Y;D	Y,Y;C(L)(Y),Y;W$1,X,X;Q	ac;a0:A	c,X;Q	a8;a1:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;V	K,a3;a2:
g(f)
a3:C	100a,E;C	E,80(H)
g(f)
a4:A	·_consts+656(SB),R;C(L)(R),R;I$112,R,R;D	R,R;C(L)(R),G;A	S,H;A	U,K;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11639(SB);C 40a,E
A	m+0(FP),L
C	40(L),R;M	R,a2;A	32(L),K;I$8,E,G;D	G,G;Z(K)(G),G;P$6,G;k	a5;D	E,E;C(K)(E),E;I$4,E,H;D	H,H;Z(K)(H),H;AK$6,H,a6;D	E,H;C(K)(H),G;I$1,G,G;C	G,(K)(H);Q	a6;a5:A	E,H;A	L,E;A E,8a;C H,16a;O ·gcasmFwdFn13655(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a2;A	32(K),H;A	K,L;A	H,K;a6:
C	l1+12(FP),G
D	G,F;C	E,(K)(F);I$4,E,E;D	E,E;C(K)(E),E;s$64,E,E;I$8,G,G;D	G,G;P$0,E;A$6,E;A$262,F;w	NE,E,F,E;C	E,(K)(G);A	L,H;Q	a3;a7:I$8,Y,Y;D	Y,Y;C(L)(Y),Y;P	S,Y;AF	EQ,X;u	a8;M	Y,a7;a8:AI$0,X,a9;A$28091028,H;Q	aa;a9:A$28091152,H;aa:D	H,Y;C(L)(Y),S;Q	a4;ab:I$4,Y,Y;W$1,X,X;ac:D	Y,d;C(L)(d),d;P	S,d;AF	EQ,d;u	ad;M	X,ab;A	d,X;Q	a8;ad:A	d,X;Q	a8

TEXT ·Fn12070(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,68a;W$32,J,L;C	L,76a;C	L,80(E);I$20,H,L;D	L,L;C(F)(L),L;I$24,H,R;D	R,R;A	R,80a;C(F)(R),K;W$4,J,G;A	L,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn12068(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;AJ$1,E;u	a5;A	32(F),J;A	80a,L;C(J)(L),L;D	L,R;Z(J)(R),R
C	l0+8(FP),U
I$12,U,U;D	U,U;C(J)(U),U;I$4,L,L;D	L,L;C(J)(L),L;C	68a,Y;W$28,Y,S;D	S,S;C	L,(J)(S);W$24,Y,L;D	L,L
C	l1+12(FP),S
C	S,(J)(L);W$4,Y,L;D	L,L;C(J)(L),L;C	L,72a;W$20,Y,Y;D	Y,Y;C	L,(J)(Y);s$64,U,L;C	76a,G;D	G,U;P$0,L;A$8907121,L;A$8494914,Y;w	NE,L,Y,L;C	L,(J)(U);P$1,R;A$8192,J;A$16384,L;w	EQ,J,L,H;A	F,E;A$9198544,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),K;C	72a,H;I$4,H,G;D	G,G;C(K)(G),G;AI$6,G,a0;A	E,F;Q	a5;a0:D	H,F;C(K)(F),J;W$1,J,L;C	L,(K)(F);P$1,J;u	a1;A	E,F;Q	a5;a1:AI$7,G,a2;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),F
Q	a5;a2:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:
g(f)
a4:A	K,F;a5:C	68a,E;C	E,80(F)
g(f)

TEXT ·Fn12097(SB),$80-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	H,F;C(G)(F),J;AI$0,J,a1
A	E,m+0(FP)
A	F,64a;s$4294967294,J,L;C(G)(L),R;s$-2,J,H;P$1,R;u	a0;I$8,H,J;M	R,a5;Q	a3;a0:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;M	G,a2;A	32(K),E;A	64a,H;C	c,(E)(H)
g(f)
a1:C	c,(G)(F)
g(f)
a2:
g(f)
a3:W$1,R,R;C	R,(G)(L);I	R<<2,H,L;I$8,L,L;D	L,L;C(G)(L),L;D	J,J;C	L,(G)(J);P$4,R;AT	a4;AY$2,R,J;I$4,H,L;D	L,L;C(G)(L),U;P	J,U;k	a4;I	R,R,F;C	F,(G)(L);AY$3,R,G;I$8,G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11463(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a2;A	32(G),H;AL$1,E,E;A	64a,K;C	E,(H)(K);a4:
g(f)
a5:D	J,U;C(G)(U),U;P	U,K;u	a3;I$4,J,J;I	R<<2,H,U;I$8,U,U;P	J,U;AQ	a5;Q	a3

TEXT ·Fn12383(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;D	H,R;C	K,(L)(R);I$4,K,U;D	U,U;C(L)(U),Y;I	H,Y,Y;I$8,Y,S;D	S,S;Z(L)(S),S;P$12,S;k	a0;D	Y,S;C(L)(S),Y;a0:A	R,96a;A	U,88a;I$8,K,S;D	S,S;A	S,80a;I$32,K,X;D	X,X;C(L)(X),X;I	H,X,G;I$8,G,X;D	X,X;Z(L)(X),d;C(L)(S),j;M	d,a1;A$1,d;C	d,(L)(X);a1:
A	E,m+0(FP)
C	H,l0+8(FP)
I	H,j,L;A	K,F;A	H,J;A	Y,H;A	L,K;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn12382(SB)
A	m+0(FP),E
C	40(E),L;M	L,a3;A	32(E),K;A	88a,G;C(K)(G),G
C	l0+8(FP),F
I	F,G,G;I$9,G,J;D	J,J;Z(K)(J),J;V	J,a2;D	G,G;C(K)(G),J;D	J,J;C(K)(J),L;W$1,L,R;C	R,(K)(J);P$1,L;k	a2;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K
C	l0+8(FP),F
a2:A	80a,G;C(K)(G),G;I	F,G,G;I$9,G,F;D	F,F;Z(K)(F),F;V	F,a5;D	G,G;C(K)(G),F;D	F,F;C(K)(F),J;W$1,J,L;C	L,(K)(F);P$1,J;k	a5;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:A	c,E
C E,r0+16(FP)
g(f)
a4:A	32(K),K;a5:A	96a,H;C(K)(H),H;I$56,H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn12406(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;I$4,K,L;D	L,L;C(J)(L),L;D	H,R;A	R,96a;C	K,(J)(R);I	H,L,L;I$8,L,U;D	U,U;Z(J)(U),Y;V	Y,a1;P$10,Y;k	a0;D	L,L;C(J)(L),L;I$24,L,U;D	U,U;I$8,L,Y;C(J)(U),J;V	J,a2;C	Y,76a;A	K,G;A	H,F;A	L,H;A	c,K;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn13169(SB)
A	m+0(FP),J
C	40(J),L;M	L,a3;A	32(J),H;C	76a,E;Q	a5;a0:A	L,Y;Q	a2;a1:C	L,84a;A	U,88a;A E,8a;C H,16a;O ·gcasmFwdFn12084(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K;A	88a,G;A$1,F;C	F,(K)(G);C	84a,Y;a2:C	Y,80a;A	Y,H;A E,8a;C H,16a;O ·gcasmFwdFn13702(SB)
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:A	c,E
C E,r0+16(FP)
g(f)
a4:A	32(K),H;C	80a,E;a5:
C	l1+12(FP),K
I$27,K,G;D	G,G;Z(H)(G),G;V	G,a6;D	E,G;C(H)(G),G;I$4,E,F;D	F,F;C(H)(F),F;I$12,K,K;D	K,K;C(H)(K),K
C	l0+8(FP),J
I	J,K,K;I$8,E,J;D	J,J;C(H)(J),J;I$8,K,L;D	L,L;C	J,(H)(L);I$4,K,L;D	L,L;C	F,(H)(L);D	K,K;C	G,(H)(K);AN$65280,J;u	a6;D	G,K;C(H)(K),G;I$1,G,G;C	G,(H)(K);a6:A	96a,K;C(H)(K),H;I$28,H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn12412(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;I$4,K,L;D	L,L;C(J)(L),L;D	H,R;A	R,96a;C	K,(J)(R);I	H,L,L;I$8,L,U;D	U,U;Z(J)(U),Y;V	Y,a1;P$10,Y;k	a0;D	L,L;C(J)(L),L;I$24,L,U;D	U,U;I$8,L,Y;C(J)(U),J;V	J,a2;C	Y,76a;A	K,G;A	H,F;A	L,H;A	c,K;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn13169(SB)
A	m+0(FP),J
C	40(J),L;M	L,a3;A	32(J),H;C	76a,E;Q	a5;a0:A	L,Y;Q	a2;a1:C	L,84a;A	U,88a;A E,8a;C H,16a;O ·gcasmFwdFn12084(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K;A	88a,G;A$1,F;C	F,(K)(G);C	84a,Y;a2:C	Y,80a;A	Y,H;A E,8a;C H,16a;O ·gcasmFwdFn13704(SB)
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:A	c,E
C E,r0+16(FP)
g(f)
a4:A	32(K),H;C	80a,E;a5:
C	l1+12(FP),K
I$27,K,G;D	G,G;Z(H)(G),G;V	G,a6;D	E,G;C(H)(G),G;I$4,E,F;D	F,F;C(H)(F),F;I$12,K,K;D	K,K;C(H)(K),K
C	l0+8(FP),J
I	J,K,K;I$8,E,J;D	J,J;C(H)(J),J;I$8,K,L;D	L,L;C	J,(H)(L);I$4,K,L;D	L,L;C	F,(H)(L);D	K,K;C	G,(H)(K);AN$65280,J;u	a6;D	G,K;C(H)(K),G;I$1,G,G;C	G,(H)(K);a6:A	96a,K;C(H)(K),H;I$28,H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn1250(SB),$128-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),J;C	J,80a;W$16,J,L;A	32(E),R;C	L,80(E);M	K,a0;A	c,H;A$2,K;A$9068725,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),L;M	L,a3;A	J,E;A	c,H;Q	a5;a0:
C	G,l2+16(FP)
C	L,96a;D	H,G;I$20,K,K;C(R)(G),G;C	G,76a;A	L,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn1296(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	32(E),F;C	96a,J;D	J,J;A	J,104a;A(F)(J),J;C	80a,L;W$8,L,R;D	R,R;A	J,(F)(R);W$8,L,K;C	K,100a;C	76a,H
C	l2+16(FP),G
A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn1298(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;C	E,84a;A	32(F),K;A	104a,G;C	E,(K)(G);A	F,E;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn1293(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;C	84a,H;M	H,a1;A	c,H;Q	a5;a1:A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,92a;I$28,E,K;s$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;C	E,88a;A	32(K),F;I$16,E,J;D	J,J;C	92a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$94489280513,L;A	L,(F)(J);V	G,a2;A	F,112a;I$20,E,H;A	K,E;C	84a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	88a,E
A	m+0(FP),K
C	92a,G;A	112a,F;a2:I	G,E,G;I$20,G,G;D	G,G;q	c,(F)(G);A	K,E;C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn1294(SB)
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:A	c,E
C E,r0+24(FP)
g(f)
a4:A	K,E;C	88a,H;a5:C	80a,K;C	K,80(E);A	H,E
C E,r0+24(FP)
g(f)

TEXT ·Fn12556(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),J;W	J,F,J;P$65536,J;AW	a0;O Hp16(SB);Q	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),J;W$32,F,F;C	F,80(E);D	H,F;A	F,80a;C	K,(J)(F);I$8,K,L;D	L,L;C(J)(L),L;I	L,H,R;I$8,R,U;D	U,U;Z(J)(U),U;M	U,a1;A	H,K;A	L,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn12090(SB)
A	m+0(FP),E
C	40(E),G;M	G,a6;A	32(E),J;A	·_consts+672(SB),F;Z(J)(F),U
C	l0+8(FP),H
A	80a,F;A$28089048,R;a1:s$255,U,L;P$6,L;k	a2;D	R,L;C(J)(L),L;A	c,K;Q	a4;a2:A	R,H;A E,8a;C H,16a;O ·gcasmFwdFn13649(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),F;M	E,a3;A	K,E;A	F,K;Q	a5;a3:
C	l0+8(FP),H
A	F,J;A	E,L;A	L,K
A	m+0(FP),E
A	80a,F;a4:I$16,H,R;D	R,R;C(J)(R),H;I$20,H,R;D	R,R;C(J)(R),R;I$44,R,R;D	R,R;C(J)(R),J;AA	56(E),(R,U);y	U,J;AE	a8;I	J<<4,R,J;AA(J),(J,z);A	Ty5(SB),R;y	R,J;k	a7;C	K,76a;A(z),F;A	L,K;A	c,G;O(F)
A	m+0(FP),E
C	40(E),F;M	F,a6;A	32(E),K;C	76a,H;V	H,a5;I$4,H,G;D	G,G;Z(K)(G),G;AK$6,G,a5;D	H,G;C(K)(G),F;W$1,F,J;C	J,(K)(G);P$1,F;k	a5;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),F;A	K,E;A	F,K;a5:A	80a,H;C(K)(H),H;C	80(E),K;I$32,K,K;C	K,80(E);I$28,H,E
C E,r0+16(FP)
g(f)
a6:A	c,E
C E,r0+16(FP)
g(f)
a7:A	J,E;A	R,H;A	Ty3(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn12597(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;D	H,R;A	R,80a;C	K,(L)(R);I$4,K,U;D	U,U;A	U,72a;C(L)(U),Y;I	H,Y,Y;I$8,Y,S;D	S,S;Z(L)(S),S;P$12,S;k	a0;D	Y,S;C(L)(S),Y;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
I$8,K,R;D	R,R;C(L)(R),L;A$1,G;A	K,F;A	H,J;A	Y,H;A	L,K;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn12598(SB)
A	m+0(FP),E
C	40(E),L;M	L,a2;A	32(E),K;A	72a,G;C(K)(G),G
C	l0+8(FP),F
I	F,G,G;I$9,G,J;D	J,J;Z(K)(J),J;V	J,a4;D	G,G;C(K)(G),H;D	H,G;C(K)(G),J;W$1,J,L;C	L,(K)(G);P$1,J;k	a4
C	l1+12(FP),G
I$12,G,G;D	G,G;C(K)(G),G;I	F,G,G;I$8,G,F;D	F,F;Z(K)(F),J;P$12,J;k	a1;I$4,G,J;D	J,J;D	G,G;C(K)(G),L;D	L,R;C(K)(R),R;I$4,L,U;D	U,U;C(K)(U),U;I$8,L,L;D	L,L;C(K)(L),L;C	L,(K)(F);C	U,(K)(J);C	R,(K)(G);AN$65280,L;u	a1;D	R,G;C(K)(G),F;I$1,F,F;C	F,(K)(G);a1:A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),K
C	40(K),G;V	G,a3;a2:A	c,E
C E,r0+16(FP)
g(f)
a3:A	32(K),K;a4:A	80a,H;C(K)(H),H;I$28,H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn12600(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;D	H,R;A	R,80a;C	K,(L)(R);I$4,K,U;D	U,U;A	U,72a;C(L)(U),Y;I	H,Y,Y;I$8,Y,S;D	S,S;Z(L)(S),S;P$12,S;k	a0;D	Y,S;C(L)(S),Y;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	c,G;A	K,F;A	H,J;A	Y,H;A	c,K;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn12598(SB)
A	m+0(FP),E
C	40(E),L;M	L,a2;A	32(E),K;A	72a,G;C(K)(G),G
C	l0+8(FP),F
I	F,G,G;I$9,G,J;D	J,J;Z(K)(J),J;V	J,a4;D	G,G;C(K)(G),H;D	H,G;C(K)(G),J;W$1,J,L;C	L,(K)(G);P$1,J;k	a4
C	l1+12(FP),G
I$12,G,G;D	G,G;C(K)(G),G;I	F,G,G;I$8,G,F;D	F,F;Z(K)(F),J;P$12,J;k	a1;I$4,G,J;D	J,J;D	G,G;C(K)(G),L;D	L,R;C(K)(R),R;I$4,L,U;D	U,U;C(K)(U),U;I$8,L,L;D	L,L;C(K)(L),L;C	L,(K)(F);C	U,(K)(J);C	R,(K)(G);AN$65280,L;u	a1;D	R,G;C(K)(G),F;I$1,F,F;C	F,(K)(G);a1:A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),K
C	40(K),G;V	G,a3;a2:A	c,E
C E,r0+16(FP)
g(f)
a3:A	32(K),K;a4:A	80a,H;C(K)(H),H;I$28,H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn12618(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;D	H,R;A	R,80a;C	K,(L)(R);I$4,K,U;D	U,U;A	U,72a;C(L)(U),Y;I	H,Y,Y;I$8,Y,S;D	S,S;Z(L)(S),S;P$12,S;k	a0;D	Y,S;C(L)(S),Y;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
I$8,K,R;D	R,R;C(L)(R),L;A$1,G;A	K,F;A	H,J;A	Y,H;A	L,K;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn12619(SB)
A	m+0(FP),E
C	40(E),L;M	L,a2;A	32(E),K;A	72a,G;C(K)(G),G
C	l0+8(FP),F
I	F,G,G;I$9,G,J;D	J,J;Z(K)(J),J;V	J,a4;D	G,G;C(K)(G),H;D	H,G;C(K)(G),J;W$1,J,L;C	L,(K)(G);P$1,J;k	a4
C	l1+12(FP),G
I$12,G,G;D	G,G;C(K)(G),G;I	F,G,G;I$8,G,F;D	F,F;Z(K)(F),J;P$12,J;k	a1;I$4,G,J;D	J,J;D	G,G;C(K)(G),L;D	L,R;C(K)(R),R;I$4,L,U;D	U,U;C(K)(U),U;I$8,L,L;D	L,L;C(K)(L),L;C	L,(K)(F);C	U,(K)(J);C	R,(K)(G);AN$65280,L;u	a1;D	R,G;C(K)(G),F;I$1,F,F;C	F,(K)(G);a1:A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),K
C	40(K),G;V	G,a3;a2:A	c,E
C E,r0+16(FP)
g(f)
a3:A	32(K),K;a4:A	80a,H;C(K)(H),H;I$28,H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn12621(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;D	H,R;A	R,80a;C	K,(L)(R);I$4,K,U;D	U,U;A	U,72a;C(L)(U),Y;I	H,Y,Y;I$8,Y,S;D	S,S;Z(L)(S),S;P$12,S;k	a0;D	Y,S;C(L)(S),Y;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	c,G;A	K,F;A	H,J;A	Y,H;A	c,K;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn12619(SB)
A	m+0(FP),E
C	40(E),L;M	L,a2;A	32(E),K;A	72a,G;C(K)(G),G
C	l0+8(FP),F
I	F,G,G;I$9,G,J;D	J,J;Z(K)(J),J;V	J,a4;D	G,G;C(K)(G),H;D	H,G;C(K)(G),J;W$1,J,L;C	L,(K)(G);P$1,J;k	a4
C	l1+12(FP),G
I$12,G,G;D	G,G;C(K)(G),G;I	F,G,G;I$8,G,F;D	F,F;Z(K)(F),J;P$12,J;k	a1;I$4,G,J;D	J,J;D	G,G;C(K)(G),L;D	L,R;C(K)(R),R;I$4,L,U;D	U,U;C(K)(U),U;I$8,L,L;D	L,L;C(K)(L),L;C	L,(K)(F);C	U,(K)(J);C	R,(K)(G);AN$65280,L;u	a1;D	R,G;C(K)(G),F;I$1,F,F;C	F,(K)(G);a1:A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),K
C	40(K),G;V	G,a3;a2:A	c,E
C E,r0+16(FP)
g(f)
a3:A	32(K),K;a4:A	80a,H;C(K)(H),H;I$28,H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn12699(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;D	H,R;A	R,80a;C	K,(L)(R);I$4,K,U;D	U,U;A	U,72a;C(L)(U),Y;I	H,Y,Y;I$8,Y,S;D	S,S;Z(L)(S),S;P$12,S;k	a0;D	Y,S;C(L)(S),Y;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
I$8,K,R;D	R,R;C(L)(R),L;A$1,G;A	K,F;A	H,J;A	Y,H;A	L,K;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn12700(SB)
A	m+0(FP),E
C	40(E),L;M	L,a2;A	32(E),K;A	72a,G;C(K)(G),G
C	l0+8(FP),F
I	F,G,G;I$9,G,J;D	J,J;Z(K)(J),J;V	J,a4;D	G,G;C(K)(G),H;D	H,G;C(K)(G),J;W$1,J,L;C	L,(K)(G);P$1,J;k	a4
C	l1+12(FP),G
I$12,G,G;D	G,G;C(K)(G),G;I	F,G,G;I$8,G,F;D	F,F;Z(K)(F),J;P$12,J;k	a1;I$4,G,J;D	J,J;D	G,G;C(K)(G),L;D	L,R;C(K)(R),R;I$4,L,U;D	U,U;C(K)(U),U;I$8,L,L;D	L,L;C(K)(L),L;C	L,(K)(F);C	U,(K)(J);C	R,(K)(G);AN$65280,L;u	a1;D	R,G;C(K)(G),F;I$1,F,F;C	F,(K)(G);a1:A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),K
C	40(K),G;V	G,a3;a2:A	c,E
C E,r0+16(FP)
g(f)
a3:A	32(K),K;a4:A	80a,H;C(K)(H),H;I$28,H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn12752(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	H,F;C	K,(G)(F);I$8,H,F;D	F,F;I$4,K,J;D	J,J;C(G)(J),J;I	J,H,J;C	J,60a;I$8,J,L;D	L,L;A	L,64a;Z(G)(L),R;C(G)(F),F;C	F,56a;V	R,a0;V	F,a3;P$10,R;k	a1;D	J,J;C(G)(J),L;D	L,L;C(G)(L),R;I$1,R,R;C	R,(G)(L);C(G)(J),J;Q	a2;a0:A$1,R;C	R,(G)(L);V	F,a3;a1:A E,8a;O ·Fn11437(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a4;A	32(H),G;D	E,F;A$111669149698,J;A	J,(G)(F);I$24,E,F;D	F,F;C	c,(G)(F);A	64a,F;C(G)(F),J;A$778,L;C	L,(G)(F);C	60a,F;D	F,F;A(G)(F),R;C	E,(G)(F);I$16,E,F;D	F,F;C	J,(G)(F);I$8,E,F;D	F,F;A	R,(G)(F)
C	l0+8(FP),H
C	l1+12(FP),K
C	56a,F;A	E,J
A	m+0(FP),E
a2:I$8,F,L;D	L,L;A$778,R;C	R,(G)(L);D	F,L;C	J,(G)(L);a3:A	F,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn12748(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4
C	l0+8(FP),H
C	l1+12(FP),K
A E,8a;T(H,K),16a;O ·gcasmFwdFn12476(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;V	G,a5;a4:A	c,E
C E,r0+16(FP)
g(f)
a5:
C E,r0+16(FP)
g(f)

TEXT ·Fn12923(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	H,F;C	K,(G)(F);I$8,H,J;D	J,J;C(G)(J),J;I$204,J,L;D	L,L;Z(G)(L),G;AI$1,G,a0;A E,8a;T(H,K),16a;O ·gcasmFwdFn12917(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;M	G,a1
C E,r0+16(FP)
g(f)
a0:
C	H,l0+8(FP)
C	K,l1+12(FP)
A	F,80a;C	J,76a;I$56,J,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;C	76a,K;I$72,K,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),F
C	l0+8(FP),J
I$12,J,L;D	L,L;C(F)(L),L;I$5,L,L;D	L,L;Z(F)(L),L;AI$4,L,a3;A$8,H;A$8990232,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),F
C	40(F),J;V	J,a2;a1:A	c,E
C E,r0+16(FP)
g(f)
a2:A	32(F),F
C	l0+8(FP),J
a3:
C	l1+12(FP),H
I$4,H,K;D	K,K;C(F)(K),K;I	J,K,K;D	K,G;A(F)(G),G;I$8,K,K;D	K,K;C(F)(K),K;C	76a,L;I$80,L,R;D	R,R;A$4,U;C	U,(F)(R);I$112,L,R;I$72,L,U;D	U,U;I$64,L,Y;D	Y,Y;I$56,L,S;D	S,S;D	R,R;A(F)(R),X;I$1,X,X;A	X,(F)(U);C	K,(F)(Y);A	G,(F)(S);A	X,(F)(R);I$27,H,K;D	K,K;Z(F)(K),K;V	K,a4;I$12,H,K;D	K,K;C(F)(K),K;I	J,K,K;I$104,L,G;D	G,G;C	K,(F)(G);I$8,K,K;D	K,K;A$1,E;C	E,(F)(K);Q	a5;a4:I$104,L,K;D	K,K;C	c,(F)(K);A$1,E;a5:A	80a,K;C	H,(F)(K)
C E,r0+16(FP)
g(f)

TEXT ·Fn12999(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,44a;W$16,F,J;C	J,80(E);D	H,L;A	L,64a;C	K,(G)(L);I$4,K,R;D	R,R;C(G)(R),R;I	H,R,R;Q	a1;a0:D	R,U;C(G)(U),U;I$8,U,R;a1:I$8,R,U;D	U,U;Z(G)(U),Y;V	Y,a4;P$8,Y;u	a2;P$10,Y;u	a0;Q	a5;a2:I$12,K,K;D	K,K;C(G)(K),K;I	H,K,H;D	R,K;C(G)(K),K;I$16,K,K;D	K,K;C(G)(K),K;I$4,K,K;D	K,K;C(G)(K),K;D	H,J;C	K,(G)(J);I$4,K,J;D	J,J;Z(G)(J),J;AI$6,J,a3;A$6,K;Q	ao;a3:D	K,K;C(G)(K),J;I$1,J,J;C	J,(G)(K);A$262,K;Q	ao;a4:C	J,48a;C	R,52a;A	U,56a;A E,8a;C H,16a;O ·gcasmFwdFn12084(SB)
A	m+0(FP),E
C	40(E),K;M	K,ap;A	32(E),G
C	l0+8(FP),H
C	l1+12(FP),K
C	44a,F;C	48a,J;A	64a,L;C	52a,R;A	56a,U;a5:Z(G)(U),U;P$10,U;k	a6;D	R,Y;C(G)(Y),Y;I$16,Y,S;D	S,S;Z(G)(S),U;I$8,Y,R;a6:s$255,U,U;W$2,U,U;C	U,U;y$17,U;AQ	am;A$·Fn12999_jt356(SB),Y;D U,Af;A(Y)(Af<<3),Af;Q(Af);AC$0xD29D3C1B;AC$0xF2AEA65B;AC$0xF2C55CFB;Q a7;AC$0xD28CE5BB;AC$0xF2AEA77B;AC$0xF2C85CFB;Q a8;AC$0xD28A215B;AC$0xF2AEA71B;AC$0xF2D7DCFB;Q a9;AC$0xD29A759B;AC$0xF2AF4D1B;AC$0xF2CC3CFB;Q aa;AC$0xD29BBEDB;AC$0xF2AF4DDB;AC$0xF2CABCFB;Q ab;AC$0xD2842CBB;AC$0xF2AF4E3B;AC$0xF2CBBCFB;Q ac;AC$0xD28B6D9B;AC$0xF2AF4BBB;AC$0xF2DABCFB;Q ad;AC$0xD290E01B;AC$0xF2AF4FFB;AC$0xF2CABCFB;Q ae;AC$0xD28556FB;AC$0xF2AFC61B;AC$0xF2C21CFB;Q aj;AC$0xD293A47B;AC$0xF2AF505B;AC$0xF2DB3CFB;Q af;AC$0xD290F8FB;AC$0xF2AFC77B;AC$0xF2D19CFB;Q ag;AC$0xD28FAFBB;AC$0xF2AFC6BB;AC$0xF2D31CFB;Q ah;AC$0xD2881B5B;AC$0xF2AFC67B;AC$0xF2D29CFB;Q ai;AC$0xD280DF9B;AC$0xF2AFC5BB;AC$0xF2D09CFB;Q ak;AC$0xD29EF4BB;AC$0xF2AFC53B;AC$0xF2C09CFB;Q al;a7:A$8905609,R;Q	an;a8:A$8879606,R;Q	an;a9:A$8482294,R;Q	an;aa:A$8524692,R;Q	an;ab:A$8850815,R;Q	an;ac:A$8423666,R;Q	an;ad:D	R,R;C(G)(R),R;I$16,R,R;D	R,R;C(G)(R),R;I$4,R,R;D	R,R;C(G)(R),R;I$20,R,R;Q	an;ae:A$8987399,R;Q	an;af:A$8952984,R;Q	an;ag:A$8952703,R;Q	an;ah:A$9017202,R;Q	an;ai:A$9023364,R;Q	an;aj:O Hp16(SB);Q	aq;ak:A$8787396,R;Q	an;al:A$8524527,R;Q	an;am:A$8793884,R;an:D	J,F;C	R,(G)(F);A$8753820,H;A	J,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn13878(SB)
A	m+0(FP),G
C	40(G),F;M	F,ap;A	32(G),K
C	l1+12(FP),F
I$12,F,F;D	F,F;C(K)(F),F
C	l0+8(FP),J
I	J,F,H;A	G,E;C	44a,F;A	64a,L;A	K,G;A	c,K;ao:I$8,H,H;D	H,H;C	K,(G)(H);C(G)(L),H;C	F,80(E);I$28,H,E
C E,r0+16(FP)
g(f)
ap:A	c,E
C E,r0+16(FP)
g(f)
aq:Q	aq

TEXT ·Fn13172(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;I$12,K,J;D	J,J;C(F)(J),J;W$1,H,L;I	J,G,J;P$2,L;AR	a1;P$4,H;k	a0;O Hp16(SB);Q	a8;a0:P$5,H;k	a3;I$8,J,J;D	J,J;C	c,(F)(J);A	c,H;A$8573994,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),F;M	F,a6
g(f)
a1:P$1,L;Ad	a5;P$3,H;k	a3;I$24,G,E;D	E,E;Z(F)(E),E;P$8,E;u	a2;I$8,J,E;D	E,E;A$1,H;C	H,(F)(E)
g(f)
a2:I$16,G,E;D	E,E;C(F)(E),E;I$8,J,H;D	H,H;A$776,K;C	K,(F)(H);D	J,H;C	E,(F)(H);D	E,E;C(F)(E),H;I$1,H,H;C	H,(F)(E)
g(f)
a3:I$24,G,L;D	L,L;Z(F)(L),L;P$8,L;u	a4;I$8,J,J;D	J,J;A$1,L;C	L,(F)(J);A$2,H;A$8574036,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),F
C	40(F),F;M	F,a6
g(f)
a4:I$16,G,E;D	E,E;C(F)(E),E;I$8,J,H;D	H,H;A$776,K;C	K,(F)(H);D	J,H;C	E,(F)(H);D	E,E;C(F)(E),H;I$1,H,H;C	H,(F)(E)
g(f)
a5:I$8,J,J;D	J,J;C	c,(F)(J);A	c,H;A$8574013,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),F;V	F,a7;a6:
g(f)
a7:
g(f)
a8:Q	a8

TEXT ·Fn13237(SB),$128-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,104a;W$16,F,J;C	J,80(E);I$28,H,L;D	L,L;C(G)(L),L;V	L,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;V	K,a7;Q	a5;a0:
C	K,l1+12(FP)
C	J,108a;I$16,H,H;D	H,H;C(G)(H),H;C	H,100a;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a5;A	32(H),R
C	l1+12(FP),U
I$8,U,Y;D	Y,Y;A$775,S;C	S,(R)(Y);D	U,U;C	E,(R)(U);C	100a,Y;I$200,Y,Y;D	Y,Y;C(R)(Y),Y;I$12,Y,S;D	S,S;C(R)(S),S;M	S,a2;I$8,Y,F;D	F,F;C(R)(F),F;C	108a,G;D	G,J;C	F,(R)(J);I$4,F,J;D	J,J;Z(R)(J),J;AI$6,J,a1;A$6,E;Q	a4;a1:D	F,F;C(R)(F),J;I$1,J,J;C	J,(R)(F);Q	a3;a2:A	U,112a;I$4,S,U;D	U,U;C(R)(U),U;I$16,U,S;D	S,S;C(R)(S),K;I$8,Y,Y;D	Y,Y;C(R)(Y),Y;I$16,Y,S;D	S,S;C(R)(S),L;I$20,U,R;I$20,Y,J;A	H,E;A	R,H;A$9362338,G;A$2,F;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;O ·gcasmFwdFn13786(SB);C 40a,E
A	m+0(FP),R
C	40(R),U;M	U,a5;A	32(R),F;C	108a,G;D	G,J;C	E,(F)(J);A	R,H;A	112a,U;A	F,R;a3:A$262,E;a4:C	104a,F;W$8,F,F;D	F,F;C	E,(R)(F);C(R)(U),F;A	·_consts+656(SB),J;C(R)(J),J;I$8,J,J;D	J,J;C(R)(J),K;A	H,E;A	F,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13286(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,a6;a5:
g(f)
a6:A	F,H;a7:C	104a,E;C	E,80(H)
g(f)

TEXT ·Fn13283(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),E;A	·_consts+680(SB),F;C(E)(F),F;V	F,a3;A	·_consts+688(SB),J;AY$2,F,F;I	F<<1,F,F;W$12,F,L;D	L,R;A$2863311531,U;Av	U,R,R;C(E)(J),J;Aj$35,R,R;AK$0,R,a1;D	J,R;C(E)(R),R;P	R,H;k	a0;I$4,J,R;D	R,R;C(E)(R),U;P	U,K;k	a0;C	G,(E)(R);a0:I$12,J,R;Q	a2;a1:A	J,R;a2:P$12,L;AE	a5;a3:
g(f)
a4:A	L,R;a5:D	R,L;C(E)(L),L;P	L,H;k	a6;I$4,R,L;D	L,L;C(E)(L),U;P	U,K;k	a6;C	G,(E)(L);a6:I$12,R,L;D	L,L;C(E)(L),L;P	L,H;k	a7;I$16,R,L;D	L,L;C(E)(L),U;P	U,K;k	a7;C	G,(E)(L);a7:I$24,R,L;I	J,F,R;P	R,L;k	a4;Q	a3

TEXT ·Fn13332(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	K,K;C(G)(K),F;I$20,H,J;D	J,J;C(G)(J),J;P	F,J;Ad	a1;I$8,H,L;D	L,L;Z(G)(L),L;AI$2,L,a0;V	F,a3;I$16,H,H;D	H,H;C(G)(H),H;I	F<<4,H,H;W$8,H,H;A$1,L;W	F,L,F;Q	a8;a0:V	F,a3;I$16,H,H;D	H,H;C(G)(H),H;I	F<<5,H,H;W$24,H,H;A$1,L;W	F,L,F;Q	a5;a1:A$-1,E;a2:
C E,r0+16(FP)
g(f)
a3:C	J,(G)(K);A	c,E;Q	a2;a4:I$1,F,F;W$32,H,H;a5:D	H,L;Z(G)(L),L;M	L,a6;M	F,a4;Q	a3;a6:A	c,H;W	F,H,J;Q	a3;a7:I$1,F,F;W$16,H,H;a8:D	H,L;Z(G)(L),L;M	L,a9;M	F,a7;Q	a3;a9:A	c,H;W	F,H,J;Q	a3

TEXT ·Fn13335(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$20,H,F;D	F,F;D	K,K;I$8,H,J;D	J,J;C(G)(F),F;C(G)(K),K;C(G)(J),J;AK$2,J,a0;P	F,K;AE	a5;I$16,H,L;D	L,L;C(G)(L),L;I	K<<5,L,L;I$8,L,L;Q	a9;a0:P	F,K;AE	a1;I$16,H,L;D	L,L;C(G)(L),L;I	K<<4,L,L;I$8,L,L;Q	a4;a1:A$3,E;a2:
C E,r0+16(FP)
g(f)
a3:I$16,L,L;a4:D	L,R;Z(G)(R),R;M	R,a5;I$1,K,K;P	K,F;k	a3;A$3,E;Q	a2;a5:P	F,K;A$3,F;A$2,L;w	HS,F,L,F;AI$2,J,a6;A	F,E;Q	a2;a6:AT	a7;A	F,E;Q	a2;a7:I$16,H,H;D	H,H;C(G)(H),H;I	K<<5,H,H;I$24,H,H;D	H,H;C(G)(H),H;P$0,H;A$1,H;w	NE,H,L,E;Q	a2;a8:I$32,L,L;a9:D	L,R;Z(G)(R),R;M	R,a5;I$1,K,K;P	K,F;k	a8;A$3,E
C E,r0+16(FP)
g(f)

TEXT ·Fn13396(SB),$96-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;C	80(E),G;C	G,68a;W$48,G,F;C	F,84a;C	F,80(E);A	·_consts+696(SB),J;C(K)(J),K;I$20,K,J;P$0,K;A$8707961,K;w	NE,J,K,K;V	K,a0
C	H,l0+8(FP)
C	K,80a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,64a
A	m+0(FP),E
C	80a,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	64a,K;I	E,K,K;I$128,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a4;C	E,72a;A	32(K),F;A	·_consts+704(SB),J;C(F)(J),J;C	68a,L;W$8,L,R;D	R,R;C	J,(F)(R);W$12,L,J;D	J,J;C	80a,R;C	R,(F)(J);W$16,L,J;D	J,J
C	l0+8(FP),R
C	R,(F)(J);W$16,L,G;A	E,H;A	K,E;A$9724400,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37959(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;M	F,a4;A	32(E),F;A	E,K;C	72a,E;Q	a1;a0:A$9757268,H;A E,8a;C H,16a;O ·gcasmFwdFn11471(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a4;A	32(K),F;a1:C	E,76a;A	·_consts+712(SB),J;Z(F)(J),J;P$1,J;k	a2;C	84a,G;D	G,J;C	E,(F)(J);A	·_consts+584(SB),J;C(F)(J),H;A	K,E;A$8634870,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37939(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;M	F,a4;Q	a3;a2:C	68a,J;W$32,J,L;D	L,L;C	E,(F)(L);W$32,J,G;A	K,E;A$2,H;A$8635152,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;a3:C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;V	G,a5;a4:
g(f)
a5:C	68a,E;C	E,80(K)
g(f)

TEXT ·Fn136(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	G,64a;W$16,G,F;C	F,76a;W$1,K,J;A	32(E),L;C	F,80(E);P$4,J;AT	a0;M	K,a5;I$16,H,J;D	J,J;C(L)(J),J;I$268,J,J;D	J,J;C(L)(J),J;M	J,a1;a0:
C	H,l0+8(FP)
A E,8a;C H,16a;O ·gcasmFwdFn13540(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn13279(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),J
C	l0+8(FP),L
W$24,L,R;D	R,U;Z(J)(U),U;P$1,U;k	a8;C	E,72a;C	R,68a;C	64a,R;W$8,R,R;D	R,R;A$4,U;C	U,(J)(R);W$20,L,L;D	L,L;C(J)(L),L;C	76a,F;D	F,R;A	L,(J)(R);A	E,H;A$13,G;A	K,E;A$8916319,K;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn13293(SB);C 32a,E
A	m+0(FP),E
C	40(E),J;M	J,a6;C	68a,H;C	76a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn252(SB)
A	m+0(FP),E
C	40(E),G;M	G,a6;C	72a,H;A$8926112,K;A$8,G;C	76a,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn13293(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a6;A	J,K;C	72a,E;Q	a8;a1:D	F,G;A	G,80a;C	c,(L)(G);A	F,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn13543(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;M	E,a2;A	G,K;Q	a8;a2:A	32(G),H;A	80a,K;C(H)(K),K;V	K,a3;A	G,K;Q	a8;a3:I$4,E,K;D	K,K;Z(H)(K),K;AI$6,K,a4;A	G,K;Q	a8;a4:D	E,K;C(H)(K),F;I$1,F,F;C	F,(H)(K);A	G,K;Q	a8;a5:A E,8a;T(H,K),16a;O ·gcasmFwdFn13591(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a7;a6:A	c,E
C E,r0+16(FP)
g(f)
a7:A	G,K;a8:C	64a,H;C	H,80(K)
C E,r0+16(FP)
g(f)

TEXT ·Fn1365(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,76a;W$32,J,L;C	L,92a;C	L,80(E);I$28,H,L;D	L,L;C(F)(L),H;W$12,J,L;D	L,L;W$4,J,R;C	R,(F)(L);W$16,J,L;D	L,L;W$8,J,R;C	R,(F)(L);W$16,J,G;A$8635180,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,aa;AJ$1,E;u	ab;A	32(F),J
C	l0+8(FP),L
I$16,L,L;D	L,L;C(J)(L),L;W$16,L,R;D	R,U;C(J)(U),U;V	U,a9;C	R,80a;D	U,U;C	76a,Y;W$8,Y,S;D	S,S;C(J)(U),H;C(J)(S),U;M	U,a0;A$-1,G;Q	a4;a0:C	L,88a;C	H,72a;A	S,96a;C	U,84a;A	F,E;A	U,H;A$-1,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn15204(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;M	E,a1;A$1,G;Q	a3;a1:C	84a,G;P	G,E;k	a2;A$1,G;Q	a3;a2:D	E,G;Z(J)(G),G;AN$255,G;AF	NE,G;a3:C	72a,H;C	88a,L;C	80a,R;C	76a,Y;A	96a,S;a4:V	G,a7;W$12,L,G;D	G,G;C(J)(G),G;V	G,a5;I$4,G,G;D	G,G;C(J)(G),G;M	G,a6;a5:A$10401464,G;a6:I$9,G,G;D	G,G;Z(J)(G),K;A	F,E;A$5,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),G
C	40(G),F;M	F,aa;A	32(G),E
C	l1+12(FP),H
I$8,H,H;D	H,H;A$2,K;C	K,(E)(H);A	G,F;Q	ab;a7:C(J)(S),K;A	F,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn15384(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,aa;M	E,a8;A	G,E;A$11,H;A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),G
C	40(G),F;M	F,aa;A	G,F;Q	ab;a8:A	E,H
C	l1+12(FP),K
A	G,E;C	80a,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn1735(SB)
A	m+0(FP),F
C	40(F),J;M	J,aa;Q	ab;a9:I$16,L,L;D	L,L;C(J)(L),L;I$4,L,L;D	L,L;C(J)(L),L;C	92a,G;D	G,R;C	L,(J)(R);A	F,E;A	c,H;A$9202913,K;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;V	J,ab;aa:
g(f)
ab:C	76a,E;C	E,80(F)
g(f)

TEXT ·Fn13718(SB),$112-20
N
A m+0(FP),E
A l0+8(FP),H
C	80(E),K;W$32,K,G;A	32(E),F;C	G,80(E);y$9,H;Ad	a0;W$12,K,G;D	G,G;q	c,(F)(G);W$12,K,G;A	c,J;Q	a3;a0:A	·_consts+720(SB),G;I	H<<2,G,H;D	H,H;C(F)(H),H;a1:C	K,80(E);A	H,E
C E,r0+16(FP)
g(f)
a2:A	R,J;A	U,H;a3:W$1,G,G;D	G,L;I$1,J,R;A$-3689348814741910323,U;Aw	U,H,U;Aj$3,U,U;I	U,U,Y;I	Y<<2,Y,Y;W	Y,H,Y;AL$48,Y,Y;q	Y,(F)(L);y$9,H;AQ	a2
A	E,m+0(FP)
C	K,76a;C	G,80a;C	R,84a;C	J,92a;I$29,J,K;s$-8,K,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a5;A	32(K),F;I$16,E,J;D	J,J;C	84a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$1,L;C	L,(F)(J);C	92a,J;AJ$1,J;u	a4;C	E,88a;A	F,96a;I$20,E,H;A	K,E;C	80a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	88a,E
A	m+0(FP),K
A	96a,F;C	92a,J;a4:I	J,E,G;I$21,G,G;D	G,G;q	c,(F)(G);I$4,E,G;D	G,G;A$534,J;C	J,(F)(G);A	E,H;A	K,E;C	76a,K;Q	a1;a5:A	c,E
C E,r0+16(FP)
g(f)

TEXT ·Fn13743(SB),$96-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;A$4116,J;I	J,K,J;s$-4096,J,J;D	H,L;A	L,80a;W$21,J,R;C(F)(L),U;M	U,a3;P$235,K;A$235,K;w	LS,K,R,K;C	K,76a;I$28,K,F;s$-256,F,F;V	G,a0;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn11474(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a5;A	32(K),H;Q	a1;a0:A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a5;A	32(K),H;a1:M	E,a2;A	80a,K;C	c,(H)(K);Q	a8;a2:I$16,E,K;D	K,K;C	c,(H)(K);I$8,E,K;D	K,K;A	c,(H)(K);D	E,K;A$94489280513,G;A	G,(H)(K)
C	l0+8(FP),K
I$4,K,K;D	K,K;C	76a,G;C	G,(H)(K);A	80a,K;C	E,(H)(K);A$1,E
C E,r0+24(FP)
g(f)
a3:C	R,72a;I$16,U,Y;D	Y,Y;C(F)(Y),F;I$20,F,F;V	G,a4;A	U,H;A	J,K;A	F,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11478(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a5;A	32(F),H;Q	a7;a4:A	U,H;A	J,K;A	F,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11464(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,a6;a5:A	c,E
C E,r0+24(FP)
g(f)
a6:A	32(F),H;a7:M	E,a9;a8:A	c,E
C E,r0+24(FP)
g(f)
a9:A	80a,K;C	E,(H)(K)
C	l0+8(FP),K
I$4,K,K;D	K,K;C	72a,G;C	G,(H)(K);A$1,E
C E,r0+24(FP)
g(f)

TEXT ·Fn13750(SB),$64-32
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
AA	56(E),(R,U);C	J,J;y	U,J;AE	b0;I	J<<4,R,R;AA(R),(R,z);A	Ty0(SB),U;y	U,R;k	az
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	L,l5+28(FP)
A	J,48a;A(z),G;O(G)
A	m+0(FP),G
C	40(G),F;M	F,a3;P$0,E;AH	a0;AA	56(G),(F,J);A	48a,L;y	J,L;AE	ay;I	L<<4,F,F;AA(F),(E,z);A	Ty0(SB),H;y	H,E;k	ax;A(z),F;A	G,E
C	l1+12(FP),H
C	l2+16(FP),K
O(F)
A	m+0(FP),G
C	40(G),F;M	F,a3;P$0,E;AR	a2;AA	56(G),(F,J)
C	l5+28(FP),L
A	L,R;y	J,R;AE	aw;I	R<<4,F,F;AA(F),(E,z);A	Ty7(SB),H;y	H,E;k	av;A	R,40a;A(z),F;A	G,E
C	l1+12(FP),H
C	l2+16(FP),K
O(F)
A	m+0(FP),E
C	40(E),G;M	G,a3;AA	56(E),(G,F);A	48a,J;y	F,J;AE	au;I	J<<4,G,G;AA(G),(G,z);A	Ty0(SB),H;y	H,G;k	at;A(z),G
C	l0+8(FP),H
C	l1+12(FP),K
O(G)
A	m+0(FP),G
C	40(G),F;M	F,a3;P$0,E;AR	a2;AA	56(G),(F,J);A	40a,L;y	J,L;AE	as;I	L<<4,F,F;AA(F),(E,z);A	Ty7(SB),H;y	H,E;k	ar;A(z),F;A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
O(F)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	E,G;Q	a2;a0:AA	56(G),(F,J);A	48a,L;y	J,L;AE	aq;I	L<<4,F,F;AA(F),(E,z);A	Ty0(SB),H;y	H,E;k	ap;A(z),F;A	G,E
C	l2+16(FP),H
C	l1+12(FP),K
O(F)
A	m+0(FP),G
C	40(G),F;M	F,a3;P$0,E;AH	a1;AA	56(G),(F,J)
C	l5+28(FP),L
A	L,R;y	J,R;AE	ao;I	R<<4,F,F;AA(F),(E,z);A	Ty7(SB),H;y	H,E;k	an;A(z),F;A	G,E
C	l0+8(FP),H
C	l2+16(FP),K
O(F)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	E,G;Q	a2;a1:AA	56(G),(F,J)
C	l5+28(FP),L
A	L,R;y	J,R;AE	am;I	R<<4,F,F;AA(F),(E,z);A	Ty7(SB),H;y	H,E;k	al;A	R,40a;A(z),F;A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
O(F)
A	m+0(FP),E
C	40(E),G;M	G,a3;AA	56(E),(G,F);A	48a,J;y	F,J;AE	ak;I	J<<4,G,G;AA(G),(G,z);A	Ty0(SB),H;y	H,G;k	aj;A(z),G
C	l1+12(FP),H
C	l2+16(FP),K
O(G)
A	m+0(FP),G
C	40(G),F;M	F,a3;P$0,E;AR	a2;AA	56(G),(F,J);A	40a,L;y	J,L;AE	ai;I	L<<4,F,F;AA(F),(E,z);A	Ty7(SB),H;y	H,E;k	ah;A(z),F;A	G,E
C	l1+12(FP),H
C	l2+16(FP),K
O(F)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	E,G;a2:AA	56(G),(F,J);A	48a,L;y	J,L;AE	ag;I	L<<4,F,F;AA(F),(E,z);A	Ty0(SB),H;y	H,E;k	af;A(z),F;A	G,E
C	l2+16(FP),H
C	l3+20(FP),K
O(F)
A	m+0(FP),G
C	40(G),F;M	F,a3;P$0,E;AR	a4;AA	56(G),(F,J)
C	l5+28(FP),L
y	J,L;AE	ae;I	L<<4,F,F;AA(F),(E,z);A	Ty7(SB),H;y	H,E;k	ad;A	L,40a;A(z),F;A	G,E
C	l2+16(FP),H
C	l3+20(FP),K
O(F)
A	m+0(FP),E
C	40(E),G;M	G,a3;AA	56(E),(G,F);A	48a,J;y	F,J;AE	ac;I	J<<4,G,G;AA(G),(G,z);A	Ty0(SB),H;y	H,G;k	ab;A(z),G
C	l1+12(FP),H
C	l2+16(FP),K
O(G)
A	m+0(FP),G
C	40(G),F;M	F,a3;P$0,E;AR	a4;AA	56(G),(F,J);A	40a,L;y	J,L;AE	aa;I	L<<4,F,F;AA(F),(E,z);A	Ty7(SB),H;y	H,E;k	a9;A(z),F;A	G,E
C	l1+12(FP),H
C	l2+16(FP),K
O(F)
A	m+0(FP),E
C	40(E),G;M	G,a3;AA	56(E),(G,F);A	48a,J;y	F,J;AE	a8;I	J<<4,G,G;AA(G),(G,z);A	Ty0(SB),H;y	H,G;k	a7;A(z),G
C	l0+8(FP),H
C	l1+12(FP),K
O(G)
A	m+0(FP),G
C	40(G),F;M	F,a3;P$0,E;AR	a4;AA	56(G),(F,J);A	40a,L;y	J,L;AE	a6;I	L<<4,F,F;AA(F),(E,z);A	Ty7(SB),H;y	H,E;k	a5;A(z),F;A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
O(F)
A	m+0(FP),G
C	40(G),G;V	G,a4;a3:
g(f)
a4:
g(f)
a5:A	Ty3(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	G,E;A	Ty3(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	Ty3(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	G,E;A	Ty3(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	Ty3(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:A	Ty3(SB),K;O	Tsig(SB);ag:O	Tbnd(SB);ah:A	Ty3(SB),K;O	Tsig(SB);ai:O	Tbnd(SB);aj:A	G,E;A	Ty3(SB),K;O	Tsig(SB);ak:O	Tbnd(SB);al:A	Ty3(SB),K;O	Tsig(SB);am:O	Tbnd(SB);an:A	Ty3(SB),K;O	Tsig(SB);ao:O	Tbnd(SB);ap:A	Ty3(SB),K;O	Tsig(SB);aq:O	Tbnd(SB);ar:A	Ty3(SB),K;O	Tsig(SB);as:O	Tbnd(SB);at:A	G,E;A	Ty3(SB),K;O	Tsig(SB);au:O	Tbnd(SB);av:A	Ty3(SB),K;O	Tsig(SB);aw:O	Tbnd(SB);ax:A	Ty3(SB),K;O	Tsig(SB);ay:O	Tbnd(SB);az:A	R,E;A	U,H;A	Ty3(SB),K;O	Tsig(SB);b0:O	Tbnd(SB);Ah$0

TEXT ·Fn13817(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;D	H,J;A	·_consts+728(SB),L;Z(F)(L),L;AD$3,J,$32,R;AK$2,L,a0;AA	·_consts+736(SB),(L,U);C(F)(L),L;C(F)(U),U;AL	J>>3,U,J;I	J<<2,L,J;D	J,J;C(F)(J),J;AJ$1,J;k	ab;A	c,J;Q	a2;a0:A	·_consts+752(SB),J;D(F)(J),J;y	R,J;Ad	a1;AD$3,H,$29,J;A	·_consts+736(SB),L;C(F)(L),L;I	J<<4,L,J;I$8,J,L;D	L,L;Z(F)(L),L;M	L,a2;a1:A	c,J;a2:V	J,a3;D	J,J;C(F)(J),F;Q	a4;a3:A	c,F;a4:
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,l2+16(FP)
A	R,80a;s$3,F,J;s$-4,F,L;C	L,76a;P$2,J;u	a6;C	F,72a;C	J,68a;A$28090328,H;A	R,K;A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a8;A	32(E),G
C	l0+8(FP),F
I$4,F,F;D	F,F;C(G)(F),J;s$-129,J,J;C	J,(G)(F)
C	l2+16(FP),H
V	H,a9;C	68a,H;V	H,a5;C	76a,H;A	80a,K;A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;M	G,a8
g(f)
a5:C	72a,E;s$4294967292,E,E;C	c,(G)(E)
g(f)
a6:
C	K,l1+12(FP)
D	K,K;A	L,H;A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a8;A	32(E),G;C	76a,H;I$24,H,F;D	F,F;C(G)(F),F;M	F,a7
C	l0+8(FP),K
I$4,K,K;D	K,K;C(G)(K),F;s$-129,F,F;C	F,(G)(K);A E,8a;C H,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),K;M	K,a8;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn11459(SB)
A	m+0(FP),E
C	40(E),K;M	K,a8;A$28090328,H;A	80a,K;A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a8;A	32(E),G;a7:
C	l2+16(FP),H
V	H,a9
C	l1+12(FP),F
AN$3,F;u	aa;s$-4,F,H;A	80a,K;A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;V	G,a9;a8:
g(f)
a9:
g(f)
aa:s$4294967292,F,E;C	c,(G)(E)
g(f)
ab:I	L,J,J;I$16,J,U;D	U,U;A(F)(U),U;y	R,U;k	ac;I$24,J,U;D	U,U;C(F)(U),U;V	U,a2;ac:I$12,J,J;D	J,J;C(F)(J),J;AJ$1,J;k	ab;A	c,J;Q	a2

TEXT ·Fn1385(SB),$128-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;V	G,a9;D	H,J;C(F)(J),J;W$16,J,H;P$16,J;k	a0;A	c,L;Q	a2;a0:D	H,L;C(F)(L),L;M	L,a1;A	c,L;Q	a2;a1:D	L,L;C(F)(L),L;a2:
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	H,108a;M	L,a3;A	c,L;A$1,R;A	c,U;Q	a5;a3:C	J,96a;C	L,100a;W$12,J,K;D	K,K;A	K,112a;C(F)(K),K;I$8,K,G;D	G,G;I$24,K,K;D	K,K;C(F)(G),G;C	G,84a;Z(F)(K),K;q	K,79a;A E,8a;C H,16a;O ·gcasmFwdFn444(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;M	K,a6;A	32(E),K;A	112a,G;C(K)(G),G;I$4,G,G;D	G,G;C(K)(G),F;C	F,80a;C	c,(K)(G);C	108a,H;A E,8a;C H,16a;O ·gcasmFwdFn446(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;Z	79a,G;A	32(K),F;M	E,a4;A	K,E;C	108a,H;C	96a,J;C	80a,L;A	G,R;C	84a,U
C	l2+16(FP),G
Q	a5;a4:C	100a,J;D	J,J;C	c,(F)(J);A	K,E;C	108a,H;C	96a,J;C	80a,L;A	G,R;C	84a,U
C	l2+16(FP),G
a5:C	U,104a;C	L,88a;C	R,92a;W$12,J,J;D	J,J;A	J,112a;C	c,(F)(J);A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn445(SB)
A	m+0(FP),E
C	40(E),G;M	G,a6;A	32(E),F;A	112a,J;C(F)(J),J;I$24,J,L;D	L,L;C	92a,R;q	R,(F)(L);I$4,J,J;D	J,J;C	88a,L;C	L,(F)(J);C	108a,H
C	l2+16(FP),K
A	H,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn443(SB)
A	m+0(FP),F
C	40(F),J;V	J,a7;a6:
g(f)
a7:A	32(F),E;C	104a,H;V	H,a8;A	112a,K;C(E)(K),K;I$8,K,K;D	K,K;AJ$1,H;CSINC	EQ,H,H,H;C	H,(E)(K);a8:
C	l1+12(FP),H
I$8,H,H;D	H,H;A$3,K;C	K,(E)(H)
g(f)
a9:I$8,K,E;D	E,E;A$2,H;C	H,(F)(E)
g(f)

TEXT ·Fn13876(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),J;W$32,J,L;C	L,80(E);A	·_consts+320(SB),R;C(F)(R),R;AJ$1,R;u	a7
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,92a;C	L,100a;A	·_consts+760(SB),L;W$4,J,J;D	J,J;C(F)(L),L;C	L,88a;C	G,(F)(J);A	c,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13851(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;A	32(F),J;A	·_consts+624(SB),L;C(J)(L),L;V	L,a0;A	·_consts+768(SB),L;Z(J)(L),L;AI$0,L,a1;a0:C	100a,G;D	G,L;C	E,(J)(L);A	F,E;A$1,H;A$9204975,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13872(SB)
A	m+0(FP),F
C	40(F),F;M	F,a4;O Hp16(SB);Q	a8;a1:C	E,96a;C	92a,L;W$16,L,R;D	R,R;C	E,(J)(R);W$16,L,J
C	l0+8(FP),L
P$0,L;C	88a,R;w	NE,L,R,H;A	F,E;A	c,K;A$9204975,G;A	J,F;A E,8a;C H,16a;A K,24a;T(G,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),E
C	40(E),J;M	J,a4;A	32(E),K;C	96a,H;I$4,H,G;D	G,G;C(K)(G),G;AI$6,G,a2;C	92a,J;Q	a7;a2:D	H,F;C(K)(F),J;W$1,J,L;C	L,(K)(F);P$1,J;u	a3;C	92a,J;Q	a7;a3:AK$7,G,a6;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;V	G,a5;a4:
g(f)
a5:A	K,E;C	92a,J;Q	a7;a6:A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	92a,J;a7:C	J,80(E)
g(f)
a8:Q	a8

TEXT ·Fn1393(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,72a;W$32,J,L;C	L,76a;C	L,80(E);W$8,J,L;D	L,L;A	L,80a;A	c,(F)(L);I$28,H,L;D	L,L;C(F)(L),H;W$16,J,L;D	L,L;W$8,J,R;C	R,(F)(L);W$16,J,G;A$8784403,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;AJ$1,E;u	a4;A	32(F),J;A	80a,L;A(J)(L),G;A$2147483648,L;W	L,G,L;A$4294967297,R;CMN	R,L;Ad	a2
C	l0+8(FP),L
I$16,L,L;D	L,L;C(J)(L),L;W$16,L,K;D	K,R;C(J)(R),R;M	R,a0;I$16,L,L;D	L,L;C(J)(L),L;I$4,L,L;D	L,L;C(J)(L),L;C	76a,G;D	G,R;C	L,(J)(R);A	F,E;A	c,H;A$9202913,K;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,a3;Q	a4;a0:D	R,L;C(J)(L),H;A	F,E;A E,8a;T(H,K),16a;A G,24a;O ·gcasmFwdFn1392(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;AK$31,E,a1;A	32(F),H
C	l1+12(FP),K
I$8,K,G;D	G,G;A$4,J;C	J,(H)(G);D	K,K;D	E,E;A	E,(H)(K);Q	a4;a1:A	F,E;A$13,H;A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),G
C	40(G),F;M	F,a3;A	G,F;Q	a4;a2:A	F,E;A$1,H;A$8959646,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),F
C	40(F),J;V	J,a4;a3:
g(f)
a4:C	72a,E;C	E,80(F)
g(f)

TEXT ·Fn13994(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),H;C	H,76a;W$32,H,H;C	H,92a;C	H,80(E);A E,8a;O ·gcasmFwdFn13957(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a5;A	32(H),F;V	E,a0;A	·_consts+776(SB),J;Z(F)(J),J;AK$0,J,a1;a0:C	76a,J;W$16,J,L;D	L,L
C	l0+8(FP),R
C	R,(F)(L);A	·_consts+584(SB),L;C(F)(L),F;W$16,J,G;A	H,E;A	F,H;A$9742251,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37939(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,a6;Q	a5;a1:A	·_consts+784(SB),J;C(F)(J),J;V	J,a4;C	J,80a;A	H,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,88a;I$2,E,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,84a
A	m+0(FP),K
A	32(K),G;C	88a,H;V	H,a2;A	G,96a;A	H,G;A	E,H;A	K,E
C	l0+8(FP),K
A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	84a,E;C	88a,H
A	m+0(FP),K
A	96a,G;a2:I	E,H,J;D	J,J;A$10,L;AO	L,(G)(J);I$1,H,F;C	80a,H;A	E,G;A	K,E;A$7,K;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn13964(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a5;C	E,72a;A	J,E;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);C	72a,E;AK$31,E,a3
A	m+0(FP),F
Q	a6;a3:
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn10920(SB)
A	m+0(FP),H
C	40(H),K;M	K,a5;A	H,F;Q	a6;a4:C	92a,G;D	G,J
C	l0+8(FP),L
C	L,(F)(J);A	·_consts+584(SB),J;C(F)(J),F;A	H,E;A	F,H;A$9742251,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37939(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,a6;a5:
g(f)
a6:C	76a,E;C	E,80(F)
g(f)

TEXT ·Fn14015(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;A	·_consts+792(SB),F;C(G)(F),F;P	F,H;Aq	a0;P$0,F;A$64,J;w	NE,F,J,F;Q	a4;a0:A	·_consts+800(SB),K;C(G)(K),K;a1:AY$2,H,H;I	H<<1,H,H;I	H,K,H;D	H,K;A$12884901888,F;A	F,(G)(K);I$8,H,F;D	F,F;A$6,J;C	J,(G)(F);I$2,H,H;D	H,H;A$1,F;q	F,(G)(H);q	F,(G)(K);A$1,E;a2:
C E,r0+16(FP)
g(f)
a3:I	F,F,F;a4:P	F,H;AW	a3
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,76a;A	·_consts+800(SB),J;C(G)(J),H;AY$2,F,G;I	G<<1,G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn38025(SB);C 24a,E;M	E,a5;A	c,E;Q	a2;a5:
A	m+0(FP),F
A	32(F),J;A	·_consts+792(SB),L;C(J)(L),L;C	76a,R;W	L,R,U;AY$2,U,U;I	U<<1,U,G;V	G,a6;C	E,72a;A	J,80a;AY$2,L,J;I	J<<1,J,J;I	J,E,H;A	F,E;A	c,K;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB);C	72a,E;A	80a,J;C	76a,R;a6:A	·_consts+792(SB),F;C	R,(J)(F);A	·_consts+800(SB),F;C	E,(J)(F)
C	l0+8(FP),H
A	J,G;A	E,K;Q	a1

TEXT ·Fn14084(SB),$128-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),R;C	R,104a;W$48,R,U;C	U,80(E);W$36,R,R;A	c,F;A	K,J;A	G,L;A	H,K;A	c,G;A	R,H;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;O ·gcasmFwdFn14076(SB);C 40a,E
A	m+0(FP),H
C	40(H),R;M	R,a7;A	32(H),L;M	E,a0;C	104a,R;W$36,R,U;D	U,U;C(L)(U),K;C	K,100a;Q	a2;a0:A	·_consts+304(SB),K;C	E,(L)(K);C	104a,E;C	E,80(H)
g(f)
a1:C	100a,K;C	104a,R;a2:W$4,R,U;D	U,U;A	U,112a;C	c,(L)(U);W$16,R,Y;D	Y,Y;A	c,(L)(Y);W$24,R,Y;D	Y,Y;A	c,(L)(Y);W$32,R,Y;D	Y,Y;A	c,(L)(Y);Q	a4;a3:C	100a,K;C	104a,R;a4:AA	120(H),(L,E);A	368(L),L;W$4,R,F;W$32,R,J;A	c,G;O(L);AJ$27,E;k	a5;C	E,108a
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn14117(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;C	108a,G;AJ$27,G;M	K,a7;M	E,a3;A	32(H),L;Q	a6;a5:
A	m+0(FP),H
A	32(H),L;AI$31,E,a9;A	E,G;a6:A	·_consts+304(SB),R;A	c,U;W	G,U,Y;C	Y,(L)(R);u	a1;Q	a8;a7:
g(f)
a8:A	H,E;A$127,H;A E,8a;C H,16a;O ·gcasmFwdFn37753(SB);O Hp16(SB);Q	ad;a9:A	112a,K;C(L)(K),K;s$127,K,G;V	G,aa;AL$128,G,K;Q	ab;aa:AD$8,K,$8,K;ab:A	H,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37753(SB);O Hp16(SB);ac:Ah$0;Q	ac;ad:Q	ad

TEXT ·Fn14198(SB),$80-24
N
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),K
C	80(E),G;C	G,64a;W$48,G,H;C	H,68a;C	H,80(E);A$8,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn31610(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;V	E,a0;AJ$2,E;k	a3;A	G,E;A$9722699,H;A E,8a;C H,16a;O ·gcasmFwdFn14149(SB)
A	m+0(FP),K
C	40(K),K;M	K,a6;O Hp16(SB);Q	aa;a0:A	32(G),F;C	64a,J;W$24,J,L;D	L,L;A$3,R;A	R,(F)(L)
A	l1+16(FP),L
s$268435455,L,R;W$12,J,U;D	U,U;C	R,(F)(U);W$8,J,U;D	U,U;Aj$56,L,Y;W$4,J,S;D	S,S;AD$28,L,$28,L;C	L,(F)(U);C	Y,(F)(S);V	L,a1;A$2,L;Q	a2;a1:P$0,R;AF	NE,L;a2:W$28,J,R;D	R,R;W$16,J,U;D	U,U;W$12,J,S;W$28,J,H;y$0,Y;A$3,J;w	EQ,L,J,J;C	J,(F)(R);C	S,(F)(U);A	G,E;C	68a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn31601(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;V	E,a5;AJ$2,E;u	a4;a3:A	G,E;A E,8a;O ·gcasmFwdFn14151(SB)
A	m+0(FP),H
C	40(H),H;M	H,a6;O Hp16(SB);Q	a9;a4:A	G,E;A$9722699,H;A E,8a;C H,16a;O ·gcasmFwdFn14149(SB)
A	m+0(FP),K
C	40(K),K;M	K,a6;O Hp16(SB);Q	a8;a5:A	G,E
C	l0+8(FP),H
C	68a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn14199(SB)
A	m+0(FP),E
C	40(E),G;M	G,a6;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn31597(SB)
A	m+0(FP),K
C	40(K),G;V	G,a7;a6:
g(f)
a7:C	64a,E;C	E,80(K)
g(f)
a8:Q	a8;a9:Q	a9;aa:Q	aa

TEXT ·Fn14202(SB),$80-24
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A l2+16(FP),G
A	32(E),F;C	80(E),J;W$32,J,L;C	L,80(E);W$24,J,L;D	L,L;A$3,R;A	R,(F)(L);s$268435455,G,L;W$12,J,R;D	R,R;C	L,(F)(R);W$8,J,R;D	R,R;Aj$56,G,U;W$4,J,Y;D	Y,Y;AD$28,G,$28,S;C	S,(F)(R);C	U,(F)(Y);V	S,a0;A$2,L;Q	a1;a0:P$0,L;AF	NE,L;a1:
A	E,m+0(FP)
W$28,J,R;D	R,R;D	K,Y;W$16,J,S;D	S,S;W$12,J,X;y$0,U;A$3,U;w	EQ,L,U,L;C	L,(F)(R);C(F)(Y),R;C	X,(F)(S);D	L,F;I	F,R,F;A$76695843,L;y	L,F;Aq	a2;A	E,G;Q	a5;a2:C	J,68a;W$28,J,F;P	F,K;k	a3;A	H,G;A	K,H;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn31622(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a4;Q	a7;a3:A	H,G;A	K,H;A	F,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn31618(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;A	F,G;a4:V	E,a8;AJ$2,E;u	a6;a5:A	G,E;A E,8a;O ·gcasmFwdFn14151(SB)
A	m+0(FP),H
C	40(H),H;M	H,a7;O Hp16(SB);Q	aa;a6:A	G,E;A$9722699,H;A E,8a;C H,16a;O ·gcasmFwdFn14149(SB)
A	m+0(FP),K
C	40(K),K;M	K,a7;O Hp16(SB);Q	a9;a7:
g(f)
a8:C	68a,E;C	E,80(G)
g(f)
a9:Q	a9;aa:Q	aa

TEXT ·Fn14527(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	96(E),G;W	G,K,G;P$65536,G;Aq	a8;A	32(E),G;W$32,K,K;C	K,80(E);I$4,H,K;D	K,K;C(G)(K),K;V	K,a0;I$8,K,F;D	F,F;C(G)(F),F;P	F,H;k	a7;a0:I$8,H,F;D	F,F;C(G)(F),F;V	F,a1;P	F,H;u	am;I$4,F,J;D	J,J;C(G)(J),J;P	J,H;k	am;a1:D	H,J;C(G)(J),J;V	J,a3;M	K,a2;I$12,J,K;D	K,K;C(G)(K),K;P	K,H;k	a6;a2:M	F,a3;I$16,J,K;D	K,K;C(G)(K),K;P	K,H;k	a5;a3:I$12,H,K;D	K,K;C(G)(K),K;V	K,a4
A	E,m+0(FP)
C	H,l0+8(FP)
Q	ab;a4:A$1,H;Q	aa;a5:A	c,H;Q	aa;a6:A	c,H;Q	aa;a7:A	c,H;Q	aa;a8:O Hp16(SB);a9:Ah$0;Q	a9;aa:C	80(E),K;I$32,K,K;C	K,80(E);A	H,E
C E,r0+16(FP)
g(f)
ab:D	K,F;C(G)(F),J;P	J,H;k	am;C	80(E),J;C	96(E),L;W	L,J,L;P$65536,L;Aq	al;W$32,J,J;C	J,80(E);I$4,K,J;D	J,J;C(G)(J),J;V	J,ac;I$8,J,L;D	L,L;C(G)(L),L;P	L,K;k	aj;ac:I$8,K,L;D	L,L;C(G)(L),L;V	L,ad;P	L,K;u	as;I$4,L,R;D	R,R;C(G)(R),R;P	R,K;k	as;ad:C(G)(F),F;V	F,af;M	J,ae;I$12,F,J;D	J,J;C(G)(J),J;P	J,K;k	ai;ae:M	L,af;I$16,F,F;D	F,F;C(G)(F),F;P	F,K;k	ah;af:I$12,K,F;D	F,F;C(G)(F),F;M	F,ag;A$1,F;Q	ak;ag:C	K,68a;Q	aq;ah:A	c,F;Q	ak;ai:A	c,F;Q	ak;aj:A	c,F;ak:C	80(E),J;I$32,J,J;C	J,80(E);V	F,am;I$8,K,K;D	K,K;C(G)(K),K;M	K,ab;Q	ao;al:O Hp16(SB);Q	an;am:A	c,H;Q	aa;an:Q	an;ao:A$1,H;Q	aa;ap:A	K,E
C	l0+8(FP),H
C	68a,K;aq:D	F,J;C(G)(J),J;P	J,K;k	as;C	F,64a;A	F,H;A E,8a;C H,16a;O ·Fn14527(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;V	E,ar;C	64a,F;I$8,F,F;D	F,F;C(G)(F),F;M	F,ap;A	K,E
C	l0+8(FP),H
C	68a,K;A$1,F;Q	ak;ar:A	K,E
C	l0+8(FP),H
C	68a,K;as:A	c,F;Q	ak

TEXT ·Fn14557(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),G;I$68,H,F;D	F,F;A	F,80a;C(G)(F),F;I$72,F,F;D	F,F;C	K,(G)(F);A$5,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn14735(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a8;A	32(G),L;A	80a,R;C(L)(R),U;I$72,U,U;D	U,U;C	c,(L)(U);V	E,a7;D	E,F
C	l1+12(FP),J
C	J,(L)(F);I$16,J,F;D	F,F;I$4,E,U;D	U,U;C(L)(F),Y;C	Y,(L)(U);V	Y,a0;I$8,Y,U;D	U,U;C	E,(L)(U);Q	a1;a0:I$12,J,U;D	U,U;C	E,(L)(U);a1:C	E,(L)(F);A	G,E
C	l0+8(FP),H
A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn14735(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a8;V	E,a6;A	32(G),L;I$44,E,R;D	R,R;C(L)(R),R;P$6,R;u	a2
C	l1+12(FP),K
Q	a4;a2:I$28,E,R;D	R,R;C(L)(R),R;M	R,a3
C	l1+12(FP),K
Q	a4;a3:D	R,R;C(L)(R),R
C	l1+12(FP),K
I$28,K,U;D	U,U;C(L)(U),U;D	U,U;C(L)(U),L;P	R,L;u	a5;a4:
C	l0+8(FP),H
A$602,F;A	c,J;A	E,L;A	G,E;A	L,G;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn14607(SB)
A	m+0(FP),L
C	40(L),R;M	R,a8;A	32(L),E;A	80a,H;C(E)(H),H;I$12,H,H;D	H,H;A$1,K;C	K,(E)(H)
g(f)
a5:
C	l0+8(FP),H
A	E,K;A	G,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn14716(SB)
A	m+0(FP),G
C	40(G),G;M	G,a8
g(f)
a6:A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
A	c,G;A$602,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn14607(SB)
A	m+0(FP),L
C	40(L),L;M	L,a8
g(f)
a7:A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
A	c,G;A$602,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn14607(SB)
A	m+0(FP),L
C	40(L),L;V	L,a9;a8:
g(f)
a9:
g(f)

TEXT ·Fn14631(SB),$96-24
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),J;I$20,K,L;D	L,L;A	L,80a;C(J)(L),R;M	R,a7;a0:A E,8a;C H,16a;O ·gcasmFwdFn14741(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;C	E,76a;A	32(K),G;I$16,E,F;D	F,F;A$34,J;C	J,(G)(F);A	·_consts+808(SB),F
C	l0+8(FP),J
I	J,F,F;D	F,F;C(G)(F),H;A	K,E
C	l2+16(FP),K
A E,8a;T(H,K),16a;O ·gcasmFwdFn14437(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a3;A	32(G),F;C	76a,J;I$20,J,L;D	L,L;C	E,(F)(L)
C	l3+20(FP),E
M	E,a1;A	c,E;Q	a2;a1:A	·_consts+808(SB),J
C	l0+8(FP),L
I	L,J,J;D	J,J;C(F)(J),H;A	E,K;A	G,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn14437(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a3;A	32(G),F;C	76a,J;a2:I$24,J,J;D	J,J;C	E,(F)(J)
C	l0+8(FP),H
I$1644,H,K;A	G,E
C	l2+16(FP),G
A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn14628(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;A	32(F),H;C	76a,K;I$4,K,G;D	G,G;C	E,(H)(G);A	80a,E;C(H)(E),E;M	E,a6
C	l1+12(FP),E
I$20,E,E;D	E,E;C	K,(H)(E);Q	a4;a3:
g(f)
a4:
g(f)
a5:A	G,E;a6:D	E,E;C(H)(E),G;M	G,a5;C	K,(H)(E);Q	a4;a7:I$20,R,U;D	U,U;C(J)(U),U;V	U,a8;D	U,Y;Z(J)(Y),Y;D	G,S;Z(J)(S),S;P	Y,S;k	a9;I$1,U,U;I$1,G,S;Q	ag;a8:D	R,R;C(J)(R),R;M	R,a7;Q	a0;a9:q	S,U;q	Y,Y;P	U,Y;A$1,U;A$-1,Y;w	GT,U,Y,S;aa:M	S,a8;I$24,R,G;D	G,G;A	G,80a;C(J)(G),K;V	K,ab;A	·_consts+808(SB),L;I	H,L,L;D	L,L;C(J)(L),L;D	L,R;C(J)(R),R;I$8,R,R;D	R,R;C(J)(R),J;AA	56(E),(R,U);y	U,J;AE	ae;I	J<<4,R,J;AA(J),(J,z);A	Ty7(SB),R;y	R,J;k	ad;A(z),G;A	L,H;O(G)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	32(E),J
C	l0+8(FP),H
A	80a,G
C	l3+20(FP),F
ab:V	F,ac;A	·_consts+808(SB),G;I	H,G,G;D	G,G;C(J)(G),H;A	F,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn14437(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a3;A	32(G),H;A	80a,K;C	E,(H)(K)
g(f)
ac:C	c,(J)(G)
g(f)
ad:A	J,E;A	R,H;A	Ty3(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:I$1,U,U;I$1,S,S;A	X,Y;ag:V	Y,ah;D	S,Y;Z(J)(Y),Y;D	U,X;Z(J)(X),X;P	Y,X;u	af;A	Y,S;A	X,Y;Q	a9;ah:A$1,U;A$-1,Y;A	c,S;Q	aa

TEXT ·Fn14651(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
q(E),Af;V	G,a5;A	32(E),J;I$24,G,L;D	L,L;C(J)(L),L;V	L,a4;I$4,G,R;D	R,R;C(J)(R),R;V	R,a0;V	K,a0;D	R,R;C(J)(R),R;P$161,R;k	a0;I$28,K,R;D	R,R;C(J)(R),R;V	R,a0;D	R,R;C(J)(R),R;W$23,R,R;P$2,R;AT	a7;a0:D	L,R;q(J)(R),R;P$127,R;AQ	a1;A	·_consts+816(SB),U;I	R<<2,U,R;D	R,R;C(J)(R),R;s$1,R,R;Q	a2;a1:A	c,R;a2:V	R,a3;I$1,L,R;D	R,R;Z(J)(R),R;V	R,a7;I$2,L,L;A	c,F;Q	a9;a3:A$555,F;Q	a6;a4:A$598,F;Q	a6;a5:A$598,F;a6:
A	E,m+0(FP)
A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn14611(SB)
A	m+0(FP),J
C	40(J),J;V	J,a7
g(f)
a7:
g(f)
a8:I$1,L,L;a9:M	F,aa;s$255,R,U;P$37,U;k	aa;A$1,F;Q	ad;aa:M	F,af;q	R,R;P$127,R;AQ	ab;A	·_consts+816(SB),U;I	R<<2,U,R;D	R,R;C(J)(R),R;s$1,R,R;Q	ac;ab:A	c,R;ac:V	R,ae;A	c,F;ad:D	L,R;Z(J)(R),R;M	R,a8;Q	a7;ae:A$555,F;Q	a6;af:A$555,F;Q	a6

TEXT ·Fn14733(SB),$112-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;I$68,H,L;D	L,L;I$12,H,R;D	R,R;C(J)(L),L;C(J)(R),U;V	U,a0;I$44,U,Y;D	Y,Y;C(J)(Y),Y;P$13,Y;u	a4;a0:I$124,L,G;D	G,G;C(J)(G),G;D	G,F;C(J)(F),F;D	F,F;C(J)(F),F;AA	56(E),(J,U);y	U,F;AE	am;I	F<<4,J,F;AA(F),(F,z);A	Ty0(SB),J;y	J,F;k	al;C	L,68a;A	R,88a;A(z),F;A	G,H;A$68,K;O(F)
A	m+0(FP),G
C	40(G),F;M	F,a5;C	E,84a;A	32(G),F;A	F,96a;A	E,H;A	c,K;A	G,E;A$68,G;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB);C	84a,F;I$44,F,J;D	J,J;A$13,L;A	96a,R;C	L,(R)(J);C	68a,J;D	J,J;A(R)(J),J;I$48,F,L;D	L,L;A	J,(R)(L);A	88a,J;C(R)(J),L;V	L,a3;I$4,L,J;D	J,J;C(R)(J),U;I$8,F,Y;D	Y,Y;D	L,S;D	F,X;I$4,F,d;D	d,d;C	U,(R)(d);C	F,(R)(J);C	L,(R)(Y);C(R)(S),J;C	J,(R)(X);C(R)(d),U;V	U,a1;I$8,U,U;D	U,U;C	F,(R)(U);a1:I$12,J,J;D	J,J;C(R)(J),U;P	L,U;k	a2;C	F,(R)(J);a2:
A	m+0(FP),E
C	l0+8(FP),H
A	F,U;A	R,J;Q	a4;a3:C	F,(R)(J)
A	m+0(FP),E
C	l0+8(FP),H
A	F,U;A	R,J;a4:C	U,80a;I$20,U,L;D	L,L;C(J)(L),R;V	R,a6;A	L,88a;Q	ai;a5:
g(f)
a6:A	c,K;a7:C	K,64a;C(J)(L),L;M	L,af;a8:A	c,G;a9:M	G,ad;I$312,H,L;D	L,L;C(J)(L),L;P$4,L;u	ad;W$1,L,L;P$12,L;Ad	aa;A	c,J;Q	ac;aa:C	L,R;s$31,R,R;A$8175,Y;Aj	R,Y,R;AK$0,R,ab;A	c,J;Q	ac;ab:A	·_consts+824(SB),R;I	L<<2,R,L;D	L,L;C(J)(L),L;I$4,L,L;D	L,L;C(J)(L),J;ac:V	J,ad;A	U,K;A$8857443,G;A	J,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn14630(SB);C 32a,E
A	m+0(FP),E
C	40(E),J;M	J,a5
C	l0+8(FP),H
C	64a,K;C	80a,U;ad:M	K,ae;A	U,K;A$8742621,G;A$9433393,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn14630(SB);C 32a,E
A	m+0(FP),J
C	40(J),J;M	J,a5;ae:
g(f)
af:I$20,L,R;D	R,R;C(J)(R),R;V	R,ag;C	L,72a;A	R,H;A$8857443,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn14443(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;V	E,ah;A	G,E
C	l0+8(FP),H
C	64a,K;C	72a,L;C	80a,U;A	F,J;ag:D	L,L;C(J)(L),L;M	L,af;Q	a8;ah:A	G,E
C	l0+8(FP),H
C	64a,K;C	80a,U;A	F,J;C	72a,G;Q	a9;ai:I$20,R,Y;D	Y,Y;C(J)(Y),Y;V	Y,aj;C	R,76a;A	Y,H;A$8742621,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn14443(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;V	E,ak;A	G,E
C	l0+8(FP),H
A	88a,L;C	76a,R;C	80a,U;A	F,J;aj:D	R,R;C(J)(R),R;M	R,ai;Q	a6;ak:A	G,E
C	l0+8(FP),H
A	88a,L;C	80a,U;A	F,J;C	76a,K;Q	a7;al:A	F,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);am:O	Tbnd(SB);Ah$0

TEXT ·Fn1478(SB),$80-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,68a;W$16,J,G;C	G,80(E);I$28,H,L;D	L,L;C(F)(L),L;M	L,ae;I$16,H,L;D	L,L;C(F)(L),L;W$16,L,R;D	R,R;C(F)(R),R;V	R,ad;P$16,L;k	a0;A	c,G;Q	a1;a0:D	R,G;C(F)(G),G;a1:I$4,G,R;D	R,R;C(F)(R),R;W$5,R,R;P$13,R;AQ	a2;C	R,R;s$31,R,R;A$16035,U;Aj	R,U,R;AI$0,R,a2;A$1,R;Q	a3;a2:I$32,G,R;D	R,R;C(F)(R),R;P$0,R;AF	EQ,R;a3:V	R,a4;A$7,H;Q	a8;a4:I$20,G,R;D	R,R;C(F)(R),R;M	R,a5;A$8,H;Q	a8;a5:I$4,R,U;D	U,U;C(F)(U),U;W$5,U,U;P$13,U;AQ	a6;C	U,U;s$31,U,U;A$16035,Y;Aj	U,Y,U;AI$0,U,a6;A$1,R;Q	a7;a6:I$32,R,R;D	R,R;C(F)(R),R;P$0,R;AF	EQ,R;a7:V	R,ab;A$7,H;a8:W$12,L,G;D	G,G;C(F)(G),G;V	G,a9;I$4,G,G;D	G,G;C(F)(G),G;M	G,aa;a9:A$10401464,G;aa:I$9,G,G;D	G,G;Z(F)(G),K;A E,8a;T(H,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),G
C	40(G),F;M	F,ag;Q	af;ab:W$12,L,K;D	K,K;C(F)(K),K;V	K,ac;I$8,K,K;D	K,K;C(F)(K),L;AJ$1,L;u	ac;I$1,L,L;C	L,(F)(K);ac:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn15401(SB)
A	m+0(FP),K
C	40(K),G;M	G,ag;A	K,G;Q	af;ad:I$16,L,J;D	J,J;C(F)(J),J;I$4,J,J;D	J,J;C(F)(J),J;D	G,L;C	J,(F)(L);A	c,H;A$9202913,K;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,ag;A	F,G;Q	af;ae:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;M	K,ag;A	H,G;af:C	68a,E;C	E,80(G)
g(f)
ag:
g(f)

TEXT ·Fn15351(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;V	H,a0;A	32(E),G;V	K,a3;Q	a2;a0:A$-1,E
C E,r0+16(FP)
g(f)
a1:I$1,H,H;a2:D	H,F;Z(G)(F),F;W$9,F,F;P$23,F;AQ	a3;C	F,F;s$31,F,F;A$1,J;AY	F,J,F;A$8388627,L;AN	L,F;k	a1;a3:
A	E,m+0(FP)
C	K,l1+12(FP)
C	H,80a;C	80(E),F;C	F,92a;W$16,F,J;C	J,84a;C	J,80(E);D	H,L;q(G)(L),L;AK$31,L,a5;s$255,L,L;P$58,L;k	a4;A	H,L;Q	ah;a4:W$4,F,R;D	R,R;A$1,U;C	U,(G)(R);Q	a7;a5:W$4,F,J;D	J,J;A$4,L;C	L,(G)(J);W$4,F,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AI$31,E,a6
A	m+0(FP),E
A	32(E),G
C	l1+12(FP),K
C	92a,F;C	84a,J;C	80a,L;A	L,H;Q	ah;a6:A	E,L
A	m+0(FP),E
a7:A	L,H;A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn15206(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;M	E,a8;A	G,E
C	l1+12(FP),K
C	84a,J;C	80a,L;A	L,H;A	F,G;C	92a,F;Q	ah;a8:C	92a,J;W$4,J,L;D	L,L;A	L,96a;C(F)(L),R;C	80a,U;I	R,U,Y;A$-1,S;W	R,S,R;Q	aa;a9:C	76a,S;I	S,L,Y;W	L,R,R;C	92a,J;A	96a,L;C	80a,U;aa:C	Y,76a;C	R,64a;D	Y,S;q(F)(S),S;AK$31,S,ab;s$255,S,S;P$58,S;u	ad;A$1,X;C	X,(F)(L);Q	ac;ab:A$4,R;C	R,(F)(L);W$4,J,K;A	G,E;A	Y,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AK$31,E,ag
A	m+0(FP),G
A	E,S;ac:A	G,E;A	S,H;A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn15205(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;V	E,af;A	96a,J;C(F)(J),L;C	64a,R;P	L,R;AE	a9;Q	ae;ad:A	G,E
C	l1+12(FP),K
C	84a,J;A	U,L;A	Y,H;A	F,G;C	92a,F;Q	ah;ae:A	G,E
C	l1+12(FP),K
C	84a,J;C	80a,L;A	c,H;A	F,G;C	92a,F;Q	ah;af:A	G,E
C	l1+12(FP),K
C	84a,J;C	80a,L;C	76a,H;A	F,G;C	92a,F;Q	ah;ag:
A	m+0(FP),E
A	32(E),G
C	l1+12(FP),K
C	92a,F;C	84a,J;C	80a,L;C	76a,H;ah:C	F,80(E);V	H,ao;P	L,H;u	an;D	H,L;Z(G)(L),L;P$58,L;k	aq;C	H,88a;C	J,80(E);I$1,H,J;C	J,72a;D	J,L;q(G)(L),L;AK$31,L,aj;s$255,L,L;P$58,L;k	ai;A	J,H;Q	b3;ai:W$4,F,R;D	R,R;A$1,U;C	U,(G)(R);Q	al;aj:W$4,F,L;D	L,L;A$4,R;C	R,(G)(L);W$4,F,K;A	J,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AI$31,E,ak
A	m+0(FP),H
A	32(H),G;A	H,E;C	72a,H
C	l1+12(FP),K
C	92a,F;A	H,J;Q	b3;ak:A	E,L
A	m+0(FP),E
al:A	L,H;A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn15206(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;M	E,am;A	G,E;C	72a,H
C	l1+12(FP),K
A	H,J;A	F,G;C	92a,F;Q	b3;am:C	92a,J;W$4,J,L;D	L,L;A	L,96a;C(F)(L),R;C	88a,U;I	R,U,U;I$1,U,U;A$-1,Y;W	R,Y,R;Q	aw;an:A$1,E;Q	ap;ao:A$1,E;ap:
C E,r0+16(FP)
g(f)
aq:M	K,at;D	H,H;Z(G)(H),H;ar:AN$255,H;AF	NE,E;Q	ap;as:I$1,H,H;at:D	H,K;Z(G)(K),K;W$9,K,F;P$23,F;AQ	au;C	F,F;s$31,F,F;A$1,J;AY	F,J,F;A$8388627,L;AN	L,F;k	as;A	K,H;Q	ar;au:A	K,H;Q	ar;av:C	68a,Y;I	Y,L,U;W	L,R,R;C	92a,J;A	96a,L;aw:C	U,68a;C	R,60a;D	U,Y;q(F)(Y),Y;AK$31,Y,ax;s$255,Y,Y;P$58,Y;u	az;A$1,S;C	S,(F)(L);Q	ay;ax:A$4,R;C	R,(F)(L);W$4,J,K;A	G,E;A	U,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AK$31,E,b2
A	m+0(FP),G
A	E,Y;ay:A	G,E;A	Y,H;A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn15205(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;V	E,b1;A	96a,J;C(F)(J),L;C	60a,R;P	L,R;AE	av;Q	b0;az:A	G,E;C	72a,H
C	l1+12(FP),K
A	F,G;A	J,F;A	U,J;Q	b3;b0:A	G,E;C	72a,H
C	l1+12(FP),K
A	c,J;A	F,G;C	92a,F;Q	b3;b1:A	G,E;C	72a,H
C	l1+12(FP),K
C	68a,J;A	F,G;C	92a,F;Q	b3;b2:
A	m+0(FP),H
A	32(H),G;A	H,E;C	72a,H
C	l1+12(FP),K
C	92a,F;C	68a,J;b3:C	F,80(E);V	J,b5;P	H,J;u	b4;A	J,H;Q	aq;b4:A$1,E;Q	ap;b5:A$1,E;Q	ap

TEXT ·Fn15369(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;V	H,ad;V	K,ad;A	32(E),F;I$4,K,J;D	J,J;C(F)(J),J;W$1,J,J;C	J,J;y$17,J;AQ	ad
A	E,m+0(FP)
A$·Fn15369_jt72(SB),G;D J,Af;A(G)(Af<<3),Af;Q(Af);AC$0xD28387BB;AC$0xF2B007DB;AC$0xF2C1D31B;Q aa;AC$0xD28B95FB;AC$0xF2B3415B;AC$0xF2C5143B;Q a0;AC$0xD287CD3B;AC$0xF2B0095B;AC$0xF2DFD31B;Q a9;AC$0xD291581B;AC$0xF2B2709B;AC$0xF2D3531B;Q a1;AC$0xD29AAC3B;AC$0xF2AF5F9B;AC$0xF2CB731B;Q ad;AC$0xD29FB2DB;AC$0xF2B00BBB;AC$0xF2D0531B;Q ab;a0:A$1,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn15370(SB)
A	m+0(FP),F
C	40(F),F;M	F,ac
g(f)
a1:I$12,K,J;D	J,J;C(F)(J),J;M	J,a7
C	H,l0+8(FP)
I$32,K,G;D	G,G;I$8,K,J;D	J,J;C(F)(J),K;C(F)(G),G;V	G,a5;C	K,72a;I$44,G,J;D	J,J;C(F)(J),J;V	J,a3;I$48,J,J;D	J,J;C(F)(J),J;V	J,a3;C	G,76a;A	J,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn15177(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;V	E,a2;A	G,K;Q	a6;a2:A	G,E
C	l0+8(FP),H
C	72a,K;C	76a,G;a3:I$40,G,J;D	J,J;C(F)(J),J;P$1,J;u	a5;I$48,G,G;D	G,G;C(F)(G),G;V	G,a5;I$48,G,G;D	G,G;C(F)(G),G;V	G,a5;A	G,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn15177(SB);C 24a,E;V	E,a4
A	m+0(FP),J
A	32(J),F;A	J,K;Q	a6;a4:
A	m+0(FP),E
C	72a,K;a5:A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn15111(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;a6:V	E,ad
C	l0+8(FP),H
A	E,J;A	K,E;a7:I$48,J,L;D	L,L;C(F)(L),L;P$6,L;u	a8;I$72,J,L;D	L,L;C(F)(L),R;AK$3,R,ad;A	L,80a;AL$8,R,R;C	R,(F)(L);A	J,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn15370(SB)
A	m+0(FP),F
C	40(F),J;M	J,ac;A	32(F),E;A	80a,H;C(E)(H),K;s$-9,K,K;C	K,(E)(H)
g(f)
a8:I$40,J,G;D	G,G;C(F)(G),K;A E,8a;T(H,K),16a;O ·gcasmFwdFn15084(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;M	G,ac
g(f)
a9:I$40,K,G;D	G,G;C(F)(G),K;A E,8a;T(H,K),16a;O ·gcasmFwdFn15084(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;M	G,ac
g(f)
aa:A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn15370(SB)
A	m+0(FP),F
C	40(F),F;M	F,ac
g(f)
ab:I$8,K,G;D	G,G;C(F)(G),K;A E,8a;T(H,K),16a;O ·gcasmFwdFn15084(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;V	G,ad;ac:
g(f)
ad:
g(f)

TEXT ·Fn15589(SB),$64-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;V	H,a1;V	K,a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;P$0,E;AR	a0
A	m+0(FP),H
A	32(H),H
C	l0+8(FP),K
D	K,G;Z(H)(G),G;V	G,a1
C	l1+12(FP),F
D	F,J;Z(H)(J),J;A	·_consts+832(SB),L;I	J,L,J;D	J,J;Z(H)(J),J;Q	a3;a0:
C	l0+8(FP),E
C E,r0+16(FP)
g(f)
a1:A	c,E
C E,r0+16(FP)
g(f)
a2:I$1,K,K;a3:s$255,G,G;I	L,G,G;D	G,G;Z(H)(G),G;P	J,G;k	a6;P	K,F;u	a7;A	c,G;Q	a5;a4:I$1,G,G;a5:I	K,G,R;D	R,R;Z(H)(R),R;I	L,R,R;D	R,R;Z(H)(R),R;I	F,G,U;D	U,U;Z(H)(U),U;I	L,U,Y;D	Y,Y;Z(H)(Y),Y;P	R,Y;k	a6;W$1,E,R;P	R,G;u	a9;M	U,a4;Q	a8;a6:I$1,K,G;D	G,G;Z(H)(G),G;M	G,a2;Q	a1;a7:A	K,E
C E,r0+16(FP)
g(f)
a8:A	K,E
C E,r0+16(FP)
g(f)
a9:A	K,E
C E,r0+16(FP)
g(f)

TEXT ·Fn15596(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
q(E),Af;V	H,a0;A	32(E),K;D	H,G;Z(K)(G),G;M	G,a1;A$1,E
C E,r0+16(FP)
g(f)
a0:A	c,E
C E,r0+16(FP)
g(f)
a1:q	G,F;AK$31,F,a2;A$1,E;Q	a5;a2:s$224,G,F;P$192,F;k	a3;I$1,H,G;D	G,G;q(K)(G),G;AJ$64,G;AW	a6;A$2,E;Q	a5;a3:s$240,G,F;P$224,F;k	a4;I$1,H,G;D	G,G;q(K)(G),G;AJ$65,G;AH	a8;I$2,H,G;D	G,G;q(K)(G),G;AJ$64,G;AW	a7;A$3,E;Q	a5;a4:s$248,G,G;P$240,G;k	ad;I$1,H,G;D	G,G;q(K)(G),G;AJ$65,G;AH	ac;I$2,H,G;D	G,G;q(K)(G),G;AJ$65,G;AH	ab;I$3,H,G;D	G,G;q(K)(G),G;AJ$65,G;AH	aa;A$4,E;a5:I	H,E,H;D	H,G;Z(K)(G),G;M	G,a1;Q	a9;a6:A	c,E
C E,r0+16(FP)
g(f)
a7:A	c,E
C E,r0+16(FP)
g(f)
a8:A	c,E
C E,r0+16(FP)
g(f)
a9:A$1,E
C E,r0+16(FP)
g(f)
aa:A	c,E
C E,r0+16(FP)
g(f)
ab:A	c,E
C E,r0+16(FP)
g(f)
ac:A	c,E
C E,r0+16(FP)
g(f)
ad:A	c,E
C E,r0+16(FP)
g(f)

TEXT ·Fn15598(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;V	H,a2;AK$31,K,a1;A	32(E),G;V	K,a0;A	H,F;Q	ab;a0:A	c,K;Q	a4;a1:A	c,E;Q	a3;a2:A	c,E;a3:
C E,r0+16(FP)
g(f)
a4:A	·_consts+840(SB),F;C(G)(F),G;AA	56(E),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),F;y	F,G;k	a8
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,76a;A(z),G;I$1,K,H;O(G)
A	m+0(FP),K
A	32(K),G;C	40(K),F;M	F,a7;M	E,a5;A	c,E;Q	a3;a5:C	76a,H;V	H,a6;C	E,72a;A	G,80a;A	H,G;A	E,H;A	K,E
C	l0+8(FP),K
A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	72a,E;C	76a,H;A	80a,G;a6:I	E,H,H;D	H,H;q	c,(G)(H);Q	a3;a7:A	c,E
C E,r0+16(FP)
g(f)
a8:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:W$1,K,K;A	R,H;ab:D	H,J;Z(G)(J),J;A	J,L;V	L,af;I$1,H,R;q	J,J;AI$31,J,ae;AI$6,L,ae;Q	ad;ac:I	L,L,L;A	J,R;ad:D	R,J;Z(G)(J),J;V	J,ae;I$1,R,J;AK$5,L,ac;A	J,R;ae:P$1,K;AH	aa;Q	ag;af:W	F,H,J;P$0,J;w	GT,J,c,K;A	F,H;Q	a4;ag:A	R,H;Q	af

TEXT ·Fn15657(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$8,H,F;D	F,F;C(G)(F),F;A$9141379,J;P	J,F;u	a1;M	F,a0;A$-1,E;Q	a2;a0:A$9141379,E;Q	b7;a1:A	c,E;a2:M	E,a4;I$44,H,H;D	H,H;C(G)(H),H;V	H,a3;A	c,E;A	c,F;Q	a6;a3:A	c,E;Q	a5;a4:A	c,E;a5:
C E,r0+16(FP)
g(f)
a6:I$36,H,J;D	J,J;C(G)(J),J;V	J,a7;A$1,J;Q	ao;a7:I$8,H,J;D	J,J;C(G)(J),J;A$8506380,L;P	L,J;u	a9;M	J,a8;A$-1,L;Q	aa;a8:A	J,L;A$8506380,R;Q	b4;a9:A	c,L;aa:V	L,ap;A$8483064,L;P	L,J;u	ac;M	J,ab;A$-1,L;Q	ad;ab:A	J,L;A$8483064,R;Q	b1;ac:A	c,L;ad:P$0,L;w	NE,F,H,F;A$8438028,L;P	L,J;u	af;M	J,ae;A$-1,J;Q	ag;ae:A$8438028,L;Q	ay;af:A	c,J;ag:V	J,ah;A$1,J;Q	ao;ah:I$12,H,J;D	J,J;C(G)(J),J;M	J,ai;A$1,J;Q	ao;ai:I$4,J,L;D	L,L;C(G)(L),L;P$3,L;u	aj;A$1,J;Q	ao;aj:I$24,J,L;D	L,L;C(G)(L),L;V	L,ak;A$1,J;Q	ao;ak:I$40,J,J;D	J,J;C(G)(J),J;A$8924402,L;P	L,J;u	am;M	J,al;A$-1,J;Q	an;al:A$8924402,L;Q	av;am:A	c,J;an:P$0,J;A$1,J;w	NE,E,J,E;ao:I$24,H,H;D	H,H;C(G)(H),H;M	H,a6;Q	ar;ap:A	c,E;aq:D	K,K;C	E,(G)(K);A	H,E;Q	a5;ar:M	E,as;A	c,E;Q	a5;as:M	F,at;A	c,E;Q	a5;at:A$1,E;A	F,H;Q	aq;au:I$1,J,J;I$1,L,L;av:D	J,R;Z(G)(R),R;A	·_consts+832(SB),U;I	U,R,R;D	R,R;Z(G)(R),R;D	L,Y;Z(G)(Y),Y;I	U,Y,U;D	U,U;Z(G)(U),U;W	U,R,R;M	R,aw;M	Y,au;Q	am;aw:A	R,J;Q	an;ax:I$1,J,J;I$1,L,L;ay:D	J,R;Z(G)(R),R;A	·_consts+832(SB),U;I	U,R,R;D	R,R;Z(G)(R),R;D	L,Y;Z(G)(Y),Y;I	U,Y,U;D	U,U;Z(G)(U),U;W	U,R,R;M	R,az;M	Y,ax;Q	af;az:A	R,J;Q	ag;b0:I$1,J,J;I$1,R,R;b1:D	J,U;Z(G)(U),U;A	·_consts+832(SB),Y;I	Y,U,U;D	U,U;Z(G)(U),U;D	R,S;Z(G)(S),S;I	Y,S,Y;D	Y,Y;Z(G)(Y),Y;W	Y,U,U;M	U,b2;M	S,b0;A	L,J;Q	ac;b2:A	L,J;A	U,L;Q	ad;b3:I$1,J,J;I$1,R,R;b4:D	J,U;Z(G)(U),U;A	·_consts+832(SB),Y;I	Y,U,U;D	U,U;Z(G)(U),U;D	R,S;Z(G)(S),S;I	Y,S,Y;D	Y,Y;Z(G)(Y),Y;W	Y,U,U;M	U,b5;M	S,b3;A	L,J;Q	a9;b5:A	L,J;A	U,L;Q	aa;b6:I$1,F,F;I$1,E,E;b7:D	F,J;Z(G)(J),J;A	·_consts+832(SB),L;I	L,J,J;D	J,J;Z(G)(J),J;D	E,R;Z(G)(R),R;I	L,R,L;D	L,L;Z(G)(L),L;W	L,J,J;M	J,b8;M	R,b6;Q	a1;b8:A	J,E;Q	a2

TEXT ·Fn15838(SB),$64-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;I$64,H,F;D	F,F;C(G)(F),F;V	F,a0;D	F,J;C(G)(J),J;P$0,J;AR	a0;I$8,F,F;D	F,F;C(G)(F),F;A	F,K;A$1000000,L;A$-1,R;A	c,U;Q	a2;a0:
g(f)
a1:I$4,F,F;A	R,Y;A	U,R;A	Y,U;a2:D	F,Y;C(G)(Y),Y;M	Y,a3;A$100000,S;A	R,Y;A	U,R;A	Y,U;Q	a8;a3:I$4,Y,S;D	S,S;C(G)(S),S;V	S,a5;AJ$1,R;AF	EQ,Y;A$100000,S;P	S,L;AF	GT,S;AL	Y,S,Y;P$0,Y;A$100000,S;w	NE,S,L,L;V	Y,a4;A	U,R;Q	a8;a4:A	R,Y;A	U,R;A	Y,U;Q	a8;a5:I$16,Y,Y;D	Y,Y;C(G)(Y),Y;AJ$1,R;AF	EQ,S;P	Y,L;AF	GT,X;AL	S,X,S;P$0,S;w	NE,Y,L,L;V	S,a6;A	U,R;Q	a7;a6:A	R,Y;A	U,R;A	Y,U;a7:A$100000,S;a8:I$1,R,R;P	R,J;k	a1;P	J,U;AE	a0
A	E,m+0(FP)
I	U<<2,K,F;D	F,F;C(G)(F),F;I$60,H,J;D	J,J;C	F,(G)(J);A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn15836(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;V	G,a0
g(f)

TEXT ·Fn1592(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;M	H,a0;A	c,J;Q	a2;a0:D	H,J;C(F)(J),J;M	J,a1;A	c,J;Q	a2;a1:D	J,J;C(F)(J),J;a2:
A	E,m+0(FP)
V	J,aa;I$4,J,L;D	L,L;C(F)(L),L;P$8,L;AQ	a8;I$8,K,R;D	R,R;Z(F)(R),R;P$1,R;k	a3;A$28094516,K;a3:
C	H,l0+8(FP)
D	K,R;A	L,U;s$31,U,U;A$1,Y;AY	U,Y,U;C(F)(R),R;A$408,Y;AN	Y,U;k	a7;C	J,68a;C	R,64a;P$1,L;u	a5;P$2,L;k	a8;A	J,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn1305(SB)
A	m+0(FP),E
C	40(E),G;M	G,ab;A	32(E),K
C	l0+8(FP),G
I$4,G,F;D	F,F;C(K)(F),F;M	F,a4;C	68a,J;Q	a5;a4:I$24,F,F;D	F,F;Z(K)(F),K;P$2,K;u	a6;C	68a,J;a5:A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn1784(SB)
A	m+0(FP),E
C	40(E),K;M	K,ab;A	32(E),F;C	68a,J;C	64a,R;Q	a7;a6:C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn1784(SB)
A	m+0(FP),E
C	40(E),K;M	K,ab;A	32(E),G;C	64a,F;I$16,F,J;D	J,J;C(G)(J),K;I$20,F,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn15385(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,ab;C	68a,H;A	E,K;A	G,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn15399(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,ab;A	32(G),F
C	l0+8(FP),H
Q	a8;a7:I$16,R,L;D	L,L;C(F)(L),G;I$20,R,K;A	J,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn15428(SB)
A	m+0(FP),F
C	40(F),J;M	J,ab;A	32(F),F
C	l0+8(FP),H
a8:I$4,H,H;D	H,H;C(F)(H),H;V	H,a9;I$8,H,H;D	H,H;C(F)(H),K;AJ$1,K;u	a9;I$1,K,K;C	K,(F)(H);a9:A	c,E
C E,r0+16(FP)
g(f)
aa:A$11,H;A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),G
C	40(G),G;V	G,ac;ab:A	c,E
C E,r0+16(FP)
g(f)
ac:A$-1,E
C E,r0+16(FP)
g(f)

TEXT ·Fn15943(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),F;W	F,G,F;A	32(E),J;P$65536,F;Aq	a0;W$32,G,G;C	G,80(E);V	K,a2
A	E,m+0(FP)
C	H,l0+8(FP)
Q	a5;a0:O Hp16(SB);a1:Ah$0;Q	a1;a2:A	c,H;a3:C	80(E),K;I$32,K,K;C	K,80(E);A	H,E
C E,r0+16(FP)
g(f)
a4:A	G,K;a5:I$12,K,G;D	G,G;C(J)(G),G;V	G,a7;C	K,68a;D	G,F;C(J)(F),F;W$6,F,L;P$2,L;AQ	a6;I$12,G,G;D	G,G;C	80(E),F;C	96(E),L;W	L,F,L;C(J)(G),G;P$65536,L;Aq	a8;W$32,F,F;C	F,80(E);M	G,am;Q	ak;a6:P$17,F;k	a7;P	G,H;u	aa;I$28,G,F;D	F,F;C(J)(F),L;AK$0,L,a7;I$12,G,G;D	G,G;C(J)(G),G;V	G,a7;AL$1,L,L;C	L,(J)(F);I$12,G,G;D	G,G;C	80(E),L;C	96(E),R;W	R,L,R;C(J)(G),G;P$65536,R;Aq	a9;W$32,L,L;C	L,80(E);V	G,ac;A	F,80a;Q	ae;a7:I$8,K,G;D	G,G;C(J)(G),G;M	G,a4;Q	a2;a8:O Hp16(SB);Q	aj;a9:O Hp16(SB);Q	ab;aa:A	K,H;Q	a3;ab:Q	ab;ac:A	c,G;ad:C	80(E),L;I$32,L,L;C	L,80(E);C(J)(F),L;AS$1,L,L;C	L,(J)(F);V	G,a7;A	G,H;Q	a3;ae:I$12,G,L;D	L,L;C(J)(L),L;V	L,ag;C	G,64a;D	L,R;C(J)(R),R;W$6,R,U;P$2,U;Ad	af;P$17,R;k	ag;P	L,H;u	ad;I$28,L,R;D	R,R;C(J)(R),U;AK$0,U,ag;I$12,L,L;D	L,L;C(J)(L),L;V	L,ag;A	R,72a;AL$1,U,G;C	G,(J)(R);I$12,L,G;D	G,G;C(J)(G),K;A E,8a;T(H,K),16a;O ·Fn15943(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	72a,J;C(F)(J),L;AS$1,L,L;C	L,(F)(J);M	E,ah;A	G,E
C	l0+8(FP),H
C	68a,K;C	64a,G;A	F,J;A	80a,F;Q	ag;af:I$12,L,G;D	G,G;C(J)(G),K;A E,8a;T(H,K),16a;O ·Fn15943(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;M	E,ai;A	G,E
C	l0+8(FP),H
C	68a,K;C	64a,G;A	F,J;A	80a,F;ag:I$8,G,G;D	G,G;C(J)(G),G;M	G,ae;Q	ac;ah:
C	l0+8(FP),H
C	68a,K;A	F,J;A	E,G
A	m+0(FP),E
A	80a,F;Q	ad;ai:
C	l0+8(FP),H
C	68a,K;A	F,J;A	E,G
A	m+0(FP),E
A	80a,F;Q	ad;aj:Q	aj;ak:A	c,G;al:C	80(E),F;I$32,F,F;C	F,80(E);V	G,a7;A	G,H;Q	a3;am:I$12,G,F;D	F,F;C(J)(F),F;V	F,ao;C	G,60a;D	F,L;C(J)(L),L;W$6,L,R;P$2,R;Ad	an;P$17,L;k	ao;P	F,H;u	al;I$28,F,L;D	L,L;C(J)(L),R;AK$0,R,ao;I$12,F,F;D	F,F;C(J)(F),F;V	F,ao;A	L,80a;AL$1,R,G;C	G,(J)(L);I$12,F,G;D	G,G;C(J)(G),K;A E,8a;T(H,K),16a;O ·Fn15943(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	80a,J;C(F)(J),L;AS$1,L,L;C	L,(F)(J);M	E,ap;A	G,E
C	l0+8(FP),H
C	68a,K;C	60a,G;A	F,J;Q	ao;an:I$12,F,G;D	G,G;C(J)(G),K;A E,8a;T(H,K),16a;O ·Fn15943(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;M	E,aq;A	G,E
C	l0+8(FP),H
C	68a,K;C	60a,G;A	F,J;ao:I$8,G,G;D	G,G;C(J)(G),G;M	G,am;Q	ak;ap:
C	l0+8(FP),H
C	68a,K;A	F,J;A	E,G
A	m+0(FP),E
Q	al;aq:
C	l0+8(FP),H
C	68a,K;A	F,J;A	E,G
A	m+0(FP),E
Q	al

TEXT ·Fn16289(SB),$96-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C	80(E),L;C	96(E),R;W	R,L,R;A	32(E),U;P$65536,R;AW	a0;O Hp16(SB);Q	ac;a0:W$32,L,L;C	L,80(E);M	H,a1;A$-1,H;Q	a5;a1:D	H,L;C(U)(L),L;V	L,a2;A$-1,H;Q	a5;a2:
A	E,m+0(FP)
I$128,H,L;D	L,L;C(U)(L),L;V	L,a3;I$136,H,L;D	L,L;C(U)(L),L;M	L,a3;I$56,H,L;D	L,L;C(U)(L),L;AA	56(E),(R,U);y	U,L;AE	ab;I	L<<4,R,L;AA(L),(L,z);A	Ty2(SB),R;y	R,L;k	aa
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	J,l4+24(FP)
A(z),K;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a7;AK$31,E,a9;V	E,a6;A	K,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),J
a3:A$16385,L;P	L,F;AT	a4;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a7;A$9129733,H;A$33,K;A$8581123,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a7;A$20,H;A$334,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;M	L,a7;A	J,K;A$-1,E;Q	a9;a4:A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn16661(SB);C 40a,E
A	m+0(FP),L
C	40(L),R;M	R,a7;A	E,H;A	L,E;a5:A	E,K;A	H,E;Q	a9;a6:A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a7;A$9129733,H;A$27,K;A$8581123,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a7;A$20,H;A$229,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;V	L,a8;a7:A	c,E
C E,r0+32(FP)
g(f)
a8:A	J,K;A$-1,E;a9:C	80(K),H;I$32,H,H;C	H,80(K)
C E,r0+32(FP)
g(f)
aa:A	L,E;A	R,H;A	Ty3(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:Q	ac

TEXT ·Fn16345(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;W$16,J,L;C	L,80(E);I$4,H,L;D	L,L;C(F)(L),L;W$4,J,R;D	R,R;C	c,(F)(R);I$980,L,U;D	U,U;C(F)(U),U;V	U,a0;I$976,L,Y;D	Y,Y;C(F)(Y),Y;Q	ac;a0:A	c,K;a1:
A	E,m+0(FP)
C	J,84a;A	R,96a;M	K,a2;A	c,H;Q	a8;a2:
C	H,l0+8(FP)
C	K,92a;D	L,J;C(F)(J),H;I$8,K,J;D	J,J;C(F)(J),K;I$672,L,J;D	J,J;C(F)(J),G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18620(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a9;M	E,a3;A	F,E;A	c,H;Q	a8;a3:C	E,88a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn18609(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a9;P$0,E;AH	a4;A	K,E;A	96a,G;Q	a7;a4:A	32(K),G;C	92a,F;I$4,F,F;D	F,F;C(G)(F),G;A	K,E;C	88a,H;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18089(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a9;P$0,E;AH	a5;A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a9;A$9134262,H;A$5449,K;A$8687417,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a9
C	l0+8(FP),H
A$80,K;A$524294,G;A	c,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),E
C	40(E),L;M	L,a9;A	96a,G;Q	a7;a5:C	84a,F;W$4,F,K;A	G,E;C	88a,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn18614(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a9;P$0,E;AR	a6;A	G,E;A	96a,G;Q	a7;a6:A	32(G),K;A	96a,F;C(K)(F),H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn18570(SB)
A	m+0(FP),E
C	40(E),K;M	K,a9;A	32(E),K;A	96a,G;C	c,(K)(G);a7:C	88a,H;a8:A E,8a;C H,16a;O ·gcasmFwdFn18622(SB)
A	m+0(FP),K
C	40(K),G;V	G,aa;a9:A	c,E
C E,r0+16(FP)
g(f)
aa:A	32(K),H;A	96a,G;C(H)(G),E;C	84a,H;C	H,80(K)
C E,r0+16(FP)
g(f)
ab:W$1,U,U;I$40,Y,Y;ac:I$16,Y,S;D	S,S;AB(F)(S),S;P	S,K;u	ad;P$1,U;k	ab;A	c,K;Q	a1;ad:A	Y,K;Q	a1

TEXT ·Fn16582(SB),$176-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),l;C	80(E),v;C	v,152a;W$144,v,r;C	r,80(E);I$1896,H,r;D	r,r;C(l)(r),r;I$784,r,r;D	r,r;Z(l)(r),l;AI$0,l,a3
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn16317(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a4;V	E,a1;C	152a,J;W$128,J,K;C	K,156a;W$132,J,F;A	G,E
C	l0+8(FP),H
A$128,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn16497(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a4;M	E,a0;A	J,G;Q	a1;a0:A	32(J),l;C	152a,v;W$132,v,v;D	v,v;A	v,160a;C(l)(v),l;A	J,E
C	l0+8(FP),H
A$8510597,K;A$22,G;C	156a,F;A	l,J;A	c,L;A	c,R;A	c,U;A	c,Y
C	l2+16(FP),S
C	l3+20(FP),X
C	l1+12(FP),d
A$48,j;A$1,n;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;T(R,U),40a;T(Y,S),48a;T(X,d),56a;T(j,n),64a;O ·gcasmFwdFn16580(SB);C 72a,E
A	m+0(FP),l
C	40(l),v;M	v,a4;M	E,a2;A	l,G;a1:A	c,E;Q	a8;a2:A	32(l),G;A	160a,F;C(G)(F),K;A	l,E;C	156a,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn18832(SB)
A	m+0(FP),G
C	40(G),F;M	F,a4;A	32(G),H;Q	a7;a3:I$260,H,l;I$228,H,U;A$32,J;A	c,L;A	c,R;A	J,Y;A	G,S;A	F,X;A	K,d;A$48,j;A$1,n;A$8510606,K;A$13,G;A	l,F;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;T(R,U),40a;T(Y,S),48a;T(X,d),56a;T(j,n),64a;O ·gcasmFwdFn16580(SB);C 72a,E
A	m+0(FP),l
C	40(l),v;V	v,a5;a4:A	c,E
C E,r0+32(FP)
g(f)
a5:M	E,a6;A	l,G;A	c,E;Q	a8;a6:A	32(l),H;A	l,G;a7:
C	l4+24(FP),K
D	K,K;A$48,F;C	F,(H)(K);A$1,E;a8:C	152a,H;C	H,80(G)
C E,r0+32(FP)
g(f)

TEXT ·Fn16682(SB),$112-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),L;D	J,J;C	c,(L)(J);I$12,G,J;D	J,J;I$2492,H,R;D	R,R;D	F,F;C(L)(J),J;C	J,100a;C(L)(R),J;C	J,96a;A	K,H;A	F,K;A$1,G;A E,8a;C H,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;V	E,a3;A	32(F),J
C	l2+16(FP),L
I$4,L,L;D	L,L;D(J)(L),K;A	F,E
C	l1+12(FP),H
A$2,G;A E,8a;C H,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;V	E,a3;A	32(F),J
C	l0+8(FP),L
I$32,L,L;D	L,L;AB(J)(L),K;A	F,E
C	l1+12(FP),H
A$2,G;A E,8a;C H,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;V	E,a3
C	l0+8(FP),J
I$2454,J,K;A	F,E
C	l1+12(FP),H
A$6,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18872(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;V	E,a3;A	F,E
C	l1+12(FP),H
A$2,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18859(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a4;M	E,a0;A	G,F;Q	a3;a0:A	32(G),F
C	l0+8(FP),J
I$2484,J,L;D	L,L;C(F)(L),K;V	K,a1;A	G,E
C	l1+12(FP),H
A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18855(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;V	E,a3;A	F,G
C	l0+8(FP),J
a1:C	100a,F;I$1024,F,L;C	96a,R;P$0,R;w	NE,L,F,K;M	K,a2;A$1,E;Q	a6;a2:A	G,E
C	l1+12(FP),H
C	l4+24(FP),G
A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18856(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;V	E,a3;A$1,E;Q	a6;a3:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9128932,H;A$663,K;A$8677778,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4
C	l0+8(FP),H
A$80,K;A$786691,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn16699(SB)
A	m+0(FP),F
C	40(F),F;V	F,a5;a4:A	c,E
C E,r0+32(FP)
g(f)
a5:A	c,E;a6:
C E,r0+32(FP)
g(f)

TEXT ·Fn16811(SB),$112-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),F;I$2244,H,J;D	J,J;C(F)(J),L;V	L,a9
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	J,96a;P$128,G;k	a0;I$60,H,L;D	L,L;C(F)(L),L;M	L,a0;I$2284,H,L;D	L,L;C(F)(L),L;V	L,a0;I$2436,H,L;D	L,L;C(F)(L),F;M	F,a0;A E,8a;T(H,K),16a;O ·gcasmFwdFn16749(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;P$2,E;AT	a8;A	G,E
C	l1+12(FP),K
a0:A	K,H;A$44,K;A$2,G;A E,8a;C H,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),J;M	J,a6;V	E,a4;A	F,E
C	l1+12(FP),H
A$2,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18859(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;M	E,a1;A	G,F;Q	a4;a1:A	32(G),J
C	l0+8(FP),L
I$2240,L,L;D	L,L;C(J)(L),K;A	96a,L;C(J)(L),J;A	G,E
C	l1+12(FP),H
A	J,G;A$2,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18873(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a6;M	E,a2;A	J,F;Q	a4;a2:A	J,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn18860(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;V	E,a3;A	32(K),F;A$1,E;Q	a5;a3:A	K,F;a4:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a6;A$9121362,H;A$969,K;A$8957447,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a6
C	l0+8(FP),H
A$80,K;A$786691,G;A	c,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),E
C	40(E),L;M	L,a6;A	32(E),F;A	E,K;A	c,E;a5:C	E,92a
C	l0+8(FP),J
I$2240,J,J;D	J,J;A	J,96a;C(F)(J),H;A	K,E;A$9121362,K;A$975,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;V	J,a7;a6:A	c,E
C E,r0+32(FP)
g(f)
a7:A	32(F),H;A	96a,K;A	c,(H)(K);C	92a,E;a8:
C E,r0+32(FP)
g(f)
a9:A$2,E
C E,r0+32(FP)
g(f)

TEXT ·Fn16817(SB),$80-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),G;I$8,K,F;D	F,F;C(G)(F),J;P$1,J;k	a2;D	K,K;C(G)(K),J;D	J,L;Z(G)(L),L;C	c,(G)(F);A	L,F;I$1,J,J;C	J,(G)(K);W$1,F,K;s$255,K,K;P$4,K;AE	a1;I$2252,H,K;D	K,K;Z(G)(K),K;P	F,K;u	a0;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a3;A$9121362,H;A$1667,K;A$8762574,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3
C	l0+8(FP),H
A$47,K;A$232,G;A	c,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;M	L,a3;A	c,E
C E,r0+32(FP)
g(f)
a0:I$1896,H,H;D	H,H;C(G)(H),H;I$768,H,H;D	H,H;q	L,(G)(H);A$1,E
C E,r0+32(FP)
g(f)
a1:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a3;A$9121362,H;A$1655,K;A$8762574,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3
C	l0+8(FP),H
A$47,K;A$232,G;A	c,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;M	L,a3;A	c,E
C E,r0+32(FP)
g(f)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a3;A$9121362,H;A$1648,K;A$8762574,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3
C	l0+8(FP),H
A$50,K;A$110,G;A	c,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;V	L,a4;a3:A	c,E
C E,r0+32(FP)
g(f)
a4:A	c,E
C E,r0+32(FP)
g(f)

TEXT ·Fn16821(SB),$80-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
q(E),Af;P$16384,G;u	a7
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;I$2096,H,L;D	L,L;C(F)(L),L;P$1,L;k	a4;I$12,H,L;D	L,L;C(F)(L),L;I$116,L,R;D	R,R;C(F)(R),R;I$40,R,R;D	R,R;Z(F)(R),R;AK$3,R,a1;D	L,L;C(F)(L),L;P$772,L;AF	GE,R;P$65536,L;AF	NE,L;AN	L,R;k	a0;I$8,K,K;D	K,K;C(F)(K),K;M	K,a3;Q	a2;a0:A	K,G;A	J,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn16922(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;M	F,a5;Q	a8;a1:I$8,K,K;D	K,K;C(F)(K),K;M	K,a3;a2:I$2108,H,H;D	H,H;A$1,E;C	E,(F)(H)
C E,r0+32(FP)
g(f)
a3:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a5;A$9121362,H;A$1797,K;A$8461612,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a5
C	l0+8(FP),H
A$50,K;A$110,G;A	c,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;M	L,a5;A	c,E
C E,r0+32(FP)
g(f)
a4:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a5;A$9121362,H;A$1793,K;A$8461612,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a5
C	l0+8(FP),H
A$110,K;A	K,G;A	c,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),L;V	L,a6;a5:A	c,E
C E,r0+32(FP)
g(f)
a6:A	c,E
C E,r0+32(FP)
g(f)
a7:A$1,E;a8:
C E,r0+32(FP)
g(f)

TEXT ·Fn16874(SB),$112-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C	80(E),J;C	96(E),L;W	L,J,L;P$65536,L;AW	a0;O Hp16(SB);Q	ab;a0:A	32(E),L;W$16,J,R;C	R,80(E);I$904,H,R;D	R,R;C(L)(R),U;C	c,(L)(R);M	U,a1;A$2,G;Q	a8;a1:I$4,H,U;D	U,U;C(L)(U),U;I$436,U,Y;D	Y,Y;C(L)(Y),Y;M	Y,a2;A$2,G;Q	a8;a2:I$32,H,S;D	S,S;I$440,U,U;D	U,U;AA	56(E),(X,d);C(L)(S),S;C(L)(U),F;y	d,Y;AE	aa;I	Y<<4,X,L;AA(L),(L,z);A	Ty6(SB),U;y	U,L;k	a9
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	J,92a;A	R,96a;A(z),L;W$4,J,K;W$8,J,G;A	S,H;O(L)
A	m+0(FP),J
C	40(J),L;M	L,a6;V	E,a3;A	J,E;C	92a,J;A$2,G;Q	a8;a3:A	J,E
C	l1+12(FP),H
A$13172,K;A$2,G;A E,8a;C H,16a;A K,24a;C G,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),F
C	40(F),J;M	J,a6;V	E,a5;A	32(F),J;C	92a,L;W$4,L,R;D	R,R;C(J)(R),K;W$8,L,L;D	L,L;C(J)(L),G;A	F,E
C	l1+12(FP),H
A$2,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18873(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a6;V	E,a4;A	32(J),H;A	96a,K;A$1,G;C	G,(H)(K);A	J,E;C	92a,J;Q	a8;a4:A	J,F;a5:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a6;A$9123752,H;A$1821,K;A$8861570,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a6
C	l0+8(FP),H
A$80,K;A$786691,G;A	c,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn16899(SB)
A	m+0(FP),L
C	40(L),R;V	R,a7;a6:A	c,E
C E,r0+32(FP)
g(f)
a7:A	L,E;C	92a,J;A	c,G;a8:C	J,80(E);A	G,E
C E,r0+32(FP)
g(f)
a9:A	L,E;A	U,H;A	Ty3(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:Ah$0;Q	ab

TEXT ·Fn16965(SB),$96-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),L;C	80(E),R;C	R,68a;W$96,R,U;C	U,80(E);W$4,R,U;D	U,U;A	U,80a;C	G,(L)(U);W$84,R,G;D	G,G;A$254,Y;C	Y,(L)(G);M	K,a2;C	c,(L)(U);A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn16317(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a7;M	E,a0;A	c,E;Q	aa;a0:C	68a,J;W$80,J,K;C	K,76a;W$4,J,F;A	G,E
C	l0+8(FP),H
A$64,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn16497(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a7;M	E,a1;A	J,G;A	c,E;Q	aa;a1:A	J,E
C	l0+8(FP),H
C	76a,K;a2:C	K,72a;A E,8a;C H,16a;O ·gcasmFwdFn16314(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;M	E,a3;A	K,G;A	c,E;Q	aa;a3:A	32(K),F;A	80a,J;C(F)(J),J;C	68a,L;W$81,L,R;D	R,R;q	J,(F)(R);W$84,L,F;A	K,E
C	l0+8(FP),H
A	F,K;A$4,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn16316(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;M	E,a4;A	F,G;A	c,E;Q	aa;a4:A	32(F),J;A	80a,L;C(J)(L),G;A	F,E
C	l0+8(FP),H
C	72a,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn16316(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;M	E,a5;A	F,G;A	c,E;Q	aa;a5:
C	l3+20(FP),E
V	E,a9
C	l0+8(FP),H
A	E,K
C	l4+24(FP),G
A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn16316(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;M	E,a6;A	F,G;A	c,E;Q	aa;a6:A	32(F),J
C	l0+8(FP),H
I$172,H,L;D	L,L;C(J)(L),L;I$4,L,L;D	L,L;C(J)(L),K;I$600,H,L;D	L,L;C(J)(L),J;I$4,J,G;A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn16316(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,a8;a7:A	c,E
C E,r0+32(FP)
g(f)
a8:M	E,a9;A	F,G;A	c,E;Q	aa;a9:A	F,G;A$1,E;aa:C	68a,H;C	H,80(G)
C E,r0+32(FP)
g(f)

TEXT ·Fn17150(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;W$16,F,J;C	J,80(E);W$4,F,J;D	J,J;C	c,(G)(J);D	H,L;C	c,(G)(L);W$8,F,R;D	R,R;C	c,(G)(R);M	K,a0;A$1,H;Q	a8;a0:
A	E,m+0(FP)
C	K,l1+12(FP)
C	F,72a;A	J,96a;A	L,88a;A	R,80a;A	K,H;A$9420218,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18072(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;V	E,a1;A	G,E;C	72a,F;A$1,H;Q	a8;a1:C	72a,F;W$4,F,H;A	G,E
C	l1+12(FP),K
A E,8a;T(H,K),16a;O ·gcasmFwdFn17147(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;A	32(G),F;A	96a,J;C(F)(J),H;C	H,76a;M	E,a2;A	c,K;Q	a5;a2:C	72a,F;W$8,F,F;A	G,E;A$24126696,K;A	F,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17060(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a6;A	32(F),J;A	80a,L;C(J)(L),G;M	E,a3;A	G,K;A	F,G;Q	a5;a3:A	F,E;A$911,H;A$16,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17142(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a6;A	32(F),K;A	88a,G;C	E,(K)(G);M	E,a4;A	80a,J;C(K)(J),K;A	F,G;Q	a5;a4:A	80a,J;C	c,(K)(J);A	F,G;A	c,K;a5:A	G,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn17052(SB)
A	m+0(FP),E
C	40(E),K;M	K,a6;C	76a,H;A$24126696,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn17094(SB)
A	m+0(FP),G
C	40(G),F;V	F,a7;a6:A	c,E
C E,r0+16(FP)
g(f)
a7:A	32(G),H;A	88a,K;C(H)(K),H;P$0,H;AF	NE,H;A	G,E;C	72a,F;a8:C	F,80(E);A	H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn17265(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;A$8,H;A$9126314,K;A$111,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a5;M	E,a0;A	c,E;Q	a3;a0:C	E,76a;A	F,E;A$16,H;A$9124351,K;A$35,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a5;A	32(F),J;V	E,a1;I$12,E,L;D	L,L
C	l1+12(FP),R
C	R,(J)(L);a1:C	76a,H;D	H,L;C	E,(J)(L);M	E,a2;A	F,E;A$9126314,K;A$116,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;M	F,a5;A	c,E
C E,r0+16(FP)
g(f)
a2:A	L,80a;A	F,E;A$16,H;A$9126314,K;A$119,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a5;A	32(F),K;C	76a,G;I$4,G,J;D	J,J;C	E,(K)(J);A	80a,J;C(K)(J),H;V	E,a4;I$8,H,F;D	F,F;A(K)(F),F;I$8,E,J;D	J,J;A	F,(K)(J);D	H,H;A(K)(H),H;D	E,F;A	H,(K)(F)
C	l0+8(FP),H
I$36,H,F;D	F,F;A$-1,J;C	J,(K)(F);I$20,H,F;D	F,F;A$4294967297,J;A	J,(K)(F);I$40,H,F;D	F,F;C	G,(K)(F);I$28,H,H;D	H,H;C(K)(H),G;AL$4096,G,G;C	G,(K)(H);A$1,E;a3:
C E,r0+16(FP)
g(f)
a4:A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn17401(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;C	76a,H;A$9126314,K;A$121,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;V	F,a6;a5:A	c,E
C E,r0+16(FP)
g(f)
a6:A	c,E
C E,r0+16(FP)
g(f)

TEXT ·Fn17272(SB),$80-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
q(E),Af;M	K,a0;A	c,E;Q	a6;a0:P$0,G;AH	a1;A	c,E;Q	a6;a1:
A	E,m+0(FP)
A	32(E),F;I$28,H,J;D	J,J;A	J,64a;C(F)(J),L;s$-2049,L,L;C	L,(F)(J);A	·_consts+304(SB),J;C	c,(F)(J);I$36,H,J;D	J,J;C(F)(J),H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn14034(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a8;A	32(F),H;A	64a,K;C(H)(K),G;s$-16,G,G;C	G,(H)(K);I$1,E,F;P$1,F;AQ	a7;A	·_consts+304(SB),F;C(H)(F),F;W$6,F,J;P$21,J;AH	a2;P$1,J;Ad	a3;P$20,J;AW	a3;Q	a4;a2:P$53,F;u	a3;P$65,F;k	a4;a3:A$9,F;AL	F,G,G;C	G,(H)(K)
C E,r0+24(FP)
g(f)
a4:V	E,a5;A$-1,E;Q	a6;a5:AL$2048,G,G;C	G,(H)(K);A	c,E;a6:
C E,r0+24(FP)
g(f)
a7:
C E,r0+24(FP)
g(f)
a8:A	c,E
C E,r0+24(FP)
g(f)

TEXT ·Fn17359(SB),$112-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
q(E),Af;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn17286(SB)
A	m+0(FP),E
C	40(E),K;M	K,ae
C	l4+24(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn17288(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,ae;M	E,a0;A	32(K),H;A	c,E;Q	aa;a0:C	E,100a
C	l2+16(FP),G
C	l1+12(FP),J
P	J,G;k	a1;A	E,H
C	l4+24(FP),G
A	K,E;A	J,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17391(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ae;M	E,a3;A	32(F),H;A	c,E;Q	aa;a1:A	E,H
C	l4+24(FP),F
A	K,E;A	J,K;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17381(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,ae;M	E,a2;A	32(J),H;A	c,E;Q	aa;a2:A	J,F;a3:
C	l3+20(FP),L
C	l0+8(FP),K
P	K,L;k	a4;A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,ae;A$9132309,H;A$22,K;A$9000425,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,ae;A$3,H;A$524550,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;M	L,ae;A	32(J),H;Q	a9;a4:A	F,E;A	c,H;C	100a,G;A	L,F
C	l4+24(FP),J
A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn17297(SB);C 40a,E
A	m+0(FP),L
C	40(L),R;M	R,ae;A	32(L),F;M	E,a5;A	F,H;Q	a9;a5:
C	l0+8(FP),K
I$12,K,J;D	J,J;C(F)(J),J;M	J,a6;A	F,H;A$1,E;Q	aa;a6:
C	l3+20(FP),G
I$12,G,J;D	J,J;C(F)(J),F;V	F,a7;A	L,E;A	K,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17351(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ae;A	32(F),H;Q	a8;a7:A	L,E;A	K,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17348(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ae;A	32(F),H;a8:V	E,a9;A$1,E;Q	aa;a9:A	c,E;aa:
C	l4+24(FP),K
V	K,af;I$36,K,G;D	G,G;C(H)(G),F;M	F,ad;I$24,K,G;D	G,G;C(H)(G),F;W$1,F,F;C	F,(H)(G);I$32,K,G;D	G,G;C(H)(G),J;I$20,K,L;D	L,L;C(H)(L),L;I	F<<2,L,F;D	F,F;C(H)(F),F;P	J,F;AE	ag;I$12,K,L;D	L,L;C(H)(L),R;I	F,R,U;W	J,U,U;C	U,(H)(L);W$1,R,L;s$15,L,L;W	F,J,R;AI$0,R,ac;W$1,R,R;V	L,ab;W$1,L,L;Q	ac;ab:I$4,K,U;D	U,U;C(H)(U),Y;I$320,Y,Y;D	Y,Y;C(H)(Y),Y;C	Y,(H)(U);A$15,L;ac:I$1,F,U;P	U,J;k	ai;Q	ag;ad:W$1,F,K;C	K,(H)(G);Q	af;ae:A	c,E
C E,r0+32(FP)
g(f)
af:
C E,r0+32(FP)
g(f)
ag:I$40,K,K;D	K,K;C	c,(H)(K);C	F,(H)(G);Q	af;ah:W$2,R,R;A	J,L;ai:M	L,aj;I$4,K,J;D	J,J;C(H)(J),L;I$320,L,L;D	L,L;C(H)(L),L;C	L,(H)(J);A$15,J;Q	ak;aj:W$1,L,J;ak:V	J,al;W$1,J,J;Q	am;al:I$4,K,L;D	L,L;C(H)(L),U;I$320,U,U;D	U,U;C(H)(U),U;C	U,(H)(L);A$15,J;am:P$2,R;k	ah;Q	ag

TEXT ·Fn17385(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;P	H,K;u	a1;I$12,K,F;D	F,F;C(G)(F),F;I$12,H,J;D	J,J;C	F,(G)(J);I$4,K,F;D	F,F;A	F,64a;C(G)(F),G;I$1,G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn17313(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a5;V	E,a0;A	32(G),H;A	64a,K;C(H)(K),K
C	l0+8(FP),G
I$4,G,F;D	F,F;C	K,(H)(F);Q	a2;a0:A	c,E
C E,r0+16(FP)
g(f)
a1:I$4,K,F;D	F,F;A	F,64a;C(G)(F),G;I$1,G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn17313(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a5;V	E,a4;A	32(G),H;A	64a,G;C(H)(G),K
C	l0+8(FP),G
a2:D	G,F;C(H)(F),F;P$0,K;AR	a3
C	l1+12(FP),K
D	K,J;C(H)(J),J;A	c,E;A	c,L;Q	a8;a3:A	c,E;Q	a6;a4:A	c,E
C E,r0+16(FP)
g(f)
a5:A	c,E
C E,r0+16(FP)
g(f)
a6:D	F,K;C	E,(H)(K);I$4,G,K;D	K,K;C(H)(K),G;I	G,E,G;C	G,(H)(K);A$1,E
C E,r0+16(FP)
g(f)
a7:I$4,J,J;A	R,E;a8:D	J,R;C(H)(R),R;D	F,U;AL	R<<1,E,Y;C	Y,(H)(U);I$4,F,F;AD$31,R,$1,R;I$1,L,L;I$4,K,U;D	U,U;C(H)(U),U;P	L,U;AH	a7;A	R,E;Q	a6

TEXT ·Fn17575(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;A E,8a;O ·gcasmFwdFn19435(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a8;V	E,a0;A	32(H),F;I$24,E,J;D	J,J;A$11099,L;C	L,(F)(J);a0:V	E,a1;C	E,72a;A	H,E;A$12,H;A$9128498,K;A$193,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a8;M	E,a2;C	72a,E;A	F,H;a1:A	E,K;A	H,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn19439(SB)
A	m+0(FP),E
C	40(E),K;M	K,a8;A	c,H;Q	a7;a2:C	E,76a;A	F,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,64a;I$1,E,H;C	H,68a
A	m+0(FP),E
A$9128498,K;A$196,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),K
C	40(K),G;M	G,a8;A	32(K),F;C	76a,J;D	J,L;A	L,88a;C	E,(F)(L);V	E,a6;C	64a,R;AJ$1,R;u	a3;A	F,96a;A	E,H;C	68a,G;A	K,E
C	l1+12(FP),K
A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),K
A	96a,F;C	76a,J;a3:I$8,J,G;D	G,G;C	72a,L;C	L,(F)(G);I$4,J,G;D	G,G;C	c,(F)(G)
C	l0+8(FP),G
I$8,G,G;D	G,G;A	G,80a;C(F)(G),H;A	K,E;A	J,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18714(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a8;V	E,a4;A	G,K;Q	a6;a4:A	32(G),K;A	80a,F;C(K)(F),F;I$56,F,F;D	F,F;C(K)(F),K;P$0,K;AH	a5;C	76a,E;Q	aa;a5:A	G,K;a6:A	K,E;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn19439(SB)
A	m+0(FP),E
C	40(E),K;M	K,a8;A	32(E),F;A	88a,J;C(F)(J),H;A$9128498,K;A$211,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a8;C	76a,H;a7:A$9128498,K;A$212,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;V	F,a9;a8:A	c,E
C E,r0+16(FP)
g(f)
a9:A	c,E;aa:
C E,r0+16(FP)
g(f)

TEXT ·Fn17726(SB),$80-12
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),J;W	J,F,J;A	32(E),L;P$65536,J;AW	a0;O Hp16(SB);Q	aa;a0:W$32,F,F;C	F,80(E);V	H,a5;I$28,H,F;D	F,F;C(L)(F),J;W$1,J,R;C	R,(L)(F);P$1,J;AH	a5
A	E,m+0(FP)
C	H,l0+8(FP)
D	H,F;C(L)(F),F;V	F,a1;I$12,F,F;D	F,F;C(L)(F),F;V	F,a1;AA	56(E),(G,J);y	J,F;AE	a9;I	F<<4,G,G;AA(G),(G,z);A	Ty8(SB),F;y	F,G;k	a8;A(z),K;O(K)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),L
C	l0+8(FP),H
a1:I$8,H,F;D	F,F;A	F,64a;C(L)(F),J;V	J,a2;D	J,J;C(L)(J),J;I$184,J,J;D	J,J;C(L)(J),J;V	J,a2;AA	56(E),(G,L);y	L,J;AE	a7;I	J<<4,G,G;AA(G),(G,z);A	Ty8(SB),J;y	J,G;k	a6;A(z),K;O(K)
A	m+0(FP),E
C	40(E),K;M	K,a3
C	l0+8(FP),H
a2:I$36,H,G;A	H,K;A$8,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18789(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),K;A	64a,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn17755(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K
C	l0+8(FP),G
I$12,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn17756(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K
C	l0+8(FP),G
I$16,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn17305(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),F
C	l0+8(FP),J
I$48,J,J;D	J,J;C(F)(J),H;A$9118823,K;A$94,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3
C	l0+8(FP),H
A$56,K;A$9118823,G;A$96,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),J
C	40(J),L;V	L,a4;a3:
g(f)
a4:A	J,E;a5:C	80(E),H;I$32,H,H;C	H,80(E)
g(f)
a6:A	G,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn17923(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	G,60a;W$16,G,G;C	G,80(E);A$28160892,H;A$11285,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn19032(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a5
C	l0+8(FP),H
AI$31,H,a0;C	60a,J;A	c,H;Q	a9;a0:M	E,a1;C	60a,J;A	c,H;Q	a9;a1:A	32(G),F;A	·_consts+848(SB),J;C(F)(J),J;M	J,a2;C	60a,J;A	c,H;Q	a9;a2:C	60a,J;W$8,J,L;D	L,L;C	H,(F)(L);A	·_consts+856(SB),R;C(F)(R),R;D	R,R;C(F)(R),R;P$1,R;k	a3;A	L,64a;A	·_consts+864(SB),L;C(F)(L),H;W$8,J,K;A	G,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn18716(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a5;A	32(G),F;M	E,a8
C	l0+8(FP),H
C	60a,J;A	64a,L;a3:s$8388607,H,R;C	R,(F)(L);A	·_consts+856(SB),L;C(F)(L),L;D	L,L;C(F)(L),L;P$1,L;u	a4;A	c,H;Q	a9;a4:A	·_consts+864(SB),L;C(F)(L),H;W$8,J,K;A	G,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn18716(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a6;a5:A	c,E
C E,r0+16(FP)
g(f)
a6:M	E,a7;C	60a,J;A	c,H;Q	a9;a7:A	32(G),F;a8:I$4,E,H;D	H,H;C(F)(H),H;C	60a,J;a9:C	J,80(G);A	H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn17980(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),J;W	J,F,J;P$65536,J;AW	a0;O Hp16(SB);Q	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),J;W$32,F,F;C	F,80(E);I$16,H,F;D	F,F;C(J)(F),L;V	L,a2;I$4,H,R;D	R,R;C(J)(R),R;V	R,a1;I$68,R,R;D	R,R;C(J)(R),R;V	R,a1;AA	56(E),(G,J);y	J,R;AE	a8;I	R<<4,G,G;AA(G),(G,z);A	Ty8(SB),J;y	J,G;k	a7
C	K,l1+12(FP)
A	F,80a;A(z),K;A	L,H;O(K)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),J
C	l0+8(FP),H
C	l1+12(FP),K
A	80a,F;a1:C	c,(J)(F);I$8,H,F;D	F,F;C(J)(F),L;AL$2,L,L;C	L,(J)(F);a2:V	K,a3;I$4,H,F;D	F,F;C	c,(J)(F);a3:I$20,H,F;D	F,F;C(J)(F),L;V	L,a6;I$16,L,R;D	R,R;C(J)(R),R;M	R,a6;I$40,L,R;D	R,R;C(J)(R),U;W$1,U,Y;C	Y,(J)(R);P$1,U;AH	a6;A	F,80a;C	L,76a;I$28,L,F;D	F,F;C(J)(F),H;A$9121063,K;A$1011,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;A	32(E),K;C	76a,G;I$36,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18963(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;C	76a,H;A$9121063,K;A$1014,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;V	J,a5;a4:
g(f)
a5:A	32(F),J;A	F,E
C	l0+8(FP),H
A	80a,F;a6:D	H,H;C	c,(J)(H);C	c,(J)(F);C	80(E),H;I$32,H,H;C	H,80(E)
g(f)
a7:A	G,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn1799(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),J;W	J,F,J;P$65536,J;Aq	a0;A	32(E),J;W$32,F,F;C	F,80(E);I$72,H,F;D	F,F;C(J)(F),L;V	L,a2;I$24,L,L;D	L,L;C(J)(L),L;V	L,a2;I$12,K,L;D	L,L;C(J)(L),L;V	L,a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	F,80a;Q	a4;a0:O Hp16(SB);a1:Ah$0;Q	a1;a2:C	80(E),H;I$32,H,H;C	H,80(E)
g(f)
a3:A	R,L;a4:I$4,L,R;D	R,R;C(J)(R),U;P$1,U;k	a8;C(J)(F),U;V	U,a7;I$8,U,Y;D	Y,Y;Z(J)(Y),Y;D	L,S;ROR$4,S,X;AI$2,Y,a6;I$20,U,Y;D	Y,Y;D(J)(Y),Y;y	X,Y;Ad	a5;I$16,U,Y;D	Y,Y;C(J)(Y),Y;I	X<<4,Y,Y;I$8,Y,S;D	S,S;Z(J)(S),S;M	S,ac;a5:A	c,S;Q	ad;a6:I$16,U,Y;D	Y,Y;C(J)(Y),Y;I$12,U,d;D	d,d;C(J)(d),d;AL	S@>4,d,S;I	S<<2,Y,S;D	S,S;C(J)(S),S;AJ$1,S;k	aa;A	c,Y;Q	ac;a7:I$12,L,R;D	R,R;C(J)(R),R;V	R,a8;A	R,L;Q	a4;a8:I$24,L,R;D	R,R;C(J)(R),R;M	R,a3;I$20,L,L;D	L,L;C(J)(L),L;P	L,K;u	a2;M	L,a8;A	c,H;A$9479599,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,a9;A	F,E;Q	a2;a9:
g(f)
aa:I	Y,S,S;I$16,S,d;D	d,d;A(J)(d),d;y	X,d;k	ab;I$24,S,d;D	d,d;C(J)(d),d;V	d,ad;ab:I$12,S,S;D	S,S;C(J)(S),S;AJ$1,S;k	aa;A	c,Y;ac:A	Y,S;ad:V	S,ae;C	L,68a;A	R,72a;D	S,G;C(J)(G),G;C	G,64a;A	U,H;A	S,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn13308(SB)
A	m+0(FP),E
C	40(E),G;M	G,a9
C	l0+8(FP),H
C	64a,K;A E,8a;T(H,K),16a;O ·Fn1799(SB)
A	m+0(FP),E
C	40(E),G;M	G,a9;C	64a,H;A E,8a;C H,16a;O ·gcasmFwdFn15359(SB)
A	m+0(FP),E
C	40(E),K;M	K,a9;A	32(E),J
C	l0+8(FP),H
C	l1+12(FP),K
A	80a,F;C	68a,L;A	72a,R;ae:C(J)(R),R;P$1,R;k	a8;Q	a7

TEXT ·Fn18027(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),J;W	J,F,J;A	32(E),L;P$65536,J;AW	a0;O Hp16(SB);Q	a9;a0:W$32,F,F;C	F,80(E);V	H,a6;D	H,F;C(L)(F),F;V	F,a6;I$36,F,J;D	J,J;C(L)(J),J;V	J,a6
A	E,m+0(FP)
C	H,l0+8(FP)
I$144,H,J;D	J,J;C(L)(J),R;V	R,a2;I$84,F,F;D	F,F;C(L)(F),F;V	F,a1;AA	56(E),(G,L);y	L,F;AE	a8;I	F<<4,G,G;AA(G),(G,z);A	Ty8(SB),F;y	F,G;k	a7;A	J,72a;A(z),K;A	R,H;O(K)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),L
C	l0+8(FP),H
A	72a,J;a1:C	c,(L)(J);a2:I$148,H,F;D	F,F;C(L)(F),F;V	F,a5;I$20,F,J;D	J,J;C(L)(J),J;M	J,a5;I$40,F,J;D	J,J;C(L)(J),R;W$1,R,U;C	U,(L)(J);P$1,R;AH	a5;C	F,68a;I$28,F,F;D	F,F;C(L)(F),H;A$9133085,K;A$1569,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),K;C	68a,G;I$36,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18963(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;C	68a,H;A$9133085,K;A$1572,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;V	F,a4;a3:A	c,E
C E,r0+16(FP)
g(f)
a4:A	32(E),L
C	l0+8(FP),H
a5:A	L,80a;A	c,K;A$152,G;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB)
C	l0+8(FP),F
I$88,F,F;D	F,F;A$-1,J;A	80a,L;C	J,(L)(F)
A	m+0(FP),E
a6:C	80(E),H;I$32,H,H;C	H,80(E);A$1,E
C E,r0+16(FP)
g(f)
a7:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn18117(SB),$96-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
q(E),Af;I$28,H,J;P$0,K;w	NE,J,c,L;V	L,a4
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
A	32(E),L;D	J,J;A	J,80a;C(L)(J),R;P$1,R;k	a0;I$32,H,J;D	J,J;C(L)(J),J;I$36,H,R;D	R,R;C(L)(R),K;A	J,H;A$9131314,G;A$21,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),J;M	J,a6;A	32(E),L
C	l0+8(FP),H
a0:I$44,H,J;D	J,J;C(L)(J),J;I$48,H,R;D	R,R;A	R,72a;C(L)(R),K;A	J,H;A$9131314,G;A$29,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),J;M	J,a6;A	32(E),J;A	72a,L;C	c,(J)(L)
C	l0+8(FP),L
I$40,L,R;D	R,R;A	c,(J)(R);I$32,L,R;D	R,R;A	R,72a;A	c,(J)(R);A	80a,U;A$1,H;C	H,(J)(U)
C	l2+16(FP),K
V	K,a1
C	l1+12(FP),H
A$9131314,G;A$43,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18843(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a6;A	32(J),H;Q	a2;a1:A$9131314,K;A$44,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a6;A	32(F),H;a2:A	72a,K;C	E,(H)(K);M	E,a3;A	c,E;Q	a5;a3:
C	l0+8(FP),K
I$36,K,K;D	K,K
C	l2+16(FP),G
C	G,(H)(K);A$1,E;Q	a5;a4:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a6;A$9131314,H;A$38,K;A$8906030,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a6;A$15,H;A$786690,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;M	J,a6;A	c,E;a5:
C E,r0+24(FP)
g(f)
a6:A	c,E
C E,r0+24(FP)
g(f)

TEXT ·Fn18239(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$92,H,F;D	F,F;C(G)(F),F;A$24179808,J;P	J,F;k	a8
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
I$100,H,K;D	K,K;C(G)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn18225(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;V	E,a8;C	E,68a
C	l1+12(FP),H
AK$2,H,a0;A	32(K),F
C	l0+8(FP),J
I$72,J,L;D	L,L;C(F)(L),L;I$72,E,R;D	R,R;C	L,(F)(R);AN$3,H;k	a6;A	K,G;A	E,R;Q	a5;a0:I$8,E,H
C	l0+8(FP),G
I$8,G,G;A	K,E;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18677(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a7;M	E,a1;C	68a,E;A	G,K;Q	a6;a1:A	32(G),F
C	l0+8(FP),J
I$72,J,L;D	L,L;C(F)(L),L;C	68a,R;I$72,R,U;D	U,U;C	L,(F)(U)
C	l1+12(FP),E
AI$1,E,a3;I$64,J,L;D	L,L;C(F)(L),H;V	H,a3;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn17311(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;A	32(K),F;C	68a,H;I$64,H,J;D	J,J;C	E,(F)(J);M	E,a2;A	H,E;Q	a6;a2:
C	l1+12(FP),E
A	K,G
C	l0+8(FP),J
A	H,R;a3:AI$0,E,a5;I$68,J,L;D	L,L;C(F)(L),H;V	H,a5;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn17311(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;A	32(K),F;C	68a,H;I$68,H,J;D	J,J;C	E,(F)(J);M	E,a4;A	H,E;Q	a6;a4:A	K,G
C	l0+8(FP),J
A	H,R;a5:I$84,R,K;I$84,J,F;A	G,E;A$7,H;A	F,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18787(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;M	E,a9;C	68a,E;A	F,K;a6:A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn18226(SB)
A	m+0(FP),K
C	40(K),K;V	K,a8;a7:A	c,E
C E,r0+16(FP)
g(f)
a8:A	c,E
C E,r0+16(FP)
g(f)
a9:C	68a,E
C E,r0+16(FP)
g(f)

TEXT ·Fn18257(SB),$96-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C	80(E),J;C	J,76a;W$16,J,L;A	32(E),R;C	L,80(E);M	G,a0;A$9843598,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn17213(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a8;P$0,E;AF	GT,H;A	H,E;Q	aa;a0:
C	H,l0+8(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
I$8,G,F;D	F,F;C(R)(F),F;W$4,J,L;D	L,L;C	F,(R)(L);D	G,F;C(R)(F),G;W$4,J,K;A	c,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18215(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a8;V	E,a6;A	32(F),J;C	76a,L;P$8,L;u	a1;W$8,L,R;D	E,U;C(J)(U),U;D	R,R;C	U,(J)(R);a1:C	E,84a;P$12,L;u	a2;W$12,L,R;I$4,E,U;D	U,U;C(J)(U),U;D	R,R;C	U,(J)(R);a2:A	F,E
C	l0+8(FP),H
A$9843598,K;A$1,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17210(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a8;P$1,E;u	a3;A	c,K;Q	a5;a3:A	32(F),J;C	76a,L;W$8,L,L;D	L,L;C(J)(L),G;A	F,E
C	l0+8(FP),H
A$9717936,K
C	l3+20(FP),F
A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18163(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a8;M	E,a4;A	J,F;A	c,K;Q	a5;a4:A	32(J),L;C	76a,R;W$12,R,R;D	R,R;C(L)(R),G;A	J,E
C	l0+8(FP),H
A$9717930,K
C	l3+20(FP),F
A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18163(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a8;P$0,E;AF	NE,K;A	J,F;a5:C	K,80a;A	F,E;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn18214(SB)
A	m+0(FP),K
C	40(K),G;M	G,a8;A	K,G;C	80a,E;Q	aa;a6:A	F,E
C	l0+8(FP),H
A$9843598,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn17213(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a8;P$0,E;AH	a7;A	c,E;Q	aa;a7:A	G,E
C	l0+8(FP),H
C	l2+16(FP),K
C	l3+20(FP),G
A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn19526(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,a9;a8:A	c,E
C E,r0+32(FP)
g(f)
a9:A	F,G;aa:C	76a,H;C	H,80(G)
C E,r0+32(FP)
g(f)

TEXT ·Fn18341(SB),$112-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),L;C	L,92a;W$384,L,R;C	R,88a;C	R,80(E);W$64,L,K;C	K,100a;A	F,J;A	G,F;A$57,G;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn18339(SB);C 40a,E
A	m+0(FP),L
C	40(L),R;M	R,a1;M	E,a0;A	c,E;Q	a6;a0:A	32(L),F;C	92a,J;W$64,J,R;D	R,R;Z(F)(R),U;s$252,U,U;q	U,(F)(R);W$9,J,R;D	R,R;Z(F)(R),U;AL$128,U,U;q	U,(F)(R);W$8,J,R;D	R,R;q	c,(F)(R);W$128,J,H;C	H,96a;A	L,E;C	100a,K;A$57,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18328(SB)
A	m+0(FP),E
C	40(E),F;M	F,a1;A	32(E),F;C	80(E),J;C	96a,G;D	G,L;C(F)(L),R;s$1,R,R;A	c,U;W	R,U,R;W$4,J,J;D	J,J;C	R,(F)(J);C	92a,J;A	c,H;Q	a3;a1:A	c,E
C E,r0+24(FP)
g(f)
a2:I$8,U,U;A	X,H;a3:I	J,U,Y;W$128,Y,S;A	·_consts+872(SB),X;I	X,U,X;D	X,X;C(F)(X),X;D	S,S;D(F)(S),d;s	R,X,X;I	d,H,d;W$124,Y,Y;D	Y,Y;D	X,X;I	X,d,X;C	X,(F)(S);A	·_consts+880(SB),S;I	S,U,S;D	S,S;C(F)(S),S;D(F)(Y),d;s	R,S,S;I	X>>32,d,X;D	S,S;I	S,X,S;Aj$32,S,X;C	S,(F)(Y);P$48,U;k	a2;W$124,J,R;D	R,R;C(F)(R),U;C(F)(L),Y;Ac$1,Y,U,Y;C	Y,(F)(L);W$120,J,Y;D	Y,Y;C(F)(Y),S;Ac$1,U,S,U;W$116,J,d;D	d,d;C(F)(d),j;Ac$1,S,j,S;C	S,(F)(Y);C	U,(F)(R);W$112,J,U;D	U,U;C(F)(U),S;Ac$1,j,S,j;C	j,(F)(d);W$108,J,j;D	j,j;C(F)(j),n;Ac$1,S,n,S;C	S,(F)(U);W$104,J,S;D	S,S;C(F)(S),l;Ac$1,n,l,n;C	n,(F)(j);W$100,J,n;D	n,n;C(F)(n),v;Ac$1,l,v,l;C	l,(F)(S);W$92,J,l;W$96,J,r;D	r,r;C(F)(r),AG;Ac$1,v,AG,v;C	v,(F)(n);D	l,l;C(F)(l),v;Ac$1,AG,v,AG;C	AG,(F)(r);W$88,J,AG;D	AG,AG;C(F)(AG),AM;Ac$1,v,AM,v;C	v,(F)(l);W$84,J,v;D	v,v;C(F)(v),AP;Ac$1,AM,AP,AM;C	AM,(F)(AG);W$76,J,AM;D	AM,AM;W$80,J,AU;D	AU,AU;C(F)(AU),AV;Ac$1,AP,AV,AP;C	AP,(F)(v);C(F)(AM),AP;Ac$1,AP,X,X;C	X,(F)(AM);Ac$1,AV,AP,X;C	X,(F)(AU);C	80(E),X;C(F)(L),AP;s$1,AP,AP;A	c,AV;W	AP,AV,AP;W$4,X,X;D	X,X;C	AP,(F)(X);A	c,H;Q	a5;a4:I$8,AV,AV;A	Am,H;a5:I	J,AV,X;W$128,X,Aa;A	·_consts+872(SB),Am;I	Am,AV,Am;D	Am,Am;C(F)(Am),Am;s	AP,Am,Am;D	Aa,Aa;D(F)(Aa),z;I	z,H,z;W$124,X,X;D	X,X;D	Am,Am;I	Am,z,Am;C	Am,(F)(Aa);A	·_consts+880(SB),Aa;I	Aa,AV,Aa;D	Aa,Aa;C(F)(Aa),Aa;D(F)(X),z;s	AP,Aa,Aa;I	Am>>32,z,Am;D	Aa,Aa;I	Aa,Am,Aa;Aj$32,Aa,Am;C	Aa,(F)(X);P$48,AV;k	a4;C(F)(R),J;C(F)(L),X;Ac$1,X,J,X;C	X,(F)(L);C(F)(d),L;C(F)(Y),X;Ac$1,X,L,AP;C	AP,(F)(Y);Ac$1,J,X,J;C	J,(F)(R);C(F)(U),J;Ac$1,L,J,L;C	L,(F)(d);C(F)(j),L;Ac$1,J,L,J;C	J,(F)(U);C(F)(S),J;Ac$1,L,J,L;C	L,(F)(j);C(F)(n),L;Ac$1,J,L,J;C	J,(F)(S);C(F)(r),J;Ac$1,L,J,L;C	L,(F)(n);C(F)(l),L;Ac$1,J,L,J;C	J,(F)(r);C(F)(AG),J;Ac$1,L,J,L;C	L,(F)(l);C(F)(v),L;Ac$1,J,L,J;C	J,(F)(AG);C(F)(AU),J;Ac$1,L,J,L;C	L,(F)(v);C(F)(AM),L;Ac$1,L,Am,R;C	R,(F)(AM);Ac$1,J,L,J;C	J,(F)(AU);A	·_consts+888(SB),J;C(F)(J),K;C	88a,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18331(SB)
A	m+0(FP),E
C	40(E),F;M	F,a1
C	l1+12(FP),H
C	88a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18333(SB)
A	m+0(FP),E
C	40(E),G;M	G,a1;C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn18327(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;C	88a,H;A E,8a;C H,16a;O ·gcasmFwdFn18334(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;C	100a,H;A$57,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18832(SB)
A	m+0(FP),G
C	40(G),F;M	F,a1;A	G,L;A$-1,E;a6:C	92a,H;C	H,80(L);AJ$1,E;AF	EQ,E
C E,r0+24(FP)
g(f)

TEXT ·Fn18663(SB),$96-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),L;I$4,K,R;D	R,R;C(L)(R),U;I$4,U,Y;D	Y,Y;C(L)(Y),Y;I$16,U,S;D	S,S;Z(L)(S),S;W$1,Y,X;AI$2,S,a1;I$8,U,S;D	S,S;C(L)(S),S;P$0,S;AR	a0;D	U,U;C(L)(U),U;A	c,d;A	c,j;Q	b3;a0:A	c,U;Q	b1;a1:M	Y,a2;A	c,U;Q	a3;a2:D	U,U;C(L)(U),U;I	X<<2,U,U;D	U,U;C(L)(U),U;AD$16,U,$16,Y;P$0,Y;A$16,S;w	NE,S,c,S;w	NE,Y,U,Y;AD$8,Y,$24,d;P$0,d;A$8,j;w	NE,j,c,j;w	NE,d,Y,Y;AD$4,Y,$28,d;P$0,d;A$4,n;w	NE,n,c,n;w	NE,d,Y,Y;AD$2,Y,$30,d;P$0,d;A$2,l;w	NE,l,c,l;w	NE,d,Y,Y;P$0,U;AF	NE,U;AL	X<<5,U,U;AL	S,U,U;AL	j,U,U;AL	n,U,U;AL	l,U,U;P$1,Y;AF	HI,Y;I	Y,U,U;a3:
A	E,m+0(FP)
M	F,a4;A	E,H;Q	a9;a4:V	G,a5;I	F,F,K;Q	a6;a5:I$52,K,Y;D	Y,Y;C(L)(Y),L;I	F,F,K;P$0,L;w	NE,L,K,G;a6:P	G,K;AR	a7;A	c,E;Q	ag;a7:P	U,G;AR	a8;A	c,E;Q	ag;a8:
C	H,l0+8(FP)
C	J,l4+24(FP)
A	R,80a;C	G,64a;A E,8a;O ·gcasmFwdFn17308(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,ae;M	E,aa;a9:A	c,E;A	c,K;Q	af;aa:C	E,76a;A$24142280,K;C	64a,G;A	E,F;A	H,E;A	F,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17387(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ae;V	E,ad;A	32(F),J;A	80a,L;C(J)(L),L;P$0,L;C	76a,K;w	NE,K,c,R;V	R,ac;I$12,K,R;D	R,R;C(J)(R),R;I$12,L,U;D	U,U;C(J)(U),U;P$0,R;A$-1,Y;A$1,S;w	NE,Y,S,X;P	R,U;k	ax;I$4,K,U;D	U,U;C(J)(U),U;I$4,L,d;D	d,d;C(J)(d),d;P	U,d;Aq	ax;P$0,R;w	NE,S,Y,R;P	U,d;AH	ay;P$0,U;AR	ab;D	K,Y;C(J)(Y),Y;D	L,S;C(J)(S),S;I	U<<2,Y,Y;I	U<<2,S,S;W$4,Y,Y;W$4,S,S;I$1,U,U;Q	b0;ab:A	c,E;Q	ah;ac:A$-1,E;Q	ah;ad:A	F,H;C	76a,E;A	c,K;Q	af;ae:A	c,E
C E,r0+32(FP)
g(f)
af:C	K,68a;A	E,K;A	H,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),K
C	40(K),K;M	K,ae;C	68a,E;ag:
C E,r0+32(FP)
g(f)
ah:P$0,E;AH	aj;A	K,L;Q	aj;ai:C	76a,K;A	G,F;C	72a,L;aj:C	L,72a;A	F,E
C	l4+24(FP),H
C	l0+8(FP),G
A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17649(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ae;V	E,av;A	F,E
C	l4+24(FP),H
A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn17397(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,ae;V	E,au;C	72a,F;P$0,F
C	l4+24(FP),H
w	NE,H,c,J;M	J,al;V	H,ak;A$-1,J;Q	at;ak:AF	NE,J;Q	at;al:A	32(G),J;I$12,H,L;D	L,L;C(J)(L),L;I$12,F,R;D	R,R;C(J)(R),R;P$0,L;A$-1,U;A$1,Y;w	NE,U,Y,S;P	L,R;u	am;A	S,L;Q	as;am:I$4,H,R;D	R,R;C(J)(R),R;I$4,F,X;D	X,X;C(J)(X),X;P	R,X;AW	an;A	S,L;Q	as;an:P$0,L;w	NE,Y,U,L;P	R,X;AH	as;P$0,R;AH	ao;A	c,J;Q	at;ao:D	H,U;C(J)(U),U;D	F,Y;C(J)(Y),Y;I	R<<2,U,U;I	R<<2,Y,Y;W$4,U,U;W$4,Y,Y;I$1,R,R;Q	aq;ap:W$4,U,U;W$4,Y,Y;aq:D	U,X;C(J)(X),X;D	Y,d;C(J)(d),d;P	X,d;AT	ar;AQ	as;W$1,R,R;P$2,R;AW	ap;A	c,J;Q	at;ar:A	S,L;as:A	L,J;at:AI$31,J,ai;Q	aw;au:A	G,H;C	76a,E;A	c,K;Q	af;av:A	F,H;C	76a,E;A	c,K;Q	af;aw:A	G,H;C	76a,E;A$1,K;Q	af;ax:A	X,E;Q	ah;ay:A	R,X;Q	ax;az:W$4,Y,Y;W$4,S,S;b0:D	Y,d;C(J)(d),d;D	S,j;C(J)(j),j;P	d,j;AT	ax;AQ	ay;W$1,U,U;P$2,U;AW	az;A	c,E;Q	ah;b1:P$0,Y;w	NE,U,c,U;Q	a3;b2:W$1,S,S;I$4,U,U;W$1,X,X;b3:D	U,n;C(L)(n),n;AD$16,n,$16,l;P$0,X;A$-1,v;w	NE,d,v,d;P$0,l;w	NE,l,n,r;AD$8,r,$24,AG;P$0,AG;w	NE,AG,r,r;AD$4,r,$28,AM;P$0,AM;w	NE,AM,r,r;AD$2,r,$30,AP;P$0,AP;w	NE,AP,r,r;P$0,l;V	X,b4;A	c,n;Q	b5;b4:A$16,l;w	NE,l,c,AU;P$0,AG;A$8,AG;w	NE,AG,c,AV;P$0,AM;A$4,AM;w	NE,AM,c,Aa;P$0,AP;A$2,AP;w	NE,AP,c,Am;P$0,n;AF	NE,n;AL	n,AU,n;AL	AV,n,n;AL	Aa,n,n;AL	Am,n,n;P$1,r;AF	HI,r;I	r,n,n;b5:MVN	d,l;s$32,l,l;I	j,l,j;I	j,n,j;P$1,S;k	b2;A	j,U;Q	b1

TEXT ·Fn18837(SB),$128-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;P$0,K;w	NE,H,c,F;V	F,ab
A	E,m+0(FP)
A	·_consts+304(SB),F;C	c,(G)(F);D	H,F;A	F,104a;C(G)(F),J;V	J,a0;D	J,K;C(G)(K),K;Q	a7;a0:
C	K,l1+12(FP)
A$4104,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;V	E,a1;W$4,E,L;D	L,L;Z(G)(L),L;AN$3,L;u	a1;C	E,92a;A	G,112a;A	E,H;A$4104,G;A	K,E;A	c,K;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB);C	92a,E
A	m+0(FP),K
A	112a,G;a1:A	104a,L;C	E,(G)(L);V	E,aa;C	80(K),L;C	L,100a;W$16,L,R;C	R,80(K);W$4,L,L;A	K,E
C	l1+12(FP),H
A	L,K;A$28254700,G;A$28254704,F;A$1,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn14097(SB);C 40a,E
A	m+0(FP),L
A	32(L),R;AJ$1,E;k	a2;A	·_consts+304(SB),K;A$44,G;C	G,(R)(K);A	c,H;Q	a6;a2:A	·_consts+896(SB),F;C(R)(F),K;A	E,H;A$67117060,G;A	L,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37757(SB);C 32a,E;AJ$1,E;k	a3
A	m+0(FP),E
A	32(E),K;A	c,H;Q	a5;a3:C	E,88a;A	E,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn14072(SB);C 24a,E;V	E,a4
A	m+0(FP),G
A	32(G),K;A	E,H;A	G,E;Q	a5;a4:
A	m+0(FP),E
C	88a,H;A E,8a;C H,16a;O ·gcasmFwdFn14042(SB);C 24a,E
A	m+0(FP),E
A	32(E),K;A	c,H;a5:A	E,L;A	K,R;a6:C	100a,K;C	K,80(L);A	104a,K;C(R)(K),G;D	G,F;C	H,(R)(F);V	H,a9;A	L,E;A	H,K;a7:A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37726(SB);C 24a,E;V	E,a8
A	m+0(FP),K
A	32(K),G;A	104a,F;C(G)(F),J;A	c,H;Q	ad;a8:A	c,E
C E,r0+16(FP)
g(f)
a9:A	·_consts+304(SB),K;C(R)(K),K;C	K,96a;A	L,E;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),K;A	·_consts+304(SB),G;C	96a,F;C	F,(K)(G);A	104a,G;C	c,(K)(G);A	c,E
C E,r0+16(FP)
g(f)
aa:A	·_consts+304(SB),H;A$48,K;C	K,(G)(H);A	c,E
C E,r0+16(FP)
g(f)
ab:A	·_consts+304(SB),H;A$28,K;C	K,(G)(H);A	c,E
C E,r0+16(FP)
g(f)
ac:I$1,H,H;ad:I	J,H,L;I	E,H,R;I$9,R,U;D	U,Y;Z(G)(Y),Y;I$4,L,S;A	Y,X;V	X,ae;D	S,U;q	Y,(G)(U);P$4095,H;k	ac;I$5,L,S;I$10,R,U;ae:D	S,F;q	c,(G)(F);A	K,E;A	U,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),K;A	104a,G;C(K)(G),K;I$4,K,E
C E,r0+16(FP)
g(f)

TEXT ·Fn18849(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),K;C	K,76a;W$16,K,K;C	K,80(E);A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;P$1,E;AQ	a0
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9123885,H;A$270,K;A$8693634,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;A$15,H;A$121,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;M	L,a4;A	c,E;Q	a7;a0:AD$1,E,$31,H;C	H,84a
A	m+0(FP),E
A$9123885,K;A$274,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;M	E,a1;A	F,J;A	c,E;Q	a7;a1:C	E,80a
C	l1+12(FP),H
M	H,a2;C	76a,J;W$4,J,G;A	E,H;D	84a,K;A	F,E
C	l0+8(FP),F
A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18848(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a4;V	E,a3;C	80a,E;Q	a7;a2:A	32(F),J;D	H,L;A	L,96a;C	c,(J)(L);C	76a,L;W$4,L,R;D	R,R;A	R,88a;C	c,(J)(R);W$4,L,G;A	E,H;D	84a,K;A	F,E
C	l0+8(FP),F
A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18848(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a4;M	E,a6;a3:A	J,E;C	80a,H;A$9123885,K;A$285,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;V	J,a5;a4:A	c,E
C E,r0+16(FP)
g(f)
a5:A	F,J;A	c,E;Q	a7;a6:A	32(J),H;A	88a,K;C(H)(K),K;A	96a,G;C	K,(H)(G);C	80a,E;a7:C	76a,H;C	H,80(J)
C E,r0+16(FP)
g(f)

TEXT ·Fn19003(SB),$96-12
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	ag;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;W$32,G,G;C	G,80(E);I$40,H,G;D	G,G;C(F)(G),H;A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18739(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a4;V	E,a3;A	32(G),F;I$16,E,J;D	J,J;C(F)(J),J;D	J,J;C(F)(J),J;P$1,J;k	a5;I$8,E,J;D	J,J;C(F)(J),J;M	J,a1;A$-1,L;Q	a2;a1:D	J,L;C(F)(L),L;a2:P$0,L;AR	a5
C	l0+8(FP),R
A	c,E;Q	a7;a3:A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9131519,H;A$335,K;A$8912418,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;A$15,H;A$786691,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;M	L,a4;A	J,G;Q	a5;a4:
g(f)
a5:C	80(G),E;I$32,E,E;C	E,80(G)
g(f)
a6:A	U,E;a7:M	J,a8;A	c,U;Q	ab;a8:AI$31,E,a9;A	c,U;Q	ab;a9:D	J,U;C(F)(U),U;P	U,E;Aq	aa;A	c,U;Q	ab;aa:I$4,J,U;D	U,U;C(F)(U),U;I	E<<2,U,U;D	U,U;C(F)(U),U;ab:D	U,Y;C(F)(Y),Y;P	Y,R;u	ac;I$1,E,U;P	U,L;k	a6;Q	a5;ac:V	J,af;AK$31,E,af;D	J,L;C(F)(L),R;P	R,E;AW	af;I$4,J,Y;D	Y,Y;C(F)(Y),Y;W$1,R,S;I	E<<2,Y,H;P	S,E;u	ae;MVN	E,Y;I	R,Y,R;AY$2,R,R;V	R,ad;A	F,80a;C	J,64a;C	U,68a;A	L,72a;I$4,H,K;A	G,E;A	R,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),G
A	80a,F;C	64a,J;A	72a,L;C	68a,U;ad:C(F)(L),R;W$1,R,E;ae:C	E,(F)(L);I$8,J,J;D	J,J;C(F)(J),L;P$0,L;AF	NE,L;P$3,R;AF	LT,R;AL	R,L,L;C	L,(F)(J);af:A	G,E;A	U,H;A$9131519,K;A$2230,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;M	J,a4;A	F,G;Q	a5;ag:Q	ag

TEXT ·Fn19264(SB),$112-12
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;W	F,G,F;A	32(E),J;P$65536,F;AW	a0;O Hp16(SB);Q	a8;a0:W$32,G,G;C	G,80(E);V	H,a5
A	E,m+0(FP)
Q	a2;a1:A	32(E),J;a2:I$12,H,G;D	G,G;C(J)(G),F;W$1,F,L;C	L,(J)(G);P$1,F;AH	a5;I$8,H,G;D	G,G;I$4,H,F;D	F,F;D	H,L;C(J)(L),R;I$28,R,R;D	R,R;C(J)(R),R;AA	56(E),(U,Y);C(J)(G),G;C(J)(F),J;y	Y,R;AE	a7;I	R<<4,U,R;AA(R),(R,z);A	Ty8(SB),U;y	U,R;k	a6;C	H,80a;C	G,84a;A	F,96a;A	L,88a;A(z),K;A	J,H;O(K)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),F;A	96a,J;C	c,(F)(J);A	88a,J;C(F)(J),J;V	J,a3;I$16,J,L;D	L,L;C(F)(L),R;W$1,R,U;C	U,(F)(L);P$1,R;AH	a3;C	J,76a;I$8,J,J;D	J,J;C(F)(J),H;A$9132492,K;A$73,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;A	32(E),K;C	76a,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn18963(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;C	76a,H;A$9132492,K;A$76,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;a3:C	80a,H;A$9132492,K;A$399,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;C	84a,H;M	H,a1;Q	a5;a4:
g(f)
a5:C	80(E),H;I$32,H,H;C	H,80(E)
g(f)
a6:A	R,E;A	U,H;A	Ty3(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn19727(SB),$16-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),H;I$132,K,F;D	F,F;C(H)(F),F;AI$2,F,a0;I$140,K,J;D	J,J;Z(H)(J),J;AI$1,J,ae;a0:V	G,a8;AI$1,F,a1;I$136,K,G;D	G,G;Z(H)(G),G;AI$2,G,a7;a1:AK$0,F,a6;A$8256,G;s	G,F,J;P	G,J;k	a2;A$1,E;Q	ab;a2:AI$1,F,a3;A$1,E;Q	ab;a3:AK$3,F,a4;A	c,E;Q	ab;a4:I$144,K,K;D	K,K;C(H)(K),H;AN$7,H;k	a5;A	c,E;Q	ab;a5:AD$2,H,$1,E
C E,r0+24(FP)
g(f)
a6:AD$4,F,$1,E
C E,r0+24(FP)
g(f)
a7:A	c,E
C E,r0+24(FP)
g(f)
a8:AI$1,F,a9;I$136,K,G;D	G,G;Z(H)(G),G;A$136,J;AN	J,G;u	ad;a9:AI$3,F,aa;I$144,K,K;D	K,K;Z(H)(K),H;AI$7,H,ac;aa:A$1,E;ab:
C E,r0+24(FP)
g(f)
ac:A	c,E
C E,r0+24(FP)
g(f)
ad:A	c,E
C E,r0+24(FP)
g(f)
ae:A	c,E
C E,r0+24(FP)
g(f)

TEXT ·Fn19728(SB),$16-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),H;I$132,K,F;D	F,F;C(H)(F),F;AI$2,F,a0;I$140,K,J;D	J,J;Z(H)(J),J;A$17,L;AN	J,L;u	ae;a0:V	G,a8;AI$1,F,a1;I$136,K,G;D	G,G;Z(H)(G),G;AI$2,G,a7;a1:AK$0,F,a6;A$8256,G;s	G,F,J;P	G,J;k	a2;A$1,E;Q	ab;a2:AI$1,F,a3;A$1,E;Q	ab;a3:AK$3,F,a4;A	c,E;Q	ab;a4:I$144,K,K;D	K,K;C(H)(K),H;AN$7,H;k	a5;A	c,E;Q	ab;a5:AD$2,H,$1,E
C E,r0+24(FP)
g(f)
a6:AD$4,F,$1,E
C E,r0+24(FP)
g(f)
a7:A	c,E
C E,r0+24(FP)
g(f)
a8:AI$3,F,a9;I$144,K,G;D	G,G;Z(H)(G),G;AI$6,G,ad;a9:AI$1,F,aa;I$136,K,K;D	K,K;Z(H)(K),H;A$168,K;AN	H,K;u	ac;aa:A$1,E;ab:
C E,r0+24(FP)
g(f)
ac:A	c,E
C E,r0+24(FP)
g(f)
ad:A	c,E
C E,r0+24(FP)
g(f)
ae:A	c,E
C E,r0+24(FP)
g(f)

TEXT ·Fn20075(SB),$80-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	F,64a;W$32,F,J;C	J,68a;D	K,L;t	L,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;t	F0,L;A	32(E),R;C	J,80(E);P$1,L;k	a6;RBITW	K,L;CLZW	L,L;W$4,L,L;C	L,L;y$11,L;AQ	a6;A$·Fn20075_jt108(SB),U;D L,Af;A(U)(Af<<3),Af;Q(Af);AC$0xD285F13B;AC$0xF2BA75BB;AC$0xF2C037BB;Q a3;AC$0xD285B95B;AC$0xF2BA755B;AC$0xF2D137BB;Q a4;AC$0xD29A833B;AC$0xF2B885BB;AC$0xF2DF97BB;Q a1;AC$0xD2876A3B;AC$0xF2B9D63B;AC$0xF2DC57BB;Q a6;AC$0xD29CD7DB;AC$0xF2B8855B;AC$0xF2D217BB;Q a0;a0:A$1,J;Q	a2;a1:A	c,J;a2:I$88,H,H;D	H,H;C(R)(H),H;s$61440,H,H;P$4096,H;k	a5;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a7;A$9128095,H;A$47,K;A$8518219,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a7;A	32(E),J;C	64a,L;W$16,L,R;D	R,R
C	l1+12(FP),U
C	U,(J)(R);W$16,L,F;A$57,H;A$178,K;A$9104956,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;M	L,a7;A	J,E;C	64a,F;A	c,H;Q	a9;a3:A$1,J;Q	a5;a4:A	c,J;a5:D	G,H;C	J,(R)(H);A$1,H;Q	a9;a6:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a7;A$9128095,H;A$54,K;A$8518219,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a7;A	32(E),J;C	68a,F;D	F,L
C	l1+12(FP),R
C	R,(J)(L);A$57,H;A$786691,K;A$9104948,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;V	L,a8;a7:A	c,E
C E,r0+24(FP)
g(f)
a8:A	J,E;C	64a,F;A	c,H;a9:C	F,80(E);A	H,E
C E,r0+24(FP)
g(f)

TEXT ·Fn20183(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),J;C	96(E),L;W	L,J,L;P$65536,L;AW	a0;O Hp16(SB);Q	ac;a0:A	32(E),L;W$32,J,J;C	J,80(E);I$4,H,J;D	J,J;C(L)(J),L;V	L,a8
A	E,m+0(FP)
C	H,l0+8(FP)
A	J,80a;A$416,K;A$9120663,G;A$68,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18843(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a6;M	E,a1;A	J,E;Q	a8;a1:C	E,68a;A	32(J),L;I$8,E,R;D	R,R;A	R,72a;C	c,(L)(R);D	E,U;C	c,(L)(U)
C	l0+8(FP),K
I$8,K,U;D	U,U;C(L)(U),H;V	H,a3;I$20,E,R;D	R,R;C(L)(R),L;I$15,L,L;s$-16,L,K;A	J,E;A$9120663,G;A$76,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18843(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a6;A	32(J),L;A	72a,R;C	E,(L)(R);M	E,a2;A	c,E;Q	a5;a2:C	68a,E
C	l0+8(FP),K
a3:A	80a,G;C(L)(G),G;I$8,G,G;D	G,G;C(L)(G),G;AA	56(J),(F,L);y	L,G;AE	ab;I	G<<4,F,G;AA(G),(G,z);A	Ty0(SB),H;y	H,G;k	aa;A(z),G;A	E,H;A	J,E;O(G)
A	m+0(FP),G
C	40(G),F;M	F,a6;V	E,a4;A	G,E;C	68a,H;Q	a9;a4:A	32(G),L;A	72a,J;C(L)(J),J;A	J,E;A	G,J;a5:C	68a,R;I$20,R,R;D	R,R;C(L)(R),K;A	E,H;A$9120663,G;A$86,F;A	J,E;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),J;M	J,a6;C	68a,H;A$9120663,K;A$87,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;V	J,a7;a6:A	c,E
C E,r0+16(FP)
g(f)
a7:A	F,E;a8:A	c,H;a9:C	80(E),K;I$32,K,K;C	K,80(E);A	H,E
C E,r0+16(FP)
g(f)
aa:A	G,E;A	Ty3(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:Q	ac

TEXT ·Fn20226(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
q(E),Af;A$848,H;A$9134324,K;A$339,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;V	E,a8;C	E,84a;I$624,E,J;C	J,76a
C	l0+8(FP),K
I$624,K,J;C	J,80a;A	32(F),J;A	J,96a;A	E,H;A$848,G;A	F,E;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	76a,H;C	80a,K;A$152,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	84a,H;AJ$128,H;u	a0;I$128,H,J;I$632,H,L;D	L,L;A	96a,R;C	J,(R)(L);Q	a1;a0:A	96a,R;a1:AJ$376,H;u	a2;I$376,H,J;I$636,H,L;D	L,L;C	J,(R)(L);a2:
C	l0+8(FP),J
I$688,J,L;D	L,L;C(R)(L),U;M	U,a3
A	m+0(FP),J
Q	a5;a3:A	L,88a;I$648,J,J;D	J,J;C(R)(J),H
A	m+0(FP),E
A$16,K;A$9134719,G;A$203,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18720(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a7;A	32(J),F;C	84a,H;I$688,H,L;D	L,L;C	E,(F)(L);M	E,a4;A	c,E;Q	a6;a4:
C	l0+8(FP),L
I$644,L,L;D	L,L;C(F)(L),L;AY$4,L,L;AJ$16,L;u	a5;I$16,L,G;A	88a,L;C(F)(L),K;A	E,H;A	J,E;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	84a,H
A	m+0(FP),J
a5:A$1,E;a6:M	E,a9;A	J,E;A$9134324,K;A$344,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;V	F,a8;a7:A	c,E
C E,r0+16(FP)
g(f)
a8:A	c,E
C E,r0+16(FP)
g(f)
a9:A	H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn20303(SB),$96-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
A	32(E),R;I$624,H,U;D	U,U;C(R)(U),F;M	F,a0;A	c,E;Q	a9;a0:I$628,H,U;D	U,U;C(R)(U),U;M	U,a1;A	c,E;Q	a9;a1:P$16,L;AE	a2;A	c,E;Q	a9;a2:M	J,a3;A	c,E;Q	a9;a3:M	K,a4;A	c,E;Q	a9;a4:I$80,H,Y;D	Y,Y;Z(R)(Y),Y;AK$2,Y,a5;A	c,E;Q	a9;a5:
A	E,m+0(FP)
A$16777217,S;P	S,L;AE	aa
C	G,l2+16(FP)
C	L,l5+28(FP)
I$640,H,S;D	S,S;I$32,H,X;C(R)(S),R;V	R,a6;AA	56(E),(Y,S);y	S,R;AE	ae;I	R<<4,Y,R;AA(R),(R,z);A	Ty9(SB),H;y	H,R;k	ad;A(z),R;A	J,H;A	L,G;A	U,J;A	X,L;O(R)
A	m+0(FP),R
C	40(R),U;M	U,ab;A	32(R),H;Q	a8;a6:I$624,H,H;AD$1,Y,$1,R;A	J,G;A	K,F;A	L,J;A	R,L;A	X,K;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;O ·gcasmFwdFn20297(SB);C 40a,E
A	m+0(FP),R
C	40(R),U;M	U,ab;V	E,a7;A	c,E;Q	a9;a7:A	32(R),H;a8:
C	l2+16(FP),K
D	K,K
C	l5+28(FP),G
C	G,(H)(K);A$1,E;a9:
C E,r0+32(FP)
g(f)
aa:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,ab;A$9122595,H;A$201,K;A$8666991,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,ab;A$57,H;A$148,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;V	J,ac;ab:A	c,E
C E,r0+32(FP)
g(f)
ac:A	c,E
C E,r0+32(FP)
g(f)
ad:A	R,E;A	Ty3(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);Ah$0

TEXT ·Fn20413(SB),$128-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;A	F,112a;I$224,H,J;D	J,J;A	J,104a;C(F)(J),L;V	L,a3
C	G,l2+16(FP)
C	L,80a;I	L,H,R;A$16,U;W	L,U,U;I$208,R,R;P	U,G;AT	a1;V	U,a0
C	K,l1+12(FP)
A	R,H;A	U,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),G
A	112a,F;A	104a,J;C	80a,L;a0:I$208,H,R;I$24,H,U;D	U,U;C(F)(U),U;D	U,Y;I	Y>>2,U,Y;I$28,H,S;D	S,S;C(F)(S),S;D	S,X;I	X>>2,S,X;I$32,H,d;D	d,d;C(F)(d),d;D	d,j;I	j>>2,d,j;I$16,H,n;D	n,n;C(F)(n),l;I$12,H,v;D	v,v;C(F)(v),r;I$8,H,AG;D	AG,AG;C(F)(AG),AM;I$4,H,AP;D	AP,AP;C(F)(AP),AU;D	H,AV;A	AV,96a;C(F)(AV),Aa;I$20,H,Am;D	Am,Am;C(F)(Am),Am;I$220,H,z;D	z,z;D(F)(z),z;I$216,H,f;D	f,f;D(F)(f),f;D	R,R;C(F)(R),R;I	R,Aa,Aa;I$212,H,E;D	E,E;D(F)(E),E;W	L,K,K;I	G,L,L;D	X,G;D	j,J;D	S,S;D	U,U;D	Am,H;D	AU,AU;I	E,AU,AU;D	AM,AM;I	f,AM,AM;D	r,r;I	z,r,r;D	Aa,z;Av	U,z,f;Av	S,z,E;D	Y,AV;D	d,d;Av	z,d,d;I$16,K,K;W$16,L,L;P	Aa,R;AF	HI,R;D	R,R;I	AU,R,R;I	R>>32,AM,AM;I	AM>>32,r,r;I	r>>32,l,l;I$1,l,l;s$4294967295,R,R;s$4294967295,AM,AM;s$4294967295,r,r;Av	J,R,AU;An	z,AU,H,AU;An	AM,AU,G,AU;An	AV,AU,r,AU;Ag	Y,l,Y;An	R,f,H,AV;An	AM,AV,J,AV;An	r,AV,G,AV;I	AU>>32,AV,AV;Ag	X,l,X;An	R,E,U,Aa;An	AM,Aa,H,Aa;An	r,Aa,J,J;Ag	j,l,j;An	R,d,S,R;An	AM,R,U,R;An	H,R,r,R;D	Y,U;I	U,AV,U;D	X,Y;I	Y,J,J;I	U>>32,J,J;D	j,Y;I	Y,R,R;I	J>>32,R,R;Aj$32,R,Y;Au	l,Y,Am,Y;D	Y,S;s$-4,Y,X;I	S>>2,X,S;I	S,AU,X;AS	S,X,d;AS	S,AU,S;AL	d,S,S;AS	S,X,S;D	S,S;I	S>>31,U,S;BIC	S,U,U;D	U,U;I	U>>31,J,U;BIC	U,J,J;D	J,J;I	J>>31,R,J;BIC	J,R,R;D	R,R;s$3,Y,Y;I	R>>31,Y,R;C	R,(F)(n);C	J,(F)(v);C	U,(F)(AG);C	S,(F)(AP);A	96a,J;C	X,(F)(J)
A	m+0(FP),E
C	l0+8(FP),H
A	104a,J;A	L,G;Q	a3;a1:V	G,a2;A	R,H;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
C	l2+16(FP),G
A	112a,F;A	104a,J;C	80a,L;a2:I	G,L,E;C	E,(F)(J)
g(f)
a3:P$16,G;AT	a4;C	G,72a;C	K,76a;I$24,H,L;D	L,L;C(F)(L),L;D	L,R;I$28,H,U;D	U,U;C(F)(U),U;D	U,Y;I	Y>>2,U,Y;I$32,H,S;D	S,S;C(F)(S),S;D	S,X;I	X>>2,S,X;I$16,H,d;D	d,d;I$12,H,j;D	j,j;I$8,H,n;D	n,n;I$4,H,l;D	l,l;A	l,96a;D	H,v;A	v,88a;I$20,H,r;D	r,r;C(F)(r),r;s$-16,G,AG;C	AG,84a;I	R>>2,L,R;C(F)(d),AM;C(F)(j),AP;C(F)(n),AU;C(F)(l),AV;C(F)(v),Aa;D	Y,Am;D	X,z;D	U,U;D	L,L;D	r,f;Q	a7;a4:s$15,G,G;M	G,a5;C	c,(F)(J)
g(f)
a5:C	G,68a;I$208,H,H;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);A	104a,F;C	68a,J;A	112a,L;C	J,(L)(F)
g(f)
a6:I$16,K,K
C	l0+8(FP),H
C	72a,G;A	J,AM;A	l,AU;A	AV,Aa;A	104a,J;A	96a,l;A	v,AV;A	88a,v;a7:I$12,K,E;D	E,E;D(F)(E),E;I$8,K,J;D	J,J;D(F)(J),J;D	K,H;C(F)(H),H;I	Aa,H,Aa;I$4,K,G;D	G,G;D(F)(G),G;W$16,AG,AG;D	AV,AV;I	G,AV,AV;D	AU,AU;I	J,AU,J;D	AP,AP;I	E,AP,AP;D	Aa,AU;Av	L,AU,E;Av	U,AU,G;D	R,v;D	S,l;Av	AU,l,l;P	Aa,H;AF	HI,Aa;D	Aa,Aa;I	AV,Aa,AV;I	AV>>32,J,J;I	J>>32,AP,AP;I	AP>>32,AM,AM;I$1,AM,AM;s$4294967295,AV,AV;s$4294967295,J,J;s$4294967295,AP,AP;Av	z,AV,Aa;An	AU,Aa,f,AU;An	Am,AU,J,AU;An	v,AU,AP,v;Ag	R,AM,AU;An	AV,E,f,Aa;An	z,Aa,J,Aa;An	AP,Aa,Am,Aa;I	v>>32,Aa,Aa;Ag	Y,AM,E;An	AV,G,L,H;An	f,H,J,H;An	AP,H,z,H;Ag	X,AM,G;An	AV,l,U,l;An	L,l,J,J;An	f,J,AP,J;D	AU,l;I	l,Aa,l;D	E,AP;I	AP,H,AP;I	l>>32,AP,AP;D	G,AU;I	AU,J,J;I	AP>>32,J,J;Aj$32,J,AU;Au	AM,AU,r,AM;D	AM,AU;s$-4,AM,AV;I	AU>>2,AV,AU;I	AU,v,AV;AS	AU,AV,Aa;AS	AU,v,v;AL	Aa,v,v;AS	v,AV,v;D	v,v;I	v>>31,l,v;BIC	v,l,l;D	l,l;I	l>>31,AP,l;BIC	l,AP,AP;D	AP,AP;I	AP>>31,J,AP;BIC	AP,J,J;D	J,J;s$3,AM,AM;I	J>>31,AM,J;P$15,AG;AQ	a6;C	J,(F)(d);C	AP,(F)(j);C	l,(F)(n);A	96a,L;C	v,(F)(L);A	88a,L;C	AV,(F)(L);C	84a,L;C	76a,R;I	R,L,K
A	m+0(FP),E
C	l0+8(FP),H
C	72a,G;A	104a,J;Q	a4

TEXT ·Fn20544(SB),$80-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
C	80(E),R;C	96(E),U;W	U,R,U;P$65536,U;AW	a0;O Hp16(SB);Q	a8;a0:
A	E,m+0(FP)
A	32(E),U;W$32,R,R;C	R,80(E);I$80,H,R;D	R,R;Z(U)(R),R;AI$3,R,a3;P	F,L;AQ	a2;I$112,H,R;D	R,R;C(U)(R),R;I$4,R,R;D	R,R;C(U)(R),R;AA	56(E),(U,Y);y	Y,R;AE	a7;I	R<<4,U,R;AA(R),(R,z);A	Ty6(SB),U;y	U,R;k	a6
C	G,l2+16(FP)
C	L,l5+28(FP)
A(z),R;A	J,G;A	L,F;O(R)
A	m+0(FP),J
C	40(J),L;M	L,a5;V	E,a1;A	32(J),H
C	l2+16(FP),K
D	K,K
C	l5+28(FP),G
C	G,(H)(K);A$1,E;Q	a4;a1:A	J,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a5;A$9125473,H;A$550,K;A$8667116,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a5;A$57,H;A$102,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;M	L,a5;A	c,E;Q	a4;a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a5;A$9125473,H;A$545,K;A$8667116,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a5;A$57,H;A$106,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;M	L,a5;A	c,E;Q	a4;a3:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a5;A$9125473,H;A$540,K;A$8667116,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a5;A$57,H;A$114,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;M	L,a5;A	c,E;a4:C	80(J),H;I$32,H,H;C	H,80(J)
C E,r0+32(FP)
g(f)
a5:A	c,E
C E,r0+32(FP)
g(f)
a6:A	R,E;A	U,H;A	Ty3(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn20594(SB),$112-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;I$224,H,J;D	J,J;A	J,88a;C(F)(J),L;A$128,R;W	L,R,U;P	U,G;Ad	a3
A	E,m+0(FP)
C	H,l0+8(FP)
V	L,a1
C	K,l1+12(FP)
C	G,l2+16(FP)
C	L,80a;V	U,a0;I	L,H,F;I$96,F,H;A	U,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	l0+8(FP),H
A$128,R;a0:I$96,H,K;A	R,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn20595(SB)
A	m+0(FP),E
A	32(E),F;A	88a,J;C	c,(F)(J)
C	l1+12(FP),L
C	80a,R;W	R,L,L
C	l2+16(FP),U
I	R,U,R;I$128,L,K;W$128,R,G
C	l0+8(FP),H
A$128,R;a1:P$129,G;AE	a2;A	c,L;Q	a3;a2:C	K,76a;s$127,G,F;P$0,F;w	NE,F,R,F;C	F,72a;W	F,G,G;C	G,68a;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn20595(SB)
A	m+0(FP),E
A	32(E),F;A	88a,J;C(F)(J),L;C	68a,R;C	76a,U;I	U,R,K
C	l0+8(FP),H
C	72a,G;a3:V	G,a4;C	G,84a;A	F,96a;I	L,H,F;I$96,F,H;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	84a,G;A	96a,F;A	88a,J;a4:C(F)(J),H;I	G,H,H;C	H,(F)(J);A$1,E
C E,r0+24(FP)
g(f)

TEXT ·Fn20618(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,72a;W$80,J,L;C	L,80(E);I$544,H,L;D	L,L;C(F)(L),L;I$12,H,R;D	R,R;A	R,80a;P$128,L;A$9369073,L;A$9376737,U;w	EQ,L,U,L;A$9369171,U;A$9380536,Y;w	EQ,U,Y,U;P$0,K;w	NE,L,U,K;C(F)(R),L;V	L,a1;C	K,76a;A	L,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn18072(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a3;A	32(G),F;V	E,a0;A	80a,L;A	F,J;A	G,F;Q	a2;a0:A	G,E
C	l0+8(FP),H
C	76a,K;a1:D	H,J;C(F)(J),J;I$4,H,L;D	L,L;C(F)(L),G;A	J,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18003(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;A	32(F),J;A	80a,L;C	E,(J)(L);V	E,a4;a2:C	72a,R;W$48,R,G;W$36,R,U;D	U,U;A$-4294967292,Y;A	Y,(J)(U);W$40,R,U;D	U,U
C	l0+8(FP),Y
I$548,Y,S;C	S,(J)(U);W$44,R,U;D	U,U;A$2,S;C	S,(J)(U);D	G,U;A$8762882,S;C	S,(J)(U);W$68,R,U;W$52,R,S;D	S,S;C	c,(J)(S);W$60,R,X;D	X,X;A	c,(J)(X);D	U,U;A	c,(J)(U);C(J)(S),U;W$12,R,S;D	S,S;C	U,(J)(S);A(J)(X),U;W$20,R,S;D	S,S;A	U,(J)(S);W$68,R,U;D	U,U;A(J)(U),U;W$28,R,R;D	R,R;A	U,(J)(R);I$8,Y,R;D	R,R;C(J)(R),H;C(J)(L),K;A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17987(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,a5;a3:A	c,E
C E,r0+16(FP)
g(f)
a4:A	c,E;a5:C	72a,H;C	H,80(F)
C E,r0+16(FP)
g(f)

TEXT ·Fn20757(SB),$80-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
q(E),Af;M	H,a0;A	c,H;Q	a6;a0:M	K,a1;A	c,H;Q	a6;a1:P$224,G;u	a2;A	c,H;Q	a6;a2:A	32(E),F;D	K,J;A(F)(J),J;A$3564091342038583379,L;y	L,J;u	a3;A	c,H;Q	a6;a3:I$8,K,J;D	J,J;C(F)(J),J;I$212,H,L;D	L,L;C(F)(L),L;P	J,L;u	a4;A	c,H;Q	a6;a4:I$12,K,J;D	J,J;C(F)(J),J;P$127,J;AQ	a5;C	J,68a;I$208,H,L;D	L,L;C	J,(F)(L);I$16,K,J;D	J,J;A(F)(J),J;D	H,L;A	J,(F)(L);I$24,K,J;D	J,J;A(F)(J),J;I$8,H,L;D	L,L;A	J,(F)(L);I$32,K,J;D	J,J;A(F)(J),J;I$16,H,L;D	L,L;A	J,(F)(L);I$40,K,J;D	J,J;A(F)(J),J;I$24,H,L;D	L,L;A	J,(F)(L);I$48,K,J;D	J,J;A(F)(J),J;I$32,H,L;D	L,L;A	J,(F)(L);I$56,K,J;D	J,J;A(F)(J),J;I$40,H,L;D	L,L;A	J,(F)(L);I$64,K,J;D	J,J;A(F)(J),J;I$48,H,L;D	L,L;A	J,(F)(L);I$72,K,J;D	J,J;A(F)(J),J;I$56,H,L;D	L,L;A	J,(F)(L);I$80,K,J;D	J,J;A(F)(J),J;I$64,H,L;D	L,L;A	J,(F)(L);I$88,K,J;D	J,J;A(F)(J),J;I$72,H,L;D	L,L;A	J,(F)(L);I$80,H,H;I$96,K,K;A$128,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	68a,F;P$127,F;a5:AF	LS,H;a6:A	H,E
C E,r0+24(FP)
g(f)

TEXT ·Fn20872(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;I$4,K,L;D	L,L;C(J)(L),L;V	L,a0;A	L,H;A$400,K;A$9129270,G;A$456,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18843(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a5;A	32(J),L
C	l0+8(FP),R
I$4,R,U;D	U,U;C	E,(L)(U);V	E,a7;A	J,E;A	R,H
C	l1+12(FP),K
A	L,J;a0:I$8,K,L;D	L,L;C(J)(L),L;M	L,a1;I$12,K,F;D	F,F;C(J)(F),F;I$12,H,L;D	L,L;C	F,(J)(L);I$8,H,F;D	F,F;C(J)(F),F;M	F,a2;I$16,H,H;D	H,H;A	c,(J)(H);A$1,E
C E,r0+16(FP)
g(f)
a1:A	L,H;A$400,K;A$9129270,G;A$461,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18843(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a5;A	32(J),F
C	l0+8(FP),L
I$8,L,R;D	R,R;C	E,(F)(R);V	E,a4
C	l1+12(FP),R
I$12,R,R;D	R,R;C(F)(R),R;I$12,L,U;D	U,U;C	R,(F)(U);A	J,E;a2:A$400,H;A$9129270,K;A$471,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a5;A	32(F),H
C	l0+8(FP),K
I$16,K,G;D	G,G;C	E,(H)(G);M	E,a3;A	c,E
C E,r0+16(FP)
g(f)
a3:I$20,K,K;D	K,K;A$400,G;C	G,(H)(K);A$1,E
C E,r0+16(FP)
g(f)
a4:I$4,L,L;D	L,L;A	L,64a;C(F)(L),H;A	J,E;A$9129270,K;A$463,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;V	J,a6;a5:A	c,E
C E,r0+16(FP)
g(f)
a6:A	32(F),H;A	64a,K;C	c,(H)(K);A	c,E
C E,r0+16(FP)
g(f)
a7:A	c,E
C E,r0+16(FP)
g(f)

TEXT ·Fn20881(SB),$144-44
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),R
C l7+36(FP),U
A	32(E),U;A	U,128a;C	80(E),Y;C	Y,100a;W$96,Y,S;C	S,108a;C	S,80(E);D	H,X;A	X,120a;C(U)(X),d;I$144,d,d;D	d,d;C(U)(d),d;I$36,d,j;D	j,j;I$16,H,n;D	n,n;I$12,d,d;D	d,d;C(U)(j),j;C	j,96a;C(U)(n),n;C	n,116a;C(U)(d),d;C	d,112a;V	d,a0;A	S,H;A	d,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
C	l6+32(FP),R
A	128a,U;C	100a,Y;C	108a,S;A	120a,X;C	112a,d;C	96a,j;C	116a,n;a0:V	d,a1;I	d,Y,F;W$96,F,H;A	G,K;A	d,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	116a,n;a1:I$32,n,H;A	c,K;A$76,G;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB);C	116a,H;I$108,H,F;D	F,F;A$32,J;A	128a,L;C	J,(L)(F);I$24,H,F;D	F,F;A$6620516960021240235,J;A	J,(L)(F);I$16,H,F;D	F,F;A$-7276294671082564993,J;A	J,(L)(F);I$8,H,F;D	F,F;A$-6534734903820487822,J;A	J,(L)(F);D	H,F;A$-4942790177982912921,J;A	J,(L)(F)
A	m+0(FP),E
C	l1+12(FP),K
C	112a,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn20708(SB);C 32a,E
A	m+0(FP),E
C	116a,H
C	l2+16(FP),K
C	112a,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn20708(SB);C 32a,E
A	m+0(FP),E
C	116a,H
C	l3+20(FP),K
C	112a,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn20708(SB);C 32a,E
A	m+0(FP),E
C	116a,H
C	l4+24(FP),K
C	l5+28(FP),G
A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn20708(SB);C 32a,E;C	100a,F;C	112a,J;I	J<<1,F,F;W$96,F,H
A	m+0(FP),E
C	116a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn20710(SB);C 24a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;M	E,a2;A	c,G;Q	a3;a2:C	112a,L;I	L,L,L;A	32(F),R;A	120a,U;C(R)(U),U;I$156,U,U;D	U,U;C(R)(U),J;I$32,L,L;A	F,E
C	l6+32(FP),H
C	96a,K;C	108a,G;A	L,F;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn19397(SB);C 40a,E
A	m+0(FP),L
C	40(L),R;M	R,a4;P$0,E;AF	EQ,G;A	L,F;a3:C	G,104a;A	F,E;C	108a,H;A$96,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18832(SB)
A	m+0(FP),G
C	40(G),F;V	F,a5;a4:A	c,E
C E,r0+40(FP)
g(f)
a5:C	100a,H;C	H,80(G);C	104a,E
C E,r0+40(FP)
g(f)

TEXT ·Fn20887(SB),$144-44
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),R
C l7+36(FP),U
A	32(E),U;A	U,128a;C	80(E),Y;C	Y,100a;W$128,Y,S;C	S,108a;C	S,80(E);D	H,X;A	X,120a;C(U)(X),d;I$144,d,d;D	d,d;C(U)(d),d;I$36,d,j;D	j,j;I$16,H,n;D	n,n;I$12,d,d;D	d,d;C(U)(j),j;C	j,96a;C(U)(n),H;C	H,116a;C(U)(d),d;C	d,112a;V	d,a0;A	S,H;A	d,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	116a,H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
C	l6+32(FP),R
A	128a,U;C	100a,Y;C	108a,S;A	120a,X;C	112a,d;C	96a,j;a0:V	d,a1;I	d,Y,F;W$128,F,H;A	G,K;A	d,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	116a,H
C	l1+12(FP),K
A	128a,U;C	112a,d;a1:I$56,H,F;D	F,F;A$6620516959819538809,J;A	J,(U)(F);I$48,H,F;D	F,F;A$2270897969802886507,J;A	J,(U)(F);I$40,H,F;D	F,F;A$-7276294671716946913,J;A	J,(U)(F);I$32,H,F;D	F,F;A$5840696475078001361,J;A	J,(U)(F);I$24,H,F;D	F,F;A$-6534734903238641935,J;A	J,(U)(F);I$16,H,F;D	F,F;A$4354685564936845355,J;A	J,(U)(F);I$8,H,F;D	F,F;A$-4942790177534073029,J;A	J,(U)(F);D	H,F;A$7640891576956012808,J;A	J,(U)(F);I$64,H,F;D	F,F;A	c,(U)(F);I$72,H,F;D	F,F;A	c,(U)(F);I$208,H,F;D	F,F;A$274877906944,J;A	J,(U)(F);A	d,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn20717(SB);C 32a,E
A	m+0(FP),E
C	116a,H
C	l2+16(FP),K
C	112a,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn20717(SB);C 32a,E
A	m+0(FP),E
C	116a,H
C	l3+20(FP),K
C	112a,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn20717(SB);C 32a,E
A	m+0(FP),E
C	116a,H
C	l4+24(FP),K
C	l5+28(FP),G
A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn20717(SB);C 32a,E;C	100a,F;C	112a,J;I	J<<1,F,F;W$128,F,H
A	m+0(FP),E
C	116a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn20715(SB);C 24a,E;M	E,a2
A	m+0(FP),L
A	c,G;Q	a3;a2:C	112a,L;I	L,L,L
A	m+0(FP),E
A	32(E),R;A	120a,U;C(R)(U),U;I$160,U,U;D	U,U;C(R)(U),J;I$64,L,F
C	l6+32(FP),H
C	96a,K;C	108a,G;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn19397(SB);C 40a,E
A	m+0(FP),L
C	40(L),R;M	R,a4;P$0,E;AF	EQ,G;a3:C	G,104a;A	L,E;C	108a,H;A$128,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18832(SB)
A	m+0(FP),G
C	40(G),F;M	F,a4;C	100a,H;C	H,80(G);C	104a,E
C E,r0+40(FP)
g(f)
a4:A	c,E
C E,r0+40(FP)
g(f)

TEXT ·Fn20919(SB),$112-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),L;C	L,92a;W$128,L,H;C	H,100a;C	H,80(E);A	F,J;A	G,F;A	K,G;A$128,K;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn20929(SB);C 40a,E
A	m+0(FP),L
C	40(L),R;M	R,a1;V	E,a0;A	32(L),G;C	92a,F
C	l0+8(FP),H
A	c,E;Q	a4;a0:A	c,E;Q	a2;a1:A	c,E
C E,r0+24(FP)
g(f)
a2:C	E,96a;A	L,E;C	100a,H;A$128,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn18832(SB)
A	m+0(FP),G
C	40(G),F;M	F,a1;C	92a,H;C	H,80(G);C	96a,E
C E,r0+24(FP)
g(f)
a3:I$1,E,E;I$4,H,H;a4:I	E,F,J;W$128,J,J;D	J,J;Z(G)(J),J;A	J,R;AD$5,R,$1,U;D	R,Y;W	Y>>7,U,U;AD$4,R,$1,Y;I	U,Y,U;Ar$25,J,$8,Y;C	Y,Y;I	Y->31,U,U;At$31,U,$1,Y;I$2,H,S;D	S,S;s$1,J,X;Ar$28,J,$8,d;C	d,d;I	d->31,X,X;Ar$29,J,$8,J;C	J,J;I	J->31,X,J;AD$1,R,$1,R;I	J,R,J;At$31,J,$1,R;A$3329,X;s	X,Y,Y;I	U,Y,U;AO	U,(G)(S);s	X,R,R;I	R,J,J;D	H,R;AO	J,(G)(R);P$127,E;k	a3;A$1,E;Q	a2

TEXT ·Fn20936(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;W$16,G,F;A	32(E),J;C	F,80(E);V	H,a0;V	K,a2;D	K,L;C(J)(L),J;V	J,a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,68a;C	F,84a;A	c,L;Q	a4;a0:A	c,H;a1:C	G,80(E);A	H,E
C E,r0+16(FP)
g(f)
a2:A$1,H;Q	a1;a3:A	R,J;A	L,K;A	E,L;A	F,E;a4:C	J,76a;C	K,80a;C	L,72a;A$8594220,H;A	J,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;V	E,a5;C	72a,E;Q	a6;a5:C	72a,E;M	E,a9;C	80a,E;a6:
A	m+0(FP),F
A	32(F),J;C	80a,L;I$20,L,L;D	L,R;C(J)(R),R;M	R,a3;C	68a,L;W$4,L,R;D	R,R
C	l0+8(FP),U
I$4,U,U;C	U,(J)(R);M	E,a7;A	F,E;A	L,G;Q	a2;a7:W$4,L,K;A	E,H;A$256,G;A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18912(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,aa;V	E,a8;A	F,E;C	68a,G;Q	a2;a8:A	F,E;C	68a,G;A	c,H;Q	a1;a9:
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,aa;A$9108784,H;A$38,K;A$8672261,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,aa;A	32(E),J;C	84a,F;D	F,L;C	76a,R;C	R,(J)(L);A$57,H;A$252,K;A$9040380,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;V	L,ab;aa:A	c,E
C E,r0+16(FP)
g(f)
ab:A	J,E;C	68a,G;A	c,H;Q	a1

TEXT ·Fn21020(SB),$128-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),L;C	80(E),R;C	R,92a;W$16,R,U;C	U,80(E);D	H,U;A	U,112a;C(L)(U),U;W$4,R,Y;D	Y,Y;A	Y,104a;C	U,(L)(Y);W$4,R,H;A	c,G;A	c,F;A$1,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn20003(SB);C 40a,E
A	m+0(FP),L
C	40(L),R;M	R,a7;M	E,a0;A	c,E;Q	a9;a0:A	32(L),K;D	E,G;C(K)(G),K;P$408,K;u	a1;P$1172,K;k	a6;a1:C	E,100a;A	E,H;A	L,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;P$408,E;u	a2;A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a7;A$9119184,H;A$79,K;A$8481629,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a7;A$6,H;A$142,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),J;M	J,a7;A	c,G;Q	a4;a2:A	K,E;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn18580(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;M	E,a3;A	K,E;A	c,G;Q	a4;a3:A	32(K),G;I$28,E,F;D	F,F;C(G)(F),J;I$1,J,L;C	L,(G)(F);P$0,J;w	GT,E,c,G;A	K,E;a4:C	G,96a;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn18570(SB)
A	m+0(FP),K
C	40(K),G;M	G,a7;C	96a,E;M	E,a5;A	K,L;A	c,E;Q	a9;a5:A	32(K),H;A	104a,G;C(H)(G),G;A	112a,F;C	G,(H)(F);A	K,L;Q	a9;a6:A	E,H;A	L,E;A E,8a;C H,16a;O ·gcasmFwdFn18570(SB)
A	m+0(FP),K
C	40(K),G;V	G,a8;a7:A	c,E
C E,r0+24(FP)
g(f)
a8:A	K,L;A	c,E;a9:C	92a,H;C	H,80(L)
C E,r0+24(FP)
g(f)

TEXT ·Fn21043(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;W$16,G,F;A	32(E),J;C	F,80(E);V	H,a0;V	K,a2;D	K,L;C(J)(L),J;V	J,a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,68a;C	F,84a;A	c,L;Q	a4;a0:A	c,H;a1:C	G,80(E);A	H,E
C E,r0+16(FP)
g(f)
a2:A$1,H;Q	a1;a3:A	R,J;A	L,K;A	E,L;A	F,E;a4:C	J,76a;C	K,80a;C	L,72a;A$8594220,H;A	J,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;V	E,a5;C	72a,E;Q	a6;a5:C	72a,E;M	E,a9;C	80a,E;a6:
A	m+0(FP),F
A	32(F),J;C	80a,L;I$20,L,L;D	L,R;C(J)(R),R;M	R,a3;C	68a,L;W$4,L,R;D	R,R
C	l0+8(FP),U
I$4,U,U;C	U,(J)(R);M	E,a7;A	F,E;A	L,G;Q	a2;a7:W$4,L,K;A	E,H;A$256,G;A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18912(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,aa;V	E,a8;A	F,E;C	68a,G;Q	a2;a8:A	F,E;C	68a,G;A	c,H;Q	a1;a9:
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,aa;A$9111073,H;A$38,K;A$8673071,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,aa;A	32(E),J;C	84a,F;D	F,L;C	76a,R;C	R,(J)(L);A$57,H;A$252,K;A$9040380,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;V	L,ab;aa:A	c,E
C E,r0+16(FP)
g(f)
ab:A	J,E;C	68a,G;A	c,H;Q	a1

TEXT ·Fn21074(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;W$16,G,F;A	32(E),J;C	F,80(E);V	H,a0;V	K,a2;D	K,L;C(J)(L),J;V	J,a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,68a;C	F,84a;A	c,L;Q	a4;a0:A	c,H;a1:C	G,80(E);A	H,E
C E,r0+16(FP)
g(f)
a2:A$1,H;Q	a1;a3:A	R,J;A	L,K;A	E,L;A	F,E;a4:C	J,76a;C	K,80a;C	L,72a;A$8594220,H;A	J,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;V	E,a5;C	72a,E;Q	a6;a5:C	72a,E;M	E,a9;C	80a,E;a6:
A	m+0(FP),F
A	32(F),J;C	80a,L;I$20,L,L;D	L,R;C(J)(R),R;M	R,a3;C	68a,L;W$4,L,R;D	R,R
C	l0+8(FP),U
I$4,U,U;C	U,(J)(R);M	E,a7;A	F,E;A	L,G;Q	a2;a7:W$4,L,K;A	E,H;A$256,G;A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18912(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,aa;V	E,a8;A	F,E;C	68a,G;Q	a2;a8:A	F,E;C	68a,G;A	c,H;Q	a1;a9:
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,aa;A$9108843,H;A$38,K;A$8672292,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,aa;A	32(E),J;C	84a,F;D	F,L;C	76a,R;C	R,(J)(L);A$57,H;A$252,K;A$9040380,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;V	L,ab;aa:A	c,E
C E,r0+16(FP)
g(f)
ab:A	J,E;C	68a,G;A	c,H;Q	a1

TEXT ·Fn21081(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;W$16,G,F;A	32(E),J;C	F,80(E);V	H,a0;V	K,a2;D	K,L;C(J)(L),J;V	J,a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,68a;C	F,84a;A	c,L;Q	a4;a0:A	c,H;a1:C	G,80(E);A	H,E
C E,r0+16(FP)
g(f)
a2:A$1,H;Q	a1;a3:A	R,J;A	L,K;A	E,L;A	F,E;a4:C	J,76a;C	K,80a;C	L,72a;A$8594220,H;A	J,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;V	E,a5;C	72a,E;Q	a6;a5:C	72a,E;M	E,a9;C	80a,E;a6:
A	m+0(FP),F
A	32(F),J;C	80a,L;I$20,L,L;D	L,R;C(J)(R),R;M	R,a3;C	68a,L;W$4,L,R;D	R,R
C	l0+8(FP),U
I$4,U,U;C	U,(J)(R);M	E,a7;A	F,E;A	L,G;Q	a2;a7:W$4,L,K;A	E,H;A$256,G;A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18912(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,aa;V	E,a8;A	F,E;C	68a,G;Q	a2;a8:A	F,E;C	68a,G;A	c,H;Q	a1;a9:
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,aa;A$9111008,H;A$38,K;A$8673034,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,aa;A	32(E),J;C	84a,F;D	F,L;C	76a,R;C	R,(J)(L);A$57,H;A$252,K;A$9040380,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;V	L,ab;aa:A	c,E
C E,r0+16(FP)
g(f)
ab:A	J,E;C	68a,G;A	c,H;Q	a1

TEXT ·Fn21104(SB),$80-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),K;I$8,H,L;D	L,L;I$12,H,R;D	R,R;I$16,H,U;D	U,U;C(K)(L),L;C(K)(R),R;C(K)(U),U;V	G,a0;V	L,a0;V	R,a0;M	U,a1;a0:D	J,H;A$-1,G;C	G,(K)(H);D	F,H;C	c,(K)(H);A$1,E
C E,r0+32(FP)
g(f)
a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,l3+20(FP)
C	J,l4+24(FP)
A E,8a;O ·gcasmFwdFn17051(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a3;M	E,a2;A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a3;A$9118415,H;A$572,K;A$8569863,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A$57,H;A$524301,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;M	J,a3;A	c,E
C E,r0+32(FP)
g(f)
a2:C	E,68a;I$8,E,K;A	H,E
C	l0+8(FP),H
A E,8a;T(H,K),16a;O ·gcasmFwdFn18235(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a3;A	32(G),H;C	68a,K;D	K,F;C	E,(H)(F);P$0,E;AH	a5;A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a3;A$9118415,H;A$579,K;A$8569863,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A$57,H;A$524301,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),J;M	J,a3;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn17052(SB)
A	m+0(FP),K
C	40(K),K;V	K,a4;a3:A	c,E
C E,r0+32(FP)
g(f)
a4:A	c,E
C E,r0+32(FP)
g(f)
a5:
C	l3+20(FP),G
D	G,G;C	K,(H)(G)
C	l4+24(FP),K
D	K,K;A$16,G;C	G,(H)(K);A$1,E
C E,r0+32(FP)
g(f)

TEXT ·Fn21488(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;M	K,a0;A	c,E;Q	a5;a0:M	H,a1;A	c,E;Q	a5;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	32(E),G;I$4,H,F;D	F,F;C(G)(F),F;I$8,F,J;D	J,J;I$8,K,K;D	K,K;I$44,F,F;D	F,F;C(G)(F),H;C(G)(J),F;C	F,72a;C(G)(K),K;C	K,68a;A E,8a;C H,16a;O ·gcasmFwdFn17281(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;V	E,a6;C	E,76a;C	72a,H;V	H,a2;C	68a,G;V	G,a2;A	E,F;A	K,E;A	G,K;A	F,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17771(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;V	E,a3;A	F,K;a2:A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a7;A$9129421,H;A$155,K;A$8569735,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a7;A$57,H;A$203,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),J;M	J,a7;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn17285(SB)
A	m+0(FP),K
C	40(K),K;M	K,a7;A	c,E
C E,r0+16(FP)
g(f)
a3:A	F,E;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn17285(SB)
A	m+0(FP),E
C	40(E),K;M	K,a7;A	32(E),K
C	l1+12(FP),G
I$28,G,F;D	F,F;C(K)(F),J;I$1,J,L;C	L,(K)(F);P$0,J;AH	a4;A	c,E;Q	a5;a4:
C	l0+8(FP),G
I$8,G,G;D	G,G;A	G,80a;C(K)(G),H;A E,8a;C H,16a;O ·Fn17726(SB)
A	m+0(FP),K
C	40(K),G;M	G,a7;A	32(K),H;A	80a,K
C	l1+12(FP),G
C	G,(H)(K);A$1,E;a5:
C E,r0+16(FP)
g(f)
a6:A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a7;A$9129421,H;A$148,K;A$8569735,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a7;A$57,H;A$524291,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),J;V	J,a8;a7:A	c,E
C E,r0+16(FP)
g(f)
a8:A	c,E
C E,r0+16(FP)
g(f)

TEXT ·Fn21566(SB),$128-12
N
A m+0(FP),E
C l0+8(FP),H
q(E),Af;V	H,a0
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),K;D	H,G;A	G,112a;I$8,H,F;D	F,F;C(K)(F),H;C(K)(G),K;C	K,76a;A E,8a;C H,16a;O ·gcasmFwdFn18459(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),J
C	l0+8(FP),L
I$32,L,R;D	R,R;C(J)(R),H;I$36,L,L;D	L,L;A	L,104a;C(J)(L),K;A$9130889,G;A$158,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),J;M	J,a1;A	32(E),J
C	l0+8(FP),L
I$24,L,R;D	R,R;C(J)(R),H;I$28,L,L;D	L,L;A	L,96a;C(J)(L),K;A$9130889,G;A$159,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),J;M	J,a1;A	32(E),J
C	l0+8(FP),L
I$16,L,R;D	R,R;C(J)(R),H;I$20,L,L;D	L,L;A	L,88a;C(J)(L),K;A$9130889,G;A$160,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),J;M	J,a1;A	32(E),J
C	l0+8(FP),L
I$40,L,R;D	R,R;C(J)(R),H;I$44,L,L;D	L,L;A	L,80a;C(J)(L),K;A$9130889,G;A$161,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),J;M	J,a1;A	32(E),F
C	l0+8(FP),H
I$4,H,J;D	J,J;I$52,H,L;D	L,L;I$12,H,R;D	R,R;A	c,(F)(R);A	104a,U;A	c,(F)(U);A	96a,U;A	c,(F)(U);A	88a,U;A	c,(F)(U);A	c,(F)(J);A	80a,J;A$4294967296,U;A	U,(F)(J);A	112a,J;C	76a,Y;C	Y,(F)(J);A	U,(F)(L);A$32,J;C	J,(F)(R);A$9130889,K;A$148,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;M	F,a1;a0:
g(f)
a1:
g(f)

TEXT ·Fn21585(SB),$112-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;C	80(E),G;C	G,64a;W$32,G,G;C	G,80(E);D	H,G;A	G,96a;I$32,H,H;C	H,72a;C(K)(G),K;C	K,76a;A E,8a;C H,16a;O ·gcasmFwdFn20067(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),F
C	l0+8(FP),J
I$12,J,J;D	J,J;C(F)(J),H;A$9135365,K;A$131,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),J
C	l0+8(FP),L
I$4,L,R;D	R,R;C(J)(R),H;I$8,L,L;D	L,L;A	L,88a;C(J)(L),K;A$9135365,G;A$133,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),J;M	J,a3;A	32(E),K;A	96a,G;A	c,(K)(G)
C	l0+8(FP),F
I$40,F,J;D	J,J;A	J,96a;A	c,(K)(J);I$32,F,L;D	L,L;A	c,(K)(L);I$24,F,L;D	L,L;A	L,80a;A	c,(K)(L);I$16,F,F;D	F,F;A	c,(K)(F);A	88a,F;A	c,(K)(F);C	76a,F;C	F,(K)(G);M	F,a0;A	c,K;Q	a1;a0:I$4,F,G;D	G,G;C(K)(G),K;a1:C	K,68a;A$9420218,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	64a,K;W$20,K,G
A	m+0(FP),F
A	32(F),J;W$4,K,L;D	L,L;A$-1,R;C	R,(J)(L);W$8,K,L;D	L,L;C	E,(J)(L);W$12,K,L;D	L,L;A$9420218,R;C	R,(J)(L);W$16,K,K;D	K,K;A$4,L;C	L,(J)(K);D	G,K;A$8464842,L;C	L,(J)(K);A	F,E;C	72a,H;A	G,K;A	c,G;C	68a,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn20070(SB);C 32a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;V	E,a2;A	32(K),E;Q	a5;a2:A	K,E;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn20067(SB)
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:
g(f)
a4:A	32(K),E;a5:A	96a,H;C	c,(E)(H);A	80a,H;A$2048,G;A	G,(E)(H);C	64a,E;C	E,80(K)
g(f)

TEXT ·Fn2160(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,68a;W$16,F,J;C	J,80(E);I$28,H,L;D	L,L;C(G)(L),L;V	L,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;V	K,a4;Q	a1;a0:
C	K,l1+12(FP)
C	J,92a;I$16,H,H;D	H,H;C(G)(H),H;W$8,H,H;D	H,H;C(G)(H),H;C	H,80a;A E,8a;O ·gcasmFwdFn1921(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a1;C	E,84a;A	32(H),G;C	80a,F;D	F,F;A	F,96a;C(G)(F),F;I$12,F,F;D	F,F;D(G)(F),K;A	E,G;A	H,E;A	G,H;A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn1924(SB)
A	m+0(FP),E
C	40(E),G;M	G,a1;A	32(E),G;A	96a,F;C(G)(F),F;I$8,F,J;D	J,J;C(G)(J),J;V	J,a2;C	J,76a;D	F,F;C(G)(F),F;C	F,72a;A	F,H;Q	a5;a1:
g(f)
a2:C	84a,H;M	H,a3
C	l1+12(FP),H
I$8,H,H;D	H,H;A$1,K;C	K,(G)(H);A	E,H;Q	a4;a3:A E,8a;C H,16a;O ·gcasmFwdFn1992(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a1;A	32(K),H
C	l1+12(FP),G
I$8,G,F;D	F,F;A$776,J;C	J,(H)(F);D	G,G;C	E,(H)(G);A	K,H;a4:C	68a,E;C	E,80(H)
g(f)
a5:I$8,F,L;D	L,L;Z(G)(L),L;V	L,a6;C	F,88a;I$16,F,K;A	F,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn2003(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a1;A	32(G),F;C	68a,J;W$8,J,J;D	J,J;A$776,L;C	L,(F)(J);C	92a,K;D	K,J;C	E,(F)(J);A	G,E;C	84a,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn1929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a1;C	92a,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),G;C	72a,H;C	88a,F;C	76a,J;a6:I$32,F,F;I	J<<5,H,L;P	F,L;AQ	a5;Q	a2

TEXT ·Fn21627(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;W$16,G,F;A	32(E),J;C	F,80(E);V	H,a0;V	K,a2;D	K,L;C(J)(L),L;V	L,a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,68a;C	F,84a;A	c,R;Q	a4;a0:A	c,H;a1:C	G,80(E);A	H,E
C E,r0+16(FP)
g(f)
a2:A$1,H;Q	a1;a3:A	L,K;A	U,L;a4:D	L,U;Z(J)(U),U;P$115,U;k	a6;C	L,80a;C	K,72a;C	R,76a;I$1,L,K;A$8873217,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;V	E,a5;A	G,E
C	l0+8(FP),H
C	72a,K;C	68a,G;A	F,J;C	76a,R;C	84a,F;Q	a6;a5:C	76a,E;M	E,a8;A	G,E
C	l0+8(FP),H
C	72a,K;C	68a,G;A	F,J;A	K,R;C	84a,F;a6:I$20,K,L;D	L,U;C(J)(U),U;M	U,a3;V	R,a2;I$4,H,G;D	G,G;C(J)(G),G;I$8,G,G;D	G,G;C(J)(G),K;A	R,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn18902(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a9;V	E,a7;A	G,E;C	68a,G;Q	a2;a7:A	G,E;C	68a,G;A	c,H;Q	a1;a8:A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a9;A$9111752,H;A$179,K;A$8674455,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,a9;A	32(E),J;C	84a,F;D	F,L;C	80a,R;C	R,(J)(L);A$57,H;A$252,K;A$9040380,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;V	L,aa;a9:A	c,E
C E,r0+16(FP)
g(f)
aa:A	J,E;C	68a,G;A	c,H;Q	a1

TEXT ·Fn217(SB),$80-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;C	80(E),L;C	L,68a;W$32,L,F;C	F,80(E);I$28,H,R;D	R,R;C(J)(R),R;I$24,H,U;D	U,U;Z(J)(U),U;A	·_consts(SB),Y;C(J)(Y),Y;W$28,L,S;D	S,S;C	Y,(J)(S);D	F,Y;W$4,L,S;C	S,(J)(Y);W$24,L,Y;D	Y,Y;W$8,L,S;C	S,(J)(Y);W$20,L,Y;D	Y,Y;W$12,L,L;C	L,(J)(Y);I$16,H,J;P$8,U;w	EQ,J,c,K;A	R,H;A$8603560,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a1;AJ$1,E;u	a3;A	32(J),L;C	68a,R;W$4,R,U;D	U,U;C(L)(U),U;D	U,U;C(L)(U),U;W$8,U,Y;D	Y,Y;C(L)(Y),G;M	G,a0;I$16,U,K;D	K,K;C(L)(K),H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn195(SB)
A	m+0(FP),K
C	40(K),G;M	G,a1;A	K,J;Q	a3;a0:W$8,R,U;D	U,U;C(L)(U),H;W$12,R,R;D	R,R;C(L)(R),K;I$212,G,R;D	R,R;C(L)(R),L;P$0,L;AF	NE,F;A	J,E;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn169(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;V	L,a2;a1:
g(f)
a2:A	32(J),H
C	l1+12(FP),K
D	K,G;C	E,(H)(G);I$4,E,E;D	E,E;C(H)(E),E;s$64,E,E;I$8,K,K;D	K,K;P$0,E;A$6,E;A$262,G;w	NE,E,G,E;C	E,(H)(K);a3:C	68a,E;C	E,80(J)
g(f)

TEXT ·Fn21706(SB),$80-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),L;P$8192,K;k	a0;I$68,G,R;D	R,R;C(L)(R),R;M	R,a0;A	c,E;Q	a8;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
D	H,K;A	K,64a;C(L)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn18343(SB)
A	m+0(FP),E
C	40(E),K;M	K,a6;A	32(E),K;A	64a,G;C	c,(K)(G)
C	l2+16(FP),G
I$76,G,G;D	G,G;A	G,56a;C(K)(G),K;P$0,K;A$9368451,K;A$9364157,G;w	NE,K,G,H;A E,8a;C H,16a;O ·gcasmFwdFn18701(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),G
C	l0+8(FP),H
I$36,H,F;D	F,F;C	E,(G)(F);V	E,a9;I$32,H,F;D	F,F;A$9286569,J;C	J,(G)(F)
C	l2+16(FP),F
I$80,F,J;D	J,J;C(G)(J),L;I$1,L,R;C	R,(G)(J);P$0,L;AR	a7;A	64a,J;C	F,(G)(J)
C	l3+20(FP),E
V	E,a5;I$76,E,J;D	J,J;C(G)(J),J;A	56a,L;C(G)(L),L;P	J,L;u	a1;A	c,E;Q	a8;a1:I$72,E,J;D	J,J;C(G)(J),J;I$72,F,F;D	F,F;C(G)(F),F;P	J,F;u	a2;A	c,E;Q	a8;a2:
C	l1+12(FP),F
P$4096,F;k	a3;I$68,E,J;D	J,J;C(G)(J),J;M	J,a3;A	c,E;Q	a8;a3:I$4,H,F;D	F,F;A	F,64a;C(G)(F),H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn18343(SB)
A	m+0(FP),E
C	40(E),K;M	K,a6;A	32(E),G;A	64a,F;C	c,(G)(F)
C	l3+20(FP),J
I$80,J,L;D	L,L;C(G)(L),R;I$1,R,U;C	U,(G)(L);P$0,R;AR	a4;C	J,(G)(F)
C	l0+8(FP),H
A	E,K;Q	a5;a4:A	c,E;Q	a8;a5:I$20,H,F;D	F,F
C	l1+12(FP),J
C	J,(G)(F);A	K,E
C	l4+24(FP),K
A E,8a;T(H,K),16a;O ·gcasmFwdFn21698(SB);C 24a,E
A	m+0(FP),G
C	40(G),G;V	G,a8;a6:A	c,E
C E,r0+32(FP)
g(f)
a7:A	c,E;a8:
C E,r0+32(FP)
g(f)
a9:A$-2,E
C E,r0+32(FP)
g(f)

TEXT ·Fn21791(SB),$80-12
N
A m+0(FP),E
C l0+8(FP),H
q(E),Af;V	H,a0
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),J;I$72,H,L;D	L,L;C(J)(L),L;I$76,H,R;D	R,R;C(J)(R),K;A	L,H;A$9121902,G;A$1387,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),J;M	J,a1;A	32(E),K
C	l0+8(FP),G
I$68,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn17755(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),K
C	l0+8(FP),G
I$24,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),K
C	l0+8(FP),G
I$28,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),K
C	l0+8(FP),G
I$32,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),K
C	l0+8(FP),G
I$36,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),K
C	l0+8(FP),G
I$40,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),F
C	l0+8(FP),J
I$4,J,J;D	J,J;C(F)(J),H;A$9121902,K;A$1394,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a1;A	32(E),F
C	l0+8(FP),J
I$20,J,J;D	J,J;C(F)(J),H;A$9121902,K;A$1395,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a1;A	32(E),F
C	l0+8(FP),J
I$12,J,J;D	J,J;C(F)(J),H;A$9121902,K;A$1396,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a1;A	32(E),F
C	l0+8(FP),J
I$8,J,J;D	J,J;C(F)(J),H;A$9121902,K;A$1397,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a1;A	32(E),F
C	l0+8(FP),J
I$48,J,J;D	J,J;C(F)(J),H;A$9121902,K;A$1398,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a1;A	32(E),F
C	l0+8(FP),J
I$44,J,J;D	J,J;C(F)(J),H;A$9121902,K;A$1399,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),F;M	F,a1
C	l0+8(FP),H
A$9121902,K;A$1400,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),F;M	F,a1;a0:
g(f)
a1:
g(f)

TEXT ·Fn21870(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;W$16,G,F;A	32(E),J;C	F,80(E);V	H,a2;W$8,G,L;D	L,L;A	c,(J)(L);V	K,a1;D	K,L;C(J)(L),J;V	J,a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,68a;C	F,84a;A	c,L;Q	a5;a0:A$1,H;Q	a3;a1:A$1,H;Q	a3;a2:A	c,H;a3:C	G,80(E);A	H,E
C E,r0+16(FP)
g(f)
a4:A	J,K;A	L,J;A	E,L;A	G,E;a5:C	J,76a;C	K,80a;C	L,72a;A$8438167,H;A	J,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;V	E,a6;C	72a,E;Q	a7;a6:C	72a,E;M	E,a9;C	80a,E;a7:
A	m+0(FP),G
A	32(G),F;C	80a,J;I$20,J,J;D	J,L;C(F)(L),L;M	L,a4;C	68a,J;W$12,J,L;D	L,L;C	E,(F)(L);M	E,a8;A	G,E;A	J,G;A$1,H;Q	a3;a8:W$12,J,K;A	G,E
C	l0+8(FP),H
A E,8a;T(H,K),16a;O ·gcasmFwdFn21871(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,aa;A	E,H;A	G,E;C	68a,G;Q	a3;a9:
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,aa;A$9109628,H;A$273,K;A$8676014,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,aa;A	32(E),J;C	84a,F;D	F,L;C	76a,R;C	R,(J)(L);A$57,H;A$252,K;A$9040380,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;V	L,ab;aa:A	c,E
C E,r0+16(FP)
g(f)
ab:A	J,E;C	68a,G;A	c,H;Q	a3

TEXT ·Fn221(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,84a;W$16,F,J;C	J,80(E);I$28,H,L;D	L,L;C(G)(L),L;P$1,L;k	a4
C	K,l1+12(FP)
C	J,100a;I$56,H,L;D	L,L;Z(G)(L),L;I$48,H,R;P$6,L;k	a0;D	R,L;C(G)(L),L;Q	a1;a0:
C	H,l0+8(FP)
C	R,96a;A	R,H;A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a7;V	E,a3;A	32(G),K
C	l0+8(FP),H
A	E,L;A	K,G
A	m+0(FP),E
a1:C	L,92a;I$16,L,K;D	K,K;I$16,H,F;D	F,F;C(G)(F),H;C(G)(K),K;C	K,80a;A E,8a;C H,16a;O ·gcasmFwdFn132(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;C	E,88a;A	32(K),J;C	84a,L;W$8,L,L;D	L,L;A$776,R;C	R,(J)(L);C	100a,H;D	H,L;C	E,(J)(L);C	92a,J;I$20,J,J;A	K,E;A	J,K;C	80a,G;A$1,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn219(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a7;V	E,a2;A	32(J),E
C	l1+12(FP),H
I$8,H,K;D	K,K;A$776,G;C	G,(E)(K);D	H,H;C	88a,K;C	K,(E)(H);Q	a6;a2:A	J,E;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),G;M	G,a7;A	K,J;Q	a6;a3:A	G,E;A$9,H;A$1,K;A$4,G;C	96a,F;Q	a5;a4:A$1,H;A	H,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;M	G,a7;A$1,H;A	c,K;A	c,G;A	c,F;a5:A	F,J;A	G,F;A	c,G;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),R;M	R,a7;A	L,J;a6:C	84a,E;C	E,80(J)
g(f)
a7:
g(f)

TEXT ·Fn22200(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$140,H,G;D	G,G;D	H,H;C(K)(G),G;C(K)(H),H;V	H,a0;D	H,H;C(K)(H),H;P$1,H;k	a1;a0:A	c,E;Q	a3;a1:A	c,E
C E,r0+16(FP)
g(f)
a2:I$4,E,E;a3:I	G,E,H;I$16,H,F;D	F,F;Z(K)(F),F;M	F,a7;I$17,H,F;D	F,F;Z(K)(F),F;M	F,a6;I$18,H,F;D	F,F;Z(K)(F),F;M	F,a5;I$19,H,H;D	H,H;Z(K)(H),H;M	H,a4;P$60,E;k	a2;A	c,E;Q	aa;a4:A	c,E;Q	a8;a5:A	c,E;Q	a8;a6:A	c,E;Q	a8;a7:A	c,E;a8:
C E,r0+16(FP)
g(f)
a9:I$4,E,E;aa:I	G,E,H;I$80,H,F;D	F,F;Z(K)(F),F;M	F,ae;I$81,H,F;D	F,F;Z(K)(F),F;M	F,ad;I$82,H,F;D	F,F;Z(K)(F),F;M	F,ac;I$83,H,H;D	H,H;Z(K)(H),H;M	H,ab;P$60,E;k	a9;A$1,E;Q	a8;ab:A	c,E;Q	a8;ac:A	c,E;Q	a8;ad:A	c,E;Q	a8;ae:A	c,E;Q	a8

TEXT ·Fn22231(SB),$128-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
A	32(E),R;C	80(E),U;C	U,104a;W$80,U,Y;C	Y,80(E);I$12,H,Y;D	Y,Y;C(R)(Y),Y;P$16384,Y;k	a6
C	H,l0+8(FP)
C	G,l2+16(FP)
M	K,a2;I$340,H,K;D	K,K;C(R)(K),K;M	K,a0;A	c,H;Q	a9;a0:I$8,H,K;D	K,K;C(R)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn18216(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;A	32(K),G
C	l0+8(FP),F
I$336,F,F;D	F,F;C(G)(F),H;V	H,a1;C	E,100a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn18082(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;A	32(K),G;C	100a,E;a1:
C	l2+16(FP),H
D	H,H;C	E,(G)(H);A	K,E;C	104a,U;A$1,H;Q	a9;a2:
C	K,l1+12(FP)
C	F,l3+20(FP)
I$340,H,F;D	F,F;A	F,112a;C(R)(F),H;A	J,K;A	L,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17992(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;P$0,E;AH	a3;A	F,E;C	104a,U;A	c,H;Q	a9;a3:A	32(F),J;C	104a,L;W$68,L,R;D	R,R;C	c,(J)(R);A	112a,U;C(J)(U),H;M	H,a4;A	F,E;A	L,U;A	c,H;Q	a9;a4:A	R,112a;W$64,L,K;C	K,108a;W$68,L,G;A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17994(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;M	E,a5;A	F,E;C	104a,U;A	c,H;Q	a9;a5:A	32(F),R;A	112a,U;C(R)(U),L;A	F,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	108a,J;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;O ·gcasmFwdFn22232(SB);C 40a,E
A	m+0(FP),R
C	40(R),U;M	U,a7;C	104a,U;A	E,H;A	R,E;Q	a9;a6:A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;O ·gcasmFwdFn22232(SB);C 40a,E
A	m+0(FP),R
C	40(R),U;V	U,a8;a7:A	c,E
C E,r0+32(FP)
g(f)
a8:C	104a,U;A	E,H;A	R,E;a9:C	U,80(E);A	H,E
C E,r0+32(FP)
g(f)

TEXT ·Fn22605(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;W$16,G,F;A	32(E),J;C	F,80(E);V	H,a0;V	K,a2;D	K,L;C(J)(L),J;V	J,a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,68a;C	F,84a;A	c,L;Q	a4;a0:A	c,H;a1:C	G,80(E);A	H,E
C E,r0+16(FP)
g(f)
a2:A$1,H;Q	a1;a3:A	R,J;A	L,K;A	E,L;A	F,E;a4:C	J,76a;C	K,80a;C	L,72a;A$8908572,H;A	J,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;V	E,a5;C	72a,E;Q	a6;a5:C	72a,E;M	E,a9;C	80a,E;a6:
A	m+0(FP),F
A	32(F),J;C	80a,L;I$20,L,L;D	L,R;C(J)(R),R;M	R,a3;C	68a,L;W$4,L,R;D	R,R
C	l0+8(FP),U
I$4,U,U;C	U,(J)(R);M	E,a7;A	F,E;A	L,G;Q	a2;a7:W$4,L,K;A	E,H;A$32,G;A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18912(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,aa;V	E,a8;A	F,E;C	68a,G;Q	a2;a8:A	F,E;C	68a,G;A	c,H;Q	a1;a9:
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,aa;A$9110949,H;A$38,K;A$8673003,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),F;M	F,aa;A	32(E),J;C	84a,F;D	F,L;C	76a,R;C	R,(J)(L);A$57,H;A$252,K;A$9040380,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),J
C	40(J),L;V	L,ab;aa:A	c,E
C E,r0+16(FP)
g(f)
ab:A	J,E;C	68a,G;A	c,H;Q	a1

TEXT ·Fn22909(SB),$128-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),L;I$36,H,R;D	R,R;D	H,U;I$124,H,Y;D	Y,Y;C(L)(R),R;C	R,88a;C(L)(U),H;C	H,92a;C(L)(Y),U;V	U,a4;A	Y,112a;I$88,H,U;D	U,U;A	U,104a;Z(L)(U),S;I$1,S,S;q	S,(L)(U);A	·_consts+904(SB),S;C(L)(S),S;V	S,a0;AA	56(E),(G,F);A	S,J;y	F,J;AE	ac;I	J<<4,G,G;AA(G),(G,z);A	Ty10(SB),F;y	F,G;k	ab;A(z),H;O(H)
A	m+0(FP),E
C	40(E),H;M	H,a6;A	32(E),L;C	92a,H;C	88a,R;A	104a,U;A	112a,Y;a0:I$292,H,S;D	S,S;C(L)(S),X;M	X,a1;A	S,96a;A E,8a;C H,16a;O ·gcasmFwdFn22928(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),L;A	96a,R;C	E,(L)(R);V	E,a2;A	112a,Y;A	E,X;A	K,E;a1:C(L)(Y),K;A	X,H;A$-1,G;A$1,F;A$-1,J;A E,8a;T(H,K),16a;A G,24a;T(F,J),32a;O ·gcasmFwdFn22917(SB);C 40a,E
A	m+0(FP),E
C	40(E),L;M	L,a6;A	32(E),L;A	E,K;a2:A	·_consts+912(SB),G;C(L)(G),G;V	G,a3;AA	56(K),(F,J);y	J,G;AE	aa;I	G<<4,F,G;AA(G),(E,z);A	Ty10(SB),H;y	H,E;k	a9;A(z),H;A	K,E;O(H)
A	m+0(FP),H
C	40(H),K;M	K,a6;A	32(H),L;a3:A	104a,H;Z(L)(H),K;W$1,K,K;q	K,(L)(H);C	92a,H;C	88a,R;Q	a8;a4:I$292,H,K;D	K,K;C(L)(K),K;V	K,a8;I$17,K,G;D	G,G;Z(L)(G),G;A$144,F;AN	F,G;k	a5;I$16,K,K;D	K,K;A$1,G;AO	G,(L)(K);Q	a8;a5:A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn22918(SB)
A	m+0(FP),K
C	40(K),G;V	G,a7;a6:A	c,E
C E,r0+16(FP)
g(f)
a7:A	32(K),L;C	92a,H;C	88a,R;a8:I$68,H,K;D	K,K;A$-1,G;C	G,(L)(K);I$64,H,H;D	H,H;C	R,(L)(H);A	R,E
C E,r0+16(FP)
g(f)
a9:A	Ty3(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);Ah$0

TEXT ·Fn22939(SB),$80-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;I$4,H,J;D	J,J;C(F)(J),J;C	J,68a;D	H,L;C(F)(L),L;I$4,J,R;D	R,R;C	L,(F)(R);I$12,J,L;D	L,L;C(F)(L),L;I$56,L,R;D	R,R;I$72,L,L;D	L,L;C(F)(L),H;I$20,H,L;D	L,L;I$28,H,U;D	U,U;Z(F)(U),U;C(F)(R),R;C	R,64a;C(F)(L),L;AI$2,U,a0;I$28,L,U;D	U,U;C(F)(U),U;I$24,H,Y;D	Y,Y;C(F)(Y),Y;P	U,Y;Ad	a2;a0:I$44,L,U;D	U,U;C(F)(U),U;M	U,a9;I$156,L,U;D	U,U;C(F)(U),U;I$168,L,L;D	L,L;C(F)(L),F;P	U,F;AE	a1;A E,8a;C H,16a;O ·gcasmFwdFn22943(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;A	32(K),H;Q	a5;a1:A E,8a;C H,16a;O ·gcasmFwdFn22944(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;A	32(K),H;Q	a5;a2:I$104,L,L;D	L,L;C(F)(L),L;V	L,a7;A E,8a;C H,16a;O ·gcasmFwdFn22942(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:A	c,E
C E,r0+24(FP)
g(f)
a4:A	32(K),H;a5:V	E,a6;A	E,U;Q	a9;a6:
C	l1+12(FP),K
C	l2+16(FP),G
C	68a,J;C	64a,R;A	H,F;a7:I	K<<2,R,H;I$36,H,H;D	H,H;Ak$16,G,L;AS	L,G,L;A$4278255360,R;s	R,L,L;Ak$8,G,R;AS	L>>8,R,L;C	L,(F)(H);P$7,K;u	a8;A	c,U;Q	a9;a8:I$18,J,H;D	H,H;q	G,(F)(H);A	c,U;a9:A	U,E
C E,r0+24(FP)
g(f)

TEXT ·Fn22955(SB),$48-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;D	H,J;C(F)(J),L;V	L,a0
A	E,m+0(FP)
A	J,32a;Q	a1;a0:
g(f)
a1:I$44,L,R;D	R,R;I$12,L,U;D	U,U;C(F)(U),U;I$8,U,Y;D	Y,Y;C(F)(Y),S;C(F)(R),R;P	S,L;k	a2;C	R,(F)(Y);a2:I$40,L,Y;D	Y,Y;C(F)(Y),Y;M	Y,a3;I$4,U,S;D	S,S;C	R,(F)(S);M	R,a4;I$41,U,R;D	R,R;A$2,Y;q	Y,(F)(R);D	U,R;C	c,(F)(R);Q	a6;a3:I$44,Y,S;D	S,S;C	R,(F)(S);V	R,a5;a4:I$40,R,R;D	R,R;C	Y,(F)(R);A$2,Y;Q	a6;a5:D	U,R;C	Y,(F)(R);A$2,Y;a6:I$28,L,R;D	R,R;AB(F)(R),S;s$65520,S,S;AL$1,S,S;AO	S,(F)(R);I$32,L,R;D	R,R;A(F)(R),R;CBNZ	R,a7;I$40,U,R;D	R,R;Z(F)(R),R;V	R,a7;I$52,U,R;D	R,R;D	L,L;A	·_consts+920(SB),U;C(F)(U),U;AA	56(E),(S,X);C(F)(R),H;C(F)(L),K;y	X,U;AE	aa;I	U<<4,S,F;AA(F),(F,z);A	Ty5(SB),L;y	L,F;k	a9;A(z),F;A	c,G;O(F)
A	m+0(FP),E
C	40(E),F;M	F,a8;A	32(E),F;A	32a,J;A$2,Y;a7:C(F)(J),L;M	L,a1;Q	a0;a8:
g(f)
a9:A	F,E;A	L,H;A	Ty3(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);Ah$0

TEXT ·Fn22989(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;I$16,H,J;D	J,J;AB(F)(J),L;A$18,R;AN	R,L;u	a7
A	E,m+0(FP)
A	J,88a;AI$10,L,a3;D	H,R;A	R,80a;C(F)(R),U;I$12,H,Y;D	Y,Y;A	Y,72a;C(F)(Y),S;I	U,S,U;P$0,U;AH	a0;AI$4,L,a3;A$1,U;a0:
C	H,l0+8(FP)
A	U,K;A$1,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn22914(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a5;V	E,a1;A$7,E;Q	a8;a1:A	32(F),J;A	80a,L;C(J)(L),G;V	G,a2;A	J,96a
C	l0+8(FP),L
I$8,L,L;D	L,L;C(J)(L),L;A	72a,R;C(J)(R),J;I	L,J,H;A	F,E;A	c,K;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB)
A	m+0(FP),F
A	96a,J;A	80a,L;a2:A	72a,K;C(J)(K),G;C(J)(L),R;I	G,R,G;C	G,(J)(K);A	88a,K;AB(J)(K),G;A$63999,R;s	G,R,L;AO	L,(J)(K);A	F,E
C	l0+8(FP),H
A	J,F;A	K,J;a3:I$24,H,K;D	K,K;C(F)(K),K;V	K,a4;I$8,H,K;D	K,K;C(F)(K),K;I$32,H,G;D	G,G;C(F)(G),G;P	K,G;u	a7;a4:A E,8a;C H,16a;O ·gcasmFwdFn22990(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;V	G,a6;a5:A	c,E
C E,r0+16(FP)
g(f)
a6:M	E,a8;A	32(K),F;A	88a,H;AB(F)(H),L;A	H,J;a7:A$49151,H;s	L,H,H;AO	H,(F)(J);A	c,E;a8:
C E,r0+16(FP)
g(f)

TEXT ·Fn2300(SB),$192-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),v;C	80(E),r;W$16,r,Y;C	Y,80(E);W$4,r,AG;D	AG,AG;C	c,(v)(AG);W$8,r,AG;D	AG,AG;C	c,(v)(AG);W$12,r,AG;D	AG,AG;A$1,AM;C	AM,(v)(AG);W$14,r,AG;D	AG,AG;AO	c,(v)(AG);D	Y,AG;AO	c,(v)(AG);D	H,AG;C(v)(AG),AM;I$12,AM,AP;D	AP,AP;C(v)(AP),AP;P	AM,AP;k	a0;A	c,H;Q	a7;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	r,160a;C	Y,172a;A	AG,176a;A	c,J;Q	a2;a1:
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	172a,Y;A	AG,AP;A	r,v;A	E,J
A	m+0(FP),E
C	160a,r;a2:C	AP,168a;C	J,164a;D	AP,AG;C(v)(AG),AG;I$4,AP,AM;D	AM,AM;C(v)(AM),v;W$14,r,S;W$4,r,X;W$8,r,d;W$12,r,j;A	c,J;A	G,L;A	F,R;A	c,U;A	c,n;A	c,l;A	v,G;A	K,F;A	AG,K;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;T(R,U),40a;T(Y,S),48a;T(X,d),56a;T(j,n),64a;C l,72a;O ·gcasmFwdFn2301(SB);C 80a,E
A	m+0(FP),v
C	40(v),r;M	r,a8;AJ$1,E;u	a6;A	32(v),r;M	E,a3
C	l0+8(FP),H
C	164a,E;Q	a4;a3:
C	l0+8(FP),H
I$40,H,AG;D	AG,AG;Z(r)(AG),AG;AI$5,AG,a5;a4:C	168a,AG;I$12,AG,AG;D	AG,AG;C(r)(AG),AG;A	176a,AM;C(r)(AM),AP;P	AG,AP;k	a1;C	160a,r;A	E,H;A	v,E;Q	a7;a5:C	160a,r;A	E,H;A	v,E;Q	a7;a6:C	160a,r;A	E,H;A	v,E;a7:C	r,80(E);A	H,E
C E,r0+24(FP)
g(f)
a8:A	c,E
C E,r0+24(FP)
g(f)

TEXT ·Fn23149(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	ag;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;W$32,G,G;C	G,80(E);I$24,H,G;D	G,G;I$16,H,J;D	J,J;Z(F)(J),L;C(F)(G),R;V	L,a4;A	·_consts+928(SB),L;C(F)(L),F;AA	56(E),(L,U);y	U,F;AE	af;I	F<<4,L,F;AA(F),(F,z);A	Ty2(SB),L;y	L,F;k	ae;A	G,64a;A	J,56a;A(z),K;A	R,H;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a8;A	32(K),G;AI$31,E,a2;A	·_consts+304(SB),F;C(G)(F),F;P$44,F;k	a1
C	l0+8(FP),H
Q	a3;a1:
C	l0+8(FP),H
I$20,H,J;D	J,J;C	F,(G)(J);Q	a3;a2:A	56a,F;q	c,(G)(F)
C	l0+8(FP),H
a3:A	64a,J;C(G)(J),R;Q	a5;a4:A	E,K;A	F,G;a5:V	R,a7;A	·_consts+936(SB),F;C(G)(F),F;V	F,a6;A	·_consts+944(SB),F;C(G)(F),G;AA	56(K),(F,J);y	J,G;AE	ad;I	G<<4,F,G;AA(G),(E,z);A	Ty2(SB),G;y	G,E;k	ac;C	R,52a;A(z),G;A	K,E;A	R,H;O(G)
A	m+0(FP),K
C	40(K),G;M	G,a8;A	32(K),G;A	·_consts+960(SB),F;C(G)(F),J;W	E,J,J;C	J,(G)(F);A	·_consts+968(SB),F;C(G)(F),J;W$1,J,J;C	J,(G)(F)
C	l0+8(FP),H
C	52a,R;a6:A	·_consts+952(SB),F;C(G)(F),G;AA	56(K),(F,J);y	J,G;AE	ab;I	G<<4,F,G;AA(G),(E,z);A	Ty8(SB),G;y	G,E;k	aa;A(z),G;A	K,E;A	R,H;O(G)
A	m+0(FP),E
C	40(E),K;M	K,a8
C	l0+8(FP),H
A	E,K;a7:A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn23124(SB)
A	m+0(FP),K
C	40(K),G;V	G,a9;a8:A	c,E
C E,r0+16(FP)
g(f)
a9:C	80(K),H;I$32,H,H;C	H,80(K);A	c,E
C E,r0+16(FP)
g(f)
aa:A	G,H;A	Ty3(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	G,H;A	Ty3(SB),K;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	F,E;A	L,H;A	Ty3(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:Q	ag

TEXT ·Fn23764(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	K,F;Z(G)(F),F;P$118,F;k	a1;I$8,K,K;D	K,K;C(G)(K),K;D	K,F;Z(G)(F),F;V	F,a0;I$20,H,J;D	J,J;AB(G)(J),J;P$0,J;A$95,L;A$63,R;w	NE,L,R,L;A$37,R;A$42,U;w	NE,R,U,R;A	c,E;Q	a4;a0:A	c,E;Q	a2;a1:A	c,E
C E,r0+16(FP)
g(f)
a2:I$24,H,H;D	H,H;C(G)(H),K;P	K,E;AR	a1;C	E,(G)(H);Q	a1;a3:A	K,F;A	U,K;a4:I$1,K,U;M	J,a5;P$91,F;u	a6;a5:D	U,K;Z(G)(K),K;P	R,F;AF	NE,Y;P	L,F;AF	NE,F;s	F,Y,F;I	E,F,E;Q	a9;a6:I$1,K,F;D	F,F;Z(G)(F),F;V	F,a8;I$2,K,U;Q	a8;a7:I$1,U,U;a8:D	U,K;Z(G)(K),K;V	K,a9;P$93,K;k	a7;a9:M	K,a3;Q	a2

TEXT ·Fn23963(SB),$112-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
q(E),Af;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn22857(SB);C 16a,E
A	m+0(FP),K
C	40(K),G;M	G,a1;V	E,a0;A$7,E;Q	a7;a0:C	76a,G;I$1,G,G;C	G,80a;D	G,G;I$48,G,H;A	H,88a;A	K,E;STP(E,H),8a;O ·gcasmFwdFn22859(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	40(K),F;V	F,a2;a1:A	c,E
C E,r0+32(FP)
g(f)
a2:M	E,a3;A$7,E;Q	a7;a3:C	E,84a;A	G,96a;A	88a,H;V	H,a4;A	H,G;A	E,H;A	K,E;A	c,K;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB);C	84a,E
A	m+0(FP),K
A	96a,G;a4:I$48,E,H;D	E,F;C	H,(G)(F);C	76a,F;AJ$1,F;u	a5;A	K,E
C	l1+12(FP),K
C	80a,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	84a,E;A	96a,G;a5:I$40,E,H;D	H,H
C	l4+24(FP),K
C	K,(G)(H);I$4,E,H;D	H,H
C	l2+16(FP),K
C	K,(G)(H)
C	l0+8(FP),H
I$44,H,K;D	K,K;I$44,E,F;D	F,F;C(G)(K),J;C	E,(G)(K);C	J,(G)(F);M	J,a6;I$48,H,H;D	H,H;C	E,(G)(H);a6:
C	l3+20(FP),H
I$8,H,K;D	K,K;C(G)(K),K;I$20,E,F;D	F,F;C	K,(G)(F);D	H,H;A(G)(H),H;I$12,E,K;D	K,K;A	H,(G)(K);I$36,E,H;D	H,H;A$15689,K;C	K,(G)(H);I$28,E,H;D	H,H;A$15687,K;C	K,(G)(H);I$32,E,H;D	H,H;A$15688,K;C	K,(G)(H);A	c,E;a7:
C E,r0+32(FP)
g(f)

TEXT ·Fn24012(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$24,H,G;D	G,G;C(K)(G),G;I$52,G,G;D	G,G;C(K)(G),G;M	G,a7;a0:
A	E,m+0(FP)
I$20,H,G;D	G,G;C(K)(G),H;D	H,G;A	G,80a;C(K)(G),F;D	F,F;C(K)(F),F;I$40,F,F;D	F,F;I$8,H,J;D	J,J;A(K)(F),F;A	F,64a;C(K)(J),L;V	L,a1;C	H,60a;A	J,72a;A E,8a;C H,16a;O ·gcasmFwdFn24026(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;A	32(K),G;M	E,a6;A	72a,F;C	c,(G)(F);A	K,E;C	60a,H;A	G,K;a1:I$4,H,G;D	G,G;C(K)(G),H;C	H,56a;A E,8a;C H,16a;O ·gcasmFwdFn24014(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K;C	56a,G;I$52,G,F;D	F,F;C(K)(F),H;M	H,a2;I$44,G,H;D	H,H;C(K)(H),H;Q	a5;a2:C	c,(K)(F);A E,8a;C H,16a;O ·gcasmFwdFn23062(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:A	c,E
C E,r0+16(FP)
g(f)
a4:A	32(K),K;C	56a,G;I$44,G,F;D	F,F;C(K)(F),F;P$0,F;w	NE,F,E,H;a5:I$44,G,G;D	G,G;C	c,(K)(G);A	K,G;A	H,E;a6:A	80a,H;C(G)(H),H;D	H,H;C(G)(H),H;I$40,H,H;D	H,H;A	64a,K;A	K,(G)(H)
C E,r0+16(FP)
g(f)
a7:I$24,G,F;D	F,F;C(K)(F),F;P$1,F;k	a8;D	G,F;C(K)(F),F;P	F,H;k	a8;I$60,G,F;D	F,F;C(K)(F),J;AL$32,J,J;C	J,(K)(F);a8:I$4,G,G;D	G,G;C(K)(G),G;M	G,a7;Q	a0

TEXT ·Fn2415(SB),$96-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C	80(E),G;C	G,76a;A$4128,F;W	F,G,G;C	G,84a;C	G,80(E);A	K,H;A$9836296,K;A E,8a;T(H,K),16a;O ·Fn37992(SB);C 24a,E
A	m+0(FP),G
A	32(G),F
C	l1+12(FP),J
I	E,J,L;D	L,R;Z(F)(R),R;P$0,R;w	NE,L,c,L;V	L,a0;A	c,H;Q	a9;a0:
C	l3+20(FP),E
V	E,a1;D	E,L;Z(F)(L),L;M	L,a3;a1:
C	l2+16(FP),L
W$4094,L,L;A$4097,R;AJ	R,L;AE	a2;A	c,H;Q	a9;a2:C	84a,L;D	L,R;C	J,(F)(R);C	76a,J;W$4096,J,H;A	G,E;A$4096,K;A$9834883,G;A	L,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11086(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a7;A	32(J),L;Q	a6;a3:
C	l4+24(FP),F
C	l2+16(FP),L
I	L,F,F;W$4093,F,F;A$4097,L;AJ	L,F;AE	a4;A	c,H;Q	a9;a4:A	E,H;A$9836296,K;A	G,E;A E,8a;T(H,K),16a;O ·Fn37992(SB);C 24a,E
A	m+0(FP),G
A	32(G),F
C	l3+20(FP),J
I	E,J,L;D	L,R;Z(F)(R),R;P$0,R;w	NE,L,c,L;V	L,a5;A	c,H;Q	a9;a5:C	76a,L;A$4108,R;W	R,L,R;D	R,R;C	J,(F)(R);A$4112,J;W	J,L,R;D	R,R
C	l1+12(FP),U
C	U,(F)(R);W$4096,L,H;W	J,L,F;A	G,E;A$4096,K;A$9834667,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11086(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a7;A	32(J),L;a6:C	E,80a;A	·_consts+48(SB),R
C	l0+8(FP),H
I	H,R,R;D	R,R;C	c,(L)(R);I$148,H,R;D	R,R;q	c,(L)(R);D	H,R;C(L)(R),K;C	76a,L;W$4096,L,G;A	E,F;A	J,E;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn2414(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;V	L,a8;a7:A	c,E
C E,r0+32(FP)
g(f)
a8:C	80a,H;P	H,E;AF	EQ,H;A	J,G;a9:C	76a,K;C	K,80(G);A	H,E
C E,r0+32(FP)
g(f)

TEXT ·Fn24430(SB),$128-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),J;W$128,J,L;C	L,80(E);I$4,H,R;D	R,R;C(F)(R),U;V	U,a0;D	H,U;C(F)(U),U;D	U,U;q	c,(F)(U);a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	J,72a;C	L,92a;A	R,112a;C	c,(F)(R);Q	a2;a1:A	F,E;A	H,K;C	92a,L;a2:A	L,H;A	K,G;A$128,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37931(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ak;A	32(F),J;M	E,a9
C	l1+12(FP),H
I$68,H,L;D	L,L;C(J)(L),R;AI$31,R,a3;D	H,R;C(J)(R),R;Q	a5;a3:A	L,104a;D	H,K;A	K,96a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37920(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;A	96a,F;C(G)(F),F;M	E,a4
C	l1+12(FP),H
A	104a,L;A	F,R;A	G,J;A	K,F;Q	a5;a4:C	F,84a;A	K,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37921(SB)
A	m+0(FP),E
A	32(E),G
C	l1+12(FP),H
A	E,F;A	104a,L;C	84a,R;A	G,J;a5:AD$5,R,$27,R;AK$0,R,ag;C(J)(L),L;AI$31,L,a6;D	H,L;C(J)(L),L;Q	a8;a6:D	H,K;A	K,104a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37920(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;A	104a,F;C(G)(F),F;M	E,a7
C	l1+12(FP),H
A	G,J;A	F,L;A	K,F;Q	a8;a7:C	F,80a;A	K,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37921(SB)
A	m+0(FP),E
A	32(E),G
C	l1+12(FP),H
A	E,F;A	G,J;C	80a,L;a8:
C	l2+16(FP),R
D	R,U;AD$4,L,$1,L;P$0,L;AF	NE,L;q	L,(J)(U);Q	ae;a9:C	E,88a
C	l1+12(FP),H
I$68,H,K;D	K,K;C(J)(K),K;AI$31,K,aa;D	H,K;C(J)(K),K;Q	ac;aa:D	H,K;A	K,104a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37920(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;A	104a,F;C(G)(F),F;M	E,ab;C	88a,E;A	G,J;A	F,K
A	m+0(FP),F
Q	ac;ab:C	F,76a;A	K,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37921(SB)
A	m+0(FP),E
A	32(E),G;C	88a,E
A	m+0(FP),F
A	G,J;C	76a,K;ac:
C	l2+16(FP),G
D	G,G;AD$4,K,$1,K;P$0,K;AF	NE,K;q	K,(J)(G);A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;M	E,ad
A	m+0(FP),E
A	32(E),J
C	l1+12(FP),H
A	E,F
C	l2+16(FP),R
Q	ae;ad:
C	l0+8(FP),H
C	88a,K;A	E,G
A	m+0(FP),E
A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn25394(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ak;M	E,aj;A	32(F),J
C	l1+12(FP),H
C	l2+16(FP),R
ae:
C	l0+8(FP),L
D	L,U;C(J)(U),U;A	112a,Y;C(J)(Y),S;V	S,af;I	U,S,U;W$1,U,U;D	U,U;Z(J)(U),U;P$10,U;u	ai;af:D	R,U;Z(J)(U),J;P$1,J;k	a1;Q	ah;ag:A$26,E;Q	aj;ah:A	F,E;A	L,H;A$9843598,K;A$1,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn25394(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,aj;Q	ak;ai:A	c,E;aj:C	72a,H;C	H,80(F)
C E,r0+24(FP)
g(f)
ak:A	c,E
C E,r0+24(FP)
g(f)

TEXT ·Fn24468(SB),$112-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;W$272,F,J;A	32(E),L;C	J,80(E);V	G,a6;I$8,G,R;D	R,R;C(L)(R),R;I$4,R,R;D	R,R;C(L)(R),R;V	R,a6;I$1075,R,U;D	U,U;Z(L)(U),Y;AI$6,Y,a6;I$2064,R,Y;D	Y,Y;C(L)(Y),S;V	S,a0;I$4,S,S;D	S,S;C(L)(S),S;P$0,S;AR	a6;a0:D	G,S;C(L)(S),X;I$8,X,X;D	X,X;C(L)(X),L;P$0,L;AR	a6
A	E,m+0(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,64a;C	J,72a;C	R,68a;A	U,96a;A	Y,88a;A	S,80a;W$256,F,G;C	G,76a;A	K,H;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn24604(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a4;A	32(G),J;C	64a,L;I	L,E,R;W$256,R,R;D	R,R;q	c,(J)(R);A	96a,R;Z(J)(R),R;AK$6,R,a1;A	G,E;A	L,F;Q	a6;a1:A	88a,R;C(J)(R),R;V	R,a2;I$4,R,R;D	R,R;C(J)(R),R;P$0,R;AH	a2;A	G,E;A	L,F;Q	a6;a2:A	80a,R;C(J)(R),R;I$8,R,R;D	R,R;C(J)(R),R;P$0,R;AH	a3;A	G,E;A	L,F;Q	a6;a3:
C	l1+12(FP),R
I$4,R,R;D	R,R;C(J)(R),R;C	72a,F;D	F,U;C	R,(J)(U);W$268,L,L;D	L,L;C	76a,R;C	R,(J)(L);A	G,E;C	68a,H
C	l2+16(FP),K
A$8620646,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn24491(SB)
A	m+0(FP),J
C	40(J),L;V	L,a5;a4:A	c,E
C E,r0+24(FP)
g(f)
a5:A	J,E;C	64a,F;a6:C	F,80(E);A	c,E
C E,r0+24(FP)
g(f)

TEXT ·Fn24643(SB),$128-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),R;C	80(E),U;W$16,U,Y;C	Y,80(E);I$8,H,S;D	S,S;C(R)(S),S;I$40,S,G;D	G,X;C(R)(X),d;M	d,a0;A$1,d;Q	a1;a0:I$8,d,j;D	j,j;C(R)(j),j;I$12,d,d;D	d,d;C(R)(d),d;P	j,d;AF	LS,d;a1:V	d,a2;A	c,H;Q	aa;a2:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	U,100a;C	Y,108a;C	S,104a;A	X,112a;I$4,H,Y;D	Y,Y;C(R)(Y),H;W$4,U,L;A	c,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;O ·gcasmFwdFn24306(SB);C 40a,E
A	m+0(FP),R
C	40(R),U;M	U,a9;A	32(R),J;V	E,a6;P$81,E;k	a5
C	l1+12(FP),E
V	E,ab;I$1075,E,L;D	L,L;Z(J)(L),L;AI$6,L,ab;I$2064,E,L;D	L,L;C(J)(L),L;V	L,a3;I$4,L,L;D	L,L;C(J)(L),L;P$0,L;AR	ab;a3:
C	l0+8(FP),K
D	K,L;C(J)(L),L;I$8,L,L;D	L,L;C(J)(L),L;P$0,L;AR	ab;A	112a,L;C(J)(L),L;V	L,a4;A	c,H;Q	ae;a4:A	c,H;Q	ac;a5:C	100a,U;A	E,H;A	R,E;Q	aa;a6:A	112a,H;C(J)(H),H;M	H,a7;A$1,H;Q	a8;a7:I$8,H,K;D	K,K;C(J)(K),K;I$12,H,H;D	H,H;C(J)(H),H;P	K,H;AF	LS,H;a8:P$0,H;A$81,H;w	EQ,H,c,H;A	R,E;C	100a,U;Q	aa;a9:A	c,E
C E,r0+16(FP)
g(f)
aa:C	U,80(E);A	H,E
C E,r0+16(FP)
g(f)
ab:C	104a,K;I$144,K,K;D	K,K;Z(J)(K),G;AL$64,G,G;q	G,(J)(K);A	R,E;C	100a,U;A$81,H;Q	aa;ac:C	108a,F;D	F,L;C	H,(J)(L);A	E,H;A$9249792,G;A	R,E;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn24491(SB)
A	m+0(FP),J
C	40(J),L;M	L,a9;A	32(J),H;A	J,R;A	H,J;Q	ab;ad:A	U,H;ae:I$12,L,U;D	U,U;C(J)(U),U;I$8,L,Y;D	Y,Y;C(J)(Y),Y;I	U,H,U;W	Y,U,U;D	L,L;C(J)(L),L;M	L,ad;A	U,H;Q	ac

TEXT ·Fn24751(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;W$16,J,G;C	G,80(E);I$4,K,L;D	L,L;C(F)(L),R;AD$6,R,$26,U;I$64,H,Y;D	Y,Y;C(F)(Y),Y;P	U,Y;Ad	a0;I$60,H,Y;D	Y,Y;C(F)(Y),Y;I	U<<3,Y,U;D	U,U;A(F)(U),Y;D	R,R;NEG	R,R;A$-2,S;ROR	R,S,R;s	R,Y,R;A	R,(F)(U);a0:C(F)(L),R;AD$6,R,$26,U;I$40,H,Y;D	Y,Y;C(F)(Y),Y;P	U,Y;Ad	a1;I$36,H,Y;D	Y,Y;C(F)(Y),Y;I	U<<3,Y,Y;D	Y,Y;A(F)(Y),S;I$44,H,X;D	X,X;D	R,R;A$1,d;AY	R,d,R;AL	R,S,R;A	R,(F)(Y);C(F)(X),R;P	U,R;Ad	a1;C	U,(F)(X);a1:I$8,K,R;D	R,R;C(F)(R),U;P$3,U;u	a6;I$1075,K,U;D	U,U;Z(F)(U),U;AI$6,U,a4;C	J,68a;A	L,80a;A	R,72a;I$2064,K,U;D	U,U;C(F)(U),U;V	U,a2;I$4,U,U;D	U,U;C(F)(U),U;P$0,U;AR	a4;A	·_consts+976(SB),U;C(F)(U),U;P$0,U;AH	a3;Q	a4;a2:A	·_consts+976(SB),U;C(F)(U),U;P$0,U;AR	a4;a3:
A	E,m+0(FP)
C	K,l1+12(FP)
A	·_consts+984(SB),J;C(F)(J),J;D	G,L;C	J,(F)(L);A	K,H;A$9158803,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn24494(SB)
A	m+0(FP),F
C	40(F),J;M	J,a5;A	32(F),E
C	l1+12(FP),K
C	68a,J;A	80a,L;A	72a,R;A	E,H;A	F,E;A	H,F;a4:A$3,H;C	H,(F)(R);I$348,K,H;D	H,H;C(F)(H),H;I$1936,K,G;D	G,G;C	H,(F)(G);I$296,K,H;D	H,H;C(F)(H),H;I$1940,K,G;D	G,G;C	H,(F)(G);I$2164,K,H;D	H,H;C(F)(H),G;I$2163,K,R;D	R,R;Z(F)(R),R;s$-65537,G,G;P$4,R;A$65536,R;w	EQ,R,c,R;AL	R,G,G;C	G,(F)(H);Q	a6;a5:
g(f)
a6:I$20,K,H;D	H,H;C(F)(H),H;V	H,a7;C(F)(L),K;AJ$1,K;u	a7;AD$6,K,$26,G;I$52,H,L;D	L,L;C(F)(L),L;P	G,L;Ad	a7;I$48,H,L;D	L,L;C(F)(L),L;I	G<<3,L,L;D	L,L;A(F)(L),R;I$56,H,H;D	H,H;D	K,K;A$1,U;AY	K,U,K;AL	K,R,K;A	K,(F)(L);C(F)(H),K;P	G,K;Ad	a7;C	G,(F)(H);a7:C	J,80(E)
g(f)

TEXT ·Fn24890(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	ac;a0:A	32(E),F;W$32,G,G;C	G,80(E);A	·_consts+992(SB),G;C(F)(G),G;AA	56(E),(F,J);y	J,G;AE	ab;I	G<<4,F,G;AA(G),(G,z);A	Ty0(SB),F;y	F,G;k	aa
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A(z),G;A$1,H;A$144,K;O(G)
A	m+0(FP),G
C	40(G),F;M	F,a5;M	E,a1;A$27,H;Q	a7;a1:A	32(G),K;I$141,E,F;D	F,F;A$3,J;q	J,(K)(F);I$76,E,F;D	F,F;A$16324,J;C	J,(K)(F);I$72,E,F;D	F,F;A$16325,J;C	J,(K)(F);I$88,E,F;I$100,E,J;D	J,J;AO	c,(K)(J);I$92,E,J;D	J,J;A	c,(K)(J);D	F,F;A$24603156,J;C	J,(K)(F);I$104,E,F;D	F,F;AO	c,(K)(F);A	·_consts+1000(SB),F;AB(K)(F),F;I$102,E,J;D	J,J;AO	F,(K)(J)
C	l0+8(FP),F
I$304,F,L;D	L,L;C(K)(L),L;I$106,E,R;D	R,R;Z(K)(R),U;s$248,U,U;AL$1,U,U;q	U,(K)(R);P$1,L;u	a2;AY$2,L,R;AY$3,L,U;s$64,U,U;s$1,L,Y;A	c,S;W	Y,S,Y;s$3,Y,Y;s$8,R,X;AL	Y,X,Y;AL	Y,U,U;s$64,L,L;s$16,R,R;AL$384,U,Y;P$0,L;w	NE,Y,U,L;AL	L,R,L;V	L,a2;AO	L,(K)(J);a2:C	E,72a;I$108,E,J;I$120,E,L;D	L,L;A$65536,R;C	R,(K)(L);I$116,E,L;D	L,L;C	c,(K)(L);D	J,J;A	c,(K)(J);I$1096,F,H;C	H,68a;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn25425(SB)
A	m+0(FP),E
A	32(E),K;C	72a,G;D	G,F;C	c,(K)(F);C	68a,F;D	F,F;A(K)(F),F;I$16,G,J;D	J,J;A	F,(K)(J)
C	l0+8(FP),F
I$1104,F,F;D	F,F;A(K)(F),F;I$24,G,J;D	J,J;A	F,(K)(J);I$32,G,H;I$48,G,F;C	F,76a;I$80,G,G;D	G,G;A	G,80a;Z(K)(G),F;AL$2,F,F;q	F,(K)(G);A$65536,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn25391(SB)
A	m+0(FP),E
C	76a,H;A$65536,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn25391(SB)
A	m+0(FP),E
A	32(E),K;A	80a,G;Z(K)(G),F;AL$1,F,F;q	F,(K)(G)
C	l1+12(FP),H
A$8746239,K;C	72a,G;A$16326,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn25190(SB);C 32a,E
A	m+0(FP),K
C	40(K),G;M	G,a5;V	E,a3;A	K,G;A$27,H;Q	a7;a3:A	32(K),G;A	·_consts+992(SB),F;C(G)(F),G;AA	56(K),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(E,z);A	Ty0(SB),H;y	H,E;k	a8;A(z),G;A	K,E;A$1,H;A$44,K;O(G)
A	m+0(FP),G
C	40(G),F;M	F,a5;M	E,a4;A$27,H;Q	a7;a4:
C	l0+8(FP),H
A$8398622,K;A$16327,F;A	E,J;A	G,E;A	J,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn24522(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;V	L,a6;a5:A	c,E
C E,r0+16(FP)
g(f)
a6:P$0,E;A$27,H;w	NE,H,c,H;A	J,G;a7:C	80(G),K;I$32,K,K;C	K,80(G);A	H,E
C E,r0+16(FP)
g(f)
a8:A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:Ah$0;Q	ac

TEXT ·Fn24896(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;W$16,G,F;C	F,80(E);V	H,a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,84a;C	F,92a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,80a
A	m+0(FP),K
A	32(K),G;C	80(K),F;C	F,76a;W$32,F,J;C	J,80(K);A	·_consts+1008(SB),L;Z(G)(L),L;A	L,R;V	R,a0;A	·_consts+1016(SB),U;Z(G)(U),U;V	U,a0;W$8,F,L;D	L,L;A	c,(G)(L);W$16,F,L;D	L,L;A	c,(G)(L);W$24,F,L;D	L,L;A	c,(G)(L);D	J,J;A	c,(G)(J);A$9595541,H;Q	al;a0:q	L,G;A	K,E
C	l0+8(FP),H
A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;Q	a3;a1:A	c,H;a2:C	G,80(E);A	H,E
C E,r0+16(FP)
g(f)
a3:C	76a,J;C	J,80(G)
C	l0+8(FP),H
W	H,E,J;C	80a,L;P	J,L;k	a4;A	·_consts+1024(SB),J;C(F)(J),F;AA	56(G),(J,L);y	L,F;AE	aj;I	F<<4,J,F;AA(F),(E,z);A	Ty2(SB),F;y	F,E;k	ai;A(z),K;A	G,E;O(K)
A	m+0(FP),K
C	40(K),G;M	G,ae;C	84a,G;A	E,H;A	K,E;Q	a2;a4:C	84a,J;W$4,J,L;D	L,L;A$2000,R;C	R,(F)(L);W$8,J,L;D	L,L;C	c,(F)(L);C	92a,L;D	L,R;A	R,96a;A	c,(F)(R)
C	l1+12(FP),E
M	E,a7;A	G,E;A	L,H;A$9599225,K;A$1,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn25394(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ae;V	E,a5;A	F,E;C	84a,G;A	c,H;Q	a2;a5:A	32(F),J
C	l1+12(FP),E
C	l0+8(FP),H
A	F,G;C	92a,L;A	96a,R;A	J,F;C	84a,J;Q	a7;a6:A	32(F),U;C	88a,Y;I$1,Y,H
C	l1+12(FP),E
A	F,G;C	84a,J;C	92a,L;A	96a,R;A	U,F;a7:C	H,88a;D	H,U;Z(F)(U),U;P$34,U;u	a8;P$92,U;k	a9;a8:A	G,E;A	L,H;A$9165863,K;A$1,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn25394(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ae;M	E,ab;C	88a,H;A	F,G;C	92a,L;Q	aa;a9:V	U,ad;aa:A	G,E;A	H,K;A$1,G;A	L,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn25394(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ae;V	E,a6;Q	ac;ab:A	F,E;C	84a,G;A	c,H;Q	a2;ac:A	F,E;C	84a,G;A	c,H;Q	a2;ad:M	E,ah;A	G,E;A	L,H;A$9599225,K;A$1,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn25394(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,af;ae:A	c,E
C E,r0+16(FP)
g(f)
af:V	E,ag;A	F,E;C	84a,G;A	c,H;Q	a2;ag:A	32(F),H;A	F,G;C	84a,J;A	96a,R;A	H,F;ah:C(F)(R),H;A	G,E;A	J,G;Q	a2;ai:A	F,H;A	Ty3(SB),K;O	Tsig(SB);aj:O	Tbnd(SB);ak:I$1,H,H;A	J,R;al:AD$3,R,$29,J;s$28,J,J;I	F,J,J;W$32,J,J;D	J,J;C(G)(J),L;C	R,R;s$31,R,R;A$1,U;AY	R,U,R;C	R,R;AL	R,L,L;C	L,(G)(J);D	H,J;Z(G)(J),J;M	J,ak
C	l0+8(FP),H
D	H,J;Z(G)(J),J;V	J,am;A	H,L;Q	ao;am:A	H,E;A	G,F;A	K,G;Q	a3;an:A	J,H;A	R,J;ao:AD$3,J,$29,R;s$28,R,R;I	F,R,R;W$32,R,R;D	R,R;C(G)(R),R;D	R,R;C	J,J;s$31,J,J;Aj	J,R,J;AK$0,J,ap;I$1,H,J;D	J,R;Z(G)(R),R;M	R,an;A	J,E;A	G,F;A	K,G;Q	a3;ap:A	H,E;A	G,F;A	K,G;Q	a3

TEXT ·Fn25019(SB),$112-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),L;C	96(E),R;W	R,L,R;P$65536,R;AW	a0;O Hp16(SB);Q	ad;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l3+20(FP)
C	L,84a;A	32(E),R;W$16,L,U;C	U,88a;C	U,80(E);I$200,H,Y;D	Y,Y;C(R)(Y),S;M	S,a1
C	G,l2+16(FP)
A	Y,96a;A E,8a;C H,16a;O ·gcasmFwdFn25020(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a8;M	E,aa;A	32(K),L;A	96a,R;C(L)(R),R;V	R,a2;A	K,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	88a,U;A	R,S;A	L,R;C	84a,L;a1:D	S,Y;C(R)(Y),Y;I$16,Y,Y;D	Y,Y;C(R)(Y),R;AA	56(E),(Y,X);y	X,R;AE	ac;I	R<<4,Y,R;AA(R),(R,z);A	Ty11(SB),Y;y	Y,R;k	ab;A(z),L;A	F,J;A	G,F;A	K,G;A	S,K;O(L)
A	m+0(FP),L
C	40(L),R;M	R,a8;A	32(L),F;Q	a3;a2:A	L,F;A$23,E;A	K,L;a3:
C	l0+8(FP),H
I$1075,H,J;D	J,J;Z(F)(J),J;AK$6,J,a4;A	L,K;Q	aa;a4:I$2064,H,J;D	J,J;C(F)(J),J;V	J,a6;I$4,J,J;D	J,J;C(F)(J),J;P$0,J;AH	a5;A	L,K;Q	aa;a5:A	·_consts+1032(SB),J;C(F)(J),J;P$0,J;AH	a7;A	L,K;Q	aa;a6:A	·_consts+1032(SB),J;C(F)(J),J;P$0,J;AH	a7;A	L,K;Q	aa;a7:C	E,92a;C	84a,J;W$8,J,R;D	R,R;C	E,(F)(R);W$12,J,J;D	J,J
C	l3+20(FP),R
C	R,(F)(J);C	88a,G;D	G,J
C	l1+12(FP),R
C	R,(F)(J);A	L,E;A$9103986,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn24496(SB)
A	m+0(FP),F
C	40(F),J;V	J,a9;a8:A	c,E
C E,r0+24(FP)
g(f)
a9:A	F,K;C	92a,E;aa:C	84a,H;C	H,80(K)
C E,r0+24(FP)
g(f)
ab:A	R,E;A	Y,H;A	Ty3(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn25120(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),K;I$1952,H,G;D	G,G;C(K)(G),H;C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),K
C	l1+12(FP),G
I$458,G,G;D	G,G;A$4,F;q	F,(K)(G);P$14,E;AT	a0;C	68a,H;I	H,E,G;W$14,G,F;D	F,F;A(K)(F),J;W$8,G,G;D	G,G;A(K)(G),G;A$7308846750954908987,L;AS	J,L,J;A$7595711593744459118,L;AS	G,L,G;AL	J,G,G;CBNZ	G,a1
C	l0+8(FP),H
I$2164,H,H;D	H,H;C(K)(H),G;AL$8192,G,G;C	G,(K)(H);q	c,(K)(F);A	c,E
C E,r0+16(FP)
g(f)
a0:P$11,E;AT	a2;C	68a,H;a1:I	H,E,H;W$11,H,G;D	G,G;A(K)(G),F;W$8,H,H;D	H,H;A(K)(H),H;A$7165013037855763771,J;AS	F,J,F;A$8387237851464295780,J;AS	H,J,H;AL	F,H,H;CBNZ	H,a2
C	l0+8(FP),H
I$2164,H,H;D	H,H;C(K)(H),F;s$-8193,F,F;C	F,(K)(H);q	c,(K)(G);a2:A	c,E
C E,r0+16(FP)
g(f)

TEXT ·Fn25182(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;A	·_consts+992(SB),F;C(G)(F),G;AA	56(E),(F,J);y	J,G;AE	a4;I	G<<4,F,G;AA(G),(G,z);A	Ty0(SB),F;y	F,G;k	a3
A	E,m+0(FP)
C	H,l0+8(FP)
A(z),G;A$1,H;A$2384,K;O(G)
A	m+0(FP),G
C	40(G),F;M	F,a0;V	E,a2;C	E,68a;A	32(G),F;I$1568,E,J;D	J,J;A$-1,L;A	L,(F)(J);D	E,J;A$-1059136595,R;A	R,(F)(J);I$80,E,J;D	J,J;A	L,(F)(J);I$88,E,J;D	J,J;A$-1,L;C	L,(F)(J);I$1564,E,J;D	J,J;Z(F)(J),L;AL$1,L,L;q	L,(F)(J);I$96,E,J;I$116,E,L;D	L,L;C	c,(F)(L);I$108,E,L;D	L,L;A$16452,R;C	R,(F)(L);I$104,E,L;D	L,L;A$16149,R;C	R,(F)(L);I$100,E,L;D	L,L;A$16148,R;C	R,(F)(L);D	J,J;C	c,(F)(J);I$112,E,J;D	J,J;A$23,L;C	L,(F)(J);I$804,E,J;C	J,64a;I$864,E,L;D	L,L;C	c,(F)(L);I$856,E,L;D	L,L;A	c,(F)(L);I$848,E,L;D	L,L;A	c,(F)(L);I$840,E,L;D	L,L;A	c,(F)(L);I$832,E,L;D	L,L;A	c,(F)(L);I$824,E,L;D	L,L;A	c,(F)(L);I$816,E,L;D	L,L;A	c,(F)(L);I$866,E,L;D	L,L;A$3,R;q	R,(F)(L);I$812,E,L;D	L,L;I$856,E,R;C	R,(F)(L);I$808,E,L;D	L,L;I$848,E,R;C	R,(F)(L);D	J,J;I$816,E,L;C	L,(F)(J);I$1600,E,J;I$1612,E,L;D	L,L;A$102400,R;C	R,(F)(L);I$1608,E,L;D	L,L;C	c,(F)(L);D	J,J;A	c,(F)(J);I$1960,E,J;I$1968,E,L;D	L,L;C	c,(F)(L);D	J,J;A	c,(F)(J);I$1972,E,J;I$1980,E,L;D	L,L;C	c,(F)(L);D	J,J;A	c,(F)(J);I$120,E,H;A	G,E;A	c,K;A$160,G;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB)
A	m+0(FP),E
C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn24530(SB)
A	m+0(FP),E
C	40(E),F;V	F,a1;a0:A	c,E
C E,r0+16(FP)
g(f)
a1:A	32(E),G;C	68a,F;I$1996,F,J;I$2004,F,L;D	L,L;C	c,(G)(L);I$2008,F,L;D	L,L;C	c,(G)(L);D	J,J;A	c,(G)(J);I$2068,F,H;A$131072,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn25391(SB)
A	m+0(FP),E
A	32(E),G;C	68a,F;I$2084,F,J;D	J,J;C	c,(G)(J);I$2088,F,J;D	J,J;Z(G)(J),L;s$254,L,L;q	L,(G)(J);A	·_consts+1040(SB),J;C(G)(J),J;I$296,F,L;D	L,L;C	J,(G)(L);A	·_consts+1048(SB),J;C(G)(J),J;I$292,F,L;D	L,L;C	J,(G)(L);A	·_consts+584(SB),J;C(G)(J),J;I$280,F,F;D	F,F;C	J,(G)(F);C	64a,H;A E,8a;C H,16a;O ·gcasmFwdFn25162(SB)
A	m+0(FP),E
A	32(E),G;C	68a,F;I$348,F,J;D	J,J;A$16193,L;C	L,(G)(J);I$336,F,J;D	J,J;A$16413,L;C	L,(G)(J);I$448,F,J;D	J,J;A$-1,L;A	L,(G)(J);I$400,F,J;D	J,J;C	c,(G)(J);I$1067,F,J;D	J,J;q	c,(G)(J);I$1044,F,J;D	J,J;A$30,R;AO	R,(G)(J);I$328,F,J;D	J,J;A	L,(G)(J);I$1061,F,J;D	J,J;A$1,L;q	L,(G)(J);I$1058,F,J;D	J,J;q	L,(G)(J);I$728,F,J;D	J,J;A$60000,L;A	L,(G)(J);I$720,F,J;D	J,J;A$86400,L;C	L,(G)(J);I$304,F,J;D	J,J;A$1,L;C	L,(G)(J);I$1072,F,J;D	J,J;A	J,80a;C(G)(J),L;A$-1966097,R;s	L,R,L;A$1441792,R;AL	L,R,L;C	L,(G)(J);I$520,F,H;A E,8a;C H,16a;O ·gcasmFwdFn25340(SB);C	68a,G;I$616,G,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn25340(SB)
A	m+0(FP),E
A	32(E),G;C	68a,H;I$308,H,F;D	F,F;A$1,J;C	J,(G)(F);I$716,H,F;D	F,F;A$83886080,J;C	J,(G)(F);I$920,H,F;D	F,F;A$15,J;A	J,(G)(F);I$912,H,F;D	F,F;A$-1,J;A	J,(G)(F);I$900,H,F;D	F,F;A$420,J;C	J,(G)(F);I$796,H,F;D	F,F;A$2121713844223,J;A	J,(G)(F);I$1076,H,F;D	F,F;A	F,72a;C(G)(F),J;AL$1572864,J,J;C	J,(G)(F);A$32,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn25060(SB)
A	m+0(FP),E
C	68a,H;A$250,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn25060(SB)
A	m+0(FP),G
A	32(G),G;C	68a,F;I$940,F,J;D	J,J;C	c,(G)(J);I$932,F,J;D	J,J;A	c,(G)(J);I$1046,F,J;D	J,J;A$1000,L;AO	L,(G)(J);I$1032,F,J;D	J,J;A$9,L;C	L,(G)(J);I$1024,F,J;D	J,J;A$257698037820,L;A	L,(G)(J);I$1070,F,J;D	J,J;A$16,L;q	L,(G)(J);I$736,F,J;D	J,J;A$281474976727040,L;A	L,(G)(J);I$1000,F,J;D	J,J;A$60000,L;A	L,(G)(J);I$968,F,J;D	J,J;A$200,L;A	L,(G)(J);I$1068,F,J;D	J,J;q	c,(G)(J);I$440,F,J;D	J,J;A$86400000,L;A	L,(G)(J);I$432,F,J;D	J,J;A$118000,L;A	L,(G)(J);I$1036,F,J;D	J,J;A$5,L;A	L,(G)(J);A	72a,J;C(G)(J),L;A$-29361925,R;s	L,R,L;A$1028,R;AL	R,L,L;C	L,(G)(J);A	80a,J;C(G)(J),L;A$-2098241,R;s	L,R,L;AL$64,L,L;C	L,(G)(J)
C	l0+8(FP),J
D	J,J;C	F,(G)(J);A	c,E
C E,r0+16(FP)
g(f)
a2:A$27,E
C E,r0+16(FP)
g(f)
a3:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);a4:O	Tbnd(SB);Ah$0

TEXT ·Fn25350(SB),$64-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	K,F;C	c,(G)(F);A	·_consts+992(SB),J;C(G)(J),G;AA	56(E),(J,L);y	L,G;AE	ac;I	G<<4,J,G;AA(G),(G,z);A	Ty0(SB),J;y	J,G;k	ab
A	E,m+0(FP)
C	H,l0+8(FP)
A	F,48a;A(z),G;A$112,K;O(G)
A	m+0(FP),G
C	40(G),F;M	F,a1;V	E,a2;A	32(G),F;A	·_consts+992(SB),J;C(F)(J),F;AA	56(G),(J,L);y	L,F;AE	aa;I	F<<4,J,F;AA(F),(F,z);A	Ty0(SB),H;y	H,F;k	a9;C	E,44a;A(z),F;A	G,E;A$1,H;A$52,K;O(F)
A	m+0(FP),G
C	40(G),F;M	F,a1;A	32(G),F;V	E,a0;D	E,H;A$922961,K;C	K,(F)(H);I$8,E,H;D	H,H
C	l0+8(FP),K
C	K,(F)(H);I$12,E,J;D	J,J;A$4295053696,L;A	L,(F)(J);I$4,E,J;D	J,J;C	44a,L;C	L,(F)(J);V	K,a6;A$100,K;A	c,L;Q	a8;a0:A	·_consts+1056(SB),J;C(F)(J),F;AA	56(G),(J,L);y	L,F;AE	a5;I	F<<4,J,F;AA(F),(E,z);A	Ty8(SB),H;y	H,E;k	a4;A(z),K;A	G,E;C	44a,H;O(K)
A	m+0(FP),K
C	40(K),K;M	K,a1;A$27,E
C E,r0+16(FP)
g(f)
a1:A	c,E
C E,r0+16(FP)
g(f)
a2:A$27,E;a3:
C E,r0+16(FP)
g(f)
a4:A	Ty3(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);a6:I$20,E,H;C	80(G),K;W$24,K,G;D	G,G;A	c,(F)(G);D	H,H;A	c,(F)(H);W$16,K,H;D	H,H;A	c,(F)(H);I$28,E,H;D	H,H;A	c,(F)(H);W$8,K,H;D	H,H;A	c,(F)(H);I$36,E,H;D	H,H;A	c,(F)(H);A	48a,H;C	E,(F)(H);A	c,E;Q	a3;a7:I$112,K,K;a8:C(F)(J),R;I	R,K,R;D	R,U;A$2,Y;C	Y,(F)(U);W$88,R,U;W$80,R,S;D	S,S;A$16532,X;C	X,(F)(S);W$76,R,R;D	R,R;C	c,(F)(R);D	U,R;A	c,(F)(R);I$1,L,L;C(F)(H),R;P	L,R;AQ	a7;Q	a6;a9:A	F,E;A	Ty3(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	G,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);Ah$0

TEXT ·Fn25384(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;W$16,F,J;A	32(E),L;C	J,80(E);V	H,a6;I$16,K,R;D	R,R;C(L)(R),R;P	R,G;u	a6;I$1075,H,U;D	U,U;Z(L)(U),U;AI$6,U,a6;I$2064,H,U;D	U,U;C(L)(U),U;V	U,a0;I$4,U,U;D	U,U;C(L)(U),U;P$0,U;AR	a6;A	·_consts+1064(SB),U;C(L)(U),U;P$0,U;AH	a1;Q	a6;a0:A	·_consts+1064(SB),U;C(L)(U),U;P$0,U;AR	a6;a1:P$59,R;AQ	a2;A	·_consts+1072(SB),U;I	R<<2,U,R;D	R,R;C(L)(R),R;Q	a3;a2:A$9844351,R;a3:
C	K,l1+12(FP)
C	G,l2+16(FP)
P$59,G;AQ	a4;A	·_consts+1072(SB),U;I	G<<2,U,U;D	U,U;C(L)(U),U;Q	a5;a4:A$9844351,U;a5:
A	E,m+0(FP)
C	F,68a;W$12,F,F;D	F,F;C	U,(L)(F);D	J,F;C	R,(L)(F);A$9158798,K;A	J,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn24501(SB)
A	m+0(FP),F
C	40(F),J;M	J,a7;A	32(F),L;A	F,E
C	l1+12(FP),K
C	l2+16(FP),G
C	68a,F;a6:I$16,K,H;D	H,H;C	G,(L)(H);C	F,80(E)
g(f)
a7:
g(f)

TEXT ·Fn25408(SB),$112-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;W$16,F,J;A	32(E),L;C	J,80(E);M	G,a0;A	c,H;Q	ab;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,72a;C	J,84a;A	·_consts+304(SB),G;D	K,K;A	K,88a;C(L)(G),G;C	G,76a;q	c,(L)(K);A E,8a;C H,16a;O ·gcasmFwdFn37789(SB);C 24a,E;C	E,80a;A	E,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;A	G,96a
C	l2+16(FP),F
P	F,E;AT	a2;P$1,F;u	a1;W$1,F,G;A	K,E
C	l1+12(FP),H
C	80a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),K
A	96a,G
C	l2+16(FP),F
a1:
C	l1+12(FP),H
I	H,F,J;W$1,J,J;D	J,J;q	c,(G)(J);A$68,E;Q	a3;a2:I$1,E,G;A	K,E
C	l1+12(FP),H
C	80a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
C	l1+12(FP),H
A	m+0(FP),K
A	96a,G
C	l2+16(FP),F
A	c,E;a3:P$36,F;AT	a4;V	E,a4;A	88a,J;Z(G)(J),J;M	J,a4;C	84a,J;D	J,L
C	l0+8(FP),R
C	R,(G)(L);A	K,E;A	F,K;A$9097492,G;A	J,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn24725(SB);C 32a,E
A	m+0(FP),E
C	40(E),J;M	J,ac
C	l1+12(FP),H
A	E,K;a4:A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;I$1,E,G
A	m+0(FP),E
C	l1+12(FP),H
A$10,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37984(SB);C 32a,E;M	E,a5
C	l1+12(FP),H
A	m+0(FP),K
Q	a7;a5:
C	l1+12(FP),H
W	H,E,K;P$2,K;AW	a6
A	m+0(FP),K
Q	a7;a6:
A	m+0(FP),K
A	32(K),G;D	E,F;q	c,(G)(F);a7:A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;I$1,E,G
A	m+0(FP),E
C	l1+12(FP),H
A$13,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37984(SB);C 32a,E
A	m+0(FP),K
A	32(K),G;M	E,a8
C	l1+12(FP),H
Q	a9;a8:
C	l1+12(FP),H
W	H,E,F;P$0,F;AR	a9;D	E,F;q	c,(G)(F);a9:A	·_consts+304(SB),F;C(G)(F),J;C	76a,L;P	L,J;k	aa;A	K,E;C	72a,F;Q	ab;aa:C	L,(G)(F);A	K,E;C	72a,F;ab:C	F,80(E);A	H,E
C E,r0+24(FP)
g(f)
ac:A	c,E
C E,r0+24(FP)
g(f)

TEXT ·Fn25435(SB),$16-28
N
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),K
A	32(E),G;I$24,H,F;D	F,F;C(G)(F),F;V	F,a0;I$4,H,F;D	F,F;C(G)(F),F;I$16,H,J;D	J,J;A(G)(J),J;AS	J,K,J;AS	J>>33,J,J;A$-49064778989728563,L;Av	J,L,J;AS	J>>33,J,J;A$-4265267296055464877,L;Av	J,L,J;I$28,H,L;D	L,L;C(G)(L),L;AS	J>>33,J,J;A$64,R;W	L,R,R;D	R,R;Aj	R,J,J;I	J<<2,F,R;D	R,R;C(G)(R),R;V	R,a0;D	H,R;C(G)(R),R;A$1,E;Q	a2;a0:A	c,E
C E,r0+24(FP)
g(f)
a1:A	U,E;a2:I	J<<3,R,U;D	U,U;A(G)(U),U;y	U,K;u	a3;I$1,E,U;I$1,J,J;A	L,Y;s$31,Y,Y;A$-1,S;AY	Y,S,Y;C	Y,Y;BIC	Y,J,J;I	J<<2,F,Y;D	Y,Y;C(G)(Y),Y;P	U,Y;AE	a1;Q	a0;a3:I$8,H,H;D	H,H;C(G)(H),H;I	J<<2,H,H;D	H,H;C(G)(H),E
C E,r0+24(FP)
g(f)

TEXT ·Fn25605(SB),$96-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),F;C	F,68a;W$96,F,F;C	F,80(E);A	c,H;A$9324027,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18468(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;M	E,a0;A	c,E;Q	a6;a0:C	E,72a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn18458(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a4;A	32(K),G
C	l0+8(FP),F
D	F,F;A	F,80a;C	E,(G)(F);A	K,E;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn18470(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),J;A	80a,L;C(J)(L),R;M	R,a1;A	E,F;A	c,E;Q	a6;a1:C	68a,R;W$64,R,F;W$48,R,U;D	U,U;A$-1,Y;C	Y,(J)(U);W$52,R,U;D	U,U
C	l2+16(FP),S
C	S,(J)(U);W$56,R,U;D	U,U
C	l1+12(FP),S
C	S,(J)(U);W$60,R,U;D	U,U;A$5,S;C	S,(J)(U);D	F,U;A$8418371,S;C	S,(J)(U)
C	l3+20(FP),H
M	H,a2;A	c,K;Q	a3;a2:C	F,76a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),J
C	l3+20(FP),H
C	76a,F;A	80a,L;C	68a,R;A$-1,Y;A	E,K
A	m+0(FP),E
a3:W$84,R,U;W$72,R,S;D	S,S;W$80,R,X;D	X,X;W$68,R,d;W$28,R,j;D	j,j;W$76,R,n;W$36,R,l;D	l,l;W$84,R,v;D	v,v;W$44,R,r;D	r,r;D	U,U;D	d,d;C	Y,(J)(d);C	K,(J)(S);W$8,R,Y;D	Y,Y;D	n,S;C	H,(J)(S);A$4,n;C	n,(J)(X);A$8464842,X;C	X,(J)(U);C(J)(d),X;C	X,(J)(j);A(J)(S),X;A	X,(J)(l);A(J)(v),X;A	X,(J)(r);C	c,(J)(d);A	c,(J)(S);A	c,(J)(U);C(J)(d),U;C	U,(J)(Y);A(J)(S),U;W$16,R,Y;D	Y,Y;A	U,(J)(Y);A(J)(v),U;W$24,R,R;D	R,R;A	U,(J)(R);C(J)(L),H;A	c,K;A	c,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn18462(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;V	L,a5;a4:A	c,E
C E,r0+24(FP)
g(f)
a5:A	J,F;a6:C	68a,H;C	H,80(F)
C E,r0+24(FP)
g(f)

TEXT ·Fn25679(SB),$80-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
q(E),Af;V	H,a2;V	G,a2;W$1,F,J;P	J,K;Ad	a2;A	32(E),L;V	F,a1;D	H,R;Z(L)(R),R;V	R,a0;I$1,H,U;A	G,Y;A	J,S;Q	ao;a0:A	G,R;A	c,U;Q	am;a1:A	c,R;Q	a3;a2:A	c,E
C E,r0+24(FP)
g(f)
a3:
C	G,l2+16(FP)
C	F,l3+20(FP)
C	J,68a;M	R,a4;P	K,F;u	a6;I	H,F,R;D	R,R;Z(L)(R),L;P$44,L;u	a5;a4:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	K,G;A$44,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37982(SB);C 32a,E;V	E,a2
A	m+0(FP),F
A	32(F),J
C	l1+12(FP),L
C	l0+8(FP),R
I	R,L,U;C	U,64a;Q	a8;a5:A	H,E
C E,r0+24(FP)
g(f)
a6:A	H,E
C E,r0+24(FP)
g(f)
a7:
A	m+0(FP),F
A	32(F),J
C	l1+12(FP),L
C	l0+8(FP),R
C	64a,U;a8:P	U,E;u	a2;W	E,U,Y;P	Y,L;AT	a2
C	l3+20(FP),S
P	Y,S;AE	a2;I$1,E,H;V	S,aa;D	H,X;Z(J)(X),X;V	X,a9;I$2,E,d
C	l2+16(FP),G
C	68a,j;A	G,K;A	j,n;Q	ah;a9:A	c,K
C	l2+16(FP),G
Q	af;aa:A	c,K;ab:M	K,ac;W	R,S,X;I	X,E,X;I$1,X,X;P	X,L;u	ae;I	S,E,X;I$1,X,X;D	X,X;Z(J)(X),J;P$44,J;u	ad;ac:W$1,Y,G;A	F,E;A$44,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37982(SB);C 32a,E;M	E,a7;Q	a2;ad:A	H,E
C E,r0+24(FP)
g(f)
ae:A	H,E
C E,r0+24(FP)
g(f)
af:D	G,X;Z(J)(X),X;W	X,K,K;Q	ab;ag:I$1,d,d;W$1,j,j;A	l,G;ah:D	G,l;Z(J)(l),l;P	l,X;k	ak;V	l,aj;V	j,ai;D	d,X;Z(J)(X),X;I$1,G,l;M	X,ag;A	c,X;Q	al;ai:A	G,l;Q	al;aj:A	G,l;Q	al;ak:A	G,l;al:A	X,K;A	l,G;Q	af;am:D	G,Y;Z(L)(Y),Y;W	Y,U,U;A	R,G;A	U,R;Q	a3;an:I$1,U,U;W$1,J,J;A	X,G;ao:D	G,X;Z(L)(X),X;P	X,R;k	ar;V	X,aq;V	J,ap;D	U,R;Z(L)(R),R;I$1,G,X;M	R,an;A	c,R;Q	as;ap:A	G,X;Q	as;aq:A	G,X;Q	as;ar:A	G,X;as:A	S,J;A	R,U;A	X,G;A	Y,R;Q	am

TEXT ·Fn25852(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),E;I$4,H,H;D	H,H;C(E)(H),H;V	H,a0;s$3,H,F;P$4,H;AT	a2;s$-4,H,H;Q	a4;a0:
g(f)
a1:W$1,F,F;I$1,K,K;I$1,G,G;a2:D	G,H;Z(E)(H),H;D	K,J;Z(E)(J),L;I	H,L,H;q	H,(E)(J);P$1,F;k	a1;Q	a0;a3:W$4,H,H;a4:D	G,J;Z(E)(J),J;D	K,L;Z(E)(L),R;I	J,R,J;q	J,(E)(L);I$1,K,J;I$1,G,L;D	L,L;Z(E)(L),L;D	J,J;Z(E)(J),R;I	L,R,L;q	L,(E)(J);I$2,K,J;I$2,G,L;D	L,L;Z(E)(L),L;D	J,J;Z(E)(J),R;I	L,R,L;q	L,(E)(J);I$3,K,J;I$3,G,L;D	L,L;Z(E)(L),L;D	J,J;Z(E)(J),R;I	L,R,L;q	L,(E)(J);I$4,G,G;I$4,K,K;P$4,H;k	a3;M	F,a2;Q	a0

TEXT ·Fn25866(SB),$96-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	F,72a;W$16,F,J;C	J,80(E);V	H,a2;W$8,F,K;C	K,76a;A$8,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn25836(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;A	32(E),F
C	l0+8(FP),H
I$220,H,J;D	J,J;I$391,H,L;D	L,L;Z(F)(L),L;C(F)(J),J;AI$5,L,a0;s$768,J,J;P$768,J;AF	NE,J;Q	a1;a0:AN$2048,J;AF	EQ,J;a1:V	J,a2;I$416,H,J;D	J,J;A	J,80a;C(F)(J),H;C	76a,K;A$8,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn14991(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;A	80a,L;C	E,(J)(L);A	F,E
C	l0+8(FP),H
a2:A	c,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn25846(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;M	E,a7;A	32(F),G;C	72a,J;W$8,J,L;D	L,L;C(G)(L),L;W$4,J,R;D	R,R;C(G)(R),R;Ak$16,L,U;AS	U,L,U;A$4278255360,Y;s	Y,U,U;Ak$8,L,L;Ak$16,R,S;AS	S,R,S;s	Y,S,Y;Ak$8,R,R;AS	U>>8,L,L;AS	Y>>8,R,R
C	l0+8(FP),E
V	E,a6
C	l1+12(FP),H
V	H,a6;AL	L,R,U;AK$31,U,a3;I$60,H,K;D	K,K;C	R,(G)(K);I$56,H,K;D	K,K;C	L,(G)(K);I$8,H,H;D	H,H;C(G)(H),K;AL$262144,K,K;C	K,(G)(H);Q	a6;a3:A	E,H;A$8501072,K;A	F,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn25817(SB)
A	m+0(FP),G
C	40(G),F;V	F,a5;a4:A	c,E
C E,r0+24(FP)
g(f)
a5:A	G,F;C	72a,J;a6:A$3,E;Q	a8;a7:C	72a,J;A	c,E;a8:C	J,80(F)
C E,r0+24(FP)
g(f)

TEXT ·Fn25938(SB),$128-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),L;I$156,H,R;D	R,R;C(L)(R),L;A$153391688,U;P	U,L;AQ	a8
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	J,l4+24(FP)
A	R,104a;C	L,80a;AY$5,L,K;W	L<<2,K,K;C	K,92a;I$28,K,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;V	E,a7;C	E,72a
A	m+0(FP),F
A	32(F),J;A	104a,L;C(J)(L),R;V	R,a0;AY$5,R,U;W	R<<2,U,G;V	G,a0;A	J,112a
C	l0+8(FP),L
I$152,L,L;D	L,L;C(J)(L),K;A	E,H;A	F,E;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),F
A	112a,J;a0:C	80a,K;I$1,K,K;C	K,76a
C	l0+8(FP),K
I$152,K,K;D	K,K;A	K,96a;C(J)(K),H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	104a,G;C	76a,F;C	F,(K)(G);A	96a,G;C	72a,F;C	F,(K)(G);C	92a,G;I	G,F,G;I$24,G,F;D	F,F;C	c,(K)(F);I$16,G,J;D	J,J;A	c,(K)(J);I$8,G,J;D	J,J;A	c,(K)(J)
C	l1+12(FP),J
D	J,J;D	G,L;A	c,(K)(L);C(K)(J),J;C	J,(K)(L)
C	l2+16(FP),J
D	J,L;A(K)(L),L;I$4,G,R;D	R,R;A	L,(K)(R);I$8,J,J;D	J,J;A(K)(J),J;I$12,G,L;D	L,L;A	J,(K)(L);I$20,G,G
C	l4+24(FP),H
V	H,a5;C(K)(F),J;P	J,H;k	a1;D	G,F;C(K)(F),F;Q	a4;a1:A	F,104a;C	G,88a;A E,8a;C H,16a;O ·gcasmFwdFn25953(SB);C 24a,E;M	E,a2;A$26,E;Q	a6;a2:C	E,84a
A	m+0(FP),F
A	32(F),J;A	104a,L;C(J)(L),R;V	R,a3;A	J,112a;C	88a,L;D	L,L;C(J)(L),K
C	l4+24(FP),J
P	R,J;w	HI,R,J,G;A	E,H;A	F,E;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),F
A	112a,J;a3:C	88a,K;D	K,K;A	K,96a;C(J)(K),H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	104a,G
C	l4+24(FP),F
C	F,(K)(G);A	96a,G;C	84a,J;C	J,(K)(G);A	F,H;A	J,F;a4:
C	l3+20(FP),K
A	H,G;A	F,H;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);A	c,E;Q	a6;a5:D	G,G;A	G,104a;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),K;A	104a,G;A	c,(K)(G);A	c,E;a6:
C E,r0+32(FP)
g(f)
a7:A$26,E
C E,r0+32(FP)
g(f)
a8:A$24,E
C E,r0+32(FP)
g(f)

TEXT ·Fn25977(SB),$96-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;D	H,G;C(K)(G),F;V	F,a0;A	G,80a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
A	80a,G;a0:I$8,H,F;D	F,F;A	c,(K)(F);A	c,(K)(G);I$24,H,G;D	G,G;A	G,80a;I$16,H,F;C(K)(G),J;V	J,a1;C	F,60a;A	c,J;Q	a7;a1:D	F,F;C(K)(F),J;V	J,a2;A	F,72a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
A	80a,G;A	72a,F;a2:A	c,(K)(G);A	c,(K)(F);I$32,H,G;D	G,G;C(K)(G),F;V	F,a3;A	G,80a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
A	80a,G;a3:I$40,H,F;D	F,F;A	c,(K)(F);A	c,(K)(G);I$48,H,G;D	G,G;C(K)(G),F;V	F,a4;A	G,80a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
A	80a,G;a4:I$56,H,F;D	F,F;A	c,(K)(F);A	c,(K)(G);I$64,H,G;D	G,G;C(K)(G),F;V	F,a5;A	G,80a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
A	80a,G;a5:I$72,H,F;D	F,F;A	c,(K)(F);A	c,(K)(G);I$80,H,G;D	G,G;C(K)(G),F;V	F,a6;A	G,80a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
A	80a,G;a6:I$88,H,F;D	F,F;A	c,(K)(F);A	c,(K)(G);A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
g(f)
a7:C	J,52a;D	F,L;C(K)(L),L;AY$2,J,R;I	R<<2,R,R;I	L,R,L;I$12,L,R;D	R,R;A	R,72a;I$4,L,L;C(K)(R),U;V	U,a8;C	L,56a;A$24,Y;A	c,S;Q	ab;a8:D	L,L;C(K)(L),U;V	U,a9;A	L,64a;A	U,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
A	80a,G;C	60a,F;C	52a,J;A	64a,L;A	72a,R;a9:A	c,(K)(R);A	c,(K)(L);I$1,J,J;C(K)(G),L;P	J,L;AQ	a7;Q	a1;aa:I$72,Y,Y;ab:D	L,X;C(K)(X),X;I	Y,X,X;W$20,X,d;D	d,d;C(K)(d),d;V	d,ac;C	S,44a;C	Y,48a;D	X,G;A	G,64a;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	64a,G;A	c,(K)(G);A	72a,G;C(K)(G),U
C	l0+8(FP),H
A	80a,G;C	60a,F;C	52a,J;C	56a,L;A	72a,R;C	48a,Y;C	44a,S;ac:I$1,S,S;P	S,U;AQ	aa;Q	a8

TEXT ·Fn25980(SB),$96-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),G;C	80(E),J;C	J,76a;W$48,J,L;C	L,80(E);W$24,J,L;D	L,L;C	K,(G)(L);W$28,J,L;D	L,L;C	H,(G)(L);W$4,J,L;D	L,L;A$9159039,R;C	R,(G)(L);W$8,J,L;D	L,L;C	F,(G)(L);W$16,J,F;D	F,F;A	c,(G)(F);W$28,J,F;W$20,J,H;C	H,84a;D	H,J;C	F,(G)(J);A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn26013(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a7;M	E,a0;A	c,H;Q	a9;a0:C	76a,F;W$32,F,K;A	G,E;C	84a,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn26004(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a7;M	E,a1;A	c,H;Q	a9;a1:A	32(G),F;C	76a,J;W$32,J,L;D	L,L;C(F)(L),F;V	F,a2;A	G,E
C	l3+20(FP),H
A$8698207,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn25952(SB)
A	m+0(FP),F
C	40(F),J;M	J,a7;A	F,G;A	c,H;Q	a9;a2:A	G,E;C	84a,H
C	l2+16(FP),K
A$4,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn26001(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;M	E,a3;A	F,G;A	c,H;Q	a9;a3:C	76a,G;W$36,G,K;C	K,80a;A	F,E;C	84a,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn26004(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a7;M	E,a4;A	c,H;Q	a9;a4:A	G,E;C	84a,H;C	80a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn26004(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a7;M	E,a5;A	c,H;Q	a9;a5:A	G,E;C	84a,H;C	80a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn26004(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a7;M	E,a6;A	c,H;Q	a9;a6:A	G,E;C	84a,H;A	c,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn26009(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,a8;a7:A	c,E
C E,r0+24(FP)
g(f)
a8:P$0,E;AF	NE,H;A	F,G;a9:C	76a,K;C	K,80(G);A	H,E
C E,r0+24(FP)
g(f)

TEXT ·Fn26050(SB),$176-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C	80(E),R;W$16,R,U;A	32(E),Y;C	U,80(E);V	J,a0;I$16,J,U;I$20,J,S;D	S,S;A	c,(Y)(S);D	U,U;I$28,J,S;C	S,(Y)(U);a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	R,124a;W$4,R,L;A$8651376,K;A	c,G;A$-1,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;O ·gcasmFwdFn26018(SB);C 40a,E;M	E,al
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),J
I$4,J,L;D	L,L;A	L,152a;C(F)(L),R;MVN	R,U;P$4,U;AE	a1;A$1048576,X;A$26,H;Q	a5;a1:I$4,R,U;D	J,Y;C(F)(Y),H;I$4,H,S;D	S,S;C(F)(S),S;P	U,S;AE	a4;s$1048575,U,S;A$1048576,X;W	S,X,d;P$0,S;w	NE,d,c,S;MVN	S,d;P	U,d;AE	a2;A$26,H;Q	a5;a2:A	Y,144a;I	R,S,G;I$4,G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn25954(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;V	E,a3
C	l0+8(FP),J
A	152a,L;A$1048576,X;A	E,H;A	G,E;Q	a5;a3:A	144a,J;C(F)(J),H;A	152a,J;C(F)(J),R;A	G,E;a4:A	F,160a;D	H,J;C(F)(J),F;I	R,F,H;A$8426646,K;A$4,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);A	152a,F;A	160a,J;C(J)(F),L;I$4,L,L;C	L,(J)(F)
A	m+0(FP),E
C	l0+8(FP),J
A	F,L;A$1048576,X;A	160a,F;A	c,H;a5:M	H,am
C	l2+16(FP),R
I$76,R,U;D	U,U;C(F)(L),Y;AB(F)(U),H;AJ$3,Y;Ad	a6;A$26,H;Q	aa;a6:I$2,Y,U;D	J,S;A	S,144a;C(F)(S),d;I$4,d,j;D	j,j;C(F)(j),j;P	U,j;AE	a9;s$1048575,U,j;W	j,X,n;P$0,j;w	NE,n,c,j;MVN	j,n;P	U,n;AE	a7;A$26,H;Q	aa;a7:AO	H,102a;I	j,Y,G;I$2,G,K;A	d,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn25954(SB);C 24a,E;V	E,a8
A	m+0(FP),J
A	32(J),F
C	l0+8(FP),J
A	152a,L
C	l2+16(FP),R
A$1048576,X;A	E,H
A	m+0(FP),E
Q	aa;a8:
A	m+0(FP),E
AB	102a,H;a9:A E,8a;C H,16a;O ·gcasmFwdFn2321(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;A	144a,G;C(F)(G),G;D	G,G;C(F)(G),G;A	152a,J;C(F)(J),L;I	L,G,G;D	G,G;AO	E,(F)(G);C(F)(J),G;I$2,G,G;C	G,(F)(J);A	K,E
C	l0+8(FP),J
A	152a,L
C	l2+16(FP),R
A$1048576,X;A	c,H;aa:M	H,am;I$78,R,U;D	U,U;C(F)(L),Y;AB(F)(U),H;AJ$3,Y;Ad	ab;A$26,H;Q	af;ab:I$2,Y,U;D	J,S;A	S,144a;C(F)(S),d;I$4,d,j;D	j,j;C(F)(j),j;P	U,j;AE	ae;s$1048575,U,j;W	j,X,n;P$0,j;w	NE,n,c,j;MVN	j,n;P	U,n;AE	ac;A$26,H;Q	af;ac:AO	H,102a;I	j,Y,G;I$2,G,K;A	d,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn25954(SB);C 24a,E;V	E,ad
A	m+0(FP),J
A	32(J),F
C	l0+8(FP),J
A	152a,L
C	l2+16(FP),R
A$1048576,X;A	E,H
A	m+0(FP),E
Q	af;ad:
A	m+0(FP),E
AB	102a,H;ae:A E,8a;C H,16a;O ·gcasmFwdFn2321(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;A	144a,G;C(F)(G),G;D	G,G;C(F)(G),G;A	152a,J;C(F)(J),L;I	L,G,G;D	G,G;AO	E,(F)(G);C(F)(J),G;I$2,G,G;C	G,(F)(J);A	K,E
C	l0+8(FP),J
A	152a,L
C	l2+16(FP),R
A$1048576,X;A	c,H;af:M	H,am;I$80,R,U;D	U,U;C(F)(L),Y;AB(F)(U),H;AJ$3,Y;Ad	ag;A$26,H;Q	ak;ag:I$2,Y,U;D	J,S;A	S,144a;C(F)(S),d;I$4,d,j;D	j,j;C(F)(j),j;P	U,j;AE	aj;s$1048575,U,j;W	j,X,n;P$0,j;w	NE,n,c,j;MVN	j,n;P	U,n;AE	ah;A$26,H;Q	ak;ah:AO	H,102a;I	j,Y,G;I$2,G,K;A	d,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn25954(SB);C 24a,E;V	E,ai
A	m+0(FP),J
A	32(J),F
C	l0+8(FP),J
A	152a,L
C	l2+16(FP),R
A$1048576,X;A	E,H
A	m+0(FP),E
Q	ak;ai:
A	m+0(FP),E
AB	102a,H;aj:A E,8a;C H,16a;O ·gcasmFwdFn2321(SB);C 24a,E
A	m+0(FP),K
A	32(K),F;A	144a,G;C(F)(G),G;D	G,G;C(F)(G),G;A	152a,J;C(F)(J),L;I	L,G,G;D	G,G;AO	E,(F)(G);C(F)(J),G;I$2,G,G;C	G,(F)(J);A	K,E
C	l0+8(FP),J
A	152a,L
C	l2+16(FP),R
A$1048576,X;A	c,H;ak:M	H,am;I$16,R,R;D	R,R;C(F)(R),R;I$8,J,U;D	U,U;A	U,144a;C(F)(U),Y;P$1,R;AF	EQ,R;q	R,101a;A$1,H;Q	ao;al:A	E,H
A	m+0(FP),E
am:C	124a,K;C	K,80(E);A	H,E
C E,r0+32(FP)
g(f)
an:A	n,H;ao:C(F)(L),S;M	Y,aq;AJ$1,S;u	au;D	J,Y;C(F)(Y),d;I$4,d,j;D	j,j;C(F)(j),j;P	S,j;AQ	ap;I$1,S,j;s$1048575,j,j;W	j,X,n;P$0,j;w	NE,n,c,j;MVN	j,n;P	n,S;AE	at;A	Y,136a;C	H,112a;I	j,S,G;I$1,G,K;A	d,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn25954(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;M	E,as;A	152a,J;C(F)(J),S;A	136a,L;C(F)(L),d;A	G,E;C	112a,H
C	l0+8(FP),J
A	152a,L;Z	101a,R;A	144a,U;A$1048576,X;ap:D	d,d;C(F)(d),d;I	S,d,d;D	d,d;q	c,(F)(d);C(F)(L),d;I$1,d,S;C	S,(F)(L);C(F)(U),Y;aq:A$8,d;W	Y,d,j;D	J,n;D	R,l;P	j,H;w	LO,H,j,j;I	Y,j,Y;C	Y,(F)(U);C(F)(n),n;D	n,n;C(F)(n),n;I	S,n,S;W$1,S,S;W	j,H,n;C	j,j;s$31,j,j;A$-1,v;AY	j,v,j;C	j,j;C	n,r;s$31,r,r;Aj	r,l,l;BIC	j,l,j;W	Y,d,Y;C	Y,Y;s$31,Y,Y;AY	Y,j,Y;C	Y,Y;D	S,S;Z(F)(S),j;C	j,j;AL	Y,j,Y;q	Y,(F)(S);C(F)(U),Y;P$8,Y;k	ar;C	c,(F)(U);A	c,Y;ar:M	n,an;Q	av;as:
C	l0+8(FP),J
A	152a,L;A	144a,U;A$1048576,X;A	E,H;A	G,E;Q	aw;at:A$26,H;Q	aw;au:A$26,H;Q	aw;av:A	c,H;aw:M	H,am;C(F)(U),R;A$7,H;Q	ay;ax:A	S,H;ay:C(F)(L),Y;M	R,b0;AJ$1,Y;u	b4;D	J,R;C(F)(R),S;I$4,S,d;D	d,d;C(F)(d),d;P	Y,d;AQ	az;I$1,Y,d;s$1048575,d,d;W	d,X,j;P$0,d;w	NE,j,c,d;MVN	d,j;P	j,Y;AE	b3;A	R,136a;C	H,108a;I	d,Y,G;I$1,G,K;A	S,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn25954(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;M	E,b2;A	152a,J;C(F)(J),Y;A	136a,L;C(F)(L),S;A	G,E;C	108a,H
C	l0+8(FP),J
A	152a,L;A	144a,U;A$1048576,X;az:D	S,S;C(F)(S),S;I	Y,S,Y;D	Y,Y;q	c,(F)(Y);C(F)(L),Y;I$1,Y,Y;C	Y,(F)(L);C(F)(U),R;b0:A$8,Y;W	R,Y,S;P	S,H;w	LO,H,S,S;I	S,R,R;C	R,(F)(U);W	S,H,S;P$8,R;k	b1;C	c,(F)(U);A	c,R;b1:M	S,ax;Q	b5;b2:
C	l0+8(FP),J
A	152a,L;A	E,H;A	G,E;Q	b6;b3:A$26,H;Q	b6;b4:A$26,H;Q	b6;b5:A	c,H;b6:M	H,am;C	124a,R;W$4,R,U;D	U,U;C(F)(U),U;C(F)(L),L;W	U,L,H;P$8,H;AE	b7;A$29,H;Q	b8;b7:C	U,120a;A E,8a;C H,16a;O ·gcasmFwdFn2322(SB);C 24a,E
A	m+0(FP),K
A	32(K),F
C	l0+8(FP),G
D	G,G;C(F)(G),G;D	G,G;C(F)(G),G;C	120a,J;I	J,G,G;D	G,G;C	E,(F)(G);A	K,E;C	124a,R;A	c,H;b8:M	H,am
C	l4+24(FP),H
V	H,b9;I$20,H,J;D	J,J;I$8,H,L;D	L,L;C(F)(J),G;C	G,104a;C(F)(L),J;V	J,ba;D	H,L;C(F)(L),L;Q	bk;b9:A	c,H;Q	am;ba:A E,8a;C H,16a;O ·gcasmFwdFn26029(SB);C 24a,E;M	E,bb
A	m+0(FP),F
A$26,E;Q	bh;bb:
A	m+0(FP),F
A	32(F),J
C	l4+24(FP),L
I$36,L,R;D	R,R;Z(J)(R),U;P$126,U;Ad	bc;A$24,E;Q	bh;bc:I$8,E,Y;D	Y,Y;C	104a,G;C	G,(J)(Y);I$1,U,U;D	E,Y;A	Y,152a;q	U,(J)(Y);q	U,(J)(R)
C	l1+12(FP),H
I$4,H,R;D	R,R;C(J)(R),R;I$4,E,U;D	U,U;C	R,(J)(U);I$28,L,L;D	L,L;C(J)(L),K;A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn26017(SB);C 32a,E;V	E,bd
A	m+0(FP),H
Q	bg;bd:
A	m+0(FP),E
A	32(E),K;A	152a,G;Z(K)(G),K;be:C	K,128a
C	l3+20(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn26029(SB);C 24a,E;M	E,bf
A	m+0(FP),F
A$26,E;Q	bh;bf:
A	m+0(FP),H
A	32(H),K;I$4,E,G;D	G,G;C	c,(K)(G);D	E,G;C	128a,F;q	F,(K)(G);A	c,E;bg:A	H,F;bh:V	E,bi;A	E,H;A	F,E;Q	am;bi:A	F,E;C	124a,R;Q	b9;bj:W$1,J,J;I$12,L,L;bk:I$8,L,U;D	U,U;C(F)(U),U;P	G,U;k	bl;C	L,116a;C	J,132a
C	l1+12(FP),J
D	J,J;C(F)(J),J;D	J,J;C(F)(J),J;I$4,L,L;D	L,L;C(F)(L),L;I$28,H,R;D	R,R;C(F)(R),K;I	J,L,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;V	E,bm;A	F,E
C	l4+24(FP),H
C	104a,G;C	116a,L;C	124a,R;A	J,F;C	132a,J;bl:P$1,J;k	bj;Q	ba;bm:C	116a,K;D	K,K;Z(J)(K),K;V	K,bn;A	F,E;Q	be;bn:A$29,E;Q	bh

TEXT ·Fn26079(SB),$64-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),L;A	L,48a;I	H,K,K;C	K,44a;D	K,R;Z(L)(R),U;D	H,Y;Z(L)(Y),S;A	S,X;Ar$1,S,$8,S;I	S,X,S;I	U,S,U;I$2,U,U;AD$2,U,$30,U;D	G,S;q	U,(L)(S);I	G,F,U;C	U,40a;Z(L)(Y),Y;Z(L)(R),R;A	R,S;Ar$1,R,$8,R;I	R,S,R;I	Y,R,R;I$2,R,R;AD$2,R,$30,R;D	U,Y;q	R,(L)(Y);W$1,J,E;P$3,J;Aq	a0;s$-2,E,R;AD$1,R,$31,R;V	R,a0;I$1,G,Y;A	c,S;Q	a2;a0:A$2,H;V H,gcasmdivs188;AJ$1,H;u gcasmdivs188;As H,E,E;B gcasmdivd188;gcasmdivs188:T(E,H),8a;O Hp338(SB);C 16a,E;gcasmdivd188:C	44a,K;I	K,E,K;D	K,K;A	48a,G;Z(G)(K),F
C	l0+8(FP),J
I	J,E,J
C	l4+24(FP),L
C	l2+16(FP),R
I	R,L,R;W$1,R,R;D	R,R;D	J,J;Z(G)(J),U;A	U,Y;Ar$1,U,$8,U;I	U,Y,U;I	U,F,F;I$2,F,F;AD$2,F,$30,F;q	F,(G)(R);Z(G)(J),F;Z(G)(K),K;A	K,J;Ar$1,K,$8,K;I	K,J,K;I	K,F,K;I$2,K,K;AD$2,K,$30,K;C	40a,F;I	F,L,F;W$1,F,F;D	F,F;q	K,(G)(F)
g(f)
a1:I$2,Y,Y;a2:I	S,K,X;I$1,X,d;I	S,H,j;I$1,j,n;D	Y,l;D	j,j;Z(L)(j),v;I	v<<3,v,v;I$1,Y,r;D	r,r;I	Y,F,AG;D	n,n;Z(L)(n),AM;D	d,d;Z(L)(d),AP;I	v,AP,v;D	AG,AP;D	X,X;Z(L)(X),AU;I	AU,AM,AM;I	AM<<1,AM,AM;I	v,AM,v;I$8,v,v;AD$4,v,$28,v;q	v,(L)(l);Z(L)(X),l;Z(L)(n),v;Z(L)(d),AM;Z(L)(j),AU;I	v<<3,v,v;I	v,l,l;I	AM,AU,v;I	v<<1,v,v;I	v,l,l;I$8,l,l;AD$4,l,$28,l;q	l,(L)(r);Z(L)(n),l;Z(L)(X),v;Z(L)(d),r;Z(L)(j),AM;I	v<<3,v,v;I	v,l,l;I	r,AM,v;I	v<<1,v,v;I	v,l,l;I$8,l,l;AD$4,l,$28,l;q	l,(L)(AP);Z(L)(j),j;Z(L)(d),d;Z(L)(X),X;Z(L)(n),n;I	d<<3,d,d;I	d,j,d;I	X,n,X;I	X<<1,X,X;I	X,d,X;I$8,X,X;AD$4,X,$28,X;I$1,AG,d;D	d,d;q	X,(L)(d);I$1,S,S;P	S,R;k	a1;Q	a0

TEXT ·Fn26185(SB),$160-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;V	H,a8;V	K,a7;A	32(E),G;I$4,K,F;D	F,F;C(G)(F),J;V	J,a6;I$144,H,J;D	J,J;C(G)(J),H;P	H,K;u	aa
A	E,m+0(FP)
A	F,136a;A	J,128a;V	H,a0
C	K,l1+12(FP)
A E,8a;C H,16a;O ·gcasmFwdFn26107(SB)
A	m+0(FP),E
A	32(E),G;A	128a,K;C	c,(G)(K)
C	l1+12(FP),K
a0:D	K,F;A	F,120a;C(G)(F),G;C	G,84a;A$1,H;A$8,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn38024(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;V	E,a2;C	84a,H;V	H,a3;C	E,96a;I$4,E,F;D	F,F;A	F,112a;A	G,E;A$4,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn38024(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	112a,J;C	E,(F)(J);V	E,a1;C	96a,K;D	K,J;C	84a,L;C	L,(F)(J);A	K,E;Q	a3;a1:A	G,E;C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn26107(SB)
A	m+0(FP),E
A	32(E),K;A	c,H;Q	a4;a2:A	c,E;a3:A	E,H;A	F,K;A	G,E;a4:A	128a,G;C	H,(K)(G);V	H,a5;A	136a,F;A$-1,J;A	c,L;Q	ac;a5:A$-1,E;Q	a9;a6:A$-1,E;Q	a9;a7:A$-1,E;Q	a9;a8:A$-1,E;a9:
C E,r0+16(FP)
g(f)
aa:A	c,E;Q	a9;ab:I$4,L,L;A	R,H;ac:I$1,J,J;D	H,R;C(K)(R),U;P	J,U;Ad	ah;C(K)(F),R;I	R,L,R;D	R,R;C(K)(R),R;D	R,U;I$4,R,Y;D	Y,Y;I$8,R,S;D	S,S;I$12,R,R;D	R,R;C(K)(U),U;C(K)(S),S;C(K)(R),R;C(K)(Y),Y;V	Y,ae;V	S,ae;C	J,68a;C	U,108a;C	Y,64a;C	S,92a;C	R,104a;C	L,88a;A$16,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;M	E,ad;A	K,E;A	136a,F;C	68a,J;C	88a,L;A	G,K;A	128a,G;Q	ae;ad:C	E,100a;D	E,F;C	108a,J;C	J,(G)(F);I$4,E,G;D	G,G;A	G,112a;A	K,E;C	92a,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;A	112a,F;C	E,(G)(F);M	E,af;A	K,E;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	128a,G;A	136a,F;C	68a,J;C	88a,L;ae:A	c,H;Q	ag;af:A	G,144a;A	E,H;C	92a,G;A	K,E;C	64a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	100a,E;I$12,E,F;D	F,F;C	104a,J;A	144a,G;C	J,(G)(F);I$8,E,F;D	F,F;C	92a,J;C	J,(G)(F)
A	m+0(FP),E
A	128a,G;A	136a,F;C	68a,J;C	88a,L;A	144a,K;C	100a,H;ag:C(K)(G),R;I$4,R,U;D	U,U;C(K)(U),Y;I	Y,L,Y;D	Y,Y;C	H,(K)(Y);M	H,ab;V	R,ai;C(K)(U),F;V	F,aj;C	R,80a;A	U,136a;A	c,H;A	c,F;Q	al;ah:A	120a,H;C(K)(H),H;C	H,(K)(R);Q	aa;ai:C	c,(K)(G);A$-1,E
C E,r0+16(FP)
g(f)
aj:A	R,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),K
A	32(K),K;A	128a,G;Q	ai;ak:C	H,76a;C	F,72a;I	F,L,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn26109(SB)
A	m+0(FP),E
A	32(E),K;C	76a,G;I$1,G,H;C	72a,G;I$4,G,F;A	128a,G;C	80a,R;A	136a,U;al:D	R,J;C(K)(J),J;C(K)(U),L;P	J,H;AT	ak;A	L,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	80a,R;Q	aj

TEXT ·Fn26786(SB),$16-40
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),R
C l7+36(FP),U
q(E),Af;V	K,a0;P$1,K;k	a1;A$1,K;a0:A	32(E),E;P$0,R;w	GT,R,c,R;P$0,U;w	GT,U,c,Y;A	c,S;Q	a3;a1:
g(f)
a2:I	d,U,H;I	n,F,G;I	j,L,J;I$1,S,S;A	X,Y;a3:P	R,S;u	a1;A	Y,X;A	H,d;A	J,j;A	G,n;Q	a5;a4:D	G,l;Z(E)(l),l;D	J,v;Z(E)(v),v;W	v,l,l;C	l,v;AS	v->31,l,l;W	v->31,l,l;D	l,v;AD$4,l,$28,l;I$38,l,l;D	H,r;A$26,AG;W	v>>4,AG,v;W$1,Y,Y;I$1,H,H;I$1,J,J;I$1,G,G;P$0,K;w	NE,v,l,l;q	l,(E)(r);a5:M	Y,a4;Q	a2

TEXT ·Fn26794(SB),$112-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),R
q(E),Af;V	G,a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	J,l4+24(FP)
C	L,l5+28(FP)
A	32(E),U;I$24,H,Y;P$0,R;w	GT,R,c,R;P$3,R;A$3,S;w	GE,S,R,R;C	R,72a;A	c,S;Q	a2;a0:
g(f)
a1:I$24,X,n;I$40,X,l;D	l,l;C	v,(U)(l);I$36,X,l;D	l,l;C	AG,(U)(l);I$32,X,l;D	l,l;C	r,(U)(l);I$28,X,X;D	X,X;C	j,(U)(X);D	n,X;Au	F,j,v,j;I	J,j,j;C	j,(U)(X);I$4,S,S;I$1336,Y,Y;A	AM,F;A	d,J;a2:AY$2,R,X;P	X,S;u	a0;AY$2,K,X;I	X<<2,X,X;I$4048,H,d;D	d,d;C(U)(d),d;D	d,d;C(U)(d),d;D	d,d;Z(U)(d),d;I	S,G,j;I$40,j,j;D	j,j;W$4,Y,n;D	n,n;D	Y,l;I	Y,X,X;C(U)(j),j;C(U)(n),n;C(U)(l),l;P$0,S;AF	NE,v;I	v<<2,G,v;I$16,v,r;D	r,r;I$24,v,AG;D	AG,AG;I$32,v,v;D	v,v;C(U)(r),r;C(U)(AG),AG;C(U)(v),v;AK$0,F,a3;A	F,AM;Q	a5;a3:M	l,a4;A	F,AM;Q	a5;a4:C	d,AM;s$31,AM,AM;A$1,AP;AY	AM,AP,AM;A$131077,AU;AN	AM,AU;AF	NE,AM;W	AM,F,AM;A	AM,F
C	l3+20(FP),AM
a5:AK$0,J,a6;A	J,d;Q	a8;a6:M	n,a7;A	J,d;Q	a8;a7:C	d,d;s$31,d,d;A$1,AP;AY	d,AP,d;A$65539,AU;AN	d,AU;AF	NE,d;W	d,J,d;A	d,J
C	l4+24(FP),d
a8:SBFIZ$2,F,$30,F;s$31,l,l;SBFIZ$2,J,$30,J;s$31,n,n;ASR	l,F,F;ASR	n,J,J;V	L,a1;C	X,100a;C	j,68a;C	r,96a;C	AG,92a;C	v,64a;C	F,80a;C	J,76a;C	Y,84a;C	S,88a;A	L,H;A E,8a;C H,16a;O ·gcasmFwdFn26782(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;M	E,a9
C	l5+28(FP),H
A	c,L;C	76a,J;C	80a,R;Q	ae;a9:
C	l5+28(FP),H
D	H,F;C(G)(F),F;C	76a,J;SMULL	J,F,J;AY$3,F,F;W$131072,F,F;C	F,F;I	F,J,F;AI$63,F,aa;A$128,J;W	F,J,F;A	c,L;W	F>>8,L,F;Q	ab;aa:I$128,F,J;Aj$8,J,F;A$128,J;A	c,L;ab:I$4,H,R;D	R,R;C(G)(R),R;C	80a,U;SMULL	U,R,U;AY$3,R,R;W$131072,R,R;C	R,R;I	R,U,R;AI$63,R,ac;W	R,J,J;W	J>>8,L,J;Q	ad;ac:I$128,R,R;Aj$8,R,J;ad:At$6,J,$26,R;At$6,F,$26,J;ae:A	K,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l5+28(FP),L
C	84a,Y;C	88a,S;C	100a,X
C	l4+24(FP),d
C	68a,j;C	64a,v;C	96a,r;C	92a,AG
C	l3+20(FP),AM
A	G,U;A	R,F
C	l2+16(FP),G
C	72a,R;Q	a1

TEXT ·Fn26804(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),E;AA	·_consts+1080(SB),(F,J);I	H,F,F;D	F,F;I	H,J,J;D	J,J;C(E)(J),J;I$140,J,J;D	J,J;Z(E)(J),J;C(E)(F),F;AI$3,J,a0;D	K,J;AD$1,F,$31,F;C	F,(E)(J);A	·_consts+1080(SB),F;I	H,F,F;D	F,F;C(E)(F),F;I$4,K,J;D	J,J;AD$1,F,$31,F;I$16384,F,F;C	F,(E)(J);A	·_consts+1080(SB),F;I	H,F,F;D	F,F;C(E)(F),F;I$8,K,K;D	K,K;AD$1,F,$31,F;I$32768,F,F;C	F,(E)(K);A	·_consts+1096(SB),K;I	H,K,K;D	K,K;C(E)(K),K;D	G,F;AD$1,K,$31,K;C	K,(E)(F);A	·_consts+1096(SB),K;I	H,K,K;D	K,K;C(E)(K),K;I$4,G,F;D	F,F;AD$1,K,$31,K;I$16384,K,K;C	K,(E)(F);A	·_consts+1096(SB),K;I	H,K,H;D	H,H;C(E)(H),H;AD$1,H,$31,H;I$32768,H,H;Q	a1;a0:D	K,J;C	F,(E)(J);I$4,K,J;D	J,J;I$16384,F,F;C	F,(E)(J);A	·_consts+1080(SB),F;I	H,F,F;D	F,F;C(E)(F),F;I$8,K,K;D	K,K;I$32768,F,F;C	F,(E)(K);A	·_consts+1096(SB),K;I	H,K,K;D	K,K;C(E)(K),K;D	G,F;C	K,(E)(F);I$4,G,F;D	F,F;I$16384,K,K;C	K,(E)(F);A	·_consts+1096(SB),K;I	H,K,K;D	K,K;C(E)(K),K;I$32768,K,H;a1:I$8,G,K;D	K,K;C	H,(E)(K)
g(f)

TEXT ·Fn27026(SB),$96-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;A	F,80a;AA	·_consts+1104(SB),(J,L);I	H,J,J;D	J,J;C(F)(J),J;I	H,L,L;D	L,L;C(F)(L),K;A	J,H;A$21244,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);A	·_consts+1120(SB),F
C	l0+8(FP),J
I	J,F,F;D	F,F;A	80a,L;C(L)(F),F;V	F,a0;A	c,E;Q	a2;a0:
g(f)
a1:I$4,E,E;a2:P$28,E;u	a3;I	J,E,F;I$220,F,F;D	F,F;C(L)(F),F;AJ$1,F;u	a1;I	F<<2,J,F;I$396,F,F;D	F,F;C(L)(F),F;V	F,a1;C	E,76a;A	·_consts+1112(SB),R;I	J,R,J;D	J,J;C(L)(J),K;I$1416,F,H
A	m+0(FP),E
A$21244,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	76a,E
C	l0+8(FP),J
A	80a,L;Q	a1;a3:A	c,E;A$1416,H;Q	a5;a4:C	H,68a;C	E,72a;I$12,F,F;D	F,F;C(L)(F),F;A	·_consts+1112(SB),R;I	J,R,J;D	J,J;C(L)(J),K;I	H,F,H
A	m+0(FP),E
A$21244,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);A$22668,F;C	68a,J;I	J,F,H;C	72a,F;I$1,F,E
C	l0+8(FP),J
A	80a,L;a5:A	·_consts+1128(SB),F;I	J,F,F;D	F,F;C(L)(F),F;I$16,F,R;D	R,R;Z(L)(R),R;P	R,E;AT	a4;Q	a0

TEXT ·Fn2713(SB),$80-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;D	H,G;C(K)(G),F;V	F,a0;I$8,H,J;D	J,J;C(K)(J),L;P$0,L;AR	a8;A	G,64a;A	J,56a;A	c,F;A	c,L;Q	aa;a0:A	·_consts+56(SB),G;I	H,G,G;D	G,G;C(K)(G),G;V	G,a1;I$8,H,F;D	F,F;C(K)(F),J;P$0,J;AR	a5;A	F,64a;A	c,G;A	c,J;Q	a7;a1:A	·_consts+64(SB),G;I	H,G,G;D	G,G;C(K)(G),G;V	G,a2;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),K
C	l0+8(FP),H
a2:A	·_consts+72(SB),G;I	H,G,G;D	G,G;C(K)(G),K;V	K,a3;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4
C	l0+8(FP),H
a3:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),K;M	K,a4
g(f)
a4:
g(f)
a5:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),K
C	l0+8(FP),H
Q	a1;a6:C	48a,L;I$4,L,L
C	l0+8(FP),H
A	G,J;A	L,G;a7:C	G,48a;C	J,40a;A	·_consts+56(SB),F;I	H,F,F;D	F,F;C(K)(F),F;I	G,F,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),K;C	40a,G;I$1,G,G;A	64a,F;C(K)(F),J;P	G,J;AH	a6;A	·_consts+56(SB),F
C	l0+8(FP),J
I	J,F,F;D	F,F;C(K)(F),G;Q	a5;a8:A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),K
C	l0+8(FP),H
Q	a0;a9:C	52a,J;I$4,J,J;A	J,F;A	G,L;A	64a,G;aa:C	F,52a;C	L,44a;C(K)(G),G;I	F,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),K;C	44a,G;I$1,G,G;A	56a,F;C(K)(F),J;P	G,J;AH	a9;A	64a,G;C(K)(G),F;Q	a8

TEXT ·Fn2723(SB),$48-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
AD$24,K,$7,G;V	G,a1;P$127,G;u	a2;AD$24,H,$7,F;P$127,F;u	a1;AS$127,F,J;Ag	G,J,J;AS$127,G,L;AD$16,H,$8,R;AD$16,K,$8,U;D	J,Y;Ar$32,J,$32,J;A$33818641,S;Av	S,Y,Y;W	Y,J,J;I	J>>1,Y,J;Aj$38,J,Y;Ag	R,Y,R;Au	U,R,L,R;I	J>>38,L,J;M	J,a0
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,24a;C	F,16a;C	L,20a;C	J,12a;C	R,28a;A	Y,32a;O ·gcasmH343(SB)
C	l0+8(FP),H
C	l1+12(FP),K
C	24a,G;C	16a,F;C	12a,J;C	20a,L;C	28a,R;A	32a,Y;A$33818641,S;a0:V	J,a3;s$65535,R,R;Ag	F,G,G;AD$8,H,$8,F;Ag	F,Y,F;AD$8,K,$8,U;Au	U,F,L,F;s$65535,F,F;s$255,H,H;Ag	Y,H,H;s$255,K,U;Au	U,H,L,H;s$65535,H,H;UDIVW	J,R,L;AY$16,L,L;D	G,R;Av	S,R,R;Ar$32,G,$32,G;W	R,G,G;I	G>>1,R,G;Aj$38,G,G;I	G<<24,L,G;UDIVW	J,F,F;I	F<<8,G,G;UDIVW	J,H,H;I	H,G,K;a1:A	K,E
C E,r0+16(FP)
g(f)
a2:A	H,E
C E,r0+16(FP)
g(f)
a3:O	Tdiv(SB);Ah$0

TEXT ·Fn27245(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;C	80(E),J;W$160,J,L;C	L,80(E);I$2824,H,L;D	L,L;C(F)(L),L;I$228,L,L;D	L,L;C(F)(L),L;A	·_consts+1136(SB),R;I	L,R,R;D	R,R;W$148,J,U;C(F)(R),R;M	R,a0;A$-1,K;Q	a3;a0:A	·_consts+1144(SB),R;I	L,R,R;D	R,R;C(F)(R),R;M	R,a1;A$-1,K;Q	a3;a1:A	·_consts+1152(SB),Y;I	L,Y,Y;D	Y,Y;Z(F)(Y),Y;V	Y,a2;A$-1,K;Q	a3;a2:
A	E,m+0(FP)
C	H,l0+8(FP)
A	F,80a;C	J,68a;C	U,72a;C	L,76a;I$1228,R,K;A	U,H;A$148,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);A	·_consts+1160(SB),F;C	76a,J;I	J,F,F;D	F,F;A	80a,L;C(L)(F),F;C	72a,R;D	R,U;C	F,(L)(U);A	·_consts+1168(SB),F;I	J,F,F;D	F,F;C(L)(F),F;C	68a,U;W$140,U,Y;D	Y,Y;C	F,(L)(Y);A	·_consts+1160(SB),F;I	J,F,F;D	F,F;C(L)(F),F;A	·_consts+1176(SB),Y;I	J,Y,Y;D	Y,Y;C(L)(Y),Y;I$96,Y,Y;D	Y,Y;C(L)(Y),Y;W$144,U,S;D	S,S;s$31,Y,Y;ASR	Y,F,F;C	F,(L)(S);AA	·_consts+1168(SB),(F,Y);I	J,F,F;D	F,F;C(L)(F),F;I	J,Y,J;D	J,J;C(L)(J),J;I$100,J,J;D	J,J;C(L)(J),J;W$136,U,Y;D	Y,Y;s$31,J,J;ASR	J,F,F;C	F,(L)(Y)
A	m+0(FP),E
C	l0+8(FP),H
A	L,F;A	U,J;A	R,U;A	c,K;a3:M	K,a8;W$52,J,K;D	K,K;I$2840,H,G;C(F)(K),K;M	K,a5;W$56,J,L;D	L,L;C(F)(L),L;M	L,a4;D	G,L;A$262,R;C	R,(F)(L);A$24,L;A$2310,R;A	c,Y;Q	a6;a4:D	G,R;A$261,Y;C	Y,(F)(R);A$2309,R;A	L,Y;A$16,L;Q	a6;a5:D	G,S;A$258,X;C	X,(F)(S);W$56,J,S;D	S,S;C(F)(S),Y;A$2306,R;A$12,L;a6:I$2876,H,S;D	S,S;A$8,X;C	X,(F)(S);W$44,J,X;D	X,X;C(F)(X),X;I$2844,H,d;D	d,d;C	X,(F)(d);W$40,J,X;D	X,X;A(F)(X),X;I$2848,H,d;D	d,d;A	X,(F)(d);W$32,J,X;D	X,X;Z(F)(X),X;I$2856,H,d;D	d,d;C	X,(F)(d);W$28,J,X;D	X,X;A(F)(X),X;I$2860,H,d;D	d,d;A	X,(F)(d);D	U,U;C(F)(U),U;I$2868,H,X;D	X,X;C	U,(F)(X);W$140,J,U;D	U,U;C(F)(U),U;I$2872,H,X;D	X,X;C	U,(F)(X);W$132,J,U;D	U,U;C(F)(U),U;I$2880,H,X;D	X,X;C	U,(F)(X);W$124,J,U;D	U,U;C(F)(U),U;I$2884,H,X;D	X,X;C	U,(F)(X);W$20,J,U;D	U,U;C(F)(U),U;I$2888,H,X;D	X,X;C	U,(F)(X);I$2900,H,U;D	U,U;C	K,(F)(U);I$2896,H,K;D	K,K;C	Y,(F)(K);W$16,J,K;D	K,K;C(F)(K),K;I$2892,H,U;D	U,U;C	K,(F)(U);W$108,J,K;D	K,K;C(F)(K),U;I$2904,H,Y;D	Y,Y;C	U,(F)(Y);W$104,J,U;D	U,U;C(F)(U),X;I$2908,H,d;D	d,d;C	X,(F)(d);W$100,J,X;D	X,X;C(F)(X),j;I$2912,H,n;D	n,n;C	j,(F)(n);W$116,J,j;D	j,j;C(F)(j),l;I$2916,H,v;D	v,v;C	l,(F)(v);W$112,J,l;D	l,l;C(F)(l),r;I$2924,H,AG;D	AG,AG;C	r,(F)(AG);I$2920,H,AM;D	AM,AM;C	r,(F)(AM);W$8,J,r;D	r,r;Z(F)(r),r;AI$3,r,a7;D	G,r;C	R,(F)(r);W$48,J,R;D	R,R;C(F)(R),R;C	R,(F)(S);C(F)(K),K;I	K,K,K;C	K,(F)(Y);C(F)(U),K;I	K,K,K;C	K,(F)(d);C(F)(X),K;I	K,K,K;C	K,(F)(n);C(F)(j),K;I	K,K,K;C	K,(F)(v);C(F)(l),K;I	K,K,K;C	K,(F)(AM);C(F)(l),K;I	K,K,K;C	K,(F)(AG);I	L,L,L;a7:I$2944,H,K;D	K,K;C	c,(F)(K);I$2932,H,K;D	K,K;C	L,(F)(K);I$2952,H,K;D	K,K;A	c,(F)(K);I$2960,H,K;D	K,K;C	c,(F)(K);W$72,J,K;D	K,K;C(F)(K),K;I$2948,H,L;D	L,L;C	K,(F)(L);W$60,J,K;D	K,K;C(F)(K),K;I$2928,H,H;D	H,H;C	K,(F)(H);Q	a9;a8:A	c,G;a9:C	J,80(E);A	G,E
C E,r0+16(FP)
g(f)

TEXT ·Fn27501(SB),$160-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),J;A	·_consts+1184(SB),L;I	H,L,L;D	L,L;I$68,H,R;D	R,R;A	R,136a;I$64,H,U;D	U,U;A	U,128a;C(J)(L),L;C(J)(R),Y;C(J)(U),S;V	K,a0;C	Y,84a;C	S,80a;I$4,L,F;D	F,F;D	L,L;C(J)(F),F;C	F,76a;C(J)(L),L;Q	ag;a0:I$8,L,X;D	X,X;C(J)(X),X;P	S,X;k	a1;I$12,L,L;D	L,L;C(J)(L),L;P	Y,L;u	a3;a1:I$44,H,L;D	L,L;C(J)(L),H;A$5,K;A$9434078,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn26098(SB)
A	m+0(FP),E
C	40(E),J;M	J,a2;A	32(E),J
C	l0+8(FP),H
C	l2+16(FP),G
A	136a,R;A	128a,U;Q	a3;a2:
g(f)
a3:A	·_consts+1184(SB),F;I	H,F,F;D	F,F;C(J)(F),F;I$66,F,F;D	F,F;Z(J)(F),F;V	F,a5;I$72,H,F;D	F,F;Z(J)(F),J;P$8,J;u	a4;A	F,120a;A	G,H;A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn27475(SB)
A	m+0(FP),E
A	32(E),G;A	120a,F;Z(G)(F),G;W$9,G,K
C	l2+16(FP),H
A$3,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn27476(SB)
A	m+0(FP),G
A	32(G),J;A	G,E
C	l0+8(FP),H
C	l2+16(FP),G
A	136a,R;A	128a,U;Q	a5;a4:A	G,H;A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn27475(SB)
A	m+0(FP),G
A	32(G),J;A	G,E
C	l0+8(FP),H
C	l2+16(FP),G
A	136a,R;A	128a,U;a5:C(J)(U),K;I$56,H,F;D	F,F;A	F,136a;C(J)(F),L;P	K,L;k	a6;C(J)(R),K;I$60,H,L;D	L,L;C(J)(L),L;P	K,L;AF	NE,K;Q	a7;a6:A$1,K;a7:A	J,144a;C	K,108a;I$4,G,K;D	K,K;A	K,128a;C(J)(K),E;C	E,96a;A$8,H;V H,gcasmdivs520;AJ$1,H;u gcasmdivs520;As H,E,E;B gcasmdivd520;gcasmdivs520:T(E,H),8a;O Hp338(SB);C 16a,E;gcasmdivd520:
C	l2+16(FP),H
D	H,K;A	144a,G;C(G)(K),F;I	E,F,F;C	96a,J;W	E<<3,J,L;M	L,a8;C	108a,L;AY$7,L,R;D	F,F;q	R,(G)(F);Q	a9;a8:A$7,R;W	L,R,L;D	F,F;Z(G)(F),R;C	L,U;s$31,U,U;C	108a,Y;AY	U,Y,U;C	U,U;s$31,L,L;NEG	L,L;A$-2,S;Ak	L,S,L;s	R,L,L;q	L,(G)(F);C(G)(K),F;I	E,F,F;D	F,F;Z(G)(F),L;C	L,L;AL	U,L,L;q	L,(G)(F);A	Y,L;a9:I$1,J,F;A	128a,J;C	F,(G)(J);V	L,aa;A	136a,F;C(G)(F),F;C	F,116a;A$16,E;Q	ac;aa:
g(f)
ab:W$1,F,G;D	G,G;W$1,E,F;C	F,92a;C	F,F;s$31,F,F;Aj	F,G,G;s$1,G,K
A	m+0(FP),E
A E,8a;T(H,K),16a;O ·gcasmFwdFn27475(SB)
A	m+0(FP),E
A	32(E),G
C	l2+16(FP),H
C	116a,F;C	92a,E;ac:P$0,E;AH	ab
C	l0+8(FP),F
I$60,F,F;D	F,F;C(G)(F),G;C	G,112a;A$16,E;Q	ae;ad:W$1,G,G;D	G,G;W$1,E,F;C	F,88a;C	F,F;s$31,F,F;Aj	F,G,G;s$1,G,K
A	m+0(FP),E
A E,8a;T(H,K),16a;O ·gcasmFwdFn27475(SB)
C	l2+16(FP),H
C	112a,G;C	88a,E;ae:P$0,E;AH	ad;Q	aa;af:W$1,S,F;D	F,F;W$1,L,J;C	J,104a;C	J,J;s$31,J,J;Aj	J,F,F;s$1,F,K;A	G,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn27475(SB)
A	m+0(FP),E
A	32(E),J
C	l0+8(FP),H
C	l2+16(FP),G
C	76a,F;A	136a,R;A	128a,U;C	84a,Y;C	80a,S;C	104a,L;ag:P$0,L;AH	af;Q	ai;ah:W$1,Y,J;D	J,J;W$1,F,F;C	F,100a;C	F,F;s$31,F,F;Aj	F,J,F;s$1,F,K;A	G,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn27475(SB)
A	m+0(FP),E
A	32(E),J
C	l0+8(FP),H
C	l2+16(FP),G
A	136a,R;A	128a,U;C	84a,Y;C	100a,F;ai:P$0,F;AH	ah;Q	a3

TEXT ·Fn27546(SB),$80-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;V	H,a1
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),G;I$312,H,F;D	F,F;C(G)(F),F;V	F,a0
C	K,l1+12(FP)
W$4,F,K;D	K,K;C(G)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),H
C	l1+12(FP),K
a0:I$252,H,F;P$0,K;w	GT,K,c,K;Q	a3;a1:
g(f)
a2:C	c,(G)(J);I$4,F,F;W$1,K,K;a3:V	K,a5;C	F,60a;C	K,52a;D	F,J;C	c,(G)(J);I$24,F,J;D	J,J;C	c,(G)(J);I$12,F,J;D	J,J;C	c,(G)(J);I$36,F,J;D	J,J;C(G)(J),L;V	L,a4;A	J,64a;W$4,L,K;D	K,K;C(G)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),H
C	52a,K;C	60a,F;A	64a,J;a4:C	c,(G)(J);I$48,F,J;D	J,J;C(G)(J),L;V	L,a2;A	J,64a;W$4,L,K;D	K,K;C(G)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),H
C	52a,K;C	60a,F;A	64a,J;Q	a2;a5:A$244,K;Q	a7;a6:I$4,K,K;a7:P$252,K;u	a8;I	H,K,F;D	F,F;C(G)(F),J;V	J,a6;A	F,64a;C	K,56a;W$4,J,K;D	K,K;C(G)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),G;A	64a,K;C	c,(G)(K)
C	l0+8(FP),H
C	56a,K;Q	a6;a8:W$4,H,K;D	K,K;C(G)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);Q	a1

TEXT ·Fn27592(SB),$128-32
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
A	32(E),R;A	R,112a;A	·_consts+1176(SB),U;I	K,U,U;D	U,U;C(R)(U),U;I$28,U,Y;D	Y,Y;Z(R)(Y),Y;I$77,U,U;D	U,U;Z(R)(U),U;AA	·_consts+1192(SB),(S,X);I	S,Y,S;D	S,S;Z(R)(S),S;I	X,Y,Y;D	Y,Y;Z(R)(Y),Y;C	S,96a;C	Y,92a;I$248,G,X;I$96,H,d;A$4344,j;I	G,j,j;A$4332,n;I	G,n,n;P$0,U;A$1,U;A$3,l;w	NE,U,l,U;A	H,l;Q	a1;a0:I	Y,H,H;I	S,d,d;I$1336,X,X;W$1,U,U;I$32,j,j;I$4,n,n;a1:V	U,a3;C	d,76a;C	j,72a;C	n,68a;C	H,84a;C	X,88a;C	U,80a;W$4,X,v;D	v,v;C(R)(v),v;D	Y,r;s$31,v,v;Aj	v,r,r;V	r,a2;D	n,F;C(R)(F),F;C	L,J;ASR	v,J,J;I	F,J,F;A	H,K;A	r,G;A	F,H;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	84a,H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
A	112a,R;C	80a,U;C	92a,Y;C	96a,S;C	88a,X;C	76a,d;C	72a,j;C	68a,n
C	l0+8(FP),l
a2:D	X,v;C(R)(v),v;D	S,r;s$31,v,v;Aj	v,r,r;V	r,a0;s$31,J,F;Aj	v,F,F;I	j,F,H;A	d,K;A	r,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	84a,H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
A	112a,R;C	80a,U;C	92a,Y;C	96a,S;C	88a,X;C	76a,d;C	72a,j;C	68a,n
C	l0+8(FP),l
Q	a0;a3:V	Y,a4;A	·_consts+1208(SB),F;I	G,F,F;D	F,F;C(R)(F),F;I	F,L,H;I$192,l,K;A	Y,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
A	112a,R;C	92a,Y;C	96a,S
C	l0+8(FP),l
a4:V	S,a5;s$31,J,F;I	G,F,F;A$4444,J;I	F,J,H;I$224,l,K;A	S,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
A	112a,R;C	92a,Y;C	96a,S
C	l0+8(FP),l
a5:I$256,l,U;D	U,U;C(R)(U),H;A	·_consts+1216(SB),U;I	G,U,U;D	U,U;C	H,(R)(U);I$260,l,U;D	U,U;C(R)(U),U;A	·_consts+1224(SB),X;I	G,X,X;D	X,X;C	U,(R)(X);V	Y,a6;I$264,l,K;A	Y,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
A	112a,R;C	96a,S
C	l0+8(FP),l
a6:V	S,a7;A	·_consts+1224(SB),F;I	G,F,F;D	F,F;C(R)(F),H;I$296,l,K;A	S,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	l2+16(FP),G
C	l0+8(FP),l
a7:A$151592,F;I	G,F,H;I$328,l,K;A$1432,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
C	l0+8(FP),F
I$1760,F,J;D	J,J;A	112a,L;C(L)(J),J;A	·_consts+1232(SB),R
C	l2+16(FP),U
I	U,R,R;D	R,R;C	J,(L)(R);A	·_consts+1240(SB),J;I	U,J,J;D	J,J;C(L)(J),H;I$1764,F,K
A	m+0(FP),E
A$192,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);A	·_consts+1248(SB),F
C	l1+12(FP),J
I	J,F,F;D	F,F;A	112a,L;C(L)(F),F;P$1,F;k	a8;A$21296,F
C	l3+20(FP),J
I	J,F,H
C	l0+8(FP),F
I$1960,F,K
A	m+0(FP),E
A$2464,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);a8:A$97212,F
C	l2+16(FP),J
I	J,F,H;A$4424,F
C	l0+8(FP),J
I	J,F,K
A	m+0(FP),E
A$14872,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);AA	·_consts+1256(SB),(F,J)
C	l1+12(FP),L
I	F,L,F;D	F,F;A	112a,R;C(R)(F),F;C	F,108a;I	J,L,F;D	F,F;C(R)(F),F;C	F,104a;A	·_consts+1272(SB),F;I	L,F,F;D	F,F;Z(R)(F),F;A	·_consts+1200(SB),J;I	F,J,F;D	F,F;Z(R)(F),H;C	H,64a
C	l4+24(FP),E
V H,gcasmdivs1120;AJ$1,H;u gcasmdivs1120;As H,E,E;B gcasmdivd1120;gcasmdivs1120:T(E,H),8a;O Hp338(SB);C 16a,E;gcasmdivd1120:C	E,100a
C	l5+28(FP),E
C	64a,H;V H,gcasmdivs1136;AJ$1,H;u gcasmdivs1136;As H,E,E;B gcasmdivd1136;gcasmdivs1136:T(E,H),8a;O Hp338(SB);C 16a,E;gcasmdivd1136:A	·_consts+1280(SB),F
C	l0+8(FP),J
I	J,F,F;D	F,F;A	112a,J;C(J)(F),F;C	100a,L;C	104a,R;Ag	R,L,L;AY$5,L,L;I	L<<2,L,L;C	108a,R;I	R,L,L;AY$5,E,R;I	R<<2,R,R;I	R,L,L;I$4,L,L;D	L,L;C	F,(J)(L)
g(f)

TEXT ·Fn27709(SB),$16-40
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),R
C l7+36(FP),U
A	32(E),E;I	H,H,H;I	G,G,G;P$0,L;w	GT,L,c,L;P$0,J;w	GT,J,c,J;A	c,Y;A	c,S;A	c,X;Q	a1;a0:C	n,j;I	K<<1,H,H;I	F<<1,G,G;I	S,j,S;I$1,Y,Y;A	d,J;a1:P	L,Y;u	a4;A	J,d;A	c,j;A	c,n;Q	a3;a2:I	j,H,l;D	l,l;AB(E)(l),l;I	G,j,v;D	v,v;AB(E)(v),v;W	v,l,l;Ag	l,l,v;D	v,v;I	n,l,n;I	v,X,X;W$1,J,J;I$2,j,j;a3:M	J,a2;Q	a0;a4:D	U,H;A	S,(E)(H);D	R,H;A	X,(E)(H)
g(f)

TEXT ·Fn29074(SB),$112-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;A	F,96a;A$257552,F;I	H,F,F;A$381960,J;I	H,J,K;A	F,H;A$48,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);AA	·_consts+1288(SB),(F,J)
C	l0+8(FP),L
I	L,F,F;D	F,F;A	96a,R;C(R)(F),F;I	L,J,J;D	J,J;C	F,(R)(J);AA	·_consts+1304(SB),(F,J);I	L,F,F;D	F,F;C(R)(F),F;I	L,J,J;D	J,J;C	F,(R)(J);A$257952,F;I	L,F,H;A$382072,F;I	L,F,K
A	m+0(FP),E
A$64,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);A$258016,F
C	l0+8(FP),J
I	J,F,H;A$382136,F;I	J,F,K
A	m+0(FP),E
A$64,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);AA	·_consts+1320(SB),(F,J)
C	l0+8(FP),L
I	L,F,F;D	F,F;A	96a,R;C(R)(F),F;I	L,J,J;D	J,J;C	F,(R)(J);A$383424,F;I	L,F,H;A$382360,F;I	L,F,K
A	m+0(FP),E
A$712,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
C	l0+8(FP),F
D	F,J;A	J,88a;A	96a,L;C(L)(J),J;A$69512,L;I	J,L,H;A$383072,J;I	F,J,K
A	m+0(FP),E
A$76,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);AA	·_consts+1336(SB),(F,J)
C	l0+8(FP),H
I	H,F,F;D	F,F;A	96a,L;C(L)(F),F;I	H,J,J;D	J,J;C	F,(L)(J);AA	·_consts+1352(SB),(F,J);I	H,F,F;D	F,F;C(L)(F),F;I	H,J,J;D	J,J;C	F,(L)(J);A	·_consts+1368(SB),F;I	H,F,F;D	F,F;Z(L)(F),F;A$253,J;AN	J,F;u	a0;A	·_consts+1376(SB),K;I	H,K,K;D	K,K;Z(L)(K),K;C	K,64a;A$261936,E;A$1,G;Q	a2;a0:
g(f)
a1:I$4,E,E;a2:A$261964,F;P	F,E;u	a0;I	E,H,F;D	F,F;C(L)(F),J;A$261948,R;P	R,E;u	a3;A$1,R;Q	aa;a3:C	E,68a;A	F,80a;C	J,72a;C	G,76a
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn28601(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;M	E,a4;A	88a,F;Q	a5;a4:A	88a,F;C(G)(F),J;A	·_consts+1384(SB),L;I	J,L,J;D	J,J;C(G)(J),J;V	J,a6;a5:C	68a,E
C	l0+8(FP),H
C	64a,K;A	80a,F;C	72a,J;A	G,L;C	76a,G;A	G,R;Q	aa;a6:C	72a,E;M	E,a7
C	l0+8(FP),H
C	64a,K;A	80a,F;A	E,J;A	G,L;C	76a,G;A	G,R;C	68a,E;Q	aa;a7:I$1244,E,J;D	J,J;C(G)(J),J;A	·_consts+1392(SB),L
C	l0+8(FP),H
I	H,L,L;D	L,L;C(G)(L),L;I	L<<2,H,L;A$244140,R;I	R,L,L;D	L,L;C(G)(L),L;I$1244,L,R;D	R,R;C(G)(R),R;P	J,R;k	a8;I$1252,E,J;D	J,J;C(G)(J),J;I$1252,L,L;D	L,L;C(G)(L),L;P	J,L;AF	EQ,J;Q	a9;a8:A	c,J;a9:C	64a,L;AL	L,J,J;A	L,K;A	80a,F;A	G,L;A	J,G;A	G,R;A	E,J;C	68a,E;aa:V	J,a1;AI$0,R,a1;C	c,(L)(F);D	J,F;C(L)(F),J;W$1,J,J;C	J,(L)(F);Q	a1

TEXT ·Fn29180(SB),$272-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;A	F,256a;V	K,a0
A	E,m+0(FP)
C	G,l2+16(FP)
A	·_consts+1424(SB),J;I	H,J,J;D	J,J;C	c,(F)(J);A	·_consts+1432(SB),J;I	H,J,J;D	J,J;C	c,(F)(J);A	·_consts+1400(SB),J;I	H,J,J;D	J,J;C	G,(F)(J);A	·_consts+1408(SB),J;I	H,J,J;D	J,J;C	K,(F)(J);A	·_consts+1416(SB),J;I	H,J,J;D	J,J;C	c,(F)(J);A	·_consts+1440(SB),J;I	H,J,J;D	J,J;C	G,(F)(J);A	·_consts+1448(SB),J;I	H,J,J;D	J,J;C	G,(F)(J);A$11792,F;I	F,H,H;A	c,K;A$240,G;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB);A	c,E
C	l2+16(FP),H
A	256a,K;A	c,G;Q	a3;a0:A	·_consts+1400(SB),J;I	H,J,J;D	J,J;A$49,L;C	L,(F)(J);A	·_consts+1408(SB),J;I	H,J,J;D	J,J;C	H,(F)(J);A$11792,F;I	F,H,H;A	c,K;A$240,G;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB);A	·_consts+1416(SB),F
C	l0+8(FP),J
I	J,F,F;D	F,F;A	256a,L;C	c,(L)(F);A	·_consts+1424(SB),F;I	J,F,F;D	F,F;A	c,(L)(F);A	·_consts+1432(SB),F;I	J,F,F;D	F,F;A	c,(L)(F);a1:
g(f)
a2:C	G,72a;C	E,76a;A	·_consts+1408(SB),H
C	l0+8(FP),F
I	F,H,H;D	H,H;C(K)(H),H;I	G,H,H;I$16,H,G;D	G,G;t(K)(G),F1;A	·_consts+1456(SB),J;I	F,J,J;D	J,J;t(K)(J),F2;D	H,L;I$8,H,R;D	R,R;I$32,H,U;D	U,U;A	U,248a;I$24,H,U;D	U,U;A	U,240a;I$40,H,U;D	U,U;A	U,232a;I$48,H,U;D	U,U;A	U,224a;I$56,H,U;D	U,U;A	U,216a;I$64,H,U;D	U,U;A	U,208a;I$72,H,U;D	U,U;A	U,200a;I$80,H,U;D	U,U;A	U,192a;I$88,H,U;D	U,U;A	U,184a;I$96,H,U;D	U,U;A	U,176a;I$104,H,U;D	U,U;A	U,168a;I$112,H,U;D	U,U;A	U,160a;I$120,H,U;D	U,U;A	U,152a;I$128,H,U;D	U,U;A	U,144a;I$136,H,U;D	U,U;A	U,136a;I$144,H,U;D	U,U;A	U,128a;I$152,H,U;D	U,U;A	U,120a;I$160,H,U;D	U,U;A	U,112a;I$168,H,U;D	U,U;A	U,104a;I$184,H,U;D	U,U;A	U,96a;I$176,H,H;D	H,H;A	H,88a;AZ	F1,F2,F1;t	F1,(K)(J);t(K)(L),F1;A	·_consts+1464(SB),H;I	F,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);t(K)(R),F1;A	·_consts+1472(SB),H;I	F,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);t(K)(G),F0
A	m+0(FP),E
A E,8a;t F0,16a;O ·gcasmFwdFn37882(SB);t 24a,F0
A	m+0(FP),E
A	32(E),H;A	·_consts+1480(SB),K
C	l0+8(FP),G
I	G,K,K;D	K,K;t(H)(K),F1;AZ	F1,F0,F1;t	F1,(H)(K);A	248a,K;t(H)(K),F0;t	F0,80a;A E,8a;t F0,16a;O ·gcasmFwdFn37882(SB);t 24a,F0
A	m+0(FP),E
A	32(E),K;A	·_consts+1488(SB),H
C	l0+8(FP),G
I	G,H,H;D	H,H;t(K)(H),F1;AZ	F1,F0,F1;t	F1,(K)(H);A	240a,H;t(K)(H),F1;A	·_consts+1496(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	·_consts+1504(SB),H;I	G,H,H;D	H,H;t(K)(H),F1;t	80a,F2;AZ	F2,F1,F1;t	F1,(K)(H);A	232a,H;t(K)(H),F1;A	·_consts+1512(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	224a,H;t(K)(H),F1;A	·_consts+1520(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	216a,H;t(K)(H),F1;A	·_consts+1528(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	208a,H;t(K)(H),F1;A	·_consts+1536(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	200a,H;t(K)(H),F1;A	·_consts+1544(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	192a,H;t(K)(H),F1;A	·_consts+1552(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	184a,H;t(K)(H),F1;A	·_consts+1560(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	176a,H;t(K)(H),F1;A	·_consts+1568(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	168a,H;t(K)(H),F1;A	·_consts+1576(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	160a,H;t(K)(H),F1;A	·_consts+1584(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	152a,H;t(K)(H),F1;A	·_consts+1592(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	144a,H;t(K)(H),F1;A	·_consts+1600(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	136a,H;t(K)(H),F1;A	·_consts+1608(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	128a,H;t(K)(H),F1;A	·_consts+1616(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	120a,H;t(K)(H),F1;A	·_consts+1624(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	112a,H;t(K)(H),F1;A	·_consts+1632(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	104a,H;t(K)(H),F1;A	·_consts+1640(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	96a,H;t(K)(H),F1;A	·_consts+1648(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	88a,H;t(K)(H),F1;A	·_consts+1656(SB),H;I	G,H,H;D	H,H;t(K)(H),F2;AZ	F1,F2,F1;t	F1,(K)(H);A	·_consts+1448(SB),H;I	G,H,H;D	H,H;C(K)(H),H;C	76a,F;I$1,F,F;C	72a,J;I$240,J,J;A	F,E;A	J,G;a3:P	E,H;AH	a2;Q	a1

TEXT ·Fn29425(SB),$16-24
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;I$40,H,K;D	K,K;t(E)(K),F1;I$32,H,K;D	K,K;t(E)(K),F2;I$56,H,K;D	K,K;t(E)(K),F3;FSUBD	F2,F1,F1;t	·gcf64_3f847ae147ae147b(SB),F4;Al	F2,F4;BPL	a0;I$16,H,K;D	K,K;t(E)(K),F5;t	·gcf64_3eb0c6f7a0b5ed8d(SB),F6;AZ	F2,F6,F2;FDIVD	F2,F5,F2;t$(5.0),F5;Al	F5,F2;BPL	a0;I$80,H,K;D	K,K;t(E)(K),F2;FSUBD	F2,F3,F3;a0:Al	F1,F4;BPL	a1;I$16,H,H;D	H,H;t(E)(H),F2;t$(1.0),F4;FSUBD	F3,F4,F3;t	·gcf64_4059000000000000(SB),F5;FMULD	F3,F5,F3;t	·gcf64_bf747ae147ae147b(SB),F5;FMULD	F3,F5,F3;t$(-0.25),F5;FMULD	F1,F5,F1;FDIVD	F2,F1,F1;AZ	F1,F4,F1;AZ	F1,F3,F1;Q	a2;a1:t$(1.0),F1;a2:t$(0.75),F2;Al	F1,F2;BMI	a3;t$(0.75),F1;a3:t	F1,F0
t F0,r0+16(FP)
g(f)

TEXT ·Fn2944(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;I$64,H,J;D	J,J;A(F)(J),L;D	G,R;I	R<<3,L,R;A	R,(F)(J);y	R,L;Ad	a0;I$72,H,J;D	J,J;A(F)(J),R;I$1,R,R;A	R,(F)(J);a0:AD$3,L,$7,F;A$128,J;W	F,J,J;P	J,G;AT	a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,80a;C	J,84a;I$80,H,L;C	L,72a;I	H,F,F;I$80,F,H;A	J,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	72a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn2945(SB);C	80a,F;AS$255,F,F
C	l2+16(FP),J
P	F,J;Ad	a1;C	84a,E;Q	a7;a1:C	84a,E;Q	a5;a2:A	c,J;a3:W	J,G,G;V	G,a4;I	F,H,F;I$80,F,H;I	J,K,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);a4:
g(f)
a5:
C	l0+8(FP),H
C	l1+12(FP),K
A	J,G;A	E,J;A	c,F
A	m+0(FP),E
Q	a3;a6:A	F,E;a7:C	E,76a
C	l1+12(FP),G
I	G,E,K
A	m+0(FP),E
C	l0+8(FP),H
A E,8a;T(H,K),16a;O ·gcasmFwdFn2945(SB);C	76a,G;I$128,G,F;I$255,G,G
C	l2+16(FP),J
P	G,J;AQ	a6;A	F,E;Q	a5

TEXT ·Fn29553(SB),$16-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),R
A	32(E),E;A	·_consts+1664(SB),U;I	H,U,U;D	U,U;C(E)(U),U;AK$31,U,a0;A	·_consts+1672(SB),U;I	U,H,U;D	U,U;C(E)(U),U;AK$31,U,a1;D	R,H;C	J,(E)(H);D	L,H;C	F,(E)(H)
g(f)
a0:A	·_consts+1688(SB),Y;I	G,Y,Y;D	Y,Y;Z(E)(Y),Y;A$1336,S;Au	S,H,K,X;I$248,X,X;D	X,X;C(E)(X),X;s$31,X,X;A$1,d;AY	X,d,j;At$1,j,$31,j;W	U,j,U;C	U,U;ASR	X,U,U;W	U,Y,U;A	·_consts+1672(SB),Y;I	Y,H,Y;D	Y,Y;P	U,J;w	HI,U,J,J;P$0,U;w	GE,J,c,J;C(E)(Y),U;AI$31,U,a2;a1:A	·_consts+1680(SB),Y;I	G,Y,G;D	G,G;Z(E)(G),G;A$1336,Y;Au	Y,H,K,H;I$244,H,H;D	H,H;C(E)(H),H;s$31,H,H;A$1,K;AY	H,K,K;At$1,K,$31,K;W	U,K,K;C	K,K;ASR	H,K,H;W	H,G,H;P	H,F;w	HI,H,F,K;P$0,H;w	GE,K,c,F;a2:D	L,H;C	F,(E)(H);D	R,H;C	J,(E)(H)
g(f)

TEXT ·Fn29762(SB),$16-44
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),R
C l7+36(FP),U
q(E),Af;P$3,K;AT	a0;A$3,Y;Q	a1;a0:A	K,Y;a1:A	32(E),S;AY$2,F,F;I	F<<1,F,F;I	L,F,F;I	Y<<2,F,F;I$100,F,F;D	F,F;C(S)(F),F;V	K,af;V	H,a2;A$512,G;Q	a3;a2:I	J<<3,L,J;I	G<<2,J,G;I$1568,G,G;D	G,G;C(S)(G),G;a3:I	F,G,G;AE	a4;A	G,F;Q	af;a4:M	H,a5;A	c,E;Q	aa;a5:C	H,F;C	R,J;s$31,J,J;ASR	J,F,F;AY	J,F,J;M	U,a6;W	J,H,R;P$1,R;AH	a6;P$2,F;AW	a6;A$7,E;Q	aa;a6:P$0,F;AF	EQ,F;P$1,U;AF	EQ,R;AN	R,F;u	a7;A$7,E;Q	aa;a7:P	J,H;k	a8;A$7,E;Q	a9;a8:A$14,E;a9:P$2,U;u	aa;A$14,E;aa:P$15,K;AT	ab;A$15,H;Q	ac;ab:A	K,H;ac:A$104,F;Au	E,L,F,F;I	H<<2,F,H;I$1580,H,H;D	H,H;C(S)(H),H;P$14,K;Ad	ad;W$14,K,K;CLZW	K,K;AY$10,K,K;AS$32256,K,K;Q	ae;ad:A	c,K;ae:I	H,K,H;I	G,H,F;af:A	F,E
C E,r0+40(FP)
g(f)

TEXT ·Fn29863(SB),$16-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
q(E),Af;P$0,F;AR	a2;P$0,G;AR	a2;V	K,a0;A	c,L;Q	a1;a0:A$3,L;a1:A	32(E),E;I	H,L,L;P$0,K;AF	NE,K;I	H,K,H;Q	a4;a2:
g(f)
a3:I	J,R,H;I	J,K,L;W$1,F,F;A	U,G;a4:A	L,K;A	H,R;A	G,U;Q	a6;a5:W$1,G,G;I$4,L,L;I$4,H,H;a6:D	L,Y;Z(E)(Y),Y;P$255,Y;u	a7;D	H,S;Z(E)(S),X;Ag	Y,X,X;A$32897,d;Ag	d,X,X;AD$23,X,$9,X;q	X,(E)(S);I$1,H,S;D	S,S;Z(E)(S),X;Ag	Y,X,X;Ag	d,X,X;AD$23,X,$9,X;q	X,(E)(S);I$2,H,S;D	S,S;Z(E)(S),X;Ag	Y,X,Y;Ag	d,Y,Y;AD$23,Y,$9,Y;q	Y,(E)(S);Q	a8;a7:A$32897,d;a8:P$1,G;k	a5;P$1,F;AH	a3;Q	a2

TEXT ·Fn29935(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	K,F;C(G)(F),F;D	H,H;C(G)(H),H;W$4,K,K;D	K,K;C(G)(K),K;AD$24,F,$8,G;D	H,J;I	J>>24,G,G;D	K,J;W	J>>24,G,G;P$256,G;AT	a0;MVN	G,J;AD$24,J,$8,G;a0:s$255,F,J;s$255,H,L;I	L,J,J;s$255,K,L;W	L,J,J;P$256,J;AT	a1;MVN	J,L;AD$24,L,$8,J;a1:AD$16,F,$8,L;AD$16,H,$8,R;I	R,L,L;AD$16,K,$8,R;W	R,L,L;P$256,L;AT	a2;MVN	L,R;AD$24,R,$8,L;a2:AD$8,F,$8,F;AD$8,H,$8,H;I	H,F,H;AD$8,K,$8,K;W	K,H,H;P$256,H;AT	a3;MVN	H,K;AD$24,K,$8,H;a3:I	G<<24,J,K;I	L<<16,K,K;I	H<<8,K,E
C E,r0+16(FP)
g(f)

TEXT ·Fn30065(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$84,H,F;D	F,F;C(G)(F),J;A	·_consts+1696(SB),L;W$4,J,R;D	R,R;W$3,J,U;D	U,U;W$2,J,Y;D	Y,Y;W$1,J,S;D	S,S;I$88,H,X;D	X,X;C(G)(X),d;I	d<<1,L,L;D	L,L;AB(G)(L),L;I	L,K,K;I$96,K,L;D	L,L;Z(G)(L),L;q	L,(G)(R);I$97,K,L;D	L,L;Z(G)(L),L;q	L,(G)(U);I$98,K,L;D	L,L;Z(G)(L),L;q	L,(G)(Y);I$99,K,L;D	L,L;Z(G)(L),L;q	L,(G)(S);C(G)(X),L;s$3,L,L;P$3,L;u	a0;I$67,K,L;D	L,L;Z(G)(L),L;D	J,R;q	L,(G)(R);I$35,K,L;D	L,L;Z(G)(L),L;I$1,J,R;D	R,R;q	L,(G)(R);I$3,K,K;D	K,K;Z(G)(K),K;I$2,J,J;D	J,J;q	K,(G)(J);Q	a1;a0:I$4,J,K;D	K,K;C(G)(K),K;D	J,J;C	K,(G)(J);a1:C(G)(X),K;I$1,K,J;C	J,(G)(X);P$15,K;u	a2;A	·_consts+1704(SB),J;I	J,K,K;D	K,K;Z(G)(K),K;I	K,H,H;I$44,H,H;C	H,(G)(F);a2:AF	NE,E
C E,r0+16(FP)
g(f)

TEXT ·Fn30199(SB),$16-32
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
q(E),Af;P$0,G;AR	a0;C	L,L;s$31,L,L;A$-1,R;AY	L,R,L;C	L,L;A	32(E),E;MVN	L,R;Q	a2;a0:
g(f)
a1:W$1,G,G;I$4,F,F;I$4,J,J;A	Y,K;a2:D	F,U;AB(E)(U),U;I$2,K,Y;D	Y,S;AO(E)(S),S;D	H,X;AO(E)(X),X;D	K,K;AO(E)(K),K;I$2,H,H;D	H,d;AO(E)(d),d;I	X<<3,X,j;I	j,S,j;I	K,d,n;I	n<<1,n,n;I	n,j,j;I$8,j,j;C	j,j;I	j->4,U,U;D	J,j;I$2,F,n;D	n,n;I	d<<3,d,d;I	K,d,K;I	S,X,S;I	S<<1,S,S;I	K,S,K;I$8,K,K;C	K,K;I$2,J,S;D	S,S;P	R,U;CSINV	LT,U,L,X;P$0,U;w	GE,X,c,U;AO	U,(E)(j);AB(E)(n),U;I	K->4,U,K;P	R,K;CSINV	LT,K,L,U;P$0,K;w	GE,U,c,K;AO	K,(E)(S);P$1,G;k	a1;Q	a0

TEXT ·Fn30296(SB),$128-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;C	80(E),J;W$16,J,L;C	L,80(E);I$364,H,R;D	R,R;W$8,J,U;D	U,U;D	L,L;I$244,H,Y;D	Y,Y;C(F)(R),R;A	c,(F)(U);A	c,(F)(L);C(F)(Y),L;P$0,L;AR	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	J,84a;C	R,80a;A	Y,112a;I$248,H,U;A	c,K;Q	a2;a0:C	J,80(E)
g(f)
a1:I$4,U,U;A	S,K;a2:D	U,S;C(F)(S),S;I$20,S,S;D	S,S;C(F)(S),S;I	S<<2,J,X;W$16,X,X;D	X,X;C(F)(X),d;M	d,a4;C	U,92a;A	X,104a;C	K,88a;I	S<<2,H,L;I$88,L,L;D	L,L;C(F)(L),d;M	d,a3;C	S,76a;A	L,96a;A E,8a;C H,16a;O ·gcasmFwdFn30354(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a5;A	32(K),F;A	96a,J;C	E,(F)(J)
C	l0+8(FP),H
C	80a,R;C	76a,S;A	E,d;A	K,E;a3:I	S<<2,R,J;I$92,J,J;D	J,J;C(F)(J),G;A	d,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn30280(SB)
A	m+0(FP),E
C	40(E),F;M	F,a5;A	32(E),F;A	104a,J;A$1,R;C	R,(F)(J);A	112a,J;C(F)(J),L
C	l0+8(FP),H
C	88a,K;C	84a,J;C	80a,R;C	92a,U;A	112a,Y;a4:I$1,K,S;P	S,L;AH	a1;Q	a0;a5:
g(f)

TEXT ·Fn310(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,80a;W$16,J,L;C	L,80(E);I$28,H,L;D	L,L;C(F)(L),L;P$1,L;k	a5;I$56,H,L;D	L,L;Z(F)(L),L;I$48,H,H;C	H,84a;P$4,L;k	a0;D	H,L;A(F)(L),L;W$8,J,R;D	R,R;A	L,(F)(R);Q	a2;a0:
C	K,l1+12(FP)
W$8,J,K;A$1,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a8;M	E,a1;A$9,E;Q	a4;a1:A	32(F),J;C	80a,R;W$8,R,U;D	U,U;A(J)(U),L;A	F,E;C	84a,H
C	l1+12(FP),K
A	R,J;a2:AK$63,L,a3;Aj$1,L,F;A$-8543223759426509416,J;Aw	J,F,F;Aj$28,F,F;A$1000000000,J;MSUB	F,L,J,G;A	K,H;A	F,K;A E,8a;C H,16a;STP(K,G),24a;O ·gcasmFwdFn309(SB)
A	m+0(FP),F
C	40(F),J;M	J,a8;Q	a7;a3:A$1,H;A$9434711,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),E
C	40(E),F;M	F,a8;A	E,F;A$1,E;a4:A	E,H;A$1,K;C	84a,G;A	F,E;Q	a6;a5:A$1,H;A	H,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;M	G,a8;A$1,H;A	c,K;A	c,G;a6:A	c,F;A	G,J;A	c,G;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),R;M	R,a8;A	L,F;a7:C	80a,E;C	E,80(F)
g(f)
a8:
g(f)

TEXT ·Fn31080(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$8,H,F;D	F,F;C(G)(F),F;V	F,a3;D	H,J;Z(G)(J),J;V	J,a2;P$3,J;k	a1;I$20,H,J;D	J,J;C(G)(J),L;I$16,H,R;D	R,R;C(G)(R),U;W	U,K,U;P	U,L;AQ	a0;I$12,H,L;D	L,L;I$1,F,U;D	U,U;Z(G)(U),U;D	F,Y;Z(G)(Y),Y;C(G)(L),L;AL	Y<<8,U,U;I$2,F,Y;Q	a6;a0:I$24,H,H;D	H,H;Z(G)(H),H;Q	a4;a1:A	c,H;Q	a4;a2:I	F,K,H;D	H,H;Z(G)(H),H;Q	a4;a3:A	c,H;a4:A	H,E
C E,r0+16(FP)
g(f)
a5:A	U,Y;A	S,U;a6:P	U,K;AT	a8;I$2,Y,S;D	S,S;Z(G)(S),S;I$1,Y,X;D	X,X;Z(G)(X),X;AL	X<<8,S,S;P	S,K;AT	a7;I$3,Y,U;I	L,F,Y;P	Y,U;AT	a5;A	c,H;Q	a4;a7:D	Y,K;Z(G)(K),K;I$24,H,F;D	F,F;q	K,(G)(F);W	U,S,F;C	F,(G)(J);C	U,(G)(R);A	K,H;Q	a4;a8:A	c,H;Q	a4

TEXT ·Fn311(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,80a;W$16,J,L;C	L,80(E);I$28,H,L;D	L,L;C(F)(L),L;P$1,L;k	a5;I$56,H,L;D	L,L;Z(F)(L),L;I$48,H,H;C	H,84a;P$4,L;k	a0;D	H,L;A(F)(L),L;W$8,J,R;D	R,R;A	L,(F)(R);Q	a2;a0:
C	K,l1+12(FP)
W$8,J,K;A$1,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a8;M	E,a1;A$9,E;Q	a4;a1:A	32(F),J;C	80a,R;W$8,R,U;D	U,U;A(J)(U),L;A	F,E;C	84a,H
C	l1+12(FP),K
A	R,J;a2:AK$63,L,a3;A$-8775337516792518218,F;Aw	F,L,F;Aj$19,F,F;A$1000000,J;MSUB	F,L,J,J;A$1000,L;Av	J,L,G;A	K,H;A	F,K;A E,8a;C H,16a;STP(K,G),24a;O ·gcasmFwdFn309(SB)
A	m+0(FP),F
C	40(F),J;M	J,a8;Q	a7;a3:A$1,H;A$9434711,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),E
C	40(E),F;M	F,a8;A	E,F;A$1,E;a4:A	E,H;A$1,K;C	84a,G;A	F,E;Q	a6;a5:A$1,H;A	H,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;M	G,a8;A$1,H;A	c,K;A	c,G;a6:A	c,F;A	G,J;A	c,G;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),R;M	R,a8;A	L,F;a7:C	80a,E;C	E,80(F)
g(f)
a8:
g(f)

TEXT ·Fn3125(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),J;C	80(E),L;W$16,L,F;C	F,80(E);W$8,L,R;D	R,R;A	c,(J)(R);D	F,U;A	c,(J)(U);I$8,H,Y;D	Y,Y;Z(J)(Y),Y;P$6,Y;u	a0;I$9,H,K;D	K,K;Z(J)(K),K;V	K,a5;D	H,K;C(J)(K),K;D	K,K;C(J)(K),G;I$1,G,G;C	G,(J)(K);Q	a5;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	L,76a;A	R,96a;A	U,88a;D	H,R;A	R,80a;C(J)(R),R;I$16,R,U;D	U,U;C(J)(U),J;I$20,R,H;AD$1,J,$31,K;W$8,L,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn3134(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a6;A	32(J),H;M	E,a2
C	l0+8(FP),K
I$9,K,G;D	G,G;Z(H)(G),G;M	G,a1;A	J,E;A	K,H;C	76a,L;Q	a5;a1:A	80a,G;C(H)(G),G;D	G,G;C(H)(G),F;I$1,F,F;C	F,(H)(G);A	J,E;A	K,H;C	76a,L;Q	a5;a2:P$4,E;k	a3
C	l1+12(FP),K
I$8,K,G;D	G,G;A$4,F;C	F,(H)(G);A	96a,G;A(H)(G),G;D	K,F;A	G,(H)(F);A	J,E;C	76a,L;A	K,H;Q	a5;a3:P$5,E;k	a4
C	l1+12(FP),K
I$8,K,G;D	G,G;A$5,F;C	F,(H)(G);A	88a,G;t(H)(G),F0;D	K,G;t	F0,(H)(G);A	J,E;C	76a,L;A	K,H;Q	a5;a4:A	J,E;C	76a,L
C	l1+12(FP),H
a5:C	L,80(E);A	H,E
C E,r0+16(FP)
g(f)
a6:A	c,E
C E,r0+16(FP)
g(f)

TEXT ·Fn31340(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),E;I$4,K,H;D	H,H;C(E)(H),H;V	H,a0;A	c,K;Q	a1;a0:
g(f)
a1:I	G,K,F;I$3,F,J;D	J,J;Z(E)(J),J;M	J,a2;D	F,F;C	c,(E)(F);Q	a4;a2:I$2,F,L;D	L,L;Z(E)(L),R;I$1,F,U;D	U,U;Z(E)(U),Y;D	F,F;Z(E)(F),S;P$255,J;u	a3;Ag	J,S,X;I$128,X,d;Ag	J,Y,j;I$128,j,n;Ag	J,R,J;I$128,J,l;D	n,n;I	n>>8,j,j;I$128,j,j;D	d,d;I	d>>8,X,X;I$128,X,X;D	l,d;I	d>>8,J,J;I$128,J,J;AD$8,j,$24,Y;AD$8,X,$24,S;AD$8,J,$24,R;a3:q	R,(E)(F);q	S,(E)(L);q	Y,(E)(U);a4:I$4,K,K;P	K,H;AQ	a1;Q	a0

TEXT ·Fn31451(SB),$208-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;I$48,H,J;D	J,J;C(F)(J),L;P	L,G;u	a9;A$1,E;A$2,R;w	GT,E,R,R;I$80,H,U;D	U,U;C(F)(U),U;P	U,R;k	a0;P	L,G;Q	al;a0:V	U,ac;I$32,H,U;D	U,U;C(F)(U),U;I$68,H,Y;D	Y,Y;C(F)(Y),Y;W	Y,U,S;W$28,S,S;At$2,S,$30,X;AI$31,X,a1;I$36,H,U;D	U,U;A$99,Y;C	Y,(F)(U);A$1,U;Q	ab;a1:I$28,Y,d;P	d,U;u	aa;I$12,Y,j;D	j,j;C	X,(F)(j);I$4,H,j;D	j,j;I$20,Y,n;D	n,n;AB(F)(n),l;C	S,S;C(F)(j),j;C(F)(J),v;AI$3,l,a3;I$8,H,X;D	X,X;C(F)(X),X;W$1,j,j;s	v,j,j;P	j,X;AH	a2;AL$16,l,X;AO	X,(F)(n);a2:I$8,Y,X;D	X,X;C	c,(F)(X);I$16,Y,X;D	X,X;C(F)(X),X;I	S->2,X,S;Q	a5;a3:I$8,H,d;D	d,d;C(F)(d),d;I	j,v,r;W$1,r,r;A	c,AG;W	j,AG,j;s	r,j,j;W	v,j,j;P	j,d;AH	a4;AL$32,l,d;AO	d,(F)(n);a4:W$1,X,j;I$8,Y,n;D	n,n;C	j,(F)(n);I$16,Y,n;D	n,n;C(F)(n),l;W	S->2,l,v;I$1,v,X;C	X,(F)(n);I	j<<2,Y,j;I$1,l,S;I$28,j,d;a5:D	d,d;C(F)(d),d;I$24,Y,j;D	j,j;C	d,(F)(j);I$28,H,d;D	d,d;I$64,H,j;D	j,j;C(F)(d),n;C(F)(j),l;V	l,a6;I	l<<2,n,v;D	v,v;C(F)(v),v;P	v,S;AR	a7;a6:I	l<<2,n,v;D	v,v;C	S,(F)(v);a7:M	l,a8;A$-1,S;Q	bw;a8:I	l<<2,n,S;W$4,S,S;A	l,v;Q	bt;a9:C	G,(F)(J);I$44,H,H;D	H,H;C	K,(F)(H);A	c,E
C E,r0+24(FP)
g(f)
aa:A	c,U;ab:M	U,b7;ac:I$68,H,U;D	U,U;C(F)(U),Y;V	Y,ad;I$12,Y,S;D	S,S;C(F)(S),S;V	S,af;ad:I$32,H,Y;D	Y,Y;C(F)(Y),S;C	S,(F)(U);I$28,S,U;C	U,(F)(Y);I$28,H,Y;D	Y,Y;C(F)(Y),Y;P	U,Y;AQ	ae;P	L,G;A$36,L;A$98,R;A$1,l;Q	ak;ae:I$12,S,U;D	U,U;C	c,(F)(U);A	S,Y;af:I$40,H,U;D	U,U;Z(F)(U),U;I$20,Y,S;D	S,S;A	U,X;AO	X,(F)(S);P$1,R;k	ag;AL$8,U,X;AO	X,(F)(S);I$8,H,X;D	X,X;C(F)(X),X;C(F)(J),d;I$4,H,j;D	j,j;C(F)(j),j;I	d,j,n;W$1,n,n;A	c,l;W	j,l,j;s	n,j,j;W	d,j,n;P	n,X;AH	ai;A$40,X;AL	X,U,U;AO	U,(F)(S);Q	ai;ag:I$8,H,X;D	X,X;C(F)(X),X;C(F)(J),d;I$4,H,j;D	j,j;C(F)(j),j;W$1,j,n;s	d,n,n;P	n,X;AH	ah;AL$16,U,U;AO	U,(F)(S);ah:A	c,U;W	j,U,S;s	S,d,j;A	c,l;ai:I$56,H,U;D	U,U;C(F)(U),U;I$52,H,S;D	S,S;C(F)(S),S;D	H,X;C(F)(X),X;I$16,Y,Y;D	Y,Y;s$31,X,X;P	U,j;w	LT,j,U,U;P	S,U;w	GT,U,S,U;C	U,S;ASR	X,S,S;C	S,(F)(Y);P	U,d;u	aj;P	L,G;A$80,L;Q	ak;aj:I$44,H,U;D	U,U;C(F)(U),U;I$32,H,Y;D	Y,Y;C(F)(Y),S;D	S,X;C	U,(F)(X);I$4,S,U;C	U,(F)(Y);P	L,G;A$80,L;ak:I	L,H,L;D	L,L;C	R,(F)(L);M	l,b6;al:
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
A	F,192a;A	J,184a;I$56,H,L;D	L,L;I$52,H,R;D	R,R;I$44,H,U;D	U,U;C(F)(L),L;C(F)(R),R;C(F)(J),Y;C(F)(U),U;C	U,64a;AR	ax;P	R,G;Aq	aw;P	L,Y;AH	av;P	L,G;AH	am;I$4,H,S;D	S,S;C(F)(S),S;A	c,X;W	S,X,S;s	S,G,L;Q	an;am:A	c,X;an:P	R,Y;Aq	ao;I$4,H,S;D	S,S;C(F)(S),S;I	S,Y,d;W$1,d,d;W	S,X,S;s	S,d,R;ao:P	Y,R;k	ap;I$4,H,S;D	S,S;C(F)(S),S;I	S,Y,R;ap:P	L,R;AH	bi;I$28,H,S;D	S,S;C(F)(S),S;I$32,H,d;D	d,d;C(F)(d),j;D	H,n;C(F)(n),n;W	R,L,L;D	L,L;s$31,n,n;Aj	n,L,L;I$1,L,n;I	n<<2,j,l;P	l,S;Ad	au;A	d,176a;P	U,K;k	aq;s$7,n,R;V	R,bn;A	R,U;Q	br;aq:C	j,80a;C	L,132a;W	U,K,K;C	K,112a;W	Y,R,F;C	F,96a;W	Y,G,G;C	G,84a;D	j,J;A	J,168a;C	K,K;A	K,160a;C	G,H;A	H,152a;C	F,G;Av	K,G,E;CBZ H,gcasmdivs1352;CMN$1,H;u gcasmdivs1352;SDIV H,E,E;B gcasmdivd1352;gcasmdivs1352:STP(E,H),8a;O ·gcasmH355(SB);A 24a,E;gcasmdivd1352:C	64a,K;I	K,E,K;A	168a,G;A	192a,F;C	K,(F)(G);C	80a,G;I$4,G,J;D	132a,H;V	H,at;C	K,76a;C	J,92a;C	96a,K;C	112a,G;Ag	G,K,K;C	84a,J;MSUBW	E,K,J,K;C	K,88a
C	l0+8(FP),J
I$4,J,J;D	J,J;C(F)(J),F;Ag	G,F,G;C	G,128a;A	c,G;W	K,G,K;C	K,108a;A	F,K;A	160a,F;Av	F,K,E;A	152a,H;CBZ H,gcasmdivs1476;CMN$1,H;u gcasmdivs1476;SDIV H,E,E;B gcasmdivd1476;gcasmdivs1476:STP(E,H),8a;O ·gcasmH355(SB);A 24a,E;gcasmdivd1476:C	128a,K;C	84a,G;MSUBW	E,K,G,K;A	c,F;W	K,F,J
C	l1+12(FP),L
C	76a,R;P	R,L;C	108a,U;C	88a,Y;w	LT,U,Y,U;w	LT,J,K,K;A$-1,J;A$1,Y;w	LT,J,Y,J;D	132a,H;AK$0,H,ar;A	192a,n;C	92a,X;A	H,j;Q	as;ar:I	K,U,S;I	R,E,R;C	80a,X;I$4,X,d;D	d,d;W$1,H,j;I$8,X,X;P	S,G;w	LE,J,c,n;w	LE,G,c,l;I	R,n,R;A	192a,n;C	R,(n)(d);W	l,S,U;as:P$1,H;k	bm;Q	bk;at:
C	l1+12(FP),L
A$1,Y;A	F,n;A	J,X;A	c,F;Q	bk;au:I$36,H,L;D	L,L;A$98,R;C	R,(F)(L);A$1,L;Q	bj;av:A	c,X;Q	bi;aw:A	c,X;Q	bi;ax:A	c,S;W	G,S,X;W	L,S,L;W	Y,S,d;W	R,S,R;P	X,L;AH	b8;P	d,R;Aq	b8;P	X,R;Aq	ay;I$4,H,j;D	j,j;C(F)(j),j;W	j,S,j;s	j,X,R;ay:P	d,L;AH	az;I$4,H,X;D	X,X;C(F)(X),X;W	Y,X,j;W$1,j,j;W	X,S,X;s	X,j,L;az:P	d,L;k	b0;I$4,H,X;D	X,X;C(F)(X),X;W	Y,X,L;b0:P	R,L;AH	b8;I$28,H,X;D	X,X;C(F)(X),X;I$32,H,d;D	d,d;C(F)(d),j;D	H,n;C(F)(n),n;W	L,R,R;D	R,R;s$31,n,n;Aj	n,R,R;I$1,R,n;I	n<<2,j,l;P	l,X;Ad	b5;A	d,176a;P	U,K;k	b1;s$7,n,L;V	L,bd;A	L,U;Q	bh;b1:C	j,72a;C	R,132a;W	U,K,K;C	K,120a;I	Y,L,F;C	F,128a;W	G,Y,G;C	G,124a;D	j,J;A	J,168a;C	K,K;A	K,144a;C	G,H;A	H,136a;C	F,G;Av	K,G,E;CBZ H,gcasmdivs1992;CMN$1,H;u gcasmdivs1992;SDIV H,E,E;B gcasmdivd1992;gcasmdivs1992:STP(E,H),8a;O ·gcasmH355(SB);A 24a,E;gcasmdivd1992:C	64a,K;I	K,E,K;A	168a,G;A	192a,F;C	K,(F)(G);C	72a,G;I$4,G,J;D	132a,H;V	H,b4;C	K,68a;C	J,104a;C	128a,K;C	120a,G;Ag	G,K,K;C	124a,J;MSUBW	J,K,E,K;C	K,100a
C	l0+8(FP),J
I$4,J,J;D	J,J;C(F)(J),F;Ag	G,F,G;C	G,128a;A	c,G;W	K,G,K;C	K,116a;A	F,K;A	144a,F;Av	F,K,E;A	136a,H;CBZ H,gcasmdivs2116;CMN$1,H;u gcasmdivs2116;SDIV H,E,E;B gcasmdivd2116;gcasmdivs2116:STP(E,H),8a;O ·gcasmH355(SB);A 24a,E;gcasmdivd2116:C	128a,K;C	124a,G;MSUBW	G,K,E,K;A	c,F;W	K,F,J
C	l1+12(FP),L
C	68a,R;P	R,L;C	116a,U;C	100a,Y;w	LT,U,Y,U;w	LT,J,K,K;A$-1,J;A$1,Y;w	LT,J,Y,J;D	132a,H;AK$0,H,b2;A	192a,n;C	104a,d;A	H,R;C	68a,X;Q	b3;b2:I	K,U,S;I	R,E,X;C	72a,d;I$4,d,j;D	j,j;W$1,H,R;I$8,d,d;P	S,G;w	LE,J,c,n;w	LE,G,c,l;I	X,n,X;A	192a,n;C	X,(n)(j);W	l,S,U;b3:P$1,H;k	bc;Q	ba;b4:
C	l1+12(FP),L
A$1,Y;A	F,n;A	J,d;A	c,F;Q	ba;b5:I$36,H,L;D	L,L;A$98,R;C	R,(F)(L);A$1,L;Q	b9;b6:
C E,r0+24(FP)
g(f)
b7:
C E,r0+24(FP)
g(f)
b8:A	c,L;b9:V	L,a9
C E,r0+24(FP)
g(f)
ba:A	176a,R;C	d,(n)(R);A$1,E
C	l0+8(FP),H
A	L,K
C	l2+16(FP),G
A	n,F;A	184a,J;A	c,S;Q	b8;bb:P	H,G;w	LE,G,c,S;W	S,H,H;W$2,R,R;A	U,X;A	H,U;bc:I	U,K,H;I	E,X,U;D	d,S;I$4,d,X;D	X,X;I$8,d,d;P	H,G;w	LE,J,c,j;w	LE,G,c,l;I	U,j,U;C	U,(n)(S);W	l,H,H;I	H,K,H;I	U,E,U;P	H,G;w	LE,J,c,S;I	U,S,U;C	U,(n)(X);P$2,R;k	bb;Q	ba;bd:P$7,R;AE	bf;A	K,L;A$1,Y;A	F,n;A	j,d;A	c,F;Q	ba;be:W$8,n,n;A	L,j;bf:D	j,L;C	K,(F)(L);I$28,j,L;D	L,L;C	K,(F)(L);I$24,j,L;D	L,L;C	K,(F)(L);I$20,j,L;D	L,L;C	K,(F)(L);I$16,j,L;D	L,L;C	K,(F)(L);I$12,j,L;D	L,L;C	K,(F)(L);I$8,j,L;D	L,L;C	K,(F)(L);I$4,j,L;D	L,L;C	K,(F)(L);I$32,j,L;P$8,n;k	be;A$1,Y;A	F,n;A	L,d;A	c,F;A	K,L;Q	ba;bg:W$1,L,L;A	Y,j;bh:D	j,Y;C	K,(F)(Y);I$4,j,Y;P$1,L;k	bg;W	U,R,L;I$1,L,n;A	Y,j;Q	bd;bi:A	c,L;bj:V	L,a9
C E,r0+24(FP)
g(f)
bk:A	176a,R;C	X,(n)(R);A$1,E
C	l0+8(FP),H
A	L,K
C	l2+16(FP),G
A	n,F;A	184a,J;A	c,X;Q	bi;bl:P	H,G;w	LE,G,c,S;W	S,H,U;W$2,j,j;bm:I	U,K,H;I	E,R,R;D	X,U;I$4,X,S;D	S,S;I$8,X,X;P	H,G;w	LE,J,c,d;w	LE,G,c,l;I	R,d,R;C	R,(n)(U);W	l,H,H;I	H,K,H;I	R,E,R;P	H,G;w	LE,J,c,U;I	R,U,R;C	R,(n)(S);P$2,j;k	bl;Q	bk;bn:P$7,L;AE	bp;A	K,L;A$1,Y;A	F,n;A	j,X;A	c,F;Q	bk;bo:W$8,n,n;A	L,j;bp:D	j,L;C	K,(F)(L);I$28,j,L;D	L,L;C	K,(F)(L);I$24,j,L;D	L,L;C	K,(F)(L);I$20,j,L;D	L,L;C	K,(F)(L);I$16,j,L;D	L,L;C	K,(F)(L);I$12,j,L;D	L,L;C	K,(F)(L);I$8,j,L;D	L,L;C	K,(F)(L);I$4,j,L;D	L,L;C	K,(F)(L);I$32,j,L;P$8,n;k	bo;A$1,Y;A	F,n;A	L,X;A	c,F;A	K,L;Q	bk;bq:W$1,R,R;A	Y,j;br:D	j,Y;C	K,(F)(Y);I$4,j,Y;P$1,R;k	bq;W	U,L,R;I$1,R,n;A	Y,j;Q	bn;bs:W$1,l,l;W$4,S,S;bt:D	S,r;C(F)(r),r;P	r,X;AW	bu;P$1,l;k	bs;A	v,l;A$-1,S;Q	bw;bu:W$1,l,S;P$0,l;AH	bv;A	v,l;Q	bw;bv:P	r,X;AR	c0;A	v,l;bw:W$4,n,v;C	v,(F)(d);P	v,U;AT	bx;I$36,H,Y;D	Y,Y;A$98,S;C	S,(F)(Y);A$1,U;Q	ab;bx:I	S<<2,n,d;I$1,S,S;Q	bz;by:W$4,d,d;A	v,X;bz:D	d,n;C(F)(n),v;C	X,(F)(n);W$1,S,S;AI$31,S,by;I$1,l,S;C	S,(F)(j);c0:I$76,H,S;D	S,S;C(F)(S),X;M	X,c1;C	Y,(F)(S);A	Y,S;Q	c2;c1:A	Y,S;A	X,Y;c2:D	S,X;C	U,(F)(X);I$4,S,U;D	U,U;C	Y,(F)(U);I$60,H,U;D	U,U;AB(F)(U),Y;I$1,Y,Y;AO	Y,(F)(U);Q	aa

TEXT ·Fn31481(SB),$96-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),J;C	80(E),L;W$16,L,R;C	R,80(E);D	F,R;I$4,F,F;D	F,F;W$4,L,U;D	U,U;C(J)(F),F;C(J)(R),R;C	c,(J)(U);M	R,a0;A$6,K;Q	a2;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	L,72a;C	F,76a;A	U,80a;W$4,L,G;A	R,H;A$40,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn30775(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;A	32(F),H;A	80a,K;C(H)(K),K;V	K,a1;A	F,E;C	72a,L;Q	a2;a1:I$32,E,G;D	G,G;A	c,(H)(G);C	76a,J;D	J,L;D	E,R
C	l0+8(FP),U
D	U,U;I$16,E,Y;D	Y,Y
C	l1+12(FP),S
D	S,S;I$24,E,X;D	X,X;A	c,(H)(X);A	c,(H)(Y);I$8,E,d;D	d,d;A	c,(H)(d);A	c,(H)(R);A$3,j;C	j,(H)(G);A(H)(L),G;A	G,(H)(R);A(H)(U),G;A	G,(H)(Y);A(H)(S),G;A	G,(H)(X);I$36,E,G;D	G,G;I$8,J,J;D	J,J
C	l2+16(FP),R
D	R,R;A(H)(R),U;A	U,(H)(d);C(H)(J),U;C	U,(H)(G);C	E,(H)(J);A(H)(R),G;A	G,(H)(L);A	F,E;C	72a,L;A	c,K;a2:C	L,80(E);A	K,E
C E,r0+24(FP)
g(f)
a3:A	c,E
C E,r0+24(FP)
g(f)

TEXT ·Fn31489(SB),$96-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C	80(E),L;W$64,L,R;A	32(E),U;C	R,80(E);M	K,a0;A$6,H;Q	aa;a0:M	H,a1;A$6,H;Q	aa;a1:M	G,a2;A$6,H;Q	aa;a2:
A	E,m+0(FP)
C	L,72a;W$44,L,R;D	R,R;C	K,(U)(R);W$52,L,R;D	R,R;C	J,(U)(R);W$56,L,J;D	J,J;C	F,(U)(J);W$16,L,F;D	F,F;C	H,(U)(F);W$20,L,F;D	F,F;A$20209,J;C	J,(U)(F);W$24,L,F;D	F,F;A$20210,J;C	J,(U)(F);D	G,G;A	G,80a;C(U)(G),G;W$40,L,F;D	F,F;C	G,(U)(F);W$56,L,H;C	H,76a;A$47,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn15006(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;V	E,a3;A	G,E;C	72a,L;A$6,H;Q	aa;a3:A	G,E;C	76a,H;A$4,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn15008(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;P$1,E;u	a5;C	E,68a;A	G,E;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn15010(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;C	68a,E;V	E,a4;A	32(K),H;Q	a8;a4:A	K,E;C	72a,L;A$10,H;Q	aa;a5:A	32(G),K;C	72a,F;W$36,F,F;D	F,F;C(K)(F),F;A	80a,J;C	F,(K)(J);A	G,E;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn15010(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;V	G,a7;a6:A	c,E
C E,r0+32(FP)
g(f)
a7:A	32(K),H;a8:I$5,E,G;P$7,G;Ad	a9;A	K,E;C	72a,L;A	c,H;Q	aa;a9:A	·_consts+1712(SB),G;I	E,G,G;D	G,G;Z(H)(G),H;A	K,E;C	72a,L;aa:C	L,80(E);A	H,E
C E,r0+32(FP)
g(f)

TEXT ·Fn31519(SB),$16-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),E;I$68,H,L;D	L,L;A$1,R;q	R,(E)(L);I$64,H,L;D	L,L;C	c,(E)(L);I$8,H,L;D	L,L;C	F,(E)(L);I$4,H,L;D	L,L;C	K,(E)(L);I$100,K,K;D	K,K;C(E)(K),K;D	H,L;C	K,(E)(L);V	F,a0;I$156,F,K;D	K,K;C(E)(K),F;D	F,F;C(E)(F),F;I$12,H,L;D	L,L;C	F,(E)(L);I$20,H,L;D	L,L;I$56,F,R;C	R,(E)(L);I$16,H,L;D	L,L;I$20,F,R;C	R,(E)(L);I$48,F,L;D	L,L;I$28,F,R;D	R,R;I$64,F,U;D	U,U;I$52,F,Y;D	Y,Y;I$88,F,S;D	S,S;I$20,F,X;D	X,X;C	c,(E)(X);I$56,F,d;D	d,d;I$36,F,j;D	j,j;C	c,(E)(j);C	c,(E)(L);A(E)(R),L;A	L,(E)(U);C(E)(Y),L;C	L,(E)(S);A(E)(X),L;A	L,(E)(d);A(E)(j),L;I$72,F,R;D	R,R;A	L,(E)(R);I$44,F,L;D	L,L;A(E)(L),L;I$80,F,F;D	F,F;A	L,(E)(F);I$72,H,F;D	F,F;C	c,(E)(F);I$40,G,G;D	G,G;C(E)(G),G;D	G,G;C(E)(G),G;I$76,H,L;D	L,L;C	G,(E)(L);V	J,a0;C(E)(K),K;I$36,K,K;D	K,K;C(E)(K),K;C	K,(E)(F);a0:I$40,H,K;D	K,K;A	c,(E)(K);I$32,H,K;D	K,K;A	c,(E)(K);I$24,H,K;D	K,K;A	c,(E)(K);A	·_consts+1720(SB),K;A(E)(K),K;I$80,H,G;D	G,G;A	K,(E)(G);A	·_consts+1728(SB),K;A(E)(K),K;I$88,H,G;D	G,G;A	K,(E)(G);A	·_consts+1736(SB),K;A(E)(K),K;I$96,H,G;D	G,G;A	K,(E)(G);A	·_consts+1744(SB),K;A(E)(K),K;I$104,H,H;D	H,H;A	K,(E)(H)
g(f)

TEXT ·Fn31682(SB),$48-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	ad;a0:A	32(E),F;W$32,G,G;C	G,80(E);D	H,G;C(F)(G),G;W$4,G,G;D	G,G;C(F)(G),G;I$4,G,G;D	G,G;C(F)(G),G;D	K,J;C(F)(J),J;W$4,J,J;D	J,J;C(F)(J),J;I$4,J,J;D	J,J;C(F)(J),J;P	G,J;u	a1;A	E,G;A	c,E;Q	a9;a1:I$140,K,G;D	G,G;Z(F)(G),G;I$140,H,J;D	J,J;Z(F)(J),J;AS	J,G,G;P$15,G;Ad	a2;A	E,G;A	c,E;Q	a9;a2:I$141,K,G;D	G,G;AB(F)(G),G;I$141,H,J;D	J,J;AB(F)(J),J;AS	J,G,G;AN$127,G;u	a3;A	E,G;A	c,E;Q	a9;a3:AN$1920,G;u	a4;A	E,G;A	c,E;Q	a9;a4:I$143,H,J;D	J,J;Z(F)(J),J;I$143,K,L;D	L,L;Z(F)(L),L;P	J,L;u	a5;A	E,G;A	c,E;Q	a9;a5:AN$30720,G;u	a6;A	E,G;A	c,E;Q	a9;a6:I$144,H,G;D	G,G;C(F)(G),G;I$144,K,J;D	J,J;C(F)(J),J;P	G,J;u	a7;A	E,G;A	c,E;Q	a9;a7:I$148,H,G;D	G,G;C(F)(G),G;I$148,K,J;D	J,J;C(F)(J),J;P	G,J;u	a8;A	E,G;A	c,E;Q	a9;a8:I$136,H,G;D	G,G;C(F)(G),H;I$136,K,G;D	G,G;D	H,J;C(F)(J),J;I$12,J,J;D	J,J;C(F)(J),J;AA	56(E),(L,R);C(F)(G),K;y	R,J;AE	ac;I	J<<4,L,G;AA(G),(G,z);A	Ty0(SB),F;y	F,G;k	ab
A	E,m+0(FP)
A(z),G;O(G)
A	m+0(FP),G
C	40(G),F;M	F,aa;a9:C	80(G),H;I$32,H,H;C	H,80(G)
C E,r0+16(FP)
g(f)
aa:A	c,E
C E,r0+16(FP)
g(f)
ab:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:Ah$0;Q	ad

TEXT ·Fn31738(SB),$144-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),J;C	96(E),L;W	L,J,L;P$65536,L;AW	a0;O Hp16(SB);Q	bb;a0:A	32(E),L;W$240,J,R;C	R,80(E);D	F,U;C(L)(U),L;P$0,L;AR	a1;A	c,H;Q	b5;a1:
A	E,m+0(FP)
C	F,l3+20(FP)
C	J,96a;C	R,116a;A	U,128a;A	K,H;A$25987672,K;A$25987892,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn15043(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,b6;C	E,112a;C	96a,K;W$36,K,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn34399(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,b6;C	E,108a;C	96a,G;W$72,G,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn34399(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,b6;A	32(K),G;C	112a,H;D	H,F;C(G)(F),J;I$48,J,J;D	J,J;C(G)(J),G;AA	56(K),(J,L);y	L,G;AE	ba;I	G<<4,J,G;AA(G),(G,z);A	Ty0(SB),J;y	J,G;k	b9;C	E,104a;A	F,120a;A(z),G;A	K,E;C	108a,K;O(G)
A	m+0(FP),E
C	40(E),G;M	G,b6;A	32(E),G;A	120a,F;C(G)(F),F;I$44,F,F;D	F,F;C(G)(F),G;AA	56(E),(F,J);y	J,G;AE	b8;I	G<<4,F,G;AA(G),(G,z);A	Ty0(SB),H;y	H,G;k	b7;A(z),G;C	112a,H;C	104a,K;O(G)
A	m+0(FP),E
C	40(E),G;M	G,b6;C	108a,H;A$25829667,K;C	116a,G;A$157,F
C	l3+20(FP),J
A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn34420(SB);C 40a,E
A	m+0(FP),E
C	40(E),L;M	L,b6;A	32(E),G;A	128a,F;C(G)(F),G;P$0,G;AR	a2;A	c,H;Q	b4;a2:C	116a,H;A$25833292,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,a3;A	c,G;Q	ak;a3:
A	m+0(FP),E
C	116a,H;A$8905990,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,a4;A$1,G;Q	ak;a4:
A	m+0(FP),E
C	116a,H;A$8460865,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,a5;A$2,G;Q	ak;a5:
A	m+0(FP),E
C	116a,H;A$9107744,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,a6;A$3,G;Q	ak;a6:
A	m+0(FP),E
C	116a,H;A$8766385,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,a7;A$4,G;Q	ak;a7:
A	m+0(FP),E
C	116a,H;A$8796923,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,a8;A$5,G;Q	ak;a8:
A	m+0(FP),E
C	116a,H;A$9114130,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,a9;A$6,G;Q	ak;a9:
A	m+0(FP),E
C	116a,H;A$8436115,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,aa;A$7,G;Q	ak;aa:
A	m+0(FP),E
C	116a,H;A$8905932,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ab;A$8,G;Q	ak;ab:
A	m+0(FP),E
C	116a,H;A$8766600,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ac;A$9,G;Q	ak;ac:
A	m+0(FP),E
C	116a,H;A$9113292,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ad;A$10,G;Q	ak;ad:
A	m+0(FP),E
C	116a,H;A$9113940,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ae;A$11,G;Q	ak;ae:
A	m+0(FP),E
C	116a,H;A$8779679,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,af;A$12,G;Q	ak;af:
A	m+0(FP),E
C	116a,H;A$9423714,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ag;A$13,G;Q	ak;ag:
A	m+0(FP),E
C	116a,H;A$8817723,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ah;A$14,G;Q	ak;ah:
A	m+0(FP),E
C	116a,H;A$9150156,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ai;A$15,G;Q	ak;ai:
A	m+0(FP),E
C	116a,H;A$9152365,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,aj;A$16,G;Q	ak;aj:
A	m+0(FP),E
C	116a,H;A$9149731,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;P$0,E;A$-1,G;A$17,F;w	NE,G,F,G;ak:AJ$1,G;k	al
A	m+0(FP),E
A	c,H;Q	b4;al:
A	m+0(FP),E
C	116a,H;A$25833292,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,am;A	c,G;Q	b3;am:
A	m+0(FP),E
C	116a,H;A$8905990,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,an;A$1,G;Q	b3;an:
A	m+0(FP),E
C	116a,H;A$8460865,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ao;A$2,G;Q	b3;ao:
A	m+0(FP),E
C	116a,H;A$9107744,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ap;A$3,G;Q	b3;ap:
A	m+0(FP),E
C	116a,H;A$8766385,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,aq;A$4,G;Q	b3;aq:
A	m+0(FP),E
C	116a,H;A$8796923,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ar;A$5,G;Q	b3;ar:
A	m+0(FP),E
C	116a,H;A$9114130,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,as;A$6,G;Q	b3;as:
A	m+0(FP),E
C	116a,H;A$8436115,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,at;A$7,G;Q	b3;at:
A	m+0(FP),E
C	116a,H;A$8905932,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,au;A$8,G;Q	b3;au:
A	m+0(FP),E
C	116a,H;A$8766600,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,av;A$9,G;Q	b3;av:
A	m+0(FP),E
C	116a,H;A$9113292,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,aw;A$10,G;Q	b3;aw:
A	m+0(FP),E
C	116a,H;A$9113940,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ax;A$11,G;Q	b3;ax:
A	m+0(FP),E
C	116a,H;A$8779679,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,ay;A$12,G;Q	b3;ay:
A	m+0(FP),E
C	116a,H;A$9423714,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,az;A$13,G;Q	b3;az:
A	m+0(FP),E
C	116a,H;A$8817723,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,b0;A$14,G;Q	b3;b0:
A	m+0(FP),E
C	116a,H;A$9150156,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,b1;A$15,G;Q	b3;b1:
A	m+0(FP),E
C	116a,H;A$9152365,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;M	E,b2;A$16,G;Q	b3;b2:
A	m+0(FP),E
C	116a,H;A$9149731,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34287(SB);C 24a,E;P$0,E;A$-1,G;A$17,F;w	NE,G,F,G;b3:
A	m+0(FP),E
A	G,H;C	104a,K
C	l3+20(FP),G
A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn31656(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,b6;A	E,H;A	F,E;b4:C	H,100a;C	104a,H;A E,8a;C H,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;M	K,b6;C	108a,H;A E,8a;C H,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,b6;A	K,E;C	96a,J;C	100a,H;b5:C	J,80(E);A	H,E
C E,r0+24(FP)
g(f)
b6:A	c,E
C E,r0+24(FP)
g(f)
b7:A	G,E;A	Ty3(SB),K;O	Tsig(SB);b8:O	Tbnd(SB);b9:A	G,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);ba:O	Tbnd(SB);bb:Q	bb

TEXT ·Fn3215(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),K;C	96(E),G;W	G,K,G;P$65536,G;AW	a0;O Hp16(SB);Q	a7;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,76a;A	32(E),G;W$32,K,F;C	F,84a;C	F,80(E);W$1,K,F;D	F,F;A	F,96a;q	c,(G)(F);W$8,K,K;D	K,K;A	K,88a;C	c,(G)(K);A	c,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;M	K,a2;A	32(E),J
C	l0+8(FP),L
I$28,L,R;D	R,R;C(J)(R),H;I$24,L,R;D	R,R;Z(J)(R),R;A	·_consts+80(SB),U;C(J)(U),U;C	76a,Y;W$28,Y,S;D	S,S;C	U,(J)(S);C	84a,F;D	F,U;W$8,Y,S;C	S,(J)(U);W$24,Y,U;D	U,U;W$1,Y,Y;C	Y,(J)(U);I$16,L,J;P$8,R;w	EQ,J,c,K;A$9140414,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a2;AJ$1,E;u	a4;A	32(J),K;A	88a,G;C(K)(G),G;D	G,G;C(K)(G),K;C	K,80a;W$32,K,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),K;M	K,a2;A	32(E),F;C	80a,J;W$24,J,J;D	J,J;C(F)(J),H;V	H,a1;D	H,G;C(F)(G),G;I$52,G,G;D	G,G;C(F)(G),G;AA	56(E),(J,L);A	96a,R;q(F)(R),K;y	L,G;AE	a6;I	G<<4,J,G;AA(G),(G,z);A	Ty7(SB),F;y	F,G;k	a5;A(z),G;O(G)
A	m+0(FP),G
C	40(G),F;M	F,a2;A	G,J;Q	a4;a1:A	c,H;A$8656298,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;V	J,a3;a2:
g(f)
a3:A	F,J;a4:C	76a,E;C	E,80(J)
g(f)
a5:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn32339(SB),$96-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),J;C	96(E),L;W	L,J,L;P$65536,L;AW	a0;O Hp16(SB);Q	ab;a0:A	32(E),L;W$16,J,R;C	R,80(E);I$208,H,R;D	R,R;Z(L)(R),R;V	R,a1;D	F,H;A$65804,K;C	K,(L)(H);A	c,H;Q	a5;a1:W$8,J,R;D	R,R;A$-4294967296,U;A	U,(L)(R);W$12,J,U;D	U,U;A$25935596,Y;C	Y,(L)(U);D	H,U;C(L)(U),U;I$92,U,U;D	U,U;C(L)(U),L;AA	56(E),(U,Y);y	Y,L;AE	aa;I	L<<4,U,L;AA(L),(L,z);A	Ty6(SB),U;y	U,L;k	a9
A	E,m+0(FP)
C	F,l3+20(FP)
C	J,68a;A	R,80a;A(z),L;W$12,J,J;A	G,F;A	J,G;O(L)
A	m+0(FP),J
C	40(J),L;M	L,a6;A	32(J),K;A	80a,G;C(K)(G),G;M	G,a4
C	l3+20(FP),G
D	G,G;A$6,F;C	F,(K)(G);M	E,a2;A	c,E;Q	a4;a2:W$4,E,G;D	G,G;C(K)(G),K;V	K,a3;C	E,76a;AY$5,K,K;I	K<<1,K,K;I	E,K,K;W$96,K,K;Q	a8;a3:W$8,E,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),K
C	40(K),G;M	G,a6;A	K,J;A	c,E;a4:A	E,H;A	J,E;C	68a,J;a5:C	J,80(E);A	H,E
C E,r0+24(FP)
g(f)
a6:A	c,E
C E,r0+24(FP)
g(f)
a7:C	72a,F;W$96,F,F;A	K,J;A	F,K;a8:C	K,72a;A	J,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn32044(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;C	76a,G;P	G,E;k	a7;A	G,E;A	K,J;Q	a3;a9:A	L,E;A	U,H;A	Ty3(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:Ah$0;Q	ab

TEXT ·Fn32522(SB),$112-24
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),J;C	96(E),L;W	L,J,L;P$65536,L;AW	a0;O Hp16(SB);Q	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
C	J,76a;A	32(E),L;W$128,J,R;C	R,80(E);I$780,H,U;D	U,U;C(L)(U),U;V	U,a1;D	U,Y;C(L)(Y),Y;I$8,Y,Y;D	Y,Y;C(L)(Y),L;AA	56(E),(Y,S);y	S,L;AE	a8;I	L<<4,Y,L;AA(L),(L,z);A	Ty12(SB),Y;y	Y,L;k	a7
C	K,l1+12(FP)
C	R,96a;A(z),J;A	U,H;O(J)
A	m+0(FP),E
C	40(E),J;M	J,a5;A	32(E),L
C	l0+8(FP),H
C	l1+12(FP),K
C	96a,R;a1:I$776,H,G;D	G,G;C(L)(G),G;C	G,84a;A	R,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn32395(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a5;C	E,92a
C	l2+16(FP),F
I$96,F,H;A	E,K;A	G,E
C	l3+20(FP),G
A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn32696(SB)
A	m+0(FP),E
C	40(E),F;M	F,a5;C	84a,H;M	H,a2;A$5,K;Q	a4;a2:A	32(E),F
C	l3+20(FP),J
D	J,J;C(F)(J),F;P$0,F;AR	a3;A$5,K;Q	a4;a3:C	76a,F;W$64,F,F;C	F,100a;A	H,K;C	92a,G;A	F,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn33117(SB)
A	m+0(FP),E
C	40(E),F;M	F,a5;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn33534(SB);C 24a,E;C	E,80a
A	m+0(FP),E
C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E;C	80a,K;P$0,K;A$5,G;w	LT,G,K,K
A	m+0(FP),E
C	40(E),G;M	G,a5;a4:C	K,88a;C	92a,H;A E,8a;C H,16a;O ·gcasmFwdFn32393(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;V	G,a6;a5:
g(f)
a6:A	32(K),E
C	l2+16(FP),H
I$180,H,G;D	G,G;C	88a,F;AY$5,F,F;I	F<<1,F,F
C	l0+8(FP),J
I	J,F,F;I$8,F,F;C	F,(E)(G);I$784,J,G;D	G,G;C(E)(G),G;I$176,H,H;D	H,H;C	G,(E)(H);C	76a,E;C	E,80(K)
g(f)
a7:A	L,E;A	Y,H;A	Ty3(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn32528(SB),$64-24
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C	80(E),J;C	96(E),L;W	L,J,L;P$65536,L;AW	a0;O Hp16(SB);Q	ad;a0:A	32(E),L;W$32,J,J;C	J,80(E);I$148,H,J;D	J,J;C(L)(J),J;D	J,R;C(L)(R),R;I$8,R,R;D	R,R;C(L)(R),L;AA	56(E),(R,U);y	U,L;AE	ac;I	L<<4,R,L;AA(L),(L,z);A	Ty12(SB),R;y	R,L;k	ab
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
A(z),L;A	J,H;O(L)
A	m+0(FP),E
C	40(E),J;M	J,a6;A	32(E),G
C	l0+8(FP),F
I$104,F,J;D	J,J;C(G)(J),L;P$0,L;AR	a1;A	J,48a;A	c,H;A	c,K;A	c,L;Q	a4;a1:
C	l3+20(FP),H
D	H,H;C(G)(H),K;P$0,K;AH	a2;A$5,K;C	K,(G)(H);a2:C	80(E),H;I$32,H,H;C	H,80(E)
g(f)
a3:C	44a,R;I$12,R,H;C	40a,R;I$4,R,R;A	G,E;A	J,G;A	F,K;A	R,L
C	l0+8(FP),F
A	48a,J;a4:I$144,F,R;D	R,R;C(G)(R),R;I	R,H,R;D	R,U;C(G)(U),U;I$16,U,U;D	U,U;C(G)(U),G;AA	56(E),(U,Y);y	Y,G;AE	aa;I	G<<4,U,G;AA(G),(G,z);A	Ty0(SB),U;y	U,G;k	a9;C	H,44a;C	L,40a;C	K,36a;A(z),G
C	l2+16(FP),F
I$336,F,K;A	R,H;O(G)
A	m+0(FP),G
C	40(G),F;M	F,a6;A	32(G),J;M	E,a5;C	36a,F;I$1,F,F;A	48a,L;C(J)(L),R;P	F,R;AH	a3;A	G,E;A	J,G;Q	a1;a5:
C	l0+8(FP),L
I$100,L,L;D	L,L;C(J)(L),L;C	40a,R;I	L,R,L;D	L,L;C(J)(L),H;D	H,L;C(J)(L),L;I$8,L,L;D	L,L;C(J)(L),J;AA	56(G),(L,R);y	R,J;AE	a8;I	J<<4,L,J;AA(J),(E,z);A	Ty12(SB),J;y	J,E;k	a7;A(z),J;A	G,E
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
O(J)
A	m+0(FP),J
C	40(J),L;M	L,a6;A	J,E;Q	a2;a6:
g(f)
a7:A	J,H;A	Ty3(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,E;A	U,H;A	Ty3(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	L,E;A	R,H;A	Ty3(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:Ah$0;Q	ad

TEXT ·Fn33035(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	H,F;C(G)(F),F;W$4,F,F;D	F,F;C(G)(F),F;I$4,F,F;D	F,F;C(G)(F),F;D	K,J;C(G)(J),J;W$4,J,J;D	J,J;C(G)(J),J;I$4,J,J;D	J,J;C(G)(J),J;P	F,J;k	a5;I$16,H,F;D	F,F;C(G)(F),F;I$16,K,J;D	J,J;C(G)(J),J;P	F,J;k	a4;I$360,H,J;D	J,J;C(G)(J),J;I$360,K,L;D	L,L;C(G)(L),L;P	J,L;k	a3;I$368,H,J;D	J,J;C(G)(J),J;I$368,K,L;D	L,L;C(G)(L),L;P	J,L;k	a2;I$372,H,J;D	J,J;Z(G)(J),J;I$372,K,L;D	L,L;Z(G)(L),L;P	J,L;k	a1;P$0,F;AR	a0;I$24,K,K;D	K,K;I$24,H,H;D	H,H;C(G)(K),K;C(G)(H),H;W$1,F,F;Q	a8;a0:A$1,E;Q	a6;a1:A	c,E;Q	a6;a2:A	c,E;Q	a6;a3:A	c,E;Q	a6;a4:A	c,E;Q	a6;a5:A	c,E;a6:
C E,r0+16(FP)
g(f)
a7:I$8,H,H;I$8,K,K;W$1,F,F;a8:D	H,J;A(G)(J),J;D	K,L;A(G)(L),L;y	J,L;AF	EQ,J;k	a9;M	F,a7;A	J,E;Q	a6;a9:A	J,E;Q	a6

TEXT ·Fn33054(SB),$96-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),J;I$17,H,L;D	L,L;q(J)(L),L;V	L,a4
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
AK$31,L,a2;I$20,H,L;P	K,G;u	a0;I$28,H,R;D	R,R;C(J)(R),R;D	R,U;C(J)(U),U;P	U,K;Aq	a7;I$36,H,U;D	U,U;C(J)(U),U;W$1,U,Y;P$2,U;Aq	ac;I	U<<2,R,U;W$8,U,U;D	U,U;C(J)(U),U;P	U,K;AW	ac;AD$1,Y,$31,U;V	U,ac;A	c,S;Q	af;a0:A	L,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn35425(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;M	E,a1;A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
Q	a4;a1:A$1,E
C E,r0+24(FP)
g(f)
a2:P$192,F;u	a3;I$20,H,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn35404(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;M	F,a6
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
Q	a4;a3:A$1,E
C E,r0+24(FP)
g(f)
a4:A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn33055(SB)
A	m+0(FP),J
C	40(J),L;M	L,a6;A	32(J),H;a5:
C	l0+8(FP),K
I$640,K,K;D	K,K;C(H)(K),H;P$0,H;AF	LE,E
C E,r0+24(FP)
g(f)
a6:A	c,E
C E,r0+24(FP)
g(f)
a7:P	U,G;AF	LT,J;a8:M	J,a4;C	L,76a;I$172,H,H;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn35437(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a6;A	E,H;C	76a,K;A	F,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn35444(SB)
A	m+0(FP),G
C	40(G),F;M	F,a6;A	32(G),K;A	K,80a
C	l0+8(FP),G
I$188,G,G;D	G,G;C(K)(G),E;A$2,H;V H,gcasmdivs464;AJ$1,H;u gcasmdivs464;As H,E,E;B gcasmdivd464;gcasmdivs464:T(E,H),8a;O Hp338(SB);C 16a,E;gcasmdivd464:P$0,E;AH	a9;A	80a,H;Q	a5;a9:C	E,68a;A	80a,H;A	c,K;Q	ab;aa:A	L,H;A	J,K;ab:C	K,72a
C	l0+8(FP),J
I$180,J,L;D	L,L;C(H)(L),L;I	K<<3,L,L;D	L,R;C(H)(R),K;I$4,L,L;D	L,L;C(H)(L),L;W$1,L,G
A	m+0(FP),E
A	J,H
C	l3+20(FP),F
A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn33055(SB)
A	m+0(FP),E
C	40(E),J;M	J,a6;C	72a,J;I$1,J,J;A	32(E),L;C	68a,R;P	J,R;k	aa;A	L,H;Q	a5;ac:AI$0,Y,ad;A	c,J;Q	a8;ad:I	Y<<2,R,R;D	R,R;C(J)(R),U;Q	a7;ae:A	U,X;A	Y,U;A	X,Y;af:I	U<<2,R,X;D	X,X;C(J)(X),X;P	X,K;Aq	ag;A	U,S;ag:Aq	ah;A	Y,U;ah:I	U,S,Y;AD$1,Y,$31,Y;P	Y,S;k	ae;A	U,Y;Q	ac

TEXT ·Fn33095(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),F;W	F,G,F;A	32(E),J;P$65536,F;Aq	ak;W$32,G,G;C	G,80(E);P	H,K;u	aj;D	H,G;C(J)(G),G;W$4,G,G;D	G,G;C(J)(G),G;I$4,G,G;D	G,G;C(J)(G),G;D	K,F;C(J)(F),F;W$4,F,F;D	F,F;C(J)(F),F;I$4,F,F;D	F,F;C(J)(F),F;P	G,F;k	ai;I$80,K,G;D	G,G;Z(J)(G),G;M	G,a0;A$9844351,G;Q	a2;a0:P$1,G;k	a1;I$95,K,G;Q	a2;a1:P$2,G;k	ah;I$104,K,F;D	F,F;C(J)(F),F;I$4,F,F;D	F,F;C(J)(F),F;P$0,F;A$9844351,L;w	NE,F,L,G;a2:
C	H,l0+8(FP)
C	K,l1+12(FP)
I$80,H,F;D	F,F;Z(J)(F),F;M	F,a3;A$9844351,F;Q	a5;a3:P$1,F;k	a4;I$95,H,F;Q	a5;a4:P$2,F;k	ah;I$104,H,L;D	L,L;C(J)(L),L;I$4,L,L;D	L,L;C(J)(L),J;P$0,J;A$9844351,L;w	NE,J,L,F;a5:
A	E,m+0(FP)
A	G,H;A	F,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;M	E,ag
C	l0+8(FP),F
I$112,F,J
C	l1+12(FP),L
I$112,L,R
A	m+0(FP),E
A	32(E),U;P	J,R;u	af;I$116,F,J;D	J,J;C(U)(J),J;I$116,L,R;D	R,R;C(U)(R),R;P	J,R;k	ae;I$124,F,J;D	J,J;AB(U)(J),J;A	J,R;AI$0,R,a6;I$124,L,G;D	G,G;AB(U)(G),G;AK$0,G,a9;A	c,H;Q	ao;a6:I$124,L,R;D	R,R;AB(U)(R),R;AI$0,R,a7;A	c,H;Q	ao;a7:I$128,F,Y;D	Y,Y;C(U)(Y),Y;I$128,L,S;D	S,S;C(U)(S),S;AO	J,J;AD$5,J,$27,X;AO	R,R;AD$5,R,$27,d;P$0,J;w	LT,Y,X,G;P$0,R;w	LT,S,d,J;P	G,J;u	a8;A	c,H;Q	ao;a8:I$136,L,J;D	J,J;C(U)(J),J;s$2,R,R;I$120,F,H;I$126,L,F;P$0,R;w	NE,F,J,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn35533(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;V	E,ad;A	F,E
C	l0+8(FP),F
C	l1+12(FP),L
A	J,U;a9:I$192,F,G;D	G,G;C(U)(G),G;I$192,L,J;D	J,J;C(U)(J),J;P	G,J;k	ac;P$0,G;AR	ab;I$184,F,J;D	J,J;C(U)(J),J;D	J,J;C(U)(J),J;I$184,L,R;D	R,R;C(U)(R),R;D	R,R;C(U)(R),R;P	J,R;u	aa;A	c,H;Q	b2;aa:A$1,H;Q	ao;ab:A$1,H;Q	ao;ac:A	c,H;Q	ao;ad:A	F,E
C	l0+8(FP),F
C	l1+12(FP),L
A	J,U;A	c,H;Q	ao;ae:A	c,H;Q	ao;af:A$1,H;Q	ao;ag:
A	m+0(FP),E
A	c,H;Q	am;ah:O Hp16(SB);Q	an;ai:A	c,H;Q	am;aj:A$1,H;Q	am;ak:O Hp16(SB);al:Ah$0;Q	al;am:C	80(E),K;I$32,K,K;C	K,80(E);A	H,E
C E,r0+16(FP)
g(f)
an:Q	an;ao:M	H,ap;A	c,H;Q	am;ap:I$212,F,G;D	G,G;C(U)(G),H;I$212,L,G;D	G,G;C(U)(G),K;P$0,H;AF	EQ,G;P$0,K;AF	NE,J;P	J,G;k	aq;A	c,H;Q	am;aq:V	H,as;D	H,G;C(U)(G),G;I$12,G,G;D	G,G;C(U)(G),G;AA	56(E),(J,R);y	R,G;AE	b0;I	G<<4,J,G;AA(G),(G,z);A	Ty0(SB),J;y	J,G;k	az;A(z),G;O(G)
A	m+0(FP),G
C	40(G),F;M	F,av;M	E,ar;A	G,E;A	c,H;Q	am;ar:A	32(G),U;A	G,E
C	l0+8(FP),F
C	l1+12(FP),L
as:I$228,F,G;D	G,G;I$228,L,F;D	F,F;C(U)(F),K;P$0,K;AF	EQ,F;C(U)(G),H;P$0,H;AF	EQ,G;AS	F,G,G;P$0,G;AF	EQ,G;M	H,at;A	G,H;Q	am;at:M	K,au;A	G,H;Q	am;au:D	H,G;C(U)(G),G;I$12,G,G;D	G,G;C(U)(G),G;AA	56(E),(F,J);y	J,G;AE	ay;I	G<<4,F,G;AA(G),(G,z);A	Ty0(SB),F;y	F,G;k	ax;A(z),G;O(G)
A	m+0(FP),G
C	40(G),F;V	F,aw;av:A	c,E
C E,r0+16(FP)
g(f)
aw:A	E,H;A	G,E;Q	am;ax:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);ay:O	Tbnd(SB);az:A	G,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);b0:O	Tbnd(SB);b1:W$1,G,G;I$16,H,H;b2:I	J,H,Y;D	Y,S;C(U)(S),S;I	R,H,X;D	X,d;C(U)(d),d;P	S,d;k	b7;I$4,Y,S;D	S,S;C(U)(S),S;I$4,X,d;D	d,d;C(U)(d),d;P	S,d;k	b6;I$8,Y,S;D	S,S;AB(U)(S),S;I$8,X,d;D	d,d;AB(U)(d),d;P	S,d;k	b5;I$10,Y,S;D	S,S;AB(U)(S),S;I$10,X,d;D	d,d;AB(U)(d),d;P	S,d;k	b4;I$12,Y,Y;D	Y,Y;C(U)(Y),Y;I$12,X,S;D	S,S;C(U)(S),S;P	Y,S;k	b3;P$1,G;k	b1;A$1,H;Q	ao;b3:A	c,H;Q	ao;b4:A	c,H;Q	ao;b5:A	c,H;Q	ao;b6:A	c,H;Q	ao;b7:A	c,H;Q	ao

TEXT ·Fn33156(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	a8;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;W$32,G,G;C	G,80(E);D	H,G;A$25875180,J;C	J,(F)(G);I$20,H,G;D	G,G;C(F)(G),J;V	J,a1;A	G,64a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn34825(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),F;A	64a,G;C	c,(F)(G)
C	l0+8(FP),H
a1:I$128,H,G;D	G,G;C(F)(G),G;V	G,a2;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),F
C	l0+8(FP),H
a2:I$132,H,G;D	G,G;C(F)(G),G;V	G,a3;D	G,J;C(F)(J),J;I$4,J,J;D	J,J;C(F)(J),F;AA	56(E),(J,L);y	L,F;AE	a7;I	F<<4,J,F;AA(F),(F,z);A	Ty8(SB),J;y	J,F;k	a6;A(z),K;A	G,H;O(K)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),F
C	l0+8(FP),H
a3:I$136,H,K;D	K,K;C(F)(K),H;A E,8a;C H,16a;O ·gcasmFwdFn35230(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K
C	l0+8(FP),G
I$140,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn35641(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K
C	l0+8(FP),G
I$144,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn35846(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K
C	l0+8(FP),G
I$148,G,F;D	F,F;C(K)(F),H;V	H,a4;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a5;A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K
C	l0+8(FP),G
a4:I$152,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn35245(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K
C	l0+8(FP),G
I$156,G,F;D	F,F;C	c,(K)(F);I$88,G,H;A E,8a;C H,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;M	K,a5
C	l0+8(FP),K
I$24,K,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a5;C	80(K),H;I$32,H,H;C	H,80(K)
C	l0+8(FP),E
C E,r0+16(FP)
g(f)
a5:A	c,E
C E,r0+16(FP)
g(f)
a6:A	F,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn33364(SB),$128-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;I$4,H,J;D	J,J;C(F)(J),L;V	L,a6
A	E,m+0(FP)
C	G,l2+16(FP)
A	J,104a;I$20,H,J;D	J,J;I$8,H,L;D	L,L;A	L,96a;C(F)(L),L;I	L,L,L;I	K<<1,G,K;C(F)(J),G;C	G,84a;P	L,K;w	LT,L,K,K;P$200,K;A$200,G;w	LE,G,K,H;C	H,76a;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a1;A	32(K),F;V	E,a4;C	E,80a;C	84a,J;I$4,J,L;D	L,L;A	L,88a;C(F)(L),R
C	l2+16(FP),G
P$0,G;AR	a0;A	F,112a;C	R,72a;I$12,J,L;D	L,L;C(F)(L),F;I$12,J,J;P$0,R;w	LT,F,J,F;A	E,H;A	K,E;A	F,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	80a,E
A	m+0(FP),K
A	112a,F;C	84a,J;A	88a,L;C	72a,R;a0:AI$31,R,a3;I$12,J,G;D	G,G;C(F)(G),H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),K
C	40(K),G;V	G,a2;a1:A	c,E
C E,r0+24(FP)
g(f)
a2:A	32(K),F;A	88a,H;C(F)(H),R;C	80a,E;C	84a,J;A	H,L;a3:I$16,J,H;D	H,H;C	76a,K;C	K,(F)(H);I$12,J,H;D	H,H;C	E,(F)(H);AL$-2147483648,R,H;C	H,(F)(L);Q	a5;a4:C	76a,K;a5:A	104a,H;C	E,(F)(H);P$0,E;AF	NE,E;w	NE,K,c,H;A	96a,K;C	H,(F)(K)
C E,r0+24(FP)
g(f)
a6:A	c,E
C E,r0+24(FP)
g(f)

TEXT ·Fn33445(SB),$128-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,92a;W$64,F,J;C	J,80(E);W$52,F,F;D	F,F;A	F,112a;C	c,(G)(F);A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn35390(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;A	32(K),G
C	l1+12(FP),F
D	F,J;C(G)(J),L;P$0,L;AR	a0;A	c,E;Q	a5;a0:C	E,84a;A	J,104a;C	92a,F;W$40,F,J;D	J,J;q	c,(G)(J);W$44,F,J;D	J,J;C	c,(G)(J);W$48,F,J;D	J,J;A	J,96a;A$25883376,L;C	L,(G)(J);W$36,F,H;A	K,E
C	l0+8(FP),K
A E,8a;T(H,K),16a;O ·gcasmFwdFn34402(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a3;C	E,80a;C	92a,L;W$48,L,K;W$52,L,F;A	G,E;C	84a,H;A	c,G
C	l1+12(FP),J
A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn31671(SB)
A	m+0(FP),E
C	40(E),L;M	L,a3;A	32(E),K;A	96a,G;A$25883376,F;C	F,(K)(G);C	80a,H;A E,8a;C H,16a;O ·gcasmFwdFn34397(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K;A	104a,G;C(K)(G),K;P$0,K;AR	a1;A	E,K;A	c,E;Q	a5;a1:A$564,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;A	32(K),G;A	112a,F;C(G)(F),H;V	E,a2;C	E,88a;I$16,H,G;A	E,H;A	K,E;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn33453(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	32(E),K;A	112a,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn34825(SB)
A	m+0(FP),K
C	40(K),G;M	G,a3;C	88a,E;Q	a5;a2:A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn34825(SB)
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:A	c,E
C E,r0+16(FP)
g(f)
a4:A	32(K),H;A	104a,G;A$7,F;C	F,(H)(G);A	c,E;a5:C	92a,H;C	H,80(K)
C E,r0+16(FP)
g(f)

TEXT ·Fn33511(SB),$208-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
q(E),Af;P$0,J;AR	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l3+20(FP)
C	J,l4+24(FP)
C	L,l5+28(FP)
A	32(E),Y;A	c,R;A	c,U;A$-1,S;Q	a2;a0:A	c,H;W	K,H,E
C E,r0+32(FP)
g(f)
a1:I$64,X,G
C	l0+8(FP),H
C	l1+12(FP),K
C	l3+20(FP),F
A	n,J
C	l5+28(FP),L
A	j,R;A	S,U;A	d,S;a2:C	80(E),X;W$16,X,d;C	d,80(E);W$4,X,d;D	d,d;C	c,(Y)(d);W$8,X,d;D	d,d;C	c,(Y)(d);W$12,X,j;D	j,j;C	c,(Y)(j);I$4,H,n;D	n,n;AO(Y)(n),l;A$17,v;AN	v,l;u	a3;A	c,r;Q	a5;a3:AI$1,l,a4;I$6,H,r;Q	a5;a4:I$16,H,r;D	r,r;C(Y)(r),r;a5:A	d,192a;A	j,184a;A	n,176a;C	R,108a;C	S,140a;C	U,116a;I$8,H,AG;D	AG,AG;A	AG,168a;C(Y)(AG),AM;AD$5,l,$27,AP;I$4,G,AU;D	AU,AU;A	AU,160a;AB(Y)(AU),AV;A	AV,Aa;AO	AV,AV;P$0,l;w	LT,AM,AP,l;AN	v,Aa;u	a6;A	c,v;Q	a8;a6:AI$1,AV,a7;I$6,G,v;Q	a8;a7:I$16,G,v;D	v,v;C(Y)(v),v;a8:C	X,132a;C	G,124a;I$8,G,S;D	S,S;A	S,152a;C(Y)(S),Y;AD$5,AV,$27,S;I	K<<1,r,H;W	K,l,K;W$8,X,L;W$12,X,R;W$4,X,U;P$0,AV;w	LT,Y,S,F;A	v,G;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;T(R,U),40a;O ·gcasmFwdFn35747(SB);C 48a,E
A	m+0(FP),E
A	32(E),Y;A	160a,S;AO(Y)(S),S;A	184a,X;C(Y)(X),X;A	152a,d;C(Y)(d),d;AK$31,S,a9;AD$5,S,$27,d;a9:P	X,d;u	ad;M	d,aa;C	124a,X;A	c,S;Q	af;aa:W$1,d,d;P	d,X;u	ab;C	124a,X;A	c,S;Q	af;ab:C	124a,X;I$16,X,j;D	j,j;C(Y)(j),j;AI$1,S,ac;I$6,X,j;ac:I	d<<1,j,S;D	S,S;AB(Y)(S),S;P$46,S;u	ae;A	c,S;Q	af;ad:C	124a,X;ae:A	192a,S;C(Y)(S),S;af:C	132a,d;C	d,80(E);C	108a,d;I$1,d,j;C	116a,n;P	n,S;w	GT,S,n,S;C	140a,n;w	GT,d,n,d
C	l4+24(FP),n
P	j,n;k	a1
C	l3+20(FP),H
A	c,K;Q	ah;ag:I$64,X,H;A	j,K;ah:C	80(E),X;W$16,X,j;C	j,80(E);W$4,X,j;D	j,j;C	c,(Y)(j);W$8,X,j;D	j,j;C	c,(Y)(j);W$12,X,l;D	l,l;C	c,(Y)(l);A	176a,v;AO(Y)(v),r;A$17,AG;AN	AG,r;u	ai
C	l0+8(FP),AM
A	c,AP;Q	ak;ai:AI$1,r,aj
C	l0+8(FP),AM
I$6,AM,AP;Q	ak;aj:
C	l0+8(FP),AM
I$16,AM,AP;D	AP,AP;C(Y)(AP),AP;ak:A	j,192a;A	l,184a;C	K,144a;C	d,136a;C	S,112a;A	168a,AU;C(Y)(AU),AV;AD$5,r,$27,Aa;I$4,H,Am;D	Am,Am;A	Am,160a;AB(Y)(Am),z;A	z,f;AO	z,z;P$0,r;w	LT,AV,Aa,r;AN	AG,f;u	al;A	c,AV;Q	an;al:AI$1,z,am;I$6,H,AV;Q	an;am:I$16,H,AV;D	AV,AV;C(Y)(AV),AV;an:C	X,128a;C	H,120a;I$8,H,S;D	S,S;A	S,152a;C(Y)(S),Y;AD$5,z,$27,S
C	l1+12(FP),d
I	d<<1,AP,H;W	d,r,K;W$8,X,L;W$12,X,R;W$4,X,U;P$0,z;w	LT,Y,S,F;A	AV,G;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;T(R,U),40a;O ·gcasmFwdFn35747(SB);C 48a,E
A	m+0(FP),E
A	32(E),Y;A	160a,S;AO(Y)(S),S;A	184a,X;C(Y)(X),X;A	152a,d;C(Y)(d),d;AK$31,S,ao;AD$5,S,$27,d;ao:P	X,d;u	as;M	d,ap;C	120a,X;A	c,S;Q	au;ap:W$1,d,d;P	d,X;u	aq;C	120a,X;A	c,S;Q	au;aq:C	120a,X;I$16,X,j;D	j,j;C(Y)(j),j;AI$1,S,ar;I$6,X,j;ar:I	d<<1,j,S;D	S,S;AB(Y)(S),S;P$46,S;u	at;A	c,S;Q	au;as:C	120a,X;at:A	192a,S;C(Y)(S),S;au:C	128a,d;C	d,80(E);C	144a,d;I$1,d,j;C	112a,n;P	n,S;w	GT,S,n,S;C	136a,n;w	GT,d,n,d
C	l4+24(FP),n
P	j,n;k	ag;AI$31,d,av
C	l1+12(FP),K
Q	a0;av:C	S,148a
C	l5+28(FP),H
D	H,F;C(Y)(F),F;W$4,F,F;D	F,F;C(Y)(F),F;I$4,F,F;D	F,F;C(Y)(F),F;A	·_consts+1752(SB),J;C(Y)(J),J;P$13,d;A$6,L;w	EQ,L,d,L;P	F,J;w	EQ,L,d,G;A$2,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn31688(SB)
A	m+0(FP),F
C	40(F),F;V	F,aw;A	c,E
C E,r0+32(FP)
g(f)
aw:C	148a,H
C	l1+12(FP),K
I	K,H,E
C E,r0+32(FP)
g(f)

TEXT ·Fn33771(SB),$144-24
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),U;I$84,H,Y;D	Y,Y;A	Y,120a;I$88,H,S;C	S,108a;C(U)(Y),X;V	X,a0;P	S,X;u	a0;A	X,H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),U
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
A	120a,Y;C	108a,S;a0:P$33,G;AW	a1;C	S,(U)(Y);AY$3,G,X;A	S,J;Q	a2;a1:AY$3,G,H;C	H,100a;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a4;A	32(K),U;A	120a,Y;C	E,(U)(Y);V	E,a8
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
C	108a,J;C	100a,X;A	E,S
A	m+0(FP),E
a2:V	X,a3;C	S,104a;A	U,128a;A	S,H;A	X,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	l2+16(FP),G
C	l3+20(FP),F
A	128a,U;C	104a,S;a3:I$80,H,Y;D	Y,Y;A	Y,112a;C	G,(U)(Y);A	S,H;A	G,K;A$8,G;A	c,J;A$1,L;A	F,R;A$21870,F;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;C R,40a;O ·gcasmFwdFn34868(SB)
A	m+0(FP),E
C	40(E),U;M	U,a4;A	32(E),K
C	l3+20(FP),G
D	G,G;C(K)(G),G;P$0,G;AR	a7;A	120a,G;C(K)(G),H;V	H,a6;C	108a,G;P	G,H;u	a6;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),K
C	40(K),G;V	G,a5;a4:
g(f)
a5:A	32(K),K;a6:A	112a,E;C	c,(K)(E);a7:
g(f)
a8:
C	l0+8(FP),E
I$80,E,E;D	E,E;C	c,(U)(E)
C	l3+20(FP),E
D	E,E;A$7,H;C	H,(U)(E)
g(f)

TEXT ·Fn34068(SB),$80-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;I$144,H,J;D	J,J;C(F)(J),J;P$0,J;AR	a0;A	c,L;Q	ac;a0:
A	E,m+0(FP)
C	G,l2+16(FP)
I$308,H,J;D	J,J;AB(F)(J),L;I$310,H,R;D	R,R;AB(F)(R),R;P	L,R;AQ	a2;V	K,a1;D	K,J;C(F)(J),J;I$4,J,J;D	J,J;C(F)(J),F;AA	56(E),(J,L);y	L,F;AE	ab;I	F<<4,J,F;AA(F),(F,z);A	Ty8(SB),H;y	H,F;k	aa;A(z),G;A	K,H;O(G)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	32(K),F
C	l2+16(FP),G
a1:D	G,H;A$65565,K;C	K,(F)(H);A	c,K;Q	a7;a2:
C	K,l1+12(FP)
A	J,64a;I$140,H,H;A E,8a;T(H,K),16a;C G,24a;O ·Fn35878(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;A	32(E),G
C	l2+16(FP),F
D	F,F;C(G)(F),F;P$0,F;AR	a6
C	l1+12(FP),H
M	H,a3;A	c,K;Q	a7;a3:D	H,F;C(G)(F),F;I$4,F,F;D	F,F;C(G)(F),G;AA	56(E),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty8(SB),F;y	F,G;k	a8;A(z),K;O(K)
A	m+0(FP),K
C	40(K),K;V	K,a5;a4:A	c,E
C E,r0+24(FP)
g(f)
a5:A	c,K;Q	a7;a6:A	64a,H;AB(G)(H),K;I$1,K,F;AO	F,(G)(H);a7:s$65535,K,E
C E,r0+24(FP)
g(f)
a8:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	F,E;A	Ty3(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);ac:AI$31,L,ad;A	c,R;Q	af;ad:P	J,L;Aq	ae;A	c,R;Q	af;ae:I$152,H,R;D	R,R;C(F)(R),R;I	L<<2,R,R;D	R,R;C(F)(R),R;af:P	R,K;u	ag;I$1,L,L;P	L,J;AH	ac;Q	a0;ag:I$56,H,H;D	H,H;C(F)(H),H;I$1110,H,H;D	H,H;AB(F)(H),H;I	H,L,K;Q	a7

TEXT ·Fn34205(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;W$160,F,J;A	32(E),L;C	J,80(E);A	c,K;Q	a1;a0:I$2,K,K;a1:I	H,K,J;D	J,J;AB(L)(J),J;M	J,a0;At$1,K,$31,J;W$144,F,R;P$0,J;AR	ac;AI$0,J,a4;D	H,U;AB(L)(U),U;P$127,U;AQ	a2;AD$3,U,$29,Y;s$8188,Y,Y;A	·_consts+1760(SB),S;I	Y,S,Y;D	Y,Y;C(L)(Y),Y;D	Y,Y;C	U,S;s$31,S,S;Aj	S,Y,Y;AK$0,Y,a3;a2:A	c,U;a3:D	R,Y;q	U,(L)(Y);I$2,H,H;W$143,F,U;W$1,J,Y;Q	a5;a4:A	J,Y;A	R,U;a5:P$1,J;u	ac;I$2,Y,J;Q	a7;a6:I$4,H,H;I$2,U,U;a7:D	H,Y;AB(L)(Y),Y;P$127,Y;AQ	a8;AD$3,Y,$29,S;s$8188,S,S;A	·_consts+1760(SB),X;I	S,X,S;D	S,S;C(L)(S),S;D	S,S;C	Y,X;s$31,X,X;Aj	X,S,S;AK$0,S,a9;a8:A	c,Y;a9:D	U,S;q	Y,(L)(S);I$2,H,Y;D	Y,Y;AB(L)(Y),Y;P$127,Y;AQ	aa;AD$3,Y,$29,S;s$8188,S,S;A	·_consts+1760(SB),X;I	S,X,S;D	S,S;C(L)(S),S;D	S,S;C	Y,X;s$31,X,X;Aj	X,S,S;AK$0,S,ab;aa:A	c,Y;ab:I$1,U,S;D	S,S;q	Y,(L)(S);W$2,J,J;P$2,J;AH	a6;ac:C	R,68a;C	K,J;I	J->1,F,J;W$144,J,J;D	J,J;q	c,(L)(J);W$144,F,J;D	J,J;Z(L)(J),J;V	J,ad;AL$1,R,J;Q	ah;ad:
A	E,m+0(FP)
C	F,80a;W$148,F,J;D	J,J;C	c,(L)(J);W$148,F,G;C	G,84a;A	c,H;A$25894656,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn35679(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,ae;C	E,72a;A	E,H;A$25894668,K;A	H,G;A	F,E;C	84a,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn35666(SB);C 32a,E
A	m+0(FP),E
C	40(E),J;M	J,ae;C	72a,H;A$25894676,K;A	H,G;C	84a,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn35666(SB);C 32a,E
A	m+0(FP),E
C	40(E),J;M	J,ae;C	72a,H;C	68a,K;A	c,G;C	84a,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn35668(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,ae;C	E,76a;A	J,E;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn35641(SB)
A	m+0(FP),K
C	40(K),G;V	G,af;ae:A	c,E
C E,r0+16(FP)
g(f)
af:C	80a,H;C	H,80(K);C	76a,E
C E,r0+16(FP)
g(f)
ag:I$1,J,J;ah:D	J,U;Z(L)(U),Y;P$47,Y;k	ai;A$58,S;q	S,(L)(U);A$58,Y;Q	aj;ai:A$58,S;aj:M	Y,ag;Q	ad

TEXT ·Fn34259(SB),$96-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$72,H,G;D	G,G;C(K)(G),F;V	F,a0;A	G,80a;I$76,H,J;D	J,J;C(K)(J),L;P$0,L;AR	a4;A	J,72a;A	c,F;Q	a5;a0:I$80,H,G;D	G,G;C(K)(G),F;V	F,a1;A	G,80a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K;A	80a,G;C	c,(K)(G)
C	l0+8(FP),H
a1:I$84,H,G;D	G,G;C(K)(G),H;V	H,a2;A	G,80a;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),K
C	40(K),G;M	G,a3;A	32(K),E;A	80a,H;A	c,(E)(H);a2:
g(f)
a3:
g(f)
a4:A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K;A	80a,G;A	c,(K)(G)
C	l0+8(FP),H
Q	a0;a5:C(K)(G),R;I	F<<2,R,R;D	R,R;C(K)(R),R;V	R,a7;C	F,64a;W$4,R,L;D	L,U;C(K)(U),K;V	K,a6;C	R,68a;C	L,56a;I	K<<6,R,K;W$64,K,K;Q	a9;a6:A	L,H;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K;A	72a,G;C(K)(G),L
C	l0+8(FP),H
A	80a,G;C	64a,F;A	72a,J;a7:I$1,F,F;P	F,L;AH	a5;C(K)(G),F;Q	a4;a8:C	60a,F;W$64,F,F;A	K,E;A	F,K;a9:C	K,60a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;C	68a,G;P	G,E;k	a8;A	K,E;C	56a,L;Q	a6

TEXT ·Fn34526(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$4,H,H;D	H,H;C(G)(H),H;I$6,H,F;D	F,F;AB(G)(F),F;P	F,K;AW	a0;A$1,H;Q	ac;a0:s$-1024,K,F;A$55296,J;P	J,F;u	a9;I$32,H,F;D	F,F;C(G)(F),F;I$4,F,J;D	J,J;C(G)(J),J;A$65535,L;P	L,K;AQ	a1;D	F,F;C(G)(F),F;AD$5,K,$27,L;s$134217726,L,L;I	F,L,F;D	F,F;AB(G)(F),F;s$63,K,K;I	F,K,K;Q	a8;a1:A$1114111,L;P	L,K;AQ	a7;I$16,F,L;D	L,L;C(G)(L),L;P	L,K;Aq	a2;I$12,F,K;D	K,K;C(G)(K),K;W$2,K,K;Q	a8;a2:D	F,L;I$22,F,F;D	F,F;Z(G)(F),F;C(G)(L),L;V	F,a3;A$128,E;Q	a4;a3:A$2040,E;a4:AD$14,K,$18,F;I	F<<1,L,F;I	F,E,F;D	F,F;AB(G)(F),F;AD$8,K,$24,R;s$62,R,R;I	L,R,R;I	F<<1,R,F;D	F,F;AO(G)(F),F;AK$31,F,a5;s$65535,F,F;AD$3,K,$29,R;s$62,R,R;I	L,R,L;I	F<<1,L,F;D	F,F;AB(G)(F),F;Q	a6;a5:AD$4,K,$5,R;s$32767,F,U;I	U<<1,L,L;AD$2,R,$30,R;s$6,R,R;AD$3,K,$29,U;s$48,U,Y;I	L,Y,L;I	L,R,L;D	L,R;AB(G)(R),R;s$14,U,U;I	L,U,L;I$2,L,L;D	L,L;AB(G)(L),L;I$2,U,U;C	U,U;s$31,U,U;AY	U,R,R;s$196608,R,R;AL	L,R,F;a6:s$15,K,L;I	F,L,K;Q	a8;a7:I$12,F,F;D	F,F;C(G)(F),F;W$1,F,K;a8:I	K<<1,J,K;D	K,K;AB(G)(K),K;Q	aa;a9:A$1,K;aa:s$65535,K,K;I$18,H,F;D	F,F;AB(G)(F),F;P	K,F;Ad	ab;A$1,H;Q	ac;ab:I$26,H,F;D	F,F;AB(G)(F),F;I$22,H,H;D	H,H;AB(G)(H),H;P	K,F;AF	HI,G;P	K,H;AF	LS,H;s	H,G,H;ac:A	H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn34544(SB),$112-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),G;I$4,H,F;D	F,F;A	F,96a;C(G)(F),H;I$8,H,F;D	F,F;I$4,H,J;D	J,J;C(G)(F),F;C	F,68a;AO(G)(J),G;AO	G,58a;A E,8a;T(H,K),16a;O ·gcasmFwdFn35525(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,ad;A	32(G),F
C	l0+8(FP),J
I$8,J,L;D	L,L;C	E,(F)(L);V	E,ac;AO	58a,R;AI$31,R,a0;C	68a,R;Q	a1;a0:AD$5,R,$27,R;a1:I	R<<1,E,U;I$16,J,Y;D	Y,Y;C	U,(F)(Y);A	96a,Y;C(F)(Y),Y;I$12,Y,S;D	S,S;C(F)(S),S;I$4,Y,Y;D	Y,Y;AB(F)(Y),Y;I$12,J,X;D	X,X;C	E,(F)(X);s$2,Y,Y;I$20,J,d;D	d,d;P$0,Y;A$29,Y;w	NE,Y,S,Y;W	R,Y,Y;C	Y,(F)(d);V	R,ab;A	L,96a;A	X,88a;I$28,J,R;D	R,R;A	R,80a;C	U,(F)(R);I$32,J,Y;D	Y,Y;A	Y,72a;C	U,(F)(Y);C(F)(X),S;P	U,S;AT	a2;A	c,U;Q	aa;a2:W$2,U,S;C	S,(F)(R);D	S,d;AB(F)(d),d;s$64512,d,j;A$56320,n;P	n,j;k	a3;C(F)(L),j;P	S,j;AE	a3;W$4,U,U;D	U,S;AB(F)(S),S;s$64512,S,j;A$55296,n;P	n,j;k	a3;C	U,(F)(R);A	S,U;I	U<<10,d,U;A$56613888,S;W	S,U,d;a3:s$-1024,d,U;A$55296,S;P	S,U;k	a4;A	c,U;Q	aa;a4:D	J,U;C(F)(U),U;I$6,U,S;D	S,S;AB(F)(S),S;P	S,d;AE	a5;A	c,U;Q	aa;a5:I$32,U,U;D	U,U;C(F)(U),H;I$4,H,U;D	U,U;C(F)(U),U;A$65535,S;P	S,d;AQ	a6;D	H,S;C(F)(S),S;AD$5,d,$27,j;s$134217726,j,j;I	j,S,S;D	S,S;AB(F)(S),S;s$63,d,d;I	S,d,S;Q	a9;a6:A$1114111,S;P	S,d;AQ	a8;I$16,H,S;D	S,S;C(F)(S),S;P	S,d;Aq	a7;I$12,H,S;D	S,S;C(F)(S),S;W$2,S,S;Q	a9;a7:C	U,64a;A	G,E;A	d,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn35190(SB);C 24a,E
A	m+0(FP),G
A	32(G),F
C	l0+8(FP),J
A	96a,L;A	80a,R;C	64a,U;A	72a,Y;A	88a,X;A	E,S;Q	a9;a8:I$12,H,d;D	d,d;C(F)(d),d;W$1,d,S;a9:I	S<<1,U,U;D	U,U;AB(F)(U),U;AD$1,U,$31,S;A$64511,d;P	d,U;w	HI,S,c,U;aa:s$255,U,S;I$24,J,d;D	d,d;q	U,(F)(d);P$2,S;AE	af;Q	ae;ab:I$24,J,H;D	H,H;q	c,(F)(H);A$1,E
C E,r0+24(FP)
g(f)
ac:
C	l2+16(FP),H
D	H,H;A$7,K;C	K,(F)(H);A	c,E
C E,r0+24(FP)
g(f)
ad:A	c,E
C E,r0+24(FP)
g(f)
ae:C(F)(Y),H;C	H,(F)(X);A$1,E
C E,r0+24(FP)
g(f)
af:C(F)(R),U;C	U,(F)(Y);C(F)(X),S;P	U,S;AT	ag;A	c,U;Q	ao;ag:W$2,U,S;C	S,(F)(R);D	S,d;AB(F)(d),d;s$64512,d,j;A$56320,n;P	n,j;k	ah;C(F)(L),j;P	S,j;AE	ah;W$4,U,U;D	U,S;AB(F)(S),S;s$64512,S,j;A$55296,n;P	n,j;k	ah;C	U,(F)(R);A	S,U;I	U<<10,d,U;A$56613888,S;W	S,U,d;ah:s$-1024,d,U;A$55296,S;P	S,U;k	ai;A	c,U;Q	ao;ai:D	J,U;C(F)(U),U;I$6,U,S;D	S,S;AB(F)(S),S;P	S,d;AE	aj;A	c,U;Q	ao;aj:I$32,U,U;D	U,U;C(F)(U),H;I$4,H,U;D	U,U;C(F)(U),U;A$65535,S;P	S,d;AQ	ak;D	H,S;C(F)(S),S;AD$5,d,$27,j;s$134217726,j,j;I	j,S,S;D	S,S;AB(F)(S),S;s$63,d,d;I	S,d,S;Q	an;ak:A$1114111,S;P	S,d;AQ	am;I$16,H,S;D	S,S;C(F)(S),S;P	S,d;Aq	al;I$12,H,S;D	S,S;C(F)(S),S;W$2,S,S;Q	an;al:C	U,60a;A	G,E;A	d,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn35190(SB);C 24a,E
A	m+0(FP),G
A	32(G),F
C	l0+8(FP),J
A	96a,L;A	80a,R;C	60a,U;A	72a,Y;A	88a,X;A	E,S;Q	an;am:I$12,H,d;D	d,d;C(F)(d),d;W$1,d,S;an:I	S<<1,U,U;D	U,U;AB(F)(U),U;AD$1,U,$31,S;A$64511,d;P	d,U;w	HI,S,c,U;ao:s$255,U,U;P$1,U;AQ	af;Q	ae

TEXT ·Fn34603(SB),$144-44
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),R
C	80(E),U;C	96(E),Y;W	Y,U,Y;P$65536,Y;AW	a0;O Hp16(SB);Q	aa;a0:A	32(E),Y;W$32,U,U;C	U,80(E);D	R,U;C(Y)(U),U;P$0,U;AR	a1;A	c,H;Q	a6;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	F,l3+20(FP)
C	J,l4+24(FP)
C	L,l5+28(FP)
C	R,l6+32(FP)
C	G,G;A	K,H;A	G,K;A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn35793(SB)
A	m+0(FP),E
C	40(E),G;M	G,a7
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn35792(SB);A 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;A	E,128a;A	K,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn35795(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;C	E,92a;A	K,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn35792(SB);A 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7
C	l3+20(FP),U
P	U,E;Aq	a2;A	32(K),U;A	E,H;Q	a5;a2:A	E,112a
C	l0+8(FP),G
I$4,G,H;C	H,96a;A	K,E;C	92a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn35425(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a7;M	E,a3;A	32(G),U;A	G,K;A	112a,E;A	E,H;Q	a5;a3:A	G,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn35789(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;M	K,a7
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn35795(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7;C	E,88a;A	K,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn35792(SB);A 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a7
C	l3+20(FP),U
P	U,E;AW	a4;A	E,104a;A	K,E;C	96a,H;C	88a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn35425(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a7;M	E,a3;A	32(G),U;A	G,K;A	104a,E;A	E,H;Q	a5;a4:A	32(K),U;A	E,H;a5:
C	l0+8(FP),Y
D	Y,S;C(U)(S),S;I$24,S,S;D	S,S;C(U)(S),U;AA	56(K),(S,X);y	X,U;AE	a9;I	U<<4,S,U;AA(U),(U,z);A	Ty13(SB),S;y	S,U;k	a8;A	H,120a;A(z),U;A	Y,H;A	128a,G;A	E,F
C	l4+24(FP),J
C	l5+28(FP),L
C	l6+32(FP),R
A	K,E
C	l1+12(FP),K
O(U)
A	m+0(FP),U
C	40(U),Y;M	Y,a7;C	E,100a;A	120a,G;C	G,K;A	U,E
C	l1+12(FP),H
A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn35793(SB)
A	m+0(FP),G
C	40(G),F;M	F,a7;A	G,E;C	100a,H;a6:C	80(E),K;I$32,K,K;C	K,80(E);A	H,E
C E,r0+40(FP)
g(f)
a7:A	c,E
C E,r0+40(FP)
g(f)
a8:A	U,E;A	S,H;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn34725(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),F;W	F,G,F;A	32(E),J;P$65536,F;Aq	at;W$32,G,F;C	F,80(E);V	K,as;D	K,F;C(J)(F),L;A	L,R;s$31,R,R;A$113,U;Aj	R,U,Y;P$6,L;AF	LS,L;s	Y,L,L;AK$0,L,aq;I$8,K,L;D	L,L;C	96(E),R;W	R,G,R;W$32,R,R;C(J)(L),Y;P$65536,R;Aq	ap
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	F,72a;A	L,64a;W$64,G,G;C	G,80(E);V	Y,a8;D	Y,G;C(J)(G),R;A	R,S;s$31,S,S;Aj	S,U,X;P$6,R;AF	LS,R;s	X,R,R;AI$0,R,a0;A$48,G;Aj	S,G,G;Q	a7;a0:C	Y,52a;A	G,56a;I$8,Y,G;D	G,G;A	G,96a;C(J)(G),K;A E,8a;T(H,K),16a;O ·Fn34725(SB)
A	m+0(FP),E
A	32(E),G;C	52a,F;I$12,F,F;D	F,F;A	F,88a;C(G)(F),K
C	l0+8(FP),H
A E,8a;T(H,K),16a;O ·Fn34725(SB)
A	m+0(FP),E
A	32(E),G;A	56a,F;C(G)(F),F;W$8,F,J;P$1,J;AH	a4;P$8,F;k	a2;A	96a,F;C(G)(F),F;I$96,F,F;D	F,F;Z(G)(F),F;M	F,a1
C	l0+8(FP),H
C	l1+12(FP),K
A	72a,F;A	64a,L;A$113,U;C	52a,Y;A	G,J;A	c,G;Q	a7;a1:A	88a,F;C(G)(F),F;I$96,F,F;D	F,F;Z(G)(F),F;P$0,F;AF	NE,F
C	l0+8(FP),H
C	l1+12(FP),K
A	64a,L;A$113,U;C	52a,Y;A	G,J;A	F,G;A	72a,F;Q	a7;a2:P$9,F;k	a6;A	96a,F;C(G)(F),F;I$96,F,F;D	F,F;Z(G)(F),F;V	F,a3
C	l0+8(FP),H
C	l1+12(FP),K
A	72a,F;A	64a,L;A$113,U;C	52a,Y;A	G,J;A$1,G;Q	a7;a3:A	88a,F;C(G)(F),F;I$96,F,F;D	F,F;Z(G)(F),F;P$0,F;AF	NE,F
C	l0+8(FP),H
C	l1+12(FP),K
A	64a,L;A$113,U;C	52a,Y;A	G,J;A	F,G;A	72a,F;Q	a7;a4:P$10,F;u	a5;P$12,F;k	a6;a5:
C	l0+8(FP),H
C	l1+12(FP),K
A	72a,F;A	64a,L;A$113,U;C	52a,Y;A	G,J;A$1,G;Q	a7;a6:
C	l0+8(FP),H
C	l1+12(FP),K
A	72a,F;A	64a,L;A$113,U;C	52a,Y;A	G,J;A	c,G;a7:s$1,G,G;I$96,Y,R;D	R,R;q	G,(J)(R);a8:C	80(E),G;I$32,G,R;C	R,80(E);I$12,K,R;D	R,R;C	96(E),Y;W	Y,G,Y;I$32,Y,Y;C(J)(R),S;P$65536,Y;AW	a9;O Hp16(SB);Q	aw;a9:C	G,80(E);V	S,ai;D	S,G;C(J)(G),Y;A	Y,X;s$31,X,X;Aj	X,U,U;P$6,Y;AF	LS,Y;s	U,Y,U;AI$0,U,aa;A$48,H;Aj	X,H,H;Q	ah;aa:A	R,56a;C	S,48a;A	G,96a;I$8,S,G;D	G,G;A	G,88a;C(J)(G),K;A E,8a;T(H,K),16a;O ·Fn34725(SB)
A	m+0(FP),E
A	32(E),G;C	48a,F;I$12,F,F;D	F,F;A	F,80a;C(G)(F),K
C	l0+8(FP),H
A E,8a;T(H,K),16a;O ·Fn34725(SB)
A	m+0(FP),G
A	32(G),F;A	96a,J;C(F)(J),J;W$8,J,L;P$1,L;AH	ae;P$8,J;k	ac;A	88a,E;C(F)(E),E;I$96,E,E;D	E,E;Z(F)(E),E;M	E,ab;A	G,E
C	l1+12(FP),K
A	64a,L;A	56a,R;C	48a,S;A	c,H;A	F,J;A	72a,F;Q	ah;ab:A	80a,E;C(F)(E),E;I$96,E,E;D	E,E;Z(F)(E),E;P$0,E;AF	NE,H;A	G,E
C	l1+12(FP),K
A	64a,L;A	56a,R;C	48a,S;A	F,J;A	72a,F;Q	ah;ac:P$9,J;k	ag;A	88a,E;C(F)(E),E;I$96,E,E;D	E,E;Z(F)(E),E;V	E,ad;A	G,E
C	l1+12(FP),K
A	64a,L;A	56a,R;C	48a,S;A$1,H;A	F,J;A	72a,F;Q	ah;ad:A	80a,E;C(F)(E),E;I$96,E,E;D	E,E;Z(F)(E),E;P$0,E;AF	NE,H;A	G,E
C	l1+12(FP),K
A	64a,L;A	56a,R;C	48a,S;A	F,J;A	72a,F;Q	ah;ae:P$10,J;u	af;P$12,J;k	ag;af:A	G,E
C	l1+12(FP),K
A	64a,L;A	56a,R;C	48a,S;A$1,H;A	F,J;A	72a,F;Q	ah;ag:A	G,E
C	l1+12(FP),K
A	64a,L;A	56a,R;C	48a,S;A	c,H;A	F,J;A	72a,F;ah:s$1,H,H;I$96,S,G;D	G,G;q	H,(J)(G);ai:C	80(E),H;I$32,H,H;C	H,80(E);C(J)(F),H;W$8,H,G;P$1,G;AH	am;P$8,H;k	ak;C(J)(L),H;I$96,H,H;D	H,H;Z(J)(H),H;M	H,aj;A	c,H;Q	ar;aj:C(J)(R),H;I$96,H,H;D	H,H;Z(J)(H),H;P$0,H;AF	NE,H;Q	ar;ak:P$9,H;k	ao;C(J)(L),H;I$96,H,H;D	H,H;Z(J)(H),H;V	H,al;A$1,H;Q	ar;al:C(J)(R),H;I$96,H,H;D	H,H;Z(J)(H),H;P$0,H;AF	NE,H;Q	ar;am:P$10,H;u	an;P$12,H;k	ao;an:A$1,H;Q	ar;ao:A	c,H;Q	ar;ap:O Hp16(SB);Q	av;aq:A$48,H;Aj	R,H,H;ar:s$1,H,H;I$96,K,K;D	K,K;q	H,(J)(K);as:C	80(E),H;I$32,H,H;C	H,80(E)
g(f)
at:O Hp16(SB);au:Ah$0;Q	au;av:Q	av;aw:Q	aw

TEXT ·Fn34788(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	96(E),J;W	J,F,J;P$65536,J;AW	a0;O Hp16(SB);Q	am;a0:A	32(E),J;W$16,F,L;C	L,80(E);D	H,L;C(J)(L),L;I$32,L,L;D	L,L;C(J)(L),J;AA	56(E),(L,R);y	R,J;AE	al;I	J<<4,L,J;AA(J),(J,z);A	Ty0(SB),L;y	L,J;k	ak
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,84a;A(z),F;A	G,K;O(F)
A	m+0(FP),G
C	40(G),F;M	F,a2;V	E,a3;A	32(G),F
C	l0+8(FP),J
I$68,J,L;D	L,L;C	84a,R;W$4,R,U;D	U,U;D	E,Y;W$4,R,S;D	S,S;C(F)(L),L;A$-1,X;C	X,(F)(U);C(F)(Y),U;C(F)(S),X;I$1,X,d;I$28,U,j;D	j,j;C(F)(j),j;P	d,j;AR	a1;D	U,U;C(F)(U),U;AY$2,X,X;I	X<<1,X,X;I	X,U,U;I$12,U,U;Q	ai;a1:A	c,E;Q	a4;a2:
g(f)
a3:C	84a,E;C	E,80(G)
g(f)
a4:V	E,a3;C	L,80a;A	Y,96a;A	S,88a;Q	a6;a5:
C	l0+8(FP),J
C	84a,R;A	96a,Y;A	88a,S;A	G,F;A	L,E
A	m+0(FP),G
C	80a,L;a6:
C	l1+12(FP),U
D	U,X;I$8,E,d;D	d,d;C(F)(X),H;C(F)(d),K;AI$0,L,a7;A	G,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn35259(SB)
A	m+0(FP),E
C	40(E),G;M	G,a2;A	32(E),G
C	l2+16(FP),F
Q	a9;a7:C	H,72a;C	K,68a;A	G,E;A$64,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a2;V	E,a8;C	E,76a;A	E,H;A	K,E;C	68a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn35514(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;M	G,a2;C	76a,E
A	m+0(FP),K
a8:C	72a,H
C	l0+8(FP),G
C	l2+16(FP),F
A	E,J;A	K,E;A	J,K;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn35252(SB)
A	m+0(FP),E
C	40(E),J;M	J,a2;A	32(E),G
C	l2+16(FP),F
D	F,J;C(G)(J),J;P$0,J;AH	af;a9:A	96a,J;C(G)(J),L;A	88a,R;C(G)(R),U;I$1,U,Y;I$28,L,S;D	S,S;C(G)(S),S;P	Y,S;AH	aa;A	c,L;Q	ae;aa:D	L,L;C(G)(L),L;AY$2,U,U;I	U<<1,U,U;I	U,L,L;I$12,L,L;Q	ac;ab:I$12,L,L;A	U,Y;ac:D	L,U;C(G)(U),U;AI$31,U,ad;I$1,Y,U;P	U,S;AH	ab;A	c,L;Q	ae;ad:C	Y,(G)(R);ae:M	L,a5;Q	ag;af:A	E,G;Q	a3;ag:A	E,G;Q	a3;ah:I$12,U,U;A	X,d;ai:D	U,X;C(F)(X),X;AI$31,X,aj;I$1,d,X;P	X,j;AH	ah;A	c,E;Q	a4;aj:C	d,(F)(S);A	U,E;Q	a4;ak:A	J,E;A	L,H;A	Ty3(SB),K;O	Tsig(SB);al:O	Tbnd(SB);am:Ah$0;Q	am

TEXT ·Fn34831(SB),$112-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),U;C	80(E),Y;W$16,Y,S;C	S,80(E);W$4,Y,S;D	S,S;C	G,(U)(S);W$8,Y,S;D	S,S;C	K,(U)(S);D	J,S;C(U)(S),X;P$0,X;AH	a9;I$8,H,X;D	X,X;AB(U)(X),X;A	X,d;AO	X,X;A$17,j;AN	j,d;u	a0;A	c,n;Q	a2;a0:AI$1,X,a1;I$10,H,n;Q	a2;a1:I$20,H,n;D	n,n;C(U)(n),n;a2:I$12,H,l;D	l,l;C(U)(l),l;AD$5,X,$27,v;P$0,X;w	LT,l,v,K;AN	j,d;V	K,a3;D	n,n;AB(U)(n),n;P$3,n;AE	a8;AN	j,d;a3:u	a4;A	c,U;Q	a6;a4:AI$1,X,a5;I$10,H,U;Q	a6;a5:I$20,H,S;D	S,S;C(U)(S),U;a6:
A	E,m+0(FP)
C	Y,100a;W$8,Y,G;A	U,H;A$1,L;A	J,R;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;C R,40a;O ·gcasmFwdFn34830(SB)
A	m+0(FP),U
C	40(U),Y;M	Y,a7;A	U,E;C	100a,Y;Q	a9;a7:
g(f)
a8:A$1,H;C	H,(U)(S);a9:C	Y,80(E)
g(f)

TEXT ·Fn351(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;D	H,F;C(G)(F),J;C	J,80a;A	c,H;Q	a1;a0:I$1,L,L;C	L,(G)(F);I$1,H,H;a1:I	J,H,L;D	L,R;Z(G)(R),R;P$32,R;AH	a2;V	R,a3;P$9,R;u	a3;P$32,R;k	a0;Q	a3;a2:W$40,R,U;P$1,U;Ad	a3;W$44,R,U;P$3,U;Ad	a3;W$58,R,R;P$1,R;AQ	a0;a3:
A	E,m+0(FP)
C	H,100a;I$1,H,K;A$1,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn11470(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a5;C	E,96a;C	100a,H;V	H,a4;C	80a,K;A	E,F;A	G,E;A	H,J;A	F,H;A	J,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	96a,E
A	m+0(FP),G
a4:A$8570462,H;A$9873408,K;Q	a7;a5:A	c,E
C E,r0+16(FP)
g(f)
a6:A	H,E;A	G,H;A	F,K
A	m+0(FP),G
a7:C	H,92a;C	K,88a;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,84a
A	m+0(FP),E
C	92a,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	96a,H;C	92a,F;P	F,H;k	a8;A	c,F;Q	ad;a8:C	84a,J;P	J,E;w	HI,J,E,L;V	L,ab;A	H,R;Q	aa;a9:W$1,L,L;I$1,H,H;I$1,F,F;aa:D	H,U;Z(G)(U),U;A	·_consts+8(SB),Y;I	U,Y,U;D	U,U;Z(G)(U),U;D	F,S;Z(G)(S),S;I	Y,S,Y;D	Y,Y;Z(G)(Y),Y;P	U,Y;k	ac;P$1,L;k	a9;A	R,H;ab:W	E,J,F;Q	ad;ac:W	Y,U,F;A	R,H;ad:V	F,ae;C	88a,F;I$12,F,F;D	F,J;C(G)(J),G;M	G,a6;A	c,E;Q	af;ae:C	88a,E;af:C	E,76a;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),K;M	K,a5;C	76a,E
C E,r0+16(FP)
g(f)

TEXT ·Fn35111(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$8,H,J;D	J,J;C(F)(J),L;I$12,H,R;D	R,R;C(F)(R),R;P	L,R;AQ	a0;A$8,E;Q	a4;a0:W	L,R,G;P$3,G;AH	a2;V	G,a1
C	H,l0+8(FP)
C	K,l1+12(FP)
A	F,80a;A	J,72a;C	R,64a;C	G,68a;I$4,H,J;D	J,J;C(F)(J),F;I$37,F,H;A	L,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
C	l0+8(FP),H
C	l1+12(FP),K
C	68a,G;A	80a,F;A	72a,J;C	64a,R;a1:C	R,(F)(J);I$4,H,H;D	H,H;C(F)(H),H;I$36,H,H;D	H,H;q	G,(F)(H);A$11,E;Q	a4;a2:D	L,G;I$2,L,R;D	R,R;Z(F)(R),R;I$3,L,U;D	U,U;Z(F)(U),U;I$4,L,L;Ar$16,R,$8,R;AL	U<<24,R,R;AB(F)(G),U;C	L,(F)(J);A$1114111,J;P	J,R;AQ	a3;AL	R,U,J;s$2095104,J,L;A$55296,R;P	R,L;k	a5;a3:C(F)(G),G;I$4,H,H;D	H,H;C(F)(H),J;I$37,J,J;D	J,J;C	G,(F)(J);C(F)(H),H;I$36,H,H;D	H,H;A$4,G;q	G,(F)(H);A$12,E;a4:D	K,H;C	E,(F)(H);A$65535,J;a5:A	J,E
C E,r0+16(FP)
g(f)

TEXT ·Fn35475(SB),$128-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
A	32(E),Y;C	80(E),S;W$112,S,X;C	X,80(E);D	L,X;C(Y)(X),d;P$0,d;AH	a5;I$24,H,d;D	d,d;C(Y)(d),d;I$48,H,j;D	j,j;C(Y)(j),j;AL	j,d,d;V	d,a0;A$30,K;C	K,(Y)(X);Q	a5;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	S,96a;A	X,112a;W$60,S,X;D	X,X;A$2,d;AO	d,(Y)(X);W$64,S,X;D	X,X;A$26254004,d;C	d,(Y)(X);W$84,S,X;W$72,S,d;D	d,d;A	d,104a;A	c,(Y)(d);W$76,S,d;D	d,d;C	J,(Y)(d);W$80,S,d;D	d,d;C	G,(Y)(d);D	X,d;C	K,(Y)(d);W$88,S,d;D	d,d;C	c,(Y)(d);W$92,S,d;D	d,d;A$22906,j;C	j,(Y)(d);A(Y)(d),d;W$104,S,j;D	j,j;A	d,(Y)(j);W$64,S,Y;C	Y,100a;W$104,S,S;A	X,K;A	J,G;A	F,J;A	c,R;A	L,U;A	Y,F;A	S,L;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;T(R,U),40a;O ·gcasmFwdFn35484(SB)
A	m+0(FP),E
C	40(E),Y;M	Y,a3;A	32(E),G;A	112a,F;C(G)(F),J;P$0,J;AH	a2;A	104a,J;C(G)(J),J;V	J,a1;A$65538,K;C	K,(G)(F);Q	a2;a1:
C	l0+8(FP),H
C	100a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn35478(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;a2:C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:A	c,E
C E,r0+32(FP)
g(f)
a4:A	K,E
C	l0+8(FP),H
C	96a,S;a5:C	S,80(E);A	H,E
C E,r0+32(FP)
g(f)

TEXT ·Fn35534(SB),$16-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
A	32(E),R;I$4,H,U;D	U,U;AB(R)(U),U;A	U,Y;AK$0,Y,a5;I$8,H,Y;D	Y,Y;C(R)(Y),Y;AO	U,U;AK$31,U,a0;AD$5,U,$27,Y;a0:P	Y,K;AW	a1;A	K,E;Q	a2;a1:A	K,E;A	Y,K;a2:AI$31,E,a3;A	c,K;a3:W	K,Y,Y;P	Y,G;w	LT,G,Y,Y;P$0,G;w	GE,Y,c,G;V	F,a4;I$16,H,Y;D	Y,Y;C(R)(Y),Y;I	J<<1,F,F;AI$31,L,a6;A	c,E;Q	ai;a4:P$0,G;AF	EQ,E
C E,r0+32(FP)
g(f)
a5:A	c,E
C E,r0+32(FP)
g(f)
a6:P	G,L;k	aa;V	G,a9;AI$1,U,a7;I$6,H,Y;a7:I	K<<1,Y,H;P	F,H;u	a8;P$0,G;AR	ac;A	H,E;Q	af;a8:A$1,E;Q	ab;a9:A$1,E;Q	ab;aa:A	c,E
C E,r0+32(FP)
g(f)
ab:
C E,r0+32(FP)
g(f)
ac:A	c,E;ad:P$0,E;AF	EQ,E;Q	ab;ae:I$2,F,F;af:D	H,K;AB(R)(K),K;D	F,J;AB(R)(J),J;W	J,K,K;M	K,ag;I$2,H,H;I	G<<1,E,K;P	H,K;AQ	ae;Q	ac;ag:A	K,E;Q	ad;ah:I$2,E,E;ai:I	J<<1,F,L;I	L,E,L;D	L,L;AB(R)(L),L;M	L,ah;At$1,E,$31,L;Q	a6

TEXT ·Fn35538(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$8,H,F;D	F,F;C(G)(F),F;I$4,H,J;D	J,J;AO(G)(J),J;AD$5,J,$27,L;P$0,J;w	LT,F,L,F;P	F,K;AT	a0;A$65535,J;Q	a3;a0:I$16,H,L;D	L,L;C(G)(L),L;AI$1,J,a1;I$6,H,L;a1:I	K<<1,L,H;D	H,J;AB(G)(J),J;s$63488,J,R;A$55296,U;P	U,R;k	a3;AK$10,J,a2;I$1,K,H;P	H,F;u	a3;I	H<<1,L,H;D	H,H;AB(G)(H),H;s$64512,H,K;A$56320,G;P	G,K;k	a3;I	J<<10,H,H;A$56613888,K;W	K,H,E
C E,r0+16(FP)
g(f)
a2:P$0,K;AR	a3;W$2,H,H;D	H,H;AB(G)(H),H;s$64512,H,K;P	U,K;k	a3;I	H<<10,J,H;A$56613888,K;W	K,H,J;a3:A	J,E
C E,r0+16(FP)
g(f)

TEXT ·Fn35612(SB),$16-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A$8706,H;P	H,K;AW	a0;A	c,E;Q	ac;a0:A$120596,G;P	G,K;AH	a4;A$120512,G;P	G,K;AH	a1;W	H,K,H;P$28,H;AQ	ab;C	H,H;s$31,H,H;A$1,K;AY	H,K,H;A$268435489,K;AN	K,H;u	ab;A$1,E;Q	ac;a1:A$120513,H;P	H,K;k	a2;A$1,E;Q	ac;a2:A$120539,H;P	H,K;k	a3;A$1,E;Q	ac;a3:A$120571,H;P	H,K;k	ab;A$1,E;Q	ac;a4:A$120686,H;P	H,K;AH	a7;A$120597,H;P	H,K;k	a5;A$1,E;Q	ac;a5:A$120629,H;P	H,K;k	a6;A$1,E;Q	ac;a6:A$120655,H;P	H,K;k	ab;A$1,E;Q	ac;a7:A$120744,H;P	H,K;AH	a9;A$120687,H;P	H,K;k	a8;A$1,E;Q	ac;a8:A$120713,H;P	H,K;k	ab;A$1,E;Q	ac;a9:A$120745,H;P	H,K;k	aa;A$1,E;Q	ac;aa:A$120771,H;P	H,K;k	ab;A$1,E;Q	ac;ab:A	c,E;ac:
C E,r0+24(FP)
g(f)

TEXT ·Fn35626(SB),$16-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),H;A$55295,G;P	G,K;AQ	a0;AD$4,K,$28,G;s$268435454,G,G;A	·_consts+1768(SB),F;I	F,G,G;D	G,G;AB(H)(G),G;s$31,K,K;I	G<<2,K,K;Q	a5;a0:A$65535,G;P	G,K;AQ	a3;A$56320,G;P	G,K;AE	a1;A$640,E;Q	a2;a1:A	c,E;a2:AD$4,K,$28,G;s$268435454,G,G;I	G,E,G;A	·_consts+1768(SB),F;I	F,G,G;D	G,G;AB(H)(G),G;s$31,K,K;I	G<<2,K,K;Q	a5;a3:A$1114111,G;P	G,K;Ad	a4;A$4756,K;Q	a5;a4:AD$10,K,$22,G;s$4194302,G,G;AD$4,K,$28,F;s$126,F,F;AA	·_consts+1768(SB),(J,L);I	G,L,G;D	G,G;AB(H)(G),G;I	G<<1,F,G;I	G,J,G;D	G,G;AB(H)(G),G;s$31,K,K;I	G<<2,K,K;a5:A	·_consts+1768(SB),G;I	K<<1,G,K;D	K,K;AB(H)(K),H;P$64,H;AT	a7;P$704,H;AE	a6;A$1,E
C E,r0+24(FP)
g(f)
a6:P$1344,H;A$2,H;A$3,K;w	LO,H,K,E
C E,r0+24(FP)
g(f)
a7:A	c,E
C E,r0+24(FP)
g(f)

TEXT ·Fn35726(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$32,H,G;D	G,G;C(K)(G),F;I$28,H,J;D	J,J;C(K)(J),L;P	F,L;Aq	a0;I$8,H,J;D	J,J;C	F,(K)(J);I$4,H,J;D	J,J;C	F,(K)(J);I$1,F,F;C	F,(K)(G);A	c,G;Q	a5;a0:I$24,H,F;D	F,F;C(K)(F),L;I$20,H,R;D	R,R;C(K)(R),R;P	L,R;AR	a1;I$1,L,L;C	L,(K)(F);I$16,H,F;D	F,F;C(K)(F),R;I$8,R,R;D	R,R;C(K)(R),R;I	L<<3,R,R;D	R,R;C(K)(R),R;C	R,(K)(G);C(K)(F),F;I$8,F,F;D	F,F;C(K)(F),F;I	L<<3,F,F;I$4,F,F;D	F,F;C(K)(F),F;W$1,F,F;C	F,(K)(J);C(K)(G),F;I$8,H,J;D	J,J;C	F,(K)(J);I$4,H,J;D	J,J;C	F,(K)(J);I$1,F,F;C	F,(K)(G);A	c,G;Q	a5;a1:I$36,H,G;D	G,G;C(K)(G),F;I$40,H,J;D	J,J;C(K)(J),J;P	F,J;AH	a2;A	c,E;Q	a6;a2:I$4,H,J;D	J,J;A$-1,L;C	L,(K)(J);I$1,F,J;C	J,(K)(G);I$16,H,G;D	G,G;C(K)(G),G;I$44,G,G;D	G,G;C(K)(G),G;AI$31,F,a3;A	c,G;Q	a5;a3:I$4,G,J;D	J,J;C(K)(J),J;P	F,J;AH	a4;A	c,G;Q	a5;a4:I$12,G,G;D	G,G;C(K)(G),G;I	F<<2,G,G;D	G,G;C(K)(G),G;a5:I$12,H,H;D	H,H;C	G,(K)(H);A$1,E;a6:
C E,r0+16(FP)
g(f)

TEXT ·Fn35790(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;I$40,H,J;D	J,J;A	J,64a;C(F)(J),L;P$0,L;AH	a1;I$32,H,L;D	L,L;I$52,H,R;D	R,R;C(F)(R),R;I$24,R,R;D	R,R;C(F)(R),R;AA	56(E),(U,Y);A(F)(L),K;y	Y,R;AE	aa;I	R<<4,U,F;AA(F),(F,z);A	Ty14(SB),L;y	L,F;k	a9
C	H,l0+8(FP)
A(z),F;A	c,G;O(F)
A	m+0(FP),F
C	40(F),J;M	J,a2;V	E,a0;A	32(F),J;A	64a,R;C(J)(R),L;A	F,E
C	l0+8(FP),H
A	J,F;A	R,J;Q	a1;a0:A$-1,E
C E,r0+16(FP)
g(f)
a1:W$1,L,R;C	R,(F)(J);I$48,H,U;D	U,U;C(F)(U),Y;I	R<<1,Y,S;D	S,S;AB(F)(S),S;s$64512,S,X;A$56320,d;P	d,X;k	a6;P$1,L;AH	a5;I$32,H,L;D	L,L;I$52,H,R;D	R,R;C(F)(R),R;I$24,R,R;D	R,R;C(F)(R),R;AA	56(E),(Y,X);A(F)(L),K;y	X,R;AE	a8;I	R<<4,Y,F;AA(F),(F,z);A	Ty14(SB),L;y	L,F;k	a7;A	U,56a;C	S,52a;A(z),F;A	c,G;O(F)
A	m+0(FP),F
C	40(F),J;V	J,a3;a2:A	c,E
C E,r0+16(FP)
g(f)
a3:M	E,a4;C	52a,S;Q	a6;a4:A	32(F),F;A	56a,H;C(F)(H),Y;A	64a,H;C(F)(H),R;A	H,J;C	52a,S;a5:I	R<<1,Y,H;W$2,H,H;D	H,H;AB(F)(H),H;s$64512,H,K;A$55296,G;P	G,K;k	a6;W$1,R,K;C	K,(F)(J);I	H<<10,S,H;A$56613888,K;W	K,H,S;a6:A	S,E
C E,r0+16(FP)
g(f)
a7:A	F,E;A	L,H;A	Ty3(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,E;A	L,H;A	Ty3(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);Ah$0

TEXT ·Fn35878(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;D	G,G;C(F)(G),J;P$0,J;AH	a7;I$4,H,J;D	J,J;C(F)(J),L;AJ$2,L;AR	a6;I$8,H,R;D	R,R;C(F)(R),U;I$1,L,Y;P	L,U;AR	a0;I$12,H,E;D	E,E;C(F)(E),E;Q	a1;a0:A$1073741824,S;P	S,U;AW	a5;I	U,U,U;P	Y,U;CSINC	GT,U,L,L;A$536870912,U;P	U,L;AE	a4
A	E,m+0(FP)
C	K,l1+12(FP)
A	G,96a;A	J,88a;A	R,80a;C	L,68a;I$12,H,G;D	G,G;A	G,72a;C(F)(G),H;AY$2,L,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34279(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a3;A	32(G),H;V	E,a2;A	80a,K;C	68a,G;C	G,(H)(K);A	72a,K;C	E,(H)(K);A	88a,K;C(H)(K),L;I$1,L,Y;A	K,J;A	H,F
C	l1+12(FP),K
a1:C	Y,(F)(J);I	L<<2,E,E;D	E,E;C	K,(F)(E);Q	a7;a2:A	96a,E;A$7,K;C	K,(H)(E)
g(f)
a3:
g(f)
a4:A$1,E;C	E,(F)(G)
g(f)
a5:A$1,E;C	E,(F)(G)
g(f)
a6:A$1,E;C	E,(F)(G)
g(f)
a7:
g(f)

TEXT ·Fn35883(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;AI$31,K,a0;A	c,H;Q	a2;a0:A	32(E),G;I$4,H,F;D	F,F;C(G)(F),F;P	F,K;Aq	a1;A	c,H;Q	a2;a1:I$12,H,H;D	H,H;C(G)(H),H;I	K<<2,H,H;D	H,H;C(G)(H),H;a2:A	H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn35898(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;AK$31,K,a3;A	32(E),F;I$4,H,J;D	J,J;C(F)(J),L;P	L,K;AR	a2
C	K,l1+12(FP)
A	J,88a;I$8,H,R;D	R,R;C(F)(R),U;P	U,K;AR	a1;A$1073741823,G;P	G,U;AH	a3;I$12,H,G;D	G,G;C(F)(G),G;P$0,G;AF	GT,L;P	G,K;AF	GT,Y;AN	Y,L;k	a3;I	U,U,L;P	L,K;w	LT,L,K,L;P	G,L;w	LT,L,G,U;P$0,G;w	GT,U,L,G;A$536870911,L;P	L,G;AH	a3
A	E,m+0(FP)
C	H,l0+8(FP)
A	R,80a;C	G,68a;I$16,H,J;D	J,J;A	J,72a;C(F)(J),H;AY$2,G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn34279(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a0;V	E,a3;A	32(G),F;A	80a,J;C	68a,R;C	R,(F)(J);A	72a,J;C	E,(F)(J);A	88a,J;C(F)(J),L;A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
Q	a1;a0:
g(f)
a1:P	L,K;AR	a2;W	L,K,R;AY$2,R,G;V	G,a2;A	F,96a;I$16,H,J;D	J,J;C(F)(J),F;I	L<<2,F,H;A	c,K;A E,8a;T(H,K),16a;C G,24a;O Hp19(SB)
C	l1+12(FP),K
A	88a,J;A	96a,F;a2:C	K,(F)(J);a3:
g(f)

TEXT ·Fn36001(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),J;C	96(E),L;W	L,J,L;P$65536,L;AW	a0;O Hp16(SB);Q	aa;a0:A	32(E),L;W$1072,J,R;C	R,80(E);A	·_consts+1784(SB),U;C(L)(U),U;AN	H,U;u	a7
A	E,m+0(FP)
C	J,96a;A	·_consts+1792(SB),U;C(L)(U),U;A$23099,Y;P	Y,U;u	a1;W$1024,J,R;A$1023,Y;Q	a4;a1:
C	K,l1+12(FP)
C	G,l2+16(FP)
C	R,100a;W$1088,J,F;C	F,80(E);A	·_consts+1800(SB),F;C(L)(F),H;W$1080,J,G;A$1,K;A E,8a;C H,16a;A K,24a;C G,32a;O ·gcasmFwdFn37745(SB);C 40a,E
A	m+0(FP),F
A	32(F),J;V	E,a2;A	·_consts+304(SB),L;C	E,(J)(L);C	96a,L;Q	a3;a2:C	96a,L;W$1048,L,R;W$1036,L,U;D	U,U;C	c,(J)(U);W$1080,L,U;D	U,U;A(J)(U),U;D	R,R;W$1040,L,Y;D	Y,Y;Aj$1,U,S;A$-8543223759426509416,X;Aw	X,S,S;Aj$28,S,S;A$1000000000,X;MSUB	S,U,X,U;A	S,(J)(R);C	U,(J)(Y);a3:C	100a,G;C	G,80(F);W$1048,L,R;D	R,R;A(J)(R),R;D	G,U;A	R,(J)(U);W$1040,L,R;D	R,R;C(J)(R),R;W$1064,L,U;D	U,U;C	R,(J)(U);W$1024,L,H;A	F,E;A$9603795,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37959(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a5;C	96a,J;I	E,J,U;A	32(F),L;A$1023,Y;W	E,Y,Y;W$1024,U,R;A	F,E
C	l1+12(FP),K
C	l2+16(FP),G
a4:W$1028,J,U;D	U,U;C	G,(L)(U);W$1,J,J;D	J,J;q	c,(L)(J);A	R,H;A	G,F;A	K,G;A	Y,K;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn37964(SB);C 32a,E
A	m+0(FP),E
C	40(E),J;M	J,a5;A	32(E),G;A	·_consts+1792(SB),F;C(G)(F),G;AA	56(E),(F,J);y	J,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty8(SB),H;y	H,G;k	a8;A(z),K;C	96a,G;W$1024,G,H;O(K)
A	m+0(FP),K
C	40(K),G;V	G,a6;a5:
g(f)
a6:A	K,E;C	96a,J;a7:C	J,80(E)
g(f)
a8:A	G,E;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn36350(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
q(E),Af;P	H,K;Ad	a0;A	32(E),G;Q	a2;a0:A$1,E;a1:
C E,r0+16(FP)
g(f)
a2:D	H,F;q(G)(F),F;AK$31,F,a3;A$1,E;Q	a7;a3:AJ$96,F;AQ	a4;s$255,F,F;AL$32,F,F;P$160,F;u	ac;I$1,H,F;P	F,K;Ad	ab;D	F,F;Z(G)(F),F;A	F,J;P$64,J;AT	aa;s$255,F,F;W$253,F,J;P$3,J;AT	a9;P$127,F;k	a6;Q	a8;a4:AJ$32,F;AE	a5;A$1,E;Q	a7;a5:AJ$4,F;AQ	ah;I$1,H,F;P	F,K;Ad	ag;D	F,F;Z(G)(F),F;A	F,J;P$64,J;AT	af;s$255,F,F;W$253,F,J;P$3,J;AT	ae;P$127,F;u	ad;a6:A$2,E;a7:I	H,E,H;P	H,K;AQ	a2;Q	a0;a8:A	c,E;Q	a1;a9:A	c,E;Q	a1;aa:A	c,E;Q	a1;ab:A	c,E;Q	a1;ac:A	c,E;Q	a1;ad:A	c,E;Q	a1;ae:A	c,E;Q	a1;af:A	c,E;Q	a1;ag:A	c,E;Q	a1;ah:A	c,E;Q	a1

TEXT ·Fn36536(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),J;W	J,F,J;P$65536,J;AW	a0;O Hp16(SB);Q	ab;a0:
A	E,m+0(FP)
W$32,F,F;A	32(E),J;C	F,80(E);V	K,a1;I$323,K,F;D	F,F;Z(J)(F),F;s$254,F,F;Q	a5;a1:
C	H,l0+8(FP)
V	H,a2;I$508,H,F;D	F,F;I$500,H,L;D	L,L;C(J)(L),L;AA	56(E),(R,U);C(J)(F),G;y	U,L;AE	aa;I	L<<4,R,F;AA(F),(F,z);A	Ty4(SB),J;y	J,F;k	a9;A(z),F;A$328,K;O(F)
A	m+0(FP),F
C	40(F),J;M	J,a6;A	32(F),J;Q	a3;a2:A$328,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),J;A	K,F;a3:M	E,a4;A	c,E;Q	a8;a4:I$323,E,L;D	L,L;Z(J)(L),L;AL$1,L,L
C	l0+8(FP),H
A	E,K;A	L,F
A	m+0(FP),E
a5:C	K,68a;I$72,K,L;D	L,L;q	c,(J)(L);I$64,K,L;D	L,L;A	c,(J)(L);I$56,K,L;D	L,L;A$-1,R;A	R,(J)(L);I$32,K,L;D	L,L;C	H,(J)(L);I$24,K,L;D	L,L;A	c,(J)(L);I$16,K,L;D	L,L;C	c,(J)(L);I$8,K,L;D	L,L;A	c,(J)(L);D	K,L;C	c,(J)(L);AL$2,F,F;I$323,K,L;D	L,L;q	F,(J)(L);I$36,K,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn36555(SB)
A	m+0(FP),F
C	40(F),J;V	J,a7;a6:A	c,E
C E,r0+16(FP)
g(f)
a7:C	68a,E;a8:C	80(F),H;I$32,H,H;C	H,80(F)
C E,r0+16(FP)
g(f)
a9:A	F,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:Q	ab

TEXT ·Fn36568(SB),$16-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
q(E),Af;V	K,a1;A	32(E),G;s$3,K,F;P$4,K;AE	a0;A	c,L;A$-2128831035,J;Q	a4;a0:A	c,E;A$-2128831035,J;Q	a3;a1:A$-2128831035,E
C E,r0+24(FP)
g(f)
a2:A	L,E;a3:I	E,H,L;D	L,R;q(G)(R),R;I$1,L,U;D	U,U;q(G)(U),U;I$2,L,Y;D	Y,Y;q(G)(Y),Y;I$3,L,L;D	L,L;q(G)(L),L;A$16777619,S;Ag	S,J,J;AS	R,J,J;Ag	S,J,J;AS	J,U,J;Ag	S,J,J;AS	J,Y,J;Ag	S,J,J;AS	J,L,J;I$4,E,L;s$-4,K,R;P	L,R;k	a2;V	F,a5;a4:I	L,H,H;Q	a7;a5:A	J,E
C E,r0+24(FP)
g(f)
a6:W$1,F,F;I$1,H,H;A	K,J;a7:D	H,K;q(G)(K),K;A$16777619,L;Ag	L,J,J;AS	K,J,K;P$1,F;k	a6;A	K,J;Q	a5

TEXT ·Fn36652(SB),$128-44
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
C l6+32(FP),R
C	80(E),K;C	K,104a;W$16,K,K;C	K,112a;C	K,80(E);A E,8a;C H,16a;O ·gcasmFwdFn36650(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;M	E,a0;A	c,E;Q	a5;a0:A	K,E
C	l0+8(FP),H
A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn36637(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;M	E,a1;A	G,K;A	c,E;Q	a5;a1:
C	l1+12(FP),E
V	E,a4
C	l2+16(FP),F
P$65536,F;AT	a2;A	32(G),F;C	112a,J;D	J,L;A$65535,R;C	R,(F)(L);A	G,E
C	l0+8(FP),H
A$9101901,K;A	J,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn36713(SB)
A	m+0(FP),F
C	40(F),J;M	J,a6;A	F,K;A	c,E;Q	a5;a2:
C	l0+8(FP),H
A	E,K
C	l3+20(FP),J
C	l4+24(FP),L
C	l5+28(FP),R
C	l6+32(FP),U
A	G,E;A$9844351,G;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;T(R,U),40a;O ·gcasmFwdFn36641(SB);C 48a,E
A	m+0(FP),Y
C	40(Y),S;M	S,a6;M	E,a3;A	Y,K;A	c,E;Q	a5;a3:A	c,E;Q	a8;a4:A	G,E
C	l0+8(FP),H
A$8657358,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn36713(SB)
A	m+0(FP),F
C	40(F),J;M	J,a6;A	F,K;A	c,E;a5:C	104a,H;C	H,80(K)
C E,r0+40(FP)
g(f)
a6:A	c,E
C E,r0+40(FP)
g(f)
a7:A	E,Y;A	G,E;a8:C	E,108a;A	Y,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn36648(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;V	E,ac;C	E,116a;A	K,E;C	108a,H;A E,8a;C H,16a;O ·gcasmFwdFn36628(SB)
A	m+0(FP),E
C	40(E),K;M	K,a6;A	32(E),K;C	116a,G;I$28,G,F;D	F,F;C(K)(F),F;A	F,J;s$31,J,J;A$1,L;AY	J,L,J;A$280,L;AN	L,J;u	a9;P$8,F;AF	LS,F;Q	aa;a9:A	c,F;aa:M	F,ab
C	l0+8(FP),H
I$256,H,F;D	F,F;C(K)(F),K;P$1,K;k	a7;A	E,K;A	G,E;Q	a5;ab:A	E,K;A	G,E;Q	a5;ac:C	108a,E;Q	a5

TEXT ·Fn3669(SB),$64-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;D	H,G;A	G,48a;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn35935(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K;A	48a,G;C	c,(K)(G)
C	l0+8(FP),G
I$4,G,F;D	F,F;C(K)(F),F;V	F,a6;I$16,G,F;D	F,F;C(K)(F),H;V	H,a1;D	H,F;C(K)(F),J;W$1,J,L;C	L,(K)(F);P$1,J;u	a0;I$4,H,F;D	F,F;C(K)(F),K;A$-1008,F;AN	F,K;k	a1;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3
C	l0+8(FP),G
Q	a1;a0:A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3
C	l0+8(FP),G
a1:I$4,G,H;C	H,44a;A E,8a;C H,16a;O ·gcasmFwdFn11603(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K
C	l0+8(FP),G
I$20,G,F;D	F,F;C(K)(F),H;V	H,a5;A	F,48a;D	H,J;C(K)(J),L;W$1,L,R;C	R,(K)(J);P$1,L;u	a2;I$4,H,J;D	J,J;C(K)(J),J;A$-1008,L;AN	L,J;k	a5;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),K
C	40(K),G;M	G,a3;A	32(K),K
C	l0+8(FP),G
A	48a,F;Q	a5;a2:A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:
g(f)
a4:A	32(K),K
C	l0+8(FP),G
A	48a,F;a5:C	c,(K)(F);I$12,G,E;D	E,E;A	c,(K)(E);C	44a,E;D	E,E;A	c,(K)(E);a6:A	·_consts+88(SB),E;A(K)(E),H;W$1,H,H;A	H,(K)(E)
g(f)

TEXT ·Fn36808(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	H,F;Z(G)(F),F;A	F,J;P$142,J;k	a2;P$2,K;AW	a0;A$-1,E;Q	ab;a0:I$1,H,H;D	H,H;Z(G)(H),H;I$32,H,H;s$255,H,H;P$193,H;AT	a1;A$2,E;Q	ab;a1:A$-1,E;Q	ab;a2:P$143,J;k	a6;P$3,K;AW	a3;A$-1,E;Q	ab;a3:I$1,H,K;D	K,K;Z(G)(K),K;I$95,K,K;s$255,K,K;P$93,K;Ad	a4;A$-1,E;Q	ab;a4:I$2,H,H;D	H,H;Z(G)(H),H;I$95,H,H;s$255,H,H;P$94,H;AT	a5;A$-1,E;Q	ab;a5:A$3,E;Q	ab;a6:q	F,F;AK$31,F,a7;A$1,E;Q	ab;a7:P$2,K;AW	a8;A$-1,E;Q	ab;a8:I$95,F,K;s$255,K,K;P$93,K;Ad	a9;A$-1,E;Q	ab;a9:I$1,H,H;D	H,H;Z(G)(H),H;I$95,H,H;s$255,H,H;P$93,H;Ad	aa;A$-1,E;Q	ab;aa:A$2,E;ab:
C E,r0+16(FP)
g(f)

TEXT ·Fn36854(SB),$80-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;W$16,F,J;A	32(E),L;C	J,80(E);M	H,a0;A$-1,H;Q	ad;a0:I$4,H,J;D	J,J;C(L)(J),J;P$2,J;AH	a3;M	J,a1;P$16,G;AE	a6;A$1,K;Q	ac;a1:P$1,J;k	a2;P$20,G;AE	a6;A$1,K;Q	ac;a2:P$2,J;k	a6;P$28,G;AE	a6;A$1,K;Q	ac;a3:P$3,J;k	a4;P$32,G;AE	a6;A$1,K;Q	ac;a4:P$4,J;k	a5;P$48,G;AE	a6;A$1,K;Q	ac;a5:P$5,J;k	a6;P$64,G;AE	a6;A$1,K;Q	ac;a6:
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,68a;D	H,J;C(L)(J),H;W$4,F,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn18691(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a9;P$0,E;AR	a7;A	F,E;C	68a,F;A	c,H;Q	ad;a7:A	F,E;A E,8a;O ·gcasmFwdFn17917(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a9;M	E,a8;A	32(H),K;A	c,E;Q	ab;a8:A	E,K;A	H,E;A	K,H;A E,8a;C H,16a;O ·Fn17923(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;V	G,aa;a9:A	c,E
C E,r0+24(FP)
g(f)
aa:A	32(K),H;A	H,G;A	K,H;A	G,K;ab:
C	l0+8(FP),G
I$12,G,F;D	F,F;C	E,(K)(F);A	H,E;A	G,H;C	68a,F;A	K,L;A$2,K;ac:I$8,H,H;D	H,H;C	K,(L)(H);A$-1,H;ad:C	F,80(E);A	H,E
C E,r0+24(FP)
g(f)

TEXT ·Fn37039(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;W$1,F,F;D	F,F;q	c,(G)(F);V	K,a1;s$3,K,J;P$4,K;AT	a0;A	c,E;Q	a6;a0:A	c,E;Q	a2;a1:Z(G)(F),H;W$1,H,H;AD$31,H,$1,E
C E,r0+16(FP)
g(f)
a2:I	H,E,H;Q	a4;a3:W$1,J,J;I$1,H,H;a4:D	H,K;Z(G)(K),K;Z(G)(F),L;AL	K,L,K;q	K,(G)(F);P$1,J;k	a3;Q	a1;a5:A	L,E;a6:I	H,E,L;D	L,R;Z(G)(R),R;Z(G)(F),U;AL	R,U,R;q	R,(G)(F);I$1,L,U;D	U,U;Z(G)(U),U;Z	R,R;AL	R,U,R;q	R,(G)(F);I$2,L,U;D	U,U;Z(G)(U),U;Z	R,R;AL	R,U,R;q	R,(G)(F);I$3,L,L;D	L,L;Z(G)(L),L;Z	R,R;AL	R,L,L;q	L,(G)(F);I$4,E,L;s$-4,K,R;P	L,R;k	a5;V	J,a1;A	L,E;Q	a2

TEXT ·Fn37048(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;D	K,J;Z(F)(J),K;A$8391206,H;A$65,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37982(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;V	E,a0;C	E,84a
C	l1+12(FP),L
I$1,L,L;D	L,L;Z(J)(L),K;A	F,E;A$8391206,H;A$65,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37982(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;V	E,a0;C	E,80a
C	l1+12(FP),L
I$2,L,L;D	L,L;Z(J)(L),K;A	F,E;A$8391206,H;A$65,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37982(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;V	E,a0;C	E,76a
C	l1+12(FP),L
I$3,L,L;D	L,L;Z(J)(L),K;A	F,E;A$8391206,H;A$65,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37982(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;V	E,a0;C	E,72a
C	l1+12(FP),L
I$4,L,L;D	L,L;Z(J)(L),K;A	F,E;A$8391206,H;A$65,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37982(SB);C 32a,E
A	m+0(FP),F
A	32(F),F;M	E,a1;A	F,J;a0:
C	l0+8(FP),H
D	H,H;C	c,(J)(H);A	c,E
C E,r0+16(FP)
g(f)
a1:
C	l0+8(FP),H
D	H,H;A$8391206,K;W	K,E,G;C	84a,J;W	K,J,J;C	80a,L;W	K,L,L;AL	L<<6,J,J;C	76a,L;W	K,L,L;AL	L<<12,J,J;C	72a,L;W	K,L,K;AL	K<<18,J,K;AL	G<<24,K,K;C	K,(F)(H)
C	l1+12(FP),H
I$5,H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn37115(SB),$176-12
N
A m+0(FP),E
C	80(E),F;C	96(E),J;W	J,F,J;P$65536,J;Aq	a5
A	E,m+0(FP)
C	F,124a;A	32(E),J;W$16,F,L;C	L,104a;C	L,80(E);A	·_consts+1808(SB),R;C(J)(R),R;AI$31,R,a2;W$32,F,L;C	L,80(E);A	·_consts+1816(SB),L;C(J)(L),H;W$24,F,G;A$1,K;A E,8a;C H,16a;A K,24a;C G,32a;O ·gcasmFwdFn37745(SB);C 40a,E
A	m+0(FP),F
A	32(F),J;V	E,a0;A	·_consts+304(SB),G;C	E,(J)(G);C	124a,G;Q	a1;a0:A	·_consts+1824(SB),G;C	c,(J)(G);C	124a,G;W$24,G,L;D	L,L;A(J)(L),L;A	·_consts+1832(SB),R;Aj$1,L,U;A$-8543223759426509416,Y;Aw	Y,U,U;Aj$28,U,U;A$1000000000,Y;MSUB	U,L,Y,L;A	U,(J)(R);A	·_consts+1840(SB),R;C	L,(J)(R);a1:C	104a,L;C	L,80(F);A	·_consts+1808(SB),L;C	c,(J)(L);A$999,E;Q	a9;a2:W$32,F,L;C	L,80(E);A	·_consts+1816(SB),L;C(J)(L),H;W$24,F,G;A$1,K;A E,8a;C H,16a;A K,24a;C G,32a;O ·gcasmFwdFn37745(SB);C 40a,E
A	m+0(FP),F
A	32(F),J;V	E,a3;A	·_consts+304(SB),K;C	E,(J)(K);C	124a,K;C	104a,L;Q	a4;a3:C	124a,K;W$4,K,G;D	G,G;C	c,(J)(G);W$24,K,G;D	G,G;A(J)(G),G;C	104a,L;D	L,R;W$8,K,U;D	U,U;Aj$1,G,Y;A$-8543223759426509416,S;Aw	S,Y,Y;Aj$28,Y,Y;A$1000000000,S;MSUB	Y,G,S,G;A	Y,(J)(R);C	G,(J)(U);a4:C	L,80(F);D	L,G;A(J)(G),G;A	G,152a;AA	·_consts+1832(SB),(G,F);A(J)(G),G;A	G,144a;A	·_consts+1808(SB),G;C(J)(G),G;C	G,108a;W$8,K,K;D	K,K;C(J)(K),K;C(J)(F),G;W	G,K,E;A$10000,H;V H,gcasmdivs520;AJ$1,H;u gcasmdivs520;As H,E,E;B gcasmdivd520;gcasmdivs520:T(E,H),8a;O Hp338(SB);C 16a,E;gcasmdivd520:A	152a,K;A	144a,G;W	G,K,K;A$100000,G;Ag	K,G,K;C	108a,G;W	G,K,K;I	K,E,K;Q	a7;a5:O Hp16(SB);a6:Ah$0;Q	a6;a7:C	124a,H
A	m+0(FP),G
C	H,80(G);A	K,E
C E,r0+8(FP)
g(f)
a8:W$1,J,L;C	124a,G;A	E,J;A	L,E;a9:C	80(F),L;C	96(F),R;W	R,L,R;P$65536,R;Aq	ac;C	L,120a;C	E,96a;W$16,L,K;C	K,100a;C	K,80(F);A	·_consts+1808(SB),R;C(J)(R),J;AI$31,J,aa;A	F,E;A$26781864,H;A$28253600,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37733(SB);C 24a,E
A	m+0(FP),E
A	32(E),G;A	·_consts+1808(SB),F;C	c,(G)(F);A$999,H;Q	ao;aa:A	F,E;A$26781864,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn37733(SB);C 24a,E
A	m+0(FP),G
A	32(G),G;A	G,160a;C	120a,F;W$8,F,F;D	F,F;C(G)(F),F;A	·_consts+1840(SB),J;C(G)(J),G;W	G,F,E;A$10000,H;V H,gcasmdivs792;AJ$1,H;u gcasmdivs792;As H,E,E;B gcasmdivd792;gcasmdivs792:T(E,H),8a;O Hp338(SB);C 16a,E;gcasmdivd792:A	160a,E;ab:C	120a,G
A	m+0(FP),F
C	G,80(F);C	96a,J;P$1,J;k	a8;Q	ae;ac:O Hp16(SB);ad:Ah$0;Q	ad;ae:C	96(F),J;W	J,G,J;P$65536,J;Aq	ag;C	100a,K;C	K,80(F);A	·_consts+1808(SB),J;C(E)(J),J;AI$31,J,af;A	F,E;A$26781864,H;A$28253600,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37733(SB);C 24a,E
A	m+0(FP),E
A	32(E),G;A	·_consts+1808(SB),F;C	c,(G)(F);A$999,H;Q	am;af:A	F,E;A$26781864,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn37733(SB);C 24a,E
A	m+0(FP),G
A	32(G),G;A	G,160a;C	100a,F;D	F,F;A(G)(F),F;A	F,136a;AA	·_consts+1832(SB),(F,J);A(G)(F),F;A	F,128a;A	·_consts+1808(SB),F;C(G)(F),F;C	F,116a;C	120a,F;W$8,F,F;D	F,F;C(G)(F),F;C(G)(J),G;W	G,F,E;A$10000,H;V H,gcasmdivs1040;AJ$1,H;u gcasmdivs1040;As H,E,E;B gcasmdivd1040;gcasmdivs1040:T(E,H),8a;O Hp338(SB);C 16a,E;gcasmdivd1040:A	136a,G;A	128a,F;W	F,G,G;A$100000,F;Ag	F,G,G;C	116a,F;W	F,G,G;I	G,E,G;A	160a,E;Q	ai;ag:O Hp16(SB);ah:Ah$0;Q	ah;ai:A	E,160a;C	120a,K
A	m+0(FP),F
C	K,80(F);A	G,E;A$1000,H;V H,gcasmdivs1124;AJ$1,H;u gcasmdivs1124;As H,E,E;B gcasmdivd1124;gcasmdivs1124:T(E,H),8a;O Hp338(SB);C 16a,E;gcasmdivd1124:A	·_consts+1808(SB),K;A	160a,G;C	E,(G)(K)
A	m+0(FP),E
C	80(E),K;C	K,112a;W$16,K,F;C	F,80(E);A	·_consts+1816(SB),F;C(G)(F),H;W$8,K,G;A$1,K;A E,8a;C H,16a;A K,24a;C G,32a;O ·gcasmFwdFn37745(SB);C 40a,E
A	m+0(FP),K
A	32(K),G;V	E,aj;A	·_consts+304(SB),H;C	E,(G)(H);C	112a,H;Q	ak;aj:A	·_consts+1824(SB),H;C	c,(G)(H);C	112a,H;W$8,H,F;D	F,F;A(G)(F),F;A	·_consts+1832(SB),J;Aj$1,F,L;A$-8543223759426509416,R;Aw	R,L,L;Aj$28,L,L;A$1000000000,R;MSUB	L,F,R,F;A	L,(G)(J);A	·_consts+1840(SB),J;C	F,(G)(J);ak:C	H,80(K);A	c,K;Q	a7;al:W$1,H,H
A	m+0(FP),E
am:C	H,88a;A E,8a;O ·Fn37115(SB);C 16a,E;C	88a,H;P$1,H;k	al
A	m+0(FP),E
A E,8a;O ·Fn37115(SB);C 16a,E
A	m+0(FP),H
A	32(H),H;A	H,160a;A$1000,H;V H,gcasmdivs1384;AJ$1,H;u gcasmdivs1384;As H,E,E;B gcasmdivd1384;gcasmdivs1384:T(E,H),8a;O Hp338(SB);C 16a,E;gcasmdivd1384:A	·_consts+1808(SB),H;A	160a,K;C	E,(K)(H)
A	m+0(FP),E
A$26781864,H;A$28253600,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37733(SB);C 24a,E
A	m+0(FP),H
A	32(H),E;A	c,G;Q	ai;an:W$1,H,H
A	m+0(FP),E
ao:C	H,92a;A E,8a;O ·Fn37115(SB);C 16a,E;C	92a,H;P$1,H;k	an
A	m+0(FP),E
A E,8a;O ·Fn37115(SB);C 16a,E
A	m+0(FP),H
A	32(H),H;A	H,160a;A$1000,H;V H,gcasmdivs1496;AJ$1,H;u gcasmdivs1496;As H,E,E;B gcasmdivd1496;gcasmdivs1496:T(E,H),8a;O Hp338(SB);C 16a,E;gcasmdivd1496:A	·_consts+1808(SB),H;A	160a,K;C	E,(K)(H)
A	m+0(FP),E
A$26781864,H;A$28253600,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37733(SB);C 24a,E
A	m+0(FP),E
A	32(E),H;A	H,E;Q	ab

TEXT ·Fn37155(SB),$112-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
q(E),Af;V	H,a1;V	K,a1;V	F,a1;A	32(E),J;I$68,H,L;D	L,L;C(J)(L),R;V	R,a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
C	F,l3+20(FP)
A	L,96a;I$24,R,R;D	R,R;C(J)(R),R;I$216,H,U;D	U,U;C(J)(U),U;P	R,U;AR	a0;I$252,H,R;D	R,R;C(J)(R),R;M	R,a0;A E,8a;C H,16a;O ·gcasmFwdFn37156(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a2;M	E,a1;A	32(K),J;A	K,E
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
A	96a,L;a0:A$1,R;Q	a4;a1:A	c,E
C E,r0+24(FP)
g(f)
a2:A	c,E
C E,r0+24(FP)
g(f)
a3:A	32(E),J
C	l0+8(FP),H
C	l1+12(FP),K
C	l2+16(FP),G
C	l3+20(FP),F
A	96a,L;A	c,R;a4:C(J)(L),U;I$12,U,U;D	U,U;C(J)(U),U;M	U,a6;a5:I$252,H,U;D	U,U;C(J)(U),J;P$0,J;AF	EQ,J;ORN	R,J,J;AK$0,J,a1;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37157(SB)
A	m+0(FP),E
C	40(E),F;V	F,a3;Q	a2;a6:I$8,U,Y;D	Y,Y;C(J)(Y),Y;P$0,G;AF	NE,S;P$0,Y;AF	EQ,X;P	X,S;u	ak;I$4,U,S;D	S,S;C(J)(S),S;P	S,K;k	a7;A$1,S;Q	ac;a7:M	S,a8;A	c,S;Q	ac;a8:A	K,X;Q	aa;a9:I$1,S,S;I$1,K,K;aa:D	S,d;Z(J)(d),d;D	K,j;Z(J)(j),j;P	d,j;k	ab;M	d,a9;A	X,K;A$1,S;Q	ac;ab:A	X,K;A	c,S;ac:V	S,ak;P	Y,G;k	ad;A$1,Y;Q	aj;ad:M	Y,ae;A	c,Y;Q	aj;ae:M	G,af;A	c,Y;Q	aj;af:A	G,S;Q	ah;ag:I$1,Y,Y;I$1,G,G;ah:D	Y,X;Z(J)(X),X;D	G,d;Z(J)(d),d;P	X,d;k	ai;M	X,ag;A	S,G;A$1,Y;Q	aj;ai:A	S,G;A	c,Y;aj:M	Y,al;ak:D	U,U;C(J)(U),U;M	U,a6;Q	a5;al:I$12,U,G;D	G,G;C(J)(G),G;V	G,an;I$4,G,L;D	L,L;C(J)(L),L;V	L,am;I$16,G,R;D	R,R;C(J)(R),R;D	F,U;Z(J)(U),U;A$15104,Y;AS	R,Y,Y;Ak$17,R,R;V	U,ap;I$1,F,S;Q	b3;am:A	c,E;Q	ao;an:A	c,E;ao:
C E,r0+24(FP)
g(f)
ap:D	G,U;C(J)(U),U;A$81,S;Ag	Y,S,S;I	Y<<3,Y,Y;I	R,Y,R;W$1,L,L;Ak$25,R,R;I	R<<2,R,R;I	R,S,R;Ak$25,R,R;I	R<<2,R,R;AS	R,S,Y;Ak$18,R,S;I	Y,S,Y;AS	R,Y,R;Ak$6,Y,S;I	R,S,R;AS	Y,R,Y;Ak$27,R,S;I	Y,S,Y;AS	R,Y,R;Ak$8,Y,Y;I	R,Y,R;s	R,L,Y;AY$2,Y,S;I	S<<2,S,S;I	U,S,S;D	S,X;C(J)(X),X;V	X,aq;C	G,76a;C	U,92a;C	R,88a;C	L,72a;C	Y,84a;A	c,H;Q	as;aq:A	c,E;Q	ao;ar:A	d,X;A	j,H;as:AL$-2147483648,R,d;P	d,X;k	aw;C	S,80a;C	H,68a;I$4,S,X;D	X,X;I$12,G,d;D	d,d;C(J)(X),X;C(J)(d),d;V	d,at;P	X,F;k	at;I$8,S,d;D	d,d;C(J)(d),d;M	d,at;I$12,S,d;D	d,d;C(J)(d),d;V	d,b0;at:A	X,H;A	F,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;V	E,au;A	G,E;C	68a,H;C	76a,G;C	72a,L;C	88a,R;C	92a,U;C	84a,Y;C	80a,S;A	F,J
C	l3+20(FP),F
Q	aw;au:C	80a,J;I$8,J,L;D	L,L;C(F)(L),L;V	L,av;A	G,E;C	68a,H;C	76a,G;C	72a,L;C	88a,R;C	92a,U;C	84a,Y;A	J,S;A	F,J
C	l3+20(FP),F
Q	aw;av:I$12,J,L;D	L,L;C(F)(L),L;V	L,b1;A	G,E;C	68a,H;C	76a,G;C	72a,L;C	88a,R;C	92a,U;C	84a,Y;A	J,S;A	F,J
C	l3+20(FP),F
aw:I	H,Y,X;I$1,X,d;AN	L,d;u	ax;I$20,S,S;Q	ay;ax:A	U,S;ay:D	S,d;C(J)(d),d;V	d,az;I$1,H,j;W	d,X,X;I$1,X,X;s	L,X,X;P	j,X;AE	ar;A	c,E;Q	ao;az:A	c,E;Q	ao;b0:A	J,F;A	S,J;b1:I$16,J,H;D	H,H;C(F)(H),E;Q	ao;b2:I$1,S,S;A	Y,H;A	U,Y;A	H,U;b3:s$255,U,U;I	Y,U,U;I	U<<3,U,U;I	R,U,R;D	S,Y;Z(J)(Y),Y;Ak$25,R,R;I	R<<2,R,R;M	Y,b2;A	U,Y;Q	ap

TEXT ·Fn37307(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	ag;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
W$32,G,G;C	G,80(E);P$2,K;AE	aa;P$1,K;u	a1;A	c,K;Q	a2;a1:A E,8a;C H,16a;O ·gcasmFwdFn16150(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,ab;A	32(K),G
C	l0+8(FP),H
I$8,H,F;D	F,F;C(G)(F),G;M	G,a9;A	E,K
A	m+0(FP),E
a2:C	K,68a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37336(SB);t 24a,F0
A	m+0(FP),E
C	40(E),K;M	K,ab;Al	F0,F0;u	a3;A	c,G;Q	a7;a3:u	a4;A	c,G;Q	a7;a4:t	·gcf64_c1e0000000000000(SB),F1;Al	F1,F0;AQ	a5;A$-2147483648,G;Q	a7;a5:t	·gcf64_41e0000000000000(SB),F1;Al	F0,F1;AQ	a6;A$2147483647,G;Q	a7;a6:FCVTZSDW	F0,G;a7:C	68a,H;V	H,a8;A	32(E),F;A	·_consts+1848(SB),J;C(F)(J),F;AA	56(E),(J,L);y	L,F;AE	af;I	F<<4,J,F;AA(F),(F,z);A	Ty8(SB),J;y	J,F;k	ae;t	F0,72a;C	G,64a;A(z),K;O(K)
A	m+0(FP),E
C	40(E),K;M	K,ab;C	64a,G;t	72a,F0;a8:t$(1.0),F1;Al	F0,F1;w	LS,G,c,K;t$(7.0),F1;Al	F1,F0;w	LS,K,c,K;AY$2,K,K;A$26754128,G;I	G,K,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,ab;A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn16176(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,ab
C	l0+8(FP),H
A	E,G;A	K,E;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn16145(SB)
A	m+0(FP),G
C	40(G),F;M	F,ab;Q	ad;a9:A	F,80a;A	K,E;A$11,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn16139(SB)
A	m+0(FP),G
C	40(G),F;M	F,ab;A	32(G),E;A	80a,H;A$11,K;C	K,(E)(H);Q	ad;aa:A$12,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn16139(SB)
A	m+0(FP),G
C	40(G),F;V	F,ac;ab:
g(f)
ac:
C	l0+8(FP),E
V	E,ad;A	32(G),H;I$8,E,E;D	E,E;A$12,K;C	K,(H)(E);ad:C	80(G),E;I$32,E,E;C	E,80(G)
g(f)
ae:A	F,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:Q	ag

TEXT ·Fn37311(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;AW	a0;O Hp16(SB);Q	ag;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
W$32,G,G;C	G,80(E);P$2,K;AE	aa;P$1,K;u	a1;A	c,K;Q	a2;a1:A E,8a;C H,16a;O ·gcasmFwdFn16150(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,ab;A	32(K),G
C	l0+8(FP),H
I$8,H,F;D	F,F;C(G)(F),G;M	G,a9;A	E,K
A	m+0(FP),E
a2:C	K,68a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37336(SB);t 24a,F0
A	m+0(FP),E
C	40(E),K;M	K,ab;Al	F0,F0;u	a3;A	c,G;Q	a7;a3:u	a4;A	c,G;Q	a7;a4:t	·gcf64_c1e0000000000000(SB),F1;Al	F1,F0;AQ	a5;A$-2147483648,G;Q	a7;a5:t	·gcf64_41e0000000000000(SB),F1;Al	F0,F1;AQ	a6;A$2147483647,G;Q	a7;a6:FCVTZSDW	F0,G;a7:C	68a,H;V	H,a8;A	32(E),F;A	·_consts+1848(SB),J;C(F)(J),F;AA	56(E),(J,L);y	L,F;AE	af;I	F<<4,J,F;AA(F),(F,z);A	Ty8(SB),J;y	J,F;k	ae;t	F0,72a;C	G,64a;A(z),K;O(K)
A	m+0(FP),E
C	40(E),K;M	K,ab;C	64a,G;t	72a,F0;a8:t$(1.0),F1;Al	F0,F1;w	LS,G,c,K;t$(7.0),F1;Al	F1,F0;w	LS,K,c,K;I	K,K,K;I	K<<2,K,K;A$26754256,G;I	G,K,H;A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,ab;A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn16176(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,ab
C	l0+8(FP),H
A	E,G;A	K,E;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn16145(SB)
A	m+0(FP),G
C	40(G),F;M	F,ab;Q	ad;a9:A	F,80a;A	K,E;A$11,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn16139(SB)
A	m+0(FP),G
C	40(G),F;M	F,ab;A	32(G),E;A	80a,H;A$11,K;C	K,(E)(H);Q	ad;aa:A$12,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn16139(SB)
A	m+0(FP),G
C	40(G),F;V	F,ac;ab:
g(f)
ac:
C	l0+8(FP),E
V	E,ad;A	32(G),H;I$8,E,E;D	E,E;A$12,K;C	K,(H)(E);ad:C	80(G),E;I$32,E,E;C	E,80(G)
g(f)
ae:A	F,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);af:O	Tbnd(SB);ag:Q	ag

TEXT ·Fn37361(SB),$128-32
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A l2+16(FP),G
A	32(E),F;D	H,J;Z(F)(J),L;P$1,L;k	a1;I$8,H,L;D	L,L;A(F)(L),R;I$16,H,U;D	U,U;A(F)(U),Y;W	Y,R,R;y	R,G;w	HI,R,G,R;CBZ	R,a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
A	F,112a;A	J,104a;A	L,96a;A	U,88a;A	R,80a;A	c,G;Q	a4;a0:A	c,E;Q	a2;a1:A	c,E;a2:
A E,r0+24(FP)
g(f)
a3:A	Y,G;a4:W	G,R,Y;Z(F)(J),S;A$4294967295,X;y	X,Y;A$4294967295,X;w	HS,X,Y,Y;P$1,S;k	a6;A(F)(U),S;I	S,Y,d;y	d,S;AQ	a6;A(F)(L),j;y	d,j;AT	a6;I$4,H,j;D	j,j;C(F)(j),j;M	j,a5;A	c,S;Q	a7;a5:A	d,(F)(U);I	S,j,S;Q	a7;a6:q	c,(F)(J);A	c,S;a7:V	Y,a8;A	G,72a;A	Y,64a;I	K,G,H;A	S,K;A	Y,G;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	l1+12(FP),K
A	72a,G;A	112a,F;A	104a,J;A	96a,L;A	80a,R;A	88a,U;A	64a,Y;A$4294967295,X;a8:I	G,Y,Y;y	Y,R;AQ	a3;A	Y,E;Q	a2

TEXT ·Fn37441(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
q(E),Af;A$112,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;M	E,a1
C	l0+8(FP),E
V	E,a0
A	m+0(FP),H
A	32(H),H;I$4,E,K;D	K,K;C	c,(H)(K);D	E,K;A$14,G;C	G,(H)(K);a0:A	c,E
C E,r0+16(FP)
g(f)
a1:C	E,68a
A	m+0(FP),E
A$24,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;M	E,a2
C	l0+8(FP),H
V	H,a3;I$4,H,F;D	F,F;C	c,(G)(F);D	H,F;A$14,J;C	J,(G)(F);Q	a3;a2:I$16,E,F;D	F,F;C	c,(G)(F);I$8,E,F;D	F,F;A	c,(G)(F);D	E,F;C	c,(G)(F);a3:C	68a,H;I$92,H,F;D	F,F;C	E,(G)(F);M	E,a4;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);A	c,E
C E,r0+16(FP)
g(f)
a4:D	H,K;A	c,(G)(K);I$8,H,K;I$16,H,F;D	F,F;C	c,(G)(F);D	K,K;A	c,(G)(K);I$104,H,K;D	K,K;A	c,(G)(K);I$96,H,K;D	K,K;C	c,(G)(K);I$20,H,K;D	K,K;A	c,(G)(K);I$28,H,K;D	K,K;A	c,(G)(K);I$33,H,K;D	K,K;A	c,(G)(K);I$48,H,K;D	K,K;A	c,(G)(K);I$56,H,K;D	K,K;A	c,(G)(K);I$64,H,K;D	K,K;C	c,(G)(K);I$72,H,K;D	K,K;A	c,(G)(K);I$80,H,K;D	K,K;A	c,(G)(K);I$88,H,K;D	K,K;C	c,(G)(K);A	H,E
C E,r0+16(FP)
g(f)

TEXT ·Fn37446(SB),$64-28
N
A m+0(FP),E
C l0+8(FP),H
t l1+16(FP),F0
q(E),Af;M	H,a0;A	c,E;Q	a8;a0:
A	E,m+0(FP)
A	32(E),G;I$4,H,F;D	F,F;C(G)(F),F;V	F,a4;I$32,H,J;D	J,J;t(G)(J),F1;Al$(0.0),F0;AH	a1;t	c,F0;a1:t$(1.0),F2;Al	F2,F0;BMI	a2;t$(1.0),F0;a2:I$56,H,J;D	J,J;t(G)(J),F3;I$48,H,J;D	J,J;t(G)(J),F4;I$40,H,J;D	J,J;t(G)(J),F5;FSUBD	F4,F3,F3;FMULD	F3,F0,F3;AZ	F4,F3,F0;FSUBD	F5,F0,F3;Al	F3,F1;BMI	a3;Al	F2,F5;BPL	a4;Al	F2,F0;k	a4;a3:D	H,L;I$12,H,R;D	R,R;AA	56(E),(U,Y);C(G)(L),L;C(G)(R),K;y	Y,F;AE	ac;I	F<<4,U,G;AA(G),(G,z);A	Ty15(SB),F;y	F,G;k	ab
C	H,l0+8(FP)
t	F0,40a;A	J,48a;A(z),G;A	L,H;O(G)
A	m+0(FP),E
C	40(E),G;M	G,a5;A	32(E),G;A	48a,F;t	40a,F0;t	F0,(G)(F)
C	l0+8(FP),H
a4:I$16,H,F;D	F,F;C(G)(F),F;V	F,a7;D	H,J;I$24,H,L;D	L,L;AA	56(E),(R,U);C(G)(J),H;C(G)(L),K;y	U,F;AE	aa;I	F<<4,R,G;AA(G),(G,z);A	Ty0(SB),F;y	F,G;k	a9;A(z),G;O(G)
A	m+0(FP),G
C	40(G),G;V	G,a6;a5:A	c,E
C E,r0+24(FP)
g(f)
a6:V	E,a7;A$-1,E;Q	a8;a7:A	c,E;a8:
C E,r0+24(FP)
g(f)
a9:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);Ah$0

TEXT ·Fn3753(SB),$64-24
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),K;D	H,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn3761(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a2;V	E,a1;A	32(K),H;D	E,K
C	l3+20(FP),G
C	G,(H)(K);I$20,E,K;D	K,K
C	l2+16(FP),G
C	G,(H)(K)
C	l0+8(FP),K
I$8,K,K;D	K,K;C(H)(K),F;I$1,F,F;C	F,(H)(K)
C	l1+12(FP),K
D	K,K;C(H)(K),F;V	F,a0;I$20,F,K;D	K,K;C(H)(K),K;P	K,G;k	a6;Q	a3;a0:C	E,(H)(K);a1:
g(f)
a2:
g(f)
a3:I$12,F,K;D	K,K;C(H)(K),G;V	G,a4;I$12,E,J;D	J,J;C	G,(H)(J);a4:C	E,(H)(K);I$16,F,K;D	K,K;C(H)(K),K;I$16,E,E;D	E,E;C	K,(H)(E)
g(f)
a5:A	J,F;a6:P	K,G;Ad	a7;I$4,F,K;D	K,K;C(H)(K),J;M	J,a8;Q	a9;a7:I$8,F,K;D	K,K;C(H)(K),J;V	J,ab;a8:I$20,J,K;D	K,K;C(H)(K),K;P	K,G;k	a5;Q	aa;a9:I$16,E,G;D	G,G;C	F,(H)(G);C	E,(H)(K)
g(f)
aa:A	J,F;Q	a3;ab:I$16,E,G;D	G,G;C	F,(H)(G);C	E,(H)(K)
g(f)

TEXT ·Fn37551(SB),$48-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;I$40,H,J;D	J,J;C(F)(J),F;AA	56(E),(J,L);y	L,F;AE	a5;I	F<<4,J,F;AA(F),(F,z);A	Ty0(SB),J;y	J,F;k	a4
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
A(z),F;A	G,K;O(F)
A	m+0(FP),G
C	40(G),F;M	F,a1;A	32(G),H;V	E,a0
C	l2+16(FP),K
I	E<<3,K,K;W$8,K,G;D	G,G;C(H)(G),G
C	l0+8(FP),F
I$72,F,J;D	J,J;C(H)(J),J;P	G,J;k	a2;I$32,F,J;D	J,J;C(H)(J),J;I$20,F,L;D	L,L;C(H)(L),L;W	L,J,J;I$1,J,R;I$76,F,U;D	U,U;C(H)(U),U;P	R,U;CSINC	LS,U,J,J;P	G,J;Ad	a2;D	F,R;W$4,K,K;D	K,K;C(H)(R),R;C(H)(K),K;Q	a3;a0:
C	l0+8(FP),F
A	c,G;Q	a2;a1:A	c,E
C E,r0+24(FP)
g(f)
a2:
C	l1+12(FP),K
D	K,K;C	E,(H)(K);I$24,F,K;D	K,K;C(H)(K),F;I$1,F,F;C	F,(H)(K);A	G,E
C E,r0+24(FP)
g(f)
a3:I	L,R,U;I	G,U,U;W$1,U,U;D	U,U;Z(H)(U),U;W	K,L,Y;I	R,Y,Y;I	G,Y,Y;W$2,Y,Y;D	Y,Y;Z(H)(Y),Y;P	U,Y;k	a2;I$1,G,G;P	G,J;k	a3;A	J,G;Q	a2;a4:A	F,E;A	J,H;A	Ty3(SB),K;O	Tsig(SB);a5:O	Tbnd(SB);Ah$0

TEXT ·Fn37775(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),L;C	L,92a;W$16,L,R;C	R,80(E);W$4,L,K;A$28254700,G;A$28254704,F;A$1,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn14097(SB);C 40a,E
A	m+0(FP),L
A	32(L),R;AJ$1,E;k	a0;A$-1,E;Q	a5;a0:C	E,100a;A	·_consts+896(SB),G;C(R)(G),K;C	K,96a;A	E,H;A	L,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn37760(SB);C 24a,E;M	E,a1
A	m+0(FP),L
A	c,E;Q	a6;a1:
A	m+0(FP),G
A	32(G),F;A	·_consts+304(SB),J;C(F)(J),F;P$44,F;u	a3;W$45,F,J;P$17,J;AQ	a2;A	G,L;Q	a6;a2:P$63,F;u	a3;P$31,F;u	a3;P$2,F;u	a3;A	G,L;Q	a6;a3:A	G,E;C	100a,H;C	96a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37761(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;A	·_consts+304(SB),J;C(F)(J),J;P$54,J;u	a4;A	G,L;Q	a6;a4:A	G,L;A	F,R;a5:A$44,H;C	H,28254668(R);a6:C	92a,H;C	H,80(L)
C E,r0+16(FP)
g(f)

TEXT ·Fn37953(SB),$112-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;A	·_consts+304(SB),F;A	·_consts+408(SB),J;C(G)(F),F;C(G)(J),L;M	L,a0;A$28255024,L;C	L,(G)(J);a0:
C	H,l0+8(FP)
P$76,F;Ad	a1;A	c,F;a1:
A	E,m+0(FP)
A	·_consts+416(SB),J;I	F<<1,J,F;D	F,F;AB(G)(F),F;I$20,L,J;D	J,J;C(G)(J),K;A$26781896,G;I	G,F,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn37851(SB);C 24a,E;C	E,76a
A	m+0(FP),G
A	32(G),F;A	·_consts+1856(SB),J;C(F)(J),J;AK$31,J,a6;A	·_consts+1864(SB),L;C(F)(L),L;A$28255056,R;P	R,L;u	a2;C	J,96a;A	G,E;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),E
A	32(E),F;C	76a,E
A	m+0(FP),G
C	96a,J;a2:A	·_consts+1872(SB),L;C(F)(L),L;s$-1073741825,J,J;P	J,L;u	a5;A	·_consts+1856(SB),J;C(F)(J),R;P$0,R;w	NE,R,L,U;C	U,(F)(J);V	R,a4;A	·_consts+1856(SB),J;AL$1073741824,L,L;C(F)(J),R;P$0,R;w	NE,R,L,U;C	U,(F)(J);V	R,a3;C	L,72a;Q	ad;a3:A$1,H;Q	ac;a4:A$1,H;Q	ac;a5:A	c,H;Q	ac;a6:A$1,H;a7:C	H,100a;AA	·_consts+1880(SB),(K,J);C(F)(K),K;C	K,88a;C(F)(J),J;C	J,84a
C	l0+8(FP),L
V	L,a8;D	L,R;Z(F)(R),F;V	F,a8;A	G,E;A	L,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
C	l0+8(FP),H
A	E,K;A$1,G;A$27963088,F
A	m+0(FP),E
A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn37951(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;M	K,a9;A$58,H;A$27963088,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37942(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;M	G,a9;A$32,H;A$27963088,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37942(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;M	G,a9;C	76a,E
A	m+0(FP),G
a8:A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	76a,H;A	E,K;A$1,G;A$27963088,F
A	m+0(FP),E
A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn37951(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;M	K,a9;A$10,H;A$27963088,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37942(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,aa;a9:
g(f)
aa:A	32(G),E;A	·_consts+1888(SB),H;C	84a,K;C	K,(E)(H);A	·_consts+1880(SB),H;C	88a,K;C	K,(E)(H);C	100a,H;M	H,ab;A	·_consts+1856(SB),H;C	c,(E)(H);ab:
g(f)
ac:P$0,H;AF	EQ,H;Q	a7;ad:AK$30,R,ae;AL$1073741824,R,J;A	·_consts+1856(SB),U;C(F)(U),Y;P	Y,R;w	EQ,J,Y,R;C	R,(F)(U);k	aj;Q	af;ae:A	R,J;af:C	80(G),R;W$16,R,U;C	U,80(G);A$-100,H;Q	ah;ag:I$4,H,H;ah:A	·_consts+1856(SB),U;C(F)(U),U;P	U,J;k	ai;W$4,R,U;D	U,U;C	c,(F)(U);A	·_consts+1856(SB),Y;C(F)(Y),Y;P	Y,J;k	ai;C	c,(F)(U);A	·_consts+1856(SB),Y;C(F)(Y),Y;P	Y,J;k	ai;C	c,(F)(U);A	·_consts+1856(SB),Y;C(F)(Y),Y;P	Y,J;k	ai;C	c,(F)(U);AJ$4,H;k	ag;A	·_consts+1856(SB),U;C(F)(U),U;P	U,J;k	ai;C	R,92a;C	J,80a;Q	al;ai:C	R,80(G);aj:A	·_consts+1856(SB),J;C(F)(J),R;P$0,R;w	NE,R,L,U;C	U,(F)(J);M	R,ad;A$1,H;Q	ac;ak:A	E,G;A	K,J;al:A	G,E;A$27963156,H;A	J,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn38010(SB);C 32a,E
A	m+0(FP),E
A	32(E),F;A	·_consts+1856(SB),J;C(F)(J),J;C	80a,K;P	J,K;u	ak;C	76a,E
A	m+0(FP),G
C	72a,L;C	92a,R;Q	ai

TEXT ·Fn37992(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;W$32,F,J;C	J,80(E);D	K,L;Z(G)(L),L;A	L,R;V	R,a0;I$1,K,U;D	U,U;Z(G)(U),U;V	U,a0;W$8,F,L;D	L,L;A	c,(G)(L);W$16,F,L;D	L,L;A	c,(G)(L);W$24,F,L;D	L,L;A	c,(G)(L);D	J,J;A	c,(G)(J);I$1,K,K;Q	ag;a0:q	L,K;s$255,K,K;V	K,a8;AN$3,H;k	a1;A	H,J;Q	a5;a1:D	H,J;Z(G)(J),J;V	J,a7;P	K,J;u	a6;I$1,H,J;AN$3,J;k	a2;A	J,L;A	H,J;A	L,H;Q	a5;a2:D	J,L;Z(G)(L),L;V	L,aa;P	K,L;u	aa;I$2,H,J;AN$3,J;k	a3;A	J,L;A	H,J;A	L,H;Q	a5;a3:D	J,L;Z(G)(L),L;V	L,aa;P	K,L;u	aa;I$3,H,J;AN$3,J;k	a4;A	J,L;A	H,J;A	L,H;Q	a5;a4:D	J,L;Z(G)(L),L;V	L,aa;P	K,L;u	aa;I$4,H,J;A	J,L;A	H,J;A	L,H;a5:D	H,L;C(G)(L),L;A$16843008,R;W	L,R,U;AL	L,U,U;A$-2139062144,Y;s	Y,U,U;A$2139062144,S;AJ	S,U;k	ac;Q	ab;a6:A	H,K;Q	a9;a7:A	H,K;Q	a9;a8:
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
C	l0+8(FP),K
I	K,E,H
A	m+0(FP),E
C	68a,F;a9:C	F,80(E);W	K,H,E
C E,r0+16(FP)
g(f)
aa:A	H,K;A	J,H;Q	a9;ab:A$16843009,U;Ag	U,K,X;AS	X,L,L;W	L,R,X;AL	L,X,L;s	Y,L,L;AJ	S,L;k	ac;I$4,H,H;D	H,L;C(G)(L),L;W	L,R,X;AL	L,X,X;s	Y,X,X;AJ	S,X;u	ab;ac:W$1,H,H;ad:I$1,H,H;D	H,L;Z(G)(L),L;V	L,ae;P	K,L;k	ad;A	H,K;A	J,H;A	K,J;Q	aa;ae:A	H,K;A	J,H;A	K,J;Q	aa;af:I$1,K,K;A	J,R;ag:AD$3,R,$29,J;s$28,J,J;I	F,J,J;W$32,J,J;D	J,J;C(G)(J),L;C	R,R;s$31,R,R;A$1,U;AY	R,U,R;C	R,R;AL	R,L,L;C	L,(G)(J);D	K,J;Z(G)(J),J;M	J,af;D	H,K;Z(G)(K),K;V	K,ah;A	H,J;Q	ai;ah:A	H,K;Q	a9;ai:AD$3,K,$29,L;s$28,L,L;I	F,L,L;W$32,L,L;D	L,L;C(G)(L),L;D	L,L;C	K,K;s$31,K,K;Aj	K,L,K;AK$0,K,aj;I$1,H,H;D	H,K;Z(G)(K),K;M	K,ai;A	J,K;Q	a9;aj:A	J,K;Q	a9

TEXT ·Fn4095(SB),$16-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
A	32(E),H;D	K,K;C(H)(K),J;I$2,J,L;P	L,G;AE	a0;A$254,E;Q	a4;a0:A$65535,L;P	L,F;AQ	a1;I$1,J,G;C	G,(H)(K);D	J,G;q	F,(H)(G);AD$8,F,$24,G;A$2,E;Q	a3;a1:I$4,J,L;P	L,G;AE	a2;A$254,E;Q	a4;a2:I$1,J,L;C	L,(H)(K);W$65536,F,L;AD$10,L,$22,R;D	J,J;q	R,(H)(J);C(H)(K),J;I$1,J,R;C	R,(H)(K);AD$18,L,$14,L;A$216,R;AL	L,R,L;D	J,J;q	L,(H)(J);C(H)(K),J;I$1,J,L;C	L,(H)(K);D	J,J;q	F,(H)(J);AD$8,F,$2,F;A$220,J;AL	F,J,G;A$4,E;a3:C(H)(K),F;I$1,F,J;C	J,(H)(K);D	F,K;q	G,(H)(K);a4:q	E,E
C E,r0+24(FP)
g(f)

TEXT ·Fn4395(SB),$112-8
N
A m+0(FP),E
A	32(E),F;A	·_consts+96(SB),J;C(F)(J),J;V	J,a0;A	·_consts+104(SB),J;C(F)(J),H;M	H,a2;a0:AA	·_consts+128(SB),(J,L);C(F)(L),H;C	H,88a;C(F)(J),F;C	F,72a;A$4,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11465(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a5;A	32(F),K;C	88a,H;V	H,a1;C	72a,G;A	H,J;A	c,L;Q	a9;a1:A	c,L;Q	a4;a2:C	H,92a;A$4,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11465(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a5;A	32(F),J;C	92a,L;AY$2,L,G;M	G,a3;A	J,K;Q	a4;a3:C	E,76a;A	J,96a;A	·_consts+96(SB),L;C(J)(L),K;A	E,H;A	F,E;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),F
A	96a,K;C	92a,L;C	76a,E;a4:A	·_consts+112(SB),G;C(K)(G),H;V	H,a7;C	E,80a;C	L,84a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;V	G,a6;a5:
g(f)
a6:A	32(K),K;C	80a,E;C	84a,L;a7:A	·_consts+120(SB),H;C	L,(K)(H);A	·_consts+112(SB),H;C	E,(K)(H)
g(f)
a8:W$1,H,H;I$4,L,L;a9:I	L,G,R;D	R,R;A	·_consts+144(SB),U;C(K)(R),R;C(K)(U),U;M	U,aa;A	c,U;Q	ad;aa:A$27819700,Y;Q	ac;ab:I$4,Y,Y;ac:D	U,S;C(K)(S),S;P	R,S;u	ad;D	Y,U;C(K)(U),U;M	U,ab;A	c,U;ad:I	E,L,R;D	R,R;C	U,(K)(R);P$1,H;k	a8;A	J,L;Q	a4

TEXT ·Fn4494(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,92a;W$32,J,L;C	L,80(E);A	·_consts+152(SB),L;C	c,(F)(L);W$8,J,L;D	L,L;C	c,(F)(L);W$4,J,L;D	L,L;q	c,(F)(L);W$24,J,L;D	L,L;A$9582293,R;C	R,(F)(L);A	·_consts+160(SB),L;C(F)(L),L;W$20,J,R;D	R,R;C	L,(F)(R);A	·_consts+168(SB),L;A(F)(L),L;W$16,J,J;D	J,J;A	L,(F)(J);A	·_consts+176(SB),J;C(F)(J),H;A	c,K;A	c,G;A E,8a;C H,16a;A K,24a;C G,32a;O ·gcasmFwdFn11225(SB);C 40a,E
A	m+0(FP),E
C	40(E),F;M	F,a0;A	32(E),G;A	·_consts+176(SB),F;C(G)(F),H;A$-1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11229(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a0;C	E,100a;C	92a,F;W$24,F,H;I$20,E,F;P$0,E;w	NE,F,c,F;A	G,E
C	l1+12(FP),K
A	F,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn4493(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a0;A	32(F),K;C	100a,H;V	H,a2;I$4,H,G;D	G,G;Z(K)(G),G;AK$6,G,a2;D	H,G;C(K)(G),J;W$1,J,L;C	L,(K)(G);P$1,J;k	a2;C	E,96a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;V	G,a1;a0:
g(f)
a1:A	32(K),E;A	K,F;A	E,K;C	96a,E;a2:A	·_consts+184(SB),H;C	E,(K)(H);V	E,a3;A	·_consts+152(SB),H;C	E,(K)(H);a3:C	92a,E;C	E,80(F)
g(f)

TEXT ·Fn4519(SB),$80-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,68a;W$16,J,G;C	G,80(E);I$28,H,L;D	L,L;C(F)(L),H;D	G,L;W$8,J,J;C	J,(F)(L);A$8805266,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;AJ$1,E;k	a0;C	68a,U;Q	a8;a0:A	32(F),J;A	·_consts+192(SB),L;C(J)(L),L;I$80,L,R;D	R,R;C	68a,U;W$8,U,Y;D	Y,Y;Z(J)(R),R;A(J)(Y),S;AI$63,S,a1;s$255,R,R;P$6,R;k	a3;I$72,L,R;D	R,R;C(J)(R),R;I$16,R,R;D	R,R;D(J)(R),R;I	R,S,R;A	R,(J)(Y);AK$63,R,a3;Q	a2;a1:s$255,R,R;P$6,R;k	a6;A	S,R;a2:I$72,L,Y;D	Y,Y;C(J)(Y),Y;I$16,Y,Y;D	Y,Y;C(J)(Y),Y;P	Y,R;Ad	a7;a3:A	F,E;A$1,H;A$8961243,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),F
C	40(F),J;V	J,a5;a4:
g(f)
a5:C	68a,U;Q	a8;a6:A	S,R;a7:I$92,L,E;D	E,E;C	R,(J)(E)
C	l1+12(FP),E
I$8,E,E;D	E,E;A$3,H;C	H,(J)(E);a8:C	U,80(F)
g(f)

TEXT ·Fn4691(SB),$16-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),J;D	H,H;C(J)(H),L;D	K,K;C(J)(K),R;P$0,F;AF	NE,U;s$-2,R,Y;I	L,Y,S;V	Y,a1;V	F,a0;I	F<<2,G,F;A	L,E;A	G,U;Q	a4;a0:A	L,E;A	G,F;Q	a2;a1:A	L,E;A	G,F;a2:P	S,L;k	a3;AI$0,R,a3;V	U,a3;D	G,U;A$-1,Y;C	Y,(J)(U);I$4,G,G;I$1,S,L;a3:C	L,(J)(H);I	R,E,H;W	L,H,H;C	H,(J)(K);W	F,G,H;At$2,H,$30,E
C E,r0+32(FP)
g(f)
a4:D	L,Y;AB(J)(Y),Y;D	G,X;C	Y,(J)(X);I$4,G,G;I$2,L,L;P	G,F;AF	HI,Y;P	S,L;AE	a5;P	G,F;AQ	a4;A	U,F;A	Y,U;Q	a2;a5:A	U,F;A	Y,U;Q	a2

TEXT ·Fn4698(SB),$16-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
A	32(E),L;D	J,J;C(L)(J),R;P$1,R;k	a2;D	H,H;C(L)(H),J;D	K,K;C(L)(K),R;P$1,F;AF	HI,U;s$-2,R,Y;I	Y,J,S;V	Y,a1;P$2,F;AT	a0;I	F<<2,G,F;W$4,F,F;A	J,E;A	G,U;Q	b8;a0:A	J,E;A	G,F;Q	b6;a1:A	J,E;A	G,F;Q	b6;a2:P$2,R;k	a5;D	H,H;C(L)(H),J;D	K,K;C(L)(K),R;P$1,F;AF	HI,U;s$-2,R,Y;I	Y,J,S;V	Y,a4;P$2,F;AT	a3;I	F<<2,G,F;W$4,F,F;A	J,E;A	G,U;Q	ay;a3:A	J,E;A	G,F;Q	aw;a4:A	J,E;A	G,F;Q	aw;a5:D	K,K;C(L)(K),R;P$2,R;AT	a9;D	H,U;C(L)(U),Y;D	Y,S;AB(L)(S),S;AD$8,S,$24,X;AL	S<<8,X,S;s$65535,S,S;I$2,Y,Y;A$65534,X;P	X,S;k	a8;C	Y,(L)(U);A$2,H;C	H,(L)(J);W$2,R,H;C	H,(L)(K);C(L)(U),J;P$1,F;AF	HI,Y;s$-2,H,S;I	J,S,X;V	S,a7;P$2,F;AT	a6;I	F<<2,G,F;W$4,F,F;A	J,E;A	G,Y;Q	ao;a6:A	J,E;A	G,F;Q	am;a7:A	J,E;A	G,F;Q	am;a8:A$65279,X;P	X,S;k	a9;C	Y,(L)(U);W$2,R,R;C	R,(L)(K);a9:A$1,R;C	R,(L)(J);D	H,H;C(L)(H),J;C(L)(K),R;P$1,F;AF	HI,U;s$-2,R,Y;I	Y,J,S;V	Y,ab;P$2,F;AT	aa;I	F<<2,G,F;W$4,F,F;A	J,E;A	G,U;Q	ae;aa:A	J,E;A	G,F;Q	ac;ab:A	J,E;A	G,F;ac:P	S,J;k	ad;AI$0,R,ad;V	U,ad;D	G,U;A$-1,Y;C	Y,(L)(U);I$1,S,J;I$4,G,G;ad:C	J,(L)(H);I	E,R,H;W	J,H,H;C	H,(L)(K);W	F,G,H;At$2,H,$30,E
C E,r0+32(FP)
g(f)
ae:I$1,J,Y;D	Y,Y;Z(L)(Y),Y;D	J,X;Z(L)(X),X;A	X,d;s$252,X,X;I$2,J,j;AL	d<<8,Y,Y;P$216,X;k	ag;P	S,j;AE	ah;I$3,J,X;D	X,X;Z(L)(X),X;I$2,J,d;D	d,d;Z(L)(d),d;A	d,n;s$252,d,d;AL	n<<8,X,X;P$216,d;u	ah;I$4,J,J;P$220,d;k	af;D	G,d;Ar$10,Y,$10,Y;s$1023,X,X;AL	Y,X,Y;I$65536,Y,Y;C	Y,(L)(d);I$4,G,G;Q	ak;af:I$4,G,Y;D	Y,Y;C	X,(L)(Y);D	G,Y;A$-1,X;C	X,(L)(Y);I$8,G,G;Q	ak;ag:P$220,X;k	ai;ah:D	G,J;A$-1,Y;C	Y,(L)(J);Q	aj;ai:D	G,J;C	Y,(L)(J);A$-1,Y;aj:I$4,G,G;A	j,J;ak:P	F,G;AF	LO,Y;P	S,J;AE	al;P	F,G;AT	ae;A	U,F;A	Y,U;Q	ac;al:A	U,F;A	Y,U;Q	ac;am:P	X,J;k	an;AI$0,H,an;V	Y,an;D	G,H;A$-1,Y;C	Y,(L)(H);I$1,X,J;I$4,G,G;an:C	J,(L)(U);I	R,E,H;W	J,H,H;W$2,H,H;C	H,(L)(K);W	F,G,H;At$2,H,$30,E
C E,r0+32(FP)
g(f)
ao:D	J,S;Z(L)(S),S;I$1,J,d;D	d,d;Z(L)(d),d;A	d,j;s$252,d,d;I$2,J,n;AL	j<<8,S,S;P$216,d;k	aq;P	X,n;AE	ar;I$2,J,d;D	d,d;Z(L)(d),d;I$3,J,j;D	j,j;Z(L)(j),j;A	j,l;s$252,j,j;AL	l<<8,d,d;P$216,j;u	ar;I$4,J,J;P$220,j;k	ap;D	G,j;Ar$10,S,$10,S;s$1023,d,d;AL	S,d,S;I$65536,S,S;C	S,(L)(j);I$4,G,G;Q	au;ap:I$4,G,S;D	S,S;C	d,(L)(S);D	G,S;A$-1,d;C	d,(L)(S);I$8,G,G;Q	au;aq:P$220,d;k	as;ar:D	G,J;A$-1,S;C	S,(L)(J);Q	at;as:D	G,J;C	S,(L)(J);A$-1,S;at:I$4,G,G;A	n,J;au:P	F,G;AF	LO,S;P	X,J;AE	av;P	F,G;AT	ao;A	Y,F;A	S,Y;Q	am;av:A	Y,F;A	S,Y;Q	am;aw:P	S,J;k	ax;AI$0,R,ax;V	U,ax;D	G,U;A$-1,Y;C	Y,(L)(U);I$1,S,J;I$4,G,G;ax:C	J,(L)(H);I	E,R,H;W	J,H,H;C	H,(L)(K);W	F,G,H;At$2,H,$30,E
C E,r0+32(FP)
g(f)
ay:D	J,Y;Z(L)(Y),Y;I$1,J,X;D	X,X;Z(L)(X),X;A	X,d;s$252,X,X;I$2,J,j;AL	d<<8,Y,Y;P$216,X;k	b0;P	S,j;AE	b1;I$2,J,X;D	X,X;Z(L)(X),X;I$3,J,d;D	d,d;Z(L)(d),d;A	d,n;s$252,d,d;AL	n<<8,X,X;P$216,d;u	b1;I$4,J,J;P$220,d;k	az;D	G,d;Ar$10,Y,$10,Y;s$1023,X,X;AL	Y,X,Y;I$65536,Y,Y;C	Y,(L)(d);I$4,G,G;Q	b4;az:I$4,G,Y;D	Y,Y;C	X,(L)(Y);D	G,Y;A$-1,X;C	X,(L)(Y);I$8,G,G;Q	b4;b0:P$220,X;k	b2;b1:D	G,J;A$-1,Y;C	Y,(L)(J);Q	b3;b2:D	G,J;C	Y,(L)(J);A$-1,Y;b3:I$4,G,G;A	j,J;b4:P	F,G;AF	LO,Y;P	S,J;AE	b5;P	F,G;AT	ay;A	U,F;A	Y,U;Q	aw;b5:A	U,F;A	Y,U;Q	aw;b6:P	S,J;k	b7;AI$0,R,b7;V	U,b7;D	G,U;A$-1,Y;C	Y,(L)(U);I$1,S,J;I$4,G,G;b7:C	J,(L)(H);I	E,R,H;W	J,H,H;C	H,(L)(K);W	F,G,H;At$2,H,$30,E
C E,r0+32(FP)
g(f)
b8:I$1,J,Y;D	Y,Y;Z(L)(Y),Y;D	J,X;Z(L)(X),X;A	X,d;s$252,X,X;I$2,J,j;AL	d<<8,Y,Y;P$216,X;k	ba;P	S,j;AE	bb;I$3,J,X;D	X,X;Z(L)(X),X;I$2,J,d;D	d,d;Z(L)(d),d;A	d,n;s$252,d,d;AL	n<<8,X,X;P$216,d;u	bb;I$4,J,J;P$220,d;k	b9;D	G,d;Ar$10,Y,$10,Y;s$1023,X,X;AL	Y,X,Y;I$65536,Y,Y;C	Y,(L)(d);I$4,G,G;Q	be;b9:I$4,G,Y;D	Y,Y;C	X,(L)(Y);D	G,Y;A$-1,X;C	X,(L)(Y);I$8,G,G;Q	be;ba:P$220,X;k	bc;bb:D	G,J;A$-1,Y;C	Y,(L)(J);Q	bd;bc:D	G,J;C	Y,(L)(J);A$-1,Y;bd:I$4,G,G;A	j,J;be:P	F,G;AF	LO,Y;P	S,J;AE	bf;P	F,G;AT	b8;A	U,F;A	Y,U;Q	b6;bf:A	U,F;A	Y,U;Q	b6

TEXT ·Fn4899(SB),$80-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;D	H,F;C(G)(F),F;V	F,a0
C	H,l0+8(FP)
C	K,l1+12(FP)
Q	a9;a0:I$8,H,K;D	K,K;C(G)(K),K;M	K,a3;a1:
g(f)
a2:A	32(E),G;A	H,K;a3:D	K,F;A(G)(F),F;y$0,F;AR	a4;C	K,48a;I	F<<4,K,G;I$1,F,F;Q	a7;a4:I$8,K,F;D	F,F;C(G)(F),G;C	G,48a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;C	48a,H;M	H,a2;Q	a1;a5:
g(f)
a6:C	40a,J;W$16,J,G;A	K,F;a7:C	G,40a;A	F,56a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	56a,K;W$1,K,K;y$1,K;AQ	a6;A	32(E),G;C	48a,K;Q	a4;a8:
C	l0+8(FP),H
C	52a,F;A	K,G
C	l1+12(FP),K
a9:V	K,ac;D	F,J;A(G)(J),J;y$0,J;AR	ac;C	F,52a;I	J<<4,F,G;I$1,J,J;Q	ab;aa:C	44a,F;W$16,F,G;A	K,J;ab:C	G,44a;A	J,64a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	64a,K;W$1,K,K;y$1,K;AQ	aa;A	32(E),G;C	52a,F;ac:I$8,F,K;D	K,K;C(G)(K),K;C	K,52a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K;C	52a,H;M	H,a8
C	l0+8(FP),H
A	K,G;Q	a0

TEXT ·Fn4929(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,64a;W$16,J,G;C	G,80(E);I$16,H,L;D	L,L;I$28,H,R;D	R,R;C(F)(R),H;D	G,R;W$4,J,J;C(F)(L),L;C	L,72a;C	J,(F)(R);A$9223099,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a2;AJ$1,E;u	a8;A	32(F),J;C	64a,L;W$4,L,R;D	R,R;C(J)(R),R;V	R,a6;C	R,80a;I$16,R,U;D	U,U;C	72a,Y;A$24688,S;W	S,Y,H;D	H,S;A	S,88a;C(J)(U),G;C	G,84a;C(J)(S),U;V	U,a0;I$16,U,X;D	X,X;C(J)(X),X;I	G,X,d;A$24684,j;W	j,Y,Y;D	Y,Y;C(J)(Y),Y;P	d,Y;AQ	a4;Q	a1;a0:A	G,d;a1:C	d,76a;A	F,E;A	d,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13743(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;V	F,a3;a2:
g(f)
a3:A	32(E),J;A	88a,F;C(J)(F),U;I$16,U,L;D	L,L;C(J)(L),X;C	84a,G;A	E,F;C	64a,L;C	80a,R;A	88a,S;C	76a,d;a4:V	G,a5;C	d,68a;A	J,96a;I	X,U,J;I$20,J,H;I$20,R,K;A	F,E;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB)
A	m+0(FP),F
A	96a,J;C	64a,L;A	88a,S;C	68a,d;a5:C(J)(S),E;I$16,E,E;D	E,E;C	d,(J)(E);A$3,E;Q	a7;a6:A$2,E;a7:
C	l1+12(FP),H
I$8,H,H;D	H,H;C	E,(J)(H);Q	a9;a8:C	64a,L;a9:C	L,80(F)
g(f)

TEXT ·Fn5036(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),F;M	F,a2
C	K,l1+12(FP)
A	·_consts+200(SB),F;C	80(E),J;C	J,72a;W$48,J,L;C	L,88a;C(G)(F),F;C	L,80(E);M	F,a0;W$40,J,R;D	R,R;A	c,(G)(R);W$40,J,F;A	c,G;Q	a1;a0:D	F,R;C(G)(R),G;a1:C	F,80a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13257(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;A	32(K),J
C	l1+12(FP),L
I$8,L,R;D	R,R;A$775,U;C	U,(J)(R);D	L,R;C	E,(J)(R);C	80a,R;D	R,U;C(J)(U),Y;V	Y,a4;A	U,96a;A	c,E;A	c,H;Q	a6;a2:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;M	H,a3
g(f)
a3:
g(f)
a4:C	72a,E;C	E,80(K)
g(f)
a5:C	84a,U;I$8,U,U;A	E,K;C	80a,R;A	U,E;A	L,H;a6:C	E,84a;C	H,76a;I	E,R,L;I$8,L,L;D	L,L;A(J)(L),L;C	88a,F;D	F,R;A	L,(J)(R);C	72a,J;W$32,J,H;C	H,92a;A	K,E;A$25,K;A$8442292,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11088(SB);C 32a,E
A	m+0(FP),E
C	40(E),J;M	J,a3;A	32(E),J;AA	·_consts+208(SB),(L,R);C	84a,U;I	U,L,L;D	L,L;C(J)(L),K;I	U,R,L;D	L,L;C(J)(L),G
C	l1+12(FP),H
C	92a,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11555(SB)
A	m+0(FP),E
C	40(E),J;M	J,a3;A	32(E),J;C	76a,L;I$1,L,L;A	96a,R;C(J)(R),U;P	L,U;AQ	a5;A	E,K;Q	a4

TEXT ·Fn5056(SB),$80-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),J;C	J,64a;W$16,J,L;C	L,80(E);D	H,R;C(F)(R),R;V	R,a2;I$8,R,U;D	U,U;C(F)(U),U;P$1,U;Ad	a2;D	R,G;C(F)(G),G;D	G,G;C(F)(G),G;D	G,G;C(F)(G),H;I$864,H,G;D	G,G;C(F)(G),G;I$124,G,G;D	G,G;C(F)(G),G;AA	56(E),(F,R);y	R,G;AE	a8;I	G<<4,F,G;AA(G),(G,z);A	Ty16(SB),F;y	F,G;k	a7
C	K,l1+12(FP)
C	L,68a;A(z),K;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	32(K),F;CMN$1,E;k	a0
C	l1+12(FP),H
I$8,H,G;D	G,G;A$4,J;C	J,(F)(G);D	H,H;A$-1,G;A	G,(F)(H);A	K,E;C	64a,J;A	c,H;Q	a6;a0:A$9223372036854775806,J;y	J,E;AQ	a1
C	l1+12(FP),H
I$8,H,G;D	G,G;A$4,J;C	J,(F)(G);D	H,H;A	E,(F)(H);A	K,E;C	64a,J;A	c,H;Q	a6;a1:C	68a,G;D	G,J;A	E,(F)(J);A	K,E;A	c,H;A$8442292,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13852(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;A	32(F),H
C	l1+12(FP),K
I$8,K,G;D	G,G;A$262,J;C	J,(H)(G);D	K,K;C	E,(H)(K);A	F,E;C	64a,J;A	c,H;Q	a6;a2:V	G,a3;A$-1,H;Q	a6;a3:A	c,H;A$8505515,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;V	J,a5;a4:A	c,E
C E,r0+24(FP)
g(f)
a5:A	F,E;C	64a,J;A$-1,H;a6:C	J,80(E);A	H,E
C E,r0+24(FP)
g(f)
a7:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);Ah$0

TEXT ·Fn5075(SB),$112-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	96(E),J;W	J,F,J;P$65536,J;AW	a0;O Hp16(SB);Q	af;a0:
A	E,m+0(FP)
A	32(E),J;W$32,F,F;C	F,80(E);D	H,F;C(J)(F),F;V	F,a3;I$8,F,L;D	L,L;C(J)(L),L;P$1,L;Ad	a3;D	F,G;C(J)(G),H;I$60,H,G;D	G,G;C(J)(G),G;AA	56(E),(F,J);y	J,G;AE	ae;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),F;y	F,G;k	ad
C	K,l1+12(FP)
C	H,92a;A(z),K;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),G;V	E,a2;C	92a,H;I$96,H,F;D	F,F;C(G)(F),G;AA	56(K),(F,J);y	J,G;AE	ac;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),F;y	F,G;k	ab;C	E,84a;A(z),G;A	K,E;O(G)
A	m+0(FP),K
C	40(K),G;M	G,a6;M	E,a1;A	32(K),G;Q	a2;a1:C	E,80a;A	K,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a6;A	32(H),F
C	l1+12(FP),J
I$8,J,L;D	L,L;A$775,R;C	R,(F)(L);D	J,L;C	E,(F)(L);A	c,E;C	80a,K;Q	aa;a2:
C	l1+12(FP),H
I$8,H,H;D	H,H;A$1,F;C	F,(G)(H);Q	a8;a3:V	G,a4;A$-1,H;Q	a7;a4:A	c,H;A$8505515,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,a6;A$-1,E;a5:C	80(F),H;I$32,H,H;C	H,80(F)
C E,r0+24(FP)
g(f)
a6:A	c,E
C E,r0+24(FP)
g(f)
a7:A	E,F;A	H,E;Q	a5;a8:A	K,E;A	c,H;Q	a7;a9:A	32(E),L;C	88a,R;I$4,R,K;A	E,H
C	l1+12(FP),J
A	F,E;A	L,F;aa:C	K,88a;A	E,96a;D	K,L;D(F)(L),G;A	E,K;A	H,E;A	J,H;A E,8a;C H,16a;STP(K,G),24a;O ·gcasmFwdFn11558(SB)
A	m+0(FP),E
C	40(E),F;M	F,a6;A	96a,F;I$1,F,F;C	84a,J;D	J,L;y	F,L;k	a9;A	E,K;Q	a8;ab:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn5076(SB),$80-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),J;C	J,68a;W$32,J,L;C	L,80(E);D	H,R;C(F)(R),R;M	R,a1;V	G,a0;A$-1,H;Q	a7;a0:I$24,H,J;D	J,J;C(F)(J),J;I$4,J,J;D	J,J;C(F)(J),J;D	L,R;C	J,(F)(R);A	c,H;A$9048228,K;A	L,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,a5;A	F,E;C	68a,J;A$-1,H;Q	a7;a1:I$8,R,L;D	L,L;C(F)(L),L;P$1,L;AQ	a3;V	G,a2;A$-1,H;Q	a7;a2:A	c,H;A$8505515,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,a5;A	F,E;C	68a,J;A$-1,H;Q	a7;a3:D	R,G;C(F)(G),H;I$56,H,G;D	G,G;C(F)(G),G;AA	56(E),(F,L);y	L,G;AE	a9;I	G<<4,F,G;AA(G),(G,z);A	Ty16(SB),F;y	F,G;k	a8
C	K,l1+12(FP)
A(z),K;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a5;A	32(K),F;A$9223372036854775806,J;y	J,E;AQ	a4
C	l1+12(FP),H
I$8,H,G;D	G,G;A$4,J;C	J,(F)(G);D	H,H;A	E,(F)(H);A	K,E;C	68a,J;A	c,H;Q	a7;a4:C	68a,J;W$16,J,L;D	L,L;A	E,(F)(L);W$16,J,G;A	K,E;A	c,H;A$8442292,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13852(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;V	J,a6;a5:A	c,E
C E,r0+24(FP)
g(f)
a6:A	32(F),H
C	l1+12(FP),K
I$8,K,G;D	G,G;A$262,J;C	J,(H)(G);D	K,K;C	E,(H)(K);A	F,E;C	68a,J;A	c,H;a7:C	J,80(E);A	H,E
C E,r0+24(FP)
g(f)
a8:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);Ah$0

TEXT ·Fn5078(SB),$80-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),J;C	J,64a;W$16,J,L;C	L,80(E);D	H,R;C(F)(R),R;V	R,a2;I$8,R,U;D	U,U;C(F)(U),U;P$1,U;Ad	a2;D	R,G;C(F)(G),G;D	G,G;C(F)(G),H;I$4,H,G;D	G,G;C(F)(G),G;I$88,G,G;D	G,G;C(F)(G),G;AA	56(E),(F,R);y	R,G;AE	a8;I	G<<4,F,G;AA(G),(G,z);A	Ty16(SB),F;y	F,G;k	a7
C	K,l1+12(FP)
C	L,68a;A(z),K;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	32(K),F;CMN$1,E;k	a0
C	l1+12(FP),H
I$8,H,G;D	G,G;A$4,J;C	J,(F)(G);D	H,H;A$-1,G;A	G,(F)(H);A	K,E;C	64a,J;A	c,H;Q	a6;a0:A$9223372036854775806,J;y	J,E;AQ	a1
C	l1+12(FP),H
I$8,H,G;D	G,G;A$4,J;C	J,(F)(G);D	H,H;A	E,(F)(H);A	K,E;C	64a,J;A	c,H;Q	a6;a1:C	68a,G;D	G,J;A	E,(F)(J);A	K,E;A	c,H;A$8442292,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13852(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;A	32(F),H
C	l1+12(FP),K
I$8,K,G;D	G,G;A$262,J;C	J,(H)(G);D	K,K;C	E,(H)(K);A	F,E;C	64a,J;A	c,H;Q	a6;a2:V	G,a3;A$-1,H;Q	a6;a3:A	c,H;A$8505515,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;V	J,a5;a4:A	c,E
C E,r0+24(FP)
g(f)
a5:A	F,E;C	64a,J;A$-1,H;a6:C	J,80(E);A	H,E
C E,r0+24(FP)
g(f)
a7:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);Ah$0

TEXT ·Fn5158(SB),$80-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
C	80(E),J;C	J,64a;W$32,J,R;C	R,68a;A	32(E),U;C	R,80(E);P$1,L;u	a0;A	·_consts+224(SB),L;Z(U)(L),L;AK$0,L,a3;a0:D	H,G;C(U)(G),G;A	K,H;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn13420(SB);A 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a5;A	32(G),F;AK$63,E,a2;y$4096,E;AE	a1
C	l3+20(FP),H
C	l2+16(FP),K
I	K,H,H;D	H,H;A	E,(F)(H);A	c,E;Q	a7;a1:C	64a,J;W$8,J,L;D	L,L;A	E,(F)(L);W$16,J,L;D	L,L;A$4095,R;A	R,(F)(L);W$16,J,F;A	G,E;A$2,H;A$9806107,K;A	F,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn5134(SB)
A	m+0(FP),F
C	40(F),J;M	J,a5;A	F,G;A$-1,E;Q	a7;a2:C	68a,J;D	J,L;A	E,(F)(L);A	G,E;A$2,H;A$9806188,K;A	J,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn5134(SB)
A	m+0(FP),F
C	40(F),J;M	J,a5;A	F,G;A$-1,E;Q	a7;a3:A	·_consts+232(SB),G;C(U)(G),H;A$8817738,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn37990(SB);C 24a,E;M	E,a4
A	m+0(FP),E
A$2,H;A$9777297,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn5134(SB)
A	m+0(FP),F
C	40(F),J;M	J,a5;A	F,G;A$-1,E;Q	a7;a4:
A	m+0(FP),E
A$2,H;A$9802469,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn5134(SB)
A	m+0(FP),F
C	40(F),J;V	J,a6;a5:A	c,E
C E,r0+32(FP)
g(f)
a6:A	F,G;A$-1,E;a7:C	64a,H;C	H,80(G)
C E,r0+32(FP)
g(f)

TEXT ·Fn5303(SB),$16-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),E;A	·_consts+240(SB),G;C(E)(G),F;V	F,a3;D	F,J;C(E)(J),L;C	L,(E)(G);I$8,F,G;D	G,G;I$40,K,L;D	L,L;I$56,F,R;D	R,R;I$32,K,U;D	U,U;I$48,F,Y;D	Y,Y;I$24,K,S;D	S,S;I$40,F,X;D	X,X;I$16,K,d;D	d,d;I$32,F,j;D	j,j;I$8,K,n;D	n,n;I$24,F,l;D	l,l;D	K,K;I$16,F,v;D	v,v;C	H,H;A	H,(E)(G);C	c,(E)(J);A(E)(L),H;A	H,(E)(R);A(E)(U),H;A	H,(E)(Y);A(E)(S),H;A	H,(E)(X);A(E)(d),H;A	H,(E)(j);A(E)(n),H;A	H,(E)(l);A(E)(K),H;A	H,(E)(v);A	·_consts+248(SB),H;C(E)(H),K;V	K,a0;A	·_consts+256(SB),K;C(E)(K),K;M	K,a1;a0:C	F,(E)(H);Q	a2;a1:D	K,H;C	F,(E)(H);a2:A	·_consts+264(SB),H;A$1,K;q	K,(E)(H);A	·_consts+256(SB),H;C	F,(E)(H);A	·_consts+272(SB),H;Z(E)(H),H;P$1,H;k	a3;A	·_consts+280(SB),H;q	K,(E)(H);a3:
g(f)

TEXT ·Fn5394(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,64a;W$16,J,G;C	G,80(E);I$28,H,L;D	L,L;C(F)(L),L;M	L,a3;I$16,H,L;D	L,L;C(F)(L),L;W$32,L,R;D	R,R;C(F)(R),R;V	R,a2;W$88,L,H;D	H,G;Z(F)(G),G;M	G,a0;I$8,K,H;D	H,H;A$1,K;C	K,(F)(H);Q	a4;a0:
C	K,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,K;s$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a5;A	32(K),F;I$16,E,J;D	J,J;C	76a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$94489280513,L;A	L,(F)(J);V	G,a1;C	E,72a;A	F,80a;I$20,E,H;A	K,E;C	68a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	72a,E
A	m+0(FP),K
C	76a,G;A	80a,F;a1:
C	l1+12(FP),H
I$8,H,J;D	J,J;A$262,L;C	L,(F)(J);D	H,H;C	E,(F)(H);I	G,E,E;I$20,E,E;D	E,E;q	c,(F)(E);A	K,E;C	64a,J;Q	a4;a2:I$16,L,J;D	J,J;C(F)(J),J;I$4,J,J;D	J,J;C(F)(J),J;D	G,L;I$20,J,J;C	J,(F)(L);A	c,H;A$9022203,K;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,a5;A	F,E;C	64a,J;Q	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;M	K,a5;A	H,E;C	64a,J;a4:C	J,80(E)
g(f)
a5:
g(f)

TEXT ·Fn5506(SB),$96-12
N
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),F;W	F,G,F;P$65536,F;Aq	a0
A	E,m+0(FP)
A	32(E),F;W$32,G,G;C	G,80(E);I$4,H,G;D	G,G;C(F)(G),H;D	H,G;C(F)(G),J;V	J,a2;C	H,68a;A	G,80a;I$40,H,J;D	J,J;C(F)(J),L;I$20,L,R;D	R,R;C(F)(R),R;V	R,a4;A	J,72a;I$16,L,L;D	L,L;C(F)(L),L;I$24,L,L;AY$5,R,R;Q	ab;a0:O Hp16(SB);a1:Ah$0;Q	a1;a2:A E,8a;C H,16a;O ·gcasmFwdFn5483(SB)
A	m+0(FP),K
C	40(K),G;M	G,a3;C	80(K),E;I$32,E,E;C	E,80(K)
g(f)
a3:
g(f)
a4:A	L,H;A E,8a;C H,16a;O ·gcasmFwdFn13316(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),G;A	80a,F;C(G)(F),H;A$9221278,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn36649(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a3;A	32(G),K;M	E,a5;A$7,F;Q	a6;a5:I$28,E,F;D	F,F;C(K)(F),F;a6:P$1,F;u	a9;A	80a,F;C(K)(F),H;M	H,a7;A$1,K;Q	a8;a7:I$256,H,F;D	F,F;C(K)(F),K;a8:M	K,a9;C	E,60a;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn36614(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;C	60a,E
A	m+0(FP),G
a9:A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn36628(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;C	68a,H;Q	a2;aa:W$32,R,R;I$32,L,L;ab:W$16,L,U;D	U,U;Z(F)(U),U;V	U,ac;C	L,64a;C	R,56a;C(F)(G),H;D	L,G;C(F)(G),G;I$20,G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn36656(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a3;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn36628(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),F;C	68a,H;A	80a,G;A	72a,J;C	64a,L;C	56a,R;ac:P$32,R;k	aa;C(F)(J),L;Q	a4

TEXT ·Fn5556(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$4,H,G;D	G,G;I$14,H,F;D	F,F;Z(K)(F),F;C(K)(G),G;C	G,68a;AI$0,F,a0;I$8,G,F;D	F,F;Z(K)(F),F;AK$1,F,a0;I$4,G,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn22903(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;M	K,a8;A	32(E),K;C	68a,G;a0:I$8,G,F;D	F,F;A	F,80a;Z(K)(F),J;A$253,L;s	L,J,J;q	J,(K)(F);I$4,G,G;D	G,G;A	G,72a;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn22901(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a8;A	32(K),G;P$100,E;k	a4;A	80a,F;Z(G)(F),J;AL$1,J,J;q	J,(G)(F);A	72a,F;C(G)(F),F;M	F,a1;A	c,G;Q	a3;a1:I$120,F,J;D	J,J;C(G)(J),J;M	J,a2;A	c,G;Q	a3;a2:I$144,F,F;D	F,F;AB(G)(F),G;a3:A	K,E
C	l0+8(FP),H
A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn5374(SB)
A	m+0(FP),G
C	40(G),G;M	G,a8;A$1,E
C E,r0+16(FP)
g(f)
a4:P$101,E;k	a7;A	72a,F;C(G)(F),J;M	J,a5;A	c,G;Q	a6;a5:I$144,J,J;D	J,J;AB(G)(J),G;a6:A	K,E
C	l0+8(FP),H
A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn5374(SB)
A	m+0(FP),E
C	40(E),G;M	G,a8;A	32(E),K;C	68a,G;D	G,G;C(K)(G),G;D	G,G;C(K)(G),G;I$104,G,G;D	G,G;C(K)(G),G
C	l0+8(FP),F
I$72,F,F;D	F,F;A	G,(K)(F);A	72a,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn22903(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a8;A	32(K),H;A	80a,K;Z(H)(K),G;AL$2,G,G;q	G,(H)(K);A$1,E
C E,r0+16(FP)
g(f)
a7:A	72a,F;C(G)(F),H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn22903(SB);C 24a,E
A	m+0(FP),E
C	40(E),K;M	K,a8;A	32(E),J
C	l0+8(FP),K
I$64,K,L;D	L,L;C(J)(L),H;A$9121568,G;A$72,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn5529(SB)
A	m+0(FP),J
C	40(J),J;V	J,a9;a8:A	c,E
C E,r0+16(FP)
g(f)
a9:A	c,E
C E,r0+16(FP)
g(f)

TEXT ·Fn5579(SB),$80-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;D	H,G;A	G,64a;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn36648(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a5;M	E,a6;A	32(K),G;a0:
C	l0+8(FP),F
I$12,F,J;D	J,J;Z(G)(J),J;M	J,a1;A	64a,F;C(G)(F),H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn36733(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K;A	64a,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn36601(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),G;A	E,K
C	l0+8(FP),F
a1:A	·_consts+288(SB),J;A(G)(J),L;W$1,L,L;A	L,(G)(J);I$4,F,F;D	F,F;A	F,56a;C(G)(F),G;A	K,E;A$27991944,H;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn13309(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;M	G,a5;A	32(E),K;A	64a,G;C	c,(K)(G);A	56a,G;C(K)(G),H;I$4,H,G;D	G,G;C(K)(G),G;AK$6,G,a3;D	H,F;C(K)(F),J;W$1,J,L;C	L,(K)(F);P$1,J;k	a3;AI$7,G,a2;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;Q	a3;a2:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K;a3:
C	l0+8(FP),G
I$8,G,G;D	G,G;C(K)(G),H;V	H,a4;A	G,64a;A E,8a;C H,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K;A	64a,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn11459(SB)
A	m+0(FP),K
C	40(K),G;M	G,a5;A	32(K),E;A	64a,H;C	c,(E)(H);a4:
g(f)
a5:
g(f)
a6:A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn36628(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K;A	64a,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn36648(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a5;M	E,a6;A	32(K),G;Q	a0

TEXT ·Fn5684(SB),$144-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$16,H,F;D	F,F;A	F,128a;C(G)(F),J;V	J,a0;I$20,H,L;Q	aa;a0:
A	E,m+0(FP)
A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn693(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;M	E,a1;A$-1,E;Q	a8;a1:C	E,116a;A	32(K),G;D	E,F;C(G)(F),G;C	G,108a;A	K,E;A	c,H;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn695(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;M	E,a2;A$9146125,E;Q	a5;a2:C	E,112a;A	32(G),U;C	116a,Y;I$24,Y,Y;D	Y,Y;A	Y,120a;C(U)(Y),S;I$1,S,S;C	S,(U)(Y);A	128a,Y;C(U)(Y),Y;A	·_consts+296(SB),S;C(U)(S),R
C	l0+8(FP),U
I$20,U,K;C	108a,H;A	c,F;A	c,J;A	E,L;A	G,E;A	Y,G;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;C R,40a;O ·gcasmFwdFn675(SB);C 48a,E
A	m+0(FP),U
C	40(U),Y;M	Y,a6;C	E,104a;A	U,E;C	112a,H;A E,8a;C H,16a;O ·gcasmFwdFn696(SB)
A	m+0(FP),E
C	40(E),K;M	K,a6;A	32(E),J;A	120a,L;C(J)(L),R;W$1,R,R;C	R,(J)(L);C	104a,J;AJ$1,J;k	a3;A$-1,E;Q	a8;a3:AK$31,J,a4;A	c,E;Q	a8;a4:A	E,G;A$8428294,E;a5:A	c,H;A$2,K;A	c,F;A	E,J;A	G,E;A	J,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),J;V	J,a7;a6:A	c,E
C E,r0+16(FP)
g(f)
a7:A$-1,E;a8:
C E,r0+16(FP)
g(f)
a9:W$1,J,J;I$1,L,L;aa:D	L,R;Z(G)(R),R;C	R,U;s$31,U,U;A$1,Y;AY	U,Y,U;A$9217,S;AN	S,U;u	ab;P$13,R;AF	LS,R;Q	ac;ab:A	c,R;ac:M	R,a7;P$1,J;k	a9;Q	a0

TEXT ·Fn5927(SB),$80-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,64a;W$1536,F,J;C	J,80(E);I$28,H,L;D	L,L;C(G)(L),G;V	G,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;M	K,a2;A	H,E;Q	a4;a0:
C	K,l1+12(FP)
C	J,68a;A	J,H;A E,8a;C H,16a;O ·gcasmFwdFn14096(SB);C 24a,E;AI$31,E,a1
A	m+0(FP),E
A	32(E),H
C	l1+12(FP),K
I$8,K,K;D	K,K;A$2,G;C	G,(H)(K);AA	·_consts+304(SB),(K,G);C(H)(K),K;C	K,(H)(G);Q	a4;a1:
A	m+0(FP),E
A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a2;A	32(H),J
C	l1+12(FP),L
I$8,L,R;D	R,R;A$775,U;C	U,(J)(R);D	L,R;C	E,(J)(R);A	H,E;A	L,H;A$8933780,K;A$7,G;C	68a,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11555(SB)
A	m+0(FP),E
C	40(E),J;M	J,a2;C	64a,J;W$1280,J,F
C	l1+12(FP),H
A$8935071,K;A$8,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11555(SB)
A	m+0(FP),E
C	40(E),J;M	J,a2;C	64a,J;W$1024,J,F
C	l1+12(FP),H
A$8906407,K;A$7,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11555(SB)
A	m+0(FP),E
C	40(E),J;M	J,a2;C	64a,J;W$768,J,F
C	l1+12(FP),H
A$8742621,K;A$7,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11555(SB)
A	m+0(FP),E
C	40(E),J;M	J,a2;C	64a,J;W$512,J,F
C	l1+12(FP),H
A$8928543,K;A$7,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11555(SB)
A	m+0(FP),E
C	40(E),J;M	J,a2;C	64a,J;W$256,J,F
C	l1+12(FP),H
A$8934133,K;A$10,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11555(SB)
A	m+0(FP),J
C	40(J),L;V	L,a3;a2:
g(f)
a3:A	J,E;a4:C	64a,H;C	H,80(E)
g(f)

TEXT ·Fn5976(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),G;C	G,64a;W$16,G,G;C	G,68a;C	G,80(E);A$8,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn5988(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a0;A	32(G),F;C	68a,K;D	K,J;A	J,80a;C	E,(F)(J);I$4,E,J;D	J,J;C(F)(J),J;s$64,J,J;C	64a,L;W$8,L,L;D	L,L;A	L,72a;P$0,J;A$6,J;A$262,R;w	NE,J,R,J;C	J,(F)(L);A	G,E
C	l1+12(FP),H
A E,8a;T(H,K),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;M	G,a0
C	l0+8(FP),G
I$8,G,H;A$8,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn5988(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a0;A	32(G),F;A	80a,J;C	E,(F)(J);I$4,E,J;D	J,J;C(F)(J),J;s$64,J,J;P$0,J;A$6,J;A$262,L;w	NE,J,L,J;A	72a,L;C	J,(F)(L);A	G,E
C	l1+12(FP),H
C	68a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;M	G,a0
C	l0+8(FP),G
I$16,G,H;A$8,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn5988(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a0;A	32(G),F;A	80a,J;C	E,(F)(J);I$4,E,J;D	J,J;C(F)(J),J;s$64,J,J;P$0,J;A$6,J;A$262,L;w	NE,J,L,J;A	72a,L;C	J,(F)(L);A	G,E
C	l1+12(FP),H
C	68a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),G;M	G,a0
C	l0+8(FP),G
I$24,G,H;A$8,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn5988(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a0;A	32(G),F;A	80a,J;C	E,(F)(J);I$4,E,J;D	J,J;C(F)(J),J;s$64,J,J;P$0,J;A$6,J;A$262,L;w	NE,J,L,J;A	72a,L;C	J,(F)(L);A	G,E
C	l1+12(FP),H
C	68a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;V	F,a1;a0:A	c,E
C E,r0+16(FP)
g(f)
a1:C	64a,H;C	H,80(G);A$1,E
C E,r0+16(FP)
g(f)

TEXT ·Fn6026(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,72a;W$16,J,G;C	G,80(E);W$4,J,L;D	L,L;A	L,88a;C	c,(F)(L);I$28,H,L;D	L,L;C(F)(L),H;W$12,J,L;D	L,L;W$8,J,R;C	R,(F)(L);D	G,L;W$4,J,J;C	J,(F)(L);A$9599903,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a1;AJ$1,E;u	a4;A	32(F),K;A	88a,G;C(K)(G),H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn14246(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a1;M	E,a0;A	32(K),E
C	l1+12(FP),H
I$8,H,H;D	H,H;A$2,G;C	G,(E)(H);A	K,F;Q	a4;a0:C	E,76a;A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,84a;I$28,E,K;s$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;V	G,a2;a1:
g(f)
a2:A	32(K),F;I$16,E,J;D	J,J;C	84a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$94489280513,L;A	L,(F)(J);V	G,a3;C	E,80a;A	F,96a;I$20,E,H;A	K,E;C	76a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	80a,E
A	m+0(FP),K
C	84a,G;A	96a,F;a3:
C	l1+12(FP),J
I$8,J,L;D	L,L;A$262,R;C	R,(F)(L);D	J,J;C	E,(F)(J);I	G,E,G;I$20,G,G;D	G,G;q	c,(F)(G);A	K,E;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),F
a4:C	72a,E;C	E,80(F)
g(f)

TEXT ·Fn6473(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),J;C	J,76a;W$16,J,G;C	G,80(E);I$28,H,L;D	L,L;C(F)(L),H;D	G,L;W$4,J,J;C	J,(F)(L);A$8391991,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;A	32(F),J;AJ$1,E;k	a0
C	l1+12(FP),E
I$8,E,E;D	E,E;A$2,H;C	H,(J)(E);Q	a5;a0:C	76a,L;W$4,L,R;D	R,R;C(J)(R),K;W$8,L,G;W$12,L,J;A	F,E
C	l2+16(FP),H
A	J,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn6517(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a3;C	E,72a;A	32(J),K;C	76a,G;W$8,G,F;D	F,F;A	F,88a;W$12,G,G;D	G,G;C(K)(G),G;C	G,84a;I$28,G,G;s$-8,G,H;C(K)(F),K;C	K,68a;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;A	32(K),F;I$16,E,J;D	J,J;C	84a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$94489280513,L;A	L,(F)(J);V	G,a1;C	E,80a;A	F,96a;I$20,E,H;A	K,E;C	68a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	80a,E
A	m+0(FP),K
C	84a,G;A	96a,F;a1:
C	l1+12(FP),J
I$8,J,L;D	L,L;A$262,R;C	R,(F)(L);D	J,J;C	E,(F)(J);I	E,G,G;I$20,G,G;D	G,G;q	c,(F)(G);C	72a,E;M	E,a2;A	K,F;Q	a5;a2:A	88a,G;C(F)(G),H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:
g(f)
a4:A	K,F;a5:C	76a,E;C	E,80(F)
g(f)

TEXT ·Fn6477(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;C	80(E),J;C	J,76a;W$16,J,G;C	G,80(E);I$28,H,L;D	L,L;C(F)(L),H;D	G,L;W$12,J,J;C	J,(F)(L);A$8391991,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;A	32(F),J;AJ$1,E;k	a0
C	l1+12(FP),E
I$8,E,E;D	E,E;A$2,H;C	H,(J)(E);Q	a5;a0:C	76a,L;W$12,L,R;D	R,R;C(J)(R),K;W$8,L,G;W$4,L,J;A	F,E
C	l2+16(FP),H
A	J,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn6515(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a3;C	E,72a;A	32(J),K;C	76a,G;W$8,G,F;D	F,F;A	F,88a;W$4,G,G;D	G,G;C(K)(G),G;C	G,84a;I$28,G,G;s$-8,G,H;C(K)(F),K;C	K,68a;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a3;A	32(K),F;I$16,E,J;D	J,J;C	84a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$94489280513,L;A	L,(F)(J);V	G,a1;C	E,80a;A	F,96a;I$20,E,H;A	K,E;C	68a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	80a,E
A	m+0(FP),K
C	84a,G;A	96a,F;a1:
C	l1+12(FP),J
I$8,J,L;D	L,L;A$262,R;C	R,(F)(L);D	J,J;C	E,(F)(J);I	E,G,G;I$20,G,G;D	G,G;q	c,(F)(G);C	72a,E;M	E,a2;A	K,F;Q	a5;a2:A	88a,G;C(F)(G),H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;V	G,a4;a3:
g(f)
a4:A	K,F;a5:C	76a,E;C	E,80(F)
g(f)

TEXT ·Fn6579(SB),$96-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C	80(E),F;C	F,64a;W$32,F,J;C	J,80(E);W$20,F,K;A	G,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn6499(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a5;V	E,a0;A	32(G),F;C	64a,J;A	F,G
A	m+0(FP),F
Q	a3;a0:A	G,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a5;A	32(H),F;C	64a,J;W$8,J,L;D	L,L;A	L,80a;A$775,R;C	R,(F)(L);W$16,J,L;D	L,L;A	L,72a;C	E,(F)(L);W$20,J,L;D	L,L;C(F)(L),G;W$16,J,K;C	K,68a;A	H,E
C	l2+16(FP),H
A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn6571(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a5;A	32(F),G;M	E,a2
C	l2+16(FP),J
I$148,J,J;D	J,J;AB(G)(J),J;M	J,a1;A	80a,H;C(G)(H),H
C	l1+12(FP),K
I$8,K,J;D	J,J;C	H,(G)(J);A	72a,H;A(G)(H),H;D	K,K;A	H,(G)(K);C	64a,J;A	c,E;Q	a8;a1:
C	l3+20(FP),J
D	J,J;C(G)(J),H;A	F,E;C	68a,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn13302(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a5;A	G,F;C	64a,J;A	c,E;Q	a8;a2:C	64a,J;W$7,J,L;D	L,L;Z(G)(L),L;V	L,a3;A	72a,L;C(G)(L),R;D	R,R;C(G)(R),U;W$1,U,Y;C	Y,(G)(R);P$1,U;k	a3;C(G)(L),H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),F;C	64a,J;A	F,G;A	E,F;a3:
C	l2+16(FP),L
I$148,L,L;D	L,L;AB(G)(L),L;M	L,a4
C	l1+12(FP),H
I$8,H,H;D	H,H;A$2,K;C	K,(G)(H);Q	a7;a4:A	F,E
C	l3+20(FP),H
A	c,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11567(SB)
A	m+0(FP),G
C	40(G),F;V	F,a6;a5:A	c,E
C E,r0+32(FP)
g(f)
a6:A	G,F;C	64a,J;a7:A$-1,E;a8:C	J,80(F)
C E,r0+32(FP)
g(f)

TEXT ·Fn7036(SB),$160-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),R;I$28,H,U;D	U,U;C(R)(U),U;P$2,U;AE	a6;M	U,a0;A	c,U;Q	a2;a0:I$56,H,U;D	U,U;Z(R)(U),U;I$48,H,Y;P$7,U;k	a1;D	Y,U;C(R)(U),U;Q	a2;a1:P$1,U;k	a5;A	c,U;a2:C	U,140a;I$16,H,U;D	U,U;C(R)(U),R;C	R,136a;A$9425603,H;A$9,K;A$26379,G;t	c,F0;t	F0,F1;A	c,F;A	c,J;A	c,L;A E,8a;T(H,K),16a;C G,24a;FSTPD(F0,F1),32a;T(F,J),48a;A L,56a;O ·gcasmFwdFn6589(SB);C 64a,E
A	m+0(FP),R
C	40(R),U;M	U,a8;C	136a,G;W$8,G,G;A	32(R),F;D	G,G;C	E,(F)(G);C	140a,H;V	H,a3;A	G,144a;A	H,K;A	E,H;A	R,E;A E,8a;T(H,K),16a;O ·gcasmFwdFn6587(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a8;M	E,a4;A	32(G),F;A	144a,H;C(F)(H),E;a3:I$188,E,E;D	E,E;A$1,H;q	H,(F)(E);a4:
g(f)
a5:A$9,H;A$1,K;A$7,G;Q	a7;a6:A	c,H;A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;M	G,a8;A$1,H;A	c,K;A	c,G;A	c,Y;a7:A	G,F;A	Y,J;A	c,G;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;M	L,a8
g(f)
a8:
g(f)

TEXT ·Fn7293(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,J;D	J,J;C(F)(J),J;M	J,a5;I$16,H,J;D	J,J;C(F)(J),J;W$16,J,J;D	J,J;C(F)(J),J;M	J,a1;A	·_consts+320(SB),J;C(F)(J),J;V	J,a0;I$16,J,J;D	J,J;C(F)(J),J;A	·_consts+328(SB),L;C(F)(L),F;P	J,F;u	a2;a0:A	c,H;A$8521472,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),F;M	F,a6
g(f)
a1:I$4,J,G;D	G,G;C(F)(G),H;M	H,a3;I$8,K,E;D	E,E;A$6,H;C	H,(F)(E);A	·_consts+336(SB),E;C(F)(E),E;D	K,H;C	E,(F)(H);a2:
g(f)
a3:
C	K,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,K;s$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),F;I$16,E,J;D	J,J;C	76a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$94489280513,L;A	L,(F)(J);V	G,a4;C	E,72a;A	F,80a;I$20,E,H;A	K,E;C	68a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	72a,E;C	76a,G;A	80a,F;a4:
C	l1+12(FP),H
I$8,H,K;D	K,K;A$262,J;C	J,(F)(K);D	H,H;C	E,(F)(H);I	G,E,E;I$20,E,E;D	E,E;q	c,(F)(E)
g(f)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;V	H,a7;a6:
g(f)
a7:
g(f)

TEXT ·Fn7294(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,J;D	J,J;C(F)(J),J;M	J,a5;I$16,H,J;D	J,J;C(F)(J),J;W$16,J,J;D	J,J;C(F)(J),J;M	J,a1;A	·_consts+320(SB),J;C(F)(J),J;V	J,a0;I$16,J,J;D	J,J;C(F)(J),J;A	·_consts+328(SB),L;C(F)(L),F;P	J,F;u	a2;a0:A	c,H;A$8521472,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),F;M	F,a6
g(f)
a1:I$8,J,G;D	G,G;C(F)(G),H;M	H,a3;I$8,K,E;D	E,E;A$6,H;C	H,(F)(E);A	·_consts+336(SB),E;C(F)(E),E;D	K,H;C	E,(F)(H);a2:
g(f)
a3:
C	K,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,K;s$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),F;I$16,E,J;D	J,J;C	76a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$94489280513,L;A	L,(F)(J);V	G,a4;C	E,72a;A	F,80a;I$20,E,H;A	K,E;C	68a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	72a,E;C	76a,G;A	80a,F;a4:
C	l1+12(FP),H
I$8,H,K;D	K,K;A$262,J;C	J,(F)(K);D	H,H;C	E,(F)(H);I	G,E,E;I$20,E,E;D	E,E;q	c,(F)(E)
g(f)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;V	H,a7;a6:
g(f)
a7:
g(f)

TEXT ·Fn7295(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,J;D	J,J;C(F)(J),J;M	J,a5;I$16,H,J;D	J,J;C(F)(J),J;W$16,J,J;D	J,J;C(F)(J),J;M	J,a1;A	·_consts+320(SB),J;C(F)(J),J;V	J,a0;I$16,J,J;D	J,J;C(F)(J),J;A	·_consts+328(SB),L;C(F)(L),F;P	J,F;u	a2;a0:A	c,H;A$8521472,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),F;M	F,a6
g(f)
a1:I$12,J,G;D	G,G;C(F)(G),H;M	H,a3;I$8,K,E;D	E,E;A$6,H;C	H,(F)(E);A	·_consts+336(SB),E;C(F)(E),E;D	K,H;C	E,(F)(H);a2:
g(f)
a3:
C	K,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,K;s$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),F;I$16,E,J;D	J,J;C	76a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$94489280513,L;A	L,(F)(J);V	G,a4;C	E,72a;A	F,80a;I$20,E,H;A	K,E;C	68a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	72a,E;C	76a,G;A	80a,F;a4:
C	l1+12(FP),H
I$8,H,K;D	K,K;A$262,J;C	J,(F)(K);D	H,H;C	E,(F)(H);I	G,E,E;I$20,E,E;D	E,E;q	c,(F)(E)
g(f)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;V	H,a7;a6:
g(f)
a7:
g(f)

TEXT ·Fn7296(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;I$28,H,J;D	J,J;C(F)(J),J;M	J,a5;I$16,H,J;D	J,J;C(F)(J),J;W$16,J,J;D	J,J;C(F)(J),J;M	J,a1;A	·_consts+320(SB),J;C(F)(J),J;V	J,a0;I$16,J,J;D	J,J;C(F)(J),J;A	·_consts+328(SB),L;C(F)(L),F;P	J,F;u	a2;a0:A	c,H;A$8521472,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),F;M	F,a6
g(f)
a1:I$16,J,G;D	G,G;C(F)(G),H;M	H,a3;I$8,K,E;D	E,E;A$6,H;C	H,(F)(E);A	·_consts+336(SB),E;C(F)(E),E;D	K,H;C	E,(F)(H);a2:
g(f)
a3:
C	K,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;I$28,E,K;s$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),F;I$16,E,J;D	J,J;C	76a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$94489280513,L;A	L,(F)(J);V	G,a4;C	E,72a;A	F,80a;I$20,E,H;A	K,E;C	68a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	72a,E;C	76a,G;A	80a,F;a4:
C	l1+12(FP),H
I$8,H,K;D	K,K;A$262,J;C	J,(F)(K);D	H,H;C	E,(F)(H);I	G,E,E;I$20,E,E;D	E,E;q	c,(F)(E)
g(f)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;V	H,a7;a6:
g(f)
a7:
g(f)

TEXT ·Fn7345(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,84a;W$16,J,G;C	G,80(E);I$28,H,L;D	L,L;C(F)(L),H;W$12,J,L;D	L,L;W$8,J,R;C	R,(F)(L);D	G,L;W$4,J,J;C	J,(F)(L);A$9208792,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;AJ$1,E;u	a4;A	32(F),J;A	·_consts+344(SB),L;C(J)(L),L;P$2,L;k	a2;A	·_consts+352(SB),L;C(J)(L),L;V	L,a1;A	·_consts+360(SB),R;Z(J)(R),R;V	R,a0;C	84a,R;W$4,R,U;D	U,U;W$8,R,Y;D	Y,Y;A	·_consts+368(SB),S;I$16,L,L;D	L,L;C(J)(L),L;AA	56(F),(X,d);C(J)(U),K;C(J)(Y),G;A(J)(S),J;y	d,L;AE	a6;I	L<<4,X,L;AA(L),(E,z);A	Ty17(SB),H;y	H,E;k	a5;A(z),L;A	F,E;A$27996956,H;A	J,F;O(L)
A	m+0(FP),J
C	40(J),L;M	L,a3;A	32(J),H
C	l1+12(FP),K
I$8,K,K;D	K,K;P$0,E;A$2,E;A$3,G;w	NE,E,G,E;C	E,(H)(K);A	J,F;Q	a4;a0:A	F,E;A	c,H;A$2,K;A$8761821,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),L;M	L,a3;A	32(J),E
C	l1+12(FP),H
I$8,H,H;D	H,H;A$2,K;C	K,(E)(H);A	J,F;Q	a4;a1:A	F,E;A	c,H;A$8664051,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,a3;Q	a4;a2:A	F,E;A	c,H;A$8875370,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;V	J,a4;a3:
g(f)
a4:C	84a,E;C	E,80(F)
g(f)
a5:A	Ty3(SB),K;O	Tsig(SB);a6:O	Tbnd(SB);Ah$0

TEXT ·Fn7369(SB),$96-8
N
A m+0(FP),E
q(E),Af;A E,8a;O ·Fn11437(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a1;C	E,76a;A	32(H),K;I$28,E,G;D	G,G;q	c,(K)(G);I$20,E,G;D	G,G;A$5642809480346686303,F;A	F,(K)(G);I$16,E,G;D	G,G;A$8,F;C	F,(K)(G);I$8,E,G;D	G,G;A	c,(K)(G);D	E,G;A	G,80a;A$94489280513,F;A	F,(K)(G);A	E,K;A	H,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn12040(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),K;A	·_consts+376(SB),G;Z(K)(G),K;V	K,a0;A$27997200,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;a0:A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a1;C	E,72a;A	H,E;A E,8a;O ·Fn11437(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a1;A	32(H),F;I$24,E,J;D	J,J;C	c,(F)(J);I$16,E,J;D	J,J;A$775,L;C	L,(F)(J);I$8,E,J;D	J,J;C	72a,L;C	L,(F)(J);A	·_consts+376(SB),J;A$778,L;C	L,(F)(J);A	·_consts+384(SB),J;C	E,(F)(J);D	E,J;A$111669149698,L;A	L,(F)(J);A	H,E;A$28089216,H;C	76a,K;A$27997200,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13287(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;M	F,a1;A	32(E),K;C	76a,H;I$4,H,G;D	G,G;Z(K)(G),G;AK$6,G,a2;A	80a,G;C(K)(G),F;W$1,F,J;C	J,(K)(G);P$1,F;k	a2;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),K;V	K,a2;a1:
g(f)
a2:
g(f)

TEXT ·Fn7403(SB),$16-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;I$52,H,K;D	K,K;C	c,(E)(K);I$8,H,K;D	K,K;C	c,(E)(K);D	H,K;A	c,(E)(K);I$375,H,K;D	K,K;q	c,(E)(K);I$368,H,K;D	K,K;q	c,(E)(K);I$64,H,K;D	K,K;A$1,G;C	G,(E)(K);I$372,H,K;D	K,K;q	c,(E)(K);I$370,H,K;D	K,K;AO	c,(E)(K);I$56,H,K;D	K,K;A	c,(E)(K);I$296,H,K;D	K,K;A	c,(E)(K);I$312,H,K;D	K,K;C	c,(E)(K);I$288,H,K;D	K,K;C	c,(E)(K);I$272,H,K;D	K,K;C	c,(E)(K);I$256,H,K;D	K,K;C	c,(E)(K);I$240,H,K;D	K,K;C	c,(E)(K);I$224,H,K;D	K,K;C	c,(E)(K);I$208,H,K;D	K,K;C	c,(E)(K);I$192,H,K;D	K,K;C	c,(E)(K);I$176,H,K;D	K,K;C	c,(E)(K);I$160,H,K;D	K,K;C	c,(E)(K);I$79,H,K;D	K,K;q	c,(E)(K);I$71,H,K;D	K,K;A	c,(E)(K);I$112,H,K;D	K,K;A$23313140,G;C	G,(E)(K);I$116,H,K;D	K,K;I$96,H,G;C	G,(E)(K);I$374,H,H;D	H,H;q	c,(E)(H)
g(f)

TEXT ·Fn7440(SB),$80-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;C	80(E),L;C	L,68a;W$48,L,K;C	K,80(E);I$8,H,R;D	R,R;Z(J)(R),R;P$2,R;AH	a1;V	R,a0;k	a5;a0:A$-1,H;Q	as;a1:P$3,R;u	ar;P$4,R;k	a5;D	H,U;A(J)(U),U;I$1,U,U;y$1,U;AQ	a5;P$1,U;u	a3;A	·_consts+320(SB),R;C(J)(R),R;V	R,a2;A$-1,H;Q	as;a2:W$32,L,R;D	R,R;A$8482294,U;C	U,(J)(R);W$32,L,F;A	c,H;A$8192,K;A$9054645,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),L;M	L,ao;A	J,E;C	68a,L;A$-1,H;Q	as;a3:A	·_consts+320(SB),R;C(J)(R),R;V	R,a4;A	c,H;Q	as;a4:W$16,L,R;D	R,R;A$8482294,U;C	U,(J)(R);W$16,L,F;A	c,H;A$8192,K;A$9054645,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),L;M	L,ao;A	J,E;C	68a,L;A	c,H;Q	as;a5:A	·_consts+320(SB),G;C(J)(G),G;M	G,aq;P$10,R;k	a6;D	H,G;C(J)(G),G;I$16,G,F;D	F,F;Z(J)(F),R;I$8,G,H;a6:s$255,R,G;W$2,G,G;C	G,G;y$17,G;AQ	am;A$·Fn7440_jt388(SB),F;D G,Af;A(F)(Af<<3),Af;Q(Af);AC$0xD284A6DB;AC$0xF2A92CBB;AC$0xF2D1E69B;Q a7;AC$0xD28EC7BB;AC$0xF2A92CFB;AC$0xF2D3E69B;Q a8;AC$0xD280D11B;AC$0xF2A92BFB;AC$0xF2D1E69B;Q a9;AC$0xD29048DB;AC$0xF2A92E1B;AC$0xF2C1669B;Q aa;AC$0xD293E6BB;AC$0xF2A92E7B;AC$0xF2D2669B;Q ab;AC$0xD28FD91B;AC$0xF2A92D5B;AC$0xF2C3669B;Q ac;AC$0xD2929D7B;AC$0xF2A92DBB;AC$0xF2D3E69B;Q ad;AC$0xD2965FFB;AC$0xF2A9D5DB;AC$0xF2C7469B;Q ae;AC$0xD2878ABB;AC$0xF2A9D81B;AC$0xF2D7C69B;Q aj;AC$0xD28DF21B;AC$0xF2A9D59B;AC$0xF2C6469B;Q af;AC$0xD2813EBB;AC$0xF2A9D3DB;AC$0xF2C7469B;Q ag;AC$0xD29E7A5B;AC$0xF2A9D35B;AC$0xF2D6C69B;Q ah;AC$0xD289E47B;AC$0xF2A9D47B;AC$0xF2D7469B;Q ai;AC$0xD2893DBB;AC$0xF2A9D81B;AC$0xF2D8C69B;Q ak;AC$0xD292659B;AC$0xF2A7E71B;AC$0xF2D7A69B;Q al;a7:A$8905609,H;Q	an;a8:A$8879606,H;Q	an;a9:A$8482294,H;Q	an;aa:A$8524692,H;Q	an;ab:A$8850815,H;Q	an;ac:A$8423666,H;Q	an;ad:D	H,G;C(J)(G),G;I$16,G,G;D	G,G;C(J)(G),G;I$4,G,G;D	G,G;C(J)(G),G;I$20,G,G;A	G,H;Q	an;ae:A$8987399,H;Q	an;af:A$8952984,H;Q	an;ag:A$8952703,H;Q	an;ah:A$9017202,H;Q	an;ai:A$9023364,H;Q	an;aj:O Hp16(SB);Q	at;ak:A$8787396,H;Q	an;al:A$8524527,H;Q	an;am:A$8793884,H;an:D	K,G;C	H,(J)(G);A$9054645,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn13878(SB)
A	m+0(FP),G
C	40(G),F;V	F,ap;ao:A	c,E
C E,r0+16(FP)
g(f)
ap:A	G,E;C	68a,L;A$-1,H;Q	as;aq:A$-1,H;Q	as;ar:A	c,H;as:C	L,80(E);A	H,E
C E,r0+16(FP)
g(f)
at:Q	at

TEXT ·Fn7545(SB),$96-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;D	H,J;Z(F)(J),J;M	J,a9;A	c,K;a0:I	K,H,J;D	J,L;Z(F)(L),L;V	L,a1
A	E,m+0(FP)
I$1,J,J;A	c,H;Q	a3;a1:A$1,E
C E,r0+16(FP)
g(f)
a2:I$1,J,J;a3:W$48,L,R;s$255,R,R;P$9,R;AQ	a4;P$0,H;AF	EQ,L;I	K,L,K;A$1,H;Q	a6;a4:s$255,L,L;P$42,L;u	a5;A	c,H;Q	a6;a5:C	K,84a;C	J,76a;C	H,80a;A$1,H;A$8460232,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),F;M	F,a7;A	32(E),F;C	76a,J;C	84a,K;C	80a,H;a6:D	J,L;Z(F)(L),L;M	L,a2;P$1,K;A$1,H;w	LS,H,K,E
C E,r0+16(FP)
g(f)
a7:A	c,E
C E,r0+16(FP)
g(f)
a8:A	J,H;A	L,J;a9:s$255,J,L;P$42,L;u	ab;W$48,J,L;s$255,L,L;P$10,L;AT	aa;I$1,H,J;D	J,L;Z(F)(L),L;M	L,a8;A	c,H;Q	ac;aa:A	H,K;A	J,H;A	K,J;Q	ac;ab:A	H,K;A	J,H;A	K,J;ac:s$255,H,L;P$42,L;AF	EQ,K;A	J,H;Q	a0

TEXT ·Fn7920(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,76a;W$32,J,G;C	G,80(E);I$28,H,L;D	L,L;C(F)(L),H;W$20,J,L;D	L,L;W$16,J,R;C	R,(F)(L);W$24,J,L;D	L,L;W$8,J,R;C	R,(F)(L);W$28,J,L;D	L,L;W$12,J,R;C	R,(F)(L);D	G,L;W$4,J,J;C	J,(F)(L);A$8549570,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;A	32(F),J;AJ$1,E;u	a3;C	76a,L;W$16,L,R;D	R,R;C(J)(R),U;AJ$1,U;u	a2;M	U,a0;A	R,80a;A	F,E;A$2,H;A$8998563,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;A	32(E),J;A	80a,F;C(J)(F),U;A	E,F;C	76a,L;a0:W$4,L,R;D	R,R;C(J)(R),H;W$8,L,L;D	L,L;C(J)(L),K;D	U,G;A	F,E;A E,8a;T(H,K),16a;A G,24a;O ·gcasmFwdFn36964(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;A	32(F),H;M	E,a1
C	l1+12(FP),E
I$8,E,E;D	E,E;A$3,K;C	K,(H)(E);Q	a6;a1:
C	l1+12(FP),E
I$8,E,E;D	E,E;A$2,K;C	K,(H)(E);Q	a6;a2:A	·_consts+392(SB),L;C(J)(L),H;A	F,E;A$2,K;A$8841766,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11514(SB)
A	m+0(FP),J
C	40(J),L;M	L,a4;A	J,F;Q	a6;a3:A	·_consts+320(SB),K;C(J)(K),H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn7880(SB)
A	m+0(FP),K
C	40(K),G;V	G,a5;a4:
g(f)
a5:A	K,F;a6:C	76a,E;C	E,80(F)
g(f)

TEXT ·Fn816(SB),$48-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,H;D	H,H;C(G)(H),H;M	H,a2
C	K,l1+12(FP)
A	·_consts+16(SB),H;C(G)(H),H;P$15,H;u	a1;P$31,H;k	a0;A E,8a;O ·Fn11437(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a3;A	32(H),H;I$24,E,K;D	K,K;q	c,(H)(K);I$16,E,K;D	K,K;A$8100139987602767876,G;A	G,(H)(K);I$8,E,K;D	K,K;A	c,(H)(K);D	E,K;A$94489280513,G;A	G,(H)(K)
C	l1+12(FP),K
I$8,K,G;D	G,G;A$262,F;C	F,(H)(G);D	K,K;C	E,(H)(K)
g(f)
a0:I$8,K,E;D	E,E;A$2,H;C	H,(G)(E)
g(f)
a1:A E,8a;O ·Fn11437(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a3;A	32(H),H;I$16,E,K;D	K,K;A$7,G;C	G,(H)(K);I$8,E,K;D	K,K;A	c,(H)(K);D	E,K;A$94489280513,G;A	G,(H)(K);I$27,E,K;D	K,K;q	c,(H)(K)
C	l1+12(FP),K
I$8,K,G;D	G,G;A$262,F;C	F,(H)(G);D	K,K;C	E,(H)(K);A	·_consts+24(SB),K;C(H)(K),K;I$20,E,G;D	G,G;C	K,(H)(G);A	·_consts+32(SB),K;C(H)(K),K;I$23,E,E;D	E,E;C	K,(H)(E)
g(f)
a2:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;V	H,a4;a3:
g(f)
a4:
g(f)

TEXT ·Fn8171(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,88a;W$16,J,L;C	L,80(E);I$40,K,R;D	R,R;C(F)(R),F;M	F,a0;A	c,H;A$9022530,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;V	J,a7;Q	a5;a0:
C	H,l0+8(FP)
C	K,l1+12(FP)
C	L,92a;A	F,H;A	c,K;A	c,G;A E,8a;C H,16a;A K,24a;C G,32a;O ·gcasmFwdFn11225(SB);C 40a,E
A	m+0(FP),F
C	40(F),J;M	J,a5;A	32(F),J;AJ$1,E;u	a4
C	l1+12(FP),K
I$72,K,G;D	G,G;C(J)(G),H;V	H,a2;I$4,H,L;D	L,L;Z(J)(L),L;AK$6,L,a1;D	H,L;C(J)(L),R;W$1,R,U;C	U,(J)(L);P$1,R;k	a1;A	G,96a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),J
C	l1+12(FP),K
A	96a,G;A	E,F;a1:C	c,(J)(G);a2:I$64,K,G;D	G,G;Z(J)(G),L;V	L,a3;A	G,96a;I$56,K,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),J;A	96a,G;C	c,(J)(G)
C	l1+12(FP),K
A	E,F;a3:I$80,K,G;D	G,G;A	c,(J)(G);I$24,K,G;D	G,G;Z(J)(G),G;AI$1,G,a7;A	F,E
C	l0+8(FP),H
A E,8a;T(H,K),16a;O ·gcasmFwdFn8172(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a5;A	G,F;Q	a7;a4:
C	l1+12(FP),L
I$16,L,L;D	L,L;C(J)(L),L;C	92a,R;D	R,U;C	L,(J)(U);A	·_consts+400(SB),L;C(J)(L),H;A	F,E;A	c,K;A$9204256,G;A	R,F;A E,8a;C H,16a;A K,24a;T(G,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),J
C	40(J),L;V	L,a6;a5:
g(f)
a6:A	J,F;a7:C	88a,E;C	E,80(F)
g(f)

TEXT ·Fn8197(SB),$128-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,88a;W$32,J,G;C	G,80(E);W$4,J,L;D	L,L;A	L,112a;C	c,(F)(L);W$12,J,L;D	L,L;A	L,104a;C	c,(F)(L);I$16,H,L;D	L,L;I$28,H,R;D	R,R;C(F)(R),H;W$24,J,R;D	R,R;W$4,J,U;W$28,J,Y;D	Y,Y;W$12,J,S;D	G,X;W$8,J,J;C(F)(L),L;C	L,92a;C	U,(F)(R);C	S,(F)(Y);C	J,(F)(X);A$9511117,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;AJ$1,E;u	a5;A	32(F),J;C	92a,L;A$4128,R;W	R,L,R;D	R,R;C(J)(R),R;M	R,a0;A	F,E;A	c,H;A$9022530,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,a3;Q	a5;a0:W$4096,L,R;D	R,R;A	R,96a;C(J)(R),J;A$4168,R;W	R,L,H;P$0,J;AF	NE,J;D	J,G;A	F,E;A	c,K;A	c,F;A E,8a;T(H,K),16a;A G,24a;C F,32a;O ·gcasmFwdFn8176(SB);C 40a,E
A	m+0(FP),J
C	40(J),L;M	L,a3;AJ$1,E;k	a1;A	J,F;Q	a5;a1:A	32(J),L;A	96a,R;C(L)(R),R;C	88a,U;W$8,U,U;D	U,U;C(L)(U),U;A	112a,Y;C(L)(Y),G;A	104a,Y;C(L)(Y),F;I$20,R,H;I$20,U,K;A	J,E
C	l1+12(FP),J
A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn9189(SB);C 40a,E
A	m+0(FP),L
C	40(L),R;M	R,a3;AJ$3,E;u	a2;A	L,F;Q	a5;a2:A	L,E;A E,8a;O ·gcasmFwdFn11495(SB)
A	m+0(FP),H
C	40(H),K;V	K,a4;a3:
g(f)
a4:A	H,F;a5:C	88a,E;C	E,80(F)
g(f)

TEXT ·Fn8201(SB),$128-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,92a;W$32,J,L;C	L,100a;C	L,80(E);I$16,H,L;D	L,L;I$28,H,R;D	R,R;C(F)(R),H;W$16,J,R;D	R,R;W$8,J,U;W$16,J,G;C(F)(L),J;C	J,96a;C	U,(F)(R);A$8805266,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a3;AJ$1,E;u	a4;A	32(F),J;C	96a,L;A$4128,R;W	R,L,R;D	R,R;C(J)(R),H;V	H,a2;C	92a,U;W$8,U,Y;D	Y,Y;A(J)(Y),J;AI$63,J,a0;A	F,E;A$1,H;A$9434711,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),F
C	40(F),J;M	J,a3;Q	a4;a0:A	R,112a;A	Y,104a;A	F,E;A$10,K;A	c,G;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11214(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a3;A	32(J),L;V	E,a1;C	96a,R;A$4152,U;W	U,R,R;D	R,R;C(L)(R),R;C	100a,F;D	F,U;C	R,(L)(U);A	·_consts+40(SB),R;C(L)(R),H;A	J,E;A	c,K;A$9204232,G;A E,8a;C H,16a;A K,24a;T(G,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),J
C	40(J),L;M	L,a3;A	J,F;Q	a4;a1:A	112a,G;C(L)(G),H;A	104a,G;A(L)(G),K;A	J,E;A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn11227(SB);C 32a,E
A	m+0(FP),G
C	40(G),F;M	F,a3;A	32(G),H
C	l1+12(FP),K
I$8,K,K;D	K,K;P$0,E;A$2,E;A$3,F;w	NE,E,F,E;C	E,(H)(K);A	G,F;Q	a4;a2:A	F,E;A	c,H;A$9022530,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;V	J,a4;a3:
g(f)
a4:C	92a,E;C	E,80(F)
g(f)

TEXT ·Fn8431(SB),$80-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C	80(E),F;C	96(E),J;W	J,F,J;P$65536,J;AW	a0;O Hp16(SB);Q	a9;a0:
A	E,m+0(FP)
A	32(E),J;W$32,F,F;C	F,80(E);I$28,H,F;D	F,F;C(J)(F),F;M	F,a4;I$16,H,F;D	F,F;C(J)(F),F;W$56,F,L;D	L,L;C(J)(L),L;AJ$1,L;u	a3;W$104,F,G;D	G,G;C(J)(G),H;I$64,H,G;D	G,G;C(J)(G),G;I$8,G,G;D	G,G;C(J)(G),G;AA	56(E),(F,J);y	J,G;AE	a8;I	G<<4,F,G;AA(G),(G,z);A	Ty2(SB),F;y	F,G;k	a7
C	K,l1+12(FP)
A(z),K;O(K)
A	m+0(FP),K
C	40(K),G;M	G,a6;V	E,a5;A	32(K),H;I$8,E,G;D	G,G;C(H)(G),G;AN$65280,G;u	a2;s$255,G,G;P$10,G;k	a1;D	E,E;C(H)(E),E;I$17,E,G;D	G,G;Z(H)(G),G;I$8,E,E;V	G,a2;a1:D	E,G;C(H)(G),G;D	G,G;C(H)(G),F;I$1,F,F;C	F,(H)(G);a2:D	E,G;A(H)(G),G;I$8,E,E;D	E,E;C(H)(E),E
C	l1+12(FP),F
I$8,F,J;D	J,J;C	E,(H)(J);D	F,E;A	G,(H)(E);Q	a5;a3:A	c,H;A$9057933,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,a6;A	F,K;Q	a5;a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;M	K,a6;A	H,K;a5:C	80(K),E;I$32,E,E;C	E,80(K)
g(f)
a6:
g(f)
a7:A	G,E;A	F,H;A	Ty3(SB),K;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn8454(SB),$128-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	96(E),J;W	J,F,J;P$65536,J;AW	a0;O Hp16(SB);Q	af;a0:
A	E,m+0(FP)
C	F,64a;A	32(E),J;W$16,F,L;C	L,80(E);D	H,R;C(J)(R),U;W$88,U,Y;D	Y,Y;C(J)(Y),Y;M	Y,a1;I$16,U,F;D	F,F;C(J)(F),F;I$4,F,F;D	F,F;C(J)(F),F;D	L,R;C	F,(J)(R);A	c,H;A$8406734,K;A	L,G;A E,8a;T(H,K),16a;C G,24a;O ·Fn13876(SB)
A	m+0(FP),F
C	40(F),J;M	J,a4;A	c,E;Q	a5;a1:
C	H,l0+8(FP)
C	K,l1+12(FP)
C	G,l2+16(FP)
A	R,112a;C	Y,68a;W$84,U,F;D	F,F;C(J)(F),F;C	F,84a;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13579(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a4;M	E,a5;A	32(F),J;C	84a,L;AY$3,L,L;I	L<<2,L,L;C	68a,R;I	R,L,L;I$8,L,L;D	L,L;A	L,104a;C(J)(L),R;I$16,R,R;D	R,R
C	l1+12(FP),K
I$8,K,U;D	U,U;C(J)(R),R;A(J)(U),Y;CBNZ	Y,a2;C	R,80a;A	U,96a;A	F,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),J;A	96a,K;A(J)(K),Y
C	l1+12(FP),K
A	E,F;A	104a,L;C	80a,R;a2:I$64,R,U;D	U,U;C(J)(U),U;I$60,R,R;D	R,R;C(J)(R),R;AL	Y,R,R;I	R<<2,U,R;D	R,R;C(J)(R),R;AJ$1,R;u	a3;I	U,R,R;I$24,R,S;D	S,S;C(J)(S),S;P	S,K;u	aa;C	U,72a;A	Y,88a;Q	ab;a3:A	c,E;Q	a6;a4:A	c,E
C E,r0+24(FP)
g(f)
a5:C	64a,H;C	H,80(F)
C E,r0+24(FP)
g(f)
a6:M	E,a7;C(J)(L),L;A	112a,R;C	L,(J)(R);I$20,L,L;D	L,L;C(J)(L),L;I$60,L,L;D	L,L;C(J)(L),J;AA	56(F),(L,R);y	R,J;AE	a9;I	J<<4,L,J;AA(J),(E,z);A	Ty4(SB),H;y	H,E;k	a8;A(z),J;A	F,E
C	l0+8(FP),H
C	l2+16(FP),G
O(J)
A	m+0(FP),F
C	40(F),J;M	J,a4;Q	a5;a7:D	E,H;C(J)(L),K;C(J)(H),E;A	112a,H;C	K,(J)(H);Q	a5;a8:A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	R,E;Q	a6;ab:I$16,R,X;D	X,X;A(J)(X),X;y	X,Y;k	ac;V	S,ac;I$16,S,X;D	X,X;C(J)(X),G;I$16,K,X;D	X,X;C(J)(X),X;P	G,X;k	ac;C	R,76a;I$20,S,H;I$20,K,K;A	F,E;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;V	E,ae
C	l1+12(FP),K
A	104a,L;C	76a,R;C	72a,U;A	88a,Y;ac:I$12,R,R;D	R,R;C(J)(R),R;AJ$1,R;u	ad;I	U,R,R;I$24,R,S;D	S,S;C(J)(S),S;P	S,K;k	ab;Q	aa;ad:A	c,E;Q	a6;ae:
C	l1+12(FP),K
A	104a,L;C	76a,R;Q	aa;af:Q	af

TEXT ·Fn8502(SB),$144-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),Y;I$28,H,S;D	S,S;C(Y)(S),S;M	S,a3;I$16,H,S;D	S,S;C(Y)(S),S;W$68,S,X;D	X,X;W$80,S,d;D	d,d;Z(Y)(d),j;W$24,S,n;C(Y)(X),l;AI$2,j,a1;V	l,a0;W$72,S,j;D	j,j;C(Y)(j),j;I$8,j,j;A	c,H;Q	bj;a0:D	n,j;C	c,(Y)(j);Q	a5;a1:V	l,a2;W$72,S,j;D	j,j;C(Y)(j),j;I$8,j,j;A	c,H;Q	bf;a2:D	n,j;C	c,(Y)(j);Q	a5;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;M	H,a4
g(f)
a4:
g(f)
a5:D	n,j;C(Y)(X),n;C(Y)(j),l;C(Y)(d),v;AI$2,v,a7;P	n,l;AE	a6;W$72,S,r;D	r,r;C(Y)(r),r;I	l<<4,r,r;I$8,r,r;Q	bd;a6:A	c,H;Q	a9;a7:P	n,l;AE	a8;W$72,S,r;D	r,r;C(Y)(r),r;I	l<<5,r,r;I$8,r,r;Q	b8;a8:A	c,H;a9:V	H,az;A	·_consts+320(SB),n;C(Y)(n),n;M	n,az;C	S,100a;A	X,128a;A	d,120a;A	j,112a;Q	ab;aa:A	X,H;ab:D	H,S;C(Y)(S),S;D	S,S;C(Y)(S),K;C	K,96a;D	K,S;A	S,104a;C(Y)(S),X;I$1,X,X;C	X,(Y)(S);I$16,K,S;D	S,S;C(Y)(S),G;I$284,G,S;D	S,S;C(Y)(S),S;I$20,S,S;D	S,S;C(Y)(S),H;A	c,F;A	c,J;A	c,L;A	c,R;A	c,U;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;T(R,U),40a;O ·gcasmFwdFn12023(SB)
A	m+0(FP),E
C	40(E),Y;M	Y,a4;A	32(E),Y;A	104a,S;C(Y)(S),X;W$1,X,d;C	d,(Y)(S);P$1,X;u	ac;C	96a,H;I$4,H,S;D	S,S;C(Y)(S),S;A$-1008,X;AN	X,S;k	ad;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),Y;Q	ad;ac:C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),Y;ad:A	128a,S;C(Y)(S),X;A	112a,d;C(Y)(d),j;A	120a,n;C(Y)(n),l;AI$2,l,af;P	X,j;AT	ae;C	100a,v;Q	ap;ae:C	100a,v;W$72,v,r;D	r,r;C(Y)(r),r;I	j<<4,r,r;I$8,r,r;Q	b6;af:P	X,j;AT	ag;C	100a,v;Q	ap;ag:C	100a,v;W$72,v,r;D	r,r;C(Y)(r),r;I	j<<5,r,r;I$8,r,r;Q	ai;ah:I$32,r,r;ai:D	r,AG;Z(Y)(AG),AG;M	AG,aj;I$1,j,j;P	j,X;k	ah;Q	ap;aj:P	X,j;AE	ap;W$1,X,r;AI$2,l,ak;P	r,j;u	ao;W$72,v,l;D	l,l;C(Y)(l),l;I	j<<4,l,l;I$24,l,l;I$1,j,j;Q	b3;ak:P	r,j;u	ao;W$72,v,l;D	l,l;C(Y)(l),l;I	j<<5,l,l;I$40,l,l;I$1,j,j;Q	am;al:I$32,l,l;am:D	l,r;Z(Y)(r),r;M	r,an;I$1,j,j;P	j,X;k	al;Q	ao;an:A	j,X;ao:C	X,(Y)(d);ap:C(Y)(S),X;C(Y)(d),j;C(Y)(n),l;AI$2,l,ar;P	X,j;AT	aq;A	c,X;Q	ay;aq:W$72,v,r;D	r,r;C(Y)(r),r;I	j<<4,r,r;I$8,r,r;Q	b1;ar:P	X,j;AT	as;A	c,X;Q	ay;as:W$72,v,r;D	r,r;C(Y)(r),r;I	j<<5,r,r;I$8,r,r;Q	au;at:I$32,r,r;au:D	r,AG;Z(Y)(AG),AG;M	AG,av;I$1,j,j;P	j,X;k	at;A	c,X;Q	ay;av:P	X,j;AT	aw;A	c,X;Q	ay;aw:W$72,v,X;D	X,X;C(Y)(X),X;AI$2,l,ax;I	j<<4,X,X;Q	ay;ax:I	j<<5,X,X;ay:V	X,az;A	·_consts+320(SB),j;C(Y)(j),j;V	j,aa;az:
g(f)
b0:I$16,r,r;b1:D	r,AG;Z(Y)(AG),AG;M	AG,av;I$1,j,j;P	j,X;k	b0;A	c,X;Q	ay;b2:I$16,l,l;b3:D	l,r;Z(Y)(r),r;M	r,b4;I$1,j,j;P	j,X;k	b2;Q	ao;b4:A	j,X;Q	ao;b5:I$16,r,r;b6:D	r,AG;Z(Y)(AG),AG;M	AG,aj;I$1,j,j;P	j,X;k	b5;Q	ap;b7:I$32,r,r;b8:D	r,AG;Z(Y)(AG),AG;M	AG,b9;I$1,l,l;P	l,n;k	b7;A	c,H;Q	a9;b9:P	n,l;AT	ba;A	c,H;Q	a9;ba:W$72,S,n;D	n,n;C(Y)(n),n;AI$2,v,bb;I	l<<4,n,H;Q	a9;bb:I	l<<5,n,H;Q	a9;bc:I$16,r,r;bd:D	r,AG;Z(Y)(AG),AG;M	AG,b9;I$1,l,l;P	l,n;k	bc;A	c,H;Q	a9;be:I$32,j,j;A	v,H;bf:D	j,v;Z(Y)(v),v;M	v,bg;I$1,H,v;P	v,l;k	be;Q	bh;bg:D	n,j;C	H,(Y)(j);Q	a5;bh:A	l,H;Q	bg;bi:I$16,j,j;A	v,H;bj:D	j,v;Z(Y)(v),v;M	v,bg;I$1,H,v;P	v,l;k	bi;Q	bh

TEXT ·Fn8503(SB),$144-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),Y;I$28,H,S;D	S,S;C(Y)(S),S;M	S,a3;I$16,H,S;D	S,S;C(Y)(S),S;W$68,S,X;D	X,X;W$80,S,d;D	d,d;Z(Y)(d),j;W$24,S,n;C(Y)(X),l;AI$2,j,a1;V	l,a0;W$72,S,j;D	j,j;C(Y)(j),j;I$8,j,j;A	c,H;Q	bj;a0:D	n,j;C	c,(Y)(j);Q	a5;a1:V	l,a2;W$72,S,j;D	j,j;C(Y)(j),j;I$8,j,j;A	c,H;Q	bf;a2:D	n,j;C	c,(Y)(j);Q	a5;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;M	H,a4
g(f)
a4:
g(f)
a5:D	n,j;C(Y)(X),n;C(Y)(j),l;C(Y)(d),v;AI$2,v,a7;P	n,l;AE	a6;W$72,S,r;D	r,r;C(Y)(r),r;I	l<<4,r,r;I$8,r,r;Q	bd;a6:A	c,H;Q	a9;a7:P	n,l;AE	a8;W$72,S,r;D	r,r;C(Y)(r),r;I	l<<5,r,r;I$8,r,r;Q	b8;a8:A	c,H;a9:V	H,az;A	·_consts+320(SB),n;C(Y)(n),n;M	n,az;C	S,100a;A	X,128a;A	d,120a;A	j,112a;Q	ab;aa:A	X,H;ab:D	H,S;C(Y)(S),S;D	S,S;C(Y)(S),K;C	K,96a;D	K,S;A	S,104a;C(Y)(S),X;I$1,X,X;C	X,(Y)(S);I$16,K,S;D	S,S;C(Y)(S),G;I$284,G,S;D	S,S;C(Y)(S),S;I$16,S,S;D	S,S;C(Y)(S),H;A	c,F;A	c,J;A	c,L;A	c,R;A	c,U;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;T(R,U),40a;O ·gcasmFwdFn12023(SB)
A	m+0(FP),E
C	40(E),Y;M	Y,a4;A	32(E),Y;A	104a,S;C(Y)(S),X;W$1,X,d;C	d,(Y)(S);P$1,X;u	ac;C	96a,H;I$4,H,S;D	S,S;C(Y)(S),S;A$-1008,X;AN	X,S;k	ad;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),Y;Q	ad;ac:C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),Y;ad:A	128a,S;C(Y)(S),X;A	112a,d;C(Y)(d),j;A	120a,n;C(Y)(n),l;AI$2,l,af;P	X,j;AT	ae;C	100a,v;Q	ap;ae:C	100a,v;W$72,v,r;D	r,r;C(Y)(r),r;I	j<<4,r,r;I$8,r,r;Q	b6;af:P	X,j;AT	ag;C	100a,v;Q	ap;ag:C	100a,v;W$72,v,r;D	r,r;C(Y)(r),r;I	j<<5,r,r;I$8,r,r;Q	ai;ah:I$32,r,r;ai:D	r,AG;Z(Y)(AG),AG;M	AG,aj;I$1,j,j;P	j,X;k	ah;Q	ap;aj:P	X,j;AE	ap;W$1,X,r;AI$2,l,ak;P	r,j;u	ao;W$72,v,l;D	l,l;C(Y)(l),l;I	j<<4,l,l;I$24,l,l;I$1,j,j;Q	b3;ak:P	r,j;u	ao;W$72,v,l;D	l,l;C(Y)(l),l;I	j<<5,l,l;I$40,l,l;I$1,j,j;Q	am;al:I$32,l,l;am:D	l,r;Z(Y)(r),r;M	r,an;I$1,j,j;P	j,X;k	al;Q	ao;an:A	j,X;ao:C	X,(Y)(d);ap:C(Y)(S),X;C(Y)(d),j;C(Y)(n),l;AI$2,l,ar;P	X,j;AT	aq;A	c,X;Q	ay;aq:W$72,v,r;D	r,r;C(Y)(r),r;I	j<<4,r,r;I$8,r,r;Q	b1;ar:P	X,j;AT	as;A	c,X;Q	ay;as:W$72,v,r;D	r,r;C(Y)(r),r;I	j<<5,r,r;I$8,r,r;Q	au;at:I$32,r,r;au:D	r,AG;Z(Y)(AG),AG;M	AG,av;I$1,j,j;P	j,X;k	at;A	c,X;Q	ay;av:P	X,j;AT	aw;A	c,X;Q	ay;aw:W$72,v,X;D	X,X;C(Y)(X),X;AI$2,l,ax;I	j<<4,X,X;Q	ay;ax:I	j<<5,X,X;ay:V	X,az;A	·_consts+320(SB),j;C(Y)(j),j;V	j,aa;az:
g(f)
b0:I$16,r,r;b1:D	r,AG;Z(Y)(AG),AG;M	AG,av;I$1,j,j;P	j,X;k	b0;A	c,X;Q	ay;b2:I$16,l,l;b3:D	l,r;Z(Y)(r),r;M	r,b4;I$1,j,j;P	j,X;k	b2;Q	ao;b4:A	j,X;Q	ao;b5:I$16,r,r;b6:D	r,AG;Z(Y)(AG),AG;M	AG,aj;I$1,j,j;P	j,X;k	b5;Q	ap;b7:I$32,r,r;b8:D	r,AG;Z(Y)(AG),AG;M	AG,b9;I$1,l,l;P	l,n;k	b7;A	c,H;Q	a9;b9:P	n,l;AT	ba;A	c,H;Q	a9;ba:W$72,S,n;D	n,n;C(Y)(n),n;AI$2,v,bb;I	l<<4,n,H;Q	a9;bb:I	l<<5,n,H;Q	a9;bc:I$16,r,r;bd:D	r,AG;Z(Y)(AG),AG;M	AG,b9;I$1,l,l;P	l,n;k	bc;A	c,H;Q	a9;be:I$32,j,j;A	v,H;bf:D	j,v;Z(Y)(v),v;M	v,bg;I$1,H,v;P	v,l;k	be;Q	bh;bg:D	n,j;C	H,(Y)(j);Q	a5;bh:A	l,H;Q	bg;bi:I$16,j,j;A	v,H;bj:D	j,v;Z(Y)(v),v;M	v,bg;I$1,H,v;P	v,l;k	bi;Q	bh

TEXT ·Fn8745(SB),$64-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;I$24,H,G;D	G,G;C(K)(G),F;V	F,a0;A	G,48a;A	c,F;A	c,J;Q	a7;a0:I$20,H,G;D	G,G;C(K)(G),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K
C	l0+8(FP),H
I$12,H,G;D	G,G;C(K)(G),G;V	G,a2;D	G,F;C(K)(F),J;W$1,J,L;C	L,(K)(F);P$1,J;u	a1;I$4,G,F;D	F,F;C(K)(F),K;A$-1008,F;AN	F,K;k	a2;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5
C	l0+8(FP),H
Q	a2;a1:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5
C	l0+8(FP),H
a2:A E,8a;C H,16a;O ·gcasmFwdFn11603(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K
C	l0+8(FP),G
I$16,G,F;D	F,F;C(K)(F),H;V	H,a4;A	F,48a;D	H,J;C(K)(J),L;W$1,L,R;C	R,(K)(J);P$1,L;u	a3;I$4,H,J;D	J,J;C(K)(J),J;A$-1008,L;AN	L,J;k	a4;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),K
C	40(K),G;M	G,a5;A	32(K),K
C	l0+8(FP),G
A	48a,F;Q	a4;a3:A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),K
C	40(K),G;M	G,a5;A	32(K),K
C	l0+8(FP),G
A	48a,F;a4:C	c,(K)(F);I$8,G,E;D	E,E;A	c,(K)(E);D	G,E;A	c,(K)(E)
g(f)
a5:
g(f)
a6:C	44a,L;I$16,L,L
C	l0+8(FP),H
A	L,F;A	G,J;a7:C	F,44a;C	J,40a;I$20,H,G;D	G,G;C(K)(G),K;I	K,F,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K;C	40a,G;I$1,G,G;A	48a,F;C(K)(F),J;P	G,J;AQ	a6
C	l0+8(FP),H
Q	a0

TEXT ·Fn8787(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,72a;W$272,F,J;C	J,80(E);I$28,H,L;D	L,L;C(G)(L),G;V	G,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),K;V	K,a7;Q	a4;a0:
C	K,l1+12(FP)
C	J,88a;W$256,F,H;C	H,92a;A$256,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn14095(SB);C 24a,E;V	E,a3
A	m+0(FP),E
A	32(E),G;A	·_consts+304(SB),F;A	·_consts+408(SB),J;C(G)(F),F;C(G)(J),L;M	L,a1;A$28255024,L;C	L,(G)(J);a1:C	F,76a;P$76,F;Ad	a2;A	c,F;a2:A	·_consts+416(SB),J;I	F<<1,J,F;D	F,F;AB(G)(F),F;I$20,L,J;D	J,J;C(G)(J),K;A$26781896,G;I	F,G,H;A E,8a;T(H,K),16a;O ·gcasmFwdFn37851(SB);C 24a,E
A	m+0(FP),G
A	32(G),F;C	72a,J;W$268,J,J;D	J,J;C	E,(F)(J);C	88a,J;D	J,L;C	76a,R;C	R,(F)(L);A	G,E;A	c,H;A$2,K;A$8631530,G;A	J,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),G
C	40(G),F;M	F,a4;A	32(G),E
C	l1+12(FP),H
I$8,H,H;D	H,H;A$2,K;C	K,(E)(H);A	G,H;Q	a7;a3:
A	m+0(FP),E
C	92a,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,84a;I$28,E,K;s$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;V	G,a5;a4:
g(f)
a5:A	32(K),F;I$16,E,J;D	J,J;C	84a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$94489280513,L;A	L,(F)(J);V	G,a6;C	E,80a;A	F,96a;I$20,E,H;A	K,E;C	92a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	80a,E
A	m+0(FP),K
C	84a,G;A	96a,F;a6:
C	l1+12(FP),H
I$8,H,J;D	J,J;A$262,L;C	L,(F)(J);D	H,H;C	E,(F)(H);I	G,E,E;I$20,E,E;D	E,E;q	c,(F)(E);A	K,H;a7:C	72a,E;C	E,80(H)
g(f)

TEXT ·Fn8806(SB),$96-36
N
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),K
C l2+24(FP),G
C l3+28(FP),F
C l4+32(FP),J
q(E),Af;s$3,K,L;V	L,a5
A	K,l1+16(FP)
C	F,l3+28(FP)
C	J,l4+32(FP)
A	32(E),R;V	F,a1
C	H,l0+8(FP)
C	L,76a;D	F,G;C(R)(G),G;I$24,G,U;D	U,U;C(R)(U),R;V	R,a0;A	G,H;A	c,K;A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn11616(SB)
A	m+0(FP),E
C	40(E),G;M	G,a6;A	32(E),R
C	l0+8(FP),H
A	l1+16(FP),K
C	76a,L;Q	a1;a0:C	G,84a;I$8,G,H;A E,8a;C H,16a;O ·gcasmFwdFn13804(SB)
A	m+0(FP),E
C	40(E),K;M	K,a6;A	32(E),R;C	84a,J;I$16,J,L;D	L,L;A$4,U;C	U,(R)(L);I$8,J,J;D	J,J;A	c,(R)(J)
C	l0+8(FP),H
A	l1+16(FP),K
C	76a,L;a1:A	·_consts+424(SB),J;I	L<<2,J,J;D	J,J;C(R)(J),J;s$4,K,L;AL	L,J,G;A$6,K;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn11214(SB);C 32a,E
A	m+0(FP),J
C	40(J),L;M	L,a6;A	32(J),G;V	E,a4
C	l3+28(FP),E
V	E,a3
A	l1+16(FP),H
CBZ	H,a3;A	·_consts+304(SB),F;C(G)(F),F;P$6,F;k	a3;D	E,F;C(G)(F),H;I$24,H,F;D	F,F;C(G)(F),G;V	G,a2;A	J,E;A$1,K;A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn11616(SB)
A	m+0(FP),G
C	40(G),F;M	F,a6;A	32(G),G;Q	a3;a2:C	H,80a;I$8,H,H;A	J,E;A E,8a;C H,16a;O ·gcasmFwdFn13804(SB)
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),G;C	80a,E;I$16,E,H;D	H,H;A$4,K;C	K,(G)(H);I$8,E,E;D	E,E;A$1,H;A	H,(G)(E);a3:
C	l4+32(FP),E
I$8,E,E;D	E,E;A$2,H;C	H,(G)(E)
g(f)
a4:
C	l4+32(FP),E
I$8,E,E;D	E,E;A$3,H;C	H,(G)(E)
g(f)
a5:A	G,H;A$9243089,K;A	c,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11511(SB)
A	m+0(FP),F
C	40(F),F;V	F,a7;a6:
g(f)
a7:
g(f)

TEXT ·Fn8891(SB),$144-36
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C l3+20(FP),F
C l4+24(FP),J
C l5+28(FP),L
A	32(E),U;C	80(E),Y;C	Y,104a;W$16,Y,S;C	S,80(E);W$4,Y,S;D	S,S;A	S,128a;C	c,(U)(S);I$8,K,X;D	X,X;D	G,d;C(U)(X),X;C(U)(d),j;V	j,a0
C	H,l0+8(FP)
C	F,l3+20(FP)
C	L,l5+28(FP)
C	X,108a;A	d,120a;Q	a9;a0:A	c,K;a1:AI$1,L,a3;C	K,112a;I$80,H,S;D	S,S;AB(U)(S),U;W$4,Y,L;s$1,U,R;A	H,K;A	F,G;A	c,F;A	c,J;A	X,H;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;C R,40a;O ·gcasmFwdFn8892(SB);C 48a,E
A	m+0(FP),U
C	40(U),Y;M	Y,a7;V	E,a2;C	112a,E;M	E,a6;A	U,E;C	104a,Y;A	c,H;Q	a5;a2:A	32(U),H;A	U,E
C	l4+24(FP),J
C	104a,Y;A	128a,S;A	H,U;a3:M	J,a4;A$2,H;Q	a5;a4:C(U)(S),H;D	J,K;C	H,(U)(K);A$2,H;a5:C	Y,80(E);A	H,E
C E,r0+32(FP)
g(f)
a6:A	E,H;A	U,E;A E,8a;C H,16a;O ·gcasmFwdFn11124(SB)
A	m+0(FP),K
C	40(K),G;M	G,a7;A	K,E;C	104a,Y;A	c,H;Q	a5;a7:A	c,E
C E,r0+32(FP)
g(f)
a8:
C	l0+8(FP),H
C	l3+20(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
C	104a,Y;C	108a,X;A	120a,d;A	S,j;A	128a,S;a9:I$4,j,n;D	n,n;C(U)(n),n;V	n,aa;D	j,l;C(U)(l),l;D	n,v;C	l,(U)(v);Q	ab;aa:D	j,l;I$8,j,v;D	v,v;C(U)(l),l;C(U)(v),v;V	v,ab;D	v,v;C	l,(U)(v);ab:M	l,ac;I$8,j,l;D	l,l;C(U)(l),l;V	l,ad;ac:I$4,l,l;D	l,l;C	n,(U)(l);ad:C	j,116a;I$8,j,S;D	S,S;C	c,(U)(S);D	j,S;A	c,(U)(S);I$12,j,S;D	S,S;C(U)(S),S;I$16,j,d;D	d,d;C(U)(d),J;I$80,H,d;D	d,d;AB(U)(d),U;W$4,Y,L;s$1,U,R;A	H,K;A	F,G;A	S,F;A	X,H;A E,8a;T(H,K),16a;T(G,F),24a;T(J,L),32a;C R,40a;O ·gcasmFwdFn8892(SB);C 48a,E
A	m+0(FP),U
C	40(U),Y;M	Y,a7;M	E,ae;A	U,E;C	116a,H;A E,8a;C H,16a;O ·gcasmFwdFn11124(SB)
A	m+0(FP),E
C	40(E),K;M	K,a7;A	32(E),U;A	120a,Y;C(U)(Y),S;M	S,a8
C	l0+8(FP),H
C	l3+20(FP),F
C	l4+24(FP),J
C	l5+28(FP),L
C	104a,Y;A	128a,S;C	108a,X;C	116a,K;Q	a1;ae:C	116a,E;Q	a6

TEXT ·Fn8914(SB),$112-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;I$28,H,R;D	R,R;C(L)(R),R;V	R,a5
C	K,l1+12(FP)
I$56,H,U;D	U,U;Z(L)(U),U;I$48,H,Y;P$6,U;k	a0;D	Y,U;C(L)(U),U;Q	a1;a0:
C	H,l0+8(FP)
C	R,96a;C	Y,100a;A	Y,H;A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a7;V	E,a4;A	32(G),L
C	l0+8(FP),H
C	l1+12(FP),K
C	96a,R;C	100a,Y;A	E,U;A	G,E;a1:I$27,H,S;D	S,S;Z(L)(S),S;AI$3,S,a2;P$1,R;A$1,L;w	NE,R,L,L;A$10,H;A	c,K;Q	a6;a2:I$16,U,Y;D	Y,Y;C(L)(Y),K;I$20,U,L;W$1,R,F;I$64,H,U;P$1,R;w	NE,U,c,G;A	L,H;A$1,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn8915(SB);C 40a,E
A	m+0(FP),L
C	40(L),R;M	R,a7;V	E,a3;A	32(L),H
C	l1+12(FP),K
D	K,G;C	E,(H)(G);I$4,E,E;D	E,E;C(H)(E),E;s$64,E,E;I$8,K,K;D	K,K;P$0,E;A$6,E;A$262,G;w	NE,E,G,E;C	E,(H)(K);a3:
g(f)
a4:A	G,E;A$9,H;A$1,L;A$4,K;C	100a,Y;Q	a6;a5:A$1,H;A$-1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;M	G,a7;A$1,H;A	c,L;A	c,K;A	c,Y;a6:A	c,G;A	K,F;A	Y,J;A	L,K;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;M	L,a7
g(f)
a7:
g(f)

TEXT ·Fn8999(SB),$96-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),J;C	80(E),L;C	L,68a;W$32,L,F;C	F,80(E);I$24,H,R;D	R,R;C(J)(R),H;V	H,a1;C	F,76a;A$8940735,K;A$27,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn13251(SB);C 32a,E
A	m+0(FP),F
A	32(F),J;M	E,a0;A	F,E;C	76a,F;C	68a,L;Q	a1;a0:I$8,E,L;D	L,L;Z(J)(L),L;P$6,L;u	a2;A	F,E;C	76a,F;C	68a,L;a1:W$28,L,L;D	L,L;A$8707918,R;C	R,(J)(L);D	F,L;A$8393774,R;C	R,(J)(L);A	c,H;A$2,K;A$8718192,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),L;M	L,a6;Q	a8;a2:D	E,L;C(J)(L),L;I$4,L,R;D	R,R;A	R,80a;Z(J)(R),U;AK$6,U,a3;D	L,U;C(J)(U),Y;I$1,Y,Y;C	Y,(J)(U);a3:C	L,72a;C	68a,R;W$16,R,U;D	U,U;A$8393774,Y;C	Y,(J)(U);W$12,R,U;D	U,U;I$20,L,L;C	L,(J)(U);W$16,R,J;A	F,E;A	c,H;A$2,K;A$8718192,G;A	J,F;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),E
C	40(E),J;M	J,a6;A	32(E),K;A	80a,G;Z(K)(G),G;AI$6,G,a4;A	E,J;Q	a8;a4:C	72a,H;D	H,G;C(K)(G),F;W$1,F,J;C	J,(K)(G);P$1,F;u	a5;A	E,J;Q	a8;a5:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),K
C	40(K),G;V	G,a7;a6:
g(f)
a7:A	K,J;a8:C	68a,E;C	E,80(J)
g(f)

TEXT ·Fn9041(SB),$80-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;I$28,H,R;D	R,R;C(L)(R),R;P$1,R;k	a1;A	·_consts+432(SB),R;I$56,H,U;D	U,U;Z(L)(U),U;I$48,H,J;C(L)(R),R;P$8,U;k	a3;D	J,U;C(L)(U),U;V	R,a5;I$16,U,Y;D	Y,Y;C(L)(Y),Y;P	R,Y;u	a5;I$16,R,S;D	S,S;Z(L)(S),S;AI$0,S,a6;I$312,Y,S;D	S,S;C(L)(S),S;V	S,a0;I$328,Y,Y;D	Y,Y;C(L)(Y),Y;W$1,S,S;Q	a9;a0:A	c,S;Q	a7;a1:A$1,H;A	H,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;M	G,a2;A$1,H;A	c,K;A	c,G;A	c,F;A	c,J;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;M	L,a2
g(f)
a2:
g(f)
a3:M	R,a4;A$9,H;A$1,K;A	c,G;A$18,F;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;M	L,a2
g(f)
a4:I$4,R,R;D	R,R;C(L)(R),L;I$20,L,G;A$3,H;A$1,K;A	c,F;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;M	L,a2
g(f)
a5:I$16,H,E;D	E,E;C(L)(E),E;W$48,E,E;D	E,E;C(L)(E),E;W$8,U,H;D	H,H;C(L)(H),H;D	E,E;W$1,H,H;C	H,H;s$31,H,H;Aj	H,E,E;s$1,E,E;I$8,K,H;D	H,H;P$0,E;A$3,E;A$2,K;w	NE,E,K,E;C	E,(L)(H)
g(f)
a6:I$8,Y,Y;D	Y,Y;C(L)(Y),Y;P	R,Y;AF	EQ,S;u	a7;M	Y,a6;a7:V	S,a3;Q	a5;a8:I$4,Y,Y;W$1,S,S;a9:D	Y,X;C(L)(X),X;P	R,X;AF	EQ,X;u	aa;M	S,a8;A	X,S;Q	a7;aa:A	X,S;Q	a7

TEXT ·Fn9056(SB),$96-12
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;W$8,H,F;D	F,F;W$56,H,J;C	J,72a;C(G)(F),L;V	L,a3;C	L,76a;C	c,(G)(F);I$164,L,F;D	F,F;A	F,80a;C(G)(F),H;D	J,G;ROR$3,G,K;A E,8a;C H,16a;A K,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a6;A	32(E),K;A	80a,G;C(K)(G),H;I$24,H,F;D	F,F;C(K)(F),K;V	K,a0
C	l0+8(FP),H
Q	a3;a0:A E,8a;C H,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),K;M	K,a6;A	32(E),K;C	76a,G;I$80,G,G;D	G,G;Z(K)(G),G;A	80a,F;C(K)(F),H;AI$0,G,a1;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;Q	a2;a1:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),K;M	K,a6;A	32(E),K;a2:A	80a,G;C	c,(K)(G)
C	l0+8(FP),H
a3:W$40,H,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),K;M	K,a6;A	32(E),K;C	72a,G;D	G,G;C(K)(G),G;V	G,a4;I$8,G,F;D	F,F;C(K)(F),J;W$1,J,L;C	L,(K)(F);I$8,G,H;P$1,J;u	a5;I$12,G,G;D	G,G;C(K)(G),K;A$-1008,G;AN	G,K;k	a4;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),K;M	K,a6;a4:
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn13600(SB)
A	m+0(FP),K
C	40(K),K;M	K,a6
g(f)
a5:A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),K;M	K,a6
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn13600(SB)
A	m+0(FP),K
C	40(K),K;V	K,a7;a6:
g(f)
a7:
g(f)

TEXT ·Fn9084(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,80a;W$16,J,L;C	L,80(E);I$28,H,L;D	L,L;C(F)(L),L;P$1,L;k	a4
C	K,l1+12(FP)
I$56,H,L;D	L,L;Z(F)(L),L;s$254,L,L;I$48,H,H;P$4,L;k	a0;W$4,J,G;D	G,G;C	H,(F)(G);Q	a1;a0:C	H,84a;W$4,J,K;A$1,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11530(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;V	E,a3;A	32(F),K;C	80a,G;W$4,G,J;D	J,J;C(K)(J),H;A	F,E;A	G,J;A	K,F
C	l1+12(FP),K
a1:I$8,H,G;D	G,G;Z(F)(G),G;P$4,G;u	a2;D	H,H;t(F)(H),F0;I$8,K,H;D	H,H;A$5,G;C	G,(F)(H);D	K,H;FRINTPD	F0,F0;t	F0,(F)(H);Q	a6;a2:A E,8a;C H,16a;O ·gcasmFwdFn13654(SB);t 24a,F0
A	m+0(FP),K
C	40(K),G;M	G,a7;A	32(K),E
C	l1+12(FP),H
I$8,H,G;D	G,G;A$5,F;C	F,(E)(G);D	H,H;t	F0,(E)(H);A	K,E;C	80a,J;Q	a6;a3:A	F,E;A$9,H;A$1,K;A$22,G;C	84a,F;Q	a5;a4:A$1,H;A	H,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;M	G,a7;A$1,H;A	c,K;A	c,G;A	c,F;a5:A	F,J;A	G,F;A	c,G;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),R;M	R,a7;A	L,E;C	80a,J;a6:C	J,80(E)
g(f)
a7:
g(f)

TEXT ·Fn9085(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,80a;W$16,J,L;C	L,80(E);I$28,H,L;D	L,L;C(F)(L),L;P$1,L;k	a4
C	K,l1+12(FP)
I$56,H,L;D	L,L;Z(F)(L),L;s$254,L,L;I$48,H,H;P$4,L;k	a0;W$4,J,G;D	G,G;C	H,(F)(G);Q	a1;a0:C	H,84a;W$4,J,K;A$1,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11530(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,a7;V	E,a3;A	32(F),K;C	80a,G;W$4,G,J;D	J,J;C(K)(J),H;A	F,E;A	G,J;A	K,F
C	l1+12(FP),K
a1:I$8,H,G;D	G,G;Z(F)(G),G;P$4,G;u	a2;D	H,H;t(F)(H),F0;I$8,K,H;D	H,H;A$5,G;C	G,(F)(H);D	K,H;FRINTMD	F0,F0;t	F0,(F)(H);Q	a6;a2:A E,8a;C H,16a;O ·gcasmFwdFn13654(SB);t 24a,F0
A	m+0(FP),K
C	40(K),G;M	G,a7;A	32(K),E
C	l1+12(FP),H
I$8,H,G;D	G,G;A$5,F;C	F,(E)(G);D	H,H;t	F0,(E)(H);A	K,E;C	80a,J;Q	a6;a3:A	F,E;A$9,H;A$1,K;A$22,G;C	84a,F;Q	a5;a4:A$1,H;A	H,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;M	G,a7;A$1,H;A	c,K;A	c,G;A	c,F;a5:A	F,J;A	G,F;A	c,G;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),R;M	R,a7;A	L,E;C	80a,J;a6:C	J,80(E)
g(f)
a7:
g(f)

TEXT ·Fn9223(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),L;I$28,H,R;D	R,R;C(L)(R),R;P$2,R;AE	a7;M	R,a0;A	c,G;Q	a2;a0:I$56,H,R;D	R,R;Z(L)(R),R;I$48,H,U;P$7,R;k	a1;D	U,G;C(L)(G),G;Q	a2;a1:P$1,R;k	a6;A	c,G;a2:
C	K,l1+12(FP)
A	·_consts+440(SB),F;C(L)(F),F;M	F,a3;C	G,84a;A E,8a;O ·gcasmFwdFn11243(SB);C 16a,E
A	m+0(FP),H
C	40(H),K;M	K,a9;A	32(H),L;A	·_consts+440(SB),G;C	E,(L)(G)
C	l1+12(FP),K
C	84a,G;A	E,F;A	H,E;a3:V	G,a4;C	F,80a;A	F,H;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn9216(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a9;AJ$1,E;u	a5;A	32(G),L
C	l1+12(FP),K
C	80a,F;a4:I$24,F,E;D	E,E;C(L)(E),H;I$8,K,G;D	G,G;A$265,F;C	F,(L)(G);D	K,K;C	H,(L)(K);C(L)(E),E;D	E,E;C(L)(E),H;I$1,H,H;C	H,(L)(E);a5:
g(f)
a6:A$9,H;A$1,K;A$7,G;Q	a8;a7:A	c,H;A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;M	G,a9;A$1,H;A	c,K;A	c,G;A	c,U;a8:A	G,F;A	U,J;A	c,G;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;M	L,a9
g(f)
a9:
g(f)

TEXT ·Fn9269(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;C	80(E),F;C	F,76a;W$16,F,J;C	J,84a;C	J,80(E);D	K,L;I$8,K,R;D	R,R;Z(G)(R),U;C(G)(L),L;P$6,U;k	a0;A	K,J;Q	a3;a0:D	J,U;C	L,(G)(U);C(G)(R),R;W$8,F,Y;D	Y,Y;C	R,(G)(Y);I$4,K,S;D	S,S;C(G)(S),S;W$12,F,X;D	X,X;C	S,(G)(X);AN$65280,R;u	a1;D	L,L;C(G)(L),S;I$1,S,S;C	S,(G)(L);Z(G)(Y),R;a1:s$255,R,L;P$6,L;k	a2;C(G)(U),L;Q	a3;a2:A	J,H;A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11532(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a6;V	E,a4;A	E,L;C	84a,J;A	G,E;a3:C	J,80a;A	L,H;A E,8a;C H,16a;O ·gcasmFwdFn13713(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;M	G,a6;A	32(K),G
C	l0+8(FP),F
D	F,J;C	E,(G)(J);I$4,E,J;D	J,J;C(G)(J),J;s$64,J,J;I$8,F,F;D	F,F;P$0,J;A$6,J;A$262,L;w	NE,J,L,J;C	J,(G)(F);C	80a,G;C	84a,F;P	F,G;k	a7;Q	a5;a4:A	G,E;A$1,H;A$4,K;C	84a,G;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11508(SB)
A	m+0(FP),E
C	40(E),F;M	F,a6;A	E,K;C	84a,G;a5:A	K,E;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),K
C	40(K),G;V	G,a7;a6:
g(f)
a7:C	76a,E;C	E,80(K)
g(f)

TEXT ·Fn9289(SB),$96-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),G;I$28,H,F;D	F,F;C(G)(F),F;P$2,F;k	a9
C	K,l1+12(FP)
I$56,H,F;D	F,F;Z(G)(F),F;I$48,H,J;P$6,F;k	a0;D	J,F;C(G)(F),F;Q	a1;a0:
C	H,l0+8(FP)
C	J,84a;A	J,H;A$1,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,ab;V	E,a7;A	32(G),F
C	l0+8(FP),H
C	l1+12(FP),K
A	F,G;A	E,F
A	m+0(FP),E
a1:I$72,H,J;D	J,J;Z(G)(J),J;I$64,H,H;P$6,J;k	a2;D	H,E;C(G)(E),E;Q	a3;a2:C	H,76a;C	F,80a;A$2,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,ab;V	E,a6;A	32(G),G
C	l1+12(FP),K
C	80a,F;a3:I$16,F,H;D	H,H;C(G)(H),H;I$16,E,J;D	J,J;C(G)(J),J;P	H,J;AQ	a5;V	J,a4;I	H,F,H;W	J,H,H;I$20,H,H;I$20,E,E;Q	af;a4:A	c,E;Q	ad;a5:A$2,E;Q	ac;a6:A$2,E;C	76a,H;Q	a8;a7:A$1,E;C	84a,H;a8:A$9,K;A$4,F;Q	aa;a9:A$2,H;A	H,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),G;M	G,ab;A	E,G;A$1,K;A	c,E;A	c,F;A	c,H;aa:A	H,J;A	K,H;A	E,K;A	G,E;A	c,G;A E,8a;T(H,K),16a;T(G,F),24a;C J,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),L
C	40(L),L;M	L,ab
g(f)
ab:
g(f)
ac:I$8,K,H;D	H,H;C	E,(G)(H)
g(f)
ad:P$0,E;A$2,H;A$3,F;w	NE,H,F,E;Q	ac;ae:W$1,J,J;I$1,H,H;I$1,E,E;af:D	H,F;Z(G)(F),F;D	E,L;Z(G)(L),L;P	F,L;k	ag;P$1,J;k	ae;A	c,E;Q	ad;ag:W	L,F,E;Q	ad

TEXT ·Fn9528(SB),$96-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
C	80(E),F;C	F,72a;W$48,F,J;C	J,76a;A	32(E),L;C	J,80(E);V	G,a0
C	K,l1+12(FP)
C	G,l2+16(FP)
I$12,H,F;D	F,F;C(L)(F),F;D	F,F;C(L)(F),H;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn14748(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a4;A	32(G),J;AK$31,E,a3;A	G,E
C	l0+8(FP),H
C	l1+12(FP),K
C	72a,F;A	J,L;C	76a,J;a0:W$20,F,G;I$12,H,R;D	R,R;C(L)(R),U;I$16,U,U;D	U,U;A$1,Y;q	Y,(L)(U);I$16,K,U;D	U,U;W$8,F,Y;D	Y,Y;A	c,(L)(Y);W$16,F,S;D	S,S;A	c,(L)(S);I$20,K,X;W$4,F,d;D	d,d;W$12,F,j;D	j,j;D	G,n;A$27832196,l;C	l,(L)(n);C(L)(R),v;I$12,v,v;D	v,v;C(L)(v),r;I$1,r,r;C	r,(L)(v);C(L)(U),U;C	U,(L)(Y);C	X,(L)(S);C	c,(L)(d);C	U,(L)(j);C(L)(n),U;M	U,a1;C	l,(L)(n);a1:A	R,80a;C(L)(R),F;D	F,F;C(L)(F),H;A	G,K;A E,8a;T(H,K),16a;O ·gcasmFwdFn14756(SB);C 24a,E
A	m+0(FP),G
C	40(G),F;M	F,a4;AI$31,E,a2;A	32(G),J;A	80a,L;C(J)(L),L;I$4,L,L;D	L,L;C(J)(L),L;I$4,L,L;D	L,L;C(J)(L),L;C	76a,F;D	F,R;C	L,(J)(R);A	G,E;A	c,H;A$2,K;A$8635152,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),L;M	L,a4;A$-1,E;Q	a6;a2:A	G,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn9529(SB)
A	m+0(FP),K
C	40(K),G;M	G,a4;A	K,J;A	c,E;Q	a6;a3:C	72a,L;W$32,L,R;D	R,R
C	l2+16(FP),U
C	U,(J)(R);W$32,L,F;A	G,E;A	c,H;A$2,K;A$9591010,G;A E,8a;T(H,K),16a;T(G,F),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),J
C	40(J),L;V	L,a5;a4:A	c,E
C E,r0+24(FP)
g(f)
a5:A$-1,E;a6:C	72a,H;C	H,80(J)
C E,r0+24(FP)
g(f)

TEXT ·Fn965(SB),$128-16
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
A	32(E),F;C	80(E),J;C	J,92a;W$32,J,L;C	L,104a;C	L,80(E);I$28,H,L;D	L,L;C(F)(L),H;W$16,J,L;D	L,L;W$8,J,R;C	R,(F)(L);W$16,J,G;A$8805266,K;A E,8a;T(H,K),16a;C G,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),F
C	40(F),J;M	J,d5;AJ$1,E;k	a0;A	F,J;Q	d8;a0:A	32(F),J;C	92a,L;W$8,L,R;D	R,R;AB(J)(R),U;P$280,U;AH	bg;P$144,U;AH	aq;P$129,U;AH	ab;P$69,U;AH	a5;P$2,U;AH	a2;M	U,a1;A$9182629,E;Q	d3;a1:P$1,U;k	d2;A$9296010,E;Q	d3;a2:P$67,U;AH	a3;P$3,U;k	d2;A$9185020,E;Q	d3;a3:P$68,U;k	a4;A$9263543,E;Q	d3;a4:A$9294574,E;Q	d3;a5:P$72,U;AH	a8;P$70,U;k	a6;A$9311007,E;Q	d3;a6:P$71,U;k	a7;A$9208313,E;Q	d3;a7:A$9321493,E;Q	d3;a8:P$127,U;AH	a9;P$73,U;k	d2;A$9267141,E;Q	d3;a9:P$128,U;k	aa;A$9183039,E;Q	d3;aa:A$9172968,E;Q	d3;ab:P$136,U;AH	ai;P$132,U;AH	ae;P$130,U;k	ac;A$9182841,E;Q	d3;ac:P$131,U;k	ad;A$9182872,E;Q	d3;ad:A$9182797,E;Q	d3;ae:P$134,U;AH	ag;P$133,U;k	af;A$9285487,E;Q	d3;af:A$9183000,E;Q	d3;ag:P$135,U;k	ah;A$9183020,E;Q	d3;ah:A$9182981,E;Q	d3;ai:P$140,U;AH	am;P$138,U;AH	ak;P$137,U;k	aj;A$9219906,E;Q	d3;aj:A$9263506,E;Q	d3;ak:P$139,U;k	al;A$9263462,E;Q	d3;al:A$9263481,E;Q	d3;am:P$142,U;AH	ao;P$141,U;k	an;A$9183079,E;Q	d3;an:A$9211761,E;Q	d3;ao:P$143,U;k	ap;A$9293031,E;Q	d3;ap:A$9248567,E;Q	d3;aq:P$265,U;AH	b1;P$256,U;AH	aw;P$147,U;AH	at;P$145,U;k	ar;A$9245712,E;Q	d3;ar:P$146,U;k	as;A$9183056,E;Q	d3;as:A$9237032,E;Q	d3;at:P$254,U;AH	au;P$148,U;k	d2;A$9182958,E;Q	d3;au:P$255,U;k	av;A$9182764,E;Q	d3;av:A$9235195,E;Q	d3;aw:P$261,U;AH	az;P$258,U;AH	ay;P$257,U;k	ax;A$9182526,E;Q	d3;ax:A$9269002,E;Q	d3;ay:P$260,U;AR	d2;P$261,U;k	cy;A$9184177,E;Q	d3;az:P$263,U;AH	b0;P$262,U;u	d2;A$9166831,E;Q	d3;b0:P$264,U;k	d2;A$9194441,E;Q	d3;b1:P$272,U;AH	b8;P$268,U;AH	b4;P$266,U;k	b2;A$9322934,E;Q	d3;b2:P$267,U;k	b3;A$9187905,E;Q	d3;b3:A$9263789,E;Q	d3;b4:P$270,U;AH	b6;P$269,U;k	b5;A$9237727,E;Q	d3;b5:A$9321574,E;Q	d3;b6:P$271,U;k	b7;A$9323105,E;Q	d3;b7:A$9321523,E;Q	d3;b8:P$276,U;AH	bc;P$274,U;AH	ba;P$273,U;k	b9;A$9323074,E;Q	d3;b9:A$9253826,E;Q	d3;ba:P$275,U;k	bb;A$9300355,E;Q	d3;bb:A$9265990,E;Q	d3;bc:P$278,U;AH	be;P$277,U;k	bd;A$9194508,E;Q	d3;bd:A$9243301,E;Q	d3;be:P$279,U;k	bf;A$9263340,E;Q	d3;bf:A$9286083,E;Q	d3;bg:P$534,U;AH	c6;P$515,U;AH	bt;P$287,U;AH	bn;P$283,U;AH	bj;P$281,U;k	bh;A$9232382,E;Q	d3;bh:P$282,U;k	bi;A$9241570,E;Q	d3;bi:A$9177127,E;Q	d3;bj:P$285,U;AH	bl;P$284,U;k	bk;A$9240799,E;Q	d3;bk:A$9269342,E;Q	d3;bl:P$286,U;k	bm;A$9289935,E;Q	d3;bm:A$9172501,E;Q	d3;bn:P$511,U;AH	bp;P$508,U;AH	bo;P$507,U;AR	d2;P$508,U;k	cy;A$9298189,E;Q	d3;bo:P$509,U;k	d2;A$9191881,E;Q	d3;bp:P$513,U;AH	br;P$512,U;k	bq;A$9254140,E;Q	d3;bq:A$9237916,E;Q	d3;br:P$514,U;k	bs;A$9237929,E;Q	d3;bs:A$9237982,E;Q	d3;bt:P$525,U;AH	bz;P$518,U;AH	bw;P$516,U;k	bu;A$9262289,E;Q	d3;bu:P$517,U;k	bv;A$9182540,E;Q	d3;bv:A$9249956,E;Q	d3;bw:P$520,U;AH	by;P$519,U;k	bx;A$9286216,E;Q	d3;bx:A$9237789,E;Q	d3;by:P$521,U;k	d2;A$9237744,E;Q	d3;bz:P$529,U;AH	c3;P$527,U;AH	c1;P$526,U;k	c0;A$9254623,E;Q	d3;c0:A$9177478,E;Q	d3;c1:P$528,U;k	c2;A$9284909,E;Q	d3;c2:A$9312517,E;Q	d3;c3:P$532,U;AH	c4;P$531,U;AR	d2;P$532,U;k	cy;A$9321877,E;Q	d3;c4:P$533,U;k	c5;A$9301979,E;Q	d3;c5:A$9301993,E;Q	d3;c6:P$549,U;AH	cl;P$541,U;AH	cd;P$537,U;AH	c9;P$535,U;k	c7;A$9254679,E;Q	d3;c7:P$536,U;k	c8;A$9276537,E;Q	d3;c8:A$9294284,E;Q	d3;c9:P$539,U;AH	cb;P$538,U;k	ca;A$9295852,E;Q	d3;ca:A$9193666,E;Q	d3;cb:P$540,U;k	cc;A$9308219,E;Q	d3;cc:A$9308134,E;Q	d3;cd:P$545,U;AH	ch;P$543,U;AH	cf;P$542,U;k	ce;A$9308671,E;Q	d3;ce:A$9254695,E;Q	d3;cf:P$544,U;k	cg;A$9222586,E;Q	d3;cg:A$9293043,E;Q	d3;ch:P$547,U;AH	cj;P$546,U;k	ci;A$9290908,E;Q	d3;ci:A$9276642,E;Q	d3;cj:P$548,U;k	ck;A$9253598,E;Q	d3;ck:A$9277696,E;Q	d3;cl:P$773,U;AH	cr;P$769,U;AH	cn;P$767,U;AR	d2;P$768,U;k	cm;A$9262358,E;Q	d3;cm:P$769,U;k	cy;A$9262400,E;Q	d3;cn:P$771,U;AH	cp;P$770,U;k	co;A$9262476,E;Q	d3;co:A$9264808,E;Q	d3;cp:P$772,U;k	cq;A$9167278,E;Q	d3;cq:A$9277095,E;Q	d3;cr:P$1023,U;AH	cu;P$775,U;AH	ct;P$774,U;k	cs;A$9236923,E;Q	d3;cs:A$9254642,E;Q	d3;ct:P$776,U;k	d2;A$9236857,E;Q	d3;cu:P$1025,U;AH	cw;P$1024,U;k	cv;A$9228810,E;Q	d3;cv:A$9277224,E;Q	d3;cw:P$1026,U;k	cx;A$9294266,E;Q	d3;cx:P$1027,U;k	cy;A$9254661,E;Q	d3;cy:P$2048,U;k	cz;A$9299651,E;Q	d3;cz:P$2049,U;k	d0;A$9235292,E;Q	d3;d0:P$2050,U;k	d1;A$9296595,E;Q	d3;d1:P$1536,U;k	d2;A$9255561,E;Q	d3;d2:A	c,E;d3:M	E,d4;A(J)(R),L;C	104a,R;D	R,U;A	L,(J)(U);A	·_consts+40(SB),L;C(J)(L),H;A	F,E;A	c,K;A$9012368,G;A	R,F;A E,8a;C H,16a;A K,24a;T(G,F),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),J
C	40(J),L;M	L,d5;Q	d8;d4:C	E,108a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,100a;I$28,E,K;s$-8,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),K
C	40(K),G;V	G,d6;d5:
g(f)
d6:A	32(K),F;I$16,E,J;D	J,J;C	100a,G;C	G,(F)(J);I$8,E,J;D	J,J;A	c,(F)(J);D	E,J;A$94489280513,L;A	L,(F)(J);V	G,d7;C	E,96a;A	F,112a;I$20,E,H;A	K,E;C	108a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	96a,E
A	m+0(FP),K
C	100a,G;A	112a,F;d7:
C	l1+12(FP),H
I$8,H,J;D	J,J;A$262,L;C	L,(F)(J);D	H,H;C	E,(F)(H);I	G,E,E;I$20,E,E;D	E,E;q	c,(F)(E);A	K,J;d8:C	92a,E;C	E,80(J)
g(f)

TEXT ·Fn9748(SB),$48-28
N
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),K
C l2+16(FP),G
A	32(E),F;I$8,K,J;D	J,J;A(F)(J),J;I$8,H,L;D	L,L;A	J,(F)(L);I$16,K,J;D	J,J;A(F)(J),J;I$16,H,L;D	L,L;A	J,(F)(L);I$24,K,J;D	J,J;C(F)(J),L;V	L,a1;D	G,L;C(F)(L),F;AA	56(E),(L,R);y	R,F;AE	ab;I	F<<4,L,F;AA(F),(F,z);A	Ty0(SB),L;y	L,F;k	aa;A	J,32a;A(z),F;A	G,H;A$4,K;O(F)
A	m+0(FP),G
C	40(G),F;M	F,a2;A	32(G),H
C	l0+8(FP),K
I$24,K,G;D	G,G;C	E,(H)(G);V	E,a0;A	32a,G;C(H)(G),G;D	G,G;C(H)(G),G;D	E,J;C	G,(H)(J);I$36,K,G;D	G,G;C	c,(H)(G);I$28,K,G;D	G,G;A	c,(H)(G);A	H,F;A	K,H
C	l1+12(FP),K
Q	a6;a0:A	c,E
C E,r0+24(FP)
g(f)
a1:I$24,H,J;D	J,J;C	c,(F)(J);I$28,K,J;D	J,J;C(F)(J),L;V	L,a5;D	G,L;C(F)(L),F;AA	56(E),(L,R);y	R,F;AE	a9;I	F<<4,L,F;AA(F),(F,z);A	Ty0(SB),L;y	L,F;k	a8;A	J,32a;A(z),F;A	G,H;A$16,K;O(F)
A	m+0(FP),G
C	40(G),F;V	F,a3;a2:A	c,E
C E,r0+24(FP)
g(f)
a3:A	32(G),H
C	l0+8(FP),K
I$28,K,G;D	G,G;C	E,(H)(G);M	E,a4;A	c,E;Q	a7;a4:A	32a,G;C(H)(G),G;I$8,G,J;D	J,J;A(H)(J),J;I$8,E,L;D	L,L;A	J,(H)(L);D	G,G;A(H)(G),G;D	E,J;A	G,(H)(J);I$32,K,G;D	G,G;A	c,(H)(G);A	H,F;A	K,H
C	l1+12(FP),K
Q	a6;a5:I$28,H,G;D	G,G;C	c,(F)(G);I$32,K,G;D	G,G;A(F)(G),G;I$32,H,J;D	J,J;A	G,(F)(J);a6:I$40,K,K;D	K,K;A(F)(K),K;I$40,H,H;D	H,H;A	K,(F)(H);A$1,E;a7:
C E,r0+24(FP)
g(f)
a8:A	F,E;A	L,H;A	Ty3(SB),K;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	F,E;A	L,H;A	Ty3(SB),K;O	Tsig(SB);ab:O	Tbnd(SB);Ah$0

TEXT ·Fn9961(SB),$112-20
N
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;A	c,G;W	H,G,G;Q	a1;a0:I$1,H,H;W$1,G,G;a1:D	H,F;Z(K)(F),F;W$9,F,J;P$5,J;AT	a0;P$32,F;u	a0
A	E,m+0(FP)
M	F,a3;A$9844351,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,68a;I$1,E,H;C	H,80a
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;V	E,a2;C	68a,F;AJ$1,F;u	a2;C	E,76a;A	E,H;A$9844351,K;C	80a,G
A	m+0(FP),E
A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	76a,E;a2:
C E,r0+16(FP)
g(f)
a3:C	H,92a;C	G,84a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;P$2,E;Aq	a4;C	92a,K;I	K,E,G
A	m+0(FP),E
A	32(E),F;W$1,G,G;Q	a8;a4:C	92a,K;I	K,E,G;a5:C	84a,K;I	K,G,K;C	K,88a;I$1,K,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),K
A	32(K),G;C	88a,H;V	H,a6;C	E,72a;A	G,96a;A	H,G;A	E,H;A	K,E;C	92a,K;A E,8a;T(H,K),16a;C G,24a;O Hp48(SB);C	72a,E;C	88a,H;A	96a,G;a6:I	E,H,H;D	H,H;q	c,(G)(H)
C E,r0+16(FP)
g(f)
a7:A	J,G;a8:D	G,J;Z(F)(J),J;W$9,J,L;P$5,L;AF	HS,L;P$32,J;AF	NE,J;AN	J,L;k	a9;W$1,G,J;P	J,K;AT	a7;Q	a5;a9:I$1,G,G;Q	a5

DATA ·gcf64_3f847ae147ae147b+0(SB)/8,$0x3f847ae147ae147b
GLOBL ·gcf64_3f847ae147ae147b(SB),RODATA|NOPTR,$8
DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bf747ae147ae147b+0(SB)/8,$0xbf747ae147ae147b
GLOBL ·gcf64_bf747ae147ae147b(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn12999_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn12999(SB),E
A E,ret+0(FP)
g
TEXT ·Fn15369_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn15369(SB),E
A E,ret+0(FP)
g
TEXT ·Fn20075_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn20075(SB),E
A E,ret+0(FP)
g
TEXT ·Fn7440_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn7440(SB),E
A E,ret+0(FP)
g
