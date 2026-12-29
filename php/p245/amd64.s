//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp26 ·gcasmH26
#define Hp28 ·gcasmH28
#define Hp3 ·gcasmH3
#define Popcnt runtime·x86HasPOPCNT
#define Tbnd ·gcasmTrapBounds
#define Tdiv ·gcasmTrapDivZero
#define Tsig ·gcasmTrapIndirectSig
#define Ty0 ·gcasmType0
#define Ty1 ·gcasmType1
#define Ty10 ·gcasmType10
#define Ty11 ·gcasmType11
#define Ty2 ·gcasmType2
#define Ty3 ·gcasmType3
#define Ty4 ·gcasmType4
#define Ty5 ·gcasmType5
#define Ty6 ·gcasmType6
#define Ty7 ·gcasmType7
#define Ty8 ·gcasmType8
#define Ty9 ·gcasmType9

#define A MOVL
#define B MOVQ
#define a (SP)
#define C LEAL
#define D AX
#define E MOVLQSX
#define F DX
#define G CX
#define H SI
#define I CMPL
#define J BX
#define K TESTL
#define L R10
#define M DI
#define N R8
#define O CALL
#define P NO_LOCAL_POINTERS
#define Q R11
#define R JMP
#define S JNE
#define T R9
#define U MOVBLZX
#define V ADDL
#define W XORL
#define X R12
#define Y JEQ
#define Z R13
#define c BYTE
#define d R15
#define f RET
#define g MOVWLZX
#define j SP
#define k ANDL
#define l CMPQ
#define n ADJSP
#define q LONG
#define r ADDQ
#define s INCL
#define t CMOVLNE
#define u SHRL
#define v SUBL
#define w JLS
#define y MOVBQSX
#define z MOVB
#define AA SHLL
#define AB SHLQ
#define AC JCC
#define AD JHI
#define AE BTL
#define AF JCS
#define AG MOVW
#define AH DECL
#define AI CMOVLEQ
#define AJ MOVSD
#define AK TESTB
#define AM JGT
#define AN JGE
#define AO JLE
#define AP MOVWQSX
#define AQ ORL
#define AR XCHGL
#define AS UCOMISD
#define AT SETEQ
#define AU SETNE
#define AV CMOVLGT
#define AW JLT
#define AY LEAQ
#define AZ IMULL
#define Aa TESTQ
#define Ac IMUL3L
#define Ad CMOVLLT
#define Af SARL
#define Ag CMOVLCS
#define Ah MULSD
#define Aj SHRQ
#define Ak CMOVLHI
#define Al XORPS
#define Am NOTL
#define An CVTTSD2SQ
#define Aq SETLS
#define Ar CMOVLCC
#define As CMOVLGE
#define At MOVUPS
#define Au CVTSQ2SS
#define Av SETCS
#define Aw NEGL
TEXT ·Fn10124(SB),$184-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),G;A	80(D),F;A	F,152a;C-16(F),H;A	H,80(D);B	·_consts+704(SB),M;A(M)(G*1),M;B	·_consts+712(SB),N;U(G)(N*1),N;K	N,N;A$0,N;t	M,N;K	N,N;S	a0
A	J,l0+8(FP)
A	H,76a;A$24,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;A	D,112a
B	m+0(FP),G
B	32(G),F;C	4(D),H;B$0,(F)(H*1);A	D,H;A$8649546,(F)(H*1);C	12(D),H;B$0,(F)(H*1);C	20(D),H;A$0,(F)(H*1);B	G,D;A$24,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;A	D,108a
B	m+0(FP),G
B	32(G),F;C	4(D),H;A	H,164a;B$0,(F)(H*1);A	D,H;A$8965495,(F)(H*1);C	12(D),H;B$0,(F)(H*1);C	20(D),H;A$0,(F)(H*1)
A	l0+8(FP),H
A	H,H;B	H,168a;A(F)(H*1),H;A	H,148a;B	·_consts+720(SB),H;A(H)(F*1),H;B	·_consts+728(SB),M;C(M)(H*4),H;A	H,H;A(H)(F*1),J;A	J,48a;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	D,144a
B	m+0(FP),D
A$20,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;A	D,104a
B	m+0(FP),G
B	32(G),F;C	4(D),H;A$6,(F)(H*1);A	D,H;A$8530283,(F)(H*1);B	G,D;A	48a,J;A	144a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn9952(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	104a,H;C	16(H),M;A$0,(F)(M*1);C	12(H),M;A$0,(F)(M*1);C	8(H),M;A	D,(F)(M*1);A	148a,M;V$8,M;R	a7;a0:A	N,72a;A	J,F;A(F)(G*1),G;A	G,156a;A	N,J;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	D,120a;C	1(D),J;A	J,52a
B	m+0(FP),D
B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;A	D,84a;K	D,D;Y	a1;A	120a,F;I	F,$-1;Y	a1;A	D,J;A	72a,G;A	52a,M
B	m+0(FP),D
B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	84a,D;a1:A	D,J
B	m+0(FP),D
B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	D,116a
B	m+0(FP),D
A$16,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;A	D,80a
B	m+0(FP),G
B	32(G),F;C	4(D),H;B$1,(F)(H*1);A	156a,H;V$4,H;A(F)(H*1),J;K	J,J;Y	a3;A	H,164a;C	4(J),M;A(F)(M*1),M;K	M,M;Y	a2;A	J,M;A(M)(F*1),F;K	F,F;Y	a2;A	J,64a;B	G,D;A	F,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),G
A	64a,J;a2:B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	80a,D
B	m+0(FP),G
A	164a,H;a3:C	12(D),M;A	116a,N;A	N,(F)(M*1);A	D,M;A	84a,J;A	J,(F)(M*1);A	D,(F)(H*1);B	G,D;A$9357596,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn38006(SB);E 16a,D;K	D,D;Y	a4
B	m+0(FP),D
B	32(D),G;A	80a,F;V$8,F;A$1,(G)(F*1);R	a5;a4:
B	m+0(FP),D
a5:A	152a,G;A	G,80(D)
f
a6:C	12(N),M;a7:A	M,M;A(M)(F*1),N;K	N,N;S	a6;A	H,(F)(M*1);B	168a,H;A(F)(H*1),H;A	H,140a;B	·_consts+736(SB),H;A(H)(F*1),H;B	·_consts+744(SB),M;C(M)(H*4),H;A	H,H;A(H)(F*1),J;A	J,160a;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	D,136a
B	m+0(FP),D
A$20,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;A	D,100a
B	m+0(FP),G
B	32(G),F;C	4(D),H;A$6,(F)(H*1);A	D,H;A$8711517,(F)(H*1);B	G,D;A	160a,J;A	136a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn9952(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	100a,H;C	16(H),M;A$0,(F)(M*1);C	12(H),M;A$0,(F)(M*1);C	8(H),M;A	D,(F)(M*1);A	140a,M;V$8,M;R	a9;a8:C	12(N),M;a9:A	M,M;A(M)(F*1),N;K	N,N;S	a8;A	H,(F)(M*1);A	76a,H;A	H,M;A$800,(F)(M*1);B	G,D;A$8447544,J;A	H,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn9949(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	aa;A	D,60a;A	D,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	D,132a
B	m+0(FP),D
A$20,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;A	D,96a
B	m+0(FP),G
B	32(G),F;C	4(D),H;A$4,(F)(H*1);A	D,H;A$8984818,(F)(H*1);B	G,D;A	60a,J;A	132a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn9952(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	96a,H;C	16(H),M;A$0,(F)(M*1);C	12(H),M;A$0,(F)(M*1);V$8,H;A	D,(F)(H*1);B	G,D;A	60a,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	112a,F;C	8(F),H;R	ac;aa:
f
ab:C	12(M),H;ac:A	H,H;A(H)(G*1),M;K	M,M;S	ab;A	96a,F;A	F,(G)(H*1);A$9033889,J;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	D,128a;C	1(D),J;A	J,56a
B	m+0(FP),D
B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;A	D,92a;K	D,D;Y	ad;A	128a,F;I	F,$-1;Y	ad;A	D,J;A$9033889,G;A	56a,M
B	m+0(FP),D
B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	92a,D;ad:A	D,J
B	m+0(FP),D
B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	D,124a
B	m+0(FP),D
A$16,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;A	D,88a
B	m+0(FP),G
B	32(G),F;C	4(D),H;B$1,(F)(H*1);A	164a,H;A(H)(F*1),J;K	J,J;Y	af;C	4(J),M;A(F)(M*1),M;K	M,M;Y	ae;A	J,M;A(M)(F*1),F;K	F,F;Y	ae;A	J,68a;B	G,D;A	F,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),G
A	68a,J;ae:B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	88a,D
B	m+0(FP),G
A	164a,H;af:C	12(D),M;A	124a,N;A	N,(F)(M*1);A	D,M;A	92a,J;A	J,(F)(M*1);A	D,(F)(H*1);B	G,D;A$9357596,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn38006(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	ag;A	88a,D;V$8,D;A$1,(H)(D*1);ag:A	112a,D;C	12(D),G;R	ai;ah:C	16(J),G;ai:A	G,G;A(G)(H*1),J;K	J,J;S	ah;A	108a,J;A	J,(H)(G*1);B	168a,G;A(H)(G*1),G;V$12,G;R	ak;aj:C	16(J),G;ak:A	G,G;A(G)(H*1),J;K	J,J;S	aj;A	D,(H)(G*1);B	F,D;R	a5

TEXT ·Fn10231(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	216(J),F;A(F)(G*1),H;C	16(H),M;U(M)(G*1),N;I	N,$7;S	a4
B	D,m+0(FP)
V$8,H;A(G)(H*1),N;A	N,T;A(T)(G*1),L;I	L,$2;AF	a1
A	J,l0+8(FP)
A	F,60a;A	M,56a;A	H,52a;A	N,48a;B	T,72a;A	N,J;B D,(j);A J,8a;O ·gcasmFwdFn13279(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),F;A	56a,H;A$775,(F)(H*1);A	52a,H;A	D,(F)(H*1);A	48a,H;V$4,H;U(H)(F*1),H;AE$6,H;AC	a0;B	G,D
A	l0+8(FP),J
B	F,G;A	60a,F;R	a1;a0:B	72a,H;AH(F)(H*1);B	G,D
A	l0+8(FP),J
B	F,G;A	60a,F;a1:A(G)(F*1),F;V$8,F;A(G)(F*1),F;C	264(J),H;C	8(F),M;U(G)(M*1),M;B(G)(H*1),H;AE$2,M;AF	a2;C	16(F),M;A(G)(M*1),M;V$12,F;A(F)(G*1),F;AQ	H,F;C(M)(F*4),F;A	F,F;A(F)(G*1),F;I	F,$-1;S	ad;W	H,H;R	ac;a2:C	20(F),M;A(G)(M*1),M;l	H,M;AC	a3;V$16,F;AA$4,H;V(G)(F*1),H;C	8(H),F;U(F)(G*1),F;K	F,F;S	ac;a3:W	F,F;R	a7;a4:W	D,D;a5:
A D,r0+16(FP)
f
a6:W	D,D
A D,r0+16(FP)
f
a7:K	F,F;S	a8;W	D,D;R	a5;a8:C	8(F),H;U(H)(G*1),H;I	H,$10;S	a9;A	F,M;A(M)(G*1),F;C	16(F),M;U(G)(M*1),H;V$8,F;a9:U	SIB,H;I	H,$7;Y	aa;W	D,D;R	a5;aa:A	F,H;A(H)(G*1),J;A	J,M;A(M)(G*1),G;I	G,$2;AF	ab;B	H,72a;A	J,40a;B	M,64a;A	F,44a;B D,(j);A J,8a;O ·gcasmFwdFn13279(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),G;A	44a,F;C	8(F),J;A$775,(G)(J*1);B	72a,J;A	D,(G)(J*1);A	40a,J;V$4,J;U(J)(G*1),J;AE$6,J;AF	ab;B	64a,J;AH(G)(J*1);ab:A	F,D;R	a5;ac:A	H,F;R	a7;ad:C(F)(M*1),N;C	16(N),N;A	N,N;B(G)(N*1),N;C(F)(M*1),T;l	N,H;S	ae;C(F)(M*1),N;C	24(N),N;A	N,N;A(N)(G*1),N;K	N,N;Y	af;ae:C(F)(M*1),F;C	12(F),F;A	F,F;A(F)(G*1),F;I	F,$-1;S	ad;W	H,H;R	ac;af:A	T,F;R	a7

TEXT ·Fn10306(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-16(M),H;A	H,80(D);C-4(M),N;A$0,(F)(N*1);C-8(M),N;A	N,60a;A$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;A	H,N;C-8(M),T;A	T,(F)(N*1);C-12(M),N;C-4(M),T;A	T,(F)(N*1);A$9599903,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a2;I	D,$-1;Y	a1;B	32(F),H
A	l0+8(FP),N
V$16,N;A(N)(H*1),N;V$-16,N;A	N,N;A(N)(H*1),J;K	J,J;Y	a0;B	N,64a;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn15705(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a2;B	32(G),F;A	60a,H;A(H)(F*1),M;K	M,M;Y	a7;I	D,$1;S	a7;R	a3;a0:B	F,D;W	J,J;A$8859449,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	a2;a1:A	56a,D;A	D,80(F)
f
a2:
f
a3:B	64a,H;A(F)(H*1),J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn15723(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a2;B	32(G),F;A	60a,H;A(H)(F*1),M;I	D,M;Y	a5;K	D,D;Y	a4;K	M,M;S	ab;W	D,D;R	a6;a4:W	D,D;R	a6;a5:A$1,D;a6:K	D,D;S	a9;B	64a,H;A(H)(F*1),J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn15705(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a2;B	32(G),F;A	60a,H;A(H)(F*1),M;K	M,M;Y	a7;I	D,$1;Y	a3;a7:I	D,$-1;S	a8
A	l1+12(FP),D
V$8,D;A$2,(F)(D*1);B	G,F;R	a1;a8:
A	l1+12(FP),J
V$8,J;K	D,D;A$2,D;A$3,H;t	H,D;A	D,(F)(J*1);B	G,F;R	a1;a9:
A	l1+12(FP),D
V$8,D;A$3,(F)(D*1);B	G,F;R	a1;aa:s	D;s	M;ab:A	D,N;U(N)(F*1),N;A	M,T;U(T)(F*1),T;I	T,N;S	ac;K	N,N;S	aa;A$1,D;R	a6;ac:W	D,D;R	a6

TEXT ·Fn10331(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;C-48(H),N;A	N,72a;A	N,80(D);C	28(J),N;A(N)(F*1),N;C	24(J),T;U(T)(F*1),T;B	·_consts+752(SB),L;A(L)(F*1),L;C-28(H),Q;A	L,(F)(Q*1);C-32(H),L;C-12(H),Q;A	Q,(F)(L*1);C-24(H),L;C-4(H),Q;A	Q,(F)(L*1);C-20(H),L;C-8(H),Q;A	Q,(F)(L*1);V$-32,H;C	16(J),F;I	T,$8;A$0,G;AI	F,G;A	N,J;A$8603560,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;I	D,$-1;Y	a8;B	32(F),H;A	60a,N;C-12(N),T;A(H)(T*1),T;A(T)(H*1),T;V$-8,T;A	T,T;A(T)(H*1),J;K	J,J;Y	a6;C-4(N),T;A(T)(H*1),L;K	L,L;S	a0;A$-1,D;R	a4;a0:A	J,64a;A	T,76a;A	L,68a;B	F,D;A	L,J;A$-1,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn15204(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;S	a1;A$1,N;R	a3;a1:A	68a,N;I	D,N;S	a2;A$1,N;R	a3;a2:A	D,N;U(N)(H*1),N;K	N,N;AU	R8B;U	R8B,N;a3:A	64a,J;A	76a,T;A	N,D;A	60a,N;a4:A(H)(T*1),G;K	D,D;Y	a5;V$-44,N;A	G,(H)(N*1);A	72a,M;A	M,N;A$8938838,(H)(N*1);B	F,D;A$2,J;A$8759905,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a5:B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn16098(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),G
A	l1+12(FP),J
V$8,J;I	D,$-1;A$3,D;A$2,H;AI	H,D;A	D,(G)(J*1);R	a8;a6:B	F,D;W	J,J;A$8520852,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:
f
a8:A	60a,D;A	D,80(F)
f

TEXT ·Fn10336(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;C-48(H),N;A	N,72a;A	N,80(D);C	28(J),N;A(N)(F*1),N;C	24(J),T;U(T)(F*1),T;B	·_consts+752(SB),L;A(L)(F*1),L;C-28(H),Q;A	L,(F)(Q*1);C-32(H),L;C-12(H),Q;A	Q,(F)(L*1);C-24(H),L;C-4(H),Q;A	Q,(F)(L*1);C-20(H),L;C-8(H),Q;A	Q,(F)(L*1);V$-32,H;C	16(J),F;I	T,$8;A$0,G;AI	F,G;A	N,J;A$8603560,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;I	D,$-1;Y	a8;B	32(F),H;A	60a,N;C-12(N),T;A(H)(T*1),T;A(T)(H*1),T;V$-8,T;A	T,T;A(T)(H*1),J;K	J,J;Y	a6;C-4(N),T;A(T)(H*1),L;K	L,L;S	a0;A$-1,D;R	a4;a0:A	J,64a;A	T,76a;A	L,68a;B	F,D;A	L,J;A$-1,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn15204(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;S	a1;A$1,N;R	a3;a1:A	68a,N;I	D,N;S	a2;A$1,N;R	a3;a2:A	D,N;U(N)(H*1),N;K	N,N;AU	R8B;U	R8B,N;a3:A	64a,J;A	76a,T;A	N,D;A	60a,N;a4:A(H)(T*1),G;K	D,D;Y	a5;V$-44,N;A	G,(H)(N*1);A	72a,M;A	M,N;A$8937192,(H)(N*1);B	F,D;A$2,J;A$8759905,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a5:B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn16101(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),G
A	l1+12(FP),J
V$8,J;I	D,$-1;A$3,D;A$2,H;AI	H,D;A	D,(G)(J*1);R	a8;a6:B	F,D;W	J,J;A$8520852,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:
f
a8:A	60a,D;A	D,80(F)
f

TEXT ·Fn10342(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;C-48(H),N;A	N,72a;A	N,80(D);C	28(J),N;A(N)(F*1),N;C	24(J),T;U(T)(F*1),T;B	·_consts+752(SB),L;A(L)(F*1),L;C-28(H),Q;A	L,(F)(Q*1);C-32(H),L;C-12(H),Q;A	Q,(F)(L*1);C-24(H),L;C-4(H),Q;A	Q,(F)(L*1);C-20(H),L;C-8(H),Q;A	Q,(F)(L*1);V$-32,H;C	16(J),F;I	T,$8;A$0,G;AI	F,G;A	N,J;A$8603560,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;I	D,$-1;Y	a8;B	32(F),H;A	60a,N;C-12(N),T;A(H)(T*1),T;A(T)(H*1),T;V$-8,T;A	T,T;A(T)(H*1),J;K	J,J;Y	a6;C-4(N),T;A(T)(H*1),L;K	L,L;S	a0;A$-1,D;R	a4;a0:A	J,64a;A	T,76a;A	L,68a;B	F,D;A	L,J;A$-1,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn15204(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;S	a1;A$1,N;R	a3;a1:A	68a,N;I	D,N;S	a2;A$1,N;R	a3;a2:A	D,N;U(N)(H*1),N;K	N,N;AU	R8B;U	R8B,N;a3:A	64a,J;A	76a,T;A	N,D;A	60a,N;a4:A(H)(T*1),G;K	D,D;Y	a5;V$-44,N;A	G,(H)(N*1);A	72a,M;A	M,N;A$8514941,(H)(N*1);B	F,D;A$2,J;A$8759905,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a5:B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn16105(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),G
A	l1+12(FP),J
V$8,J;I	D,$-1;A$3,D;A$2,H;AI	H,D;A	D,(G)(J*1);R	a8;a6:B	F,D;W	J,J;A$8520852,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:
f
a8:A	60a,D;A	D,80(F)
f

TEXT ·Fn10352(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,64a;C-32(H),N;A	N,80(D);C	28(J),T;A(T)(F*1),T;C	24(J),L;U(F)(L*1),L;B	·_consts+752(SB),Q;A(Q)(F*1),Q;C-28(H),X;A	Q,(F)(X*1);A	N,Q;C-12(H),X;A	X,(F)(Q*1);C-24(H),Q;C-4(H),X;A	X,(F)(Q*1);C-20(H),Q;C-8(H),X;A	X,(F)(Q*1);C	16(J),F;I	L,$8;A$0,G;AI	F,G;A	T,J;A$8603560,M;A	N,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;I	D,$-1;Y	a7;B	32(F),H;A	64a,N;C-12(N),T;A(H)(T*1),T;A(T)(H*1),T;V$-8,T;A	T,T;A(T)(H*1),J;K	J,J;S	a0;B	F,D;W	J,J;A$8520852,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	a3;R	a7;a0:A	J,76a;C-4(N),G;A(G)(H*1),G;A	G,60a;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn16097(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a3;K	D,D;AN	a1;B	32(G),D;A$-1,J;R	a6;a1:A	D,72a;B	G,D;A	76a,J;A	60a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn16099(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a3;K	D,D;AN	a2;B	32(F),D;B	F,G;A$-1,J;R	a6;a2:A	D,68a;B	F,D;A	76a,J;B D,(j);A J,8a;O ·gcasmFwdFn16092(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
f
a4:B	32(G),F;K	D,D;AN	a5;A$-1,J;B	F,D;R	a6;a5:A	72a,J;A	68a,H;V	H,J;V	D,J;B	F,D;a6:
A	l1+12(FP),F
V$8,F;I	J,$-1;A$3,J;A$2,H;AI	H,J;A	J,(D)(F*1);B	G,F;a7:A	64a,D;A	D,80(F)
f

TEXT ·Fn10358(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;C-48(H),N;A	N,72a;A	N,80(D);C	28(J),N;A(N)(F*1),N;C	24(J),T;U(T)(F*1),T;B	·_consts+752(SB),L;A(L)(F*1),L;C-28(H),Q;A	L,(F)(Q*1);C-32(H),L;C-12(H),Q;A	Q,(F)(L*1);C-24(H),L;C-4(H),Q;A	Q,(F)(L*1);C-20(H),L;C-8(H),Q;A	Q,(F)(L*1);V$-32,H;C	16(J),F;I	T,$8;A$0,G;AI	F,G;A	N,J;A$8603560,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;I	D,$-1;Y	a8;B	32(F),H;A	60a,N;C-12(N),T;A(H)(T*1),T;A(T)(H*1),T;V$-8,T;A	T,T;A(T)(H*1),J;K	J,J;Y	a6;C-4(N),T;A(T)(H*1),L;K	L,L;S	a0;A$-1,D;R	a4;a0:A	J,64a;A	T,76a;A	L,68a;B	F,D;A	L,J;A$-1,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn15204(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;S	a1;A$1,N;R	a3;a1:A	68a,N;I	D,N;S	a2;A$1,N;R	a3;a2:A	D,N;U(N)(H*1),N;K	N,N;AU	R8B;U	R8B,N;a3:A	64a,J;A	76a,T;A	N,D;A	60a,N;a4:A(H)(T*1),G;K	D,D;Y	a5;V$-44,N;A	G,(H)(N*1);A	72a,M;A	M,N;A$8937192,(H)(N*1);B	F,D;A$2,J;A$8759905,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a5:B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn16108(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),G
A	l1+12(FP),J
V$8,J;I	D,$-1;A$3,D;A$2,H;AI	H,D;A	D,(G)(J*1);R	a8;a6:B	F,D;W	J,J;A$8520852,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:
f
a8:A	60a,D;A	D,80(F)
f

TEXT ·Fn10361(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;C-48(H),N;A	N,72a;A	N,80(D);C	28(J),N;A(N)(F*1),N;C	24(J),T;U(T)(F*1),T;B	·_consts+752(SB),L;A(L)(F*1),L;C-28(H),Q;A	L,(F)(Q*1);C-32(H),L;C-12(H),Q;A	Q,(F)(L*1);C-24(H),L;C-4(H),Q;A	Q,(F)(L*1);C-20(H),L;C-8(H),Q;A	Q,(F)(L*1);V$-32,H;C	16(J),F;I	T,$8;A$0,G;AI	F,G;A	N,J;A$8603560,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;I	D,$-1;Y	a8;B	32(F),H;A	60a,N;C-12(N),T;A(H)(T*1),T;A(T)(H*1),T;V$-8,T;A	T,T;A(T)(H*1),J;K	J,J;Y	a6;C-4(N),T;A(T)(H*1),L;K	L,L;S	a0;A$-1,D;R	a4;a0:A	J,64a;A	T,76a;A	L,68a;B	F,D;A	L,J;A$-1,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn15204(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;S	a1;A$1,N;R	a3;a1:A	68a,N;I	D,N;S	a2;A$1,N;R	a3;a2:A	D,N;U(N)(H*1),N;K	N,N;AU	R8B;U	R8B,N;a3:A	64a,J;A	76a,T;A	N,D;A	60a,N;a4:A(H)(T*1),G;K	D,D;Y	a5;V$-44,N;A	G,(H)(N*1);A	72a,M;A	M,N;A$8937192,(H)(N*1);B	F,D;A$2,J;A$8759905,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a5:B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn16109(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),G
A	l1+12(FP),J
V$8,J;I	D,$-1;A$3,D;A$2,H;AI	H,D;A	D,(G)(J*1);R	a8;a6:B	F,D;W	J,J;A$8520852,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:
f
a8:A	60a,D;A	D,80(F)
f

TEXT ·Fn1041(SB),$96-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,52a;V$-16,H;A	H,80(D);A	J,H;B	H,72a;A(H)(F*1),J;W	G,G;B D,(j);A J,8a;A G,12a;O ·Fn1043(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a1;B	32(F),H
A	l0+8(FP),N
C	16(N),T;A(T)(H*1),T;C	16(D),L;A	L,68a;A	T,(H)(L*1);A	52a,T;C-4(T),Q;A	Q,64a;A	D,(H)(Q*1);B	72a,X;A(X)(H*1),M;K	M,M;Y	a0;A	D,60a;B	H,80a;C	8(D),T;A(T)(H*1),J;V$8,N;A(H)(N*1),G;B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	60a,D
B	m+0(FP),F
B	80a,H
A	l0+8(FP),N
A	52a,T;A	68a,L;A	64a,Q;B	72a,X;a0:C	4(N),M;A(M)(H*1),M;K	M,M;Y	a5;A(L)(H*1),Z
A	l1+12(FP),d
W$1,d;I	Z,d;Y	a5;V$8,N;A(N)(H*1),N;V(H)(X*1),N;R	a3;a1:W	D,D
A D,r0+16(FP)
f
a2:AH	M;s	N;a3:A	N,X;U(X)(H*1),X;K	X,X;S	a4;I	M,$1;S	a2;R	a5;a4:B	·_consts+16(SB),M;A(M)(H*1),G;A	D,J;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn1039(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a1;A	D,56a;B	32(F),G;A	68a,H;A(H)(G*1),H;C	16(D),M;A	H,(G)(M*1);A	52a,J;V$-4,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn1045(SB)
B	m+0(FP),G
I	40(G),$0;S	a1;B	32(G),H;A	64a,F;A	56a,D;A	D,(H)(F*1);A	52a,T;A	F,Q;B	G,F;a5:B	·_consts+8(SB),G;A(G)(H*1),G;I	G,D;Y	a7;A	D,G;A(H)(G*1),G;C	4(D),J;V(H)(J*1),G;K	G,G;Y	a6;C	8(D),J;A(H)(J*1),J;AH	G;R	ab;a6:A$1,D;R	a8;a7:A$1,D;a8:A(H)(Q*1),G;K	D,D;Y	a9;C	16(G),J;A$0,(H)(J*1);a9:A	T,80(F);A	G,D
A D,r0+16(FP)
f
aa:s	J;AH	G;ab:A	J,M;U(H)(M*1),M;K	M,M;AT	DIB;U	DIB,M;S	ac;K	G,G;S	aa;A	M,D;R	a8;ac:A	M,D;R	a8

TEXT ·Fn1043(SB),$64-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),M;C-16(M),F;C	27(J),H;A	H,N;A	G,T;r	T,N;B	32(D),T;A	F,80(D);B$4294967296,L;l	L,N;w	a4
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,48a;B	·_consts+24(SB),F;A(F)(T*1),F;k$-8,N;K	F,F;Y	a0;B	·_consts+32(SB),H;A(H)(T*1),L;C-256(L),Q;Aw	Q;I	Q,N;AC	a1;a0:A	N,J;B D,(j);A J,8a;O ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a5;B	32(G),T
A	l1+12(FP),G
A	l0+8(FP),J
A	48a,M;A	D,F;A$1,H
B	m+0(FP),D
R	a2;a1:V	L,N;A	N,(T)(H*1);V	L,F;A$2,H;a2:C	16(F),N;A$0,(T)(N*1);C	12(F),N;A	H,(T)(N*1);C	4(F),H;A	G,(T)(H*1);A	F,H;A	J,(T)(H*1);C	20(F),H;C	8(F),N;A	H,(T)(N*1);C(G)(J*1),N;K	N,N;Y	a3;A	F,52a;A	H,J;W	G,G;A	N,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB)
B	m+0(FP),D
A	52a,F;A	48a,M;a3:A	M,80(D);A	F,D
A D,r0+16(FP)
f
a4:C-8(M),N;A	G,(T)(N*1);C-12(M),N;A	H,(T)(N*1);A	F,H;A$1,(T)(H*1);A$1,J;A$9513995,G;A	F,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;S	a5;O Hp28(SB);R	a6;a5:W	D,D
A D,r0+16(FP)
f
a6:R	a6

TEXT ·Fn10706(SB),$96-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	H,N;A(N)(F*1),T;K	M,M;S	a0;B$-2,L;R	a8;a0:A	T,L;U(L)(F*1),Q;I	Q,$250;AD	a1;C	1(T),Q;A	Q,(F)(N*1);U(L)(F*1),L;K	M,M;R	a8;a1:I	Q,$251;S	a2;C	1(T),Q;A	Q,(F)(N*1);K	M,M;B$-1,L;R	a8;a2:I	Q,$252;S	a4;I	M,$3;AC	a3;K	M,M;B$-2,L;R	a8;a3:C	3(T),Q;A	Q,(F)(N*1);C	1(T),Q;g(Q)(F*1),L;K	M,M;R	a8;a4:I	Q,$253;S	a6;I	M,$4;AC	a5;K	M,M;B$-2,L;R	a8;a5:C	4(T),Q;A	Q,(F)(N*1);C	1(T),Q;g(Q)(F*1),L;C	3(T),Q;U(Q)(F*1),Q;AB$16,Q;ORQ	Q,L;K	M,M;R	a8;a6:I	M,$9;AC	a7;K	M,M;B$-2,L;R	a8;a7:C	9(T),L;A	L,(F)(N*1);C	1(T),L;A(F)(L*1),L;K	M,M;a8:
B	D,m+0(FP)
B	N,72a;A(N)(F*1),Q;Y	a9;v	Q,T;V	M,T;I	L,T;AD	ad;a9:I	L,$2;AC	ab;K	L,L;S	aa;B	·_consts+768(SB),D;A(D)(F*1),D;R	ac;aa:A	Q,G;U(G)(F*1),G;B	·_consts+760(SB),H;C(H)(G*4),G;A	G,G;A(G)(F*1),D;R	ac;ab:
A	J,l0+8(FP)
B	L,64a;A	Q,56a;B	L,J;A$1,G;A$24,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11465(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	ae;A	D,60a;B	32(F),H;B	H,80a;C	16(D),N;B	64a,M;A	M,(H)(N*1);C	8(D),N;B$0,(H)(N*1);A	D,N;B$94489280513,T;B	T,(H)(N*1);C	20(D),J;B	F,D;A	56a,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);B	64a,F;A	60a,D;C(D)(F*1),H;C	20(H),H;A	H,H;B	80a,N;z$0,(N)(H*1)
A	l0+8(FP),J
B	72a,N;B	F,L;B	80a,F;ac:A	J,G;A	D,(F)(G*1);V$4,D;A(D)(F*1),D;C	8(J),G;K$64,D;A$262,D;A$6,J;t	J,D;A	D,(F)(G*1);V	L,(F)(N*1)
f
ad:W	J,J;A$2,G;A$8513877,M;A	J,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Y	af;ae:
f
af:B	32(F),D;B	72a,G;A$0,(D)(G*1)
f

TEXT ·Fn10924(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
AK	AL,(D);K	J,J;Y	a1;B	32(D),G;C	16(J),F;A(G)(F*1),F;I	F,$2;S	a3;I	J,$8746093;S	a0;W	N,N;R	b8;a0:C	20(J),H;A$8746113,D;A$2,M;R	b6;a1:A$1,D;a2:U	AL,D
A D,r0+16(FP)
f
a3:I	F,$3;S	a5;I	J,$8578796;S	a4;W	N,N;R	b4;a4:C	20(J),H;A$8578816,D;A$3,M;R	b2;a5:I	F,$4;S	a7;I	J,$8879586;S	a6;W	N,N;R	b0;a6:C	20(J),H;A$8879606,D;A$4,M;R	ay;a7:I	F,$6;S	aj;C	20(J),F;I	J,$8636934;S	a8;W	N,N;R	ac;a8:A	F,D;A$8636954,H;A$6,M;R	aa;a9:AH	M;s	F;s	H;aa:A	F,N;U(N)(G*1),N;B	·_consts+776(SB),T;V	T,N;U(N)(G*1),N;A	H,L;U(L)(G*1),L;V	L,T;U(T)(G*1),T;I	T,N;S	ab;I	M,$1;S	a9;A	D,F;W	N,N;R	ac;ab:v	T,N;A	D,F;ac:K	N,N;Y	ae;I	J,$8453698;S	ad;W	M,M;R	ai;ad:A$8453718,D;A$6,H;R	ag;ae:A$2,D;R	a2;af:AH	H;s	F;s	D;ag:A	F,M;U(M)(G*1),M;B	·_consts+776(SB),N;V	N,M;U(M)(G*1),M;A	D,T;U(T)(G*1),T;V	T,N;U(N)(G*1),N;I	N,M;S	ah;I	H,$1;S	af;W	M,M;R	ai;ah:v	N,M;ai:K	M,M;Y	ak;aj:C	20(J),F;R	am;ak:A$1,D;R	a2;al:A	J,F;am:C	1(F),J;A	F,H;r	G,H;y(H),H;U	SIB,M;I	M,$32;S	an;A	J,F;R	am;an:C-14(H),N;I	N,$-6;AD	al;I	M,$43;S	ao;A$1,D;R	ap;ao:I	M,$45;S	aq;W	D,D;ap:A	J,M;r	G,M;y(M),H;R	ar;aq:A	F,J;A$1,D;ar:C-48(H),F;I	F,$9;AD	as;s	J;W	H,H;R	aw;as:W	G,G;at:B	G,F;NEGQ	G;K	D,D;CMOVQNE	G,F;U	DL,G;l	G,$2;w	au;A$1,F;au:A	F,D;R	a2;av:s	J;A	M,F;aw:r	H,H;AY(H)(H*4),H;A	J,M;r	G,M;y(M),M;V$-48,M;A	F,F;SUBQ	F,H;I	M,$10;AF	av;B	H,G;R	at;ax:AH	M;s	H;s	D;ay:A	H,N;U(N)(G*1),N;B	·_consts+776(SB),T;V	T,N;U(N)(G*1),N;A	D,L;U(L)(G*1),L;V	L,T;U(T)(G*1),T;I	T,N;S	az;I	M,$1;S	ax;W	N,N;R	b0;az:v	T,N;b0:K	N,N;S	a7;A$1,D;R	a2;b1:AH	M;s	H;s	D;b2:A	H,N;U(N)(G*1),N;B	·_consts+776(SB),T;V	T,N;U(N)(G*1),N;A	D,L;U(L)(G*1),L;V	L,T;U(T)(G*1),T;I	T,N;S	b3;I	M,$1;S	b1;W	N,N;R	b4;b3:v	T,N;b4:K	N,N;S	a5;A$1,D;R	a2;b5:AH	M;s	H;s	D;b6:A	H,N;U(N)(G*1),N;B	·_consts+776(SB),T;V	T,N;U(N)(G*1),N;A	D,L;U(L)(G*1),L;V	L,T;U(T)(G*1),T;I	T,N;S	b7;I	M,$1;S	b5;W	N,N;R	b8;b7:v	T,N;b8:K	N,N;S	a3;A$1,D;R	a2

TEXT ·Fn10974(SB),$88-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AK	AL,(D);C	28(G),J;k$-8,J;B D,(j);A J,8a;O ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a5;A	D,56a;B	32(G),F;C	16(D),H
A	l1+12(FP),M
A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B	H,64a;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a0;B	F,72a;C	20(D),J;B	G,D
A	l0+8(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	56a,D
B	m+0(FP),G
B	72a,F
A	l1+12(FP),M
a0:C(M)(D*1),H;C	20(H),H;A	H,H;z$0,(F)(H*1);B	G,D;A$1,J;A$44,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11470(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a5;B	32(F),G;A	56a,H;C	4(H),M;U(M)(G*1),N;AE$6,N;AF	a1;B	64a,N;s(G)(N*1);R	a2;a1:B	64a,N;a2:A	M,60a;C	12(D),T
A	l3+20(FP),L
A	L,(G)(T*1);A	D,T;A	H,(G)(T*1);C	4(D),T
A	l4+24(FP),Q
k$-61456,Q;A	Q,(G)(T*1);K	L,L;Y	a3;C	4095(L),T;k$-4096,T;R	a4;a3:A$16384,T;a4:A	D,52a;C	20(D),H;A	T,(G)(H*1);B	F,D;A	T,J;B D,(j);A J,8a;O ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a5;B	32(G),F;A	52a,H;C	40(H),M
A	l2+16(FP),N
A	N,(F)(M*1);C	16(H),M;A	D,(F)(M*1);A	60a,M;U(M)(F*1),M;AE$6,M;AF	a7;B	64a,M;A(F)(M*1),N;C-1(N),T;A	T,(F)(M*1);I	N,$1;S	a7;B	G,D;A	56a,J;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:W	D,D
A D,r0+32(FP)
f
a6:A	52a,H;a7:A	H,D
A D,r0+32(FP)
f

TEXT ·Fn11047(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
A	80(D),G;A	96(D),F;A	G,H;v	F,G;I	G,$65536;AN	a0;O Hp28(SB);R	a8;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;C-32(H),F;A	F,80(D);B	·_consts+784(SB),F;U(F)(G*1),F;K	F,F;Y	a1;B	·_consts+800(SB),F;A(G)(F*1),F;A(F)(G*1),H;C-1(H),M;A	M,(G)(F*1);I	H,$1;S	a1;B	·_consts+800(SB),F;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;a1:B D,(j);O ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	a4;B	32(G),F;B	·_consts+792(SB),H;A$775,(F)(H*1);B	·_consts+800(SB),H;A	D,(F)(H*1);B	·_consts+808(SB),H;A(H)(F*1),J;K	J,J;Y	a3;A	D,60a;A	J,56a;B	G,D;A$69,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	D,M;U(M)(H*1),M;I	M,$69;A$0,M;AI	D,M;K	M,M;S	a2;B	F,D;A	56a,J;A$101,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	D,M;U(M)(H*1),M;I	M,$101;A$0,M;AI	D,M;K	M,M;S	a2;B	F,G;A	60a,D;R	a3;a2:r	·_consts+816(SB),H;E(H),H;B	64(F),M;l	M,H;w	a7;B	56(F),M;AB$4,H;B(M)(H*1),D;B	8(M)(H*1),H;B	Ty0(SB),J;l	D,J;S	a6;B(H),G;B	F,D;A$28086424,J;B	H,F;n$-32;O	G;n$32
B	m+0(FP),D
I	40(D),$0;S	a4;B	32(D),G;r	·_consts+800(SB),G;A(G),G;A	G,D
B	m+0(FP),G
a3:A	D,J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn11050(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A$28089216,J
A	l0+8(FP),G
A$28086424,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13286(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:W	D,D
A D,r0+16(FP)
f
a5:B	32(F),G;B	·_consts+800(SB),J;A(G)(J*1),J;s(G)(J*1);V$32,80(F);W	D,D
A D,r0+16(FP)
f
a6:B	Ty1(SB),G;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn11153(SB),$112-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);I	G,$4;S	a0;A$-1,D;R	a5;a0:B	32(D),F;C	4(J),N;A(N)(F*1),N;A(N)(F*1),T;K	T,T;S	a1;A$-1,D;R	a5;a1:
B	D,m+0(FP)
A	T,L;A(F)(L*1),F;I	F,$27830688;Y	a7;K	M,M;Y	a6
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	N,96a;W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn11160(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a8;B	32(G),F;K	D,D;S	a4
A	l0+8(FP),X
V$116,X;A(X)(F*1),X;K	X,X;Y	a2;V$20,X;A(X)(F*1),F;R	a3;a2:W	F,F;a3:B	G,D;W	J,J;A	F,G;A$8,M;A$2,H;A$1,N;A$17,T;A$9474082,L;A	J,Q;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;A L,32a;A Q,36a;O ·gcasmFwdFn11192(SB)
B	m+0(FP),F
I	40(F),$0;S	a8;A$-1,D
A D,r0+24(FP)
f
a4:A	D,84a;B	96a,H;A(H)(F*1),H;V$4,H;A(H)(F*1),H;A(H)(F*1),H;C	16(H),N;A(N)(F*1),M;C	20(H),F;A	D,J;B	G,D;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11217(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;S	a8;B	32(D),F;B	96a,H;A(H)(F*1),J;C	120(J),H;B(F)(H*1),F;B	F,88a;A$3,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11206(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a8;B	32(D),F;B	96a,H;A	84a,N;A	N,(F)(H*1);C	156(N),T
A	l0+8(FP),L
A	L,(F)(T*1);C	80(N),T;g(F)(T*1),L;AQ$16,L;AG	L,(F)(T*1);V$100,N;AQ$128,(F)(N*1);A(H)(F*1),J;B	88a,G;W	M,M;B D,(j);A J,8a;B G,16a;A M,24a;O ·gcasmFwdFn11225(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;S	a8;B	32(D),F;B	96a,N;A(N)(F*1),J
A	l1+12(FP),G
A	l2+16(FP),M
A$1,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11115(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a8;a5:
A D,r0+24(FP)
f
a6:K	G,G;A$0,D;A$-1,G;t	G,D
A D,r0+24(FP)
f
a7:A	T,J;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11115(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:W	D,D
A D,r0+24(FP)
f
a9:
A D,r0+24(FP)
f

TEXT ·Fn11203(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AK	AL,(D);B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A$28089568,J
A	l0+8(FP),G
A	D,M
B	m+0(FP),D
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13251(SB);E 24a,D;K	D,D;Y	a1
B	m+0(FP),F
B	32(F),H;A	D,M;A(M)(H*1),M;C	16(M),N;A(N)(H*1),G;B	·_consts+592(SB),N;A(N)(H*1),N;I	N,G;S	a0
A	l1+12(FP),N
K	N,N;Y	a2;C	20(M),T;A(T)(H*1),J;A	N,N;B	N,56a;A	J,(H)(N*1);B	·_consts+824(SB),T;A(T)(H*1),T;K	T,T;Y	a3;B	·_consts+832(SB),L;B	·_consts+840(SB),Q;A(L)(H*1),L;A(Q)(H*1),Q;R	a7;a0:A$1,D
A D,r0+16(FP)
f
a1:A$2,D
A D,r0+16(FP)
f
a2:W	D,D
A D,r0+16(FP)
f
a3:A	M,M;s(H)(M*1);B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn13502(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a4;B	32(F),H;B	56a,G;A(G)(H*1),J;R	a5;a4:W	D,D
A D,r0+16(FP)
f
a5:C	104(J),G;A	D,(H)(G*1);R	a2;a6:A	L,X;AA$2,X;k$16,X;v	X,Q;V$32,Q;AH	T;a7:C	8(Q),X;A	X,X;U(H)(X*1),X;K	X,X;Y	a8;A	Q,X;A(X)(H*1),X;C	20(X),Z;A(Z)(H*1),Z;I	Z,J;Y	a9;a8:I	T,$1;S	a6;R	a3;a9:A	X,G;s(H)(G*1);A	X,D;R	a5

TEXT ·Fn11317(SB),$88-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;A	H,76a;C-16(H),N;A	N,80(D);C	8(J),N;U(N)(F*1),T;C-1(T),L;I	L,$2;AF	a0;I	T,$252;Y	a1;A$-1,G;R	a7;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A$508,(F)(N*1);B D,(j);O ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),F
A	l0+8(FP),H
A	H,N;A	D,(F)(N*1);B	G,D
A	l1+12(FP),G
A	H,J;A	76a,H
A	l2+16(FP),M
a1:C	8(M),N;U(F)(N*1),N;I	N,$6;S	a5;A	J,N;A	M,T;A(T)(F*1),T;C	20(T),L;r	F,L;y(L),L;A(F)(N*1),J;I	L,$57;AM	a8;C	16(T),N;A(N)(F*1),N;I	L,$47;AM	a2;I	L,$45;S	a8;C	21(T),L;U(L)(F*1),L;V$-58,L;U	R10B,L;I	L,$246;AF	a8;a2:C	20(T),L;A	L,L;U(F)(L*1),Q;I	Q,$45;AT	R12B;U	R12B,X;C(X)(T*1),Z;C	20(Z),Z;A	Z,Z;r	F,Z;y(Z),Z;I	N,$1;SETHI	R15B;U	R15B,d;l	Z,$48;AT	DIB;U	DIB,M;K	d,M;S	a4;A	N,d;v	X,N;I	N,$19;AM	a3;I	Q,$45;A$1,N;A$2,Q;AI	Q,N;C-8(H),Q;r$-48,Z;A	Q,Q;B	Z,(F)(Q*1);I	d,N;Y	ac;A	X,N;Am	X;V	d,X;C(N)(T*1),N;C	21(N),N;R	ah;a3:W	M,M;R	ab;a4:W	M,M;R	ab;a5:A$-1,G;R	a7;a6:W	D,D
A D,r0+24(FP)
f
a7:A	H,80(D);A	G,D
A D,r0+24(FP)
f
a8:A	G,M;A	T,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13286(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a6;B	32(F),G;a9:C	9(D),J;U(J)(G*1),J;K	J,J;S	aa;B	F,D;A	76a,H;W	G,G;R	a7;aa:A	D,J;A(G)(J*1),J;s(G)(J*1);B	F,D;A	76a,H;W	G,G;R	a7;ab:K	M,M;Y	a8;V$-8,H;B(F)(H*1),F;A	G,M;B	F,G;B D,(j);A J,8a;B G,16a;A M,24a;O ·gcasmFwdFn13303(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a6;B	32(F),G;R	a9;ac:U(F)(L*1),N;I	N,$45;S	ae;AY-1(Z),N;Aa	N,N;AN	ad;W	M,M;R	ab;ad:NEGQ	Z;B	Z,(F)(Q*1);R	af;ae:Aa	Z,Z;AN	af;W	M,M;R	ab;af:A$1,M;R	ab;ag:AH	X;s	N;ah:A	N,d;U(F)(d*1),d;V$-48,d;U	R15B,M;I	M,$9;AD	ai;r	Z,Z;AY(Z)(Z*4),Z;A	d,d;U	R15B,d;r	d,Z;B	Z,(F)(Q*1);I	X,$1;S	ag;R	ac;ai:W	M,M;R	ab

TEXT ·Fn11386(SB),$104-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;K	J,J;Y	a7;C	8(M),H;B(H)(F*1),N;Aa	N,N;S	a0
A	J,l0+8(FP)
A	H,76a;A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),F;A	76a,G;B(G)(F*1),N
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
a0:C	232(J),H;A(H)(F*1),H;C	228(J),T;A(T)(F*1),T;AQ	N,T;C(H)(T*4),T;A	T,T;A(T)(F*1),T;I	T,$-1;S	a1;W	T,T;R	a6;a1:C(H)(T*1),L;C	24(L),L;A	L,L;A(L)(F*1),L;V	H,T;I	M,L;Y	a6;A	H,60a;B	N,88a;a2:C	16(T),Q;B(Q)(F*1),Q;l	Q,N;S	a3;K	L,L;Y	a3;C	16(L),Q;A(Q)(F*1),Q;C	16(M),X;A(F)(X*1),X;I	X,Q;S	a3;A	T,68a;C	20(L),J;C	20(M),G;A	Q,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a5;B	F,D
A	l1+12(FP),G
A	l2+16(FP),M
B	88a,N;A	68a,T;B	H,F;A	60a,H;a3:V$12,T;A(T)(F*1),T;I	T,$-1;Y	a4;C(T)(H*1),L;C	24(L),L;A	L,L;A(F)(L*1),L;V	H,T;I	M,L;S	a2;R	a6;a4:W	T,T;R	a6;a5:B	F,D
A	l1+12(FP),G
A	l2+16(FP),M
B	H,F;A	68a,T;a6:K	T,T;S	aa;a7:B	·_consts+848(SB),H;C	8(M),N;B(F)(N*1),T;A(H)(F*1),H;Aa	T,T;S	a8;A	H,72a;A	N,76a;A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),F;A	76a,G;B(G)(F*1),T
A	l1+12(FP),G
A	72a,H
A	l2+16(FP),M
a8:C	16(H),N;A(F)(N*1),N;V$12,H;A(H)(F*1),H;AQ	T,H;C(N)(H*4),H;A	H,H;A(H)(F*1),H;I	H,$-1;S	a9;W	H,H;R	af;a9:C(N)(H*1),L;C	24(L),L;A	L,L;A(L)(F*1),L;V	N,H;I	M,L;Y	af;A	N,56a;B	T,80a;R	ab;aa:A	T,G;A(F)(G*1),D
A D,r0+24(FP)
f
ab:C	16(H),Q;B(Q)(F*1),Q;l	Q,T;S	ac;K	L,L;Y	ac;C	16(L),Q;A(Q)(F*1),Q;C	16(M),X;A(F)(X*1),X;I	X,Q;S	ac;A	H,64a;C	20(L),J;C	20(M),G;A	Q,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	ae;B	F,D
A	l1+12(FP),G
A	l2+16(FP),M
A	56a,N;B	80a,T;B	H,F;A	64a,H;ac:V$12,H;A(H)(F*1),H;I	H,$-1;Y	ad;C(H)(N*1),L;C	24(L),L;A	L,L;A(F)(L*1),L;V	N,H;I	M,L;S	ab;R	af;ad:W	H,H;R	af;ae:
A	l1+12(FP),G
A	l2+16(FP),M
B	H,F;A	64a,H;af:K	H,H;Y	aj;K	G,G;Y	ag;C	104(G),J;A(F)(J*1),J;R	ah;ag:W	J,J;ah:A	H,N;A(F)(N*1),N;C	17(N),T;U(F)(T*1),T;AE$2,T;AC	ai;B	·_consts+856(SB),T;U(F)(T*1),T;AE$4,T;AF	aj;B	·_consts+864(SB),T;B	·_consts+872(SB),L;A(F)(L*1),L;V$16,L;A(F)(L*1),L;v	L,H;Af$5,H;A(F)(T*1),T;I	T,H;AD	ao;ai:A	N,H;U(F)(H*1),H;I	H,$2;S	ao;C	360(N),H;A(F)(H*1),H;K	H,H;Y	aj;I	J,H;Y	ao;aj:K	G,G;Y	an;V$12,G;A(F)(G*1),G;K	G,G;Y	am;C	4(G),J;A(F)(J*1),J;C	16(J),H;A(F)(H*1),H;C	16(M),N;A(F)(N*1),N;I	H,N;S	al;V$20,J;C	20(M),H;I	H,J;Y	ak;K	N,N;Y	ar;A	N,D;R	at;ak:W	D,D;R	ap;al:W	N,N;R	ao;am:W	N,N;R	ao;an:W	N,N;ao:A	N,D
A D,r0+24(FP)
f
ap:K	D,D;Y	aq;W	N,N;R	ao;aq:A	G,N;R	ao;ar:I	N,N;Av	DL;U	DL,D;v	D,D;R	ap;as:AH	N;s	J;s	H;at:A	J,M;U(F)(M*1),M;B	·_consts+776(SB),T;V	T,M;U(F)(M*1),M;A	H,L;U(F)(L*1),L;V	L,T;U(F)(T*1),T;I	T,M;S	au;I	N,$1;S	as;A	D,N;R	ar;au:v	T,M;A	M,D;R	ap

TEXT ·Fn11489(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;r	·_consts+880(SB),F;A(F),F;A	F,56a;A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn11431(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6
A	l0+8(FP),J
K	J,J;Y	a8;A	D,52a;B	32(G),F;A	56a,H;C	240(H),N;U(N)(F*1),T;A	J,L;v	T,L;A	L,Q;k$2097151,L;K	L,L;Y	a3;A	Q,N;k$-2097152,Q;A(F)(Q*1),Q;I	Q,H;S	a2;k$-2097152,N;u$10,L;k$2044,L;AQ	L,N;C	432(N),H;A(H)(F*1),H;K	H,H;AN	a0;k$31,H;B	·_consts+888(SB),N;C(N)(H*4),H;A	H,H;A(H)(F*1),F;R	a4;a0:I	H,$1073741823;w	a1;AA$12,H;k$4190208,H;A	H,F;R	a4;a1:B	G,D;A$9034478,J;B D,(j);A J,8a;O ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;S	a6;O Hp28(SB);R	aa;a2:B	G,D;A$9034478,J;B D,(j);A J,8a;O ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;S	a6;O Hp28(SB);R	a9;a3:A	N,60a;B	G,D;A	H,J;A	Q,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11432(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;B	32(F),N;A	60a,L;U(L)(N*1),T;B	F,G
A	l0+8(FP),J
A	D,F;A	52a,D;a4:C(T)(T*1),H;v	H,F
A	l1+12(FP),M
I	M,F;Ak	F,M;K	M,M;Y	a5;A	D,F;B	G,D;A	J,H;A	F,J;A	H,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),G
A	l0+8(FP),J
a5:B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn11490(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:W	D,D
A D,r0+16(FP)
f
a7:A	52a,D;a8:
A D,r0+16(FP)
f
a9:R	a9;aa:R	aa

TEXT ·Fn11664(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(J),H;A(H)(F*1),M;I	M,$4;AF	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,60a;U	Popcnt(SB),H;K	H,H;Y	a0;W	H,H;POPCNTL	M,H;R	a1;a0:B	F,64a;A	M,D;A D,(j);O ·gcasmBitsOnesCount32(SB);B 8a,D
A	l1+12(FP),G
B	64a,F
A	l0+8(FP),J
A	60a,M;B	D,H
B	m+0(FP),D
a1:I	H,$1;AD	a5;A	M,H;AA$3,H;C	16(H),N;B	·_consts+896(SB),T;A(F)(T*1),T;C	4(T),L;A(L)(F*1),L;A	T,Q;A(Q)(F*1),X;A	L,Z;v	X,L;I	L,N;AF	a2;C(X)(M*8),H;C	16(H),H;A	H,(F)(Q*1);R	a3;a2:A	T,56a;C	32(H),G;v	T,Z;I	Z,G;Ag	G,Z;A	Z,48a;A	Z,J;B D,(j);A J,8a;O ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),F;C	8(D),H;A	56a,N;A	N,(F)(H*1);B	·_consts+896(SB),H;A	D,(F)(H*1);C	4(D),H;A	48a,N;V	D,N;A	N,(F)(H*1);A	D,H;A	60a,M;C(D)(M*8),N;C	32(N),N;A	N,(F)(H*1);C	16(D),X;B	G,D
A	l1+12(FP),G
A	l0+8(FP),J
a3:AA$2,M;I	M,$-12;Y	a4;A	X,52a;B	F,72a;V$12,M;A	J,G;A	X,J;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
A	l1+12(FP),G
B	72a,F;A	52a,X;a4:C	8(X),J;A(F)(J*1),M;A	X,J;a5:C	8(J),H;C	1(M),N;A	N,(F)(H*1);C(J)(M*4),H;C	12(H),H;A	H,H;A	G,(F)(H*1);A	J,D
A D,r0+16(FP)
f
a6:W	D,D
A D,r0+16(FP)
f

TEXT ·Fn1167(SB),$104-52
P
B m+0(FP),D
E l0+8(FP),J
AJ l1+16(FP),X0
AJ l2+24(FP),X1
AJ l3+32(FP),X2
AJ l4+40(FP),X3
B	32(D),F;A	80(D),M;C-96(M),T;A	T,80(D);C	60(J),L;A(F)(L*1),L;K	L,L;S	a0;W	G,G;R	ar;a0:C	504(J),L;s(F)(L*1);C-8(M),L;A$4,(F)(L*1);C-24(M),L;A$4,(F)(L*1);C-40(M),L;A$4,(F)(L*1);C-56(M),L;A$4,(F)(L*1);C-72(M),L;A$776,(F)(L*1);AS	X3,X3;S	a1;JPC	a2;a1:W	L,L;R	a5;a2:AJ	·gcf64_c3e0000000000000(SB),X4;AS	X3,X4;AF	a3;B$-9223372036854775808,L;R	a5;a3:AJ	·gcf64_43e0000000000000(SB),X5;AS	X5,X3;AF	a4;B$9223372036854775807,L;R	a5;a4:An	X3,L;a5:C-16(M),Q;B	L,(F)(Q*1);AS	X2,X2;S	a6;JPC	a7;a6:W	L,L;R	aa;a7:AJ	·gcf64_c3e0000000000000(SB),X3;AS	X2,X3;AF	a8;B$-9223372036854775808,L;R	aa;a8:AJ	·gcf64_43e0000000000000(SB),X4;AS	X4,X2;AF	a9;B$9223372036854775807,L;R	aa;a9:An	X2,L;aa:C-32(M),Q;B	L,(F)(Q*1);AS	X1,X1;S	ab;JPC	ac;ab:W	L,L;R	af;ac:AJ	·gcf64_c3e0000000000000(SB),X2;AS	X1,X2;AF	ad;B$-9223372036854775808,L;R	af;ad:AJ	·gcf64_43e0000000000000(SB),X3;AS	X3,X1;AF	ae;B$9223372036854775807,L;R	af;ae:An	X1,L;af:C-48(M),Q;B	L,(F)(Q*1);AS	X0,X0;S	ag;JPC	ah;ag:W	L,L;R	ak;ah:AJ	·gcf64_c3e0000000000000(SB),X1;AS	X0,X1;AF	ai;B$-9223372036854775808,L;R	ak;ai:AJ	·gcf64_43e0000000000000(SB),X1;AS	X1,X0;AF	aj;B$9223372036854775807,L;R	ak;aj:An	X0,L;ak:
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,68a;A	T,76a;C-64(M),Q;B	L,(F)(Q*1);C-80(M),L;C	504(J),Q;A	Q,(F)(L*1);C	60(J),G;C-80(M),N;A	N,84a;A	T,M;A$5,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn1191(SB)
B	m+0(FP),D
I	40(D),$0;S	ap;B	32(D),F;A	68a,H;C-88(H),M;U(M)(F*1),F;K	F,F;S	al;A$1,G;R	ao;al:A	M,80a
A	l0+8(FP),J
A$1,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn1136(SB)
B	m+0(FP),D
I	40(D),$0;S	ap;B	32(D),F;A	80a,H;U(H)(F*1),H;I	H,$4;S	am;A	76a,G;A	G,G;B(F)(G*1),G;R	an;am:A	76a,J;W	G,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn13641(SB);B 16a,D
B	m+0(FP),F
I	40(F),$0;S	ap;B	D,88a;B	F,D;A	76a,J;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;S	ap;B	88a,G;an:Aa	G,G;AU	CL;U	CL,G;ao:A	G,72a;A	84a,J;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Y	aq;ap:W	D,D
A D,r0+48(FP)
f
aq:B	G,D;A	68a,M;A	72a,G;ar:A	M,80(D);A	G,D
A D,r0+48(FP)
f

TEXT ·Fn1177(SB),$104-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-80(F),H;B	32(D),M;A	H,80(D);K	J,J;Y	a5;A	J,N;A(N)(M*1),M;K	M,M;AO	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	F,68a;A	H,64a;B	N,80a;W	M,M;R	a1;a0:A	F,M;a1:A	M,56a;B D,(j);O ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	a3;B	32(G),F;A	68a,H;C-8(H),N;A$775,(F)(N*1);C-16(H),N;A	D,(F)(N*1)
A	l0+8(FP),N
C	4(N),T;A(T)(F*1),T;A	56a,L;C(T)(L*4),T;A	T,T;A(T)(F*1),T;K	T,T;S	a7;a2:
A	l1+12(FP),M
A	M,M;A(M)(F*1),J;C-16(H),F;B	G,D;A	F,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn13301(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),G;A	56a,F;s	F;B	80a,J;A(G)(J*1),G;I	G,F;AM	a0;R	a4;a3:
f
a4:A	68a,F;a5:A	F,80(D)
f
a6:B	D,G
A	l0+8(FP),N
A	56a,L;A	H,T;A	68a,H;a7:A	T,Q;A(Q)(F*1),X;A	64a,J;A	J,Z;W	X,Z;K$3,Z;Y	a8;A	J,D;A$64,Z;R	ao;a8:K$3,X;S	a9;A	J,D;A$64,M;R	ad;a9:A	X,Z;U(Z)(F*1),Z;A	J,d;z	R13B,(F)(d*1);K	Z,Z;Y	ah;C	1(X),Z;C-79(H),d;K$3,Z;S	aa;A	J,D;A	Z,X;A	d,J;A$63,M;R	ad;aa:A	Z,Z;U(Z)(F*1),Z;A	d,D;z	R13B,(F)(D*1);K	Z,Z;Y	ag;C	2(X),Z;C-78(H),d;K$3,Z;S	ab;A	J,D;A	Z,X;A	d,J;A$62,M;R	ad;ab:A	Z,Z;U(Z)(F*1),Z;A	d,D;z	R13B,(F)(D*1);K	Z,Z;Y	af;C	3(X),Z;C-77(H),d;K$3,Z;S	ac;A	J,D;A	Z,X;A	d,J;A$61,M;R	ad;ac:A	Z,Z;U(Z)(F*1),Z;A	d,D;z	R13B,(F)(D*1);K	Z,Z;Y	ae;C-76(H),Z;V$4,X;A	J,D;A	Z,J;A$60,M;ad:A	X,Z;U(F)(Z*1),Z;K	Z,Z;S	an;R	ai;ae:A	J,D;A$61,M;A	d,J;R	ai;af:A	J,D;A$62,M;A	d,J;R	ai;ag:A	J,D;A$63,M;A	d,J;R	ai;ah:A	J,D;A$64,M;ai:A	T,60a;B	Q,72a;K	M,M;Y	aj;B	F,88a;B	G,D;W	G,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB);A	64a,D
B	m+0(FP),G
B	88a,F;A	68a,H;aj:V$-17,H;z$0,(F)(H*1);A	D,J;A$64,M;B	G,D;A$58,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn37982(SB);E 24a,D;K	D,D;Y	ak
B	m+0(FP),G
B	32(G),F;A	D,H;z$0,(F)(H*1);B	G,D;A	64a,J;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;B	72a,H;A(F)(H*1),F;A	68a,J;V$-16,J;C(F)(D*1),H;C	1(H),H;A	D,M;B	G,D;A	64a,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11555(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),F;R	al;ak:
B	m+0(FP),D
W	J,J;A$2,G;A$8702754,M;A	J,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),F;al:A	60a,H;V$4,H;A(H)(F*1),H;K	H,H;S	a6;B	D,G;A	68a,H;R	a2;am:A	Z,M;A	d,J;an:A	X,Z;A(Z)(F*1),Z;C-16843008(Z),d;Aw	d;AQ	Z,d;k$-2139062144,d;I	d,$-2139062144;S	ap;A	J,d;A	Z,(F)(d*1);C-4(M),Z;C	4(J),d;V$4,X;I	Z,$3;AD	am;A	d,J;ao:K	Z,Z;S	ar;R	as;ap:A	M,Z;R	ar;aq:AH	Z;s	X;A	d,J;ar:A	X,d;U(F)(d*1),d;A	J,M;z	R15B,(F)(M*1);K	d,d;Y	at;C	1(J),d;I	Z,$1;S	aq;A	d,J;as:W	M,M;R	ai;at:A	Z,M;R	ai

TEXT ·Fn1180(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,68a;C-16(M),T;A	T,80(D);C	28(J),L;A(L)(F*1),L;I	L,$1;S	a1;B	·_consts+40(SB),L;C	56(J),Q;U(Q)(F*1),Q;C	48(J),X;A(L)(F*1),L;I	Q,$8;S	a5;A	X,Q;A(Q)(F*1),Q;K	L,L;Y	a7;C	16(Q),Z;A(Z)(F*1),Z;I	Z,L;Y	a7;C	16(L),d;U(F)(d*1),d;AE$0,d;AC	af;C	312(Z),d;A(d)(F*1),d;K	d,d;Y	a0;V$328,Z;A(Z)(F*1),Z;AH	d;R	ai;a0:W	d,d;R	ag;a1:A$1,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	a2;A$1,G;W	F,F;W	J,J;W	H,H;W	M,M;R	a3;a2:
f
a3:A	M,N;A	J,M;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	a2;a4:A	68a,D;A	D,80(F)
f
a5:K	L,L;S	a6;A$9,G;A$1,F;W	J,J;A$18,H;A	X,M;R	a3;a6:C	4(L),T;A(T)(F*1),J;V$20,J;A$3,G;A$1,F;W	H,H;A	X,M;R	a3;a7:C-48(Q),H;A	H,H;U(H)(F*1),H;I	H,$1;Y	a8;B	D,F;R	a4;a8:B	·_consts+48(SB),H;A(H)(F*1),H;K	H,H;S	a9;W	H,H;R	ae;a9:C	12(H),N;A(N)(F*1),N;A	N,L;U(L)(F*1),L;I	L,$1;Y	ab;A	H,H;A(H)(F*1),H;C	24(H),Q;U(Q)(F*1),Q;k$252,Q;I	Q,$204;S	aa;B	·_consts+56(SB),Q;A(Q)(F*1),Q;V$16,H;A(H)(F*1),H;C(Q)(H*4),H;A	H,H;A(H)(F*1),N;A	N,H;U(H)(F*1),L;aa:I	L,$1;S	ac;ab:C	8(N),H;A(H)(F*1),H;V$20,H;R	ae;ac:I	L,$2;S	ad;C	8(N),H;A(H)(F*1),H;C	20(H),N;K	H,H;A$8749315,H;t	N,H;R	ae;ad:W	H,H;ae:A	T,N;A	H,(F)(N*1);W	J,J;A$8812605,G;A	T,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	a2;R	a4;af:V$8,Z;A(Z)(F*1),Z;I	Z,L;AT	R15B;U	R15B,d;Y	ag;K	Z,Z;S	af;ag:K	d,d;Y	a5;R	a7;ah:V$4,Z;AH	d;ai:A	Z,G;A(F)(G*1),G;I	G,L;AT	CL;U	CL,G;Y	aj;K	d,d;S	ah;A	G,d;R	ag;aj:A	G,d;R	ag

TEXT ·Fn11954(SB),$88-12
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	80(D),M;A	M,76a;C-64(M),L;A	L,80(D);C	16(J),L;AQ$8192,(F)(L*1);C-8(M),L;A$0,(F)(L*1);B	·_consts+904(SB),L;A(F)(L*1),L;V$196,L;A(L)(F*1),G;B	·_consts+912(SB),L;B(L)(F*1),L;C-48(M),Q;B	L,(F)(Q*1);C-16(M),F;C-48(M),T;A	F,M;A$129,H;W	N,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn11611(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;S	a4;B	32(D),F
A	l0+8(FP),J
C	348(J),L;A(L)(F*1),L;K	L,L;Y	a5;A	76a,M;C-24(M),Q;A$0,(F)(Q*1);C-40(M),Q;A$0,(F)(Q*1);I	L,$13;S	a0;A$2097152,L;R	a3;a0:I	L,$16;S	a1;A$1022,L;R	a3;a1:I	L,$18;S	a2;A$12,L;R	a3;a2:E	L,G;A$1,L;AA	G,L;a3:C-36(M),X;A	L,(F)(X*1);B	·_consts+904(SB),L;A(F)(L*1),L;V$92,L;A(L)(F*1),G;B(Q)(F*1),L;C-56(M),Q;B	L,(F)(Q*1);C-32(M),F;C-56(M),T;A	F,M;A$129,H;W	N,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn11611(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a4:
f
a5:B	D,F;a6:A	76a,D;A	D,80(F)
f

TEXT ·Fn12307(SB),$72-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;A	N,52a;C-16(N),T;A	T,80(D);C	8(G),L;U(L)(F*1),L;I	L,$6;S	a0;A	G,L;A(L)(F*1),L;W	G,G;R	a1;a0:
A	J,l0+8(FP)
A	T,56a;A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn13655(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	aq;B	32(G),F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	52a,N;A	56a,T;A	D,L;A	L,G
B	m+0(FP),D
a1:C	24(M),Q;C	8(J),X;U(F)(X*1),X;U(Q)(F*1),Q;I	X,$10;S	a2;A	J,Z;A(Z)(F*1),J;C	16(J),Z;U(F)(Z*1),X;V$8,J;a2:U	R12B,X;V$-2,X;E	X,X;l	X,$17;AD	ai;AY ·Fn12307_jt218(SB),Z;R(Z)(X*8);c$0x0F;c$0x1F;c$0x80;q$0x27CFB6C9;c$0x0F;c$0x1F;c$0x80;q$0xD8304936;R a3;c$0x0F;c$0x1F;c$0x80;q$0x27DE2696;c$0x0F;c$0x1F;c$0x80;q$0xD821D969;R a4;c$0x0F;c$0x1F;c$0x80;q$0x27E1401F;c$0x0F;c$0x1F;c$0x80;q$0xD81EBFE0;R a5;c$0x0F;c$0x1F;c$0x80;q$0x27E14DB7;c$0x0F;c$0x1F;c$0x80;q$0xD81EB248;R a6;c$0x0F;c$0x1F;c$0x80;q$0x27D824CB;c$0x0F;c$0x1F;c$0x80;q$0xD827DB34;R a7;c$0x0F;c$0x1F;c$0x80;q$0x27DB4007;c$0x0F;c$0x1F;c$0x80;q$0xD824BFF8;R a8;c$0x0F;c$0x1F;c$0x80;q$0x27DB3422;c$0x0F;c$0x1F;c$0x80;q$0xD824CBDD;R a9;c$0x0F;c$0x1F;c$0x80;q$0x2D141C47;c$0x0F;c$0x1F;c$0x80;q$0xD2EBE3B8;R aa;c$0x0F;c$0x1F;c$0x80;q$0x2D0BAADF;c$0x0F;c$0x1F;c$0x80;q$0xD2F45520;R af;c$0x0F;c$0x1F;c$0x80;q$0x2D140CFC;c$0x0F;c$0x1F;c$0x80;q$0xD2EBF303;R ab;c$0x0F;c$0x1F;c$0x80;q$0x2D1D2850;c$0x0F;c$0x1F;c$0x80;q$0xD2E2D7AF;R ac;c$0x0F;c$0x1F;c$0x80;q$0x2D1A13E0;c$0x0F;c$0x1F;c$0x80;q$0xD2E5EC1F;R ad;c$0x0F;c$0x1F;c$0x80;q$0x2D1A2691;c$0x0F;c$0x1F;c$0x80;q$0xD2E5D96E;R ae;c$0x0F;c$0x1F;c$0x80;q$0x2D0899D5;c$0x0F;c$0x1F;c$0x80;q$0xD2F7662A;R ag;c$0x0F;c$0x1F;c$0x80;q$0x2D1107D7;c$0x0F;c$0x1F;c$0x80;q$0xD2EEF828;R ah;a3:A$8905609,J;R	aj;a4:A$8879606,J;R	aj;a5:A$8482294,J;R	aj;a6:A$8524692,J;R	aj;a7:A$8850815,J;R	aj;a8:A$8423666,J;R	aj;a9:A	J,X;A(X)(F*1),X;V$16,X;A(F)(X*1),X;V$4,X;A(X)(F*1),X;V$20,X;A	X,J;R	aj;aa:A$8987399,J;R	aj;ab:A$8952984,J;R	aj;ac:A$8952703,J;R	aj;ad:A$9017202,J;R	aj;ae:A$9023364,J;R	aj;af:O Hp28(SB);R	ar;ag:A$8787396,J;R	aj;ah:A$8524527,J;R	aj;ai:A$8793884,J;aj:A	G,60a;C-12(N),X;A	J,(F)(X*1);A	T,X;A	L,(F)(X*1);I	Q,$131;AM	al;I	Q,$85;Y	ak;C-86(Q),F;I	F,$1;w	am;I	Q,$88;Y	ak;I	Q,$32;Y	ak;I	Q,$94;S	am;ak:A$8615684,F;R	an;al:C-132(Q),F;I	F,$4;AC	am;A$8615723,F;R	an;am:A$8615775,F;an:W	J,J;A	F,G;A	T,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),D
I	40(D),$0;S	aq;B	32(D),G;A	60a,J;K	J,J;Y	ao;C	4(J),F;U(F)(G*1),F;AE$6,F;AF	ao;A	J,F;A(F)(G*1),H;C-1(H),M;A	M,(G)(F*1);I	H,$1;S	ao;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;S	aq;B	32(G),D;B	D,F;B	G,D;B	F,G;ao:
A	l2+16(FP),F
C	27(F),J;U(J)(G*1),J;K	J,J;Y	ap;V$12,F
A	l3+20(FP),J
V(G)(F*1),J;C	8(J),F;A$1,(G)(F*1);ap:A	52a,G;A	G,80(D)
f
aq:
f
ar:R	ar

TEXT ·Fn12551(SB),$64-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,T;v	N,H;I	H,$65536;AN	a0;O Hp28(SB);R	a9;a0:B	32(D),H;C-32(T),N;A	N,80(D);A	J,N;A	G,(H)(N*1);C	8(G),T;C	4(G),L;A(L)(H*1),Q;C(J)(Q*1),X;C	8(X),X;A	X,X;U(X)(H*1),X;A(T)(H*1),T;C(J)(Q*1),Z;I	X,$12;S	a1;A	Z,d;A(d)(H*1),Z;C	8(Z),d;U(d)(H*1),X;a1:
B	D,m+0(FP)
B	N,48a;I	X,$8;Y	a2;I	X,$10;S	a3;A	Z,X;A(X)(H*1),X;C	16(X),Z;U(Z)(H*1),Z;I	Z,$8;S	a3;C	8(X),Z;a2:A	Z,Q;A(Q)(H*1),Q;C	40(J),X;C	16(G),Z;C	20(Q),d;A(d)(H*1),d;V$44,d;r	H,d;E(d),d;B	64(D),G;A(T)(H*1),T;A(X)(H*1),X;A(Z)(H*1),H;l	G,d;w	a8;B	56(D),Z;AB$4,d;B(Z)(d*1),G;B	8(Z)(d*1),F;B	Ty2(SB),Z;l	G,Z;S	a7
A	J,l0+8(FP)
A	L,44a;B(F),N;C(X)(H*1),M;A	Q,J;A	T,G;n$-16;O	N;n$16
B	m+0(FP),D
I	40(D),$0;S	a4;B	32(D),H;A	44a,G;A(G)(H*1),Q
A	l0+8(FP),J
B	48a,N;a3:C(Q)(J*1),G;C	9(G),G;A	G,G;U(H)(G*1),G;C(Q)(J*1),F;K	G,G;Y	a6;A	F,G;A(H)(G*1),F;A(F)(H*1),M;C-1(M),T;A	T,(H)(F*1);I	M,$1;S	a6;A(H)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:W	D,D
A D,r0+16(FP)
f
a5:B	32(G),H;B	G,D;B	48a,N;a6:A(H)(N*1),G;V$32,80(D);C	28(G),D
A D,r0+16(FP)
f
a7:B	G,D;B	Z,J;B	Ty1(SB),G;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn12802(SB),$80-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-16(M),N;A	N,80(D);A	J,N;B	N,64a;A	G,(F)(N*1);C	8(G),N;A(N)(F*1),N;A(N)(F*1),N;C	40(J),T;A(T)(F*1),H;C	12(G),T;V$4,J;V$-4,M;V(F)(T*1),H;A	N,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn12109(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a6;B	32(F),G;K	D,D;S	a0;B	64a,J;A(G)(J*1),G;R	a8;a0:
A	l1+12(FP),H
C	4(H),M;A(M)(G*1),M
A	l0+8(FP),J
C(J)(M*1),N;C	8(N),N;A	N,N;A(N)(G*1),N;V	J,M;K	N,N;Y	a5;K$65280,N;S	a1;A	M,J;R	a4;a1:U	R8B,J;I	J,$10;S	a2;A	M,J;A(J)(G*1),J;C	17(J),M;U(G)(M*1),M;V$8,J;K	M,M;Y	a4;R	a3;a2:A	M,J;a3:A	J,N;A(N)(G*1),N;s(G)(N*1);a4:A	J,M;B(G)(M*1),M;V$8,J;A(J)(G*1),J;C	8(D),N;A	J,(G)(N*1);A	D,J;B	M,(G)(J*1);C	28(H),G;R	a8;a5:A	D,60a;B	64a,M;A	H,(G)(M*1);B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn12084(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:W	D,D
A D,r0+16(FP)
f
a7:B	32(G),F;A	60a,J;V$8,J;A$1,(F)(J*1);B	64a,J;A(J)(F*1),F;V$28,F;A	F,D;B	G,F;A	D,G;a8:A	56a,J;A	J,80(F);A	G,D
A D,r0+16(FP)
f

TEXT ·Fn12865(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,N;v	M,H;I	H,$65536;AN	a0;O Hp28(SB);R	ad;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);A	J,M;B	M,56a;A	G,(H)(M*1);C	4(G),N;A	N,52a;A(N)(H*1),T;C(J)(T*1),L;C	8(L),L;A	L,L;U(L)(H*1),L;V	J,T;I	L,$6;S	a1;A	T,T;A(T)(H*1),T;C	16(T),L;A(L)(H*1),G;K	G,G;Y	a5;B	·_consts+920(SB),L;r	L,H;E(H),H;B	64(D),L;l	L,H;w	ac;B	56(D),L;AB$4,H;B(H)(L*1),Q;B	8(H)(L*1),F;B	Ty3(SB),H;l	Q,H;S	ab;B(F),H;C	20(T),J;n$-24;O	H;n$24
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),H
A	l0+8(FP),J
B	56a,M;A	52a,N;R	a5;a1:A	T,J;B D,(j);A J,8a;O ·gcasmFwdFn13655(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),H;C	16(D),M;A(M)(H*1),M;K	M,M;Y	a2;B	·_consts+920(SB),N;r	N,H;E(H),H;B	64(G),N;l	N,H;w	aa;B	56(G),N;AB$4,H;B(H)(N*1),T;B	8(H)(N*1),F;B	Ty3(SB),J;l	T,J;S	a9;A	D,48a;B(F),H;C	20(D),J;B	G,D;A	M,G;n$-24;O	H;n$24
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),H;A	48a,D
B	m+0(FP),G
a2:C	4(D),F;U(F)(H*1),F;AE$6,F;AC	a3;B	G,D
A	l0+8(FP),J
B	56a,M;A	52a,N;R	a5;a3:A	D,F;A(H)(F*1),M;C-1(M),N;A	N,(H)(F*1);I	M,$1;Y	a4;B	G,D
A	l0+8(FP),J
B	56a,M;A	52a,N;R	a5;a4:A	D,J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),H
A	l0+8(FP),J
B	56a,M;A	52a,N;a5:A(H)(N*1),G;C(J)(G*1),F;C	9(F),F;A	F,F;U(H)(F*1),F;V	J,G;K	F,F;Y	a8;A	G,G;A(H)(G*1),F;A(H)(F*1),N;C-1(N),T;A	T,(H)(F*1);I	N,$1;S	a8;A(H)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:W	D,D
A D,r0+16(FP)
f
a7:B	32(G),H;B	G,D;B	56a,M;a8:A(H)(M*1),G;V$32,80(D);C	28(G),D
A D,r0+16(FP)
f
a9:B	T,D;B	Ty1(SB),G;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	Q,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);ad:R	ad

TEXT ·Fn12929(SB),$64-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;A	G,(F)(H*1);C	8(J),M;A(M)(F*1),M;C	204(M),N;U(N)(F*1),F;AE$1,F;AC	a0;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn12917(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a1
A D,r0+16(FP)
f
a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
B	H,48a;A	M,44a;C	56(M),J;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;S	a1;A	44a,J;V$72,J;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Y	a2;a1:W	D,D
A D,r0+16(FP)
f
a2:B	32(G),G;A	44a,F;C	64(F),J;A$1,(G)(J*1)
A	l1+12(FP),J
C	8(J),H;A(H)(G*1),H;A	H,M;A(M)(G*1),M;C	4(H),N;A(N)(G*1),N;V$8,H;A(H)(G*1),H;C	80(F),T;A	H,(G)(T*1);C	76(F),L;A	N,(G)(L*1);C	72(F),N;A	M,(G)(N*1);K$65280,H;Y	a3;A	M,M;s(G)(M*1);U(T)(G*1),H;a3:U	SIB,H;I	H,$4;S	a4;B(G)(N*1),H;C	112(F),M;B(G)(M*1),N;l	N,H;AN	a4;B	H,(G)(M*1);a4:C	27(J),H;U(H)(G*1),H;K	H,H;Y	a5;C	12(J),H;A(H)(G*1),H
A	l0+8(FP),M
C(M)(H*1),N;V$104,F;A	N,(G)(F*1);C(M)(H*1),F;C	8(F),F;A	F,F;A$1,(G)(F*1);R	a6;a5:V$104,F;A$0,(G)(F*1);a6:B	48a,F;A	J,(G)(F*1);A$1,D
A D,r0+16(FP)
f

TEXT ·Fn12946(SB),$64-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;B	H,48a;A	G,(F)(H*1);C	8(J),N;A(N)(F*1),N;C	204(N),T;U(T)(F*1),T;AE$1,T;AF	a3;C	4(G),T;A(T)(F*1),T;C	8(T),L;U(L)(F*1),Q;I	Q,$7;S	a2;A	T,M;B(F)(M*1),Q;A(L)(F*1),L;C	128(N),X;A	L,(F)(X*1);C	120(N),L;B	Q,(F)(L*1);V$9,T;U(T)(F*1),T;K	T,T;Y	a0;A(F)(M*1),M;s(F)(M*1);a0:C	132(N),M;A$0,(F)(M*1);C	27(G),M;U(M)(F*1),M;K	M,M;Y	a1;C	12(G),M;A(M)(F*1),M;C(M)(J*1),J;C	8(J),J;A	J,J;A$1,(F)(J*1);a1:A	G,(F)(H*1);C	104(N),G;A$0,(F)(G*1);A$1,D
A D,r0+16(FP)
f
a2:W	J,J;A$8592899,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	a4;B	32(F),G
A	l1+12(FP),F
C	27(F),J;U(J)(G*1),J;K$6,J;Y	a6;V$12,F;A(F)(G*1),F
A	l0+8(FP),J
C(F)(J*1),F;C	8(F),F;A	F,F;A$0,(G)(F*1);R	a6;a3:W	J,J;A$8642639,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:W	D,D
A D,r0+16(FP)
f
a5:B	32(F),G
A	l1+12(FP),F
C	27(F),J;U(J)(G*1),J;K$6,J;S	a7;a6:B	48a,F;A(G)(F*1),D
A D,r0+16(FP)
f
a7:V$12,F;A(F)(G*1),F
A	l0+8(FP),J
C(F)(J*1),F;C	8(F),F;A	F,F;A$0,(G)(F*1);B	48a,F;A(F)(G*1),D
A D,r0+16(FP)
f

TEXT ·Fn13333(SB),$0-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	20(J),N;A	H,H;C	8(J),T;A(T)(F*1),T;A(N)(F*1),N;A(F)(H*1),H;AE$2,T;AC	a1;I	H,N;AC	a0;C	16(J),L;A	H,Q;AA$4,Q;V(F)(L*1),Q;C	8(Q),L;R	ac;a0:A$3,D;R	a3;a1:I	H,N;AC	a2;C	16(J),L;A	H,Q;AA$5,Q;V(F)(L*1),Q;C	8(Q),L;R	a5;a2:A$3,D;a3:
A D,r0+24(FP)
f
a4:V$32,L;a5:A	L,Q;U(Q)(F*1),Q;K	Q,Q;S	a6;s	H;I	N,H;S	a4;A$3,D;R	a3;a6:I	H,N;AF	a7;A$3,D;R	a3;a7:AE$2,T;AC	a8;A	M,G;A	H,J;B	J,(F)(G*1);R	a9;a8:V$16,J;AA$5,H;V(F)(J*1),H;C	24(H),J;A(J)(F*1),J;K	J,J;S	aa;C	16(H),G;B(F)(G*1),G;A	M,J;B	G,(F)(J*1);a9:A$2,D;R	a3;aa:A	G,G;A	J,(F)(G*1);A$1,D
A D,r0+24(FP)
f
ab:V$16,L;ac:A	L,Q;U(Q)(F*1),Q;K	Q,Q;S	a6;s	H;I	N,H;S	ab;A$3,D;R	a3

TEXT ·Fn13451(SB),$56-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;C-32(M),H;A	H,80(D);C	16(G),N;U(F)(N*1),T;AE$6,T;AF	a0;C	312(G),T;A(T)(F*1),T;K	T,T;Y	a1;B	·_consts+928(SB),L;B	·_consts+936(SB),Q;C	328(G),X;A(F)(L*1),L;A(F)(Q*1),Q;A(X)(F*1),X;R	a9;a0:A	M,80(D);W	D,D
A D,r0+16(FP)
f
a1:A(N)(F*1),N;AE$1,N;AC	a2;A$8502995,J;R	a5;a2:AE$0,N;AC	a3;A$8996001,J;R	a5;a3:AE$28,N;AC	a4;A$8771524,J;R	a5;a4:A$8549520,J;a5:
B	D,m+0(FP)
B	·_consts+928(SB),N;A(F)(N*1),N;V$4,N;A(N)(F*1),N;B	·_consts+944(SB),T;A(T)(F*1),T;V$4,T;A(T)(F*1),T;C	4(G),L;A(L)(F*1),L;B	·_consts+936(SB),Q;A(F)(Q*1),Q;V$4,Q;A(Q)(F*1),Q;C-16(M),X;A	X,X;A	Q,(F)(X*1);A	H,Q;A	J,(F)(Q*1);C-28(M),Q;A	L,(F)(Q*1);C-24(M),L;A	T,(F)(L*1);C-20(M),T;A	N,(F)(T*1);A$16,J;A$9201826,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;O Hp28(SB);R	a7;a6:W	D,D
A D,r0+16(FP)
f
a7:R	a7;a8:AH	T;V$4,X;a9:A	X,Z;A(Z)(F*1),Z;I	Z,Q;Y	a0;I	Z,L;Y	a0;I	T,$1;S	a8;R	a1

TEXT ·Fn13544(SB),$104-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-16(H),N;A	N,80(D);C	128(J),N;A(N)(F*1),N;K	N,N;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,80a;C	8(G),N;B(N)(F*1),T;Aa	T,T;S	a0;A	N,84a;A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),F;A	84a,G;B(G)(F*1),T
A	l1+12(FP),G
A	l0+8(FP),J
A	80a,H;a0:C	120(J),N;A(N)(F*1),N;C	116(J),L;A(L)(F*1),L;AQ	T,L;C(N)(L*4),L;A	L,L;A(L)(F*1),L;I	L,$-1;S	a1;W	L,L;R	aa;a1:C(N)(L*1),Q;C	24(Q),Q;A	Q,Q;A(Q)(F*1),Q;V	N,L;I	G,Q;Y	aa;A	N,60a;B	T,88a;R	a6;a2:C	20(G),J;U(F)(J*1),J;K	J,J;Y	a3;W	G,G;R	a5;a3:V$16,G;A(F)(G*1),G;K	G,G;S	a4;W	G,G;R	a5;a4:A$-1,G;a5:A	H,80(D);A	G,D
A D,r0+16(FP)
f
a6:C	16(L),X;B(F)(X*1),X;l	X,T;S	a7;K	Q,Q;Y	a7;C	16(Q),X;A(F)(X*1),M;C	16(G),X;A(F)(X*1),X;I	X,M;S	a7;A	L,68a;C	20(Q),J;V$20,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a9;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,N;B	88a,T;A	68a,L;B	H,F;A	80a,H;a7:V$12,L;A(F)(L*1),L;I	L,$-1;Y	a8;C(L)(N*1),Q;C	24(Q),Q;A	Q,Q;A(F)(Q*1),Q;V	N,L;I	G,Q;S	a6;R	aa;a8:W	L,L;R	aa;a9:B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
B	H,F;A	68a,L;A	80a,H;aa:K	L,L;Y	a2;A	L,M;A(F)(M*1),M;C	4(M),N;A(F)(N*1),N;K$14,N;Y	ab;B	·_consts+952(SB),T;A(F)(T*1),T;K	T,T;S	ac;B	·_consts+48(SB),T;A(F)(T*1),T;K	T,T;S	az;R	ay;ab:A	M,G;R	a5;ac:C	20(M),L;A(F)(L*1),Q;I	Q,T;Y	ab;AE$3,N;AC	af;K	T,T;S	ad;A	J,Q;W	G,G;R	ax;ad:I	J,T;S	ae;A	J,Q;W	G,G;R	ax;ae:A	J,Q;R	ar;af:AE$2,N;AF	ai;C	32(M),G;A(F)(G*1),G;V$20,G;A(F)(G*1),G;K	T,T;Y	ah;I	T,G;Y	ag;A	G,J;R	al;ag:A$1,G;R	ak;ah:W	G,G;R	ak;ai:A(F)(L*1),G;I	G,J;Y	aj;W	G,G;R	a5;aj:A$-1,G;R	a5;ak:K	G,G;Y	aj;R	ab;al:V$8,G;A(F)(G*1),G;K	G,G;Y	am;I	T,G;S	al;K	G,G;am:Y	ao;A$1,G;R	ak;an:A	G,T;ao:C	8(T),G;A(F)(G*1),G;I	G,J;Y	ap;K	G,G;S	an;ap:K	G,G;AU	DL;U	DL,G;R	ak;aq:A	X,J;ar:C	8(J),X;A(F)(X*1),X;K	X,X;Y	as;I	T,X;S	aq;K	X,X;as:S	at;W	G,G;R	ax;at:A	M,72a;A	N,64a;A	L,84a;A	T,76a;C	104(T),J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn13325(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;S	au;A	76a,M;R	aw;au:A	D,G;A(G)(H*1),G;C	4(G),J;U(J)(H*1),J;AE$2,J;AF	av;A	76a,M;R	aw;av:C	20(G),J;A(J)(H*1),J;A	76a,M;I	J,M;S	aw;B	F,D;A	72a,M;A	64a,N;A	76a,T;A	84a,L
A	l0+8(FP),Q
B	H,F;A	80a,H;R	ax;aw:B	F,D;A	72a,M;A	64a,N;A	76a,T;A	84a,L
A	l0+8(FP),Q
W	G,G;B	H,F;A	80a,H;ax:K	G,G;S	a5;AE$0,N;AF	ab;A	Q,J;R	af;ay:W	T,T;R	ac;az:C	12(T),L;A(F)(L*1),L;K	L,L;Y	b0;C	12(L),Q;A	L,L;U(F)(L*1),L;A(F)(Q*1),Q;I	L,$1;S	b2;K	Q,Q;S	b1;b0:V$32,T;A(F)(T*1),T;K	T,T;S	az;R	ay;b1:A	Q,T;R	ac;b2:A	Q,T;R	ac

TEXT ·Fn13595(SB),$56-12
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;B	·_consts+960(SB),H;A(H)(F*1),M;I	M,$-1;Y	a0;B	·_consts+992(SB),N;U(F)(N*1),N;AE$1,N;AC	a3;a0:B	·_consts+968(SB),H;A(F)(H*1),M;B	·_consts+976(SB),N;A(F)(N*1),G;I	G,M;Y	a1;C	1(M),D;A	D,(F)(H*1);B	·_consts+984(SB),D;A(F)(D*1),D;R	a4;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,44a;B	·_consts+984(SB),H;A(F)(H*1),J;A	G,F;AA$3,F;A	F,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a2;B	32(F),G;B	·_consts+976(SB),F;A	44a,J;V	J,J;A	J,(G)(F*1);B	·_consts+984(SB),F;A	D,(G)(F*1);B	·_consts+968(SB),F;A(G)(F*1),F
A	l0+8(FP),J
C	8(J),H;A	F,(G)(H*1);B	·_consts+968(SB),H;C	1(F),M;A	M,(G)(H*1);C(D)(F*4),D;A	D,D;A	J,(G)(D*1)
f
a2:
f
a3:B	·_consts+984(SB),G;A(F)(G*1),D;C(D)(M*4),G;A	G,G;A(F)(G*1),G;Af$1,G;A	G,(F)(H*1);a4:C	8(J),G;A	M,(F)(G*1);C(D)(M*4),D;A	D,D;A	J,(F)(D*1)
f

TEXT ·Fn1380(SB),$96-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-32(M),H;A	H,80(D);C-8(M),N;A	N,84a;A$0,(F)(N*1);C-12(M),N;A	N,80a;A$0,(F)(N*1);C-16(M),N;A$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;A	H,N;C-8(M),T;A	T,(F)(N*1);C-28(M),N;C-16(M),T;A	T,(F)(N*1);C-24(M),N;C-4(M),T;A	T,(F)(N*1);C-20(M),N;C-12(M),T;A	T,(F)(N*1);A$8543617,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;I	D,$-1;Y	a8;B	32(F),G;A	84a,H;A(H)(G*1),J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn15365(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a7;K	D,D;Y	a6;A	D,72a;B	32(G),F;A	80a,H;A(F)(H*1),H;K	H,H;Y	a0;A	60a,H;V$-4,H;A(H)(F*1),J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a7;B	32(G),F;A	72a,H;C	60(H),M;A	D,(F)(M*1);A	H,D;a0:
A	l0+8(FP),H
V$16,H;A(H)(F*1),J;C-16(J),H;I	J,$16;S	a1;W	M,M;R	a3;a1:A	H,M;A(M)(F*1),M;K	M,M;S	a2;W	M,M;R	a3;a2:A	M,M;A(M)(F*1),M;a3:A	H,76a;K	M,M;Y	a5;A	J,64a;A	M,68a;B	G,D;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn444(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a7;A	76a,J;B D,(j);A J,8a;O ·gcasmFwdFn446(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a7;B	32(G),F;K	D,D;S	a4;A	72a,D;A	64a,J;A	76a,H;R	a5;a4:A	68a,H;A	H,H;A$0,(F)(H*1);A	72a,D;A	64a,J;A	76a,H;a5:C-12(J),M;A	M,M;A$0,(F)(M*1);A	H,J;A	D,F;B	G,D;A	F,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn445(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A	76a,J;A	72a,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn443(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a6:B	G,D;A$11,J;A$1,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:
f
a8:A	60a,D;A	D,80(F)
f

TEXT ·Fn1384(SB),$96-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),M;A	M,76a;C-32(M),H;A	H,80(D);C-16(M),N;A	N,84a;B$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;A	H,N;C-4(M),T;A	T,(F)(N*1);C-28(M),N;C-8(M),T;A	T,(F)(N*1);C-24(M),N;C-16(M),T;A	T,(F)(N*1);A$8784306,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;I	D,$-1;Y	a5;B	32(F),L;A	76a,Q;C-8(Q),X;A(X)(L*1),H;K	H,H;Y	a2;AW	a1;A	84a,X;B(L)(X*1),N;AY-2147483648(N),X;B$-4294967297,Z;l	Z,X;AF	a0;B	F,D;W	J,J;A$2,G;A$8561730,M;A	J,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;S	a3;B	32(F),D
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1);R	a5;a0:
A	l0+8(FP),J
V$16,J;A	J,80a;V$-4,Q;A(Q)(L*1),M;B	F,D
A	l2+16(FP),G
W	T,T;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn1382(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a3;I	D,$-1;A$0,M;t	D,M;B	F,D;A	80a,J
A	l1+12(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn1385(SB)
B	m+0(FP),F
I	40(F),$0;S	a3;R	a5;a1:B	F,D;W	J,J;A$2,G;A$8841462,M;A	J,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;S	a3;B	32(F),D
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1);R	a5;a2:B	F,D;A$1,J;B D,(j);A J,8a;O ·gcasmFwdFn11516(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
f
a4:B	G,F;a5:A	76a,D;A	D,80(F)
f

TEXT ·Fn13947(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	20(J),H;A(H)(F*1),H;A	H,56a;C	56(H),N;A	N,60a;A(N)(F*1),T;I	T,$1;S	a0;B	·_consts+768(SB),G;A(G)(F*1),G;C	52(H),M;A	G,(F)(M*1);R	a1;a0:I	T,$2;S	a3;a1:A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn13945(SB)
B	m+0(FP),D
I	40(D),$0;S	a2;B	32(D),F
A	l0+8(FP),J
A	56a,H;A	60a,N;R	a3;a2:W	D,D
A D,r0+16(FP)
f
a3:A$0,(F)(N*1);C	8(J),N;r	F,N;E(N),N;Aa	N,N;AO	a4;B	·_consts+1000(SB),T;B(F)(T*1),T;Aa	T,T;AO	a4;l	T,N;AW	a6;a4:C	112(H),J;A$8518831,G;A$6,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13251(SB);E 24a,D;K	D,D;Y	a7
B	m+0(FP),G
B	32(G),G;C	8(D),F;U(F)(G*1),F;I	F,$6;S	a7;A	D,F;A(F)(G*1),F;C	16(F),J;A(G)(J*1),J;I	J,$12;S	a7;I	F,$8879789;Y	a5;V$20,F;A$8879809,D;A$12,J;R	aa;a5:W	D,D;R	a8;a6:C	44(H),G;AG$257,(F)(G*1);C	14(J),G;g(F)(G*1),G;V$12,J;g(F)(J*1),J;V$68,H;Ac$100,J,J;V	J,G;A	G,(F)(H*1);A$2,D
A D,r0+16(FP)
f
a7:W	D,D
A D,r0+16(FP)
f
a8:K	D,D;S	a7
A	l0+8(FP),F
C	12(F),J;g(J)(G*1),J;I	J,$1;S	a7;V$14,F;g(F)(G*1),F;I	F,$1;S	a7;A	56a,F;V$47,F;z$1,(G)(F*1);R	a7;a9:AH	J;s	F;s	D;aa:A	F,H;U(H)(G*1),H;B	·_consts+776(SB),M;V	M,H;U(H)(G*1),H;A	D,N;U(N)(G*1),N;V	N,M;U(M)(G*1),M;I	M,H;S	ab;I	J,$1;S	a9;W	D,D;R	a8;ab:v	M,H;A	H,D;R	a8

TEXT ·Fn13956(SB),$96-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	F,56a;V$-16,F;A	F,64a;A	F,80(D);C	28(G),J;k$-8,J;B D,(j);A J,8a;O ·gcasmFwdFn11413(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a2;A	D,68a;B	32(G),F;C	16(D),H
A	l1+12(FP),M
A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B	H,72a;B$644245094401,N;B	N,(F)(H*1);K	M,M;Y	a0;B	F,80a;C	20(D),J;B	G,D
A	l0+8(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	68a,D
B	m+0(FP),G
B	80a,F
A	l1+12(FP),M
a0:C(D)(M*1),H;C	20(H),H;A	H,H;z$0,(F)(H*1)
A	l3+20(FP),J
V$28,J;k$-8,J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn11413(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a2;B	32(G),F;C	16(D),H
A	l3+20(FP),M
A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$644245094401,N;B	N,(F)(H*1);K	M,M;Y	a1;A	D,60a;B	F,80a;C	20(D),J;B	G,D
A	l2+16(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	60a,D
B	m+0(FP),G
B	80a,F
A	l3+20(FP),M
a1:C(D)(M*1),H;C	20(H),H;A	H,H;z$0,(F)(H*1);A	56a,H;V$-8,H;A$262,(F)(H*1);A	64a,M;A	M,H;A	D,(F)(H*1);B	G,D;A$28117168,J;A	68a,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13284(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Y	a3;a2:
f
a3:B	32(D),G;A	68a,J;C	4(J),F;U(G)(F*1),F;AE$6,F;AF	a4;B	72a,F;A(G)(F*1),H;C-1(H),M;A	M,(G)(F*1);I	H,$1;S	a4;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
a4:A	56a,G;A	G,80(D)
f

TEXT ·Fn14054(SB),$120-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,88a;V$-64,F;A	F,80(D);A$37,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	D,M;U(M)(H*1),M
A	l2+16(FP),N
A	N,N;A$0,(H)(N*1)
A	l0+8(FP),G
A	G,T;r	H,T;y(T),T;C-48(T),L;I	M,$37;A$0,J;AI	D,J;I	L,$9;w	a0
A	l1+12(FP),T
R	aj;a0:C	1(G),Q;r	H,Q;y(Q),Q;C-48(Q),X;I	X,$9;w	a1;A$1,D;R	a7;a1:I	T,$48;S	a2
A	l1+12(FP),T
R	aj;a2:C	2(G),L;r	H,L;y(L),L;C-48(L),X;V	T,T;C(T)(T*4),T;C(Q)(T*1),Z;C(Q)(T*1),T;C-528(T),T;I	X,$10;AC	a3;C(Z)(Z*1),Q;C(Q)(Q*4),Q;C(L)(Q*1),T;C-5328(T),T;a3:I	T,$255;w	a4
A	l1+12(FP),T
R	aj;a4:I	X,$10;AC	a5;A$3,D;R	a6;a5:A$2,D;a6:A	T,L;a7:
A	l1+12(FP),T
A	T,Q;z	R10B,(H)(Q*1);C(G)(D*1),L;A	L,Q;U(Q)(H*1),Q;I	Q,$46;S	aj;C(G)(D*1),Q;C	1(Q),Q;A	Q,Q;r	H,Q;y(Q),Q;C-48(Q),X;I	X,$9;AD	aj;C(G)(D*1),Z;C	2(Z),Z;A	Z,Z;r	H,Z;y(Z),Z;C-48(Z),d;I	d,$9;w	a8;A$1,D;R	ac;a8:I	Q,$48;Y	aj;C(G)(D*1),X;C	3(X),X;A	X,X;r	H,X;y(X),X;C-48(X),d;V	Q,Q;C(Q)(Q*4),Q;C(Q)(Z*1),D;C(Q)(Z*1),Q;C-528(Q),Q;I	d,$10;AC	a9;C(D)(D*1),Z;C(Z)(Z*4),Z;C(X)(Z*1),Q;C-5328(Q),Q;a9:I	Q,$255;AD	aj;I	d,$10;AC	aa;A$3,D;R	ab;aa:A$2,D;ab:A	Q,X;ac:C	1(T),Q;z	R12B,(H)(Q*1);C(L)(D*1),Q;C	1(Q),Q;A	Q,Q;U(Q)(H*1),Q;C(L)(D*1),X;I	Q,$46;S	aj;C(L)(D*1),Q;C	2(Q),Q;A	Q,Q;r	H,Q;y(Q),Q;C-48(Q),Z;I	Z,$9;AD	aj;C(L)(D*1),d;C	3(d),d;A	d,d;r	H,d;y(d),d;C-48(d),M;I	M,$9;w	ad;A$1,D;R	ah;ad:I	Q,$48;Y	aj;C(L)(D*1),L;C	4(L),L;A	L,L;r	H,L;y(L),L;C-48(L),Z;V	Q,Q;C(Q)(Q*4),Q;C(Q)(d*1),D;C(d)(Q*1),Q;C-528(Q),Q;I	Z,$10;AC	ae;C(D)(D*1),d;C(d)(d*4),d;C(L)(d*1),Q;C-5328(Q),Q;ae:I	Q,$255;AD	aj;I	Z,$10;AC	af;A$3,D;R	ag;af:A$2,D;ag:A	Q,Z;ah:C	2(T),L;z	R13B,(H)(L*1);C(X)(D*1),L;C	2(L),L;A	L,L;U(L)(H*1),L;C(X)(D*1),Q;I	L,$46;S	aj;C(X)(D*1),L;C	3(L),L;A	L,L;r	H,L;y(L),L;C-48(L),Z;I	Z,$9;AD	aj;C(X)(D*1),d;C	4(d),d;A	d,d;r	H,d;y(d),d;C-48(d),M;I	M,$9;AD	am;I	L,$48;Y	aj;C(X)(D*1),X;C	5(X),X;A	X,X;r	H,X;y(X),X;C-48(X),Z;V	L,L;C(L)(L*4),L;C(L)(d*1),D;C(d)(L*1),L;C-528(L),L;I	Z,$10;AC	ai;C(D)(D*1),d;C(d)(d*4),d;C(X)(d*1),L;C-5328(L),L;ai:I	L,$255;w	ak;aj:W	L,L;R	ao;ak:I	Z,$10;AC	al;A$3,D;R	an;al:A$2,D;R	an;am:A	Z,L;A$1,D;an:C	3(T),X;z	R10B,(H)(X*1);C(Q)(D*1),L;C	3(L),L;A	L,L;U(L)(H*1),L;K	L,L;AT	R10B;U	R10B,L;ao:I	L,$1;Y	av;B	H,104a;B	N,96a;A	J,56a;K	J,J;Y	ar;A	J,M;v	G,M;I	M,$45;AD	aq;K	M,M;Y	ap;A	M,84a;A	88a,J;V$-48,J;B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),F
A	56a,J;B	104a,H;A	84a,M;B	96a,N
A	l1+12(FP),T
ap:A	88a,G;C(M)(G*1),L;C-48(L),L;A	L,L;z$0,(H)(L*1);C-48(G),L;R	as;aq:W	D,D;R	aw;ar:A	88a,G
A	l0+8(FP),L
as:A	L,Q;U(Q)(H*1),Q;I	Q,$58;S	au;C	1(L),X;U(X)(H*1),X;I	X,$58;S	at;s	L;R	au;at:W	H,H;R	cm;au:A	80(F),X;A	X,64a;C-16(X),Z;A$-1,D;W	M,M;R	ay;av:A$1,D;aw:A	88a,G;A	G,80(F)
A D,r0+24(FP)
f
ax:C	1(D),M;A	N,D;B	96a,N;ay:U	R11B,d;I	d,$58;AT	R15B;U	R15B,d;K	D,D;SETLT	R8B;U	R8B,N;K	d,N;S	b7;y	R11B,Q;C-48(Q),d;I	d,$10;AF	az;AQ$32,Q;C-97(Q),d;I	d,$5;AD	bg;C-87(Q),d;az:C	1(L),Q;r	H,Q;y(Q),Q;C-48(Q),T;I	T,$10;AF	b0;AQ$32,Q;C-97(Q),T;I	T,$5;AD	b5;C-87(Q),T;b0:AA$4,d;C	2(L),Q;r	H,Q;y(Q),Q;C-48(Q),X;V	d,T;I	X,$10;AF	b2;AQ$32,Q;C-97(Q),X;I	X,$5;w	b1;A	64a,X;A	T,d;A$2,T;R	b6;b1:C-87(Q),X;b2:AA$4,T;C	3(L),Q;r	H,Q;y(Q),Q;C-48(Q),d;V	X,T;I	d,$10;AF	b4;AQ$32,Q;C-97(Q),X;I	X,$5;w	b3;A	64a,X;A	T,d;A$3,T;R	b6;b3:C-87(Q),d;b4:AA$4,T;V	T,d;A	64a,X;A$4,T;R	b6;b5:A$1,T;b6:A	M,Q;k$7,M;V	M,M;AQ	Z,M;A	M,M;AG	d,(H)(M*1);C(L)(T*1),d;A	d,d;U(d)(H*1),d;K	d,d;Y	bc;I	Q,$7;Y	bb;I	d,$58;S	b8;C(L)(T*1),N;C	1(N),N;A	N,N;U(N)(H*1),N;C(L)(T*1),T;C	1(T),T;A	T,L
A	l1+12(FP),T
A	D,M;A	Q,D;A	N,Q;A	M,N;R	ax;b7:A	M,N;k$7,M;C(M)(M*1),Q;AQ	Z,Q;A	Q,Q;AG$0,(H)(Q*1);C	1(L),Q;U(H)(Q*1),Q;s	L;K	Q,Q;Y	bh;I	N,$7;Y	bg;A	N,D;R	ax;b8:I	d,$46;Y	b9;W	H,H;R	ck;b9:I	Q,$5;Aq	R9B;U	R9B,T;K	T,N;Y	ba;W	H,H;R	ck;ba:C	1(Q),M;A	M,N;k$7,N;V	N,N;AQ	Z,N;A	N,N;AG$0,(H)(N*1);K	d,d;R	be;bb:W	H,H;R	ck;bc:K	D,D;AW	bd;K	d,d;A	Q,M;R	be;bd:I	Q,$7;S	bf;K	d,d;A	Q,M;be:AT	R8B;U	R8B,N;K	D,D;AW	bl
A	l1+12(FP),T
A	N,Q;A	M,N;A	Q,M;R	bi;bf:B	96a,N;W	H,H;R	cm;bg:B	96a,N;W	H,H;R	cm;bh:A	N,D;A$1,M;bi:A	Z,60a;A	L,80a;A	M,76a;A	N,Q;v	D,N;C(N)(N*1),d;C(X)(D*2),G;C-16(G),G;C(X)(D*2),D;I	d,$-2;Y	bj;A	G,72a;A	Q,92a;C(N)(N*1),M;C	2(M),M;C(Q)(Q*1),H;v	H,D;C-2(D),J;B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	72a,G
B	m+0(FP),F
A	56a,J;B	104a,H;A	76a,M
A	l1+12(FP),T
A	80a,L;A	92a,Q;A	64a,X;A	60a,Z;bj:I	Q,$6;AO	bk;A	88a,G;A	M,N;R	bl;bk:C-7(Q),H;Aw	H;I	H,$1;A$1,N;CMOVLLE	N,H;C(H)(H*1),M;B	F,D;A	G,J;W	G,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB);A	88a,G
B	m+0(FP),F
A	56a,J;B	104a,H;A	64a,X;A	60a,Z;A	76a,N;A	80a,L;bl:A	Z,T;g(T)(H*1),T;A	T,Q;AA$8,T;u$8,Q;AQ	T,Q
A	l1+12(FP),T
A	T,Z;AG	Q,(H)(Z*1);C-14(X),Q;g(Q)(H*1),Q;A	Q,Z;AA$8,Q;u$8,Z;AQ	Q,Z;C	2(T),Q;AG	Z,(H)(Q*1);C-12(X),Q;g(Q)(H*1),Q;A	Q,Z;AA$8,Q;u$8,Z;AQ	Q,Z;C	4(T),Q;AG	Z,(H)(Q*1);C-10(X),Q;g(Q)(H*1),Q;A	Q,Z;AA$8,Q;u$8,Z;AQ	Q,Z;C	6(T),Q;AG	Z,(H)(Q*1);C-8(X),Q;g(Q)(H*1),Q;A	Q,Z;AA$8,Q;u$8,Z;AQ	Q,Z;C	8(T),Q;AG	Z,(H)(Q*1);C-6(X),Q;g(Q)(H*1),Q;A	Q,Z;AA$8,Q;u$8,Z;AQ	Q,Z;C	10(T),Q;AG	Z,(H)(Q*1);C-4(X),Q;g(Q)(H*1),Q;A	Q,Z;AA$8,Q;u$8,Z;AQ	Q,Z;C	12(T),Q;AG	Z,(H)(Q*1);V$-2,X;g(X)(H*1),X;A	X,Z;AA$8,X;u$8,Z;AQ	X,Z;C	14(T),X;AG	Z,(H)(X*1);K	N,N;S	cl;A	L,N;r	H,N;y(N),N;C-48(N),Z;I	Z,$9;w	bm;W	H,H;R	ck;bm:C	1(L),d;r	H,d;y(d),d;C-48(d),D;I	D,$9;w	bn;A$1,D;R	bt;bn:I	N,$48;S	bo;W	H,H;R	ck;bo:C	2(L),Z;r	H,Z;y(Z),Z;C-48(Z),D;V	N,N;C(N)(N*4),N;C(d)(N*1),M;C(d)(N*1),N;C-528(N),N;I	D,$10;AC	bp;C(M)(M*1),d;C(d)(d*4),d;C(Z)(d*1),N;C-5328(N),N;bp:I	N,$255;w	bq;W	H,H;R	ck;bq:I	D,$10;AC	br;A$3,D;R	bs;br:A$2,D;bs:A	N,Z;bt:z	R13B,(H)(Q*1);C(D)(L*1),N;A	N,Q;U(Q)(H*1),Q;I	Q,$46;Y	bu;W	H,H;R	ck;bu:C(D)(L*1),Q;C	1(Q),Q;A	Q,Q;r	H,Q;y(Q),Q;C-48(Q),Z;I	Z,$9;w	bv;W	H,H;R	ck;bv:C(D)(L*1),d;C	2(d),d;A	d,d;r	H,d;y(d),d;C-48(d),M;I	M,$9;w	bw;A$1,D;R	c2;bw:I	Q,$48;S	bx;W	H,H;R	ck;bx:C(D)(L*1),L;C	3(L),L;A	L,L;r	H,L;y(L),L;C-48(L),Z;V	Q,Q;C(Q)(Q*4),Q;C(d)(Q*1),D;C(Q)(d*1),Q;C-528(Q),Q;I	Z,$10;AC	by;C(D)(D*1),d;C(d)(d*4),d;C(L)(d*1),Q;C-5328(Q),Q;by:I	Q,$255;w	bz;W	H,H;R	ck;bz:I	Z,$10;AC	c0;A$3,D;R	c1;c0:A$2,D;c1:A	Q,Z;c2:C	13(T),L;z	R13B,(H)(L*1);C(N)(D*1),L;C	1(L),L;A	L,L;U(L)(H*1),L;C(N)(D*1),Q;I	L,$46;Y	c3;W	H,H;R	ck;c3:C(N)(D*1),L;C	2(L),L;A	L,L;r	H,L;y(L),L;C-48(L),Z;I	Z,$9;w	c4;W	H,H;R	ck;c4:C(N)(D*1),d;C	3(d),d;A	d,d;r	H,d;y(d),d;C-48(d),M;I	M,$9;w	c5;A$1,D;R	cb;c5:I	L,$48;S	c6;W	H,H;R	ck;c6:C(N)(D*1),N;C	4(N),N;A	N,N;r	H,N;y(N),N;C-48(N),Z;V	L,L;C(L)(L*4),L;C(d)(L*1),D;C(d)(L*1),L;C-528(L),L;I	Z,$10;AC	c7;C(D)(D*1),d;C(d)(d*4),d;C(N)(d*1),L;C-5328(L),L;c7:I	L,$255;w	c8;W	H,H;R	ck;c8:I	Z,$10;AC	c9;A$3,D;R	ca;c9:A$2,D;ca:A	L,Z;cb:z	R13B,(H)(X*1);C(Q)(D*1),N;C	2(N),N;A	N,N;U(N)(H*1),N;C(Q)(D*1),L;I	N,$46;Y	cc;W	H,H;R	ck;cc:C(Q)(D*1),N;C	3(N),N;A	N,N;r	H,N;y(N),N;C-48(N),X;I	X,$9;w	cd;W	H,H;R	ck;cd:C(Q)(D*1),Z;C	4(Z),Z;A	Z,Z;r	H,Z;y(Z),Z;C-48(Z),d;I	d,$9;AD	ci;I	N,$48;S	ce;W	H,H;R	ck;ce:C(Q)(D*1),Q;C	5(Q),Q;A	Q,Q;r	H,Q;y(Q),Q;C-48(Q),X;V	N,N;C(N)(N*4),N;C(Z)(N*1),d;C(Z)(N*1),N;C-528(N),N;I	X,$10;AC	cf;C(d)(d*1),Z;C(Z)(Z*4),Z;C(Q)(Z*1),N;C-5328(N),N;cf:I	N,$255;w	cg;W	H,H;R	ck;cg:I	X,$10;AC	ch;A$3,D;R	cj;ch:A$2,D;R	cj;ci:A	X,N;A$1,D;cj:V$15,T;z	R8B,(H)(T*1);C(L)(D*1),N;C	3(N),N;A	N,N;U(N)(H*1),H;K	H,H;AT	SIB;U	SIB,H;ck:B	96a,N;R	cm;cl:B	96a,N;A$1,H;cm:I	H,$1;A$2,T;A$0,L;t	L,T;K	J,J;S	cn;A	T,D;R	aw;cn:I	H,$1;Y	co;A	T,D;R	aw;co:s	J;A	J,68a;V$-52,G;B	F,D;A$10,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn37980(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	cq;B	32(F),G;B	96a,H;A	D,(G)(H*1);A	88a,M;C-52(M),N;A(G)(N*1),N;A	68a,J;I	N,J;Y	cp;A	N,N;U(N)(G*1),G;K	G,G;Y	cs;cp:B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn14050(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	cr;cq:W	D,D
A D,r0+24(FP)
f
cr:B	32(G),J;B	96a,H;A	D,(J)(H*1);K	D,D;A$0,D;A$2,J;t	J,D;B	G,F;R	aw;cs:A$2,D;R	aw

TEXT ·Fn14193(SB),$72-32
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B l3+24(FP),H
A	80(D),F;C-16(F),N;B	32(D),T;A	N,80(D);Aa	H,H;Y	a9;AE$0,H;AF	a0;C	8(M),L;A(L)(T*1),L;I	L,$1;S	a0;A$9743235,J;B D,(j);A J,8a;O ·gcasmFwdFn14149(SB)
B	m+0(FP),G
I	40(G),$0;S	aa;O Hp28(SB);R	ae;a0:
A	G,l1+12(FP)
A	F,48a;A	M,L;A(L)(T*1),Q;K	Q,Q;S	a2;A	J,H;A$0,(T)(H*1);C	8(J),H;A$0,(T)(H*1);C	4(J),H;A(H)(T*1),M;K	M,M;AO	a1;AA$2,M;K	M,M;Y	a1;B	T,56a;C	12(J),F;A(F)(T*1),J;W	G,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	48a,F;B	56a,T;a1:A	G,H;A$0,(T)(H*1);C	8(G),H;A$0,(T)(H*1);C	4(G),H;A(H)(T*1),M;K	M,M;AO	a8;AA$2,M;K	M,M;Y	a8;C	12(G),F;A(F)(T*1),J;W	G,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB)
B	m+0(FP),D
A	48a,F;R	a8;a2:
A	J,l0+8(FP)
A	M,l2+16(FP)
B	H,l3+24(FP)
C	8(M),Q;A	Q,52a;B(Q)(T*1),X;C-8(F),Z;B	X,(T)(Z*1);B(L)(T*1),L;A	N,X;B	L,(T)(X*1);A$0,(T)(Z*1);AY-1(H),T;l	T,$1;AD	a6;I	T,$1;Y	a5;A	J,G;A	N,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31601(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	aa;K	D,D;S	a3;B	32(F),H;R	a7;a3:I	D,$-2;S	a4;B	F,D;A$9722699,J;B D,(j);A J,8a;O ·gcasmFwdFn14149(SB)
B	m+0(FP),G
I	40(G),$0;S	aa;O Hp28(SB);R	ad;a4:B	F,D;B D,(j);O ·gcasmFwdFn14151(SB)
B	m+0(FP),G
I	40(G),$0;S	aa;O Hp28(SB);R	ac;a5:A	N,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn14192(SB)
B	m+0(FP),D
I	40(D),$0;S	aa;B	32(D),H;B	D,F;R	a7;a6:A	N,G;B	H,M;B D,(j);A J,8a;A G,12a;B M,16a;O ·gcasmFwdFn14194(SB)
B	m+0(FP),D
I	40(D),$0;S	aa;B	32(D),H;B	D,F;a7:A	52a,N;A(H)(N*1),N
A	l0+8(FP),G
C	8(G),T;A	N,(H)(T*1);B	F,D
A	l1+12(FP),J
B	l3+24(FP),M
B D,(j);A J,8a;A G,12a;B M,16a;O ·gcasmFwdFn14186(SB)
B	m+0(FP),D
I	40(D),$0;S	aa
A	l1+12(FP),J
A	l2+16(FP),G
A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn14157(SB)
B	m+0(FP),F
I	40(F),$0;S	aa;B	F,D;A	48a,F;a8:A	F,80(D)
f
a9:B D,(j);O ·gcasmFwdFn14189(SB)
B	m+0(FP),G
I	40(G),$0;S	aa;O Hp28(SB);R	ab;aa:
f
ab:R	ab;ac:R	ac;ad:R	ad;ae:R	ae

TEXT ·Fn1431(SB),$96-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-48(M),H;A	H,80(D);C-8(M),N;A	N,84a;A$0,(F)(N*1);C-12(M),N;A	N,80a;A$0,(F)(N*1);C-20(M),N;A	N,76a;A$0,(F)(N*1);C-24(M),N;A	N,72a;A$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;C-32(M),N;A	N,N;C-24(M),T;A	T,(F)(N*1);C-28(M),N;A	N,N;C-12(M),T;A	T,(F)(N*1);A	H,N;C-16(M),T;A	T,(F)(N*1);C-44(M),N;C-4(M),T;A	T,(F)(N*1);C-40(M),N;C-20(M),T;A	T,(F)(N*1);C-36(M),N;C-8(M),T;A	T,(F)(N*1);A$8689405,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a9;K	D,D;S	aa;B	32(F),N;A	56a,T;C-16(T),L;A(L)(N*1),J;K	J,J;S	a0;A$-1,D;R	a6;a0:A	L,68a;A	J,64a;B	F,D;A$-1,G;A$1,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn15204(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;S	a1;A$1,N;R	a5;a1:A	64a,N;I	D,N;S	a2;A$1,N;R	a5;a2:A	D,N;U(N)(H*1),N;I	N,$58;S	a4;C	1(D),J;A	J,60a;B	F,D;A$-1,G;A$1,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn15204(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;S	a3;A$1,N;R	a5;a3:A	60a,N;I	D,N;S	a4;A$1,N;R	a5;a4:A	D,N;U(H)(N*1),N;K	N,N;AU	R8B;U	R8B,N;a5:A	56a,T;A	68a,L;A	N,D;B	H,N;a6:K	D,D;Y	a7;B	F,D;A$14,J;A$1,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;S	a9;R	aa;a7:A(N)(L*1),G;A	76a,T;A(N)(T*1),T;A	84a,L;A(N)(L*1),L;A	72a,Q;A(N)(Q*1),Q;A	80a,X;A(N)(X*1),N;K	L,L;A$0,M;t	T,M;K	N,N;A$0,H;t	Q,H;B	F,D;W	J,J;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn15361(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a9;K	D,D;S	a8;B	F,D;A$11,J;A$1,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;S	a9;R	aa;a8:B	32(F),H;r	·_consts+64(SB),H;A(H),G
A	l1+12(FP),J
A	D,M;B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn1769(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:
f
aa:A	56a,D;A	D,80(F)
f

TEXT ·Fn14387(SB),$120-44
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
E l6+32(FP),L
AK	AL,(D);K	G,G;S	a0;B	32(D),G;W	F,F;R	a5;a0:
A	G,l1+12(FP)
A	H,l3+20(FP)
A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;K	D,D;Y	a1
B	m+0(FP),F
B	32(F),H
A	l1+12(FP),G
C(D)(G*1),M;A	G,D;R	bd;a1:A$1,D;a2:K	D,D;Y	a8
B	m+0(FP),D
A	l1+12(FP),J
B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	1(D),J;A	J,72a
B	m+0(FP),D
B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Y	a4;A	60a,H;I	H,$-1;S	a3;K	D,D;R	a4;a3:A	D,52a;B	F,88a;A	D,J;A	72a,M;B	G,D
A	l1+12(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	52a,F;K	F,F;A	F,D
B	m+0(FP),G
B	88a,F;a4:Y	a7
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),L
B	F,G;A	D,F
B	m+0(FP),D
a5:A	F,68a;K	H,H;AN	a6;A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),L
A	D,H;B	F,G
B	m+0(FP),D
A	68a,F;a6:K	H,H;Y	ac;C(H)(M*1),Q;A	M,X;R	ah;a7:W	D,D;R	a9;a8:
B	m+0(FP),G
W	D,D;a9:K	D,D;S	aa;W	D,D;R	ab;aa:A	D,J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB);W	D,D
A D,r0+40(FP)
f
ab:
A D,r0+40(FP)
f
ac:A$1,G;ad:K	G,G;Y	ae;A	H,56a;C	1(H),J;I	J,$1;A$1,G;CMOVLLS	G,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;S	af;B	G,D;A	68a,F;ae:B	D,G;A	F,D;R	a9;af:A	56a,M;K	M,M;Y	ag;A	D,48a;B	F,88a;A	D,J;B	G,D
A	l2+16(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	48a,D;B	88a,F;A	56a,M;ag:
A	l0+8(FP),G
C	32(G),J;B$0,(F)(J*1);A	G,J;A$6,(F)(J*1);C(D)(M*1),J;A	J,J;z$0,(F)(J*1);C	40(G),J;B$0,(F)(J*1);C	48(G),J;B$0,(F)(J*1);C	28(G),J
A	l6+32(FP),H
A	H,(F)(J*1);C	24(G),J
A	l5+28(FP),H
A	H,(F)(J*1);C	20(G),J
A	l4+24(FP),H
A	H,(F)(J*1);C	16(G),J;A	M,(F)(J*1);C	12(G),J;A	D,(F)(J*1);C	8(G),J;A	68a,H;A	H,(F)(J*1);V$4,G;A$0,(F)(G*1);A$1,D;R	ab;ah:A	M,Z;r	G,Z;y(Z),Z;K	Z,Z;AN	ay;A	Z,d;k$224,Z;I	Z,$192;Y	ao;A	d,Z;k$248,d;I	d,$240;S	ai;B	D,96a;A$4,D;A	D,64a;B	96a,D;R	aj;ai:B	D,104a;W	D,D;A	D,64a;B	104a,D;aj:A	Z,84a;k$240,Z;I	Z,$224;S	ak;A$3,Z;R	al;ak:A	64a,Z;al:S	am;A	84a,d;k$15,d;R	an;am:A	84a,X;k$7,X;I	d,$240;A$0,d;AI	X,d
A	l2+16(FP),X
an:K	Z,Z;S	ap;R	b0;ao:k$31,d;A$2,Z;ap:C(Z)(M*1),X;I	X,Q;AD	b9;I	Z,$2;AF	ax;C	1(M),N;U(G)(N*1),N;A	N,84a;k$192,N;I	N,$128;S	b8;AA$6,d;I	Z,$2;Y	as;C	2(M),N;U(G)(N*1),N;A	N,80a;k$192,N;I	N,$128;S	b7;A	84a,N;k$63,N;AQ	d,N;AA$6,N;I	Z,$3;S	aq;I	Z,$2;A	N,d;R	as;aq:C	3(M),d;U(G)(d*1),d;A	d,84a;k$192,d;I	d,$128;S	b6;A	80a,d;k$63,d;AQ	N,d;AA$6,d;I	Z,$4;S	ar;I	Z,$2;R	as;ar:C	4(M),N;U(G)(N*1),N;A	N,80a;k$192,N;I	N,$128;S	b5;C	5(M),N;U(G)(N*1),N;A	N,76a;k$192,N;I	N,$128;S	b4;V$6,M;r	G,M;y(M),M;I	M,$-65;AM	b3;A	76a,M;k$63,M;A	80a,N;AA$6,N;k$4032,N;A	84a,T;k$63,T;AQ	T,d;AA$12,d;AQ	N,d;AQ	M,d;AA$6,d;I	Z,$2
A	l5+28(FP),T
as:S	at;I	d,$127;AD	aw;at:I	Z,$3;S	au;I	d,$2047;AD	av;au:I	Z,$4;S	b2;I	d,$65536;AF	b1
A	l4+24(FP),N
A	X,M
A	l2+16(FP),X
R	az;av:
A	l4+24(FP),N
A	X,M
A	l2+16(FP),X
R	az;aw:
A	l4+24(FP),N
A	X,M
A	l2+16(FP),X
R	az;ax:A	X,M
A	l2+16(FP),X
R	az;ay:s	M;I	M,Q;AD	bb;az:I	M,Q;AF	ah;R	ba;b0:A	X,M;W	G,G;R	ad;b1:
A	l2+16(FP),M
A	l4+24(FP),N
W	G,G;R	ad;b2:
A	l2+16(FP),M
A	l4+24(FP),N
W	G,G;R	ad;b3:
A	l2+16(FP),M
A	l4+24(FP),N
W	G,G;R	ad;b4:
A	l2+16(FP),M
A	l4+24(FP),N
W	G,G;R	ad;b5:
A	l2+16(FP),M
A	l4+24(FP),N
W	G,G;R	ad;b6:
A	l2+16(FP),M
A	l4+24(FP),N
W	G,G;R	ad;b7:
A	l2+16(FP),M
A	l4+24(FP),N
W	G,G;R	ad;b8:
A	l2+16(FP),M
A	l4+24(FP),N
W	G,G;R	ad;b9:
A	l2+16(FP),M
W	G,G;R	ad;ba:A	X,M;R	ac;bb:A	X,M;W	G,G;R	ad;bc:A	N,G;bd:A	G,N;r	H,N;y(N),N;K	N,N;AN	bq;A	N,T;k$224,N;I	N,$192;Y	bj;A	T,N;k$248,T;I	T,$240;S	be;A$4,J;R	bf;be:W	J,J;bf:A	N,L;k$240,N;I	N,$224;S	bg;A$3,J;bg:S	bh;k$15,L;R	bi;bh:k$7,L;I	T,$240;A$0,N;AI	L,N;A	N,L;bi:K	J,J;S	bk;R	bs;bj:k$31,T;A$2,J;A	T,L;bk:C(J)(G*1),N;I	N,M;AD	c1;I	J,$2;AF	br;C	1(G),T;U(T)(H*1),T;A	T,Q;k$192,T;I	T,$128;S	c0;AA$6,L;I	J,$2;Y	bn;C	2(G),T;U(T)(H*1),T;A	T,X;k$192,T;I	T,$128;S	bz;k$63,Q;AQ	L,Q;AA$6,Q;I	J,$3;S	bl;I	J,$2;A	Q,L;R	bn;bl:C	3(G),T;U(T)(H*1),T;A	T,L;k$192,T;I	T,$128;S	by;k$63,X;AQ	Q,X;AA$6,X;I	J,$4;S	bm;I	J,$2;A	X,L;R	bn;bm:C	4(G),T;U(T)(H*1),T;A	T,Q;k$192,T;I	T,$128;S	bx;C	5(G),T;U(T)(H*1),T;A	T,Z;k$192,T;I	T,$128;S	bw;V$6,G;r	H,G;y(G),G;I	G,$-65;AM	bv;k$63,Z;AA$6,Q;k$4032,Q;k$63,L;AQ	X,L;AA$12,L;AQ	Q,L;AQ	Z,L;AA$6,L;I	J,$2;bn:S	bo;I	L,$127;AD	br;bo:I	J,$3;S	bp;I	L,$2047;AD	br;bp:I	J,$4;S	bu;I	L,$65536;AC	br;R	bt;bq:s	G;I	G,M;AD	c2;A	G,N;br:I	N,M;AF	bc;R	a1;bs:W	D,D;R	a2;bt:W	D,D;R	a2;bu:W	D,D;R	a2;bv:W	D,D;R	a2;bw:W	D,D;R	a2;bx:W	D,D;R	a2;by:W	D,D;R	a2;bz:W	D,D;R	a2;c0:W	D,D;R	a2;c1:W	D,D;R	a2;c2:W	D,D;R	a2

TEXT ·Fn14398(SB),$96-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	G,H;C	128(J),N;A(N)(F*1),N;C	136(J),T;A	T,68a;A(T)(F*1),L;A(H)(F*1),H;I	L,N;Y	a0
A	M,l2+16(FP)
A	H,52a;A	L,44a;R	ai;a0:K	H,H;S	a1;W	H,H;R	a2;a1:A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn37993(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,T;A	D,H
B	m+0(FP),D
a2:A	H,64a;C	4(G),M;A(F)(M*1),M;K	M,M;S	a3;W	G,G;R	a4;a3:A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn37993(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),J
A	64a,H;A	68a,T;A	D,G
B	m+0(FP),D
a4:A	G,60a;K	H,H;Y	ab;K	G,G;S	a5;K	H,H;R	ab;a5:A(F)(T*1),M;C	132(J),N;A(F)(N*1),N;C	136(J),T;I	N,M;S	ae;C	128(J),M;C	132(J),N;A	N,N;A(F)(N*1),L;A	M,M;A(F)(M*1),Q;v	Q,L;I	L,$1073741822;AO	a6;W	M,M;R	aa;a6:A	T,56a;B	N,80a;B	M,72a;C(L)(L*1),F;I	F,$1;A$1,L;CMOVLLS	L,F;K	Q,Q;Y	a7;A	Q,J;A	F,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn38025(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;R	a8;a7:A	F,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),H;B	G,F;a8:K	D,D;S	a9;B	F,D;A	60a,G
A	l0+8(FP),J
A	56a,T;W	M,M;B	H,F;A	64a,H;R	aa;a9:A	56a,G;A	G,M;A(H)(M*1),N;B	72a,T;v(H)(T*1),N;V	D,N;A	N,(H)(M*1);B	80a,M;A(H)(M*1),N;v(H)(T*1),N;C(D)(N*2),N;A	N,(H)(M*1);A	D,(H)(T*1);B	F,D
A	l0+8(FP),J
A	G,T;A$1,M;B	H,F;A	60a,G;A	64a,H;aa:K	M,M;S	ad;K	H,H;ab:A	J,M;A$1,(F)(M*1);Y	ac;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	60a,G;ac:K	G,G;Y	af;A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB);R	af;ad:A	T,J;A(F)(J*1),M;ae:C	4(M),J;A	G,(F)(J*1);A	M,G;A	H,(F)(G*1);A	T,G;C	8(M),J;A	J,(F)(G*1);A$1,D
A D,r0+24(FP)
f
af:W	D,D;ag:
A D,r0+24(FP)
f
ah:B	F,D;A	M,N;B	H,F;A	52a,H;ai:A	N,48a;A	N,M;A(F)(M*1),G;A	H,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn37990(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	aj;A	48a,M;V$8,M;A	44a,N;I	N,M;S	ah;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,T;B	H,F;A	52a,H;R	a0;aj:
A	l2+16(FP),G
K	G,G;Y	ak;A$1,D;R	ag;ak:
A	l0+8(FP),G
C	4(G),F;A$8874886,(H)(F*1);A	G,G;A$7,(H)(G*1);R	af

TEXT ·Fn14661(SB),$80-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,52a;C-16(F),N;B	32(D),T;A	N,80(D);K	M,M;Y	a4;C	24(M),N;A(N)(T*1),L;K	L,L;Y	a4;K	G,G;S	a0;W	H,H;R	a3;a0:C	28(G),H;A(H)(T*1),H;K	H,H;S	a1;W	H,H;R	a3;a1:A	H,H;A(H)(T*1),H;C-1(H),Q;I	Q,$63;w	a2;W	H,H;R	a3;a2:B	·_consts+1008(SB),Q;C(Q)(H*1),H;C-1(H),H;A	H,H;U(T)(H*1),H;a3:K	H,H;Y	a5
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,68a;C	472(J),H;A(H)(T*1),H;K	H,H;S	ad;R	a7;a4:A$598,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn14611(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;B	F,D;A	52a,F;a5:A	F,80(D)
f
a6:
f
a7:A(N)(T*1),G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn14657(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;B	32(F),N;K	D,D;S	a8
A	l1+12(FP),G
R	a9;a8:
A	l1+12(FP),G
I	D,G;S	aa;a9:A	68a,H;A(H)(N*1),H;B	F,D
A	l0+8(FP),J
A	G,M;A	H,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn14658(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;B	F,D;A	52a,F;R	a5;aa:C	60(G),T;A(T)(N*1),N;K	N,N;Y	ab;B	F,D
A	l0+8(FP),J
A	l2+16(FP),M
A$548,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn14611(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;B	F,D;A	52a,F;R	a5;ab:B	F,D
A	l0+8(FP),J
A	l2+16(FP),M
A$547,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn14611(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;B	F,D;A	52a,F;R	a5;ac:
B	m+0(FP),D
B	32(D),T;A	56a,L;s	L
A	l1+12(FP),G
A	52a,F
A	l0+8(FP),J
A	l2+16(FP),M
A	68a,N;ad:A	L,H;U(T)(H*1),H;K	H,H;Y	a7;C-4(F),Q;A	H,(T)(Q*1);y	SIB,T;K	T,T;AN	ae;A	L,60a;A	Q,64a;C-4(F),G;A	L,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn14453(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;B	32(F),G;A	64a,M;A(M)(G*1),H;A	60a,G;C(G)(D*1),L;B	F,D;ae:A	L,56a;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn14711(SB);E 16a,D;K	D,D;S	ac
B	m+0(FP),D
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),M
A$555,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn14611(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),T
A	l0+8(FP),J
A	68a,N;R	a7

TEXT ·Fn14701(SB),$64-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	20(M),H;A(H)(F*1),H;K	H,H;Y	a0;A	H,N;R	at;a0:W	N,N;a1:K	N,N;Y	a2;C	20(G),N;A(F)(N*1),N;K	N,N;S	ar;R	ao;a2:K	H,H;a3:Y	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
R	a6;a4:A$1,D;a5:
A D,r0+24(FP)
f
a6:C	4(H),N;A(N)(F*1),N;K	N,N;Y	aa;A	N,N;A(N)(F*1),N;K	N,N;Y	aa;I	N,$145;AU	R9B;U	R9B,T;I	N,$26;AU	R10B;U	R10B,L;K	T,L;S	a7;A	H,H;A(F)(H*1),H;R	ai;a7:C	20(G),T;A(F)(T*1),T;K	T,T;S	al;a8:W	N,N;a9:K	N,N;Y	aa;A	H,52a;A	N,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn14722(SB)
B	m+0(FP),D
I	40(D),$0;S	aj;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,H
A	l2+16(FP),M
aa:C	20(M),N;A	N,T;W	L,L;R	ac;ab:A	N,L;ac:A	N,N;A(F)(N*1),N;K	N,N;Y	ae;I	H,N;S	ab;A	H,N;A(F)(N*1),N;K	L,L;Y	ad;A	L,T;A	N,(F)(T*1);R	ae;ad:A	T,T;A	N,(F)(T*1);ae:A	H,N;C	20(G),T;A(F)(N*1),L;A$0,(F)(N*1);A(F)(T*1),N;K	N,N;S	ag;C	20(G),N;A	N,N;A	H,(F)(N*1);R	ah;af:A	T,N;ag:A	N,N;A(F)(N*1),T;K	T,T;S	af;A	H,(F)(N*1);ah:A	L,H;ai:K	H,H;S	a6;R	ak;aj:W	D,D
A D,r0+24(FP)
f
ak:A$1,D;R	a5;al:C	4(T),L;A(L)(F*1),L;K	L,L;Y	am;A	L,L;A(F)(L*1),L;I	L,N;Y	an;am:A	T,T;A(T)(F*1),T;K	T,T;S	al;R	a8;an:A	T,N;R	a9;ao:W	N,N;ap:K	N,N;S	aq;K	H,H;R	a3;aq:W	D,D;R	a5;ar:C	4(N),T;A(T)(F*1),T;K	T,T;Y	as;A	T,T;A(T)(F*1),T;I	T,$64;Y	ap;as:A	N,N;A(N)(F*1),N;K	N,N;S	ar;R	ao;at:C	4(H),T;A(T)(F*1),T;K	T,T;Y	au;A	T,T;A(T)(F*1),T;I	T,$64;Y	av;au:A	H,H;A(H)(F*1),H;K	H,H;S	at;A	N,H;R	a0;av:A	H,T;A	N,H;A	T,N;R	a1

TEXT ·Fn14737(SB),$64-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	68(J),F;C	484(J),H;A(H)(G*1),H;A	H,44a;A(F)(G*1),F;A	F,48a;K	H,H;S	a0;C	84(F),M;A(M)(G*1),M;C	48(F),N;V(G)(N*1),M;A	M,M;AY(G)(M*1),N;y(N),N;K	N,N;AW	a0;B	·_consts+1016(SB),T;C(T)(N*4),T;A	T,T;A(T)(G*1),T;AE$6,T;AC	a0;V$32,N;z	R8B,(G)(M*1);a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	·_consts+1024(SB),F;V	J,F;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn14467(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),F;I	D,$-1;S	a1;A$255,D;R	a8;a1:A	44a,H;K	H,H;R	a3;a2:A	44a,H;K	H,H;a3:S	a4;I	D,$127;AD	a8;B	·_consts+1016(SB),M;C(M)(D*4),M;A	M,M;A(F)(M*1),M;AE$2,M;AC	a8;u$1,M;k$32,M;V	M,D;R	a5;a4:A	D,52a;A	D,J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn14711(SB);E 16a,D;K	D,D;Y	a7
B	m+0(FP),G
A	52a,D;a5:A	48a,J;A	D,F;B	G,D;A	F,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn14717(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),G;B	·_consts+1024(SB),F
A	l0+8(FP),H
V	H,F;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn14467(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),F;I	D,$-1;S	a2;A$-1,D;R	a8;a6:W	D,D
A D,r0+16(FP)
f
a7:
B	m+0(FP),G
B	32(G),F;A	52a,D;a8:A	48a,G;C	92(G),J;A(J)(F*1),J;V$52,G;A	J,(F)(G*1);y	AL,D
A D,r0+16(FP)
f

TEXT ·Fn15006(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,T;v	N,H;I	H,$65536;AN	a0;O Hp28(SB);R	af;a0:B	32(D),H;C-32(T),N;A	N,80(D);B	·_consts+1032(SB),N;U(H)(N*1),N;I	N,$49;Y	a1;A$-6,G;R	a9;a1:K	J,J;S	a2;B	D,H;A$-2,G;R	aa;a2:C	24(J),N;A$0,(H)(N*1);C	32(J),N;A(N)(H*1),T;K	T,T;S	a3;C	40(J),L;A$0,(H)(L*1);A$10271,(H)(N*1);A$10271,T;a3:C	36(J),N;A(H)(N*1),L;K	L,L;S	a4;A$10272,(H)(N*1);a4:C	40(J),L;B	64(D),Q;E	T,T;A(L)(H*1),H;l	Q,T;w	ae;B	56(D),Q;AB$4,T;B(T)(Q*1),X;B	8(T)(Q*1),F;B	Ty4(SB),T;l	X,T;S	ad
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,68a;A	L,64a;B(F),N;A	H,J;A$1,G;A$7120,M;n$-24;O	N;n$24
B	m+0(FP),H
I	40(H),$0;S	a7;K	D,D;S	a5;A$-4,G;R	aa;a5:A	D,56a;B	32(H),F;B	F,72a;C	8(D),J;B	H,D;W	G,G;A$7112,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB);A	56a,F;C	4(F),H;B	72a,N;A$16180,(N)(H*1);A	F,H
A	l0+8(FP),J
A	J,(N)(H*1);C	28(J),H;A	H,60a;A	F,(N)(H*1)
B	m+0(FP),D
A	l1+12(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn15005(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;K	D,D;S	a6;B	F,D;W	G,G;R	a9;a6:B	32(F),H;A	68a,M;r	H,M;E(M),M;B	64(F),N;A	64a,T;A(T)(H*1),J;l	N,M;w	ac;B	56(F),H;AB$4,M;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty5(SB),M;l	N,M;S	ab;A	D,52a;B(H),M;B	F,D;A	56a,G;B	H,F;n$-24;O	M;n$24
B	m+0(FP),H
I	40(H),$0;Y	a8;a7:W	D,D
A D,r0+16(FP)
f
a8:B	32(H),G;A	60a,F;A$0,(G)(F*1);B	H,D;A	52a,G;a9:B	D,H;aa:V$32,80(H);A	G,D
A D,r0+16(FP)
f
ab:B	N,D;B	M,J;B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);ad:B	X,D;B	T,J;B	Ty1(SB),G;O	Tsig(SB);ae:O	Tbnd(SB);af:AR	D,D;R	af

TEXT ·Fn15007(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),N;A	H,T;v	N,H;I	H,$65536;AN	a0;O Hp28(SB);R	af;a0:B	32(D),H;C-32(T),N;A	N,80(D);B	·_consts+1032(SB),N;U(H)(N*1),N;I	N,$49;Y	a1;A$-6,G;R	a9;a1:K	J,J;S	a2;B	D,H;A$-2,G;R	aa;a2:C	24(J),N;A$0,(H)(N*1);C	32(J),N;A(N)(H*1),T;K	T,T;S	a3;C	40(J),L;A$0,(H)(L*1);A$10271,(H)(N*1);A$10271,T;a3:C	36(J),N;A(H)(N*1),L;K	L,L;S	a4;A$10272,(H)(N*1);a4:C	40(J),L;B	64(D),Q;E	T,T;A(L)(H*1),H;l	Q,T;w	ae;B	56(D),Q;AB$4,T;B(T)(Q*1),X;B	8(T)(Q*1),F;B	Ty4(SB),T;l	X,T;S	ad
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,68a;A	L,64a;B(F),N;A	H,J;A$1,G;A$7120,M;n$-24;O	N;n$24
B	m+0(FP),H
I	40(H),$0;S	a7;K	D,D;S	a5;A$-4,G;R	aa;a5:A	D,56a;B	32(H),F;B	F,72a;C	8(D),J;B	H,D;W	G,G;A$7112,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB);A	56a,F;C	4(F),H;B	72a,N;A$16180,(N)(H*1);A	F,H
A	l0+8(FP),J
A	J,(N)(H*1);C	28(J),H;A	H,60a;A	F,(N)(H*1)
B	m+0(FP),D
A$15,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn15005(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;K	D,D;S	a6;B	F,D;W	G,G;R	a9;a6:B	32(F),H;A	68a,M;r	H,M;E(M),M;B	64(F),N;A	64a,T;A(T)(H*1),J;l	N,M;w	ac;B	56(F),H;AB$4,M;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty5(SB),M;l	N,M;S	ab;A	D,52a;B(H),M;B	F,D;A	56a,G;B	H,F;n$-24;O	M;n$24
B	m+0(FP),H
I	40(H),$0;Y	a8;a7:W	D,D
A D,r0+16(FP)
f
a8:B	32(H),G;A	60a,F;A$0,(G)(F*1);B	H,D;A	52a,G;a9:B	D,H;aa:V$32,80(H);A	G,D
A D,r0+16(FP)
f
ab:B	N,D;B	M,J;B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);ad:B	X,D;B	T,J;B	Ty1(SB),G;O	Tsig(SB);ae:O	Tbnd(SB);af:AR	D,D;R	af

TEXT ·Fn15196(SB),$56-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;W	F,F;R	a1;a0:B	32(D),G
A	l0+8(FP),J
A	40a,F;a1:C	36(J),H;A(H)(G*1),H;C	16(H),M;A(M)(G*1),N;R	a3;a2:A	T,F;a3:A	N,T;U(G)(T*1),T;I	T,$32;Y	a5;C-9(T),L;U	R10B,L;I	L,$2;AF	a4;I	T,$13;Y	a5;R	a8;a4:I	T,$10;Y	a6;a5:C	32(H),T;s(G)(T*1);R	a7;a6:C	32(H),T;A$1,(G)(T*1);C	28(H),T;s(G)(T*1);a7:C	1(F),T;s	N;A	N,L;U(G)(L*1),L;I	F,T;A$2147483647,F;AV	F,T;K	L,L;S	a2;A	T,40a;A	N,(G)(M*1);B D,(j);A J,8a;O ·gcasmFwdFn15280(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Y	a0;R	aa;a8:A	N,(G)(M*1);I	F,$5;AW	a9;C	52(H),M;U(M)(G*1),M;AE$6,M;AF	a9;V$20,H;A(H)(G*1),G;v	N,G;I	G,$249;AM	a9;A	F,44a;B D,(j);A J,8a;O ·gcasmFwdFn15280(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	aa;A	44a,F;a9:A	F,D
A D,r0+16(FP)
f
aa:W	D,D
A D,r0+16(FP)
f

TEXT ·Fn15254(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	472(J),F;C	36(J),H;A(H)(G*1),H;C	16(H),M;V$204,J;A(J)(G*1),N;A(F)(G*1),T;A(M)(G*1),M;I	N,$1;AD	a0;A$1,N;a0:V	M,N;V$20,H;A(H)(G*1),H;I	H,N;AD	a4;a1:v	M,N;A	N,H;u$31,N;K	H,H;A$0,M;AV	H,M;A$0,H;As	T,H;a2:A	H,(G)(F*1);A	M,(G)(J*1);A	N,D
A D,r0+16(FP)
f
a3:A	L,T;a4:A	N,L;U(G)(L*1),L;K	T,T;Y	a5;I	T,L;A$0,L;t	T,L;R	a6;a5:I	L,$34;Y	a6;I	L,$39;Y	a6;I	L,$62;Y	a7;W	L,L;a6:s	N;I	H,N;AD	a3;A	L,T;A	H,N;R	a1;a7:W	H,H;W	M,M;A$1,N;R	a2

TEXT ·Fn15328(SB),$56-12
P
B m+0(FP),D
E l0+8(FP),J
AK	AL,(D);K	J,J;Y	a8
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;C	32(J),H;A(H)(F*1),H;K	H,H;Y	a2;C	8(J),H;A(H)(F*1),M;K	M,M;S	a1;A	H,44a;W	J,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn15635(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),G;A	44a,H;A	D,(G)(H*1);K	D,D;S	a0;B	F,G
A	l0+8(FP),J
R	a6;a0:
A	l0+8(FP),J
B	G,F;A	D,M
B	m+0(FP),D
a1:C	92(M),G;A$128,(F)(G*1);C	360(J),G;A(F)(G*1),G;C	88(M),H;A	G,(F)(H*1);R	a5;a2:C	20(J),G;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn15365(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a7;B	32(G),F
A	l0+8(FP),J
C	8(J),H;A	D,(F)(H*1);K	D,D;Y	a6;C	92(D),H;C	360(J),M;A(M)(F*1),N;u$15,N;k$4,N;A	N,(F)(H*1);A(M)(F*1),H;C	88(D),M;A	H,(F)(M*1);C	28(J),H;A(H)(F*1),H;C	40(D),M;A	H,(F)(M*1);C	364(J),H;A(H)(F*1),H;K	H,H;S	a3;B	G,D;R	a5;a3:C	296(J),H;A(H)(F*1),H;C	80(D),M;A	H,(F)(M*1);K	H,H;S	a4;B	G,D;R	a5;a4:A	H,H;s(F)(H*1);B	G,D;a5:C	8(J),G;A(F)(G*1),H;K	H,H;Y	a8;V$72,H;A(F)(H*1),H;K	H,H;S	a8;C	36(J),H;A(H)(F*1),H;K	H,H;Y	a8;V$4,H;A(H)(F*1),F;K	F,F;Y	a8;A	G,44a;A	F,J;B D,(j);A J,8a;O ·gcasmFwdFn15470(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a7;B	32(G),F;A	44a,H;A(H)(F*1),H;V$72,H;A	D,(F)(H*1);K	D,D;S	a8
A	l0+8(FP),J
a6:B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn15273(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:
f
a8:
f

TEXT ·Fn15401(SB),$48-12
P
B m+0(FP),D
E l0+8(FP),J
AK	AL,(D);K	J,J;Y	aa;B	32(D),G;C	4(J),F;A(F)(G*1),H;I	H,$14;S	a1;C	32(J),D;A(D)(G*1),D;K	D,D;Y	a3;C	44(D),H;A(H)(G*1),M;I	M,J;S	a0;A$0,(G)(H*1);a0:V$48,D;A(D)(G*1),H;I	H,J;S	a3;A$0,(G)(D*1);R	a3;a1:I	H,$17;Y	a2;I	H,$18;Y	aa;R	a3;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,36a;B D,(j);A J,8a;O ·gcasmFwdFn15392(SB)
B	m+0(FP),G
I	40(G),$0;S	ab;B	32(G),G;A	36a,F
A	l0+8(FP),J
a3:C	20(J),D;A(D)(G*1),H;K	H,H;Y	a7;A(G)(F*1),F;I	F,$2;S	a4;C	44(H),F;A(G)(F*1),H;I	H,J;S	a6;C	24(J),H;A(G)(H*1),H;A	H,(G)(F*1);R	a6;a4:C	12(H),F;A(F)(G*1),M;I	M,J;S	a5;C	24(J),M;A(G)(M*1),M;A	M,(G)(F*1);a5:C	16(H),F;A(F)(G*1),H;I	H,J;S	a6;C	28(J),H;A(G)(H*1),H;A	H,(G)(F*1);a6:A$0,(G)(D*1);a7:C	28(J),D;C	24(J),F;A(G)(F*1),J;A(G)(D*1),D;K	J,J;Y	a8;C	28(J),H;A	D,(G)(H*1);a8:K	D,D;Y	a9;V$24,D;A	J,(G)(D*1);a9:B$0,(G)(F*1);aa:
f
ab:
f

TEXT ·Fn15450(SB),$32-12
P
B m+0(FP),D
E l0+8(FP),J
AK	AL,(D);K	J,J;Y	aa
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;A	J,M;A(M)(H*1),M;K	M,M;Y	a0;B	·_consts+72(SB),N;r	N,H;E(H),H;B	64(D),N;l	N,H;w	au;B	56(D),N;AB$4,H;B(H)(N*1),T;B	8(H)(N*1),F;B	Ty0(SB),H;l	T,H;S	at;B(F),G;A	M,J;O	G
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),H
A	l0+8(FP),J
a0:C	12(J),M;A(M)(H*1),M;K	M,M;Y	a1;B	·_consts+72(SB),N;r	N,H;E(H),H;B	64(D),N;l	N,H;w	as;B	56(D),N;AB$4,H;B(H)(N*1),T;B	8(H)(N*1),F;B	Ty0(SB),H;l	T,H;S	ar;B(F),G;A	M,J;O	G
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),H
A	l0+8(FP),J
a1:C	16(J),M;A(M)(H*1),M;K	M,M;Y	a2;B	·_consts+72(SB),N;r	N,H;E(H),H;B	64(D),N;l	N,H;w	aq;B	56(D),N;AB$4,H;B(H)(N*1),T;B	8(H)(N*1),F;B	Ty0(SB),H;l	T,H;S	ap;B(F),G;A	M,J;O	G
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),H
A	l0+8(FP),J
a2:C	24(J),M;A(M)(H*1),M;K	M,M;Y	a3;B	·_consts+72(SB),N;r	N,H;E(H),H;B	64(D),N;l	N,H;w	ao;B	56(D),N;AB$4,H;B(H)(N*1),T;B	8(H)(N*1),F;B	Ty0(SB),H;l	T,H;S	an;B(F),G;A	M,J;O	G
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),H
A	l0+8(FP),J
a3:C	32(J),M;A(M)(H*1),M;K	M,M;Y	a4;B	·_consts+72(SB),N;r	N,H;E(H),H;B	64(D),N;l	N,H;w	am;B	56(D),N;AB$4,H;B(H)(N*1),T;B	8(H)(N*1),F;B	Ty0(SB),H;l	T,H;S	al;B(F),G;A	M,J;O	G
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),H
A	l0+8(FP),J
a4:C	4(J),M;A(M)(H*1),M;K	M,M;Y	a5;B	·_consts+72(SB),N;r	N,H;E(H),H;B	64(D),N;l	N,H;w	ak;B	56(D),N;AB$4,H;B(H)(N*1),T;B	8(H)(N*1),F;B	Ty0(SB),H;l	T,H;S	aj;B(F),G;A	M,J;O	G
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),H
A	l0+8(FP),J
a5:C	8(J),M;A(M)(H*1),M;K	M,M;Y	a6;B	·_consts+72(SB),N;r	N,H;E(H),H;B	64(D),N;l	N,H;w	ai;B	56(D),N;AB$4,H;B(H)(N*1),T;B	8(H)(N*1),F;B	Ty0(SB),H;l	T,H;S	ah;B(F),G;A	M,J;O	G
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),H
A	l0+8(FP),J
a6:C	28(J),M;A(M)(H*1),M;K	M,M;Y	a7;B	·_consts+72(SB),N;r	N,H;E(H),H;B	64(D),N;l	N,H;w	ag;B	56(D),N;AB$4,H;B(H)(N*1),T;B	8(H)(N*1),F;B	Ty0(SB),H;l	T,H;S	af;B(F),G;A	M,J;O	G
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),H
A	l0+8(FP),J
a7:C	40(J),M;A(M)(H*1),M;K	M,M;Y	a8;B	·_consts+72(SB),N;r	N,H;E(H),H;B	64(D),N;l	N,H;w	ae;B	56(D),N;AB$4,H;B(H)(N*1),T;B	8(H)(N*1),F;B	Ty0(SB),H;l	T,H;S	ad;B(F),G;A	M,J;O	G
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),H
A	l0+8(FP),J
a8:r	·_consts+72(SB),H;E(H),H;B	64(D),M;l	M,H;w	ac;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;l	N,H;S	ab;B(F),G;O	G
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:
f
aa:
f
ab:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);ad:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ae:O	Tbnd(SB);af:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ag:O	Tbnd(SB);ah:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ai:O	Tbnd(SB);aj:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ak:O	Tbnd(SB);al:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);am:O	Tbnd(SB);an:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ao:O	Tbnd(SB);ap:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);aq:O	Tbnd(SB);ar:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);as:O	Tbnd(SB);at:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);au:O	Tbnd(SB);AR	D,D

TEXT ·Fn15553(SB),$88-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;C-16(H),N;A	N,80(D);A	M,T;A$-1,(F)(T*1);I	J,$9436976;Y	a4;K	J,J;S	a0;A$-1,X;R	a6;a0:A	J,M;A$9436976,L;A$16,Q;R	a2;a1:s	J;s	L;AH	Q;a2:A	J,X;U(X)(F*1),X;B	·_consts+1040(SB),Z;V	Z,X;U(X)(F*1),X;A	L,d;U(d)(F*1),d;V	d,Z;U(Z)(F*1),Z;v	Z,X;K	X,X;S	a5;K	Q,Q;Y	a3;K	d,d;S	a1;A	M,J;R	a4;a3:A	M,J;a4:W	X,X;R	a6;a5:A	M,J;a6:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,68a;A	N,64a;B	T,72a;K	X,X;Y	a8;I	J,$9440385;Y	ap;K	J,J;S	a7;A$-1,X;R	ar;a7:A	J,M;A$9440385,L;A$7,Q;R	an;a8:A$16,F;a9:V	F,J;W	G,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn15458(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ai;K	D,D;Y	aa;B	32(F),H;R	ac;aa:A$2,D;ab:A	68a,G;A	G,80(F)
A D,r0+24(FP)
f
ac:A	D,60a;A	64a,M;A	M,N;A$438,(H)(N*1);K	D,D
A	l0+8(FP),J
t	D,J
A	l1+12(FP),H
K	H,H;A$67108864,G;A$268472320,H;t	H,G;B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn14064(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	ai;B	32(F),H;K	D,D;AN	ag;B	·_consts+400(SB),M;A(H)(M*1),M;I	M,$28;Y	ad;I	M,$44;S	ae;ad:A$1524,M;R	ah;ae:C-2(M),N;I	N,$73;AD	af;B	·_consts+1048(SB),N;C(N)(M*2),M;C-4(M),M;A	M,M;g(H)(M*1),M;R	ah;af:A$1500,M;R	ah;ag:B	72a,N;A	D,(H)(N*1);W	M,M;ah:B	·_consts+72(SB),N;r	N,H;E(H),H;B	64(F),N;l	N,H;w	al;B	56(F),N;AB$4,H;B(N)(H*1),D;B	8(N)(H*1),H;B	Ty0(SB),J;l	D,J;S	ak;A	M,56a;B(H),G;B	F,D;A	60a,J;B	H,F;n$-32;O	G;n$32
B	m+0(FP),G
I	40(G),$0;Y	aj;ai:W	D,D
A D,r0+24(FP)
f
aj:B	G,F;A	56a,D;R	ab;ak:B	Ty1(SB),G;O	Tsig(SB);al:O	Tbnd(SB);am:s	J;s	L;AH	Q;an:A	J,X;U(X)(F*1),X;B	·_consts+1040(SB),Z;V	Z,X;U(X)(F*1),X;A	L,d;U(d)(F*1),d;V	d,Z;U(Z)(F*1),Z;v	Z,X;K	X,X;S	aq;K	Q,Q;Y	ao;K	d,d;S	am;A	M,J;R	ap;ao:A	M,J;ap:W	X,X;R	ar;aq:A	M,J;ar:K	X,X;Y	at;I	J,$9437777;Y	au;K	J,J;Y	as;A	J,M;A$9437777,L;A$5,Q;R	ay;as:A$-1,M;R	av;at:A$7,F;R	a9;au:W	M,M;av:K	M,M;Y	aw;W	D,D;B	F,H
B	m+0(FP),F
R	ac;aw:A$5,F;R	a9;ax:s	J;s	L;AH	Q;ay:A	J,X;U(X)(F*1),X;B	·_consts+1040(SB),Z;V	Z,X;U(X)(F*1),X;A	L,d;U(d)(F*1),d;V	d,Z;U(Z)(F*1),Z;v	Z,X;K	X,X;S	b0;K	Q,Q;Y	az;K	d,d;S	ax;A	M,J;R	au;az:A	M,J;R	au;b0:A	M,J;A	X,M;R	av

TEXT ·Fn15620(SB),$80-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
B	32(D),L;r	·_consts+1056(SB),L;E(L),L;B	64(D),Q;l	Q,L;w	ai;B	56(D),Q;AB$4,L;B(L)(Q*1),X;B	8(L)(Q*1),F;B	Ty6(SB),L;l	X,L;S	ah
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	T,l5+28(FP)
B(F),G;A$44,J;n$-32;O	G;n$32
B	m+0(FP),G
I	40(G),$0;S	ad;K	D,D;Y	ac;A	D,68a;B	32(G),H;C	12(D),M
A	l0+8(FP),N
A	N,(H)(M*1);C	8(D),M;A$0,(H)(M*1);A	D,M;B$0,(H)(M*1);I	N,$5;Y	a0;I	N,$8;S	a3;a0:B	G,D
A	l1+12(FP),J
B D,(j);A J,8a;O ·gcasmFwdFn15619(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	ad;B	32(G),H;K	D,D;S	a1;A	68a,D;R	a3;a1:A	D,M;U(H)(M*1),M;K	M,M;S	a2;A	D,F;W	J,J;A	68a,D;R	a6;a2:A	D,M;A	M,F;R	a5;a3:
A	l1+12(FP),M
K	M,M;S	a4;W	F,F;W	J,J;R	a6;a4:W	F,F;a5:A	F,64a;B	G,D;A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	ad;B	32(G),H;A	64a,F;A	D,J;A	68a,D;a6:C	16(D),M;A	J,(H)(M*1);K	F,F;Y	a7;B	·_consts+72(SB),M;r	M,H;E(H),H;B	64(G),M;l	M,H;w	ag;B	56(G),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),H;B	Ty0(SB),J;l	N,J;S	af;B(H),M;B	G,D;A	F,J;B	H,F;n$-32;O	M;n$32
B	m+0(FP),D
I	40(D),$0;S	ad;B	32(D),H;A	68a,D
B	m+0(FP),G
a7:
A	l2+16(FP),J
K	J,J;S	a8;W	F,F;R	a9;a8:B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	ad;B	32(G),H
A	l2+16(FP),J
A	D,F;A	68a,D;a9:C	20(D),M;A	F,(H)(M*1)
A	l3+20(FP),F
K	F,F;t	F,J;K	J,J;S	aa;W	G,G;R	ab;aa:B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	ad;B	32(G),H;A	D,G;A	68a,D;ab:C	40(D),F
A	l5+28(FP),J
A	J,(H)(F*1);C	32(D),F;B$0,(H)(F*1);C	28(D),F
A	l4+24(FP),J
A	J,(H)(F*1);C	24(D),F;A	G,(H)(F*1)
A D,r0+32(FP)
f
ac:B	G,D;W	J,J;A	J,G;A	G,M;A$20,H;A	G,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;Y	ae;ad:W	D,D
A D,r0+32(FP)
f
ae:W	D,D
A D,r0+32(FP)
f
af:B	N,D;B	Ty1(SB),G;O	Tsig(SB);ag:O	Tbnd(SB);ah:B	X,D;B	L,J;B	Ty1(SB),G;O	Tsig(SB);ai:O	Tbnd(SB);AR	D,D

TEXT ·Fn15646(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	362(J),T;U(T)(F*1),T;C	36(J),L;A	L,76a;A(L)(F*1),Q;C	16(Q),X;A(X)(F*1),Z;A	Z,d;U(d)(F*1),d;K$8,T;A$50000,N;A$10000000,T;t	T,N;I	d,$34;Y	a1;I	d,$39;Y	a0;W	D,D;R	a5;a0:C	1(Z),T;A	T,(F)(X*1);C	32(Q),T;s(F)(T*1);A$24091852,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn15643(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a2;B	32(F),G;A	76a,F;A(F)(G*1),F;C	16(F),J;A(J)(G*1),H;A	H,M;U(M)(G*1),M;I	M,$39;S	a5;s	H;A	H,(G)(J*1);R	a4;a1:C	1(Z),T;A	T,(F)(X*1);C	32(Q),T;s(F)(T*1);A$24091844,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn15643(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:W	D,D
A D,r0+16(FP)
f
a3:B	32(F),G;A	76a,F;A(F)(G*1),F;C	16(F),J;A(J)(G*1),H;A	H,M;U(M)(G*1),M;I	M,$34;S	a5;s	H;A	H,(G)(J*1);a4:V$32,F;s(G)(F*1);a5:
A D,r0+16(FP)
f

TEXT ·Fn15769(SB),$80-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AK	AL,(D);K	J,J;S	a0;W	G,G;R	a5;a0:K	G,G;S	a1;W	G,G;R	a5;a1:K	H,H;S	a2;W	G,G;R	a5;a2:B	32(D),N;r	·_consts+1056(SB),N;E(N),N;B	64(D),T;l	T,N;w	aa;B	56(D),T;AB$4,N;B(T)(N*1),L;B	8(T)(N*1),F;B	Ty6(SB),N;l	L,N;S	a9
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B(F),G;A$64,J;n$-32;O	G;n$32
B	m+0(FP),G
I	40(G),$0;S	a7;B	32(G),F;K	D,D;S	a3
A	l0+8(FP),T
V$12,T;A$2,(F)(T*1);B	G,D;W	J,J;A	J,G;A	G,M;A$14,H;A	G,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;W	D,D
A D,r0+24(FP)
f
a3:A	D,68a;C	8(D),H;B$0,(F)(H*1);A	D,M;B$0,(F)(M*1);C	56(D),M;A$0,(F)(M*1);C	48(D),M;B$0,(F)(M*1);C	40(D),M;B$0,(F)(M*1);C	32(D),M;B$0,(F)(M*1);C	24(D),M;B$0,(F)(M*1);C	16(D),M;B$0,(F)(M*1);C	60(D),M;A$0,(F)(M*1);A$2,(F)(H*1);C	4(D),H;A$5,(F)(H*1);B	G,D
A	l3+20(FP),J
B D,(j);A J,8a;O ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a7;B	32(G),F;A	68a,H;C	20(H),N;A	D,(F)(N*1);K	D,D;S	a4;B	G,D;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn15757(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F
A	l0+8(FP),T
V$12,T;A$2,(F)(T*1);W	J,J;A	J,G;A	G,M;A$14,H;A	G,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;W	D,D
A D,r0+24(FP)
f
a4:B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),M
B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn15770(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;K	D,D;AW	a6
A	l2+16(FP),G
K	G,G;S	a5;B	32(F),G
A	l0+8(FP),F
V$28,F;A(G)(F*1),M;A	M,G;a5:A	G,D
A D,r0+24(FP)
f
a6:B	F,D;A	68a,J;B D,(j);A J,8a;O ·gcasmFwdFn15757(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:W	D,D
A D,r0+24(FP)
f
a8:W	D,D
A D,r0+24(FP)
f
a9:B	L,D;B	N,J;B	Ty1(SB),G;O	Tsig(SB);aa:O	Tbnd(SB);AR	D,D

TEXT ·Fn15869(SB),$168-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	F,156a;C-16(F),X;B	32(D),Z;A	X,80(D);K	H,H;Y	a5
A	H,l3+20(FP)
K	M,M;S	a1;A	G,L;U(Z)(L*1),L;I	L,$35;Y	a7;A	H,J;A$1,M;A$9760739,H;A	G,N;W	T,T;A	T,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn15833(SB)
B	m+0(FP),F
I	40(F),$0;S	a8;B	32(F),D
A	l3+20(FP),G
V$40,G;A(G)(D*1),J;K	J,J;Y	a0;B	F,D;A	156a,F;R	a7;a0:A$37,(D)(G*1);B	F,D;A	156a,F;R	a7;a1:A	M,L;A(L)(Z*1),L;I	L,$4;Y	a3;A	H,J;A$1,M;A$9726653,H;A	G,N;W	T,T;A	T,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn15833(SB)
B	m+0(FP),F
I	40(F),$0;S	a8;B	32(F),D
A	l3+20(FP),G
V$40,G;A(G)(D*1),J;K	J,J;Y	a2;B	F,D;A	156a,F;R	a7;a2:A$37,(D)(G*1);B	F,D;A	156a,F;R	a7;a3:A	H,J;A	M,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn15841(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a8;K	D,D;S	a4;B	F,D;A	156a,F;R	a7;a4:B	32(F),G
A	l3+20(FP),J
V$112,J;A	D,(G)(J*1);B	F,D;A	156a,F;R	a7;a5:B	·_consts+1064(SB),d;A(d)(Z*1),d;B	·_consts+1072(SB),J;A(J)(Z*1),M;V$-12,F;A$0,(Z)(F*1);A	X,F;A	G,(Z)(F*1);A$0,80a;A	G,84a;B$0,88a;B$41766628513284096,F;B	F,96a;A	X,104a;W	J,J;A	d,G;A	J,H;A	J,N;A$19,T;A$1,L;A$2,Q;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;A L,32a;A Q,36a;A 80a,X;A X,40a;A 84a,X;A X,44a;A 88a,X;A X,48a;A 92a,X;A X,52a;A 96a,X;A X,56a;A 100a,X;A X,60a;A 104a,X;A X,64a;O ·gcasmFwdFn15158(SB);E 72a,D
B	m+0(FP),F
I	40(F),$0;S	a8;K	D,D;AW	a6;B	F,D;A	156a,F;R	a7;a6:B	F,D;W	J,J;A	J,G;A	G,M;A$19,H;A	G,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;S	a8;B	F,D;A	156a,F;a7:A	F,80(D)
f
a8:
f

TEXT ·Fn1588(SB),$72-12
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	20(J),F;A(F)(G*1),F;K	F,F;Y	a0
B	D,m+0(FP)
A	F,40a;C	16(J),H;A(H)(G*1),H;A	H,36a;A	H,J;R	a2;a0:
f
a1:A	M,F;a2:C	8(H),M;U(G)(M*1),M;K	M,M;Y	a9;C	16(H),M;B(M)(G*1),M;B	M,N;k$1,M;K	M,M;Y	a3;A	H,M;A(G)(M*1),M;k$-2,N;V$36,N;A	M,(G)(N*1);R	a9;a3:A	H,M;B(G)(M*1),T;AY-1(T),L;B	L,(G)(M*1);Aa	T,T;AO	a9;A	H,44a;B	N,56a;B	M,48a;R	a5;a4:A	40a,F;A	36a,J;A	44a,H;B	48a,M;B	56a,N;a5:C	48(N),T;A(T)(G*1),L;A	L,Q;A(G)(Q*1),Q;A	Q,(G)(T*1);C	16(L),T;A(T)(G*1),T;K	T,T;Y	a8;C	28(T),Q;A(G)(Q*1),Q;K	Q,Q;Y	a6;V$24,Q;A	T,(G)(Q*1);R	a7;a6:C	44(N),Q;A	T,(G)(Q*1);a7:C	24(T),Q;A(G)(Q*1),Q;K	Q,Q;Y	a8;V$28,Q;A	T,(G)(Q*1);a8:A	L,J;B D,(j);A J,8a;O ·gcasmFwdFn15354(SB)
B	m+0(FP),D
I	40(D),$0;S	aa;B	32(D),G;B	48a,F;B(F)(G*1),H;AY-1(H),M;B	M,(G)(F*1);Aa	H,H;AM	a4;A	40a,F;A	36a,J;A	44a,H;a9:V$32,H;A	F,M;AA$5,F;V	J,F;I	H,F;S	a1;R	a0;aa:
f

TEXT ·Fn15929(SB),$120-32
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
B	32(D),F;A	80(D),J;A	J,100a;C-48(J),H;A	H,104a;A	H,80(D);C-4(J),H;A	H,108a;A$0,(F)(H*1);V$-4,J;W	G,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn15902(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),F
A	l4+24(FP),T
K	T,T;S	a1;A	108a,X;A(F)(X*1),N
A	l3+20(FP),Z
K	Z,Z
A	l2+16(FP),G
t	Z,G
A	l5+28(FP),T
K	T,T;Y	a0;A	100a,X;C-28(X),Z;A	T,(F)(Z*1);C-32(X),Z;A	N,(F)(Z*1);C-32(X),F;A	F,48a
A	l0+8(FP),J
A	l1+12(FP),M
A$2,H;W	L,L;A$9801735,Q;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;A L,32a;A Q,36a;A 48a,X;A X,40a;O ·gcasmFwdFn15910(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),H;R	a2;a0:A	100a,X;V$-44,X;A$0,(F)(X*1);A	104a,X;A	X,Z;A	N,(F)(Z*1);A	X,48a
A	l0+8(FP),J
A	l1+12(FP),M
A$2,H;W	T,T;A	T,L;A$9814399,Q;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;A L,32a;A Q,36a;A 48a,X;A X,40a;O ·gcasmFwdFn15910(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),H;R	a2;a1:A	108a,X;A(F)(X*1),N;A	100a,X;C-16(X),Z;A	N,(F)(Z*1);C-12(X),Z;A	T,(F)(Z*1);C-16(X),F;A	F,48a
A	l3+20(FP),F
K	F,F
A	l2+16(FP),G
t	F,G
A	l0+8(FP),J
A	l1+12(FP),M
A$2,H;W	L,L;A$9801939,Q;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;A L,32a;A Q,36a;A 48a,X;A X,40a;O ·gcasmFwdFn15910(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),H;a2:A	108a,M;A(H)(M*1),J;K	J,J;Y	a4;B	·_consts+72(SB),M;r	M,H;E(H),H;B	64(D),M;l	M,H;w	a7;B	56(D),M;AB$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),H;l	N,H;S	a6;B(F),G;n$-48;O	G;n$48
B	m+0(FP),G
I	40(G),$0;Y	a5;a3:
f
a4:B	D,G;a5:A	100a,D;A	D,80(G)
f
a6:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);a7:O	Tbnd(SB);AR	D,D

TEXT ·Fn15934(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
C-1(J),G;E	G,G;l	G,$25;AD	ag;AY ·Fn15934_jt12(SB),D;R(D)(G*8);c$0x0F;c$0x1F;c$0x80;q$0x8A0B6E6B;c$0x0F;c$0x1F;c$0x80;q$0x75F49194;R a1;c$0x0F;c$0x1F;c$0x80;q$0x8A0B6439;c$0x0F;c$0x1F;c$0x80;q$0x75F49BC6;R a0;c$0x0F;c$0x1F;c$0x80;q$0x81ED2265;c$0x0F;c$0x1F;c$0x80;q$0x7E12DD9A;R ah;c$0x0F;c$0x1F;c$0x80;q$0x8A087891;c$0x0F;c$0x1F;c$0x80;q$0x75F7876E;R a2;c$0x0F;c$0x1F;c$0x80;q$0x8A10B8B2;c$0x0F;c$0x1F;c$0x80;q$0x75EF474D;R a3;c$0x0F;c$0x1F;c$0x80;q$0x8A10AE80;c$0x0F;c$0x1F;c$0x80;q$0x75EF517F;R a4;c$0x0F;c$0x1F;c$0x80;q$0x8A0E7F75;c$0x0F;c$0x1F;c$0x80;q$0x75F1808A;R a5;c$0x0F;c$0x1F;c$0x80;q$0x8A0E89A7;c$0x0F;c$0x1F;c$0x80;q$0x75F17658;R a6;c$0x0F;c$0x1F;c$0x80;q$0x8A16E4F8;c$0x0F;c$0x1F;c$0x80;q$0x75E91B07;R a7;c$0x0F;c$0x1F;c$0x80;q$0x8A13D5A1;c$0x0F;c$0x1F;c$0x80;q$0x75EC2A5E;R a8;c$0x0F;c$0x1F;c$0x80;q$0x8A13D907;c$0x0F;c$0x1F;c$0x80;q$0x75EC26F8;R a9;c$0x0F;c$0x1F;c$0x80;q$0x89EE7C20;c$0x0F;c$0x1F;c$0x80;q$0x761183DF;R aa;c$0x0F;c$0x1F;c$0x80;q$0x89EE8D1E;c$0x0F;c$0x1F;c$0x80;q$0x761172E1;R ab;c$0x0F;c$0x1F;c$0x80;q$0x89EB702F;c$0x0F;c$0x1F;c$0x80;q$0x76148FD0;R ac;c$0x0F;c$0x1F;c$0x80;q$0x81E4DD2B;c$0x0F;c$0x1F;c$0x80;q$0x7E1B22D4;R ad;c$0x0F;c$0x1F;c$0x80;q$0x81E4E75D;c$0x0F;c$0x1F;c$0x80;q$0x7E1B18A2;R ae;c$0x0F;c$0x1F;c$0x80;q$0x81E7EFE8;c$0x0F;c$0x1F;c$0x80;q$0x7E181017;R af;a0:A$9512072,D
A D,r0+16(FP)
f
a1:A$8718872,D;R	ai;a2:A$8718586,D
A D,r0+16(FP)
f
a3:A$9530657,D
A D,r0+16(FP)
f
a4:A$9530713,D
A D,r0+16(FP)
f
a5:A$9526375,D
A D,r0+16(FP)
f
a6:A$8731438,D
A D,r0+16(FP)
f
a7:A$8731494,D
A D,r0+16(FP)
f
a8:A$8718477,D
A D,r0+16(FP)
f
a9:A$8718454,D
A D,r0+16(FP)
f
aa:A$8731458,D
A D,r0+16(FP)
f
ab:A$8480636,D
A D,r0+16(FP)
f
ac:A$8480585,D
A D,r0+16(FP)
f
ad:A$8480609,D
A D,r0+16(FP)
f
ae:A$8949671,D
A D,r0+16(FP)
f
af:A$8901933,D
A D,r0+16(FP)
f
ag:I	J,$2000;Y	ak;I	J,$2001;Y	aj;ah:A$8486425,D;ai:
A D,r0+16(FP)
f
aj:A$8719903,D
A D,r0+16(FP)
f
ak:A$8990488,D
A D,r0+16(FP)
f

TEXT ·Fn15944(SB),$96-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;v	H,F;I	F,$65536;AW	a0;B	32(D),F;C-32(M),H;A	H,80(D);C	4(G),H;A(H)(F*1),M;K	M,M;AO	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,68a;A	G,N;B	N,80a;A(N)(F*1),T;W	G,G;W	L,L;R	a5;a0:O Hp28(SB);a1:AR	D,D;R	a1;a2:W	G,G;a3:V$32,80(D);A	G,D
A D,r0+16(FP)
f
a4:V$4,G;a5:C(G)(T*1),Q;A	Q,Q;A(Q)(F*1),Q;A	Q,X;A(F)(X*1),X;I	X,$2000;S	a8;C	8(Q),X;A(F)(X*1),X;I	X,$16;S	a8;C	4(Q),X;A(F)(X*1),X;K	X,X;Y	a8;I	J,X;Y	aa;C	36(X),Q;A(F)(Q*1),Z;AE$2,Z;AF	a8;AE$4,Z;AC	a8;V$56,X;A(F)(X*1),X;K	X,X;Y	a8;AQ$4,Z;A	Z,(F)(Q*1);A	80(D),M;A	96(D),T;A	M,Z;v	T,M;I	M,$65536;AW	a9;C-32(Z),M;A	M,80(D);C	4(X),M;A(F)(M*1),T;K	T,T;AO	a6;A	G,48a;A	Q,64a;A	M,60a;A	L,40a;A	X,X;B	X,72a;A(F)(X*1),Z;W	d,d;W	d,d;A	d,52a;W	d,d;R	ae;a6:W	M,M;a7:V$32,80(D);W$4,(F)(Q*1);K	M,M;S	ac;A(F)(H*1),M;A(F)(N*1),T;a8:s	L;I	M,L;AM	a4;R	a2;a9:O Hp28(SB);R	ab;aa:A	Q,G;R	a3;ab:R	ab;ac:A	M,G;R	a3;ad:V$4,d;B	72a,X;A	M,52a;A	60a,M;ae:C(d)(Z*1),X;A	X,X;A(X)(F*1),X;A	X,M;A(F)(M*1),M;I	M,$2000;S	ai;C	8(X),M;A(F)(M*1),M;I	M,$16;S	ai;C	4(X),M;A(F)(M*1),M;K	M,M;Y	ai;I	J,M;Y	ak;C	36(M),X;A(F)(X*1),G;AE$2,G;AC	af;A	48a,G;R	ai;af:AE$4,G;AF	ag;A	48a,G;R	ai;ag:V$56,M;A(F)(M*1),M;K	M,M;S	ah;A	48a,G;R	ai;ah:A	d,44a;A	X,56a;AQ$4,G;A	G,(F)(X*1);A	M,G;B D,(j);A J,8a;A G,12a;O ·Fn15944(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,M;W$4,(H)(M*1);K	D,D;S	aj;A	60a,M;A(H)(M*1),T;B	72a,N;A(H)(N*1),Z;B	F,D;A	48a,G
A	l0+8(FP),J
B	80a,N;A	40a,L;A	64a,Q;A	44a,d;B	H,F;A	68a,H;ai:A	52a,M;s	M;I	T,M;AM	ad;R	a6;aj:A	48a,G
A	l0+8(FP),J
B	80a,N;A	40a,L;A	64a,Q;B	H,F;A	D,M
B	m+0(FP),D
A	68a,H;R	a7;ak:A	X,M;R	a7

TEXT ·Fn16046(SB),$128-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AK	AL,(D);A$9614750,J;B D,(j);A J,8a;O ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;A	D,J;B	G,D
A	l2+16(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn15592(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;A	D,J;A$9822789,G;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn15592(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;A	D,116a;B	32(F),X
A	l0+8(FP),J
C	180(J),Z;A(X)(Z*1),Z;A(Z)(X*1),Z
A	l1+12(FP),d
C	12(d),G;A(G)(X*1),G;C(Z)(G*4),H;A	H,H;V$8,d;C(Z)(G*4),Z;C	4(Z),Z;A	Z,Z;A(Z)(X*1),Z;A(H)(X*1),L;A(d)(X*1),N;A	N,104a;K	Z,Z;S	a1;K	L,L;S	a0;W	G,G;R	a2;a0:
A	l4+24(FP),X
A	X,48a;A$0,52a;A$2,G;A$1877,M;W	H,H;A	D,T
A	l3+20(FP),Q
B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;A L,32a;A Q,36a;A 48a,X;A X,40a;A 52a,X;A X,44a;O ·gcasmFwdFn15894(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),H;R	a5;a1:A	L,112a;A	Z,100a;B	F,D;A$8391101,J;B D,(j);A J,8a;O ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;A	D,J;B	G,D;A	100a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn15592(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;A	D,J;A$8390771,G;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn15592(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;A	112a,G;K	G,G;S	a3;A	D,G;a2:B	F,D;A	G,J;A$9542285,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn15592(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;R	a4;a3:A	D,J;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn15592(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;a4:A	D,108a
A	l4+24(FP),X
A	X,48a;A$0,52a
A	l0+8(FP),J
A$2,G;A$1877,M;W	H,H;A	104a,N;A	116a,T;A	D,L
A	l3+20(FP),Q
B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;A L,32a;A Q,36a;A 48a,X;A X,40a;A 52a,X;A X,44a;O ·gcasmFwdFn15894(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),H;A	108a,J;K	J,J;Y	a5;B	·_consts+72(SB),M;r	M,H;E(H),H;B	64(D),M;l	M,H;w	ab;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;l	N,H;S	aa;B(F),G;n$-48;O	G;n$48
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),H;a5:A	116a,J;K	J,J;Y	a7;r	·_consts+72(SB),H;E(H),H;B	64(D),M;l	M,H;w	a9;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;l	N,H;S	a8;B(F),G;n$-48;O	G;n$48
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
f
a7:
f
a8:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);AR	D,D

TEXT ·Fn16497(SB),$88-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
C	296(J),G;r	32(D),G;A(G),J;A	J,68a;B D,(j);A J,8a;O ·gcasmFwdFn18084(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a4;K	D,D;SETGE	DL;U	DL,F
A	l2+16(FP),J
I	D,J;Aq	BL;U	BL,J;K	F,J;S	a0;B	G,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A$9133944,J;A$6355,G;A$8829866,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a4
A	l0+8(FP),J
A$80,G;A$786691,M;W	H,H;A	H,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn17985(SB)
B	m+0(FP),G
I	40(G),$0;S	a4;W	D,D
A D,r0+24(FP)
f
a0:A	D,72a;B	G,D;B D,(j);O ·gcasmFwdFn17984(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	a4;K	D,D;S	a1;B	G,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A$9133944,J;A$6361,G;A$8829866,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a4
A	l0+8(FP),J
A$80,G;A$786691,M;W	H,H;A	H,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn17985(SB)
B	m+0(FP),G
I	40(G),$0;S	a4;W	D,D
A D,r0+24(FP)
f
a1:A	D,76a;A	D,J;B	G,D;A	68a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn17999(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a4;K	D,D;Y	a2;B	F,D;A	76a,J
A	l1+12(FP),G
W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17994(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a4;K	D,D;AM	a3;a2:B	F,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A$9133944,J;A$6367,G;A$8829866,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a4
A	l0+8(FP),J
A$80,G;A$786691,M;W	H,H;A	H,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A	76a,J;B D,(j);A J,8a;O ·gcasmFwdFn17985(SB)
B	m+0(FP),G
I	40(G),$0;S	a4;W	D,D
A D,r0+24(FP)
f
a3:
A	l3+20(FP),G
A	G,G;B	32(F),H;A	72a,M;A	M,(H)(G*1);B	F,D;A	76a,J;B D,(j);A J,8a;O ·gcasmFwdFn17985(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:W	D,D
A D,r0+24(FP)
f
a5:A$1,D
A D,r0+24(FP)
f

TEXT ·Fn16639(SB),$96-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);K	M,M;Y	a0;W	F,F;R	a4;a0:K	G,G;S	a1;W	F,F;R	a3;a1:B	32(D),F;A	G,H;A(H)(F*1),H;K	H,H;AM	a2;W	F,F;R	a3;a2:C	4(G),H;A(F)(H*1),H;A(H)(F*1),F;a3:K	F,F;Y	ad;A	F,M;A$1,F;a4:
B	D,m+0(FP)
A	M,76a;A	F,72a;A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn19828(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	as;K	D,D;S	a5;A$-1,D;R	a6;a5:A	D,J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn18558(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	as;a6:
A	l0+8(FP),J
K	J,J;Y	a7;A	D,M;W	H,H;A	76a,N;B	G,D;A$393232,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn16383(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	as;B	32(F),G;R	a8;a7:W	J,J;A	D,M;A	76a,H;B	G,D;A$393232,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn16384(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	as;B	32(F),G;a8:K	D,D;Y	ac
A	l1+12(FP),H
K	H,H;S	a9;A$-1,M;R	aa;a9:A	H,M;A(G)(M*1),M;aa:A	72a,N;I	M,N;AO	ab;K	H,H;R	af;ab:A$1,D
A D,r0+24(FP)
f
ac:A$399,D
A D,r0+24(FP)
f
ad:A$786691,D
A D,r0+24(FP)
f
ae:K	H,H;af:A	N,80a;S	ag;W	G,G;R	aj;ag:K	N,N;AN	ah;W	G,G;R	aj;ah:A	H,M;A(G)(M*1),M;I	M,N;AM	ai;W	G,G;R	aj;ai:C	4(H),M;A(G)(M*1),M;C(M)(N*4),M;A	M,M;A(G)(M*1),G;aj:A	G,84a;B	F,D;A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn19828(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	as;K	D,D;S	ak
A	l0+8(FP),J
K	J,J;A$-1,D;R	al;ak:A	D,J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn18558(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	as
A	l0+8(FP),J
K	J,J;al:Y	am;A	D,M;W	H,H;A	84a,N;B	G,D;A$393233,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn16383(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	as;B	32(F),G;R	an;am:W	J,J;A	D,M;A	84a,H;B	G,D;A$393233,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn16384(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	as;B	32(F),G;an:K	D,D;Y	aq
A	l1+12(FP),H
K	H,H;S	ao;A$-1,M;R	ap;ao:A	H,M;A(G)(M*1),M;ap:A	80a,N;s	N;I	M,N;AM	ae;A$1,D;R	ar;aq:A$397,D;ar:
A D,r0+24(FP)
f
as:W	D,D
A D,r0+24(FP)
f

TEXT ·Fn16685(SB),$104-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	80(D),H;A	H,56a;C-16(H),N;A	N,80(D);C	1008(J),N;A(N)(F*1),M;K	M,M;S	a0;A$1,G;R	a1;a0:A	N,84a;C	44(J),N;A(N)(F*1),N;C	992(J),T;A(T)(F*1),G;C	1004(J),T;V(F)(T*1),G;V$-4,H;A	N,J;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17212(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a4;B	32(F),N;A	84a,T;A$0,(N)(T*1)
A	l0+8(FP),J
A	56a,H;B	N,F;A	D,G
B	m+0(FP),D
a1:C	2616(J),N;A(N)(F*1),T;K	T,T;Y	a3;A	T,T;A(F)(T*1),L;K	L,L;Y	a2;C	12(L),Q;A(F)(Q*1),Q;A	Q,(F)(T*1);K	L,L;a2:Y	a5;A	N,84a;R	a7;a3:A	G,60a;B D,(j);A J,8a;O ·gcasmFwdFn16713(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a4;A	56a,F;A	F,80(G);K	D,D;AU	CL;U	CL,D;A	60a,G;K	G,G;AU	CL;U	CL,G;k	G,D
A D,r0+16(FP)
f
a4:W	D,D
A D,r0+16(FP)
f
a5:A	G,64a;A(F)(N*1),J;B D,(j);A J,8a;O ·gcasmFwdFn16307(SB)
B	m+0(FP),D
I	40(D),$0;S	a4
A	l0+8(FP),J
A	64a,G;R	a3;a6:
A	l0+8(FP),J
A	56a,H;A	Q,G;a7:A	L,72a;A	G,68a;C	44(J),N;A(F)(N*1),J;C	8(L),N;A	N,80a;A(N)(F*1),N;A	N,T;B	T,88a;A(F)(T*1),G;V$4,N;A(N)(F*1),M;V$-4,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17212(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a4;A	D,76a;B	32(F),H;B	88a,N;A(N)(H*1),J;B	F,D;A$9128932,G;A$563,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;B	32(D),F;A	80a,H;A(H)(F*1),J;A$9128932,G;A$564,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A	72a,J;B D,(j);A J,8a;O ·gcasmFwdFn16305(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;B	32(D),F;A	84a,N;A(F)(N*1),T;A(T)(F*1),L;A	68a,Q;A	76a,X;k	X,Q;K	L,L;Y	a8;C	12(L),X;A(X)(F*1),X;A	X,(F)(T*1);K	L,L;a8:S	a6;A	Q,G;R	a5

TEXT ·Fn16783(SB),$72-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,T;v	N,H;B	32(D),N;I	H,$65536;AN	a0;O Hp28(SB);R	af;a0:C-32(T),H;A	H,80(D);K	M,M;S	a1;A$1,G;R	a9;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
C	60(J),H;A(H)(N*1),H;K	H,H;S	a4;I	G,$1024;Y	a2;A$1,G;R	a9;a2:C	2236(J),G;A(N)(G*1),G;K	G,G;Y	a3;A$1,G;R	a9;a3:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$9123030,J;A$1986,G;A$9142953,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a6
A	l0+8(FP),J
A$47,G;A$233,M;W	H,H;A	H,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;W	G,G;R	ac;a4:B	·_consts+1080(SB),H;V	J,H;A(H)(N*1),H;K	H,H;Y	ab;C	952(J),H;A(H)(N*1),H;K	H,H;Y	ab;C	168(J),H;A(H)(N*1),H;I	H,$9;S	ab;C	2236(J),H;A(N)(H*1),H;K	H,H;Y	ab;C	1856(J),H;A(H)(N*1),H;K	H,H;S	ab;B	·_consts+1088(SB),H;V	J,H;A(H)(N*1),H;K	H,H;Y	a5;C	32(J),M;B	·_consts+1096(SB),T;V	J,T;B	64(D),L;E	H,H;A(M)(N*1),M;A(T)(N*1),G;l	L,H;w	ae;B	56(D),N;AB$4,H;B(N)(H*1),T;B	8(N)(H*1),F;B	Ty3(SB),H;l	T,H;S	ad;B(F),H;A	M,J;n$-32;O	H;n$32
B	m+0(FP),H
I	40(H),$0;S	a6;B	32(H),F;K	D,D;Y	aa;B	H,D
A	l0+8(FP),J
B	F,N;a5:C	2232(J),F;A$2,(N)(F*1);A$97,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn16651(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:W	D,D
A D,r0+24(FP)
f
a7:K	D,D;Y	a8;B	F,D;A$1,G;R	a9;a8:B	F,D;W	G,G;a9:B	D,F;R	ac;aa:B	H,D
A	l0+8(FP),J
B	F,N;ab:C	2232(J),F;A$1,(N)(F*1);B	D,F;A$1,G;ac:V$32,80(F);A	G,D
A D,r0+24(FP)
f
ad:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ae:O	Tbnd(SB);af:R	af

TEXT ·Fn16849(SB),$88-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;C	8(G),H;A(H)(F*1),N;K	N,N;Y	a3;A	G,T;A(T)(F*1),L;A	L,Q;U(F)(Q*1),Q;AH	N;I	Q,N;S	a3;A$0,(F)(H*1);C(Q)(L*1),H;C	1(H),H;A	H,(F)(T*1);K	Q,Q;Y	a3;C	952(J),H;A(F)(H*1),H;K	H,H;Y	a0;A$1,D;R	a1;a0:A	L,64a;A	Q,76a;C	2152(J),H;A	H,72a;A(H)(F*1),J;A$8835380,G;A$487,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A	64a,J;s	J;B	32(D),F
A	l0+8(FP),N
V$2148,N;A	N,68a;B$0,(F)(N*1);A	76a,G;A$8835380,M;A$496,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn18843(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a4;B	32(F),G;A	72a,J;A	D,(G)(J*1);K	D,D;S	a2;B	F,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A$9123752,J;A$263,G;A$8543286,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a4
A	l0+8(FP),J
A$80,G;A$786691,M;W	H,H;A	H,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;S	a4;W	D,D;a1:
A D,r0+32(FP)
f
a2:A	68a,F;A	76a,J;A	J,(G)(F*1);A$1,D
A D,r0+32(FP)
f
a3:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A$9123752,J;A$255,G;A$8543286,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a4
A	l0+8(FP),J
A$50,G;A$110,M;W	H,H;A	H,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:W	D,D
A D,r0+32(FP)
f
a5:W	D,D
A D,r0+32(FP)
f

TEXT ·Fn16948(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AK	AL,(D);V$2708,J;B D,(j);A J,8a;O ·gcasmFwdFn16670(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a5;K	D,D;S	a4;B	32(G),F
A	l1+12(FP),H
C	8(H),M;A(M)(F*1),N;K	N,N;Y	a3;A	H,H;A(F)(H*1),T;A	T,L;C-1(N),Q;s	T;U(F)(L*1),L;A	Q,(F)(M*1);A	T,(F)(H*1);I	N,$1;S	a3;I	L,$2;AC	a2;I	L,$1;S	a0
A	l0+8(FP),J
C	2612(J),H;A$0,(F)(H*1);R	a1;a0:
A	l0+8(FP),J
a1:B	G,D;W	G,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn16653(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a5;K	D,D;AU	CL;U	CL,D
A D,r0+16(FP)
f
a2:B	G,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;A$9133899,J;A$723,G;A$8895634,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a5
A	l0+8(FP),J
A$47,G;A$122,M;W	H,H;A	H,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;S	a5;W	D,D
A D,r0+16(FP)
f
a3:B	G,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;A$9133899,J;A$713,G;A$8895634,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a5
A	l0+8(FP),J
A$50,G;A$122,M;W	H,H;A	H,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;S	a5;W	D,D
A D,r0+16(FP)
f
a4:B	G,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;A$9133899,J;A$707,G;A$8895634,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a5
A	l0+8(FP),J
A$10,G;A$182,M;W	H,H;A	H,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:W	D,D
A D,r0+16(FP)
f
a6:W	D,D
A D,r0+16(FP)
f

TEXT ·Fn17060(SB),$80-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);K	M,M;Y	a0;B	32(D),F;A	M,H;A(F)(H*1),F;K	F,F;S	a1;a0:B D,(j);O ·gcasmFwdFn17051(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	a8;K	D,D;Y	a7;A	D,F;B	G,D;a1:A	F,68a;A	F,J;W	G,G;A	G,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17053(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;A	68a,G;V$8,G;A	G,64a
A	l0+8(FP),J
A	l1+12(FP),M
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17089(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a8;B	32(F),G;A	68a,J;A	J,H;A	D,(G)(H*1);K	D,D;AM	a2;A$34,D;A$112,G;R	a3;a2:A	64a,H;A	H,H;A(H)(G*1),H;K	H,H;S	a5;A$38,D;A$524301,G;a3:A	G,56a;A	D,60a;B	F,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;A$9128311,J;A	60a,G;A$8811233,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;A$13,J;A	56a,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;S	a8
A	l2+16(FP),G
K	G,G;Y	a4;B	32(D),F;A	G,G;A(G)(F*1),G;K	G,G;Y	a4;W	J,J;R	a6;a4:A	68a,J;B D,(j);A J,8a;O ·gcasmFwdFn17052(SB)
B	m+0(FP),G
I	40(G),$0;S	a8;W	D,D
A D,r0+24(FP)
f
a5:
A	l2+16(FP),F
K	F,F;Y	a6;A	F,F;A(G)(F*1),H;K	H,H;S	a6;A	J,(G)(F*1);a6:A	J,D
A D,r0+24(FP)
f
a7:B	G,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;A$9128311,J;A$24,G;A$8811233,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;A$13,J;A$524301,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:W	D,D
A D,r0+24(FP)
f
a9:W	D,D
A D,r0+24(FP)
f

TEXT ·Fn17452(SB),$96-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;K	J,J;S	a0;W	N,N;R	a1;a0:C	44(J),N;A(N)(F*1),N;a1:C	52(G),T;A(T)(F*1),T;K	T,T;AM	a2;A$1,D;R	aa;a2:K	N,N;Y	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,64a;C	48(G),H;A	H,84a;A(H)(F*1),H;C	56(G),L;A	L,80a;V(F)(L*1),H;A	N,J;A	H,G;A	T,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17210(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),N
A	l0+8(FP),J
C	28(J),T;k$-16,(N)(T*1);C	44(J),L;A(L)(N*1),Q;C	32(Q),X;A(X)(N*1),X;C	32(J),Z;A	X,(N)(Z*1);V$28,Q;A(Q)(N*1),Q;k$15,Q;AQ	Q,(N)(T*1);K	D,D;AO	aa;A	T,76a;A	L,72a;A	Z,68a
A	l1+12(FP),M
C	52(M),Q;A	Q,56a;R	a5;a3:W	D,D
A D,r0+24(FP)
f
a4:
A	l0+8(FP),J
A	l1+12(FP),M
A	56a,Q;a5:A	Q,X;A(N)(X*1),d;v	D,d;A	d,(N)(X*1);K	d,d;AO	a6;A	80a,H;A(N)(H*1),T;V	D,T;A	T,(N)(H*1);A	84a,H;A(N)(H*1),H;C(T)(H*1),G;B	F,D;A	64a,J;A	d,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17210(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),N;A	76a,T;k$-16,(N)(T*1);A	72a,L;A(L)(N*1),Q;C	32(Q),X;A(X)(N*1),X;A	68a,Z;A	X,(N)(Z*1);V$28,Q;A(Q)(N*1),Q;k$15,Q;AQ	Q,(N)(T*1);K	D,D;AM	a4;R	aa;a6:
A	l2+16(FP),T
K	T,T;Y	a9;B	64(F),N;E	T,T;l	N,T;w	ac;B	56(F),N;AB$4,T;B(N)(T*1),L;B	8(N)(T*1),N;B	Ty7(SB),T;l	L,T;S	ab;A	D,60a;B(N),T;C	48(M),G;C	60(M),H;B	F,D;A	Q,M;B	N,F;n$-32;O	T;n$32
B	m+0(FP),N
I	40(N),$0;Y	a8;a7:W	D,D
A D,r0+24(FP)
f
a8:B	32(N),N;A	60a,D
A	l1+12(FP),M
a9:A	80a,G;A$0,(N)(G*1);A	M,G
A	l3+20(FP),F
A	F,(N)(G*1);aa:
A D,r0+24(FP)
f
ab:B	L,D;B	T,J;B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);AR	D,D

TEXT ·Fn17474(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);K	G,G;S	a0;W	G,G;R	a6;a0:
A	M,l2+16(FP)
A	G,J;A$9131723,G;A$926,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18840(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;K	D,D;Y	a2;B	32(F),H;A	D,N;U(N)(H*1),N;K	N,N;Y	a1;A	D,G;R	ac;a1:
A	l0+8(FP),J
A	l2+16(FP),M
A	D,G;B	F,D;R	a6;a2:W	D,D;W	G,G;W	J,J;R	a4;a3:
f
a4:A	J,64a;A	G,60a;A	D,J;A$9131723,G;A$947,M;B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;A	60a,J;A$9131723,G;A$948,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;A	64a,J;A$9131723,G;A$949,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;S	a3;a5:
f
a6:A	G,76a;K	M,M;S	a7;W	F,F;R	a8;a7:A	M,J;A$9131723,G;A$933,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18840(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;K	D,D;Y	aa;A	D,F
B	m+0(FP),D
a8:A	F,68a;A$8,J;A$9131723,G;A$938,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18826(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;K	D,D;S	a9;A	76a,D;A	68a,G;W	J,J;R	a4;a9:A	D,72a;B	32(F),H;C	4(D),M;A	68a,N;A	N,(H)(M*1);A	D,M;A	76a,N;A	N,(H)(M*1)
A	l0+8(FP),M
V$8,M;A(H)(M*1),J;A	D,G;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn19448(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a3;K	D,D;S	a5;A	76a,D;A	68a,G;A	72a,J;R	a4;aa:A	76a,D;W	G,G;W	J,J;R	a4;ab:A	L,D;ac:A	D,T;C	1(D),L;A	L,Q;y	R8B,N;C-65(N),X;A	N,Z;W$32,N;I	X,$26;Ag	N,Z;z	R13B,(H)(T*1);U(Q)(H*1),N;K	N,N;S	ab;B	F,D
A	l0+8(FP),J
A	l2+16(FP),M
R	a6

TEXT ·Fn17772(SB),$56-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),N;A	96(D),T;A	N,L;v	T,N;I	N,$65536;AN	a0;O Hp28(SB);R	a9;a0:
B	D,m+0(FP)
B	32(D),N;C-32(L),T;A	T,80(D);A	J,T;A(N)(T*1),T;C	104(T),L;A(L)(N*1),L;K	L,L;Y	a4;A	G,Q;A(Q)(N*1),Q;I	Q,T;S	a2;C	16(J),Q;A(Q)(N*1),Q;K	Q,Q;Y	a1;C	4(G),X;A(X)(N*1),X;I	X,Q;A$0,Z;t	X,Z;K	Z,Z;S	a2;A	M,X;A(N)(X*1),X;I	X,T;S	a2;C	4(M),T;A(T)(N*1),N;K	N,N;Y	a3;I	N,Q;Y	a3;R	a2;a1:A	M,Q;A(N)(Q*1),N;I	N,T;Y	a3;a2:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$9134136,J;A$1050,G;A$8691043,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$16,J;A$101,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;A$-1,D;R	a5;a3:B	64(D),N;E	L,T;l	N,T;w	a8;B	56(D),N;AB$4,T;B(N)(T*1),L;B	8(N)(T*1),F;B	Ty7(SB),N;l	L,N;S	a7;B(F),N;n$-24;O	N;n$24
B	m+0(FP),N
I	40(N),$0;S	a6;B	N,F;R	a5;a4:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$9134136,J;A$1046,G;A$8691043,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$16,J;A$786689,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;A$-1,D;a5:V$32,80(F)
A D,r0+24(FP)
f
a6:W	D,D
A D,r0+24(FP)
f
a7:B	L,D;B	N,J;B	Ty1(SB),G;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn18124(SB),$24-12
P
B m+0(FP),D
E l0+8(FP),J
AK	AL,(D);K	J,J;Y	a0;B	32(D),D;C	36(J),G;A$0,(D)(G*1);C	8(J),F;A(F)(D*1),F;K	F,F;Y	a0;C	16(J),H;A(H)(D*1),H;K	H,H;Y	a0
A	J,l0+8(FP)
A	G,12a;A	H,4a;C	12(J),M;A	M,8a;A(M)(D*1),N;A	N,0a;W	T,T;W	L,L;R	a2;a0:
f
a1:V$28,T;s	L;a2:B	·_consts+1104(SB),Q;V	T,Q;A(Q)(D*1),Q;K	Q,Q;A$0,X;t	F,X;K	X,X;S	a3;A$-1,d;R	ac;a3:C	12(F),X;A(X)(D*1),X;C	12(Q),Z;A(Z)(D*1),Z;K	X,X;A$1,d;A$-1,J;t	J,d;I	Z,X;S	ab;C	4(F),Z;A(Z)(D*1),Z;C	4(Q),G;A(G)(D*1),G;I	G,Z;AN	a4;A	12a,G;R	ab;a4:K	X,X;A$1,X;t	X,J;I	G,Z;AM	a9;K	Z,Z;AM	a5;A	12a,G
A	l0+8(FP),J
W	d,d;R	ac;a5:A	F,G;A(G)(D*1),G;A	Q,Q;A(Q)(D*1),Q;C(G)(Z*4),G;C-4(G),G;C(Q)(Z*4),Q;C-4(Q),Q;s	Z;R	a7;a6:V$-4,G;V$-4,Q;A	0a,N;A	M,Z;A	8a,M;a7:A	G,M;A(M)(D*1),M;A	Q,N;A(N)(D*1),N;I	N,M;AF	aa;AD	a8;C-1(Z),M;I	M,$2;AN	a6;A	12a,G
A	l0+8(FP),J
A	8a,M;A	0a,N;W	d,d;R	ac;a8:A	8a,M;A	0a,N;a9:A	12a,G;A	J,d;A$-1,J;R	ab;aa:A	12a,G;A$-1,J;A	8a,M;A	0a,N;ab:
A	l0+8(FP),J
ac:K	d,d;S	ax;B	·_consts+1112(SB),Q;V	T,Q;A(Q)(D*1),Q;K	Q,Q;A$0,X;t	H,X;K	X,X;S	ad;A$-1,d;R	am;ad:C	12(H),X;A(X)(D*1),X;C	12(Q),Z;A(Z)(D*1),Z;K	X,X;A$1,d;A$-1,J;t	J,d;I	Z,X;S	al;C	4(H),Z;A(Z)(D*1),Z;C	4(Q),G;A(G)(D*1),G;I	G,Z;AN	ae;A	12a,G;R	al;ae:K	X,X;A$1,X;t	X,J;I	G,Z;AM	aj;K	Z,Z;AM	af;A	12a,G
A	l0+8(FP),J
W	d,d;R	am;af:A	H,G;A(G)(D*1),G;A	Q,Q;A(Q)(D*1),Q;C(G)(Z*4),G;C-4(G),G;C(Q)(Z*4),Q;C-4(Q),Q;s	Z;R	ah;ag:V$-4,G;V$-4,Q;A	8a,M;A	H,Z;A	4a,H;ah:A	G,M;A(M)(D*1),M;A	Q,H;A(H)(D*1),H;I	H,M;AF	ak;AD	ai;C-1(Z),H;I	H,$2;AN	ag;A	12a,G
A	l0+8(FP),J
A	4a,H;A	8a,M;W	d,d;R	am;ai:A	4a,H;A	8a,M;aj:A	12a,G;A	J,d;A$-1,J;R	al;ak:A	12a,G;A$-1,J;A	4a,H;A	8a,M;al:
A	l0+8(FP),J
am:K	d,d;S	ax;K	N,N;Y	ay;B	·_consts+1120(SB),Q;V	T,Q;A(Q)(D*1),Q;K	Q,Q;A$0,X;t	N,X;K	X,X;S	an;A$-1,d;R	aw;an:C	12(N),X;A(X)(D*1),X;C	12(Q),Z;A(Z)(D*1),Z;K	X,X;A$1,d;A$-1,J;t	J,d;I	Z,X;S	av;C	4(N),Z;A(Z)(D*1),Z;C	4(Q),G;A(G)(D*1),G;I	G,Z;AN	ao;A	12a,G;R	av;ao:K	X,X;A$1,X;t	X,J;I	G,Z;AM	at;K	Z,Z;AM	ap;A	12a,G
A	l0+8(FP),J
W	d,d;R	aw;ap:A	N,G;A(G)(D*1),G;A	Q,Q;A(Q)(D*1),Q;C(G)(Z*4),G;C-4(G),G;C(Q)(Z*4),Q;C-4(Q),Q;s	Z;R	ar;aq:V$-4,G;V$-4,Q;A	0a,N;A	M,Z;A	8a,M;ar:A	G,M;A(M)(D*1),M;A	Q,N;A(N)(D*1),N;I	N,M;AF	au;AD	as;C-1(Z),M;I	M,$2;AN	aq;A	12a,G
A	l0+8(FP),J
A	8a,M;A	0a,N;W	d,d;R	aw;as:A	8a,M;A	0a,N;at:A	12a,G;A	J,d;A$-1,J;R	av;au:A	12a,G;A$-1,J;A	8a,M;A	0a,N;av:
A	l0+8(FP),J
aw:K	d,d;Y	b2;ax:I	T,$364;S	a1;R	b1;ay:C	24243360(T),F;az:K	F,F;Y	a0;K	N,N;S	b0;C	20(F),H;A(H)(D*1),H;A	H,(D)(M*1);b0:C	4(F),H;A(H)(D*1),H;A	H,(D)(G*1);C	12(F),G;A(G)(D*1),G;C	60(J),F;A	G,(D)(F*1);C	108(J),G;s(D)(G*1);R	a0;b1:W	F,F;R	az;b2:Ac$28,L,F;V$24243360,F;R	az

TEXT ·Fn1816(SB),$96-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;v	H,F;I	F,$65536;AN	a0;O Hp28(SB);R	aa;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,76a;B	32(D),F;C-16(N),H;A	H,80(D);A	J,H;A(F)(H*1),H;A(F)(H*1),J;A$8549002,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn15437(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a5;B	32(F),H;K	D,D;Y	a1;C	12(D),M;A(H)(M*1),M;K	M,M;S	a2;a1:A	76a,G;C-1(G),M;z$0,(H)(M*1);W	D,D;R	a3;a2:A	76a,G;AH	G;A	D,J;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn449(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a5;a3:A	D,64a;K	D,D;A$9844351,J;t	D,J;A	J,60a;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	D,72a;C	28(D),J;k$-8,J
B	m+0(FP),D
B D,(j);A J,8a;O ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a5;B	32(G),H;C	16(D),N;A	72a,M;A	M,(H)(N*1);C	8(D),N;B$0,(H)(N*1);A	D,N;B$94489280513,T;B	T,(H)(N*1);K	M,M;Y	a4;A	D,68a;B	H,80a;C	20(D),J;B	G,D;A	60a,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	68a,D
B	m+0(FP),G
B	80a,H;A	72a,M;a4:
A	l1+12(FP),N
C	8(N),T;A$262,(H)(T*1);A	N,N;A	D,(H)(N*1);C(D)(M*1),M;C	20(M),M;A	M,M;z$0,(H)(M*1);A	76a,M;C-1(M),N;U(H)(N*1),N;I	N,$1;S	a7;B	·_consts+72(SB),N;r	N,H;E(H),H;B	64(G),N;l	N,H;w	a9;B	56(G),N;AB$4,H;B(N)(H*1),D;B	8(N)(H*1),F;B	Ty0(SB),J;l	D,J;S	a8;B(F),H;B	G,D;A	64a,J;n$-32;O	H;n$32
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:W	D,D
A D,r0+16(FP)
f
a6:A	76a,M;a7:A	M,80(G);W	D,D
A D,r0+16(FP)
f
a8:B	Ty1(SB),G;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn1835(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-32(M),H;A	H,80(D);C-4(M),N;A	N,68a;A$0,(F)(N*1);C-8(M),N;A$5,(F)(N*1);C-12(M),N;A	N,64a;A$9370927,(F)(N*1);C	28(J),N;A(N)(F*1),J;C-20(M),N;C-8(M),T;A	T,(F)(N*1);C-24(M),N;C-12(M),T;A	T,(F)(N*1);C-28(M),N;C-16(M),T;A	T,(F)(N*1);A	H,N;C-4(M),T;A	T,(F)(N*1);A$8688894,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a2;I	D,$-1;Y	a3;B	32(F),G;A	64a,H;A(H)(G*1),J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn15124(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a2;K	D,D;Y	a1;A	D,J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn15129(SB)
B	m+0(FP),D
I	40(D),$0;S	a2;B	32(D),G;A	68a,F;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn15365(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a2;K	D,D;Y	a0;A	D,60a;B	32(G),F;A	64a,H;A(H)(F*1),J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a2;B	32(G),F;A	60a,M;C	60(M),H;A	D,(F)(H*1);B	·_consts+80(SB),H;A(H)(F*1),F;B	G,D
A	l1+12(FP),J
A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn1769(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a2;B	32(F),G;C	4(D),J;A	J,68a;A(J)(G*1),J;C	16(J),H;A$10420576,(G)(H*1);V$24,J;z$2,(G)(J*1);B	F,D;B D,(j);O ·gcasmFwdFn1795(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	a2;B	32(G),F;A	68a,J;A(J)(F*1),J;V$12,J;A	D,(F)(J*1);B	G,F;R	a3;a0:B	G,D;A$11,J;A$1,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;S	a2;R	a3;a1:B	G,D;A$2,J;A$8856320,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
f
a3:A	56a,D;A	D,80(F)
f

TEXT ·Fn18362(SB),$104-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;I	G,$9;Y	aa;I	G,$10;S	a9;C	12(J),N;A(N)(F*1),N;K	N,N;S	a0;W	D,D;R	ab;a0:
A	H,l3+20(FP)
C	8(J),T;A	T,92a;A(F)(T*1),L;A(F)(L*1),F;I	F,$1034;S	a1;A$32,G;R	a4;a1:I	F,$1035;S	a2;A$56,G;R	a4;a2:I	F,$1087;S	a3;A$32,G;R	a4;a3:A$57,G;a4:C	9(N),J;A$9128858,M;A$235,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn18843(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	ad;B	32(F),G
A	l3+20(FP),F
A	F,F;A	D,(G)(F*1);K	D,D;S	a5;W	D,D;R	ab;a5:A	92a,F;A(F)(G*1),F;A(F)(G*1),G;I	G,$1034;S	a6;A$32,D;R	ab;a6:I	G,$1035;Y	a8;I	G,$1087;S	a7;A$32,D;R	ab;a7:A$57,D;R	ab;a8:A$56,D
A D,r0+24(FP)
f
a9:A$-2,D;R	ab;aa:
A	J,l0+8(FP)
C	8(J),Q;A	Q,92a;A(F)(Q*1),Q;A(F)(Q*1),F;W	J,J;A	H,G;A	F,H;A	J,N;A	J,T;A	J,L;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;A L,32a;O ·gcasmFwdFn18349(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;S	ad;K	D,D;S	ac;W	D,D;ab:
A D,r0+24(FP)
f
ac:B	32(F),H;A	92a,N;A(N)(H*1),N;A(N)(H*1),G
A	l0+8(FP),J
A	D,M;B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18579(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	ae;ad:W	D,D
A D,r0+24(FP)
f
ae:A$1,D
A D,r0+24(FP)
f

TEXT ·Fn18366(SB),$56-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;K	G,G;S	a4;C	8(J),G;A(F)(G*1),G;A(F)(G*1),G;I	G,$1034;S	a0;A$32,D;R	a3;a0:I	G,$1035;S	a1;A	M,G;A$56,(F)(G*1);R	af;a1:I	G,$1087;S	a2;A$32,D;R	a3;a2:A$57,D;a3:A	M,G;A	D,(F)(G*1);R	af;a4:C	12(J),H;A(H)(F*1),H;K	H,H;S	a5;W	D,D;R	ag;a5:A	M,N;C	8(J),T;A(F)(T*1),T;A(F)(T*1),T;A(F)(N*1),L;I	T,$1034;S	a6;A$32,J;R	a9;a6:I	T,$1035;S	a7;A$56,J;R	a9;a7:I	T,$1087;S	a8;A$32,J;R	a9;a8:A$57,J;a9:I	J,L;w	aa;W	D,D;R	ag;aa:I	T,$1034;S	ab;A$32,J;R	ae;ab:I	T,$1035;S	ac;A$56,J;R	ae;ac:I	T,$1087;S	ad;A$32,J;R	ae;ad:A$57,J;ae:A	J,(F)(N*1);C	9(H),F;A	J,M;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);af:A$1,D;ag:
A D,r0+24(FP)
f

TEXT ·Fn18400(SB),$56-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),N;A	96(D),T;A	N,L;v	T,N;B	32(D),T;I	N,$65536;AN	a0;O Hp28(SB);R	ab;a0:
B	D,m+0(FP)
C-32(L),N;A	N,80(D);K	M,M;A$0,H;t	J,H;K	H,H;Y	a4;C	1(J),N;U(T)(N*1),N;AE$3,N;AC	a3;C	24(J),N;A(N)(T*1),N;K	N,N;Y	a2;C	20(J),L;A(L)(T*1),L;V$32,L;A(L)(T*1),L;K	G,G;S	a1;B	64(D),T;E	L,L;l	T,L;w	aa;B	56(D),T;AB$4,L;B(L)(T*1),Q;B	8(L)(T*1),F;B	Ty7(SB),J;l	Q,J;S	a9;B(F),T;A	N,J;W	G,G;A	G,H;n$-24;O	T;n$24
B	m+0(FP),N
I	40(N),$0;S	a6;R	a5;a1:A	M,Q;B	64(D),X;E	L,L;A(Q)(T*1),H;l	X,L;w	a8;B	56(D),T;AB$4,L;B(L)(T*1),Q;B	8(L)(T*1),F;B	Ty7(SB),J;l	Q,J;S	a7;B(F),T;A	N,J;n$-24;O	T;n$24
B	m+0(FP),N
I	40(N),$0;S	a6;R	a5;a2:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$9132003,J;A$465,G;A$8877749,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$6,J;A$150,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;B	F,N;A$-2,D;R	a5;a3:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$9132003,J;A$460,G;A$8877749,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$6,J;A$151,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;B	F,N;A$-1,D;R	a5;a4:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$9132003,J;A$455,G;A$8877749,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$6,J;A$786690,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;B	F,N;A$-1,D;a5:V$32,80(N)
A D,r0+24(FP)
f
a6:W	D,D
A D,r0+24(FP)
f
a7:B	Q,D;B	Ty1(SB),G;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	Q,D;B	Ty1(SB),G;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn18519(SB),$120-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),G;C	24(M),F;A	F,108a;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn18493(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a9;B	32(G),F;A	108a,H;A$0,(F)(H*1);K	D,D;S	a0;B	G,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;A$9131175,J;A$1675,G;A$9116409,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;A$6,J;A$224,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a9;W	D,D
A D,r0+24(FP)
f
a0:A	D,92a;C	44(D),H;A(H)(F*1),J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn17281(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a9;K	D,D;Y	ab;B	32(G),F;A	92a,H;C	12(H),M;V$8,H
A	l2+16(FP),N
C	32(N),T;A(T)(F*1),L;V$4,L;A(F)(L*1),L;A(M)(F*1),M;A(H)(F*1),F;I	L,$2;Y	a1;W	F,F;R	a8;a1:A	D,96a;A	M,80a;A	F,76a;A	T,104a;A	D,J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn17288(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a9;A	D,84a;B	G,D;A	96a,J;B D,(j);A J,8a;O ·gcasmFwdFn17288(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a9;K	D,D;S	a2;A	96a,D;W	F,F;R	a8;a2:A	D,88a;A	76a,J;A	84a,M;A	D,H;A	96a,N;B	G,D;A	80a,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn17776(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a9;K	D,D;S	a3;A	96a,D;B	F,G;W	F,F;R	a8;a3:B	32(F),H;A	104a,N;A(H)(N*1),N;A(N)(H*1),N;A	N,T;U(T)(H*1),T;I	T,$113;Y	a4;A	96a,D;B	F,G;W	F,F;R	a8;a4:s	N;U(N)(H*1),N;I	N,$120;Y	a6;I	N,$121;Y	a5;A	96a,D;B	F,G;W	F,F;R	a8;a5:A	88a,D;R	a7;a6:A	84a,D;a7:A	108a,N;A	D,(H)(N*1);B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),M
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18495(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a9;B	F,G;A	D,F;A	96a,D;a8:A	F,100a;A	D,J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:W	D,D
A D,r0+24(FP)
f
aa:A	100a,D;R	ac;ab:W	D,D;ac:
A D,r0+24(FP)
f

TEXT ·Fn18610(SB),$80-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AK	AL,(D);K	J,J;Y	a8
A	J,l0+8(FP)
A	G,l1+12(FP)
B D,(j);A J,8a;O ·gcasmFwdFn18624(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),F
A	l0+8(FP),H
A	H,M;B	M,64a
A	l1+12(FP),N
A	N,(F)(M*1);C	16(H),T;A(T)(F*1),J;K	J,J;S	a0;A$150,G;A$64,F;A$-2,J;R	a7;a0:C	56(J),T;A(F)(T*1),T;K	T,T;S	a1;A$150,G;A$64,F;A$-2,J;R	a7;a1:I	N,$2;Y	a3;I	N,$4;Y	a2;C	20(H),G;A(G)(F*1),G;R	a5;a2:A$3,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18440(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a9;B	32(F),G;R	a4;a3:A$132,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18440(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a9;B	32(F),G;a4:
A	l0+8(FP),J
C	20(J),H;A	D,(G)(H*1);A	J,H;B	64a,M;A	D,G;B	F,D;a5:K	G,G;Y	a6;A$1,D;R	ab;a6:A$134,G;A$51,F;W	J,J;a7:A	J,60a;A	G,56a;A	F,52a;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;A$9126013,J;A	52a,G;A$8499187,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;A$6,J;A	56a,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;S	a9
A	l0+8(FP),J
B D,(j);A J,8a;O ·gcasmFwdFn18624(SB)
B	m+0(FP),G
I	40(G),$0;S	a9;B	32(G),G;B	64a,F;A$0,(G)(F*1);A	60a,D
A D,r0+16(FP)
f
a8:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;A$9126013,J;A$64,G;A$8499187,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;A$6,J;A$150,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:W	D,D
A D,r0+16(FP)
f
aa:A$-2,D;ab:
A D,r0+16(FP)
f

TEXT ·Fn18820(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;v	H,F;I	F,$65536;AN	a0;O Hp28(SB);R	ai;a0:C-32(M),F;A	F,80(D);K	G,G;Y	a7
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A$28161988,J;A$11641,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn19032(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;K	D,D;Y	a5;B	32(F),H;B	·_consts+1128(SB),M;A(M)(H*1),M;K	M,M;Y	a4;B	·_consts+1136(SB),M;A(M)(H*1),M;K	M,M;Y	a3;V$4,M;A(H)(M*1),M;A(M)(H*1),M;I	M,$1;S	a2
A	l1+12(FP),M
A	M,M;A(M)(H*1),N;K	N,N;Y	a1;B	M,64a
A	l0+8(FP),T
W	D,D;R	a9;a1:B	F,D;R	a7;a2:B	F,D;R	a7;a3:B	F,D;R	a7;a4:B	F,D;R	a7;a5:B	F,D;R	a7;a6:
f
a7:V$32,80(D)
f
a8:A	N,D;A	L,N;a9:A	D,52a;R	ab;aa:B	32(D),L;A	52a,D
B	m+0(FP),F
B	64a,M
A	l0+8(FP),T
A	H,N;B	L,H;ab:C	4(N),L;A(L)(H*1),J;K	T,T;Y	ac;I	T,J;S	af;ac:C	8(N),L;r	L,H;E(H),H;B	64(F),L;l	L,H;w	ah;B	56(F),L;AB$4,H;B(L)(H*1),Q;B	8(L)(H*1),H;B	Ty0(SB),L;l	Q,L;S	ag;A	N,60a;B(H),G;B	F,D;B	H,F;n$-24;O	G;n$24
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),F;A	60a,J;C	12(J),H;A(H)(F*1),H;A	H,56a;A	52a,N;K	N,N;S	ad;B	64a,T;A	H,(F)(T*1);R	ae;ad:C	12(N),T;A	H,(F)(T*1);ae:A$9132944,G;A$383,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A	56a,H;K	H,H;S	aa;R	a7;af:C	12(N),L;A(H)(L*1),L;K	L,L;S	a8;B	F,D;R	a7;ag:B	Q,D;B	L,J;B	Ty1(SB),G;O	Tsig(SB);ah:O	Tbnd(SB);ai:R	ai

TEXT ·Fn18885(SB),$72-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AK	AL,(D);K	J,J;Y	a3;K	G,G;Y	a3;K	M,M;Y	a3
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
K	H,H;S	a0;A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	D,H
B	m+0(FP),D
a0:A	H,56a;A$40,J;A$9132556,G;A$55,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a4;K	D,D;Y	a2;A	D,60a;B	32(F),H;C	12(D),M;A	56a,N;A	N,(H)(M*1);C	4(D),M;A$4,(H)(M*1);A	D,M
A	l1+12(FP),T
A	T,(H)(M*1);C	8(N),M;u$3,M;C	8(D),N;A$0,(H)(N*1);C	16(D),N;A	M,(H)(N*1)
A	l0+8(FP),N
A	N,T;V	M,(H)(T*1);C	8(N),M;A(H)(M*1),J;A	D,G;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn19448(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a4;K	D,D;AM	a1;B	F,D;A	60a,J;A$9132556,G;A$68,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;S	a4;W	D,D
A D,r0+24(FP)
f
a1:B	32(F),G;A	60a,F;V$24,F
A	l2+16(FP),J
A	J,(G)(F*1);A$1,D
A D,r0+24(FP)
f
a2:W	D,D
A D,r0+24(FP)
f
a3:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A$9132556,J;A$329,G;A$8847554,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A$15,J;A$786690,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:W	D,D
A D,r0+24(FP)
f
a5:W	D,D
A D,r0+24(FP)
f

TEXT ·Fn18969(SB),$88-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);A$8,J;A$9131519,G;A$814,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;K	D,D;S	a0;W	D,D;R	a9;a0:A	D,60a;B	F,D
A	l1+12(FP),J
A$9131519,G;A$815,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18840(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),H;A	60a,N;A	N,T;A	D,(H)(T*1);K	D,D;Y	a6;B	T,72a;B	F,D
A	l2+16(FP),J
A$9131519,G;A$816,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18840(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),H;A	60a,G;C	4(G),N;A	D,(H)(N*1);K	D,D;S	a1;B	72a,T;R	a6;a1:
A	l0+8(FP),M
A	M,M;A(M)(H*1),H;K	H,H;S	a3;B	M,64a;B	F,D;B D,(j);O ·gcasmFwdFn19435(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	a7;B	32(G),F;K	D,D;Y	a2;C	24(D),H;A$11657,(F)(H*1);K	D,D;a2:B	64a,H;A	D,(F)(H*1);Y	a5;A	60a,G
B	m+0(FP),F
A	D,H;a3:B	F,D;A	H,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn19448(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;K	D,D;AO	a4;A$1,D;R	a9;a4:B	F,G;a5:B	G,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A$9131519,J;A$822,G;A$9076497,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A$15,J;A$524303,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),H;B	D,F;B	72a,T;a6:A(H)(T*1),J;B	F,D;A$9131519,G;A$830,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;A	60a,H;V$4,H;A(H)(F*1),J;A$9131519,G;A$831,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A	60a,J;A$9131519,G;A$832,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:W	D,D
A D,r0+24(FP)
f
a8:W	D,D;a9:
A D,r0+24(FP)
f

TEXT ·Fn19015(SB),$72-12
P
B m+0(FP),D
E l0+8(FP),J
A	80(D),F;C-128(F),H;B	32(D),M;A	H,80(D);K	J,J;Y	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,48a;C-64(F),N;A$0,(M)(N*1);C	20(J),N;A(N)(M*1),N;A	H,H;A	N,(M)(H*1);W	G,G;W	H,H;R	a2;a0:A	F,80(D)
f
a1:B	T,H;a2:C(F)(G*4),N;C-64(N),N;A	N,N;A(N)(M*1),T;I	T,$16;AW	a3;AH	G;Aj$4,H;B	H,T;R	a7;a3:C(F)(G*4),L;C-128(L),L;A	L,L;A(L)(M*1),L;C	1(T),Q;A	Q,(M)(N*1);K	L,L;S	a4;B	H,T;R	a7;a4:C(L)(T*4),N;A	N,N;A(N)(M*1),N;K	N,N;S	a5;B	H,T;R	a7;a5:ANDQ$-16,H;A	J,L;A(L)(M*1),L;AH	L;E	T,T;ORQ	H,T;I	G,L;AN	a6;C(F)(G*4),L;C-124(L),L;A	L,L;A	N,(M)(L*1);C(F)(G*4),N;C-60(N),N;A	N,N;A$0,(M)(N*1);s	G;AB$4,T;R	a7;a6:A	G,52a;B	T,56a;B	T,J;A	N,G;B D,(j);B J,8a;A G,16a;O ·gcasmFwdFn19231(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;B	32(D),M;A	48a,F
A	l0+8(FP),J
A	52a,G;B	56a,T;a7:K	G,G;AN	a1;R	a0;a8:
f

TEXT ·Fn19103(SB),$80-44
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
E l6+32(FP),L
AK	AL,(D);K	J,J;Y	a0
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	T,l5+28(FP)
A	L,l6+32(FP)
B	32(D),F;C	16(J),Q;A	Q,68a;A(Q)(F*1),X;A	X,60a;A$-2,J;R	a3;a0:W	D,D;a1:
A D,r0+40(FP)
f
a2:B	F,D
A	l1+12(FP),G
A	l2+16(FP),M
A	l5+28(FP),T
A	l6+32(FP),L
A	68a,Q;A	60a,X;B	H,F;A	N,J
A	l3+20(FP),H
A	l4+24(FP),N
a3:K	X,X;S	a4;A$-1,Z;R	a5;a4:A	X,Z;A(F)(Z*1),Z;a5:C	2(J),d;I	Z,d;AO	as;A	J,56a;A	d,52a;K	X,X;S	a6;W	Z,Z;R	a9;a6:K	d,d;AN	a7;W	Z,Z;R	a9;a7:A	X,Z;A(F)(Z*1),Z;I	Z,d;AM	a8;W	Z,Z;R	a9;a8:C	4(X),Z;A(F)(Z*1),Z;C(Z)(J*4),Z;C	8(Z),Z;A	Z,Z;A(F)(Z*1),Z;a9:A	Z,H;A(F)(H*1),H;A	H,48a;A	G,M;A(F)(M*1),J;A	H,H;A(F)(H*1),G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn19073(SB);E 16a,D;K	D,D;Y	aa
B	m+0(FP),F
B	32(F),H;R	ad;aa:
A	l1+12(FP),J
V$8,J;A	48a,G;V$8,G
B	m+0(FP),D
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn17056(SB);E 16a,D;K	D,D;Y	ab
B	m+0(FP),F
B	32(F),H;R	ad;ab:
A	l1+12(FP),J
V$24,J;A	48a,G;V$24,G
B	m+0(FP),D
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn17056(SB);E 16a,D;K	D,D;Y	ac
B	m+0(FP),F
B	32(F),H;R	ad;ac:
A	l1+12(FP),J
V$40,J;A	48a,G;V$40,G
B	m+0(FP),D
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn16995(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;ad:A	56a,M;C	1(M),N;K	D,D;S	a2;I	N,$-1;AN	ae;W	D,D;R	a1;ae:A	68a,G;A(H)(G*1),G;K	G,G;S	af;W	G,G;R	ai;af:A	52a,N;K	N,N;AN	ag;W	G,G;R	ai;ag:A	G,T;A(H)(T*1),T;I	T,N;AM	ah;W	G,G;R	ai;ah:V$4,G;A(H)(G*1),G;C(G)(M*4),G;C	8(G),G;A	G,G;A(H)(G*1),G;ai:K	G,G;S	aj;A$-1,N;R	ap;aj:C	4(G),M;A(H)(M*1),M;A	M,N;A(H)(N*1),N;I	N,$1;S	an;V$4,M;A(H)(M*1),M
A	l4+24(FP),T
K	T,T;Y	ak;A	M,L;A(H)(L*1),L;A	T,T;A	L,(H)(T*1);ak:
A	l3+20(FP),T
K	T,T;Y	an;V$4,M;A(H)(M*1),J;K	J,J;S	al;A$-1,D;R	am;al:A	G,64a;A	N,44a;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn17006(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	ar;B	32(G),H;A	64a,G;A	44a,N
A	l3+20(FP),T
am:A	T,F;A	D,(H)(F*1);an:
A	l5+28(FP),F
K	F,F;Y	ao;C	8(G),J;A(H)(J*1),J;A	F,F;A	J,(H)(F*1);ao:
A	l6+32(FP),F
K	F,F;Y	ap;V$12,G;A(H)(G*1),G;A	F,F;A	G,(H)(F*1);ap:
A	l2+16(FP),G
K	G,G;S	aq;A$1,D;R	a1;aq:A	G,G;A	N,(H)(G*1);A$1,D;R	a1;ar:W	D,D
A D,r0+40(FP)
f
as:W	D,D;R	a1

TEXT ·Fn19296(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	80(D),H;A	H,52a;C-32(H),M;A	M,80(D);C	32(J),N;A(N)(F*1),N;C	28(J),T;A(T)(F*1),T;A	N,L;v	T,N;C	20(J),T;A	T,76a;A(T)(F*1),Q;C	4(J),X;A	X,72a;A(X)(F*1),Z;v	Z,Q;I	L,N;A$0,G;Ar	N,G;C	7(G),N;u$3,N;I	N,Q;w	a0;A	M,64a;A	G,60a;A	N,68a;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a1;A$9127656,J;A$249,G;A$9074379,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a1;B	32(D),F;A	76a,N;A(N)(F*1),N;A	72a,T;A(T)(F*1),T;A	52a,L;C-16(L),Q;A	Q,Q;A	T,(F)(Q*1);C-20(L),T;A	N,(F)(T*1);C-24(L),N;A	68a,T;A	T,(F)(N*1);C-28(L),N;A	60a,T;A	T,(F)(N*1);A	64a,H;A	H,N;A$1,(F)(N*1);A$36,J;A$125,G;A$8439030,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a1;W	D,D;R	a4;a0:C	16(J),H;A(H)(F*1),F;A	F,H;v	Z,F;I	N,F;Ak	N,F;I	H,Z;Ak	F,N;A	N,56a;A	N,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn19297(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a2;a1:W	D,D
A D,r0+16(FP)
f
a2:K	D,D;Y	a3;A	56a,D;R	a4;a3:B	32(F),G;A	76a,J;A$0,(G)(J*1);A	72a,J;A$0,(G)(J*1);W	D,D;a4:A	52a,G;A	G,80(F)
A D,r0+16(FP)
f

TEXT ·Fn19793(SB),$16-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AK	AL,(D);I	H,G;S	a0;B	32(D),F;K	G,G;Y	a6;C(G)(J*1),H;C(M)(G*1),N;A$-1,D;R	a3;a0:W	D,D;a1:
A D,r0+32(FP)
f
a2:AH	D;a3:C(D)(H*1),T;A	T,T;U(T)(F*1),T;I	T,$64;Y	a4;C(D)(N*1),T;A	T,T;U(T)(F*1),T;I	T,$64;Y	a4;C(D)(G*1),T;K	T,T;S	a2;R	a6;a4:K	D,D;Y	a5;A	D,T;R	ad;a5:C(D)(G*1),H;K	H,H;S	a7;a6:A	G,H;a7:K	H,H;S	aa;W	D,D;a8:K	D,D;AT	CL;U	CL,D;R	a1;a9:AH	H;s	J;s	M;aa:A	J,G;U(G)(F*1),G;A	M,N;U(N)(F*1),N;I	N,G;S	ab;I	H,$1;S	a9;W	D,D;R	a8;ab:v	N,G;A	G,D;R	a8;ac:s	D;ad:C(D)(H*1),L;A	L,L;U(L)(F*1),L;K	L,L;Y	ah;C(D)(N*1),Q;A	Q,Q;U(Q)(F*1),Q;I	Q,L;Y	ae;A	L,4a;C-65(Q),X;U	R12B,X;C-65(L),Z;U	R13B,Z;A	Q,d;AQ$32,Q;AQ$32,L;I	X,$26;Ag	Q,d;U	R15B,Q;I	Z,$26;A	4a,X;Ag	L,X;I	Q,X;S	af;ae:I	D,$-1;S	ac;R	ag;af:W	D,D;R	a1;ag:A	T,D;R	a5;ah:W	D,D;R	a1

TEXT ·Fn19890(SB),$80-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);A	J,F;AQ	G,J;K	J,J;Y	ac
B	D,m+0(FP)
A	F,68a
A	M,l2+16(FP)
K	G,G;S	a0;W	G,G;R	a1;a0:A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn19072(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a9;K	D,D;Y	ab;A	D,G
B	m+0(FP),D
a1:A	G,60a;A$16,J;A$9134375,G;A$52,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a9;K	D,D;S	a2;B	F,D;A	60a,J;B D,(j);A J,8a;O ·gcasmFwdFn17014(SB)
B	m+0(FP),G
I	40(G),$0;S	a9;W	D,D
A D,r0+24(FP)
f
a2:A	D,64a;B	F,D;B D,(j);O ·gcasmFwdFn19435(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	a9;B	32(G),F;K	D,D;Y	a3;C	24(D),H;A$12235,(F)(H*1);a3:A	64a,J;C	12(J),H;A	D,(F)(H*1);K	D,D;Y	a8
A	l2+16(FP),G
K	G,G;Y	a4;A	J,G;A$16,(F)(G*1);a4:A	60a,G;K	G,G;S	a5;A	68a,G;A	G,H;A(F)(H*1),M;C	4(J),N;A	M,(F)(N*1);A$0,(F)(H*1);R	a6;a5:C	4(J),H;A	G,(F)(H*1);A	68a,G;K	G,G;Y	a7;a6:V$4,G;A(G)(F*1),H;C	8(J),M;A	H,(F)(M*1);A$0,(F)(G*1);a7:A	J,D
A D,r0+24(FP)
f
a8:B	G,D;A$9134375,G;A$59,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;A	60a,J;B D,(j);A J,8a;O ·gcasmFwdFn17014(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;A$9134375,J;A$61,G;A$8436488,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;A$34,J;A$524303,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:W	D,D
A D,r0+24(FP)
f
aa:W	D,D
A D,r0+24(FP)
f
ab:W	D,D
A D,r0+24(FP)
f
ac:W	D,D
A D,r0+24(FP)
f

TEXT ·Fn20185(SB),$64-44
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
E l6+32(FP),L
A	80(D),Q;A	96(D),X;A	Q,Z;v	X,Q;I	Q,$65536;AN	a0;O Hp28(SB);R	ab;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	T,l5+28(FP)
B	32(D),Q;C-32(Z),X;A	X,80(D);C	408(J),X;U(Q)(X*1),Z;k$254,Z;AQ	L,Z;z	R13B,(Q)(X*1);K	G,G;Y	a1;C	24(J),L;A(Q)(L*1),L;I	L,M;S	a6;K	M,M;Y	a1
A	H,l3+20(FP)
A	N,l4+24(FP)
B	Q,48a;V$28,J;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),N
A	l5+28(FP),T
B	48a,Q;a1:K	H,H;Y	a3;I	N,$12;S	a2;C	8(H),M;A(Q)(M*1),M;C	148(J),N;A	M,(Q)(N*1);A	H,H;B(Q)(H*1),H;C	140(J),M;B	H,(Q)(M*1);R	a3;a2:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;A$9120663,J;A$112,G;A$8498903,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;A$57,J;A$109,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a8;W	D,D;R	a7;a3:C	4(J),H;A(Q)(H*1),H;r	Q,H;E(H),H;B	64(D),M;l	M,H;w	aa;B	56(D),M;AB$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty6(SB),H;l	N,H;S	a9;B(F),G;n$-24;O	G;n$24
B	m+0(FP),G
I	40(G),$0;S	a8;K	D,D;S	a4;W	D,D;R	a5;a4:B	G,D
A	l0+8(FP),J
A	l5+28(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn20192(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a8;B	F,G;a5:B	G,F;R	a7;a6:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;A$9120663,J;A$105,G;A$8498903,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;A$57,J;A$105,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a8;W	D,D;a7:V$32,80(F)
A D,r0+40(FP)
f
a8:W	D,D
A D,r0+40(FP)
f
a9:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn20553(SB),$80-44
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
E l6+32(FP),L
A	80(D),Q;A	96(D),X;A	Q,Z;v	X,Q;I	Q,$65536;AN	a0;O Hp28(SB);R	ad;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	T,l5+28(FP)
B	32(D),Q;C-32(Z),X;A	X,80(D);A	J,X;U(Q)(X*1),Z;k$-2,Z;AQ	L,Z;z	R13B,(Q)(X*1);K	H,H;Y	a3;C	4(J),L;A(Q)(L*1),L;V$-15,L;Aw	L;I	N,L;S	a2;K	N,N;Y	a1
A	G,l1+12(FP)
A	M,l2+16(FP)
B	Q,64a;B	X,56a;A	Z,52a;V$24,J;A	H,G;A	N,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	l5+28(FP),T
B	64a,Q;B	56a,X;A	52a,Z;a1:AQ$4,Z;z	R13B,(Q)(X*1);R	a3;a2:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A$9126856,J;A$236,G;A$8499245,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A$57,J;A$109,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;W	D,D;R	aa;a3:K	G,G;Y	a6;C	12(J),H;A(Q)(H*1),H;I	H,M;S	a5;C	108(J),H;A(Q)(H*1),H;r	Q,H;E(H),H;B	64(D),N;l	N,H;w	ac;B	56(D),N;AB$4,H;B(N)(H*1),L;B	8(N)(H*1),F;B	Ty4(SB),H;l	L,H;S	ab;B(F),H;n$-24;O	H;n$24
B	m+0(FP),H
I	40(H),$0;S	a7;K	D,D;S	a4;W	D,D;R	a9;a4:B	H,D
A	l0+8(FP),J
A	l5+28(FP),T
R	a6;a5:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A$9126856,J;A$244,G;A$8499245,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A$57,J;A$105,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;W	D,D;R	aa;a6:A	T,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn20549(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:W	D,D
A D,r0+40(FP)
f
a8:B	F,H;a9:B	H,F;aa:V$32,80(F)
A D,r0+40(FP)
f
ab:B	L,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);ad:R	ad

TEXT ·Fn207(SB),$72-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	20(G),H;A(H)(F*1),H;K	H,H;Y	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C	16(G),N;A(N)(F*1),N;W	M,M;R	a2;a0:
f
a1:AH	H;A	T,N;a2:C	8(G),T;U(T)(F*1),T;AE$2,T;AC	a3;C	16(N),T;R	a4;a3:C	24(N),L;A(L)(F*1),M;C	32(N),T;a4:K	M,M;Y	a8;C	8(N),L;U(L)(F*1),L;K	L,L;Y	a8;I	L,$10;Y	a8;A	T,60a;A	H,52a;C	16(M),L;A(F)(L*1),L;I	L,$4;S	a5;C	20(M),L;A(F)(L*1),L;I	L,$1702125924;Y	a8;R	a7;a5:I	L,$8;S	a6;C	20(M),L;B(F)(L*1),L;B$7308901816747256180,Q;l	L,Q;Y	a8;R	a7;a6:I	L,$13;S	a7;C	20(M),L;B(F)(L*1),L;C	25(M),Q;A	Q,Q;B(F)(Q*1),Q;B$7308901816747256180,X;XORQ	X,L;B$7309475735945965167,Z;XORQ	Z,Q;ORQ	Q,L;Aa	L,L;Y	a8;a7:A	M,56a;A	J,H;A(F)(H*1),J;A	M,G;A	N,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn208(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,H;A	56a,M;A	60a,T;a8:I	H,$1;S	a1;R	a0;a9:
f

TEXT ·Fn20892(SB),$128-44
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
E l6+32(FP),L
B	32(D),F;A	80(D),Q;A	Q,72a;C-16(Q),X;A	X,80(D);A	J,X;A(X)(F*1),X;C	144(X),Z;A(Z)(F*1),Z;V$12,Z;A(Z)(F*1),Z;K	H,H;S	a0;A	L,J;A	Z,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18872(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a7;R	a8;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	T,l5+28(FP)
A	Z,80a;C	148(X),H;A(H)(F*1),H;V$28,H;r	F,H;C	152(X),N;A(N)(F*1),N;V$20,N;r	N,F;C-4(Q),M;E(H),H;B	H,112a;E(F),F;B	F,104a;A	L,J;A	Z,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18855(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a8;K	D,D;Y	a6;B	64(F),H;B	112a,M;l	H,M;w	ag;B	56(F),H;AB$4,M;B(M)(H*1),D;B	8(M)(H*1),H;B	Ty5(SB),J;l	D,J;S	af;B	M,96a;B(H),M;B	F,D
A	l5+28(FP),J
A	l2+16(FP),G
B	H,F;n$-32;O	M;n$32
B	m+0(FP),D
I	40(D),$0;S	a8;B	32(D),Q;A	72a,X;C-4(X),Z;B	64(D),d;A(Z)(Q*1),T;B	104a,Q;l	d,Q;w	ae;B	56(D),d;AB$4,Q;B(Q)(d*1),F;B	8(Q)(d*1),d;B	Ty8(SB),J;l	F,J;S	ad;A	Z,84a;B	Q,88a;B(d),Q
A	l0+8(FP),J
A	l4+24(FP),G
A	l5+28(FP),M
A	l1+12(FP),H
A	80a,N;A	N,L;B	d,F;n$-32;O	Q;n$32
B	m+0(FP),Q
I	40(Q),$0;S	a8;K	D,D;S	a1;B	Q,F;R	a6;a1:
A	l3+20(FP),H
I	H,$1;S	a2;B	Q,F;A$1,D;R	a7;a2:
A	l2+16(FP),M
C	1(M),N;R	a4;a3:A	H,N
A	l3+20(FP),H
a4:B	64(Q),T;B	112a,L;l	T,L;w	ac;B	56(Q),T;B	96a,X;B(X)(T*1),D;B	8(X)(T*1),F;B	Ty5(SB),J;l	D,J;S	ab;A	N,76a;B(F),H;B	Q,D
A	l5+28(FP),J
A	N,G;n$-32;O	H;n$32
B	m+0(FP),D
I	40(D),$0;S	a8;B	32(D),Q;B	64(D),X;A	84a,Z;A(Z)(Q*1),T;B	104a,Q;l	X,Q;w	aa;B	56(D),X;B	88a,d;B(d)(X*1),G;B	8(d)(X*1),F;B	Ty8(SB),J;l	G,J;S	a9;B(F),Q
A	l0+8(FP),J
A	l4+24(FP),G
A	l5+28(FP),M
A	T,H;A	80a,N;A	N,L;n$-32;O	Q;n$32
B	m+0(FP),Q
I	40(Q),$0;S	a8;K	D,D;Y	a5;A	76a,H;s	H
A	l2+16(FP),M
A	l3+20(FP),N
C(N)(M*1),T;I	H,T;AF	a3;B	Q,F;A$1,D;R	a7;a5:B	Q,F;a6:W	D,D;a7:A	72a,G;A	G,80(F)
A D,r0+40(FP)
f
a8:W	D,D
A D,r0+40(FP)
f
a9:B	G,D;B	Ty1(SB),G;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);ad:B	F,D;B	Ty1(SB),G;O	Tsig(SB);ae:O	Tbnd(SB);af:B	Ty1(SB),G;O	Tsig(SB);ag:O	Tbnd(SB);AR	D,D

TEXT ·Fn2090(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(F)(H*1),H;K	H,H;Y	a0;B D,(j);O ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;S	a4
f
a0:
A	G,l1+12(FP)
C	16(J),G;A	G,60a;A(G)(F*1),J;V$-8,J;B D,(j);A J,8a;O ·gcasmFwdFn1922(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;B	32(D),F;A	60a,H;A(H)(F*1),H;V$-8,H;A	H,H;A(H)(F*1),H;C	32(H),N;B(F)(N*1),T;Aa	T,T;Y	a3;A	H,48a;C	8(H),G;B(G)(F*1),J;C	24(H),M;B(M)(F*1),T;DECQ	J;DECQ	T;ANDQ	T,J;B	J,(F)(M*1);A	H,M;AA$4,J;V(F)(M*1),J
A	l1+12(FP),M
K	M,M;Y	a1;A	J,T;B(T)(F*1),T;C	8(M),L;A	M,M;C	8(J),Q;A(F)(Q*1),X;A	X,(F)(L*1);B	T,(F)(M*1);A$0,(F)(Q*1);R	a2;a1:C	8(J),M;U(F)(M*1),T;K	T,T;Y	a2;A	N,60a;A	G,56a;A	M,52a;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;S	a4;B	32(G),F;A	52a,H;A$0,(F)(H*1);A	56a,G;A	60a,N;a2:B(F)(N*1),H;DECQ	H;B	H,64a;B	H,(F)(N*1);B(F)(G*1),D;B	D,72a;A$4,J;B D,(j);B J,8a;O ·gcasmH189(SB);B 16a,D;B	72a,G;l	G,$16;AW	a5;B	64a,F;l	D,F;AW	a5;Aj$1,G
B	m+0(FP),D
A	48a,J;B D,(j);A J,8a;B G,16a;O ·gcasmFwdFn1925(SB)
B	m+0(FP),F
I	40(F),$0;S	a4;R	a5;a3:B	·_consts+88(SB),H;A(H)(F*1),J;A$8891695,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn1920(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
f
a5:
f

TEXT ·Fn2091(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(F)(H*1),H;K	H,H;Y	a0;B D,(j);O ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;S	a4
f
a0:
A	G,l1+12(FP)
C	16(J),G;A	G,60a;A(G)(F*1),J;V$-8,J;B D,(j);A J,8a;O ·gcasmFwdFn1922(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;B	32(D),F;A	60a,H;A(H)(F*1),H;V$-8,H;A	H,H;A(H)(F*1),H;C	32(H),N;B(F)(N*1),T;Aa	T,T;Y	a3;A	H,48a;A	H,G;C	16(H),M;A(M)(F*1),J;AA$4,J;V(F)(G*1),J
A	l1+12(FP),G
K	G,G;Y	a1;A	J,T;B(T)(F*1),T;C	8(G),L;A	G,G;C	8(J),Q;A(F)(Q*1),X;A	X,(F)(L*1);B	T,(F)(G*1);A$0,(F)(Q*1);R	a2;a1:C	8(J),G;U(F)(G*1),T;K	T,T;Y	a2;A	N,60a;A	M,56a;A	G,52a;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;S	a4;B	32(G),F;A	52a,H;A$0,(F)(H*1);A	48a,H;A	56a,M;A	60a,N;a2:B(F)(N*1),G;DECQ	G;B	G,64a;B	G,(F)(N*1);C	8(H),G;B(G)(F*1),D;B	D,72a;B(F)(M*1),G;AY-1(D),H;INCQ	G;ANDQ	G,H;B	H,(F)(M*1);A$4,J;B D,(j);B J,8a;O ·gcasmH189(SB);B 16a,D;B	72a,G;l	G,$16;AW	a5;B	64a,F;l	D,F;AW	a5;Aj$1,G
B	m+0(FP),D
A	48a,J;B D,(j);A J,8a;B G,16a;O ·gcasmFwdFn1925(SB)
B	m+0(FP),F
I	40(F),$0;S	a4;R	a5;a3:B	·_consts+88(SB),H;A(H)(F*1),J;A$8891695,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn1920(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
f
a5:
f

TEXT ·Fn20921(SB),$112-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),F;C-4096(F),T;B	32(D),L;A	T,80(D);K	N,N;S	a0;W	G,G;R	af;a0:C	32(N),Q;A(Q)(L*1),Q;K	Q,Q;S	a1;W	G,G;R	af;a1:K	J,J;S	a2;W	G,G;R	af;a2:K	H,H;S	a3;W	G,G;R	af;a3:K	M,M;S	a4;W	G,G;R	af;a4:A	N,Q;A(Q)(L*1),Q;C	20(Q),X;A(X)(L*1),L;I	L,G;Y	a5;W	G,G;R	af;a5:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	F,84a;A	T,100a;A	Q,92a;B D,(j);O ·gcasmFwdFn17984(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	ad;K	D,D;S	a6;B	G,D;A	84a,F;W	G,G;R	af;a6:A	D,96a;B	32(G),F;A	92a,L;V$32,L;A(L)(F*1),F;I	F,$1454;Y	a8;I	F,$1455;Y	a7;I	F,$1456;S	ab
A	l0+8(FP),J
A	l3+20(FP),M
A	100a,H;A	D,N
A	l4+24(FP),T
B	G,D
A	l2+16(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn20922(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	ad;A	D,72a;B	F,D;A	100a,J;A$4096,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18832(SB)
B	m+0(FP),D
I	40(D),$0;S	ad;A	72a,G;R	a9;a7:
A	l0+8(FP),J
A	l3+20(FP),M
A	100a,H;A	D,N
A	l4+24(FP),T
B	G,D
A	l2+16(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn20922(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	ad;A	D,76a;B	F,D;A	100a,J;A$3072,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18832(SB)
B	m+0(FP),D
I	40(D),$0;S	ad;A	76a,G;R	a9;a8:
A	l0+8(FP),J
A	l3+20(FP),M
A	100a,H;A	D,N
A	l4+24(FP),T
B	G,D
A	l2+16(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn20922(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	ad;A	D,80a;B	F,D;A	100a,J;A$2048,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18832(SB)
B	m+0(FP),D
I	40(D),$0;S	ad;A	80a,G;a9:K	G,G;Y	aa;A$1,G;R	ac;aa:B	D,G;ab:B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18832(SB)
B	m+0(FP),D
I	40(D),$0;S	ad;W	G,G;ac:A	G,88a;A	96a,J;B D,(j);A J,8a;O ·gcasmFwdFn17985(SB)
B	m+0(FP),G
I	40(G),$0;Y	ae;ad:W	D,D
A D,r0+32(FP)
f
ae:B	G,D;A	84a,F;A	88a,G;af:A	F,80(D);A	G,D
A D,r0+32(FP)
f

TEXT ·Fn21692(SB),$80-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AK	AL,(D);I	G,$8192;AT	DL;U	DL,G;A	M,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn21682(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a4;K	D,D;Y	a8;B	F,D
A	l0+8(FP),J
A	l2+16(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn21683(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a4;K	D,D;AO	a6;B	32(F),H
A	l3+20(FP),M
K	M,M;Y	a3
A	l2+16(FP),G
C	8(G),N;V$8,M;V$44,G;A(G)(H*1),J;A(N)(H*1),G;A	G,60a;A(M)(H*1),G;A	G,56a;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn17281(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a4;K	D,D;Y	a7;A	D,64a;A	60a,J;K	J,J;Y	a0;A	56a,F;K	F,F;Y	a0;A	D,M;B	G,D;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17771(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a4;K	D,D;Y	a1;B	F,G;a0:B	G,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A$9126502,J;A$232,G;A$8569753,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A$57,J;A$203,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A	64a,J;B D,(j);A J,8a;O ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;S	a4;W	D,D
A D,r0+32(FP)
f
a1:B	F,D;A	64a,J;B D,(j);A J,8a;O ·gcasmFwdFn17285(SB)
B	m+0(FP),D
I	40(D),$0;S	a4
A	l1+12(FP),F
I	F,$4096;AT	DL;U	DL,G
A	l3+20(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn21682(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a4;K	D,D;S	a2;W	D,D;R	a6;a2:B	32(F),G
A	l0+8(FP),H
V$4,H;A	H,68a;A(H)(G*1),J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn17726(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;B	32(D),F;A	68a,H;A$0,(F)(H*1)
A	l3+20(FP),M
C	28(M),N;A(N)(F*1),T;C	1(T),L;A	L,(F)(N*1);K	T,T;AO	a5;A	M,(F)(H*1);B	F,H;B	D,F;a3:
A	l0+8(FP),J
C	20(J),M
A	l1+12(FP),N
A	N,(H)(M*1);B	F,D
A	l4+24(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn21684(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a4:W	D,D
A D,r0+32(FP)
f
a5:W	D,D;a6:
A D,r0+32(FP)
f
a7:W	D,D
A D,r0+32(FP)
f
a8:W	D,D
A D,r0+32(FP)
f

TEXT ·Fn22226(SB),$48-20
P
B m+0(FP),D
E l0+8(FP),J
AK	AL,(D);K	J,J;S	a0;W	G,G;R	af;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A$9420218,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ab;K	D,D;Y	a1;B	32(F),G;A$24505808,D;R	ae;a1:B	F,D
A	l0+8(FP),J
A$9394632,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ab;K	D,D;Y	a2;B	32(F),G;A$24505816,D;R	ae;a2:B	F,D
A	l0+8(FP),J
A$9380767,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ab;K	D,D;Y	a3;B	32(F),G;A$24505824,D;R	ae;a3:B	F,D
A	l0+8(FP),J
A$9392597,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ab;K	D,D;Y	a4;B	32(F),G;A$24505832,D;R	ae;a4:B	F,D
A	l0+8(FP),J
A$9409957,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ab;K	D,D;Y	a5;B	32(F),G;A$24505840,D;R	ae;a5:B	F,D
A	l0+8(FP),J
A$9394448,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ab;K	D,D;Y	a6;B	32(F),G;A$24505848,D;R	ae;a6:B	F,D
A	l0+8(FP),J
A$9380461,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ab;K	D,D;Y	a7;B	32(F),G;A$24505856,D;R	ae;a7:B	F,D
A	l0+8(FP),J
A$9394623,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ab;K	D,D;Y	a8;B	32(F),G;A$24505864,D;R	ae;a8:B	F,D
A	l0+8(FP),J
A$9380731,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ab;K	D,D;Y	a9;B	32(F),G;A$24505872,D;R	ae;a9:B	F,D
A	l0+8(FP),J
A$9392588,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ab;K	D,D;Y	aa;B	32(F),G;A$24505880,D;R	ae;aa:B	F,D
A	l0+8(FP),J
A$9409921,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	ac;ab:W	D,D
A D,r0+16(FP)
f
ac:K	D,D;S	ad;W	G,G;R	af;ad:B	32(F),G;A$24505888,D;ae:A	D,F;A(G)(F*1),G;af:A	G,D
A D,r0+16(FP)
f

TEXT ·Fn22571(SB),$80-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;C-16(H),N;A	N,64a;A	N,80(D);C	324(J),T;A	T,68a;A(T)(F*1),L;K	L,L;S	a0;A	J,H;A(H)(F*1),H;C	4(J),N;A(N)(F*1),M;C	13(J),G;A	H,J;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn18003(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),G;A	68a,H;A	D,(G)(H*1);K	D,D;Y	a9
A	l0+8(FP),J
A	60a,H;A	64a,N;A	68a,T;A	D,L;B	G,F
B	m+0(FP),D
A	l1+12(FP),G
a0:K	L,L;S	a1;W	F,F;R	a2;a1:C	12(L),M;A(F)(M*1),F;u$1,F;k$1,F;a2:K	F,F;S	a6;K	G,G;S	a3;A$1,G;R	aa;a3:A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;I	D,$49;w	a4
B	m+0(FP),F
R	a5;a4:
B	m+0(FP),D
B	32(D),F;A	68a,H;A(H)(F*1),J
A	l1+12(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;K	D,D;Y	a5;B	32(F),G
A	l0+8(FP),H
A	l1+12(FP),M
W	D,D;R	ac;a5:B	F,D;B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A$9130214,J;A$113,G;A$8935109,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;A	64a,H;A	H,N
A	l1+12(FP),T
A	T,(F)(N*1);A$57,J;A$122,G;A$8607290,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;B	F,D;A	60a,H;W	G,G;R	aa;a6:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A$9130214,J;A$104,G;A$8935109,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A$57,J;A$183,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:W	D,D
A D,r0+16(FP)
f
a8:B	F,D;A	60a,H;W	G,G;R	aa;a9:B	F,D;A	60a,H;W	G,G;aa:A	H,80(D);A	G,D
A D,r0+16(FP)
f
ab:s	D;ac:C(D)(M*1),N;A	N,T;U(G)(T*1),T;C(D)(H*1),L;C	13(L),L;K	T,T;Y	ad;A	L,N;z	R9B,(G)(N*1);I	D,$48;S	ab;C(D)(H*1),L;C	14(L),L;C(D)(M*1),N;C	1(N),N;ad:A	L,H;z$0,(G)(H*1);B	F,D;A	N,J;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),D
A	60a,H;A$1,G;R	aa

TEXT ·Fn22648(SB),$80-44
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
E l6+32(FP),L
A	80(D),Q;A	96(D),X;A	Q,Z;v	X,Q;I	Q,$65536;AN	a0;O Hp28(SB);R	ad;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	T,l5+28(FP)
B	32(D),Q;C-32(Z),X;A	X,80(D);C	72(J),X;A$0,(Q)(X*1);C	108(J),X;A$0,(Q)(X*1);C	80(J),X;A	X,60a;U(X)(Q*1),Z;A	Z,d;k$253,Z;V	L,L;AQ	Z,L;z	R10B,(Q)(X*1);K	H,H;S	a1;AE$2,d;AC	a2;C	64(J),H;A(Q)(H*1),H;K	H,H;Y	a2;B	Q,64a;C	32(J),F;A	J,G;A	H,M;A	F,J;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	l5+28(FP),T
A	60a,X;B	64a,Q;R	a2;a1:A	H,G;A	N,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn20546(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a6;K	D,D;Y	a8;B	32(F),Q;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	l5+28(FP),T
A	60a,X;a2:K	G,G;Y	a5;C	60(J),H;A(Q)(H*1),H;I	H,M;S	a4;C	112(J),H;A(Q)(H*1),H;r	Q,H;E(H),H;B	64(D),N;l	N,H;w	ac;B	56(D),N;AB$4,H;B(N)(H*1),L;B	8(N)(H*1),F;B	Ty4(SB),H;l	L,H;S	ab;B(F),H;n$-32;O	H;n$32
B	m+0(FP),H
I	40(H),$0;S	a6;K	D,D;S	a3;W	D,D;R	a9;a3:B	32(H),F;A	60a,M;U(M)(F*1),N;AQ$8,N;z	R8B,(F)(M*1);B	H,D
A	l0+8(FP),J
A	l5+28(FP),T
R	a5;a4:B D,(j);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$9123446,J;A$94,G;A$8498979,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A$57,J;A$105,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;W	D,D;R	aa;a5:A	T,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn20536(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:W	D,D
A D,r0+40(FP)
f
a7:B	F,H;R	a9;a8:B	F,H;W	D,D;a9:B	H,F;aa:V$32,80(F)
A D,r0+40(FP)
f
ab:B	L,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);ad:R	ad

TEXT ·Fn2282(SB),$80-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;A	H,64a;C-48(H),N;A	N,68a;A	N,80(D);A	M,T;A(F)(T*1),T;A	T,60a;C	4(M),L;g(L)(F*1),L;C	6(M),Q;g(Q)(F*1),Q;C	8(M),X;U(X)(F*1),X;C	9(M),Z;U(Z)(F*1),Z;C	10(M),d;U(d)(F*1),d;C	11(M),D;U(D)(F*1),D;C	12(M),G;U(G)(F*1),G;C	13(M),J;U(J)(F*1),J;C	14(M),T;U(T)(F*1),T;V$15,M;U(M)(F*1),M;C-8(H),N;A	N,N;A	M,(F)(N*1);C-12(H),N;A	N,N;A	T,(F)(N*1);C-16(H),N;A	N,N;A	J,(F)(N*1);C-20(H),N;A	N,N;A	G,(F)(N*1);C-24(H),N;A	N,N;A	D,(F)(N*1);C-28(H),N;A	N,N;A	d,(F)(N*1);C-32(H),N;A	N,N;A	Z,(F)(N*1);C-36(H),N;A	X,(F)(N*1);C-40(H),N;A	Q,(F)(N*1);C-44(H),N;A	L,(F)(N*1);A	68a,H;A	H,N;A	60a,T;A	T,(F)(N*1)
B	m+0(FP),D
A	l0+8(FP),J
A	l1+12(FP),G
A$9173665,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11088(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a0
f
a0:A	64a,D;A	D,80(F)
f

TEXT ·Fn22926(SB),$88-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),N;A	96(D),T;A	N,L;v	T,N;I	N,$65536;AN	a0;O Hp28(SB);R	ae;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	L,76a;B	32(D),N;C-16(L),T;A	T,80(D);C	64(J),T;A	G,(N)(T*1);I	G,$3082;Y	a3;A	G,Q;k$251,Q;I	Q,$10;S	a3;A	J,Q;A(Q)(N*1),Q;C	68(Q),X;A(X)(N*1),X;K	X,X;Y	a1;B	64(D),N;E	X,X;l	N,X;w	ad;B	56(D),N;AB$4,X;B(N)(X*1),Z;B	8(N)(X*1),F;B	Ty4(SB),N;l	Z,N;S	ac
A	G,l1+12(FP)
A	T,72a;B(F),H;A	Q,J;W	G,G;A	G,M;n$-40;O	H;n$40
B	m+0(FP),H
I	40(H),$0;S	a9;B	32(H),N
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	72a,T;A	76a,L;A	D,F
B	m+0(FP),D
R	a2;a1:W	F,F;a2:C	76(J),Q;A	F,(N)(Q*1);a3:K	M,M;S	a5;A	G,(N)(T*1);K	G,G;S	a4;C	292(J),F;A(N)(F*1),F;K	F,F;S	a4;C	68(J),G;A$-1,(N)(G*1);R	ab;a4:B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn22921(SB)
B	m+0(FP),F
I	40(F),$0;S	a9;B	F,D;A	76a,L;R	ab;a5:C	292(J),F;A	F,72a;A(N)(F*1),T;K	T,T;S	a7;B D,(j);A J,8a;O ·gcasmFwdFn22928(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a9;B	32(G),F;A	72a,H;A	D,(F)(H*1);K	D,D;S	a6;B	G,D;A	76a,L;R	ab;a6:B	G,D
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	76a,L;B	F,N;a7:C-4(L),F;A	H,(N)(F*1);A	M,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn22929(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a9;B	32(F),T;A	72a,L;A(L)(T*1),J;K	J,J;S	a8;B	F,D;A	76a,L;R	ab;a8:A	D,G;B$-1,M;A$1,H;A$15567,N;B	F,D;B D,(j);A J,8a;A G,12a;B M,16a;A H,24a;A N,28a;O ·gcasmFwdFn22917(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:
f
aa:B	F,D;A	76a,L;ab:A	L,80(D)
f
ac:B	Z,D;B	N,J;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn22975(SB),$48-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),H;C	8(G),M;A(M)(H*1),N;C-1(N),T;A	T,(H)(M*1);I	N,$1;S	a9
B	D,m+0(FP)
A	G,l1+12(FP)
C	16(G),M;A(M)(H*1),M;K	M,M;Y	a0;C	12(G),N;B	64(D),T;E	M,M;A(N)(H*1),H;l	T,M;w	af;B	56(D),N;AB$4,M;B(M)(N*1),T;B	8(M)(N*1),F;B	Ty0(SB),M;l	T,M;S	ae
A	J,l0+8(FP)
B(F),G;A	H,J;n$-16;O	G;n$16
B	m+0(FP),D
I	40(D),$0;S	a5;B	32(D),H
A	l1+12(FP),G
A	l0+8(FP),J
a0:K	J,J;Y	a2;C	356(J),M;A(H)(M*1),M;I	M,G;w	a1;C	348(J),M;A(H)(M*1),M;I	M,G;w	a8;C	352(J),M;A(H)(M*1),M;I	M,G;w	a7;a1:C	528(J),M;A(H)(M*1),M;K	M,M;S	a4;a2:B	·_consts+1144(SB),M;A(H)(M*1),M;K	M,M;Y	a3;B	·_consts+1152(SB),M;r	M,H;E(H),H;B	64(D),M;l	M,H;w	ad;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty6(SB),J;l	N,J;S	ac;B(F),H;A	G,J;n$-16;O	H;n$16
B	m+0(FP),G
I	40(G),$0;S	a5;B	32(G),H;B	·_consts+1168(SB),M;v	D,(H)(M*1);B	·_consts+1176(SB),M;AH(H)(M*1);B	G,D
A	l1+12(FP),G
a3:r	·_consts+1160(SB),H;E(H),H;B	64(D),M;l	M,H;w	ab;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),J;l	N,J;S	aa;B(F),H;A	G,J;n$-16;O	H;n$16
B	m+0(FP),G
I	40(G),$0;S	a5;R	a9;a4:B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn22852(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
f
a6:
f
a7:C	336(J),D;A(H)(D*1),F;A	G,J;A	F,(H)(J*1);A	G,(H)(D*1)
f
a8:C	344(J),D;A(H)(D*1),F;A	G,J;A	F,(H)(J*1);A	G,(H)(D*1)
f
a9:
f
aa:B	N,D;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	N,D;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	T,D;B	M,J;B	Ty1(SB),G;O	Tsig(SB);af:O	Tbnd(SB);AR	D,D

TEXT ·Fn23157(SB),$112-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B l3+24(FP),H
B	32(D),F;C	4(J),N;A(N)(F*1),N;C	36(N),T;A(T)(F*1),T;AE$2,T;AF	ac;A	N,L;B(L)(F*1),Q;E	M,X;r	H,X;l	Q,X;AN	a8
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	H,l3+24(FP)
A	N,60a;B	X,80a;B	L,88a;C	8(N),Z;B(F)(Z*1),d;l	d,X;AN	a5;AE$1,T;AF	a0;A$13,D;R	ab;a0:C	32(N),T;A(F)(T*1),T;K	T,T;AO	a1;A$13,D;R	ab;a1:C	16(N),T;B(T)(F*1),T;l	T,X;AN	a2;A$13,D;R	ab;a2:A	Z,68a;C	24(N),H;A	H,64a;A(H)(F*1),J;AY(X)(X*1),F;l	T,F;CMOVQGT	F,T;B	T,72a;B	T,G;B D,(j);A J,8a;B G,16a;O ·gcasmFwdFn22861(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a4;K	D,D;Y	a3;B	32(F),H;A	68a,N;B	72a,T;B	T,(H)(N*1);A	64a,N;A	D,(H)(N*1);B	88a,N;B(N)(H*1),Q;B	F,D
A	l1+12(FP),G
A	l2+16(FP),M
A	60a,N;B	88a,L;B	80a,X;B	H,F
B	l3+24(FP),H
R	a5;a3:A$3082,D
A D,r0+32(FP)
f
a4:W	D,D
A D,r0+32(FP)
f
a5:l	H,Q;AM	a6;B	H,T;R	a7;a6:B	H,T;SUBQ	Q,H;K	H,H;Y	a7;B	F,96a;V$24,N;A(F)(N*1),F;C(F)(Q*1),J;W	G,G;B	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB)
B	m+0(FP),D
A	l1+12(FP),G
B	96a,F
A	l2+16(FP),M
A	60a,N
B	l3+24(FP),T
B	88a,L;B	80a,X;a7:B	X,(F)(L*1);R	a9;a8:B	H,T;a9:K	M,M;Y	aa;C	24(N),H;A(F)(H*1),F;C(F)(T*1),J;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);aa:W	D,D;ab:
A D,r0+32(FP)
f
ac:A$778,D
A D,r0+32(FP)
f

TEXT ·Fn23255(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	20(J),H;C	17(J),M;U(F)(M*1),M;A(F)(H*1),H;A	H,56a;K$144,M;S	a0;C	24(J),M;A(M)(F*1),F;K	F,F;Y	a1;a0:B D,(j);A J,8a;O ·gcasmFwdFn22978(SB)
B	m+0(FP),D
I	40(D),$0;S	a4;A	56a,H;a1:A	H,J;A$32,G;B D,(j);A J,8a;B G,16a;O ·gcasmFwdFn22872(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a4;K	D,D;Y	a8;B	32(F),H;A	56a,M;K	M,M;Y	a3;C	360(M),N;A(N)(H*1),N;I	N,D;w	a3;C	348(M),N;A(N)(H*1),N;I	N,D;AD	a2;A$128,G;R	a7;a2:C	352(M),N;A(N)(H*1),N;I	N,D;w	a6;a3:B	·_consts+1152(SB),N;r	N,H;E(H),H;B	64(F),N;l	N,H;w	aa;B	56(F),N;AB$4,H;B(N)(H*1),T;B	8(N)(H*1),H;B	Ty6(SB),J;l	T,J;S	a9;A	D,60a;B(H),G;A	D,J;B	F,D;B	H,F;n$-32;O	G;n$32
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:W	D,D
A D,r0+16(FP)
f
a5:B	32(G),H;A	56a,M;A	D,G;A	60a,D;R	a7;a6:C	310(M),G;g(H)(G*1),G;a7:C	20(D),F;A$0,(H)(F*1);C	8(D),F;B$0,(H)(F*1);C	4(D),F;A	M,(H)(F*1);A	D,F;A$0,(H)(F*1);C	28(D),F;A$0,(H)(F*1);C	26(D),F;AG$1,(H)(F*1)
A	l0+8(FP),F
C	36(F),J;A$15611,(H)(J*1);C	16(F),J;AG$4112,(H)(J*1);V$8,F;A	D,(H)(F*1);C	16(D),F;C	32(D),J;A	J,(H)(F*1);V$1048544,G;u$4,G;C	24(D),F;AG	G,(H)(F*1);W	D,D
A D,r0+16(FP)
f
a8:A$7,D
A D,r0+16(FP)
f
a9:B	T,D;B	Ty1(SB),G;O	Tsig(SB);aa:O	Tbnd(SB);AR	D,D

TEXT ·Fn23313(SB),$48-12
P
B m+0(FP),D
E l0+8(FP),J
A	80(D),G;A	96(D),F;A	G,H;v	F,G;I	G,$65536;AN	a0;O Hp28(SB);R	ae;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
C-32(H),G;A	G,80(D);B D,(j);A J,8a;O ·gcasmFwdFn22930(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),H
A	l0+8(FP),G
C	4(G),M;A(M)(H*1),J;K	J,J;Y	a3;C	356(J),M;A(M)(H*1),M;I	M,G;w	a2;C	348(J),M;A(M)(H*1),M;I	M,G;AD	a1;C	344(J),F;A(F)(H*1),J;A	G,M;A	J,(H)(M*1);A	G,(H)(F*1);R	a9;a1:C	352(J),M;A(M)(H*1),M;I	M,G;w	a8;a2:C	528(J),M;A(M)(H*1),M;K	M,M;S	a5;a3:B	·_consts+1144(SB),M;A(M)(H*1),M;K	M,M;Y	a4;B	·_consts+1152(SB),M;r	M,H;E(H),H;B	64(D),M;l	M,H;w	ad;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty6(SB),J;l	N,J;S	ac;B(F),H;A	G,J;n$-16;O	H;n$16
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),H;B	·_consts+1168(SB),M;v	D,(H)(M*1);B	·_consts+1176(SB),M;AH(H)(M*1);B	G,D
A	l0+8(FP),G
a4:r	·_consts+1160(SB),H;E(H),H;B	64(D),M;l	M,H;w	ab;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),J;l	N,J;S	aa;B(F),H;A	G,J;n$-16;O	H;n$16
B	m+0(FP),G
I	40(G),$0;S	a6;B	G,D;R	a9;a5:B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn22852(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:
f
a7:B	F,D;R	a9;a8:C	336(J),F;A(F)(H*1),J;A	G,M;A	J,(H)(M*1);A	G,(H)(F*1);a9:V$32,80(D)
f
aa:B	N,D;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	N,D;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn23369(SB),$48-20
P
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),M;A	H,N;v	M,H;I	H,$65536;AN	a0;O Hp28(SB);R	ae;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);C	12(J),M;A(M)(H*1),M;K	M,M;Y	a3;C	356(M),N;A(N)(H*1),N;I	N,J;w	a2;C	348(M),N;A(N)(H*1),N;I	N,J;AD	a1;C	344(M),G;A(G)(H*1),F;A	J,M;A	F,(H)(M*1);A	J,(H)(G*1);R	a9;a1:C	352(M),N;A(N)(H*1),N;I	N,J;w	a8;a2:C	528(M),N;A(N)(H*1),N;K	N,N;S	a5;a3:B	·_consts+1144(SB),M;A(M)(H*1),M;K	M,M;Y	a4;B	·_consts+1152(SB),M;r	M,H;E(H),H;B	64(D),M;l	M,H;w	ad;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty6(SB),H;l	N,H;S	ac
A	J,l0+8(FP)
B(F),G;n$-16;O	G;n$16
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),H;B	·_consts+1168(SB),M;v	D,(H)(M*1);B	·_consts+1176(SB),M;AH(H)(M*1);B	G,D
A	l0+8(FP),J
a4:r	·_consts+1160(SB),H;E(H),H;B	64(D),M;l	M,H;w	ab;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;l	N,H;S	aa;B(F),G;n$-16;O	G;n$16
B	m+0(FP),G
I	40(G),$0;S	a6;B	G,D;R	a9;a5:A	J,G;A	M,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn22852(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:W	D,D
A D,r0+16(FP)
f
a7:B	F,D;R	a9;a8:C	336(M),G;A(G)(H*1),F;A	J,M;A	F,(H)(M*1);A	J,(H)(G*1);a9:V$32,80(D);W	D,D
A D,r0+16(FP)
f
aa:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn23557(SB),$96-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	40(J),N;A(F)(N*1),N;K	N,N;S	a7;C-1(G),N;I	N,$1;AD	a7;C	8(J),N;A(N)(F*1),N;A	N,T;A(T)(F*1),J;C	87(J),L;U(L)(F*1),L;K	L,L;S	a4
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,52a;B	T,80a;C(H)(H*4),H;A	H,60a;V$104,N;A	N,56a;A(N)(F*1),N;A	N,48a;C(N)(H*4),T;C	1(T),T;A	T,T;r	F,T;y(T),G;C(N)(H*4),H;C	16(H),H;A	H,H;B	H,72a;A(H)(F*1),M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn23059(SB);A	60a,F;A	48a,H;C(H)(F*4),H
B	m+0(FP),D
I	40(D),$0;S	a2;B	32(D),N;B	72a,T;A$0,(N)(T*1);A	H,H;AG$189,(N)(H*1);B	80a,H;A(N)(H*1),J;C	87(J),T;U(T)(N*1),T;K	T,T;Y	a0
A	l1+12(FP),G
A	l2+16(FP),M
B	H,T;B	N,F
A	l3+20(FP),H
A	52a,N;R	a4;a0:A	56a,T;A(T)(N*1),T;C(T)(F*4),L;C	20(L),L;A	L,L;U(L)(N*1),Q;I	Q,$190;Y	a1
A	l1+12(FP),G
A	l2+16(FP),M
B	H,T;B	N,F
A	l3+20(FP),H
A	52a,N;R	a4;a1:B	L,72a;C(T)(F*4),H;C	21(H),H;A	H,H;r	N,H;y(H),G;C(T)(F*4),F;C	36(F),F;A	F,F;B	F,64a;A(F)(N*1),M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn23059(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
f
a3:B	32(F),F;B	64a,D;A$0,(F)(D*1);B	72a,D;AG$189,(F)(D*1)
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),M
A	52a,N;B	80a,T;a4:I	G,$2;S	a7;A(F)(T*1),D;V$87,D;U(F)(D*1),D;K	D,D;S	a5;C	104(N),D;C(H)(H*4),G;AA$2,G;V(F)(D*1),G;R	a6;a5:A$28167352,G;a6:C	8(G),D;A	M,(F)(D*1);C	4(G),D;A$1,(F)(D*1);A	G,D;z$77,(F)(D*1);a7:
f

TEXT ·Fn23560(SB),$64-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),H;C	44(G),M;A	M,52a;A(M)(H*1),N;A	N,T;A(T)(H*1),L;A	L,44a;K	J,J;Y	a2;C	356(J),Q;A(Q)(H*1),Q;I	Q,N;w	a1;C	348(J),Q;A(Q)(H*1),Q;I	Q,N;AD	a0;C	344(J),F;A(F)(H*1),J;A	J,(H)(T*1);A	N,(H)(F*1);R	a8;a0:C	352(J),Q;A(Q)(H*1),Q;I	Q,N;w	a7;a1:C	528(J),T;A(T)(H*1),T;K	T,T;S	a4;a2:B	·_consts+1144(SB),T;A(T)(H*1),T;K	T,T;Y	a3;B	·_consts+1152(SB),T;r	T,H;E(H),H;B	64(D),T;l	T,H;w	ac;B	56(D),T;AB$4,H;B(H)(T*1),Q;B	8(H)(T*1),F;B	Ty6(SB),J;l	Q,J;S	ab;A	N,48a;B(F),G;A	N,J;n$-16;O	G;n$16
B	m+0(FP),G
I	40(G),$0;S	a5;B	32(G),H;B	·_consts+1168(SB),M;v	D,(H)(M*1);B	·_consts+1176(SB),M;AH(H)(M*1);B	G,D
A	l1+12(FP),G
A	52a,M;A	48a,N;A	44a,L;a3:r	·_consts+1160(SB),H;E(H),H;B	64(D),T;l	T,H;w	aa;B	56(D),T;AB$4,H;B(H)(T*1),Q;B	8(H)(T*1),F;B	Ty0(SB),J;l	Q,J;S	a9;B(F),G;A	N,J;n$-16;O	G;n$16
B	m+0(FP),G
I	40(G),$0;S	a5;B	32(G),H
A	l1+12(FP),G
A	52a,M;A	44a,L;R	a8;a4:A	N,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn22852(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:W	D,D
A D,r0+16(FP)
f
a6:B	32(F),H
A	l1+12(FP),G
A	52a,M;A	44a,L;R	a8;a7:C	336(J),F;A(F)(H*1),J;A	J,(H)(T*1);A	N,(H)(F*1);a8:A$0,(H)(M*1);V$13,G;g(H)(G*1),F;k$65531,F;AG	F,(H)(G*1);A	L,D
A D,r0+16(FP)
f
a9:B	Q,D;B	Ty1(SB),G;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	Q,D;B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);AR	D,D

TEXT ·Fn23919(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	96(D),N;A	F,T;v	N,F;B	32(D),N;I	F,$65536;AN	a0;O Hp28(SB);R	ab;a0:C-16(T),F;A	F,80(D);K	G,G;AO	a6
B	D,m+0(FP)
A	T,76a;C	4(J),L;A(L)(N*1),L;V$8,L;A(L)(N*1),L;AE$0,G;AF	a3
A	J,l0+8(FP)
k$12,L;B	·_consts+1184(SB),H;V	L,H;A(H)(N*1),H;A	F,M;A	H,(N)(M*1);A$8536932,J;A	F,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn22877(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a4;A	D,72a;B	32(F),T
A	l0+8(FP),L
C	20(L),Q;A$1,(T)(Q*1);A	L,L;A(L)(T*1),J;A	D,G;B$-1,M;A$1,H;A$-1,N;B	F,D;B D,(j);A J,8a;A G,12a;B M,16a;A H,24a;A N,28a;O ·gcasmFwdFn22917(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;S	a4;A	72a,J;K	J,J;S	a1;A	76a,T;R	a6;a1:B	32(D),H;B	·_consts+1144(SB),M;A(H)(M*1),M;K	M,M;Y	a2;B	·_consts+1152(SB),M;r	M,H;E(H),H;B	64(D),M;l	M,H;w	aa;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty6(SB),H;l	N,H;S	a9;B(F),G;n$-40;O	G;n$40
B	m+0(FP),G
I	40(G),$0;S	a4;B	32(G),H;B	·_consts+1168(SB),M;v	D,(H)(M*1);B	·_consts+1176(SB),M;AH(H)(M*1);B	G,D;A	72a,J;a2:r	·_consts+1160(SB),H;E(H),H;B	64(D),M;l	M,H;w	a8;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;l	N,H;S	a7;B(F),G;n$-40;O	G;n$40
B	m+0(FP),G
I	40(G),$0;S	a4;B	G,D;A	76a,T;R	a6;a3:u$2,L;k$3,L;B	·_consts+1192(SB),F;V	L,F;U(N)(F*1),H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn23920(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
f
a5:B	F,D;A	76a,T;a6:A	T,80(D)
f
a7:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn2406(SB),$72-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-32(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),J;B	·_consts+96(SB),N;A(N)(F*1),N;C-28(M),T;A	N,(F)(T*1);A	H,N;C-4(M),T;A	T,(F)(N*1);C-24(M),N;C-16(M),T;A	T,(F)(N*1);A$8805101,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a5;I	D,$-1;S	a0;A	60a,N;R	a7;a0:B	32(F),H;A	60a,N;C-4(N),T;A(H)(T*1),T;A(T)(H*1),T;V$-8,T;A	T,T;A(T)(H*1),T;K	T,T;Y	a4;C-16(N),L;B(L)(H*1),L;l	L,$2;AD	a3;I	L,$1;S	a1;B	·_consts+128(SB),D;V	T,D;A(D)(H*1),D
A	l1+12(FP),G
V$8,G;K	D,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);R	a7;a1:I	L,$2;S	a2;B	·_consts+120(SB),D;V	T,D;A(D)(H*1),D
A	l1+12(FP),G
V$8,G;K	D,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);R	a7;a2:B	·_consts+112(SB),D;V	T,D;B(D)(H*1),D
A	l1+12(FP),G
C	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1);R	a7;a3:B	F,D;A$2,J;A$9207957,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;S	a5;A	60a,N;R	a7;a4:B	·_consts+104(SB),N;A(N)(H*1),J;B	F,D;A$9048492,G;W	M,M;B D,(j);A J,8a;A G,12a;B M,16a;O ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
f
a6:A	60a,N;a7:A	N,80(F)
f

TEXT ·Fn24445(SB),$104-12
P
B m+0(FP),D
E l0+8(FP),J
A	80(D),G;A	96(D),F;A	G,H;v	F,G;B	32(D),F;I	G,$65536;AN	a0;O Hp28(SB);R	b1;a0:C-32(H),G;A	G,80(D);K	J,J;Y	aw;A	J,G;A(G)(F*1),G;I	G,$2115074590;S	aw
B	D,m+0(FP)
A	J,l0+8(FP)
V$12,J;A	J,56a;B D,(j);A J,8a;O ·gcasmFwdFn37806(SB);E 16a,D
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),F
C	8(F),H;A	H,84a;A	56a,J;A	J,M;B	M,88a;A(M)(G*1),N;A(H)(G*1),T;A	N,L;k$128,N;K$15,L;S	a1;W	Q,Q;W	X,X;R	a6;a1:B	·_consts+1216(SB),Q;A(G)(Q*1),Q;I	Q,$28255056;Y	a2;A	L,80a;A	N,48a;A	T,76a;B D,(j);O ·gcasmFwdFn37797(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),F
A	56a,J;A	84a,H;B	88a,M;A	48a,N;A	76a,T;A	80a,L;a2:B	·_consts+1224(SB),Q;C	16(F),X;A(G)(X*1),X;A(G)(Q*1),Q;A	X,Z;k$1073741823,X;I	Q,X;S	a8;A	L,Q;k$3,L;I	L,$1;S	a3;C	32(F),L;A(G)(L*1),X;K	X,X;S	a7;a3:K	N,N;Y	a4;B	·_consts+1232(SB),L;C	28(F),X;A	X,(G)(L*1);a4:C(Z)(Z*1),L;A	Q,X;AA$29,Q;k	L,Q;Af$31,Q;C	24(F),L;A(G)(L*1),L;C	28(F),Z;A(G)(Z*1),Z;A	L,d;A	Z,(G)(d*1);k$2147483647,Q;I	Z,$28255128;S	a5;A	X,L;A$28255056,X;R	a6;a5:V$-4,Z;A	Z,Z;A	L,(G)(Z*1);A	X,L;A$28255056,X;a6:C	16(F),Z;A	Z,Z;A	Q,(G)(Z*1);K$15,L;Y	a8;K	N,N;Y	a8;C	80(X),N;A$0,(G)(N*1);R	a8;a7:C-1(X),N;A	N,(G)(L*1);a8:I	T,$1;AD	aw;C	40(F),N;A(G)(N*1),T;K	T,T;S	a9;W	G,G;R	ak;a9:C	44(F),T;A(G)(T*1),G;K	G,G;S	aa;W	G,G;R	ak;aa:A	N,76a;B D,(j);A J,8a;O ·gcasmFwdFn37806(SB);E 16a,D
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),F
C	36(F),H;B	88a,M;A(M)(G*1),N;A(H)(G*1),H;A	N,T;k$128,N;K$15,T;S	ab;W	L,L;W	J,J;R	ag;ab:B	·_consts+1216(SB),L;A(G)(L*1),L;I	L,$28255056;Y	ac;A	T,80a;A	N,68a;A	H,72a;B D,(j);O ·gcasmFwdFn37797(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),F
A	72a,H;B	88a,M;A	68a,N;A	80a,T;ac:B	·_consts+1224(SB),L;C	16(F),Q;A(G)(Q*1),Q;A(G)(L*1),L;A	Q,X;k$1073741823,Q;I	L,Q;S	ai;A	T,L;k$3,T;I	T,$1;S	ad;C	32(F),T;A(G)(T*1),Q;K	Q,Q;S	ah;ad:K	N,N;Y	ae;B	·_consts+1232(SB),T;C	28(F),Q;A	Q,(G)(T*1);ae:C(X)(X*1),T;A	L,Q;AA$29,L;k	T,L;Af$31,L;C	24(F),T;A(G)(T*1),T;C	28(F),X;A(G)(X*1),X;A	T,Z;A	X,(G)(Z*1);k$2147483647,L;I	X,$28255128;S	af;A	Q,T;A$28255056,J;R	ag;af:V$-4,X;A	X,X;A	T,(G)(X*1);A	Q,T;A$28255056,J;ag:C	16(F),Q;A	Q,Q;A	L,(G)(Q*1);K$15,T;Y	ai;K	N,N;Y	ai;C	80(J),N;A$0,(G)(N*1);R	ai;ah:C-1(Q),N;A	N,(G)(T*1);ai:K	H,H;S	aj;A	56a,J;W	G,G;R	ak;aj:C	48(F),N;A	76a,T;r	G,T;E(T),T;B	64(D),L;A(G)(N*1),H;l	L,T;w	b0;B	56(D),N;AB$4,T;B(T)(N*1),L;B	8(T)(N*1),N;B	Ty9(SB),J;l	L,J;S	az;B(N),T;W	J,J;A$1,G;A$2,M;B	N,F;n$-24;O	T;n$24
B	m+0(FP),D
I	40(D),$0;S	au;A	56a,J;A$1,G;ak:A	G,52a;B D,(j);A J,8a;O ·gcasmFwdFn37806(SB);E 16a,D
B	m+0(FP),D
B	32(D),G;A	84a,F;A(F)(G*1),H;A	H,60a;C-1(H),M;A	M,(G)(F*1);B	88a,F;A(F)(G*1),F;A	F,M;k$128,F;K$15,M;S	al
A	l0+8(FP),J
A	M,L;W	N,N;W	M,M;R	aq;al:B	·_consts+1216(SB),N;A(G)(N*1),N;I	N,$28255056;Y	am;A	M,80a;A	F,64a;B D,(j);O ·gcasmFwdFn37797(SB)
B	m+0(FP),D
B	32(D),G;A	64a,F;A	60a,H;A	80a,M;am:B	·_consts+1224(SB),N
A	l0+8(FP),J
C	16(J),T;A(G)(T*1),T;A(G)(N*1),N;A	T,L;k$1073741823,T;I	N,T;S	as;A	M,N;k$3,M;I	M,$1;S	an;C	32(J),T;A(G)(T*1),Q;K	Q,Q;S	ar;an:K	F,F;Y	ao;B	·_consts+1232(SB),T;C	28(J),Q;A	Q,(G)(T*1);ao:C(L)(L*1),T;A	N,L;AA$29,N;k	T,N;Af$31,N;C	24(J),T;A(G)(T*1),T;C	28(J),Q;A(G)(Q*1),Q;A	T,X;A	Q,(G)(X*1);k$2147483647,N;I	Q,$28255128;S	ap;A$28255056,M;R	aq;ap:V$-4,Q;A	Q,Q;A	T,(G)(Q*1);A$28255056,M;aq:C	16(J),T;A	T,T;A	N,(G)(T*1);K$15,L;Y	as;K	F,F;Y	as;C	80(M),N;A$0,(G)(N*1);R	as;ar:C-1(Q),N;A	N,(G)(T*1);as:A	52a,N;K	N,N;Y	at;C	44(J),N;A(G)(N*1),N;K	N,N;Y	at;C	48(J),T;B	64(D),L;E	N,N;A(G)(T*1),M;l	L,N;w	ay;B	56(D),T;AB$4,N;B(N)(T*1),L;B	8(N)(T*1),F;B	Ty2(SB),N;l	L,N;S	ax;B(F),H;W	J,J;A$1,G;n$-24;O	H;n$24
B	m+0(FP),D
I	40(D),$0;S	au
A	l0+8(FP),J
A	60a,H;at:I	H,$1;S	aw;B D,(j);A J,8a;O ·gcasmFwdFn24443(SB)
B	m+0(FP),G
I	40(G),$0;Y	av;au:
f
av:B	G,D;aw:V$32,80(D)
f
ax:B	L,D;B	N,J;B	Ty1(SB),G;O	Tsig(SB);ay:O	Tbnd(SB);az:B	L,D;B	Ty1(SB),G;O	Tsig(SB);b0:O	Tbnd(SB);b1:R	b1

TEXT ·Fn24456(SB),$72-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AK	AL,(D);K	J,J;Y	a7;B	32(D),N;C	8(J),T;A(T)(N*1),T;K	T,T;Y	a7;A	T,T;A(T)(N*1),L;K	L,L;Y	a7
B	D,m+0(FP)
B	T,56a;A	L,48a;C	120(L),Q;A(Q)(N*1),X;I	X,$5;Y	a4;K	G,G;Y	a1;C	1075(G),X;U(N)(X*1),X;AE$6,X;AC	a1;C	2064(G),X;A(X)(N*1),X;K	X,X;Y	a0;V$4,X;A(X)(N*1),X;K	X,X;AO	a1;a0:A	J,X;A(X)(N*1),X;V$8,X;A(N)(X*1),X;K	X,X;AO	a1
A	G,l1+12(FP)
A	Q,52a;A$9575067,M;W	H,H;A	J,F;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn24491(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;B	32(D),N
A	l1+12(FP),G
B	56a,T;A	48a,L;A	52a,Q;a1:A$5,(N)(Q*1);C	8(L),H;A(N)(H*1),M;K	M,M;Y	a2;C	4(L),M;A	M,M;A(N)(M*1),M;z$0,(N)(M*1);a2:A$0,(N)(H*1);C	24(L),H;A(H)(N*1),M;K	M,M;Y	a3;C	20(L),M;A	M,M;A(N)(M*1),M;z$0,(N)(M*1);a3:A$0,(N)(H*1);C	2332(G),H;A$0,(N)(H*1);C	268(G),H;B	·_consts+1208(SB),M;r	N,M;E(M),M;B	64(D),Q;A(H)(N*1),J;l	Q,M;w	ab;B	56(D),N;AB$4,M;B(M)(N*1),Q;B	8(M)(N*1),F;B	Ty0(SB),M;l	Q,M;S	aa;A	H,52a;B(F),G;n$-24;O	G;n$24
B	m+0(FP),D
I	40(D),$0;S	a5;B	32(D),G;A	52a,F;A$0,(G)(F*1);A	48a,L;a4:A	L,J;B D,(j);A J,8a;O ·gcasmFwdFn24796(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;A	48a,J;V$4,J;B D,(j);A J,8a;O ·gcasmFwdFn25153(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;A	48a,J;V$20,J;B D,(j);A J,8a;O ·gcasmFwdFn25153(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;A	48a,J;V$48,J;B D,(j);A J,8a;O ·gcasmFwdFn24654(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;B	32(D),H;r	·_consts+1208(SB),H;E(H),H;B	64(D),M;l	M,H;w	a9;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),J;l	N,J;S	a8;B(F),G;A	48a,J;n$-24;O	G;n$24
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:
f
a6:B	32(G),D;B	56a,G;A$0,(D)(G*1);a7:
f
a8:B	N,D;B	Ty1(SB),G;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	Q,D;B	M,J;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);AR	D,D

TEXT ·Fn24644(SB),$80-32
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
B	32(D),L;A	80(D),Q;C-16(Q),X;A	X,80(D);C	132(M),Z;A(Z)(L*1),d;K	d,d;S	ab
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,l4+24(FP)
A	T,l5+28(FP)
A	Q,60a;A	X,64a;A	Z,68a;C	16(G),d;A(d)(L*1),d;V$36,d;A(d)(L*1),d;V$4,d;A(d)(L*1),d;V$52,d;A(d)(L*1),L;K	L,L;Y	a0;B	64(D),d;E	L,L;l	d,L;w	ad;B	56(D),d;AB$4,L;B(d)(L*1),F;B	8(d)(L*1),L;B	Ty7(SB),d;l	F,d;S	ac;B(L),Q;A	G,J;A	H,G;A	N,M;A	T,H;B	L,F;n$-32;O	Q;n$32
B	m+0(FP),N
I	40(N),$0;S	a9;B	32(N),F;R	a1;a0:A	G,J;A	H,G;A	N,M;A	T,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn25135(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a9;B	32(F),N;B	N,F
B	m+0(FP),N
a1:A	68a,T;A	D,(F)(T*1)
A	l5+28(FP),L
K	L,L;S	a2;K	D,D;S	a2;B	N,D
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),M
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn24630(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a9;B	32(F),N;A	68a,T;A	D,(N)(T*1);B	N,F
B	m+0(FP),N
a2:K	D,D;S	a3;B	N,D;A	60a,Q;R	ab;a3:
A	l1+12(FP),J
C	1075(J),T;U(F)(T*1),T;AE$6,T;AF	a4;B	N,D;A	60a,Q;R	ab;a4:C	2064(J),T;A(F)(T*1),T;K	T,T;Y	a6
A	l0+8(FP),G
K	G,G;S	a5;B	N,D;A	60a,Q;R	ab;a5:V$4,T;A(F)(T*1),T;K	T,T;AM	a7;B	N,D;A	60a,Q;R	ab;a6:
A	l0+8(FP),G
K	G,G;S	a7;B	N,D;A	60a,Q;R	ab;a7:A	G,T;A(F)(T*1),T;V$8,T;A(F)(T*1),T;K	T,T;AM	a8;B	N,D;A	60a,Q;R	ab;a8:
A	l2+16(FP),T
V$140,T;A(F)(T*1),T;A	60a,L;C-8(L),Q
A	l4+24(FP),X
A	X,(F)(Q*1);V$-12,L;A	D,(F)(L*1);A	64a,H;A	H,L;A	T,(F)(L*1);B	N,D;A$8557347,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn24491(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:
f
aa:B	F,D;A	60a,Q;ab:A	Q,80(D)
f
ac:B	F,D;B	d,J;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);AR	D,D

TEXT ·Fn2491(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),M;A	96(D),F;A	M,H;v	F,H;I	H,$65536;AN	a0;O Hp28(SB);R	aa;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,64a;B	32(D),F;C-48(M),H;A	H,80(D);C-16(M),N;A	N,76a;B$-1,(F)(N*1);C	28(J),N;A(N)(F*1),J;C-20(M),N;A	N,72a;A$0,(F)(N*1);B	·_consts+136(SB),N;A(N)(F*1),N;C-44(M),T;A	N,(F)(T*1);C-36(M),N;C-16(M),T;A	T,(F)(N*1);C-40(M),N;C-20(M),T;A	T,(F)(N*1);A	H,N;C-4(M),T;A	T,(F)(N*1);A$8805145,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;I	D,$-1;Y	a5;B	32(F),G;A	64a,H;V$-4,H;A(G)(H*1),H;A(H)(G*1),H;V$-8,H;A	H,H;A	72a,M;A(M)(G*1),J;A(H)(G*1),G;A	G,60a;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn2485(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a3;B	32(G),F;K	D,D;S	a1
A	l1+12(FP),D
V$8,D;A$2,(F)(D*1);B	G,F;R	a5;a1:A	D,68a;A	76a,H;B(F)(H*1),M;AY-101(M),F;l	F,$-103;AD	a2;B	G,D;A$3,J;A$9431720,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),H;A	68a,J;C	24(J),M;r	M,H;E(H),H;B	64(D),M;l	M,H;w	a9;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;l	N,H;S	a8;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
I	40(G),$0;S	a3;B	G,F;R	a5;a2:A	60a,J;A	D,F;B	G,D;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn2658(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),H;A	68a,J;C	24(J),M;r	M,H;E(H),H;B	64(D),M;l	M,H;w	a7;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;l	N,H;S	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
f
a4:B	32(G),D
A	l1+12(FP),F
V$8,F;A$3,(D)(F*1);B	G,F;a5:A	64a,D;A	D,80(F)
f
a6:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn25005(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	20(G),H;U(H)(F*1),N;AE$0,N;AC	a0;A$23,D;R	a7;a0:C	204(J),N;U(N)(F*1),N;AE$0,N;AC	a1;W	D,D;R	a7;a1:C	16(G),N;A(N)(F*1),T;K	T,T;S	a2;W	D,D;R	a7;a2:
B	D,m+0(FP)
A	H,76a;A	N,72a;C	1075(J),T;U(T)(F*1),T;AE$6,T;AC	a5
A	G,l1+12(FP)
C	2064(J),T;A(T)(F*1),T;K	T,T;Y	a3;V$4,T;A(T)(F*1),T;K	T,T;AO	a5;B	·_consts+1240(SB),T;A(F)(T*1),F;K	F,F;AM	a4;R	a5;a3:B	·_consts+1240(SB),T;A(F)(T*1),F;K	F,F;AO	a5;a4:
A	J,l0+8(FP)
A$8828780,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn24496(SB)
B	m+0(FP),D
I	40(D),$0;S	aa
A	l1+12(FP),G
A	l0+8(FP),J
a5:C	16(G),M;A	M,60a;A	J,F;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn25007(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	aa;K	D,D;S	a6;W	D,D;R	a7;a6:B	32(F),G;A	76a,H;U(H)(G*1),M;AQ$1,M;z	DIB,(G)(H*1);A	72a,H;A(H)(G*1),H;K	H,H;Y	a7;A	D,56a;R	a9;a7:
A D,r0+16(FP)
f
a8:B	D,F;A	M,H;a9:A	H,64a;A	H,M;A(G)(M*1),G;A	G,68a;C	4(H),J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn25153(SB)
B	m+0(FP),D
I	40(D),$0;S	aa;B	32(D),H;r	·_consts+1208(SB),H;E(H),H;B	64(D),M;l	M,H;w	ac;B	56(D),M;AB$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),J;l	N,J;S	ab;B(F),G;A	64a,J;n$-32;O	G;n$32
B	m+0(FP),D
I	40(D),$0;S	aa;B	32(D),G;A	60a,F;A	F,H;A	68a,M;A	M,(G)(H*1);K	M,M;S	a8;A	56a,D;R	a7;aa:W	D,D
A D,r0+16(FP)
f
ab:B	N,D;B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);AR	D,D

TEXT ·Fn25072(SB),$80-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,N;v	M,H;I	H,$65536;AN	a0;O Hp28(SB);R	ag;a0:B	32(D),H;C-16(N),M;A	M,80(D);r	·_consts+1200(SB),H;E(H),H;B	64(D),T;l	T,H;w	af;B	56(D),T;AB$4,H;B(H)(T*1),L;B	8(H)(T*1),F;B	Ty3(SB),H;l	L,H;S	ae
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,68a;A	M,60a;B(F),H;A$1,J;A$120,G;n$-32;O	H;n$32
B	m+0(FP),H
I	40(H),$0;S	a9;K	D,D;S	a1;B	32(H),F;A$27,D;R	a6;a1:
A	l1+12(FP),J
A$8746156,G;A	D,M;B	H,D;A$16417,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn25190(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a9;B	32(F),H;K	D,D;Y	a2;B	H,F;A$27,D
B	m+0(FP),H
R	a6;a2:B	·_consts+1200(SB),M;r	M,H;E(H),H;B	64(F),M;l	M,H;w	ad;B	56(F),M;AB$4,H;B(H)(M*1),D;B	8(H)(M*1),H;B	Ty3(SB),J;l	D,J;S	ac;B(H),M;B	F,D;A$1,J;A$24,G;B	H,F;n$-32;O	M;n$32
B	m+0(FP),H
I	40(H),$0;S	a9;K	D,D;S	a3;B	32(H),F;R	a5;a3:
A	l0+8(FP),J
A$8398560,G;A	D,M;B	H,D;A$16418,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn24522(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a9;B	32(F),H;K	D,D;S	a4;B	H,F;W	D,D
B	m+0(FP),H
R	a6;a4:B	H,F
B	m+0(FP),H
a5:A$27,D;a6:
A	l0+8(FP),J
K	J,J;Y	ab;C	1075(J),N;U(F)(N*1),N;AE$6,N;AC	ab;C	2064(J),N;A(F)(N*1),N;K	N,N;Y	a7;V$4,N;A(F)(N*1),N;K	N,N;AO	ab;B	·_consts+1248(SB),N;A(F)(N*1),N;K	N,N;AM	a8;R	ab;a7:B	·_consts+1248(SB),N;A(F)(N*1),N;K	N,N;AO	ab;a8:A	D,64a;A	60a,M;A	M,N;A	D,(F)(N*1);B	H,D;A$9104173,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn24499(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:W	D,D
A D,r0+16(FP)
f
aa:A	64a,D;B	F,H;ab:A	68a,G;A	G,80(H)
A D,r0+16(FP)
f
ac:B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	L,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);af:O	Tbnd(SB);ag:AR	D,D;R	ag

TEXT ·Fn25205(SB),$56-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;A(H)(F*1),H;K	H,H;Y	a1;C	16(J),M;A(M)(F*1),M;K	M,M;Y	a0;A	G,N;A(N)(F*1),N;K	N,N;Y	a3;A	H,T;U(T)(F*1),T;K	T,T;Y	as;C	1(H),L;R	av;a0:W	D,D;R	a2;a1:W	D,D;a2:
A D,r0+16(FP)
f
a3:C	16(G),N;A(N)(F*1),N;K	N,N;Y	a4;A	M,T;U(T)(F*1),T;K	T,T;Y	a6;s	M;R	aq;a4:V$38,G;U(F)(G*1),G;AE$0,G;AC	a5;W	D,D;R	a2;a5:A$1,D;R	a2;a6:A	N,M;U(M)(F*1),M;K	M,M;AT	DIB;U	DIB,M;a7:K	M,M;Y	aj;C	38(G),M;U(F)(M*1),N;C	38(J),T;U(T)(F*1),L;W	L,N;AE$0,N;AF	a8;C	36(J),H;g(F)(H*1),H;C	36(G),M;g(F)(M*1),M;I	M,H;Y	ac;W	D,D;R	a2;a8:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,44a;A	T,40a;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn24954(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	ai;K	D,D;Y	ah;B	32(G),G;A	40a,F;U(G)(F*1),F;AE$0,F;AC	a9
A	l0+8(FP),F
C	36(F),J;g(G)(J*1),J;C	28(D),H;g(G)(H*1),H;I	H,J;Y	aa;W	D,D;R	a2;a9:
A	l0+8(FP),F
aa:A	44a,J;U(G)(J*1),J;AE$0,J;AF	ab;A	F,J;B	G,F
A	l1+12(FP),G
R	ac;ab:
A	l1+12(FP),J
C	36(J),H;g(G)(H*1),H;C	28(D),M;g(G)(M*1),M;I	M,H;S	ag;B	G,D;A	J,G;A	F,J;B	D,F;ac:V$20,J;A(J)(F*1),J;K	J,J;S	ad;A$9844351,J;ad:V$20,G;A(G)(F*1),G;K	G,G;S	ae;A$9844351,G;ae:K	J,J;Y	af;K	G,G;Y	af;A	J,H;U(H)(F*1),H;K	H,H;Y	al;s	J;R	an;af:AQ	G,J;K	J,J;AT	CL;U	CL,G;R	ak;ag:W	D,D;R	a2;ah:W	D,D;R	a2;ai:W	D,D
A D,r0+16(FP)
f
aj:W	D,D;R	a2;ak:K	G,G;S	a5;W	D,D;R	a2;al:A	G,J;U(J)(F*1),F;K	F,F;AT	DL;U	DL,G;R	ak;am:s	J;an:B	·_consts+1256(SB),M;V	M,H;U(H)(F*1),H;A	G,N;U(N)(F*1),N;V	N,M;U(F)(M*1),M;I	M,H;S	ao;A	J,H;U(H)(F*1),H;s	G;K	H,H;S	am;R	al;ao:W	G,G;R	ak;ap:s	M;aq:B	·_consts+1256(SB),L;V	L,T;U(T)(F*1),T;A	N,Q;U(Q)(F*1),Q;V	Q,L;U(L)(F*1),L;I	L,T;S	ar;A	M,T;U(T)(F*1),T;s	N;K	T,T;S	ap;R	a6;ar:W	M,M;R	a7;as:A	N,N;U(N)(F*1),N;K	N,N;AT	R8B;U	R8B,N;at:K	N,N;S	a3;W	D,D;R	a2;au:s	L;av:B	·_consts+1256(SB),Q;V	Q,T;U(T)(F*1),T;A	N,X;U(X)(F*1),X;V	X,Q;U(Q)(F*1),Q;I	Q,T;S	aw;A	L,T;U(T)(F*1),T;s	N;K	T,T;S	au;R	as;aw:W	N,N;R	at

TEXT ·Fn25213(SB),$96-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
B	32(D),F;A	80(D),L;C-16(L),Q;A	Q,80(D);A	T,T;A$0,(F)(T*1);C	4(N),Q;A(Q)(F*1),Q;K	Q,Q;S	a0;W	Q,Q;R	a4;a0:C	8(N),X;A(X)(F*1),X;K	X,X;Y	a1;W	Q,Q;R	a4;a1:C	16(N),X;A(X)(F*1),X;C	20(N),Z;A(Z)(F*1),Z;I	Z,X;w	a2;W	Q,Q;R	a4;a2:AC	a3;A$1,Q;R	a4;a3:C	12(Q),X;A(X)(F*1),X;V$4,Q;A(Q)(F*1),Q;I	Q,X;Aq	R11B;U	R11B,Q;a4:K	Q,Q;Y	a5;A$81,G;R	ag;a5:C	8(J),Q;B(F)(Q*1),X;Aa	X,X;AW	a7;A$4294967295,Z;l	X,Z;w	a6;A$-1,Z;R	a8;a6:I	X,$-1;A$-1,Z;Ag	X,Z;R	a8;a7:W	Z,Z;a8:
B	D,m+0(FP)
A	L,60a;I	H,Z;Ak	Z,H;K	H,H;S	a9;W	X,X;R	ae;a9:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,l4+24(FP)
B	T,80a;A	Q,76a;A	H,64a;C	16(J),X;A	X,72a;A(X)(F*1),Z;W	d,d;R	ab;aa:B	F,D
A	l0+8(FP),J
A	l2+16(FP),M
A	Q,d;B	N,F;A	L,Z
A	l4+24(FP),N
A	60a,L;ab:A	d,68a;C(J)(Z*1),T;C	20(T),T;A	T,T;U(T)(F*1),T;C(M)(d*1),Q;A	Q,Q;U(Q)(F*1),Q;W	Q,T;C-5(L),Q;z	R9B,(F)(Q*1);C-5(L),G;C-4(L),H;A	N,J;A$1,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn24281(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	ah;B	32(F),N;K	D,D;S	ac;A	72a,T;A(T)(N*1),L;s	L;k$3,L;A	L,(N)(T*1);A	68a,Q;s	Q;A	64a,X;I	X,Q;S	aa;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
B	80a,T;A	76a,Q;B	N,F;R	ae;ac:A	68a,H;K	H,H;S	ad;A	60a,L;A	D,G;B	F,D;R	ag;ad:I	D,$81;S	af;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
B	80a,T;A	76a,Q;A	H,X;B	N,F;ae:A	X,(F)(T*1);A	X,H;SUBQ	H,(F)(Q*1);A$9052967,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·Fn25220(SB)
B	m+0(FP),F
I	40(F),$0;S	ah;B	F,D;A	60a,L;W	G,G;R	ag;af:A	60a,L;A	D,G;B	F,D;ag:A	L,80(D);A	G,D
A D,r0+32(FP)
f
ah:W	D,D
A D,r0+32(FP)
f

TEXT ·Fn25220(SB),$64-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-32(F),H;B	32(D),N;A	H,80(D);K	G,G;Y	a4;C	1075(G),T;U(N)(T*1),T;AE$6,T;AC	a4;C	2064(G),T;A(T)(N*1),T;K	T,T;Y	a0;V$4,T;A(T)(N*1),T;K	T,T;AO	a4;B	·_consts+1264(SB),T;A(N)(T*1),T;K	T,T;AM	a1;R	a4;a0:B	·_consts+1264(SB),T;A(N)(T*1),T;K	T,T;AO	a4;a1:C	24(J),T;U(N)(T*1),T;A	T,L;k$15,T;I	T,$10;AD	a2;B	·_consts+1272(SB),Q;C(Q)(T*4),T;A	T,T;A(T)(N*1),T;R	a3;a2:A$9335120,T;a3:
B	D,m+0(FP)
A	F,52a;C	8(J),Q;B(Q)(N*1),Q;A	J,X;B(N)(X*1),X;C-8(F),Z;A	Z,Z;B	X,(N)(Z*1);C-16(F),Z;A	Z,Z;SUBQ	Q,X;B	X,(N)(Z*1);C-28(F),Q;A	T,(N)(Q*1);A	H,T;A	M,(N)(T*1);V$-24,F;y	R10B,T;K	T,T;A$9844351,T;A$9249492,L;As	L,T;A	T,(N)(F*1);A	G,J;A$9160510,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn24502(SB)
B	m+0(FP),F
I	40(F),$0;S	a5;B	F,D;A	52a,F;a4:A	F,80(D)
f
a5:
f

TEXT ·Fn25292(SB),$104-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),N;C-16(N),T;A	T,80(D);C	40(J),L;A(L)(F*1),L;K	M,M;AN	a0;W	J,J;R	a7;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	N,76a;A	T,92a;A	L,84a;C	8(L),T;A(T)(F*1),T;C	32(T),Q;V$4,L;A(L)(F*1),J;V$36,T;A(T)(F*1),T;A	T,88a;V$-4,N;A(Q)(F*1),F;A	F,72a;A	M,H;A	G,M;A	T,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn24312(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a2;B	32(F),N;A	88a,J;K	J,J;Y	a4;C	1075(J),T;U(N)(T*1),T;AE$6,T;AC	a4;C	2064(J),T;A(T)(N*1),T;K	T,T;Y	a1;V$4,T;A(T)(N*1),T;K	T,T;AO	a4;a1:A	84a,G;A	G,T;A(T)(N*1),T;V$8,T;A(T)(N*1),T;K	T,T;AO	a4;A	D,80a;A	92a,H;A	H,T
A	l2+16(FP),L
A	L,(N)(T*1);A	76a,T;C-12(T),L;A	D,(N)(L*1);C-4(T),L;A(L)(N*1),L;V$-8,T;A	L,(N)(T*1);B	F,D;A$8441313,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn24491(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:W	D,D
A D,r0+24(FP)
f
a3:B	32(F),N;A	80a,D;a4:
A	l0+8(FP),G
V$28,G;k$-16,(N)(G*1);A	72a,J;V$12,J;A	D,(N)(J*1);K	D,D;Y	a6;I	D,$81;Y	a5;B	F,D;A	76a,N;A$-1,J;R	a7;a5:AQ$10,(N)(G*1);B	F,D;A	76a,N;A$-1,J;R	a7;a6:A	76a,G;C-4(G),J;A(N)(J*1),J;B	F,D;A	G,N;a7:A	N,80(D);A	J,D
A D,r0+24(FP)
f

TEXT ·Fn25514(SB),$104-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;C-16(N),T;A	T,80(D);C	1320(J),T;A	T,92a;A(T)(F*1),L;K	L,L;S	a0;C	1324(J),L;A(L)(F*1),L;K	L,L;Y	a8;a0:
B	D,m+0(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,68a;V$-4,N;A	N,88a;A	H,(F)(N*1);W	J,J;A	J,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn37964(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a6;K	D,D;AN	a1;B	F,D;A	68a,N;A$-901,G;R	a9;a1:
A	l0+8(FP),J
V$1332,J;A	J,80a;C	1(D),G;A	G,76a;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn25565(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;K	D,D;S	a2;B	F,D;A	68a,N;A$-901,G;R	a9;a2:A	D,84a;B	32(F),N;A	88a,T
A	l3+20(FP),H
A	H,(N)(T*1);A	D,J;A	76a,G
A	l2+16(FP),M
B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn37964(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a6;K	D,D;AW	a5;B	32(F),T
A	l0+8(FP),J
C	1324(J),L;A(L)(T*1),L;K	L,L;Y	a3;C	1352(J),Q;B	64(F),X;E	L,L;A(T)(Q*1),N;l	X,L;w	ad;B	56(F),T;AB$4,L;B(L)(T*1),Q;B	8(L)(T*1),T;B	Ty10(SB),L;l	Q,L;S	ac;B(T),L
A	l1+12(FP),G
A	84a,M;A	D,H;B	F,D;B	T,F;n$-32;O	L;n$32
B	m+0(FP),T
I	40(T),$0;S	a6;R	a4;a3:C	1352(J),N;A	92a,L;r	T,L;E(L),L;B	64(F),Q;A(T)(N*1),H;l	Q,L;w	ab;B	56(F),N;AB$4,L;B(L)(N*1),T;B	8(L)(N*1),N;B	Ty7(SB),L;l	T,L;S	aa;B(N),T;A	84a,G;A	D,M;B	F,D;B	N,F;n$-32;O	T;n$32
B	m+0(FP),N
I	40(N),$0;S	a6;B	N,T;a4:A	D,72a;B	T,D;A	80a,J;A	84a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn25566(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;A	72a,G;K	G,G;A$0,G;A$-902,J;t	J,G;B	F,D;A	68a,N;R	a9;a5:B	F,D;A	80a,J;A	84a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn25566(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:W	D,D
A D,r0+24(FP)
f
a7:B	F,D;A	68a,N;W	G,G;R	a9;a8:W	G,G;a9:A	N,80(D);A	G,D
A D,r0+24(FP)
f
aa:B	T,D;B	L,J;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	Q,D;B	L,J;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);AR	D,D

TEXT ·Fn25828(SB),$72-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),T;A	96(D),L;A	T,Q;v	L,T;B	32(D),L;I	T,$65536;AN	a0;O Hp28(SB);R	ag;a0:
B	D,m+0(FP)
C-32(Q),T;A	T,80(D);K	M,M;AW	a1;K	H,H;AO	a1;K	N,N;Y	a1;K	M,M;A$1,T;t	G,T;K	T,T;S	a2;a1:A$9107783,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn25806(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;O Hp28(SB);R	af;a2:A	M,T;W$2147483647,M;I	H,M;w	a3;B	D,H;W	D,D;R	ac;a3:C(H)(T*1),M;A	N,Q;A	M,X;IMULQ	X,Q;Aj$32,Q;K	Q,Q;Y	a4;B	D,H;W	D,D;R	ac;a4:
A	G,l1+12(FP)
A	T,60a
A	H,l3+20(FP)
A	N,l4+24(FP)
AZ	N,M;K	J,J;Y	a5;C	756(J),Q;A(L)(Q*1),L;K	L,L;S	a6;a5:A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),H
R	a8;a6:B	64(D),Q;E	L,L;l	Q,L;w	ae;B	56(D),Q;AB$4,L;B(Q)(L*1),X;B	8(Q)(L*1),F;B	Ty3(SB),L;l	X,L;S	ad;B(F),H;A	M,G;n$-24;O	H;n$24
B	m+0(FP),H
I	40(H),$0;Y	a8;a7:W	D,D
A D,r0+32(FP)
f
a8:K	D,D;S	a9;W	D,D;R	ac;a9:A	D,56a;A	60a,M;K	M,M;S	aa
A	l4+24(FP),F
W	M,M;R	ab;aa:
A	l4+24(FP),F
AZ	F,M;K	M,M;Y	ab;A	M,52a;A	D,J
A	l1+12(FP),G
B	H,D;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	56a,D
A	l4+24(FP),F
B	m+0(FP),H
A	52a,M;ab:
A	l3+20(FP),N
AZ	N,F;K	F,F;Y	ac;C(M)(D*1),J;B	H,D;W	G,G;A	F,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB);A	56a,D
B	m+0(FP),H
ac:V$32,80(H)
A D,r0+32(FP)
f
ad:B	X,D;B	L,J;B	Ty1(SB),G;O	Tsig(SB);ae:O	Tbnd(SB);af:R	af;ag:R	ag

TEXT ·Fn2587(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AK	AL,(D);A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn2638(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a0;K	D,D;Y	a2;A	D,60a;B	32(G),F;B	·_consts+144(SB),H
A	l0+8(FP),M
V	M,H;A(F)(H*1),F;K	F,F;A$65535,J;A$65534,F;t	F,J;A	D,F;B	G,D;A	F,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn2646(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),F
A	l0+8(FP),H
V$4,H;A	H,68a;A(H)(F*1),J;A	60a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn2646(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),F
A	l0+8(FP),H
V$8,H;A	H,64a;A(H)(F*1),J;A	60a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn2646(SB)
B	m+0(FP),D
I	40(D),$0;S	a0
A	l0+8(FP),J
A	60a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn2586(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),H;A	64a,M;A(M)(H*1),N;K	N,N;AO	a1;A	68a,T;A(T)(H*1),L;W	G,G;R	a6;a0:
f
a1:A	60a,J;C	24(J),M;r	M,H;E(H),H;B	64(D),M;l	M,H;w	a4;B	56(D),M;AB$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),H;l	N,H;S	a3;B(F),G;n$-24;O	G;n$24
B	m+0(FP),G
I	40(G),$0;S	a0;a2:
f
a3:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);a4:O	Tbnd(SB);a5:A	Q,G;a6:K	L,L;AO	ab;A	G,56a;W	F,F;W	J,J;R	a8;a7:A	52a,J;V$4,J;A	56a,G;A	N,T;A	M,F;A	64a,M;a8:A	J,52a;A	F,48a;B	·_consts+144(SB),N
A	l0+8(FP),L
V	L,N;A(H)(N*1),N;K	N,N;Y	a9;B	·_consts+152(SB),F;V	L,F;A(F)(H*1),F;C(F)(G*4),F;A	F,F;A(F)(H*1),F;V	J,F;A	F,F;A(F)(H*1),J;A	60a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn2647(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),H;R	aa;a9:A	L,M;A(M)(H*1),M;C(M)(G*4),M;A	M,M;A(M)(H*1),M;V	M,F;A	F,F;U(H)(F*1),J;A	60a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn2645(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),H;aa:A	48a,M;s	M;A	68a,N;A(H)(N*1),T;I	T,M;AM	a7;A	64a,M;A(H)(M*1),Q;A	56a,G;A	Q,N;A	T,L;A	68a,T;ab:C	1(G),Q;I	N,Q;AM	a5;R	a1

TEXT ·Fn26037(SB),$112-12
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	8(J),F;A	F,92a;A(F)(G*1),H;K	H,H;Y	a0;W	H,H;R	ar;a0:C	464(J),H;A(H)(G*1),H;K	H,H;Y	a7;A	80(D),M;A	96(D),N;A	M,T;v	N,M;I	M,$65536;AW	a6;A	H,76a;C-32(T),M;A	M,80(D);C	160(H),M;A(G)(M*1),M;K	M,M;Y	a2;A	M,60a;A	M,N;A(G)(N*1),G;K	G,G;Y	a1;A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn25935(SB)
B	m+0(FP),D
A	60a,M;a1:C	144(M),J;B D,(j);A J,8a;O ·gcasmFwdFn25955(SB)
B	m+0(FP),D
A	60a,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	92a,F
A	l0+8(FP),J
A	76a,H;a2:C	12(H),M;A(G)(M*1),M;K	M,M;Y	a4;C	48(H),M;A(G)(M*1),N;K	N,N;Y	a3;A	M,88a;C	24(H),F;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB);A	76a,G;V$28,G
B	m+0(FP),D
r	32(D),G;A(G),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB);A	76a,G;V$32,G
B	m+0(FP),D
r	32(D),G;A(G),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	92a,F
A	l0+8(FP),J
A	76a,H;A	88a,M;a3:A$0,(G)(M*1);C	40(H),M;B$0,(G)(M*1);C	32(H),M;B$0,(G)(M*1);C	24(H),M;B$0,(G)(M*1);a4:C	60(H),M;A(G)(M*1),N;K	N,N;Y	a5;A	M,88a;C	52(H),F;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	76a,H;A	88a,M;a5:A$0,(G)(M*1);C	52(H),F;B$0,(G)(F*1);C	68(H),J;B D,(j);A J,8a;O ·gcasmFwdFn25955(SB);A	76a,J;V$136,J
B	m+0(FP),D
B D,(j);A J,8a;O ·gcasmFwdFn25955(SB);A	76a,J;V$144,J
B	m+0(FP),D
B D,(j);A J,8a;O ·gcasmFwdFn25955(SB)
B	m+0(FP),D
B	32(D),G;A	76a,F;C	156(F),H;A(H)(G*1),M;K	M,M;Y	an;A	H,88a;A$20,J;W	M,M;R	ap;a6:O Hp28(SB);R	am;a7:C	468(J),H;A(H)(G*1),H;K	H,H;Y	ae;A	80(D),M;A	96(D),N;A	M,T;v	N,M;I	M,$65536;AW	ad;A	H,72a;C-32(T),M;A	M,80(D);C	160(H),M;A(G)(M*1),M;K	M,M;Y	a9;A	M,56a;A	M,N;A(G)(N*1),G;K	G,G;Y	a8;A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn25935(SB)
B	m+0(FP),D
A	56a,M;a8:C	144(M),J;B D,(j);A J,8a;O ·gcasmFwdFn25955(SB)
B	m+0(FP),D
A	56a,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	92a,F
A	l0+8(FP),J
A	72a,H;a9:C	12(H),M;A(G)(M*1),M;K	M,M;Y	ab;C	48(H),M;A(G)(M*1),N;K	N,N;Y	aa;A	M,88a;C	24(H),F;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB);A	72a,G;V$28,G
B	m+0(FP),D
r	32(D),G;A(G),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB);A	72a,G;V$32,G
B	m+0(FP),D
r	32(D),G;A(G),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	92a,F
A	l0+8(FP),J
A	72a,H;A	88a,M;aa:A$0,(G)(M*1);C	40(H),M;B$0,(G)(M*1);C	32(H),M;B$0,(G)(M*1);C	24(H),M;B$0,(G)(M*1);ab:C	60(H),M;A(G)(M*1),N;K	N,N;Y	ac;A	M,88a;C	52(H),F;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	72a,H;A	88a,M;ac:A$0,(G)(M*1);C	52(H),F;B$0,(G)(F*1);C	68(H),J;B D,(j);A J,8a;O ·gcasmFwdFn25955(SB);A	72a,J;V$136,J
B	m+0(FP),D
B D,(j);A J,8a;O ·gcasmFwdFn25955(SB);A	72a,J;V$144,J
B	m+0(FP),D
B D,(j);A J,8a;O ·gcasmFwdFn25955(SB)
B	m+0(FP),D
B	32(D),G;A	72a,F;C	156(F),H;A(H)(G*1),M;K	M,M;Y	aj;A	H,88a;A$20,J;W	M,M;R	al;ad:O Hp28(SB);R	ai;ae:A	J,H;A(G)(H*1),M;K	M,M;Y	af;B	H,96a;A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	92a,F
A	l0+8(FP),J
B	96a,H;af:B$0,(G)(F*1);B$0,(G)(H*1);C	16(J),F;A	F,F;A(G)(F*1),H;K	H,H;Y	ag;B	F,96a;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	96a,F
A	l0+8(FP),J
ag:C	24(J),H;B$0,(G)(H*1);B$0,(G)(F*1);C	476(J),F;A	F,F;A(G)(F*1),H;K	H,H;Y	ah;B	F,96a;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	96a,F
A	l0+8(FP),J
ah:C	484(J),H;B$0,(G)(H*1);B$0,(G)(F*1);B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
f
ai:R	ai;aj:V$152,F;A	F,88a;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	88a,F;B$0,(G)(F*1);A	72a,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;V$32,80(D);A	92a,F
A	l0+8(FP),J
R	ae;ak:A	40a,J;V$28,J;A	F,M;A	72a,F;al:A	J,40a;A	M,80a;V$152,F;A(G)(F*1),G;V	G,J;B D,(j);A J,8a;O ·gcasmFwdFn25955(SB)
B	m+0(FP),D
B	32(D),G;A	80a,F;s	F;A	88a,H;A(H)(G*1),M;I	M,F;AD	ak;A	72a,F;R	aj;am:R	am;an:V$152,F;A	F,88a;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	88a,F;B$0,(G)(F*1);A	76a,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;V$32,80(D);A	92a,F
A	l0+8(FP),J
R	a7;ao:A	44a,J;V$28,J;A	F,M;A	76a,F;ap:A	J,44a;A	M,84a;V$152,F;A(G)(F*1),G;V	G,J;B D,(j);A J,8a;O ·gcasmFwdFn25955(SB)
B	m+0(FP),D
B	32(D),G;A	84a,F;s	F;A	88a,H;A(H)(G*1),M;I	M,F;AD	ao;A	76a,F;R	an;aq:
A	l0+8(FP),J
A	F,H;A	92a,F;ar:A	H,52a;A	J,M;A	H,N;AA$7,H;V(G)(M*1),H;A	H,64a;C	8(H),M;A(G)(M*1),M;K	M,M;Y	as;A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn25941(SB)
B	m+0(FP),D
I	40(D),$0;S	ax;B	32(D),G;A	92a,F
A	l0+8(FP),J
A	64a,H;A	52a,N;as:C	12(H),M;A(G)(M*1),M;A	M,68a;C	8(M),T;A	T,88a;A(G)(T*1),L;K	L,L;Y	at;W	L,L;W	Q,Q;R	b0;at:A	M,L;A(G)(L*1),Q;K	Q,Q;Y	au;B	L,96a;A	Q,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	68a,M;A	88a,T;B	96a,L;au:B$0,(G)(T*1);B$0,(G)(L*1);A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	64a,F;V$16,F;A	F,F;B	F,96a;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	96a,F;B$0,(G)(F*1);A	64a,F;C	64(F),H;A	H,H;A(H)(G*1),J;K	J,J;Y	av;B	H,96a;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	64a,F;B	96a,H;av:C	72(F),M;B$0,(G)(M*1);B$0,(G)(H*1);C	112(F),H;A	H,H;A(G)(H*1),J;K	J,J;Y	aw;B	H,96a;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	64a,F;B	96a,H;aw:V$120,F;B$0,(G)(F*1);B$0,(G)(H*1);A	52a,F;s	F;A	92a,H;A(G)(H*1),M;I	M,F;AD	aq;R	ay;ax:
f
ay:A	H,F
A	l0+8(FP),J
R	a0;az:A	48a,L;V$12,L;A	68a,M;A	F,Q;b0:A	L,48a;A	Q,36a;A	M,F;A(G)(F*1),F;V	L,F;A	F,F;B	F,96a;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	96a,F;B$0,(G)(F*1);A	36a,F;s	F;A	88a,H;A(H)(G*1),M;I	M,F;AD	az;A	92a,F
A	l0+8(FP),J
A	64a,H;A	68a,M;A	52a,N;A	88a,T;R	at

TEXT ·Fn26041(SB),$144-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,104a;C-16(F),H;A	H,80(D);A	G,H;k$-2,G;I	H,$1;AT	R8B;U	R8B,N;I	G,$6;AT	CL;U	CL,G;AQ	G,N;K	N,N;Y	a0;A$24779825,G;R	a2;a0:I	H,$2;S	a1;A$24779820,G;R	a2;a1:I	H,$3;A$24779856,G;A$24779840,N;Ak	N,G;a2:
B	D,m+0(FP)
A	G,72a;A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	D,100a
B	m+0(FP),G
B	32(G),F;W	J,J;R	a4;a3:C	1(M),J;a4:A	J,68a
A	l0+8(FP),H
V$348,H;A(H)(F*1),J;A	J,84a;C	504(J),H;A(F)(H*1),F;B	F,120a;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn26029(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Y	af;A	D,96a;A	D,H;A	84a,M;V$472,M;A	M,116a;g(M)(F*1),N;s	N;AG	N,(F)(H*1);AG	N,(F)(M*1);B	120a,H;A(H)(F*1),H;C	52(D),M;A	100a,N;s	N;A	N,(F)(M*1);C	48(D),M;A	72a,N;A	N,(F)(M*1);C	2(D),M;A	H,(F)(M*1);B	G,D;A$16,J;B D,(j);A J,8a;O ·gcasmFwdFn25953(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Y	a7;A	D,88a;C	8(D),H;A	H,112a;B$0,(F)(H*1);A	D,H;B	H,120a;B$0,(F)(H*1);A	D,J;A$1,M;B	G,D;A$12,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn26028(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a5;B	F,G;A	88a,D;B	H,F;R	a8;a5:A	112a,G;A(G)(H*1),M;K	M,M;Y	a6;W	D,D;W	J,J;R	as;a6:B	F,D;A	88a,J;B D,(j);A J,8a;O ·gcasmFwdFn26031(SB)
B	m+0(FP),D
A	88a,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;B	D,G;a7:W	D,D;a8:A	96a,J;C	12(J),H;A	D,(F)(H*1);K	D,D;Y	ae;A	H,112a;C	36(J),H;A	68a,N;A	N,(F)(H*1);V$64,J;B	G,D;A$4,G;A	G,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn26028(SB);E 24a,D;K	D,D;S	a9
B	m+0(FP),D
B	32(D),G;R	ab;a9:A	96a,J;V$112,J
B	m+0(FP),D
A$8,G;A$4,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn26028(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	aa;B	F,G;A	96a,D;B	H,F;R	ag;aa:B	F,D;B	H,G;ab:A	112a,F;A(G)(F*1),J;K	J,J;S	ac;B	D,G;A	96a,J;R	ae;ac:A	J,76a;C	8(J),F;A(G)(F*1),H;K	H,H;Y	ad;A	F,112a;W	H,H;W	M,M;R	aq;ad:B D,(j);A J,8a;O ·gcasmFwdFn26031(SB)
B	m+0(FP),D
A	76a,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),G
A	96a,J;ae:V$64,J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn26031(SB)
B	m+0(FP),D
B	32(D),G;A	116a,F;g(F)(G*1),H;AH	H;AG	H,(G)(F*1);A	84a,J;B D,(j);A J,8a;O ·gcasmFwdFn26030(SB)
B	m+0(FP),D
B	32(D),F;B	D,G;af:W	D,D;ag:K	D,D;Y	an
A	l0+8(FP),H
A	H,M;A(F)(M*1),M;C	8(D),N;A	N,N;A$0,(F)(N*1);I	M,$1;w	ah;A$15,J;R	am;ah:A	D,80a;B	N,120a;B	G,D;A$48,J;B D,(j);A J,8a;O ·gcasmFwdFn25953(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;S	ai;W	D,D;R	al;ai:A	D,92a;C	24(D),H;B$0,(F)(H*1);C	16(D),H;B$0,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$0,(F)(H*1);C	44(D),H;A$16704,(F)(H*1);C	40(D),H;A$16705,(F)(H*1);C	36(D),H;A$16706,(F)(H*1);C	32(D),H;A$16707,(F)(H*1);B	G,D;A$984,J;B D,(j);A J,8a;O ·gcasmFwdFn25953(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	92a,J;C	4(J),H;A	D,(F)(H*1);K	D,D;S	aj;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;W	G,G;R	ak;aj:B	F,128a;A	D,J;A$984,M;B	G,D;W	G,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB)
B	m+0(FP),D
B	128a,F;A	92a,G;ak:A	G,D
B	m+0(FP),G
al:B	120a,H;A	D,(F)(H*1);K	D,D;A$26,H;A$0,M;t	M,H;A	80a,D;A	H,J
A	l0+8(FP),H
am:K	J,J;S	ao;C	40(D),M
A	l1+12(FP),N
A	N,(F)(M*1);C	8(D),M;A(F)(M*1),M;C	8(M),T;C	92(H),L;A	L,(F)(T*1);C	352(H),T;A(F)(T*1),T;A	M,M;A	T,(F)(M*1);C	28(H),M;A(F)(M*1),M;C	104(D),T;A	M,(F)(T*1);A	D,M;g(F)(M*1),M
A	l2+16(FP),T
A	T,L;AG	M,(F)(L*1);A	68a,M;K	M,M;S	a3;W	J,J;R	ao;an:A$26,J;ao:A	104a,F;A	F,80(G);A	J,D
A D,r0+24(FP)
f
ap:A	60a,N;V$12,N;A	76a,J;A	N,H;A	F,M;aq:A	H,60a;A	M,108a;A	J,F;A(G)(F*1),G;C(G)(H*1),J;B D,(j);A J,8a;O ·gcasmFwdFn25955(SB)
B	m+0(FP),D
B	32(D),G;A	108a,F;s	F;A	112a,H;A(H)(G*1),M;I	M,F;AD	ap;A	76a,J;R	ad;ar:A	64a,M;V$12,M;A	M,D;B	G,H;A	F,J
B	m+0(FP),F
as:A	D,64a;A	J,56a;B	120a,G;A(H)(G*1),G;C(G)(D*1),J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn25955(SB)
B	m+0(FP),D
B	32(D),G;A	56a,F;s	F;A	112a,H;A(H)(G*1),M;I	M,F;AD	ar;B	D,F;R	a6

TEXT ·Fn26046(SB),$152-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),T;A	T,96a;C-16(T),F;B	32(D),L;A	F,80(D);K	H,H;Y	a1;K	M,M;Y	a0;C	72(G),F;A(L)(F*1),F;C	16(H),Q;K	F,F;Y	ak;C	20(H),F;B$0,(L)(F*1);A	Q,F;C	28(H),X;A	X,(L)(F*1);R	a2;a0:A$29,G;R	b6;a1:C	72(G),F;A(L)(F*1),F;K	F,F;Y	aj;A	J,Q;a2:A	Q,92a;V$-4,T;A	Q,J;A$8651376,G;W	M,M;A$-1,H;A	M,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn26018(SB);E 32a,D;K	D,D;S	ai
B	m+0(FP),D
B	32(D),F;A	92a,H;C	4(H),N;A	N,124a;A(N)(F*1),T;A	T,L;Am	T;I	T,$4;AC	a3;A$26,G;R	a7;a3:C	4(L),T;A	H,Q;A(Q)(F*1),J;C	4(J),X;A(F)(X*1),X;I	X,T;AC	a6;A	T,X;k$1048575,T;C-1048576(T),Z;Aw	Z;K	T,T;A$0,T;t	Z,T;A	T,Z;Am	T;I	T,X;AC	a4;A$26,G;R	a7;a4:B	Q,128a;C(Z)(L*1),G;C	4(G),G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn25954(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a5;A	124a,N;A	D,G;B	H,F
B	m+0(FP),D
A	92a,H;R	a7;a5:B	128a,N;A(N)(H*1),J;A	124a,N;A(N)(H*1),T;B	F,D;B	H,F;A	T,L;a6:B	F,136a;A	J,H;V(F)(H*1),L;A	L,J;A$8864655,G;A$4,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	124a,F;B	136a,H;V$4,(H)(F*1)
B	m+0(FP),D
A	92a,H;A	F,N;W	G,G;B	136a,F;a7:K	G,G;S	ah
A	l1+12(FP),T
C	68(T),L;C	72(T),Q;A(F)(Q*1),M;A(F)(L*1),G;K	M,M;S	a8;W	G,G;R	ad;a8:A(F)(N*1),L;A	L,Q;Am	L;I	M,L;w	a9;A$26,G;R	ad;a9:A	M,84a;C(Q)(M*1),L;A	H,X;A(F)(X*1),J;C	4(J),Z;A(F)(Z*1),Z;I	Z,L;AC	ac;A	L,Q;k$1048575,L;C-1048576(L),Z;Aw	Z;K	L,L;A$0,L;t	Z,L;A	L,Z;Am	L;I	L,Q;AC	aa;A$26,G;R	ad;aa:A	G,108a;B	X,128a;C(Q)(Z*1),G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn25954(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	ab;A	124a,N
A	l1+12(FP),T
A	D,G;B	H,F
B	m+0(FP),D
A	92a,H;R	ad;ab:B	128a,N;A(N)(H*1),J;A	124a,N;A(N)(H*1),L;B	F,D;A	108a,G;A	84a,M;B	H,F;A	L,Q;ac:B	F,136a;A	J,H;V(F)(H*1),Q;A	Q,J;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	124a,F;A	84a,H;B	136a,N;V	H,(N)(F*1)
B	m+0(FP),D
A	92a,H;A	F,N
A	l1+12(FP),T
W	G,G;B	136a,F;ad:K	G,G;S	ag;A	96a,L;C-4(L),Q;A(F)(Q*1),Q;A(F)(N*1),J;v	Q,J;I	J,$8;AC	ae
A	l3+20(FP),J
K	J,J;A$29,G;R	af;ae:A	Q,116a;B D,(j);A J,8a;O ·gcasmFwdFn2322(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	92a,H;A	H,M;A(M)(F*1),M;A(M)(F*1),M;A	116a,N;V	N,M;A	M,M;A	D,(F)(M*1)
A	l3+20(FP),J
K	J,J;B	G,D
A	l1+12(FP),T
A	96a,L;A$0,G;af:Y	b7;K	G,G;S	b7;C	20(J),N;C	8(J),Q;A(F)(Q*1),Q;A(F)(N*1),M;A	M,76a;K	Q,Q;Y	b9;A	J,N;A(F)(N*1),N;R	bi;ag:A	96a,T;R	b6;ah:A	96a,T;R	b6;ai:A	96a,T;A	D,G
B	m+0(FP),D
R	b6;aj:A	J,Q;ak:A	Q,88a;A	80(D),F;A	F,104a;C-16(F),N;A	N,72a;A	N,80(D);K	H,H;Y	al;C	16(H),J;C	28(H),G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn26014(SB)
B	m+0(FP),D
A	104a,F;A	88a,Q;al:C-4(F),M;A	M,120a;A	Q,J;A$8651376,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn26019(SB);E 24a,D;K	D,D;Y	am
B	m+0(FP),F
B	32(F),H
A	l3+20(FP),J
R	aw;am:
B	m+0(FP),D
A	88a,J;A$8426646,G;A$4,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn26017(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	an
A	l3+20(FP),J
R	aw;an:
A	l1+12(FP),M
V$76,M;g(M)(H*1),G;B	F,D;A	88a,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn26022(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	ao
A	l3+20(FP),J
R	aw;ao:
A	l1+12(FP),M
V$78,M;g(M)(H*1),G;B	F,D;A	88a,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn26022(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	ap
A	l3+20(FP),J
R	aw;ap:
A	l1+12(FP),M
V$80,M;g(M)(H*1),G;B	F,D;A	88a,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn26022(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	aq
A	l3+20(FP),J
R	aw;aq:
A	l1+12(FP),N
V$16,N;A(N)(H*1),H;I	H,$1;AT	SIB;U	SIB,G;B	F,D;A	88a,J;A$1,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn26026(SB);E 24a,D;K	D,D;Y	ar
B	m+0(FP),F
B	32(F),H
A	l3+20(FP),J
R	aw;ar:
B	m+0(FP),D
A	88a,J;W	G,G;A$7,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn26026(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	as
A	l3+20(FP),J
R	aw;as:A	104a,M;V$-4,M;A(M)(H*1),G;B	F,D;A	88a,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn26020(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	at
A	l3+20(FP),J
R	aw;at:
A	l3+20(FP),J
K	J,J;Y	av;B	F,D
A	l0+8(FP),G
A	l2+16(FP),M
W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn26049(SB);E 24a,D
B	m+0(FP),F
B	32(F),N;K	D,D;Y	au
A	l3+20(FP),J
B	N,H;R	aw;au:
A	l3+20(FP),J
B	N,H;av:W	D,D;aw:A	104a,N;A	N,80(F);K	D,D;Y	ax;A	96a,T;A	D,G;B	F,D;R	b6;ax:A	72a,T;A	T,80(F)
A	l1+12(FP),T
C	88(T),L;U(H)(L*1),H;AE$0,H;AC	b4;K	J,J;Y	ay;C	16(J),H;C	28(J),G;B	F,D;A	H,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn26014(SB)
B	m+0(FP),F
ay:B	F,D;A	88a,J;A$8689029,G;A	120a,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn26019(SB);E 24a,D;K	D,D;Y	az
B	m+0(FP),F
A	104a,N;R	b5;az:
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),H
V$92,H;A(H)(F*1),G;A	88a,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn26023(SB);E 16a,D;K	D,D;Y	b0
B	m+0(FP),F
A	104a,N;R	b5;b0:
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),H
V$96,H;A(H)(F*1),G;A	88a,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn26023(SB);E 16a,D;K	D,D;Y	b1
B	m+0(FP),F
A	104a,N;R	b5;b1:
B	m+0(FP),D
B	32(D),F;A	104a,H;V$-4,H;A(H)(F*1),G;A	88a,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn26020(SB);E 16a,D
A	l3+20(FP),J
K	J,J;Y	b2;K	D,D;S	b2
B	m+0(FP),D
A	l0+8(FP),G
A	l2+16(FP),M
W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn26049(SB);E 24a,D;b2:K	D,D;Y	b3
B	m+0(FP),F
A	104a,N;R	b5;b3:
B	m+0(FP),F
A	104a,N;b4:W	D,D;b5:A	N,80(F);A	96a,T;A	D,G;B	F,D;b6:A	T,80(D);A	G,D
A D,r0+24(FP)
f
b7:K	G,G;Y	b8;A	L,T;R	b6;b8:A	T,G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	L,T;A	92a,Q;R	ak;b9:B D,(j);A J,8a;O ·gcasmFwdFn26029(SB);E 16a,D;K	D,D;S	ba
B	m+0(FP),F
A	l3+20(FP),J
A$26,D;R	bg;ba:
B	m+0(FP),F
B	32(F),H
A	l3+20(FP),J
C	36(J),N;U(N)(H*1),T;I	T,$126;w	bb;A$24,D;R	bg;bb:C	8(D),L;A	76a,M;A	M,(H)(L*1);s	T;A	D,L;B	L,128a;z	R9B,(H)(L*1);z	R9B,(H)(N*1)
A	l0+8(FP),N
C	4(N),T;A(T)(H*1),T;C	4(D),L;A	T,(H)(L*1);C	28(J),T;A(T)(H*1),G;B	F,D;A	N,J;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn26017(SB);E 24a,D;K	D,D;Y	bc
B	m+0(FP),F
R	bf;bc:
B	m+0(FP),D
B	32(D),G;B	128a,F;U(F)(G*1),G;bd:A	G,100a
A	l2+16(FP),J
B D,(j);A J,8a;O ·gcasmFwdFn26029(SB);E 16a,D;K	D,D;S	be
B	m+0(FP),F
A	l3+20(FP),J
A$26,D;R	bg;be:
B	m+0(FP),F
B	32(F),H;C	4(D),N;A$0,(H)(N*1);A	D,N;A	100a,T;z	R9B,(H)(N*1);W	D,D;bf:
A	l3+20(FP),J
bg:A	92a,H
A	l1+12(FP),T
A	96a,L;A	D,G;B	F,D;R	b7;bh:AH	Q;V$12,N;bi:C	8(N),X;A	X,X;A(F)(X*1),X;I	X,M;S	bj;A	N,80a;A	Q,112a
A	l0+8(FP),H
A	H,H;A(F)(H*1),H;A(F)(H*1),H;V$4,N;A	N,N;C	28(J),T;A(F)(T*1),G;V(F)(N*1),H;A	H,J;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	bk;B	F,D
A	l3+20(FP),J
A	76a,M;A	80a,N
A	l1+12(FP),T
A	96a,L;A	112a,Q;B	H,F;A	92a,H;bj:I	Q,$1;S	bh;R	b9;bk:A	80a,N;A	N,N;U(N)(H*1),H;K	H,H;Y	bl;B	F,D;A	H,G;R	bd;bl:
A	l3+20(FP),J
A$29,D;R	bg

TEXT ·Fn2609(SB),$0-32
P
B m+0(FP),D
AJ l0+8(FP),X0
AJ l1+16(FP),X1
AJ	·gcf64_4000000000000000(SB),X1;AS	X1,X0;w	a0;Al	X1,X1;R	a9;a0:Al	X2,X2;AS	X0,X2;AF	a1;Al	X4,X4;R	a2;a1:At	X0,X3;Ah	X0,X0;Ah	X3,X0;AJ	·gcf64_4018000000000000(SB),X4;Ah	X0,X4;At	X3,X0;a2:ADDSD	X0,X1;AS	X1,X2;AF	a3;Al	X3,X3;R	a4;a3:At	X1,X3;Ah	X1,X1;Ah	X1,X3;a4:AJ	·gcf64_3ff0000000000000(SB),X1;ADDSD	X0,X1;AS	X1,X2;AF	a5;Al	X5,X5;R	a6;a5:At	X1,X5;Ah	X1,X1;Ah	X1,X5;AJ	·gcf64_4010000000000000(SB),X1;Ah	X1,X5;a6:AJ	·gcf64_bff0000000000000(SB),X1;ADDSD	X0,X1;AS	X1,X2;AF	a7;Al	X2,X2;R	a8;a7:At	X1,X2;Ah	X1,X1;Ah	X1,X2;AJ	·gcf64_4010000000000000(SB),X1;Ah	X1,X2;a8:SUBSD	X5,X3;ADDSD	X3,X4;SUBSD	X2,X4;AJ	·gcf64_3fc5555560000000(SB),X1;Ah	X4,X1;a9:At	X1,X0
AJ X0,r0+24(FP)
f

TEXT ·Fn26134(SB),$96-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);K	M,M;Y	a0;A$24,F;R	a1;a0:A$8,F;a1:B	32(D),H;V	J,F;A	F,F;A(F)(H*1),F;K	M,M;Y	a2;A$16,M;R	a3;a2:W	M,M;a3:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	H,80a;C(M)(J*1),N;A	N,N;C	40(G),T;C	40(J),L;C	140(J),Q;U(H)(Q*1),Q;A(N)(H*1),M;A(T)(H*1),N;A(L)(H*1),T;AE$3,Q;AF	a4;A	M,76a;K	F,F;A$0,L;AV	F,L;R	a9;a4:V	M,M;A	M,48a;V	N,N;V	T,T;K	F,F;A$0,L;AV	F,L;R	a6;a5:C	32(G),F;A(H)(F*1),F;C	32(J),Q;A(H)(Q*1),Q;C(N)(F*2),N;C(T)(Q*2),T;AH	L;a6:K	L,L;Y	a7;K	M,M;Y	a5;A	T,52a;A	N,56a;A	L,60a;A	N,J;A	T,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
B	80a,H;A	48a,M;A	56a,N;A	52a,T;A	60a,L;R	a5;a7:
f
a8:C	32(G),F;C	32(J),Q;V(H)(F*1),N;V(H)(Q*1),T;AH	L;a9:K	L,L;Y	a7;K	M,M;Y	a8;A	T,64a;A	N,68a;A	L,72a;A	N,J;A	T,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
B	80a,H;A	76a,M;A	68a,N;A	64a,T;A	72a,L;R	a8

TEXT ·Fn26135(SB),$96-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);K	M,M;Y	a0;A$28,F;R	a1;a0:A$12,F;a1:B	32(D),H;V	J,F;A	F,F;A(F)(H*1),F;K	M,M;Y	a2;A$20,M;R	a3;a2:A$4,M;a3:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	H,80a;C(M)(J*1),N;A	N,N;C	44(G),T;C	44(J),L;C	140(J),Q;U(H)(Q*1),Q;A(N)(H*1),M;A(T)(H*1),N;A(L)(H*1),T;AE$3,Q;AF	a4;A	M,76a;K	F,F;A$0,L;AV	F,L;R	a9;a4:V	M,M;A	M,48a;V	N,N;V	T,T;K	F,F;A$0,L;AV	F,L;R	a6;a5:C	36(G),F;A(H)(F*1),F;C	36(J),Q;A(H)(Q*1),Q;C(N)(F*2),N;C(T)(Q*2),T;AH	L;a6:K	L,L;Y	a7;K	M,M;Y	a5;A	T,52a;A	N,56a;A	L,60a;A	N,J;A	T,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
B	80a,H;A	48a,M;A	56a,N;A	52a,T;A	60a,L;R	a5;a7:
f
a8:C	36(G),F;C	36(J),Q;V(H)(F*1),N;V(H)(Q*1),T;AH	L;a9:K	L,L;Y	a7;K	M,M;Y	a8;A	T,64a;A	N,68a;A	L,72a;A	N,J;A	T,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
B	80a,H;A	76a,M;A	68a,N;A	64a,T;A	72a,L;R	a8

TEXT ·Fn26136(SB),$96-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);K	M,M;Y	a0;A$28,F;R	a1;a0:A$12,F;a1:B	32(D),H;V	J,F;A	F,F;A(F)(H*1),F;K	M,M;Y	a2;A$20,M;R	a3;a2:A$4,M;a3:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	H,80a;C(M)(J*1),N;A	N,N;C	48(G),T;C	48(J),L;C	140(J),Q;U(H)(Q*1),Q;A(N)(H*1),M;A(T)(H*1),N;A(L)(H*1),T;AE$3,Q;AF	a4;A	M,76a;K	F,F;A$0,L;AV	F,L;R	a9;a4:V	M,M;A	M,48a;V	N,N;V	T,T;K	F,F;A$0,L;AV	F,L;R	a6;a5:C	36(G),F;A(H)(F*1),F;C	36(J),Q;A(H)(Q*1),Q;C(N)(F*2),N;C(T)(Q*2),T;AH	L;a6:K	L,L;Y	a7;K	M,M;Y	a5;A	T,52a;A	N,56a;A	L,60a;A	N,J;A	T,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
B	80a,H;A	48a,M;A	56a,N;A	52a,T;A	60a,L;R	a5;a7:
f
a8:C	36(G),F;C	36(J),Q;V(H)(F*1),N;V(H)(Q*1),T;AH	L;a9:K	L,L;Y	a7;K	M,M;Y	a8;A	T,64a;A	N,68a;A	L,72a;A	N,J;A	T,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
B	80a,H;A	76a,M;A	68a,N;A	64a,T;A	72a,L;R	a8

TEXT ·Fn26200(SB),$104-40
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
E l6+32(FP),L
E l7+36(FP),Q
AK	AL,(D);K	L,L;Y	a0;W	F,F;R	a1;a0:A$4,F;a1:
A	T,l5+28(FP)
B	32(D),L;V	Q,F;A	F,F;V$8,Q;A(Q)(L*1),Q;E	T,X;C(J)(M*4),Z;C	40(Z),Z;A	Z,Z;A(Z)(L*1),Z;r	L,F;A	G,d;B	X,G;AA	G,Q;K	T,T;AU	R9B;A	T,G;AA	G,Z;K	M,M;SETGT	R9B;U	R9B,T;C(J)(T*4),G;C	32(G),G;A	G,G;C(J)(T*4),T;C	16(T),T;A	T,T;A(G)(L*1),G;A(T)(L*1),T;AO	a2;B	·_consts+1280(SB),J;V	d,J;A(J)(L*1),J;V$96,J;A(J)(L*1),J;K	J,J;AU	BL;U	BL,J;R	a3;a2:W	J,J;a3:C	64(d),M;A(M)(L*1),M;V$48,d;A(d)(L*1),d;I	d,M;Y	a4;C(J)(M*1),T;E	J,d;A	G,J;B	d,G;Af	G,T;A	J,G;a4:
B	D,m+0(FP)
A	H,l3+20(FP)
B	L,88a;B	X,80a;A	Q,72a;A	G,76a;A	T,68a;A	Z,52a;E(F),F;AZ	Q,N;A	G,J;B	X,G;A$4,d;AA	G,d;E	d,d;r	d,F;A	T,M;AA	G,M;A	M,48a;C(F)(N*2),F;A	F,64a;A	F,N;A$2,d;R	a6;a5:E	F,F;E	Q,L;r	L,F;AH	d;B	88a,L;a6:K	d,d;Y	a7;K	M,M;Y	a5;A	F,60a;A	d,56a;AA	G,J;AZ	H,J;C(J)(Z*1),G;A	F,J;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
B	80a,G;A	60a,F;A	76a,J
A	l3+20(FP),H
A	48a,M;A	64a,N;A	68a,T;B	88a,L;A	72a,Q;B	G,X;A	52a,Z;A	56a,d;R	a5;a7:C(N)(T*2),D
A	l5+28(FP),G
W	F,F;R	a9;a8:E	N,J;E	Q,H;E	D,M;AY(J)(H*1),N;AY(M)(H*1),D;s	F;a9:I	F,$2;Y	ab;K	G,G;Y	aa;A	N,J;g(L)(J*1),J;A$-8,H;R	ad;aa:A	N,J;U(L)(J*1),J;C-4(N),H;A	H,H;Ac$16843009,J,J;A	J,(L)(H*1);C(T)(N*1),J;C(T)(N*1),H;C-1(H),H;A	H,H;U(L)(H*1),H;A	J,J;Ac$16843009,H,H;A	H,(L)(J*1);R	a8;ab:
f
ac:C(H)(N*1),M;A	M,M;AG	J,(L)(M*1);V$2,H;ad:K	H,H;S	ac;C(N)(T*2),J;C-2(J),J;A	J,J;g(L)(J*1),J;W	H,H;R	af;ae:C(H)(D*1),M;A	M,M;AG	J,(L)(M*1);V$2,H;af:I	H,$8;S	ae;R	a8

TEXT ·Fn2637(SB),$112-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	12(J),H;A(H)(F*1),N;K	N,N;Y	a7
A	J,l0+8(FP)
A	M,l2+16(FP)
C	16(J),N;A	N,84a;A(N)(F*1),T;V	M,T;C	8(J),L;A(L)(F*1),Q;I	Q,T;AW	a0;A	J,H;A(H)(F*1),H;R	a5;a0:C	20(J),X;A(X)(F*1),F;K	F,F;Y	a7
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,80a;A	T,64a;A	L,76a;A	Q,J;A$2,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn2686(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a3;K	D,D;S	a7;B	32(F),N
A	l0+8(FP),T
A	T,T;B	T,88a;A(T)(N*1),J;A	64a,N;C(N)(N*1),M;A	M,72a;B	F,D;A$1,G;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11479(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;K	D,D;Y	a1;B	32(F),N;B	88a,T;A	D,(N)(T*1);A	76a,T;A	72a,L;A	L,(N)(T*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	D,H;B	F,D;B	N,F;A	84a,N;R	a5;a1:B	F,D;A	72a,J;B D,(j);A J,8a;O ·gcasmFwdFn11474(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a3;B	32(G),F;K	D,D;Y	a8;A	D,68a
A	l0+8(FP),H
C	4(H),N;A(N)(F*1),M;B	88a,N;A(N)(F*1),J;K	M,M;Y	a2;A	J,60a;A	D,F;B	G,D;A	J,H;A	F,J;A	H,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),G
A	60a,J;a2:B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Y	a4;a3:
f
a4:B	32(D),F;A	76a,H;A	72a,N;A	N,(F)(H*1);B	88a,H;A	68a,N;A	N,(F)(H*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	84a,N;A	68a,H;a5:K	M,M;Y	a6;B	F,96a;V(F)(N*1),H;A	H,J;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);B	96a,F
A	l0+8(FP),J
A	l2+16(FP),M
A	84a,N;a6:A(F)(N*1),D;V	M,D;A	D,(F)(N*1);C	4(J),G;A(F)(G*1),J;I	J,D;AN	a7;A	D,(F)(G*1);a7:
f
a8:A	80a,D;A$0,(F)(D*1)
f

TEXT ·Fn2667(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
A	80(D),F;A	96(D),H;A	F,N;v	H,F;I	F,$65536;AN	a0;O Hp28(SB);R	ac;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;B	F,72a;C-32(N),H;A	H,80(D);C	24(J),H;A(H)(F*1),H;A	H,64a;V$32,H;A	H,68a;A(H)(F*1),J;W	G,G;A$4096,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB);W	D,D;B	72a,G;R	a2;a1:A	60a,H;V	H,D;B	N,G;a2:I	D,$4095;AM	a6;A	D,60a;A	68a,F;A(G)(F*1),F;A	64a,H;V$28,H;A(G)(H*1),M;C(F)(D*1),J;C-4096(D),G;Aw	G
B	m+0(FP),D
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn2655(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a5;C	1(D),H;B	32(F),N;I	H,$1;AD	a1;A	60a,H;K	H,H;AO	a3;B	F,H;B	N,G;A	60a,D;A	68a,F;R	a7;a3:A	64a,H;C	36(H),M;A(N)(M*1),M;K	M,M;Y	a4
A	l0+8(FP),J
A	J,M;A(M)(N*1),M;C	20(M),T;A$42,(N)(T*1);A	M,M;r	N,M;E(M),M;B	64(F),N;l	N,M;w	ab;B	56(F),N;AB$4,M;B(M)(N*1),D;B	8(M)(N*1),M;B	Ty0(SB),N;l	D,N;S	aa;B(M),G;B	F,D;B	M,F;n$-32;O	G;n$32
B	m+0(FP),D
I	40(D),$0;S	a5;B	32(D),N;B	D,F;A	64a,H;a4:
A	l0+8(FP),J
A	J,M;A(N)(M*1),M;C	20(M),T;A$120,(N)(T*1);V$4,M;r	N,M;E(M),M;B	64(F),N;l	N,M;w	a9;B	56(F),N;AB$4,M;B(M)(N*1),D;B	8(M)(N*1),M;B	Ty5(SB),N;l	D,N;S	a8;B(M),H;B	F,D;A$-1,G;B	M,F;n$-32;O	H;n$32
B	m+0(FP),H
I	40(H),$0;S	a5;B	32(H),G;A	68a,F;A(G)(F*1),J;z$-1,(G)(J*1);A(F)(G*1),J;s	J;z$-39,(G)(J*1);A$2,D;R	a7;a5:W	D,D
A D,r0+16(FP)
f
a6:A	68a,F
B	m+0(FP),H
a7:A	64a,J;C	36(J),M;A$0,(G)(M*1);C	4(J),M;A	D,(G)(M*1);A(G)(F*1),F;A	J,J;A	F,(G)(J*1);V$32,80(H);A$1,D
A D,r0+16(FP)
f
a8:B	N,J;B	Ty1(SB),G;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	N,J;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn26772(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-272(F),H;B	32(D),N;A	H,80(D);K	M,M;Y	a1;C(G)(G*1),T;K	T,T;Y	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	N,56a;A	F,48a;A	J,G;A	T,M;A	H,J;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	48a,F
A	l0+8(FP),J
A	l2+16(FP),M
B	56a,N;a0:C-1(G),H;I	G,$1;A$1,T;CMOVLLE	T,G;A$-1,L;R	a3;a1:A	F,80(D)
f
a2:C	8(Z),X;u$4,X;C(J)(T*2),Z;A	Z,Z;AG	X,(N)(Z*1);s	T;C	1(Q),L;a3:I	T,G;Y	a1;A	L,Q;A$-20,X;W	Z,Z;R	a5;a4:C(F)(L*2),L;C-272(L),L;A	L,L;g(N)(L*1),L;AZ	d,L;V	L,Z;V$4,X;A	52a,L;s	L;a5:K	X,X;Y	a2;A	L,52a;C(M)(M*4),d;C(X)(d*4),d;C	24792848(d),d;A	d,d;A(N)(d*1),d;K	L,L;AM	a6;W	L,L;a6:I	L,H;AW	a4;A	H,L;R	a4

TEXT ·Fn2690(SB),$0-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
C-15(G),F;B	32(D),N;I	F,$1;AD	a2;A	J,G;C	1(J),F;U(N)(F*1),F;A	F,J;u$2,F;k$31,F;A	F,T;AA$8,F;v	T,F;A	F,F;B	F,T;AB$32,F;IMUL3Q	$138547333,T,T;r	T,F;RCRQ$1,F;U(N)(G*1),G;Aj$36,F;K	M,M;Y	a0;A	H,H;A$1,(N)(H*1);AA$16,F;y	BL,H;K	H,H;A$0,H;A$2130706432,M;As	M,H;V	H,F;R	a1;a0:AA$16,F;a1:AA$8,J;AQ	G,J;u$5,J;k$31,J;A	J,H;AA$8,J;v	H,J;k$31,G;A	G,H;AA$8,G;v	H,G;A	J,J;B	J,H;AB$32,J;IMUL3Q	$138547333,H,H;r	J,H;RCRQ$1,H;Aj$36,H;AA$8,H;V	H,F;A	G,G;B	G,J;AB$32,G;IMUL3Q	$138547333,J,J;r	J,G;RCRQ$1,G;Aj$36,G;C(F)(G*1),D
A D,r0+24(FP)
f
a2:I	G,$24;Y	a5;I	G,$32;S	a3;A	H,G;A$1,(N)(G*1);A	J,G;U(N)(G*1),G;C	3(J),F;U(F)(N*1),F;C	2(J),H;U(N)(H*1),H;s	J;U(N)(J*1),J;Am	F;k$254,F;AA$23,F;AA$16,H;AQ	H,F;AA$8,J;AQ	J,F;AQ	F,G;R	a4;a3:W	G,G;a4:A	G,D
A D,r0+24(FP)
f
a5:A	J,G;U(N)(G*1),D;C	1(J),G;U(N)(G*1),G;C	2(J),F;U(N)(F*1),F;AA$8,G;AA$16,F;AQ	F,G;AQ	G,D
A D,r0+24(FP)
f

TEXT ·Fn27075(SB),$88-12
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;B	·_consts+1288(SB),F;V	J,F;A(F)(G*1),F;V$12,F;A(F)(G*1),G;A	G,52a;B D,(j);A J,8a;O ·gcasmFwdFn27077(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),F
A	l0+8(FP),H
A	52a,G;W	J,J;R	a2;a0:
f
a1:V$22668,G;s	J;a2:B	·_consts+1288(SB),N;V	H,N;A(N)(F*1),N;C	16(N),T;U(F)(T*1),T;I	J,T;AC	a4;A	G,N;A(N)(F*1),N;K	N,N;AO	a3;C	216(H),N;A(N)(F*1),N;I	N,G;S	a1;a3:C	28(G),N;A	N,N;B$0,(F)(N*1);C	20(G),N;A	N,N;B$0,(F)(N*1);C	12(G),N;A	N,N;B$0,(F)(N*1);C	4(G),N;A	N,N;B$0,(F)(N*1);R	a1;a4:B	F,72a;A	N,60a;C	20(N),H;A	H,56a;W	G,G;A$4,J;R	a6;a5:s	G;V$12,J;a6:A	H,T;A(T)(F*1),T;I	T,G;AO	a7;C	24(N),T;A(T)(F*1),T;C(J)(T*1),L;C-4(L),L;A	L,L;A(L)(F*1),L;C(J)(T*1),Q;K	L,L;Y	a5;C(J)(T*1),T;C	4(T),T;A	T,T;A(T)(F*1),T;K	T,T;S	a5;A	Q,T;A(T)(F*1),M;K	M,M;Y	a5;A	G,68a;A	J,64a;A	L,J;W	G,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB)
B	m+0(FP),D
A	68a,G;B	72a,F;A	64a,J;A	56a,H;A	60a,N;R	a5;a7:
f

TEXT ·Fn27106(SB),$0-32
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
B	32(D),D;B	·_consts+1296(SB),F;V	J,F;A(F)(D*1),F;B	·_consts+1304(SB),L;V	L,J;A(J)(D*1),J;V$36,J;r	D,J;E(J),J;A	G,L;B	J,G;Af	G,F;s	F;Af	G,N;AZ	N,F;Ac$241664,F,F;V	M,F;Af	G,T;Ac$241664,T,J;C(F)(J*1),M;C(F)(J*1),N;C	196608(N),N;W	G,G;A$11164,T;A$11184,Q;R	a1;a0:C(Q)(L*1),X;A	X,X;A	N,(D)(X*1);C(T)(L*1),X;A	X,X;A	M,(D)(X*1);C(G)(L*1),X;B	·_consts+1312(SB),Z;V	X,Z;AG$0,(D)(Z*1);B	·_consts+1320(SB),Z;V	Z,X;AG$0,(D)(X*1);V$2,G;V$4,T;V$65536,M;V$4096,N;V$4,Q;a1:C(H)(H*1),X;I	G,X;S	a0;B	·_consts+1328(SB),G;V	L,G;A$0,(D)(G*1);C	1464(L),G;C(F)(J*1),H;C	225280(H),H;A	H,(D)(G*1);C	128(L),G;C(F)(J*1),F;C	208896(F),F;A	F,(D)(G*1)
f

TEXT ·Fn27198(SB),$120-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;B	·_consts+1280(SB),N;V	J,N;A(N)(F*1),N;V$77,N;U(N)(F*1),N;A	N,100a;I	G,$7;AD	a0;C(J)(G*4),T;C	396(T),T;A	T,T;A(T)(F*1),T;K	T,T;Y	a0;V$1228,T;R	a1;a0:
A	J,l0+8(FP)
C	44(J),N;A(F)(N*1),J;A$1,G;A$8932990,M;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn26098(SB)
B	m+0(FP),D
I	40(D),$0;S	ai;B	32(D),F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	100a,N;W	T,T;a1:A	T,96a;K	M,M;S	a8;C	8(T),L;A(F)(L*1),L;C	8(H),Q;A(F)(Q*1),Q;K	N,N;A$3,G;A$1,N;t	N,G;I	Q,L;Y	a2;W	L,L;R	a5;a2:A	T,L;A(F)(L*1),L;A	H,Q;A(F)(Q*1),Q;I	Q,L;Y	a3;W	L,L;R	a5;a3:C	12(T),L;A(F)(L*1),L;C	12(H),Q;A(F)(Q*1),Q;I	Q,L;Y	a4;W	L,L;R	a5;a4:C	4(T),L;A(F)(L*1),L;C	4(H),Q;A(F)(Q*1),Q;I	Q,L;AT	R10B;U	R10B,L;a5:A	G,84a;K	L,L;S	a6;C	44(J),T;A(F)(T*1),J;A	N,G;A$8565110,M;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn26098(SB)
B	m+0(FP),D
I	40(D),$0;S	ai;B	32(D),F;A	84a,G
A	l3+20(FP),H
A	96a,T;a6:B	F,104a;C	140(H),N;U(F)(N*1),N;AE$3,N;AC	a7;W	J,J;R	aq;a7:W	J,J;R	al;a8:C	8(T),N;A(F)(N*1),N;C	8(H),L;A(F)(L*1),L;I	L,N;Y	a9;W	N,N;R	ag;a9:A	T,N;A(F)(N*1),N;A	H,L;A(F)(L*1),L;I	L,N;Y	aa;W	N,N;R	ag;aa:C	12(T),N;A(F)(N*1),N;C	12(H),L;A(F)(L*1),L;I	L,N;Y	ab;W	N,N;R	ag;ab:C	4(T),N;A(F)(N*1),N;C	4(H),L;A(F)(L*1),L;I	L,N;Y	ac;W	N,N;R	ag;ac:C	32(T),N;A(F)(N*1),N;C	32(H),L;A(F)(L*1),L;I	L,N;Y	ad;W	N,N;R	ag;ad:C	36(T),N;A(F)(N*1),N;C	36(H),L;A(F)(L*1),L;I	L,N;Y	ae;W	N,N;R	ag;ae:C	84(T),N;A(F)(N*1),N;C	84(H),L;A(F)(L*1),L;I	L,N;Y	af;W	N,N;R	ag;af:C	140(H),N;A(F)(N*1),N;C	140(T),L;W(F)(L*1),N;Am	N;u$3,N;k$1,N;ag:K	N,N;S	ah;C	44(J),N;A(F)(N*1),J;A$1,G;A$8565110,M;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn26098(SB)
B	m+0(FP),F
I	40(F),$0;S	ai;B	32(F),F
A	l3+20(FP),H
A	96a,T;ah:C	56(T),D;C	44(T),G;C	60(T),J;C	40(H),M;C	40(T),N;A(N)(F*1),L;A	L,(F)(D*1);B(F)(G*1),D;B	D,(F)(J*1);A(M)(F*1),D;A	D,(F)(N*1);C	44(H),D;A(D)(F*1),D;A	D,(F)(G*1);C	48(H),D;A(D)(F*1),D;C	52(T),G;A$1,(F)(G*1);C	48(T),G;A	D,(F)(G*1);R	aj;ai:
f
aj:
f
ak:s	J;al:I	J,G;Y	ao;A	J,88a;C(T)(J*4),N;C	40(N),N;A	N,N;C(H)(J*4),L;C	40(L),L;A	L,L;A(F)(N*1),N;A(F)(L*1),L;K	J,J;AU	R11B;U	R11B,Q;A	Q,56a;W	M,M;R	an;am:C(T)(Q*4),X;C	32(X),X;A	X,X;C(H)(Q*4),Z;C	32(Z),Z;A	Z,Z;V(F)(X*1),N;V(F)(Z*1),L;s	M;an:C(H)(Q*4),X;C	8(X),X;A	X,X;A(F)(X*1),X;C(H)(Q*4),Z;I	X,M;AO	ak;A	Z,X;A(F)(X*1),X;K	X,X;Y	am;A	M,60a;A	L,64a;A	N,68a;A	N,J;A	L,G;A	X,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	84a,G;B	104a,F;A	88a,J
A	l3+20(FP),H
A	60a,M;A	68a,N;A	96a,T;A	64a,L;A	56a,Q;R	am;ao:A	T,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn26132(SB);R	aj;ap:s	J;aq:I	J,G;Y	ao;A	J,92a;C(T)(J*4),N;C	40(N),N;A	N,N;C(H)(J*4),L;C	40(L),L;A	L,L;A(F)(N*1),N;A(F)(L*1),L;K	J,J;AU	R11B;U	R11B,Q;A	Q,52a;W	M,M;R	as;ar:C(T)(Q*4),X;C	32(X),X;A	X,X;C(H)(Q*4),Z;C	32(Z),Z;A	Z,Z;V(F)(X*1),N;V(F)(Z*1),L;s	M;as:C(H)(Q*4),X;C	8(X),X;A	X,X;A(F)(X*1),X;C(H)(Q*4),Z;I	X,M;AO	ap;A	Z,X;A(F)(X*1),X;V	X,X;K	X,X;Y	ar;A	M,72a;A	L,76a;A	N,80a;C(N)(N*1),J;C(L)(L*1),G;A	X,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	84a,G;B	104a,F;A	92a,J
A	l3+20(FP),H
A	72a,M;A	80a,N;A	96a,T;A	76a,L;A	52a,Q;R	ar

TEXT ·Fn27379(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;V$2824,J;A(J)(F*1),J;V$228,J;A(J)(F*1),J;A	J,H;A(F)(H*1),H;B	·_consts+1336(SB),M;V	H,M;A$1,(F)(M*1);A	G,G;A(F)(G*1),G;W	D,D;R	a1;a0:C(D)(H*1),T;B	·_consts+1344(SB),L;V	T,L;A	M,(F)(L*1);A(F)(N*1),M;B	·_consts+1352(SB),N;V	T,N;A	M,(F)(N*1);V$4,D;a1:I	D,$28;Y	a3;C(D)(G*1),M;A	M,M;A(F)(M*1),M;I	M,$1;AD	a2;C(D)(G*1),N;C	28(N),N;A	N,N;A(F)(N*1),T;I	T,$7;w	a0;A$8,D;R	a7;a2:A$8,D;R	a7;a3:W	D,D;R	a5;a4:C(D)(H*1),N;C	80292(N),N;A	N,N;A	M,(F)(N*1);V$4,D;a5:I	D,$32;Y	a6;C(D)(G*1),M;C	56(M),M;A	M,M;A(F)(M*1),M;I	M,$1;w	a4;A$8,D
A D,r0+16(FP)
f
a6:B	·_consts+1360(SB),G;V	J,G;B$1,(F)(G*1);W	D,D;a7:
A D,r0+16(FP)
f

TEXT ·Fn27430(SB),$80-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	M,H;W	N,N;W	T,T;R	a1;a0:A	L,80(D);V$256,M;V$4,N;V$8,T;a1:I	N,$16;Y	a8;A	M,4a;A	T,0a;A	N,12a;A	80(D),L;A	L,28a;C-384(L),Q;A	Q,80(D);C-128(L),Q;A	Q,20a;A	Q,X;W	Z,Z;R	a3;a2:A	Z,8a;A	N,d;k$8,d;AZ	G,d;C(J)(d*2),d;k$8,T;C(d)(T*2),d;V	Z,d;C(d)(G*2),T;C(d)(G*4),H;C(H)(G*2),D;C(H)(G*4),M;C(M)(G*2),L;C(M)(G*4),X;A	X,J;g(J)(F*1),J;A	J,68a;C(X)(G*2),X;A	X,X;g(X)(F*1),X;v	X,J;A	M,M;g(M)(F*1),M;A	M,64a;A	L,L;g(L)(F*1),L;v	L,M;C(M)(J*1),G;A	G,24a;A	H,H;g(H)(F*1),H;A	H,60a;A	D,D;g(D)(F*1),D;v	D,H;A	d,d;g(d)(F*1),d;A	d,56a;A	T,T;g(T)(F*1),T;v	T,d;C(d)(H*1),N;C(N)(G*1),Z;C	14(Q),G;A	G,G;AG	Z,(F)(G*1);A	d,G;A	68a,d;V	X,d;A	d,X;A	64a,d;V	L,d;C(d)(X*1),L;A	L,36a;A	d,Z;A	60a,d;V	D,d;A	d,D;A	56a,d;V	T,d;C(d)(D*1),T;A	T,32a;V	L,T;A	Q,L;AG	T,(F)(L*1);v	J,M;v	H,G;C(G)(M*1),J;C	8(Q),H;A	H,H;AG	J,(F)(H*1);v	X,Z;v	D,d;C(Z)(d*1),D;C	6(Q),J;A	J,J;AG	D,(F)(J*1);A	d,D;A	24a,d;v	d,N;C	12(Q),d;A	d,d;AG	N,(F)(d*1);A	32a,d;A	36a,J;v	J,d;C	4(Q),J;A	J,J;AG	d,(F)(J*1);v	M,G;C	10(Q),d;A	d,d;AG	G,(F)(d*1);v	Z,D;C	2(Q),d;A	d,d;AG	D,(F)(d*1);V$16,Q;A	8a,Z;V$2,Z
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),H
A	4a,M;A	12a,N;A	0a,T;A	28a,L;A	20a,X;a3:I	Z,$16;S	a2;A$-256,Q;R	a5;a4:A	X,16a;C	96(X),Z;A	Z,Z;r	F,Z;AP(Z),Z;A	Z,68a;C	112(X),d;A	d,d;r	F,d;AP(d),d;v	d,Z;C	64(X),H;A	H,H;r	F,H;AP(H),H;A	H,64a;C	80(X),J;A	J,J;r	F,J;AP(J),J;v	J,H;C(H)(Z*1),G;A	G,52a;C	32(X),T;A	T,T;r	F,T;AP(T),T;A	T,60a;C	48(X),N;A	N,N;r	F,N;AP(N),N;v	N,T;A	X,D;r	F,D;AP(D),D;A	D,56a;C	16(X),M;A	M,M;r	F,M;AP(M),M;v	M,D;A	D,48a;C(D)(T*1),X;A	X,44a;C(Q)(L*1),D;C-100(D),D;A	D,D;V	X,G;A	G,(F)(D*1);A	Z,D;A	68a,Z;V	d,Z;A	64a,d;V	J,d;C(d)(Z*1),G;A	G,40a;A	Z,J;A	60a,Z;V	N,Z;A	d,N;A	56a,d;V	M,d;C(d)(Z*1),M;C(Q)(L*1),X;C-128(X),X;A	X,X;V	M,G;A	G,(F)(X*1);v	D,H;A	Z,D;A	48a,Z;v	T,Z;C(Q)(L*1),G;C-112(G),G;A	G,G;C(H)(Z*1),T;A	T,(F)(G*1);v	J,N;v	D,d;C(Q)(L*1),D;C-116(D),D;A	D,D;C(N)(d*1),G;A	G,(F)(D*1);C(Q)(L*1),D;C-104(D),D;A	D,D;A	d,G;A	44a,d;A	Z,J;A	52a,Z;v	Z,d;A	d,(F)(D*1);C(Q)(L*1),Z;C-120(Z),Z;A	Z,Z;A	40a,d;v	d,M;A	M,(F)(Z*1);C(Q)(L*1),Z;C-108(Z),Z;A	Z,Z;v	H,J;A	J,(F)(Z*1);C(Q)(L*1),Z;C-124(Z),Z;A	Z,Z;v	N,G;A	G,(F)(Z*1);A	16a,X;V$2,X;V$32,Q
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),H
A	4a,M;A	12a,N;A	0a,T;a5:K	Q,Q;S	a4;W	Q,Q;R	a7;a6:C(Q)(L*1),X;C-384(X),X;A	X,X;A(X)(F*1),X;C(Q)(M*1),Z;A	Z,Z;A	X,(F)(Z*1);V$4,Q;a7:I	Q,$256;S	a6;R	a0;a8:W	D,D;R	aa;a9:C(D)(H*1),G;C(D)(H*1),J;C	768(J),J;C(D)(H*1),M;C	256(M),M;C(D)(H*1),N;C	512(N),N;A	J,J;A(J)(F*1),T;A	N,N;A(N)(F*1),L;A	L,Q;v	T,L;Af$1,L;V	Q,T;Af$1,T;A	M,M;A(M)(F*1),Q;A	G,G;A(G)(F*1),X;A	X,Z;v	Q,X;Af$1,X;A	X,d;v	L,X;A	X,(F)(J*1);C(Q)(Z*1),J;Af$1,J;A	J,Q;v	T,J;A	J,(F)(N*1);C(d)(L*1),J;A	J,(F)(M*1);C(Q)(T*1),J;A	J,(F)(G*1);V$4,D;aa:I	D,$256;S	a9
f

TEXT ·Fn2756(SB),$72-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;B	F,56a;A	80(D),J;A	J,52a;V$-256,J;A	J,80(D);W	G,G;A$256,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB)
A	l1+12(FP),F
A	F,H;B	56a,N;U(N)(H*1),H;K	H,H;Y	a0;C	1(F),G;A	52a,F;R	ad;a0:
A	l0+8(FP),G
K	G,G;S	a1
A	l2+16(FP),G
A	G,F;A(N)(F*1),J;R	a2;a1:
A	l2+16(FP),G
A	l0+8(FP),J
a2:A	J,F;U(F)(N*1),F;K	F,F;Y	a3;A	52a,H;C(F)(H*1),F;C-256(F),F;A	F,F;U(F)(N*1),F;K	F,F;S	aa;R	a5;a3:W	D,D;a4:A	G,G;A	J,(N)(G*1);A	52a,G
B	m+0(FP),F
A	G,80(F)
A D,r0+24(FP)
f
a5:A	J,D;A$1,F;R	a7;a6:A	F,J;A	M,F;a7:K	F,F;Y	a4;C	1(J),F;A	F,J;U(J)(N*1),M;C(M)(H*1),T;C-256(T),T;A	T,T;U(T)(N*1),T;K	T,T;Y	a6;z$0,(N)(J*1);a8:s	F;A	F,J;U(J)(N*1),J;C(H)(J*1),J;C-256(J),J;A	J,J;U(J)(N*1),J;K	J,J;S	a8;A	F,J;R	a4;a9:A	F,J;aa:C	1(J),F;A	F,J;U(J)(N*1),J;C(J)(H*1),M;C-256(M),M;A	M,M;U(M)(N*1),M;K	M,M;S	a9;K	J,J;Y	ab;A	F,J;R	a5;ab:A	F,J;W	D,D;R	a4;ac:s	G;A	J,H;ad:C(H)(F*1),J;C-256(J),J;A	J,J;z$1,(N)(J*1);A	G,J;U(N)(J*1),J;K	J,J;S	ac;R	a0

TEXT ·Fn27625(SB),$168-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
E l6+32(FP),L
B	32(D),F;B	·_consts+1368(SB),L;V	J,L;A	H,Q;B	Q,152a;g(Q)(F*1),Q;A	Q,148a;A	N,X;g(X)(F*1),X;A	X,144a;C	2(H),Z;A	Z,140a;g(Z)(F*1),Z;A	Z,136a;V$2,N;g(N)(F*1),N;A	N,132a;C	16(G),J;C	48(G),d;A	d,128a;U(L)(F*1),F;A	F,124a;I	X,Q;A$2,G;A$0,F;AI	F,G;I	N,Z;AU	DL;U	DL,F;AQ	F,G;A	G,48a;A	T,M;A$4,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27472(SB)
B	m+0(FP),D
B	32(D),F;A	128a,N;U(N)(F*1),N;K	N,N;Y	a0;A	48a,F;y	DL,G
A	l5+28(FP),J
A$4,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn27578(SB)
B	m+0(FP),D
B	32(D),F;a0:A	124a,H;K	H,H
A	l6+32(FP),H
A$-1,M;t	M,H;A	H,84a;A	144a,M;A	148a,N;I	M,N;S	a1;A	132a,M;A	136a,N;I	M,N;R	aa;a1:v	M,N
A	l5+28(FP),F
C	10(F),H;A	H,80a;A	80(D),G;A	G,108a;C-16(G),H;C-4(G),M;C-4(G),T;A	T,128a;V$64,F;A	F,148a;AP	N,F;A	F,N;Af$31,F;A	F,T;Am	F;W	N,T;C(T)(F*1),J;u$31,N;A	N,120a;A	H,80(D);A	M,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn27623(SB);E 16a,D;A	D,100a;A	128a,F
B	m+0(FP),D
r	32(D),F;A(F),F;A	F,76a
A	l1+12(FP),J
A	120a,G;A	148a,M;A$2,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB)
B	m+0(FP),D
A	l1+12(FP),J
A	100a,G;A	80a,M;A$11,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB);A	76a,G;A	G,F;Af$3,F;A	F,72a;A	100a,H;K	H,H;Y	a2
B	m+0(FP),D
B	32(D),N
A	l5+28(FP),T
C	88(T),L;W	J,J;R	al;a2:
A	l5+28(FP),M
V$82,M
B	m+0(FP),D
A	l1+12(FP),J
A	F,G;A$2,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB)
B	m+0(FP),D
B	32(D),F;a3:A	84a,N;y	R8B,T;K	T,T;AN	a4;A	132a,H;A	136a,M;I	H,M;R	a9;a4:A	T,116a;A	100a,F;K	F,F;Y	a5
A	l5+28(FP),L
C	54(L),Q;R	a6;a5:A	72a,L;V	L,L;C(L)(L*4),L
A	l5+28(FP),X
C(L)(X*1),Q;C	34(Q),Q;a6:A	76a,G;A	G,F;u$1,F;k$3,F
A	l1+12(FP),J
A	F,G;A	Q,M;A$4,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB)
B	m+0(FP),D
B	32(D),F;A	116a,N;K	N,N;S	a7;A	132a,H;A	136a,M;I	H,M;R	a8;a7:A	100a,F;K	F,F;A$60,F;A$66,N;t	N,F;A	76a,G;k$1,G
A	l5+28(FP),N
C(F)(N*1),M;C	10(M),M
A	l1+12(FP),J
A$2,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB)
B	m+0(FP),D
B	32(D),F;A	132a,N;A	136a,T;I	N,T;A	N,H;A	T,M;a8:A	84a,N;a9:A	108a,T;A	T,80(D);A	M,N;A	H,M;A	84a,H;aa:Y	ac;v	M,N
A	l5+28(FP),F
C	148(F),H;A	H,64a;A	80(D),G;A	G,104a;C-16(G),H;C-4(G),M;C-4(G),T;A	T,128a;V$202,F;A	F,148a;AP	N,F;A	F,N;Af$31,F;A	F,T;Am	F;W	N,T;C(T)(F*1),J;u$31,N;A	N,120a;A	H,80(D);A	M,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn27623(SB);E 16a,D;A	D,96a;A	128a,F
B	m+0(FP),D
r	32(D),F;A(F),F;A	F,60a
A	l1+12(FP),J
A	120a,G;A	148a,M;A$2,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB)
B	m+0(FP),D
A	l1+12(FP),J
A	96a,G;A	64a,M;A$11,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB);A	60a,G;A	G,F;Af$3,F;A	F,56a;A	96a,H;K	H,H;Y	ab
B	m+0(FP),D
B	32(D),N
A	l5+28(FP),T
C	226(T),L;W	J,J;R	aj;ab:
A	l5+28(FP),M
V$220,M
B	m+0(FP),D
A	l1+12(FP),J
A	F,G;A$2,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB)
B	m+0(FP),D
B	32(D),F;R	ae;ac:B	·_consts+1376(SB),D
A	l0+8(FP),G
V	G,D;A(F)(D*1),D;K	D,D;Y	ad;B	·_consts+1384(SB),D
A	l2+16(FP),G
V	G,D;A(F)(D*1),G;B	152a,J;g(F)(J*1),J;A	140a,H;g(F)(H*1),H;AP	J,M;Af$15,M;W	M,J;v	M,J;g	J,J;AP	H,M;Af$15,M;W	M,H;v	M,H;g	H,H;I	H,J;Ag	J,H;u$3,H;I	G,H;AV	G,H;A	H,(F)(D*1);ad:
f
ae:A	84a,N;y	R8B,N;K	N,N;AW	ah;A	N,112a;A	96a,F;K	F,F;Y	af
A	l5+28(FP),T
C	192(T),L;R	ag;af:A	56a,T;V	T,T;C(T)(T*4),T
A	l5+28(FP),Q
C(T)(Q*1),L;C	172(L),L;ag:A	60a,G;A	G,F;u$1,F;k$3,F
A	l1+12(FP),J
A	F,G;A	L,M;A$4,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB)
B	m+0(FP),D
B	32(D),F;A	112a,N;K	N,N;Y	ah;A	96a,F;K	F,F;A$60,F;A$66,N;t	N,F;A	60a,G;k$1,G
A	l5+28(FP),N
C(F)(N*1),M;C	148(M),M
A	l1+12(FP),J
A$2,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB)
B	m+0(FP),F
B	32(F),N;B	F,D;B	N,F;ah:A	104a,G;A	G,80(D);R	ac;ai:A	L,52a;A	J,88a;E	J,G;u	G,F;k$1,F
A	l1+12(FP),J
A	F,G;A	L,M;A$2,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB)
B	m+0(FP),D
B	32(D),N;A	88a,J;s	J;A	52a,L;V$6,L;A	60a,G;A	56a,F;A	96a,H
A	l5+28(FP),T
aj:I	H,J;S	ai;B	N,F;R	ae;ak:A	L,68a;A	J,92a;E	J,G;u	G,F;k$1,F
A	l1+12(FP),J
A	F,G;A	L,M;A$2,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn27626(SB)
B	m+0(FP),D
B	32(D),N;A	92a,J;s	J;A	68a,L;V$6,L;A	76a,G;A	72a,F;A	100a,H
A	l5+28(FP),T
al:I	H,J;S	ak;B	N,F;R	a3

TEXT ·Fn2802(SB),$104-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	F,88a;C-16(F),N;C	28(J),T;r	32(D),T;A	N,80(D);I(T),$1;Y	a0;A$1,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	aq;W	G,G;W	F,F;R	al;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,80a;V$48,J;A	J,76a;C-4(F),G;A$1,M;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn2785(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	aq;B	32(F),T;K	D,D;S	am;B	·_consts+160(SB),L;A(T)(L*1),L;K	L,L;S	ak
A	l0+8(FP),H
V$56,H;U(H)(T*1),H;I	H,$10;S	a1;A	76a,N;A	N,L;A(L)(T*1),J;C	16(J),L;U(L)(T*1),H;V$8,J;R	a2;a1:A	76a,N;A	N,J;a2:U	SIB,H;V$-2,H;E	H,H;l	H,$17;AD	ai;AY ·Fn2802_jt266(SB),D;R(D)(H*8);c$0x0F;c$0x1F;c$0x80;q$0x5AB3139D;c$0x0F;c$0x1F;c$0x80;q$0xA54CEC62;R a3;c$0x0F;c$0x1F;c$0x80;q$0x5ACCCC16;c$0x0F;c$0x1F;c$0x80;q$0xA53333E9;R a4;c$0x0F;c$0x1F;c$0x80;q$0x5ACFE3EC;c$0x0F;c$0x1F;c$0x80;q$0xA5301C13;R a5;c$0x0F;c$0x1F;c$0x80;q$0x5FFA505F;c$0x0F;c$0x1F;c$0x80;q$0xA005AFA0;R a6;c$0x0F;c$0x1F;c$0x80;q$0x5FFA4B46;c$0x0F;c$0x1F;c$0x80;q$0xA005B4B9;R a7;c$0x0F;c$0x1F;c$0x80;q$0x5FF73DA2;c$0x0F;c$0x1F;c$0x80;q$0xA008C25D;R a8;c$0x0F;c$0x1F;c$0x80;q$0x5FF45047;c$0x0F;c$0x1F;c$0x80;q$0xA00BAFB8;R a9;c$0x0F;c$0x1F;c$0x80;q$0x5FEEEAD0;c$0x0F;c$0x1F;c$0x80;q$0xA011152F;R aa;c$0x0F;c$0x1F;c$0x80;q$0x60112FE1;c$0x0F;c$0x1F;c$0x80;q$0x9FEED01E;R af;c$0x0F;c$0x1F;c$0x80;q$0x5FEBD660;c$0x0F;c$0x1F;c$0x80;q$0xA014299F;R ab;c$0x0F;c$0x1F;c$0x80;q$0x5FE8C1F0;c$0x0F;c$0x1F;c$0x80;q$0xA0173E0F;R ac;c$0x0F;c$0x1F;c$0x80;q$0x5FE5AD80;c$0x0F;c$0x1F;c$0x80;q$0xA01A527F;R ad;c$0x0F;c$0x1F;c$0x80;q$0x5FE5B965;c$0x0F;c$0x1F;c$0x80;q$0xA01A469A;R ae;c$0x0F;c$0x1F;c$0x80;q$0x600E1D24;c$0x0F;c$0x1F;c$0x80;q$0x9FF1E2DB;R ag;c$0x0F;c$0x1F;c$0x80;q$0x51FB1CEB;c$0x0F;c$0x1F;c$0x80;q$0xAE04E314;R ah;a3:A$8905609,D;R	aj;a4:A$8879606,D;R	aj;a5:A$8482294,D;R	aj;a6:A$8524692,D;R	aj;a7:A$8850815,D;R	aj;a8:A$8423666,D;R	aj;a9:A	J,H;A(H)(T*1),H;V$16,H;A(T)(H*1),H;V$4,H;A(H)(T*1),H;V$20,H;A	H,D;R	aj;aa:A$8987399,D;R	aj;ab:A$8952984,D;R	aj;ac:A$8952703,D;R	aj;ad:A$9017202,D;R	aj;ae:A$9023364,D;R	aj;af:O Hp28(SB);R	b1;ag:A$8787396,D;R	aj;ah:A$8524527,D;R	aj;ai:A$8793884,D;aj:A	80a,M;A	M,H;A	D,(T)(H*1);B	F,D;A$1,J;A$8752155,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),D
I	40(D),$0;S	aq;A$1,G;A	76a,F;R	al;ak:B	F,D;A$1,G;A	76a,F;al:A$1,J;W	M,M;A	M,H;A	F,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	aq;R	as;am:B	·_consts+168(SB),G;A(G)(T*1),G;A	G,84a;C	24(G),H;A	H,92a;A(H)(T*1),J;V$16,G;A(G)(T*1),G;Am	G;u$30,G;k$1,G;v	G,J;AA$4,J;V$64,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	aq;A	D,72a;B	32(G),F;C	8(D),H;B$0,(F)(H*1);A	D,H;B$0,(F)(H*1);C	16(D),J;A	J,68a;B	G,D;A	84a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn13598(SB)
B	m+0(FP),D
I	40(D),$0;S	aq;B	32(D),G;A	72a,J;C	40(J),F;A$0,(G)(F*1);A	92a,F;A(F)(G*1),F;K	F,F;Y	ar;A	84a,H;C	19(H),M;U(M)(G*1),M;AE$1,M;AC	an;C	216(H),M;A(M)(G*1),M;K	M,M;S	ao;an:C	32(H),M;R	ap;ao:B	·_consts+176(SB),N;A(N)(G*1),N;V	M,N;A	N,N;A(N)(G*1),M;ap:A	M,M;A(M)(G*1),M;A	F,N;AA$4,F;A	H,H;U(H)(G*1),H;C	48(J),T;V	M,F;I	H,$1;S	az;A	N,H;k$3,N;K	N,N;S	ax;R	at;aq:
f
ar:B D,(j);A J,8a;O ·gcasmFwdFn14160(SB)
B	m+0(FP),D
I	40(D),$0;S	aq;B	32(D),F
A	l1+12(FP),H
C	8(H),M;A$776,(F)(M*1);A	H,H;A	68a,M;A	M,(F)(H*1);A	88a,H;V$-4,H;A(H)(F*1),G;A	72a,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn14176(SB)
B	m+0(FP),F
I	40(F),$0;S	aq;as:A	88a,D;A	D,80(F)
f
at:AH	H;k$268435455,H;I	H,$3;AC	av;R	ar;au:V$64,T;A	H,M;av:C	8(M),H;B(H)(G*1),H;C	8(T),N;B	H,(G)(N*1);A	M,H;B(H)(G*1),H;A	T,N;B	H,(G)(N*1);C	24(M),H;A	H,H;B(H)(G*1),H;C	24(T),N;A	N,N;B	H,(G)(N*1);C	16(M),H;A	H,H;B(H)(G*1),H;C	16(T),N;A	N,N;B	H,(G)(N*1);C	40(M),H;A	H,H;B(H)(G*1),H;C	40(T),N;A	N,N;B	H,(G)(N*1);C	32(M),H;A	H,H;B(H)(G*1),H;C	32(T),N;A	N,N;B	H,(G)(N*1);C	48(M),H;A	H,H;B(H)(G*1),H;C	48(T),N;A	N,N;B	H,(G)(N*1);C	56(M),H;A	H,H;B(H)(G*1),H;C	56(T),N;A	N,N;B	H,(G)(N*1);C	64(M),H;I	H,F;S	au;R	ar;aw:AH	N;ax:C	8(M),L;B(L)(G*1),L;C	8(T),Q;B	L,(G)(Q*1);A	M,L;B(L)(G*1),L;A	T,Q;B	L,(G)(Q*1);V$16,T;V$16,M;I	N,$1;S	aw;R	at;ay:V$16,T;A	H,M;az:C	4(M),H;A	H,H;A(H)(G*1),H;A	M,N;A(N)(G*1),N;C	8(M),L;A	L,L;A(L)(G*1),L;C	8(T),Q;A	Q,Q;A	L,(G)(Q*1);C	4(T),Q;A	Q,Q;A	H,(G)(Q*1);A	T,H;A	N,(G)(H*1);K$65280,L;Y	b0;A	N,H;s(G)(H*1);b0:C	12(M),H;A	H,H;A(H)(G*1),H;C	12(T),N;A	N,N;A	H,(G)(N*1);C	16(M),H;I	H,F;S	ay;R	ar;b1:R	b1

TEXT ·Fn2828(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	F,76a;C-32(F),N;C	28(J),T;r	32(D),T;A	N,80(D);I(T),$2;Y	a0;A$2,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	bc;W	G,G;W	F,F;R	b6;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,72a;V$48,J;A	J,68a;C-4(F),G;A$1,M;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn2785(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	bc;K	D,D;S	al;B	32(F),T;B	·_consts+160(SB),L;A(T)(L*1),L;K	L,L;S	ak
A	l0+8(FP),H
V$56,H;U(H)(T*1),H;I	H,$10;S	a1;A	68a,N;A	N,L;A(L)(T*1),J;C	16(J),L;U(L)(T*1),H;V$8,J;R	a2;a1:A	68a,N;A	N,J;a2:U	SIB,H;V$-2,H;E	H,H;l	H,$17;AD	ai;AY ·Fn2828_jt251(SB),D;R(D)(H*8);c$0x0F;c$0x1F;c$0x80;q$0x33739BB7;c$0x0F;c$0x1F;c$0x80;q$0xCC8C6448;R a3;c$0x0F;c$0x1F;c$0x80;q$0x3376B1DA;c$0x0F;c$0x1F;c$0x80;q$0xCC894E25;R a4;c$0x0F;c$0x1F;c$0x80;q$0x3376A5F5;c$0x0F;c$0x1F;c$0x80;q$0xCC895A0A;R a5;c$0x0F;c$0x1F;c$0x80;q$0x33851E41;c$0x0F;c$0x1F;c$0x80;q$0xCC7AE1BE;R a6;c$0x0F;c$0x1F;c$0x80;q$0x338809E9;c$0x0F;c$0x1F;c$0x80;q$0xCC77F616;R a7;c$0x0F;c$0x1F;c$0x80;q$0x33881268;c$0x0F;c$0x1F;c$0x80;q$0xCC77ED97;R a8;c$0x0F;c$0x1F;c$0x80;q$0x37402C0B;c$0x0F;c$0x1F;c$0x80;q$0xC8BFD3F4;R a9;c$0x0F;c$0x1F;c$0x80;q$0x374317B3;c$0x0F;c$0x1F;c$0x80;q$0xC8BCE84C;R aa;c$0x0F;c$0x1F;c$0x80;q$0x373ACF13;c$0x0F;c$0x1F;c$0x80;q$0xC8C530EC;R af;c$0x0F;c$0x1F;c$0x80;q$0x3734A999;c$0x0F;c$0x1F;c$0x80;q$0xC8CB5666;R ab;c$0x0F;c$0x1F;c$0x80;q$0x3734AB4C;c$0x0F;c$0x1F;c$0x80;q$0xC8CB54B3;R ac;c$0x0F;c$0x1F;c$0x80;q$0x3732705C;c$0x0F;c$0x1F;c$0x80;q$0xC8CD8FA3;R ad;c$0x0F;c$0x1F;c$0x80;q$0x373ADAF8;c$0x0F;c$0x1F;c$0x80;q$0xC8C52507;R ae;c$0x0F;c$0x1F;c$0x80;q$0x3737D0BA;c$0x0F;c$0x1F;c$0x80;q$0xC8C82F45;R ag;c$0x0F;c$0x1F;c$0x80;q$0x3757B213;c$0x0F;c$0x1F;c$0x80;q$0xC8A84DEC;R ah;a3:A$8905609,D;R	aj;a4:A$8879606,D;R	aj;a5:A$8482294,D;R	aj;a6:A$8524692,D;R	aj;a7:A$8850815,D;R	aj;a8:A$8423666,D;R	aj;a9:A	J,H;A(H)(T*1),H;V$16,H;A(H)(T*1),H;V$4,H;A(H)(T*1),H;V$20,H;A	H,D;R	aj;aa:A$8987399,D;R	aj;ab:A$8952984,D;R	aj;ac:A$8952703,D;R	aj;ad:A$9017202,D;R	aj;ae:A$9023364,D;R	aj;af:O Hp28(SB);R	be;ag:A$8787396,D;R	aj;ah:A$8524527,D;R	aj;ai:A$8793884,D;aj:A	76a,M;C-16(M),H;A	D,(T)(H*1);V$-16,M;B	F,D;A$1,J;A$8752155,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),D
I	40(D),$0;S	bc;A$1,G;A	68a,F;R	b6;ak:B	F,D;A$1,G;A	68a,F;R	b6;al:
A	l0+8(FP),J
V$64,J;A	J,64a;A	76a,G;V$-8,G;B	F,D;A$2,M;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn2785(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	bc;B	32(F),T;K	D,D;S	b7;B	·_consts+160(SB),L;A(T)(L*1),L;K	L,L;S	b5
A	l0+8(FP),H
V$72,H;U(H)(T*1),H;I	H,$10;S	am;A	64a,N;A	N,L;A(L)(T*1),J;C	16(J),L;U(L)(T*1),H;V$8,J;R	an;am:A	64a,N;A	N,J;an:U	SIB,H;V$-2,H;E	H,H;l	H,$17;AD	b3;AY ·Fn2828_jt627(SB),D;R(D)(H*8);c$0x0F;c$0x1F;c$0x80;q$0x3C61E459;c$0x0F;c$0x1F;c$0x80;q$0xC39E1BA6;R ao;c$0x0F;c$0x1F;c$0x80;q$0x3C5FAE82;c$0x0F;c$0x1F;c$0x80;q$0xC3A0517D;R ap;c$0x0F;c$0x1F;c$0x80;q$0x3C5CBC0E;c$0x0F;c$0x1F;c$0x80;q$0xC3A343F1;R aq;c$0x0F;c$0x1F;c$0x80;q$0x3C59A79E;c$0x0F;c$0x1F;c$0x80;q$0xC3A65861;R ar;c$0x0F;c$0x1F;c$0x80;q$0x3C599BB9;c$0x0F;c$0x1F;c$0x80;q$0xC3A66446;R as;c$0x0F;c$0x1F;c$0x80;q$0x3C569847;c$0x0F;c$0x1F;c$0x80;q$0xC3A967B8;R at;c$0x0F;c$0x1F;c$0x80;q$0x3C5379A5;c$0x0F;c$0x1F;c$0x80;q$0xC3AC865A;R au;c$0x0F;c$0x1F;c$0x80;q$0x3726DE27;c$0x0F;c$0x1F;c$0x80;q$0xC8D921D8;R av;c$0x0F;c$0x1F;c$0x80;q$0x371AA797;c$0x0F;c$0x1F;c$0x80;q$0xC8E55868;R b0;c$0x0F;c$0x1F;c$0x80;q$0x372904B3;c$0x0F;c$0x1F;c$0x80;q$0xC8D6FB4C;R aw;c$0x0F;c$0x1F;c$0x80;q$0x372C26BB;c$0x0F;c$0x1F;c$0x80;q$0xC8D3D944;R ax;c$0x0F;c$0x1F;c$0x80;q$0x372F41F7;c$0x0F;c$0x1F;c$0x80;q$0xC8D0BE08;R ay;c$0x0F;c$0x1F;c$0x80;q$0x372F345F;c$0x0F;c$0x1F;c$0x80;q$0xC8D0CBA0;R az;c$0x0F;c$0x1F;c$0x80;q$0x371DBDBA;c$0x0F;c$0x1F;c$0x80;q$0xC8E24245;R b1;c$0x0F;c$0x1F;c$0x80;q$0x3720CEC4;c$0x0F;c$0x1F;c$0x80;q$0xC8DF313B;R b2;ao:A$8905609,D;R	b4;ap:A$8879606,D;R	b4;aq:A$8482294,D;R	b4;ar:A$8524692,D;R	b4;as:A$8850815,D;R	b4;at:A$8423666,D;R	b4;au:A	J,H;A(H)(T*1),H;V$16,H;A(H)(T*1),H;V$4,H;A(H)(T*1),H;V$20,H;A	H,D;R	b4;av:A$8987399,D;R	b4;aw:A$8952984,D;R	b4;ax:A$8952703,D;R	b4;ay:A$9017202,D;R	b4;az:A$9023364,D;R	b4;b0:O Hp28(SB);R	bd;b1:A$8787396,D;R	b4;b2:A$8524527,D;R	b4;b3:A$8793884,D;b4:A	72a,M;A	M,H;A	D,(T)(H*1);B	F,D;A$2,J;A$8752155,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),D
I	40(D),$0;S	bc;A$2,G;A	64a,F;R	b6;b5:B	F,D;A$2,G;A	64a,F;b6:A$1,J;W	M,M;A	M,H;A	F,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	bc;A	76a,H;R	bb;b7:A	76a,H;C-4(H),M;A(M)(T*1),J;C-8(H),M;A(M)(T*1),G;C	8(J),M;A(T)(M*1),M;C	8(G),N;A(T)(N*1),N;I	N,M;Y	b8;I	M,$1;A$1,D;A$-1,G;AI	G,D;R	ba;b8:I	M,$1;S	b9;B	F,D;A	J,F;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31599(SB);E 16a,D
B	m+0(FP),F
B	32(F),T;A	76a,H;R	ba;b9:B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31599(SB);E 16a,D
B	m+0(FP),F
B	32(F),T;A	76a,H;ba:
A	l1+12(FP),G
C	8(G),J;A$4,(T)(J*1);A	G,G;K	D,D;SETGT	AL;SETLT	BL;U	BL,J;U	AL,D;v	J,D;E	D,D;B	D,(T)(G*1);bb:A	H,80(F)
f
bc:
f
bd:R	bd;be:R	be

TEXT ·Fn2830(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,64a;C-16(G),F;C	28(J),N;r	32(D),N;A	F,80(D);I(N),$1;Y	a0;A$1,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	ar;W	G,G;W	F,F;R	al;a0:
A	J,l0+8(FP)
A	F,72a;V$48,J;A	J,68a;V$-12,G;A$1,M;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn2785(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	ar;B	32(F),T;K	D,D;S	am;B	·_consts+160(SB),L;A(T)(L*1),L;K	L,L;S	ak
A	l0+8(FP),H
V$56,H;U(H)(T*1),H;I	H,$10;S	a1;A	68a,N;A	N,L;A(L)(T*1),J;C	16(J),L;U(L)(T*1),H;V$8,J;R	a2;a1:A	68a,N;A	N,J;a2:U	SIB,H;V$-2,H;E	H,H;l	H,$17;AD	ai;AY ·Fn2830_jt240(SB),D;R(D)(H*8);c$0x0F;c$0x1F;c$0x80;q$0xD739DD48;c$0x0F;c$0x1F;c$0x80;q$0x28C622B7;R a3;c$0x0F;c$0x1F;c$0x80;q$0xD742F1D0;c$0x0F;c$0x1F;c$0x80;q$0x28BD0E2F;R a4;c$0x0F;c$0x1F;c$0x80;q$0xD743011B;c$0x0F;c$0x1F;c$0x80;q$0x28BCFEE4;R a5;c$0x0F;c$0x1F;c$0x80;q$0xD7400B41;c$0x0F;c$0x1F;c$0x80;q$0x28BFF4BE;R a6;c$0x0F;c$0x1F;c$0x80;q$0xD7319D27;c$0x0F;c$0x1F;c$0x80;q$0x28CE62D8;R a7;c$0x0F;c$0x1F;c$0x80;q$0xD72E8704;c$0x0F;c$0x1F;c$0x80;q$0x28D178FB;R a8;c$0x0F;c$0x1F;c$0x80;q$0xD72E8551;c$0x0F;c$0x1F;c$0x80;q$0x28D17AAE;R a9;c$0x0F;c$0x1F;c$0x80;q$0xD1FDF364;c$0x0F;c$0x1F;c$0x80;q$0x2E020C9B;R aa;c$0x0F;c$0x1F;c$0x80;q$0xD20A1E0F;c$0x0F;c$0x1F;c$0x80;q$0x2DF5E1F0;R af;c$0x0F;c$0x1F;c$0x80;q$0xD201046E;c$0x0F;c$0x1F;c$0x80;q$0x2DFEFB91;R ab;c$0x0F;c$0x1F;c$0x80;q$0xD200F889;c$0x0F;c$0x1F;c$0x80;q$0x2DFF0776;R ac;c$0x0F;c$0x1F;c$0x80;q$0xD20F7E6D;c$0x0F;c$0x1F;c$0x80;q$0x2DF08192;R ad;c$0x0F;c$0x1F;c$0x80;q$0xD21288AB;c$0x0F;c$0x1F;c$0x80;q$0x2DED7754;R ae;c$0x0F;c$0x1F;c$0x80;q$0xD20C5AB2;c$0x0F;c$0x1F;c$0x80;q$0x2DF3A54D;R ag;c$0x0F;c$0x1F;c$0x80;q$0xD20C69FD;c$0x0F;c$0x1F;c$0x80;q$0x2DF39602;R ah;a3:A$8905609,D;R	aj;a4:A$8879606,D;R	aj;a5:A$8482294,D;R	aj;a6:A$8524692,D;R	aj;a7:A$8850815,D;R	aj;a8:A$8423666,D;R	aj;a9:A	J,H;A(H)(T*1),H;V$16,H;A(H)(T*1),H;V$4,H;A(H)(T*1),H;V$20,H;A	H,D;R	aj;aa:A$8987399,D;R	aj;ab:A$8952984,D;R	aj;ac:A$8952703,D;R	aj;ad:A$9017202,D;R	aj;ae:A$9023364,D;R	aj;af:O Hp28(SB);R	as;ag:A$8787396,D;R	aj;ah:A$8524527,D;R	aj;ai:A$8793884,D;aj:A	72a,M;A	M,H;A	D,(T)(H*1);B	F,D;A$1,J;A$8752155,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),D
I	40(D),$0;S	ar;A$1,G;A	68a,F;R	al;ak:B	F,D;A$1,G;A	68a,F;al:A$1,J;W	M,M;A	M,H;A	F,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	ar;R	aq;am:B	·_consts+184(SB),H;U(T)(H*1),H;K	H,H;S	ap;B	F,D;B D,(j);O ·gcasmFwdFn14203(SB)
B	m+0(FP),D
I	40(D),$0;S	ar;B	32(D),F;A	64a,J;C-8(J),H;A	H,76a;B$0,(F)(H*1);V$-8,J;A$8,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn5951(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	ar;I	D,$-1;Y	an;B	32(F),H;A	76a,M;B(H)(M*1),H;R	ao;an:B	F,D;A$27992962,J;B D,(j);A J,8a;O ·gcasmFwdFn5991(SB);B 16a,D
B	m+0(FP),G
I	40(G),$0;S	ar;B	32(G),F;A	76a,H;B	D,(F)(H*1);B	G,F;B	D,H;ao:B	F,D;A$27978404,J;B	H,G;B D,(j);A J,8a;B G,16a;O ·gcasmFwdFn14198(SB)
B	m+0(FP),D
I	40(D),$0;S	ar;B	32(D),T;B	·_consts+184(SB),F;z$1,(T)(F*1);B	D,F;ap:A	64a,H;V$-12,H;A(H)(T*1),G;B	F,D;A$27978404,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn14199(SB)
B	m+0(FP),F
I	40(F),$0;S	ar;aq:A	64a,D;A	D,80(F)
f
ar:
f
as:R	as

TEXT ·Fn29105(SB),$64-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
C	4(M),F;A	F,N;AA$2,F;B	32(D),T;I	F,$-16;Y	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B	T,48a;C	16(F),M;AZ	G,N;C(N)(H*1),J;W	G,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB)
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
B	48a,T;a0:K	G,G;A$0,D;AV	G,D;K	M,M;A$0,G;AV	M,G;W	F,F;R	a2;a1:C(L)(M*4),L;s	F;A	N,G;A	J,H;A	L,J;a2:I	F,D;Y	a7;A	G,N;A	J,L;R	a4;a3:A	J,Q;A(T)(Q*1),Q;A	Q,X;Af$31,Q;W	Q,X;v	Q,X;A	H,Q;V$4,J;AH	G;s	H;I	X,$127;A$127,Z;Ar	Z,X;z	R12B,(T)(Q*1);a4:K	G,G;S	a3;W	G,G;R	a6;a5:A	J,J;z$0,(T)(J*1);s	G;a6:C(G)(H*1),J;I	G,$4;S	a5;R	a1;a7:
f

TEXT ·Fn29267(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),D;C	3172(J),F;A	G,(D)(F*1);A	J,F;W	H,H;A$1,M;A$25386400,N;R	a1;a0:V	M,M;C	136(T),J;s	H;C	32(Q),N;a1:I	H,$11;Y	a4;C(F)(H*4),T;C	3084(T),T;A	T,T;A	M,(D)(T*1);B	·_consts+1392(SB),T;C(T)(H*4),T;A	T,T;A(D)(T*1),T;C(F)(H*4),L;C	2996(L),L;A	L,L;A	T,(D)(L*1);K	T,T;A$0,L;AV	T,L;A	J,T;A	N,Q;R	a3;a2:A	N,X;A(D)(X*1),X;A	J,Z;A	X,(D)(Z*1);C	4(J),Z;A	Z,Z;A	X,d;Af$16,X;AP	d,d;AZ	G,d;V	d,X;A	X,(D)(Z*1);V$8,J;AH	L;V$4,N;a3:K	L,L;S	a2;R	a0;a4:C	2992(F),G;A$11,(D)(G*1)
f

TEXT ·Fn29332(SB),$96-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AK	AL,(D);I	H,G;AT	DL;U	DL,F;I	N,M;AT	R9B;U	R9B,T;K	F,T;S	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
C-1(M),F;A	F,T;AZ	H,F;A	T,L;AZ	G,T;B	32(D),Q;B	Q,80a;A	H,X;v	G,H;A	H,52a;V	J,F;A	F,72a;V	J,T;A	F,Z;R	a2;a0:
f
a1:v	X,F;v	G,T;AH	L;a2:K	L,L;AW	a4;A	F,76a;A	T,64a;A	L,68a;K	G,G;Y	a3;A	F,J;A	G,M;A	T,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	76a,F
A	l0+8(FP),J
A	52a,H
A	l2+16(FP),M
A	l4+24(FP),N
A	64a,T;A	68a,L;B	80a,Q
A	l3+20(FP),X
A	72a,Z;a3:K	H,H;Y	a1;C(G)(F*1),J;C(G)(F*1),F;C-1(F),F;A	F,F;U(Q)(F*1),G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	76a,F
A	l0+8(FP),J
A	52a,H
A	l2+16(FP),M
A	l4+24(FP),N
A	64a,T;A	68a,L;B	80a,Q
A	l3+20(FP),X
A	72a,Z;R	a1;a4:I	N,M;A	M,F;AV	N,M;A	X,H;AZ	F,X;v	F,M;C(X)(J*1),F;R	a6;a5:V	H,F;AH	M;a6:K	M,M;Y	a0;K	H,H;Y	a5;A	F,56a;A	M,60a;A	F,J;A	Z,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	56a,F
A	l3+20(FP),H
A	60a,M;A	72a,Z;R	a5

TEXT ·Fn29459(SB),$48-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AK	AL,(D);I	J,$2;w	a0;A$2,F;R	a1;a0:A$4,F;a1:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
I	J,$5;S	a2;A$1,F;a2:
A	H,l3+20(FP)
A	F,28a;B	32(D),G;B	G,32a;A	H,D;A	F,J;A D,(j);A J,4a;O ·gcasmH287(SB);E 8a,D
A	l1+12(FP),G
A	G,G;B	32a,F;A	D,(F)(G*1);A	28a,H;AZ	D,H
A	l3+20(FP),M
v	H,M
A	l2+16(FP),H
A	H,H;A	M,(F)(H*1)
A	l0+8(FP),N
C-1(N),T;I	T,$1;AM	a4;I	N,$1;Y	a3;I	N,$2;S	a5;B	·_consts+1408(SB),J;C(J)(D*4),D;A	D,D;A(F)(D*1),D;A	D,(F)(G*1)
f
a3:B	·_consts+1400(SB),J;C(J)(D*4),D;A	D,D;A(D)(F*1),D;A	D,(F)(G*1)
f
a4:I	N,$3;Y	a7;I	N,$4;Y	a6;I	N,$5;S	a5;B	·_consts+1432(SB),J;C(J)(D*4),D;A	D,D;A(D)(F*1),D;A	D,(F)(G*1);A$0,(F)(H*1);a5:
f
a6:B	·_consts+1424(SB),J;C(J)(D*4),D;A	D,D;A(D)(F*1),D;A	D,(F)(G*1);B	·_consts+1416(SB),D;C(D)(M*4),D;A	D,D;A(F)(D*1),D;A	D,(F)(H*1)
f
a7:B	·_consts+1408(SB),J;C(J)(D*4),D;A	D,D;A(F)(D*1),D;A	D,(F)(G*1);B	·_consts+1416(SB),D;C(D)(M*4),D;A	D,D;A(F)(D*1),D;A	D,(F)(H*1)
f

TEXT ·Fn29562(SB),$0-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;B	·_consts+1440(SB),T;V	T,M;C	4056(G),T;C	4060(G),L;A(L)(F*1),L;U(M)(F*1),M;A(T)(F*1),T;K	L,L;Y	a1;C	155(L),Q;U(F)(Q*1),Q;AE$7,Q;AF	a0;C	16(L),Q;r	F,Q;y(Q),Q;K	Q,Q;AO	a1;a0:V$20,L;A(F)(L*1),L;A	H,Q;A	L,(F)(Q*1);a1:K	T,T;Y	a3;C	155(T),L;U(F)(L*1),L;AE$7,L;AF	a2;C	16(T),L;r	F,L;y(L),L;K	L,L;AO	a3;a2:V$20,T;A(F)(T*1),T;A	N,L;A	T,(F)(L*1);a3:C	2(H),T;g(T)(F*1),T;I	T,$255;Y	a4;C	2(N),L;g(L)(F*1),L;I	L,T;AT	R9B;U	R9B,T;R	a5;a4:W	T,T;a5:A	H,H;g(F)(H*1),H;I	H,$255;Y	a6;A	N,N;g(F)(N*1),N;I	N,H;AT	SIB;U	SIB,H;R	a7;a6:W	H,H;a7:B	·_consts+1448(SB),N;V	J,N;A(F)(N*1),N;K	N,N;Y	a8;B	·_consts+1456(SB),N;V	N,J;A	G,N;A(F)(N*1),N;C	4(G),L;V(F)(L*1),N;E	M,G;u	G,N;V(F)(J*1),N;k$1,N;R	a9;a8:W	N,N;a9:A	T,D;AQ	H,T;C(H)(H*1),G;AQ	G,D;K	T,T;A$0,G;t	N,G;AZ	G,D
A D,r0+32(FP)
f

TEXT ·Fn29585(SB),$56-44
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
E l6+32(FP),L
AK	AL,(D);K	M,M;Y	a0;A$25567760,F;R	a1;a0:A$25567792,F;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	T,l5+28(FP)
A	L,l6+32(FP)
B	32(D),Q;V	F,G;A	G,G;U(G)(Q*1),G;I	G,$15;Y	a5;I	G,$16;Y	a4;I	G,$13;Y	a2;C	1(H),F;R	a3;a2:W	F,F;a3:A	G,44a;A	T,H;r	Q,H;C	1(T),X;r	Q,X;y(X),X;y(H),H;K	X,X;AO	ag;I	H,$5;SETLT	R13B;U	R13B,Z;I	X,$5;SETCC	R15B;U	R15B,d;K	Z,d;S	am;W	Z,Z;R	ao;a4:A$-2147450880,G;R	ab;a5:K	N,N;Y	aa;A	T,J;B D,(j);A J,8a;O ·gcasmFwdFn29575(SB);E 16a,D
B	m+0(FP),G
B	32(G),G;U	AL,F
A	l6+32(FP),H
C(F)(H*1),M;C	1160(M),M;A	M,M;U(M)(G*1),M;K	M,M;Y	a8;I	M,$1;Y	ad
A	l2+16(FP),J
K	J,J;Y	a6;A$4,D;R	a7;a6:W	D,D;a7:AA$5,F;V	H,F;V	D,F;I	M,$4;A$4,N;Ar	N,M;s	M
A	l5+28(FP),N
R	af;a8:A$1,D;a9:K	D,D;S	ac
A	l0+8(FP),J
A	l2+16(FP),M
A	l5+28(FP),T
A	H,L;B	G,Q;aa:C(T)(M*1),G;A	G,G;r	Q,G;y(G),G;C(L)(G*4),G;C	1192(G),G;A	G,G;A(Q)(G*1),G;ab:A	J,F;A	G,(Q)(F*1);A$1,D
A D,r0+40(FP)
f
ac:W	D,D
A D,r0+40(FP)
f
ad:W	D,D;R	a9;ae:AH	M;V$8,F;af:I	M,$1;Y	ad;A	F,T;A(T)(G*1),T;C(N)(J*1),L;A	L,L;r	G,L;y(L),L;C(H)(L*4),L;C	1192(L),L;A	L,L;A(G)(L*1),L;I	L,T;S	ae;A$1,D;R	a9;ag:y	SIB,H;U	SIB,H;C(H)(L*1),X;C	1160(X),X;A	X,X;U(Q)(X*1),X;I	F,X;AN	ai;AA$5,H;C(H)(L*1),G;C(G)(F*8),H;K	M,M;Y	ah;C(G)(F*8),F;C	4(F),F;A	F,F;A(F)(Q*1),G;R	ab;ah:A	H,F;A(F)(Q*1),G;R	ab;ai:K	N,N;Y	al;A	T,J;B D,(j);A J,8a;O ·gcasmFwdFn29575(SB);E 16a,D
B	m+0(FP),G
B	32(G),G;U	AL,F
A	l6+32(FP),H
C(F)(H*1),F;C	1160(F),F;A	F,F;U(F)(G*1),F;A	44a,M;I	M,$13;Y	aj;I	M,$14;S	aj;I	F,$2;AC	aj;A$1,D;R	ak;aj:W	D,D;ak:K	D,D;S	ac
A	l0+8(FP),J
A	l2+16(FP),M
A	l5+28(FP),T
A	H,L;B	G,Q;al:C(T)(M*1),F;A	F,F;r	Q,F;y(F),F;C(L)(F*4),F;C	1192(F),F;A	F,F;A(Q)(F*1),G;R	ab;am:C(H)(X*4),H;C-13(H),H;R	ag;an:s	Z;A	44a,G;ao:I	Z,$9;Y	am;B	·_consts+1464(SB),d;V	Z,d;U(d)(Q*1),d;U	SIB,G;I	d,G;S	an;B	·_consts+1472(SB),G;V	Z,G;U(G)(Q*1),G;U	R12B,d;I	G,d;S	an;C	20(Z),H;A	44a,G;R	ag

TEXT ·Fn29633(SB),$0-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C(H)(G*8),N;W	D,D;B$9223372036854775807,T;A$-1,L;R	a1;a0:C(M)(G*4),Q;V	D,Q;A	Q,Q;A(F)(Q*1),Q;A	N,X;B(X)(F*1),X;V$32,D;V$64,N;I	L,Q;Ag	L,Q;l	T,X;CMOVQLT	T,X;B	X,T;A	Q,L;a1:I	D,$128;S	a0;V$-13,J;A	J,N;AA$5,J;V	M,J;C(J)(G*4),J;A	J,J;A(F)(J*1),J;AA$6,N;V	N,H;C(H)(G*8),G;A	G,G;B(G)(F*1),G;A	L,F;Al	X0,X0;Au	F,X0;MOVSS	·gcf32_3f900000(SB),X1;MULSS	X1,X0;Al	X2,X2;Au	J,X2;UCOMISS	X0,X2;SETHI	DL;U	DL,F;B$9223372036854775807,J;l	G,J;Y	a2;l	T,G;Y	a2;Al	X0,X0;Au	G,X0;Al	X2,X2;Au	T,X2;MULSS	X1,X2;UCOMISS	X2,X0;SETHI	CL;U	CL,G;k	G,F;a2:A	F,D
A D,r0+24(FP)
f

TEXT ·Fn29777(SB),$136-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AK	AL,(D);I	N,$33;S	a0;A$16,L;R	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B	32(D),F;B	·_consts+1480(SB),X;V	G,X;A(X)(F*1),X;A(F)(X*1),X;U(X)(F*1),X;Ac$1336,M,Z;C(Z)(G*1),d;C	244(d),d;A	d,d;A(d)(F*1),d;C(Z)(G*1),Z;C	248(Z),Z;A	Z,Z;A(Z)(F*1),Z;V	d,d;C(d)(X*4),X;C(X)(Z*1),X;C	24791040(X),X;A	X,X;U(X)(F*1),N;A	N,116a;A$16,T;A$1,L;W	Q,Q;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;A L,32a;A Q,36a;O ·gcasmFwdFn29797(SB);B 40a,D
B	m+0(FP),F
I	40(F),$0;S	a1;B	32(F),X
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	116a,N
A	l1+12(FP),G
W	T,T;A$16,L;R	a3;a1:W	D,D
A D,r0+32(FP)
f
a2:s	T;a3:I	T,$2;Y	a6;A	T,112a;B	·_consts+1536(SB),Z;C(Z)(T*4),Z;A	Z,Z;A(X)(Z*1),Z;A	Z,100a;C-17(Z),d;A$33,Q;R	a5;a4:A	108a,G;A	100a,Z;C(Z)(G*1),d;A	92a,Q;AH	Q
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	116a,N;A	112a,T;A	96a,L;a5:I	Q,$1;Y	a2;I	d,$-33;AF	a2;A	Q,92a;B	D,120a;A	L,104a;A	d,108a;C	33(d),T;A	T,96a;B	F,D;A$1,L;W	Q,Q;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;A L,32a;A Q,36a;O ·gcasmFwdFn29797(SB);B 40a,D
B	m+0(FP),F
I	40(F),$0;S	a1;B	32(F),X;B	120a,Z;l	D,Z;AW	a4;B	Z,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	116a,N;A	112a,T;A	104a,L;R	a2;a6:A	L,D
A D,r0+32(FP)
f

TEXT ·Fn29870(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);K	G,G;AO	a1;B	32(D),D;A	G,F;k$3,G;I	F,$4;AF	a0;A	J,H;W	N,N;R	a7;a0:W	F,F;R	a2;a1:
f
a2:C(J)(F*4),F;R	a4;a3:AH	G;V$4,F;a4:A	F,J;A(D)(J*1),H;I	H,$16777215;AD	a5;A	M,(D)(J*1);a5:I	G,$1;S	a3;R	a1;a6:V$16,J;A	T,F;a7:A	J,T;A(D)(T*1),L;I	L,$16777215;AD	a8;A	M,(D)(T*1);a8:C	4(J),T;A	T,T;A(D)(T*1),L;I	L,$16777215;AD	a9;A	M,(D)(T*1);a9:C	8(J),T;A	T,T;A(D)(T*1),L;I	L,$16777215;AD	aa;A	M,(D)(T*1);aa:C	12(J),T;A	T,T;A(D)(T*1),L;I	L,$16777215;AD	ab;A	M,(D)(T*1);ab:V$4,N;A	F,T;k$2147483644,F;I	F,N;S	a6;K	G,G;Y	a1;A	H,J;A	N,F;R	a2

TEXT ·Fn29895(SB),$0-12
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),D;C	95(J),G;U(D)(G*1),G;C	99(J),F;z	CL,(D)(F*1);C	98(J),F;z	CL,(D)(F*1);C	97(J),F;z	CL,(D)(F*1);C	96(J),F;z	CL,(D)(F*1);C	31(J),F;U(F)(D*1),F;C	63(J),H;U(H)(D*1),H;C(H)(F*1),M;C	1(M),M;u$1,M;C	32(J),N;z	DIB,(D)(N*1);C(H)(G*1),N;C(H)(G*1),T;C	1(T),T;u$1,T;C	64(J),L;z	R9B,(D)(L*1);C	2(J),L;z	DIB,(D)(L*1);C	34(J),M;z	R9B,(D)(M*1);C-1(J),M;A	M,M;U(D)(M*1),M;C(M)(F*1),T;C	1(T),T;u$1,T;A	J,L;z	R9B,(D)(L*1);C(F)(G*1),T;C(T)(H*2),T;C	2(T),T;u$2,T;C	33(J),L;z	R9B,(D)(L*1);V	M,H;C(H)(F*2),F;C	2(F),F;u$2,F;C	1(J),H;z	DL,(D)(H*1);C(N)(G*2),F;C	2(F),F;u$2,F;C	65(J),H;z	DL,(D)(H*1);C	3(J),H;z	R9B,(D)(H*1);C	35(J),H;z	DL,(D)(H*1);C	67(J),F;z	CL,(D)(F*1);C	66(J),F;z	CL,(D)(F*1)
f

TEXT ·Fn30149(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),D;C	28(J),F;A$0,(D)(F*1);A	J,H;B$0,(D)(H*1);C	8(J),N;B$-34359738114,T;B	T,(D)(N*1);C	16(J),N;A	G,(D)(N*1);C(M)(G*1),T;C	20(J),L;A	T,(D)(L*1);C(M)(G*1),T;C-7(T),T;C	24(J),L;I	M,$7;A	G,Q;Ak	T,G;A	G,(D)(L*1);I	Q,G;AF	a1;C	12(J),G;A$0,(D)(G*1);K	M,M;Y	a0;C	1(Q),G;A	G,(D)(N*1);A	Q,G;U(D)(G*1),G;B	G,(D)(H*1)
f
a0:A$1,(D)(F*1)
f
a1:C	12(J),G;A$48,(D)(G*1);C	7(Q),G;A	G,(D)(N*1);A	Q,G;B(D)(G*1),G;B	G,F;AB$56,G;B	F,J;k$65280,F;AB$40,F;ORQ	G,F;B	J,G;k$16711680,J;AB$24,J;A$4278190080,M;ANDQ	G,M;AB$8,M;ORQ	J,M;ORQ	F,M;B	G,F;Aj$40,G;k$65280,G;B	F,J;Aj$8,F;A$4278190080,N;ANDQ	F,N;Aj$24,J;k$16711680,J;ORQ	J,N;ORQ	N,G;ORQ	M,G;Aj$8,G;B	G,(D)(H*1)
f

TEXT ·Fn30163(SB),$88-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	12(J),H;A(F)(H*1),H;I	H,$-8;S	a8;C	20(J),H;A(H)(F*1),N;A	N,T;A	M,L;r	L,T;B$4294967296,L;l	L,T;w	a7
A	M,l2+16(FP)
A	H,68a;C	24(J),L;A(L)(F*1),Q;I	Q,T;AF	a0;C	16(J),T;A(T)(F*1),T;R	a4;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	L,64a;C(Q)(Q*1),N;I	N,T;Ak	N,T;I	T,$1024;A$1024,N;CMOVLLS	N,T;A	T,52a;A	T,N;l	N,$2147418112;w	a1;W	N,N;R	a2;a1:A	T,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,H
A	l2+16(FP),M
A	52a,T;A	64a,L;A	D,N
B	m+0(FP),D
a2:K	N,N;Y	a6;A	N,56a;A(F)(H*1),Q;K	Q,Q;Y	a3;B	F,72a;C	16(J),H;A(F)(H*1),G;A	N,J;A	Q,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
B	72a,F
A	l0+8(FP),J
a3:C	16(J),G;A	G,60a;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	64a,G;A	52a,H;A	H,(F)(G*1);A	60a,G;A	56a,N;A	N,(F)(G*1);A	68a,G;A(G)(F*1),H
A	l1+12(FP),G
A	l2+16(FP),M
A	N,T;A	H,N;A	68a,H;a4:K	M,M;Y	a5;B	F,72a;C(N)(T*1),J;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);B	72a,F;A	68a,H
A	l2+16(FP),M
a5:V	M,(F)(H*1);A$1,D;R	a9;a6:C	28(J),G;A$1,(F)(G*1);W	D,D
A D,r0+24(FP)
f
a7:C	28(J),G;A$1,(F)(G*1);W	D,D
A D,r0+24(FP)
f
a8:W	D,D;a9:
A D,r0+24(FP)
f

TEXT ·Fn30205(SB),$64-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);K	M,M;AO	a0;B	32(D),F;B	F,48a;R	a2;a0:
f
a1:AH	M;V$4,J;V$4,G;B	Q,F;a2:A	J,H;A(H)(F*1),N;I	N,$-16777217;AD	a6;A	G,T;A	N,L;u$24,N;A(T)(F*1),T;K	N,N;Y	a4;A	L,36a;C-256(N),Q;Aw	Q;A	T,X;u$24,T;AZ	T,Q;u$8,Q;C(Q)(N*1),T;U	R9B,Z;K	Z,Z;S	a3;B	H,40a;A	X,32a;A	N,28a;A	Q,24a;A	T,8a;A	Z,4a;A	G,16a;A	M,12a;A	J,20a;O ·gcasmH290(SB);A	4a,D;K	D,D;A	16a,G;B	48a,F;A	20a,J;B	40a,H;A	12a,M;A	28a,N;A	8a,T;A	36a,L;A	24a,Q;A	32a,X;A	D,Z;a3:Y	a8;U	R12B,d;AZ	Q,d;U	R10B,D;AZ	N,D;V	D,d;AA$24,T;A	X,D;u$8,X;U	R12B,X;AZ	Q,X;u$8,L;U	R10B,L;AZ	N,L;V	X,L;u$16,D;U	AL,X;AZ	X,Q;A	36a,X;u$16,X;U	R12B,X;AZ	X,N;V	Q,N;A$16777216,D;B	F,Q;W	F,F;DIVL	Z;AZ	D,d;u$24,d;AQ	d,T;AZ	D,L;u$16,L;k$65280,L;AQ	L,T;AZ	D,N;u$8,N;k$16711680,N;AQ	N,T;R	a5;a4:B	F,Q;a5:A	T,(Q)(H*1);R	a7;a6:B	F,Q;a7:I	M,$1;S	a1;R	a0;a8:O	Tdiv(SB);AR	D,D

TEXT ·Fn30410(SB),$16-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AK	AL,(D);K	N,N;AO	a0;B	32(D),D;C	112(J),F;A(F)(D*1),F;K	F,F;Y	a0
A	G,l1+12(FP)
A	F,4a;V$456,J;A(J)(D*1),J;V$36,J;A(J)(D*1),J;R	a2;a0:
f
a1:s	M;V$4,H;AH	N
A	l1+12(FP),G
A	4a,F;a2:C	8(G),T;A(T)(D*1),T;C(T)(M*4),T;A	T,T;C	4(G),L;A(L)(D*1),L;C(L)(M*4),L;A	L,L;A	G,Q;A(Q)(D*1),Q;C(Q)(M*4),Q;A	Q,Q;A	H,X;A(T)(D*1),T;A(L)(D*1),L;A(Q)(D*1),Q;A(X)(D*1),X;A	F,Z;R	a4;a3:AH	F;s	L;s	T;s	Q;s	X
A	l1+12(FP),G
A	4a,Z;a4:A	T,d;U(d)(D*1),d;C(J)(d*4),d;C	2048(d),d;A	d,d;A	L,Z;U(Z)(D*1),Z;C(J)(Z*4),Z;C	1024(Z),Z;A	Z,Z;A(D)(Z*1),Z;A	Q,G;U(G)(D*1),G;C(J)(G*4),G;A	G,G;V(D)(G*1),Z;V(D)(d*1),Z;u$16,Z;A	X,G;z	R13B,(D)(G*1);I	F,$1;S	a3;I	N,$2;AN	a1;R	a0

TEXT ·Fn30490(SB),$0-32
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
B	32(D),D;A	M,G;A(D)(G*1),G;A	H,F;V(D)(F*1),G;g	G,G;A	N,F;A	G,(D)(F*1);I	T,$1;Y	a1;C-1(T),F;AE$0,F;AC	a0;C	4(M),J;C	4(H),L;A(D)(L*1),L;V	G,L;u$1,L;V(D)(J*1),L;g	L,G;C	4(N),J;A	G,(D)(J*1);C-2(T),F;V$4,M;V$4,H;V$4,N;a0:I	T,$2;Y	a1;C	8(M),J;V$8,H;C	8(N),M;R	a3;a1:
f
a2:V$-2,F;V$8,J;V$8,H;V$8,M;a3:C-4(J),N;A	N,N;C-4(H),T;A	T,T;V(D)(T*1),G;u$1,G;V(D)(N*1),G;g	G,G;C-4(M),N;A	N,N;A	G,(D)(N*1);A	J,N;A	H,T;A(D)(T*1),T;V	T,G;u$1,G;V(D)(N*1),G;g	G,G;A	M,N;A	G,(D)(N*1);I	F,$2;S	a2;R	a1

TEXT ·Fn31289(SB),$80-12
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	100(J),H;C	372(J),M;A(M)(F*1),N;A(H)(F*1),H;A	H,56a;K	N,N;Y	a0;A	M,60a;C	364(J),T;A(T)(F*1),T;K	T,T;Y	a6;A	N,52a;A	T,36a;R	a8;a0:C	380(J),M;A(M)(F*1),N;K	N,N;Y	a1;A	M,60a;C	376(J),T;A(F)(T*1),T;K	T,T;Y	a2;A	N,48a;A	T,32a;R	a5;a1:C	376(J),D;A$0,(F)(D*1);C	364(J),D;B$0,(F)(D*1);C	360(J),D;AG$0,(F)(D*1)
f
a2:A	H,J;A	N,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn30730(SB)
B	m+0(FP),F
I	40(F),$0;S	a3;B	32(F),F;A	60a,D;A$0,(F)(D*1)
A	l0+8(FP),J
R	a1;a3:
f
a4:A	H,N;A	56a,H;a5:A	N,40a;C	8(N),M;A	M,M;B	M,64a;A(F)(M*1),G;A	H,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn30730(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),F;B	64a,H;A$0,(F)(H*1);A	40a,H;V$12,H;A	32a,M;C(M)(M*2),N;A	48a,T;C(T)(N*4),N;I	N,H;AD	a4;A	60a,M;A(M)(F*1),N;A	56a,H;R	a2;a6:A	H,J;A	N,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn30730(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),F;A	60a,M;A$0,(F)(M*1)
A	l0+8(FP),J
A	56a,H;R	a0;a7:A	H,N;A	56a,H;a8:A	N,44a;C	16(N),M;A	M,M;B	M,64a;A(F)(M*1),G;A	H,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn30730(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),F;B	64a,H;A$0,(F)(H*1);A	44a,H;V$20,H;A	36a,M;C(M)(M*4),N;A	52a,T;C(T)(N*4),N;I	N,H;AD	a7;A	60a,M;A(M)(F*1),N;A	56a,H;R	a6

TEXT ·Fn31316(SB),$16-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	4(G),H;A(F)(H*1),N;A	G,T;A(F)(T*1),T;I	T,N;S	a0;W	G,G;R	a8;a0:V$928,J;A(J)(F*1),J;K	J,J;S	a1;W	G,G;R	a8;a1:V$8,G;A(G)(F*1),T;A	N,L;AA$2,N;A	T,Q;v	N,T;C-4(T),N;C	28(J),T;A(T)(F*1),T;I	T,N;w	a2;W	G,G;R	a8;a2:I	T,Q;w	a3;W	G,G;R	a8;a3:C	24(J),X;A(X)(F*1),X;C(T)(X*4),X;C	4(X),X;I	X,N;AD	a4;W	G,G;R	a8;a4:C	80(J),N;A(N)(F*1),N;C	84(J),X;V(F)(X*1),N;C-4(N),X;I	Q,X;w	a5;W	G,G;R	a8;a5:A	H,4a;C	3(Q),X;U(X)(F*1),X;C	2(Q),Z;U(Z)(F*1),Z;A	Q,d;U(F)(d*1),d;C	1(Q),D;U(D)(F*1),D;C	4(M),H;z$0,(F)(H*1);AA$24,d;C(d)(T*1),H;AA$16,D;V	D,H;AA$8,Z;V	Z,H;V	X,H;V$36,J;A(J)(F*1),J;I	J,H;w	a6;W	G,G;R	a8;a6:I	N,H;w	a7;A	M,J;A	H,(F)(J*1);C	4(Q),J;A	J,(F)(G*1);C	1(L),G;A	4a,J;A	G,(F)(J*1);I	N,H;a7:SETHI	CL;U	CL,G;a8:A	G,D
A D,r0+24(FP)
f

TEXT ·Fn31514(SB),$136-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),M;A	M,76a;C-32(M),N;A	N,80(D);A	H,H;B	H,112a;A$-1,(F)(H*1);C-12(M),H;A	80(D),N;A	N,72a;C-16(N),T;A	T,80(D);A	H,H;B	H,104a;B$0,(F)(H*1);C-4(M),H;A	H,92a;A$0,(F)(H*1);A	J,H;B	H,96a;C-4(N),H;A	H,88a;C	8(J),H;A	H,84a;A(H)(F*1),G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31500(SB)
B	m+0(FP),D
B	32(D),F;B	96a,H;A(H)(F*1),M;A	88a,N;A	M,(F)(N*1);A	84a,T;A(T)(F*1),G;I	G,M;w	a7;A	M,L;U(L)(F*1),Q;I	Q,$123;Y	a3;I	Q,$91;Y	a1;I	Q,$40;Y	a0;B	104a,G;A	M,(F)(G*1);U(L)(F*1),G
A	l0+8(FP),J
C	12(J),H;A	H,80a;I	G,$47;A$1,G;A$4,H;AI	H,G;A	92a,H;A	G,(F)(H*1);B D,(j);A J,8a;O ·gcasmFwdFn31501(SB)
B	m+0(FP),D
B	32(D),G;B	96a,F;A(F)(G*1),H;A	88a,M;A	H,(G)(M*1);A	80a,N;A(N)(G*1),N;K	N,N;Y	a5;R	b0;a0:B	104a,H;A	M,(F)(H*1);A	92a,H;A$2,(F)(H*1);A	72a,J;V$-4,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31503(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a4;B	F,D;B	96a,F;A	88a,M;B	H,G;R	b0;a1:A	G,56a;B	104a,N;A	M,(F)(N*1);A	92a,N;A$3,(F)(N*1);s	M;A	M,(F)(H*1)
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31500(SB)
B	m+0(FP),D
B	32(D),F;B	96a,H;A(H)(F*1),M;A	56a,N;I	M,N;AF	a2
A	l0+8(FP),J
R	ba;a2:A$1,G;R	b5;a3:B	104a,H;A	M,(F)(H*1);A	92a,H;A$3,(F)(H*1);A	72a,J;V$-4,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31502(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;S	a6;a4:A	88a,M;A(H)(M*1),N;B	F,D;B	96a,F;B	H,G;A	N,H;a5:A	76a,N;C-8(N),T;A	H,(G)(T*1);R	b1;a6:B	F,D;B	96a,F;A	88a,M;B	H,G;R	b0;a7:A	72a,M;A	M,80(D);A	92a,M;A(F)(M*1),M;I	M,$3;S	a9;A	76a,M;C-12(M),N;A(N)(F*1),N;s	N;C-8(M),L;A(F)(H*1),Q;A	N,(F)(H*1);A(F)(L*1),L;AH	L;A(F)(T*1),X;A	L,(F)(T*1);I	L,N;w	a8;A	Q,68a;A	X,64a
A	l1+12(FP),G
R	ac;a8:
A	l1+12(FP),G
R	aa;a9:A	76a,G;A	G,80(D)
f
aa:B	F,120a;A	X,(F)(T*1);A	Q,(F)(H*1)
A	l1+12(FP),F
v	F,G;A	G,D;A$12,J;A D,(j);A J,4a;O ·gcasmH287(SB);E 8a,D;B	112a,G;B	120a,F;A	D,(F)(G*1)
B	m+0(FP),D
R	a9;ab:A	X,G;ac:A	G,52a;C-24(M),H;A	80(D),N;A	N,60a;V$-16,N;A	N,80(D);A	H,H;B	H,104a;B$0,(F)(H*1);C-16(M),H;A	H,92a;A$0,(F)(H*1);A(F)(T*1),G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31500(SB)
B	m+0(FP),D
B	32(D),F;B	96a,H;A(H)(F*1),M;A	60a,J;C-4(J),N;A	M,(F)(N*1);A	84a,T;A(T)(F*1),G;I	G,M;w	ao;A	N,88a;A	M,L;U(L)(F*1),Q;I	Q,$123;Y	ag;I	Q,$91;Y	ae;I	Q,$40;Y	ad;B	104a,G;A	M,(F)(G*1);U(L)(F*1),G
A	l0+8(FP),J
C	12(J),H;A	H,80a;I	G,$47;A$1,G;A$4,H;AI	H,G;A	92a,H;A	G,(F)(H*1);B D,(j);A J,8a;O ·gcasmFwdFn31501(SB)
B	m+0(FP),D
B	32(D),G;B	96a,F;A(F)(G*1),H;A	88a,M;A	H,(G)(M*1);A	80a,N;A(N)(G*1),N;K	N,N;Y	ai;R	ak;ad:B	104a,H;A	M,(F)(H*1);A	92a,H;A$2,(F)(H*1);V$-4,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31503(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	ah;B	F,D;B	96a,F;A	88a,M;B	H,G;R	ak;ae:A	G,48a;B	104a,N;A	M,(F)(N*1);A	92a,N;A$3,(F)(N*1);s	M;A	M,(F)(H*1)
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31500(SB)
B	m+0(FP),D
B	32(D),F;B	96a,H;A(H)(F*1),M;A	48a,N;I	M,N;AF	af
A	l0+8(FP),J
R	az;af:A$1,G;R	au;ag:B	104a,H;A	M,(F)(H*1);A	92a,H;A$3,(F)(H*1);V$-4,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31502(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;S	aj;ah:A	88a,M;A(H)(M*1),N;B	F,D;B	96a,F;B	H,G;A	N,H;ai:A	76a,N;C-20(N),T;A	H,(G)(T*1);R	al;aj:B	F,D;B	96a,F;A	88a,M;B	H,G;ak:A	76a,N;C-20(N),T;A(G)(T*1),H;al:K	H,H;Y	am;A	92a,H;R	an;am:A	92a,H;A$0,(G)(H*1);B	104a,T;A$0,(G)(T*1);an:A(G)(M*1),M;A	M,(G)(F*1);A	60a,J;B	F,H;A	84a,T;B	G,F;ao:A	J,80(D);A	92a,M;A(F)(M*1),M;K	M,M;Y	as
A	l1+12(FP),N
K	N,N;S	ap;A	76a,M
A	l2+16(FP),L
A	52a,X;R	ar;ap:
A	l2+16(FP),L
C(L)(L*2),Q;C(N)(Q*4),Q;A	52a,X;I	X,Q;AF	aq;A	76a,M;R	ar;aq:C	8(X),Q;A	M,(F)(Q*1);A	76a,M;C-24(M),Q;B(F)(Q*1),Q;A	X,Z;B	Q,(F)(Z*1);ar:A(F)(H*1),Q;A(F)(T*1),Z;V$12,X;I	Z,Q;AD	ab;A	68a,Q;A	X,G;A	64a,X;R	aa;as:A	68a,Q;A	64a,X;A	52a,G;R	aa;at:A	M,N;B	G,F;A	40a,G;A	H,M;B	96a,H;au:
A	l0+8(FP),J
C	12(J),T;A(F)(T*1),T;K	T,T;S	az;A	M,T;U(F)(T*1),T;I	T,$91;Y	av;I	T,$93;S	aw;I	G,$1;AO	ax;AH	G;R	aw;av:s	G;aw:A	G,40a;B D,(j);A J,8a;O ·gcasmFwdFn31501(SB)
B	m+0(FP),D
B	32(D),G;A	84a,F;A(F)(G*1),G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31500(SB)
B	m+0(FP),D
B	32(D),G;B	96a,F;A(F)(G*1),H;A	48a,M;I	H,M;AF	at;R	ay;ax:C	1(M),T;A	76a,N;C-20(N),L;A	T,(F)(L*1);A	88a,M;A	T,(F)(M*1);A	92a,H;B	F,G;B	96a,F;R	an;ay:
A	l0+8(FP),J
B	G,F;A	H,M;B	96a,H;az:A	88a,N;A	M,(F)(N*1);A	N,M;B	F,G;B	H,F;R	ak;b0:A	76a,N;C-8(N),T;A(G)(T*1),H;b1:K	H,H;Y	b2;A	92a,H;R	b3;b2:A	92a,H;A$0,(G)(H*1);B	104a,T;A$0,(G)(T*1);b3:A(G)(M*1),M;A	M,(G)(F*1);B	F,H;A	84a,T;B	G,F;R	a7;b4:A	M,N;B	G,F;A	44a,G;A	H,M;B	96a,H;b5:
A	l0+8(FP),J
C	12(J),T;A(F)(T*1),T;K	T,T;S	ba;A	M,T;U(F)(T*1),T;I	T,$91;S	b6;s	G;R	b7;b6:I	T,$93;S	b7;I	G,$1;AO	b8;AH	G;b7:A	G,44a;B D,(j);A J,8a;O ·gcasmFwdFn31501(SB)
B	m+0(FP),D
B	32(D),G;A	84a,F;A(F)(G*1),G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn31500(SB)
B	m+0(FP),D
B	32(D),G;B	96a,F;A(F)(G*1),H;A	56a,M;I	H,M;AF	b4;R	b9;b8:C	1(M),T;A	76a,N;C-8(N),L;A	T,(F)(L*1);A	88a,M;A	T,(F)(M*1);A	92a,H;B	F,G;B	96a,F;R	b3;b9:
A	l0+8(FP),J
B	G,F;A	H,M;B	96a,H;ba:A	88a,N;A	M,(F)(N*1);A	N,M;B	F,G;B	H,F;R	b0

TEXT ·Fn31851(SB),$88-32
P
B m+0(FP),D
E l0+8(FP),J
AJ l1+16(FP),X0
E l2+24(FP),G
E l3+28(FP),M
A	80(D),H;A	96(D),N;A	H,T;v	N,H;I	H,$65536;AN	a0;O Hp28(SB);R	at;a0:B	32(D),H;C-272(T),N;A	N,80(D);C	76(J),N;A(N)(H*1),N;K	N,N;Y	aj
B	D,m+0(FP)
A	J,l0+8(FP)
AJ	X0,l1+16(FP)
A	G,l2+24(FP)
A	M,l3+28(FP)
A	T,60a;C-4(T),L;A	L,56a;A$0,(H)(L*1);A	N,Q;A(Q)(H*1),Q;C-4(Q),X;A	X,X;A(X)(H*1),X;V$4,X;A(X)(H*1),X;B	·_consts+1544(SB),Z;A(Z)(H*1),Z;I	Z,X;Y	aa;V$12,Q;r	Q,H;E(H),H;B	64(D),Q;l	Q,H;w	as;B	56(D),Q;AB$4,H;B(H)(Q*1),X;B	8(H)(Q*1),F;B	Ty6(SB),H;l	X,H;S	ar;B(F),G;A	N,J;n$-24;O	G;n$24
B	m+0(FP),G
I	40(G),$0;S	ak;K	D,D;S	a1;B	G,D;A	60a,T;R	aj;a1:A	D,52a;B	32(G),N;A	60a,T;C-4(T),L;A	L,L;A(L)(N*1),Q;K	Q,Q;AM	a8
AJ	l1+16(FP),X0
AJ	·gcf64_43846a3eddf8cd80(SB),X1;AS	X1,X0;w	a3;C	140(D),Q;U(N)(Q*1),Q;AE$4,Q;AC	a2;AJ	·gcf64_43846a3eddf8cd80(SB),X0;R	a7;a2:A$1,(N)(L*1);R	a8;a3:AJ	·gcf64_c384763b62073280(SB),X1;AS	X0,X1;w	a5;C	140(D),Q;U(N)(Q*1),Q;AE$4,Q;AC	a4;AJ	·gcf64_c384763b62073280(SB),X0;R	a7;a4:A$1,(N)(L*1);R	a8;a5:B	L,64a;B	G,D;B D,(j);AJ X0,8a;O ·gcasmFwdFn34592(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Y	a6;B	64a,T;A$1,(F)(T*1);A	52a,D;A	60a,T;B	F,N;R	a8;a6:A	52a,J;C	140(J),H;U(H)(F*1),Q;A	J,D;B	F,N
AJ	l1+16(FP),X0
a7:B	N,72a;C	128(D),F;AJ	X0,(N)(F*1);k$240,Q;AQ$9,Q;C	140(D),F;z	R11B,(N)(F*1);C	4(D),J;B	G,D;W	G,G;A$120,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB);A	52a,J;C	124(J),F;B	72a,N;z$2,(N)(F*1);A	J,D
B	m+0(FP),G
A	60a,T;a8:A	56a,L;A(N)(L*1),L;K	L,L;AM	a9
A	l0+8(FP),J
A	J,L;A(N)(L*1),L;V$32,L;r	L,N;E(N),N;B	64(G),L;l	L,N;w	aq;B	56(G),L;AB$4,N;B(N)(L*1),Q;B	8(N)(L*1),F;B	Ty7(SB),N;l	Q,N;S	ap;B(F),N
A	l2+24(FP),M
A	l3+28(FP),H
A	D,T;B	G,D;A	T,G;n$-24;O	N;n$24
B	m+0(FP),D
I	40(D),$0;S	ak;B	32(D),N;A	52a,D
B	m+0(FP),G
A	60a,T;a9:A	D,H;A(N)(H*1),H;V$4,H;r	N,H;E(H),H;B	64(G),M;l	M,H;w	ao;B	56(G),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),J;l	N,J;S	an;B(F),H;A	D,J;B	G,D;n$-24;O	H;n$24
B	m+0(FP),G
I	40(G),$0;S	ak;B	G,D;A	60a,T;R	aj;aa:C-264(T),J;A	N,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn32116(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ak;A	D,48a;B	32(F),N;A	60a,T;C-4(T),L;A	L,L;A(L)(N*1),Q;K	Q,Q;AM	ah
AJ	l1+16(FP),X0
AJ	·gcf64_43846a3eddf8cd80(SB),X1;AS	X1,X0;w	ac;C	140(D),Q;U(N)(Q*1),Q;AE$4,Q;AC	ab;AJ	·gcf64_43846a3eddf8cd80(SB),X0;R	ag;ab:A$1,(N)(L*1);R	ah;ac:AJ	·gcf64_c384763b62073280(SB),X1;AS	X0,X1;w	ae;C	140(D),Q;U(N)(Q*1),Q;AE$4,Q;AC	ad;AJ	·gcf64_c384763b62073280(SB),X0;R	ag;ad:A$1,(N)(L*1);R	ah;ae:B	L,64a;B	F,D;B D,(j);AJ X0,8a;O ·gcasmFwdFn34592(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Y	af;B	64a,T;A$1,(F)(T*1);A	48a,D;A	60a,T;B	F,N;B	G,F;R	ah;af:A	48a,J;C	140(J),H;U(H)(F*1),Q;A	J,D;B	F,N
AJ	l1+16(FP),X0
B	G,F;ag:B	N,72a;C	128(D),H;AJ	X0,(N)(H*1);k$240,Q;AQ$9,Q;C	140(D),H;z	R11B,(N)(H*1);C	4(D),J;B	F,D;W	G,G;A$120,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB);A	48a,J;C	124(J),F;B	72a,N;z$2,(N)(F*1);A	J,D
B	m+0(FP),F
A	60a,T;ah:A	56a,L;A(N)(L*1),L;K	L,L;AM	ai
A	l0+8(FP),J
A	J,L;A(N)(L*1),L;V$32,L;r	L,N;E(N),N;B	64(F),L;l	L,N;w	am;B	56(F),L;AB$4,N;B(N)(L*1),Q;B	8(N)(L*1),N;B	Ty7(SB),L;l	Q,L;S	al;B(N),T;A	D,G
A	l2+24(FP),M
A	l3+28(FP),H
B	F,D;B	N,F;n$-24;O	T;n$24
B	m+0(FP),D
I	40(D),$0;S	ak;A	48a,D
B	m+0(FP),F
ai:A	D,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn31667(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	ak;B	G,D;A	60a,T;aj:A	T,80(D)
f
ak:
f
al:B	Q,D;B	L,J;B	Ty1(SB),G;O	Tsig(SB);am:O	Tbnd(SB);an:B	N,D;B	Ty1(SB),G;O	Tsig(SB);ao:O	Tbnd(SB);ap:B	Q,D;B	N,J;B	Ty1(SB),G;O	Tsig(SB);aq:O	Tbnd(SB);ar:B	X,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);as:O	Tbnd(SB);at:R	at

TEXT ·Fn3188(SB),$80-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-48(H),N;A	N,80(D);C	72(J),T;A(T)(F*1),T;C-4(H),L;A$0,(F)(L*1);B	·_consts+192(SB),Q;A(Q)(F*1),Q;I	Q,T;S	a0;A$1,G;R	ap;a0:C-4(H),T;A	T,T;A(T)(F*1),Q;K	Q,Q;AM	a1;C	4(G),Q;A$2344,(F)(Q*1);C	16(G),Q;A	J,(F)(Q*1);a1:
B	D,m+0(FP)
A	H,48a;A(L)(F*1),Q;K	Q,Q;AO	ac
A	G,l1+12(FP)
A	N,52a;A	L,60a;B	T,64a;I	Q,$31;AD	a2;B	·_consts+200(SB),X;C(X)(Q*4),X;A	X,X;A(X)(F*1),X;R	ab;a2:C	128(Q),X;I	X,$8;AD	a3;B	·_consts+208(SB),Z;C(Z)(Q*4),Z;A	Z,Z;A(Z)(F*1),X;R	ab;a3:C-65536(Q),X;I	X,$34;AD	a4;B	·_consts+216(SB),Z;C(Z)(Q*4),Z;A	Z,Z;A(Z)(F*1),X;R	ab;a4:C-65792(Q),X;I	X,$32;AD	a5;B	·_consts+224(SB),Z;C(Z)(Q*4),Z;A	Z,Z;A(Z)(F*1),X;R	ab;a5:C-66048(Q),X;I	X,$13;AD	a6;B	·_consts+232(SB),Z;C(Z)(Q*4),Z;A	Z,Z;A(Z)(F*1),X;R	ab;a6:C-66304(Q),X;I	X,$21;AD	a7;B	·_consts+240(SB),Z;C(Z)(Q*4),Z;A	Z,Z;A(Z)(F*1),X;R	ab;a7:C-66560(Q),X;I	X,$8;AD	a8;B	·_consts+248(SB),Z;C(Z)(Q*4),Z;A	Z,Z;A(Z)(F*1),X;R	ab;a8:A	Q,X;k$-2,Q;I	Q,$66816;S	a9;B	·_consts+256(SB),Q;C(Q)(X*4),Q;A	Q,Q;A(Q)(F*1),Q;R	aa;a9:A$9160398,Q;aa:A	Q,M;A	X,Q;A	M,X;ab:
A	J,l0+8(FP)
A	Q,56a;C-24(H),N;A	X,(F)(N*1);C-32(H),N;V$-32,H;A	Q,T;B	T,(F)(N*1);A	Q,G;A$8628445,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn3176(SB)
B	m+0(FP),D
I	40(D),$0;S	an;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
A	48a,H;A	52a,N;B	64a,T;A	60a,L;A	56a,Q;ac:A$0,(F)(L*1);A(F)(T*1),T;K	T,T;AM	ad;A	G,T;A$2345,(F)(T*1);C	12(G),T;A	J,(F)(T*1);ad:A(F)(L*1),G;K	G,G;AM	ae;K	Q,Q;SETLE	CL;U	CL,G;R	ap;ae:I	G,$31;AD	af;B	·_consts+200(SB),T;C(T)(G*4),T;A	T,T;A(T)(F*1),T;R	am;af:C-65536(G),T;I	T,$34;AD	ag;B	·_consts+216(SB),L;C(L)(G*4),L;A	L,L;A(L)(F*1),T;R	am;ag:C-65792(G),T;I	T,$32;AD	ah;B	·_consts+224(SB),L;C(L)(G*4),L;A	L,L;A(L)(F*1),T;R	am;ah:C-66048(G),T;I	T,$13;AD	ai;B	·_consts+232(SB),L;C(L)(G*4),L;A	L,L;A(L)(F*1),T;R	am;ai:C-66304(G),T;I	T,$21;AD	aj;B	·_consts+240(SB),L;C(L)(G*4),L;A	L,L;A(L)(F*1),T;R	am;aj:C-66560(G),T;I	T,$8;AD	ak;B	·_consts+248(SB),L;C(L)(G*4),L;A	L,L;A(L)(F*1),T;R	am;ak:A	G,T;k$-2,T;I	T,$66816;S	al;B	·_consts+256(SB),T;C(T)(G*4),T;A	T,T;A(T)(F*1),T;R	am;al:A$9160398,T;am:C-40(H),L;A	T,(F)(L*1);A	N,T;A	G,L;B	L,(F)(T*1);A$8628445,M;A	N,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn3176(SB)
B	m+0(FP),F
I	40(F),$0;Y	ao;an:W	D,D
A D,r0+16(FP)
f
ao:B	F,D;A	48a,H;W	G,G;ap:A	H,80(D);A	G,D
A D,r0+16(FP)
f

TEXT ·Fn31999(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(G),H;A(H)(F*1),H;C	4(G),M;r	F,M;AP(M),M;A	M,N;u$5,M;K	N,N;Ad	H,M;K	M,M;AO	a1;C	16(G),H;A(H)(F*1),H;AE$1,N;AC	a0;C	6(G),H;a0:C	20(J),G;R	a4;a1:A$1,D;a2:
A D,r0+16(FP)
f
a3:AH	M;V$2,H;V$64,G;a4:A	H,J;g(J)(F*1),J;C-32(J),N;I	N,$7;AM	a5;I	J,$32;Y	a8;I	J,$34;Y	a8;I	J,$39;Y	a8;R	a6;a5:C-44(J),N;I	N,$1;w	a8;I	J,$58;Y	a8;I	J,$92;Y	a8;a6:C-8(G),J;A	J,J;A(J)(F*1),J;C-12(G),N;A	N,N;r	F,N;AP(N),N;A	N,T;u$5,N;K	T,T;Ad	J,N;K	N,N;Y	aa;A	G,J;A(J)(F*1),J;AE$1,T;AC	a7;C-10(G),J;a7:A	J,J;g(J)(F*1),J;I	J,$46;S	a9;a8:I	M,$1;S	a3;R	a1;a9:W	D,D;R	a2;aa:W	D,D;R	a2

TEXT ·Fn32084(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	128(J),H;A(F)(H*1),H;C	128(G),M;A(F)(M*1),M;I	M,H;S	a5;K	H,H;AO	a4;C	124(G),M;C	4(G),N;A	G,T;U(T)(F*1),T;A(M)(F*1),M;A(N)(F*1),N;K	T,T;S	a0;C	4(G),N;a0:C	124(J),L;C	4(J),Q;A	J,X;U(X)(F*1),X;A(L)(F*1),L;A(Q)(F*1),Q;K	X,X;S	a1;C	4(J),Q;a1:C	84(G),Z;A(Z)(F*1),Z;K	T,T;S	a2;C	84(G),Z;a2:C	84(J),G;A(G)(F*1),G;K	X,X;S	a3;C	84(J),G;a3:V	L,G;C(Z)(M*1),J;C(N)(M*2),M;C(Q)(L*2),N;R	a8;a4:A$1,D;R	a6;a5:W	D,D;a6:
A D,r0+16(FP)
f
a7:AH	H;s	G;s	J;V$2,M;V$2,N;a8:A	N,T;g(T)(F*1),T;A	M,L;g(L)(F*1),L;I	L,T;S	a5;A	G,T;U(T)(F*1),T;A	J,L;U(L)(F*1),L;I	L,T;S	a5;I	H,$1;S	a7;A$1,D;R	a6

TEXT ·Fn3217(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;v	H,F;I	F,$65536;AN	a0;O Hp28(SB);R	a9;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,76a;B	32(D),G;C-16(M),F;A	F,68a;A	F,80(D);C-4(M),F;A	F,72a;A$0,(G)(F*1);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),F
A	l0+8(FP),N
C	28(N),T;A(T)(F*1),J;C	24(N),T;U(F)(T*1),T;B	·_consts+264(SB),L;A(L)(F*1),L;A	76a,Q;C-12(Q),X;A	L,(F)(X*1);A	68a,H;A	H,L;V$-4,Q;A	Q,(F)(L*1);C	16(N),F;I	T,$8;A$0,G;AI	F,G;A$9242667,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;I	D,$-1;Y	a4;B	32(F),G;A	72a,H;A(G)(H*1),H;A(H)(G*1),J;A	J,64a;V$-32,J;A	J,60a;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),H;A	64a,N;V$-24,N;A	N,N;A(N)(H*1),J;K	J,J;Y	a2;A	J,M;A(M)(H*1),M;V$88,M;r	M,H;E(H),H;B	64(D),M;l	M,H;w	a8;B	56(D),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty6(SB),H;l	N,H;S	a7;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
I	40(G),$0;S	a3;B	32(G),H;A	D,M;A(M)(H*1),M;V$48,M;r	M,H;E(H),H;B	64(G),M;l	M,H;w	a6;B	56(G),M;AB$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty6(SB),J;l	N,J;S	a5;B(F),H;A	D,J;B	G,D;n$-32;O	H;n$32
B	m+0(FP),G
I	40(G),$0;S	a3;K	D,D;S	a1;B	G,D;A	60a,J;A$7,G;A$8926340,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn3102(SB)
B	m+0(FP),F
I	40(F),$0;S	a3;B	32(F),D
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1);R	a4;a1:A	D,J;A$1,M;B	G,D
A	l1+12(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn3282(SB)
B	m+0(FP),F
I	40(F),$0;S	a3;R	a4;a2:W	J,J;A$8656298,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
f
a4:A	76a,D;A	D,80(F)
f
a5:B	N,D;B	Ty1(SB),G;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn32418(SB),$0-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	12(J),H;A(H)(F*1),H;C	8(J),M;A(M)(F*1),M;C	44(J),N;V(F)(N*1),M;C(M)(H*1),N;C-1(N),N;I	N,$17;AW	a0;A$17,D;R	a1;a0:A	N,D;a1:K	G,G;S	a2;A	N,D;a2:K	D,D;AW	a3;C	48(J),N;C	56(J),T;A	D,L;AA$2,D;A	M,Q;AA$2,M;A	L,X;B(F)(N*1),N;U(T)(F*1),T;v	Q,L;v	M,D;AY	1(X),M;W	G,G;R	a6;a3:W	D,D;a4:C	16(J),G;U(G)(F*1),G;B	D,F;NEGQ	F;K$1,G;CMOVQNE	F,D
B D,r0+16(FP)
f
a5:AH	L;V$-4,D;B	Q,G;a6:AE$0,T;AC	a9;K	L,L;AN	a7;W	Q,Q;R	ab;a7:I	L,H;AW	a8;W	Q,Q;R	ab;a8:C(L)(N*1),Q;A	Q,Q;U(Q)(F*1),Q;R	ab;a9:I	L,$15;w	aa;W	Q,Q;R	ab;aa:A	D,Q;B	G,X;B	Q,G;B	N,Z;Aj	G,N;k$15,N;B	X,G;A	N,Q;B	Z,N;ab:AY(G)(G*1),X;AY(X)(X*4),X;DECQ	M;A	Q,Q;y	R11B,Q;r	X,Q;Aa	M,M;AM	a5;B	Q,D;R	a4

TEXT ·Fn32477(SB),$80-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),J;A	J,48a;C-176(J),H;A	H,80(D);A	G,H;B(F)(H*1),H;C-160(J),N;B	H,(F)(N*1);C-168(J),N;B	H,(F)(N*1);C-152(J),F;A	F,68a;C-168(J),G;A	F,J;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn32465(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	48a,J;V$-64,J;A	J,64a;A	68a,G
A	l2+16(FP),M
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn32466(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	64a,J
A	l2+16(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn32458(SB)
B	m+0(FP),D
I	40(D),$0;S	a0
A	l0+8(FP),J
A	64a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn32294(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),G;A	48a,F;V$-12,F;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),G;A	48a,J;C-60(J),F;A(F)(G*1),H;K	H,H;AO	a1;A	F,60a;W	M,M;W	N,N;R	a5;a0:
f
a1:C-48(J),F;U(F)(G*1),F;K	F,F;Y	a2;C-56(J),F;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),G;A	48a,J;a2:C-116(J),F;U(F)(G*1),F;K	F,F;Y	a3;C-124(J),F;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	48a,J;a3:V$-140,J;B D,(j);A J,8a;O ·gcasmFwdFn32234(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a0;A	48a,D;A	D,80(G)
f
a4:V$4,M;a5:C-56(J),T;A(G)(T*1),T;V	M,T;A	T,T;A(G)(T*1),T;K	T,T;Y	a6;A	M,56a;A	N,52a;A	T,J;B D,(j);A J,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),G;A	60a,F;A(F)(G*1),H;A	48a,J;A	56a,M;A	52a,N;a6:s	N;I	H,N;AM	a4;R	a1

TEXT ·Fn32485(SB),$96-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	8(J),F;A(F)(G*1),H;A	J,M;B	M,72a;A(G)(M*1),G;I	G,H;S	a5;C(H)(H*1),G;I	H,$8;A$32,N;AI	N,G;K	G,G;AM	a0;W	D,D;R	a9;a0:A	F,68a;A	H,60a;A	G,56a;A	G,J;AA$2,J;B D,(j);A J,8a;O ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;K	D,D;S	a1;W	D,D;R	a9;a1:A	D,52a;B	32(G),F;A	60a,H;K	H,H;AM	a2;A	56a,M;A	68a,N;R	a3;a2:A	68a,N;A(N)(F*1),T;I	T,H;AV	H,T;A	56a,M;I	T,M;A	M,H;Ad	T,H;AA$2,H;K	H,H;Y	a3;B	F,80a
A	l0+8(FP),N
V$4,N;A(F)(N*1),F;A	D,J;A	H,M;B	G,D;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	52a,D
B	m+0(FP),G
B	80a,F;A	56a,M;A	68a,N;a3:
A	l0+8(FP),H
C	12(H),T;U(F)(T*1),L;K	L,L;Y	a4;A	T,64a;V$4,H;A(F)(H*1),J;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),F;A	52a,D
B	m+0(FP),G
A	l0+8(FP),H
A	56a,M;A	68a,N;A	64a,T;a4:z$1,(F)(T*1);A	M,(F)(N*1);C	4(H),M;A	D,(F)(M*1);B	G,D;a5:A$56,J;B D,(j);A J,8a;O ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:W	D,D
A D,r0+16(FP)
f
a7:B	32(G),G;K	D,D;Y	a8;C	52(D),F;A$0,(G)(F*1);C	4(D),F;A$40,(G)(F*1);C	8(D),F;AG$0,(G)(F*1);A	D,F;C	9(D),J;A	J,(G)(F*1);a8:B	72a,F;A(F)(G*1),J;C	1(J),H;A	H,(G)(F*1)
A	l0+8(FP),F
V$4,F;A(G)(F*1),F;C(F)(J*4),F;A	F,F;A	D,(G)(F*1);a9:
A D,r0+16(FP)
f

TEXT ·Fn32677(SB),$48-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	396(J),H;A(H)(F*1),N;C	392(J),T;A(T)(F*1),L;C	8(L),Q;A(Q)(F*1),Q;C	4(L),X;r	F,X;AP(X),X;A	X,Z;u$5,X;K	Z,Z;Ad	Q,X;I	N,X;Y	ac;AF	a0;A$65535,Z;R	a3;a0:C	16(L),Q;A(Q)(F*1),Q;AE$1,Z;AC	a1;C	6(L),Q;a1:C(Q)(N*2),L;A	L,L;g(L)(F*1),L;A	L,Z;k$63488,L;I	L,$55296;S	a3;AE$10,Z;AF	a2;C	1(N),L;I	X,L;Y	a3;C(Q)(N*2),N;C	2(N),N;A	N,N;g(F)(N*1),N;A	N,L;k$64512,N;I	N,$56320;S	a3;AA$10,Z;C(L)(Z*1),N;C-56613888(N),N;R	a4;a2:K	N,N;AO	a3;C(Q)(N*2),N;C-2(N),N;A	N,N;g(N)(F*1),N;A	N,L;k$64512,N;I	N,$55296;S	a3;AA$10,L;C(Z)(L*1),L;C-56613888(L),L;A	L,Z;a3:A	Z,N;a4:I	N,$42;S	ac;C	400(J),N;A(N)(F*1),L;C	48(L),Q;U(F)(Q*1),X;I	X,$1;Y	ad;A	N,36a;z$1,(F)(Q*1);C	52(L),Q;A	G,(F)(Q*1);A(H)(F*1),Q;A(T)(F*1),T;C	8(T),X;A(X)(F*1),X;C	4(T),Z;r	F,Z;AP(Z),Z;A	Z,d;u$5,Z;K	d,d;Ad	X,Z;I	Q,Z;Y	aa;AF	a5;A$65535,X;R	a8;a5:C	16(T),L;A(L)(F*1),L;AE$1,d;AC	a6;C	6(T),L;a6:C(L)(Q*2),T;A	T,T;g(T)(F*1),T;A	T,X;k$63488,T;I	T,$55296;S	a8;AE$10,X;AF	a7;C	1(Q),T;I	Z,T;Y	a8;C(L)(Q*2),T;C	2(T),T;A	T,T;g(F)(T*1),T;A	T,L;k$64512,T;I	T,$56320;S	a8;AA$10,X;C(L)(X*1),T;C-56613888(T),T;R	a9;a7:K	Q,Q;AO	a8;C(L)(Q*2),T;C-2(T),T;A	T,T;g(T)(F*1),T;A	T,L;k$64512,T;I	T,$55296;S	a8;AA$10,L;C(X)(L*1),T;C-56613888(T),T;A	T,X;a8:A	X,T;a9:A(N)(F*1),L;I	T,$65536;A$2,T;A$1,X;Ag	X,T;R	ab;aa:A$2,T;ab:
B	D,m+0(FP)
A	H,32a;C(Q)(T*1),N;C	152(L),T;A	N,(F)(T*1);A	N,(F)(H*1);A	M,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn32679(SB)
B	m+0(FP),F
B	32(F),F;A	36a,H;A(H)(F*1),H;A	32a,M;A(M)(F*1),M;V$156,H;A	M,(F)(H*1);ac:
f
ad:A	M,D;A$65798,(F)(D*1)
f

TEXT ·Fn32732(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
C	228(J),G;r	32(D),G;A(G),J;B D,(j);A J,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),G
A	l0+8(FP),J
C	180(J),F;A(F)(G*1),H;K	H,H;AO	a1;A	F,60a;W	M,M;W	N,N;R	a9;a0:W	D,D
A D,r0+16(FP)
f
a1:C	192(J),F;U(F)(G*1),F;K	F,F;Y	a2;C	184(J),F;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;S	a0
A	l0+8(FP),J
a2:V$112,J;B D,(j);A J,8a;O ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a0
A	l0+8(FP),J
V$56,J;B D,(j);A J,8a;O ·gcasmFwdFn32728(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),G
A	l0+8(FP),F
C	8(F),H;A(H)(G*1),M;K	M,M;AO	a3;A	H,60a;W	J,J;W	N,N;R	a6;a3:C	20(F),H;U(H)(G*1),H;K	H,H;Y	a4;V$12,F;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;S	a0
A	l0+8(FP),F
a4:A	F,D
A D,r0+16(FP)
f
a5:V$4,J;a6:C	12(F),T;A(G)(T*1),T;V	J,T;A	T,T;A(G)(T*1),T;K	T,T;Y	a7;A	J,52a;A	T,48a;A	N,40a;C	8(T),J;B D,(j);A J,8a;O ·gcasmFwdFn32729(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	48a,J;B D,(j);A J,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),G;A	60a,F;A(F)(G*1),M
A	l0+8(FP),F
A	52a,J;A	60a,H;A	40a,N;a7:s	N;I	M,N;AM	a5;R	a3;a8:V$4,M;a9:C	184(J),T;A(G)(T*1),T;V	M,T;A	T,T;A(G)(T*1),T;K	T,T;Y	aa;A	M,56a;A	N,44a;A	T,J;B D,(j);A J,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;B	32(D),G;A	60a,F;A(F)(G*1),H
A	l0+8(FP),J
A	56a,M;A	44a,N;aa:s	N;I	H,N;AM	a8;R	a1

TEXT ·Fn32750(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	8(J),H;z$0,(F)(H*1);C	4(J),N;A$34,(F)(N*1);C	12(J),T;A	J,L;A	T,(F)(L*1);C	60(G),Q;B(Q)(F*1),Q;C	60(J),X;B	Q,(F)(X*1);C	68(G),X;B(X)(F*1),X;C	68(J),Z;B	X,(F)(Z*1);C	76(G),X;B(X)(F*1),X;C	76(J),Z;B	X,(F)(Z*1);C	84(G),X;A(X)(F*1),X;C	84(J),Z;A	X,(F)(Z*1);I	Q,$35;AW	a3
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,60a;A	N,56a;B	L,72a;B	Q,64a;C	12(Q),J;B D,(j);A J,8a;O ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a0;B	32(G),F;K	D,D;Y	a5;B	72a,H;A(H)(F*1),J;A	J,N;B(N)(F*1),N;A	D,T;B	N,(F)(T*1);C	8(J),N;A(N)(F*1),N;C	8(D),T;A	N,(F)(T*1);A	60a,N;U(F)(N*1),T;K	T,T;Y	a2;A	D,52a;B	G,D;B D,(j);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;Y	a1;a0:
f
a1:B	32(D),F;B	D,G;B	72a,H;A	60a,N;A	52a,D;a2:z$1,(F)(N*1);A	56a,N;B	64a,L;A	L,(F)(N*1);A	D,(F)(H*1);A	D,T;B	G,D
A	l1+12(FP),G
a3:A	G,H;A(F)(H*1),N;C	8(N),L;A(F)(L*1),L;C	8(T),Q;A	L,(F)(Q*1);A	N,N;B(F)(N*1),N;A	T,L;B	N,(F)(L*1);C	4(G),N;A(N)(F*1),M;K	M,M;Y	a4;A(F)(H*1),G;C	12(T),J;V$12,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);a4:
f
a5:
A	l2+16(FP),D
A	D,D;A$7,(F)(D*1)
f

TEXT ·Fn3328(SB),$112-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),G;A	80(D),F;A	F,56a;C-32(F),H;A	H,72a;A	H,80(D);V$-12,F;A	F,76a;A$0,(G)(F*1);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	aa;B	32(D),F
A	l0+8(FP),N
C	28(N),T;A(T)(F*1),J;C	24(N),T;U(T)(F*1),T;B	·_consts+272(SB),L;A(L)(F*1),L;A	56a,Q;C-28(Q),X;A	L,(F)(X*1);A	72a,H;A	H,L;C-12(Q),X;A	X,(F)(L*1);C-24(Q),L;V$-8,Q;A	Q,(F)(L*1);C	16(N),F;I	T,$8;A$0,G;AI	F,G;A$9090598,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	aa;I	D,$-1;S	a0;B	F,D;A	56a,N;R	ac;a0:B	32(F),G;A	76a,H;A(G)(H*1),H;A(H)(G*1),J;A	J,64a;V$-16,J;A	J,60a;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	aa;B	32(D),F;A	64a,H;C-8(H),N;A	N,N;A(N)(F*1),J;K	J,J;Y	a9;A	56a,N;C-8(N),T;V$-12,H;A	H,H;A(H)(F*1),L;AJ(F)(T*1),X0;K	L,L;AM	a7;A	J,68a;B	H,88a;AJ	·gcf64_43846a3eddf8cd80(SB),X1;AS	X1,X0;w	a2;C	140(J),T;U(F)(T*1),T;AE$4,T;AC	a1;AJ	·gcf64_43846a3eddf8cd80(SB),X0;R	a6;a1:A$1,(F)(H*1);R	a7;a2:AJ	·gcf64_c384763b62073280(SB),X1;AS	X0,X1;w	a4;C	140(J),T;U(F)(T*1),T;AE$4,T;AC	a3;AJ	·gcf64_c384763b62073280(SB),X0;R	a6;a3:A$1,(F)(H*1);R	a7;a4:AJ	X0,80a;B D,(j);AJ X0,8a;O ·gcasmFwdFn34592(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Y	a5;B	88a,H;A$1,(F)(H*1);B	G,D;A	56a,N;R	a7;a5:A	68a,J;C	140(J),H;U(H)(F*1),T;B	G,D;AJ	80a,X0;a6:B	F,96a;C	128(J),H;AJ	X0,(F)(H*1);k$240,T;AQ$9,T;C	140(J),H;z	R9B,(F)(H*1);V$4,J;W	G,G;A$120,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB);A	68a,F;V$124,F;B	96a,H;z$2,(H)(F*1)
B	m+0(FP),D
B	88a,H;A	56a,N;B	96a,F;a7:A(F)(H*1),M;B	·_consts+280(SB),T;A	M,(F)(T*1);A(F)(H*1),H;K	H,H;AM	a8
A	l1+12(FP),G
V$8,G;A$3,(F)(G*1);R	ac;a8:A	60a,J;A$9063042,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3104(SB)
B	m+0(FP),F
I	40(F),$0;S	aa;B	32(F),D
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1);B	F,D;A	56a,N;R	ac;a9:W	J,J;A$8684739,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:
f
ab:B	F,D;A	56a,N;ac:A	N,80(D)
f

TEXT ·Fn33282(SB),$80-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,T;v	N,H;I	H,$65536;AW	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	T,68a;B	32(D),H;C-16(T),N;A	N,80(D);C	192(G),N;A(N)(H*1),N;K	N,N;S	a0;C	112(G),F;A(F)(H*1),F;K	F,F;Y	ab;C	4(J),N;AG$2,(H)(N*1);A	J,N;A$26254004,(H)(N*1);A	F,N;A(N)(H*1),N;K	N,N;Y	ac;V$4,F;R	ae;a0:A	N,L;A(L)(H*1),L;V$16,L;r	L,H;E(H),H;B	64(D),L;l	L,H;w	aa;B	56(D),L;AB$4,H;B(L)(H*1),Q;B	8(L)(H*1),F;B	Ty3(SB),H;l	Q,H;S	a9;B(F),H;A	N,J;A	M,G;n$-32;O	H;n$32
B	m+0(FP),H
I	40(H),$0;S	a8;B	32(H),G;A	68a,F;C-4(F),M;A	D,(G)(M*1)
A	l0+8(FP),N
C	4(N),T;AG$8,(G)(T*1);A	N,L;A$26254004,(G)(L*1);C-4(F),L;A	L,L;A(L)(G*1),J;K	J,J;S	a1;AG$2,(G)(T*1);R	a4;a1:A	M,64a;A	T,60a;A	J,56a;B	H,D;B D,(j);A J,8a;O ·gcasmFwdFn35766(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,H;g(F)(H*1),M;I	D,$1023;AM	a2;k$31,M;A	D,J;AA$5,D;AQ	M,D;A	D,M;A	J,D
A	l0+8(FP),J
R	a3;a2:
A	l0+8(FP),J
C	8(J),N;A	D,(F)(N*1);AQ$-32,M;a3:C	16(J),N;A	56a,T;A	T,(F)(N*1);AG	M,(F)(H*1);V$12,J;s	D;A	D,(F)(J*1);B	G,H;A	64a,M;B	F,G;A	68a,F;a4:A(G)(M*1),D;C-8(F),J;A	D,(G)(J*1);R	a7;a5:O Hp28(SB);a6:AR	D,D;R	a6;a7:A	F,80(H)
f
a8:
f
a9:B	Q,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);aa:O	Tbnd(SB);ab:C	4(J),G;AG$2,(H)(G*1);A	J,G;A$26254004,(H)(G*1);A	T,F;B	D,H;R	a7;ac:B D,(j);A J,8a;O ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a8;B	32(G),H;B	G,D
A	l0+8(FP),J
A	68a,T;R	ab;ad:V$4,F;ae:C	121(N),L;U(H)(L*1),L;K	L,L;Y	af;K	M,M;Y	ag;AH	M;af:A	F,N;A(N)(H*1),N;K	N,N;S	ad;R	ac;ag:C	4(N),G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn35515(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a8;B	F,H;A	68a,F;R	a7

TEXT ·Fn33588(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	80(D),F;C-128(F),H;A	H,80(D);A	J,H;A(H)(G*1),M;K	M,M;AM	a9;B	·_consts+1552(SB),M;A(M)(G*1),M;I	M,$2;Y	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,60a;B	H,72a;A$28248900,J;B D,(j);A J,8a;O ·gcasmFwdFn35370(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a7;K	D,D;S	a1;B	32(G),F;B	G,D;B	72a,H;B	F,G;A	60a,F;a0:B	·_consts+1560(SB),J;A(G)(J*1),J;K	J,J;AO	a9;A	J,(G)(H*1);R	a9;a1:B	G,D;A$20,J;A$21749,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn33793(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;A	60a,J;C-4(J),H;A	H,68a;A$0,(F)(H*1);V$-116,J;A	J,64a;W	G,G;A$112,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB)
B	m+0(FP),D
A	64a,J;A$9393026,G
A	l0+8(FP),M
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn35680(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A	60a,M;V$-4,M;A	64a,J;A$8742975,G
A	l0+8(FP),H
B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn35668(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),G;B	72a,H;A(H)(G*1),M;K	M,M;AM	a8;A	68a,M;A(M)(G*1),N;I	N,$16;AW	a2;A$15,(G)(M*1);A$15,N;a2:K	N,N;AO	a8;AE$0,N;AC	a5;A	D,M;g(M)(G*1),M;I	M,$127;AD	a3;A	M,T;u$3,M;k$8188,M;B	·_consts+1576(SB),L;V	L,M;A(M)(G*1),M;E	T,L;AE	L,M;AF	a4;a3:W	T,T;a4:B	·_consts+1568(SB),M;z	R9B,(G)(M*1);V$2,D;C-1(N),M;A$28248785,J;R	a6;a5:A	N,M;A$28248784,J;a6:I	N,$1;Y	a8;V$2,M;R	ab;a7:W	D,D
A D,r0+16(FP)
f
a8:B	F,D;A	64a,J;B D,(j);A J,8a;O ·gcasmFwdFn35641(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),G;B	72a,F;A(F)(G*1),F;B	·_consts+1560(SB),H;A	F,(G)(H*1);A$28248900,J;B D,(j);A J,8a;O ·gcasmFwdFn35371(SB)
B	m+0(FP),G
I	40(G),$0;S	a7;B	G,D;A	60a,F;a9:A	F,80(D);A$28248784,D
A D,r0+16(FP)
f
aa:V$4,D;V$2,J;ab:A	D,N;g(N)(G*1),N;I	N,$127;AD	ac;A	N,T;u$3,N;k$8188,N;B	·_consts+1576(SB),L;V	L,N;A(N)(G*1),N;E	T,L;AE	L,N;AF	ad;ac:W	T,T;ad:A	J,N;z	R9B,(G)(N*1);C	2(D),N;A	N,N;g(N)(G*1),N;I	N,$127;AD	ae;A	N,T;u$3,N;k$8188,N;B	·_consts+1576(SB),L;V	L,N;A(N)(G*1),N;E	T,L;AE	L,N;AF	af;ae:W	T,T;af:C	1(J),N;A	N,N;z	R9B,(G)(N*1);V$-2,M;I	M,$2;AM	aa;R	a8

TEXT ·Fn3367(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),G;A	80(D),F;A	F,60a;C-32(F),H;A	H,68a;A	H,80(D);V$-12,F;A	F,76a;A$0,(G)(F*1);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a2;B	32(D),F
A	l0+8(FP),N
C	28(N),T;A(T)(F*1),J;C	24(N),T;A	T,72a;U(T)(F*1),T;B	·_consts+272(SB),L;A(L)(F*1),L;A	60a,Q;C-28(Q),X;A	L,(F)(X*1);A	68a,H;A	H,L;C-12(Q),X;A	X,(F)(L*1);C-24(Q),L;V$-8,Q;A	Q,(F)(L*1);C	16(N),F;I	T,$8;A$0,G;AI	F,G;A$8805101,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a2;I	D,$-1;Y	a3;B	32(F),H;A	60a,N;C-8(N),T;B(H)(T*1),L;l	L,$3;AF	a0;A	72a,N;U(N)(H*1),H;I	H,$8;A$2,J;A$1,H;AI	H,J;B	F,D;A$9313553,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;S	a2;R	a3;a0:A	T,72a;A	76a,G;A(H)(G*1),G;A(G)(H*1),J;A	J,64a;V$-16,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a2;B	32(D),F;A	64a,H;V$-8,H;A	H,H;A(H)(F*1),H;K	H,H;Y	a1;C	141(H),G;g(F)(G*1),J;A	72a,H;A(H)(F*1),H;k$65528,J;k$7,H;AQ	H,J;AG	J,(F)(G*1)
A	l1+12(FP),G
V$8,G;A$3,(F)(G*1);B	D,F;R	a3;a1:W	J,J;A$8684739,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
f
a3:A	60a,D;A	D,80(F)
f

TEXT ·Fn3378(SB),$96-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),G;A	80(D),F;A	F,64a;C-32(F),H;A	H,80a;A	H,80(D);V$-12,F;A	F,84a;A$0,(G)(F*1);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a2;B	32(D),F
A	l0+8(FP),N
C	28(N),T;A(T)(F*1),J;C	24(N),T;U(F)(T*1),T;B	·_consts+288(SB),L;A(L)(F*1),L;A	64a,Q;C-28(Q),X;A	L,(F)(X*1);A	80a,H;A	H,L;C-12(Q),X;A	X,(F)(L*1);C-24(Q),L;V$-8,Q;A	Q,(F)(L*1);C	16(N),F;I	T,$8;A$0,G;AI	F,G;A$9090598,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a2;I	D,$-1;Y	a4;B	32(F),G;A	84a,H;A(G)(H*1),H;A(H)(G*1),J;A	J,76a;V$-16,J;A	J,68a;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a2;B	32(D),F;A	76a,G;C-8(G),H;A	H,H;A(H)(F*1),J;K	J,J;S	a0;W	J,J;A$8684739,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	a2;R	a4;a0:A	64a,H;V$-8,H;AJ(F)(H*1),X0;V$-12,G;A	G,72a;B D,(j);A J,8a;AJ X0,16a;A G,24a;O ·gcasmFwdFn32119(SB)
B	m+0(FP),D
I	40(D),$0;S	a2;B	32(D),F;A	72a,H;A	H,H;A(H)(F*1),M;B	·_consts+280(SB),N;A	M,(F)(N*1);A(F)(H*1),H;K	H,H;AM	a1
A	l1+12(FP),G
V$8,G;A$3,(F)(G*1);B	D,F;R	a4;a1:A	68a,J;A$9001389,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3104(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
f
a3:B	32(F),D
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1);a4:A	64a,D;A	D,80(F)
f

TEXT ·Fn34069(SB),$96-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	F,72a;V$-16,F;A	F,80(D);V$4,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn35870(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a2
A	l0+8(FP),J
V$28,J
A	l1+12(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn35870(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a2;A	D,68a
A	l0+8(FP),J
V$140,J;B	F,D
A	l1+12(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn35870(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a2;B	32(D),F
A	l0+8(FP),J
C	164(J),T;A	T,84a;A$0,(F)(T*1);A	72a,N;C-4(N),T;A	T,80a;A$0,(F)(T*1);V$168,J;A	J,76a;V$-4,N;A$20637,G;A$20638,M;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn35243(SB)
B	m+0(FP),D
I	40(D),$0;S	a2;B	32(D),F;A	80a,H;A(F)(H*1),H;K	H,H;AM	a0;A	84a,H;A	76a,M;A	M,(F)(H*1)
A	l0+8(FP),J
C	184(J),M;A$20621,(F)(M*1);R	a1;a0:
A	l0+8(FP),J
a1:C	224(J),H;AG$2,(F)(H*1);C	220(J),H;A$26254004,(F)(H*1);V$284,J
A	l1+12(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn35870(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:W	D,D
A D,r0+16(FP)
f
a3:B	32(F),G
A	l0+8(FP),D
C	316(D),J;AG$2,(G)(J*1);C	312(D),J;A$26254004,(G)(J*1);A	68a,J;V$16,J;A$20621,(G)(J*1);C	136(D),J;A$0,(G)(J*1);C	52(D),J;B$0,(G)(J*1);A	84a,J;A(G)(J*1),J;V$20,J;A$20621,(G)(J*1);A	72a,G;A	G,80(F)
A D,r0+16(FP)
f

TEXT ·Fn34134(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,56a;V$-144,G;A	G,80(D);A$220,J;B D,(j);A J,8a;O ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a3;A	D,60a;K	D,D;Y	a5;B	32(G),F;A	56a,H;C-68(H),N;A	N,76a;A$25893292,(F)(N*1);C-64(H),T;A	T,68a;C-60(H),L;AG$8,(F)(L*1);A	T,Q;A$26254004,(F)(Q*1);C-68(H),Q;A	Q,Q;A(Q)(F*1),Q;K	Q,Q;S	a0;AG$2,(F)(L*1);R	a2;a0:C	4(Q),X;A	X,X;g(F)(X*1),X;K	X,X;Y	a1;AG$1,(F)(L*1);C-52(H),L;B$0,(F)(L*1);R	a2;a1:C-48(H),X;A	Q,(F)(X*1);AG$72,(F)(L*1);C-52(H),L;A$3,(F)(L*1);a2:C-128(H),N;AG$2,(F)(N*1);V$-132,H;A$26254004,(F)(H*1);A	D,J;W	M,M;B	G,D
A	l0+8(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34166(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;A	D,64a;B	32(F),H;C	144(D),M;AG$2,(H)(M*1);C	140(D),M;A$26254004,(H)(M*1);C	80(D),M;AG$2,(H)(M*1);C	76(D),M;A$26254004,(H)(M*1);A	D,M;A$25893180,(H)(M*1);C	76(D),J;B	F,D;A	68a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn35527(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a3;A	64a,J;V$140,J;A	56a,G;V$-132,G;A	G,72a;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn35527(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),G;A	64a,F;C	216(F),H;A$0,(G)(H*1);C	212(F),H;z$1,(G)(H*1);V$204,F;B$17179869200,H;B	H,(G)(F*1);A	72a,J;B D,(j);A J,8a;O ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a3;A	68a,J;B D,(j);A J,8a;O ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:W	D,D
A D,r0+16(FP)
f
a4:B	32(G),F;A	76a,J;A(J)(F*1),J;A	56a,H;C-136(H),M;A	J,(F)(M*1);R	a6;a5:A	56a,H;a6:A	H,80(G);A	60a,D
A D,r0+16(FP)
f

TEXT ·Fn34135(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,56a;V$-144,G;A	G,80(D);A$220,J;B D,(j);A J,8a;O ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a3;A	D,60a;K	D,D;Y	a5;B	32(G),F;A	56a,H;C-68(H),N;A	N,76a;A$25893298,(F)(N*1);C-64(H),T;A	T,68a;C-60(H),L;AG$8,(F)(L*1);A	T,Q;A$26254004,(F)(Q*1);C-68(H),Q;A	Q,Q;A(Q)(F*1),Q;K	Q,Q;S	a0;AG$2,(F)(L*1);R	a2;a0:C	4(Q),X;A	X,X;g(F)(X*1),X;K	X,X;Y	a1;AG$1,(F)(L*1);C-52(H),L;B$0,(F)(L*1);R	a2;a1:C-48(H),X;A	Q,(F)(X*1);AG$72,(F)(L*1);C-52(H),L;A$3,(F)(L*1);a2:C-128(H),N;AG$2,(F)(N*1);V$-132,H;A$26254004,(F)(H*1);A	D,J;W	M,M;B	G,D
A	l0+8(FP),G
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34166(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;A	D,64a;B	32(F),H;C	144(D),M;AG$2,(H)(M*1);C	140(D),M;A$26254004,(H)(M*1);C	80(D),M;AG$2,(H)(M*1);C	76(D),M;A$26254004,(H)(M*1);A	D,M;A$25893180,(H)(M*1);C	76(D),J;B	F,D;A	68a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn35527(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a3;A	64a,J;V$140,J;A	56a,G;V$-132,G;A	G,72a;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn35527(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),G;A	64a,F;C	216(F),H;A$0,(G)(H*1);C	212(F),H;z$0,(G)(H*1);V$204,F;B$17179869200,H;B	H,(G)(F*1);A	72a,J;B D,(j);A J,8a;O ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a3;A	68a,J;B D,(j);A J,8a;O ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:W	D,D
A D,r0+16(FP)
f
a4:B	32(G),F;A	76a,J;A(J)(F*1),J;A	56a,H;C-136(H),M;A	J,(F)(M*1);R	a6;a5:A	56a,H;a6:A	H,80(G);A	60a,D
A D,r0+16(FP)
f

TEXT ·Fn34307(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,N;v	M,H;I	H,$65536;AN	a0;O Hp28(SB);R	ae;a0:B	32(D),H;C-16(N),M;A	M,80(D);C	116(J),M;A(M)(H*1),T;A	T,L;A(L)(H*1),L;V$64,L;r	L,H;E(H),H;B	64(D),L;l	L,H;w	ad;B	56(D),L;AB$4,H;B(H)(L*1),Q;B	8(H)(L*1),F;B	Ty3(SB),H;l	Q,H;S	ac
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,76a;A	M,72a;B(F),H;A	T,J;n$-24;O	H;n$24
B	m+0(FP),H
I	40(H),$0;S	a7;C	1(D),N;I	N,$2;AF	a6;B	32(H),N
A	l0+8(FP),T
C	112(T),L;A(L)(N*1),L;V$8,L;A(L)(N*1),L;K	L,L;Y	a6;C	120(T),L;A	76a,M;C-4(M),Q;A(L)(N*1),G;A$0,(N)(L*1);A$0,(N)(Q*1);A	72a,X;A(X)(N*1),J;A	J,Z;A(Z)(N*1),Z;V$24,Z;r	Z,N;E(N),N;B	64(H),Z;l	Z,N;w	ab;B	56(H),Z;AB$4,N;B(N)(Z*1),d;B	8(N)(Z*1),F;B	Ty4(SB),N;l	d,N;S	aa;A	D,60a;A	L,68a;A	Q,64a;B(F),N;V$-4,M;B	H,D;n$-24;O	N;n$24
B	m+0(FP),H
I	40(H),$0;S	a7;B	32(H),F;A	68a,M;A(M)(F*1),J;K	J,J;Y	a1;A	D,52a;B	H,D;B D,(j);A J,8a;O ·gcasmFwdFn35801(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;A	52a,D
B	m+0(FP),H
A	68a,M;a1:A	D,(F)(M*1);A	64a,M;A(F)(M*1),F;K	F,F;AO	a2;A$-1,D;R	a6;a2:A	60a,D;R	a4;a3:B	G,H;a4:A	D,56a
A	l0+8(FP),J
A	D,G;B	H,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn34303(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;K	D,D;Y	a5;B	32(F),H;A	72a,M;A(M)(H*1),J;A	J,N;A(N)(H*1),N;V$48,N;r	N,H;E(H),H;B	64(F),N;l	N,H;w	a9;B	56(F),N;AB$4,H;B(H)(N*1),D;B	8(H)(N*1),H;B	Ty6(SB),N;l	D,N;S	a8;B(H),G;B	F,D;B	H,F;n$-24;O	G;n$24
B	m+0(FP),G
I	40(G),$0;S	a7;C-1(D),F;I	F,$-2;AF	a3;B	G,H;R	a6;a5:B	F,H;A	56a,D;a6:A	76a,G;A	G,80(H)
A D,r0+16(FP)
f
a7:W	D,D
A D,r0+16(FP)
f
a8:B	N,J;B	Ty1(SB),G;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	d,D;B	N,J;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	Q,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:AR	D,D;R	ae

TEXT ·Fn34308(SB),$88-20
P
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),M;A	H,N;v	M,H;I	H,$65536;AN	a0;O Hp28(SB);R	ae;a0:B	32(D),H;C-16(N),M;A	M,80(D);C	116(J),M;A(M)(H*1),T;A	T,L;A(L)(H*1),L;V$48,L;r	L,H;E(H),H;B	64(D),L;l	L,H;w	ad;B	56(D),L;AB$4,H;B(H)(L*1),Q;B	8(H)(L*1),F;B	Ty6(SB),H;l	Q,H;S	ac
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,76a;A	M,72a;B(F),G;A	T,J;n$-24;O	G;n$24
B	m+0(FP),G
I	40(G),$0;S	a7;C	1(D),H;I	H,$2;AF	a6;B	32(G),H
A	l0+8(FP),N
C	112(N),T;A(T)(H*1),T;V$8,T;A(T)(H*1),T;K	T,T;Y	a6;C	120(N),T;A	76a,M;C-4(M),L;A(T)(H*1),Q;A$0,(H)(T*1);A$0,(H)(L*1);A	72a,X;A(X)(H*1),J;A	J,Z;A(Z)(H*1),Z;V$24,Z;r	Z,H;E(H),H;B	64(G),Z;l	Z,H;w	ab;B	56(G),Z;AB$4,H;B(H)(Z*1),d;B	8(H)(Z*1),F;B	Ty4(SB),H;l	d,H;S	aa;A	D,60a;A	T,68a;A	L,64a;B(F),H;V$-4,M;B	G,D;A	Q,G;n$-24;O	H;n$24
B	m+0(FP),H
I	40(H),$0;S	a7;B	32(H),F;A	68a,M;A(M)(F*1),J;K	J,J;Y	a1;A	D,52a;B	H,D;B D,(j);A J,8a;O ·gcasmFwdFn35801(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;A	52a,D
B	m+0(FP),H
A	68a,M;a1:A	D,(F)(M*1);A	64a,M;A(F)(M*1),F;K	F,F;AO	a2;B	H,G;A$-1,D;R	a6;a2:A	60a,D;R	a4;a3:B	G,H;a4:A	D,56a
A	l0+8(FP),J
A	D,G;B	H,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn34303(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;K	D,D;Y	a5;B	32(F),H;A	72a,M;A(M)(H*1),J;A	J,N;A(N)(H*1),N;V$48,N;r	N,H;E(H),H;B	64(F),N;l	N,H;w	a9;B	56(F),N;AB$4,H;B(H)(N*1),D;B	8(H)(N*1),H;B	Ty6(SB),N;l	D,N;S	a8;B(H),G;B	F,D;B	H,F;n$-24;O	G;n$24
B	m+0(FP),G
I	40(G),$0;S	a7;C-1(D),F;I	F,$-2;AF	a3;R	a6;a5:B	F,G;A	56a,D;a6:A	76a,F;A	F,80(G)
A D,r0+16(FP)
f
a7:W	D,D
A D,r0+16(FP)
f
a8:B	N,J;B	Ty1(SB),G;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	d,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	Q,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:AR	D,D;R	ae

TEXT ·Fn34394(SB),$72-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AK	AL,(D);A$16,J;B D,(j);A J,8a;O ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a4;B	32(G),F;K	D,D;Y	a3;B	F,56a;C	4(D),H;B$0,(F)(H*1);C	12(D),H
A	l4+24(FP),N
A	N,(F)(H*1)
A	l0+8(FP),J
C	24(J),H;A	D,(F)(H*1);A	J,H;z$2,(F)(H*1)
A	l1+12(FP),H
A	H,H;B(F)(H*1),M;B	M,H;Aj$32,H;Aa	H,H;Y	a0;K	H,H;Y	a0;B	H,48a;s	J;B	G,D;B	M,G;B	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),G
B	56a,F
A	l0+8(FP),J
B	48a,H;a0:C(H)(J*1),H;C	1(H),H;A	H,H;z$0,(F)(H*1)
A	l2+16(FP),H
A	H,H;B(F)(H*1),M;B	M,H;Aj$32,H;Aa	H,H;Y	a1;K	H,H;Y	a1;B	H,48a;V$13,J;B	G,D;B	M,G;B	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),G
B	56a,F
A	l0+8(FP),J
B	48a,H;a1:C(H)(J*1),H;C	13(H),H;A	H,H;z$0,(F)(H*1)
A	l3+20(FP),H
A	H,H;B(F)(H*1),M;B	M,H;Aj$32,H;Aa	H,H;Y	a2;K	H,H;Y	a2;B	H,48a;V$19,J;B	G,D;B	M,G;B	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);B	56a,F
A	l0+8(FP),J
B	48a,H;a2:C(H)(J*1),D;C	19(D),D;A	D,D;z$0,(F)(D*1)
f
a3:
A	l0+8(FP),D
A	D,G;z$0,(F)(G*1);V$24,D;A$0,(F)(D*1)
f
a4:
f

TEXT ·Fn34510(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;V$4,J;A	G,H;k$-1024,G;A(J)(F*1),J;I	G,$55296;S	a0;A$1,G;R	a9;a0:C	32(J),M;A(M)(F*1),M;C	4(M),N;A(N)(F*1),N;I	H,$65535;AD	a1;A	M,G;A	H,M;u$5,H;k$134217726,H;V(F)(G*1),H;A	H,G;g(G)(F*1),G;k$63,M;V	M,G;R	a8;a1:I	H,$1114111;AD	a7;C	16(M),T;A(F)(T*1),T;I	T,H;AM	a2;C	12(M),H;A(F)(H*1),G;V$-2,G;R	a8;a2:A	M,T;V$22,M;U(F)(M*1),M;A(F)(T*1),T;K	M,M;Y	a3;A$128,D;R	a4;a3:A$2040,D;a4:A	H,M;u$14,H;C(T)(H*2),H;V	D,H;A	H,H;g(H)(F*1),H;A	M,L;u$8,M;k$62,M;V	T,M;C(M)(H*2),H;A	H,H;r	F,H;AP(H),H;K	H,H;AW	a5;g	H,G;A	L,H;u$3,L;k$62,L;C(L)(T*1),M;C(M)(G*2),G;A	G,G;g(G)(F*1),G;R	a6;a5:A	L,M;u$4,L;k$31,L;k$32767,H;C(T)(H*2),H;A	M,T;u$3,M;A	M,Q;k$48,M;V	M,H;u$2,L;k$6,L;V	L,H;A	H,M;g(M)(F*1),G;k$14,Q;C(Q)(H*1),H;C	2(H),H;A	H,H;g(H)(F*1),H;C	2(Q),M;E	M,M;A	G,D;B	M,G;AA	G,D;k$196608,D;AQ	H,D;A	T,H;A	D,G;a6:k$15,H;V	H,G;R	a8;a7:C	12(M),H;A(F)(H*1),G;AH	G;a8:C(N)(G*2),G;A	G,G;g(G)(F*1),G;I	G,$64512;AC	ad;a9:C	14(J),H;g(H)(F*1),H;I	G,H;AC	aa;W	G,G;R	ae;aa:C	22(J),H;g(F)(H*1),H;I	G,H;AF	ab;W	G,G;R	ae;ab:V$36,J;k$65534,G;V(F)(J*1),G;A	G,J;U(J)(F*1),J;AE$7,J;AF	ac;W	G,G;R	ae;ac:V$-2,G;A	G,G;U(G)(F*1),G;R	ae;ad:u$1,G;ae:U	CL,D
A D,r0+16(FP)
f

TEXT ·Fn34528(SB),$0-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AK	AL,(D);A	G,F;k$-1024,G;I	G,$55296;Y	ae;B	32(D),H;C	32(J),N;A(N)(H*1),N;C	4(N),T;A(T)(H*1),T;I	F,$65535;AD	a0;A	N,G;A	F,N;u$5,F;k$134217726,F;V(H)(G*1),F;A	F,G;g(G)(H*1),G;k$63,N;V	N,G;R	a7;a0:I	F,$1114111;AD	a6;C	16(N),L;A(H)(L*1),L;I	L,F;AM	a1;C	12(N),F;A(H)(F*1),G;V$-2,G;R	a7;a1:A	N,L;V$22,N;U(H)(N*1),N;A(H)(L*1),L;K	N,N;Y	a2;A$128,D;R	a3;a2:A$2040,D;a3:A	F,N;u$14,F;C(L)(F*2),F;V	D,F;A	F,F;g(F)(H*1),F;A	N,Q;u$8,N;k$62,N;V	L,N;C(N)(F*2),F;A	F,F;r	H,F;AP(F),F;K	F,F;AW	a4;g	F,G;A	Q,F;u$3,Q;k$62,Q;C(Q)(L*1),N;C(N)(G*2),G;A	G,G;g(G)(H*1),G;R	a5;a4:A	Q,N;u$4,Q;k$31,Q;k$32767,F;C(L)(F*2),F;u$2,Q;k$6,Q;A	N,L;u$3,N;A	N,X;k$48,N;V	N,F;V	Q,F;A	F,N;g(N)(H*1),G;k$14,X;C(X)(F*1),F;C	2(F),F;A	F,F;g(F)(H*1),F;C	2(X),N;E	N,N;A	G,D;B	N,G;AA	G,D;k$196608,D;AQ	F,D;A	L,F;A	D,G;a5:k$15,F;V	F,G;R	a7;a6:C	12(N),F;A(H)(F*1),G;AH	G;a7:C(T)(G*2),G;A	G,G;g(G)(H*1),G;AE$0,G;AC	ad;K	M,M;S	a8;A$1,G;R	ab;a8:I	G,$1;S	a9;A$1,G;R	ab;a9:C	22(J),F;g(F)(H*1),F;I	F,G;AD	aa;C	26(J),F;g(F)(H*1),F;I	F,G;AD	ac;aa:C	36(J),F;k$65534,G;V(H)(F*1),G;A	G,G;g(G)(H*1),G;I	G,$512;Av	CL;U	CL,G;ab:A	G,D
A D,r0+24(FP)
f
ac:k$6,G;I	G,$3;Av	CL;U	CL,D
A D,r0+24(FP)
f
ad:W	D,D
A D,r0+24(FP)
f
ae:A$1,D
A D,r0+24(FP)
f

TEXT ·Fn34529(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(J),H;V$4,J;A	G,M;k$-1024,G;U(H)(F*1),H;A(J)(F*1),J;I	G,$55296;Y	a8;C	32(J),N;A(N)(F*1),N;C	4(N),T;A(T)(F*1),T;I	M,$65535;AD	a0;A	N,G;A	M,N;u$5,M;k$134217726,M;V(F)(G*1),M;A	M,G;g(G)(F*1),G;k$63,N;V	N,G;R	a7;a0:I	M,$1114111;AD	a6;C	16(N),L;A(F)(L*1),L;I	L,M;AM	a1;C	12(N),G;A(F)(G*1),G;V$-2,G;R	a7;a1:A	N,L;V$22,N;U(N)(F*1),N;A(F)(L*1),L;K	N,N;Y	a2;A$128,D;R	a3;a2:A$2040,D;a3:A	M,N;u$14,M;C(L)(M*2),M;V	D,M;A	M,M;g(M)(F*1),M;A	N,Q;u$8,N;k$62,N;V	L,N;C(N)(M*2),M;A	M,M;r	F,M;AP(M),M;K	M,M;AW	a4;g	M,G;A	Q,M;u$3,Q;k$62,Q;C(Q)(L*1),N;C(N)(G*2),G;A	G,G;g(G)(F*1),G;R	a5;a4:A	Q,N;u$4,Q;k$31,Q;k$32767,M;C(L)(M*2),M;u$2,Q;k$6,Q;A	N,L;u$3,N;A	N,X;k$48,N;V	N,M;V	Q,M;A	M,N;g(N)(F*1),G;k$14,X;C(X)(M*1),M;C	2(M),M;A	M,M;g(M)(F*1),M;C	2(X),N;E	N,N;A	G,D;B	N,G;AA	G,D;k$196608,D;AQ	M,D;A	L,M;A	D,G;a5:k$15,M;V	M,G;R	a7;a6:C	12(N),M;A(F)(M*1),G;AH	G;a7:C(T)(G*2),G;A	G,G;g(G)(F*1),G;R	a9;a8:A$1,G;a9:C	14(J),M;g(M)(F*1),M;g	G,N;I	M,N;AD	aa;W	G,G;R	ae;aa:AE$0,G;AF	ab;W	G,G;R	ae;ab:K	H,H;S	ac;A$1,G;R	ae;ac:I	N,$1;S	ad;A$1,G;R	ae;ad:V$36,J;k$65534,G;V(F)(J*1),G;A	G,G;g(G)(F*1),G;I	G,$512;Av	CL;U	CL,G;ae:A	G,D
A D,r0+16(FP)
f

TEXT ·Fn34588(SB),$48-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AK	AL,(D);K	J,J;AN	a0;A$-1,D;R	ad;a0:I	J,$76;AC	a1;W	F,F;A$3,H;R	ab;a1:I	J,$4096;AC	a2;A$-1,D;R	ad;a2:I	J,$4123;AC	a3;A$-4096,F;A$157,H;R	ab;a3:I	J,$8192;AC	a4;A$-1,D;R	ad;a4:S	a5;A$-8192,F;A$213,H;R	ab;a5:I	J,$12288;AC	a6;A$-1,D;R	ad;a6:S	a7;A$-12288,F;A$217,H;R	ab;a7:I	J,$16384;AC	a8;A$-1,D;R	ad;a8:I	J,$16398;AC	a9;A$-16384,F;A$221,H;R	ab;a9:A	J,F;k$2147483646,J;I	J,$28672;Y	aa;A$-1,D;R	ad;aa:A	F,J;A$-28672,F;A$251,H;ab:B	32(D),M;V	J,F;AA$2,H;C(H)(F*8),F;B	·_consts+1584(SB),H;V	H,F;A(F)(M*1),F;K	F,F;S	ac;A$-1,D;R	ad;ac:
B	D,m+0(FP)
B	·_consts+1592(SB),H;C(H)(F*4),F;A	F,F;A(F)(M*1),J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn34586(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ae;ad:
A D,r0+16(FP)
f
ae:W	D,D
A D,r0+16(FP)
f

TEXT ·Fn34726(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;v	H,F;B	32(D),H;I	F,$65536;AN	a0;O Hp28(SB);R	a9;a0:C-32(N),F;A	F,80(D);K	G,G;S	a1;B	D,F;R	a8;a1:
B	D,m+0(FP)
A	G,F;A(F)(H*1),N;V$-3,N;I	N,$3;AD	a2;C	108(G),F;A(F)(H*1),F;C	8(J),N;A(N)(H*1),M;A	F,J;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn35878(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;R	a7;a2:
A	J,l0+8(FP)
A	G,l1+12(FP)
B	F,64a;C	8(G),F;A	F,60a;A(F)(H*1),G;B D,(j);A J,8a;A G,12a;O ·Fn34726(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F
A	l1+12(FP),H
V$12,H;A	H,56a;A(H)(F*1),G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·Fn34726(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;B	64a,H;A(H)(F*1),H;I	H,$8;Y	a5;I	H,$9;Y	a4;V$-10,H;I	H,$2;w	a3;B	D,F;R	a8;a3:
A	l1+12(FP),H
V$108,H;A(F)(H*1),G;A	60a,H;A(F)(H*1),H;V$108,H;A(F)(H*1),M
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34729(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a4:
A	l1+12(FP),H
V$108,H;A	H,52a;A(F)(H*1),G;A	60a,H;A(F)(H*1),H;V$108,H;A(F)(H*1),M
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34729(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;A	52a,H;A(F)(H*1),G;A	56a,H;A(H)(F*1),H;V$108,H;A(H)(F*1),M
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34729(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a5:
A	l1+12(FP),H
V$108,H;A	H,52a;A(F)(H*1),G;A	60a,H;A(F)(H*1),H;V$108,H;A(F)(H*1),M
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34729(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;A	60a,H;A(H)(F*1),H;V$96,H;U(F)(H*1),H;K	H,H;S	a6;B	D,F;R	a8;a6:A	52a,H;A(F)(H*1),G;A	56a,H;A(H)(F*1),H;V$108,H;A(H)(F*1),M
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34729(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:
f
a8:V$32,80(F)
f
a9:R	a9

TEXT ·Fn34727(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;v	H,F;B	32(D),H;I	F,$65536;AN	a0;O Hp28(SB);R	a9;a0:C-32(N),F;A	F,80(D);K	G,G;S	a1;B	D,F;R	a8;a1:
B	D,m+0(FP)
A	G,F;A(F)(H*1),N;V$-3,N;I	N,$3;AD	a2;C	112(G),F;A(F)(H*1),F;C	8(J),N;A(N)(H*1),M;A	F,J;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn35878(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;R	a7;a2:
A	J,l0+8(FP)
A	G,l1+12(FP)
B	F,64a;C	8(G),F;A	F,60a;A(F)(H*1),G;B D,(j);A J,8a;A G,12a;O ·Fn34727(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F
A	l1+12(FP),H
V$12,H;A	H,56a;A(H)(F*1),G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·Fn34727(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;B	64a,H;A(H)(F*1),H;I	H,$8;Y	a5;I	H,$9;Y	a4;V$-10,H;I	H,$2;w	a3;B	D,F;R	a8;a3:
A	l1+12(FP),H
V$112,H;A(F)(H*1),G;A	60a,H;A(F)(H*1),H;V$112,H;A(F)(H*1),M
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34729(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a4:
A	l1+12(FP),H
V$112,H;A	H,52a;A(F)(H*1),G;A	60a,H;A(F)(H*1),H;V$112,H;A(F)(H*1),M
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34729(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;A	52a,H;A(F)(H*1),G;A	56a,H;A(H)(F*1),H;V$112,H;A(H)(F*1),M
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34729(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a5:
A	l1+12(FP),H
V$112,H;A	H,52a;A(F)(H*1),G;A	56a,H;A(H)(F*1),H;V$112,H;A(H)(F*1),M
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34729(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;A	56a,H;A(H)(F*1),H;V$96,H;U(F)(H*1),H;K	H,H;S	a6;B	D,F;R	a8;a6:A	52a,H;A(F)(H*1),G;A	60a,H;A(H)(F*1),H;V$112,H;A(H)(F*1),M
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn34729(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:
f
a8:V$32,80(F)
f
a9:R	a9

TEXT ·Fn34751(SB),$80-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),N;A	96(D),T;A	N,L;v	T,N;I	N,$65536;AN	a0;O Hp28(SB);R	ae;a0:B	32(D),N;C-64(L),T;A	T,80(D);A	H,H;A(N)(H*1),H;K	H,H;AM	a8;C-60(L),H;AG$2,(N)(H*1);A	T,H;A$26254004,(N)(H*1);A	G,H;A(H)(N*1),H;V$20,H;r	N,H;E(H),H;B	64(D),N;l	N,H;w	ad;B	56(D),N;AB$4,H;B(H)(N*1),Q;B	8(H)(N*1),F;B	Ty3(SB),H;l	Q,H;S	ac
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	L,68a;A	T,64a;B(F),H;A	G,J;A	T,G;n$-32;O	H;n$32
B	m+0(FP),H
I	40(H),$0;S	a7;B	32(H),N
A	l0+8(FP),T
C	12(T),L;g(L)(N*1),Q;AE$0,Q;AC	a1;C	4(D),M;g(M)(N*1),M;AE$0,M;AF	a4;W	D,D;R	a6;a1:C	4(D),F;g(N)(F*1),F;AE$0,F;AC	a2;W	D,D;R	a6;a2:C	16(T),X;A(X)(N*1),X;C	8(D),Z;A(Z)(N*1),Z;AP	Q,Q;A	Q,d;u$5,Q;AP	F,F;A	F,G;u$5,F;K	d,d;Ad	X,Q;K	G,G;Ad	Z,F;I	F,Q;Y	a3;W	D,D;R	a6;a3:C	16(D),F;A(F)(N*1),F;C	24(T),X;A(X)(N*1),J;g(L)(N*1),N;C(Q)(Q*1),M;C	6(D),L;V$14,T;K$2,G;t	L,F;K$2,N;t	T,J;B	H,D;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn37983(SB);E 24a,D;K	D,D;S	a5
B	m+0(FP),D
B	32(D),N;B	D,H
A	l0+8(FP),T
a4:C	4(T),M
A	l2+16(FP),J
A	J,T;A(N)(T*1),T;V$56,T;r	N,T;E(T),T;B	64(H),L;A(N)(M*1),G;l	L,T;w	ab;B	56(H),M;AB$4,T;B(T)(M*1),D;B	8(T)(M*1),F;B	Ty3(SB),M;l	D,M;S	aa;B(F),M;B	H,D;n$-32;O	M;n$32
B	m+0(FP),H
I	40(H),$0;S	a7;R	a6;a5:
B	m+0(FP),H
W	D,D;a6:A	D,60a;B	H,D;A	64a,J;B D,(j);A J,8a;O ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a7;B	G,D;A	68a,L;A	60a,G;R	a9;a7:W	D,D
A D,r0+24(FP)
f
a8:W	G,G;a9:A	L,80(D);A	G,D
A D,r0+24(FP)
f
aa:B	M,J;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	Q,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:AR	D,D;R	ae

TEXT ·Fn34780(SB),$96-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	204(J),L;g(F)(L*1),Q;AE$0,Q;AF	a6
B	D,m+0(FP)
C	208(J),X;A(F)(X*1),Z;AP	Q,d;A	d,G;u$5,d;K	G,G;Ad	Z,d;AE$0,Q;AC	a0;A$-1,G;R	a3;a0:
A	J,l0+8(FP)
A	L,84a;A	X,80a;C	216(J),H;A(H)(F*1),F;C	206(J),H;K$2,G;t	H,F;A	F,76a;K	d,d;A$0,M;A	d,H;AV	M,d;A	H,N;v	d,H;C(F)(d*2),J;I	N,H;Ad	N,H;K	N,N;As	H,M;A$95,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn35769(SB);E 24a,D;K	D,D;Y	a1;A	76a,F;v	F,D;Af$1,D;R	a2;a1:A$-1,D;a2:
B	m+0(FP),L
B	32(L),F
A	l0+8(FP),J
A	84a,L;A	80a,X;A	D,G
B	m+0(FP),D
a3:C	200(J),Q;I	G,$-1;Y	a5;K	G,G;AO	a4;A	Q,J;A$2147483647,M;W	H,H;A	H,N;A	H,T;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn35518(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a9;A$1,D
A D,r0+16(FP)
f
a4:g(F)(L*1),G;A	G,J;k$30,G;K$1,J;A$2,J;t	J,G;AG	G,(F)(L*1);A$1,D
A D,r0+16(FP)
f
a5:C	140(J),H;U(F)(H*1),H;AE$0,H;AC	a8;A(F)(X*1),G;AY(F)(L*1),H;AP(H),H;A	H,M;u$5,H;K	M,M;Ad	G,H;K	H,H;AM	a7;A	Q,J;B D,(j);A J,8a;O ·gcasmFwdFn35503(SB)
B	m+0(FP),G
I	40(G),$0;S	a9;a6:W	D,D
A D,r0+16(FP)
f
a7:A	M,G;k$30,M;K$1,G;A$2,G;t	G,M;AG	M,(F)(L*1);A$1,D
A D,r0+16(FP)
f
a8:C	136(J),G;A	G,72a;A	Q,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn35527(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;S	a9;A	72a,J;B D,(j);A J,8a;O ·gcasmFwdFn35503(SB)
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:W	D,D
A D,r0+16(FP)
f
aa:A$1,D
A D,r0+16(FP)
f

TEXT ·Fn34920(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
AK	AL,(D);C-97(J),G;C-65(J),F;I	G,$-26;Av	CL;U	CL,G;I	F,$37;Aq	DL;U	DL,F;K	G,F;Y	a0;A$1,G;R	a8;a0:C-65345(J),G;C-65313(J),F;I	G,$-26;Av	CL;U	CL,G;I	F,$37;Aq	DL;U	DL,F;K	G,F;Y	a1;A$1,G;R	a8;a1:B	32(D),G;I	J,$55295;AD	a2;A	J,F;u$4,J;k$268435454,J;B	·_consts+304(SB),H;V	H,J;g(J)(G*1),J;k$31,F;C(F)(J*4),F;R	a7;a2:I	J,$65535;AD	a5;I	J,$56320;AC	a3;A$640,D;R	a4;a3:W	D,D;a4:A	J,F;u$4,J;k$268435454,J;V	D,J;B	·_consts+304(SB),H;V	H,J;g(J)(G*1),J;k$31,F;C(F)(J*4),F;R	a7;a5:I	J,$1114111;w	a6;A$4756,F;R	a7;a6:A	J,F;u$10,J;k$4194302,J;B	·_consts+296(SB),H;V	H,J;g(J)(G*1),J;A	F,H;u$4,F;k$126,F;C(F)(J*2),F;B	·_consts+304(SB),J;V	J,F;g(F)(G*1),F;k$31,H;C(H)(F*4),F;a7:B	·_consts+304(SB),J;C(J)(F*2),F;A	F,F;g(F)(G*1),G;k$31,G;I	G,$9;AT	CL;U	CL,G;a8:A	G,D
A D,r0+16(FP)
f

TEXT ·Fn34954(SB),$0-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	24(J),N;C	12(J),T;g(F)(T*1),T;A(N)(F*1),N;AE$1,T;AC	a0;C	14(J),N;a0:C	16(J),L;A(L)(F*1),L;V$72,J;A(J)(F*1),J;C(J)(G*8),Q;A	Q,Q;AP	T,T;A	T,X;u$5,T;A(Q)(F*1),Q;K	X,X;Ad	L,T;R	a2;a1:AH	H;A	X,Q;A	D,G;a2:C(Q)(M*1),L;C	1(L),L;I	L,T;AC	a3;C(N)(L*2),L;A	L,L;g(L)(F*1),L;R	a4;a3:A$65535,L;a4:C(J)(G*8),Q;C	8(Q),Q;R	a6;a5:V$8,Q;A	D,G;a6:A	Q,X;A(X)(F*1),X;C(X)(M*1),Z;C	1(Z),Z;I	Z,T;AC	a7;C(N)(Z*2),Z;A	Z,Z;g(Z)(F*1),Z;R	a8;a7:A$65535,Z;a8:g	L,d;g	Z,Z;C	1(G),D;I	Z,d;Y	a5;I	H,$1;AM	a1
A D,r0+24(FP)
f

TEXT ·Fn35014(SB),$0-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),D;C	8(J),F;A(F)(D*1),F;I	G,$1;AM	a1;C	52(F),H;AG$0,(D)(H*1);C	48(F),H;A$0,(D)(H*1);C	68(F),H;z$0,(D)(H*1);C	60(F),H;A$0,(D)(H*1);I	G,$1;Y	a0;C	58(F),G;AG$0,(D)(G*1);C	54(F),G;A$0,(D)(G*1);C	99(F),G;U(D)(G*1),G;I	G,$107;S	a4;C	64(F),G;A(D)(G*1),G;I	G,$1;S	a2;C	40(F),G;A(D)(G*1),G;C	44(G),H;B$0,(D)(H*1);V$36,G;z$0,(D)(G*1);R	a2;a0:C	99(F),G;U(D)(G*1),G;I	G,$107;S	a4;C	64(F),G;A(D)(G*1),G;I	G,$1;S	a4;C	40(F),G;A(D)(G*1),G;C	44(G),F;B$0,(D)(F*1);V$36,G;z$0,(D)(G*1)
f
a1:C	58(F),G;AG$0,(D)(G*1);C	54(F),G;A$0,(D)(G*1);C	99(F),G;U(D)(G*1),G;I	G,$107;S	a4;a2:C	63(J),G;U(G)(D*1),H;K	H,H;S	a3;V$76,J;A$1126769691,(D)(J*1);z$4,(D)(G*1);a3:C	64(F),G;A(D)(G*1),G;I	G,$1;S	a4;C	40(F),G;A(D)(G*1),G;V$52,G;B$1,(D)(G*1);a4:
f

TEXT ·Fn35235(SB),$80-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,T;v	N,H;I	H,$65536;AN	a0;O Hp28(SB);R	ak;a0:B	32(D),H;C-16(T),N;A	N,80(D);C-4(T),N;A$0,(H)(N*1);C	20(J),L;A(L)(H*1),L;K	L,L;Y	a8;B	64(D),H;E	L,L;l	H,L;w	aj;B	56(D),H;AB$4,L;B(H)(L*1),Q;B	8(H)(L*1),F;B	Ty4(SB),H;l	Q,H;S	ai
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	T,60a;A	N,56a;B(F),H;C-4(T),G;n$-24;O	H;n$24
B	m+0(FP),H
I	40(H),$0;S	a7;B	32(H),F;K	D,D;Y	a6;A	D,52a
A	l0+8(FP),M
A	M,M;B	M,64a;A(M)(F*1),J;A	56a,N;A(N)(F*1),T;A	T,48a;K	J,J;Y	a1;A	J,L;A(L)(F*1),L;C(T)(T*1),Q;C	2(Q),Q;I	L,Q;AN	a3;C(T)(T*1),G;C	14(G),G;B	H,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn34279(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),G;R	a2;a1:C(T)(T*1),J;C	14(J),J;B	H,D;B D,(j);A J,8a;O ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a7;B	32(G),F;B	F,J;B	G,F;B	J,G;a2:B	64a,J;A	D,(G)(J*1);K	D,D;Y	a5;A	D,J;A	48a,H;C(H)(H*1),H;C	10(H),H;A	H,(G)(J*1);A	56a,J;A(G)(J*1),T;B	F,H;A	J,N;A	D,J;B	G,F;A	52a,D;a3:C	1(T),G;V$4,J;K	G,G;AO	ab;A	G,M;k$7,G;K	G,G;S	a4;A	M,G;A	J,T;R	ae;a4:A	J,T;R	ad;a5:
A	l2+16(FP),M
A	M,M;A$7,(G)(M*1);B	F,D;A	56a,N;A	60a,T;B	G,H;W	F,F
A	l1+12(FP),G
R	a9;a6:B	H,D
A	l1+12(FP),G
A	56a,N;A	60a,T;B	F,H;W	F,F;R	a9;a7:W	D,D
A D,r0+24(FP)
f
a8:A	M,F;A$16,(H)(F*1);W	F,F;a9:K	G,G;Y	aa;A(H)(N*1),J;A	G,G;A	J,(H)(G*1);aa:A	T,80(D);A	F,D
A D,r0+24(FP)
f
ab:B	H,D
A	l1+12(FP),G
A	60a,T;B	F,H;A	J,F;R	a9;ac:AH	G;A	L,D;ad:A	D,L;U(F)(L*1),L;A	J,Q;AG	L,(F)(Q*1);V$2,J;C	1(D),L;I	G,$1;S	ac;A	M,G;k$-8,G;A	L,D;A	G,Q;A	M,G;A	Q,M;ae:I	G,$8;AF	af;C	8(M),G;R	ah;af:A	T,J;R	ab;ag:V$8,D;V$16,J;ah:A	D,M;U(F)(M*1),M;A	J,L;AG	M,(F)(L*1);C	1(D),M;A	M,M;U(F)(M*1),M;C	2(J),L;A	L,L;AG	M,(F)(L*1);C	2(D),M;A	M,M;U(F)(M*1),M;C	4(J),L;A	L,L;AG	M,(F)(L*1);C	3(D),M;A	M,M;U(F)(M*1),M;C	6(J),L;A	L,L;AG	M,(F)(L*1);C	4(D),M;A	M,M;U(F)(M*1),M;C	8(J),L;A	L,L;AG	M,(F)(L*1);C	5(D),M;A	M,M;U(F)(M*1),M;C	10(J),L;A	L,L;AG	M,(F)(L*1);C	6(D),M;A	M,M;U(F)(M*1),M;C	12(J),L;A	L,L;AG	M,(F)(L*1);C	7(D),M;A	M,M;U(F)(M*1),M;C	14(J),L;A	L,L;AG	M,(F)(L*1);V$-8,G;I	G,$8;AM	ag;A	T,J;R	ab;ai:B	Q,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);aj:O	Tbnd(SB);ak:AR	D,D;R	ak

TEXT ·Fn35274(SB),$48-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AK	AL,(D);K	J,J;Y	a5;I	G,$-1;AW	a4;K	M,M;Y	a3;I	H,$-1;AW	a2;K	G,G;AW	a0;B	32(D),F;R	a1;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	D,G;a1:K	H,H;AN	a7;W	D,D;R	ah;a2:W	D,D;R	a6;a3:W	D,D;R	a6;a4:W	D,D;R	a6;a5:W	D,D;a6:
A D,r0+24(FP)
f
a7:I	H,G;A	H,N;AV	G,H;K	H,H;AO	a8;s	H;R	aa;a8:v	N,G;A	G,D;R	a6;a9:s	J;V$2,M;aa:A	J,T;r	F,T;y(T),T;K	T,T;AW	ab;A	T,L;u$3,T;k$536870908,T;B	·_consts+1576(SB),Q;V	Q,T;A(F)(T*1),T;E	L,Q;AE	Q,T;AF	ac;ab:A$-1,L;ac:A	M,T;g(F)(T*1),T;I	T,$127;AD	ad;A	T,Q;u$3,T;k$8188,T;B	·_consts+1576(SB),X;V	X,T;A(F)(T*1),T;E	Q,X;AE	X,T;AF	ae;ad:A$-2,Q;ae:v	Q,L;K	L,L;S	af;AH	H;I	H,$2;AN	a9;R	a8;af:A	L,D;R	a6;ag:V$2,D;ah:C(D)(M*1),H;A	H,H;g(F)(H*1),H;K	H,H;S	ag;Af$1,D;A	D,H;R	a7

TEXT ·Fn35351(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
I	G,J;AV	J,G;A	G,D
A D,r0+16(FP)
f

TEXT ·Fn35486(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	1(G),H;C	8(J),M;A(M)(F*1),M;C	4(J),N;r	F,N;AP(N),N;A	N,T;u$5,N;K	T,T;Ad	M,N;I	N,H;AO	a1;I	G,N;AC	a1;C	16(J),M;A(F)(M*1),M;AE$1,T;AC	a0;C	6(J),M;a0:C(M)(G*2),M;A	M,M;g(M)(F*1),M;I	M,$91;S	a1;A$1,G;R	a7;a1:C	5(G),M;I	N,M;AW	a3;I	G,N;AC	a3;C	16(J),M;A(F)(M*1),M;AE$1,T;AC	a2;C	6(J),M;a2:C(M)(G*2),J;A	J,J;g(J)(F*1),J;I	J,$91;S	a4;I	N,H;w	a3;C(M)(G*2),G;C	2(G),G;A	G,G;g(F)(G*1),G;I	G,$58;S	a3;A$1,G;R	a7;a3:W	D,D
A D,r0+16(FP)
f
a4:I	J,$92;S	a6;I	N,H;AD	a5;W	G,G;R	a7;a5:C(M)(G*2),G;C	2(G),G;A	G,G;g(F)(G*1),G;A	G,F;k$65503,G;I	G,$80;AT	CL;U	CL,G;I	F,$78;AT	DL;U	DL,F;AQ	F,G;R	a7;a6:W	G,G;a7:A	G,D
A D,r0+16(FP)
f

TEXT ·Fn35550(SB),$72-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	16(J),N;C	4(J),T;g(F)(T*1),T;A(N)(F*1),N;AE$1,T;AC	a0;C	6(J),N;a0:C	8(J),L;AP	T,T;A(L)(F*1),L;K	T,T;AW	a1;u$5,T;A	T,L;a1:I	M,L;AN	a2;A	M,J;R	a3;a2:A	M,J;A	L,M;a3:K	J,J;AN	a4;W	M,M;a4:A	80(D),T;C-16(T),Q;A	Q,80(D);C-2(T),Q;AG	G,(F)(Q*1);v	M,L;C(N)(M*2),J;I	H,L;Ad	H,L;K	H,H;A$0,Q;As	L,Q;K	Q,Q;AO	a6;A	G,L;k$63488,G;I	G,$55296;Y	a5;C(Q)(Q*1),G;R	ab;a5:
B	D,m+0(FP)
A	T,56a;A	N,60a;C-2(T),M;A	Q,G;A$1,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn35764(SB);E 24a,D;A	60a,N;A	56a,T;A	D,G
B	m+0(FP),D
R	a7;a6:W	G,G;a7:A	T,80(D);K	G,G;Y	a8;v	N,G;Af$1,G;R	a9;a8:A$-1,G;a9:A	G,D
A D,r0+24(FP)
f
aa:V$-2,G;V$2,J;ab:A	J,H;g(F)(H*1),H;I	L,H;Y	ac;I	G,$2;S	aa;W	G,G;R	a7;ac:A	J,G;R	a7

TEXT ·Fn35659(SB),$88-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),J;A	J,56a;C-128(J),F;A	F,80(D);V$-112,J;A	J,60a;W	G,G;A$112,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB)
B	m+0(FP),D
A	l0+8(FP),J
A	l1+12(FP),G
A	60a,M
A	l3+20(FP),H
B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn35660(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;S	ae
A	l3+20(FP),G
K	G,G;S	a0;W	T,T;R	ad;a0:B	32(D),F;A	G,H;A(H)(F*1),M;K	M,M;AO	a1;W	T,T;R	ad;a1:A	56a,M;C-108(M),N;C-24(M),T;A(T)(F*1),T;A	T,L;k$-268435456,T;A(N)(F*1),N;I	T,$1610612736;S	a7;k$268435455,L;C	48(N),T;A(T)(F*1),T;I	T,L;AO	a2;V$44,N;C(L)(L*1),T;V(F)(N*1),T;R	a3;a2:V$28,N;v	T,L;C(L)(L*1),T;V(F)(N*1),T;a3:A	T,N;g(N)(F*1),N;A	N,L;k$64512,N;I	N,$56320;S	a6;I	L,$57326;AD	a4;V$2,T;k$1023,L;R	ab;a4:I	L,$57342;AD	a5;C	2(T),N;g(F)(N*1),N;AA$16,L;AQ	N,L;V$4,T;V$537985024,L;R	ab;a5:C	4(T),N;g(N)(F*1),L;C	2(T),N;g(F)(N*1),N;AA$16,N;V$6,T;AQ	N,L;R	ab;a6:B	H,72a;A	T,68a;A	T,J;B D,(j);A J,8a;O ·gcasmFwdFn35766(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l3+20(FP),G
B	72a,H;A	56a,M;A	68a,T;A	D,L
B	m+0(FP),D
R	ab;a7:I	L,$268435455;w	a8;W	T,T;W	L,L;R	ab;a8:K	L,L;Y	a9;V$24,N;A(N)(F*1),N;C(N)(L*4),N;R	aa;a9:A$26272368,N;aa:A	N,Q;A(Q)(F*1),L;C	4(N),T;ab:I	M,$116;Y	ac;C-116(M),N;A	N,N;A	L,(F)(N*1);ac:K	T,T;S	ad;A$17,(F)(H*1);W	T,T;ad:A	T,64a;A	60a,J;B D,(j);A J,8a;O ·gcasmFwdFn35641(SB)
B	m+0(FP),G
I	40(G),$0;Y	af;ae:W	D,D
A D,r0+24(FP)
f
af:B	32(G),F
A	l3+20(FP),J
A	J,J;A(J)(F*1),H;K	H,H;AM	al;A	56a,H;C-116(H),M;A(M)(F*1),M;I	M,$3;Y	ag;A	M,D;A	64a,M;R	ak;ag:A	64a,M;A	M,N;g(N)(F*1),N;I	N,$8709;Y	ah;A$3,D;R	ak;ah:C	2(M),N;g(N)(F*1),N;I	N,$8709;Y	ai;A$3,D;R	ak;ai:C	4(M),N;g(N)(F*1),N;I	N,$8709;Y	aj;A$3,D;R	ak;aj:A$2,(F)(J*1);W	M,M;W	D,D;ak:
A	l2+16(FP),J
K	J,J;Y	am;A	J,J;A	D,(F)(J*1);R	am;al:A	56a,H;W	M,M;am:A	H,80(G);A	M,D
A D,r0+24(FP)
f

TEXT ·Fn35868(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;I	J,$31;w	a8;C	128(J),F;I	F,$8;w	a7;C-65536(J),F;I	F,$34;w	a6;C-65792(J),F;I	F,$32;w	a5;C-66048(J),F;I	F,$13;w	a4;C-66304(J),F;I	F,$21;w	a3;C-66560(J),F;I	F,$8;w	a2;A	J,F;k$-2,J;I	J,$66816;S	a0;B	·_consts+256(SB),J;C(J)(F*4),F;A	F,F;A(F)(G*1),G;R	a1;a0:A$9160398,G;a1:A	G,D
A D,r0+16(FP)
f
a2:B	·_consts+248(SB),F;C(F)(J*4),F;A	F,F;A(F)(G*1),D
A D,r0+16(FP)
f
a3:B	·_consts+240(SB),F;C(F)(J*4),F;A	F,F;A(F)(G*1),D
A D,r0+16(FP)
f
a4:B	·_consts+232(SB),F;C(F)(J*4),F;A	F,F;A(F)(G*1),D
A D,r0+16(FP)
f
a5:B	·_consts+224(SB),F;C(F)(J*4),F;A	F,F;A(F)(G*1),D
A D,r0+16(FP)
f
a6:B	·_consts+216(SB),F;C(F)(J*4),F;A	F,F;A(F)(G*1),D
A D,r0+16(FP)
f
a7:B	·_consts+208(SB),F;C(F)(J*4),F;A	F,F;A(F)(G*1),D
A D,r0+16(FP)
f
a8:B	·_consts+200(SB),F;C(F)(J*4),F;A	F,F;A(F)(G*1),D
A D,r0+16(FP)
f

TEXT ·Fn35879(SB),$80-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,T;v	N,H;I	H,$65536;AN	a0;O Hp28(SB);R	ae;a0:
B	D,m+0(FP)
B	32(D),H;C-32(T),N;A	N,80(D);A	M,M;A(H)(M*1),N;K	N,N;AM	a8;C	4(J),N;A(N)(H*1),T;I	T,$-1;AN	a1;A$1,F;R	a7;a1:C	8(J),L;A(L)(H*1),Q;C	1(T),X;I	Q,T;AO	a2;C	12(J),F;A(H)(F*1),F;R	a5;a2:I	Q,$1073741823;AO	a3;A$1,F;R	a7;a3:C(Q)(Q*1),T;I	X,T;Ad	T,X;I	X,$536870911;w	a4;A$1,F;R	a7;a4:
A	J,l0+8(FP)
A	G,l1+12(FP)
B	M,64a;A	N,60a;A	L,56a;A	X,48a;C	12(J),F;A	F,52a;A(H)(F*1),J;A	X,G;AA$2,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn34279(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a9;B	32(F),H;K	D,D;Y	a6;A	56a,G;A	48a,J;A	J,(H)(G*1);A	52a,G;A	D,(H)(G*1);A	60a,G;A(G)(H*1),X;C	1(X),J;A	G,N;A	X,T
A	l1+12(FP),G
A	J,X;A	D,M;B	F,D;A	M,F;a5:A	X,(H)(N*1);C(F)(T*4),F;A	F,F;A	G,(H)(F*1);R	ab;a6:B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
B	64a,M;A$7,F;a7:A	F,(H)(M*1);a8:C	16(J),M;r	M,H;E(H),H;B	64(D),M;l	M,H;w	ad;B	56(D),M;AB$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),J;l	N,J;S	ac;B(F),H;A	G,J;n$-24;O	H;n$24
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:
f
aa:B	G,D;ab:V$32,80(D)
f
ac:B	N,D;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn35887(SB),$64-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,N;v	M,H;I	H,$65536;AW	a3;B	32(D),H;C-16(N),M;A	M,80(D);C	4(J),T;C	20(J),L;A(L)(H*1),Q;A(T)(H*1),X;K	Q,Q;S	a1;K	X,X;AO	a0;C	12(J),F;A(F)(H*1),F;W	J,J;R	ad;a0:A$-1,G;R	a9;a1:K	X,X;AM	a2;A$-1,G;R	a9;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,52a;A	M,36a;A	T,48a;A	L,44a;C-4(N),Q;A	Q,40a;A	G,(H)(Q*1);W	G,G;W	F,F;R	a6;a3:O Hp28(SB);a4:AR	D,D;R	a4;a5:A	32a,G;V$4,G;B	H,D
A	l0+8(FP),J
A	44a,L;A	40a,Q;B	M,H;A	N,F;A	36a,M;A	52a,N;a6:C	12(J),X;A(H)(X*1),X;V	G,X;A	X,X;A(H)(X*1),X;C-8(N),Z;A	X,(H)(Z*1);AY(H)(L*1),Z;E(Z),Z;A(H)(Q*1),d;C-12(N),Q;A	d,(H)(Q*1);A	M,Q;A	X,(H)(Q*1);B	64(D),H;l	H,Z;w	ab;B	56(D),H;AB$4,Z;B(H)(Z*1),Q;B	8(H)(Z*1),H;B	Ty3(SB),X;l	Q,X;S	aa;A	G,32a;A	F,28a;B(H),T;C-12(N),J;A	M,G;B	H,F;O	T
B	m+0(FP),H
I	40(H),$0;S	a8;K	D,D;S	a7;B	32(H),M;A	28a,N;s	N;A	48a,T;A(T)(M*1),L;I	L,N;AM	a5;B	H,D;A	52a,N;A$-1,G;R	a9;a7:B	H,D;A	52a,N;A	28a,G;R	a9;a8:W	D,D
A D,r0+16(FP)
f
a9:A	N,80(D);A	G,D
A D,r0+16(FP)
f
aa:B	Q,D;B	X,J;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);ac:V$4,F;ad:A	F,M;A(M)(H*1),M;I	M,G;Y	ae;s	J;I	X,J;S	ac;A$-1,G;R	a9;ae:A	J,G;R	a9

TEXT ·Fn35889(SB),$0-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),D;C	4(J),F;A(F)(D*1),F;K	F,F;AO	a1;A	F,H;k$3,F;I	H,$4;AF	a0;W	M,M;W	N,N;R	a6;a0:W	H,H;R	a2;a1:
f
a2:AA$2,H;R	a4;a3:AH	F;V$4,G;V$4,H;a4:C	12(J),M;A(D)(M*1),M;V	H,M;A	M,M;A(D)(M*1),M;A	G,N;A	M,(D)(N*1);I	F,$1;S	a3;R	a1;a5:V$16,M;A	T,H;a6:C(G)(M*1),T;C	12(J),L;A(D)(L*1),Q;V	M,Q;A	Q,Q;A(D)(Q*1),Q;A	T,T;A	Q,(D)(T*1);A(D)(L*1),T;C(T)(M*1),T;C	4(T),T;A	T,T;A(D)(T*1),T;C(M)(G*1),Q;C	4(Q),Q;A	Q,Q;A	T,(D)(Q*1);A(D)(L*1),T;C(T)(M*1),T;C	8(T),T;A	T,T;A(D)(T*1),T;C(M)(G*1),Q;C	8(Q),Q;A	Q,Q;A	T,(D)(Q*1);A(D)(L*1),T;C(T)(M*1),T;C	12(T),T;A	T,T;A(D)(T*1),T;C(M)(G*1),L;C	12(L),L;A	L,L;A	T,(D)(L*1);V$4,N;A	H,T;k$2147483644,H;I	H,N;S	a5;K	F,F;Y	a1;C(M)(G*1),G;C	16(G),G;A	N,H;R	a2

TEXT ·Fn3602(SB),$56-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,44a;V$-16,G;A	G,80(D);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3572(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
f
a1:B	32(F),G;I	D,$-1;S	a2;A	44a,D;A$1,J;R	a9;a2:A	44a,D;C-4(D),J;A(G)(J*1),J;I	J,$55295;AD	a3;A	J,H;u$4,J;k$268435454,J;B	·_consts+304(SB),M;V	M,J;g(J)(G*1),J;k$31,H;C(H)(J*4),J;R	a8;a3:I	J,$65535;AD	a6;I	J,$56320;AC	a4;A$640,H;R	a5;a4:W	H,H;a5:A	J,M;u$4,J;k$268435454,J;V	J,H;B	·_consts+304(SB),N;V	N,H;g(H)(G*1),H;k$31,M;C(M)(H*4),J;R	a8;a6:I	J,$1114111;w	a7;A$4756,J;R	a8;a7:A	J,H;u$10,J;k$4194302,J;B	·_consts+296(SB),M;V	J,M;g(M)(G*1),M;A	H,N;u$4,H;k$126,H;C(H)(M*2),H;B	·_consts+304(SB),M;V	M,H;g(H)(G*1),H;k$31,N;C(N)(H*4),J;a8:B	·_consts+304(SB),H;C(H)(J*2),J;A	J,J;g(J)(G*1),J;k$31,J;I	J,$1;A$2,J;A$3,H;AI	H,J;a9:
A	l1+12(FP),H
V$8,H;A	J,(G)(H*1);A	D,80(F)
f

TEXT ·Fn3603(SB),$56-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,44a;V$-16,G;A	G,80(D);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3572(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
f
a1:B	32(F),G;I	D,$-1;S	a2;A	44a,D;A$1,J;R	a9;a2:A	44a,D;C-4(D),J;A(G)(J*1),J;I	J,$55295;AD	a3;A	J,H;u$4,J;k$268435454,J;B	·_consts+304(SB),M;V	M,J;g(J)(G*1),J;k$31,H;C(H)(J*4),J;R	a8;a3:I	J,$65535;AD	a6;I	J,$56320;AC	a4;A$640,H;R	a5;a4:W	H,H;a5:A	J,M;u$4,J;k$268435454,J;V	J,H;B	·_consts+304(SB),N;V	N,H;g(H)(G*1),H;k$31,M;C(M)(H*4),J;R	a8;a6:I	J,$1114111;w	a7;A$4756,J;R	a8;a7:A	J,H;u$10,J;k$4194302,J;B	·_consts+296(SB),M;V	J,M;g(M)(G*1),M;A	H,N;u$4,H;k$126,H;C(H)(M*2),H;B	·_consts+304(SB),M;V	M,H;g(H)(G*1),H;k$31,N;C(N)(H*4),J;a8:B	·_consts+304(SB),H;C(H)(J*2),J;A	J,J;g(J)(G*1),J;k$31,J;I	J,$3;A$2,J;A$3,H;AI	H,J;a9:
A	l1+12(FP),H
V$8,H;A	J,(G)(H*1);A	D,80(F)
f

TEXT ·Fn3605(SB),$56-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,44a;V$-16,G;A	G,80(D);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3572(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
f
a1:B	32(F),J;I	D,$-1;S	a2;A	44a,D;A$1,H;R	a9;a2:A	44a,D;C-4(D),H;A(J)(H*1),H;I	H,$55295;AD	a3;A	H,M;u$4,H;k$268435454,H;B	·_consts+304(SB),N;V	N,H;g(H)(J*1),H;k$31,M;C(M)(H*4),H;R	a8;a3:I	H,$65535;AD	a6;I	H,$56320;AC	a4;A$640,G;R	a5;a4:W	G,G;a5:A	H,M;u$4,H;k$268435454,H;C(G)(H*1),N;B	·_consts+304(SB),T;V	T,N;g(N)(J*1),N;k$31,M;C(M)(N*4),H;R	a8;a6:I	H,$1114111;w	a7;A$4756,H;R	a8;a7:A	H,M;u$10,H;k$4194302,H;B	·_consts+296(SB),N;V	H,N;g(N)(J*1),N;A	M,T;u$4,M;k$126,M;C(M)(N*2),M;B	·_consts+304(SB),N;V	N,M;g(M)(J*1),M;k$31,T;C(T)(M*4),H;a8:B	·_consts+304(SB),M;C(M)(H*2),H;A	H,H;g(H)(J*1),H;E	H,G;A$62,H;u	G,H;K$1,H;A$2,H;A$3,M;t	M,H;a9:
A	l1+12(FP),G
V$8,G;A	H,(J)(G*1);A	D,80(F)
f

TEXT ·Fn3606(SB),$56-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,44a;V$-16,G;A	G,80(D);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3572(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
f
a1:B	32(F),J;I	D,$-1;S	a2;A	44a,D;A$1,H;R	a9;a2:A	44a,D;C-4(D),H;A(J)(H*1),H;I	H,$55295;AD	a3;A	H,M;u$4,H;k$268435454,H;B	·_consts+304(SB),N;V	N,H;g(H)(J*1),H;k$31,M;C(M)(H*4),H;R	a8;a3:I	H,$65535;AD	a6;I	H,$56320;AC	a4;A$640,G;R	a5;a4:W	G,G;a5:A	H,M;u$4,H;k$268435454,H;C(G)(H*1),N;B	·_consts+304(SB),T;V	T,N;g(N)(J*1),N;k$31,M;C(M)(N*4),H;R	a8;a6:I	H,$1114111;w	a7;A$4756,H;R	a8;a7:A	H,M;u$10,H;k$4194302,H;B	·_consts+296(SB),N;V	H,N;g(N)(J*1),N;A	M,T;u$4,M;k$126,M;C(M)(N*2),M;B	·_consts+304(SB),N;V	N,M;g(M)(J*1),M;k$31,T;C(T)(M*4),H;a8:B	·_consts+304(SB),M;C(M)(H*2),H;A	H,H;g(H)(J*1),H;E	H,G;A$574,H;u	G,H;K$1,H;A$2,H;A$3,M;t	M,H;a9:
A	l1+12(FP),G
V$8,G;A	H,(J)(G*1);A	D,80(F)
f

TEXT ·Fn36068(SB),$72-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-16(F),N;B	32(D),T;A	N,80(D);K	J,J;Y	aa;K	G,G;Y	a9;A	J,N;g(T)(N*1),N;I	N,$2;S	a8;C	32(J),H;A(T)(H*1),H;K	H,H;Y	a0;C	32(J),N;R	a1;a0:C	24(J),N;a1:C	28(J),L;A(L)(T*1),L;K	H,H;Y	a2;A$32,H;R	a3;a2:A$24,H;a3:
A	M,l2+16(FP)
A	F,48a;A	N,52a;V	J,H;A	H,H;A(H)(T*1),H;v	H,L;I	M,L;w	a5
A	G,l1+12(FP)
A	M,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn36069(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ab;K	D,D;Y	a4;B	F,D;A	48a,F;A$-1,M;R	a7;a4:B	32(F),T;A	52a,N;A	N,L;A(L)(T*1),H;B	F,D
A	l1+12(FP),G
A	48a,F
A	l2+16(FP),M
a5:K	M,M;Y	a6;B	T,56a;A	H,J;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	48a,F
A	l2+16(FP),M
A	52a,N;B	56a,T;a6:A	N,G;V	M,(T)(G*1);a7:A	F,80(D);A	M,D
A D,r0+24(FP)
f
a8:A$9560245,J;A$9125207,G;A$111,M;A$8889757,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;S	ab;O Hp28(SB);R	ae;a9:A$9260748,J;A$9125207,G;A$110,M;A$8889757,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;S	ab;O Hp28(SB);R	ad;aa:A$9260470,J;A$9125207,G;A$109,M;A$8889757,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;S	ab;O Hp28(SB);R	ac;ab:W	D,D
A D,r0+24(FP)
f
ac:R	ac;ad:R	ad;ae:R	ae

TEXT ·Fn36073(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
AK	AL,(D);K	J,J;Y	a2;B	32(D),F;A	J,N;g(F)(N*1),T;I	T,$2;Y	a0;A$9560245,J;A$9125207,G;A$304,M;A$8688294,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;S	a3;O Hp28(SB);R	a6;a0:
A	J,l0+8(FP)
B	N,56a;C	2(J),G;g(F)(G*1),G;AG	G,54a;A$44,J;B D,(j);A J,8a;O ·gcasmFwdFn36088(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a3;K	D,D;Y	a1;B	32(G),F;C	2(D),N;C	4(D),T
A	l0+8(FP),L
C	8(L),Q;C	8(D),X;A$-1,(F)(X*1);A	D,Z;AG$2,(F)(Z*1);g	54a,d;AG	d,(F)(N*1);B	·_consts+1600(SB),N;A(N)(F*1),N;A	N,(F)(T*1);B(Q)(F*1),N;B	N,(F)(X*1);B	56a,N;B(N)(F*1),N;B	N,(F)(Z*1);C	40(L),T;A(T)(F*1),T;C	40(D),Q;A	T,(F)(Q*1);C	32(L),T;B(T)(F*1),T;C	32(D),Q;B	T,(F)(Q*1);C	24(L),T;B(T)(F*1),T;C	24(D),Q;B	T,(F)(Q*1);C	16(L),T;B(T)(F*1),T;C	16(D),L;B	T,(F)(L*1);g	N,F;I	F,$2;Y	a1;B	G,D;A$9560166,J;A$9125207,G;A$312,M;A$8688294,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;S	a3;O Hp28(SB);R	a5;a1:
A D,r0+16(FP)
f
a2:A$9260470,J;A$9125207,G;A$303,M;A$8688294,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;S	a3;O Hp28(SB);R	a4;a3:W	D,D
A D,r0+16(FP)
f
a4:R	a4;a5:R	a5;a6:R	a6

TEXT ·Fn3609(SB),$56-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,44a;V$-16,G;A	G,80(D);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3572(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
f
a1:B	32(F),J;I	D,$-1;S	a2;A	44a,D;A$1,H;R	a9;a2:A	44a,D;C-4(D),H;A(J)(H*1),H;I	H,$55295;AD	a3;A	H,M;u$4,H;k$268435454,H;B	·_consts+304(SB),N;V	N,H;g(H)(J*1),H;k$31,M;C(M)(H*4),H;R	a8;a3:I	H,$65535;AD	a6;I	H,$56320;AC	a4;A$640,G;R	a5;a4:W	G,G;a5:A	H,M;u$4,H;k$268435454,H;C(G)(H*1),N;B	·_consts+304(SB),T;V	T,N;g(N)(J*1),N;k$31,M;C(M)(N*4),H;R	a8;a6:I	H,$1114111;w	a7;A$4756,H;R	a8;a7:A	H,M;u$10,H;k$4194302,H;B	·_consts+296(SB),N;V	H,N;g(N)(J*1),N;A	M,T;u$4,M;k$126,M;C(M)(N*2),M;B	·_consts+304(SB),N;V	N,M;g(M)(J*1),M;k$31,T;C(T)(M*4),H;a8:B	·_consts+304(SB),M;C(M)(H*2),H;A	H,H;g(H)(J*1),H;E	H,G;A$-389122,H;u	G,H;K$1,H;A$2,H;A$3,M;t	M,H;a9:
A	l1+12(FP),G
V$8,G;A	H,(J)(G*1);A	D,80(F)
f

TEXT ·Fn36093(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	F,48a;C-16(F),H;B	32(D),M;A	H,80(D);K	G,G;Y	a8
A	J,l0+8(FP)
K	J,J;Y	a0;C-8(F),H;R	a1;a0:
A	G,l1+12(FP)
A$8,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;K	D,D;Y	a7
B	m+0(FP),G
B	32(G),M
A	l1+12(FP),G
A	48a,F
A	l0+8(FP),J
A	D,H
B	m+0(FP),D
a1:C	4(G),N;A(M)(N*1),T;K	T,T;S	a2;C	4(H),G;A$0,(M)(G*1);K	J,J;A$0,G;R	a4;a2:A	G,G;A(M)(G*1),T;I	T,$-1;Y	a6;A	N,60a;B	G,64a;A	H,52a;C	1(T),J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;K	D,D;Y	a5;A	52a,F;C	4(F),H
B	m+0(FP),N
B	32(N),T;A	D,(T)(H*1);B	64a,L;A(L)(T*1),M;K	M,M;Y	a3;A	H,56a;B	T,72a;A	60a,F;A(F)(T*1),G;A	D,J;B	N,D;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	52a,F;A	56a,H
B	m+0(FP),N
B	72a,T;B	64a,L;a3:A(T)(H*1),D;V(T)(L*1),D;A	D,D;z$0,(T)(D*1);A(L)(T*1),D
A	l0+8(FP),G
K	G,G;A	G,J;A	F,H;B	T,M;A	D,G;B	N,D;A	48a,F;a4:A	H,H;A	G,(M)(H*1);Y	a9;B(M)(H*1),G;A	J,J;B	G,(M)(J*1);R	a9;a5:
B	m+0(FP),D
B D,(j);O ·gcasmFwdFn36077(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	aa;B	32(G),M;A	D,F;A$2,(M)(F*1);B	G,D;A	48a,F
A	l0+8(FP),J
A	52a,H;a6:C	4(H),G;A$0,(M)(G*1);K	J,J;S	a9;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	48a,F;R	a9;a7:
B	m+0(FP),D
B D,(j);O ·gcasmFwdFn36077(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	aa;B	32(G),F;A	D,D;A$2,(F)(D*1);B	G,D;A	48a,F;R	a9;a8:B D,(j);O ·gcasmFwdFn36077(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	aa;B	32(G),F;A	D,D;A$1,(F)(D*1);B	G,D;A	48a,F;a9:A	F,80(D)
f
aa:
f

TEXT ·Fn3611(SB),$56-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,44a;V$-16,G;A	G,80(D);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3572(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
f
a1:B	32(F),G;I	D,$-1;S	a2;A	44a,D;A$1,J;R	a9;a2:A	44a,D;C-4(D),J;A(G)(J*1),J;I	J,$55295;AD	a3;A	J,H;u$4,J;k$268435454,J;B	·_consts+304(SB),M;V	M,J;g(J)(G*1),J;k$31,H;C(H)(J*4),J;R	a8;a3:I	J,$65535;AD	a6;I	J,$56320;AC	a4;A$640,H;R	a5;a4:W	H,H;a5:A	J,M;u$4,J;k$268435454,J;V	J,H;B	·_consts+304(SB),N;V	N,H;g(H)(G*1),H;k$31,M;C(M)(H*4),J;R	a8;a6:I	J,$1114111;w	a7;A$4756,J;R	a8;a7:A	J,H;u$10,J;k$4194302,J;B	·_consts+296(SB),M;V	J,M;g(M)(G*1),M;A	H,N;u$4,H;k$126,H;C(H)(M*2),H;B	·_consts+304(SB),M;V	M,H;g(H)(G*1),H;k$31,N;C(N)(H*4),J;a8:B	·_consts+304(SB),H;C(H)(J*2),J;A	J,J;U(G)(J*1),J;K$31,J;A$2,J;A$3,H;t	H,J;a9:
A	l1+12(FP),H
V$8,H;A	J,(G)(H*1);A	D,80(F)
f

TEXT ·Fn36120(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	J,F;A(G)(F*1),F;V$4,J;A(J)(G*1),J;I	J,F;w	a1;A	J,H;v	F,J;A	F,M;v	H,F;A	J,H;k$7,J;I	F,$-8;AD	a0;k$-8,H;W	D,D;R	a6;a0:W	D,D;R	a4;a1:W	D,D;a2:A	D,G;u$5,D;V	G,D
A D,r0+16(FP)
f
a3:AH	J;s	M;A	F,D;a4:A	M,F;U(F)(G*1),F;Ac$997,D,H;V	H,F;I	J,$1;S	a3;A	F,D;R	a2;a5:V$-8,H;A	F,D;a6:C	7(M),F;A	F,F;U(F)(G*1),F;C	6(M),N;A	N,N;U(N)(G*1),N;C	5(M),T;A	T,T;U(T)(G*1),T;C	4(M),L;A	L,L;U(L)(G*1),L;C	3(M),Q;A	Q,Q;U(Q)(G*1),Q;C	2(M),X;A	X,X;U(X)(G*1),X;C	1(M),Z;A	Z,Z;U(Z)(G*1),Z;A	M,d;U(d)(G*1),d;Ac$997,D,D;V	D,d;Ac$997,d,d;V	d,Z;Ac$997,Z,Z;V	Z,X;Ac$997,X,X;V	X,Q;Ac$997,Q,Q;V	Q,L;Ac$997,L,L;V	L,T;Ac$997,T,T;V	T,N;Ac$997,N,N;V	N,F;V$8,M;I	H,$8;S	a5;K	J,J;Y	a7;A	F,D;R	a4;a7:A	F,D;R	a2

TEXT ·Fn3615(SB),$56-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,44a;V$-16,G;A	G,80(D);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3572(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
f
a1:B	32(F),J;I	D,$-1;S	a2;A	44a,D;A$1,H;R	a9;a2:A	44a,D;C-4(D),H;A(J)(H*1),H;I	H,$55295;AD	a3;A	H,M;u$4,H;k$268435454,H;B	·_consts+304(SB),N;V	N,H;g(H)(J*1),H;k$31,M;C(M)(H*4),H;R	a8;a3:I	H,$65535;AD	a6;I	H,$56320;AC	a4;A$640,G;R	a5;a4:W	G,G;a5:A	H,M;u$4,H;k$268435454,H;C(G)(H*1),N;B	·_consts+304(SB),T;V	T,N;g(N)(J*1),N;k$31,M;C(M)(N*4),H;R	a8;a6:I	H,$1114111;w	a7;A$4756,H;R	a8;a7:A	H,M;u$10,H;k$4194302,H;B	·_consts+296(SB),N;V	H,N;g(N)(J*1),N;A	M,T;u$4,M;k$126,M;C(M)(N*2),M;B	·_consts+304(SB),N;V	N,M;g(M)(J*1),M;k$31,T;C(T)(M*4),H;a8:B	·_consts+304(SB),M;C(M)(H*2),H;A	H,H;g(H)(J*1),H;E	H,G;A$122880,H;u	G,H;K$1,H;A$2,H;A$3,M;t	M,H;a9:
A	l1+12(FP),G
V$8,G;A	H,(J)(G*1);A	D,80(F)
f

TEXT ·Fn3617(SB),$56-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,44a;V$-16,G;A	G,80(D);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3572(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
f
a1:B	32(F),J;I	D,$-1;S	a2;A	44a,D;A$1,H;R	a9;a2:A	44a,D;C-4(D),H;A(J)(H*1),H;I	H,$55295;AD	a3;A	H,M;u$4,H;k$268435454,H;B	·_consts+304(SB),N;V	N,H;g(H)(J*1),H;k$31,M;C(M)(H*4),H;R	a8;a3:I	H,$65535;AD	a6;I	H,$56320;AC	a4;A$640,G;R	a5;a4:W	G,G;a5:A	H,M;u$4,H;k$268435454,H;C(G)(H*1),N;B	·_consts+304(SB),T;V	T,N;g(N)(J*1),N;k$31,M;C(M)(N*4),H;R	a8;a6:I	H,$1114111;w	a7;A$4756,H;R	a8;a7:A	H,M;u$10,H;k$4194302,H;B	·_consts+296(SB),N;V	H,N;g(N)(J*1),N;A	M,T;u$4,M;k$126,M;C(M)(N*2),M;B	·_consts+304(SB),N;V	N,M;g(M)(J*1),M;k$31,T;C(T)(M*4),H;a8:B	·_consts+304(SB),M;C(M)(H*2),H;A	H,H;g(H)(J*1),H;E	H,G;A$-491522,H;u	G,H;K$1,H;A$2,H;A$3,M;t	M,H;a9:
A	l1+12(FP),G
V$8,G;A	H,(J)(G*1);A	D,80(F)
f

TEXT ·Fn3618(SB),$56-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,44a;V$-16,G;A	G,80(D);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3572(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
f
a1:B	32(F),J;I	D,$-1;S	a2;A	44a,D;A$1,H;R	a9;a2:A	44a,D;C-4(D),H;A(J)(H*1),H;I	H,$55295;AD	a3;A	H,M;u$4,H;k$268435454,H;B	·_consts+304(SB),N;V	N,H;g(H)(J*1),H;k$31,M;C(M)(H*4),H;R	a8;a3:I	H,$65535;AD	a6;I	H,$56320;AC	a4;A$640,G;R	a5;a4:W	G,G;a5:A	H,M;u$4,H;k$268435454,H;C(G)(H*1),N;B	·_consts+304(SB),T;V	T,N;g(N)(J*1),N;k$31,M;C(M)(N*4),H;R	a8;a6:I	H,$1114111;w	a7;A$4756,H;R	a8;a7:A	H,M;u$10,H;k$4194302,H;B	·_consts+296(SB),N;V	H,N;g(N)(J*1),N;A	M,T;u$4,M;k$126,M;C(M)(N*2),M;B	·_consts+304(SB),N;V	N,M;g(M)(J*1),M;k$31,T;C(T)(M*4),H;a8:B	·_consts+304(SB),M;C(M)(H*2),H;A	H,H;g(H)(J*1),H;E	H,G;A$4030,H;u	G,H;K$1,H;A$2,H;A$3,M;t	M,H;a9:
A	l1+12(FP),G
V$8,G;A	H,(J)(G*1);A	D,80(F)
f

TEXT ·Fn36203(SB),$32-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),H;C	12(J),N;A(N)(H*1),N;I	N,$1;AM	a1;C	24(J),N;r	N,H;E(H),H;B	64(D),N;l	N,H;w	af;B	56(D),N;AB$4,H;B(N)(H*1),T;B	8(N)(H*1),F;B	Ty6(SB),J;l	T,J;S	ae
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B(F),H;A	G,J;O	H
B	m+0(FP),G
I	40(G),$0;S	a6;K	D,D;AW	a5;B	32(G),F
A	l1+12(FP),J
I	J,$255;w	a0;A	J,G
A	l2+16(FP),M
B	F,H;R	a1;a0:I	D,$2;AF	a4;A	J,G
A	l2+16(FP),M
B	F,H;a1:C	48(M),F;A(F)(H*1),F;K	F,F;Y	a3;A	F,F;A(F)(H*1),F;A	F,J;A(J)(H*1),J;K	J,J;Y	a2;A	J,D;W	N,N;R	ab;a2:W	D,D;R	a9;a3:W	J,J;R	a8;a4:A	J,M;u$3,J;k$536870908,J
A	l2+16(FP),N
C(N)(J*1),J;C	16(J),J;A	J,J;A(J)(F*1),J;E	M,G;u	G,J;k$1,J;A	N,M;B	F,H;R	a8;a5:W	D,D;R	a7;a6:W	D,D
A D,r0+24(FP)
f
a7:
A D,r0+24(FP)
f
a8:C	12(M),G;A(G)(H*1),D;k$1,D;W	J,D;R	a7;a9:I	D,J;AF	aa;W	J,J;R	a8;aa:C(F)(D*8),F;C	4(F),F;A	F,F;A(F)(H*1),F;I	F,G;Aq	CL;U	CL,J;R	a8;ab:C(N)(J*1),T;A	T,L;AA$2,T;AQ$4,T;C(T)(F*1),T;C	4(T),T;A	T,T;A(T)(H*1),T;u$1,L;I	T,G;AC	ac;C	1(L),N;I	T,G;ac:AF	ad;A	L,J;ad:I	J,N;AD	ab;A	D,J;A	N,D;R	a9;ae:B	T,D;B	Ty1(SB),G;O	Tsig(SB);af:O	Tbnd(SB);AR	D,D

TEXT ·Fn3623(SB),$56-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,44a;V$-16,G;A	G,80(D);W	J,J;B D,(j);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;S	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn3572(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
f
a1:B	32(F),J;I	D,$-1;S	a2;A	44a,D;A$1,H;R	a9;a2:A	44a,D;C-4(D),H;A(J)(H*1),H;I	H,$55295;AD	a3;A	H,M;u$4,H;k$268435454,H;B	·_consts+304(SB),N;V	N,H;g(H)(J*1),H;k$31,M;C(M)(H*4),H;R	a8;a3:I	H,$65535;AD	a6;I	H,$56320;AC	a4;A$640,G;R	a5;a4:W	G,G;a5:A	H,M;u$4,H;k$268435454,H;C(G)(H*1),N;B	·_consts+304(SB),T;V	T,N;g(N)(J*1),N;k$31,M;C(M)(N*4),H;R	a8;a6:I	H,$1114111;w	a7;A$4756,H;R	a8;a7:A	H,M;u$10,H;k$4194302,H;B	·_consts+296(SB),N;V	H,N;g(N)(J*1),N;A	M,T;u$4,M;k$126,M;C(M)(N*2),M;B	·_consts+304(SB),N;V	N,M;g(M)(J*1),M;k$31,T;C(T)(M*4),H;a8:B	·_consts+304(SB),M;C(M)(H*2),H;A	H,H;g(H)(J*1),H;E	H,G;A$37748798,H;u	G,H;K$1,H;A$2,H;A$3,M;t	M,H;a9:
A	l1+12(FP),G
V$8,G;A	H,(J)(G*1);A	D,80(F)
f

TEXT ·Fn36480(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	4(J),H;A(H)(F*1),H;I	H,$2;AM	a4;K	H,H;Y	a0;AM	a5;R	ab;a0:K	J,J;S	a1;W	F,F;R	a2;a1:V$36,J;A(F)(J*1),F;a2:K	F,F;S	a3;A	F,24a;O ·gcasmH290(SB);A	24a,D;K	D,D
A	l1+12(FP),G
A	D,F;a3:Y	at;A	G,D;A	F,G;W	F,F;DIVL	G;A	F,D
A D,r0+16(FP)
f
a4:I	H,$3;Y	af;I	H,$5;AM	a7;a5:C	480(J),H;A(H)(F*1),H;C	464(J),M;A(M)(F*1),M;C(H)(M*8),N;K	M,M;Y	a6;B	F,56a;A	H,36a;A	N,32a;R	aq;a6:A	N,D;R	an;a7:I	H,$6;S	ab;K	J,J;S	a8;W	G,G;R	aa;a8:C	488(J),H;A(H)(F*1),H;K	H,H;Y	a9;C	4(H),J;A(J)(F*1),J;AH	J;k	G,J;C(H)(J*8),G;C	12(G),G;A	G,G;A(G)(F*1),G;R	aa;a9:V$36,J;A(F)(J*1),F;AH	F;k	F,G;aa:A	G,D
A D,r0+16(FP)
f
ab:K	J,J;S	ac;W	F,F;R	ad;ac:V$36,J;A(F)(J*1),F;ad:K	F,F;S	ae;A	F,44a;O ·gcasmH290(SB);A	44a,D;K	D,D
A	l1+12(FP),G
A	D,F;ae:Y	am;A	G,D;A	F,G;W	F,F;DIVL	G;A	F,D
A D,r0+16(FP)
f
af:B	·_consts+1608(SB),G;B	·_consts+1616(SB),H;A(H)(F*1),H;A(G)(F*1),G;K	H,H;S	ag;A	G,G;A(G)(F*1),H;Ac$1103515245,H,H;V$12345,H;k$2147483647,H;A	H,(F)(G*1);R	ah;ag:B	·_consts+1624(SB),M;A(F)(M*1),M;C(G)(M*4),N;A	N,N;A(N)(F*1),T;B	·_consts+1632(SB),L;A(F)(L*1),L;C(G)(L*4),G;A	G,G;V(F)(G*1),T;A	T,(F)(N*1);C	1(L),G;B	·_consts+1632(SB),N;s	M;u$1,T;I	H,G;A$0,L;t	G,L;A	L,(F)(N*1);B	·_consts+1624(SB),G;I	H,M;A$0,N;t	M,N;A	N,(F)(G*1);A	T,H;ah:K	J,J;S	ai;W	G,G;R	aj;ai:C	36(J),G;A(F)(G*1),G;aj:K	G,G;S	ak;A	G,48a;A	H,52a;O ·gcasmH290(SB);A	48a,D;K	D,D;A	D,G;A	52a,H;ak:Y	al;A	H,D;W	F,F;DIVL	G;A	F,D
A D,r0+16(FP)
f
al:O	Tdiv(SB);am:O	Tdiv(SB);an:I	N,D;Y	ao;A	N,H;ao:A	H,G;A(F)(G*1),D
A D,r0+16(FP)
f
ap:A	G,H;A	M,N;aq:A	H,40a;A	N,28a;A	N,D;v	H,D;Af$3,D;A$2,J;A D,(j);A J,4a;O ·gcasmH287(SB);E 8a,D;A	40a,G;C(G)(D*8),F;C	4(F),F;A	F,F;B	56a,H;A(H)(F*1),F;C(G)(D*8),M
A	l1+12(FP),N
I	F,N;AC	ar;C(G)(D*8),G;C	8(G),G;ar:AC	as;A	28a,M;as:I	M,G;AD	ap;A	32a,D;B	H,F;A	36a,H;A	M,N;R	an;at:O	Tdiv(SB);AR	D,D

TEXT ·Fn36506(SB),$80-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AK	AL,(D);K	H,H;Y	a1;K	M,M;A$0,F;t	G,F;K	F,F;Y	a0;B	32(D),F;C	1(J),T;U(T)(F*1),T;W	N,N;R	a4;a0:A$33,G;A$9421976,M;A$9456646,H;A$39,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn36456(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a2
A D,r0+24(FP)
f
a1:A$38,G;A$9381292,M;A$8698529,H;A$33,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn36456(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a2
A D,r0+24(FP)
f
a2:W	D,D
A D,r0+24(FP)
f
a3:A	T,N;A	X,T;a4:C(M)(N*4),L;A	L,L;A(L)(F*1),L;C-251(L),Q;I	Q,$-251;w	a8;C	2(J),Q;U(Q)(F*1),Q;A	T,X;k$2,T;u$1,T;AE$3,Q;SETCC	R11B;U	R11B,Q;AQ	T,Q;K	Q,Q;S	a7;C(G)(N*4),T;A	T,T;A(T)(F*1),T;R	a6;a5:AH	L;s	T;a6:A	T,Q;r	F,Q;y(Q),Q;V$-33,Q;I	Q,$94;AC	aa;I	L,$1;S	a5;a7:C	1(N),T;I	H,T;S	a3;R	a9;a8:A$33,G;A$9386141,M;A$9467040,H;A$26,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn36456(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a2
A D,r0+24(FP)
f
a9:W	D,D
A D,r0+24(FP)
f
aa:A$33,G;A$9400047,M;A$9454774,H;A$35,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn36456(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a2
A D,r0+24(FP)
f

TEXT ·Fn36570(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AK	AL,(D);K	J,J;Y	af;E	G,G;B	32(D),F;l	G,$12;AD	ae;AY ·Fn36570_jt23(SB),D;R(D)(G*8);c$0x0F;c$0x1F;c$0x80;q$0xD9856130;c$0x0F;c$0x1F;c$0x80;q$0x267A9ECF;R a0;c$0x0F;c$0x1F;c$0x80;q$0xD971A3B6;c$0x0F;c$0x1F;c$0x80;q$0x268E5C49;R a1;c$0x0F;c$0x1F;c$0x80;q$0xD971AF9B;c$0x0F;c$0x1F;c$0x80;q$0x268E5064;R a2;c$0x0F;c$0x1F;c$0x80;q$0xD973E3BF;c$0x0F;c$0x1F;c$0x80;q$0x268C1C40;R a3;c$0x0F;c$0x1F;c$0x80;q$0xD976F82F;c$0x0F;c$0x1F;c$0x80;q$0x268907D0;R a4;c$0x0F;c$0x1F;c$0x80;q$0xD97A136B;c$0x0F;c$0x1F;c$0x80;q$0x2685EC94;R a5;c$0x0F;c$0x1F;c$0x80;q$0xD97A1BEA;c$0x0F;c$0x1F;c$0x80;q$0x2685E415;R a6;c$0x0F;c$0x1F;c$0x80;q$0xD993D2B0;c$0x0F;c$0x1F;c$0x80;q$0x266C2D4F;R a7;c$0x0F;c$0x1F;c$0x80;q$0xD996F152;c$0x0F;c$0x1F;c$0x80;q$0x26690EAD;R a8;c$0x0F;c$0x1F;c$0x80;q$0xD997009D;c$0x0F;c$0x1F;c$0x80;q$0x2668FF62;R a9;c$0x0F;c$0x1F;c$0x80;q$0x9385D7D8;c$0x0F;c$0x1F;c$0x80;q$0x6C7A2827;R aa;c$0x0F;c$0x1F;c$0x80;q$0x9383A567;c$0x0F;c$0x1F;c$0x80;q$0x6C7C5A98;R ac;c$0x0F;c$0x1F;c$0x80;q$0x93807FF9;c$0x0F;c$0x1F;c$0x80;q$0x6C7F8006;R ad;a0:A$23360,D;R	ab;a1:A$23351,D;R	ab;a2:A$23361,D;R	ab;a3:A$4,D;R	ag;a4:A$4,D;R	ag;a5:A$23354,D;R	ab;a6:A$23355,D;R	ab;a7:A$23356,D;R	ab;a8:A$23358,D;R	ab;a9:A$23359,D;R	ab;aa:A$23357,D;ab:A	J,G;A	D,(F)(G*1);R	ae;ac:A$4,D;R	ag;ad:A	J,G;A$23360,(F)(G*1);A$3,D
A D,r0+16(FP)
f
ae:C	4(J),G;A$0,(F)(G*1);W	D,D;R	ag;af:A$4,D;ag:
A D,r0+16(FP)
f

TEXT ·Fn36628(SB),$72-12
P
B m+0(FP),D
E l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,N;v	H,N;B	32(D),H;I	N,$65536;AW	a0;C-16(G),N;A	N,80(D);K	J,J;Y	a2;I	J,$27958992;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,44a;C	120(J),N;A(N)(H*1),T;K	T,T;AO	a3;A	N,60a;W	F,F;W	M,M;R	a7;a0:O Hp28(SB);a1:AR	D,D;R	a1;a2:A	G,80(D)
f
a3:C	116(J),G;A(H)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;R	a5;a4:A	J,F;A(G)(F*1),F;A	F,(G)(H*1);B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;a5:
A	l0+8(FP),F
C	144(F),H;A(H)(G*1),J;K	J,J;S	a4;V$12,F;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l0+8(FP),J
B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	44a,G;R	a2;a6:A	52a,T;V$20,T
A	l0+8(FP),J
A	H,N;B	G,H;A	F,M;A	44a,G;A	T,F;a7:A	F,52a;A	M,48a;C	116(J),T;A(H)(T*1),L;C(F)(L*1),Q;C	16(Q),Q;A	Q,Q;U(H)(Q*1),Q;C(F)(L*1),X;I	Q,$1;S	a8;C-4(G),Q;A	J,(H)(Q*1);C(F)(L*1),L;C	8(L),L;A	L,L;A	X,Q;r	H,Q;E(Q),Q;B	64(D),X;A(H)(L*1),H;l	X,Q;w	ac;B	56(D),L;AB$4,Q;B(L)(Q*1),X;B	8(L)(Q*1),L;B	Ty4(SB),Q;l	X,Q;S	ab;A	T,56a;B(L),N;V$-4,G;A$5,J;A	H,M;B	L,F;n$-16;O	N;n$16
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),H;A	56a,G;A(G)(H*1),L;A	52a,F;a8:C(L)(F*1),G;C	4(G),G;A	G,G;A(H)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	48a,F;s	F;A	60a,H;A(H)(G*1),M;I	M,F;AM	a6;R	aa;a9:
f
aa:
A	l0+8(FP),J
B	G,H;R	a3;ab:B	X,D;B	Q,J;B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);AR	D,D

TEXT ·Fn36743(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AK	AL,(D);K	J,J;Y	a3;B	32(D),F;C	8(J),H;A(H)(F*1),M;K	M,M;Y	a2
B	D,m+0(FP)
A	H,52a;C	4(J),N;A	N,48a;A(N)(F*1),T;A	T,L;W$2147483647,T;I	G,T;AC	a0;C(G)(L*1),T;C	1(T),T;I	M,T;AF	a8;A$1,D;R	a4;a0:A	J,G;A(F)(G*1),J;I	J,$26626304;Y	a1;B	G,56a;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),F;B	56a,G;A	52a,H;A	48a,N;a1:A$0,(F)(N*1);A$26626304,(F)(G*1);R	a5;a2:W	D,D;R	a4;a3:W	D,D;a4:
A D,r0+16(FP)
f
a5:W	D,D;W	G,G;a6:A	D,(F)(H*1);A	G,D;R	a4;a7:A	G,M;a8:C(M)(M*1),G;I	T,G;AD	a7;A	J,H;B	H,56a;A(F)(H*1),J;I	G,$2147483647;A$2147483647,F;Ar	F,G;A	G,44a;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn38025(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a9;B	56a,J;A	D,(H)(J*1);A	44a,D;B	H,F;A$1,G;A	52a,H;R	a6;a9:B	56a,G;A(G)(H*1),J;I	J,$26626304;Y	aa;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),H;B	56a,G;aa:A	48a,J;A$0,(H)(J*1);A$26626304,(H)(G*1);B	H,F;A	52a,H;R	a5

TEXT ·Fn36799(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
C-1(G),F;B	32(D),H;I	F,$1;AM	a1;I	G,$1;S	a0;A	J,G;U(H)(G*1),G;R	ac;a0:I	G,$2;Y	a3;R	af;a1:I	G,$3;Y	a2;I	G,$4;S	af;C	3(J),G;r	H,G;y(G),G;I	G,$-65;AO	a2;W	G,G;R	ag;a2:C	2(J),G;r	H,G;y(G),G;I	G,$-65;AO	a3;W	G,G;R	ag;a3:C	1(J),G;r	H,G;A	J,F;U(H)(F*1),F;C-224(F),J;y(G),G;I	J,$13;AM	a7;I	F,$224;S	a5;V$64,G;U	CL,G;I	G,$224;AF	a4;A$224,G;R	ad;a4:W	G,G;R	ag;a5:I	F,$237;S	ab;I	G,$-97;AO	a6;W	G,G;R	ag;a6:A$237,G;R	ad;a7:I	F,$240;S	a9;V$64,G;U	CL,G;I	G,$208;AC	a8;W	G,G;R	ag;a8:A$240,G;R	ad;a9:I	F,$244;S	ab;I	G,$-113;AO	aa;W	G,G;R	ag;aa:A$244,G;R	ad;ab:I	G,$-65;AM	ae;A	F,G;ac:y	CL,F;I	F,$-62;AN	ad;W	G,G;R	ag;ad:U	CL,G;I	G,$245;Av	CL;U	CL,G;R	ag;ae:W	G,G;R	ag;af:W	G,G;ag:A	G,D
A D,r0+16(FP)
f

TEXT ·Fn36923(SB),$0-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AK	AL,(D);K	H,H;Y	a1;B	32(D),D;A	H,F;k$3,H;I	F,$4;AF	a0;W	N,N;R	a6;a0:W	F,F;R	a2;a1:
f
a2:V	F,M;V	M,J;V	F,G;R	a4;a3:AH	H;s	J;s	G;a4:A	J,F;U(F)(D*1),M;A	G,N;U(N)(D*1),N;W	N,M;z	DIB,(D)(F*1);I	H,$1;S	a3;R	a1;a5:A	T,F;a6:C(M)(J*1),T;C(N)(T*1),L;A	L,L;U(L)(D*1),Q;C(N)(G*1),X;A	X,X;U(X)(D*1),X;W	X,Q;z	R11B,(D)(L*1);C(T)(N*1),L;C	1(L),L;C(N)(G*1),Q;C	1(Q),Q;A	Q,Q;U(Q)(D*1),Q;A	L,L;U(L)(D*1),X;W	Q,X;z	R12B,(D)(L*1);C(T)(N*1),L;C	2(L),L;A	L,L;U(L)(D*1),Q;C(N)(G*1),X;C	2(X),X;A	X,X;U(X)(D*1),X;W	X,Q;z	R11B,(D)(L*1);C(T)(N*1),T;C	3(T),T;C(N)(G*1),L;C	3(L),L;A	L,L;U(L)(D*1),L;A	T,T;U(T)(D*1),Q;W	L,Q;z	R11B,(D)(T*1);V$4,N;A	F,T;k$-4,F;I	F,N;S	a5;K	H,H;Y	a1;A	N,F;R	a2

TEXT ·Fn36963(SB),$96-36
P
B m+0(FP),D
E l0+8(FP),J
B l1+16(FP),G
E l2+24(FP),M
E l3+28(FP),H
A	80(D),G;A	G,60a;V$-64,G;A	G,80(D);B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,$127;Aq	SIB;U	SIB,H
B	l1+16(FP),M
A$4294967295,N;l	M,N;Aq	R8B;U	R8B,N;K	H,N;S	a0;B	·_consts+400(SB),J;A$28,(F)(J*1);A$-1,D;R	a9;a0:A	D,68a;A	60a,H;C-4(H),N;A$0,(F)(N*1);C-12(H),N;B$0,(F)(N*1);C-20(H),N;A	N,76a;B$0,(F)(N*1);K	D,D;S	a1;W	F,F;R	a2;a1:A	D,F;a2:A	F,64a;B	G,D;A	F,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;A	D,72a
B	m+0(FP),G
B	32(G),F;K	D,D;Y	a5;C-4(D),H;A	H,H;U(F)(H*1),H;K$3,H;S	a3;K	D,D;R	a5;a3:A	64a,M;K	M,M;S	a4;K	D,D;R	a5;a4:B	F,80a;A	D,J;B	G,D;W	G,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp26(SB);A	72a,F;K	F,F;A	F,D
B	m+0(FP),G
B	80a,F;a5:S	a6;A$-1,D;R	a9;a6:A	60a,J;C-52(J),H;A	D,(F)(H*1);C-44(J),H;A	D,(F)(H*1);C-40(J),H;A	68a,N;A	N,(F)(H*1);C-60(J),H;A	D,(F)(H*1);C-48(J),H;A	N,(F)(H*1);C-36(J),H;B$0,(F)(H*1);C-56(J),H;A	N,(F)(H*1);C-28(J),H;B$0,(F)(H*1);V$-60,J;B	G,D
A	l0+8(FP),G
A	l3+28(FP),M
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn36957(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	aa;B	32(F),G;K	D,D;Y	a7;B	·_consts+400(SB),H;A$28,(G)(H*1);A$-1,H;R	a8;a7:A	76a,H;A(H)(G*1),H;A	60a,M;C-16(M),N;A(N)(G*1),G
A	l2+24(FP),N
u$10,N
B	l1+16(FP),T
I	H,T;AU	SIB;U	SIB,H;I	G,N;AU	CL;U	CL,G;AQ	G,H;a8:A	H,56a;B	F,D;A	72a,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),G
A	56a,D;a9:A	60a,F;A	F,80(G)
A D,r0+32(FP)
f
aa:W	D,D
A D,r0+32(FP)
f

TEXT ·Fn37143(SB),$64-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;v	H,F;B	32(D),H;I	F,$65536;AN	a0;O Hp28(SB);R	ae;a0:C-32(M),F;A	F,80(D);K	G,G;Y	a8
B	D,m+0(FP)
A	G,l1+12(FP)
K	J,J;Y	a1;C	236(J),F;A(F)(H*1),M;V$4,M;A(H)(M*1),M;I	M,$39;AO	a3;a1:A	G,F;A(H)(F*1),J;K	J,J;Y	a2;B	F,48a;B D,(j);A J,8a;O ·gcasmFwdFn37158(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),H;B	·_consts+72(SB),M;r	H,M;E(M),M;B	64(D),N;B	48a,T;A(H)(T*1),J;l	N,M;w	ad;B	56(D),H;AB$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),H;l	N,H;S	ac;B(F),G;n$-16;O	G;n$16
B	m+0(FP),D
I	40(D),$0;S	a7
A	l1+12(FP),G
a2:A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn15366(SB)
B	m+0(FP),G
I	40(G),$0;S	a7;R	a9;a3:A	F,44a;A	G,M;A(H)(M*1),J;K	J,J;Y	a4;B	M,48a;B D,(j);A J,8a;O ·gcasmFwdFn37158(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),H;B	·_consts+72(SB),M;r	H,M;E(M),M;B	64(D),N;B	48a,T;A(H)(T*1),J;l	N,M;w	ab;B	56(D),H;AB$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),H;l	N,H;S	aa;B(F),G;n$-16;O	G;n$16
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),H;B	48a,G;A$0,(H)(G*1)
A	l1+12(FP),G
A	44a,F;a4:C	12(G),M;A(M)(H*1),J;K	J,J;Y	a5;A	M,40a;B D,(j);A J,8a;O ·gcasmFwdFn15364(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),H;A	40a,G;B$0,(H)(G*1)
A	l1+12(FP),G
A	44a,F;a5:C	64(G),M;A(M)(H*1),J;K	J,J;Y	a6;A	M,40a;B D,(j);A J,8a;O ·gcasmFwdFn15506(SB)
B	m+0(FP),G
I	40(G),$0;S	a7;B	32(G),H;A	40a,D;A$0,(H)(D*1);B	G,D
A	l1+12(FP),G
A	44a,F;a6:C	36(G),J;A$0,(H)(J*1);A(H)(F*1),F;A	F,J;A(J)(H*1),M;A	G,(H)(J*1);V$24,G;A	M,(H)(G*1);C	4(F),G;s(H)(G*1);B	D,G;R	a9;a7:
f
a8:B	D,G;a9:V$32,80(G)
f
aa:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	N,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn37544(SB),$72-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,T;v	N,H;I	H,$65536;AN	a0;O Hp28(SB);R	ag;a0:
B	D,m+0(FP)
B	32(D),H;C-32(T),N;A	N,80(D);C	16(J),N;A(N)(H*1),T;C	8(M),L;A(L)(H*1),Q;I	Q,T;Y	a5;K	T,T;Y	a5
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,52a;A	L,48a;A	J,T;B	T,56a;C	24(J),Q;A	Q,44a;A(H)(Q*1),X;A(T)(H*1),Z;K	X,X;Y	a1;B	64(D),H;E	X,X;l	H,X;w	af;B	56(D),H;AB$4,X;B(X)(H*1),d;B	8(X)(H*1),F;B	Ty5(SB),H;l	d,H;S	ae;B(F),H;A	Z,J;n$-16;O	H;n$16
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),H;R	a4;a1:K	G,G;Y	a2;C	4(G),X;A(X)(H*1),X;K	X,X;S	a3;a2:A	Z,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;R	a4;a3:C	8(G),d;B	64(D),F;E	X,X;A(d)(H*1),H;l	F,X;w	ad;B	56(D),d;AB$4,X;B(X)(d*1),F;B	8(X)(d*1),X;B	Ty5(SB),d;l	F,d;S	ac;B(X),M;A	H,J;A	Z,G;B	X,F;n$-16;O	M;n$16
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),H;a4:
A	l0+8(FP),J
C	16(J),N;A	N,N;B$0,(H)(N*1);B	56a,N;B$0,(H)(N*1);A	44a,N;B$0,(H)(N*1);C	32(J),N;B$0,(H)(N*1);C	40(J),N;B$0,(H)(N*1);C	8(J),N;B$-1,(H)(N*1);A	48a,N;A(H)(N*1),Q
A	l1+12(FP),G
A	l2+16(FP),M
A	52a,N;a5:A	Q,(H)(N*1);A	M,N;B(H)(N*1),N;C	8(J),T;B	N,(H)(T*1);K	Q,Q;S	a6;W	G,G;R	a9;a6:B	64(D),H;E	Q,N;l	H,N;w	ab;B	56(D),H;AB$4,N;B(N)(H*1),T;B	8(N)(H*1),F;B	Ty4(SB),H;l	T,H;S	aa;B(F),H;n$-16;O	H;n$16
B	m+0(FP),H
I	40(H),$0;Y	a8;a7:W	D,D
A D,r0+24(FP)
f
a8:A	D,G;B	H,D;a9:V$32,80(D);A	G,D
A D,r0+24(FP)
f
aa:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	F,D;B	d,J;B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	d,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);af:O	Tbnd(SB);ag:R	ag

TEXT ·Fn3841(SB),$96-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	4(J),T;C	56(G),L;A(L)(F*1),L;A(T)(F*1),T;A	T,76a;I	L,$10;Y	a8
A	J,l0+8(FP)
I	L,$12;S	a7
A	M,l2+16(FP)
C	12(G),L;A(L)(F*1),L;I	L,$43;S	a0;A$3,G;R	a6;a0:C-44(L),Q;I	Q,$17;w	a7;I	L,$62;S	a1;A$2,G;R	a6;a1:I	L,$124;Y	a2;I	L,$126;S	a7;A$4,G;R	a6;a2:A	J,G;B	G,80a;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn3911(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	aa;B	32(G),F;K	D,D;S	a3;B	80a,G;A(G)(F*1),G;V$52,G;A(G)(F*1),G
A	l0+8(FP),J
C	160(J),H;z$0,(F)(H*1);V$164,J;A	G,(F)(J*1);R	a9;a3:C	56(D),T;A(T)(F*1),T;I	T,$12;Y	a4;B	G,D
A	l0+8(FP),J
A	l2+16(FP),M
R	a7;a4:C	12(D),T;A(T)(F*1),F;I	F,$124;Y	a5;B	G,D
A	l0+8(FP),J
A	l2+16(FP),M
R	a7;a5:B	G,D
A	l0+8(FP),J
B D,(j);A J,8a;O ·gcasmFwdFn3865(SB)
B	m+0(FP),D
I	40(D),$0;S	aa;B	32(D),F
A	l0+8(FP),J
A	76a,T;A$5,G;a6:C	12(T),H;A	G,(F)(H*1);B D,(j);A J,8a;O ·gcasmFwdFn3865(SB)
B	m+0(FP),D
I	40(D),$0;S	aa
A	l0+8(FP),J
A	l2+16(FP),M
a7:A$2710,G;A	M,H;W	N,N;A$2711,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn3808(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	aa;K	D,D;S	a9;B	32(F),G
A	l0+8(FP),F
C	160(F),J;z$0,(G)(J*1);V$164,F;A$2,(G)(F*1);R	a9;a8:B D,(j);A J,8a;O ·gcasmFwdFn3865(SB)
B	m+0(FP),G
I	40(G),$0;S	aa;B	32(G),G;A	76a,F;V$12,F;A$0,(G)(F*1);a9:A$1,D
A D,r0+24(FP)
f
aa:W	D,D
A D,r0+24(FP)
f

TEXT ·Fn4635(SB),$72-20
P
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),M;A	H,N;v	M,H;I	H,$65536;AN	a0;O Hp28(SB);R	ai;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);C	28(J),M;A(M)(H*1),N;A$0,(H)(M*1);K	N,N;S	a1;W	N,N;R	a4;a1:
A	J,l0+8(FP)
C	56(J),M;A(M)(H*1),M;I	N,$1;Y	a2;A	N,52a;A	M,40a;W	G,G;W	F,F;R	ac;a2:W	G,G;W	F,F;a3:V	G,M;A	M,M;C	24(J),N;C	16(J),T;r	H,T;E(T),T;B	64(D),L;U(H)(M*1),M;A(H)(N*1),G;l	L,T;w	aa;B	56(D),H;AB$4,T;B(T)(H*1),N;B	8(T)(H*1),H;B	Ty3(SB),T;l	N,T;S	a9;A	F,28a;B(H),N;A	M,J;B	H,F;O	N
B	m+0(FP),H
I	40(H),$0;S	a6;B	32(H),M;K	D,D;A	28a,N;t	D,N;B	H,D
A	l0+8(FP),J
B	M,H;a4:C	20(J),M;A(M)(H*1),M;K	M,M;Y	a5;C	24(J),T;B	64(D),L;E	M,M;A(H)(T*1),J;l	L,M;w	a8;B	56(D),H;AB$4,M;B(M)(H*1),T;B	8(M)(H*1),F;B	Ty6(SB),H;l	T,H;S	a7;A	N,44a;B(F),G;O	G
B	m+0(FP),G
I	40(G),$0;S	a6;B	G,D;A	44a,N;a5:V$32,80(D);A	N,D
A D,r0+16(FP)
f
a6:W	D,D
A D,r0+16(FP)
f
a7:B	T,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	N,D;B	T,J;B	Ty1(SB),G;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	H,D
A	l0+8(FP),J
A	T,N;A	M,G;B	L,H;A	X,F;A	40a,M;ac:C(G)(M*1),T;A	T,T;C	24(J),L;C	16(J),Q;AY(H)(Q*1),X;E(X),X;B	64(D),Z;U(H)(T*1),T;A(H)(L*1),H;l	Z,X;w	ah;B	56(D),Z;AB$4,X;B(X)(Z*1),d;B	8(X)(Z*1),X;B	Ty3(SB),Z;l	d,Z;S	ag;A	G,48a;A	L,60a;A	Q,56a;A	F,36a;B(X),M;A	T,J;A	H,G;B	X,F;O	M
B	m+0(FP),H
I	40(H),$0;S	a6;B	32(H),M;A	40a,N;A	48a,T;C(T)(N*1),L;C	1(L),L;A	L,L;A	56a,Q;r	M,Q;E(Q),Q;B	64(H),X;U(L)(M*1),J;A	60a,L;A(L)(M*1),G;l	X,Q;w	af;B	56(H),M;AB$4,Q;B(Q)(M*1),L;B	8(Q)(M*1),F;B	Ty3(SB),M;l	L,M;S	ae;A	D,32a;B(F),M;B	H,D;O	M
B	m+0(FP),H
I	40(H),$0;S	a6;A	48a,M;V$2,M;A	52a,N;A	N,T;k$-2,N;B	32(H),L;A	32a,Q;K	Q,Q;A	36a,X;t	Q,X;K	D,D;t	D,X;I	N,M;S	ab;AE$0,T;AF	ad;B	H,D
A	l0+8(FP),J
B	L,H;A	X,N;R	a4;ad:B	H,D
A	l0+8(FP),J
B	L,H;A	M,G;A	X,F;A	40a,M;R	a3;ae:B	L,D;B	M,J;B	Ty1(SB),G;O	Tsig(SB);af:O	Tbnd(SB);ag:B	d,D;B	Z,J;B	Ty1(SB),G;O	Tsig(SB);ah:O	Tbnd(SB);ai:R	ai

TEXT ·Fn4695(SB),$0-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	J,J;A(J)(F*1),N;A	G,G;A(G)(F*1),T;A	T,L;k$-4,T;C(T)(N*1),Q;K	H,H;AU	R12B;U	R12B,X;K	T,T;Y	a1;K	H,H;Y	a0;C(M)(H*4),H;A	N,D;A	M,T;R	a5;a0:A	N,D;A	M,H;R	a2;a1:A	N,D;A	M,H;a2:I	N,Q;S	a4;K$3,L;AU	R8B;U	R8B,N;K	X,N;S	a3;A	Q,N;R	a4;a3:A	M,T;A$-1,(F)(T*1);C(L)(D*1),N;V$4,M;a4:A	N,(F)(J*1);C(L)(D*1),J;v	N,J;A	J,(F)(G*1);v	H,M;Af$2,M;A	M,D
A D,r0+32(FP)
f
a5:A	N,X;A(F)(X*1),X;A	M,Z;V$4,M;V$4,N;A	X,d;ROLL$16,X;W	d,X;k$-16711936,X;u$8,X;ROLL$24,d;W	d,X;A	X,(F)(Z*1);I	H,M;SETHI	R12B;U	R12B,X;I	N,Q;AC	a6;I	H,M;AD	a5;A	T,H;R	a2;a6:A	T,H;R	a2

TEXT ·Fn4926(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);B	·_consts+312(SB),N;U(N)(F*1),N;C-1(M),T;A	T,68a;z	R8B,(F)(T*1);C	16(J),N;C	28(J),T;A(T)(F*1),J;A	H,T;C-1(M),L;A(N)(F*1),N;A	N,64a;A	L,(F)(T*1);B	·_consts+320(SB),N;U(N)(F*1),F;z	DL,59a;A$9136266,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a1;I	D,$-1;Y	a0;B	32(F),D;A	68a,G;U(D)(G*1),G;A	64a,J;C-8(J),H;A	H,H;U	59a,M;z	DIB,(D)(H*1);C-16(J),H;A	H,H;B	G,(D)(H*1);C-4(J),G;A	G,G;A$0,(D)(G*1);C-7(J),G;A	G,G;z$0,(D)(G*1);C-24664(J),G;A	G,G;B$0,(D)(G*1);C-24688(J),G;A	G,G;B$0,(D)(G*1);C-16408(J),G;A	G,G;A$0,(D)(G*1);C-16416(J),G;A	G,G;B$0,(D)(G*1);C-24640(J),G;A	G,G;B$0,(D)(G*1);C-24648(J),G;A	G,G;A$0,(D)(G*1);C-16440(J),G;C-16432(J),H;B$0,(D)(H*1);A	G,G;B$0,(D)(G*1);C-16404(J),G;A	G,G;A$0,(D)(G*1);a0:A	60a,D;A	D,80(F)
f
a1:
f

TEXT ·Fn5290(SB),$96-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,64a;C-16(M),H;A	H,80(D);C	28(J),N;A(F)(N*1),N;I	N,$1;S	a4;C	56(J),N;U(F)(N*1),N;V$48,J;I	N,$4;S	a0;A	J,N;B(N)(F*1),N;C-8(M),T;B	N,(F)(T*1);R	a1;a0:
A	G,l1+12(FP)
A	H,72a;A	J,68a;C-8(M),G;A$1,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),J
I	40(J),$0;S	a7;K	D,D;Y	a3;B	32(J),F;A	64a,H;C-8(H),T;B(T)(F*1),N;B	J,D
A	l1+12(FP),G
A	72a,H;A	64a,M;a1:B$4294967296,T;l	N,T;AF	a2;A	H,N;A$-1,(F)(N*1);A$1,J;A$8446915,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a6;a2:B	120(D),F;B	128(D),H;B	24(F),F;C	8(G),M;A	M,76a;A	G,M;B	M,80a;I	N,$2147483647;A$2147483647,M;Ar	M,N;B	D,J;A	N,G;B	H,D;n$-32;O	F;n$32
B	m+0(FP),F
B	32(F),H;A	76a,M;A$4,(H)(M*1);K	D,D;A$0,M;AV	D,M;A	M,M;B	80a,N;B	M,(H)(N*1);R	a6;a3:B	J,D;A$9,G;A$1,F;A	68a,J;R	a5;a4:A$1,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A$1,G;W	F,F;W	J,J;a5:W	M,M;A	M,H;A	J,N;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;a6:A	64a,D;A	D,80(F)
f
a7:
f

TEXT ·Fn5380(SB),$64-36
P
B m+0(FP),D
E l0+8(FP),J
B l1+16(FP),G
E l2+24(FP),M
E l3+28(FP),H
AK	AL,(D);l	G,$1023;w	a0;A$8539722,G;R	ae;a0:B	G,F;k$15,G;A	J,N;k$15,J;k$-16,N;k$1008,F;K	G,G;t	F,N;t	G,J;K	N,N;Y	a3;I	J,$8;Y	a1;K$896,N;S	ad;a1:AE$9,N;AC	a3
A	M,l2+24(FP)
A	H,l3+28(FP)
A	J,52a;W	J,J;A$8192,G;A$9044397,M;A	J,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;S	af;B	32(D),F;r	·_consts+160(SB),F;I(F),$0;Y	a2;W	D,D;R	ah;a2:A	52a,J
A	l3+28(FP),H
A	l2+24(FP),M
a3:C-1(J),F;I	F,$7;AM	a6;I	J,$1;S	a5;K	H,H;S	a4;A$1,D;R	ah;a4:A$9555268,G;R	ae;a5:K	F,F;AM	ab;R	ac;a6:I	J,$9;S	a8;K	H,H;S	a7;A$1,D;R	ah;a7:A$9555329,G;R	ae;a8:I	J,$10;S	aa;K	H,H;Y	a9;A$1,D;R	ah;a9:A$9555205,G;R	ae;aa:C-11(J),F;I	F,$1;AD	ac;ab:A$1,D;R	ah;ac:A$8539722,G;R	ae;ad:A$9208433,G;ae:A	M,J;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Y	ag;af:W	D,D
A D,r0+32(FP)
f
ag:W	D,D;ah:
A D,r0+32(FP)
f

TEXT ·Fn5408(SB),$128-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,88a;C-16(F),H;B	32(D),N;A	H,80(D);K	M,M;S	a3;A	G,T;A(T)(N*1),L;C-32(L),Q;A	Q,Q;A(N)(Q*1),X;K	X,X;S	a0;C	4(J),F;A(F)(N*1),F;A	H,T;V$20,F;A	F,(N)(T*1);W	J,J;A$9022203,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	a5;W	D,D;R	a4;a0:B	T,112a;A	L,96a;B	Q,104a;A$1,J;A$104,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11470(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a5;A	D,100a;A	D,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn13459(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;B	32(D),F;B	112a,L;A(F)(L*1),Q;s(F)(Q*1);A	100a,G;C	64(G),Q;A$23279584,(F)(Q*1);C	56(G),Q;A$776,(F)(Q*1);A(L)(F*1),L;C	48(G),Q;A	L,(F)(Q*1);A	96a,J;V$-96,J;A	J,92a;V$88,G;W	M,M;A	M,H;W	N,N;A	H,T;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;B N,24a;A T,32a;O ·gcasmFwdFn5382(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;S	a5;K	D,D;Y	a1;A	100a,D;R	a4;a1:A	96a,J;V$-88,J;B	F,D;A$9432357,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn37990(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a2;B	104a,M;A(M)(H*1),J;B	F,D;A	92a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn5343(SB)
B	m+0(FP),F
I	40(F),$0;S	a5;B	32(F),H;a2:A	100a,D;C	96(D),G;A$0,(H)(G*1);C	80(D),G;B$-1,(H)(G*1);R	a4;a3:W	J,J;A$8989971,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	a5;W	D,D;a4:A	88a,G;A	G,80(F)
A D,r0+24(FP)
f
a5:W	D,D
A D,r0+24(FP)
f

TEXT ·Fn5488(SB),$104-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(G),H;U(H)(F*1),H;I	H,$6;Y	a1
A	G,l1+12(FP)
A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn13648(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a5;K	D,D;S	a0;W	M,M;R	a7;a0:B	32(G),F;B	G,D
A	l1+12(FP),G
a1:A	G,G;B	G,80a;A(F)(G*1),G;V$16,G;A(F)(G*1),J;A	J,64a;V$30,J;k$-8,J;B D,(j);A J,8a;O ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a5;A	D,68a;B	32(G),F;C	8(D),H;B$0,(F)(H*1);A	D,H;B	H,72a;B$94489280513,N;B	N,(F)(H*1);C	20(D),J;A	64a,M;I	M,$-1;Y	a2;B	F,88a;A	J,60a;s	M;B	80a,H;A(H)(F*1),F;V$20,F;B	G,D;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	68a,D
B	m+0(FP),G
B	88a,F;A	60a,J;B	72a,H;A	64a,M;a2:C	16(D),N;A	M,(F)(N*1);K	M,M;S	a3;W	M,M;R	a4;a3:C(D)(M*1),T;C	19(T),T;A	T,T;U(T)(F*1),T;C(D)(M*1),L;C	20(L),L;I	T,$10;Y	a4;A	L,T;z$10,(F)(T*1);C(D)(M*1),T;C	21(T),T;A	T,T;z$0,(F)(T*1);A(N)(F*1),T;s	T;A	T,(F)(N*1);A	T,M;a4:
A	l0+8(FP),H
A	H,H;A(H)(F*1),F;B	G,D;A	J,G;A	F,J;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn36659(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a5;B	32(F),G;A	68a,J;C	4(J),H;U(H)(G*1),H;I	D,$1;AT	DIB;U	DIB,M;AE$6,H;AF	a7;B	72a,H;A(H)(G*1),N;C-1(N),T;A	T,(G)(H*1);I	N,$1;S	a7;A	M,56a;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:W	D,D
A D,r0+16(FP)
f
a6:A	56a,M;a7:A	M,D
A D,r0+16(FP)
f

TEXT ·Fn5631(SB),$72-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),T;A(T)(F*1),T;I	T,$1;S	a1;B	·_consts+328(SB),T;C	56(J),L;U(L)(F*1),L;C	48(J),N;A(T)(F*1),T;I	L,$8;S	a3;A	N,L;A(L)(F*1),L;K	T,T;Y	a5;C	16(L),Q;A(Q)(F*1),Q;I	Q,T;Y	a5;C	16(T),X;U(X)(F*1),X;AE$0,X;AC	a8;C	312(Q),X;A(X)(F*1),X;K	X,X;Y	a0;V$328,Q;A(Q)(F*1),Q;AH	X;R	ab;a0:W	X,X;R	a9;a1:A$1,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	a2;A$1,J;W	G,G;A	G,M;A	G,H;A	G,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	a2
f
a2:
f
a3:K	T,T;S	a4;A$9,J;A$1,G;W	M,M;A$18,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	a2
f
a4:V$4,T;A(T)(F*1),M;V$20,M;A$3,J;A$1,G;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	a2
f
a5:C-12(L),H;A	H,H;A(H)(F*1),J;K	J,J;Y	a7
A	G,l1+12(FP)
B D,(j);A J,8a;O ·gcasmFwdFn36671(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a2;B	32(G),G;K	D,D;S	a6
A	l1+12(FP),D
V$8,D;A$2,(G)(D*1)
f
a6:
A	l1+12(FP),F
C	8(F),J;A$4,(G)(J*1);A	F,F;A	D,D;B	D,(G)(F*1)
f
a7:W	J,J;A$9048848,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	a2
f
a8:V$8,Q;A(Q)(F*1),Q;I	Q,T;AT	R12B;U	R12B,X;Y	a9;K	Q,Q;S	a8;a9:K	X,X;Y	a3;R	a5;aa:V$4,Q;AH	X;ab:A	Q,Z;A(Z)(F*1),Z;I	Z,T;AT	R13B;U	R13B,Z;Y	ac;K	X,X;S	aa;A	Z,X;R	a9;ac:A	Z,X;R	a9

TEXT ·Fn5759(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-16(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),J;A	H,N;C-8(M),T;A	T,(F)(N*1);A$8805266,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a5;I	D,$-1;S	a0;A	76a,L;R	a7;a0:B	32(F),N
A	l0+8(FP),T
V$16,T;A(T)(N*1),T;C	20(T),L;A(N)(L*1),L;A(L)(N*1),L;v	L,T;A	T,T;A(T)(N*1),T;K	T,T;Y	a4;A	76a,L;C-8(L),Q;B(N)(Q*1),Q;DECQ	Q;l	Q,$2;AD	a3;I	Q,$1;S	a1;C	268(T),D;g(N)(D*1),D
A	l1+12(FP),G
V$8,G;K$64,D;A$2,D;A$3,J;t	J,D;A	D,(N)(G*1);R	a7;a1:I	Q,$2;S	a2;C	268(T),D;g(N)(D*1),D
A	l1+12(FP),G
V$8,G;K$32,D;A$2,D;A$3,J;t	J,D;A	D,(N)(G*1);R	a7;a2:C	268(T),D;g(N)(D*1),D
A	l1+12(FP),G
V$8,G;K$96,D;A$3,D;A$2,J;t	J,D;A	D,(N)(G*1);R	a7;a3:B	·_consts+344(SB),T;A(T)(N*1),J;B	F,D;W	G,G;A$9069198,M;W	H,H;B D,(j);A J,8a;B G,16a;A M,24a;A H,28a;O ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a5;A	76a,L;R	a7;a4:B	·_consts+336(SB),T;A(T)(N*1),J;B	F,D;W	G,G;A$8520894,M;W	H,H;B D,(j);A J,8a;B G,16a;A M,24a;A H,28a;O ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
f
a6:A	76a,L;a7:A	L,80(F)
f

TEXT ·Fn5812(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),T;A(T)(F*1),T;I	T,$2;AC	a7;K	T,T;S	a0;W	N,N;R	a1;a0:C	56(J),T;U(T)(F*1),T;C	48(J),L;I	T,$7;S	a6;A	L,N;A(N)(F*1),N;a1:C	16(J),T;A(T)(F*1),T;C	20(T),L;A(F)(L*1),L;A(L)(F*1),L;v	L,T;A	T,T;A(T)(F*1),J;K	J,J;Y	a5;C	32(J),T;U(T)(F*1),T;K	T,T;Y	a2;A$1,F;R	a3;a2:C	40(J),T;A(F)(T*1),F;K	F,F;AU	DL;U	DL,F;a3:K	F,F;Y	a4;V$24,J;A	N,M;A$9142785,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn5835(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a9;a4:
f
a5:B	·_consts+336(SB),N;A(N)(F*1),J;W	G,G;A$8521345,M;W	H,H;B D,(j);A J,8a;B G,16a;A M,24a;A H,28a;O ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a9
f
a6:A$9,G;A$1,F;A$6,J;R	a8;a7:W	J,J;A$1,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;A$1,G;W	F,F;W	J,J;W	L,L;a8:W	M,M;A	J,H;A	L,N;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	a9
f
a9:
f

TEXT ·Fn5821(SB),$96-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),T
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),N;A	N,80(D);B	·_consts+352(SB),N;B	·_consts+360(SB),L;A	J,Q;A(Q)(F*1),X;V$16,X;U(F)(N*1),N;U(F)(L*1),L;A(F)(X*1),X;K	G,G;S	a0;W	H,H;R	a7;a0:
A	G,l1+12(FP)
A	T,l5+28(FP)
B	Q,80a;A	X,76a;A	L,72a;A	N,68a;C	16(G),Z;A	Z,64a;A(Z)(F*1),F;I	F,$4;S	a1;C	20(G),J;A$4,G;A$8879606,M;A	G,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn13678(SB);E 24a,D
B	m+0(FP),F
B	32(F),N;K	D,D;Y	a6;A	64a,T;A(T)(N*1),N;B	F,D
A	l1+12(FP),G
A	60a,M
A	l5+28(FP),T
A	72a,L;B	80a,Q;A	76a,X;A	64a,Z;A	N,F;A	68a,N;a1:I	F,$3;S	a2;C	20(G),J;A$3,G;A$8578816,M;A	G,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn13678(SB);E 24a,D
B	m+0(FP),F
B	32(F),N;K	D,D;Y	a5;A	64a,T;A(T)(N*1),N;B	F,D
A	l1+12(FP),G
A	60a,M
A	l5+28(FP),T
A	72a,L;B	80a,Q;A	76a,X;A	N,F;A	68a,N;a2:I	F,$2;S	a3;C	20(G),J;A$2,G;A$8746113,M;A	G,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn13678(SB);E 24a,D;K	D,D;Y	a4
B	m+0(FP),D
A	l1+12(FP),G
a3:C	20(G),J;B D,(j);A J,8a;O ·gcasmFwdFn37968(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;AU	SIB;U	SIB,H;B	G,D;A	60a,M;A	68a,N
A	l5+28(FP),T
A	72a,L;B	80a,Q;A	76a,X;R	a7;a4:
B	m+0(FP),D
B	32(D),F;A	60a,M;A	68a,N
A	l5+28(FP),T
A	72a,L;B	80a,Q;A	76a,X;A$1,H;R	a7;a5:B	F,D;A	60a,M
A	l5+28(FP),T
A	72a,L;B	80a,Q;A	76a,X;B	N,F;A$1,H;A	68a,N;R	a7;a6:B	F,D;A	60a,M
A	l5+28(FP),T
A	72a,L;B	80a,Q;A	76a,X;B	N,F;A$1,H;A	68a,N;a7:C-1(M),Z;z	SIB,(F)(Z*1);I	T,$1;S	a9;A(F)(Q*1),N;V$16,N;A(F)(N*1),N;I	N,$13;Y	a8;B	·_consts+360(SB),G;z	SIB,(F)(G*1);R	ab;a8:B	·_consts+352(SB),N;z	SIB,(F)(N*1);R	ac;a9:I	X,$13;AI	N,L;Am	L;AQ	H,L;AE$0,L;AF	aa;A$-1,G;R	af;aa:A(F)(Q*1),N;V$16,N;A(F)(N*1),N;I	N,$13;Y	ac;ab:B	·_consts+392(SB),G;z	SIB,(F)(G*1);W	G,G;R	af;ac:B	·_consts+368(SB),N;z	SIB,(F)(N*1);B	·_consts+376(SB),H;U(H)(F*1),H;I	H,$1;Y	ad;W	G,G;R	af;ad:B	·_consts+384(SB),H;U(H)(F*1),F;AE$3,F;AC	ae;W	G,G;R	af;ae:AH	M;A$27992512,J;A$4411,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13319(SB)
B	m+0(FP),F
I	40(F),$0;S	ag;B	F,D;A	60a,M;W	G,G;af:A	M,80(D);A	G,D
A D,r0+32(FP)
f
ag:W	D,D
A D,r0+32(FP)
f

TEXT ·Fn5925(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,64a;C-16(N),T;A	T,80(D);C	28(J),T;A(F)(T*1),T;I	T,$1;S	a5
A	G,l1+12(FP)
C	56(J),T;U(F)(T*1),T;V$48,J;I	T,$4;S	a0;A	J,T;B(T)(F*1),T;C-8(N),L;B	T,(F)(L*1);R	a1;a0:A	J,68a;C-8(N),G;A$1,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),J
I	40(J),$0;S	a8;K	D,D;Y	a4;B	32(J),F;A	64a,N;C-8(N),L;B(L)(F*1),T;B	J,D;a1:B	128(D),F;B	120(D),N;B	376(N),N;B	D,J;A$2,G;B	T,M;W	H,H;B	F,D;n$-32;O	N;n$32
B	m+0(FP),F
B	32(F),N;K	D,D;AN	a2;B	·_consts+400(SB),G;Aw	D;A	D,(N)(G*1);A$-1,D;a2:K	D,D;AN	a3
A	l1+12(FP),D
V$8,D;A$2,(N)(D*1);B	·_consts+400(SB),D;A(N)(D*1),D;B	·_consts+408(SB),G;A	D,(N)(G*1);R	a7;a3:
A	l1+12(FP),G
C	8(G),J;A$4,(N)(J*1);A	G,G;A	D,D;B	D,(N)(G*1);R	a7;a4:B	J,D;A$9,G;A$1,F;A	68a,J;R	a6;a5:A$1,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;A$1,G;W	F,F;W	J,J;a6:W	M,M;A	M,H;A	J,N;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	a8;a7:A	64a,D;A	D,80(F)
f
a8:
f

TEXT ·Fn6527(SB),$120-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	8(G),N;U(N)(F*1),N;I	N,$6;S	a0;A	G,N;A(N)(F*1),N;W	G,G;R	a1;a0:
A	M,l2+16(FP)
A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn13655(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	D,N;A	N,G
B	m+0(FP),D
a1:A	G,80a;C	16(N),T;C	136(M),L;A(L)(F*1),Q;A	Q,68a;V$20,N;A(T)(F*1),T;K	Q,Q;Y	a4;A	N,92a;A	T,76a;A	L,100a;C	16(Q),H;A(H)(F*1),F;A	F,88a;C(F)(T*1),J;C	1(J),J;A$1,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11470(SB);E 16a,D;A	76a,M;A	88a,F;V	M,F
B	m+0(FP),H
I	40(H),$0;S	a6;A	F,64a;A	D,72a;B	32(H),N;B	N,104a;A	100a,T;A(T)(N*1),G;C	16(G),T;A(T)(N*1),T;K	T,T;Y	a2;A	T,60a;V$20,G;A	D,J;A	T,M;B	H,D;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	72a,D;A	64a,F
B	m+0(FP),H
A	76a,M;B	104a,N;A	60a,T;a2:K	M,M;S	a3;B	H,D;A	80a,G
A	l0+8(FP),J
A	l3+20(FP),H
A	68a,Q;B	N,F;A	64a,T;A	72a,N;R	a4;a3:C(T)(D*1),J;B	H,D;A	92a,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB)
B	m+0(FP),D
A	80a,G
A	l0+8(FP),J
A	l3+20(FP),H
A	68a,Q;B	104a,F;A	64a,T;A	72a,N;a4:K	H,H;Y	a7;K	T,T;AM	a5;W	M,M;R	ad;a5:W	M,M;R	ac;a6:
f
a7:A	N,84a;A	N,G;A	T,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn6484(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A	68a,G;K	G,G;S	a8;B	32(D),G;R	a9;a8:A	84a,J;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),G;a9:A	80a,J;K	J,J;Y	aa;C	4(J),F;U(G)(F*1),F;AE$6,F;AF	aa;A	J,F;A(G)(F*1),H;C-1(H),M;A	M,(G)(F*1);I	H,$1;S	aa;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;S	a6;aa:
f
ab:A	L,M;ac:C(M)(N*1),L;A	L,L;U(F)(L*1),L;I	L,$123;Y	ad;C	1(M),L;I	T,L;S	ab;K	T,T;R	ae;ad:I	M,T;S	ah;K	T,T;ae:AO	ag;I	T,$1;Y	af;A	T,M;k$2147483646,T;A	N,L;W	X,X;R	b4;af:A	N,M;W	L,L;R	b2;ag:W	M,M;R	at;ah:C	1(M),L;I	T,L;AM	ai;K	T,T;R	aq;ai:W	L,L;R	ak;aj:A	X,M;ak:C(M)(N*1),X;C(X)(L*1),Z;C	1(Z),Z;A	Z,Z;U(F)(Z*1),Z;I	Z,$125;Y	al;s	L;A	M,X;Am	M;C(T)(M*1),Z;I	L,Z;S	aj;K	T,T;R	aq;al:Am	M;C(T)(M*1),Z;I	L,Z;S	am;K	T,T;R	aq;am:K	L,L;Y	ap;K	L,L;AO	ao;I	L,$1;Y	an;A	L,Z;k$2147483646,L;W	M,M;R	b0;an:W	M,M;R	ay;ao:W	M,M;R	at;ap:K	T,T;aq:AO	as;I	T,$1;Y	ar;A	T,M;k$2147483646,T;A	N,L;W	X,X;R	aw;ar:A	N,M;W	L,L;R	au;as:W	M,M;at:k$16383,M;A	H,H;AG	M,(F)(H*1);R	a7;au:A	N,X;U(F)(X*1),X;A	L,Z;k$65280,L;u$8,L;W	L,X;B	·_consts+416(SB),L;C(L)(X*2),L;A	L,L;g(F)(L*1),L;AA$8,Z;W	L,Z;A	M,N;A	Z,M;R	at;av:V$-2,T;A	Q,X;A	68a,Q;aw:A	X,52a;C	1(N),Z;A	Z,Z;U(F)(Z*1),Z;A	N,d;U(F)(d*1),d;k$65280,X;u$8,X;W	d,X;B	·_consts+416(SB),d;C(d)(X*2),X;A	X,X;g(F)(X*1),X;A	52a,Q;AA$8,Q;W	X,Q;k$65280,Q;u$8,Q;W	Q,Z;C(d)(Z*2),Q;A	Q,Q;g(F)(Q*1),Q;AA$8,X;W	X,Q;V$2,N;I	T,$2;S	av;AE$0,M;AF	ax;A	L,N;A	M,T;A	Q,M;A	68a,Q;R	at;ax:A	M,T;A	L,M;A	Q,L;A	68a,Q;R	au;ay:C	1(X),L;U(F)(L*1),L;A	M,X;k$65280,X;u$8,X;W	X,L;B	·_consts+416(SB),X;C(X)(L*2),L;A	L,L;g(F)(L*1),L;AA$8,M;W	L,M;R	at;az:V$-2,L;A	80a,G;A	Q,M;A	68a,Q;b0:A	M,96a;C	1(X),d;A	d,d;U(F)(d*1),d;k$65280,M;u$8,M;W	M,d;B	·_consts+416(SB),M;C(M)(d*2),d;A	d,d;g(F)(d*1),d;V$2,X;A	X,G;U(F)(G*1),G;A	96a,Q;AA$8,Q;W	d,Q;k$65280,Q;u$8,Q;W	Q,G;C(M)(G*2),Q;A	Q,Q;g(F)(Q*1),Q;AA$8,d;W	d,Q;I	L,$2;S	az;AE$0,Z;AF	b1;A	80a,G;A	Q,M;A	68a,Q;R	at;b1:A	80a,G;A	Q,M;A	68a,Q;R	ay;b2:A	N,X;U(F)(X*1),X;A	L,Z;k$65280,L;u$8,L;W	L,X;B	·_consts+416(SB),L;C(L)(X*2),L;A	L,L;g(F)(L*1),L;AA$8,Z;W	L,Z;A	M,N;A	Z,M;R	at;b3:V$-2,T;A	Q,X;A	68a,Q;b4:A	X,56a;C	1(N),Z;A	Z,Z;U(F)(Z*1),Z;A	N,d;U(F)(d*1),d;k$65280,X;u$8,X;W	X,d;B	·_consts+416(SB),X;C(X)(d*2),d;A	d,d;g(F)(d*1),d;A	56a,Q;AA$8,Q;W	d,Q;k$65280,Q;u$8,Q;W	Q,Z;C(X)(Z*2),Q;A	Q,Q;g(F)(Q*1),Q;AA$8,d;W	d,Q;V$2,N;I	T,$2;S	b3;AE$0,M;AF	b5;A	L,N;A	M,T;A	Q,M;A	68a,Q;R	at;b5:A	M,T;A	L,M;A	Q,L;A	68a,Q;R	b2

TEXT ·Fn6611(SB),$96-24
P
B m+0(FP),D
E l0+8(FP),J
B l1+16(FP),G
B	32(D),F;A	80(D),H;A	H,56a;C-48(H),N;A	N,80(D);C	8(J),T;A	T,76a;U(F)(T*1),L;I	L,$6;S	a1;A	J,L;A(F)(L*1),L;C	4(L),Q;A(Q)(F*1),Q;AE$6,Q;AF	a1;A	L,X;A(X)(F*1),Z;C-1(Z),d;A	d,(F)(X*1);I	Z,$1;S	a1
B	G,l1+16(FP)
A	N,68a;AE$7,Q;AC	a0;A	L,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F
B	l1+16(FP),G
A	l0+8(FP),J
A	56a,H;A	68a,N;A	76a,T;R	a1;a0:A	L,J;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;S	a3;B	32(D),F
B	l1+16(FP),G
A	l0+8(FP),J
A	56a,H;A	68a,N;A	76a,T;a1:Aa	G,G;AW	a2;A	J,J;B	G,(F)(J*1);A$4,G;R	a6;a2:A	N,T;B	G,(F)(T*1);C-32(H),J;A	J,72a;A$21,G;A$8442292,M;A	N,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11088(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;A	D,64a;C	28(D),J;k$-8,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
f
a4:B	32(G),F;C	16(D),H;A	64a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a5;A	D,60a;B	F,80a;C	20(D),J;B	G,D;A	72a,G;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	60a,D
B	m+0(FP),G
B	80a,F;A	64a,M;a5:
A	l0+8(FP),J
A	J,J;A	D,(F)(J*1);C(D)(M*1),D;C	20(D),D;A	D,D;z$0,(F)(D*1);B	G,D;A	56a,H;A	76a,T;A$262,G;a6:A	G,(F)(T*1);A	H,80(D)
f

TEXT ·Fn6638(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,56a;C-16(H),N;A	N,80(D);C	28(J),T;A(T)(F*1),T;C	24(J),L;U(L)(F*1),L;B	·_consts+424(SB),Q;A(Q)(F*1),Q;C-12(H),X;A	Q,(F)(X*1);A	N,Q;C-4(H),X;A	X,(F)(Q*1);C	16(J),F;I	L,$8;A$0,G;AI	F,G;A	T,J;A$9242667,M;A	N,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),G;I	D,$-1;S	a0;A	56a,J;R	a1;a0:A	56a,J;C-4(J),H;A(H)(G*1),H;C	8(H),M;U(M)(G*1),M;I	M,$8;S	a1;A	H,H;A(H)(G*1),H;V$-8,H;A	H,H;A(H)(G*1),H;K	H,H;S	a2;a1:
A	l1+12(FP),D
V$8,D;A$2,(G)(D*1);R	a6;a2:A	H,68a;B	F,D;B D,(j);O ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	a7;B	32(G),F
A	l1+12(FP),J
C	8(J),H;A$775,(F)(H*1);A	J,H;A	D,(F)(H*1);A	68a,H;A	H,N;A(N)(F*1),T;K	T,T;AM	a3;B	G,F;A	56a,J;R	a6;a3:B	N,72a;W	D,D;W	M,M;R	a5;a4:A	64a,T;V$4,T;B	D,G
A	l1+12(FP),J
A	T,D;A	H,M;A	68a,H;a5:A	D,64a;A	M,60a;V$4,H;A(H)(F*1),H;V	D,H;A	H,H;A(F)(H*1),H;C	16(H),N;A(N)(F*1),M;C	20(H),F;B	G,D;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11572(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;A	60a,H;s	H;B	72a,N;A(N)(F*1),T;I	T,H;AM	a4;B	D,F;A	56a,J;a6:A	J,80(F)
f
a7:
f

TEXT ·Fn6954(SB),$72-36
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B l3+24(FP),H
AK	AL,(D);A$1,J;A$40,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11470(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;A	D,56a;B	32(F),H;A	D,M
A	l1+12(FP),N
A	N,(H)(M*1);C-36(N),M;I	M,$6;AM	a4;I	N,$36;Y	a1;I	N,$42;S	a6;C	24(D),M
B	l3+24(FP),J
B	J,(H)(M*1);Aa	J,J;AO	a9;B	F,D;A$4,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11470(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),N;A	56a,T;V$32,T;A	D,(N)(T*1)
A	l2+16(FP),N
K	N,N;AU	R8B;U	R8B,H
A	l0+8(FP),J
B	l3+24(FP),G
A	D,M;B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn6955(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;K	D,D;AW	a0;A	56a,D;R	a9;a0:B	F,D;A	56a,J;A$1,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn6952(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a1:C	8(D),M;A	M,60a
B	l3+24(FP),G
B	G,(H)(M*1);B	F,D
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn6495(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),H;A	56a,J;C	16(J),M;A	D,(H)(M*1);A	60a,M;B(H)(M*1),H;l	H,$-1;S	a2;A	J,D;R	a9;a2:K	D,D;Y	a3;A	J,D;R	a9;a3:B	F,D;A$1,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn6952(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;R	a8;a4:I	N,$43;S	a5
A	l2+16(FP),J
K	J,J;Y	a9;B	F,D
B	l3+24(FP),G
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11472(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),G;A	56a,F;C	8(F),J
B	l3+24(FP),H
B	H,(G)(J*1);C	16(F),J;A	D,(G)(J*1);A	F,D
A D,r0+32(FP)
f
a5:I	N,$45;Y	a9;I	N,$58;Y	aa;a6:A	D,J;A$1,G;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn6952(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:W	D,D
A D,r0+32(FP)
f
a8:W	D,D;a9:
A D,r0+32(FP)
f
aa:C	4(D),G
B	l3+24(FP),F
A	F,(H)(G*1)
A D,r0+32(FP)
f

TEXT ·Fn6957(SB),$88-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-1024(F),H;A	H,80(D);K	J,J;S	a0;A$-1,G;R	ae;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	F,56a;A	H,60a;B D,(j);A J,8a;O ·gcasmFwdFn6590(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	aa;K	D,D;Y	a1;B	G,D;A	56a,F;A$-1,G;R	ae;a1:B	32(G),F
A	l0+8(FP),J
A	J,H;A(F)(H*1),F;K	F,F;S	a2;B	G,D;A	56a,F;A$-1,G;R	ae;a2:B	H,72a;B	G,D;W	G,G;A$1,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn6486(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	aa;K	D,D;Y	a3;B	F,D;A	56a,F;A$-1,G;R	ae;a3:B	32(F),H;B	72a,N;A(N)(H*1),J;B	F,D
A	l1+12(FP),G
A	l2+16(FP),M
B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11217(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	aa;K	D,D;AO	a4;B	32(F),H
A	l0+8(FP),J
C	192(J),N;V	D,(H)(N*1);R	a5;a4:
A	l0+8(FP),J
a5:
A	l2+16(FP),H
I	D,H;Y	a6;B	F,D;A	56a,F;A$-1,G;R	ae;a6:B	F,D;A$1,G;A	G,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn6486(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	aa;K	D,D;Y	a7;B	F,D;A	56a,F;A$-1,G;R	ae;a7:B	32(F),G;B	72a,H;A(H)(G*1),J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn11218(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	aa;U	AL,F;I	F,$255;S	a8;B	G,D;A	56a,F;A$-1,G;R	ae;a8:B	32(G),N
A	l0+8(FP),T
V$196,T;s(N)(T*1);I	F,$43;Y	a9;B	G,D;A	56a,F;A$-1,G;R	ae;a9:A	T,68a;A	80(G),H;A	H,64a;C-16(H),F;A	F,80(G);B	72a,F;A(F)(N*1),J;V$-4,H;B	G,D;A	60a,G;A$1024,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11221(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:W	D,D
A D,r0+24(FP)
f
ab:K	D,D;Y	ac;B	32(F),G;A	68a,J;A(J)(G*1),H;A	64a,M;C-4(M),N;V(G)(N*1),H;A	H,(G)(J*1);K	D,D;R	ad;ac:A	64a,M;ad:A	M,80(F);A$-1,G;A$0,J;t	J,G;B	F,D;A	56a,F;ae:A	F,80(D);A	G,D
A D,r0+24(FP)
f

TEXT ·Fn6989(SB),$128-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),J;A	J,92a;C-16(J),T;A	T,96a;A	T,80(D);B	·_consts+432(SB),L;V	M,L;A(L)(F*1),G;A	M,L;B	L,112a;A(L)(F*1),L;V$186,L;U(F)(L*1),L;C	186(G),Q;z	R10B,(F)(Q*1);C-8(J),L;A	L,100a;B$0,(F)(L*1);A	T,L;B	L,104a;B$0,(F)(L*1);B	·_consts+440(SB),L;V	M,L;r	F,L;y(L),L;B	·_consts+448(SB),Q;V	M,Q;B(Q)(F*1),F;A	T,J;A	L,M;A	H,N;B	F,H;B D,(j);A J,8a;A G,12a;A M,16a;B H,24a;A N,32a;O ·gcasmFwdFn6546(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;S	a5;B	32(F),H;K	D,D;AN	a0;A	100a,M;A$2,(H)(M*1);R	a1;a0:A	100a,M;a1:B	112a,N;A(H)(N*1),N;V$148,N;g(H)(N*1),N;I	N,$1;Y	a4;U(H)(M*1),G;B	104a,M;A(H)(M*1),M;I	G,$10;Y	a2;A	92a,D;C-12(D),G;B(G)(H*1),G
A	l1+12(FP),J
C	4(J),N;B	G,(H)(N*1);A	J,G;A	M,(H)(G*1);R	a7;a2:C	8(M),G;A(G)(H*1),G;C	12(M),N;A(N)(H*1),N;V$16,M;A(M)(H*1),M
A	l1+12(FP),T
C	8(T),L;A	M,(H)(L*1);C	4(T),L;A	N,(H)(L*1);A	T,N;A	G,(H)(N*1);K$65280,M;Y	a3;A	G,G;s(H)(G*1);a3:B	F,D;A	96a,J;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;S	a5;A	92a,D;B	G,F;R	a7;a4:B	·_consts+456(SB),M
A	l2+16(FP),N
V	N,M;A(M)(H*1),J;B	F,D;A	96a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn13301(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
f
a6:A	92a,D;a7:A	D,80(F)
f

TEXT ·Fn7008(SB),$64-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),H;A	H,44a;V$-16,H;A	H,52a;A	H,80(D);B	·_consts+432(SB),H;V	M,H;A(H)(F*1),J;B	·_consts+448(SB),H;V	M,H;A(H)(F*1),G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn6495(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a5;K	D,D;S	a1;B	32(F),H
A	l2+16(FP),J
A	J,M;A(M)(H*1),M;V$148,M;g(M)(H*1),M;I	M,$1;Y	a0
A	l1+12(FP),D
V$8,D;A$2,(H)(D*1);B	F,D;A	44a,H;R	a7;a0:V$81960,J;B	F,D;W	G,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11567(SB)
B	m+0(FP),F
I	40(F),$0;S	a5;B	F,D;A	44a,H;R	a7;a1:A	D,48a;A	D,J;A	52a,G;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn6537(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;A	48a,J;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;B	32(D),F
A	l2+16(FP),H
A	H,M;A(F)(M*1),M;V$148,M;g(M)(F*1),M;I	M,$1;Y	a4;A	52a,J;A	J,G;A	44a,H;C-8(H),M;U(F)(M*1),M;A(G)(F*1),G;I	M,$10;Y	a2;C-12(H),J;B(F)(J*1),J
A	l1+12(FP),M
C	4(M),N;B	J,(F)(N*1);A	M,J;A	G,(F)(J*1);R	a7;a2:C	8(G),M;A(M)(F*1),M;C	12(G),N;A(N)(F*1),N;V$16,G;A(G)(F*1),G
A	l1+12(FP),T
C	8(T),L;A	G,(F)(L*1);C	4(T),L;A	N,(F)(L*1);A	T,N;A	M,(F)(N*1);K$65280,G;Y	a3;A	M,G;s(F)(G*1);a3:B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;S	a5;B	G,D;A	44a,H;R	a7;a4:B	·_consts+456(SB),M;V	M,H;A(H)(F*1),J;A	52a,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn13301(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
f
a6:B	F,D;A	44a,H;a7:A	H,80(D)
f

TEXT ·Fn7163(SB),$72-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;K	H,H;S	a6;C	16(J),H;A(H)(F*1),H;C-16(H),N;A	N,N;A(N)(F*1),J;K	J,J;S	a1;B	·_consts+160(SB),H;A(H)(F*1),H;K	H,H;Y	a0;V$16,H;A(H)(F*1),H;B	·_consts+464(SB),N;A(N)(F*1),F;I	F,H;Y	a3;a0:W	J,J;A$8521472,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	a7
f
a1:C	40(H),N;U(N)(F*1),N;K	N,N;Y	a5;C	8(J),N;U(N)(F*1),T;I	T,$11;S	a2
A	G,l1+12(FP)
A	J,56a;A	N,60a;V$32,H;A(H)(F*1),G;C	24(J),H;A(H)(F*1),M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11542(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;I	D,$-1;Y	a3;B	32(F),G;B	F,D;A	56a,J;A	60a,N;B	G,F
A	l1+12(FP),G
a2:A	J,H;A(F)(H*1),H;C	4(J),M;A(F)(M*1),M;A(F)(N*1),N;C	8(G),T;A	N,(F)(T*1);C	4(G),T;A	M,(F)(T*1);A	G,M;A	H,(F)(M*1);K$65280,N;Y	a3;C	4(H),M;A(F)(M*1),M;A	M,N;k$15,M;k$128,N;I	M,$8;A$0,M;t	N,M;K	M,M;Y	a4;A	G,J;B D,(j);A J,8a;O ·gcasmFwdFn13807(SB)
B	m+0(FP),G
I	40(G),$0;S	a7;a3:
f
a4:A	H,D;s(F)(D*1)
f
a5:W	J,J;A$8726406,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	a7
f
a6:B D,(j);O ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:
f
a8:
f

TEXT ·Fn7261(SB),$64-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;K	H,H;S	a9;C	16(J),H;A(H)(F*1),H;C-16(H),N;A	N,N;A(N)(F*1),N;K	N,N;S	a1;B	·_consts+160(SB),H;A(H)(F*1),H;K	H,H;Y	a0;V$16,H;A(H)(F*1),H;B	·_consts+464(SB),N;A(N)(F*1),F;I	F,H;Y	a8;a0:W	J,J;A$8521472,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	aa
f
a1:A	N,M;A(M)(F*1),M;K	M,M;Y	a2;C	20(M),H;R	a3;a2:V$-12,H;a3:A	H,H;A(H)(F*1),H;A	H,52a;C	16(H),M;A(M)(F*1),M;AE$28,M;AC	a4;A$27996660,J;R	a5;a4:A$27996664,J;a5:
A	G,l1+12(FP)
A	J,H;A(H)(F*1),F;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11547(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	aa;B	32(F),D
A	l1+12(FP),G
A	G,G;A(G)(D*1),F;C-8(F),J;A	J,J;A$0,(D)(J*1);C-16(F),J;A	J,J;A	52a,H;A	H,(D)(J*1);V$-12,F;A	F,F;A	H,(D)(F*1);A(G)(D*1),G;C	4(H),F;A(F)(D*1),F;C	32(G),J;A	F,(D)(J*1);C	4(F),J;U(D)(J*1),J;AE$6,J;AC	a6;A$6,F;R	a7;a6:A	F,F;s(D)(F*1);A$262,F;a7:V$40,G;A	F,(D)(G*1);a8:
f
a9:B D,(j);O ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	ab;aa:
f
ab:
f

TEXT ·Fn7344(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,68a;C-16(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),J;A	H,N;C-8(M),T;A	T,(F)(N*1);A$9223099,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a5;I	D,$-1;S	a0;A	68a,D;B	F,N;R	a7;a0:B	32(F),N;B	·_consts+472(SB),T;A(N)(T*1),T;I	T,$2;S	a4;B	·_consts+480(SB),T;A(T)(N*1),T;K	T,T;Y	a3;B	·_consts+488(SB),L;U(N)(L*1),L;K	L,L;Y	a2;A	68a,M;C-8(M),L;B	·_consts+496(SB),Q;V$12,T;r	N,T;E(T),T;B	64(F),X;A(L)(N*1),G;B(N)(Q*1),H;l	X,T;w	a9;B	56(F),N;AB$4,T;B(N)(T*1),D;B	8(N)(T*1),N;B	Ty11(SB),J;l	D,J;S	a8;B(N),T;V$-4,M;B	F,D;A$27996956,J;B	N,F;n$-32;O	T;n$32
B	m+0(FP),N
I	40(N),$0;S	a5;B	32(N),G;I	D,$-1;S	a1
A	l1+12(FP),D
V$8,D;A$2,(G)(D*1);A	68a,D;R	a7;a1:A	68a,D;C-4(D),F;A(F)(G*1),F
A	l1+12(FP),J
A	J,H;A	F,(G)(H*1);V$4,F;A(F)(G*1),F;V$8,J;K$64,F;A$262,F;A$6,H;t	H,F;A	F,(G)(J*1);R	a7;a2:B	F,D;W	J,J;A$2,G;A$8761821,M;A	J,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;S	a5;B	32(F),D
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1);A	68a,D;B	F,N;R	a7;a3:B	F,D;W	J,J;A$8664051,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;S	a5;A	68a,D;B	F,N;R	a7;a4:B	F,D;W	J,J;A$8875370,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
f
a6:A	68a,D;B	F,N;a7:A	D,80(N)
f
a8:B	Ty1(SB),G;O	Tsig(SB);a9:O	Tbnd(SB);AR	D,D

TEXT ·Fn7432(SB),$96-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,76a;V$-32,F;A	F,80a;A	F,80(D);B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn7430(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;B	32(D),F
A	l0+8(FP),H
V$20,H;A(H)(F*1),J;K	J,J;AN	a0;A$-1,G;R	aa;a0:A	H,84a;W	G,G;B D,(j);A J,8a;B G,16a;O ·gcasmFwdFn14069(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a3;B	·_consts+400(SB),M;B	·_consts+504(SB),N;A(H)(N*1),T;A(H)(M*1),M;K	T,T;S	a1;A$28255024,(H)(N*1);A$28255024,T;a1:I	M,$76;w	a2;W	M,M;a2:B	·_consts+512(SB),N;C(N)(M*2),M;A	M,M;g(M)(H*1),J;C	20(T),M;A(M)(H*1),G;V$26781896,J;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn37851(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	76a,M;C-16(M),N;A	D,(H)(N*1);B	·_consts+400(SB),N;A(H)(N*1),N;C-12(M),T;A	N,(H)(T*1);C-16(M),H;B	F,D;W	J,J;A$2,G;A$9536720,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;S	a8;B	F,D;A$-1,G;R	aa;a3:A	84a,N;A(N)(H*1),J;B	F,D;W	G,G;W	M,M;B D,(j);A J,8a;B G,16a;A M,24a;O ·gcasmFwdFn14067(SB);B 32a,D
B	m+0(FP),D
B	32(D),F;A	84a,H;A(H)(F*1),J
A	l2+16(FP),G
C	16(G),H;A	H,84a;A(H)(F*1),M;V$20,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn14037(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a8;B	32(F),N;A	84a,T;A(N)(T*1),T;I	T,D;S	a4;B	F,D;W	G,G;R	aa;a4:I	D,$-1;S	a7;B	·_consts+400(SB),H;B	·_consts+504(SB),M;A(N)(M*1),T;A(N)(H*1),H;K	T,T;S	a5;A$28255024,(N)(M*1);A$28255024,T;a5:I	H,$76;w	a6;W	H,H;a6:B	·_consts+512(SB),M;C(M)(H*2),H;A	H,H;g(H)(N*1),J;C	20(T),H;A(H)(N*1),G;V$26781896,J;B	F,D;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn37851(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	80a,M;A	M,N;A	D,(H)(N*1);B	·_consts+400(SB),N;A(H)(N*1),N;A	76a,T;V$-28,T;A	N,(H)(T*1);B	F,D;W	J,J;A$2,G;A	M,H;A$9536468,M;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;S	a8;B	F,D;A$-1,G;R	aa;a7:B	F,D;W	J,J;A$2,G;A$9027977,M;A	J,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:W	D,D
A D,r0+24(FP)
f
a9:B	F,D;A$-1,G;aa:A	76a,F;A	F,80(D);A	G,D
A D,r0+24(FP)
f

TEXT ·Fn7445(SB),$96-40
P
B m+0(FP),D
E l0+8(FP),J
B l1+16(FP),G
E l2+24(FP),M
B	32(D),F;A	80(D),N;A	N,72a;C-32(N),T;A	T,76a;A	T,80(D);C-8(N),L;A$4,(F)(L*1);C-16(N),L;B	G,(F)(L*1);B	·_consts+520(SB),L;U(L)(F*1),Q;I	Q,$1;S	a0;z$0,(F)(L*1);V$-24,N;A$0,(F)(N*1);W	J,J;A$2,G;A$8662288,M;A	J,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	D,F;A	72a,J;R	a3;a0:z$1,(F)(L*1);V$-16,N;W	J,J;A$27997128,G;A	T,M;A$1,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn12020(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a7;I	D,$-1;Y	a1;B	32(F),G;A	72a,J;C-24(J),H;U(H)(G*1),M;K	M,M;S	a2;A$1,(G)(H*1);R	a2;a1:B	F,D;A	76a,J;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),G;A	72a,J;C-24(J),F;A$0,(G)(F*1);B	D,F;a2:r	·_consts+520(SB),G;z$0,(G);a3:V$-16,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),G;A	72a,F;C-24(F),H;U(H)(G*1),H;I	H,$3;S	a4;A	76a,J;A$1,H;R	a6;a4:I	H,$4;S	a5;A	76a,J;A	J,H;B(H)(G*1),H;R	a6;a5:A	76a,J;B$-1,H;a6:
A	l2+24(FP),F
A	F,F;B	F,80a;B	H,(G)(F*1);B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:W	D,D
B D,r0+32(FP)
f
a8:B	32(G),F;B	80a,J;B(J)(F*1),D;A	72a,F;A	F,80(G)
B D,r0+32(FP)
f

TEXT ·Fn7447(SB),$96-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;C-32(M),T;A	T,80(D);B	·_consts+528(SB),L;U(L)(F*1),L;K	L,L;Y	a8;C-16(M),L;A	G,(F)(L*1);C	4(G),L;U(L)(F*1),L;AE$6,L;AC	a0;A$6,G;R	a1;a0:A	G,L;s(F)(L*1);A$262,G;a1:
B	D,m+0(FP)
A	M,80a;A	T,84a;C-8(M),L;A	G,(F)(L*1);B	·_consts+520(SB),L;U(L)(F*1),Q;I	Q,$1;S	a2;z$0,(F)(L*1);C-24(M),N;A$0,(F)(N*1);W	J,J;A$2,G;A$8662288,M;A	J,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	D,F;A	80a,J;R	a5;a2:z$1,(F)(L*1);C-16(M),N;W	J,J;A$27997160,G;A	T,M;A$1,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn12020(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a6;I	D,$-1;Y	a3;B	32(F),G;A	80a,J;C-24(J),H;U(H)(G*1),M;K	M,M;S	a4;A$1,(G)(H*1);R	a4;a3:B	F,D;A	84a,J;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),G;A	80a,J;C-24(J),F;A$0,(G)(F*1);B	D,F;a4:r	·_consts+520(SB),G;z$0,(G);a5:V$-16,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A	84a,J;B D,(j);A J,8a;O ·gcasmFwdFn7440(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;A	D,76a;B	G,D;A	84a,J;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:W	D,D
A D,r0+16(FP)
f
a7:B	G,D;A	80a,M;A	76a,G;R	a9;a8:W	G,G;a9:A	M,80(D);A	G,D
A D,r0+16(FP)
f

TEXT ·Fn7492(SB),$48-12
P
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	40(J),F;U(F)(G*1),H;K	H,H;Y	a0;A	F,36a;V$32,J;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),G;A	36a,F;A$0,(G)(F*1)
A	l0+8(FP),J
a0:C	16(J),F;A(F)(G*1),H;K	H,H;Y	a3;C	4(H),M;A(G)(M*1),M;AE$6,M;AF	a2;A	H,N;A(G)(N*1),T;C-1(T),L;A	L,(G)(N*1);I	T,$1;S	a2;A	F,36a;AE$7,M;AC	a1;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,F
A	l0+8(FP),J
R	a2;a1:A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),G;A	36a,F
A	l0+8(FP),J
a2:A$0,(G)(F*1);a3:C	20(J),F;A(F)(G*1),H;K	H,H;Y	a6;C	4(H),M;A(G)(M*1),M;AE$6,M;AF	a5;A	H,N;A(G)(N*1),T;C-1(T),L;A	L,(G)(N*1);I	T,$1;S	a5;A	F,36a;AE$7,M;AC	a4;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,F
A	l0+8(FP),J
R	a5;a4:A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),G;A	36a,F
A	l0+8(FP),J
a5:A$0,(G)(F*1);a6:C	56(J),F;U(F)(G*1),G;K	G,G;Y	a7;A	F,36a;V$48,J;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),G;A	36a,F;A$0,(G)(F*1)
A	l0+8(FP),J
a7:B D,(j);A J,8a;O ·gcasmFwdFn448(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),G
A	l0+8(FP),F
V$12,F;A(F)(G*1),J;K	J,J;Y	a8;A	F,36a;B D,(j);A J,8a;O ·gcasmFwdFn16180(SB)
B	m+0(FP),G
I	40(G),$0;S	a9;B	32(G),D;A	36a,G;A$0,(D)(G*1);a8:
f
a9:
f

TEXT ·Fn7621(SB),$112-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;A	H,88a;C-32(H),N;A	N,92a;A	N,80(D);C-8(H),T;A	T,100a;B$0,(F)(T*1);C-12(H),L;A	L,96a;A$0,(F)(L*1);A	J,Q;r	F,Q;y(Q),Q;I	Q,$57;AM	a1
A	J,l0+8(FP)
B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	88a,M;C-8(M),G;C-12(M),T
A	l0+8(FP),J
A	G,M;W	H,H;A$1,N;A	H,L;A	D,G
B	m+0(FP),D
B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;A L,32a;O ·gcasmFwdFn13637(SB);E 40a,D
B	m+0(FP),G
I	40(G),$0;S	a5;B	32(G),F;I	D,$4;S	a0;A	100a,N;B	F,H;B	G,F;R	a3;a0:B	G,D
A	l0+8(FP),J
a1:r	·_consts+400(SB),F;A$0,(F);W	G,G;A$10,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn37979(SB);B 24a,D
B	m+0(FP),F
I	40(F),$0;S	a5;B	32(F),H;A	100a,N;B	D,(H)(N*1);A	96a,T;A(T)(H*1),T;K	T,T;S	a2;B	·_consts+400(SB),T;A(T)(H*1),T;I	T,$68;S	a3;Aa	D,D;Y	a3;a2:A	88a,M;C-16(M),N
A	l1+12(FP),T
A	T,(H)(N*1);V$-16,M;B	F,D;A$1,J;A$8961133,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13870(SB)
B	m+0(FP),D
I	40(D),$0;S	a5;B	32(D),F;A	100a,N;B	F,H;B	D,F;a3:B(H)(N*1),T;AY-2147483648(T),L;B$-4294967296,Q;l	Q,L;AD	a4
A	l2+16(FP),L
W$1,L;Aa	T,T;SETLT	R11B;U	R11B,Q;K	Q,L;Y	a7;a4:A	92a,M;A	M,N
A	l1+12(FP),T
A	T,(H)(N*1);B	F,D;A$1,J;A$8961133,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:W	D,D
A D,r0+24(FP)
f
a6:B	32(F),G;A	100a,J;B(J)(G*1),T;a7:A	88a,G;A	G,80(F);B	T,D
A D,r0+24(FP)
f

TEXT ·Fn7671(SB),$48-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;A(H)(F*1),J;A	J,32a;A	J,H;A(H)(F*1),H;K	H,H;Y	a3;K	G,G;Y	a1;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	32a,J;C	4(J),F;A(F)(G*1),F;K	F,F;S	a0;B	G,F
A	l1+12(FP),G
R	a6;a0:A	F,J;B D,(j);A J,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;S	ad;B	32(D),G;R	a5;a1:A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;S	ad;B	32(D),G;A	32a,J;C	4(J),F;A(F)(G*1),F;K	F,F;S	a2;B	G,F
A	l1+12(FP),G
R	a6;a2:A	F,J;B D,(j);A J,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;S	ad;B	32(D),G;R	a4;a3:C	4(J),H;A(H)(F*1),H;K	H,H;Y	a6;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;S	ad;B	32(D),G
A	l1+12(FP),F
K	F,F;S	a5;a4:A	32a,F;V$4,F;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;S	ad;B	32(D),F
A	l1+12(FP),G
A	32a,J;R	a6;a5:A	32a,F;V$4,F;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	32a,J;a6:C	8(J),H;A(H)(F*1),M;K	M,M;Y	ab;A	M,N;A(F)(N*1),F;K	F,F;Y	a8;A	H,36a;K	G,G;S	a7;A	F,J;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;S	ad;B	32(D),G;A	36a,F;A(F)(G*1),M;R	a9;a7:A	F,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,F;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	32a,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
f
a8:K	G,G;S	aa;a9:A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;S	ad;A	32a,J;R	ac;aa:A	M,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	32a,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
f
ab:K	G,G;S	af;ac:B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	ae;ad:
f
ae:
f
af:B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
f

TEXT ·Fn7676(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	G,H;B	H,72a;A(H)(F*1),N;K	J,J;Y	a4
A	J,l0+8(FP)
A	G,l1+12(FP)
K	N,N;S	a0;A$1,T;R	a1;a0:C	16(N),T;A(F)(T*1),T;s	T;C	4(G),L;A(F)(L*1),L;I	L,T;AD	a2;a1:A	T,60a;A	G,J;A	T,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13743(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;S	a8;B	32(D),F;B	72a,H;A(H)(F*1),N
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,T;a2:C(T)(N*1),M;C	19(M),M;A	M,M;z$1,(F)(M*1);A(F)(H*1),H;V$16,H;A	T,(F)(H*1);A	J,H;A(F)(H*1),J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn7647(SB)
B	m+0(FP),D
I	40(D),$0;S	a8;B	32(D),F
A	l0+8(FP),H
V$4,H;B	72a,N;A(N)(F*1),T;U(F)(H*1),H;K	T,T;S	a3
A	l1+12(FP),J
A$1,L;R	a7;a3:C	16(T),L;A(L)(F*1),L;s	L
A	l1+12(FP),J
C	4(J),Q;A(F)(Q*1),Q;I	Q,L;w	a7;R	aa;a4:K	N,N;S	a5;A	G,J;A$1,L;W	H,H;R	a7;a5:C	16(N),T;A(F)(T*1),T;s	T;C	4(G),L;A(F)(L*1),L;I	L,T;w	a6;A	T,L;A	N,T;B	H,N;W	H,H;R	aa;a6:A	G,J;A	T,L;W	H,H;a7:A	L,68a;A	H,64a;A	L,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13743(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:
f
a9:B	32(F),F;B	72a,D;A(D)(F*1),N;A	68a,L;A	N,T;A	64a,H;B	D,N;aa:C(L)(T*1),D;C	19(D),D;A	D,D;z	SIB,(F)(D*1);A(F)(N*1),D;V$16,D;A	L,(F)(D*1)
f

TEXT ·Fn7826(SB),$96-24
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	96(D),N;A	F,T;v	N,F;I	F,$65536;AW	a0;B	32(D),F;C-48(T),N;A	N,80(D);A	J,L;A(L)(F*1),L;C	8(L),Q;C-36(T),X;C-32(T),J;C	20(L),Z;A(Q)(F*1),Q;A	J,(F)(X*1);A(Z)(F*1),X;K	X,X;Y	a2
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	T,84a;A	N,76a;A	Q,56a;A	J,80a;V$16,L;C	72(H),Z;A	Z,64a;A(L)(F*1),L;A$1,d;R	a4;a0:O Hp28(SB);a1:AR	D,D;R	a1;a2:A	T,80(D)
f
a3:A	Q,H;AA$2,H;k$16,H;v	H,L;V$32,L;AH	X
A	l3+20(FP),H
a4:C	8(L),H;A	H,H;U(F)(H*1),H;K	H,H;Y	a7;A	L,68a;A	X,60a;A	d,72a;A	N,T;A	d,(F)(T*1);A$20,G;A$8444882,M;A	N,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11088(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a9;I	D,$20;AF	a5;B	32(F),H;A	84a,G;C-32(G),M;B$32772479204551781,N;B	N,(H)(M*1);R	a6;a5:A	84a,G;a6:V$-36,G;B	F,D;A	64a,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn13516(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;B	64(D),N
A	l1+12(FP),T
E	T,L;l	N,L;w	ab;B	56(D),N;AB$4,L;B(N)(L*1),Q;B	8(N)(L*1),F;B	Ty9(SB),J;l	Q,J;S	aa;B(F),N;A	68a,J;A	72a,G
A	l2+16(FP),M
A	l3+20(FP),H
n$-32;O	N;n$32
B	m+0(FP),D
I	40(D),$0;S	a9;A	64a,J;B D,(j);A J,8a;O ·gcasmFwdFn13519(SB)
B	m+0(FP),D
I	40(D),$0;S	a9;B	32(D),F
A	l3+20(FP),N
C	56(N),T;A(F)(T*1),T;K	T,T;S	a8;A	72a,d;s	d
A	l1+12(FP),G
A	80a,J
A	l2+16(FP),M
A	76a,N;A	84a,T;A	68a,L;A	56a,Q;A	60a,X;A	64a,Z;a7:I	X,$1;S	a3;R	a2;a8:A	84a,T;R	a2;a9:
f
aa:B	Q,D;B	Ty1(SB),G;O	Tsig(SB);ab:O	Tbnd(SB);AR	D,D

TEXT ·Fn7934(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-16(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),J;C-12(M),N;C-8(M),T;A	T,(F)(N*1);A	H,N;C-4(M),T;A	T,(F)(N*1);A$8635180,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a2;B	32(F),H;I	D,$-1;Y	a1;A	56a,N;C-8(N),T;A(T)(H*1),L;I	L,$2147483635;AF	a0;B	·_consts+536(SB),N;A(N)(H*1),J;B	F,D;A$8435638,G;W	M,M;B D,(j);A J,8a;A G,12a;B M,16a;O ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a2;R	a4;a0:A	T,68a;A	L,60a;C(L)(L*1),J;C	28(J),J;k$-8,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a2;A	D,64a;A	60a,F;V	F,F;B	32(G),N;C	16(D),T;A	F,(N)(T*1);C	8(D),T;B$0,(N)(T*1);A	D,T;B$94489280513,L;B	L,(N)(T*1);C	20(D),J;A	56a,T;V$-4,T;A(T)(N*1),M;A	68a,T;A(T)(N*1),H;AQ$1,F;B	G,D;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn37029(SB)
B	m+0(FP),F
I	40(F),$0;S	a2;B	32(F),D
A	l1+12(FP),G
A	G,J;A	64a,H;A	H,(D)(J*1);A	60a,J;C(H)(J*2),J;C	20(J),J;A	J,J;z$0,(D)(J*1);C	4(H),J;A(J)(D*1),J;V$8,G;K$64,J;A$262,J;A$6,H;t	H,J;A	J,(D)(G*1);R	a4;a1:B	·_consts+160(SB),G;A(G)(H*1),J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:
f
a3:B	G,F;a4:A	56a,D;A	D,80(F)
f

TEXT ·Fn8075(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;K	H,H;S	a5
A	G,l1+12(FP)
C	16(J),H;A(H)(F*1),J;A	J,76a;C	12(J),H;A(H)(F*1),H;I	H,$1073741824;AC	a0;C	24(J),H;A(H)(F*1),H;K	H,H;S	a1;B D,(j);A J,8a;O ·gcasmFwdFn13538(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),F
A	l1+12(FP),G
A	76a,J;A	D,H
B	m+0(FP),D
R	a1;a0:B D,(j);A J,8a;O ·gcasmFwdFn13497(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),F
A	l1+12(FP),G
A	76a,J;A	D,H
B	m+0(FP),D
a1:C-29(J),M;A	M,M;U(F)(M*1),M;AE$0,M;AC	a2;A	H,J;B D,(j);A J,8a;O ·gcasmFwdFn13279(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;B	32(G),G;R	a8;a2:A	H,72a;C	24(H),G;A(F)(G*1),J;s	J;B D,(j);A J,8a;O ·gcasmFwdFn13257(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a6;A	D,68a;A	D,J;A$1836,M;B	G,D;A	72a,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13322(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),F;A	76a,N;C-47(N),T;A	T,T;U(T)(F*1),T;C-56(N),L;K	T,T;Y	a3;A	L,T;A(F)(T*1),T;s(F)(T*1);a3:C	16(N),T;A(T)(F*1),T;B	·_consts+544(SB),Q;A(Q)(F*1),Q;I	Q,T;Y	a7;C	16(Q),X;U(X)(F*1),X;AE$0,X;AC	a9;C	312(T),X;A(X)(F*1),X;K	X,X;Y	a4;V$328,T;A(T)(F*1),T;AH	X;R	ae;a4:W	X,X;R	aa;a5:B D,(j);O ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;S	a6
f
a6:
f
a7:A	Q,J;A$8965781,G;A$7,M;A	68a,H;A	L,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn8291(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;B	32(F),G;A	68a,D;a8:
A	l1+12(FP),F
C	8(F),J;A$775,(G)(J*1);A	F,F;A	D,(G)(F*1)
f
a9:V$8,T;A(T)(F*1),T;I	T,Q;AT	R12B;U	R12B,X;Y	aa;K	T,T;S	a9;aa:AE$0,X;AC	ab;A$27999032,G;R	ac;ab:A$27999036,G;ac:A	G,T;A(T)(F*1),Q;R	a7;ad:V$4,T;AH	X;ae:A	T,Z;A(Z)(F*1),Z;I	Z,Q;AT	R13B;U	R13B,Z;Y	af;K	X,X;S	ad;A	Z,X;R	aa;af:A	Z,X;R	aa

TEXT ·Fn8172(SB),$56-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AK	AL,(D);B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn8178(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),H
A	l1+12(FP),G
C	24(G),M;B(M)(H*1),N;AE$2,N;AC	ac;K	D,D;S	ac;A	M,44a;R	a1;a0:
A	l1+12(FP),G
a1:C	72(G),T;A(T)(H*1),J;C	16(J),L;A(L)(H*1),L;K	L,L;Y	a3;k$9,N;l	N,$9;S	ab;I	L,$1;S	a2;C	20(J),N;U(H)(N*1),N;I	N,$10;Y	a3;R	a6;a2:I	L,$2;S	aa;C	20(J),N;U(H)(N*1),N;I	N,$13;S	a9;C	21(J),N;U(N)(H*1),N;I	N,$10;S	a8;a3:C	4(J),N;U(N)(H*1),N;AE$6,N;AF	a4;A	J,N;A(N)(H*1),L;C-1(L),Q;A	Q,(H)(N*1);I	L,$1;S	a4;A	T,40a;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),H
A	l1+12(FP),G
B	D,F;A	44a,M;A	40a,T;a4:A$0,(H)(T*1);C	64(G),N;U(N)(H*1),H;K	H,H;Y	a5;A	N,40a;C	56(G),J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;B	32(D),F;A	40a,H;A$0,(F)(H*1)
A	l1+12(FP),G
B	D,F;a5:B	F,D
A	l0+8(FP),J
B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn8178(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a7;B	32(F),H;A	44a,M;B(M)(H*1),N;AE$2,N;AC	ac;K	D,D;Y	a0;R	ac;a6:W	D,D;R	ac;a7:W	D,D
A D,r0+16(FP)
f
a8:W	D,D;R	ac;a9:W	D,D;R	ac;aa:W	D,D;R	ac;ab:W	D,D;ac:
A D,r0+16(FP)
f

TEXT ·Fn818(SB),$104-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,84a;C-48(M),H;A	H,80(D);C-17(M),N;A	N,92a;z$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;C-32(M),N;A	N,N;C-17(M),T;A	T,(F)(N*1);A	H,N;C-4(M),T;A	T,(F)(N*1);C-44(M),N;C-12(M),T;A	T,(F)(N*1);C-40(M),N;C-8(M),T;A	T,(F)(N*1);C-36(M),N;C-16(M),T;A	T,(F)(N*1);A$9136237,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a1;I	D,$-1;Y	a4;B	32(F),L;A	92a,Q;U(L)(Q*1),Q;A	84a,X;C-8(X),Z;C-4(X),d;B	·_consts(SB),D;A(D)(L*1),D;A(Z)(L*1),M;A(d)(L*1),G;K	Q,Q;A$8,H;A$9,L;t	L,H;K	D,D;S	a0;A	M,80a;A	G,76a;A	H,88a;B	F,D;B D,(j);O ·gcasmFwdFn11243(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	a1;B	32(G),F;r	·_consts(SB),F;A	D,(F);A	76a,G
B	m+0(FP),F
A	88a,H;A	80a,M;a0:W	J,J;A	J,N;A	D,T;B	F,D;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn863(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Y	a2;a1:
f
a2:B	32(F),G;K	D,D;S	a3
A	l1+12(FP),D
V$8,D;A$2,(G)(D*1);R	a4;a3:C	104(D),J;A(J)(G*1),J
A	l1+12(FP),H
C	8(H),M;A$265,(G)(M*1);A	H,H;A	J,(G)(H*1);V$80,D;g(G)(D*1),J;AQ$16,J;AG	J,(G)(D*1);a4:A	84a,D;A	D,80(F)
f

TEXT ·Fn8363(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,64a;C-32(M),H;A	H,80(D);C	16(J),N;C	28(J),T;A(T)(F*1),J;C-28(M),T;C-12(M),L;A	H,Q;C-8(M),X;A(N)(F*1),N;A	N,60a;A	L,(F)(T*1);A	X,(F)(Q*1);A$9204983,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a5;I	D,$-1;S	a0;A	64a,N;R	a7;a0:B	32(F),H;A	64a,N;C-8(N),T;B(H)(T*1),L;l	L,$6;AC	a4;A	60a,G;C(G)(L*4),M;C-32(M),M;A	M,M;A(M)(H*1),J;C	4(J),M;A(M)(H*1),M;AE$6,M;AF	a2;A	J,L;A(L)(H*1),Q;C-1(Q),X;A	X,(H)(L*1);I	Q,$1;S	a2;A	T,68a;AE$7,M;AC	a1;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),H;B	G,F;A	64a,N;A	68a,T;A	60a,G;R	a2;a1:B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;S	a5;B	32(G),H;B	G,F;A	64a,N;A	68a,T;A	60a,G;a2:C-12(N),D;A(D)(H*1),D;C	4(D),J;U(H)(J*1),J;AE$6,J;AF	a3;A	D,J;s(H)(J*1);a3:A(H)(T*1),J;C(G)(J*4),G;C-32(G),G;A	G,G;A	D,(H)(G*1);R	a7;a4:B	F,D;A$1,J;A$8494484,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
f
a6:A	64a,N;a7:A	N,80(F)
f

TEXT ·Fn8446(SB),$64-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,T;v	N,H;I	H,$65536;AN	a0;O Hp28(SB);R	am;a0:B	32(D),H;C-32(T),N;A	N,80(D);A	J,N;A(N)(H*1),N;V$16,N;A(N)(H*1),N;C	296(N),T;r	T,H;E(H),H;B	64(D),T;l	T,H;w	al;B	56(D),T;AB$4,H;B(H)(T*1),L;B	8(H)(T*1),F;B	Ty4(SB),H;l	L,H;S	ak
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B(F),H;A	J,G;W	M,M;A	N,J;n$-16;O	H;n$16
B	m+0(FP),H
I	40(H),$0;S	a5;B	32(H),M;B	·_consts+160(SB),N;A(M)(N*1),N;K	N,N;S	a2;A	D,44a;C	72(D),N;A	N,52a;B$0,(M)(N*1);C	64(D),T;A	T,48a;A(T)(M*1),L;V$20,L;A(L)(M*1),L;K	L,L;Y	a7;B	64(H),M;E	L,L;l	M,L;w	aj;B	56(H),M;AB$4,L;B(L)(M*1),Q;B	8(L)(M*1),F;B	Ty0(SB),J;l	Q,J;S	ai;B(F),G;A	D,J;B	H,D;n$-16;O	G;n$16
B	m+0(FP),D
I	40(D),$0;S	a5;B	32(D),H;B	·_consts+160(SB),M;A(H)(M*1),M;K	M,M;Y	a1;A	44a,D
B	m+0(FP),H
R	a4;a1:A	44a,D;A	52a,N;A	48a,T;B	H,M
B	m+0(FP),H
R	a7;a2:K	D,D;S	a4;A$-1,D;a3:V$32,80(H)
A D,r0+24(FP)
f
a4:A	D,J;B	H,D;B D,(j);A J,8a;O ·gcasmFwdFn13460(SB)
B	m+0(FP),G
I	40(G),$0;S	a5;B	32(G),F;r	·_consts+160(SB),F;I(F),$0;A$0,D;A$-1,F;t	F,D;B	G,H;R	a3;a5:W	D,D
A D,r0+24(FP)
f
a6:A	44a,D;A	52a,N;A	48a,T;B	H,M
B	m+0(FP),H
a7:A(M)(T*1),L;V$4,L;r	L,M;E(M),M;B	64(H),L;l	L,M;w	ah;B	56(H),L;AB$4,M;B(M)(L*1),Q;B	8(M)(L*1),F;B	Ty6(SB),J;l	Q,J;S	ag;B(F),G;A	D,J;B	H,D;n$-16;O	G;n$16
B	m+0(FP),G
I	40(G),$0;S	a5;K	D,D;S	ab;B	32(G),H;r	·_consts+160(SB),H;I(H),$0;S	aa;B	64(G),H
A	l1+12(FP),M
E	M,N;l	H,N;w	af;B	56(G),H;AB$4,N;B(N)(H*1),D;B	8(N)(H*1),F;B	Ty3(SB),J;l	D,J;S	ae;B(F),H;B	G,D;A	44a,J
A	l2+16(FP),G
n$-16;O	H;n$16
B	m+0(FP),H
I	40(H),$0;S	a5;I	D,$2;Y	a9;B	32(H),M;B	·_consts+160(SB),N;A(M)(N*1),N;K	N,N;S	a8;A	52a,N;INCQ(M)(N*1);A	48a,T;A(T)(M*1),L;V$16,L;r	L,M;E(M),M;B	64(H),L;l	L,M;w	ad;B	56(H),L;AB$4,M;B(M)(L*1),D;B	8(M)(L*1),F;B	Ty0(SB),J;l	D,J;S	ac;B(F),G;B	H,D;A	44a,J;n$-16;O	G;n$16
B	m+0(FP),D
I	40(D),$0;S	a5;B	32(D),H;B	·_consts+160(SB),M;A(H)(M*1),M;K	M,M;Y	a6;A	44a,D
B	m+0(FP),H
R	a4;a8:A	44a,D;R	a4;a9:A	44a,D;R	a4;aa:A	44a,D;B	G,H;R	a4;ab:A	44a,D;B	G,H;R	a4;ac:B	Ty1(SB),G;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	Ty1(SB),G;O	Tsig(SB);af:O	Tbnd(SB);ag:B	Q,D;B	Ty1(SB),G;O	Tsig(SB);ah:O	Tbnd(SB);ai:B	Q,D;B	Ty1(SB),G;O	Tsig(SB);aj:O	Tbnd(SB);ak:B	L,D;B	H,J;B	Ty1(SB),G;O	Tsig(SB);al:O	Tbnd(SB);am:AR	D,D;R	am

TEXT ·Fn8479(SB),$96-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,64a;C-16(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),N;C	16(J),T;B	·_consts+552(SB),L;A(L)(F*1),L;C-12(M),Q;A	H,X;C-4(M),Z;A(T)(F*1),T;A	T,56a;A	L,(F)(Q*1);A	Z,(F)(X*1);A	N,J;A$9242667,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a3;I	D,$-1;Y	a4;B	32(F),H;A	64a,M;C-4(M),N;A(N)(H*1),N;A(N)(H*1),N;C-68(N),T;C-80(N),L;U(L)(H*1),Q;C-56(N),X;A(T)(H*1),Z;AE$2,Q;AC	a1;K	Z,Z;Y	a0;C-72(N),Q;A(H)(Q*1),Q;V$8,Q;W	D,D;R	br;a0:A	X,Q;A$0,(H)(Q*1);R	a5;a1:K	Z,Z;Y	a2;C-72(N),Q;A(H)(Q*1),Q;V$8,Q;W	D,D;R	bn;a2:A	X,Q;A$0,(H)(Q*1);R	a5;a3:
f
a4:A	64a,D;A	D,80(F)
f
a5:A	X,Q;A(L)(H*1),X;A(T)(H*1),Z;A(Q)(H*1),d;AE$2,X;AC	a7;I	d,Z;AF	a6;W	X,X;R	ae;a6:C-72(N),D;A	d,G;AA$4,G;V(H)(D*1),G;C	8(G),D;R	bl;a7:I	d,Z;AF	a8;W	X,X;R	ae;a8:C-72(N),D;A	d,G;AA$5,G;V(H)(D*1),G;C	8(G),D;R	aa;a9:V$32,D;aa:A	D,G;U(G)(H*1),G;K	G,G;S	ab;s	d;I	Z,d;S	a9;W	X,X;R	ae;ab:I	d,Z;AF	ac;W	X,X;R	ae;ac:C-72(N),Z;A(Z)(H*1),Z;AE$2,X;AC	ad;AA$4,d;C(d)(Z*1),X;R	ae;ad:AA$5,d;C(d)(Z*1),X;ae:K	X,X;Y	au;A	N,68a;A	T,76a;A	L,72a;B	Q,80a;A	56a,J;C-88(J),Z;A	Z,60a;R	ag;af:A	60a,Z;A	N,X;ag:A	X,M;A(H)(M*1),M;A(M)(H*1),G;B	F,D;A	Z,J;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn8474(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a3;B	32(F),H;I	D,$-1;S	ak;B	·_consts+160(SB),M;A(H)(M*1),M;K	M,M;S	a4;A	72a,M;A(M)(H*1),N;A	76a,T;A(T)(H*1),L;B	80a,Q;A(Q)(H*1),X;AE$2,N;AC	ai;I	X,L;AF	ah;A	68a,Z;R	ak;ah:A	68a,Z;C-72(Z),d;A	X,D;AA$4,D;V(H)(d*1),D;C	8(D),d;R	bj;ai:I	X,L;AF	aj;A	68a,Z;R	ak;aj:A	68a,Z;C-72(Z),d;A	X,D;AA$5,D;V(H)(d*1),D;C	8(D),d;R	b8;ak:A	72a,M;A(M)(H*1),N;A	76a,T;A(T)(H*1),L;B	80a,Q;A(Q)(H*1),X;AE$2,N;AC	am;I	X,L;AF	al;A	68a,Z;W	N,N;R	at;al:A	68a,Z;C-72(Z),d;A	X,D;AA$4,D;V(H)(d*1),D;C	8(D),d;R	b6;am:I	X,L;AF	an;A	68a,Z;W	N,N;R	at;an:A	68a,Z;C-72(Z),d;A	X,D;AA$5,D;V(H)(d*1),D;C	8(D),d;R	ap;ao:V$32,d;ap:A	d,D;U(D)(H*1),D;K	D,D;S	aq;s	X;I	L,X;S	ao;W	N,N;R	at;aq:I	X,L;AF	ar;W	N,N;R	at;ar:C-72(Z),L;A(L)(H*1),L;AE$2,N;AC	as;AA$4,X;C(X)(L*1),N;R	at;as:AA$5,X;C(X)(L*1),N;at:K	N,N;S	af;A	64a,M;au:A	56a,D;C-68(D),G;C-80(D),J;U(H)(J*1),J;C-24(D),N;A(H)(G*1),G;AE$2,J;AC	aw;K	G,G;Y	av;C-72(D),J;A(H)(J*1),J;V$8,J;W	T,T;R	b4;av:A	N,G;A$0,(H)(G*1);R	ay;aw:K	G,G;Y	ax;C-72(D),J;A(H)(J*1),J;V$8,J;W	T,T;R	b0;ax:A	N,G;A$0,(H)(G*1);ay:C-32(D),G;A	G,G;B$0,(H)(G*1);V$-64,D;A	D,D;A(H)(D*1),D
A	l1+12(FP),G
C	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1);R	a4;az:V$32,J;b0:A	J,L;U(L)(H*1),L;K	L,L;S	b1;s	T;I	G,T;S	az;R	b2;b1:A	N,G;A	T,(H)(G*1);R	ay;b2:A	G,T;R	b1;b3:V$16,J;b4:A	J,L;U(L)(H*1),L;K	L,L;S	b1;s	T;I	G,T;S	b3;R	b2;b5:V$16,d;b6:A	d,D;U(D)(H*1),D;K	D,D;S	aq;s	X;I	L,X;S	b5;W	N,N;R	at;b7:V$32,d;b8:A	d,D;U(D)(H*1),D;K	D,D;S	b9;s	X;I	L,X;S	b7;R	ak;b9:I	X,L;AC	ak;C-1(L),d;AE$2,N;AC	ba;I	X,d;Y	be;A	X,N;AA$4,X;C-72(Z),d;V(H)(d*1),X;V$24,X;s	N;R	bg;ba:I	X,d;Y	be;C-72(Z),N;A	X,d;AA$5,X;V(H)(N*1),X;C	40(X),N;C	1(d),X;R	bc;bb:V$32,N;bc:A	N,d;U(d)(H*1),d;K	d,d;S	bd;s	X;I	L,X;S	bb;R	be;bd:A	X,L;be:A	L,(H)(Q*1);R	ak;bf:V$16,X;bg:A	X,d;U(d)(H*1),d;K	d,d;S	bh;s	N;I	L,N;S	bf;R	be;bh:A	N,L;R	be;bi:V$16,d;bj:A	d,D;U(D)(H*1),D;K	D,D;S	b9;s	X;I	L,X;S	bi;R	ak;bk:V$16,D;bl:A	D,G;U(G)(H*1),G;K	G,G;S	ab;s	d;I	Z,d;S	bk;W	X,X;R	ae;bm:V$32,Q;A	d,D;bn:A	Q,d;U(d)(H*1),d;K	d,d;S	bo;C	1(D),d;I	Z,d;S	bm;R	bp;bo:A	X,Q;A	D,(H)(Q*1);R	a5;bp:A	Z,D;R	bo;bq:V$16,Q;A	d,D;br:A	Q,d;U(d)(H*1),d;K	d,d;S	bo;C	1(D),d;I	Z,d;S	bq;R	bp

TEXT ·Fn8487(SB),$72-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-32(M),H;A	H,80(D);C	16(J),N;C	28(J),T;A(T)(F*1),J;A	H,T;C-4(M),L;A(N)(F*1),N;A	N,60a;A	L,(F)(T*1);A$8391991,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a4;I	D,$-1;Y	a5;B	32(F),H;B	·_consts+560(SB),N;A(H)(N*1),N;K	N,N;S	a3;A	60a,G;C-68(G),M;C-24(G),N;A	N,N;C-80(G),T;A(T)(H*1),T;A(M)(H*1),M;A(N)(H*1),N;AE$2,T;AC	a1;I	N,M;AC	a0;C-72(G),L;A	N,Q;AA$4,Q;V(H)(L*1),Q;C	8(Q),L;R	af;a0:W	D,D;R	a6;a1:I	N,M;AC	a2;C-72(G),L;A	N,Q;AA$5,Q;V(H)(L*1),Q;C	8(Q),L;R	aa;a2:W	D,D;R	a6;a3:B	F,D;W	J,J;A$9035678,G;A	J,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
f
a5:A	56a,D;A	D,80(F)
f
a6:K	D,D;S	a7
A	l1+12(FP),D
V$8,D;A$1,(H)(D*1);R	a5;a7:A	D,G;A(G)(H*1),G;C	16(G),M;A(M)(H*1),N;A	56a,J;C-16(J),T;C-24(J),L;C-4(J),Q;C	8(G),X;B(H)(X*1),Z;A	N,(H)(T*1);B	Z,(H)(L*1);A(Q)(H*1),N;C	8(N),T;A(T)(H*1),T;C	4(N),L;A(L)(H*1),L;A	N,N;A(N)(H*1),N;A	N,(H)(X*1);V$12,G;A	L,(H)(G*1);A	T,(H)(M*1);K$65280,T;Y	a8;A	N,G;s(H)(G*1);a8:V$-24,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;S	a4;B	G,F;R	a5;a9:V$32,L;aa:A	L,Q;U(Q)(H*1),Q;K	Q,Q;S	ab;s	N;I	M,N;S	a9;W	D,D;R	a6;ab:I	N,M;AF	ac;W	D,D;R	a6;ac:V$-72,G;A(G)(H*1),G;AE$2,T;AC	ad;AA$4,N;C(N)(G*1),D;R	a6;ad:AA$5,N;C(N)(G*1),D;R	a6;ae:V$16,L;af:A	L,Q;U(Q)(H*1),Q;K	Q,Q;S	ab;s	N;I	M,N;S	ae;W	D,D;R	a6

TEXT ·Fn8525(SB),$104-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	28(J),T;A(T)(F*1),T;I	T,$1;S	a8;C	56(J),T;U(T)(F*1),T;C	48(J),L;I	T,$10;S	a0;A	L,T;A(T)(F*1),L;V$8,L;a0:C	8(L),T;U(T)(F*1),Q;I	Q,$7;Y	a1;A$9,G;A$1,F;A$6,J;R	a9;a1:
A	G,l1+12(FP)
A	L,N;A(N)(F*1),J;A	J,Q;A(Q)(F*1),X;I	X,$2;AF	a4
A	M,l2+16(FP)
A	L,72a;A	T,76a;B	N,88a;A	J,68a;B	Q,80a;B D,(j);A J,8a;O ·gcasmFwdFn13279(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	aa;B	32(G),F;A	76a,T;A$775,(F)(T*1);B	88a,L;A	D,(F)(L*1);A	68a,Q;V$4,Q;U(Q)(F*1),Q;AE$6,Q;AC	a2
A	l1+12(FP),G
A	l2+16(FP),M
A	D,N
B	m+0(FP),D
R	a5;a2:B	80a,Q;AH(F)(Q*1);U(T)(F*1),T;I	T,$7;Y	a3;B	G,D;A$9,G;A$1,F;A$6,J;A	72a,L;R	a9;a3:B	G,D
A	l1+12(FP),G
A	l2+16(FP),M
B	L,N;a4:A(F)(N*1),N;a5:C	24(N),T;A(T)(F*1),F;I	F,$1;AD	a6;A	N,J;A$309,G;W	H,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn13340(SB)
B	m+0(FP),F
I	40(F),$0;S	aa;B	32(F),D;R	a7;a6:A	N,J;A	M,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn13341(SB)
B	m+0(FP),F
I	40(F),$0;S	aa;B	32(F),D;a7:
A	l1+12(FP),G
V$8,G;A$3,(D)(G*1)
f
a8:A$1,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	aa;A$1,G;W	F,F;W	J,J;W	L,L;a9:W	M,M;A	J,H;A	L,N;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	aa
f
aa:
f

TEXT ·Fn8662(SB),$104-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),T;A	T,76a;C-32(T),L;A	L,80(D);C-8(T),L;B$1,(F)(L*1);C	28(J),Q;A(F)(Q*1),Q;C-3(Q),X;I	X,$-3;w	a4;C	56(J),X;U(X)(F*1),X;C	48(J),Z;I	X,$7;Y	a0;A$9,G;A$1,F;A$6,J;R	a5;a0:
A	G,l1+12(FP)
A	L,92a;A	Z,80a;I	Q,$1;Y	a2;C	72(J),H;U(H)(F*1),H;V$64,J;I	H,$4;S	a1;A	J,J;B(J)(F*1),J;B	J,(F)(L*1);R	a2;a1:A	J,84a;C-8(T),G;A$2,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a7;K	D,D;Y	a3;B	32(F),G;B	F,D;A	76a,T;B	G,F;a2:C-16(T),G;A	G,88a;A$23313120,(F)(G*1);B D,(j);O ·gcasmFwdFn5987(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;S	a7;B	32(G),F;A	76a,J;C-12(J),N;A	D,(F)(N*1);A	88a,N;B(N)(F*1),N;C-24(J),T;B	N,(F)(T*1);A	92a,N;B(N)(F*1),M;V$-24,J;B	G,D;A	80a,G
A	l1+12(FP),H
B D,(j);A J,8a;A G,12a;B M,16a;A H,24a;O ·gcasmFwdFn8661(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;S	a7;R	a6;a3:B	F,D;A$9,G;A$2,F;W	J,J;A	84a,Z;R	a5;a4:A$1,J;A$2,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	a7;A$1,G;W	F,F;W	J,J;W	Z,Z;a5:W	M,M;A	J,H;A	Z,N;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	a7;a6:A	76a,D;A	D,80(F)
f
a7:
f

TEXT ·Fn8720(SB),$56-8
P
B m+0(FP),D
A	80(D),G;A	G,36a;C-192(G),F;A	F,44a;B	32(D),H;A	F,80(D);A$-1,J;W	M,M;W	N,N;R	a1;a0:A	H,F;A	T,J;B	G,H;A	M,N;A	36a,G;A	40a,M;a1:I	J,$1;Y	a2;B	·_consts+576(SB),M;A(H)(M*1),M;K	M,M;Y	ac;B	·_consts+568(SB),M;C-176(G),N;A(H)(M*1),T;A	N,(H)(M*1);I	G,$180;Y	a6;C-180(G),L;C-172(G),Q;A$1,(H)(Q*1);A	N,Q;A	L,(H)(Q*1);W	N,N;R	a3;a2:A	M,T;a3:A	T,40a;K	N,N;S	a4;B	·_consts+576(SB),G;A(H)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
B	32(D),G;I	40(D),$0;S	a5;B	·_consts+576(SB),F;A(G)(F*1),J;B D,(j);A J,8a;O ·gcasmFwdFn11459(SB)
B	m+0(FP),D
B	32(D),G;I	40(D),$0;S	a5;R	ab;a4:B	·_consts+568(SB),G;A	T,(H)(G*1);B	·_consts+576(SB),G;A(H)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn11459(SB)
B	m+0(FP),D
B	32(D),G;I	40(D),$0;Y	ab;a5:B	48(D),F;I	44(D),$0;A$0,40(D);S	a9;A	44a,H;A	H,80(D);C	4(F),M;A	M,M;A	F,F;A(G)(F*1),J;C	4(J),F;A(G)(F*1),F;A(G)(M*1),M;K	F,F;Y	a8;A	36a,N;I	N,$180;Y	a8;C-180(N),T;A	J,L;A(G)(L*1),L;I	L,T;A$0,T;AI	F,T;K	T,T;S	a0;R	a7;a6:O Hp28(SB);R	af;a7:A	M,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn14365(SB)
B	m+0(FP),F
I	40(F),$0;S	aa;O Hp28(SB);R	ae;a8:O Hp28(SB);R	ad;a9:A$1,40(D);aa:
f
ab:B	·_consts+568(SB),F;A	40a,J;A	J,(G)(F*1);B	·_consts+576(SB),F;A$0,(G)(F*1);A	36a,G;ac:A	G,80(D)
f
ad:R	ad;ae:R	ae;af:R	af

TEXT ·Fn8834(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),T;A(T)(F*1),T;I	T,$1;S	a4;C	56(J),T;U(F)(T*1),T;C	48(J),L;I	T,$9;S	a3
A	G,l1+12(FP)
B	·_consts+584(SB),H;A(H)(F*1),H;A	L,N;A(N)(F*1),N;C	16(N),T;A(T)(F*1),T;I	H,T;Y	a0;B	·_consts+592(SB),H;A(H)(F*1),H;I	H,T;S	a2;a0:C	20(N),G;A(G)(F*1),G;A	G,68a;B D,(j);O ·gcasmFwdFn11185(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A	68a,J;A$14,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11214(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a6;K	D,D;Y	a1;B	F,D;A	68a,J;B D,(j);A J,8a;O ·gcasmFwdFn11188(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;W	J,J;A$2,G;A$9600687,M;A	J,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;B	32(F),D
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1)
f
a1:B	F,D;A	68a,J;W	G,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11226(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;B	32(F),G
A	l1+12(FP),H
V$8,H;K	D,D;A$3,M;A$2,N;t	N,M;A	M,(G)(H*1);B	F,D;A	68a,J;B D,(j);A J,8a;O ·gcasmFwdFn11188(SB)
B	m+0(FP),G
I	40(G),$0;S	a6
f
a2:A	L,64a;A$1,J;A$8987137,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),F;A	64a,L;a3:r	·_consts+160(SB),F;I(F),$0;A$9,F;A$1,T;t	T,F;A$14,T;A$0,M;t	M,T;A$1,G;R	a5;a4:A$1,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;W	M,M;A$1,F;W	G,G;W	T,T;W	L,L;a5:A	F,J;A	T,H;A	L,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	a6
f
a6:
f

TEXT ·Fn8835(SB),$80-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),T;A(T)(F*1),T;I	T,$1;S	a4;C	56(J),T;U(F)(T*1),T;C	48(J),L;I	T,$9;S	a3
A	G,l1+12(FP)
B	·_consts+584(SB),H;A(H)(F*1),H;A	L,N;A(N)(F*1),N;C	16(N),T;A(T)(F*1),T;I	H,T;Y	a0;B	·_consts+592(SB),H;A(H)(F*1),H;I	H,T;S	a2;a0:C	20(N),G;A(G)(F*1),G;A	G,68a;B D,(j);O ·gcasmFwdFn11185(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;A	68a,J;A$14,G;W	M,M;A	M,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11214(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a6;K	D,D;Y	a1;B	F,D;A	68a,J;B D,(j);A J,8a;O ·gcasmFwdFn11188(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;W	J,J;A$2,G;A$9600687,M;A	J,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;S	a6;B	32(F),D
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1)
f
a1:B	F,D;A	68a,J;A$1,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11226(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	a6;B	32(F),G
A	l1+12(FP),H
V$8,H;K	D,D;A$3,M;A$2,N;t	N,M;A	M,(G)(H*1);B	F,D;A	68a,J;B D,(j);A J,8a;O ·gcasmFwdFn11188(SB)
B	m+0(FP),G
I	40(G),$0;S	a6
f
a2:A	L,64a;A$1,J;A$8987137,G;W	M,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;B	32(D),F;A	64a,L;a3:r	·_consts+160(SB),F;I(F),$0;A$9,F;A$1,T;t	T,F;A$14,T;A$0,M;t	M,T;A$1,G;R	a5;a4:A$1,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	a6;W	M,M;A$1,F;W	G,G;W	T,T;W	L,L;a5:A	F,J;A	T,H;A	L,N;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	a6
f
a6:
f

TEXT ·Fn9238(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,N;v	M,H;I	H,$65536;AN	a0;O Hp28(SB);R	ad;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);C	28(J),M;A(H)(M*1),M;I	M,$1;S	a7
A	G,l1+12(FP)
C	56(J),M;U(H)(M*1),M;V$48,J;A	J,72a;I	M,$6;S	a1;A	J,M;A(M)(H*1),M;K	M,M;S	a2;W	F,F;R	a3;a1:A$1,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	aa;K	D,D;Y	a6;B	32(F),H;A	D,M;B	F,D;a2:A	M,76a;C	16(M),G;A(G)(H*1),G;A	G,68a;C	20(M),J;B D,(j);A J,8a;O ·gcasmFwdFn37997(SB);E 16a,D;A	68a,G;I	D,G;S	a5
B	m+0(FP),D
B	32(D),H
A	l1+12(FP),G
A	76a,F;a3:r	·_consts+600(SB),H;E(H),H;B	64(D),M;l	M,H;w	ac;B	56(D),M;AB$4,H;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty6(SB),J;l	N,J;S	ab;B(H),G;A	F,J;B	H,F;n$-32;O	G;n$32
B	m+0(FP),G
I	40(G),$0;S	aa;B	32(G),F;K	D,D;Y	a4
A	l1+12(FP),J
A	J,H;A	D,(F)(H*1);V$4,D;A(D)(F*1),D;V$8,J;K$64,D;A$262,D;A$6,H;t	H,D;A	D,(F)(J*1);R	a9;a4:
A	l1+12(FP),D
V$8,D;A$2,(F)(D*1);R	a9;a5:
B	m+0(FP),F
a6:B	F,D;A$9,G;A$1,F;A$16,J;A	72a,H;R	a8;a7:A$1,J;A	J,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;S	aa;A$1,G;W	F,F;W	J,J;W	H,H;a8:W	M,M;A	H,N;A	J,H;A	G,J;A	F,G;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;S	aa;B	F,G;a9:V$32,80(G)
f
aa:
f
ab:B	N,D;B	Ty1(SB),G;O	Tsig(SB);ac:O	Tbnd(SB);ad:R	ad

TEXT ·Fn9438(SB),$56-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AK	AL,(D);K	J,J;Y	a4;B	32(D),F;C	9(G),H;U(F)(H*1),H;K	H,H;Y	a4;A	J,H;A(H)(F*1),M;K	M,M;Y	a4
A	G,l1+12(FP)
B	H,40a;V$8,M;A(M)(F*1),M;K	M,M;Y	a0;A	M,N;B(F)(N*1),N;l	N,$255;AW	a3;a0:
B	D,m+0(FP)
A$4096,J;B D,(j);A J,8a;O ·gcasmFwdFn11454(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;S	a5;B	32(G),G;C	8(D),F;A$0,(G)(F*1);A	D,F;B$0,(G)(F*1);B	40a,F;A(F)(G*1),F;C	4(F),J;A(G)(J*1),H;K	H,H;S	a1;A	D,(G)(J*1);R	a2;a1:C	8(F),J;A(J)(G*1),J;V$8,J;A	D,(G)(J*1);a2:V$8,F;A	D,(G)(F*1);B	G,F;A	D,M;W	N,N
A	l1+12(FP),G
a3:A	M,D;AY	1(N),J;B	J,(F)(D*1);AA$4,N;C(N)(M*1),D;C	24(D),D;A	D,D;B$0,(F)(D*1);A	G,J;A(F)(J*1),J;C	4(G),H;A(H)(F*1),H;V$8,G;A(F)(G*1),G;A	G,(F)(D*1);C(N)(M*1),D;C	20(D),D;A	D,D;A	H,(F)(D*1);C(N)(M*1),D;C	16(D),D;A	D,D;A	J,(F)(D*1);K$65280,G;Y	a4;A	J,D;s(F)(D*1);a4:
f
a5:
f

TEXT ·Fn9530(SB),$88-16
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,56a;C-16(H),N;A	N,80(D);C	28(J),T;A(T)(F*1),T;C	24(J),L;U(F)(L*1),L;B	·_consts+608(SB),Q;A(Q)(F*1),Q;C-12(H),X;A	Q,(F)(X*1);A	N,Q;C-4(H),X;A	X,(F)(Q*1);C	16(J),F;I	L,$8;A$0,G;AI	F,G;A	T,J;A$9242667,M;A	N,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;S	a2;K	D,D;S	a6;B	32(F),G;A	56a,H;C-4(H),M;A(G)(M*1),M;A(M)(G*1),M;V$-4,M;A	M,M;A(M)(G*1),M;V$4,M;A(M)(G*1),M;K	M,M;S	a0;A$2,D;R	a5;a0:C	4(M),N;A(N)(G*1),N;K	N,N;S	a1;A$2,D;R	a5;a1:A	N,64a;C	8(M),H;A(H)(G*1),J;A	J,60a;V$27,J;k$-8,J;B	F,D;B D,(j);A J,8a;O ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:
f
a3:B	32(G),F;A	60a,M;C-1(M),H;C	16(D),N;A	H,(F)(N*1);C	8(D),N;B$0,(F)(N*1);A	D,N;B$94489280513,T;B	T,(F)(N*1);I	M,$1;Y	a4;A	D,68a;B	F,72a;C	20(D),J;B	G,D;A	64a,G;A	H,M;B D,(j);A J,8a;A G,12a;A M,16a;O Hp3(SB);A	68a,D
B	m+0(FP),G
B	72a,F;A	60a,M;a4:
A	l1+12(FP),J
A	J,H;A	D,(F)(H*1);C(M)(D*1),D;C	19(D),D;A	D,D;z$0,(F)(D*1);A	56a,H;A$262,D;B	F,M;B	G,F;B	M,G;a5:
A	l1+12(FP),J
V$8,J;A	D,(G)(J*1);R	a7;a6:A	56a,H;a7:A	H,80(F)
f

TEXT ·Fn9793(SB),$72-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,T;v	N,H;B	32(D),N;I	H,$65536;AW	aa;C-16(T),H;A	H,80(D);K	J,J;Y	a9;K	G,G;AT	SIB;U	SIB,H;K	M,M;AU	R10B;U	R10B,L;I	H,L;Y	a8;B	·_consts+616(SB),H;A(H)(N*1),H;K	H,H;S	a0;W	H,H;R	a4;a0:B	·_consts+624(SB),H;A(H)(N*1),H;K	H,H;S	a1;W	H,H;R	a4;a1:B	·_consts+632(SB),H;A(H)(N*1),H;K	H,H;S	a2;W	H,H;R	a4;a2:B	·_consts+640(SB),H;A(H)(N*1),H;K	H,H;S	a3;W	H,H;R	a4;a3:B	·_consts+648(SB),H;A(N)(H*1),H;K	H,H;AU	SIB;U	SIB,H;a4:I	H,$1;S	a7;K	G,G;Y	ad;K	M,M;Y	a6;I	M,G;w	a5;A	G,F;R	ao;a5:A$1,F;R	am;a6:W	F,F;R	am;a7:A$10,G;R	ac;a8:A$2,G;R	ac;a9:A$2,G;R	ac;aa:O Hp28(SB);ab:AR	D,D;R	ab;ac:A	T,80(D);A	G,D
A D,r0+24(FP)
f
ad:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	T,60a;C	76(J),H;A(H)(N*1),L;I	L,$1;S	ae;C	64(J),L;A(N)(L*1),L;C	68(J),Q;A(Q)(N*1),Q;I	Q,L;Y	ae;B	·_consts+648(SB),Q;r	Q,N;E(N),N;B	64(D),Q;l	Q,N;w	al;B	56(D),Q;AB$4,N;B(Q)(N*1),X;B	8(Q)(N*1),F;B	Ty5(SB),N;l	X,N;S	ak;A	H,56a;B(F),H;A$23633176,J;A	L,G;n$-32;O	H;n$32
B	m+0(FP),D
I	40(D),$0;S	ai;B	32(D),N
A	l1+12(FP),G
A	l0+8(FP),J
A	56a,H
A	l2+16(FP),M
A	60a,T;ae:C	64(J),F;B$0,(N)(F*1);K	G,G;S	af;W	G,G;R	ac;af:A(N)(H*1),F;K	F,F;S	ah;A$23633176,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn9771(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ai;K	D,D;Y	ag;A	60a,T;A	D,G;B	F,D;R	ac;ag:B	32(F),N;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	60a,T;ah:C-4(T),F;A	M,(N)(F*1);C-8(T),F;A	G,(N)(F*1);V$64,J;C-8(T),G;A$23633176,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn9741(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	aj;ai:W	D,D
A D,r0+24(FP)
f
aj:K	D,D;A$3,G;A$0,J;t	J,G;B	F,D;A	60a,T;R	ac;ak:B	X,D;B	N,J;B	Ty1(SB),G;O	Tsig(SB);al:O	Tbnd(SB);am:K	F,F;S	ad;A$1,G;R	ac;an:A	H,M;A	L,G;ao:A	G,H;U(H)(N*1),H;C-33(H),L;I	L,$26;AM	at;I	L,$3;AM	ap;I	H,$33;Y	av;I	H,$36;Y	av;R	b1;ap:I	H,$37;S	as;A	M,H;v	G,M;I	M,$3;AW	az;C	1(G),L;U(L)(N*1),L;C-48(L),Q;I	Q,$9;w	aq;C-65(L),Q;I	Q,$5;w	aq;V$-97,L;I	L,$5;AD	ay;aq:C	2(G),L;U(L)(N*1),L;C-48(L),Q;I	Q,$9;w	ar;C-65(L),Q;I	Q,$5;w	ar;V$-97,L;I	L,$5;AD	ax;ar:V$2,G;R	aw;as:I	L,$5;AN	av;R	b1;at:I	L,$57;AM	au;I	H,$61;Y	av;I	L,$30;AN	av;R	b1;au:I	H,$95;Y	av;C-97(H),L;I	L,$25;w	av;I	H,$126;S	b1;av:A	M,H;aw:C	1(G),L;I	H,L;AD	an;R	b0;ax:A	F,G;A	H,M;W	F,F;R	am;ay:A	F,G;A	H,M;W	F,F;R	am;az:A	F,G;A	H,M;W	F,F;R	am;b0:A	F,G;A	H,M;A$1,F;R	am;b1:A	F,G;W	F,F;R	am

TEXT ·Fn9804(SB),$72-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,T;v	N,H;B	32(D),N;I	H,$65536;AW	aa;C-16(T),H;A	H,80(D);K	J,J;Y	a9;K	G,G;AT	SIB;U	SIB,H;K	M,M;AU	R10B;U	R10B,L;I	H,L;Y	a8;B	·_consts+616(SB),H;A(H)(N*1),H;K	H,H;S	a0;W	H,H;R	a4;a0:B	·_consts+624(SB),H;A(H)(N*1),H;K	H,H;S	a1;W	H,H;R	a4;a1:B	·_consts+632(SB),H;A(H)(N*1),H;K	H,H;S	a2;W	H,H;R	a4;a2:B	·_consts+640(SB),H;A(H)(N*1),H;K	H,H;S	a3;W	H,H;R	a4;a3:B	·_consts+648(SB),H;A(N)(H*1),H;K	H,H;AU	SIB;U	SIB,H;a4:I	H,$1;S	a7;K	G,G;Y	ad;K	M,M;Y	a6;I	M,G;w	a5;A	G,F;R	ao;a5:A$1,F;R	am;a6:W	F,F;R	am;a7:A$10,G;R	ac;a8:A$2,G;R	ac;a9:A$2,G;R	ac;aa:O Hp28(SB);ab:AR	D,D;R	ab;ac:A	T,80(D);A	G,D
A D,r0+24(FP)
f
ad:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	T,60a;C	76(J),H;A(H)(N*1),L;I	L,$1;S	ae;C	56(J),L;A(N)(L*1),L;C	60(J),Q;A(Q)(N*1),Q;I	Q,L;Y	ae;B	·_consts+648(SB),Q;r	Q,N;E(N),N;B	64(D),Q;l	Q,N;w	al;B	56(D),Q;AB$4,N;B(Q)(N*1),X;B	8(Q)(N*1),F;B	Ty5(SB),N;l	X,N;S	ak;A	H,56a;B(F),H;A$23633176,J;A	L,G;n$-32;O	H;n$32
B	m+0(FP),D
I	40(D),$0;S	ai;B	32(D),N
A	l1+12(FP),G
A	l0+8(FP),J
A	56a,H
A	l2+16(FP),M
A	60a,T;ae:C	56(J),F;B$0,(N)(F*1);K	G,G;S	af;W	G,G;R	ac;af:A(N)(H*1),F;K	F,F;S	ah;A$23633176,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn9771(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;S	ai;K	D,D;Y	ag;A	60a,T;A	D,G;B	F,D;R	ac;ag:B	32(F),N;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	60a,T;ah:C-4(T),F;A	M,(N)(F*1);C-8(T),F;A	G,(N)(F*1);V$56,J;C-8(T),G;A$23633176,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn9741(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	aj;ai:W	D,D
A D,r0+24(FP)
f
aj:K	D,D;A$3,G;A$0,J;t	J,G;B	F,D;A	60a,T;R	ac;ak:B	X,D;B	N,J;B	Ty1(SB),G;O	Tsig(SB);al:O	Tbnd(SB);am:K	F,F;S	ad;A$1,G;R	ac;an:A	H,M;A	L,G;ao:A	G,H;U(H)(N*1),H;C-33(H),L;I	L,$26;AM	at;I	L,$3;AM	ap;I	H,$33;Y	av;I	H,$36;Y	av;R	b1;ap:I	H,$37;S	as;A	M,H;v	G,M;I	M,$3;AW	az;C	1(G),L;U(L)(N*1),L;C-48(L),Q;I	Q,$9;w	aq;C-65(L),Q;I	Q,$5;w	aq;V$-97,L;I	L,$5;AD	ay;aq:C	2(G),L;U(L)(N*1),L;C-48(L),Q;I	Q,$9;w	ar;C-65(L),Q;I	Q,$5;w	ar;V$-97,L;I	L,$5;AD	ax;ar:V$2,G;R	aw;as:I	L,$5;AN	av;R	b1;at:I	L,$57;AM	au;I	H,$61;Y	av;I	L,$30;AN	av;R	b1;au:I	H,$95;Y	av;C-97(H),L;I	L,$25;w	av;I	H,$126;S	b1;av:A	M,H;aw:C	1(G),L;I	H,L;AD	an;R	b0;ax:A	F,G;A	H,M;W	F,F;R	am;ay:A	F,G;A	H,M;W	F,F;R	am;az:A	F,G;A	H,M;W	F,F;R	am;b0:A	F,G;A	H,M;A$1,F;R	am;b1:A	F,G;W	F,F;R	am

TEXT ·Fn9805(SB),$0-20
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AK	AL,(D);K	J,J;Y	a3;I	G,J;w	a2;B	32(D),F;A	J,H;U(H)(F*1),H;C-65(H),M;I	M,$25;w	a0;V$-97,H;I	H,$25;AD	a1;a0:s	J;I	G,J;AD	a5;A$1,D;R	a4;a1:W	D,D;R	a4;a2:W	D,D;R	a4;a3:W	D,D;a4:
A D,r0+16(FP)
f
a5:A	J,H;U(H)(F*1),H;C-43(H),M;I	M,$3;AM	a6;I	H,$43;Y	a7;I	M,$2;AN	a7;R	a8;a6:C-48(H),M;I	M,$9;w	a7;C-65(H),M;I	M,$25;w	a7;V$-97,H;I	H,$25;AD	a8;a7:s	J;I	G,J;S	a5;A$1,D;R	a4;a8:W	D,D;R	a4

TEXT ·Fn9979(SB),$96-28
P
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),G;A	G,76a;C-32(G),F;A	F,68a;V$-4,G;r	32(D),G;A	F,80(D);A	J,(G);A$20,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D;A	D,64a
B	m+0(FP),G
B	32(G),F;C	16(D),H;z$0,(F)(H*1);C	8(D),H;B$4294967296,M;B	M,(F)(H*1);A	D,H;B$0,(F)(H*1);B	G,D;A$36,J;B D,(j);A J,8a;O ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;C	24(D),H;A$1,(F)(H*1);C	12(D),M;A$0,(F)(M*1);C	16(D),M;B$0,(F)(M*1);B	·_consts+656(SB),M;A(M)(F*1),M;A	D,N;A	M,(F)(N*1);B	·_consts+664(SB),T;A(T)(F*1),T;C	4(D),L;A	T,(F)(L*1);B	·_consts+672(SB),Q;A(Q)(F*1),Q;C	8(D),X;A	Q,(F)(X*1);I	M,$-1;S	a0;A$2147483647,J;R	a1;a0:K	M,M;AM	a2;W	J,J;a1:A	J,(F)(N*1);a2:I	T,$-1;S	a3;A$2147483647,J;R	a4;a3:K	T,T;AM	a5;W	J,J;a4:A	J,(F)(L*1);a5:A	D,72a;A	H,84a;I	Q,$-1;S	a6;A$1023,J;R	a9;a6:I	Q,$1023;AO	a7;A$1023,J;R	a9;a7:K	Q,Q;AO	a8;A	Q,J;R	aa;a8:W	J,J;a9:A	J,(F)(X*1);aa:s	J;B	G,D;A$16,G;B D,(j);A J,8a;A G,12a;O ·gcasmFwdFn38024(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	72a,T;C	32(T),M;A$0,(H)(M*1);C	28(T),M;A	M,80a;A	D,(H)(M*1)
A	l2+16(FP),N
K	N,N;S	ab;A	84a,L;A(L)(H*1),L;K	L,L;Y	ab;B	·_consts+680(SB),L;A(L)(H*1),L;K	L,L;S	ad;B	·_consts+48(SB),L;A(H)(L*1),L;K	L,L;S	an;W	L,L;R	ad;ab:A	76a,J;V$-4,J;B	F,D;A	64a,G
A	l1+12(FP),M
A$1,H;B D,(j);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A T,28a;O ·gcasmFwdFn9980(SB)
B	m+0(FP),D
I	40(D),$0;S	ac;B	32(D),G;A	80a,F;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	72a,J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB);A	76a,G
B	m+0(FP),F
A	G,80(F);A	64a,D
A D,r0+24(FP)
f
ac:W	D,D
A D,r0+24(FP)
f
ad:A	76a,J;V$-8,J;B	F,D;A$8869252,G;A	L,M;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn9866(SB)
B	m+0(FP),D
I	40(D),$0;S	ac;B	32(D),F;A	76a,H;C-8(H),N;A	N,84a;B	·_consts+688(SB),T;B(F)(T*1),T;A(N)(F*1),L;l	T,$-1;S	ae;B	·_consts+48(SB),T;A(F)(T*1),T;K	T,T;S	ag;W	G,G;R	af;ae:C-12(H),N;A	N,N;C-16(H),Q;A	Q,Q;C-20(H),X;C-24(H),Z;V$-28,H;A	68a,M;A	M,d;B	d,G
A	l1+12(FP),d
I	d,$1;A$9844351,d;A	H,J;A$8783828,H;AI	H,d;A	d,(F)(N*1);A	T,(F)(Q*1);A$9844351,H;A$8783834,N;AI	N,H;A	H,(F)(X*1);A	d,(F)(Z*1);A	L,(F)(J*1);A	H,(F)(G*1);A	64a,J;A$9792223,G;B D,(j);A J,8a;A G,12a;A M,16a;O ·gcasmFwdFn9948(SB)
B	m+0(FP),D
I	40(D),$0;S	ac;B	32(D),G;A	84a,F;A(F)(G*1),J;B D,(j);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
A	l2+16(FP),N
A	72a,T;R	ab;af:A	G,T;R	ae;ag:C	12(T),Q;A(Q)(F*1),Q;K	Q,Q;Y	ah;A	Q,X;U(X)(F*1),X;I	X,$1;S	ai;ah:V$32,T;A(T)(F*1),T;K	T,T;S	ag;R	am;ai:A	T,T;A(T)(F*1),T;K	T,T;S	aj;V$68,Q;A(Q)(F*1),Q;V$20,Q;A(Q)(F*1),T;R	ae;aj:B	·_consts+160(SB),Q;A(Q)(F*1),Q;K	Q,Q;Y	ak;C	24(T),Q;U(Q)(F*1),Q;I	Q,$149;S	ak;C	20(T),Q;A(Q)(F*1),Q;K	Q,Q;S	ak;B	·_consts+696(SB),Q;A(Q)(F*1),Q;K	Q,Q;S	al;ak:V$20,T;A(F)(T*1),G;R	af;al:V$20,Q;A(Q)(F*1),T;R	ae;am:W	G,G;R	af;an:C	12(L),Q;A(Q)(H*1),Q;K	Q,Q;Y	ao;A	Q,X;U(X)(H*1),X;I	X,$1;S	ap;ao:V$32,L;A(L)(H*1),L;K	L,L;S	an;R	aq;ap:V$104,Q;A(Q)(H*1),L;R	ad;aq:W	L,L;R	ad

DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4000000000000000+0(SB)/8,$0x4000000000000000
GLOBL ·gcf64_4000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4018000000000000+0(SB)/8,$0x4018000000000000
GLOBL ·gcf64_4018000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4010000000000000+0(SB)/8,$0x4010000000000000
GLOBL ·gcf64_4010000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc5555560000000+0(SB)/8,$0x3fc5555560000000
GLOBL ·gcf64_3fc5555560000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_3f900000+0(SB)/4,$0x3f900000
GLOBL ·gcf32_3f900000(SB),RODATA|NOPTR,$4
DATA ·gcf64_43846a3eddf8cd80+0(SB)/8,$0x43846a3eddf8cd80
GLOBL ·gcf64_43846a3eddf8cd80(SB),RODATA|NOPTR,$8
DATA ·gcf64_c384763b62073280+0(SB)/8,$0xc384763b62073280
GLOBL ·gcf64_c384763b62073280(SB),RODATA|NOPTR,$8
TEXT ·Fn12307_jtpc(SB),NOSPLIT,$0-8
AY ·Fn12307(SB),D
B D,ret+0(FP)
f
TEXT ·Fn15934_jtpc(SB),NOSPLIT,$0-8
AY ·Fn15934(SB),D
B D,ret+0(FP)
f
TEXT ·Fn2802_jtpc(SB),NOSPLIT,$0-8
AY ·Fn2802(SB),D
B D,ret+0(FP)
f
TEXT ·Fn2828_jtpc(SB),NOSPLIT,$0-8
AY ·Fn2828(SB),D
B D,ret+0(FP)
f
TEXT ·Fn2830_jtpc(SB),NOSPLIT,$0-8
AY ·Fn2830(SB),D
B D,ret+0(FP)
f
TEXT ·Fn36570_jtpc(SB),NOSPLIT,$0-8
AY ·Fn36570(SB),D
B D,ret+0(FP)
f
