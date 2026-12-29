//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp10 ·gcasmH10
#define Hp126 ·gcasmH126
#define Hp3 ·gcasmH3
#define Hp32 ·gcasmH32
#define Popcnt runtime·x86HasPOPCNT
#define Tbnd ·gcasmTrapBounds
#define Tdiv ·gcasmTrapDivZero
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
#define K R10
#define L TESTL
#define M R8
#define N DI
#define O R11
#define P MOVBLZX
#define Q NO_LOCAL_POINTERS
#define R R9
#define S CALL
#define T R12
#define U XORL
#define V JNE
#define W ADDL
#define X JMP
#define Y R13
#define Z JEQ
#define c R15
#define d RET
#define f SP
#define g CMPQ
#define j ANDL
#define k MOVWLZX
#define l SHRL
#define n ADDQ
#define q ADJSP
#define r MOVSD
#define s CMOVLNE
#define t MOVB
#define u SUBL
#define v INCL
#define w SHLQ
#define y SHLL
#define z JLS
#define AA BYTE
#define AB UCOMISD
#define AC ORL
#define AD MOVWQSX
#define AE BTL
#define AF JCC
#define AG ADDSD
#define AH JCS
#define AI XORPS
#define AJ JGE
#define AK DECL
#define AM MULSD
#define AN CVTSQ2SD
#define AO JHI
#define AP MOVBQSX
#define AQ SETEQ
#define AR JGT
#define AS LEAQ
#define AT JLE
#define AU SARL
#define AV MOVUPS
#define AW CMOVLEQ
#define AY TESTQ
#define AZ TESTB
#define Aa NOTL
#define Ac MOVW
#define Ad XCHGL
#define Af CVTSL2SD
#define Ag CMOVLGT
#define Ah IMULL
#define Aj LONG
#define Ak IMUL3L
#define Al JLT
#define Am SHRQ
#define An NEGL
#define Aq SETNE
#define Ar SQRTSD
#define As CMOVLLT
#define At IMULQ
#define Au CVTTSD2SL
#define Av CMOVLCS
#define Aw DIVSD
#define Ay IMUL3Q
#define Az SETHI
#define BA SUBSD
#define BB CMOVLLE
#define BC ROLL
#define BD CMOVLHI
#define BE BTRQ
#define BF SUBQ
#define BG ORQ
#define BH XORQ
#define BI CMOVLCC
#define BJ CMOVLGE
#define BK MOVSS
#define BM MULQ
#define BN SARQ
#define BO CMOVQCS
#define BQ SETCS
TEXT ·Fn10011(SB),$208-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	80(D),M;C-16(M),R;A	R,80(D);A	G,R;C-4(M),K;C	12(N),O;A(R)(F*1),H;A$0,(F)(K*1);P(O)(F*1),R;L	R,R;V	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,l2+16(FP)
B	F,176a;A	M,120a;A	H,92a;A	O,164a;C	8(H),R;A	R,160a;A(R)(F*1),K;C	8(K),T;A(T)(F*1),T;A	T,84a;A	K,K;A(K)(F*1),K;L	T,T;Z	a1;L	K,K;V	a0;A$5381,c;X	ax;a0:A	T,G;A$5381,Y;X	aw;a1:A	J,K;C	12(J),Y;A(F)(Y*1),Y;A(F)(K*1),K;L	Y,Y;V	a2;A	K,108a;A	Y,104a;S ·gcasmH0(SB);A	104a,D;L	D,D;B	176a,F
A	l0+8(FP),J
A	92a,H
A	l2+16(FP),N
A	120a,M;A	160a,R;A	108a,K;A	164a,O;A	84a,T;A	D,Y
B	m+0(FP),D
a2:Z	au;B	D,G;A$-1237862857,D;B	F,c;U	F,F;DIVL	Y;C(K)(F*4),F;U	D,D;U	K,K;X	a4;a3:A	M,80(D)
d
a4:A	F,F;A(c)(F*1),F;A(F)(c*1),F;L	F,F;Z	a5;A	D,72a;A	K,64a;X	ao;a5:U	D,D;a6:L	D,D;Z	al;B	G,D;A$9581404,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D;A	D,76a
B	m+0(FP),D
A$20,J;B D,(f);A J,8a;S ·gcasmFwdFn38022(SB);E 16a,D;A	D,96a
B	m+0(FP),G
B	32(G),F;C	16(D),H;t$0,(F)(H*1);C	12(D),H;A	H,156a;A$1,(F)(H*1);A	76a,J;C	1(J),H;C	4(D),N;A	N,152a;A	H,(F)(N*1);A	D,N;B	N,168a;A	J,(F)(N*1);B	G,D;A	H,J;B D,(f);A J,8a;S ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	96a,H;C	8(H),N;A	N,148a;A	D,(F)(N*1);A	76a,M;L	M,M;Z	a7;A	D,56a;B	F,192a;A	D,J;A	M,N;B	G,D;A$9581404,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	56a,D
B	m+0(FP),G
B	192a,F;A	96a,H;A	148a,N;A	76a,M;a7:W	D,M;A	M,M;t$0,(F)(M*1);A	160a,M;A(F)(M*1),M;C	8(M),R;A	M,M;A	152a,K;A(K)(F*1),O;A(R)(F*1),R;A	R,100a;A(M)(F*1),M;A	M,88a;L	O,O;Z	a8;B	168a,T;A(F)(T*1),Y;L	Y,Y;Z	a8;C-1(O),c;C(Y)(M*1),D;I	c,D;AF	aa;a8:A(N)(F*1),J;C(O)(M*1),F;C	1024(F),F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn38025(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	148a,N;A	D,(H)(N*1);A	152a,M;A(M)(H*1),R;A	88a,K;C(R)(K*1),R;C	1024(R),R;A	R,(H)(M*1);B	168a,R;A(R)(H*1),O;L	O,O;Z	a9;B	F,G;A	K,M;A	100a,R;A	152a,K;B	168a,T;B	H,F;A	O,Y;A	96a,H;X	ab;a9:A	D,O;t$0,(H)(O*1);B	F,G;A	K,M;A	100a,R;A	152a,K;B	168a,T;B	H,F;U	Y,Y;A	96a,H;X	ab;aa:A(N)(F*1),D;ab:L	M,M;Z	ac;B	F,184a;C(D)(Y*1),J;B	G,D;A	R,G;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
B	m+0(FP),G
B	184a,F;A	96a,H;A	148a,N;A	88a,M;A	152a,K;B	168a,T;ac:A(F)(N*1),R;W(F)(T*1),R;W	M,R;A	R,R;t$0,(F)(R*1);A(F)(T*1),R;C(R)(M*1),O;A	O,(F)(T*1);A(F)(K*1),Y;L	Y,Y;Z	ad;L	O,O;Z	ad;C-1(Y),c;C(R)(M*1),M;C	1(M),M;I	M,c;z	af;ad:A(F)(N*1),J;C	1025(Y),F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn38025(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	148a,N;A	D,(H)(N*1);A	152a,M;W$1025,(H)(M*1);B	168a,M;A(M)(H*1),R;L	R,R;Z	ae;B	F,G;B	H,F;A	R,O;X	ag;ae:A	D,R;t$0,(H)(R*1);B	F,G;B	H,F;U	O,O;X	ag;af:A(F)(N*1),D;ag:B	F,176a;C(D)(O*1),J;B	G,D;A$9582284,G;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	148a,F;B	176a,H;A(H)(F*1),M;B	168a,R;W(H)(R*1),M;v	M;A	M,M;t$0,(H)(M*1);v(H)(R*1)
A	l2+16(FP),M
A	M,R;A$17,(H)(R*1);C	32(M),R;A(R)(H*1),R;C	4(M),K;A	R,(H)(K*1);W$8,M;A	M,160a;A(M)(H*1),J;A(H)(F*1),H;A	H,128a;L	J,J;Z	ah
B	m+0(FP),D
B D,(f);A J,8a;S ·gcasmFwdFn38023(SB);A	128a,H;ah:
B	m+0(FP),D
A	H,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D;A	D,124a;C	1(D),J;A	J,144a
B	m+0(FP),D
B D,(f);A J,8a;S ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	ai;A	124a,H;I	H,$-1;Z	ai;A	D,140a;B	F,176a;A	D,J;A	144a,N;B	G,D;A	128a,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	140a,D
B	m+0(FP),G
B	176a,F;ai:A	164a,H;t$1,(F)(H*1);A	160a,H;A	D,(F)(H*1);A	156a,H;A(H)(F*1),N;C-1(N),M;A	M,(F)(H*1);I	N,$1;V	ak;A	148a,H;A(H)(F*1),J;L	J,J;Z	aj;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),G
aj:B	G,D;A	96a,J;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),G
ak:B	G,D;A	120a,M;X	a3;al:C	4(H),F;v(c)(F*1);A(c)(R*1),F;C	8(F),M;A(c)(M*1),M;A	F,F;A(c)(F*1),N;B	G,D;A	M,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn9887(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	am;B	F,D;A	120a,M;X	a3;am:
d
an:A	164a,O;ao:A	F,Y;A(c)(Y*1),Y;C	12(Y),O;A(O)(c*1),O;L	T,T;V	ap;L	O,O;Z	ar;C	4(Y),O;A(c)(O*1),O;I	O,D;V	ar;X	at;ap:I	O,$1;Z	ar;C	8(Y),O;A(c)(O*1),O;I	O,K;V	ar;A	Y,80a;A	D,O;P(O)(c*1),O;C	4(Y),N;A(c)(N*1),N;A	N,Y;P(Y)(c*1),Y;I	Y,O;Z	aq
A	l2+16(FP),N
X	ar;aq:A	F,60a;A	D,J;B	G,D;A	N,G;A	K,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	as;A	72a,D;B	F,G;A	60a,F
A	l0+8(FP),J
A	l2+16(FP),N
A	120a,M;A	160a,R;A	64a,K;A	84a,T;B	H,c;A	92a,H;ar:W$8,F;A(F)(c*1),F;L	F,F;V	an;A	164a,O;U	D,D;X	a6;as:B	F,G
A	l0+8(FP),J
A	l2+16(FP),N
A	120a,M;A	160a,R;A	80a,Y;B	H,c;A	92a,H;at:A	Y,F;A(c)(F*1),F;C-4(M),K;A	K,K;A	F,(c)(K*1);A	164a,O;A$1,D;X	a6;au:S	Tdiv(SB);av:A	O,T;A	c,Y;A	164a,O;aw:A	Y,136a;A	T,c;n	F,c;AP(c),c;y$2,Y;A	136a,O;C(O)(Y*8),O;U	O,c;C	1(T),O;C(K)(G*1),T;I	O,T;AH	av;A	164a,O;A	G,T;ax:A	J,Y;C	12(J),G;A(F)(G*1),G;A(F)(Y*1),Y;L	G,G;V	ay;A	K,68a;A	Y,116a;A	G,112a;A	c,132a;S ·gcasmH0(SB);A	112a,D;L	D,D;A	D,G;B	176a,F
A	l0+8(FP),J
A	92a,H
A	l2+16(FP),N
A	120a,M;A	160a,R;A	68a,K;A	164a,O;A	84a,T;A	116a,Y;A	132a,c
B	m+0(FP),D
ay:Z	az;A	c,D;B	F,c;U	F,F;DIVL	G;C(Y)(F*4),F
B	m+0(FP),G
A	T,D;X	a4;az:S	Tdiv(SB);Ad	D,D

TEXT ·Fn10153(SB),$96-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;A	F,64a;C-16(F),H;B	32(D),M;A	H,80(D);L	G,G;V	a9;B	·_consts+448(SB),G;B(M)(G*1),G;DECQ	G;g	G,$1;AO	a3;I	G,$1;V	a0;A$23640272,G;X	a4;a0:B	·_consts+456(SB),G;A(M)(G*1),G;I	G,$-1;V	a1;A$1,J;B D,(f);A J,8a;S ·gcasmFwdFn14071(SB);E 16a,D
B	m+0(FP),G
B	32(G),M;B	·_consts+456(SB),F;A	D,(M)(F*1);A	64a,F
A	l0+8(FP),J
A	D,G
B	m+0(FP),D
a1:L	G,G;Z	a2;A$23640272,G;X	a4;a2:B	·_consts+448(SB),G;B(M)(G*1),G;g	G,$2;V	a3;A$23640272,G;X	a4;a3:A$23640368,G;a4:A	G,52a;A	G,G;A(M)(G*1),J;A	J,48a;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),H
C	4(H),N;A	N,76a;A(N)(F*1),M;L	M,M;Z	a5;A	H,R;A(R)(F*1),R;L	R,R;Z	a5;C-1(M),K;C(D)(R*1),O;I	K,O;AF	a6;a5:W$8,H;A	H,72a;A(F)(H*1),J;C(M)(D*1),F;C	1024(F),F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn38025(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	72a,N;A	D,(H)(N*1);A	76a,N;A(N)(H*1),M;A	60a,R;C(M)(R*1),M;C	1024(M),M;A	M,(H)(N*1)
A	l0+8(FP),N
A	N,M;A(M)(H*1),M;L	M,M;V	a7;A	D,M;t$0,(H)(M*1);U	M,M;X	a7;a6:C	8(H),M;A(F)(M*1),M;A	H,N;B	F,H;A	M,D;B	G,F;A	R,M;A	60a,R;a7:L	R,R;Z	a8;B	H,80a;C(D)(M*1),J;B	F,D;A	48a,G;A	R,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
B	m+0(FP),F
B	80a,H
A	l0+8(FP),N
A	60a,R;a8:C	8(N),G;A(H)(G*1),G;A	N,M;W(H)(M*1),G;W	R,G;A	G,G;t$0,(H)(G*1);W	R,(H)(M*1);B	·_consts+464(SB),G;P(H)(G*1),G;I	G,$1;V	ag;A	52a,G;W$40,G;X	ab;a9:A	H,R;A	N,(M)(R*1);B	·_consts+464(SB),R;P(M)(R*1),R;W$-12,F;L	R,R;A$9844351,R;A$8783619,K;s	K,R;A	R,(M)(F*1);A$9790515,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn9948(SB)
B	m+0(FP),D
I	40(D),$0;V	ah;B	32(D),G;B	·_consts+464(SB),F;P(G)(F*1),F;L	F,F;V	aa;B	D,F;X	ag;aa:B	D,F;B	G,H;A$23640224,G;ab:A	G,G;A(H)(G*1),J;A	J,68a;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D;A	D,56a
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),H
C	4(H),N;A	N,76a;A(N)(F*1),M;L	M,M;Z	ac;A	H,R;A(R)(F*1),R;L	R,R;Z	ac;C-1(M),K;C(D)(R*1),O;I	K,O;AF	ad;ac:C(M)(D*1),N;C	1024(N),N;W$8,H;A	H,72a;A(F)(H*1),J;B	G,D;A	N,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn38025(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	72a,N;A	D,(H)(N*1);A	76a,N;A(N)(H*1),M;A	56a,R;C(M)(R*1),M;C	1024(M),M;A	M,(H)(N*1)
A	l0+8(FP),N
A	N,M;A(M)(H*1),M;L	M,M;V	ae;A	D,M;t$0,(H)(M*1);U	M,M;X	ae;ad:C	8(H),M;A(F)(M*1),M;A	H,N;B	F,H;A	M,D;B	G,F;A	R,M;A	56a,R;ae:L	R,R;Z	af;B	H,80a;C(D)(M*1),J;B	F,D;A	68a,G;A	R,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
B	m+0(FP),F
B	80a,H
A	l0+8(FP),N
A	56a,R;af:C	8(N),D;A(H)(D*1),D;A	N,G;W(H)(G*1),D;W	R,D;A	D,D;t$0,(H)(D*1);W	R,(H)(G*1);ag:A	64a,D;A	D,80(F)
d
ah:
d

TEXT ·Fn10203(SB),$88-12
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),G;A	96(D),F;A	G,H;u	F,G;I	G,$65536;AJ	a0;S Hp10(SB);X	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,60a;C-64(H),G;A	G,56a;A	G,80(D);B D,(f);S ·Fn9959(SB);B 8a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	D,64a;B	32(G),F;B	·_consts+472(SB),H;B(F)(H*1),H;BF	H,D;AY	D,D;Al	a1;AI	X0,X0;AN	D,X0;X	a2;a1:B	D,H;j$1,D;Am$1,H;BG	D,H;AI	X0,X0;AN	H,X0;AG	X0,X0;a2:A	60a,H;C-16(H),N;W$-16,H;r	·gcf64_41cdcd6500000000(SB),X1;Aw	X1,X0;r	X0,(F)(N*1);B	G,D;A$9608831,J;A	H,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn9949(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;A	D,52a;B	32(F),H
A	l0+8(FP),M
A	M,M;B	M,72a;A(M)(H*1),J;A	60a,N;C-32(N),M;A	D,(H)(M*1);W$-32,N;B	F,D;A$8635152,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn9881(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A	52a,J;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	72a,F;A(G)(F*1),J;B	·_consts+480(SB),F;A(F)(G*1),F;W$8,F;A	F,F;A(F)(G*1),F;A	60a,N;C-48(N),H;A	F,(G)(H*1);W$-48,N;A$8438779,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn9881(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;B	72a,H;A(H)(F*1),J;A$9843598,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn9881(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	64a,J;B D,(f);B J,8a;S ·gcasmFwdFn9960(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;A	D,48a;B	32(G),F;B	72a,H;A(H)(F*1),J;A	56a,N;A	N,H;A	D,(F)(H*1);B	G,D;A$9836926,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn9881(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A	48a,J;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	72a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn9882(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:A	60a,D;A	D,80(G)
d
a5:X	a5

TEXT ·Fn10282(SB),$128-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
A	80(D),F;A	F,84a;C-16(F),M;A	M,76a;B	32(D),R;A	M,80(D);L	H,H;Z	a3;A	H,K;A(K)(R*1),O;I	O,$28085400;Z	a2;B	K,112a;C	8(G),O;B(R)(O*1),T;AY	T,T;V	a0;A	O,92a;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),R;A	92a,G;B(G)(R*1),T
A	l1+12(FP),G
A	84a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),N
A	76a,M;B	112a,K;a0:B	·_consts+488(SB),O;A(R)(O*1),O;B	·_consts+496(SB),Y;A(R)(Y*1),Y;AC	T,Y;C(O)(Y*4),Y;A	Y,Y;A(Y)(R*1),Y;I	Y,$-1;Z	a1;C(O)(Y*1),c;C	24(c),c;A	c,c;A(c)(R*1),c;W	O,Y;I	G,c;Z	al;A	O,64a;B	T,104a;X	an;a1:U	O,O;X	ak;a2:C	4(H),K;A(K)(R*1),R;L	R,R;Z	a7;X	aa;a3:C	8(G),K;B(R)(K*1),O;AY	O,O;V	a4;A	K,92a;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),R;A	92a,G;B(G)(R*1),O
A	l1+12(FP),G
A	84a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),N
A	76a,M;a4:B	·_consts+488(SB),K;A(R)(K*1),K;B	·_consts+496(SB),T;A(R)(T*1),T;AC	O,T;C(K)(T*4),T;A	T,T;A(T)(R*1),T;I	T,$-1;Z	a5;C(K)(T*1),Y;C	24(Y),Y;A	Y,Y;A(Y)(R*1),Y;W	K,T;I	G,Y;Z	ae;A	K,60a;B	O,96a;X	af;a5:U	K,K;a6:L	K,K;Z	a7;A	K,H;A(R)(H*1),R;X	aa;a7:B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn13588(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;a8:A	84a,G;A	G,80(F)
A D,r0+24(FP)
d
a9:U	D,D
A D,r0+24(FP)
d
aa:I	N,$2;V	ab;B	D,F;A$1,D;X	a8;ab:W$-16,J;A	R,G;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn10325(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;I	D,$-1;V	ac;U	D,D;X	a8;ac:
A	l2+16(FP),G
I	G,$1;V	ad;B	F,D;A	76a,J;B D,(f);A J,8a;S ·gcasmFwdFn13668(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a9;A	D,80a;B	G,D;A	76a,J;B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	G,F;A	80a,D;X	a8;ad:B	32(F),G;A	84a,H;W$-8,H;P(G)(H*1),G;A	G,88a;B	F,D;A	76a,J;B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;A	88a,J;I	J,$1;Aq	BL;P	BL,D;B	G,F;X	a8;ae:A	T,K;X	a6;af:C	16(T),c;B(R)(c*1),c;g	c,O;V	ah;L	Y,Y;Z	ah;C	16(Y),c;A(R)(c*1),c;C	16(G),M;A(R)(M*1),M;I	M,c;Z	ag;A	76a,M;X	ah;ag:A	T,68a;C	20(Y),J;W$20,G;A	c,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	aj;B	F,D
A	l1+12(FP),G
A	84a,F
A	l0+8(FP),J
A	l2+16(FP),N
A	76a,M;A	60a,K;B	96a,O;A	68a,T;B	H,R
A	l3+20(FP),H
ah:W$12,T;A(T)(R*1),T;I	T,$-1;Z	ai;C(T)(K*1),Y;C	24(Y),Y;A	Y,Y;A(R)(Y*1),Y;W	K,T;I	G,Y;V	af;X	ae;ai:U	K,K;X	a6;aj:B	F,D
A	l1+12(FP),G
A	84a,F
A	l0+8(FP),J
A	l2+16(FP),N
A	76a,M;B	H,R;A	68a,T
A	l3+20(FP),H
X	ae;ak:L	O,O;Z	a7;A	O,O;A(R)(O*1),O;W$4,H;A	O,(R)(H*1);A$28085400,(R)(K*1);A	O,R;X	aa;al:A	Y,O;X	ak;am:A	Y,c;A	M,Y;A	76a,M;an:C	16(Y),M;B(R)(M*1),M;g	M,T;V	ap;L	c,c;Z	ap;C	16(c),M;A(R)(M*1),M;C	16(G),F;A(R)(F*1),F;I	F,M;Z	ao;A	84a,F;X	ap;ao:A	Y,72a;C	20(c),J;W$20,G;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	ar;B	F,D
A	l1+12(FP),G
A	84a,F
A	l0+8(FP),J
A	l2+16(FP),N
B	112a,K;A	64a,O;B	104a,T;A	72a,Y;B	H,R
A	l3+20(FP),H
ap:C	12(Y),M;A(M)(R*1),M;I	M,$-1;Z	aq;C(M)(O*1),Y;C	24(Y),Y;A	Y,Y;A(R)(Y*1),Y;W	O,M;I	G,Y;V	am;A	M,Y;A	76a,M;X	al;aq:A	76a,M;U	O,O;X	ak;ar:B	F,D
A	l1+12(FP),G
A	84a,F
A	l0+8(FP),J
A	l2+16(FP),N
A	76a,M;B	112a,K;B	H,R;A	72a,Y
A	l3+20(FP),H
X	al

TEXT ·Fn10380(SB),$56-12
Q
B m+0(FP),D
E l0+8(FP),J
AZ	AL,(D);B D,(f);A J,8a;S ·gcasmFwdFn13600(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G
A	l0+8(FP),J
C-52(J),F;A	F,F;A(F)(G*1),G;L	G,G;Z	a0;B	F,40a;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;B	40a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11459(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),J
a0:W$-24,J;B D,(f);A J,8a;S ·gcasmFwdFn1857(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),G
C-56(G),F;B	32(D),H;A	F,F;A(F)(H*1),J;L	J,J;Z	a2;B	F,40a;C	168(J),N;A(H)(N*1),M;L	M,M;Z	a1;A$0,(H)(N*1);a1:B D,(f);A J,8a;S ·gcasmFwdFn37085(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H;B	40a,G;A$0,(H)(G*1)
A	l0+8(FP),G
a2:C-12(G),F;A	F,F;A(H)(F*1),J;L	J,J;Z	a3;B	F,40a;B D,(f);A J,8a;S ·gcasmFwdFn446(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;B	40a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H
A	l0+8(FP),G
a3:C-40(G),F;A	F,F;A(H)(F*1),J;L	J,J;Z	a4;B D,(f);A J,8a;S ·gcasmFwdFn416(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H
A	l0+8(FP),G
a4:W$-8,G;A	G,G;A(G)(H*1),J;L	J,J;Z	a6;C	4(J),G;A(G)(H*1),G;AE$6,G;AH	a6;A	J,F;A(F)(H*1),N;C-1(N),M;A	M,(H)(F*1);I	N,$1;V	a6;AE$7,G;AH	a7;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:
d
a6:
d
a7:B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
d

TEXT ·Fn10384(SB),$88-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
A	80(D),F;A	F,76a;C-16(F),R;B	32(D),K;A	R,80(D);L	N,N;Z	a2;I	N,$3;Z	a2;C	16(G),O;A(O)(K*1),O;I	O,$15;V	a0;C	20(G),O;B(K)(O*1),O;C	27(G),T;A	T,T;B$7813865635464110445,Y;BH	O,Y;B$8318818485403935084,O;BH(K)(T*1),O;BG	Y,O;AY	O,O;V	a2;X	a1;a0:I	O,$16;V	a2;C	20(G),O;B(K)(O*1),O;C	28(G),T;A	T,T;B$7813865635464110445,Y;BH	O,Y;B$7526764457484448865,O;BH(K)(T*1),O;BG	Y,O;AY	O,O;V	a2;a1:C	16(J),H;A(H)(K*1),H;W$4,H;A(H)(K*1),H;W$-12,F;C	20(G),M;A	M,(K)(F*1);A	R,F;W$20,H;A	H,(K)(F*1);U	J,J;A$9024041,G;A	R,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;A$28089048,D;X	a4;a2:B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn13554(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:U	D,D
A D,r0+32(FP)
d
a4:A	76a,G;A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn10535(SB),$56-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;n	·_consts+504(SB),F;P(F),F;A	F,44a;C	8(G),H;L	F,F;A$0,M;A$-8,R;s	R,M;A	G,R;s	H,R;L	J,J;A$0,H;s	M,H;W	H,J;L	N,N;Z	a0;A	R,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11469(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a1;B	32(F),G;A	44a,F;L	F,F;X	a3;a0:A	R,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:U	D,D
A D,r0+24(FP)
d
a2:B	32(F),G;A	44a,F;L	F,F;a3:Z	ac;A	D,J
A	l1+12(FP),H
A	H,(G)(J*1);B	·_consts+512(SB),J;P(G)(J*1),J;I	J,$1;Z	a4;L	F,F;X	ac;a4:B	·_consts+520(SB),J;A(G)(J*1),J;L	J,J;V	a5;L	F,F;X	ac;a5:
A	l2+16(FP),N
L	N,N;Z	a6;A$78,N;X	a7;a6:A$70,N;a7:Z	a8;A$77,M;X	a9;a8:A$69,M;a9:A	J,R;A(G)(R*1),R;I	M,R;Z	aa;C(J)(M*8),M;C	8(M),M;A	M,M;INCQ(G)(M*1);aa:I	N,R;V	ab;L	F,F;X	ac;ab:C(J)(N*8),J;C	8(J),J;A	J,J;A	H,H;n	H,(G)(J*1);L	F,F;ac:A$0,G;A$8,F;s	F,G;L	D,D;A$0,F;s	G,F;W	F,D
A D,r0+24(FP)
d

TEXT ·Fn10587(SB),$48-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),R;A	96(D),K;A	R,O;u	K,R;I	R,$65536;AJ	a0;S Hp10(SB);X	ag;a0:B	32(D),R;C-32(O),K;A	K,80(D);C	864(J),K;A(K)(R*1),O;W$16,O;n	O,R;E(R),R;B	64(D),O;g	O,R;z	af;B	56(D),O;w$4,R;B(R)(O*1),T;B	8(R)(O*1),F;B	Ty0(SB),R;g	T,R;V	ae
B	D,m+0(FP)
A	J,l0+8(FP)
A	K,36a;B(F),R;U	H,H;A	H,M;S	R
B	m+0(FP),R
I	40(R),$0;V	a2;L	D,D;Z	a1;A$1,D;X	ab;a1:B	32(R),H;A	36a,N;A(N)(H*1),N;W$20,N;n	N,H;E(H),H;B	64(R),N;g	N,H;z	ad;B	56(R),N;w$4,H;B(H)(N*1),D;B	8(H)(N*1),F;B	Ty1(SB),J;g	D,J;V	ac;B(F),G;B	R,D
A	l0+8(FP),J
S	G
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:U	D,D
A D,r0+24(FP)
d
a3:L	D,D;Z	a4;B	G,R;A$1,D;X	ab;a4:B	32(G),F
A	l0+8(FP),J
C	708(J),H;A(H)(F*1),H;L	H,H;Z	a5;B	G,R;U	D,D;X	ab;a5:C	88(J),H;A(H)(F*1),H;W$8,H;B(H)(F*1),N;AY	N,N;V	a6;B	G,R;U	D,D;X	ab;a6:B	·_consts+512(SB),M;P(F)(M*1),M;I	M,$1;V	a7;B	·_consts+520(SB),R;A(R)(F*1),R;L	R,R;Z	a7;A	R,K;A(K)(F*1),K;I	K,$43;Z	a7;W$352,R;n	N,(F)(R*1);a7:L	M,M;V	a8;B	G,R;U	D,D;X	ab;a8:W$788,J;A(J)(F*1),J;L	J,J;V	a9;B	G,R;U	D,D;X	ab;a9:A	J,N;A(N)(F*1),N;I	N,$43;V	aa;B	G,R;U	D,D;X	ab;aa:W$352,J;B(J)(F*1),N;n(F)(H*1),N;B	N,(F)(J*1);B	G,R;U	D,D;ab:W$32,80(R)
A D,r0+24(FP)
d
ac:B	Ty2(SB),G;S	Tsig(SB);ad:S	Tbnd(SB);ae:B	T,D;B	R,J;B	Ty2(SB),G;S	Tsig(SB);af:S	Tbnd(SB);ag:Ad	D,D;X	ag

TEXT ·Fn10638(SB),$56-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
A	80(D),K;A	96(D),O;A	K,T;u	O,K;I	K,$65536;AJ	a0;S Hp10(SB);X	aa;a0:
A	N,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
A	R,l5+28(FP)
B	32(D),K;C-32(T),O;A	O,32a;A	O,80(D);C	136(J),Y;C	788(J),c;C	868(J),F;C	4(J),R;A(R)(K*1),R;A	R,O;A(O)(K*1),O;W$64,O;n	K,O;E(O),O;A	G,G;B(G)(K*1),G;C-8(T),M;A(Y)(K*1),H;A(c)(K*1),N;P(K)(F*1),F;B	G,(K)(M*1);B	64(D),K;g	K,O;z	a9;B	56(D),K;w$4,O;B(O)(K*1),G;B	8(O)(K*1),K;B	Ty0(SB),O;g	G,O;V	a8
B	D,m+0(FP)
A	J,l0+8(FP)
A	T,44a;A	Y,40a;A	c,36a;B(K),O;C-8(T),G;A	R,J;A	H,M;A	N,H;A	F,N;B	K,F;S	O
B	m+0(FP),R
I	40(R),$0;V	a1;L	D,D;V	a2;B	32(R),H
A	l0+8(FP),M
A	M,K;A(K)(H*1),J;C	8(J),K;A(K)(H*1),K;W$36,K;n	H,K;E(K),K;B	64(R),O;A	36a,T;A(T)(H*1),G;A	40a,T;A(T)(H*1),N;g	O,K;z	a7;B	56(R),H;w$4,K;B(K)(H*1),D;B	8(K)(H*1),F;B	Ty3(SB),H;g	D,H;V	a6;B(F),H;B	R,D;S	H
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),R
A	l0+8(FP),J
C	860(J),K;A(K)(R*1),K;W$72,K;n	R,K;E(K),K
A	l2+16(FP),O
A	O,O;B(O)(R*1),O;A	44a,G;C-16(G),T;B	O,(R)(T*1)
A	l3+20(FP),O
A	O,O;B(O)(R*1),O;C-24(G),T;B	O,(R)(T*1)
A	l4+24(FP),O
A	O,O;B(O)(R*1),O;A	32a,H;A	H,T;B	O,(R)(T*1);B	64(D),R;g	R,K;z	a5;B	56(D),R;w$4,K;B(K)(R*1),O;B	8(K)(R*1),F;B	Ty0(SB),R;g	O,R;V	a4;B(F),R;C-16(G),K;C-24(G),N;A	K,G
A	l5+28(FP),M
S	R
B	m+0(FP),R
I	40(R),$0;Z	a3;a1:U	D,D
A D,r0+32(FP)
d
a2:A$1,D;a3:A	44a,G;A	G,80(R)
A D,r0+32(FP)
d
a4:B	O,D;B	R,J;B	Ty2(SB),G;S	Tsig(SB);a5:S	Tbnd(SB);a6:B	H,J;B	Ty2(SB),G;S	Tsig(SB);a7:S	Tbnd(SB);a8:B	G,D;B	O,J;B	Ty2(SB),G;S	Tsig(SB);a9:S	Tbnd(SB);aa:X	aa

TEXT ·Fn10722(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;C-544(H),N;B	32(D),M;A	N,80(D);L	J,J;Z	a5;A	J,R;A(R)(M*1),R;L	R,R;Z	a5;A	R,K;A(K)(M*1),K;L	K,K;V	a0;A$1,G;X	a6;a0:C	8(K),O;A(O)(M*1),O;W$32,O;n	O,M;E(M),M;B	64(D),O;g	O,M;z	ag;B	56(D),O;w$4,M;B(M)(O*1),T;B	8(M)(O*1),F;B	Ty4(SB),J;g	T,J;V	af
B	D,m+0(FP)
A	H,48a;A	N,60a;A	K,52a;A	R,56a;B(F),G;A	N,J;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),H;A	48a,N;C-536(N),M;A(H)(M*1),M;n	M,H;E(H),H;B	64(D),M;g	M,H;z	ae;B	56(D),M;w$4,H;B(H)(M*1),R;B	8(H)(M*1),F;B	Ty5(SB),J;g	R,J;V	ad;B(F),H;A	52a,J;A	60a,G;q$-24;S	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a2;B	32(H),N;I	D,$1;V	a4;A	56a,M;C	28(M),R;A(R)(N*1),J;L	J,J;V	a1;B	H,D;A	48a,H;A$1,G;X	a6;a1:C	112(J),R;n	R,N;E(N),N;B	64(H),R;g	R,N;z	ac;B	56(H),R;w$4,N;B(N)(R*1),D;B	8(N)(R*1),F;B	Ty4(SB),N;g	D,N;V	ab;B(F),G;B	H,D;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),H;A	52a,J;C	864(J),N;A(N)(H*1),N;W$168,N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	aa;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty1(SB),H;g	M,H;V	a9;B(F),G;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),H;A	56a,N;C	700(N),M;B	·_consts+528(SB),R;n	H,R;E(R),R;B	64(D),K;A(M)(H*1),J;g	K,R;z	a8;B	56(D),H;w$4,R;B(R)(H*1),M;B	8(R)(H*1),F;B	Ty4(SB),H;g	M,H;V	a7;B(F),G;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;Z	a3;a2:U	D,D
A D,r0+16(FP)
d
a3:A	56a,J;U	G,G;A$712,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB)
B	m+0(FP),D
A	48a,H;A$1,G;X	a6;a4:A	56a,G;C	24(G),F;A$1,(N)(F*1);W$52,G;A(G)(N*1),G;A	48a,F;C-528(F),J;k(J)(N*1),J;C	4(G),M;A	J,(N)(M*1);C-530(F),J;k(J)(N*1),J;A	G,G;A	J,(N)(G*1);A	D,G;B	H,D;A	F,H;X	a6;a5:A$1,G;a6:A	H,80(D);A	G,D
A D,r0+16(FP)
d
a7:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a8:S	Tbnd(SB);a9:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);ab:B	N,J;B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);ad:B	R,D;B	Ty2(SB),G;S	Tsig(SB);ae:S	Tbnd(SB);af:B	T,D;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);Ad	D,D

TEXT ·Fn10760(SB),$72-12
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),N;A	H,M;u	N,H;B	32(D),N;I	H,$65536;Al	a0;C-32(M),H;A	H,80(D);L	J,J;Z	a2;A	J,H;A(H)(N*1),H;L	H,H;Z	a2
B	D,m+0(FP)
A	H,52a;C	48(H),M;A(M)(N*1),R;L	R,R;Z	a3;A	M,60a;C	32(H),K;A(K)(N*1),O;L	O,O;Z	a8
A	J,l0+8(FP)
A	K,56a;U	G,G;U	F,F;X	ac;a0:S Hp10(SB);a1:Ad	D,D;X	a1;a2:W$32,80(D)
d
a3:C	28(H),M;A(M)(N*1),J;L	J,J;Z	a4;C	108(J),R;n	R,N;E(N),N;B	64(D),R;g	R,N;z	a7;B	56(D),R;w$4,N;B(N)(R*1),K;B	8(N)(R*1),F;B	Ty5(SB),N;g	K,N;V	a6;A	M,60a;B(F),H;A$1,G;q$-16;S	H;q$16
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),N;A	60a,G;A$0,(N)(G*1);A	52a,H;a4:C	88(H),G;A(G)(N*1),J;W$524,J;B D,(f);A J,8a;S ·gcasmFwdFn13518(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;B	G,D;X	a2;a5:
d
a6:B	K,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);a7:S	Tbnd(SB);a8:C	4(J),K;A(K)(N*1),K;W$140,K;n	K,N;E(N),N;B	64(D),K;g	K,N;z	aa;B	56(D),K;w$4,N;B(N)(K*1),O;B	8(N)(K*1),F;B	Ty6(SB),N;g	O,N;V	a9;B(F),H;A	R,G;q$-16;S	H;q$16
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),N;A	60a,M;A$0,(N)(M*1);A	52a,H;X	a3;a9:B	O,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);ab:W$24,G;A	R,F;ac:A(N)(M*1),R;C(G)(R*1),T;C	16(T),T;A	T,T;P(N)(T*1),T;W	G,R;I	T,$1;V	ad;A	G,48a;A	F,44a;A	R,J;B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),N;A	56a,H;A(H)(N*1),O;A	48a,G;A	44a,F
A	l0+8(FP),J
A	52a,H;A	60a,M;A	56a,K;ad:C	1(F),R;I	O,R;AO	ab;A(N)(M*1),R;X	a8

TEXT ·Fn10817(SB),$80-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
A	80(D),M;A	96(D),R;A	M,K;u	R,M;I	M,$65536;AJ	a0;S Hp10(SB);X	ab;a0:B	32(D),M;C-32(K),R;A	R,80(D);A	J,R;A(R)(M*1),R;W$80,R;n	R,M;E(M),M;B	64(D),R;g	R,M;z	aa;B	56(D),R;w$4,M;B(R)(M*1),K;B	8(R)(M*1),F;B	Ty1(SB),M;g	K,M;V	a9
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
B(F),G;q$-32;S	G;q$32
B	m+0(FP),G
I	40(G),$0;V	a8
A	l2+16(FP),F
L	F,F;V	a1;B	32(G),J;U	D,D;U	H,H;X	a5;a1:A	D,60a
A	l1+12(FP),J
X	a3;a2:A	64a,H;C(H)(D*1),J;A	60a,D;B	F,G;A	M,F;a3:A	J,64a;A	F,68a;A	F,N;A	D,F;B	G,D;A	J,H;A	F,J;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11211(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),H;L	D,D;AT	a4;A	68a,M;u	D,M;L	M,M;V	a2;B	F,G
A	l2+16(FP),F
B	H,J;U	D,D;U	H,H;X	a5;a4:B	F,G
A	l2+16(FP),F
B	H,J;A$1,D;A	68a,H;a5:B	·_consts+512(SB),N;P(J)(N*1),N;I	N,$1;V	a6;B	·_consts+520(SB),M;A(M)(J*1),M;L	M,M;Z	a6;A	M,R;A(J)(R*1),R;I	R,$1;Z	a6;W$16,M;A	F,R;u	H,F;A	F,F;n	F,(J)(M*1);A	R,F;a6:
A	l3+20(FP),M
L	M,M;Z	a7;L	N,N;Z	a7;A	M,N;A(J)(N*1),N;I	N,$1;Z	a7;C	16(M),N;u	H,F;A	F,F;n	F,(J)(N*1);a7:W$32,80(G)
A D,r0+32(FP)
d
a8:U	D,D
A D,r0+32(FP)
d
a9:B	K,D;B	M,J;B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);ab:Ad	D,D;X	ab

TEXT ·Fn10842(SB),$80-44
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
E l6+32(FP),K
E l7+36(FP),O
A	80(D),T;A	96(D),Y;A	T,c;u	Y,T;I	T,$65536;AJ	a0;S Hp10(SB);X	ad;a0:
B	D,m+0(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	R,l5+28(FP)
A	c,68a;C-32(c),T;A	T,64a;B	32(D),Y;A	T,80(D);I	G,$4;V	a1;C	80(J),G;n	G,Y;E(Y),Y;B	64(D),G;g	G,Y;z	ac;B	56(D),G;w$4,Y;B(Y)(G*1),F;B	8(Y)(G*1),Y;B	Ty0(SB),T;g	F,T;V	ab;B(Y),T;A	R,G;A	K,N;A	M,H;A	O,M;B	Y,F;q$-24;S	T;q$24
B	m+0(FP),R
I	40(R),$0;V	a4;B	32(R),G;X	a3;a1:I	G,$5;V	a2;C	84(J),M;n	Y,M;E(M),M;B	64(D),O;g	O,M;z	aa;B	56(D),O;w$4,M;B(M)(O*1),Y;B	8(M)(O*1),F;B	Ty7(SB),M;g	Y,M;V	a9;B(F),H;A	R,G;A	K,N;q$-24;S	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a4;B	32(H),G;B	H,R;X	a3;a2:C	556(R),M;A(M)(Y*1),M;W$4,M;n	Y,M;E(M),M;B	64(D),K;g	K,M;z	a8;B	56(D),K;w$4,M;B(M)(K*1),O;B	8(M)(K*1),F;B	Ty8(SB),J;g	O,J;V	a7
A	G,l1+12(FP)
B(F),M;A	R,J;A$2027,G;A$9431854,N;A$8514066,H;q$-24;S	M;q$24
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;A	68a,H;C-16(H),M
A	l1+12(FP),R
A	R,(F)(M*1);W$-16,H;U	J,J;A$1,G;A$8721341,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),G;B	D,R;A$1,D;a3:
A	l2+16(FP),F
L	F,F;V	a6
A	l5+28(FP),F
W$520,F;A(G)(F*1),G;I	G,$2027;V	a6;A	D,60a;B	R,D;B D,(f);S ·gcasmFwdFn14000(SB);E 8a,D
B	m+0(FP),G
B	32(G),F;A	68a,J;W$-28,J;A	D,(F)(J*1);B	·_consts+536(SB),J
A	l3+20(FP),H
C(J)(H*4),J;A	J,J;A(J)(F*1),J;A	64a,H;A	H,N;A	J,(F)(N*1);B	G,D;U	J,J;A$2,G;A$9094393,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn10898(SB)
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:U	D,D
A D,r0+40(FP)
d
a5:A	60a,D;B	G,R;a6:A	68a,G;A	G,80(R)
A D,r0+40(FP)
d
a7:B	O,D;B	Ty2(SB),G;S	Tsig(SB);a8:S	Tbnd(SB);a9:B	Y,D;B	M,J;B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);ab:B	F,D;B	T,J;B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);ad:X	ad

TEXT ·Fn10978(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),N;A	96(D),R;A	N,H;u	R,N;I	N,$65536;AJ	a0;S Hp10(SB);X	a8;a0:B	32(D),R;C-16(H),K;A	K,80(D);A	J,K;A(K)(R*1),K;L	K,K;Z	a4;C-4(H),O;A$0,(R)(O*1);C-8(H),T;A$0,(R)(T*1);C	4(G),Y;C	12(G),c;A	G,F;B	64(D),J;E	K,K;A(Y)(R*1),N;A(c)(R*1),M;A(F)(R*1),R;g	J,K;z	a7;B	56(D),F;w$4,K;B(F)(K*1),J;B	8(F)(K*1),F;B	Ty9(SB),K;g	J,K;V	a6
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,52a;A	O,48a;A	T,44a;A	Y,40a;A	c,36a;B(F),K;C-4(H),O;W$-8,H;A	N,J;A	M,G;A	O,N;A	R,M;S	K
B	m+0(FP),R
I	40(R),$0;V	a3;B	32(R),G;A	48a,F;A(F)(G*1),F;L	F,F;Z	a1
A	l1+12(FP),J
C	20(J),H;A	F,(G)(H*1);A	44a,F;A(F)(G*1),F;C	28(J),H;A	F,(G)(H*1);C	32(J),F;AC$1,(G)(F*1);X	a2;a1:A	40a,F;A(F)(G*1),J
A	l1+12(FP),H
C	20(H),N;A	J,(G)(N*1);C	8(H),J;B(G)(J*1),J;A	36a,N;A$0,(G)(N*1);C	24(H),N;B	J,(G)(N*1);B$0,(G)(F*1);C	16(H),F;A(F)(G*1),J;A	J,N;j$-2,J;A	J,(G)(F*1);C	32(H),F;A(F)(G*1),J;j$-2,J;j$1,N;AC	J,N;A	N,(G)(F*1);a2:B	R,D;A	52a,H;U	G,G;X	a5;a3:U	D,D
A D,r0+16(FP)
d
a4:A$-1,G;a5:A	H,80(D);A	G,D
A D,r0+16(FP)
d
a6:B	J,D;B	K,J;B	Ty2(SB),G;S	Tsig(SB);a7:S	Tbnd(SB);a8:Ad	D,D;X	a8

TEXT ·Fn11043(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),F;A	96(D),H;A	F,N;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	a9;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;C-32(N),H;A	H,80(D);B	·_consts+544(SB),H;A(H)(F*1),H;L	H,H;Z	a1;A	H,60a;A	H,J;A$71,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	D,N;P(N)(H*1),N;I	N,$71;A$0,N;AW	D,N;L	N,N;V	a3;B	F,D;A	60a,J;A$103,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	D,N;P(N)(H*1),N;I	N,$103;A$0,N;AW	D,N;L	N,N;V	a3;B	F,D
A	l0+8(FP),J
B	H,F;a1:B	·_consts+552(SB),G;P(G)(F*1),G;L	G,G;Z	a2;B	·_consts+568(SB),G;A(F)(G*1),G;A(F)(G*1),H;C-1(H),N;A	N,(F)(G*1);I	H,$1;V	a2;B	·_consts+568(SB),G;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;a2:B D,(f);S ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;B	·_consts+560(SB),H;A$775,(F)(H*1);B	·_consts+568(SB),H;A	D,(F)(H*1);X	a4;a3:n	·_consts+576(SB),H;E(H),H;B	64(F),M;g	M,H;z	a8;B	56(F),M;w$4,H;B(M)(H*1),D;B	8(M)(H*1),H;B	Ty3(SB),J;g	D,J;V	a7;B(H),M;B	F,D;A$1,J;U	G,G;A	G,N;B	H,F;q$-32;S	M;q$32
B	m+0(FP),D
I	40(D),$0;V	a5;B	D,G;a4:B	G,D;A$28089216,J
A	l0+8(FP),G
A$28086376,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13286(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:U	D,D
A D,r0+16(FP)
d
a6:B	32(F),G;B	·_consts+568(SB),J;A(G)(J*1),J;v(G)(J*1);W$32,80(F);U	D,D
A D,r0+16(FP)
d
a7:B	Ty2(SB),G;S	Tsig(SB);a8:S	Tbnd(SB);a9:X	a9

TEXT ·Fn11045(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),F;A	96(D),H;A	F,N;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	a9;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;C-32(N),H;A	H,80(D);B	·_consts+544(SB),H;A(H)(F*1),H;L	H,H;Z	a1;A	H,60a;A	H,J;A$67,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	D,N;P(N)(H*1),N;I	N,$67;A$0,N;AW	D,N;L	N,N;V	a3;B	F,D;A	60a,J;A$99,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	D,N;P(N)(H*1),N;I	N,$99;A$0,N;AW	D,N;L	N,N;V	a3;B	F,D
A	l0+8(FP),J
B	H,F;a1:B	·_consts+584(SB),G;P(G)(F*1),G;L	G,G;Z	a2;B	·_consts+600(SB),G;A(F)(G*1),G;A(F)(G*1),H;C-1(H),N;A	N,(F)(G*1);I	H,$1;V	a2;B	·_consts+600(SB),G;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;a2:B D,(f);S ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;B	·_consts+592(SB),H;A$775,(F)(H*1);B	·_consts+600(SB),H;A	D,(F)(H*1);X	a4;a3:n	·_consts+576(SB),H;E(H),H;B	64(F),M;g	M,H;z	a8;B	56(F),M;w$4,H;B(M)(H*1),D;B	8(M)(H*1),H;B	Ty3(SB),J;g	D,J;V	a7;B(H),M;B	F,D;A$2,J;U	G,G;A	G,N;B	H,F;q$-32;S	M;q$32
B	m+0(FP),D
I	40(D),$0;V	a5;B	D,G;a4:B	G,D;A$28089216,J
A	l0+8(FP),G
A$28086392,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13286(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:U	D,D
A D,r0+16(FP)
d
a6:B	32(F),G;B	·_consts+600(SB),J;A(G)(J*1),J;v(G)(J*1);W$32,80(F);U	D,D
A D,r0+16(FP)
d
a7:B	Ty2(SB),G;S	Tsig(SB);a8:S	Tbnd(SB);a9:X	a9

TEXT ·Fn1121(SB),$112-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,76a;C-80(N),H;A	H,80(D);C-16(N),M;A	M,92a;B$0,(F)(M*1);C-17(N),M;A	M,88a;t$1,(F)(M*1);C	28(J),M;A(M)(F*1),J;C-76(N),M;C-17(N),R;A	R,(F)(M*1);A	H,M;C-16(N),R;A	R,(F)(M*1);A$9600723,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a1;I	D,$-1;V	a0;A	76a,J;X	aj;a0:B	32(F),M;A	88a,R;P(M)(R*1),R;I	R,$1;Z	a3;A	92a,R;B(R)(M*1),R;AY	R,R;AJ	a4;B	F,D;A$1,J;A$9434711,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:
d
a2:A	76a,J;X	aj;a3:A	80(F),N;A	N,84a;C-16(N),H;A	H,80(F);C-8(N),H;C-8(N),R;A	R,92a;B$0,(M)(R*1);B	F,D;U	J,J;A$1000000000,G;A	H,N;B D,(f);A J,8a;B G,16a;A N,24a;S ·gcasmFwdFn37745(SB);E 32a,D
B	m+0(FP),F
B	32(F),M;A	92a,H;B(H)(M*1),H;Am$1,H;B$-8543223759426509416,D;B	F,G;BM	H;A	84a,H;A	H,80(G);Am$28,F;B	F,R;B	G,F;a4:A	76a,J;C-8(J),K;B	R,(M)(K*1);C-8(J),R;A	R,R;B(M)(R*1),R;B$-67908586878892801,K;n	R,K;B$-135817173789408001,O;g	O,K;AO	a6;B	R,96a;C-68(J),M;A	M,80a;C-36(J),M;C-32(J),G;C-28(J),H;B	F,D;A	M,J;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn37816(SB);A	76a,F;W$-32,F
B	m+0(FP),D
n	32(D),F;E(F),F;B	96a,M;AS(F)(M*1),J;A	80a,G;B D,(f);B J,8a;A G,16a;S ·gcasmFwdFn37813(SB);E 24a,D
B	m+0(FP),F
B	32(F),M;L	D,D;Al	a5;A	76a,J;A	80a,D;X	a7;a5:A	76a,J;a6:B	·_consts+16(SB),D;A$61,(M)(D*1);U	D,D;a7:L	D,D;V	a8
A	l1+12(FP),D
W$8,D;A$2,(M)(D*1);X	aj;a8:C	20(D),G;A(M)(G*1),G;W$1900,G;C	16(D),H;W$12,D;E	G,G;A(M)(H*1),H;n	M,D;AY	G,G;V	a9;U	D,D;X	ai;a9:AS-2147478848(G),N;g	N,$-2147483562;AF	aa;U	D,D;X	ai;aa:v	H;E	H,H;AS-13(H),N;g	N,$-12;AF	ab;U	D,D;X	ai;ab:E(D),D;AS-32(D),N;g	N,$-31;AF	ac;U	D,D;X	ai;ac:g	G,$-4714;Z	ad;AY	G,G;X	ah;ad:g	H,$11;AF	ae;U	D,D;X	ai;ae:Z	af;AY	G,G;X	ah;af:g	D,$25;AF	ag;U	D,D;X	ai;ag:AY	G,G;ah:A$4800,N;A$4801,R;CMOVQLT	R,N;n	N,G;g	H,$3;BQ	DIB;A$65533,R;A$9,K;BO	K,R;n	R,H;Ak$153,H,H;W$2,H;P	DIB,N;BF	N,G;A	G,N;Am$1,N;A$2748779070,R;At	R,N;Am$37,N;Ak$100,N,R;u	R,G;Ak$1461,G,G;l$2,G;n	G,D;Ay$146097,N,G;Am$2,G;n	G,D;k	H,G;A$3435973837,H;At	H,G;Am$34,G;AS(D)(G*1),D;AS-32045(D),D;ai:
A	l1+12(FP),G
C	8(G),H;A$4,(M)(H*1);A	G,G;B	D,(M)(G*1);aj:A	J,80(F)
d

TEXT ·Fn11341(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;A	F,60a;C-64(F),H;B	32(D),M;A	H,80(D);I	G,$4;Z	a3;I	G,$8;V	a0;C	60(J),H;A(M)(H*1),H;I	H,N;z	a1;C	80(J),H;A(H)(M*1),H;C(H)(N*4),H;A	H,H;A(M)(H*1),H;C-32(F),R;A	N,(M)(R*1);C-28(F),R;W$20,H;A	H,(M)(R*1);B	·_consts+608(SB),H;A(M)(H*1),J;C-32(F),N;A$9522066,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a5;X	a4;a0:j$6,G;I	G,$2;Z	a2;a1:C-48(F),H;A	N,(M)(H*1);B	·_consts+608(SB),H;A(M)(H*1),J;C-48(F),N;A$9091867,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;X	a5;a2:A	H,F;A	N,(M)(F*1);B	·_consts+608(SB),F;A(M)(F*1),J;A$9091927,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;X	a5;a3:C-16(F),H;A	N,(M)(H*1);B	·_consts+608(SB),H;A(M)(H*1),J;C-16(F),N;A$9091871,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
d
a5:A	60a,D;A	D,80(F)
d

TEXT ·Fn11467(SB),$64-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
A	80(D),F;A	F,52a;C-16(F),M;A	H,R;A	N,K;A	G,O;At	O,K;n	K,R;B	32(D),K;A	M,80(D);B$4294967296,O;g	O,R;AO	a0;B	·_consts+480(SB),R;A(K)(R*1),R;W$172,R;P(K)(R*1),J;A	M,R;A	G,(K)(R*1);C-12(F),R;A	N,(K)(R*1);W$-8,F;A	H,(K)(F*1);A$9513995,G;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11410(SB)
B	m+0(FP),F
I	40(F),$0;V	a1;U	D,D;X	a2;a0:B	R,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:U	D,D
A D,r0+24(FP)
d
a2:A	52a,G;A	G,80(F)
A D,r0+24(FP)
d

TEXT ·Fn11517(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	80(D),H;A	H,52a;C-32(H),M;A	M,80(D);C	16(N),R;A(F)(R*1),R;A	N,K;P(F)(K*1),K;A	R,O;j$2,R;I	K,$1;V	a3;C-28(H),K;A	G,(F)(K*1);L	R,R;Z	a0;A$8502413,R;X	a2;a0:AE$0,O;AF	a1;A$8995714,R;X	a2;a1:L$268435456,O;A$8549002,R;A$8769402,K;s	K,R;a2:A	M,H;A	R,(F)(H*1);A$9201695,G;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;V	a7;X	a8;a3:C	360(N),M;B(F)(M*1),M;C-12(H),K;A	G,(F)(K*1);C-8(H),K;B	M,(F)(K*1);L	R,R;Z	a4;A$8502413,M;X	a6;a4:AE$0,O;AF	a5;A$8995714,M;X	a6;a5:L$268435456,O;A$8549002,M;A$8769402,R;s	R,M;a6:C-16(H),R;A	M,(F)(R*1);C-16(H),N;A$9534512,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:
d
a8:A	52a,D;A	D,80(F)
d

TEXT ·Fn11556(SB),$96-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
A	80(D),G;A	G,72a;W$-32,G;A	G,80(D);C	28(M),J;j$-8,J;B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),F;C	16(D),M
A	l4+24(FP),N
A	N,(F)(M*1);C	8(D),M;B$0,(F)(M*1);A	D,M;B$94489280513,R;B	R,(F)(M*1);L	N,N;Z	a0;A	D,76a;B	F,80a;C	20(D),J;B	G,D
A	l3+20(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	76a,D
B	m+0(FP),G
B	80a,F
A	l4+24(FP),N
a0:C(D)(N*1),M;C	20(M),M;A	M,M;t$0,(F)(M*1);A	72a,N;C-16(N),M;A$262,(F)(M*1);C-24(N),M;A	D,(F)(M*1)
A	l0+8(FP),M
A	M,M
A	l1+12(FP),R
A	R,K;AS(K)(F*1),O;AP(O),O;A(F)(M*1),J;I	O,$57;AR	a5;I	O,$47;AR	a1;I	O,$45;V	a5;C	1(R),M;P(M)(F*1),M;W$-58,M;P	R8B,M;I	M,$246;AH	a5;a1:P(F)(K*1),M;I	M,$45;AQ	R11B;P	R11B,O;C(O)(R*1),T;A	T,T;n	F,T;AP(T),T
A	l2+16(FP),Y
I	Y,$1;Az	R15B;P	R15B,c;g	T,$48;AQ	AL;P	AL,D;L	c,D;V	a3;A	Y,c;u	O,Y;I	Y,$19;AR	a2;I	M,$45;A$1,M;A$2,Y;AW	Y,M;C-8(N),Y;n$-48,T;A	Y,Y;B	T,(F)(Y*1);I	c,M;Z	a8;A	O,M;Aa	O;W	c,O;C(M)(R*1),M;C	1(M),M;X	ad;a2:U	D,D;X	a7;a3:A	Y,c;U	D,D;X	a7;a4:
d
a5:C-24(N),H;B	G,D;A	R,G
A	l2+16(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn13293(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;a6:A	72a,D;A	D,80(F)
d
a7:L	D,D;Z	a5;C-8(N),H;B(F)(H*1),F;W$-24,N;B	G,D;B	F,G;B D,(f);A J,8a;B G,16a;A N,24a;S ·gcasmFwdFn13303(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a4;X	a6;a8:P(F)(K*1),M;I	M,$45;V	aa;AS-1(T),M;AY	M,M;AJ	a9;U	D,D;X	a7;a9:NEGQ	T;B	T,(F)(Y*1);X	ab;aa:AY	T,T;AJ	ab;U	D,D;X	a7;ab:A$1,D;X	a7;ac:AK	O;v	M;ad:A	M,D;P(F)(D*1),D;W$-48,D;P	AL,H;I	H,$9;AO	ae;n	T,T;AS(T)(T*4),T;A	D,D;P	AL,D;n	D,T;B	T,(F)(Y*1);I	O,$1;V	ac;X	a8;ae:U	D,D;X	a7

TEXT ·Fn11627(SB),$104-24
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),M;A	80(D),R;A	R,72a;C-16(R),K;A	K,80a;A	K,80(D);A	J,O;P(M)(O*1),O;I	O,$1;V	a0;B	·_consts+328(SB),O;n	O,M;E(M),M;B	64(D),O;g	O,M;z	a8;B	56(D),O;w$4,M;B(O)(M*1),T;B	8(O)(M*1),F;B	Ty7(SB),M;g	T,M;V	a7;B(F),H;A	G,J;A	N,G;A$1,N;q$-40;S	H;q$40
B	m+0(FP),H
I	40(H),$0;V	a4;B	32(H),F;X	a2;a0:
A	G,l1+12(FP)
A	N,l2+16(FP)
C	28(N),J;j$-8,J;B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),F;C	16(D),K
A	l2+16(FP),N
A	N,(F)(K*1);C	8(D),K;B$0,(F)(K*1);A	D,K;B$94489280513,O;B	O,(F)(K*1);L	N,N;Z	a1;A	D,76a;B	F,88a;C	20(D),J;B	G,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	76a,D
B	m+0(FP),G
B	88a,F
A	l2+16(FP),N
a1:C(N)(D*1),K;C	20(K),K;A	K,K;t$0,(F)(K*1);B	G,H;a2:A	D,84a;A	80a,R;A	R,K;B$0,(F)(K*1);A	72a,K;W$-8,K;B$0,(F)(K*1)
A	l0+8(FP),J
A	D,G
A	l3+20(FP),N
U	M,M;B	H,D;A$1,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn11625(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),G;A	84a,J;C	4(J),F;A(F)(G*1),F;AE$6,F;AH	a6;A	J,H;A(H)(G*1),N;C-1(N),M;A	M,(G)(H*1);I	N,$1;V	a6;AE$7,F;AF	a3;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
X	a6;a3:B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:
d
a5:B	G,D;a6:A	72a,G;A	G,80(D)
d
a7:B	T,D;B	M,J;B	Ty2(SB),G;S	Tsig(SB);a8:S	Tbnd(SB);Ad	D,D

TEXT ·Fn11661(SB),$56-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;B	·_consts+616(SB),H;A(F)(H*1),H;C	4(H),N;A(N)(F*1),N;A	H,M;A(M)(F*1),R;A	N,K;u	R,N;I	N,$32;AH	a0;C	32(R),H;A	H,(F)(M*1);X	a1;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,44a;u	H,K;I	K,$48;A$48,G;CMOVLLS	G,K;A	K,40a;A	K,J;B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;C	8(D),G;A	44a,J;A	J,(F)(G*1);B	·_consts+616(SB),G;A	D,(F)(G*1);C	4(D),G;A	40a,J;W	D,J;A	J,(F)(G*1);A	D,G;C	48(D),J;A	J,(F)(G*1);C	16(D),R
A	l1+12(FP),G
A	l0+8(FP),J
a1:C	12(R),H;A	G,(F)(H*1);C	8(R),H;A$1,(F)(H*1);C	2(R),H;Ac$0,(F)(H*1);A	R,H;Ac	J,(F)(H*1);L	G,G;Z	a4;A	G,J;k(F)(J*1),J;j$65534,J;I	J,$64;V	a2;A$20,D;X	a3;a2:A$4,D;a3:W	D,G;A	G,G;A(F)(G*1),G;B	·_consts+624(SB),J;A(F)(J*1),J;C	4(R),H;I	J,G;BD	G,J;A	J,(F)(H*1);A	R,D
A D,r0+16(FP)
d
a4:B	·_consts+624(SB),G;A(F)(G*1),G;C	4(R),J;A	G,(F)(J*1);A	R,D
A D,r0+16(FP)
d
a5:U	D,D
A D,r0+16(FP)
d

TEXT ·Fn11688(SB),$80-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	G,M;k(F)(M*1),M;I	M,$256;Aq	R9B;P	R9B,R;I	M,$64;Aq	R8B;P	R8B,M;L	R,M;Z	a6
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	J,M;B	M,64a;A(M)(F*1),R;L	R,R;V	a0;A$1,K;X	a1;a0:C	16(R),K;A(K)(F*1),K;v	K;C	4(J),O;A(O)(F*1),O;I	O,K;AO	a2;a1:A	K,60a;A	K,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13743(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),F;B	64a,M;A(M)(F*1),R
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	60a,K;a2:C(R)(K*1),R;C	19(R),R;A	R,R;t$40,(F)(R*1);A(F)(M*1),M;W$16,M;A	K,(F)(M*1);A	N,H;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn11674(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),F;B	64a,H;A(H)(F*1),M;L	M,M;V	a3
A	l0+8(FP),J
A$1,R;X	a4;a3:C	16(M),R;A(R)(F*1),R;v	R
A	l0+8(FP),J
C	4(J),K;A(K)(F*1),K;I	K,R;AO	a5;a4:A	R,56a;A	R,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13743(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),F;B	64a,D;A(D)(F*1),M;B	D,H;A	56a,R;a5:C(M)(R*1),D;C	19(D),D;A	D,D;t$41,(F)(D*1);A(F)(H*1),D;W$16,D;A	R,(F)(D*1)
d
a6:B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11685(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:
d
a8:
d

TEXT ·Fn11702(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,68a;C-16(H),M;A	M,80(D);C	28(J),R;A(R)(F*1),R;I	R,$2;AF	a5;L	R,R;V	a0;A$1,R;X	a3;a0:C	56(J),R;P(R)(F*1),R;C	48(J),K;I	R,$6;V	a1;A	K,R;A(R)(F*1),R;L	R,R;V	a2;A$1,R;X	a3;a1:I	R,$1;Z	a3
A	J,l0+8(FP)
A	M,76a;A	K,72a;A	K,J;A$1,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;Z	a4;B	32(F),M
A	l0+8(FP),J
A	68a,H;B	M,F;A	D,R
B	m+0(FP),D
A	76a,M;a2:A	M,K;A	R,(F)(K*1);C	4(R),K;P(K)(F*1),K;L$64,K;A$262,R;A$6,K;s	K,R;a3:C-8(H),K;A	R,(F)(K*1);B	·_consts+632(SB),R;A(R)(F*1),R;C	16(J),K;A(K)(F*1),G;B	·_consts+192(SB),K;A(K)(F*1),K;W$112,K;A(K)(F*1),N;A	R,J;A	M,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn11630(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;X	a7;a4:B	F,D;A$9,G;A$1,F;A$5,J;A	72a,H;X	a6;a5:U	J,J;A$1,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$1,G;U	F,F;U	J,J;U	H,H;a6:U	N,N;A	H,M;A	J,H;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;a7:A	68a,D;A	D,80(F)
d
a8:
d

TEXT ·Fn11785(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),N;A	96(D),F;A	N,H;u	F,H;I	H,$65536;AJ	a0;S Hp10(SB);X	a8;a0:
B	D,m+0(FP)
A	N,60a;B	32(D),F;C-48(N),H;A	H,80(D);C-8(N),M;A	M,76a;B$0,(F)(M*1);C-16(N),M;A	M,72a;B$0,(F)(M*1);C	28(J),M;A(M)(F*1),J;C-44(N),M;C-16(N),R;A	R,(F)(M*1);A	H,M;C-8(N),R;A	R,(F)(M*1);A$8792742,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;I	D,$-1;Z	a5;B	32(F),M;A	76a,R;A(R)(M*1),N;A	72a,R;A(R)(M*1),H;A	60a,J;W$-32,J;A	J,68a;B	F,D;A$1,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn11786(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;A	60a,H;W$-32,H;A(H)(F*1),J;U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11985(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;C	16(D),N;B	·_consts+640(SB),M;n	H,M;E(M),M;B	64(F),R;A(N)(H*1),G;g	R,M;z	a7;B	56(F),H;w$4,M;B(H)(M*1),N;B	8(H)(M*1),H;B	Ty5(SB),J;g	N,J;V	a6;A	D,64a;B(H),N;C	20(D),J;B	F,D;B	H,F;q$-32;S	N;q$32
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	64a,J;C	4(J),F;A(F)(G*1),F;AE$6,F;AH	a2;A	J,H;A(H)(G*1),N;C-1(N),M;A	M,(G)(H*1);I	N,$1;V	a2;AE$7,F;AF	a1;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
X	a2;a1:B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;a2:A	68a,J;B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:B	G,F;a5:A	60a,D;A	D,80(F)
d
a6:B	N,D;B	Ty2(SB),G;S	Tsig(SB);a7:S	Tbnd(SB);a8:X	a8

TEXT ·Fn11807(SB),$48-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(J),H;P(H)(F*1),H;I	H,$8;V	a8;C	8(G),H;P(H)(F*1),H;I	H,$8;V	a8;A	J,H;A(H)(F*1),H;C	20(H),N;A(N)(F*1),N;W$96,N;A(F)(N*1),N;A	G,M;A(M)(F*1),M;C	20(M),R;A(R)(F*1),R;W$96,R;A(F)(R*1),R;I	R,N;V	a8;C	54(H),G;P(G)(F*1),G;AE$7,G;AF	a7;C	54(M),G;P(G)(F*1),G;AE$7,G;AF	a6;C	204(H),G;A(F)(G*1),G;C	204(M),J;A(F)(J*1),J;I	J,G;V	a5;C	208(H),G;A(F)(G*1),G;C	208(M),J;A(F)(J*1),J;I	J,G;V	a4;C	48(H),G;P(G)(F*1),G;C	48(M),J;P(J)(F*1),J;I	J,G;V	a3;C	60(H),G;A(F)(G*1),G;C	60(M),J;A(F)(J*1),J;I	J,G;V	a2;C	56(H),G;A(G)(F*1),G;C	56(M),J;A(J)(F*1),J;I	J,G;Z	ab;C	16(G),H;A(F)(H*1),H;C	16(J),N;A(F)(N*1),N;I	N,H;V	a1;L	H,H;Z	a0;W$20,G;W$20,J;X	ae;a0:U	D,D;X	ac;a1:A$1,D;X	aa;a2:A$1,D;X	aa;a3:A$1,D;X	aa;a4:A$1,D;X	aa;a5:A$1,D;X	aa;a6:A$1,D;X	aa;a7:A$1,D;X	aa;a8:
B	D,m+0(FP)
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13586(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a9;U	D,D
A D,r0+16(FP)
d
a9:
A D,r0+16(FP)
d
aa:
A D,r0+16(FP)
d
ab:U	D,D;X	aa;ac:L	D,D;Z	ab;A$1,D;X	aa;ad:AK	H;v	G;v	J;ae:A	G,N;P(N)(F*1),N;A	J,M;P(M)(F*1),M;I	M,N;V	af;I	H,$1;V	ad;U	D,D;X	ac;af:u	M,N;A	N,D;X	ac

TEXT ·Fn11866(SB),$88-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	J,H;k(H)(F*1),H;I	H,$64;Z	a1;I	H,$71;V	a0;A$64,J;A$8737751,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;V	ac;S Hp10(SB);X	ag;a0:A$64,J;A$8737850,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;V	ac;S Hp10(SB);X	af;a1:C	16(J),H;P(H)(F*1),M;I	M,$6;Z	a2;A$64,J;A$8937478,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;V	ac;S Hp10(SB);X	ae;a2:
A	J,l0+8(FP)
A	H,76a;C	8(J),H;A	H,72a;A(H)(F*1),H;C	2(J),N;A	N,68a;k(N)(F*1),G;A	H,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11865(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ac;A	D,60a;B	32(F),M;C	16(D),R;A	R,64a;A(R)(M*1),K;B	·_consts+192(SB),O;A(M)(O*1),O;C	260(O),T;A(T)(M*1),N;C	16(N),T;A(M)(T*1),H;I	H,K;V	a3;C	20(D),J;W$20,N;B	F,D;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn13678(SB);E 24a,D
B	m+0(FP),F
B	32(F),M;L	D,D;Z	a7;B	·_consts+192(SB),R;A(M)(R*1),O;A	64a,R;A(R)(M*1),K;A	60a,D;a3:C	264(O),T;A(T)(M*1),N;C	16(N),T;A(M)(T*1),T;I	T,K;V	a4;C	20(D),J;W$20,N;B	F,D;A	K,G;A	G,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn13678(SB);E 24a,D
B	m+0(FP),F
B	32(F),M;L	D,D;Z	a6;B	·_consts+192(SB),R;A(M)(R*1),O;A	64a,R;A(R)(M*1),K;A	60a,D;a4:C	84(O),R;A(R)(M*1),N;C	16(N),R;A(M)(R*1),R;I	R,K;Z	a5;U	R,R;X	a8;a5:C	20(D),J;W$20,N;B	F,D;A	K,G;A	G,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn13678(SB);E 24a,D
B	m+0(FP),F
B	32(F),M;L	D,D;A$3,R;A$0,N;s	N,R;A	60a,D;X	a8;a6:A	60a,D;A$2,R;X	a8;a7:A	60a,D;A$1,R;a8:I	R,$3;Z	ab
A	l0+8(FP),G
W$17,G;P(M)(G*1),G;L	G,G;V	a9;A	72a,G;X	aa;a9:A	72a,G;A(M)(G*1),H;A(M)(H*1),N;C-1(N),K;A	K,(M)(H*1);I	N,$1;V	aa;A	R,56a;A(M)(G*1),J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;V	ac;B	32(G),M;A	60a,D;A	72a,G;A	56a,R;aa:A	D,(M)(G*1);W$4,D;A(D)(M*1),D;y$2,R;A	68a,G;Ac	R,(M)(G*1);L$64,D;A$262,D;A$6,G;s	G,D;A	76a,G;A	D,(M)(G*1)
d
ab:B	F,D;A$64,J;A$8539177,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;V	ac;S Hp10(SB);X	ad;ac:
d
ad:X	ad;ae:X	ae;af:X	af;ag:X	ag

TEXT ·Fn11872(SB),$80-20
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),H;B	·_consts+648(SB),N;A(N)(H*1),N;C	116(N),M;A(M)(H*1),R;A	R,56a;C	1(R),K;A	K,(H)(M*1);B	·_consts+656(SB),M;A(M)(H*1),K;I	K,R;AO	a0;A	K,F;y$4,F;X	a8;a0:W$124,N;A(N)(H*1),N;a1:A	J,M;C	8(J),K;P(K)(H*1),K;A(H)(M*1),O;I	K,$6;V	a3;B	·_consts+664(SB),K;n	K,H;E(H),H;B	64(D),K;g	K,H;z	a6;B	56(D),K;w$4,H;B(K)(H*1),T;B	8(K)(H*1),F;B	Ty1(SB),H;g	T,H;V	a5;B	M,64a;A	N,52a;B(F),G;A	O,J;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),G;B	64a,F;A	D,(G)(F*1);C	4(D),F;P(F)(G*1),F;AE$6,F;AH	a2
A	l0+8(FP),J
A	52a,N;A	56a,R;B	G,H;A	D,O;X	a3;a2:
A	l0+8(FP),F
C	9(F),J;t$0,(G)(J*1);A	F,J;A	52a,N;A	56a,R;B	G,H;A	D,O;a3:C	4(J),G;B(H)(G*1),G;A	R,D;y$4,R;C(N)(R*1),F;C(N)(R*1),J;C	12(J),J;A	J,J;A$0,(H)(J*1);C(N)(R*1),J;C	4(J),J;A	J,J;B	G,(H)(J*1);A	F,G;A	O,(H)(G*1)
A D,r0+16(FP)
d
a4:U	D,D
A D,r0+16(FP)
d
a5:B	T,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a6:S	Tbnd(SB);a7:A	F,K;A	G,F;a8:C	256(F),G;C	16(K),F;I	R,F;AF	a7;A	F,(H)(M*1);C	124(N),F;A	F,60a;A(F)(H*1),J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),H;A	60a,M;A	D,(H)(M*1)
A	l0+8(FP),J
A	56a,R;A	D,N;B	F,D;X	a1

TEXT ·Fn11980(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-16(M),R;A	R,80(D);C	28(J),K;A(K)(F*1),K;L	K,K;V	a1
A	G,l1+12(FP)
C	16(J),K;A(K)(F*1),K;C	16(K),O;A(O)(F*1),O;B	·_consts+672(SB),T;A(T)(F*1),T;I	T,O;Z	a4;C	16(T),Y;P(Y)(F*1),Y;AE$0,Y;AF	a7;C	312(O),Y;A(Y)(F*1),Y;L	Y,Y;Z	a0;W$328,O;A(O)(F*1),O;AK	Y;X	ac;a0:U	Y,Y;X	a8;a1:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:
d
a3:A	76a,D;A	D,80(G)
d
a4:B	·_consts+192(SB),O;A(O)(F*1),O;W$108,O;A(O)(F*1),N;A	T,J;A	K,G;U	H,H;A	R,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11639(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),G;C	8(D),J;A(J)(G*1),J;L$65280,J;Z	a6;P	BL,J;I	J,$10;V	a5;A	D,D;A(D)(G*1),D;C	17(D),J;P(J)(G*1),J;W$8,D;L	J,J;Z	a6;a5:A	D,J;A(G)(J*1),J;v(G)(J*1);a6:A	D,J;B(G)(J*1),J;W$8,D;A(D)(G*1),D
A	l1+12(FP),H
C	8(H),N;A	D,(G)(N*1);A	H,D;B	J,(G)(D*1);B	F,G;X	a3;a7:W$8,O;A(O)(F*1),O;I	O,T;AQ	R13B;P	R13B,Y;Z	a8;L	O,O;V	a7;a8:AE$0,Y;AF	a9;A$28091028,J;X	aa;a9:A$28091152,J;aa:A	J,O;A(O)(F*1),T;X	a4;ab:W$4,O;AK	Y;ac:A	O,c;A(c)(F*1),c;I	c,T;AQ	R15B;P	R15B,c;Z	ad;L	Y,Y;V	ab;A	c,Y;X	a8;ad:A	c,Y;X	a8

TEXT ·Fn11981(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-16(M),R;A	R,80(D);C	28(J),K;A(K)(F*1),K;L	K,K;V	a1
A	G,l1+12(FP)
C	16(J),K;A(K)(F*1),K;C	16(K),O;A(O)(F*1),O;B	·_consts+672(SB),T;A(T)(F*1),T;I	T,O;Z	a4;C	16(T),Y;P(Y)(F*1),Y;AE$0,Y;AF	a7;C	312(O),Y;A(Y)(F*1),Y;L	Y,Y;Z	a0;W$328,O;A(O)(F*1),O;AK	Y;X	ac;a0:U	Y,Y;X	a8;a1:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:
d
a3:A	76a,D;A	D,80(G)
d
a4:B	·_consts+192(SB),O;A(O)(F*1),O;W$124,O;A(O)(F*1),N;A	T,J;A	K,G;U	H,H;A	R,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11639(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),G;C	8(D),J;A(J)(G*1),J;L$65280,J;Z	a6;P	BL,J;I	J,$10;V	a5;A	D,D;A(D)(G*1),D;C	17(D),J;P(J)(G*1),J;W$8,D;L	J,J;Z	a6;a5:A	D,J;A(G)(J*1),J;v(G)(J*1);a6:A	D,J;B(G)(J*1),J;W$8,D;A(D)(G*1),D
A	l1+12(FP),H
C	8(H),N;A	D,(G)(N*1);A	H,D;B	J,(G)(D*1);B	F,G;X	a3;a7:W$8,O;A(O)(F*1),O;I	O,T;AQ	R13B;P	R13B,Y;Z	a8;L	O,O;V	a7;a8:AE$0,Y;AF	a9;A$28091028,J;X	aa;a9:A$28091152,J;aa:A	J,O;A(O)(F*1),T;X	a4;ab:W$4,O;AK	Y;ac:A	O,c;A(c)(F*1),c;I	c,T;AQ	R15B;P	R15B,c;Z	ad;L	Y,Y;V	ab;A	c,Y;X	a8;ad:A	c,Y;X	a8

TEXT ·Fn11982(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-16(M),R;A	R,80(D);C	28(J),K;A(K)(F*1),K;L	K,K;V	a1
A	G,l1+12(FP)
C	16(J),K;A(K)(F*1),K;C	16(K),O;A(O)(F*1),O;B	·_consts+672(SB),T;A(T)(F*1),T;I	T,O;Z	a4;C	16(T),Y;P(Y)(F*1),Y;AE$0,Y;AF	a7;C	312(O),Y;A(Y)(F*1),Y;L	Y,Y;Z	a0;W$328,O;A(O)(F*1),O;AK	Y;X	ac;a0:U	Y,Y;X	a8;a1:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:
d
a3:A	76a,D;A	D,80(G)
d
a4:B	·_consts+192(SB),O;A(O)(F*1),O;W$116,O;A(O)(F*1),N;A	T,J;A	K,G;U	H,H;A	R,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11639(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),G;C	8(D),J;A(J)(G*1),J;L$65280,J;Z	a6;P	BL,J;I	J,$10;V	a5;A	D,D;A(D)(G*1),D;C	17(D),J;P(J)(G*1),J;W$8,D;L	J,J;Z	a6;a5:A	D,J;A(G)(J*1),J;v(G)(J*1);a6:A	D,J;B(G)(J*1),J;W$8,D;A(D)(G*1),D
A	l1+12(FP),H
C	8(H),N;A	D,(G)(N*1);A	H,D;B	J,(G)(D*1);B	F,G;X	a3;a7:W$8,O;A(O)(F*1),O;I	O,T;AQ	R13B;P	R13B,Y;Z	a8;L	O,O;V	a7;a8:AE$0,Y;AF	a9;A$28091028,J;X	aa;a9:A$28091152,J;aa:A	J,O;A(O)(F*1),T;X	a4;ab:W$4,O;AK	Y;ac:A	O,c;A(c)(F*1),c;I	c,T;AQ	R15B;P	R15B,c;Z	ad;L	Y,Y;V	ab;A	c,Y;X	a8;ad:A	c,Y;X	a8

TEXT ·Fn11987(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-16(M),R;A	R,80(D);C	28(J),K;A(K)(F*1),K;L	K,K;V	a1
A	G,l1+12(FP)
C	16(J),K;A(K)(F*1),K;C	16(K),O;A(O)(F*1),O;B	·_consts+672(SB),T;A(T)(F*1),T;I	T,O;Z	a4;C	16(T),Y;P(Y)(F*1),Y;AE$0,Y;AF	a7;C	312(O),Y;A(Y)(F*1),Y;L	Y,Y;Z	a0;W$328,O;A(O)(F*1),O;AK	Y;X	ac;a0:U	Y,Y;X	a8;a1:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:
d
a3:A	76a,D;A	D,80(G)
d
a4:B	·_consts+192(SB),O;A(O)(F*1),O;W$104,O;A(O)(F*1),N;A	T,J;A	K,G;A$1,H;A	R,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11639(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),G;C	8(D),J;A(J)(G*1),J;L$65280,J;Z	a6;P	BL,J;I	J,$10;V	a5;A	D,D;A(D)(G*1),D;C	17(D),J;P(J)(G*1),J;W$8,D;L	J,J;Z	a6;a5:A	D,J;A(G)(J*1),J;v(G)(J*1);a6:A	D,J;B(G)(J*1),J;W$8,D;A(D)(G*1),D
A	l1+12(FP),H
C	8(H),N;A	D,(G)(N*1);A	H,D;B	J,(G)(D*1);B	F,G;X	a3;a7:W$8,O;A(O)(F*1),O;I	O,T;AQ	R13B;P	R13B,Y;Z	a8;L	O,O;V	a7;a8:AE$0,Y;AF	a9;A$28091028,J;X	aa;a9:A$28091152,J;aa:A	J,O;A(O)(F*1),T;X	a4;ab:W$4,O;AK	Y;ac:A	O,c;A(c)(F*1),c;I	c,T;AQ	R15B;P	R15B,c;Z	ad;L	Y,Y;V	ab;A	c,Y;X	a8;ad:A	c,Y;X	a8

TEXT ·Fn11989(SB),$56-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),N;C-16(N),F;B	32(D),H;A	F,80(D);A	G,M;X	a1;a0:A	R,G;a1:C	8(G),R;A(R)(H*1),R;L	R,R;V	a0;C	4(G),R;A(R)(H*1),R;C	16(R),K;A(K)(H*1),K;I	K,$5;V	a2;C	20(R),K;A(H)(K*1),K;W$24,R;A	R,R;P(H)(R*1),R;U$1869771333,K;U$114,R;AC	R,K;L	K,K;V	a4;X	a3;a2:I	K,$9;V	a4;C	20(R),K;W$28,R;A	R,R;P(H)(R*1),R;B$8028075836850796613,O;BH(H)(K*1),O;BH$110,R;BG	R,O;AY	O,O;V	a4;a3:A	N,80(D);U	D,D
A D,r0+16(FP)
d
a4:C	16(M),R;A(R)(H*1),R;AE$1,R;AF	a5;A$8502995,G;X	a8;a5:AE$0,R;AF	a6;A$8996001,G;X	a8;a6:AE$28,R;AF	a7;A$8771524,G;X	a8;a7:A$8549520,G;a8:
B	D,m+0(FP)
W$4,M;A(M)(H*1),M;C	4(J),K;A(K)(H*1),K;C-8(N),O;A	K,(H)(O*1);C-12(N),K;A	M,(H)(K*1);A	F,M;A	G,(H)(M*1);L$268435456,R;A$9080329,G;A$9204371,H;s	H,G;A$1,J;A	F,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;S Hp10(SB);X	aa;a9:U	D,D
A D,r0+16(FP)
d
aa:X	aa

TEXT ·Fn12244(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(G),M;A(M)(F*1),M;C	4(G),R;A(R)(F*1),N;C	8(N),R;A(R)(F*1),R;C(M)(J*1),H;I	R,$4;Z	a1;I	R,$5;V	a2;C(M)(J*1),M;C	8(M),M;A	M,M;A(F)(M*1),M;I	M,$5;Z	a0;I	M,$4;V	a2;A	N,N;A	H,H;B(F)(H*1),H;r(F)(N*1),X0;AI	X1,X1;AN	H,X1;X	a5;a0:A	N,N;A	H,H;r(F)(N*1),X0;r(F)(H*1),X1;X	a5;a1:C(M)(J*1),M;C	8(M),M;A	M,M;A(F)(M*1),M;I	M,$4;Z	a6;I	M,$5;Z	a4;a2:
B	D,m+0(FP)
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn12243(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;U	D,D
A D,r0+16(FP)
d
a3:
A D,r0+16(FP)
d
a4:A	N,N;B(F)(N*1),N;A	H,H;r(F)(H*1),X1;AI	X0,X0;AN	N,X0;a5:AB	X0,X1;AO	a8;X	a7;a6:A	N,N;B(F)(N*1),N;A	H,H;B(F)(H*1),H;g	H,N;AR	a8;a7:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$2,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d
a8:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$3,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d

TEXT ·Fn12247(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(G),M;C	4(G),R;A(R)(F*1),R;C(R)(J*1),K;C	8(K),K;A	K,K;A(F)(K*1),K;A(M)(F*1),H;C(R)(J*1),N;I	K,$4;Z	a1;I	K,$5;V	a2;C	8(H),M;A(F)(M*1),M;I	M,$5;Z	a0;I	M,$4;V	a2;A	N,N;A	H,H;B(F)(H*1),H;r(F)(N*1),X0;AI	X1,X1;AN	H,X1;X	a5;a0:A	N,N;A	H,H;r(F)(N*1),X0;r(F)(H*1),X1;X	a5;a1:C	8(H),M;A(F)(M*1),M;I	M,$4;Z	a6;I	M,$5;Z	a4;a2:
B	D,m+0(FP)
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn12243(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;U	D,D
A D,r0+16(FP)
d
a3:
A D,r0+16(FP)
d
a4:A	N,N;B(F)(N*1),N;A	H,H;r(F)(H*1),X1;AI	X0,X0;AN	N,X0;a5:AB	X0,X1;AO	a8;X	a7;a6:A	N,N;B(F)(N*1),N;A	H,H;B(F)(H*1),H;g	H,N;AR	a8;a7:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$2,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d
a8:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$3,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d

TEXT ·Fn12250(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(G),M;A(M)(F*1),M;C	4(G),R;A(R)(F*1),R;C(R)(J*1),K;C	8(K),K;A	K,K;A(K)(F*1),K;C(M)(J*1),H;C(R)(J*1),N;I	K,$4;Z	a1;I	K,$5;V	a2;C(M)(J*1),M;C	8(M),M;A	M,M;A(F)(M*1),M;I	M,$5;Z	a0;I	M,$4;V	a2;A	N,N;A	H,H;B(F)(H*1),H;r(F)(N*1),X0;AI	X1,X1;AN	H,X1;X	a5;a0:A	N,N;A	H,H;r(F)(N*1),X0;r(F)(H*1),X1;X	a5;a1:C(M)(J*1),M;C	8(M),M;A	M,M;A(F)(M*1),M;I	M,$4;Z	a6;I	M,$5;Z	a4;a2:
B	D,m+0(FP)
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn12243(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;U	D,D
A D,r0+16(FP)
d
a3:
A D,r0+16(FP)
d
a4:A	N,N;B(F)(N*1),N;A	H,H;r(F)(H*1),X1;AI	X0,X0;AN	N,X0;a5:AB	X0,X1;AO	a8;X	a7;a6:A	N,N;B(F)(N*1),N;A	H,H;B(F)(H*1),H;g	H,N;AR	a8;a7:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$2,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d
a8:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$3,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d

TEXT ·Fn12255(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(G),M;A(M)(F*1),M;C	4(G),R;A(R)(F*1),N;C	8(N),R;A(R)(F*1),R;C(M)(J*1),H;I	R,$4;Z	a1;I	R,$5;V	a2;C(M)(J*1),M;C	8(M),M;A	M,M;A(F)(M*1),M;I	M,$5;Z	a0;I	M,$4;V	a2;A	N,N;A	H,H;B(F)(H*1),H;r(F)(N*1),X0;AI	X1,X1;AN	H,X1;X	a5;a0:A	N,N;A	H,H;r(F)(N*1),X0;r(F)(H*1),X1;X	a5;a1:C(M)(J*1),M;C	8(M),M;A	M,M;A(F)(M*1),M;I	M,$4;Z	a6;I	M,$5;Z	a4;a2:
B	D,m+0(FP)
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn12254(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;U	D,D
A D,r0+16(FP)
d
a3:
A D,r0+16(FP)
d
a4:A	N,N;B(F)(N*1),N;A	H,H;r(F)(H*1),X1;AI	X0,X0;AN	N,X0;a5:AB	X0,X1;AF	a8;X	a7;a6:A	N,N;B(F)(N*1),N;A	H,H;B(F)(H*1),H;g	H,N;AJ	a8;a7:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$2,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d
a8:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$3,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d

TEXT ·Fn12258(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(G),M;C	4(G),R;A(R)(F*1),R;C(R)(J*1),K;C	8(K),K;A	K,K;A(F)(K*1),K;A(M)(F*1),H;C(R)(J*1),N;I	K,$4;Z	a1;I	K,$5;V	a2;C	8(H),M;A(F)(M*1),M;I	M,$5;Z	a0;I	M,$4;V	a2;A	N,N;A	H,H;B(F)(H*1),H;r(F)(N*1),X0;AI	X1,X1;AN	H,X1;X	a5;a0:A	N,N;A	H,H;r(F)(N*1),X0;r(F)(H*1),X1;X	a5;a1:C	8(H),M;A(F)(M*1),M;I	M,$4;Z	a6;I	M,$5;Z	a4;a2:
B	D,m+0(FP)
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn12254(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;U	D,D
A D,r0+16(FP)
d
a3:
A D,r0+16(FP)
d
a4:A	N,N;B(F)(N*1),N;A	H,H;r(F)(H*1),X1;AI	X0,X0;AN	N,X0;a5:AB	X0,X1;AF	a8;X	a7;a6:A	N,N;B(F)(N*1),N;A	H,H;B(F)(H*1),H;g	H,N;AJ	a8;a7:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$2,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d
a8:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$3,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d

TEXT ·Fn12261(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(G),M;A(M)(F*1),M;C	4(G),R;A(R)(F*1),R;C(R)(J*1),K;C	8(K),K;A	K,K;A(K)(F*1),K;C(M)(J*1),H;C(R)(J*1),N;I	K,$4;Z	a1;I	K,$5;V	a2;C(M)(J*1),M;C	8(M),M;A	M,M;A(F)(M*1),M;I	M,$5;Z	a0;I	M,$4;V	a2;A	N,N;A	H,H;B(F)(H*1),H;r(F)(N*1),X0;AI	X1,X1;AN	H,X1;X	a5;a0:A	N,N;A	H,H;r(F)(N*1),X0;r(F)(H*1),X1;X	a5;a1:C(M)(J*1),M;C	8(M),M;A	M,M;A(F)(M*1),M;I	M,$4;Z	a6;I	M,$5;Z	a4;a2:
B	D,m+0(FP)
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn12254(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;U	D,D
A D,r0+16(FP)
d
a3:
A D,r0+16(FP)
d
a4:A	N,N;B(F)(N*1),N;A	H,H;r(F)(H*1),X1;AI	X0,X0;AN	N,X0;a5:AB	X0,X1;AF	a8;X	a7;a6:A	N,N;B(F)(N*1),N;A	H,H;B(F)(H*1),H;g	H,N;AJ	a8;a7:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$2,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d
a8:C	12(G),H;A(F)(H*1),H;C(J)(H*1),J;C	8(J),J;A	J,J;A$3,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d

TEXT ·Fn12272(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,M;A	G,(F)(M*1);C	8(G),R;A(R)(F*1),R;C	4(G),K;A(K)(F*1),K;C(K)(J*1),O;C	9(O),O;A	O,O;P(O)(F*1),O;C(R)(J*1),G;C(K)(J*1),T;L	O,O;Z	a0
B	D,m+0(FP)
B	M,48a;C(K)(J*1),K;C	8(K),K;A	K,K;P(K)(F*1),K;I	K,$10;V	a2;A	T,K;A(K)(F*1),K;C	24(K),O;A(F)(O*1),O;L	O,O;V	a1;C	17(K),H;P(H)(F*1),H;C	8(K),N;L	H,H;V	a3;A	N,T;a0:A	G,G;B(F)(G*1),G;C(R)(J*1),J;C	8(J),J;A	J,J;A(J)(F*1),J;C	8(T),H;A	J,(F)(H*1);A	T,J;B	G,(F)(J*1);X	a7;a1:C	12(J),M;A(M)(F*1),M;W$4,M;A(F)(M*1),H;l$31,H;A	T,J;A$2,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn12093(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),F;B	48a,M;X	a7;a2:A	T,N;a3:A	G,G;A(F)(G*1),G;C(R)(J*1),H;C	4(H),H;A	H,H;B(H)(F*1),H;C	4(N),R;B	H,(F)(R*1);A	N,H;A(H)(F*1),J;A	G,(F)(H*1);A	J,G;A(G)(F*1),H;C-1(H),N;A	N,(F)(G*1);I	H,$1;Z	a4;C	4(J),G;A(F)(G*1),G;L$-1008,G;V	a7;B D,(f);A J,8a;S ·gcasmFwdFn13207(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;B	48a,M;X	a7;a4:B D,(f);A J,8a;S ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:U	D,D
A D,r0+16(FP)
d
a6:B	32(G),F;B	48a,M;a7:A(F)(M*1),D;W$28,D
A D,r0+16(FP)
d

TEXT ·Fn12384(SB),$96-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,R;A	G,(F)(R*1);C	4(G),K;A(K)(F*1),O;C(O)(J*1),T;C	8(T),T;A	T,T;P(T)(F*1),T;W	J,O;I	T,$12;V	a0;A	O,T;A(T)(F*1),O;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	R,80a;A	K,76a;C	8(G),T;A(T)(F*1),T;C(T)(J*1),Y;C	8(Y),Y;A	Y,Y;P(Y)(F*1),Y;C(T)(J*1),c;L	Y,Y;V	a1
A	G,l1+12(FP)
A	O,68a;A	J,G;A	T,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn12090(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
B	80a,R;A	76a,K;A	68a,O;A$28089048,c;a1:C	32(G),T;A	T,72a;A(T)(F*1),Y;C(Y)(J*1),H;C	8(H),H;A	H,H;P(F)(H*1),H;W	J,Y;I	H,$12;V	a2;A	Y,H;A(F)(H*1),Y;a2:A	Y,N;A	G,H;A	J,M;A	O,J;A	c,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn12382(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),G;A	76a,F;A(F)(G*1),F
A	l0+8(FP),H
C(F)(H*1),N;C	9(N),N;A	N,N;P(N)(G*1),N;W	H,F;L	N,N;Z	a3;A	F,F;A(F)(G*1),N;A(N)(G*1),M;C-1(M),R;A	R,(G)(N*1);I	M,$1;V	a3;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),G
A	l0+8(FP),H
a3:A	72a,F;A(G)(F*1),F;C(F)(H*1),N;C	9(N),N;A	N,N;P(G)(N*1),N;W	H,F;L	N,N;Z	a6;A	F,F;A(G)(F*1),H;A(H)(G*1),N;C-1(N),M;A	M,(G)(H*1);I	N,$1;V	a6;A(G)(F*1),J;B D,(f);A J,8a;S ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:U	D,D
A D,r0+16(FP)
d
a5:B	32(G),G;a6:B	80a,F;A(G)(F*1),D;W$56,D
A D,r0+16(FP)
d

TEXT ·Fn12875(SB),$48-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	4(G),H;A(H)(F*1),H;C(H)(J*1),N;C	8(N),N;A	N,N;B	N,32a;P(F)(N*1),M;W	J,H;A	H,28a;L	M,M;Z	a1;I	M,$10;V	a0;A	H,H;A(F)(H*1),N;v(F)(N*1);A(H)(F*1),H;X	a2;a0:B D,(f);S ·gcasmFwdFn11437(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F;A	D,G;B$111669149698,J;B	J,(F)(G*1);C	24(D),G;A$0,(F)(G*1);B	32a,G;A(G)(F*1),J;A$778,(F)(G*1);A	28a,G;A	G,G;B(F)(G*1),H;A	D,(F)(G*1);C	16(D),G;A	J,(F)(G*1);C	8(D),G;B	H,(F)(G*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	D,H;X	a2;a1:B D,(f);S ·gcasmFwdFn11437(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F;C	24(D),G;A$0,(F)(G*1);A	D,G;B$111669149698,J;B	J,(F)(G*1);B	32a,G;A$778,(F)(G*1);A	28a,G;A	G,G;A	D,(F)(G*1);C	16(D),G;A$1,(F)(G*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	D,H;a2:C	12(G),N;A(N)(F*1),N;C(N)(J*1),M;C(N)(J*1),J;C	8(J),J;A	J,J;A$778,(F)(J*1);A	M,J;A	H,(F)(J*1);C	28(G),D
A D,r0+16(FP)
d
a3:U	D,D
A D,r0+16(FP)
d

TEXT ·Fn12876(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;B	H,72a;A	G,(F)(H*1);C	12(J),H;A(H)(F*1),H;u$-128,H;A(H)(F*1),H;C	8(G),M;A(M)(F*1),M;C(H)(M*4),H;A	H,H;A(H)(F*1),H;A	H,60a;C	4(G),M;A(F)(M*1),M;B	M,64a;A	80(D),N;A	N,56a;C-16(N),R;A	R,80(D);A(M)(F*1),G;B	·_consts+680(SB),M;A(M)(F*1),J;C-8(N),M;A$13,(F)(M*1);A	R,M;A	H,(F)(M*1);A	R,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13284(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),H;L	D,D;Z	a3;A	60a,J;C	84(J),N;A(N)(H*1),N;L	N,N;Z	a0;A	N,N;v(H)(N*1);a0:C	8(J),N;A(N)(H*1),N;L	N,N;Z	a1;C	4(N),M;P(M)(H*1),M;AE$6,M;AH	a1;A	N,N;v(H)(N*1);a1:B	·_consts+688(SB),N;P(N)(H*1),N;I	N,$1;V	a2;B	64a,N;A(N)(H*1),G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13611(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),H;a2:A	56a,G;A	G,80(F);B	72a,G;A(H)(G*1),D;W$28,D
A D,r0+16(FP)
d
a3:B	64a,M;A(M)(H*1),J;B	F,D;A	60a,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11830(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;S Hp10(SB);X	a5;a4:U	D,D
A D,r0+16(FP)
d
a5:X	a5

TEXT ·Fn12997(SB),$56-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,32a;C-16(H),N;A	N,80(D);A	J,M;B	M,40a;A	G,(F)(M*1);C	4(G),R;A(R)(F*1),K;C(K)(J*1),O;C	8(O),O;A	O,O;P(O)(F*1),O;W	J,K;I	O,$8;Z	ai;I	O,$10;V	a0;A	K,T;A(F)(T*1),K;C	16(K),T;P(T)(F*1),O;W$8,K;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	R,36a;P	R11B,O;W$-2,O;E	O,O;g	O,$17;AO	ag;AS ·Fn12997_jt149(SB),T;X(T)(O*8);AA$0x0F;AA$0x1F;AA$0x80;Aj$0x5D30801D;AA$0x0F;AA$0x1F;AA$0x80;Aj$0xA2CF7FE2;X a1;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x5D2D6847;AA$0x0F;AA$0x1F;AA$0x80;Aj$0xA2D297B8;X a2;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x5D2A42D9;AA$0x0F;AA$0x1F;AA$0x80;Aj$0xA2D5BD26;X a3;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x5D280D02;AA$0x0F;AA$0x1F;AA$0x80;Aj$0xA2D7F2FD;X a4;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x62295ACC;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x9DD6A533;X a5;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x622C77BB;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x9DD38844;X a6;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x622C6A23;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x9DD395DC;X a7;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x6235930F;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x9DCA6CF0;X a8;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x6241121B;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x9DBEEDE4;X ad;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x6237C580;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x9DC83A7F;X a9;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x622F965D;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x9DD069A2;X aa;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x6232A91A;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x9DCD56E5;X ab;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x62329B82;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x9DCD647D;X ac;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x62440B5B;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x9DBBF4A4;X ae;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x65FC234B;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x9A03DCB4;X af;a1:A$8905609,K;X	ah;a2:A$8879606,K;X	ah;a3:A$8482294,K;X	ah;a4:A$8524692,K;X	ah;a5:A$8850815,K;X	ah;a6:A$8423666,K;X	ah;a7:A	K,K;A(K)(F*1),K;W$16,K;A(K)(F*1),K;W$4,K;A(K)(F*1),K;W$20,K;X	ah;a8:A$8987399,K;X	ah;a9:A$8952984,K;X	ah;aa:A$8952703,K;X	ah;ab:A$9017202,K;X	ah;ac:A$9023364,K;X	ah;ad:S Hp10(SB);X	ao;ae:A$8787396,K;X	ah;af:A$8524527,K;X	ah;ag:A$8793884,K;ah:A	N,H;A	K,(F)(H*1);A$8753820,J;A	N,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13878(SB)
B	m+0(FP),D
I	40(D),$0;V	al;B	32(D),F
A	l1+12(FP),G
W$12,G;A(G)(F*1),G
A	l0+8(FP),H
W	H,G;A	H,J;A	32a,H;B	40a,M;A	36a,R;U	N,N;X	ak;ai:W$12,G;A(G)(F*1),G;W	J,G;A	K,N;A(F)(N*1),N;W$16,N;A(F)(N*1),N;W$4,N;A(N)(F*1),N;A	G,K;A	N,(F)(K*1);C	4(N),K;P(F)(K*1),K;AE$6,K;AF	aj;A$6,N;X	ak;aj:A	N,N;v(F)(N*1);A$262,N;ak:W$8,G;A	N,(F)(G*1);A(F)(R*1),G;C(J)(G*1),N;C	9(N),N;A	N,N;P(F)(N*1),N;W	J,G;L	N,N;Z	an;A	G,G;A(F)(G*1),N;A(N)(F*1),R;C-1(R),K;A	K,(F)(N*1);I	R,$1;V	an;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Z	am;al:U	D,D
A D,r0+16(FP)
d
am:B	32(G),F;B	G,D;A	32a,H;B	40a,M;an:A(F)(M*1),G;A	H,80(D);C	28(G),D
A D,r0+16(FP)
d
ao:X	ao

TEXT ·Fn13175(SB),$80-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;B	F,64a;A	80(D),F;A	F,52a;C-112(F),H;A	H,60a;A	H,80(D);W$-104,F;A	F,56a;A	J,G;A$104,N;A	F,J;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	60a,J;A	J,F;B	64a,H;A$1,(H)(F*1);A	52a,F;C-8(F),M;A$0,(H)(M*1);W$-108,F;A	56a,M;A	M,(H)(F*1)
B	m+0(FP),D
B D,(f);A J,8a;S ·gcasmFwdFn13524(SB)
B	m+0(FP),D
I	40(D),$0;V	a0;A$28093036,J;A	56a,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13516(SB)
B	m+0(FP),F
I	40(F),$0;Z	a1;a0:
d
a1:B	32(F),D;A	52a,G;C-48(G),J;A(J)(D*1),J;L	J,J;Z	a2;B	·_consts+696(SB),J;AC$1,(D)(J*1);a2:C-44(G),J;A(J)(D*1),J;L	J,J;Z	a3;B	·_consts+696(SB),J;AC$2,(D)(J*1);a3:C-64(G),J;A(J)(D*1),J;L	J,J;Z	a4;B	·_consts+696(SB),J;AC$4,(D)(J*1);a4:C-32(G),J;A(J)(D*1),J;L	J,J;Z	a5;B	·_consts+696(SB),J;AC$8,(D)(J*1);a5:C-28(G),J;A(J)(D*1),J;L	J,J;Z	a6;B	·_consts+696(SB),J;AC$16,(D)(J*1);a6:A	G,80(F)
d

TEXT ·Fn1337(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,M;u	N,H;I	H,$65536;AJ	a0;S Hp10(SB);X	ad;a0:C-32(M),H;B	32(D),N;A	H,80(D);L	J,J;V	a1;U	H,H;X	a3;a1:A	J,H;A(H)(N*1),H;L	H,H;V	a2;U	H,H;X	a3;a2:A	H,H;A(H)(N*1),H;a3:
B	D,m+0(FP)
L	H,H;Z	a8;C	8(G),M;P(M)(N*1),M;I	M,$1;V	a4;A$28094516,G;a4:A	G,M;C	4(J),R;A(R)(N*1),R;A(M)(N*1),J;L	R,R;Z	a5;C	24(R),M;P(M)(N*1),M;I	M,$2;V	a5;C	16(J),M;A(N)(M*1),M;I	M,$3;V	a7;C	20(J),M;k(N)(M*1),M;C	22(J),R;A	R,R;P(R)(N*1),R;U$11825,M;A	R,K;U$48,R;AC	M,R;L	R,R;Z	a5;U$49,K;AC	M,K;L	K,K;V	a7;a5:W$56,H;A	H,52a;A(H)(N*1),M;L	M,M;Z	a6;B	·_consts+8(SB),R;n	R,N;E(N),N;B	64(D),R;g	R,N;z	ac;B	56(D),R;w$4,N;B(R)(N*1),K;B	8(R)(N*1),F;B	Ty4(SB),N;g	K,N;V	ab;A	J,48a;B(F),G;A	M,J;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	aa;A	48a,J;a6:W$20,J;B D,(f);A J,8a;S ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	aa;B	32(G),F;A	52a,J;A	D,(F)(J*1);U	D,D;X	a9;a7:A$8742514,J;U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13880(SB)
B	m+0(FP),F
I	40(F),$0;V	aa;B	F,G;A$-1,D;X	a9;a8:A$11,J;A$1,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;V	aa;B	F,G;A$-1,D;a9:W$32,80(G)
A D,r0+16(FP)
d
aa:U	D,D
A D,r0+16(FP)
d
ab:B	K,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);ad:X	ad

TEXT ·Fn13423(SB),$64-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,M;u	N,H;I	H,$65536;AJ	a0;S Hp10(SB);X	ag;a0:
B	D,m+0(FP)
A	M,52a;C-16(M),H;B	32(D),N;A	H,80(D);I	G,$1;V	a1;C	38(J),R;P(R)(N*1),R;I	R,$1;Z	a3;a1:C	20(J),R;A(R)(N*1),R;L	R,R;V	a4;B	·_consts+640(SB),H;B	·_consts+704(SB),R;P(N)(R*1),R;A(H)(N*1),H;I	R,$1;V	a2;B	64(D),N;E	H,H;g	N,H;z	af;B	56(D),N;w$4,H;B(H)(N*1),R;B	8(H)(N*1),F;B	Ty5(SB),J;g	R,J;V	ae;B(F),H;A$9339023,J;A$15,G;q$-24;S	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a6;X	a7;a2:B	64(D),N;E	H,H;g	N,H;z	ad;B	56(D),N;w$4,H;B(H)(N*1),R;B	8(H)(N*1),F;B	Ty5(SB),J;g	R,J;V	ac;B(F),H;A$8882296,J;A$8,G;q$-24;S	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a6;X	a7;a3:C	24(J),K;A(K)(N*1),R;a4:B	·_consts+704(SB),K;P(N)(K*1),K;C	20(R),J;I	K,$1;V	a5;A	H,R;A	J,(N)(R*1);C-12(M),R;A	J,(N)(R*1);B	·_consts+712(SB),R;n	R,N;E(N),N;B	64(D),R;g	R,N;z	ab;B	56(D),R;w$4,N;B(N)(R*1),K;B	8(N)(R*1),F;B	Ty5(SB),J;g	K,J;V	aa;B(F),N;A$9338493,J;A	H,G;q$-24;S	N;q$24
B	m+0(FP),H
I	40(H),$0;Z	a7;X	a6;a5:A	J,48a;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;n	·_consts+640(SB),F;E(F),F;B	64(G),H;g	H,F;z	a9;B	56(G),H;w$4,F;B(F)(H*1),N;B	8(F)(H*1),F;B	Ty5(SB),J;g	N,J;V	a8;B(F),H;A	48a,J;A	D,N;B	G,D;A	N,G;q$-24;S	H;q$24
B	m+0(FP),H
I	40(H),$0;Z	a7;a6:
d
a7:A	52a,D;A	D,80(H)
d
a8:B	N,D;B	Ty2(SB),G;S	Tsig(SB);a9:S	Tbnd(SB);aa:B	K,D;B	Ty2(SB),G;S	Tsig(SB);ab:S	Tbnd(SB);ac:B	R,D;B	Ty2(SB),G;S	Tsig(SB);ad:S	Tbnd(SB);ae:B	R,D;B	Ty2(SB),G;S	Tsig(SB);af:S	Tbnd(SB);ag:X	ag

TEXT ·Fn13440(SB),$48-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;C	96(J),H;P(H)(F*1),M;L	M,M;V	a0;A	G,G;W$48,J;A	J,(F)(G*1);A$1,G;X	a7;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,36a;B	·_consts+720(SB),M;A(F)(M*1),M;B	·_consts+728(SB),R;A	M,(F)(R*1);C	57(J),M;P(M)(F*1),M;L	M,M;Z	a2;B	·_consts+728(SB),M;A(F)(M*1),M;B	·_consts+736(SB),R;A(F)(R*1),R;I	R,M;V	a1;A$28090392,J;B D,(f);A J,8a;S ·gcasmFwdFn13218(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;B	·_consts+728(SB),G;A(F)(G*1),M
A	l1+12(FP),G
A	l0+8(FP),J
A	36a,H
A	l2+16(FP),N
a1:C	48(J),R;B(R)(F*1),R;C	56(J),K;A(K)(F*1),K;C	8(M),O;A	K,(F)(O*1);A	M,M;B	R,(F)(M*1);B	·_consts+728(SB),M;W$16,(F)(M*1);a2:C	97(J),M;P(M)(F*1),M;L	M,M;Z	a6;B	·_consts+728(SB),M;A(F)(M*1),M;B	·_consts+736(SB),R;A(F)(R*1),R;I	R,M;V	a5;A$28090392,J;B D,(f);A J,8a;S ·gcasmFwdFn13218(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:U	D,D
A D,r0+24(FP)
d
a4:B	32(G),F;B	·_consts+728(SB),G;A(F)(G*1),M
A	l1+12(FP),G
A	l0+8(FP),J
A	36a,H
A	l2+16(FP),N
a5:W$88,J;B(J)(F*1),J;A(F)(H*1),H;C	8(M),R;A	H,(F)(R*1);A	M,H;B	J,(F)(H*1);B	·_consts+728(SB),J;W$16,(F)(J*1);a6:B	·_consts+720(SB),J;A(F)(J*1),J;A	G,G;A	J,(F)(G*1);B	·_consts+728(SB),G;A(F)(G*1),G;u	J,G;AU$4,G;a7:A	N,J;A	G,(F)(J*1);U	D,D
A D,r0+24(FP)
d

TEXT ·Fn13520(SB),$88-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	J,F;B$0,(G)(F*1);C	8(J),F;A$0,(G)(F*1);B	·_consts+744(SB),H;P(G)(H*1),H;C	20(J),N;t	SIB,(G)(N*1);B	·_consts+752(SB),M;A(M)(G*1),M;C	16(J),R;A	M,(G)(R*1);B	·_consts+760(SB),M;A(M)(G*1),M;C	12(J),R;A	M,(G)(R*1);B	·_consts+768(SB),K;A(K)(G*1),G;L	G,G;Z	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,68a;A	N,64a;A	R,60a;X	a2;a0:
d
a1:A	64a,O;P(F)(O*1),T;B	G,D;A	M,F;A	K,J;A	N,M;A	T,H;A	R,G;A	O,N;A	60a,R;a2:A	G,56a;P	SIB,H;W$11,M;L	H,H;Z	a3;A	M,J;B D,(f);A J,8a;S ·gcasmFwdFn11413(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),F;X	a4;a3:A	M,J;B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),F;a4:A	D,H;A$0,(F)(H*1)
A	l0+8(FP),H
C	4(H),M;A(M)(F*1),R;C	4(D),K;A	R,(F)(K*1);L	R,R;A	H,K;s	R,H;A	H,H;A	D,(F)(H*1);A	D,(F)(M*1);A	60a,H;A(F)(H*1),N;L	N,N;Z	a5;B	F,72a;A	N,52a;C	8(D),J;A	56a,F;W$8,F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
B	m+0(FP),G
B	72a,F;A	60a,H;A	52a,N
A	l0+8(FP),K
a5:A	68a,M;v(F)(M*1);A	56a,R;A	R,R;A(F)(R*1),R;L	R,R;V	a1;X	a0;a6:
d

TEXT ·Fn1358(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,64a;C-16(N),H;A	H,80(D);C	28(J),M;A(F)(M*1),M;I	M,$1;V	a5
A	G,l1+12(FP)
C	56(J),M;P(F)(M*1),M;C	48(J),R;I	M,$6;V	a0;A	R,M;A(M)(F*1),M;X	a1;a0:
A	J,l0+8(FP)
A	H,76a;A	R,72a;A	R,J;A$1,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;Z	a4;B	32(F),H
A	l1+12(FP),G
A	l0+8(FP),J
A	64a,N;B	H,F;A	D,M
B	m+0(FP),D
A	76a,H;a1:C	16(J),R;A(R)(F*1),R;C-16(R),K;A	K,O;A(O)(F*1),O;L	O,O;V	a2;C	16(R),M;A(M)(F*1),M;W$4,M;A(M)(F*1),M;A	H,R;A	M,(F)(R*1);U	J,J;A$9202913,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;X	a7;a2:A	K,68a;A	O,H;A(H)(F*1),J;C	20(M),G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15368(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;V	a3;B	F,D;A$11,J;A$1,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;X	a7;a3:A	D,J
A	l1+12(FP),G
A	68a,N;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn1735(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;X	a7;a4:B	F,D;A$9,G;A$1,F;A$4,J;A	72a,H;X	a6;a5:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$1,G;U	F,F;U	J,J;U	H,H;a6:U	N,N;A	H,M;A	J,H;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;a7:A	64a,D;A	D,80(F)
d
a8:
d

TEXT ·Fn13842(SB),$80-20
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;B	·_consts+776(SB),F;A(F)(G*1),F;A	F,56a;C	24(F),H;A(H)(G*1),J;W$16,F;A(G)(F*1),G;Aa	G;l$30,G;j$1,G;u	G,J;y$4,J;W$104,J;B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a0;A	D,64a;B	32(G),F;C	48(D),H;B$0,(F)(H*1);C	40(D),H;B$0,(F)(H*1);C	32(D),H;B$0,(F)(H*1);C	24(D),H;B$0,(F)(H*1);C	16(D),H;A	H,68a;B$0,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$0,(F)(H*1);C	56(D),J;A	J,52a;B	G,D;A	56a,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13598(SB)
B	m+0(FP),D
I	40(D),$0;V	a0;A	64a,J;U	G,G;A$501,N;A	G,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn13253(SB)
B	m+0(FP),D
I	40(D),$0;V	a0
A	l0+8(FP),G
W$-56,G;A	64a,J;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13322(SB)
B	m+0(FP),D
I	40(D),$0;V	a0;B	32(D),F;A	64a,G;C	20(G),H;A(H)(F*1),H;L	H,H;Z	a1;A	68a,N;A(N)(F*1),N;y$5,H;X	a3;a0:U	D,D
A D,r0+16(FP)
d
a1:A	52a,D
A D,r0+16(FP)
d
a2:W$-32,H;W$32,N;a3:C	8(N),M;A	M,M;P(F)(M*1),M;L	M,M;Z	a6;A	N,60a;A	H,48a;C	16(N),H;A	H,H;A(F)(H*1),J;y$3,J;A	G,F;AC$1,F;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13816(SB)
B	m+0(FP),D
I	40(D),$0;V	a0;B	32(D),F;A	60a,H;C	9(H),N;P(N)(F*1),N;L	N,N;Z	a5;A	H,N;A(N)(F*1),M;A	M,R;C	8(H),K;P(K)(F*1),O;A(R)(F*1),R;I	O,$10;V	a4;I	R,$1;V	a4;C	8(M),R;A(R)(F*1),R;C	12(M),O;A(O)(F*1),O;W$16,M;A(F)(M*1),M;A	M,(F)(K*1);C	4(H),K;A	O,(F)(K*1);A	R,(F)(N*1);L$65280,M;Z	a5;A	R,N;A(N)(F*1),N;A	R,M;A	N,R;a4:A	M,N;C	1(R),M;A	M,(F)(N*1);a5:A	64a,G;A	H,N;A	48a,H;a6:I	H,$32;V	a2;X	a1

TEXT ·Fn14025(SB),$88-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;L	J,J;Al	a2;B	·_consts+784(SB),M;A(M)(F*1),M;I	M,J;AT	a2;B	·_consts+792(SB),M;A(M)(F*1),M;L	M,M;Z	a2;C(J)(J*4),R;C(M)(R*4),K;A	K,K;A(K)(F*1),K;L	K,K;AJ	a1;C(M)(R*4),M;C	8(M),M;A	M,M;P(M)(F*1),M;I	M,$1;Z	a0;A	J,K;X	a1;a0:B	·_consts+16(SB),M;A$8,(F)(M*1);A$-1,K;a1:A	K,J;a2:L	J,J;Al	aa
B	D,m+0(FP)
B	·_consts+800(SB),M;A(M)(F*1),M;I	M,J;AT	a4;B	·_consts+808(SB),M;C(J)(J*2),R;y$2,R;W(F)(M*1),R;A	R,M;P(M)(F*1),M;L	M,M;Z	a4;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn14023(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;U	D,D
A D,r0+24(FP)
d
a3:
A D,r0+24(FP)
d
a4:A	80(D),M;C-16(M),R;A	R,80(D);C-4(M),R;A$-1,(F)(R*1);L$-24577,H;Z	a5;B	·_consts+16(SB),G;A$28,(F)(G*1);A$-1,G;X	a9;a5:
A	G,l1+12(FP)
A	N,l2+16(FP)
A	M,56a;A	R,60a;l$12,H;j$4,H;C-4(M),N;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37755(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	a6;B	·_consts+16(SB),G;A	D,(H)(G*1);B	F,D;A	56a,M;A$-1,G;X	a9;a6:
A	l1+12(FP),J
L	J,J;Z	a8
A	l2+16(FP),M
L	M,M;Z	a8;A	M,M;A(M)(H*1),N;L	N,N;Z	a7;B	H,72a;B	M,64a;B	F,D;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB)
B	m+0(FP),F
A	l1+12(FP),J
B	72a,H;B	64a,M;a7:A$16,(H)(M*1);A	J,G;Ac$0,(H)(G*1);a8:A	60a,G;A(G)(H*1),G;B	F,D;A	56a,M;a9:A	M,80(D);A	G,D
A D,r0+24(FP)
d
aa:A$-1,D
A D,r0+24(FP)
d

TEXT ·Fn14165(SB),$0-24
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),D;A	J,F;A(F)(D*1),F;L	F,F;V	a0;U	H,H;X	a2;a0:C	12(J),H;A(D)(H*1),H;C(H)(F*4),H;C-4(H),H;A	H,H;A(H)(D*1),H;Ak$28,F,N;L	H,H;Z	a1;A	H,H;AS(H)(H*1),H;AS	1(H),H;BSRQ	H,H;n$-32,H;NEGQ	H;u	H,N;C	4(N),H;X	a2;a1:C-28(N),H;a2:I	H,$53;AR	a3;A$53,H;a3:C-53(H),N;A	N,M;Am$1,M;A$2454267027,R;At	R,M;Am$35,M;I	F,M;AT	a4;C	12(J),R;A(D)(R*1),R;Ak$28,M,K;A	H,O;u	K,H;W$-53,H;A	H,K;An	H;C	1(M),T;C(R)(M*4),M;U	G,G;X	aa;a4:AI	X0,X0;a5:C	8(J),G;A(D)(G*1),D;I	N,$1024;Al	a7;r	·gcf64_7fe0000000000000(SB),X1;AM	X1,X0;I	N,$2047;AF	a6;C-1076(H),N;X	a7;a6:AM	X1,X0;I	N,$3069;A$3069,G;BI	G,N;W$-2046,N;a7:C	1023(N),G;A	G,G;w$52,G;B	G,X1;AM	X1,X0;I	D,$1;V	a8;B	X0,D;BTCQ$63,D;B	D,X0;a8:
r X0,r0+16(FP)
d
a9:W$28,H;v	T;W$4,M;W$-28,K;B	c,G;aa:A	M,R;A(D)(R*1),R;L	H,H;AJ	ab;A	K,Y;B	G,c;B	Y,G;Am	G,R;X	ac;ab:A	H,Y;B	G,c;B	Y,G;w	G,R;ac:BG	R,c;I	H,$35;AR	ad;I	T,F;Al	a9;ad:B$9007199254740991,G;ANDQ	G,c;AI	X0,X0;AN	c,X0;A	O,H;X	a5

TEXT ·Fn14436(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
AZ	AL,(D);L	G,G;Z	a1;L	N,N;Z	a1;B	32(D),H;C	8(J),M;A	J,R;A(R)(H*1),K;A(M)(H*1),O;L	K,K;V	a0;A$27832196,(H)(R*1);A$27832196,K;a0:
A	N,l2+16(FP)
A	M,68a;C(N)(O*1),R;C	1(R),R;C	12(J),O;A(O)(H*1),T;I	T,R;AF	a2;L	T,T;A$256,Y;s	T,Y;X	a4;a1:
d
a2:B	H,72a;C	4(J),F;A(H)(F*1),J;W(H)(M*1),J;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	68a,F
A	l2+16(FP),H
B	72a,M;W	H,(M)(F*1);X	a1;a3:W	Y,Y;a4:I	Y,R;AH	a3;C	4(J),R;A	K,T;A(T)(H*1),T;W$4,T;n	H,T;E(T),T;B	64(D),c;A(R)(H*1),H;g	c,T;z	a9;B	56(D),c;w$4,T;B(c)(T*1),F;B	8(c)(T*1),T;B	Ty7(SB),c;g	F,c;V	a8
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,64a;A	Y,56a;A	R,60a;B(T),M;A	K,J;A	H,G;A	Y,N;B	T,F;q$-24;S	M;q$24
B	m+0(FP),H
I	40(H),$0;V	a7;B	32(H),F;L	D,D;V	a5;B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	68a,M;B	F,H;X	a2;a5:A	64a,M;A(M)(F*1),R;A	56a,N;A	N,K;u	R,K;L	K,K;Z	a6;A	D,52a;B	F,72a;C(D)(R*1),J;B	H,D;U	G,G;A	K,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	52a,D;B	72a,F
B	m+0(FP),H
A	56a,N;A	64a,M;a6:A	N,(F)(M*1);A	60a,R;A	D,(F)(R*1);B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	68a,M;B	F,H;X	a2;a7:
d
a8:B	F,D;B	c,J;B	Ty2(SB),G;S	Tsig(SB);a9:S	Tbnd(SB);Ad	D,D

TEXT ·Fn14730(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
AZ	AL,(D);L	J,J;Z	a0;B	32(D),G;C	12(J),F;A(F)(G*1),F;L	F,F;V	a1;a0:U	D,D
A D,r0+16(FP)
d
a1:C	28(F),J;A(J)(G*1),J;L	J,J;Z	a2;A	J,J;A(J)(G*1),J;I	J,$48;Z	a3;a2:W$8,F;A(F)(G*1),F;L	F,F;V	a1;X	a0;a3:W$12,F;A(F)(G*1),F;L	F,F;Z	a0;a4:C	28(F),J;A(J)(G*1),J;L	J,J;Z	a5;A	J,J;A(G)(J*1),J;I	J,$16;Z	a7;I	J,$39;Z	a6;a5:W$8,F;A(F)(G*1),F;L	F,F;V	a4;X	a0;a6:W$12,F;A(F)(G*1),F;L	F,F;V	a8;X	a0;a7:A	F,D
A D,r0+16(FP)
d
a8:C	28(F),J;A(J)(G*1),J;L	J,J;Z	a9;A	J,J;A(J)(G*1),J;I	J,$72;Z	aa;a9:W$8,F;A(F)(G*1),F;L	F,F;V	a8;X	a0;aa:W$12,F;A(F)(G*1),F;L	F,F;Z	a0;ab:C	28(F),J;A(J)(G*1),J;L	J,J;Z	ac;A	J,J;A(J)(G*1),J;I	J,$16;Z	ad;ac:W$8,F;A(F)(G*1),F;L	F,F;V	ab;X	a0;ad:A	F,D
A D,r0+16(FP)
d

TEXT ·Fn14792(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),D;A	N,F;k(D)(F*1),F;C	4(G),H;A(H)(D*1),M;W	F,M;A	M,(D)(H*1);B	·_consts+816(SB),R;C(R)(F*4),F;A	F,F;A	G,R;A(D)(R*1),K;A	J,O;A	M,T;An	M;E	M,M;A	G,Y;B	M,G;l	G,K;j(D)(F*1),K;A	K,(D)(O*1);I	T,$33;AH	a0;C	8(Y),G;A$24029360,(D)(G*1);X	a3;a0:C	8(Y),G;A(D)(G*1),F;C	16(Y),M;A(D)(M*1),M;I	M,F;AO	a1;A	T,M;j$7,T;A	T,(D)(H*1);l$3,M;u	M,F;A	F,(D)(G*1);A	F,G;A(D)(G*1),G;A	G,(D)(R*1);X	a3;a1:C	12(Y),M;A(M)(D*1),M;I	M,F;Z	a3;A	T,K;l$3,T;A	F,O;u	M,F;I	T,F;AH	a2;A	F,T;a2:A	T,F;y$3,T;u	T,K;A	K,(D)(H*1);u	F,O;A	O,(D)(G*1);A	O,G;A(D)(G*1),G;A	G,(D)(R*1);a3:C	4(J),G;C	4(N),F;A	F,(D)(G*1)
d

TEXT ·Fn15071(SB),$72-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
AZ	AL,(D);L	J,J;V	a0;U	D,D;X	aa;a0:I	G,$-1;V	a1;U	D,D;X	aa;a1:B	32(D),H;n	·_consts+824(SB),H;E(H),H;B	64(D),M;g	M,H;z	ai;B	56(D),M;w$4,H;B(H)(M*1),R;B	8(H)(M*1),F;B	Ty1(SB),H;g	R,H;V	ah
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B(F),G;A$24,J;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a5;L	D,D;V	a2;U	D,D;X	aa;a2:B	32(G),H
A	l2+16(FP),N
L	N,N;Z	a4
A	l0+8(FP),N
A	l1+12(FP),M
C(M)(N*1),R;A	R,R;P(H)(R*1),R;L	R,R;V	a3;C	4(D),G;A	N,(H)(G*1);C	20(D),G;A$4,(H)(G*1);X	a9;a3:B	·_consts+8(SB),N;n	N,H;E(H),H;B	64(G),N;g	N,H;z	ag;B	56(G),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),J;g	M,J;V	af;B(F),H;A	D,J;B	G,D;q$-24;S	H;q$24
B	m+0(FP),G
I	40(G),$0;V	a5;U	D,D
A D,r0+24(FP)
d
a4:C	20(D),N;A$0,(H)(N*1);B	·_consts+824(SB),N;n	N,H;E(H),H;B	64(G),N;g	N,H;z	ae;B	56(G),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty1(SB),J;g	M,J;V	ad;A	D,48a;B(F),H
A	l1+12(FP),J
v	J;B	G,D;q$-24;S	H;q$24
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),H;A	48a,J;C	4(J),M;A	D,(H)(M*1);L	D,D;V	a7;B	·_consts+8(SB),N;n	N,H;E(H),H;B	64(G),N;g	N,H;z	ac;B	56(G),N;w$4,H;B(H)(N*1),D;B	8(H)(N*1),F;B	Ty4(SB),H;g	D,H;V	ab;B(F),H;B	G,D;q$-24;S	H;q$24
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:U	D,D
A D,r0+24(FP)
d
a6:U	D,D
A D,r0+24(FP)
d
a7:
A	l1+12(FP),N
L	N,N;Z	a8;B	H,56a;A	M,52a;A	D,J;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	48a,J;B	56a,H
A	l1+12(FP),N
A	52a,M;a8:A(M)(H*1),G;W	N,G;A	G,G;t$0,(H)(G*1);A(M)(H*1),G;A	J,D;A	N,M;A	G,N;a9:C	16(D),G;A$-2,(H)(G*1);C	12(D),G;A	M,(H)(G*1);C	8(D),G;A	M,(H)(G*1);A	D,G;A	N,(H)(G*1);aa:
A D,r0+24(FP)
d
ab:B	H,J;B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);ad:B	M,D;B	Ty2(SB),G;S	Tsig(SB);ae:S	Tbnd(SB);af:B	M,D;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);ah:B	R,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ai:S	Tbnd(SB);Ad	D,D

TEXT ·Fn15130(SB),$0-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
AZ	AL,(D);L	M,M;Z	a4;L	N,N;Z	a3;L	G,G;Z	a2;L	H,H;Z	a1;B	32(D),F;A	M,J;A(J)(F*1),M;L	M,M;AT	a0;A	N,R;A(F)(R*1),R;W	G,R;A	H,D;A	G,K;X	a8;a0:A	G,D;A	H,M;X	a6;a1:A$-1,D;X	a5;a2:A$-1,D;X	a5;a3:A$-1,D;X	a5;a4:A$-1,D;a5:
A D,r0+32(FP)
d
a6:u	D,G;A	G,D;a7:A	N,N;A	G,(F)(N*1);u	M,H;A	H,(F)(J*1);X	a5;a8:A	H,O;P(F)(O*1),O;AP	R11B,T;L	T,T;Al	a9;I	G,R;AF	ab;A	G,T;t	R11B,(F)(T*1);v	G;X	aa;a9:A	R,O;u	G,R;I	R,$2;Al	ab;A	T,R;j$191,T;C	1(G),Y;t	R12B,(F)(Y*1);j$192,R;l$6,R;AC$192,R;A	G,T;t	R9B,(F)(T*1);W$2,G;A	O,R;aa:v	H;C(D)(M*1),O;I	H,O;AH	a8;A	D,M;A	K,D;X	a6;ab:u	K,G;A	D,M;A$-3,D;X	a7

TEXT ·Fn15148(SB),$32-8
Q
B m+0(FP),D
B	32(D),H;B	·_consts+832(SB),N;A(H)(N*1),N;L	N,N;Z	a7
B	D,m+0(FP)
B	·_consts+840(SB),N;A(H)(N*1),J;L	J,J;Z	a0;B	·_consts+8(SB),N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	ah;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),H;g	M,H;V	ag;B(F),G;S	G
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;a0:B	·_consts+848(SB),N;A(H)(N*1),J;L	J,J;Z	a1;B	·_consts+8(SB),N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	af;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),H;g	M,H;V	ae;B(F),G;S	G
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;a1:B	·_consts+856(SB),N;A(H)(N*1),J;L	J,J;Z	a2;B	·_consts+8(SB),N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	ad;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),H;g	M,H;V	ac;B(F),G;S	G
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;a2:B	·_consts+864(SB),N;A(N)(H*1),J;L	J,J;Z	a3;B	·_consts+8(SB),N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	ab;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),H;g	M,H;V	aa;B(F),G;S	G
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;a3:B	·_consts+872(SB),N;A(H)(N*1),J;L	J,J;Z	a6;B	·_consts+8(SB),N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	a9;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),H;g	M,H;V	a8;B(F),G;S	G
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:
d
a5:B	32(G),H;a6:B	·_consts+880(SB),D;A$0,(H)(D*1);B	·_consts+888(SB),D;B$0,(H)(D*1);B	·_consts+872(SB),D;B$0,(H)(D*1);B	·_consts+856(SB),D;B$0,(H)(D*1);B	·_consts+848(SB),D;B$0,(H)(D*1);B	·_consts+840(SB),D;B$0,(H)(D*1);B	·_consts+896(SB),D;B$0,(H)(D*1);a7:
d
a8:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a9:S	Tbnd(SB);aa:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ab:S	Tbnd(SB);ac:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ad:S	Tbnd(SB);ae:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);af:S	Tbnd(SB);ag:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ah:S	Tbnd(SB);Ad	D,D

TEXT ·Fn15149(SB),$48-12
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),N;A	H,M;u	N,H;B	32(D),N;I	H,$65536;AJ	a0;S Hp10(SB);X	aj;a0:C-32(M),H;A	H,80(D);L	J,J;Z	a8;C	4(J),H;A(N)(H*1),H;L	H,H;Z	a8
B	D,m+0(FP)
A	J,l0+8(FP)
C	8(J),H;A	H,36a;A(H)(N*1),M;L	M,M;Z	a1;B	·_consts+8(SB),R;n	R,N;E(N),N;B	64(D),R;g	R,N;z	ai;B	56(D),R;w$4,N;B(N)(R*1),K;B	8(N)(R*1),F;B	Ty4(SB),N;g	K,N;V	ah;B(F),G;A	M,J;S	G
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),N
A	l0+8(FP),J
A	36a,H;a1:C	16(J),M;A	M,32a;A(M)(N*1),R;L	R,R;Z	a2;B	·_consts+8(SB),K;n	K,N;E(N),N;B	64(D),K;g	K,N;z	ag;B	56(D),K;w$4,N;B(N)(K*1),O;B	8(N)(K*1),F;B	Ty4(SB),N;g	O,N;V	af;B(F),G;A	R,J;S	G
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),N
A	l0+8(FP),J
A	36a,H;A	32a,M;a2:C	24(J),R;A	R,28a;A(R)(N*1),K;L	K,K;Z	a3;B	·_consts+8(SB),O;n	O,N;E(N),N;B	64(D),O;g	O,N;z	ae;B	56(D),O;w$4,N;B(N)(O*1),T;B	8(N)(O*1),F;B	Ty4(SB),N;g	T,N;V	ad;B(F),G;A	K,J;S	G
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),N
A	l0+8(FP),J
A	36a,H;A	32a,M;A	28a,R;a3:C	28(J),K;A(K)(N*1),K;L	K,K;Z	a4;B	·_consts+8(SB),O;n	O,N;E(N),N;B	64(D),O;g	O,N;z	ac;B	56(D),O;w$4,N;B(N)(O*1),T;B	8(N)(O*1),F;B	Ty4(SB),N;g	T,N;V	ab;B(F),G;A	K,J;S	G
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),N
A	l0+8(FP),J
A	36a,H;A	32a,M;A	28a,R;a4:C	32(J),K;A(K)(N*1),O;L	O,O;Z	a7;B	·_consts+8(SB),T;n	T,N;E(N),N;B	64(D),T;g	T,N;z	aa;B	56(D),T;w$4,N;B(N)(T*1),Y;B	8(N)(T*1),F;B	Ty4(SB),N;g	Y,N;V	a9;A	K,24a;B(F),G;A	O,J;S	G
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:
d
a6:B	32(G),N;B	G,D
A	l0+8(FP),J
A	36a,H;A	32a,M;A	28a,R;A	24a,K;a7:C	48(J),G;A$0,(N)(G*1);C	40(J),G;B$0,(N)(G*1);B$0,(N)(K*1);B$0,(N)(R*1);B$0,(N)(M*1);B$0,(N)(H*1);A	J,G;B$0,(N)(G*1);a8:W$32,80(D)
d
a9:B	Y,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);ab:B	T,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);ad:B	T,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);ae:S	Tbnd(SB);af:B	O,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);ah:B	K,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);ai:S	Tbnd(SB);aj:X	aj

TEXT ·Fn15267(SB),$72-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
AZ	AL,(D);L	G,G;AJ	a0;U	D,D;X	aa;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B D,(f);S ·gcasmFwdFn15305(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a8;L	D,D;V	a1;U	D,D;X	aa;a1:A	D,60a;B	32(G),F;C	32(D),M;A(F)(M*1),M;L	M,M;Z	a4;C	288(D),M;A$1,(F)(M*1)
A	l2+16(FP),M
A	M,R;j$256,M;C	208(D),K;A	M,O;l$8,M;C	360(D),T;A	R,Y;j$74000869,R;L	M,M;AQ	R8B;P	R8B,M;A	M,(F)(K*1);A(T)(F*1),M;j$6889572,M;AC	M,R;A	R,(F)(T*1);L	O,O;Z	a2;A	D,M;A(M)(F*1),M;W$72,M;A$10349,(F)(M*1);a2:AE$19,Y;AF	a3;C	296(D),M;A(M)(F*1),J;L	J,J;Z	a3;B	G,D;U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15099(SB)
B	m+0(FP),D
B	32(D),F;A	60a,D
B	m+0(FP),G
a3:C	364(D),M;A$0,(F)(M*1);X	a5;a4:C	288(D),M
A	l2+16(FP),R
A	R,K;j$1,R;A	R,(F)(M*1);A	K,M;l$1,K;C	16(D),R;A	K,O;j$1,K;A	K,(F)(R*1);C	268(D),R;A	M,K;l$7,M;j$1,M;A	M,(F)(R*1);C	104(D),M;A	K,R;l$4,K;j$1,K;A	K,(F)(M*1);C	360(D),M;A(M)(F*1),K;j$8087648,K;A	R,T;j$133921791,R;AC	K,R;A	R,(F)(M*1);C	276(D),M;j$6,O;A	T,R;l$24,T;j$8,T;AC	O,T;A	T,(F)(M*1);Aa	R;C	364(D),M;A	R,K;l$12,R;j$1,R;A	R,(F)(M*1);C	208(D),M;l$8,K;j$1,K;A	K,(F)(M*1);a5:A	D,J
A	l1+12(FP),N
A$2,H;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn15297(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;V	a6;U	D,D;X	a7;a6:A	60a,J;A	D,G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15264(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;a7:A	D,56a;B	F,D;A	60a,J;B D,(f);A J,8a;S ·gcasmFwdFn15304(SB)
B	m+0(FP),G
I	40(G),$0;Z	a9;a8:U	D,D
A D,r0+24(FP)
d
a9:A	56a,D;aa:
A D,r0+24(FP)
d

TEXT ·Fn15321(SB),$136-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),N;A	H,80(D);L	J,J;V	a0;U	R,R;X	b1;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	F,116a;A	H,108a;C	216(J),M;A(M)(N*1),R;L	R,R;V	ad;L	G,G;V	a1;U	R,R;X	ac;a1:A	M,124a;A	G,R;P(N)(R*1),R;C-97(R),K;I	K,$6;AR	a6;I	R,$97;Z	a3;I	R,$103;V	a7;A	G,J;A$8504964,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15581(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	a2;B	F,D
A	l1+12(FP),G
A	116a,F
A	l0+8(FP),J
A	124a,M;B	H,N;U	R,R;A	108a,H;X	ac;a2:B	F,D
A	l1+12(FP),G
A	116a,F
A	l0+8(FP),J
A	124a,M;A$27898704,R;B	H,N;A	108a,H;X	ac;a3:A	G,J;A$8691746,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15581(SB);E 16a,D;L	D,D;Z	a4
B	m+0(FP),D
B	32(D),H
A	l1+12(FP),G
A	116a,F
A	l0+8(FP),J
A	124a,M;A$27898784,R;B	H,N;A	108a,H;X	ac;a4:
B	m+0(FP),D
A	l1+12(FP),J
A$8560205,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15581(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	a5;B	F,D
A	l1+12(FP),G
A	116a,F
A	l0+8(FP),J
A	124a,M;B	H,N;U	R,R;A	108a,H;X	ac;a5:B	F,D
A	l1+12(FP),G
A	116a,F
A	l0+8(FP),J
A	124a,M;A$27898864,R;B	H,N;A	108a,H;X	ac;a6:I	R,$108;Z	aa;I	R,$113;Z	a8;a7:U	R,R;X	ac;a8:A	G,J;A$8475647,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15581(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	a9;B	F,D
A	l1+12(FP),G
A	116a,F
A	l0+8(FP),J
A	124a,M;B	H,N;U	R,R;A	108a,H;X	ac;a9:B	F,D
A	l1+12(FP),G
A	116a,F
A	l0+8(FP),J
A	124a,M;B	H,N;A$27898944,R;A	108a,H;X	ac;aa:A	G,J;A$8498095,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15581(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	ab;B	F,D
A	l1+12(FP),G
A	116a,F
A	l0+8(FP),J
A	124a,M;B	H,N;U	R,R;A	108a,H;X	ac;ab:B	F,D
A	l1+12(FP),G
A	116a,F
A	l0+8(FP),J
A	124a,M;A$27898624,R;B	H,N;A	108a,H;ac:L	R,R;V	b1;ad:C	8(J),R;A(R)(N*1),K;A	K,112a;L	K,K;Z	ae;C	40(K),O;A(N)(O*1),T;I	T,$1;Z	ai;L	K,K;ae:Z	ag;C	44(K),H;A(N)(H*1),H;L	H,H;Z	af;W$48,H;A(N)(H*1),J;L	J,J;Z	af;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15177(SB);E 16a,D;L	D,D;V	ah
B	m+0(FP),D
B	32(D),N
A	l1+12(FP),G
A	116a,F;A	112a,K;af:C	40(K),H;A(N)(H*1),H;I	H,$1;Z	ag;C	48(K),H;A(N)(H*1),H;L	H,H;Z	ag;W$48,H;A(H)(N*1),J;L	J,J;Z	ag;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15177(SB);E 16a,D;L	D,D;V	ah
B	m+0(FP),D
A	l1+12(FP),G
ag:A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn15111(SB);E 16a,D;ah:A	116a,F;A	D,R
B	m+0(FP),D
X	b1;ai:A	R,124a;A	O,120a;A(N)(M*1),M;I	M,$2;V	ao;A$0,(N)(O*1);C	44(K),H;A(N)(H*1),H;L	H,H;Z	ak;W$48,H;A(N)(H*1),J;L	J,J;Z	ak;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15177(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	aj;B	F,G;X	an;aj:B	F,D
A	l1+12(FP),G
A	116a,F;A	124a,R;A	112a,K;A	120a,O;B	H,N;ak:A(N)(O*1),H;I	H,$1;Z	am;C	48(K),H;A(N)(H*1),H;L	H,H;Z	am;W$48,H;A(H)(N*1),J;L	J,J;Z	am;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15177(SB);E 16a,D;L	D,D;Z	al
B	m+0(FP),G
B	32(G),H;X	an;al:
B	m+0(FP),D
A	l1+12(FP),G
am:A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn15111(SB);E 16a,D
B	m+0(FP),G
B	32(G),H;an:A	124a,F;A(H)(F*1),F;W$40,F;A$1,(H)(F*1);A	116a,F;A	D,R;B	G,D;X	b1;ao:C	44(K),M;A(N)(M*1),M;L	M,M;Z	aq;W$48,M;A(N)(M*1),M;L	M,M;Z	aq;A	M,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15177(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	ap;B	F,G;X	at;ap:B	F,D
A	l1+12(FP),G
A	116a,F
A	l0+8(FP),J
A	124a,R;A	112a,K;A	120a,O;B	H,N;A	108a,H;aq:A(N)(O*1),M;I	M,$1;Z	as;C	48(K),M;A(N)(M*1),M;L	M,M;Z	as;W$48,M;A(M)(N*1),N;L	N,N;Z	as;A	N,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15177(SB);E 16a,D;L	D,D;Z	ar
B	m+0(FP),F
B	32(F),H;B	F,G;X	at;ar:
B	m+0(FP),D
A	l1+12(FP),G
as:A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn15111(SB);E 16a,D
B	m+0(FP),G
B	32(G),H;at:L	D,D;Z	au;A	116a,F;A	D,R;B	G,D;X	b1;au:A	124a,F;A(H)(F*1),N;C	40(N),M;A$0,(H)(M*1);L	N,N;Z	ay;C	44(N),R;A(H)(R*1),R;L	R,R;Z	aw;W$48,R;A(H)(R*1),J;L	J,J;Z	aw;A	N,104a;A	M,120a;B	G,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15177(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	av;B	F,G;X	az;av:B	F,G;A	124a,F;A	104a,N;A	120a,M;aw:A(H)(M*1),M;I	M,$1;Z	ay;W$48,N;A(N)(H*1),N;L	N,N;Z	ay;W$48,N;A(N)(H*1),J;L	J,J;Z	ay;B	G,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15177(SB);E 16a,D;L	D,D;Z	ax
B	m+0(FP),F
B	32(F),H;B	F,G;X	az;ax:
B	m+0(FP),G
ay:B	G,D
A	l1+12(FP),J
B D,(f);A J,8a;S ·gcasmFwdFn15111(SB);E 16a,D
B	m+0(FP),G
B	32(G),H;az:L	D,D;Z	b0;A	D,100a;A	116a,F;W$-12,F;A$0,(H)(F*1);A	108a,F;A	F,T
A	l1+12(FP),M
A	M,(H)(T*1);A$9727845,48a;A	F,52a;B	G,D
A	l0+8(FP),J
A$1,G;A$103,N;A$3,H;U	R,R;A	R,K;A	R,O;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;A K,32a;A O,36a;A 48a,T;A T,40a;A 52a,T;A T,44a;S ·gcasmFwdFn15275(SB)
B	m+0(FP),F
I	40(F),$0;V	b2;B	32(F),H;A	100a,D;B	F,G;b0:A	124a,F;A(H)(F*1),F;W$40,F;A$1,(H)(F*1);A	116a,F;A	D,R;B	G,D;b1:A	F,80(D);A	R,D
A D,r0+16(FP)
d
b2:U	D,D
A D,r0+16(FP)
d

TEXT ·Fn15386(SB),$72-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),H;A	96(D),M;A	H,R;u	M,H;I	H,$65536;AJ	a0;S Hp10(SB);X	ac;a0:B	32(D),H;C-32(R),M;A	M,80(D);n	·_consts+824(SB),H;E(H),H;B	64(D),M;g	M,H;z	ab;B	56(D),M;w$4,H;B(H)(M*1),R;B	8(H)(M*1),F;B	Ty1(SB),H;g	R,H;V	aa
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B(F),G;A$60,J;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a4;L	D,D;Z	a6;A	D,52a;B	32(G),H;C	8(D),N;B$0,(H)(N*1);A	D,M;B$0,(H)(M*1);C	56(D),M;A$0,(H)(M*1);C	48(D),M;B$0,(H)(M*1);C	40(D),M;B$0,(H)(M*1);C	32(D),R;A	R,60a;B$0,(H)(R*1);C	24(D),K;B$0,(H)(K*1);C	16(D),K;B$0,(H)(K*1);A$24056016,(H)(N*1);C	4(D),N;A$3,(H)(N*1)
A	l1+12(FP),J
L	J,J;Z	a1;A	M,56a;B	G,D
A	l2+16(FP),G
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15577(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),H;A	56a,N;A	D,(H)(N*1);L	D,D;Z	a3;A	52a,D;B	F,G;A	60a,R;a1:B	·_consts+904(SB),N;A(H)(N*1),N;L	N,N;Z	a2;B	·_consts+912(SB),N;A(H)(N*1),N;L	N,N;Z	a2;B	64(G),H;E	N,N;g	H,N;z	a9;B	56(G),H;w$4,N;B(N)(H*1),M;B	8(N)(H*1),F;B	Ty4(SB),J;g	M,J;V	a8;B(F),H;A	D,J;B	G,D;q$-24;S	H;q$24
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),H;A	52a,D;A	60a,R;a2:
A	l0+8(FP),F
A	F,(H)(R*1);X	a7;a3:B	F,D;A	52a,J;B D,(f);A J,8a;S ·gcasmFwdFn15359(SB)
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:U	D,D
A D,r0+24(FP)
d
a5:U	D,D;X	a7;a6:U	D,D;a7:W$32,80(G)
A D,r0+24(FP)
d
a8:B	M,D;B	Ty2(SB),G;S	Tsig(SB);a9:S	Tbnd(SB);aa:B	R,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ab:S	Tbnd(SB);ac:Ad	D,D;X	ac

TEXT ·Fn15388(SB),$72-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),H;A	96(D),M;A	H,R;u	M,H;I	H,$65536;AJ	a0;S Hp10(SB);X	ac;a0:B	32(D),H;C-32(R),M;A	M,80(D);n	·_consts+824(SB),H;E(H),H;B	64(D),M;g	M,H;z	ab;B	56(D),M;w$4,H;B(H)(M*1),R;B	8(H)(M*1),F;B	Ty1(SB),H;g	R,H;V	aa
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B(F),G;A$60,J;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a4;L	D,D;Z	a6;B	32(G),H;C	32(D),N;B$0,(H)(N*1);A	D,M;B$0,(H)(M*1);C	56(D),M;A$0,(H)(M*1);C	48(D),M;B$0,(H)(M*1);C	40(D),M;B$0,(H)(M*1);C	24(D),R;B$0,(H)(R*1);C	16(D),R;B$0,(H)(R*1);C	8(D),R;B$0,(H)(R*1)
A	l0+8(FP),R
A	R,(H)(N*1);C	4(D),N;A$4,(H)(N*1)
A	l1+12(FP),J
L	J,J;Z	a1;A	D,56a;A	M,60a;B	G,D
A	l2+16(FP),G
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15577(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),H;A	60a,N;A	D,(H)(N*1);L	D,D;Z	a2;A	56a,D;B	F,G;a1:B	·_consts+904(SB),N;A(N)(H*1),N;L	N,N;Z	a7;B	·_consts+912(SB),N;A(N)(H*1),N;L	N,N;Z	a7;A	D,F;A$28160044,J;X	a3;a2:B	F,G;A	56a,F;A$27899024,J;U	D,D;a3:A	J,N;n	N,H;E(H),H;B	64(G),N;g	N,H;z	a9;B	56(G),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),H;B	Ty4(SB),J;g	M,J;V	a8;A	D,52a;B(H),N;B	G,D;A	F,J;B	H,F;q$-24;S	N;q$24
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:U	D,D
A D,r0+24(FP)
d
a5:A	52a,D;X	a7;a6:U	D,D;a7:W$32,80(G)
A D,r0+24(FP)
d
a8:B	M,D;B	Ty2(SB),G;S	Tsig(SB);a9:S	Tbnd(SB);aa:B	R,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ab:S	Tbnd(SB);ac:Ad	D,D;X	ac

TEXT ·Fn15441(SB),$40-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AZ	AL,(D);L	J,J;Z	a0;L	G,G;Z	a0;B	32(D),F;C	4(J),H;A(H)(F*1),H;I	H,$1;V	a0;C	44(J),H;A(F)(H*1),H;L	H,H;V	a1;a0:
d
a1:C	36(H),N;A(N)(F*1),N;L	N,N;V	a4;C	8(H),N;A(N)(F*1),N;I	G,N;V	a2;A$1,J;X	a8;a2:L	N,N;V	a3;U	J,J;X	a8;a3:A	G,J;X	a6;a4:W$24,H;A(F)(H*1),H;L	H,H;V	a1;X	a0;a5:v	N;v	G;a6:A	N,M;P(M)(F*1),M;A	G,R;P(R)(F*1),R;I	R,M;V	a7;L	M,M;V	a5;A	J,G;A$1,J;X	a8;a7:A	J,G;U	J,J;a8:L	J,J;Z	a4;C	20(H),G;A(G)(F*1),N;L	N,N;Z	ac;C	4(H),M;A(M)(F*1),M;I	M,$2;V	a9;W$44,N;A(F)(N*1),M;I	M,H;V	ab;C	24(H),M;A(F)(M*1),M;A	M,(F)(N*1);X	ab;a9:C	12(N),M;A(M)(F*1),R;I	R,H;V	aa;C	24(H),R;A(F)(R*1),R;A	R,(F)(M*1);aa:W$16,N;A(N)(F*1),M;I	M,H;V	ab;C	28(H),M;A(F)(M*1),M;A	M,(F)(N*1);ab:A$0,(F)(G*1);ac:C	28(H),G;C	24(H),N;A(F)(N*1),M;A(F)(G*1),G;L	M,M;Z	ad;C	28(M),R;A	G,(F)(R*1);ad:L	G,G;Z	ae;W$24,G;A	M,(F)(G*1);ae:
B	D,m+0(FP)
B$0,(F)(N*1);A	H,J;B D,(f);A J,8a;S ·gcasmFwdFn15363(SB)
B	m+0(FP),G
I	40(G),$0;Z	a0
d

TEXT ·Fn15454(SB),$112-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,72a;C-16(N),M;A	M,80(D);A	G,M;B	M,96a;A(M)(H*1),R;A	R,60a;C-4(N),K;A	K,84a;A	R,(H)(K*1);X	a1;a0:B	F,D
A	l0+8(FP),J
A	72a,N;B	96a,M;A	60a,R;A	84a,K;a1:A(H)(K*1),G;A	G,O;P(H)(O*1),O;I	O,$47;V	a6;C	1(G),F;A	F,(H)(K*1);C-4(N),F;A	F,F;B	F,88a;A(H)(F*1),G;A	G,64a;A	G,F;P(H)(F*1),F;A	F,80a;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15456(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	a2;A	80a,N;A	64a,M;X	a5;a2:A	80a,N;C-33(N),M;I	M,$31;AO	a0;E	M,G;A$1,M;y	G,M;L$-1778380823,M;Z	a3;A	64a,M;X	a5;a3:I	N,$37;V	a0;A	64a,M;C	1(M),R;P(R)(H*1),R;C-48(R),K;P	R10B,K;I	K,$10;AH	a4;P	R9B,R;C-65(R),K;I	K,$5;z	a4;W$-97,R;I	R,$5;AO	a0;a4:C	2(M),R;P(R)(H*1),R;C-48(R),K;P	R10B,K;I	K,$10;AH	a5;P	R9B,R;C-65(R),K;I	K,$5;z	a5;W$-97,R;I	R,$5;AO	a0;a5:L	N,N;Z	a0;X	aj;a6:L	J,J;Z	ae;A	G,68a;C	24(J),K;A	K,84a;A(K)(H*1),O;L	O,O;Z	a7;B	·_consts+8(SB),R;n	R,H;E(H),H;B	64(D),R;g	R,H;z	ah;B	56(D),R;w$4,H;B(R)(H*1),T;B	8(R)(H*1),F;B	Ty4(SB),H;g	T,H;V	ag;B(F),G;A	O,J;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),H;B	96a,F;A(F)(H*1),R;A	68a,G
A	l0+8(FP),J
A	72a,N;B	F,M;A	84a,K;a7:I	R,G;Z	ad;C	36(J),F;P(H)(F*1),F;A	G,H;u	R,H;AE$1,F;AF	a8;A	R,J;A	H,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15577(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),G;X	ab;a8:A	R,J;A	H,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15458(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	aa;a9:U	D,D
A D,r0+16(FP)
d
aa:B	32(F),G;ab:A	84a,J;A	D,(G)(J*1);L	D,D;Z	ac;B	F,D;A	72a,N;B	96a,M;B	G,H;A	68a,G;X	ae;ac:B	F,D;A	72a,N;A$-1,G;X	af;ad:A$0,(H)(K*1);ae:A	G,(H)(M*1);U	G,G;af:A	N,80(D);A	G,D
A D,r0+16(FP)
d
ag:B	T,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ah:S	Tbnd(SB);ai:A	80a,M;aj:I	N,$37;V	ak;A$3,D;X	al;ak:A$1,D;al:A	D,52a;A	M,56a;C(D)(M*1),G;A	G,80a;A	G,N;P(H)(N*1),H;A	H,76a;B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15456(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	am;A	76a,N;X	ao;am:A	76a,N;C-33(N),M;I	M,$31;AO	ap;E	M,G;A$1,M;y	G,M;L$-1778380823,M;V	ao;I	N,$37;V	ap;A	56a,M;A	52a,R;C(R)(M*1),K;C	1(K),K;A	K,K;P(K)(H*1),K;C-48(K),O;P	R11B,O;I	O,$10;AH	an;P	R10B,K;C-65(K),O;I	O,$5;z	an;W$-97,K;I	K,$5;AO	ap;an:C(R)(M*1),M;C	2(M),M;A	M,M;P(M)(H*1),M;C-48(M),R;P	R9B,R;I	R,$10;AH	ao;P	R8B,M;C-65(M),R;I	R,$5;z	ao;W$-97,M;I	M,$5;AO	ap;ao:L	N,N;V	ai;ap:B	88a,N;A	80a,M;A	M,(H)(N*1);X	a0

TEXT ·Fn15727(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
AZ	AL,(D);L	J,J;V	a0;U	D,D;X	ac;a0:B	32(D),F;C	64(J),H;A(H)(F*1),H;L	H,H;V	a1;U	D,D;X	ac;a1:C	68(J),M;A(M)(F*1),M;L	M,M;V	a2;A	H,M;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
C	4(M),H;A(H)(F*1),H;C-1(H),R;I	R,$1;AO	a6;C	36(M),H;A(H)(F*1),H;L	H,H;V	a3;U	D,D;X	ac;a3:W$8,H;A(H)(F*1),G;L	G,G;V	a4;U	D,D;X	ac;a4:C	88(J),H;A(F)(H*1),J;A$-1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn15102(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;V	ac;B	32(F),R
A	l0+8(FP),K
C	20(K),O;A(O)(R*1),J;L	J,J;Z	a5;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn15273(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),G;X	ab;a5:B	F,D;U	J,J;A	J,G;A	G,N;A$1,H;A	G,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),G;X	ab;a6:I	H,$18;Z	a7;U	D,D;X	ac;a7:C	88(J),H;A(F)(H*1),J;A$9437078,G;A$-1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn15102(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;V	ac;B	32(F),R
A	l0+8(FP),K
C	20(K),O;A(O)(R*1),J;L	J,J;Z	a8;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn15273(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),G;X	ab;a8:B	F,D;U	J,J;A	J,G;A	G,N;A$1,H;A	G,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;Z	aa;a9:U	D,D
A D,r0+16(FP)
d
aa:B	32(F),G;ab:
A	l0+8(FP),F
C	16(F),J;A$6,(G)(J*1);A	F,F;A$2,(G)(F*1);U	D,D;ac:
A D,r0+16(FP)
d

TEXT ·Fn15728(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),N;A	96(D),F;A	N,H;u	F,H;B	32(D),F;I	H,$65536;AJ	a0;S Hp10(SB);X	ag;a0:C-16(N),H;A	H,80(D);L	J,J;V	a1;U	G,G;X	ad;a1:C	64(J),H;A(H)(F*1),G;L	G,G;V	a2;U	G,G;X	ad;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,68a;W$-4,N;U	J,J;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn15425(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;B	32(F),R;L	D,D;AJ	a5
A	l0+8(FP),K
C	20(K),O;A(O)(R*1),J;L	J,J;Z	a3;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn15273(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;B	32(D),F;X	a4;a3:B	F,D;U	J,J;A	J,G;A	G,N;A$1,H;A	G,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn15147(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;B	32(D),F;a4:
A	l0+8(FP),H
C	16(H),M;A$6,(F)(M*1);A	H,M;A$2,(F)(M*1);X	a6;a5:B	F,D
A	l0+8(FP),H
B	R,F;a6:A	68a,M;C-4(M),R;A(R)(F*1),G;L	G,G;V	a7;A	M,N;U	G,G;X	ad;a7:A	R,76a;W$88,H;A(H)(F*1),J;A$-1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn15102(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;A	D,72a;B	32(F),R;L	D,D;V	aa
A	l0+8(FP),K
C	20(K),O;A(O)(R*1),J;L	J,J;Z	a8;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn15273(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;B	32(D),H;X	a9;a8:B	F,D;U	J,J;A	J,G;A	G,N;A$1,H;A	G,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn15147(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;B	32(D),H;a9:
A	l0+8(FP),N
C	16(N),M;A$6,(H)(M*1);A	N,N;A$2,(H)(N*1);A	72a,D
B	m+0(FP),F
B	H,R;aa:B	·_consts+8(SB),H;n	R,H;E(H),H;B	64(F),N;A	76a,M;A(R)(M*1),J;g	N,H;z	af;B	56(F),N;w$4,H;B(N)(H*1),M;B	8(N)(H*1),H;B	Ty4(SB),N;g	M,N;V	ae;B(H),G;B	F,D;B	H,F;q$-32;S	G;q$32
B	m+0(FP),G
I	40(G),$0;Z	ac;ab:U	D,D
A D,r0+16(FP)
d
ac:B	G,D;A	68a,N;A	72a,G;ad:A	N,80(D);A	G,D
A D,r0+16(FP)
d
ae:B	M,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);af:S	Tbnd(SB);ag:X	ag

TEXT ·Fn16014(SB),$80-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
AZ	AL,(D);L	J,J;Z	a2;L	G,G;Z	a2;B	32(D),M;n	·_consts+824(SB),M;E(M),M;B	64(D),R;g	R,M;z	a7;B	56(D),R;w$4,M;B(M)(R*1),K;B	8(M)(R*1),F;B	Ty1(SB),M;g	K,M;V	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
B(F),G;A$44,J;q$-32;S	G;q$32
B	m+0(FP),G
I	40(G),$0;V	a1;B	32(G),F;L	D,D;V	a0
A	l0+8(FP),R
C	16(R),K;A$2,(F)(K*1);C	20(R),K;v(F)(K*1);C	24(R),K;A(K)(F*1),J;C	8(R),K;A(K)(F*1),K;W$4,R;A(F)(R*1),N;B	G,D;A	K,G;A$16,H;U	M,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;V	a1;U	D,D
A D,r0+24(FP)
d
a0:A	D,68a;C	12(D),H;B$0,(F)(H*1);C	36(D),M;B$0,(F)(M*1);C	28(D),M;B$0,(F)(M*1);C	20(D),M;B$0,(F)(M*1);C	4(D),M;B$0,(F)(M*1);A	D,M
A	l2+16(FP),R
A	R,(F)(M*1)
A	l3+20(FP),M
A	M,(F)(H*1)
A	l0+8(FP),H
W$28,H;A(H)(F*1),H;W$16,H;A(H)(F*1),J;W$48,J;A	D,N;B	G,D;A$10,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn15932(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a1;L	D,D;AJ	a3;B	32(F),R
A	l0+8(FP),K
C	16(K),O;A$2,(R)(O*1);C	20(K),O;v(R)(O*1);C	24(K),O;A(O)(R*1),J;C	8(K),O;A(O)(R*1),G;W$4,K;A(R)(K*1),N;B	F,D;A$16,H;U	M,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn15147(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),H;n	·_consts+8(SB),H;E(H),H;B	64(D),N;g	N,H;z	a5;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),J;g	M,J;V	a4;B(F),G;A	68a,J;q$-32;S	G;q$32
B	m+0(FP),G
I	40(G),$0;Z	a2;a1:U	D,D
A D,r0+24(FP)
d
a2:U	D,D
A D,r0+24(FP)
d
a3:A	68a,D
A D,r0+24(FP)
d
a4:B	M,D;B	Ty2(SB),G;S	Tsig(SB);a5:S	Tbnd(SB);a6:B	K,D;B	M,J;B	Ty2(SB),G;S	Tsig(SB);a7:S	Tbnd(SB);Ad	D,D

TEXT ·Fn16122(SB),$80-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;C-16(N),M;A	M,80(D);C	124(J),R;A(F)(R*1),R;L	R,R;V	a1
B	D,m+0(FP)
A	N,60a;L	G,G;Z	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,68a;U	H,H;X	a4;a0:A	J,M;A(M)(F*1),H;A$9542285,J;A$6,G;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	F,D;A	60a,N;a1:A	N,80(D)
d
a2:
d
a3:C	1(M),H
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,N;A	68a,M;a4:A	H,64a;C(H)(G*1),R;A	R,R;P(F)(R*1),R;I	R,$32;Z	a6;L	R,R;Z	a1;AP	R9B,K;C-9(K),O;P	R11B,O;I	O,$2;AH	a6;I	K,$13;Z	a6;A	J,O;A(F)(O*1),O;L	K,K;Al	a5;A	R,J;A	O,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn37942(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;X	a7;a5:A	M,H;A	R,(F)(H*1);A	O,J;A$9176603,G;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;X	a7;a6:A	J,H;A(F)(H*1),G;A$32,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn37942(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;a7:A	64a,M;I	M,$39;V	a3
A	l0+8(FP),M
A	M,M;A(F)(M*1),H;A$9490605,J;A$3,G;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	F,D;A	60a,N;X	a1

TEXT ·Fn16157(SB),$56-12
Q
B m+0(FP),D
E l0+8(FP),J
AZ	AL,(D);L	J,J;Z	a0
B	D,m+0(FP)
B	32(D),H;C	8(J),N;A(N)(H*1),M;L	M,M;Z	a1
A	J,l0+8(FP)
A	J,R;A(R)(H*1),K;L	K,K;AT	a5;A	N,36a;B	R,40a;U	G,G;U	F,F;X	a9;a0:
d
a1:n	·_consts+8(SB),H;E(H),H;B	64(D),N;g	N,H;z	a4;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),H;g	M,H;V	a3;B(F),G;S	G
B	m+0(FP),G
I	40(G),$0;Z	a0;a2:
d
a3:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a4:S	Tbnd(SB);a5:n	·_consts+8(SB),H;E(H),H;B	64(D),N;g	N,H;z	a7;B	56(D),N;w$4,H;B(H)(N*1),R;B	8(H)(N*1),F;B	Ty4(SB),H;g	R,H;V	a6;B(F),G;A	M,J;S	G
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),H
A	l0+8(FP),J
X	a1;a6:B	R,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a7:S	Tbnd(SB);a8:W$4,G;A	M,F;a9:A(H)(N*1),M;W	G,M;A	M,M;A(M)(H*1),M;L	M,M;Z	ac;C	4(M),O;A(O)(H*1),O;I	O,$18;V	ac;A	M,O;A(O)(H*1),O;L	O,O;Z	ac;W$4,O;A(O)(H*1),O;I	O,$18;Z	ac;A	G,28a;A	M,32a;A	F,24a;C	8(M),K;A(K)(H*1),K;L	K,K;Z	aa;B	·_consts+8(SB),O;n	O,H;E(H),H;B	64(D),O;g	O,H;z	ai;B	56(D),O;w$4,H;B(H)(O*1),T;B	8(H)(O*1),H;B	Ty4(SB),O;g	T,O;V	ah;B(H),G;A	K,J;B	H,F;S	G
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),H;A	28a,G;A	24a,F
A	l0+8(FP),J
A	36a,N;A	32a,M;B	40a,R;aa:C	12(M),K;A(K)(H*1),K;L	K,K;Z	ab;B	·_consts+8(SB),O;n	O,H;E(H),H;B	64(D),O;g	O,H;z	ag;B	56(D),O;w$4,H;B(H)(O*1),T;B	8(H)(O*1),H;B	Ty4(SB),O;g	T,O;V	af;B(H),G;A	K,J;B	H,F;S	G
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),H;A	28a,G;A	24a,F
A	l0+8(FP),J
A	36a,N;A	32a,M;B	40a,R;ab:n	·_consts+8(SB),H;E(H),H;B	64(D),K;g	K,H;z	ae;B	56(D),K;w$4,H;B(H)(K*1),O;B	8(H)(K*1),H;B	Ty4(SB),K;g	O,K;V	ad;B(H),G;A	M,J;B	H,F;S	G
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),H;B	40a,N;A(N)(H*1),K;A	28a,G;A	24a,F
A	l0+8(FP),J
A	36a,N;B	40a,R;ac:C	1(F),M;I	K,M;AR	a8;A(H)(N*1),M;X	a5;ad:B	O,D;B	K,J;B	Ty2(SB),G;S	Tsig(SB);ae:S	Tbnd(SB);af:B	T,D;B	O,J;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);ah:B	T,D;B	O,J;B	Ty2(SB),G;S	Tsig(SB);ai:S	Tbnd(SB);Ad	D,D

TEXT ·Fn16158(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AZ	AL,(D);L	J,J;Z	a4;L	G,G;Z	a3;B	32(D),F;C	4(G),H;A(H)(F*1),H;I	H,$18;Z	a1;A	J,H;A(F)(H*1),H;L	H,H;AT	a0;W$8,J;A(F)(J*1),J;X	am;a0:U	D,D;X	a5;a1:A	J,H;A(F)(H*1),H;L	H,H;AT	a2;A	H,D;U	N,N;U	M,M;X	a7;a2:U	D,D;X	a5;a3:U	D,D;X	a5;a4:U	D,D;a5:
A D,r0+16(FP)
d
a6:W$4,N;A	D,R;A	H,D;A	R,H;a7:C	8(J),R;A(F)(R*1),R;W	N,R;A	R,R;A(R)(F*1),R;C	4(R),K;A(K)(F*1),K;I	K,$18;Z	a8;A	H,R;A	D,H;A	R,D;X	ah;a8:I	G,R;Z	ai;A	G,K;A(K)(F*1),K;L	K,K;V	a9;A	H,R;A	D,H;A	R,D;X	ah;a9:A	R,O;A(O)(F*1),O;I	O,K;Z	aa;A	H,R;A	D,H;A	R,D;X	ah;aa:C	12(G),H;A(H)(F*1),H;W$12,R;A(R)(F*1),R;I	R,H;V	ab;A$1,H;X	ag;ab:L	H,H;V	ac;U	H,H;X	ag;ac:L	R,R;V	ae;U	H,H;X	ag;ad:v	H;v	R;ae:A	H,K;P(K)(F*1),K;A	R,O;P(O)(F*1),O;I	O,K;V	af;L	K,K;V	ad;A$1,H;X	ag;af:U	H,H;ag:L	H,H;V	ak;A	D,H;ah:v	M;I	D,M;AR	a6;X	aj;ai:A$1,D;X	a5;aj:U	D,D
A D,r0+16(FP)
d
ak:A$1,D;X	a5;al:AK	H;W$4,J;am:A	J,N;A(N)(F*1),N;I	N,G;Z	an;I	H,$1;V	al;U	D,D;X	a5;an:A$1,D;X	a5

TEXT ·Fn16171(SB),$80-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
AZ	AL,(D);L	J,J;V	a0;A$-1,D;X	a7;a0:L	G,G;V	a1;A$-1,D;X	a7;a1:B	32(D),F;A	G,H;P(F)(H*1),H;L	H,H;V	a2;A$-1,D;X	a7;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C	88(J),H;A	H,68a;A(H)(F*1),F;L	F,F;V	a3
A	N,l2+16(FP)
A$10,J;B D,(f);A J,8a;S ·gcasmFwdFn15163(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),F;A	68a,R;A	D,(F)(R*1);L	D,D;Z	a8
A	l1+12(FP),G
A	l0+8(FP),J
A	R,H
A	l2+16(FP),N
A	D,F
B	m+0(FP),D
a3:L	N,N;V	a4;A	F,J;A$10348,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn15185(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9
A D,r0+24(FP)
d
a4:A	N,J;B D,(f);A J,8a;S ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),F;L	D,D;V	a5
A	l0+8(FP),M
C	132(M),R;A(R)(F*1),J;C	128(M),R;A(R)(F*1),N;W$136,M;B	G,D;U	G,G;A$12,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;A$-1,D
A D,r0+24(FP)
d
a5:A	D,64a;A	68a,M;A(M)(F*1),J;A	D,N;A$10348,H;B	G,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn15175(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Al	a6;U	D,D;X	a7;a6:B	32(F),R
A	l0+8(FP),M
C	132(M),K;A(K)(R*1),J;C	128(M),K;A(K)(R*1),N;W$136,M;B	F,D;U	G,G;A$12,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn15147(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),H;n	·_consts+8(SB),H;E(H),H;B	64(D),N;g	N,H;z	ac;B	56(D),N;w$4,H;B(N)(H*1),M;B	8(N)(H*1),F;B	Ty4(SB),J;g	M,J;V	ab;B(F),G;A	64a,J;q$-32;S	G;q$32
B	m+0(FP),G
I	40(G),$0;V	a9;A$-1,D;a7:
A D,r0+24(FP)
d
a8:
A	l0+8(FP),M
C	132(M),R;A(R)(F*1),J;C	128(M),R;A(R)(F*1),N;W$136,M;B	G,D;U	G,G;A$12,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;Z	aa;a9:U	D,D
A D,r0+24(FP)
d
aa:A$-1,D
A D,r0+24(FP)
d
ab:B	M,D;B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);Ad	D,D

TEXT ·Fn16248(SB),$88-12
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),F;C-16(F),H;B	32(D),N;A	H,80(D);L	J,J;Z	ag;C	12(J),M;A(M)(N*1),R;L	R,R;Z	ag;C	140(R),K;A(K)(N*1),K;L	K,K;V	ag
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,48a;A	H,64a;A	M,76a;C	212(R),F;A(F)(N*1),F;A	F,56a;A$1,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn16240(SB)
B	m+0(FP),D
I	40(D),$0;V	ah;B	32(D),F;A	76a,M;A(M)(F*1),R;L	R,R;Z	a0;C	212(R),K;A	56a,O;A	O,(F)(K*1);X	a1;a0:A	56a,O;a1:
A	l0+8(FP),J
C	8(J),K;A(K)(F*1),K;L	K,K;V	af;A	J,K;A(F)(K*1),K;P(K)(F*1),K;L	K,K;V	ae;C	32(J),H;A(H)(F*1),N;A	N,K;A(K)(F*1),K;I	K,$2;Al	ad;C	12(N),K;A(K)(F*1),K;L	K,K;Al	ad;L	R,R;Z	a2;W$212,R;A(R)(F*1),R;X	a3;a2:A	O,R;a3:W$8,N;C(K)(K*4),K;y$3,K;A	80(D),O;A	96(D),T;A	O,Y;u	T,O;W(F)(N*1),K;I	O,$65536;AJ	a4;S Hp10(SB);X	ai;a4:C-32(Y),N;A	N,80(D);A	K,N;A(N)(F*1),N;A(H)(F*1),H;I	N,$10;V	a6;C	4(K),N;A(N)(F*1),O;I	O,$-1;Z	a7;C	8(K),T;A(F)(T*1),T;I	T,$-1;V	a7;C	8(H),T;C(O)(O*4),O;y$3,O;W(F)(T*1),O;A	O,T;A(T)(F*1),T;I	T,$10;V	a7;C	12(O),T;A(T)(F*1),T;I	T,$6;V	a7;C	8(O),T;A(T)(F*1),T;I	T,$-1;V	a7;C	16(O),T;A(T)(F*1),T;I	T,$1;V	a7;C	20(O),T;A(T)(F*1),T;L	T,T;V	a7;C	12(K),T;A(F)(T*1),Y;C-4(Y),c;I	c,$9;AO	a7;E	c,c;A	H,G;A$519,H;AE	c,H;AH	a5;A	G,H;X	a7;a5:B	·_consts+920(SB),H;C(H)(Y*1),H;C-4(H),H;A	H,H;P(H)(F*1),H;A	H,(F)(T*1);C	4(O),H;A(H)(F*1),H;A	H,(F)(N*1);A	G,H;X	a7;a6:I	N,$11;Z	ac;a7:A(M)(F*1),N;L	N,N;Z	a8;C	212(N),O;A(O)(F*1),T;I	T,$4999;AR	ac;v	T;A	T,(F)(O*1);a8:A	N,68a;A	R,52a;C	4(K),O;A(O)(F*1),O;I	O,$-1;Z	a9;A	K,72a;A	H,60a;W$8,H;C(O)(O*4),G;y$3,G;W(F)(H*1),G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn16241(SB)
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),J
A	60a,H;A	68a,N;A	76a,M;A	52a,R;A	72a,K;a9:W$8,K;A(F)(K*1),K;I	K,$-1;V	aa;L	N,N;X	ab;aa:W$8,H;C(K)(K*4),G;y$3,G;W(F)(H*1),G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn16241(SB)
B	m+0(FP),D
B	32(D),F;A	68a,H;L	H,H
A	l0+8(FP),J
A	H,N;A	76a,M;A	52a,R;ab:Z	ac;C	212(N),H;AK(F)(H*1);ac:W$32,80(D);A(F)(M*1),H;L	H,H;Z	ad;W$212,H;A	R,(F)(H*1);ad:U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn16246(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ah;B	F,D;A	48a,F;X	ag;ae:A	64a,H;A	H,M;A$8738576,(F)(M*1);A$7,G;A$9742251,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn16140(SB)
B	m+0(FP),F
I	40(F),$0;V	ah;B	F,D;A	48a,F;X	ag;af:A	48a,F;ag:A	F,80(D)
d
ah:
d
ai:X	ai

TEXT ·Fn16348(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),H;C	12(J),M;A	M,52a;A(M)(H*1),R;C	116(R),K;A(K)(H*1),K;C	40(K),O;P(H)(O*1),O;AE$3,O;AH	a0;A	R,R;A(R)(H*1),R;I	R,$772;Al	a0;I	R,$65536;V	a1;a0:C	168(J),R;A(R)(H*1),R;AK	R;I	R,$4;AH	a1;C	1856(J),R;A(R)(H*1),R;I	R,$1;Z	a1;C	32(K),R;n	R,H;E(H),H;B	64(D),R;g	R,H;z	aa;B	56(D),R;w$4,H;B(H)(R*1),K;B	8(H)(R*1),F;B	Ty1(SB),H;g	K,H;V	a9;B(F),G;A	N,J;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),H
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,M;A	D,N
B	m+0(FP),D
X	a2;a1:I	N,$109;Z	a2;I	N,$116;Z	a2;A	N,J;B D,(f);A J,8a;S ·gcasmFwdFn16584(SB);E 16a,D
B	m+0(FP),G
B	32(G),H
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,M;A	D,N
B	m+0(FP),D
a2:L	N,N;Al	a6;Z	a3;C	72(J),R;A(H)(R*1),R;AE$0,R;AH	a6;a3:I	G,$2;V	a4;C	1896(J),R;A(H)(R*1),R;L	R,R;Z	a4;A	N,48a;C	2596(J),F;A(H)(F*1),J;A	R,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn16565(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H
A	l1+12(FP),G
A	l0+8(FP),J
A	48a,N;A	52a,M;a4:C	317(J),R;t	DIB,(H)(R*1);C	316(J),N;t	CL,(H)(N*1);C	312(J),N;A$1,(H)(N*1);C	2760(J),N;A(N)(H*1),N;L	N,N;V	a6;A(H)(M*1),N;W$80,N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	a8;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty1(SB),H;g	M,H;V	a7;B(F),G;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:
d
a6:
d
a7:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a8:S	Tbnd(SB);a9:B	K,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);Ad	D,D

TEXT ·Fn16525(SB),$96-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	12(J),H;A(H)(F*1),M;L	M,M;V	a0;U	M,M;A$1,H;X	a1;a0:A	H,68a;A	M,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn16546(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),H;A	68a,M;A(M)(H*1),M;W$216,M;A(M)(H*1),M
A	l1+12(FP),G
A	l0+8(FP),J
B	H,F;A	D,H
B	m+0(FP),D
a1:C	16(J),R;A(R)(F*1),R;L	R,R;Z	a3;A	R,H;A(F)(H*1),F;L	F,F;Z	a2;U	H,H;X	a7;a2:A	R,60a;U	J,J;A	G,N;A	R,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn16547(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),G;A	60a,N;W$1784,N;A(N)(G*1),M
A	l0+8(FP),J
A	D,H;B	G,F
B	m+0(FP),D
A	l1+12(FP),G
a3:L	H,H;AT	a7;L	M,M;Z	a7;A	J,N;P(F)(N*1),N;AE$6,N;AF	a7;A	H,64a;B	F,80a;A	M,G;A(F)(G*1),D;C	20(M),G;u(F)(G*1),D;A$20,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D
A	l0+8(FP),G
C	28(G),F;B	80a,H;A(H)(F*1),F;I	F,D;AO	a4;U	H,H;X	a7;a4:C	24(G),F;A(H)(F*1),F;C(F)(D*4),F;A	F,F;B	F,72a;A(H)(F*1),J
B	m+0(FP),D
A$9130459,G;A$464,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l1+12(FP),J
A$9130459,G;A$465,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18840(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:U	D,D
A D,r0+16(FP)
d
a6:B	32(F),G;B	72a,F;A	D,(G)(F*1);L	D,D;A$0,H;A	64a,G;s	G,H;a7:L	H,H;SETGT	CL;P	CL,D
A D,r0+16(FP)
d

TEXT ·Fn16689(SB),$104-44
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
E l6+32(FP),K
B	32(D),F;C	2472(J),O;A(F)(O*1),O;L	O,O;V	a0;U	F,F;X	a3;a0:A	G,O;P(F)(O*1),O;I	O,$23;Z	a1;U	F,F;X	a3;a1:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	M,l4+24(FP)
A	R,l5+28(FP)
A	K,l6+32(FP)
C	8(H),K;B$0,(F)(K*1);A	H,K;t$23,(F)(K*1);C	4(G),K;A(K)(F*1),K;W$4,H;A	K,(F)(H*1);A	R,H;A(H)(F*1),G;A	G,H;j$7,H;U$3,H;A	H,92a;C	12(R),K;A	H,(F)(K*1);C	8(R),H;A(H)(F*1),N;A	M,J;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18862(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;L	D,D;V	a2;B	F,D;B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$9129159,J;A$595,G;A$8542250,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),J
A$80,G;A$786691,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn16699(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;U	D,D
A D,r0+40(FP)
d
a2:B	32(F),H
A	l6+32(FP),M
A	M,M;A$1,(H)(M*1);B	F,D
A	l4+24(FP),J
A	92a,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18855(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;L	D,D;Z	a4;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	l4+24(FP),M
A	l5+28(FP),R
A	l6+32(FP),K
A$1,F;a3:L	F,F;A$0,H;A$28,F;s	F,H;W	H,M;W	H,R;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;A K,32a;S ·gcasmFwdFn16720(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;V	a5
A D,r0+40(FP)
d
a4:B	F,D;B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$9129159,J;A$600,G;A$8542250,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),J
A$80,G;A$786691,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn16699(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:U	D,D
A D,r0+40(FP)
d
a6:U	D,D
A D,r0+40(FP)
d

TEXT ·Fn17197(SB),$80-20
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),F;A	96(D),H;A	F,M;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	ab;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
C-32(M),F;A	F,80(D);A$80,J;A$9133859,G;A$83,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;L	D,D;Z	a7;A	D,64a;B	32(F),H;C	52(D),M;A$1,(H)(M*1);C	24(D),M;A$1,(H)(M*1);C	4(D),M
A	l0+8(FP),R
A	R,(H)(M*1);A	D,M;A$0,(H)(M*1);C	72(D),N;A	N,60a;A$12,J;A	D,G;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18786(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;L	D,D;Z	a4;B	32(F),H
A	l0+8(FP),N
W$36,N;A(H)(N*1),M;L	M,M;Z	a2;B	64(F),H;E	M,M;g	H,M;z	aa;B	56(F),H;w$4,M;B(H)(M*1),D;B	8(H)(M*1),H;B	Ty1(SB),J;g	D,J;V	a9;A	N,68a;B(H),G;B	F,D;A	64a,J;B	H,F;q$-32;S	G;q$32
B	m+0(FP),G
I	40(G),$0;V	a6;L	D,D;Z	a3;B	32(G),F;A	68a,J;A(F)(J*1),J;L	J,J;Z	a1;B	G,F;A	64a,G;X	a8;a1:B	F,H;B	G,F;a2:A	64a,G;C	20(G),J;A$1,(H)(J*1);X	a8;a3:B	G,D;B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A$9133859,J;A$99,G;A$8429295,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A$32,J;A$786693,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A$12,J;A	64a,G;A	60a,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18789(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;X	a5;a4:B	F,D;a5:A	64a,J;A$9133859,G;A$110,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:U	D,D
A D,r0+16(FP)
d
a7:U	G,G;a8:W$32,80(F);A	G,D
A D,r0+16(FP)
d
a9:B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);ab:X	ab

TEXT ·Fn17441(SB),$64-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;I	J,$1;V	a0;A	G,G;A(F)(G*1),G;A	G,J;A(F)(J*1),J;W$8,G;A	J,(F)(G*1);X	a6;a0:
B	D,m+0(FP)
I	J,$2;V	a3;A	G,M;A(F)(M*1),M;C	8(M),R;A(R)(F*1),R;L	R,R;Z	a2;I	R,$2;Z	a1;I	R,$3;V	a6;W$4,M;A(F)(M*1),M;C	16(M),R;A(F)(R*1),J;W$20,M;A(F)(M*1),G;A$9135452,N;A$250,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18831(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;A$1,D
A D,r0+24(FP)
d
a1:W$4,M;A(F)(M*1),M;C	16(M),R;A(F)(R*1),J;W$20,M;A(F)(M*1),G;A$9135452,N;A$247,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18831(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;A$1,D
A D,r0+24(FP)
d
a2:C	4(M),G;A(F)(G*1),G;A	G,48a;W$20,G;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn18570(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),G;A	48a,F;W$16,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn20024(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),G;A	48a,F;W$24,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn18622(SB)
B	m+0(FP),G
I	40(G),$0;V	a4;A$1,D
A D,r0+24(FP)
d
a3:I	J,$5;V	a6;A	G,G;A(F)(G*1),G;A	G,H;A(F)(H*1),H;C	8(G),N;A	H,(F)(N*1);I	H,$4;V	a6;A	N,52a;W$4,G;A(F)(G*1),G;A(G)(F*1),J;B D,(f);A J,8a;S ·gcasmFwdFn19065(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:U	D,D
A D,r0+24(FP)
d
a5:I	D,$1500;V	a6;B	32(G),G;A	52a,F;A$5,(G)(F*1);A$1,D
A D,r0+24(FP)
d
a6:A$1,D
A D,r0+24(FP)
d

TEXT ·Fn17706(SB),$80-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
AZ	AL,(D);L	N,N;AJ	a0;U	J,J;X	ac;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
L	J,J;Z	a1;B	32(D),F;A	J,M;A(M)(F*1),M;L	M,M;V	a3;a1:A$8,J;A$9135555,G;A$1204,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ae;L	D,D;V	a2;U	J,J;X	ac;a2:B	32(F),M
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
B	M,F;A	D,M
B	m+0(FP),D
a3:A	M,56a;A	M,R;B	R,64a;A(F)(R*1),K;L	K,K;V	a4;B D,(f);S ·gcasmFwdFn17308(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	ae;B	32(G),F;B	64a,M;A	D,(F)(M*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	56a,M;B	64a,R;A	D,K
B	m+0(FP),D
a4:C	4(M),O;A	O,60a;A(O)(F*1),T;L	T,T;V	a5;B D,(f);S ·gcasmFwdFn17308(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	ae;B	32(G),F;A	60a,M;A	D,(F)(M*1);B	64a,R;A(R)(F*1),K
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	56a,M;A	60a,O;A	D,T
B	m+0(FP),D
a5:L	K,K;V	a6;L	J,J;X	ab;a6:L	T,T;V	a7;L	J,J;X	ab;a7:A	K,J;A	N,H;A	G,N;A	T,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18727(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ae;B	32(F),G;L	D,D;Z	aa
A	l0+8(FP),F
L	F,F;V	a8;A	56a,J;X	ac;a8:A	F,F;A(F)(G*1),J;L	J,J;Z	a9;A	56a,J;X	ac;a9:A	56a,J;A	J,(G)(F*1);X	ac;aa:
A	l0+8(FP),H
L	H,H;B	F,D;A	H,J;A	56a,M;B	64a,R;A	60a,O;B	G,F;ab:Z	ad;A	J,G;A(F)(G*1),G;L	G,G;Z	ad;U	J,J;ac:A	J,D
A D,r0+24(FP)
d
ad:A(F)(R*1),J;B D,(f);A J,8a;S ·gcasmFwdFn17305(SB)
B	m+0(FP),D
I	40(D),$0;V	ae;B	32(D),G;A	60a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn17305(SB)
B	m+0(FP),D
I	40(D),$0;V	ae;A	56a,J;A$9135555,G;A$1215,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	af;ae:U	D,D
A D,r0+24(FP)
d
af:U	D,D
A D,r0+24(FP)
d

TEXT ·Fn17774(SB),$80-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
A	80(D),R;A	96(D),K;A	R,O;u	K,R;I	R,$65536;AJ	a0;S Hp10(SB);X	ac;a0:
B	D,m+0(FP)
B	32(D),R;C-32(O),K;A	K,80(D);A	J,K;A(R)(K*1),K;C	64(K),O;A(O)(R*1),O;L	O,O;V	a1;A$894,G;A$786689,F;X	a6;a1:A	G,T;A(R)(T*1),T;I	T,K;Z	a2;A$898,G;A$101,F;X	a6;a2:C	16(J),K;A(K)(R*1),K;L	K,K;Z	a3;C	4(G),T;A(T)(R*1),R;L	R,R;Z	a3;I	R,K;Z	a3;A$898,G;A$101,F;X	a6;a3:B	64(D),R;E	O,K;g	R,K;z	ab;B	56(D),R;w$4,K;B(R)(K*1),O;B	8(R)(K*1),F;B	Ty0(SB),R;g	O,R;V	aa
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l4+24(FP)
B(F),R;q$-32;S	R;q$32
B	m+0(FP),R
I	40(R),$0;V	a7;L	D,D;V	a4;U	D,D;X	a9;a4:B	R,D
A	l0+8(FP),J
A	l1+12(FP),G
A	l4+24(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17775(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;AT	a5;B	F,R;A$1,D;X	a9;a5:B	F,D;A$905,G;A$107,F;a6:A	F,68a;A	G,64a;B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$9134136,J;A	64a,G;A$8586043,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$16,J;A	68a,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:U	D,D
A D,r0+32(FP)
d
a8:B	F,R;U	D,D;a9:W$32,80(R)
A D,r0+32(FP)
d
aa:B	O,D;B	R,J;B	Ty2(SB),G;S	Tsig(SB);ab:S	Tbnd(SB);ac:X	ac

TEXT ·Fn17821(SB),$272-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
AZ	AL,(D);L	M,M;Z	a0;U	F,F;X	a1;a0:B	32(D),G;C	104(J),F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn17281(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a9;L	D,D;Z	a8;A	D,M;A	M,F;B	G,D;a1:A	M,148a;A	F,112a;A	M,J;B D,(f);A J,8a;S ·gcasmFwdFn17286(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),F
A	l1+12(FP),G
L	G,G;A$0,R;A$24165648,K;s	K,R;L	R,R;V	a2;L	G,G;AQ	R9B;P	R9B,R;X	aq;a2:A	G,R;B	·_consts+928(SB),K;B	·_consts+936(SB),O;P(O)(F*1),O;A(F)(R*1),R;A(K)(F*1),K;AE$2,O;AH	a4;C	16(G),O;P(F)(O*1),O;AE$2,O;AH	a4;B	·_consts+944(SB),O;A(F)(O*1),O;C	4(G),T;A(F)(T*1),T;A	O,Y;u	T,O;L	O,O;V	ap;L	Y,Y;AR	a3;U	O,O;X	ap;a3:C(R)(Y*4),R;C-4(R),R;C	1(Y),O;C(K)(Y*4),K;C-4(K),K;X	e5;a4:B	·_consts+944(SB),O;A(F)(O*1),O;C	4(G),T;A(F)(T*1),T;I	T,O;AT	a5;A	O,J;X	a6;a5:A	O,J;A	T,O;a6:A	R,216a;A	T,84a;A	80(D),Y;L	O,O;AR	a7;I	T,J;A$0,H;X	ac;a7:A	K,H;A	R,N;A	O,M;U	c,c;X	ab;a8:U	D,D
A D,r0+32(FP)
d
a9:U	D,D
A D,r0+32(FP)
d
aa:AK	O;W$4,K;A	204a,R;W$4,R
A	l1+12(FP),G
A	216a,N;A	T,c;A	84a,T;ab:A	R,204a;A	K,D;A(D)(F*1),D;A	D,256a;A	R,G;A(G)(F*1),G;A	G,252a;U	G,D;A	256a,T;u	G,T;U	G,T;AC	D,T;A	256a,R;U	R,T;AU$31,T;A	T,200a;Aa	T;C-4(Y),N;u	R,G;U	R,G;AC	D,G;A	252a,R;U	R,G;AU$31,G;A	G,R;Aa	G;A	G,(F)(N*1);j	c,T;A	200a,c;AC	c,T;j	G,T;j$1,R;AC	R,T;I	O,$1;V	aa;A	84a,R;I	R,J
B	m+0(FP),D
A	l1+12(FP),G
A	216a,R;A	H,K;A	M,O;A	T,H;A	84a,T;ac:AJ	ai;A	J,c;u	O,J;AE$0,J;AF	ad;A	Y,104a;C(K)(O*4),N;A	N,N;A(F)(N*1),N;C-4(Y),M;C	1(O),D;L	N,N;A$-1,R;A$0,Y;s	Y,R;A	R,212a;Aa	R;A	R,(F)(M*1);j$1,R;A	212a,Y;j	Y,H;AC	R,H;A	O,N;A	216a,R;A	104a,Y;A	D,O
B	m+0(FP),D
X	ae;ad:A	O,N;ae:I	J,$1;V	af;I	T,c;A	N,O;X	ai;af:C(K)(O*4),K;A	c,J;u	O,c;X	ah;ag:W$-2,c;W$8,K;A	216a,R;A	T,H;A	84a,T;ah:A	K,O;A(O)(F*1),O;C-4(Y),M;C	4(K),D;A	D,D;L	O,O;A$-1,O;A$0,R;s	R,O;A	O,208a;Aa	O;A	O,(F)(M*1);A(D)(F*1),D;j$1,O;A	208a,T;j	H,T;AC	O,T;L	D,D;A$-1,O;s	R,O;A	O,D;Aa	O;A	O,(F)(M*1);j$1,O;j	D,T;AC	O,T;I	c,$2;V	ag;A	84a,K;I	K,J
B	m+0(FP),D
A	216a,R;A	N,O;A	T,H;A	K,T;ai:AR	aj;A	H,O;X	ap;aj:A	T,K;u	O,T;AE$0,T;AF	ak;C(R)(O*4),c;A	c,c;A(F)(c*1),c;C-4(Y),J;v	O;L	c,c;A$-1,c;A	Y,N;A$0,Y;s	Y,c;A	c,M;Aa	c;A	c,(F)(J*1);j	M,H;AC	c,H;X	al;ak:A	Y,N;U	Y,Y;al:I	T,$1;V	am;A	H,O;X	ap;am:C(R)(O*4),R;u	O,K;X	ao;an:W$-2,K;W$8,R;A	J,H;ao:A	R,O;A(O)(F*1),O;C-4(N),T;C	4(R),c;A	c,c;L	O,O;A$-1,O;s	Y,O;A	O,J;Aa	O;A	O,(F)(T*1);A(c)(F*1),c;j	H,J;AC	O,J;L	c,c;A$-1,O;s	Y,O;A	O,c;Aa	O;A	O,(F)(T*1);j	c,J;AC	O,J;I	K,$2;V	an;A	J,O;ap:A	O,R;aq:L	R,R;Z	ax;L	G,G;A$0,R;A$24165668,K;s	K,R;L	R,R;V	ar;L	G,G;AQ	R9B;P	R9B,R;X	br;ar:A	G,R;B	·_consts+952(SB),K;B	·_consts+960(SB),O;P(O)(F*1),O;A(F)(R*1),R;A(K)(F*1),K;AE$2,O;AH	at;C	16(G),O;P(F)(O*1),O;AE$2,O;AH	at;B	·_consts+968(SB),O;A(F)(O*1),O;C	4(G),T;A(F)(T*1),T;A	O,Y;u	T,O;L	O,O;V	bq;L	Y,Y;AR	as;U	O,O;X	bq;as:C(R)(Y*4),R;C-4(R),R;C	1(Y),O;C(K)(Y*4),K;C-4(K),K;X	e2;at:B	·_consts+968(SB),O;A(F)(O*1),O;C	4(G),T;A(F)(T*1),T;I	T,O;AT	au;A	O,J;X	av;au:A	O,J;A	T,O;av:A	R,172a;A	T,80a;A	80(D),Y;L	O,O;AR	aw;I	T,J;A$0,H;X	bd;aw:A	K,H;A	R,N;A	O,M;U	c,c;X	bc;ax:A$11137,J;ay:
A	l0+8(FP),R
C	88(R),K;A	J,(F)(K*1);A	R,J
A	l2+16(FP),N
A	l3+20(FP),H
A	148a,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn17828(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),G;az:A	D,96a;A	148a,H;L	H,H;Z	b3;C	36(H),N;A(G)(N*1),M;L	M,M;V	b2;C	24(H),N;A(G)(N*1),M;C-1(M),R;A	R,(G)(N*1);C	32(H),N;A(G)(N*1),R;C	20(H),K;A(G)(K*1),K;C(K)(M*4),M;C-4(M),M;A	M,M;A(G)(M*1),M;I	M,R;AF	b4;C	12(H),K;A(G)(K*1),O;A	R,T;u	M,R;A	O,Y;u	R,O;A	O,(G)(K*1);C-1(Y),K;j$15,K;AE$0,R;AF	b1;AK	R;L	K,K;Z	b0;AK	K;X	b1;b0:C	4(H),O;A(G)(O*1),Y;W$320,Y;A(G)(Y*1),Y;A	Y,(G)(O*1);A$15,K;b1:C	1(M),O;I	T,O;V	b6;X	b4;b2:C-1(M),H;A	H,(G)(N*1);b3:B	F,D;A	112a,J;B D,(f);A J,8a;S ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;A	96a,D
A D,r0+32(FP)
d
b4:W$40,H;A$0,(G)(H*1);A	M,(G)(N*1);X	b3;b5:W$-2,R;b6:L	K,K;V	b7;C	4(H),K;A(G)(K*1),O;W$320,O;A(G)(O*1),O;A	O,(G)(K*1);A$15,K;X	b8;b7:AK	K;b8:L	K,K;Z	b9;AK	K;X	ba;b9:C	4(H),O;A(G)(O*1),T;W$320,T;A(G)(T*1),T;A	T,(G)(O*1);A$15,K;ba:I	R,$2;V	b5;X	b4;bb:AK	O;W$4,K;A	128a,R;W$4,R
A	l1+12(FP),G
A	172a,N;A	T,c;A	80a,T;bc:A	R,128a;A	K,D;A(D)(F*1),D;A	D,248a;A	R,G;A(G)(F*1),G;A	G,244a;U	G,D;A	248a,T;u	G,T;U	G,T;AC	D,T;A	248a,R;U	R,T;AU$31,T;A	T,124a;Aa	T;C-4(Y),N;u	R,G;U	R,G;AC	D,G;A	244a,R;U	R,G;AU$31,G;A	G,R;Aa	G;A	G,(F)(N*1);j	c,T;A	124a,c;AC	c,T;j	G,T;j$1,R;AC	R,T;I	O,$1;V	bb;A	80a,R;I	R,J
B	m+0(FP),D
A	l1+12(FP),G
A	172a,R;A	H,K;A	M,O;A	T,H;A	80a,T;bd:AJ	bj;A	J,c;u	O,J;AE$0,J;AF	be;A	Y,100a;C(K)(O*4),N;A	N,N;A(F)(N*1),N;C-4(Y),M;C	1(O),D;L	N,N;A$-1,R;A$0,Y;s	Y,R;A	R,168a;Aa	R;A	R,(F)(M*1);j$1,R;A	168a,Y;j	Y,H;AC	R,H;A	O,N;A	172a,R;A	100a,Y;A	D,O
B	m+0(FP),D
X	bf;be:A	O,N;bf:I	J,$1;V	bg;I	T,c;A	N,O;X	bj;bg:C(K)(O*4),K;A	c,J;u	O,c;X	bi;bh:W$-2,c;W$8,K;A	172a,R;A	T,H;A	80a,T;bi:A	K,O;A(O)(F*1),O;C-4(Y),M;C	4(K),D;A	D,D;L	O,O;A$-1,O;A$0,R;s	R,O;A	O,164a;Aa	O;A	O,(F)(M*1);A(D)(F*1),D;j$1,O;A	164a,T;j	H,T;AC	O,T;L	D,D;A$-1,O;s	R,O;A	O,D;Aa	O;A	O,(F)(M*1);j$1,O;j	D,T;AC	O,T;I	c,$2;V	bh;A	80a,K;I	K,J
B	m+0(FP),D
A	172a,R;A	N,O;A	T,H;A	K,T;bj:AR	bk;A	H,O;X	bq;bk:A	T,K;u	O,T;AE$0,T;AF	bl;C(R)(O*4),c;A	c,c;A(F)(c*1),c;C-4(Y),J;v	O;L	c,c;A$-1,c;A	Y,N;A$0,Y;s	Y,c;A	c,M;Aa	c;A	c,(F)(J*1);j	M,H;AC	c,H;X	bm;bl:A	Y,N;U	Y,Y;bm:I	T,$1;V	bn;A	H,O;X	bq;bn:C(R)(O*4),R;u	O,K;X	bp;bo:W$-2,K;W$8,R;A	J,H;bp:A	R,O;A(O)(F*1),O;C-4(N),T;C	4(R),c;A	c,c;L	O,O;A$-1,O;s	Y,O;A	O,J;Aa	O;A	O,(F)(T*1);A(c)(F*1),c;j	H,J;AC	O,J;L	c,c;A$-1,O;s	Y,O;A	O,c;Aa	O;A	O,(F)(T*1);j	c,J;AC	O,J;I	K,$2;V	bo;A	J,O;bq:A	O,R;br:L	R,R;Z	by;L	G,G;A$0,R;A$24165688,K;s	K,R;L	R,R;V	bs;L	G,G;AQ	R9B;P	R9B,R;X	cf;bs:A	G,R;B	·_consts+976(SB),K;B	·_consts+984(SB),O;P(O)(F*1),O;A(F)(R*1),R;A(K)(F*1),K;AE$2,O;AH	bu;C	16(G),O;P(F)(O*1),O;AE$2,O;AH	bu;B	·_consts+992(SB),O;A(F)(O*1),O;C	4(G),T;A(F)(T*1),T;A	O,Y;u	T,O;L	O,O;V	ce;L	Y,Y;AR	bt;U	O,O;X	ce;bt:C(R)(Y*4),R;C-4(R),R;C	1(Y),O;C(K)(Y*4),K;C-4(K),K;X	dz;bu:B	·_consts+992(SB),O;A(F)(O*1),O;C	4(G),T;A(F)(T*1),T;I	T,O;AT	bv;A	O,J;X	bw;bv:A	O,J;A	T,O;bw:A	T,76a;A	80(D),Y;L	O,O;AR	bx;I	T,J;A$0,H;X	c1;bx:A	K,H;A	R,N;A	O,M;U	c,c;X	c0;by:A$11138,J;X	ay;bz:AK	O;C	4(D),K;A	120a,R;W$4,R
A	l1+12(FP),G
A	T,c;A	76a,T;c0:A	R,120a;A	K,D;A(D)(F*1),D;A	D,240a;A	R,G;A(G)(F*1),G;A	G,236a;U	G,D;A	240a,T;u	G,T;U	G,T;AC	D,T;A	240a,R;U	R,T;AU$31,T;A	T,116a;Aa	T;u	R,G;U	G,R;AC	D,R;A	K,D;A	236a,K;U	R,K;AU$31,K;C-4(Y),R;A	K,G;Aa	K;A	K,(F)(R*1);j	c,T;A	116a,R;AC	R,T;j	K,T;j$1,G;AC	G,T;I	O,$1;V	bz;A	76a,R;I	R,J
B	m+0(FP),D
A	l1+12(FP),G
A	N,R;A	H,K;A	M,O;A	T,H;A	76a,T;c1:AJ	c7;A	J,c;u	O,J;AE$0,J;AF	c2;A	Y,108a;C(K)(O*4),N;A	N,N;A(F)(N*1),N;C-4(Y),M;C	1(O),D;L	N,N;A	R,N;A$-1,R;A$0,Y;s	Y,R;A	R,156a;Aa	R;A	R,(F)(M*1);j$1,R;A	156a,Y;j	Y,H;AC	R,H;A	N,R;A	108a,Y;A	O,N;A	D,O
B	m+0(FP),D
X	c3;c2:A	O,N;c3:I	J,$1;V	c4;I	T,c;A	N,O;X	c7;c4:A	R,160a;C(K)(O*4),K;A	c,J;u	O,c;X	c6;c5:W$-2,c;W$8,K;A	160a,R;A	T,H;A	76a,T;c6:A	K,O;A(O)(F*1),O;C-4(Y),M;C	4(K),D;A	D,D;L	O,O;A$-1,O;A$0,R;s	R,O;A	O,152a;Aa	O;A	O,(F)(M*1);A(D)(F*1),D;j$1,O;A	152a,T;j	H,T;AC	O,T;L	D,D;A$-1,O;s	R,O;A	O,D;Aa	O;A	O,(F)(M*1);j$1,O;j	D,T;AC	O,T;I	c,$2;V	c5;A	76a,K;I	K,J
B	m+0(FP),D
A	160a,R;A	N,O;A	T,H;A	K,T;c7:AR	c8;A	H,O;X	ce;c8:A	T,K;u	O,T;AE$0,T;AF	c9;C(R)(O*4),c;A	c,c;A(F)(c*1),c;C-4(Y),J;v	O;L	c,c;A$-1,c;A	Y,N;A$0,Y;s	Y,c;A	c,M;Aa	c;A	c,(F)(J*1);j	M,H;AC	c,H;X	ca;c9:A	Y,N;U	Y,Y;ca:I	T,$1;V	cb;A	H,O;X	ce;cb:C(R)(O*4),R;u	O,K;X	cd;cc:W$-2,K;W$8,R;A	J,H;cd:A	R,O;A(O)(F*1),O;C-4(N),T;C	4(R),c;A	c,c;L	O,O;A$-1,O;s	Y,O;A	O,J;Aa	O;A	O,(F)(T*1);A(c)(F*1),c;j	H,J;AC	O,J;L	c,c;A$-1,O;s	Y,O;A	O,c;Aa	O;A	O,(F)(T*1);j	c,J;AC	O,J;I	K,$2;V	cc;A	J,O;ce:A	O,R;cf:L	R,R;Z	cm;L	G,G;A$0,R;A$24165708,K;s	K,R;L	R,R;V	cg;L	G,G;AQ	R9B;P	R9B,R;X	d3;cg:A	G,R;B	·_consts+1000(SB),K;B	·_consts+1008(SB),O;P(O)(F*1),O;A(F)(R*1),R;A(K)(F*1),K;AE$2,O;AH	ci;C	16(G),O;P(F)(O*1),O;AE$2,O;AH	ci;B	·_consts+1016(SB),O;A(F)(O*1),O;C	4(G),T;A(F)(T*1),T;A	O,Y;u	T,O;L	O,O;V	d2;L	Y,Y;AR	ch;U	O,O;X	d2;ch:C(R)(Y*4),R;C-4(R),R;C	1(Y),O;C(K)(Y*4),K;C-4(K),K;X	dw;ci:B	·_consts+1016(SB),O;A(F)(O*1),O;C	4(G),T;A(F)(T*1),T;I	T,O;AT	cj;A	O,J;X	ck;cj:A	O,J;A	T,O;ck:A	T,72a;A	80(D),Y;L	O,O;AR	cl;I	T,J;A$0,H;X	cp;cl:A	K,H;A	R,N;A	O,M;U	c,c;X	co;cm:A$11139,J;X	ay;cn:AK	O;C	4(D),K;A	144a,R;W$4,R
A	l1+12(FP),G
A	T,c;A	72a,T;co:A	R,144a;A	K,D;A(D)(F*1),D;A	D,232a;A	R,G;A(G)(F*1),G;A	G,228a;U	G,D;A	232a,T;u	G,T;U	G,T;AC	D,T;A	232a,R;U	R,T;AU$31,T;A	T,140a;Aa	T;u	R,G;U	G,R;AC	D,R;A	K,D;A	228a,K;U	R,K;AU$31,K;C-4(Y),R;A	K,G;Aa	K;A	K,(F)(R*1);j	c,T;A	140a,R;AC	R,T;j	K,T;j$1,G;AC	G,T;I	O,$1;V	cn;A	72a,R;I	R,J
B	m+0(FP),D
A	l1+12(FP),G
A	N,R;A	H,K;A	M,O;A	T,H;A	72a,T;cp:AJ	cv;A	J,c;u	O,J;AE$0,J;AF	cq;A	Y,92a;C(K)(O*4),N;A	N,N;A(F)(N*1),N;C-4(Y),M;C	1(O),D;L	N,N;A	R,N;A$-1,R;A$0,Y;s	Y,R;A	R,192a;Aa	R;A	R,(F)(M*1);j$1,R;A	192a,Y;j	Y,H;AC	R,H;A	N,R;A	92a,Y;A	O,N;A	D,O
B	m+0(FP),D
X	cr;cq:A	O,N;cr:I	J,$1;V	cs;I	T,c;A	N,O;X	cv;cs:A	R,196a;C(K)(O*4),K;A	c,J;u	O,c;X	cu;ct:W$-2,c;W$8,K;A	196a,R;A	T,H;A	72a,T;cu:A	K,O;A(O)(F*1),O;C-4(Y),M;C	4(K),D;A	D,D;L	O,O;A$-1,O;A$0,R;s	R,O;A	O,188a;Aa	O;A	O,(F)(M*1);A(D)(F*1),D;j$1,O;A	188a,T;j	H,T;AC	O,T;L	D,D;A$-1,O;s	R,O;A	O,D;Aa	O;A	O,(F)(M*1);j$1,O;j	D,T;AC	O,T;I	c,$2;V	ct;A	72a,K;I	K,J
B	m+0(FP),D
A	196a,R;A	N,O;A	T,H;A	K,T;cv:AR	cw;A	H,O;X	d2;cw:A	T,K;u	O,T;AE$0,T;AF	cx;C(R)(O*4),c;A	c,c;A(F)(c*1),c;C-4(Y),J;v	O;L	c,c;A$-1,c;A	Y,N;A$0,Y;s	Y,c;A	c,M;Aa	c;A	c,(F)(J*1);j	M,H;AC	c,H;X	cy;cx:A	Y,N;U	Y,Y;cy:I	T,$1;V	cz;A	H,O;X	d2;cz:C(R)(O*4),R;u	O,K;X	d1;d0:W$-2,K;W$8,R;A	J,H;d1:A	R,O;A(O)(F*1),O;C-4(N),T;C	4(R),c;A	c,c;L	O,O;A$-1,O;s	Y,O;A	O,J;Aa	O;A	O,(F)(T*1);A(c)(F*1),c;j	H,J;AC	O,J;L	c,c;A$-1,O;s	Y,O;A	O,c;Aa	O;A	O,(F)(T*1);j	c,J;AC	O,J;I	K,$2;V	d0;A	J,O;d2:A	O,R;d3:L	R,R;Z	db;L	G,G;A$0,R;A$24165728,K;s	K,R;L	R,R;Z	da;A	G,R;B	·_consts+1024(SB),K;B	·_consts+1032(SB),O;P(O)(F*1),O;A(F)(R*1),R;A(K)(F*1),K;AE$2,O;AH	d6;C	16(G),O;P(F)(O*1),O;AE$2,O;AH	d6;B	·_consts+1040(SB),O;A(F)(O*1),O;C	4(G),T;A(F)(T*1),T;A	O,Y;u	T,O;L	O,O;V	d5;L	Y,Y;AT	d4;C(R)(Y*4),R;C-4(R),R;C	1(Y),O;C(K)(Y*4),K;C-4(K),K;X	dt;d4:U	H,H;X	dp;d5:A	O,H;X	dp;d6:B	·_consts+1040(SB),O;A(F)(O*1),O;C	4(G),T;A(F)(T*1),T;I	T,O;AT	d7;A	O,J;X	d8;d7:A	O,J;A	T,O;d8:A	T,260a;A	80(D),Y;L	O,O;AR	d9;I	T,J;A$0,H;X	dg;d9:A	K,H;A	R,N;A	O,M;U	c,c;X	df;da:L	G,G;AQ	R9B;P	R9B,R;X	dc;db:A$11140,J;X	ay;dc:L	R,R;V	dd;A$11141,J;X	ay;dd:B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$9120988,J;A$116,G;A$8873487,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$16,J;A$135,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),G;B	D,F;U	D,D;X	az;de:AK	O;C	4(D),K;A	136a,R;W$4,R
A	l1+12(FP),G
A	T,c;A	260a,T;df:A	R,136a;A	K,D;A(D)(F*1),D;A	D,224a;A	R,G;A(G)(F*1),G;A	G,220a;U	G,D;A	224a,T;u	G,T;U	G,T;AC	D,T;A	224a,R;U	R,T;AU$31,T;A	T,132a;Aa	T;u	R,G;U	G,R;AC	D,R;A	K,D;A	220a,K;U	R,K;AU$31,K;A	K,R;Aa	K;C-4(Y),G;A	K,(F)(G*1);j	c,T;A	132a,c;AC	c,T;j	K,T;j$1,R;AC	R,T;I	O,$1;V	de;A	260a,R;I	R,J
B	m+0(FP),D
A	l1+12(FP),G
A	N,R;A	H,K;A	M,O;A	T,H;A	260a,T;dg:AJ	dm;A	J,c;u	O,J;AE$0,J;AF	dh;A	Y,88a;C(K)(O*4),N;A	N,N;A(F)(N*1),N;C-4(Y),M;C	1(O),D;L	N,N;A	R,N;A$-1,R;A$0,Y;s	Y,R;A	R,180a;Aa	R;A	R,(F)(M*1);j$1,R;A	180a,Y;j	Y,H;AC	R,H;A	N,R;A	88a,Y;A	O,N;A	D,O
B	m+0(FP),D
X	di;dh:A	O,N;di:I	J,$1;V	dj;I	T,c;A	N,O;X	dm;dj:A	R,184a;C(K)(O*4),K;A	c,J;u	O,c;X	dl;dk:W$-2,c;W$8,K;A	184a,R;A	T,H;A	260a,T;dl:A	K,O;A(O)(F*1),O;C-4(Y),M;C	4(K),D;A	D,D;L	O,O;A$-1,O;A$0,R;s	R,O;A	O,176a;Aa	O;A	O,(F)(M*1);A(D)(F*1),D;j$1,O;A	176a,T;j	H,T;AC	O,T;L	D,D;A$-1,O;s	R,O;A	O,D;Aa	O;A	O,(F)(M*1);j$1,O;j	D,T;AC	O,T;I	c,$2;V	dk;A	260a,K;I	K,J
B	m+0(FP),D
A	184a,R;A	N,O;A	T,H;A	K,T;dm:AT	dp;A	T,K;u	O,T;AE$0,T;AF	dn;C(R)(O*4),c;A	c,c;A(F)(c*1),c;C-4(Y),J;v	O;L	c,c;A$-1,c;A	Y,N;A$0,Y;s	Y,c;A	c,M;Aa	c;A	c,(F)(J*1);j	M,H;AC	c,H;X	do;dn:A	Y,N;U	Y,Y;do:I	T,$1;Z	dp;C(R)(O*4),R;u	O,K;X	dr;dp:A	H,R;X	dc;dq:W$-2,K;W$8,R;A	J,H;dr:A	R,O;A(O)(F*1),O;C-4(N),T;C	4(R),c;A	c,c;L	O,O;A$-1,O;s	Y,O;A	O,J;Aa	O;A	O,(F)(T*1);A(c)(F*1),c;j	H,J;AC	O,J;L	c,c;A$-1,O;s	Y,O;A	O,c;Aa	O;A	O,(F)(T*1);j	c,J;AC	O,J;I	K,$2;V	dq;A	J,H;X	dp;ds:W$-4,R;W$-4,K;dt:A	K,T;A(T)(F*1),T;A	R,Y;A(Y)(F*1),Y;I	Y,T;V	du;AK	O;I	O,$2;AJ	ds;U	H,H;X	dp;du:A$-1,H;A$1,R;Av	R,H;X	dp;dv:W$-4,R;W$-4,K;dw:A	K,T;A(T)(F*1),T;A	R,Y;A(Y)(F*1),Y;I	Y,T;V	dx;AK	O;I	O,$2;AJ	dv;U	O,O;X	d2;dx:A$-1,O;A$1,R;Av	R,O;X	d2;dy:W$-4,R;W$-4,K;dz:A	K,T;A(T)(F*1),T;A	R,Y;A(Y)(F*1),Y;I	Y,T;V	e0;AK	O;I	O,$2;AJ	dy;U	O,O;X	ce;e0:A$-1,O;A$1,R;Av	R,O;X	ce;e1:W$-4,R;W$-4,K;e2:A	K,T;A(T)(F*1),T;A	R,Y;A(Y)(F*1),Y;I	Y,T;V	e3;AK	O;I	O,$2;AJ	e1;U	O,O;X	bq;e3:A$-1,O;A$1,R;Av	R,O;X	bq;e4:W$-4,R;W$-4,K;e5:A	K,T;A(T)(F*1),T;A	R,Y;A(Y)(F*1),Y;I	Y,T;V	e6;AK	O;I	O,$2;AJ	e4;U	O,O;X	ap;e6:A$-1,O;A$1,R;Av	R,O;X	ap

TEXT ·Fn1787(SB),$80-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
AZ	AL,(D);A	G,J;A	N,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn15415(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;Z	a1;B	32(F),H
A	l1+12(FP),M
C	36(M),R;A(R)(H*1),R;C	36(D),K;A	R,(H)(K*1);C	4(M),R;A(H)(R*1),R;I	R,$1;V	a0;A	D,68a;C	48(M),R;A(R)(H*1),R;L	R,R;V	a3;U	G,G;X	a7;a0:
A D,r0+24(FP)
d
a1:U	D,D
A D,r0+24(FP)
d
a2:A	68a,D
B	m+0(FP),F
A	H,R;a3:A	R,56a
A	l0+8(FP),J
A	D,G;A	R,N;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn1577(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;A	56a,H;A	H,H;A(H)(F*1),H;L	H,H;V	a2;A	68a,H;C	44(H),M;A(M)(F*1),M;X	a6;a4:U	D,D
A D,r0+24(FP)
d
a5:A	R,M;a6:C	24(M),R;A(R)(F*1),R;L	R,R;V	a5;A	H,D;B	F,H;A	M,G
B	m+0(FP),F
A	l1+12(FP),M
a7:W$44,M;A(H)(M*1),H;L	H,H;V	a9
A D,r0+24(FP)
d
a8:A	D,G;a9:A	H,60a;A	G,64a;B	F,D;A	H,J
A	l2+16(FP),G
U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn15415(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;Z	ac;B	32(F),H;A	64a,M;L	M,M;V	aa;A	68a,M;C	44(M),R;A	D,(H)(R*1);X	ab;aa:C	24(M),R;A	D,(H)(R*1);C	28(D),R;A	M,(H)(R*1);A	68a,M;ab:C	20(D),R;A	M,(H)(R*1);A	60a,R;C	36(R),K;A(K)(H*1),K;C	36(D),O;A	K,(H)(O*1);W$24,R;A(H)(R*1),H;L	H,H;V	a8;A	M,D
A D,r0+24(FP)
d
ac:B	F,D;A	68a,J;B D,(f);A J,8a;S ·gcasmFwdFn15359(SB)
B	m+0(FP),G
I	40(G),$0;V	a4;X	a1

TEXT ·Fn17909(SB),$72-12
Q
B m+0(FP),D
E l0+8(FP),J
AZ	AL,(D);L	J,J;Z	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;A$-64,G;X	a2;a0:
d
a1:C	4(H),G
A	l0+8(FP),J
a2:A	G,52a;C(G)(J*1),H;C	384(H),H;A	H,H;P(F)(H*1),M;AE$0,M;AF	a3;B	H,56a;C(G)(J*1),H;C	256(H),H;A	H,H;A(F)(H*1),J;A$8835466,G;A$42,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;A	52a,G
A	l0+8(FP),J
B	56a,H;a3:C(G)(J*1),M;C	256(M),M;A	M,M;A$0,(F)(M*1);A$0,(F)(H*1);C(G)(J*1),H;C	320(H),H;A	H,H;A$0,(F)(H*1);C(G)(J*1),H;C	128(H),H;A	H,H;A$0,(F)(H*1);C(G)(J*1),H;C	512(H),H;A	H,H;A$-1,(F)(H*1);C(G)(J*1),H;C	192(H),H;A	H,H;A$0,(F)(H*1);C(G)(J*1),H;C	64(H),H;A	H,H;A$0,(F)(H*1);C(G)(J*1),H;C	448(H),H;A	H,H;B	H,56a;A(F)(H*1),J;A$8835466,G;A$109,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;B	56a,H;A$0,(F)(H*1)
A	l0+8(FP),H
A	52a,M;C(M)(H*1),H;C	576(H),H;A	H,H;B	H,56a;A(H)(F*1),J;A$8835466,G;A$111,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;B	56a,H;A$0,(F)(H*1);A	52a,H;I	H,$-4;V	a1
A	l0+8(FP),J
A$9123943,G;A$207,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a0;a4:
d

TEXT ·Fn18062(SB),$112-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	80(D),M;A	M,76a;C-16(M),R;A	R,80(D);C-4(M),R;A	R,100a;A$0,(F)(R*1);C	8(N),K;A(K)(F*1),K;L	K,K;V	a5;C	12(N),H;A(F)(H*1),K;L	K,K;V	a0;U	J,J;X	ac;a0:
A	J,l0+8(FP)
A	H,96a;A	N,G;A(G)(F*1),J;B D,(f);A J,8a;S ·gcasmFwdFn18764(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	aa;A	D,84a;B	32(G),F;A	96a,H;A(H)(F*1),J;A	J,92a;B	G,D;A$58,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn37989(SB);E 16a,D;A	D,F
B	m+0(FP),H
n	32(H),F;P(F),F;I	F,$58;A$0,F;AW	D,F;L	F,F;Z	a1;A	92a,G;u	G,F;X	a2;a1:B	H,D;A	92a,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D;A	92a,G
B	m+0(FP),H
A	D,F;a2:A	84a,J;L	J,J;V	a3;B	H,D;A	76a,M;U	J,J;X	ac;a3:B	H,D;A	F,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18769(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;L	D,D;V	a4;B	F,D;A	76a,M;U	J,J;X	ac;a4:B	32(F),R
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	76a,M;A	D,K;B	R,F
B	m+0(FP),D
A	100a,R;a5:I	K,$8388607;z	a6;U	J,J;X	ac;a6:C	4(N),O;A(F)(O*1),O;C-256(O),T;I	T,$-255;AF	a7;U	J,J;X	ac;a7:L	J,J;V	a9;A	K,88a;A	O,80a;A	N,H;A(F)(H*1),J;U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn18739(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	aa;L	D,D;V	a8;B	F,D;A	76a,M;U	J,J;X	ac;a8:B	32(F),R
A	l1+12(FP),G
A	l2+16(FP),N
A	76a,M;A	88a,K;A	80a,O;A	D,J;B	R,F
B	m+0(FP),D
a9:C	16(N),R;A(R)(F*1),N;y$8,K;C(K)(O*1),F;W$-4,M;A	G,H;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn19229(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Z	ab;aa:U	D,D
A D,r0+24(FP)
d
ab:B	32(F),G;A	100a,J;A(J)(G*1),G;L	D,D;A$0,J;s	G,J;B	F,D;A	76a,M;ac:A	M,80(D);A	J,D
A D,r0+24(FP)
d

TEXT ·Fn18073(SB),$56-20
Q
B m+0(FP),D
E l0+8(FP),J
AZ	AL,(D);L	J,J;Z	ag;B	32(D),G;A	J,F;A(F)(G*1),G;I	G,$649;AT	a0;C-650(G),F;E	F,F;g	F,$9;AO	ah;AS ·Fn18073_jt74(SB),D;X(D)(F*8);AA$0x0F;AA$0x1F;AA$0x80;Aj$0xBF2AD53B;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x40D52AC4;X a6;AA$0x0F;AA$0x1F;AA$0x80;Aj$0xB0D7ECEE;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x4F281311;X a9;AA$0x0F;AA$0x1F;AA$0x80;Aj$0xB0E10176;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x4F1EFE89;X ab;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x034AE5D3;AA$0x0F;AA$0x1F;AA$0x80;Aj$0xFCB51A2C;X a1;AA$0x0F;AA$0x1F;AA$0x80;Aj$0xBF27C5E4;AA$0x0F;AA$0x1F;AA$0x80;Aj$0x40D83A1B;X a4;a0:I	G,$96;AR	a5;I	G,$30;V	a2;a1:A$30,D
A D,r0+16(FP)
d
a2:C-31(G),F;I	F,$5;z	ah;I	G,$37;V	a3;A$37,G;X	am;a3:I	G,$5;Z	ad;I	G,$61;V	ah;a4:A$61,D
A D,r0+16(FP)
d
a5:C-421(G),F;I	F,$3;AR	a8;I	G,$421;V	a7;a6:A$421,D
A D,r0+16(FP)
d
a7:L	F,F;AR	ah;X	ac;a8:I	G,$425;V	aa;a9:A$425,D
A D,r0+16(FP)
d
aa:C-426(G),F;I	F,$2;z	ah;I	G,$429;V	ac;ab:A$429,D
A D,r0+16(FP)
d
ac:I	G,$97;V	ae;ad:A$5,D
A D,r0+16(FP)
d
ae:I	G,$98;V	af;A$37,G;X	am;af:I	G,$166;V	ah;A$37,G;X	am;ag:U	G,G;ah:
B	D,m+0(FP)
A	G,44a;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn19055(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	ak;L	D,D;V	ai;U	F,F;X	aj;ai:B	32(G),F;C	16(D),H;A(H)(F*1),F;aj:A	F,40a;A	D,J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn17014(SB)
B	m+0(FP),G
I	40(G),$0;Z	al;ak:U	D,D
A D,r0+16(FP)
d
al:A	40a,G;L	G,G;A$0,G;A	44a,F;s	F,G;am:A	G,D
A D,r0+16(FP)
d

TEXT ·Fn18098(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,52a;C-48(H),N;A	N,80(D);C-4(H),N;A$0,(F)(N*1);C-12(H),N;B$0,(F)(N*1);C-20(H),N;B$0,(F)(N*1);C-28(H),N;B$0,(F)(N*1);C-36(H),N;A	G,(F)(N*1);C-40(H),G;A	J,(F)(G*1);L	J,J;Z	a1;C	12(J),G;A(G)(F*1),G;L	G,G;Z	a1;A	G,G;A(G)(F*1),G;C-32(H),N;A	G,(F)(N*1);L	G,G;Z	a1;C	20(J),G;A(G)(F*1),G;L	G,G;Z	a0;C	16(J),G;A(G)(F*1),G;L	G,G;Z	a0;C-40(H),J;B D,(f);A J,8a;S ·gcasmFwdFn18099(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a2;L	D,D;SETGT	DL;P	DL,F;X	a4;a0:B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$9133638,J;A$87,G;A$8700812,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$59,J;A$786693,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;B	F,G;U	F,F;X	a4;a1:B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$9133638,J;A$79,G;A$8700812,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$59,J;A$101,G;A$9333968,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:U	D,D
A D,r0+16(FP)
d
a3:B	F,G;U	F,F;a4:A	52a,J;A	J,80(G);A	F,D
A D,r0+16(FP)
d

TEXT ·Fn18140(SB),$112-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;A	F,92a;C-16(F),H;A	H,80(D);L	N,N;AJ	a0;A$106,G;U	J,J;X	a6;a0:
A	J,l0+8(FP)
A	G,J;A	N,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17317(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;V	a1;B	F,D;A$106,G;U	J,J;X	a6;a1:A	D,88a
A	l0+8(FP),J
W$8,J;A	92a,G;W$-4,G;B	F,D;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18670(SB)
B	m+0(FP),D
B	32(D),F;A	92a,N;C-4(N),M;A(M)(F*1),M;L	M,M;Z	a5;C	4(M),H;A(H)(F*1),H;C	16(M),R;P(F)(R*1),R;C-1(H),K;AE$2,R;AF	a3;C	8(M),R;A(R)(F*1),R;L	R,R;AT	a2;B	F,96a;A	H,76a;A	M,M;A(F)(M*1),M;U	G,G;U	J,J;X	af;a2:U	G,G;X	ad;a3:L	H,H;V	a4;U	F,F;X	a9;a4:A	M,M;A(F)(M*1),M;C(M)(H*4),H;C-4(H),H;A	H,H;A(H)(F*1),F;A	F,H;l$16,F;y$5,K;L	F,F;A$0,M;A$16,R;s	R,M;A	H,R;s	F,H;A	H,F;l$8,H;L	H,H;A$0,O;A$8,T;s	T,O;s	H,F;A	F,H;l$4,F;L	F,F;A$0,T;A$4,Y;s	Y,T;s	F,H;A	H,F;l$2,H;L	H,H;A$0,Y;A$2,c;s	c,Y;s	H,F;L	R,R;Aq	SIB;P	SIB,H;AC	H,K;AC	M,K;AC	O,K;AC	T,K;AC	K,Y;I	F,$1;Az	DL;P	DL,F;W	Y,F;X	a9;a5:A$107,G;A	88a,J;a6:A	J,84a;A	G,80a;B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$9118804,J;A$413,G;A$8414164,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$5,J;A	80a,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A	84a,J;B D,(f);A J,8a;S ·gcasmFwdFn17307(SB)
B	m+0(FP),G
I	40(G),$0;V	a8;U	D,D;a7:A	92a,F;A	F,80(G)
A D,r0+24(FP)
d
a8:U	D,D
A D,r0+24(FP)
d
a9:W$14,F;I	F,$15;AF	aa;A$107,G;A	88a,J;X	a6;aa:W$-8,N
A	l0+8(FP),J
A	88a,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18136(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;V	ab;B	F,D;A$102,G;A	88a,J;X	a6;ab:B	F,D
A	l0+8(FP),J
A	88a,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18156(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;I	D,$1;V	ac;B	F,G;A$1,D;X	a7;ac:B	F,D;A$106,G;A	88a,J;X	a6;ad:L	H,H;A$0,F;s	G,F;X	a9;ae:AK	R;A	72a,M;W$4,M;AK	K;A	H,G;A	F,J;B	96a,F;A	76a,H;af:A	M,72a;A	M,O;A(O)(F*1),O;A	O,T;l$16,O;L	O,O;A	T,Y;s	O,T;A	T,68a;A$0,O;A$16,c;s	c,O;l$8,T;L	T,T;A	68a,H;s	T,H;A	H,64a;A$0,T;A$8,c;s	c,T;l$4,H;L	H,H;A	64a,c;s	H,c;A	c,60a;A$0,H;A$4,F;s	F,H;l$2,c;L	c,c;A$0,F;A$2,M;s	M,F;A	60a,M;s	c,M;L	K,K;A$-1,c;s	G,c;Z	ag;U	F,F;X	ah;ag:L	Y,Y;Aq	R13B;P	R13B,Y;AC	Y,O;AC	T,O;AC	H,O;AC	F,O;I	M,$1;Az	DL;P	DL,F;W	O,F;ah:A	c,H;Aa	c;j$32,c;C(c)(J*1),M;W	M,F;I	R,$1;V	ae;A	76a,H;A	F,G;X	ad

TEXT ·Fn18184(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	100(J),H;A(F)(H*1),H;I	H,$27910664;V	a8
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C	96(J),G;A(G)(F*1),J;B D,(f);A J,8a;S ·gcasmFwdFn18146(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;L	D,D;Z	a8;A	D,60a;B	32(G),F
A	l0+8(FP),N
C	64(N),H;A(H)(F*1),H;C	64(D),M;A	H,(F)(M*1)
A	l1+12(FP),H
AE$2,H;AH	a0;C	76(N),M;A(M)(F*1),M;C	76(D),R;A	M,(F)(R*1);L$3,H;V	a6;A	D,G
B	m+0(FP),F
X	a5;a0:C	8(D),J;C	8(N),F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn18677(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;V	a1;A	60a,D;B	F,G;X	a6;a1:B	32(F),H
A	l0+8(FP),N
C	76(N),M;A(M)(H*1),M;A	60a,G;C	76(G),R;A	M,(H)(R*1)
A	l1+12(FP),M
AE$1,M;AF	a3;C	68(N),R;A(R)(H*1),J;L	J,J;Z	a3;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn17311(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;B	32(G),F;A	60a,J;C	68(J),H;A	D,(F)(H*1);L	D,D;V	a2;A	J,D;X	a6;a2:A	J,G
A	l0+8(FP),N
A	l1+12(FP),M
B	F,H
B	m+0(FP),F
a3:AE$0,M;AF	a5;C	72(N),M;A(H)(M*1),J;L	J,J;Z	a5;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn17311(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;B	32(G),F;A	60a,J;C	72(J),H;A	D,(F)(H*1);L	D,D;V	a4;A	J,D;X	a6;a4:A	J,G
B	m+0(FP),F
A	l0+8(FP),N
a5:W$88,G;W$88,N;B	F,D;A$6,J;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18787(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;V	a9;A	60a,D;B	F,G;a6:A	D,J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn18147(SB)
B	m+0(FP),G
I	40(G),$0;Z	a8;a7:U	D,D
A D,r0+16(FP)
d
a8:U	D,D
A D,r0+16(FP)
d
a9:A	60a,D
A D,r0+16(FP)
d

TEXT ·Fn18347(SB),$96-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;A	80(D),M;C-16(M),R;A	R,80(D);C-4(M),R;A$0,(F)(R*1);C-8(M),K;A$0,(F)(K*1);L	J,J;V	a0;U	G,G;X	ab;a0:A	N,O;AC	G,N;L	N,N;V	a1;U	G,G;X	ab;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,60a;A	K,76a;L	O,O;Z	a3;L	H,H;Z	a3
A	G,l1+12(FP)
A	R,72a;C	68(J),G;A	G,64a;C	72(J),R;A	R,68a;A(R)(F*1),N;C-4(M),H;A	O,J;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18914(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;V	a2;B	F,D;A	60a,M;U	G,G;X	ab;a2:B	32(F),M;A	72a,R;A(R)(M*1),G;A	68a,R;A(R)(M*1),R;I	R,G;V	a8;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
A	76a,K;B	M,F;A	60a,M;a3:C-12(M),R;C	9(J),O;A	O,(F)(R*1);L	G,G;Z	a5;C-12(M),F;C-8(M),H;A	G,J;A	F,G;A$57,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18914(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;V	a4;B	F,D;A	60a,M;U	G,G;X	ab;a4:B	32(F),G;A	76a,J;A(J)(G*1),J
A	l0+8(FP),H
C	72(H),N;A(N)(G*1),N;I	N,J;Z	a7;B	F,D;A	60a,M;U	G,G;X	ab;a5:B D,(f);A J,8a;S ·gcasmFwdFn18346(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a9;L	D,D;V	a6;B	G,D;A	60a,M;U	G,G;X	ab;a6:B	32(G),F
A	l0+8(FP),H
B	F,D;B	G,F;B	D,G;a7:C	8(H),J;P(G)(J*1),H;AC$1,H;t	SIB,(G)(J*1);B	F,D;A	60a,M;A$1,G;X	ab;a8:A	64a,R;A	R,R;B	R,80a;A(R)(M*1),J;B	F,D;A$9132372,N;A$79,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18836(SB)
B	m+0(FP),F
I	40(F),$0;Z	aa;a9:U	D,D
A D,r0+24(FP)
d
aa:B	32(F),G;B	80a,J;A$0,(G)(J*1);B	F,D;A	60a,M;U	G,G;ab:A	M,80(D);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn18401(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),F;A	96(D),H;A	F,M;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	ae;a0:C-32(M),F;A	F,80(D);L	J,J;V	a1;U	J,J;X	a9;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A$8,J;A$9134067,G;A$31,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;A	D,60a;L	D,D;Z	a5;B	32(F),H
A	l0+8(FP),N
C	20(N),M;A	N,R;A(R)(H*1),R;n	H,M;L	R,R;V	a2;U	H,H;X	a3;a2:W$108,R;A(R)(H*1),H;a3:E(M),M;B	64(F),R;g	R,M;z	ad;B	56(F),R;w$4,M;B(M)(R*1),K;B	8(M)(R*1),M;B	Ty1(SB),J;g	K,J;V	ac;B(M),G;B	F,D;A	H,J;B	M,F;q$-32;S	G;q$32
B	m+0(FP),G
I	40(G),$0;V	a7;B	32(G),F;A	60a,J;C	4(J),H;A	D,(F)(H*1);L	D,D;Z	a4;A	J,H
A	l0+8(FP),N
C	16(N),M;v(F)(M*1);A	N,(F)(H*1);B	G,D;X	a9;a4:B	G,D;B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$9134067,J;A$35,G;A$8436536,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$6,J;A$524294,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H
A	l0+8(FP),N
W$28,N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	ab;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),J;g	M,J;V	aa;B(F),G;U	J,J;q$-32;S	G;q$32
B	m+0(FP),D
I	40(D),$0;V	a7;X	a6;a5:B	F,D;B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$9134067,J;A$35,G;A$8436536,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$6,J;A$524294,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;a6:A	60a,J;A$9134067,G;A$38,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:U	D,D
A D,r0+16(FP)
d
a8:B	F,D;U	J,J;a9:W$32,80(D);A	J,D
A D,r0+16(FP)
d
aa:B	M,D;B	Ty2(SB),G;S	Tsig(SB);ab:S	Tbnd(SB);ac:B	K,D;B	Ty2(SB),G;S	Tsig(SB);ad:S	Tbnd(SB);ae:X	ae

TEXT ·Fn18886(SB),$72-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
AZ	AL,(D);L	J,J;Z	a3;L	G,G;Z	a3
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
L	N,N;V	a0;L	H,H;V	a3;a0:A$40,J;A$9132556,G;A$55,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;Z	a2;A	D,60a;B	32(F),H;C	12(D),N
A	l3+20(FP),M
A	M,(H)(N*1);C	4(D),N;A$5,(H)(N*1);A	D,N
A	l1+12(FP),R
A	R,(H)(N*1);C	7(M),N;l$3,N;C	8(D),M;A$0,(H)(M*1);C	16(D),M;A	N,(H)(M*1)
A	l0+8(FP),M
A	M,R;W	N,(H)(R*1);C	8(M),N;A(H)(N*1),J;A	D,G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn19448(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;AR	a1;B	F,D;A	60a,J;A$9132556,G;A$68,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;U	D,D
A D,r0+24(FP)
d
a1:B	32(F),G;A	60a,F;W$24,F
A	l2+16(FP),J
A	J,(G)(F*1);A$1,D
A D,r0+24(FP)
d
a2:U	D,D
A D,r0+24(FP)
d
a3:B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A$9132556,J;A$369,G;A$8846956,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A$15,J;A$786690,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:U	D,D
A D,r0+24(FP)
d
a5:U	D,D
A D,r0+24(FP)
d

TEXT ·Fn18905(SB),$56-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;C(H)(N*1),M;C-1(M),M;A	M,M;n	F,M;AP(M),M;L	M,M;Al	a2;I	H,G;AH	a0;Z	a5;u	G,H;C(N)(G*1),M;X	a7;a0:u	H,G;L	G,G;Z	a1
A	J,l0+8(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
W	H,J;A	G,N;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB)
B	m+0(FP),D
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),N
a1:L	H,H;Z	a4;A	N,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A$1,D
A D,r0+24(FP)
d
a2:B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$9123201,J;A$185,G;A$9056767,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$15,J;A$125,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;U	D,D
A D,r0+24(FP)
d
a3:U	D,D
A D,r0+24(FP)
d
a4:A$1,D
A D,r0+24(FP)
d
a5:L	G,G;Z	a4;A	G,F;A	N,G;A	F,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);X	a4;a6:AK	H;v	M;a7:A	M,R;P(F)(R*1),R;L	R,R;V	a8;I	H,$1;V	a6;X	a5;a8:B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$9123201,J;A$156,G;A$8668006,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$15,J;A$126,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;U	D,D
A D,r0+24(FP)
d

TEXT ·Fn19193(SB),$112-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),F;A	80(D),R;C-16(R),K;A	K,80(D);C-4(R),K;A$0,(F)(K*1);C	20(N),O;A(O)(F*1),O;L	O,O;V	a0;A$0,T;X	a1;a0:A	O,T;A(T)(F*1),T;a1:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	M,l4+24(FP)
A	R,72a;A	K,84a;V	a2;U	F,F;X	a3;a2:W$4,O;A(O)(F*1),F;a3:
B	D,m+0(FP)
A	T,J;A	H,G;A	F,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18623(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;V	a4;A$-1,D;X	aa;a4:A	D,80a;A	D,J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn17954(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;L	D,D;AR	a5;B	G,D;A	80a,J;B D,(f);A J,8a;S ·gcasmFwdFn18622(SB)
B	m+0(FP),G
I	40(G),$0;V	a8;B	G,F;A$-1,D;X	aa;a5:B	32(G),F
A	l2+16(FP),K
W$12,K;A(K)(F*1),K;C	8(K),O;A(O)(F*1),M;A	K,K;A(K)(F*1),R;A	72a,N;C-4(N),F;W$-8,N;B	G,D;A	80a,J;A	F,G
A	l4+24(FP),H
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn17956(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;AT	a6;B	32(F),M
A	l0+8(FP),R
A	R,R;B	R,96a;A(R)(M*1),J
A	l1+12(FP),R
A	R,R;B	R,88a;A(R)(M*1),G;B	F,D;A$9122206,N;A$207,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;B	32(D),G;A	84a,F;A(F)(G*1),F;B	96a,H;A	F,(G)(H*1);A	72a,F;W$-8,F;A(F)(G*1),F;B	88a,H;A	F,(G)(H*1);A	80a,J;B D,(f);A J,8a;S ·gcasmFwdFn18622(SB)
B	m+0(FP),G
I	40(G),$0;V	a8;B	G,F;A$1,D;X	aa;a6:A	D,76a;B	F,D;A	80a,J;B D,(f);A J,8a;S ·gcasmFwdFn18622(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A	76a,F;L	F,F;Z	a7;B	D,F;A	76a,D;X	aa;a7:B	32(D),F;A	84a,H;A(H)(F*1),J;A$9122206,G;A$214,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a9;a8:U	D,D
A D,r0+32(FP)
d
a9:U	D,D;aa:A	72a,G;A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn19225(SB),$96-24
Q
B m+0(FP),D
B l0+8(FP),J
E l1+16(FP),G
E l2+20(FP),N
A	80(D),H;A	96(D),M;A	H,R;u	M,H;I	H,$65536;Al	a2;B	32(D),H;C-32(R),M;A	M,80(D);C	4(G),M;A(M)(H*1),R;L	R,R;V	a0;A$-1,R;X	a1;a0:A	R,R;A(R)(H*1),R;a1:L	R,R;AT	a4
B	D,m+0(FP)
A	G,l1+16(FP)
A	N,l2+20(FP)
A	M,68a;v	R;U	F,F;X	a5;a2:S Hp10(SB);a3:Ad	D,D;X	a3;a4:W$32,80(D)
d
a5:A(H)(M*1),K;C-2(R),O;L	K,K;V	a6;U	T,T;X	a9;a6:L	O,O;AJ	a7;U	T,T;X	a9;a7:A	K,T;A(H)(T*1),T;I	T,O;AR	a8;U	T,T;X	a9;a8:C	4(K),T;A(H)(T*1),T;C(T)(R*4),T;C-8(T),T;A	T,T;A(T)(H*1),T;a9:A	T,Y;A(Y)(H*1),Y;C	4(N),c;A(H)(c*1),c;I	c,Y;V	ae;A	R,60a;A	T,64a;A	F,56a;L	K,K;Z	ad;L	O,O;Al	ad;A	K,Y;A(H)(Y*1),c;I	c,O;AT	ad;C	4(K),J;A(H)(J*1),J;C-1(c),G;C(J)(R*4),N;C-8(N),N;I	G,O;Z	ab;Aa	O;W	c,O;y$2,O;L	O,O;Z	aa;B	H,80a;A	K,52a;B	Y,72a;C(J)(R*4),G;C-4(G),G;A	N,J;A	O,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
B	m+0(FP),D
A	56a,F;B	80a,H;A	68a,M;A	60a,R;A	52a,K;A	64a,T;B	72a,Y;aa:A(H)(Y*1),O;C-1(O),N;X	ac;ab:A	O,N;A	c,O;ac:A	N,(H)(Y*1);C	8(K),N;A(H)(N*1),K;L	K,K;Aq	R10B;P	R10B,K;I	O,$3;SETLT	R11B;P	R11B,O;AC	O,K;A	K,(H)(N*1)
A	l1+16(FP),G
A	l2+20(FP),N
ad:C	8(T),K;C	16(T),O;n	H,O;E(O),O;B	64(D),Y;A(H)(K*1),J;g	Y,O;z	aj;B	56(D),H;w$4,O;B(H)(O*1),K;B	8(H)(O*1),H;B	Ty4(SB),O;g	K,O;V	ai;B(H),G;B	H,F;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	ah;A	64a,J;A$9118368,G;A$224,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	ah;B	32(D),H;A	56a,F;v	F
A	l1+16(FP),G
A	l2+20(FP),N
A	68a,M;A	60a,R;ae:AK	R;I	R,$1;AO	a5;L	F,F;AT	a4;A	N,F;C	8(G),N;A(H)(N*1),M;A(H)(F*1),F;L	M,M;V	af;U	M,M;X	ag;af:W$52,M;A(H)(M*1),M;ag:A	N,68a;W$8,F;u	M,(H)(F*1);A(H)(N*1),J;A$11825,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn18717(SB)
B	m+0(FP),D
I	40(D),$0;V	ah;B	32(D),G;A	68a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn18713(SB)
B	m+0(FP),G
I	40(G),$0;V	ah;B	G,D;X	a4;ah:
d
ai:B	K,D;B	O,J;B	Ty2(SB),G;S	Tsig(SB);aj:S	Tbnd(SB);Ad	D,D

TEXT ·Fn19302(SB),$104-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;C-16(F),M;B	32(D),R;A	M,80(D);L	G,G;V	a0;A	N,G;A$0,(R)(G*1);U	M,M;X	a9;a0:I	G,$1;V	a1;U	M,M;X	a9;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	F,60a;C-4(F),G;A	G,76a;A$4,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn19282(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;B	32(F),M;L	D,D;AR	a2
A	l2+16(FP),G
A	G,G;A$1,(M)(G*1);B	F,D;A	60a,F;U	M,M;X	a9;a2:A	60a,R;C-4(R),K;A(K)(M*1),M
A	l1+12(FP),O
A	O,T;An	O;A	T,T;At	T,M;B	M,Y;Am$32,M;I	O,Y;AH	a3;B	F,D;A	R,F;X	a9;a3:B	T,80a;A	K,72a;B	M,88a;A$10,D;X	a5;a4:C-1(M),D;B	O,Y;a5:A	D,64a;A	Y,68a;B	F,D
A	l0+8(FP),J
A	76a,G;A$4,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn19282(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;B	32(F),M;L	D,D;AT	a8;A	72a,R;A(R)(M*1),M;B	80a,K;At	K,M;B	M,O;Am$32,M;A	68a,T;W	T,M;I	T,M;AO	a7;I	M,$-1;V	a6;A	64a,M;I	M,$1;V	a4;B	F,D;A	60a,F;B	88a,M;X	a9;a6:B	F,D;A	60a,F;B	88a,M;X	a9;a7:B	88a,M;v	M;B	F,D;A	60a,F;X	a9;a8:
A	l2+16(FP),G
A	G,G;A$1,(M)(G*1);B	F,D;A	60a,F;U	M,M;a9:A	F,80(D);A	M,D
A D,r0+24(FP)
d
aa:U	D,D
A D,r0+24(FP)
d

TEXT ·Fn1947(SB),$88-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	J,M;B	M,64a;C	12(J),R;A	R,60a;A(R)(F*1),K;C	8(J),O;A	O,56a;A(O)(F*1),T;A(M)(F*1),Y;I	T,K;Z	a0;y$5,T;C	20(J),c;A(c)(F*1),G;y$5,G;C	32(G),H;I	T,H;Z	af;u	G,T;C(G)(Y*1),K;C(G)(Y*1),Y;C	32(Y),Y;W$-32,T;X	ah;a0:
B	D,m+0(FP)
A	Y,J;A	K,G;A$32,N;A$1255,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn37972(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F
A	l0+8(FP),H
C	16(H),M;A(M)(F*1),N;A	N,R;y$2,R;L	R,R;Z	a1;B	F,72a;A	M,52a;A	N,48a;W$4,H;A(H)(F*1),J;A$255,G;A	R,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);B	72a,F
A	l0+8(FP),H
A	48a,N;A	52a,M;a1:A(M)(F*1),D;C	20(H),G;A	D,(F)(G*1);A	60a,D;A(D)(F*1),D;L	D,D;Z	a4;A	56a,G;A(G)(F*1),J;AK	N;B	64a,M;A(M)(F*1),M;I	J,D;V	a2;C	28(M),D;U	J,J;X	ae;a2:C	8(M),D;P(D)(F*1),D;L	D,D;V	a3;U	D,D;X	a8;a3:U	D,D;X	a7;a4:A	56a,D;A$0,(F)(D*1);X	a6;a5:
d
a6:
d
a7:C	4(H),J;A(J)(F*1),J;C	12(M),R;A	R,R;A(R)(F*1),R;j	N,R;C(J)(R*4),J;C	28(M),R;A	R,R;A	J,J;A(J)(F*1),K;A	K,(F)(R*1);A	D,(F)(J*1);v	D;A(G)(F*1),J;I	J,D;z	a6;C	40(M),R;A	R,R;P(R)(F*1),R;W$32,M;L	R,R;V	a7;a8:C	1(D),R;I	J,R;z	a9;C	32(M),K;X	ab;a9:A	D,(F)(G*1);X	a6;aa:W$32,K;ab:C	8(K),O;A	O,O;P(O)(F*1),O;L	O,O;Z	ac;C	8(K),O;B(O)(F*1),O;C	8(M),T;B	O,(F)(T*1);C	24(K),O;B(O)(F*1),O;C	24(M),T;B	O,(F)(T*1);C	16(K),O;B(O)(F*1),O;C	16(M),T;B	O,(F)(T*1);A	K,O;B(O)(F*1),O;A	M,T;B	O,(F)(T*1);C	4(H),O;A(O)(F*1),O;C	12(M),T;A(T)(F*1),T;j	N,T;C(O)(T*4),O;C	28(M),T;A	O,O;A(O)(F*1),Y;A	Y,(F)(T*1);A	D,(F)(O*1);A(G)(F*1),J;W$32,M;v	D;ac:v	R;I	J,R;AO	aa;X	a9;ad:W$32,D;ae:C	4(H),M;A(M)(F*1),M;C-16(D),R;A	R,R;A(R)(F*1),R;j	N,R;C(M)(R*4),M;A	M,M;A(M)(F*1),R;A	D,K;A	R,(F)(K*1);A	J,(F)(M*1);v	J;A(F)(G*1),M;I	M,J;AO	ad;X	a6;af:A	K,(F)(O*1);C	16(J),T;A(T)(F*1),T;A	T,(F)(c*1);X	a0;ag:W$-32,T;W$32,Y;ah:C	8(Y),G;A	G,G;P(G)(F*1),G;L	G,G;Z	aj;I	K,Y;Z	ai;C	24(Y),G;B(G)(F*1),G;C	24(K),H;B	G,(F)(H*1);C	16(Y),G;B(G)(F*1),G;C	16(K),H;B	G,(F)(H*1);C	8(Y),G;B(G)(F*1),G;C	8(K),H;B	G,(F)(H*1);A	Y,G;B(G)(F*1),G;A	K,H;B	G,(F)(H*1);ai:W$32,K;aj:I	T,$32;V	ag;A(M)(F*1),Y;A(R)(F*1),K;X	af

TEXT ·Fn1948(SB),$88-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	J,M;B	M,64a;C	12(J),R;A	R,60a;A(R)(F*1),K;C	8(J),O;A	O,56a;A(O)(F*1),T;A(M)(F*1),Y;I	T,K;Z	a0;y$5,T;C	20(J),c;A(c)(F*1),G;y$5,G;C	32(G),H;I	T,H;Z	af;u	G,T;C(G)(Y*1),K;C(G)(Y*1),Y;C	32(Y),Y;W$-32,T;X	ah;a0:
B	D,m+0(FP)
A	Y,J;A	K,G;A$32,N;A$1256,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn37972(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F
A	l0+8(FP),H
C	16(H),M;A(M)(F*1),N;A	N,R;y$2,R;L	R,R;Z	a1;B	F,72a;A	M,52a;A	N,48a;W$4,H;A(H)(F*1),J;A$255,G;A	R,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);B	72a,F
A	l0+8(FP),H
A	48a,N;A	52a,M;a1:A(M)(F*1),D;C	20(H),G;A	D,(F)(G*1);A	60a,D;A(D)(F*1),D;L	D,D;Z	a4;A	56a,G;A(G)(F*1),J;AK	N;B	64a,M;A(M)(F*1),M;I	J,D;V	a2;C	28(M),D;U	J,J;X	ae;a2:C	8(M),D;P(D)(F*1),D;L	D,D;V	a3;U	D,D;X	a8;a3:U	D,D;X	a7;a4:A	56a,D;A$0,(F)(D*1);X	a6;a5:
d
a6:
d
a7:C	4(H),J;A(J)(F*1),J;C	12(M),R;A	R,R;A(R)(F*1),R;j	N,R;C(J)(R*4),J;C	28(M),R;A	R,R;A	J,J;A(J)(F*1),K;A	K,(F)(R*1);A	D,(F)(J*1);v	D;A(G)(F*1),J;I	J,D;z	a6;C	40(M),R;A	R,R;P(R)(F*1),R;W$32,M;L	R,R;V	a7;a8:C	1(D),R;I	J,R;z	a9;C	32(M),K;X	ab;a9:A	D,(F)(G*1);X	a6;aa:W$32,K;ab:C	8(K),O;A	O,O;P(O)(F*1),O;L	O,O;Z	ac;C	8(K),O;B(O)(F*1),O;C	8(M),T;B	O,(F)(T*1);C	24(K),O;B(O)(F*1),O;C	24(M),T;B	O,(F)(T*1);C	16(K),O;B(O)(F*1),O;C	16(M),T;B	O,(F)(T*1);A	K,O;B(O)(F*1),O;A	M,T;B	O,(F)(T*1);C	4(H),O;A(O)(F*1),O;C	12(M),T;A(T)(F*1),T;j	N,T;C(O)(T*4),O;C	28(M),T;A	O,O;A(O)(F*1),Y;A	Y,(F)(T*1);A	D,(F)(O*1);A(G)(F*1),J;W$32,M;v	D;ac:v	R;I	J,R;AO	aa;X	a9;ad:W$32,D;ae:C	4(H),M;A(M)(F*1),M;C-16(D),R;A	R,R;A(R)(F*1),R;j	N,R;C(M)(R*4),M;A	M,M;A(M)(F*1),R;A	D,K;A	R,(F)(K*1);A	J,(F)(M*1);v	J;A(F)(G*1),M;I	M,J;AO	ad;X	a6;af:A	K,(F)(O*1);C	16(J),T;A(T)(F*1),T;A	T,(F)(c*1);X	a0;ag:W$-32,T;W$32,Y;ah:C	8(Y),G;A	G,G;P(G)(F*1),G;L	G,G;Z	aj;I	K,Y;Z	ai;C	24(Y),G;B(G)(F*1),G;C	24(K),H;B	G,(F)(H*1);C	16(Y),G;B(G)(F*1),G;C	16(K),H;B	G,(F)(H*1);C	8(Y),G;B(G)(F*1),G;C	8(K),H;B	G,(F)(H*1);A	Y,G;B(G)(F*1),G;A	K,H;B	G,(F)(H*1);ai:W$32,K;aj:I	T,$32;V	ag;A(M)(F*1),Y;A(R)(F*1),K;X	af

TEXT ·Fn1950(SB),$88-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	J,M;B	M,64a;C	12(J),R;A	R,60a;A(R)(F*1),K;C	8(J),O;A	O,56a;A(O)(F*1),T;A(M)(F*1),Y;I	T,K;Z	a0;y$5,T;C	20(J),c;A(c)(F*1),G;y$5,G;C	32(G),H;I	T,H;Z	af;u	G,T;C(G)(Y*1),K;C(G)(Y*1),Y;C	32(Y),Y;W$-32,T;X	ah;a0:
B	D,m+0(FP)
A	Y,J;A	K,G;A$32,N;A$1257,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn37972(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F
A	l0+8(FP),H
C	16(H),M;A(M)(F*1),N;A	N,R;y$2,R;L	R,R;Z	a1;B	F,72a;A	M,52a;A	N,48a;W$4,H;A(H)(F*1),J;A$255,G;A	R,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);B	72a,F
A	l0+8(FP),H
A	48a,N;A	52a,M;a1:A(M)(F*1),D;C	20(H),G;A	D,(F)(G*1);A	60a,D;A(D)(F*1),D;L	D,D;Z	a4;A	56a,G;A(G)(F*1),J;AK	N;B	64a,M;A(M)(F*1),M;I	J,D;V	a2;C	28(M),D;U	J,J;X	ae;a2:C	8(M),D;P(D)(F*1),D;L	D,D;V	a3;U	D,D;X	a8;a3:U	D,D;X	a7;a4:A	56a,D;A$0,(F)(D*1);X	a6;a5:
d
a6:
d
a7:C	4(H),J;A(J)(F*1),J;C	12(M),R;A	R,R;A(R)(F*1),R;j	N,R;C(J)(R*4),J;C	28(M),R;A	R,R;A	J,J;A(J)(F*1),K;A	K,(F)(R*1);A	D,(F)(J*1);v	D;A(G)(F*1),J;I	J,D;z	a6;C	40(M),R;A	R,R;P(R)(F*1),R;W$32,M;L	R,R;V	a7;a8:C	1(D),R;I	J,R;z	a9;C	32(M),K;X	ab;a9:A	D,(F)(G*1);X	a6;aa:W$32,K;ab:C	8(K),O;A	O,O;P(O)(F*1),O;L	O,O;Z	ac;C	8(K),O;B(O)(F*1),O;C	8(M),T;B	O,(F)(T*1);C	24(K),O;B(O)(F*1),O;C	24(M),T;B	O,(F)(T*1);C	16(K),O;B(O)(F*1),O;C	16(M),T;B	O,(F)(T*1);A	K,O;B(O)(F*1),O;A	M,T;B	O,(F)(T*1);C	4(H),O;A(O)(F*1),O;C	12(M),T;A(T)(F*1),T;j	N,T;C(O)(T*4),O;C	28(M),T;A	O,O;A(O)(F*1),Y;A	Y,(F)(T*1);A	D,(F)(O*1);A(G)(F*1),J;W$32,M;v	D;ac:v	R;I	J,R;AO	aa;X	a9;ad:W$32,D;ae:C	4(H),M;A(M)(F*1),M;C-16(D),R;A	R,R;A(R)(F*1),R;j	N,R;C(M)(R*4),M;A	M,M;A(M)(F*1),R;A	D,K;A	R,(F)(K*1);A	J,(F)(M*1);v	J;A(F)(G*1),M;I	M,J;AO	ad;X	a6;af:A	K,(F)(O*1);C	16(J),T;A(T)(F*1),T;A	T,(F)(c*1);X	a0;ag:W$-32,T;W$32,Y;ah:C	8(Y),G;A	G,G;P(G)(F*1),G;L	G,G;Z	aj;I	K,Y;Z	ai;C	24(Y),G;B(G)(F*1),G;C	24(K),H;B	G,(F)(H*1);C	16(Y),G;B(G)(F*1),G;C	16(K),H;B	G,(F)(H*1);C	8(Y),G;B(G)(F*1),G;C	8(K),H;B	G,(F)(H*1);A	Y,G;B(G)(F*1),G;A	K,H;B	G,(F)(H*1);ai:W$32,K;aj:I	T,$32;V	ag;A(M)(F*1),Y;A(R)(F*1),K;X	af

TEXT ·Fn1952(SB),$88-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	J,M;B	M,64a;C	12(J),R;A	R,60a;A(R)(F*1),K;C	8(J),O;A	O,56a;A(O)(F*1),T;A(M)(F*1),Y;I	T,K;Z	a0;y$5,T;C	20(J),c;A(c)(F*1),G;y$5,G;C	32(G),H;I	T,H;Z	af;u	G,T;C(G)(Y*1),K;C(G)(Y*1),Y;C	32(Y),Y;W$-32,T;X	ah;a0:
B	D,m+0(FP)
A	Y,J;A	K,G;A$32,N;A$1258,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn37972(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F
A	l0+8(FP),H
C	16(H),M;A(M)(F*1),N;A	N,R;y$2,R;L	R,R;Z	a1;B	F,72a;A	M,52a;A	N,48a;W$4,H;A(H)(F*1),J;A$255,G;A	R,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);B	72a,F
A	l0+8(FP),H
A	48a,N;A	52a,M;a1:A(M)(F*1),D;C	20(H),G;A	D,(F)(G*1);A	60a,D;A(D)(F*1),D;L	D,D;Z	a4;A	56a,G;A(G)(F*1),J;AK	N;B	64a,M;A(M)(F*1),M;I	J,D;V	a2;C	28(M),D;U	J,J;X	ae;a2:C	8(M),D;P(D)(F*1),D;L	D,D;V	a3;U	D,D;X	a8;a3:U	D,D;X	a7;a4:A	56a,D;A$0,(F)(D*1);X	a6;a5:
d
a6:
d
a7:C	4(H),J;A(J)(F*1),J;C	12(M),R;A	R,R;A(R)(F*1),R;j	N,R;C(J)(R*4),J;C	28(M),R;A	R,R;A	J,J;A(J)(F*1),K;A	K,(F)(R*1);A	D,(F)(J*1);v	D;A(G)(F*1),J;I	J,D;z	a6;C	40(M),R;A	R,R;P(R)(F*1),R;W$32,M;L	R,R;V	a7;a8:C	1(D),R;I	J,R;z	a9;C	32(M),K;X	ab;a9:A	D,(F)(G*1);X	a6;aa:W$32,K;ab:C	8(K),O;A	O,O;P(O)(F*1),O;L	O,O;Z	ac;C	8(K),O;B(O)(F*1),O;C	8(M),T;B	O,(F)(T*1);C	24(K),O;B(O)(F*1),O;C	24(M),T;B	O,(F)(T*1);C	16(K),O;B(O)(F*1),O;C	16(M),T;B	O,(F)(T*1);A	K,O;B(O)(F*1),O;A	M,T;B	O,(F)(T*1);C	4(H),O;A(O)(F*1),O;C	12(M),T;A(T)(F*1),T;j	N,T;C(O)(T*4),O;C	28(M),T;A	O,O;A(O)(F*1),Y;A	Y,(F)(T*1);A	D,(F)(O*1);A(G)(F*1),J;W$32,M;v	D;ac:v	R;I	J,R;AO	aa;X	a9;ad:W$32,D;ae:C	4(H),M;A(M)(F*1),M;C-16(D),R;A	R,R;A(R)(F*1),R;j	N,R;C(M)(R*4),M;A	M,M;A(M)(F*1),R;A	D,K;A	R,(F)(K*1);A	J,(F)(M*1);v	J;A(F)(G*1),M;I	M,J;AO	ad;X	a6;af:A	K,(F)(O*1);C	16(J),T;A(T)(F*1),T;A	T,(F)(c*1);X	a0;ag:W$-32,T;W$32,Y;ah:C	8(Y),G;A	G,G;P(G)(F*1),G;L	G,G;Z	aj;I	K,Y;Z	ai;C	24(Y),G;B(G)(F*1),G;C	24(K),H;B	G,(F)(H*1);C	16(Y),G;B(G)(F*1),G;C	16(K),H;B	G,(F)(H*1);C	8(Y),G;B(G)(F*1),G;C	8(K),H;B	G,(F)(H*1);A	Y,G;B(G)(F*1),G;A	K,H;B	G,(F)(H*1);ai:W$32,K;aj:I	T,$32;V	ag;A(M)(F*1),Y;A(R)(F*1),K;X	af

TEXT ·Fn19520(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-80(F),H;B	32(D),M;A	H,80(D);L	G,G;Z	a1;A	G,R;A(R)(M*1),K;L	K,K;AT	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,60a;A	H,68a;B	R,72a;C	8(G),O;A(O)(M*1),O;A	O,56a;U	G,G;U	N,N;X	a4;a0:A$1,G;X	a2;a1:U	G,G;a2:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a3:A	Y,G;A	T,N;a4:C(G)(O*1),T;A	T,T;n	M,T;AP(T),T;I	T,$127;V	a5;A$46,T;X	a6;a5:I	T,$31;AR	a6;I	T,$10;A$46,Y;A$10,c;AW	c,Y;I	T,$13;B	R,T;A$13,R;AW	R,Y;B	T,R;A	Y,T;a6:C(N)(F*1),Y;C-80(Y),Y;A	Y,Y;t	R12B,(M)(Y*1);C	1(N),T;I	N,$79;Al	a7;A	G,64a;A	H,G;A	T,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17210(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;AT	aa;B	32(F),M;B	72a,H;A(H)(M*1),K;B	F,D;A	64a,G;A	60a,F
A	l0+8(FP),J
A	68a,H;B	72a,R;A	56a,O;U	T,T;a7:C	1(G),Y;I	K,Y;AR	a3;L	T,T;AR	a8;A$1,G;X	a2;a8:A	H,G;A	T,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17210(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;AT	a9;B	F,D;A	60a,F;A$1,G;X	a2;a9:B	F,D;A	60a,F;X	a1;aa:B	F,D;A	60a,F;X	a1;ab:U	D,D
A D,r0+16(FP)
d

TEXT ·Fn19729(SB),$0-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;C	132(G),J;A(J)(F*1),D;AE$2,D;AF	a0;C	140(G),J;P(J)(F*1),J;L$17,J;Z	ae;a0:L	N,N;Z	a8;A	D,J;j$2,J;L	J,J;Z	a1;C	136(G),H;P(F)(H*1),H;AE$2,H;AF	a7;a1:AE$0,D;AH	a6;A	D,H;j$8256,D;I	D,$8256;V	a2;A$1,D;X	ac;a2:L	J,J;Z	a3;A$1,D;X	ac;a3:AE$3,H;AH	a4;U	D,D;X	ac;a4:W$144,G;A(F)(G*1),D;L$7,D;V	a5;U	D,D;X	ac;a5:l$2,D;j$1,D
A D,r0+24(FP)
d
a6:l$4,D;j$1,D
A D,r0+24(FP)
d
a7:U	D,D
A D,r0+24(FP)
d
a8:AE$3,D;AF	a9;C	144(G),J;P(F)(J*1),J;AE$6,J;AF	ad;a9:AE$1,D;AF	ab;W$136,G;P(F)(G*1),G;L$168,G;V	aa;U	D,D;X	ac;aa:AE$5,G;AH	ab;U	D,D;X	ac;ab:A$1,D;ac:
A D,r0+24(FP)
d
ad:U	D,D
A D,r0+24(FP)
d
ae:U	D,D
A D,r0+24(FP)
d

TEXT ·Fn19731(SB),$0-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;C	132(G),J;A(J)(F*1),J;AE$2,J;AF	a0;C	140(G),H;P(H)(F*1),H;AE$2,H;AF	aa;a0:L	N,N;Z	a6;AE$1,J;AF	a1;C	136(G),H;P(F)(H*1),H;AE$2,H;AF	aa;a1:AE$0,J;AH	a4;A	J,H;j$8256,J;I	J,$8256;A$4,J;A$3,N;AW	N,J;Z	a5;AE$1,H;AH	a5;AE$3,H;AH	a2;U	H,H;X	ab;a2:W$144,G;P(F)(G*1),G;AE$1,G;AH	a3;U	H,H;X	ab;a3:A$5,J;X	a5;a4:AE$4,J;AF	aa;A$1,J;a5:A	J,D
A D,r0+24(FP)
d
a6:AE$3,J;AH	a7;A$1,H;X	a9;a7:C	144(G),H;A(F)(H*1),H;AE$5,H;AF	a8;A$1,H;X	a9;a8:l$6,H;j$2,H;L	H,H;Z	aa;a9:AE$1,J;AF	ab;W$136,G;P(F)(G*1),G;AE$5,G;AH	ab;aa:U	H,H;ab:A	H,D
A D,r0+24(FP)
d

TEXT ·Fn20063(SB),$112-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
A	80(D),F;A	96(D),M;A	F,R;u	M,F;I	F,$65536;AJ	a0;S Hp10(SB);X	az;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
C-32(R),F;B	32(D),M;A	F,80(D);A$9237189,F;X	a2;a1:A	72a,H;v	H;A	64a,N;v	N;B	G,D;A	H,G;B	F,M;A	N,F;a2:A	G,72a;A	F,64a;A	G,G;B	G,96a;n	M,G;AP(G),J;B D,(f);A J,8a;S ·gcasmFwdFn18778(SB);E 16a,D;A	D,60a;A	64a,G;A	G,G
B	m+0(FP),D
n	32(D),G;AP(G),J;B D,(f);A J,8a;S ·gcasmFwdFn18778(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,H;I	D,H;V	a3;B	96a,N;P(N)(F*1),N;L	N,N;V	a1;A	H,D;X	a4;a3:A	D,J;A	H,D;A	J,H;a4:I	D,H;V	a5;U	D,D;X	ap;a5:
A	l1+12(FP),D
A$9283068,J;X	a7;a6:A	68a,N;v	N;A	56a,J;v	J;B	D,G;A	N,D;B	H,F;a7:A	D,68a;A	J,56a;A	D,H;B	H,96a;n	H,F;AP(F),J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn18778(SB);E 16a,D;A	D,52a;A	56a,G;A	G,G
B	m+0(FP),D
n	32(D),G;AP(G),J;B D,(f);A J,8a;S ·gcasmFwdFn18778(SB);E 16a,D;A	52a,G;I	D,G;V	a8
B	m+0(FP),D
B	32(D),H;B	96a,N;P(N)(H*1),N;L	N,N;V	a6;A	G,F;X	a9;a8:A	G,F;A	D,G
B	m+0(FP),D
a9:I	F,G;Z	aa;U	G,G;X	ae;aa:B	64(D),H
A	l2+16(FP),N
E	N,N;g	H,N;z	an;B	56(D),H;B	N,M;w$4,N;B(N)(H*1),R;B	8(N)(H*1),F;B	Ty5(SB),J;g	R,J;V	am;B	M,88a;B	N,80a;B(F),H;A$24389104,J
A	l3+20(FP),G
q$-24;S	H;q$24
B	m+0(FP),H
I	40(H),$0;V	af;L	D,D;V	ab;B	H,D;U	G,G;X	ae;ab:B	64(H),N;B	88a,M;g	N,M;z	al;B	56(H),N;B	80a,R;B(R)(N*1),D;B	8(R)(N*1),F;B	Ty5(SB),J;g	D,J;V	ak;B(F),N;B	H,D;A$24389304,J
A	l3+20(FP),G
q$-24;S	N;q$24
B	m+0(FP),H
I	40(H),$0;V	af;L	D,D;V	ac;B	H,D;U	G,G;X	ae;ac:B	64(H),N;B	88a,M;g	N,M;z	aj;B	56(H),N;B	80a,R;B(R)(N*1),D;B	8(R)(N*1),F;B	Ty5(SB),J;g	D,J;V	ai;B(F),N;B	H,D;A$24389504,J
A	l3+20(FP),G
q$-24;S	N;q$24
B	m+0(FP),H
I	40(H),$0;V	af;L	D,D;V	ad;B	H,D;U	G,G;X	ae;ad:B	64(H),N;B	88a,M;g	N,M;z	ah;B	56(H),N;B	80a,M;B(M)(N*1),D;B	8(M)(N*1),F;B	Ty5(SB),J;g	D,J;V	ag;B(F),N;B	H,D;A$24389704,J
A	l3+20(FP),G
q$-24;S	N;q$24
B	m+0(FP),H
I	40(H),$0;V	af;L	D,D;Aq	CL;P	CL,G;B	H,D;ae:W$32,80(D);A	G,D
A D,r0+24(FP)
d
af:U	D,D
A D,r0+24(FP)
d
ag:B	Ty2(SB),G;S	Tsig(SB);ah:S	Tbnd(SB);ai:B	Ty2(SB),G;S	Tsig(SB);aj:S	Tbnd(SB);ak:B	Ty2(SB),G;S	Tsig(SB);al:S	Tbnd(SB);am:B	R,D;B	Ty2(SB),G;S	Tsig(SB);an:S	Tbnd(SB);ao:C	660(N),D;B	H,G;ap:B	64(G),H
A	l2+16(FP),N
E	N,M;g	H,M;z	ay;B	56(G),H;B	M,R;w$4,M;B(M)(H*1),K;B	8(M)(H*1),F;B	Ty5(SB),J;g	K,J;V	ax;B	R,88a;B	M,80a;A	D,76a;B(F),H;C	24381856(D),J;B	G,D
A	l3+20(FP),G
q$-24;S	H;q$24
B	m+0(FP),H
I	40(H),$0;V	af;L	D,D;Z	as;B	64(H),N;B	88a,M;g	N,M;z	aw;B	56(H),N;B	80a,R;B(R)(N*1),D;B	8(R)(N*1),F;B	Ty5(SB),J;g	D,J;V	av;B(F),N;A	76a,J;W$24382076,J;B	H,D
A	l3+20(FP),G
q$-24;S	N;q$24
B	m+0(FP),H
I	40(H),$0;V	af;L	D,D;Z	ar;B	64(H),N;B	88a,M;g	N,M;z	au;B	56(H),N;B	80a,M;B(M)(N*1),D;B	8(M)(N*1),F;B	Ty5(SB),J;g	D,J;V	at;B(F),N;A	76a,J;W$24382296,J;B	H,D
A	l3+20(FP),G
q$-24;S	N;q$24
B	m+0(FP),H
I	40(H),$0;V	af;L	D,D;Z	aq;A	76a,N;I	N,$5280;V	ao;B	H,D;A$1,G;X	ae;aq:B	H,D;U	G,G;X	ae;ar:B	H,D;U	G,G;X	ae;as:B	H,D;U	G,G;X	ae;at:B	Ty2(SB),G;S	Tsig(SB);au:S	Tbnd(SB);av:B	Ty2(SB),G;S	Tsig(SB);aw:S	Tbnd(SB);ax:B	K,D;B	Ty2(SB),G;S	Tsig(SB);ay:S	Tbnd(SB);az:X	az

TEXT ·Fn20506(SB),$192-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;A	80(D),M;A	M,124a;C-16(M),R;A	R,80(D);C	108(J),R;A	R,156a;A(R)(F*1),K;C-4(M),O;A	O,152a;A	K,(F)(O*1);I	H,$1073741824;AH	a0;C	32(J),K;A	K,92a;X	a7;a0:L	H,H;Z	a1;A	H,84a;A	G,112a;A	N,108a;C	32(J),K;C-4(M),T;A	80(D),Y;A	Y,116a;C-16(Y),c;A	c,96a;A	c,80(D);A	T,T;B	T,176a;A(F)(T*1),M;C	39(J),R;P(F)(R*1),R;C-1(Y),O;t	R9B,(F)(O*1);C	38(J),O;P(F)(O*1),O;C-2(Y),T;t	R11B,(F)(T*1);C	37(J),T;P(F)(T*1),T;C-3(Y),D;t	R12B,(F)(D*1);C	36(J),D;A	D,148a;P(F)(D*1),D;C-4(Y),G;A	G,144a;t	AL,(F)(G*1);C	35(J),G;P(F)(G*1),G;C-5(Y),H;t	CL,(F)(H*1);C	34(J),H;P(F)(H*1),H;C-6(Y),N;t	SIB,(F)(N*1);C	33(J),N;P(F)(N*1),N;C-7(Y),J;t	DIB,(F)(J*1);A	K,K;B	K,168a;P(F)(K*1),J;C-8(Y),K;A	K,140a;t	BL,(F)(K*1);y$8,T;AC	D,T;y$16,O;AC	T,O;y$24,R;AC	O,R;C-12(Y),O;A	O,136a;A	R,(F)(O*1);y$8,N;AC	J,N;y$16,H;AC	N,H;y$24,G;AC	H,G;A	c,T;B	T,160a;A	G,(F)(T*1);j$7,M;A	84a,H;A	112a,D;A	108a,N;U	J,J;X	a3;a1:A(F)(O*1),G;A	G,(F)(R*1);A	M,80(D);A$1,D
A D,r0+24(FP)
d
a2:AK	H;v	N;v	D;A	140a,K;B	160a,T;a3:L	M,M;V	a4;A	J,132a;A	H,104a;A	D,48a;A	N,52a;A	M,80a
A	l0+8(FP),G
C	128(G),F;C	256(G),N;C	384(G),H
B	m+0(FP),D
A	c,J;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn20499(SB)
B	m+0(FP),D
B	32(D),F;A	136a,M;A(F)(M*1),R;A	144a,K;A	R,(F)(K*1);B	160a,O;A(F)(O*1),G;A	140a,T;A	G,(F)(T*1);A	132a,J;v	J;A	48a,D;A	104a,H;A	52a,N;A	80a,M;A	T,K;A	136a,O;B	160a,T;A	116a,Y;A	96a,c;a4:C(M)(Y*1),K;C-8(K),K;A	K,K;P(K)(F*1),K;A	N,T;P(F)(T*1),T;U	K,T;A	D,K;t	R12B,(F)(K*1);v	M;j$7,M;I	H,$1;V	a2;L	J,J;Z	a5;A	148a,J;A	R,(F)(J*1);B	168a,J;A	G,(F)(J*1);a5:B	176a,G;A	M,(F)(G*1)
B	m+0(FP),D
A	Y,80(D);A	124a,M;A	156a,R;A	152a,O;X	a1;a6:
A	l0+8(FP),J
A	92a,K;A	O,H;A	M,G;A	R,N;A	124a,M;A	156a,R;A	152a,O;a7:A	H,68a;A	G,76a;A	N,72a;C-4(M),T;A	80(D),Y;A	Y,120a;C-16(Y),c;A	c,100a;A	c,80(D);A	T,T;B	T,176a;A(F)(T*1),R;C	39(J),O;P(F)(O*1),O;C-1(Y),M;t	R11B,(F)(M*1);C	38(J),M;P(F)(M*1),M;C-2(Y),H;t	R8B,(F)(H*1);C	37(J),H;P(F)(H*1),H;C-3(Y),T;t	SIB,(F)(T*1);C	36(J),T;A	T,148a;P(F)(T*1),T;C-4(Y),D;A	D,144a;t	R12B,(F)(D*1);C	35(J),D;P(F)(D*1),D;C-5(Y),G;t	AL,(F)(G*1);C	34(J),G;P(F)(G*1),G;C-6(Y),N;t	CL,(F)(N*1);C	33(J),N;P(F)(N*1),N;C-7(Y),J;t	DIB,(F)(J*1);A	K,J;B	J,168a;P(F)(J*1),K;C-8(Y),J;A	J,140a;t	R10B,(F)(J*1);y$8,H;AC	T,H;y$16,M;AC	H,M;y$24,O;AC	M,O;C-12(Y),M;A	M,136a;A	O,(F)(M*1);y$8,N;AC	K,N;y$16,G;AC	N,G;y$24,D;AC	G,D;A	c,K;B	K,160a;A	D,(F)(K*1);j$7,R;A	72a,N;A	76a,G;A	G,H;A	N,T;U	G,G;A	G,56a;A$1073741824,H;A	H,128a;A	76a,G;A	G,H;X	a9;a8:C-1(K),J;v	N;v	G;B	160a,K;A	J,128a;A	140a,J;a9:L	R,R;V	aa;A	G,60a;A	N,64a;A	R,88a
A	l0+8(FP),G
C	128(G),F;C	256(G),N;C	384(G),H
B	m+0(FP),D
A	c,J;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn20499(SB)
B	m+0(FP),D
B	32(D),F;A	136a,M;A(F)(M*1),O;A	144a,R;A	O,(F)(R*1);B	160a,K;A(F)(K*1),T;A	140a,Y;A	T,(F)(Y*1);A	56a,c;v	c;A	60a,G;A	Y,J;A	76a,H;A	64a,N;A	88a,R;A	120a,Y;A	T,D;A	c,56a;A	72a,T;A	100a,c;aa:C(Y)(R*1),J;C-8(J),J;A	J,J;P(J)(F*1),J;A	N,K;P(F)(K*1),K;U	J,K;A	G,J;t	R10B,(F)(J*1);v	R;j$7,R;A	128a,K;I	K,$1;V	a8;A	56a,M;L	M,M;Z	ab;A	148a,M;A	O,(F)(M*1);B	168a,M;A	D,(F)(M*1);ab:B	176a,M;A	R,(F)(M*1)
B	m+0(FP),D
A	Y,80(D);C	1073741824(H),M;C	1073741824(T),R;A	68a,K;C-1073741824(K),O;I	K,$1073741824;Al	a6
A	l0+8(FP),J
A	O,H;A	M,G;A	R,N;A	124a,M;A	156a,R;A	152a,O;X	a0

TEXT ·Fn20508(SB),$136-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;A	80(D),T;C-16(T),Y;A	Y,80(D);C-2(T),Y;t$0,(F)(Y*1);C	80(J),c;AS(F)(c*1),M;AP(M),M;A	H,R;y$3,H;L	M,M;As	R,H;L	H,H;Z	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	T,96a;A	Y,116a;A	c,112a;A	H,100a;U	M,M;X	a2;a0:A	T,80(D);A$1,D
A D,r0+24(FP)
d
a1:
A	l0+8(FP),J
A	l2+16(FP),N
A	112a,c;A	T,M;A	96a,T;a2:A	M,104a;A	M,G;l$3,M;A	M,108a;C(M)(N*1),Y;A	Y,Y;P(F)(Y*1),Y;A	G,H;j$7,H;B	H,120a;B	H,G;y	G,Y;j$128,Y;C-1(T),G;t	R13B,(F)(G*1);P(F)(c*1),F;C-1(T),Y;C-2(T),G;C	128(J),M;C	256(J),R;C	384(J),K;C	32(J),O;l$1,F;j$1,F;A	F,48a;A	Y,J;A$1,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;A K,32a;A O,36a;A 48a,T;A T,40a;S ·gcasmFwdFn20505(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),T
A	108a,Y;W	T,Y;A	Y,Y;P(Y)(F*1),c;A	116a,T;P(T)(F*1),J;B	120a,G;A$-129,T;AU	G,T;j	c,T;j$128,J;l	G,J;AC	J,T;t	R12B,(F)(Y*1);A	104a,T;v	T;A	100a,Y;I	Y,T;V	a1;A	96a,T;X	a0

TEXT ·Fn20611(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
AZ	AL,(D);A$556,J;A$9119859,G;A$234,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18826(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;V	a0;U	F,F;X	aa;a0:A	D,60a;B	32(F),H;B	H,72a;A	D,J
A	l0+8(FP),G
A$556,N;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	60a,F;C	12(F),H;B	72a,M;A$0,(M)(H*1);C	4(F),R;B$0,(M)(R*1)
A	l0+8(FP),K
C	12(K),O;A(O)(M*1),T;L	T,T;Z	a2;C	16(T),Y;A(Y)(M*1),Y;L	Y,Y;V	a1;W$40,T;v(M)(T*1);a1:A(O)(M*1),O;X	a3;a2:U	O,O;a3:A	R,68a;A	O,56a;A	O,(M)(H*1);C	8(K),H;A(H)(M*1),T;L	T,T;Z	a5;A	H,64a
B	m+0(FP),D
B D,(f);S ·gcasmFwdFn17984(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a7;B	32(G),F;A	60a,H;C	8(H),M;A	D,(F)(M*1);L	D,D;Z	a6;A	64a,H;A(H)(F*1),F;A	D,J;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn17999(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;V	a4;B	F,G;X	a6;a4:B	32(F),H;A	60a,F;A	68a,R
A	l0+8(FP),K
A	56a,O;B	H,M;a5:C	4(K),H;A(H)(M*1),J;L	J,J;Z	aa
B	m+0(FP),D
A$9119859,G;A$254,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18840(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),H;A	68a,M;A	D,(H)(M*1);L	D,D;V	a9;B	F,G;a6:B	G,D;U	J,J;A$9119859,G;A$225,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	56a,J;B D,(f);A J,8a;S ·gcasmFwdFn17981(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	60a,F;W$8,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn17985(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	60a,J;A$556,G;A$9119859,N;A$228,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18831(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:U	D,D
A D,r0+16(FP)
d
a8:U	D,D
A D,r0+16(FP)
d
a9:A	60a,F;aa:A	F,D
A D,r0+16(FP)
d

TEXT ·Fn20662(SB),$112-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
A	80(D),F;A	F,56a;W$-144,F;A	F,76a;A	F,80(D);U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17987(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ae;I	D,$1;Z	a0;U	D,D;X	ad;a0:B	F,D
A	l0+8(FP),J
A	l3+20(FP),G
A$66,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17992(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ae;I	D,$1;Z	a1;U	D,D;X	ad;a1:B	F,D
A	l0+8(FP),J
A	76a,G;A$136,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17997(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ae;I	D,$1;Z	a2;U	D,D;X	ad;a2:B	32(F),H;U	D,D;U	G,G;X	a4;a3:B	32(F),H;U	D,D;A	80a,G;a4:A	56a,N;C(D)(N*1),M;C-144(M),M;A	M,M;B	64(F),R
A	l2+16(FP),K
E	K,O;P(H)(M*1),J;g	R,O;z	ai;B	56(F),H;B	O,M;w$4,O;B(O)(H*1),R;B	8(O)(H*1),H;B	Ty5(SB),T;g	R,T;V	ah;A	D,60a;B	M,96a;B	O,88a;A	J,84a;A	G,72a;B(H),N;A	J,M;j$15,M
A	l4+24(FP),R
C(R)(G*4),G;B	F,D;A	M,J;B	H,F;q$-32;S	N;q$32
B	m+0(FP),H
I	40(H),$0;V	ae;L	D,D;Z	a5;A	72a,N;I	N,$254;AR	aa;C	1(N),G;X	a6;a5:A	72a,G;a6:B	64(H),N;B	96a,M;g	N,M;z	ag;B	56(H),N;B	88a,M;B(M)(N*1),D;B	8(M)(N*1),F;B	Ty5(SB),J;g	D,J;V	af;A	G,64a;B(F),N;A	84a,J;l$4,J
A	l4+24(FP),M
C(M)(G*4),G;B	H,D;q$-32;S	N;q$32
B	m+0(FP),H
I	40(H),$0;V	ae;L	D,D;Z	a7;A	64a,M;I	M,$254;AR	ab;C	1(M),G;X	a8;a7:A	64a,G;a8:A	60a,M;I	M,$135;Z	a9;B	32(H),N;C	1(M),D;B	H,F;B	N,H;X	a4;a9:A	G,80a;B	H,D
A	l0+8(FP),J
A	76a,G;A$136,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17997(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ae;L	D,D;V	a3;X	ac;aa:B	H,F;A$1,D;X	ad;ab:B	H,F;A$1,D;X	ad;ac:U	D,D;ad:A	D,68a;B	F,D;A	76a,J;A$136,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn18832(SB)
B	m+0(FP),F
I	40(F),$0;V	ae;A	56a,G;A	G,80(F);A	68a,D
A D,r0+32(FP)
d
ae:U	D,D
A D,r0+32(FP)
d
af:B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);ah:B	R,D;B	T,J;B	Ty2(SB),G;S	Tsig(SB);ai:S	Tbnd(SB);Ad	D,D

TEXT ·Fn2067(SB),$80-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;L	G,G;Z	a5;C	8(G),H;P(H)(F*1),H;I	H,$10;V	a0;A	G,H;A(H)(F*1),G;W$8,G;a0:
A	N,l2+16(FP)
C-8(J),H;A	H,H;A(H)(F*1),J;I	N,$3;V	a2;A	J,56a;A	G,60a;A	J,H;A(H)(F*1),J;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn1945(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;L	D,D;V	a1;A$28089048,D;X	a4;a1:B	F,D;A	60a,G;A	56a,J;a2:U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn1977(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;L	D,D;V	a3;U	D,D;X	a4;a3:
A	l2+16(FP),G
L	G,G;Z	a4;I	G,$3;Z	a4;B	32(F),G;C	8(D),J;P(J)(G*1),G;I	G,$10;Z	a4;A	D,64a;A	J,68a;B	F,D;B D,(f);S ·gcasmFwdFn11437(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),G;A	D,F;B$111669149697,J;B	J,(G)(F*1);A	64a,F;A	F,J;B(G)(J*1),H;A	68a,N;A(N)(G*1),M;C	24(D),R;A$0,(G)(R*1);C	16(D),R;A	M,(G)(R*1);C	8(D),M;B	H,(G)(M*1);A$778,(G)(N*1);A	D,(G)(J*1);A	F,D;a4:
A D,r0+24(FP)
d
a5:B	·_consts+24(SB),H;A(H)(F*1),J;A$9029376,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn1920(SB)
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:U	D,D
A D,r0+24(FP)
d
a7:U	D,D
A D,r0+24(FP)
d

TEXT ·Fn20670(SB),$64-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	184(J),M;A(M)(F*1),R;L	R,R;Z	a0;A	M,52a;C	4(J),M;A(M)(F*1),M;C	28(M),K;A(K)(F*1),K;W$24,M;A(M)(F*1),F;y$10,K;y$11,F;C(K)(F*1),G;A	R,J;A$8835436,N;A$60,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18836(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;A	52a,H;B$0,(F)(H*1)
A	l0+8(FP),H
C	176(H),M;B$0,(F)(M*1);C	168(H),M;B$0,(F)(M*1);A	H,J;a0:C	160(J),H;A	H,52a;A(H)(F*1),J;A$8835436,G;A$53,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;A	52a,H;B$0,(F)(H*1)
A	l0+8(FP),J
W$112,J;A$32,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn18832(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),H
W$144,H;A	H,52a;A(H)(F*1),J;A$9118877,G;A$167,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;A	52a,M;A$0,(F)(M*1)
A	l0+8(FP),M
C	148(M),R;A(R)(F*1),J;L	J,J;Z	a1;A	R,52a;W$4,M;A(M)(F*1),M;W$48,M;A(M)(F*1),G;A$9118877,N;A$170,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18836(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),M
A	52a,R;a1:A$0,(F)(R*1);W$152,M;A(M)(F*1),J;L	J,J;Z	a2;A	M,52a;A$32,G;A$9118877,N;A$173,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18836(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),F;A	52a,M;a2:A$0,(F)(M*1)
d
a3:
d

TEXT ·Fn20687(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
AZ	AL,(D);A$360,J;A$9119672,G;A$92,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18826(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;V	a0;U	F,F;X	aa;a0:A	D,60a;B	32(F),H;B	H,72a;A	D,J
A	l0+8(FP),G
A$360,N;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	60a,F;C	12(F),H;B	72a,M;A$0,(M)(H*1);C	4(F),R;B$0,(M)(R*1)
A	l0+8(FP),K
C	12(K),O;A(O)(M*1),T;L	T,T;Z	a2;C	16(T),Y;A(Y)(M*1),Y;L	Y,Y;V	a1;W$40,T;v(M)(T*1);a1:A(O)(M*1),O;A	O,(M)(H*1);X	a3;a2:U	O,O;a3:A	R,68a;A	O,56a;C	8(K),H;A(H)(M*1),T;L	T,T;Z	a5;A	H,64a
B	m+0(FP),D
B D,(f);S ·gcasmFwdFn17984(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a7;B	32(G),F;A	60a,H;C	8(H),M;A	D,(F)(M*1);L	D,D;Z	a6;A	64a,H;A(H)(F*1),F;A	D,J;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn17999(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;V	a4;B	F,G;X	a6;a4:B	32(F),H;A	60a,F;A	68a,R
A	l0+8(FP),K
A	56a,O;B	H,M;a5:C	4(K),H;A(H)(M*1),J;L	J,J;Z	aa
B	m+0(FP),D
A$9119672,G;A$112,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18840(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),H;A	68a,M;A	D,(H)(M*1);L	D,D;V	a9;B	F,G;a6:B	G,D;U	J,J;A$9119672,G;A$83,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	56a,J;B D,(f);A J,8a;S ·gcasmFwdFn17981(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	60a,F;W$8,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn17985(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	60a,J;A$360,G;A$9119672,N;A$86,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18831(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:U	D,D
A D,r0+16(FP)
d
a8:U	D,D
A D,r0+16(FP)
d
a9:A	60a,F;aa:A	F,D
A D,r0+16(FP)
d

TEXT ·Fn20700(SB),$72-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
AZ	AL,(D);I	H,$20;AH	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	32(D),F;C	92(J),H;A	H,52a;A(H)(F*1),M;C(M)(J*1),R;C	28(R),R;A	R,R;t$-128,(F)(R*1);C	1(M),R;C	28(J),K;A	K,48a;I	R,$57;AH	a1;C-63(M),F;An	F;L	F,F;Z	a0;C(M)(J*1),J;C	29(J),J;U	G,G;A	F,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB)
B	m+0(FP),D
A	l0+8(FP),J
A	48a,K;a0:A	K,G;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn20698(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,H
A	l2+16(FP),N
A	48a,K;U	R,R;a1:C-56(R),M;An	M;L	M,M;Z	a2;B	F,56a;C(R)(J*1),J;C	28(J),J;U	G,G;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB)
B	m+0(FP),D
B	56a,F
A	l0+8(FP),J
A	48a,K;a2:C	20(J),H;B(F)(H*1),H;C	84(J),M;B	H,(F)(M*1);A	K,G;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn20698(SB)
B	m+0(FP),D
B	32(D),F;A	52a,H;A$0,(F)(H*1);A	48a,J;A$64,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn18832(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),G
A	l0+8(FP),F
A	F,J;A(J)(G*1),J
A	l1+12(FP),H
A	H,N;A	J,(G)(N*1);C	4(F),J;A(J)(G*1),J;C	4(H),N;A	J,(G)(N*1);C	8(F),J;A(J)(G*1),J;C	8(H),N;A	J,(G)(N*1);C	12(F),J;A(J)(G*1),J;C	12(H),N;A	J,(G)(N*1);W$16,F;A(F)(G*1),F;C	16(H),J;A	F,(G)(J*1)
A	l2+16(FP),F
A	F,F;A$20,(G)(F*1);A$1,D;X	a5;a3:U	D,D
A D,r0+24(FP)
d
a4:U	D,D;a5:
A D,r0+24(FP)
d

TEXT ·Fn20756(SB),$64-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;L	G,G;V	a0;L	N,N;V	a2;U	D,D
A D,r0+24(FP)
d
a0:
A	N,l2+16(FP)
L	N,N;Z	a1;A	N,H;A(F)(H*1),H;I	H,$224;AH	a4;a1:B	F,48a;A	G,H;B$3564091342038583379,M;B	M,(F)(H*1);C	212(J),H;A(H)(F*1),H;C	8(G),M;A	H,(F)(M*1);C	208(J),H;A(H)(F*1),H;C	12(G),M;A	H,(F)(M*1);A	J,H;B(F)(H*1),H;C	16(G),M;B	H,(F)(M*1);C	8(J),H;B(H)(F*1),H;C	24(G),M;B	H,(F)(M*1);C	16(J),H;B(F)(H*1),H;C	32(G),M;B	H,(F)(M*1);C	24(J),H;B(F)(H*1),H;C	40(G),M;B	H,(F)(M*1);C	32(J),H;B(F)(H*1),H;C	48(G),M;B	H,(F)(M*1);C	40(J),H;B(F)(H*1),H;C	56(G),M;B	H,(F)(M*1);C	48(J),H;B(F)(H*1),H;C	64(G),M;B	H,(F)(M*1);C	56(J),H;B(F)(H*1),H;C	72(G),M;B	H,(F)(M*1);C	64(J),H;B(F)(H*1),H;C	80(G),M;B	H,(F)(M*1);C	72(J),H;B(F)(H*1),H;C	88(G),M;B	H,(F)(M*1);C	96(G),F;C	80(J),G;A	F,J;A$128,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
A	l2+16(FP),F
L	F,F;Z	a3;A	F,N;B	48a,F;a2:A	N,G;A$224,(F)(G*1);a3:A$1,D
A D,r0+24(FP)
d
a4:U	D,D
A D,r0+24(FP)
d

TEXT ·Fn2115(SB),$112-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,72a;C-32(N),H;A	H,64a;A	H,80(D);C-8(N),H;A	H,84a;B$0,(F)(H*1);C	28(J),H;A(H)(F*1),J;C-16(N),H;C-8(N),M;A	M,(F)(H*1);W$-16,N;A$8805266,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;I	D,$-1;Z	a9;B	32(F),H;A	84a,M;B(M)(H*1),R;AY	R,R;AJ	a0;A	64a,N;A	N,M;A	R,(H)(M*1);B	·_consts+32(SB),M;A(M)(H*1),J;B	F,D;A$8758513,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn1920(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;X	a9;a0:
A	l0+8(FP),G
W$16,G;A	G,80a;A(G)(H*1),G;W$-8,G;A	G,G;A(G)(H*1),J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn1973(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;B	32(D),F;A	80a,H;A(H)(F*1),H;W$-8,H;A	H,H;A(F)(H*1),H;A	84a,N;B(N)(F*1),N;A(H)(F*1),H;I	N,$8;AH	a1;AK	N;A	N,M;l$1,N;AC	M,N;A	N,M;l$2,N;AC	M,N;A	N,M;l$4,N;AC	M,N;A	N,M;l$8,N;AC	M,N;A	N,M;l$16,N;AC	M,N;v	N;X	a2;a1:A$8,N;a2:C	16(H),M;A(M)(F*1),R;I	R,N;AH	a3;B	D,F;X	a9;a3:A	H,68a;A	M,84a;A	N,60a;A	H,H;B	H,88a;A(H)(F*1),J;A	N,G;y$5,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),H;B	88a,N;A	D,(H)(N*1);A	68a,N;W$4,N;A	N,80a;A(N)(H*1),J;A	60a,G;A	G,H;y$2,H;A	H,76a;B	F,D;A	H,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),H;A	84a,M;A	60a,R;A	R,(H)(M*1);A	80a,K;A	D,(H)(K*1);A	76a,N;L	N,N;Z	a4;B	H,96a;A	D,J;A$255,G;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB)
B	m+0(FP),F
B	96a,H;A	84a,M;A	60a,R;A	80a,K;a4:A(M)(H*1),D;A	68a,G;C	20(G),J;A	D,(H)(J*1);C	12(G),D;A(D)(H*1),D;L	D,D;Z	a7;W$8,G;A(G)(H*1),J;C-1(R),N;B	88a,M;A(M)(H*1),M;I	J,D;V	a5;C	28(M),D;U	J,J;X	ah;a5:C	8(M),D;P(D)(H*1),D;L	D,D;V	a6;U	D,D;X	ab;a6:U	D,D;X	aa;a7:C	8(G),D;A$0,(H)(D*1);X	a9;a8:
d
a9:A	72a,D;A	D,80(F)
d
aa:A(K)(H*1),J;C	12(M),R;A	R,R;A(R)(H*1),R;j	N,R;C(J)(R*4),J;A	J,J;A(J)(H*1),R;C	28(M),O;A	O,O;A	R,(H)(O*1);A	D,(H)(J*1);v	D;A(G)(H*1),J;I	J,D;z	a9;C	40(M),R;A	R,R;P(R)(H*1),R;W$32,M;L	R,R;V	aa;ab:C	1(D),R;I	J,R;z	ac;C	32(M),O;X	ae;ac:A	D,(H)(G*1);X	a9;ad:W$32,O;ae:C	8(O),T;A	T,T;P(T)(H*1),T;L	T,T;Z	af;C	8(O),T;B(T)(H*1),T;C	8(M),Y;B	T,(H)(Y*1);C	24(O),T;B(T)(H*1),T;C	24(M),Y;B	T,(H)(Y*1);C	16(O),T;B(T)(H*1),T;C	16(M),Y;B	T,(H)(Y*1);A	O,T;B(T)(H*1),T;A	M,Y;B	T,(H)(Y*1);A(K)(H*1),T;C	12(M),Y;A(Y)(H*1),Y;j	N,Y;C(T)(Y*4),T;A	T,T;A(T)(H*1),Y;C	28(M),c;A	Y,(H)(c*1);A	D,(H)(T*1);A(G)(H*1),J;W$32,M;v	D;af:v	R;I	J,R;AO	ad;X	ac;ag:W$32,D;ah:A(K)(H*1),M;C-16(D),R;A	R,R;A(R)(H*1),R;j	N,R;C(M)(R*4),M;A	M,M;A(M)(H*1),R;A	D,O;A	R,(H)(O*1);A	J,(H)(M*1);v	J;A(G)(H*1),M;I	M,J;AO	ag;X	a9

TEXT ·Fn21322(SB),$112-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	80(D),H;A	H,72a;C-32(H),M;A	M,80(D);C	32(J),R;A(R)(F*1),K;L	K,K;V	a0;A	M,68a;B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$9123640,J;A$413,G;A$8413107,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),M
A	M,M;A(M)(F*1),M;A(M)(F*1),M;A	68a,H;A	H,R;A	M,(F)(R*1);A$57,J;A$220,G;A$8954404,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;X	a3;a0:
A	G,l1+12(FP)
A	R,76a;A	J,H;B	H,96a;A(H)(F*1),H;W$12,H;A(H)(F*1),J;A	J,56a;A$9123640,G;A$421,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18826(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),J
A	l1+12(FP),H
A	H,H;A	D,(J)(H*1);L	D,D;Z	a4;B	H,88a;A	76a,N;A(N)(J*1),N;L	N,N;Z	a2;B	96a,M;A(M)(J*1),R;C	12(R),K;A(K)(J*1),K;A	56a,O;I	K,O;V	a1
A	l0+8(FP),K
W$24,K;C	40(R),T;A(T)(J*1),T;A(K)(J*1),K;L	T,T;AT	a8;A	D,64a;A	D,G;X	aa;a1:U	D,D;X	a6;a2:B	96a,M;A	56a,O;U	D,D;X	a6;a3:U	D,D
A D,r0+24(FP)
d
a4:U	D,D;a5:A	72a,G;A	G,80(F)
A D,r0+24(FP)
d
a6:L	D,D;Z	a7;A	O,D;X	a5;a7:B	F,D;B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$9123640,J;A$424,G;A$8413107,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;B	96a,M;A(M)(F*1),M;A(M)(F*1),M;A	72a,H;C-16(H),R;A	M,(F)(R*1);W$-16,H;A$59,J;A$786691,G;A$8416601,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;B	88a,H;A(H)(F*1),J;A$9123640,G;A$427,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;X	a4;a8:C	24(R),G;A(G)(J*1),G;C(D)(G*1),N;C	24(K),R;B(R)(J*1),R;C(D)(G*1),T;C	24(T),T;A	T,T;B	R,(J)(T*1);C	16(K),R;B(R)(J*1),R;C(D)(G*1),T;C	16(T),T;A	T,T;B	R,(J)(T*1);C	8(K),R;B(R)(J*1),R;C(D)(G*1),G;C	8(G),G;A	G,G;B	R,(J)(G*1);A	K,G;B(G)(J*1),G;A	N,N;B	G,(J)(N*1);A$1,D;X	a6;a9:W$512,N;AK	T;C	384(Y),D;A	64a,G
B	m+0(FP),F
B	88a,H;B	96a,M;aa:A	D,Y;U	c,c;U	D,D;A	D,60a;U	D,D;B	D,80a;A	Y,D;X	ac;ab:C	2(H),G;B	88a,H;B	96a,M;A	G,60a;B	c,80a;A	64a,G;A	F,c
B	m+0(FP),F
ac:A	60a,H;C(N)(H*1),M;A	M,M;k(J)(M*1),M;I	c,$51;AR	ad;A	c,F;B	F,G;w	G,M;C	12(c),F;B	80a,c;BG	M,c;X	af;ad:A	D,F;A	c,O;B	O,G;B	M,O;w	G,M;A	K,G;B	80a,K;BG	M,K;B	K,(J)(F*1);C	8(D),F;I	c,$52;V	ae;A	G,K;A	56a,O;A	F,D;U	F,F;U	c,c;X	af;ae:C-64(c),M;An	M;A	M,M;A	G,D;B	M,G;Am	G,O;C-52(c),M;A	D,K;A	F,D;A	M,F;B	O,c;A	56a,O;af:I	H,$510;AH	ab;I	T,$1;AR	a9;A	64a,D
B	m+0(FP),F
B	88a,H;B	96a,M;X	a8

TEXT ·Fn21752(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),N;A	H,80(D);L	J,J;Z	a0;L	G,G;Z	a2;A	G,M;A(M)(N*1),N;L	N,N;Z	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,60a;A	H,76a;U	M,M;X	a4;a0:U	G,G;a1:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a2:A$1,G;X	a1;a3:A	R,N;A	M,G;A	D,M;B	F,D;a4:A	N,68a;A	G,72a;A	M,64a;A$8414207,J;A	N,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn37990(SB);E 16a,D;L	D,D;Z	a5;A	64a,D;X	a6;a5:A	64a,F;L	F,F;V	aa;A	72a,D;a6:
B	m+0(FP),F
B	32(F),H;A	72a,M;W$20,M;A	M,R;A(R)(H*1),R;L	R,R;V	a3;L	D,D;V	a7;B	F,D;A	60a,F;X	a2;a7:C	4(D),M;A(H)(M*1),M;I	M,$5;Z	a8;B	F,D;A	60a,F;U	G,G;X	a1;a8:C	8(D),M;A(M)(H*1),G;C	12(D),M;A(M)(H*1),N;B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;A N,16a;S ·Fn18140(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;V	a9;B	F,D;A	60a,F;U	G,G;X	a1;a9:B	F,D;A	60a,F;X	a2;aa:
B	m+0(FP),D
B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;A$9109830,J;A$353,G;A$8675992,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;B	32(D),F;A	76a,H;A	H,M;A	68a,R;A	R,(F)(M*1);A$57,J;A$252,G;A$9040380,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	ac;ab:U	D,D
A D,r0+16(FP)
d
ac:B	F,D;A	60a,F;U	G,G;X	a1

TEXT ·Fn2176(SB),$96-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,76a;C-16(N),H;A	H,80(D);C-4(N),M;A	M,84a;A$0,(F)(M*1);C	28(J),M;A(M)(F*1),J;A	H,M;C-4(N),R;A	R,(F)(M*1);A$8391991,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a1;I	D,$-1;Z	a2;B	32(F),G
A	l0+8(FP),H
W$16,H;A	H,80a;A(H)(G*1),H;W$-8,H;A	H,H;A(H)(G*1),J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn1973(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),F;A	84a,H;A(F)(H*1),H;A(H)(F*1),H;C	20(H),M;A(M)(F*1),M;L	M,M;Z	a0;C	8(H),R;A	80a,K;A(K)(F*1),K;W$-8,K;A	K,K;W$16,H;A(R)(F*1),R;A	R,72a;A(K)(F*1),J;A	J,68a;A(F)(H*1),H;X	a4;a0:B	D,F;X	a2;a1:
d
a2:A	76a,D;A	D,80(F)
d
a3:A	R,K;y$2,K;j$16,K;u	K,H;W$32,H;AK	M;a4:C	8(H),K;A	K,K;P(F)(K*1),K;L	K,K;Z	ak;A	H,K;A(K)(F*1),K;C	8(K),O;P(O)(F*1),O;AE$2,O;AF	a8;C	20(K),T;A(F)(T*1),T;AY	T,T;z	a6;C	16(K),T;A(F)(T*1),T;C	8(T),Y;P(Y)(F*1),Y;L	Y,Y;Z	a5;AE$2,O;X	ab;a5:AE$2,O;X	a7;a6:AE$2,O;a7:A$0,G;X	ad;a8:C	16(K),T;A(F)(T*1),T;C	12(K),Y;A(F)(Y*1),Y;C(T)(Y*4),Y;A	Y,Y;A(Y)(F*1),Y;I	Y,$-1;V	a9;AE$2,O;A$0,T;X	ab;a9:C(Y)(T*1),c;C	16(c),c;A	c,c;B(c)(F*1),c;C(Y)(T*1),G;AY	c,c;V	aa;C(Y)(T*1),c;C	24(c),c;A	c,c;A(c)(F*1),c;L	c,c;Z	ac;aa:C(Y)(T*1),Y;C	12(Y),Y;A	Y,Y;A(Y)(F*1),Y;I	Y,$-1;V	a9;AE$2,O;A$0,T;ab:A	T,G;X	ad;ac:AE$2,O;ad:AF	af;C	20(K),O;A(F)(O*1),O;g	O,$1;z	ae;W$16,K;A(F)(K*1),K;C	24(K),O;P(O)(F*1),O;L	O,O;Z	ae;W$16,K;X	ai;ae:U	Y,Y;X	aj;af:C	16(K),O;A(F)(O*1),O;W$12,K;A(F)(K*1),K;AC$1,K;C(O)(K*4),K;A	K,K;A(K)(F*1),K;I	K,$-1;V	ag;U	K,K;X	ai;ag:C(K)(O*1),T;C	16(T),T;A	T,T;B(T)(F*1),T;C(K)(O*1),Y;g	T,$1;V	ah;C(K)(O*1),T;C	24(T),T;A	T,T;A(T)(F*1),T;L	T,T;Z	aj;ah:C(K)(O*1),K;C	12(K),K;A	K,K;A(K)(F*1),K;I	K,$-1;V	ag;U	K,K;ai:A	K,Y;aj:L	G,G;Z	ak;L	Y,Y;Z	ak;A	H,64a;A	M,60a;A	Y,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn1976(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),F;A	68a,J;A	64a,H;A	60a,M;A	72a,R;ak:I	M,$1;V	a3;B	D,F;X	a2

TEXT ·Fn22093(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
A	J,G;n	32(D),G;A(G),J;B D,(f);A J,8a;S ·gcasmFwdFn22094(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;L	D,D;V	a0;U	J,J;X	a6;a0:A	D,52a;B	32(G),F;C	4(D),H;A	H,60a;A(H)(F*1),J
A	l0+8(FP),H
W$4,H;A(H)(F*1),F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn18000(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),H;L	D,D;Z	a7
A	l0+8(FP),G
C	12(G),M;A(M)(H*1),J;L	J,J;V	a1;U	M,M;X	a2;a1:A	M,56a;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn17989(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	a3;A	56a,M;A(M)(F*1),M
A	l0+8(FP),G
B	F,H
B	m+0(FP),F
a2:A	52a,J;C	8(J),R;C	8(G),K;C	12(J),O;A	M,(H)(O*1);A	K,M;A(H)(M*1),M;A	R,R;A	M,(H)(R*1);A$1,D;X	a4;a3:
A	l0+8(FP),G
A	52a,J;U	D,D;B	F,H
B	m+0(FP),F
a4:L	D,D;Z	a7;C	16(G),M;A(H)(M*1),M;C	16(J),R;A	M,(H)(R*1);C	20(G),M;A(H)(M*1),N;C	20(J),M;A	N,(H)(M*1);C	24(G),M;A(H)(M*1),M;C	24(J),R;A	M,(H)(R*1);C	28(G),R;A(H)(R*1),R;C	28(J),K;A	R,(H)(K*1);L	N,N;Z	a5;A	M,48a;W$32,J;W$32,G;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
A	l0+8(FP),G
B	m+0(FP),F
A	52a,J;A	48a,M;a5:L	M,M;Z	a6;W$704,J;W$704,G;B	F,D;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	52a,J;a6:A	J,D
A D,r0+16(FP)
d
a7:A	60a,G;A(H)(G*1),J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn17985(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A	52a,J;W$8,J;B D,(f);A J,8a;S ·gcasmFwdFn20067(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;B	32(D),F;A	52a,J;C	20(J),H;A(H)(F*1),G;W$32,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn18832(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;B	32(D),F;A	52a,J;C	24(J),H;A(H)(F*1),G;W$704,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn18832(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A	52a,J;A$9119955,G;A$155,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a9;a8:U	D,D
A D,r0+16(FP)
d
a9:U	D,D
A D,r0+16(FP)
d

TEXT ·Fn22400(SB),$80-20
Q
B m+0(FP),D
E l0+8(FP),J
AZ	AL,(D);A$16,J;A$9129874,G;A$212,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;Z	a9;A	D,60a;B	32(F),H;C	12(D),M;A	M,68a;A$0,(H)(M*1);C	4(D),R;B$0,(H)(R*1)
A	l0+8(FP),K
A	K,O;A(O)(H*1),O;A	D,T;A	O,(H)(T*1);C	4(K),O;A(O)(H*1),J;L	J,J;V	a0;U	G,G;X	a1;a0:A	R,64a;B	F,D;A$9129874,G;A$221,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18840(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),H;A	64a,M;A	D,(H)(M*1);L	D,D;Z	a5;A	68a,M
A	l0+8(FP),K
A	D,G;A	60a,D;a1:C	8(K),N;A(H)(N*1),R;L	R,R;Z	a2;W$4,R;v(H)(R*1);A(H)(N*1),N;X	a3;a2:U	N,N;a3:C	8(D),R;A	N,(H)(R*1);C	12(K),N;A(H)(N*1),J;L	J,J;Z	aa;A	G,56a;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn18460(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;B	32(G),F;A	68a,H;A	D,(F)(H*1);L	D,D;V	a4;A	56a,D;X	a6;a4:A	60a,D;X	aa;a5:B	F,G;U	D,D;a6:A	D,J;A$198,N;B	G,D;A$9129874,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	68a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn18459(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	60a,F;W$8,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn21866(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	60a,J;A$9129874,G;A$201,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:U	D,D
A D,r0+16(FP)
d
a8:U	D,D
A D,r0+16(FP)
d
a9:U	D,D;aa:
A D,r0+16(FP)
d

TEXT ·Fn22436(SB),$80-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
AZ	AL,(D);L	J,J;V	a0;U	D,D;X	a6;a0:
B	D,m+0(FP)
B	32(D),F;C	16(J),K;P(F)(K*1),O;AE$5,O;AF	a7;C	12(J),T;A(F)(T*1),T;I	T,$16384;V	a5;L	G,G;Z	a4;C	24(J),T;A(F)(T*1),T;L	T,T;V	a1;U	D,D;X	a6;a1:AE$3,O;AH	a2;B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$9129927,J;A$847,G;A$8895945,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$57,J;A$240,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;U	D,D
A D,r0+32(FP)
d
a2:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
j$223,O;t	R11B,(F)(K*1);A	T,J;A	M,G;A	R,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17992(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;V	a3;U	D,D;X	a6;a3:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),N
A	l3+20(FP),H
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn22437(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8
A D,r0+32(FP)
d
a4:U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn22437(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8
A D,r0+32(FP)
d
a5:B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn22438(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a8;a6:
A D,r0+32(FP)
d
a7:B D,(f);S ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$9129927,J;A$903,G;A$8750520,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$57,J;A$239,G;U	N,N;A	N,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a9;a8:U	D,D
A D,r0+32(FP)
d
a9:U	D,D
A D,r0+32(FP)
d

TEXT ·Fn22610(SB),$0-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),D;C	3(J),F;P(D)(F*1),F;A	G,H;t	DL,(D)(H*1);C	2(J),F;k(F)(D*1),F;C	1(G),H;t	DL,(D)(H*1);A	J,F;A(D)(F*1),H;l$8,H;C	2(G),N;t	SIB,(D)(N*1);A(D)(F*1),F;C	3(G),H;t	DL,(D)(H*1);C	7(J),F;P(D)(F*1),F;C	4(G),H;t	DL,(D)(H*1);C	6(J),F;k(D)(F*1),F;C	5(G),H;t	DL,(D)(H*1);C	6(G),F;C	4(J),H;A(D)(H*1),N;l$8,N;t	DIB,(D)(F*1);A(D)(H*1),F;C	7(G),H;t	DL,(D)(H*1);C	11(J),F;P(D)(F*1),F;C	8(G),H;t	DL,(D)(H*1);C	10(J),F;k(D)(F*1),F;C	9(G),H;t	DL,(D)(H*1);C	10(G),F;C	8(J),H;A(D)(H*1),N;l$8,N;t	DIB,(D)(F*1);A(D)(H*1),F;C	11(G),H;t	DL,(D)(H*1);C	15(J),F;P(D)(F*1),F;C	12(G),H;t	DL,(D)(H*1);C	14(J),F;k(D)(F*1),F;C	13(G),H;t	DL,(D)(H*1);C	14(G),F;C	12(J),H;A(D)(H*1),N;l$8,N;t	DIB,(D)(F*1);A(D)(H*1),F;C	15(G),H;t	DL,(D)(H*1);C	19(J),F;P(D)(F*1),F;C	16(G),H;t	DL,(D)(H*1);C	18(J),F;k(D)(F*1),F;C	17(G),H;t	DL,(D)(H*1);C	18(G),F;W$16,J;A(D)(J*1),H;l$8,H;t	SIB,(D)(F*1);A(D)(J*1),F;W$19,G;t	DL,(D)(G*1)
d

TEXT ·Fn22669(SB),$88-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
A	80(D),K;A	96(D),O;A	K,T;u	O,K;I	K,$65536;Al	a1
B	D,m+0(FP)
B	32(D),K;C-32(T),O;A	O,80(D);C	256(J),O;A(K)(O*1),O;C	128(J),T;L	O,O;V	a0;I	H,$1073741824;AH	a6
A	J,l0+8(FP)
A	T,76a;X	a9;a0:B	64(D),R;E	O,K;g	R,K;z	a5;B	56(D),R;w$4,K;B(R)(K*1),O;B	8(R)(K*1),F;B	Ty9(SB),R;g	O,R;V	a4;B(F),R;C	32(J),M;A	N,J;A	H,N;A	T,H;q$-32;S	R;q$32
B	m+0(FP),R
I	40(R),$0;Z	a3;U	D,D
A D,r0+24(FP)
d
a1:S Hp10(SB);a2:Ad	D,D;X	a2;a3:W$32,80(R);A$1,D
A D,r0+24(FP)
d
a4:B	O,D;B	R,J;B	Ty2(SB),G;S	Tsig(SB);a5:S	Tbnd(SB);a6:L	H,H;Z	a7;C	80(J),F;P(K)(F*1),R;C	32(J),M;l$1,R;j$1,R;A	N,J;A	H,N;A	T,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn20501(SB)
B	m+0(FP),D
a7:B	D,R;X	a3;a8:
A	l0+8(FP),J
A	76a,T;A	K,G;A	O,N;A	Y,H;B	F,K;a9:A	N,68a;A	G,72a;A	H,64a;C	80(J),F;P(K)(F*1),R;C	32(J),M;l$1,R;j$1,R;A	N,J;A$1073741824,N;A	T,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn20501(SB)
B	m+0(FP),D
B	32(D),F;A	72a,K;W$1073741824,K;A	68a,O;W$1073741824,O;A	64a,T;C-1073741824(T),Y;I	T,$1073741824;Al	a8
A	l0+8(FP),J
A	76a,T;A	Y,H;A	K,G;A	O,N;B	F,K;X	a6

TEXT ·Fn2280(SB),$0-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;L	H,H;Z	a0;A	N,D;A	G,M;X	a2;a0:A	G,D;a1:A	G,G;t$0,(F)(G*1)
A D,r0+24(FP)
d
a2:A	N,R;P(F)(R*1),K;L	K,K;Z	a8;C-32(K),O;P	R11B,O;I	O,$95;AH	a3;C	40(J),O;A(F)(O*1),O;AE$8,O;AH	a3;C	508(M),K;I	G,K;AF	a5;A	G,K;t$92,(F)(K*1);P(F)(R*1),K;l$6,K;AC$48,K;C	1(G),O;t	R10B,(F)(O*1);P(F)(R*1),K;l$3,K;j$7,K;AC$48,K;C	2(G),O;t	R10B,(F)(O*1);P(F)(R*1),R;j$7,R;AC$48,R;C	3(G),K;t	R9B,(F)(K*1);W$4,G;X	a4;a3:A	G,R;t	R10B,(F)(R*1);v	G;a4:C	511(M),R;I	G,R;AF	a7;v	N;C(H)(D*1),R;I	N,R;AH	a2;X	a6;a5:A	M,D;X	a1;a6:A	M,D;X	a1;a7:A	M,D;X	a1;a8:A	M,D;X	a1

TEXT ·Fn22966(SB),$80-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	17(J),H;P(H)(F*1),M;I	M,$6;Z	a9;I	M,$2;AH	a8
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,68a;C	232(J),R;A(R)(F*1),R;L	R,R;V	a3;A	M,64a;I	M,$2;Z	a0;C	68(J),R;A(F)(R*1),R;A(R)(F*1),F;L	F,F;V	a2;a0:U	G,G;A	G,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn22959(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),G;A	64a,F;I	F,$2;V	a1
A	l0+8(FP),F
X	a6;a1:
A	l0+8(FP),F
C	15(F),J;P(J)(G*1),J;L	J,J;V	a6;C	220(F),D;A$15573,(G)(D*1);A	68a,D;t$6,(G)(D*1);C	44(F),D;A$4,(G)(D*1)
d
a2:U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn23172(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),G
A	l0+8(FP),F
X	a6;a3:A$2,G;A$-1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn23191(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;A	D,60a;B	32(F),H
A	l0+8(FP),J
C	20(J),M;P(M)(H*1),G;B	F,D;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn22959(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
d
a5:B	32(F),G;A	60a,F;L	F,F;s	F,D
A	l0+8(FP),F
a6:P	AL,J;I	J,$10;Z	a7;I	J,$13;V	a8;a7:A	68a,J;t$6,(G)(J*1);C	44(F),J;A	D,(G)(J*1);W$220,F;L	D,D;A$15574,D;A$15573,J;s	J,D;A	D,(G)(F*1);a8:
d
a9:
d

TEXT ·Fn23126(SB),$64-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B l3+24(FP),H
A	80(D),M;A	96(D),R;A	M,K;u	R,M;I	M,$65536;AJ	a0;S Hp10(SB);X	ah;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
C-32(K),M;B	32(D),R;A	M,80(D);X	a2;a1:A	D,O;A	40a,T;C(D)(T*1),G;u	D,K;B	48a,T;AS(T)(O*1),H;B	M,D
A	l0+8(FP),J
A	K,N;a2:B	H,48a;A	N,44a;A	G,40a;C	12(J),M;A(M)(R*1),M;A	M,36a;X	a4;a3:B	M,D;A	40a,G
A	l0+8(FP),J
B	48a,H;A	44a,N;A	36a,M;a4:n	·_consts+1048(SB),R;E(R),R;B	64(D),K;g	K,R;z	ag;B	56(D),K;w$4,R;B(K)(R*1),O;B	8(K)(R*1),F;B	Ty10(SB),R;g	O,R;V	af;B(F),R;A	N,K;j$131071,K;A	M,J;A	K,N;S	R
B	m+0(FP),M
I	40(M),$0;V	ae;B	32(M),R;B	·_consts+16(SB),K;A(K)(R*1),K;L	D,D;AJ	a5;I	K,$27;Z	a3;L	D,D;a5:Al	a9;A	44a,K;I	D,K;AJ	a6;L	D,D;V	a1;I	D,K;X	a7;a6:I	D,K;a7:AJ	a8
A	l0+8(FP),G
X	aa;a8:U	D,D;X	ad;a9:
A	l0+8(FP),G
C	20(G),F;A	K,(R)(F*1);A	44a,F;I	D,F;AJ	ac;I	K,$51;V	ab;aa:W$20,G;A$0,(R)(G*1);A$13,D;X	ad;ab:A$778,D;X	ad;ac:U	D,D;ad:W$32,80(M)
A D,r0+32(FP)
d
ae:U	D,D
A D,r0+32(FP)
d
af:B	O,D;B	R,J;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);ah:X	ah

TEXT ·Fn23423(SB),$0-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),D;C	4(J),G;A(G)(D*1),F;L$67110912,F;V	a0;C	8(J),H;A(H)(D*1),H;U	N,N;X	a2;a0:
d
a1:v	N;a2:C(N)(H*1),M;A	M,M;P(M)(D*1),M;B	·_consts+1056(SB),R;W	N,R;P(R)(D*1),R;I	R,M;V	a3;L	M,M;V	a1;X	a4;a3:B	·_consts+1064(SB),K;W	K,M;P(M)(D*1),M;W	K,R;P(R)(D*1),R;I	R,M;Z	a1;X	a5;a4:A$268435456,H;X	aa;a5:U	N,N;X	a7;a6:v	N;a7:C(N)(H*1),M;A	M,M;P(M)(D*1),M;B	·_consts+1072(SB),R;W	N,R;P(R)(D*1),R;I	R,M;V	a8;L	M,M;V	a6;X	a9;a8:W	K,M;P(M)(D*1),M;W	K,R;P(R)(D*1),R;I	R,M;Z	a6;X	a0;a9:A$536870912,H;aa:A	J,J;t$-85,(D)(J*1);AC	F,H;A	H,(D)(G*1);X	a0

TEXT ·Fn23456(SB),$72-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
AZ	AL,(D);L	G,G;Z	a6;L	N,N;Z	a5
B	D,m+0(FP)
B	32(D),F;C	4(N),M;A(M)(F*1),M;C	4(G),R;AC(F)(R*1),M;j$536870923,M;I	M,$536870912;V	a0;C	220(J),M;P(F)(M*1),M;I	M,$1;z	a1;a0:A	N,H;A	G,N;A$44,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn23421(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a7;X	a2;a1:
A	J,l0+8(FP)
A	N,l2+16(FP)
A	J,H;A(H)(F*1),F;A	F,60a;A	G,N;A$15642,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn23516(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a2
A	l0+8(FP),J
A$15642,G
A	l2+16(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn23516(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a2;A	60a,J;A$52,G;B D,(f);A J,8a;B G,16a;S ·gcasmFwdFn22872(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:U	D,D
A D,r0+24(FP)
d
a3:L	D,D;V	a4;U	D,D
A D,r0+24(FP)
d
a4:B	32(F),G;C	32(D),F;B$0,(G)(F*1);C	24(D),F;C	48(D),J;C	40(D),H;C	16(D),N;C	8(D),M;C	34(D),R;A	D,K;B$0,(G)(K*1);B$0,(G)(F*1);A$0,(G)(J*1);B$0,(G)(H*1);B$0,(G)(N*1);B$0,(G)(M*1);Ac$-1,(G)(R*1);t$-100,(G)(K*1);A$1,(G)(F*1);C	4(D),F;A$545261568,(G)(F*1)
A D,r0+24(FP)
d
a5:A	G,D
A D,r0+24(FP)
d
a6:A	N,D;a7:
A D,r0+24(FP)
d

TEXT ·Fn23484(SB),$88-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	48(J),R;A(R)(F*1),H;v	H;A	H,(F)(R*1);C	8(J),R;A(R)(F*1),R;L	R,R;V	a1;A	H,72a;C	120(J),G;A(G)(F*1),G;L	G,G;V	a0;A	J,G;A(G)(F*1),G;W$80,G;P(G)(F*1),G;AE$3,G;AH	a0;C	27(J),G;k(F)(G*1),N;AC$128,N;Ac	N,(F)(G*1);a0:B D,(f);A J,8a;S ·gcasmFwdFn23043(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;L	D,D;Z	a6;B	32(G),F;A	72a,H;A	D,R;B	G,D;a1:C	108(R),K;A(K)(F*1),O;C	112(R),T;A(T)(F*1),T;I	T,O;AT	a2;C	1(O),D;A	D,(F)(K*1);C	104(R),D;C(O)(O*4),G;y$2,G;W(F)(D*1),G;C	16(G),D;A$0,(F)(D*1);C	12(G),D;A$-1,(F)(D*1);C	8(G),D;A	H,(F)(D*1);A	G,D;B$4,(F)(D*1);X	a5;a2:A	R,76a;A	R,J;A$4,G;U	N,N;A$-1,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn23055(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:B	32(F),F;A	76a,R;a5:C	156(R),D;AC$1,(F)(D*1);A	R,D;A(F)(D*1),D;W$16,D;A(F)(D*1),D;W$4,D;A(D)(F*1),D;W$9,D;P(D)(F*1),D;L	D,D;Z	a6;C	160(R),D;AC$1,(F)(D*1);a6:
d

TEXT ·Fn23585(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;C	108(J),R;A(R)(F*1),K;C	112(J),O;A(O)(F*1),T;I	T,K;AT	a0;C	1(K),T;A	T,(F)(R*1);C	104(J),T;C(K)(K*4),K;y$2,K;W(F)(T*1),K;C	1(K),T;B$0,(F)(T*1);A	K,T;t$85,(F)(T*1);C	9(K),T;B$0,(F)(T*1);W$16,K;A$0,(F)(K*1);X	a1;a0:
A	G,l1+12(FP)
A	R,76a;A	O,72a;A$85,G;U	N,N;A	N,H;A	H,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn23055(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	76a,R;A	72a,O;a1:A(F)(R*1),K;A(F)(O*1),O;I	O,K;AT	a2;C	1(K),H;A	H,(F)(R*1);C	104(J),H;C(K)(K*4),M;y$2,M;W(F)(H*1),M;C	16(M),H;A$0,(F)(H*1);C	8(M),H;B$1,(F)(H*1);C	4(M),H;A	G,(F)(H*1);A	M,H;A$86,(F)(H*1);X	a3;a2:A	G,N;A$1,H;U	M,M;A$86,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn23055(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),J
a3:A$1,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn23607(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F
A	l0+8(FP),M
A	M,R;A(R)(F*1),R;W$87,R;P(F)(R*1),R;L	R,R;V	a4;W$116,M;A(M)(F*1),J
A	l2+16(FP),G
B$-1,N;U	H,H;B D,(f);A J,8a;A G,12a;B N,16a;A H,24a;S ·gcasmFwdFn22992(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a5;a4:
d
a5:
d

TEXT ·Fn23612(SB),$64-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;A(H)(F*1),H;C	20(H),N;A(N)(F*1),M;L	M,M;AT	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,44a;A	N,52a;U	R,R;X	a1;a0:
d
a1:C	16(H),K;A	R,O;y$4,R;W(F)(K*1),R;C	4(R),K;A(F)(K*1),K;L	K,K;Z	ab;L	G,G;Z	a6;A	R,R;A(F)(R*1),R;A	G,K;X	a3;a2:v	R;v	G;a3:A	G,T;P(T)(F*1),T;A	R,Y;P(Y)(F*1),Y;I	Y,T;V	a4;L	T,T;V	a2;X	a5;a4:B	·_consts+1064(SB),c;W	c,T;P(T)(F*1),T;W	c,Y;P(Y)(F*1),Y;I	Y,T;Z	a2;X	aa;a5:A	K,G;a6:C	120(J),R;A(R)(F*1),R;L	R,R;V	a7;A	J,R;a7:C	92(R),K;A(K)(F*1),T;E	O,Y;A	G,c;B	Y,G;A$1,N;y	G,N;AE	G,T;AF	a8;A	c,G;A	52a,N;X	ab;a8:E	T,T;E	N,N;BG	N,T;A	T,(F)(K*1);I	O,$1;Z	a9;A	c,G;A	52a,N;X	ab;a9:A	O,48a;A	R,J;B D,(f);A J,8a;S ·gcasmFwdFn22931(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	ac;B	32(D),F;A	52a,H;A(H)(F*1),M
A	l1+12(FP),G
A	l0+8(FP),J
A	44a,H;A	52a,N;A	48a,O;X	ab;aa:A	K,G;ab:C	1(O),R;I	M,R;AR	a1;X	a0;ac:
d

TEXT ·Fn2366(SB),$112-36
Q
B m+0(FP),D
E l0+8(FP),J
B l1+16(FP),G
E l2+24(FP),N
E l3+28(FP),H
A	80(D),G;A	G,80a;C-48(G),F;B	32(D),K;A	F,80(D);L	N,N;Z	a4;A	F,88a;C-36(G),M;A	N,J;U	G,G;A$2,N;A	G,H;A	G,R;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn11607(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	ab;B	32(F),T;L	D,D;Z	a3;A	80a,H;C-36(H),Y;A(Y)(T*1),c;C	6(c),D;P(D)(T*1),D;AE$2,D;AF	a1;A	Y,92a;B	F,D;B D,(f);S ·gcasmFwdFn11446(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	ab;A	D,84a;B	32(G),F;B	F,96a;A	92a,H;A(H)(F*1),F;A	D,J;A$156,N;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	84a,F;C	8(F),H;B	96a,M;A(H)(M*1),H;C	4(H),R;P(R)(M*1),R;AE$6,R;AF	a0
B	m+0(FP),F
A	80a,H;A	84a,c;B	M,T;X	a1;a0:A	H,Y;v(M)(Y*1)
B	m+0(FP),F
A	80a,H;A	84a,c;B	M,T;a1:C-24(H),Y;A(Y)(T*1),G;C-28(H),Y;A(Y)(T*1),N;W$-16,H;B	F,D;A	c,J;A$1,M
A	l0+8(FP),R
U	K,K;A	K,O;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;A K,32a;A O,36a;S ·gcasmFwdFn12023(SB)
B	m+0(FP),D
I	40(D),$0;V	ab
A	l0+8(FP),J
B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;V	ab;B	32(G),F;A	80a,J;C-8(J),H;P(H)(F*1),N;L	N,N;V	a2
A	l0+8(FP),M
A$1,H;X	ad;a2:C-16(J),N;B(F)(N*1),N
A	l0+8(FP),M
A	M,R;B	N,(F)(R*1);A(H)(F*1),H;X	ad;a3:B	F,D;A	80a,G;A	88a,F
A	l0+8(FP),J
B	T,K;a4:B	·_consts+40(SB),H;A(H)(K*1),H;L	H,H;V	a5;U	H,H;X	aa;a5:C	12(H),N;A(N)(K*1),N;A	N,M;P(M)(K*1),M;I	M,$1;Z	a7;A	H,H;A(H)(K*1),H;C	24(H),R;P(R)(K*1),R;j$252,R;I	R,$204;V	a6;B	·_consts+48(SB),R;A(R)(K*1),R;W$16,H;A(H)(K*1),H;C(R)(H*4),H;A	H,H;A(H)(K*1),N;A	N,H;P(H)(K*1),M;a6:I	M,$1;V	a8;a7:C	8(N),H;A(H)(K*1),H;W$20,H;X	aa;a8:I	M,$2;V	a9;C	8(N),H;A(H)(K*1),H;C	20(H),N;L	H,H;A$8749315,H;s	N,H;X	aa;a9:U	H,H;aa:A	F,N;A	H,(K)(N*1);A$8812320,J;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13878(SB)
B	m+0(FP),D
I	40(D),$0;V	ab
A	l0+8(FP),J
B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Z	ac;ab:U	D,D
A D,r0+32(FP)
d
ac:B	32(G),F;A	80a,J
A	l0+8(FP),M
A$1,H;ad:C	8(M),N;A	H,(F)(N*1);A	J,80(G);U	D,D
A D,r0+32(FP)
d

TEXT ·Fn23796(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	N,H;A(H)(F*1),H;C	16(H),M;k(M)(F*1),M;B$-6148914691236517206,R;BTQ	M,R;AH	a1
B	D,m+0(FP)
I	G,$2;Al	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
C	4(J),H;A(H)(F*1),H;W$8,H;A(F)(H*1),H;C	12(J),M;A(M)(F*1),M;W$104,M;C	16(J),K;A(K)(F*1),K;C(K)(K*4),K;y$2,K;W(F)(M*1),K;C-4(K),M;A	M,M;A(M)(F*1),M;A	M,60a;C	4(N),K;L	H,H;A$0,H;A$-1,O;s	O,H;A	H,64a;A$1,O;U	T,T;X	a4;a0:A	H,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn23002(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;a1:
d
a2:
d
a3:A	72a,Y;W$4,Y;A	K,G
A	l0+8(FP),J
A	l2+16(FP),N
B	R,F;A	Y,K;A	M,O;A	D,T
B	m+0(FP),D
A	60a,M;B$-6148914691236517206,R;a4:A	K,Y;A(Y)(F*1),Y;C	16(Y),c;k(F)(c*1),c;BTQ	c,R;AH	a1;A	K,72a;A	O,68a;A	T,76a;C(N)(T*4),H;A	H,H;A(H)(F*1),J;A	Y,G;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn23249(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;A	64a,H;U	H,D;L	D,D;AJ	a5;A	76a,D;X	a6;a5:A	68a,D;a6:A	68a,M;v	M;B	32(F),R
A	l1+12(FP),K
I	K,M;V	a3
A	l2+16(FP),N
C(N)(D*4),N;A	N,N;A(N)(R*1),H;B	F,D
A	l0+8(FP),J
X	a0

TEXT ·Fn24333(SB),$56-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),R;A	80(D),H;C-16(H),K;A	K,80(D);C-4(H),K;A$-1,(R)(K*1);C	16(J),O;A(O)(R*1),T;L	T,T;Z	a0;C	192(T),Y;A(Y)(R*1),Y;L	Y,Y;Z	a3;U	F,F;X	a6;a0:A	G,G;A$9844351,(R)(G*1);L	N,N;Z	a1;A$-1,G;X	a2;a1:A	H,80(D)
d
a2:A	N,F;A	G,(R)(F*1);X	a1;a3:C	12(T),F;A(F)(R*1),F;C	4(F),J;A(R)(J*1),J;A	G,G;A	J,(R)(G*1);C	20(F),G;k(R)(G*1),G;A	G,(R)(K*1);a4:L	N,N;Z	a1;A(R)(K*1),G;X	a2;a5:A	Y,F;A	c,Y;a6:C	17(Y),c;P(R)(c*1),c;AE$0,c;AH	a9;A	Y,c;A(c)(R*1),c;W$4,c;A(R)(c*1),c;j$9,c;I	c,$9;V	a7;A	Y,F;X	a8;a7:A	F,M;A	Y,F;A	M,Y;a8:C	4(F),c;A(c)(R*1),c;L	c,c;V	a5;X	aa;a9:A	F,Y;aa:L	Y,Y;Z	a3;A	Y,T;A(T)(R*1),T;W$52,T;n	T,R;E(R),R;B	64(D),T;g	T,R;z	ae;B	56(D),T;w$4,R;B(T)(R*1),c;B	8(T)(R*1),F;B	Ty0(SB),R;g	c,R;V	ad
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,36a;A	K,44a;A	O,40a;B(F),R;W$-4,H;A$11,N;A	G,M;A	J,G;A	Y,J;S	R
B	m+0(FP),R
I	40(R),$0;V	ac;B	32(R),G;L	D,D;V	ab;B	R,D;A	36a,H
A	l2+16(FP),N
A	44a,K;B	G,R;X	a4;ab:A	40a,F;A(F)(G*1),T;B	R,D;A	36a,H
A	l2+16(FP),N
A	44a,K;B	G,R
A	l1+12(FP),G
X	a3;ac:
d
ad:B	c,D;B	R,J;B	Ty2(SB),G;S	Tsig(SB);ae:S	Tbnd(SB);Ad	D,D

TEXT ·Fn24385(SB),$80-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),M;A	F,R;u	M,F;I	F,$65536;Al	a2
B	D,m+0(FP)
A	G,l1+12(FP)
B	32(D),F;C-32(R),M;A	M,80(D);C	8(J),M;A(M)(F*1),M;A	M,56a;L	G,G;Z	a1;C	1075(G),R;P(F)(R*1),R;AE$6,R;AF	a1;C	2064(G),R;A(R)(F*1),R;L	R,R;Z	a0;W$4,R;A(R)(F*1),R;L	R,R;AT	a1;a0:A	J,R;A(R)(F*1),R;W$8,R;A(R)(F*1),R;L	R,R;AT	a1;A$8406178,N;U	H,H;A	J,F;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn24491(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F
A	l1+12(FP),G
A	56a,M;a1:L	M,M;Z	a5;C	88(M),H;A(F)(H*1),N;L	N,N;Z	a6;A	H,60a;C	36(M),R;U	J,J;X	aa;a2:S Hp10(SB);a3:Ad	D,D;X	a3;a4:
d
a5:W$32,80(D)
d
a6:C	4(M),J;B D,(f);A J,8a;S ·gcasmFwdFn24796(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;n	·_consts+1080(SB),H;E(H),H;B	64(D),N;g	N,H;z	a8;B	56(D),N;w$4,H;B(N)(H*1),M;B	8(N)(H*1),F;B	Ty4(SB),J;g	M,J;V	a7;B(F),G;A	56a,J;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a4;B	G,D;X	a5;a7:B	M,D;B	Ty2(SB),G;S	Tsig(SB);a8:S	Tbnd(SB);a9:W$28,R;A	K,J;aa:A	R,K;A(F)(K*1),O;L	O,O;Z	ab;A	R,52a;B	K,64a;A	J,48a;A	R,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn24299(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;B	64a,H;A$0,(F)(H*1);A	60a,H;A(H)(F*1),N
A	l1+12(FP),G
A	48a,J;A	56a,M;A	52a,R;ab:C	1(J),K;I	N,K;AO	a9;X	a6

TEXT ·Fn24437(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	G,G;A	J,H;A(H)(F*1),H;A	H,56a;C	40(H),N;A(N)(F*1),J;A(G)(F*1),G;A	G,60a;L	J,J;V	a0;U	J,J;X	a1;a0:B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,G;A	56a,H;A	D,J
B	m+0(FP),D
a1:C	40(G),N;A(F)(N*1),N;L	N,N;V	a2;U	N,N;X	a3;a2:A	J,52a;A	N,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,G;A	52a,J;A	56a,H;A	D,N
B	m+0(FP),D
a3:I	N,J;Z	a4;Az	CL;P	CL,G;X	af;a4:C	44(H),N;A(F)(N*1),J;L	J,J;V	a5;U	J,J;X	a6;a5:B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,G;A	56a,H;A	D,J
B	m+0(FP),D
a6:C	44(G),N;A(F)(N*1),N;L	N,N;V	a7;U	N,N;X	a8;a7:A	J,48a;A	N,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,G;A	48a,J;A	56a,H;A	D,N
B	m+0(FP),D
a8:I	N,J;Z	a9;Az	CL;P	CL,G;X	af;a9:C	32(H),N;A(F)(N*1),J;L	J,J;V	aa;U	J,J;X	ab;aa:B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,G;A	56a,H;A	D,J
B	m+0(FP),D
ab:C	32(G),N;A(F)(N*1),N;L	N,N;V	ac;U	D,D;X	ad;ac:A	J,44a;A	N,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,G;A	44a,J;A	56a,H;ad:I	D,J;Z	ae;Az	CL;P	CL,G;X	af;ae:C	56(G),J;A(F)(J*1),J;W$56,H;A(F)(H*1),F;I	F,J;BQ	DL;P	DL,G;af:L	G,G;A$-1,D;A$1,G;s	G,D
A D,r0+16(FP)
d

TEXT ·Fn24530(SB),$72-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;B	F,56a;W$1360,J;U	G,G;A$104,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB)
A	l0+8(FP),F
C	2340(F),H;B	56a,M;A$0,(M)(H*1);C	2332(F),H;B$0,(M)(H*1);C	2288(F),H;B$-1,(M)(H*1);C	2296(F),H;B$0,(M)(H*1);C	2304(F),H;B$0,(M)(H*1);C	2348(F),H;B$0,(M)(H*1);C	2356(F),H;B$0,(M)(H*1);C	2364(F),H;A$0,(M)(H*1);C	1564(F),H;P(H)(M*1),R;j$223,R;t	R9B,(M)(H*1);C	2369(F),H;P(H)(M*1),R;j$254,R;t	R9B,(M)(H*1);C	2312(F),R;B	·_consts+1080(SB),K;n	M,K;E(K),K
B	m+0(FP),D
B	64(D),O;A(R)(M*1),J;g	O,K;z	a5;B	56(D),N;w$4,K;B(K)(N*1),M;B	8(K)(N*1),N;B	Ty4(SB),K;g	M,K;V	a4;A	H,52a;A	R,48a;B(N),G;B	N,F;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a0;B	32(D),H;A	48a,N;A$0,(H)(N*1)
A	l0+8(FP),N
C	2316(N),M;B	·_consts+1080(SB),R;n	H,R;E(R),R;B	64(D),K;A(M)(H*1),J;g	K,R;z	a3;B	56(D),H;w$4,R;B(R)(H*1),K;B	8(R)(H*1),F;B	Ty4(SB),H;g	K,H;V	a2;A	M,48a;B(F),G;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a0;B	32(D),F;B	F,56a
A	l0+8(FP),J
W$2176,J;U	G,G;A$98,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	48a,F;B	56a,H;B$0,(H)(F*1)
A	l0+8(FP),J
C	2344(J),F;A$0,(H)(F*1);C	2324(J),F;B$0,(H)(F*1);A	52a,F;P(F)(H*1),M;j$253,M;t	R8B,(H)(F*1)
B	m+0(FP),D
B D,(f);A J,8a;S ·gcasmFwdFn25308(SB)
B	m+0(FP),F
I	40(F),$0;Z	a1;a0:
d
a1:
d
a2:B	K,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a3:S	Tbnd(SB);a4:B	M,D;B	K,J;B	Ty2(SB),G;S	Tsig(SB);a5:S	Tbnd(SB);Ad	D,D

TEXT ·Fn24534(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),H;A	96(D),M;A	H,R;u	M,H;I	H,$65536;AJ	a0;S Hp10(SB);X	aj;a0:B	32(D),H;C-32(R),M;A	M,80(D);A	J,M;A(M)(H*1),M;L	M,M;Z	a8;C	16(J),R;C	4(J),K;n	H,K;E(K),K;B	64(D),O;A(R)(H*1),H;g	O,K;z	ai;B	56(D),R;w$4,K;B(K)(R*1),O;B	8(K)(R*1),F;B	Ty7(SB),R;g	O,R;V	ah
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	M,32a;B(F),M;A	G,J;A	N,G;A	H,N;S	M
B	m+0(FP),H
I	40(H),$0;V	a6;B	32(H),M;A	32a,R;C(R)(D*4),R;X	a2;a1:B	M,H;B	R,M;A	36a,R;a2:A	R,R;A(M)(R*1),J;L	J,J;Z	a7;C	12(J),K
A	l0+8(FP),O
C	8(O),T;n	M,T;E(T),T;B	64(H),Y;A(M)(K*1),G;g	Y,T;z	ag;B	56(H),M;w$4,T;B(T)(M*1),D;B	8(T)(M*1),F;B	Ty11(SB),M;g	D,M;V	af;B	R,48a;A	J,36a;A	K,44a;W$16,J;A	J,28a;B(F),M;B	H,D
A	l1+12(FP),N
A	l2+16(FP),H
S	M
B	m+0(FP),M
I	40(M),$0;V	a6;B	32(M),R;L	D,D;Z	a1;A	36a,J;A	J,H;A(H)(R*1),H;B	48a,K;A	H,(R)(K*1)
A	l0+8(FP),H
C	20(H),K;AK(R)(K*1);C	4(J),K;A(K)(R*1),N;L	N,N;Z	a5;A	K,40a;C	8(J),O;A(O)(R*1),O;L	O,O;Z	a3;B	64(M),H;E	O,O;A	44a,T;A(T)(R*1),G;g	H,O;z	ae;B	56(M),H;w$4,O;B(O)(H*1),D;B	8(O)(H*1),F;B	Ty3(SB),H;g	D,H;V	ad;B(F),H;B	M,D;A	28a,J;S	H
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H;X	a4;a3:W$12,H;n	R,H;E(H),H;B	64(M),R;g	R,H;z	ac;B	56(M),R;w$4,H;B(H)(R*1),D;B	8(H)(R*1),F;B	Ty4(SB),H;g	D,H;V	ab;B(F),G;B	M,D;A	N,J;S	G
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H;a4:A	40a,N;A$0,(H)(N*1);A	36a,J;B	D,M;B	H,R;a5:n	·_consts+1080(SB),R;E(R),H;B	64(M),N;g	N,H;z	aa;B	56(M),N;w$4,H;B(H)(N*1),D;B	8(H)(N*1),F;B	Ty4(SB),H;g	D,H;V	a9;B(F),G;B	M,D;S	G
B	m+0(FP),G
I	40(G),$0;V	a6;B	G,D;X	a8;a6:
d
a7:B	H,D;a8:W$32,80(D)
d
a9:B	H,J;B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);ab:B	H,J;B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);ad:B	H,J;B	Ty2(SB),G;S	Tsig(SB);ae:S	Tbnd(SB);af:B	M,J;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);ah:B	O,D;B	R,J;B	Ty2(SB),G;S	Tsig(SB);ai:S	Tbnd(SB);aj:Ad	D,D;X	aj

TEXT ·Fn24681(SB),$56-12
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),N;A	H,M;u	N,H;B	32(D),N;I	H,$65536;AJ	a0;S Hp10(SB);X	ab;a0:C-32(M),H;A	H,80(D);L	J,J;Z	a2;A	J,H;A(H)(N*1),M;L	M,M;Z	a1;C	28(M),R;A$0,(N)(R*1);C	20(M),R;B$0,(N)(R*1);C	100(M),R;A$0,(N)(R*1);C	92(M),R;B$0,(N)(R*1);C	64(M),R;B$0,(N)(R*1);C	36(M),R;A$0,(N)(R*1);C	16(M),R;A$0,(N)(R*1);C	8(M),R;A$0,(N)(R*1);C	360(M),R;A$1,(N)(R*1);C	72(M),R;A$0,(N)(R*1);A$0,(N)(H*1);C	12(M),H;j$-5,(N)(H*1);C	32(M),H;A	M,(N)(H*1);a1:
B	D,m+0(FP)
C	4(J),H;A(H)(N*1),M;L	M,M;Z	a3
A	J,l0+8(FP)
A	H,44a;X	a8;a2:W$32,80(D)
d
a3:n	·_consts+1080(SB),N;E(N),H;B	64(D),N;g	N,H;z	a6;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),H;g	M,H;V	a5;B(F),G;q$-16;S	G;q$16
B	m+0(FP),G
I	40(G),$0;V	a4;B	G,D;X	a2;a4:
d
a5:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a6:S	Tbnd(SB);a7:B	H,N;A	44a,H;a8:A	M,40a;C	4(M),G;A(G)(N*1),G;A	G,(N)(H*1);A	M,J;B D,(f);A J,8a;S ·gcasmFwdFn24679(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;n	·_consts+1080(SB),H;E(H),H;B	64(D),N;g	N,H;z	aa;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),J;g	M,J;V	a9;B(F),G;A	40a,J;q$-16;S	G;q$16
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;A	44a,N;A(N)(H*1),M;L	M,M;V	a7
A	l0+8(FP),J
B	H,N;X	a3;a9:B	M,D;B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);ab:X	ab

TEXT ·Fn24702(SB),$56-12
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),N;A	H,M;u	N,H;B	32(D),N;I	H,$65536;AJ	a0;S Hp10(SB);X	ab;a0:C-32(M),H;A	H,80(D);L	J,J;Z	a2;A	J,H;A(H)(N*1),M;L	M,M;Z	a1;C	20(M),R;B$0,(N)(R*1);C	28(M),R;A$0,(N)(R*1);C	100(M),R;A$0,(N)(R*1);C	92(M),R;B$0,(N)(R*1);C	64(M),R;B$0,(N)(R*1);C	36(M),R;A$0,(N)(R*1);C	16(M),R;A$0,(N)(R*1);C	360(M),R;A$1,(N)(R*1);C	8(M),R;A$0,(N)(R*1);C	72(M),R;A$0,(N)(R*1);A$0,(N)(H*1);C	12(M),H;j$-5,(N)(H*1);C	32(M),H;A	M,(N)(H*1);a1:
B	D,m+0(FP)
C	4(J),H;A(H)(N*1),M;L	M,M;Z	a3
A	J,l0+8(FP)
A	H,44a;X	a8;a2:W$32,80(D)
d
a3:n	·_consts+1080(SB),N;E(N),H;B	64(D),N;g	N,H;z	a6;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),H;g	M,H;V	a5;B(F),G;q$-16;S	G;q$16
B	m+0(FP),G
I	40(G),$0;V	a4;B	G,D;X	a2;a4:
d
a5:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a6:S	Tbnd(SB);a7:B	H,N;A	44a,H;a8:A	M,40a;C	4(M),G;A(G)(N*1),G;A	G,(N)(H*1);A	M,J;B D,(f);A J,8a;S ·gcasmFwdFn24679(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;n	·_consts+1080(SB),H;E(H),H;B	64(D),N;g	N,H;z	aa;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),J;g	M,J;V	a9;B(F),G;A	40a,J;q$-16;S	G;q$16
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;A	44a,N;A(N)(H*1),M;L	M,M;V	a7
A	l0+8(FP),J
B	H,N;X	a3;a9:B	M,D;B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);ab:X	ab

TEXT ·Fn24709(SB),$88-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;C-16(F),H;B	32(D),M;A	H,80(D);L	N,N;Z	a1;L	J,J;V	a0;A$24601328,J;X	a2;a0:C	1072(J),R;P(R)(M*1),R;AE$3,R;AH	a1;A$24601328,J;X	a2;a1:A$24601308,J;a2:
B	D,m+0(FP)
A	F,56a;A	H,68a;A	J,64a;C-4(F),R;A$8000000,(M)(R*1);W$-8,F;A$0,(M)(F*1);A	H,F;B	F,72a;B$0,(M)(F*1);A	H,J;A$9844351,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn25394(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;L	D,D;V	a4
A	l1+12(FP),D
X	a6;a3:U	D,D
A D,r0+24(FP)
d
a4:B	72a,G;A(H)(G*1),D;A	56a,G;A	G,80(F)
A D,r0+24(FP)
d
a5:A	60a,D;v	D;a6:A	D,M;P(M)(H*1),M;L	M,M;Z	a4;A	D,60a;A	64a,R;A	R,K;A(K)(H*1),K;L	K,K;Z	a7;C	4(R),O;X	aa;a7:A	68a,J;A	D,G;A$1,N;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn25394(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;a8:L	D,D;Z	a5;X	a4;a9:W$4,O;aa:A	K,T;P(T)(H*1),T;I	T,M;Z	ab;A	O,K;A(K)(H*1),K;L	K,K;V	a9;X	a7;ab:C	1(K),G;B	F,D;A	68a,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn25395(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;X	a8

TEXT ·Fn24907(SB),$48-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
AZ	AL,(D);A	N,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
A	l0+8(FP),G
C	2(G),F
A	l1+12(FP),H
C(H)(G*1),N
B	m+0(FP),M
B	32(M),M;I	H,$3;AH	a4;A	F,J;P(J)(M*1),J;W$-48,J;P	BL,J;I	J,$9;AO	a4;W$3,G;I	H,$3;Z	a3;X	a1;a0:A	F,G;a1:A	G,F;P(F)(M*1),F;W$-48,F;P	DL,F;I	F,$10;AF	a2;C	1(G),F;I	F,N;AH	a0;A	G,J;A	F,G;A	J,F;X	a3;a2:C-1(G),F;a3:I	G,N;Z	aa;A	G,G;P(G)(M*1),G;I	G,$32;V	a9;W$2,F;a4:C(F)(D*1),G;I	G,N;AO	ac;L	F,F;Z	a7
A	l2+16(FP),J
L	J,J;Z	a8;A	F,H;P(H)(M*1),H;L	D,D;Z	a6;L	H,H;Z	a5;C	1(F),R;A	D,K;X	ai;a5:A	D,R;X	af;a6:A	D,R;X	af;a7:
A	l2+16(FP),J
a8:AC	F,J;L	J,J;AQ	BL;P	BL,J;L	D,D;Aq	SIB;P	SIB,H;j	H,J;X	ad;a9:U	D,D;X	ab;aa:U	D,D;ab:
A D,r0+24(FP)
d
ac:U	D,D;X	ab;ad:L	J,J;Z	ac;A	G,G;P(G)(M*1),G;I	G,$32;V	ae;A$1,D;X	ab;ae:C(F)(D*1),G;C	2(G),G;I	G,N;V	ac;A$1,D;X	ab;af:L	D,D;V	ag;A	R,D;A$1,J;X	ad;ag:B	·_consts+1088(SB),K;W	K,H;P(H)(M*1),H;A	J,O;P(O)(M*1),O;W	O,K;P(K)(M*1),K;I	K,H;AQ	SIB;P	SIB,J;A	R,D;X	ad;ah:v	R;A	O,D;ai:B	·_consts+1088(SB),O;W	O,H;P(H)(M*1),H;A	J,T;P(T)(M*1),T;W	T,O;P(O)(M*1),O;I	O,H;V	ak;A	R,H;P(H)(M*1),H;v	J;C-1(D),O;L	H,H;Z	aj;I	D,$1;V	ah;A	K,R;A	O,D;X	af;aj:A	K,R;A	O,D;X	af;ak:A	K,D;U	J,J;X	ad

TEXT ·Fn24934(SB),$64-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;A	96(D),H;A	F,N;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	ad;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C-32(N),F;A	F,80(D);A$8398684,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn24524(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a6;L	D,D;V	a1;U	D,D;X	a8;a1:A	D,48a;B	32(F),H
A	l1+12(FP),M
L	M,M;Z	a5
A	l0+8(FP),J
L	J,J;Z	a4;C	1075(J),R;P(H)(R*1),R;AE$6,R;AF	a4;C	2064(J),R;A(R)(H*1),R;L	R,R;Z	a2;W$4,R;A(R)(H*1),R;L	R,R;AT	a4;B	·_consts+1096(SB),R;A(H)(R*1),R;L	R,R;AR	a3;X	a4;a2:B	·_consts+1096(SB),R;A(H)(R*1),R;L	R,R;AT	a4;a3:B	F,D;A$8530220,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn24494(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H;A	48a,D
B	m+0(FP),F
A	l0+8(FP),J
A	l1+12(FP),M
a4:C	16(J),N;A(N)(H*1),N;L	N,N;Z	a5;W$440,N;AC$4,(H)(N*1);a5:C	4(D),N;B	·_consts+1080(SB),R;n	H,R;E(R),R;B	64(F),K;A(H)(N*1),J;g	K,R;z	ac;B	56(F),H;w$4,R;B(R)(H*1),K;B	8(R)(H*1),H;B	Ty4(SB),R;g	K,R;V	ab;A	N,52a;B(H),G;B	F,D;B	H,F;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H;A	52a,N;A$0,(H)(N*1);A	48a,N;C	8(N),M;B	·_consts+1080(SB),R;n	H,R;E(R),R;B	64(D),K;A(M)(H*1),J;g	K,R;z	aa;B	56(D),H;w$4,R;B(R)(H*1),K;B	8(R)(H*1),F;B	Ty4(SB),H;g	K,H;V	a9;A	M,52a;B(F),G;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;Z	a7;a6:U	D,D
A D,r0+24(FP)
d
a7:B	32(G),F;A	48a,J;A	J,J;A$0,(F)(J*1);A	52a,J;A$0,(F)(J*1);B	G,F
A	l1+12(FP),D
a8:W$32,80(F)
A D,r0+24(FP)
d
a9:B	K,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);ab:B	K,D;B	R,J;B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);ad:X	ad

TEXT ·Fn25069(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
AZ	AL,(D);L	J,J;Z	a0
B	D,m+0(FP)
B	32(D),H;U	G,G;X	a2;a0:U	D,D
A D,r0+16(FP)
d
a1:A	N,J;A	D,G
B	m+0(FP),D
a2:A	J,N;B	·_consts+1104(SB),M;n	H,M;E(M),M;B	64(D),R;A(H)(N*1),H;g	R,M;z	am;B	56(D),N;w$4,M;B(M)(N*1),R;B	8(M)(N*1),F;B	Ty1(SB),N;g	R,N;V	al;A	J,32a;A	G,40a;B(F),G;A	H,J;S	G
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),H;L	D,D;Z	a7;B	·_consts+1112(SB),N;n	N,H;E(H),H;B	64(G),N;g	N,H;z	ak;B	56(G),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty1(SB),J;g	M,J;V	aj;A	D,28a;B(F),H;B	G,D;A$8,J;S	H
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),H;L	D,D;Z	a6;A	D,N;A	28a,M;A	M,(H)(N*1);C	4(D),N;A$0,(H)(N*1);A	40a,N;L	N,N;Z	a5;A	N,F;X	a4;a3:A	M,N;a4:W$4,N;A(N)(H*1),M;L	M,M;V	a3;A	D,(H)(N*1);A	F,D;a5:A	32a,N;W$4,N;A(N)(H*1),N;L	N,N;V	a1;X	ac;a6:B	·_consts+1080(SB),N;n	N,H;E(H),H;B	64(G),N;g	N,H;z	ai;B	56(G),N;w$4,H;B(H)(N*1),D;B	8(H)(N*1),F;B	Ty4(SB),J;g	D,J;V	ah;B(F),H;B	G,D;A	28a,J;S	H
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),H;X	a8;a7:B	G,D;a8:A	40a,N;L	N,N;V	ab;U	D,D
A D,r0+16(FP)
d
a9:U	D,D
A D,r0+16(FP)
d
aa:B	32(D),M;A	H,N;B	M,H;ab:C	4(N),M;A(M)(H*1),M;A	N,R;B	·_consts+1080(SB),K;n	H,K;E(K),K;B	64(D),O;A(H)(R*1),J;g	O,K;z	ag;B	56(D),H;w$4,K;B(K)(H*1),O;B	8(K)(H*1),F;B	Ty4(SB),H;g	O,H;V	af;A	N,36a;A	M,44a;B	R,48a;B(F),G;S	G
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),H;B	48a,N;A$0,(H)(N*1);B	·_consts+1080(SB),N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	ae;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),J;g	M,J;V	ad;B(F),G;A	36a,J;S	G
B	m+0(FP),D
I	40(D),$0;V	a9;A	44a,H;L	H,H;V	aa;U	D,D;ac:
A D,r0+16(FP)
d
ad:B	M,D;B	Ty2(SB),G;S	Tsig(SB);ae:S	Tbnd(SB);af:B	O,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);ah:B	Ty2(SB),G;S	Tsig(SB);ai:S	Tbnd(SB);aj:B	M,D;B	Ty2(SB),G;S	Tsig(SB);ak:S	Tbnd(SB);al:B	R,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);am:S	Tbnd(SB);Ad	D,D

TEXT ·Fn25186(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),H;A	80(D),G;A	G,56a;C-16(G),N;A	N,52a;A	N,80(D);C	480(J),M;B(M)(H*1),M;C	1920(J),R;B	M,(H)(R*1);AY	M,M;V	a1;C	804(J),M;A	M,M;A(H)(M*1),M;C	866(J),K;P(K)(H*1),K;B	·_consts+1120(SB),O;W	O,K;P(K)(H*1),K;A	K,O;j$40,K;C(M)(K*4),T;A	T,T;A(T)(H*1),T;L	T,T;V	a0;U	T,T;X	an;a0:C	808(J),Y;C	812(J),c;A(Y)(H*1),Y;A(c)(H*1),c;U	F,F;X	ak;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
C	2165(J),M;P(M)(H*1),M;AE$2,M;AF	a2;C	1916(J),M;B	·_consts+1080(SB),K;n	H,K;E(K),K;B	64(D),O;A(M)(H*1),H;g	O,K;z	ai;B	56(D),M;w$4,K;B(K)(M*1),O;B	8(K)(M*1),F;B	Ty4(SB),M;g	O,M;V	ah;A	R,60a;B(F),G;A	H,J;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H;A	56a,G
A	l0+8(FP),J
A	52a,N;A	60a,R;a2:B(H)(R*1),M;AY	M,M;V	a4;B	·_consts+1104(SB),N;C	804(J),M;A	M,M;A(H)(M*1),M;C	866(J),R;P(H)(R*1),R;B	·_consts+1120(SB),K;W	K,R;P(H)(R*1),R;A	R,K;j$40,R;C(M)(R*4),O;A	O,O;A(O)(H*1),O;n	H,N;L	O,O;Z	a3;C	808(J),T;C	812(J),Y;A(H)(T*1),T;A(H)(Y*1),Y;U	F,F;X	ae;a3:U	F,F;X	aa;a4:A	N,F;B	M,(H)(F*1);A$9510225,J;A	N,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn24729(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),G;X	a6;a5:U	D,D
A D,r0+16(FP)
d
a6:
A	l0+8(FP),J
C	1916(J),H;A	D,(G)(H*1);L	D,D;V	a7;A$27,D;X	a9;a7:W$2164,J;AC$1536,(G)(J*1);a8:U	D,D;a9:A	56a,G;A	G,80(F)
A D,r0+16(FP)
d
aa:E(N),H;B	64(D),N;g	N,H;z	ac;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),H;B	Ty1(SB),N;g	M,N;V	ab;B(H),G;A	F,J;B	H,F;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),J;B	G,F;B	J,G;X	a6;ab:B	M,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);ad:A	56a,G;ae:C(R)(T*1),c;A	c,c;P(c)(H*1),c;I	c,$40;Z	ag;v	R;j	K,R;C(M)(R*4),O;A	O,O;A(O)(H*1),O;L	O,O;Z	af;C(Y)(R*1),c;A	c,c;P(c)(H*1),c;v	F;P	DL,G;I	c,G;AF	ad;A	56a,G;U	O,O;X	ag;af:U	O,O;ag:A	O,F;X	aa;ah:B	O,D;B	M,J;B	Ty2(SB),G;S	Tsig(SB);ai:S	Tbnd(SB);aj:A	56a,G;A	K,T;A	N,K;A	52a,N;ak:C(K)(Y*1),N;A	N,N;P(N)(H*1),N;I	N,$40;Z	am;C	1(K),N;j	O,N;C(M)(N*4),K;A	K,K;A(K)(H*1),K;L	K,K;Z	al;C(c)(N*1),T;A	T,T;P(T)(H*1),T;v	F;P	DL,G;I	T,G;AF	aj;A	56a,G;U	T,T;X	am;al:U	T,T;am:A	52a,N;an:L	T,T;V	a1;W$2164,J;j$-513,(H)(J*1);B	D,F;X	a8

TEXT ·Fn25333(SB),$56-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;A	96(D),H;A	F,M;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	aj;a0:B	32(D),F;C-32(M),H;A	H,80(D);B	·_consts+1128(SB),H;A(F)(H*1),H;I	H,$24609188;Z	a1;A$2,G;X	a5;a1:B	·_consts+1136(SB),H;A(F)(H*1),F;L	F,F;V	a2;A$2,G;X	a5;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A$9311892,J;B D,(f);A J,8a;S ·gcasmFwdFn24786(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),H;B	·_consts+1136(SB),N;A(H)(N*1),N;L	D,D;Z	a4;L	N,N;Z	a4;A	N,F;A$27921684,J;X	ab;a3:U	D,D
A D,r0+24(FP)
d
a4:B	·_consts+1128(SB),M;A	N,(H)(M*1);B	·_consts+1080(SB),N;n	N,H;E(H),H;B	64(G),N;g	N,H;z	a9;B	56(G),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),J;g	M,J;V	a8;B(F),H;A	D,J;B	G,D;q$-24;S	H;q$24
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),H;B	·_consts+1128(SB),M;A(H)(M*1),M;W$36,M;n	M,H;E(H),H;B	64(D),M;g	M,H;z	a7;B	56(D),M;w$4,H;B(H)(M*1),R;B	8(H)(M*1),F;B	Ty7(SB),J;g	R,J;V	a6;B(F),H
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),N
q$-24;S	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a3;A	D,G;B	H,D;a5:W$32,80(D);A	G,D
A D,r0+24(FP)
d
a6:B	R,D;B	Ty2(SB),G;S	Tsig(SB);a7:S	Tbnd(SB);a8:B	M,D;B	Ty2(SB),G;S	Tsig(SB);a9:S	Tbnd(SB);aa:A	N,J;A	M,N;ab:W$4,N;A(N)(H*1),N;L	N,N;V	ac;AC	D,N;L	N,N;AQ	DIB;P	DIB,N;X	ae;ac:A	D,M;P(M)(H*1),M;L	M,M;Z	ad;C	1(D),R;X	ah;ad:A	N,M;P(M)(H*1),M;L	M,M;AQ	R8B;P	R8B,N;ae:L	N,N;V	af;C	4(J),N;A	N,M;A(M)(H*1),M;L	M,M;V	aa;A	F,N;X	a4;af:A	J,M;A(M)(H*1),N;X	a4;ag:v	R;ah:B	·_consts+1088(SB),K;W	K,M;P(M)(H*1),M;A	N,O;P(O)(H*1),O;W	O,K;P(K)(H*1),K;I	K,M;V	ai;A	R,M;P(M)(H*1),M;v	N;L	M,M;V	ag;X	ad;ai:U	N,N;X	ae;aj:X	aj

TEXT ·Fn25334(SB),$56-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;A	96(D),H;A	F,M;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	aj;a0:B	32(D),F;C-32(M),H;A	H,80(D);B	·_consts+1128(SB),H;A(F)(H*1),H;I	H,$24609188;Z	a1;A$2,G;X	a5;a1:B	·_consts+1136(SB),H;A(F)(H*1),F;L	F,F;V	a2;A$2,G;X	a5;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A$9311892,J;B D,(f);A J,8a;S ·gcasmFwdFn24786(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),H;B	·_consts+1136(SB),N;A(H)(N*1),N;L	D,D;Z	a4;L	N,N;Z	a4;A	N,F;A$27921684,J;X	ab;a3:U	D,D
A D,r0+24(FP)
d
a4:B	·_consts+1128(SB),M;A	N,(H)(M*1);B	·_consts+1080(SB),N;n	N,H;E(H),H;B	64(G),N;g	N,H;z	a9;B	56(G),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),J;g	M,J;V	a8;B(F),H;A	D,J;B	G,D;q$-24;S	H;q$24
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),H;B	·_consts+1128(SB),M;A(H)(M*1),M;W$44,M;n	M,H;E(H),H;B	64(D),M;g	M,H;z	a7;B	56(D),M;w$4,H;B(H)(M*1),R;B	8(H)(M*1),F;B	Ty7(SB),J;g	R,J;V	a6;B(F),H
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),N
q$-24;S	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a3;A	D,G;B	H,D;a5:W$32,80(D);A	G,D
A D,r0+24(FP)
d
a6:B	R,D;B	Ty2(SB),G;S	Tsig(SB);a7:S	Tbnd(SB);a8:B	M,D;B	Ty2(SB),G;S	Tsig(SB);a9:S	Tbnd(SB);aa:A	N,J;A	M,N;ab:W$4,N;A(N)(H*1),N;L	N,N;V	ac;AC	D,N;L	N,N;AQ	DIB;P	DIB,N;X	ae;ac:A	D,M;P(M)(H*1),M;L	M,M;Z	ad;C	1(D),R;X	ah;ad:A	N,M;P(M)(H*1),M;L	M,M;AQ	R8B;P	R8B,N;ae:L	N,N;V	af;C	4(J),N;A	N,M;A(M)(H*1),M;L	M,M;V	aa;A	F,N;X	a4;af:A	J,M;A(M)(H*1),N;X	a4;ag:v	R;ah:B	·_consts+1088(SB),K;W	K,M;P(M)(H*1),M;A	N,O;P(O)(H*1),O;W	O,K;P(K)(H*1),K;I	K,M;V	ai;A	R,M;P(M)(H*1),M;v	N;L	M,M;V	ag;X	ad;ai:U	N,N;X	ae;aj:X	aj

TEXT ·Fn25335(SB),$56-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;A	96(D),H;A	F,M;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	aj;a0:B	32(D),F;C-32(M),H;A	H,80(D);B	·_consts+1128(SB),H;A(F)(H*1),H;I	H,$24609188;Z	a1;U	G,G;X	a5;a1:B	·_consts+1136(SB),H;A(F)(H*1),F;L	F,F;V	a2;U	G,G;X	a5;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A$9311892,J;B D,(f);A J,8a;S ·gcasmFwdFn24786(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),H;B	·_consts+1136(SB),N;A(H)(N*1),N;L	D,D;Z	a4;L	N,N;Z	a4;A	N,F;A$27921684,J;X	ab;a3:U	D,D
A D,r0+24(FP)
d
a4:B	·_consts+1128(SB),M;A	N,(H)(M*1);B	·_consts+1080(SB),N;n	N,H;E(H),H;B	64(G),N;g	N,H;z	a9;B	56(G),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),J;g	M,J;V	a8;B(F),H;A	D,J;B	G,D;q$-24;S	H;q$24
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),H;B	·_consts+1128(SB),M;A(H)(M*1),M;W$48,M;n	M,H;E(H),H;B	64(D),M;g	M,H;z	a7;B	56(D),M;w$4,H;B(H)(M*1),R;B	8(H)(M*1),F;B	Ty7(SB),J;g	R,J;V	a6;B(F),H
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),N
q$-24;S	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a3;A	D,G;B	H,D;a5:W$32,80(D);A	G,D
A D,r0+24(FP)
d
a6:B	R,D;B	Ty2(SB),G;S	Tsig(SB);a7:S	Tbnd(SB);a8:B	M,D;B	Ty2(SB),G;S	Tsig(SB);a9:S	Tbnd(SB);aa:A	N,J;A	M,N;ab:W$4,N;A(N)(H*1),N;L	N,N;V	ac;AC	D,N;L	N,N;AQ	DIB;P	DIB,N;X	ae;ac:A	D,M;P(M)(H*1),M;L	M,M;Z	ad;C	1(D),R;X	ah;ad:A	N,M;P(M)(H*1),M;L	M,M;AQ	R8B;P	R8B,N;ae:L	N,N;V	af;C	4(J),N;A	N,M;A(M)(H*1),M;L	M,M;V	aa;A	F,N;X	a4;af:A	J,M;A(M)(H*1),N;X	a4;ag:v	R;ah:B	·_consts+1088(SB),K;W	K,M;P(M)(H*1),M;A	N,O;P(O)(H*1),O;W	O,K;P(K)(H*1),K;I	K,M;V	ai;A	R,M;P(M)(H*1),M;v	N;L	M,M;V	ag;X	ad;ai:U	N,N;X	ae;aj:X	aj

TEXT ·Fn25553(SB),$16-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AZ	AL,(D);C(G)(G*2),F;y$2,F;W$12,F;L	G,G;Z	a1;B	32(D),H;A	G,N;j$3,G;I	N,$4;AH	a0
A	J,l0+8(FP)
A	G,4a;U	M,M;X	a6;a0:U	D,D;X	a2;a1:A	F,D
A D,r0+16(FP)
d
a2:C(D)(D*4),N;C(J)(N*4),J;C	12(J),J;X	a4;a3:AK	G;W$20,J;a4:A	J,N;C-4(J),M;A	M,M;W(H)(M*1),F;W(H)(N*1),F;I	G,$1;V	a3;X	a1;a5:W$80,J;A	M,N;A	G,M;A	4a,G;a6:C	72(J),R;A	R,R;C	68(J),K;A	K,K;C	52(J),O;A	O,O;C	48(J),T;A	T,T;C	32(J),Y;A	Y,Y;C	28(J),c;A	c,c;C	12(J),D;A	D,D;C	8(J),G;A	G,G;W(H)(G*1),F;W(H)(D*1),F;W(H)(c*1),F;W(H)(Y*1),F;W(H)(T*1),F;W(H)(O*1),F;W(H)(K*1),F;W(H)(R*1),F;C	4(M),G;A	N,M;j$-4,N;I	N,G;V	a5;A	4a,J;L	J,J;Z	a1
A	l0+8(FP),J
A	G,D;A	4a,G;X	a2

TEXT ·Fn25945(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	44(J),H;A	H,52a;A(H)(F*1),N;L	N,N;Z	a0;A	N,J;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),F;B	G,D
A	l0+8(FP),J
A	52a,H;a0:B$0,(F)(H*1);A	J,N;A(N)(F*1),N;L	N,N;V	a1;A$24,D;X	ad;a1:C	4(J),M;A(M)(F*1),M;L	M,M;V	a2;A$24,D;X	ad;a2:C	12(J),R;A(R)(F*1),R;I	R,$6;V	a3;A$2,O;X	a7;a3:I	R,$7;V	a4;A$1,O;X	a6;a4:A	R,K;j$-2,R;I	R,$8;V	a5;A$2,O;X	a6;a5:I	K,$3;A$4,R;A$3,O;AW	O,R;L	K,K;s	R,O;a6:C	8(J),R;A(F)(R*1),R;I	R,$8;Az	R9B;P	R9B,R;E	R,G;y	G,O;a7:A	O,G;A	N,R;At	R,G;Am$32,G;L	G,G;Z	a8;A$24,D;X	ad;a8:Ah	N,O;A	O,44a;L	O,O;V	a9;B	F,56a;A	M,48a;S ·gcasmH0(SB);A	44a,J;L	J,J
B	m+0(FP),D
B	56a,F
A	l0+8(FP),J
A	52a,H;A	48a,M;A	44a,O;a9:Z	af;B	D,G;A$2147483647,D;B	F,N;U	F,F;DIVL	O;I	D,M;AF	aa;A$24,D;X	ad;aa:Ah	O,M;L	M,M;V	ab;U	D,D;X	ac;ab:B	G,D;A	M,J;B D,(f);A J,8a;S ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),J
A	52a,H;A	44a,O;B	F,N;ac:A	D,(N)(H*1);L	D,D;Z	ae;C	48(J),G;A	O,(N)(G*1);U	D,D;ad:
A D,r0+16(FP)
d
ae:A$26,D
A D,r0+16(FP)
d
af:S	Tdiv(SB);Ad	D,D

TEXT ·Fn25969(SB),$0-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;C	8(G),H;A(H)(F*1),H;L	H,H;Z	a2;A	G,G;A(G)(F*1),G;I	N,$1;V	a0;A$9324513,D;X	a1;a0:A$24779699,D;a1:A	D,N;A(N)(F*1),N;X	a5;a2:A$9,D;a3:
A D,r0+24(FP)
d
a4:AK	H;W$72,G;a5:A	G,M;A(F)(M*1),M;I	M,N;Z	a6;I	H,$1;V	a4;A$9,D;X	a3;a6:C	12(G),H;A	H,H;P(H)(F*1),H;L	H,H;Z	a7;A$12,H;X	a8;a7:C	11(G),H;A	H,H;P(H)(F*1),H;L	H,H;A$8,H;A$10,N;s	N,H;a8:C	8(J),N;A	H,(F)(N*1);C	13(G),H;A	H,H;P(H)(F*1),H;L	H,H;Z	a9;C	12(J),H;A$4,(F)(H*1);X	ac;a9:C	14(G),H;A	H,H;P(H)(F*1),H;L	H,H;Z	ab;C	15(G),H;A	H,H;P(H)(F*1),H;L	H,H;V	aa;C	12(J),H;A$2,(F)(H*1);X	ac;aa:C	12(J),H;A$3,(F)(H*1);X	ac;ab:C	12(J),H;A$1,(F)(H*1);ac:W$16,G;A	G,G;P(F)(G*1),G;W$20,J;A	G,(F)(J*1);U	D,D;X	a3

TEXT ·Fn26009(SB),$88-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	80(D),H;A	H,52a;C-16(H),M;A	M,80(D);A	J,R;A(R)(F*1),R;C	4(R),K;A(K)(F*1),K;C	4(J),O;A(O)(F*1),T;I	T,K;Z	a0;A	R,R;A(R)(F*1),R;W	T,R;u	T,K;A	R,Y;X	a4;a0:C	12(J),H;A(H)(F*1),H;C	16(J),R;A(R)(F*1),R;A	M,K;A	R,(F)(K*1);A	H,J;A$8850179,G;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn25952(SB)
B	m+0(FP),F
I	40(F),$0;V	a1;U	D,D;X	a2;a1:U	D,D
A D,r0+24(FP)
d
a2:A	52a,G;A	G,80(F)
A D,r0+24(FP)
d
a3:AK	K;v	R;a4:A	R,c;P(F)(c*1),c;L	c,c;Z	a5;I	K,$1;V	a3;X	a0;a5:
A	G,l1+12(FP)
A	N,l2+16(FP)
A	O,68a;A	T,60a;A	Y,64a;A	Y,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,H;C(D)(H*1),H;C	1(H),H;A	68a,N;A	H,(F)(N*1)
A	l1+12(FP),J
L	J,J;V	a6;B	G,F;A$1,D;X	a2;a6:
A	l2+16(FP),N
L	N,N;V	a7;B	G,F;A$1,D;X	a2;a7:C-1(N),H;I	D,N;Av	D,H;L	H,H;Z	a8;B	F,72a;A	H,56a;B	G,D;A	64a,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
B	m+0(FP),G
B	72a,F
A	l1+12(FP),J
A	56a,H;a8:W	H,J;A	J,J;t$0,(F)(J*1);B	G,F;A$1,D;X	a2

TEXT ·Fn26080(SB),$64-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),F;B	F,48a;C(J)(G*2),R;A	R,40a;A	R,K;k(F)(K*1),O;A	N,T;C(N)(H*2),Y;A	Y,32a;A	J,c;k(c)(F*1),D;C(D)(D*2),D;C(D)(O*1),O;C	2(O),O;l$2,O;Ac	O,(F)(T*1);k(c)(F*1),O;k(F)(K*1),K;C(K)(K*2),K;C(O)(K*1),K;C	2(K),K;l$2,K;A	Y,O;Ac	K,(F)(O*1);C-1(M),D;I	M,$3;Al	a0;A	D,K;j$-2,K;l$1,K;L	K,K;Z	a0
A	G,l1+12(FP)
A	D,36a;C	2(N),O;A	J,T;X	a2;a0:A$2,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;A	40a,G;C(G)(D*2),G;A	G,G;B	48a,F;k(G)(F*1),H
A	l0+8(FP),N
C(N)(D*2),N
A	l4+24(FP),M
A	l2+16(FP),R
C(R)(M*2),R;C-2(R),R;A	R,R;A	N,N;k(N)(F*1),K;C(K)(K*2),K;C(K)(H*1),H;C	2(H),H;l$2,H;Ac	H,(F)(R*1);k(N)(F*1),H;k(G)(F*1),G;C(G)(G*2),G;C(G)(H*1),G;C	2(G),G;l$2,G;A	32a,H;C(H)(M*2),H;C-2(H),H;A	H,H;Ac	G,(F)(H*1)
d
a1:C-1(G),K;W$4,O
A	l1+12(FP),G
A	l2+16(FP),N
A	l4+24(FP),M
A	40a,R
A	l0+8(FP),T
A	32a,Y;A	44a,J;a2:A	K,28a;C(J)(G*2),c;C(J)(G*2),Y;C	2(Y),Y;A	Y,Y;k(F)(Y*1),N;A	J,M;k(M)(F*1),T;W$2,J;A	J,44a;C(T)(T*8),T;W	T,N;A	O,T;C	2(O),R;A	R,R;C(O)(H*2),D;A	D,D;A	c,c;k(F)(c*1),G;A	J,J;k(J)(F*1),K;W	K,G;C(G)(G*2),G;C(G)(N*1),G;C	8(G),G;l$4,G;Ac	G,(F)(T*1);k(F)(c*1),G;k(J)(F*1),N;k(F)(Y*1),K;k(M)(F*1),T;C(N)(N*8),N;W	N,G;C(K)(T*1),N;C(N)(N*2),N;C(N)(G*1),G;C	8(G),G;l$4,G;Ac	G,(F)(R*1);k(J)(F*1),G;k(F)(c*1),N;k(F)(Y*1),R;k(M)(F*1),K;C(N)(N*8),N;W	N,G;C(R)(K*1),N;C(N)(N*2),N;C(G)(N*1),G;C	8(G),G;l$4,G;Ac	G,(F)(D*1);k(M)(F*1),G;k(F)(Y*1),N;k(F)(c*1),M;k(J)(F*1),R;C(N)(N*8),N;W	N,G;C(M)(R*1),N;C(N)(N*2),N;C(G)(N*1),G;C	8(G),G;l$4,G;C(O)(H*2),N;C	2(N),N;A	N,N;Ac	G,(F)(N*1);A	28a,G;I	G,$1;V	a1;A	36a,D
A	l0+8(FP),J
A	l2+16(FP),N
A	l4+24(FP),M
A	40a,R;A	32a,Y;X	a0

TEXT ·Fn26776(SB),$0-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
A	N,F;AU$31,N;A	F,M;U	N,F;u	N,F;W	J,G;L	H,H;V	a9;I	G,$8;AT	a8;I	G,$12;z	a7;I	G,$16;z	a6;I	G,$24;AO	a2;I	F,$15;z	a0;A$2,G;X	a1;a0:I	F,$7;Az	CL;P	CL,G;a1:I	F,$31;A$3,F;BD	F,G;A	G,D
A D,r0+24(FP)
d
a2:I	G,$32;AO	a5;I	F,$3;z	a3;A$2,G;X	a4;a3:L	M,M;Aq	CL;P	CL,G;a4:I	F,$31;A$3,F;BD	F,G;A	G,D
A D,r0+24(FP)
d
a5:L	M,M;A$0,D;A$3,G;s	G,D
A D,r0+24(FP)
d
a6:I	F,$39;Az	CL;P	CL,D
A D,r0+24(FP)
d
a7:I	F,$39;Az	CL;P	CL,D
A D,r0+24(FP)
d
a8:I	F,$55;Az	CL;P	CL,D
A D,r0+24(FP)
d
a9:I	G,$8;AR	ac;I	F,$63;z	aa;A$2,G;X	ab;aa:I	F,$39;Az	CL;P	CL,G;ab:A	G,D
A D,r0+24(FP)
d
ac:I	G,$16;AO	af;I	F,$47;z	ad;A$2,G;X	ae;ad:I	F,$19;Az	CL;P	CL,G;ae:A	G,D
A D,r0+24(FP)
d
af:I	G,$24;AO	ag;I	F,$3;A$0,D;A$3,G;BD	G,D
A D,r0+24(FP)
d
ag:L	M,M;A$0,D;A$3,G;s	G,D
A D,r0+24(FP)
d

TEXT ·Fn26892(SB),$64-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
C	16(J),F;n	32(D),F;A	N,(F);Ak$4684,M,G;A$8,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn26111(SB);E 16a,D
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),N
C	20(N),M;A	D,(H)(M*1);L	D,D;V	a0
A	l1+12(FP),M
W$44,M;A(M)(H*1),J;B	F,D;A$2,G;A$9141895,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn26098(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),H;B	D,F
A	l0+8(FP),N
a0:C	24(N),M
A	l4+24(FP),R
A	R,(H)(M*1);U	D,D;X	a3;a1:
d
a2:C	4(M),D;a3:I	D,$12;Z	a4;A	D,52a
A	l2+16(FP),G
A	G,H;y$2,H;B	F,D;A$8,J;A	H,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn26111(SB);E 16a,D
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),N
A	52a,M;C(M)(N*1),R;A	R,R;A	D,(H)(R*1);L	D,D;V	a2
A	l1+12(FP),M
W$44,M;A(M)(H*1),J;B	F,D;A$2,G;A$9159493,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn26098(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	D,F
A	l0+8(FP),N
A	52a,M;X	a2;a4:
A	l2+16(FP),H
C(H)(H*2),G;y$5,G;B	F,D;A$8,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn26111(SB);E 16a,D
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),N
C	28(N),M;A	D,(H)(M*1);L	D,D;V	a5
A	l1+12(FP),M
W$44,M;A(M)(H*1),J;B	F,D;A$2,G;A$8885820,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn26098(SB)
B	m+0(FP),F
I	40(F),$0;V	a1;B	32(F),H
A	l0+8(FP),N
a5:
A	l3+20(FP),D
I	D,$640;Al	a7;I	D,$1281;AF	a6;A$2,D;X	a8;a6:I	D,$4097;A$8,D;A$4,G;Av	G,D;X	a8;a7:A$1,D;a8:C	12(N),G;A	D,(H)(G*1)
d

TEXT ·Fn26979(SB),$0-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
E l6+32(FP),K
B	32(D),D;C	32(G),F;P(F)(D*1),F;L	F,F;Z	ae;I	F,$1;V	a0;A	G,F;A(D)(F*1),F;l$13,F;A	J,H;Ac	F,(D)(H*1);W$4,G;A(D)(G*1),G;l$13,G;C	2(J),F;Ac	G,(D)(F*1);L	K,K;V	ab;X	ad;a0:
A	K,l6+32(FP)
C	20(G),F;C	16(G),O;C	4(G),T;A	G,Y;A(D)(Y*1),Y;B	·_consts+1144(SB),c;W	H,c;P(c)(D*1),c;l$1,c;C(c)(M*4),M;C-1(M),M;C	8(G),c;A(c)(D*1),c;B	·_consts+1152(SB),K;W	K,H;P(H)(D*1),H;l$1,H;C(H)(R*4),H;C-1(H),H;W$12,G;A(G)(D*1),G;C-65536(c),R;Ah	M,R;W	Y,R;Ah	H,G;A(F)(D*1),F;A(O)(D*1),K;A(D)(T*1),O;C(R)(G*1),T;L	N,N;Z	a2;L	T,T;AJ	a1;C(G)(R*1),G;C-4096(G),G;An	G;l$13,G;An	G;X	a5;a1:C(G)(R*1),G;C	4096(G),G;l$13,G;X	a5;a2:L	T,T;AJ	a3;C(G)(R*1),G;C-8192(G),G;An	G;l$14,G;An	G;X	a4;a3:C(G)(R*1),G;C	8192(G),G;l$14,G;a4:W	G,G;a5:C	2(J),R;Ac	G,(D)(R*1);Ah	M,K;C(O)(K*1),G;W$-65536,F;Ah	H,F;C(G)(F*1),H;L	N,N;Z	a7;L	H,H;AJ	a6;C(F)(G*1),G;C-4096(G),G;An	G;l$13,G;An	G;X	aa;a6:C(F)(G*1),G;C	4096(G),G;l$13,G;X	aa;a7:L	H,H;AJ	a8;C(F)(G*1),G;C-8192(G),G;An	G;l$14,G;An	G;X	a9;a8:C(F)(G*1),G;C	8192(G),G;l$14,G;a9:W	G,G;aa:A	J,F;Ac	G,(D)(F*1)
A	l6+32(FP),G
L	G,G;Z	ad;ab:A	J,G;AS(D)(G*1),F;AD(F),F;A	F,H;AU$31,F;l$29,F;W	H,F;j$-8,F;A	H,N;u	F,H;L	H,H;Z	ac;u	H,N;Ac	N,(D)(G*1);C-5(H),F;k	F,F;I	F,$65526;AO	ac;L	H,H;A$-8,F;A$8,H;Ag	H,F;W	N,F;Ac	F,(D)(G*1);ac:C	2(J),G;AS(D)(G*1),F;AD(F),F;A	F,J;AU$31,F;l$29,F;W	J,F;j$-8,F;A	J,H;u	F,J;L	J,J;Z	ad;u	J,H;Ac	H,(D)(G*1);C-5(J),F;k	F,F;I	F,$65526;AO	ad;L	J,J;A$-8,F;A$8,J;Ag	J,F;W	H,F;Ac	F,(D)(G*1);ad:
d
ae:A	J,G;A$0,(D)(G*1)
d

TEXT ·Fn2714(SB),$0-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),F;B	·_consts+56(SB),R;W	J,R;A(R)(F*1),R;L	R,R;V	a1;C	12(J),R;A(R)(F*1),R;L	R,R;AT	a0
A	G,l1+12(FP)
A	H,l3+20(FP)
W$6200,J;U	D,D;A$-1,K;U	O,O;A$1,T;X	a3;a0:A$-1,D
A D,r0+32(FP)
d
a1:y$8,N;y$16,G;W	N,G;W	H,G;y$24,M;C(M)(G*1),D
A D,r0+32(FP)
d
a2:W$4,J;a3:C-3112(J),Y;A	Y,Y;A(F)(Y*1),Y;L	Y,Y;V	a4;C-5160(J),Y;A	Y,Y;A(Y)(F*1),Y;u	N,Y;C-6184(J),c;A	c,c;A(c)(F*1),c;u	G,c;C-4136(J),G;A	G,G;A(G)(F*1),G;u	H,G;A	J,H;A(H)(F*1),H;u	M,H;Ah	Y,Y;Ah	c,c;W	c,Y;Ah	G,G;W	Y,G;Ah	H,H;W	H,G;I	D,G;SETGT	SIB;P	SIB,H;AC	H,T;L	T,T;s	G,D;s	O,K
A	l1+12(FP),G
A	l3+20(FP),H
U	T,T;a4:v	O;I	R,O;V	a2;A	K,D
A D,r0+32(FP)
d

TEXT ·Fn27177(SB),$0-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
E l6+32(FP),K
B	32(D),D;C	32(G),F;P(F)(D*1),F;L	F,F;Z	ae;I	F,$1;V	a0;A	G,F;A(D)(F*1),F;l$13,F;A	J,H;Ac	F,(D)(H*1);W$4,G;A(D)(G*1),G;l$13,G;C	2(J),F;Ac	G,(D)(F*1);L	K,K;V	ab;X	ad;a0:
A	K,l6+32(FP)
C	20(G),F;C	16(G),O;C	4(G),T;A	G,Y;A(D)(Y*1),Y;B	·_consts+1160(SB),c;W	H,c;P(c)(D*1),c;l$1,c;C(c)(M*4),M;C-1(M),M;C	8(G),c;A(c)(D*1),c;B	·_consts+1168(SB),K;W	K,H;P(H)(D*1),H;l$1,H;C(H)(R*4),H;C-1(H),H;W$12,G;A(G)(D*1),G;C-65536(c),R;Ah	M,R;W	Y,R;Ah	H,G;A(F)(D*1),F;A(O)(D*1),K;A(D)(T*1),O;C(R)(G*1),T;L	N,N;Z	a2;L	T,T;AJ	a1;C(G)(R*1),G;C-4096(G),G;An	G;l$13,G;An	G;X	a5;a1:C(G)(R*1),G;C	4096(G),G;l$13,G;X	a5;a2:L	T,T;AJ	a3;C(G)(R*1),G;C-8192(G),G;An	G;l$14,G;An	G;X	a4;a3:C(G)(R*1),G;C	8192(G),G;l$14,G;a4:W	G,G;a5:C	2(J),R;Ac	G,(D)(R*1);Ah	M,K;C(O)(K*1),G;W$-65536,F;Ah	H,F;C(G)(F*1),H;L	N,N;Z	a7;L	H,H;AJ	a6;C(F)(G*1),G;C-4096(G),G;An	G;l$13,G;An	G;X	aa;a6:C(F)(G*1),G;C	4096(G),G;l$13,G;X	aa;a7:L	H,H;AJ	a8;C(F)(G*1),G;C-8192(G),G;An	G;l$14,G;An	G;X	a9;a8:C(F)(G*1),G;C	8192(G),G;l$14,G;a9:W	G,G;aa:A	J,F;Ac	G,(D)(F*1)
A	l6+32(FP),G
L	G,G;Z	ad;ab:A	J,G;AS(D)(G*1),F;AD(F),F;A	F,H;AU$31,F;l$29,F;W	H,F;j$-8,F;A	H,N;u	F,H;L	H,H;Z	ac;u	H,N;Ac	N,(D)(G*1);C-5(H),F;k	F,F;I	F,$65526;AO	ac;L	H,H;A$-8,F;A$8,H;Ag	H,F;W	N,F;Ac	F,(D)(G*1);ac:C	2(J),G;AS(D)(G*1),F;AD(F),F;A	F,J;AU$31,F;l$29,F;W	J,F;j$-8,F;A	J,H;u	F,J;L	J,J;Z	ad;u	J,H;Ac	H,(D)(G*1);C-5(J),F;k	F,F;I	F,$65526;AO	ad;L	J,J;A$-8,F;A$8,J;Ag	J,F;W	H,F;Ac	F,(D)(G*1);ad:
d
ae:A	J,G;A$0,(D)(G*1)
d

TEXT ·Fn27440(SB),$344-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;B	F,328a;B	·_consts+1176(SB),M;C(M)(G*1),R;B	·_consts+1184(SB),K;W	G,K;B	·_consts+1192(SB),O;W	J,O;B	·_consts+1200(SB),T;W	J,T;P(F)(T*1),T;W	T,M;P(F)(R*1),R;A	R,204a;P(F)(K*1),K;A	K,200a;A(F)(O*1),O;A	O,108a;P(F)(M*1),M;A	M,196a;A	N,D;r	·gcf64_3ff0000000000000(SB),X0;U	T,T;r	·gcf64_3ff0000000000000(SB),X1;r	·gcf64_3ff0000000000000(SB),X2;X	a1;a0:W	M,N;A	Y,H;a1:C(K)(D*1),Y;I	N,Y;AJ	a4;A	N,124a;A	H,Y;X	a3;a2:W	M,H;a3:C(R)(Y*1),c;I	H,c;AJ	a0;B	·_consts+1208(SB),c;W	J,c;A(F)(c*1),c;I	c,N;AT	a2;B	·_consts+1216(SB),c;W	J,c;A(F)(c*1),c;I	c,H;AT	a2;r	X1,224a;A	T,144a;r	X2,232a;r	X0,320a;A	H,80a;B	·_consts+1224(SB),G;W	J,G;A(F)(G*1),G;A	G,104a;A	N,D;A	M,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;A	D,100a;A	80a,D;A	196a,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;A	100a,G;A	108a,F;Ah	F,G;Ak$56,G,G;A	104a,H;W	H,G;Ak$56,D,H;C(H)(G*1),N;C	26(N),N;A	N,N;B	328a,M;n	M,N;AD(N),N;C(H)(G*1),R;C	8(R),R;A	R,R;B(R)(M*1),R;C(H)(G*1),K;C	16(K),K;A	K,K;B(K)(M*1),K;C(H)(G*1),O;C	24(O),O;A	O,O;n	M,O;AD(O),O;C(H)(G*1),G;C	32(G),G;A	G,G;B(M)(G*1),G;AI	X2,X2;Af	N,X2;AI	X0,X0;AN	R,X0;AI	X1,X1;Af	O,X1;AI	X3,X3;AN	G,X3;AI	X4,X4;AN	K,X4;Ar	X0,X0;AV	X3,X5;AM	X0,X3;AM	X2,X3;r	232a,X6;AG	X3,X6;AM	X2,X0;Ar	X5,X2;Ar	X1,X3;AM	X2,X3;r	·gcf64_3fb999999999999a(SB),X2;AM	X3,X2;r	320a,X3;AG	X2,X3;Ar	X4,X2;AM	X1,X2;BA	X2,X0;B	X0,G;BE$63,G;B	G,X1;r	224a,X0;AG	X0,X1;A	144a,T;v	T
A	l2+16(FP),D
A	l1+12(FP),G
B	M,F
A	l0+8(FP),J
A	80a,H;A	124a,N;A	196a,M;A	204a,R;A	200a,K;A	108a,O
A	l3+20(FP),Y
AV	X6,X2;AV	X3,X0;X	a2;a4:AG	X0,X2;AG	X1,X0;Aw	X0,X2;AI	X0,X0;Af	T,X0;Aw	X0,X2;AB	X2,X2;V	a5;JPC	a6;a5:U	N,N;X	a9;a6:r	·gcf64_c1e0000000000000(SB),X0;AB	X2,X0;AH	a7;A$-2147483648,N;X	a9;a7:r	·gcf64_41e0000000000000(SB),X1;AB	X1,X2;AH	a8;A$2147483647,N;X	a9;a8:Au	X2,N;a9:B	·_consts+1184(SB),M;W	G,M;P(F)(M*1),M;A	M,K;l$1,M;I	N,$1;A$1,O;BB	O,N;I	D,M;Al	aa;A	M,192a;A	K,200a;A	N,172a;B	·_consts+1192(SB),T;W	J,T;B	·_consts+1200(SB),Y;W	J,Y;P(F)(Y*1),Y;B	·_consts+1176(SB),c;C(c)(G*1),R;W	c,Y;A	D,c;u	M,D;A	D,148a;P(F)(R*1),R;A	R,196a;A(F)(T*1),T;A	T,96a;P(F)(Y*1),Y;A	Y,188a;r	·gcf64_3ff0000000000000(SB),X0;U	O,O;A	O,140a;r	·gcf64_3ff0000000000000(SB),X1;r	·gcf64_3ff0000000000000(SB),X2;A$1,O;X	b9;aa:B	·_consts+1208(SB),T;W	J,T;A(F)(T*1),T;W	M,K;u	K,T;I	D,T;AR	ab;A	N,168a;B	·_consts+1184(SB),K;W	G,K;B	·_consts+1192(SB),T;W	J,T;B	·_consts+1200(SB),Y;W	J,Y;P(F)(Y*1),Y;B	·_consts+1176(SB),c;W	c,G;W	c,Y;W	D,M;A	M,156a;P(F)(G*1),G;A	G,200a;P(F)(K*1),K;A	K,196a;A(F)(T*1),T;A	T,120a;P(F)(Y*1),Y;A	Y,188a;A	M,c;r	·gcf64_3ff0000000000000(SB),X0;U	M,M;A	M,136a;r	·gcf64_3ff0000000000000(SB),X1;r	·gcf64_3ff0000000000000(SB),X2;A	c,M;X	az;ab:A	R,M;l$1,R;I	H,R;Al	ac;A	R,192a;A	N,164a;B	·_consts+1184(SB),K;W	G,K;B	·_consts+1192(SB),T;W	J,T;B	·_consts+1200(SB),Y;W	J,Y;P(F)(Y*1),Y;B	·_consts+1176(SB),c;W	c,G;W	c,Y;A	H,c;u	R,H;A	H,152a;P(F)(G*1),G;A	G,200a;P(F)(K*1),K;A	K,196a;A(F)(T*1),T;A	T,76a;P(F)(Y*1),Y;A	Y,188a;r	·gcf64_3ff0000000000000(SB),X0;U	O,O;A	O,132a;r	·gcf64_3ff0000000000000(SB),X1;r	·gcf64_3ff0000000000000(SB),X2;A$1,O;X	ap;ac:B	·_consts+1216(SB),K;W	J,K;A(F)(K*1),K;W	R,M;u	M,K;I	H,K;AR	ad;A	N,160a;B	·_consts+1184(SB),M;W	G,M;B	·_consts+1192(SB),K;W	J,K;B	·_consts+1200(SB),T;W	J,T;P(F)(T*1),T;B	·_consts+1176(SB),Y;W	Y,G;W	Y,T;W	R,H;A	H,84a;P(F)(G*1),G;A	G,204a;P(F)(M*1),M;A	M,200a;A(F)(K*1),R;A	R,64a;P(F)(T*1),K;A	K,196a;A	D,T;r	·gcf64_3ff0000000000000(SB),X0;U	Y,Y;r	·gcf64_3ff0000000000000(SB),X1;r	·gcf64_3ff0000000000000(SB),X2;X	af;ad:A	N,D
A D,r0+24(FP)
d
ae:W	K,D;A	c,H;A	64a,R;af:C(M)(T*1),c;I	D,c;AJ	ai;A	D,28a;A	H,c;X	ah;ag:W	K,H;A	64a,R;ah:C(c)(G*1),R;I	H,R;AJ	ae;B	·_consts+1208(SB),R;W	J,R;A(F)(R*1),R;I	R,D;AT	ag;B	·_consts+1216(SB),R;W	J,R;A(F)(R*1),R;I	R,H;AT	ag;r	X1,256a;A	Y,128a;r	X2,264a;r	X0,240a;A	H,24a;B	·_consts+1224(SB),G;W	J,G;A(F)(G*1),G;A	G,60a;A	K,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;A	D,56a;A	24a,D;A	196a,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;A	56a,G;A	64a,F;Ah	F,G;Ak$56,G,G;A	60a,H;W	H,G;Ak$56,D,H;C(H)(G*1),N;C	26(N),N;A	N,N;B	328a,M;n	M,N;AD(N),N;C(H)(G*1),R;C	8(R),R;A	R,R;B(R)(M*1),R;C(H)(G*1),K;C	16(K),K;A	K,K;B(K)(M*1),K;C(H)(G*1),O;C	24(O),O;A	O,O;n	M,O;AD(O),O;C(H)(G*1),G;C	32(G),G;A	G,G;B(M)(G*1),G;AI	X2,X2;Af	N,X2;AI	X0,X0;AN	R,X0;AI	X1,X1;Af	O,X1;AI	X3,X3;AN	G,X3;AI	X4,X4;AN	K,X4;Ar	X0,X0;AV	X3,X5;AM	X0,X3;AM	X2,X3;r	264a,X6;AG	X3,X6;AM	X2,X0;Ar	X5,X2;Ar	X1,X3;AM	X2,X3;r	·gcf64_3fb999999999999a(SB),X2;AM	X2,X3;r	240a,X2;AG	X3,X2;Ar	X4,X3;AM	X1,X3;BA	X3,X0;B	X0,G;BE$63,G;B	G,X1;r	256a,X0;AG	X0,X1;A	128a,Y;v	Y;A	28a,D;A	204a,G;B	M,F
A	l0+8(FP),J
A	24a,H;A	160a,N;A	200a,M;A	196a,K;A$1,O
A	l2+16(FP),T
A	84a,c;AV	X2,X0;AV	X6,X2;X	ag;ai:AG	X0,X2;AG	X0,X1;Aw	X1,X2;AI	X0,X0;Af	Y,X0;Aw	X0,X2;AB	X2,X2;V	aj;JPC	ak;aj:U	G,G;X	an;ak:r	·gcf64_c1e0000000000000(SB),X0;AB	X2,X0;AH	al;A$-2147483648,G;X	an;al:r	·gcf64_41e0000000000000(SB),X0;AB	X0,X2;AH	am;A$2147483647,G;X	an;am:Au	X2,G;an:I	G,$1;BB	O,G;I	N,G;Av	N,G;A	G,N;X	ad;ao:W	Y,D;A	M,H;A	204a,M;A	192a,R;A	76a,T;A	c,132a
A	l3+20(FP),c
ap:
A	l2+16(FP),T
C(K)(T*1),c;I	D,c;AJ	as;A	D,36a;A	132a,c;X	ar;aq:W	Y,H;A	204a,M;A	192a,R;ar:A	152a,M;C(M)(G*1),R;I	H,R;AJ	ao;B	·_consts+1208(SB),R;W	J,R;A(F)(R*1),R;I	R,D;AT	aq;B	·_consts+1216(SB),R;W	J,R;A(F)(R*1),R;I	R,H;AT	aq;r	X1,272a;A	c,184a;r	X2,280a;r	X0,248a;A	H,32a;B	·_consts+1224(SB),G;W	J,G;A(F)(G*1),G;A	G,72a;A	Y,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;A	D,68a;A	32a,D;A	188a,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;A	68a,G;A	76a,F;Ah	F,G;Ak$56,G,G;A	72a,H;W	H,G;Ak$56,D,H;C(H)(G*1),N;C	26(N),N;A	N,N;B	328a,M;n	M,N;AD(N),N;C(H)(G*1),R;C	8(R),R;A	R,R;B(R)(M*1),R;C(H)(G*1),K;C	16(K),K;A	K,K;B(K)(M*1),K;C(H)(G*1),O;C	24(O),O;A	O,O;n	M,O;AD(O),O;C(H)(G*1),G;C	32(G),G;A	G,G;B(M)(G*1),G;AI	X2,X2;Af	N,X2;AI	X0,X0;AN	R,X0;AI	X1,X1;Af	O,X1;AI	X3,X3;AN	G,X3;AI	X4,X4;AN	K,X4;Ar	X0,X0;AV	X3,X5;AM	X0,X3;AM	X2,X3;r	280a,X6;AG	X3,X6;AM	X2,X0;Ar	X5,X2;Ar	X1,X3;AM	X2,X3;r	·gcf64_3fb999999999999a(SB),X2;AM	X2,X3;r	248a,X2;AG	X3,X2;Ar	X4,X3;AM	X1,X3;BA	X3,X0;B	X0,G;BE$63,G;B	G,X1;r	272a,X0;AG	X0,X1;A	184a,c;v	c;A	36a,D;A	200a,G;B	M,F
A	l0+8(FP),J
A	32a,H;A	164a,N;A	152a,M;A	196a,K;A$1,O
A	l2+16(FP),T
A	188a,Y;AV	X2,X0;AV	X6,X2;X	aq;as:AG	X0,X2;AG	X0,X1;Aw	X1,X2;A	132a,G;AI	X0,X0;Af	G,X0;Aw	X0,X2;AB	X2,X2;V	at;JPC	au;at:U	G,G;X	ax;au:r	·gcf64_c1e0000000000000(SB),X0;AB	X2,X0;AH	av;A$-2147483648,G;X	ax;av:r	·gcf64_41e0000000000000(SB),X1;AB	X1,X2;AH	aw;A$2147483647,G;X	ax;aw:Au	X2,G;ax:I	G,$1;BB	O,G;I	N,G;Av	N,G;A	T,D
A	l3+20(FP),H
A	G,N
A	l1+12(FP),G
X	ac;ay:W	Y,M
A	l2+16(FP),D
A	R,H;A	204a,R;A	T,136a;A	120a,T;az:C(c)(K*1),T;I	M,T;AJ	b2;A	M,44a;A	136a,T;X	b1;b0:W	Y,H;A	204a,R;b1:
A	l3+20(FP),R
C(G)(R*1),D;I	H,D;AJ	ay;B	·_consts+1208(SB),D;W	J,D;A(F)(D*1),D;I	D,M;AT	b0;B	·_consts+1216(SB),D;W	J,D;A(F)(D*1),D;I	D,H;AT	b0;r	X1,288a;A	T,180a;r	X2,296a;r	X0,304a;A	H,40a;B	·_consts+1224(SB),G;W	J,G;A(F)(G*1),G;A	G,116a;A	M,D;A	Y,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;A	D,112a;A	40a,D;A	188a,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;A	112a,G;A	120a,F;Ah	F,G;Ak$56,G,G;A	116a,H;W	H,G;Ak$56,D,H;C(H)(G*1),N;C	26(N),N;A	N,N;B	328a,M;n	M,N;AD(N),N;C(H)(G*1),R;C	8(R),R;A	R,R;B(R)(M*1),R;C(H)(G*1),K;C	16(K),K;A	K,K;B(K)(M*1),K;C(H)(G*1),O;C	24(O),O;A	O,O;n	M,O;AD(O),O;C(H)(G*1),G;C	32(G),G;A	G,G;B(M)(G*1),G;AI	X2,X2;Af	N,X2;AI	X0,X0;AN	R,X0;AI	X1,X1;Af	O,X1;AI	X3,X3;AN	G,X3;AI	X4,X4;AN	K,X4;Ar	X0,X0;AV	X3,X5;AM	X0,X3;AM	X2,X3;r	296a,X6;AG	X3,X6;AM	X2,X0;Ar	X5,X2;Ar	X1,X3;AM	X2,X3;r	·gcf64_3fb999999999999a(SB),X2;AM	X2,X3;r	304a,X2;AG	X3,X2;Ar	X4,X3;AM	X1,X3;BA	X3,X0;B	X0,G;BE$63,G;B	G,X1;r	288a,X0;AG	X0,X1;A	180a,T;v	T;A	200a,G;B	M,F
A	l0+8(FP),J
A	40a,H;A	168a,N;A	44a,M
A	l3+20(FP),R
A	196a,K;A$1,O;A	188a,Y;A	156a,c;AV	X2,X0;AV	X6,X2;X	b0;b2:AG	X0,X2;AG	X0,X1;Aw	X1,X2;A	136a,G;AI	X0,X0;Af	G,X0;Aw	X0,X2;AB	X2,X2;V	b3;JPC	b4;b3:U	G,G;X	b7;b4:r	·gcf64_c1e0000000000000(SB),X0;AB	X2,X0;AH	b5;A$-2147483648,G;X	b7;b5:r	·gcf64_41e0000000000000(SB),X1;AB	X1,X2;AH	b6;A$2147483647,G;X	b7;b6:Au	X2,G;b7:I	G,$1;BB	O,G;I	N,G;Av	N,G;A	G,N
A	l1+12(FP),G
X	ab;b8:W	Y,D;A	c,H;A	192a,M;A	96a,T
A	l2+16(FP),c
A	G,140a
A	l1+12(FP),G
b9:A	148a,T;C(K)(T*1),G;I	D,G;AJ	bc;A	D,52a;A	140a,G;X	bb;ba:W	Y,H;A	192a,M
A	l2+16(FP),c
bb:
A	l3+20(FP),c
C(R)(c*1),M;I	H,M;AJ	b8;B	·_consts+1208(SB),M;W	J,M;A(F)(M*1),M;I	M,D;AT	ba;B	·_consts+1216(SB),M;W	J,M;A(F)(M*1),M;I	M,H;AT	ba;r	X1,208a;A	G,176a;r	X2,216a;r	X0,312a;A	H,48a;B	·_consts+1224(SB),G;W	J,G;A(F)(G*1),G;A	G,92a;A	Y,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;A	D,88a;A	48a,D;A	188a,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;A	88a,G;A	96a,F;Ah	F,G;Ak$56,G,G;A	92a,H;W	H,G;Ak$56,D,H;C(H)(G*1),N;C	26(N),N;A	N,N;B	328a,M;n	M,N;AD(N),N;C(H)(G*1),R;C	8(R),R;A	R,R;B(R)(M*1),R;C(H)(G*1),K;C	16(K),K;A	K,K;B(K)(M*1),K;C(H)(G*1),O;C	24(O),O;A	O,O;n	M,O;AD(O),O;C(H)(G*1),G;C	32(G),G;A	G,G;B(M)(G*1),G;AI	X2,X2;Af	N,X2;AI	X0,X0;AN	R,X0;AI	X1,X1;Af	O,X1;AI	X3,X3;AN	G,X3;AI	X4,X4;AN	K,X4;Ar	X0,X0;AV	X3,X5;AM	X0,X3;AM	X2,X3;r	216a,X6;AG	X3,X6;AM	X2,X0;Ar	X5,X2;Ar	X1,X3;AM	X2,X3;r	·gcf64_3fb999999999999a(SB),X2;AM	X2,X3;r	312a,X2;AG	X3,X2;Ar	X4,X3;AM	X1,X3;BA	X3,X0;B	X0,G;BE$63,G;B	G,X1;r	208a,X0;AG	X0,X1;A	176a,G;v	G;A	52a,D;B	M,F
A	l0+8(FP),J
A	48a,H;A	172a,N;A	196a,R;A	200a,K;A$1,O;A	148a,T;A	188a,Y
A	l3+20(FP),c
AV	X2,X0;AV	X6,X2;X	ba;bc:AG	X0,X2;AG	X0,X1;Aw	X1,X2;A	140a,G;AI	X0,X0;Af	G,X0;Aw	X0,X2;AB	X2,X2;V	bd;JPC	be;bd:U	G,G;X	bh;be:r	·gcf64_c1e0000000000000(SB),X0;AB	X2,X0;AH	bf;A$-2147483648,G;X	bh;bf:r	·gcf64_41e0000000000000(SB),X1;AB	X1,X2;AH	bg;A$2147483647,G;X	bh;bg:Au	X2,G;bh:I	G,$1;BB	O,G;I	G,N;BD	N,G;A	c,D;A	204a,R;A	G,N
A	l1+12(FP),G
X	aa

TEXT ·Fn27454(SB),$312-40
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
E l6+32(FP),K
E l7+36(FP),O
B	32(D),F;B	F,296a;C	8(O),T;A(T)(F*1),T;L	T,T;Z	a0;C	12(O),Y;A(Y)(F*1),Y;L	Y,Y;V	ab;a0:A	O,T;A(F)(T*1),T;L	T,T;Z	aa;I	T,$1;V	a5;C	48(N),O;C	44(N),T;C	68(N),Y;A	K,K;A	G,N;y$2,N;A	N,232a;A(F)(O*1),O;A	O,196a;A(F)(T*1),T;A	T,184a;A(F)(Y*1),Y;A	Y,180a;A(F)(K*1),K;A	K,176a;L	N,N;Z	a1;A	H,J;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	232a,N;L	N,N
B	m+0(FP),D
A	l1+12(FP),G
B	296a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),M
A	l5+28(FP),R
A	176a,K;A	196a,O;A	184a,T;A	180a,Y;a1:Z	a2;A	M,J;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	232a,N;L	N,N
B	m+0(FP),D
A	l1+12(FP),G
B	296a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),M
A	l5+28(FP),R
A	176a,K;A	196a,O;A	184a,T;A	180a,Y;a2:Z	a3;A	H,J;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	232a,N;L	N,N
B	m+0(FP),D
A	l1+12(FP),G
B	296a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),M
A	l5+28(FP),R
A	176a,K;A	196a,O;A	184a,T;A	180a,Y;a3:Z	a4;A	M,J;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB)
A	l1+12(FP),G
B	296a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),M
A	l5+28(FP),R
A	176a,K;A	196a,O;A	184a,T;A	180a,Y;a4:C	2(O),D;A	O,N;k(F)(D*1),D;k(F)(N*1),N;U	O,O;X	ar;a5:I	T,$2;V	aj;C	48(N),O;C	44(N),T;C	68(N),Y;A	K,K;A	G,N;y$2,N;A	N,228a;A(F)(O*1),O;A	O,212a;A(F)(T*1),T;A	T,172a;A(F)(Y*1),Y;A	Y,168a;A(F)(K*1),K;A	K,164a;L	N,N;Z	a6;A	H,J;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	228a,N;L	N,N
B	m+0(FP),D
A	l1+12(FP),G
B	296a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),M
A	l5+28(FP),R
A	164a,K;A	212a,O;A	172a,T;A	168a,Y;a6:Z	a7;A	M,J;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	228a,N;L	N,N
B	m+0(FP),D
A	l1+12(FP),G
B	296a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),M
A	l5+28(FP),R
A	164a,K;A	212a,O;A	172a,T;A	168a,Y;a7:Z	a8;A	H,J;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	228a,N;L	N,N
B	m+0(FP),D
A	l1+12(FP),G
B	296a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),M
A	l5+28(FP),R
A	164a,K;A	212a,O;A	172a,T;A	168a,Y;a8:Z	a9;A	M,J;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB)
A	l1+12(FP),G
B	296a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),M
A	l5+28(FP),R
A	164a,K;A	212a,O;A	172a,T;A	168a,Y;a9:C	2(O),D;A	O,N;k(F)(D*1),D;k(F)(N*1),N;U	O,O;X	al;aa:C	48(N),T;A(F)(T*1),T;C	44(N),Y;A(F)(Y*1),Y;C	68(N),c;A(F)(c*1),c;A	K,N;A(F)(N*1),F;A	F,56a;A$0,60a;B$0,64a;A	T,N;A	c,K;A	R,O;A	M,R;A	H,M;A	Y,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;A K,32a;A O,36a;A 56a,T;A T,40a;A 60a,T;A T,44a;A 64a,T;A T,48a;A 68a,T;A T,52a;S ·gcasmFwdFn27452(SB)
d
ab:A	T,148a;A	Y,144a;C	48(N),c;A(F)(c*1),c;C	44(N),R;W$68,N;A	K,K;A	O,O;C	2(c),D;A	c,c;y$2,G;A(F)(R*1),R;A	R,224a;A(F)(N*1),N;A	N,220a;A(F)(K*1),K;A	K,216a;A(F)(O*1),O;A	O,188a;k(F)(D*1),D;A	D,244a;k(F)(c*1),c;A	c,240a;L	G,G;Z	ac;A	G,128a
B	m+0(FP),D
A	H,J;A	G,N;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	128a,N;L	N,N;A	244a,D;A	N,G;B	296a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	220a,N
A	l4+24(FP),M
A	224a,R;A	216a,K;A	188a,O;A	148a,T;A	144a,Y;A	240a,c;ac:Z	ad
B	m+0(FP),D
A	M,J;A	G,N;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	244a,D;B	296a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	220a,N
A	l4+24(FP),M
A	224a,R;A	216a,K;A	188a,O;A	148a,T;A	144a,Y;A	240a,c;ad:A	M,G
A	l1+12(FP),M
L	M,M;A$0,H;Ag	M,H;A	H,204a
A	l3+20(FP),M
A	D,236a;U	D,D;A	D,140a;A$-1,D;A	D,124a;A	236a,D;X	af;ae:A	120a,K;W$2,K;A	140a,J;v	J;A	204a,H;A	220a,N
A	l3+20(FP),M
A	148a,T;A	144a,Y;A	J,140a;A	G,124a
A	l4+24(FP),G
A	l0+8(FP),J
af:A	140a,M;I	M,H;Z	ai;A	K,120a;A	K,H;n	F,H;AD(H),H;C(J)(H*4),J;A	J,J;A(F)(J*1),J;A	J,200a;AU$31,J;A	J,160a;A	200a,M;U	J,M;u	J,M;C-4(O),J;An	J;E	J,J;W	H,T;A	T,T;P(F)(T*1),T;B	T,288a;W	H,Y;A	Y,Y;E	M,M;At	M,T;P(F)(Y*1),Y;L	H,H;Aq	R10B;P	R10B,K;C(N)(K*2),N;A	N,N;n	F,N;AD(N),N;B	J,G;A	N,J;y	G,N;E	N,N;g	N,T;AR	ah;L	H,H;s	D,c;C(R)(K*2),K;A	K,K;n	F,K;AD(K),K;E	O,G;A$1,T;y	G,T;AU$1,T;C-21(O),R;An	R
A	l3+20(FP),D
C(D)(H*4),D;A	D,D
A	l4+24(FP),N
C(N)(H*4),H;A	H,H;Ah	J,Y;C	16(Y),J;AU$5,J;AD	c,Y;W	Y,T;AU	G,T;E	T,T;n	T,M;A	R,R;g	M,$-32768;B$-32768,T;CMOVQLE	T,M;g	M,$32767;A$32767,Y;CMOVQGE	Y,M;B	288a,c;At	M,c;At	K,c;B	G,M;B	R,G;BN	G,c;A	160a,R;B	c,K;U	R,c;u	R,c;A	c,(F)(D*1);Ah	K,J;B	M,G;AU	G,J;U	R,J;u	R,J;A	J,(F)(H*1);L	K,K;Z	ag;A	244a,D;A	224a,R;A	240a,c;A	140a,G;X	ae;ag:A	244a,D;A	224a,R;A	240a,c;ah:A	124a,G;X	ae;ai:
A	l5+28(FP),D
A	D,D;A	124a,G;v	G;Ac	G,(F)(D*1)
d
aj:
d
ak:B	M,248a;A	112a,c
A	l3+20(FP),N
C(N)(c*4),N;A	N,N;A	152a,c;U	c,M;u	c,M;A	M,(F)(N*1);A	c,N;A	112a,c
A	l4+24(FP),M
C(M)(c*4),c;A	c,c;B	c,280a;B	248a,c;A	244a,M;Ah	M,c;AU$2,c;U	N,c;u	N,c;A	c,N;B	280a,c;A	N,(F)(c*1);v	O;A	H,N
A	l4+24(FP),M
A	l5+28(FP),R
A	164a,K
A	l3+20(FP),H
al:A	O,132a;C(K)(O*2),c;X	an;am:v	O;W$2,c;A	H,N
A	l4+24(FP),M
A	l5+28(FP),R
A	164a,K
A	l3+20(FP),H
an:I	G,O;AT	ap;A	c,K;k(F)(K*1),K;AD	K,M;A	M,112a;C(J)(M*4),R;A	R,R;A(F)(R*1),R;A	R,208a;AU$31,R;A	R,152a;A	208a,H;U	R,H;u	R,H;E	H,H;B	H,256a;w$3,H;L	K,K;Aq	R9B;P	R9B,R;C(Y)(R*2),M;A	M,M;n	F,M;AD(M),M;A	M,244a;E	M,M;g	M,H;AT	ao;A	N,H;B$-32768,R;A$32767,K;X	am;ao:L	K,K;A	N,H;s	D,N;C(T)(R*2),M;A	M,M;n	F,M;AD(M),M;AD	N,N;W$2,N;AU$2,N;E	N,N;B	256a,R;n	R,N;g	N,$-32768;B$-32768,R;CMOVQLE	R,N;g	N,$32767;A$32767,K;CMOVQGE	K,N;At	N,M;BN$14,M;AY	M,M;Z	am;X	ak;ap:A	R,D;A	132a,G;Ac	G,(F)(D*1);X	aj;aq:B	M,264a;A	116a,c
A	l3+20(FP),N
C(N)(c*4),N;A	N,N;A	156a,c;U	c,M;u	c,M;A	M,(F)(N*1);A	c,N;A	116a,c
A	l4+24(FP),M
C(M)(c*4),c;A	c,c;B	c,280a;B	264a,c;A	244a,M;Ah	M,c;AU$1,c;U	N,c;u	N,c;A	c,N;B	280a,c;A	N,(F)(c*1);v	O;A	H,N
A	l4+24(FP),M
A	l5+28(FP),R
A	176a,K
A	l3+20(FP),H
ar:A	O,136a;C(K)(O*2),c;X	at;as:v	O;W$2,c;A	H,N
A	l4+24(FP),M
A	l5+28(FP),R
A	176a,K
A	l3+20(FP),H
at:I	G,O;AT	av;A	c,K;k(F)(K*1),K;AD	K,M;A	M,116a;C(J)(M*4),R;A	R,R;A(F)(R*1),R;A	R,192a;AU$31,R;A	R,156a;A	192a,H;U	R,H;u	R,H;E	H,H;B	H,272a;w$2,H;L	K,K;Aq	R9B;P	R9B,R;C(Y)(R*2),M;A	M,M;n	F,M;AD(M),M;A	M,244a;E	M,M;g	M,H;AT	au;A	N,H;B$-32768,R;A$32767,K;X	as;au:L	K,K;A	N,H;s	D,N;C(T)(R*2),M;A	M,M;n	F,M;AD(M),M;AD	N,N;v	N;AU$1,N;E	N,N;B	272a,R;n	R,N;g	N,$-32768;B$-32768,R;CMOVQLE	R,N;g	N,$32767;A$32767,K;CMOVQGE	K,N;At	N,M;BN$15,M;AY	M,M;Z	as;X	aq;av:A	R,D;A	136a,G;Ac	G,(F)(D*1)
d

TEXT ·Fn2849(SB),$200-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;C	208(J),H;A(F)(H*1),H;L	H,H;V	a0;L	N,N;Z	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,l2+16(FP)
C	200(J),H;A(H)(F*1),H;A	H,88a;A	H,M;l$3,H;A	H,156a;U	R,R;X	a3;a0:A$1,D
A D,r0+24(FP)
d
a1:U	D,D
A D,r0+24(FP)
d
a2:
A	l0+8(FP),J
A	N,H;A	F,N;B	M,F;A	88a,M;A	R,K;A	G,R;A	K,G;a3:C	204(J),K;A(K)(F*1),O;A	N,T;u	R,N;L	O,O;V	a4;I	H,N;z	a8;a4:A	H,Y;u	O,H;I	H,N;AO	a5;A	H,N;a5:A	R,60a;B	F,176a;A	K,152a;A	G,76a;A	N,100a;A	80(D),H;A	H,80a;C-16(H),c;A	c,80(D);L	O,O;V	a6;A	N,O;l$3,O;C-1(O),c;L	c,c;Al	al;A	J,c;X	ao;a6:L	N,N;Z	aj;C-8(H),M;A	M,148a;B$0,(F)(M*1);A	O,F;j$7,O;C-8(O),M;An	M;j$-8,F;A	F,144a;C(F)(J*1),R;A	R,R;B	R,168a;C-4(H),R;A	R,140a;C(F)(J*1),F;C	4(F),F;A	F,F;B	F,160a;C-8(H),J;A	J,136a;AC	O,J;I	N,M;A	N,F;BD	M,F;A	F,72a;A	F,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	140a,F;B	176a,H;A(H)(F*1),M;A	M,R;l$1,M;U	R,M;j$572662306,M;C(M)(M*2),M;U	M,R;A	R,M;l$2,R;U	M,R;j$202116108,R;C(R)(R*4),R;U	R,M;A	M,R;l$4,M;U	R,M;j$15728880,M;C(M)(M*1),K;C(M)(K*8),M;U	M,R;A	R,M;l$8,R;U	M,R;j$65280,R;A	R,K;y$5,R;C(K)(R*8),R;U	R,M;A	148a,R;A(H)(R*1),K;A	K,O;l$1,K;U	O,K;j$572662306,K;C(K)(K*2),K;U	K,O;A	O,K;l$2,O;U	K,O;j$202116108,O;C(O)(O*4),O;U	O,K;A	K,O;l$4,K;U	O,K;j$15728880,K;C(K)(K*1),T;C(K)(T*8),K;U	K,O;A	O,K;l$8,O;U	K,O;j$65280,O;A	O,T;y$5,O;C(T)(O*8),O;U	O,K;A	M,O;y$16,M;k	K,T;AC	M,T;B	168a,M;U	T,(H)(M*1);j$-65536,O;l$16,K;AC	O,K;B	160a,M;U	K,(H)(M*1);A	100a,M;A	72a,K;A	M,O;u	K,M;L	M,M;V	a7
B	m+0(FP),D
A	76a,G;B	H,F
A	l0+8(FP),J
A	80a,H;A	O,N;A	88a,M;A	60a,R;A	152a,K
A	l2+16(FP),T
A	156a,Y;X	aj;a7:
A	l0+8(FP),J
A	144a,T;C(T)(J*1),T;C	12(T),T;A	76a,Y;W	Y,K;X	ah;a8:An	R;X	aa;a9:
A	l0+8(FP),J
A	N,H;A	F,T;B	M,F;A	88a,M;A	G,K;A	R,G;A	K,R;aa:A	R,124a;A	G,56a;A	80(D),K;C-16(K),O;A	O,80(D);A	M,O;l$6,M;C-1(M),Y;L	Y,Y;Al	ab;A	J,N;A	G,Y;X	af;ab:C-8(K),M;B$0,(F)(M*1);A	H,N;j$7,N;j$-8,H;L	N,N;Z	ac;A	K,84a;A	M,152a;A	H,120a;B	F,184a;C-8(K),J;W	H,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
B	m+0(FP),D
B	184a,F
A	l0+8(FP),J
A	120a,H;A	152a,M;A	84a,K;ac:C(H)(J*1),G;A	G,G;C-4(K),N;A(F)(N*1),N;A	N,R;l$1,N;U	R,N;j$572662306,N;C(N)(N*2),N;U	N,R;A	R,N;l$2,R;U	N,R;j$202116108,R;C(R)(R*4),R;U	R,N;A	N,R;l$4,N;U	R,N;j$15728880,N;C(N)(N*1),O;C(N)(O*8),N;U	N,R;A	R,N;l$8,R;U	N,R;j$65280,R;A	R,O;y$5,R;C(O)(R*8),R;U	R,N;A(F)(M*1),M;A	M,R;l$1,M;U	R,M;j$572662306,M;C(M)(M*2),M;U	M,R;A	R,M;l$2,R;U	M,R;j$202116108,R;C(R)(R*4),R;U	R,M;A	M,R;l$4,M;U	R,M;j$15728880,M;C(M)(M*1),O;C(M)(O*8),M;U	M,R;A	R,M;l$8,R;U	M,R;j$65280,R;A	R,O;y$5,R;C(O)(R*8),R;U	R,M;A	N,R;y$16,N;k	M,O;AC	N,O;U	O,(F)(G*1);C(H)(J*1),G;C	4(G),G;A	G,G;j$-65536,R;l$16,M;AC	R,M;U	M,(F)(G*1);A	K,80(D);B D,(f);A J,8a;S ·gcasmFwdFn2847(SB);A	124a,G;A	156a,N;u	N,G
A	l2+16(FP),F
C(F)(G*1),H
B	m+0(FP),D
B	32(D),M;A	56a,R;W	N,R;I	N,H;z	a9;An	G;ad:I	F,G;AO	a2;X	a1;ae:AK	M;W$8,J;W$8,G;A	124a,R;A	88a,O
A	l2+16(FP),T
A	56a,Y;af:C	4(G),c;A	c,c;A(F)(c*1),c;A	c,132a;l$1,c;A	132a,O;U	O,c;j$572662306,c;C(c)(c*2),c;U	c,O;A	O,c;l$2,O;U	c,O;j$202116108,O;C(O)(O*4),O;U	O,c;A	c,O;l$4,c;U	O,c;j$15728880,c;C(c)(c*1),T;C(c)(T*8),T;U	T,O;A	O,T;l$8,O;U	T,O;j$65280,O;A	O,c;y$5,O;C(c)(O*8),O;U	O,T;A	G,O;A(F)(O*1),O;A	O,c;l$1,O;U	c,O;j$572662306,O;C(O)(O*2),O;U	O,c;A	c,O;l$2,c;U	O,c;j$202116108,c;C(c)(c*4),c;U	c,O;A	O,c;l$4,O;U	c,O;j$15728880,O;C(O)(O*1),R;C(O)(R*8),R;U	R,c;A	c,R;l$8,c;U	R,c;j$65280,c;A	c,O;y$5,c;C(O)(c*8),O;U	O,R;A	J,O;A	T,c;y$16,T;k	R,Y;AC	T,Y;U	Y,(F)(O*1);C	4(J),O;A	O,O;j$-65536,c;l$16,R;AC	c,R;U	R,(F)(O*1);I	M,$1;V	ae;A	56a,G;A	N,J;A	124a,R;A	88a,O
A	l2+16(FP),T
X	ab;ag:W	N,K;W$8,T
A	l0+8(FP),J
A	100a,O;A	76a,Y;ah:B$0,(H)(R*1);I	M,$8;A$8,c;A	M,N;BI	c,N;L	N,N;Z	ai;A	M,48a;A	N,64a;A	K,112a;A	T,68a
B	m+0(FP),D
A	136a,J;A	K,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	140a,F
A	l0+8(FP),J
B	176a,H;A	64a,N;A	48a,M;A	148a,R;A	112a,K;A	100a,O;A	68a,T;A	76a,Y;A$8,c;ai:C-4(T),D;A	D,D;A(H)(F*1),G;A	G,108a;l$1,G;A	108a,Y;U	Y,G;j$572662306,G;C(G)(G*2),G;U	G,Y;A	Y,G;l$2,Y;U	G,Y;j$202116108,Y;C(Y)(Y*4),Y;U	Y,G;A	G,Y;l$4,G;U	Y,G;j$15728880,G;C(G)(G*1),J;C(G)(J*8),G;U	G,Y;A	Y,G;l$8,Y;U	G,Y;j$65280,Y;A	Y,J;y$5,Y;C(J)(Y*8),Y;U	Y,G;A(H)(R*1),Y;A	Y,J;l$1,Y;U	J,Y;j$572662306,Y;C(Y)(Y*2),Y;U	Y,J;A	J,Y;l$2,J;U	Y,J;j$202116108,J;C(J)(J*4),J;U	J,Y;A	Y,J;l$4,Y;U	J,Y;j$15728880,Y;C(Y)(Y*1),O;C(Y)(O*8),O;U	O,J;A	J,O;l$8,J;U	O,J;j$65280,J;A	J,Y;y$5,J;C(Y)(J*8),Y;U	Y,O;A	G,Y;y$16,G;k	O,J;AC	G,J;U	J,(H)(D*1);A	T,D;j$-65536,Y;l$16,O;AC	Y,O;U	O,(H)(D*1);u	N,M;L	M,M;V	ag
B	m+0(FP),D
A	76a,G;B	H,F
A	l0+8(FP),J
A	80a,H;A	100a,N;A	88a,M;A	60a,R;A	152a,K
A	l2+16(FP),T
A	156a,Y;aj:A	H,80(D);A(K)(F*1),H;W	N,H;A	H,(F)(K*1);C(N)(G*1),O;W	N,R;I	Y,H;Z	ak;A	T,F;A	Y,N;A	R,G;A	O,R;B	176a,M;X	ad;ak:A	O,96a;A	R,92a;B D,(f);A J,8a;S ·gcasmFwdFn2847(SB)
B	m+0(FP),D
B	32(D),M;A	152a,G;A$0,(M)(G*1)
A	l2+16(FP),F
A	156a,N;A	92a,G;A	96a,R;X	ad;al:C-8(H),O;B$0,(F)(O*1);A	N,c;j$7,c;j$-8,N;L	c,c;Z	am;A	O,148a;A	N,104a;C-8(H),J;W	N,G;A	c,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
B	m+0(FP),D
A	76a,G;B	176a,F
A	l0+8(FP),J
A	80a,H;A	104a,N;A	88a,M;A	60a,R;A	152a,K;A	148a,O
A	l2+16(FP),T
A	156a,Y;am:C(N)(J*1),c;A	c,52a;C-4(H),M;A(F)(M*1),M;A	M,116a;l$1,M;A	116a,c;U	c,M;j$572662306,M;C(M)(M*2),M;U	M,c;A	c,M;l$2,c;U	M,c;j$202116108,c;C(c)(c*4),c;U	c,M;A	M,c;l$4,M;U	c,M;j$15728880,M;C(M)(M*1),T;C(M)(T*8),M;U	M,c;A	c,M;l$8,c;U	M,c;j$65280,c;A	c,T;y$5,c;C(T)(c*8),c;U	c,M;A(F)(O*1),O;A	O,c;l$1,O;U	c,O;j$572662306,O;C(O)(O*2),O;U	O,c;A	c,O;l$2,c;U	O,c;j$202116108,c;C(c)(c*4),c;U	c,O;A	O,c;l$4,O;U	c,O;j$15728880,O;C(O)(O*1),T;C(O)(T*8),O;U	O,c;A	c,O;l$8,c;U	O,c;j$65280,c;A	c,T;y$5,c;C(T)(c*8),c;U	c,O;A	52a,c;A	c,c;A	M,T;y$16,M;k	O,Y;AC	M,Y;U	Y,(F)(c*1);C(N)(J*1),c;C	4(c),c;A	c,c;j$-65536,T;l$16,O;AC	T,O;U	O,(F)(c*1);A	100a,N;A	88a,M
A	l2+16(FP),T
A	156a,Y;X	aj;an:AK	O;W$8,J;W$8,G;A	88a,M;A	60a,R;A	152a,K
A	l2+16(FP),T
A	156a,Y;ao:A	J,M;C	4(G),T;A	T,T;A(F)(T*1),T;A	T,128a;l$1,T;A	128a,Y;U	Y,T;j$572662306,T;C(T)(T*2),T;U	T,Y;A	Y,T;l$2,Y;U	T,Y;j$202116108,Y;C(Y)(Y*4),Y;U	Y,T;A	T,Y;l$4,T;U	Y,T;j$15728880,T;C(T)(T*1),R;C(T)(R*8),R;U	R,Y;A	Y,R;l$8,Y;U	R,Y;j$65280,Y;A	Y,T;y$5,Y;C(T)(Y*8),T;U	T,R;A	G,T;A(T)(F*1),T;A	T,Y;l$1,T;U	Y,T;j$572662306,T;C(T)(T*2),T;U	T,Y;A	Y,T;l$2,Y;U	T,Y;j$202116108,Y;C(Y)(Y*4),Y;U	Y,T;A	T,Y;l$4,T;U	Y,T;j$15728880,T;C(T)(T*1),K;C(T)(K*8),K;U	K,Y;A	Y,K;l$8,Y;U	K,Y;j$65280,Y;A	Y,T;y$5,Y;C(T)(Y*8),T;U	T,K;A	R,T;y$16,R;k	K,Y;AC	R,Y;U	Y,(F)(M*1);C	4(J),M;A	M,M;j$-65536,T;l$16,K;AC	T,K;U	K,(F)(M*1);I	O,$1;V	an;A	76a,G;A	c,J;A	88a,M;A	60a,R;A	152a,K
A	l2+16(FP),T
A	156a,Y;X	al

TEXT ·Fn2899(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),D;A	J,F;A(D)(F*1),J;L	N,N;Z	a1;A	N,H;j$3,N;I	H,$4;AH	a0;U	M,M;X	a6;a0:U	H,H;X	a2;a1:A	J,(D)(F*1)
d
a2:W	H,G;X	a4;a3:AK	N;v	G;A	H,J;a4:A	G,H;P(H)(D*1),H;W	H,J;A	J,H;y$7,J;C(H)(J*8),J;A	J,H;l$6,J;U	J,H;I	N,$1;V	a3;A	H,J;X	a1;a5:A	M,H;A	J,M;A	R,J;a6:C(G)(M*1),R;A	R,R;P(R)(D*1),R;W	R,J;A	J,R;y$7,J;C(R)(J*8),J;C(G)(M*1),R;C	1(R),R;A	R,R;P(R)(D*1),R;A	J,K;l$6,J;U	J,K;C(R)(K*1),J;A	J,R;y$7,J;C(R)(J*8),J;C(G)(M*1),R;C	2(R),R;A	R,R;P(R)(D*1),R;A	J,K;l$6,J;U	J,K;C(R)(K*1),J;A	J,R;y$7,J;C(R)(J*8),J;C(G)(M*1),R;C	3(R),R;A	R,R;P(R)(D*1),R;A	J,K;l$6,J;U	J,K;C(R)(K*1),J;A	J,R;y$7,J;C(R)(J*8),J;A	J,R;l$6,J;U	J,R;C	4(M),J;A	H,M;j$-4,H;I	H,J;V	a5;L	N,N;Z	a7;A	J,H;A	R,J;X	a2;a7:A	R,J;X	a1

TEXT ·Fn2906(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;B	F,56a;C	80(J),H;A	H,52a;P(H)(F*1),M;L	M,M;Z	a3
A	N,l2+16(FP)
C(M)(N*1),R;C(M)(J*1),K;C	64(K),K;I	R,$15;z	a1;W$-16,M;An	M;L	M,M;Z	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	K,J;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
B	m+0(FP),D
A	l1+12(FP),G
B	56a,F
A	l0+8(FP),J
A	52a,H
A	l2+16(FP),N
a0:C	64(J),M;A	M,M;P(F)(M*1),M;C	16(J),R;t	R8B,(F)(R*1);A	J,R;P(F)(R*1),R;U	M,R;C	32(J),M;t	R9B,(F)(M*1);C	65(J),M;P(M)(F*1),M;C	17(J),R;t	R8B,(F)(R*1);C	1(J),R;P(F)(R*1),R;U	M,R;C	33(J),M;t	R9B,(F)(M*1);C	66(J),M;P(M)(F*1),M;C	18(J),R;t	R8B,(F)(R*1);C	2(J),R;P(F)(R*1),R;U	M,R;C	34(J),M;t	R9B,(F)(M*1);C	67(J),M;P(M)(F*1),M;C	19(J),R;t	R8B,(F)(R*1);C	3(J),R;P(F)(R*1),R;U	M,R;C	35(J),M;t	R9B,(F)(M*1);C	68(J),M;P(M)(F*1),M;C	20(J),R;t	R8B,(F)(R*1);C	4(J),R;P(F)(R*1),R;U	M,R;C	36(J),M;t	R9B,(F)(M*1);C	69(J),M;P(M)(F*1),M;C	21(J),R;t	R8B,(F)(R*1);C	5(J),R;P(F)(R*1),R;U	M,R;C	37(J),M;t	R9B,(F)(M*1);C	70(J),M;P(M)(F*1),M;C	22(J),R;t	R8B,(F)(R*1);C	6(J),R;P(F)(R*1),R;U	M,R;C	38(J),M;t	R9B,(F)(M*1);C	71(J),M;P(M)(F*1),M;C	23(J),R;t	R8B,(F)(R*1);C	7(J),R;P(F)(R*1),R;U	M,R;C	39(J),M;t	R9B,(F)(M*1);C	72(J),M;P(M)(F*1),M;C	24(J),R;t	R8B,(F)(R*1);C	8(J),R;P(F)(R*1),R;U	M,R;C	40(J),M;t	R9B,(F)(M*1);C	73(J),M;P(M)(F*1),M;C	25(J),R;t	R8B,(F)(R*1);C	9(J),R;P(F)(R*1),R;U	M,R;C	41(J),M;t	R9B,(F)(M*1);C	74(J),M;P(M)(F*1),M;C	26(J),R;t	R8B,(F)(R*1);C	10(J),R;P(F)(R*1),R;U	M,R;C	42(J),M;t	R9B,(F)(M*1);C	75(J),M;P(M)(F*1),M;C	27(J),R;t	R8B,(F)(R*1);C	11(J),R;P(F)(R*1),R;U	M,R;C	43(J),M;t	R9B,(F)(M*1);C	76(J),M;P(M)(F*1),M;C	28(J),R;t	R8B,(F)(R*1);C	12(J),R;P(F)(R*1),R;U	M,R;C	44(J),M;t	R9B,(F)(M*1);C	77(J),M;P(M)(F*1),M;C	29(J),R;t	R8B,(F)(R*1);C	13(J),R;P(F)(R*1),R;U	M,R;C	45(J),M;t	R9B,(F)(M*1);C	78(J),M;P(M)(F*1),M;C	30(J),R;t	R8B,(F)(R*1);C	14(J),R;P(F)(R*1),R;U	M,R;C	46(J),M;t	R9B,(F)(M*1);C	79(J),M;P(M)(F*1),M;C	31(J),R;t	R8B,(F)(R*1);C	15(J),R;P(F)(R*1),R;U	M,R;C	47(J),M;t	R9B,(F)(M*1);U	M,M;U	R,R;X	ai;a1:L	N,N;Z	a2;A	K,J;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);B	56a,F;A	52a,H
A	l2+16(FP),N
a2:P(H)(F*1),D;W	N,D;X	a7;a3:A	G,M;a4:W	M,N;C	16(G),M;I	M,N;z	aa;a5:I	G,N;AF	a8;u	G,N;L	N,N;V	a6;A	N,D;X	a7;a6:A	N,48a;W$64,J;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);B	56a,F;A	52a,H;A	48a,D;a7:t	AL,(F)(H*1);a8:
d
a9:A	R,G;aa:A	G,M;P(F)(M*1),M;C	16(J),R;t	R8B,(F)(R*1);A	J,R;P(F)(R*1),R;U	M,R;C	32(J),M;t	R9B,(F)(M*1);C	1(G),M;P(M)(F*1),M;C	17(J),R;t	R8B,(F)(R*1);C	1(J),R;P(F)(R*1),R;U	M,R;C	33(J),M;t	R9B,(F)(M*1);C	2(G),M;P(F)(M*1),M;C	18(J),R;t	R8B,(F)(R*1);C	2(J),R;P(F)(R*1),R;U	M,R;C	34(J),M;t	R9B,(F)(M*1);C	3(G),M;P(F)(M*1),M;C	19(J),R;t	R8B,(F)(R*1);C	3(J),R;P(F)(R*1),R;U	R,M;C	35(J),R;t	R8B,(F)(R*1);C	4(G),M;P(F)(M*1),M;C	20(J),R;t	R8B,(F)(R*1);C	4(J),R;P(F)(R*1),R;U	R,M;C	36(J),R;t	R8B,(F)(R*1);C	5(G),M;P(F)(M*1),M;C	21(J),R;t	R8B,(F)(R*1);C	5(J),R;P(F)(R*1),R;U	R,M;C	37(J),R;t	R8B,(F)(R*1);C	6(G),M;P(F)(M*1),M;C	22(J),R;t	R8B,(F)(R*1);C	6(J),R;P(F)(R*1),R;U	R,M;C	38(J),R;t	R8B,(F)(R*1);C	7(G),M;P(F)(M*1),M;C	23(J),R;t	R8B,(F)(R*1);C	7(J),R;P(F)(R*1),R;U	R,M;C	39(J),R;t	R8B,(F)(R*1);C	8(G),M;P(F)(M*1),M;C	24(J),R;t	R8B,(F)(R*1);C	8(J),R;P(F)(R*1),R;U	R,M;C	40(J),R;t	R8B,(F)(R*1);C	9(G),M;P(F)(M*1),M;C	25(J),R;t	R8B,(F)(R*1);C	9(J),R;P(F)(R*1),R;U	R,M;C	41(J),R;t	R8B,(F)(R*1);C	10(G),M;P(F)(M*1),M;C	26(J),R;t	R8B,(F)(R*1);C	10(J),R;P(F)(R*1),R;U	R,M;C	42(J),R;t	R8B,(F)(R*1);C	11(G),M;P(F)(M*1),M;C	27(J),R;t	R8B,(F)(R*1);C	11(J),R;P(F)(R*1),R;U	R,M;C	43(J),R;t	R8B,(F)(R*1);C	12(G),M;P(F)(M*1),M;C	28(J),R;t	R8B,(F)(R*1);C	12(J),R;P(F)(R*1),R;U	R,M;C	44(J),R;t	R8B,(F)(R*1);C	13(G),M;P(F)(M*1),M;C	29(J),R;t	R8B,(F)(R*1);C	13(J),R;P(F)(R*1),R;U	R,M;C	45(J),R;t	R8B,(F)(R*1);C	14(G),M;P(F)(M*1),M;C	30(J),R;t	R8B,(F)(R*1);C	14(J),R;P(F)(R*1),R;U	R,M;C	46(J),R;t	R8B,(F)(R*1);C	15(G),M;P(F)(M*1),M;C	31(J),R;t	R8B,(F)(R*1);C	15(J),R;P(F)(R*1),R;U	R,M;C	47(J),R;t	R8B,(F)(R*1);U	M,M;U	R,R;X	ac;ab:W	R,M;v	R;ac:P	R8B,M;U	K,K;X	ae;ad:W$3,K;ae:C(J)(K*1),O;B	·_consts+64(SB),T;W	T,M;P(M)(F*1),M;A	O,O;P(F)(O*1),T;U	M,T;t	R12B,(F)(O*1);C(K)(J*1),M;C	1(M),M;P	R12B,O;B	·_consts+64(SB),T;W	T,O;P(F)(O*1),O;A	M,M;P(F)(M*1),T;U	O,T;t	R12B,(F)(M*1);C(K)(J*1),M;C	2(M),M;P	R12B,O;B	·_consts+64(SB),T;W	T,O;P(F)(O*1),O;A	M,M;P(F)(M*1),T;U	O,T;t	R12B,(F)(M*1);P	R12B,M;I	K,$45;V	ad;I	R,$17;V	ab;C	63(J),M;P(F)(M*1),M;U	R,R;X	ag;af:W$2,R;ag:C(R)(J*1),K;C	48(K),K;C(G)(R*1),O;A	O,O;P(O)(F*1),O;P	R8B,M;U	O,M;B	·_consts+64(SB),O;W	O,M;P(F)(M*1),M;A	K,K;P(K)(F*1),O;U	O,M;t	R8B,(F)(K*1);C(R)(J*1),K;C	49(K),K;C(R)(G*1),O;C	1(O),O;A	O,O;P(O)(F*1),O;U	O,M;P	R8B,M;B	·_consts+64(SB),O;W	O,M;P(F)(M*1),M;A	K,K;P(K)(F*1),O;U	O,M;t	R8B,(F)(K*1);I	R,$14;V	af;C	32(G),M;C	16(G),R;I	M,N;z	a9;A	R,G;X	a5;ah:W	R,M;v	R;ai:P	R8B,M;U	K,K;X	ak;aj:W$3,K;ak:C(J)(K*1),O;B	·_consts+64(SB),T;W	T,M;P(M)(F*1),M;A	O,O;P(F)(O*1),T;U	M,T;t	R12B,(F)(O*1);C(K)(J*1),M;C	1(M),M;P	R12B,O;B	·_consts+64(SB),T;W	T,O;P(F)(O*1),O;A	M,M;P(F)(M*1),T;U	O,T;t	R12B,(F)(M*1);C(K)(J*1),M;C	2(M),M;P	R12B,O;B	·_consts+64(SB),T;W	T,O;P(F)(O*1),O;A	M,M;P(F)(M*1),T;U	O,T;t	R12B,(F)(M*1);P	R12B,M;I	K,$45;V	aj;I	R,$17;V	ah;C	63(J),M;P(F)(M*1),M;U	R,R;X	am;al:W$2,R;am:C(R)(J*1),K;C	48(K),K;C(R)(J*1),O;C	64(O),O;A	O,O;P(O)(F*1),O;P	R8B,M;U	O,M;B	·_consts+64(SB),O;W	O,M;P(F)(M*1),M;A	K,K;P(K)(F*1),O;U	O,M;t	R8B,(F)(K*1);C(R)(J*1),K;C	49(K),K;A	K,K;P(K)(F*1),O;C(R)(J*1),T;C	65(T),T;A	T,T;P(T)(F*1),T;U	T,M;P	R8B,M;B	·_consts+64(SB),T;W	T,M;P(F)(M*1),M;U	O,M;t	R8B,(F)(K*1);I	R,$14;V	al;P(H)(F*1),R;t$0,(F)(H*1);A	G,M;u	R,G;W$16,G;X	a4

TEXT ·Fn29124(SB),$96-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;B	·_consts+1232(SB),F;W	J,F;A(G)(F*1),F;B	·_consts+1240(SB),H;W	J,H;A(H)(G*1),H;A	H,60a;L	F,F;A$0,N;Ag	F,N;A	N,36a;L	H,H;A$0,F;Ag	H,F;A	F,32a;U	M,M;A$21276,R;X	a1;a0:Ak$23792,H,T;C(T)(O*1),R;v	M;A	K,F;a1:I	M,N;Z	a6;A	R,56a;A	M,52a;A	F,K;A	R,O;X	a3;a2:AK	F;W$23792,R;a3:L	F,F;Z	a0;A	R,44a;A	F,48a;B	·_consts+1248(SB),T;W	J,T;A(G)(T*1),T;C(T)(R*1),Y;C(R)(T*1),c;C	2484(c),c;I	Y,$-2484;Z	a4;A	Y,40a;C(R)(T*1),F;C	2500(F),F;A	F,F;B	F,80a;C(R)(T*1),F;C	2492(F),F;A	F,F;B	F,72a;A	c,F;B	F,64a;A(G)(F*1),J;B D,(f);A J,8a;S ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),G;B	80a,F;B$0,(G)(F*1);B	72a,F;B$0,(G)(F*1);B	64a,F;B$0,(G)(F*1);A	48a,F
A	l0+8(FP),J
A	60a,H;A	36a,N;A	52a,M;A	44a,R;A	32a,K;A	56a,O;A	40a,Y;a4:B	·_consts+1256(SB),T;W	J,T;P(G)(T*1),T;L	T,T;Z	a2;A	Y,T;A(T)(G*1),Y;L	Y,Y;Z	a5;B	T,80a;C-4(Y),F;A	F,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	48a,F
A	l0+8(FP),J
A	60a,H;A	36a,N;A	52a,M;A	44a,R;A	32a,K;A	56a,O;B	80a,T;a5:A$0,(G)(T*1);X	a2;a6:B	·_consts+1232(SB),F;W	J,F;B$0,(G)(F*1);B	·_consts+1264(SB),F;W	J,F;A(G)(F*1),F;L	F,F;Z	a7;W$-4,F;A	F,F;A(G)(F*1),J;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),J
a7:B	·_consts+1272(SB),D;W	J,D;B$0,(G)(D*1);B	·_consts+1264(SB),D;W	J,D;B$0,(G)(D*1)
d

TEXT ·Fn29176(SB),$104-24
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
AZ	AL,(D);A	H,F;Ah	N,H;A	H,68a;L	H,H;Z	a0;B	D,M;A$2147418101,D;A	F,R;U	F,F;DIVL	H;I	D,$4;AF	a1;B	32(M),F;X	a2;a0:B	D,M;a1:A	H,J;y$2,J;A	J,64a;B	M,D;B D,(f);A J,8a;S ·gcasmFwdFn26112(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;V	a3
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,H
A	l2+16(FP),N
B	m+0(FP),M
A	l3+20(FP),R
a2:U	D,D;X	a5;a3:A	64a,N;L	N,N;Z	a4;A	D,60a;B	F,80a;A	D,J;B	G,D;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	60a,D
B	m+0(FP),G
B	80a,F;a4:
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,H
A	l2+16(FP),N
B	m+0(FP),M
A	l3+20(FP),R
a5:C	4(G),K;A	D,(F)(K*1);L	D,D;Z	a6;L	H,H;X	a7;a6:C	44(J),R;A(F)(R*1),J;B	M,D;A$2,G;A$8458829,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn26098(SB)
B	m+0(FP),D
I	40(D),$0;V	ae;B	32(D),F;A	68a,J;L	J,J
A	l1+12(FP),G
A	J,H
A	l2+16(FP),N
B	D,M
A	l3+20(FP),R
A	l0+8(FP),J
a7:Z	a8;A$2147418101,D;B	F,K;U	F,F;DIVL	H;I	D,$128;AH	a9;a8:y$7,H;A	H,56a;B	M,D;A	H,J;B D,(f);A J,8a;S ·gcasmFwdFn26112(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;V	aa
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
B	m+0(FP),M
A	l3+20(FP),R
B	F,K;a9:U	D,D;X	ac;aa:A	56a,N;L	N,N;Z	ab;A	D,52a;B	F,88a;A	D,J;B	G,D;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);A	52a,D
B	m+0(FP),G
B	88a,F;ab:
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
B	m+0(FP),M
A	l3+20(FP),R
B	F,K;ac:A	G,F;A	D,(K)(F*1);L	D,D;V	ad;B	F,72a;C	44(J),F;A(K)(F*1),J;B	M,D;A$2,G;A$8543069,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn26098(SB)
B	m+0(FP),F
I	40(F),$0;V	ae;B	32(F),K;B	72a,F
A	l2+16(FP),N
A	l3+20(FP),R
ad:L	N,N;A$0,D;Ag	N,D;L	R,R;A$0,G;Ag	R,G;U	J,J;A$68,H;X	ag;ae:
d
af:A	R,O;y$7,O;C(O)(M*1),H;v	J;A	N,G;ag:I	J,D;Z	aj;A	G,N;A	H,M;X	ai;ah:A(K)(F*1),O;W	H,O;A	O,O;A$-1,(K)(O*1);u$-128,H;AK	G;ai:L	G,G;V	ah;X	af;aj:
d

TEXT ·Fn29190(SB),$0-24
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),D;C	8(H),F;B$0,(D)(F*1);A	H,M;A$0,(D)(M*1);L	N,N;A$0,R;Ag	N,R;U	N,N;AI	X0,X0;X	a1;a0:W$32,G;v	N;a1:I	N,R;Z	a2;A	J,K;n	D,K;C	16(J),O;r(D)(O*1),X1;A	G,O;r(D)(O*1),X2;C	8(G),O;A	O,O;r(D)(O*1),X3;C	24(J),O;r(D)(O*1),X4;C	16(G),O;A	O,O;n	D,O;C	8(J),T;n	D,T;C	32(J),Y;r(D)(Y*1),X5;C	40(J),Y;r(D)(Y*1),X6;C	24(G),Y;A	Y,Y;n	D,Y;AM	X2,X1;AM	X3,X4;AG	X1,X4;AG(K),X4;BA(O),X4;AM	X2,X5;AM	X3,X6;AG	X5,X6;AG(T),X6;BA(Y),X6;AM	X4,X4;AM	X6,X6;AG	X6,X4;r	·gcf64_3ff9000000000000(SB),X1;AB	X4,X1;z	a0;A(D)(M*1),K;C	1(K),O;A	O,(D)(M*1);C	16(H),O;AG	X4,X0;r	X0,(D)(F*1);A(D)(O*1),O;C(O)(K*4),K;A	K,K;A	N,(D)(K*1);X	a0;a2:
d

TEXT ·Fn29257(SB),$0-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),D;A	J,F;A(D)(F*1),H;C	2(G),N;n	D,N;AD(N),N;C	7(N),M;AU$3,M;C	8(J),R;A	G,G;n	D,G;C	4(J),K;AU$3,N;W$12,J;I	M,$-1024;A$-1024,O;BB	O,M;W$-1023,M;I	H,M;Ag	H,M;A	M,(D)(F*1);A(R)(D*1),F;AD(G),G;C	7(G),H;AU$3,H;AU$3,G;I	H,$-1024;BB	O,H;W$-1023,H;I	F,H;Ag	F,H;A	H,(D)(R*1);A(K)(D*1),F;I	N,$1024;A$1024,R;BJ	R,N;W$1023,N;I	F,N;As	F,N;I	M,N;Ag	M,N;A	N,(D)(K*1);A(J)(D*1),F;I	G,$1024;BJ	R,G;W$1023,G;I	F,G;As	F,G;I	H,G;Ag	H,G;A	G,(D)(J*1)
d

TEXT ·Fn29280(SB),$24-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-16(H),N;A	N,80(D);C	8(G),N;P(F)(N*1),N;I	N,$4;V	a0;U	G,G;X	a6;a0:C	24(G),M;n	F,M;C	12(G),R;C	2(J),K;k(K)(F*1),K;A	G,O;A(F)(O*1),O;C	2(O),T;k(T)(F*1),T;u	T,K;A	K,4a;C-2(H),T;A	J,J;A	O,O;C-4(H),Y;AD	K,c;AU$15,c;U	c,K;E(M),M;B	M,8a;A(R)(F*1),R;A	4a,M;Ac	M,(F)(T*1);k(J)(F*1),J;k(O)(F*1),M;u	M,J;AD	J,M;AU$15,M;A	J,O;U	M,J;Ac	O,(F)(Y*1);u	c,K;u	M,J;L	N,N;V	a3;C-4(H),J;C	16(G),N;A	N,N;A(N)(F*1),N;A	J,J;n	F,J;AD(J),J;C(N)(J*4),N;A	N,N;A(N)(F*1),N;L	J,J;Z	a1;A$8,J;X	a2;a1:U	J,J;a2:AS(F)(T*1),M;AD(M),M;W	R,J;W$20,G;A(G)(F*1),G;C(G)(M*4),G;A	G,G;L	M,M;Aq	R8B;P	R8B,M;C(J)(M*4),J;A	J,J;W(F)(J*1),N;W(F)(G*1),N;E	N,G;B	8a,F;At	F,G;n$8192,G;Am$14,G;X	a6;a3:I	N,$1;V	a4;AD	K,F;AD	J,J;C(J)(F*1),G;AU$2,G;X	a6;a4:I	N,$3;V	a5;AD	K,F;AD	J,J;C(J)(F*1),G;AU$3,G;X	a6;a5:U	G,G;a6:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn293(SB),$80-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,M;u	N,H;I	H,$65536;AJ	a0;S Hp10(SB);X	ap;a0:
B	D,m+0(FP)
B	32(D),H;C-32(M),N;A	N,80(D);C	28(J),N;A(H)(N*1),N;L	N,N;V	a2;C	16(J),N;A(N)(H*1),J;C	20(J),M;A(M)(H*1),M;W$56,M;n	M,H;E(H),H;B	64(D),M;g	M,H;z	ao;B	56(D),M;w$4,H;B(M)(H*1),R;B	8(M)(H*1),F;B	Ty1(SB),H;g	R,H;V	an;A	N,68a;A	J,56a;B(F),G;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a3;A	D,60a;A	56a,J;W$-32,J;A	D,F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn288(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;Z	a1;B	32(F),H;A	60a,M;C	20(M),R;A(R)(H*1),R;L	R,R;Z	a4;C	16(M),K;A(K)(H*1),K;U	D,D;X	a6;a1:B	F,D;U	J,J;A$8522407,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;X	a4;a2:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	a3;B	G,F;X	a4;a3:
d
a4:W$32,80(F)
d
a5:AK	R;A	O,K;a6:C	8(M),O;P(O)(H*1),O;AE$2,O;AF	a7;C	16(K),O;X	a8;a7:C	24(K),T;A(T)(H*1),D;C	32(K),O;a8:L	D,D;Z	am;C	8(K),T;P(T)(H*1),T;L	T,T;Z	am;I	T,$10;Z	am;C	16(D),T;A(T)(H*1),T;C-3(T),Y;I	Y,$4;AR	ae;I	T,$3;V	aa;C	20(D),T;k(H)(T*1),T;C	22(D),Y;A	Y,Y;P(Y)(H*1),Y;U$28261,T;U$100,Y;AC	T,Y;L	Y,Y;Z	a9;U	T,T;X	al;a9:A$1,T;X	al;aa:I	T,$5;V	ac;C	20(D),T;A(H)(T*1),T;C	24(D),Y;A	Y,Y;P(Y)(H*1),Y;U$1918989427,T;U$116,Y;AC	T,Y;L	Y,Y;Z	ab;U	T,T;X	al;ab:A$1,T;X	al;ac:I	T,$7;V	ak;C	20(D),T;A(H)(T*1),T;C	23(D),Y;A	Y,Y;A(H)(Y*1),Y;U$1920103779,T;U$1953391986,Y;AC	T,Y;L	Y,Y;Z	ad;U	T,T;X	al;ad:A$1,T;X	al;ae:I	Y,$8;AR	ai;I	T,$8;V	ag;C	20(D),T;B(H)(T*1),T;B$7809653462537629289,Y;g	T,Y;Z	af;U	T,T;X	al;af:A$1,T;X	al;ag:I	T,$11;V	ak;C	20(D),T;B(H)(T*1),T;C	23(D),Y;A	Y,Y;B(H)(Y*1),Y;B$7954890152741135730,c;BH	c,T;B$8315161612809040501,c;BH	c,Y;BG	T,Y;AY	Y,Y;Z	ah;U	T,T;X	al;ah:A$1,T;X	al;ai:I	T,$16;V	aj;C	20(D),T;B(H)(T*1),T;C	28(D),Y;A	Y,Y;B(H)(Y*1),Y;B$6874010861743337065,c;BH	c,T;B$7310575178854198885,c;BH	c,Y;BG	T,Y;AY	Y,Y;AQ	R12B;P	R12B,T;X	al;aj:I	T,$18;V	ak;C	20(D),T;B(H)(T*1),T;C	28(D),Y;A	Y,Y;B(H)(Y*1),Y;C	36(D),c;A	c,c;k(H)(c*1),c;B	F,G;B$6874010861743337065,F;BH	F,T;B$7017839073089909875,F;BH	F,Y;BG	T,Y;BH$25972,c;BG	Y,c;AY	c,c;AQ	R12B;P	R12B,T;B	G,F;X	al;ak:U	T,T;al:L	T,T;V	am;A	D,52a;A	O,64a;A	R,48a;A	68a,M;A(H)(M*1),J;A	D,G;A	K,N;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn208(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),H;A	52a,D
B	m+0(FP),F
A	60a,M;A	48a,R;A	64a,O;am:I	R,$1;V	a5;X	a4;an:B	R,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ao:S	Tbnd(SB);ap:X	ap

TEXT ·Fn29345(SB),$112-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),F;A	80(D),R;C-16(R),T;A	T,80(D);B	·_consts+1280(SB),T;W	G,T;A(F)(T*1),T;A(T)(F*1),T;C-12(R),Y;A$0,(F)(Y*1);C	75(T),c;P(F)(c*1),c;L	c,c;Z	a0;B	·_consts+1288(SB),c;W	G,c;A(c)(F*1),c;X	a1;a0:U	c,c;a1:
B	D,m+0(FP)
A	R,80a;A	T,88a;A	Y,92a;C	68(T),K;A	K,O;A	c,(F)(O*1);I	M,$24;Z	a2;C-19(M),c;P	R15B,c;I	c,$3;AO	a3;E	M,F;B	F,96a;A	G,M;B	F,G;A$19398656,O;l	G,O;j$1,O;A	O,84a;C-8(R),F;C-12(R),T;A	M,G;A	H,M;A	F,R;A	K,H;A	T,K;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;A K,32a;A O,36a;S ·gcasmFwdFn29346(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),J;B	96a,G;A$77594624,H;l	G,H;j$4,H;A	80a,N;C(H)(N*1),H;C-8(H),H;A	H,H;A(H)(J*1),H;A	84a,M;A	88a,R;C(R)(M*4),M;C	8(M),M;A	M,M;A	H,(J)(M*1);B	F,D;A	N,R;A	92a,Y;B	J,F;X	a3;a2:C-8(R),F;C-12(R),T;A	H,M;A	F,R;A$2,O;A	K,H;A	T,K;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;A K,32a;A O,36a;S ·gcasmFwdFn29346(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),G;A	80a,J;C-8(J),H;B(G)(H*1),H;A	88a,N;W$8,N;B	H,(G)(N*1);B	F,D;A	J,R;A	92a,Y;B	G,F;a3:A(F)(Y*1),G;A	R,80(D);A	G,D
A D,r0+32(FP)
d
a4:U	D,D
A D,r0+32(FP)
d

TEXT ·Fn29455(SB),$72-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
E l6+32(FP),K
B	32(D),F;C	64(J),O;r(F)(O*1),X0;C	160(J),T;r(F)(T*1),X1;C	72(M),T;C	80(M),Y;C	88(M),c;AS(c)(F*1),H;AM	X0,X1;B	X1,N;BE$63,N;B	N,X2;r	X1,(F)(T*1);r(F)(Y*1),X3;AG	X1,X3;r	X3,(F)(Y*1);AG(H),X2;r	X2,(F)(c*1);r	·gcf64_3fa999999999999a(SB),X1;AB	X1,X0;z	a2;C	136(J),H;r(F)(H*1),X1;C	128(J),H;r(F)(H*1),X2;AI	X3,X3;Af	R,X3;AM	X1,X3;B	X1,H;BE$63,H;B	H,X1;B	X2,H;BE$63,H;B	H,X2;r	·gcf64_3eb0c6f7a0b5ed8d(SB),X4;AG	X4,X2;Aw	X2,X1;AB	X1,X3;AO	a0;AV	X3,X1;a0:C	120(J),H;r(F)(H*1),X2;C	112(J),H;r(F)(H*1),X3;AI	X5,X5;Af	K,X5;AM	X2,X5;B	X2,H;BE$63,H;B	H,X2;B	X3,H;BE$63,H;B	H,X3;AG	X4,X3;Aw	X3,X2;AB	X2,X5;AO	a1;AV	X5,X2;a1:C	32(M),H;AS(H)(F*1),N;AM	X0,X1;AM	X0,X2;AG(N),X2;AG	X2,X1;r	X1,(F)(H*1);X	a3;a2:r	·gcf64_3eb0c6f7a0b5ed8d(SB),X4;a3:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l4+24(FP)
A	O,52a;C	40(J),H;r(F)(H*1),X0;C	96(M),H;AS(H)(F*1),N;C	72(J),R;C	104(M),K;AS(K)(F*1),T;C	168(J),Y;C	112(M),c;AS(F)(c*1),O;C	24(J),D;C	120(M),G;AS(F)(G*1),M;W$192,J;AG(N),X0;r	X0,(F)(H*1);r(F)(R*1),X0;AG(T),X0;r	X0,(F)(K*1);r(F)(Y*1),X0;AG(O),X0;r	X0,(F)(c*1);r(F)(D*1),X0;AG(M),X0;r	X0,(F)(G*1);r(F)(J*1),X0;B	X0,G;BE$63,G;B	G,X1;AB	X4,X1;z	a4
A	l4+24(FP),G
C	136(G),H;v(F)(H*1);C	128(G),H;r(F)(H*1),X1;AG	X0,X1;r	X1,(F)(H*1);X	a5;a4:
A	l4+24(FP),G
a5:
A	l1+12(FP),H
L	H,H;V	ab;C	56(G),H;A	H,48a;r(F)(H*1),X0;W$64,G;r	X0,(F)(G*1)
B	m+0(FP),D
A	l0+8(FP),J
B D,(f);A J,8a;S ·gcasmFwdFn29425(SB);r 16a,X0
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),J
C	56(J),F;r(G)(F*1),X1;A	52a,H;AS(G)(H*1),N;BA(N),X1;r	·gcf64_3fe0000000000000(SB),X2;AM	X1,X2;r	·gcf64_3ff0000000000000(SB),X1;AB	X1,X2;z	a6;r	·gcf64_3ff0000000000000(SB),X2;X	a7;a6:AI	X3,X3;AB	X2,X3;z	a7;AI	X2,X2;a7:BA	X0,X1;AM	X2,X1;AG	X0,X1;AB	X1,X2;AO	a8;AV	X1,X2;a8:A	48a,N;r	X2,(G)(N*1)
A	l4+24(FP),N
C	40(N),M;r(G)(M*1),X0
A	l2+16(FP),R
A	l3+20(FP),K
W	K,R;AM	X0,X2;r	X2,(G)(M*1);I	R,$3;Al	ab;A	F,48a;C	48(N),F;A	F,44a;r(G)(F*1),X0;r	X0,56a;B D,(f);A J,8a;S ·gcasmFwdFn29425(SB);r 16a,X0
B	m+0(FP),G
B	32(G),G;A	48a,F;r(G)(F*1),X1;A	52a,F;n	G,F;BA(F),X1;AB	X0,X1;AO	a9;AV	X1,X0;a9:r	56a,X1;AB	X1,X0;AO	aa;AV	X0,X1;aa:A	44a,D;r	X1,(G)(D*1);ab:
d

TEXT ·Fn29514(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;B	F,48a;B	·_consts+1304(SB),H;W	J,H;A(F)(H*1),H;L	H,H;V	a2;A	J,H;B	·_consts+1312(SB),N;W(F)(H*1),N;A	N,H;B(F)(H*1),D;A$4294967295,H;g	D,H;AT	a0;A$2147483647,G;X	a1;a0:A$2,J;B D,(f);B J,8a;S ·gcasmH250(SB);B 16a,D;Ad	D,D;E	D,G;B	48a,F
A	l0+8(FP),J
a1:B	·_consts+1320(SB),H;W	J,H;A(F)(H*1),H;I	H,$2;Al	ai;g	G,$536870910;AR	ai;I	H,$3;A$3,N;BI	N,H;AK	H;A	H,H;B	G,D;B	H,G;w	G,D;B	D,G;X	ai;a2:B	·_consts+1328(SB),G;W	J,G;r(F)(G*1),X0;AV	X0,X1;AG	X0,X0;r	·gcf64_c030000000000000(SB),X2;AG	X0,X2;B	X2,G;B	G,H;Am$52,G;j$2047,G;I	G,$1074;AO	a6;I	G,$1021;AO	a3;AI	X0,X0;AM	X2,X0;X	a7;a3:B	H,G;BE$63,H;B	H,X0;r	·gcf64_4330000000000000(SB),X2;AG	X0,X2;r	·gcf64_c330000000000000(SB),X3;AG	X2,X3;BA	X0,X3;r	·gcf64_3fe0000000000000(SB),X2;AB	X2,X3;z	a4;AG	X0,X3;r	·gcf64_bff0000000000000(SB),X0;AG	X3,X0;X	a5;a4:AG	X3,X0;r	·gcf64_bfe0000000000000(SB),X4;AB	X3,X4;AH	a5;r	·gcf64_3ff0000000000000(SB),X3;AG	X3,X0;a5:AY	G,G;AJ	a7;B	X0,G;BTCQ$63,G;B	G,X0;X	a7;a6:AV	X2,X0;r	·gcf64_3fe0000000000000(SB),X2;a7:AB	X0,X0;V	a8;JPC	a9;a8:U	G,G;X	ac;a9:r	·gcf64_c1e0000000000000(SB),X2;AB	X0,X2;AH	aa;A$-2147483648,G;X	ac;aa:r	·gcf64_41e0000000000000(SB),X3;AB	X3,X0;AH	ab;A$2147483647,G;X	ac;ab:Au	X0,G;ac:B	·_consts+1336(SB),H;W	J,H;B	·_consts+1344(SB),N;W	J,N;A(F)(N*1),N;r	·gcf64_3fe0000000000000(SB),X0;AM	X1,X0;AI	X1,X1;Af	N,X1;n	F,H;I	G,$32;A$32,M;BB	M,G;AB	X1,X0;z	ah;Ah	N,G;AI	X1,X1;Af	G,X1;Aw	X0,X1;AB	X1,X1;V	ad;JPC	ae;ad:U	G,G;X	ah;ae:r	·gcf64_c1e0000000000000(SB),X0;AB	X1,X0;AH	af;A$-2147483648,G;X	ah;af:r	·gcf64_41e0000000000000(SB),X0;AB	X0,X1;AH	ag;A$2147483647,G;X	ah;ag:Au	X1,G;ah:E(H),H;C	16(G),N;E	N,G;At	H,G;BN$4,G;ai:B	·_consts+1352(SB),H;W	J,H;A(F)(H*1),H;L	H,H;Z	aj;B	G,40a;B	·_consts+1336(SB),G;W	J,G;n	F,G;E(G),D;A	H,G;At	G,D;A$100,J;B D,(f);B J,8a;S ·gcasmH250(SB);B 16a,D;B	40a,G;g	D,G;CMOVQGT	G,D;B	48a,F
A	l0+8(FP),J
B	D,G;aj:B	·_consts+1360(SB),H;W	H,J;n	J,F;E(F),D;g	G,D;CMOVQLT	G,D
A D,r0+16(FP)
d

TEXT ·Fn29533(SB),$24-32
Q
B m+0(FP),D
B l0+8(FP),J
E l1+16(FP),G
E l2+20(FP),N
E l3+24(FP),H
E l4+28(FP),M
B	32(D),F;AY	J,J;V	a0;U	D,D;U	N,N;X	a2;a0:C	10(G),R;B	J,K;BN$1,J;A	N,N;At	N,N;A	R,R;A	G,D;B	R,G;w	G,N;n	N,J;A	D,G;B	J,D;B	F,J;U	F,F;DIVQ	K;g	D,$245727;AH	a1;A$245727,D;a1:
A	H,l3+24(FP)
A	M,l4+28(FP)
B	D,F;l$2,D;W$8,D;B	·_consts+1368(SB),N;B	·_consts+1376(SB),R;B	·_consts+1384(SB),O;B	·_consts+1392(SB),T;B	·_consts+1400(SB),Y;E	G,c;A	D,G;AS(G)(G*1),G;AS	1(G),G;BSRQ	G,G;n$-32,G;NEGQ	G;B	G,8a;C-28(G),H;An	H;A	H,4a;y$5,H;A	4a,M;E	M,M;B	M,G;l	G,D;j$7,D;y$2,D;AC	D,H;C(N)(H*1),D;A(D)(J*1),D;u	D,F;y$10,F;B	8a,D;W$-30,D;An	D;E	D,G;AU	G,F;C-1024(F),D;An	D;C(R)(H*1),N;A(N)(J*1),N;C(O)(H*1),M;A(M)(J*1),M;C(T)(H*1),R;A(R)(J*1),R;W	Y,H;A(H)(J*1),H;Ah	D,N;Ah	F,M;W	M,N;AU$10,N;B	c,G;y	G,N;E	N,N;INCQ	N;Ah	D,R;Ah	F,H;C(H)(R*1),D;AU$10,D;E	D,D;At	K,D;n$512,D;AU$1,N;BN$10,D;B	J,F
A	l3+24(FP),H
A	l4+28(FP),M
a2:A	M,G;B	D,(F)(G*1);A	H,D;A	N,(F)(D*1)
d

TEXT ·Fn29550(SB),$144-44
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B l4+24(FP),M
E l5+32(FP),R
B	32(D),F;A	80(D),T;C-16(T),Y;A	Y,80(D);B	·_consts+1408(SB),Y;W	J,Y;A(Y)(F*1),Y;W$63,Y;P(Y)(F*1),Y;L	Y,Y;Z	a0;A$384636,K;X	a1;a0:A$384628,K;a1:C(K)(J*1),Y;A	Y,Y;A(Y)(F*1),Y;L	Y,Y;Z	ab
A	G,l1+12(FP)
A	H,l3+20(FP)
B	M,l4+24(FP)
A	R,l5+32(FP)
A	T,128a;A	Y,124a;C	24(N),c;A(c)(F*1),c;C	20(N),K;A(K)(F*1),K;W	K,K;C(K)(H*4),K;C(K)(c*1),c;C	24791040(c),c;A	c,c;P(c)(F*1),K;B	·_consts+1416(SB),c;W	K,c;B	·_consts+1424(SB),O;W	K,O;B	·_consts+1432(SB),R;W	G,R;A(R)(F*1),R;P(c)(F*1),c;P(O)(F*1),O;A	O,132a;C-4(T),Y;C-8(T),M;L	R,R;Al	a2;B	·_consts+1440(SB),R;W	G,R;A(F)(R*1),R;L	R,R;Al	a4;A	M,M;A	O,(F)(M*1);A	Y,Y;A	c,(F)(Y*1);X	a6;a2:C	248(G),H;A	H,H;n	F,H;E(H),H;B	H,G;A$1,T;y	G,T;AU$1,T;u	R,T;AU	G,T;A	O,G;u	T,G;B	·_consts+1440(SB),T;A	Y,H
A	l1+12(FP),Y
W	Y,T;A(F)(T*1),T;I	O,G;A	O,R;BD	G,R;L	G,G;B	F,G;A$0,F;BJ	R,F;L	T,T;Al	a3;A	c,R;X	a5;a3:A	H,Y;A	T,R;A	F,O;B	G,F
A	l3+20(FP),H
A	128a,T
A	l1+12(FP),G
a4:C	244(G),H;A	H,H;n	F,H;E(H),H;B	H,G;A$1,T;y	G,T;AU$1,T;u	R,T;AU	G,T;A	c,G;u	T,c;I	G,c;A	G,T;BD	c,G;L	c,c;A$0,c;BJ	G,c;B	F,G;A	Y,H;A	T,R
A	l1+12(FP),Y
A	O,F;A	132a,O;a5:A	H,T;A	c,(G)(T*1);A	M,T;A	F,(G)(T*1);B	G,F;A	128a,T;A	R,c;A	Y,G;a6:
B	D,m+0(FP)
C	24(G),Y;A(Y)(F*1),Y;C	40(G),H;A(H)(F*1),H;C	28(N),M;A(M)(F*1),M;W$44,N;A(N)(F*1),R;C-8(T),N;A(N)(F*1),N;W$-4,T;A(T)(F*1),F;A	c,64a;A	N,68a;A	F,72a;A	Y,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;A K,32a;A O,36a;A 64a,T;A T,40a;A 68a,T;A T,44a;A 72a,T;A T,48a;S ·gcasmFwdFn29554(SB);E 56a,D
B	m+0(FP),F
I	40(F),$0;V	aa;B	32(F),J;B	·_consts+1296(SB),H
A	l1+12(FP),N
W	N,H;B	·_consts+1448(SB),M;W	N,M;A(M)(J*1),M;B	·_consts+1456(SB),R
A	l3+20(FP),K
W	K,R;P(R)(J*1),R;W$7,R;E	R,G;y	G,M;A	M,M;n	J,H
B	l4+24(FP),R
g	R,M;AR	a7;A	124a,M;A$4,G;X	a9;a7:B	·_consts+1464(SB),G;W	N,G;A(G)(J*1),G;B	·_consts+1472(SB),N;A	124a,M;C(N)(M*4),N;A	N,N;A(J)(N*1),N;I	N,G;AT	a8;A$4,G;X	a9;a8:B	·_consts+1480(SB),G;C(G)(M*4),G;A	G,G;A(G)(J*1),G;y$2,G;E	G,G;a9:E(H),H;B	·_consts+1488(SB),N;C(N)(M*4),N;A	N,N;n	N,J;E(J),J;At	R,G;At	J,G;BN$6,G;A	D,J;w$11,J
A	l5+32(FP),N
E	N,N;At	H,N;AS	256(N),H;BN$9,H;n	H,J;B$9223372036854775807,H;g	R,H;AQ	SIB;P	SIB,H;g	G,J;SETGE	CL;P	CL,G;AC	G,H;B	F,D;A	128a,T;X	ac;aa:U	D,D
A D,r0+40(FP)
d
ab:A$1,H;ac:A	T,80(D);A	H,D
A D,r0+40(FP)
d

TEXT ·Fn29621(SB),$0-40
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
E l6+32(FP),K
E l7+36(FP),O
B	32(D),D;B	·_consts+1432(SB),F;W	J,F;A(F)(D*1),F;L	F,F;Al	a0;L	R,R;Z	a3;B	·_consts+1440(SB),F;W	J,F;A(D)(F*1),F;L	F,F;AJ	a3;X	a1;a0:L	R,R;Z	a3;B	·_consts+1504(SB),R;W	N,R;P(R)(D*1),R;Ak$1336,G,T;C(J)(T*1),T;C	248(T),T;A	T,T;n	D,T;E(T),T;A	G,Y;B	T,G;A$1,c;y	G,c;AU$1,c;u	F,c;AU	G,c;u	c,R;B	·_consts+1440(SB),F;W	J,F;A(D)(F*1),F;I	M,R;Ag	R,M;L	R,R;A$0,R;BJ	M,R;L	F,F;AJ	a2;A	Y,G;A	R,M;a1:B	·_consts+1496(SB),R;W	R,N;P(N)(D*1),N;Ak$1336,G,R;C(J)(R*1),J;C	244(J),J;A	J,J;n	D,J;E(J),G;A$1,J;y	G,J;AU$1,J;u	F,J;AU	G,J;u	J,N;I	H,N;Ag	N,H;L	N,N;A$0,F;BJ	H,F;A	F,H;A	M,R;a2:A	K,G;A	H,(D)(G*1);A	O,G;A	R,(D)(G*1)
d
a3:A	O,G;A	M,(D)(G*1);A	K,G;A	H,(D)(G*1)
d

TEXT ·Fn29680(SB),$0-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),D;B	·_consts+1512(SB),G;W	J,G;B	·_consts+1320(SB),F;W	J,F;A(F)(D*1),F;B	·_consts+1520(SB),H;W	J,H;A(H)(D*1),H;B	·_consts+1528(SB),N;W	J,N;A(N)(D*1),N;Ah	H,F;Ak$13568,F,F;W(D)(G*1),F;Ak$13568,N,G;C(F)(G*1),H;B	·_consts+1360(SB),M;W	J,M;A(M)(D*1),M;C(F)(G*1),R;C	532(R),R;A	R,R;A	M,(D)(R*1);B	·_consts+1328(SB),M;W	M,J;r(D)(J*1),X0;B	·_consts+1536(SB),J;W	H,J;A(J)(D*1),J;B	·_consts+1544(SB),M;W	H,M;AI	X1,X1;Af	J,X1;AV	X0,X2;Aw	X1,X0;r	X0,(D)(M*1);B	·_consts+1552(SB),J;W	H,J;B(D)(J*1),J;AI	X1,X1;AN	J,X1;Aw	X0,X1;B	X1,M;B	M,R;Am$52,M;j$2047,M;I	M,$1074;AO	a4;I	M,$1021;AO	a0;AI	X3,X3;AM	X3,X1;X	a6;a0:B	R,M;BE$63,R;B	R,X1;r	·gcf64_4330000000000000(SB),X3;AG	X1,X3;r	·gcf64_c330000000000000(SB),X4;AG	X4,X3;BA	X1,X3;r	·gcf64_3fe0000000000000(SB),X5;AB	X5,X3;z	a1;AG	X1,X3;r	·gcf64_bff0000000000000(SB),X1;AG	X1,X3;X	a3;a1:AG	X3,X1;r	·gcf64_bfe0000000000000(SB),X6;AB	X3,X6;AH	a2;r	·gcf64_3ff0000000000000(SB),X3;AG	X3,X1;AV	X1,X3;r	·gcf64_bff0000000000000(SB),X1;X	a3;a2:AV	X1,X3;r	·gcf64_bff0000000000000(SB),X1;a3:AY	M,M;AJ	a5;B	X3,M;BTCQ$63,M;B	M,X3;X	a5;a4:r	·gcf64_c330000000000000(SB),X4;r	·gcf64_3fe0000000000000(SB),X5;AV	X1,X3;r	·gcf64_bff0000000000000(SB),X1;a5:AV	X3,X1;AI	X3,X3;a6:r	·gcf64_41dfffffffc00000(SB),X4;AB	X4,X1;AH	a7;r	·gcf64_41dfffffffc00000(SB),X4;X	a8;a7:AV	X1,X4;a8:AB	X4,X4;V	a9;JPC	aa;a9:U	M,M;X	ad;aa:r	·gcf64_c1e0000000000000(SB),X5;AB	X4,X5;AH	ab;A$-2147483648,M;X	ad;ab:r	·gcf64_41e0000000000000(SB),X6;AB	X6,X4;AH	ac;A$2147483647,M;X	ad;ac:Au	X4,M;ad:C(F)(G*1),R;C	524(R),R;A	R,R;A	M,(D)(R*1);L	N,N;V	ae;A	M,G;X	au;ae:C(F)(G*1),N;C-96(N),N;A	N,N;A(N)(D*1),N;AI	X4,X4;Af	N,X4;Aw	X4,X2;AB	X2,X0;z	ap;C(F)(G*1),G;C-88(G),G;A	G,G;B(D)(G*1),G;BF	G,J;AI	X1,X1;AN	J,X1;BA	X2,X0;Aw	X0,X1;B	X1,G;B	G,F;Am$52,G;j$2047,G;I	G,$1074;AO	ai;I	G,$1021;AO	af;AM	X3,X1;X	ak;af:B	F,G;BE$63,F;B	F,X0;r	·gcf64_4330000000000000(SB),X1;AG	X0,X1;r	·gcf64_c330000000000000(SB),X2;AG	X2,X1;BA	X0,X1;r	·gcf64_3fe0000000000000(SB),X2;AB	X2,X1;z	ag;AG	X0,X1;r	·gcf64_bff0000000000000(SB),X0;AG	X1,X0;X	ah;ag:AG	X1,X0;r	·gcf64_bfe0000000000000(SB),X2;AB	X1,X2;AH	ah;r	·gcf64_3ff0000000000000(SB),X1;AG	X1,X0;ah:AY	G,G;AJ	aj;B	X0,G;BTCQ$63,G;B	G,X0;X	aj;ai:AV	X1,X0;aj:AV	X0,X1;ak:AB	X1,X1;V	al;JPC	am;al:U	G,G;X	au;am:r	·gcf64_c1e0000000000000(SB),X0;AB	X1,X0;AH	an;A$-2147483648,G;X	au;an:r	·gcf64_41e0000000000000(SB),X0;AB	X0,X1;AH	ao;A$2147483647,G;X	au;ao:Au	X1,G;X	au;ap:AB	X1,X1;V	aq;JPC	ar;aq:U	G,G;X	au;ar:r	·gcf64_c1e0000000000000(SB),X0;AB	X1,X0;AH	as;A$-2147483648,G;X	au;as:r	·gcf64_41e0000000000000(SB),X0;AB	X0,X1;AH	at;A$2147483647,G;X	au;at:Au	X1,G;au:B	·_consts+1560(SB),F;W	H,F;A	G,(D)(F*1)
d

TEXT ·Fn30153(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),D;C	20(J),F;B$0,(D)(F*1);A	J,F;B$0,(D)(F*1);C	12(J),H;A	N,(D)(H*1);L	N,N;V	a0;U	H,H;X	a4;a0:A	G,H;P(D)(H*1),H;I	N,$1;Z	a4;C	1(G),M;P(M)(D*1),M;w$8,M;BG	H,M;I	N,$2;V	a1;B	M,H;X	a4;a1:C	2(G),H;P(H)(D*1),H;w$16,H;BG	M,H;I	N,$3;Z	a4;C	3(G),M;P(M)(D*1),M;w$24,M;BG	H,M;I	N,$4;V	a2;B	M,H;X	a4;a2:C	4(G),H;P(H)(D*1),H;w$32,H;BG	M,H;I	N,$5;Z	a4;C	5(G),M;P(M)(D*1),M;w$40,M;BG	H,M;I	N,$6;V	a3;B	M,H;X	a4;a3:C	6(G),H;P(H)(D*1),H;w$48,H;BG	M,H;I	N,$7;Z	a4;C	7(G),M;P(M)(D*1),M;w$56,M;BG	M,H;a4:B	H,(D)(F*1);C	8(J),F;A	G,(D)(F*1);C	16(J),G;I	N,$8;A$8,F;BI	F,N;A	N,(D)(G*1)
d

TEXT ·Fn30688(SB),$96-24
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
AZ	AL,(D);L	H,H;AT	a0;B	32(D),F;C	112(J),M;A(M)(F*1),M;L	M,M;Z	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	M,60a;C	460(J),R;A(R)(F*1),R;W$28,R;A(R)(F*1),R;A	R,52a;U	K,K;X	a2;a0:
d
a1:
A	l1+12(FP),G
A	l2+16(FP),N
A	M,K;A	60a,M;a2:A	K,68a;C(N)(K*4),O;A	O,O;C(G)(K*4),T;A	T,T;A(F)(O*1),O;A(F)(T*1),T;A	M,Y;X	a4;a3:AK	M;W$3,T;v	O
A	l1+12(FP),G
A	l2+16(FP),N
A	60a,Y;a4:A	T,c;P(F)(c*1),c;l$3,c;C(R)(c*4),Y;A	Y,Y;C	1(T),G;A	G,G;P(F)(G*1),G;l$2,G;A	G,76a;C	2(T),N;A	N,N;P(F)(N*1),N;l$3,N;y$6,G;W(F)(Y*1),G;C(G)(N*2),Y;A	Y,Y;k(F)(Y*1),G;L	G,G;V	a5;B	Y,80a;A	M,56a;A	O,64a;A	T,72a;A	c,G;A	N,H;A	76a,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn30693(SB)
B	m+0(FP),D
B	32(D),F;B	80a,M;P(M)(F*1),G
A	l0+8(FP),J
A	l3+20(FP),H
A	56a,M;A	52a,R;A	68a,K;A	64a,O;A	72a,T;a5:C-1(G),Y;A	O,c;t	R13B,(F)(c*1);I	M,$1;V	a3;C	1(K),M;I	H,M;V	a1;X	a0

TEXT ·Fn30695(SB),$96-24
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
AZ	AL,(D);L	H,H;AT	a0;B	32(D),F;C	112(J),M;A(M)(F*1),M;L	M,M;Z	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	M,60a;C	460(J),R;A(R)(F*1),R;W$28,R;A(R)(F*1),R;A	R,52a;U	K,K;X	a2;a0:
d
a1:
A	l1+12(FP),G
A	l2+16(FP),N
A	M,K;A	60a,M;a2:A	K,68a;C(N)(K*4),O;A	O,O;C(G)(K*4),T;A	T,T;A(F)(O*1),O;A(F)(T*1),T;A	M,Y;X	a4;a3:AK	M;W$6,T;W$2,O
A	l1+12(FP),G
A	l2+16(FP),N
A	60a,Y;a4:A	T,c;n	F,c;AD(c),c;AU$7,c;C(R)(c*4),Y;A	Y,Y;C	2(T),G;A	G,G;n	F,G;AD(G),G;A	G,76a;C	4(T),N;A	N,N;n	F,N;AD(N),N;AU$7,N;j$-64,G;W(F)(Y*1),G;C(G)(N*2),Y;A	Y,Y;k(F)(Y*1),G;L	G,G;V	a5;B	Y,80a;A	M,56a;A	O,64a;A	T,72a;A	76a,F;AU$6,F;A	c,G;A	N,H;A	F,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn30700(SB)
B	m+0(FP),D
B	32(D),F;B	80a,M;k(M)(F*1),G
A	l0+8(FP),J
A	l3+20(FP),H
A	56a,M;A	52a,R;A	68a,K;A	64a,O;A	72a,T;a5:C-1(G),Y;A	O,c;Ac	Y,(F)(c*1);I	M,$1;V	a3;C	1(K),M;I	H,M;V	a1;X	a0

TEXT ·Fn31224(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;W$16,J;A(J)(F*1),J;B	·_consts+1568(SB),H;W	J,H;A(H)(F*1),H;A	H,N;BC$16,H;U	N,H;j$-16711936,H;l$8,H;BC$24,N;U	N,H;L	H,H;Z	a0;W$8219,J;X	a3;a0:U	D,D;a1:
A D,r0+16(FP)
d
a2:AK	H;W$12,J;a3:C-11(J),N;A	N,N;A(N)(F*1),N;A	N,M;BC$16,N;U	M,N;j$-16711936,N;l$8,N;BC$24,M;U	M,N;I	G,N;AH	a5;C-7(J),M;A	M,M;A(M)(F*1),M;A	M,R;BC$16,M;U	R,M;j$-16711936,M;l$8,M;BC$24,R;U	R,M;I	G,M;z	a4;I	H,$1;V	a2;U	D,D;X	a1;a4:W$-3,J;A	J,J;A(J)(F*1),F;u	N,G;A	G,J;Aa	G;A	F,H;BC$16,F;U	H,F;j$-16711936,F;l$8,F;BC$24,H;U	H,F;W	F,J;I	G,F;A$0,D;BI	J,D;X	a1;a5:U	D,D;X	a1

TEXT ·Fn31229(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	G,G;A(F)(G*1),H;I	H,$-1;Z	a1;v	H;W$16,J;A(J)(F*1),J;C	12(J),N;A(N)(F*1),N;A	N,M;BC$16,N;U	M,N;j$-16711936,N;l$8,N;BC$24,M;U	N,M;I	M,H;AH	a0;A	M,H;a0:A	H,N;u	M,H;C	16(J),R;A(R)(F*1),R;A	R,K;BC$16,R;U	K,R;j$-16711936,R;l$8,R;BC$24,K;U	R,K;I	K,H;z	a2;C(J)(H*2),J;C	20(J),J;X	a5;a1:U	D,D
A D,r0+16(FP)
d
a2:U	D,D;a3:A	N,(F)(G*1)
A D,r0+16(FP)
d
a4:W$2,J;A	H,N;a5:C	1(J),H;A	H,H;P(H)(F*1),H;A	J,R;P(R)(F*1),R;y$8,R;AC	R,H;L	H,H;V	a7;I	N,$-1;Z	a6;A	N,H;u	M,N;v	N;v	H;I	K,N;AO	a4;A	H,N;X	a2;a6:U	D,D
A D,r0+16(FP)
d
a7:A	H,D;X	a3

TEXT ·Fn31230(SB),$64-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	20(J),H;A	H,40a;C	168(G),N;A(N)(F*1),M;I	M,H;AF	a0
A	J,l0+8(FP)
A	N,52a;A	G,J;A$8,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn30746(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
A	40a,H;A	52a,N;a0:C	16(J),M;A(M)(F*1),M;C	4(J),R;A(R)(F*1),R;A	M,K;BC$16,M;U	K,M;j$-16711936,M;l$8,M;BC$24,K;A	R,O;BC$16,R;U	O,R;j$-16711936,R;l$8,R;BC$24,O;U	R,O;U	M,K;A	K,44a;A(F)(N*1),N;I	O,$20;AH	a1;u	J,N;I	O,N;AO	a1;C-20(O),N;l$1,N;I	N,K;AF	a2;a1:A	G,J;A$8,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn30746(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l1+12(FP),G
A	40a,H;A	44a,K;a2:C	172(G),N;A(N)(F*1),N;L	N,N;Z	a4;L	K,K;V	a6;X	a4;a3:U	D,D
A D,r0+16(FP)
d
a4:U	D,D
A D,r0+16(FP)
d
a5:AK	K;W$2,H;a6:C	180(G),N;C	1(H),M;A	M,M;P(M)(F*1),M;A	H,R;P(R)(F*1),R;A(N)(F*1),N;y$8,R;AC	R,M;I	N,M;AO	a7;A	H,48a;A	K,36a;A	G,J;A$16,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn30746(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l1+12(FP),G
A	48a,H;A	36a,K;a7:I	K,$1;V	a5;X	a4

TEXT ·Fn31286(SB),$80-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),M;A	96(D),R;A	M,K;u	R,M;I	M,$65536;AJ	a0;S Hp10(SB);X	ad;a0:B	32(D),M;C-32(K),R;A	R,80(D);C	556(J),R;n	R,M;E(M),M;B	64(D),R;g	R,M;z	ac;B	56(D),R;w$4,M;B(R)(M*1),K;B	8(R)(M*1),F;B	Ty11(SB),M;g	K,M;V	ab
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(F),M;A	G,N;U	H,H;A$1330851634,G;q$-32;S	M;q$32
B	m+0(FP),M
I	40(M),$0;V	a7;L	D,D;V	a9
A	l0+8(FP),N
W$388,N;A	N,60a;B	M,D
A	l1+12(FP),J
A$25741344,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn30831(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;Z	a1;B	F,M;X	a9;a1:B	32(F),H
A	l0+8(FP),M
C	484(M),R;A$0,(H)(R*1);C	476(M),R;B$0,(H)(R*1);C	468(M),R;B$0,(H)(R*1);C	488(M),R;Ac$-1,(H)(R*1);W$388,M;k(M)(H*1),H;L	H,H;V	a2;U	D,D;X	aa;a2:B	F,D
A	l1+12(FP),J
A$25741520,G;A	60a,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn30831(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;Z	a3;B	F,M;X	a9;a3:B	32(F),H;A	60a,N;A	N,M;k(M)(H*1),H;I	H,$2;AF	a4;U	D,D;X	aa;a4:B	M,64a;B	F,D
A	l1+12(FP),J
A$25741536,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn30831(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;Z	a5;B	F,M;X	a9;a5:B	32(F),H;B	64a,M;k(M)(H*1),H;I	H,$5;AF	a6;B	F,M;U	D,D;X	a9;a6:B	F,D
A	l1+12(FP),J
A$25741568,G;A	60a,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn30831(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:U	D,D
A D,r0+16(FP)
d
a8:B	F,M;a9:B	M,F;aa:W$32,80(F)
A D,r0+16(FP)
d
ab:B	K,D;B	M,J;B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);ad:Ad	D,D;X	ad

TEXT ·Fn313(SB),$80-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,64a;C-16(H),M;A	M,80(D);C	28(J),M;A(F)(M*1),M;I	M,$1;V	a6;C	56(J),M;P(F)(M*1),M;W$48,J;A	J,68a;I	M,$4;V	a0;A	J,M;B(M)(F*1),M;C-8(H),R;B	M,(F)(R*1);X	a2;a0:
A	G,l1+12(FP)
C-8(H),G;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;V	a1;A$9,D;X	a5;a1:B	32(F),H;A	64a,R;C-8(R),K;B(K)(H*1),M;B	F,D
A	l1+12(FP),G
A	68a,J;B	H,F;A	R,H;a2:AY	M,M;Al	a4;B$307445734561825861,R;g	M,R;AH	a3;n	·_consts(SB),F;A(F),J;A$9517320,G;U	N,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;X	a8;a3:Ay$60,M,F;A	G,J;B	F,G;U	N,N;B D,(f);A J,8a;B G,16a;B N,24a;S ·gcasmFwdFn309(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;X	a8;a4:A$1,J;A$9434711,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11511(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	D,F;A$1,D;a5:A	D,G;A$1,F;A	68a,J
B	m+0(FP),D
X	a7;a6:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$1,G;U	F,F;U	J,J;a7:U	N,N;A	N,H;A	J,M;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;a8:A	64a,D;A	D,80(F)
d
a9:
d

TEXT ·Fn314(SB),$80-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,64a;C-16(H),M;A	M,80(D);C	28(J),M;A(F)(M*1),M;I	M,$1;V	a6;C	56(J),M;P(F)(M*1),M;W$48,J;A	J,68a;I	M,$4;V	a0;A	J,M;B(M)(F*1),M;C-8(H),R;B	M,(F)(R*1);X	a2;a0:
A	G,l1+12(FP)
C-8(H),G;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;V	a1;A$9,D;X	a5;a1:B	32(F),H;A	64a,R;C-8(R),K;B(K)(H*1),M;B	F,D
A	l1+12(FP),G
A	68a,J;B	H,F;A	R,H;a2:AY	M,M;Al	a4;B$5124095576030432,R;g	M,R;AH	a3;n	·_consts(SB),F;A(F),J;A$9517320,G;U	N,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;X	a8;a3:Ay$3600,M,F;A	G,J;B	F,G;U	N,N;B D,(f);A J,8a;B G,16a;B N,24a;S ·gcasmFwdFn309(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;X	a8;a4:A$1,J;A$9434711,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11511(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	D,F;A$1,D;a5:A	D,G;A$1,F;A	68a,J
B	m+0(FP),D
X	a7;a6:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$1,G;U	F,F;U	J,J;a7:U	N,N;A	N,H;A	J,M;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;a8:A	64a,D;A	D,80(F)
d
a9:
d

TEXT ·Fn3152(SB),$64-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	aa;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C-32(N),G;A	G,80(D);U	J,J;B D,(f);A J,8a;S ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G
A	l0+8(FP),F
C	28(F),H;A(G)(H*1),H;L	H,H;Z	a1;B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;X	a7;a1:W$16,F;A(F)(G*1),J;A	J,52a;W$-16,J;B D,(f);A J,8a;S ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H;A	52a,M;W$-8,M;A	M,M;A(M)(H*1),J;L	J,J;Z	a4;C	64(J),N;A(N)(H*1),N;W$8,N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	a9;B	56(D),N;w$4,H;B(N)(H*1),M;B	8(N)(H*1),F;B	Ty1(SB),H;g	M,H;V	a8;B(F),G;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a5;L	D,D;Z	a7;B	32(G),F;C	8(D),J;P(J)(F*1),H;L	H,H;Z	a7;A(J)(F*1),J;L$65280,J;Z	a3;P	BL,J;I	J,$10;V	a2;A	D,D;A(D)(F*1),D;C	17(D),J;P(J)(F*1),J;W$8,D;L	J,J;Z	a3;a2:A	D,J;A(F)(J*1),J;v(F)(J*1);a3:A	D,J;B(F)(J*1),J;W$8,D;A(D)(F*1),D
A	l1+12(FP),H
C	8(H),N;A	D,(F)(N*1);A	H,D;B	J,(F)(D*1);X	a7;a4:U	J,J;A$8641336,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:
d
a6:B	F,G;a7:W$32,80(G)
d
a8:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a9:S	Tbnd(SB);aa:X	aa

TEXT ·Fn31704(SB),$96-36
Q
B m+0(FP),D
E l0+8(FP),J
r l1+16(FP),X0
E l2+24(FP),G
E l3+28(FP),N
B	32(D),F;A	80(D),M;C-32(M),R;A	R,80(D);A	N,R;A(F)(R*1),K;L	K,K;AT	a0;U	G,G;X	a9;a0:C	136(J),K;A(K)(F*1),J;L	J,J;Z	a4
B	D,m+0(FP)
r	X0,l1+16(FP)
A	G,l2+24(FP)
A	M,64a;B	R,80a;A	J,72a;A$25885348,G;A$25866540,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn15043(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;Z	a1;B	32(F),H;X	a5;a1:B	F,D;A	72a,J;A$25885348,G;A$25882064,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn15043(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;Z	a2;B	32(F),H;X	a5;a2:B	F,D;A	72a,J;A$25885348,G;A$25880176,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn15043(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;Z	a3;B	32(F),H;X	a5;a3:B	F,D;A	72a,J;A$25885348,G;A$25894624,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn15043(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),H;L	D,D;V	a5;B	F,D;A	64a,M;B	80a,R;B	H,F;a4:A$16,(F)(R*1);U	G,G;X	a9;a5:A	64a,N;C-24(N),M;C-16(N),R;B$0,(H)(R*1);C-8(N),K;B$0,(H)(K*1);A	M,K;A$25887940,(H)(K*1);A	72a,J;A	J,K;A(H)(K*1),K;W$60,K;n	K,H;E(H),H;B	64(F),K;g	K,H;z	ab;B	56(F),K;w$4,H;B(K)(H*1),D;B	8(K)(H*1),H;B	Ty12(SB),K;g	D,K;V	aa;A	M,68a;A	R,76a;B(H),R;B	F,D
r	l1+16(FP),X0
A$1,G;A	M,N;B	H,F;q$-32;S	R;q$32
B	m+0(FP),H
I	40(H),$0;V	a7;B	32(H),G;L	D,D;V	a6;B	80a,F;A$5,(G)(F*1);B	H,D;A	68a,J;B D,(f);A J,8a;S ·gcasmFwdFn33785(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;B	G,D;A	64a,M;U	G,G;X	a9;a6:A	76a,F;r(G)(F*1),X0
A	l2+24(FP),F
A	F,F;r	X0,(G)(F*1);B	H,D;A	68a,J;B D,(f);A J,8a;S ·gcasmFwdFn33785(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	a8;a7:U	D,D
A D,r0+32(FP)
d
a8:B	G,D;A	64a,M;A$1,G;a9:A	M,80(D);A	G,D
A D,r0+32(FP)
d
aa:B	K,J;B	Ty2(SB),G;S	Tsig(SB);ab:S	Tbnd(SB);Ad	D,D

TEXT ·Fn31879(SB),$96-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;A	96(D),H;A	F,M;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	ae;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,l2+16(FP)
A	M,68a;C-64(M),F;A	F,60a;A	F,80(D);W$12,J;A	N,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn31985(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),H
A	l2+16(FP),N
A	N,M;A(M)(H*1),R;L	R,R;AR	a2;A	D,56a;B	M,80a;B	F,D;A$80,J;B D,(f);A J,8a;S ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;L	D,D;V	a4;B	32(G),H;B	80a,N;A(N)(H*1),M;L	M,M;AT	a1;A	56a,D;B	G,F;X	a2;a1:A$7,(H)(N*1);A	56a,D;B	G,F;a2:L	D,D;Z	a3;U	N,N;X	a6;a3:U	D,D;X	a9;a4:A	D,64a
A	l0+8(FP),N
W$48,N;B	G,D;A	60a,J;A	56a,G
A	l2+16(FP),H
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn32002(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),F;A	64a,J;C	12(J),H;A$0,(F)(H*1);C	4(J),H;B$0,(F)(H*1);A	J,H;B	H,72a;A$25837508,(F)(H*1);W$16,J;A	60a,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn35514(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a7;A	60a,J;B D,(f);A J,8a;S ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H;B	80a,N;A(N)(H*1),N;L	N,N;AR	a5;A	64a,N;C	8(N),M;v(H)(M*1);A	56a,D
B	m+0(FP),F
X	a6;a5:B	72a,N;A(N)(H*1),N;W$4,N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	ad;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),J;g	M,J;V	ac;B(F),G;A	64a,J;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H;A	56a,D
B	m+0(FP),F
U	N,N;a6:A	D,M;A(H)(M*1),M;W$4,M;n	M,H;E(H),H;B	64(F),M;g	M,H;z	ab;B	56(F),M;w$4,H;B(H)(M*1),R;B	8(H)(M*1),H;B	Ty4(SB),J;g	R,J;V	aa;A	N,52a;B(H),G;A	D,J;B	F,D;B	H,F;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;Z	a8;a7:U	D,D
A D,r0+24(FP)
d
a8:B	G,F;A	52a,D;a9:A	68a,G;A	G,80(F)
A D,r0+24(FP)
d
aa:B	R,D;B	Ty2(SB),G;S	Tsig(SB);ab:S	Tbnd(SB);ac:B	M,D;B	Ty2(SB),G;S	Tsig(SB);ad:S	Tbnd(SB);ae:X	ae

TEXT ·Fn31902(SB),$80-20
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),N;A	H,M;u	N,H;I	H,$65536;Al	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,52a;B	32(D),H;C-16(M),N;A	N,80(D);A	J,N;A$25838504,(H)(N*1);C	4(J),N;A(N)(H*1),R;L	R,R;Z	a3;C-4(M),K;A$-1,(H)(K*1);A	R,K;A(K)(H*1),O;C-4(M),T;A	T,T;A(T)(H*1),Y;C	1(Y),c;C	28(O),G;A(G)(H*1),G;I	G,c;AR	a0;U	O,O;X	ae;a0:A	O,O;C(Y)(Y*2),Y;y$2,Y;W(H)(O*1),Y;C	12(Y),O;X	ac;a1:S Hp10(SB);a2:Ad	D,D;X	a2;a3:A$0,(H)(N*1);C	8(J),N;A	N,48a;A(N)(H*1),R;L	R,R;Z	a4;A	R,K;A(H)(K*1),K;W$4,K;n	K,H;E(H),H;B	64(D),K;g	K,H;z	aa;B	56(D),K;w$4,H;B(H)(K*1),O;B	8(H)(K*1),F;B	Ty4(SB),H;g	O,H;V	a9;B(F),G;A	R,J;q$-16;S	G;q$16
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H
A	l0+8(FP),J
A	48a,N;A	52a,M;a4:C	12(J),R;A(R)(H*1),R;L	R,R;Z	a5;A	R,K;A(H)(K*1),K;W$4,K;n	K,H;E(H),H;B	64(D),K;g	K,H;z	a8;B	56(D),K;w$4,H;B(H)(K*1),O;B	8(H)(K*1),F;B	Ty4(SB),H;g	O,H;V	a7;B(F),G;A	R,J;q$-16;S	G;q$16
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),H;B	G,D
A	l0+8(FP),J
A	48a,N;A	52a,M;a5:B$0,(H)(N*1);A	M,80(D);A	J,D
A D,r0+16(FP)
d
a6:U	D,D
A D,r0+16(FP)
d
a7:B	O,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a8:S	Tbnd(SB);a9:B	O,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);aa:S	Tbnd(SB);ab:W$12,O;A	Y,c;ac:A	O,Y;A(Y)(H*1),Y;L	Y,Y;AJ	ad;C	1(c),Y;I	G,Y;AR	ab;U	O,O;X	ae;ad:A	c,(H)(T*1);ae:A	N,48a;A	R,44a;L	O,O;Z	af;B	K,64a;B	T,56a;X	ah;af:A(H)(K*1),G;L	G,G;Z	ag;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn35245(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A	44a,R;ag:A	R,J;B D,(f);A J,8a;S ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H
A	l0+8(FP),J
A	48a,N;A	52a,M;X	a3;ah:W$4,O;A(H)(O*1),O;L	O,O;Z	ai;A	O,Y;A(H)(Y*1),Y;W$4,Y;n	Y,H;E(H),H;B	64(D),Y;g	Y,H;z	ap;B	56(D),Y;w$4,H;B(H)(Y*1),c;B	8(H)(Y*1),F;B	Ty4(SB),H;g	c,H;V	ao;B(F),G;A	O,J;q$-16;S	G;q$16
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H
A	l0+8(FP),J
A	48a,N;A	52a,M;A	44a,R;B	64a,K;B	56a,T;ai:A(H)(K*1),O;A(H)(T*1),Y;C	1(Y),c;C	28(O),G;A(H)(G*1),G;I	G,c;AR	aj;U	O,O;X	an;aj:A	O,O;C(Y)(Y*2),Y;y$2,Y;W(H)(O*1),Y;C	12(Y),O;X	al;ak:W$12,O;A	Y,c;al:A	O,Y;A(H)(Y*1),Y;L	Y,Y;AJ	am;C	1(c),Y;I	G,Y;AR	ak;U	O,O;X	an;am:A	c,(H)(T*1);an:L	O,O;V	ah;X	af;ao:B	c,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ap:S	Tbnd(SB);Ad	D,D

TEXT ·Fn32246(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-16(H),N;A	N,80(D);A	G,G;A(F)(G*1),N;L	N,N;AT	a0;U	G,G;X	ad;a0:C	101(J),N;A	N,N;n	F,N;AP(N),N;C	119(J),M;A	M,M;n	F,M;AP(M),M;I	M,N;A$19,N;A$1,R;As	R,N;I	N,$19;V	a1;C	100(J),N;A	N,N;n	F,N;AP(N),N;I	N,M;A$19,N;A$0,M;Ag	M,N;I	N,$19;Z	ab;a1:B	·_consts+1576(SB),N;C	100(J),M;n	F,M;AP(M),M;A(N)(F*1),N;L	M,M;AR	a2;A$28247200,M;X	a3;a2:C	4(J),M;a3:A	M,M;A(M)(F*1),M;C	8(N),R;A(R)(F*1),R;I	R,M;AR	a4;u	R,M;C	4(N),R;A(R)(F*1),R;I	R,M;AT	a4;A	N,N;A(N)(F*1),N;C(N)(M*4),N;A	N,N;A(N)(F*1),N;L	N,N;V	a5;a4:A$1,(F)(G*1);A$2147483647,N;X	a6;a5:A	N,M;AU$16,N;I	M,$-2147483391;A$-1,M;AW	M,N;a6:A(F)(G*1),M;L	M,M;AT	a7;U	G,G;X	ad;a7:C	101(J),M;n	F,M;AP(M),M;L	M,M;AT	a8;W$8,J;A(J)(F*1),J;X	a9;a8:A$1,J;a9:C-4(H),M;A	J,(F)(M*1);C-1(N),R;C(N)(J*1),N;C-1(N),N;C-4(H),K;A	K,K;A	N,(F)(K*1);L	R,R;SETLT	R9B;P	R9B,R;I	J,N;SETGT	BL;P	BL,J;U	J,R;L	R,R;Z	aa;A$1,(F)(G*1);U	G,G;X	ad;aa:A(M)(F*1),G;X	ad;ab:C	119(J),G;n	F,G;AP(G),G;L	G,G;AR	ac;A$1970,G;X	ad;ac:W$80,J;A(J)(F*1),G;ad:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn32250(SB),$72-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;A	96(D),H;A	F,M;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	ah;a0:
B	D,m+0(FP)
A	M,60a;C-16(M),F;A	F,80(D);I	G,$1;Z	a1;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn32131(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;A	60a,J;X	ae;a1:
A	J,l0+8(FP)
A	N,l2+16(FP)
A	F,56a;U	G,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn31686(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H
A	l2+16(FP),M
A	M,M;A(H)(M*1),R;L	R,R;AT	a2;A	60a,J;U	D,D;X	ae;a2:B	·_consts+1576(SB),R;A(H)(R*1),R;C	8(R),K;A(H)(K*1),O;C	4(R),T;W(H)(T*1),O;AK	O;I	D,O;V	a5
A	l0+8(FP),J
A	J,M;A(H)(M*1),M;W$152,M;n	M,H;E(H),H;B	64(F),M;g	M,H;z	ag;B	56(F),M;w$4,H;B(M)(H*1),D;B	8(M)(H*1),H;B	Ty7(SB),M;g	D,M;V	af;B(H),M;B	F,D;A$1,G;A$3,N;B	H,F;q$-32;S	M;q$32
B	m+0(FP),H
I	40(H),$0;Z	a4;a3:U	D,D
A D,r0+24(FP)
d
a4:B	H,F;A	60a,J;X	ae;a5:A	56a,G;A	G,G;B$0,(H)(G*1);A	60a,J;C-8(J),N;A$0,(H)(N*1);A(H)(M*1),O;L	O,O;AR	a9;C	1(D),O;A(H)(K*1),K;I	K,O;AR	a7;A	D,O;u	K,D;C	1(D),K;A(H)(T*1),T;I	T,K;AR	a6;A	O,D;X	a7;a6:A	R,R;A(R)(H*1),R;C(R)(D*4),R;C	4(R),R;A	R,R;A(R)(H*1),R;L	R,R;V	a8;A	O,D;a7:A$1,(H)(M*1);X	a9;a8:P	R9B,K;A	K,(H)(N*1);C-12(J),K;A	R,T;l$8,R;P	R9B,R;A	R,(H)(K*1);A	T,R;AU$16,T;I	R,$-2147483391;A$-1,R;AW	R,T;A	T,(H)(G*1);A	O,D;a9:C-12(J),R;B	·_consts+1576(SB),K;A(H)(M*1),O;A(N)(H*1),N;A(H)(R*1),R;A(G)(H*1),G;A(H)(K*1),K;L	O,O;AR	ac;C	8(K),O;A(H)(O*1),O;I	D,O;Al	aa;u	O,D;C	4(K),O;A(H)(O*1),O;I	O,D;AT	aa;A	K,K;A(K)(H*1),K;C(K)(D*4),K;A	K,K;A(K)(H*1),K;L	K,K;V	ab;aa:A$1,(H)(M*1);X	ac;ab:A	K,H;AU$16,K;I	H,$-2147483391;A$-1,H;AW	H,K;X	ad;ac:A$2147483647,K;ad:u	K,G;I	N,$1;Aq	SIB;P	SIB,H;I	R,$1;Aq	DIB;P	DIB,N;AC	H,N;C(N)(G*1),D;ae:A	J,80(F)
A D,r0+24(FP)
d
af:B	M,J;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);ah:X	ah

TEXT ·Fn32354(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(J),H;A(H)(F*1),H;C	4(J),N;n	F,N;AD(N),N;A	N,M;l$5,N;L	M,M;As	H,N;L	N,N;AT	a0;U	D,D;U	H,H;U	R,R;X	a3;a0:U	D,D;a1:
A D,r0+16(FP)
d
a2:A	R,D;A	H,R;A	O,H;a3:I	D,N;AH	a4;A$65535,T;X	a7;a4:C	16(J),K;A(K)(F*1),K;AE$1,M;AF	a5;C	6(J),K;a5:C(K)(D*2),O;A	O,O;k(O)(F*1),O;A	O,T;j$63488,O;I	O,$55296;V	a7;AE$10,T;AH	a6;C	1(D),O;I	N,O;Z	a7;C(K)(D*2),K;C	2(K),K;A	K,K;k(K)(F*1),K;A	K,O;j$64512,K;I	K,$56320;V	a7;y$10,T;C(O)(T*1),K;C-56613888(K),K;X	a8;a6:L	D,D;AT	a7;C(K)(D*2),K;C-2(K),K;A	K,K;k(K)(F*1),K;A	K,O;j$64512,K;I	K,$55296;V	a7;y$10,O;C(T)(O*1),O;C-56613888(O),O;A	O,T;a7:A	T,K;a8:I	H,$1;V	a9;I	K,$39;A$0,H;A$2,O;s	O,H;X	ab;a9:I	H,$2;V	aa;I	K,$39;Aq	SIB;A$3,O;A$2,T;s	T,O;P	SIB,H;W	R,H;X	ad;aa:I	H,$3;V	ac;I	K,$39;A$3,H;A$2,O;AW	O,H;ab:v	R;A$2,T;A	H,O;A	R,H;X	ad;ac:I	K,$39;AQ	R11B;Aq	R12B;P	R12B,T;P	R11B,H;W	T,R;A$2,T;A	H,O;A	R,H;ad:I	K,$65536;AF	ae;A$1,R;X	af;ae:A$2,R;af:W	D,R;I	N,R;AR	a2;C-1(O),J;I	J,$1;z	ag;A	H,D;X	a1;ag:A	G,G;A$1,(F)(G*1);A	H,D;X	a1

TEXT ·Fn32633(SB),$112-32
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
A	80(D),F;A	F,72a;C-272(F),H;C	32(J),M;n	32(D),M;A	H,80(D);A	G,(M);C-228(F),J;A	N,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn31828(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a1;A	D,96a;A	72a,J;W$-264,J
A	l1+12(FP),G
W$1928,G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn34402(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a1;A	D,92a;A	72a,J;W$-208,J;A	96a,G;A	D,N
A	l1+12(FP),H
A	l5+28(FP),M
B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn32542(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a1;A	D,100a;C	4(D),G;A	G,88a
A	l0+8(FP),J
W$44,J;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn31831(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;A	100a,G;W$24,G;A	G,84a
A	l0+8(FP),J
W$64,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn34265(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;A	100a,G;W$80,G;A	G,80a
A	l0+8(FP),J
W$120,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn35529(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a1;A	100a,G;W$144,G;A	G,76a
A	l0+8(FP),J
W$184,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn35529(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a1;A	76a,J;B D,(f);A J,8a;S ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a1;A	80a,J;B D,(f);A J,8a;S ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),G;A	100a,F;W$32,F;P(G)(F*1),F;L	F,F;Z	a0;A	84a,F;A	F,F;A(G)(F*1),J;B D,(f);A J,8a;S ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;a0:A	88a,J;B D,(f);A J,8a;S ·gcasmFwdFn32298(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a1;A	92a,J;B D,(f);A J,8a;S ·gcasmFwdFn34397(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a1;A	96a,J;B D,(f);A J,8a;S ·gcasmFwdFn32298(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	a2;a1:
d
a2:B	32(G),D
A	l0+8(FP),F
C	248(F),J
A	l4+24(FP),H
A	H,(D)(J*1);W$36,F
A	l3+20(FP),J
A	J,(D)(F*1);A	72a,D;A	D,80(G)
d

TEXT ·Fn32863(SB),$88-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
A	80(D),H;A	96(D),M;A	H,R;u	M,H;I	H,$65536;AJ	a0;S Hp10(SB);X	al;a0:B	32(D),H;C-32(R),M;A	M,80(D);A	J,M;A(M)(H*1),R;W$28,R;n	R,H;E(H),H;B	64(D),R;g	R,H;z	ak;B	56(D),R;w$4,H;B(H)(R*1),K;B	8(H)(R*1),F;B	Ty5(SB),H;g	K,H;V	aj
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	M,72a;B(F),H;A	N,G;q$-32;S	H;q$32
B	m+0(FP),H
I	40(H),$0;V	ac;L	D,D;Z	a1;U	G,G;X	ae;a1:B	32(H),F
A	l0+8(FP),G
C	8(G),M;k(M)(F*1),R;I	R,$32;AF	a2;U	D,D;X	a3;a2:A	M,68a
A	l1+12(FP),J
C	12(J),M;P(F)(M*1),N;W$4,G;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn33551(SB);E 24a,D
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),J
C	12(J),M;A(M)(H*1),M;A	68a,R;n	H,R;AD(R),R;A	R,K;l$5,R;L	K,K;As	M,R;I	D,R;Z	ab;A	J,G;B	H,F
B	m+0(FP),H
a3:A	D,60a
A	l1+12(FP),N
C	4(N),M;A	M,68a;A(F)(M*1),R;A	N,K;A(F)(K*1),J;C	8(J),K;A(K)(F*1),K;C	4(J),O;n	F,O;AD(O),O;A	O,T;l$5,O;L	T,T;As	K,O;I	R,O;AH	a4;A$65535,O;X	a6;a4:C	16(J),K;A(K)(F*1),K;AE$1,T;AF	a5;C	6(J),K;a5:C(K)(R*2),K;A	K,K;k(F)(K*1),K;A	K,O;j$64512,K;I	K,$55296;V	a6;C	8(N),K;A(F)(K*1),K;C	1(R),T;I	K,T;AR	a7;a6:A	O,R;j$63488,O;I	O,$55296;A$-1,K;AW	K,R;X	a8;a7:B	H,D;A	R,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn35538(SB);E 16a,D
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),G
A	l1+12(FP),N
A	68a,M;A	D,R;B	H,F;A	60a,D
B	m+0(FP),H
a8:I	R,$-1;Z	a9;A	R,64a;C	68(G),N;A(F)(N*1),J;B	H,D;A	R,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn35425(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ac;B	32(F),H;L	D,D;V	aa;A	60a,D
A	l1+12(FP),N
A	68a,M;B	H,G;B	F,H;B	G,F;a9:C	8(N),G;A(F)(G*1),G;u(F)(M*1),G;I	D,G;AQ	CL;P	CL,G;X	ae;aa:A	64a,M;I	M,$65536;A$2,M;A$1,R;Av	R,M;A	68a,R;W	M,(H)(R*1);B	72a,M;A(M)(H*1),M;W$32,M;n	M,H;E(H),H;B	64(F),M;g	M,H;z	ai;B	56(F),M;w$4,H;B(H)(M*1),D;B	8(H)(M*1),H;B	Ty3(SB),J;g	D,J;V	ah;B(H),M;B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),N
B	H,F;q$-32;S	M;q$32
B	m+0(FP),H
I	40(H),$0;V	ac;U	G,G;X	ae;ab:
A	l1+12(FP),G
C	4(G),M;W	D,(H)(M*1);B	72a,M;A(M)(H*1),M;W$32,M;n	M,H;E(H),H;B	64(F),M;g	M,H;z	ag;B	56(F),M;w$4,H;B(H)(M*1),D;B	8(H)(M*1),H;B	Ty3(SB),M;g	D,M;V	af;B(H),M;B	F,D
A	l2+16(FP),N
B	H,F;q$-32;S	M;q$32
B	m+0(FP),H
I	40(H),$0;Z	ad;ac:U	D,D
A D,r0+24(FP)
d
ad:U	G,G;ae:W$32,80(H);A	G,D
A D,r0+24(FP)
d
af:B	M,J;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);ah:B	Ty2(SB),G;S	Tsig(SB);ai:S	Tbnd(SB);aj:B	K,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ak:S	Tbnd(SB);al:Ad	D,D;X	al

TEXT ·Fn32952(SB),$96-40
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),F;A	80(D),H;C-16(H),R;A	R,80(D);C-8(H),R;A	N,(F)(R*1);C-4(H),K;A	G,(F)(K*1);A	M,M;A(F)(M*1),O;L	O,O;AT	a0;U	G,G;X	ac;a0:
B	D,m+0(FP)
B	F,80a;A	H,40a;A	R,52a;I	N,$12;AH	a6
A	G,l1+12(FP)
A	N,l2+16(FP)
A	K,48a;B	M,72a;L	N,N;Al	a1;A	N,D;A$12,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;X	a2;a1:C	1(N),D;A$12,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;AK	D;a2:A	40a,G;I	G,$8;Z	a3;C-8(G),F;A	F,F;C(D)(D*2),H;y$2,H
A	l2+16(FP),N
u	H,N;B	80a,H;A	N,(H)(F*1);X	a4;a3:B	80a,H;a4:
A	l1+12(FP),F
C(D)(F*1),N;C-4(G),M;A	M,M;A	N,(H)(M*1);L	D,D;SETLT	R8B;P	R8B,M;I	F,N;SETGT	DL;P	DL,F;U	F,M;L	M,M;Z	a5;B	72a,F;A$1,(H)(F*1)
B	m+0(FP),D
A	G,H;U	G,G;X	ac;a5:A	48a,F;A(F)(H*1),F
B	m+0(FP),D
A	G,H;A	52a,R;A	F,G;B	80a,F;a6:A	G,44a;y$3,G;C	21(G),M;L	M,M;Al	a7;A	M,D;A$33,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;X	a8;a7:C	22(G),D;A$33,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;AK	D;a8:B	·_consts+1584(SB),G;B	80a,F;P(F)(G*1),G;A	44a,J;E	J,H;Ay$365,H,N;E	D,M;AS(N)(M*1),R;AS(N)(M*1),N;AS-365(N),N;L	G,G;A$0,G;A$1502,M;s	M,G;I	J,G;AR	a9
B	m+0(FP),F
B	80a,G;X	aa;a9:B	H,56a;B	R,64a
B	m+0(FP),D
B D,(f);S ·gcasmFwdFn32948(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	ad;B	56a,F;DECQ	F;A	D,J;B	G,D;B	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn35425(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ad;B	32(F),G;L	D,D;Aq	BL;P	BL,J;B	64a,N;BF	J,N;n$-365,N;aa:A	52a,J;A(G)(J*1),J;L	J,J;V	ab;AS	1948319(N),G;B	F,D;A	40a,H;X	ac;ab:B	·_consts+1592(SB),H;C(H)(J*2),J;A	J,J;n	G,J;AD(J),J;AS(J)(N*1),G;AS	1948319(G),G;B	F,D;A	40a,H;ac:A	H,80(D);B	G,D
B D,r0+32(FP)
d
ad:U	D,D
B D,r0+32(FP)
d

TEXT ·Fn33040(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;W$8,J;A(F)(J*1),J;A(J)(F*1),J;C	8(J),H;A(F)(H*1),H;I	G,$55295;AO	a0;A	J,J;A	G,N;l$4,G;j$268435454,G;W(F)(J*1),G;A	G,G;k(G)(F*1),G;j$31,N;C(N)(G*4),G;X	a6;a0:I	G,$65535;AO	a3;A	J,J;A(F)(J*1),J;I	G,$56320;AF	a1;A$640,D;X	a2;a1:U	D,D;a2:W	D,J;A	G,N;l$4,G;j$268435454,G;W	J,G;A	G,G;k(G)(F*1),G;j$31,N;C(N)(G*4),G;X	a6;a3:I	G,$1114111;z	a4;A$128,G;X	a6;a4:C	32(J),N;A(F)(N*1),N;I	N,G;AR	a5;C	36(J),G;A(G)(F*1),G;X	a6;a5:A	J,J;A(F)(J*1),J;A	G,N;l$10,G;j$4194302,G;C(G)(J*1),M;B	·_consts+1600(SB),R;W	R,M;k(M)(F*1),M;A	N,R;l$4,N;j$126,N;W	N,J;C(J)(M*2),J;A	J,J;k(J)(F*1),J;j$31,R;C(R)(J*4),G;a6:C(H)(G*4),G;A	G,G;A(G)(F*1),D
A D,r0+16(FP)
d

TEXT ·Fn33390(SB),$88-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
AZ	AL,(D);L	H,H;V	a0;U	D,D;X	a8;a0:B	32(D),F;A	M,K;A(F)(K*1),O;L	O,O;AT	a1;U	D,D;X	a8;a1:L	H,H;Al	aa;C	8(N),K;A(K)(F*1),K;C	4(N),O;n	F,O;AD(O),O;A	O,T;l$5,O;C	8(G),Y;A(Y)(F*1),Y;C	4(G),c;k(F)(c*1),c;AD	c,R;A	R,76a;l$5,R;L	T,T;As	K,O;A	76a,K;L	K,K;As	Y,R;L$17,c;Z	a2;U	K,K;X	a4;a2:AE$1,K;AF	a3;C	6(G),K;X	a4;a3:C	16(G),Y;A(Y)(F*1),K;a4:I	H,O;A	H,Y;Ag	O,H;I	Y,R;Ag	R,Y;L$17,T;Z	a5;U	F,F;X	a7;a5:AE$1,T;AF	a6;C	6(N),F;X	a7;a6:C	16(N),O;A(O)(F*1),F;a7:
B	D,m+0(FP)
A	K,G;A	Y,N;A	M,R;A	H,M;A	F,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn33387(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a9;a8:
A D,r0+32(FP)
d
a9:U	D,D
A D,r0+32(FP)
d
aa:A$1,(F)(K*1);U	D,D
A D,r0+32(FP)
d

TEXT ·Fn33403(SB),$88-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;A	80(D),M;C-32(M),R;A	R,80(D);C	4(G),R;k(F)(R*1),R;AD	R,K;L$17,R;Z	a0;U	R,R;X	a2;a0:AE$1,K;AF	a1;C	6(G),R;X	a2;a1:C	16(G),O;A(O)(F*1),R;a2:L	H,H;AJ	a3;U	G,G;X	a6;a3:C	8(G),O;A(O)(F*1),O;A	K,T;l$5,K;L	T,T;As	O,K;L	R,R;AQ	R11B;P	R11B,O;L	K,K;Aq	R12B;P	R12B,T;L	O,T;Z	a4;U	G,G;X	a6;a4:L	H,H;A$1,O;s	N,O;L	O,O;V	a5;U	G,G;X	a6;a5:
B	D,m+0(FP)
A	M,64a;A	R,68a;C-1(M),O;t$0,(F)(O*1);C-12(M),O;A	O,76a;B$0,(F)(O*1);C-16(M),O;C-1(M),T;C-20(M),Y;C-24(M),c;C-28(M),G;A	G,72a;C-24(M),D;W$-28,M;L	N,N;A$0,R;s	H,R;A	R,(F)(O*1);s	N,T;A	T,(F)(Y*1);A$25881720,(F)(c*1);A$0,(F)(G*1);A	68a,G;A	K,N;A	D,H
B	m+0(FP),D
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn33401(SB)
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),G;A	76a,J;A(J)(G*1),J;A	72a,H;A(G)(H*1),G;L	G,G;A$0,G;BB	J,G;B	F,D;A	64a,M;a6:A	M,80(D);A	G,D
A D,r0+24(FP)
d
a7:U	D,D
A D,r0+24(FP)
d

TEXT ·Fn33508(SB),$96-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),F;A	80(D),R;A	R,60a;C-144(R),K;A	K,80(D);C-60(R),K;Ac$2,(F)(K*1);W$-64,R;A$26254004,(F)(R*1);A	M,J;A$25862280,G;A$25838992,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn15043(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),M
A	l3+20(FP),R
L	R,R;Z	a0;B	F,D;A	60a,K
A	l4+24(FP),G
U	F,F;X	a6;a0:L	D,D;V	a1;B	F,D;A	60a,K
A	l4+24(FP),G
U	F,F;X	a6;a1:A	D,H;A(H)(M*1),H;W$16,H;n	M,H;E(H),H;B	64(F),N;g	N,H;z	ai;B	56(F),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),H;B	Ty1(SB),J;g	M,J;V	ah;B(H),G;A	D,J;B	F,D;B	H,F;q$-32;S	G;q$32
B	m+0(FP),G
I	40(G),$0;V	a9;L	D,D;Z	a8;A	D,72a;B	32(G),H;A	60a,N;C-132(N),M;A	M,84a;A$25884564,(H)(M*1);C-128(N),R;A	R,76a;C-124(N),K;Ac$8,(H)(K*1);A	R,O;A$26254004,(H)(O*1);C-132(N),O;A	O,O;A(O)(H*1),J;L	J,J;V	a2;Ac$2,(H)(K*1);X	a5;a2:A	K,80a;A	J,64a;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn35766(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	80a,H;k(F)(H*1),N;I	D,$1023;AR	a3;j$31,N;A	D,M;y$5,D;AC	N,D;A	D,N;A	M,D;A	60a,M;X	a4;a3:A	60a,M;C-120(M),R;A	D,(F)(R*1);AC$-32,N;a4:C-112(M),R;A	64a,K;A	K,(F)(R*1);Ac	N,(F)(H*1);C-116(M),H;C	1(D),N;A	N,(F)(H*1);A	72a,D;A	M,N;A	84a,M;A	76a,R;B	F,H;a5:A	D,K;A(H)(K*1),K;W$184,K;n	K,H;E(H),H;B	64(G),K;g	K,H;z	ag;B	56(G),K;w$4,H;B(H)(K*1),O;B	8(H)(K*1),F;B	Ty6(SB),J;g	O,J;V	af;B(F),H;A	D,J;B	G,D;A	R,G;q$-32;S	H;q$32
B	m+0(FP),D
I	40(D),$0;V	a9;A	76a,J;B D,(f);A J,8a;S ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),M;A	84a,R;A(R)(M*1),R;A	60a,K;C-136(K),O;A	R,(M)(O*1);A	72a,G;A	G,F;a6:A	G,R;A(M)(R*1),R;W$80,R;n	R,M;E(M),M;B	64(D),R;g	R,M;z	ae;B	56(D),R;w$4,M;B(M)(R*1),O;B	8(M)(R*1),M;B	Ty8(SB),J;g	O,J;V	ad;A	F,68a;B(M),R;A	G,J
A	l0+8(FP),G
A	l1+12(FP),N
A	l2+16(FP),H
B	M,F;q$-32;S	R;q$32
B	m+0(FP),D
I	40(D),$0;V	a9;A	68a,J;L	J,J;V	a7;B	D,G;X	a8;a7:B	32(D),H;A	J,N;A(N)(H*1),N;W$4,N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	ac;B	56(D),N;w$4,H;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty4(SB),H;g	M,H;V	ab;B(F),G;q$-32;S	G;q$32
B	m+0(FP),D
I	40(D),$0;V	a9;B	D,G;a8:A	60a,J;W$-64,J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	aa;a9:
d
aa:A	60a,D;A	D,80(G)
d
ab:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);ad:B	O,D;B	Ty2(SB),G;S	Tsig(SB);ae:S	Tbnd(SB);af:B	O,D;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);ah:B	M,D;B	Ty2(SB),G;S	Tsig(SB);ai:S	Tbnd(SB);Ad	D,D

TEXT ·Fn3358(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),G;A	80(D),F;A	F,60a;C-32(F),H;A	H,68a;A	H,80(D);W$-12,F;A	F,76a;A$0,(G)(F*1);U	J,J;B D,(f);A J,8a;S ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F
A	l0+8(FP),M
C	28(M),R;A(R)(F*1),J;C	24(M),R;A	R,72a;P(R)(F*1),R;B	·_consts+72(SB),K;A(K)(F*1),K;A	60a,O;C-28(O),T;A	K,(F)(T*1);A	68a,H;A	H,K;C-12(O),T;A	T,(F)(K*1);C-24(O),K;W$-8,O;A	O,(F)(K*1);C	16(M),F;I	R,$8;A$0,G;AW	F,G;A$8805101,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;I	D,$-1;Z	a6;B	32(F),H;A	60a,M;C-8(M),R;B(H)(R*1),K;g	K,$24;AH	a0;A	72a,M;P(M)(H*1),H;I	H,$8;A$2,J;A$1,H;AW	H,J;B	F,D;A$9015892,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;X	a6;a0:A	R,72a;A	76a,G;A(H)(G*1),G;A(G)(H*1),J;A	J,64a;W$-16,J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F;A	64a,H;W$-8,H;A	H,H;A(H)(F*1),H;L	H,H;Z	a4;A	72a,G;A(G)(F*1),G;I	G,$23;z	a1;U	G,G;X	a3;a1:C	140(H),J;P(J)(F*1),J;AE$3,J;AF	a2;A$1,G;X	a3;a2:C(H)(G*1),G;C	100(G),G;A	G,G;P(G)(F*1),G;L	G,G;Aq	CL;P	CL,G;a3:
A	l1+12(FP),J
W$8,J;L	G,G;A$2,G;A$3,H;s	H,G;A	G,(F)(J*1);B	D,F;X	a6;a4:U	J,J;A$8684739,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:
d
a6:A	60a,D;A	D,80(F)
d

TEXT ·Fn3360(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),G;A	80(D),F;A	F,60a;C-32(F),H;A	H,68a;A	H,80(D);W$-12,F;A	F,76a;A$0,(G)(F*1);U	J,J;B D,(f);A J,8a;S ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),M
C	28(M),R;A(R)(F*1),J;C	24(M),R;A	R,72a;P(R)(F*1),R;B	·_consts+72(SB),K;A(K)(F*1),K;A	60a,O;C-28(O),T;A	K,(F)(T*1);A	68a,H;A	H,K;C-12(O),T;A	T,(F)(K*1);C-24(O),K;W$-8,O;A	O,(F)(K*1);C	16(M),F;I	R,$8;A$0,G;AW	F,G;A$8805101,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;I	D,$-1;Z	a4;B	32(F),H;A	60a,M;C-8(M),R;B(H)(R*1),K;n$-8,K;g	K,$-8;AO	a0;A	72a,M;P(M)(H*1),H;I	H,$8;A$2,J;A$1,H;AW	H,J;B	F,D;A$8808827,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;X	a4;a0:A	R,72a;A	76a,G;A(H)(G*1),G;A(G)(H*1),J;A	J,64a;W$-16,J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;A	64a,H;W$-8,H;A	H,H;A(H)(F*1),H;L	H,H;Z	a2;A	72a,G;A(G)(F*1),G;C-1(G),J;I	J,$6;AO	a1;C	141(H),J;k(F)(J*1),N;A	N,M;l$3,N;j$15,N;I	G,N;Z	a1;j$65415,M;y$3,G;AC	G,M;Ac	M,(F)(J*1);C	140(H),G;P(G)(F*1),J;j$253,J;t	BL,(F)(G*1);a1:
A	l1+12(FP),G
W$8,G;A$3,(F)(G*1);B	D,F;X	a4;a2:U	J,J;A$8684739,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:A	60a,D;A	D,80(F)
d

TEXT ·Fn3362(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),G;A	80(D),F;A	F,60a;C-32(F),H;A	H,68a;A	H,80(D);W$-12,F;A	F,76a;A$0,(G)(F*1);U	J,J;B D,(f);A J,8a;S ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),M
C	28(M),R;A(R)(F*1),J;C	24(M),R;A	R,72a;P(R)(F*1),R;B	·_consts+72(SB),K;A(K)(F*1),K;A	60a,O;C-28(O),T;A	K,(F)(T*1);A	68a,H;A	H,K;C-12(O),T;A	T,(F)(K*1);C-24(O),K;W$-8,O;A	O,(F)(K*1);C	16(M),F;I	R,$8;A$0,G;AW	F,G;A$8805101,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;I	D,$-1;Z	a4;B	32(F),H;A	60a,M;C-8(M),R;B(H)(R*1),K;n$-8,K;g	K,$-8;AO	a0;A	72a,M;P(M)(H*1),H;I	H,$8;A$2,J;A$1,H;AW	H,J;B	F,D;A$9374125,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;X	a4;a0:A	R,72a;A	76a,G;A(H)(G*1),G;A(G)(H*1),J;A	J,64a;W$-16,J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;A	64a,H;W$-8,H;A	H,H;A(H)(F*1),H;L	H,H;Z	a2;A	72a,G;P(G)(F*1),G;C	143(H),J;P(J)(F*1),N;I	G,$7;A$7,M;A	G,R;BI	M,G;L	R,R;A$1,M;s	G,M;I	N,M;Z	a1;t	R8B,(F)(J*1);C	140(H),G;P(G)(F*1),J;j$253,J;t	BL,(F)(G*1);a1:
A	l1+12(FP),G
W$8,G;A$3,(F)(G*1);B	D,F;X	a4;a2:U	J,J;A$8684739,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:A	60a,D;A	D,80(F)
d

TEXT ·Fn33859(SB),$112-24
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;A	80(D),M;C-32(M),R;A	R,80(D);A	H,H;A(H)(F*1),K;L	K,K;AR	a3;A	G,K;A(K)(F*1),K;L	K,K;V	a3;C	8(G),K;A(F)(K*1),K;C	4(G),O;A(O)(F*1),O;A(K)(F*1),K;L	O,O;Z	a0;C	8(K),O;A(F)(O*1),O;I	O,$1;V	a3;C	4(K),O;A(F)(O*1),O;I	O,$30;V	a3;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,60a;B	H,96a;C	8(K),O;A(F)(O*1),O;C-8(M),T;A	O,(F)(T*1);A	K,K;B(K)(F*1),K;C-16(M),O;B	K,(F)(O*1);C-24(M),K;B	·_consts+1608(SB),O;A(O)(F*1),O;C-16(M),T;A	T,T;A(T)(F*1),T;C(O)(T*4),O;A	O,O;A(O)(F*1),O;A	K,K;A	O,(F)(K*1);L	O,O;V	a1;C-20(M),O;A$0,(F)(O*1);X	a2;a1:
A	N,l2+16(FP)
A	R,76a;B	K,88a;A	O,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,H;C-20(H),N;A	D,(F)(N*1);B	G,D
A	l0+8(FP),J
B	96a,H
A	l2+16(FP),N
A	60a,M;A	76a,R;B	88a,K;a2:B(F)(K*1),K;A	R,R;B	K,(F)(R*1);A	N,K;A(K)(F*1),K;L	K,K;Z	a5;C-28(M),O;C	4(N),T;A(O)(F*1),N;A	N,84a;A(R)(F*1),G;A	G,80a;A(T)(F*1),R;X	ab;a3:A	J,G;B$0,(F)(G*1);a4:A	M,80(D)
d
a5:A$5,(F)(H*1);U	G,G;a6:A(F)(H*1),N;L	N,N;AT	a7;A	J,G;B$0,(F)(G*1);X	a4;a7:L	G,G;V	a8;A	J,G;B$0,(F)(G*1);A$5,(F)(H*1);X	a4;a8:W$20,G;A(G)(F*1),G;A	J,H;L	G,G;A$9844351,N;s	G,N;A	N,(F)(H*1);L	N,N;V	a9;C	4(J),G;A$0,(F)(G*1);X	a4;a9:A	N,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
A	l0+8(FP),G
W$4,G
B	m+0(FP),F
n	32(F),G;A	D,(G);B	F,D;A	60a,M;X	a4;aa:C-1(M),K;A	72a,R;W$4,R;B	F,D;A	80a,G;A	84a,N;B	H,F;ab:A	R,72a;A	K,68a;A	R,H;A(H)(F*1),H;A	H,64a;W$4,H;A(F)(H*1),F;L	F,F;A$9844351,J;s	F,J;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn38000(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	ac;A	68a,M;I	M,$1;V	aa;B	F,D
A	l0+8(FP),J
A	60a,M;B	H,F;B	96a,H;X	a5;ac:B	F,D
A	l0+8(FP),J
A	60a,M;B	H,F;A	64a,G;B	96a,H;X	a6

TEXT ·Fn34087(SB),$64-12
Q
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),N;A	H,M;u	N,H;B	32(D),N;I	H,$65536;Al	a2;C-32(M),H;A	H,80(D);L	J,J;Z	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	J,H;A(H)(N*1),H;I	H,$3;Z	a1;I	H,$4;Z	a0;I	H,$5;V	a5;C	76(J),H;A(N)(H*1),M;L	M,M;Z	a5;A	H,52a;X	aa;a0:C	76(J),G;A(N)(G*1),G;L	G,G;Z	a5;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn33994(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;A	D,J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),N
A	l0+8(FP),J
X	a5;a1:C	76(J),H;A(N)(H*1),H;L	H,H;Z	a5;A	H,M;A(M)(N*1),M;W$4,M;n	M,N;E(N),N;B	64(D),M;g	M,N;z	a9;B	56(D),M;w$4,N;B(N)(M*1),R;B	8(N)(M*1),F;B	Ty4(SB),N;g	R,N;V	a8;B(F),G;A	H,J;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),N
A	l0+8(FP),J
X	a5;a2:S Hp10(SB);a3:Ad	D,D;X	a3;a4:W$32,80(D)
d
a5:C	72(J),G;A(G)(N*1),G;L	G,G;Z	a6;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn35414(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;A	D,J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;V	a7
A	l0+8(FP),J
a6:W$4,J;B D,(f);A J,8a;S ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a7
A	l0+8(FP),J
B D,(f);A J,8a;S ·gcasmFwdFn33742(SB)
B	m+0(FP),G
I	40(G),$0;V	a7;B	G,D;X	a4;a7:
d
a8:B	R,D;B	N,J;B	Ty2(SB),G;S	Tsig(SB);a9:S	Tbnd(SB);aa:C	4(M),R;A(N)(R*1),K;L	K,K;Z	af;AT	ac;W$12,M;A(N)(M*1),O;A(O)(N*1),O;I	K,$1;Z	ab;U	G,G;U	F,F;X	ak;ab:C-1(K),M;X	ai;ac:U	G,G;ad:L	G,G;Z	ae;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn33994(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;A	D,J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),N
A	l0+8(FP),J
A	52a,H;ae:A(N)(H*1),M;L	M,M;V	aa;X	a5;af:A	M,H;A(N)(H*1),H;W$4,H;n	N,H;E(H),H;B	64(D),N;g	N,H;z	ah;B	56(D),N;w$4,H;B(H)(N*1),R;B	8(H)(N*1),F;B	Ty4(SB),H;g	R,H;V	ag;B(F),G;A	M,J;q$-24;S	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),N
A	l0+8(FP),J
X	a5;ag:B	R,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ah:S	Tbnd(SB);ai:A	M,(N)(R*1);A	O,G;X	ad;aj:W$4,G;A	K,F;ak:A(M)(N*1),K;C(G)(K*1),T;C(G)(K*1),K;C	4(K),K;A	K,K;A(N)(K*1),K;A	T,T;A	K,(N)(T*1);C	1(F),K;A(N)(R*1),T;AK	T;I	T,K;AR	aj;A	T,M;X	ai

TEXT ·Fn34304(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),N;C-16(N),H;B	32(D),M;A	H,80(D);I	G,$-1;V	a0;A$-1,G;X	a8;a0:C	112(J),H;A(H)(M*1),H;W$8,H;A(H)(M*1),H;L	H,H;Z	a8;C	120(J),H;C-4(N),R;C	116(J),K;A(H)(M*1),O;A$0,(M)(H*1);A$0,(M)(R*1);A(K)(M*1),T;A	T,Y;A(Y)(M*1),Y;W$24,Y;n	Y,M;E(M),M;B	64(D),Y;g	Y,M;z	ad;B	56(D),Y;w$4,M;B(M)(Y*1),c;B	8(M)(Y*1),F;B	Ty7(SB),M;g	c,M;V	ac
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,48a;A	H,68a;A	R,64a;A	K,60a;B(F),H;W$-4,N;A	T,J;A	O,G;q$-24;S	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a9;B	32(H),G;A	68a,F;A(F)(G*1),J;L	J,J;Z	a1;A	D,52a;B	H,D;B D,(f);A J,8a;S ·gcasmFwdFn35801(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),G;A	52a,D;A	68a,F
B	m+0(FP),H
a1:A	D,(G)(F*1);A	64a,F;A(G)(F*1),G;L	G,G;AT	a2;B	H,D;A	48a,N;A$-1,G;X	a8;a2:A	D,J;B	H,D;B D,(f);A J,8a;S ·gcasmFwdFn35791(SB);B 16a,D
B	m+0(FP),G
I	40(G),$0;V	a9
A	l1+12(FP),F
E	F,H;g	D,H;V	a3;B	G,D;A	48a,N;A	F,G;X	a8;a3:B	D,72a;X	a5;a4:A	D,F;a5:A	F,56a;B	G,D
A	l0+8(FP),J
A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn34303(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a7;B	32(F),H;A	60a,N;A(N)(H*1),J;A	J,M;A(M)(H*1),M;W$52,M;n	M,H;E(H),H;B	64(F),M;g	M,H;z	ab;B	56(F),M;w$4,H;B(H)(M*1),D;B	8(H)(M*1),H;B	Ty1(SB),M;g	D,M;V	aa;B(H),G;B	F,D;B	H,F;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a9;I	D,$-1;Z	a6;E	D,F;B	72a,H;g	H,F;V	a4;A	48a,N;A	D,F;B	G,D;A	F,G;X	a8;a6:A	48a,N;A	D,F;B	G,D;A	F,G;X	a8;a7:B	F,D;A	48a,N;A	56a,G;a8:A	N,80(D);A	G,D
A D,r0+16(FP)
d
a9:U	D,D
A D,r0+16(FP)
d
aa:B	M,J;B	Ty2(SB),G;S	Tsig(SB);ab:S	Tbnd(SB);ac:B	c,D;B	M,J;B	Ty2(SB),G;S	Tsig(SB);ad:S	Tbnd(SB);Ad	D,D

TEXT ·Fn34459(SB),$96-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(J),H;A(H)(F*1),N;A	J,M;B	M,72a;A(F)(M*1),F;I	F,N;V	a5;C(N)(N*1),F;I	N,$8;A$32,R;AW	R,F;L	F,F;AR	a0;U	D,D;X	aa;a0:A	H,68a;A	N,60a;A	F,56a;A	F,J;y$2,J;B D,(f);A J,8a;S ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;L	D,D;V	a1;U	D,D;X	aa;a1:A	D,48a;B	32(G),F;A	60a,H;L	H,H;AR	a2;A	56a,N;A	68a,M;X	a3;a2:A	68a,M;A(M)(F*1),R;I	R,H;Ag	H,R;A	56a,N;I	R,N;A	N,H;As	R,H;y$2,H;L	H,H;Z	a3;B	F,80a
A	l0+8(FP),M
W$4,M;A(M)(F*1),F;A	D,J;A	H,N;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	48a,D
B	m+0(FP),G
B	80a,F;A	56a,N;A	68a,M;a3:
A	l0+8(FP),H
C	12(H),R;P(F)(R*1),K;L	K,K;Z	a4;A	R,64a;W$4,H;A(H)(F*1),J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),F;A	48a,D
B	m+0(FP),G
A	l0+8(FP),H
A	56a,N;A	68a,M;A	64a,R;a4:t$1,(F)(R*1);A	N,(F)(M*1);C	4(H),N;A	D,(F)(N*1);B	G,D;a5:A$64,J;B D,(f);A J,8a;S ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;L	D,D;V	a6;B	32(G),G;X	a9;a6:A	D,52a;A	D,J;B	G,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn35514(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:U	D,D
A D,r0+16(FP)
d
a8:B	32(F),G;A	52a,D;a9:B	72a,F;A(G)(F*1),J;C	1(J),H;A	H,(G)(F*1)
A	l0+8(FP),F
W$4,F;A(G)(F*1),F;C(F)(J*4),F;A	F,F;A	D,(G)(F*1);aa:
A D,r0+16(FP)
d

TEXT ·Fn34793(SB),$104-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),F;A	80(D),R;C-128(R),K;A	K,80(D);A	M,O;A(F)(O*1),T;L	T,T;AR	ad
A	J,l0+8(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
A	K,84a;B	O,88a;C	4(G),T;P(T)(F*1),T;L	T,T;Z	a2;I	T,$1;Z	a1;I	T,$2;Z	a0;S Hp10(SB);X	an;a0:C	28(G),T;A(T)(F*1),T;W$4,T;A(F)(T*1),F;L	F,F;A$9844351,T;s	F,T;X	a4;a1:C	19(G),F;X	a3;a2:A$9844351,F;a3:A	F,T;a4:
B	D,m+0(FP)
A	R,60a;C-64(R),J;A	T,G;A$-1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn35512(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;B	32(F),M;C	4(D),R;P(R)(M*1),R;AE$0,R;AF	a5;B	88a,G;A$7,(M)(G*1);U	G,G;X	aa;a5:
A	l0+8(FP),J
A	J,R;A(R)(M*1),K;W$92,K;n	K,M;E(M),M;B	64(F),K;g	K,M;z	am;B	56(F),K;w$4,M;B(M)(K*1),O;B	8(M)(K*1),M;B	Ty11(SB),K;g	O,K;V	al;A	D,76a;B	R,88a;B(M),R;A	D,G
A	l2+16(FP),N
A	l4+24(FP),H
B	F,D;B	M,F;q$-32;S	R;q$32
B	m+0(FP),M
I	40(M),$0;V	ab;L	D,D;V	a6;A	76a,D;B	M,F;U	G,G;X	aa;a6:A	D,80a;B	32(M),R
A	l3+20(FP),K
L	K,K;V	a7;B	88a,K;A(K)(R*1),K;W$28,K;n	K,R;E(R),R;B	64(M),K;g	K,R;z	ak;B	56(M),K;w$4,R;B(R)(K*1),O;B	8(R)(K*1),F;B	Ty11(SB),J;g	O,J;V	aj;B(F),R
A	l0+8(FP),J
A	D,G;U	N,N
A	l4+24(FP),H
B	M,D;q$-32;S	R;q$32
B	m+0(FP),M
I	40(M),$0;V	ab;B	32(M),H;X	a9;a7:A	60a,O;C-124(O),T;Ac$2,(R)(T*1);A	84a,N;A	N,T;A$26254004,(R)(T*1);B	88a,T;A(T)(R*1),T;W$28,T;n	T,R;E(R),R;B	64(M),T;g	T,R;z	ai;B	56(M),T;w$4,R;B(R)(T*1),Y;B	8(R)(T*1),F;B	Ty11(SB),J;g	Y,J;V	ah;B(F),R
A	l0+8(FP),J
A	D,G
A	l4+24(FP),H
B	M,D;q$-32;S	R;q$32
B	m+0(FP),M
I	40(M),$0;V	ab;A	D,68a;L	D,D;Z	a8;B	M,D;A	84a,J;B D,(f);A J,8a;S ·gcasmFwdFn34747(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;A	84a,J
A	l3+20(FP),G
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn34462(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	ab;B	D,M;a8:B	M,D;A	84a,J;B D,(f);A J,8a;S ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	ab;B	32(D),H;B	D,M;A	68a,D;a9:A	80a,J;A	J,N;A(H)(N*1),N;W$4,N;n	N,H;E(H),H;B	64(M),N;g	N,H;z	ag;B	56(M),N;w$4,H;B(H)(N*1),R;B	8(H)(N*1),F;B	Ty4(SB),H;g	R,H;V	af;A	D,64a;B(F),G;B	M,D;q$-32;S	G;q$32
B	m+0(FP),D
I	40(D),$0;V	ab;A	76a,D
B	m+0(FP),F
A	64a,G;aa:A	G,72a;A	D,J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	ac;ab:U	D,D
A D,r0+32(FP)
d
ac:B	G,D;A	60a,R;A	72a,G;X	ae;ad:U	G,G;ae:A	R,80(D);A	G,D
A D,r0+32(FP)
d
af:B	R,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);ah:B	Y,D;B	Ty2(SB),G;S	Tsig(SB);ai:S	Tbnd(SB);aj:B	O,D;B	Ty2(SB),G;S	Tsig(SB);ak:S	Tbnd(SB);al:B	O,D;B	K,J;B	Ty2(SB),G;S	Tsig(SB);am:S	Tbnd(SB);an:X	an

TEXT ·Fn34922(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;I	J,$55295;AO	a0;A	J,H;l$4,J;j$268435454,J;B	·_consts+1616(SB),N;W	N,J;k(J)(F*1),J;A	H,N;j$31,H;C(H)(J*4),J;X	a6;a0:I	J,$65535;AO	a3;I	J,$56320;AF	a1;A$640,D;X	a2;a1:U	D,D;a2:A	J,H;l$4,J;j$268435454,J;W	D,J;B	·_consts+1616(SB),N;W	N,J;k(J)(F*1),J;A	H,N;j$31,H;C(H)(J*4),J;X	a6;a3:I	J,$1114111;z	a4;A$4756,D;X	a5;a4:A	J,H;l$10,J;j$4194302,J;B	·_consts+1624(SB),N;W	N,J;k(J)(F*1),J;A	H,N;l$4,H;j$126,H;C(H)(J*2),J;B	·_consts+1616(SB),H;W	H,J;k(J)(F*1),J;A	N,H;j$31,N;C(N)(J*4),J;A	J,D;A	H,J;a5:A	J,N;A	D,J;a6:B	·_consts+1616(SB),H;C(H)(J*2),J;A	J,J;k(J)(F*1),F;E	F,G;A$1,F;y	G,F;L$28672,F;Z	a7;A$1,J;X	a9;a7:I	N,$159;AT	a8;U	J,J;X	a9;a8:A	N,G;j$-4,N;C-9(G),F;I	N,$28;AQ	BL;P	BL,J;I	G,$133;AQ	CL;P	CL,G;AC	G,J;I	F,$5;BQ	CL;P	CL,G;AC	G,J;a9:A	J,D
A D,r0+16(FP)
d

TEXT ·Fn34931(SB),$0-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AZ	AL,(D);L	G,G;Z	a6;B	32(D),D;I	J,$55295;AO	a0;A	J,F;l$4,J;j$268435454,J;B	·_consts+1632(SB),H;W	H,J;k(J)(D*1),J;j$31,F;C(F)(J*4),F;X	a5;a0:I	J,$65535;AO	a3;I	J,$56320;AF	a1;A$640,F;X	a2;a1:U	F,F;a2:A	J,H;l$4,J;j$268435454,J;W	J,F;B	·_consts+1632(SB),J;W	J,F;k(F)(D*1),F;j$31,H;C(H)(F*4),F;X	a5;a3:I	J,$1114111;z	a4;A$6052,F;X	a5;a4:A	J,F;l$10,J;j$4194302,J;B	·_consts+1640(SB),H;W	H,J;k(J)(D*1),J;A	F,H;l$4,F;j$126,F;C(F)(J*2),F;B	·_consts+1632(SB),J;W	J,F;k(F)(D*1),F;j$31,H;C(H)(F*4),F;a5:C	2(G),J;Ac$0,(D)(J*1);B	·_consts+1632(SB),J;C(J)(F*2),F;A	F,F;k(D)(F*1),F;B	·_consts+1648(SB),J;C(J)(F*4),F;A	F,F;A(D)(F*1),F;A	F,J;l$26,F;A	G,H;t	DL,(D)(H*1);l$24,J;j$3,J;v	G;t	BL,(D)(G*1);a6:
d

TEXT ·Fn34990(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	12(J),H;C	16(J),N;A(N)(F*1),N;A(H)(F*1),H;I	G,N;AJ	a0;A	G,D;X	a1;a0:A	G,D;A	N,G;a1:I	D,H;AJ	a2;A	H,D;X	a3;a2:A	H,D;A	G,H;a3:I	H,N;AJ	a6;C	20(J),G;A(G)(F*1),G;C(G)(H*2),M;A	M,M;k(M)(F*1),M;I	H,D;AT	a5;A	M,R;j$-1024,M;I	M,$56320;Z	a4;A	R,M;X	a5;a4:C(G)(H*2),R;C-2(R),R;A	R,R;k(R)(F*1),R;j$64512,R;I	R,$55296;AQ	R9B;P	R9B,R;u	R,H;C(G)(H*2),R;A	R,R;k(R)(F*1),M;a5:W$8,J;A	H,(F)(J*1);A	M,J;j$64512,M;I	M,$55296;V	a7;C	1(H),M;I	N,M;Z	a7;C(G)(H*2),G;C	2(G),G;A	G,G;k(F)(G*1),G;A	G,F;j$64512,G;I	G,$56320;V	a7;y$10,J;C(J)(F*1),D;C-56613888(D),D
A D,r0+16(FP)
d
a6:C	8(J),G;A	H,(F)(G*1);A$65535,J;a7:A	J,D
A D,r0+16(FP)
d

TEXT ·Fn34992(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	8(J),F;A(F)(G*1),H;C	16(J),N;A(N)(G*1),N;I	N,H;AT	a1;C	1(H),M;A	M,(G)(F*1);W$20,J;A(J)(G*1),J;C(J)(H*2),R;A	R,R;k(R)(G*1),R;j$64512,R;I	R,$55296;V	a0;I	N,M;Z	a0;C(J)(H*2),R;C	2(R),R;A	R,R;k(R)(G*1),R;j$64512,R;I	R,$56320;V	a0;C	2(H),M;A	M,(G)(F*1);a0:I	M,N;Al	a2;a1:A	N,(G)(F*1);A$65535,H;X	a3;a2:C(J)(M*2),F;A	F,F;k(F)(G*1),F;A	F,H;j$64512,F;I	F,$55296;V	a3;C	1(M),F;I	N,F;Z	a3;C(J)(M*2),F;C	2(F),F;A	F,F;k(F)(G*1),G;A	G,F;j$64512,G;I	G,$56320;Z	a4;a3:A	H,D
A D,r0+16(FP)
d
a4:y$10,H;C(H)(F*1),D;C-56613888(D),D
A D,r0+16(FP)
d

TEXT ·Fn35106(SB),$80-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(J),H;A(H)(F*1),M;C	12(J),R;A(R)(F*1),N;I	N,M;AO	a0;A$8,D;X	a4;a0:A	N,R;u	M,R;I	R,$3;AR	a2;L	R,R;Z	a1
A	J,l0+8(FP)
A	G,l1+12(FP)
B	F,64a;A	H,60a;A	N,52a;A	R,56a;C	4(J),H;A(F)(H*1),J;W$37,J;A	M,G;A	R,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB)
A	l1+12(FP),G
B	64a,F
A	l0+8(FP),J
A	60a,H;A	52a,N;A	56a,R;a1:A	N,(F)(H*1);W$4,J;A(F)(J*1),J;W$36,J;t	R9B,(F)(J*1);A$11,D;X	a4;a2:C	3(M),N;C	2(M),R;C	1(M),K;P(K)(F*1),K;A	M,O;P(F)(O*1),T;W$4,M;y$16,K;y$24,T;AC	K,T;P(N)(F*1),N;P(R)(F*1),R;A	M,(F)(H*1);I	T,$1114111;AO	a3;y$8,R;AC	N,R;AC	T,R;A	R,H;j$2095104,R;I	R,$55296;V	a5;a3:W$4,J;A(F)(J*1),H;A(F)(O*1),N;W$37,H;A	N,(F)(H*1);A(F)(J*1),J;W$36,J;t$4,(F)(J*1);A$12,D;a4:A	G,G;A	D,(F)(G*1);A$65535,H;a5:A	H,D
A D,r0+16(FP)
d

TEXT ·Fn35191(SB),$0-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;y$12,G;y$6,N;AC	H,N;AC	G,N;C	16(J),M;A(F)(M*1),M;I	M,N;AT	a4;A	J,M;W$22,J;P(F)(J*1),J;A(F)(M*1),M;L	J,J;Z	a0;A$128,D;X	a1;a0:A$2040,D;a1:AU$14,G;C(M)(G*2),J;W	D,J;A	J,J;k(J)(F*1),J;A	N,R;l$8,N;j$62,N;W	M,N;C(N)(J*2),J;A	J,J;n	F,J;AD(J),J;L	J,J;Al	a2;k	J,G;l$3,R;j$62,R;C(R)(M*1),J;C(J)(G*2),G;A	G,G;k(G)(F*1),G;X	a3;a2:A	R,N;l$4,R;j$31,R;j$32767,J;C(M)(J*2),J;l$2,R;j$6,R;l$3,N;A	N,M;j$48,N;W	N,J;W	R,J;A	J,N;k(N)(F*1),G;j$14,M;C(M)(J*1),J;C	2(J),J;A	J,J;k(J)(F*1),F;C	2(M),J;E	J,J;A	G,D;B	J,G;y	G,D;j$196608,D;AC	F,D;A	D,G;a3:j$15,H;C(H)(G*1),D
A D,r0+24(FP)
d
a4:C	12(J),G;A(G)(F*1),D;W$-2,D
A D,r0+24(FP)
d

TEXT ·Fn35204(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	80(D),F;C-80(F),H;A	H,80(D);C	52(J),H;A(G)(H*1),N;L	N,N;V	a0;U	G,G;X	a4;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,60a;A	H,68a;C-4(F),H;A$0,(G)(H*1);W$-12,F;A	F,F;B	F,72a;A$9325885,(G)(F*1);A$9325885,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,J;C-8(J),H;A	D,(F)(H*1);A	68a,H;A(H)(F*1),N;I	D,N;V	a1;L	D,D;Z	a6
A	l0+8(FP),M
A	M,R;A(F)(R*1),R;B	72a,K;A(F)(K*1),K;A	R,O;X	a9;a1:
A	l0+8(FP),H
A	H,M;A(F)(M*1),R;a2:C-76(J),F;A	F,64a;C-4(J),N;B	G,D;A	F,J;A	R,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn35311(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),J
A	64a,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn34265(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;A	60a,F;C-68(F),H;P(H)(G*1),H;L	H,H;Z	a3;W$-76,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;B	G,D;A	60a,F;a3:A$1,G;a4:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a5:U	D,D
A D,r0+16(FP)
d
a6:I	N,$3;AT	a7;A$3,(F)(H*1)
A	l0+8(FP),H
A	H,N;A(N)(F*1),N;W$3,N;A	N,N;t$0,(F)(N*1);a7:C-20(J),H;A	H,H;B	H,72a;A$9424170,(F)(H*1);B	G,D;A$9424170,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,H;C-16(H),N;A	D,(F)(N*1);B	72a,N;A(N)(F*1),F;W$-4,H
A	l0+8(FP),J
A	D,N;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn34270(SB);E 24a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	G,D;A	60a,F;X	a3;a8:AK	D;v	R;v	K;a9:A	R,T;P(T)(F*1),T;A	K,Y;P(Y)(F*1),Y;I	Y,T;V	aa;I	D,$1;V	a8;U	T,T;X	ab;aa:u	Y,T;ab:L	T,T;Z	a6;A	O,R;X	a2

TEXT ·Fn35332(SB),$96-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(J),H;A(H)(F*1),N;A	J,M;B	M,72a;A(F)(M*1),F;I	F,N;V	a5;C(N)(N*1),F;I	N,$8;A$32,R;AW	R,F;L	F,F;AR	a0;U	D,D;X	a9;a0:A	H,68a;A	N,60a;A	F,56a;A	F,J;y$2,J;B D,(f);A J,8a;S ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;L	D,D;V	a1;U	D,D;X	a9;a1:A	D,52a;B	32(G),F;A	60a,H;L	H,H;AR	a2;A	56a,N;A	68a,M;X	a3;a2:A	68a,M;A(M)(F*1),R;I	R,H;Ag	H,R;A	56a,N;I	R,N;A	N,H;As	R,H;y$2,H;L	H,H;Z	a3;B	F,80a
A	l0+8(FP),M
W$4,M;A(M)(F*1),F;A	D,J;A	H,N;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	52a,D
B	m+0(FP),G
B	80a,F;A	56a,N;A	68a,M;a3:
A	l0+8(FP),H
C	12(H),R;P(F)(R*1),K;L	K,K;Z	a4;A	R,64a;W$4,H;A(H)(F*1),J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),F;A	52a,D
B	m+0(FP),G
A	l0+8(FP),H
A	56a,N;A	68a,M;A	64a,R;a4:t$1,(F)(R*1);A	N,(F)(M*1);C	4(H),N;A	D,(F)(N*1);B	G,D;a5:A$8,J;B D,(f);A J,8a;S ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	a7;a6:U	D,D
A D,r0+16(FP)
d
a7:B	32(G),G;L	D,D;Z	a8
A	l1+12(FP),F
A	F,F;B(G)(F*1),F;A	D,J;B	F,(G)(J*1);a8:B	72a,F;A(F)(G*1),J;C	1(J),H;A	H,(G)(F*1)
A	l0+8(FP),F
W$4,F;A(F)(G*1),F;C(F)(J*4),F;A	F,F;A	D,(G)(F*1);a9:
A D,r0+16(FP)
d

TEXT ·Fn35349(SB),$104-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	N,H;A(H)(F*1),N;L	N,N;AT	a0;U	D,D;X	aa;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	H,88a;C	16(J),H;A	H,84a;B$0,(F)(H*1);C	8(J),H;B$0,(F)(H*1);A	J,H;B$0,(F)(H*1);C	24(J),H;A	H,80a;A$-1,(F)(H*1);A	G,J;A$9137603,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn37934(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;V	a1;U	D,D;X	aa;a1:A	D,76a;A	D,J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn37949(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;A	D,60a;B	G,D;A	76a,J;U	G,G;A$2,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37948(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a8;A	76a,J;B D,(f);A J,8a;S ·gcasmFwdFn37949(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;A	D,68a;B	G,D;A	76a,J;A	60a,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37948(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a8;B	32(D),G;A	76a,J;C	68(J),F;A(F)(G*1),F;L	F,F;AJ	a2;A	J,F;A(G)(F*1),G;X	a4;a2:B D,(f);A J,8a;S ·gcasmFwdFn37920(SB);E 16a,D;A	76a,J;A	J,G
B	m+0(FP),F
n	32(F),G;A(G),G;L	D,D;V	a3;B	F,D;X	a4;a3:A	G,64a;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn37921(SB)
B	m+0(FP),D
A	76a,J;A	64a,G;a4:l$5,G;j$1,G;U$1,G;P	CL,G;A	68a,F;I	F,$21;SETGE	SIB;P	SIB,H;L	G,H;V	a5;B D,(f);A J,8a;S ·gcasmFwdFn37923(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;U	D,D
A D,r0+24(FP)
d
a5:A	F,J;B D,(f);A J,8a;S ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;L	D,D;V	a6;B	G,D;A	76a,J;B D,(f);A J,8a;S ·gcasmFwdFn37923(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;B	32(G),G;B	88a,F;A$7,(G)(F*1);U	D,D
A D,r0+24(FP)
d
a6:A	D,72a;A	D,J;A	68a,N;A	76a,H;B	G,D;A$1,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn37944(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;A	68a,G;I	D,G;Z	a7;B	F,D;A	72a,J;B D,(f);A J,8a;S ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A	76a,J;B D,(f);A J,8a;S ·gcasmFwdFn37923(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;U	D,D
A D,r0+24(FP)
d
a7:B	F,D;A	76a,J;B D,(f);A J,8a;S ·gcasmFwdFn37923(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	a9;a8:U	D,D
A D,r0+24(FP)
d
a9:B	32(G),G;A	80a,F;A	68a,J;A	J,(G)(F*1);A	84a,F;A	72a,J;A	J,(G)(F*1)
A	l0+8(FP),F
C	4(F),H;A	J,(G)(H*1);W$20,F;A	J,(G)(F*1);A$1,D;aa:
A D,r0+24(FP)
d

TEXT ·Fn35487(SB),$104-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),F;A	M,M;A(M)(F*1),F;L	F,F;AR	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
B	M,80a;B D,(f);A J,8a;S ·gcasmFwdFn35438(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	ac;B	32(G),G;B	G,88a
A	l3+20(FP),F
W$16,F;A(F)(G*1),D;A$2,J;A D,(f);A J,4a;S Hp126(SB);E 8a,D;L	D,D;AT	a0;A	D,60a
A	l3+20(FP),H
B	88a,G;U	F,F;A$-1,J;X	a4;a0:B	88a,D;a1:
A	l0+8(FP),G
W$20,G;P(D)(G*1),G;AE$0,G;AF	a2;B	80a,G;A(D)(G*1),F;L	F,F;AR	a2;A$7,(D)(G*1);a2:
d
a3:A	M,F;a4:C	8(H),M;A(M)(G*1),M;C(M)(F*8),R;A	R,R;A(R)(G*1),R;C(M)(F*8),M;C	4(M),M;A	M,M;A(M)(G*1),M;AK	M;I	R,M;AR	aa;A	F,68a;A	M,56a;C-1(R),N;X	a6;a5:A	60a,D;A	68a,F
A	l3+20(FP),H
A	K,M;A	R,N;a6:
B	m+0(FP),R
B	64(R),K
A	l1+12(FP),O
E	O,T;g	K,T;z	ae;B	56(R),K;w$4,T;B(K)(T*1),Y;B	8(K)(T*1),K;B	Ty5(SB),T;g	Y,T;V	ad;A	N,64a;A	J,72a;C	1(N),J;A	J,76a;B(K),H;B	R,D
A	l2+16(FP),G
B	K,F;q$-32;S	H;q$32
B	m+0(FP),H
I	40(H),$0;V	ac;B	32(H),M;L	D,D;Z	a7;A	72a,J;L	J,J;A	76a,R;As	R,J;X	a9;a7:A	72a,G;L	G,G;AJ	a8;A	76a,R;A	G,J;X	a9;a8:B	H,D
A	l0+8(FP),J
A	64a,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn35404(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	ac;B	32(D),M;B	D,H;A	76a,R;A$-1,J;a9:A	56a,K;I	R,K;V	a5;A	60a,D;A	68a,F
A	l3+20(FP),H
B	M,G;aa:C	1(F),M;I	D,M;V	a3;L	J,J;AJ	ab;B	G,D;X	a1;ab:
B	m+0(FP),D
A	J,G;A$1114111,N
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn35404(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ac;B	32(F),D;X	a1;ac:
d
ad:B	Y,D;B	T,J;B	Ty2(SB),G;S	Tsig(SB);ae:S	Tbnd(SB);Ad	D,D

TEXT ·Fn35511(SB),$0-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;C	4(J),M;Ac$0,(F)(M*1);A	J,R;A$26254004,(F)(R*1);L	G,G;Z	a2;I	H,N;Al	a1;I	N,$-1;Al	a1;L	H,H;Al	a1;I	N,$-1;V	a3;L	H,H;Z	a0;C(H)(H*1),N;A	G,D;X	a8;a0:A	G,D;X	a6;a1:Ac$1,(F)(M*1);C	12(J),G;B$0,(F)(G*1);A	J,D
A D,r0+24(FP)
d
a2:Ac$2,(F)(M*1);A	J,D
A D,r0+24(FP)
d
a3:I	N,$1023;AR	a4;y$5,N;X	a5;a4:C	8(J),R;A	N,(F)(R*1);A$65504,N;a5:C	16(J),R;A	G,(F)(R*1);Ac	N,(F)(M*1);C	12(J),G;A	H,(F)(G*1);A	J,D
A D,r0+24(FP)
d
a6:u	D,G;AU$1,G;A	G,N;A	D,G;X	a3;a7:W$-2,N;W$2,G;a8:A	G,R;k(F)(R*1),R;L	R,R;Z	a6;I	N,$2;V	a7;C(D)(H*2),G;X	a6

TEXT ·Fn35554(SB),$96-20
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	4(J),K;k(F)(K*1),O;L$17,O;Z	a0;U	c,c;X	a9;a0:C	8(J),T;AD	O,O;A(T)(F*1),T;L	O,O;Al	a1;A	O,T;l$5,T;a1:A	K,84a;C	12(J),Y;A(Y)(F*1),Y;C	6(J),c;A	c,76a;L$2,O;A	K,G;A$29,K;s	K,Y;I	T,Y;AJ	a5;C	16(J),K;A(K)(F*1),K;AE$1,O;AF	a2;A	c,H;X	a3;a2:A	c,H;A	K,c;a3:AE$3,O;AF	a4;C(c)(T*2),K;A	K,K;k(F)(K*1),F;L	F,F;V	a6;X	a9;a4:AE$2,O;AF	a8;W$-4,K;A	K,K;A(F)(K*1),K;I	K,$1;V	a6;X	a8;a5:I	T,$2147483647;V	a6;U	c,c;X	a9;a6:
B	D,m+0(FP)
A	J,l0+8(FP)
A	T,80a;C	1(T),G;A$-1,N;A$1,H;U	M,M;A	M,R;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn35509(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	aa;L	D,D;V	a7;U	c,c;X	a9;a7:B	32(F),F
A	l0+8(FP),G
W$16,G;A(G)(F*1),c;A	84a,G;P(F)(G*1),G;L$2,G;A	76a,G;s	G,c;A	80a,T;a8:C(c)(T*2),G;A	G,G;Ac$0,(F)(G*1);a9:A	c,D
A D,r0+16(FP)
d
aa:U	D,D
A D,r0+16(FP)
d

TEXT ·Fn35597(SB),$56-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),G;A	80(D),J;A	J,40a;C-16(J),F;A	F,80(D);C-4(J),F;A	F,44a;A$0,(G)(F*1);W$-4,J;B D,(f);A J,8a;S ·gcasmFwdFn34499(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	ac;B	32(G),F;A	44a,J;A(J)(F*1),J;L	J,J;AR	aa
A	l1+12(FP),J
A	J,H;j$-1024,J;I	J,$55296;Z	a8;C	32(D),J;A(J)(F*1),J;C	4(J),N;A(N)(F*1),N;I	H,$65535;AO	a0;A	J,J;A	H,M;l$5,H;j$134217726,H;W(F)(J*1),H;A	H,J;k(J)(F*1),J;j$63,M;W	M,J;X	a7;a0:I	H,$1114111;AO	a6;C	16(J),M;A(M)(F*1),M;I	M,H;AR	a1;W$12,J;A(F)(J*1),J;W$-2,J;X	a7;a1:A	J,M;W$22,J;P(F)(J*1),J;A(M)(F*1),M;L	J,J;Z	a2;A$128,J;X	a3;a2:A$2040,J;a3:A	H,R;l$14,H;C(M)(H*2),H;W	H,J;A	J,J;k(J)(F*1),J;A	R,H;l$8,R;j$62,R;W	M,R;C(R)(J*2),J;A	J,J;n	F,J;AD(J),J;L	J,J;Al	a4;k	J,J;A	H,R;l$3,H;j$62,H;W	M,H;C(H)(J*2),J;A	J,J;k(J)(F*1),J;X	a5;a4:A	H,R;l$4,H;j$31,H;j$32767,J;C(M)(J*2),M;l$2,H;j$6,H;A	R,K;l$3,R;A	R,O;j$48,R;W	R,M;W	M,H;A	H,M;k(M)(F*1),J;j$14,O;C(O)(H*1),H;C	2(H),H;A	H,H;k(H)(F*1),H;C	2(O),M;E	M,M;B	G,R;B	M,G;y	G,J;j$196608,J;AC	H,J;B	R,G;A	K,R;a5:j$15,R;W	R,J;X	a7;a6:C	12(J),H;A(F)(H*1),J;AK	J;a7:C(N)(J*2),J;A	J,J;k(J)(F*1),J;X	a9;a8:A$1,J;a9:k	J,J;C	14(D),H;k(H)(F*1),H;C	26(D),N;k(N)(F*1),F;I	H,J;SETLS	SIB;P	SIB,H;I	F,J;Az	DL;P	DL,F;j	F,H;X	ab;aa:U	H,H;ab:A	40a,F;A	F,80(G);A	H,D
A D,r0+24(FP)
d
ac:U	D,D
A D,r0+24(FP)
d

TEXT ·Fn3566(SB),$96-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,64a;W$-16,G;A	G,80(D);U	J,J;B D,(f);A J,8a;S ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),F
A	l0+8(FP),J
C	28(J),H;A(F)(H*1),H;I	H,$1;V	a7;C	56(J),H;P(F)(H*1),H;C	48(J),M;I	H,$4;V	a0;A	M,G;B(G)(F*1),G;A	64a,H;C-8(H),N;B	G,(F)(N*1);X	a1;a0:A	M,72a;A	64a,G;W$-8,G;A	M,J;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a6;B	32(F),G;B	F,D
A	l0+8(FP),J
B	G,F;a1:C	16(J),G;A(G)(F*1),J;A	J,68a;W$-16,J;B D,(f);A J,8a;S ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),F;A	68a,H;W$-8,H;A	H,H;A(H)(F*1),J;L	J,J;Z	a5;A	64a,H;C-8(H),M;B(M)(F*1),M;B	M,R;ROLQ$36,M;DECQ	M;g	M,$6;AH	a2;A$1,J;A$9288690,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;X	aa;a2:B	R,80a;A	80(D),G;A	G,76a;C-16(G),H;A	H,80(D);C-4(G),H;A$0,(F)(H*1);W$-4,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn33911(SB);E 16a,D;L	D,D;Z	a3
B	m+0(FP),G
B	32(G),F;C	24(D),J;B	80a,H;A	H,(F)(J*1);W$8,D;AC$16,(F)(D*1);X	a4;a3:
B	m+0(FP),G
a4:A	76a,D;A	D,80(G);B	G,F;X	aa;a5:U	J,J;A$8664634,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;X	aa;a6:B	F,D;A$9,G;A$1,F;A	72a,J;X	a8;a7:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$1,G;U	F,F;U	J,J;a8:U	N,N;A	N,H;A	J,M;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Z	aa;a9:
d
aa:A	64a,D;A	D,80(F)
d

TEXT ·Fn35681(SB),$104-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	G,H;A(H)(F*1),F;L	F,F;AT	a0;U	D,D;X	a4;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	H,88a;A$224,J;B D,(f);A J,8a;S ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;A	D,80a;B	G,D;A$28,J;B D,(f);A J,8a;S ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;L	D,D;A$0,H;A	80a,J;s	J,H;L	H,H;V	a1;B	88a,H;A$7,(F)(H*1);A	D,J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A	80a,J;B D,(f);A J,8a;S ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;U	D,D
A D,r0+16(FP)
d
a1:A	D,84a;B	·_consts+1656(SB),H;A(F)(H*1),H;C	24(D),M;A	H,(F)(M*1);B	·_consts+1664(SB),H;B(H)(F*1),H;C	16(D),M;B	H,(F)(M*1);B	·_consts+1672(SB),H;B(H)(F*1),H;C	8(D),M;B	H,(F)(M*1);B	·_consts+1680(SB),H;B(H)(F*1),H;A	D,M;B	H,(F)(M*1);B	G,D;U	G,G;A$224,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB)
B	m+0(FP),D
U	J,J
A	l0+8(FP),G
A$8428450,N;A$2,H
A	l1+12(FP),M
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn35657(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a5;A	D,76a;A	D,J;A$8593504,G;A	80a,N
A	l1+12(FP),H
B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn35666(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;B	88a,F;A(F)(G*1),F;L	F,F;AR	a2;A	84a,F;C	4(F),H;A	80a,N;A	N,(G)(H*1);X	a3;a2:A	80a,J;B D,(f);A J,8a;S ·gcasmFwdFn35641(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A	80a,J;B D,(f);A J,8a;S ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A	84a,J;B D,(f);A J,8a;S ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;U	F,F;a3:A	F,72a;A	76a,J;B D,(f);A J,8a;S ·gcasmFwdFn35641(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;A	72a,D;a4:
A D,r0+16(FP)
d
a5:U	D,D
A D,r0+16(FP)
d

TEXT ·Fn3572(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,64a;C-16(N),M;A	M,80(D);A	M,R;B$0,(F)(R*1);C	28(J),K;A(F)(K*1),K;I	K,$1;V	a4;C	56(J),K;P(F)(K*1),K;W$48,J;I	K,$6;V	a0;A	J,H;A(H)(F*1),H;C-4(N),M;A	H,(F)(M*1);U	M,M;X	a2;a0:I	K,$4;V	a1;C-4(N),M;A$0,(F)(M*1);A	J,M;B(M)(F*1),M;B	M,(F)(R*1);U	H,H;X	a2;a1:
A	G,l1+12(FP)
B	R,72a;A	J,68a;C-4(N),G;A	M,N;A$1,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn11533(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;Z	a3;B	32(F),R;A	64a,K;C-4(K),O;B	72a,T;B(T)(R*1),M;A(O)(R*1),H;B	F,D
A	l1+12(FP),G
a2:A	G,J;A	H,G;B	M,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·gcasmFwdFn3575(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;X	a6;a3:B	F,D;A$9,G;A$1,F;A$28,J;A	68a,H;X	a5;a4:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$1,G;U	F,F;U	J,J;U	H,H;a5:U	N,N;A	H,M;A	J,H;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a7;A$-1,D;a6:A	64a,G;A	G,80(F)
A D,r0+16(FP)
d
a7:U	D,D
A D,r0+16(FP)
d

TEXT ·Fn35880(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	N,H;A(F)(H*1),N;L	N,N;AR	a7;C	4(J),N;A(N)(F*1),M;I	M,$-2;AT	a6;C	8(J),R;A(R)(F*1),K;I	K,M;AT	a0;C	12(J),D;A(F)(D*1),D;X	a1;a0:I	K,$1073741824;AJ	a5;W	K,K;v	M;I	M,K;As	K,M;I	M,$536870912;AF	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	H,56a;A	N,52a;A	R,48a;A	M,40a;C	12(J),H;A	H,44a;A(F)(H*1),J;A	M,G;y$2,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn34279(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),G;L	D,D;Z	a2;A	48a,F;A	40a,J;A	J,(G)(F*1);A	44a,F;A	D,(G)(F*1);A	52a,F;A(F)(G*1),M
A	l0+8(FP),J
A	F,N;B	G,F
A	l1+12(FP),G
a1:C(D)(M*4),D;A	D,D;A$0,(F)(D*1);C	12(J),D;A(F)(D*1),D;A(F)(N*1),J;C(D)(J*4),D;A	D,D;A	G,(F)(D*1);v(F)(N*1);X	a7;a2:B	56a,D;A$7,(G)(D*1)
d
a3:
d
a4:A$1,(F)(H*1)
d
a5:A$1,(F)(H*1)
d
a6:A$1,(F)(H*1)
d
a7:
d

TEXT ·Fn3590(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,68a;W$-16,G;A	G,80(D);U	J,J;B D,(f);A J,8a;S ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),F
A	l0+8(FP),J
C	28(J),H;A(F)(H*1),H;I	H,$2;V	a7;C	56(J),H;P(H)(F*1),H;C	48(J),M;I	H,$4;V	a0;A	M,H;B(F)(H*1),H;A	68a,N;C-8(N),M;B	H,(F)(M*1);X	a1;a0:A	M,76a;A	68a,G;W$-8,G;A	M,J;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a5;B	32(F),H;B	F,D
A	l0+8(FP),J
A	68a,N;B	H,F;a1:C	72(J),H;P(H)(F*1),H;W$64,J;I	H,$6;V	a2;A	J,H;A(F)(H*1),H;X	a3;a2:A	J,72a;A$2,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a4;B	32(F),H;A	68a,N;B	H,F;A	D,H
B	m+0(FP),D
a3:W$-8,N;A(F)(N*1),J;C	20(H),G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn34588(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),G
A	l1+12(FP),J
C	8(J),H;A$4,(G)(H*1);A	J,J;E	D,D;B	D,(G)(J*1);X	aa;a4:A	72a,D;A$2,G;A$4,J;X	a6;a5:A	76a,D;A$1,G;U	J,J;a6:A$9,H;X	a8;a7:A$2,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	D,F;A$1,H;U	G,G;U	J,J;U	D,D;a8:U	N,N;A	D,M;B	F,D;A	J,F;A	H,J;A	F,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Z	aa;a9:
d
aa:A	68a,D;A	D,80(F)
d

TEXT ·Fn36003(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;U	G,G;X	a1;a0:A	H,G;a1:C	4(G),H;C(G)(J*1),N;A	N,N;A(F)(N*1),N;L	N,N;V	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,J;U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn36085(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a3;B	32(F),G
A	l0+8(FP),H
A	H,N;A(N)(G*1),N;L	N,N;Z	a2;A	D,60a;U	G,G;U	J,J;X	a7;a2:U	F,F;X	a5;a3:U	D,D;a4:
A D,r0+16(FP)
d
a5:C(D)(F*4),F;A	F,F;A$0,(G)(F*1);X	a4;a6:W$4,G;B	H,F;A	M,N;A	R,J;a7:A	G,56a;A	J,52a;B	F,D;A	N,J;B D,(f);A J,8a;S ·gcasmFwdFn36095(SB);E 16a,D;A	60a,J;A	56a,G;C(G)(J*1),F
B	m+0(FP),H
I	40(H),$0;V	a9;B	32(H),N;A	F,F;A	D,(N)(F*1);L	D,D;Z	a8
A	l0+8(FP),F
C(F)(G*1),M;C	4(M),M;A	M,M;A(M)(N*1),M;A	52a,R;v	R;L	M,M;V	a6;A	J,D;A	R,F;B	N,G;X	a5;a8:A	52a,F;L	F,F;Z	aa;C(G)(J*1),M;C-4(M),M;v	F;X	ac;a9:U	D,D
A D,r0+16(FP)
d
aa:B	H,D;U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn36083(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;U	D,D
A D,r0+16(FP)
d
ab:B	32(D),N;A	48a,M;W$-4,M;B	D,H;ac:A	M,48a;A	F,44a;A	M,F;A(N)(F*1),J;B	H,D;U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn36083(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A	44a,F;AK	F;I	F,$1;AR	ab;A	60a,J;B	D,H;X	aa

TEXT ·Fn36279(SB),$48-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),R;A	J,K;n	K,R;E(R),R;B	64(D),O;g	O,R;z	ag;B	56(D),O;w$4,R;B(R)(O*1),T;B	8(R)(O*1),F;B	Ty1(SB),R;g	T,R;V	af
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
B	K,32a;B(F),H;A	G,J;S	H
B	m+0(FP),G
I	40(G),$0;V	a6
A	l1+12(FP),H
W	D,H
A	l2+16(FP),N
I	N,H;z	a0;B	32(G),M;X	a2;a0:U	D,D
A D,r0+32(FP)
d
a1:B	32(G),M;a2:
A	l0+8(FP),R
C	20(R),K;n	K,M;E(M),M;B	64(G),K;g	K,M;z	ae;B	56(G),K;w$4,M;B(M)(K*1),D;B	8(M)(K*1),F;B	Ty5(SB),J;g	D,J;V	ad;A	H,28a;B(F),M;B	G,D;A	H,J;A	N,G;S	M
B	m+0(FP),H
I	40(H),$0;V	a6;B	32(H),N;U	G,G;A$1085,F;a3:C(G)(F*1),M;l$1,M;C(M)(M*2),R;B	·_consts+1688(SB),K;C(K)(R*4),R;A	R,R;A(R)(N*1),R;I	R,D;AF	a4;C	1(M),G;I	R,D;a4:AH	a5;A	M,F;a5:I	F,G;AO	a3;I	G,$1084;AO	a9;C(G)(G*2),M;B	·_consts+1696(SB),R;C(R)(M*4),R;A	R,R;A(R)(N*1),R;I	R,D;AO	a8;B	·_consts+1704(SB),R;C(R)(M*4),M;A	M,M;A(N)(M*1),M;I	M,$18;AO	aa;E	M,G;A$1,R;y	G,R;L$262224,R;Z	aa;B	32a,M;n	M,N;E(N),N;B	64(H),R;g	R,N;z	ac;B	56(H),R;w$4,N;B(N)(R*1),D;B	8(N)(R*1),F;B	Ty1(SB),J;g	D,J;V	ab;B(F),G;B	H,D;A	28a,J;S	G
B	m+0(FP),G
I	40(G),$0;V	a6;A	28a,H;W	D,H
A	l2+16(FP),N
I	N,H;AO	a1;X	a7;a6:U	D,D
A D,r0+32(FP)
d
a7:U	D,D
A D,r0+32(FP)
d
a8:U	M,M;X	aa;a9:U	M,M;aa:
A	l3+20(FP),G
A	G,G;A	D,(N)(G*1)
A	l4+24(FP),G
A	G,G;A	M,(N)(G*1);A$1,D
A D,r0+32(FP)
d
ab:B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);ad:B	Ty2(SB),G;S	Tsig(SB);ae:S	Tbnd(SB);af:B	T,D;B	R,J;B	Ty2(SB),G;S	Tsig(SB);ag:S	Tbnd(SB);Ad	D,D

TEXT ·Fn36566(SB),$0-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
AZ	AL,(D);L	G,G;Z	a1;B	32(D),F;I	G,$1;Z	a0;A	G,G;A	J,D;A$-1,H;U	N,N;X	a5;a0:A$-1,D;U	G,G;X	a2;a1:U	D,D
A D,r0+24(FP)
d
a2:W	J,G;A	G,G;P(G)(F*1),G;U	D,G;P	CL,G;B	·_consts+1712(SB),J;C(J)(G*4),G;A	G,G;l$8,D;U(F)(G*1),D;a3:Aa	D;l$16,D;j$32767,D
A D,r0+24(FP)
d
a4:W$2,J;a5:A	J,M;P(M)(F*1),M;U	H,M;P	R8B,M;B	·_consts+1712(SB),R;C(R)(M*4),M;A	M,M;l$8,H;U(F)(M*1),H;C	1(J),M;A	M,M;P(M)(F*1),M;U	H,M;P	R8B,M;C(R)(M*4),M;A	M,M;l$8,H;U(F)(M*1),H;n$2,N;A$4294967294,M;ANDQ	G,M;g	M,N;V	a4;AE$0,G;AH	a6;A	H,D;X	a3;a6:A	D,J;A	H,D;B	N,G;X	a2

TEXT ·Fn36615(SB),$112-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
A	80(D),F;A	F,56a;W$-16,F;A	F,84a;A	F,80(D);A	G,J;A$8785111,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn37990(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	a0
A	l2+16(FP),M
A	M,M;P(H)(M*1),M;I	M,$49;A$8671197,N;A$8913242,M;AW	M,N;A$8969060,D;X	a1;a0:
A	l2+16(FP),N
A	l1+12(FP),D
a1:
A	l0+8(FP),M
A	M,R;A(R)(H*1),R;L	R,R;Z	a2;A	D,68a;A	N,80a;X	a6;a2:A	84a,N;A	N,M;A	D,(H)(M*1);B	F,D
A	l3+20(FP),J
A$9590219,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn36718(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;U	D,D;a3:A	56a,G;A	G,80(F)
A D,r0+32(FP)
d
a4:U	D,D
A D,r0+32(FP)
d
a5:A	68a,D
B	m+0(FP),F
A	M,R;A	H,M;a6:A	M,76a;A	R,J;A	D,G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn37990(SB);E 16a,D;L	D,D;Z	a7
B	m+0(FP),D
B	32(D),F;A	76a,H;W$28,H;A	H,M;A(M)(F*1),M;L	M,M;V	a5;A	68a,D;B	F,H
B	m+0(FP),F
X	a2;a7:
A	l4+24(FP),F
L	F,F;Z	a9
B	m+0(FP),D
A	80a,J
A	l3+20(FP),G
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn36616(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;Z	a8;B	32(F),G;X	ac;a8:U	D,D;X	a3;a9:
B	m+0(FP),D
A	80a,J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D;A	D,52a;C	1(D),J;A	J,64a
B	m+0(FP),D
B D,(f);A J,8a;S ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	ab;A	52a,H;I	H,$-1;V	aa;L	D,D;X	ab;aa:A	D,72a;B	F,96a;A	D,J;A	64a,N;B	G,D;A	80a,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	72a,F;L	F,F;A	F,D
B	m+0(FP),G
B	96a,F;ab:Z	ad;B	F,G
B	m+0(FP),F
ac:A	D,60a;A	76a,H;W$12,H;A	H,H;B	H,88a;A(G)(H*1),J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),G;B	88a,H;A	60a,N;A	N,(G)(H*1);A	76a,D;X	a3;ad:B	G,D
A	l3+20(FP),J
A$8402340,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn36718(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;U	D,D;X	a3

TEXT ·Fn36852(SB),$64-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
AZ	AL,(D);L	J,J;V	a0;A$-1,D;X	ad;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;C	4(J),M;A(M)(F*1),M;I	M,$2;AR	a3;L	M,M;Z	a2;I	M,$1;Z	a1;I	M,$2;V	a8;A	J,M;A(F)(M*1),J;A$24236332,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18689(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;X	a6;a1:A	J,M;A(F)(M*1),J;A$24236220,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18689(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;X	a6;a2:A	J,M;A(F)(M*1),J;A$24267732,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18689(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a6;X	aa;a3:I	M,$3;Z	a5;I	M,$4;Z	a4;I	M,$5;V	a8;A	J,M;A(F)(M*1),J;A$24236892,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18689(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;X	a6;a4:A	J,M;A(F)(M*1),J;A$24236780,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18689(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;X	a6;a5:A	J,M;A(F)(M*1),J;A$24236444,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn18689(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;a6:L	D,D;AT	a7;U	D,D;X	ad;a7:B	F,D;a8:B D,(f);S ·gcasmFwdFn17917(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	aa;L	D,D;V	a9;B	32(G),G;U	D,D;X	ac;a9:A	D,J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn17923(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	ab;aa:U	D,D
A D,r0+24(FP)
d
ab:B	32(G),G;ac:
A	l0+8(FP),F
C	8(F),J;A$2,(G)(J*1);W$12,F;A	D,(G)(F*1);A$-1,D;ad:
A D,r0+24(FP)
d

TEXT ·Fn36870(SB),$96-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	80(D),H;C-1072(H),M;A	M,80(D);C-1060(H),M;A	N,(F)(M*1);L	J,J;V	a0;B	·_consts+16(SB),G;A$28,(F)(G*1);A$-1,G;X	a5;a0:
B	D,m+0(FP)
A	H,60a;C-4(H),M;A	M,84a;t$0,(F)(M*1);C-8(H),M;A	M,80a;A$0,(F)(M*1);C-12(H),M;A	M,76a;A	J,(F)(M*1);C-16(H),M;C-32(H),R;A	R,(F)(M*1);C-1056(H),M;C-20(H),R;A	R,72a;A	M,(F)(R*1);C-24(H),R;A	R,68a;A	M,(F)(R*1);C-24(H),J;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn36863(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;A	84a,M;P(F)(M*1),M;L	M,M;V	a4;A	68a,R;A(R)(F*1),N;A	72a,R;A(R)(F*1),J;I	J,N;V	a1;L	M,M;X	a4;a1:u	J,N;A	N,64a;A	76a,M;A(M)(F*1),H;A$1,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:U	D,D
A D,r0+24(FP)
d
a3:B	32(F),G;A	80a,J;A(J)(G*1),G;W	D,G;A	64a,J;I	D,J;A$-1,J;s	J,G;B	F,D;A	60a,H;X	a5;a4:A	80a,J;A(J)(F*1),G;A$-1,F;s	F,G;A	60a,H;a5:A	H,80(D);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn37248(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),D;I	J,$9389057;Z	a1;L	J,J;V	a0;A$-1,F;X	a2;a0:A	J,F;A$9389057,H;X	bx;a1:U	F,F;a2:L	F,F;Z	a4;I	J,$8932719;Z	a7;L	J,J;V	a3;A$-1,F;X	a8;a3:A	J,F;A$8932719,H;X	bu;a4:A$26753856,F;a5:C	4(F),J;A(J)(D*1),J;A	G,G;A	J,(D)(G*1);C	8(F),G;A(G)(D*1),G;A	N,F;A	G,(D)(F*1);a6:
d
a7:U	F,F;a8:L	F,F;Z	aa;I	J,$8517950;Z	ab;L	J,J;V	a9;A$-1,F;X	ac;a9:A	J,F;A$8517950,H;X	br;aa:A$26753868,F;X	a5;ab:U	F,F;ac:L	F,F;Z	ae;I	J,$8566016;Z	af;L	J,J;V	ad;A$-1,F;X	ag;ad:A	J,F;A$8566016,H;X	bo;ae:A$26753880,F;X	a5;af:U	F,F;ag:L	F,F;Z	ai;I	J,$9424174;Z	aj;L	J,J;V	ah;A$-1,F;X	ak;ah:A	J,F;A$9424174,H;X	bl;ai:A$26753892,F;X	a5;aj:U	F,F;ak:L	F,F;Z	am;I	J,$8517961;Z	an;L	J,J;V	al;A$-1,F;X	ao;al:A	J,F;A$8517961,H;X	bi;am:A$26753904,F;X	a5;an:U	F,F;ao:L	F,F;Z	aq;I	J,$8566026;Z	ar;L	J,J;V	ap;A$-1,F;X	as;ap:A	J,F;A$8566026,H;X	bf;aq:A$26753916,F;X	a5;ar:U	F,F;as:L	F,F;Z	au;I	J,$8932729;Z	av;L	J,J;V	at;A$-1,F;X	aw;at:A	J,F;A$8932729,H;X	bc;au:A$26753928,F;X	a5;av:U	F,F;aw:L	F,F;Z	ay;I	J,$9433037;Z	az;L	J,J;V	ax;A$-1,F;X	b0;ax:A	J,F;A$9433037,H;X	b9;ay:A$26753940,F;X	a5;az:U	F,F;b0:L	F,F;Z	b2;I	J,$9412165;Z	b3;L	J,J;Z	b1;A$9412165,F;X	b6;b1:A$-1,F;X	b4;b2:A$26753952,F;X	a5;b3:U	F,F;b4:L	F,F;V	a6;A$26753964,F;X	a5;b5:v	J;v	F;b6:A	J,H;P(H)(D*1),H;A	F,M;P(M)(D*1),M;B	·_consts+1720(SB),R;W	R,H;P(H)(D*1),H;W	M,R;P(R)(D*1),R;u	R,H;L	H,H;V	b7;L	M,M;V	b5;X	b3;b7:A	H,F;X	b4;b8:v	J;v	H;b9:A	J,M;P(M)(D*1),M;A	H,R;P(R)(D*1),R;B	·_consts+1720(SB),K;W	K,M;P(M)(D*1),M;W	R,K;P(K)(D*1),K;u	K,M;L	M,M;V	ba;L	R,R;V	b8;A	F,J;X	az;ba:A	F,J;A	M,F;X	b0;bb:v	J;v	H;bc:A	J,M;P(M)(D*1),M;A	H,R;P(R)(D*1),R;B	·_consts+1720(SB),K;W	K,M;P(M)(D*1),M;W	R,K;P(K)(D*1),K;u	K,M;L	M,M;V	bd;L	R,R;V	bb;A	F,J;X	av;bd:A	F,J;A	M,F;X	aw;be:v	J;v	H;bf:A	J,M;P(M)(D*1),M;B	·_consts+1720(SB),R;W	R,M;P(M)(D*1),M;A	H,K;P(K)(D*1),K;W	K,R;P(R)(D*1),R;u	R,M;L	M,M;V	bg;L	K,K;V	be;A	F,J;X	ar;bg:A	F,J;A	M,F;X	as;bh:v	J;v	H;bi:A	J,M;P(M)(D*1),M;B	·_consts+1720(SB),R;W	R,M;P(M)(D*1),M;A	H,K;P(K)(D*1),K;W	K,R;P(R)(D*1),R;u	R,M;L	M,M;V	bj;L	K,K;V	bh;A	F,J;X	an;bj:A	F,J;A	M,F;X	ao;bk:v	J;v	H;bl:A	J,M;P(M)(D*1),M;A	H,R;P(R)(D*1),R;B	·_consts+1720(SB),K;W	K,M;P(M)(D*1),M;W	R,K;P(K)(D*1),K;u	K,M;L	M,M;V	bm;L	R,R;V	bk;A	F,J;X	aj;bm:A	F,J;A	M,F;X	ak;bn:v	J;v	H;bo:A	J,M;P(M)(D*1),M;A	H,R;P(R)(D*1),R;B	·_consts+1720(SB),K;W	K,M;P(M)(D*1),M;W	R,K;P(K)(D*1),K;u	K,M;L	M,M;V	bp;L	R,R;V	bn;A	F,J;X	af;bp:A	F,J;A	M,F;X	ag;bq:v	J;v	H;br:A	J,M;P(M)(D*1),M;A	H,R;P(R)(D*1),R;B	·_consts+1720(SB),K;W	K,M;P(M)(D*1),M;W	R,K;P(K)(D*1),K;u	K,M;L	M,M;V	bs;L	R,R;V	bq;A	F,J;X	ab;bs:A	F,J;A	M,F;X	ac;bt:v	J;v	H;bu:A	J,M;P(M)(D*1),M;A	H,R;P(R)(D*1),R;B	·_consts+1720(SB),K;W	K,M;P(M)(D*1),M;W	R,K;P(K)(D*1),K;u	K,M;L	M,M;V	bv;L	R,R;V	bt;A	F,J;X	a7;bv:A	F,J;A	M,F;X	a8;bw:v	J;v	H;bx:A	J,M;P(M)(D*1),M;B	·_consts+1720(SB),R;W	R,M;P(M)(D*1),M;A	H,K;P(K)(D*1),K;W	K,R;P(R)(D*1),R;u	R,M;L	M,M;V	by;L	K,K;V	bw;A	F,J;X	a1;by:A	F,J;A	M,F;X	a2

TEXT ·Fn37410(SB),$96-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;A	F,76a;C-16(F),H;A	H,80(D);C-4(F),H;A	H,60a;I	F,$4;V	a2;A$4,J;B D,(f);A J,8a;S ·gcasmFwdFn38022(SB);E 16a,D;L	D,D;V	a0
B	m+0(FP),D
B	32(D),F;B	D,G;A	76a,M;U	D,D;X	a5;a0:A	D,56a
B	m+0(FP),D
A$24,J;B D,(f);A J,8a;S ·gcasmFwdFn38022(SB);E 16a,D;L	D,D;Z	a1
B	m+0(FP),F
B	32(F),M;B	F,G;B	M,F;A	56a,J;X	a4;a1:
B	m+0(FP),D
A	56a,J;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	76a,M;U	D,D;B	G,F
B	m+0(FP),G
X	a5;a2:A$24,J;B D,(f);A J,8a;S ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;V	a3;A	76a,M;U	D,D;X	a5;a3:A	60a,J;a4:C	16(D),H;B$0,(F)(H*1);C	8(D),H;B$4,(F)(H*1);C	4(D),H;A	J,(F)(H*1);A	D,H;t$1,(F)(H*1);C	1(D),H;n	F,H;A	76a,M;I	M,$4;AQ(H);a5:L	D,D;Z	a6;A	D,72a
A	l1+12(FP),H
L	H,H;Z	a8
A	l2+16(FP),R
X	ab;a6:A$-1,D;a7:A	M,80(G)
A D,r0+24(FP)
d
a8:U	J,J;a9:A	J,64a;C	1(D),H;P(F)(H*1),H;I	H,$1;V	aa;C	4(D),H;A(F)(H*1),J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB);A	72a,D
B	m+0(FP),G
aa:A	D,J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),G
A	76a,M;A	64a,D;X	a7;ab:C	4(H),K;A(F)(K*1),K;j	R,K;L$768,K;Z	ah;C	16(D),K;B$0,(F)(K*1);A	D,O;t$1,(F)(O*1);C	8(H),T;B(F)(K*1),Y;C	8(D),c;k(F)(T*1),T;g	Y,$-3;AO	ac;AS	2(Y),J;B(F)(c*1),N;g	N,J;AH	ac;C	4(D),N;A(F)(N*1),N;L	N,N;Z	ad;A	T,84a;B	J,(F)(K*1);C(N)(Y*1),J;l$8,T;C(N)(Y*1),Y;C	1(Y),Y;A	Y,Y;t	R12B,(F)(Y*1);A	J,T;A	84a,Y;t	R13B,(F)(T*1);X	ad;ac:t$0,(F)(O*1);ad:C	10(H),T;P(F)(O*1),Y;k(T)(F*1),J;I	Y,$1;V	ae;B(F)(K*1),Y;g	Y,$-3;AO	ae;AS	2(Y),N;B(F)(c*1),c;g	c,N;AH	ae;C	4(D),c;A(F)(c*1),c;L	c,c;Z	af;B	N,(F)(K*1);C(c)(Y*1),K;A	J,N;l$8,J;C(c)(Y*1),Y;C	1(Y),Y;A	Y,Y;t	BL,(F)(Y*1);A	K,K;t	DIB,(F)(K*1);X	af;ae:t$0,(F)(O*1);af:P(F)(O*1),K;L	K,K;Z	al;A	H,68a;A	T,80a;B	G,D
A	l0+8(FP),J
A	60a,G;A$4,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·Fn37437(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ak;B	32(F),H;L	D,D;Al	aj;A	80a,M;k(H)(M*1),N;AY	N,N;V	ag;A	72a,D;B	F,G;A	76a,M
A	l2+16(FP),R
B	H,F;A	68a,H;X	ah;ag:A	68a,M;W$12,M;A(M)(H*1),G;B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;B N,16a;S ·Fn37437(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ak;B	32(F),H;L	D,D;Al	ai;A	72a,D;B	F,G;A	76a,M
A	l2+16(FP),R
B	H,F;A	68a,H;ah:A	H,H;A(F)(H*1),H;L	H,H;V	ab;X	a8;ai:A	72a,D;B	F,G;A	76a,M;B	H,F;A$-1,J;X	a9;aj:A	72a,D;B	F,G;A	76a,M;B	H,F;A$-1,J;X	a9;ak:U	D,D
A D,r0+24(FP)
d
al:
A	l0+8(FP),H
I	H,$-8;Z	am;C	8(H),N;W$12,H;A$0,(F)(H*1);A	N,H;A$20,(F)(H*1);am:A$-1,J;X	a9

TEXT ·Fn37437(SB),$208-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B l2+16(FP),N
B	32(D),F;A	J,M;A(M)(F*1),R;AY	N,N;Al	a1;C	36(R),K;A(F)(K*1),K;I	K,$1;V	a1;B	M,192a;A	R,J;A$11,H;B D,(f);A J,8a;A G,12a;B N,16a;A H,24a;S ·gcasmFwdFn37455(SB);B 32a,D
B	m+0(FP),F
I	40(F),$0;V	a0;B	32(F),G
A	l0+8(FP),J
B	l2+16(FP),N
B	192a,M;B	D,H;B	G,F
B	m+0(FP),D
A	l1+12(FP),G
X	a3;a0:U	D,D
A D,r0+24(FP)
d
a1:I	R,$-12;Z	a2;C	12(R),H;W$16,R;A$0,(F)(R*1);A	H,H;A$18,(F)(H*1);a2:B$-1,H;a3:AY	H,H;Al	a6;g	N,H;V	a4;W$100,J;A(F)(J*1),H;L	H,H;Z	aa;AY	N,N;Z	aa;A	J,156a;A	H,H;A(F)(H*1),H;U	D,D;X	ac;a4:I	J,$-8;Z	a5;C	8(J),G;W$12,J;A$27,(F)(J*1);A	G,G;A$6,(F)(G*1);a5:A$-1,D
A D,r0+24(FP)
d
a6:A(F)(M*1),G;C	8(J),H;L	G,G;V	a7;I	J,$-8;Z	a9;A	H,G;A$18,(F)(G*1);U	D,D;X	a8;a7:A	H,76a;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn37471(SB);E 16a,D
A	l0+8(FP),G
I	G,$-8;Z	a9
B	m+0(FP),J
B	32(J),F;A	D,J;A(J)(F*1),J;A	76a,H;A	H,H;A	J,(F)(H*1);C	4(D),J;A(J)(F*1),J;A	J,D;A	G,J;a8:C	12(J),G;A	D,(F)(G*1);a9:A$-1,D
A D,r0+24(FP)
d
aa:U	D,D
A D,r0+24(FP)
d
ab:B	N,D;B	M,N;ac:B	N,M;BF	D,N;C(D)(G*1),R;A$4294967295,K;g	K,N;AO	ad;A$4294967295,N;ad:L	R,R;V	ae;U	H,H;X	ap;ae:Aa	H;I	N,$23;AH	al;L$3,R;V	af;B	N,O;X	aj;af:A	R,R;P(F)(R*1),R;U	H,R;P	R9B,R;B	·_consts+1728(SB),O;C(O)(R*4),R;A	R,R;l$8,H;C(G)(D*1),T;C	1(T),T;U(F)(R*1),H;L$3,T;V	ag;C-1(N),O;A	T,R;A	O,Y;B	N,O;A	Y,N;X	aj;ag:C(G)(D*1),R;C	1(R),R;A	R,R;P(F)(R*1),R;U	H,R;P	R9B,R;C(O)(R*4),R;A	R,R;l$8,H;C(G)(D*1),T;C	2(T),T;U(F)(R*1),H;L$3,T;V	ah;C-2(N),O;A	T,R;A	O,Y;B	N,O;A	Y,N;X	aj;ah:C(G)(D*1),R;C	2(R),R;A	R,R;P(F)(R*1),R;U	H,R;P	R9B,R;C(O)(R*4),R;A	R,R;l$8,H;C(G)(D*1),T;C	3(T),T;U(F)(R*1),H;L$3,T;V	ai;C-3(N),O;A	T,R;A	O,Y;B	N,O;A	Y,N;X	aj;ai:C(G)(D*1),T;C	3(T),T;A	T,T;P(F)(T*1),T;U	H,T;P	R12B,T;C(O)(T*4),O;A	O,O;l$8,H;C(G)(D*1),R;C	4(R),R;C-4(N),T;U(F)(O*1),H;B	N,O;A	T,N;aj:B	D,160a;B	O,184a;A	N,T;A$3435973837,Y;At	Y,T;Am$36,T;I	T,$1;V	ak;U	Y,Y;U	c,c;U	K,K;A	K,112a;U	K,K;A	K,108a;A$4294967295,K;X	au;ak:A	N,80a;B	T,176a;A	R,88a;C-1(T),Y;A	R,c;U	R,R;A	R,92a;U	c,c;A	c,96a;U	R,R;A	R,104a;U	R,R;A	R,100a;A	88a,R;A	R,c;X	at;al:B	N,O;am:I	N,$8;AF	ar;an:L	N,N;Z	ao;A	R,T;P(F)(T*1),T;U	H,T;P	R12B,T;B	·_consts+1728(SB),Y;C(Y)(T*4),T;A	T,T;l$8,H;U(F)(T*1),H;I	N,$1;Z	ao;C	1(R),T;P(F)(T*1),T;U	H,T;P	R12B,T;C(Y)(T*4),T;A	T,T;l$8,H;U(F)(T*1),H;I	N,$2;Z	ao;C	2(R),T;P(F)(T*1),T;U	H,T;P	R12B,T;C(Y)(T*4),T;A	T,T;l$8,H;U(F)(T*1),H;I	N,$3;Z	ao;C	3(R),T;P(F)(T*1),T;U	H,T;P	R12B,T;C(Y)(T*4),T;A	T,T;l$8,H;U(F)(T*1),H;I	N,$4;Z	ao;C	4(R),T;P(F)(T*1),T;U	H,T;P	R12B,T;C(Y)(T*4),T;A	T,T;l$8,H;U(F)(T*1),H;I	N,$5;Z	ao;C	5(R),T;P(F)(T*1),T;U	H,T;P	R12B,T;C(Y)(T*4),T;A	T,T;l$8,H;U(F)(T*1),H;I	N,$6;Z	ao;C	6(R),N;P(F)(N*1),N;U	H,N;P	DIB,N;C(Y)(N*4),N;A	N,N;l$8,H;U(F)(N*1),H;ao:Aa	H;B	O,N;ap:A(F)(J*1),R;A	H,(F)(R*1);n	D,N;g	M,N;AO	ab;X	aa;aq:
B	l2+16(FP),M
A$4294967295,K;A	G,R
A	l1+12(FP),G
ar:A	R,T;P(F)(T*1),T;U	H,T;P	R12B,T;l$8,H;C	1(R),Y;A	Y,Y;P(F)(Y*1),Y;C	2(R),c;A	c,c;P(F)(c*1),c;C	3(R),K;A	K,K;P(F)(K*1),K;C	4(R),G;A	G,G;P(F)(G*1),G;B	·_consts+1728(SB),M;C(M)(T*4),T;A	T,T;U(F)(T*1),H;U	H,Y;P	R13B,T;C(M)(T*4),T;A	T,T;l$8,H;U(F)(T*1),H;U	H,c;P	R15B,T;C(M)(T*4),T;A	T,T;l$8,H;U(F)(T*1),H;U	H,K;P	R10B,K;C(M)(K*4),K;A	K,K;l$8,H;U(F)(K*1),H;U	H,G;P	CL,G;C(M)(G*4),G;A	G,G;l$8,H;U(F)(G*1),H;C	5(R),G;A	G,G;P(F)(G*1),G;U	H,G;P	CL,G;C(M)(G*4),G;A	G,G;l$8,H;U(F)(G*1),H;C	6(R),G;A	G,G;P(F)(G*1),G;U	H,G;P	CL,G;C(M)(G*4),G;A	G,G;l$8,H;U(F)(G*1),H;C	7(R),G;A	G,G;P(F)(G*1),G;U	H,G;P	CL,G;C(M)(G*4),G;A	G,G;l$8,H;U(F)(G*1),H;C	8(R),G;W$-8,N;I	N,$7;AO	aq
B	l2+16(FP),M
A$4294967295,K;A	G,R
A	l1+12(FP),G
X	an;as:C-1(H),Y;A	84a,R;W$20,R;A$4294967295,K;B	184a,O;B	176a,T;A	M,H;A	G,92a;A	J,96a;A	c,104a;A	N,100a
A	l1+12(FP),G
A	156a,J;A	80a,N
B	l2+16(FP),M
A	88a,c;at:A	R,84a;A	Y,116a;A	R,K;U(F)(K*1),H;A	H,132a;A	H,K;l$22,H;j$1020,H;l$14,K;j$1020,K;A	K,152a;A	132a,G;l$6,G;j$1020,G;A	132a,M;P	R8B,M;C	16(R),D;A	D,D;A	92a,O;U(F)(D*1),O;A	O,128a;A	O,D;l$22,O;j$1020,O;l$14,D;j$1020,D;A	D,148a;A	128a,J;l$6,J;j$1020,J;A	128a,N;P	DIB,N;C	12(R),c;A	c,c;A	96a,T;U(F)(c*1),T;A	T,124a;A	T,c;l$22,T;j$1020,T;l$14,c;j$1020,c;A	c,144a;A	124a,Y;l$6,Y;j$1020,Y;B	·_consts+1752(SB),c;B	c,192a;W	c,G;W	c,J;W	c,Y;A	124a,K;P	R10B,K;B	·_consts+1760(SB),D;B	D,168a;C(D)(M*4),M;A	M,M;A(F)(M*1),M;U(F)(G*1),M;C(D)(N*4),G;A	G,G;A(F)(G*1),G;U(F)(J*1),G;C(D)(K*4),J;A	J,J;A(F)(J*1),J;U(F)(Y*1),J;C	8(R),N;A	N,N;A	104a,K;U(F)(N*1),K;A	K,120a;A	K,N;l$22,K;j$1020,K;A	N,Y;l$14,N;j$1020,N;l$6,Y;j$1020,Y;W	c,Y;A	120a,c;P	R15B,c;C(D)(c*4),c;A	c,c;A(F)(c*1),c;U(F)(Y*1),c;C	4(R),Y;A	Y,Y;A	100a,R;U(F)(Y*1),R;A	R,Y;l$22,R;j$1020,R;B	·_consts+1736(SB),D;W	D,H;W	D,O;W	D,T;W	D,K;W	D,R;A	R,140a;A	Y,D;l$14,Y;j$1020,Y;A	Y,136a;B	·_consts+1744(SB),R;A	152a,Y;W	R,Y;U(F)(Y*1),M;U(F)(H*1),M;A	148a,H;W	R,H;U(F)(H*1),G;U(F)(O*1),G;A	144a,H;W	R,H;U(F)(H*1),J;U(F)(T*1),J;C(R)(N*1),H;U(F)(H*1),c;U(F)(K*1),c;A	136a,H;W	R,H;A	D,N;l$6,D;j$1020,D;B	192a,R;W	D,R;P	DIB,N;B	168a,K;C(K)(N*4),N;A	N,N;A(F)(N*1),N;U(F)(R*1),N;U(F)(H*1),N;A	140a,H;U(F)(H*1),N;A	116a,H;I	H,$1;V	as;B	176a,H;C(H)(H*4),K;A	88a,O;C(O)(K*4),R;C-20(R),R;A$4294967295,K;B	184a,O;B	H,T;A	M,H;A	N,Y;A	J,112a;A	G,108a
A	l1+12(FP),G
A	156a,J;A	80a,N
B	l2+16(FP),M
au:C	16(R),K;C	12(R),G;C	8(R),M;C	4(R),D;A	R,O;U(F)(O*1),H;P	SIB,O;l$8,H;B	·_consts+1728(SB),J;C(J)(O*4),O;A	O,O;U(F)(O*1),H;P	SIB,O;C(J)(O*4),O;A	O,O;l$8,H;U(F)(O*1),H;P	SIB,O;C(J)(O*4),O;A	O,O;l$8,H;U(F)(O*1),H;P	SIB,O;C(J)(O*4),O;A	O,O;U(F)(O*1),Y;U(F)(D*1),Y;l$8,H;U	Y,H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;U(F)(Y*1),c;U(F)(M*1),c;l$8,H;U	c,H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;A	112a,c;U(F)(Y*1),c;U(F)(G*1),c;l$8,H;U	c,H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;A	108a,c;U(F)(Y*1),c;U(F)(K*1),c;l$8,H;U	c,H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;l$8,H;U(F)(Y*1),H;P	SIB,Y;C(J)(Y*4),Y;A	Y,Y;Ak$-20,T,T;l$8,H;W$20,R;W	T,N;U(F)(Y*1),H;B	160a,D
A	l1+12(FP),G
A	156a,J
B	l2+16(FP),M
A$4294967295,K;B	184a,O;X	am

TEXT ·Fn37492(SB),$0-32
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B l3+24(FP),H
A	80(D),F;C-16(F),M;B	32(D),R;A	M,80(D);AY	H,H;Z	a0
B	D,m+0(FP)
A	G,M;X	a2;a0:A	F,80(D)
d
a1:DECQ	H;v	N;v	G;a2:A	N,K;P(R)(K*1),K;L	M,M;Z	a3;C	8(J),O;A(R)(O*1),O;A	O,T;j$65533,O;U$3,O;AC$2,T;Ah	O,T;l$8,T;U	T,K;A	G,O;t	R10B,(R)(O*1);a3:C-1(F),O;t	R10B,(R)(O*1);A	J,K;A(R)(K*1),T;C-1(F),Y;I	F,$1;V	a4;U	T,T;X	a5;a4:A	Y,c;P(R)(c*1),c;U	T,c;P	R15B,c;B	·_consts+1728(SB),D;C(D)(c*4),D;A	D,D;l$8,T;U(R)(D*1),T;Aa	T
B	m+0(FP),D
a5:Aa	T;A	T,(R)(K*1);C	4(J),K;P	R12B,T;W(R)(K*1),T;Ak$134775813,T,T;v	T;A	T,(R)(K*1);l$24,T;t	R12B,(R)(O*1);C	8(J),K;A(R)(K*1),O;I	F,$1;V	a6;U	O,O;X	a7;a6:A	Y,T;P(R)(T*1),T;U	O,T;P	R12B,T;B	·_consts+1728(SB),Y;C(Y)(T*4),T;A	T,T;l$8,O;U(R)(T*1),O;Aa	O;a7:Aa	O;A	O,(R)(K*1);g	H,$1;V	a1;X	a0

TEXT ·Fn37875(SB),$0-20
Q
B m+0(FP),D
BK l0+8(FP),X0
AZ	AL,(D);A	X0,G;l$20,G;j$2047,G;I	G,$1067;AH	a1;BK	·gcf32_ff800000(SB),X1;UCOMISS	X1,X0;V	a0;JPS	a0;AI	X1,X1;X	a2;a0:I	G,$2040;AF	a5;BK	·gcf32_42b17217(SB),X1;UCOMISS	X1,X0;AO	a4;BK	·gcf32_c2cff1b4(SB),X1;UCOMISS	X0,X1;AO	a3;a1:B	32(D),D;B	·_consts+1768(SB),G;r(D)(G*1),X1;B	·_consts+1776(SB),G;n	D,G;B	·_consts+1784(SB),F;r(D)(F*1),X2;B	·_consts+1792(SB),F;n	D,F;B	·_consts+1800(SB),J;r(D)(J*1),X3;B	·_consts+1808(SB),J;CVTSS2SD	X0,X4;AM(G),X4;AV	X2,X5;AG	X4,X2;AV	X2,X6;BA	X5,X2;BA	X2,X4;AM	X4,X1;AG(F),X1;AV	X4,X2;AM	X4,X4;AM	X4,X1;AM	X2,X3;r	·gcf64_3ff0000000000000(SB),X2;AG	X3,X2;AG	X2,X1;B	X6,G;B	G,F;j$31,G;C(J)(G*8),G;A	G,G;w$47,F;n(D)(G*1),F;B	F,X2;AM	X1,X2;CVTSD2SS	X2,X1;a2:AV	X1,X0
BK X0,r0+16(FP)
d
a3:AI	X0,X0
BK X0,r0+16(FP)
d
a4:BK	·gcf32_7f800000(SB),X0
BK X0,r0+16(FP)
d
a5:ADDSS	X0,X0
BK X0,r0+16(FP)
d

TEXT ·Fn38005(SB),$0-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-32(H),N;C-8(H),M;B$0,(F)(M*1);C-16(H),M;B$0,(F)(M*1);C-24(H),M;B$0,(F)(M*1);A	N,N;B$0,(F)(N*1);A	G,N;P(N)(F*1),N;L	N,N;Z	a1;C	1(G),M;P(M)(F*1),M;L	M,M;Z	a0;C	1(G),M;X	a5;a0:U	D,D;X	a3;a1:U	D,D
A D,r0+16(FP)
d
a2:v	D;a3:C(D)(J*1),G;A	G,G;P(G)(F*1),G;I	G,N;Z	a2
A D,r0+16(FP)
d
a4:v	M;a5:A	N,R;l$3,N;j$28,N;C(N)(H*1),N;C-32(N),N;A	N,N;AS(F)(N*1),K;E(K),K;E	R,G;A$1,R;y	G,R;E	R,R;BG	R,K;A	K,(F)(N*1);A	M,N;P(N)(F*1),N;L	N,N;V	a4;A	J,G;P(G)(F*1),G;L	G,G;Z	a6;A	J,D;X	a9;a6:A	J,D;a7:u	D,J;A	J,D
A D,r0+16(FP)
d
a8:A	G,N;A	J,G;A	N,J;a9:A	G,N;l$3,G;j$28,G;C(G)(H*1),G;C-32(G),G;A	G,G;A(F)(G*1),G;E	N,N;AE	N,G;AF	a7;C	1(J),G;A	G,J;P(J)(F*1),J;L	J,J;V	a8;A	G,J;X	a7

TEXT ·Fn3846(SB),$88-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;A	80(D),H;A	H,76a;C-32(H),M;A	M,64a;A	M,80(D);C	4(J),R;C	56(G),K;A(K)(F*1),K;A(R)(F*1),R;A	R,72a;I	K,$27;V	a0
A	N,l2+16(FP)
C	132(J),M;A(M)(F*1),J;C-16(H),M;A$21374448,(F)(M*1);C-16(H),N;A$8720978,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn3805(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),F
A	l0+8(FP),J
A	76a,H
A	l2+16(FP),N
A	64a,M;A	72a,R;a0:C	4(R),K;A(F)(K*1),O;L	O,O;Z	a4;I	N,O;Z	a4;C	24(O),T;C	24(N),Y;C	8(N),c;A(F)(c*1),c;A(T)(F*1),T;A(Y)(F*1),G;L	c,c;V	a1;A	G,60a;A	T,c;j$511,T;j$511,G;W	G,T;A	c,G;j$261632,c;A	60a,M;j$261632,M;W	c,M;j$133955584,G;A	60a,c;j$133955584,c;W	G,c;A	H,G;A	60a,H;j$-134217728,H;AC	c,H;AC	H,M;AC	M,T;A	G,H;A	64a,M;X	a3;a1:C	12(R),c;A(F)(c*1),c;I	c,$1;V	a2;AC	G,T;X	a3;a2:I	G,T;Av	T,G;A	G,T;a3:A	T,(F)(Y*1);a4:A	R,T;A(F)(T*1),Y;L	Y,Y;Z	a5;C	4(N),c;A(F)(c*1),c;W$28,c;A	Y,(F)(c*1);a5:A	N,(F)(K*1);X	a8;a6:U	D,D
A D,r0+24(FP)
d
a7:A	Y,N;a8:C	16(N),Y;A(F)(Y*1),Y;L	Y,Y;V	a7;A	N,(F)(T*1);C	8(N),T;A(F)(T*1),T;C	8(R),Y;A	T,(F)(Y*1);L	T,T;Z	ab;C	24(T),Y;A	T,T;A(F)(T*1),T;A(F)(Y*1),Y;I	T,$7;V	a9;C(Y)(Y*8),T;y$2,T;W$21373696,T;X	aa;a9:C(Y)(Y*8),T;y$2,T;W$21374400,T;aa:W$16,T;A(F)(T*1),T;X	ac;ab:U	T,T;ac:C	16(R),Y;A	T,(F)(Y*1);C	12(R),T;A$1,(F)(T*1);L	O,O;V	ai;A(K)(F*1),R;W$4,R;A(R)(F*1),R;A	R,68a;C	132(J),K;A(F)(K*1),J;W$-28,H;W$8,R;A	R,(F)(H*1);A	M,H;A$21374448,(F)(H*1);A$9557548,G;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn3805(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),G;A	68a,J;C	44(J),F;C	40(J),H;A(H)(G*1),N;A(F)(G*1),F;L	N,N;Z	ad;C	44(N),M;A	F,(G)(M*1);ad:L	F,F;Z	ae;C	40(F),M;A	N,(G)(M*1);ae:C	48(J),N;A(N)(G*1),N;A	N,M;A(M)(G*1),R;I	R,J;V	af;A(H)(G*1),H;A	H,(G)(M*1);af:C	4(N),H;A(H)(G*1),N;I	N,J;V	ag;A	F,(G)(H*1);ag:B D,(f);A J,8a;S ·gcasmFwdFn3827(SB)
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),F
A	l0+8(FP),J
C	20(J),H;A(H)(F*1),H;C-52(H),N;C	12(J),M;A(M)(F*1),M;I	M,N;AF	ah;W$16,J;A(J)(F*1),J;I	J,N;z	ah;C-1(H),J;A	J,J;t$1,(F)(J*1);ah:A	72a,J;W$25,J;t$1,(F)(J*1);B	G,D;A	76a,H;ai:A	H,80(D);U	D,D
A D,r0+24(FP)
d

TEXT ·Fn3857(SB),$80-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	4(J),H;A(H)(F*1),H;A	H,64a;C	4(H),N;A	N,68a;A(F)(N*1),M;C	24(M),R;C	8(H),K;A(K)(F*1),K;A(R)(F*1),O;L	K,K;Z	a0;L$133955584,O;V	a2;C	12(H),K;A(K)(F*1),K;AC$262144,O;I	K,$1;A$262144,K;s	K,O;X	a1;a0:A	O,K;j$133955584,K;W$262144,K;j$-133955585,O;AC	K,O;a1:A	O,(F)(R*1);a2:
B	D,m+0(FP)
A	M,J;B D,(f);A J,8a;S ·gcasmFwdFn3826(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),F;L	D,D;Z	a8;A	68a,H;A(F)(H*1),M;C	4(M),R;A(R)(F*1),R;L	R,R;Z	a4;C	40(R),M;A(M)(F*1),K;L	K,K;Z	a3;C	44(K),O;A	D,(F)(O*1);a3:C	40(D),O;A	K,(F)(O*1);C	44(D),K;A	R,(F)(K*1);A	D,(F)(M*1);A(F)(H*1),M;X	a5;a4:A	M,H;A	D,(F)(H*1);a5:C	4(M),H;A	D,(F)(H*1);A	D,H;A$3,(F)(H*1);A	64a,H;W$12,H;A(H)(F*1),M;A$1,(F)(H*1);C	4(D),H;A	M,(F)(H*1)
A	l0+8(FP),H
W$8,H;A(H)(F*1),H;W$4,H;A(F)(H*1),N;C	8(D),F;B	G,D
A	l1+12(FP),J
A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn3909(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;A	D,60a;B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;S ·gcasmFwdFn3865(SB)
B	m+0(FP),G
I	40(G),$0;Z	a7;a6:U	D,D
A D,r0+16(FP)
d
a7:A	60a,D
A D,r0+16(FP)
d
a8:
A	l0+8(FP),G
C	160(G),J;t$0,(F)(J*1);W$164,G;A$2,(F)(G*1);A$1,D
A D,r0+16(FP)
d

TEXT ·Fn388(SB),$88-28
Q
B m+0(FP),D
B l0+8(FP),J
E l1+16(FP),G
E l2+20(FP),N
E l3+24(FP),H
B	32(D),G;B	G,72a;B	J,D;A$86400,J;B D,(f);B J,8a;S ·gcasmH250(SB);B 16a,D;Ay$86400,D,G
B	l0+8(FP),F
BF	G,F;BN$63,F;AS(F)(D*1),G;B	G,40a;AS(F)(D*1),H;AS	719468(H),H;AS(F)(D*1),F;AS	573372(F),F
A	l1+16(FP),N
A	N,N;B	N,64a
A	l3+24(FP),N
A	N,N;B	N,56a
A	l2+20(FP),N
A	N,N;B	N,48a;g	G,$-719468;CMOVQLT	F,H;B	H,D;A$146097,J;B D,(f);B J,8a;S ·gcasmH250(SB);B 16a,D;Ay$-146097,D,G;B	40a,F;AS(G)(F*1),H;AS(G)(F*1),G;AS	719468(G),G;Ay$400,D,F;Am$1,G;B$-5508753709683126372,D;B	F,J;BM	G;Am$9,F;B$-1896998432287073591,D;B	F,N;BM	G;B	F,G;Am$14,F;n	H,F;Am$16,G;n	N,G;BF	G,F;AS	719468(F),G;B$7429236654343298871,D;BM	G;n	G,F;RCRQ$1,F;Am$8,F;AS(J)(F*1),N;Ay$-365,F,F;Am$1,G;B$-5508753709683126372,D;B	F,J;BM	G;Am$9,F;BF	F,H;B$-1886116407755727304,D;BM	G;Am$14,F;AS(H)(F*1),G;n	J,G;AS(G)(G*4),F;AS	3597342(F),F;B$-3014173868253194708,D;B	F,J;BM	F;Am$7,F;Ay$153,F,H;n$2,H;B$-3689348814741910323,D;B	F,M;BM	H;Am$2,F;BF	F,G;n$719469,G;B	64a,F;B	72a,H;B	N,(H)(F*1);B	56a,N;B	G,(H)(N*1);g	J,$1530;B$-9,G;A$3,N;BO	N,G;n	M,G;B	48a,N;B	G,(H)(N*1);g	G,$3;SETLT	CL;P	CL,G;n	G,(H)(F*1)
d

TEXT ·Fn407(SB),$80-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
A	80(D),F;A	96(D),H;A	F,N;u	H,F;I	F,$65536;AJ	a0;S Hp10(SB);X	af;a0:C-32(N),F;A	F,80(D);L	J,J;V	a1;U	G,G;X	ab;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A$9432372,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn38006(SB);E 16a,D;L	D,D;Z	a2
B	m+0(FP),D
U	J,J;A$2,G;A$8583696,N;A	J,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;U	G,G;X	ac;a2:
B	m+0(FP),D
A	l0+8(FP),J
B D,(f);A J,8a;S ·gcasmFwdFn15461(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a9;L	D,D;V	a3;B	G,D;X	a5;a3:B	32(G),F;A	D,H;A(F)(H*1),F;L	F,F;V	a4;A	D,J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn15450(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;X	a5;a4:A	D,68a;B	G,D
A	l0+8(FP),J
U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn15458(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;A	D,64a;B	F,D;A	68a,J;B D,(f);A J,8a;S ·gcasmFwdFn15450(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A	64a,J;L	J,J;Z	a5;A$9136329,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn450(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),H;n	·_consts+8(SB),H;E(H),H;B	64(F),N;g	N,H;z	ae;B	56(F),N;w$4,H;B(N)(H*1),M;B	8(N)(H*1),H;B	Ty4(SB),J;g	M,J;V	ad;A	D,56a;B(H),G;B	F,D;A	64a,J;B	H,F;q$-32;S	G;q$32
B	m+0(FP),D
I	40(D),$0;V	a9;A	56a,F;L	F,F;V	a7;a5:
A	l0+8(FP),J
A$9136329,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn450(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;V	a6;B	F,D;U	G,G;X	ab;a6:A	D,F
B	m+0(FP),D
a7:A	F,60a;A$177,J;A$176,G;A	F,N
A	l1+12(FP),H
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn15561(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a8;A	D,G;B	F,D;X	ab;a8:B	F,D;A	60a,J;A$3,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11207(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	aa;a9:U	D,D
A D,r0+24(FP)
d
aa:B	F,D;U	G,G;ab:B	D,F;ac:W$32,80(F);A	G,D
A D,r0+24(FP)
d
ad:B	M,D;B	Ty2(SB),G;S	Tsig(SB);ae:S	Tbnd(SB);af:X	af

TEXT ·Fn4305(SB),$72-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	16(J),H;A(H)(F*1),M;C	8(M),R;A(R)(F*1),R;L	R,R;Z	a0
B	D,m+0(FP)
A	M,K;A(K)(F*1),K;C(K)(R*4),K;C-4(K),K;A	R,N;X	a2;a0:
d
a1:AK	R;W$-4,K;a2:A	K,O;A(O)(F*1),T;C	12(T),Y;W$4,T;A(T)(F*1),T;C	40(G),c;A(c)(F*1),c;A(Y)(F*1),Y;I	c,T;V	a3;I	Y,$2;Z	a8;a3:I	T,$197;z	a4;A$2,O;X	a6;a4:I	Y,$7;z	a5;A$2,O;X	a6;a5:y$5,T;C(T)(Y*4),O;C	27810752(O),O;A	O,O;A(O)(F*1),O;AE$1,O;BQ	R11B;P	R11B,O;a6:AE$0,O;AH	a7;I	R,$1;V	a1;X	a0;a7:A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn4265(SB)
B	m+0(FP),F
I	40(F),$0;V	ak;X	a0;a8:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,52a;B	O,56a;A	c,48a;X	aa;a9:
A	l0+8(FP),J
B	56a,O;A	48a,c;B	G,F;A	H,M
A	l1+12(FP),G
A	52a,H;aa:A	M,R;A(R)(F*1),R;C(R)(N*4),R;C-4(R),R;A	R,R;A(R)(F*1),R;C	4(R),K;A(F)(K*1),K;C-113(K),T;I	T,$30;AR	ab;I	K,$113;Z	ae;C-114(K),Y;I	Y,$27;z	ag;I	T,$29;AJ	ae;X	ad;ab:I	T,$32;AR	ac;I	K,$144;Z	ag;I	K,$145;Z	ae;X	ad;ac:I	T,$40;AT	ag;C-154(K),T;I	T,$3;z	ae;ad:I	K,$44;Z	ae;I	K,$53;V	ag;ae:I	K,c;V	af;W$12,R;A(F)(R*1),R;I	R,$2;Z	ag;af:A	M,J;B D,(f);A J,8a;S ·gcasmFwdFn3750(SB);E 16a,D
B	m+0(FP),D
B	32(D),G;A	52a,F;A(F)(G*1),H;C	8(H),N;A(N)(G*1),N;L	N,N;V	a9
A	l0+8(FP),J
A	F,H;B	56a,O;B	G,F
A	l1+12(FP),G
ag:A(F)(H*1),M;C	8(M),R;A(F)(R*1),R;A(F)(O*1),K;L	R,R;Z	ah;A	M,M;A(M)(F*1),M;C(M)(R*4),M;C-4(M),M;A	M,M;A(M)(F*1),M;X	ai;ah:U	M,M;ai:I	M,K;Z	aj;A$22,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn4265(SB)
B	m+0(FP),F
I	40(F),$0;V	ak;B	32(F),F;B	56a,D;A(D)(F*1),K;A	52a,H;aj:A(F)(H*1),D;C	8(D),G;A(F)(G*1),J;L	J,J;Z	al;A	D,D;A(F)(D*1),D;C(D)(J*4),D;C-4(D),D;X	an;ak:
d
al:
d
am:W$-4,D;A	H,J;an:A	D,H;A(F)(H*1),H;I	H,K;Z	ao;C-1(J),H;I	J,$1;V	am;A	H,(F)(G*1);X	al;ao:C-1(J),D;A	D,(F)(G*1);X	al

TEXT ·Fn4690(SB),$16-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),F;A	J,J;A(J)(F*1),M;A	G,G;A(G)(F*1),R;A	R,K;j$-2,R;C(R)(M*1),O;L	H,H;Aq	R12B;P	R12B,T;L	R,R;Z	a1;L	H,H;Z	a0;A	R,4a;C(N)(H*4),H;A	M,D;A	N,T;X	a5;a0:A	M,D;A	N,H;X	a2;a1:A	M,D;A	N,H;a2:I	M,O;V	a3;AE$0,K;AF	a3;L	T,T;Z	a3;A	N,O;A$-1,(F)(O*1);C(R)(D*1),M;C	1(M),M;W$4,N;a3:A	M,(F)(J*1);C(D)(K*1),J;u	M,J;A	J,(F)(G*1);u	H,N;AU$2,N;A	N,D
A D,r0+32(FP)
d
a4:A	4a,R;a5:C	1(M),Y;A	Y,Y;P(Y)(F*1),Y;A	M,c;P(c)(F*1),c;A	N,R;y$8,c;AC	c,Y;A	Y,(F)(R*1);W$4,N;W$2,M;I	H,N;Az	R9B;P	R9B,R;I	M,O;AF	a6;I	H,N;AO	a4;A	T,H;A	R,T;A	4a,R;X	a2;a6:A	T,H;A	R,T;A	4a,R;X	a2

TEXT ·Fn4703(SB),$88-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
AZ	AL,(D);C(G)(J*1),F;A	H,M;u	F,H;I	N,H;AH	a0;A	H,N;a0:B	32(D),F;I	N,$2;AH	a5;j$-2,G;C(J)(G*1),H;A	M,R;u	H,M;I	M,$1;AT	a5;j$-2,N;C(H)(N*1),M;I	R,M;AH	a1;A	M,R;a1:C-2(R),M;A	M,K;P(K)(F*1),K;j$252,K;I	K,$216;AW	M,R;A	R,J;u	H,J;I	J,$2;AF	a3;I	R,H;V	a2;B	·_consts+80(SB),G;A(F)(G*1),D
A D,r0+24(FP)
d
a2:A	H,G;P(G)(F*1),G;B	·_consts+88(SB),J;C(J)(G*4),G;A	G,G;A(G)(F*1),D
A D,r0+24(FP)
d
a3:
B	D,m+0(FP)
A	J,64a;A	H,68a;A$1,G;A$24,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11465(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a4;U	D,D
A D,r0+24(FP)
d
a4:A	D,60a;B	32(F),H;B	H,72a;C	16(D),M;A	64a,N;A	N,(H)(M*1);C	8(D),M;B$0,(H)(M*1);A	D,M;B$94489280513,R;B	R,(H)(M*1);C	20(D),J;B	F,D;A	68a,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	64a,F;A	60a,D;C(D)(F*1),F;C	20(F),F;A	F,F;B	72a,H;t$0,(H)(F*1)
A D,r0+24(FP)
d
a5:B	·_consts+80(SB),G;A(F)(G*1),D
A D,r0+24(FP)
d

TEXT ·Fn4705(SB),$88-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
AZ	AL,(D);C(G)(J*1),F;A	H,M;u	F,H;I	N,H;AH	a0;A	H,N;a0:B	32(D),F;I	N,$2;AH	a5;j$-2,G;C(J)(G*1),H;A	M,R;u	H,M;I	M,$1;AT	a5;j$-2,N;C(H)(N*1),M;I	R,M;AH	a1;A	M,R;a1:C-1(R),M;A	M,M;P(M)(F*1),M;j$252,M;I	M,$216;A$0,M;A$-2,K;AW	K,M;C(M)(R*1),J;A	J,M;u	H,M;I	M,$2;AF	a3;I	H,J;V	a2;B	·_consts+80(SB),G;A(F)(G*1),D
A D,r0+24(FP)
d
a2:A	H,G;P(G)(F*1),G;B	·_consts+88(SB),J;C(J)(G*4),G;A	G,G;A(G)(F*1),D
A D,r0+24(FP)
d
a3:
B	D,m+0(FP)
A	M,64a;A	H,68a;A	M,J;A$1,G;A$24,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11465(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a4;U	D,D
A D,r0+24(FP)
d
a4:A	D,60a;B	32(F),H;B	H,72a;C	16(D),M;A	64a,N;A	N,(H)(M*1);C	8(D),M;B$0,(H)(M*1);A	D,M;B$94489280513,R;B	R,(H)(M*1);C	20(D),J;B	F,D;A	68a,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	64a,F;A	60a,D;C(D)(F*1),F;C	20(F),F;A	F,F;B	72a,H;t$0,(H)(F*1)
A D,r0+24(FP)
d
a5:B	·_consts+80(SB),G;A(F)(G*1),D
A D,r0+24(FP)
d

TEXT ·Fn5583(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
AZ	AL,(D);B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,$3;AH	a1
A	l0+8(FP),H
C(H)(D*1),N;C-2(N),N;A	N,N;P(N)(F*1),N;I	N,$10;Z	a0;I	N,$13;V	a6;a0:C(D)(H*1),N;C-1(N),N;A	N,N;P(N)(F*1),N;I	N,$46;AQ	DIB;P	DIB,N;u	N,D;X	a6;a1:I	D,$2;V	a2
A	l0+8(FP),H
A$2,D;X	a6;a2:A	D,52a;C	28(D),J;j$-8,J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),F;C	16(D),H;A	52a,N;A	N,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,M;B	M,(F)(H*1);L	N,N;Z	a3;A	D,48a;B	F,56a;C	20(D),J;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	48a,D;B	56a,F;A	52a,N;a3:C(N)(D*1),G;C	20(G),G;A	G,G;t$0,(F)(G*1)
A D,r0+16(FP)
d
a4:U	D,D
A D,r0+16(FP)
d
a5:A	N,D;a6:C(D)(H*1),N;C-1(N),N;A	N,N;P(N)(F*1),N;I	N,$10;Z	a7;I	N,$13;V	a2;a7:C-1(D),N;I	N,$1;AO	a5;A$1,D;X	a2

TEXT ·Fn5584(SB),$72-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),R;A(R)(F*1),R;I	R,$1;V	a1;B	·_consts+96(SB),R;C	56(J),K;P(K)(F*1),K;C	48(J),M;A(R)(F*1),R;I	K,$8;V	a3;A	M,K;A(K)(F*1),K;L	R,R;Z	a5;C	16(K),O;A(O)(F*1),O;I	O,R;Z	a5;C	16(R),T;P(T)(F*1),T;AE$0,T;AF	a7;C	312(O),T;A(T)(F*1),T;L	T,T;Z	a0;W$328,O;A(O)(F*1),O;AK	T;X	aa;a0:U	T,T;X	a8;a1:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$1,J;U	G,G;A	G,N;A	G,H;A	G,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a2:
d
a3:L	R,R;V	a4;A$9,J;A$1,G;U	N,N;A$18,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a4:W$4,R;A(R)(F*1),N;W$20,N;A$3,J;A$1,G;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a5:C-16(K),H;A	H,H;A(H)(F*1),J;L	J,J;Z	a6
A	G,l1+12(FP)
B D,(f);A J,8a;S ·gcasmFwdFn36597(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),G
A	l1+12(FP),F
C	8(F),J;A$4,(G)(J*1);A	F,F;E	D,D;B	D,(G)(F*1)
d
a6:U	J,J;A$9048978,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a7:W$8,O;A(O)(F*1),O;I	O,R;AQ	R12B;P	R12B,T;Z	a8;L	O,O;V	a7;a8:L	T,T;Z	a3;X	a5;a9:W$4,O;AK	T;aa:A	O,Y;A(Y)(F*1),Y;I	Y,R;AQ	R13B;P	R13B,Y;Z	ab;L	T,T;V	a9;A	Y,T;X	a8;ab:A	Y,T;X	a8

TEXT ·Fn5630(SB),$80-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),R;A(R)(F*1),R;I	R,$1;V	a1;B	·_consts+104(SB),R;C	56(J),K;P(K)(F*1),K;C	48(J),M;A(R)(F*1),R;I	K,$8;V	a3;A	M,K;A(K)(F*1),K;L	R,R;Z	a5;C	16(K),O;A(O)(F*1),O;I	O,R;Z	a5;C	16(R),T;P(T)(F*1),T;AE$0,T;AF	a7;C	312(O),T;A(T)(F*1),T;L	T,T;Z	a0;W$328,O;A(O)(F*1),O;AK	T;X	aa;a0:U	T,T;X	a8;a1:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$1,J;U	G,G;A	G,N;A	G,H;A	G,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a2:
d
a3:L	R,R;V	a4;A$9,J;A$1,G;U	N,N;A$18,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a4:W$4,R;A(R)(F*1),N;W$20,N;A$3,J;A$1,G;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a5:C-12(K),H;A	H,H;A(H)(F*1),J;L	J,J;Z	a6
A	G,l1+12(FP)
B	H,64a;B D,(f);A J,8a;S ·gcasmFwdFn36628(SB)
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),D;B	64a,G;A$0,(D)(G*1)
A	l1+12(FP),G
W$8,G;A$3,(D)(G*1)
d
a6:U	J,J;A$9048848,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a7:W$8,O;A(O)(F*1),O;I	O,R;AQ	R12B;P	R12B,T;Z	a8;L	O,O;V	a7;a8:L	T,T;Z	a3;X	a5;a9:W$4,O;AK	T;aa:A	O,Y;A(Y)(F*1),Y;I	Y,R;AQ	R13B;P	R13B,Y;Z	ab;L	T,T;V	a9;A	Y,T;X	a8;ab:A	Y,T;X	a8

TEXT ·Fn5648(SB),$72-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),R;A(R)(F*1),R;I	R,$1;V	a1;B	·_consts+104(SB),R;C	56(J),K;P(K)(F*1),K;C	48(J),M;A(R)(F*1),R;I	K,$8;V	a3;A	M,K;A(K)(F*1),K;L	R,R;Z	a5;C	16(K),O;A(F)(O*1),O;I	O,R;Z	a5;C	16(R),T;P(F)(T*1),T;AE$0,T;AF	a7;C	312(O),T;A(T)(F*1),T;L	T,T;Z	a0;W$328,O;A(O)(F*1),O;AK	T;X	aa;a0:U	T,T;X	a8;a1:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$1,J;U	G,G;A	G,N;A	G,H;A	G,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a2:
d
a3:L	R,R;V	a4;A$9,J;A$1,G;U	N,N;A$18,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a4:W$4,R;A(R)(F*1),N;W$20,N;A$3,J;A$1,G;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a5:C-12(K),H;A	H,H;A(H)(F*1),H;L	H,H;V	a6;U	J,J;A$9048848,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a6:C	156(H),D;A(F)(D*1),D;C	8(G),J;A$4,(F)(J*1);A	G,G;B	D,(F)(G*1)
d
a7:W$8,O;A(F)(O*1),O;I	O,R;AQ	R12B;P	R12B,T;Z	a8;L	O,O;V	a7;a8:L	T,T;Z	a3;X	a5;a9:W$4,O;AK	T;aa:A	O,Y;A(F)(Y*1),Y;I	Y,R;AQ	R13B;P	R13B,Y;Z	ab;L	T,T;V	a9;A	Y,T;X	a8;ab:A	Y,T;X	a8

TEXT ·Fn5655(SB),$112-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(G),H;P(H)(F*1),H;I	H,$6;V	a0;A	G,H;A(H)(F*1),H;U	G,G;X	a2;a0:A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn13649(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;L	D,D;V	a1;A$-1,G;X	a8;a1:B	32(G),F
A	l0+8(FP),J
A	D,H;A	H,G
B	m+0(FP),D
a2:A	G,72a;C	16(H),M;A(M)(F*1),N;L	N,N;Z	a3;C(H)(N*1),R;C	19(R),R;A	R,R;P(F)(R*1),F;I	F,$10;Z	a3;A	H,76a;A	M,84a;A	N,80a;A	N,J;A$1,G;A$2,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11465(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;A	D,68a;B	32(F),H;B	H,96a;A	80a,N;C(N)(D*1),H;A	H,H;B	H,88a;A	76a,G;W$20,G;A	D,J;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);B	88a,F;B	96a,H;Ac$10,(H)(F*1);A	84a,F;A(F)(H*1),N;v	N
B	m+0(FP),D
A	l0+8(FP),J
A	68a,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn36659(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;A	D,60a;B	F,D;A	68a,J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;B	D,F;A	60a,D;X	a4;a3:C	20(H),G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn36659(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),G;a4:A	72a,J;L	J,J;Z	a7;C	4(J),H;P(G)(H*1),H;AE$6,H;AH	a7;A	J,H;A(G)(H*1),N;C-1(N),M;A	M,(G)(H*1);I	N,$1;V	a7;A	D,64a;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:U	D,D
A D,r0+16(FP)
d
a6:A	64a,D;a7:I	D,$1;A$0,G;A$-1,F;s	F,G;a8:A	G,D
A D,r0+16(FP)
d

TEXT ·Fn5664(SB),$72-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),R;A(R)(F*1),R;I	R,$1;V	a1;B	·_consts+96(SB),R;C	56(J),K;P(K)(F*1),K;C	48(J),M;A(R)(F*1),R;I	K,$8;V	a3;A	M,K;A(K)(F*1),K;L	R,R;Z	a5;C	16(K),O;A(F)(O*1),O;I	O,R;Z	a5;C	16(R),T;P(F)(T*1),T;AE$0,T;AF	a7;C	312(O),T;A(T)(F*1),T;L	T,T;Z	a0;W$328,O;A(O)(F*1),O;AK	T;X	aa;a0:U	T,T;X	a8;a1:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$1,J;U	G,G;A	G,N;A	G,H;A	G,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a2:
d
a3:L	R,R;V	a4;A$9,J;A$1,G;U	N,N;A$18,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a4:W$4,R;A(R)(F*1),N;W$20,N;A$3,J;A$1,G;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a5:C-16(K),H;A	H,H;A(H)(F*1),H;L	H,H;V	a6;U	J,J;A$9048978,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a6:C	256(H),D;A(F)(D*1),D;C	8(G),J;A$4,(F)(J*1);A	G,G;B	D,(F)(G*1)
d
a7:W$8,O;A(F)(O*1),O;I	O,R;AQ	R12B;P	R12B,T;Z	a8;L	O,O;V	a7;a8:L	T,T;Z	a3;X	a5;a9:W$4,O;AK	T;aa:A	O,Y;A(F)(Y*1),Y;I	Y,R;AQ	R13B;P	R13B,Y;Z	ab;L	T,T;V	a9;A	Y,T;X	a8;ab:A	Y,T;X	a8

TEXT ·Fn5665(SB),$72-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),R;A(R)(F*1),R;I	R,$1;V	a1;B	·_consts+96(SB),R;C	56(J),K;P(K)(F*1),K;C	48(J),M;A(R)(F*1),R;I	K,$8;V	a3;A	M,K;A(K)(F*1),K;L	R,R;Z	a5;C	16(K),O;A(F)(O*1),O;I	O,R;Z	a5;C	16(R),T;P(F)(T*1),T;AE$0,T;AF	aa;C	312(O),T;A(T)(F*1),T;L	T,T;Z	a0;W$328,O;A(O)(F*1),O;AK	T;X	ad;a0:U	T,T;X	ab;a1:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$1,J;U	G,G;A	G,N;A	G,H;A	G,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a2:
d
a3:L	R,R;V	a4;A$9,J;A$1,G;U	N,N;A$18,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a4:W$4,R;A(R)(F*1),N;W$20,N;A$3,J;A$1,G;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a5:C-16(K),H;A	H,H;A(H)(F*1),H;L	H,H;Z	a9;C	256(H),D;A(D)(F*1),D;L	D,D;Z	a6;A$4,D;X	a8;a6:C	260(H),D;A(D)(F*1),D;L	D,D;Z	a7;A$1,D;X	a8;a7:C	264(H),D;A(D)(F*1),D;a8:C	8(G),J;A$4,(F)(J*1);A	G,G;A	D,D;B	D,(F)(G*1)
d
a9:U	J,J;A$9048978,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
aa:W$8,O;A(F)(O*1),O;I	O,R;AQ	R12B;P	R12B,T;Z	ab;L	O,O;V	aa;ab:L	T,T;Z	a3;X	a5;ac:W$4,O;AK	T;ad:A	O,Y;A(F)(Y*1),Y;I	Y,R;AQ	R13B;P	R13B,Y;Z	ae;L	T,T;V	ac;A	Y,T;X	ab;ae:A	Y,T;X	ab

TEXT ·Fn5677(SB),$72-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),R;A(R)(F*1),R;I	R,$1;V	a1;B	·_consts+96(SB),R;C	56(J),K;P(K)(F*1),K;C	48(J),M;A(R)(F*1),R;I	K,$8;V	a3;A	M,K;A(K)(F*1),K;L	R,R;Z	a5;C	16(K),O;A(F)(O*1),O;I	O,R;Z	a5;C	16(R),T;P(F)(T*1),T;AE$0,T;AF	a9;C	312(O),T;A(T)(F*1),T;L	T,T;Z	a0;W$328,O;A(O)(F*1),O;AK	T;X	ac;a0:U	T,T;X	aa;a1:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$1,J;U	G,G;A	G,N;A	G,H;A	G,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a2:
d
a3:L	R,R;V	a4;A$9,J;A$1,G;U	N,N;A$18,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a4:W$4,R;A(R)(F*1),N;W$20,N;A$3,J;A$1,G;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a5:C-16(K),H;A	H,H;A(H)(F*1),H;L	H,H;Z	a8;C	256(H),D;A(D)(F*1),D;L	D,D;Z	a6;U	D,D;X	a7;a6:C	728(H),D;A(D)(F*1),D;a7:C	8(G),J;A$4,(F)(J*1);A	G,G;E	D,D;B	D,(F)(G*1)
d
a8:U	J,J;A$9048978,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a9:W$8,O;A(F)(O*1),O;I	O,R;AQ	R12B;P	R12B,T;Z	aa;L	O,O;V	a9;aa:L	T,T;Z	a3;X	a5;ab:W$4,O;AK	T;ac:A	O,Y;A(F)(Y*1),Y;I	Y,R;AQ	R13B;P	R13B,Y;Z	ad;L	T,T;V	ab;A	Y,T;X	aa;ad:A	Y,T;X	aa

TEXT ·Fn5772(SB),$96-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),G;A	G,76a;C-16(G),M;A	M,80(D);C	28(J),R;A(F)(R*1),R;L	R,R;V	a3;C	16(J),R;A(R)(F*1),R;C	20(R),K;A(F)(K*1),K;A(K)(F*1),K;u	K,R;A	R,R;A(R)(F*1),K;L	K,K;Z	a2;A	M,80a;W$268,K;B	·_consts+120(SB),O;P(F)(O*1),O;k(F)(K*1),T;I	O,$1;V	a0;AE$7,T;AF	a1;a0:j$65519,T;Ac	T,(F)(K*1);A(R)(F*1),J;W$-4,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn5833(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F;A	76a,M;C-4(M),R;A(R)(F*1),K;L	K,K;Z	a4;A	R,84a;A	80a,H;A	H,M;A	K,(F)(M*1);B	·_consts+136(SB),M;A(M)(F*1),J;U	G,G;A$8635152,N;B D,(f);A J,8a;B G,16a;A N,24a;A H,28a;S ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;A	84a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;B	G,D;A	76a,M;X	a4;a1:B	·_consts+128(SB),M;A(M)(F*1),J;U	G,G;A$8407940,N;U	H,H;B D,(f);A J,8a;B G,16a;A N,24a;A H,28a;S ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	F,D;A	76a,M;X	a4;a2:B	·_consts+112(SB),M;A(M)(F*1),J;U	G,G;A$8520894,N;U	H,H;B D,(f);A J,8a;B G,16a;A N,24a;A H,28a;S ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	F,D;A	76a,M;X	a4;a3:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;B	G,D;A	76a,M;a4:A	M,80(D)
d
a5:
d

TEXT ·Fn5874(SB),$112-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	80(D),H;A	H,80a;W$-16,H;A	H,84a;A	H,80(D);C	4(J),H;A(H)(F*1),H;A	H,88a;C	4(H),M;A	M,100a;A(M)(F*1),J;C	16(H),M;A	M,96a;B(M)(F*1),G;W$8,H;A	H,92a;n(F)(H*1),G;U	N,N;B D,(f);A J,8a;B G,16a;A N,24a;S ·gcasmFwdFn11225(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;A	100a,H;A(H)(F*1),J
A	l1+12(FP),G
A	l2+16(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11217(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),O
A	l2+16(FP),T
I	D,T;V	a2;A	100a,G;A(G)(O*1),G;W$120,G;B(G)(O*1),G;A	96a,J;BF(O)(J*1),G;A	92a,J;B	G,(O)(J*1);A	88a,J;W$24,J;A(J)(O*1),J;A	J,H;A(H)(O*1),N;A	N,M;g	M,G;AJ	a0;A	G,(O)(H*1);X	a1;a0:A	N,G;a1:C	8(J),H;A	G,(O)(H*1);C	16(J),G;A(G)(O*1),G;C	20(J),H;A	G,(O)(H*1);C	122(J),G;k(O)(G*1),J;AC$2,J;Ac	J,(O)(G*1);X	a5;a2:A	88a,Y;C	24(Y),c;A(c)(O*1),c;W$48,c;A(c)(O*1),c;A	Y,Y;A(O)(Y*1),Y;A(Y)(O*1),Y;B	F,D;A	80a,F;C-8(F),G;A	Y,(O)(G*1);W$-12,F;A	c,(O)(F*1);A	84a,K;A	K,F;A	T,(O)(F*1)
A	l0+8(FP),J
U	G,G;A$2,N;A$1,H;A$4,M;A$9596065,R;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;A K,32a;S ·gcasmFwdFn11193(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:U	D,D
A D,r0+24(FP)
d
a4:A$-1,T;a5:A	80a,G;A	G,80(F);A	T,D
A D,r0+24(FP)
d

TEXT ·Fn6390(SB),$96-44
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
E l6+32(FP),K
B	32(D),F;A	80(D),N;A	N,64a;C-48(N),H;A	H,80(D);C-16(N),M;A$0,(F)(M*1);C-24(N),M;A	M,76a;B$0,(F)(M*1);C-32(N),M;A	M,72a;B$0,(F)(M*1);C	28(J),M;A(M)(F*1),J;A	H,M;C-4(N),R;A	R,(F)(M*1);C-44(N),M;C-8(N),R;A	R,(F)(M*1);C-40(N),M;C-32(N),R;A	R,(F)(M*1);A$8784306,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a1;I	D,$-1;V	a0;B	F,D;A	64a,G;A$-1,F;X	a4;a0:B	32(F),G;A	72a,H;B(G)(H*1),G;B	G,80a;B	F,D
A	l2+16(FP),J
B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D;A	64a,J;W$-24,J;A	J,68a;B	80a,G;AY	G,G;A$1,G;A$2,F;Ag	F,G
A	l2+16(FP),N
A	D,H
B	m+0(FP),D
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn6483(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),F;A	64a,R;C-4(R),K;A(K)(F*1),G;W$-8,R;A(R)(F*1),N;A	68a,J
A	l1+12(FP),H
A	l5+28(FP),M
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn6525(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),F;A	72a,H;B(F)(H*1),G;AY	G,G;AT	a3;A	68a,J;B D,(f);A J,8a;B G,16a;S ·gcasmFwdFn6521(SB)
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:U	D,D
A D,r0+40(FP)
d
a2:B	32(F),G
A	l6+32(FP),J
A	J,J;A$-559038242,(G)(J*1);B	F,D;B	G,F;a3:A	76a,G;A(F)(G*1),G
A	l3+20(FP),J
A	J,J;A	G,(F)(J*1);A	64a,G;C-20(G),J;A(J)(F*1),J
A	l4+24(FP),H
A	H,H;A	J,(F)(H*1);U	F,F;a4:A	G,80(D);A	F,D
A D,r0+40(FP)
d

TEXT ·Fn6394(SB),$96-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),F;A	80(D),N;A	N,76a;C-64(N),H;A	H,80a;A	H,80(D);C-16(N),H;A	H,84a;B$1,(F)(H*1);C	28(J),H;A(H)(F*1),J;C-32(N),H;C-4(N),M;A	M,(F)(H*1);C-28(N),H;C-8(N),M;A	M,(F)(H*1);C-24(N),H;C-16(N),M;A	M,(F)(H*1);W$-32,N;A$8784306,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a1;I	D,$-1;Z	a4;B	32(F),K;A	76a,R;C-8(R),O;C-4(R),T;A	84a,Y;B(K)(Y*1),Y;A(O)(K*1),O;A(T)(K*1),T;g	Y,$1;V	a0;C-60(R),Y;A	O,(K)(Y*1);A	80a,R;A	R,O;A	T,(K)(O*1);B	F,D
A	l1+12(FP),J
A	l4+24(FP),G
A	l2+16(FP),N
A$9235030,H;A$8813435,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a1;B	32(F),G;X	a3;a0:C-40(R),c;B	Y,(K)(c*1);C-44(R),Y;A	O,(K)(Y*1);C-48(R),O;A	T,(K)(O*1);W$-48,R;B	F,D
A	l1+12(FP),J
A	l4+24(FP),G
A	l2+16(FP),N
A$9172840,H;A$8796892,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:U	D,D
A D,r0+32(FP)
d
a2:B	32(F),G;a3:
A	l3+20(FP),J
A	J,J;A	D,(G)(J*1);U	D,D;X	a5;a4:A$-1,D;a5:A	76a,G;A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn6395(SB),$96-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
B	32(D),F;A	80(D),N;A	N,76a;C-64(N),H;A	H,80a;A	H,80(D);C-16(N),H;A	H,84a;B$1,(F)(H*1);C	28(J),H;A(H)(F*1),J;C-32(N),H;C-4(N),M;A	M,(F)(H*1);C-28(N),H;C-8(N),M;A	M,(F)(H*1);C-24(N),H;C-16(N),M;A	M,(F)(H*1);W$-32,N;A$8784306,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a1;I	D,$-1;Z	a4;B	32(F),K;A	76a,R;C-8(R),O;C-4(R),T;A	84a,Y;B(K)(Y*1),Y;A(O)(K*1),O;A(T)(K*1),T;g	Y,$1;V	a0;C-60(R),Y;A	O,(K)(Y*1);A	80a,R;A	R,O;A	T,(K)(O*1);B	F,D
A	l1+12(FP),J
A	l4+24(FP),G
A	l2+16(FP),N
A$9235035,H;A$8813435,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a1;B	32(F),G;X	a3;a0:C-40(R),c;B	Y,(K)(c*1);C-44(R),Y;A	O,(K)(Y*1);C-48(R),O;A	T,(K)(O*1);W$-48,R;B	F,D
A	l1+12(FP),J
A	l4+24(FP),G
A	l2+16(FP),N
A$9172847,H;A$8796892,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:U	D,D
A D,r0+32(FP)
d
a2:B	32(F),G;a3:
A	l3+20(FP),J
A	J,J;A	D,(G)(J*1);U	D,D;X	a5;a4:A$-1,D;a5:A	76a,G;A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn6475(SB),$112-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	80(D),N;A	N,80a;C-16(N),H;A	H,80(D);C	28(J),M;A(M)(F*1),J;A	H,M;C-4(N),R;A	R,(F)(M*1);A$9223099,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),R;I	D,$-1;V	a0
A	l1+12(FP),D
W$8,D;A$2,(R)(D*1);X	a5;a0:A	80a,G;C-4(G),K;A(K)(R*1),H;C	16(H),K;A(K)(R*1),M;C-12(G),R;C-8(G),N;W$20,H;B	F,D
A	l2+16(FP),J
A	R,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn6518(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;A	D,76a;B	32(F),G;A	80a,H;C-12(H),N;A	N,92a;W$-8,H;A(H)(G*1),J;A	J,88a;W$28,J;j$-8,J;A(N)(G*1),G;A	G,72a;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F;C	16(D),H;A	88a,N;A	N,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,M;B	M,(F)(H*1);L	N,N;Z	a1;A	D,84a;B	F,96a;C	20(D),J;B	G,D;A	72a,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	84a,D
B	m+0(FP),G
B	96a,F;A	88a,N;a1:
A	l1+12(FP),H
C	8(H),M;A$262,(F)(M*1);A	H,H;A	D,(F)(H*1);C(N)(D*1),H;C	20(H),H;A	H,H;t$0,(F)(H*1);A	76a,H;L	H,H;V	a2;B	G,F;X	a5;a2:A	92a,H;A(H)(F*1),J;B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:B	G,F;a5:A	80a,D;A	D,80(F)
d

TEXT ·Fn6498(SB),$72-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
A	80(D),F;A	F,52a;C-32(F),H;A	H,80(D);W$-4,F;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6499(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),H;L	D,D;AJ	a1
A	l1+12(FP),N
W$148,N;k(N)(H*1),N;L	N,N;V	a0
A	l0+8(FP),G
W$8,G;A$2,(H)(G*1);A	52a,G;A$-1,D;X	a8;a0:B	F,D
A	l2+16(FP),J
U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11567(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;A	52a,G;A$-1,D;X	a8;a1:A	52a,G;C-4(G),N;A(N)(H*1),J;L	J,J;AR	a2;C-16(G),N;A$7,(H)(N*1);C-24(G),N;A$23707240,(H)(N*1);X	a3;a2:A	J,56a;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn13257(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;A	52a,M;C-16(M),R;A$775,(F)(R*1);C-24(M),R;A	D,(F)(R*1);C-24(M),F;A	F,60a;B	G,D
A	l1+12(FP),J
A	F,G;A	56a,N
A	l3+20(FP),H
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn6500(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A	60a,J
A	l4+24(FP),G
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6551(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H;A	52a,G;B	D,F;a3:
A	l1+12(FP),N
W$148,N;k(H)(N*1),N;L	N,N;V	a4;C-16(G),J;A(H)(J*1),J
A	l0+8(FP),N
C	8(N),M;A	J,(H)(M*1);C-24(G),J;B(H)(J*1),J;A	N,N;B	J,(H)(N*1);X	a7;a4:
A	l2+16(FP),N
A	N,N;A(H)(N*1),J;W$-24,G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13302(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:U	D,D
A D,r0+32(FP)
d
a6:A	52a,G;a7:U	D,D;a8:A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn6505(SB),$96-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
A	80(D),F;A	F,84a;C-16(F),R;B	32(D),K;A	R,80(D);I	M,$-559038242;Z	a5;L	M,M;Z	a0;A	G,J;A	N,G;A	H,N;A$1,H;A	H,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·Fn6498(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a7;X	a6;a0:
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
C-4(F),G;A	N,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6501(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a7;A	D,80a;B	32(F),H;L	D,D;Z	a1;A	D,N;P(N)(H*1),N;I	N,$58;V	a1;C	1(D),N;X	aa;a1:
A	l2+16(FP),N
W$148,N;k(H)(N*1),N;L	N,N;V	a2
A	l1+12(FP),G
W$8,G;A$2,(H)(G*1);L	D,D;X	a3;a2:B	F,D
A	l3+20(FP),J
U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11567(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	80a,J;L	J,J;A	J,D
B	m+0(FP),F
a3:Z	a4;A$-1,G;X	a8;a4:A$-1,D;X	a6;a5:C	186(N),F;P(F)(K*1),F;A	G,J;A	N,G;U	N,N;A	H,M;A	F,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn6506(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a7;a6:A	84a,G;A	G,80(F)
A D,r0+32(FP)
d
a7:U	D,D
A D,r0+32(FP)
d
a8:A	G,76a;A	D,J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a7;B	G,F;A	76a,D;X	a6;a9:A	M,N;aa:C	1(N),M;A	N,R;n	H,R;AP(R),R;P	R9B,K;I	K,$32;V	ab;A	M,N;X	aa;ab:C-14(R),O;I	O,$-6;AO	a9;I	K,$43;V	ac;A$1,G;X	ad;ac:I	K,$45;V	ae;U	G,G;ad:A	M,K;n	H,K;AP(K),R;X	af;ae:A	N,M;A$1,G;af:C-48(R),N;I	N,$9;AO	ag;v	M;U	J,J;X	al;ag:U	J,J;ah:
A	l2+16(FP),N
W$148,N;k(H)(N*1),N;B	J,M;NEGQ	J;L	G,G;CMOVQNE	J,M;L	N,N;V	ai
A	l1+12(FP),G
C	8(G),N;A$4,(H)(N*1);A	G,G;B	M,(H)(G*1);X	aj;ai:B	F,D
A	l3+20(FP),J
B	M,G;B D,(f);A J,8a;B G,16a;S ·gcasmFwdFn11565(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	80a,D
B	m+0(FP),F
aj:U	G,G;X	a8;ak:v	M;B	R,J;A	K,N;al:AS(J)(J*1),R;AS(R)(R*4),R;A	M,K;n	H,K;AP(K),K;W$-48,K;A	N,N;BF	N,R;I	K,$10;AH	ak;B	R,J;X	ah

TEXT ·Fn6542(SB),$80-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
A	80(D),F;A	F,52a;C-32(F),R;A	R,80(D);L	M,M;V	a4;C-24(F),G;A	N,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6501(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),H;L	D,D;V	a0;U	D,D;X	a1;a0:A	D,G;P(H)(G*1),G;A	G,68a;A	D,J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;B	32(D),H;A	68a,F;I	F,$43;AQ	DL;P	DL,F;A	F,D
B	m+0(FP),F
a1:
A	l2+16(FP),N
W$148,N;k(H)(N*1),N;L	N,N;V	a2
A	l1+12(FP),G
W$8,G;L	D,D;A$2,J;A$3,N;s	N,J;A	J,(H)(G*1);X	a3;a2:A	D,64a
A	l3+20(FP),J
A	D,G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11567(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;A	64a,D;a3:C-1(D),G;A	G,D;A	52a,G;X	aa;a4:C-4(F),G;A	N,J;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6501(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),M;L	D,D;V	a5;A	52a,G;C-16(G),H;A$2,(M)(H*1);A$-1,D;X	a6;a5:A	D,60a;A	52a,H;C-4(H),R;A(R)(M*1),N;W$-24,H
A	l2+16(FP),J
A	D,G;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn6502(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A	60a,J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;B	32(D),M;A	52a,G;B	D,F;U	D,D;a6:
A	l2+16(FP),H
W$148,H;k(M)(H*1),H;L	H,H;V	a7;C-16(G),J;A(M)(J*1),J
A	l1+12(FP),H
C	8(H),N;A	J,(M)(N*1);C-24(G),J;B(M)(J*1),J;A	H,H;B	J,(M)(H*1);X	aa;a7:A	D,56a
A	l3+20(FP),H
A	H,H;A(M)(H*1),J;W$-24,G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13302(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a9;a8:U	D,D
A D,r0+32(FP)
d
a9:A	52a,G;A	56a,D;aa:A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn6582(SB),$88-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
A	80(D),N;A	N,60a;C-32(N),F;A	F,68a;A	F,80(D);C-4(N),H;A	G,J;A	H,G;A	F,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn6494(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),H;L	D,D;Z	a0;A	60a,G;X	a1;a0:A	60a,G;C-4(G),N;A(H)(N*1),N;I	N,$42;Z	a2;a1:C-16(G),N;A$2,(H)(N*1);X	a5;a2:B	F,D;B D,(f);S ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a8;B	32(G),H;A	60a,M;C-16(M),R;A$775,(H)(R*1);C-24(M),K;A	D,(H)(K*1);A	68a,O;A	O,O;B	64(G),T
A	l3+20(FP),Y
E	Y,Y;B(O)(H*1),N;g	T,Y;z	ac;B	56(G),H;w$4,Y;B(H)(Y*1),D;B	8(H)(Y*1),F;B	Ty13(SB),J;g	D,J;V	ab;A	R,76a;A	K,72a;B(F),H;W$-24,M;B	G,D
A	l1+12(FP),J
A	M,G;q$-32;S	H;q$32
B	m+0(FP),H
I	40(H),$0;V	a8;B	32(H),F;I	D,$-1;Z	a3;A	60a,G;B	F,H
B	m+0(FP),F
X	a6;a3:A	60a,G;C-15(G),N;P(F)(N*1),N;L	N,N;Z	a4;A	72a,N;A(F)(N*1),M;A(M)(F*1),R;C-1(R),K;A	K,(F)(M*1);I	R,$1;V	a4;A(N)(F*1),J;B	H,D;B D,(f);A J,8a;S ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;B	32(D),F;A	60a,G;B	D,H;a4:A	76a,N;A$2,(F)(N*1);B	F,H
B	m+0(FP),F
a5:A$-1,D;a6:
A	l1+12(FP),N
W$148,N;k(H)(N*1),N;L	N,N;V	a7;C-16(G),J;A(H)(J*1),J
A	l0+8(FP),N
C	8(N),M;A	J,(H)(M*1);C-24(G),J;B(H)(J*1),J;A	N,N;B	J,(H)(N*1);X	aa;a7:A	D,64a
A	l2+16(FP),N
A	N,N;A(H)(N*1),J;W$-24,G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13302(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a9;a8:U	D,D
A D,r0+24(FP)
d
a9:A	64a,D;A	60a,G;aa:A	G,80(F)
A D,r0+24(FP)
d
ab:B	Ty2(SB),G;S	Tsig(SB);ac:S	Tbnd(SB);Ad	D,D

TEXT ·Fn669(SB),$56-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AZ	AL,(D);I	J,$100;Al	a0;C-100(J),F;A$10249072,J;X	a1;a0:L	J,J;AJ	a2;An	J;A	J,F;A$10253616,J;a1:L	F,F;AR	a3;B	32(D),D;A	J,F;P(F)(D*1),F;L	F,F;V	a6;U	H,H;X	aa;a2:A$1,F;A$10256133,J;a3:
B	D,m+0(FP)
A	G,l1+12(FP)
v	F;X	a5;a4:B	G,D;A	H,J;A	M,F;a5:A	J,44a;A	F,40a;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	44a,H;C(D)(H*1),H;C	1(H),H;A	H,N;P(N)(F*1),N;L	N,N;Z	a7;A	40a,M;AK	M;I	M,$2;AJ	a4
A	l1+12(FP),G
B	F,D;A	H,J;A	N,F;a6:A$1,H;X	a9;a7:
d
a8:v	H;a9:C(G)(H*1),N;C-1(N),N;A	N,N;t	DL,(D)(N*1);C(J)(H*1),F;A	F,F;P(D)(F*1),F;L	F,F;Z	aa;I	H,$127;V	a8;A$127,H;aa:W	H,G;A	G,G;t$0,(D)(G*1)
d

TEXT ·Fn6890(SB),$104-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,80a;C-16(N),H;A	H,80(D);C	16(J),M;C	28(J),R;A(R)(F*1),J;A	H,R;C-8(N),K;A(M)(F*1),M;A	M,76a;A	K,(F)(R*1);A$8391991,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;I	D,$-1;V	a0
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);X	a5;a0:A	76a,J;W$-83320,J;A	J,88a;A	80a,N;W$-8,N;A(N)(H*1),G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6884(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a1;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);X	a5;a1:A	D,84a;A	80a,N;W$-4,N;B	F,D;U	J,J;A	J,G;A$9289713,H;A$9844351,M;A	G,R;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),R;A	80a,K;W$-4,K;A	K,92a;A(K)(R*1),N;A	88a,J;A	84a,G;A	D,H;A$43,M;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn6956(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a2;B	32(F),H;n	·_consts+144(SB),H;A(H),J;B	F,D;A$8968751,G;U	N,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	G,F;X	a5;a2:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	88a,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn6979(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:B	G,F;a5:A	80a,D;A	D,80(F)
d

TEXT ·Fn6891(SB),$104-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,80a;C-16(N),H;A	H,80(D);C	16(J),M;C	28(J),R;A(R)(F*1),J;A	H,R;C-8(N),K;A(M)(F*1),M;A	M,76a;A	K,(F)(R*1);A$8391991,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;I	D,$-1;V	a0
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);X	a5;a0:A	76a,J;W$-83320,J;A	J,88a;A	80a,N;W$-8,N;A(N)(H*1),G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6884(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a1;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);X	a5;a1:A	D,84a;A	80a,N;W$-4,N;B	F,D;U	J,J;A	J,G;A$9289711,H;A$9844351,M;A	G,R;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),R;A	80a,K;W$-4,K;A	K,92a;A(K)(R*1),N;A	88a,J;A	84a,G;A	D,H;A$43,M;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn6956(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a2;B	32(F),H;n	·_consts+144(SB),H;A(H),J;B	F,D;A$8968751,G;U	N,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	G,F;X	a5;a2:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	88a,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn6979(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:B	G,F;a5:A	80a,D;A	D,80(F)
d

TEXT ·Fn6895(SB),$104-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,80a;C-16(N),H;A	H,80(D);C	16(J),M;C	28(J),R;A(R)(F*1),J;A	H,R;C-8(N),K;A(M)(F*1),M;A	M,76a;A	K,(F)(R*1);A$8391991,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;I	D,$-1;V	a0
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);X	a5;a0:A	76a,J;W$-83320,J;A	J,88a;A	80a,N;W$-8,N;A(N)(H*1),G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6884(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a1;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);X	a5;a1:A	D,84a;A	80a,N;W$-4,N;B	F,D;U	J,J;A	J,G;A$9288005,H;A$9844351,M;A	G,R;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),R;A	80a,K;W$-4,K;A	K,92a;A(K)(R*1),N;A	88a,J;A	84a,G;A	D,H;A$58,M;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn6956(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a2;B	32(F),H;n	·_consts+144(SB),H;A(H),J;B	F,D;A$8968751,G;U	N,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	G,F;X	a5;a2:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	88a,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn6993(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:B	G,F;a5:A	80a,D;A	D,80(F)
d

TEXT ·Fn6896(SB),$104-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,80a;C-16(N),H;A	H,80(D);C	16(J),M;C	28(J),R;A(R)(F*1),J;A	H,R;C-8(N),K;A(M)(F*1),M;A	M,76a;A	K,(F)(R*1);A$8391991,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;I	D,$-1;V	a0
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);X	a5;a0:A	76a,J;W$-83320,J;A	J,88a;A	80a,N;W$-8,N;A(N)(H*1),G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6884(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a1;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);X	a5;a1:A	D,84a;A	80a,N;W$-4,N;B	F,D;U	J,J;A	J,G;A$9285059,H;A$9844351,M;A	G,R;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),R;A	80a,K;W$-4,K;A	K,92a;A(K)(R*1),N;A	88a,J;A	84a,G;A	D,H;A$43,M;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn6956(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a2;B	32(F),H;n	·_consts+144(SB),H;A(H),J;B	F,D;A$8968751,G;U	N,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	G,F;X	a5;a2:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	88a,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn6979(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:B	G,F;a5:A	80a,D;A	D,80(F)
d

TEXT ·Fn6897(SB),$104-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,80a;C-16(N),H;A	H,80(D);C	16(J),M;C	28(J),R;A(R)(F*1),J;A	H,R;C-8(N),K;A(M)(F*1),M;A	M,76a;A	K,(F)(R*1);A$8391991,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;I	D,$-1;V	a0
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);X	a5;a0:A	76a,J;W$-83320,J;A	J,88a;A	80a,N;W$-8,N;A(N)(H*1),G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6884(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a1;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);X	a5;a1:A	D,84a;A	80a,N;W$-4,N;B	F,D;U	J,J;A	J,G;A$9289686,H;A$9844351,M;A	G,R;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),R;A	80a,K;W$-4,K;A	K,92a;A(K)(R*1),N;A	88a,J;A	84a,G;A	D,H;A$58,M;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn6956(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a2;B	32(F),H;n	·_consts+144(SB),H;A(H),J;B	F,D;A$8968751,G;U	N,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	G,F;X	a5;a2:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	88a,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn6993(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:B	G,F;a5:A	80a,D;A	D,80(F)
d

TEXT ·Fn6916(SB),$104-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,80a;C-16(N),H;A	H,80(D);C	16(J),M;C	28(J),R;A(R)(F*1),J;A	H,R;C-8(N),K;A(M)(F*1),M;A	M,76a;A	K,(F)(R*1);A$8391991,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;I	D,$-1;V	a0
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);X	a5;a0:A	76a,J;W$-83320,J;A	J,88a;A	80a,N;W$-8,N;A(N)(H*1),G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6884(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a1;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);X	a5;a1:A	D,84a;A	80a,N;W$-4,N;B	F,D;U	J,J;A	J,G;A$9301970,H;A$9844351,M;A	G,R;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),R;A	80a,K;W$-4,K;A	K,92a;A(K)(R*1),N;A	88a,J;A	84a,G;A	D,H;A$42,M;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn6956(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a2;B	32(F),H;n	·_consts+144(SB),H;A(H),J;B	F,D;A$8968751,G;U	N,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	G,F;X	a5;a2:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	88a,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn7000(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:B	G,F;a5:A	80a,D;A	D,80(F)
d

TEXT ·Fn6917(SB),$104-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,80a;C-16(N),H;A	H,80(D);C	16(J),M;C	28(J),R;A(R)(F*1),J;A	H,R;C-8(N),K;A(M)(F*1),M;A	M,76a;A	K,(F)(R*1);A$8391991,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;I	D,$-1;V	a0
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);X	a5;a0:A	76a,J;W$-83320,J;A	J,88a;A	80a,N;W$-8,N;A(N)(H*1),G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6884(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a1;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);X	a5;a1:A	D,84a;A	80a,N;W$-4,N;B	F,D;U	J,J;A	J,G;A$9299296,H;A$9844351,M;A	G,R;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),R;A	80a,K;W$-4,K;A	K,92a;A(K)(R*1),N;A	88a,J;A	84a,G;A	D,H;A$42,M;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn6956(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a2;B	32(F),H;n	·_consts+144(SB),H;A(H),J;B	F,D;A$8968751,G;U	N,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	G,F;X	a5;a2:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	88a,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn7000(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:B	G,F;a5:A	80a,D;A	D,80(F)
d

TEXT ·Fn6918(SB),$104-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,80a;C-16(N),H;A	H,80(D);C	16(J),M;C	28(J),R;A(R)(F*1),J;A	H,R;C-8(N),K;A(M)(F*1),M;A	M,76a;A	K,(F)(R*1);A$8391991,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H;I	D,$-1;V	a0
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);X	a5;a0:A	76a,J;W$-83320,J;A	J,88a;A	80a,N;W$-8,N;A(N)(H*1),G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6884(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a1;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);X	a5;a1:A	D,84a;A	80a,N;W$-4,N;B	F,D;U	J,J;A	J,G;A$9170604,H;A$9844351,M;A	G,R;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;S ·gcasmFwdFn6514(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),R;A	80a,K;W$-4,K;A	K,92a;A(K)(R*1),N;A	88a,J;A	84a,G;A	D,H;A$36,M;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn6956(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;AJ	a2;B	32(F),H;n	·_consts+144(SB),H;A(H),J;B	F,D;A$8968751,G;U	N,N;B D,(f);A J,8a;A G,12a;B N,16a;S ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	G,F;X	a5;a2:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	88a,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn6976(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	92a,F;A(F)(G*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:B	G,F;a5:A	80a,D;A	D,80(F)
d

TEXT ·Fn6975(SB),$80-24
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;B	·_consts+152(SB),H;W	N,H;A(F)(H*1),H;I	H,$36;V	a3
A	G,l1+12(FP)
A	N,l2+16(FP)
B	·_consts+160(SB),H;W	N,H;A(H)(F*1),J;B	·_consts+168(SB),H;W	N,H;A(F)(H*1),G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn6495(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),H;L	D,D;Z	a2;A	D,60a
A	l2+16(FP),J
A	J,M;A(M)(H*1),M;W$148,M;k(M)(H*1),M;I	M,$1;Z	a1;B	·_consts+168(SB),G;W	J,G;A(H)(G*1),J;A	J,56a;W$28,J;j$-8,J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),F;C	16(D),H;A	56a,N;A	N,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,M;B	M,(F)(H*1);L	N,N;Z	a0;A	D,52a;B	F,64a;C	20(D),J;B	G,D;A	60a,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	52a,D
B	m+0(FP),G
B	64a,F;A	56a,N;a0:
A	l1+12(FP),H
C	8(H),M;A$262,(F)(M*1);A	H,H;A	D,(F)(H*1);C(N)(D*1),H;C	20(H),H;A	H,H;t$0,(F)(H*1);B	G,D;A	60a,J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a4
d
a1:B	·_consts+168(SB),M;W	J,M;A(H)(M*1),N;W$81960,J;A	D,G;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11572(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A	60a,J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a4
d
a2:B	F,D
A	l1+12(FP),G
A	l2+16(FP),N
B	H,F;a3:A	N,H;A(F)(H*1),H;W$148,H;k(H)(F*1),H;I	H,$1;V	a6;C	81960(N),J;U	G,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11567(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
d
a5:
d
a6:C	8(G),D;A$2,(F)(D*1)
d

TEXT ·Fn7082(SB),$80-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;L	H,H;V	a6;C	16(J),H;A(H)(F*1),H;W$-16,H;A	H,H;A(H)(F*1),H;L	H,H;V	a1;B	·_consts+176(SB),H;A(H)(F*1),H;L	H,H;Z	a0;W$16,H;A(H)(F*1),H;B	·_consts+184(SB),M;A(M)(F*1),F;I	F,H;Z	a2;a0:U	J,J;A$8521472,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a7
d
a1:A	H,N;P(F)(N*1),N;I	N,$1;V	a5;W$60,H;A(H)(F*1),H;L	H,H;V	a3;C	8(G),D;A$2,(F)(D*1);a2:
d
a3:
A	G,l1+12(FP)
C	20(H),G;A(G)(F*1),J;A	J,52a;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	28(D),J;j$-8,J
B	m+0(FP),D
B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;B	32(G),F;C	16(D),H;A	60a,N;A	N,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,M;B	M,(F)(H*1);L	N,N;Z	a4;A	D,56a;B	F,64a;C	20(D),J;B	G,D;A	52a,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	56a,D;B	64a,F;A	60a,N;a4:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	D,(F)(G*1);C(D)(N*1),D;C	20(D),D;A	D,D;t$0,(F)(D*1)
d
a5:C	8(G),D;A$2,(F)(D*1)
d
a6:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Z	a8;a7:
d
a8:
d

TEXT ·Fn7097(SB),$64-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;L	H,H;V	a7;C	16(J),H;A(H)(F*1),H;W$-16,H;A	H,H;A(H)(F*1),H;L	H,H;V	a1;B	·_consts+176(SB),H;A(H)(F*1),H;L	H,H;Z	a0;W$16,H;A(H)(F*1),H;B	·_consts+184(SB),M;A(M)(F*1),F;I	F,H;Z	a6;a0:U	J,J;A$8521472,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a8
d
a1:W$12,H;A(H)(F*1),H;W$12,H;A(H)(F*1),H;L	H,H;Z	a6;A	H,52a;C	16(H),N;A(N)(F*1),N;AE$28,N;AF	a2;A$27996660,J;X	a3;a2:A$27996664,J;a3:
A	G,l1+12(FP)
A	J,H;A(H)(F*1),F;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11547(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),D
A	l1+12(FP),G
A	G,G;A(G)(D*1),F;C-8(F),J;A	J,J;A$0,(D)(J*1);C-16(F),J;A	J,J;A	52a,H;A	H,(D)(J*1);W$-12,F;A	F,F;A	H,(D)(F*1);A(G)(D*1),G;C	4(H),F;A(F)(D*1),F;C	32(G),J;A	F,(D)(J*1);C	4(F),J;P(D)(J*1),J;AE$6,J;AF	a4;A$6,F;X	a5;a4:A	F,F;v(D)(F*1);A$262,F;a5:W$40,G;A	F,(D)(G*1);a6:
d
a7:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Z	a9;a8:
d
a9:
d

TEXT ·Fn7222(SB),$72-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;L	H,H;V	a3;C	16(J),H;A(H)(F*1),H;W$-16,H;A	H,H;A(H)(F*1),H;L	H,H;V	a1;B	·_consts+176(SB),H;A(H)(F*1),H;L	H,H;Z	a0;W$16,H;A(H)(F*1),H;B	·_consts+184(SB),M;A(M)(F*1),F;I	F,H;Z	a8;a0:U	J,J;A$8521472,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a4
d
a1:C	312(H),J;A(J)(F*1),N;L	N,N;Z	a2
A	G,l1+12(FP)
A	H,56a;A	J,60a;B D,(f);S ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),F
A	l1+12(FP),J
C	8(J),H;A$775,(F)(H*1);A	J,H;A	D,(F)(H*1);A	60a,H;A(H)(F*1),N;L	N,N;Z	a8;U	D,D;U	N,N;X	a6;a2:C	8(G),D;A$7,(F)(D*1);A	G,D;A$23707240,(F)(D*1)
d
a3:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	a4
d
a4:
d
a5:A	52a,M;W$4,M;B	D,G
A	l1+12(FP),J
A	M,D;A	H,N;A	60a,H;a6:A	D,52a;A	N,48a;A	56a,M;C	328(M),R;A(R)(F*1),R;W	D,R;A	R,R;A(F)(R*1),R;W$4,R;A(F)(R*1),R;C	4(R),K;P(F)(K*1),K;AE$6,K;AH	a7;A	R,K;v(F)(K*1);a7:B	G,D;A	R,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11570(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;A	48a,H;v	H;A	60a,N;A(N)(F*1),M;I	M,H;AO	a5;a8:
d

TEXT ·Fn7224(SB),$72-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;L	H,H;V	a3;C	16(J),H;A(H)(F*1),H;W$-16,H;A	H,H;A(H)(F*1),H;L	H,H;V	a1;B	·_consts+176(SB),H;A(H)(F*1),H;L	H,H;Z	a0;W$16,H;A(H)(F*1),H;B	·_consts+184(SB),M;A(M)(F*1),F;I	F,H;Z	a8;a0:U	J,J;A$8521472,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a4
d
a1:C	316(H),J;A(J)(F*1),N;L	N,N;Z	a2
A	G,l1+12(FP)
A	H,56a;A	J,60a;B D,(f);S ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),F
A	l1+12(FP),J
C	8(J),H;A$775,(F)(H*1);A	J,H;A	D,(F)(H*1);A	60a,H;A(H)(F*1),N;L	N,N;Z	a8;U	D,D;U	N,N;X	a6;a2:C	8(G),D;A$7,(F)(D*1);A	G,D;A$23707240,(F)(D*1)
d
a3:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	a4
d
a4:
d
a5:A	52a,M;W$8,M;B	D,G
A	l1+12(FP),J
A	M,D;A	H,N;A	60a,H;a6:A	D,52a;A	N,48a;A	56a,M;C	332(M),R;A(R)(F*1),R;W	D,R;A	R,R;A(F)(R*1),R;C	4(R),K;P(F)(K*1),K;AE$6,K;AH	a7;A	R,K;v(F)(K*1);a7:B	G,D;A	R,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11570(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;A	48a,H;v	H;A	60a,N;A(N)(F*1),M;I	M,H;AO	a5;a8:
d

TEXT ·Fn7318(SB),$64-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;L	H,H;V	a5;C	16(J),H;A(H)(F*1),H;W$-16,H;A	H,H;A(H)(F*1),J;L	J,J;V	a1;B	·_consts+176(SB),H;A(F)(H*1),H;L	H,H;Z	a0;W$16,H;A(H)(F*1),H;B	·_consts+184(SB),M;A(M)(F*1),F;I	F,H;Z	a3;a0:U	J,J;A$8521472,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a6
d
a1:C	8(J),H;P(F)(H*1),H;I	H,$11;V	a2
A	G,l1+12(FP)
A	J,52a;C	24(J),H;A(H)(F*1),G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn12019(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),G;B	·_consts+176(SB),F;A(G)(F*1),F;L	F,F;V	a3;A	52a,J;B	G,F
A	l1+12(FP),G
a2:A	J,H;A(F)(H*1),H;C	48(H),N;A(N)(F*1),N;C	52(H),M;A(M)(F*1),M;W$56,H;A(H)(F*1),H;C	8(G),R;A	H,(F)(R*1);C	4(G),R;A	M,(F)(R*1);A	G,M;A	N,(F)(M*1);L$65280,H;Z	a3;C	4(N),H;A(H)(F*1),H;A	H,M;j$15,H;j$128,M;I	H,$8;A$0,H;s	M,H;L	H,H;Z	a4;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn13807(SB)
B	m+0(FP),G
I	40(G),$0;V	a6;a3:
d
a4:A	N,D;v(F)(D*1)
d
a5:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Z	a7;a6:
d
a7:
d

TEXT ·Fn7339(SB),$120-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
B	32(D),F;A	80(D),M;A	M,92a;C-16(M),R;A	R,80a;A	R,80(D);C	16(J),K;A	K,100a;C	8(G),O;B(O)(F*1),T;A(K)(F*1),Y;AY	T,T;V	a0;A	Y,88a;A	O,96a;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),F;A	96a,G;B(F)(G*1),T
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),N
A	92a,M;A	80a,R;A	100a,K;A	88a,Y;a0:C	120(Y),O;A(O)(F*1),O;W$116,Y;A(Y)(F*1),Y;AC	T,Y;C(O)(Y*4),Y;A	Y,Y;A(Y)(F*1),Y;I	Y,$-1;V	a1;U	Y,Y;X	a8;a1:C(Y)(O*1),c;C	24(c),c;A	c,c;A(F)(c*1),c;W	O,Y;I	G,c;Z	a8;A	O,72a;B	T,104a;X	a3;a2:A	Y,c;A	M,Y;A	92a,M;a3:C	16(Y),M;B(F)(M*1),M;g	M,T;V	a5;L	c,c;Z	a5;C	16(c),M;A(F)(M*1),M;C	16(G),R;A(F)(R*1),R;I	R,M;Z	a4;A	80a,R;X	a5;a4:A	Y,76a;C	20(c),J;W$20,G;A	M,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	a7;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	80a,R;A	100a,K;A	72a,O;B	104a,T;A	76a,Y;B	H,F
A	l3+20(FP),H
a5:C	12(Y),M;A(M)(F*1),M;I	M,$-1;Z	a6;C(M)(O*1),Y;C	24(Y),Y;A	Y,Y;A(F)(Y*1),Y;W	O,M;I	G,Y;V	a2;A	M,Y;A	92a,M;X	a8;a6:A	92a,M;U	Y,Y;X	a8;a7:B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	92a,M;A	80a,R;A	100a,K;B	H,F;A	76a,Y
A	l3+20(FP),H
a8:L	Y,Y;Z	aa;B	·_consts+192(SB),O;A(F)(O*1),O;C	196(O),T;A(F)(T*1),T;I	G,T;Z	ad;C	16(G),Y;A(F)(Y*1),Y;C	16(T),c;A(F)(c*1),c;I	c,Y;V	ae;L	Y,Y;V	a9;U	T,T;X	an;a9:A	Y,84a;C	20(G),c;W$20,T;X	al;aa:B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn13558(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ac;ab:A	92a,G;A	G,80(F)
A D,r0+24(FP)
d
ac:U	D,D
A D,r0+24(FP)
d
ad:A(F)(K*1),K;W$4,K;A(F)(K*1),K;A	R,O;A	K,(F)(O*1);W$-12,M;A	G,(F)(M*1);B	·_consts+184(SB),M;A(F)(M*1),J;U	G,G;A$9199578,N;A	R,H;B D,(f);A J,8a;B G,16a;A N,24a;A H,28a;S ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	ac;A$28089048,D;X	ab;ae:W$12,O;A(F)(O*1),O;I	G,O;Z	ad;C	16(O),T;A(F)(T*1),T;I	T,Y;V	aa;L	Y,Y;Z	af;C	20(G),T;W$20,O;X	ai;af:U	O,O;ag:L	O,O;V	aa;X	ad;ah:AK	Y;v	T;v	O;A	92a,M;ai:A	T,c;P(F)(c*1),c;A	O,M;P(F)(M*1),M;I	M,c;V	aj;I	Y,$1;V	ah;A	92a,M;U	O,O;X	ag;aj:u	M,c;A	92a,M;A	c,O;X	ag;ak:AK	Y;v	c;v	T
A	l0+8(FP),J
A	l3+20(FP),H
al:A	c,J;P(F)(J*1),J;A	T,H;P(F)(H*1),H;I	H,J;V	am;I	Y,$1;V	ak
A	l0+8(FP),J
A	l3+20(FP),H
A	84a,Y;U	T,T;X	an;am:u	H,J
A	l3+20(FP),H
A	84a,Y;A	J,T
A	l0+8(FP),J
an:L	T,T;V	ae;X	ad

TEXT ·Fn7418(SB),$72-36
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),R
A	80(D),F;A	F,56a;C-16(F),M;B	32(D),K;A	M,80(D);I	R,$16;V	a0;B	·_consts+208(SB),O;P(O)(K*1),O;AE$0,O;AH	a7;a0:B	·_consts+200(SB),O;A(K)(O*1),O;I	O,$2;Z	a6;I	R,$8;Z	a1;B	·_consts+216(SB),O;P(O)(K*1),O;AE$0,O;AH	a5;a1:L	G,G;Z	a2
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	R,l5+28(FP)
A	M,60a;C	16(G),F;A(F)(K*1),F;A	F,52a;C	20(G),J;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	52a,H;I	D,H;V	a3;B	G,D
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),N
B	F,K;A	56a,F;a2:C(H)(N*1),J;A	J,J;A	G,(K)(J*1);U	G,G;X	aa;a3:
A	l5+28(FP),M
I	M,$8;V	a4;B	G,D;A	56a,F;A$-1,G;X	aa;a4:
A	l0+8(FP),M
A	M,M;A(M)(F*1),M;A	60a,H;A	H,R;A	M,(F)(R*1);B	G,D;U	J,J;A$2,G;A$8582612,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;B	F,D;A	56a,F;A$-1,G;X	aa;a5:A$8485191,J;B D,(f);A J,8a;S ·gcasmFwdFn7365(SB)
B	m+0(FP),G
I	40(G),$0;V	a8;B	G,D;A	56a,F;A$-1,G;X	aa;a6:A$2,J;A$8875545,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn7367(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;B	F,D;A	56a,F;A$-1,G;X	aa;a7:U	J,J;A$8767830,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a9;a8:U	D,D
A D,r0+32(FP)
d
a9:B	F,D;A	56a,F;A$-1,G;aa:A	F,80(D);A	G,D
A D,r0+32(FP)
d

TEXT ·Fn7444(SB),$96-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;C-32(N),R;A	R,80(D);C-16(N),K;A	G,(F)(K*1);C	4(G),K;P(K)(F*1),K;AE$6,K;AF	a0;A$6,G;X	a1;a0:A	G,K;v(F)(K*1);A$262,G;a1:
B	D,m+0(FP)
A	N,80a;A	R,84a;C-8(N),K;A	G,(F)(K*1);B	·_consts+224(SB),K;P(K)(F*1),O;I	O,$1;V	a2;t$0,(F)(K*1);C-24(N),M;A$0,(F)(M*1);U	J,J;A$2,G;A$8662288,N;A	J,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	D,F;A	80a,J;X	a5;a2:t$1,(F)(K*1);C-16(N),M;U	J,J;A$27997112,G;A	R,N;A$1,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn12020(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a6;I	D,$-1;Z	a3;B	32(F),G;A	80a,J;C-24(J),H;P(H)(G*1),N;L	N,N;V	a4;A$1,(G)(H*1);X	a4;a3:B	F,D;A	84a,J;B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),G;A	80a,J;C-24(J),F;A$0,(G)(F*1);B	D,F;a4:n	·_consts+224(SB),G;t$0,(G);a5:W$-16,J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A	84a,J;B D,(f);A J,8a;S ·gcasmFwdFn7440(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;A	D,76a;B	G,D;A	84a,J;B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Z	a7;a6:U	D,D
A D,r0+16(FP)
d
a7:A	80a,F;A	F,80(G);A	76a,D
A D,r0+16(FP)
d

TEXT ·Fn7462(SB),$88-24
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
AZ	AL,(D);C	28(N),J;j$-8,J;B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;A	D,56a;B	32(G),F;C	16(D),H
A	l2+16(FP),N
A	N,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B	H,64a;B$94489280513,M;B	M,(F)(H*1);L	N,N;Z	a0;B	F,72a;C	20(D),J;B	G,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	56a,D
B	m+0(FP),G
B	72a,F
A	l2+16(FP),N
a0:C(N)(D*1),H;C	20(H),H;A	H,H;t$0,(F)(H*1)
A	l0+8(FP),J
A	D,F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13290(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),H;C	8(D),N;P(N)(H*1),M;I	M,$1;V	a1
A	l3+20(FP),G
A	G,M;B(H)(M*1),M;W$8,G;A(G)(H*1),G;A	G,(H)(N*1);A	D,G;B	M,(H)(G*1);X	a3;a1:I	M,$7;V	a2;A	D,N;A(N)(H*1),J;B	F,D
A	l3+20(FP),G
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13302(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;B	D,F;X	a3;a2:A	D,52a;A	N,60a;A	D,J
A	l3+20(FP),G
B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13259(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),H;A	60a,G;A$775,(H)(G*1);A	52a,G;A	G,G;A	D,(H)(G*1);a3:A	56a,J;C	4(J),G;P(G)(H*1),G;AE$6,G;AH	a5;B	64a,G;A(H)(G*1),N;C-1(N),M;A	M,(H)(G*1);I	N,$1;V	a5;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:
d
a5:
d

TEXT ·Fn7602(SB),$72-24
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
E l3+20(FP),H
A	80(D),F;A	F,52a;C-192(F),M;A	M,60a;B	32(D),R;A	M,80(D);A$-1,K;U	O,O;U	T,T;X	a1;a0:
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),N
B	F,R;A	56a,O;A	G,T
A	l1+12(FP),G
A	52a,F;a1:I	K,$1;Z	a2;C	8(J),K;A$0,(R)(K*1);B	·_consts+232(SB),K;C-176(F),O;A(R)(K*1),T;A	O,(R)(K*1);I	F,$180;Z	a9;C-180(F),K;C-172(F),Y;A$1,(R)(Y*1);A	O,Y;A	K,(R)(Y*1);U	K,K;X	a3;a2:A	T,K;A	O,T;a3:A	T,56a;L	K,K;Z	a7;B	·_consts+232(SB),K;A	T,(R)(K*1);C	8(J),K;A	K,K;P(R)(K*1),R;L	R,R;Z	a5;B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;Z	a4;B	32(D),F;X	a8;a4:
A	l3+20(FP),H
a5:A	H,J;B D,(f);A J,8a;S ·gcasmFwdFn15366(SB)
B	m+0(FP),D
I	40(D),$0;Z	a6;B	32(D),F;X	a8;a6:B D,(f);S ·gcasmFwdFn13860(SB)
B	m+0(FP),D
I	40(D),$0;Z	aa;B	32(D),F;X	a8;a7:B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn7547(SB)
B	m+0(FP),D
B	32(D),F;I	40(D),$0;Z	af;a8:B	48(D),H;I	44(D),$0;A$0,40(D);V	ad;A	60a,M;A	M,80(D);C	4(H),R;A	R,R;A	H,H;A(F)(H*1),J;C	4(J),H;A(F)(H*1),H;A(F)(R*1),G;L	H,H;Z	ac;A	52a,R;I	R,$180;Z	ac;C-180(R),K;A	J,O;A(F)(O*1),O;I	O,K;A$0,K;AW	H,K;L	K,K;V	a0;X	ab;a9:S Hp10(SB);X	aj;aa:S Hp10(SB);X	ai;ab:B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn14365(SB)
B	m+0(FP),F
I	40(F),$0;V	ae;S Hp10(SB);X	ah;ac:S Hp10(SB);X	ag;ad:A$1,40(D);ae:
d
af:B	·_consts+232(SB),G;A	56a,J;A	J,(F)(G*1);A	52a,G;A	G,80(D)
d
ag:X	ag;ah:X	ah;ai:X	ai;aj:X	aj

TEXT ·Fn7701(SB),$48-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A$27823328,H;X	a1;a0:W$32,H;a1:C-20(H),N;A	N,N;A(N)(F*1),N;L	N,N;Z	a2;C	4(N),M;P(F)(M*1),M;AE$6,M;AH	a2;A	N,M;A(M)(F*1),R;C-1(R),K;A	K,(F)(M*1);I	R,$1;V	a2;A	H,36a;A	N,J;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
A	36a,H;a2:A	H,N;A(F)(N*1),N;I	N,$999999;V	a0;B	·_consts+240(SB),G;A(G)(F*1),G;B	·_consts+248(SB),H;A	G,(F)(H*1);A$27997528,J;B D,(f);A J,8a;S ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$27997584,J;B D,(f);A J,8a;S ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$27997640,J;B D,(f);A J,8a;S ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F;B	·_consts+256(SB),H;A(H)(F*1),J;L	J,J;Z	a3;B D,(f);A J,8a;S ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;n	·_consts+256(SB),G;A(G),J;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;a3:B	·_consts+264(SB),H;A(H)(F*1),J;C	4(J),H;P(F)(H*1),H;AE$6,H;AH	a4;A	J,H;A(F)(H*1),N;C-1(N),M;A	M,(F)(H*1);I	N,$1;V	a4;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
a4:
A	l1+12(FP),J
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13408(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:U	D,D
A D,r0+16(FP)
d
a6:U	D,D
A D,r0+16(FP)
d

TEXT ·Fn7828(SB),$88-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	80(D),H;A	H,60a;C-32(H),M;A	M,80(D);C-20(H),M;A$0,(F)(M*1);C-8(H),M;A$13,(F)(M*1);C-16(H),M;A	M,76a;C-20(H),R;A	R,(F)(M*1);W$-16,H;A	H,72a;A	N,J;A$8681544,G;A$13,N;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn13291(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;V	a0;B	F,D
A	l2+16(FP),J
A$8835775,G;U	N,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn7818(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;X	a5;a0:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A$23386112,N
A	l2+16(FP),H
B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn7822(SB)
B	m+0(FP),D
I	40(D),$0;V	a3
A	l2+16(FP),J
A$8681544,G;A$13,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13311(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G
A	l2+16(FP),F
C	56(F),J;A(J)(G*1),J;L	J,J;Z	a1;B	D,F;X	a5;a1:
A	l1+12(FP),J
C	12(J),H;A(H)(G*1),N;L	N,N;Z	a2;B	D,F;X	a5;a2:A$1,(G)(H*1);B D,(f);S ·gcasmFwdFn11434(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F;A	76a,H;A	D,(F)(H*1)
A	l2+16(FP),J
W$100,J;A	J,64a;B	G,D;A	72a,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13516(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	76a,F;A(F)(G*1),F
A	l1+12(FP),H
W$8,H;A	H,68a;A	F,(G)(H*1);A$8192,J;B D,(f);A J,8a;S ·gcasmFwdFn11454(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F;A	76a,H;A	D,(F)(H*1);B	G,D;A	64a,J;A	72a,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13516(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:B	32(F),D;A	76a,G;A(G)(D*1),G;A	68a,J;A(J)(D*1),J;C	4(J),H;A$8192,(D)(H*1);A	J,J;A	G,(D)(J*1);a5:A	60a,D;A	D,80(F)
d

TEXT ·Fn7860(SB),$80-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	80(D),H;A	H,52a;C-32(H),M;A	M,80(D);C	8(J),R;P(R)(F*1),R;I	R,$4;V	a0;A	J,M;B(F)(M*1),M;B$4294967296,R;g	M,R;AH	a9;C-8(H),R;B	M,(F)(R*1);C-16(H),M;A$-1,(F)(M*1);C-16(H),F;A	N,J;A$9011934,G;A	F,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn7818(SB)
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),D
A	l1+12(FP),G
A	52a,H
A	l2+16(FP),N
U	M,M;B	D,J;B	F,D;B	J,F;X	a9;a0:A	M,68a;I	R,$6;V	a1;A	J,R;A(R)(F*1),F;U	J,J;X	a2;a1:B D,(f);A J,8a;S ·gcasmFwdFn13655(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;A	D,F;A	F,J;B	G,D;a2:A	J,64a;C	20(F),J;A	J,56a;B D,(f);A J,8a;S ·gcasmFwdFn14050(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;A	D,60a;B	32(G),F;L	D,D;V	a3;A	68a,N;A	N,H;A	56a,M;A	M,(F)(H*1);B	G,D
A	l2+16(FP),J
A$9005242,G;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn7818(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),F;A	60a,D
B	m+0(FP),G
a3:A	64a,J;L	J,J;V	a4;B	G,D
A	l1+12(FP),G
A	52a,H
A	l2+16(FP),N
A	60a,M;X	a9;a4:C	4(J),H;P(F)(H*1),H;AE$6,H;AF	a5;B	G,D
A	l1+12(FP),G
A	52a,H
A	l2+16(FP),N
A	60a,M;X	a9;a5:A	J,H;A(F)(H*1),N;C-1(N),M;A	M,(F)(H*1);I	N,$1;Z	a6;B	G,D
A	l1+12(FP),G
A	52a,H
A	l2+16(FP),N
A	60a,M;X	a9;a6:B	G,D;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a8;a7:
d
a8:B	32(G),F;B	G,D
A	l1+12(FP),G
A	52a,H
A	l2+16(FP),N
A	60a,M;a9:C	56(N),J;A(F)(J*1),J;L	J,J;V	aa;A	G,G;A	M,(F)(G*1);aa:A	H,80(D)
d

TEXT ·Fn8003(SB),$72-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,56a;C-16(N),H;A	H,80(D);C	28(J),M;A(M)(F*1),J;C-12(N),M;C-8(N),R;A	R,(F)(M*1);A	H,M;C-4(N),R;A	R,(F)(M*1);A$8635180,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),M;I	D,$-1;Z	a1;A	56a,R;C-8(R),K;A(M)(K*1),K;I	K,$1248;Z	a0;B	·_consts+272(SB),R;A(R)(M*1),J;B	F,D;A$1,G;A$8839564,N;U	H,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;X	a4;a0:C-4(R),G;A(G)(M*1),G;A	G,60a;B	F,D;B D,(f);S ·gcasmFwdFn11440(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),F;C	16(D),J;A$32,(F)(J*1);C	8(D),J;B$0,(F)(J*1);A	D,J;B$94489280513,H;B	H,(F)(J*1);A	60a,J;A	J,H;B(H)(F*1),H;C	20(D),N;B	H,(F)(N*1);C	8(J),H;B(H)(F*1),H;C	28(D),N;B	H,(F)(N*1);C	16(J),H;B(H)(F*1),H;C	36(D),N;B	H,(F)(N*1);W$24,J;B(J)(F*1),J;C	44(D),H;B	J,(F)(H*1);C	52(D),J;t$0,(F)(J*1)
A	l1+12(FP),J
C	8(J),H;A$262,(F)(H*1);A	J,J;A	D,(F)(J*1);B	G,F;X	a4;a1:B	·_consts+176(SB),G;A(G)(M*1),J;B	F,D;B D,(f);A J,8a;S ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:
d
a3:B	G,F;a4:A	56a,D;A	D,80(F)
d

TEXT ·Fn8126(SB),$80-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(F)(H*1),H;L	H,H;V	a4
A	G,l1+12(FP)
C	16(J),H;A(H)(F*1),J;C-4144(J),H;A	H,H;B(F)(H*1),F;j$3840,F;g	F,$256;V	a1;W$-4100,J;A	J,48a;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	28(D),J;j$-8,J
B	m+0(FP),D
B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;C	16(D),H;A	60a,N;A	N,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,M;B	M,(F)(H*1);L	N,N;Z	a0;A	D,56a;B	F,64a;C	20(D),J;B	G,D;A	48a,G;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);A	56a,D;B	64a,F;A	60a,N;a0:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	D,(F)(G*1);C(D)(N*1),D;C	20(D),D;A	D,D;t$0,(F)(D*1)
d
a1:A	J,52a;W$-4168,J;B D,(f);A J,8a;S ·gcasmFwdFn8125(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;I	D,$-1;Z	a3;B	32(G),D;A	52a,G;W$-4152,G;A	G,G;A(G)(D*1),G
A	l1+12(FP),F
A	F,J;A	G,(D)(J*1);C	4(G),J;P(D)(J*1),J;AE$6,J;AH	a2;A	G,G;v(D)(G*1);C	8(F),G;A$262,(D)(G*1);X	a3;a2:C	8(F),G;A$6,(D)(G*1)
d
a3:
d
a4:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:
d
a6:
d

TEXT ·Fn8282(SB),$104-28
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),N
B	32(D),F;A	80(D),H;A	H,88a;C-16(H),T;A	T,80(D);C	16(J),Y;A(Y)(F*1),Y;B	·_consts+280(SB),c;A(c)(F*1),c;I	c,Y;Z	a0;C	288(Y),M;A(M)(F*1),M;W$4,M;A(M)(F*1),M;C	12(M),R;A(R)(F*1),R;I	R,c;V	a6;a0:C	8(G),M;P(M)(F*1),M;I	M,$4;V	a1;A	G,G;B(F)(G*1),G;X	a2;a1:
A	J,l0+8(FP)
A	N,l2+16(FP)
A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn8268(SB);B 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;B	32(G),F;B	·_consts+176(SB),H;A(H)(F*1),H;L	H,H;V	a5
A	l0+8(FP),J
A	88a,H
A	l2+16(FP),N
B	D,G
B	m+0(FP),D
a2:C-32(J),M;A	M,M;B(F)(M*1),M;g	M,G;AO	a3;U	G,G;X	a9;a3:C-24(J),M;A	M,M;y$4,G;W(F)(M*1),G;L	N,N;V	a4;W$8,G;P(G)(F*1),G;I	G,$1;Aq	CL;P	CL,G;X	a9;a4:A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn13668(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;A	88a,H;A	D,F;B	G,D;A	F,G;X	a9;a5:B	G,D;A	88a,H;U	G,G;X	a9;a6:A	T,92a;A	Y,N;A	T,H;A	G,R;U	K,K;A	K,O;A	J,G;A	M,J;A$1,M;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;A R,28a;A K,32a;A O,36a;S ·gcasmFwdFn12023(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	92a,J;B D,(f);A J,8a;S ·gcasmFwdFn13668(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;A	D,84a;B	G,D;A	92a,J;B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Z	a8;a7:U	D,D
A D,r0+24(FP)
d
a8:B	G,D;A	88a,H;A	84a,G;a9:A	H,80(D);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn8353(SB),$56-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,R;u	M,H;I	H,$65536;AJ	a0;S Hp10(SB);X	a9;a0:
B	D,m+0(FP)
B	32(D),H;C-32(R),M;A	M,80(D);C	28(J),M;A(H)(M*1),M;L	M,M;V	a4;C	16(J),M;A(M)(H*1),M;C-88(M),R;A	R,R;A(R)(H*1),R;L	R,R;Z	a3;C-84(M),N;A	N,N;A(N)(H*1),N;C(N)(N*4),N;C(R)(N*8),N;A	N,N;A(N)(H*1),J;C	64(J),N;A(N)(H*1),N;W$8,N;n	N,H;E(H),H;B	64(D),N;g	N,H;z	a8;B	56(D),N;w$4,H;B(N)(H*1),M;B	8(N)(H*1),F;B	Ty1(SB),H;g	M,H;V	a7
A	G,l1+12(FP)
B(F),G;q$-24;S	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a6;L	D,D;Z	a5;B	32(G),F;C	8(D),J;A(J)(F*1),J;L$65280,J;Z	a2;P	BL,J;I	J,$10;V	a1;A	D,D;A(D)(F*1),D;C	17(D),J;P(F)(J*1),J;W$8,D;L	J,J;Z	a2;a1:A	D,J;A(F)(J*1),J;v(F)(J*1);a2:A	D,J;B(F)(J*1),J;W$8,D;A(D)(F*1),D
A	l1+12(FP),H
C	8(H),N;A	D,(F)(N*1);A	H,D;B	J,(F)(D*1);X	a5;a3:U	J,J;A$9057933,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a6;B	F,G;X	a5;a4:B D,(f);S ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	a6;a5:W$32,80(G)
d
a6:
d
a7:B	M,D;B	H,J;B	Ty2(SB),G;S	Tsig(SB);a8:S	Tbnd(SB);a9:X	a9

TEXT ·Fn8500(SB),$104-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,80a;C-32(N),H;A	H,80(D);C	16(J),M;C	28(J),R;A(R)(F*1),J;B	·_consts+288(SB),R;A(R)(F*1),R;C-28(N),K;A	H,O;C-20(N),T;A(M)(F*1),M;A	M,60a;A	R,(F)(K*1);A	T,(F)(O*1);A$9242667,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;I	D,$-1;Z	a7;B	32(F),H;A	80a,J;C-20(J),M;A(H)(M*1),M;A	60a,G;C-8(G),R;A	R,R;A(R)(H*1),R;A(M)(H*1),N;L	R,R;V	a2;C	8(N),D;C-80(G),N;P(N)(H*1),N;A(H)(D*1),D;AE$2,N;AH	a0;C-72(G),N;A(N)(H*1),N;W$-76,G;A(G)(H*1),G;AC	D,G;C(N)(G*4),G;A	G,G;A(G)(H*1),G;I	G,$-1;V	ai;U	D,D;X	ah;a0:C-68(G),N;A(H)(N*1),N;g	N,D;z	a1;W$-72,G;y$4,D;W(H)(G*1),D;C	8(D),G;P(G)(H*1),G;L	G,G;V	ah;a1:U	D,D;X	ah;a2:W$-88,G;W$-16,J;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn8471(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),H;I	D,$-1;Z	a5;A	80a,M;C-8(M),R;A(R)(H*1),G;A	G,76a;C	8(G),R;B(H)(R*1),K;AY	K,K;V	a3;A	R,84a;B	F,D;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),H;A	84a,G;B(H)(G*1),K;A	76a,G;B	D,F;A	80a,M;a3:A	60a,R;C-72(R),O;A(H)(O*1),O;W$-76,R;A(H)(R*1),R;AC	K,R;C(O)(R*4),R;A	R,R;A(R)(H*1),R;I	R,$-1;Z	a4;C(O)(R*1),T;C	24(T),T;A	T,T;A(T)(H*1),T;W	O,R;I	T,G;Z	ac;A	O,68a;B	K,88a;X	ad;a4:U	D,D;X	a9;a5:A$1,D;X	a8;a6:
d
a7:A	80a,D;A	D,80(F)
d
a8:
A	l1+12(FP),G
W$8,G;L	D,D;A$2,D;A$3,J;s	J,D;A	D,(H)(G*1);X	a7;a9:C	4(G),N;P(H)(N*1),N;L	D,D;Aq	R9B;P	R9B,R;AE$6,N;AF	aa;A	R,D;X	a8;aa:A	G,N;A(H)(N*1),K;C-1(K),O;A	O,(H)(N*1);I	K,$1;Z	ab;A	R,D;X	a8;ab:A	R,64a;B	F,D;A	G,J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),H;B	G,F;A	64a,D;X	a8;ac:A	R,D;X	a9;ad:C	16(R),Y;B(Y)(H*1),Y;g	Y,K;V	ae;L	T,T;Z	ae;C	16(T),Y;A(Y)(H*1),N;C	16(G),Y;A(Y)(H*1),Y;I	Y,N;V	ae;A	R,72a;C	20(T),J;W$20,G;B	F,D;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	ag;A	76a,G;A	80a,M;A	72a,R;B	88a,K;A	68a,O;ae:W$12,R;A(R)(H*1),R;I	R,$-1;Z	af;C(R)(O*1),T;C	24(T),T;A	T,T;A(H)(T*1),T;W	O,R;I	T,G;V	ad;X	ac;af:U	D,D;X	a9;ag:A	76a,G;A	80a,M;A	72a,R;X	ac;ah:L	D,D;Aq	CL;P	CL,D;X	a8;ai:C(G)(N*1),M;C	16(M),M;A	M,M;B(M)(H*1),M;C(G)(N*1),R;g	M,D;V	aj;C(G)(N*1),M;C	24(M),M;A	M,M;A(M)(H*1),M;L	M,M;Z	ak;aj:C(G)(N*1),G;C	12(G),G;A	G,G;A(G)(H*1),G;I	G,$-1;V	ai;U	D,D;X	ah;ak:A	R,D;X	ah

TEXT ·Fn8553(SB),$56-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,44a;C-32(H),N;A	N,80(D);C	24(G),M;C	24(J),R;A(R)(F*1),R;A(M)(F*1),M;L	R,R;V	a1;C	16(J),R;B(R)(F*1),R;L	M,M;Z	a0;C-8(H),K;A$4,(F)(K*1);C-16(H),K;B	R,(F)(K*1);A	N,R;A	M,(F)(R*1);W$4,M;P(F)(M*1),M;L$64,M;A$262,M;A$6,R;s	R,M;X	a2;a0:C	16(G),N;B(F)(N*1),N;g	N,R;A$-1,N;A$1,M;As	M,N;X	a6;a1:L	M,M;V	a3;C-16(H),K;A	R,(F)(K*1);W$4,R;A(R)(F*1),R;C	16(G),K;B(K)(F*1),K;A	N,O;B	K,(F)(O*1);C-8(H),K;L$64,R;A$262,R;A$6,O;s	O,R;A	R,(F)(K*1);A$4,M;a2:C-24(H),R;A	M,(F)(R*1);C-16(H),J;A	N,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13685(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),G
A	l0+8(FP),J
A	44a,H;A	D,N;B	F,D;B	G,F
A	l1+12(FP),G
X	a6;a3:A	R,J;A	M,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13687(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:U	D,D
A D,r0+16(FP)
d
a5:B	32(F),G
A	l0+8(FP),J
A	44a,H;A	D,N;B	F,D;B	G,F
A	l1+12(FP),G
a6:A	H,80(D);An	N;L	N,N;V	a7;W$12,J;A(F)(J*1),J;W$12,G;A(F)(G*1),G;I	G,J;BQ	CL;Az	DL;P	DL,F;P	CL,N;u	F,N;a7:A	N,D
A D,r0+16(FP)
d

TEXT ·Fn8561(SB),$56-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,44a;C-32(H),N;A	N,80(D);C	24(G),M;C	24(J),R;A(R)(F*1),R;A(M)(F*1),M;L	R,R;V	a1;C	16(J),R;B(R)(F*1),R;L	M,M;Z	a0;C-8(H),K;A$4,(F)(K*1);C-16(H),K;B	R,(F)(K*1);A	N,R;A	M,(F)(R*1);W$4,M;P(F)(M*1),M;L$64,M;A$262,M;A$6,R;s	R,M;X	a2;a0:W$16,G;B(F)(G*1),G;g	G,R;A$-1,G;A$1,F;As	F,G;X	a8;a1:L	M,M;V	a3;C-16(H),K;A	R,(F)(K*1);W$4,R;A(R)(F*1),R;C	16(G),K;B(K)(F*1),K;A	N,O;B	K,(F)(O*1);C-8(H),K;L$64,R;A$262,R;A$6,O;s	O,R;A	R,(F)(K*1);A$4,M;a2:C-24(H),R;A	M,(F)(R*1);C-16(H),J;A	N,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13685(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),G;X	a6;a3:A	R,J;A	M,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13687(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:U	D,D
A D,r0+16(FP)
d
a5:B	32(F),G;a6:L	D,D;Z	a7;A	44a,H;A	D,G;B	F,D;X	a8;a7:
A	l0+8(FP),J
W$12,J;A(G)(J*1),J
A	l1+12(FP),H
W$12,H;A(G)(H*1),G;I	G,J;BQ	CL;Az	BL;P	BL,J;P	CL,D;u	J,D;A	44a,H;A	D,G;B	F,D;a8:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn8690(SB),$48-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;B	·_consts+296(SB),H;A(F)(H*1),H;L	H,H;Z	a0;A	H,J;B D,(f);A J,8a;S ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;n	·_consts+296(SB),G;A(G),J;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
a0:n	·_consts+304(SB),F;A(F),F;L	F,F;Z	a1;A	F,J;B D,(f);A J,8a;S ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;n	·_consts+304(SB),G;A(G),J;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
a1:A$28001344,J;B D,(f);A J,8a;S ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$28001496,J;B D,(f);A J,8a;S ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$8693501,J;B D,(f);A J,8a;S ·gcasmFwdFn11233(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$8688729,J;B D,(f);A J,8a;S ·gcasmFwdFn11233(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$8688881,J;B D,(f);A J,8a;S ·gcasmFwdFn11233(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$28005680,J;A$1,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn8758(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;n	·_consts+312(SB),F;A(F),J;L	J,J;Z	a2;B D,(f);A J,8a;S ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;n	·_consts+312(SB),G;A$0,(G);a2:
A	l0+8(FP),J
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn801(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a3;A$9401142,J;B D,(f);A J,8a;S ·gcasmFwdFn11120(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$8661837,J;B D,(f);A J,8a;S ·gcasmFwdFn11120(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$8653703,J;B D,(f);A J,8a;S ·gcasmFwdFn11120(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$9511198,J;B D,(f);A J,8a;S ·gcasmFwdFn11120(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$9057044,J;B D,(f);A J,8a;S ·gcasmFwdFn11120(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$8807162,J;B D,(f);A J,8a;S ·gcasmFwdFn11120(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$28010648,J;B D,(f);A J,8a;S ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$28010096,J;B D,(f);A J,8a;S ·gcasmFwdFn13313(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:U	D,D
A D,r0+16(FP)
d
a4:U	D,D
A D,r0+16(FP)
d

TEXT ·Fn8698(SB),$96-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,76a;C-16(H),N;A	N,80(D);C	28(J),N;A(F)(N*1),N;I	N,$1;V	av
A	G,l1+12(FP)
C	56(J),N;P(N)(F*1),N;W$48,J;A	J,84a;I	N,$6;V	a0;A	J,N;A(N)(F*1),N;X	a1;a0:A$1,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ay;L	D,D;Z	au;B	32(F),G;A	D,N;B	G,F
B	m+0(FP),D
a1:A	N,68a;C	16(N),G;A(G)(F*1),G;A	G,80a;C	20(N),J;A	J,72a;B D,(f);A J,8a;S ·gcasmFwdFn37997(SB);E 16a,D;A	80a,G;I	D,G;V	at
B	m+0(FP),D
B	32(D),F;L	G,G;Z	ar;A	72a,G;A	G,G;n	F,G;AP(G),G;C-48(G),J;I	J,$9;z	a2;A	76a,N;X	al;a2:A	68a,H;C	21(H),N;n	F,N;AP(N),N;C-48(N),M;I	M,$9;z	a3;A$1,G;X	a9;a3:I	G,$48;V	a4;A	76a,N;X	al;a4:C	22(H),J;n	F,J;AP(J),J;C-48(J),M;W	G,G;C(G)(G*4),G;C(N)(G*1),R;C(N)(G*1),G;C-528(G),G;I	M,$10;AF	a5;C(R)(R*1),N;C(N)(N*4),N;C(J)(N*1),G;C-5328(G),G;a5:I	G,$255;z	a6;A	76a,N;X	al;a6:I	M,$10;AF	a7;A$3,J;X	a8;a7:A$2,J;a8:A	G,N;A	J,G;A	N,J;a9:A	76a,N;C-4(N),M;A	M,M;t	BL,(F)(M*1);C(H)(G*1),J;C	20(J),J;A	J,J;P(J)(F*1),J;C(H)(G*1),M;I	J,$46;V	al;C(G)(H*1),J;C	21(J),J;A	J,J;n	F,J;AP(J),J;C-48(J),R;I	R,$9;AO	al;C(H)(G*1),K;C	22(K),K;A	K,K;n	F,K;AP(K),K;C-48(K),O;I	O,$9;z	aa;A$1,G;X	ae;aa:I	J,$48;Z	al;C(G)(H*1),G;C	23(G),G;A	G,G;n	F,G;AP(G),G;C-48(G),H;W	J,J;C(J)(J*4),J;C(K)(J*1),R;C(K)(J*1),J;C-528(J),J;I	H,$10;AF	ab;W	R,R;C(R)(R*4),R;C(G)(R*1),J;C-5328(J),J;ab:I	J,$255;AO	al;I	H,$10;AF	ac;A$3,G;X	ad;ac:A$2,G;ad:A	J,R;ae:C-3(N),J;t	R9B,(F)(J*1);C(M)(G*1),J;C	21(J),J;A	J,J;P(J)(F*1),J;C(M)(G*1),H;I	J,$46;V	al;C(M)(G*1),J;C	22(J),J;A	J,J;n	F,J;AP(J),J;C-48(J),R;I	R,$9;AO	al;C(M)(G*1),K;C	23(K),K;A	K,K;n	F,K;AP(K),K;C-48(K),O;I	O,$9;z	af;A$1,G;X	aj;af:I	J,$48;Z	al;C(M)(G*1),G;C	24(G),G;A	G,G;n	F,G;AP(G),G;C-48(G),M;W	J,J;C(J)(J*4),J;C(K)(J*1),R;C(K)(J*1),J;C-528(J),J;I	M,$10;AF	ag;W	R,R;C(R)(R*4),R;C(G)(R*1),J;C-5328(J),J;ag:I	J,$255;AO	al;I	M,$10;AF	ah;A$3,G;X	ai;ah:A$2,G;ai:A	J,R;aj:C-2(N),J;t	R9B,(F)(J*1);C(H)(G*1),J;C	22(J),J;A	J,J;P(J)(F*1),J;C(H)(G*1),M;I	J,$46;V	al;C(H)(G*1),J;C	23(J),J;A	J,J;n	F,J;AP(J),J;C-48(J),R;I	R,$9;AO	al;C(H)(G*1),K;C	24(K),K;A	K,K;n	F,K;AP(K),K;C-48(K),O;I	O,$9;AO	ao;I	J,$48;Z	al;C(H)(G*1),G;C	25(G),G;A	G,G;n	F,G;AP(G),G;C-48(G),H;W	J,J;C(J)(J*4),J;C(K)(J*1),R;C(K)(J*1),J;C-528(J),J;I	H,$10;AF	ak;W	R,R;C(R)(R*4),R;C(G)(R*1),J;C-5328(J),J;ak:I	J,$255;z	am;al:U	G,G;X	aq;am:I	H,$10;AF	an;A$3,G;X	ap;an:A$2,G;X	ap;ao:A	R,J;A$1,G;ap:C-1(N),H;t	BL,(F)(H*1);C(M)(G*1),G;C	23(G),G;A	G,G;P(G)(F*1),G;L	G,G;AQ	CL;P	CL,G;aq:I	G,$1;V	as;C-4(N),G;A(G)(F*1),G
A	l1+12(FP),J
C	8(J),H;A$4,(F)(H*1);A	J,J;A	G,H;BC$16,G;U	H,G;j$-16711936,G;l$8,G;BC$24,H;U	H,G;A	G,G;B	G,(F)(J*1);X	ax;ar:A	76a,N;as:
A	l1+12(FP),G
W$8,G;A$2,(F)(G*1);X	ax;at:
B	m+0(FP),F
au:B	F,D;A$9,G;A$1,F;A$16,J;A	84a,H;X	aw;av:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	ay;A$1,G;U	F,F;U	J,J;U	H,H;aw:U	N,N;A	H,M;A	J,H;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	ay;B	F,D;A	76a,N;ax:A	N,80(D)
d
ay:
d

TEXT ·Fn8723(SB),$56-12
Q
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	J,F;A(F)(G*1),F;A	F,40a;C	24(F),H;A(H)(G*1),N;L	N,N;Z	a0;A	H,44a;U	J,J;U	N,N;X	a7;a0:W$20,F;A(G)(F*1),J;B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;A	40a,J;C	12(J),F;A(F)(G*1),F;L	F,F;Z	a2;A	F,H;A(H)(G*1),N;C-1(N),M;A	M,(G)(H*1);I	N,$1;Z	a1;C	4(F),H;A(H)(G*1),G;L$-1008,G;V	a2;A	F,J;B D,(f);A J,8a;S ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A	40a,J;X	a2;a1:A	F,J;B D,(f);A J,8a;S ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A	40a,J;a2:B D,(f);A J,8a;S ·gcasmFwdFn11603(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;A	40a,J;C	16(J),F;A(F)(G*1),H;L	H,H;Z	a4;A	F,44a;A	H,N;A(N)(G*1),M;C-1(M),R;A	R,(G)(N*1);I	M,$1;Z	a3;C	4(H),N;A(N)(G*1),N;L$-1008,N;V	a4;A	H,J;B D,(f);A J,8a;S ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;A	44a,F;A	40a,J;X	a4;a3:A	H,J;B D,(f);A J,8a;S ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;A	44a,F;A	40a,J;a4:A$0,(G)(F*1);C	8(J),F;B$0,(G)(F*1);A	J,F;B$0,(G)(F*1);B D,(f);A J,8a;S ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a5
d
a5:
d
a6:A	36a,J;W$16,J;A	F,N;A	40a,F;a7:A	J,36a;A	N,32a;W$20,F;A(G)(F*1),G;W	G,J;B D,(f);A J,8a;S ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;A	32a,F;v	F;A	44a,H;A(H)(G*1),N;I	N,F;AO	a6;A	40a,F;X	a0

TEXT ·Fn8940(SB),$88-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),G;A	G,68a;C-16(G),H;A	H,80(D);C-8(G),N;B$0,(F)(N*1);C	28(J),N;A(N)(F*1),N;I	N,$2;AF	a7;L	N,N;V	a0;U	M,M;U	N,N;X	a6;a0:C	56(J),N;P(F)(N*1),N;W$48,J;I	N,$6;Z	a3;I	N,$1;V	a1;U	M,M;U	N,N;X	a6;a1:A	H,76a;A	J,72a;A$1,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	aa;L	D,D;Z	a2;B	32(F),H;A	68a,G;A	D,N;B	H,F
B	m+0(FP),D
A	76a,H;X	a4;a2:B	F,D;A$9,G;A$1,F;A$5,J;A	72a,H;X	a8;a3:A	J,N;A(N)(F*1),N;L	N,N;Z	a5;a4:C	16(N),M;A(M)(F*1),M;W$20,N;X	a6;a5:U	M,M;U	N,N;a6:C-12(G),R;A	M,(F)(R*1);A	H,M;A	N,(F)(M*1);L	N,N;A$4,J;A$2,F;s	F,J;A	H,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11073(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	aa;X	a9;a7:U	J,J;A$1,G;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	aa;A$1,G;U	F,F;U	J,J;U	H,H;a8:U	N,N;A	H,M;A	J,H;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;A M,24a;S ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	aa;a9:A	68a,D;A	D,80(F)
d
aa:
d

TEXT ·Fn9124(SB),$80-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,56a;C-16(H),M;A	M,80(D);C	8(G),M;P(F)(M*1),M;I	M,$4;V	a0;A	G,G;B(G)(F*1),G;C-8(H),N;B	G,(F)(N*1);X	a1;a0:
A	G,l1+12(FP)
C-8(H),F;A	G,J;A	F,G;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11527(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;L	D,D;Z	a4;B	32(F),H;A	56a,N;C-8(N),M;B(M)(H*1),G;B	F,D
A	l0+8(FP),J
A	N,H;a1:B	G,64a;AY	G,G;V	a2;A$1,F;X	a3;a2:BSRQ	G,F;B$-1,N;CMOVQEQ	N,F;n$-63,F;NEGQ	F;W$-67,F;An	F;l$2,F;a3:A	F,60a;C	28(F),J;j$56,J;B D,(f);A J,8a;S ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;C	16(D),J;A	60a,H;A	H,(F)(J*1);C	8(D),J;B$0,(F)(J*1);A	D,J;B$94489280513,N;B	N,(F)(J*1);C(H)(D*1),J;C	20(J),J;A	J,J;t$0,(F)(J*1);C	19(H),J;B	64a,H;X	a8;a4:B	F,D;A$1,J;U	G,G
A	l1+12(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11508(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:
d
a6:A	56a,D;A	D,80(F)
d
a7:AK	J;B	N,H;a8:B	H,N;j$15,H;B	·_consts+320(SB),M;W	M,H;P(F)(H*1),H;C(J)(D*1),M;A	M,M;t	SIB,(F)(M*1);Am$4,N;AY	N,N;V	a7
A	l0+8(FP),J
C	8(J),H;A$262,(F)(H*1);A	J,J;A	D,(F)(J*1);B	G,F;X	a6

TEXT ·Fn9159(SB),$72-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	16(J),H;A(F)(H*1),H;I	H,$60;Z	a0;A$1,G;X	ad;a0:C	20(J),H;P(H)(F*1),H;I	H,$36;Z	a1;A$1,G;X	ad;a1:C	21(J),H;P(H)(F*1),H;I	H,$50;Z	a2;A$1,G;X	ad;a2:C	22(J),H;P(H)(F*1),H;I	H,$121;Z	a3;A$1,G;X	ad;a3:C	23(J),H;P(H)(F*1),H;I	H,$36;Z	a4;A$1,G;X	ad;a4:C	24(J),H;P(H)(F*1),H;C-48(H),M;P	R8B,M;I	M,$9;z	a5;A$1,G;X	ad;a5:C	25(J),M;P(M)(F*1),M;W$-48,M;P	R8B,R;I	R,$9;z	a6;A$1,G;X	ad;a6:C	26(J),R;P(R)(F*1),F;I	F,$36;Z	a7;A$1,G;X	ad;a7:C(H)(H*1),F;C(F)(F*4),F;C	32(F),F;A	M,H;P	SIB,H;A	F,F;j$254,F;AS(H)(F*1),M;AS-4(M),M;n	H,F;g	M,$27;z	a8;A$1,G;X	ad;a8:L	G,G;V	a9;A$12,D;X	ac;a9:
B	D,m+0(FP)
B	F,56a;A	G,J;A$8455750,G;A$4,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13251(SB);E 24a,D;L	D,D;V	aa;B	56a,F;A$12,D;X	ac;aa:
B	m+0(FP),F
B	32(F),H;C	8(D),N;P(N)(H*1),N;I	N,$4;V	ab;A	D,G;B(H)(G*1),G;B	56a,F;B	G,D;X	ac;ab:A	D,J;U	G,G;B	F,D;B D,(f);A J,8a;A G,12a;S ·gcasmFwdFn13641(SB);B 16a,D
B	m+0(FP),F
I	40(F),$0;V	ae;B	56a,F;ac:g	D,F;Aq	CL;P	CL,G;ad:A	G,D
A D,r0+16(FP)
d
ae:U	D,D
A D,r0+16(FP)
d

TEXT ·Fn9491(SB),$80-20
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),J;A	96(D),F;A	J,H;u	F,H;I	H,$65536;AJ	a0;S Hp10(SB);X	a5;a0:
B	D,m+0(FP)
A	J,56a;B	32(D),F;B	F,64a;C-384(J),F;A	F,80(D);W$-376,J;A	J,60a;U	G,G;A$376,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp32(SB);B	64a,F;n	·_consts+328(SB),F;E(F),F
B	m+0(FP),D
B	64(D),H;g	H,F;z	a4;B	56(D),H;w$4,F;B(H)(F*1),M;B	8(H)(F*1),F;B	Ty7(SB),J;g	M,J;V	a3;B(F),H;A$8912925,J;A$13,G;A$1,N;q$-32;S	H;q$32
B	m+0(FP),H
I	40(H),$0;V	a1;B	32(H),F;A	56a,M;C-16(M),R;A$0,(F)(R*1);C-96(M),R;A$23768808,(F)(R*1);W$-372,M;A	D,(F)(M*1);B	H,D;A	60a,J;U	G,G;A$536879136,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn11597(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:U	D,D
A D,r0+16(FP)
d
a2:B	32(F),H;B	H,64a;B	·_consts+336(SB),M;A	D,(H)(M*1);C	292(D),M;A$7357,(H)(M*1);C	280(D),M;A$28080636,(H)(M*1);B	F,D;A$28080636,J;A$23768808,G;A$104,N;B D,(f);A J,8a;A G,12a;A N,16a;S Hp3(SB);B	·_consts+344(SB),F;B	64a,H;A$7358,(H)(F*1);B	·_consts+352(SB),F;A$7359,(H)(F*1);B	·_consts+360(SB),F;A$16,(H)(F*1);B	·_consts+368(SB),F;A$207,(H)(F*1);B	·_consts+376(SB),F;A$0,(H)(F*1);A	56a,F
B	m+0(FP),H
A	F,80(H);U	D,D
A D,r0+16(FP)
d
a3:B	M,D;B	Ty2(SB),G;S	Tsig(SB);a4:S	Tbnd(SB);a5:X	a5

TEXT ·Fn9543(SB),$80-16
Q
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,56a;C-16(H),M;A	M,80(D);C	28(J),R;A(R)(F*1),R;C	24(J),K;P(K)(F*1),K;B	·_consts+384(SB),O;A(O)(F*1),O;C-12(H),T;A	O,(F)(T*1);A	M,O;C-4(H),T;A	T,(F)(O*1);C	16(J),F;I	K,$8;A$0,G;AW	F,G;A	R,J;A$9242667,N;A	M,H;B D,(f);A J,8a;A G,12a;A N,16a;A H,20a;S ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;Z	a0;A	56a,M;X	aa;a0:B	32(F),H;A	56a,M;C-4(M),R;A(H)(R*1),R;A(R)(H*1),R;W$-4,R;A	R,R;A(R)(H*1),R;C	16(R),K;P(K)(H*1),K;L	K,K;Z	a7;A	R,G;A(G)(H*1),G;W$68,G;A(G)(H*1),G;W$40,G;A(G)(H*1),D;P	Popcnt(SB),G;L	G,G;Z	a1;U	G,G;POPCNTL	D,G;X	a2;a1:B	H,64a;A	D,60a;A D,(f);S ·gcasmBitsOnesCount32(SB);B 8a,D
B	m+0(FP),F
B	64a,H;A	56a,M;B	D,G;A	60a,D;a2:I	G,$1;Z	a3;U	D,D;X	a6;a3:BTSQ$32,D;BSFQ	D,D;I	D,$18;z	a4;U	D,D;X	a6;a4:E	D,G;A$401407,J;AE	G,J;AH	a5;U	D,D;X	a6;a5:B	·_consts+392(SB),G;C(G)(D*4),D;A	D,D;A(D)(H*1),D;W$8,D;A(D)(H*1),D;a6:
A	l1+12(FP),G
C	8(G),J;A$4,(H)(J*1);A	G,G;E	D,D;B	D,(H)(G*1);X	aa;a7:B	F,D;U	J,J;A$9022616,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;S ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a9;a8:
d
a9:A	56a,M;aa:A	M,80(F)
d

TEXT ·Fn9959(SB),$96-16
Q
B m+0(FP),D
B	32(D),F;A	80(D),N;A	N,76a;C-16(N),H;A	H,80a;A	H,80(D);B	·_consts+400(SB),M;A(F)(M*1),M;L	M,M;V	a1;C-32(N),M;A	M,80(D);I	N,$16;Z	a0;C-24(N),H;A	H,84a;B$0,(F)(H*1);W$-24,N;U	J,J;A$1000,G;B D,(f);A J,8a;B G,16a;A N,24a;S ·gcasmFwdFn37745(SB);E 32a,D
B	m+0(FP),F
B	32(F),H;A	84a,M;B(M)(H*1),M;A	80a,R;A	R,K;A	76a,O;C-8(O),T;B	M,Y;Am$1,M;B$-8543223759426509416,D;B	F,G;BM	M;Am$28,F;Ay$1000000000,F,M;BF	M,Y;A	Y,M;A$2199023256,Y;At	Y,M;Am$41,M;B	F,(H)(K*1);B	M,(H)(T*1);B	G,D;A	O,N;B	H,F;A	R,H;a0:A	H,80(D);C-8(N),G;B(F)(G*1),G;A	H,J;B(F)(J*1),J;Ay$1000,G,G;Ay$1000000000,J,J;n	J,G;B	·_consts+440(SB),J;B(J)(F*1),H;n$10,H;g	H,G;BO	G,H;B	H,(F)(J*1);X	a4;a1:C-32(N),H;A	H,80(D);B	·_consts+408(SB),H;A(F)(H*1),J;W$-24,N;A$1,G;B D,(f);A J,8a;B G,16a;A N,24a;S ·gcasmFwdFn37745(SB);E 32a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	a2;B	·_consts+16(SB),G;A	D,(H)(G*1);A	76a,G;A	80a,N;B	F,O;A$-1,D;X	a3;a2:A	76a,G;C-4(G),J;A$0,(H)(J*1);C-24(G),J;B(J)(H*1),J;A	80a,N;A	N,M;C-8(G),R;B	J,K;Am$1,J;B$-8543223759426509416,D;B	F,O;BM	J;Am$28,F;Ay$1000000000,F,J;BF	J,K;B	F,(H)(M*1);A	K,(H)(R*1);U	D,D;a3:A	N,80(O);B	·_consts+416(SB),F;B(F)(H*1),J;n$10,J;C-8(G),M;n	H,M;E(M),M;A	N,N;B(N)(H*1),N;Ay$1000000000,N,N;n	M,N;g	J,N;B	J,M;BO	N,J;L	D,D;CMOVQNE	M,J;B	J,(H)(F*1);B	·_consts+424(SB),F;B(F)(H*1),F;B	·_consts+432(SB),N;n	J,F;BF(H)(N*1),F;B	O,D;A	G,N;B	F,H;a4:A	N,80(D);B	H,D
B D,r0+8(FP)
d

DATA ·gcf64_41cdcd6500000000+0(SB)/8,$0x41cdcd6500000000
GLOBL ·gcf64_41cdcd6500000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7fe0000000000000+0(SB)/8,$0x7fe0000000000000
GLOBL ·gcf64_7fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb999999999999a+0(SB)/8,$0x3fb999999999999a
GLOBL ·gcf64_3fb999999999999a(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff9000000000000+0(SB)/8,$0x3ff9000000000000
GLOBL ·gcf64_3ff9000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fa999999999999a+0(SB)/8,$0x3fa999999999999a
GLOBL ·gcf64_3fa999999999999a(SB),RODATA|NOPTR,$8
DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c030000000000000+0(SB)/8,$0xc030000000000000
GLOBL ·gcf64_c030000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4330000000000000+0(SB)/8,$0x4330000000000000
GLOBL ·gcf64_4330000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c330000000000000+0(SB)/8,$0xc330000000000000
GLOBL ·gcf64_c330000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfe0000000000000+0(SB)/8,$0xbfe0000000000000
GLOBL ·gcf64_bfe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41dfffffffc00000+0(SB)/8,$0x41dfffffffc00000
GLOBL ·gcf64_41dfffffffc00000(SB),RODATA|NOPTR,$8
DATA ·gcf32_ff800000+0(SB)/4,$0xff800000
GLOBL ·gcf32_ff800000(SB),RODATA|NOPTR,$4
DATA ·gcf32_42b17217+0(SB)/4,$0x42b17217
GLOBL ·gcf32_42b17217(SB),RODATA|NOPTR,$4
DATA ·gcf32_c2cff1b4+0(SB)/4,$0xc2cff1b4
GLOBL ·gcf32_c2cff1b4(SB),RODATA|NOPTR,$4
DATA ·gcf32_7f800000+0(SB)/4,$0x7f800000
GLOBL ·gcf32_7f800000(SB),RODATA|NOPTR,$4
TEXT ·Fn12997_jtpc(SB),NOSPLIT,$0-8
AS ·Fn12997(SB),D
B D,ret+0(FP)
d
TEXT ·Fn18073_jtpc(SB),NOSPLIT,$0-8
AS ·Fn18073(SB),D
B D,ret+0(FP)
d
