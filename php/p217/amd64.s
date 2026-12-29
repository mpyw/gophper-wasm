//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp0 ·gcasmH0
#define Hp205 ·gcasmH205
#define Hp219 ·gcasmH219
#define Hp4 ·gcasmH4
#define Popcnt runtime·x86HasPOPCNT
#define Sse41 runtime·x86HasSSE41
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

#define A MOVL
#define a (SP)
#define B MOVQ
#define C LEAL
#define D AX
#define E DX
#define F CX
#define G CMPL
#define H SI
#define I R10
#define J MOVLQSX
#define K BX
#define L TESTL
#define M DI
#define N R8
#define O R11
#define P CALL
#define Q MOVBLZX
#define R JNE
#define S R12
#define T R9
#define U JMP
#define V R13
#define W ADDL
#define X NO_LOCAL_POINTERS
#define Y R15
#define Z XORL
#define c JEQ
#define d ADDQ
#define f MOVBQSX
#define g SP
#define j ADJSP
#define k CMPQ
#define l RET
#define n MOVSD
#define q ANDL
#define r INCL
#define s MOVWLZX
#define t BYTE
#define u SUBL
#define v MOVB
#define w IMUL3Q
#define y SHLQ
#define z LEAQ
#define AA UCOMISD
#define AB ORL
#define AC JLS
#define AD DECL
#define AE JCS
#define AF SHLL
#define AG MOVWQSX
#define AH JCC
#define AI JGT
#define AJ SHRL
#define AK BTL
#define AM CMOVLNE
#define AN CMOVLLT
#define AO JLE
#define AP MOVW
#define AQ JGE
#define AR LONG
#define AS CVTSQ2SD
#define AT CMOVLEQ
#define AU SHRQ
#define AV XORPS
#define AW CMOVLGT
#define AY ADDSD
#define AZ MULSD
#define Aa SARQ
#define Ac MOVUPS
#define Ad JHI
#define Af TESTQ
#define Ag SUBQ
#define Ah JLT
#define Aj SETEQ
#define Ak XCHGL
#define Al SARL
#define Am ANDQ
#define An ORQ
#define Aq DIVSD
#define Ar CVTTSD2SQ
#define As SETHI
#define At NEGL
#define Au SETCS
#define Av TESTB
#define Aw SUBSD
#define Ay ROUNDSD
#define Az NOTL
#define BA CMOVLCS
#define BB POPCNTL
#define BC CVTSL2SD
#define BD CMOVLHI
#define BE IMULQ
TEXT ·Fn10619(SB),$72-12
X
B m+0(FP),D
J l0+8(FP),K
A	80(D),H;A	96(D),M;A	H,N;u	M,H;G	H,$65536;AQ	a0;P Hp0(SB);U	as;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);C	868(K),M;C	724(K),N;A	N,60a;A(N)(H*1),T;C	44(T),I;A(I)(H*1),K;Q(H)(M*1),F;A	F,56a;L	K,K;c	a1;B	·_consts+712(SB),M;d	M,H;J(H),H;B	64(D),M;k	M,H;AC	ar;B	56(D),M;y$4,H;B(H)(M*1),T;B	8(H)(M*1),E;B	Ty0(SB),H;k	T,H;R	aq;B(E),H;A	F,M;q$1,M;A	M,F;j$-16;P	H;j$16
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),H;A	60a,M;A(M)(H*1),T;C	44(T),N;A$0,(H)(N*1);A	56a,F;A	M,N;a1:C	20(T),M;A(H)(M*1),K;L	K,K;c	a2;B	·_consts+712(SB),M;d	M,H;J(H),H;B	64(D),M;k	M,H;AC	ap;B	56(D),M;y$4,H;B(H)(M*1),T;B	8(H)(M*1),E;B	Ty0(SB),H;k	T,H;R	ao;B(E),H;A	F,M;q$1,M;A	M,F;j$-16;P	H;j$16
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),H;A	60a,M;A(M)(H*1),T;C	20(T),N;A$0,(H)(N*1);A	56a,F;A	M,N;a2:C	4(T),M;A(M)(H*1),M;L	M,M;c	a3;Z	E,E;Z	K,K;U	aj;a3:C	12(T),M;A(H)(M*1),K;L	K,K;c	a4;B	·_consts+712(SB),M;d	M,H;J(H),H;B	64(D),M;k	M,H;AC	ah;B	56(D),M;y$4,H;B(H)(M*1),T;B	8(H)(M*1),E;B	Ty0(SB),H;k	T,H;R	ag;B(E),H;A	F,M;q$1,M;A	M,F;j$-16;P	H;j$16
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),H;A	60a,M;A(M)(H*1),T;C	12(T),N;A$0,(H)(N*1);A	56a,F;A	M,N;a4:C	16(T),M;A(H)(M*1),K;L	K,K;c	a5;B	·_consts+712(SB),M;d	M,H;J(H),H;B	64(D),M;k	M,H;AC	af;B	56(D),M;y$4,H;B(H)(M*1),T;B	8(H)(M*1),E;B	Ty0(SB),H;k	T,H;R	ae;B(E),H;A	F,M;q$1,M;A	M,F;j$-16;P	H;j$16
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),H;A	60a,M;A(M)(H*1),T;C	16(T),N;A$0,(H)(N*1);A	56a,F;A	M,N;a5:C	24(T),M;A(H)(M*1),K;L	K,K;c	a6;B D,(g);A K,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),H;A	60a,M;A(M)(H*1),N;W$24,N;B	·_consts+712(SB),T;d	H,T;J(T),T;B	64(D),I;A(N)(H*1),K;k	I,T;AC	ad;B	56(D),H;y$4,T;B(T)(H*1),N;B	8(T)(H*1),E;B	Ty0(SB),H;k	N,H;R	ac;B(E),H;A	56a,F;A	F,M;q$1,M;A	M,F;j$-16;P	H;j$16
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),H;A	60a,M;A(M)(H*1),T;C	24(T),N;A$0,(H)(N*1);A	56a,F;A	M,N;a6:C	56(T),M;A(H)(M*1),K;L	K,K;c	a7;B	·_consts+712(SB),M;d	M,H;J(H),H;B	64(D),M;k	M,H;AC	ab;B	56(D),M;y$4,H;B(H)(M*1),T;B	8(H)(M*1),E;B	Ty0(SB),H;k	T,H;R	aa;B(E),H;q$1,F;j$-16;P	H;j$16
B	m+0(FP),H
G	40(H),$0;R	a9;B	32(H),D;A	60a,F;A(F)(D*1),F;W$56,F;A$0,(D)(F*1);U	a8;a7:B	D,H;a8:W$32,80(H)
l
a9:
l
aa:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ab:P	Tbnd(SB);ac:B	N,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);af:P	Tbnd(SB);ag:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ah:P	Tbnd(SB);ai:A	48a,E;W$4,E;A	56a,F;A	M,K;aj:C	8(T),M;A(H)(M*1),M;W	E,M;A	M,M;B	·_consts+712(SB),T;d	H,T;J(T),T;B	64(D),I;A(M)(H*1),H;k	I,T;AC	an;B	56(D),M;y$4,T;B(T)(M*1),I;B	8(T)(M*1),M;B	Ty0(SB),T;k	I,T;R	am;A	E,48a;A	K,44a;B(M),N;A	F,T;q$1,T;A	T,52a;A	H,K;A	T,F;B	M,E;j$-16;P	N;j$16
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),H;A	44a,M;r	M;A	60a,N;A(N)(H*1),T;C	4(T),I;A(I)(H*1),I;G	I,M;Ad	ai;C	8(T),M;B	·_consts+712(SB),T;d	H,T;J(T),T;B	64(D),I;A(M)(H*1),K;k	I,T;AC	al;B	56(D),H;y$4,T;B(T)(H*1),M;B	8(T)(H*1),E;B	Ty0(SB),H;k	M,H;R	ak;B(E),H;A	52a,F;j$-16;P	H;j$16
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),H;A	60a,N;A(N)(H*1),T;C	8(T),M;A$0,(H)(M*1);A	56a,F;U	a3;ak:B	M,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);al:P	Tbnd(SB);am:B	I,D;B	T,K;B	Ty1(SB),F;P	Tsig(SB);an:P	Tbnd(SB);ao:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ap:P	Tbnd(SB);aq:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ar:P	Tbnd(SB);as:U	as

TEXT ·Fn10636(SB),$72-20
X
B m+0(FP),D
J l0+8(FP),K
A	80(D),F;A	96(D),E;A	F,H;u	E,F;G	F,$65536;Ah	a2;B	32(D),F;C-32(H),E;A	E,80(D);C	724(K),E;A(E)(F*1),H;C	8(H),M;A(M)(F*1),M;L	M,M;c	a1;C	4(H),M;A(M)(F*1),M;L	M,M;c	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	E,60a;Z	M,M;U	a5;a0:Z	F,F;U	a4;a1:Z	F,F;U	a4;a2:P Hp0(SB);a3:Ak	D,D;U	a3;a4:W$32,80(D);A	F,D
A D,r0+16(FP)
l
a5:C	8(H),N;A(F)(N*1),N;C(N)(M*4),N;A	N,N;A(F)(N*1),N;L	N,N;c	ac;B	·_consts+720(SB),H;Q(F)(H*1),H;G	H,$1;R	a6;B	·_consts+728(SB),T;A(F)(T*1),T;L	T,T;c	a6;A	T,I;A(F)(I*1),I;G	I,$130;c	a6;W$1048,T;INCQ(F)(T*1);a6:A	M,52a;L	H,H;c	a7;C	788(K),H;A(F)(H*1),H;L	H,H;c	a7;A	H,T;A(F)(T*1),T;G	T,$130;c	a7;W$1048,H;INCQ(F)(H*1);a7:A	N,48a;A	N,K;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D
B	m+0(FP),F
B	32(F),E
A	l0+8(FP),K
C	864(K),H;A(H)(E*1),M;W$12,M;d	M,E;J(E),E;B	64(F),M;k	M,E;AC	ar;B	56(F),N;y$4,E;B(E)(N*1),T;B	8(E)(N*1),E;B	Ty2(SB),N;k	T,N;R	aq;A	H,56a;B(E),H;A	D,M;B	F,D;A	48a,F;j$-24;P	H;j$24
B	m+0(FP),H
G	40(H),$0;R	ai;B	32(H),M;L	D,D;c	a9;U	ad;a8:B	H,M;B	F,H;a9:
A	l0+8(FP),K
C	708(K),N;A(N)(M*1),N;G	N,$1;R	ab;A	56a,N;A(M)(N*1),T;W$24,T;d	T,M;J(M),M;B	64(H),T;k	T,M;AC	ap;B	56(H),T;y$4,M;B(M)(T*1),D;B	8(M)(T*1),E;B	Ty3(SB),M;k	D,M;R	ao;B(E),F;B	H,D;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;R	ai;B	32(F),H;L	D,D;R	aa
A	l0+8(FP),K
B	H,M;B	F,H;U	ab;aa:C	108(D),M;d	M,H;J(H),H;B	64(F),M;k	M,H;AC	an;B	56(F),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty4(SB),K;k	N,K;R	am;B(E),H;A	D,K;B	F,D;A$1,F;j$-24;P	H;j$24
B	m+0(FP),D
G	40(D),$0;R	ai;B	32(D),M
A	l0+8(FP),K
B	D,H;ab:A	56a,N;A(M)(N*1),T;W$32,T;d	T,M;J(M),M;B	64(H),T;k	T,M;AC	al;B	56(H),T;y$4,M;B(M)(T*1),D;B	8(M)(T*1),E;B	Ty3(SB),M;k	D,M;R	ak;B(E),F;B	H,D;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;R	ai;B	32(F),H;G	D,$1;R	a8;A	60a,E;A(E)(H*1),M;B	F,D
A	l0+8(FP),K
B	H,F;A	M,H;A	52a,M;ac:r	M;C	4(H),N;A(F)(N*1),N;G	N,M;Ad	a5;U	aj;ad:B	·_consts+720(SB),F;Q(M)(F*1),F;G	F,$1;R	ae;B	·_consts+728(SB),E;A(M)(E*1),E;L	E,E;c	ae;A	E,K;A(K)(M*1),K;G	K,$131;c	ae;W$1056,E;INCQ(M)(E*1);ae:L	F,F;R	af;B	H,D;A$1,F;U	a4;af:
A	l0+8(FP),F
W$788,F;A(F)(M*1),F;L	F,F;R	ag;B	H,D;A$1,F;U	a4;ag:A	F,E;A(E)(M*1),E;G	E,$131;R	ah;B	H,D;A$1,F;U	a4;ah:C	1056(F),E;INCQ(M)(E*1);B	H,D;A$1,F;U	a4;ai:Z	D,D
A D,r0+16(FP)
l
aj:Z	F,F;U	a4;ak:B	M,K;B	Ty1(SB),F;P	Tsig(SB);al:P	Tbnd(SB);am:B	N,D;B	Ty1(SB),F;P	Tsig(SB);an:P	Tbnd(SB);ao:B	M,K;B	Ty1(SB),F;P	Tsig(SB);ap:P	Tbnd(SB);aq:B	T,D;B	N,K;B	Ty1(SB),F;P	Tsig(SB);ar:P	Tbnd(SB);Ak	D,D

TEXT ·Fn10854(SB),$136-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),S;A	S,104a;W$-16,S;A	S,108a;A	S,80(D);A	K,S;A(S)(E*1),S;C	4(K),V;A(V)(E*1),M;C	788(K),V;A(V)(E*1),H;C	136(K),V;A(V)(E*1),N;A	S,V;A(E)(V*1),I;A	I,116a;C	4(S),V;A(E)(V*1),O;A$5,56a;C	700(K),T;A	F,K;A	S,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;A I,32a;A O,36a;A 56a,S;A S,40a;P ·gcasmFwdFn10846(SB);J 48a,D
B	m+0(FP),E
G	40(E),$0;R	ac;L	D,D;c	a0;A$1,D;U	ae;a0:B	32(E),N
A	l1+12(FP),K
A	K,T;A(T)(N*1),T;L	T,T;R	a1;A$1011,D;U	ab;a1:A	116a,I;A	I,O;Q(O)(N*1),O;C	12(K),S;v	R11B,(N)(S*1);G	T,$1;R	a2;A$1016,D;U	ab;a2:G	O,$255;R	a9;C	540(K),H;A$2000,(N)(H*1);B	·_consts+424(SB),O;A(O)(N*1),O;C	531(K),S;A	O,(N)(S*1);B	·_consts+416(SB),O;Q(O)(N*1),O;C	535(K),S;v	R11B,(N)(S*1);C-1(T),O;G	O,$3;AH	a3;Z	D,D;U	a8;a3:C	1(I),V;s(N)(V*1),V;A	V,(N)(H*1);C	3(I),H;Q(N)(H*1),H;G	H,$35;c	a4;C	3(I),H;U	a6;a4:G	O,$8;AH	a5;Z	D,D;U	a8;a5:C	531(K),O;C	8(I),V;Q(V)(N*1),V;v	R13B,(N)(S*1);C	4(I),S;A(N)(S*1),S;A	O,O;A	S,(N)(O*1);C	9(I),H;a6:u	H,I;C(I)(T*1),M;L	M,M;R	a7;Z	D,D;U	a8;a7:B	N,120a;W$18,K;G	M,$512;A$512,N;CMOVLGE	N,M;A	M,112a;B	E,D;A	H,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB)
B	m+0(FP),E
A	l1+12(FP),K
B	120a,N;A	112a,D;a8:C	536(K),F;v$0,(N)(F*1);C(D)(K*1),F;C	18(F),F;A	F,F;v$0,(N)(F*1);Z	D,D;U	ae;a9:G	T,$5;AE	aa;C	1(I),F;s(F)(N*1),F;C	14(K),H;AP	F,(N)(H*1);C	3(I),F;s(F)(N*1),F;W$16,K;AP	F,(N)(K*1);Z	D,D;U	ae;aa:A$1032,D;ab:A	108a,H;A	H,T;A	D,(N)(T*1);B	E,D;Z	K,K;A$2,F;A$9514357,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;Z	K,K;A$2,F;A$9038157,M;A	K,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),E
G	40(E),$0;c	ad;ac:Z	D,D
A D,r0+16(FP)
l
ad:A$1,D;ae:A	104a,F;A	F,80(E)
A D,r0+16(FP)
l

TEXT ·Fn11065(SB),$88-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,56a;C-80(M),H;A	H,80(D);C	28(K),N;A(N)(E*1),K;C-76(M),N;C-68(M),T;A	T,68a;A	T,(E)(N*1);A	H,N;C-48(M),T;A	T,(E)(N*1);A$9286865,F;A	H,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11538(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a9;G	D,$-1;c	ac;B	32(E),F;B	·_consts+736(SB),H;A(F)(H*1),H;L	H,H;c	a4;B	·_consts+744(SB),H;A(F)(H*1),K;L	K,K;c	a1;A	K,H;A(H)(F*1),M;C-1(M),N;A	N,(F)(H*1);G	M,$1;c	a0;C	4(K),H;A(H)(F*1),F;L$-1008,F;R	a1;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),D
G	40(D),$0;R	a9;B	D,E;U	a1;a0:B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),D
G	40(D),$0;R	a9;B	D,E;a1:B	E,D;A$28087512,K;B D,(g);A K,8a;P ·gcasmFwdFn11603(SB)
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),F;B	·_consts+760(SB),E;A(F)(E*1),K;L	K,K;c	a3;A	K,E;A(E)(F*1),H;C-1(H),M;A	M,(F)(E*1);G	H,$1;c	a2;C	4(K),E;A(E)(F*1),E;L$-1008,E;R	a3;B D,(g);A K,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),F;U	a3;a2:B D,(g);A K,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),F;a3:B	·_consts+760(SB),E;A$0,(F)(E*1);B	·_consts+768(SB),E;B$0,(F)(E*1);B	·_consts+736(SB),E;B$0,(F)(E*1);U	a5;a4:B	E,D;a5:B	·_consts+752(SB),E;Q(F)(E*1),E;G	E,$1;c	a8;A	56a,E;C-52(E),K;A(K)(F*1),K;B	·_consts+760(SB),H;A	K,(F)(H*1);C-60(E),K;B(K)(F*1),K;B	·_consts+768(SB),H;B	K,(F)(H*1);C-68(E),K;B(K)(F*1),K;B	·_consts+736(SB),H;B	K,(F)(H*1);G	K,$28090144;R	a6;B D,(g);P ·gcasmFwdFn11446(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	a9;A	D,64a;B	32(F),E;B	E,72a;B	·_consts+736(SB),H;A(E)(H*1),E;A	E,60a;A	D,K;A$156,M;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	60a,E;W$8,E;B	72a,F;A$0,(F)(E*1);B	·_consts+736(SB),E;A	64a,H;A	H,(F)(E*1)
B	m+0(FP),D
A	56a,E;a6:B	·_consts+744(SB),K;A(F)(K*1),K;L	K,K;c	a7;A	K,K;r(F)(K*1);a7:B	·_consts+760(SB),K;A(F)(K*1),K;L	K,K;c	ab;A	K,K;r(F)(K*1);U	ab;a8:A	68a,K;B D,(g);A K,8a;P ·gcasmFwdFn11603(SB)
B	m+0(FP),F
G	40(F),$0;c	aa;a9:
l
aa:B	32(F),D;A	56a,E;B	D,K;B	F,D;B	K,F;ab:
A	l1+12(FP),K
W$8,K;A$3,(F)(K*1);U	ad;ac:B	E,D;A	56a,E;ad:A	E,80(D)
l

TEXT ·Fn11280(SB),$152-36
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
A	80(D),M;A	M,88a;C-96(M),E;A	E,112a;C	4(K),H;d	32(D),H;A	E,80(D);A(H),K;A	K,92a;W$-80,M;A	M,124a;A	N,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11274(SB)
B	m+0(FP),D
G	40(D),$0;R	a6;B	32(D),F;A	88a,E;C-72(E),H;Q(H)(F*1),F;L	F,F;R	a0;Z	F,F;U	a8;a0:
A	l1+12(FP),K
B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	D,104a;C	28(D),K;q$-8,K
B	m+0(FP),D
B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a6;B	32(F),E;C	16(D),H;A	104a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B$94489280513,N;B	N,(E)(H*1);L	M,M;c	a1;A	D,100a;B	E,136a;C	20(D),K;B	F,D
A	l1+12(FP),F
B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	100a,D
B	m+0(FP),F
B	136a,E;A	104a,M;a1:C(D)(M*1),K;C	20(K),K;A	K,K;v$0,(E)(K*1);A	88a,K;C-24(K),H;A$4,(E)(H*1);C-32(K),H;C-40(K),M;C-48(K),N;C-56(K),T;W$-64,K
A	l3+20(FP),I
J	I,I
A	l2+16(FP),O
J	O,O;B	I,(E)(H*1);A$4,(E)(M*1);B	O,(E)(N*1);A$262,(E)(T*1);A	D,(E)(K*1);B	F,D;B D,(g);P ·gcasmFwdFn11437(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	a6;A	D,108a;B	32(F),E;C	16(D),T;A$5,(E)(T*1);C	8(D),T;B$0,(E)(T*1);A	D,T;B	T,128a;B$94489280513,I;B	I,(E)(T*1);C	25(D),T;v$0,(E)(T*1);B	·_consts+776(SB),T;A(T)(E*1),T;C	20(D),I;A	T,(E)(I*1);B	·_consts+784(SB),T;Q(E)(T*1),T;C	24(D),I;v	R9B,(E)(I*1);A	88a,M;C-80(M),T;A(T)(E*1),K;C-16(M),E;A	E,120a;C-64(M),N;A	N,116a;A	E,M;A$3,H;A	D,E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12025(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	a6;A	D,84a;B	32(E),F;A	108a,K;C	4(K),H;Q(H)(F*1),H;AK$6,H;AE	a2;B	128a,H;A(H)(F*1),M;C-1(M),N;A	N,(F)(H*1);G	M,$1;R	a2;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	a6;B	D,E;a2:B	E,D;A	116a,K;B D,(g);A K,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
G	40(D),$0;R	a6;A	124a,K;B D,(g);A K,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
G	40(D),$0;R	a6;B	32(D),E;A	84a,S;G	S,$-1;c	a4;A	88a,F;C-8(F),H;Q(H)(E*1),E;A	E,H;q$254,E;G	E,$2;c	a3;Z	E,E;U	a5;a3:G	H,$3;Aj	DL;Q	DL,E;U	a5;a4:A	92a,S;W$12,S;A(S)(E*1),S;W$4,S;A(S)(E*1),S;A	112a,O;A	O,V;W$20,S;A	S,(E)(V*1)
A	l0+8(FP),K
A	l4+24(FP),F
A$8,M;A$2,H;A$1,N;A$39,T;A$9602236,I;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;A I,32a;A O,36a;P ·gcasmFwdFn11192(SB)
B	m+0(FP),D
G	40(D),$0;R	a6;Z	E,E;a5:A	E,96a;A	120a,K;B D,(g);A K,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),F
G	40(F),$0;c	a7;a6:Z	D,D
A D,r0+32(FP)
l
a7:B	F,D;A	88a,E;A	96a,F;a8:A	E,80(D);A	F,D
A D,r0+32(FP)
l

TEXT ·Fn11816(SB),$72-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;C-32(M),H;A	H,80(D);C	16(K),N;A(N)(E*1),N;L	N,N;R	a0;Z	I,I;U	a4;a0:A	N,T;U	a2;a1:AD	N;a2:C(N)(K*1),I;C	19(I),I;A	I,O;Q(O)(E*1),O;G	O,$92;c	a3;G	N,$1;R	a1;A	T,N;Z	I,I;U	a4;a3:A	T,N;a4:C	20(K),T;L	I,I;c	a5;C	1(I),O;L	I,I;U	a6;a5:A	T,O;a6:c	a7;C(K)(N*1),S;u	I,S;C	19(S),I;U	a8;a7:A	N,I;a8:
B	D,m+0(FP)
A	T,56a;A	N,48a;A	I,52a;A$23688488,S;A$8787396,V;U	aa;a9:W$8,S;aa:C-4(S),Y;A	Y,Y;A(Y)(E*1),Y;G	Y,I;R	ac;G	V,O;R	ab;Z	V,V;U	b2;ab:L	I,I;c	b0;A	O,Y;U	az;ac:A	S,V;A(E)(V*1),V;L	V,V;R	a9;L	N,N;c	ag;G	N,$1;c	af;C(K)(N*1),H;C	18(H),H;A	H,H;s(H)(E*1),H;G	H,$24412;c	ae;G	N,$3;R	aj;G	K,$8511071;R	ad;Z	S,S;U	ax;ad:A	T,H;A$8511091,I;A$3,O;U	av;ae:A$9395851,K;U	ah;af:A	T,H;Q(H)(E*1),H;G	H,$95;R	ag;A$9395851,K;U	ah;ag:A	M,80(D)
l
ah:A	M,60a;C-16(M),H;A	F,(E)(H*1);W$-16,M;A	K,F;A$8192,K;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),E
G	40(E),$0;R	ai;B	E,D;A	60a,M;U	ag;ai:
l
aj:G	N,$4;AH	am;G	N,$2;R	al;G	K,$8574582;c	ak;A$8574602,H;A$2,I;U	as;ak:Z	H,H;U	aq;al:G	N,$3;U	ap;am:C(N)(K*1),H;C	16(H),H;A	H,H;A(H)(E*1),H;G	H,$1952803932;R	an;A$9383548,K;U	ah;an:C(N)(K*1),H;C	17(H),H;A	H,H;s(H)(E*1),H;C(N)(K*1),N;C	19(N),N;A	N,N;Q(N)(E*1),N;Z$26972,H;Z$115,N;AB	N,H;L	H,H;R	ag;ao:A$9383590,K;U	ah;ap:AE	ag;U	an;aq:L	H,H;c	ao;G	N,$3;U	ap;ar:AD	I;r	T;r	H;as:A	T,O;Q(O)(E*1),O;B	·_consts+792(SB),S;W	S,O;Q(O)(E*1),O;A	H,V;Q(V)(E*1),V;W	V,S;Q(S)(E*1),S;G	S,O;R	at;G	I,$1;R	ar;Z	H,H;U	aq;at:u	S,O;A	O,H;U	aq;au:AD	O;r	T;r	I;av:A	T,S;Q(S)(E*1),S;B	·_consts+792(SB),V;W	V,S;Q(S)(E*1),S;A	I,Y;Q(Y)(E*1),Y;W	Y,V;Q(V)(E*1),V;G	V,S;R	aw;G	O,$1;R	au;A	H,T;Z	S,S;U	ax;aw:u	V,S;A	H,T;ax:L	S,S;R	aj;A$9383548,K;U	ah;ay:AD	I;r	O;r	V;A	48a,N;A	56a,T;az:A	O,T;Q(T)(E*1),T;B	·_consts+792(SB),N;W	N,T;Q(T)(E*1),T;A	V,D;Q(D)(E*1),D;W	D,N;Q(N)(E*1),N;G	N,T;R	b1;G	I,$1;R	ay
B	m+0(FP),D
A	48a,N;A	56a,T;A	52a,I;A	Y,O;b0:G	I,I;Au	R13B;Q	R13B,V;u	V,V;U	b2;b1:u	N,T
B	m+0(FP),D
A	48a,N;A	52a,I;A	Y,O;A	T,V;A	56a,T;b2:L	V,V;R	ac;C-28(M),N;A	F,(E)(N*1);A	H,N;A	K,(E)(N*1);A$64,K;A$9026043,F;A	H,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13872(SB)
B	m+0(FP),E
G	40(E),$0;R	ai;P Hp0(SB);b3:Ak	D,D;U	b3

TEXT ·Fn11965(SB),$56-12
X
B m+0(FP),D
J l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,T;u	N,H;G	H,$65536;AQ	a0;P Hp0(SB);U	an;a0:
B	D,m+0(FP)
C-32(T),H;B	32(D),N;A	H,80(D);L	K,K;c	a4
A	K,l0+8(FP)
B	·_consts+168(SB),E;A(N)(E*1),F;L	F,F;c	a3;C	16(F),E;A(E)(N*1),E;G	E,$28091176;R	a2;A	K,F;A(F)(N*1),E;C-1(E),H;A	H,(N)(F*1);G	E,$1;c	a1;C	4(K),F;A(F)(N*1),F;L$-1008,F;R	ai;B D,(g);A K,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;B	F,D;U	ai;a1:B D,(g);A K,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;B	F,D;U	ai;a2:B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11962(SB)
B	m+0(FP),E
G	40(E),$0;R	ab;B	32(E),D;d	·_consts+168(SB),D
A	l0+8(FP),F
A	F,(D);B	E,D;U	ai;a3:Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11962(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),H;B	·_consts+168(SB),M
A	l0+8(FP),K
A	K,(H)(M*1);B	·_consts+800(SB),M;A(H)(M*1),M;L	M,M;R	aa;C	16(K),E;A(E)(H*1),E;B	·_consts+832(SB),M;A(M)(H*1),M;G	M,E;c	ai;B	·_consts+840(SB),M;A(M)(H*1),M;G	M,E;c	ai;B	H,N;A	K,E;U	a5;a4:B	·_consts+800(SB),H;A(N)(H*1),H;L	H,H;R	a9;B	·_consts+168(SB),E;A(N)(E*1),E;L	E,E;c	a8;a5:B	·_consts+824(SB),H;Q(H)(N*1),H;L	H,H;c	a6;C	16(E),H;A(H)(N*1),H;G	H,$28091176;c	a6;G	H,$28091552;R	a7;a6:A	E,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11966(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	ab;B D,(g);P ·gcasmFwdFn13860(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;P Hp0(SB);U	am;a7:B D,(g);P ·gcasmFwdFn13881(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;d	·_consts+168(SB),E;A(E),K;L	K,K;c	ai;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11966(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ab;B	E,D;U	ai;a8:A$16,K;A$8932773,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13872(SB)
B	m+0(FP),E
G	40(E),$0;R	ab;P Hp0(SB);U	al;a9:A	H,M;B	N,H;aa:B	·_consts+808(SB),N;A(N)(H*1),N;L	N,N;c	ad;B	64(D),H;J	N,M;k	H,M;AC	ak;B	56(D),H;y$4,M;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty5(SB),H;k	N,H;R	aj;B(E),F;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;c	ac;ab:
l
ac:B	32(F),D;B	·_consts+800(SB),E;A(D)(E*1),E;L	E,E;R	ae;B	F,D;U	ai;ad:B	D,F;B	H,D;A	M,E;ae:C	12(E),K;A(K)(D*1),K;L	K,K;R	af;B	F,D;U	ai;af:A	K,K;Q(D)(K*1),K;G	K,$1;R	ag;B	F,D;U	ai;ag:A	E,E;A(D)(E*1),K;C	24(K),H;Q(H)(D*1),H;G	H,$149;R	ah;B	F,D;U	ai;ah:B	·_consts+816(SB),H;A	K,(D)(H*1);A$28089832,(D)(E*1);B	F,D;ai:W$32,80(D)
l
aj:B	N,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ak:P	Tbnd(SB);al:Ak	D,D;U	al;am:U	am;an:U	an

TEXT ·Fn12198(SB),$80-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	K,H;B	H,64a;A	F,(E)(H*1);C	4(F),M;A(M)(E*1),N;C(N)(K*1),T;C	8(T),T;A	T,T;Q(T)(E*1),T;C	8(F),I;A	I,60a;A(I)(E*1),O;C(O)(K*1),S;C	8(S),S;A	S,S;Q(S)(E*1),S;C(N)(K*1),V;W	K,O;G	S,T;c	a0;Z	M,M;U	a2;a0:G	T,$4;AH	a1;A$1,M;U	a2;a1:A	M,56a;A	V,K;A	O,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13691(SB);J 16a,D
B	m+0(FP),K
G	40(K),$0;R	ab;B	32(K),E;A	56a,H;A(H)(E*1),N
A	l1+12(FP),F
A	l0+8(FP),K
B	64a,H;A	60a,I;A	D,M
B	m+0(FP),D
a2:A	M,52a;C(N)(K*1),T;C	9(T),T;A	T,T;Q(E)(T*1),T;W	K,N;L	T,T;c	a3;A	N,N;A(N)(E*1),T;A(E)(T*1),O;C-1(O),S;A	S,(E)(T*1);G	O,$1;R	a3;A(N)(E*1),K;B D,(g);A K,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
B	64a,H;A	52a,M;A	60a,I;a3:A(E)(I*1),N;C(K)(N*1),T;C	9(T),T;A	T,T;Q(E)(T*1),T;W	K,N;L	T,T;c	a4;A	N,N;A(N)(E*1),T;A(T)(E*1),I;C-1(I),O;A	O,(E)(T*1);G	I,$1;R	a4;A(N)(E*1),K;B D,(g);A K,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
B	64a,H;A	52a,M;a4:B	·_consts+168(SB),N;A(E)(N*1),N;L	N,N;R	af;C	27(F),H;Q(H)(E*1),H;G	H,$18;c	a8;G	H,$34;R	a7;L	M,M;c	a6;B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	36(F),H;A(E)(H*1),H;G	M,$1;R	a5;A	H,44a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-24;P	F;j$24
B	m+0(FP),D
B	32(D),E
A	l0+8(FP),K
A	44a,H;a5:d	·_consts+856(SB),E;Q(E),E;G	E,$1;R	ad;U	aa;a6:C	56(F),D
A D,r0+16(FP)
l
a7:C	12(F),H;A(H)(E*1),H;C(H)(K*1),K;C	8(K),K;A	K,K;C	28(F),D;L	M,M;A$2,F;A$3,H;AM	H,F;A	F,(E)(K*1)
A D,r0+16(FP)
l
a8:L	M,M;R	ae;B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	36(F),H;A(E)(H*1),H;G	M,$1;R	a9;A	H,48a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-24;P	F;j$24
B	m+0(FP),D
B	32(D),E
A	l0+8(FP),K
A	48a,H;a9:d	·_consts+856(SB),E;Q(E),E;G	E,$1;R	ad;aa:A	H,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12112(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;c	ac;ab:Z	D,D
A D,r0+16(FP)
l
ac:A	D,H;ad:A	H,D
A D,r0+16(FP)
l
ae:C	56(F),D
A D,r0+16(FP)
l
af:A(E)(H*1),D
A D,r0+16(FP)
l

TEXT ·Fn12204(SB),$80-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	K,H;B	H,64a;A	F,(E)(H*1);C	4(F),M;A(M)(E*1),N;C(N)(K*1),T;C	8(T),T;A	T,T;Q(T)(E*1),T;C	8(F),I;A	I,60a;A(I)(E*1),O;C(O)(K*1),S;C	8(S),S;A	S,S;Q(S)(E*1),S;C(N)(K*1),V;W	K,O;G	S,T;c	a0;A$1,M;U	a2;a0:G	T,$4;AH	a1;Z	M,M;U	a2;a1:A	M,56a;A	V,K;A	O,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13691(SB);J 16a,D
B	m+0(FP),K
G	40(K),$0;R	ab;B	32(K),E;A	56a,H;A(H)(E*1),N;Z$1,D
A	l1+12(FP),F
A	l0+8(FP),K
B	64a,H;A	60a,I;A	D,M
B	m+0(FP),D
a2:A	M,52a;C(N)(K*1),T;C	9(T),T;A	T,T;Q(E)(T*1),T;W	K,N;L	T,T;c	a3;A	N,N;A(N)(E*1),T;A(E)(T*1),O;C-1(O),S;A	S,(E)(T*1);G	O,$1;R	a3;A(N)(E*1),K;B D,(g);A K,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
B	64a,H;A	52a,M;A	60a,I;a3:A(E)(I*1),N;C(K)(N*1),T;C	9(T),T;A	T,T;Q(E)(T*1),T;W	K,N;L	T,T;c	a4;A	N,N;A(N)(E*1),T;A(T)(E*1),I;C-1(I),O;A	O,(E)(T*1);G	I,$1;R	a4;A(N)(E*1),K;B D,(g);A K,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
B	64a,H;A	52a,M;a4:B	·_consts+168(SB),N;A(E)(N*1),N;L	N,N;R	af;C	27(F),H;Q(H)(E*1),H;G	H,$18;c	a8;G	H,$34;R	a7;L	M,M;c	a6;B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	36(F),H;A(E)(H*1),H;G	M,$1;R	a5;A	H,44a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-24;P	F;j$24
B	m+0(FP),D
B	32(D),E
A	l0+8(FP),K
A	44a,H;a5:d	·_consts+856(SB),E;Q(E),E;G	E,$1;R	ad;U	aa;a6:C	56(F),D
A D,r0+16(FP)
l
a7:C	12(F),H;A(H)(E*1),H;C(H)(K*1),K;C	8(K),K;A	K,K;C	28(F),D;L	M,M;A$2,F;A$3,H;AM	H,F;A	F,(E)(K*1)
A D,r0+16(FP)
l
a8:L	M,M;R	ae;B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	36(F),H;A(E)(H*1),H;G	M,$1;R	a9;A	H,48a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-24;P	F;j$24
B	m+0(FP),D
B	32(D),E
A	l0+8(FP),K
A	48a,H;a9:d	·_consts+856(SB),E;Q(E),E;G	E,$1;R	ad;aa:A	H,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12112(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;c	ac;ab:Z	D,D
A D,r0+16(FP)
l
ac:A	D,H;ad:A	H,D
A D,r0+16(FP)
l
ae:C	56(F),D
A D,r0+16(FP)
l
af:A(E)(H*1),D
A D,r0+16(FP)
l

TEXT ·Fn12211(SB),$88-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	8(F),N;C	4(F),T;A(T)(E*1),T;C(K)(T*1),I;C	8(I),I;A	I,I;Q(I)(E*1),I;A(N)(E*1),H;C(K)(T*1),M;G	I,$4;c	a6;G	I,$5;c	a4;G	I,$6;R	a7;C	8(H),N;Q(E)(N*1),N;G	N,$6;R	a7
A	F,l1+12(FP)
A	M,M;A(E)(M*1),N;A	H,H;A(E)(H*1),H;G	H,N;c	a3;C	20(N),I;d	E,I;f(I),I;G	I,$57;AI	a0;C	20(H),I;d	E,I;f(I),I;G	I,$58;AQ	a0;A	T,64a;B	M,72a;A	N,K;A	H,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13716(SB);J 16a,D
B	m+0(FP),K
G	40(K),$0;R	ag;B	32(K),E
A	l1+12(FP),F
A	l0+8(FP),K
B	72a,M;A	64a,T;A	D,H
B	m+0(FP),D
U	ah;a0:C	16(N),I;A(I)(E*1),I;C	16(H),O;A(E)(O*1),O;G	O,I;R	a2;L	I,I;c	a1;W$20,N;W$20,H;U	al;a1:Z	H,H;U	aj;a2:Z	H,H;U	ah;a3:A$1,H;U	ah;a4:C	8(H),N;Q(E)(N*1),N;G	N,$5;c	a5;G	N,$4;R	a7;A	M,M;A	H,H;B(E)(H*1),H;n(E)(M*1),X0;AV	X1,X1;AS	H,X1;U	a9;a5:A	M,M;A	H,H;n(E)(M*1),X0;n(E)(H*1),X1;U	a9;a6:C	8(H),N;Q(E)(N*1),N;G	N,$4;c	aa;G	N,$5;c	a8;a7:B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn12209(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ag;U	ae;a8:A	M,M;B(E)(M*1),M;A	H,H;n(E)(H*1),X1;AV	X0,X0;AS	M,X0;a9:AA	X0,X1;R	ac;JPC	ab;U	ac;aa:A	M,M;B(E)(M*1),M;A	H,H;B(E)(H*1),H;k	H,M;R	ac;ab:C	56(F),D
A D,r0+16(FP)
l
ac:B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	36(F),H;A(H)(E*1),F;G	M,$1;R	ad;A	F,68a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-32;P	F;j$32
B	m+0(FP),D
B	32(D),E;A	68a,F
A	l0+8(FP),K
ad:d	·_consts+856(SB),E;Q(E),E;G	E,$1;c	af;A	F,D;ae:
A D,r0+16(FP)
l
af:B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12112(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ag
A D,r0+16(FP)
l
ag:Z	D,D
A D,r0+16(FP)
l
ah:C(K)(T*1),N;C	9(N),N;A	N,N;Q(E)(N*1),N;L	N,N;c	ai;A(E)(M*1),N;A(N)(E*1),T;C-1(T),I;A	I,(E)(N*1);G	T,$1;R	ai;A	H,60a;A(E)(M*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
A	60a,H;ai:L	H,H;R	ab;U	ac;aj:L	H,H;Aj	R8B;Q	R8B,H;U	ah;ak:AD	I;r	N;r	H;al:A	N,O;Q(O)(E*1),O;A	H,S;Q(S)(E*1),S;G	S,O;R	am;G	I,$1;R	ak;Z	H,H;U	aj;am:u	S,O;A	O,H;U	aj

TEXT ·Fn12212(SB),$88-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	8(F),N;C	4(F),T;A(T)(E*1),T;C(K)(T*1),I;C	8(I),I;A	I,I;Q(I)(E*1),I;A(N)(E*1),H;C(K)(T*1),M;G	I,$4;c	a6;G	I,$5;c	a4;G	I,$6;R	a7;C	8(H),N;Q(E)(N*1),N;G	N,$6;R	a7
A	F,l1+12(FP)
A	M,M;A(E)(M*1),N;A	H,H;A(E)(H*1),H;G	H,N;c	a3;C	20(N),I;d	E,I;f(I),I;G	I,$57;AI	a0;C	20(H),I;d	E,I;f(I),I;G	I,$58;AQ	a0;A	T,64a;B	M,72a;A	N,K;A	H,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13716(SB);J 16a,D
B	m+0(FP),K
G	40(K),$0;R	af;B	32(K),E
A	l1+12(FP),F
A	l0+8(FP),K
B	72a,M;A	64a,T;A	D,H
B	m+0(FP),D
U	ah;a0:C	16(N),I;A(I)(E*1),I;C	16(H),O;A(E)(O*1),O;G	O,I;R	a2;L	I,I;c	a1;W$20,N;W$20,H;U	al;a1:Z	H,H;U	aj;a2:Z	H,H;U	ah;a3:A$1,H;U	ah;a4:C	8(H),N;Q(E)(N*1),N;G	N,$5;c	a5;G	N,$4;R	a7;A	M,M;A	H,H;B(E)(H*1),H;n(E)(M*1),X0;AV	X1,X1;AS	H,X1;U	a9;a5:A	M,M;A	H,H;n(E)(M*1),X0;n(E)(H*1),X1;U	a9;a6:C	8(H),N;Q(E)(N*1),N;G	N,$4;c	aa;G	N,$5;c	a8;a7:B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn12209(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	af;U	ad;a8:A	M,M;B(E)(M*1),M;A	H,H;n(E)(H*1),X1;AV	X0,X0;AS	M,X0;a9:AA	X0,X1;R	ag;JPC	ab;U	ag;aa:A	M,M;B(E)(M*1),M;A	H,H;B(E)(H*1),H;k	H,M;R	ag;ab:B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	36(F),H;A(H)(E*1),F;G	M,$1;R	ac;A	F,68a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-32;P	F;j$32
B	m+0(FP),D
B	32(D),E;A	68a,F
A	l0+8(FP),K
ac:d	·_consts+856(SB),E;Q(E),E;G	E,$1;c	ae;A	F,D;ad:
A D,r0+16(FP)
l
ae:B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12112(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	af
A D,r0+16(FP)
l
af:Z	D,D
A D,r0+16(FP)
l
ag:C	56(F),D
A D,r0+16(FP)
l
ah:C(K)(T*1),N;C	9(N),N;A	N,N;Q(E)(N*1),N;L	N,N;c	ai;A(E)(M*1),N;A(N)(E*1),T;C-1(T),I;A	I,(E)(N*1);G	T,$1;R	ai;A	H,60a;A(E)(M*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	af;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
A	60a,H;ai:L	H,H;R	ab;U	ag;aj:L	H,H;Aj	R8B;Q	R8B,H;U	ah;ak:AD	I;r	N;r	H;al:A	N,O;Q(O)(E*1),O;A	H,S;Q(S)(E*1),S;G	S,O;R	am;G	I,$1;R	ak;Z	H,H;U	aj;am:u	S,O;A	O,H;U	aj

TEXT ·Fn12213(SB),$96-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	8(F),N;A(N)(E*1),N;C	4(F),T;A(T)(E*1),T;C(T)(K*1),I;C	8(I),I;A	I,I;Q(I)(E*1),I;C(N)(K*1),H;C(T)(K*1),M;G	I,$4;c	a6;G	I,$5;c	a4;G	I,$6;R	a7;C(N)(K*1),I;C	8(I),I;A	I,I;Q(E)(I*1),I;G	I,$6;R	a7
A	K,l0+8(FP)
A	F,l1+12(FP)
A	N,68a;A	M,M;A(E)(M*1),I;A	H,H;B	H,80a;A(E)(H*1),O;G	O,I;c	a3;C	20(I),S;d	E,S;f(S),S;G	S,$57;AI	a0;C	20(O),S;d	E,S;f(S),S;G	S,$58;AQ	a0;A	T,64a;B	M,72a;A	I,K;A	O,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13716(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ad;B	32(E),F
A	l0+8(FP),K
B	80a,H;B	72a,M;A	68a,N;A	64a,T;B	F,E;A	D,I
B	m+0(FP),D
A	l1+12(FP),F
U	ae;a0:C	16(I),S;A(S)(E*1),S;C	16(O),V;A(E)(V*1),V;G	V,S;R	a2;L	S,S;c	a1;W$20,I;W$20,O;U	aj;a1:Z	I,I;U	ah;a2:Z	I,I;U	ae;a3:A$1,I;U	ae;a4:C(N)(K*1),N;C	8(N),N;A	N,N;Q(E)(N*1),N;G	N,$5;c	a5;G	N,$4;R	a7;A	M,M;A	H,H;B(E)(H*1),H;n(E)(M*1),X0;AV	X1,X1;AS	H,X1;U	a9;a5:A	M,M;A	H,H;n(E)(M*1),X0;n(E)(H*1),X1;U	a9;a6:C(N)(K*1),N;C	8(N),N;A	N,N;Q(E)(N*1),N;G	N,$4;c	aa;G	N,$5;c	a8;a7:B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn12209(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ad
A D,r0+16(FP)
l
a8:A	M,M;B(E)(M*1),M;A	H,H;n(E)(H*1),X1;AV	X0,X0;AS	M,X0;a9:AA	X0,X1;R	ac;JPC	ab;U	ac;aa:A	M,M;B(E)(M*1),M;A	H,H;B(E)(H*1),H;k	H,M;R	ac;ab:C	12(F),H;A(E)(H*1),H;C(H)(K*1),K;C	8(K),K;A	K,K;A$3,(E)(K*1);C	28(F),D
A D,r0+16(FP)
l
ac:C	12(F),H;A(E)(H*1),H;C(H)(K*1),K;C	8(K),K;A	K,K;A$2,(E)(K*1);C	28(F),D
A D,r0+16(FP)
l
ad:Z	D,D
A D,r0+16(FP)
l
ae:A	I,60a;C(T)(K*1),T;C	9(T),T;A	T,T;Q(T)(E*1),T;L	T,T;c	af;A(E)(M*1),T;A(T)(E*1),O;C-1(O),S;A	S,(E)(T*1);G	O,$1;R	af;A(E)(M*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
B	80a,H;A	68a,N;A	60a,I;af:C(N)(K*1),M;C	9(M),M;A	M,M;Q(M)(E*1),M;L	M,M;c	ag;A(E)(H*1),M;A(M)(E*1),N;C-1(N),T;A	T,(E)(M*1);G	N,$1;R	ag;A(E)(H*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	ad;B	32(F),E
A	l1+12(FP),F
A	l0+8(FP),K
A	60a,I;ag:L	I,I;R	ab;U	ac;ah:L	I,I;Aj	R11B;Q	R11B,I;U	ae;ai:AD	S;r	I;r	O;aj:A	I,V;Q(V)(E*1),V;A	O,Y;Q(Y)(E*1),Y;G	Y,V;R	ak;G	S,$1;R	ai;Z	I,I;U	ah;ak:u	Y,V;A	V,I;U	ah

TEXT ·Fn12221(SB),$88-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	8(F),N;A(N)(E*1),N;C	4(F),T;A(T)(E*1),T;C(T)(K*1),I;C	8(I),I;A	I,I;Q(I)(E*1),I;C(N)(K*1),H;C(T)(K*1),M;G	I,$4;c	a6;G	I,$5;c	a4;G	I,$6;R	a7;C(N)(K*1),T;C	8(T),T;A	T,T;Q(E)(T*1),T;G	T,$6;R	a7
A	F,l1+12(FP)
A	M,M;A(E)(M*1),M;A	H,H;A(E)(H*1),T;G	T,M;c	a3;C	20(M),I;d	E,I;f(I),I;G	I,$57;AI	a0;C	20(T),I;d	E,I;f(I),I;G	I,$58;AQ	a0;A	N,64a;B	H,72a;A	M,K;A	T,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13716(SB);J 16a,D
B	m+0(FP),K
G	40(K),$0;R	af;B	32(K),E
A	l1+12(FP),F
A	l0+8(FP),K
B	72a,H;A	64a,N;A	D,M
B	m+0(FP),D
U	ah;a0:C	16(M),I;A(I)(E*1),I;C	16(T),O;A(E)(O*1),O;G	O,I;R	a2;L	I,I;c	a1;W$20,M;W$20,T;U	al;a1:Z	M,M;U	aj;a2:Z	M,M;U	ah;a3:A$1,M;U	ah;a4:C(N)(K*1),N;C	8(N),N;A	N,N;Q(E)(N*1),N;G	N,$5;c	a5;G	N,$4;R	a7;A	M,M;A	H,H;B(E)(H*1),H;n(E)(M*1),X0;AV	X1,X1;AS	H,X1;U	a9;a5:A	M,M;A	H,H;n(E)(M*1),X0;n(E)(H*1),X1;U	a9;a6:C(N)(K*1),N;C	8(N),N;A	N,N;Q(E)(N*1),N;G	N,$4;c	aa;G	N,$5;c	a8;a7:B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn12209(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	af;U	ad;a8:A	M,M;B(E)(M*1),M;A	H,H;n(E)(H*1),X1;AV	X0,X0;AS	M,X0;a9:AA	X0,X1;R	ag;JPC	ab;U	ag;aa:A	M,M;B(E)(M*1),M;A	H,H;B(E)(H*1),H;k	H,M;R	ag;ab:B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	36(F),H;A(H)(E*1),F;G	M,$1;R	ac;A	F,68a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-32;P	F;j$32
B	m+0(FP),D
B	32(D),E;A	68a,F
A	l0+8(FP),K
ac:d	·_consts+856(SB),E;Q(E),E;G	E,$1;c	ae;A	F,D;ad:
A D,r0+16(FP)
l
ae:B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12112(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	af
A D,r0+16(FP)
l
af:Z	D,D
A D,r0+16(FP)
l
ag:C	56(F),D
A D,r0+16(FP)
l
ah:C(N)(K*1),N;C	9(N),N;A	N,N;Q(E)(N*1),N;L	N,N;c	ai;A(E)(H*1),N;A(N)(E*1),T;C-1(T),I;A	I,(E)(N*1);G	T,$1;R	ai;A	M,60a;A(E)(H*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	af;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
A	60a,M;ai:L	M,M;R	ab;U	ag;aj:L	M,M;Aj	R9B;Q	R9B,M;U	ah;ak:AD	I;r	M;r	T;al:A	M,O;Q(O)(E*1),O;A	T,S;Q(S)(E*1),S;G	S,O;R	am;G	I,$1;R	ak;Z	M,M;U	aj;am:u	S,O;A	O,M;U	aj

TEXT ·Fn12228(SB),$88-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	8(F),N;C	4(F),T;A(T)(E*1),T;C(K)(T*1),I;C	8(I),I;A	I,I;Q(I)(E*1),I;A(N)(E*1),H;C(K)(T*1),M;G	I,$4;c	a6;G	I,$5;c	a4;G	I,$6;R	a7;C	8(H),N;Q(E)(N*1),N;G	N,$6;R	a7
A	F,l1+12(FP)
A	M,M;A(E)(M*1),N;A	H,H;A(E)(H*1),H;G	H,N;c	a3;C	20(N),I;d	E,I;f(I),I;G	I,$57;AI	a0;C	20(H),I;d	E,I;f(I),I;G	I,$58;AQ	a0;A	T,64a;B	M,72a;A	N,K;A	H,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13716(SB);J 16a,D
B	m+0(FP),K
G	40(K),$0;R	ag;B	32(K),E
A	l1+12(FP),F
A	l0+8(FP),K
B	72a,M;A	64a,T;A	D,H
B	m+0(FP),D
U	ah;a0:C	16(N),I;A(I)(E*1),I;C	16(H),O;A(E)(O*1),O;G	O,I;R	a2;L	I,I;c	a1;W$20,N;W$20,H;U	al;a1:Z	H,H;U	aj;a2:Z	H,H;U	ah;a3:A$1,H;U	ah;a4:C	8(H),N;Q(E)(N*1),N;G	N,$5;c	a5;G	N,$4;R	a7;A	M,M;A	H,H;B(E)(H*1),H;n(E)(M*1),X0;AV	X1,X1;AS	H,X1;U	a9;a5:A	M,M;A	H,H;n(E)(M*1),X0;n(E)(H*1),X1;U	a9;a6:C	8(H),N;Q(E)(N*1),N;G	N,$4;c	aa;G	N,$5;c	a8;a7:B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn12226(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ag;U	ae;a8:A	M,M;B(E)(M*1),M;A	H,H;n(E)(H*1),X1;AV	X0,X0;AS	M,X0;a9:AA	X0,X1;R	ab;JPS	ab;U	ac;aa:A	M,M;B(E)(M*1),M;A	H,H;B(E)(H*1),H;k	H,M;c	ac;ab:C	56(F),D
A D,r0+16(FP)
l
ac:B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	36(F),H;A(H)(E*1),F;G	M,$1;R	ad;A	F,68a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-32;P	F;j$32
B	m+0(FP),D
B	32(D),E;A	68a,F
A	l0+8(FP),K
ad:d	·_consts+856(SB),E;Q(E),E;G	E,$1;c	af;A	F,D;ae:
A D,r0+16(FP)
l
af:B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12112(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ag
A D,r0+16(FP)
l
ag:Z	D,D
A D,r0+16(FP)
l
ah:C(K)(T*1),N;C	9(N),N;A	N,N;Q(E)(N*1),N;L	N,N;c	ai;A(E)(M*1),N;A(N)(E*1),T;C-1(T),I;A	I,(E)(N*1);G	T,$1;R	ai;A	H,60a;A(E)(M*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
A	60a,H;ai:L	H,H;c	ab;U	ac;aj:L	H,H;Aj	R8B;Q	R8B,H;U	ah;ak:AD	I;r	N;r	H;al:A	N,O;Q(O)(E*1),O;A	H,S;Q(S)(E*1),S;G	S,O;R	am;G	I,$1;R	ak;Z	H,H;U	aj;am:u	S,O;A	O,H;U	aj

TEXT ·Fn12229(SB),$88-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	8(F),N;C	4(F),T;A(T)(E*1),T;C(K)(T*1),I;C	8(I),I;A	I,I;Q(I)(E*1),I;A(N)(E*1),H;C(K)(T*1),M;G	I,$4;c	a6;G	I,$5;c	a4;G	I,$6;R	a7;C	8(H),N;Q(E)(N*1),N;G	N,$6;R	a7
A	F,l1+12(FP)
A	M,M;A(E)(M*1),N;A	H,H;A(E)(H*1),H;G	H,N;c	a3;C	20(N),I;d	E,I;f(I),I;G	I,$57;AI	a0;C	20(H),I;d	E,I;f(I),I;G	I,$58;AQ	a0;A	T,64a;B	M,72a;A	N,K;A	H,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13716(SB);J 16a,D
B	m+0(FP),K
G	40(K),$0;R	af;B	32(K),E
A	l1+12(FP),F
A	l0+8(FP),K
B	72a,M;A	64a,T;A	D,H
B	m+0(FP),D
U	ah;a0:C	16(N),I;A(I)(E*1),I;C	16(H),O;A(E)(O*1),O;G	O,I;R	a2;L	I,I;c	a1;W$20,N;W$20,H;U	al;a1:Z	H,H;U	aj;a2:Z	H,H;U	ah;a3:A$1,H;U	ah;a4:C	8(H),N;Q(E)(N*1),N;G	N,$5;c	a5;G	N,$4;R	a7;A	M,M;A	H,H;B(E)(H*1),H;n(E)(M*1),X0;AV	X1,X1;AS	H,X1;U	a9;a5:A	M,M;A	H,H;n(E)(M*1),X0;n(E)(H*1),X1;U	a9;a6:C	8(H),N;Q(E)(N*1),N;G	N,$4;c	aa;G	N,$5;c	a8;a7:B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn12226(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	af;U	ad;a8:A	M,M;B(E)(M*1),M;A	H,H;n(E)(H*1),X1;AV	X0,X0;AS	M,X0;a9:AA	X0,X1;R	ab;JPS	ab;U	ag;aa:A	M,M;B(E)(M*1),M;A	H,H;B(E)(H*1),H;k	H,M;c	ag;ab:B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	36(F),H;A(H)(E*1),F;G	M,$1;R	ac;A	F,68a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-32;P	F;j$32
B	m+0(FP),D
B	32(D),E;A	68a,F
A	l0+8(FP),K
ac:d	·_consts+856(SB),E;Q(E),E;G	E,$1;c	ae;A	F,D;ad:
A D,r0+16(FP)
l
ae:B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12112(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	af
A D,r0+16(FP)
l
af:Z	D,D
A D,r0+16(FP)
l
ag:C	56(F),D
A D,r0+16(FP)
l
ah:C(K)(T*1),N;C	9(N),N;A	N,N;Q(E)(N*1),N;L	N,N;c	ai;A(E)(M*1),N;A(N)(E*1),T;C-1(T),I;A	I,(E)(N*1);G	T,$1;R	ai;A	H,60a;A(E)(M*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	af;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
A	60a,H;ai:L	H,H;c	ab;U	ag;aj:L	H,H;Aj	R8B;Q	R8B,H;U	ah;ak:AD	I;r	N;r	H;al:A	N,O;Q(O)(E*1),O;A	H,S;Q(S)(E*1),S;G	S,O;R	am;G	I,$1;R	ak;Z	H,H;U	aj;am:u	S,O;A	O,H;U	aj

TEXT ·Fn12230(SB),$96-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	8(F),N;A(N)(E*1),N;C	4(F),T;A(T)(E*1),T;C(T)(K*1),I;C	8(I),I;A	I,I;Q(I)(E*1),I;C(N)(K*1),H;C(T)(K*1),M;G	I,$4;c	a6;G	I,$5;c	a4;G	I,$6;R	a7;C(N)(K*1),I;C	8(I),I;A	I,I;Q(E)(I*1),I;G	I,$6;R	a7
A	K,l0+8(FP)
A	F,l1+12(FP)
A	N,68a;A	M,M;A(E)(M*1),I;A	H,H;B	H,80a;A(E)(H*1),O;G	O,I;c	a3;C	20(I),S;d	E,S;f(S),S;G	S,$57;AI	a0;C	20(O),S;d	E,S;f(S),S;G	S,$58;AQ	a0;A	T,64a;B	M,72a;A	I,K;A	O,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13716(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ad;B	32(E),F
A	l0+8(FP),K
B	80a,H;B	72a,M;A	68a,N;A	64a,T;B	F,E;A	D,I
B	m+0(FP),D
A	l1+12(FP),F
U	ae;a0:C	16(I),S;A(S)(E*1),S;C	16(O),V;A(E)(V*1),V;G	V,S;R	a2;L	S,S;c	a1;W$20,I;W$20,O;U	aj;a1:Z	I,I;U	ah;a2:Z	I,I;U	ae;a3:A$1,I;U	ae;a4:C(N)(K*1),N;C	8(N),N;A	N,N;Q(E)(N*1),N;G	N,$5;c	a5;G	N,$4;R	a7;A	M,M;A	H,H;B(E)(H*1),H;n(E)(M*1),X0;AV	X1,X1;AS	H,X1;U	a9;a5:A	M,M;A	H,H;n(E)(M*1),X0;n(E)(H*1),X1;U	a9;a6:C(N)(K*1),N;C	8(N),N;A	N,N;Q(E)(N*1),N;G	N,$4;c	aa;G	N,$5;c	a8;a7:B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn12226(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ad
A D,r0+16(FP)
l
a8:A	M,M;B(E)(M*1),M;A	H,H;n(E)(H*1),X1;AV	X0,X0;AS	M,X0;a9:AA	X0,X1;R	ab;JPS	ab;U	ac;aa:A	M,M;B(E)(M*1),M;A	H,H;B(E)(H*1),H;k	H,M;c	ac;ab:C	12(F),H;A(E)(H*1),H;C(H)(K*1),K;C	8(K),K;A	K,K;A$3,(E)(K*1);C	28(F),D
A D,r0+16(FP)
l
ac:C	12(F),H;A(E)(H*1),H;C(H)(K*1),K;C	8(K),K;A	K,K;A$2,(E)(K*1);C	28(F),D
A D,r0+16(FP)
l
ad:Z	D,D
A D,r0+16(FP)
l
ae:A	I,60a;C(T)(K*1),T;C	9(T),T;A	T,T;Q(T)(E*1),T;L	T,T;c	af;A(E)(M*1),T;A(T)(E*1),O;C-1(O),S;A	S,(E)(T*1);G	O,$1;R	af;A(E)(M*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
B	80a,H;A	68a,N;A	60a,I;af:C(N)(K*1),M;C	9(M),M;A	M,M;Q(M)(E*1),M;L	M,M;c	ag;A(E)(H*1),M;A(M)(E*1),N;C-1(N),T;A	T,(E)(M*1);G	N,$1;R	ag;A(E)(H*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	ad;B	32(F),E
A	l1+12(FP),F
A	l0+8(FP),K
A	60a,I;ag:L	I,I;c	ab;U	ac;ah:L	I,I;Aj	R11B;Q	R11B,I;U	ae;ai:AD	S;r	I;r	O;aj:A	I,V;Q(V)(E*1),V;A	O,Y;Q(Y)(E*1),Y;G	Y,V;R	ak;G	S,$1;R	ai;Z	I,I;U	ah;ak:u	Y,V;A	V,I;U	ah

TEXT ·Fn12238(SB),$88-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	8(F),N;A(N)(E*1),N;C	4(F),T;A(T)(E*1),T;C(T)(K*1),I;C	8(I),I;A	I,I;Q(I)(E*1),I;C(N)(K*1),H;C(T)(K*1),M;G	I,$4;c	a6;G	I,$5;c	a4;G	I,$6;R	a7;C(N)(K*1),T;C	8(T),T;A	T,T;Q(E)(T*1),T;G	T,$6;R	a7
A	F,l1+12(FP)
A	M,M;A(E)(M*1),M;A	H,H;A(E)(H*1),T;G	T,M;c	a3;C	20(M),I;d	E,I;f(I),I;G	I,$57;AI	a0;C	20(T),I;d	E,I;f(I),I;G	I,$58;AQ	a0;A	N,64a;B	H,72a;A	M,K;A	T,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13716(SB);J 16a,D
B	m+0(FP),K
G	40(K),$0;R	af;B	32(K),E
A	l1+12(FP),F
A	l0+8(FP),K
B	72a,H;A	64a,N;A	D,M
B	m+0(FP),D
U	ah;a0:C	16(M),I;A(I)(E*1),I;C	16(T),O;A(E)(O*1),O;G	O,I;R	a2;L	I,I;c	a1;W$20,M;W$20,T;U	al;a1:Z	M,M;U	aj;a2:Z	M,M;U	ah;a3:A$1,M;U	ah;a4:C(N)(K*1),N;C	8(N),N;A	N,N;Q(E)(N*1),N;G	N,$5;c	a5;G	N,$4;R	a7;A	M,M;A	H,H;B(E)(H*1),H;n(E)(M*1),X0;AV	X1,X1;AS	H,X1;U	a9;a5:A	M,M;A	H,H;n(E)(M*1),X0;n(E)(H*1),X1;U	a9;a6:C(N)(K*1),N;C	8(N),N;A	N,N;Q(E)(N*1),N;G	N,$4;c	aa;G	N,$5;c	a8;a7:B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn12226(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	af;U	ad;a8:A	M,M;B(E)(M*1),M;A	H,H;n(E)(H*1),X1;AV	X0,X0;AS	M,X0;a9:AA	X0,X1;R	ab;JPS	ab;U	ag;aa:A	M,M;B(E)(M*1),M;A	H,H;B(E)(H*1),H;k	H,M;c	ag;ab:B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	36(F),H;A(H)(E*1),F;G	M,$1;R	ac;A	F,68a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-32;P	F;j$32
B	m+0(FP),D
B	32(D),E;A	68a,F
A	l0+8(FP),K
ac:d	·_consts+856(SB),E;Q(E),E;G	E,$1;c	ae;A	F,D;ad:
A D,r0+16(FP)
l
ae:B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12112(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	af
A D,r0+16(FP)
l
af:Z	D,D
A D,r0+16(FP)
l
ag:C	56(F),D
A D,r0+16(FP)
l
ah:C(N)(K*1),N;C	9(N),N;A	N,N;Q(E)(N*1),N;L	N,N;c	ai;A(E)(H*1),N;A(N)(E*1),T;C-1(T),I;A	I,(E)(N*1);G	T,$1;R	ai;A	M,60a;A(E)(H*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	af;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
A	60a,M;ai:L	M,M;c	ab;U	ag;aj:L	M,M;Aj	R9B;Q	R9B,M;U	ah;ak:AD	I;r	M;r	T;al:A	M,O;Q(O)(E*1),O;A	T,S;Q(S)(E*1),S;G	S,O;R	am;G	I,$1;R	ak;Z	M,M;U	aj;am:u	S,O;A	O,M;U	aj

TEXT ·Fn12265(SB),$104-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),N;C-16(N),T;A	T,80(D);A	K,T;A	F,(E)(T*1);C	4(F),I;A(I)(E*1),O;C(O)(K*1),S;C	8(S),S;A	S,S;Q(S)(E*1),S;W	K,O;G	S,$12;R	a0;A	O,S;A(S)(E*1),O;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	N,76a;B	T,88a;A	I,84a;C	8(F),S;C-4(N),V;C	9(O),Y;A(S)(E*1),S;A$0,(E)(V*1);Q(Y)(E*1),Y;L	Y,Y;R	a1;A	O,M;U	a5;a1:C	8(O),Y;Q(Y)(E*1),Y;G	Y,$10;R	a3;A	O,Y;A(Y)(E*1),Y;C	24(Y),H;A(E)(H*1),H;L	H,H;R	a2;C	17(Y),H;Q(H)(E*1),H;C	8(Y),M;L	H,H;c	a5;U	a4;a2:
A	F,l1+12(FP)
A	V,80a;C	12(K),T;A(T)(E*1),T;W$4,T;A(E)(T*1),H;AJ$31,H;W$-4,N;A	O,K;A	S,F;A$1,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12092(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),F
A	l0+8(FP),K
A	76a,N;B	88a,T;A	84a,I;A	80a,V;B	F,E;A	D,M
B	m+0(FP),D
A	l1+12(FP),F
U	a6;a3:A	O,M;a4:A	M,H;A(H)(E*1),H;A	H,(E)(V*1);a5:A	S,H;A(H)(E*1),H;C	4(S),O;A(E)(O*1),O;W$8,S;A(S)(E*1),S;C	8(M),Y;A	S,(E)(Y*1);C	4(M),Y;A	O,(E)(Y*1);A	M,O;A	H,(E)(O*1);L$65280,S;c	a6;A	H,H;r(E)(H*1);a6:A	M,H;A(E)(H*1),H;C	4(M),O;A(O)(E*1),O;W$12,F;A(E)(F*1),F;C(F)(K*1),S;W$8,M;A(E)(M*1),M;C(F)(K*1),Y;C	8(Y),Y;A	Y,Y;A	M,(E)(Y*1);C(K)(F*1),F;C	4(F),F;A	F,F;A	O,(E)(F*1);A	S,F;A	H,(E)(F*1);L$65280,M;c	a7;A	H,F;r(E)(F*1);a7:A(E)(V*1),F;L	F,F;c	a9;A	F,H;A(E)(H*1),M;C-1(M),O;A	O,(E)(H*1);G	M,$1;c	a8;C	4(F),H;A(E)(H*1),H;L$-1008,H;R	a9;A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E
A	l0+8(FP),K
A	76a,N;B	88a,T;A	84a,I;U	a9;a8:A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E
A	l0+8(FP),K
A	76a,N;B	88a,T;A	84a,I;a9:A(E)(I*1),F;C(K)(F*1),H;C	9(H),H;A	H,H;Q(E)(H*1),H;W	K,F;L	H,H;c	ac;A	F,F;A(E)(F*1),H;A(E)(H*1),M;C-1(M),I;A	I,(E)(H*1);G	M,$1;R	ac;A(E)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),F
G	40(F),$0;c	ab;aa:Z	D,D
A D,r0+16(FP)
l
ab:B	32(F),E;B	F,D;A	76a,N;B	88a,T;ac:A(E)(T*1),F;A	N,80(D);C	28(F),D
A D,r0+16(FP)
l

TEXT ·Fn12423(SB),$72-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	4(F),H;A(H)(E*1),H;C	8(H),M;A(M)(E*1),M;G	M,$3;c	a2
B	D,m+0(FP)
A	K,l0+8(FP)
AC	a0;A	K,M;A	F,(E)(M*1);U	a7;a0:B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	8(F),H;A(H)(E*1),H;G	M,$1;R	a1;A	H,40a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-24;P	F;j$24
B	m+0(FP),D
B	32(D),E
A	l0+8(FP),K
A	40a,H;a1:d	·_consts+856(SB),E;Q(E),E;G	E,$1;c	a4;U	a3;a2:C	28(F),D
A D,r0+16(FP)
l
a3:A	H,D
A D,r0+16(FP)
l
a4:A	H,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12112(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a5;A	D,H;U	a3;a5:Z	D,D
A D,r0+16(FP)
l
a6:A	H,N;A(E)(N*1),H;W$8,H;a7:C	8(H),N;Q(N)(E*1),N;G	N,$10;c	a6
A	F,l1+12(FP)
B	M,56a;C-3(N),T;G	T,$2;AI	ab;G	N,$3;c	ag;G	N,$4;R	a8;A	H,H;B(H)(E*1),H;Af	H,H;R	ag;U	ah;a8:G	N,$5;R	ah;A	H,H;n(E)(H*1),X0;AA	X0,X0;R	a9;JPC	aa;a9:B	H,48a;A$18,K;B D,(g);A K,8a;P ·gcasmFwdFn13644(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),E;B	48a,H;n(E)(H*1),X0
A	l1+12(FP),F
A	l0+8(FP),K
B	56a,M;aa:AV	X1,X1;AA	X1,X0;R	ag;JPS	ag;U	ah;ab:G	T,$4;AI	ad;G	N,$6;R	ac;A	H,H;A(E)(H*1),H;C	16(H),N;A(N)(E*1),N;G	N,$1;Ad	ag;L	N,N;c	ah;W$20,H;Q(H)(E*1),H;G	H,$48;R	ag;U	ah;ac:G	N,$7;R	ah;A	H,H;A(E)(H*1),H;W$24,H;A(H)(E*1),H;L	H,H;c	ah;U	ag;ad:G	N,$8;R	af;A	H,N;A(E)(N*1),N;W$20,N;A(N)(E*1),N;W$72,N;A(N)(E*1),N;G	N,$3658;c	ag;A	H,K;B D,(g);A K,8a;P ·gcasmFwdFn13669(SB);J 16a,D
B	m+0(FP),K
G	40(K),$0;R	a5;B	32(K),E;L	D,D;c	ae;B	K,D
A	l1+12(FP),F
A	l0+8(FP),K
B	56a,M;U	ag;ae:B	K,D
A	l1+12(FP),F
A	l0+8(FP),K
B	56a,M;U	ah;af:G	N,$9;R	ah;A	H,H;A(E)(H*1),H;W$8,H;B(H)(E*1),H;Af	H,H;c	ah;ag:C	28(F),H;U	ai;ah:C	8(F),N;A(E)(N*1),H;ai:B	·_consts+168(SB),N;A(N)(E*1),N;L	N,N;R	ak;B	·_consts+848(SB),M;A(E)(M*1),N;C-1(N),T;A	T,(E)(M*1);G	N,$1;R	aj;A	H,44a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-24;P	F;j$24
B	m+0(FP),D
B	32(D),E
A	l0+8(FP),K
A	44a,H;aj:d	·_consts+856(SB),E;Q(E),E;G	E,$1;R	a3;U	a4;ak:A(E)(M*1),D
A D,r0+16(FP)
l

TEXT ·Fn12426(SB),$72-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	4(F),H;A(H)(E*1),H;C	8(H),M;A(M)(E*1),M;G	M,$3;c	a1;AC	a0;A	K,M;A	F,(E)(M*1);U	a7;a0:C	28(F),D
A D,r0+16(FP)
l
a1:B	·_consts+848(SB),H;A(E)(H*1),M;C-1(M),N;A	N,(E)(H*1);C	8(F),H;A(H)(E*1),H;G	M,$1;R	a2;A	H,40a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-24;P	F;j$24
B	m+0(FP),D
B	32(D),E
A	l0+8(FP),K
A	40a,H;a2:d	·_consts+856(SB),E;Q(E),E;G	E,$1;c	a4;a3:A	H,D
A D,r0+16(FP)
l
a4:A	H,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12112(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a5;A	D,H;U	a3;a5:Z	D,D
A D,r0+16(FP)
l
a6:A	H,N;A(E)(N*1),H;W$8,H;a7:C	8(H),N;Q(N)(E*1),N;G	N,$10;c	a6
A	F,l1+12(FP)
B	M,56a;C-3(N),T;G	T,$2;AI	ab;G	N,$3;c	ag;G	N,$4;R	a8;A	H,H;B(H)(E*1),H;Af	H,H;R	ag;U	ah;a8:G	N,$5;R	ah;A	H,H;n(E)(H*1),X0;AA	X0,X0;R	a9;JPC	aa;a9:B	H,48a;A$18,K;B D,(g);A K,8a;P ·gcasmFwdFn13644(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),E;B	48a,H;n(E)(H*1),X0
A	l1+12(FP),F
A	l0+8(FP),K
B	56a,M;aa:AV	X1,X1;AA	X1,X0;R	ag;JPS	ag;U	ah;ab:G	T,$4;AI	ad;G	N,$6;R	ac;A	H,H;A(E)(H*1),H;C	16(H),N;A(N)(E*1),N;G	N,$1;Ad	ag;L	N,N;c	ah;W$20,H;Q(H)(E*1),H;G	H,$48;R	ag;U	ah;ac:G	N,$7;R	ah;A	H,H;A(E)(H*1),H;W$24,H;A(H)(E*1),H;L	H,H;c	ah;U	ag;ad:G	N,$8;R	af;A	H,N;A(E)(N*1),N;W$20,N;A(N)(E*1),N;W$72,N;A(N)(E*1),N;G	N,$3658;c	ag;A	H,K;B D,(g);A K,8a;P ·gcasmFwdFn13669(SB);J 16a,D
B	m+0(FP),K
G	40(K),$0;R	a5;B	32(K),E;L	D,D;c	ae;B	K,D
A	l1+12(FP),F
A	l0+8(FP),K
B	56a,M;U	ag;ae:B	K,D
A	l1+12(FP),F
A	l0+8(FP),K
B	56a,M;U	ah;af:G	N,$9;R	ah;A	H,H;A(E)(H*1),H;W$8,H;B(H)(E*1),H;Af	H,H;c	ah;ag:C	8(F),H;A(E)(H*1),H;U	ai;ah:C	28(F),H;ai:B	·_consts+168(SB),N;A(N)(E*1),N;L	N,N;R	ak;B	·_consts+848(SB),M;A(E)(M*1),N;C-1(N),T;A	T,(E)(M*1);G	N,$1;R	aj;A	H,44a;B	·_consts+848(SB),F;A$65536,(E)(F*1);B	120(D),F;B	128(D),E;B	712(F),F;B	D,K;B	E,D;j$-24;P	F;j$24
B	m+0(FP),D
B	32(D),E
A	l0+8(FP),K
A	44a,H;aj:d	·_consts+856(SB),E;Q(E),E;G	E,$1;R	a3;U	a4;ak:A(E)(M*1),D
A D,r0+16(FP)
l

TEXT ·Fn12521(SB),$80-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),H;A	H,44a;C-16(H),M;A	M,80(D);A	K,N;B	N,64a;A	F,(E)(N*1);C	4(F),T;A(T)(E*1),I;C(K)(I*1),O;C	8(O),O;A	O,O;C	16(F),S;Q(S)(E*1),S;W	K,I;Q(O)(E*1),O;AK$0,S;AH	a3;Q	R11B,M;G	M,$12;R	a0;A	I,M;A(E)(M*1),I;C	8(I),M;Q(E)(M*1),O;a0:A	I,52a;Q	R11B,M;G	M,$10;R	a1;A	I,M;A(M)(E*1),M;r(E)(M*1);U	a2;a1:A	T,60a;B D,(g);P ·gcasmFwdFn11437(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	aa;B	32(F),E;A	D,H;B$111669149698,M;B	M,(E)(H*1);A	52a,H;C	8(H),M;A(M)(E*1),N;C	24(D),T;C	16(D),I;C	8(D),O;A	H,S;B(S)(E*1),V;A$0,(E)(T*1);A	N,(E)(I*1);B	V,(E)(O*1);A$778,(E)(M*1);A	D,(E)(S*1);B	F,D
A	l1+12(FP),F
A	l0+8(FP),K
A	44a,H;B	64a,N;A	60a,T;A	52a,I;a2:A(E)(T*1),M;C(K)(M*1),T;C	9(T),T;A	T,T;Q(E)(T*1),T;W	K,M;L	T,T;c	a6;A	M,M;A(E)(M*1),T;A(E)(T*1),O;C-1(O),S;A	S,(E)(T*1);G	O,$1;R	a6;A(E)(M*1),K;B D,(g);A K,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
A	52a,I;U	a6;a3:Q	R11B,T;G	T,$10;R	a6;A	I,T;A(E)(T*1),T;A	T,I;A(I)(E*1),O;C-1(O),S;A	S,(E)(I*1);G	O,$1;c	a5;C	17(T),M;Q(M)(E*1),M;W$8,T;L	M,M;R	a4;A	T,I;U	a6;a4:A	T,M;A(M)(E*1),M;r(E)(M*1);A	T,I;U	a6;a5:A	M,48a;C	8(T),F;B(E)(F*1),F;C	16(T),N;A(N)(E*1),N;W$-8,H;A	N,(E)(H*1);A	M,H;B	F,(E)(H*1);A	T,K;B D,(g);A K,8a;P ·gcasmFwdFn11458(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E
A	l1+12(FP),F
A	l0+8(FP),K
A	48a,I;a6:A	I,56a;C	12(F),H;A(H)(E*1),H;W	K,H;A	H,H;A(E)(H*1),K;A	I,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13301(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	aa;L	D,D;c	a7;B	32(E),F;U	ac;a7:B	E,D;B D,(g);P ·gcasmFwdFn12079(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),F;A	56a,E;C	9(E),H;Q(H)(F*1),H;L	H,H;R	a8;B	D,E;U	ac;a8:A	E,E;A(E)(F*1),H;A(H)(F*1),M;C-1(M),N;A	N,(F)(H*1);G	M,$1;c	a9;B	D,E;U	ac;a9:A(E)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),F
G	40(F),$0;c	ab;aa:Z	D,D
A D,r0+16(FP)
l
ab:B	32(F),E;B	E,D;B	F,E;B	D,F;ac:B	64a,K;A(F)(K*1),D;A	44a,F;A	F,80(E);W$28,D
A D,r0+16(FP)
l

TEXT ·Fn1261(SB),$120-12
X
B m+0(FP),D
J l0+8(FP),K
B	32(D),F;A	80(D),E;A	E,60a;C-48(E),H;A	H,92a;A	H,80(D);C-8(E),M;A	M,100a;B$0,(F)(M*1);A$9139580,F;Z	N,N;A$10398180,T;U	a1;a0:C	52(F),T;B	E,D;A	H,F;A	M,N;a1:A	F,76a;A	N,88a;A	T,72a;A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	D,84a;A	88a,F;L	F,F;c	a2
B	m+0(FP),E
B	32(E),H;C	16(F),N;A(N)(H*1),N;C(D)(N*1),T;A	60a,K;C-4(K),I;A(I)(H*1),I;G	I,T;Ad	a4;U	a3;a2:
B	m+0(FP),E
A	60a,K;A	D,T;a3:A	T,68a;W$-8,K;B	E,D;A	T,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13743(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),H;A	100a,E;A(E)(H*1),N;C	16(N),I;A(H)(I*1),I;A	84a,D
B	m+0(FP),E
A	60a,K;A	68a,T;A	N,F;A	I,N;a4:A	T,64a;L	D,D;c	a5;B	H,104a;C(F)(N*1),K;C	20(K),K;A	76a,F;A	D,M;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB)
B	m+0(FP),E
A	60a,K;B	104a,H;A	64a,T;a5:A	100a,N;A(H)(N*1),I;C	16(I),O;A	T,(H)(O*1);C	1(T),F;C-4(K),O;A	O,96a;A(H)(O*1),S;G	S,F;Ad	a6;A	F,80a;W$-8,K;B	E,D;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13743(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),H;A	100a,F;A(F)(H*1),I;A	80a,F;B	D,E;A	60a,K;A	100a,N;A	64a,T;A	96a,O;a6:C(T)(I*1),M;C	20(M),M;A	M,M;v$32,(H)(M*1);A(H)(N*1),M;C	16(M),T;A	F,(H)(T*1);A	72a,F;A	F,T;A(H)(T*1),H;L	H,H;R	a0;B	E,D;B D,(g);P ·gcasmFwdFn9005(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	60a,F;C-12(F),H;A$9066992,(E)(H*1);C-16(F),H;A$8467066,(E)(H*1);W$-16,F;A$2,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn9007(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	100a,H;A(H)(E*1),M;L	M,M;c	a9;C	16(M),N;A(E)(N*1),N;C(M)(N*1),M;C	20(M),M;A	M,M;v$0,(E)(M*1);A	60a,F;C-32(F),M;A$8554906,(E)(M*1);A(H)(E*1),H;C-28(F),M;W$20,H;A	H,(E)(M*1);W$-32,F;A$2,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn9007(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),F;A	100a,E;A(E)(F*1),K;L	K,K;c	a8;C	4(K),H;Q(F)(H*1),H;AK$6,H;AE	a7;A	K,H;A(H)(F*1),M;C-1(M),N;A	N,(F)(H*1);G	M,$1;R	a7;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),F;A	100a,E;a7:A$0,(F)(E*1);a8:A	96a,E;A$0,(F)(E*1);U	aa;a9:A	60a,H;W$-44,H;A$8926596,(E)(H*1);A	92a,F;A	F,H;A$8554906,(E)(H*1);A$2,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn9007(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;aa:B D,(g);P ·gcasmFwdFn9008(SB)
B	m+0(FP),D
G	40(D),$0;R	ab
A	l0+8(FP),K
B D,(g);A K,8a;P ·gcasmFwdFn11006(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;A	60a,D;A	D,80(F)
l
ab:
l

TEXT ·Fn1271(SB),$88-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),T;A	96(D),I;A	T,O;u	I,T;G	T,$65536;Ah	a7
B	D,m+0(FP)
B	32(D),T;C-32(O),I;A	I,80(D);C	28(K),I;A(I)(T*1),I;G	I,$2;R	a6
A	F,l1+12(FP)
C	56(K),I;Q(I)(T*1),I;C	48(K),O;G	I,$6;c	a2;G	I,$7;R	a0;A	O,I;A(T)(I*1),I;Z	E,E;U	a4;a0:
A	K,l0+8(FP)
A	O,68a;A	O,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11520(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a9;L	D,D;c	a1;B	32(E),T
A	l1+12(FP),F
A	l0+8(FP),K
A	D,I;B	E,D;U	a3;a1:B	E,D;A$9,K;A$1,F;Z	M,M;A$26,H;A	68a,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	a9;U	aa;a2:A	O,I;A(T)(I*1),I;a3:A	I,E;Z	I,I;a4:B	·_consts+160(SB),O;C	72(K),S;Q(S)(T*1),S;C	64(K),N;A(O)(T*1),O;G	S,$8;R	ab;A	N,S;A(S)(T*1),S;L	O,O;c	ad;C	16(S),V;A(T)(V*1),V;G	V,O;c	ad;C	16(O),Y;Q(T)(Y*1),Y;AK$0,Y;AH	an;C	312(V),Y;A(Y)(T*1),Y;L	Y,Y;c	a5;W$328,V;A(V)(T*1),V;AD	Y;U	aq;a5:Z	Y,Y;U	ao;a6:A$2,K;A	K,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	a9;A$1,K;Z	F,F;A	F,M;A	F,H;A	F,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;c	aa;U	a9;a7:P Hp0(SB);a8:Ak	D,D;U	a8;a9:
l
aa:W$32,80(E)
l
ab:L	O,O;R	ac;A$9,K;A$2,F;Z	M,M;A$18,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	a9;U	aa;ac:C	4(O),E;A(T)(E*1),M;W$20,M;A$3,K;A$2,F;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	a9;U	aa;ad:C-8(S),H;A	H,H;A(H)(T*1),K;L	K,K;c	ai;L	I,I;R	ae;C	44(K),H;A(T)(H*1),H;W$24,H;d	T,H;J(H),H;B	64(D),M;k	M,H;AC	am;B	56(D),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),H;B	Ty4(SB),M;k	N,M;R	al;B(H),M;A	E,F;B	H,E;j$-32;P	M;j$32
B	m+0(FP),H
G	40(H),$0;R	a9;B	32(H),F
A	l1+12(FP),E
W$8,E;L	D,D;A$3,D;A$2,K;AM	K,D;A	D,(F)(E*1);U	ag;ae:A	K,72a;A	I,K;B D,(g);A K,8a;P ·gcasmFwdFn1272(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a9;L	D,D;R	af;B	F,H;U	ag;af:B	32(F),H;A	72a,K;C	44(K),M;A(M)(H*1),M;W$24,M;d	M,H;J(H),H;B	64(F),M;k	M,H;AC	ak;B	56(F),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty4(SB),H;k	N,H;R	aj;A	D,76a;B(E),H;A	D,M;B	F,D;A	M,F;j$-32;P	H;j$32
B	m+0(FP),H
G	40(H),$0;R	a9;B	32(H),F
A	l1+12(FP),E
W$8,E;A	76a,K;C	4(K),M;L	D,D;A$3,N;A$2,T;AM	T,N;A	N,(F)(E*1);Q(M)(F*1),E;AK$6,E;AE	ag;A	K,E;A(E)(F*1),M;C-1(M),N;A	N,(F)(E*1);G	M,$1;c	ah;ag:B	H,E;U	aa;ah:B	H,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	a9;B	F,E;U	aa;ai:Z	K,K;A$9049024,F;A	K,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	a9;U	aa;aj:B	N,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ak:P	Tbnd(SB);al:B	N,D;B	M,K;B	Ty1(SB),F;P	Tsig(SB);am:P	Tbnd(SB);an:W$8,V;A(T)(V*1),V;G	V,O;Aj	R15B;Q	R15B,Y;c	ao;L	V,V;R	an;ao:L	Y,Y;c	ab;U	ad;ap:W$4,V;AD	Y;aq:A	V,K;A(T)(K*1),K;G	K,O;Aj	BL;Q	BL,K;c	ar;L	Y,Y;R	ap;A	K,Y;U	ao;ar:A	K,Y;U	ao

TEXT ·Fn12711(SB),$104-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),H;A	96(D),N;A	H,T;u	N,T;G	T,$65536;AQ	a0;P Hp0(SB);U	ag;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,60a;B	32(D),N;C-16(H),T;A	T,76a;A	T,80(D);A	K,I;B	I,88a;A	F,(N)(I*1);C	8(F),O;A(O)(N*1),O;C(O)(K*1),S;C	8(S),S;A	S,S;Q(S)(N*1),S;C(O)(K*1),V;L	S,S;R	a1
A	F,l1+12(FP)
A	K,F;A	O,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12090(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),N;B	·_consts+864(SB),T;Q(T)(N*1),S
A	l1+12(FP),F
A	l0+8(FP),K
A	60a,H;A	76a,T;B	88a,I;A$28089048,V;a1:C	12(F),O;C-8(H),Y;A	T,F;C	16(K),E;Q	R12B,S;A(O)(N*1),O;A	O,56a;A$0,(N)(Y*1);B$0,(N)(F*1);A(N)(E*1),Y;A	Y,68a;G	S,$6;R	a2;A	V,S;A(N)(S*1),S;Z	F,F;U	a3;a2:A	V,K;B D,(g);A K,8a;P ·gcasmFwdFn13655(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ab;B	32(F),N
A	l0+8(FP),K
A	60a,H;A	76a,T;B	88a,I;A	56a,O;A	68a,Y;A	D,S;A	S,F
B	m+0(FP),D
a3:C	20(Y),V;A(N)(V*1),E;W$36,E;d	E,N;J(N),N;B	64(D),E;C(O)(K*1),M;k	E,N;AC	af;B	56(D),E;y$4,N;B(N)(E*1),H;B	8(N)(E*1),E;B	Ty6(SB),N;k	H,N;R	ae;A	M,80a;A	V,84a;A	F,72a;A	S,64a;B(E),N;A	Y,K;A	S,F;A$5,M;A	T,H;j$-24;P	N;j$24
B	m+0(FP),N
G	40(N),$0;R	ab;B	32(N),T;L	D,D;R	a5;A	84a,I;A(I)(T*1),I;W$20,I;d	I,T;J(T),T;B	64(N),I;k	I,T;AC	ad;B	56(N),I;y$4,T;B(T)(I*1),D;B	8(T)(I*1),E;B	Ty7(SB),K;k	D,K;R	ac;B(E),T;B	N,D;A	68a,K;A	64a,F;A$5,M;A	76a,H;A	80a,N;j$-24;P	T;j$24
B	m+0(FP),T
G	40(T),$0;R	ab;B	32(T),F;A	80a,E;G	D,E;R	a4;C	8(D),E;Q(E)(F*1),H;G	H,$10;R	a9;A	D,H;A(H)(F*1),K;A	K,M;A(M)(F*1),M;G	M,$1;R	a9;C	8(K),M;B(F)(M*1),M;C	16(K),N;A(N)(F*1),N;A	N,(F)(E*1);B	M,(F)(H*1);B	T,D;B D,(g);A K,8a;P ·gcasmFwdFn11458(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),F;B	D,T;U	a9;a4:B	·_consts+168(SB),H;A(H)(F*1),H;L	H,H;c	a8
A	l0+8(FP),E
A	56a,H;C(H)(E*1),E;C	8(E),E;A	E,E;A$15,(F)(E*1);U	a9;a5:C	8(D),F;Q(F)(T*1),F;L	F,F;R	a6
A	l0+8(FP),E
A	56a,H;C(H)(E*1),E;C	8(E),E;A	E,E;A$1,(T)(E*1);B	T,F;B	N,T;U	a9;a6:G	F,$15;R	a7
A	l0+8(FP),E
A	56a,H;C(H)(E*1),E;C	8(E),E;A	E,E;A$15,(T)(E*1);B	T,F;B	N,T;U	a9;a7:A	80a,E;B	T,F;B	N,T;a8:
A	l0+8(FP),H
A	56a,M;C(M)(H*1),H;C	8(H),H;A	H,H;A$12,(F)(H*1);A	E,E;A	D,(F)(E*1);a9:A	72a,K;L	K,K;c	aa;C	4(K),E;Q(F)(E*1),E;AK$6,E;AE	aa;A	K,E;A(F)(E*1),H;C-1(H),M;A	M,(F)(E*1);G	H,$1;R	aa;B	T,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;B	32(F),E;B	F,T;B	E,F;aa:B	88a,E;A(F)(E*1),D;A	60a,F;A	F,80(T);W$28,D
A D,r0+16(FP)
l
ab:Z	D,D
A D,r0+16(FP)
l
ac:B	Ty1(SB),F;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	H,D;B	N,K;B	Ty1(SB),F;P	Tsig(SB);af:P	Tbnd(SB);ag:U	ag

TEXT ·Fn12855(SB),$88-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
B	32(D),T;A	80(D),I;C-32(I),O;A	O,80(D);A	K,S;r(T)(S*1);C	20(K),V;A(V)(T*1),Y;W$20,Y;d	Y,T;J(T),T;B	64(D),Y;k	Y,T;AC	aj;B	56(D),Y;y$4,T;B(T)(Y*1),E;B	8(T)(Y*1),T;B	Ty7(SB),Y;k	E,Y;R	ai
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	I,52a;A	O,60a;B	S,72a;A	V,68a;B(T),O;C-16(I),N;A	N,64a;A	M,H;B	T,E;Z	M,M;j$-16;P	O;j$16
B	m+0(FP),T
G	40(T),$0;R	ad;B	32(T),F;B	·_consts+168(SB),E;A(F)(E*1),E;L	E,E;c	a2;B	72a,E;A(F)(E*1),H;C-1(H),M;A	M,(F)(E*1);G	H,$1;c	a0
A	l0+8(FP),K
C	4(K),E;A(E)(F*1),E;L$-1008,E;R	a1;B	T,D;B D,(g);A K,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),F
G	40(F),$0;R	ad;B	32(F),D;B	F,T;B	D,F;U	a1;a0:B	T,D
A	l0+8(FP),K
B D,(g);A K,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),F
G	40(F),$0;R	ad;B	32(F),D;B	F,T;B	D,F;a1:
A	l3+20(FP),D
W$12,D;A(F)(D*1),D
A	l4+24(FP),E
C(D)(E*1),D;C	8(D),D;A	D,D;A$0,(F)(D*1);U	af;a2:C	8(D),E;A(E)(F*1),E;L$65280,E;R	a3;A	D,E;U	a6;a3:Q	DL,E;G	E,$10;R	a4;A	D,E;A(E)(F*1),E;C	17(E),H;Q(H)(F*1),H;W$8,E;L	H,H;c	a6;U	a5;a4:A	D,E;a5:A	E,H;A(F)(H*1),H;r(F)(H*1);a6:C	8(E),H;A(H)(F*1),H;C	4(E),M;A(M)(F*1),M
A	l3+20(FP),N
C	12(N),I;A(I)(F*1),I
A	l4+24(FP),O
C(O)(I*1),S;A	E,E;A(E)(F*1),E;A	S,S;A	E,(F)(S*1);C(O)(I*1),S;C	4(S),S;A	S,S;A	M,(F)(S*1);C(I)(O*1),I;C	8(I),I;A	I,I;A	H,(F)(I*1);A	52a,I;C-24(I),O;A	H,(F)(O*1);C-28(I),O;A	M,(F)(O*1);A	60a,K;A	K,M;A	E,(F)(M*1);L$65280,H;c	a7;A	E,E;r(F)(E*1);a7:A	D,56a;C	24(N),E;Q(E)(F*1),F;AK$0,F;AE	a8;B	T,D;B D,(g);A K,8a;P ·gcasmFwdFn13702(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;B	32(D),N;U	a9;a8:B	T,D;B D,(g);A K,8a;P ·gcasmFwdFn13704(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;B	32(D),N;a9:A	68a,T;A(N)(T*1),T;W$24,T;d	T,N;J(N),N;B	64(D),T;k	T,N;AC	ah;B	56(D),T;y$4,N;B(N)(T*1),I;B	8(N)(T*1),E;B	Ty6(SB),K;k	I,K;R	ag;B(E),N
A	l0+8(FP),K
A	l1+12(FP),F
A	60a,M
A	l2+16(FP),H
j$-16;P	N;j$16
B	m+0(FP),D
G	40(D),$0;R	ad;B	32(D),F;B	72a,E;A(E)(F*1),H;C-1(H),M;A	M,(F)(E*1);G	H,$1;c	aa
A	l0+8(FP),K
C	4(K),E;A(E)(F*1),F;L$-1008,F;R	ab;B D,(g);A K,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;U	ab;aa:
A	l0+8(FP),K
B D,(g);A K,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;ab:A	60a,K;B D,(g);A K,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;A	56a,K;A	64a,F;G	K,F;c	ac;B	D,T;U	af;ac:B D,(g);A K,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),F
G	40(F),$0;c	ae;ad:
l
ae:B	F,T;af:A	52a,D;A	D,80(T)
l
ag:B	I,D;B	Ty1(SB),F;P	Tsig(SB);ah:P	Tbnd(SB);ai:B	E,D;B	Y,K;B	Ty1(SB),F;P	Tsig(SB);aj:P	Tbnd(SB);Ak	D,D

TEXT ·Fn12863(SB),$120-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),H;A	96(D),N;A	H,T;u	N,T;G	T,$65536;AQ	a0;P Hp0(SB);U	aj;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	H,72a;B	32(D),N;C-16(H),T;A	T,96a;A	T,80(D);A	K,I;B	I,104a;A	F,(N)(I*1);C-8(H),O;A	O,100a;A$0,(N)(O*1);A	T,S;B$0,(N)(S*1);C	4(F),S;A(S)(N*1),S;C	8(F),V;A(V)(N*1),V;C(V)(K*1),Y;C	8(Y),Y;A	Y,Y;Q(Y)(N*1),Y;C(S)(K*1),E;A	E,84a;C(V)(K*1),M;L	Y,Y;R	a1;A	S,68a;A	K,F;A	V,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn12090(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),N
A	l1+12(FP),F
A	84a,E
A	l0+8(FP),K
A	72a,H;A	96a,T;B	104a,I;A	100a,O;A	68a,S;A$28089048,M;a1:C(S)(K*1),S;C	8(S),S;A	S,S;Q(N)(S*1),S;G	S,$8;c	a4;L	S,S;c	a2;G	S,$10;R	a3;A	E,S;A(S)(N*1),S;C	16(S),V;Q(V)(N*1),V;G	V,$8;R	a3;C	8(S),E;U	a4;a2:A	M,88a;B D,(g);A K,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),D
G	40(D),$0;R	ag
A	l1+12(FP),F
A	84a,E
A	l0+8(FP),K
A	88a,M;a3:A	K,H;A	E,K;A	F,E;A	M,F;A	E,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn12307(SB)
B	m+0(FP),E
G	40(E),$0;R	ag;B	32(E),F;U	af;a4:A	E,S;C	8(M),V;Q(N)(V*1),V;A(S)(N*1),S;A	S,80a;G	V,$6;R	a5;A	M,V;A(V)(N*1),V;Z	E,E;U	a6;a5:A	M,K;B D,(g);A K,8a;P ·gcasmFwdFn13649(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ag;B	32(F),N;L	D,D;c	ae
A	l1+12(FP),F
A	l0+8(FP),K
A	72a,H;A	96a,T;B	104a,I;A	100a,O;A	80a,S;A	D,V;A	V,E
B	m+0(FP),D
a6:C	20(S),Y;A(Y)(N*1),Y;W$36,Y;d	Y,N;J(N),N;B	64(D),Y;k	Y,N;AC	ai;B	56(D),Y;y$4,N;B(Y)(N*1),M;B	8(Y)(N*1),N;B	Ty6(SB),Y;k	M,Y;R	ah;A	E,92a;A	V,76a;B(N),I;A	S,K;A	V,F;A$2,M;A	T,H;B	N,E;j$-32;P	I;j$32
B	m+0(FP),N
G	40(N),$0;R	ag;L	D,D;c	a9;B	32(N),E;C	8(D),T;Q(T)(E*1),T;G	T,$15;R	a7
A	l1+12(FP),F
W$12,F;A(F)(E*1),F
A	l0+8(FP),H
C(F)(H*1),F;C	8(F),F;A	F,F;A$1,(E)(F*1);U	aa;a7:A	100a,T;A(T)(E*1),T;L	T,T;R	a8;A	D,K;Z	F,F
A	l1+12(FP),M
A	l0+8(FP),H
B	N,D;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn12421(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),E;B	D,N;U	aa;a8:C	28(T),I;A(I)(E*1),E;L$33554431,E;A$0,F;AM	T,F;A	D,K
A	l1+12(FP),M
A	l0+8(FP),H
B	N,D;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn12421(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),E;B	D,N;U	aa;a9:B	N,D;A	80a,K;A	76a,F;A	96a,M
A	l1+12(FP),H
A	l0+8(FP),N
B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·Fn12855(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),E;B	D,N;aa:A	92a,K;L	K,K;R	ab;B	E,F;B	N,E;U	af;ab:C	4(K),F;Q(E)(F*1),F;AK$6,F;AH	ac;B	E,F;B	N,E;U	af;ac:A	K,F;A(E)(F*1),H;C-1(H),M;A	M,(E)(F*1);G	H,$1;c	ad;B	E,F;B	N,E;U	af;ad:B	N,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	ag;B	32(F),E;B	E,D;B	F,E;B	D,F;U	af;ae:
A	l1+12(FP),K
W$12,K;A(K)(N*1),K
A	l0+8(FP),H
C(K)(H*1),K;C	8(K),K;A	K,K;A$0,(N)(K*1);B	F,E;B	N,F;af:B	104a,K;A(F)(K*1),D;A	72a,F;A	F,80(E);W$28,D
A D,r0+16(FP)
l
ag:Z	D,D
A D,r0+16(FP)
l
ah:B	M,D;B	Y,K;B	Ty1(SB),F;P	Tsig(SB);ai:P	Tbnd(SB);aj:U	aj

TEXT ·Fn13193(SB),$96-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),H;A	H,68a;C-32(H),N;A	N,80(D);C	28(K),T;A(T)(E*1),T;G	T,$1;Ad	a8;B	·_consts+872(SB),I;A(I)(E*1),I;L	I,I;R	a7;C	16(K),I;A(I)(E*1),I;C	72(I),O;A(O)(E*1),O;G	O,$2;R	a6;C	108(I),O;A(O)(E*1),S;L	S,S;R	a6;C	192(I),M;A(M)(E*1),M;B	·_consts+800(SB),S;A(S)(E*1),S;W$32,M;A	S,(E)(M*1);B	·_consts+888(SB),M;A(E)(M*1),M;L	M,M;c	a0;C	188(M),V;A	S,(E)(V*1);a0:
A	F,l1+12(FP)
A	M,72a;B	·_consts+888(SB),S;A	I,(E)(S*1);B	·_consts+896(SB),S;A(S)(E*1),S;A	S,(E)(O*1);A	N,O;B$0,(E)(O*1);C-24(H),S;A	S,84a;B$0,(E)(S*1);C-16(H),V;A	V,80a;B$0,(E)(V*1);C-8(H),Y;A	Y,76a;B$0,(E)(Y*1);W$112,I;A(I)(E*1),I;A	I,(E)(O*1);L	T,T;c	a1;C	56(K),T;A(T)(E*1),T;A	T,(E)(V*1);C	52(K),I;A(I)(E*1),I;C-20(H),O;A	I,(E)(O*1);C	48(K),I;A(I)(E*1),I;A	I,(E)(S*1);L$65280,T;c	a2;A	I,T;r(E)(T*1);U	a2;a1:A$1,(E)(V*1);a2:A	N,K;B D,(g);A K,8a;P ·gcasmFwdFn13187(SB)
B	m+0(FP),D
G	40(D),$0;R	a9;B	32(D),F;A	76a,E;Q(F)(E*1),E;AK$1,E;AE	a5;B	·_consts+888(SB),H;A	72a,M;A	M,(F)(H*1);AK$0,E;AE	a4
A	l1+12(FP),E
L	E,E;c	a3;A	80a,K;A(K)(F*1),K;C	8(E),H;A	K,(F)(H*1);A	84a,K;B(F)(K*1),K;A	E,E;B	K,(F)(E*1);U	ab;a3:A	68a,K;W$-24,K;B D,(g);A K,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),F
G	40(F),$0;R	a9;B	F,D;U	ab;a4:A	84a,E;A(E)(F*1),K;B D,(g);A K,8a;P ·Fn11965(SB)
B	m+0(FP),F
G	40(F),$0;R	a9;B	F,D;U	ab;a5:B	·_consts+888(SB),E;A$0,(F)(E*1);B D,(g);P ·gcasmFwdFn13860(SB)
B	m+0(FP),F
G	40(F),$0;R	a9;P Hp0(SB);U	ac;a6:B	·_consts+880(SB),H;A(E)(H*1),K;A$9073284,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	a9;B	E,D;U	ab;a7:B	·_consts+880(SB),H;A(E)(H*1),K;A$8448998,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	a9;B	E,D;U	ab;a8:Z	K,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	a9;A$1,K;Z	F,F;A	F,M;A	F,H;A	F,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;c	aa;a9:
l
aa:B	E,D;ab:A	68a,F;A	F,80(D)
l
ac:U	ac

TEXT ·Fn13363(SB),$136-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
B	32(D),E;A	80(D),O;A	O,104a;C-16(O),S;A	S,96a;A	S,80(D);C	64(M),V;A	V,116a;A(V)(E*1),Y;C	60(M),T;A	T,112a;A(T)(E*1),I;C	8(K),S;A	S,108a;B(S)(E*1),T;AB	T,I;C(Y)(I*4),I;A	I,I;A(I)(E*1),I;G	I,$-1;c	a0;C(Y)(I*1),S;C	24(S),S;A	S,S;A(S)(E*1),S;W	Y,I;G	K,S;c	ag
A	F,l1+12(FP)
A	N,l4+24(FP)
A	Y,88a;B	T,120a;U	ai;a0:Z	T,T;a1:L	T,T;c	a2;A	T,S;A(E)(S*1),K;G	F,K;A$0,S;AT	H,S;L	S,S;R	af;C	12(K),O;A(E)(O*1),O;C	12(F),S;A(E)(S*1),H;A	N,I;A	M,N;A	F,M;A	O,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;A I,32a;P ·gcasmFwdFn13367(SB)
B	m+0(FP),E
G	40(E),$0;R	ad;B	E,D;A	104a,O;U	af;a2:L	H,H;R	a3;C	4(F),N;Q(E)(N*1),N;AK$6,N;AH	a4;a3:C	16(M),N;AB$16,(E)(N*1);a4:A	F,N;Q(E)(N*1),N;G	N,$1;c	a8;C	84(F),N;A(E)(N*1),N;L	N,N;c	a5;A	N,N;r(E)(N*1);a5:C	8(F),N;A(E)(N*1),N;L	N,N;R	a6;L	H,H;U	a9;a6:C	4(N),T;Q(E)(T*1),T;AK$6,T;AH	a7;L	H,H;U	a9;a7:A	N,N;r(E)(N*1);L	H,H;U	a9;a8:A	F,K;A	M,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13368(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ad;B	32(E),H
A	l3+20(FP),N
L	N,N
A	l0+8(FP),K
A	l2+16(FP),M
A	104a,O;A	108a,S;A	116a,V;A	D,F;B	H,E
B	m+0(FP),D
a9:R	ac;C	68(M),H;A(E)(H*1),N;C	1(N),T;A	T,(E)(H*1);AF$5,N;A(E)(V*1),H;C(N)(H*1),T;C(H)(N*1),I;C	8(I),I;A	I,I;A$13,(E)(I*1);A	T,T;A	F,(E)(T*1);C	4(K),T;Q(E)(T*1),I;AK$6,I;AE	ab;C	56(M),I;q$-17,(E)(I*1);Q(E)(T*1),T;AK$6,T;AE	aa;A	K,T;r(E)(T*1);aa:B(E)(S*1),T;Af	T,T;R	ab;A	N,84a;A	H,100a;C	16(K),H;A(E)(H*1),F;W$20,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13773(SB);B 16a,D
B	m+0(FP),E
B	32(E),H;A	108a,M;B	D,(H)(M*1);B	E,D
A	l0+8(FP),K
A	84a,N;A	104a,O;A	M,S;A	116a,V;B	H,E;A	100a,H
A	l2+16(FP),M
ab:C(H)(N*1),F;C	24(F),F;A	F,F;A	K,(E)(F*1);B(E)(S*1),F;C(H)(N*1),K;C	16(K),K;A	K,K;B	F,(E)(K*1);A	112a,K;A(E)(K*1),K;AB	F,K;A(E)(V*1),F;C(F)(K*4),F;A	F,F;A(E)(F*1),F;C(H)(N*1),H;C	12(H),H;A	H,H;A	F,(E)(H*1);A(E)(V*1),F;C(F)(K*4),F;A	F,F;A	N,(E)(F*1);C	72(M),F;r(E)(F*1);U	af;ac:C	48(M),H;C-8(O),N;A$13,(E)(N*1);A	96a,M;A	M,N;A	F,(E)(N*1);A	K,F;A	H,K;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13285(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;c	ae;ad:
l
ae:B	E,D;A	104a,O;af:A	O,80(D)
l
ag:A	108a,S;A	I,T;U	a1;ah:A	S,I;A	N,S
A	l4+24(FP),N
ai:C	16(I),N;B(E)(N*1),N;k	N,T;R	ak;L	S,S;c	ak;C	16(S),N;A(E)(N*1),N;C	16(K),V;A(E)(V*1),V;G	V,N;c	aj;A	116a,V;U	ak;aj:A	I,92a;C	20(S),E;C	20(K),F;A	E,K;A	N,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn37983(SB);J 24a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	am;B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
A	l2+16(FP),M
B	120a,T;A	92a,I;A	104a,O;A	116a,V;A	88a,Y;B	H,E
A	l3+20(FP),H
ak:C	12(I),S;A(E)(S*1),S;G	S,$-1;c	al;C(S)(Y*1),N;C	24(N),N;A	N,N;A(E)(N*1),N;W	Y,S;G	K,N;R	ah
A	l4+24(FP),N
A	S,I;U	ag;al:
A	l4+24(FP),N
A	108a,S;Z	T,T;U	a1;am:B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
A	l2+16(FP),M
A	l4+24(FP),N
A	104a,O;A	116a,V;B	H,E;A	92a,I
A	l3+20(FP),H
U	ag

TEXT ·Fn13482(SB),$72-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),E;A	E,52a;W$-176,E;A	E,60a;A	E,80(D);A	K,F;A	E,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13761(SB)
B	m+0(FP),D
G	40(D),$0;R	a3;B	32(D),F;B	·_consts+904(SB),E;B(E)(F*1),E;A	52a,H;C-136(H),M;B	E,(F)(M*1);B	·_consts+912(SB),E;B(E)(F*1),E;C-128(H),M;B	E,(F)(M*1);B	·_consts+920(SB),E;B(E)(F*1),E;C-120(H),M;B	E,(F)(M*1);B	·_consts+928(SB),E;B(F)(E*1),E;C-108(H),M;B	E,(F)(M*1);B	·_consts+936(SB),E;B(E)(F*1),E;C-100(H),M;B	E,(F)(M*1);B	·_consts+944(SB),E;A$0,(F)(E*1);B	·_consts+952(SB),E;B$0,(F)(E*1);B	·_consts+928(SB),E;A$4,(F)(E*1);B	·_consts+960(SB),E;B(E)(F*1),E;C-64(H),M;B	E,(F)(M*1);B	·_consts+968(SB),E;B(F)(E*1),E;C-72(H),M;B	E,(F)(M*1);B	·_consts+976(SB),E;A$0,(F)(E*1);B	·_consts+984(SB),E;B$0,(F)(E*1);B	·_consts+968(SB),E;A$8,(F)(E*1);B	·_consts+992(SB),E;A(F)(E*1),E;C-76(H),M;A	E,(F)(M*1);B	·_consts+1000(SB),E;B(F)(E*1),E;C-84(H),M;B	E,(F)(M*1);B	·_consts+1008(SB),E;B(F)(E*1),E;C-92(H),M;B	E,(F)(M*1);B	·_consts+992(SB),E;v$0,(F)(E*1);B	·_consts+1000(SB),E;B$0,(F)(E*1);B	·_consts+1008(SB),E;B$0,(F)(E*1);B	·_consts+1016(SB),E;B(E)(F*1),M;A$0,(F)(E*1);B	·_consts+1024(SB),E;A(E)(F*1),E;C-56(H),N;A	E,(F)(N*1);B	·_consts+1032(SB),E;A(E)(F*1),E;C-112(H),N;A	E,(F)(N*1);B	·_consts+1040(SB),E;A(E)(F*1),E;C-44(H),N;A	E,(F)(N*1);B	·_consts+1048(SB),E;B(E)(F*1),E;C-40(H),N;B	E,(F)(N*1);B	·_consts+1056(SB),E;B(E)(F*1),E;C-32(H),N;B	E,(F)(N*1);B	·_consts+1064(SB),E;B(E)(F*1),E;C-24(H),N;B	E,(F)(N*1);B	·_consts+1072(SB),E;B(E)(F*1),E;C-16(H),N;B	E,(F)(N*1);B	·_consts+1080(SB),E;A(E)(F*1),E;C-8(H),N;A	E,(F)(N*1);C-52(H),E;W$-4,H;ROLQ$32,M;B	M,(F)(E*1);B	·_consts+1088(SB),E;A(E)(F*1),E;A	E,(F)(H*1);A	60a,K;B D,(g);A K,8a;P ·gcasmFwdFn13476(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a3;G	D,$-1;R	a0;B	F,D;A$3,K
A	l0+8(FP),F
B D,(g);B K,8a;A F,16a;P ·gcasmFwdFn13863(SB)
B	m+0(FP),D
G	40(D),$0;R	a3;A$-1,F;U	a2;a0:B	F,D
A	l1+12(FP),K
B D,(g);A K,8a;P ·gcasmFwdFn13347(SB)
B	m+0(FP),D
G	40(D),$0;R	a3;B	32(D),F;d	·_consts+1096(SB),F;A(F),K;L	K,K;R	a1;Z	F,F;U	a2;a1:B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	a3;B	32(D),F;d	·_consts+1096(SB),F;A$0,(F);Z	F,F;a2:A	F,56a;A	60a,K;B D,(g);A K,8a;P ·gcasmFwdFn13768(SB)
B	m+0(FP),D
G	40(D),$0;R	a3;A	52a,K;W$-136,K;B D,(g);A K,8a;P ·gcasmFwdFn13469(SB)
B	m+0(FP),F
G	40(F),$0;c	a4;a3:Z	D,D
A D,r0+16(FP)
l
a4:A	52a,E;A	E,80(F);A	56a,D
A D,r0+16(FP)
l

TEXT ·Fn13780(SB),$120-20
X
B m+0(FP),D
J l0+8(FP),K
B	32(D),E;A	80(D),M;C-16(M),H;A	H,80(D);C	4(K),N;A(N)(E*1),N;AK$6,N;AE	a1
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,80a;A	H,68a;A	N,56a;C	8(K),T;B(E)(T*1),I;Af	I,I;R	a2;C	16(K),I;A(I)(E*1),I;C	20(K),O;G	I,$8;AE	a0;A	T,84a;A$5381,F;U	as;a0:A$5381,F;U	ah;a1:A	M,80(D);A	K,D
A D,r0+16(FP)
l
a2:B	·_consts+1104(SB),T;A(T)(E*1),T;B	·_consts+1112(SB),O;A(O)(E*1),O;AB	I,O;C(T)(O*4),O;A	O,O;A(O)(E*1),O;G	O,$-1;R	a7;a3:A	K,T;A(E)(T*1),O;G	O,$2;AE	a5;B	I,88a;C-1(O),F;A	F,(E)(T*1);C	16(K),F;A(F)(E*1),K;A	K,60a;W$28,K;q$-8,K;B D,(g);A K,8a;P ·gcasmFwdFn11413(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a6;B	32(F),E;C	16(D),H;A	60a,M;A	M,(E)(H*1);A	D,H;A$1,(E)(H*1);L	M,M;c	a4;A	D,76a;B	E,104a;C	20(D),K
A	l0+8(FP),E
W$20,E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	76a,D
B	m+0(FP),F
B	104a,E;A	60a,M;a4:C	8(D),H;B	88a,T;B	T,(E)(H*1);A	56a,N;q$512,N;AB$150,N;C	4(D),H;A	N,(E)(H*1);C(D)(M*1),H;C	20(H),H;A	H,H;v$0,(E)(H*1);A	68a,H;A	80a,M;A	D,K;B	F,D;a5:A	K,72a;A	K,T;A$1,(E)(T*1);C	4(K),T;AB$320,N;A	N,(E)(T*1);C-8(M),N;A$6,(E)(N*1);A	H,N;A	K,(E)(N*1);A	K,F;A	H,M;A$28094528,K;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13285(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a6;B	E,D;A	80a,M;A	72a,K;U	a1;a6:Z	D,D
A D,r0+16(FP)
l
a7:C(O)(T*1),S;C	16(S),S;A	S,S;B(E)(S*1),S;k	S,I;R	ad;C(O)(T*1),S;C	24(S),S;A	S,S;A(S)(E*1),S;C	16(S),V;A(V)(E*1),V;C	16(K),Y;A(E)(Y*1),Y;G	Y,V;R	ad;L	V,V;R	a8;Z	F,F;U	ac;a8:C	20(S),Y;C	20(K),F;U	aa;a9:AD	V;r	Y;r	F;A	68a,H;A	80a,M;aa:A	Y,H;Q(H)(E*1),H;A	F,M;Q(M)(E*1),M;G	M,H;R	ab;G	V,$1;R	a9;A	68a,H;A	80a,M;Z	F,F;U	ac;ab:u	M,H;A	80a,M;A	H,F;A	68a,H;ac:L	F,F;c	ae;ad:C(O)(T*1),O;C	12(O),O;A	O,O;A(O)(E*1),O;G	O,$-1;R	a7;U	a3;ae:A	K,F;A(E)(F*1),H;C-1(H),T;A	T,(E)(F*1);G	H,$1;c	af;A	S,K;U	a1;af:A	S,64a;AK$7,N;AH	ag;B D,(g);A K,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	80a,M;A	64a,K;U	a1;ag:B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	a6;B	F,D;A	80a,M;A	64a,K;U	a1;ah:C-1(I),S;G	S,$2;AI	ai;G	I,$1;c	ap;G	I,$2;c	ao;G	I,$3;c	an;U	aq;ai:G	S,$4;AI	aj;G	I,$4;c	am;G	I,$5;c	al;U	aq;aj:G	I,$6;c	ak;G	I,$7;R	aq;A	O,I;d	E,I;f(I),I;B	F,S;y$2,F;z(S)(F*8),S;r	O;z(S)(I*1),F;ak:A	O,I;d	E,I;f(I),I;B	F,S;y$2,F;z(S)(F*8),S;r	O;z(S)(I*1),F;al:A	O,I;d	E,I;f(I),I;B	F,S;y$2,F;z(S)(F*8),S;r	O;z(S)(I*1),F;am:A	O,I;d	E,I;f(I),I;B	F,S;y$2,F;z(S)(F*8),S;r	O;z(S)(I*1),F;an:A	O,I;d	E,I;f(I),I;B	F,S;y$2,F;z(S)(F*8),S;r	O;z(S)(I*1),F;ao:A	O,I;d	E,I;f(I),I;B	F,S;y$2,F;z(S)(F*8),S;r	O;z(S)(I*1),F;ap:A	O,I;d	E,I;f(I),I;B	F,O;y$2,F;z(O)(F*8),O;z(O)(I*1),F;aq:BTSQ$63,F;B	F,(E)(T*1);B	F,I;U	a2;ar:
A	l0+8(FP),K
A	80a,M;A	N,O;B	H,F;A	T,I;A	68a,H;A	56a,N;A	84a,T;as:B	F,96a;C	7(O),S;A	S,S;d	E,S;f(S),S;C	6(O),V;A	V,V;d	E,V;f(V),V;C	5(O),Y;A	Y,Y;d	E,Y;f(Y),Y;C	4(O),D;A	D,D;d	E,D;f(D),D;C	3(O),H;A	H,H;d	E,H;f(H),H;C	2(O),M;A	M,M;d	E,M;f(M),M;C	1(O),N;A	N,N;d	E,N;f(N),N;A	O,K;d	E,K;f(K),K;y$2,F;B	96a,T;z(T)(F*8),T;d	K,T;B	T,F;y$2,T;z(F)(T*8),T;d	T,N;B	N,T;y$2,N;z(T)(N*8),N;d	M,N;B	N,T;y$2,N;z(T)(N*8),N;d	N,H;B	H,N;y$2,H;z(N)(H*8),H;d	D,H;B	H,N;y$2,H;z(N)(H*8),H;d	Y,H;B	H,N;y$2,H;z(N)(H*8),H;d	V,H;B	H,N;y$2,H;z(N)(H*8),H;d	S,H;C	8(O),N;C-8(I),T;G	T,$7;Ad	ar
B	m+0(FP),D
A	l0+8(FP),K
A	80a,M;A	T,I;B	H,F;A	N,O;A	68a,H;A	56a,N;A	84a,T;U	ah

TEXT ·Fn14032(SB),$120-44
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
J l5+28(FP),T
J l6+32(FP),I
B	32(D),E;A	80(D),O;A	O,80a;C-560(O),S;A	S,80(D);C-548(O),S;A	S,108a;A$0,(E)(S*1);G	H,$2147483647;AE	a1;A$2147483647,H;U	a1;a0:B	32(K),E;B	K,D
A	l1+12(FP),F
A	l0+8(FP),K
A	l2+16(FP),M
A	l4+24(FP),N
A	80a,O;A	84a,H;a1:A	H,84a;C	1(K),S;Q(S)(E*1),E;B	120(D),S;B	128(D),V;B	608(S),S;A	N,Y;AF$7,Y;q$256,Y;C(N)(N*1),K;q$2,K;A	N,T;AJ$4,T;q$1,T;A	N,I;q$-20,I;AB	T,I;AB	I,K;AB	K,Y;AF$6,E;q$64,E;AB	Y,E;C-544(O),T;A	T,104a;W$-548,O;B	D,K;A	E,N;A$511,I;B	V,D;j$-32;P	S;j$32
B	m+0(FP),K
B	32(K),E;G	D,$-27;R	ad;A	80a,N;C-16(N),O;B$0,(E)(O*1);C-24(N),S;B$0,(E)(S*1)
A	l1+12(FP),V
L	V,V;AQ	a2;A	V,D;U	a7;a2:B	·_consts+1120(SB),Y;A(Y)(E*1),Y;G	Y,V;AI	a3;A	V,D;U	a7;a3:B	·_consts+1128(SB),Y;A(Y)(E*1),Y;L	Y,Y;R	a4;A	V,D;U	a7;a4:C(V)(V*4),D;C(Y)(D*4),F;A	F,F;A(F)(E*1),F;L	F,F;AQ	a6;C(Y)(D*4),Y;C	8(Y),Y;A	Y,Y;Q(Y)(E*1),Y;G	Y,$1;c	a5;A	V,F;U	a6;a5:B	·_consts+176(SB),Y;A$8,(E)(Y*1);A$-1,F;a6:A	V,D;A	F,V;a7:L	V,V;Ah	ac;B	·_consts+1136(SB),Y;A(Y)(E*1),Y;G	Y,V;AO	ab;B	·_consts+1144(SB),Y;C(V)(V*2),F;AF$2,F;W(E)(Y*1),F;A	F,Y;Q(Y)(E*1),Y;G	Y,$1;R	ab;C	2(F),Y;Q(Y)(E*1),Y;G	Y,$1;c	ab;A	O,100a;A	S,96a;C-4(N),O;A$0,(E)(O*1);B	120(K),E;B	128(K),D;B	560(E),E;C-24(N),O;C-4(N),I;A	V,F;A$1,M;A$20,H;A	O,N;A$16,T;j$-32;P	E;j$32
B	m+0(FP),E
B	32(E),O;L	D,D;R	a9;A	96a,F;B(O)(F*1),F;A	100a,K;An(O)(K*1),F;Af	F,F;R	a8;B	E,D;B D,(g);P ·gcasmFwdFn14117(SB);J 8a,D
B	m+0(FP),K
G	40(K),$0;R	ai;L	D,D;R	a0;U	ac;a8:B	E,K;U	ac;a9:G	D,$27;R	aa;A	D,88a;B	E,D;B D,(g);P ·gcasmFwdFn14117(SB);J 8a,D
B	m+0(FP),D
G	40(D),$0;R	ai;B	32(D),O;A	88a,D
B	m+0(FP),E
aa:d	·_consts+176(SB),O;A	D,(O);B	E,K;U	ac;ab:B	·_consts+176(SB),F;A$57,(E)(F*1);ac:B	K,D;B D,(g);P ·gcasmFwdFn14117(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	ai;B	32(F),E;A$27,D;U	af;ad:
A	l6+32(FP),N
L	N,N;c	ae
A	l5+28(FP),H
L	H,H;c	ae;L	D,D;AQ	ag;ae:L	D,D;AQ	ak;At	D;B	K,F;af:d	·_consts+176(SB),E;A	D,(E);B	F,K;A$-1,D;U	ak;ag:A	108a,T;A(T)(E*1),F;L	F,F;R	ah;A	N,F;A$0,(E)(F*1);U	ak;ah:A	D,92a
A	l0+8(FP),T
W$4,T;A(T)(E*1),M;B	K,D;A	104a,K;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn14027(SB)
B	m+0(FP),E
G	40(E),$0;c	aj;ai:Z	D,D
A D,r0+40(FP)
l
aj:B	E,K;A	92a,D;ak:A	80a,F;A	F,80(K)
A D,r0+40(FP)
l

TEXT ·Fn14420(SB),$80-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),E;C	84(K),H;A	H,68a;A(E)(H*1),N;L	N,N;R	a0;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn14412(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a3;L	D,D;c	a2;B	32(E),H;B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
A	l2+16(FP),M
B	H,E;A	68a,H;a0:C	76(K),N;A(N)(E*1),T;A	T,I;Q(E)(I*1),I;C-58(I),O;Q	R11B,O;G	O,$246;AE	a1;A	N,64a;A$9,O;Z	S,S;U	a5;a1:C	28(K),H;A$8874847,(E)(H*1);A	K,H;A$3,(E)(H*1);C	4(K),H;A$8679483,(E)(H*1);A	F,H;B(E)(H*1),H;C	32(K),M;B	H,(E)(M*1);W$8,F;A(E)(F*1),F;C	40(K),H;A	F,(E)(H*1);C	112(K),F;B(E)(F*1),F;C	16(K),H;B	F,(E)(H*1);C	120(K),F;A(E)(F*1),F;W$24,K;A	F,(E)(K*1);Z	D,D
A D,r0+24(FP)
l
a2:Z	D,D
A D,r0+24(FP)
l
a3:Z	D,D
A D,r0+24(FP)
l
a4:AD	O;A	I,S;A	V,I;a5:C	112(K),V;r(E)(V*1);C	120(K),V;A	V,60a;r(E)(V*1);A(E)(H*1),Y;C-1(Y),V;A	V,(E)(H*1);A	T,V;d	E,V;f(V),V;L	V,V;Ah	a6;A$1,V;U	aa;a6:A	V,56a;q$224,V;G	V,$192;R	a7;A$2,V;U	aa;a7:A	56a,V;q$240,V;G	V,$224;R	a8;A$3,V;U	aa;a8:A	56a,V;q$248,V;G	V,$240;R	a9;A$4,V;U	aa;a9:Z	V,V;aa:W	V,T;A	T,(E)(N*1);G	Y,$1;R	ab;A	O,44a;A	I,48a;A	S,52a;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn14412(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a3;L	D,D;c	ad;B	32(E),H;A	64a,M;A(M)(H*1),T;B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
A	l2+16(FP),M
A	64a,N;A	48a,I;A	44a,O;A	52a,S;B	H,E;A	68a,H;ab:W	S,S;C(S)(S*4),S;A	T,V;Q(E)(V*1),V;C-48(V),Y;Q	R15B,Y;C(S)(I*1),I;C-48(I),I;G	Y,$10;AH	ac;G	O,$1;R	a4;C	112(K),H;C	28(K),M;A$8874847,(E)(M*1);A	K,M;A$3,(E)(M*1);C	4(K),M;A$8679447,(E)(M*1);A	F,M;B(E)(M*1),M;C	32(K),N;B	M,(E)(N*1);W$8,F;A(E)(F*1),F;C	40(K),M;A	F,(E)(M*1);A	H,F;B(E)(F*1),F;C	16(K),H;B	F,(E)(H*1);A	60a,F;A(E)(F*1),F;W$24,K;A	F,(E)(K*1);Z	D,D
A D,r0+24(FP)
l
ac:A	M,F;A	I,(E)(F*1);A$1,D
A D,r0+24(FP)
l
ad:Z	D,D
A D,r0+24(FP)
l

TEXT ·Fn14523(SB),$280-20
X
B m+0(FP),D
J l0+8(FP),K
B	32(D),F;A	80(D),E;C-32(E),H;A	H,80(D);A	K,M;Q(M)(F*1),M;L	M,M;R	a0;A	M,T;U	a7;a0:C	1(K),N;A	M,T;Z	I,I;U	a2;a1:r	N;A	M,I;A	O,M;a2:G	I,$1;R	a3;Q	DIB,M;G	M,$47;A$1,M;A$2,I;AT	I,M;U	a5;a3:G	I,$2;R	a4;Q	DIB,I;G	I,$47;A$3,M;A$1,I;AT	I,M;A$2,I;U	a5;a4:Q	DIB,I;G	I,$58;Aj	R10B;Q	R10B,M;A$2,I;a5:G	M,$3;c	a6;A	N,O;Q(O)(F*1),O;Q	R11B,S;L	S,S;R	a1;a6:L	M,M;c	a7;G	M,$3;R	ab;a7:
B	D,m+0(FP)
A	E,116a;A	H,216a;L	K,K;R	a8;Z	M,M;U	aa;a8:L	T,T;R	a9;Z	M,M;U	aa;a9:
A	K,l0+8(FP)
r	K;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;C	1(D),H;B	F,D
A	l0+8(FP),K
B	E,F;A	H,M;A	116a,E;A	216a,H;aa:A	H,N;B	N,264a;v$0,(F)(N*1);z(F)(N*1),T;U	ad;ab:Z	F,F;ac:A	E,80(D);A	F,D
A D,r0+16(FP)
l
ad:C(M)(K*1),I;C-1(I),I;A	I,I;Q(I)(F*1),I;C(M)(K*1),O;G	I,$46;c	ae;G	I,$47;c	af;G	I,$92;c	af;AD	M;G	M,$1;AI	ad;U	af;ae:G	E,$32;c	af;G	O,$1;c	af;A	H,K;A$46,M;A$19,I;U	cz;af:f(T),K;A	K,260a;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,156a
B	m+0(FP),D
B	32(D),F;d	·_consts+1152(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	156a,H;G	D,H;R	ag;A	260a,D;A$8836561,K;A	216a,H;U	cw;ag:A	216a,D;A$8836561,K;ah:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;ai:L	H,H;c	ak;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,148a
B	m+0(FP),D
B	32(D),F;d	·_consts+1160(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	148a,H;G	D,H;R	aj;A	260a,D;A$8866644,K;A	216a,H;U	ct;aj:A	216a,D;A$8866644,K;U	al;ak:B	F,D;A	116a,E;A$1,F;U	ac;al:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;am:L	H,H;c	ao;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,140a
B	m+0(FP),D
B	32(D),F;d	·_consts+1168(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	140a,H;G	D,H;R	an;A	260a,D;A$8866542,K;A	216a,H;U	cq;an:A	216a,D;A$8866542,K;U	ap;ao:B	F,D;A	116a,E;A$1,F;U	ac;ap:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;aq:L	H,H;c	as;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,164a
B	m+0(FP),D
B	32(D),F;d	·_consts+1176(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	164a,H;G	D,H;R	ar;A	260a,D;A$8517631,K;A	216a,H;U	cn;ar:A	216a,D;A$8517631,K;U	at;as:B	F,D;A	116a,E;A$1,F;U	ac;at:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;au:L	H,H;c	aw;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,76a
B	m+0(FP),D
B	32(D),F;d	·_consts+1184(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	76a,H;G	D,H;R	av;A	260a,D;A$9113958,K;A	216a,H;U	ck;av:A	216a,D;A$9113958,K;U	ax;aw:B	F,D;A	116a,E;A$1,F;U	ac;ax:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;ay:L	H,H;c	b0;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,68a
B	m+0(FP),D
B	32(D),F;d	·_consts+1192(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	68a,H;G	D,H;R	az;A	260a,D;A$8867184,K;A	216a,H;U	ch;az:A	216a,D;A$8867184,K;U	b1;b0:B	F,D;A	116a,E;A$1,F;U	ac;b1:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;b2:L	H,H;c	b4;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,60a
B	m+0(FP),D
B	32(D),F;d	·_consts+1200(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	60a,H;G	D,H;R	b3;A	260a,D;A$9138835,K;A	216a,H;U	ce;b3:A	216a,D;A$9138835,K;U	b5;b4:B	F,D;A	116a,E;A$1,F;U	ac;b5:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;b6:L	H,H;c	b8;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,52a
B	m+0(FP),D
B	32(D),F;d	·_consts+1208(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	52a,H;G	D,H;R	b7;A	260a,D;A$9153638,K;A	216a,H;U	cb;b7:A	216a,D;A$9153638,K;U	b9;b8:B	F,D;A	116a,E;A$1,F;U	ac;b9:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;ba:L	H,H;c	bc;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,100a
B	m+0(FP),D
B	32(D),F;d	·_consts+1216(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	100a,H;G	D,H;R	bb;A	260a,D;A$8431104,K;A	216a,H;U	c8;bb:A	216a,D;A$8431104,K;U	bd;bc:B	F,D;A	116a,E;A$1,F;U	ac;bd:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;be:L	H,H;c	bg;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,92a
B	m+0(FP),D
B	32(D),F;d	·_consts+1224(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	92a,H;G	D,H;R	bf;A	260a,D;A$8837055,K;A	216a,H;U	c5;bf:A	216a,D;A$8837055,K;U	bh;bg:B	F,D;A	116a,E;A$1,F;U	ac;bh:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;bi:L	H,H;c	bk;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,84a
B	m+0(FP),D
B	32(D),F;d	·_consts+1232(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	84a,H;G	D,H;R	bj;A	260a,D;A$8861516,K;A	216a,H;U	c2;bj:A	216a,D;A$8861516,K;U	bl;bk:B	F,D;A	116a,E;A$1,F;U	ac;bl:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;bm:L	H,H;c	bo;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,112a
B	m+0(FP),D
B	32(D),F;d	·_consts+1240(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	112a,H;G	D,H;R	bn;A	260a,D;A$8867004,K;A	216a,H;U	bz;bn:A	216a,D;A$8867004,K;U	bp;bo:B	F,D;A	116a,E;A$1,F;U	ac;bp:A	D,H;d	E,H;f(H),H;A	K,M;d	E,M;f(M),M;G	M,H;A$-1,H;A$1,M;AN	M,H;bq:L	H,H;c	bs;B	264a,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,48a
B	m+0(FP),D
B	32(D),F;d	·_consts+1248(SB),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	48a,H;G	D,H;R	br;A	260a,D;A$8691154,K;A	216a,H;U	bw;br:A	216a,D;A$8691154,K;U	bt;bs:B	F,D;A	116a,E;A$1,F;U	ac;bt:A	D,H;d	E,H;f(H),H;A	K,K;d	K,E;f(E),E;G	E,H;A$-1,E;A$1,K;AN	K,E;bu:L	E,E;Aj	BL;Q	BL,K;B	F,D;A	116a,E;A	K,F;U	ac;bv:A	260a,D;A	120a,K;A	124a,H;bw:Q	AL,M;L	M,M;c	bx;A	K,120a;r	H;A	H,124a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,44a;A	120a,F;r	F;A	F,120a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	44a,H;G	D,H;c	bv;A	124a,D;A	120a,K;U	bt;bx:Z	E,E;U	bu;by:A	260a,D;A	128a,K;A	132a,H;bz:Q	AL,M;L	M,M;c	c0;A	K,128a;r	H;A	H,132a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,108a;A	128a,F;r	F;A	F,128a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	108a,H;G	D,H;c	by;A	132a,D;A	128a,K;U	bp;c0:Z	H,H;U	bq;c1:A	260a,D;A	208a,K;A	212a,H;c2:Q	AL,M;L	M,M;c	c3;A	K,208a;r	H;A	H,212a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,80a;A	208a,F;r	F;A	F,208a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	80a,H;G	D,H;c	c1;A	212a,D;A	208a,K;U	bl;c3:Z	H,H;U	bm;c4:A	260a,D;A	192a,K;A	196a,H;c5:Q	AL,M;L	M,M;c	c6;A	K,192a;r	H;A	H,196a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,88a;A	192a,F;r	F;A	F,192a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	88a,H;G	D,H;c	c4;A	196a,D;A	192a,K;U	bh;c6:Z	H,H;U	bi;c7:A	260a,D;A	200a,K;A	204a,H;c8:Q	AL,M;L	M,M;c	c9;A	K,200a;r	H;A	H,204a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,96a;A	200a,F;r	F;A	F,200a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	96a,H;G	D,H;c	c7;A	204a,D;A	200a,K;U	bd;c9:Z	H,H;U	be;ca:A	260a,D;A	168a,K;A	172a,H;cb:Q	AL,M;L	M,M;c	cc;A	K,168a;r	H;A	H,172a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,104a;A	168a,F;r	F;A	F,168a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	104a,H;G	D,H;c	ca;A	172a,D;A	168a,K;U	b9;cc:Z	H,H;U	ba;cd:A	260a,D;A	176a,K;A	180a,H;ce:Q	AL,M;L	M,M;c	cf;A	K,176a;r	H;A	H,180a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,56a;A	176a,F;r	F;A	F,176a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	56a,H;G	D,H;c	cd;A	180a,D;A	176a,K;U	b5;cf:Z	H,H;U	b6;cg:A	260a,D;A	184a,K;A	188a,H;ch:Q	AL,M;L	M,M;c	ci;A	K,184a;r	H;A	H,188a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,64a;A	184a,F;r	F;A	F,184a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	64a,H;G	D,H;c	cg;A	188a,D;A	184a,K;U	b1;ci:Z	H,H;U	b2;cj:A	260a,D;A	252a,K;A	256a,H;ck:Q	AL,M;L	M,M;c	cl;A	K,252a;r	H;A	H,256a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,72a;A	252a,F;r	F;A	F,252a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	72a,H;G	D,H;c	cj;A	256a,D;A	252a,K;U	ax;cl:Z	H,H;U	ay;cm:A	260a,D;A	236a,K;A	240a,H;cn:Q	AL,M;L	M,M;c	co;A	K,236a;r	H;A	H,240a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,160a;A	236a,F;r	F;A	F,236a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	160a,H;G	D,H;c	cm;A	240a,D;A	236a,K;U	at;co:Z	H,H;U	au;cp:A	260a,D;A	244a,K;A	248a,H;cq:Q	AL,M;L	M,M;c	cr;A	K,244a;r	H;A	H,248a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,136a;A	244a,F;r	F;A	F,244a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	136a,H;G	D,H;c	cp;A	248a,D;A	244a,K;U	ap;cr:Z	H,H;U	aq;cs:A	260a,D;A	220a,K;A	224a,H;ct:Q	AL,M;L	M,M;c	cu;A	K,220a;r	H;A	H,224a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,144a;A	220a,F;r	F;A	F,220a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	144a,H;G	D,H;c	cs;A	224a,D;A	220a,K;U	al;cu:Z	H,H;U	am;cv:A	260a,D;A	228a,K;A	232a,H;cw:Q	AL,M;L	M,M;c	cx;A	K,228a;r	H;A	H,232a;A	H,H;d	H,E;f(E),K;A	K,260a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D;A	D,152a;A	228a,F;r	F;A	F,228a;A	F,F
B	m+0(FP),D
d	32(D),F;f(F),K;B D,(g);A K,8a;P ·gcasmFwdFn14713(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	152a,H;G	D,H;c	cv;A	232a,D;A	228a,K;U	ah;cx:Z	H,H;U	ai;cy:AD	I;r	H;r	O;cz:A	H,S;v	DIB,(F)(S*1);A	O,M;Q(F)(M*1),M;L	M,M;c	d0;G	I,$1;R	cy;r	H;U	d1;d0:r	H;d1:A	H,M;v$0,(F)(M*1);A	K,H;U	af

TEXT ·Fn15076(SB),$96-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),H;A	96(D),N;A	H,T;u	N,H;G	H,$65536;AQ	a0;P Hp0(SB);U	an;a0:
B	D,m+0(FP)
B	32(D),H;C-32(T),N;A	N,80(D);A	K,N;B	N,72a;A(N)(H*1),T;C	4(K),I;A	I,68a;A(I)(H*1),O;A	T,S;u	O,T;C	12(K),V;A	V,64a;A(V)(H*1),Y;C	8(K),E;A	E,60a;A(E)(H*1),M;C(T)(Y*1),E;u	M,E;G	F,E;Ad	a2;G	M,$-1;c	a1;B	H,80a;A	T,48a;r	M;A	O,K;A	S,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB)
B	m+0(FP),D
B	80a,H;B	72a,N;A	48a,T;A	68a,I;A	64a,V;a1:A(I)(H*1),F;A	F,(H)(N*1);W	T,(H)(V*1);U	af;a2:C	16(K),T;A(T)(H*1),T;A	T,E;u	M,T;G	F,T;AC	a4;C	20(K),F;A(F)(H*1),E;L$3,E;c	a3;A$-1,F;U	ag;a3:AB$2,E;A	E,(H)(F*1);A$-1,F;U	ag;a4:G	F,Y;AH	a5;A	E,M;AJ$1,E;C(Y)(Y*1),T;G	Y,E;BD	M,T;U	a6;a5:C(F)(M*1),Y;W$-100,E;C(F)(M*1),T;C	100(T),T;G	E,Y;BA	Y,T;a6:
A	K,l0+8(FP)
A	T,56a;C	1(T),F;G	O,S;R	a8;B	·_consts+1272(SB),M;d	M,H;J(H),H;B	64(D),M;k	M,H;AC	am;B	56(D),M;y$4,H;B(H)(M*1),S;B	8(H)(M*1),E;B	Ty4(SB),H;k	S,H;R	al;B(E),H;A	O,K;j$-24;P	H;j$24
B	m+0(FP),H
G	40(H),$0;R	ac;B	32(H),F;L	D,D;R	ae
A	l0+8(FP),E
W$20,E;A(E)(F*1),K;L$3,K;c	a7;B	H,D;A$-1,F;U	ag;a7:AB$1,K;A	K,(F)(E*1);B	H,D;A$-1,F;U	ag;a8:B	·_consts+1256(SB),M;d	M,H;J(H),H;B	64(D),M;k	M,H;AC	ak;B	56(D),M;y$4,H;B(H)(M*1),O;B	8(H)(M*1),E;B	Ty3(SB),H;k	O,H;R	aj;B(E),H;A	F,K;j$-24;P	H;j$24
B	m+0(FP),F
G	40(F),$0;R	ac;B	32(F),H;L	D,D;R	aa
A	l0+8(FP),E
W$20,E;A(E)(H*1),K;L$3,K;c	a9;B	F,D;A$-1,F;U	ag;a9:AB$1,K;A	K,(H)(E*1);B	F,D;A$-1,F;U	ag;aa:A	D,52a;B	72a,N;A(N)(H*1),T;L	T,T;c	ab;A	60a,I;A(I)(H*1),M;G	M,$-1;c	ab;B	H,80a;r	M;A	D,K;B	F,D;A	T,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	52a,D
B	m+0(FP),F
B	80a,H;B	72a,N;ab:B	·_consts+1264(SB),M;d	H,M;J(M),M;B	64(F),T;A	68a,I;A(I)(H*1),K;k	T,M;AC	ai;B	56(F),H;y$4,M;B(M)(H*1),T;B	8(M)(H*1),E;B	Ty5(SB),H;k	T,H;R	ah;B(E),H;B	F,D;j$-24;P	H;j$24
B	m+0(FP),F
G	40(F),$0;c	ad;ac:Z	D,D
A D,r0+16(FP)
l
ad:B	32(F),E;B	F,H;B	E,F;A	52a,D;ae:A	64a,E;A	56a,K;A	K,(F)(E*1);B	72a,E;A	D,(F)(E*1);A	68a,E;A	D,(F)(E*1);B	H,D;af:Z	F,F;ag:W$32,80(D);A	F,D
A D,r0+16(FP)
l
ah:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ai:P	Tbnd(SB);aj:B	O,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ak:P	Tbnd(SB);al:B	S,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);am:P	Tbnd(SB);an:U	an

TEXT ·Fn15420(SB),$88-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
A	80(D),E;A	96(D),N;A	E,T;u	N,E;B	32(D),N;G	E,$65536;AQ	a0;P Hp0(SB);U	ao;a0:
A	F,l1+12(FP)
A	H,l3+20(FP)
C-32(T),E;A	E,80(D);L	F,F;c	a2;L	M,M;R	a1;B	D,F;Z	D,D;U	ae;a1:C	8(F),E;A(E)(N*1),E;L	E,E;R	a4;B	D,F;Z	D,D;U	ae;a2:L	M,M;R	a3;B	D,F;Z	D,D;U	ae;a3:Z	E,E;a4:
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,l2+16(FP)
A	M,F;A	E,M;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn15396(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ad;L	D,D;c	ac;A	D,64a;B	32(E),H
A	l3+20(FP),F
L	F,F;R	a5;Z	K,K;U	a8;a5:
A	l0+8(FP),M
C	32(M),N;B	·_consts+1256(SB),T;d	H,T;J(T),T;B	64(E),I;A(N)(H*1),H;k	I,T;AC	an;B	56(E),N;y$4,T;B(T)(N*1),I;B	8(T)(N*1),N;B	Ty3(SB),K;k	I,K;R	am;A	H,56a;B(N),F;B	E,D;A$60,K;B	N,E;j$-32;P	F;j$32
B	m+0(FP),F
G	40(F),$0;R	ad;L	D,D;R	a6;Z	D,D;U	ae;a6:A	D,68a;B	32(F),E;A	D,H;C	56(D),M;C	48(D),N;C	40(D),T;A	T,76a;C	32(D),I;A	I,72a;C	24(D),O;C	16(D),S;C	8(D),V;B$0,(E)(V*1);B$0,(E)(H*1);A$0,(E)(M*1);B$0,(E)(N*1);B$0,(E)(T*1);B$0,(E)(I*1);B$0,(E)(O*1);B$0,(E)(S*1);A$24056016,(E)(V*1);C	4(D),H;A$3,(E)(H*1);B	F,D
A	l3+20(FP),K
B D,(g);A K,8a;P ·gcasmFwdFn15578(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ad;B	32(F),H;A	76a,M;A	D,(H)(M*1);L	D,D;c	ab;B	·_consts+1280(SB),M;A(M)(H*1),M;L	M,M;c	a7;B	·_consts+1288(SB),M;A(M)(H*1),M;L	M,M;c	a7;B	64(F),H;J	M,M;k	H,M;AC	al;B	56(F),H;y$4,M;B(M)(H*1),D;B	8(M)(H*1),E;B	Ty5(SB),K;k	D,K;R	ak;B(E),H;B	F,D;A	68a,K;j$-32;P	H;j$32
B	m+0(FP),D
G	40(D),$0;R	ad;B	32(D),H;B	D,F;a7:A	72a,E;A	56a,M;A	M,(H)(E*1);A	64a,D
A	l3+20(FP),F
B	m+0(FP),E
A	68a,K;a8:A	K,60a;C	48(D),M;A(H)(M*1),M;L	M,M;c	a9
A	l0+8(FP),M
W$32,M;A(H)(M*1),K;A	D,F;B	E,D;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15509(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;B	32(D),H;A	64a,K;C	40(K),E;A$2,(H)(E*1);A	K,D
A	l3+20(FP),F
B	m+0(FP),E
A	60a,K;a9:C	12(D),M;A(M)(H*1),N;L	N,N;c	aa;A	M,76a;B	E,D;A	N,K;B D,(g);A K,8a;P ·gcasmFwdFn15364(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;B	32(D),H;A	64a,D
A	l3+20(FP),F
B	m+0(FP),E
A	60a,K;A	76a,M;aa:C	36(D),N
A	l1+12(FP),T
A	T,(H)(N*1);B$0,(H)(M*1);L	F,F;c	af;A	K,(H)(M*1);L	K,K;R	aj;U	af;ab:B	F,D;A	68a,K;B D,(g);A K,8a;P ·gcasmFwdFn15359(SB)
B	m+0(FP),F
G	40(F),$0;R	ad;Z	D,D;U	ae;ac:B	E,D
A	l0+8(FP),K
A	l1+12(FP),F
A	l2+16(FP),M
A	l3+20(FP),H
B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn15373(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ad;B	E,F;U	ae;ad:Z	D,D
A D,r0+24(FP)
l
ae:W$32,80(F)
A D,r0+24(FP)
l
af:C	40(D),M;A(H)(M*1),H;G	H,$2;c	ag;B	E,F;U	ae;ag:A	D,K;B	E,D;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15502(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ad;L	D,D;AQ	ah;B	E,F;Z	D,D;U	ae;ah:B	E,F;A	64a,D;U	ae;ai:A	M,K;aj:C	20(K),M;A	D,(H)(M*1);C	24(K),M;A(H)(M*1),M;L	M,M;R	ai;C	16(D),M;A	K,(H)(M*1);U	af;ak:B	Ty1(SB),F;P	Tsig(SB);al:P	Tbnd(SB);am:B	I,D;B	Ty1(SB),F;P	Tsig(SB);an:P	Tbnd(SB);ao:U	ao

TEXT ·Fn15465(SB),$0-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
Av	AL,(D);L	K,K;c	a2;B	32(D),D;A	K,E;Q(D)(E*1),H;L	H,H;c	a3;G	H,$47;R	a0;v$47,(D)(E*1);C	1(K),E;Q(E)(D*1),H;C	1(K),E;U	a1;a0:A	K,E;a1:Q	SIB,M;L	M,M;c	a4;Z	M,M;A	E,N;U	a7;a2:
l
a3:
l
a4:L	F,F;c	a5;G	K,E;AE	a5;A	E,F;v$46,(D)(F*1);r	E;a5:A	E,F;v$0,(D)(F*1);U	a3;a6:C	1(N),T;Q(D)(T*1),H;r	N;a7:Q	SIB,T;G	T,$46;R	ae;C	1(N),T;Q(D)(T*1),T;G	T,$46;R	ab;C	2(N),T;Q(T)(D*1),T;L	T,T;c	a8;G	T,$47;SETNE	R10B;Q	R10B,I;U	a9;a8:Z	I,I;a9:L	I,I;R	af;L	M,M;AO	aa;AD	E;G	K,E;AE	am;L	T,T;U	ao;aa:A	E,I;Q(I)(D*1),I;G	I,$47;R	ag;L	T,T;c	a4;A$3,H;U	ac;ab:G	T,$47;R	ad;A$2,H;ac:W	N,H;U	ak;ad:L	T,T;R	af;U	a4;ae:G	T,$47;c	a6;af:r	M;ag:r	N;U	ai;ah:A	E,T;v	SIB,(D)(T*1);A	N,T;Q(D)(T*1),H;r	E;r	N;ai:Q	SIB,T;L	T,T;c	aj;G	T,$47;R	ah;A	E,T;v$47,(D)(T*1);r	E;A	N,H;U	ak;aj:C-1(N),H;ak:A	H,N;Q(D)(N*1),N;L	N,N;c	a4;A	H,T;A	N,H;A	T,N;U	a7;al:A	H,E;am:C-1(E),H;A	H,I;Q(I)(D*1),I;G	I,$47;c	an;G	K,H;AE	al;L	T,T;A	H,E;U	ao;an:L	T,T;ao:c	a4;C	3(N),H;AD	M;U	ak

TEXT ·Fn15593(SB),$104-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),E;A	80(D),N;C-16(N),T;A	T,80(D);C-4(N),T;A	M,(E)(T*1);L	K,K;R	a0;A$1,F;U	a8;a0:A	K,I;A$0,(E)(I*1);L	F,F;R	a1;A$1,F;U	a8;a1:
B	D,m+0(FP)
A	F,l1+12(FP)
A	N,76a;A	T,84a;B	I,88a;A(T)(E*1),H;C-12(N),T;A	T,80a;A	H,(E)(T*1);C-5(N),K;A	F,M;A$1,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn37964(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a7;B	32(E),H;L	D,D;AI	a3;B	·_consts+1256(SB),M;d	M,H;J(H),H;B	64(E),M;k	M,H;AC	at;B	56(E),M;y$4,H;B(M)(H*1),D;B	8(M)(H*1),H;B	Ty3(SB),K;k	D,K;R	as;B(H),F;B	E,D;A$32,K;B	H,E;j$-32;P	F;j$32
B	m+0(FP),F
G	40(F),$0;R	a7;L	D,D;c	a2;B	32(F),E;A$32,K;U	aj;a2:B	F,D;A	76a,N;A$-1,F;U	a8;a3:B	·_consts+1256(SB),M;d	M,H;J(H),H;B	64(E),M;C	1(D),N;G	D,$64000;A$64000,K;BA	N,K;k	M,H;AC	ah;B	56(E),M;y$4,H;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty3(SB),M;k	N,M;R	ag;A	D,68a;A	K,56a;B(H),F;B	E,D;B	H,E;j$-32;P	F;j$32
B	m+0(FP),F
G	40(F),$0;R	a7;L	D,D;R	a4;B	F,D;A	76a,N;A$-1,F;U	a8;a4:A	D,64a;B	32(F),E;A	84a,N;A(N)(E*1),H;A	D,K
A	l1+12(FP),M
B	F,D;A	56a,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn37964(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a7;B	32(E),H;L	D,D;Ah	a6;A	68a,F;G	F,$64000;AE	a5;A	64a,D;A$63999,F;U	ad;a5:A	64a,D;Z	F,F;U	ab;a6:B	·_consts+1264(SB),M;d	M,H;J(H),H;B	64(E),M;k	M,H;AC	aa;B	56(E),M;y$4,H;B(H)(M*1),D;B	8(H)(M*1),H;B	Ty5(SB),K;k	D,K;R	a9;B(H),F;B	E,D;A	64a,K;B	H,E;j$-32;P	F;j$32
B	m+0(FP),F
G	40(F),$0;R	a7;B	F,D;A	76a,N;A$1,F;U	a8;a7:Z	D,D
A D,r0+24(FP)
l
a8:A	N,80(D);A	F,D
A D,r0+24(FP)
l
a9:B	Ty1(SB),F;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	88a,K;A	D,(H)(K*1);B	E,D;A	76a,N;U	a8;ac:A	M,F;ad:C(F)(D*1),K;C-1(K),K;A	K,K;d	H,K;f(K),K;L	K,K;AQ	ae;C-1(F),M;G	F,$2;AE	af;G	K,$-64;AE	ac;U	af;ae:A	F,M;af:C(M)(D*1),K;A	K,K;v$0,(H)(K*1);A$1,F;U	ab;ag:B	N,D;B	M,K;B	Ty1(SB),F;P	Tsig(SB);ah:P	Tbnd(SB);ai:B	32(F),E;A	72a,K;aj:A	K,72a;A	D,60a;A	84a,N;A(E)(N*1),H;A	80a,N;A	H,(E)(N*1)
A	l1+12(FP),M
A	D,E;B	F,D;A	K,N;A	E,K;A	N,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn37964(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a7;A	72a,H;C-1(H),M;B	32(E),N;L	D,D;SETGE	R9B;Q	R9B,T;G	D,M;SETLT	R10B;Q	R10B,I;L	T,I;R	an;G	H,$64000;AQ	am;B	·_consts+1264(SB),M;d	N,M;J(M),M;B	64(E),N;k	N,M;AC	ar;B	56(E),N;y$4,M;B(M)(N*1),D;B	8(M)(N*1),M;B	Ty5(SB),K;k	D,K;R	aq;B(M),F;B	E,D;A	60a,K;B	M,E;j$-32;P	F;j$32
B	m+0(FP),D
G	40(D),$0;R	a7;A	72a,H;G	H,$32000;AO	ak;A$64000,H;U	al;ak:W	H,H;al:B	32(D),M;d	·_consts+1256(SB),M;J(M),M;B	64(D),N;k	N,M;AC	ap;B	56(D),N;y$4,M;B(M)(N*1),T;B	8(M)(N*1),E;B	Ty3(SB),K;k	T,K;R	ao;A	H,72a;B(E),F;A	H,K;j$-32;P	F;j$32
B	m+0(FP),F
G	40(F),$0;R	a7;L	D,D;R	ai;B	F,D;A	76a,N;A$-1,F;U	a8;am:A	60a,D;B	N,H;A	M,F;U	ad;an:A	60a,D;B	N,H;Z	F,F;U	ab;ao:B	T,D;B	Ty1(SB),F;P	Tsig(SB);ap:P	Tbnd(SB);aq:B	Ty1(SB),F;P	Tsig(SB);ar:P	Tbnd(SB);as:B	Ty1(SB),F;P	Tsig(SB);at:P	Tbnd(SB);Ak	D,D

TEXT ·Fn16005(SB),$136-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
A	80(D),E;C-16(E),N;A	N,80(D);L	M,M;R	a0;Z	F,F;U	a3;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,l2+16(FP)
A	E,120a;A	N,116a;A	M,H;A$21,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn16014(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a2;L	D,D;c	a1;A	D,104a;B	32(E),H
A	l2+16(FP),M
C	44(M),N;A(N)(H*1),T;L	T,T;c	a4;A	N,124a;U	an;a1:B	E,D;A	120a,E;Z	F,F;U	a3;a2:Z	D,D
A D,r0+24(FP)
l
a3:A	E,80(D);A	F,D
A D,r0+24(FP)
l
a4:
A	l0+8(FP),K
A	D,F;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn16015(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a2;L	D,D;R	a7;B	32(E),H
A	l2+16(FP),M
C	12(M),N;A(N)(H*1),F;L	F,F;c	a8;C	36(F),N;A(N)(H*1),N;L	N,N;c	a9;C	8(F),T;A(T)(H*1),T;G	T,$8727185;R	a5;A$1,D;U	ag;a5:L	T,T;R	a6;Z	D,D;U	ag;a6:A$8727185,D;U	ae;a7:B	E,D;A	120a,E;Z	F,F;U	a3;a8:B	E,D;A	120a,E;A	104a,F;U	a3;a9:A	F,100a;A	120a,K;C-4(K),N;A	N,124a;A$0,(H)(N*1);W$-4,K;B	E,D;Z	F,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn15902(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	a2;B	32(D),E;A	120a,S;W$-12,S;A$9543348,(E)(S*1);A	124a,S;A(E)(S*1),N;A	116a,S;A	S,V;A	N,(E)(V*1);A	S,48a
A	l0+8(FP),K
A	100a,F;A$3033,M;A$2,H;A$9543348,T;Z	I,I;A$9801735,O;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;A I,32a;A O,36a;A 48a,S;A S,40a;P ·gcasmFwdFn15910(SB)
B	m+0(FP),D
G	40(D),$0;R	a2;B	32(D),H;A	124a,M;A(H)(M*1),K;L	K,K;R	aa;B	D,E;U	a8;aa:B	·_consts+1264(SB),M;d	M,H;J(H),H;B	64(D),M;k	M,H;AC	ac;B	56(D),M;y$4,H;B(M)(H*1),N;B	8(M)(H*1),E;B	Ty5(SB),H;k	N,H;R	ab;B(E),F;j$-48;P	F;j$48
B	m+0(FP),F
G	40(F),$0;R	a2;B	F,E;U	a8;ab:B	N,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ac:P	Tbnd(SB);ad:r	T;r	D;ae:A	T,I;Q(I)(H*1),I;A	D,O;Q(O)(H*1),O;G	O,I;R	af;L	I,I;R	ad;A$1,D;U	ag;af:Z	D,D;ag:L	D,D;c	a9;W$8,N;A(N)(H*1),N;G	N,$9151943;c	ai;L	N,N;c	ah;A$9151943,D;U	al;ah:Z	D,D;U	aj;ai:A$1,D;aj:L	D,D;c	a9;A	F,112a;B	E,D
A	l0+8(FP),K
A$1,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn15916(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a2;B	32(E),H;A	104a,N;C	8(N),T;A	D,(H)(T*1);A	112a,T;W$24,T;A(T)(H*1),T;L	T,T;c	a8
A	l2+16(FP),M
A	T,F;U	a9;ak:r	N;r	D;al:A	N,T;Q(T)(H*1),T;A	D,I;Q(I)(H*1),I;G	I,T;R	am;L	T,T;R	ak;A$1,D;U	aj;am:Z	D,D;U	aj;an:C	36(T),I;A(I)(H*1),I;L	I,I;R	aq;C	8(T),I;A(I)(H*1),I;G	I,$9021539;R	ao;A$1,F;U	ba;ao:L	I,I;R	ap;Z	F,F;U	ba;ap:A	I,F;A$9021539,K;U	b8;aq:W$8,I;A(H)(I*1),I;G	I,$9151943;R	ar;A$1,F;U	aw;ar:L	I,I;R	as;Z	F,F;U	aw;as:A$9151943,F;U	au;at:r	I;r	F;au:A	I,O;Q(O)(H*1),O;A	F,S;Q(S)(H*1),S;G	S,O;R	av;L	O,O;R	at;A$1,F;U	aw;av:Z	F,F;aw:L	F,F;c	ay;ax:A	T,108a;B	E,D
A	l0+8(FP),K
A	T,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15917(SB)
B	m+0(FP),D
G	40(D),$0;R	a2;B	32(D),H;A	104a,D
B	m+0(FP),E
A	l2+16(FP),M
A	124a,N;A	108a,T;ay:W$24,T;A(T)(H*1),T;L	T,T;R	an;A(H)(N*1),N;L	N,N;c	a4;az:C	36(N),T;A(H)(T*1),T;L	T,T;R	b2;C	8(N),T;A(T)(H*1),T;G	T,$9021539;R	b0;A$1,F;U	b6;b0:L	T,T;R	b1;Z	F,F;U	b6;b1:A$9021539,F;U	b4;b2:W$24,N;A(N)(H*1),N;L	N,N;R	az;U	a4;b3:r	T;r	F;b4:A	T,I;Q(I)(H*1),I;A	F,O;Q(O)(H*1),O;G	O,I;R	b5;L	I,I;R	b3;A$1,F;U	b6;b5:Z	F,F;b6:L	F,F;c	b2;B	E,D
A	l0+8(FP),K
A	N,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15912(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	a2;A	104a,D
B	m+0(FP),E
A	l2+16(FP),M
U	a4;b7:r	I;r	K;b8:A	I,O;Q(O)(H*1),O;A	K,S;Q(S)(H*1),S;G	S,O;R	b9;L	O,O;R	b7;A	F,I;A$1,F;U	ba;b9:A	F,I;Z	F,F;ba:L	F,F;R	ay;G	I,$8994363;R	bb;A$1,F;U	bg;bb:L	I,I;R	bc;Z	F,F;U	bg;bc:A	I,F;A$8994363,K;U	be;bd:r	I;r	K;be:A	I,O;Q(O)(H*1),O;A	K,S;Q(S)(H*1),S;G	S,O;R	bf;L	O,O;R	bd;A	F,I;A$1,F;U	bg;bf:A	F,I;Z	F,F;bg:L	F,F;R	ay;G	I,$8536055;R	bh;A$1,F;U	bm;bh:L	I,I;R	bi;Z	F,F;U	bm;bi:A$8536055,F;U	bk;bj:r	I;r	F;bk:A	I,O;Q(O)(H*1),O;A	F,S;Q(S)(H*1),S;G	S,O;R	bl;L	O,O;R	bj;A$1,F;U	bm;bl:Z	F,F;bm:L	F,F;R	ay;U	ax

TEXT ·Fn1610(SB),$96-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;L	K,K;R	a0;Z	H,H;U	a2;a0:A	K,H;A(H)(E*1),H;L	H,H;R	a1;Z	H,H;U	a2;a1:A	H,H;A(H)(E*1),H;a2:
B	D,m+0(FP)
L	H,H;c	a7;C	4(H),N;A(N)(E*1),T;G	T,$1;R	a3;A	H,M;U	a5;a3:G	T,$2;R	a9;C	20(H),T;A(T)(E*1),T;L	T,T;R	a4;C	32(H),T;A(T)(E*1),T;L	T,T;c	ba;W$12,T;A(T)(E*1),T;L	T,T;c	ba;U	b9;a4:A	H,M;A	T,H;a5:A	F,T;A(E)(T*1),T;C	20(T),I;Q(E)(I*1),I;C	20(T),O;L	I,I;c	a6;A	O,F;U	aa;a6:A	O,F;Z	O,O;U	aa;a7:A$11,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),E
G	40(E),$0;R	a8;A$-1,D
A D,r0+16(FP)
l
a8:Z	D,D
A D,r0+16(FP)
l
a9:Z	D,D
A D,r0+16(FP)
l
aa:C	36(M),I;A(I)(E*1),S;L	S,S;c	a9;A	M,84a;C	12(S),V;A(V)(E*1),V;G	O,V;R	ab;A$1,V;U	ah;ab:L	V,V;R	ac;Z	V,V;U	ah;ac:L	O,O;R	ad;Z	V,V;U	ah;ad:A	O,Y;U	af;ae:r	V;r	O;A	84a,M;af:A	V,M;Q(M)(E*1),M;A	O,D;Q(D)(E*1),D;G	D,M;R	ag;L	M,M;R	ae
B	m+0(FP),D
A	84a,M;A	Y,O;A$1,V;U	ah;ag:
B	m+0(FP),D
A	84a,M;A	Y,O;Z	V,V;ah:L	V,V;R	a9;W$8,S;A(E)(S*1),S;L	S,S;c	ao
A	K,l0+8(FP)
A	N,80a;A	I,76a;A	S,60a;A	H,56a;A	O,68a;W$16,T;A(T)(E*1),T;G	T,$3;R	ai;A	F,V;s(E)(V*1),V;C	2(F),Y;A	Y,Y;Q(Y)(E*1),Y;Z$28024,V;Z$108,Y;AB	V,Y;L	Y,Y;R	ai;A	T,72a;A	F,64a;A	S,K;A$8994066,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37990(SB);J 16a,D
B	m+0(FP),E
B	32(E),H;L	D,D;R	an;B	E,D;A	64a,F
A	l0+8(FP),K
A	84a,M;A	80a,N;A	72a,T;A	76a,I;A	68a,O;A	60a,S;B	H,E;A	56a,H;ai:A(E)(N*1),V;G	V,$2;R	ak;G	T,$5;R	aj;A	F,T;A(E)(T*1),T;C	4(F),V;A	V,V;Q(E)(V*1),V;Z$1852599672,T;Z$115,V;AB	T,V;L	V,V;R	aj;A	S,K;A$9437078,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37990(SB);J 16a,D
B	m+0(FP),E
B	32(E),H;L	D,D;R	am;B	E,D;A	84a,M;B	H,E;aj:C	8(M),H;A(H)(E*1),K;A$8565601,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37990(SB);J 16a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	al;B	E,D;A	80a,N;A	76a,I;A	68a,O;A	60a,S;B	H,E;A	56a,H;ak:C	48(H),T;A(T)(E*1),T;L	T,T;R	au;U	ar;al:B	E,D
A	l0+8(FP),K
B	H,E;U	ao;am:B	E,D
A	l0+8(FP),K
B	H,E;U	ao;an:B	E,D
A	l0+8(FP),K
B	H,E;ao:C	4(K),H;A(H)(E*1),H;L	H,H;c	ap;W$4,H;A(H)(E*1),H;L	H,H;R	aq;ap:A$10401464,H;aq:W$9,H;Q(H)(E*1),F;A$14,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),E
G	40(E),$0;R	a8;A$-1,D
A D,r0+16(FP)
l
ar:A	H,K;A	S,F;A	O,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn15353(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a8;L	D,D;c	as;B	32(E),E;U	at;as:B	E,D;A$14,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),E
G	40(E),$0;R	a8;A$-1,D
A D,r0+16(FP)
l
at:A	80a,F;A(E)(F*1),F;AD	F;G	F,$1;Ad	a9;A	76a,F;A	D,(E)(F*1);U	a9;au:C	12(T),S;A(S)(E*1),S;G	O,S;R	av;A$1,F;U	b1;av:L	O,O;R	aw;Z	F,F;U	b1;aw:L	S,S;R	ax;Z	F,F;U	b1;ax:A	O,F;U	az;ay:r	O;r	S;az:A	O,V;Q(V)(E*1),V;A	S,Y;Q(Y)(E*1),Y;G	Y,V;R	b0;L	V,V;R	ay;A	F,O;A$1,F;U	b1;b0:A	F,O;Z	F,F;b1:L	F,F;c	b4;A(E)(I*1),S;W$8,S;A(E)(S*1),S;C	8(T),V;A(V)(E*1),V;G	V,S;R	b2;A$1,F;U	b8;b2:L	S,S;R	b3;Z	F,F;U	b8;b3:L	V,V;R	b6;Z	F,F;U	b8;b4:A	T,T;A(E)(T*1),T;L	T,T;R	au;A(E)(I*1),T;W$8,T;A(E)(T*1),S;U	ar;b5:r	S;r	V;b6:A	S,Y;Q(Y)(E*1),Y;A	V,F;Q(F)(E*1),F;G	F,Y;R	b7;L	Y,Y;R	b5;A$1,F;U	b8;b7:Z	F,F;b8:L	F,F;c	b4;A	T,D;U	at;b9:C	4(T),I;A(I)(E*1),I;G	I,$1;c	bb;W$24,T;A(T)(E*1),T;L	T,T;R	b9;ba:Z	T,T;bb:L	T,T;c	be;A	F,I;A(E)(I*1),I;C	20(I),O;Q(E)(O*1),O;C	20(I),S;L	O,O;c	bc;A	S,F;U	bd;bc:A	S,F;Z	S,S;bd:A	H,M;A	S,O;A	T,H;A	I,T;U	aa;be:Z	D,D
A D,r0+16(FP)
l

TEXT ·Fn16260(SB),$96-20
X
B m+0(FP),D
J l0+8(FP),K
B	32(D),E;A	80(D),H;A	H,76a;C-48(H),N;A	N,80(D);A	K,T;A(T)(E*1),I;A	I,O;Q(O)(E*1),O;G	O,$34;c	a0;G	O,$39;R	a2;A$39,O;a0:
A	K,l0+8(FP)
B	T,80a;C	1(I),N;A	N,(E)(T*1);C	1(I),S;Q(S)(E*1),S;G	O,S;c	a1;A	I,68a;A	N,72a;A	N,F;U	a9;a1:A	N,F;U	a6;a2:A	N,T;A$8801637,(E)(T*1);A$3,F;A$9742251,M;A	N,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn16140(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;a3:Z	D,D;a4:A	76a,F;A	F,80(E)
A D,r0+16(FP)
l
a5:Z	D,D
A D,r0+16(FP)
l
a6:u	I,N;C-1(N),E;A	F,K;A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15577(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a5;B	32(E),T;L	D,D;R	a7
A	l0+8(FP),I
C	8(I),O;A$15,(T)(O*1);W$12,I;A(I)(T*1),N;L	N,N;c	a7;A	D,64a;C	132(N),I;A(I)(T*1),K;C	128(N),I;A(I)(T*1),M;W$136,N;B	E,D;Z	F,F;A$12,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn15147(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;B	32(E),T;A	64a,D;a7:B	80a,F;A(T)(F*1),K;A	K,H;Q(T)(H*1),H;L	H,H;c	a4;r	K;A	K,(T)(F*1);U	a4;a8:A	V,F;a9:C-4(H),S;A$4,(E)(S*1);A	N,V;Q(V)(E*1),Y;d	E,V;L	Y,Y;c	b1;C-4(H),Y;L	N,N;c	aa;G	H,$4;R	ab;aa:G	H,$4;c	ar;U	aq;ab:f(V),V;A	Y,M;Q	R13B,F;A(M)(E*1),I;L	V,V;Ah	ad;L	I,I;AI	ac;A	72a,F;A	68a,I;U	aq;ac:A$1,(E)(M*1);A	68a,I;A	F,M;A	72a,F;U	at;ad:G	I,$2;AQ	ae;A	72a,F;A	68a,I;U	aq;ae:C	1(N),D;z(D)(E*1),K;f(K),K;G	K,$-65;AO	af
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	68a,I;U	aq;af:G	V,$-33;Ad	ah;G	V,$-62;AH	ag
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	68a,I;U	aq;ag:A$2,(E)(M*1);Q(D)(E*1),N;AF$6,F;q$1984,F;q$63,N;AB	N,F
B	m+0(FP),D
A	l0+8(FP),K
A	68a,I;A	F,M;A	72a,F;U	at;ah:G	I,$2;R	ai
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	68a,I;U	aq;ai:C	2(N),K;z(K)(E*1),H;f(H),H;G	H,$-65;AO	aj
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	76a,H;A	68a,I;U	aq;aj:G	V,$-17;Ad	an;A$3,(E)(M*1);AF$12,F;q$61440,F;Q(D)(E*1),N;q$63,N;AF$6,N;AB	F,N;G	N,$2048;AH	ak
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	76a,H;A	68a,I;U	aq;ak:Q(K)(E*1),I;q$63,I;AB	N,I;G	N,$55296;AH	al
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	76a,H;A	I,M;A	68a,I;U	at;al:G	F,$57344;AH	am
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	76a,H;A	68a,I;U	aq;am:
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	76a,H;A	I,M;A	68a,I;U	at;an:G	I,$4;AH	ao
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	76a,H;A	68a,I;U	aq;ao:W$3,N;z(N)(E*1),I;f(I),I;G	I,$-65;AO	ap
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	76a,H;A	68a,I;U	aq;ap:A$4,(E)(M*1);Q(D)(E*1),I;AF$18,F;q$1835008,F;q$63,I;AF$12,I;AB	F,I;C-1114112(I),V;G	V,$-1048576;AH	as
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	76a,H;A	68a,I;aq:A	Y,N;A$0,(E)(N*1);ar:A$-1,M;U	at;as:Q(N)(E*1),M;Q(K)(E*1),N;q$63,M;q$63,N;AF$6,N;AB	N,M;AB	I,M
B	m+0(FP),D
A	72a,F
A	l0+8(FP),K
A	76a,H;A	68a,I;at:L	M,M;Ah	b0;G	M,$255;Ad	aw;J	M,N;A	F,V;B	N,F;A$1,Y;AF	F,Y;L$9728,Y;c	au;G	M,$13;SETLS	R8B;Q	R8B,N;U	av;au:Z	N,N;av:L	N,N;R	az;G	M,$31;Ad	az;U	b0;aw:G	M,$55296;AH	ax;A	F,V;U	az;ax:C-57344(M),N;G	N,$8190;AH	ay;A	F,V;U	az;ay:C-65536(M),N;G	N,$1048576;AH	b0;A	F,V;az:A(T)(E*1),N;W(E)(S*1),N;A	N,(E)(T*1);A	N,S;Q(S)(E*1),S;G	O,S;R	a8;A	V,F;U	a6;b0:C-16(H),N;A$8962137,(E)(N*1);W$-16,H;A$21,F;A$9742251,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn16140(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;U	a3;b1:C-32(H),N;A$8801654,(E)(N*1);W$-32,H;A$2,F;A$9742251,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn16140(SB)
B	m+0(FP),E
G	40(E),$0;c	a3;U	a5

TEXT ·Fn16285(SB),$88-20
X
B m+0(FP),D
J l0+8(FP),K
A	80(D),F;A	96(D),E;A	F,H;u	E,F;G	F,$65536;AQ	a0;P Hp0(SB);U	al;a0:B	32(D),F;C-16(H),E;A	E,80(D);C	940(K),M;A(M)(F*1),N;W$360,N;B(F)(N*1),F;Af	F,F;R	a1;Z	F,F;U	ag;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,76a;A	E,68a;A	M,72a;B D,(g);P ·gcasmFwdFn19039(SB);B 8a,D
B	m+0(FP),F
G	40(F),$0;R	ae;B	32(F),H;A	72a,M;A(M)(H*1),N;C	360(N),T;B(H)(T*1),T;B	T,I;Ag	D,T;k	I,T;A$0,I;CMOVQCC	T,I;k	I,$15000000;AC	a2;B	F,D;A	76a,H;Z	F,F;U	ag;a2:C	376(N),T;A(T)(H*1),T;L	T,T;c	a3
A	l0+8(FP),I
C	32(I),O;W$368,N;B	64(F),S;J	T,T;A(O)(H*1),K;A(H)(N*1),H;k	S,T;AC	ak;B	56(F),N;y$4,T;B(T)(N*1),D;B	8(T)(N*1),E;B	Ty4(SB),N;k	D,N;R	aj;B(E),M;B	F,D;A	H,F;j$-32;P	M;j$32
B	m+0(FP),H
G	40(H),$0;R	ae;B	32(H),F;A	72a,E;A(E)(F*1),M;W$368,M;A	D,(F)(M*1);U	a4;a3:C	368(N),E;A(H)(E*1),N;W	N,N;G	N,$60000000;A$60000000,T;CMOVLCC	T,N;A	N,(H)(E*1);B	F,H;a4:B	H,D
A	l0+8(FP),K
B D,(g);A K,8a;P ·gcasmFwdFn16286(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ae;L	D,D;AQ	a5;B	F,D;A	76a,H;A$-1,F;U	ag;a5:B	32(F),H;A	72a,M;A(M)(H*1),N;C	360(N),T;B(H)(T*1),T;Af	T,T;c	a6;C	368(N),E;A(H)(E*1),E;U	a9;a6:C	376(N),T;A(T)(H*1),T;L	T,T;c	a7;B	64(F),H;J	T,N;k	H,N;AC	ai;B	56(F),H;y$4,N;B(N)(H*1),D;B	8(N)(H*1),E;B	Ty4(SB),K;k	D,K;R	ah;B(E),H;B	F,D
A	l0+8(FP),K
Z	F,F;j$-32;P	H;j$32
B	m+0(FP),H
G	40(H),$0;R	ae;B	32(H),F;A	72a,E;A(E)(F*1),N;U	a8;a7:A	M,E;A$1000000,D;B	H,F
B	m+0(FP),H
a8:C	368(N),K;A	D,(F)(K*1);B	H,F;A	D,E;a9:A	N,64a;A	E,60a;B	F,D;B D,(g);P ·gcasmFwdFn19039(SB);B 8a,D
B	m+0(FP),F
G	40(F),$0;R	ae;B	32(F),E;A	64a,N;W$360,N;A	60a,T;A	T,T;w$1000,T,T;d	D,T;k	D,T;B$-1,I;CMOVQHI	I,T;B	T,(E)(N*1)
A	l0+8(FP),N
L	N,N;R	aa;Z	T,T;U	ac;aa:A	N,T;A(T)(E*1),T;L	T,T;c	ab;Z	T,T;U	ac;ab:C	40(N),T;A(T)(E*1),T;ac:A	72a,N;A(N)(E*1),N;W$360,N;B(E)(N*1),N;z	999(N),O;A	68a,H;A	H,S;A	76a,V;W$-8,V;k	N,O;CMOVQHI	I,O;B	O,N;AU$1,O;B$-8543223759426509416,D;B	E,K;MULQ	O;AU$28,E;B	E,(K)(S*1);w$1000000000,E,E;Ag	E,N;A	N,E;A$2199023256,N;BE	N,E;AU$41,E;B	E,(K)(V*1);B	F,D;A	T,K;A$45,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17205(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),F
A	l0+8(FP),K
C	96(K),E;A(E)(F*1),E;G	E,$3;R	ad;C	100(K),E;A(E)(F*1),F;L	F,F;c	ad;A	76a,H;Z	F,F;U	ag;ad:B D,(g);A K,8a;P ·gcasmFwdFn16933(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;c	af;ae:Z	D,D
A D,r0+16(FP)
l
af:A	76a,H;A	D,E;B	F,D;A	E,F;ag:A	H,80(D);A	F,D
A D,r0+16(FP)
l
ah:B	Ty1(SB),F;P	Tsig(SB);ai:P	Tbnd(SB);aj:B	N,K;B	Ty1(SB),F;P	Tsig(SB);ak:P	Tbnd(SB);al:U	al

TEXT ·Fn1636(SB),$80-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),E;A	80(D),T;A	T,68a;C-32(T),I;A	I,80(D);C	28(K),O;A(O)(E*1),O;G	O,$1;R	a3;C	56(K),O;Q(O)(E*1),O;C	48(K),N;G	O,$8;R	a6;A	N,S;A(S)(E*1),S;AK$0,M;AH	a0;A$27972648,H;U	a1;a0:A$27972584,H;a1:A	H,V;A(V)(E*1),V;L	V,V;c	ab;C	16(S),Y;A(E)(Y*1),Y;G	Y,V;c	ab;C	16(V),H;Q(H)(E*1),H;AK$0,H;AH	ag;C	312(Y),H;A(H)(E*1),H;L	H,H;c	a2;A	I,64a;W$328,Y;A(Y)(E*1),Y;AD	H;U	aj;a2:Z	H,H;U	ah;a3:A$1,K;A	K,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	a4;A$1,K;Z	F,F;A	F,M;A	F,H;A	F,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;c	a5;a4:
l
a5:A	68a,D;A	D,80(E)
l
a6:Q	R11B,I;G	I,$1;c	aa;AK$0,M;AH	a7;A$27972648,F;U	a8;a7:A$27972584,F;a8:A	F,I;A(I)(E*1),I;L	I,I;R	a9;A$9,K;A$1,F;Z	M,M;A$19,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	a4;U	a5;a9:C	4(I),T;A(T)(E*1),M;W$20,M;A$4,K;A$1,F;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	a4;U	a5;aa:W$8,F;A$2,(E)(F*1);B	D,E;U	a5;ab:C-16(S),H;A	H,H;A(H)(E*1),H;L	H,H;c	af;C	16(K),N;A(N)(E*1),N;C-16(N),I;A	I,I;A(I)(E*1),I;L	I,I;c	ae;A	I,N;A(N)(E*1),K;A	H,H;A(H)(E*1),H;G	H,K;R	ac;W$8,F;A$3,(E)(F*1);B	D,E;U	a5;ac:L	H,H;A$0,N;AM	K,N;L	N,N;R	ad;AB	H,K;W$8,F;L	K,K;A$3,K;A$2,H;AM	H,K;A	K,(E)(F*1);B	D,E;U	a5;ad:
A	F,l1+12(FP)
A	H,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn1637(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a4;B	32(E),F;B	·_consts+168(SB),K;A(K)(F*1),K;L	K,K;R	a5
A	l1+12(FP),K
W$8,K;L	D,D;A$2,D;A$3,H;AM	H,D;A	D,(F)(K*1);U	a5;ae:C	16(N),H;A(H)(E*1),H;W$4,H;A(H)(E*1),H;C-16(T),N;A	H,(E)(N*1);C-16(T),M;Z	K,K;A$9202913,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	a4;U	a5;af:C	16(S),H;A(E)(H*1),H;W$4,H;A(H)(E*1),H;A	I,N;A	H,(E)(N*1);Z	K,K;A$9202913,F;A	I,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	a4;U	a5;ag:W$8,Y;A(Y)(E*1),Y;G	Y,V;Aj	SIB;Q	SIB,H;c	ah;L	Y,Y;R	ag;ah:L	H,H;c	a6;U	ab;ai:W$4,Y;AD	H;A	64a,I;aj:A	Y,I;A(I)(E*1),I;G	I,V;Aj	R10B;Q	R10B,I;c	ak;L	H,H;R	ai;A	I,H;A	64a,I;U	ah;ak:A	I,H;A	64a,I;U	ah

TEXT ·Fn16453(SB),$88-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
A	80(D),E;A	96(D),N;A	E,T;u	N,E;B	32(D),N;G	E,$65536;AQ	a0;P Hp0(SB);U	aj;a0:C-32(T),E;A	E,80(D);L	K,K;R	a1;A$-1,F;U	af;a1:A	K,E;A(E)(N*1),E;L	E,E;c	a2;A$-1,F;U	af;a2:C	96(K),E;A(E)(N*1),I;C	124(K),O;G	I,$1;Aj	R10B;Q	R10B,I;A	I,(N)(O*1);R	a3;A$-1,F;U	af;a3:
B	D,m+0(FP)
A	T,76a;A	O,72a;C	56(K),I;A(I)(N*1),I;L	I,I;c	ae;C	72(K),I;Q(I)(N*1),I;AK$1,I;AH	a4;C	52(K),F;A$1,(N)(F*1);Z	F,F;U	af;a4:C	168(K),I;A(I)(N*1),N;G	N,$1;c	a5;G	N,$8;R	a6;a5:B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;A$9133944,K;A$2441,F;A$8802430,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;A$20,K;A$786689,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
G	40(E),$0;R	ag;B	32(E),F;A	72a,K;A$1,(F)(K*1);B	E,D;A	76a,T;Z	F,F;U	af;a6:
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	E,68a;Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn16903(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ag;L	D,D;R	a7;B	E,D;A	76a,T;A$-1,F;U	af;a7:B	32(E),N
A	l0+8(FP),K
C	2017(K),T;Q(T)(N*1),T;AK$0,T;AH	a8;B	E,D;B D,(g);P ·gcasmFwdFn17176(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	ag;B	32(F),N;L	D,D;c	ad;B	F,E
A	l0+8(FP),K
a8:C	12(K),T;A(N)(T*1),T;W$48,T;d	T,N;J(N),N;B	64(E),T;k	T,N;AC	ai;B	56(E),T;y$4,N;B(T)(N*1),D;B	8(T)(N*1),N;B	Ty6(SB),T;k	D,T;R	ah;B(N),T;B	E,D
A	l1+12(FP),F
A	l2+16(FP),M
A	l3+20(FP),H
B	N,E;j$-32;P	T;j$32
B	m+0(FP),N
G	40(N),$0;R	ag;B	32(N),F;A	68a,E;A(E)(F*1),E;G	E,$1;c	a9;A	76a,T;A	D,F;B	N,D;U	af;a9:A	72a,E;A(E)(F*1),F;L	F,F;c	aa;A	76a,T;A	D,F;B	N,D;U	af;aa:A	D,60a;B	N,D;B D,(g);P ·gcasmFwdFn17920(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	ag;L	D,D;c	ab;A	D,E;q$-8388608,D;G	D,$16777216;A$1,K;A$2,H;AT	H,K;L	E,E;AN	H,K;U	ac;ab:A$2,K;ac:B	32(F),E;A	72a,H;A	K,(E)(H*1);B	F,D;A	76a,T;A	60a,F;U	af;ad:A	76a,E;C-8(E),H;A$0,(N)(H*1);C-12(E),H
A	l2+16(FP),T
A	T,(N)(H*1);C-16(E),H
A	l1+12(FP),T
A	T,(N)(H*1);C-20(E),H
A	l0+8(FP),K
A	K,(N)(H*1);C	12(K),H;A(H)(N*1),H;W$48,H;A(H)(N*1),H;C-4(E),T;A	H,(N)(T*1);W$-20,E;B	F,D;A	E,F;A$10598,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn16450(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ag;A	D,64a;B	32(E),F;B	·_consts+1296(SB),H
A	l0+8(FP),K
W	K,H;A(H)(F*1),H
A	l3+20(FP),M
A	M,M;A	H,(F)(M*1);B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn16455(SB)
B	m+0(FP),F
G	40(F),$0;R	ag;B	F,D;A	76a,T;A	64a,F;U	af;ae:B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;A$9133944,K;A$2429,F;A$8802430,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;A$20,K;A$276,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
G	40(E),$0;R	ag;B	32(E),F;A	72a,K;A$1,(F)(K*1);B	E,D;A	76a,T;A$-1,F;af:A	T,80(D);A	F,D
A D,r0+24(FP)
l
ag:Z	D,D
A D,r0+24(FP)
l
ah:B	T,K;B	Ty1(SB),F;P	Tsig(SB);ai:P	Tbnd(SB);aj:U	aj

TEXT ·Fn16564(SB),$0-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),D;C	796(F),E;A(E)(D*1),H;L	H,H;c	a4;C	792(F),M;A(D)(M*1),N;L	N,N;c	a4;C	36(K),T;C	32(K),I;G	H,T;R	a1;G	N,I;c	a0;C	796(N),H;A	T,(D)(H*1);A	T,H;A	N,(D)(H*1);U	a3;a0:A	T,H;A$0,(D)(H*1);A	I,H;A$0,(D)(H*1);U	a3;a1:G	N,I;R	a2;C	792(H),M;A	I,(D)(M*1);A	I,M;A	H,(D)(M*1);U	a3;a2:C	792(H),T;A	N,(D)(T*1);A(D)(M*1),M;W$796,M;A	H,(D)(M*1);a3:A$0,(D)(E*1);C	788(F),H;B$0,(D)(H*1);a4:C	32(K),H;A(H)(D*1),M;C	32(K),N;L	M,M;c	a6;C	704(F),H;B(D)(H*1),H;C	704(M),T;B(T)(D*1),T;k	T,H;AC	a5;C	36(K),N;A(D)(N*1),N;C	704(N),T;B(T)(D*1),T;C	36(K),I;k	T,H;AC	a7;C	796(N),H;A	F,(D)(H*1);C	792(F),H;A	N,(D)(H*1);A	I,H;A	F,(D)(H*1);A	I,(D)(E*1);W$788,F;A	K,(D)(F*1)
l
a5:C	792(M),H;A	F,(D)(H*1);A	M,(D)(E*1);A	N,E;A	F,(D)(E*1);C	792(F),E;A	N,(D)(E*1);W$788,F;A	K,(D)(F*1)
l
a6:C	36(K),M;A	F,(D)(M*1);A	F,(D)(H*1);C	792(F),H;A	N,(D)(H*1);C	36(K),H;A	H,(D)(E*1);W$788,F;A	K,(D)(F*1)
l
a7:W$796,M;A(M)(D*1),M;G	M,I;c	a8;C	704(M),N;B(N)(D*1),N;k	N,H;Ad	a7;A	M,(D)(E*1);C	792(M),E;A(D)(E*1),H;C	792(F),M;A	H,(D)(M*1);W$796,H;A	F,(D)(H*1);A	F,(D)(E*1);a8:W$788,F;A	K,(D)(F*1)
l

TEXT ·Fn16632(SB),$80-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
Av	AL,(D);AK$0,M;AE	a1
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	M,K;AJ$1,K;A	K,68a;A$2,F;A$9134275,M;A$4059,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn18720(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a0;L	D,D;c	a1;B	32(E),H
A	l2+16(FP),N
L	N,N;c	a2
A	l1+12(FP),F
A	D,K;Z	M,M;U	a5;a0:Z	D,D
A D,r0+24(FP)
l
a1:Z	D,D
A D,r0+24(FP)
l
a2:A	D,60a
A	l3+20(FP),N
L	N,N;c	a3
A	l0+8(FP),N
W$44,N;A	N,64a;A(N)(H*1),K;B	E,D;A$9134275,F;A$4080,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
G	40(E),$0;R	a0;B	32(E),F
A	l0+8(FP),E
W$48,E;A	68a,K;A	K,(F)(E*1);A	64a,E;A	60a,K;A	K,(F)(E*1);A$1,D
A D,r0+24(FP)
l
a3:
A	l0+8(FP),N
W$36,N;A	N,64a;A(N)(H*1),K;B	E,D;A$9134275,F;A$4084,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
G	40(E),$0;R	a0;B	32(E),F
A	l0+8(FP),E
W$40,E;A	68a,K;A	K,(F)(E*1);A	64a,E;A	60a,K;A	K,(F)(E*1);A$1,D
A D,r0+24(FP)
l
a4:W$8,F;W$2,D;A	T,M;a5:C	4(F),T;A	F,I;A(T)(H*1),T;A(I)(H*1),I;Z	O,O;U	a7;a6:W$240,O;a7:B	·_consts+1304(SB),S;W	O,S;A(S)(H*1),S;G	S,I;R	a8;B	·_consts+1336(SB),S;W	O,S;A(S)(H*1),S;G	S,T;c	ab;a8:B	·_consts+1312(SB),S;W	O,S;A(S)(H*1),S;G	S,I;R	a9;B	·_consts+1344(SB),S;W	O,S;A(S)(H*1),S;G	S,T;c	ac;a9:B	·_consts+1320(SB),S;W	O,S;A(S)(H*1),S;G	S,I;R	aa;B	·_consts+1352(SB),S;W	O,S;A(S)(H*1),S;G	S,T;c	ad;aa:G	O,$1680;c	ag;B	·_consts+1328(SB),S;W	O,S;A(S)(H*1),S;G	S,I;R	a6;B	·_consts+1360(SB),S;W	O,S;A(S)(H*1),S;G	S,T;R	a6;U	ae;ab:C	24120160(O),T;U	af;ac:C	24120220(O),T;U	af;ad:C	24120280(O),T;U	af;ae:C	24120340(O),T;af:W$8,T;s(H)(T*1),T;A	D,I;AP	T,(H)(I*1);C	2(M),T;G	N,T;Ad	a4;A	K,D;U	a2;ag:B	E,D;A$9134275,F;A$4092,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
G	40(E),$0;R	a0;U	a1

TEXT ·Fn16825(SB),$72-36
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
B	32(D),E;C	8(F),H;A(H)(E*1),M;G	M,$2;AE	a4;C-2(M),N;A	F,F;A(E)(F*1),T;C	1(T),I;Q(I)(E*1),I;A	T,O;Q(E)(O*1),O;A	N,(E)(H*1);C	2(T),S;A	S,(E)(F*1);AF$8,O;AB	O,I;G	I,$2;R	a4;G	N,$2;AE	a4;C	3(T),N;C	2(T),I;C-4(M),O;C	4(T),S;Q(N)(E*1),N;Q(I)(E*1),I;A	O,(E)(H*1);A	S,(E)(F*1);G	M,$4;c	a4;C	4(T),O;C-5(M),S;W$5,T;Q(O)(E*1),O;A	S,(E)(H*1);A	T,(E)(F*1);G	M,$5;R	a4;L	O,O;R	a3;L	K,K;c	a0;A	K,F;A(F)(E*1),F;L	F,F;R	a0;C	2600(K),F;A(F)(E*1),F;L	F,F;R	a1;C	4(K),F;A(F)(E*1),F;L	F,F;c	a0;W$596,F;A(F)(E*1),F;L	F,F;R	a1;a0:Z	F,F;a1:L	F,F;c	a2;A	F,H;A(E)(H*1),H;L	H,H;AO	a6;Z	M,M;U	a8;a2:B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A$9121362,K;A$2066,F;A$8688829,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	a5
A	l0+8(FP),K
A$50,F;A$359,M;Z	H,H;A	H,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;Z	D,D
A D,r0+32(FP)
l
a3:B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A$9121362,K;A$2059,F;A$8688829,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	a5
A	l0+8(FP),K
A$47,F;A$352,M;Z	H,H;A	H,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;Z	D,D
A D,r0+32(FP)
l
a4:B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A$9121362,K;A$2053,F;A$8688829,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	a5
A	l0+8(FP),K
A$50,F;A$353,M;Z	H,H;A	H,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;Z	D,D
A D,r0+32(FP)
l
a5:Z	D,D
A D,r0+32(FP)
l
a6:B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A$9121362,K;A$2084,F;A$8688829,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	a5
A	l0+8(FP),K
A$50,F;A$353,M;Z	H,H;A	H,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;Z	D,D
A D,r0+32(FP)
l
a7:A	S,I;a8:L	M,M;AQ	a9;Z	T,T;U	ab;a9:G	H,M;AI	aa;Z	T,T;U	ab;aa:C	4(F),T;A(T)(E*1),T;C(T)(M*4),T;A	T,T;A(E)(T*1),T;ab:C	4(T),O;A	I,S;AF$8,I;AB	N,I;A(O)(E*1),O;G	O,I;c	ac;r	M;G	H,M;AI	a7;U	a6;ac:C	2604(K),F;A	T,(E)(F*1);A$1,D
A D,r0+32(FP)
l

TEXT ·Fn16924(SB),$88-20
X
B m+0(FP),D
J l0+8(FP),K
B	32(D),F;A	80(D),E;C-16(E),H;A	H,80(D);C	608(K),H;A(H)(F*1),M;C	20(M),N;A(N)(F*1),N;L$171,N;R	a0;A$1,F;U	ag;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	E,64a;A	H,76a;A	N,72a;C	16(M),E;A(E)(F*1),F;A	F,68a;B D,(g);A K,8a;P ·gcasmFwdFn16945(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ae;B	32(F),E
A	l0+8(FP),H
W$4,H;A(H)(E*1),M;A	64a,E;W$-4,E;A	D,K;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn16385(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;L	D,D;c	ad;B	32(E),F;C	4(D),H;A(H)(F*1),H;A	72a,M;L	H,M;c	ad;A	68a,M;L$65,M;R	a1;A	64a,N;U	a2;a1:A	64a,N;C-4(N),T;A(T)(F*1),T;L	T,T;R	ac;a2:AK$1,M;AE	a3
A	l0+8(FP),M
U	a4;a3:
A	l0+8(FP),M
C	932(M),T;A(T)(F*1),T;L	T,T;c	ab;a4:AK$3,H;AE	a5;B	E,D;A	N,E;A$1,F;U	ag;a5:C	1896(M),H;A(H)(F*1),H;C	668(H),T;A(T)(F*1),T;L	T,T;c	a6;B	E,D;A	N,E;A$1,F;U	ag;a6:W$672,H;A	76a,T;A(T)(F*1),T;W$20,T;Q(F)(T*1),T;A(H)(F*1),K;AK$3,T;AE	a7;A$1,D;U	a9;a7:B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn19725(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ae;AK$7,D;AH	a8;B	F,E
A	l0+8(FP),M
A	64a,N;A$1,D;U	a9;a8:B	F,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$9133944,K;A$4898,F;A$8859919,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$20,K;A$318,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;B	D,E
A	l0+8(FP),M
A	64a,N;Z	D,D;a9:L	D,D;c	aa;B	E,D;A	N,E;A$1,F;U	ag;aa:B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$9121391,K;A$4432,F;A$8775735,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ae
A	l0+8(FP),K
A$40,F;A$304,M;Z	H,H;A	H,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),E
G	40(E),$0;R	ae;B	E,D;A	64a,E;Z	F,F;U	ag;ab:B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$9121391,K;A$4421,F;A$8775735,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ae
A	l0+8(FP),K
A$80,F;A$786691,M;Z	H,H;A	H,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),E
G	40(E),$0;R	ae;B	E,D;A	64a,E;Z	F,F;U	ag;ac:B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$9121391,K;A$4416,F;A$8775735,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ae
A	l0+8(FP),K
A$40,F;A$169,M;Z	H,H;A	H,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),E
G	40(E),$0;R	ae;B	E,D;A	64a,E;Z	F,F;U	ag;ad:B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$9121391,K;A$4410,F;A$8775735,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ae
A	l0+8(FP),K
A$40,F;A$221,M;Z	H,H;A	H,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),E
G	40(E),$0;c	af;ae:Z	D,D
A D,r0+16(FP)
l
af:B	E,D;A	64a,E;Z	F,F;ag:A	E,80(D);A	F,D
A D,r0+16(FP)
l

TEXT ·Fn17177(SB),$152-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
Av	AL,(D);L	F,F;c	a4;L	M,M;AO	a3;B	32(D),E;C	40(K),H;A(H)(E*1),H;L	H,H;c	a2;C	44(K),N;A(E)(N*1),T;L	T,T;c	a1
A	K,l0+8(FP)
C	28(K),T;A	T,124a;q$-16,(E)(T*1);C	4(H),I;A(I)(E*1),O;C	28(H),S;A(E)(S*1),V;C	24(H),Y;A	Y,120a;A(Y)(E*1),T;C(T)(V*1),K;u	K,O;G	M,O;AO	a0
B	D,m+0(FP)
A	H,84a;A	N,116a;A	I,112a;A	S,108a;B	D,136a;Z	D,D;A	D,60a;B	136a,D;U	a9;a0:Z	N,N;U	a6;a1:Z	D,D;U	a5;a2:Z	D,D;U	a5;a3:Z	D,D;U	a5;a4:Z	D,D;a5:
A D,r0+24(FP)
l
a6:L	M,M;c	a7;A	M,68a;A	N,88a;B	E,128a;W$20,H;W(E)(H*1),K;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);B	128a,E;A	68a,M;A	88a,N;A	120a,Y;a7:W	M,(E)(Y*1);C(M)(N*1),D
A D,r0+24(FP)
l
a8:A	K,60a;A	H,K;A	84a,H;A	T,H;A	V,T;A	O,V;A	H,O;A	84a,H;a9:L	T,T;R	aa;A	60a,K;U	af;aa:L	O,O;AI	ab;A	60a,K;U	ac;ab:A	M,64a;A	F,76a;B	E,128a;A	O,80a;W$20,H;W(E)(H*1),K;A	O,M;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	120a,E;B	128a,H;A(H)(E*1),N;A	80a,T;W	T,N;A	N,(H)(E*1);A	108a,I;A(H)(I*1),V;A	76a,O;C(T)(O*1),F;A	64a,M;u	T,M;A	60a,O;W	O,T
B	m+0(FP),D
B	H,E;A	84a,H;A	112a,I;A	108a,S;A	120a,Y;A	T,K;A	N,T;A	116a,N;ac:A	K,72a;A	M,92a;A	F,56a;U	ae;ad:B	E,D;A	116a,N;B	H,E;A	T,V;A	O,T;A	84a,H;ae:A(E)(N*1),K;W$20,H;W(E)(H*1),V;A	V,F;A	T,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17210(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	al;B	32(E),H;L	D,D;AO	aj;A	108a,N;A(H)(N*1),T;W	D,T;A	T,(H)(N*1);A	120a,I;A(H)(I*1),O;A	O,S;u	D,O;A	O,(H)(I*1);G	D,S;R	ad;B	E,D;A	116a,N;A	112a,I;A	108a,S;A	120a,Y;B	H,E;A	56a,F;A	92a,M;A	72a,K;A	84a,H;af:A$0,(E)(S*1);U	ah;ag:A	96a,O;C(O)(D*1),F;B	E,D;A	112a,I;A	108a,S;A	120a,Y;A	N,M;B	H,E;A	T,K;A	84a,H;A	116a,N;ah:A(E)(I*1),T;G	M,T;Ah	ai;A	M,104a;A	K,100a;A	F,96a;A(E)(N*1),K;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17210(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	al;B	32(E),H;L	D,D;AO	an;A	104a,N;u	D,N;A	100a,T;W	D,T;L	N,N;R	ag;U	am;ai:A(E)(S*1),O;A(E)(Y*1),V;C(V)(O*1),H;u	H,T;G	M,T;AI	a8;U	ap;aj:A	116a,F;A(H)(F*1),F;C	32(F),E;A(H)(E*1),E
A	l0+8(FP),K
W$32,K;A	E,(H)(K*1);W$28,F;A(H)(F*1),F;q$15,F;A	124a,E;AB	F,(H)(E*1);L	D,D;Ah	ak;A	72a,D;U	a5;ak:A	72a,F;L	F,F;AW	F,D
A D,r0+24(FP)
l
al:Z	D,D
A D,r0+24(FP)
l
am:A	T,D;U	a5;an:A	116a,F;A(H)(F*1),F;C	32(F),E;A(H)(E*1),E
A	l0+8(FP),K
W$32,K;A	E,(H)(K*1);W$28,F;A(H)(F*1),F;q$15,F;A	124a,E;AB	F,(H)(E*1);L	D,D;Ah	ao;A	100a,D;U	a5;ao:A	100a,F;L	F,F;AW	F,D
A D,r0+24(FP)
l
ap:A	K,N;A	H,K;A	84a,H;U	a6

TEXT ·Fn17349(SB),$128-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),E;C	4(F),H;A(H)(E*1),H;C	4(M),N;A(N)(E*1),E;A	H,N;u	E,H;L	H,H;AQ	a0;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A$9132833,K;A$142,F;A$9136560,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A$3,K;A$100,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;Z	D,D
A D,r0+24(FP)
l
a0:
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,84a;A	E,64a;A	H,60a;A	N,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn17313(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a5;L	D,D;c	a4;B	32(E),F;A	84a,E;L	E,E;c	a3
A	l0+8(FP),K
A	K,H;A(H)(F*1),H
A	l1+12(FP),M
A	M,M
A	l2+16(FP),N
A	N,N;A	64a,T;C(H)(T*4),I;A(M)(F*1),M;A(N)(F*1),N;L	T,T;AI	a1;A	60a,H;L	H,H;A$0,S;U	ad;a1:A	I,56a;A	M,52a;G	T,$4;AE	a2;A	T,O;Z	S,S;U	ao;a2:A	T,D;A	M,O;Z	S,S;U	a7;a3:Z	D,D;U	a6;a4:Z	D,D
A D,r0+24(FP)
l
a5:Z	D,D
A D,r0+24(FP)
l
a6:
A	l0+8(FP),E
C	12(E),K;A$0,(F)(K*1);W$4,E;A	D,(F)(E*1);A$1,D
A D,r0+24(FP)
l
a7:AK$0,T;AH	a8;A	M,V;A(V)(F*1),V;A	V,Y;u	S,V;A	V,68a;A	N,K;A(K)(F*1),K;A	H,E;u	K,V;A	V,(F)(E*1);W$4,H;W$4,M;W$4,N;C-1(T),E;A	68a,V;G	K,V;As	BL;Q	BL,K;G	S,Y;As	R13B;Q	R13B,V;C(K)(V*1),S
A	l0+8(FP),K
A	T,V;A	E,T;A	84a,E;U	a9;a8:A	T,V;a9:G	V,$1;R	ab;A	60a,H;L	H,H;U	ac;aa:W$-2,T;W$8,H;W$8,M;W$8,N
A	l0+8(FP),K
A	56a,I;A	52a,O;A	E,S;A	84a,E;ab:A	M,V;A(V)(F*1),V;A	V,Y;u	S,V;A	V,80a;A	N,K;A(K)(F*1),K;A	H,E;u	K,V;A	V,(F)(E*1);C	4(M),E;A	E,E;A(E)(F*1),E;C	4(N),V;A	V,V;A(V)(F*1),V;C	4(H),I;A	I,I;A	80a,O;G	K,O;As	BL;Q	BL,K;G	S,Y;As	R11B;Q	R11B,O;W	O,K;A	E,O;u	K,E;A	E,S;u	V,E;A	E,(F)(I*1);G	V,S;As	DL;Q	DL,E;G	O,K;Au	BL;Q	BL,K;W	K,E;G	T,$2;R	aa;A	60a,K;L	K,K
A	l0+8(FP),K
A	60a,H;A	56a,I;A	52a,O;A	E,S;A	84a,E;ac:A	O,M;A	D,T;ad:c	ah;A	H,N;q$3,H;C(M)(T*4),M;L	H,H;R	am;ae:u	E,T;G	T,$-4;Ad	ah;U	ag;af:W$-4,N;W$16,M
A	l0+8(FP),K
ag:A	M,H;A(F)(H*1),H;A	I,T;A	H,O;u	S,H;A	H,(F)(T*1);C	4(M),H;A	H,H;A(F)(H*1),H;C	4(I),T;A	T,T;C	8(M),V;A	V,V;C	8(I),Y;A	Y,Y;C	12(M),D;A	D,D;C	12(I),K;A	K,K;W$16,I;L	O,O;Aj	R11B;Q	R11B,O;q	O,S;A	H,O;u	S,H;A	H,(F)(T*1);A(F)(V*1),H;L	O,O;A$0,T;AM	T,S;A	H,O;u	S,H;A	H,(F)(Y*1);A(F)(D*1),H;L	O,O;AM	T,S;A	H,O;u	S,H;A	H,(F)(K*1);L	O,O;AM	T,S;G	N,$4;R	af
A	l0+8(FP),K
ah:C-4(I),M;U	aj;ai:AD	E;W$-4,M;aj:A	M,H;A(F)(H*1),H;L	H,H;R	ak;G	E,$1;R	ai;Z	D,D;U	a6;ak:A	E,D;U	a6;al:AD	H;am:A	M,O;A(F)(O*1),O;A	I,V;A	O,Y;u	S,O;A	O,(F)(V*1);W$4,I;W$4,M;AD	N;L	Y,Y;Aj	R11B;Q	R11B,O;q	O,S;G	H,$1;R	al;U	ae;an:
A	l0+8(FP),K
A	56a,I;A	64a,O;A	E,S;A	84a,E;ao:A	T,76a;A	M,V;A(V)(F*1),V;A	V,Y;u	S,V;A	V,72a;A	N,K;A(K)(F*1),K;A	H,E;u	K,V;A	V,(F)(E*1);C	4(M),E;A	E,E;A(E)(F*1),E;C	4(N),V;A	V,V;A(V)(F*1),V;C	4(H),I;A	I,I;C	8(M),D;A	D,D;C	8(N),O;A	O,O;B	O,112a;C	8(H),O;A	O,O;B	O,104a;C	12(M),O;A	O,O;B	O,96a;C	12(N),O;A	O,O;B	O,88a;C	12(H),O;A	O,O;W$16,H;W$16,N;W$16,M;W$-4,T;G	S,Y;A$0,S;A$-1,Y;BD	Y,S;A	72a,Y;G	K,Y;As	BL;Q	BL,K;u	K,S;C(S)(E*1),K;A	K,S;u	V,K;A	K,(F)(I*1);A(D)(F*1),K;B	112a,I;A(I)(F*1),I;G	V,S;As	R13B;Q	R13B,V;A	K,Y;u	V,K;G	E,S;Au	DL;Q	DL,E;u	E,K;A	K,E;u	I,K;B	104a,S;A	K,(F)(S*1);B	96a,K;A(K)(F*1),K;B	88a,S;A(S)(F*1),S;G	I,E;As	R10B;Q	R10B,I;A	K,V;u	I,K;G	Y,E;Au	DL;Q	DL,E;u	E,K;A	K,E;u	S,K;A	K,(F)(O*1);G	S,E;As	BL;Q	BL,K;G	V,E;Au	DL;Q	DL,E;W	K,E;G	T,$4;AH	an;A	76a,K;G	K,$4;R	ap;A	60a,H;L	H,H;A	64a,D
A	l0+8(FP),K
A	56a,I;A	52a,O;A	E,S;A	84a,E;U	ac;ap:A	64a,D
A	l0+8(FP),K
A	56a,I;A	52a,O;A	E,S;A	84a,E;U	a7

TEXT ·Fn17598(SB),$128-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
C	12(K),E;d	32(D),E;A(E),E;A	F,K;A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn17591(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ad;L	D,D;R	a0;A$32,D;A$172,F;U	ae;a0:B	32(E),F;A	D,H;A(H)(F*1),M;L	M,M;AI	a1;A$1,D;U	af;a1:A	D,92a;B	H,104a;Z	K,K;U	a3;a2:A	92a,D;A	E,K
B	m+0(FP),E
a3:A	K,80a;L	K,K;AQ	a4;Z	M,M;U	a6;a4:A(F)(H*1),M;G	M,K;AI	a5;Z	M,M;U	a6;a5:C	4(D),M;A(F)(M*1),M;C(M)(K*4),M;A	M,M;A(F)(M*1),M;a6:C	4(M),H;W$8,M;A(F)(M*1),K;A	K,88a;A(F)(H*1),F;A	F,60a;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;C	1(D),M
B	m+0(FP),D
A	88a,K;A$44,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn37984(SB);J 24a,D;L	D,D;c	a8;C	1(D),E;A	88a,H;G	D,H;c	a7
B	m+0(FP),N
B	32(N),T;A	E,E;Q(T)(E*1),E;L	E,E;c	aa;A	D,F;U	ah;a7:A	60a,D;Z	F,F;U	a9;a8:A	88a,E;A	60a,D;Z	F,F;a9:A	F,56a;A	E,K;A	60a,F;A	D,M
B	m+0(FP),D
B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn19068(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ad;A	D,96a;B	E,D;A	56a,K;A$9132623,F;A$99,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;A	96a,F;L	F,F;c	ac;B	32(D),F;A	80a,E;r	E;B	104a,H;A(H)(F*1),M;G	M,E;AI	a2;U	ab;aa:B	N,E;A$38,D;A$171,F;U	ae;ab:A$1,D;U	af;ac:B	D,E;A$38,D;A$171,F;U	ae;ad:Z	D,D
A D,r0+16(FP)
l
ae:A	F,68a;A	D,64a;B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;A$9132623,K;A	64a,F;A$8499680,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;A$13,K;A	68a,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
G	40(E),$0;R	ad;Z	D,D;af:
A D,r0+16(FP)
l
ag:A	E,D;ah:C	1(D),E;A	E,I;d	T,I;f(I),I;G	I,$127;Ad	ai;B	·_consts+1368(SB),O;C(O)(I*2),I;A	I,I;s(I)(T*1),I;AK$3,I;Au	R10B;Q	R10B,I;U	aj;ai:Z	I,I;aj:L	I,I;R	ag;A	F,I;u	H,F;U	al;ak:AD	F;r	H;al:A	H,O;d	T,O;f(O),O;G	O,$127;Ad	am;B	·_consts+1368(SB),S;C(S)(O*2),O;A	O,O;s(O)(T*1),O;AK$3,O;Au	R11B;Q	R11B,O;U	an;am:Z	O,O;an:L	O,O;R	ak;U	ap;ao:AD	F;ap:AD	I;A	I,O;d	T,O;f(O),O;G	O,$127;Ad	aq;B	·_consts+1368(SB),S;C(S)(O*2),O;A	O,O;s(O)(T*1),O;AK$3,O;Au	R11B;Q	R11B,O;U	ar;aq:Z	O,O;ar:L	O,O;c	as;G	H,I;R	ao;B	N,E;A$38,D;A$171,F;U	ae;as:A	E,100a;A	H,76a;A	F,84a;C	1(F),K;B	N,D;A$9132623,F;A$90,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18826(SB);J 24a,D
B	m+0(FP),E
B	32(E),H;G	40(E),$0;R	ad;L	D,D;c	au;A	84a,M;L	M,M;c	at;A	D,72a;B	H,112a;A	D,K;A	76a,F;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	72a,D
B	m+0(FP),E
B	112a,H;A	84a,M;at:C(M)(D*1),N;A	N,N;v$0,(H)(N*1);A	100a,E;A	D,F;U	a9;au:A$38,D;A$171,F;U	ae

TEXT ·Fn17831(SB),$128-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),E;A	96(D),H;A	E,M;u	H,E;G	E,$65536;AQ	a0;P Hp0(SB);U	b0;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),E;C-32(M),H;A	H,80(D);C	40(K),H;A(H)(E*1),H;A	H,84a;L	F,F;c	a1;Z	E,E;U	a2;a1:C	104(K),F;A(F)(E*1),K;B D,(g);A K,8a;P ·gcasmFwdFn17281(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	an;L	D,D;c	ai;A	D,F;A	F,E
B	m+0(FP),D
a2:A	F,104a;A	E,100a;A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn17286(SB)
B	m+0(FP),D
G	40(D),$0;R	an;A	104a,K;B D,(g);A K,8a;P ·gcasmFwdFn17288(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	an;A	D,92a;B	F,D;A	104a,K;B D,(g);A K,8a;P ·gcasmFwdFn17288(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	an;A	D,80a;B	F,D;A	104a,K;B D,(g);A K,8a;P ·gcasmFwdFn17288(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	an;A	D,76a;B	F,D;A	104a,K;B D,(g);A K,8a;P ·gcasmFwdFn17288(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	an;A	D,88a;B	F,D;A	104a,K;B D,(g);A K,8a;P ·gcasmFwdFn17288(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	an;B	32(F),N;L	D,D;R	a3;B	F,D;A	104a,F;Z	E,E;A	100a,K;U	aj;a3:
A	l0+8(FP),K
C	68(K),T;A	K,I;A(I)(N*1),O;W$148,O;A(O)(N*1),O;A(T)(N*1),M;L	O,O;c	a5;B	64(F),N;J	O,T;k	N,T;AC	az;B	56(F),N;y$4,T;B(T)(N*1),D;B	8(T)(N*1),E;B	Ty6(SB),N;k	D,N;R	ay;B	I,112a;B(E),N;B	F,D;A	92a,F;A	104a,H;j$-40;P	N;j$40
B	m+0(FP),N
G	40(N),$0;R	an;B	32(N),T;L	D,D;R	a4;B	N,D;A	104a,F;B	T,N;Z	E,E;A	100a,K;U	aj;a4:
A	l0+8(FP),K
C	72(K),I;B	112a,O;A(O)(T*1),O;W$148,O;d	T,O;J(O),O;B	64(N),S;A(I)(T*1),M;k	S,O;AC	ax;B	56(N),T;y$4,O;B(O)(T*1),D;B	8(O)(T*1),E;B	Ty6(SB),T;k	D,T;R	aw;B(E),T;B	N,D;A	80a,F;A	104a,H;j$-40;P	T;j$40
B	m+0(FP),N
G	40(N),$0;R	an;B	32(N),E;L	D,D;R	a8;B	N,D;A	104a,F;B	E,N;Z	E,E;A	100a,K;U	aj;a5:B	F,D;A	92a,K;A	M,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn17312(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	an;B	32(E),H;L	D,D;R	a6;B	E,D;A	104a,F;B	H,N;Z	E,E;A	100a,K;U	aj;a6:
A	l0+8(FP),M
W$72,M;A(M)(H*1),F;B	E,D;A	80a,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn17312(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	an;B	32(E),N;L	D,D;R	a7;B	E,D;A	104a,F;Z	E,E;A	100a,K;U	aj;a7:B	N,E
B	m+0(FP),N
a8:A	92a,F;C	4(F),T;A(T)(E*1),I;A	80a,O;C	4(O),S;A(S)(E*1),S;L	I,I;R	a9;L	S,S;R	ah;B	N,D;A	104a,F;B	E,N;Z	E,E;A	100a,K;U	aj;a9:L	S,S;c	ah;A	T,108a;B	N,D;A	76a,K;A	84a,M;A	104a,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17360(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	an;L	D,D;R	aa;B	32(E),N;B	E,D;A	104a,F;Z	E,E;A	100a,K;U	aj;aa:B	E,D;A	88a,K;A	76a,F;A	92a,M;A	84a,H;A	104a,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn17359(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	an;L	D,D;R	ab;B	32(E),N;B	E,D;A	104a,F;Z	E,E;A	100a,K;U	aj;ab:B	E,D;A	76a,K;A	88a,F;A$2,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17387(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	an;L	D,D;R	ac;B	32(E),N;B	E,D;A	104a,F;Z	E,E;A	100a,K;U	aj;ac:B	E,D;A	88a,K;A	80a,F;A	84a,M;A	104a,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17360(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	an;L	D,D;R	ad;B	32(E),N;B	E,D;A	104a,F;Z	E,E;A	100a,K;U	aj;ad:B	E,D;A	88a,K;A$27,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn17399(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	an;L	D,D;R	ae;B	32(E),N;B	E,D;A	104a,F;Z	E,E;A	100a,K;U	aj;ae:B	E,D;A	92a,K;A	76a,F;A	88a,M;A	84a,H;A	104a,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn17353(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	an;B	32(E),F;L	D,D;R	af;B	E,D;B	F,N;Z	E,E;A	100a,K;A	104a,F;U	aj;af:A	108a,H;A(H)(F*1),H;L	H,H;R	ag;B	E,D;B	F,N;Z	E,E;A	100a,K;A	104a,F;U	aj;ag:B	E,N;B	F,E;ah:B	N,D;A	104a,F;B	E,N;A$1,E;A	100a,K;U	aj;ai:B	F,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	an;A$9127565,K;A$261,F;A$8494948,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	an;A$16,K;A$524291,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	an;B	32(D),N;Z	F,F;Z	E,E;Z	K,K;aj:A	E,96a;L	F,F;c	ao;C	36(F),H;A(N)(H*1),M;L	M,M;R	am;C	24(F),H;A(N)(H*1),M;C-1(M),T;A	T,(N)(H*1);C	32(F),H;A(N)(H*1),T;C	20(F),I;A(N)(I*1),I;C(I)(M*4),M;C-4(M),M;A	M,M;A(N)(M*1),M;G	M,T;AH	ap;C	12(F),I;A(N)(I*1),O;A	T,S;u	M,T;A	O,V;u	T,O;A	O,(N)(I*1);C-1(V),I;q$15,I;AK$0,T;AH	al;AD	T;L	I,I;c	ak;AD	I;U	al;ak:C	4(F),O;A(N)(O*1),V;W$320,V;A(N)(V*1),V;A	V,(N)(O*1);A$15,I;al:C	1(M),O;G	S,O;R	ar;U	ap;am:C-1(M),F;A	F,(N)(H*1);U	ao;an:Z	D,D
A D,r0+16(FP)
l
ao:B D,(g);A K,8a;P ·gcasmFwdFn17285(SB)
B	m+0(FP),F
G	40(F),$0;R	an;W$32,80(F);A	96a,D
A D,r0+16(FP)
l
ap:W$40,F;A$0,(N)(F*1);A	M,(N)(H*1);U	ao;aq:W$-2,T;ar:L	I,I;R	as;C	4(F),I;A(N)(I*1),O;W$320,O;A(N)(O*1),O;A	O,(N)(I*1);A$15,I;U	at;as:AD	I;at:L	I,I;c	au;AD	I;U	av;au:C	4(F),O;A(N)(O*1),S;W$320,S;A(N)(S*1),S;A	S,(N)(O*1);A$15,I;av:G	T,$2;R	aq;U	ap;aw:B	T,K;B	Ty1(SB),F;P	Tsig(SB);ax:P	Tbnd(SB);ay:B	N,K;B	Ty1(SB),F;P	Tsig(SB);az:P	Tbnd(SB);b0:U	b0

TEXT ·Fn18308(SB),$144-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	F,H;B	H,128a;A(E)(H*1),N;C	40(F),T;A	T,124a;A	K,I;W(E)(T*1),N;A	N,(E)(I*1);C	4(K),N;C	48(F),I;C	8(K),O;C	12(F),S;C	52(F),V;C	12(K),Y;C	56(F),M;C	16(K),D;C	60(F),H;A	H,120a;C	20(K),T;A	T,116a;C	24(F),T;A	T,112a;C	64(F),T;A	T,108a;C	24(K),T;A	T,104a;C	28(F),T;A	T,100a;C	68(F),T;A	T,96a;C	28(K),T;A	T,92a;C	32(F),T;A	T,88a;C	32(K),T;A	T,84a;C	36(F),T;A	T,80a;C	76(F),T;A	T,76a;C	36(K),T;A	T,72a;C	40(K),T;A	T,68a;C	44(F),T;C	4(F),H;A	H,64a;A(H)(E*1),H;W(E)(T*1),H;A	H,(E)(N*1);C	44(K),H;C	8(F),N;A	N,60a;A(E)(N*1),N;W(E)(I*1),N;A	N,(E)(O*1);A(E)(S*1),N;W(E)(V*1),N;A	N,(E)(Y*1);C	48(K),N;C	52(K),O;C	16(F),Y;A	Y,56a;A(E)(Y*1),Y;W(E)(M*1),Y;A	Y,(E)(D*1);C	56(K),Y;A	Y,52a;C	20(F),D;A	D,48a;A(E)(D*1),D;A	120a,Y;W(E)(Y*1),D;A	116a,Y;A	D,(E)(Y*1);A	112a,Y;A(E)(Y*1),D;A	108a,Y;W(E)(Y*1),D;A	104a,Y;A	D,(E)(Y*1);A	100a,Y;A(E)(Y*1),D;A	96a,Y;W(E)(Y*1),D;A	92a,Y;A	D,(E)(Y*1);A	88a,Y;A(E)(Y*1),D;C	60(K),Y;A	Y,116a;C	64(K),Y;A	Y,104a;W$68,K;W$72,F;W(E)(F*1),D;A	84a,Y;A	D,(E)(Y*1);A	80a,Y;A(E)(Y*1),D;A	76a,Y;W(E)(Y*1),D;A	72a,Y;A	D,(E)(Y*1);A	124a,Y;A(E)(Y*1),Y;A	O,D;B	128a,O;u(E)(O*1),Y;A	68a,O;A	Y,(E)(O*1);A(E)(T*1),T;A	64a,O;u(E)(O*1),T;A	T,(E)(H*1);A(E)(I*1),H;A	60a,T;u(E)(T*1),H;A	H,(E)(N*1);A(E)(V*1),H;u(E)(S*1),H;A	H,(E)(D*1);A(E)(M*1),H;A	56a,N;u(E)(N*1),H;A	52a,N;A	H,(E)(N*1);A	120a,H;A(E)(H*1),H;A	48a,N;u(E)(N*1),H;A	116a,N;A	H,(E)(N*1);A	108a,H;A(E)(H*1),H;A	112a,N;u(E)(N*1),H;A	104a,N;A	H,(E)(N*1);A	96a,H;A(E)(H*1),H;A	100a,N;u(E)(N*1),H;A	H,(E)(K*1);A(E)(F*1),H
A	l0+8(FP),K
C	72(K),N;A	88a,T;u(E)(T*1),H;A	H,(E)(N*1);A	76a,H;A(E)(H*1),H;C	76(K),N;A	80a,T;u(E)(T*1),H;A	H,(E)(N*1)
A	l1+12(FP),F
C	80(F),H;B(E)(H*1),H;C	88(F),N;B(E)(N*1),N;C	96(F),T;B(E)(T*1),T;C	104(F),I;B(E)(I*1),I;C	112(F),O;B(E)(O*1),O;C	112(K),S;B	O,(E)(S*1);C	104(K),O;B	I,(E)(O*1);C	96(K),I;B	T,(E)(I*1);C	88(K),T;B	N,(E)(T*1);C	80(K),N;B	H,(E)(N*1);W$120,K;W$120,F
B	m+0(FP),D
A$24213184,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18302(SB)
l

TEXT ·Fn18743(SB),$104-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),M;A	96(D),H;A	M,N;u	H,N;G	N,$65536;AQ	a0;P Hp0(SB);U	ay;a0:B	32(D),H;C-16(M),N;A	N,80(D);C	4(F),N;A(N)(H*1),N;G	N,$1;A$1,T;A	N,I;CMOVLLS	T,N;L	I,I;A$22,T;AM	I,T;G	N,T;AO	a1;A$1,F;U	ad;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,56a;A	T,72a;A$1,E;U	a3;a2:B	32(D),I;r	N
A	l1+12(FP),F
A	l0+8(FP),K
A	56a,M;A	H,E;B	I,H;a3:A	N,84a;A	E,64a;C-8(M),I;A$0,(H)(I*1);C	80(K),O;A(O)(H*1),O;L	O,O;R	a4;Z	O,O;U	a5;a4:C	108(K),S;B	64(D),V;J	O,O;A(S)(H*1),H;k	V,O;AC	ax;B	56(D),S;y$4,O;B(O)(S*1),V;B	8(O)(S*1),O;B	Ty2(SB),S;k	V,S;R	aw;A	I,92a;B(O),T;W$-8,M;A	H,K;A	N,F;B	O,E;j$-24;P	T;j$24
B	m+0(FP),H
G	40(H),$0;R	ac;B	32(H),M
A	l1+12(FP),F
A	64a,E
A	l0+8(FP),K
A	84a,N;A	72a,T;A	92a,I;B	M,H;A	D,O
B	m+0(FP),D
A	56a,M;a5:C-4(M),S;C	28(F),V;C	12(F),Y;d	H,Y;A(H)(I*1),I;A$0,(H)(S*1);J(Y),Y;B	64(D),T;A(V)(H*1),H;k	T,Y;AC	av;B	56(D),T;y$4,Y;B(Y)(T*1),E;B	8(Y)(T*1),T;B	Ty4(SB),Y;k	E,Y;R	au;A	I,76a;A	S,92a;A	V,88a;A	O,80a;B(T),M;A	I,K;A	H,F;B	T,E;j$-24;P	M;j$24
B	m+0(FP),H
G	40(H),$0;R	ac;L	D,D;c	ab;B	32(H),T
A	l1+12(FP),I
C	8(I),O;A(O)(T*1),O;L	O,O;R	a6;A	92a,O;A$1,(T)(O*1);U	a7;a6:B	64(H),S;J	O,O;A	88a,V;A(V)(T*1),T;k	S,O;AC	at;B	56(H),S;y$4,O;B(O)(S*1),D;B	8(O)(S*1),E;B	Ty7(SB),K;k	D,K;R	as;B(E),I;A	56a,N;W$-4,N;B	H,D
A	l0+8(FP),K
A	84a,F;A	76a,M;A	T,H;j$-24;P	I;j$24
B	m+0(FP),T
G	40(T),$0;R	ac;B	32(T),I;L	D,D;c	an;A	92a,O;A(O)(I*1),S;L	S,S;c	a8;B	T,H;B	I,T
A	l1+12(FP),I
a7:A	80a,S;L	S,S;c	ak;A	S,V;A(T)(V*1),V;L	V,V;c	ak;A	S,D;U	aj;a8:A$1,D;a9:A	D,(I)(O*1);aa:
A	l1+12(FP),H
C	20(H),M;d	I,M;J(M),M;B	64(T),N;A	88a,S;A(I)(S*1),K;k	N,M;AC	ah;B	56(T),N;y$4,M;B(M)(N*1),D;B	8(M)(N*1),E;B	Ty3(SB),M;k	D,M;R	ag;B(E),F;B	T,D;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ac;B	32(D),E;A	92a,H;A(H)(E*1),E;A	E,60a
A	l0+8(FP),K
A	84a,F;A	80a,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18981(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;A	60a,H;L	H,H;Ah	af;A$0,H;A	64a,N;AM	N,H;A	84a,N;A	72a,T;G	N,T;R	a2;U	ae;ab:B	H,D
A	l0+8(FP),K
A	84a,F;A	80a,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18981(SB)
B	m+0(FP),E
G	40(E),$0;R	ac;B	E,D;A	56a,M;Z	F,F;U	ad;ac:Z	D,D
A D,r0+16(FP)
l
ad:A	M,80(D);A	F,D
A D,r0+16(FP)
l
ae:A	56a,M;A	H,F;U	ad;af:A	56a,M;Z	F,F;U	ad;ag:B	M,K;B	Ty1(SB),F;P	Tsig(SB);ah:P	Tbnd(SB);ai:A	80a,D
B	m+0(FP),H
A	92a,O;A	I,S
A	l1+12(FP),I
aj:C	16(I),N;d	T,N;J(N),N;B	64(H),V;A	88a,Y;A(T)(Y*1),T;k	V,N;AC	ar;B	56(H),V;y$4,N;B(N)(V*1),F;B	8(N)(V*1),E;B	Ty8(SB),K;k	F,K;R	aq;A	S,68a;B(E),N;B	H,D
A	l0+8(FP),K
A	S,F;A	76a,M;A	T,H;j$-24;P	N;j$24
B	m+0(FP),D
G	40(D),$0;R	ac;B	32(D),T;A	68a,I;W$16,I;A	I,O;A(O)(T*1),O;L	O,O;R	ai;B	D,H
A	l1+12(FP),I
A	92a,O;A	80a,S;ak:C	24(I),V;A(V)(T*1),V;L	V,V;R	al;B	T,I;A$1,D;B	H,T;U	a9;al:B	64(H),Y;J	V,V;A	88a,S;A(T)(S*1),T;k	Y,V;AC	ap;B	56(H),Y;y$4,V;B(V)(Y*1),F;B	8(V)(Y*1),E;B	Ty7(SB),K;k	F,K;R	ao;B(E),I;A	56a,N;W$-4,N;B	H,D
A	l0+8(FP),K
A	84a,F;A	76a,M;A	T,H;j$-24;P	I;j$24
B	m+0(FP),T
G	40(T),$0;R	ac;B	32(T),H;L	D,D;c	am;A	92a,O;B	H,I;U	aa;am:B	H,I;an:A	92a,O;A$-1,D;U	a9;ao:B	F,D;B	Ty1(SB),F;P	Tsig(SB);ap:P	Tbnd(SB);aq:B	F,D;B	Ty1(SB),F;P	Tsig(SB);ar:P	Tbnd(SB);as:B	Ty1(SB),F;P	Tsig(SB);at:P	Tbnd(SB);au:B	E,D;B	Y,K;B	Ty1(SB),F;P	Tsig(SB);av:P	Tbnd(SB);aw:B	V,D;B	S,K;B	Ty1(SB),F;P	Tsig(SB);ax:P	Tbnd(SB);ay:U	ay

TEXT ·Fn18784(SB),$104-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
A	80(D),F;A	F,88a;W$-48,F;A	F,72a;A	F,80(D);B D,(g);A K,8a;P ·gcasmFwdFn18740(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aa;L	D,D;c	a9
A	l1+12(FP),I
G	I,$18;AH	a8;B	32(F),O;A	D,S;A(S)(O*1),S;L	S,S;c	a7;A	S,S;A(S)(O*1),S;G	S,$1;R	a6
A	l3+20(FP),M
C	4(M),S;A$0,(O)(S*1);A	M,V
A	l0+8(FP),Y
A	Y,(O)(V*1);C(D)(I*4),V;C	4(V),V;A	V,V;A(V)(O*1),V;L	V,V;R	a0;A$-1,V;U	a1;a0:A	V,V;A(V)(O*1),V;a1:A	S,92a;A	V,84a;L	V,V;AI	a2;A$0,K;U	ai;a2:G	V,$10;AH	a3;A	72a,E;U	a5;a3:A	D,64a;B	F,D;A	V,K;A$4,F;A$9134398,M;A$242,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn18720(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),I;L	D,D;R	a4;A	84a,S;L	S,S;B	E,F
A	l3+20(FP),M
A	92a,S;A	84a,V;A$0,K;B	I,O;U	ai;a4:B	E,F
A	l3+20(FP),M
A	92a,S;A	84a,V;B	I,O;A	D,E;A	64a,D
A	l1+12(FP),I
a5:A	E,K;Z	H,H;U	ad;a6:Z	D,D;U	ab;a7:Z	D,D;U	ab;a8:B	F,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;A$9134398,K;A$37,F;A$8809639,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;A$15,K;A$524550,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
G	40(E),$0;R	aa;B	E,F;Z	D,D;U	ab;a9:Z	D,D;U	ab;aa:Z	D,D
A D,r0+24(FP)
l
ab:A	88a,E;A	E,80(F)
A D,r0+24(FP)
l
ac:W$4,E;A	Y,H;ad:C(D)(I*4),Y;C	4(Y),Y;A	Y,Y;A(O)(Y*1),Y;L	Y,Y;R	ae;Z	Y,Y;U	ah;ae:L	H,H;AQ	af;Z	Y,Y;U	ah;af:A	Y,N;A(O)(N*1),N;G	N,H;AI	ag;Z	Y,Y;U	ah;ag:W$4,Y;A(O)(Y*1),Y;C(Y)(H*4),Y;A	Y,Y;A(O)(Y*1),Y;ah:A	E,N;A	Y,(O)(N*1);C	1(H),Y;G	V,Y;R	ac;L	V,V;ai:SETLE	R10B;Q	R10B,I;AB	K,I;L	I,I;c	aj;L	V,V;AO	ak;A	K,76a;A	K,D;Z	E,E;U	an;aj:Z	D,D;U	ab;ak:A	72a,E;G	K,E;R	al;A$1,D;U	ab;al:B	F,D;A$9134398,F;A$259,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
G	40(E),$0;R	aa;B	E,F;A$1,D;U	ab;am:W$4,K;A	I,E;an:A	K,I;A(I)(O*1),I;L	I,I;c	at;C	12(I),Y;A(Y)(O*1),Y;L	Y,Y;c	at;A(O)(S*1),H;L	H,H;R	ao;Z	H,H;U	as;ao:A	H,N;A(O)(N*1),N;G	N,E;AI	ap;Z	H,H;U	as;ap:L	E,E;AQ	aq;Z	H,H;U	as;aq:G	N,E;AI	ar;Z	H,H;U	as;ar:W$4,H;A(H)(O*1),H;C(H)(E*4),H;A	H,H;A(H)(O*1),H;as:A	I,N;W$4,I;B	64(F),T;J	Y,Y;A(N)(O*1),N;A(I)(O*1),I;k	T,Y;AC	av;B	56(F),O;y$4,Y;B(O)(Y*1),T;B	8(O)(Y*1),O;B	Ty9(SB),Y;k	T,Y;R	au;A	K,68a;A	E,80a;B(O),S;B	F,D
A	l2+16(FP),K
A	H,F;A	E,H;A	I,T;B	O,E;j$-32;P	S;j$32
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),O;A	76a,D
B	m+0(FP),F
A	80a,E;A	68a,K
A	l3+20(FP),M
A	92a,S;A	84a,V;at:C	1(E),I;G	V,I;R	am;A	D,K;U	ak;au:B	T,D;B	Y,K;B	Ty1(SB),F;P	Tsig(SB);av:P	Tbnd(SB);Ak	D,D

TEXT ·Fn19517(SB),$96-44
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
J l5+28(FP),T
J l6+32(FP),I
A	80(D),E;A	E,60a;C-16(E),N;B	32(D),O;A	N,80(D);G	F,$3;R	ac;L	M,M;R	a0;A$1,F;U	ag;a0:
A	M,l2+16(FP)
A	T,l5+28(FP)
A	I,l6+32(FP)
C	12(K),E;A	E,76a;A(E)(O*1),E;A	E,64a;A$12,K;A$9131357,F;A$138,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18827(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;L	D,D;R	a1;B	E,D;A	60a,E;Z	F,F;U	ag;a1:A	D,68a;B	E,D
A	l2+16(FP),K
A$9131357,F;A$145,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18840(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;B	32(E),H;A	68a,N;C	4(N),T
A	l5+28(FP),F
A	F,(H)(T*1);A	N,T;B	T,80a;A	D,(H)(T*1)
A	l6+32(FP),K
L	K,K;R	a3;B	E,D
A	l2+16(FP),K
Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn19457(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;L	D,D;c	a2;B	32(E),F;U	a5;a2:Z	D,D;U	a6;a3:B	E,D;A$9131357,F;A$148,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18840(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;B	32(E),H;A	68a,N;W$8,N;A	N,72a;A	D,(H)(N*1);B	E,D
A	l2+16(FP),K
A	l5+28(FP),F
A	l6+32(FP),M
B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn19457(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;L	D,D;R	a4;Z	D,D;U	a6;a4:B	32(E),F;A	72a,H;A(H)(F*1),H;L	H,H;c	a6;a5:B	80a,H;A(F)(H*1),F;L	F,F;R	a7;a6:A	D,K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn19464(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),E;B	80a,H;A(H)(E*1),K;A$9131357,F;A$118,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),E;A	68a,H;W$8,H;A(H)(E*1),K;A$9131357,F;A$119,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A	68a,K;A$9131357,F;A$120,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
G	40(E),$0;R	ae;B	E,D;A	60a,E;Z	F,F;U	ag;a7:A	D,K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn19464(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A	64a,E;L	E,E;R	a9;B D,(g);P ·gcasmFwdFn19435(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	ae;B	32(F),E;L	D,D;c	a8;C	24(D),H;A$11966,(E)(H*1);L	D,D;a8:c	ab;A	76a,H;A	D,(E)(H*1);A	D,E;B	F,D;a9:A	E,K;A	68a,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn19448(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ae;L	D,D;AO	aa;B	E,D;A	60a,E;A$1,F;U	ag;aa:B	32(E),H;B	E,F;B	H,E;ab:B	80a,H;A(E)(H*1),K;B	F,D;A$9131357,F;A$118,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),E;A	68a,H;W$8,H;A(H)(E*1),K;A$9131357,F;A$119,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A	68a,K;A$9131357,F;A$120,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
G	40(E),$0;R	ae;B	E,D;A	60a,E;Z	F,F;U	ag;ac:G	F,$4;c	ad;Z	F,F;U	ag;ad:C-4(E),N;A	I,(O)(N*1);C-8(E),N;A	T,(O)(N*1);C-12(E),N;A	M,(O)(N*1);C-12(E),F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn19519(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;c	af;ae:Z	D,D
A D,r0+40(FP)
l
af:A	D,F;B	E,D;A	60a,E;ag:A	E,80(D);A	F,D
A D,r0+40(FP)
l

TEXT ·Fn19571(SB),$112-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),E;C	8(M),H;A(H)(E*1),N;L	N,N;c	a1;W$4,M;A(M)(E*1),M;A	M,T;Q(T)(E*1),T;L	T,T;c	a0;C	1(M),I;A$8934155,O;A$7,S;U	as;a0:A$8934155,T;Z	I,I;U	a6;a1:Z	F,F;A$124,E;A$74,K;Z	H,H;a2:A	H,48a;A	F,56a;A	E,88a;A	K,52a;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A$9132534,K;A	52a,F;A$8935339,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A$34,K;A	88a,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A	56a,F;A	48a,E;a3:A	E,68a;A	F,K;A$301,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn19451(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A	68a,K;A$12010,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn19451(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;A$-1,D;a4:
A D,r0+24(FP)
l
a5:Z	D,D
A D,r0+24(FP)
l
a6:
A	K,l0+8(FP)
A	T,T;Q(T)(E*1),E;G	I,E;R	a8;A	F,K;A	N,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn19573(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a5;L	D,D;c	a7;B	32(E),F;Z	H,H;U	an;a7:B	E,D;Z	F,F;Z	E,E;U	a3;a8:
A	F,l1+12(FP)
A	H,92a;A	M,K;A$8934300,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37990(SB);J 16a,D;L	D,D;c	a9;Z	D,D;U	a4;a9:
B	m+0(FP),D
A$24362904,K;B D,(g);A K,8a;P ·gcasmFwdFn17099(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a5;L	D,D;R	aa;A$-1,D;U	a4;aa:A	D,76a;B	32(F),E;A	92a,H;A(H)(E*1),E;B	F,D
A	l1+12(FP),K
A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn19531(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a5;L	D,D;R	ab;B	E,D;A	76a,K;B D,(g);A K,8a;P ·gcasmFwdFn19982(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A$9132534,K;A$92,F;A$8935339,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A$34,K;A$150,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;A$-1,D
A D,r0+24(FP)
l
ab:A	D,60a;A	76a,K;A	D,F;B	E,D;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn19802(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a5;A	D,84a;B	E,D
A	l1+12(FP),K
A	60a,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn19532(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),F;A	76a,K;A	K,E;A(E)(F*1),H;A	H,80a;A$0,(F)(E*1);B D,(g);A K,8a;P ·gcasmFwdFn19982(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;A	84a,E;L	E,E;R	ac;Z	F,F;A	80a,E;U	a3;ac:B	32(D),E;A	80a,H;L	H,H;R	ad;A$-1,M;U	ae;ad:A	H,M;A(E)(M*1),M;ae:L	M,M;AI	af;Z	F,F;A	H,E;U	a3;af:L	H,H;R	ag;A$-1,F;U	ah;ag:A	H,F;A(E)(F*1),F;ah:R	ai;Z	F,F;U	al;ai:C-1(F),M;L	M,M;AQ	aj;Z	F,F;U	al;aj:A	H,N;A(N)(E*1),N;G	N,M;AI	ak;Z	F,F;U	al;ak:C	4(H),M;A(M)(E*1),M;C(M)(F*4),F;C-4(F),F;A	F,F;A(F)(E*1),F;al:W$8,F;A(F)(E*1),F;L	F,F;c	am;Z	F,F;A$161,E;A$108,K;U	a2;am:B	E,F;Z	D,D
B	m+0(FP),E
an:
A	l0+8(FP),M
A	M,M;A(F)(M*1),F;L	F,F;c	ao;A	D,F;A$160,E;A$115,K
B	m+0(FP),D
U	a2;ao:B	M,96a;A	H,64a;A	D,72a;B	E,D;A$24350660,K;B D,(g);A K,8a;P ·gcasmFwdFn17099(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a5;B	32(F),E;B	96a,H;A	D,(E)(H*1);L	D,D;R	ap;B	F,D;A	72a,F;A	64a,E;U	a3;ap:A	72a,F;L	F,F;c	aq;C	4(D),K;A	F,(E)(K*1);A	D,F;A$0,(E)(F*1);A$1,D
A D,r0+24(FP)
l
aq:C	4(D),F;A	64a,K;A	K,(E)(F*1);A	D,F;A$1,(E)(F*1);A$1,D
A D,r0+24(FP)
l
ar:r	I;AD	S;as:A	O,V;Q(V)(E*1),V;G	T,V;R	at;L	V,V;c	at;L	S,S;c	at;A	I,T;Q(T)(E*1),T;r	O;L	T,T;R	ar;Z	T,T;at:A	T,I;A	O,T;U	a6

TEXT ·Fn19887(SB),$80-36
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
B	32(D),E;C	4(H),T;A(T)(E*1),T;L	T,T;c	a0;A	H,I;A(I)(E*1),E;G	E,T;AH	aj;a0:
B	D,m+0(FP)
A$12,K;A$9132048,F;A$70,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18827(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ai;L	D,D;c	aj;A	D,64a;B	32(E),H;C	4(D),M
A	l2+16(FP),N
A	N,(H)(M*1);A	D,M
A	l1+12(FP),F
A	F,(H)(M*1)
A	l0+8(FP),M
L	M,M;c	a5;W$4,F;A(F)(H*1),K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn19065(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ai;B	32(F),E;G	D,$746;R	a2
A	l0+8(FP),H
C	8(H),N;A(E)(N*1),T;L	T,T;c	a1;B	F,D;A	64a,K;U	ah;a1:A	64a,D;A	D,(E)(N*1)
A	l1+12(FP),F
A	H,M
A	l2+16(FP),N
B	E,H
B	m+0(FP),E
U	a5;a2:
A	l0+8(FP),H
C	4(H),M;A(E)(M*1),E;L	E,E;R	a4;A	M,68a;B	F,D;A$12231,K;B D,(g);A K,8a;P ·gcasmFwdFn19438(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ai;B	32(F),E;L	D,D;c	a3;C	20(D),H;A$12232,(E)(H*1);L	D,D;a3:A	68a,H;A	D,(E)(H*1);c	ag;A	D,E;a4:B	F,D;A	E,K;A	64a,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn19448(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ai;L	D,D;c	af;B	32(E),H;A	64a,D
A	l1+12(FP),F
A	l0+8(FP),M
A	l2+16(FP),N
a5:
A	l4+24(FP),T
L	T,T;c	a8
A	l3+20(FP),T
C	16(T),I;A(H)(I*1),H;L	H,H;R	a7;A	I,68a;B	E,D;B D,(g);P ·gcasmFwdFn19435(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	ai;B	32(F),E;L	D,D;c	a6;C	24(D),H;A$12233,(E)(H*1);L	D,D;a6:A	68a,H;A	D,(E)(H*1);c	ab
A	l1+12(FP),F
B	m+0(FP),E
A	D,H;a7:B	E,D;A	H,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn19448(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ai;L	D,D;c	aa;B	32(E),H;A	64a,D
A	l2+16(FP),N
a8:
A	l3+20(FP),F
A	F,F;r(H)(F*1);L	N,N;R	a9
A D,r0+32(FP)
l
a9:C	8(N),F;r(H)(F*1)
A D,r0+32(FP)
l
aa:A$103,D;U	ac;ab:B	F,E;A$99,D;ac:A	D,60a;B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ai;A$9132048,K;A	60a,F;A$8968310,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ai;A$34,K;A$524303,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	ai
A	l0+8(FP),E
L	E,E;R	ad;A	64a,K;U	ah;ad:B	32(D),H;C	8(E),N;A(H)(N*1),T;A	64a,K;G	T,K;R	ae;A$0,(H)(N*1);U	ah;ae:W$4,E;A(H)(E*1),E;L	E,E;c	ah;A	E,N;A(N)(H*1),T;L	T,T;c	ah;C-1(T),I;A	I,(H)(N*1);W$8,E;A(E)(H*1),N;L	N,N;SETNE	R8B;Q	R8B,N;G	T,$3;SETLT	R9B;Q	R9B,T;AB	T,N;A	N,(H)(E*1);U	ah;af:B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ai;A$9132048,K;A$89,F;A$8968310,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ai;A$34,K;A$524303,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	ai;A	64a,K;U	ah;ag:B	F,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ai;A$9132048,K;A$85,F;A$8968310,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ai;A$34,K;A$524299,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	ai;A	64a,K;ah:A$9132048,F;A$129,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
G	40(E),$0;c	aj;ai:Z	D,D
A D,r0+32(FP)
l
aj:Z	D,D
A D,r0+32(FP)
l

TEXT ·Fn19898(SB),$96-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
A	80(D),E;A	96(D),N;A	E,T;u	N,E;G	E,$65536;AQ	a0;P Hp0(SB);U	aw;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	T,84a;C-128(T),E;B	32(D),N;A	E,80(D);L	F,F;R	a4;L	M,M;R	a1;A$-1,E;U	a2;a1:A	M,E;A(N)(E*1),E;a2:L	E,E;AI	a3;A$1,F;U	aa;a3:
A	M,l2+16(FP)
L	M,M;A$0,F;U	ao;a4:
A	F,l1+12(FP)
A	E,72a;A	F,E;A(E)(N*1),M;C-64(T),K;A	K,80a;A$50,F;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn19064(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	ab;Z	K,K;A	80a,F;A	K,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18003(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ab;L	D,D;R	a5;B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;A$9118491,K;A$319,F;A$9017014,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;A$39,K;A$119,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;Z	K,K;B D,(g);A K,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;B	F,D;A	84a,T;A$-1,F;U	aa;a5:A	D,76a;A	D,K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn18082(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ab;L	D,D;AO	a9;B	32(F),E
A	l1+12(FP),N
C	8(N),T;A(T)(E*1),T;G	T,D;c	a6;Z	D,D;U	am;a6:C	24(N),T;A(T)(E*1),T;G	T,D;c	a7;Z	D,D;U	am;a7:A	D,68a
A	l0+8(FP),N
W$40,N;A(N)(E*1),K;B	F,D;A	76a,F;A	72a,M;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn19957(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ab;L	D,D;c	a8;B	32(E),H
A	l1+12(FP),N
C	16(N),T;A(T)(H*1),T;A	72a,M;A	68a,D;A	M,F;A	D,K;U	ad;a8:B	E,D;A	76a,K;B D,(g);A K,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;B	F,D;A	84a,T;A$-1,F;U	aa;a9:B	F,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;A$9118491,K;A$325,F;A$9017014,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;A$39,K;A$107,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;A	76a,K;B D,(g);A K,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;B	F,D;A	84a,T;A$-1,F;aa:A	T,80(D);A	F,D
A D,r0+24(FP)
l
ab:Z	D,D
A D,r0+24(FP)
l
ac:AD	D;r	M;r	T;ad:A	M,I;Q(I)(H*1),I;A	T,O;Q(O)(H*1),O;G	O,I;R	ae;G	D,$1;R	ac;Z	I,I;U	af;ae:u	O,I;af:L	I,I;c	ag;B	E,F;Z	D,D;U	am;ag:B	E,D
A	l0+8(FP),K
A	F,M;A	76a,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn19955(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ab;L	D,D;c	ah;B	32(E),F
A	l1+12(FP),H
W$32,H;A(H)(F*1),H;A	72a,M;A	68a,D;U	aj;ah:B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;A$9118491,K;A$340,F;A$9017014,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;A$39,K;A$102,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;A	76a,K;B D,(g);A K,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;B	F,D;A	84a,T;A$-1,F;U	aa;ai:AD	D;r	M;r	H;aj:A	M,N;Q(N)(F*1),N;A	H,T;Q(T)(F*1),T;G	T,N;R	ak;G	D,$1;R	ai;Z	N,N;U	al;ak:u	T,N;al:L	N,N;Aj	CL;Q	CL,F;A	F,D;B	E,F;am:A	D,60a;B	F,D;A	76a,K;B D,(g);A K,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;B	F,D;A	84a,T;A	60a,F;U	aa;an:L	N,N;B	E,D
A	l0+8(FP),K
A	N,M;A	84a,T;A	I,F;B	H,N;ao:A	F,64a;R	ap;Z	E,E;U	as;ap:L	F,F;AQ	aq;Z	E,E;U	as;aq:A	M,E;A(N)(E*1),E;G	E,F;AI	ar;Z	E,E;U	as;ar:C	4(M),E;A(N)(E*1),E;C(E)(F*4),E;A	E,E;A(N)(E*1),E;as:A	E,E;A(N)(E*1),F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·Fn19898(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ab;L	D,D;AO	av;B	32(E),H
A	l2+16(FP),N
L	N,N;R	at;A$-1,T;U	au;at:A	N,T;A(T)(H*1),T;au:A	64a,I;r	I;G	T,I;AI	an;B	E,D;A	84a,T;A$1,F;U	aa;av:A	84a,T;A	D,F;B	E,D;U	aa;aw:U	aw

TEXT ·Fn20654(SB),$16-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	8(F),H;A	80(D),M;A	M,4a;A(H)(E*1),N;Z	D,D;U	a1;a0:W$16,D
A	l1+12(FP),F
A	4a,M;a1:G	N,$10;AE	a2;W$-10,N;A	N,(E)(H*1);A	F,T;A(T)(E*1),I;C	10(I),O;A	O,(E)(T*1);C	8(I),T;s(E)(T*1),T;C	4(I),O;A(O)(E*1),O;A	I,I;A(I)(E*1),I;A	I,S;q$1048575,I;C-524288(I),V;At	V;A	V,Y;Al$31,V;A	V,0a;W$-4,M;Az	V;C(K)(D*1),F;A	F,F;q	V,Y;W$-8904705,I;At	I;A	0a,V;q	V,I;AB	Y,I;A	I,(E)(F*1);A	O,F;AF$12,O;q$1044480,O;AJ$20,S;AB	O,S;C-524288(S),I;At	I;A	I,O;Al$31,I;A	I,V;Az	I;C(K)(D*1),Y;C	4(Y),Y;A	Y,Y;q	I,O;C-8904705(S),I;At	I;q	V,I;AB	O,I;A	I,(E)(Y*1);A	F,I;AJ$8,F;q$1048575,F;C-524288(F),O;At	O;A	O,S;Al$31,O;A	O,V;Az	O;C(K)(D*1),Y;C	8(Y),Y;A	Y,Y;q	O,S;W$-8904705,F;At	F;q	V,F;AB	S,F;A	F,(E)(Y*1);AF$4,T;AJ$28,I;AB	T,I;C-524288(I),F;At	F;A	F,T;Al$31,F;A	F,O;Az	F;A	F,(E)(M*1);C(K)(D*1),M;C	12(M),M;A	M,M;q	F,T;C-8904705(I),F;At	F;q	O,F;AB	T,F;A	F,(E)(M*1);G	D,$1008;R	a0;A$1,D;U	a3;a2:Z	D,D;a3:
A D,r0+16(FP)
l

TEXT ·Fn2139(SB),$112-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),F;C	28(K),E;A(E)(F*1),E;L	E,E;c	a0;B D,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),F
G	40(F),$0;R	a1
l
a0:C	16(K),E;A	E,84a;A(E)(F*1),E;W$-8,E;A	E,E;A(E)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn1973(SB)
B	m+0(FP),D
G	40(D),$0;R	a1;B	32(D),E;A	84a,H;A(H)(E*1),H;W$-8,H;A	H,H;A(E)(H*1),H;A(H)(E*1),H;A	80(D),N;C-32(N),T;A	T,80(D);A	H,I;C	12(H),O;A(O)(E*1),S;C	8(H),V;A(V)(E*1),Y;A(I)(E*1),F;G	Y,S;c	a2;AF$5,Y;C	20(H),K;A(K)(E*1),M;AF$5,M;C	32(M),D;G	Y,D;c	aj;u	M,Y;C(M)(F*1),S;C(M)(F*1),D;C	32(D),D;W$-32,Y;U	al;a1:
l
a2:A	H,64a;A	N,68a;B	I,88a;A	O,84a;A	V,80a;G	S,$2;AE	a3;A	T,60a;AF$5,S;C(S)(F*1),S;C-32(S),S;U	ai;a3:C	16(H),T;A(T)(E*1),M;A	M,S;AF$2,S;L	S,S;c	a4;B	E,96a;A	T,76a;A	M,72a;W$4,H;A(H)(E*1),K;A$255,F;A	S,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmH155(SB)
B	m+0(FP),D
B	96a,E;A	64a,H;A	72a,M;A	68a,N;A	76a,T;B	88a,I;A	84a,O;A	80a,V;a4:A(T)(E*1),F;C	20(H),K;A	F,(E)(K*1);A(O)(E*1),F;L	F,F;c	a7;A(V)(E*1),K;AD	M;A(I)(E*1),T;G	K,F;R	a5;C	28(T),F;Z	K,K;U	ag;a5:C	8(T),F;Q(F)(E*1),F;L	F,F;R	a6;Z	F,F;U	aa;a6:Z	F,F;U	a9;a7:A$0,(E)(V*1);a8:A	N,80(D)
l
a9:C	4(H),K;A(K)(E*1),K;C	12(T),I;A	I,I;A(I)(E*1),I;q	M,I;C(K)(I*4),K;C	28(T),I;A	I,I;A	K,K;A(K)(E*1),O;A	O,(E)(I*1);A	F,(E)(K*1);r	F;A(V)(E*1),K;G	K,F;AC	a8;C	40(T),I;A	I,I;Q(I)(E*1),I;W$32,T;L	I,I;R	a9;aa:C	1(F),I;G	K,I;AC	ab;C	32(T),O;U	ad;ab:A	F,(E)(V*1);U	a8;ac:W$32,O;ad:C	8(O),S;A	S,S;Q(S)(E*1),S;L	S,S;c	ae;C	8(O),S;B(S)(E*1),S;C	8(T),Y;B	S,(E)(Y*1);C	24(O),S;B(S)(E*1),S;C	24(T),Y;B	S,(E)(Y*1);C	16(O),S;B(S)(E*1),S;C	16(T),Y;B	S,(E)(Y*1);A	O,S;B(S)(E*1),S;A	T,Y;B	S,(E)(Y*1);C	4(H),S;A(S)(E*1),S;C	12(T),Y;A(Y)(E*1),Y;q	M,Y;C(S)(Y*4),S;A	S,S;A(S)(E*1),Y;C	28(T),K;A	Y,(E)(K*1);A	F,(E)(S*1);A(V)(E*1),K;W$32,T;r	F;ae:r	I;G	K,I;Ad	ac;U	ab;af:W$32,F;ag:C	4(H),T;A(T)(E*1),T;C-16(F),I;A	I,I;A(I)(E*1),I;q	M,I;C(T)(I*4),T;A	T,T;A(T)(E*1),I;A	F,O;A	I,(E)(O*1);A	K,(E)(T*1);r	K;A(V)(E*1),T;G	T,K;Ad	af;U	a8;ah:A	60a,T;B	88a,I;A	84a,O;A	80a,V;A	H,F;A	N,S;A	64a,H;A	68a,N;ai:A	F,52a;A	S,56a;C	8(F),Y;A	F,K;A	T,M;C	24(F),D;B(D)(E*1),I;C	16(S),V;C	16(F),O;C	8(S),H;A	S,T;C-8(N),F;A	F,76a;B	I,(E)(F*1);B(O)(E*1),I;W$24,S;C-16(N),F;B	I,(E)(F*1);B(Y)(E*1),I;W$-24,N;B	I,(E)(N*1);B(K)(E*1),I;B	I,(E)(M*1);B(S)(E*1),I;B	I,(E)(D*1);B(V)(E*1),I;B	I,(E)(O*1);B(H)(E*1),I;B	I,(E)(Y*1);B(T)(E*1),I;B	I,(E)(K*1);A	76a,I;B(I)(E*1),I;B	I,(E)(S*1);B(F)(E*1),I;B	I,(E)(V*1);B(N)(E*1),N;B	N,(E)(H*1);B(M)(E*1),H;B	H,(E)(T*1);A	52a,H;W$32,H;A	56a,N;W$-32,N;G	N,H;Ad	ah
B	m+0(FP),D
A	64a,H;A	68a,N;B	88a,I;A	84a,O;A	80a,V;U	a3;aj:A	S,(E)(V*1);C	16(H),Y;A(Y)(E*1),Y;A	Y,(E)(K*1)
B	m+0(FP),D
U	a2;ak:W$-32,Y;W$32,D;al:C	8(D),F;A	F,F;Q(F)(E*1),F;L	F,F;c	an;G	S,D;c	am;C	24(D),F;B(F)(E*1),F;C	24(S),M;B	F,(E)(M*1);C	16(D),F;B(F)(E*1),F;C	16(S),M;B	F,(E)(M*1);C	8(D),F;B(F)(E*1),F;C	8(S),M;B	F,(E)(M*1);A	D,F;B(F)(E*1),F;A	S,M;B	F,(E)(M*1);am:W$32,S;an:G	Y,$32;R	ak;A(I)(E*1),F;A(O)(E*1),S;U	aj

TEXT ·Fn21881(SB),$96-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
Av	AL,(D);L	K,K;R	a0;Z	H,H;U	aa;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),E;A	K,H;A(H)(E*1),E;A	E,60a;A$32,K;A$9121663,F;A$68,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18827(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ac;L	D,D;c	ab;B	32(E),N;C	28(D),T;A$0,(N)(T*1);A	D,T;A	60a,I;A	I,(N)(T*1);C	4(D),T;A$1,(N)(T*1)
A	l0+8(FP),K
C	4(K),I;Q(N)(I*1),I;L$3,I;c	a9;A	D,72a;A	T,84a;C	8(K),I;A(N)(I*1),O;L	O,O;c	a7;A	I,80a;C	20(K),O;A(O)(N*1),S;C	16(D),V;A	V,64a;W$16,K;L	S,S;R	a1;Z	F,F;U	a2;a1:A	K,68a;A	O,76a;B	E,D;A	S,K;B D,(g);A K,8a;P ·gcasmFwdFn18033(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;L	D,D;c	a3;A	76a,T;A(T)(E*1),T;A	72a,D;A	68a,K;A	80a,I;A	64a,V;B	E,N;A	T,F
B	m+0(FP),E
A	84a,T;a2:C	20(D),O;A	F,(N)(O*1);A	K,O;A(N)(O*1),O;A	V,S;A	O,(N)(S*1);A$1,F;U	a4;a3:A	72a,D;A	68a,K;A	84a,T;A	80a,I;A	64a,V;Z	F,F;B	E,N
B	m+0(FP),E
a4:L	F,F;R	a6;A(N)(T*1),I;C-1(I),O;A	O,(N)(T*1);G	I,$1;AI	a5;C	8(D),T;A(N)(T*1),K;C	12(D),T;A(N)(T*1),F;B	E,D;A$9121663,M;A$93,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn18836(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;B	32(D),E;A	72a,H;W$24,H;A(H)(E*1),K;A$9121663,F;A$94,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;A	64a,K;B D,(g);A K,8a;P ·gcasmFwdFn20064(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;A	72a,K;A$9121663,F;A$97,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;B	D,E;a5:B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;A$9121663,K;A$513,F;A$8765025,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;A$57,K;A$786691,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
G	40(E),$0;R	ac;Z	D,D
A D,r0+24(FP)
l
a6:B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn20064(SB)
B	m+0(FP),F
G	40(F),$0;R	ac;B	32(F),F;A	80a,E;B(F)(E*1),K;A	72a,H;C	8(H),M;B	K,(F)(M*1);B$0,(F)(E*1);U	aa;a7:B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;A$9121663,K;A$500,F;A$8765025,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;A$57,K;A$158,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;B	32(D),E;A	84a,N;A(N)(E*1),T;C-1(T),I;A	I,(E)(N*1);G	T,$1;AO	a8;Z	H,H;U	aa;a8:A	72a,N;C	8(N),T;A(T)(E*1),K;W$12,N;A(N)(E*1),F;A$9121663,M;A$93,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn18836(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;B	32(D),E;A	72a,H;W$24,H;A(H)(E*1),K;A$9121663,F;A$94,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;A	72a,K;W$16,K;B D,(g);A K,8a;P ·gcasmFwdFn20064(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;A	72a,K;A$9121663,F;A$97,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
G	40(E),$0;R	ac;Z	D,D
A D,r0+24(FP)
l
a9:A	D,H;aa:A	H,D
A D,r0+24(FP)
l
ab:B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;A$9121663,K;A$491,F;A$8765025,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ac;A$57,K;A$524345,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
G	40(E),$0;c	ad;ac:Z	D,D
A D,r0+24(FP)
l
ad:Z	D,D
A D,r0+24(FP)
l

TEXT ·Fn22235(SB),$120-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),E;C-16(E),H;B	32(D),N;A	H,80(D);L	K,K;c	a2;L	F,F;c	a1;A	F,T;A(T)(N*1),T;L	T,T;c	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	E,60a;A	H,76a;Z	M,M;Z	I,I;U	a5;a0:A$1,F;U	a3;a1:A$1,F;U	a3;a2:Z	F,F;a3:A	E,80(D);A	F,D
A D,r0+16(FP)
l
a4:A	T,F;A	O,T;a5:A	T,88a;A	M,84a;A	F,80a;A	I,92a;A	T,O;Q(O)(N*1),O;G	O,$110;c	a7;G	O,$115;R	a9;C	1(T),O;Q(O)(N*1),O;G	O,$105;R	a9;C	2(T),O;Q(O)(N*1),O;G	O,$103;R	a9;C	3(T),O;Q(O)(N*1),O;G	O,$110;R	a9;C	4(T),O;Q(O)(N*1),O;G	O,$97;R	a9;C	5(T),F;A$8910183,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37990(SB);J 16a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	a6;B	E,D;A	80a,F;A	60a,E
A	l0+8(FP),K
B	H,N;A	92a,I;A	84a,M;A	76a,H;U	a9;a6:A	84a,N;L	N,N;R	aa;B	E,D;A	80a,F;A	60a,E
A	l0+8(FP),K
B	H,N;A	92a,I;A	F,M;A	76a,H;U	a9;a7:C	1(T),F;A$8916750,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37990(SB);J 16a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	a8;B	E,D;A	80a,F;A	60a,E
A	l0+8(FP),K
B	H,N;A	92a,I;A	84a,M;A	76a,H;U	a9;a8:A	92a,N;L	N,N;R	ai;B	E,D;A	80a,F;A	60a,E
A	l0+8(FP),K
B	H,N;A	F,I;A	84a,M;A	76a,H;a9:C	20(F),T;A	T,O;A(N)(O*1),O;L	O,O;R	a4;U	ab;aa:A$368,D;U	aj;ab:A	M,96a;L	I,I;c	ac;C	20(K),F;A	I,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn18900(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ak;L	D,D;c	ah;B	32(E),N;B	E,D;A	60a,E
A	l0+8(FP),K
A	96a,M;ac:C	12(K),H;A(H)(N*1),H;G	H,$32768;c	ad;A$1,F;U	a3;ad:L	M,M;R	ae;A$1,F;U	a3;ae:C	344(K),E;A	E,100a;A(E)(N*1),K;A$9130168,F;A$952,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
G	40(D),$0;R	ak;B	32(D),E;A	100a,N;B$0,(E)(N*1)
A	l0+8(FP),F
C	344(F),E;A	E,72a;C	348(F),H;A	H,64a;A	96a,K;A	E,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn18914(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ak;L	D,D;R	af;B	E,D;A	60a,E;Z	F,F;U	a3;af:B	32(E),H;A	64a,N;A	N,N;A(N)(H*1),N;L	N,N;c	ag;B	E,D;A	60a,E;A$1,F;U	a3;ag:A	72a,N;A	N,N;B	N,104a;A(N)(H*1),K;B	E,D;A$9130168,F;A$960,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
G	40(E),$0;R	ak;B	32(E),K;B	104a,H;A$0,(K)(H*1);B	E,D;A	60a,E;Z	F,F;U	a3;ah:B	E,D;A	60a,E;Z	F,F;U	a3;ai:A$328,D;aj:A	D,68a;B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ak;A$9111571,K;A	68a,F;A$8673272,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ak;B	32(D),E;A	76a,H;A	H,N;A	88a,T;A	T,(E)(N*1);A$57,K;A$252,F;A$9040380,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
G	40(E),$0;c	al;ak:Z	D,D
A D,r0+16(FP)
l
al:B	E,D;A	60a,E;Z	F,F;U	a3

TEXT ·Fn22606(SB),$144-44
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
J l5+28(FP),T
J l6+32(FP),I
A	80(D),E;A	E,92a;W$-32,E;A	K,H;d	32(D),H;A	E,80(D);A(H),K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn20062(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ae;B	32(E),F;A	92a,H;C-16(H),M;A$-1,(F)(M*1);C-20(H),N;A$-1,(F)(N*1);L	D,D;R	a0;Z	F,F;U	ad;a0:A	D,100a;A	M,132a;A	N,128a;B	E,D;B D,(g);P ·gcasmFwdFn17400(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	ae;A	D,108a;L	D,D;c	a1;A	D,K;B	F,D;A$16,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn17402(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ae;L	D,D;R	a2;B	E,F;a1:B	F,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$9128357,K;A$176,F;A$8983500,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$9,K;A$524295,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A	100a,D
B	m+0(FP),E
A	108a,F;U	ad;a2:B	E,D;B D,(g);P ·gcasmFwdFn17932(SB);J 8a,D
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),E;A	108a,H;W$4,H;A	H,124a;A(H)(E*1),F;A	100a,K;A$16,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17207(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;A	D,120a;B	E,D;B D,(g);P ·gcasmFwdFn17933(SB);J 8a,D
B	m+0(FP),D
G	40(D),$0;R	ae;A	120a,F;G	F,$16;R	a7;B D,(g);P ·gcasmFwdFn17932(SB);J 8a,D
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),E;A	124a,I;A(I)(E*1),I;A	92a,K;C-4(K),O;A	I,(E)(O*1);C-4(K),E;C-12(K),M;C-8(K),H;C-16(K),N;C-20(K),T;A	E,K;A$16,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;P ·gcasmFwdFn21044(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	ae;A	D,116a;B	E,D;B D,(g);P ·gcasmFwdFn17933(SB);J 8a,D
B	m+0(FP),D
G	40(D),$0;R	ae;A	116a,E;L	E,E;AO	a7;B	32(D),E;A	92a,H;C-8(H),M;A(M)(E*1),M;A	132a,N;A(N)(E*1),T;C	7(M),I;A	128a,O;A(O)(E*1),E;AJ$3,I;L	T,T;c	a4;L	E,E;R	a3;C(I)(I*1),E;C	64(E),E;U	a6;a3:C(I)(I*2),E;C	44(E),E;U	a6;a4:L	E,E;c	a5;C	4(I),E;U	a6;a5:W$15,M;AJ$4,M;C(M)(M*4),M;C(M)(I*2),E;C	4(E),E;a6:G	E,$102400;AC	a8;a7:A	100a,K;B D,(g);A K,8a;P ·gcasmFwdFn17198(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	ae;U	a9;a8:A	E,104a;C	16(E),F;A	108a,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn17402(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ae;L	D,D;c	ac;B	E,D;B D,(g);P ·gcasmFwdFn17932(SB);J 8a,D
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),E;A	124a,H;A(H)(E*1),F;W$16,F;A	100a,K;A	104a,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17207(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;A	D,112a;B	E,D;B D,(g);P ·gcasmFwdFn17933(SB);J 8a,D
B	m+0(FP),D
G	40(D),$0;R	ae;A	100a,K;B D,(g);A K,8a;P ·gcasmFwdFn17198(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	ae;A	112a,E;A	104a,O;G	E,O;c	aa;a9:A	108a,K;B D,(g);A K,8a;P ·gcasmFwdFn17401(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),E;Z	F,F;U	ab;aa:B	32(D),E;A	108a,F;ab:A	132a,O;A(E)(O*1),E;L	E,E;A$9328761,H;A$9328846,E;AM	E,H
A	l0+8(FP),K
A$9137785,M;A	F,N
A	l3+20(FP),T
A	l4+24(FP),I
A$2,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;A I,32a;P ·gcasmFwdFn22603(SB);J 40a,D
B	m+0(FP),E
G	40(E),$0;R	ae;U	ag;ac:B	E,D;B D,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$9128357,K;A$201,F;A$8983500,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$9,K;A$524295,F;Z	M,M;A	M,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A	100a,D
B	m+0(FP),E
A	108a,F;ad:A	F,96a;A	D,K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn17198(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	ae;A	96a,K;B D,(g);A K,8a;P ·gcasmFwdFn17401(SB)
B	m+0(FP),F
G	40(F),$0;c	af;ae:Z	D,D
A D,r0+40(FP)
l
af:B	F,E;Z	D,D;ag:A	92a,F;A	F,80(E)
A D,r0+40(FP)
l

TEXT ·Fn22861(SB),$64-28
X
B m+0(FP),D
J l0+8(FP),K
B l1+16(FP),F
A	80(D),H;A	96(D),M;A	H,N;u	M,H;B	32(D),M;G	H,$65536;AQ	a0;P Hp0(SB);U	as;a0:
B	D,m+0(FP)
C-32(N),H;A	H,80(D);L	K,K;c	ab
A	K,l0+8(FP)
Af	F,F;R	a2;B	·_consts+1376(SB),H;A(H)(M*1),H;L	H,H;c	a1;B	·_consts+1384(SB),H;d	M,H;J(H),H;B	64(D),M;k	M,H;AC	ar;B	56(D),M;y$4,H;B(M)(H*1),N;B	8(M)(H*1),E;B	Ty3(SB),H;k	N,H;R	aq;B(E),F;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;R	ad;B	32(F),M;B	·_consts+1416(SB),H;u	D,(M)(H*1);B	·_consts+1424(SB),H;AD(M)(H*1);B	F,D
A	l0+8(FP),K
a1:d	·_consts+1408(SB),M;J(M),H;B	64(D),M;k	M,H;AC	ap;B	56(D),M;y$4,H;B(M)(H*1),N;B	8(H)(M*1),E;B	Ty5(SB),H;k	N,H;R	ao;B(E),F;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;R	ad;Z	D,D;U	ac;a2:k	F,$2147483391;AC	a3;Z	F,F;U	aa;a3:B	·_consts+1384(SB),H;d	M,H;J(H),H;B	64(D),M;k	M,H;AC	an;B	56(D),M;y$4,H;B(M)(H*1),N;B	8(M)(H*1),E;B	Ty3(SB),H;k	N,H;R	am
B	F,l1+16(FP)
B(E),F;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;R	ad;B	32(F),H;d	·_consts+1392(SB),H;J(H),H;B	64(F),M;k	M,H;AC	al;B	56(F),M;y$4,H;B(M)(H*1),N;B	8(H)(M*1),E;B	Ty3(SB),K;k	N,K;R	ak;A	D,48a;B(E),H;B	F,D
B	l1+16(FP),K
j$-24;P	H;j$24
B	m+0(FP),F
G	40(F),$0;R	ad;A	48a,H;G	D,H;R	a4
A	l0+8(FP),D
U	ac;a4:B	32(F),M;B	·_consts+1376(SB),N;A(N)(M*1),N;L	N,N;c	a9;B	·_consts+1432(SB),N;A(N)(M*1),T
B	l1+16(FP),I
G	T,I;AH	a5;A	I,(M)(N*1);a5:A	D,N;u	H,D;L	D,D;AO	a6;B	·_consts+1416(SB),T;A(M)(T*1),T;B	·_consts+1440(SB),I;B(I)(M*1),I;A	D,O;Ag	O,I;k	T,I;Ah	a6;B	·_consts+1448(SB),I;B(I)(M*1),I;Af	I,I;AO	a6;Ag	O,I;k	T,I;Ah	a6;B	F,D;Z	F,F;U	aa;a6:B	·_consts+1400(SB),T;d	T,M;J(M),M;B	64(F),T;k	T,M;AC	aj;B	56(F),T;y$4,M;B(T)(M*1),D;B	8(M)(T*1),E;B	Ty4(SB),K;k	D,K;R	ai;B(E),H;B	F,D
A	l0+8(FP),K
A	N,F;j$-24;P	H;j$24
B	m+0(FP),H
G	40(H),$0;R	ad;L	D,D;R	a7;B	H,D;Z	F,F;U	aa;a7:B	32(H),M;d	·_consts+1384(SB),M;J(M),M;B	64(H),N;k	N,M;AC	ah;B	56(H),N;y$4,M;B(N)(M*1),T;B	8(M)(N*1),E;B	Ty3(SB),K;k	T,K;R	ag;A	D,52a;B(E),F;A	D,K;B	H,D;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;R	ad;B	32(F),E;B	·_consts+1416(SB),K;A	48a,H;u	H,D;W(E)(K*1),D;A	D,(E)(K*1);B	·_consts+1456(SB),K;A(K)(E*1),H;G	H,D;AE	a8;A	52a,D;U	ac;a8:A	D,(E)(K*1);A	52a,D;U	ac;a9:B	·_consts+1400(SB),H;d	M,H;J(H),H;B	64(F),M;k	M,H;AC	af;B	56(F),M;y$4,H;B(M)(H*1),N;B	8(H)(M*1),E;B	Ty4(SB),K;k	N,K;R	ae;B(E),H
A	l0+8(FP),K
A	D,M;B	F,D;A	M,F;j$-24;P	H;j$24
B	m+0(FP),H
G	40(H),$0;R	ad;A	D,F;B	H,D;aa:A	F,E;B	D,F;A	E,D;U	ac;ab:B	F,K;B D,(g);B K,8a;P ·gcasmFwdFn22859(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ad;ac:W$32,80(F)
A D,r0+24(FP)
l
ad:Z	D,D
A D,r0+24(FP)
l
ae:B	N,D;B	Ty1(SB),F;P	Tsig(SB);af:P	Tbnd(SB);ag:B	T,D;B	Ty1(SB),F;P	Tsig(SB);ah:P	Tbnd(SB);ai:B	Ty1(SB),F;P	Tsig(SB);aj:P	Tbnd(SB);ak:B	N,D;B	Ty1(SB),F;P	Tsig(SB);al:P	Tbnd(SB);am:B	N,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);an:P	Tbnd(SB);ao:B	N,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ap:P	Tbnd(SB);aq:B	N,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ar:P	Tbnd(SB);as:U	as

TEXT ·Fn23021(SB),$80-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),M;A	M,52a;C-64(M),E;A	E,60a;B	32(D),H;A	E,80(D);L	K,K;c	a9;A	K,N;A(N)(H*1),T;L	T,T;c	a8
A	K,l0+8(FP)
C	151(K),E;Q(E)(H*1),E;G	E,$1;R	a7;C	16(K),E;d	H,E;AG(E),E;G	F,E;AH	a6
A	F,l1+12(FP)
B	N,64a;C	100(K),E;C(F)(F*4),I;AF$3,I;W(H)(E*1),I;C	17(I),E;Q(E)(H*1),E;L$144,E;R	a0;C	24(I),E;A(H)(E*1),E;L	E,E;c	a1;a0:A	I,48a;A	I,K;B D,(g);A K,8a;P ·gcasmFwdFn22978(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;B	32(F),H;B	64a,E;A(E)(H*1),T;B	F,D
A	l1+12(FP),F
A	l0+8(FP),K
A	52a,M;A	48a,I;a1:C	64(T),E;A$0,(H)(E*1);C	16(I),E;AP$1,(H)(E*1);C	220(K),E;A(E)(H*1),E;L	E,E;R	a2;Z	F,F;U	ad;a2:G	F,$30;AC	a3;A$-2147483648,N;U	a4;a3:J	F,F;A$1,N;AF	F,N;a4:L	N,E;R	a5;Z	F,F;U	ad;a5:C	152(K),F;s(H)(F*1),E;q$65532,E;AB$1,E;AP	E,(H)(F*1);Z	F,F;U	ad;a6:C	64(T),E;A$25,(H)(E*1);A	T,K;A$25,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn22921(SB)
B	m+0(FP),E
G	40(E),$0;R	ab;B	E,D;A	52a,M;A$25,F;U	ad;a7:A	T,56a;C-8(M),E;A$9116851,(H)(E*1);C-12(M),E;A$95349,(H)(E*1);C-16(M),E;A$8900726,(H)(E*1);W$-16,M;A$21,K;A$9158234,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn22847(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	56a,K;C	64(K),H;A$21,(E)(H*1);A$21,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn22921(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E
A	l0+8(FP),H
W$200,H;A(H)(E*1),H;A	52a,M;C-32(M),N;A	H,(E)(N*1);W$-32,M;A$21,K;A$9158811,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn22847(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	52a,M;C-40(M),H;A$9116851,(E)(H*1);C-44(M),H;A$95353,(E)(H*1);C-48(M),H;A$8900726,(E)(H*1);W$-48,M;A$21,K;A$9158234,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn22847(SB)
B	m+0(FP),E
G	40(E),$0;R	ab;B	E,D;A	52a,M;A$21,F;U	ad;a8:A$8491375,F;U	aa;a9:A$8491420,F;aa:A$21,K;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn22847(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	52a,H;C-56(H),N;A$9116851,(E)(N*1);W$-60,H;A$95345,(E)(H*1);A	60a,M;A	M,H;A$8900726,(E)(H*1);A$21,K;A$9158234,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn22847(SB)
B	m+0(FP),E
G	40(E),$0;c	ac;ab:Z	D,D
A D,r0+16(FP)
l
ac:B	E,D;A	52a,M;A$21,F;ad:A	M,80(D);A	F,D
A D,r0+16(FP)
l

TEXT ·Fn23198(SB),$64-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,52a;C-32(M),H;A	H,80(D);C	52(K),N;A(N)(E*1),N;C	21(N),T;Q(E)(T*1),T;C	11(K),I;v	R9B,(E)(I*1);G	F,$10;AE	a2;C	8(K),T;v$1,(E)(T*1);C	10(K),T;v$0,(E)(T*1);G	F,$10;R	a0;C	80(K),F;A$15606,(E)(F*1);C	76(K),F;A$15607,(E)(F*1);C	1(K),F;AP$0,(E)(F*1);C	26(N),F;A(E)(F*1),F;W$14,K;A	F,(E)(K*1);Z	F,F;U	a7;a0:G	F,$13;R	a1;C	80(K),F;A$15571,(E)(F*1);C	76(K),F;A$15572,(E)(F*1);C	1(K),F;AP$257,(E)(F*1);C	30(N),F;A(E)(F*1),F;W$14,K;A	F,(E)(K*1);Z	F,F;U	a7;a1:C	80(K),N;A$15606,(E)(N*1);C	76(K),N;A$15607,(E)(N*1);C	1(K),N;AP$0,(E)(N*1);C-24(M),N;A$9116851,(E)(N*1);C-28(M),N;A$75282,(E)(N*1);A	H,N;A$8713303,(E)(N*1);A$11,K;A$9158234,F;A	H,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn22847(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;B	E,D;A	52a,M;A$11,F;U	a7;a2:C	8(K),H;v$0,(E)(H*1);C	10(K),H;v$4,(E)(H*1);G	F,$2;R	a3;C	80(K),F;A$15606,(E)(F*1);C	76(K),F;A$15608,(E)(F*1);C	1(K),F;AP$0,(E)(F*1);C	26(N),F;A(E)(F*1),F;W$14,K;A	F,(E)(K*1);Z	F,F;U	a7;a3:G	F,$5;R	a4;C	80(K),F;A$15609,(E)(F*1);C	76(K),F;A$15610,(E)(F*1);C	1(K),F;AP$1,(E)(F*1);C	30(N),F;A(E)(F*1),F;W$14,K;A	F,(E)(K*1);Z	F,F;U	a7;a4:C	80(K),H;A$15606,(E)(H*1);C	76(K),H;A$15608,(E)(H*1);C	1(K),H;AP$0,(E)(H*1);C-8(M),H;A$9116851,(E)(H*1);C-12(M),H;A$75306,(E)(H*1);C-16(M),H;A$8713303,(E)(H*1);W$-16,M;A$11,K;A$9158234,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn22847(SB)
B	m+0(FP),E
G	40(E),$0;c	a6;a5:Z	D,D
A D,r0+16(FP)
l
a6:B	E,D;A	52a,M;A$11,F;a7:A	M,80(D);A	F,D
A D,r0+16(FP)
l

TEXT ·Fn234(SB),$128-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),H;A	H,68a;C-32(H),N;A	N,80(D);C-24(H),T;B$0,(E)(T*1);A	N,I;B$0,(E)(I*1);C	28(K),O;A(O)(E*1),O;C-5(O),S;G	S,$-4;AC	af
A	K,l0+8(FP)
A	F,l1+12(FP)
A	N,96a;A	T,100a;B	I,112a;A	O,92a;C	56(K),S;Q(S)(E*1),S;C	48(K),V;G	S,$4;R	a0;A	V,S;B(S)(E*1),S;C-8(H),V;B	S,(E)(V*1);U	a2;a0:A	V,88a;C-8(H),F;A	V,K;A$1,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11526(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ai;L	D,D;R	a1;A$1,D;A	88a,F;U	ae;a1:B	32(E),H;B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
A	96a,N;A	100a,T;B	112a,I;A	92a,O;B	H,E;A	68a,H;a2:C	72(K),S;Q(S)(E*1),S;C	64(K),V;G	S,$4;R	a3;A	V,S;B(E)(S*1),S;C-16(H),V;B	S,(E)(V*1);U	a5;a3:A	V,84a;C-16(H),F;A	V,K;A$2,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11526(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ai;L	D,D;R	a4;A$2,D;A	84a,F;U	ae;a4:B	32(E),H;B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
A	96a,N;A	100a,T;B	112a,I;A	92a,O;B	H,E;A	68a,H;a5:G	O,$2;c	aa;C	88(K),S;Q(E)(S*1),S;C	80(K),V;G	S,$4;R	a6;A	V,S;B(E)(S*1),S;B	S,(E)(T*1);U	a8;a6:A	V,80a;C-24(H),F;A	V,K;A$3,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11526(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ai;L	D,D;R	a7;A$3,D;A	80a,F;U	ae;a7:B	32(E),H;B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
A	96a,N;A	100a,T;B	112a,I;A	92a,O;B	H,E;A	68a,H;a8:G	O,$4;R	aa;C	104(K),O;Q(E)(O*1),O;C	96(K),S;G	O,$4;R	a9;A	S,M;B(E)(M*1),M;B	M,(E)(I*1);U	aa;a9:A	S,76a;A	S,K;A	N,F;A$4,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11526(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ai;L	D,D;c	ad;B	32(E),F;B	E,D
A	l0+8(FP),K
B	F,E;aa:C	16(K),F;A(E)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn132(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ai;A	D,72a;B	32(F),E;C-8(D),H;A	H,H;A(H)(E*1),K;L	K,K;R	ab;C	16(D),H;A(H)(E*1),K;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn195(SB)
B	m+0(FP),F
G	40(F),$0;R	ai;B	32(F),D;U	ac;ab:B	H,104a;B	112a,H;B(H)(E*1),H;C	48(K),M;B	H,(E)(M*1);A	100a,H;B(H)(E*1),H;C	40(K),M;B	H,(E)(M*1);A	68a,H;C-16(H),M;B(M)(E*1),M;C	32(K),N;B	M,(E)(N*1);W$-8,H;B(H)(E*1),H;C	24(K),M;B	H,(E)(M*1);B	F,D;Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn387(SB)
B	m+0(FP),D
G	40(D),$0;R	ai;B	32(D),F;B	104a,E;A(E)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn390(SB)
B	m+0(FP),F
B	32(F),D;ac:
A	l1+12(FP),E
C	8(E),K;A$776,(D)(K*1);A	E,E;A	72a,K;A	K,(D)(E*1);U	ah;ad:A$4,D;A	76a,F;ae:A$9,K;U	ag;af:A$2,K;A$4,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	ai;B	D,E;A$1,K;Z	D,D;Z	F,F;ag:Z	M,M;A	M,H;A	F,N;A	D,F;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	ai;B	E,F;ah:A	68a,D;A	D,80(F)
l
ai:
l

TEXT ·Fn23437(SB),$16-12
X
B m+0(FP),D
J l0+8(FP),K
Av	AL,(D);L	K,K;c	a1;B	32(D),D;A	K,F;A(D)(F*1),F;G	F,$2;Ah	a1;C-1(F),E;C-2(F),H;A	E,M;q$3,E;G	H,$3;AE	a0
A	K,l0+8(FP)
A	F,0a;A	H,4a;C(F)(F*2),N;AF$4,N;C(K)(N*1),N;C-220(N),N;q$-4,M;A	F,T;Z	I,I;U	ac;a0:A	F,M;Z	N,N;U	a2;a1:
l
a2:C(F)(F*2),F;AF$4,F;C(F)(K*1),F;C-76(F),F;U	a4;a3:AD	E;W$-48,F;a4:A	F,T;Q(D)(T*1),T;C	48(F),I;A	I,I;v	R9B,(D)(I*1);AB	T,N;G	E,$1;R	a3;a5:C	20(K),F;v$0,(D)(F*1);AK$4,N;AH	a1;C(M)(M*2),F;AF$4,F;C(K)(F*1),F;C-28(F),F;U	a7;a6:W$-48,F;AD	H;a7:A	F,E;Q(D)(E*1),E;AK$4,E;AE	a8;C	2(H),E;G	E,$3;AQ	a6;A$-1,H;a8:C(H)(H*2),F;AF$4,F;C(F)(K*1),F;C	20(F),F;C	1(H),E;U	aa;a9:W$-48,F;aa:A	F,K;Q(D)(K*1),H;AB$64,H;v	SIB,(D)(K*1);AD	E;L	E,E;AI	a9;U	a1;ab:W$-4,M;W$-192,N
A	l0+8(FP),K
A	4a,H;A	T,I;A	0a,T;ac:C	144(N),O;C	192(N),S;A	S,S;C	96(N),V;C	48(N),Y;A	V,V;A	O,O;Q(D)(O*1),H;v	SIB,(D)(S*1);Q(V)(D*1),S;A	N,T;A	Y,Y;Q(D)(Y*1),K;v	BL,(D)(V*1);v	R12B,(D)(O*1);Q(D)(T*1),T;v	R9B,(D)(Y*1);AB	H,I;AB	S,I;AB	I,K;AB	K,T;W$-4,F;G	M,$4;R	ab;L	E,E;R	ad
A	l0+8(FP),K
A	4a,H;A	0a,M;A	T,N;U	a5;ad:
A	l0+8(FP),K
A	4a,H;A	0a,M;A	T,N;U	a2

TEXT ·Fn23567(SB),$144-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	K,H;B	H,120a;C	40(F),N;A(N)(E*1),N;A	N,80a;A(H)(E*1),T;L	N,N;c	a0;A	N,I;A(I)(E*1),E;U	a1;a0:Z	E,E;a1:
B	D,m+0(FP)
A	T,60a;A	E,88a;C	1(E),F;A	T,K;A$1,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·Fn23568(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ad;L	D,D;c	ac;A	88a,H;L	H,H;AO	ac;A	D,84a;B	32(E),N;A	80a,T;W$16,T;C	20(D),I;Z	F,F;U	a3;a2:W$16,O;C	4(T),V;A	O,T;B	H,N;A	I,F;A	V,I;A	S,H;a3:A	T,96a;A	F,72a;A	I,76a;C-8(T),O;A	O,O;A(N)(O*1),S;C	5(S),V;Q(N)(V*1),V;AK$1,V;AH	a4;B	E,D
A	l0+8(FP),K
A	S,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn23081(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ad;B	32(E),H;A	60a,N;U	ab;a4:B	O,112a;A	S,100a;C	4(T),H;A	H,H;s(N)(H*1),M;AD	M;B	E,D
A	l0+8(FP),K
A	l1+12(FP),F
B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn23569(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ad;B	32(E),H;L	D,D;R	a5;A	60a,N;C	8(N),T;A(T)(H*1),D;U	a6;a5:A	60a,N;a6:A	D,T;A(T)(H*1),K;L	K,K;R	a7;A	100a,F;U	aa;a7:A	D,68a;A	K,64a;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;q$1073741823,D
B	m+0(FP),F
B	32(F),E;L	D,D;R	a8;A	68a,D;A	60a,N;B	E,H;A	100a,F
B	m+0(FP),E
U	aa;a8:A	D,92a;B	120a,H;A(H)(E*1),K;C	53(D),E;A	E,E;B	F,D;B	E,F;B D,(g);A K,8a;B F,16a;P ·gcasmFwdFn22872(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ad;B	32(E),H;L	D,D;R	a9;A	68a,D;A	60a,N;A	100a,F;U	aa;a9:A	D,104a;B	H,128a;C	32(D),N;B$0,(H)(N*1);A	D,N;B$0,(H)(N*1);C	8(D),T;B$0,(H)(T*1);C	48(D),I;A$0,(H)(I*1);C	40(D),I;B$0,(H)(I*1);C	24(D),I;A	I,108a;B$0,(H)(I*1);C	16(D),I;B$0,(H)(I*1);C	34(D),I;AP$-1,(H)(I*1);v$114,(H)(N*1);C	52(D),K;A	K,(H)(T*1);B	E,D;A	64a,F;A	92a,M;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	108a,E;B	128a,H;A$1,(H)(E*1);A	104a,D;A	92a,E;C(E)(D*1),E;C	52(E),E;A	E,E;v$0,(H)(E*1);C	12(D),E;A	100a,N;A	N,(H)(E*1);C	4(D),E;A$8704,(H)(E*1);A	68a,D
B	m+0(FP),E
A	60a,N;A	104a,F;aa:B	112a,T;A	F,(H)(T*1);ab:A	76a,T;A	T,I;A	D,(H)(I*1);A	84a,D;C	16(D),I;A(H)(I*1),I;A	96a,O;A	O,S;Q(H)(S*1),S;A	72a,V;W	V,I;A	I,I;v	R12B,(H)(I*1);C	1(V),I;A	88a,S;G	S,I;R	a2;ac:
A D,r0+16(FP)
l
ad:Z	D,D
A D,r0+16(FP)
l

TEXT ·Fn23568(SB),$80-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
Av	AL,(D);C(M)(F*1),E;G	E,$65536;Ah	a4;B	32(D),E;C	87(K),H;Q(H)(E*1),N;L	N,N;c	a0;Z	D,D;U	ab;a0:C	88(K),N;Q(N)(E*1),N;L	N,N;c	a1;Z	D,D;U	ab;a1:v$1,(E)(H*1);C	200(K),H;A(H)(E*1),H;L	H,H;AO	a2;C	296(K),H;A$1,(E)(H*1);a2:C	308(K),H;AP$0,(E)(H*1);C	304(K),H;r(E)(H*1);C	268(K),H;A(H)(E*1),K;L	K,K;R	a3;Z	D,D;U	ab;a3:A	H,68a;A$8402340,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn22913(SB)
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),F;A	68a,E;A(E)(F*1),E;C	12(E),K;A$7,(F)(K*1);W$168,E;A(E)(F*1),E;L	E,E;R	ad;Z	D,D;U	ab;a4:
A	K,l0+8(FP)
A	F,l1+12(FP)
A	E,60a;C(E)(E*4),E;C	20(E),E;A	E,F;B D,(g);A K,8a;B F,16a;P ·gcasmFwdFn22872(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),H;L	D,D;c	a5;A	60a,N;C(N)(N*4),M;C	8(D),T;AP	N,(H)(T*1);C	6(D),T
A	l1+12(FP),I
AP	I,(H)(T*1);C	12(D),T
A	l0+8(FP),I
A	I,(H)(T*1);A	D,T;A$1,(H)(T*1);C	84(I),T;Q(H)(T*1),T;C	4(D),I;v	R9B,(H)(I*1);C	16(D),T;C(D)(N*4),N;C	20(N),N;A	N,(H)(T*1);L	M,M;c	ab;A	D,64a;C	20(D),K;B	E,D;Z	F,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmH155(SB);A	64a,D
A D,r0+24(FP)
l
a5:
A	l0+8(FP),N
C	87(N),T;Q(T)(H*1),I;L	I,I;c	a6;Z	D,D;U	ab;a6:C	88(N),I;Q(I)(H*1),I;L	I,I;c	a7;Z	D,D;U	ab;a7:v$1,(H)(T*1);C	200(N),T;A(T)(H*1),T;L	T,T;AO	a8;C	296(N),T;A$1,(H)(T*1);a8:C	308(N),T;AP$0,(H)(T*1);C	304(N),T;r(H)(T*1);W$268,N;A(N)(H*1),K;L	K,K;R	a9;Z	D,D;U	ab;a9:A	N,68a;B	E,D;A$8402340,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn22913(SB)
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),F;A	68a,E;A(E)(F*1),E;C	12(E),K;A$7,(F)(K*1);W$168,E;A(E)(F*1),E;L	E,E;R	ac;Z	D,D;U	ab;aa:Z	D,D
A D,r0+24(FP)
l
ab:
A D,r0+24(FP)
l
ac:C	12(E),K;A$7,(F)(K*1);C	40(E),K;r(F)(K*1);W$168,E;A(E)(F*1),E;L	E,E;R	ac;Z	D,D;U	ab;ad:C	12(E),K;A$7,(F)(K*1);C	40(E),K;r(F)(K*1);W$168,E;A(E)(F*1),E;L	E,E;R	ad;Z	D,D;U	ab

TEXT ·Fn23893(SB),$96-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),E;C	8(K),H;A(H)(E*1),H;C	16(H),N;d	E,N;AG(N),N;L	N,N;AQ	a0;C	8(H),F;A(E)(F*1),F;U	a1;a0:A$16,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn23012(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	au;B	32(E),H
A	l0+8(FP),K
A	l2+16(FP),M
A	D,F;B	H,E
B	m+0(FP),D
a1:L	F,F;c	at;A	F,76a;C	4(M),F;A	F,84a;A(E)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn23035(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	au;B	32(F),E;G	D,$1;R	a9;A	84a,T;A(E)(T*1),T;C	16(T),I;s(E)(I*1),I;L$36,I;c	a2;A	T,T;B(E)(T*1),T;U	aq;a2:AK$3,I;AH	a8;A	T,T;n(E)(T*1),X0;n	·gcf64_c3dfffffffffffff(SB),X1;AA	X0,X1;Ad	as;n	·gcf64_43dfffffffffffff(SB),X1;AA	X1,X0;AC	a3;B$9223372036854775807,T;U	ar;a3:AA	X0,X0;R	a4;JPC	a5;a4:Z	T,T;U	aq;a5:n	·gcf64_c3e0000000000000(SB),X1;AA	X0,X1;AE	a6;B$-9223372036854775808,T;U	aq;a6:n	·gcf64_43e0000000000000(SB),X1;AA	X1,X0;AE	a7;B$9223372036854775807,T;U	aq;a7:Ar	X0,T;U	aq;a8:L$18,I;c	as;C	8(T),I;A(E)(I*1),O;L	O,O;c	as;A	80(F),N;A	N,80a;C-16(N),O;A	O,80(F);C-8(N),O;A	O,84a;B$0,(E)(O*1);A(E)(I*1),K;C	12(T),I;A(I)(E*1),M;W$18,T;Q(E)(T*1),H;C-8(N),E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn23037(SB);J 24a,D
B	m+0(FP),D
B	32(D),E;A	84a,N;B(N)(E*1),T;A	80a,N;A	N,80(D);B	D,F;U	aq;a9:G	D,$2;R	as;A	84a,T;A(E)(T*1),K;C	16(K),T;s(E)(T*1),T;AK$3,T;AH	aa;A	K,T;n(E)(T*1),X0;U	ad;aa:L$36,T;c	ab;A	K,T;B(E)(T*1),T;AV	X0,X0;AS	T,X0;U	ad;ab:L$18,T;R	ac;AV	X0,X0;U	af;ac:B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn22865(SB);n 16a,X0
B	m+0(FP),D
G	40(D),$0;R	au;B	32(D),E;B	D,F;ad:n	·gcf64_c3dfffffffffffff(SB),X1;AA	X0,X1;AC	ae;n	·gcf64_c3e0000000000000(SB),X1;U	al;ae:n	·gcf64_43dfffffffffffff(SB),X1;AA	X1,X0;AC	af;n	·gcf64_43e0000000000000(SB),X1;U	al;af:AA	X0,X0;R	ag;JPC	ah;ag:Z	T,T;U	ak;ah:n	·gcf64_c3e0000000000000(SB),X1;AA	X0,X1;AE	ai;B$-9223372036854775808,T;U	ak;ai:n	·gcf64_43e0000000000000(SB),X2;AA	X2,X0;AE	aj;B$9223372036854775807,T;U	ak;aj:Ar	X0,T;ak:AV	X1,X1;AS	T,X1;al:AA	X0,X1;R	as;JPS	as;AA	X0,X0;R	am;JPC	an;am:Z	T,T;U	aq;an:n	·gcf64_c3e0000000000000(SB),X1;AA	X0,X1;AE	ao;B$-9223372036854775808,T;U	aq;ao:n	·gcf64_43e0000000000000(SB),X1;AA	X1,X0;AE	ap;B$9223372036854775807,T;U	aq;ap:Ar	X0,T;aq:Af	T,T;AO	as;ar:A	76a,H;A	H,M;B(E)(M*1),N;INCQ	N;B	N,(E)(M*1);k	T,N;R	at
A	l2+16(FP),H
A	H,H;A(E)(H*1),K;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn22988(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	au;B	32(F),E;A	76a,H;W$8,H;A	D,(E)(H*1);L	D,D;R	at;B	F,D
A	l0+8(FP),K
B D,(g);A K,8a;P ·gcasmFwdFn22993(SB)
B	m+0(FP),F
G	40(F),$0;R	au
l
as:
A	l0+8(FP),T
C	20(T),I;A$1,(E)(I*1);A	T,T;A(E)(T*1),K;B	F,D;A$8668670,F;B$-1,M;A$1,H;A$-1,N;B D,(g);A K,8a;A F,12a;B M,16a;A H,24a;A N,28a;P ·gcasmFwdFn22917(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	au;at:
l
au:
l

TEXT ·Fn24261(SB),$0-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	F,K;A(K)(E*1),K;L	K,K;AO	a0;C	4(F),H;A(H)(E*1),H;A$-1,D;A$-1,M;Z	N,N;A$-1,T;U	a5;a0:C	40(F),K;B$4607182418800017408,H;B	H,(E)(K*1);C	8(F),K;A(K)(E*1),K;G	K,$1;R	a1;C	12(F),K;A(E)(K*1),K;A	K,H;A(E)(H*1),H;L	H,H;R	a3;W$4,K;Q(E)(K*1),K;L	K,K;c	a2;U	a3;a1:G	K,$2;R	a3;C	12(F),K;A(E)(K*1),K;A	K,H;A(E)(H*1),H;L	H,H;R	a3;C	4(K),H;Q(E)(H*1),H;L	H,H;R	a3;C	8(K),H;A(H)(E*1),H;G	H,$1;R	a3;W$12,K;Q(K)(E*1),K;L	K,K;R	a3;a2:C	32(F),K;A$1,(E)(K*1);C	20(F),K;AB$8,(E)(K*1);a3:W$56,F;AB$2,(E)(F*1);Z	D,D
A D,r0+16(FP)
l
a4:W$12,H;a5:C	4(H),I;A	I,I;Q(I)(E*1),I;G	I,$2;R	a8;C	5(H),I;A	I,I;Q(I)(E*1),I;L	I,I;c	ab;A	H,I;A(I)(E*1),I;L	I,I;R	a6;A	N,M;U	a8;a6:G	I,$10;R	a7;A	N,D;U	a8;a7:G	I,$11;R	a8;A	N,T;a8:r	N;G	K,N;R	a4;L	D,D;Ah	a9;C	16(F),K;A(E)(K*1),K;C(K)(D*8),H;C(K)(D*8),K;C	4(K),K;A	K,K;v$1,(E)(K*1);A	H,K;A$1,(E)(K*1);C	20(F),K;AB$1,(E)(K*1);L	D,D;a9:SETGE	BL;Q	BL,K;L	M,M;Ah	aa;C	16(F),H;A(E)(H*1),H;r	K;C(H)(M*8),H;A	H,H;A	K,(E)(H*1);C	20(F),H;AB$2,(E)(H*1);aa:L	T,T;Ah	a0;C	16(F),H;A(E)(H*1),H;C(H)(T*8),H;A	H,H;r	K;A	K,(E)(H*1);C	20(F),K;AB$4,(E)(K*1);U	a0;ab:A$19,D
A D,r0+16(FP)
l

TEXT ·Fn24418(SB),$96-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),M;C-32(M),E;B	32(D),H;A	E,80(D);L	K,K;c	a6;L	F,F;c	a6;C	68(K),N;Q(N)(H*1),T;AK$1,T;AH	a6
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,56a;A	N,68a;C	1075(F),T;Q(T)(H*1),T;AK$6,T;AH	a2;C	2064(F),T;A(T)(H*1),T;L	T,T;c	a0;W$4,T;A(H)(T*1),T;L	T,T;AO	a2;B	·_consts+1464(SB),T;A(H)(T*1),T;L	T,T;AO	a2;U	a1;a0:B	·_consts+1464(SB),T;A(H)(T*1),T;L	T,T;AO	a2;a1:C	64(K),N;A(H)(N*1),N;C	24(K),T;A(T)(H*1),T;C-28(M),I;A	T,(H)(I*1);A	E,T;L	N,N;A$9844351,N;A$9607398,I;AM	I,N;A	N,(H)(T*1);A	F,K;A$8563117,F;A	E,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn24494(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),H
A	l1+12(FP),F
A	l0+8(FP),K
A	56a,M;A	68a,N;a2:C	64(K),E;A	E,64a;A(H)(E*1),T;L	T,T;c	a3;C	4(T),I;Q(H)(I*1),I;AK$5,I;AH	a3;A	T,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn24446(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),H
A	l1+12(FP),F
A	64a,E
A	l0+8(FP),K
A	56a,M;A	68a,N;a3:Q(H)(N*1),T;AB$1,T;v	R9B,(H)(N*1);C-12(M),T;C-8(M),I;B$0,(H)(I*1);A	T,T;A	K,(H)(T*1);A	K,O;B	O,80a;A(H)(O*1),S;L	S,S;c	aa;C-4(M),V;A(H)(V*1),Y;L	Y,Y;c	a4;A	Y,Y;A(H)(Y*1),Y;A	Y,(H)(V*1);L	Y,Y;R	ac;a4:A(I)(H*1),Y;C	16(K),O;A(H)(O*1),O;G	O,Y;Ad	a5;B	80a,O;U	aa;a5:C(S)(Y*4),S;U	a9;a6:A	M,80(D)
l
a7:
l
a8:W$4,S
A	l1+12(FP),F
a9:A	S,F;A(F)(H*1),F;L	F,F;R	ab;r	Y;G	O,Y;R	a8
A	l1+12(FP),F
B	80a,O;aa:Z	Y,Y;U	ac;ab:A	F,(H)(V*1);C	1(Y),O;A	O,(H)(I*1);B	80a,O;A	F,Y
A	l1+12(FP),F
ac:L	Y,Y;R	ag;ad:Q(H)(N*1),T;q$254,T;v	R9B,(H)(N*1);A(H)(E*1),E;L	E,E;c	ae;C	4(E),N;Q(H)(N*1),H;AK$5,H;AH	ae;A	E,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn24448(SB)
B	m+0(FP),D
G	40(D),$0;R	a7
A	l0+8(FP),K
ae:B D,(g);A K,8a;P ·gcasmFwdFn24536(SB)
B	m+0(FP),F
G	40(F),$0;R	a7;B	F,D;A	56a,M;U	a6;af:A	S,Y;ag:C	4(Y),S;A(S)(H*1),S;A(H)(S*1),S;L	S,S;R	ao;A(T)(H*1),S;A	S,V;A(V)(H*1),V;L	V,V;c	al;C-4(M),Y;A(H)(Y*1),O;L	O,O;c	ah;A	O,O;A(O)(H*1),O;A	O,(H)(Y*1);L	O,O;c	ah;A	O,S;B	80a,O;U	an;ah:A(I)(H*1),O;W$16,S;A(H)(S*1),S;G	S,O;Ad	ai;B	80a,O;U	al;ai:C(V)(O*4),V;U	ak;aj:W$4,V
A	l1+12(FP),F
ak:A	V,F;A(F)(H*1),F;L	F,F;R	am;r	O;G	S,O;R	aj
A	l1+12(FP),F
B	80a,O;al:Z	S,S;U	an;am:A	F,(H)(Y*1);r	O;A	O,(H)(I*1);B	80a,O;A	F,S
A	l1+12(FP),F
an:L	S,S;R	af;U	ad;ao:W$4,S;A(H)(S*1),S;L	S,S;c	ad;A	I,60a;B	T,72a;U	aq;ap:A	T,S;aq:A	S,52a;A	S,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn24419(SB)
B	m+0(FP),D
G	40(D),$0;R	a7
A	l0+8(FP),K
A	l1+12(FP),F
A	52a,M;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn24420(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),E;A	60a,H;B$0,(E)(H*1);B	72a,M
A	l0+8(FP),K
A	K,(E)(M*1);B	80a,N;A(E)(N*1),T;L	T,T;R	ar;A	56a,I;U	av;ar:A	56a,I;C-4(I),O;A(E)(O*1),S;L	S,S;c	as;A	S,S;A(E)(S*1),S;A	S,(E)(O*1);L	S,S;R	ax;as:A(E)(H*1),S;C	16(K),V;A(E)(V*1),V;G	V,S;AC	av;C(T)(S*4),T;U	au;at:W$4,T;au:A	T,Y;A(Y)(E*1),Y;L	Y,Y;R	aw;r	S;G	V,S;R	at;av:Z	S,S;U	ax;aw:A	Y,(E)(O*1);C	1(S),T;A	T,(E)(H*1);A	Y,S;ax:L	S,S;R	az;U	b7;ay:A	V,S;az:C	4(S),T;A(T)(E*1),T;A(E)(T*1),T;L	T,T;R	b6;A(E)(M*1),T;A	T,O;A(O)(E*1),O;L	O,O;c	b3;C-4(I),S;A(E)(S*1),V;L	V,V;c	b0;A	V,V;A(V)(E*1),V;A	V,(E)(S*1);L	V,V;R	b5;b0:A(E)(H*1),V;W$16,T;A(E)(T*1),T;G	T,V;AC	b3;C(O)(V*4),O;U	b2;b1:W$4,O;b2:A	O,Y;A(Y)(E*1),Y;L	Y,Y;R	b4;r	V;G	T,V;R	b1;b3:Z	V,V;U	b5;b4:A	Y,(E)(S*1);C	1(V),T;A	T,(E)(H*1);A	Y,V;b5:L	V,V;R	ay;U	b9;b6:W$4,T;A(E)(T*1),T;L	T,T;R	ap;U	b8;b7:
A	l1+12(FP),F
A	I,M;A	68a,N;B	E,H;A	64a,E;U	ad;b8:
A	l1+12(FP),F
A	I,M;A	68a,N;B	E,H;A	64a,E;U	ad;b9:
A	l1+12(FP),F
A	I,M;A	68a,N;B	E,H;A	64a,E;U	ad

TEXT ·Fn25024(SB),$72-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),H;C	200(K),M;A(M)(H*1),M;C	200(K),N;A	N,48a;L	M,M;R	a0;B D,(g);A K,8a;P ·gcasmFwdFn25020(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a1;L	D,D;R	a2;B	32(F),H;A	48a,N;A	N,T;A(T)(H*1),M;B	F,D
A	l1+12(FP),F
A	l0+8(FP),K
a0:A	F,T;A(H)(T*1),T;W$8,T;Q(H)(T*1),T;AK$0,T;AH	ae;L	M,M;c	a3;A	M,E;U	ao;a1:Z	D,D
A D,r0+16(FP)
l
a2:
A D,r0+16(FP)
l
a3:B	·_consts+1472(SB),M;B	·_consts+1480(SB),T;d	H,T;J(T),T;B	64(D),I;A(M)(H*1),H;k	I,T;AC	an;B	56(D),M;y$4,T;B(T)(M*1),I;B	8(T)(M*1),E;B	Ty4(SB),M;k	I,M;R	am;B(E),M;A$1,K;A	H,F;j$-24;P	M;j$24
B	m+0(FP),H
G	40(H),$0;R	a1;B	32(H),M;L	D,D;R	a4;A$27,F;U	a7;a4:C	12(D),N;A$3,(M)(N*1);A	D,T;A$24604968,(M)(T*1);C	8(D),T;A	D,(M)(T*1);B	·_consts+1488(SB),T;d	T,M;J(M),M;B	64(H),T;k	T,M;AC	al;B	56(H),T;y$4,M;B(M)(T*1),I;B	8(M)(T*1),E;B	Ty4(SB),K;k	I,K;R	ak;A	D,52a;A	N,60a;B(E),M
A	l0+8(FP),K
A	D,F;B	H,D;j$-24;P	M;j$24
B	m+0(FP),H
G	40(H),$0;R	a1;B	32(H),M;L	D,D;R	a6;A	48a,F;A	F,E;A(E)(M*1),K;L	K,K;R	a5;A	F,D;Z	K,K;U	ad;a5:A	60a,H;A(H)(M*1),H;C	12(K),N;A(N)(M*1),N;G	N,H;AE	ab;A	F,D;U	ad;a6:A	D,F;A	52a,D;a7:d	·_consts+1496(SB),M;J(M),M;B	64(H),N;k	N,M;AC	a9;B	56(H),N;y$4,M;B(M)(N*1),T;B	8(M)(N*1),E;B	Ty5(SB),K;k	T,K;R	a8;A	F,56a;B(E),F;A	D,K;B	H,D;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;R	a1;A	56a,D
A D,r0+16(FP)
l
a8:B	T,D;B	Ty1(SB),F;P	Tsig(SB);a9:P	Tbnd(SB);aa:A	N,K;ab:C	4(K),N;A(N)(M*1),N;L	N,N;c	ac;C	12(N),T;A(T)(M*1),T;G	T,H;AE	aa;C	4(K),H;A	F,D;A	N,K;A	H,F;U	ad;ac:C	4(K),N;A	F,D;Z	K,K;A	N,F;ad:A	52a,N;C	4(N),T;A	K,(M)(T*1);A	F,F;A	N,(M)(F*1);A(E)(M*1),F;A	D,N;B	M,H;A	F,M
A	l1+12(FP),F
ae:L	M,M;c	af;C	12(F),E;A(H)(E*1),E;C	12(M),K;A(H)(K*1),K;G	K,E;AE	ai;U	ag;af:Z	M,M;ag:C	4(F),E;A	M,(H)(E*1);A	N,E;A	F,(H)(E*1);Z	D,D;U	a2;ah:A	K,M;ai:C	4(M),K;A(H)(K*1),K;L	K,K;c	aj;C	12(K),N;A(H)(N*1),N;G	N,E;AE	ah;C	4(M),N;A	K,M;U	ag;aj:C	4(M),N;Z	M,M;U	ag;ak:B	I,D;B	Ty1(SB),F;P	Tsig(SB);al:P	Tbnd(SB);am:B	I,D;B	M,K;B	Ty1(SB),F;P	Tsig(SB);an:P	Tbnd(SB);ao:A	M,T;A(H)(T*1),T;G	T,$24604968;c	ap;W$4,M;A(H)(M*1),M;L	M,M;R	ao;U	a3;ap:A	E,M;U	ae

TEXT ·Fn25122(SB),$96-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),H;A	96(D),M;A	H,N;u	M,H;G	H,$65536;AQ	a0;P Hp0(SB);U	al;a0:B	32(D),H;C-272(N),M;A	M,80(D);C	16(K),T;B	·_consts+1480(SB),I;d	H,I;J(I),I;B	64(D),O;A(T)(H*1),H;k	O,I;AC	ak;B	56(D),T;y$4,I;B(I)(T*1),O;B	8(I)(T*1),E;B	Ty4(SB),T;k	O,T;R	aj
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	N,84a;A	M,68a;A	H,72a;B(E),H;A$1,K;A$336,F;j$-32;P	H;j$32
B	m+0(FP),H
G	40(H),$0;R	ac;L	D,D;R	a1;A$27,D;U	ae;a1:A	D,76a;A	72a,K;A$8746177,F;A	D,M;B	H,D;A$16444,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn25190(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ac;L	D,D;c	a2;B	E,H;A$27,D;U	ae;a2:B	32(E),H
A	l0+8(FP),K
C	1056(K),M;s(H)(M*1),M;A	76a,N;C	256(N),T;A(T)(H*1),I;L	M,M;A$512,F;AM	M,F;A	F,64a;G	F,$512;A$512,M;A	F,O;CMOVLLS	M,O;L	I,I;R	a4;B	·_consts+1480(SB),M;d	M,H;J(H),H;B	64(E),M;k	M,H;AC	ai;B	56(E),M;y$4,H;B(H)(M*1),D;B	8(H)(M*1),H;B	Ty4(SB),M;k	D,M;R	ah;A	T,80a;A	O,60a;B(H),M;C	4(O),F;B	E,D;A$1,K;B	H,E;j$-32;P	M;j$32
B	m+0(FP),H
G	40(H),$0;R	ac;B	32(H),M;A	80a,N;A	D,(M)(N*1);L	D,D;R	a3;A$27,D;U	ae;a3:A	64a,F;B	H,E
A	l0+8(FP),K
A	76a,N;A	60a,O;B	M,H;a4:C	260(N),M;A(M)(H*1),T;L	T,T;R	a6;B	·_consts+1480(SB),T;d	T,H;J(H),H;B	64(E),T;k	T,H;AC	ag;B	56(E),T;y$4,H;B(H)(T*1),D;B	8(H)(T*1),H;B	Ty4(SB),T;k	D,T;R	af;A	M,80a;B(H),M;C	4(O),F;B	E,D;A$1,K;B	H,E;j$-32;P	M;j$32
B	m+0(FP),H
G	40(H),$0;R	ac;B	32(H),F;A	80a,E;A	D,(F)(E*1);L	D,D;R	a5;A$27,D;U	ae;a5:B	H,E
A	l0+8(FP),K
A	76a,N;B	F,H;A	64a,F;a6:A	72a,M;L	M,M;c	a7;C	440(M),T;AB$4,(H)(T*1);a7:C	280(N),T;A	K,(H)(T*1);W$216,M;A(H)(M*1),M;C	284(N),T;A	T,80a;A	M,(H)(T*1);C	264(N),M;A$0,(H)(M*1);C	272(N),M;A$-100,(H)(M*1);C	324(N),M;A$512,(H)(M*1);C	328(N),M;A	F,(H)(M*1);B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn24335(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ac;L	D,D;R	a8;B	F,H;A$2,D;U	ae;a8:A	D,56a;B	32(F),E;A	D,H;A(H)(E*1),H;A	76a,K;A	K,M;AP	H,(E)(M*1);B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn25128(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ac;L	D,D;c	a9;B	F,H;U	ae;a9:B	32(F),E;A	72a,H;C	441(H),N;Q(E)(N*1),N;AK$4,N;AE	aa;A	80a,H;A(H)(E*1),K;A	56a,H;W$12,H;A(H)(E*1),M;B	F,D;A	76a,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn14020(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ac;B	32(E),H;L	D,D;R	ab;A	72a,F;W$440,F;AB$4096,(H)(F*1);B	E,F;B	H,E;aa:
A	l1+12(FP),K
A	K,K;v$1,(E)(K*1);B	F,H;Z	D,D;U	ae;ab:B	·_consts+176(SB),N;A(N)(H*1),K;A	84a,F;W$-256,F;B	E,D;A$256,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn25408(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ac;B	32(E),H;A	68a,M;A	M,N;A	D,(H)(N*1);B	E,D
A	l0+8(FP),K
A$8620705,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),E
G	40(E),$0;c	ad;ac:Z	D,D
A D,r0+16(FP)
l
ad:B	E,H;A$7,D;ae:A	84a,F;A	F,80(H)
A D,r0+16(FP)
l
af:B	T,K;B	Ty1(SB),F;P	Tsig(SB);ag:P	Tbnd(SB);ah:B	M,K;B	Ty1(SB),F;P	Tsig(SB);ai:P	Tbnd(SB);aj:B	O,D;B	T,K;B	Ty1(SB),F;P	Tsig(SB);ak:P	Tbnd(SB);al:Ak	D,D;U	al

TEXT ·Fn252(SB),$152-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),H;A	H,100a;C-16(H),M;A	M,80(D);C	4(K),N;A(N)(E*1),N;G	N,$1;c	a3;G	N,$2;c	a1;G	N,$3;R	a7;C	8(K),F;A(E)(F*1),F;A(F)(E*1),K;A	K,68a;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	D,88a;C	28(D),K;q$-8,K
B	m+0(FP),D
B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a4;B	32(F),E;C	16(D),H;A	88a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B$94489280513,N;B	N,(E)(H*1);L	M,M;c	a0;A	D,84a;B	E,136a;C	20(D),K;B	F,D;A	68a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	84a,D
B	m+0(FP),F
B	136a,E;A	88a,M;a0:C(D)(M*1),K;C	20(K),K;A	K,K;v$0,(E)(K*1);U	a6;a1:C	16(K),F;A(F)(E*1),K;A	K,60a;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	D,80a;C	28(D),K;q$-8,K
B	m+0(FP),D
B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a4;B	32(F),E;C	16(D),H;A	80a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B$94489280513,N;B	N,(E)(H*1);L	M,M;c	a2;A	D,76a;B	E,136a;C	20(D),K;B	F,D;A	60a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	76a,D
B	m+0(FP),F
B	136a,E;A	80a,M;a2:C(D)(M*1),K;C	20(K),K;A	K,K;v$0,(E)(K*1);U	a6;a3:A	M,96a;C	8(K),F;B(E)(F*1),F;B	F,120a;B D,(g);P ·gcasmFwdFn11437(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	a4;A	D,92a;B	32(F),F;B	F,136a;C	8(D),E;B$0,(F)(E*1);A	D,E;B$94489280513,H;B	H,(F)(E*1);C	16(D),E;A	E,116a;A	100a,H;C-4(H),M;C-12(H),N;A	N,112a;A	96a,N;A	N,N;B	N,128a;W$-8,H;A	H,108a;C	20(D),H;A	H,104a;B	120a,H;B	H,N;Aa$63,H;B$-8608480567731124087,D;A	E,K;BE	N;d	N,E;Aa$5,E;Ag	H,E;w$60,E,E;B	N,D;Ag	E,N;B	N,E;Al$31,N;A	N,H;Z	E,N;u	H,N;Af	E,E;A$10,E;A$7,H;AT	H,E;A	E,72a;A$9091460,H;A$9091448,T;AT	T,H;A	H,64a;AD	E;A	E,(F)(K*1);A	N,(F)(M*1);A$3600,K;B D,(g);B K,8a;P ·gcasmH204(SB);B 16a,D;B	D,F;Al$31,D;A	D,E;Z	F,D;u	E,D;A	112a,E;B	136a,H;A	D,(H)(E*1);w$3600,F,F;B	120a,E;B	E,M;Ag	F,E;AG	E,D;Af	M,M;A$43,F;A$45,E;AN	E,F;B	128a,E;A	F,(H)(E*1);A$60,K;A D,(g);A K,4a;P Hp205(SB);J 8a,D;AG	D,F;A	F,E;Al$31,F;Z	F,E;u	F,E;A	108a,F;B	136a,H;A	E,(H)(F*1)
B	m+0(FP),D
A	104a,K;A	72a,F;A	64a,M;A	96a,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn11088(SB);J 24a,D
B	m+0(FP),F
G	40(F),$0;c	a5;a4:
l
a5:B	32(F),E;A	116a,K;A	D,(E)(K*1);A	92a,D;a6:
A	l1+12(FP),K
C	8(K),H;A$262,(E)(H*1);A	K,K;A	D,(E)(K*1);B	F,D;A	100a,H;a7:A	H,80(D)
l

TEXT ·Fn253(SB),$112-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	28(K),T;A(E)(T*1),T;G	T,$1;R	a5;C	56(K),T;Q(T)(E*1),T;G	T,$7;c	a0;C	48(K),E;A$9,F;A$1,K;A$6,H;U	a6;a0:C	16(K),H;A	H,100a;C	48(K),N;A(N)(E*1),K;A	K,88a;A(H)(E*1),E;A	E,68a;A$8916319,F;A$13,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13251(SB);J 24a,D;L	D,D;R	a1
B	m+0(FP),E
U	a4;a1:A	D,84a
B	m+0(FP),D
A	88a,K;A$8926112,F;A$8,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13251(SB);J 24a,D;L	D,D;R	a2
B	m+0(FP),E
U	a4;a2:
B	m+0(FP),E
B	32(E),H;A	84a,N;C	8(N),T;Q(T)(H*1),T;G	T,$4;R	a4;A	N,N;B(N)(H*1),N;d$-4,N;k	N,$-3;AE	a4;C	8(D),N;Q(N)(H*1),N;G	N,$6;R	a4;A	D,F;A(F)(H*1),K;A	K,80a;C	16(K),F;A(F)(H*1),F;A	F,96a;W$20,K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	96a,F;G	D,F;c	a3
B	m+0(FP),E
U	a4;a3:A	68a,K;W$-24,K
B	m+0(FP),D
A	80a,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn247(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a7;L	D,D;c	a4;B	32(E),H;A	88a,N;C	20(N),T;A(T)(H*1),T;L	T,T;c	a8;C	16(N),I;A(I)(H*1),I;Z	D,D;U	aa;a4:B	E,D;Z	K,K;A$8521981,F;A	K,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	a7
l
a5:A$1,K;A	K,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;A$1,F;Z	K,K;Z	H,H;Z	E,E;a6:Z	M,M;A	E,N;A	K,E;A	F,K;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	a7
l
a7:
l
a8:
l
a9:AD	T;A	O,I;aa:C	8(N),O;Q(O)(H*1),O;AK$2,O;AH	ab;C	16(I),O;U	ac;ab:C	24(I),S;A(S)(H*1),D;C	32(I),O;ac:L	D,D;c	ag;C	8(I),S;Q(S)(H*1),S;L	S,S;c	ag;G	S,$10;c	ag;A	O,92a;A	T,72a;C	16(D),S;A(S)(H*1),S;G	S,$8;R	ad;C	20(D),S;B(H)(S*1),S;B$7308901816747256180,V;k	S,V;c	ag;U	af;ad:G	S,$13;R	af;C	20(D),S;B(H)(S*1),S;C	25(D),V;A	V,V;B(H)(V*1),V;B$7308901816747256180,Y;XORQ	Y,S;B	E,F;B$7309475735945965167,E;XORQ	E,V;An	V,S;Af	S,S;R	ae;B	F,E;U	ag;ae:B	F,E;af:A	D,76a;A	100a,N;A(H)(N*1),K;A	D,F;A	I,M;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn208(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),H;A	76a,D
B	m+0(FP),E
A	88a,N;A	72a,T;A	92a,O;ag:G	T,$1;R	a9;U	a8

TEXT ·Fn25721(SB),$48-36
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
C	4(K),T;d	32(D),T;J(T),T;B	64(D),I;k	I,T;AC	ak;B	56(D),I;y$4,T;B(T)(I*1),O;B	8(T)(I*1),E;B	Ty4(SB),T;k	O,T;R	aj
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
B(E),H;AJ$2,N;C(N)(N*2),M;C	1(M),M;A	K,F;A	M,K;P	H
B	m+0(FP),H
G	40(H),$0;R	a3;B	32(H),M
A	l1+12(FP),N
A	N,N;A	D,(M)(N*1);L	D,D;c	a1
A	l4+24(FP),T
L	T,T;c	a0
A	l3+20(FP),I
A	I,F;Z	E,E;Z	K,K;U	a7;a0:Z	D,D;U	a6;a1:
A	l0+8(FP),F
C	376(F),N;Q(N)(M*1),N;AK$0,N;AH	a2;C	368(F),N;C	12(F),T;d	M,T;J(T),T;B	64(H),I;A(N)(M*1),K;k	I,T;AC	a5;B	56(H),M;y$4,T;B(T)(M*1),D;B	8(T)(M*1),E;B	Ty0(SB),M;k	D,M;R	a4;B(E),M;B	H,D;P	M
B	m+0(FP),H
G	40(H),$0;R	a3;B	32(H),M
A	l0+8(FP),F
a2:C	368(F),E;A$8857967,(M)(E*1);W$372,F;A$4294967290,E;B	E,(M)(F*1);A$-6,D
A D,r0+32(FP)
l
a3:Z	D,D
A D,r0+32(FP)
l
a4:B	M,K;B	Ty1(SB),F;P	Tsig(SB);a5:P	Tbnd(SB);a6:
A	l2+16(FP),F
A	F,F;A	D,(M)(F*1);Z	D,D
A D,r0+32(FP)
l
a7:A	I,O;Q(O)(M*1),O;B	·_consts+1504(SB),S;C(S)(O*2),O;A	O,O;d	M,O;AG(O),O;L	O,O;Ah	ac;A	K,S;Al$31,K;AJ$30,K;C(K)(S*1),V;q$-4,V;A	S,Y;u	V,S;G	S,$1;AI	a9;L	S,S;R	a8;AF$2,O;C(E)(D*1),S;A	S,S;v	R11B,(M)(S*1);U	ab;a8:G	S,$1;R	ab;A	O,S;AF$4,O;C(E)(D*1),V;C(E)(D*1),K;C	1(K),K;A	K,K;v	R11B,(M)(K*1);AJ$4,S;A	V,O;Q(O)(M*1),V;AB	V,S;v	R12B,(M)(O*1);r	E;U	ab;a9:G	S,$2;R	aa;A	O,S;AF$6,O;C(E)(D*1),V;C(E)(D*1),K;C	1(K),K;A	K,K;v	R11B,(M)(K*1);AJ$2,S;A	V,O;Q(O)(M*1),V;AB	V,S;v	R12B,(M)(O*1);r	E;U	ab;aa:C(E)(D*1),S;A	S,S;Q(M)(S*1),V;AB	V,O;v	R11B,(M)(S*1);r	E;ab:C	1(Y),K;ac:r	I;C(T)(F*1),O;G	I,O;AE	a7;q$-2147483645,K;G	K,$1;c	ad;A	E,D;U	a6;ad:
A	l0+8(FP),F
C	12(F),T;z(M)(T*1),I;J(I),I;B	64(H),O;A(N)(M*1),K;k	O,I;AC	ai;B	56(H),M;y$4,I;B(I)(M*1),D;B	8(I)(M*1),E;B	Ty0(SB),M;k	D,M;R	ah;B	N,32a;A	T,28a;B(E),M;B	H,D;P	M
B	m+0(FP),D
G	40(D),$0;R	a3;B	32(D),H;B	32a,M;A$0,(H)(M*1)
A	l0+8(FP),F
C	376(F),M;Q(M)(H*1),M;AK$0,M;AH	ae;C	368(F),M;A	28a,N;d	H,N;J(N),N;B	64(D),T;A(M)(H*1),K;k	T,N;AC	ag;B	56(D),H;y$4,N;B(N)(H*1),M;B	8(N)(H*1),E;B	Ty0(SB),H;k	M,H;R	af;B(E),H;P	H
B	m+0(FP),H
G	40(H),$0;R	a3;B	32(H),H
A	l0+8(FP),F
ae:C	368(F),E;A$9393119,(H)(E*1);W$372,F;A$4294967262,E;B	E,(H)(F*1);A$-34,D
A D,r0+32(FP)
l
af:B	M,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ag:P	Tbnd(SB);ah:B	M,K;B	Ty1(SB),F;P	Tsig(SB);ai:P	Tbnd(SB);aj:B	O,D;B	T,K;B	Ty1(SB),F;P	Tsig(SB);ak:P	Tbnd(SB);Ak	D,D

TEXT ·Fn26148(SB),$72-24
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
B	32(D),E;C	16(H),N;A	N,44a;A$-1,(E)(N*1);C	36(K),T;d	E,T;J(T),I;A	F,D;B	I,F;A$-1,O;AF	F,O;J	O,O;NOTQ	O;W	O,D;W	M,O;C	20(H),S;A(E)(S*1),S;Al	F,D;Al	F,O;L	S,S;c	a0;C	24(H),K;A(E)(K*1),K;J	O,I;J	K,F;A$1,S;AF	F,S;J	S,S;d	S,I;AD	I;Al	F,I;C	60(H),S;Z	F,F;Z	V,V;U	a8;a0:A	H,M;A(E)(M*1),M;A$-1,K;U	a2;a1:B	I,F;A	T,K;a2:C	1(K),T;J	T,S;B	S,F;A$1,V;AF	F,V;G	M,V;AI	a1;B	I,48a;C	24(H),S;A	T,(E)(S*1);C	64(H),T;L	M,M;A$0,S;AW	M,S;Z	F,F;A$65536,K;A$1,V;U	a4;a3:A	T,Y;A(E)(Y*1),Y;C-4(T),N;A	N,N;u(E)(N*1),Y;A	Y,28a;C-1(M),N;C	1(F),I;W$4,T;G	V,Y;AW	V,Y;A	Y,V;A	28a,Y;G	K,Y;AN	K,Y;G	F,N;AN	Y,K;A	44a,N;A	I,F;B	48a,I;a4:G	F,S;R	a3;B	E,56a;A	M,36a;A	K,32a;C	56(H),M;A(E)(M*1),E;IMULL	O,D;W$12,H;A	H,40a;C	1(E),H;L	E,E;A$0,E;AM	H,E;J	E,F;Al	F,D;A	V,K;A D,(g);A K,4a;P Hp205(SB);J 8a,D;G	D,$1;A$1,E;CMOVLLE	E,D;A	40a,E;B	56a,H;A	D,(H)(E*1);A	36a,E;G	E,$2;Ah	a6;B	48a,F;A	32a,D;AF	F,D;a5:A	44a,F;A	D,(H)(F*1);a6:
l
a7:A	S,Y;A	F,(E)(Y*1);W	I,F;W$4,S;r	V;a8:G	F,O;Ah	a7;A	H,Y;A	V,(E)(Y*1);A	S,S;A	O,(E)(S*1);C	56(H),O;A(E)(O*1),O;u	K,O;C	44(H),K;C	32(H),S;W$12,H;L	O,O;A$0,Y;AW	O,Y;A	Y,(E)(K*1);J(T),F;AF	F,I;J	Y,F;Al	F,D;G	M,I;AW	I,M;A	M,(E)(S*1);A	D,(E)(H*1);G	V,$1;AC	a6;B	E,H;A	M,D;U	a5

TEXT ·Fn26915(SB),$120-36
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
J l5+28(FP),T
B	32(D),E;A	80(D),I;A	I,60a;C-32(I),O;A	O,72a;A	O,80(D);C-4(I),S;A	S,92a;A$0,(E)(S*1);C-8(I),V;A	V,88a;A$0,(E)(V*1);C-12(I),Y;A	Y,84a;A$0,(E)(Y*1);L	M,M;R	a0;B	D,104a;Z	D,D;A	D,68a;B	104a,D;U	a4;a0:A	80(D),M;A	M,56a;C-16(M),N;A	N,80(D);C-8(M),N;A	N,80a;B$0,(E)(N*1);W$-8,M;C-4(I),H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn26907(SB);J 24a,D
B	m+0(FP),E
B	32(E),N;L	D,D;c	a1;A	60a,H;A$7,D;U	a3;a1:A	80a,T;B(T)(N*1),T;A$4294967295,I;k	T,I;AC	a2;A	60a,H;A$7,D;U	a3;a2:A	60a,H;C-12(H),I;A	I,I;A	T,(N)(I*1);Z	D,D;a3:A	56a,T;A	T,80(E);L	D,D;R	an;A	92a,T;A(T)(N*1),I;B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),M
A	l5+28(FP),T
A	72a,O;A	92a,S;A	88a,V;A	84a,Y;B	N,E;A	I,68a
A	l4+24(FP),N
A	60a,I;a4:C-16(I),M;A$0,(E)(M*1);C-24(I),M;B$0,(E)(M*1);C-28(I),M;C(F)(K*1),V;A	V,(E)(M*1);A	O,V;A	68a,O;W	K,O;A	O,(E)(V*1);L	H,H;R	a5;A$8,M;U	ae;a5:A(M)(E*1),V;u	O,V;L	V,V;AI	a6;A$7,M;U	ae;a6:A	V,64a;A	H,F;B	F,96a;A$1,(E)(F*1);A	72a,K;B D,(g);A K,8a;P ·gcasmFwdFn26909(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aa;L	D,D;c	a7;B	32(F),E;B	F,D
A	l1+12(FP),F
A	l0+8(FP),K
A	l3+20(FP),H
A	l4+24(FP),N
A	l5+28(FP),T
A	60a,I;A	92a,S;A	84a,Y;A$7,M;U	ae;a7:B	F,D;A	72a,K;A$4,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn26910(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),F
A	l3+20(FP),H
W$4,H;v	AL,(F)(H*1);B	E,D;A	72a,K;B D,(g);A K,8a;P ·gcasmFwdFn26909(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aa;B	32(F),E
A	l3+20(FP),H
W$12,H;A	H,80a;A	D,(E)(H*1);B	F,D;A	72a,K;B D,(g);A K,8a;P ·gcasmFwdFn26909(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aa;B	32(F),E
A	l3+20(FP),N
C	8(N),T;A	D,(E)(T*1)
A	l2+16(FP),T
AB	D,T;L	T,T;R	a8;B	F,D
A	l1+12(FP),F
A	l0+8(FP),K
A	N,H
A	l4+24(FP),N
A	l5+28(FP),T
A	60a,I;A	92a,S;A	84a,Y;A$5,M;U	ae;a8:B	F,D;A	72a,K;B D,(g);A K,8a;P ·gcasmFwdFn26909(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E;A	80a,N;A(N)(E*1),N;L	N,N;c	ac;A	64a,N;G	N,$1;R	a9
A	l1+12(FP),F
A	l0+8(FP),K
A	l3+20(FP),H
A	l4+24(FP),N
A	l5+28(FP),T
A	60a,I;A	92a,S;A	84a,Y;A$7,M;U	ae;a9:B	96a,H;r(E)(H*1);A	72a,K;A$3,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn26910(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),H
A	l3+20(FP),M
W$16,M;A	D,(H)(M*1);B	E,D;A	72a,K;A$2,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn26910(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),H
A	l3+20(FP),M
W$20,M;A	D,(H)(M*1);B	E,D;A	72a,K;A$3,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn26910(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;c	ab;aa:Z	D,D
A D,r0+32(FP)
l
ab:B	32(D),E
A	l3+20(FP),N
U	ad;ac:
A	l3+20(FP),N
C	16(N),T;B$0,(E)(T*1);ad:
A	l1+12(FP),F
A	l0+8(FP),K
A	N,H
A	l4+24(FP),N
A	l5+28(FP),T
A	60a,I;A	92a,S;A	84a,Y;Z	M,M;ae:L	M,M;c	af;B	D,E;A	I,H;A	M,D;U	an;af:C	8(H),O;A(E)(O*1),O;L	O,O;R	ah;A(E)(Y*1),F;A	H,K;A(E)(K*1),K;G	K,F;AC	ag;B	D,E;A	I,H;A$7,D;U	an;ag:A	N,M;u	K,F;A	F,(E)(M*1);Z	F,F;U	am;ah:A(E)(S*1),N;A	H,T;W(E)(T*1),N;A	80(D),M;A	M,76a;C-16(M),T;A	T,80(D);C-8(M),T;A	T,84a;B$0,(E)(T*1);W	N,K;u	N,F;W$-8,M;C-8(I),H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn26907(SB);J 24a,D
B	m+0(FP),E
B	32(E),N;L	D,D;c	ai;A$7,D;U	ak;ai:A	84a,F;B(F)(N*1),F;A$4294967295,K;k	F,K;AC	aj;A$7,D;U	ak;aj:
A	l4+24(FP),K
A	K,K;A	F,(N)(K*1);Z	D,D;ak:A	76a,F;A	F,80(E);L	D,D;c	al;A	60a,H;U	an;al:A	88a,F;A(F)(N*1),F;B	E,D
A	l3+20(FP),H
A	l5+28(FP),T
A	60a,I;A	92a,S;B	N,E;am:A	H,K;A(E)(K*1),K;A	T,H;W(E)(S*1),K;W	K,F;A	F,(E)(H*1);B	D,E;A	I,H;Z	D,D;an:A	H,80(E)
A D,r0+32(FP)
l

TEXT ·Fn2764(SB),$144-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	28(K),T;A(T)(E*1),T;G	T,$2;R	af
A	F,l1+12(FP)
C	56(K),T;Q(T)(E*1),T;C	48(K),I;G	T,$6;R	a0;A	I,T;A(T)(E*1),T;U	a2;a0:
A	K,l0+8(FP)
A	I,100a;A	I,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11520(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ah;L	D,D;R	a1;A$1,D;A	100a,F;U	ae;a1:B	32(E),T
A	l1+12(FP),F
A	l0+8(FP),K
B	T,E;A	D,T
B	m+0(FP),D
a2:C	72(K),I;Q(I)(E*1),I;W$64,K;G	I,$6;R	a3;A	K,I;A(E)(I*1),I;U	a4;a3:A	K,92a;A	T,96a;A$2,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11520(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ah;L	D,D;c	ad;B	32(E),T
A	l1+12(FP),F
B	T,E;A	D,I
B	m+0(FP),D
A	96a,T;a4:C	16(T),O;A(O)(E*1),O;G	O,$1025;AH	ac;L	O,O;c	ab;C	16(I),O;A(O)(E*1),O;G	O,$4097;AH	aa;B	·_consts+176(SB),O;A(E)(O*1),O;C	20(I),K;G	I,$-20;R	a5;Z	H,H;U	a6;a5:A	O,124a;A	K,108a;A	I,120a;C	20(T),E;A	K,F;Z	M,M;Z	H,H;A$5,N;A	E,K;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;A N,32a;P ·gcasmFwdFn14224(SB);J 40a,D
B	m+0(FP),E
G	40(E),$0;R	ah;B	32(E),F;A	108a,K;A	120a,I;A	124a,O;B	F,E;A	D,H
B	m+0(FP),D
A	l1+12(FP),F
a6:B	·_consts+176(SB),M;A	O,(E)(M*1);L	H,H;A	K,M;AM	H,M;G	M,K;R	a8;A	F,D;A	I,(E)(D*1);C	4(I),D;Q(D)(E*1),D;AK$6,D;AH	a7;C	8(F),D;A$6,(E)(D*1)
l
a7:A	I,D;r(E)(D*1);C	8(F),D;A$262,(E)(D*1)
l
a8:A	M,104a;A	M,K;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	D,116a;C	28(D),K;q$-8,K
B	m+0(FP),D
B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ah;B	32(F),E;C	16(D),H;A	116a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B$94489280513,N;B	N,(E)(H*1);L	M,M;c	a9;A	D,112a;B	E,128a;C	20(D),K;B	F,D;A	104a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	112a,D;B	128a,E;A	116a,M;a9:
A	l1+12(FP),F
C	8(F),K;A$262,(E)(K*1);A	F,F;A	D,(E)(F*1);C(D)(M*1),D;C	20(D),D;A	D,D;v$0,(E)(D*1)
l
aa:A$2,K;A$8841766,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),E
G	40(E),$0;R	ah
l
ab:A$1,K;B D,(g);A K,8a;P ·gcasmFwdFn11516(SB)
B	m+0(FP),F
G	40(F),$0;R	ah
l
ac:A$1,K;A$8841766,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),E
G	40(E),$0;R	ah
l
ad:A$2,D;A	92a,F;ae:A$9,K;A$4,H;U	ag;af:A$2,K;A	K,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	ah;B	D,E;A$1,K;Z	D,D;Z	H,H;Z	F,F;ag:Z	M,M;A	F,N;A	D,F;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	ah
l
ah:
l

TEXT ·Fn2794(SB),$144-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),N;A	N,96a;C-32(N),T;A	T,80(D);C-8(N),I;B$10,(E)(I*1);C	28(K),O;A(O)(E*1),E;C-3(E),O;G	O,$-3;Ad	a0;A$1,K;A$2,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	b4;A$1,F;Z	E,E;Z	K,K;U	b2;a0:
A	K,l0+8(FP)
A	F,l1+12(FP)
A	T,92a;A	I,100a;A	E,68a;W$48,K;A	K,84a;C-12(N),F;A$1,M;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn2785(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	b4;B	32(E),T;L	D,D;R	al;B	·_consts+168(SB),I;A(I)(T*1),I;L	I,I;R	ak
A	l0+8(FP),H
W$56,H;Q(H)(T*1),H;G	H,$10;R	a1;A	84a,N;A	N,I;A(I)(T*1),K;C	16(K),I;Q(I)(T*1),H;W$8,K;U	a2;a1:A	84a,N;A	N,K;a2:Q	SIB,H;W$-2,H;J	H,H;k	H,$17;Ad	ai;z ·Fn2794_jt298(SB),D;U(D)(H*8);t$0x0F;t$0x1F;t$0x80;AR$0xEDFC8158;t$0x0F;t$0x1F;t$0x80;AR$0x12037EA7;U a3;t$0x0F;t$0x1F;t$0x80;AR$0xEDFF9AE1;t$0x0F;t$0x1F;t$0x80;AR$0x1200651E;U a4;t$0x0F;t$0x1F;t$0x80;AR$0xEE02A1B9;t$0x0F;t$0x1F;t$0x80;AR$0x11FD5E46;U a5;t$0x0F;t$0x1F;t$0x80;AR$0xEE05C3C1;t$0x0F;t$0x1F;t$0x80;AR$0x11FA3C3E;U a6;t$0x0F;t$0x1F;t$0x80;AR$0xEE05B110;t$0x0F;t$0x1F;t$0x80;AR$0x11FA4EEF;U a7;t$0x0F;t$0x1F;t$0x80;AR$0xEE07FCFE;t$0x0F;t$0x1F;t$0x80;AR$0x11F80301;U a8;t$0x0F;t$0x1F;t$0x80;AR$0xEE0B1321;t$0x0F;t$0x1F;t$0x80;AR$0x11F4ECDE;U a9;t$0x0F;t$0x1F;t$0x80;AR$0xEE1431DB;t$0x0F;t$0x1F;t$0x80;AR$0x11EBCE24;U aa;t$0x0F;t$0x1F;t$0x80;AR$0x110AB0AC;t$0x0F;t$0x1F;t$0x80;AR$0xEEF54F53;U af;t$0x0F;t$0x1F;t$0x80;AR$0xEE142290;t$0x0F;t$0x1F;t$0x80;AR$0x11EBDD6F;U ab;t$0x0F;t$0x1F;t$0x80;AR$0xEE16754A;t$0x0F;t$0x1F;t$0x80;AR$0x11E98AB5;U ac;t$0x0F;t$0x1F;t$0x80;AR$0x110DD467;t$0x0F;t$0x1F;t$0x80;AR$0xEEF22B98;U ad;t$0x0F;t$0x1F;t$0x80;AR$0x110DC882;t$0x0F;t$0x1F;t$0x80;AR$0xEEF2377D;U ae;t$0x0F;t$0x1F;t$0x80;AR$0x11130897;t$0x0F;t$0x1F;t$0x80;AR$0xEEECF768;U ag;t$0x0F;t$0x1F;t$0x80;AR$0x1110C375;t$0x0F;t$0x1F;t$0x80;AR$0xEEEF3C8A;U ah;a3:A$8905609,D;U	aj;a4:A$8879606,D;U	aj;a5:A$8482294,D;U	aj;a6:A$8524692,D;U	aj;a7:A$8850815,D;U	aj;a8:A$8423666,D;U	aj;a9:A	K,H;A(H)(T*1),H;W$16,H;A(H)(T*1),H;W$4,H;A(H)(T*1),H;W$20,H;A	H,D;U	aj;aa:A$8987399,D;U	aj;ab:A$8952984,D;U	aj;ac:A$8952703,D;U	aj;ad:A$9017202,D;U	aj;ae:A$9023364,D;U	aj;af:P Hp0(SB);U	b6;ag:A$8787396,D;U	aj;ah:A$8524527,D;U	aj;ai:A$8793884,D;aj:A	96a,M;C-16(M),H;A	D,(T)(H*1);W$-16,M;B	E,D;A$1,K;A$8752155,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11510(SB)
B	m+0(FP),D
G	40(D),$0;R	b4;A$1,F;A$1,E;A	84a,K;U	b2;ak:B	E,D;A$1,F;A$1,E;A	84a,K;U	b2;al:A	68a,H;G	H,$1;R	am;A	100a,N;U	ao;am:
A	l0+8(FP),K
C	72(K),H;Q(H)(T*1),H;W$64,K;G	H,$4;R	an;A	K,H;B(H)(T*1),H;A	100a,N;B	H,(T)(N*1);U	ao;an:A	K,76a;A	96a,F;W$-8,F;B	E,D;A$2,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11526(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	b4;L	D,D;c	b1;B	32(E),T;A	100a,N;ao:B(T)(N*1),H;z	1(H),N;z-63(H),I;k	N,$3;SETCC	R8B;Q	R8B,N;k	I,$-100;As	R10B;Q	R10B,I;L	N,I;R	ap;A	92a,M;A	M,H;A$62,(T)(H*1);B	E,D;A$2,K;A$9381710,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),E
G	40(E),$0;R	b4;U	b3;ap:B	H,112a;A	96a,F;W$-12,F;A(F)(T*1),K;A	K,80a;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn31602(SB);J 16a,D;B	112a,F;B	F,E;Al$31,F;B	E,H;Z	F,E;u	F,E
B	m+0(FP),F
B	32(F),M;L	D,D;R	aq;A$1,D;U	aw;aq:C-1(E),N;L	N,E;R	as;BTSQ$32,E;BSFQ	E,E;C(E)(D*1),D;C-1(D),D;L	E,E;R	ar;B	M,128a;B	E,120a;A	D,64a;P Hp219(SB);B	120a,D;L	D,D
B	m+0(FP),F
B	D,E;B	112a,H;B	128a,M;A	64a,D;ar:c	b5;B	E,N;Z	E,E;DIVL	N;U	aw;as:AV	X0,X0;BC	E,X0;AV	X1,X1;BC	D,X1;n	X1,104a;B	F,D;B D,(g);n X0,8a;P ·gcasmFwdFn37884(SB);n 16a,X0;n	104a,X1;Aq	X0,X1;n	·gcf64_3eb0c6f7a0b5ed8d(SB),X2;AY	X2,X1;AV	X2,X2;AA	X2,X1;AC	au;n	·gcf64_41f0000000000000(SB),X0;AA	X0,X1;AE	at;A$-1,F;U	av;at:Ar	X1,F;U	av;au:Z	F,F;av:
B	m+0(FP),D
B	32(D),M;r	F;B	112a,H;A	F,D
B	m+0(FP),F
aw:A	80a,E;A	E,N;A(M)(N*1),N;L	N,N;R	ax;Z	M,M;U	ay;ax:C	8(E),N;A(N)(M*1),M;G	M,$1;A$1,M;A$-1,N;AT	N,M;ay:A	D,72a;AJ$31,M;A	M,100a;C(D)(M*1),K;C	28(K),K;q$-8,K;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D;A	100a,F;A	72a,E;W	E,F
B	m+0(FP),E
G	40(E),$0;R	b4;A	D,88a;B	32(E),H;C	16(D),N;A	N,100a;A	F,(H)(N*1);C	8(D),N;B$0,(H)(N*1);A	D,N;B$94489280513,T;B	T,(H)(N*1);C	20(D),K;B	E,D;B	112a,F;A	80a,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn14169(SB)
B	m+0(FP),E
G	40(E),$0;R	b4;B	32(E),D;A	100a,F;A(F)(D*1),K;A	88a,H;C(K)(H*1),M;C	19(M),M;A	M,M;Q(M)(D*1),M;C(K)(H*1),N;C	20(N),N;L	M,M;R	az;AD	K;A	K,(D)(F*1);U	b0;az:A	N,F;v$0,(D)(F*1);b0:
A	l1+12(FP),F
C	8(F),K;A$262,(D)(K*1);A	F,F;A	H,(D)(F*1);U	b3;b1:B	E,D;A$9,F;A$2,E;A	76a,K;b2:Z	M,M;A	M,H;A	K,N;A	F,K;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	b4;b3:A	96a,D;A	D,80(E)
l
b4:
l
b5:P	Tdiv(SB);b6:Ak	D,D;U	b6

TEXT ·Fn29150(SB),$136-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),E;A	E,120a;C-16(E),S;A	S,116a;B	32(D),V;A	S,80(D);C	12(K),F;A	F,104a;C	224(K),Y;A	Y,100a;A$-1,H;Z	M,M;Z	N,N;Z	T,T;Z	I,I;Z	O,O;U	a1;a0:
A	l0+8(FP),K
A	H,S;A	100a,Y;A	V,H;B	E,V;A	F,M;A	84a,N;A	88a,T;A	92a,I;A	96a,O;A	104a,F;A	120a,E;a1:G	H,$1;c	a2;C	4(K),H;A(V)(H*1),H;B	·_consts+1528(SB),M;W	H,M;A	F,(V)(M*1);C	400(K),M;A	K,N;A(V)(M*1),M;A(V)(N*1),N;G	E,$8;c	ad;C-8(E),T;C	228(K),I;A$1,(V)(I*1);A	Y,I;A	T,(V)(I*1);C	157368(H),T;Z	I,I;U	a3;a2:A	I,H;A	M,I;A	T,M;A	N,T;A	O,N;a3:L	I,I;R	ae;A	T,84a;A	H,92a;A	M,88a;A	N,96a;C	220(K),I;A	I,124a;A$1,(V)(I*1);C(N)(M*1),O;B	·_consts+1512(SB),Y;W	O,Y;d	V,Y;f(Y),Y;U	a5;a4:A	112a,Y;C(Y)(M*1),F;C	589640(F),F;A	F,F;v$1,(E)(F*1);A	104a,F
A	l0+8(FP),K
A	92a,H;A	88a,M;A	96a,N;A	84a,T;A	124a,I;A	116a,S;B	E,V;A	120a,E;a5:C-4(E),O;A$-1,(V)(O*1);B	·_consts+1520(SB),K;W	N,K;Q(K)(V*1),K;L	K,K;R	al;C(Y)(N*1),K;B	·_consts+1552(SB),M;W	K,M;d	V,M;f(M),M;C(N)(Y*4),S;B	·_consts+1560(SB),I;W	I,S;A(V)(S*1),S;G	S,M;AI	a6;Z	K,K;U	a8;a6:B	·_consts+1568(SB),S;W	K,S;Q(S)(V*1),S;L	S,S;c	a7;Z	K,K;U	a8;a7:IMUL3L	$56,Y,S;W	N,S;C(S)(M*8),S;B	·_consts+1576(SB),M;W	M,S;d	V,S;f(S),S;C-4(E),M;A	M,M;A	S,(V)(M*1);B	·_consts+1552(SB),S;W	K,S;Q(V)(S*1),K;r	K;v	BL,(V)(S*1);A$1,K;a8:L	K,K;R	aa;B	·_consts+1536(SB),S;W	N,S;A(V)(S*1),S;L	S,S;R	aa;B	·_consts+1552(SB),S;B	·_consts+1560(SB),K;L	Y,Y;Aj	DIB;Q	DIB,M;C(M)(N*1),I;W	I,S;d	V,S;f(S),S;C(N)(M*4),D;W	K,D;A(V)(D*1),D;G	D,S;AO	a9;B	·_consts+1568(SB),D;W	I,D;Q(D)(V*1),D;L	D,D;R	a9;L	Y,Y;A$0,Y;A	E,D;A$56,E;AT	E,Y;W	N,Y;C(Y)(S*8),S;B	·_consts+1576(SB),Y;W	Y,S;d	V,S;f(S),S;C-4(D),Y;A	Y,Y;A	S,(V)(Y*1);B	·_consts+1552(SB),S;W	I,S;Q(V)(S*1),Y;r	Y;v	R15B,(V)(S*1);A	D,E;a9:
B	m+0(FP),D
A	M,Y;aa:A(O)(V*1),S;G	S,$-1;c	ak;A	S,108a;A	Y,112a;B	·_consts+1584(SB),E;W	H,E;A(E)(V*1),E;B	·_consts+1592(SB),Y;W	N,Y;A(Y)(V*1),I;B	·_consts+1600(SB),Y;W	N,Y;A(Y)(V*1),O;C	383164(N),M;A	N,K;A	S,H;A	T,N;A	E,T;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;A I,32a;A O,36a;P ·gcasmFwdFn29206(SB)
B	m+0(FP),D
B	32(D),E;G	40(D),$0;R	ac;B	·_consts+1536(SB),S;A	96a,M;W	M,S;A(E)(S*1),S;L	S,S;R	ab;A	104a,F
A	l0+8(FP),K
A	92a,H;A	88a,M;A	96a,N;A	84a,T;A	124a,I;A	116a,S;B	E,V;A	112a,Y;A	120a,E;U	a5;ab:A	108a,S;C(S)(S*8),S;C(M)(S*4),S;B	·_consts+1544(SB),V;W	V,S;Q(E)(S*1),S;G	S,$1;AC	a4;A	104a,F
A	l0+8(FP),K
A	92a,H;A	88a,M;A	96a,N;A	84a,T;A	124a,I;A	116a,S;B	E,V;A	112a,Y;A	120a,E;U	a5;ac:B	48(D),S;G	44(D),$0;A$0,40(D);R	ai;A	116a,V;A	V,80(D);C	4(S),Y;A	Y,Y;A	S,S;A(S)(E*1),K;C	4(K),S;A(S)(E*1),S;A(Y)(E*1),F;L	S,S;c	ah;A	120a,Y;G	Y,$8;c	ah;C-8(Y),H;A	K,M;A(M)(E*1),M;G	M,H;A	V,H;A$0,V;AT	S,V;L	V,V;R	a0;U	ag;ad:P Hp0(SB);U	ao;ae:C	220(K),F;A$0,(V)(F*1);Z	F,F;af:A	E,80(D);A	F,D
A D,r0+16(FP)
l
ag:B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn14365(SB)
B	m+0(FP),E
G	40(E),$0;R	aj;P Hp0(SB);U	an;ah:P Hp0(SB);U	am;ai:A$1,40(D);aj:Z	D,D
A D,r0+16(FP)
l
ak:A	124a,I;al:A$0,(V)(I*1);A$1,F;U	af;am:U	am;an:U	an;ao:U	ao

TEXT ·Fn29659(SB),$136-32
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
J l5+28(FP),T
B	32(D),E;A	80(D),I;C-32(I),S;A	S,80(D);C	4053(F),S;Q(S)(E*1),S;G	S,$1;R	a0
B	D,m+0(FP)
A	F,l1+12(FP)
A	I,84a;C-12(I),S;A	T,(E)(S*1);C-16(I),S;A	N,(E)(S*1);C-20(I),S;A	H,(E)(S*1);C-24(I),S;A	M,(E)(S*1);C-4(I),S;A$0,(E)(S*1);C	4092(F),S;A(S)(E*1),S;C-8(I),V;A	S,(E)(V*1);B	·_consts+1608(SB),S;W	F,S;Q(S)(E*1),S;A	F,V;A(V)(E*1),V;A	V,112a;C-28(I),Y;A	K,(E)(Y*1);W	V,S;C	480(K),Y;A(Y)(E*1),Y;B	·_consts+1616(SB),H;W	H,K;A(K)(E*1),K;W$77,K;Q(K)(E*1),K;C	4048(F),H;A(H)(E*1),H;C	8(F),M;A	M,124a;A(M)(E*1),N;IMULL	V,N;AF$2,N;A	H,T;A(E)(T*1),T;Q(T)(E*1),T;B	·_consts+1624(SB),O;W	O,T;Q(T)(E*1),T;B	·_consts+1632(SB),O;C(O)(T*4),T;A	T,T;u	N,H;A	H,120a;A(T)(E*1),N;A	N,116a;G	Y,S;AW	S,Y;A	Y,96a;L	K,K;A$3,O;A$1,S;AM	S,O;A	O,92a;A	V,K;Z	T,T;U	a2;a0:A	I,80(D)
l
a1:Q	R12B,D;W	D,V
B	m+0(FP),D
A	l1+12(FP),F
A	84a,I;A	92a,O;A$1,S;a2:G	V,Y;AQ	a0;G	T,N;AQ	a0;A(E)(M*1),D;A	D,88a;IMULL	V,D;C(H)(D*4),D;C-4(D),D;A	D,D;A(E)(D*1),D;A	D,O;Q(E)(O*1),O;J	O,I;B	I,F;AF	F,S;L$3083263,S;R	a3;A$16,S;U	a5;a3:L$131077,S;R	a4;B	·_consts+1640(SB),S;W	O,S;Q(E)(S*1),S;U	a5;a4:A	V,D;AB$1,D;A	Y,F;A	88a,Y;IMULL	Y,D;C(H)(D*4),Y;C-4(Y),Y;A	Y,Y;A(E)(Y*1),D;q$-2,V;A	F,Y;A$2,S;a5:A	T,108a;C	155(D),F;Q(E)(F*1),F;AK$7,F;AE	a6;C	16(D),F;d	E,F;f(F),F;L	F,F;AO	a1;a6:A	S,100a;A	V,104a;B	·_consts+1608(SB),Y;A	V,F
A	l1+12(FP),V
W	V,Y;Q(E)(Y*1),E;Q	R12B,H;A	F,S;u	K,S;A	84a,I;W$-28,I;G	E,H;BA	E,H;A	V,K;A	S,F;Z	M,M;A$1,N;A	D,T;A	92a,O
B	m+0(FP),D
B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;A I,32a;A O,36a;P ·gcasmFwdFn29658(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),E;A	108a,T;r	T;A	112a,K;A	120a,H;A	124a,M;A	116a,N;A	100a,S;A	104a,V;A	96a,Y;U	a1;a7:
l

TEXT ·Fn29905(SB),$24-12
X
B m+0(FP),D
J l0+8(FP),K
B	32(D),D;C-17(K),F;A	F,F;Q(F)(D*1),F;A	F,12a;C-18(K),E;A	E,E;Q(E)(D*1),E;A	E,8a;C-19(K),H;A	H,H;Q(H)(D*1),H;A	H,4a;C-20(K),M;A	M,M;Q(M)(D*1),M;A	M,0a;C-21(K),N;A	N,N;Q(N)(D*1),N;C-22(K),T;A	T,T;Q(T)(D*1),T;C-23(K),I;A	I,I;Q(I)(D*1),I;C-24(K),O;A	O,O;Q(O)(D*1),O;C-25(K),S;A	S,S;Q(S)(D*1),S;C-26(K),V;A	V,V;Q(V)(D*1),V;C-27(K),Y;A	Y,Y;Q(Y)(D*1),Y;C-28(K),F;A	F,F;Q(F)(D*1),F;C-29(K),E;A	E,E;Q(E)(D*1),E;C-30(K),H;A	H,H;Q(H)(D*1),H;C-32(K),M;A	M,M;Q(M)(D*1),M;W$-31,K;A	K,K;Q(K)(D*1),K;W	M,K;W	H,K;W	K,E;W	E,F;W	Y,F;W	V,F;W	S,F;W	O,F;W	I,F;W	T,F;W	N,F;A	0a,E;W	E,F;A	4a,E;W	E,F;A	8a,E;W	E,F;A	12a,E;C(E)(F*1),F;C	8(F),F;q$65520,F;AJ$4,F;B$72340172838076673,E;BE	E,F
A	l0+8(FP),E
A	E,K;B	F,(D)(K*1);C	8(E),K;B	F,(D)(K*1);C	40(E),K;B	F,(D)(K*1);C	32(E),K;B	F,(D)(K*1);C	64(E),K;B	F,(D)(K*1);C	72(E),K;B	F,(D)(K*1);C	96(E),K;B	F,(D)(K*1);C	104(E),K;B	F,(D)(K*1);C	128(E),K;B	F,(D)(K*1);C	136(E),K;B	F,(D)(K*1);C	160(E),K;B	F,(D)(K*1);C	168(E),K;B	F,(D)(K*1);C	192(E),K;B	F,(D)(K*1);C	200(E),K;B	F,(D)(K*1);C	224(E),K;B	F,(D)(K*1);C	232(E),K;B	F,(D)(K*1);C	264(E),K;B	F,(D)(K*1);C	256(E),K;B	F,(D)(K*1);C	296(E),K;B	F,(D)(K*1);C	288(E),K;B	F,(D)(K*1);C	328(E),K;B	F,(D)(K*1);C	320(E),K;B	F,(D)(K*1);C	360(E),K;B	F,(D)(K*1);C	352(E),K;B	F,(D)(K*1);C	392(E),K;B	F,(D)(K*1);C	384(E),K;B	F,(D)(K*1);C	424(E),K;B	F,(D)(K*1);C	416(E),K;B	F,(D)(K*1);C	456(E),K;B	F,(D)(K*1);C	448(E),K;B	F,(D)(K*1);C	488(E),K;B	F,(D)(K*1);W$480,E;B	F,(D)(E*1)
l

TEXT ·Fn30305(SB),$40-32
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
J l5+28(FP),T
B	32(D),E;A	M,I;Q(I)(E*1),I;A	H,O;Q(O)(E*1),O;A	N,S;A	I,V;u	O,I;A	I,(E)(S*1);C	360(K),I;A(I)(E*1),I;A	I,8a;G	T,$1;c	a0;C-1(T),S;A	S,Y;q$3,S;L	S,S;c	a4
A	K,l0+8(FP)
Z	D,D;U	a8;a0:C	200(K),H;A(E)(H*1),M;L	M,M;c	a2;C(I)(F*4),M;C	52(M),M;A	M,M;A(E)(M*1),N;C-1(N),T;A	T,(E)(M*1);G	N,$1;R	a2;W$264,K;A(K)(E*1),K;A(H)(E*1),D;L	K,K;R	a1;B	E,24a;B	M,16a;A	D,4a;A	K,0a;P Hp219(SB);A	0a,D;L	D,D
A	l1+12(FP),F
B	24a,E;A	D,K;B	16a,M;A	8a,I;A	4a,D;a1:c	a3;C(I)(F*4),F;C	12(F),F;A	F,F;B	E,H;Z	E,E;DIVL	K;A	D,(H)(M*1);A$19163,(H)(F*1);a2:
l
a3:P	Tdiv(SB);a4:W$-2,T;G	T,$3;AE	a0;W$16,N;Z	D,D;U	a6;a5:W$16,N;A	T,D;A	F,V
A	l1+12(FP),F
a6:C(H)(D*1),T;C	1(T),T;A	T,T;Q(T)(E*1),T;C(D)(M*1),S;C	1(S),S;A	S,S;Q(S)(E*1),S;C-12(N),F;A	F,F;W	T,V;u	V,O;W	S,O;A	O,(E)(F*1);C(H)(D*1),F;C	2(F),F;A	F,F;Q(F)(E*1),F;C(D)(M*1),O;C	2(O),O;A	O,O;Q(O)(E*1),O;C-8(N),V;A	V,V;W	F,S;u	S,T;W	O,T;A	T,(E)(V*1);C(H)(D*1),T;C	3(T),T;A	T,T;Q(T)(E*1),T;C(D)(M*1),S;C	3(S),S;A	S,S;Q(S)(E*1),S;C-4(N),V;A	V,V;W	T,O;u	O,F;W	S,F;A	F,(E)(V*1);C(D)(M*1),F;C	4(F),F;A	F,F;Q(F)(E*1),F;C(H)(D*1),O;C	4(O),O;A	O,O;Q(O)(E*1),O;A	N,V;W	O,S;u	S,T;W	F,T;A	T,(E)(V*1);C	4(D),T;G	Y,T;R	a5
A	l1+12(FP),F
U	a0;a7:A	I,D;A	K,V;A	F,O
A	l1+12(FP),F
A	l0+8(FP),K
A	8a,I;a8:W$4,N;C(D)(H*1),Y;C	1(Y),Y;A	Y,F;Q(F)(E*1),F;C(D)(M*1),I;C	1(I),I;A	I,12a;A	I,K;Q(K)(E*1),K;A	N,I;W	F,V;u	V,O;W	K,O;A	O,(E)(I*1);C	1(D),I;G	S,I;R	a7;A	T,S;u	D,S;W$-2,S;A	8a,I;A	12a,M;A	Y,H;A	S,Y;A	F,O;A	K,V
A	l1+12(FP),F
A	l0+8(FP),K
U	a4

TEXT ·Fn30319(SB),$40-32
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
J l5+28(FP),T
B	32(D),E;A	M,I;d	E,I;AG(I),I;A	H,O;d	E,O;AG(O),O;A	N,S;A	I,V;u	O,I;A	I,(E)(S*1);C	360(K),I;A(I)(E*1),I;A	I,12a;G	T,$1;c	a0;C-1(T),O;A	O,S;q$3,O;L	O,O;c	a4
A	K,l0+8(FP)
A	T,l5+28(FP)
Z	D,D;U	a8;a0:C	200(K),H;A(E)(H*1),M;L	M,M;c	a2;C(I)(F*4),M;C	52(M),M;A	M,M;A(E)(M*1),N;C-1(N),T;A	T,(E)(M*1);G	N,$1;R	a2;W$264,K;A(K)(E*1),K;A(H)(E*1),D;L	K,K;R	a1;B	E,24a;B	M,16a;A	D,8a;A	K,4a;P Hp219(SB);A	4a,D;L	D,D
A	l1+12(FP),F
B	24a,E;A	D,K;B	16a,M;A	12a,I;A	8a,D;a1:c	a3;C(I)(F*4),F;C	12(F),F;A	F,F;B	E,H;Z	E,E;DIVL	K;A	D,(H)(M*1);A$19174,(H)(F*1);a2:
l
a3:P	Tdiv(SB);a4:W$-2,T;G	T,$3;AE	a0;W$16,N;Z	D,D;U	a6;a5:W$-4,S;W$8,D;W$16,N;a6:C(M)(D*1),T;C	2(T),T;A	T,T;d	E,T;AG(T),T;C(D)(H*1),O;C	2(O),O;A	O,O;d	E,O;AG(O),O;C-12(N),Y;A	Y,Y;W	V,O;Al$1,O;A	T,V;u	O,T;A	T,(E)(Y*1);C(M)(D*1),T;C	4(T),T;A	T,T;d	E,T;AG(T),T;C(D)(H*1),O;C	4(O),O;A	O,O;d	E,O;AG(O),O;C-8(N),Y;A	Y,Y;W	V,O;Al$1,O;A	T,V;u	O,T;A	T,(E)(Y*1);C(M)(D*1),T;C	6(T),T;A	T,T;d	E,T;AG(T),T;C(D)(H*1),O;C	6(O),O;A	O,O;d	E,O;AG(O),O;C-4(N),Y;A	Y,Y;W	V,O;Al$1,O;A	T,V;u	O,T;A	T,(E)(Y*1);C(M)(D*1),T;C	8(T),T;A	T,T;d	E,T;AG(T),T;C(D)(H*1),O;C	8(O),O;A	O,O;d	E,O;AG(O),O;A	N,Y;W	V,O;Al$1,O;A	T,V;u	O,T;A	T,(E)(Y*1);G	S,$4;R	a5;U	a0;a7:
A	l5+28(FP),T
A	12a,I;A	K,D;A	F,S
A	l1+12(FP),F
A	l0+8(FP),K
a8:C(D)(H*1),Y;C	2(Y),Y;A	Y,F;d	E,F;AG(F),F;W$4,N;C(D)(M*1),I;C	2(I),I;A	I,K;d	E,K;AG(K),K;A	N,T;W	V,F;Al$1,F;A	K,V;u	F,K;A	K,(E)(T*1);C-1(S),F;C	2(D),K;C(O)(O*1),T;G	K,T;R	a7
A	l0+8(FP),K
A	l5+28(FP),T
A	Y,H;A	I,M;A	F,S
A	l1+12(FP),F
A	12a,I;U	a4

TEXT ·Fn30329(SB),$40-32
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
J l5+28(FP),T
B	32(D),E;A	M,I;s(I)(E*1),I;A	H,O;s(O)(E*1),O;A	N,S;A	I,V;u	O,I;A	I,(E)(S*1);C	360(K),I;A(I)(E*1),I;A	I,12a;G	T,$1;c	a0;C-1(T),O;A	O,S;q$3,O;L	O,O;c	a4
A	K,l0+8(FP)
A	T,l5+28(FP)
Z	D,D;U	a8;a0:C	200(K),H;A(E)(H*1),M;L	M,M;c	a2;C(I)(F*4),M;C	52(M),M;A	M,M;A(E)(M*1),N;C-1(N),T;A	T,(E)(M*1);G	N,$1;R	a2;W$264,K;A(K)(E*1),K;A(H)(E*1),D;L	K,K;R	a1;B	E,24a;B	M,16a;A	D,8a;A	K,4a;P Hp219(SB);A	4a,D;L	D,D
A	l1+12(FP),F
B	24a,E;A	D,K;B	16a,M;A	12a,I;A	8a,D;a1:c	a3;C(I)(F*4),F;C	12(F),F;A	F,F;B	E,H;Z	E,E;DIVL	K;A	D,(H)(M*1);A$19185,(H)(F*1);a2:
l
a3:P	Tdiv(SB);a4:W$-2,T;G	T,$3;AE	a0;W$16,N;Z	D,D;U	a6;a5:W$-4,S;W$8,D;W$16,N;a6:C(M)(D*1),T;C	2(T),T;A	T,T;s(T)(E*1),T;C(D)(H*1),O;C	2(O),O;A	O,O;s(O)(E*1),O;C-12(N),Y;A	Y,Y;W	V,O;AJ$1,O;A	T,V;u	O,T;A	T,(E)(Y*1);C(M)(D*1),T;C	4(T),T;A	T,T;s(T)(E*1),T;C(D)(H*1),O;C	4(O),O;A	O,O;s(O)(E*1),O;C-8(N),Y;A	Y,Y;W	V,O;AJ$1,O;A	T,V;u	O,T;A	T,(E)(Y*1);C(M)(D*1),T;C	6(T),T;A	T,T;s(T)(E*1),T;C(D)(H*1),O;C	6(O),O;A	O,O;s(O)(E*1),O;C-4(N),Y;A	Y,Y;W	V,O;AJ$1,O;A	T,V;u	O,T;A	T,(E)(Y*1);C(M)(D*1),T;C	8(T),T;A	T,T;s(T)(E*1),T;C(D)(H*1),O;C	8(O),O;A	O,O;s(O)(E*1),O;A	N,Y;W	V,O;AJ$1,O;A	T,V;u	O,T;A	T,(E)(Y*1);G	S,$4;R	a5;U	a0;a7:
A	l5+28(FP),T
A	12a,I;A	K,D;A	F,S
A	l1+12(FP),F
A	l0+8(FP),K
a8:C(D)(H*1),Y;C	2(Y),Y;A	Y,F;s(F)(E*1),F;W$4,N;C(D)(M*1),I;C	2(I),I;A	I,K;s(K)(E*1),K;A	N,T;W	V,F;AJ$1,F;A	K,V;u	F,K;A	K,(E)(T*1);C-1(S),F;C	2(D),K;C(O)(O*1),T;G	K,T;R	a7
A	l0+8(FP),K
A	l5+28(FP),T
A	Y,H;A	I,M;A	F,S
A	l1+12(FP),F
A	12a,I;U	a4

TEXT ·Fn30452(SB),$24-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
Av	AL,(D);L	N,N;AO	a0;B	32(D),D;C	324(K),E;C	140(K),T;A(T)(D*1),T;q$3,T;B	·_consts+1648(SB),I;C(I)(T*4),T;A	T,T;A	F,F;W$112,K;A(E)(D*1),E;A(T)(D*1),T;A(F)(D*1),F;A	F,4a;A(K)(D*1),K;U	a2;a0:
l
a1:r	M;W$4,H;AD	N;A	S,K;a2:C(F)(M*4),I;A	I,I;A	H,O;A(O)(D*1),O;A(I)(D*1),I;L$3,O;c	a3;A	I,S;d	D,S;AG(S),S;Q	R9B,V;C(E)(V*2),V;C(V)(S*2),S;A	S,S;d	D,S;AG(S),S;A	S,V;AF$3,S;q$2016,S;A	V,Y;AJ$3,V;AB	S,V;AF$8,Y;q$63488,Y;AB	Y,V;A	O,S;AP	V,(D)(S*1);W$2,I;W$4,O;AD	K;a3:A	K,S;AJ$1,K;L	K,K;R	a7;a4:AK$0,S;AH	a5;A	I,K;d	D,K;AG(K),K;Q	R9B,I;C(E)(I*2),I;C(I)(K*2),K;A	K,K;d	D,K;AG(K),K;A	K,I;AF$3,K;q$2016,K;A	I,V;AJ$3,I;AB	K,I;AF$8,V;q$63488,V;AB	V,I;A	O,K;AP	I,(D)(K*1);a5:G	N,$1;Ad	a1;U	a0;a6:AD	K;A	T,O;A	I,T;A	F,I;A	4a,F;a7:A	T,0a;A	I,V;d	D,V;AG(V),V;Q	R9B,Y;C(E)(Y*2),Y;C(Y)(V*2),V;A	V,V;d	D,V;AG(V),V;A	V,12a;C	2(I),Y;A	Y,Y;d	D,Y;AG(Y),Y;AJ$7,T;q$510,T;W	E,T;C(T)(Y*2),T;A	T,T;d	D,T;AG(T),T;A	T,8a;A	O,Y;AF$3,V;q$2016,V;A	12a,F;AJ$3,F;AB	V,F;A	12a,V;AF$8,V;q$63488,V;AB	F,V;A	T,F;AF$3,T;q$2016,T;AJ$3,F;AB	T,F;A	8a,T;AF$8,T;q$63488,T;AB	F,T;AF$16,T;AB	V,T;A	T,(D)(Y*1);C	4(I),F;C	8(O),T;A	0a,I;ROLL$16,I;G	K,$1;R	a6;A	T,O;A	I,T;A	F,I;A	4a,F;U	a4

TEXT ·Fn30474(SB),$24-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
Av	AL,(D);L	N,N;AO	a0;B	32(D),D;C	324(K),E;C	140(K),T;A(T)(D*1),T;q$3,T;B	·_consts+1656(SB),I;C(I)(T*4),T;A	T,T;A	F,F;W$112,K;A(E)(D*1),E;A(T)(D*1),T;A(F)(D*1),F;A	F,4a;A(K)(D*1),K;U	a2;a0:
l
a1:r	M;W$4,H;AD	N;A	S,K;a2:C(F)(M*4),I;A	I,I;A	H,O;A(O)(D*1),O;A(I)(D*1),I;L$3,O;c	a3;A	I,S;s(S)(D*1),S;Q	R9B,V;C(E)(V*2),V;C(V)(S*2),S;A	S,S;s(S)(D*1),S;A	S,V;AF$3,S;q$2016,S;A	V,Y;AJ$3,V;AB	S,V;AF$8,Y;q$63488,Y;AB	V,Y;A	O,S;AP	Y,(D)(S*1);W$2,I;W$4,O;AD	K;a3:A	K,S;AJ$1,K;L	K,K;c	a4;A	H,0a;U	a7;a4:AK$0,S;AH	a5;A	I,K;s(K)(D*1),K;Q	R9B,I;C(E)(I*2),I;C(I)(K*2),K;A	K,K;s(K)(D*1),K;A	K,I;AF$3,K;q$2016,K;A	I,V;AJ$3,I;AB	K,I;AF$8,V;q$63488,V;AB	I,V;A	O,K;AP	V,(D)(K*1);a5:G	N,$1;Ad	a1;U	a0;a6:AD	K;A	Y,T;A	F,I;A	H,O;A	4a,F;A	0a,H;a7:C	2(I),V;A	V,V;s(V)(D*1),V;A	T,Y;AJ$7,T;q$510,T;W	E,T;C(T)(V*2),T;A	T,T;s(T)(D*1),T;A	T,12a;A	I,V;s(V)(D*1),V;Q	R15B,F;C(E)(F*2),F;C(F)(V*2),F;A	F,F;s(F)(D*1),F;A	F,8a;A	O,V;AF$3,T;q$2016,T;A	12a,H;AJ$3,H;AB	T,H;A	12a,T;AF$8,T;q$63488,T;AB	H,T;AF$16,T;A	F,H;AF$3,F;q$2016,F;AJ$3,H;AB	F,H;A	8a,F;AF$8,F;q$63488,F;AB	H,F;AB	F,T;A	T,(D)(V*1);C	4(I),F;C	8(O),H;ROLL$16,Y;G	K,$1;R	a6;A	Y,T;A	H,O;A	F,I;A	4a,F;A	0a,H;U	a4

TEXT ·Fn3084(SB),$80-24
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
B	32(D),E;C	8(M),N;B(N)(E*1),T;Af	T,T;R	a0;A	N,52a;C	16(M),H;A(H)(E*1),F;C	20(M),K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13773(SB);B 16a,D
B	m+0(FP),E
B	32(E),H;A	52a,M;B	D,(H)(M*1)
A	l1+12(FP),F
A	l0+8(FP),K
A	l2+16(FP),M
B	H,E;B	D,T
B	m+0(FP),D
A	l3+20(FP),H
a0:C	8(F),N;A(N)(E*1),I;G	T,$1;Ad	a1;A$1,T;a1:A	N,52a;A	F,O;B	O,56a;A(O)(E*1),S;A	T,V;q	S,T;C(T)(T*2),Y;C(I)(Y*4),N;C	4(N),N;A	N,N;A(N)(E*1),N;C(I)(Y*4),Y;L	N,N;R	ad;a2:C	8(Y),N;A	H,(E)(N*1);C	4(Y),H;A	V,(E)(H*1);A	Y,H;A	M,(E)(H*1);C	4(F),H;A(H)(E*1),N;r	N;A	N,(E)(H*1);C(S)(S*2),H;AJ$2,H;G	H,N;AH	a5;A	I,44a;A	S,48a;C(S)(S*1),K;C	2(K),K;A$12,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11470(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a3;B	32(E),F;A	48a,H;C(H)(H*1),M;C	1(M),M;B	56a,N;A	M,(F)(N*1);A	52a,N;A	D,(F)(N*1);G	H,$-1;c	a4;A	44a,K;Z	N,N;U	a8;a3:
l
a4:B	E,D;A	44a,K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	a3;B	32(F),E
A	l0+8(FP),K
A	l2+16(FP),M
a5:A	K,D;A$0,(E)(D*1);C	4(M),D;Q(D)(E*1),D;AK$6,D;AE	a6;A	M,D;r(E)(D*1);a6:
l
a7:r	N;a8:C(N)(N*2),T;C(K)(T*4),I;A	I,I;A(I)(F*1),O;L	O,O;c	a9;C(K)(T*4),O;C	4(O),O;A	O,O;A(F)(O*1),O;U	ab;a9:G	N,H;R	a7;U	a4;aa:r	O;ab:q	M,O;C(O)(O*2),S;C(D)(S*4),V;C	4(V),V;A	V,V;A(V)(F*1),V;C(D)(S*4),Y;L	V,V;R	aa;C(K)(T*4),T;C	8(T),T;A	T,T;A(T)(F*1),T;C(D)(S*4),O;C	8(O),O;A	O,O;A	T,(F)(O*1);B(I)(F*1),T;A	Y,I;B	T,(F)(I*1);U	a9;ac:B	D,64a;A	N,D;A	Y,N;A	T,Y;A	D,T;B	64a,D;ad:G	N,V;R	ak;A	Y,N;A(N)(E*1),N;G	M,N;c	al;C	16(N),O;A(E)(O*1),O;C	16(M),D;A(E)(D*1),D;G	D,O;c	ae
B	m+0(FP),D
B	56a,O;U	ak;ae:L	O,O;R	af;Z	D,D;U	aj;af:W$20,N;C	20(M),D;U	ah;ag:AD	O;r	N;r	D
A	l1+12(FP),F
A	l3+20(FP),H
ah:A	N,F;Q(F)(E*1),F;A	D,H;Q(H)(E*1),H;G	H,F;R	ai;G	O,$1;R	ag
A	l1+12(FP),F
A	l3+20(FP),H
Z	D,D;U	aj;ai:u	H,F
A	l3+20(FP),H
A	F,D
A	l1+12(FP),F
aj:L	D,D;c	al
B	m+0(FP),D
B	56a,O;ak:C	1(T),N;q	S,N;C(N)(N*2),T;C(I)(T*4),Y;C	4(Y),Y;A	Y,Y;A(Y)(E*1),Y;C(I)(T*4),T;L	Y,Y;R	ac;U	am;al:A	K,D;A$1,(E)(D*1);C	8(Y),D;A(D)(E*1),D;C	4(K),F;A	D,(E)(F*1)
l
am:A	T,Y;U	a2

TEXT ·Fn31480(SB),$104-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),E;A	80(D),H;A	H,60a;C-16(H),N;A	N,80(D);A	M,N;C	4(M),T;A(T)(E*1),T;A	T,64a;A	T,I;B	I,88a;A(I)(E*1),O;A	K,S;A(S)(E*1),V;A(N)(E*1),N;G	V,O;R	a0;C	4(T),Y;A(E)(Y*1),Y;C	4(K),M;A(E)(M*1),M;G	M,Y;c	a4;a0:A	F,Y;A(Y)(E*1),M;G	M,V;R	a1;W$4,K;A(E)(K*1),K;C	4(F),M;A(E)(M*1),M;G	M,K;c	a5;a1:C-4(H),O;A$0,(E)(O*1);L	N,N;R	a2;A$6,K;U	ac;a2:B	S,80a;A	O,68a;B	Y,72a;C-4(H),M;A	N,K;A$40,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn30775(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a8;B	32(E),F;A	68a,K;A(K)(F*1),K;L	K,K;c	a3;B	E,D;A	60a,H;U	ac;a3:C	32(D),K;B$0,(F)(K*1);C	24(D),H;B$0,(F)(H*1);A	D,H;C	16(D),M;B$0,(F)(M*1);C	8(D),N;B$0,(F)(N*1);B$0,(F)(H*1);A$2,(F)(K*1);B	88a,K;B(K)(F*1),T;B	T,(F)(H*1);B	80a,H;B(H)(F*1),H;B	H,(F)(M*1);B	72a,H;B(H)(F*1),M;B	M,(F)(N*1);A	64a,M;W$8,M;A(F)(M*1),N;C	36(D),T;A	N,(F)(T*1);A	D,(F)(M*1);B(H)(F*1),H;B	H,(F)(K*1);U	ab;a4:A	F,S;A(E)(S*1),V;a5:G	V,O;R	a6;C	4(T),O;A(E)(O*1),O;C	4(F),S;A(E)(S*1),S;G	S,O;R	a6;Z	K,K;U	ac;a6:C-8(H),O;A$0,(E)(O*1);L	N,N;R	a7;Z	K,K;U	ac;a7:
A	F,l1+12(FP)
A	O,68a;C-8(H),M;A	N,K;A$40,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn30775(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;c	a9;a8:Z	D,D
A D,r0+24(FP)
l
a9:B	32(E),F;A	68a,K;A(K)(F*1),K;L	K,K;c	aa;B	E,D;A	60a,H;Z	K,K;U	ac;aa:C	24(D),K;C	16(D),H;C	32(D),M;B$0,(F)(M*1);B$0,(F)(K*1);B$0,(F)(H*1);A	D,K
A	l1+12(FP),H
A	H,H;C	8(D),N;B$0,(F)(N*1);B$0,(F)(K*1);A$1,(F)(M*1);B	88a,M;B(M)(F*1),T;B	T,(F)(K*1);B(H)(F*1),K;B	K,(F)(N*1);A	64a,K;W$8,K;A(F)(K*1),N;C	36(D),T;A	N,(F)(T*1);A	D,(F)(K*1);B(H)(F*1),K;B	K,(F)(M*1);ab:B	E,D;A	60a,H;Z	K,K;ac:A	H,80(D);A	K,D
A D,r0+24(FP)
l

TEXT ·Fn31533(SB),$72-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	28(K),H;A(H)(E*1),H;A	H,60a;C	44(H),N;Q(N)(E*1),N;L	N,N;R	a0;A	F,N;A(N)(E*1),N;C	4(F),T;A(T)(E*1),M;A	H,K;A	N,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn31566(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a1;B	32(E),H;L	D,D;R	a8;B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
B	H,E;A	60a,H;a0:C	12(H),N;A(N)(E*1),N;C	22(N),T;s(T)(E*1),T;C	58(N),I;s(I)(E*1),I;C	4(N),O;A(E)(O*1),O;C(T)(I*1),T;C	3(T),T;G	O,T;AH	a3;A	N,K;A$3,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn30733(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;c	a2;a1:
l
a2:B	32(E),F;L	D,D;R	a7;A	60a,H;B	F,E
A	l1+12(FP),F
a3:C	20(H),D;C	45(H),K;Q(K)(E*1),H;A(E)(D*1),M;L	H,H;R	a4;C	2(M),D;s(E)(D*1),F;r	F;AP	F,(E)(D*1);U	a5;a4:C	4(M),H;A(E)(H*1),H;C	2(M),N;s(E)(N*1),T;C(H)(T*8),I;C	12(F),O;A(O)(E*1),O;C(H)(T*8),H;C	4(H),H;A	H,H;Al$10,O;A	O,(E)(H*1);C	8(F),H;A(H)(E*1),H;A	I,I;Al$10,H;A	H,(E)(I*1);C	8(M),H;A(E)(H*1),H;W	T,H;A	H,H;v$2,(E)(H*1);s(E)(N*1),H;r	H;AP	H,(E)(N*1);Q(K)(E*1),H;A(D)(E*1),M;L	H,H;c	a5;C	4(M),H;A(E)(H*1),H;C	2(M),N;s(E)(N*1),T;C(H)(T*8),I;C	20(F),O;A(O)(E*1),O;C(H)(T*8),H;C	4(H),H;A	H,H;Al$10,O;A	O,(E)(H*1);C	16(F),H;A(H)(E*1),H;A	I,I;Al$10,H;A	H,(E)(I*1);C	8(M),H;A(E)(H*1),H;W	T,H;A	H,H;v$2,(E)(H*1);s(E)(N*1),H;r	H;AP	H,(E)(N*1);Q(K)(E*1),K;A(E)(D*1),D;L	K,K;c	a6;C	4(D),K;A(E)(K*1),K;C	2(D),H;s(E)(H*1),H;C(K)(H*8),M;C	28(F),N;A(E)(N*1),N;C(K)(H*8),K;C	4(K),K;A	K,K;Al$10,N;A	N,(E)(K*1);W$24,F;A(E)(F*1),F;A	M,K;Al$10,F;A	F,(E)(K*1);C	8(D),F;A(E)(F*1),F;W	H,F;A	F,F;v$1,(E)(F*1);U	a6;a5:C	2(M),D;s(D)(E*1),F;r	F;AP	F,(E)(D*1);A	M,D;a6:W$2,D;s(D)(E*1),F;r	F;AP	F,(E)(D*1);U	a9;a7:
A	l0+8(FP),E
W$24,E;A(E)(F*1),E;A(E)(F*1),K;L	K,K;R	a9;A	D,(F)(E*1)
l
a8:
A	l0+8(FP),F
W$24,F;A(F)(H*1),F;A(F)(H*1),E;L	E,E;c	aa;a9:
l
aa:A	D,(H)(F*1)
l

TEXT ·Fn31654(SB),$104-20
X
B m+0(FP),D
J l0+8(FP),K
B	32(D),F;A	K,E;A(E)(F*1),H;L	H,H;AI	a1;B	·_consts+1672(SB),H;A(H)(F*1),H;G	H,$2;c	a0
B	D,m+0(FP)
A	K,l0+8(FP)
B	E,88a;A$28246920,K;B D,(g);A K,8a;P ·gcasmFwdFn35370(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ae;B	32(F),E;L	D,D;R	a2;B	E,F;B	88a,E;a0:B	·_consts+1680(SB),K;A(K)(F*1),K;L	K,K;AO	a1;A	K,(F)(E*1);a1:d	·_consts+1664(SB),F;A(F),D
A D,r0+16(FP)
l
a2:B	88a,H;A(H)(E*1),M;L	M,M;AI	ad;B	F,D;A$14,K;A$20357,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn33793(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$192,K;B D,(g);A K,8a;P ·gcasmFwdFn34278(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ae;B	32(F),E;L	D,D;R	a3;B	88a,H;A$7,(E)(H*1);B	·_consts+1664(SB),H;A$0,(E)(H*1);A$7,M;U	ad;a3:A	80(F),H;A	H,68a;C-80(H),M;A	M,80(F);C-68(H),M;A	M,76a;A$25833192,(E)(M*1);C-64(H),N;A	N,64a;C-60(H),T;AP$8,(E)(T*1);A	N,I;A$26254004,(E)(I*1);C-68(H),I;A	I,I;A(I)(E*1),K;L	K,K;R	a4;AP$2,(E)(T*1);U	a7;a4:A	D,48a;A	T,72a;A	K,56a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn35766(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;A	72a,H;s(E)(H*1),M;G	D,$1023;AI	a5;q$31,M;A	D,N;AF$5,D;AB	M,D;A	D,M;A	N,D;A	68a,N;U	a6;a5:A	68a,N;C-56(N),T;A	D,(E)(T*1);AB$-32,M;a6:C-48(N),T;A	56a,I;A	I,(E)(T*1);AP	M,(E)(H*1);C-52(N),H;C	1(D),M;A	M,(E)(H*1);A	48a,D;A	64a,N;a7:A	D,K;B	F,D;A	N,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn34791(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ae;A	D,60a;B	E,D;A	64a,K;B D,(g);A K,8a;P ·gcasmFwdFn35521(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),F;A	76a,E;A(E)(F*1),E;A	68a,H;C-72(H),M;A	E,(F)(M*1);A	60a,E;A	E,E;B	E,80a;A$25833056,(F)(E*1);C-64(H),E;A$0,(F)(E*1);A$136,K;B D,(g);A K,8a;P ·gcasmFwdFn34278(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ae;L	D,D;R	a8;B	32(F),H;U	a9;a8:A	D,52a;A	D,K;B	F,D;Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn34783(SB);J 16a,D
B	m+0(FP),E
B	32(E),H;C	76(D),M;AP$2,(H)(M*1);C	72(D),M;A$26254004,(H)(M*1);A	D,M;A$25832964,(H)(M*1);A	52a,D;B	E,F;a9:B	80a,N;A(H)(N*1),T;W$36,T;d	T,H;J(H),H;B	64(F),T;k	T,H;AC	al;B	56(F),T;y$4,H;B(H)(T*1),I;B	8(H)(T*1),E;B	Ty2(SB),K;k	I,K;R	ak;B(E),H;A	60a,K;A	64a,M;A	D,N;B	F,D;A	N,F;j$-24;P	H;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),F;A	68a,E;A	E,80(D);d	·_consts+1664(SB),F;A	60a,E;A	E,(F);A$72,K;B D,(g);A K,8a;P ·gcasmFwdFn34278(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ae;B	32(F),H;L	D,D;c	aa;C	68(D),N;A$1,(H)(N*1);C	8(D),N;AP$2,(H)(N*1);C	4(D),N;A$26254004,(H)(N*1);A	D,N;A$25832876,(H)(N*1);aa:B	80a,N;A(N)(H*1),N;W$36,N;d	N,H;J(H),H;B	64(F),N;k	N,H;AC	aj;B	56(F),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty2(SB),K;k	T,K;R	ai;B(E),H;A	60a,K
A	l0+8(FP),M
A	D,N;B	F,D;A	N,F;j$-24;P	H;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H;B	88a,M;A(H)(M*1),N;L	N,N;AI	ab;B	D,F;A	N,M;B	H,E;U	ad;ab:B	·_consts+1664(SB),T;A(H)(T*1),K;L	K,K;c	ac;A	K,N;A(N)(H*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	ah;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	ag;B(E),F;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H;B	88a,F;A(F)(H*1),N;ac:B	·_consts+1664(SB),F;A$0,(H)(F*1);B	D,F;A	N,M;B	H,E;ad:d	·_consts+1680(SB),E;A	M,(E);B	F,D;A$28246920,K;B D,(g);A K,8a;P ·gcasmFwdFn35371(SB)
B	m+0(FP),F
G	40(F),$0;c	af;ae:Z	D,D
A D,r0+16(FP)
l
af:B	32(F),F;d	·_consts+1664(SB),F;A(F),D
A D,r0+16(FP)
l
ag:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ah:P	Tbnd(SB);ai:B	T,D;B	Ty1(SB),F;P	Tsig(SB);aj:P	Tbnd(SB);ak:B	I,D;B	Ty1(SB),F;P	Tsig(SB);al:P	Tbnd(SB);Ak	D,D

TEXT ·Fn3175(SB),$120-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B l2+16(FP),M
J l3+24(FP),H
A	80(D),E;C-160(E),N;B	32(D),T;A	N,80(D);k	M,$2;Ad	ak
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,l3+24(FP)
A	E,48a;A	F,I;A(I)(T*1),I;C-129(E),O;v$127,(T)(O*1);C-136(E),S;A$0,(T)(S*1);W$-56,I;A	I,V;A(V)(T*1),V;L	V,V;c	af;A	O,84a;A	S,80a;C-136(E),Y;A	Y,Y;A(Y)(T*1),F;L	F,F;AI	a2;C	61(V),F;z(F)(T*1),M;f(M),M;C-129(E),K;L	M,M;AI	a0;A	K,V;v$0,(T)(V*1)
A	l0+8(FP),K
U	a2;a0:A	K,K;B	K,88a;d	T,K;f(K),K;G	K,M;AQ	a1;A$8,(T)(Y*1)
A	l0+8(FP),K
U	a2;a1:B	T,96a;A	N,68a;A	I,52a;A	F,76a;C	20(V),H;A(H)(T*1),F;C-128(E),K;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);B	96a,E;A	76a,H;Q(H)(E*1),H;B	88a,N;v	SIB,(E)(N*1)
B	m+0(FP),D
A	48a,E
A	l0+8(FP),K
A	l3+24(FP),H
A	68a,N;B	96a,T;A	52a,I;A	84a,O;A	80a,S;a2:A(S)(T*1),F;L	F,F;AO	ab;G	F,$31;Ad	a3;B	·_consts+184(SB),V;C(V)(F*4),V;A	V,V;A(V)(T*1),V;U	aa;a3:C-65536(F),V;G	V,$34;Ad	a4;B	·_consts+200(SB),Y;C(Y)(F*4),Y;A	Y,Y;A(Y)(T*1),V;U	aa;a4:C-65792(F),V;G	V,$32;Ad	a5;B	·_consts+208(SB),Y;C(Y)(F*4),Y;A	Y,Y;A(Y)(T*1),V;U	aa;a5:C-66048(F),V;G	V,$13;Ad	a6;B	·_consts+216(SB),Y;C(Y)(F*4),Y;A	Y,Y;A(Y)(T*1),V;U	aa;a6:C-66304(F),V;G	V,$21;Ad	a7;B	·_consts+224(SB),Y;C(Y)(F*4),Y;A	Y,Y;A(Y)(T*1),V;U	aa;a7:C-66560(F),V;G	V,$8;Ad	a8;B	·_consts+232(SB),Y;C(Y)(F*4),Y;A	Y,Y;A(Y)(T*1),V;U	aa;a8:A	F,V;q$-2,V;G	V,$66816;R	a9;B	·_consts+240(SB),V;C(V)(F*4),V;A	V,V;A(V)(T*1),V;U	aa;a9:A$9160398,V;aa:W$-152,E;A	V,(T)(E*1);A	N,E;A	F,O;B	O,(T)(E*1);A	I,K;A$8628445,M;A	N,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn3176(SB)
B	m+0(FP),D
G	40(D),$0;R	aj;B	32(D),T;A	84a,E;v$1,(T)(E*1);A	48a,H;C-128(H),M;AP$26,(T)(M*1);A	H,E
A	l0+8(FP),K
A	l3+24(FP),H
A	84a,O;A	80a,S;ab:A	H,H;A(T)(H*1),H;C	24(H),M;A(T)(M*1),M;L	M,M;c	ac;z(T)(S*1),E;J(E),F;A	H,K;B D,(g);A K,8a;B F,16a;P ·gcasmFwdFn11616(SB)
B	m+0(FP),D
G	40(D),$0;R	aj;B	32(D),F;U	ad;ac:A	H,60a;C	8(H),K;B D,(g);A K,8a;P ·gcasmFwdFn13804(SB)
B	m+0(FP),D
G	40(D),$0;R	aj;B	32(D),F;A	60a,E;C	16(E),H;A$4,(F)(H*1);A	80a,H;d	F,H;J(H),H;W$8,E;B	H,(F)(E*1);ad:A	84a,E;d	E,F;f(F),K;A	K,72a;W$28,K;q$-8,K;B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aj;B	32(F),E;C	16(D),H;A	72a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B$94489280513,N;B	N,(E)(H*1);L	M,M;c	ae;A	D,56a;B	E,104a;C	20(D),K;A	48a,E;W$-128,E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	56a,D
B	m+0(FP),F
B	104a,E;A	72a,M;ae:C(M)(D*1),K;C	20(K),K;A	K,K;v$0,(E)(K*1);U	ai;af:A	I,K;A$27,F;A$8505469,M;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn3176(SB)
B	m+0(FP),D
G	40(D),$0;R	aj;B	32(D),E;A	48a,H;C-128(H),M;A	M,84a;v$26,(E)(M*1)
A	l3+24(FP),N
A	N,N;A(N)(E*1),K;C	24(K),N;A(N)(E*1),E;L	E,E;c	ag;A$27,F;B D,(g);A K,8a;B F,16a;P ·gcasmFwdFn11616(SB)
B	m+0(FP),D
G	40(D),$0;R	aj;U	ah;ag:A	K,64a;W$8,K;B D,(g);A K,8a;P ·gcasmFwdFn13804(SB)
B	m+0(FP),D
G	40(D),$0;R	aj;B	32(D),F;A	64a,E;C	16(E),K;A$4,(F)(K*1);W$8,E;B$27,(F)(E*1);ah:B D,(g);P ·gcasmFwdFn11436(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	aj;B	32(F),E;C	16(D),K;A$1,(E)(K*1);C	8(D),K;B$0,(E)(K*1);A	D,K;B$94489280513,H;B	H,(E)(K*1);C	21(D),K;v$0,(E)(K*1);A	84a,K;Q(K)(E*1),K;C	20(D),H;v	BL,(E)(H*1);ai:
A	l0+8(FP),K
C	8(K),H;A$262,(E)(H*1);A	K,K;A	D,(E)(K*1);B	F,D;A	48a,E;U	ak;aj:
l
ak:A	E,80(D)
l

TEXT ·Fn32190(SB),$200-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),H;C-64(H),M;A	M,80(D);A	F,N;A(E)(N*1),E;L	E,E;AO	a0;Z	F,F;U	a9;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	H,64a;A	M,60a;B	N,160a;A$8,K;A$20766,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn33793(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;A$28247184,K
A	l0+8(FP),F
A	l1+12(FP),M
B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn31756(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a7;B	32(E),F;B	160a,H;A(H)(F*1),M;L	D,D;R	a8;L	M,M;AI	a8;B	·_consts+1688(SB),M;d	F,M
A	l0+8(FP),N
AV	X0,X0;BC	N,X0;AZ(M),X0;Q	Sse41(SB),M;L	M,M;c	a1;Ay$1,X0,X0;U	a2;a1:B	F,168a;n X0,(g);P ·gcasmMathFloor(SB);n 8a,X0;B	168a,F
B	m+0(FP),E
a2:A	64a,H;C-24(H),M;A	M,92a;A	60a,K;A	K,N;B	N,152a;C-16(H),T;A	T,88a;C-8(H),I;A	I,84a;C-40(H),O;A	O,80a;C-48(H),S;A	S,76a;C-56(H),V;A	V,72a;W$-32,H;A	H,68a;n	·gcf64_4194997000000000(SB),X1;AZ	X1,X0;n	·gcf64_c2c3562a0cd80000(SB),X1;AY	X0,X1;n	X1,104a;B$0,(F)(M*1);n	X1,(F)(N*1);B$0,(F)(T*1);v$0,(F)(I*1);B$9221120237041090560,M;B	M,(F)(H*1);B	M,(F)(O*1);B	M,(F)(S*1);B	M,(F)(V*1);B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn31754(SB)
B	m+0(FP),D
B	32(D),F;A	68a,E;n(F)(E*1),X0;A	76a,H;z(F)(H*1),M;B	·_consts+1696(SB),N;Aw(M),X0;n	·gcf64_401921fb54442d18(SB),X1;Ac	X0,X2;Aq	X1,X2;n(F)(N*1),X1;n	X1,96a;Q	Sse41(SB),M;L	M,M;c	a3;Ay$1,X2,X2;U	a4;a3:B	F,184a;n	X0,144a;Ac	X2,X0;n X0,(g);P ·gcasmMathFloor(SB);n 8a,X0
B	m+0(FP),D
B	184a,F;A	68a,E;A	76a,H;n	96a,X1;Ac	X0,X2;n	144a,X0;a4:n	·gcf64_c01921fb54442d18(SB),X3;AZ	X2,X3;AY	X0,X3;n	·gcf64_4066800000000000(SB),X0;AZ	X0,X3;Aq	X1,X3;AA	X0,X3;AC	a5;n	·gcf64_c076800000000000(SB),X0;AY	X0,X3;a5:AV	X0,X0;AA	X0,X3;AE	a6;n	104a,X0;U	aq;a6:n	104a,X0;U	ab;a7:Z	D,D
A D,r0+16(FP)
l
a8:L	M,M;A$0,F;CMOVLLE	D,F;B	E,D;A	64a,H;a9:A	H,80(D);A	F,D
A D,r0+16(FP)
l
aa:n	120a,X0;ab:n	·gcf64_4194997000000000(SB),X1;AY	X1,X0;n	X0,120a;A	92a,M;B$0,(F)(M*1);B	152a,M;n	X0,(F)(M*1);A	88a,M;B$0,(F)(M*1);A	84a,M;v$0,(F)(M*1);B$9221120237041090560,M;B	M,(F)(E*1);A	80a,E;B	M,(F)(E*1);B	M,(F)(H*1);A	72a,E;B	M,(F)(E*1);A	60a,K;B D,(g);A K,8a;P ·gcasmFwdFn31754(SB)
B	m+0(FP),D
B	32(D),F;A	68a,E;n(F)(E*1),X0;A	76a,H;z(F)(H*1),M;Aw(M),X0;n	·gcf64_401921fb54442d18(SB),X1;Ac	X0,X2;Aq	X1,X2;Q	Sse41(SB),M;L	M,M;c	ac;Ay$1,X2,X1;U	ad;ac:B	F,176a;n	X0,112a;Ac	X2,X0;n X0,(g);P ·gcasmMathFloor(SB);n 8a,X0
B	m+0(FP),D
B	176a,F;A	68a,E;A	76a,H;Q	Sse41(SB),M;Ac	X0,X1;n	112a,X0;ad:n	·gcf64_c01921fb54442d18(SB),X2;AZ	X2,X1;AY	X0,X1;n	·gcf64_4066800000000000(SB),X2;AZ	X2,X1;n	96a,X3;Aq	X3,X1;AA	X2,X1;AC	ae;n	·gcf64_c076800000000000(SB),X2;AY	X2,X1;ae:AV	X2,X2;AA	X1,X2;Ad	aa;L	M,M;n	120a,X0;af:c	ag;Ay$3,X0,X0;U	ah;ag:n X0,(g);P ·gcasmMathTrunc(SB);n 8a,X0
B	m+0(FP),D
ah:n	·gcf64_42c3562a0cd80000(SB),X1;AY	X0,X1;AA	X1,X1;R	ai;JPC	aj;ai:Z	F,F;U	am;aj:n	·gcf64_c3e0000000000000(SB),X0;AA	X1,X0;AE	ak;B$-9223372036854775808,F;U	am;ak:n	·gcf64_43e0000000000000(SB),X0;AA	X0,X1;AE	al;B$9223372036854775807,F;U	am;al:Ar	X1,F;am:Af	F,F;Ah	an;B	F,D;A$86400000,K;B D,(g);B K,8a;P ·gcasmH204(SB);B 16a,D;U	ao;an:z	1(F),D;A$86400000,K;B D,(g);B K,8a;P ·gcasmH204(SB);B 16a,D;DECQ	D;ao:C	1(D),M;A	M,56a
B	m+0(FP),D
A$28247184,K
A	l0+8(FP),F
A	l1+12(FP),H
B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn31757(SB)
B	m+0(FP),E
G	40(E),$0;R	a7;B	32(E),F;B	160a,K;A(K)(F*1),M;A	56a,D;U	a8;ap:n	136a,X0;aq:n	·gcf64_c194997000000000(SB),X1;AY	X1,X0;n	X0,136a;A	92a,M;B$0,(F)(M*1);B	152a,M;n	X0,(F)(M*1);A	88a,M;B$0,(F)(M*1);A	84a,M;v$0,(F)(M*1);B$9221120237041090560,M;B	M,(F)(E*1);A	80a,E;B	M,(F)(E*1);B	M,(F)(H*1);A	72a,E;B	M,(F)(E*1);A	60a,K;B D,(g);A K,8a;P ·gcasmFwdFn31754(SB)
B	m+0(FP),D
B	32(D),F;A	68a,E;n(F)(E*1),X0;A	76a,H;z(F)(H*1),M;Aw(M),X0;n	·gcf64_401921fb54442d18(SB),X1;Ac	X0,X2;Aq	X1,X2;Q	Sse41(SB),M;L	M,M;c	ar;Ay$1,X2,X1;U	as;ar:B	F,176a;n	X0,128a;Ac	X2,X0;n X0,(g);P ·gcasmMathFloor(SB);n 8a,X0
B	m+0(FP),D
B	176a,F;A	68a,E;A	76a,H;Q	Sse41(SB),M;Ac	X0,X1;n	128a,X0;as:n	·gcf64_c01921fb54442d18(SB),X2;AZ	X2,X1;AY	X0,X1;n	·gcf64_4066800000000000(SB),X2;AZ	X2,X1;n	96a,X3;Aq	X3,X1;AA	X2,X1;AC	at;n	·gcf64_c076800000000000(SB),X2;AY	X2,X1;at:AV	X2,X2;AA	X2,X1;AH	ap;L	M,M;n	136a,X0;U	af

TEXT ·Fn3230(SB),$96-52
X
B m+0(FP),D
J l0+8(FP),K
B l1+16(FP),F
J l2+24(FP),M
J l3+28(FP),H
J l4+32(FP),N
J l5+36(FP),T
J l6+40(FP),I
J l7+44(FP),O
B	32(D),E;A	80(D),S;A	S,64a;C-16(S),V;A	V,80(D);C-4(S),V;A	V,76a;A$0,(E)(V*1);L	M,M;R	ac;L	K,K;c	a1;C-8(K),H;A	H,H;A(H)(E*1),H;A	T,T;A	H,(E)(T*1);L	H,H;c	a0;A	I,F;B$-1,(E)(F*1);A	O,F;v$0,(E)(F*1);Z	F,F;U	al;a0:A	N,K;A$1,F;A$8521178,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn3102(SB)
B	m+0(FP),E
G	40(E),$0;R	aj;B	E,D;A	64a,S;A$-1,F;U	al;a1:z	16(F),E;B	E,80a;k	E,$17;Ad	a2;C-1(E),Y;G	Y,$14;Ad	a3;a2:A	N,K;A$1,F;A$8520945,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn3102(SB)
B	m+0(FP),D
G	40(D),$0;R	aj;B	32(D),E;B	80a,F;k	F,$17;B	F,N
A	l5+36(FP),T
B	D,F;U	a9;a3:
B	F,l1+16(FP)
G	E,$16;R	a4;A	H,K;B D,(g);A K,8a;P ·gcasmFwdFn33573(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aj;A	64a,M;W$-4,M;A	D,K;B	F,D
A	l3+28(FP),F
B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn31670(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	aj;B	32(E),H;B	80a,F;k	F,$17;B	F,N;B	H,E
B	m+0(FP),F
B	l1+16(FP),H
U	a8;a4:A$256,K;B D,(g);A K,8a;P ·gcasmFwdFn34278(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aj;A	D,72a;L	D,D;R	a5;B	32(F),E;U	a6;a5:A	64a,M;W$-4,M;A	D,K;B	F,D
A	l3+28(FP),F
B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn32112(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	aj;B	32(D),E;A	72a,D
B	m+0(FP),F
a6:
B	l1+16(FP),H
k	H,$-16;c	a7;B	80a,N;k	N,$17;U	a8;a7:A	64a,E;W$-4,E;A	D,K;n	·gcf64_fff0000000000000(SB),X0;B	F,D;A	E,F;B D,(g);A K,8a;n X0,16a;A F,24a;P ·gcasmFwdFn32119(SB)
B	m+0(FP),D
G	40(D),$0;R	aj;B	32(D),E;B	80a,F;k	F,$17
B	l1+16(FP),H
B	F,N;A	72a,D
B	m+0(FP),F
a8:
A	l7+44(FP),T
A	T,T;v$1,(E)(T*1)
A	l5+36(FP),T
A	T,I;A	D,(E)(I*1)
A	l6+40(FP),I
A	I,I;B	H,(E)(I*1);a9:AC	aa;B	F,D;A	64a,S;A$-1,F;U	al;aa:B	F,D;B	N,F;A$1,H;y	F,H;Af$196609,H;R	ab;A	64a,S;A$-1,F;U	al;ab:A	T,H;A(E)(H*1),H;B	D,F;A	H,D;U	af;ac:A$256,K;B D,(g);A K,8a;P ·gcasmFwdFn34278(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aj;L	D,D;R	ad;B	32(F),E;U	ae;ad:A	D,68a;A	64a,M;W$-4,M;A	D,K;B	F,D
A	l3+28(FP),F
B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn32112(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	aj;B	32(D),E;A	68a,D
B	m+0(FP),F
ae:
A	l7+44(FP),N
A	N,N;v$1,(E)(N*1)
A	l5+36(FP),N
A	N,N;A	D,(E)(N*1)
A	l6+40(FP),N
A	N,N;B$1,(E)(N*1);af:A	76a,H;A(E)(H*1),N;L	D,D;R	ag;L	N,N;AO	ah;ag:L	N,N;AI	ai;B	F,D;A	64a,S;Z	F,F;U	al;ah:A$7,(E)(H*1);ai:B	F,D
A	l4+32(FP),K
A$1,F;A$8684441,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn3102(SB)
B	m+0(FP),E
G	40(E),$0;c	ak;aj:Z	D,D
A D,r0+48(FP)
l
ak:B	E,D;A	64a,S;A$-1,F;al:A	S,80(D);A	F,D
A D,r0+48(FP)
l

TEXT ·Fn32325(SB),$96-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,T;u	N,T;B	32(D),N;G	T,$65536;Ah	a2;C-16(H),T;A	T,80(D);L	F,F;c	a4;L	M,M;Ah	a4
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,68a;C	244(K),T;A	T,84a;A(T)(N*1),I;L	I,I;c	a0;A	I,K;B D,(g);A K,8a;P ·gcasmFwdFn35260(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),N
A	l1+12(FP),F
A	l0+8(FP),K
A	68a,H
A	l2+16(FP),M
A	84a,T;a0:C	248(K),I;A	I,80a;A(I)(N*1),O;L	O,O;c	a1;A	O,K;B D,(g);A K,8a;P ·gcasmFwdFn35260(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),N
A	l1+12(FP),F
A	l0+8(FP),K
A	68a,H
A	l2+16(FP),M
A	84a,T;A	80a,I;a1:C-4(H),O;A$0,(N)(O*1);L	M,M;c	a4;A	O,76a;Z	E,E;Z	S,S;U	a7;a2:P Hp0(SB);a3:Ak	D,D;U	a3;a4:A	H,80(D)
l
a5:
l
a6:
A	l1+12(FP),F
A	l0+8(FP),K
A	68a,H;A	V,M;A	84a,T;A	80a,I;A	64a,E;A	O,S;A	76a,O;a7:C	188(K),V;A(V)(N*1),V;L	E,E;c	a8;A	E,Y;AF$4,E;C(E)(V*1),E;C	12(E),E;A	E,E;A(E)(N*1),E;G	Y,E;Ah	a9;A	Y,E;U	a9;a8:Z	E,E;a9:A	E,Y;AF$4,Y;C(Y)(V*1),V;C	16(V),V;U	ab;aa:W$16,V;A	T,E;A	84a,T;ab:A	V,Y;A(Y)(N*1),Y;G	Y,$1;c	a4;C	1(E),T;G	Y,$5;R	aa;G	E,$-2;AO	a4;A	T,64a;A	S,60a;C(F)(S*4),V;A	V,V;A(V)(N*1),V;L	V,V;R	ac;Z	E,E;U	ae;ac:A	V,Y;A(Y)(N*1),Y;W$16,Y;d	Y,N;J(N),N;B	64(D),Y;k	Y,N;AC	ai;B	56(D),Y;y$4,N;B(Y)(N*1),E;B	8(Y)(N*1),N;B	Ty3(SB),Y;k	E,Y;R	ah;B(N),F;A	V,K;B	N,E;j$-32;P	F;j$32
B	m+0(FP),F
G	40(F),$0;R	a5;L	D,D;c	ad
A	l0+8(FP),K
A	68a,H;A	64a,T;A	D,E;B	F,D;U	ae;ad:B	32(F),E;A	76a,N;A$7,(E)(N*1);B	F,D
A	l0+8(FP),K
A	68a,H;A	64a,T;Z	E,E;ae:W$-4,H;A	H,72a;A	T,F;A	E,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn32321(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),E;A	80a,N;A(N)(E*1),E;L	E,E;R	af;A$20423,K;A$20424,F;Z	M,M;A	72a,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn35240(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a5;B	32(E),N;A	80a,T;A	D,(N)(T*1);A	D,E
B	m+0(FP),D
af:A	E,K;A	64a,F;A$1,M;A	72a,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn35257(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),N;A	76a,T;A(N)(T*1),I;A	60a,O;r	O;L	I,I;SETLE	R12B;Q	R12B,S
A	l2+16(FP),V
G	V,O;SETGT	R15B;Q	R15B,Y;L	S,Y;R	a6;L	I,I;AI	ag;A	68a,H;U	a4;ag:
A	l0+8(FP),F
C	204(F),E;A$0,(N)(E*1);C	192(F),E;A$0,(N)(E*1);C	207(F),E;A$0,(N)(E*1);W$124,F;s(N)(F*1),E;A	E,H;q$30,E;L$1,H;A$2,H;AM	H,E;AP	E,(N)(F*1);A	84a,F;A(F)(N*1),K;B D,(g);A K,8a;P ·gcasmFwdFn35245(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),F;A	84a,E;A$0,(F)(E*1);A	80a,E;A(E)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn35245(SB)
B	m+0(FP),F
G	40(F),$0;R	a5;B	32(F),E
A	l0+8(FP),K
C	232(K),M;v$0,(E)(M*1);W$224,K;A$0,(E)(K*1);A	80a,K;A$0,(E)(K*1);B	F,D;A	68a,H;U	a4;ah:B	E,D;B	Y,K;B	Ty1(SB),F;P	Tsig(SB);ai:P	Tbnd(SB);Ak	D,D

TEXT ·Fn3233(SB),$112-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),F;A	F,96a;W$-16,F;A	F,92a;A	F,80(D);Z	K,K;B D,(g);A K,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),D
G	40(D),$0;R	av;B	32(D),E
A	l0+8(FP),K
C	28(K),H;A(H)(E*1),H;C-3(H),M;G	M,$-3;AC	at;A	H,68a;C	56(K),M;Q(M)(E*1),M;C	48(K),N;G	M,$6;R	a0;A	N,F;A(F)(E*1),F;U	a1;a0:A	N,76a;A	N,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11520(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	av;L	D,D;c	as;B	32(E),F
A	l0+8(FP),K
B	F,E;A	D,F
B	m+0(FP),D
a1:A	F,88a;C	16(K),F;A(F)(E*1),K;A	K,64a;W$-32,K;A	K,72a;B D,(g);A K,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),D
G	40(D),$0;R	av;B	32(D),E;A	64a,I;W$-24,I;A	I,I;A(I)(E*1),I;L	I,I;c	ar;A	68a,I;G	I,$1;R	a2;A	88a,F;C	16(F),I;A(E)(I*1),M;W$20,F;A	72a,K;Z	H,H;A$1,N
A	l1+12(FP),T
B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;P ·gcasmFwdFn3232(SB)
B	m+0(FP),E
G	40(E),$0;R	av;A	96a,H;U	ax;a2:
A	l0+8(FP),K
W$64,K;A	K,84a;A	96a,F;W$-5,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13638(SB);B 16a,D
B	m+0(FP),E
G	40(E),$0;R	av;B	32(E),I;A	96a,H;C-5(H),O;Q(O)(I*1),O;G	O,$1;R	am
A	l0+8(FP),N
W$72,N;Q(N)(I*1),N;G	N,$10;R	a3;A	84a,T;A	T,T;A(I)(T*1),K;C	16(K),T;Q(I)(T*1),N;W$8,K;U	a4;a3:A	84a,K;a4:Q	R8B,N;W$-2,N;J	N,N;k	N,$17;Ad	ak;z ·Fn3233_jt475(SB),D;U(D)(N*8);t$0x0F;t$0x1F;t$0x80;AR$0xD3DDE059;t$0x0F;t$0x1F;t$0x80;AR$0x2C221FA6;U a5;t$0x0F;t$0x1F;t$0x80;AR$0xD3DBA71C;t$0x0F;t$0x1F;t$0x80;AR$0x2C2458E3;U a6;t$0x0F;t$0x1F;t$0x80;AR$0xCEB138F6;t$0x0F;t$0x1F;t$0x80;AR$0x314EC709;U a7;t$0x0F;t$0x1F;t$0x80;AR$0xCEB37599;t$0x0F;t$0x1F;t$0x80;AR$0x314C8A66;U a8;t$0x0F;t$0x1F;t$0x80;AR$0xCEB697A1;t$0x0F;t$0x1F;t$0x80;AR$0x3149685E;U a9;t$0x0F;t$0x1F;t$0x80;AR$0xCEB68856;t$0x0F;t$0x1F;t$0x80;AR$0x314977A9;U aa;t$0x0F;t$0x1F;t$0x80;AR$0xCEB9A6F8;t$0x0F;t$0x1F;t$0x80;AR$0x31465907;U ab;t$0x0F;t$0x1F;t$0x80;AR$0xCEAB372B;t$0x0F;t$0x1F;t$0x80;AR$0x3154C8D4;U ac;t$0x0F;t$0x1F;t$0x80;AR$0xDCAFC797;t$0x0F;t$0x1F;t$0x80;AR$0x23503868;U ah;t$0x0F;t$0x1F;t$0x80;AR$0xCEAE299F;t$0x0F;t$0x1F;t$0x80;AR$0x3151D660;U ad;t$0x0F;t$0x1F;t$0x80;AR$0xCE99B807;t$0x0F;t$0x1F;t$0x80;AR$0x316647F8;U ae;t$0x0F;t$0x1F;t$0x80;AR$0xCE99A8BC;t$0x0F;t$0x1F;t$0x80;AR$0x31665743;U af;t$0x0F;t$0x1F;t$0x80;AR$0xCE9CC75E;t$0x0F;t$0x1F;t$0x80;AR$0x316338A1;U ag;t$0x0F;t$0x1F;t$0x80;AR$0xDCAD900D;t$0x0F;t$0x1F;t$0x80;AR$0x23526FF2;U ai;t$0x0F;t$0x1F;t$0x80;AR$0xDCB5C7AF;t$0x0F;t$0x1F;t$0x80;AR$0x234A3850;U aj;a5:A$8905609,D;U	al;a6:A$8879606,D;U	al;a7:A$8482294,D;U	al;a8:A$8524692,D;U	al;a9:A$8850815,D;U	al;aa:A$8423666,D;U	al;ab:A	K,N;A(N)(I*1),N;W$16,N;A(I)(N*1),N;W$4,N;A(N)(I*1),N;W$20,N;A	N,D;U	al;ac:A$8987399,D;U	al;ad:A$8952984,D;U	al;ae:A$8952703,D;U	al;af:A$9017202,D;U	al;ag:A$9023364,D;U	al;ah:P Hp0(SB);U	ay;ai:A$8787396,D;U	al;aj:A$8524527,D;U	al;ak:A$8793884,D;al:A	92a,M;A	M,H;A	D,(I)(H*1);B	E,D;A$2,K;A$8753489,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11510(SB)
B	m+0(FP),E
G	40(E),$0;R	av;A	96a,H;U	ax;am:z-2147483648(D),O;B$-4294967297,S;k	S,O;AH	aq;C-4(H),O;A	O,100a;A	D,(I)(O*1);A	88a,F;C	16(F),S;A(I)(S*1),M;k	D,$-1;c	an;G	D,M;Ad	ap;an:W$20,F;W$-4,H;B	E,D;A	72a,K;A$1,N
A	l1+12(FP),T
B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;P ·gcasmFwdFn3232(SB)
B	m+0(FP),D
G	40(D),$0;R	av;B	32(D),E;A	84a,H;A	H,H;A(E)(H*1),K;C	24(K),H;A(H)(E*1),H;L	H,H;c	ao;A	100a,H;d	H,E;J(E),F;B D,(g);A K,8a;B F,16a;P ·gcasmFwdFn11616(SB)
B	m+0(FP),E
G	40(E),$0;R	av;A	96a,H;U	ax;ao:A	K,80a;W$8,K;B D,(g);A K,8a;P ·gcasmFwdFn13804(SB)
B	m+0(FP),F
G	40(F),$0;R	av;B	32(F),D;A	80a,E;C	16(E),K;A$4,(D)(K*1);A	100a,K;d	D,K;J(K),K;W$8,E;B	K,(D)(E*1);B	F,E;A	96a,H;U	ax;ap:
A	l1+12(FP),D
W$8,D;A$2,(I)(D*1);U	ax;aq:B	·_consts+248(SB),H;A$1,(I)(H*1);B	E,D;Z	K,K;A$9474557,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn3097(SB)
B	m+0(FP),E
G	40(E),$0;R	av;B	32(E),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);A	96a,H;U	ax;ar:Z	K,K;A$8656298,F;A	K,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	av;A	96a,H;U	ax;as:B	E,D;A$9,F;A$1,E;A$4,K;A	76a,H;U	au;at:A$1,K;A$2,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	av;A$1,F;Z	E,E;Z	K,K;Z	H,H;au:Z	M,M;A	H,N;A	K,H;A	F,K;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;c	aw;av:
l
aw:A	96a,H;ax:A	H,80(E)
l
ay:U	ay

TEXT ·Fn32358(SB),$104-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
A	80(D),E;A	96(D),N;A	E,T;u	N,E;G	E,$65536;AQ	a0;P Hp0(SB);U	ai;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	T,92a;C-96(T),E;A	E,68a;B	32(D),N;A	E,80(D);Z	H,H;Z	I,I;Z	O,O;Z	S,S;Z	V,V;U	a2;a1:
A	l1+12(FP),F
A	l0+8(FP),K
A	92a,T;A	I,H;A	N,I;A	S,V;B	E,N;A	M,S;A	68a,E
A	l2+16(FP),M
a2:A	I,64a;L	H,H;c	a5;L	O,O;R	a3;C	8(K),Y;A(N)(Y*1),Y;C	4(K),F;d	N,F;AG(F),F;A	F,88a;AJ$5,F;A	88a,I;L	I,I;AN	Y,F;G	H,F;Ah	a6;U	aa;a3:G	O,$2;R	a6;C	8(K),Y;A(N)(Y*1),Y;C	4(K),F;d	N,F;AG(F),F;A	F,88a;AJ$5,F;A	88a,I;L	I,I;AN	Y,F;G	H,F;AH	a6;C-1(F),Y;G	H,Y;R	a6;C	16(K),Y;A(N)(Y*1),Y;AK$1,I;AH	a4;C	6(K),Y;a4:C(Y)(H*2),I;A	I,I;s(N)(I*1),I;G	I,$39;R	a6;U	ab;a5:C	8(K),Y;A(N)(Y*1),Y;C	4(K),F;d	N,F;AG(F),F;A	F,88a;AJ$5,F;A	88a,I;L	I,I;AN	Y,F;L	F,F;AO	ae;a6:C-12(T),I;A	V,(N)(I*1);C-16(T),I;A	H,(N)(I*1);C-4(T),V;A	S,(N)(V*1);C-8(T),S;A	O,(N)(S*1);B(N)(I*1),I;A	E,O;B	I,(N)(O*1);B(N)(S*1),I;C-88(T),O;B	I,(N)(O*1);C-80(T),N;A	N,88a;A	E,F;A	M,H;A	K,M;A	N,K;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn32357(SB)
B	m+0(FP),D
B	32(D),E
A	l2+16(FP),H
A	H,N;A(E)(N*1),N;L	N,N;AI	ad;A	92a,K;C-72(K),N;C-76(K),T;C-80(K),I;C-68(K),O;A(O)(E*1),M;A(N)(E*1),O;A(T)(E*1),S;A(I)(E*1),I;G	M,$-15;R	a7;A	64a,N;r	N;U	a9;a7:L	M,M;Ah	a8;G	S,$65536;A$2,T;A$1,V;BA	V,T;A	64a,V;C(V)(T*1),N;U	a9;a8:
A	l1+12(FP),F
A	F,V;A(V)(E*1),V;W$8,V;d	E,V;J(V),V;B	64(D),Y;k	Y,V;AC	ah;B	56(D),Y;y$4,V;B(Y)(V*1),E;B	8(Y)(V*1),V;B	Ty10(SB),Y;k	E,Y;R	ag;A	N,84a;A	O,56a;A	T,80a;A	S,48a;A	I,60a;A	M,52a;B(V),H;A	88a,K;B	V,E;j$-24;P	H;j$24
B	m+0(FP),D
G	40(D),$0;R	ac;B	32(D),F;A	84a,E;A(E)(F*1),E;A	E,72a;A	80a,E;d	E,F;AG(F),F;A	F,76a;A	88a,K;B D,(g);A K,8a;P ·gcasmFwdFn35521(SB);J 16a,D;A	76a,F;A	F,E;AJ$5,F;L	E,E;A	72a,E;AN	E,F
B	m+0(FP),D
G	40(D),$0;R	ac;B	32(D),E;A	64a,T;C(T)(F*1),N;A	92a,K
A	l2+16(FP),H
A	52a,M;A	60a,I;A	56a,O;A	48a,S;a9:L	I,I;AQ	a1;U	af;aa:A	T,K;A	64a,N;U	af;ab:A	T,K;A	64a,N;U	af;ac:Z	D,D
A D,r0+24(FP)
l
ad:A	92a,K;A	64a,N;U	af;ae:A	T,K;A	64a,N;af:A	K,80(D);A	N,D
A D,r0+24(FP)
l
ag:B	E,D;B	Y,K;B	Ty1(SB),F;P	Tsig(SB);ah:P	Tbnd(SB);ai:U	ai

TEXT ·Fn32446(SB),$56-20
X
B m+0(FP),D
J l0+8(FP),K
A	80(D),H;A	96(D),M;A	H,N;u	M,H;G	H,$65536;AQ	a0;P Hp0(SB);U	b4;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);C	460(K),M;A(M)(H*1),M;L	M,M;c	a1;A	M,N;A(N)(H*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	b3;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	b2;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
a1:C	456(K),M;A(M)(H*1),M;L	M,M;c	a2;A	M,N;A(H)(N*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	b1;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	b0;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
a2:C	452(K),M;A(M)(H*1),M;L	M,M;c	a3;A	M,N;A(H)(N*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	az;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	ay;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
a3:C	448(K),M;A(M)(H*1),M;L	M,M;c	a4;A	M,N;A(H)(N*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	ax;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	aw;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
a4:C	444(K),M;A(M)(H*1),M;L	M,M;c	a5;A	M,N;A(H)(N*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	av;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	au;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
a5:C	440(K),M;A(M)(H*1),M;L	M,M;c	a6;A	M,N;A(H)(N*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	at;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	as;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
a6:C	436(K),M;A(M)(H*1),M;L	M,M;c	a7;A	M,N;A(H)(N*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	ar;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	aq;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
a7:C	432(K),M;A(M)(H*1),M;L	M,M;c	a8;A	M,N;A(H)(N*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	ap;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	ao;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
a8:C	428(K),M;A(M)(H*1),M;L	M,M;c	a9;A	M,N;A(H)(N*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	an;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	am;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
a9:C	424(K),M;A(M)(H*1),M;L	M,M;c	aa;A	M,N;A(H)(N*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	al;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	ak;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
aa:C	420(K),M;A(M)(H*1),M;L	M,M;c	ab;A	M,N;A(H)(N*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	aj;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	ai;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
ab:C	416(K),M;A(M)(H*1),M;L	M,M;c	ac;A	M,N;A(H)(N*1),N;W$4,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	ah;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty5(SB),H;k	T,H;R	ag;B(E),F;A	M,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),H
A	l0+8(FP),K
ac:C	8(K),F;A$25855404,(H)(F*1);C	368(K),F;Q(H)(F*1),F;L	F,F;c	ad;C	360(K),F;A(F)(H*1),K;B D,(g);A K,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),D
G	40(D),$0;R	ae
A	l0+8(FP),K
ad:W$344,K;B D,(g);A K,8a;P ·gcasmFwdFn32298(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),F
A	l0+8(FP),K
C	248(K),E;A$25857368,(F)(E*1);W$252,K;B D,(g);A K,8a;P ·gcasmFwdFn35521(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),F
A	l0+8(FP),K
C	228(K),E;A$25857888,(F)(E*1);W$232,K;B D,(g);A K,8a;P ·gcasmFwdFn32607(SB)
B	m+0(FP),D
G	40(D),$0;R	ae
A	l0+8(FP),K
W$36,K;B D,(g);A K,8a;P ·gcasmFwdFn35521(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;c	af;ae:Z	D,D
A D,r0+16(FP)
l
af:W$32,80(F)
A	l0+8(FP),D
A D,r0+16(FP)
l
ag:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ah:P	Tbnd(SB);ai:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);aj:P	Tbnd(SB);ak:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);al:P	Tbnd(SB);am:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);an:P	Tbnd(SB);ao:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ap:P	Tbnd(SB);aq:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ar:P	Tbnd(SB);as:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);at:P	Tbnd(SB);au:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);av:P	Tbnd(SB);aw:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ax:P	Tbnd(SB);ay:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);az:P	Tbnd(SB);b0:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);b1:P	Tbnd(SB);b2:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);b3:P	Tbnd(SB);b4:U	b4

TEXT ·Fn33000(SB),$184-40
X
B m+0(FP),D
J l0+8(FP),K
n l1+16(FP),X0
J l2+24(FP),F
J l3+28(FP),M
J l4+32(FP),H
J l5+36(FP),N
B	32(D),T;A	80(D),I;C-160(I),O;A	O,80(D);A	N,S;A(T)(S*1),S;L	S,S;AI	ao;A	K,S;A(S)(T*1),S;W$36,S;d	S,T;J(T),T;B	64(D),S;k	S,T;AC	at;B	56(D),S;y$4,T;B(S)(T*1),V;B	8(S)(T*1),E;B	Ty11(SB),T;k	V,T;R	as
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l2+24(FP)
A	M,l3+28(FP)
A	H,l4+32(FP)
A	N,l5+36(FP)
A	I,112a;A	O,104a;B(E),F;j$-40;P	F;j$40
B	m+0(FP),D
G	40(D),$0;R	ap;n	X0,152a;B D,(g);n X0,8a;P ·gcasmFwdFn34592(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;L	D,D;c	a0;n	152a,X0;Z	O,O;U	ad;a0:n	·gcf64_c350000000000000(SB),X1;n	152a,X0;AA	X0,X1;AC	a1;n	·gcf64_c350000000000000(SB),X1;U	a3;a1:n	·gcf64_4350000000000000(SB),X1;AA	X1,X0;AC	a2;n	·gcf64_4350000000000000(SB),X1;U	a3;a2:Ac	X0,X1;a3:AV	X2,X2;AA	X1,X2;AC	a4;B	X1,I;BTCQ$63,I;B	I,X3;U	a5;a4:Ac	X1,X3;a5:Q	Sse41(SB),I;L	I,I;c	a6;Ay$1,X3,X3;U	a7;a6:B	E,168a;n	X1,144a;Ac	X3,X0;n X0,(g);P ·gcasmMathFloor(SB);n 8a,X0
B	m+0(FP),F
B	168a,E;n	144a,X1;AV	X2,X2;Ac	X0,X3;n	152a,X0;a7:AA	X3,X3;R	a8;JPC	a9;a8:Z	I,I;U	ac;a9:n	·gcf64_c3e0000000000000(SB),X4;AA	X3,X4;AE	aa;B$-9223372036854775808,I;U	ac;aa:n	·gcf64_43e0000000000000(SB),X4;AA	X4,X3;AE	ab;B$9223372036854775807,I;U	ac;ab:Ar	X3,I;ac:B	I,O;NEGQ	I;AA	X1,X2;CMOVQHI	I,O;ad:
A	l0+8(FP),I
C	8(I),S;A(S)(E*1),K;L	K,K;R	ae
A	l2+24(FP),M
A	l3+28(FP),S
U	ai;ae:C	32(I),S;Q(E)(S*1),S;L	S,S;R	af
A	l2+24(FP),M
A	l3+28(FP),S
U	ai;af:
A	l2+24(FP),M
C	8(M),S;A(S)(E*1),V;C	4(M),Y;z(E)(Y*1),D;AG(D),D;A	D,H;Al$5,D;A	D,92a;C	16(I),N;n(E)(N*1),X1;z(O)(O*1),T;z(T)(T*4),T;AV	X2,X2;AS	T,X2;L	H,H;AN	V,D;AA	X2,X1;AC	ag;A	K,100a;A	S,132a;A	Y,128a;A	N,124a;A	D,88a;B	O,136a;U	ar;ag:A	92a,N;ah:
A	l3+28(FP),S
u	D,S;L	H,H;AN	V,N;W	N,S;ai:AV	X1,X1;AS	O,X1;AA	X1,X0;R	aj;JPC	ak;aj:L	K,K;U	al;ak:L	K,K;R	an;al:c	am;C	4(I),T;A(E)(T*1),E;W	S,E;B	F,D;A	M,F;A	E,M
A	l4+32(FP),H
A	l5+36(FP),N
B D,(g);A K,8a;n X0,16a;A F,24a;A M,28a;A H,32a;A N,36a;P ·gcasmFwdFn32969(SB)
B	m+0(FP),E
G	40(E),$0;R	ap;B	E,D;A	112a,I;U	ao;am:A	S,96a;A	112a,H;C-60(H),M;A	M,132a;AP$2,(E)(M*1);W$-64,H;A$26254004,(E)(H*1);C	12(I),H;A(E)(H*1),E;A	E,108a;B	F,D;A	104a,K;B D,(g);A K,8a;n X0,16a;P ·gcasmFwdFn32038(SB);J 24a,D
B	m+0(FP),F
G	40(F),$0;R	ap;A	D,84a;A	112a,M;W$-64,M;A	M,120a;A	108a,K
A	l5+36(FP),H
A	D,E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn32064(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	ap;A	84a,K;B D,(g);A K,8a;P ·gcasmFwdFn32044(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	ap;B	32(D),E
A	l0+8(FP),I
W$4,I;A(I)(E*1),I;A	112a,O;W$-56,O;A(O)(E*1),O;A	132a,S;d	S,E;AG(E),T;A	T,E;AJ$5,E;A	96a,S;C(S)(I*1),F;L	T,T;AN	O,E
A	l2+24(FP),K
Z	M,M;A	120a,H;A	M,N;A	E,T;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;P ·gcasmFwdFn35558(SB);J 32a,D
B	m+0(FP),D
G	40(D),$0;R	ap;A	120a,K;B D,(g);A K,8a;P ·gcasmFwdFn35521(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ap;B	F,D;A	112a,I;U	ao;an:W$4,I;A(E)(I*1),E;C(S)(E*1),H;B	F,D;B	O,F
A	l4+32(FP),N
A	l5+36(FP),T
B D,(g);A K,8a;B F,16a;A M,24a;A H,28a;A N,32a;A T,36a;P ·gcasmFwdFn32966(SB)
B	m+0(FP),E
G	40(E),$0;R	ap;B	E,D;A	112a,I;ao:A	I,80(D)
l
ap:
l
aq:B	D,F
A	l2+24(FP),M
A	l0+8(FP),I
B	O,T;ar:B	T,160a;W$4,I;A	I,116a;A(E)(I*1),I;A	104a,H;A	H,O;AP$32,(E)(O*1)
A	l3+28(FP),E
W	I,E;B	F,D;A	M,K;A	E,F;Z	M,M;A	M,N;A$1,T;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;P ·gcasmFwdFn35518(SB);J 32a,D
B	m+0(FP),D
G	40(D),$0;R	ap;B	32(D),E;A	116a,I;A(I)(E*1),E
A	l3+28(FP),I
C(E)(I*1),H;A	100a,K;Z	F,F
A	l2+24(FP),M
A	l4+32(FP),N
A	l5+36(FP),T
B D,(g);A K,8a;B F,16a;A M,24a;A H,28a;A N,32a;A T,36a;P ·gcasmFwdFn32966(SB)
B	m+0(FP),D
G	40(D),$0;R	ap;B	32(D),E;A	124a,I;n(E)(I*1),X1;B	160a,O;d	O,O;z(O)(O*4),O;AV	X2,X2;AS	O,X2;AA	X2,X1;Ad	aq;A	128a,S;d	E,S;AG(S),N;A	132a,S;A(S)(E*1),V;A	N,H;Al$5,N;A	88a,D
B	m+0(FP),F
A	100a,K
A	l2+24(FP),M
A	l0+8(FP),I
B	136a,O;n	152a,X0;U	ah;as:B	V,D;B	T,K;B	Ty1(SB),F;P	Tsig(SB);at:P	Tbnd(SB);Ak	D,D

TEXT ·Fn33354(SB),$120-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
A	80(D),E;A	96(D),T;A	E,I;u	T,E;G	E,$65536;AQ	a0;P Hp0(SB);U	b4;a0:B	32(D),E;C-32(I),T;A	T,80(D);A	M,T;A(T)(E*1),I;L	I,I;AI	a2;A	F,I;q$-256,F;G	F,$256;c	a1;A$1,(E)(T*1);U	a3;a1:C	88(K),O;A	I,(E)(O*1);U	a3;a2:A	F,I;a3:A(T)(E*1),O;L	O,O;AI	ax
B	D,m+0(FP)
B	T,104a;C-259(I),O;G	O,$1;Ad	as;C	277(K),O;Q(O)(E*1),S;L	S,S;R	as
A	K,l0+8(FP)
A	I,96a
A	M,l2+16(FP)
A	O,92a;A	80(D),K;A	K,80a;C-48(K),E;A	E,80(D);W$-36,K;A	K,88a;Z	F,F;A	F,M;A	F,H;A	F,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn34401(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	az;B	32(E),H;C	4(D),M;Q(M)(H*1),M;L	M,M;R	a4;A$9844351,M;U	a6;a4:G	M,$1;R	a5;C	19(D),M;U	a6;a5:G	M,$2;R	ay;C	28(D),N;A(N)(H*1),N;W$4,N;A(N)(H*1),N;L	N,N;A$9844351,M;AM	N,M;a6:A	D,72a
A	l0+8(FP),N
C	236(N),T;A	T,100a;Q(T)(H*1),I;L	I,I;c	a8;G	I,$1;c	a7;G	I,$2;R	ay;C	260(N),I;A(I)(H*1),I;W$4,I;A(I)(H*1),H;L	H,H;A$9844351,I;AM	H,I;U	a9;a7:C	251(N),I;U	a9;a8:A$9844351,I;a9:B	E,D;A	M,K;A	I,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37990(SB);J 16a,D;L	D,D;c	af
B	m+0(FP),D
B	32(D),F;A	100a,E;Q(E)(F*1),E;L	E,E;c	ad;G	E,$1;c	ac;G	E,$2;c	aa;P Hp0(SB);U	b3;aa:
A	l0+8(FP),E
C	260(E),H;A(H)(F*1),H;C	8(H),M;A(M)(F*1),M;L	M,M;R	ae;W$4,H;A(F)(H*1),H;L	H,H;R	ab;A$9844351,H;ab:A	H,M;Q(M)(F*1),F;G	F,$64;A$9844351,F;AT	F,H;U	ag;ac:
A	l0+8(FP),M
C	251(M),F;A	M,E;A	F,M;U	ae;ad:
A	l0+8(FP),E
A$9844351,M;ae:A	M,H;U	ag;af:
B	m+0(FP),D
Z	H,H;ag:A	H,84a;A	72a,K;B D,(g);A K,8a;P ·gcasmFwdFn34397(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	az;B	32(D),E;A	80a,H;W$-36,H;A	H,100a;A$0,(E)(H*1);Z	K,K;A	84a,F;A	88a,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn35658(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	az;A	D,76a;A	D,K;A$8876555,F;A	K,M;A	88a,H;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn35660(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	az;B	32(D),E;A	100a,H;A(H)(E*1),M;L	M,M;AI	ap;A	76a,K;L	K,K;c	ar;A	80a,F;C-40(F),M;A$0,(E)(M*1);G	F,$36;c	an;A	88a,N;A	N,N;A(N)(E*1),T;L	T,T;AO	ah;Z	T,T;U	ao;ah:C	4(K),T;C	88(K),I;A(I)(E*1),I;A	I,O;q$-268435456,I;A(T)(E*1),T;G	I,$-536870912;R	ak;q$268435455,O;L	O,O;c	ai;W$24,T;A(T)(E*1),T;C(T)(O*4),T;U	aj;ai:A$26272376,T;aj:A	T,I;A(I)(E*1),I;W$4,T;U	al;ak:Z	T,T;Z	I,I;al:G	F,$40;c	am;C-40(F),O;A	O,O;A	I,(E)(O*1);am:L	T,T;R	ao;A$17,(E)(N*1);an:Z	T,T;ao:A(H)(E*1),H;L	H,H;AI	aq;L	T,T;c	aq;A(M)(E*1),H;G	H,$2;Ah	aq;A	T,H;A(H)(E*1),H
A	l0+8(FP),M
C	278(M),N;v	SIB,(E)(N*1);C	4(T),H;A(H)(E*1),H;C	279(M),N;v	SIB,(E)(N*1);U	aq;ap:A	76a,K;L	K,K;c	ar;aq:B D,(g);A K,8a;P ·gcasmFwdFn35641(SB)
B	m+0(FP),D
G	40(D),$0;R	az;B	32(D),E;ar:A	80a,H;A	H,80(D);A	92a,H;v$1,(E)(H*1)
A	l0+8(FP),K
A	l2+16(FP),M
B	104a,T;A	96a,I;as:C	280(K),H;A(H)(E*1),N;L	N,N;R	ax;A	H,92a;G	I,$258;c	au;G	I,$259;R	at;C	278(K),N;Q(E)(N*1),N;L	N,N;R	au;U	ax;at:G	I,$260;R	ax;C	279(K),N;Q(E)(N*1),N;L	N,N;c	ax;au:A$0,(E)(T*1);W$232,K;A	M,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn34212(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	az;B	32(E),H;A	92a,M;A	D,(H)(M*1);B	104a,N;A(N)(H*1),N;L	N,N;AI	av;B	E,D;U	ax;av:L	D,D;c	aw;A	D,N;A(N)(H*1),N;W$4,N;d	N,H;J(H),H;B	64(E),N;k	N,H;AC	b2;B	56(E),N;y$4,H;B(N)(H*1),T;B	8(N)(H*1),H;B	Ty5(SB),K;k	T,K;R	b1;B(H),F;A	D,K;B	E,D;B	H,E;j$-40;P	F;j$40
B	m+0(FP),F
G	40(F),$0;R	az;B	32(F),H;B	F,E;A	92a,M;aw:A$0,(H)(M*1);B	E,D;ax:W$32,80(D)
l
ay:P Hp0(SB);U	b0;az:
l
b0:U	b0;b1:B	T,D;B	Ty1(SB),F;P	Tsig(SB);b2:P	Tbnd(SB);b3:U	b3;b4:U	b4

TEXT ·Fn3336(SB),$96-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),F;A	F,60a;W$-96,F;A	F,68a;A	F,80(D);Z	K,K;B D,(g);A K,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),D
G	40(D),$0;R	a4;B	32(D),E
A	l0+8(FP),N
C	28(N),T;A(T)(E*1),K;C	24(N),T;A	T,84a;Q(T)(E*1),T;A	60a,H;C-32(H),I;A	I,I;C-24(H),O;A	O,(E)(I*1);B	·_consts+256(SB),I;A(I)(E*1),I;C-44(H),O;A	I,(E)(O*1);C-28(H),I;A	I,80a;C-36(H),O;C-16(H),S;C-40(H),V;C-8(H),Y;C-48(H),F;C-28(H),M;W$-48,H;W$16,N;G	T,$8;A$0,T;AT	N,T;A	T,(E)(I*1);A	S,(E)(O*1);A	Y,(E)(V*1);A	M,(E)(F*1);A	T,F;A$8794554,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn11539(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a4;G	D,$-1;c	a5;B	32(E),H;A	60a,M;C-8(M),N;B(N)(H*1),T;d$-2147483648,T;B$-4294967297,I;k	I,T;AH	a3;C-16(M),T;B(T)(H*1),O;d$-2147483648,O;k	I,O;AH	a2;C-24(M),O;B(O)(H*1),S;d$-2147483648,S;k	I,S;AE	a0;A	84a,N;Q(H)(N*1),N;C-64(M),T;B$9223372034707292160,I;B	I,(H)(T*1);W$-64,M;G	N,$8;A$4,K;A$3,H;AT	H,K;B	E,D;A$9101494,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),E
G	40(E),$0;R	a4;U	a5;a0:A	N,84a;A	T,76a;A	O,72a;A	80a,F;A(H)(F*1),F;A(F)(H*1),K;A	K,64a;W$-16,K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),D
G	40(D),$0;R	a4;B	32(D),E;A	64a,N;W$-8,N;A	N,N;A(N)(E*1),K;L	K,K;R	a1;Z	K,K;A$8684739,F;A	K,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	a4;U	a5;a1:A	84a,N;A(N)(E*1),F;A	76a,N;A(N)(E*1),M;A	72a,N;A(N)(E*1),H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn31689(SB)
B	m+0(FP),E
G	40(E),$0;R	a4;U	a5;a2:A	84a,N;Q(H)(N*1),N;C-80(M),T;B$9223372034707292160,I;B	I,(H)(T*1);W$-80,M;G	N,$8;A$3,K;A$2,H;AT	H,K;B	E,D;A$9101494,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),E
G	40(E),$0;R	a4;U	a5;a3:A	84a,N;Q(H)(N*1),N;A	68a,M;A	M,T;B$9223372034707292160,I;B	I,(H)(T*1);G	N,$8;A$2,K;A$1,H;AT	H,K;B	E,D;A$9101494,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),E
G	40(E),$0;c	a5;a4:
l
a5:A	60a,D;A	D,80(E)
l

TEXT ·Fn33389(SB),$128-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
B	32(D),E;A	80(D),N;A	N,80a;C-48(N),T;A	T,80(D);C	24(K),T;A	T,116a;B$0,(E)(T*1);C	16(K),T;A$4294967295,I;B	I,(E)(T*1);C	36(K),T;A	T,112a;AP$2,(E)(T*1);A	K,T;A$25881312,(E)(T*1);C	32(K),T;A$26254004,(E)(T*1);C-4(N),T;A	T,108a;A$0,(E)(T*1);W$-4,N;A	N,104a;A	F,K;A	M,F;A	H,M;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn34574(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	a8;B	32(E),I;A	108a,O;A(O)(I*1),S;L	S,S;AO	a0
A	l0+8(FP),F
U	ab;a0:
A	l3+20(FP),S
G	D,S;c	a9;L	S,S;R	a1;A	D,V;s(V)(I*1),V;L	V,V;c	a9;a1:A	112a,V;Q(I)(V*1),Y;AK$0,Y;AH	a2;AP$2,(I)(V*1);a2:A	D,76a
A	l0+8(FP),K
C	32(K),O;A	O,72a;C	40(K),S;A	S,100a;A(S)(I*1),S;d	V,I;AG(I),M;A	M,I;AJ$5,I
A	l2+16(FP),H
A	D,T;u	H,T;Al$1,T;L	M,M;AN	S,I;B	E,D;A	O,K;Z	F,F;A	I,M;A	F,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;P ·gcasmFwdFn35518(SB);J 32a,D
B	m+0(FP),D
G	40(D),$0;R	a8;B	32(D),E;A	80a,K;C-32(K),H;A	H,96a;B$0,(E)(H*1);C-36(K),H;A	H,92a;A	72a,N;A	N,(E)(H*1);C-40(K),H
A	l1+12(FP),N
A	N,(E)(H*1);C-24(K),H;A	H,88a;B$0,(E)(H*1);C-16(K),H;v$0,(E)(H*1);A	100a,H;A(H)(E*1),H;A	112a,N;d	N,E;AG(E),F;A	F,E;AJ$5,E;W$-40,K;A	K,84a;L	F,F;AN	H,E;A	E,F;A	104a,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn34544(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a8;L	D,D;R	a3;B	32(E),F;U	a4;a3:B	E,D
A	l1+12(FP),K
A	76a,F
A	l3+20(FP),M
A	84a,H;A	104a,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn34574(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	a8;B	32(E),F;a4:A	96a,K;A(F)(K*1),K;L	K,K;c	ac;A	88a,H;A(F)(H*1),H;u	K,H;Al$1,H;A	92a,K;A(F)(K*1),K;G	H,$-1;Ah	ac;C	4(K),M;s(M)(F*1),N;AK$4,N;AH	ac;C	12(K),T;A(T)(F*1),T;L$2,N;A$29,I;AM	I,T;G	H,$-1;R	a7;C	16(K),H;A(H)(F*1),H;AK$1,N;AH	a5;C	6(K),H;a5:L	T,T;AO	a6;A	H,D;U	al;a6:A	H,D;U	ak;a7:G	T,H;AW	H,T;U	ah;a8:Z	D,D
A D,r0+24(FP)
l
a9:A	116a,F
A	l2+16(FP),K
A	K,(I)(F*1);aa:
A	l0+8(FP),F
C	28(F),K;A	D,(I)(K*1);ab:A	80a,K;A	K,80(E);A	F,D
A D,r0+24(FP)
l
ac:A	108a,K;A(F)(K*1),K;L	K,K;AO	ad
A	l0+8(FP),F
U	ab;ad:A	112a,K;s(F)(K*1),K;AG	K,H;L$17,K;c	ae
A	l0+8(FP),D
Z	K,K;U	ag;ae:AK$1,H;AH	af
A	l0+8(FP),D
C	38(D),K;U	ag;af:
A	l0+8(FP),D
C	48(D),M;A(M)(F*1),K;ag:A	116a,M;A	K,(F)(M*1);A	100a,M;A(F)(M*1),M;A	H,N;AJ$5,H;L	N,N;AN	M,H;C(K)(H*2),K;A	K,D;B	F,I;U	aa;ah:G	T,$1023;AI	ai;q$31,N;AF$5,T;AB	T,N;U	aj;ai:W$8,K;A	T,(F)(K*1);AB$-32,N;aj:q$65519,N;AP	N,(F)(M*1);U	ac;ak:u	D,H;Al$1,H;A	H,T;U	ah;al:A	H,I;s(F)(I*1),I;L	I,I;c	ak;W$2,H;C(D)(T*2),I;G	I,H;Ad	al;U	ak

TEXT ·Fn33863(SB),$56-32
X
B m+0(FP),D
J l0+8(FP),K
n l1+16(FP),X0
B	32(D),E;C	144(K),H;A(H)(E*1),H;L	H,H;R	a4;C	148(K),H;A(E)(H*1),H;L	H,H;R	a3;C	168(K),D;n(E)(D*1),X1;C	152(K),D;n(E)(D*1),X2;C	160(K),D;d	E,D;C	176(K),F;d	E,F;W$184,K;Q(E)(K*1),E;AY	X1,X0;Aq(D),X2;AZ	X2,X0;Aw(F),X0;G	E,$1;c	a0;Ac	X0,X1;U	aj;a0:AV	X1,X1;AA	X1,X0;R	a1;JPC	a2;a1:n	·gcf64_3ff0000000000000(SB),X1;Aq	X0,X1;U	aj;a2:n	·gcf64_7ff0000000000000(SB),X0
n X0,r0+24(FP)
l
a3:C	152(K),H;n(E)(H*1),X1;C	160(K),H;d	E,H;AZ	X1,X0;Aq(H),X0;U	ae;a4:
A	K,l0+8(FP)
n	X0,l1+16(FP)
A	H,K;A$8469608,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37990(SB);J 16a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	a5;B	E,D
A	l0+8(FP),K
B	H,E
n	l1+16(FP),X0
U	ae;a5:AV	X1,X1
n	l1+16(FP),X2
AA	X2,X1;AC	a6;B	X2,M;BTCQ$63,M;B	M,X0;U	a7;a6:Ac	X2,X0;a7:n	·gcf64_3fe0000000000000(SB),X1;AY	X1,X0;n	·gcf64_4031000000000000(SB),X2;AA	X2,X0;AC	a8;n	·gcf64_4031000000000000(SB),X0;a8:AA	X0,X0;R	a9;JPC	aa;a9:Z	M,M;U	ad;aa:n	·gcf64_c1e0000000000000(SB),X2;AA	X0,X2;AE	ab;A$-2147483648,M;U	ad;ab:n	·gcf64_41e0000000000000(SB),X2;AA	X2,X0;AE	ac;A$2147483647,M;U	ad;ac:CVTTSD2SL	X0,M;ad:B	·_consts+1704(SB),N;C(N)(M*8),N;A	N,N;n(H)(N*1),X0;B	·_consts+1712(SB),N;C(N)(M*8),M;A	M,M;d	H,M;AY(M),X0;AZ	X1,X0;B	E,D
A	l0+8(FP),K
B	H,E;ae:C	148(K),H;A(E)(H*1),H;L	H,H;c	ak;n	X0,40a;A	H,K;A$8469608,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37990(SB);J 16a,D;L	D,D;R	ai;AV	X1,X1;n	40a,X2;AA	X2,X1;AC	af;B	X2,D;BTCQ$63,D;B	D,X0;U	ag;af:Ac	X2,X0;ag:n	·gcf64_404be66666666666(SB),X1;AA	X1,X0;AH	ah
B	m+0(FP),D
B	32(D),D;A$18,F;Z	E,E;U	al;ah:n	·gcf64_4031000000000000(SB),X1;U	aj;ai:n	40a,X1;aj:Ac	X1,X0
n X0,r0+24(FP)
l
ak:C	160(K),D;n(E)(D*1),X1;C	152(K),D;d	E,D;AZ	X1,X0;Aq(D),X0
n X0,r0+24(FP)
l
al:C(F)(E*1),K;AJ$1,K;B	·_consts+1704(SB),H;C(H)(K*8),M;A	M,M;n(D)(M*1),X1;AA	X0,X1;AC	am;A	K,F;U	an;am:C(H)(K*8),E;C	8(E),E;A	E,E;n(D)(E*1),X1;AA	X1,X0;AC	ao;C	1(K),E;an:G	F,E;AI	al;ao:AV	X0,X0;AS	K,X0
n X0,r0+24(FP)
l

TEXT ·Fn33879(SB),$96-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,T;u	N,H;G	H,$65536;AQ	a0;P Hp0(SB);U	au;a0:B	32(D),H;C-32(T),N;A	N,80(D);A	M,N;A(N)(H*1),T;L	T,T;AI	a1
B	D,m+0(FP)
A	K,l0+8(FP)
L	F,F;AO	al;C	32(K),T;A(T)(H*1),I;C	28(K),O;z(H)(O*1),S;AG(S),S;A	S,V;AJ$5,S;L	V,V;AN	I,S;G	F,S;AQ	al
A	F,l1+12(FP)
A	M,l2+16(FP)
B	N,80a;A	T,76a;A	O,72a;C(F)(F*1),E;A	F,I;U	a3;a1:W$32,80(D)
l
a2:C-1(M),F;A	56a,S;W$-2,S;B	E,D
A	l0+8(FP),K
A	l2+16(FP),M
B	80a,N;A	76a,T
A	l1+12(FP),I
A	72a,O;A	S,E;a3:A	E,56a;A	F,64a;A(H)(T*1),S;z(H)(O*1),V;AG(V),V;A	V,Y;AJ$5,V;L	Y,Y;AN	S,V;G	F,V;AH	a5;C	40(K),S;A(H)(S*1),S;AK$1,Y;AH	a4;C	30(K),S;a4:W	E,S;A	S,S;s(H)(S*1),S;U	a6;a5:A$65535,S;a6:A	S,52a;C	8(K),E;A	E,68a;A(E)(H*1),K;A	S,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn33407(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ag;B	32(E),H;L	D,D;c	ae;A	52a,M;q$64512,M;G	M,$55296;R	ac;A	76a,M;A(M)(H*1),N;A	72a,T;z(H)(T*1),I;AG(I),I;A	I,O;AJ$5,I;A	68a,S;A(S)(H*1),K;L	O,O;AN	N,I;A	64a,N;G	N,I;AE	a7
A	l0+8(FP),S
A$65535,Y;U	aa;a7:
A	l0+8(FP),S
C	40(S),V;A(V)(H*1),V;AK$1,O;AH	a8;C	30(S),V;a8:C(V)(N*2),O;A	O,O;s(O)(H*1),O;A	O,Y;q$63488,O;G	O,$55296;R	aa;AK$10,Y;AE	a9;C	1(N),O;G	I,O;c	aa;C(V)(N*2),I;C	2(I),I;A	I,I;s(I)(H*1),H;A	H,I;q$64512,H;G	H,$56320;R	aa;AF$10,Y;C(Y)(I*1),H;C-56613888(H),H;U	ab;a9:L	N,N;AO	aa;C(V)(N*2),I;C-2(I),I;A	I,I;s(I)(H*1),H;A	H,I;q$64512,H;G	H,$55296;R	aa;AF$10,I;C(I)(Y*1),O;C-56613888(O),O;A	O,Y;aa:A	Y,H;ab:B	E,D;A	H,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn33407(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ag;B	32(E),H;L	D,D;c	ad;ac:A	64a,M;G	M,$1;R	a2;Z	D,D;U	af;ad:A	64a,D;U	af;ae:A	64a,D;af:
A	l1+12(FP),M
G	M,D;AI	ai;B	E,D
A	l0+8(FP),K
A	M,F;U	al;ag:
l
ah:B	F,E;A	N,M;ai:
A	l0+8(FP),N
C	4(N),T;A(H)(T*1),K;A	K,I;A(H)(I*1),I;W$16,I;d	I,H;J(H),H;B	64(E),I;k	I,H;AC	at;B	56(E),I;y$4,H;B(H)(I*1),O;B	8(H)(I*1),H;B	Ty0(SB),I;k	O,I;R	as;A	T,76a;A	D,60a;B(H),M;A	D,F;B	E,D;B	H,E;j$-24;P	M;j$24
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),E;U	ak;aj:B	F,D;B	H,E;ak:A	76a,H;A(E)(H*1),K
A	l2+16(FP),F
B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn33062(SB);B 16a,D
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),H;B	80a,M;A(M)(H*1),N;L	N,N;AI	am;A	76a,N;A(N)(H*1),K;A	K,T;A(T)(H*1),T;W$20,T;d	T,H;J(H),H;B	64(D),T;k	T,H;AC	ar;B	56(D),T;y$4,H;B(H)(T*1),I;B	8(H)(T*1),E;B	Ty3(SB),H;k	I,H;R	aq;B(E),F;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;R	ag;B	32(F),H;A	60a,M;G	D,M;c	aj
A	l1+12(FP),N
G	D,N;AW	M,D;Ah	ah
A	l0+8(FP),K
A	D,F
B	m+0(FP),D
al:C	4(K),M;A(H)(M*1),M;A	M,N;A(H)(N*1),N;W$16,N;d	N,H;J(H),H;B	64(D),N;k	N,H;AC	ap;B	56(D),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty0(SB),H;k	T,H;R	ao;B(E),H;A	M,K;j$-24;P	H;j$24
B	m+0(FP),H
G	40(H),$0;R	ag;B	32(H),D
A	l0+8(FP),F
C	16(F),E;v$1,(D)(E*1);W$12,F;A$0,(D)(F*1);U	an;am:B	D,H;an:B	H,D;U	a1;ao:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ap:P	Tbnd(SB);aq:B	I,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ar:P	Tbnd(SB);as:B	O,D;B	I,K;B	Ty1(SB),F;P	Tsig(SB);at:P	Tbnd(SB);au:U	au

TEXT ·Fn33891(SB),$136-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),N;A	80(D),H;C-224(H),T;A	T,80(D);C	3136(K),T;A(T)(N*1),T;G	T,$15;R	an
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,80a;C-4(H),T;A	T,116a;A$0,(N)(T*1);C-64(H),I;A	I,112a;AP$2,(N)(I*1);C-68(H),O;A$26254004,(N)(O*1);C-128(H),O;A	O,108a;AP$2,(N)(O*1);C-132(H),S;A$26254004,(N)(S*1);C	3116(K),S;A	S,104a;A	K,V;A(N)(V*1),V;C-200(H),Y;A	Y,100a;C(F)(F*1),E;W(N)(V*1),E;C-196(H),V;A	V,76a;C-192(H),O;A	O,96a;A	V,I;B	I,120a;C-200(H),T;A	T,T;A(S)(N*1),S;A	E,(N)(Y*1);AP$8,(N)(O*1);A$26254004,(N)(I*1);A(T)(N*1),T;u	F,M;L	T,T;R	a0;AP$2,(N)(O*1);U	a7;a0:G	M,$-1;Ah	a1;Aj	CL;Q	CL,F;AK$0,F;AH	a2;a1:AP$1,(N)(O*1);C-184(H),T;B$0,(N)(T*1);U	a7;a2:G	M,$-1;c	a3;A$8,F;U	a4;a3:A	S,60a;A	T,68a;A	T,K;B D,(g);A K,8a;P ·gcasmFwdFn35766(SB);J 16a,D
B	m+0(FP),F
B	32(F),N;A	96a,E;s(E)(N*1),H
A	l0+8(FP),K
A	68a,T;B	120a,I;A	E,O;A	60a,S;A	76a,V;A	100a,Y;A	D,M;A	H,F
B	m+0(FP),D
A	80a,H;a4:G	M,$1023;AI	a5;q$31,F;A	M,E;AF$5,M;AB	F,M;U	a6;a5:C-188(H),E;A	M,(N)(E*1);AB$-32,F;A	M,E;A	F,M;a6:C-180(H),F;A	T,(N)(F*1);AP	M,(N)(O*1);C-184(H),T;A	E,(N)(T*1);a7:A	S,T;A(N)(T*1),T;W$12,T;d	T,N;J(N),N;B	64(D),T;k	T,N;AC	as;B	56(D),T;y$4,N;B(N)(T*1),F;B	8(N)(T*1),E;B	Ty6(SB),N;k	F,N;R	ar;B(E),N;C-68(H),M;A	M,92a;W$-4,H;A	H,88a;A	S,K;A	V,F;j$-32;P	N;j$32
B	m+0(FP),D
G	40(D),$0;R	al;A	76a,K;B D,(g);A K,8a;P ·gcasmFwdFn35521(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	al;B	32(D),N;A	100a,T;A(T)(N*1),T;A	80a,M;C-208(M),I;A	T,(N)(I*1)
A	l0+8(FP),T
C	8(T),I;A(I)(N*1),I;C-204(M),O;A	O,100a;W$12,T;C-204(M),S;A	S,S;A	104a,V;A(V)(N*1),K;A	I,(N)(O*1);A(T)(N*1),T;A	96a,I;AP$8,(N)(I*1);B	120a,V;A$26254004,(N)(V*1);A(S)(N*1),S;L	S,S;R	a8;AP$2,(N)(I*1);U	af;a8:G	T,$-1;Ah	a9;Aj	R13B;Q	R13B,V;AK$0,V;AH	aa;a9:AP$1,(N)(I*1);C-184(M),T;B$0,(N)(T*1);U	af;aa:G	T,$-1;c	ab;A$8,H;U	ac;ab:A	K,56a;A	S,64a;A	S,K;B D,(g);A K,8a;P ·gcasmFwdFn35766(SB);J 16a,D
B	m+0(FP),F
B	32(F),N;A	96a,E;s(E)(N*1),H;A	56a,K;A	80a,M;A	E,I;A	100a,O;A	64a,S;A	D,T;B	F,D;ac:G	T,$1023;AI	ad;q$31,H;A	T,V;AF$5,T;AB	H,T;U	ae;ad:C-188(M),V;A	T,(N)(V*1);AB$-32,H;A	T,V;A	H,T;ae:C-180(M),Y;A	S,(N)(Y*1);AP	T,(N)(I*1);C-184(M),T;A	V,(N)(T*1);af:A	K,T;A(N)(T*1),T;W$12,T;d	T,N;J(N),N;B	64(D),T;k	T,N;AC	aq;B	56(D),T;y$4,N;B(N)(T*1),I;B	8(N)(T*1),E;B	Ty6(SB),N;k	I,N;R	ap;B(E),N;W$-132,M;A	M,84a;A	76a,F;A	88a,H;j$-32;P	N;j$32
B	m+0(FP),D
G	40(D),$0;R	al;A	76a,K;B D,(g);A K,8a;P ·gcasmFwdFn35521(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	al;B	32(D),E;A	100a,H;A(H)(E*1),H;A	80a,N;C-212(N),T;A	H,(E)(T*1);A	116a,H;A(H)(E*1),H;L	H,H;AO	ag;Z	F,F;U	ak;ag:A	112a,H;s(H)(E*1),T;AK$0,T;AH	ah;A	108a,F;s(F)(E*1),F;U	ak;ah:A	108a,I;s(I)(E*1),I;AK$0,I;AH	ai;Z	F,F;U	ak;ai:C-60(N),O;A(O)(E*1),O;C-124(N),S;A(S)(E*1),S;AG	T,T;A	T,V;AJ$5,T;AG	I,I;A	I,Y;AJ$5,I;L	V,V;AN	O,T;L	Y,Y;AN	S,I;G	I,T;c	aj;Z	F,F;U	ak;aj:C-116(N),I;A(I)(E*1),F;C-52(N),I;A(I)(E*1),K;s(H)(E*1),E;C(T)(T*1),M;C-126(N),H;W$-62,N;L$2,Y;AM	H,F;L$2,E;AM	N,K;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn37983(SB);J 24a,D;L	D,D;Aj	DL;Q	DL,F
B	m+0(FP),D
ak:A	F,72a;A	84a,K;B D,(g);A K,8a;P ·gcasmFwdFn35521(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	al;A	92a,K;B D,(g);A K,8a;P ·gcasmFwdFn35521(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;c	am;al:Z	D,D
A D,r0+24(FP)
l
am:A	72a,E;q$1,E;B	F,D;A	80a,H;U	ao;an:A$1,E;ao:A	H,80(D);A	E,D
A D,r0+24(FP)
l
ap:B	I,D;B	N,K;B	Ty1(SB),F;P	Tsig(SB);aq:P	Tbnd(SB);ar:B	F,D;B	N,K;B	Ty1(SB),F;P	Tsig(SB);as:P	Tbnd(SB);Ak	D,D

TEXT ·Fn33973(SB),$72-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),E;A	80(D),H;C-80(H),N;A	N,80(D);A	M,M;A(M)(E*1),N;L	N,N;AI	a4
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	H,40a;B	M,56a;W$4,F;A	F,52a;A(F)(E*1),F;C	80(K),H;A	H,48a;A	F,(E)(H*1);AF$2,F;A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn34278(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a3;B	32(F),E
A	l0+8(FP),K
C	76(K),H;A	D,(E)(H*1);L	D,D;c	a2;B	56a,M;A(M)(E*1),M;L	M,M;AI	a1;L	D,D;c	a0;A	48a,D;A(D)(E*1),M;L	M,M;AO	a5;A	52a,M
A	l1+12(FP),N
Z	T,T;Z	I,I;U	ag;a0:B	F,D;A	40a,H;U	a4;a1:B	F,D;A	40a,H;U	a4;a2:B	56a,D;A$7,(E)(D*1);B	F,D;A	40a,H;U	a4;a3:
l
a4:A	H,80(D)
l
a5:L	M,M;AO	a7;A	M,D;q$3,M;A(H)(E*1),H;G	D,$4;AE	a6;A	D,44a;A	H,N;Z	T,T;Z	I,I;U	ad;a6:Z	D,D;Z	N,N;U	a9;a7:Z	D,D;a8:W$72,K;A	D,(E)(K*1);B	F,D;A	40a,H;U	a4;a9:C(H)(D*4),D;U	ab;aa:AD	M;W$4,D;ab:A	D,H;A(H)(E*1),H;W$72,H;A(H)(E*1),H;G	N,H;AN	H,N;G	M,$1;R	aa;A	N,D;U	a8;ac:W$16,H;A	44a,D;ad:C	12(H),O;A	O,O;A(O)(E*1),O;W$72,O;A(O)(E*1),O;C	8(H),S;A	S,S;A(S)(E*1),S;W$72,S;A(S)(E*1),S;C	4(H),V;A	V,V;A(V)(E*1),V;W$72,V;A(V)(E*1),V;A	H,Y;A(Y)(E*1),Y;W$72,Y;A(Y)(E*1),Y;W$4,T;q$2147483644,D;G	I,Y;AN	Y,I;G	V,I;AW	V,I;G	S,I;AW	S,I;G	O,I;AW	O,I;G	D,T;R	ac;L	M,M;c	ae;A	N,H;A	T,D;A	I,N;U	a9;ae:A	I,D;U	a8;af:W$4,I;ag:L	T,T;AQ	ah;Z	O,O;U	aj;ah:A(M)(E*1),O;G	O,T;AI	ai;Z	O,O;U	aj;ai:C	12(N),O;A(O)(E*1),O;C(O)(T*4),O;A	O,O;A(O)(E*1),O;aj:A(H)(E*1),S;W	I,S;A	S,S;A	O,(E)(S*1);r	T;A(D)(E*1),O;G	O,T;AI	af;A	O,M;U	a5

TEXT ·Fn34465(SB),$128-36
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
J l5+28(FP),T
J l6+32(FP),I
B	32(D),E;A	80(D),O;C-80(O),S;A	S,80(D);C	12(K),S;A	S,92a;A$0,(E)(S*1);C	8(K),V;A	N,(E)(V*1);A	K,V;B	V,112a;B$0,(E)(V*1);A	N,Y;d	E,Y;f(Y),Y;C-48(Y),V;Q	R13B,V;G	V,$9;Ad	a3;C	1(N),V;d	E,V;f(V),V;C-58(V),S;Q	R12B,S;G	S,$246;AH	a0;A	92a,S;Z	N,N;U	a7;a0:C	2(N),S;d	E,S;f(S),S;C-58(S),H;Q	SIB,H;G	H,$246;AH	a1
A	l3+20(FP),H
A	92a,S;Z	N,N;U	a7;a1:C	3(N),H;Q(H)(E*1),H;L	H,H;c	a2
A	l3+20(FP),H
A	92a,S;Z	N,N;U	a7;a2:C(Y)(Y*1),H;C(H)(H*4),H;W	V,H;W	H,H;C(H)(H*4),H;C(H)(S*1),H;C-5327(H),H;A	92a,S;A	H,N
A	l3+20(FP),H
U	a7;a3:C-65(Y),V;G	V,$25;AC	a4;Z	N,N;U	a7;a4:C	1(N),V;d	E,V;f(V),V;C-65(V),S;G	S,$25;AC	a5;A	92a,S;Z	N,N;U	a7;a5:W$2,N;Q(N)(E*1),N;L	N,N;c	a6;A	92a,S;Z	N,N;U	a7;a6:IMUL3L	$26,Y,N;C(N)(V*1),N;C-754(N),N;A	92a,S;a7:C	24(K),V;A$0,(E)(V*1);C	20(K),V;A	T,(E)(V*1);C	16(K),T;A	N,(E)(T*1);A	I,N;A(N)(E*1),T;L	T,T;AI	ag
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	I,l6+32(FP)
A	O,64a;B	N,104a;C-4(O),H;A	H,88a;A$0,(E)(H*1);C-52(O),H;A$40,(E)(H*1);C-48(O),H;A	H,84a;AP$0,(E)(H*1);C-56(O),H;A	H,80a;C-47(O),N;A	N,(E)(H*1);C-56(O),K;A	K,76a;A	I,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn34273(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;B	32(E),N;A	64a,T;C-64(T),I;A	I,I
A	l2+16(FP),K
A	K,(N)(I*1);L	K,K;R	a8;C-60(T),O;A$0,(N)(O*1);U	a9;a8:A	D,60a;B	I,96a;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D
B	m+0(FP),F
B	32(F),N;A	64a,E;C-60(E),H;A	D,(N)(H*1);A	60a,D;B	F,E;A	64a,T;B	96a,I;a9:A(N)(I*1),F;W$-60,T;A(N)(T*1),M;A	D,K
A	l6+32(FP),H
B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn34270(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;A	D,K;Z	F,F
A	l6+32(FP),M
B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn34273(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),E;A	88a,H;A(H)(E*1),E;A	E,72a;A	76a,K
A	l1+12(FP),F
A	l6+32(FP),M
B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn34273(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;B	32(E),N;A	64a,T;C-72(T),I;A	I,I
A	l3+20(FP),K
A	K,(N)(I*1);L	K,K;R	aa;C-68(T),O;A$0,(N)(O*1);U	ab;aa:A	D,68a;B	I,96a;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D
B	m+0(FP),F
B	32(F),N;A	64a,E;C-68(E),H;A	D,(N)(H*1);A	68a,D;B	F,E;A	64a,T;B	96a,I;ab:A(N)(I*1),F;W$-68,T;A(N)(T*1),M;A	D,K
A	l6+32(FP),H
B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn34270(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	ae;A	76a,K
A	l6+32(FP),F
B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn34266(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ae;B	32(E),F;A	92a,H;A	D,(F)(H*1);B	104a,H;A(H)(F*1),H;L	H,H;AI	ac;B	112a,H;A	D,(F)(H*1)
A	l0+8(FP),H
W$4,H;A	72a,M;W	D,M;A	M,(F)(H*1);ac:A	84a,H;Q(H)(F*1),H;L	H,H;R	ad;B	E,D;A	64a,O;U	ag;ad:A	80a,H;A(H)(F*1),K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),F
G	40(F),$0;c	af;ae:
l
af:B	F,D;A	64a,O;ag:A	O,80(D)
l

TEXT ·Fn34933(SB),$0-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
Av	AL,(D);L	H,H;c	ad;B	32(D),E;A	H,H;A(E)(H*1),N;L	N,N;AI	ac;L	M,M;Ah	ab;L	F,F;R	a0;L	M,M;R	ab;a0:G	K,$55295;Ad	a1;A	K,N;AJ$4,K;q$268435454,K;B	·_consts+1728(SB),T;W	T,K;s(K)(E*1),K;q$31,N;C(N)(K*4),K;U	a6;a1:G	K,$65535;Ad	a4;G	K,$56320;AH	a2;A$640,D;U	a3;a2:Z	D,D;a3:A	K,N;AJ$4,K;q$268435454,K;C(D)(K*1),T;B	·_consts+1728(SB),I;W	I,T;s(T)(E*1),T;q$31,N;C(N)(T*4),K;U	a6;a4:G	K,$1114111;AC	a5;A$6052,K;U	a6;a5:A	K,N;AJ$10,K;q$4194302,K;B	·_consts+1720(SB),T;W	K,T;s(T)(E*1),T;A	N,I;AJ$4,N;q$126,N;C(N)(T*2),N;B	·_consts+1728(SB),T;W	T,N;s(N)(E*1),N;q$31,I;C(I)(N*4),K;a6:B	·_consts+1728(SB),N;C(N)(K*2),K;A	K,K;s(K)(E*1),K;B	·_consts+1736(SB),N;C(N)(K*4),K;A	K,K;A(E)(K*1),K;A	K,N;q$4095,K;q$1023,N;G	K,$1023;AC	a9;G	K,$3072;AE	a7;B	·_consts+1744(SB),K;C(K)(N*2),K;A	K,K;s(K)(E*1),K;C(K)(K*1),K;C	26080496(K),K;U	a8;a7:C(N)(N*1),K;C	26080496(K),K;a8:A$1,D;U	ag;a9:L	M,M;c	aa;A	F,F;A	N,(E)(F*1);A$1,D
A D,r0+24(FP)
l
aa:A$15,(E)(H*1);A$1,D
A D,r0+24(FP)
l
ab:A$1,(E)(H*1);Z	D,D
A D,r0+24(FP)
l
ac:Z	D,D;U	ae;ad:Z	D,D
A D,r0+24(FP)
l
ae:
A D,r0+24(FP)
l
af:W$2,K;W$4,F;r	D;ag:A	K,N;d	E,N;C-1(D),T;AG(N),N;G	M,T;AO	ah;A	F,T;A	N,I;q$32767,N;A	N,(E)(T*1);L	I,I;AQ	af;U	ae;ah:L	N,N;AQ	af;A$15,(E)(H*1);U	ae

TEXT ·Fn35301(SB),$120-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),E;A	80(D),H;C-64(H),N;A	N,80(D);A	M,N;A(N)(E*1),T;L	T,T;AO	a0;C	52(K),F;A$0,(E)(F*1);C	4(K),F;A$40,(E)(F*1);C	8(K),F;AP$0,(E)(F*1);A	K,F;W$9,K;A	K,(E)(F*1);U	a3;a0:
B	D,m+0(FP)
A	H,68a;C-4(H),T;A$0,(E)(T*1);C-52(H),I;A$40,(E)(I*1);C-48(H),O;AP$0,(E)(O*1);C-56(H),S;C-47(H),V;A	V,(E)(S*1);C	4(F),Y;A(Y)(E*1),Y;L	Y,Y;c	a1
A	K,l0+8(FP)
A	M,l2+16(FP)
B	N,96a;A	T,92a;A	I,88a;A	O,84a;A	S,80a;A	V,76a;A	F,F;A(F)(E*1),F;U	a6;a1:C	52(K),F;A$0,(E)(F*1);C	4(K),F;A$40,(E)(F*1);A$1,(E)(N*1);C	8(K),F;AP$0,(E)(F*1);A	K,F;C	9(K),M;A	M,(E)(F*1);a2:Q(E)(O*1),F;L	F,F;c	a3;A(E)(S*1),K;B D,(g);A K,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),F
G	40(F),$0;R	a4;B	F,D;A	68a,H;a3:A	H,80(D)
l
a4:
l
a5:C-1(H),Y;A	64a,F;r	F
A	l0+8(FP),K
A	68a,H
A	l2+16(FP),M
B	96a,N;A	92a,T;A	88a,I;A	84a,O;A	80a,S;A	76a,V;a6:A	F,V;d	E,V;f(V),V;A	V,72a;q$223,V;W$-65,V;Q	R13B,V;A	72a,I;C-48(I),S;Q	R12B,S;G	V,$26;SETCC	R13B;Q	R13B,V;G	S,$10;SETCC	R12B;Q	R12B,S;L	V,S;R	aa;A	F,64a;A	Y,60a;C-65(I),E;Q	DL,E;C-56(H),K;A	K,72a;A	I,F;AB$32,I;G	E,$26;BA	I,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn34273(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	a4;B	32(D),E;A	60a,H;G	H,$1;R	a5;A	92a,H;A(H)(E*1),N;L	N,N;c	a9;A	72a,N;A	N,N;A(N)(E*1),T
A	l0+8(FP),K
A	K,I;A	T,(E)(I*1);A	88a,O;A(O)(E*1),M;C	4(K),S;A	M,(E)(S*1);A	84a,S;Q(E)(S*1),V;C	8(K),Y;v	R13B,(E)(Y*1);A	76a,F;G	T,F;R	a7;C	9(K),N;A	N,(E)(I*1);L	M,M;c	a8;B	E,104a;A	N,K;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB)
B	m+0(FP),D
B	104a,E
A	l0+8(FP),K
A	92a,H;A	84a,S;U	a8;a7:v$0,(E)(S*1);A$40,(E)(O*1);A	F,(E)(N*1);a8:A(H)(E*1),F;C	52(K),M;A	F,(E)(M*1);A$0,(E)(H*1);A	68a,H;A	S,O;A	80a,S;U	a2;a9:
A	l0+8(FP),K
A	68a,H;B	96a,N;A	84a,O;A	80a,S;U	a1;aa:C	52(K),F;A$0,(E)(F*1);C	4(K),F;A$40,(E)(F*1);A$1,(E)(N*1);C	8(K),F;AP$0,(E)(F*1);A	K,F;C	9(K),M;A	M,(E)(F*1);A	80a,S;U	a2

TEXT ·Fn35358(SB),$88-24
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
B	32(D),E;C	20(K),N;A(N)(E*1),T;u	T,M;A	M,I;Al$31,M;AB	M,I;u	T,H;G	I,H;AQ	a0
A	K,l0+8(FP)
A	F,l1+12(FP)
B	E,72a;A	N,68a;A	H,24a;A	K,M;A(E)(M*1),M;A	M,32a;C	1(I),T;C(F)(I*4),I;C	8(I),I;U	a2;a0:
l
a1:C	4(F),I;A	S,F;B	V,E
A	l0+8(FP),K
A	68a,N;A	40a,T;a2:C(F)(T*4),O;A	O,20a;A	O,S;C	1(T),V;A	V,40a;A(N)(E*1),Y;A(E)(S*1),S;A	I,D;U	a4;a3:W$4,I;A	O,S;A	N,V;A	68a,N;A	20a,O;a4:A	I,N;C(S)(S*8),O;C(S)(O*4),O;W(E)(N*1),O;C	1(V),N;C(T)(Y*1),S;G	N,S;Ah	a3;A	Y,36a;A	T,64a;A	D,60a;C	12(K),N;d	E,N;J(N),N;C	8(K),I;A(I)(E*1),I;A	I,4a;A	F,S;B	N,F;A	O,V;AF	F,O;A	O,12a;A	I,N;AD	I;R	a5;A	V,56a;A	I,8a;P Hp219(SB);A	60a,D;B	72a,E
A	l0+8(FP),K
A	24a,H;A	32a,M;A	4a,N;A	64a,T;A	8a,I;A	12a,O
A	l1+12(FP),S
A	56a,V;A	36a,Y;a5:L	I,I;c	an;A	D,F;A	V,D;B	E,V;Z	E,E;DIVL	I;C(M)(E*4),I;C	4(I),I;A	I,I;A(V)(I*1),I;C	1(E),D;L	I,I;c	ai;A	E,52a;W$16,K;A(K)(V*1),K;A	K,44a;U	a7;a6:A	44a,K;A	E,D;A	52a,E;a7:Az	K;q	I,K;G	O,K;R	a9;L	Y,Y;AO	a8;A	44a,K;q	K,I;C(S)(I*4),I;C-4(I),I;r	Y;A	D,48a;A	20a,D;A	D,28a;A	48a,D;U	al;a8:c	ae;a9:C(E)(D*1),D;C	1(D),D;L	N,N;R	aa;A	D,16a;P Hp219(SB);A	16a,D;A	60a,F;A	52a,E;A	24a,H;A	32a,M;A	4a,N;A	64a,T;A	12a,O
A	l1+12(FP),S
B	72a,V;A	36a,Y;aa:G	N,$-1;R	ab;A	E,K;Z	E,E;U	ad;ab:L	N,N;c	aj;A	E,K;G	N,$-1;R	ac;At	D;Z	E,E;U	ad;ac:CDQ;IDIVL	N;ad:C(M)(E*4),I;A	I,I;A(V)(I*1),I;L	I,I;R	a6;U	ah;ae:L	D,D;AQ	af;Az	D;C(M)(D*4),E;A	E,E;A	40a,K;J	K,N;J	O,I;An	I,N;A	N,(V)(E*1);U	ag;af:A	40a,K;ag:G	T,H;Ah	a1;U	a0;ah:
A	l0+8(FP),K
A	E,D;ai:Az	D;U	ae;aj:P	Tdiv(SB);ak:W$4,I;C	4(S),F
A	l1+12(FP),S
A	F,28a;A	K,Y;A	60a,F;A	44a,K;al:A	I,K;A(V)(K*1),K;A	28a,S;A	S,F;A(V)(F*1),F;G	F,K;R	am;C-1(Y),K;G	K,$1;AI	ak;A	60a,F
A	l1+12(FP),S
U	ae;am:A	60a,F
A	l1+12(FP),S
A	36a,Y;U	a9;an:P	Tdiv(SB);Ak	D,D

TEXT ·Fn35359(SB),$80-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
B	32(D),E;C	20(K),T;A(T)(E*1),I;u	I,H;r	H;G	M,H;AI	a0;A	H,M;a0:u	I,N;G	M,N;AI	a1
A	K,l0+8(FP)
A	F,l1+12(FP)
B	E,64a;A	T,60a;A	N,12a;A	K,H;A(E)(H*1),H;A	H,20a;C(F)(M*2),I;C	2(I),I;U	a3;a1:
l
a2:C	2(F),I;A	O,F;B	S,E;A	60a,T;a3:C(F)(M*2),O;A	O,8a;A	O,S;C	1(M),V;A	V,28a;A(T)(E*1),Y;s(S)(E*1),S;A	I,D;U	a5;a4:W$2,I;A	T,S;A	O,V;A	60a,T;A	8a,O;a5:A	I,T;s(T)(E*1),T;C(S)(S*8),O;C(S)(O*4),O;W	O,T;C	1(V),O;C(Y)(M*1),S;G	O,S;Ah	a4;A	Y,24a;A	D,56a;C	12(K),M;d	E,M;J(M),M;C	8(K),I;A(I)(E*1),I;A	I,36a;A	F,O;B	M,F;A	T,S;AF	F,T;A	T,40a;A	I,M;AD	I;R	a6;A	S,52a;A	I,0a;P Hp219(SB);A	56a,D;B	64a,E
A	l0+8(FP),K
A	20a,H;A	36a,M;A	12a,N;A	40a,T;A	0a,I
A	l1+12(FP),O
A	52a,S;A	24a,Y;a6:L	I,I;c	ao;A	D,F;A	S,D;B	E,S;Z	E,E;DIVL	I;C(H)(E*4),I;C	4(I),I;A	I,I;A(S)(I*1),I;C	1(E),V;L	I,I;c	aj;A	E,48a;C	16(K),D;A(D)(S*1),D;A	D,32a;U	a8;a7:A	32a,D;A	V,I;A	E,V;A	48a,E;a8:Az	D;q	I,D;G	T,D;R	aa;L	Y,Y;AO	a9;A	32a,K;q	K,I;C(O)(I*2),I;C-2(I),I;C	1(Y),D;A	D,44a;A	8a,D;A	D,16a;A	44a,D;U	am;a9:c	af;aa:C(E)(V*1),D;C	1(D),D;L	M,M;R	ab;A	D,4a;P Hp219(SB);A	4a,D;A	56a,F;A	48a,E
A	l0+8(FP),K
A	20a,H;A	36a,M;A	12a,N;A	40a,T
A	l1+12(FP),O
B	64a,S;A	24a,Y;ab:G	M,$-1;R	ac;A	E,I;Z	E,E;U	ae;ac:L	M,M;c	ak;A	E,I;G	M,$-1;R	ad;At	D;Z	E,E;U	ae;ad:CDQ;IDIVL	M;ae:C(H)(E*4),V;A	V,V;A(S)(V*1),V;L	V,V;R	a7;U	ai;af:L	V,V;AQ	ag;Az	V;C(H)(V*4),E;A	E,E;A	28a,M;J	M,I;J	T,T;An	T,I;A	I,(S)(E*1);U	ah;ag:A	28a,M;ah:C	1(N),E;G	E,M;R	a2;U	a1;ai:A	E,V;aj:Az	V;U	af;ak:P	Tdiv(SB);al:W$2,I;C	2(K),D;A	32a,K;A	24a,Y;A	D,16a;A	O,D
A	l1+12(FP),O
am:A	I,Y;s(Y)(S*1),Y;A	16a,K;A	K,O;s(O)(S*1),O;G	O,Y;R	an;C-1(D),O;G	O,$1;AI	al
A	l0+8(FP),K
A	l1+12(FP),O
U	af;an:
A	l0+8(FP),K
A	l1+12(FP),O
A	24a,Y;U	aa;ao:P	Tdiv(SB);Ak	D,D

TEXT ·Fn3541(SB),$136-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,104a;C-16(M),I;A	I,80(D);C-4(M),O;A$0,(E)(O*1);A	I,S;B$0,(E)(S*1);C	28(K),V;A(V)(E*1),V;A	V,Y;q$-2,V;G	V,$2;R	a1;B	·_consts+264(SB),V;C	56(K),H;Q(H)(E*1),H;C	48(K),N;A(V)(E*1),V;G	H,$8;R	a4;A	N,H;A(H)(E*1),H;L	V,V;c	a6;C	16(H),T;A(T)(E*1),T;G	T,V;c	a6;A	I,100a;C	16(V),I;Q(I)(E*1),I;AK$0,I;AH	ah;C	312(T),I;A(I)(E*1),I;L	I,I;c	a0;W$328,T;A(T)(E*1),T;AD	I;U	ak;a0:Z	T,T;U	ai;a1:A$2,K;A$3,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	a2;A$1,K;Z	F,F;A	F,M;A	F,H;A	F,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;c	a3;a2:
l
a3:A	104a,D;A	D,80(E)
l
a4:L	V,V;c	a5;C	4(V),T;A(T)(E*1),M;W$20,M;A$3,K;A$1,F;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	a2;U	a3;a5:A$9,K;A$1,F;Z	M,M;A$18,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	a2;U	a3;a6:
A	F,l1+12(FP)
A	O,116a;B	S,120a;A	H,92a;C	72(K),V;Q(V)(E*1),V;C	64(K),N;G	V,$6;R	a7;A	N,I;A(E)(I*1),I;A	I,(E)(O*1);U	a9;a7:G	V,$4;R	a8;A$0,(E)(O*1);A	N,I;B(I)(E*1),I;B	I,(E)(S*1);U	a9;a8:
A	K,l0+8(FP)
A	Y,112a;A	N,96a;C-4(M),F;A	N,K;A	I,M;A$2,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn11533(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a2;L	D,D;c	af;B	32(E),I;B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
A	92a,H;A	104a,M;A	116a,O;B	120a,S;A	112a,Y;B	I,E;a9:G	Y,$2;R	aa;A$1,K;U	ad;aa:C	88(K),I;Q(E)(I*1),I;G	I,$3;R	ab;A$1,K;U	ad;ab:G	I,$2;R	ac;Z	K,K;U	ad;ac:W$80,K;A	K,108a;A$3,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11523(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a2;G	D,$2;c	ae;B	32(E),I;L	D,D;SETNE	R11B;Q	R11B,O;B	E,D
A	l1+12(FP),F
A	92a,H;B	120a,S;B	I,E;A	O,K;A	116a,O;ad:A(E)(O*1),I;B(E)(S*1),M;A	K,N;A$2,T;A	H,K;A	F,H;A	I,F;B D,(g);A K,8a;A F,12a;B M,16a;A H,24a;A N,28a;A T,32a;P ·gcasmFwdFn3540(SB);J 40a,D
B	m+0(FP),E
G	40(E),$0;R	a2;U	a3;ae:B	E,D;A$9,K;A$3,F;Z	M,M;A$2,H;A	108a,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	a2;U	a3;af:B	E,D;A$9,K;A$2,F;Z	M,M;A$28,H;A	96a,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	a2;U	a3;ag:A	I,T;ah:C	8(T),I;A(I)(E*1),I;G	I,V;Aj	R9B;Q	R9B,T;c	ai;L	I,I;R	ag;ai:L	T,T;c	a4;A	100a,I;U	a6;aj:W$4,T;AD	I;A	104a,M;ak:A	T,M;A(E)(M*1),M;G	M,V;Aj	DIB;Q	DIB,M;c	al;L	I,I;R	aj;A	M,T;A	104a,M;U	ai;al:A	M,T;A	104a,M;U	ai

TEXT ·Fn35800(SB),$96-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),H;A	M,N;A(N)(H*1),T;L	T,T;AI	a9
B	D,m+0(FP)
A	F,l1+12(FP)
B	N,72a;L	K,K;c	a4;A	K,T;A(T)(H*1),T;G	T,$878368812;R	a3
A	K,l0+8(FP)
C	4(K),T;A	T,68a;A(T)(H*1),I;AK$2,I;AH	a0;C	52(K),O;A(O)(H*1),O;W$48,O;A(O)(H*1),O;L	O,O;c	a0;B	64(D),H;J	O,M;k	H,M;AC	ac;B	56(D),H;y$4,M;B(H)(M*1),I;B	8(H)(M*1),E;B	Ty5(SB),H;k	I,H;R	ab;B(E),F;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),H;A	68a,E;A(E)(H*1),I
A	l1+12(FP),F
A	l0+8(FP),K
B	72a,N;A	E,T;a0:A	I,E;q$-5,I;A	I,(H)(T*1);C	24(K),I;A(H)(I*1),O;G	O,F;AQ	a8;A	I,64a;AK$1,E;AH	a1;C	56(K),F;A(H)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),F;A	64a,E;A$0,(F)(E*1)
A	l1+12(FP),F
a1:A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn34278(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a5;B	32(F),E
A	l0+8(FP),H
C	56(H),N;A	D,(E)(N*1);L	D,D;c	a2;A	64a,N
A	l1+12(FP),T
A	T,(E)(N*1);A	68a,N;AB$2,(E)(N*1);B	F,D;B	72a,N;B	E,H
A	l0+8(FP),K
U	a8;a2:B	72a,F;A$7,(E)(F*1);A	H,D
A D,r0+24(FP)
l
a3:A$1,(H)(N*1);A	K,D
A D,r0+24(FP)
l
a4:L	F,F;A$0,K;AW	F,K;W$112,K;A	K,52a;B D,(g);A K,8a;P ·gcasmFwdFn34278(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;c	a6;a5:Z	D,D
A D,r0+24(FP)
l
a6:B	32(F),E;L	D,D;c	aa;A	D,56a;B	E,80a;A	D,K;A$112,M;B	F,D;A$26274944,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	56a,E;C	4(E),H;B	80a,N;A$1,(N)(H*1);A	52a,H;L	H,H;AI	a7
B	m+0(FP),D
B	72a,N;B	80a,H;A	E,K;U	a8;a7:C	24(E),T
A	l1+12(FP),I
A	I,(N)(T*1);C	56(E),T;C	112(E),I;A	I,(N)(T*1)
B	m+0(FP),D
B	72a,N;B	80a,H;A	E,K;a8:A(H)(N*1),E;L	E,E;AI	a9;C	16(K),E;B$0,(H)(E*1);C	28(K),E;B$0,(H)(E*1);C	8(K),E;A$0,(H)(E*1);C	36(K),E;B$0,(H)(E*1);C	44(K),E;B$0,(H)(E*1);C	60(K),E;B$0,(H)(E*1);C	68(K),E;B$0,(H)(E*1);C	76(K),E;B$0,(H)(E*1);C	84(K),E;B$0,(H)(E*1);C	92(K),E;B$0,(H)(E*1);C	100(K),E;B$0,(H)(E*1);C	108(K),E;A$0,(H)(E*1);C	4(K),E;AB$4,(H)(E*1);C	56(K),E;A(H)(E*1),E;L	E,E;c	a9;C	24(K),N;A(H)(N*1),M;L	M,M;AO	a9;A	K,60a;A	E,K;Z	F,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmH155(SB);A	60a,K;a9:A	K,D
A D,r0+24(FP)
l
aa:B	72a,F;A$7,(E)(F*1);Z	D,D
A D,r0+24(FP)
l
ab:B	I,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ac:P	Tbnd(SB);Ak	D,D

TEXT ·Fn36004(SB),$184-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),F;A	F,60a;W$-16,F;A	F,80(D);B D,(g);A K,8a;P ·gcasmFwdFn36095(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a1;L	D,D;c	a0;A	D,52a;B	32(F),E;A	D,H;B	H,168a;Q(E)(H*1),M;L	M,M;c	a3
A	l1+12(FP),N
A	N,T;Q(E)(T*1),T;A	T,164a;A	D,K;U	h1;a0:Z	D,D;U	a2;a1:Z	D,D
A D,r0+16(FP)
l
a2:A	60a,E;A	E,80(F)
A D,r0+16(FP)
l
a3:Z	K,K;a4:L	K,K;c	a5
A	l1+12(FP),M
A$8,N;U	fn;a5:A$8,E;a6:B	F,D;A	E,K;Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36085(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a1;L	D,D;c	a9;A	D,120a;B	32(E),H;A	60a,M;C-4(M),N;A	N,116a;G	M,$4;c	a8;B	168a,T;Q(H)(T*1),T;L	T,T;c	a7
A	l1+12(FP),I
A	I,O;Q(H)(O*1),O;A	O,164a;A	52a,K;A	K,F;U	ej;a7:A	52a,F;U	d5;a8:Z	F,F;U	aa;a9:B	E,D;A	52a,K;Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36083(SB)
B	m+0(FP),E
G	40(E),$0;R	a1;B	E,F;Z	D,D;U	a2;aa:L	F,F;c	ab;C-4(D),H;Z	K,K;U	ae;ab:Z	F,F;ac:C(D)(F*4),M;A	M,M;A$0,(H)(M*1);B	E,D;A	52a,K;Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36083(SB)
B	m+0(FP),E
G	40(E),$0;R	a1;B	E,F;A	120a,D;U	a2;ad:B	F,E;A	D,F;A	T,K;ae:A	H,80a;A	K,132a;B	E,D;A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn36095(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a1;A	80a,E;C	4(E),H;B	32(F),M;A	H,N;A	D,(M)(N*1);L	D,D;c	b1;A	60a,E;G	E,$4;R	af;A	116a,N
A	l1+12(FP),S
Z	D,D;U	b0;af:A	H,160a;A	116a,N;A	N,T;A(M)(T*1),I;A	I,O;Q(O)(M*1),O;L	O,O;c	ag
A	l1+12(FP),S
A	S,V;Q(M)(V*1),V;A	V,164a;A	I,D;U	c1;ag:A	I,D;ah:u	D,I;ai:W	D,I;A	I,O;Q(O)(M*1),O;L	O,O;R	aj;A$0,(M)(T*1)
A	l1+12(FP),S
Z	D,D;U	b0;aj:
A	l1+12(FP),S
A	S,V;Q(M)(V*1),V;A	V,164a;A	I,D;U	al;ak:A	Y,I;al:L	V,V;c	am;A	O,140a;C	1(I),Y;A	Y,56a;A	O,K;q$127,O;U	b7;am:f	R11B,O;C	1(I),Y;L	O,O;AQ	ar;A	Y,O;d	M,O;f(O),O;G	O,$-65;AI	at;C	2(I),O;d	M,O;f(O),O;G	O,$-65;AO	an;C	2(I),Y;U	at;an:C	3(I),O;d	M,O;f(O),O;G	O,$-65;AO	ao;C	3(I),Y;U	at;ao:C	4(I),O;d	M,O;f(O),O;G	O,$-65;AO	ap;C	4(I),Y;U	at;ap:C	5(I),O;d	M,O;f(O),O;G	O,$-64;AQ	aq;W$6,I;U	as;aq:W$5,I;U	as;ar:A	Y,I;as:A	I,Y;Q(Y)(M*1),O;A	I,Y;at:Q	R11B,I;L	I,I;R	ak;u	D,Y;au:C(Y)(D*1),I;A	I,O;z(O)(M*1),V;f(V),V;L	V,V;R	av;A	I,(M)(T*1);U	b0;av:C(Y)(D*1),I;C	1(I),I;AQ	az;A	I,V;d	M,V;f(V),V;G	V,$-65;AI	az;C(Y)(D*1),I;C	2(I),I;A	I,I;d	M,I;f(I),I;G	I,$-65;AO	aw;C(Y)(D*1),I;C	2(I),I;U	az;aw:C(Y)(D*1),I;C	3(I),I;A	I,I;d	M,I;f(I),I;G	I,$-65;AO	ax;C(Y)(D*1),I;C	3(I),I;U	az;ax:C(Y)(D*1),I;C	4(I),I;A	I,I;d	M,I;f(I),I;G	I,$-65;AO	ay;C(Y)(D*1),I;C	4(I),I;U	az;ay:C(Y)(D*1),V;C	5(V),V;A	V,V;d	M,V;f(V),V;C(Y)(D*1),I;C	5(I),I;C(Y)(D*1),Y;C	6(Y),Y;G	V,$-64;AN	Y,I;az:v$0,(M)(O*1);A	I,(M)(T*1);b0:A	132a,T;r	T;L	D,D;R	ad;U	b5;b1:A	132a,H;L	H,H;c	b2;C	1(H),N;U	b4;b2:B	F,D;A	120a,K;Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36083(SB)
B	m+0(FP),D
G	40(D),$0;R	a1;A	52a,K;Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36083(SB)
B	m+0(FP),E
G	40(E),$0;R	a1;B	E,F;Z	D,D;U	a2;b3:B	32(D),M;A	76a,H;W$-4,H;B	D,F;A	E,N;A	H,E;b4:A	E,76a;A	N,68a;A	E,E;A(M)(E*1),K;B	F,D;Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36083(SB)
B	m+0(FP),D
G	40(D),$0;R	a1;A	68a,E;AD	E;G	E,$1;AI	b3;B	D,F;U	b2;b5:A	120a,D;B	F,E;A	T,F;B	M,H;U	ac;b6:A	E,S;A	O,V;A	60a,E;A	N,O;A	116a,N;b7:f	BL,N;L	N,N;Ah	b8;A	O,N;U	bd;b8:B	·_consts+1752(SB),N;W	O,N;C-126(O),E;Q	DL,E;d	M,N;G	E,$226;AE	ba;A	Y,E;Q(M)(E*1),E;q$31,K;B	·_consts+1768(SB),F;W	K,F;Q(F)(M*1),F;L	E,F;c	b9
B	m+0(FP),F
A	140a,K;U	bb;b9:
B	m+0(FP),F
A	60a,E;A	140a,K;A	O,N;A$-2147483648,O;U	bd;ba:G	E,$196;AE	bc;bb:f(N),E;B	·_consts+1760(SB),N;W	E,N;Q(N)(M*1),N;AD	E;q	K,N;U	by;bc:A	60a,E;A	O,N;A$-2147483648,O;bd:A	V,92a;f	R13B,E;q$127,V;L	E,E;AQ	bi;B	·_consts+1752(SB),E;W	V,E;W$-126,V;Q	R13B,V;d	M,E;G	V,$226;AE	bf;C	1(S),V;Q(M)(V*1),V;A	92a,H;q$31,H;B	·_consts+1768(SB),F;W	F,H;Q(H)(M*1),H;L	V,H;c	be
B	m+0(FP),F
A	160a,H;U	bg;be:
B	m+0(FP),F
A	160a,H;A$-2147483648,E;U	bn;bf:G	V,$196;AE	bh;bg:f(E),E;B	·_consts+1760(SB),V;W	E,V;Q(V)(M*1),V;C	1(S),F;A	92a,H;q	H,V;AD	E;U	bv;bh:A$-2147483648,E;U	bn;bi:G	O,V;c	bl;C	1(S),E;bj:A	E,O;Q(O)(M*1),O;bk:Q	R11B,S;L	S,S;R	b6;U	bm;bl:u	D,I;A	60a,E;A	116a,N
A	l1+12(FP),S
A	I,Y;U	au;bm:A	60a,E;A	116a,N;A	K,O
A	l1+12(FP),S
A	164a,V;U	am;bn:G	E,O;c	bt;C	1(S),E;d	M,E;f(E),E;G	E,$-65;AO	bo;r	S;A	E,O;A	S,E;U	bk;bo:C	2(S),E;d	M,E;f(E),E;G	E,$-65;AO	bp;W$2,S;A	E,O;A	S,E;U	bk;bp:C	3(S),E;d	M,E;f(E),E;G	E,$-65;AO	bq;W$3,S;A	E,O;A	S,E;U	bk;bq:C	4(S),E;d	M,E;f(E),E;G	E,$-65;AO	br;W$4,S;A	E,O;A	S,E;U	bk;br:C	5(S),E;d	M,E;f(E),E;G	E,$-64;AQ	bs;C	6(S),E;U	bj;bs:C	5(S),E;U	bj;bt:u	D,I;A	60a,E;A	116a,N
A	l1+12(FP),S
A	I,Y;U	au;bu:AD	E;r	F;bv:A	F,H;Q(H)(M*1),H;A	H,156a;q$192,H;G	H,$128;R	bw;A	156a,H;q$63,H;AF$6,V;AB	H,V;G	E,$1;R	bu
B	m+0(FP),F
A	160a,H;A	V,E;U	bn;bw:
B	m+0(FP),F
A	160a,H;A$-2147483648,E;U	bn;bx:AD	E;r	Y
B	m+0(FP),F
A	160a,H;by:A	Y,F;Q(F)(M*1),F;A	F,156a;q$192,F;G	F,$128;R	bz;A	156a,H;q$63,H;AF$6,N;AB	H,N;G	E,$1;R	bx
B	m+0(FP),F
A	60a,E;A	160a,H;A	56a,Y;A	N,E;A	O,N;A	E,O;A	60a,E;U	bd;bz:
B	m+0(FP),F
A	60a,E;A	O,N;A	56a,Y;A$-2147483648,O;U	bd;c0:A	116a,N
A	l1+12(FP),S
A	164a,V;A	Y,I;A	E,O;A	60a,E;c1:L	V,V;c	cp;A	O,144a;C	1(I),Y;A	Y,100a;A	O,K;q$127,O;A	O,72a;U	c3;c2:A	72a,O;A	E,S;A	N,V;A	60a,E;A	116a,N;c3:f	BL,N;L	N,N;AQ	c8;B	·_consts+1752(SB),E;W	O,E;C-126(O),F;Q	CL,F;d	M,E;G	F,$226;AE	c5;A	Y,F;Q(M)(F*1),F;q$31,K;B	·_consts+1768(SB),H;W	K,H;Q(H)(M*1),H;L	F,H;c	c4;A	144a,K;A	160a,H;U	c6;c4:
B	m+0(FP),F
A	60a,E;A	144a,K;A	160a,H;A$-2147483648,O;U	c8;c5:G	F,$196;AE	c7;c6:f(E),E;B	·_consts+1760(SB),F;W	E,F;Q(F)(M*1),F;AD	E;q	K,F;U	d3;c7:
B	m+0(FP),F
A	60a,E;A$-2147483648,O;c8:A	V,96a;f	R13B,E;q$127,V;L	E,E;AQ	cd;B	·_consts+1752(SB),E;W	V,E;W$-126,V;Q	R13B,V;d	M,E;G	V,$226;AE	ca;C	1(S),V;Q(M)(V*1),V;A	96a,H;q$31,H;B	·_consts+1768(SB),F;W	F,H;Q(H)(M*1),H;L	V,H;c	c9
B	m+0(FP),F
A	160a,H;U	cb;c9:
B	m+0(FP),F
A	160a,H;A$-2147483648,E;U	cs;ca:G	V,$196;AE	cc;cb:f(E),E;B	·_consts+1760(SB),V;W	E,V;Q(V)(M*1),V;C	1(S),F;A	96a,H;q	H,V;AD	E;U	d0;cc:A$-2147483648,E;U	cs;cd:G	O,V;c	cg;C	1(S),E;ce:A	E,N;Q(N)(M*1),N;cf:Q	R8B,O;L	O,O;R	c2;U	cr;cg:L	N,N;ch:Ah	ci;A	Y,E;U	cn;ci:A	Y,E;d	M,E;f(E),E;G	E,$-65;AI	co;C	2(I),E;d	M,E;f(E),E;G	E,$-65;AO	cj;C	2(I),Y;U	co;cj:C	3(I),E;d	M,E;f(E),E;G	E,$-65;AO	ck;C	3(I),Y;U	co;ck:C	4(I),E;d	M,E;f(E),E;G	E,$-65;AO	cl;C	4(I),Y;U	co;cl:C	5(I),E;d	M,E;f(E),E;G	E,$-64;AQ	cm;C	6(I),E;U	cn;cm:C	5(I),E;cn:A	E,N;Q(N)(M*1),N;A	E,Y;A	N,E;co:Q	DL,N;L	N,N;R	c0;U	cq;cp:Z	I,I;U	ai;cq:A	60a,E;A	116a,N;A	Y,I;U	ah;cr:u	D,I;A	60a,E;A	116a,N;U	ai;cs:G	E,O;c	cy;C	1(S),E;d	M,E;f(E),E;G	E,$-65;AI	cx;C	2(S),E;d	M,E;f(E),E;G	E,$-65;AO	ct;C	2(S),O;A	E,N;A	O,E;U	cf;ct:C	3(S),E;d	M,E;f(E),E;G	E,$-65;AO	cu;C	3(S),O;A	E,N;A	O,E;U	cf;cu:C	4(S),E;d	M,E;f(E),E;G	E,$-65;AO	cv;C	4(S),O;A	E,N;A	O,E;U	cf;cv:C	5(S),E;d	M,E;f(E),E;G	E,$-64;AQ	cw;C	6(S),E;U	ce;cw:C	5(S),E;U	ce;cx:C	1(S),O;A	E,N;A	O,E;U	cf;cy:L	N,N;U	ch;cz:AD	E;r	F;d0:A	F,H;Q(H)(M*1),H;A	H,156a;q$192,H;G	H,$128;R	d1;A	156a,H;q$63,H;AF$6,V;AB	H,V;G	E,$1;R	cz
B	m+0(FP),F
A	160a,H;A	V,E;U	cs;d1:
B	m+0(FP),F
A	160a,H;A$-2147483648,E;U	cs;d2:AD	E;r	Y;A	160a,H;d3:A	Y,H;Q(H)(M*1),H;A	H,156a;q$192,H;G	H,$128;R	d4;A	156a,H;q$63,H;AF$6,F;AB	H,F;G	E,$1;R	d2;A	60a,E;A	160a,H;A	100a,Y;A	F,O
B	m+0(FP),F
U	c8;d4:
B	m+0(FP),F
A	60a,E;A	160a,H;A	100a,Y;A$-2147483648,O;U	c8;d5:A	52a,K;u	K,F;d6:C(F)(K*1),T;A	T,I;Q(I)(H*1),I;L	I,I;c	d7
A	l1+12(FP),O
A	O,S;Q(H)(S*1),S;A	S,164a;A	T,F;U	d9;d7:A	N,T;A$0,(H)(T*1);Z	F,F;U	aa;d8:A	V,T;d9:L	S,S;c	da;A	I,148a;C	1(T),V;A	V,64a;A	I,Y;q$127,I;U	dp;da:f	R10B,I;C	1(T),V;L	I,I;AQ	df;A	V,I;d	H,I;f(I),I;G	I,$-65;AI	dh;C	2(T),I;d	H,I;f(I),I;G	I,$-65;AO	db;C	2(T),V;U	dh;db:C	3(T),I;d	H,I;f(I),I;G	I,$-65;AO	dc;C	3(T),V;U	dh;dc:C	4(T),I;d	H,I;f(I),I;G	I,$-65;AO	dd;C	4(T),V;U	dh;dd:C	5(T),I;d	H,I;f(I),I;G	I,$-64;AQ	de;W$6,T;U	dg;de:W$5,T;U	dg;df:A	V,T;dg:A	T,V;Q(V)(H*1),I;A	T,V;dh:Q	R10B,T;L	T,T;R	d8;u	F,V;di:C(V)(F*1),T;A	T,I;z(I)(H*1),S;f(S),S;L	S,S;R	dj;A	N,I;A	T,(H)(I*1);U	aa;dj:C(V)(F*1),T;C	1(T),T;AQ	dn;A	T,S;d	H,S;f(S),S;G	S,$-65;AI	dn;C(V)(F*1),T;C	2(T),T;A	T,T;d	H,T;f(T),T;G	T,$-65;AO	dk;C(V)(F*1),T;C	2(T),T;U	dn;dk:C(V)(F*1),T;C	3(T),T;A	T,T;d	H,T;f(T),T;G	T,$-65;AO	dl;C(V)(F*1),T;C	3(T),T;U	dn;dl:C(V)(F*1),T;C	4(T),T;A	T,T;d	H,T;f(T),T;G	T,$-65;AO	dm;C(V)(F*1),T;C	4(T),T;U	dn;dm:C(V)(F*1),S;C	5(S),S;A	S,S;d	H,S;f(S),S;C(V)(F*1),T;C	5(T),T;C(V)(F*1),V;C	6(V),V;G	S,$-64;AN	V,T;dn:v$0,(H)(I*1);A	N,I;A	T,(H)(I*1);U	aa;do:A	52a,K;A	O,S;A	I,O;A	M,I;A	60a,M;dp:f	R15B,M;L	M,M;Ah	dq;A	I,M;U	dv;dq:B	·_consts+1752(SB),M;W	I,M;C-126(I),K;Q	BL,K;d	H,M;G	K,$226;AE	ds;A	V,K;Q(H)(K*1),K;q$31,Y;B	·_consts+1768(SB),E;W	Y,E;Q(E)(H*1),E;L	K,E;c	dr
B	m+0(FP),E
A	148a,Y;U	dt;dr:
B	m+0(FP),E
A	52a,K;A	I,M;A	148a,Y;A$-2147483648,I;U	dv;ds:G	K,$196;AE	du;dt:f(M),M;B	·_consts+1760(SB),K;W	M,K;Q(K)(H*1),K;AD	M;q	Y,K;U	eg;du:A	52a,K;A	I,M;A$-2147483648,I;dv:A	S,104a;f	R12B,K;q$127,S;L	K,K;AQ	e0;B	·_consts+1752(SB),K;W	S,K;W$-126,S;Q	R12B,S;d	H,K;G	S,$226;AE	dx;C	1(O),S;Q(H)(S*1),S;A	104a,E;q$31,E;B	·_consts+1768(SB),D;W	D,E;Q(E)(H*1),E;L	S,E;c	dw;A	120a,D
B	m+0(FP),E
U	dy;dw:A	120a,D
B	m+0(FP),E
A$-2147483648,K;U	e5;dx:G	S,$196;AE	dz;dy:f(K),S;B	·_consts+1760(SB),K;W	S,K;Q(K)(H*1),K;C	1(O),E;A	104a,N;q	N,K;C-1(S),N;U	ed;dz:A$-2147483648,K;U	e5;e0:G	I,S;c	e3;C	1(O),I;e1:A	I,O;Q(O)(H*1),O;e2:Q	R11B,S;L	S,S;R	do;U	e4;e3:u	F,T;A	52a,K;A	60a,M
A	l1+12(FP),O
A	T,V;U	di;e4:A	52a,K;A	60a,M;A	Y,I
A	l1+12(FP),O
A	164a,S;U	da;e5:G	K,I;c	eb;C	1(O),I;d	H,I;f(I),I;G	I,$-65;AO	e6;C	1(O),S;A	I,O;A	S,I;U	e2;e6:C	2(O),I;d	H,I;f(I),I;G	I,$-65;AO	e7;C	2(O),S;A	I,O;A	S,I;U	e2;e7:C	3(O),I;d	H,I;f(I),I;G	I,$-65;AO	e8;C	3(O),S;A	I,O;A	S,I;U	e2;e8:C	4(O),I;d	H,I;f(I),I;G	I,$-65;AO	e9;C	4(O),S;A	I,O;A	S,I;U	e2;e9:C	5(O),I;d	H,I;f(I),I;G	I,$-64;AQ	ea;C	6(O),I;U	e1;ea:C	5(O),I;U	e1;eb:u	F,T;A	52a,K;A	60a,M
A	l1+12(FP),O
A	T,V;U	di;ec:AD	N;r	E;ed:A	E,S;Q(S)(H*1),S;A	S,156a;q$192,S;G	S,$128;R	ee;A	156a,S;q$63,S;AF$6,K;AB	S,K;G	N,$1;R	ec
B	m+0(FP),E
A	116a,N;U	e5;ee:
B	m+0(FP),E
A	116a,N;A$-2147483648,K;U	e5;ef:AD	M;r	V
B	m+0(FP),E
eg:A	V,E;Q(E)(H*1),E;A	E,156a;q$192,E;G	E,$128;R	eh;A	156a,E;q$63,E;AF$6,K;AB	E,K;G	M,$1;R	ef
B	m+0(FP),E
A	I,M;A	64a,V;A	K,I;A	52a,K;U	dv;eh:
B	m+0(FP),E
A	52a,K;A	I,M;A	64a,V;A$-2147483648,I;U	dv;ei:A	60a,M;A	Y,I;A	164a,O;A	S,K;A	E,T
B	m+0(FP),E
ej:L	O,O;c	f7;A	T,152a;C	1(K),S;A	S,112a;A	T,V;q$127,T;A	T,136a;A	I,Y;U	el;ek:A	136a,T;A	E,I;A	M,O
B	m+0(FP),E
A	60a,M;el:f	R13B,M;L	M,M;AQ	eq;B	·_consts+1752(SB),E;W	T,E;C-126(T),D;Q	AL,D;d	H,E;G	D,$226;AE	en;A	S,D;Q(H)(D*1),D;q$31,V;B	·_consts+1768(SB),N;W	V,N;Q(N)(H*1),N;L	D,N;c	em;A	116a,N;A	152a,V;U	eo;em:A	120a,D
B	m+0(FP),E
A	116a,N;A	152a,V;A$-2147483648,T;U	eq;en:G	D,$196;AE	ep;eo:f(E),E;B	·_consts+1760(SB),D;W	E,D;Q(D)(H*1),D;AD	E;q	V,D;U	fl;ep:A	120a,D
B	m+0(FP),E
A$-2147483648,T;eq:A	O,108a;f	R11B,E;q$127,O;L	E,E;AQ	ev;B	·_consts+1752(SB),E;W	O,E;W$-126,O;Q	R11B,O;d	H,E;G	O,$226;AE	es;C	1(I),O;Q(H)(O*1),O;A	108a,N;q$31,N;B	·_consts+1768(SB),D;W	D,N;Q(N)(H*1),N;L	O,N;c	er;A	116a,N;U	et;er:A	120a,D;A	116a,N;A$-2147483648,E;U	fa;es:G	O,$196;AE	eu;et:f(E),E;B	·_consts+1760(SB),O;W	E,O;Q(O)(H*1),O;C	1(I),D;A	108a,N;q	N,O;AD	E;U	fi;eu:A$-2147483648,E;U	fa;ev:G	T,O;c	ey;C	1(I),E;ew:A	E,M;Q(M)(H*1),M;ex:Q	DIB,T;L	T,T;R	ek;U	f9;ey:L	M,M;ez:Ah	f0;A	S,E;U	f5;f0:A	S,E;d	H,E;f(E),E;G	E,$-65;AI	f6;C	2(K),E;d	H,E;f(E),E;G	E,$-65;AO	f1;C	2(K),S;U	f6;f1:C	3(K),E;d	H,E;f(E),E;G	E,$-65;AO	f2;C	3(K),S;U	f6;f2:C	4(K),E;d	H,E;f(E),E;G	E,$-65;AO	f3;C	4(K),S;U	f6;f3:C	5(K),E;d	H,E;f(E),E;G	E,$-64;AQ	f4;C	6(K),E;U	f5;f4:C	5(K),E;f5:A	E,M;Q(M)(H*1),M;A	E,S;A	M,E;f6:Q	DL,M;L	M,M;R	ei;U	f8;f7:A	F,K;Z	F,F;U	d6;f8:
B	m+0(FP),E
A	60a,M;A	S,F;U	d5;f9:u	F,K
B	m+0(FP),E
A	60a,M;A	K,F;A	52a,K;U	d6;fa:G	E,T;c	fg;C	1(I),E;d	H,E;f(E),E;G	E,$-65;AI	ff;C	2(I),E;d	H,E;f(E),E;G	E,$-65;AO	fb;C	2(I),T;A	E,M;A	T,E;U	ex;fb:C	3(I),E;d	H,E;f(E),E;G	E,$-65;AO	fc;C	3(I),T;A	E,M;A	T,E;U	ex;fc:C	4(I),E;d	H,E;f(E),E;G	E,$-65;AO	fd;C	4(I),T;A	E,M;A	T,E;U	ex;fd:C	5(I),E;d	H,E;f(E),E;G	E,$-64;AQ	fe;C	6(I),E;U	ew;fe:C	5(I),E;U	ew;ff:C	1(I),T;A	E,M;A	T,E;U	ex;fg:L	M,M;U	ez;fh:AD	E;r	D;fi:A	D,N;Q(N)(H*1),N;A	N,156a;q$192,N;G	N,$128;R	fj;A	156a,N;q$63,N;AF$6,O;AB	N,O;G	E,$1;R	fh;A	120a,D;A	116a,N;A	O,E;U	fa;fj:A	120a,D;A	116a,N;A$-2147483648,E;U	fa;fk:AD	E;r	S;A	116a,N;fl:A	S,N;Q(N)(H*1),N;A	N,156a;q$192,N;G	N,$128;R	fm;A	156a,N;q$63,N;AF$6,D;AB	N,D;G	E,$1;R	fk
B	m+0(FP),E
A	116a,N;A	112a,S;A	D,T;A	120a,D;U	eq;fm:A	120a,D
B	m+0(FP),E
A	116a,N;A	112a,S;A$-2147483648,T;U	eq;fn:A	K,T;d	E,T;f(T),T;L	T,T;Ah	fo;C	1(K),T;U	ft;fo:C	1(K),T;A	T,I;d	E,I;f(I),I;G	I,$-65;AI	ft;C	2(K),T;d	E,T;f(T),T;G	T,$-65;AO	fp;C	2(K),T;U	ft;fp:C	3(K),T;d	E,T;f(T),T;G	T,$-65;AO	fq;C	3(K),T;U	ft;fq:C	4(K),T;d	E,T;f(T),T;G	T,$-65;AO	fr;C	4(K),T;U	ft;fr:C	5(K),T;d	E,T;f(T),T;G	T,$-64;AQ	fs;C	6(K),T;U	ft;fs:C	5(K),T;ft:A	T,I;Q(I)(E*1),I;L	I,I;c	fu;A	M,O;Q(E)(O*1),O;A	O,164a;U	fx;fu:Z	K,K;fv:W$4,N;L	K,K;R	fn;A	N,E;U	a6;fw:A	S,T;fx:L	O,O;c	fy;A	I,44a;C	1(T),S;A	S,88a;A	I,V;q$127,I;A	M,K;A	O,Y;U	g7;fy:f	R10B,I;C	1(T),S;L	I,I;AQ	g3;A	S,I;d	E,I;f(I),I;G	I,$-65;AI	g5;C	2(T),I;d	E,I;f(I),I;G	I,$-65;AO	fz;C	2(T),S;U	g5;fz:C	3(T),I;d	E,I;f(I),I;G	I,$-65;AO	g0;C	3(T),S;U	g5;g0:C	4(T),I;d	E,I;f(I),I;G	I,$-65;AO	g1;C	4(T),S;U	g5;g1:C	5(T),I;d	E,I;f(I),I;G	I,$-64;AQ	g2;W$6,T;U	g4;g2:W$5,T;U	g4;g3:A	S,T;g4:A	T,S;Q(S)(E*1),I;A	T,S;g5:Q	R10B,T;L	T,T;R	fw;U	fu;g6:A	D,I;A	M,O;A	H,M;B	168a,H;g7:f	R13B,D;L	D,D;Ah	g8;A	I,D;U	gd;g8:B	·_consts+1752(SB),D;W	I,D;C-126(I),H;Q	SIB,H;d	E,D;G	H,$226;AE	ga;A	S,H;Q(E)(H*1),H;q$31,V;B	·_consts+1768(SB),F;W	F,V;Q(V)(E*1),V;L	H,V;c	g9
B	m+0(FP),F
A	44a,V;U	gb;g9:A	I,D
B	m+0(FP),F
B	168a,H;A	44a,V;A$-2147483648,I;U	gd;ga:G	H,$196;AE	gc;gb:f(D),H;B	·_consts+1760(SB),D;W	H,D;Q(D)(E*1),D;AD	H;q	V,D;U	gy;gc:A	I,D;B	168a,H;A$-2147483648,I;gd:A	O,124a;f	R11B,H;q$127,O;L	H,H;AQ	gi;B	·_consts+1752(SB),H;W	O,H;W$-126,O;Q	R11B,O;d	E,H;G	O,$226;AE	gf;C	1(M),O;Q(E)(O*1),O;A	124a,Y;q$31,Y;B	·_consts+1768(SB),F;W	F,Y;Q(Y)(E*1),Y;L	O,Y;c	ge
B	m+0(FP),F
A	164a,Y;U	gg;ge:
B	m+0(FP),F
A	164a,Y;A$-2147483648,H;U	gn;gf:G	O,$196;AE	gh;gg:f(H),H;B	·_consts+1760(SB),O;W	H,O;Q(O)(E*1),O;C	1(M),F;A	124a,Y;q	Y,O;AD	H;U	gv;gh:A$-2147483648,H;U	gn;gi:G	I,O;c	gl;C	1(M),H;gj:A	H,M;Q(M)(E*1),M;gk:Q	DIB,I;L	I,I;R	g6;U	gm;gl:A	52a,D;B	168a,H;A	K,M;A	T,K;U	fv;gm:A	52a,D;B	168a,H;A	K,M;A	V,I;A	Y,O;U	fy;gn:G	H,I;c	gt;C	1(M),H;d	E,H;f(H),H;G	H,$-65;AO	go;C	1(M),I;A	H,M;A	I,H;U	gk;go:C	2(M),H;d	E,H;f(H),H;G	H,$-65;AO	gp;C	2(M),I;A	H,M;A	I,H;U	gk;gp:C	3(M),H;d	E,H;f(H),H;G	H,$-65;AO	gq;C	3(M),I;A	H,M;A	I,H;U	gk;gq:C	4(M),H;d	E,H;f(H),H;G	H,$-65;AO	gr;C	4(M),I;A	H,M;A	I,H;U	gk;gr:C	5(M),H;d	E,H;f(H),H;G	H,$-64;AQ	gs;C	6(M),H;U	gj;gs:C	5(M),H;U	gj;gt:A	52a,D;B	168a,H;A	K,M;A	T,K;U	fv;gu:AD	H;r	F;gv:A	F,Y;Q(Y)(E*1),Y;A	Y,156a;q$192,Y;G	Y,$128;R	gw;A	156a,Y;q$63,Y;AF$6,O;AB	Y,O;G	H,$1;R	gu
B	m+0(FP),F
A	164a,Y;A	O,H;U	gn;gw:
B	m+0(FP),F
A	164a,Y;A$-2147483648,H;U	gn;gx:AD	H;r	S
B	m+0(FP),F
A	164a,Y;gy:A	S,F;Q(F)(E*1),F;A	F,156a;q$192,F;G	F,$128;R	gz;A	156a,Y;q$63,Y;AF$6,D;AB	Y,D;G	H,$1;R	gx
B	m+0(FP),F
B	168a,H;A	88a,S;A	164a,Y;A	D,H;A	I,D;A	H,I;B	168a,H;U	gd;gz:A	I,D
B	m+0(FP),F
B	168a,H;A	88a,S;A$-2147483648,I;U	gd;h0:A	I,D;h1:L	T,T;c	h2;A	M,48a;C	1(D),I;A	I,84a;A	M,O;q$127,M;A	N,S;A	T,V;U	hb;h2:f	DIB,M;C	1(D),I;L	M,M;AQ	h7;A	I,M;d	E,M;f(M),M;G	M,$-65;AI	h9;C	2(D),M;d	E,M;f(M),M;G	M,$-65;AO	h3;C	2(D),I;U	h9;h3:C	3(D),M;d	E,M;f(M),M;G	M,$-65;AO	h4;C	3(D),I;U	h9;h4:C	4(D),M;d	E,M;f(M),M;G	M,$-65;AO	h5;C	4(D),I;U	h9;h5:C	5(D),M;d	E,M;f(M),M;G	M,$-64;AQ	h6;C	6(D),M;U	h8;h6:C	5(D),M;U	h8;h7:A	I,M;h8:A	M,I;Q(I)(E*1),I;A	M,D;A	I,M;A	D,I;h9:Q	DIB,O;L	O,O;R	h0;A	K,D;U	a3;ha:A	52a,K;A	N,T;A	M,N;A	Y,M;hb:f	R11B,Y;L	Y,Y;Ah	hc;A	M,Y;U	hh;hc:B	·_consts+1752(SB),Y;W	M,Y;C-126(M),K;Q	BL,K;d	E,Y;G	K,$226;AE	he;A	I,K;Q(E)(K*1),K;q$31,O;B	·_consts+1768(SB),H;W	O,H;Q(H)(E*1),H;L	K,H;c	hd;B	168a,H;A	48a,O;U	hf;hd:A	52a,K;B	168a,H;A	48a,O;A	M,Y;A$-2147483648,M;U	hh;he:G	K,$196;AE	hg;hf:f(Y),Y;B	·_consts+1760(SB),K;W	Y,K;Q(K)(E*1),K;AD	Y;q	O,K;U	i2;hg:A	52a,K;A	M,Y;A$-2147483648,M;hh:A	T,128a;f	R9B,K;q$127,T;L	K,K;AQ	hm;B	·_consts+1752(SB),K;W	T,K;W$-126,T;Q	R9B,T;d	E,K;G	T,$226;AE	hj;C	1(N),T;Q(E)(T*1),T;A	128a,H;q$31,H;B	·_consts+1768(SB),F;W	F,H;Q(H)(E*1),H;L	T,H;c	hi
B	m+0(FP),F
B	168a,H;U	hk;hi:
B	m+0(FP),F
B	168a,H;A$-2147483648,K;U	hr;hj:G	T,$196;AE	hl;hk:f(K),T;B	·_consts+1760(SB),K;W	T,K;Q(K)(E*1),K;C	1(N),H;A	128a,V;q	V,K;AD	T;U	hz;hl:A$-2147483648,K;U	hr;hm:G	M,T;c	hp;C	1(N),M;hn:A	M,N;Q(N)(E*1),N;ho:Q	R8B,T;L	T,T;R	ha;U	hq;hp:A	D,K;A	52a,D;U	a4;hq:A	52a,K;A	O,M;A	S,N;A	V,T;U	h2;hr:G	K,M;c	hx;C	1(N),M;d	E,M;f(M),M;G	M,$-65;AO	hs;C	1(N),T;A	M,N;A	T,M;U	ho;hs:C	2(N),M;d	E,M;f(M),M;G	M,$-65;AO	ht;C	2(N),T;A	M,N;A	T,M;U	ho;ht:C	3(N),M;d	E,M;f(M),M;G	M,$-65;AO	hu;C	3(N),T;A	M,N;A	T,M;U	ho;hu:C	4(N),M;d	E,M;f(M),M;G	M,$-65;AO	hv;C	4(N),T;A	M,N;A	T,M;U	ho;hv:C	5(N),M;d	E,M;f(M),M;G	M,$-64;AQ	hw;C	6(N),M;U	hn;hw:C	5(N),M;U	hn;hx:A	D,K;A	52a,D;U	a4;hy:AD	T;r	H;hz:A	H,V;Q(V)(E*1),V;A	V,156a;q$192,V;G	V,$128;R	i0;A	156a,V;q$63,V;AF$6,K;AB	V,K;G	T,$1;R	hy;B	168a,H;A	164a,V;U	hr;i0:B	168a,H;A	164a,V;A$-2147483648,K;U	hr;i1:AD	Y;r	I;B	168a,H;i2:A	I,H;Q(H)(E*1),H;A	H,156a;q$192,H;G	H,$128;R	i3;A	156a,H;q$63,H;AF$6,K;AB	H,K;G	Y,$1;R	i1;B	168a,H;A	84a,I;A	M,Y;A	K,M;A	52a,K;U	hh;i3:A	52a,K;B	168a,H;A	84a,I;A	M,Y;A$-2147483648,M;U	hh

TEXT ·Fn36193(SB),$192-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),E;A	96(D),H;A	E,M;u	H,E;G	E,$65536;Ah	a0
B	D,m+0(FP)
C-32(M),E;B	32(D),H;A	E,80(D);U	a3;a0:P Hp0(SB);a1:Ak	D,D;U	a1;a2:C	12(K),E;A(H)(E*1),K;AB$258,F;a3:A	K,E;A(H)(E*1),E;C-4(E),M;G	M,$2;AI	af;G	E,$4;R	a4;A	F,E;AB$4,F;C	20(K),M;A(H)(M*1),M;C	16(K),N;A(H)(N*1),N;G	M,$1;AW	F,E;G	M,$-1;AT	F,E;A	E,T;AB$8,E;G	N,M;AT	T,E;G	E,$256;AE	a6;C	4(K),M;AB$134217728,(H)(M*1);C	12(K),M;A(H)(M*1),K;A	E,F;U	a3;a4:A	K,76a;G	E,$5;R	a8;C	16(K),E;A(H)(E*1),E;L	E,E;R	a5;C	28(K),M;A(H)(M*1),M;C	32(K),N;A	F,E;AB$32,F;G	M,$1;AW	F,E;AB	E,(H)(N*1);U	a6;a5:C-1(E),M;G	M,$1;Ad	a7;A	F,E;a6:C	12(K),M;A(H)(M*1),K;A	E,F;U	a3;a7:G	E,$3;R	al;C	12(K),E;A	80(D),M;A	96(D),N;A	M,T;u	N,M;A(H)(E*1),E;G	M,$65536;Ah	ae;C-32(T),M;A	M,80(D);AB$1,F;A	F,60a;A	F,M;U	c3;a8:G	E,$6;R	al;C	16(K),E;A(H)(E*1),E;Q	Popcnt(SB),M;L	M,M;c	a9;Z	N,N;BB	E,N;U	aa;a9:A	E,108a;B	H,152a;A	F,148a;A	E,D;A D,(g);P ·gcasmBitsOnesCount32(SB);B 8a,D;A	148a,F;A	108a,E;A	76a,K;B	152a,H;Q	Popcnt(SB),M;B	D,N
B	m+0(FP),D
aa:G	N,$1;R	al;BTSQ$32,E;BSFQ	E,E;G	E,$1;AI	ab;L	E,E;c	ac;U	a2;ab:G	E,$2;R	ad;ac:C	12(K),E;A(H)(E*1),K;AB$256,F;U	a3;ad:G	E,$3;c	a2;U	al;ae:P Hp0(SB);U	c1;af:G	E,$7;c	ag;G	E,$8;R	ah;AB$1,F;ag:A	F,120a;U	bc;ah:G	E,$9;R	al;G	F,$256;AE	ai;C	4(K),E;AB$134217728,(H)(E*1);ai:AK$2,F;AH	aj;C	4(K),E;AB$1024,(H)(E*1);aj:A	80(D),E;A	96(D),M;A	E,N;u	M,E;G	E,$65536;Ah	ak;C-32(N),E;A	E,80(D);U	ap;ak:P Hp0(SB);U	am;al:W$32,80(D)
l
am:U	am;an:A	44a,F;A	H,K;B	E,H;U	ap;ao:C	4(K),E;AB$1024,(H)(E*1);C	12(K),E;A(H)(E*1),K;ap:A	K,E;A(H)(E*1),E;C-4(E),M;G	M,$2;AI	ar;G	E,$4;c	b4;A	K,80a;G	E,$5;R	ax;C	16(K),E;A(H)(E*1),E;L	E,E;R	aq;C	4(K),E;A(H)(E*1),M;AK$3,M;AH	aw;C	32(K),E;A(H)(E*1),M;A	M,N;Az	M;L	M,F;c	ba;AB	F,N;A	N,(H)(E*1);U	at;aq:G	E,$3;R	at;U	au;ar:G	E,$7;c	b7;G	E,$8;c	b6;G	E,$9;R	ba;G	F,$256;AE	as;C	4(K),E;AB$134217728,(H)(E*1);as:AK$2,F;AE	ao;at:C	12(K),E;A(H)(E*1),K;U	ap;au:C	12(K),E;A(H)(E*1),K;AB$1,F;A	F,44a;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36209(SB)
B	m+0(FP),D
B	32(D),E;A	80a,H;C	20(H),M;A(E)(M*1),K;L	K,K;c	av;A	44a,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36209(SB)
B	m+0(FP),D
B	32(D),E;A	80a,H;av:W$24,H;A(E)(H*1),H;L	H,H;R	an;U	ba;aw:A	E,144a;AB$8,M;A	M,(H)(E*1);C	32(K),E;AB	F,(H)(E*1);C	12(K),E;A(H)(E*1),K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36209(SB)
B	m+0(FP),E
B	32(E),H;A	144a,M;q$-9,(H)(M*1);B	E,D;U	ba;ax:G	E,$6;R	ba;C	16(K),E;A(H)(E*1),E;Q	Popcnt(SB),M;L	M,M;c	ay;Z	N,N;BB	E,N;U	az;ay:A	E,96a;B	H,176a;A	F,140a;A	E,D;A D,(g);P ·gcasmBitsOnesCount32(SB);B 8a,D;A	140a,F;A	96a,E;A	80a,K;B	176a,H;Q	Popcnt(SB),M;B	D,N
B	m+0(FP),D
az:G	N,$1;R	ba;BTSQ$32,E;BSFQ	E,E;G	E,$1;AI	b0;L	E,E;c	b1;U	b3;b0:G	E,$2;R	b2;b1:C	12(K),E;A(H)(E*1),K;AB$256,F;U	ap;b2:G	E,$3;R	ba;b3:C	12(K),E;A(H)(E*1),K;AB$258,F;U	ap;b4:A	F,E;AB$4,F;C	20(K),M;A(H)(M*1),M;C	16(K),N;A(H)(N*1),N;G	M,$1;AW	F,E;G	M,$-1;AT	F,E;A	E,T;AB$8,E;G	N,M;AT	T,E;G	E,$256;AE	b5;C	4(K),M;AB$134217728,(H)(M*1);b5:C	12(K),M;A(H)(M*1),K;A	E,F;U	ap;b6:AB$1,F;b7:A	F,100a;U	b9;b8:A	100a,F;A	H,K;B	E,H;b9:A	K,32a;C	12(K),E;A(H)(E*1),K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36209(SB)
B	m+0(FP),D
B	32(D),E;A	32a,H;W$16,H;A(H)(E*1),H;L	H,H;R	b8;ba:W$32,80(D);U	al;bb:A	M,F;A	E,K;bc:C	12(K),E;A	80(D),M;A	96(D),N;A	M,T;u	N,M;A(H)(E*1),E;G	M,$65536;Ah	bz;A	K,40a;C-32(T),M;A	M,80(D);A	F,M;U	be;bd:C	12(E),N;A(H)(N*1),E;AB$258,F;be:A	E,N;A(H)(N*1),N;C-4(N),T;G	T,$2;AI	br;G	N,$4;R	bf;A	F,N;AB$4,F;C	20(E),T;A(H)(T*1),T;C	16(E),I;A(H)(I*1),I;G	T,$1;AW	F,N;G	T,$-1;AT	F,N;A	N,O;AB$8,N;G	I,T;AT	O,N;G	N,$256;AE	bh;C	4(E),T;AB$134217728,(H)(T*1);C	12(E),T;A(H)(T*1),E;A	N,F;U	be;bf:A	E,72a;G	N,$5;R	bk;C	16(E),N;A(H)(N*1),N;L	N,N;R	bg;C	28(E),T;A(H)(T*1),T;C	32(E),I;A	F,N;AB$32,F;G	T,$1;AW	F,N;AB	N,(H)(I*1);U	bh;bg:C-1(N),T;G	T,$1;Ad	bi;A	F,N;bh:C	12(E),T;A(H)(T*1),E;A	N,F;U	be;bi:G	N,$3;R	by;W$12,E;A(H)(E*1),K;AB$1,F;A	F,56a;B D,(g);A K,8a;A F,12a;P ·Fn36193(SB)
B	m+0(FP),D
B	32(D),E;A	72a,H;C	20(H),M;A(E)(M*1),K;L	K,K;c	bj;A	56a,F;B D,(g);A K,8a;A F,12a;P ·Fn36193(SB)
B	m+0(FP),D
B	32(D),E;A	72a,H;bj:W$24,H;A(E)(H*1),H;L	H,H;c	bq;A	40a,K;A	120a,M;A	56a,F;A	H,N;B	E,H;A	N,E;U	be;bk:G	N,$6;R	by;C	16(E),N;A(H)(N*1),N;Q	Popcnt(SB),T;L	T,T;c	bl;Z	I,I;BB	N,I;U	bm;bl:A	N,104a;B	H,176a;A	F,140a;A	N,D;A D,(g);P ·gcasmBitsOnesCount32(SB);B 8a,D;A	140a,F;A	72a,E;A	40a,K;B	176a,H;A	120a,M;A	104a,N;Q	Popcnt(SB),T;B	D,I
B	m+0(FP),D
bm:G	I,$1;R	by;BTSQ$32,N;BSFQ	N,N;G	N,$1;AI	bn;L	N,N;c	bo;U	bd;bn:G	N,$2;R	bp;bo:C	12(E),N;A(H)(N*1),E;AB$256,F;U	be;bp:G	N,$3;c	bd;U	by;bq:A	40a,K;A	120a,M;B	E,H;U	by;br:G	N,$7;c	bv;G	N,$8;c	bu;G	N,$9;R	by;G	F,$256;AE	bs;C	4(E),N;AB$134217728,(H)(N*1);bs:AK$2,F;AH	bt;C	4(E),N;AB$1024,(H)(N*1);bt:A	E,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36209(SB)
B	m+0(FP),D
B	32(D),H;A	40a,K;A	120a,M;U	by;bu:AB$1,F;bv:A	F,116a;U	bx;bw:A	116a,F;B	E,K;A	H,E;B	K,H;bx:A	E,36a;W$12,E;A(H)(E*1),K;B D,(g);A K,8a;A F,12a;P ·Fn36193(SB)
B	m+0(FP),D
B	32(D),E;A	36a,H;W$16,H;A(H)(E*1),H;L	H,H;R	bw;A	40a,K;A	120a,M;B	E,H;by:W$32,80(D);C	16(K),E;A(H)(E*1),E;L	E,E;R	bb;U	al;bz:P Hp0(SB);c0:Ak	D,D;U	c0;c1:U	c1;c2:C	12(E),N;A(H)(N*1),E;AB$258,F;c3:A	E,N;A(H)(N*1),N;C-4(N),T;G	T,$2;AI	cg;G	N,$4;R	c4;A	F,N;AB$4,F;C	20(E),T;A(H)(T*1),T;C	16(E),I;A(H)(I*1),I;G	T,$1;AW	F,N;G	T,$-1;AT	F,N;A	N,O;AB$8,N;G	I,T;AT	O,N;G	N,$256;AE	c6;C	4(E),T;AB$134217728,(H)(T*1);C	12(E),T;A(H)(T*1),E;A	N,F;U	c3;c4:A	E,68a;G	N,$5;R	c9;C	16(E),N;A(H)(N*1),N;L	N,N;R	c5;C	28(E),T;A(H)(T*1),T;C	32(E),I;A	F,N;AB$32,F;G	T,$1;AW	F,N;AB	N,(H)(I*1);U	c6;c5:C-1(N),T;G	T,$1;Ad	c7;A	F,N;c6:C	12(E),T;A(H)(T*1),E;A	N,F;U	c3;c7:G	N,$3;R	cn;W$12,E;A(H)(E*1),K;AB$1,F;A	F,52a;B D,(g);A K,8a;A F,12a;P ·Fn36193(SB)
B	m+0(FP),D
B	32(D),E;A	68a,H;C	20(H),M;A(E)(M*1),K;L	K,K;c	c8;A	52a,F;B D,(g);A K,8a;A F,12a;P ·Fn36193(SB)
B	m+0(FP),D
B	32(D),E;A	68a,H;c8:W$24,H;A(E)(H*1),H;L	H,H;c	cf;A	76a,K;A	60a,M;A	52a,F;A	H,N;B	E,H;A	N,E;U	c3;c9:G	N,$6;R	cn;C	16(E),N;A(H)(N*1),N;Q	Popcnt(SB),T;L	T,T;c	ca;Z	I,I;BB	N,I;U	cb;ca:A	N,88a;B	H,168a;A	F,136a;A	N,D;A D,(g);P ·gcasmBitsOnesCount32(SB);B 8a,D;A	136a,F;A	68a,E;A	76a,K;B	168a,H;A	60a,M;A	88a,N;Q	Popcnt(SB),T;B	D,I
B	m+0(FP),D
cb:G	I,$1;R	cn;BTSQ$32,N;BSFQ	N,N;G	N,$1;AI	cc;L	N,N;c	cd;U	c2;cc:G	N,$2;R	ce;cd:C	12(E),N;A(H)(N*1),E;AB$256,F;U	c3;ce:G	N,$3;c	c2;U	cn;cf:A	76a,K;A	60a,M;B	E,H;U	cn;cg:G	N,$7;c	ck;G	N,$8;c	cj;G	N,$9;R	cn;G	F,$256;AE	ch;C	4(E),N;AB$134217728,(H)(N*1);ch:AK$2,F;AH	ci;C	4(E),N;AB$1024,(H)(N*1);ci:A	E,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36209(SB)
B	m+0(FP),D
B	32(D),H;A	76a,K;A	60a,M;U	cn;cj:AB$1,F;ck:A	F,92a;U	cm;cl:A	92a,F;B	E,K;A	H,E;B	K,H;cm:A	E,128a;W$12,E;A(H)(E*1),K;B D,(g);A K,8a;A F,12a;P ·Fn36193(SB)
B	m+0(FP),D
B	32(D),E;A	128a,H;W$16,H;A(H)(E*1),H;L	H,H;R	cl;A	76a,K;A	60a,M;B	E,H;cn:A	80(D),E;C	32(E),N;A	N,80(D);C	20(K),N;A(H)(N*1),N;L	N,N;c	cp;A	96(D),T;A	E,I;u	T,E;W$32,E;G	E,$65536;Ah	co;A	I,80(D);A	M,F;U	cs;co:P Hp0(SB);U	cq;cp:C	24(K),E;A(H)(E*1),E;L	E,E;c	al;A	E,K;A	M,F;U	a3;cq:U	cq;cr:C	12(N),E;A(H)(E*1),N;AB$258,M;cs:A	N,E;A(H)(E*1),E;C-4(E),T;G	T,$2;AI	d5;G	E,$4;R	ct;A	M,E;AB$4,M;C	20(N),T;A(H)(T*1),T;C	16(N),I;A(H)(I*1),I;G	T,$1;AW	M,E;G	T,$-1;AT	M,E;A	E,M;AB$8,E;G	I,T;AT	M,E;G	E,$256;AE	cv;C	4(N),T;AB$134217728,(H)(T*1);C	12(N),T;A(H)(T*1),N;A	E,M;U	cs;ct:A	N,64a;G	E,$5;R	cy;C	16(N),E;A(H)(E*1),E;L	E,E;R	cu;C	28(N),T;A(H)(T*1),T;C	32(N),I;A	M,E;AB$32,M;G	T,$1;AW	M,E;AB	E,(H)(I*1);U	cv;cu:C-1(E),T;G	T,$1;Ad	cw;A	M,E;cv:C	12(N),T;A(H)(T*1),N;A	E,M;U	cs;cw:G	E,$3;R	dc;C	12(N),E;A(H)(E*1),K;AB$1,M;A	M,48a;A	M,F;B D,(g);A K,8a;A F,12a;P ·Fn36193(SB)
B	m+0(FP),D
B	32(D),E;A	64a,H;C	20(H),M;A(E)(M*1),K;L	K,K;c	cx;A	48a,F;B D,(g);A K,8a;A F,12a;P ·Fn36193(SB)
B	m+0(FP),D
B	32(D),E;A	64a,H;cx:W$24,H;A(E)(H*1),H;L	H,H;c	d4;A	60a,F;A	76a,K;A	H,N;A	48a,M;B	E,H;U	cs;cy:G	E,$6;R	dc;C	16(N),E;A(H)(E*1),E;Q	Popcnt(SB),T;L	T,T;c	cz;Z	I,I;BB	E,I;U	d0;cz:A	E,112a;B	H,160a;A	M,132a;A	E,D;A D,(g);P ·gcasmBitsOnesCount32(SB);B 8a,D;A	60a,F;A	112a,E;A	76a,K;B	160a,H;A	132a,M;A	64a,N;Q	Popcnt(SB),T;B	D,I
B	m+0(FP),D
d0:G	I,$1;R	dc;BTSQ$32,E;BSFQ	E,E;G	E,$1;AI	d1;L	E,E;c	d2;U	cr;d1:G	E,$2;R	d3;d2:C	12(N),E;A(H)(E*1),N;AB$256,M;U	cs;d3:G	E,$3;c	cr;U	dc;d4:A	60a,F;A	76a,K;B	E,H;U	dc;d5:G	E,$7;c	d9;G	E,$8;c	d8;G	E,$9;R	dc;G	M,$256;AE	d6;C	4(N),E;AB$134217728,(H)(E*1);d6:AK$2,M;AH	d7;C	4(N),E;AB$1024,(H)(E*1);d7:A	N,K;A	M,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36209(SB)
B	m+0(FP),D
B	32(D),H;A	60a,F;A	76a,K;U	dc;d8:AB$1,M;d9:A	M,84a;U	db;da:A	84a,M;A	H,N;B	E,H;db:A	N,124a;C	12(N),E;A(H)(E*1),K;A	M,F;B D,(g);A K,8a;A F,12a;P ·Fn36193(SB)
B	m+0(FP),D
B	32(D),E;A	124a,H;W$16,H;A(H)(E*1),H;L	H,H;R	da;A	60a,F;A	76a,K;B	E,H;dc:W$32,80(D);A	F,M;U	cp

TEXT ·Fn36229(SB),$160-36
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
J l5+28(FP),T
B	32(D),F;B	F,136a;C	16(T),E;A	E,92a;A(E)(F*1),E;A	E,52a;A	H,E;B	E,128a;A(E)(F*1),D;A	M,E;B	E,120a;A(E)(F*1),F;A	F,56a;u	F,D;A	D,72a;A$20,K;A D,(g);A K,4a;P Hp205(SB);J 8a,D;A	D,80a;C(D)(D*4),F;AF$3,F
A	l4+24(FP),E
A	E,E;B	E,112a
A	l1+12(FP),H
A	H,H;B	H,104a
A	l0+8(FP),M
A	M,M;B	M,96a;B	136a,N;A(M)(N*1),T;A	52a,I;A	72a,O;C(O)(I*4),K;A	K,88a;C(F)(I*4),F;C(D)(D*1),I;A(E)(N*1),S;A	S,48a;A(H)(N*1),V;A	V,84a;L	T,T;R	a5
A	l5+28(FP),T
C	24(T),Y;A(Y)(N*1),Y;L	Y,Y;c	a0;G	Y,I;AH	a0;G	D,Y;c	a2;A	Y,I;a0:A	I,64a
B	m+0(FP),D
A	V,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn38025(SB);J 16a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	a1;A	64a,F;U	ac;a1:
A	l5+28(FP),F
C	4(F),M;A	80a,N;A	N,(H)(M*1);B	96a,M;A(M)(H*1),M;L	M,M;c	a6;A	92a,F;A(F)(H*1),F;A	72a,H;C(H)(F*4),K;A	K,60a;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn38022(SB);J 16a,D
A	l5+28(FP),F
A	F,F
B	m+0(FP),E
d	32(E),F;A	D,(F);L	D,D;c	a8;A	60a,M;L	M,M;c	a8;A	D,K;A	84a,F;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A$-5,D
A D,r0+32(FP)
l
a2:C	4(T),F;A	D,(N)(F*1);A(M)(N*1),F;L	F,F;c	a4
B	m+0(FP),D
B D,(g);A K,8a;P ·gcasmFwdFn38022(SB);J 16a,D
A	l5+28(FP),F
A	F,F
B	m+0(FP),E
d	32(E),F;A	D,(F);L	D,D;c	a8;A	88a,M;L	M,M;c	a3;A	D,K;A	84a,F;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);a3:A$-15,D
A D,r0+32(FP)
l
a4:A	T,F;A	V,(N)(F*1);A$-15,D
A D,r0+32(FP)
l
a5:A	I,76a
B	m+0(FP),D
A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn38022(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;L	D,D;R	aa
A	l5+28(FP),H
C	4(H),M;A	80a,N;A	N,(E)(M*1);B	96a,M;A(M)(E*1),M;L	M,M;R	a7;A	H,F;B	E,H;a6:A	F,F;A	84a,E;A	E,(H)(F*1);U	a8;a7:B	F,D;A	88a,K;B D,(g);A K,8a;P ·gcasmFwdFn38022(SB);J 16a,D
A	l5+28(FP),F
A	F,F
B	m+0(FP),E
d	32(E),F;A	D,(F);L	D,D;c	a8;A	88a,M;L	M,M;R	a9;a8:A$-5,D
A D,r0+32(FP)
l
a9:A	D,K;A	84a,F;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A$-5,D
A D,r0+32(FP)
l
aa:A	88a,M;L	M,M;c	ab;A	D,68a;B	E,144a;A	D,K;B	F,D;A	84a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	68a,D;B	144a,E;ab:B	96a,F;A$0,(E)(F*1);B	E,H;A	76a,F;ac:A	92a,E;A(H)(E*1),E;C(D)(E*4),E;B	120a,K;A	E,(H)(K*1);A	48a,M;A	56a,N;u	N,M;W	M,E;B	112a,M;A	E,(H)(M*1);B	104a,E;A	D,(H)(E*1);C(F)(F*4),F;AF$2,F;W(H)(K*1),F;B	128a,E;A	F,(H)(E*1);Z	D,D
A D,r0+32(FP)
l

TEXT ·Fn3718(SB),$80-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,60a;C-32(M),H;A	H,80(D);C	28(K),N;A(N)(E*1),K;B	·_consts+272(SB),N;A(N)(E*1),N;C-28(M),T;A	N,(E)(T*1);B	·_consts+280(SB),N;A(E)(N*1),N;C-20(M),T;A	N,(E)(T*1);A	H,N;C-4(M),T;A	T,(E)(N*1);C-24(M),N;C-8(M),T;A	T,(E)(N*1);A$9241041,F;A	H,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11538(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a2;L	D,D;R	a3;B	32(E),N;A	60a,T;C-4(T),I;A(I)(N*1),I;A(I)(N*1),I;W$-24,I;A	I,I;A(I)(N*1),I;L	I,I;c	a1;C-8(T),O;A(O)(N*1),O;A(O)(N*1),O;C-24(O),S;A	S,S;A	I,I;A(I)(N*1),I;W$48,I;s(N)(I*1),I;A(S)(N*1),S;G	I,$2;R	a0;L	S,S;R	a7;B	E,D;A$9260760,K;A$9123493,F;A$46,M;A$8989121,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),E
G	40(E),$0;R	a2;P Hp0(SB);U	a5;a0:B	E,D;A$9560263,K;A$9123493,F;A$45,M;A$8989121,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),E
G	40(E),$0;R	a2;P Hp0(SB);U	a4;a1:B	E,D;Z	K,K;A$9048938,F;A	K,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;c	a3;a2:
l
a3:A	60a,D;A	D,80(E)
l
a4:U	a4;a5:U	a5;a6:A	H,S;a7:C	12(S),H;A(H)(N*1),H;L	H,H;c	a8;C	4(H),M;A(N)(M*1),M;G	M,$115;R	a6;L	H,H;a8:R	a9
A	l1+12(FP),D
W$8,D;A$2,(N)(D*1);U	a3;a9:A	O,68a;A	H,64a;B	·_consts+280(SB),H;A(N)(H*1),F;B	E,D
A	l1+12(FP),K
B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11547(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a2;B	32(E),D;A	68a,F;C-16(F),K;A	K,K;A(K)(D*1),K;C-12(F),H;A	H,H;A(D)(H*1),H
A	l1+12(FP),M
A	M,M;A(M)(D*1),M;W$-8,F;A	F,F;A(D)(F*1),F;C-8(M),N;A	N,N;A	F,(D)(N*1);C-12(M),N;A	N,N;A	H,(D)(N*1);C-16(M),H;A	H,H;A	K,(D)(H*1);L$65280,F;c	aa;A	K,F;r(D)(F*1);aa:C-24(M),F;A	F,F;A	64a,K;A	K,(D)(F*1);C-20(M),F;A	F,F;A$0,(D)(F*1);U	a3

TEXT ·Fn37299(SB),$80-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),E;A	96(D),H;A	E,M;u	H,E;G	E,$65536;AQ	a0;P Hp0(SB);U	cf;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
C-32(M),E;A	E,80(D);C-4(F),E;G	E,$-3;AC	a5;G	F,$3;c	a1;Z	F,F;U	a2;a1:B D,(g);A K,8a;P ·gcasmFwdFn16150(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a7
A	l0+8(FP),K
A	D,F
B	m+0(FP),D
a2:A	F,52a;B D,(g);A K,8a;P ·gcasmFwdFn16150(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a7;A	D,56a;B	F,D
A	l0+8(FP),K
B D,(g);A K,8a;P ·gcasmFwdFn16150(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a7;B	32(F),H;L	D,D;R	a3;A$-1,M;U	ai;a3:A	D,N;Q(N)(H*1),N;L	N,N;R	a4;Z	M,M;U	ai;a4:A	D,E;Z	K,K;U	a9;a5:A$12,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn16139(SB)
B	m+0(FP),E
G	40(E),$0;R	a7
A	l0+8(FP),D
L	D,D;c	a6;B	32(E),F;W$8,D;A$12,(F)(D*1);a6:W$32,80(E)
l
a7:
l
a8:A	I,D;A	T,K;a9:f	R8B,T;C	1(D),I;L	T,T;AQ	ab;A	I,T;d	H,T;f(T),T;G	T,$-65;AI	ag;A	N,T;q$224,N;C	2(D),I;G	N,$224;R	ab;A	I,N;d	H,N;f(N),N;G	N,$-65;AI	af;A	T,N;q$240,T;G	T,$240;R	aa;q$248,N;G	N,$240;R	ad;C	3(D),N;d	H,N;f(N),N;G	N,$-65;AI	ac;C	4(D),I;U	ab;aa:C	3(D),I;ab:A	I,N;Q(N)(H*1),N;C	1(K),T;L	N,N;R	a8;U	ae;ac:A$-1,M;U	ah;ad:A$-1,M;U	ah;ae:L	T,T;A$0,M;AW	T,M;U	ah;af:A$-1,M;U	ah;ag:A$-1,M;ah:A	E,D;ai:A	56a,K;L	K,K;R	aj;A$-1,N;U	av;aj:A	K,N;Q(N)(H*1),N;L	N,N;R	ak;Z	N,N;U	av;ak:A	K,E;Z	T,T;U	am;al:A	O,K;am:f	R8B,I;C	1(K),O;L	I,I;AQ	ao;A	O,I;d	H,I;f(I),I;G	I,$-65;AI	at;A	N,I;q$224,N;C	2(K),O;G	N,$224;R	ao;A	O,N;d	H,N;f(N),N;G	N,$-65;AI	as;A	I,N;q$240,I;G	I,$240;R	an;q$248,N;G	N,$240;R	aq;C	3(K),N;d	H,N;f(N),N;G	N,$-65;AI	ap;C	4(K),O;U	ao;an:C	3(K),O;ao:A	O,N;Q(N)(H*1),N;r	T;L	N,N;R	al;U	ar;ap:A$-1,N;U	au;aq:A$-1,N;U	au;ar:L	T,T;A$0,N;AW	T,N;U	au;as:A$-1,N;U	au;at:A$-1,N;au:A	E,K;av:A	D,48a;A	M,T;AB	N,M;L	M,M;Ah	b0;G	N,T;c	az;AE	ay;A	52a,E;G	E,$8504015;R	aw;A$1,M;U	bn;aw:L	E,E;R	ax;Z	M,M;U	bn;ax:A	E,M;A$8504015,I;U	bl;ay:A	D,K;B	F,D;A	N,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15598(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a7;U	bd;az:A	D,K;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn16176(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a7
A	l0+8(FP),K
A	D,E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn16145(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),H;d	·_consts+1264(SB),H;J(H),H;B	64(D),M;k	M,H;AC	bc;B	56(D),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty5(SB),K;k	N,K;R	bb;B(E),F;A	56a,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),H;d	·_consts+1264(SB),H;J(H),H;B	64(D),M;k	M,H;AC	ba;B	56(D),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty5(SB),K;k	N,K;R	b9;B(E),F;A	52a,K;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;R	a7;B	F,E;U	a6;b0:B	·_consts+1776(SB),N;B	·_consts+1784(SB),T;d	H,T;J(T),T;B	64(F),I;A(H)(N*1),H;k	I,T;AC	b8;B	56(F),N;y$4,T;B(T)(N*1),I;B	8(T)(N*1),E;B	Ty10(SB),N;k	I,N;R	b7;B(E),N;B	F,D;A	H,K;A$9793055,F;Z	M,M;j$-24;P	N;j$24
B	m+0(FP),D
G	40(D),$0;R	a7;A$9844351,K;B D,(g);A K,8a;P ·gcasmFwdFn16175(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a7
A	l0+8(FP),K
A	D,E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn16145(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),H;d	·_consts+1264(SB),H;J(H),H;B	64(D),M;k	M,H;AC	b6;B	56(D),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty5(SB),K;k	N,K;R	b5;B(E),F;A	48a,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),H;d	·_consts+1264(SB),H;J(H),H;B	64(D),M;k	M,H;AC	b4;B	56(D),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty5(SB),K;k	N,K;R	b3;B(E),F;A	56a,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),H;d	·_consts+1264(SB),H;J(H),H;B	64(D),M;k	M,H;AC	b2;B	56(D),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty5(SB),K;k	N,K;R	b1;B(E),F;A	52a,K;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;R	a7;B	F,E;U	a6;b1:B	N,D;B	Ty1(SB),F;P	Tsig(SB);b2:P	Tbnd(SB);b3:B	N,D;B	Ty1(SB),F;P	Tsig(SB);b4:P	Tbnd(SB);b5:B	N,D;B	Ty1(SB),F;P	Tsig(SB);b6:P	Tbnd(SB);b7:B	I,D;B	N,K;B	Ty1(SB),F;P	Tsig(SB);b8:P	Tbnd(SB);b9:B	N,D;B	Ty1(SB),F;P	Tsig(SB);ba:P	Tbnd(SB);bb:B	N,D;B	Ty1(SB),F;P	Tsig(SB);bc:P	Tbnd(SB);bd:A	D,K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn16176(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a7
A	l0+8(FP),K
A	D,E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn16145(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),H;d	·_consts+1264(SB),H;J(H),H;B	64(D),M;k	M,H;AC	bj;B	56(D),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty5(SB),K;k	N,K;R	bi;B(E),F;A	48a,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),H;d	·_consts+1264(SB),H;J(H),H;B	64(D),M;k	M,H;AC	bh;B	56(D),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty5(SB),K;k	N,K;R	bg;B(E),F;A	56a,K;j$-24;P	F;j$24
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),H;d	·_consts+1264(SB),H;J(H),H;B	64(D),M;k	M,H;AC	bf;B	56(D),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty5(SB),K;k	N,K;R	be;B(E),F;A	52a,K;j$-24;P	F;j$24
B	m+0(FP),F
G	40(F),$0;R	a7;B	F,E;U	a6;be:B	N,D;B	Ty1(SB),F;P	Tsig(SB);bf:P	Tbnd(SB);bg:B	N,D;B	Ty1(SB),F;P	Tsig(SB);bh:P	Tbnd(SB);bi:B	N,D;B	Ty1(SB),F;P	Tsig(SB);bj:P	Tbnd(SB);bk:r	E;r	I;bl:A	E,O;Q(O)(H*1),O;A	I,S;Q(S)(H*1),S;G	S,O;R	bm;L	O,O;R	bk;A	M,E;A$1,M;U	bn;bm:A	M,E;Z	M,M;bn:L	M,M;R	bq;G	E,$8657867;R	bo;A$1,M;U	bu;bo:L	E,E;R	bp;Z	M,M;U	bu;bp:A	E,M;A$8657867,I;U	bs;bq:u	T,N;B	F,D;A	N,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15598(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a7;A	D,K;A	48a,F;B	E,D;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15592(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a7;U	bd;br:r	E;r	I;bs:A	E,O;Q(O)(H*1),O;A	I,S;Q(S)(H*1),S;G	S,O;R	bt;L	O,O;R	br;A	M,E;A$1,M;U	bu;bt:A	M,E;Z	M,M;bu:L	M,M;R	bx;L	K,K;c	bw;L	T,T;AO	bv;A	K,M;U	c9;bv:Z	H,H;U	c7;bw:Z	H,H;U	c7;bx:A	T,68a;u	T,N;A	N,D;A$2,K;A D,(g);A K,4a;P Hp205(SB);J 8a,D;A	D,60a;A	56a,K;A	D,F
B	m+0(FP),D
B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15598(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a7;A	D,K;B	F,D;A	48a,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15592(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a7;A	60a,H;A	68a,M;W	M,H;A	56a,M;L	M,M;c	bz;L	H,H;AO	by;B	32(E),N;A	M,F;U	c2;by:Z	F,F;U	c0;bz:Z	F,F;c0:W	M,F;A	D,K;B	E,D;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15592(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a7;U	bd;c1:AD	H;c2:A	M,T;Q(T)(N*1),T;L	T,T;c	c6;f	R9B,I;r	M;L	I,I;AQ	c5;AK$6,T;AH	c5;U	c4;c3:W	T,T;c4:A	M,I;Q(I)(N*1),I;L	I,I;c	c5;r	M;AK$5,T;AE	c3;c5:G	H,$1;AI	c1;c6:u	F,M;L	M,M;A$0,H;AW	M,H;A	F,M;A	H,F;U	c0;c7:A	H,64a;A	D,K;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn15578(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a7;A	56a,E;A	64a,H;W	H,E;A	D,K;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15592(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a7;U	bd;c8:AD	T;A	O,K;c9:A	K,N;Q(N)(H*1),N;L	N,N;c	cd;f	R8B,I;C	1(K),O;L	I,I;AQ	cc;AK$6,N;AH	cc;U	cb;ca:W	N,N;A	I,O;cb:A	O,I;Q(I)(H*1),I;L	I,I;c	cc;C	1(O),I;AK$5,N;AE	ca;A	I,O;cc:G	T,$1;AI	c8;U	ce;cd:u	M,K;L	K,K;A$0,H;AW	K,H;U	c7;ce:A	O,K;U	cd;cf:U	cf

TEXT ·Fn37466(SB),$80-36
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
A	80(D),E;A	96(D),T;A	E,I;u	T,E;G	E,$65536;AQ	a0;P Hp0(SB);U	ao;a0:C-32(I),E;B	32(D),T;A	E,80(D);L	F,F;R	a2;G	K,$-8;c	a1;C	8(K),F;C	12(K),E;A$0,(T)(E*1);A	F,F;A$18,(T)(F*1);a1:Z	F,F;U	aj;a2:G	M,$-3;AC	a3;A$26754544,E;U	a8;a3:s	M,E;G	E,$8;R	a4;A$26754544,E;U	a8;a4:G	E,$12;R	a5;A$26754556,E;U	a8;a5:G	E,$13;c	ah;G	E,$14;R	a6;A$26754568,E;U	a8;a6:G	E,$93;R	a7;A$26754592,E;U	a8;a7:G	E,$95;R	ah;A$26754580,E;a8:L	H,H;c	a9;A$4,I;U	aa;a9:A$8,I;aa:W	I,E;A	E,E;A(E)(T*1),E;L	E,E;c	ah
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	E,60a;C	4(K),F;A(F)(T*1),F;A	F,56a;A$8240,K;B D,(g);A K,8a;P ·gcasmFwdFn38022(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;L	D,D;c	af
A	l2+16(FP),H
G	H,$-3;As	R8B;A$8,T;A	H,I;BD	T,H;C	8(D),T;A$0,(E)(T*1);A	D,O;B$0,(E)(O*1);B	·_consts+1792(SB),O;W	D,O;A	60a,S;A	S,(E)(O*1);C	20(D),O;A	I,(E)(O*1);C	16(D),I
A	l3+20(FP),O
v	R11B,(E)(I*1);C	15(D),I;v$0,(E)(I*1);C	12(D),I;AP$0,(E)(I*1);Q	R8B,N;q	O,N;C	14(D),I;v	R8B,(E)(I*1);A	56a,N;AJ$2,N;q$1,N;C	17(D),I;v	R8B,(E)(I*1);C	4(S),N;d	E,N;J(N),N;B	64(F),I;k	I,N;AC	an;B	56(F),I;y$4,N;B(N)(I*1),O;B	8(N)(I*1),E;B	Ty2(SB),K;k	O,K;R	am;A	D,64a;A	T,68a;B(E),N;s	H,K;A	D,M;B	F,D
A	l4+24(FP),F
j$-32;P	N;j$32
B	m+0(FP),H
G	40(H),$0;R	ab;B	32(H),E;B	·_consts+1800(SB),N;A	64a,T;W	T,N;A	D,(E)(N*1);L	D,D;c	ae;B	H,D
A	l0+8(FP),K
A	l1+12(FP),F
A$23636,M;A	T,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn37486(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ab;L	D,D;R	ad;B	32(E),H;B	·_consts+1800(SB),M;A	64a,N;W	N,M;B	·_consts+1792(SB),T;W	N,T;A(T)(H*1),T;W$8,T;d	H,T;J(T),T;B	64(E),I;A(M)(H*1),K;k	I,T;AC	al;B	56(E),H;y$4,T;B(T)(H*1),D;B	8(T)(H*1),H;B	Ty5(SB),M;k	D,M;R	ak;B(H),F;B	E,D;B	H,E;j$-32;P	F;j$32
B	m+0(FP),D
G	40(D),$0;c	ac;ab:Z	D,D
A D,r0+32(FP)
l
ac:B	32(D),F;A	68a,E;A(E)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	68a,E;A$0,(F)(E*1);A	64a,K;B D,(g);A K,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
Z	D,D;ad:A	D,F;B	E,D;U	aj;ae:A	68a,F;A(F)(E*1),K;B	H,D;B D,(g);A K,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	68a,E;A$0,(F)(E*1);A	64a,K;B D,(g);A K,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),E;af:
A	l0+8(FP),K
G	K,$-8;c	ag;C	8(K),H;W$12,K;A$0,(E)(K*1);A	H,K;A$14,(E)(K*1);ag:B	F,D;Z	F,F;U	aj;ah:G	K,$-8;c	ai;C	8(K),F;C	12(K),E;A$0,(T)(E*1);A	F,F;A$16,(T)(F*1);ai:Z	F,F;aj:W$32,80(D);A	F,D
A D,r0+32(FP)
l
ak:B	M,K;B	Ty1(SB),F;P	Tsig(SB);al:P	Tbnd(SB);am:B	O,D;B	Ty1(SB),F;P	Tsig(SB);an:P	Tbnd(SB);ao:U	ao

TEXT ·Fn37894(SB),$0-40
X
B m+0(FP),D
n l0+8(FP),X0
n l1+16(FP),X1
J l2+24(FP),K
B	X0,D;B$9223372002495037440,F;Am	D,F;B$4604249089280835585,E;k	E,F;AC	a0;A$0,D;U	a2;a0:Af	D,D;AQ	a1;B	X1,H;BTCQ$63,H;B	H,X1;Af	D,D;a1:SETGE	SIB;BTRQ$63,D;B	D,X2;n	·gcf64_3fe921fb54442d18(SB),X0;Aw	X2,X0;n	·gcf64_3c81a62633145c07(SB),X2;Aw	X1,X2;AY	X2,X0;Q	SIB,D;k	E,F;AV	X1,X1;a2:Ac	X0,X2;AZ	X0,X0;Ac	X2,X3;AZ	X0,X2;Ac	X0,X4;AZ	X0,X0;n	·gcf64_3fd5555555555563(SB),X5;AZ	X2,X5;n	·gcf64_bef375cbdb605373(SB),X6;AZ	X0,X6;n	·gcf64_3f147e88a03792a6(SB),X7;AY	X6,X7;AZ	X0,X7;n	·gcf64_3f4344d8f2f26501(SB),X6;AY	X7,X6;AZ	X0,X6;n	·gcf64_3f6d6d22c9560328(SB),X7;AY	X6,X7;AZ	X0,X7;n	·gcf64_3f9664f48406d637(SB),X6;AY	X7,X6;AZ	X0,X6;n	·gcf64_3fc111111110fe7a(SB),X7;AY	X6,X7;n	·gcf64_3efb2a7074bf7ad4(SB),X6;AZ	X0,X6;n	·gcf64_3f12b80f32f0a7e9(SB),X8;AY	X6,X8;AZ	X0,X8;n	·gcf64_3f3026f71a8d1068(SB),X6;AY	X8,X6;AZ	X0,X6;n	·gcf64_3f57dbc8fee08315(SB),X8;AY	X6,X8;AZ	X0,X8;n	·gcf64_3f8226e3e96e8493(SB),X6;AY	X8,X6;AZ	X0,X6;n	·gcf64_3faba1ba1bb341fe(SB),X8;AY	X6,X8;AZ	X4,X8;AY	X8,X7;AZ	X7,X2;AY	X1,X2;AZ	X2,X4;AY	X4,X1;AY	X1,X5;Ac	X3,X1;AY	X5,X3;AC	a4;L	K,K;c	a3;n	·gcf64_bff0000000000000(SB),X2;Aq	X3,X2;B	X2,D;B$-4294967296,F;Am	F,D;B	D,X4;B	X3,D;Am	F,D;B	D,X3;Ac	X3,X6;Aw	X1,X6;Aw	X6,X5;AZ	X4,X5;AZ	X4,X3;n	·gcf64_3ff0000000000000(SB),X1;AY	X1,X3;AY	X5,X3;AZ	X2,X3;AY	X4,X3;a3:Ac	X3,X0
n X0,r0+32(FP)
l
a4:C(K)(K*1),F;C-1(F),F;At	F;AV	X2,X2;BC	F,X2;Ac	X3,X4;AZ	X3,X3;AY	X2,X4;Aq	X4,X3;Aw	X3,X5;AY	X5,X1;AY	X1,X1;Aw	X1,X2;L	D,D;R	a5;B	X2,D;BTCQ$63,D;B	D,X2;a5:Ac	X2,X0
n X0,r0+32(FP)
l

TEXT ·Fn4183(SB),$64-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,T;u	N,H;B	32(D),N;G	H,$65536;Ah	a0;C-32(T),H;A	H,80(D);G	M,F;c	a2
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,l2+16(FP)
U	a4;a0:P Hp0(SB);a1:Ak	D,D;U	a1;a2:W$32,80(D);A	F,D
A D,r0+24(FP)
l
a3:A	H,F;a4:A	F,48a;A	F,H;Q(N)(H*1),H;L	H,H;c	a5;G	H,$62;R	a6;U	a7;a5:C	128(K),H;Q(H)(N*1),H;G	H,$1;c	ad;C	44(K),E;A(N)(E*1),K;A$45,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn3912(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),N;A	48a,F
A	l0+8(FP),K
A	l2+16(FP),M
a6:C	1(F),H;G	M,H;R	a3;U	ac;a7:A	K,H;A$3087,(N)(H*1);C	120(K),H;Q(N)(H*1),H;AK$4,H;AE	a8;B D,(g);A K,8a;P ·gcasmFwdFn4163(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),N;A	48a,F
A	l0+8(FP),K
A	l2+16(FP),M
a8:C	32(K),H;A	H,52a;A(N)(H*1),T;C	44(T),I;Q(N)(I*1),I;AK$0,I;AH	a9;B D,(g);A K,8a;P ·gcasmFwdFn4164(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),N;A	52a,H;A(H)(N*1),T;A	48a,F
A	l0+8(FP),K
A	l2+16(FP),M
a9:C	12(K),I;C	8(K),O;d	N,O;J(O),O;B	64(D),S;A(N)(I*1),N;k	S,O;AC	an;B	56(D),I;y$4,O;B(O)(I*1),S;B	8(O)(I*1),E;B	Ty2(SB),I;k	S,I;R	am;B(E),H;A	T,F;A	N,M;j$-24;P	H;j$24
B	m+0(FP),H
G	40(H),$0;R	ag;B	32(H),F;A	52a,E;A	D,(F)(E*1);L	D,D;R	ab
A	l0+8(FP),E
W$124,E;A(E)(F*1),K;L	K,K;R	aa;A$1,(F)(E*1);B	H,D
A	l2+16(FP),F
U	a2;aa:B	H,D
A	l2+16(FP),F
U	a2;ab:C	40(D),E;B$0,(F)(E*1);C	32(D),E;B$0,(F)(E*1);C	24(D),E;B$0,(F)(E*1);C	16(D),E;B$0,(F)(E*1);C	8(D),E;B$0,(F)(E*1);A	D,E;B$0,(F)(E*1)
A	l0+8(FP),E
C	64(E),K;A(K)(F*1),K;W$68,E;A	K,(F)(E*1);A	48a,F;r	F;B	H,D;U	a2;ac:A	H,F;U	a2;ad:C	120(K),H;Q(N)(H*1),H;AK$4,H;AE	ae;B D,(g);A K,8a;P ·gcasmFwdFn4163(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),N
A	l0+8(FP),K
A	l2+16(FP),M
ae:C	32(K),H;A	H,52a;A(N)(H*1),T;C	44(T),I;Q(N)(I*1),I;AK$0,I;AH	af;B D,(g);A K,8a;P ·gcasmFwdFn4164(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),N;A	52a,H;A(H)(N*1),T
A	l0+8(FP),K
A	l2+16(FP),M
af:C	12(K),I;C	8(K),O;d	N,O;J(O),O;B	64(D),S;A(N)(I*1),N;k	S,O;AC	al;B	56(D),I;y$4,O;B(O)(I*1),S;B	8(O)(I*1),E;B	Ty2(SB),I;k	S,I;R	ak;B(E),H;A	T,F;A	N,M;j$-24;P	H;j$24
B	m+0(FP),H
G	40(H),$0;c	ah;ag:Z	D,D
A D,r0+24(FP)
l
ah:B	32(H),F;A	52a,E;A	D,(F)(E*1);L	D,D;R	aj
A	l0+8(FP),E
W$124,E;A(E)(F*1),K;L	K,K;R	ai;A$1,(F)(E*1);B	H,D
A	l2+16(FP),F
U	a2;ai:B	H,D
A	l2+16(FP),F
U	a2;aj:C	40(D),E;B$0,(F)(E*1);C	32(D),E;B$0,(F)(E*1);C	24(D),E;B$0,(F)(E*1);C	16(D),E;B$0,(F)(E*1);C	8(D),E;B$0,(F)(E*1);A	D,E;B$0,(F)(E*1)
A	l0+8(FP),E
C	64(E),K;A(K)(F*1),K;W$68,E;A	K,(F)(E*1);B	H,D
A	l2+16(FP),F
U	a2;ak:B	S,D;B	I,K;B	Ty1(SB),F;P	Tsig(SB);al:P	Tbnd(SB);am:B	S,D;B	I,K;B	Ty1(SB),F;P	Tsig(SB);an:P	Tbnd(SB);Ak	D,D

TEXT ·Fn4230(SB),$88-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
Av	AL,(D);G	M,F;c	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,l2+16(FP)
B	32(D),E;U	a2;a0:A	F,D
A D,r0+24(FP)
l
a1:A	H,F;a2:A	F,52a;A	F,H;Q(H)(E*1),N;G	N,$13;AI	a3;L	N,N;c	a5;C-9(N),H;G	H,$1;AC	a4;G	N,$12;AQ	a4;U	af;a3:G	N,$47;AI	a8;G	N,$32;R	a7;a4:C	1(F),H;G	M,H;R	a1;U	a6;a5:C	128(K),H;Q(H)(E*1),H;G	H,$1;R	af;A	K,K;A$3159,(E)(K*1);A	F,D
A D,r0+24(FP)
l
a6:A	M,D
A D,r0+24(FP)
l
a7:G	N,$47;c	ae;U	af;a8:G	N,$61;R	ad;B	H,72a;C	120(K),N;Q(E)(N*1),N;AK$4,N;AE	a9;B D,(g);A K,8a;P ·gcasmFwdFn4163(SB)
B	m+0(FP),D
G	40(D),$0;R	ah;B	32(D),E
A	l0+8(FP),K
a9:C	32(K),H;A	H,68a;A(E)(H*1),H;C	40(K),M;A(E)(M*1),F;A	H,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn4150(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ah;B	32(E),H;L	D,D;c	ac
A	l0+8(FP),N
C	64(N),T;A(T)(H*1),K;C	68(N),I;A	K,(H)(I*1);A	68a,O;A(O)(H*1),O;W$28,O;A(O)(H*1),O;A	52a,F;A	F,(H)(O*1);C	72(N),O;A(O)(H*1),S;C	1(K),V;G	S,V;AH	aa;A	T,68a;A	I,64a;A	O,60a;u	K,S;A	S,56a;C	4097(S),F;B	E,D;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn4328(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ah;B	32(E),H;A	68a,N;A	D,(H)(N*1);L	D,D;c	ab;A	64a,N;A	D,(H)(N*1);A	56a,T;C(T)(D*1),T;C	4097(T),T;A	60a,I;A	T,(H)(I*1);A	52a,F;A	N,I;A	D,K
A	l0+8(FP),N
aa:B	72a,T;Q(H)(T*1),T;A	K,O;v	R9B,(H)(O*1);C	1(K),T;A	T,(H)(I*1);W$44,N;A(N)(H*1),K;B	E,D;A$44,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn3912(SB)
B	m+0(FP),E
G	40(E),$0;R	ah;B	32(E),F
A	l0+8(FP),E
A	E,E;A$3158,(F)(E*1);A	52a,D;r	D
A D,r0+24(FP)
l
ab:
A	l0+8(FP),F
W$124,F;A$2,(H)(F*1)
A	l2+16(FP),D
A D,r0+24(FP)
l
ac:
A	l0+8(FP),F
W$124,F;A$2,(H)(F*1)
A	l2+16(FP),D
A D,r0+24(FP)
l
ad:G	N,$62;R	af;ae:A	K,K;A$3159,(E)(K*1);A	F,D
A D,r0+24(FP)
l
af:C	120(K),H;Q(E)(H*1),H;AK$4,H;AE	ag;B D,(g);A K,8a;P ·gcasmFwdFn4163(SB)
B	m+0(FP),D
G	40(D),$0;R	ah;B	32(D),E
A	l0+8(FP),K
ag:C	32(K),H;A	H,68a;A(E)(H*1),H;C	40(K),M;A(E)(M*1),F;A	H,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn4150(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;c	ai;ah:Z	D,D
A D,r0+24(FP)
l
ai:B	32(E),F;L	D,D;R	aj
A	l0+8(FP),E
W$124,E;A$2,(F)(E*1)
A	l2+16(FP),D
A D,r0+24(FP)
l
aj:
A	l0+8(FP),E
A	E,K;A$3158,(F)(K*1);C	64(E),K;A(K)(F*1),K;W$68,E;A	K,(F)(E*1);A	68a,E;A(E)(F*1),E;W$28,E;A(E)(F*1),E;A	52a,D;A	D,(F)(E*1)
A D,r0+24(FP)
l

TEXT ·Fn4363(SB),$96-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),E;A	K,N;A	F,T;A(T)(E*1),I;A(N)(E*1),O;L	I,I;c	a7;B	T,80a;L	O,O;R	a1;G	I,$2;Ad	a0;C	4(F),K;A	M,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),E;B	80a,T;a0:A$0,(E)(T*1);Z	D,D
A D,r0+24(FP)
l
a1:G	I,$2;Ad	a7;G	O,$2;Ad	a6;A	O,(E)(T*1);C	4(K),N;A(E)(N*1),T;C	4(F),I;L	T,T;c	a5;A	I,O;B	O,80a;A(O)(E*1),S;L	S,S;c	a4;C	8(F),H;A(E)(H*1),H;C	8(K),V;A(E)(V*1),E;G	H,E;AE	a3;G	E,$-1;c	a2;C	1(E),M;A	S,K;A	T,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);a2:Z	D,D
A D,r0+24(FP)
l
a3:A	I,64a;A	N,68a;A	I,K;A	M,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E;A	68a,N;A(E)(N*1),T
A	l0+8(FP),K
A	l2+16(FP),M
A	64a,I;a4:C	8(K),N;A(E)(N*1),H;A	I,K;A	M,F;A	T,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn3789(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),F;B	80a,E;A(E)(F*1),F;L	F,F;A$2,D;A$0,F;AM	F,D
A D,r0+24(FP)
l
a5:B(E)(N*1),F;A	I,K;B	F,(E)(K*1);Z	D,D
A D,r0+24(FP)
l
a6:
A	F,l1+12(FP)
B	N,72a;C	4(F),K;A	M,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E;B	72a,N;A(N)(E*1),O
A	l1+12(FP),F
A	l0+8(FP),K
A	l2+16(FP),M
B	80a,T;a7:A	O,(E)(T*1);A(E)(N*1),N;L	N,N;c	ae;G	N,$5;c	ae;G	N,$2;Ad	ad;C	4(K),N;A(E)(N*1),T;C	4(F),I;L	T,T;c	ac;A	I,O;B	O,80a;A(E)(O*1),S;L	S,S;c	a9;C	8(F),H;A(E)(H*1),H;C	8(K),V;A(E)(V*1),E;G	H,E;AE	a8;G	E,$-1;c	ae;C	1(E),M;A	S,K;A	T,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);Z	D,D
A D,r0+24(FP)
l
a8:A	I,60a;A	N,68a;A	I,K;A	M,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E;A	68a,N;A(E)(N*1),T
A	l0+8(FP),K
A	l2+16(FP),M
A	60a,I;a9:C	8(K),N;A(E)(N*1),H;A	I,K;A	M,F;A	T,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn3789(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;c	ab;aa:Z	D,D
A D,r0+24(FP)
l
ab:B	32(E),F;B	80a,E;A(E)(F*1),F;L	F,F;A$2,D;A$0,F;AM	F,D
A D,r0+24(FP)
l
ac:B(E)(N*1),F;A	I,K;B	F,(E)(K*1);Z	D,D
A D,r0+24(FP)
l
ad:G	N,$4;c	af;W$4,K;A(E)(K*1),K;W$4,F;A	K,(E)(F*1);ae:Z	D,D
A D,r0+24(FP)
l
af:C	12(K),H;B(E)(H*1),H;C	12(F),M;B	H,(E)(M*1);W$4,K;B(E)(K*1),K;W$4,F;B	K,(E)(F*1);Z	D,D
A D,r0+24(FP)
l

TEXT ·Fn4406(SB),$112-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,76a;C-16(M),I;A	I,80(D);C	28(K),I;A(I)(E*1),I;G	I,$2;AH	ad
A	F,l1+12(FP)
L	I,I;c	a4;C	56(K),I;Q(E)(I*1),I;W$48,K;G	I,$6;R	a0;A	K,I;A(E)(I*1),I;Z	O,O;U	a2;a0:G	I,$1;R	a1;Z	O,O;Z	I,I;U	a2;a1:G	I,$7;R	a6;A	K,O;A(E)(O*1),O;Z	I,I;a2:A	O,K;AB	I,O;L	O,O;c	a4;L	K,K;c	a7;C-4(M),F;W$-8,M;A$1,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn4407(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	af;G	D,$-1;c	a3;B	32(E),F;U	a9;a3:A	76a,H;U	ag;a4:B	·_consts+288(SB),F;B	·_consts+296(SB),K;A(E)(F*1),F;A	F,100a;A(E)(K*1),F;A	F,88a;B D,(g);P ·gcasmFwdFn13254(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	af;B	32(F),E
A	l1+12(FP),K
C	8(K),H;A$775,(E)(H*1);A	K,H;A	D,(E)(H*1);A	88a,H;L	H,H;R	a5;B	F,E;A	76a,H;U	ag;a5:A	100a,D;U	ai;a6:A	K,96a;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11520(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	af;L	D,D;c	ac;B	32(E),I;A	76a,M;B	I,E;A	D,I
B	m+0(FP),D
a7:C	16(I),O;A(O)(E*1),F;C	20(I),K;C-4(M),E;C-8(M),H;A	E,M;Z	N,N;A$1,T;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;P ·gcasmFwdFn4408(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	af;G	D,$-1;R	a8;A	76a,H;U	ag;a8:B	32(E),F;a9:A	76a,H;C-8(H),M;A(M)(F*1),M;L	M,M;c	ab;B	·_consts+288(SB),N;A(F)(N*1),K;L	K,K;c	aa;A	M,80a;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	af;B	32(F),D;B	F,E;A	76a,H;A	80a,M;B	D,F;aa:B	·_consts+296(SB),D;A	M,(F)(D*1);C-4(H),D;A(F)(D*1),D;B	·_consts+288(SB),K;A	D,(F)(K*1)
A	l1+12(FP),D
W$8,D;A$3,(F)(D*1);U	ag;ab:W$-4,H;A(F)(H*1),K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	af;A$1,K;A$8856889,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),E
G	40(E),$0;R	af;A	76a,H;U	ag;ac:B	E,D;A$9,F;A$1,E;A$27,K;A	96a,H;U	ae;ad:Z	K,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	af;A$1,F;Z	E,E;Z	K,K;Z	H,H;ae:Z	M,M;A	H,N;A	K,H;A	F,K;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	af;A	76a,H;U	ag;af:
l
ag:A	H,80(E)
l
ah:B	32(D),M;C-1(E),H;A	92a,N;W$4,N;B	D,F
A	l1+12(FP),K
A	N,D;B	M,E;ai:A	D,92a;A	H,84a;A	D,H;A(E)(H*1),H;W$4,H;A(H)(E*1),E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11571(SB)
B	m+0(FP),D
G	40(D),$0;R	af;A	84a,E;G	E,$1;R	ah;B	D,E;A	76a,H;U	ag

TEXT ·Fn4938(SB),$88-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),H;A	96(D),E;A	H,N;u	E,N;G	N,$65536;AQ	a0;P Hp0(SB);U	al;a0:
B	D,m+0(FP)
A	F,l1+12(FP)
A	H,56a;B	32(D),E;C-80(H),N;A	N,60a;A	N,80(D);C	28(K),N;A(N)(E*1),N;C	24(K),T;Q(T)(E*1),T;B	·_consts+304(SB),I;A(I)(E*1),I;C-28(H),O;A	I,(E)(O*1);C-32(H),I;C-4(H),O;A	O,(E)(I*1);C-24(H),I;C-5(H),O;A	O,(E)(I*1);W$-32,H;C	16(K),E;G	T,$8;A$0,F;AT	E,F;A	N,K;A$9140414,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn11539(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a8;G	D,$-1;R	a1;B	E,H;U	aa;a1:B	32(E),H;A	56a,M;C-4(M),N;A(N)(H*1),N;A(N)(H*1),N;C-8(N),T;A	T,T;A(T)(H*1),T;L	T,T;c	a7;C	8(T),I;A(H)(I*1),I;G	I,$1;AC	a6;A	T,T;A(T)(H*1),T;A(T)(H*1),I;L	I,I;c	a5;A	I,N;A(N)(H*1),K;C-5(M),N;C	864(K),I;A(I)(H*1),I;W$192,I;d	H,I;J(I),I;B	64(E),O;Q(N)(H*1),F;k	O,I;AC	ak;B	56(E),H;y$4,I;B(I)(H*1),D;B	8(I)(H*1),H;B	Ty4(SB),N;k	D,N;R	aj;B	T,72a;B(H),M;B	E,D;B	H,E;j$-32;P	M;j$32
B	m+0(FP),H
G	40(H),$0;R	a8;B	32(H),M;L	D,D;c	a4;B	·_consts+312(SB),N;Q(N)(M*1),N;AK$0,N;AH	a3;B	72a,N;A(M)(N*1),T;A(T)(M*1),K;C	864(K),T;A(T)(M*1),T;W$68,T;d	T,M;J(M),M;B	64(H),T;k	T,M;AC	ai;B	56(H),T;y$4,M;B(M)(T*1),D;B	8(M)(T*1),E;B	Ty3(SB),M;k	D,M;R	ah;B(E),F;B	H,D;j$-32;P	F;j$32
B	m+0(FP),F
G	40(F),$0;R	a8;B	32(F),H;L	D,D;R	a2;B	H,M;B	F,H;U	a3;a2:B	72a,M;A(H)(M*1),N;A(N)(H*1),K;C	864(K),N;A(N)(H*1),N;W$76,N;d	N,H;J(H),H;B	64(F),N;k	N,H;AC	ag;B	56(F),N;y$4,H;B(H)(N*1),D;B	8(H)(N*1),E;B	Ty3(SB),H;k	D,H;R	af;B(E),H;B	F,D;j$-32;P	H;j$32
B	m+0(FP),F
G	40(F),$0;R	a8;B	32(F),H;B	72a,M;A(H)(M*1),N;A(N)(H*1),K;C	864(K),N;A(N)(H*1),N;W$68,N;d	N,H;J(H),H;B	64(F),N;k	N,H;AC	ae;B	56(F),N;y$4,H;B(H)(N*1),T;B	8(H)(N*1),E;B	Ty3(SB),H;k	T,H;R	ad;A	D,68a;B(E),H;B	F,D;j$-32;P	H;j$32
B	m+0(FP),F
G	40(F),$0;R	a8;B	32(F),H;B	72a,M;A(H)(M*1),M;A(M)(H*1),K;C	864(K),M;A(M)(H*1),M;W$72,M;d	M,H;J(H),H;B	64(F),M;k	M,H;AC	ac;B	56(F),M;y$4,H;B(H)(M*1),N;B	8(H)(M*1),E;B	Ty3(SB),H;k	N,H;R	ab;A	D,64a;B(E),H;B	F,D;j$-32;P	H;j$32
B	m+0(FP),F
G	40(F),$0;R	a8;A	68a,K;A	D,M;B	F,D;A	64a,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn5089(SB)
B	m+0(FP),E
G	40(E),$0;R	a8;B	32(E),M;B	E,H;a3:
A	l1+12(FP),D
W$8,D;A$2,(M)(D*1);U	aa;a4:
A	l1+12(FP),D
W$8,D;A$3,(M)(D*1);U	aa;a5:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;C-48(M),T;A	N,(H)(T*1);W$-48,M;B	E,D;Z	K,K;A$9022407,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	a8;B	E,H;U	aa;a6:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;C-64(M),T;A	N,(H)(T*1);W$-64,M;B	E,D;Z	K,K;A$9022407,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	a8;B	E,H;U	aa;a7:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;A	60a,M;A	M,T;A	N,(H)(T*1);B	E,D;Z	K,K;A$9048228,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;c	a9;a8:
l
a9:B	E,H;aa:A	56a,D;A	D,80(H)
l
ab:B	N,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	T,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);ae:P	Tbnd(SB);af:B	H,K;B	Ty1(SB),F;P	Tsig(SB);ag:P	Tbnd(SB);ah:B	M,K;B	Ty1(SB),F;P	Tsig(SB);ai:P	Tbnd(SB);aj:B	N,K;B	Ty1(SB),F;P	Tsig(SB);ak:P	Tbnd(SB);al:U	al

TEXT ·Fn5274(SB),$24-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
Av	AL,(D);L	F,F;c	a0;A	80(D),E;AF$5,F;B	32(D),D;C-32(E),H;W	K,F;A	F,4a;C	32(K),M;U	a2;a0:
l
a1:W$32,M;a2:A	K,N;A(N)(D*1),T;C	8(T),I;A(I)(D*1),I;L	I,I;c	a6;C	16(T),O;Q(D)(O*1),O;AK$3,O;AH	a6;A	I,O;Q(O)(D*1),O;G	O,$2;R	a6;A	M,O;U	a4;a3:W$32,M;a4:G	M,F;AH	a5;A	M,S;A(S)(D*1),S;G	S,I;R	a3;U	ad;a5:A	O,M;a6:C	312(T),I;A(I)(D*1),I;L	I,I;c	ae;C	16(T),O;Q(D)(O*1),O;AK$3,O;AH	ae;W$328,T;A(T)(D*1),T;Z	O,O;a7:C(T)(O*4),S;A	S,S;A(S)(D*1),S;A	S,V;Q(V)(D*1),V;G	V,$2;R	ab;A	M,V;U	a9;a8:W$32,M;a9:G	M,F;AH	aa;A	M,Y;A(Y)(D*1),Y;G	Y,S;R	a8;U	ac;aa:A	V,M;ab:r	O;G	I,O;R	a7;U	ae;ac:A	V,O;ad:A	K,8a;A	O,12a;C	24(K),T;B(T)(D*1),I;C	24(M),S;B(S)(D*1),V;B	V,(D)(T*1);C	16(K),T;B(T)(D*1),V;C	8(M),Y;C	8(K),F;A	M,K;W$16,M;B(M)(D*1),O;B	O,(D)(T*1);B(F)(D*1),T;B(Y)(D*1),O;B	O,(D)(F*1);B(N)(D*1),O;B(K)(D*1),F;B	F,(D)(N*1);B	I,(D)(S*1);B	V,(D)(M*1);B	T,(D)(Y*1);B	O,(D)(K*1);C-8(E),N;B	I,(D)(N*1);C-16(E),N;B	V,(D)(N*1);C-24(E),N;B	T,(D)(N*1);A	H,N;B	O,(D)(N*1);A	4a,F;A	8a,K;A	12a,M;U	a2;ae:W$32,K;G	K,F;AE	a1;U	a0

TEXT ·Fn5314(SB),$200-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),H;A	96(D),M;A	H,N;u	M,H;G	H,$65536;AQ	a0;P Hp0(SB);U	b8;a0:B	32(D),H;C-16(N),M;A	M,80(D);d	·_consts+320(SB),H;J(H),H;B	64(D),T;k	T,H;AC	b7;B	56(D),T;y$4,H;B(T)(H*1),I;B	8(T)(H*1),E;B	Ty4(SB),H;k	I,H;R	b6
B	D,m+0(FP)
A	N,156a;A	M,128a;B(E),H;j$-48;P	H;j$48
B	m+0(FP),H
G	40(H),$0;R	a3;L	D,D;c	a4;B	32(H),E;C	104(D),O;A(O)(E*1),F;L	F,F;c	a4;A	D,124a;A	O,152a;B	·_consts+328(SB),S;A(E)(S*1),S;L	S,S;c	al;C	16(F),V;A(V)(E*1),Y;W$16,S;A(S)(E*1),S;G	S,Y;Ad	a4;A	F,132a;A	V,148a;C	8(F),S;A	S,144a;B(S)(E*1),Y;Af	Y,Y;R	a1;B	H,D;A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),E;A	144a,F;B(F)(E*1),Y;A	124a,D;A	132a,F
B	m+0(FP),H
A	152a,O;A	144a,S;A	148a,V;a1:B	·_consts+336(SB),K;A(K)(E*1),K;B	·_consts+344(SB),M;A(M)(E*1),M;AB	Y,M;C(K)(M*4),M;A	M,M;A(M)(E*1),M;G	M,$-1;R	a2;Z	M,M;U	a9;a2:C(K)(M*1),N;C	24(N),N;A	N,N;A(N)(E*1),N;W	K,M;G	N,F;c	a9;A	K,100a;B	Y,176a;U	a5;a3:Z	D,D
A D,r0+16(FP)
l
a4:A	156a,F;A	F,80(H)
A D,r0+16(FP)
l
a5:C	16(M),T;B(E)(T*1),T;k	T,Y;R	a6;L	N,N;c	a6;C	16(N),T;A(E)(T*1),T;A(E)(V*1),I;G	I,T;R	a6;A	M,116a;C	20(N),K;W$20,F;B	H,D;A	T,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn37983(SB);J 24a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	a8;A	124a,D;A	132a,F;A	100a,K;A	116a,M;A	152a,O;A	144a,S;A	148a,V;B	176a,Y;B	H,E
B	m+0(FP),H
a6:W$12,M;A(E)(M*1),M;G	M,$-1;c	a7;C(M)(K*1),N;C	24(N),N;A	N,N;A(E)(N*1),N;W	K,M;G	N,F;R	a5;U	a9;a7:Z	M,M;U	a9;a8:A	124a,D;A	132a,F;A	152a,O;A	144a,S;A	148a,V;B	H,E;A	116a,M
B	m+0(FP),H
a9:L	M,M;R	al;B(E)(S*1),Y;Af	Y,Y;R	aa;B	H,D;A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),E;A	144a,F;B(F)(E*1),Y;A	124a,D;A	132a,F
B	m+0(FP),H
A	152a,O;A	148a,V;aa:B	·_consts+352(SB),S;A(S)(E*1),S;B	·_consts+360(SB),K;A(K)(E*1),K;AB	Y,K;C(S)(K*4),K;A	K,K;A(K)(E*1),K;G	K,$-1;R	ab;Z	K,K;U	ag;ab:C(S)(K*1),M;C	24(M),M;A	M,M;A(M)(E*1),M;W	S,K;G	M,F;c	ag;A	S,96a;B	Y,168a;ac:C	16(K),N;B(E)(N*1),N;k	N,Y;R	ad;L	M,M;c	ad;C	16(M),N;A(E)(N*1),N;A(E)(V*1),T;G	T,N;R	ad;A	K,112a;C	20(M),K;W$20,F;B	H,D;A	N,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn37983(SB);J 24a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	af;A	124a,D;A	132a,F;A	112a,K;A	152a,O;A	96a,S;A	148a,V;B	168a,Y;B	H,E
B	m+0(FP),H
ad:W$12,K;A(E)(K*1),K;G	K,$-1;c	ae;C(K)(S*1),M;C	24(M),M;A	M,M;A(E)(M*1),M;W	S,K;G	M,F;R	ac;U	ag;ae:Z	K,K;U	ag;af:A	124a,D;A	132a,F;A	152a,O;B	H,E;A	112a,K
B	m+0(FP),H
ag:L	K,K;R	a4;B	·_consts+328(SB),S;A(E)(S*1),S;C	16(S),V;A(E)(V*1),V;L	V,V;c	ai;C	20(F),Y;A	Y,Y;Q(E)(Y*1),Y;W$20,S;L	Y,Y;c	ah;C	21(F),K;AD	V;U	b4;ah:Z	K,K;U	b2;ai:Z	K,K;aj:L	K,K;R	ap;B	·_consts+384(SB),S;A(E)(S*1),K;L	K,K;c	ak;A	156a,O;W$-8,O;A$0,(E)(O*1);B	H,D;A	128a,M;Z	H,H;A	H,N;Z	T,T;B	T,I;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;B T,32a;B I,40a;P ·gcasmFwdFn697(SB)
B	m+0(FP),D
G	40(D),$0;R	a3;A	128a,K;B D,(g);A K,8a;P ·gcasmFwdFn13668(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a3;L	D,D;R	ao;A	132a,F
B	m+0(FP),H
ak:B	H,D;A$27990720,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13298(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	a3;B	32(D),E;A	124a,D
B	m+0(FP),H
A	152a,O;al:A(E)(O*1),F;A	F,120a;C	8(F),N;B(E)(N*1),T;Af	T,T;R	am;A	N,148a;B	H,D;A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),E;A	148a,F;B(F)(E*1),T;A	124a,D;A	120a,F
B	m+0(FP),H
A	152a,O;am:B	·_consts+368(SB),N;A(N)(E*1),N;B	·_consts+376(SB),I;A(I)(E*1),I;AB	T,I;C(N)(I*4),I;A	I,I;A(I)(E*1),I;G	I,$-1;c	an;C(N)(I*1),S;C	24(S),S;A	S,S;A(S)(E*1),S;W	N,I;G	S,F;c	ax;A	N,140a;B	T,160a;U	ay;an:Z	F,F;U	aq;ao:B	F,D;A$27990664,K;A	132a,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13298(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a3;A	124a,D;B	E,H;U	a4;ap:B	H,D;A$27990664,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13298(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a3;A	124a,D;B	E,H;U	a4;aq:L	F,F;R	a4;A(E)(O*1),F;A	156a,N;W$-8,N;A$13,(E)(N*1);A	128a,M;A	M,N;A$0,(E)(N*1);B	H,D;A$27990608,K;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13284(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a3;B	32(E),F;L	D,D;c	at;A	D,136a;B	·_consts+392(SB),H;Q(H)(F*1),F;AK$7,F;AH	ar;B	E,D;A$156,K;B D,(g);A K,8a;P ·gcasmFwdFn11413(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a3;B	32(F),E;U	as;ar:B	E,D;B D,(g);P ·gcasmFwdFn11446(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	a3;B	32(F),E;as:B	E,184a;A	D,104a;A	136a,H;A	H,H;A	D,(E)(H*1);A	D,K;A$156,M;B	F,D;A	124a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB)
B	m+0(FP),E
B	184a,F;A	104a,D;U	au;at:Z	D,D;au:A	124a,K;C	84(K),H;A(H)(F*1),H;L	H,H;c	av;A	H,H;r(F)(H*1);av:C	76(K),H;A(H)(F*1),H;L	H,H;c	aw;C	4(H),M;Q(F)(M*1),M;AK$6,M;AE	aw;A	H,H;r(F)(H*1);aw:C	4(D),M;q$-67108865,(F)(M*1);A	K,D;B	E,H;U	a4;ax:A	I,F;U	aq;ay:C	16(I),V;B(E)(V*1),V;k	V,T;R	az;L	S,S;c	az;C	16(S),V;A(E)(V*1),M;C	16(F),V;A(E)(V*1),V;G	V,M;R	az;A	I,108a;C	20(S),K;W$20,F;B	H,D;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn37983(SB);J 24a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	b1;A	124a,D;A	120a,F;A	140a,N;B	160a,T;A	108a,I;A	152a,O;B	H,E
B	m+0(FP),H
az:W$12,I;A(E)(I*1),I;G	I,$-1;c	b0;C(I)(N*1),S;C	24(S),S;A	S,S;A(E)(S*1),S;W	N,I;G	S,F;R	ay;U	ax;b0:Z	F,F;U	aq;b1:A	124a,D;A	152a,O;B	H,E;A	108a,I
B	m+0(FP),H
U	ax;b2:A	S,S;Q(E)(S*1),S;u	S,K;U	aj;b3:r	K;AD	V;b4:A	S,M;Q(E)(M*1),M;G	Y,M;R	b5;L	M,M;c	b5;L	V,V;c	b5;A	K,Y;Q(E)(Y*1),Y;r	S;L	Y,Y;R	b3;Z	Y,Y;b5:A	Y,K;U	b2;b6:B	I,D;B	H,K;B	Ty1(SB),F;P	Tsig(SB);b7:P	Tbnd(SB);b8:Ak	D,D;U	b8

TEXT ·Fn5397(SB),$112-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),N;A	80(D),M;A	M,68a;C-16(M),T;A	T,80(D);C	28(K),I;A(I)(N*1),I;G	I,$1;R	aa
A	F,l1+12(FP)
C	56(K),I;Q(N)(I*1),I;C	48(K),O;G	I,$4;R	a0;A	O,I;B(I)(N*1),I;C-8(M),O;B	I,(N)(O*1);U	a1;a0:
A	K,l0+8(FP)
A	T,88a;A	O,76a;C-8(M),F;A	O,K;A$1,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11526(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ad;L	D,D;c	a9;B	32(E),N;B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
A	68a,M;A	88a,T;a1:C	16(K),I;A(I)(N*1),K;C-32(K),I;A	I,I;A(I)(N*1),O;L	O,O;c	a8;C-96(K),T;A	T,S;A(S)(N*1),S;W$28,S;A(N)(S*1),V;d	N,S;L	V,V;R	a3;C-8(M),E;B(N)(E*1),E;k	E,$20;R	a2;C-82(K),E;A	E,E;s(N)(E*1),E;W$8,F;L$12,E;A$3,E;A$2,K;AM	K,E;A	E,(N)(F*1);U	ac;a2:A	O,K;A	T,F;A$9424061,M;A$8584570,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn5342(SB)
B	m+0(FP),E
G	40(E),$0;R	ad;B	32(E),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	E,D;A	68a,M;U	ac;a3:C-88(K),H;B	·_consts+400(SB),O;s(N)(O*1),O;C-84(K),V;AP	O,(N)(V*1);B	·_consts+408(SB),O;A(O)(N*1),O;A	H,V;A	O,(N)(V*1);C-8(M),O;J(S),S;B	64(D),V;B(N)(O*1),N;k	V,S;AC	af;B	56(D),V;y$4,S;B(V)(S*1),Y;B	8(V)(S*1),E;B	Ty12(SB),S;k	Y,S;R	ae;A	K,84a;B	I,96a;A	T,80a;A	H,72a;A	O,92a;B(E),H;A	T,K;A	F,M;B	N,F;j$-32;P	H;j$32
B	m+0(FP),H
G	40(H),$0;R	ad;G	D,$-1;c	a6;L	D,D;R	a5;B	32(H),E;A	92a,N;B(N)(E*1),N;k	N,$20;R	a4;A	84a,D;W$-82,D;A	D,D;s(D)(E*1),D
A	l1+12(FP),F
W$8,F;L$12,D;A$3,D;A$2,K;AM	K,D;A	D,(E)(F*1);B	H,D;A	68a,M;U	ac;a4:B	96a,N;A(N)(E*1),K;B	H,D;A	80a,F;A$9424061,M;A$8887154,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn5342(SB)
B	m+0(FP),E
G	40(E),$0;R	ad;B	32(E),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	E,D;A	68a,M;U	ac;a5:B	H,D;A	68a,M;U	ac;a6:B	H,D;A	72a,K;A$9432357,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37990(SB);J 16a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	a7;B	96a,M;A(M)(H*1),K;B	E,D;A	80a,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn5343(SB)
B	m+0(FP),E
G	40(E),$0;R	ad;B	32(E),H;a7:
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);B	E,D;A	68a,M;U	ac;a8:C	16(K),E;A(E)(N*1),E;W$4,E;A(E)(N*1),E;A	T,H;W$20,E;A	E,(N)(H*1);Z	K,K;A$9022203,F;A	T,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	ad;B	E,D;A	68a,M;U	ac;a9:B	E,D;A$9,F;A$1,E;A	76a,K;U	ab;aa:A$1,K;A	K,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;A$1,F;Z	E,E;Z	K,K;ab:Z	M,M;A	M,H;A	K,N;A	F,K;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	ad;B	E,D;A	68a,M;ac:A	M,80(D)
l
ad:
l
ae:B	Y,D;B	S,K;B	Ty1(SB),F;P	Tsig(SB);af:P	Tbnd(SB);Ak	D,D

TEXT ·Fn5529(SB),$88-24
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
B	32(D),F;C	4(K),E;A(E)(F*1),E;A	E,52a;A	E,E;B	E,72a;A(E)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn23098(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aa;B	32(F),E;A	52a,H;C	8(H),M
A	l3+20(FP),N
A	N,(E)(M*1);C	4(H),M
A	l2+16(FP),N
A	N,(E)(M*1);C	12(H),M;A	D,(E)(M*1)
A	l0+8(FP),N
C	32(N),T
A	l1+12(FP),I
C	8(I),O;L	I,I;AM	O,T;L	D,D;c	ac;A	M,68a;A	T,56a;W$16,H;A	H,64a;A(H)(E*1),K;L	K,K;c	a1;C	16(N),I;Q(E)(I*1),E;AK$0,E;AH	a0;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),E;B	D,F
A	l0+8(FP),N
U	a1;a0:B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E;B	D,F
A	l0+8(FP),N
a1:C	16(N),H;B	72a,M;A(E)(M*1),K;Q(E)(H*1),E;A	E,60a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn22924(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aa;A	60a,E;AK$0,E;AH	a2;A	D,K;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn11493(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aa;B	32(F),E;U	a3;a2:A	D,K;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn11471(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aa;B	32(F),E;a3:A	64a,H;A	D,(E)(H*1);A	68a,N;A(E)(N*1),T;C-9(T),I;G	I,$3;AI	a5;G	T,$9;R	a4;B	·_consts+480(SB),T;s(E)(T*1),T;A	56a,M;C	4(M),I;AP	T,(E)(I*1);B	·_consts+488(SB),T;A(E)(T*1),T;A	M,I;A	T,(E)(I*1);U	a9;a4:G	T,$12;R	a8;B	·_consts+496(SB),T;s(E)(T*1),T;A	56a,M;C	4(M),I;AP	T,(E)(I*1);B	·_consts+504(SB),T;A(E)(T*1),T;A	M,I;A	T,(E)(I*1);U	a9;a5:G	T,$18;R	a6;B	·_consts+448(SB),T;s(E)(T*1),T;A	56a,M;C	4(M),I;AP	T,(E)(I*1);B	·_consts+456(SB),T;A(E)(T*1),T;A	M,I;A	T,(E)(I*1);U	a9;a6:G	T,$19;R	a7;B	·_consts+432(SB),T;s(E)(T*1),T;A	56a,M;C	4(M),I;AP	T,(E)(I*1);B	·_consts+440(SB),T;A(E)(T*1),T;A	M,I;A	T,(E)(I*1);U	a9;a7:G	T,$22;R	a8;B	·_consts+464(SB),T;s(E)(T*1),T;A	56a,M;C	4(M),I;AP	T,(E)(I*1);B	·_consts+472(SB),T;A(E)(T*1),T;A	M,I;A	T,(E)(I*1);U	a9;a8:B	·_consts+416(SB),T;s(E)(T*1),T;A	56a,M;C	4(M),I;AP	T,(E)(I*1);B	·_consts+424(SB),T;A(E)(T*1),T;A	M,I;A	T,(E)(I*1);a9:
A	l0+8(FP),T
A	T,T;A(E)(T*1),T;L	T,T;R	ab;A(E)(N*1),K;A(E)(H*1),E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn5340(SB)
B	m+0(FP),E
G	40(E),$0;c	ab;aa:
l
ab:
l
ac:B	·_consts+400(SB),D;s(D)(E*1),D;C	4(T),F;AP	D,(E)(F*1);B	·_consts+408(SB),D;A(D)(E*1),D;A	T,F;A	D,(E)(F*1)
l

TEXT ·Fn558(SB),$112-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,64a;C-32(M),H;A	H,80(D);C-12(M),N;A	N,84a;A$0,(E)(N*1);C	28(K),N;A(N)(E*1),K;A	H,N;C-8(M),T;A	T,(E)(N*1);C-28(M),N;C-12(M),T;A	T,(E)(N*1);A$8391123,F;A	H,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11538(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	aa;G	D,$-1;c	ac;B	32(E),H;A	64a,N;C-8(N),T;A	T,80a;B(H)(T*1),K;A	80(E),M;A	M,60a;C-16(M),I;A	I,80(E);Af	K,K;AO	a3;A$2147483648,O;k	K,O;AE	a0;A	I,N;A$2147483647,(H)(N*1);B	E,D;A$1,K;A$9098301,F;A	I,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E;Z	F,F;U	a4;a0:B	K,88a;W$28,K;q$-8,K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aa;A	D,76a;B	32(F),E;C	16(D),H;B	88a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B	H,96a;B$94489280513,N;B	N,(E)(H*1);C	20(D),K;B	F,D;B	M,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn19284(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	aa;L	D,D;AO	a1;B	32(E),H;B	E,D;A	76a,F;B	H,E;U	a4;a1:B	E,D;B D,(g);P ·gcasmFwdFn492(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E;A	76a,K;C	4(K),H;Q(E)(H*1),H;AK$6,H;AE	a2;B	96a,H;A(H)(E*1),N;C-1(N),T;A	T,(E)(H*1);G	N,$1;R	a2;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E;a2:d	·_consts(SB),E;A(E),K;A$8992806,F;Z	M,M;B D,(g);A K,8a;A F,12a;B M,16a;P ·gcasmFwdFn11970(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),H;Z	F,F;B	H,E;U	a4;a3:B	E,D;A$1,K;A$9435437,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),H;Z	F,F;B	H,E;a4:A	60a,H;A	H,80(D);L	F,F;c	a7;A	80a,H;A(E)(H*1),H;C(F)(H*1),H;C	20(H),H;A	H,H;v$0,(E)(H*1)
A	l1+12(FP),H
C	8(H),M;A$262,(E)(M*1);A	H,H;A	F,(E)(H*1);A	84a,H;A(E)(H*1),H;L	H,H;R	a5;B	D,E;U	ac;a5:A	H,H;A(E)(H*1),K;C	24(K),H;A(E)(H*1),E;L	E,E;c	a6;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11615(SB)
B	m+0(FP),E
G	40(E),$0;R	aa;U	ac;a6:A	K,72a;W$8,K;B D,(g);A K,8a;P ·gcasmFwdFn13804(SB)
B	m+0(FP),F
G	40(F),$0;R	aa;B	32(F),D;A	72a,E;W$16,E;A$3,(D)(E*1);B	F,E;U	ac;a7:A	84a,H;A(E)(H*1),H;L	H,H;R	a8;B	D,E;U	ac;a8:A	H,H;A(E)(H*1),K;C	24(K),H;A(E)(H*1),E;L	E,E;c	a9;Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11615(SB)
B	m+0(FP),E
G	40(E),$0;R	aa;U	ac;a9:A	K,68a;W$8,K;B D,(g);A K,8a;P ·gcasmFwdFn13804(SB)
B	m+0(FP),F
G	40(F),$0;c	ab;aa:
l
ab:B	32(F),D;A	68a,E;W$16,E;A$2,(D)(E*1);B	F,E;ac:A	64a,D;A	D,80(E)
l

TEXT ·Fn5765(SB),$128-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,84a;C-64(M),H;A	H,92a;A	H,80(D);C	28(K),H;A(H)(E*1),K;C-16(M),H;C-4(M),N;A	N,(E)(H*1);W$-16,M;A$9240643,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11538(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a7;G	D,$-1;c	a8;B	32(E),N
A	l0+8(FP),T
W$16,T;A(T)(N*1),K;C	20(K),T;A(N)(T*1),T;A(T)(N*1),T;u	T,K;A	K,T;A(T)(N*1),I;L	I,I;c	a6;C	268(I),O;B	·_consts+512(SB),S;Q(N)(S*1),S;s(O)(N*1),O;G	S,$1;R	a0;AK$7,O;AH	a5;a0:B	T,112a;AK$8,O;AH	a1;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn5895(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a7;B	32(F),E;B	112a,N;A(E)(N*1),T;G	D,$-1;c	a4;B	E,N;A	T,I;B	F,E;B	112a,T;a1:A	84a,F;C-4(F),O;A	O,100a;A(O)(N*1),K;A	K,88a;C	8(K),S;B(S)(N*1),V;Af	V,V;R	a2;A	I,72a;A	S,96a;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),N;A	96a,F;B(F)(N*1),V;A	84a,F;B	D,E;A	88a,K;B	112a,T;A	72a,I;A	100a,O;a2:C	56(I),S;A(S)(N*1),S;W$52,I;A(I)(N*1),I;AB	V,I;C(S)(I*4),I;A	I,I;A(I)(N*1),I;G	I,$-1;c	a3;C(S)(I*1),Y;C	24(Y),Y;A	Y,Y;A(Y)(N*1),Y;W	S,I;G	Y,K;c	ad;A	S,76a;B	V,104a;U	ae;a3:Z	D,D;U	a9;a4:A	T,N;A(N)(E*1),N;A	84a,H;C-32(H),T;A	N,(E)(T*1);B	·_consts+536(SB),N;A(E)(N*1),K;W$-32,H;B	F,D;Z	F,F;A$8889906,M;B D,(g);A K,8a;B F,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	a7;U	a8;a5:B	·_consts+520(SB),T;A(T)(N*1),K;B	E,D;Z	F,F;A$8407940,M;Z	H,H;B D,(g);A K,8a;B F,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	a7;U	a8;a6:B	·_consts+528(SB),T;A(N)(T*1),K;B	E,D;Z	F,F;A$8520894,M;Z	H,H;B D,(g);A K,8a;B F,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;c	a8;a7:
l
a8:A	84a,D;A	D,80(E)
l
a9:L	D,D;c	ac;A	D,H;A(N)(H*1),H;W$122,H;s(N)(H*1),M;AK$2,M;AH	aa
A	l1+12(FP),D
W$8,D;A$3,(N)(D*1);U	a8;aa:AB$6,M;AP	M,(N)(H*1);A(N)(T*1),H;W$268,H;s(N)(H*1),M;AB$2,M;AP	M,(N)(H*1);A(N)(T*1),K;W$-8,F;B	E,D;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn5833(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),E;A	84a,H;C-8(H),N;A(N)(E*1),T;L	T,T;R	ab
A	l1+12(FP),F
W$8,F;A$3,(E)(F*1);B	D,E;U	a8;ab:A	N,100a;C-48(H),N;A	T,(E)(N*1);B	·_consts+536(SB),N;A(E)(N*1),K;W$-48,H;Z	F,F;A$8635152,M;B D,(g);A K,8a;B F,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);J 32a,D
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),F;A	100a,E;A(E)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	a7;B	F,E;U	a8;ac:A(N)(O*1),T;A	92a,H;A	H,I;A	T,(N)(I*1);B	·_consts+528(SB),T;A(N)(T*1),K;B	E,D;Z	F,F;A$9036288,M;B D,(g);A K,8a;B F,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	a7;U	a8;ad:A	I,D;U	a9;ae:C	16(I),D;B(N)(D*1),D;k	D,V;R	af;L	Y,Y;c	af;C	16(Y),D;A(D)(N*1),M;C	16(K),D;A(N)(D*1),D;G	D,M;R	af;A	I,80a;C	20(Y),H;C	20(K),F;B	E,D;A	H,K;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn37983(SB);J 24a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	ah;A	84a,F;A	88a,K;B	112a,T;A	80a,I;A	100a,O;A	76a,S;B	104a,V;B	H,N;af:W$12,I;A(I)(N*1),I;G	I,$-1;c	ag;C(I)(S*1),Y;C	24(Y),Y;A	Y,Y;A(N)(Y*1),Y;W	S,I;G	Y,K;R	ae;U	ad;ag:Z	D,D;U	a9;ah:A	84a,F;B	112a,T;A	100a,O;B	H,N;A	80a,I;U	ad

TEXT ·Fn5986(SB),$136-40
X
B m+0(FP),D
J l0+8(FP),K
B l1+16(FP),F
B l2+24(FP),M
A	80(D),H;A	96(D),N;A	H,T;u	N,H;G	H,$65536;AQ	a0;P Hp0(SB);U	ak;a0:
B	D,m+0(FP)
B	F,l1+16(FP)
A	T,116a;C-16(T),H;Ag	F,M;B	32(D),N;A	H,80(D);B$4294967296,I;k	I,M;AC	a1;B	M,120a;A	K,H;B(N)(H*1),H;C-8(T),I;B	H,(N)(I*1);A	80(D),K;A	K,96a;C-32(K),H;A	H,92a;A	H,80(D);C-8(T),I;C-4(T),O;A	I,I;A(O)(N*1),O;A	O,72a;A(I)(N*1),I;A	I,68a;Z	E,E;Z	S,S;U	a5;a1:A	K,E;B(N)(E*1),E;A	H,T;B	E,(N)(T*1);A	H,K;B	M,F;B D,(g);A K,8a;B F,16a;P ·gcasmFwdFn5982(SB);B 24a,D
B	m+0(FP),E
G	40(E),$0;R	a2
B	l1+16(FP),F
d	D,F;U	a3;a2:Z	D,D
B D,r0+32(FP)
l
a3:A	116a,K;A	K,80(E);B	F,D
B D,r0+32(FP)
l
a4:
B	l1+16(FP),F
B	120a,M;A	72a,O;B	H,N;A	I,E;B	T,S;A	92a,H;A	116a,T;A	68a,I;a5:C	4(I),V;d	V,N;J(N),N;B	64(D),Y;k	Y,N;AC	aj;B	56(D),Y;y$4,N;B(N)(Y*1),H;B	8(N)(Y*1),N;B	Ty0(SB),Y;k	H,Y;R	ai;A	V,112a;A	S,64a;A	E,88a;B(N),H;W$-16,K;A	K,108a;A	O,F;B	N,E;j$-32;P	H;j$32
B	m+0(FP),D
G	40(D),$0;R	a2;B	32(D),H;B	·_consts+168(SB),M;A(H)(M*1),M;L	M,M;R	a7;A	96a,K;C-16(K),M;B(M)(H*1),N;A	88a,T;A	T,I;AF$3,T;J	T,F;AF	F,N;J	N,N;A	64a,T;J	T,T;C-8(K),O;A(O)(H*1),S;W	S,I;An	N,T;G	I,$4;AE	a4;B	120a,N;G	N,$-1;c	a8;C	1(N),I;L	I,N;R	a6;q	N,T;U	a8;a6:B	D,F;A$-1,D;Z	E,E;DIVL	I;C	2(E),N;At	N;G	N,T;AH	ae;A	M,104a;A	O,100a;A	I,84a;A	N,60a;A$1,D;U	aa;a7:A	96a,K;Z	T,T;a8:A	K,80(D);A	T,K
B	l1+16(FP),H
z(K)(H*1),F;B	D,E;U	a3;a9:C	1(I),V;B	D,F;A	96a,K;A	N,M;A	T,N;A	84a,I;A	S,O;A	V,D;aa:A	D,80a;Z	E,E;Z	T,T;U	ac;ab:A	80a,D
B	m+0(FP),F
A	96a,K;A	N,M;A	60a,N;A	O,E;B	I,T;A	84a,I;A	S,O;ac:A	112a,S;d	S,H;J(H),H;B	64(F),V;k	V,H;AC	ah;B	56(F),V;y$4,H;B(H)(V*1),Y;B	8(H)(V*1),H;B	Ty0(SB),V;k	Y,V;R	ag;A	T,56a;A	E,76a;B(H),M;B	F,D;A	108a,K;A	72a,F;B	H,E;j$-32;P	M;j$32
B	m+0(FP),D
G	40(D),$0;R	a2;B	32(D),H;B	·_consts+168(SB),N;A(H)(N*1),N;L	N,N;R	af;A	104a,N;B(N)(H*1),T;A	76a,I;A	I,O;AF$3,I;J	I,F;AF	F,T;J	T,T;A	56a,I;J	I,I;A	100a,S;A(S)(H*1),V;W	V,O;An	T,I;G	O,$4;AE	ab;A	60a,T;G	T,I;AH	ad;A	80a,I;G	I,$50;R	a9;A	92a,M;A	M,E;A$50,(H)(E*1);B	·_consts+544(SB),E;A(E)(H*1),K;A$8534374,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	a2;B	E,D;A	96a,K;Z	T,T;U	a8;ad:B	D,F;A	96a,K;B	I,T;A	84a,I;ae:A	T,D;Z	E,E;DIVL	I;B	F,D;A	E,T;U	a8;af:A	96a,K;Z	T,T;U	a8;ag:B	Y,D;B	V,K;B	Ty1(SB),F;P	Tsig(SB);ah:P	Tbnd(SB);ai:B	H,D;B	Y,K;B	Ty1(SB),F;P	Tsig(SB);aj:P	Tbnd(SB);ak:U	ak

TEXT ·Fn6435(SB),$128-36
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
J l5+28(FP),T
B	32(D),E;A	80(D),I;A	I,68a;C-16(I),O;A	O,80(D);C-8(I),S;A$0,(E)(S*1);A	O,S;B$0,(E)(S*1);C	28(K),V;A(E)(V*1),V;G	V,$2;R	a5
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	T,l5+28(FP)
A	O,100a;B	S,112a;C	56(K),V;Q(V)(E*1),V;C	48(K),Y;G	V,$6;R	a0;A	Y,V;A(V)(E*1),V;U	a1;a0:
A	K,l0+8(FP)
A	Y,84a;A	Y,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11520(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a7;L	D,D;c	a4;B	32(E),T
A	l1+12(FP),F
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	68a,I;A	100a,O;B	112a,S;B	T,E;A	D,V
B	m+0(FP),D
A	l5+28(FP),T
a1:C	72(K),Y;Q(Y)(E*1),Y;W$64,K;G	Y,$7;R	a3;A	K,Y;A(E)(Y*1),Y;C	24(Y),K;A(E)(K*1),E;L	E,E;R	a2;Z	K,K;A$2,F;A$9014891,M;A	K,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),E
G	40(E),$0;R	a7;A$-1,D;U	a8;a2:A	Y,92a;A	K,108a;A	E,76a;A	V,80a;A	M,K;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	76a,F;W$3,F;A	100a,K
A	l2+16(FP),M
A	D,H
B	m+0(FP),D
B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn6483(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;A	100a,K;A	80a,F
A	l1+12(FP),M
A	l5+28(FP),H
B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn6526(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;A	100a,K;A$9221794,F;A$6,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn6484(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),E;A	108a,H;A(E)(H*1),F;A	100a,K;B D,(g);A K,8a;B F,16a;P ·gcasmFwdFn6521(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),E;A	92a,H;C	20(H),M;A(M)(E*1),M;L	M,M;c	a9;C	8(H),N;W$16,H;A(N)(E*1),N;A	N,104a;A(H)(E*1),H;U	ab;a3:A$9,F;A$2,E;A$6,H;U	a6;a4:B	E,D;A$9,F;A$1,E;A$4,H;A	84a,K;U	a6;a5:A$2,K;A	K,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;A$1,F;Z	E,E;Z	H,H;Z	K,K;a6:Z	M,M;A	K,N;A	F,K;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	a7;A$-1,D;U	a8;a7:Z	D,D
A D,r0+32(FP)
l
a8:A	68a,F;A	F,80(E)
A D,r0+32(FP)
l
a9:B	112a,F;A(E)(F*1),F
A	l3+20(FP),K
A	K,K;A	F,(E)(K*1);A	68a,F;C-12(F),K;A(K)(E*1),K
A	l4+24(FP),H
A	H,H;A	K,(E)(H*1);B	D,E;Z	D,D;U	a8;aa:A	N,T;AF$2,T;q$16,T;u	T,H;W$32,H;AD	M;ab:A	H,88a;A	M,72a;C	8(H),T;A	T,T;Q(E)(T*1),T;G	T,$6;c	af;L	T,T;c	ag;A	H,K;B D,(g);A K,8a;P ·gcasmFwdFn13655(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a7;A	D,96a;A	100a,K;A	D,E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn6524(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),E;A	96a,K;L	K,K;R	ac;A	88a,H;A	72a,M;A	104a,N;U	ag;ac:C	4(K),H;Q(H)(E*1),H;AK$6,H;AH	ad;A	88a,H;A	72a,M;A	104a,N;U	ag;ad:A	K,H;A(H)(E*1),M;C-1(M),N;A	N,(E)(H*1);G	M,$1;c	ae;A	88a,H;A	72a,M;A	104a,N;U	ag;ae:B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),E;A	88a,H;A	72a,M;A	104a,N;U	ag;af:A	H,H;A(E)(H*1),F;A	100a,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn6524(SB)
B	m+0(FP),D
G	40(D),$0;R	a7;B	32(D),E;A	88a,H;A	72a,M;A	104a,N;ag:G	M,$1;R	aa;U	a9

TEXT ·Fn6451(SB),$104-36
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
J l4+24(FP),N
B	32(D),E;A	80(D),M;A	M,80a;C-64(M),H;A	H,80(D);C-8(M),N;A$0,(E)(N*1);C-16(M),N;A	N,92a;B$0,(E)(N*1);C	28(K),N;A(N)(E*1),K;C-48(M),N;A	N,N;C-36(M),T;A	T,(E)(N*1);C-52(M),N;C-32(M),T;A	T,(E)(N*1);C-56(M),N;C-24(M),T;A	T,(E)(N*1);C-60(M),N;C-28(M),T;A	T,(E)(N*1);A	H,N;C-20(M),T;A	T,(E)(N*1);A$9149115,F;A	H,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11538(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a2;G	D,$-1;R	a0;A	80a,K;A$-1,D;U	a4;a0:B	32(E),N;A	80a,K;C-36(K),T;A(N)(T*1),T;A(T)(N*1),T;C	24(T),I;A(I)(N*1),F;L	F,F;AI	a1;A$-1,D;U	a4;a1:A	T,68a;W$-16,K;A	K,88a;W$2,F;B	E,D;A$9268879,M;A$4,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn6483(SB)
B	m+0(FP),D
G	40(D),$0;R	a2;B	32(D),E;A	80a,T;C-20(T),I;A(I)(E*1),F;W$-28,T;A(T)(E*1),M;A	88a,K
A	l1+12(FP),H
A	l4+24(FP),N
B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn6525(SB)
B	m+0(FP),D
G	40(D),$0;R	a2;B	32(D),E;A	80a,H;C-24(H),N;A(N)(E*1),F;W$-32,H;A(H)(E*1),M;A	88a,K;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn6484(SB)
B	m+0(FP),D
G	40(D),$0;R	a2;B	32(D),E;A	68a,H;C	20(H),N;A(N)(E*1),N;L	N,N;c	a3;C	8(H),T;W$16,H;A(T)(E*1),T;A	T,84a;A(H)(E*1),H;U	a6;a2:Z	D,D
A D,r0+32(FP)
l
a3:A	92a,F;A(E)(F*1),F
A	l2+16(FP),K
A	K,K;A	F,(E)(K*1);A	80a,F;C-12(F),K;A(K)(E*1),K
A	l3+20(FP),H
A	H,H;A	K,(E)(H*1);B	D,E;A	F,K;Z	D,D;a4:A	K,80(E)
A D,r0+32(FP)
l
a5:A	T,I;AF$2,I;q$16,I;u	I,H;W$32,H;AD	N;a6:A	H,72a;A	N,64a;C	8(H),I;A	I,I;Q(E)(I*1),I;G	I,$6;c	a7;L	I,I;c	ac;A	H,K;B D,(g);A K,8a;P ·gcasmFwdFn13655(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a2;B	32(F),E;A	D,I;B	F,D;U	a8;a7:A	H,I;A(E)(I*1),I;C	4(I),O;Q(E)(O*1),O;AK$6,O;AE	a8;A	I,O;r(E)(O*1);a8:A	I,76a;C	16(I),H;A(E)(H*1),M;C	20(I),F;A	88a,K;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn6484(SB)
B	m+0(FP),D
G	40(D),$0;R	a2;B	32(D),E;A	76a,K;C	4(K),H;A(H)(E*1),H;AK$6,H;AH	a9;A	72a,H;A	64a,N;A	84a,T;U	ac;a9:A	K,N;A(N)(E*1),T;C-1(T),I;A	I,(E)(N*1);G	T,$1;c	aa;A	72a,H;A	64a,N;A	84a,T;U	ac;aa:AK$7,H;AH	ab;B D,(g);A K,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),E;A	72a,H;A	64a,N;A	84a,T;U	ac;ab:B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	a2;B	32(D),E;A	72a,H;A	64a,N;A	84a,T;ac:G	N,$1;R	a5;U	a3

TEXT ·Fn6501(SB),$128-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),H;A	H,92a;C-4112(H),N;A	N,88a;A	N,80(D);A	F,N;B	N,104a;A$0,(E)(N*1);C-4096(H),F;A	F,100a;W$-4100,H;A$4095,M;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn6487(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ad;L	D,D;Ah	ac;B	32(E),N;A	92a,T;C-4100(T),I;A(I)(N*1),F;L	F,F;c	ab;C-4096(T),I;Q(N)(I*1),I;C-36(I),O;G	O,$6;AI	a1;G	I,$36;R	a0;A	100a,H;AB$1,H;U	ag;a0:G	I,$42;R	aa;G	F,$3;AE	a8;C-4095(T),H;s(N)(H*1),H;G	H,$12589;R	a9;Z	D,D;U	ae;a1:G	I,$43;c	a8;G	I,$45;R	a7;A	F,84a
A	l0+8(FP),K
C	176(K),H;A	H,96a;A(H)(N*1),M;L	M,M;c	a4;C	4(M),I;A(I)(N*1),I;AK$6,I;AE	a3;A	M,O;A(O)(N*1),S;C-1(S),V;A	V,(N)(O*1);G	S,$1;R	a3;AK$7,I;AH	a2;B	E,D;A	M,K;B D,(g);A K,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),N;A	84a,F;B	D,E
A	l0+8(FP),K
A	96a,H;A	92a,T;U	a3;a2:B	E,D;A	M,K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	ad;B	32(D),N;A	84a,F;B	D,E
A	l0+8(FP),K
A	96a,H;A	92a,T;a3:A$0,(N)(H*1);a4:C-1(F),M;L	M,M;AO	a6;A	M,80a;C	27(F),K;q$-8,K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ad;B	32(F),E;C	16(D),H;A	80a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B$94489280513,N;B	N,(E)(H*1);A	84a,H;G	H,$1;c	a5;A	D,76a;B	E,112a;C	20(D),K;A	100a,E;AB$1,E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	76a,D
B	m+0(FP),F
B	112a,E;A	84a,H;a5:A	96a,M;A	D,(E)(M*1);C(H)(D*1),H;C	19(H),H;A	H,H;v$0,(E)(H*1);B	F,E
A	l0+8(FP),K
a6:B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn6512(SB)
B	m+0(FP),F
G	40(F),$0;R	ad;B	F,E;A	92a,T;Z	D,D;U	ae;a7:G	I,$58;R	aa;a8:G	F,$2;AE	aa;a9:B	104a,H;A	F,(N)(H*1);B	E,D;A	100a,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11472(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ad;A	92a,T;U	ae;aa:A	88a,H;A	H,T;f	R10B,I;A	I,(N)(T*1);B	·_consts+552(SB),T;A(T)(N*1),K;B	E,D;Z	F,F;A$9758099,M;B D,(g);A K,8a;B F,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	ad;A	92a,T;Z	D,D;U	ae;ab:Z	D,D;U	ae;ac:A	92a,T;Z	D,D;U	ae;ad:Z	D,D
A D,r0+16(FP)
l
ae:A	T,80(E)
A D,r0+16(FP)
l
af:A	M,H;ag:C	1(H),M;A	H,I;d	N,I;f(I),I;Q	R10B,O;G	O,$32;R	ah;A	M,H;U	ag;ah:C-14(I),S;G	S,$-6;Ad	af;G	O,$43;R	ai;A$1,D;U	aj;ai:G	O,$45;R	ak;Z	D,D;aj:A	M,O;d	N,O;f(O),I;U	al;ak:A	H,M;A$1,D;al:C-48(I),H;G	H,$9;Ad	am;r	M;Z	F,F;U	ap;am:Z	F,F;an:A	F,H;At	H;L	D,D;AM	H,F;B	104a,H;A	F,(N)(H*1);B	E,D
A	l0+8(FP),K
B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn6495(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ad;A	92a,T;U	ae;ao:r	M;A	I,F;ap:C(F)(F*1),I;C(I)(I*4),I;u	H,I;A	M,H;d	N,H;f(H),H;W$-48,H;G	H,$10;AE	ao;A	I,F;U	an

TEXT ·Fn6687(SB),$120-48
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
n l2+16(FP),X0
n l3+24(FP),X1
J l4+32(FP),M
J l5+36(FP),H
J l6+40(FP),N
J l7+44(FP),T
A	80(D),M;A	M,88a;C-16(M),E;A	E,80(D);C-4(M),E;W$-8,M;A	F,K;A	E,F;B D,(g);n X0,8a;n X1,16a;A K,24a;A F,28a;A M,32a;P ·gcasmFwdFn7030(SB);J 40a,D
B	m+0(FP),E
G	40(E),$0;R	ak;B	32(E),H;L	D,D;c	aj
A	l5+36(FP),M
L	M,M;R	a0
A	l0+8(FP),N
U	a3;a0:C	16(M),N;A(N)(H*1),N;L	N,N;R	a1
A	l0+8(FP),N
U	a3;a1:C	4(M),N;Q(N)(H*1),N;AK$6,N;AE	a2;A	M,N;r(H)(N*1);a2:
A	l0+8(FP),N
A	N,T;A(T)(H*1),T;W$16,T;A	M,(H)(T*1);a3:
A	l6+40(FP),M
L	M,M;c	a5;C	16(M),T;A(T)(H*1),T;L	T,T;c	a5;C	4(M),T;Q(T)(H*1),T;AK$6,T;AE	a4;A	M,T;r(H)(T*1);a4:A	N,T;A(T)(H*1),T;W$20,T;A	M,(H)(T*1);a5:A	D,96a;A	N,M;A(M)(H*1),K
A	l7+44(FP),F
L	F,F;c	a6;B	M,104a;B	E,D;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn6588(SB)
B	m+0(FP),D
G	40(D),$0;R	ak;B	32(D),H;B	104a,E;A(E)(H*1),K;A	96a,D
B	m+0(FP),E
A	l0+8(FP),N
a6:C	32(K),M
n	l3+24(FP),X0
n	X0,(H)(M*1);C	24(K),M
n	l2+16(FP),X1
n	X1,(H)(M*1);C	92(K),M;d	H,M;AY	X0,X1;n	·gcf64_408f400000000000(SB),X0;AZ	X0,X1
A	l4+32(FP),T
L	T,T;SETNE(M);AA	X1,X1;R	a7;JPC	a8;a7:Z	M,M;U	ab;a8:n	·gcf64_c3e0000000000000(SB),X0;AA	X1,X0;AE	a9;B$-9223372036854775808,M;U	ab;a9:n	·gcf64_43e0000000000000(SB),X0;AA	X0,X1;AE	aa;B$9223372036854775807,M;U	ab;aa:Ar	X1,M;ab:W$8,N;B	M,(H)(N*1);B	E,D;A$8534623,K;A$26,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13411(SB);B 16a,D
B	m+0(FP),E
G	40(E),$0;R	ak;B	32(E),H;k	D,$1;c	ac;Z	D,D;U	ad;ac:A	88a,M;W$-4,M;A(M)(H*1),F;B	E,D;A	96a,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn7031(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ak;A	D,92a;A	D,K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn7034(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ak;L	D,D;R	ae;B	32(F),H;B	F,E;A	92a,D;ad:A	D,100a;A	88a,N;W$-4,N;A(H)(N*1),M;B	E,D
A	l0+8(FP),K
A	96a,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn6970(SB)
B	m+0(FP),D
G	40(D),$0;R	ak
A	l0+8(FP),K
B D,(g);A K,8a;P ·gcasmFwdFn6971(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ak;B	32(F),E;A	100a,K;L	K,K;c	af;L	D,D;R	af;B	·_consts+568(SB),H
A	l0+8(FP),M
W	M,H;A(H)(E*1),E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn7035(SB)
B	m+0(FP),D
G	40(D),$0;R	ak;B	32(D),E;B	D,F;A	100a,K;U	ag;ae:
A	l0+8(FP),K
A	D,E;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn6969(SB)
B	m+0(FP),D
G	40(D),$0;R	ak;B	32(D),E;B	D,F;A	92a,K;af:L	K,K;c	ai;ag:C	4(K),H;A(H)(E*1),H;AK$6,H;AE	ai;A	K,M;A(E)(M*1),N;C-1(N),T;A	T,(E)(M*1);G	N,$1;R	ai;AK$7,H;AH	ah;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),E;B	D,F;U	ai;ah:B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	ak;B	32(D),E;B	D,F;ai:A	88a,H;W$-4,H;A(E)(H*1),E;B	F,D;A	96a,K;A	E,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn7029(SB)
B	m+0(FP),E
G	40(E),$0;R	ak;U	al;aj:B	·_consts+560(SB),N;A(N)(H*1),K;A	88a,N;W$-8,N;A(N)(H*1),F;B	E,D;Z	M,M;B D,(g);A K,8a;A F,12a;B M,16a;P ·gcasmFwdFn11970(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;c	al;ak:
l
al:A	88a,D;A	D,80(E)
l

TEXT ·Fn6948(SB),$112-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,72a;C-48(M),H;A	H,88a;A	H,80(D);C	16(K),H;C	28(K),N;A(N)(E*1),K;C-24(M),N;C-16(M),T;C-28(M),I;C-12(M),O;C-32(M),S;C-4(M),V;W$-32,M;A(H)(E*1),H;A	H,80a;A	T,(E)(N*1);A	O,(E)(I*1);A	V,(E)(S*1);A$8527592,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11538(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a6;B	32(E),H;G	D,$-1;R	a0
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);U	a8;a0:A	80a,K;C-83320(K),M;A	M,84a;A	M,N;B	N,96a;A(N)(H*1),N;W$148,N;s(N)(H*1),N;C-83304(K),T;A	T,T;A	72a,I;W$-4,I;G	N,$1;SETNE	R8B;Q	R8B,N;AP	N,(H)(T*1);A(I)(H*1),F;B	E,D;A	M,K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn6884(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a6;B	32(E),I;L	D,D;AQ	a1
A	l1+12(FP),D
W$8,D;A$2,(I)(D*1);U	a8;a1:A	D,76a;A	72a,M;C-12(M),O;A(O)(I*1),O;A	88a,T;A	T,S;A	O,(I)(S*1);C-16(M),O;A(O)(I*1),O;C-44(M),S;A	O,(I)(S*1);W$-8,M;B	E,D;Z	K,K;A	K,F;A$9241605,H;A$8635180,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;A T,28a;P ·gcasmFwdFn6514(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	a6;B	32(E),T;A	72a,I;W$-8,I;A	I,92a;A(I)(T*1),M;B	96a,I;A(I)(T*1),I;W$148,I;s(I)(T*1),T;G	T,$1;A$36,N;A$43,T;AT	T,N;A	84a,K;A	76a,F;A	D,H;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn6956(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	a6;B	32(E),N;L	D,D;Ah	a5;B	96a,T;A(T)(N*1),I;W$148,I;s(I)(N*1),N;G	N,$1;c	a2;B	E,D
A	l0+8(FP),K
A	l1+12(FP),F
A	84a,M;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn6976(SB)
B	m+0(FP),D
G	40(D),$0;R	a6;B	32(D),F;U	a4;a2:B	E,D;B D,(g);P ·gcasmFwdFn11436(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	a6;B	32(F),E;C	8(D),H;B$0,(E)(H*1);C	4(D),H;A	76a,M;AP	M,(E)(H*1);A	D,H;A$4977,(E)(H*1);B	96a,H;A(H)(E*1),H;W$200,H;Q(E)(H*1),H;C	16(D),M;v	SIB,(E)(M*1);A	80a,H;C-17756(H),M;A	M,M;A(E)(M*1),N;L	N,N;R	a3;A	D,(E)(M*1);W$-17752,H;A	H,H;A	D,(E)(H*1);B	F,D;B	E,F;U	a4;a3:W$-17752,H;A	H,H;A(H)(E*1),M;W$12,M;A	D,(E)(M*1);A	D,(E)(H*1);B	F,D;B	E,F;a4:A	92a,E;A(F)(E*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	a6;B	F,E;U	a8;a5:B	·_consts+560(SB),H;A(H)(N*1),K;B	E,D;A$8968569,F;Z	M,M;B D,(g);A K,8a;A F,12a;B M,16a;P ·gcasmFwdFn11970(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	a6;B	32(D),F;A	92a,E;A(E)(F*1),K;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;c	a7;a6:
l
a7:B	32(F),D
A	l1+12(FP),E
W$8,E;A$2,(D)(E*1);B	F,E;a8:A	72a,D;A	D,80(E)
l

TEXT ·Fn7176(SB),$104-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),N;A	N,60a;C-16(N),T;A	T,80(D);C-8(N),T;B$0,(E)(T*1);C	28(K),I;A(I)(E*1),I;L	I,I;R	a9;C	16(K),I;A(I)(E*1),I;C-16(I),O;A	O,O;A(O)(E*1),O;L	O,O;R	a1;B	·_consts+168(SB),H;A(H)(E*1),H;L	H,H;c	a0;W$16,H;A(H)(E*1),H;B	·_consts+576(SB),T;A(T)(E*1),E;G	E,H;c	aa;a0:Z	K,K;A$8521472,F;A	K,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	ab;B	E,D;A	60a,N;U	aa;a1:
A	F,l1+12(FP)
A	T,84a;C-24(I),S;A	S,S;Q(S)(E*1),S;L	S,S;c	a2;W$-32,I;A	I,I;A(I)(E*1),E;U	a3;a2:Z	E,E;a3:C-8(N),K;A	O,F;A	E,M;A$9844351,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn7177(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	84a,N;A(N)(E*1),T;L	T,T;c	a7;C	16(T),I;A(I)(E*1),I;C(T)(I*1),T;C	20(T),T;A	T,T;v$0,(E)(T*1);A(N)(E*1),K;C	16(K),N;A(N)(E*1),M;A	60a,T;C-4(T),I;A(I)(E*1),O;G	O,M;AC	a8;A	K,72a;A	N,84a;A	M,68a;A	I,80a;C	4(K),O;A	O,76a;Q(O)(E*1),S;AK$6,S;AE	a4;A	K,S;A(S)(E*1),E;G	E,$1;c	a6;a4:C	28(M),K;q$-8,K;B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ab;A	D,64a;B	32(F),E;B	E,88a;C	16(D),H;A	68a,N;A	N,(E)(H*1);A	D,H;B$94489280513,T;B	T,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	84a,H;A(H)(E*1),M;C	20(D),K;A	72a,E;W$20,E;G	M,N;BD	N,M;r	M;B	F,D;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);B	88a,E;A	76a,H;Q(H)(E*1),H;AK$6,H;AE	a5;A	72a,D;A	D,D;AD(E)(D*1);a5:A	80a,D;A	68a,F;A	F,(E)(D*1)
B	m+0(FP),D
A	60a,T;A	64a,K;U	a8;a6:A$1,F;A$24,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn11467(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ab;B	32(E),F;C	8(D),K;B$0,(F)(K*1);C	16(D),K;A	68a,H;A	H,(F)(K*1);C	4(D),K;q$-513,(F)(K*1);A	80a,K;A	H,(F)(K*1);A	60a,T;A	D,K;B	E,D;B	F,E;U	a8;a7:B	·_consts+584(SB),F;A(F)(E*1),F;A	60a,T;A	F,K;a8:
A	l1+12(FP),F
A	F,H;A	K,(E)(H*1);W$4,K;A(E)(K*1),K;W$8,F;L$64,K;A$262,K;A$6,H;AM	H,K;A	K,(E)(F*1);A	T,N;U	aa;a9:B D,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),F
G	40(F),$0;R	ab;B	F,D;A	60a,N;aa:A	N,80(D)
l
ab:
l

TEXT ·Fn7427(SB),$136-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
A	80(D),E;A	E,100a;C-16(E),H;C	16(F),M;d	32(D),M;A	H,80(D);G(M),$0;c	a0;C	20(F),H;U	a1;a0:B D,(g);P ·gcasmFwdFn11022(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	ab;A	D,56a;A	D,K;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn10881(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ab;L	D,D;R	ad;B	F,D;A	56a,H;a1:A	H,84a;A	H,K;A$59,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37989(SB);J 16a,D;A	D,E
B	m+0(FP),H
d	32(H),E;Q(E),E;G	E,$59;A$0,K;AT	D,K;L	K,K;R	a2;A	84a,D;Z	F,F;A$384,E;U	a6;a2:r	K;A	K,68a;B	H,D;A$59,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn37989(SB);J 16a,D
B	m+0(FP),E
B	32(E),H;A	D,M;Q(H)(M*1),M;G	M,$59;A$0,F;AT	D,F;A	F,80a;L	F,F;c	a3;A	100a,N;C-8(N),T;A	68a,I;A	I,(H)(T*1);C	1(F),K;C-8(N),T;U	a4;a3:A	100a,T;C-12(T),N;A	68a,K;A	N,T;a4:A	K,76a;C	4(T),N;A	K,(H)(N*1);B	·_consts+176(SB),N;A$0,(H)(N*1);B	E,D;A	84a,K;Z	F,F;A$10,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn37979(SB);B 24a,D
B	m+0(FP),E
G	40(E),$0;R	ab;B	32(E),H;B	·_consts+176(SB),N;A(H)(N*1),T;G	T,$68;c	aa;A	80a,T;L	T,T;R	a5;B	E,H;B	D,F;A$384,E;A	76a,D;U	a6;a5:B	D,104a;A$0,(H)(N*1);A	100a,N;W$-8,N;A(H)(N*1),K;B	E,D;Z	F,F;A$8,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn37979(SB);B 24a,D
B	m+0(FP),E
G	40(E),$0;R	ab;B	32(E),H;d	·_consts+176(SB),H;G(H),$68;c	a9;G	D,$4096;AH	a9;B	E,H;B	104a,F;B	D,E;A	76a,D;a6:A	D,72a;A	F,60a;A	E,64a;B	H,D;A$1,K;A$24,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11470(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ab;A	D,96a;B	32(E),F;C	16(D),H;A	64a,M;A	M,(F)(H*1);C	8(D),H;A	60a,M;A	M,(F)(H*1);C	20(D),H;A$-1,(F)(H*1);B	E,D;A	72a,K;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	D,92a;C	28(D),K;q$-8,K
B	m+0(FP),D
B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ab;B	32(F),E;C	16(D),H;A	92a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B$94489280513,N;B	N,(E)(H*1);L	M,M;c	a7;A	D,88a;B	E,120a;C	20(D),K;B	F,D;A	72a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	88a,D
B	m+0(FP),F
B	120a,E;A	92a,M;a7:A	96a,H;C	4(H),N;A	D,(E)(N*1);C(D)(M*1),M;C	20(M),M;A	M,M;v$0,(E)(M*1)
A	l0+8(FP),K
A	K,M;A(M)(E*1),N;L	N,N;c	a8;B	M,112a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn7428(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	ab;B	32(F),E;A	96a,H;B	112a,M;a8:A	H,(E)(M*1);Z	D,D;U	ae;a9:B	E,D;A$2,K;A$9018110,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),E
G	40(E),$0;R	ab;U	ac;aa:B	E,D;A$2,K;A$9018058,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),E
G	40(E),$0;c	ac;ab:Z	D,D
A D,r0+24(FP)
l
ac:B	E,F;A$-1,D;U	ae;ad:A$-1,D;ae:A	100a,E;A	E,80(F)
A D,r0+24(FP)
l

TEXT ·Fn7470(SB),$144-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
A	80(D),E;A	96(D),H;A	E,N;u	H,E;G	E,$65536;Ah	a3
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
B	32(D),E;C-32(N),H;A	H,80(D);C	36(K),H;A(H)(E*1),H;L	H,H;c	a2;C	8(H),F;A	M,M;A(M)(E*1),M;A	M,112a;W$12,H;A(E)(H*1),H;A(E)(F*1),F;A	F,64a;L	H,H;A$9844351,K;AM	H,K;A	K,84a;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	112a,K;A	84a,F;A	D,M
B	m+0(FP),D
B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13295(SB);J 24a,D
B	m+0(FP),F
G	40(F),$0;R	a5;B	32(F),E;C	8(D),H;Q(H)(E*1),N;G	N,$1;c	a0;B	F,D
A	l1+12(FP),F
A	l0+8(FP),K
A	l2+16(FP),M
U	a2;a0:A	D,80a;A	H,116a;B	F,D;A	64a,K;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	D,104a;C	28(D),K;q$-8,K
B	m+0(FP),D
B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a5;B	32(F),E;C	16(D),H;A	104a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B$94489280513,N;B	N,(E)(H*1);L	M,M;c	a1;A	D,100a;B	E,120a;C	20(D),K;B	F,D;A	64a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	100a,D
B	m+0(FP),F
B	120a,E;A	104a,M;a1:C(D)(M*1),H;C	20(H),H;A	H,H;v$0,(E)(H*1);A	116a,H;A$262,(E)(H*1);A	80a,H;A	H,H;A	D,(E)(H*1);B	F,D
A	l1+12(FP),F
A	l0+8(FP),K
A	l2+16(FP),M
a2:C	44(K),H;A(H)(E*1),H;L	H,H;R	aa;U	a6;a3:P Hp0(SB);a4:Ak	D,D;U	a4;a5:
l
a6:L	F,F;c	a7;C	12(K),H;A(E)(H*1),H;L	H,H;R	a8;a7:W$32,80(D)
l
a8:C	4(H),N;A(E)(N*1),N;G	N,$1;R	a9;A	H,88a;A	H,K;A$1,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·Fn7470(SB)
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),E;A	88a,H
A	l2+16(FP),M
a9:W$24,H;A(E)(H*1),H;L	H,H;R	a8;U	a7;aa:C	36(H),N;A(E)(N*1),N;L	N,N;c	ad;A	H,76a;C	8(N),F;A	M,H;A(E)(H*1),H;A	H,108a;C	12(N),H;A(E)(H*1),H;A(E)(F*1),F;A	F,60a;L	H,H;A$9844351,K;AM	H,K;A	K,72a;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	108a,K;A	72a,F;A	D,M
B	m+0(FP),D
B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13295(SB);J 24a,D
B	m+0(FP),F
G	40(F),$0;R	a5;B	32(F),E;C	8(D),H;Q(H)(E*1),N;G	N,$1;c	ab;B	F,D
A	l1+12(FP),F
A	l0+8(FP),K
A	76a,H
A	l2+16(FP),M
U	ad;ab:A	D,68a;A	H,116a;B	F,D;A	60a,K;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	D,96a;C	28(D),K;q$-8,K
B	m+0(FP),D
B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a5;B	32(F),E;C	16(D),H;A	96a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B$94489280513,N;B	N,(E)(H*1);L	M,M;c	ac;A	D,92a;B	E,128a;C	20(D),K;B	F,D;A	60a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	92a,D
B	m+0(FP),F
B	128a,E;A	96a,M;ac:C(D)(M*1),H;C	20(H),H;A	H,H;v$0,(E)(H*1);A	116a,H;A$262,(E)(H*1);A	68a,H;A	H,H;A	D,(E)(H*1);B	F,D
A	l1+12(FP),F
A	l0+8(FP),K
A	76a,H
A	l2+16(FP),M
ad:W$24,H;A(E)(H*1),H;L	H,H;R	aa;U	a6

TEXT ·Fn7579(SB),$112-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
B	32(D),E;C	8(F),T;Q(T)(E*1),T;G	T,$7;R	a2;B	·_consts+592(SB),T;Q(T)(E*1),T;AK$2,T;AH	a1;B	·_consts+616(SB),T;A(E)(T*1),T;k	T,$147;AC	a0;B	·_consts+600(SB),T;A(E)(T*1),T;C	2360(T),I;Q(I)(E*1),I;L	I,I;c	a0;W$2352,T;U	ad;a0:Z	S,S;U	ae;a1:B	·_consts+600(SB),T;A(E)(T*1),T;B	·_consts+608(SB),I;A(I)(E*1),I;AB$147,I;C(T)(I*4),I;A	I,I;A(I)(E*1),I;G	I,$-1;R	ab;Z	T,T;U	ad;a2:G	T,$8;R	a4;A	F,M;A(E)(M*1),K;C	16(K),M;A(M)(E*1),M;C	19(M),N;Q(N)(E*1),N;AK$4,N;AH	a4;W$348,M;A(M)(E*1),E;L	E,E;R	a3;A$8726849,K;Z	F,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13880(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E;B	·_consts+584(SB),H;A(H)(E*1),H;U	a5;a3:W$48,K;B D,(g);A K,8a;P ·gcasmFwdFn13655(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aa;B	32(F),E;A	D,H;B	F,D;U	a5;a4:A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn13655(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	aa;B	32(F),E;A	D,H;B	F,D;a5:A	H,96a;C	16(H),M;A(E)(M*1),F;C	20(H),K;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15385(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),F;A	96a,K;C	4(K),H;Q(H)(F*1),H;AK$6,H;AE	a6;A	K,H;A(H)(F*1),M;C-1(M),N;A	N,(F)(H*1);G	M,$1;R	a6;A	D,100a;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	aa;B	32(F),F;A	100a,D;a6:C	20(D),E
A	l3+20(FP),K
A	K,(F)(E*1);C	8(D),E;A$24056021,(F)(E*1);C	24(D),E;A$0,(F)(E*1);C	32(K),E;A(F)(E*1),E;C	32(D),H;A	E,(F)(H*1);C	16(K),E;A(F)(E*1),H;C	28(D),M;A	H,(F)(M*1);L	H,H;c	a7;C	24(H),K;A	D,(F)(K*1);U	a8;a7:W$12,K;A	D,(F)(K*1);a8:A	D,(F)(E*1);a9:
A D,r0+24(FP)
l
aa:Z	D,D
A D,r0+24(FP)
l
ab:C(I)(T*1),O;C	16(O),O;A	O,O;B(E)(O*1),O;C(I)(T*1),S;k	O,$147;R	ac;C(I)(T*1),O;C	24(O),O;A	O,O;A(O)(E*1),O;L	O,O;c	ae;ac:C(I)(T*1),I;C	12(I),I;A	I,I;A(I)(E*1),I;G	I,$-1;R	ab;Z	T,T;ad:A	T,S;ae:
A	M,l2+16(FP)
L	S,S;c	af;A	S,T;A(T)(E*1),T;U	ag;af:
A	F,l1+12(FP)
A$1,K;A$8857045,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E
A	l1+12(FP),F
A	l3+20(FP),H
A	l2+16(FP),M
Z	T,T;ag:A	F,I;A(E)(I*1),I;C	20(I),O;A(E)(O*1),O;L	O,O;c	ah;A	I,84a;A	T,80a;C	16(I),S;A(E)(S*1),S;Z	F,F;Z	K,K;U	aj;ah:Z	D,D
A D,r0+24(FP)
l
ai:AD	O;A	V,S;aj:C	8(I),V;Q(V)(E*1),V;AK$2,V;AH	ak;C	16(S),V;U	al;ak:C	24(S),Y;A(E)(Y*1),K;C	32(S),V;al:C	8(S),Y;Q(Y)(E*1),Y;L	Y,Y;c	ao;A	K,72a;A	V,92a;A	O,76a;A	T,K;A	S,F;A$1,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn7531(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	aa;B	32(E),T;L	D,D;R	am;B	E,D;A	72a,K
A	l3+20(FP),H
A	l2+16(FP),M
A	84a,I;A	76a,O;A	92a,V;B	T,E;Z	F,F;A	80a,T;U	ao;am:C	8(D),I;A(I)(T*1),I;G	I,$24056021;R	an;A	72a,K
A	l3+20(FP),H
A	l2+16(FP),M
A	84a,I;A	76a,O;A	92a,V;B	T,E;A	D,F
B	m+0(FP),D
A	80a,T;U	ao;an:A	D,88a;A	72a,F;W$20,F;A	D,K;B	E,D;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn15424(SB)
B	m+0(FP),D
G	40(D),$0;R	aa;B	32(D),E;A	72a,K
A	l3+20(FP),H
A	l2+16(FP),M
A	80a,T;A	84a,I;A	76a,O;A	92a,V;A	88a,F;ao:G	O,$1;R	ai;A	F,D;U	a9

TEXT ·Fn7657(SB),$176-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
A	80(D),E;A	96(D),H;A	E,M;u	H,E;G	E,$65536;AQ	a0;P Hp0(SB);U	ai;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,l1+12(FP)
A	M,132a;C-16(M),F;A	F,104a;A	F,80(D);A$56,K;B D,(g);A K,8a;P ·gcasmFwdFn38022(SB);J 16a,D;A	D,96a
A	l0+8(FP),F
W$24,F
B	m+0(FP),E
d	32(E),F;A(F),F;A	D,K;A$5800,M;A$1,H;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn13253(SB)
B	m+0(FP),D
G	40(D),$0;R	a1;B	32(D),F
A	l0+8(FP),E
C	20(E),H;A(H)(F*1),H;L	H,H;c	a2;W$16,E;A(E)(F*1),E;AF$5,H;U	a4;a1:Z	D,D
A D,r0+16(FP)
l
a2:A	132a,F;A	F,80(D);A	96a,D
A D,r0+16(FP)
l
a3:W$-32,H;W$32,E;a4:C	8(E),M;A	M,M;Q(F)(M*1),M;L	M,M;c	ah;A	E,100a;A	H,68a;C	24(E),H;A	H,H;A	E,E;A(E)(F*1),E;C	24(E),M;A	M,128a;C	16(E),M;A	M,124a;C	8(E),M;A	M,120a;A	E,E;B	E,144a;A(H)(F*1),F;A	F,92a;A$28,K;B D,(g);A K,8a;P ·gcasmFwdFn38022(SB);J 16a,D;A	D,108a
B	m+0(FP),F
B	32(F),E;A	128a,H;A(H)(E*1),H;C	24(D),M;A	M,128a;A	H,(E)(M*1);A	124a,H;B(H)(E*1),H;C	16(D),N;A	N,124a;B	H,(E)(N*1);A	120a,H;B(H)(E*1),H;C	8(D),T;B	H,(E)(T*1);B	144a,H;B(H)(E*1),K;A	D,H;B	K,(E)(H*1);L	K,K;c	a6;B	K,136a;B	H,144a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	D,116a;C	1(D),K;A	K,88a
B	m+0(FP),D
B D,(g);A K,8a;P ·gcasmFwdFn38022(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;L	D,D;c	a5;A	116a,N;G	N,$-1;c	a5;A	D,84a;B	E,152a;A	D,K;A	88a,M;B	F,D;B	136a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	84a,D
B	m+0(FP),F
B	152a,E;a5:B	144a,N;A	D,(E)(N*1);A	108a,D;A	128a,M;A	124a,N;a6:C	4(D),T;A(T)(E*1),K;L	K,K;c	a8;A	T,120a;A	K,80a;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	D,112a;C	1(D),K;A	K,76a
B	m+0(FP),D
B D,(g);A K,8a;P ·gcasmFwdFn38022(SB);J 16a,D
B	m+0(FP),F
B	32(F),E;L	D,D;c	a7;A	112a,N;G	N,$-1;c	a7;A	D,72a;B	E,160a;A	D,K;A	76a,M;B	F,D;A	80a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	72a,D
B	m+0(FP),F
B	160a,E;a7:A	120a,N;A	D,(E)(N*1);A	108a,D;A	128a,M;A	124a,N;a8:C	20(D),T;A(E)(T*1),T;L	T,T;c	ab;W$16,T;A(E)(T*1),T;L	T,T;c	ab;C	20(D),E;A	E,64a;B	F,D
A	l1+12(FP),K
A	E,F;A$4,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13251(SB);J 24a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	a9;A	D,N;A(N)(H*1),N;U	aa;a9:Z	N,N;aa:A	64a,T;A	T,T;A	N,(H)(T*1);A	108a,D;B	E,F;A	128a,M;A	124a,N;B	H,E;ab:A(E)(N*1),N;L	N,N;c	ae;C	16(D),E;A	E,60a;B	F,D
A	l1+12(FP),K
A	E,F;A$4,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13251(SB);J 24a,D
B	m+0(FP),E
B	32(E),H;L	D,D;c	ac;A	D,N;A(N)(H*1),N;U	ad;ac:Z	N,N;ad:A	60a,T;A	T,T;A	N,(H)(T*1);A	108a,D;B	E,F;A	128a,M;B	H,E;ae:A(E)(M*1),K;L	K,K;c	af;B	F,D
A	l1+12(FP),F
B D,(g);A K,8a;A F,12a;P ·Fn7657(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	a1;B	32(E),N;A	128a,T;A	D,(N)(T*1);A	108a,D;B	E,F;B	N,E;af:A	92a,N;L	N,N;c	ag;C	16(N),T;A(E)(T*1),M;A	132a,T;W$-8,T;A$13,(E)(T*1);A	104a,H;A	H,T;A	D,(E)(T*1);C	20(N),E;B	F,D;A	96a,K;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn13291(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	a1;B	32(D),F;A	100a,E;A	68a,H;U	ah;ag:A	132a,H;W$-8,H;A$13,(E)(H*1);A	104a,H;A	H,M;A	D,(E)(M*1);B	F,D;A	96a,K;A	H,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn13301(SB);J 16a,D
B	m+0(FP),D
G	40(D),$0;R	a1;B	32(D),F;A	100a,E;A	68a,H;ah:G	H,$32;R	a3;U	a2;ai:U	ai

TEXT ·Fn7901(SB),$224-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,136a;C-32(M),H;A	H,80(D);C	28(K),N;A(N)(E*1),K;C-20(M),N;C-16(M),T;A	T,(E)(N*1);C-24(M),N;C-8(M),T;A	T,(E)(N*1);C-28(M),N;C-12(M),T;A	T,(E)(N*1);A	H,N;C-4(M),T;A	T,(E)(N*1);A$8549570,F;A	H,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11538(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a5;B	32(E),N;G	D,$-1;c	a3;A	136a,T;C-16(T),I;A(N)(I*1),I;G	I,$64;R	a2;C-12(T),F;A(F)(N*1),K;G	K,$47;Ad	a0
A	l1+12(FP),D
W$8,D;A$2,(N)(D*1);U	a4;a0:A	F,156a;A	K,116a;C-8(T),F;W$-20,K;q$-8,K;A(F)(N*1),F;A	F,96a;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a5;B	32(F),E;C	16(D),N;A	116a,T;W$-48,T;A	T,(E)(N*1);C	8(D),N;B$0,(E)(N*1);A	D,N;B$94489280513,T;B	T,(E)(N*1);A	136a,N;C-4(N),T;A	156a,I;A(E)(I*1),O;A	80(F),K;C-448(K),S;q$-64,S;A(T)(E*1),T;A	S,80(F);k	O,$48;AH	a1;A$-1,H;U	ai;a1:A	D,128a;A	T,112a;B	O,200a;A	K,92a;A	S,132a;C	64(S),K;A	K,152a;B	F,D;Z	F,F;A	F,M;A$24,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn36905(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	a5;B	32(D),E;A	132a,F;C	416(F),H;A	H,H;B	H,192a;C	160(F),N;A	N,108a;A(H)(E*1),I;C	128(F),O;A	O,144a;C	136(F),S;A	S,140a;A$32,K;A	112a,M;U	a7;a2:B	·_consts+624(SB),T;A(T)(N*1),K;B	E,D;A$2,F;A$8839414,M;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn11514(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;A	136a,T;U	a4;a3:B	·_consts+168(SB),F;A(F)(N*1),K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn7880(SB)
B	m+0(FP),F
G	40(F),$0;R	a5;B	F,E;A	136a,T;a4:A	T,80(E)
l
a5:
l
a6:A	124a,T;A	104a,V;u	V,T;W$256,T
B	m+0(FP),D
A	132a,F;A	108a,N;A	144a,O;A	140a,S;B	168a,K;A	M,I;A	T,M;a7:B	E,208a;B	K,168a;C-256(I),T;At	T;A	T,V;C(I)(F*1),Y;C	160(Y),Y;k	K,V;AC	a9;A	I,104a;A	M,124a;L	T,T;c	a8;B	V,184a;A	Y,K;A	M,F;A	T,M;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB)
B	m+0(FP),D
A	132a,F;B	208a,E;B	168a,K;B	192a,H;A	108a,N;A	104a,I;A	144a,O;A	140a,S;B	184a,V;a8:A(E)(H*1),M;u	I,M;W$256,M;A	M,(E)(H*1);A	O,H;B(E)(H*1),M;z	128(M),T;B	T,(E)(H*1);A	S,H;C	288(F),T;A	T,148a;Ag	V,K;B	K,168a;k	M,$-129;As	DIB;Q	DIB,M;d	M,(E)(H*1);A	152a,K;A	N,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36902(SB)
B	m+0(FP),D
B	32(D),E;B	E,208a;A	108a,K;A	148a,F;A$128,M;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);B	208a,E;B	192a,H;A(H)(E*1),M;W$-128,M;A	M,(E)(H*1);B	168a,N;Af	N,N;R	a6
B	m+0(FP),D
A	132a,F;A	108a,N;A	144a,O;A	140a,S;U	ab;a9:L	K,K;c	aa;A	M,F;B	K,M;A	Y,K;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB)
B	m+0(FP),D
A	132a,F;B	208a,E;B	168a,K;B	192a,H;A	108a,N;A	144a,O;A	140a,S;aa:W	K,(E)(H*1);ab:A(E)(H*1),T;A	96a,I;C	32(I),V;A$32,K;U	ad;ac:A	120a,V;A	100a,Y;u	Y,V;W$256,V
B	m+0(FP),D
A	132a,F;A	108a,N;A	96a,I;A	144a,O;A	140a,S;B	160a,K;A	M,T;ad:B	E,208a;B	K,160a;C-256(T),M;At	M;A	M,Y;C(T)(F*1),I;C	160(I),I;k	K,Y;AC	af;A	T,100a;A	V,120a;L	M,M;c	ae;B	Y,176a;A	I,K;A	V,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB)
B	m+0(FP),D
A	132a,F;B	208a,E;B	160a,K;B	192a,H;A	108a,N;A	100a,T;A	144a,O;A	140a,S;B	176a,Y;ae:A(E)(H*1),M;u	T,M;W$256,M;A	M,(E)(H*1);A	O,H;B(E)(H*1),M;z	128(M),T;B	T,(E)(H*1);A	S,H;C	288(F),T;A	T,148a;Ag	Y,K;B	K,160a;k	M,$-129;As	DIB;Q	DIB,M;d	M,(E)(H*1);A	152a,K;A	N,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn36902(SB)
B	m+0(FP),D
B	32(D),E;B	E,208a;A	108a,K;A	148a,F;A$128,M;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);B	208a,E;B	192a,H;A(H)(E*1),M;W$-128,M;A	M,(E)(H*1);B	160a,N;Af	N,N;R	ac
B	m+0(FP),D
A	132a,F;U	ah;af:L	K,K;c	ag;A	V,F;B	K,M;A	I,K;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB)
B	m+0(FP),D
A	132a,F;B	208a,E;B	160a,K;B	192a,H;ag:W	K,(E)(H*1);ah:W$32,F;A	F,148a;A	152a,K;A$24,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn36907(SB);J 24a,D
B	m+0(FP),D
G	40(D),$0;R	a5;A	128a,K;W$20,K;A	112a,F;C	32(F),E;B	200a,M;d$-32,M;A	148a,H;A	F,N;A	96a,T;A	E,F;B D,(g);A K,8a;A F,12a;B M,16a;A H,24a;A N,28a;A T,32a;P ·gcasmFwdFn36891(SB);J 40a,D
B	m+0(FP),E
G	40(E),$0;R	a5;B	32(E),F;A	92a,K;A	136a,N;A	156a,I;A	D,H;B	F,E;A	128a,D
B	m+0(FP),F
ai:A	K,80(F);L	H,H;R	aj
A	l1+12(FP),K
C	8(K),H;A$262,(E)(H*1);A	K,K;A	D,(E)(K*1);A(E)(I*1),K;C(K)(D*1),D;C-28(D),D;A	D,D;v$0,(E)(D*1);B	F,E;A	N,T;U	a4;aj:A	D,K;B	F,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	a5;B	32(F),D
A	l1+12(FP),K
W$8,K;A$2,(D)(K*1);B	F,E;A	136a,T;U	a4

TEXT ·Fn7923(SB),$128-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,92a;C-32(M),H;A	H,80(D);C	28(K),N;A(N)(E*1),K;C-20(M),N;C-16(M),T;A	T,(E)(N*1);C-24(M),N;C-8(M),T;A	T,(E)(N*1);C-28(M),N;C-12(M),T;A	T,(E)(N*1);A	H,N;C-4(M),T;A	T,(E)(N*1);A$8549570,F;A	H,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11538(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a3;B	32(E),H;G	D,$-1;c	a2;A	92a,N;C-16(N),T;A(T)(H*1),I;L	I,I;R	a0;A	T,100a;B	E,D;A$2,K;A$8998563,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),D
G	40(D),$0;R	a3;B	32(D),H;B	D,E;A	92a,N;A	100a,T;a0:C-12(N),I;A(I)(H*1),I;G	I,$101;R	a1;C-4(N),I;C-8(N),O;A	80(E),K;C-128(K),S;A(H)(I*1),I;A(H)(O*1),O;A(H)(T*1),T;A	S,80(E);Z	D,D;U	a6;a1:B	E,D;A$2,K;A$8998818,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),E
G	40(E),$0;R	a3;B	32(E),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);U	a4;a2:B	·_consts+168(SB),F;A(F)(H*1),K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn7880(SB)
B	m+0(FP),F
G	40(F),$0;R	a3;B	F,E;U	a4;a3:
l
a4:A	92a,D;A	D,80(E)
l
a5:W$3,D;a6:C(D)(I*1),S;A	S,S;Q(S)(H*1),S;L	S,S;c	a9;C(D)(I*1),S;C	1(S),S;A	S,S;Q(S)(H*1),S;L	S,S;c	a8;C(D)(I*1),S;C	2(S),S;A	S,S;Q(S)(H*1),S;L	S,S;c	a7;G	D,$99;R	a5;A$-1,D;U	ad;a7:W$2,D;U	a9;a8:r	D;a9:G	D,$101;c	aa;A$-1,D;U	ad;aa:A	I,76a;A	O,88a;A	T,100a;A	K,84a;C-124(K),N;A	N,96a;A	N,N;B	N,112a;B$0,(H)(N*1);C-116(K),N;A	N,N;B	N,104a;A$0,(H)(N*1);W$-112,K;A	K,72a;B	E,D;Z	F,F;A$102,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmH155(SB)
B	m+0(FP),D
A	96a,K;A	88a,F;A	100a,M;A	76a,H;A	72a,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn37049(SB);J 32a,D
B	m+0(FP),E
G	40(E),$0;R	a3;B	32(E),F;B	112a,H;A(H)(F*1),K;L	K,K;c	ab;A	D,80a;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),E;A	80a,D;B	112a,H;B	E,K;B	F,E;B	K,F;ab:B$0,(F)(H*1);B	104a,K;A$0,(F)(K*1);L	D,D;c	ac;A	80(E),D;C-4(D),K;A	72a,H;A	H,(F)(K*1);C-8(D),M;A	76a,N;A	N,(F)(M*1);W$-9,D;v$0,(F)(D*1);Z	N,N;U	ag;ac:A	84a,K;A	92a,N;A$-1,D;B	F,H;ad:A	K,80(E);L	D,D;R	ae
A	l1+12(FP),D
W$8,D;A$3,(H)(D*1);U	a4;ae:
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);U	a4;af:W$2,N;ag:Q(D)(F*1),T;A(F)(M*1),I;C(N)(I*1),O;A	O,O;Q(O)(F*1),O;A(F)(K*1),S;C(S)(N*1),V;A	V,V;Q(V)(F*1),V;Z	V,O;AB	O,T;v	R9B,(F)(D*1);Q	R9B,T;C(N)(I*1),I;C	1(I),I;A	I,I;Q(I)(F*1),I;C(S)(N*1),O;C	1(O),O;A	O,O;Q(O)(F*1),O;Z	O,I;AB	T,I;v	R10B,(F)(D*1);G	N,$100;R	af;A	80(E),D;W$-4,D;A	H,(F)(D*1);Z	K,K;U	ai;ah:A	H,K;ai:A(F)(D*1),H;W	K,H;A	H,H;v$0,(F)(H*1);A(F)(D*1),H;C(H)(K*1),H;C	1(H),H;A	H,H;v$0,(F)(H*1);A(F)(D*1),H;C(H)(K*1),H;C	2(H),H;A	H,H;v$0,(F)(H*1);A(F)(D*1),H;C(H)(K*1),H;C	3(H),H;A	H,H;v$0,(F)(H*1);C	4(K),H;G	K,$96;R	ah;A$2,K;U	ak;aj:AD	K;r	H;ak:A(F)(D*1),M;W	H,M;A	M,M;v$0,(F)(M*1);G	K,$1;R	aj;Q	R10B,D;AD	D;AJ$31,D;AD	D;A	84a,K;A	92a,N;B	F,H;U	ad

TEXT ·Fn7967(SB),$992-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,68a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(E*1),K;C-12(M),N;C-8(M),T;A	T,(E)(N*1);A	H,N;C-4(M),T;A	T,(E)(N*1);A$8635180,F;A	H,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11538(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a2;B	32(E),N;G	D,$-1;c	a1;A	68a,T;C-8(T),I;A(N)(I*1),I;G	I,$32;c	a0;B	·_consts+624(SB),T;A(T)(N*1),K;B	E,D;A$1,F;A$8839874,M;Z	H,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn11514(SB)
B	m+0(FP),E
G	40(E),$0;R	a2;U	a4;a0:B	E,D;B D,(g);P ·gcasmFwdFn11440(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	a2;B	32(F),E;C	16(D),K;A$32,(E)(K*1);C	8(D),K;B$0,(E)(K*1);A	D,K;B$94489280513,H;B	H,(E)(K*1);A	68a,K;C-4(K),H;A(H)(E*1),H;A	80(F),M;C-128(M),N;A	N,80(F);C-64(M),T;B$0,(E)(T*1);C-56(M),I;B$0,(E)(I*1);C-48(M),O;B$0,(E)(O*1);C-40(M),S;B$0,(E)(S*1);v$1,(E)(T*1);C-96(M),V;B$0,(E)(V*1);C-88(M),V;B$0,(E)(V*1);C-80(M),V;B$0,(E)(V*1);C-72(M),V;B$0,(E)(V*1);B	·_consts+632(SB),V;B(V)(E*1),V;C-32(M),Y;B	V,(E)(Y*1);B	·_consts+640(SB),V;B(V)(E*1),V;C-24(M),Y;B	V,(E)(Y*1);B	·_consts+648(SB),V;B(V)(E*1),V;C-16(M),Y;B	V,(E)(Y*1);B	·_consts+656(SB),V;B(V)(E*1),V;C-8(M),Y;B	V,(E)(Y*1);C	24(H),V;B(V)(E*1),V;C-104(M),Y;B	V,(E)(Y*1);C	16(H),V;B(V)(E*1),V;C-112(M),Y;B	V,(E)(Y*1);C	8(H),V;B(V)(E*1),V;C-120(M),Y;B	V,(E)(Y*1);A	H,H;B(H)(E*1),H;A	N,N;B	H,(E)(N*1);Z	H,H;Z	N,N;U	a6;a1:B	·_consts+168(SB),F;A(F)(N*1),K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn7880(SB)
B	m+0(FP),F
G	40(F),$0;c	a3;a2:
l
a3:B	F,E;a4:A	68a,D;A	D,80(E)
l
a5:AJ$8,V;q$1,V;W$2,H;A	68a,K;A	V,N;a6:C(H)(M*1),V;C-64(V),V;A	V,V;Q(V)(E*1),Y;C(H)(M*1),K;C-128(K),K;A	K,K;Q(K)(E*1),K;W	N,K;u	K,Y;v	R15B,(E)(V*1);C(H)(M*1),K;C-63(K),K;C(H)(M*1),N;C-127(N),N;A	N,N;Q(N)(E*1),N;AJ$8,Y;q$1,Y;W	Y,N;A	K,K;Q(K)(E*1),V;u	N,V;v	R13B,(E)(K*1);G	H,$62;R	a5;A	D,56a;B	E,976a;A	M,60a;A	T,172a;A	I,168a;A	O,164a;A	S,160a;C	20(D),K;A	K,108a;C-64(M),H;A	H,64a;C-4(M),N;A	N,N;A(N)(E*1),N;AJ$3,N;C-22(M),V;A	V,V;s(V)(E*1),V;C-20(M),Y;w$-683901,N,F;A	Y,Y;Q(Y)(E*1),T;y$16,T;q$2031616,T;An	T,V;z(F)(V*1),T;B	T,256a;z(F)(V*1),F;z	1048576(F),F;A(Y)(E*1),V;A	V,104a;B	F,Y;Aa$21,F;B	F,968a;AJ$5,V;A	V,156a;C-15(M),I;C-41(M),O;C-37(M),S;A	S,S;B	S,960a;Q(S)(E*1),S;C-36(M),F;A	F,F;B	F,952a;Q(F)(E*1),V;C-12(M),K;A	K,K;A(K)(E*1),K;A	K,96a;AJ$4,K;A	K,152a;C-16(M),K;A	K,K;Q(E)(K*1),K;A	I,I;A(I)(E*1),D;AU$7,D;q$2097151,D;Q(I)(E*1),I;A	104a,H;AJ$24,H;y$8,K;An	H,K;y$16,I;An	K,I;AU$2,I;q$2097151,I;C-7(M),K;A	K,K;A(K)(E*1),H;AU$6,H;q$2097151,H;C-8(M),F;A	F,F;Q(F)(E*1),F;Q(K)(E*1),K;A	96a,T;AJ$24,T;y$8,F;An	T,F;y$16,K;An	F,K;AU$1,K;q$2097151,K;w$-997805,D,F;y$8,S;y$16,V;w$136657,I,T;B	T,944a;w$666643,H,T;B	T,936a;w$470296,K,T;B	T,928a;C-43(M),T;A	T,92a;A	O,O;B	O,920a;A(O)(E*1),T;A	T,100a;AJ$24,T;An	T,S;An	S,V;AU$2,V;q$2097151,V;d	V,F;B	F,912a;Q(O)(E*1),T;w$470296,D,S;B	S,904a;y$16,T;q$2031616,T;B	T,896a;w$654183,I,V;B	V,888a;A	100a,O;AJ$5,O;A	O,148a;w$654183,D,O;B	O,880a;w$-997805,I,O;B	O,872a;w$666643,K,O;B	O,864a;C-28(M),O;A	O,O;A(O)(E*1),V;A	V,88a;C-24(M),F;A	F,F;Q(F)(E*1),F;C-23(M),S;A	S,S;Q(S)(E*1),S;AJ$6,V;A	V,144a;w$-997805,N,V;B	V,856a;w$136657,H,V;B	V,848a;w$-683901,K,V;B	V,840a;w$136657,N,V;A	88a,T;AJ$24,T;y$8,F;An	T,F;y$16,S;An	F,S;AU$3,S;z(V)(S*1),F;w$-683901,H,T;d	T,F;B	F,832a;Am$-2097152,Y;B	256a,T;Ag	Y,T;B	T,824a;C-49(M),S;C-45(M),V;C-44(M),Y;w$666643,I,T;B	T,816a;w$666643,D,T;B	T,808a;w$470296,I,F;B	F,800a;C-33(M),F;A	F,F;B	F,792a;A(F)(E*1),F;A	F,80a;C-29(M),T;A	T,T;Q(T)(E*1),T;Q(O)(E*1),O;AJ$4,F;A	F,140a;w$-683901,D,F;B	F,784a;w$470296,N,F;B	F,776a;w$654183,H,F;B	F,768a;w$-997805,K,F;B	F,760a;A	80a,F;AJ$24,F;y$8,T;An	F,T;y$16,O;An	T,O;AU$1,O;q$2097151,O;B	O,752a;w$654183,N,F;B	F,744a;w$-997805,H,T;B	T,736a;w$136657,K,T;B	T,728a;C-54(M),T;C-50(M),F;B	952a,O;A(O)(E*1),O;w$136657,D,D;AU$7,O;q$2097151,O;d	O,D;w$-683901,I,I;B	I,720a;w$666643,N,N;B	N,712a;w$470296,H,H;B	H,704a;w$654183,K,K;B	K,696a;C-57(M),O;C-62(M),K;C-58(M),H;A	64a,N;A	N,N;B	N,688a;s(N)(E*1),N;C-63(M),I;A	I,I;B	I,680a;C-60(M),I;A	I,I;B	I,672a;C-61(M),I;A	I,I;B	I,664a;A	K,K;B	K,656a;A(K)(E*1),I;A	I,72a;AJ$24,I;Q(K)(E*1),K;y$16,K;q$2031616,K;An	K,N;B	N,648a;A	72a,K;AJ$5,K;A	K,136a;A	H,H;B	H,640a;Q(H)(E*1),H;y$8,H;An	I,H;C-59(M),I;A	I,I;B	I,632a;C-55(M),I;A	I,I;B	I,624a;C-56(M),I;A	I,I;B	I,616a;A	O,O;B	O,608a;A(O)(E*1),I;Q(O)(E*1),O;y$16,O;An	H,O;AU$2,O;q$2097151,O;B	O,600a;AU$7,I;q$2097151,I;C-52(M),H;A	H,H;B	H,592a;C-53(M),H;A	H,H;B	H,584a;A	T,T;B	T,576a;A(T)(E*1),T;A	T,76a;AJ$4,T;A	T,132a;A	76a,H;AJ$24,H;A	F,F;B	F,568a;Q(F)(E*1),F;y$8,F;An	H,F;C-51(M),H;A	H,H;B	H,560a;C-47(M),H;A	H,H;B	H,552a;C-48(M),H;A	H,H;B	H,544a;A	S,S;B	S,536a;A(S)(E*1),H;A	H,84a;AJ$6,H;A	84a,K;AJ$24,K;Q(S)(E*1),S;y$16,S;An	F,S;AU$1,S;q$2097151,S;A	Y,F;B	F,528a;Q(F)(E*1),Y;y$16,Y;A	V,V;B	V,520a;Q(V)(E*1),V;y$8,V;An	K,V;An	V,Y;AU$3,Y;B	808a,K;d	Y,K;B	800a,V;d	V,K;B	K,808a;A	92a,V;A	V,V;B	V,512a;s(V)(E*1),Y;B	896a,V;An	V,Y;B	904a,V;d	Y,V;C-46(M),Y;A	Y,Y;B	Y,504a;C-42(M),Y;A	Y,Y;B	Y,496a;C-39(M),Y;A	Y,Y;B	Y,488a;C-40(M),Y;A	Y,Y;B	Y,480a;C-38(M),Y;A	Y,Y;B	Y,472a;C-34(M),Y;A	Y,Y;B	Y,464a;W$-35,M;A	M,M;B	M,456a;A	56a,M;C	44(M),Y;A	Y,128a;C	36(M),Y;A	Y,124a;C	28(M),Y;A	Y,120a;A	108a,Y;A	Y,Y;B	Y,448a
A	l1+12(FP),Y
C	8(Y),F;A	F,116a;A	Y,Y;B	Y,440a;W$52,M;A	M,112a;A	156a,M;q$2097151,M;B	968a,Y;d	Y,M;w$-683901,M,Y;w$-997805,M,F;B	F,968a;w$136657,M,E;w$470296,M,T;B	T,904a;w$654183,M,N;B	N,896a;w$666643,M,M;d	S,M;A	152a,S;q$2097151,S;w$654183,S,O;B	912a,N;d	O,N;B	944a,O;d	O,N;B	936a,O;d	O,N;B	928a,O;z(O)(N*1),T;z(O)(N*1),N;z	1048576(N),N;w$666643,S,O;d	V,O;B	888a,V;z(V)(O*1),F;z(V)(O*1),O;z	1048576(O),O;B	O,264a;w$470296,S,V;AU$21,O;d	Y,T;B	N,Y;Am$-2097152,N;Ag	N,T;B$17592183947264,N;B	264a,K;Am	K,N;Ag	N,F;w$136657,S,K;B	K,944a;w$-683901,S,N;B	752a,K;d	N,K;B	744a,N;d	N,K;B	736a,N;d	N,K;B	728a,N;d	N,K;B	K,936a;w$-997805,S,N;d	N,D;B	720a,N;d	N,D;B	712a,N;d	N,D;B	704a,N;d	N,D;B	696a,N;d	N,D;Aa$21,Y;z(Y)(D*1),N;z(D)(Y*1),D;z	1048576(D),D;B	D,S;Aa$21,D;B	D,928a;Am$-2097152,S;Ag	S,N;A	148a,S;q$2097151,S;B	880a,Y;d	Y,S;d	V,S;B	872a,V;d	V,S;B	864a,V;d	V,S;z(S)(O*1),V;z(O)(S*1),O;z	1048576(O),O;B	O,S;Aa$21,O;z(O)(T*1),Y;z(T)(O*1),T;z	1048576(T),T;z(E)(V*1),O;Am$-2097152,S;Ag	S,O;B	T,S;Aa$21,T;z(T)(N*1),V;z(N)(T*1),N;z	1048576(N),N;B	N,T;Aa$21,N;w$666643,N,E;B	E,912a;w$470296,N,E;B	E,888a;w$654183,N,E;B	E,880a;w$-997805,N,E;B	E,872a;w$136657,N,E;B	E,864a;w$-683901,N,N;B	N,800a;Am$-2097152,S;Ag	S,Y;B	Y,752a;Am$-2097152,T;Ag	T,V;B	V,744a;A	144a,T;q$2097151,T;B	856a,S;d	S,T;B	848a,S;d	S,T;B	840a,S;z(S)(T*1),V;z(T)(S*1),T;z	1048576(T),T;B	T,S;Aa$21,T;B	832a,N;z(T)(N*1),E;z(T)(N*1),N;z	1048576(N),N;B	N,T;Aa$21,N;B	824a,D;d	N,D;Am$-2097152,T;Ag	T,E;w$136657,D,N;w$-683901,E,T;w$-683901,D,K;d	O,K;Am$-2097152,S;Ag	S,V;B	V,856a;w$654183,D,O;w$-997805,E,S;w$-997805,D,V;w$136657,E,Y;B	Y,848a;w$666643,D,Y;B	Y,840a;w$470296,E,Y;B	Y,832a;w$470296,D,D;d	M,D;w$654183,E,M;d	M,D;w$666643,E,M;d	I,M;B	M,824a;q$2097151,H;B	816a,I;z(I)(H*1),E;z(I)(H*1),H;z	1048576(H),H;B	H,I;AU$21,H;B	808a,Y;z(Y)(H*1),M;z(H)(Y*1),H;z	1048576(H),H;B	H,Y;AU$21,H;d	H,F;B	968a,H;d	H,F;d	N,F;z(F)(T*1),H;z(F)(T*1),F;z	1048576(F),F;B	F,N;Aa$21,F;z(K)(F*1),T;z(K)(F*1),F;z	1048576(F),F;B$8796090925056,K;Am	I,K;Ag	K,E;B	904a,K;d	E,K;d	O,K;d	S,K;B$9223372036852678656,I;Am	Y,I;Ag	I,M;B	896a,I;d	I,M;d	V,M;B	848a,I;d	I,M;Am$-2097152,N;Ag	N,H;B	H,968a;B	F,N;Am$-2097152,F;Ag	F,T;B	T,904a;Aa$21,N;B	752a,F;d	N,F;B	F,896a;A	140a,N;q$2097151,N;B	784a,I;d	I,N;B	944a,I;d	I,N;B	776a,I;d	I,N;B	768a,I;d	I,N;B	760a,I;z(I)(N*1),O;z(N)(I*1),N;z	1048576(N),N;B	N,I;Aa$21,N;B	936a,S;z(N)(S*1),V;z(S)(N*1),N;z	1048576(N),N;B	N,S;Aa$21,N;B	856a,Y;d	Y,N;Am$-2097152,S;Ag	S,V;w$136657,N,S;d	S,K;w$-683901,V,S;z(S)(K*1),Y;z(S)(K*1),K;z	1048576(K),K;w$-683901,N,S;d	S,M;B	K,S;Aa$21,K;z(M)(K*1),E;z(M)(K*1),K;z	1048576(K),K;Am$-2097152,I;Ag	I,O;B	928a,M;d	O,M;w$654183,N,I;B	I,944a;w$-997805,V,O;B	O,936a;w$136657,M,F;B	F,928a;w$-997805,N,T;d	T,D;w$136657,V,T;d	T,D;w$-683901,M,T;d	T,D;B	D,856a;w$666643,N,T;B	600a,D;d	T,D;w$470296,V,T;d	T,D;w$654183,M,T;z(D)(T*1),F;z(D)(T*1),D;z	1048576(D),D;w$470296,N,N;B	824a,T;d	T,N;w$654183,V,T;d	T,N;w$-997805,M,T;d	T,N;B	D,T;Aa$21,D;z(D)(N*1),O;z(N)(D*1),D;z	1048576(D),D;w$666643,M,N;B	648a,I;z(N)(I*1),H;z(N)(I*1),N;z	1048576(N),N;w$666643,V,I;w$470296,M,M;B	N,V;Aa$21,N;Am$-2097152,V;Ag	V,H;B	912a,V;d	V,H;B	H,V;Aa$21,H;B	H,912a;B	880a,H;d	H,F;Am$-2097152,T;Ag	T,F;B	872a,H;d	O,H;B	D,T;Am$-2097152,D;Ag	D,H;Aa$21,T;Am$-2097152,S;Ag	S,Y;B	K,D;Am$-2097152,K;Ag	K,E;Aa$21,D;B	968a,K;d	K,D;B	D,968a;q$2097151,V;B	V,880a;A	132a,K;q$2097151,K;B	840a,O;d	O,K;B	832a,O;d	O,K;B	944a,O;d	O,K;B	936a,O;d	O,K;B	928a,O;z(O)(K*1),S;z(K)(O*1),K;z	1048576(K),K;B	K,O;Aa$21,K;B	856a,V;z(K)(V*1),D;z(K)(V*1),K;z	1048576(K),K;B	864a,V;d	V,S;Am$-2097152,O;Ag	O,S;d	S,T;B	800a,O;d	O,D;B	K,O;Am$-2097152,K;Ag	K,D;Aa$21,O;z(Y)(O*1),K;A	136a,O;q$2097151,O;d	O,I;d	I,M;z(N)(M*1),I;z(M)(N*1),M;z	1048576(M),M;B	888a,N;d	I,N;B	M,I;Am$-2097152,M;Ag	M,N;B	912a,M;d	N,M;Aa$21,I;d	I,F;B	M,N;Aa$21,M;d	M,F;B	F,M;Aa$21,F;d	H,F;B	F,H;Aa$21,F;d	T,F;B	F,T;Aa$21,F;d	F,D;B	D,F;Aa$21,D;d	K,D;B	D,K;Aa$21,D;d	E,D;B	D,I;Aa$21,D;B	968a,O;d	O,D;B	D,O;Aa$21,D;B	904a,S;d	S,D;B	D,S;Aa$21,D;B	896a,V;d	V,D;B	D,V;Aa$21,D;B	744a,Y;d	Y,D;B	D,208a;Aa$21,D;w$666643,D,E;B	880a,Y;d	E,Y;B	Y,248a;B	Y,E;AU$8,Y;B	Y,432a;w$470296,D,Y;q$2097151,N;d	Y,N;B	E,Y;Aa$21,E;d	E,N;B	N,304a;B	N,E;AU$11,N;B	N,424a;AU$3,E;AU$16,Y;q$31,Y;B	304a,N;y$5,N;An	Y,N;w$654183,D,Y;q$2097151,M;d	Y,M;B	304a,Y;Aa$21,Y;d	Y,M;B	M,240a;B	M,Y;AU$6,M;B	M,416a;y$2,Y;B	304a,M;q$1572864,M;AU$19,M;An	M,Y;w$-997805,D,M;q$2097151,H;d	M,H;B	240a,M;Aa$21,M;d	M,H;B	H,296a;B	H,M;AU$9,H;B	H,408a;AU$1,M;B	M,400a;B	296a,M;y$7,M;B	240a,H;q$2080768,H;AU$14,H;An	M,H;w$136657,D,M;q$2097151,T;d	T,M;B	296a,T;Aa$21,T;d	T,M;B	M,288a;B	M,T;AU$12,M;B	M,392a;AU$4,T;B	T,384a;B	288a,T;y$4,T;B	296a,M;q$1966080,M;AU$17,M;An	M,T;w$-683901,D,D;q$2097151,F;d	F,D;B	288a,F;B	F,M;Aa$21,F;d	F,D;B	D,F;AU$7,D;B	D,376a;z(F)(F*1),D;q$1048576,M;AU$20,M;An	D,M;q$2097151,K;B	F,D;Aa$21,F;d	K,F;B	F,280a;B	F,K;AU$10,F;AU$2,K;B	K,368a;B	280a,K;y$6,K;q$2064384,D;AU$15,D;An	K,D;q$2097151,I;B	280a,K;Aa$21,K;d	I,K;B	K,232a;B	K,I;AU$13,K;B	K,360a;AU$5,I;B	I,352a;q$2097151,O;B	232a,I;Aa$21,I;d	O,I;B	I,224a;B	232a,O;y$3,O;B	280a,K;q$1835008,K;AU$18,K;An	O,K;B	I,O;AU$8,I;q$2097151,S;Aa$21,O;d	S,O;B	O,272a;B	O,S;AU$11,O;B	O,344a;AU$3,S;B	S,336a;B	224a,S;AU$16,S;q$31,S;B	272a,O;y$5,O;An	S,O;B	O,192a;q$2097151,V;B	272a,S;Aa$21,S;d	V,S;B	S,216a;B	S,V;AU$6,S;B	S,328a;y$2,V;B	272a,S;q$1572864,S;AU$19,S;An	S,V;B	V,184a;B	216a,S;Aa$21,S;B	208a,V;q$2097151,V;d	S,V;B	V,200a;AU$17,V;B	V,320a;B	200a,V;AU$9,V;B	V,312a;B	200a,V;y$7,V;B	216a,O;q$2080768,O;AU$14,O;An	V,O;B	O,176a;B	208a,V;W	V,S;AJ$1,S;A	S,156a;B	688a,V;B	248a,S;B	976a,O;v	R12B,(O)(V*1);B	680a,S;B	432a,V;v	R13B,(O)(S*1);B	672a,S;B	424a,V;v	R13B,(O)(S*1);B	664a,S;v	DL,(O)(S*1);B	656a,S;v	R8B,(O)(S*1);B	640a,N;B	416a,S;v	R12B,(O)(N*1);B	632a,N;v	R15B,(O)(N*1);B	624a,N;B	408a,S;v	R12B,(O)(N*1);B	616a,N;B	400a,S;v	R12B,(O)(N*1);B	608a,N;v	SIB,(O)(N*1);B	592a,H;B	392a,N;v	R8B,(O)(H*1);B	584a,H;B	384a,N;v	R8B,(O)(H*1);B	576a,H;v	R9B,(O)(H*1);B	568a,H;B	376a,N;v	R8B,(O)(H*1);B	560a,H;v	DIB,(O)(H*1);B	552a,H;v	CL,(O)(H*1);B	544a,F;B	368a,H;v	SIB,(O)(F*1);B	536a,F;v	AL,(O)(F*1);B	528a,D;B	360a,F;v	CL,(O)(D*1);B	520a,D;B	352a,F;v	CL,(O)(D*1);B	512a,D;B	224a,F;v	CL,(O)(D*1);B	504a,D;v	BL,(O)(D*1);B	496a,D;v	R10B,(O)(D*1);B	488a,D;B	344a,F;v	CL,(O)(D*1);B	480a,D;B	336a,F;v	CL,(O)(D*1);B	920a,D;B	192a,F;v	CL,(O)(D*1);B	960a,D;B	328a,F;v	CL,(O)(D*1);B	472a,D;B	184a,F;v	CL,(O)(D*1);B	792a,D;B	320a,F;v	CL,(O)(D*1);B	464a,D;B	312a,F;v	CL,(O)(D*1);B	952a,D;B	176a,F;v	CL,(O)(D*1);B	456a,D;A	156a,F;v	CL,(O)(D*1);A	160a,D;B(D)(O*1),D;A	128a,F;B	D,(O)(F*1);A	164a,D;B(D)(O*1),D;A	124a,F;B	D,(O)(F*1);A	168a,D;B(D)(O*1),D;A	120a,F;B	D,(O)(F*1);A	172a,D;B(D)(O*1),D;B	448a,F;B	D,(O)(F*1);A	60a,D
B	m+0(FP),E
A	D,80(E);A	116a,D;A$262,(O)(D*1);B	440a,D;A	56a,F;A	F,(O)(D*1);A	112a,D;v$0,(O)(D*1);U	a4

TEXT ·Fn8198(SB),$104-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),H;A	H,88a;C-16(H),N;A	N,80(D);C	16(K),N;C-8(H),T;C	28(K),I;A(N)(E*1),N;B$0,(E)(T*1);A(I)(E*1),I;C-3(I),O;G	O,$-3;AC	ah
A	F,l1+12(FP)
A	N,72a;A	T,92a;C	56(K),O;Q(O)(E*1),O;C	48(K),S;G	O,$6;R	a0;A	S,O;A(O)(E*1),O;U	a1;a0:
A	K,l0+8(FP)
A	I,68a;A	S,84a;A	S,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11520(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ak;L	D,D;c	af;B	32(E),H
A	l1+12(FP),F
A	l0+8(FP),K
A	72a,N;A	92a,T;A	68a,I;B	H,E;A	D,O
B	m+0(FP),D
A	88a,H;a1:C	16(O),S;A(S)(E*1),S;G	I,$1;R	a2;A$1,K;U	a7;a2:C	72(K),I;Q(I)(E*1),I;W$64,K;G	I,$4;c	a6;G	I,$1;R	a3;B$0,(E)(T*1);A$1,K;U	a7;a3:A	O,80a;A	S,64a;A	K,76a;C-8(H),F;A$2,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11526(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ak;L	D,D;c	a5;A	72a,H;W$-4128,H;A	H,H;B	32(E),N;A(H)(N*1),H;L	H,H;c	a4;B	E,D
A	l1+12(FP),F
A	92a,T;A	80a,O;A	64a,S;B	N,E;A	H,N;A	88a,H;U	aa;a4:B	E,D;U	a8;a5:A	76a,D;A$1,F;A$2,K;U	ag;a6:A	K,I;B(E)(I*1),I;B	I,(E)(T*1);Z	K,K;a7:W$-4128,N;A	N,N;A(E)(N*1),N;L	N,N;R	a9;a8:Z	K,K;A$9022530,F;A	K,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
G	40(E),$0;R	ak;B	E,D;A	88a,H;U	aj;a9:L	K,K;R	ab;aa:B(E)(T*1),T;Af	T,T;Ah	ac;A	S,S;k	T,S;CMOVQCS	T,S;ab:L	S,S;R	ad;ac:C	8(F),K;A$4,(E)(K*1);A	F,F;B$0,(E)(F*1);U	aj;ad:C	20(O),F;A	N,K;A	S,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11217(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ak;B	32(E),F;L	D,D;AQ	ae
A	l1+12(FP),D
W$8,D;A$2,(F)(D*1);B	E,D;A	88a,H;U	aj;ae:
A	l1+12(FP),K
C	8(K),H;A$4,(F)(H*1);A	K,K;A	D,D;B	D,(F)(K*1);B	E,D;A	88a,H;U	aj;af:A	84a,D;A$4,F;A$1,K;ag:A$9,H;U	ai;ah:A$1,K;A$2,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	ak;B	D,E;A$1,H;Z	K,K;Z	F,F;Z	D,D;ai:Z	M,M;A	D,N;B	E,D;A	K,E;A	H,K;A	F,T;A	E,F;A	T,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	ak;B	E,D;A	88a,H;aj:A	H,80(D)
l
ak:
l

TEXT ·Fn873(SB),$0-28
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
B	32(D),E;B	·_consts+8(SB),N;A(N)(E*1),N;L	N,N;R	a0;A$27969728,D;U	ae;a0:B	·_consts+16(SB),N;A(N)(E*1),N;L	N,N;R	a1;A$27969744,D;U	ae;a1:B	·_consts+24(SB),N;A(N)(E*1),N;L	N,N;R	a2;A$27969760,D;U	ae;a2:B	·_consts+32(SB),N;A(N)(E*1),N;L	N,N;R	a3;A$27969776,D;U	ae;a3:B	·_consts+40(SB),N;A(N)(E*1),N;L	N,N;R	a4;A$27969792,D;U	ae;a4:B	·_consts+48(SB),N;A(N)(E*1),N;L	N,N;R	a5;A$27969808,D;U	ae;a5:B	·_consts+56(SB),N;A(N)(E*1),N;L	N,N;R	a6;A$27969824,D;U	ae;a6:B	·_consts+64(SB),N;A(N)(E*1),N;L	N,N;R	a7;A$27969840,D;U	ae;a7:B	·_consts+72(SB),N;A(N)(E*1),N;L	N,N;R	a8;A$27969856,D;U	ae;a8:B	·_consts+80(SB),N;A(N)(E*1),N;L	N,N;R	a9;A$27969872,D;U	ae;a9:B	·_consts+88(SB),N;A(N)(E*1),N;L	N,N;R	aa;A$27969888,D;U	ae;aa:B	·_consts+96(SB),N;A(N)(E*1),N;L	N,N;R	ab;A$27969904,D;U	ae;ab:B	·_consts+104(SB),N;A(N)(E*1),N;L	N,N;R	ac;A$27969920,D;U	ae;ac:B	·_consts+112(SB),N;A(N)(E*1),N;L	N,N;R	ad;A$27969936,D;U	ae;ad:B	·_consts+120(SB),N;A(N)(E*1),N;L	N,N;R	af;A$27969952,D;ae:C	16(D),N;A$0,(E)(N*1);C	12(D),N;A	H,(E)(N*1);C	8(D),H;A	M,(E)(H*1);C	4(D),H;A	F,(E)(H*1);A	D,F;A	K,(E)(F*1);U	ah;af:B	·_consts+128(SB),N;A(N)(E*1),N;L	N,N;c	ag;Z	D,D;U	ai;ag:B	·_consts+136(SB),N;A	H,(E)(N*1);B	·_consts+144(SB),H;A	M,(E)(H*1);B	·_consts+152(SB),H;A	F,(E)(H*1);B	·_consts+128(SB),F;A	K,(E)(F*1);ah:A$1,D;ai:
A D,r0+24(FP)
l

TEXT ·Fn8734(SB),$104-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;C	28(K),H;A(E)(H*1),H;G	H,$1;R	ae
A	F,l1+12(FP)
C	56(K),H;Q(H)(E*1),H;W$48,K;A	K,68a;G	H,$6;R	a0;A	K,H;A(H)(E*1),H;L	H,H;R	a1;Z	K,K;U	a2;a0:A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11520(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ag;L	D,D;c	ad;B	32(E),F;A	D,H;B	F,E
B	m+0(FP),D
a1:A	H,72a;C	16(H),F;A(E)(F*1),F;A	F,80a;C	20(H),K;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	80a,F;G	D,F;R	ac
B	m+0(FP),D
B	32(D),E;A	72a,K;a2:A	K,64a;d	·_consts+664(SB),E;A(E),K;A$8827380,F;A$12,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13251(SB);J 24a,D
B	m+0(FP),E
B	32(E),H;L	D,D;R	a3;Z	F,F;U	a4;a3:A	D,F;A(F)(H*1),F;W$20,F;A	F,F;A(F)(H*1),F;B	·_consts+584(SB),K;A(K)(H*1),K;L	F,F;R	a4;A	K,F;a4:L	F,F;R	a5
A	l1+12(FP),K
A$2,D;U	a7;a5:
A	l1+12(FP),K
A	K,M;A	F,(H)(M*1);C	4(F),M;Q(M)(H*1),M;AK$6,M;AH	a6;A$6,D;U	a7;a6:A	F,F;r(H)(F*1);A$262,D;a7:C	8(K),F;A	F,84a;A	D,(H)(F*1);B	E,D;B D,(g);P ·gcasmFwdFn11438(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	ag;A	D,76a;B	32(F),E;C	16(D),N;A$12,(E)(N*1);C	8(D),N;B$0,(E)(N*1);A	D,N;B	N,88a;B$94489280513,T;B	T,(E)(N*1);C	32(D),N;v$0,(E)(N*1);B	·_consts+672(SB),N;B(E)(N*1),N;C	20(D),T;B	N,(E)(T*1);B	·_consts+680(SB),N;A(N)(E*1),N;C	28(D),T;A	N,(E)(T*1);A	D,K;A$1,M;A$16,H;B	F,D;A	64a,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn13409(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ag;B	32(E),F;A	76a,K;C	4(K),H;A(H)(F*1),H;q$64,H;G	D,$-1;R	aa;L	H,H;R	a8;B	88a,H;A(F)(H*1),M;C-1(M),N;A	N,(F)(H*1);G	M,$1;R	a8;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;B	32(D),F;B	D,E;a8:
A	l1+12(FP),H
C	9(H),M;Q(M)(F*1),M;L	M,M;c	a9;A	H,H;A(F)(H*1),M;A(F)(M*1),N;C-1(N),T;A	T,(F)(M*1);G	N,$1;R	a9;A(F)(H*1),K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	ag;B	32(F),F;a9:A	84a,D;A$2,(F)(D*1)
l
aa:L	H,H;R	ab;B	88a,H;A(F)(H*1),M;C-1(M),N;A	N,(F)(H*1);G	M,$1;R	ab;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),F
G	40(F),$0;R	ag;ab:
l
ac:
B	m+0(FP),E
ad:B	E,D;A$9,F;A$1,E;A$16,K;A	68a,H;U	af;ae:A$1,K;A	K,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	ag;A$1,F;Z	E,E;Z	K,K;Z	H,H;af:Z	M,M;A	H,N;A	K,H;A	F,K;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	ag
l
ag:
l

TEXT ·Fn8769(SB),$120-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),M;A	M,68a;C-48(M),H;A	H,80(D);C	28(K),N;A(E)(N*1),N;G	N,$2;R	a8
A	F,l1+12(FP)
A	H,88a;C	56(K),N;Q(N)(E*1),N;C	48(K),T;G	N,$6;R	a0;A	T,N;A(N)(E*1),N;U	a2;a0:
A	K,l0+8(FP)
A	T,84a;A	T,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11520(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ab;L	D,D;R	a1;A$1,D;A	84a,F;U	a7;a1:B	32(E),H
A	l1+12(FP),F
A	l0+8(FP),K
A	68a,M;B	H,E;A	D,N
B	m+0(FP),D
A	88a,H;a2:C	72(K),T;Q(T)(E*1),T;W$64,K;G	T,$6;R	a3;A	K,T;A(E)(T*1),T;U	a4;a3:A	K,80a;A	N,76a;A$2,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11520(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ab;L	D,D;c	a6;B	32(E),H;A	68a,M;A	76a,N;B	H,E;A	D,T
B	m+0(FP),D
A	88a,H;a4:C-8(M),I;B$0,(E)(I*1);C-16(M),I;B$0,(E)(I*1);C-24(M),I;A	I,100a;B$0,(E)(I*1);C-32(M),I;A	I,96a;B$0,(E)(I*1);C-40(M),I;A	I,92a;B$0,(E)(I*1);A	H,I;B	I,104a;B$0,(E)(I*1);C	20(N),K;C	20(T),F;A	H,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn14102(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ab;L	D,D;R	a5;B	32(E),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);U	aa;a5:A	D,72a;B	E,D;B D,(g);P ·gcasmFwdFn13254(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	ab;B	32(F),E
A	l1+12(FP),K
C	8(K),N;A$775,(E)(N*1);A	K,N;A	D,(E)(N*1);B	104a,N;d	N,E;J(E),H;B	F,D;A$9116005,F;A$6,M;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	68a,N;W$-44,N;d	N,E;J(E),H
A	l1+12(FP),K
A$8747107,F;A$6,M;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	92a,N;d	N,E;J(E),H
A	l1+12(FP),K
A$8635301,F;A$7,M;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	68a,N;W$-36,N;d	N,E;J(E),H
A	l1+12(FP),K
A$8424457,F;A$7,M;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	96a,N;d	N,E;J(E),H
A	l1+12(FP),K
A$8711991,F;A$6,M;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	68a,N;W$-28,N;d	N,E;J(E),H
A	l1+12(FP),K
A$8683834,F;A$7,M;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	100a,N;d	N,E;J(E),H
A	l1+12(FP),K
A$8424339,F;A$7,M;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	32(D),E;A	68a,N;W$-20,N;d	N,E;J(E),H
A	l1+12(FP),K
A$8424331,F;A$7,M;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
G	40(D),$0;R	ab
A	l1+12(FP),K
A$9047363,F;A$8,M;A	72a,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),E
G	40(E),$0;R	ab;U	aa;a6:A$2,D;A	80a,F;a7:A$9,K;A$4,H;U	a9;a8:A$2,K;A	K,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	ab;B	D,E;A$1,K;Z	D,D;Z	H,H;Z	F,F;a9:Z	M,M;A	F,N;A	D,F;B	E,D;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	ab;aa:A	68a,D;A	D,80(E)
l
ab:
l

TEXT ·Fn9009(SB),$96-20
X
B m+0(FP),D
J l0+8(FP),K
A	80(D),K;A	K,56a;C-1568(K),F;A	F,72a;A	F,80(D);W$-1536,K;A	K,76a;B D,(g);A K,8a;P ·gcasmFwdFn14096(SB);J 16a,D;G	D,$-1;R	a0;A$9407438,F;U	a5;a0:
A	l0+8(FP),E
C-109(E),H;G	H,$1;AI	a2;G	E,$109;R	a1;A	56a,K;C-512(K),F;U	a5;a1:G	E,$110;R	a7;A	56a,K;C-1280(K),F;U	a5;a2:G	E,$114;R	a3;A	56a,K;C-1024(K),F;U	a5;a3:G	E,$115;R	a4;A	76a,F;U	a5;a4:G	E,$118;R	a7;A	56a,K;C-768(K),F;a5:A	F,68a
B	m+0(FP),D
A	F,K;B D,(g);A K,8a;P ·gcasmFwdFn37997(SB);J 16a,D;A	D,64a;C	28(D),K;q$-8,K
B	m+0(FP),D
B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a8;B	32(F),E;C	16(D),H;A	64a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B$94489280513,N;B	N,(E)(H*1);L	M,M;c	a6;A	D,60a;B	E,80a;C	20(D),K;B	F,D;A	68a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	60a,D
B	m+0(FP),F
B	80a,E;A	64a,M;a6:C(D)(M*1),K;C	20(K),K;A	K,K;v$0,(E)(K*1);U	aa;a7:
B	m+0(FP),D
B	32(D),E;A	56a,H;C-1552(H),N;A	N,N;C-512(H),T;A	T,(E)(N*1);C-1556(H),N;C-768(H),T;A	T,(E)(N*1);C-1560(H),N;C-1024(H),T;A	T,(E)(N*1);C-1564(H),N;W$-1280,H;A	H,(E)(N*1);A	72a,M;A	M,H;A	76a,N;A	N,(E)(H*1);Z	K,K;A$8612395,F;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13852(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;c	a9;a8:Z	D,D
A D,r0+16(FP)
l
a9:B	E,F;aa:A	56a,E;A	E,80(F)
A D,r0+16(FP)
l

TEXT ·Fn9142(SB),$144-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
B	32(D),E;A	80(D),H;A	H,104a;C-32(H),N;A	N,80(D);C-8(H),T;B$0,(E)(T*1);C-16(H),I;B$0,(E)(I*1);C	28(K),O;A(O)(E*1),O;G	O,$2;AH	ab
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,88a;A	T,124a;A	I,120a;L	O,O;c	a2;C	56(K),O;Q(E)(O*1),O;G	O,$3;R	a1;A	80(D),M;C-16(M),N;A	N,80(D);G	H,$16;c	a0;A	M,92a;W$-16,H;A	H,72a;C-8(M),H;C-8(M),N;A	N,116a;B$0,(E)(N*1);Z	K,K;A$1000,F;A	H,M;B D,(g);A K,8a;B F,16a;A M,24a;P ·gcasmFwdFn37745(SB);J 32a,D
B	m+0(FP),E
B	32(E),H;A	116a,N;B(N)(H*1),N;A	72a,T;A	T,T;B	N,I;AU$1,N;B$-8543223759426509416,D;B	E,F;MULQ	N;AU$28,E;w$1000000000,E,N;Ag	N,I;A	I,N;A$2199023256,I;BE	I,N;AU$41,N;B	E,(H)(T*1);A	124a,E;B	N,(H)(E*1);B	F,D
A	l1+12(FP),F
A	92a,M;A	E,T;A	120a,I;B	H,E;A	104a,H;a0:A	M,80(D);U	a9;a1:G	O,$2;R	a4;a2:A	80(D),O;C-16(O),S;A	S,80(D);G	H,$16;c	a3;A	O,96a;W$-16,H;A	H,80a;C-8(O),H;A	H,116a;B$0,(E)(H*1);C-8(O),M;Z	K,K;A$1000,F;B D,(g);A K,8a;B F,16a;A M,24a;P ·gcasmFwdFn37745(SB);J 32a,D
B	m+0(FP),E
B	32(E),H;A	116a,N;B(N)(H*1),N;A	80a,T;A	T,T;B	N,I;AU$1,N;B$-8543223759426509416,D;B	E,F;MULQ	N;AU$28,E;w$1000000000,E,N;Ag	N,I;A	I,N;A$2199023256,I;BE	I,N;AU$41,N;B	E,(H)(T*1);A	124a,E;B	N,(H)(E*1);B	F,D
A	l1+12(FP),F
A	l2+16(FP),M
A	88a,N;A	E,T;A	120a,I;A	96a,O;B	H,E;A	104a,H;a3:A	O,80(D);U	a6;a4:W$48,K;A	K,112a;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11523(SB);J 16a,D
B	m+0(FP),E
G	40(E),$0;R	ae;G	D,$2;c	aa;A	80(E),M;C-16(M),H;B	32(E),N;A	H,80(E);A	104a,H;G	H,$16;c	a5;A	D,108a;A	M,100a;W$-16,H;A	H,84a;C-8(M),H;C-8(M),T;A	T,116a;B$0,(N)(T*1);B	E,D;Z	K,K;A$1000,F;A	H,M;B D,(g);A K,8a;B F,16a;A M,24a;P ·gcasmFwdFn37745(SB);J 32a,D
B	m+0(FP),E
B	32(E),N;A	116a,H;B(H)(N*1),H;A	84a,T;A	T,T;B	H,I;AU$1,H;B$-8543223759426509416,D;B	E,F;MULQ	H;AU$28,E;w$1000000000,E,H;Ag	H,I;A	I,H;A$2199023256,I;BE	I,H;AU$41,H;B	E,(N)(T*1);A	124a,E;B	H,(N)(E*1);A	108a,D;B	F,E;A	104a,H;A	100a,M;a5:A	M,80(E);L	D,D;R	a8;B	E,D
A	l1+12(FP),F
A	l2+16(FP),M
A	124a,T;A	120a,I;B	N,E;A	88a,N;a6:L	M,M;c	a7;B(E)(I*1),F;B	F,128a;B D,(g);P ·gcasmFwdFn166(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	ae;B	128a,K;A	D,E;B	F,D;A	E,F;B D,(g);B K,8a;A F,16a;P ·gcasmFwdFn359(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;A	D,76a;B	E,D;B D,(g);P ·gcasmFwdFn13254(SB);J 8a,D
B	m+0(FP),F
G	40(F),$0;R	ae;B	32(F),E
A	l1+12(FP),K
C	8(K),N;A$775,(E)(N*1);A	K,N;A	D,(E)(N*1);B	F,D;A$9116008,F;A$3,M;B	128a,H;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),E;A	124a,N;B(N)(E*1),H
A	l1+12(FP),K
A$9115936,F;A$4,M;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),E
G	40(E),$0;R	ae;B	32(E),F;A	76a,E;A	E,E;A(E)(F*1),D;A$-60,K;A D,(g);A K,4a;P Hp205(SB);J 8a,D;J	D,H
B	m+0(FP),D
A	l1+12(FP),K
A$8461319,F;A$11,M;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;B	32(D),E;A	76a,N;W$8,N;A(E)(N*1),H
A	l1+12(FP),K
A$8929431,F;A$7,M;B D,(g);A K,8a;A F,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A	76a,K;B D,(g);A K,8a;P ·gcasmFwdFn377(SB)
B	m+0(FP),F
G	40(F),$0;R	ae;B	F,D;A	104a,H;U	ad;a7:B(E)(I*1),I;W$-24,H;B	I,(E)(H*1);B(E)(T*1),H;A	N,T;AV	X0,X0;AS	H,X0;n	·gcf64_412e848000000000(SB),X1;Aq	X1,X0;n	X0,(E)(T*1);Z	K,K;A$9012574,F;A	N,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13852(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	ae;B	32(E),F
A	l1+12(FP),K
C	8(K),H;A$262,(F)(H*1);A	K,K;A	D,(F)(K*1);B	E,D;A	104a,H;U	ad;a8:B	E,D
A	l1+12(FP),F
A	124a,T;A	120a,I;B	N,E;a9:C	8(F),K;A$5,(E)(K*1);B(E)(T*1),K;B(E)(I*1),M;A	F,F;AV	X0,X0;AS	K,X0;n	·gcf64_412e848000000000(SB),X1;Aq	X1,X0;AV	X1,X1;AS	M,X1;AY	X1,X0;n	X0,(E)(F*1);U	ad;aa:B	E,D;A$9,F;A$1,E;A$2,K;A	112a,H;U	ac;ab:Z	K,K;A$1,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	ae;A$1,F;Z	E,E;Z	K,K;Z	H,H;ac:Z	M,M;A	H,N;A	K,H;A	F,K;A	E,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	ae;B	E,D;A	104a,H;ad:A	H,80(D)
l
ae:
l

TEXT ·Fn9232(SB),$120-16
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
B	32(D),E;A	80(D),T;A	T,84a;C-32(T),I;A	I,80(D);C-16(T),O;B$0,(E)(O*1);C	28(K),S;A(S)(E*1),S;A	S,V;q$-2,S;G	S,$2;R	ac;C	56(K),S;Q(S)(E*1),S;C	48(K),Y;G	S,$9;R	ab;B	·_consts+688(SB),H;A(H)(E*1),H;A	Y,N;A(N)(E*1),N;C	16(N),S;A(S)(E*1),S;G	H,S;c	a0;B	·_consts+696(SB),H;A(H)(E*1),H;G	H,S;R	aa;a0:
A	F,l1+12(FP)
A	I,80a;A	O,92a;C	20(N),H;C	72(K),N;Q(N)(E*1),N;C	64(K),S;A(H)(E*1),H;A	H,64a;G	N,$4;R	a1;A	S,N;B(N)(E*1),N;C-8(T),S;B	N,(E)(S*1);U	a3;a1:
A	K,l0+8(FP)
A	V,88a;A	S,76a;C-8(T),F;A	S,K;A$2,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11526(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	af;L	D,D;R	a2;A$2,D;A	76a,F;U	a5;a2:B	32(E),H;B	E,D
A	l1+12(FP),F
A	l0+8(FP),K
A	84a,T;A	80a,I;A	92a,O;A	88a,V;B	H,E;A	64a,H;a3:G	V,$2;c	a8;C	88(K),N;Q(E)(N*1),N;W$80,K;G	N,$4;R	a4;A	K,M;B(E)(M*1),M;B	M,(E)(O*1);U	a7;a4:A	K,72a;C-16(T),F;A$3,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11526(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	af;L	D,D;R	a6;A$3,D;A	72a,F;a5:Z	M,M;A$9,E;Z	I,I;A	F,Y;A	D,F
B	m+0(FP),D
U	ad;a6:B	32(E),F;A	92a,H;B(H)(F*1),M;B	F,E;a7:B	M,96a;B	E,104a;B	M,D;A$1000000,K;B D,(g);B K,8a;P ·gcasmH204(SB);B 16a,D;A	84a,F;C-8(F),E;B	104a,H;B(H)(E*1),E;A	80a,M;A	M,N;d	D,E;B	E,(H)(N*1);C-24(F),E;w$1000000,D,N;B	96a,T;Ag	N,T;B	T,(H)(E*1)
B	m+0(FP),D
U	a9;a8:C-24(T),K;B$0,(E)(K*1);C-8(T),K;B(E)(K*1),K;A	I,M;B	K,(E)(M*1);a9:B D,(g);P ·gcasmFwdFn11185(SB)
B	m+0(FP),D
G	40(D),$0;R	af;A	64a,K;A$4,F;Z	M,M;A	80a,H;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn11214(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	af;B	32(E),F
A	l1+12(FP),H
W$8,H;L	D,D;A$3,M;A$2,N;AM	N,M;A	M,(F)(H*1);B	E,D;A	64a,K;B D,(g);A K,8a;P ·gcasmFwdFn11188(SB)
B	m+0(FP),F
G	40(F),$0;R	af;U	ae;aa:A	Y,68a;A$1,K;A$8987137,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11510(SB)
B	m+0(FP),D
G	40(D),$0;R	af;B	32(D),E;A	84a,T;A	68a,Y;ab:d	·_consts+168(SB),E;G(E),$0;A$9,E;A$1,I;AM	I,E;A$14,I;A$0,M;AM	M,I;A$1,F;U	ad;ac:A$2,K;A$3,F;B D,(g);A K,8a;A F,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
G	40(D),$0;R	af;Z	M,M;A$1,E;Z	F,F;Z	I,I;Z	Y,Y;ad:A	E,K;A	I,H;A	Y,N;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),E
G	40(E),$0;R	af;B	E,F;ae:A	84a,D;A	D,80(F)
l
af:
l

TEXT ·Fn9408(SB),$104-20
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
Av	AL,(D);A$3,K;A$24,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn11465(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a1;A	D,76a;B	32(E),N;C	16(D),T
A	l1+12(FP),I
C(I)(I*2),O;A	O,(N)(T*1);C	8(D),T;B$0,(N)(T*1);A	D,T;B	T,80a;B$94489280513,O;B	O,(N)(T*1);C	20(D),O;A	O,68a;L	I,I;c	a0
A	l0+8(FP),K
A	K,F;A	O,H;U	a7;a0:A	O,I;v$0,(N)(I*1);Z	F,F;U	a2;a1:Z	D,D
A D,r0+16(FP)
l
a2:A(N)(T*1),N;G	N,$1;R	a3;A	F,64a;A	D,K;A	F,M;A$24,H;B	E,D;A$1,F;B D,(g);A K,8a;A F,12a;A M,16a;A H,20a;P ·gcasmFwdFn11467(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a1;B	32(E),F;C	8(D),E;B$0,(F)(E*1);C	16(D),E;A	64a,K;A	K,(F)(E*1);C	4(D),E;q$-513,(F)(E*1)
A D,r0+16(FP)
l
a3:A	F,60a;C	28(F),K;q$-8,K;B	E,D;B D,(g);A K,8a;P ·gcasmFwdFn11462(SB);J 16a,D
B	m+0(FP),F
G	40(F),$0;R	a1;B	32(F),E;C	16(D),H;A	60a,M;A	M,(E)(H*1);C	8(D),H;B$0,(E)(H*1);A	D,H;B$94489280513,N;B	N,(E)(H*1);G	M,$-1;c	a4;A	D,72a;B	E,88a;r	M;C	20(D),K;B	F,D;A	68a,F;B D,(g);A K,8a;A F,12a;A M,16a;P Hp4(SB);A	72a,D;B	88a,E;a4:A	76a,F;W$4,F;Q(E)(F*1),F;AK$6,F;AE	a5;B	80a,F;AD(E)(F*1);a5:
A D,r0+16(FP)
l
a6:A	S,K;a7:A	K,S;Q(S)(N*1),S;C-58(S),V;Q	R13B,V;G	V,$7;AE	aa;C-47(S),V;Q	R13B,V;G	S,$48;Au	R15B;Q	R15B,Y;G	V,$254;Au	R13B;Q	R13B,V;L	Y,V;R	aa;G	S,$95;c	a8;C-91(S),V;Q	R13B,V;G	V,$6;AE	aa;a8:G	S,$123;AE	a9;G	S,$126;R	aa;a9:A	O,V;v	R12B,(N)(V*1);r	O;U	ab;aa:A	O,V;v$37,(N)(V*1);A	S,V;q$15,S;B	·_consts+704(SB),Y;W	Y,S;Q(S)(N*1),S;C	2(O),Y;v	R12B,(N)(Y*1);AJ$4,V;B	·_consts+704(SB),S;W	V,S;Q(S)(N*1),S;C	1(O),V;v	R12B,(N)(V*1);W$3,O;ab:C	1(K),S;C(I)(F*1),V;G	S,V;AE	a6;A	O,I;v$0,(N)(I*1);u	D,O;C	4(D),I;A(N)(I*1),I;W$-20,O;AK$6,I;AH	ac;A	O,F;U	a3;ac:A	O,F;A	H,O;U	a2

TEXT ·Fn9409(SB),$88-24
X
B m+0(FP),D
J l0+8(FP),K
J l1+12(FP),F
J l2+16(FP),M
J l3+20(FP),H
B	32(D),E;A	80(D),N;A	N,60a;C-16(N),T;A	T,80(D);A	K,I;B	I,72a;A(I)(E*1),O;L	O,O;c	a0;G	M,$1431655766;AH	a1;C	16(O),T;A(T)(E*1),T;C(M)(M*2),S;W	T,S;C	4(K),V;A(V)(E*1),V;G	V,S;AC	a3;A	T,K;U	a4;a0:G	M,$1431655765;AC	a2;a1:C-8(N),H;A$0,(E)(H*1);C-12(N),H;A	M,(E)(H*1);A	T,H;A$3,(E)(H*1);A$1,K;A$9513995,F;A	T,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13872(SB)
B	m+0(FP),E
G	40(E),$0;R	a5;P Hp0(SB);U	af;a2:C(M)(M*2),S;Z	T,T;a3:A	S,68a;A	T,64a;A	S,F;Z	M,M;B D,(g);A K,8a;A F,12a;A M,16a;P ·gcasmFwdFn13743(SB);J 24a,D
B	m+0(FP),E
G	40(E),$0;R	a5;B	32(E),D;B	72a,F;A(F)(D*1),O;C	16(O),K;A(K)(D*1),T
A	l3+20(FP),H
A	l2+16(FP),M
A	60a,N;B	F,I;B	D,E;A	68a,S;A	64a,K
B	m+0(FP),D
A	l1+12(FP),F
a4:C	16(O),V;A	S,(E)(V*1);C(O)(T*1),S;C(O)(T*1),T;C	20(T),T;L	M,M;c	a6;A	F,O;U	a7;a5:
l
a6:C	16(O),F;u	S,K;C(K)(T*1),K;C-20(K),K;A	K,(E)(F*1);A	N,80(D)
l
a7:A	F,V;Q(E)(V*1),V;L	H,H;R	a8;G	V,$32;c	ac;a8:C-58(V),Y;Q	R15B,Y;G	Y,$7;AE	ab;C-47(V),Y;Q	R15B,Y;G	V,$48;Au	AL;Q	AL,D;G	Y,$254;Au	R15B;Q	R15B,Y;L	D,Y;R	ab;G	V,$95;c	a9;C-91(V),D;Q	AL,D;G	D,$6;AE	ab;a9:G	V,$123;AE	aa;G	V,$126;Aj	AL;Q	AL,D;L	D,H;c	ab;aa:A	T,D;v	R13B,(E)(D*1)
B	m+0(FP),D
U	ad;ab:A	T,Y;v$37,(E)(Y*1);A	V,Y;q$15,V;B	·_consts+704(SB),D;W	V,D;Q(E)(D*1),D;C	2(T),V;v	AL,(E)(V*1);AJ$4,Y;B	·_consts+704(SB),D;W	Y,D;Q(E)(D*1),D;C	1(T),V;v	AL,(E)(V*1);C	3(T),D;A	D,T
B	m+0(FP),D
U	ae;ac:A	T,V;v$43,(E)(V*1);ad:r	T;ae:r	F;C(M)(O*1),V;G	F,V;AE	a7;A(E)(I*1),O;U	a6;af:U	af

DATA ·gcf64_c3dfffffffffffff+0(SB)/8,$0xc3dfffffffffffff
GLOBL ·gcf64_c3dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_43dfffffffffffff+0(SB)/8,$0x43dfffffffffffff
GLOBL ·gcf64_43dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_41f0000000000000+0(SB)/8,$0x41f0000000000000
GLOBL ·gcf64_41f0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4194997000000000+0(SB)/8,$0x4194997000000000
GLOBL ·gcf64_4194997000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c2c3562a0cd80000+0(SB)/8,$0xc2c3562a0cd80000
GLOBL ·gcf64_c2c3562a0cd80000(SB),RODATA|NOPTR,$8
DATA ·gcf64_401921fb54442d18+0(SB)/8,$0x401921fb54442d18
GLOBL ·gcf64_401921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_c01921fb54442d18+0(SB)/8,$0xc01921fb54442d18
GLOBL ·gcf64_c01921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_4066800000000000+0(SB)/8,$0x4066800000000000
GLOBL ·gcf64_4066800000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c076800000000000+0(SB)/8,$0xc076800000000000
GLOBL ·gcf64_c076800000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_42c3562a0cd80000+0(SB)/8,$0x42c3562a0cd80000
GLOBL ·gcf64_42c3562a0cd80000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c194997000000000+0(SB)/8,$0xc194997000000000
GLOBL ·gcf64_c194997000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_fff0000000000000+0(SB)/8,$0xfff0000000000000
GLOBL ·gcf64_fff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c350000000000000+0(SB)/8,$0xc350000000000000
GLOBL ·gcf64_c350000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4350000000000000+0(SB)/8,$0x4350000000000000
GLOBL ·gcf64_4350000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7ff0000000000000+0(SB)/8,$0x7ff0000000000000
GLOBL ·gcf64_7ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4031000000000000+0(SB)/8,$0x4031000000000000
GLOBL ·gcf64_4031000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_404be66666666666+0(SB)/8,$0x404be66666666666
GLOBL ·gcf64_404be66666666666(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe921fb54442d18+0(SB)/8,$0x3fe921fb54442d18
GLOBL ·gcf64_3fe921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3c81a62633145c07+0(SB)/8,$0x3c81a62633145c07
GLOBL ·gcf64_3c81a62633145c07(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fd5555555555563+0(SB)/8,$0x3fd5555555555563
GLOBL ·gcf64_3fd5555555555563(SB),RODATA|NOPTR,$8
DATA ·gcf64_bef375cbdb605373+0(SB)/8,$0xbef375cbdb605373
GLOBL ·gcf64_bef375cbdb605373(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f147e88a03792a6+0(SB)/8,$0x3f147e88a03792a6
GLOBL ·gcf64_3f147e88a03792a6(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f4344d8f2f26501+0(SB)/8,$0x3f4344d8f2f26501
GLOBL ·gcf64_3f4344d8f2f26501(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f6d6d22c9560328+0(SB)/8,$0x3f6d6d22c9560328
GLOBL ·gcf64_3f6d6d22c9560328(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f9664f48406d637+0(SB)/8,$0x3f9664f48406d637
GLOBL ·gcf64_3f9664f48406d637(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc111111110fe7a+0(SB)/8,$0x3fc111111110fe7a
GLOBL ·gcf64_3fc111111110fe7a(SB),RODATA|NOPTR,$8
DATA ·gcf64_3efb2a7074bf7ad4+0(SB)/8,$0x3efb2a7074bf7ad4
GLOBL ·gcf64_3efb2a7074bf7ad4(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f12b80f32f0a7e9+0(SB)/8,$0x3f12b80f32f0a7e9
GLOBL ·gcf64_3f12b80f32f0a7e9(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f3026f71a8d1068+0(SB)/8,$0x3f3026f71a8d1068
GLOBL ·gcf64_3f3026f71a8d1068(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f57dbc8fee08315+0(SB)/8,$0x3f57dbc8fee08315
GLOBL ·gcf64_3f57dbc8fee08315(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f8226e3e96e8493+0(SB)/8,$0x3f8226e3e96e8493
GLOBL ·gcf64_3f8226e3e96e8493(SB),RODATA|NOPTR,$8
DATA ·gcf64_3faba1ba1bb341fe+0(SB)/8,$0x3faba1ba1bb341fe
GLOBL ·gcf64_3faba1ba1bb341fe(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_408f400000000000+0(SB)/8,$0x408f400000000000
GLOBL ·gcf64_408f400000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_412e848000000000+0(SB)/8,$0x412e848000000000
GLOBL ·gcf64_412e848000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn2794_jtpc(SB),NOSPLIT,$0-8
z ·Fn2794(SB),D
B D,ret+0(FP)
l
TEXT ·Fn3233_jtpc(SB),NOSPLIT,$0-8
z ·Fn3233(SB),D
B D,ret+0(FP)
l
