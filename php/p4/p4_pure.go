//go:build !arm64 && !amd64

package p4

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p3"
	"unsafe"
)

func Fn11481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h3, ajx, zs, ajy, l, h, j3, fk, c, eM, eN, ci, cj, e, fH, eD int32
	var em, ck, ew, ajz, b, j4, b1, aV, aZ, Fh, ajA, Fi, jf, Fj, jg, pH int32
	var Fk, dT, ni, hb, Fl, Fm, Fn, ajB, ajC, Fo, Fp, pI, ajD, ajE, Fq, Fr int32
	var ajF, Fs, ajG, Ft, Fu, ajH, pJ, nj, tU, zt, ly, Fv, ajI, ajJ, Fw, Fx int32
	var ajK, ajL, zu, Fy, tV, Fz, FA, pK, ajM, ajN, FB, j5, FC, FD, pL, zv int32
	var FE, zw, FF, FG, FH, zx, j6, pM, jh, FI, tW, ajO, ajP, FJ, zy, FK int32
	var FL, nk, tX, ajQ, ajR, FM, pN, ajS, ajT, FN, zz, FO, FP, FQ, tY, ajU int32
	var zA, zB, zC, FR, FS, FT, zD, FU, zE, tZ, t0, zF, zG, ajV, ajW, ajX int32
	var ajY, t1, ajZ, aj0, FV, aj1, FW, aj2, t2, zH, nl, zI, t3, FX, pO, pP int32
	var aj3, FY, FZ, aj4, F0, aj5, F1, aj6, aj7, F2, F3, F4, aj8, t4, t5, aj9 int32
	var aka, F5, zJ, F6, akb, akc, akd, F7, ake, akf, F8, t6, akg, akh, F9, aki int32
	var akj, akk, iA, akl, zK, akm, pQ, zL, Ga, akn, ako, zM, zN, akp, Gb, Gc int32
	var akq, zO, Gd, zP, akr, aks, akt, aku, Ge, t7, akv, akw, Gf, Gg, t8, Gh int32
	var pR, akx, ji, aky, akz, Gi, Gj, zQ, nm, zR, nn, zS, akA, akB, zT, Gk int32
	var Gl, Gm, t9, ua, akC, akD, akE, Gn, akF, Go, Gp, Gq, pS, zU, j7, Gr int32
	var Gs, zV, akG, akH, pT, pU, akI, Gt, akJ, akK, akL, akM, akN, akO, akP, pV int32
	var akQ, Gu, akR, Gv, Gw, Gx, akS, ub, uc, akT, akU, Gy, zW, Gz, GA, akV int32
	var akW, ud, zX, akX, GB, GC, GD, akY, akZ, eO, eP, zY, GE, pW, no, ue int32
	var zZ, lz, GF, GG, ak0, GH, ak1, ak2, GI, ak3, ak4, ak5, np, GJ, z0, gp int32
	var h4, pX, GK, GL, uf, ak6, nq, GM, z1, GN, GO, GP, GQ, ug, z2, z3 int32
	var GR, z4, ak7, z5, lA, z6, z7, pY, GS, GT, uh, ak8, ak9, nr, GU, ala int32
	var z8, pZ, GV, GW, ui, alb, ns, GX, z9, nt, uj, nu, lB, alc, ald, p0 int32
	var ale, GY, alf, GZ, G1, j8, uk, alg, alh, ali, alj, alk, all, Aa, lC, p1 int32
	var alm, G2, aln, p2, alo, ul, Ab, alp, alq, G3, G4, alr, G5, als, alt, G6 int32
	var alu, alv, alw, G7, G8, alx, aly, G9, Ha, Ac, nv, Ad, hc, alz, p3, Hb int32
	var Hc, alA, um, Hd, He, Hf, alB, alC, alD, alE, Hg, Hh, alF, Hi, alG, alH int32
	var Hj, alI, alJ, alK, alL, alM, Hk, Hl, un, j9, Hm, lD, h5, p4, alN, Hn int32
	var Ho, Hp, alO, Hq, nw, alP, alQ, Hr, alR, alS, alT, alU, alV, alW, alX, Ae int32
	var Hs, alY, alZ, al0, al1, al2, Ht, al3, Hu, al4, al5, Hv, al6, al7, Hw, Hx int32
	var al8, Hy, nx, Hz, al9, ama, HA, amb, amc, HB, HC, amd, ame, uo, lE, gq int32
	var Af, amf, amg, HD, ka, HE, HF, p5, Ag, HG, Ah, HH, HI, HJ, Ai, ny int32
	var jj, up, HK, uq, amh, ami, HL, Aj, HM, HN, nz, ur, amj, amk, HO, p6 int32
	var aml, amm, HP, Ak, HQ, HR, HS, us, amn, Al, Am, An, HT, HU, HV, Ao int32
	var HW, Ap, ut, amo, amp, amq, amr, p7, ams, amt, HX, HY, amu, HZ, H0, amv int32
	var H1, Aq, amw, H2, iB, p8, uu, lF, H3, p9, lG, amx, Ar, H4, As, amy int32
	var amz, H5, amA, amB, H6, amC, amD, amE, amF, amG, amH, H7, H8, amI, uv, uw int32
	var amJ, amK, H9, At, Ia, Ib, ux, Ic, Id, Ie, qa, kb, If, lH, h6, qb int32
	var amL, Ig, Ih, Ii, amM, Ij, nA, amN, amO, Ik, amP, amQ, amR, amS, Il, amT int32
	var amU, amV, Au, Im, amW, amX, amY, amZ, am0, In, am1, Io, am2, am3, Ip, am4 int32
	var am5, Iq, Ir, am6, Is, nB, It, am7, am8, Iu, iC, Iv, Iw, am9, ana, Ix int32
	var Iy, anb, Iz, qc, nC, jk, Av, anc, IA, Aw, IB, kc, uy, IC, and, ane int32
	var ID, IE, uz, qd, kd, IF, IG, IH, II, lI, h7, qe, anf, IJ, IK, IL int32
	var ang, IM, nD, anh, ani, IN, anj, ank, anl, anm, IO, ann, ano, anp, Ax, IP int32
	var anq, anr, ans, ant, anu, IQ, anv, IR, anw, anx, IS, anz, anA, IT, IU, anB int32
	var IV, nE, IW, anC, anD, IX, iD, anE, anF, IY, IZ, anG, I0, qf, nF, jl int32
	var Ay, I1, Az, I2, anH, ke, AA, I3, anI, anJ, I4, lJ, AB, h8, anK, I5 int32
	var qg, anL, anM, I6, I7, anN, uA, AC, anO, anP, I8, anQ, I9, anR, anS, Ja int32
	var anT, anU, anV, anW, Jb, uB, anX, Jc, anY, anZ, Jd, AD, nG, AE, Je, lK int32
	var uC, an0, qh, an1, an2, Jf, an3, an4, an5, AF, AG, qi, nH, AH, Jg, iE int32
	var an6, an7, qj, Jh, an8, an9, aoa, aob, aoc, qk, kf, lL, uD, aod, aoe, Ji int32
	var AI, Jj, Jk, nI, uE, aof, aog, Jl, ql, aoh, aoi, Jm, AJ, Jn, qm, aoj int32
	var Jo, aok, Jp, qn, qo, uF, Jq, aol, AK, Jr, aom, Js, aon, aoo, Jt, aop int32
	var aoq, aor, Ju, Jv, Jw, Jx, Jy, kg, Jz, JA, JB, JC, JD, JE, JF, AL int32
	var qp, JG, aos, JH, JI, JJ, JK, JL, JM, JN, JO, JP, JQ, JR, AM, qq int32
	var JS, aot, JT, JU, JV, JW, JX, JY, JZ, AN, qr, J0, aou, J1, J2, J3 int32
	var J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, AO, qs, Kg, aov int32
	var Kh, Ki, Kj, Kk, Kl, Km, Kn, Ko, Kp, Kq, Kr, Ks, Kt, Ku, Kv, Kw int32
	var Kx, Ky, Kz, KA, KB, KC, KD, KE, AP, qt, KF, aow, KG, KH, KI, KJ int32
	var KK, KL, KM, KN, KO, AQ, qu, KP, aox, KQ, KR, KS, KT, KU, KV, KW int32
	var KX, KY, KZ, K0, K1, K2, AR, qv, K3, aoy, K4, K5, K6, K7, K8, K9 int32
	var La, Lb, Lc, Ld, Le, Lf, Lg, Lh, Li, Lj, Lk, Ll, Lm, AS, qw, Ln int32
	var aoz, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, LC int32
	var LD, LE, AT, qx, LF, aoA, LG, LH, LI, LJ, LK, LL, LM, LN, LO, LP int32
	var LQ, AU, qy, LR, aoB, LS, LT, LU, LV, LW, LX, LY, uG, h9, jm, aoC int32
	var LZ, ia, ib, aoD, L0, AV, AW, AX, hd, he, uH, hf, qz, jn, hg, kh int32
	var fN, jo, hh, hi, hj, hk, hl, hm, hn, ho, hp, nJ, nK, nL, nM, nN int32
	var uI, uJ, ki, jp, nO, nP, nQ, nR, nS, nT, nU, nV, nW, qA, AY, qB int32
	var L2, bK, be, ic, cH, fI, bG, id, bL, cm, hq, a7, cR, bM, bN, bO int32
	var bf, bP, bQ, bR, bS, bT, gC, uK, uL, Ma, P, A, qC, u, qD, Q int32
	var az, aW, k, R, aC, S, T, B, U, V, W, X, Y, uM, Mb, AZ int32
	var kj, nX, Mc, Md, qE, qF, nY, Me, nZ, n0, uN, a8, uO, jq, A0, lM int32
	var Mf, gr, gD, eU, fJ, qG, iF, qH, jr, iG, js, lN, iH, jt, kk, ju int32
	var dK, hr, lO, uP, gs, A1, Mg, Mh, Mi, qI, qJ, Mj, Mk, Ml, qK, n1 int32
	var A2, n2, Mm, Mn, jv, jw, Mo, A3, A4, lP, kl, iI, iJ, uQ, qL, jx int32
	var uR, eQ, iK, lQ, gt, aoE, n3, uS, ie, uT, uU, ig, uV, en, iL, qM int32
	var Mp, Mq, uW, Mr, Ms, km, kn, ko, fO, fK, Mt, iM, lR, Mu, uX, Mv int32
	var Mw, Mx, b2, b3, bW, b4, bX, b5, b6, bY, bZ, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, My, lS, kp, lT, jy, lU, kq, lV, di, hs, aoF int32
	var A5, Mz, MA, kr, MB, aoG, qN, MC, MD, ME, A6, MF, uY, ks, lW, MG int32
	var uZ, aoH, cY, cZ, c0, df, cX, c1, dg, cV, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, MH, aoI, MI, n4, A7, MJ, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, u0, u1, u2, MK int32
	var n5, u3, ML, kt, u4, MM, u5, u6, u7, u8, u9, va, vb, vc, MN, A8 int32
	var A9, qO, MO, aoJ, MP, n6, vd, MQ, MR, aoK, MS, n7, MT, MU, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var MV, MW, MX, MY, MZ, M0, M1, M2, M3, M4, M5, M6, M7, M8, M9, Na int32
	var Nb, Nc, ku, ht, kv, kw, hu, eE, kx, ky, kz, hv, kA, kB, kC, kD int32
	var kE, aoL, aoM, aoN, lX, lY, lZ, l2, l3, Nd, Ne, Nf, ve, qP, Ng, aoO int32
	var Nh, Ni, Nj, Nk, Nl, Nm, Nn, vf, qQ, No, aoP, Np, Nq, Nr, vg, qR int32
	var Ns, aoQ, Nt, Nu, Nv, ih, Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE, vh int32
	var qS, NF, aoR, NG, NH, NI, NJ, NK, NL, NM, n8, iN, kF, NN, NO, NP int32
	var NQ, NR, vi, qT, NS, aoS, NT, NU, NV, NW, NX, NY, NZ, vj, qU, N0 int32
	var aoT, N1, vk, qV, N2, aoU, N3, N4, N5, N6, N7, N8, N9, vl, qW, Oa int32
	var aoV, Ob, Oc, Od, Oe, Of, vm, qX, Og, aoW, Oh, Oi, aoX, aoY, aoZ, ao0 int32
	var Oj, qY, ao1, ao2, Ok, ao3, ao4, Ol, ao5, ao6, Om, ao7, ao8, On, Oo, Ba int32
	var vn, Op, Oq, Or, Os, ao9, apa, Bb, Ot, apb, apc, apd, Ou, Ov, ape, Ow int32
	var Ox, n9, Bc, Oy, Oz, iO, l4, kG, qZ, OA, OB, iP, Bd, OC, OD, OE int32
	var kH, OF, OG, OH, OI, OJ, vo, q0, OK, apf, OL, vp, q1, OM, apg, ON int32
	var kI, OO, OP, OQ, OR, OS, vq, q2, OT, aph, OU, ii, OV, OW, OX, vr int32
	var q3, OY, api, q4, OZ, apj, O0, kJ, O1, O2, O3, O4, O5, O6, O7, vs int32
	var q5, O8, apk, O9, Pa, Pb, Pc, Pd, Pe, Pf, vt, q6, Pg, apl, Ph, kK int32
	var Pi, kL, Pj, kM, Pk, Pl, Pm, Pn, Po, Pp, Pq, vu, jz, Be, apm, Pr int32
	var vv, q7, Ps, apn, Pt, Pu, Pv, Pw, Px, Py, Pz, PA, PB, PC, PD, vw int32
	var jA, Bf, apo, PE, PF, PG, PH, PI, vx, jB, Bg, app, vy, apq, apr, aps int32
	var apt, PJ, vz, apu, apv, apw, apx, PK, vA, apy, apz, apA, apB, PL, PM, kN int32
	var PN, PO, PP, PQ, PR, PS, PT, PU, PV, PW, PX, PY, PZ, Bh, q8, P0 int32
	var apC, vB, l5, P1, vC, q9, P2, jC, kO, Bi, P3, vD, ra, P4, apD, P5 int32
	var f7, P6, gE, P7, P8, P9, Qa, Qb, Qc, Qd, oa, iQ, kP, Qe, Qf, Qg int32
	var Qh, Qi, Qj, Qk, Ql, Qm, Qn, Qo, vE, rb, Qp, apE, Qq, Qr, Qs, Qt int32
	var Qu, Qv, Qw, Qx, Qy, Qz, QA, QB, QC, QD, QE, vF, rc, QF, apF, QG int32
	var QH, QI, QJ, QK, QL, QM, vG, rd, QN, apG, QO, QP, QQ, kQ, QR, QS int32
	var QT, QU, QV, QW, QX, QY, QZ, vH, re, Q0, apH, Q1, Q2, Q3, Q4, Q5 int32
	var Q6, Q7, vI, rf, Q8, apI, Q9, Ra, Rb, Rc, Rd, vJ, rg, Re, apJ, rh int32
	var Rf, apK, Rg, kR, Rh, Ri, Rj, Rk, Rl, Rm, Rn, vK, ri, Ro, apL, Rp int32
	var Rq, Rr, vL, rj, Rs, apM, Rt, f8, rk, Ru, apN, Rv, kS, gF, hw, Rw int32
	var Rx, Ry, Rz, RA, vM, rl, RB, apO, RC, RD, RE, RF, RG, RH, RI, RJ int32
	var RK, RL, RM, vN, rm, RN, apP, RO, RP, RQ, RR, RS, kT, gG, hx, RT int32
	var vO, rn, RU, apQ, RV, RW, RX, kU, RY, RZ, R0, kV, R1, vP, ro, R2 int32
	var apR, R3, R4, R5, vQ, rp, R6, apS, R7, R8, R9, kW, gH, hy, Sa, Sb int32
	var Sc, Sd, Se, vR, rq, Sf, apT, Sg, Sh, Bj, hz, Si, Sj, Sk, vS, rr int32
	var Sl, apU, Sm, Sn, So, Sp, Sq, Sr, Ss, vT, rs, St, apV, Su, Sv, Sw int32
	var Sx, Sy, Sz, SA, SB, SC, SD, SE, SF, vU, rt, SG, apW, SH, SI, SJ int32
	var kX, gI, hA, SK, vV, ru, SL, apX, SM, SN, SO, SP, SQ, SR, SS, ST int32
	var SU, vW, rv, SV, apY, SW, SX, SY, SZ, S0, S1, S2, vX, rw, S3, apZ int32
	var S4, vY, rx, S5, ap0, S6, S7, S8, S9, Ta, vZ, ry, Tb, ap1, Tc, Bk int32
	var Bl, dC, cT, v0, f9, gJ, ij, ga, iR, cI, gb, gc, gd, ge, cU, gf int32
	var gg, gh, gi, gj, Bm, Td, eF, eV, Te, kY, ap2, Tf, rz, ap3, Tg, ap4 int32
	var Th, ap5, Ti, Tj, ap6, ik, ap7, Tk, kZ, ap8, Tl, ap9, Tm, aqa, Tn, aqb int32
	var To, aqc, Tp, aqd, Tq, Tr, aqe, Ts, Tt, Tu, Tv, aqf, v1, aqg, rA, Bn int32
	var v2, Tw, Tx, v, s, hB, eW, eo, fl, r, aa, am, ob, n, ab, ac int32
	var ad, ae, t, af, ag, ah, ai, aj, eR, gu, Bo, rB, l6, l7, aqh, Bp int32
	var Ty, v3, oc, Tz, TA, v4, TB, ay, an, v5, rC, Bq, al, bg, cl, dc int32
	var i, bh, bi, bj, bk, ao, bl, bm, bn, bo, bp, Br, TC, Bs, od, TD int32
	var oe, of, l8, TE, TF, v6, ez, TG, TH, il, bq, j, ex, fm, eG, l9 int32
	var dU, ma, TI, rD, v7, TJ, rE, aqi, TK, TL, mb, v8, eX, og, v9, cM int32
	var mc, TM, k0, wa, TN, dh, oh, wb, TO, TP, hC, hD, ey, eH, k1, rF int32
	var TQ, rG, iS, rH, Bt, dL, iT, jD, TR, TS, TT, md, iU, jE, Bu, TU int32
	var TV, iV, jF, Bv, TW, TX, iW, jG, Bw, TY, TZ, iX, jH, Bx, T1, T2 int32
	var iY, jI, By, T3, T4, hE, jJ, Bz, T5, T6, jK, BA, T7, T8, oi, T9 int32
	var Ua, Ub, Uc, Ud, oj, wc, ok, wd, ol, we, om, wf, me, wg, wh, on int32
	var wi, mf, wj, wk, rI, mg, wl, Ue, rJ, oo, Uf, wm, Ug, Uh, wn, eY int32
	var eZ, e0, eI, iZ, jL, Ui, Uj, i0, jM, BB, Uk, Ul, i1, jN, BC, Um int32
	var Un, hF, jO, BD, Uo, Up, jP, BE, Uq, Ur, fL, op, jQ, jR, jS, BF int32
	var Us, Ut, rK, Uu, BG, Uv, Uw, a9, bb, bc, rL, cK, cL, cJ, Ux, Uy int32
	var rM, dF, dV, ep, eA, Uz, hG, mh, UA, UB, UC, UD, UE, UF, dG, dH int32
	var dD, UG, fn, BH, k2, mi, UH, UI, UJ, b0, mj, k3, mk, k4, ml, k5 int32
	var mm, k6, mn, k7, mo, i2, mp, mq, UK, UL, oq, or, dI, mr, k8, ms int32
	var k9, mt, i3, mu, mv, jT, wo, os, wp, mw, la, UM, mx, BI, UN, UO int32
	var UP, UQ, UR, US, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, rN, rO, BJ, rP, BK, my, rQ, BL, jU int32
	var rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, BM, ot, wq, wr, UT, aqj int32
	var UU, r1, UV, UW, UX, aqk, UY, lb, ws, UZ, U0, U1, aF, aG, aX, aH int32
	var aD, aI, aY, aA, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, U2, aql int32
	var U3, ou, BN, U4, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, BO, BP, BQ, BR, BS, aqm, a2, a3, a4, a1 int32
	var a5, a6, U5, gK, U6, lc, U7, U8, U9, Va, Vb, Vc, Vd, wt, r2, Ve int32
	var aqn, r3, Vf, aqo, Vg, Vh, Vi, Vj, Vk, Vl, Vm, wu, r4, Vn, aqp, Vo int32
	var wv, r5, Vp, aqq, Vq, im, Vr, gL, Vs, Vt, Vu, Vv, Vw, Vx, Vy, Vz int32
	var VA, ww, r6, VB, aqr, VC, VD, VE, wx, r7, VF, aqs, VG, ld, VH, VI int32
	var VJ, wy, r8, VK, aqt, VL, VM, VN, wz, r9, VO, aqu, VP, VQ, VR, jV int32
	var VS, VT, VU, VV, VW, VX, VY, wA, sa, VZ, aqv, V0, wB, sb, V1, aqw int32
	var V2, wC, sc, V3, aqx, V4, gM, aqy, V5, V6, V7, V8, V9, wD, sd, Wa int32
	var aqz, Wb, aqA, Wc, Wd, e1, se, We, aqB, Wf, wE, sf, Wg, aqC, Wh, Wi int32
	var Wj, Wk, Wl, wF, sg, Wm, aqD, Wn, Wo, Wp, Wq, Wr, Ws, Wt, Wu, Wv int32
	var Ww, Wx, wG, sh, Wy, aqE, aq, ar, e2, e3, d, Wz, WA, WB, BT, BU int32
	var BV, BW, aqF, aqG, WC, aqH, aqI, WD, aB, aT, aE, WE, ov, aqJ, WF, ow int32
	var WG, wH, WH, WI, WJ, BX, ox, wI, si, WK, WL, sj, WM, i4, le, BY int32
	var wJ, wK, wL, WN, aqK, WO, aqL, aqM, aqN, WP, WQ, aqO, WR, WS, aqP, WT int32
	var WU, WV, wM, aqQ, aqR, WW, BZ, B0, aqS, WX, WY, B1, B2, WZ, aqT, W0 int32
	var wN, sk, B3, aqU, W1, W2, W3, W4, eg, wO, eh, W5, i5, wP, B4, in int32
	var B5, oy, jW, W6, W7, B6, oz, oA, W8, W9, aqV, B7, oB, oC, Xa, Xb int32
	var aqW, wQ, Xc, aqX, B8, B9, aqY, Ca, Xd, Xe, Xf, io, aqZ, aq0, aq1, Xg int32
	var aq2, Xh, Xi, aq3, wR, Xj, wS, sl, sm, Xk, Xl, Xm, Xn, Xo, Cb, Xp int32
	var Xq, aq4, aq5, Xr, Cc, Cd, Ce, aq6, Cf, Xs, Xt, Cg, aq7, Xu, aq8, aq9 int32
	var ara, arb, arc, Ch, Xv, Xw, Ci, oD, wT, Xx, Xy, sn, Cj, Xz, Ck, XA int32
	var XB, XC, Cl, XD, XE, XF, so, XG, XH, wU, Cm, Cn, Co, XI, XJ, XK int32
	var Cp, XL, Cq, wV, ard, are, arf, XM, arg, arh, eB, ari, arj, ark, arl, arm int32
	var arn, aro, arp, arq, arr, ars, oE, art, aru, Cr, XN, arv, arw, arx, XO, ary int32
	var arz, arA, XP, sp, sq, XQ, Cs, arB, arC, XR, arD, XS, arE, arF, arG, arH int32
	var oF, XT, Ct, sr, Cu, XU, arI, arJ, arK, arL, XV, arM, arN, XW, XX, XY int32
	var XZ, arO, X0, oG, lf, X1, wW, X2, wX, arP, oH, X3, Cv, X4, wY, X5 int32
	var wZ, arQ, oI, X6, Cw, X7, X8, X9, Cx, ip, Cy, i6, w0, arR, arS, Cz int32
	var arT, arU, w1, Ya, Yb, Yc, w2, Yd, w3, arV, arW, oJ, Ye, arX, CA, mz int32
	var w4, w5, CB, arY, Yf, Yg, CC, Yh, oK, CD, Yi, Yj, ss, w6, Yk, arZ int32
	var Yl, Ym, Yn, Yo, Yp, Yq, Yr, CE, CF, i7, jX, w7, ar0, CG, ar1, Ys int32
	var st, oL, w8, w9, xa, xb, xc, CH, ar2, Yt, xd, CI, mA, CJ, CK, CL int32
	var CM, CN, CO, ar3, dM, dN, dO, dP, dQ, Yu, CP, xe, Yv, Yw, ar4, ar5 int32
	var Yx, Yy, Yz, ar6, YA, YB, YC, ar7, ar8, YD, YE, YF, ar9, asa, asb, asc int32
	var asd, gv, eq, YG, dR, YH, YI, ase, oM, YJ, xf, asf, YK, asg, YL, ash int32
	var YM, asi, xg, CQ, xh, YN, su, YO, CR, asj, YP, ask, YQ, asl, xi, CS int32
	var xj, YR, oN, YS, xk, asm, YT, asn, YU, aso, YV, asp, xl, CT, xm, YW int32
	var mB, YX, sv, asq, YY, asr, YZ, ass, Y0, ast, Y1, asu, xn, CU, xo, Y2 int32
	var sw, Y3, CV, asv, Y4, asw, Y5, asx, xp, CW, xq, asy, asz, asA, Y6, mC int32
	var Y7, sx, asB, Y8, asC, Y9, asD, Za, asE, Zb, asF, xr, CX, xs, Zc, lg int32
	var Zd, sy, asG, Ze, asH, Zf, Zg, sz, Zh, xt, CY, asI, Zi, asJ, Zj, asK int32
	var Zk, asL, xu, CZ, xv, asM, asN, Zl, oO, Zm, xw, asO, Zn, asP, Zo, asQ int32
	var Zp, asR, xx, C0, xy, Zq, mD, Zr, sA, asS, Zs, asT, Zt, asU, Zu, asV int32
	var Zv, asW, xz, C1, xA, asX, asY, Zw, gw, Zx, sB, Zy, xB, asZ, Zz, as0 int32
	var ZA, as1, ZB, as2, xC, C2, xD, as3, as4, ZC, ZD, xE, as5, ZE, as6, ZF int32
	var ZG, sC, ZH, xF, C3, as7, ZI, as8, ZJ, as9, xG, C4, xH, ata, atb, ZK int32
	var br, ZL, C5, C6, ZM, xI, atc, C7, sD, atd, sE, ZN, ZO, mE, lh, ate int32
	var oP, ZP, C8, C9, sF, ZQ, atf, ZR, xJ, atg, ZS, ath, ati, atj, atk, ZT int32
	var xK, ZU, ZV, sG, li, ZW, atl, ZX, mF, ZY, atm, ZZ, xL, Z0, oQ, Da int32
	var xM, lj, Db, Dc, atn, ato, sH, xN, atp, atq, atr, ats, Dd, att, De, atu int32
	var Z1, Z2, Z3, Z4, Z5, Z6, atv, atw, atx, aty, sI, oR, atz, Z7, atA, Z8 int32
	var atB, xO, atC, atD, Z9, atE, atF, aaa, mG, i8, aab, aac, e4, e5, e6, iq int32
	var hH, mH, e7, er, e8, e9, fa, fb, eJ, fc, fd, fe, ff, fg, Df, aad int32
	var sJ, Dg, aae, xP, aaf, atG, atH, sK, atI, bs, bt, oS, dS, ba, eK, bu int32
	var ir, ap, bv, bw, bx, by, bd, bz, bA, bB, bC, bD, hI, lk, xQ, xR int32
	var aag, xS, xT, xU, Dh, atJ, aah, aai, aaj, Di, ll, mI, aak, hJ, mJ, aal int32
	var aam, aan, dd, a0, mK, is, hK, atK, mL, mM, aao, aap, lm, Dj, atL, xV int32
	var mN, gN, fh, gk, Dk, atM, i9, mO, ja, Dl, atN, mP, mQ, sL, sM, aaq int32
	var Dm, atO, aar, xW, Dn, xX, aas, aat, mR, mS, Do, atP, Dp, atQ, xY, oT int32
	var aau, aav, atR, sN, sO, sP, jb, hL, aaw, aax, aay, Dq, atS, sQ, sR, aaz int32
	var aaA, dE, dJ, aaB, Dr, sS, aaC, aaD, atT, aaE, atU, xZ, aaF, aaG, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var x0, x1, aaH, x2, oU, x3, aaI, ln, x4, x5, x6, x7, x8, x9, ya, yb int32
	var yc, yd, aaJ, Ds, Dt, Du, aaK, aaL, sT, aaM, atV, aaN, aaO, Dv, oV, Dw int32
	var atW, aaP, fo, fp, fq, fr, fi, fs, eS, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, aaQ, aaR, sU, aaS, atX, aaT, hM, hN, hO, g6, g7, hP, g8 int32
	var hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, Dx, atY, C, x, w, D int32
	var y, E, F, G, H, z, I, J, K, L, N, ye, ei, fM, ej, dW int32
	var dX, yf, bH, cW, bV, bI, bJ, atZ, at0, at1, at2, aaU, Dy, aaV, aaW, aaX int32
	var sV, sW, sX, sY, aaY, at3, aaZ, aa0, aa1, aa2, aa3, oW, mT, jY, mU, aa4 int32
	var mV, aa5, aa6, aa7, aa8, mW, aa9, aba, abb, abc, abd, abe, abf, abg, abh, abi int32
	var at4, abj, abk, abl, abm, abn, abo, abp, abq, abr, abs, oX, oY, oZ, o0, abt int32
	var abu, abv, abw, abx, aby, abz, abA, abB, abC, at5, abD, abE, abF, abG, abH, abI int32
	var abJ, abK, abL, abM, mX, mY, abN, at6, abO, abP, abQ, abR, abS, abT, abU, abV int32
	var abW, abX, abY, abZ, ab0, ab1, ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, acb int32
	var acc, acd, ace, acf, acg, ach, aci, acj, ack, acl, acm, acn, aco, acp, acq, acr int32
	var o1, o2, o3, o4, acs, act, acu, acv, acw, acx, acy, acz, acA, acB, acC, acD int32
	var acE, acF, acG, acH, acI, acJ, acK, acL, acM, acN, acO, acP, acQ, acR, acS, acT int32
	var acU, acV, acW, at7, acX, Dz, acY, acZ, ac0, sZ, s0, s1, s2, ac1, at8, ac2 int32
	var DA, ac3, ac4, ac5, o5, o6, o7, o8, ac6, ac7, ac8, ac9, ada, adb, adc, DB int32
	var add, ade, adf, adg, adh, adi, adj, adk, adl, adm, adn, ado, adp, adq, adr, ads int32
	var adt, adu, adv, adw, adx, ady, adz, adA, adB, adC, adD, adE, fD, fE, fF, adF int32
	var adG, adH, adI, adJ, adK, adL, adM, adN, adO, adP, adQ, adR, adS, adT, adU, adV int32
	var s3, s4, s5, s6, adW, adX, DC, adY, adZ, ad0, s7, s8, s9, ta, ad1, ad2 int32
	var ad3, ad4, ad5, ad6, ad7, ad8, ad9, aea, aeb, aec, aed, aee, aef, aeg, aeh, aei int32
	var aej, aek, ael, aem, aen, aeo, aep, aeq, aer, aes, aet, aeu, aev, aew, aex, aey int32
	var aez, aeA, aeB, aeC, aeD, aeE, aeF, aeG, aeH, aeI, aeJ, aeK, aeL, aeM, aeN, aeO int32
	var aeP, aeQ, aeR, aeS, aeT, aeU, aeV, aeW, aeX, aeY, aeZ, at9, ae0, DD, ae1, ae2 int32
	var ae3, ae4, DE, ae5, ae6, ae7, ae8, ae9, afa, afb, afc, afd, afe, aff, afg, afh int32
	var afi, afj, afk, afl, afm, afn, afo, afp, afq, afr, afs, aft, afu, afv, afw, afx int32
	var afy, afz, afA, afB, afC, afD, afE, afF, afG, tb, tc, td, te, tf, aua, it int32
	var iu, iv, iw, tg, DF, afH, aub, yg, yh, auc, aud, afI, DG, afJ, afK, afL int32
	var afM, afN, afO, afP, afQ, afR, afS, afT, aue, afU, DH, afV, afW, afX, afY, afZ int32
	var af0, af1, af2, af3, af4, af5, af6, af7, jZ, th, mZ, yi, m0, ti, DI, auf int32
	var yj, aug, tj, yk, DJ, af8, auh, aui, auj, auk, o9, yl, m1, m2, m3, aul int32
	var DK, DL, DM, DN, af9, aga, agb, agc, agd, age, agf, agg, agh, agi, agj, agk int32
	var agl, agm, agn, ago, agp, agq, agr, ags, agt, agu, agv, agw, agx, DO, DP, DQ int32
	var DR, DS, aum, ym, yn, yo, yp, agy, agz, yq, tk, tl, tm, aun, agA, lo int32
	var pa, lp, lq, lr, pb, m4, yr, m5, m6, m7, agB, agC, agD, agE, agF, pc int32
	var pd, pe, pf, pg, auo, ls, ys, agG, ph, yt, DT, DU, agH, agI, agJ, DV int32
	var yu, agK, agL, agM, pi, tn, DW, DX, aup, to, DY, yv, DZ, agN, agO, auq int32
	var D0, jc, aur, aus, agP, agQ, agR, agS, aut, auu, agT, D1, agU, agV, agW, agX int32
	var D2, agY, agZ, ag0, ag1, auv, ix, tp, ag2, m8, tq, ag3, ag4, ag5, ag6, D3 int32
	var D4, tr, D5, ag7, ag8, ag9, D6, auw, ts, yw, D7, aha, aux, m9, auy, auz int32
	var auA, ahb, D8, D9, ahc, ahd, Ea, ahe, ahf, ahg, ahh, ahi, auB, lt, yx, ahj int32
	var pj, yy, Eb, Ec, ahk, ahl, ahm, Ed, yz, ahn, aho, ahp, pk, tt, Ee, Ef int32
	var auC, tu, Eg, yA, Eh, ahq, ahr, auD, yB, h0, auE, ahs, aht, auF, auG, Ei int32
	var ahu, ahv, ahw, ahx, Ej, pl, Ek, yC, El, ahy, Em, ahz, ahA, En, ahB, ahC int32
	var ahD, ahE, ahF, ahG, tv, tw, tx, ty, tz, auH, ahH, ahI, ahJ, ahK, auI, ahL int32
	var ahM, ahN, ahO, Eo, pm, pn, po, pp, ahP, ahQ, ahR, ahS, ahT, ahU, ahV, ahW int32
	var ahX, ahY, ahZ, ah0, ah1, ah2, ah3, ah4, eL, gx, gl, gy, eC, gz, ah5, ah6 int32
	var auJ, auK, auL, auM, auN, tA, tB, auO, ah7, auP, auQ, auR, auS, ah8, auT, pq int32
	var auU, auV, tC, auW, ah9, auX, as, at, au, av, aw, ax, yD, Ep, yE, yF int32
	var yG, aia, aib, aic, aid, aie, yH, Eq, aif, aig, auY, auZ, au0, au1, au2, au3 int32
	var aih, aii, aij, au4, g9, na, lu, yI, iy, nb, tD, Er, yJ, Es, au5, tE int32
	var yK, Et, Eu, aik, ail, au6, iz, yL, yM, au7, au8, au9, ava, avb, aim, ain int32
	var aio, avc, avd, ave, avf, avg, Ev, Ew, aip, aiq, Ex, air, ais, ait, avh, aiu int32
	var aiv, aiw, avi, pr, nc, j0, ps, j1, pt, pu, pv, pw, nd, px, py, pz int32
	var pA, pB, avj, Ey, tF, avk, avl, aix, avm, avn, Ez, tG, yN, jd, avo, avp int32
	var ne, aiy, avq, avr, avs, avt, avu, tH, lv, nf, yO, avv, avw, aiz, EA, aiA int32
	var aiB, pC, yP, avx, avy, aiC, tI, avz, avA, aiD, EB, aiE, tJ, avB, aiF, avC int32
	var aiG, EC, aiH, aiI, ED, aiJ, aiK, aiL, aiM, EE, aiN, aiO, aiP, aiQ, aiR, aiS int32
	var gA, eT, gB, aiT, avD, aiU, avE, avF, avG, avH, avI, tK, tL, tM, avJ, aiV int32
	var avK, aiW, tN, tO, yQ, aiX, avL, EF, yR, tP, yS, yT, tQ, yU, yV, yW int32
	var yX, tR, yY, yZ, y0, y1, y2, aiY, y3, y4, y5, EG, y6, y7, y8, y9 int32
	var za, zb, EH, zc, zd, ze, zf, zg, aiZ, avM, avN, avO, avP, ai0, pD, ai1 int32
	var ai2, j2, je, EI, avQ, ai3, ai4, avR, avS, ai5, ai6, EJ, ai7, lw, ng, cS int32
	var cN, cO, cP, cQ, EK, ai8, ai9, aja, EL, tS, ajb, EM, ajc, ajd, EN, nh int32
	var avT, pE, avU, zh, zi, zj, avV, ek, es, et, eu, avW, o, p, q, aje int32
	var avX, avY, avZ, av0, EO, ajf, av1, zk, zl, av2, av3, ajg, EP, ajh, aji, av4 int32
	var av5, f, g, EQ, ER, ES, ET, EU, EV, EW, EX, EY, EZ, E0, E1, E2 int32
	var E3, av6, ajj int32
	var ev, h1, pF, bU, Z, ch, de, dB, zm, gm, ajk, lx, gn, ak, bE, cG float64
	var tT, aU, el, fj, bF, ha, zn, fG, h2, O, E4, av7, av8, ajl, E5, E6 float64
	var E7, ajm, ajn, zo, ajo, ajp, E8, ajq, E9, Fa, Fb, Fc, ajr, Fd, zp, ajs float64
	var ajt, Fe, aju, Ff, av9, ajv, pG, ajw, zq, zr, Fg float64
	var awa, awb, awc, awd, awe, awf, awg, awh, awi, awj, awk, awl, awm, awn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ajz, ajW, akb, akc, ake, aks, akY, ak0, ak4, alr, alv, alD, alF, alJ, alL, alP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = alT, alW, al1, al4, al6, al9, amp, amN, amR, amU, amZ, am2, am4, am7, anh, anl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ano, ant, anw, anz, anC, anQ, anU, an0, aoa, aom, aoq, aoZ, ao9, apc, aqL, aq0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aq7, are, arn, arz, arJ, ar4, asz, ath, atr, atw, auL, au9, avs, avF
	h3 = 0
	ajx = m.G0
	zs = ajx - 192
	m.G0 = zs
	ajy = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h3
	l = l0
	h = l1
	j3 = h3
	fk = h3
	c = zs
	eM = h3
	eN = h3
	ev = float64(0)
	ci = h3
	cj = h3
	e = ajy
	fH = h3
	eD = h3
	em = h3
	ck = h3
	ew = zs + 100
au:
	ajz = 25640708
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	j4 = *(*int32)(unsafe.Add(a, _consts[3]))
	if j4 <= 4 {
		goto h1
	}
	if uint32(j4) <= 7 {
		goto h2
	}
	if j4 == 8 {
		goto h3
	}
	ni = b + 1
	hb = *(*int32)(unsafe.Add(a, _consts[4]))
	Fl = hb + 32
	if 10 <= uint32(j4) {
		goto h4
	}
	if uint32(ni) < uint32(Fl) {
		goto h5
	}
	f = 0
	g = c
b:
	m.G0 = g + 192
	return f
bk:
	av6 = *(*int32)(unsafe.Add(a, _consts[0]))
	l = EQ
	h = ER
	j3 = ES
	fk = ET
	c = EU
	eM = EV
	eN = EW
	ev = Fg
	ci = EX
	cj = EY
	e = av6
	fH = EZ
	eD = E0
	em = E1
	ck = E2
	ew = E3
	goto au
b8:
	ajf = EO - b
	*(*int32)(unsafe.Add(a, _consts[5])) = ajf
	av1 = *(*int32)(unsafe.Add(a, _consts[0]))
	zk = b
	zl = av1
h6:
	av2 = int32(*(*uint8)(unsafe.Add(a, uint32(zk))))
	switch av2 - 10 {
	case 0:
		goto b9
	default:
		EP = zl
	case 3:
		goto h7
	}
ca:
	ajh = zk + 1
	if uint32(ajh) < uint32(EO) {
		zk = ajh
		zl = EP
		goto h6
	}
	aji = *(*int32)(unsafe.Add(a, _consts[6]))
	if aji != 0 {
		goto h8
	}
cb:
	if h != 0 {
		EQ = l
		ER = h
		ES = j3
		ET = fk
		EU = c
		EV = eM
		EW = eN
		Fg = ev
		EX = ci
		EY = cj
		EZ = fH
		E0 = eD
		E1 = em
		E2 = ck
		E3 = ew
		goto bk
	}
	f = 397
	g = c
	goto b
d:
	aje = *(*int32)(unsafe.Add(a, _consts[6]))
	if aje == 0 {
		f = o
		g = p
		goto b
	}
	avX = *(*int32)(unsafe.Add(a, _consts[2]))
	avY = *(*int32)(unsafe.Add(a, _consts[5]))
	avZ = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aje].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, o, q, avX, avY, avZ)
	a = m.M
	av0 = m.ExcPending
	if av0 != 0 {
		goto c
	}
	f = o
	g = p
	goto b
x:
	*(*int32)(unsafe.Add(a, _consts[5])) = es - ek
	avW = int32(*(*int8)(unsafe.Add(a, uint32(ek))))
	o = avW
	p = et
	q = eu
	goto d
aQ:
	avV = *(*int32)(unsafe.Add(a, _consts[2]))
	ek = avV
	es = zh
	et = zi
	eu = zj
	goto x
bl:
	zh = b + 1
	zi = c
	zj = e
	goto aQ
cc:
	tS = *(*int32)(unsafe.Add(a, _consts[8]))
	ajb = *(*int32)(unsafe.Add(a, uint32(tS)+4))
	EM = *(*int32)(unsafe.Add(a, uint32(tS)))
	if 24 <= uint32(ajb-EM) {
		goto h9
	}
	ajc = 40
	ajd = ajb - tS
	if uint32(ajd) <= uint32(ajc) {
		goto ia
	}
	EN = ajd
ib:
	nh = Fn9485(m, EN)
	a = m.M
	avT = m.ExcPending
	if avT != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(nh)+8)) = tS
	*(*int32)(unsafe.Add(a, _consts[8])) = nh
	*(*int32)(unsafe.Add(a, uint32(nh)+4)) = nh + EN
	*(*int32)(unsafe.Add(a, uint32(nh))) = nh + 40
	pE = nh + 16
ic:
	*(*int32)(unsafe.Add(a, uint32(pE))) = 64
	awn = *(*int64)(unsafe.Add(a, uint32(EK)))
	avU = *(*int32)(unsafe.Add(a, uint32(EK)+8))
	*(*int32)(unsafe.Add(a, uint32(pE)+20)) = EL
	*(*int32)(unsafe.Add(a, uint32(pE)+16)) = avU
	*(*int64)(unsafe.Add(a, uint32(pE)+8)) = awn
	*(*int32)(unsafe.Add(a, uint32(ai8))) = pE
	o = ai9
	p = aja
	q = EL
	goto d
p:
	if cN == 0 {
		o = cO
		p = cP
		q = cQ
		goto d
	}
	EK = cS
	ai8 = cN
	ai9 = cO
	aja = cP
	EL = cQ
	goto cc
cd:
	pD = ai0 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = pD
	ai1 = pD - b
	*(*int32)(unsafe.Add(a, _consts[5])) = ai1
	if uint32(b1) <= uint32(pD) {
		ng = pD
		goto ab
	}
	ai2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j2 = pD
id:
	je = j2 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = je
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	switch EI - 34 {
	case 0:
		goto ie
	case 1:
		lw = je
		goto ac
	case 2:
		goto ig
	default:
	}
	if EI == 92 {
		goto ih
	}
	if EI != 123 {
		lw = je
		goto ac
	}
	avQ = int32(*(*uint8)(unsafe.Add(a, uint32(je))))
	if avQ != 36 {
		lw = je
		goto ac
	}
	ng = j2
ab:
	*(*int32)(unsafe.Add(a, _consts[3])) = 3
	*(*int32)(unsafe.Add(a, _consts[1])) = b + ai1
	*(*int32)(unsafe.Add(a, _consts[9])) = ng - pD
	o = 34
	p = c
	q = e
	goto d
bm:
	aiZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if aiZ == 0 {
		EQ = y3
		ER = y4
		ES = y5
		ET = y6
		EU = y7
		EV = y8
		EW = y9
		Fg = zr
		EX = za
		EY = zb
		EZ = zc
		E0 = zd
		E1 = ze
		E2 = zf
		E3 = zg
		goto bk
	}
	avM = *(*int32)(unsafe.Add(a, _consts[2]))
	avN = *(*int32)(unsafe.Add(a, _consts[5]))
	avO = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aiZ].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, EG, EH, avM, avN, avO)
	a = m.M
	avP = m.ExcPending
	if avP != 0 {
		goto c
	}
	EQ = y3
	ER = y4
	ES = y5
	ET = y6
	EU = y7
	EV = y8
	EW = y9
	Fg = zr
	EX = za
	EY = zb
	EZ = zc
	E0 = zd
	E1 = ze
	E2 = zf
	E3 = zg
	goto bk
aR:
	aiY = 392
	if tP == 0 {
		o = aiY
		p = tQ
		q = tR
		goto d
	}
	y3 = yR
	y4 = tP
	y5 = yS
	EG = aiY
	y6 = yT
	y7 = tQ
	y8 = yU
	y9 = yV
	zr = zq
	za = yW
	zb = yX
	EH = tR
	zc = yY
	zd = yZ
	ze = y0
	zf = y1
	zg = y2
	goto bm
ce:
	*(*int32)(unsafe.Add(a, _consts[5])) = tN - b
	if uint32(b1) <= uint32(tN) {
		EF = tN
		goto cf
	}
	tO = tN
ii:
	yQ = tO + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yQ
	aiX = int32(*(*uint8)(unsafe.Add(a, uint32(tO))))
	if aiX != 63 {
		goto ij
	}
	avL = int32(*(*uint8)(unsafe.Add(a, uint32(yQ))))
	if avL == 62 {
		goto cg
	}
ik:
	if yQ != b1 {
		tO = yQ
		goto ii
	}
	EF = b1
cf:
	*(*int32)(unsafe.Add(a, _consts[5])) = EF - b
	yR = l
	tP = h
	yS = j3
	yT = fk
	tQ = c
	yU = eM
	yV = eN
	zq = ev
	yW = ci
	yX = cj
	tR = e
	yY = fH
	yZ = eD
	y0 = em
	y1 = ck
	y2 = ew
	goto aR
il:
	aiV = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aiV
	avK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if avK != 61 {
		ek = b
		es = aiV
		et = c
		eu = e
		goto x
	}
	aiW = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = aiW
	*(*int32)(unsafe.Add(a, _consts[1])) = b + aiW
	o = 361
	p = c
	q = e
	goto d
av:
	avJ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = tK - avJ
	o = 410
	p = tL
	q = tM
	goto d
F:
	aiT = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = gA - aiT
	avD = int32(*(*uint8)(unsafe.Add(a, uint32(aiT))))
	aiU = 0
	*(*uint16)(unsafe.Add(a, uint32(eT)+57)) = uint16(aiU)
	*(*uint8)(unsafe.Add(a, uint32(eT)+56)) = uint8(avD)
	*(*uint8)(unsafe.Add(a, uint32(eT)+59)) = uint8(aiU)
	avE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eT)+60)) = avE
	avF = Fn11746(m, 25640760, eT+56)
	a = m.M
	avG = m.ExcPending
	if avG != 0 {
		goto c
	}
	avH = *(*int32)(unsafe.Add(a, _consts[2]))
	avI = int32(*(*int8)(unsafe.Add(a, uint32(avH))))
	o = avI
	p = eT
	q = gB
	goto d
ch:
	aiS = 393
	if EC != 0 {
		y3 = aiG
		y4 = EC
		y5 = aiH
		EG = aiS
		y6 = aiI
		y7 = ED
		y8 = aiJ
		y9 = aiK
		zr = ajw
		za = aiL
		zb = aiM
		EH = EE
		zc = aiN
		zd = aiO
		ze = aiP
		zf = aiQ
		zg = aiR
		goto bm
	}
	o = aiS
	p = ED
	q = EE
	goto d
aw:
	avj = *(*int32)(unsafe.Add(a, _consts[2]))
	Ey = j0 - avj
	*(*int32)(unsafe.Add(a, _consts[5])) = Ey
	if uint32(Ey) < 3 {
		tG = j0
		goto ci
	}
	tF = *(*int32)(unsafe.Add(a, _consts[10]))
	if tF == 0 {
		tG = j0
		goto ci
	}
	avk = int32(*(*uint8)(unsafe.Add(a, uint32(tF)+4)))
	if avk&64 != 0 {
		Ez = j0
		goto cj
	}
	avl = *(*int32)(unsafe.Add(a, uint32(tF)))
	aix = avl - 1
	*(*int32)(unsafe.Add(a, uint32(tF))) = aix
	if aix != 0 {
		Ez = j0
		goto cj
	}
	Fn9438(m, tF)
	a = m.M
	avm = m.ExcPending
	if avm != 0 {
		goto c
	}
	avn = *(*int32)(unsafe.Add(a, _consts[1]))
	Ez = avn
cj:
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	tG = Ez
ci:
	yN = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(yN) <= uint32(tG) {
		ne = tG
		goto aS
	}
	jd = tG + 1
im:
	*(*int32)(unsafe.Add(a, _consts[1])) = jd
	avo = int32(*(*uint8)(unsafe.Add(a, uint32(jd-1))))
	if avo == 42 {
		goto in
	}
	if uint32(yN) <= uint32(jd) {
		ne = jd
		goto aS
	}
io:
	jd = jd + 1
	goto im
aT:
	tD = yI - lu
	*(*int32)(unsafe.Add(a, _consts[5])) = tD
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	yJ = Fn27941(m, lu, 95, tD)
	a = m.M
	if yJ != 0 {
		goto ip
	}
	iz = lu
	yL = tD
iq:
	if Er&255 != 48 {
		goto ck
	}
	if yL == 0 {
		goto ck
	}
	yM = 0
ir:
	au7 = int32(*(*uint8)(unsafe.Add(a, uint32(iz+yM))))
	if au7&254 == 56 {
		goto is
	}
	aim = yM + 1
	if yL != aim {
		yM = aim
		goto ir
	}
ck:
	ain = yL
it:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	if uint32(ain) <= 9 {
		goto iu
	}
	ave = Fn27940(m, iz, iy+56, 0)
	a = m.M
	avf = m.ExcPending
	if avf != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = ave
	*(*int32)(unsafe.Add(a, uint32(g9)+8)) = 4
	avg = *(*int32)(unsafe.Add(a, _consts[11]))
	if avg != 68 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	if Er&255 == 48 {
		goto iv
	}
	av9 = Fn11780(m, iz, iy+56)
	a = m.M
	avh = m.ExcPending
	if avh != 0 {
		goto c
	}
	ajv = av9
iw:
	*(*int32)(unsafe.Add(a, uint32(g9)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(g9))) = ajv
	aiu = 261
	if yJ == 0 {
		cS = g9
		cN = na
		cO = aiu
		cP = iy
		cQ = nb
		goto p
	}
	aiw = aiu
ix:
	Fn9438(m, iz)
	a = m.M
	avi = m.ExcPending
	if avi != 0 {
		goto c
	}
	cS = g9
	cN = na
	cO = aiw
	cP = iy
	cQ = nb
	goto p
cm:
	Fn9438(m, h0)
	a = m.M
	au4 = m.ExcPending
	if au4 != 0 {
		goto c
	}
	cS = lt
	cN = yx
	cO = aij
	cP = pj
	cQ = yy
	goto p
cn:
	*(*int32)(unsafe.Add(a, uint32(lt)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(lt))) = aih
	aii = 260
	if Ee == 0 {
		cS = lt
		cN = yx
		cO = aii
		cP = pj
		cQ = yy
		goto p
	}
	aij = aii
	goto cm
co:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	au2 = Fn27940(m, h0, pj+56, 16)
	a = m.M
	au3 = m.ExcPending
	if au3 != 0 {
		goto c
	}
	aih = au2
	goto cn
cp:
	aig = *(*int32)(unsafe.Add(a, _consts[6]))
	if aig == 0 {
		f = yH
		g = Eq
		goto b
	}
	auY = *(*int32)(unsafe.Add(a, _consts[2]))
	auZ = *(*int32)(unsafe.Add(a, _consts[5]))
	au0 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aig].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, yH, aif, auY, auZ, au0)
	a = m.M
	au1 = m.ExcPending
	if au1 != 0 {
		goto c
	}
	f = yH
	g = Eq
	goto b
cq:
	*(*int32)(unsafe.Add(a, uint32(aia))) = aib
	yH = aic
	Eq = aid
	aif = aie
	goto cp
bn:
	if yD == 0 {
		yH = yE
		Eq = yF
		aif = yG
		goto cp
	}
	aia = yD
	aib = Ep
	aic = yE
	aid = yF
	aie = yG
	goto cq
g:
	*(*int32)(unsafe.Add(a, _consts[5])) = au
	yD = as
	Ep = at
	yE = av
	yF = aw
	yG = ax
	goto bn
H:
	ah5 = *(*int32)(unsafe.Add(a, _consts[12]))
	if ah5 != 0 {
		goto iy
	}
	auS = *(*int32)(unsafe.Add(a, _consts[2]))
	ah8 = auS + gl
	auT = *(*int32)(unsafe.Add(a, _consts[5]))
	pq = auT - gl
	if pq == 1 {
		goto iz
	}
	tC = Fn9485(m, pq&-8+24)
	a = m.M
	auW = m.ExcPending
	if auW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(tC)+12)) = pq
	*(*int32)(unsafe.Add(a, uint32(tC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(tC))) = 94489280513
	ah9 = tC + 16
	if pq != 0 {
		goto iA
	}
iB:
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(eL))) = tC
	auX = 0
	*(*uint8)(unsafe.Add(a, uint32(pq+ah9))) = uint8(auX)
	cS = eL
	cN = gx
	cO = gy
	cP = eC
	cQ = gz
	goto p
cr:
	ah4 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ah0
	at = ah4
	au = ah1 - ah4
	av = 318
	aw = ah2
	ax = ah3
	goto g
cs:
	ahZ = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ahV
	at = ahZ
	au = ahW - ahZ
	av = 314
	aw = ahX
	ax = ahY
	goto g
ct:
	ahU = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ahQ
	at = ahU
	au = ahR - ahU
	av = 284
	aw = ahS
	ax = ahT
	goto g
ad:
	ahP = *(*int32)(unsafe.Add(a, _consts[2]))
	as = pm
	at = ahP
	au = pn - ahP
	av = 295
	aw = po
	ax = pp
	goto g
cu:
	as = ahL
	at = Eo
	au = ahM - Eo
	av = 286
	aw = ahN
	ax = ahO
	goto g
cv:
	auI = *(*int32)(unsafe.Add(a, _consts[2]))
	ahL = ahH
	ahM = ahI
	ahN = ahJ
	ahO = ahK
	Eo = auI
	goto cu
ax:
	auH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = tx - auH
	eL = tv
	gx = tw
	gl = 0
	gy = 265
	eC = ty
	gz = tz
	goto H
cw:
	ahG = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ahC
	at = ahG
	au = ahD - ahG
	av = 279
	aw = ahE
	ax = ahF
	goto g
cx:
	Eb = *(*int32)(unsafe.Add(a, _consts[2]))
	Ec = ahj - Eb
	*(*int32)(unsafe.Add(a, _consts[5])) = Ec
	ahk = 2
	ahl = Eb + ahk
	ahm = Ec - ahk
	if ahm == 0 {
		goto iC
	}
	Ed = ahm
	yz = ahl
iD:
	ahn = int32(*(*uint8)(unsafe.Add(a, uint32(yz))))
	if base.B2i32(ahn != 95)&base.B2i32(ahn != 48) != 0 {
		pk = Ed
		tt = yz
		goto cy
	}
	aho = 1
	ahp = Ed - aho
	if ahp != 0 {
		Ed = ahp
		yz = yz + aho
		goto iD
	}
	pk = 0
	tt = Eb + Ec
cy:
	Ee = Fn27941(m, tt, 95, pk)
	a = m.M
	if Ee != 0 {
		goto iE
	}
	yB = pk
	h0 = tt
iF:
	if 8 <= uint32(yB) {
		goto iG
	}
	if yB != 0 {
		goto co
	}
	aih = 0
	goto cn
cz:
	ag3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ag4 = ag2 - ag3
	*(*int32)(unsafe.Add(a, _consts[5])) = ag4
	ag5 = 2
	ag6 = ag3 + ag5
	D3 = ag4 - ag5
	D4 = Fn27941(m, ag6, 95, D3)
	a = m.M
	if D3 != 0 {
		goto iH
	}
iI:
	*(*int32)(unsafe.Add(a, uint32(ix)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	cS = ix
	cN = tp
	cO = 260
	cP = m8
	cQ = tq
	goto p
cA:
	DT = *(*int32)(unsafe.Add(a, _consts[2]))
	DU = agG - DT
	*(*int32)(unsafe.Add(a, _consts[5])) = DU
	agH = 2
	agI = DT + agH
	agJ = DU - agH
	if agJ == 0 {
		goto iJ
	}
	DV = agJ
	yu = agI
iK:
	agK = int32(*(*uint8)(unsafe.Add(a, uint32(yu))))
	if base.B2i32(agK != 95)&base.B2i32(agK != 48) != 0 {
		pi = DV
		tn = yu
		goto cB
	}
	agL = 1
	agM = DV - agL
	if agM != 0 {
		DV = agM
		yu = yu + agL
		goto iK
	}
	pi = 0
	tn = DT + DU
cB:
	DW = Fn27941(m, tn, 95, pi)
	a = m.M
	if DW != 0 {
		goto iL
	}
	D0 = pi
	jc = tn
iM:
	if uint32(D0) <= 31 {
		goto iN
	}
	agR = ph + 56
	agS = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	if agS == 48 {
		goto iO
	}
	agT = jc
	D1 = agS
iP:
	if D1&254 != 48 {
		agZ = jc
		ajn = E6
		goto iQ
	}
	agU = agT
	agV = D1
iR:
	agW = agU
	agX = agV
	E7 = E6
iS:
	ajm = base.F64_add(base.F64_add(base.F64_add(E7, E7), base.F64_convert_i32_u(agX)), float64(-48))
	D2 = agW + 1
	agY = int32(*(*uint8)(unsafe.Add(a, uint32(D2))))
	if agY&254 == 48 {
		agW = D2
		agX = agY
		E7 = ajm
		goto iS
	}
	agZ = D2
	ajn = ajm
iQ:
	if agR != 0 {
		goto iT
	}
iU:
	*(*int32)(unsafe.Add(a, uint32(ls)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(ls))) = ajn
	ag0 = 261
	if DW == 0 {
		cS = ls
		cN = ys
		cO = ag0
		cP = ph
		cQ = yt
		goto p
	}
	ag1 = ag0
iV:
	Fn9438(m, jc)
	a = m.M
	auv = m.ExcPending
	if auv != 0 {
		goto c
	}
	cS = ls
	cN = ys
	cO = ag1
	cP = ph
	cQ = yt
	goto p
ae:
	auo = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = pe - auo
	eL = pc
	gx = pd
	gl = 1
	gy = 263
	eC = pf
	gz = pg
	goto H
cC:
	agF = *(*int32)(unsafe.Add(a, _consts[2]))
	as = agB
	at = agF
	au = agC - agF
	av = 331
	aw = agD
	ax = agE
	goto g
iW:
	if uint32(pa) <= 21 {
		goto iX
	}
	switch pa - 22 {
	case 0:
		ahV = lo
		ahW = lp
		ahX = lq
		ahY = lr
		goto cs
	default:
		ah0 = lo
		ah1 = lp
		ah2 = lq
		ah3 = lr
		goto cr
	case 2:
		agB = lo
		agC = lp
		agD = lq
		agE = lr
		goto cC
	}
cD:
	if uint32(yr) <= 15 {
		goto iY
	}
	switch yr - 16 {
	case 0:
		lt = pb
		yx = m4
		ahj = m5
		pj = m6
		Fa = E5
		yy = m7
		goto cx
	default:
		ahC = m4
		ahD = m5
		ahE = m6
		ahF = m7
		goto cw
	case 2:
		tv = pb
		tw = m4
		tx = m5
		ty = m6
		tz = m7
		goto ax
	}
cE:
	if 18 < uint32(pa) {
		goto iW
	}
	pb = agA
	m4 = lo
	yr = pa
	m5 = lp
	m6 = lq
	E5 = ajl
	m7 = lr
	goto cD
cF:
	if uint32(yq) <= 1 {
		goto iZ
	}
	if yq == 2 {
		zh = tk
		zi = tl
		zj = tm
		goto aQ
	}
	aun = *(*int32)(unsafe.Add(a, _consts[2]))
	g9 = agy
	na = agz
	lu = aun
	yI = tk
	iy = tl
	nb = tm
	goto aT
aU:
	eL = ym
	gx = yn
	gl = 0
	gy = 262
	eC = yo
	gz = yp
	goto H
bo:
	aum = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = DQ - aum
	ym = DO
	yn = DP
	yo = DR
	yp = DS
	goto aU
cG:
	agx = *(*int32)(unsafe.Add(a, _consts[2]))
	as = agt
	at = agx
	au = agu - agx
	av = 301
	aw = agv
	ax = agw
	goto g
cH:
	ags = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ago
	at = ags
	au = agp - ags
	av = 277
	aw = agq
	ax = agr
	goto g
cI:
	agn = *(*int32)(unsafe.Add(a, _consts[2]))
	as = agj
	at = agn
	au = agk - agn
	av = 287
	aw = agl
	ax = agm
	goto g
cJ:
	agi = *(*int32)(unsafe.Add(a, _consts[2]))
	as = age
	at = agi
	au = agf - agi
	av = 311
	aw = agg
	ax = agh
	goto g
cK:
	agd = *(*int32)(unsafe.Add(a, _consts[2]))
	as = af9
	at = agd
	au = aga - agd
	av = 292
	aw = agb
	ax = agc
	goto g
bp:
	*(*int32)(unsafe.Add(a, _consts[5])) = DL - DK
	o = 377
	p = DM
	q = DN
	goto d
cL:
	if uint32(yl) <= 9 {
		goto i0
	}
	switch yl - 10 {
	case 0:
		age = o9
		agf = m1
		agg = m2
		agh = m3
		goto cJ
	default:
		agj = o9
		agk = m1
		agl = m2
		agm = m3
		goto cI
	case 2:
		ago = o9
		agp = m1
		agq = m2
		agr = m3
		goto cH
	}
aV:
	DI = yi - mZ
	*(*int32)(unsafe.Add(a, _consts[5])) = DI
	auf = Fn27941(m, mZ, 95, DI)
	a = m.M
	if auf != 0 {
		goto i1
	}
	av8 = Fn11780(m, mZ, m0+56)
	a = m.M
	auk = m.ExcPending
	if auk != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(jZ)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(jZ))) = av8
	cS = jZ
	cN = th
	cO = 261
	cP = m0
	cQ = ti
	goto p
cM:
	af7 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = af3
	at = af7
	au = af4 - af7
	av = 335
	aw = af5
	ax = af6
	goto g
cN:
	af2 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = afY
	at = af2
	au = afZ - af2
	av = 354
	aw = af0
	ax = af1
	goto g
cO:
	as = afU
	at = DH
	au = afV - DH
	av = 353
	aw = afW
	ax = afX
	goto g
i2:
	aue = *(*int32)(unsafe.Add(a, _consts[2]))
	afU = bH
	DH = aue
	afV = bV
	afW = bI
	afX = bJ
	goto cO
cP:
	afT = *(*int32)(unsafe.Add(a, _consts[2]))
	as = afP
	at = afT
	au = afQ - afT
	av = 276
	aw = afR
	ax = afS
	goto g
cQ:
	afO = *(*int32)(unsafe.Add(a, _consts[2]))
	as = afK
	at = afO
	au = afL - afO
	av = 273
	aw = afM
	ax = afN
	goto g
P:
	tg = *(*int32)(unsafe.Add(a, _consts[2]))
	DF = tg ^ -1 + iu
	*(*int32)(unsafe.Add(a, _consts[5])) = DF
	*(*int32)(unsafe.Add(a, _consts[1])) = tg + DF
	afH = 282
	if DF == 0 {
		yD = it
		Ep = tg
		yE = afH
		yF = iv
		yG = iw
		goto bn
	}
	aub = *(*int32)(unsafe.Add(a, _consts[0]))
	yg = tg
	yh = aub
i3:
	auc = int32(*(*uint8)(unsafe.Add(a, uint32(yg))))
	switch auc - 10 {
	case 0:
		goto cR
	default:
		DG = yh
	case 3:
		goto i4
	}
cS:
	afJ = yg + 1
	if uint32(afJ) < uint32(iu-1) {
		yg = afJ
		yh = DG
		goto i3
	}
	yD = it
	Ep = tg
	yE = afH
	yF = iv
	yG = iw
	goto bn
ay:
	aua = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = td - aua
	eL = tb
	gx = tc
	gl = 10
	gy = 264
	eC = te
	gz = tf
	goto H
cT:
	afG = *(*int32)(unsafe.Add(a, _consts[2]))
	as = afC
	at = afG
	au = afD - afG
	av = 351
	aw = afE
	ax = afF
	goto g
cU:
	afB = *(*int32)(unsafe.Add(a, _consts[2]))
	as = afx
	at = afB
	au = afy - afB
	av = 283
	aw = afz
	ax = afA
	goto g
cV:
	afw = *(*int32)(unsafe.Add(a, _consts[2]))
	as = afs
	at = afw
	au = aft - afw
	av = 341
	aw = afu
	ax = afv
	goto g
cW:
	afr = *(*int32)(unsafe.Add(a, _consts[2]))
	as = afn
	at = afr
	au = afo - afr
	av = 298
	aw = afp
	ax = afq
	goto g
cX:
	afm = *(*int32)(unsafe.Add(a, _consts[2]))
	as = afi
	at = afm
	au = afj - afm
	av = 300
	aw = afk
	ax = afl
	goto g
cY:
	afh = *(*int32)(unsafe.Add(a, _consts[2]))
	as = afd
	at = afh
	au = afe - afh
	av = 350
	aw = aff
	ax = afg
	goto g
cZ:
	afc = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ae8
	at = afc
	au = ae9 - afc
	av = 349
	aw = afa
	ax = afb
	goto g
c0:
	as = ae4
	at = DE
	au = ae5 - DE
	av = 325
	aw = ae6
	ax = ae7
	goto g
c1:
	as = ae0
	at = DD
	au = ae1 - DD
	av = 342
	aw = ae2
	ax = ae3
	goto g
i5:
	at9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ae0 = bH
	DD = at9
	ae1 = bV
	ae2 = bI
	ae3 = bJ
	goto c1
c2:
	aeZ = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aeV
	at = aeZ
	au = aeW - aeZ
	av = 338
	aw = aeX
	ax = aeY
	goto g
c3:
	aeU = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aeQ
	at = aeU
	au = aeR - aeU
	av = 319
	aw = aeS
	ax = aeT
	goto g
c4:
	aeP = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aeL
	at = aeP
	au = aeM - aeP
	av = 303
	aw = aeN
	ax = aeO
	goto g
c5:
	aeK = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aeG
	at = aeK
	au = aeH - aeK
	av = 346
	aw = aeI
	ax = aeJ
	goto g
c6:
	aeF = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aeB
	at = aeF
	au = aeC - aeF
	av = 347
	aw = aeD
	ax = aeE
	goto g
c7:
	aeA = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aew
	at = aeA
	au = aex - aeA
	av = 330
	aw = aey
	ax = aez
	goto g
c8:
	aev = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aer
	at = aev
	au = aes - aev
	av = 310
	aw = aet
	ax = aeu
	goto g
c9:
	aeq = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aem
	at = aeq
	au = aen - aeq
	av = 294
	aw = aeo
	ax = aep
	goto g
da:
	ael = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aeh
	at = ael
	au = aei - ael
	av = 308
	aw = aej
	ax = aek
	goto g
db:
	aeg = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aec
	at = aeg
	au = aed - aeg
	av = 345
	aw = aee
	ax = aef
	goto g
dc:
	aeb = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ad7
	at = aeb
	au = ad8 - aeb
	av = 322
	aw = ad9
	ax = aea
	goto g
dd:
	ad6 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ad2
	at = ad6
	au = ad3 - ad6
	av = 348
	aw = ad4
	ax = ad5
	goto g
az:
	ad1 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = s7
	at = ad1
	au = s8 - ad1
	av = 275
	aw = s9
	ax = ta
	goto g
de:
	as = adX
	at = DC
	au = adY - DC
	av = 324
	aw = adZ
	ax = ad0
	goto g
aA:
	adW = *(*int32)(unsafe.Add(a, _consts[2]))
	as = s3
	at = adW
	au = s4 - adW
	av = 272
	aw = s5
	ax = s6
	goto g
df:
	adV = *(*int32)(unsafe.Add(a, _consts[2]))
	as = adR
	at = adV
	au = adS - adV
	av = 297
	aw = adT
	ax = adU
	goto g
dg:
	adQ = *(*int32)(unsafe.Add(a, _consts[2]))
	as = adM
	at = adQ
	au = adN - adQ
	av = 316
	aw = adO
	ax = adP
	goto g
dh:
	adL = *(*int32)(unsafe.Add(a, _consts[2]))
	as = adH
	at = adL
	au = adI - adL
	av = 340
	aw = adJ
	ax = adK
	goto g
B:
	adF = 4
	adG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = adG + adF
	as = fD
	at = adG
	au = adF
	av = 339
	aw = fE
	ax = fF
	goto g
di:
	adE = *(*int32)(unsafe.Add(a, _consts[2]))
	as = adA
	at = adE
	au = adB - adE
	av = 305
	aw = adC
	ax = adD
	goto g
dj:
	adz = *(*int32)(unsafe.Add(a, _consts[2]))
	as = adv
	at = adz
	au = adw - adz
	av = 299
	aw = adx
	ax = ady
	goto g
dk:
	adu = *(*int32)(unsafe.Add(a, _consts[2]))
	as = adq
	at = adu
	au = adr - adu
	av = 302
	aw = ads
	ax = adt
	goto g
dl:
	adp = *(*int32)(unsafe.Add(a, _consts[2]))
	as = adl
	at = adp
	au = adm - adp
	av = 321
	aw = adn
	ax = ado
	goto g
dm:
	adk = *(*int32)(unsafe.Add(a, _consts[2]))
	as = adg
	at = adk
	au = adh - adk
	av = 313
	aw = adi
	ax = adj
	goto g
dn:
	as = adc
	at = DB
	au = add - DB
	av = 326
	aw = ade
	ax = adf
	goto g
do:
	adb = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ac7
	at = adb
	au = ac8 - adb
	av = 320
	aw = ac9
	ax = ada
	goto g
af:
	ac6 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = o5
	at = ac6
	au = o6 - ac6
	av = 296
	aw = o7
	ax = o8
	goto g
dp:
	as = ac2
	at = DA
	au = ac3 - DA
	av = 288
	aw = ac4
	ax = ac5
	goto g
i6:
	at8 = *(*int32)(unsafe.Add(a, _consts[2]))
	ac2 = bH
	DA = at8
	ac3 = bV
	ac4 = bI
	ac5 = bJ
	goto dp
aB:
	ac1 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = sZ
	at = ac1
	au = s0 - ac1
	av = 281
	aw = s1
	ax = s2
	goto g
dq:
	as = acX
	at = Dz
	au = acY - Dz
	av = 293
	aw = acZ
	ax = ac0
	goto g
i7:
	at7 = *(*int32)(unsafe.Add(a, _consts[2]))
	acX = bH
	Dz = at7
	acY = bV
	acZ = bI
	ac0 = bJ
	goto dq
dr:
	acW = *(*int32)(unsafe.Add(a, _consts[2]))
	as = acS
	at = acW
	au = acT - acW
	av = 332
	aw = acU
	ax = acV
	goto g
ds:
	acR = *(*int32)(unsafe.Add(a, _consts[2]))
	as = acN
	at = acR
	au = acO - acR
	av = 337
	aw = acP
	ax = acQ
	goto g
dt:
	acM = *(*int32)(unsafe.Add(a, _consts[2]))
	as = acI
	at = acM
	au = acJ - acM
	av = 317
	aw = acK
	ax = acL
	goto g
du:
	acH = *(*int32)(unsafe.Add(a, _consts[2]))
	as = acD
	at = acH
	au = acE - acH
	av = 280
	aw = acF
	ax = acG
	goto g
dv:
	acC = *(*int32)(unsafe.Add(a, _consts[2]))
	as = acy
	at = acC
	au = acz - acC
	av = 306
	aw = acA
	ax = acB
	goto g
dw:
	acx = *(*int32)(unsafe.Add(a, _consts[2]))
	as = act
	at = acx
	au = acu - acx
	av = 333
	aw = acv
	ax = acw
	goto g
ag:
	acs = *(*int32)(unsafe.Add(a, _consts[2]))
	as = o1
	at = acs
	au = o2 - acs
	av = 323
	aw = o3
	ax = o4
	goto g
dx:
	acr = *(*int32)(unsafe.Add(a, _consts[2]))
	as = acn
	at = acr
	au = aco - acr
	av = 290
	aw = acp
	ax = acq
	goto g
dy:
	acm = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aci
	at = acm
	au = acj - acm
	av = 334
	aw = ack
	ax = acl
	goto g
dz:
	ach = *(*int32)(unsafe.Add(a, _consts[2]))
	as = acd
	at = ach
	au = ace - ach
	av = 312
	aw = acf
	ax = acg
	goto g
dA:
	acc = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ab8
	at = acc
	au = ab9 - acc
	av = 285
	aw = aca
	ax = acb
	goto g
dB:
	ab7 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ab3
	at = ab7
	au = ab4 - ab7
	av = 336
	aw = ab5
	ax = ab6
	goto g
dC:
	ab2 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = abY
	at = ab2
	au = abZ - ab2
	av = 315
	aw = ab0
	ax = ab1
	goto g
dD:
	abX = *(*int32)(unsafe.Add(a, _consts[2]))
	as = abT
	at = abX
	au = abU - abX
	av = 307
	aw = abV
	ax = abW
	goto g
dE:
	abS = *(*int32)(unsafe.Add(a, _consts[2]))
	as = abO
	at = abS
	au = abP - abS
	av = 344
	aw = abQ
	ax = abR
	goto g
Y:
	abN = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = abN
	at6 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = at6 + abN
	o = 409
	p = mX
	q = mY
	goto d
dF:
	abM = *(*int32)(unsafe.Add(a, _consts[2]))
	as = abI
	at = abM
	au = abJ - abM
	av = 343
	aw = abK
	ax = abL
	goto g
dG:
	abH = *(*int32)(unsafe.Add(a, _consts[2]))
	as = abD
	at = abH
	au = abE - abH
	av = 309
	aw = abF
	ax = abG
	goto g
dH:
	at5 = *(*int32)(unsafe.Add(a, _consts[2]))
	ahL = abz
	ahM = abA
	ahN = abB
	ahO = abC
	Eo = at5
	goto cu
dI:
	aby = *(*int32)(unsafe.Add(a, _consts[2]))
	as = abu
	at = aby
	au = abv - aby
	av = 274
	aw = abw
	ax = abx
	goto g
ah:
	abt = *(*int32)(unsafe.Add(a, _consts[2]))
	as = oX
	at = abt
	au = oY - abt
	av = 289
	aw = oZ
	ax = o0
	goto g
dJ:
	abs = *(*int32)(unsafe.Add(a, _consts[2]))
	as = abo
	at = abs
	au = abp - abs
	av = 291
	aw = abq
	ax = abr
	goto g
dK:
	abn = *(*int32)(unsafe.Add(a, _consts[2]))
	as = abj
	at = abn
	au = abk - abn
	av = 304
	aw = abl
	ax = abm
	goto g
dL:
	at4 = *(*int32)(unsafe.Add(a, _consts[2]))
	jZ = abe
	th = abf
	mZ = at4
	yi = abg
	m0 = abh
	ti = abi
	goto aV
dM:
	if 13 <= uint32(jY) {
		agA = oW
		lo = mT
		pa = jY
		lp = mU
		lq = mV
		ajl = E4
		lr = mW
		goto cE
	}
	if 7 <= uint32(jY) {
		o9 = mT
		yl = jY
		m1 = mU
		m2 = mV
		m3 = mW
		goto cL
	}
	if uint32(jY) < 4 {
		agy = oW
		agz = mT
		yq = jY
		tk = mU
		tl = mV
		tm = mW
		goto cF
	}
	if jY == 6 {
		pr = oW
		nc = mT
		j0 = mU
		ps = aa4
		j1 = mV
		pt = aa5
		pu = aa6
		pG = E4
		pv = aa7
		pw = aa8
		nd = mW
		px = aa9
		py = aba
		pz = abb
		pA = abc
		pB = abd
		goto aw
	}
	if jY == 4 {
		DO = oW
		DP = mT
		DQ = mU
		DR = mV
		DS = mW
		goto bo
	}
	abe = oW
	abf = mT
	abg = mU
	abh = mV
	abi = mW
	goto dL
dN:
	aa3 = *(*int32)(unsafe.Add(a, _consts[2]))
	as = aaZ
	at = aa3
	au = aa0 - aa3
	av = 278
	aw = aa1
	ax = aa2
	goto g
aC:
	aaY = 4
	*(*int32)(unsafe.Add(a, _consts[5])) = aaY
	at3 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = at3 + aaY
	ym = sV
	yn = sW
	yo = sX
	yp = sY
	goto aU
i8:
	if 95 < uint32(cW) {
		af3 = bH
		af4 = bV
		af5 = bI
		af6 = bJ
		goto cM
	}
	if cW != 94 {
		afY = bH
		afZ = bV
		af0 = bI
		af1 = bJ
		goto cN
	}
	sV = yf
	sW = bH
	sX = bI
	sY = bJ
	goto aC
dO:
	as = aaU
	at = Dy
	au = aaV - Dy
	av = 352
	aw = aaW
	ax = aaX
	goto g
bq:
	if uint32(cW) <= 72 {
		goto i9
	}
	if uint32(cW) <= 84 {
		goto ja
	}
	if uint32(cW) <= 90 {
		goto jb
	}
	if 93 < uint32(cW) {
		goto i8
	}
	switch cW - 91 {
	case 0:
		it = bH
		iu = bV
		iv = bI
		iw = bJ
		goto P
	default:
	case 2:
		goto i2
	}
	at2 = *(*int32)(unsafe.Add(a, _consts[2]))
	aaU = bH
	Dy = at2
	aaV = bV
	aaW = bI
	aaX = bJ
	goto dO
dP:
	if uint32(fM) <= 36 {
		goto jc
	}
	if uint32(fM) <= 42 {
		goto jd
	}
	if uint32(fM) <= 45 {
		goto je
	}
	switch fM - 46 {
	case 0:
		acI = ei
		acJ = ej
		acK = dW
		acL = dX
		goto dt
	default:
		acN = ei
		acO = ej
		acP = dW
		acQ = dX
		goto ds
	case 2:
		acS = ei
		acT = ej
		acU = dW
		acV = dX
		goto dr
	}
e:
	ye = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ye
	if 49 <= uint32(w) {
		yf = C
		bH = x
		cW = w
		bV = ye
		bI = y
		bJ = z
		goto bq
	}
	if uint32(w) < 25 {
		oW = C
		mT = x
		jY = w
		mU = ye
		aa4 = D
		mV = y
		aa5 = E
		aa6 = F
		E4 = O
		aa7 = G
		aa8 = H
		mW = z
		aa9 = I
		aba = J
		abb = K
		abc = L
		abd = N
		goto dM
	}
	ei = x
	fM = w
	ej = ye
	dW = y
	dX = z
	goto dP
jf:
	mG = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = mG
	*(*int32)(unsafe.Add(a, _consts[1])) = mG
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(i8) <= 34 {
		goto jg
	}
	if uint32(i8) <= 45 {
		goto jh
	}
	if uint32(i8) < 48 {
		goto aW
	}
	if i8 != 61 {
		tK = mG
		tL = c
		tM = e
		goto av
	}
	aac = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = aac
	*(*int32)(unsafe.Add(a, _consts[1])) = b + aac
	o = 362
	p = c
	q = e
	goto d
dQ:
	xI = ZM + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = xI
	*(*int32)(unsafe.Add(a, _consts[5])) = xI - b
	if uint32(xI) < uint32(b1) {
		goto ji
	}
jj:
	*(*int32)(unsafe.Add(a, _consts[5])) = b1 - b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	cS = l
	cN = h
	cO = 268
	cP = c
	cQ = e
	goto p
jk:
	ZM = b
	goto dQ
dR:
	if 3 < uint32(C5) {
		abe = l
		abf = h
		abg = C6
		abh = c
		abi = e
		goto dL
	}
	agy = l
	agz = h
	yq = C5
	tk = C6
	tl = c
	tm = e
	goto cF
l:
	ZL = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ZL
	C5 = br
	C6 = ZL
	goto dR
jl:
	gv = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = gv
	*(*int32)(unsafe.Add(a, _consts[1])) = gv
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(eq) <= 83 {
		goto jm
	}
	if uint32(eq) <= 102 {
		goto jn
	}
	if 111 < uint32(eq) {
		goto jo
	}
	switch eq - 105 {
	case 0, 6:
		goto J
	default:
		gA = gv
		eT = c
		gB = e
		goto F
	}
jp:
	YF = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = YF
	*(*int32)(unsafe.Add(a, _consts[1])) = b + YF
	ar9 = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	asa = Fn11486(m, ar9)
	a = m.M
	asb = m.ExcPending
	if asb != 0 {
		goto c
	}
	if h == 0 {
		goto dS
	}
	if asa == 0 {
		goto dS
	}
	o = 412
	p = c
	q = e
	goto d
jq:
	YC = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = YC
	ar7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch ar7 - 42 {
	case 0:
		goto jr
	default:
		ek = b
		es = YC
		et = c
		eu = e
		goto x
	case 19:
		goto js
	}
jt:
	Yz = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Yz
	ar6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch ar6 - 43 {
	case 0:
		goto ju
	default:
		ek = b
		es = Yz
		et = c
		eu = e
		goto x
	case 18:
		goto jv
	}
jw:
	Yy = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Yy
	ek = b
	es = Yy
	et = c
	eu = e
	goto x
jx:
	CP = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = CP
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(xe) <= 60 {
		goto jy
	}
	if xe != 61 {
		goto jz
	}
	Yx = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Yx
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Yx
	o = 357
	p = c
	q = e
	goto d
u:
	Yu = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[1])) = Yu
	oW = l
	mT = h
	jY = dM
	mU = Yu
	aa4 = dN
	mV = c
	aa5 = eM
	aa6 = eN
	E4 = ev
	aa7 = dO
	aa8 = dP
	mW = e
	aa9 = fH
	aba = eD
	abb = em
	abc = dQ
	abd = ew
	goto dM
dT:
	*(*int32)(unsafe.Add(a, _consts[1])) = oL + 1
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(oL)+1)))
	if uint32(xc) <= 44 {
		goto jA
	}
	if xc == 45 {
		goto dU
	}
	if 10 <= uint32((xc-48)&255) {
		dM = xb
		dN = fk
		dO = w8
		dP = w9
		dQ = xa
		goto u
	}
	Yt = oL + 1
jB:
	xd = Yt
jC:
	CI = xd + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = CI
	*(*int32)(unsafe.Add(a, _consts[1])) = CI
	if uint32(aV) <= uint32(xd+2) {
		f = aZ
		g = c
		goto b
	}
	CJ = CI
	CL = xd
	mA = CJ
	CK = CL
jD:
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(mA))))
	if uint32(CM) < 48 {
		jZ = l
		th = h
		mZ = b
		yi = mA
		m0 = c
		ti = e
		goto aV
	}
	if uint32(CM) < 58 {
		goto jE
	}
	if CM != 95 {
		jZ = l
		th = h
		mZ = b
		yi = mA
		m0 = c
		ti = e
		goto aV
	}
	CO = CK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = CO
	if uint32(aV) <= uint32(CK+3) {
		f = aZ
		g = c
		goto b
	}
	ar3 = int32(*(*uint8)(unsafe.Add(a, uint32(CO))))
	if 246 <= uint32((ar3-58)&255) {
		xd = CO
		goto jC
	}
	br = 5
	goto l
dV:
	oL = i7
	w8 = Yo
	w9 = i7
	xa = jX
	xb = 5
	goto dT
aD:
	jZ = l
	th = h
	mZ = b
	yi = st
	m0 = c
	ti = e
	goto aV
dW:
	CE = Yr
	CF = Yn
	i7 = Yp
	jX = Yq
dX:
	if CE == 0 {
		goto jF
	}
	if uint32(jX) <= 69 {
		goto jG
	}
	if uint32(jX) <= 95 {
		goto jH
	}
	if jX == 101 {
		goto dV
	}
	st = i7
	goto aD
jI:
	ss = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = ss
	*(*int32)(unsafe.Add(a, _consts[1])) = ss
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(w6) <= 47 {
		goto jJ
	}
	if 58 <= uint32(w6) {
		goto jK
	}
	Yn = ss
	Yo = ci
	Yp = cj
	Yq = ck
	Yr = 0
	goto dW
jL:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(w5) <= 46 {
		goto jM
	}
	if w5 != 47 {
		goto jN
	}
	Yg = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Yg
	tN = Yg
	goto ce
br:
	w4 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[1])) = w4
	if 13 <= uint32(mz) {
		pb = l
		m4 = h
		yr = mz
		m5 = w4
		m6 = c
		E5 = ev
		m7 = e
		goto cD
	}
	if 7 <= uint32(mz) {
		o9 = h
		yl = mz
		m1 = w4
		m2 = c
		m3 = e
		goto cL
	}
	C5 = mz
	C6 = w4
	goto dR
dY:
	Yc = 3
	w2 = oG
jO:
	Yd = w2 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Yd
	w3 = w2 + 2
	if uint32(aV) <= uint32(w3) {
		f = aZ
		g = c
		goto b
	}
	arV = int32(*(*uint8)(unsafe.Add(a, uint32(Yd))))
	arW = int32(*(*uint8)(unsafe.Add(a, uint32(arV)+uint32(_consts[14]))))
	if arW&32 == 0 {
		mz = Yc
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = w3
	*(*int32)(unsafe.Add(a, _consts[1])) = w3
	if uint32(aV) <= uint32(w2+3) {
		f = aZ
		g = c
		goto b
	}
	oJ = w3
jP:
	Ye = int32(*(*uint8)(unsafe.Add(a, uint32(oJ))))
	arX = int32(*(*uint8)(unsafe.Add(a, uint32(Ye)+uint32(_consts[14]))))
	if arX&32 != 0 {
		goto jQ
	}
	if Ye == 95 {
		Yc = 16
		w2 = oJ
		goto jO
	}
	lt = l
	yx = h
	ahj = oJ
	pj = c
	Fa = ev
	yy = e
	goto cx
dZ:
	Cx = X9
	ip = X7
	Cy = b
	i6 = X8
d0:
	if Cx == 0 {
		goto jR
	}
	arS = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+uint32(_consts[15]))))
	if arS&64 != 0 {
		goto jS
	}
	if uint32(i6) <= 69 {
		goto jT
	}
	if uint32(i6) <= 95 {
		goto jU
	}
	if i6 != 101 {
		g9 = l
		na = h
		lu = b
		yI = ip
		iy = c
		nb = e
		goto aT
	}
jV:
	oL = ip
	w8 = i6
	w9 = cj
	xa = ck
	xb = 3
	goto dT
jW:
	oG = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = oG
	*(*int32)(unsafe.Add(a, _consts[1])) = oG
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(lf) <= 88 {
		goto jX
	}
	if 110 < uint32(lf) {
		goto jY
	}
	if lf != 98 {
		goto aX
	}
jZ:
	X1 = 3
	wW = oG
j0:
	X2 = wW + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = X2
	wX = wW + 2
	if uint32(aV) <= uint32(wX) {
		f = aZ
		g = c
		goto b
	}
	arP = int32(*(*uint8)(unsafe.Add(a, uint32(X2))))
	if uint32((arP-50)&255) < 254 {
		mz = X1
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = wX
	*(*int32)(unsafe.Add(a, _consts[1])) = wX
	if uint32(aV) <= uint32(wW+3) {
		f = aZ
		g = c
		goto b
	}
	oH = wX
j1:
	X3 = int32(*(*uint8)(unsafe.Add(a, uint32(oH))))
	if 253 < uint32((X3-50)&255) {
		goto j2
	}
	if X3&255 == 95 {
		X1 = 14
		wW = oH
		goto j0
	}
	ls = l
	ys = h
	agG = oH
	ph = c
	E6 = ev
	yt = e
	goto cA
j3:
	XZ = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = XZ
	arO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if arO != 58 {
		ek = b
		es = XZ
		et = c
		eu = e
		goto x
	}
	X0 = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = X0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + X0
	o = 402
	p = c
	q = e
	goto d
d1:
	*(*int32)(unsafe.Add(a, _consts[1])) = wO + 1
	W5 = wO + 3
	if uint32(aV) <= uint32(W5) {
		f = aZ
		g = c
		goto b
	}
	i5 = wO + 2
	wP = W5
j4:
	B4 = i5 - 1
	in = int32(*(*uint8)(unsafe.Add(a, uint32(B4))))
	if 39 < uint32(in) {
		goto j5
	}
	if uint32(in) <= 32 {
		goto j6
	}
	switch in - 34 {
	case 0:
		goto j7
	default:
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	case 5:
		goto j8
	}
j9:
	W4 = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = W4
	*(*int32)(unsafe.Add(a, _consts[1])) = b + W4
	o = 376
	p = c
	q = e
	goto d
ka:
	W3 = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = W3
	*(*int32)(unsafe.Add(a, _consts[1])) = b + W3
	o = 365
	p = c
	q = e
	goto d
d2:
	*(*int32)(unsafe.Add(a, _consts[5])) = W2 - b
	o = 371
	p = c
	q = e
	goto d
kb:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(wN) < 60 {
		goto bl
	}
	if wN != 60 {
		goto kc
	}
	sk = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = sk
	*(*int32)(unsafe.Add(a, _consts[1])) = sk
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(B3) < 60 {
		DK = b
		DL = sk
		DM = c
		DN = e
		goto bp
	}
	if B3 == 60 {
		goto kd
	}
	if uint32(B3) < 62 {
		goto ka
	}
	DK = b
	DL = sk
	DM = c
	DN = e
	goto bp
ke:
	B1 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = B1
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(B2) < 61 {
		ek = b
		es = B1
		et = c
		eu = e
		goto x
	}
	if B2 != 61 {
		goto kf
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	aqT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aqT != 61 {
		goto kg
	}
	W0 = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = W0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + W0
	o = 372
	p = c
	q = e
	goto d
kh:
	BZ = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = BZ
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(B0) < 61 {
		ek = b
		es = BZ
		et = c
		eu = e
		goto x
	}
	if B0 != 61 {
		goto ki
	}
	WX = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = WX
	*(*int32)(unsafe.Add(a, _consts[1])) = b + WX
	o = 375
	p = c
	q = e
	goto d
kj:
	wK = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = wK
	*(*int32)(unsafe.Add(a, _consts[1])) = wK
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(wL) <= 61 {
		goto kk
	}
	if wL != 62 {
		goto kl
	}
	WP = 2
	WQ = b + WP
	*(*int32)(unsafe.Add(a, _consts[1])) = WQ
	aqO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch aqO - 10 {
	case 0:
		WT = WP
		goto d3
	default:
		wM = WQ
	case 3:
		goto km
	}
d4:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = wM - b
	aqQ = int32(*(*uint8)(unsafe.Add(a, uint32(wM-1))))
	if aqQ != 62 {
		goto kn
	}
ko:
	if h != 0 {
		goto kp
	}
	WW = 396
kq:
	o = WW
	p = c
	q = e
	goto d
d5:
	BX = WJ
	ox = WG
	wI = WH
	si = WI
d6:
	if BX == 0 {
		goto kr
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = si
	*(*int32)(unsafe.Add(a, _consts[1])) = si
	if uint32(wH) <= uint32(wI+3) {
		f = aZ
		g = c
		goto b
	}
	i4 = si
ks:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(i4))))
	if uint32(le) <= 92 {
		goto kt
	}
	if uint32(le) <= 96 {
		goto ku
	}
	if 123 <= base.I32_extend8_s(le) {
		tv = l
		tw = h
		tx = i4
		ty = c
		tz = e
		goto ax
	}
bs:
	BY = i4 + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = BY
	*(*int32)(unsafe.Add(a, _consts[1])) = BY
	if uint32(i4+2) < uint32(wH) {
		i4 = BY
		goto ks
	}
	f = aZ
	g = c
	goto b
h:
	WE = aT + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = WE
	ov = aT + 2
	aqJ = *(*int32)(unsafe.Add(a, _consts[4]))
	WF = aqJ + 32
	if uint32(WF) <= uint32(ov) {
		f = aZ
		g = c
		goto b
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(WE))))
	if uint32(ow) < 96 {
		goto kv
	}
	if uint32(ow-123) < 5 {
		C = l
		x = h
		w = aB
		D = aE
		y = c
		E = eM
		F = eN
		O = ev
		G = ci
		H = cj
		z = e
		I = ov
		J = eD
		K = em
		L = ck
		N = ew
		goto e
	}
	if ow == 96 {
		C = l
		x = h
		w = aB
		D = aE
		y = c
		E = eM
		F = eN
		O = ev
		G = ci
		H = cj
		z = e
		I = ov
		J = eD
		K = em
		L = ck
		N = ew
		goto e
	}
d7:
	WG = aB
	wH = WF
	WH = aT
	WI = ov
	WJ = 1
	goto d5
d8:
	BT = Wz
	BU = WB
	BV = WA
d9:
	if BU == 0 {
		goto kw
	}
	WC = BV & 255
	aqH = int32(*(*int8)(unsafe.Add(a, uint32(WC)+uint32(_consts[15]))))
	if aqH < 0 {
		goto kx
	}
	WD = *(*int32)(unsafe.Add(a, _consts[1]))
	if WC != 92 {
		DO = l
		DP = h
		DQ = WD
		DR = c
		DS = e
		goto bo
	}
	aB = 4
	aT = WD
	aE = BV
	goto h
a:
	Wz = b
	WA = d
	WB = 1
	goto d8
z:
	Wz = e2
	WA = e3
	WB = 0
	goto d8
f:
	e2 = aq
	e3 = ar
	goto z
ky:
	Wd = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Wd
	*(*int32)(unsafe.Add(a, _consts[1])) = Wd
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(e1) <= 83 {
		goto kz
	}
	if uint32(e1) <= 110 {
		goto kA
	}
	if uint32(e1) < 114 {
		d = e1
		goto a
	}
	if e1 == 114 {
		goto ea
	}
	if 116 <= uint32(e1) {
		d = e1
		goto a
	}
kB:
	se = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = se
	*(*int32)(unsafe.Add(a, _consts[1])) = se
	We = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aqB = int32(*(*int8)(unsafe.Add(a, uint32(We)+uint32(_consts[15]))))
	if aqB < 0 {
		aq = se
		ar = e1
		goto f
	}
	if We != 92 {
		agt = h
		agu = se
		agv = c
		agw = e
		goto cG
	}
	aB = 8
	aT = se
	aE = e1
	goto h
kC:
	V4 = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = V4
	*(*int32)(unsafe.Add(a, _consts[1])) = V4
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(gM) <= 59 {
		goto kD
	}
	if uint32(gM) <= 82 {
		goto kE
	}
	if gM != 114 {
		d = gM
		goto a
	}
kF:
	V5 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = V5
	*(*int32)(unsafe.Add(a, _consts[1])) = V5
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if V6&223 != 69 {
		d = V6
		goto a
	}
	V7 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = V7
	*(*int32)(unsafe.Add(a, _consts[1])) = V7
	V8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if V8&223 != 65 {
		d = V8
		goto a
	}
	V9 = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = V9
	*(*int32)(unsafe.Add(a, _consts[1])) = V9
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if wD&223 != 75 {
		d = wD
		goto a
	}
	sd = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = sd
	*(*int32)(unsafe.Add(a, _consts[1])) = sd
	Wa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aqz = int32(*(*int8)(unsafe.Add(a, uint32(Wa)+uint32(_consts[15]))))
	if aqz < 0 {
		aq = sd
		ar = wD
		goto f
	}
	if Wa != 92 {
		abT = h
		abU = sd
		abV = c
		abW = e
		goto dD
	}
	aB = 35
	aT = sd
	aE = wD
	goto h
kG:
	Vq = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Vq
	*(*int32)(unsafe.Add(a, _consts[1])) = Vq
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(im) <= 79 {
		goto kH
	}
	if 107 < uint32(im) {
		goto kI
	}
	if im != 97 {
		d = im
		goto a
	}
kJ:
	Vr = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Vr
	*(*int32)(unsafe.Add(a, _consts[1])) = Vr
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 84 < uint32(gL) {
		goto kK
	}
	if 76 < uint32(gL) {
		goto kL
	}
	if gL != 76 {
		d = gL
		goto a
	}
kM:
	Vs = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Vs
	*(*int32)(unsafe.Add(a, _consts[1])) = Vs
	Vt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Vt&223 != 76 {
		d = Vt
		goto a
	}
	Vu = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Vu
	*(*int32)(unsafe.Add(a, _consts[1])) = Vu
	Vv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Vv&223 != 65 {
		d = Vv
		goto a
	}
	Vw = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Vw
	*(*int32)(unsafe.Add(a, _consts[1])) = Vw
	Vx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Vx&223 != 66 {
		d = Vx
		goto a
	}
	Vy = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Vy
	*(*int32)(unsafe.Add(a, _consts[1])) = Vy
	Vz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Vz&223 != 76 {
		d = Vz
		goto a
	}
	VA = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = VA
	*(*int32)(unsafe.Add(a, _consts[1])) = VA
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ww&223 != 69 {
		d = ww
		goto a
	}
	r6 = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = r6
	*(*int32)(unsafe.Add(a, _consts[1])) = r6
	VB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aqr = int32(*(*int8)(unsafe.Add(a, uint32(VB)+uint32(_consts[15]))))
	if aqr < 0 {
		aq = r6
		ar = ww
		goto f
	}
	if VB != 92 {
		aec = h
		aed = r6
		aee = c
		aef = e
		goto db
	}
	aB = 69
	aT = r6
	aE = ww
	goto h
kN:
	U5 = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = U5
	*(*int32)(unsafe.Add(a, _consts[1])) = U5
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(gK) <= 79 {
		goto kO
	}
	if 104 < uint32(gK) {
		goto kP
	}
	if gK != 101 {
		d = gK
		goto a
	}
kQ:
	U6 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = U6
	*(*int32)(unsafe.Add(a, _consts[1])) = U6
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 70 < uint32(lc) {
		goto kR
	}
	switch lc - 67 {
	case 0:
		goto eb
	default:
		d = lc
		goto a
	case 3:
		goto ec
	}
j:
	*(*int32)(unsafe.Add(a, _consts[1])) = a1
	yf = a2
	bH = a3
	cW = a4
	bV = a1
	bI = a5
	bJ = a6
	goto bq
bt:
	aqm = *(*int32)(unsafe.Add(a, _consts[13]))
	a2 = BO
	a3 = BP
	a4 = BQ
	a1 = aqm
	a5 = BR
	a6 = BS
	goto j
kS:
	RV = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = RV
	*(*int32)(unsafe.Add(a, _consts[1])) = RV
	RW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch RW - 67 {
	case 0, 32:
		goto kT
	default:
		d = RW
		goto a
	case 9, 41:
		goto kU
	case 10, 42:
		goto kV
	case 11, 43:
		goto kW
	case 19, 51:
		goto kX
	case 21, 53:
		goto kY
	}
kZ:
	Rt = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Rt
	*(*int32)(unsafe.Add(a, _consts[1])) = Rt
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(f8) <= 85 {
		goto k0
	}
	if uint32(f8) <= 110 {
		goto k1
	}
	switch f8 - 111 {
	case 0:
		goto ed
	default:
		d = f8
		goto a
	case 6:
		goto ee
	}
k2:
	Rg = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Rg
	*(*int32)(unsafe.Add(a, _consts[1])) = Rg
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(kR) <= 79 {
		goto k3
	}
	if 108 < uint32(kR) {
		goto k4
	}
	if kR != 108 {
		d = kR
		goto a
	}
k5:
	Rh = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Rh
	*(*int32)(unsafe.Add(a, _consts[1])) = Rh
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Ri&223 != 79 {
		d = Ri
		goto a
	}
	Rj = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Rj
	*(*int32)(unsafe.Add(a, _consts[1])) = Rj
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Rk&223 != 66 {
		d = Rk
		goto a
	}
	Rl = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Rl
	*(*int32)(unsafe.Add(a, _consts[1])) = Rl
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Rm&223 != 65 {
		d = Rm
		goto a
	}
	Rn = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Rn
	*(*int32)(unsafe.Add(a, _consts[1])) = Rn
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if vK&223 != 76 {
		d = vK
		goto a
	}
	ri = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = ri
	*(*int32)(unsafe.Add(a, _consts[1])) = ri
	Ro = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	apL = int32(*(*int8)(unsafe.Add(a, uint32(Ro)+uint32(_consts[15]))))
	if 0 <= apL {
		goto k6
	}
	aq = ri
	ar = vK
	goto f
k7:
	P5 = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = P5
	*(*int32)(unsafe.Add(a, _consts[1])) = P5
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(f7) <= 83 {
		goto k8
	}
	if uint32(f7) <= 109 {
		goto k9
	}
	switch f7 - 110 {
	case 0:
		goto ef
	default:
		d = f7
		goto a
	case 5:
		goto eg
	}
la:
	PM = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = PM
	*(*int32)(unsafe.Add(a, _consts[1])) = PM
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(kN) <= 69 {
		goto lb
	}
	if 97 < uint32(kN) {
		goto lc
	}
	if kN != 97 {
		d = kN
		goto a
	}
ld:
	PN = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = PN
	*(*int32)(unsafe.Add(a, _consts[1])) = PN
	PO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if PO&223 != 77 {
		d = PO
		goto a
	}
	PP = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = PP
	*(*int32)(unsafe.Add(a, _consts[1])) = PP
	PQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if PQ&223 != 69 {
		d = PQ
		goto a
	}
	PR = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = PR
	*(*int32)(unsafe.Add(a, _consts[1])) = PR
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if PS&223 != 83 {
		d = PS
		goto a
	}
	PT = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = PT
	*(*int32)(unsafe.Add(a, _consts[1])) = PT
	PU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if PU&223 != 80 {
		d = PU
		goto a
	}
	PV = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = PV
	*(*int32)(unsafe.Add(a, _consts[1])) = PV
	PW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if PW&223 != 65 {
		d = PW
		goto a
	}
	PX = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = PX
	*(*int32)(unsafe.Add(a, _consts[1])) = PX
	PY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if PY&223 != 67 {
		d = PY
		goto a
	}
	PZ = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = PZ
	*(*int32)(unsafe.Add(a, _consts[1])) = PZ
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Bh&223 != 69 {
		d = Bh
		goto a
	}
	q8 = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = q8
	*(*int32)(unsafe.Add(a, _consts[1])) = q8
	P0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	apC = int32(*(*int8)(unsafe.Add(a, uint32(P0)+uint32(_consts[15]))))
	if apC < 0 {
		aq = q8
		ar = Bh
		goto f
	}
	if P0 != 92 {
		ae0 = h
		DD = b
		ae1 = q8
		ae2 = c
		ae3 = e
		goto c1
	}
	vB = 79
	l5 = q8
le:
	P1 = l5 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = P1
	vC = l5 + 2
	if uint32(aV) <= uint32(vC) {
		f = aZ
		g = c
		goto b
	}
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(P1))))
	if uint32(q9) <= 95 {
		goto lf
	}
	P2 = q9 - 96
	if 31 < uint32(P2) {
		goto bu
	}
	if int32(1)<<(uint(P2)%32)&-134217727 != 0 {
		a2 = l
		a3 = h
		a4 = vB
		a1 = l5
		a5 = c
		a6 = e
		goto j
	}
bu:
	*(*int32)(unsafe.Add(a, _consts[13])) = vC
	*(*int32)(unsafe.Add(a, _consts[1])) = vC
	if uint32(aV) <= uint32(l5+3) {
		f = aZ
		g = c
		goto b
	}
	jC = vC
lg:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	if uint32(kO) <= 92 {
		goto lh
	}
	if uint32(kO) <= 96 {
		goto li
	}
	if 123 <= base.I32_extend8_s(kO) {
		tb = l
		tc = h
		td = jC
		te = c
		tf = e
		goto ay
	}
bv:
	Bi = jC + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Bi
	*(*int32)(unsafe.Add(a, _consts[1])) = Bi
	if uint32(jC+2) < uint32(aV) {
		jC = Bi
		goto lg
	}
	f = aZ
	g = c
	goto b
lj:
	Ph = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Ph
	*(*int32)(unsafe.Add(a, _consts[1])) = Ph
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(kK) <= 85 {
		goto lk
	}
	if 114 < uint32(kK) {
		goto ll
	}
	if kK != 114 {
		d = kK
		goto a
	}
lm:
	Pi = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Pi
	*(*int32)(unsafe.Add(a, _consts[1])) = Pi
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(kL) <= 79 {
		goto ln
	}
	if 105 < uint32(kL) {
		goto lo
	}
	if kL != 105 {
		d = kL
		goto a
	}
lp:
	Pj = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Pj
	*(*int32)(unsafe.Add(a, _consts[1])) = Pj
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 86 < uint32(kM) {
		goto lq
	}
	switch kM - 78 {
	case 0:
		goto eh
	default:
		d = kM
		goto a
	case 8:
		goto ei
	}
lr:
	O0 = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = O0
	*(*int32)(unsafe.Add(a, _consts[1])) = O0
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(kJ) <= 87 {
		goto ls
	}
	if 116 < uint32(kJ) {
		goto lt
	}
	if kJ != 116 {
		d = kJ
		goto a
	}
lu:
	O1 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = O1
	*(*int32)(unsafe.Add(a, _consts[1])) = O1
	O2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if O2&223 != 65 {
		d = O2
		goto a
	}
	O3 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = O3
	*(*int32)(unsafe.Add(a, _consts[1])) = O3
	O4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if O4&223 != 84 {
		d = O4
		goto a
	}
	O5 = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = O5
	*(*int32)(unsafe.Add(a, _consts[1])) = O5
	O6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if O6&223 != 73 {
		d = O6
		goto a
	}
	O7 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = O7
	*(*int32)(unsafe.Add(a, _consts[1])) = O7
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if vs&223 != 67 {
		d = vs
		goto a
	}
	q5 = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = q5
	*(*int32)(unsafe.Add(a, _consts[1])) = q5
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	apk = int32(*(*int8)(unsafe.Add(a, uint32(O8)+uint32(_consts[15]))))
	if apk < 0 {
		aq = q5
		ar = vs
		goto f
	}
	if O8 != 92 {
		adl = h
		adm = q5
		adn = c
		ado = e
		goto dl
	}
	aB = 57
	aT = q5
	aE = vs
	goto h
lv:
	ON = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = ON
	*(*int32)(unsafe.Add(a, _consts[1])) = ON
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(kI) <= 82 {
		goto lw
	}
	if 104 < uint32(kI) {
		goto lx
	}
	if kI != 104 {
		d = kI
		goto a
	}
ly:
	OO = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = OO
	*(*int32)(unsafe.Add(a, _consts[1])) = OO
	OP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if OP&223 != 82 {
		d = OP
		goto a
	}
	OQ = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = OQ
	*(*int32)(unsafe.Add(a, _consts[1])) = OQ
	OR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if OR&223 != 79 {
		d = OR
		goto a
	}
	OS = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = OS
	*(*int32)(unsafe.Add(a, _consts[1])) = OS
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if vq&223 != 87 {
		d = vq
		goto a
	}
	q2 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = q2
	*(*int32)(unsafe.Add(a, _consts[1])) = q2
	OT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aph = int32(*(*int8)(unsafe.Add(a, uint32(OT)+uint32(_consts[15]))))
	if aph < 0 {
		aq = q2
		ar = vq
		goto f
	}
	if OT != 92 {
		acI = h
		acJ = q2
		acK = c
		acL = e
		goto dt
	}
	aB = 46
	aT = q2
	aE = vq
	goto h
lz:
	OE = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = OE
	*(*int32)(unsafe.Add(a, _consts[1])) = OE
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(kH) <= 83 {
		goto lA
	}
	if 110 < uint32(kH) {
		goto lB
	}
	if kH != 110 {
		d = kH
		goto a
	}
lC:
	OF = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = OF
	*(*int32)(unsafe.Add(a, _consts[1])) = OF
	OG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if OG&223 != 83 {
		d = OG
		goto a
	}
	OH = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = OH
	*(*int32)(unsafe.Add(a, _consts[1])) = OH
	OI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if OI&223 != 69 {
		d = OI
		goto a
	}
	OJ = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = OJ
	*(*int32)(unsafe.Add(a, _consts[1])) = OJ
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if vo&223 != 84 {
		d = vo
		goto a
	}
	q0 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = q0
	*(*int32)(unsafe.Add(a, _consts[1])) = q0
	OK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	apf = int32(*(*int8)(unsafe.Add(a, uint32(OK)+uint32(_consts[15]))))
	if apf < 0 {
		aq = q0
		ar = vo
		goto f
	}
	if OK != 92 {
		acS = h
		acT = q0
		acU = c
		acV = e
		goto dr
	}
	aB = 48
	aT = q0
	aE = vo
	goto h
lD:
	OD = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = OD
	gA = OD
	eT = c
	gB = e
	goto F
lE:
	Ox = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ox
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(n9) <= 95 {
		goto lF
	}
	if uint32(n9-123) < 5 {
		goto aY
	}
	if n9 == 96 {
		goto aY
	}
ej:
	Bc = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Bc
	*(*int32)(unsafe.Add(a, _consts[1])) = Bc
	Oy = b + 3
	if uint32(aV) <= uint32(Oy) {
		f = aZ
		g = c
		goto b
	}
	Oz = Ox
	iO = Bc
	l4 = Oy
lG:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	if uint32(kG) <= 92 {
		goto lH
	}
	if uint32(kG) <= 96 {
		goto lI
	}
	if base.I32_extend8_s(kG) < 123 {
		iP = iO
		goto T
	}
	pc = l
	pd = h
	pe = iO
	pf = c
	pg = e
	goto ae
lJ:
	Ov = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ov
	ape = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ape != 61 {
		ek = b
		es = Ov
		et = c
		eu = e
		goto x
	}
	Ow = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Ow
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Ow
	o = 364
	p = c
	q = e
	goto d
lK:
	*(*int32)(unsafe.Add(a, _consts[3])) = 2
	Ou = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Ou
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Ou
	o = 96
	p = c
	q = e
	goto d
lL:
	Os = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Os
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Os
	ao9 = Fn11746(m, 25640724, 25640720)
	a = m.M
	apa = m.ExcPending
	if apa != 0 {
		goto c
	}
	Bb = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = Bb
	*(*uint16)(unsafe.Add(a, uint32(c)+57)) = uint16(Bb)
	Ot = 123
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(Ot)
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(Bb)
	apb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = apb
	apc = Fn11746(m, 25640760, c+56)
	a = m.M
	apd = m.ExcPending
	if apd != 0 {
		goto c
	}
	o = Ot
	p = c
	q = e
	goto d
lM:
	Ba = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ba
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(vn) <= 62 {
		goto lN
	}
	if vn != 124 {
		ek = b
		es = Ba
		et = c
		eu = e
		goto x
	}
	Or = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Or
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Or
	o = 368
	p = c
	q = e
	goto d
lO:
	Oj = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Oj
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Oj
	qY = *(*int32)(unsafe.Add(a, _consts[10]))
	if qY != 0 {
		goto lP
	}
lQ:
	ao4 = *(*int32)(unsafe.Add(a, _consts[16]))
	if base.B2i32(ao4 == 0) == 0 {
		goto lR
	}
lS:
	Om = 125
	ao7 = Fn11486(m, Om)
	a = m.M
	ao8 = m.ExcPending
	if ao8 != 0 {
		goto c
	}
	if ao7 != 0 {
		goto lT
	}
	On = Om
lU:
	if h != 0 {
		goto lV
	}
	Oo = 125
lW:
	o = Oo
	p = c
	q = e
	goto d
lX:
	Oh = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Oh
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Oh
	Oi = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+57)) = uint16(Oi)
	aoX = 91
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aoX)
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(Oi)
	aoY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aoY
	aoZ = Fn11746(m, 25640760, c+56)
	a = m.M
	ao0 = m.ExcPending
	if ao0 != 0 {
		goto c
	}
	o = 355
	p = c
	q = e
	goto d
U:
	eL = l
	gx = h
	gl = 1
	gy = 266
	eC = c
	gz = e
	goto H
lY:
	Ob = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Ob
	*(*int32)(unsafe.Add(a, _consts[1])) = Ob
	Oc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Oc&223 != 73 {
		d = Oc
		goto a
	}
	Od = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Od
	*(*int32)(unsafe.Add(a, _consts[1])) = Od
	Oe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Oe&223 != 83 {
		d = Oe
		goto a
	}
	Of = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Of
	*(*int32)(unsafe.Add(a, _consts[1])) = Of
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if vm&223 != 84 {
		d = vm
		goto a
	}
	qX = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = qX
	*(*int32)(unsafe.Add(a, _consts[1])) = qX
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aoW = int32(*(*int8)(unsafe.Add(a, uint32(Og)+uint32(_consts[15]))))
	if aoW < 0 {
		aq = qX
		ar = vm
		goto f
	}
	if Og != 92 {
		abI = h
		abJ = qX
		abK = c
		abL = e
		goto dF
	}
	aB = 33
	aT = qX
	aE = vm
	goto h
lZ:
	N3 = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = N3
	*(*int32)(unsafe.Add(a, _consts[1])) = N3
	N4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if N4&223 != 65 {
		d = N4
		goto a
	}
	N5 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = N5
	*(*int32)(unsafe.Add(a, _consts[1])) = N5
	N6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if N6&223 != 84 {
		d = N6
		goto a
	}
	N7 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = N7
	*(*int32)(unsafe.Add(a, _consts[1])) = N7
	N8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if N8&223 != 67 {
		d = N8
		goto a
	}
	N9 = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = N9
	*(*int32)(unsafe.Add(a, _consts[1])) = N9
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if vl&223 != 72 {
		d = vl
		goto a
	}
	qW = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = qW
	*(*int32)(unsafe.Add(a, _consts[1])) = qW
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aoV = int32(*(*int8)(unsafe.Add(a, uint32(Oa)+uint32(_consts[15]))))
	if aoV < 0 {
		aq = qW
		ar = vl
		goto f
	}
	if Oa != 92 {
		acy = h
		acz = qW
		acA = c
		acB = e
		goto dv
	}
	aB = 44
	aT = qW
	aE = vl
	goto h
l0:
	N1 = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = N1
	*(*int32)(unsafe.Add(a, _consts[1])) = N1
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if vk&223 != 82 {
		d = vk
		goto a
	}
	qV = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = qV
	*(*int32)(unsafe.Add(a, _consts[1])) = qV
	N2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aoU = int32(*(*int8)(unsafe.Add(a, uint32(N2)+uint32(_consts[15]))))
	if aoU < 0 {
		aq = qV
		ar = vk
		goto f
	}
	if N2 != 92 {
		ago = h
		agp = qV
		agq = c
		agr = e
		goto cH
	}
	aB = 12
	aT = qV
	aE = vk
	goto h
l1:
	Nt = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Nt
	*(*int32)(unsafe.Add(a, _consts[1])) = Nt
	Nu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Nu&223 != 69 {
		d = Nu
		goto a
	}
	Nv = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Nv
	*(*int32)(unsafe.Add(a, _consts[1])) = Nv
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(ih) <= 84 {
		goto l2
	}
	if 112 < uint32(ih) {
		goto l3
	}
	if ih != 97 {
		d = ih
		goto a
	}
l4:
	Nw = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Nw
	*(*int32)(unsafe.Add(a, _consts[1])) = Nw
	Nx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Nx&223 != 68 {
		d = Nx
		goto a
	}
	Ny = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Ny
	*(*int32)(unsafe.Add(a, _consts[1])) = Ny
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Nz&223 != 79 {
		d = Nz
		goto a
	}
	NA = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = NA
	*(*int32)(unsafe.Add(a, _consts[1])) = NA
	NB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if NB&223 != 78 {
		d = NB
		goto a
	}
	NC = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = NC
	*(*int32)(unsafe.Add(a, _consts[1])) = NC
	ND = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ND&223 != 76 {
		d = ND
		goto a
	}
	NE = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = NE
	*(*int32)(unsafe.Add(a, _consts[1])) = NE
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if vh&223 != 89 {
		d = vh
		goto a
	}
	qS = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = qS
	*(*int32)(unsafe.Add(a, _consts[1])) = qS
	NF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aoR = int32(*(*int8)(unsafe.Add(a, uint32(NF)+uint32(_consts[15]))))
	if aoR < 0 {
		aq = qS
		ar = vh
		goto f
	}
	if NF != 92 {
		aew = h
		aex = qS
		aey = c
		aez = e
		goto c7
	}
	aB = 73
	aT = qS
	aE = vh
	goto h
l5:
	Np = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Np
	*(*int32)(unsafe.Add(a, _consts[1])) = Np
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Nq&223 != 65 {
		d = Nq
		goto a
	}
	Nr = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Nr
	*(*int32)(unsafe.Add(a, _consts[1])) = Nr
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if vg&223 != 82 {
		d = vg
		goto a
	}
	qR = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = qR
	*(*int32)(unsafe.Add(a, _consts[1])) = qR
	Ns = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aoQ = int32(*(*int8)(unsafe.Add(a, uint32(Ns)+uint32(_consts[15]))))
	if aoQ < 0 {
		aq = qR
		ar = vg
		goto f
	}
	if Ns == 92 {
		aB = 24
		aT = qR
		aE = vg
		goto h
	}
	agB = h
	agC = qR
	agD = c
	agE = e
	goto cC
l6:
	Nh = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Nh
	*(*int32)(unsafe.Add(a, _consts[1])) = Nh
	Ni = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Ni&223 != 72 {
		d = Ni
		goto a
	}
	Nj = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Nj
	*(*int32)(unsafe.Add(a, _consts[1])) = Nj
	Nk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Nk&223 != 73 {
		d = Nk
		goto a
	}
	Nl = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Nl
	*(*int32)(unsafe.Add(a, _consts[1])) = Nl
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Nm&223 != 76 {
		d = Nm
		goto a
	}
	Nn = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Nn
	*(*int32)(unsafe.Add(a, _consts[1])) = Nn
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if vf&223 != 69 {
		d = vf
		goto a
	}
	qQ = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = qQ
	*(*int32)(unsafe.Add(a, _consts[1])) = qQ
	No = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aoP = int32(*(*int8)(unsafe.Add(a, uint32(No)+uint32(_consts[15]))))
	if aoP < 0 {
		aq = qQ
		ar = vf
		goto f
	}
	if No != 92 {
		acX = h
		Dz = b
		acY = qQ
		acZ = c
		ac0 = e
		goto dq
	}
	aB = 49
	aT = qQ
	aE = vf
	goto h
l7:
	Nd = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Nd
	*(*int32)(unsafe.Add(a, _consts[1])) = Nd
	Ne = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Ne&223 != 79 {
		d = Ne
		goto a
	}
	Nf = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Nf
	*(*int32)(unsafe.Add(a, _consts[1])) = Nf
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ve&223 != 82 {
		d = ve
		goto a
	}
	qP = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = qP
	*(*int32)(unsafe.Add(a, _consts[1])) = qP
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aoO = int32(*(*int8)(unsafe.Add(a, uint32(Ng)+uint32(_consts[15]))))
	if aoO < 0 {
		aq = qP
		ar = ve
		goto f
	}
	if Ng != 92 {
		aaZ = h
		aa0 = qP
		aa1 = c
		aa2 = e
		goto dN
	}
	aB = 25
	aT = qP
	aE = ve
	goto h
bw:
	hd = l
	he = h
	uH = AX
	hf = AV
	qz = h9
	jn = aZ
	hg = uG
	kh = b1
	fN = c
	jo = AW
	hh = eN
	h1 = ev
	hi = ci
	hj = cj
	hk = e
	hl = fH
	hm = eD
	hn = em
	ho = ck
	hp = ew
bx:
	switch uH {
	case 0:
		goto l8
	case 1:
		goto l9
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = qz + 1
	ME = qz + 6
	A6 = *(*int32)(unsafe.Add(a, _consts[4]))
	MF = A6 + 32
	if uint32(MF) <= uint32(ME) {
		f = jn
		g = fN
		goto b
	}
	uY = ME
ma:
	ks = uY - 5
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	if 34 < uint32(lW) {
		goto mb
	}
	if 12 < uint32(lW) {
		goto mc
	}
	if 1 < uint32((lW-9)&255) {
		C = hd
		x = he
		w = hf
		D = hg
		y = fN
		E = ks
		F = hh
		O = h1
		G = hi
		H = hj
		z = hk
		I = hl
		J = hm
		K = hn
		L = ho
		N = hp
		goto e
	}
md:
	*(*int32)(unsafe.Add(a, _consts[1])) = uY - 4
	MG = uY + 1
	if uint32(MG) < uint32(MF) {
		uY = MG
		goto ma
	}
	f = jn
	g = fN
	goto b
ek:
	AV = L0
	AW = eM
	AX = 2
	goto bw
me:
	AV = LZ
	AW = h9
	AX = 1
	goto bw
K:
	aoD = *(*int32)(unsafe.Add(a, _consts[4]))
	WG = ia
	wH = aoD + 32
	WH = ib
	WI = fH
	WJ = 0
	goto d5
mf:
	LS = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = LS
	*(*int32)(unsafe.Add(a, _consts[1])) = LS
	LT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if LT&223 != 73 {
		d = LT
		goto a
	}
	LU = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = LU
	*(*int32)(unsafe.Add(a, _consts[1])) = LU
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if LV&223 != 69 {
		d = LV
		goto a
	}
	LW = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = LW
	*(*int32)(unsafe.Add(a, _consts[1])) = LW
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if LX&223 != 76 {
		d = LX
		goto a
	}
	LY = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = LY
	*(*int32)(unsafe.Add(a, _consts[1])) = LY
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uG&223 != 68 {
		d = uG
		goto a
	}
	h9 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = h9
	*(*int32)(unsafe.Add(a, _consts[1])) = h9
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aoC = int32(*(*int8)(unsafe.Add(a, uint32(jm)+uint32(_consts[15]))))
	if aoC < 0 {
		aq = h9
		ar = uG
		goto f
	}
	if uint32(jm) <= 32 {
		goto mg
	}
	if uint32(jm) <= 46 {
		goto mh
	}
	LZ = 50
	if jm == 47 {
		goto me
	}
	if jm != 92 {
		sZ = h
		s0 = h9
		s1 = c
		s2 = e
		goto aB
	}
	ia = LZ
	ib = h9
	goto K
mi:
	Ju = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Ju
	*(*int32)(unsafe.Add(a, _consts[1])) = Ju
	Jv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Jv != 95 {
		d = Jv
		goto a
	}
	Jw = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Jw
	*(*int32)(unsafe.Add(a, _consts[1])) = Jw
	Jx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch Jx - 67 {
	case 0, 32:
		goto mj
	case 1, 33:
		goto mk
	default:
		d = Jx
		goto a
	case 3, 35:
		goto ml
	case 5, 37:
		goto mm
	case 9, 41:
		goto mn
	case 10, 42:
		goto mo
	case 11, 43:
		goto mp
	case 13, 45:
		goto mq
	case 17, 49:
		goto mr
	}
ms:
	lJ = 0
	AB = b + 4
	if uint32(aV) <= uint32(AB) {
		f = lJ
		g = c
		goto b
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	anK = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+uint32(_consts[17]))))
	if anK&64 != 0 {
		goto mt
	}
	if uint32(h8) <= 63 {
		goto mu
	}
	if uint32(h8) <= 95 {
		goto mv
	}
	if uint32(h8-123) < 5 {
		goto Q
	}
	if h8 == 96 {
		goto Q
	}
el:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	if uint32(aV) <= uint32(b+2) {
		f = lJ
		g = c
		goto b
	}
	uA = 1
mw:
	AC = b + uA
	anO = int32(*(*uint8)(unsafe.Add(a, uint32(AC))))
	anP = int32(*(*int8)(unsafe.Add(a, uint32(anO)+uint32(_consts[17]))))
	if anP < 0 {
		goto mx
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = uA
	anQ = 25640724
	I9 = *(*int32)(unsafe.Add(a, _consts[16]))
	if I9 <= 0 {
		goto my
	}
	anR = *(*int32)(unsafe.Add(a, _consts[18]))
	anS = *(*int32)(unsafe.Add(a, _consts[19]))
	Ja = anR + anS*(I9-1)
mz:
	anT = *(*int32)(unsafe.Add(a, uint32(Ja)))
	*(*int32)(unsafe.Add(a, _consts[3])) = anT
	anU = 25640724
	anV = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = anV - 1
	ym = l
	yn = h
	yo = c
	yp = e
	goto aU
mA:
	IE = 0
	if uint32(jf) <= uint32(jg) {
		f = IE
		g = c
		goto b
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(uz) <= 95 {
		goto mB
	}
	IF = 96
	if uz == IF {
		goto mC
	}
	if uz == 123 {
		goto mD
	}
mE:
	IG = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = IG
	iD = IG
aE:
	*(*int32)(unsafe.Add(a, _consts[5])) = iD - b
	if uint32(b1) < uint32(iD) {
		goto mF
	}
	if uint32(b1) <= uint32(iD) {
		qf = iD
		goto em
	}
	anG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if anG != 92 {
		qf = iD
		goto em
	}
	I0 = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = I0
	qf = I0
em:
	if uint32(b1) <= uint32(qf) {
		AA = qf
		goto en
	}
	nF = qf
mG:
	jl = nF + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = jl
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(nF))))
	switch Ay - 92 {
	case 0:
		goto mH
	case 1, 2, 3:
		ke = jl
		goto ai
	case 4:
		goto aF
	default:
	}
	if Ay == 123 {
		goto mI
	}
	if Ay != 36 {
		ke = jl
		goto ai
	}
	I1 = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	Az = base.I32_extend8_s(I1)
	if Az < 0 {
		goto aF
	}
	if uint32((I1&-33-65)&255) < 26 {
		goto aF
	}
	if Az == 95 {
		goto aF
	}
	if Az&255 != 123 {
		ke = jl
		goto ai
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[1])) = nF
	AA = nF
en:
	I3 = AA - b
	*(*int32)(unsafe.Add(a, _consts[5])) = I3
	anI = Fn11485(m, l, b, I3, 96)
	a = m.M
	anJ = m.ExcPending
	if anJ != 0 {
		goto c
	}
	if anI == 0 {
		goto mJ
	}
	if h != 0 {
		goto mK
	}
	I4 = 268
mL:
	o = I4
	p = c
	q = e
	goto d
mM:
	Ib = 0
	if uint32(jf) <= uint32(jg) {
		f = Ib
		g = c
		goto b
	}
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(ux) <= 35 {
		goto mN
	}
	if ux == 36 {
		goto mO
	}
	if ux == 123 {
		goto mP
	}
mQ:
	Ie = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ie
	iC = Ie
aG:
	*(*int32)(unsafe.Add(a, _consts[5])) = iC - b
	Iv = *(*int32)(unsafe.Add(a, _consts[9]))
	if Iv != 0 {
		goto mR
	}
	if uint32(b1) < uint32(iC) {
		goto mS
	}
	if uint32(b1) <= uint32(iC) {
		qc = iC
		goto eo
	}
	anb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if anb != 92 {
		qc = iC
		goto eo
	}
	Iz = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Iz
	qc = Iz
eo:
	if uint32(b1) <= uint32(qc) {
		uy = qc
		goto by
	}
	nC = qc
mT:
	jk = nC + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = jk
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(nC))))
	switch Av - 34 {
	case 0:
		goto aH
	case 1:
		kc = jk
		goto aj
	case 2:
		goto mU
	default:
	}
	if Av == 92 {
		goto mV
	}
	if Av != 123 {
		kc = jk
		goto aj
	}
	anc = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	if anc != 36 {
		kc = jk
		goto aj
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[1])) = nC
	uy = nC
by:
	IC = uy - b
	*(*int32)(unsafe.Add(a, _consts[5])) = IC
	and = Fn11485(m, l, b, IC, 34)
	a = m.M
	ane = m.ExcPending
	if ane != 0 {
		goto c
	}
	if and == 0 {
		goto mW
	}
	if h != 0 {
		goto mX
	}
	ID = 268
mY:
	o = ID
	p = c
	q = e
	goto d
mZ:
	Hk = 0
	if uint32(jf) <= uint32(jg) {
		f = Hk
		g = c
		goto b
	}
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	un = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = un
	if Hl != 36 {
		goto m0
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(un))))
	if uint32(j9) <= 95 {
		goto m1
	}
	if uint32(j9) <= 122 {
		goto m2
	}
	if j9 == 123 {
		goto m3
	}
	if 0 <= base.I32_extend8_s(j9) {
		goto ak
	}
bz:
	Hm = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Hm
	*(*int32)(unsafe.Add(a, _consts[1])) = Hm
	if uint32(jf) <= uint32(b+6) {
		f = Hk
		g = c
		goto b
	}
	lD = 0
m4:
	h5 = b + lD
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(h5+2))))
	alN = int32(*(*int8)(unsafe.Add(a, uint32(p4)+uint32(_consts[20]))))
	if alN < 0 {
		goto m5
	}
	if uint32(p4) <= 62 {
		goto m6
	}
	if p4 == 63 {
		goto m7
	}
	if uint32((p4-65)&255) < 27 {
		goto m8
	}
ep:
	*(*int32)(unsafe.Add(a, _consts[5])) = lD + 2
	goto U
m9:
	Ac = 0
	if uint32(dT) <= uint32(pH) {
		f = Ac
		g = c
		goto b
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(nv) <= 95 {
		goto na
	}
	if uint32(nv-123) < 5 {
		goto L
	}
	if nv == 96 {
		goto L
	}
eq:
	Ad = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Ad
	*(*int32)(unsafe.Add(a, _consts[1])) = Ad
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(hc) <= 95 {
		goto nb
	}
	if uint32(hc) <= 124 {
		goto nc
	}
	if hc == 125 {
		goto aI
	}
	if 0 <= base.I32_extend8_s(hc) {
		goto L
	}
aI:
	alz = int32(*(*int8)(unsafe.Add(a, uint32(hc)+uint32(_consts[20]))))
	if 0 <= alz {
		um = hc
		Hd = b
		goto er
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = pH
	if uint32(dT) <= uint32(b+3) {
		f = Ac
		g = c
		goto b
	}
	p3 = Ad
nd:
	Hb = p3 + 1
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(Hb))))
	alA = int32(*(*int8)(unsafe.Add(a, uint32(Hc)+uint32(_consts[20]))))
	if 0 <= alA {
		um = Hc
		Hd = p3
		goto er
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = p3 + 2
	if uint32(p3+3) < uint32(dT) {
		p3 = Hb
		goto nd
	}
	f = Ac
	g = c
	goto b
ne:
	eO = 0
	if uint32(dT) <= uint32(pH) {
		f = eO
		g = c
		goto b
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(eP) <= 48 {
		goto nf
	}
	if uint32(eP) <= 93 {
		goto ng
	}
	if uint32(eP) <= 96 {
		goto nh
	}
	if uint32(eP) < 123 {
		goto bA
	}
	if uint32(eP) < 127 {
		goto al
	}
	if 0 <= base.I32_extend8_s(eP) {
		goto bB
	}
bA:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	if uint32(dT) <= uint32(b+2) {
		f = eO
		g = c
		goto b
	}
	ul = 1
ni:
	Ab = b + ul
	alp = int32(*(*uint8)(unsafe.Add(a, uint32(Ab))))
	alq = int32(*(*uint8)(unsafe.Add(a, uint32(alp)+uint32(_consts[21]))))
	if alq&16 != 0 {
		goto nj
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = ul
	ym = l
	yn = h
	yo = c
	yp = e
	goto aU
nk:
	GA = 0
	if uint32(dT) <= uint32(pH) {
		f = GA
		g = c
		goto b
	}
	akV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if akV != 35 {
		goto es
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	akW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if akW != 33 {
		goto es
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = pH
	if uint32(dT) <= uint32(b+3) {
		f = GA
		g = c
		goto b
	}
	ud = 0
nl:
	zX = b + ud
	akX = int32(*(*uint8)(unsafe.Add(a, uint32(zX+2))))
	if akX == 10 {
		goto nm
	}
	GB = 3
	*(*int32)(unsafe.Add(a, _consts[1])) = zX + GB
	GC = ud + 1
	if uint32(b+GC+GB) < uint32(dT) {
		ud = GC
		goto nl
	}
	f = 0
	g = c
	goto b
h3:
	iA = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(iA+32) <= uint32(b+7) {
		goto nn
	}
	akl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	zK = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = zK
	if akl == 60 {
		goto no
	}
	t7 = zK
np:
	*(*int32)(unsafe.Add(a, _consts[5])) = t7 - b
	if uint32(t7) <= uint32(iA) {
		t8 = t7
		goto bC
	}
	akv = Fn11482(m)
	a = m.M
	akw = m.ExcPending
	if akw != 0 {
		goto c
	}
	if akv != 0 {
		goto nq
	}
	Gf = 0
nr:
	if h != 0 {
		goto ns
	}
	Gg = 0
nt:
	o = Gg
	p = c
	q = e
	goto d
h5:
	akb = 25640708
	*(*int32)(unsafe.Add(a, _consts[1])) = ni
	akc = 25640752
	akd = *(*int32)(unsafe.Add(a, _consts[22]))
	F7 = akd - 4
	*(*int32)(unsafe.Add(a, _consts[22])) = F7
	ake = 25640740
	akf = *(*int32)(unsafe.Add(a, _consts[23]))
	F8 = 1
	*(*int32)(unsafe.Add(a, _consts[23])) = akf - F8
	t6 = *(*int32)(unsafe.Add(a, uint32(F7)))
	akg = *(*int32)(unsafe.Add(a, uint32(t6)+4))
	akh = *(*int32)(unsafe.Add(a, uint32(t6)+8))
	F9 = akg + akh
	*(*int32)(unsafe.Add(a, _consts[5])) = F9
	*(*int32)(unsafe.Add(a, _consts[1])) = F9 + ni - F8
	aki = *(*int32)(unsafe.Add(a, uint32(t6)))
	Fn9438(m, aki)
	a = m.M
	akj = m.ExcPending
	if akj != 0 {
		goto c
	}
	Fn9438(m, t6)
	a = m.M
	akk = m.ExcPending
	if akk != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	o = 399
	p = c
	q = e
	goto d
h4:
	if uint32(Fl) <= uint32(ni) {
		goto nu
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ni
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	if uint32(hb) < uint32(ni) {
		goto nv
	}
	ajK = *(*int32)(unsafe.Add(a, _consts[24]))
	ajL = *(*int32)(unsafe.Add(a, _consts[23]))
	zu = *(*int32)(unsafe.Add(a, uint32(ajK+ajL<<2-4)))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	if uint32(hb) <= uint32(b) {
		goto nw
	}
	tV = b
	Fz = 0
	FA = -1
nx:
	pK = tV + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = pK
	ajM = int32(*(*uint8)(unsafe.Add(a, uint32(tV))))
	switch ajM - 10 {
	case 0:
		j5 = pK
		goto bD
	default:
		t0 = pK
		zF = Fz
		zG = FA
	case 3:
		goto ny
	}
nz:
	if uint32(t0) < uint32(hb) {
		tV = t0
		Fz = zF
		FA = zG
		goto nx
	}
	t2 = b
	zH = t0
	nl = 0
	zI = zF
	t3 = zG
et:
	FX = zH - t2
	*(*int32)(unsafe.Add(a, _consts[5])) = FX
	pO = FX - nl
	pP = Fn9485(m, pO&-8+24)
	a = m.M
	aj3 = m.ExcPending
	if aj3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pP)+12)) = pO
	*(*int32)(unsafe.Add(a, uint32(pP)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(pP))) = 94489280513
	FY = pP + 16
	if pO != 0 {
		goto nA
	}
nB:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l))) = pP
	FZ = 0
	*(*uint8)(unsafe.Add(a, uint32(pO+FY))) = uint8(FZ)
	if h == FZ {
		goto aZ
	}
	aj4 = *(*int32)(unsafe.Add(a, _consts[25]))
	if aj4 != 0 {
		goto aZ
	}
	if t3 == -1 {
		goto aZ
	}
	F0 = 1
	aj5 = *(*int32)(unsafe.Add(a, _consts[2]))
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj5-F0))))
	aj6 = Fn11483(m, l, zI, base.B2i32(t3 == F0), base.B2i32(F1 == 10)|base.B2i32(F1 == 13), base.B2i32(nl != 0))
	a = m.M
	aj7 = m.ExcPending
	if aj7 != 0 {
		goto c
	}
	if aj6 != 0 {
		goto aZ
	}
	o = 412
	p = c
	q = e
	goto d
nC:
	X7 = j3
	X8 = ci
	X9 = 0
	goto dZ
nD:
	pJ = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = pJ
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(nj) <= 95 {
		goto nE
	}
	if uint32(nj-123) < 5 {
		ek = b
		es = pJ
		et = c
		eu = e
		goto x
	}
	if nj == 96 {
		ek = b
		es = pJ
		et = c
		eu = e
		goto x
	}
eu:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	if uint32(aV) <= uint32(b+3) {
		f = aZ
		g = c
		goto b
	}
	tU = 2
nF:
	zt = b + tU
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(zt))))
	if uint32(ly) <= 94 {
		goto nG
	}
	if uint32(ly) <= 96 {
		goto nH
	}
	if base.I32_extend8_s(ly) < 123 {
		goto a0
	}
bE:
	*(*int32)(unsafe.Add(a, _consts[5])) = tU
	goto U
nI:
	Fu = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Fu
	ajH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ajH == 91 {
		goto lX
	}
	tN = Fu
	goto ce
nJ:
	ai0 = b
	goto cd
nK:
	Fr = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Fr
	ajF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ajF != 61 {
		ek = b
		es = Fr
		et = c
		eu = e
		goto x
	}
	Fs = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Fs
	ajG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ajG != 61 {
		W2 = Fs
		goto d2
	}
	Ft = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = Ft
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Ft
	o = 373
	p = c
	q = e
	goto d
nL:
	pI = Fi
nM:
	ajD = int32(*(*uint8)(unsafe.Add(a, uint32(pI))))
	ajE = int32(*(*uint8)(unsafe.Add(a, uint32(ajD)+uint32(_consts[15]))))
	if ajE&32 == 0 {
		EO = pI
		goto b8
	}
	Fq = pI + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Fq
	if uint32(pI+2) < uint32(aV) {
		pI = Fq
		goto nM
	}
	f = aZ
	g = c
	goto b
nN:
	switch Fh {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 127:
		goto nO
	case 32, 33:
		goto nK
	case 34:
		goto nJ
	case 35:
		goto nI
	case 36:
		goto nD
	case 37:
		goto il
	case 38:
		goto jf
	case 39:
		goto jk
	case 40:
		goto jl
	case 41, 93:
		goto jp
	case 42:
		goto jq
	case 43:
		goto jt
	case 44, 59, 64, 126:
		goto jw
	case 45:
		goto jx
	case 46:
		goto jI
	case 47:
		goto jL
	case 48:
		goto jW
	case 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto nC
	case 58:
		goto j3
	case 60:
		goto kb
	case 61:
		goto ke
	case 62:
		goto kh
	case 63:
		goto kj
	case 65, 97:
		goto ky
	case 66, 98:
		goto kC
	case 67, 99:
		goto kG
	case 68, 100:
		goto kN
	case 69, 101:
		goto kS
	case 70, 102:
		goto kZ
	case 71, 103:
		goto k2
	default:
		e2 = b
		e3 = fk
		goto z
	case 73, 105:
		goto k7
	case 76, 108:
		goto lY
	case 77, 109:
		goto lZ
	case 78, 110:
		goto la
	case 79, 111:
		goto l0
	case 80, 112:
		goto lj
	case 82, 114:
		goto l1
	case 83, 115:
		goto lr
	case 84, 116:
		goto lv
	case 85, 117:
		goto lz
	case 86, 118:
		goto l5
	case 87, 119:
		goto l6
	case 88, 120:
		goto l7
	case 89, 121:
		goto mf
	case 91:
		goto lD
	case 92:
		goto lE
	case 94:
		goto lJ
	case 95:
		goto mi
	case 96:
		goto lK
	case 123:
		goto lL
	case 124:
		goto lM
	case 125:
		goto lO
	}
h1:
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	if j4 <= 1 {
		goto nP
	}
	jf = b1 + 32
	Fj = 2
	jg = b + Fj
	switch j4 - Fj {
	case 0:
		goto mA
	default:
		goto mM
	case 2:
		goto mZ
	}
nP:
	aV = b1 + 32
	if j4 == 1 {
		goto ms
	}
	aZ = 0
	if uint32(aV) <= uint32(b+16) {
		f = aZ
		g = c
		goto b
	}
	Fh = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ajA = int32(*(*uint8)(unsafe.Add(a, uint32(Fh)+uint32(_consts[15]))))
	if ajA&32 == 0 {
		goto nN
	}
	Fi = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Fi
	if uint32(b+2) < uint32(aV) {
		goto nL
	}
	f = aZ
	g = c
	goto b
h2:
	pH = b + 2
	Fk = *(*int32)(unsafe.Add(a, _consts[4]))
	dT = Fk + 32
	switch j4 - 5 {
	case 0:
		goto m9
	default:
		goto ne
	case 2:
		goto nk
	}
nO:
	Fm = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Fm
	Fn = b + Fm
	*(*int32)(unsafe.Add(a, _consts[1])) = Fn
	if uint32(Fn) <= uint32(b1) {
		goto nQ
	}
	ajB = Fn11482(m)
	a = m.M
	ajC = m.ExcPending
	if ajC != 0 {
		goto c
	}
	if ajB != 0 {
		goto nR
	}
	Fo = 0
nS:
	if h != 0 {
		goto nT
	}
	Fp = 0
nU:
	o = Fp
	p = c
	q = e
	goto d
nQ:
	o = 411
	p = c
	q = e
	goto d
c:
	return 0
nR:
	Fo = 412
	goto nS
nT:
	Fp = Fo
	goto nU
nE:
	if uint32(nj) < 65 {
		ek = b
		es = pJ
		et = c
		eu = e
		goto x
	}
	if uint32(nj) < 91 {
		goto eu
	}
	if nj != 95 {
		ek = b
		es = pJ
		et = c
		eu = e
		goto x
	}
	goto eu
nV:
	f = aZ
	g = c
	goto b
a0:
	Fv = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = zt + Fv
	if uint32(zt+2) < uint32(aV) {
		tU = tU + Fv
		goto nF
	}
	goto nV
nG:
	if uint32(ly) <= 57 {
		goto nW
	}
	if uint32((ly-65)&255) < 26 {
		goto a0
	}
	goto bE
nW:
	if 48 <= uint32(ly) {
		goto a0
	}
	goto bE
nH:
	if ly != 95 {
		goto bE
	}
	goto a0
nu:
	f = 0
	g = c
	goto b
nv:
	ajI = Fn11482(m)
	a = m.M
	ajJ = m.ExcPending
	if ajJ != 0 {
		goto c
	}
	if ajI != 0 {
		goto nX
	}
	Fw = 0
nY:
	if h != 0 {
		goto nZ
	}
	Fx = 0
n0:
	o = Fx
	p = c
	q = e
	goto d
nX:
	Fw = 412
	goto nY
nZ:
	Fx = Fw
	goto n0
nw:
	Fy = 0
	t2 = b
	zH = b
	nl = Fy
	zI = Fy
	t3 = -1
	goto et
n1:
	if pM == 3 {
		goto n2
	}
	t1 = jh
n3:
	ajZ = int32(*(*uint8)(unsafe.Add(a, uint32(t1-j6-2))))
	if ajZ == 13 {
		goto n4
	}
n5:
	FV = 1
n6:
	aj1 = 1
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(aj1)
	*(*int32)(unsafe.Add(a, uint32(zu)+8)) = j6
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	FW = 0 - j6 + t1
	*(*int32)(unsafe.Add(a, _consts[1])) = FW
	aj2 = *(*int32)(unsafe.Add(a, _consts[2]))
	t2 = aj2
	zH = FW
	nl = FV
	zI = j6
	t3 = pM
	goto et
bD:
	if uint32(hb) <= uint32(j5) {
		goto n7
	}
	FC = hb - j5
	FD = 0
	pL = FD
	zv = FD
n8:
	FE = pL + j5
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(FE))))
	if base.B2i32(zw != 32)&base.B2i32(zw != 9) != 0 {
		goto n9
	}
	FF = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = pL + j5 + FF
	if zw == 9 {
		goto oa
	}
	FG = FF
ob:
	FH = FG | zv
	zx = pL + 1
	if FC != zx {
		pL = zx
		zv = FH
		goto n8
	}
	j6 = FC
	pM = FH
	jh = zx + j5
ev:
	if hb == jh {
		goto oc
	}
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	if uint32((FP&223-65)&255) < 26 {
		goto ew
	}
	FQ = base.I32_extend8_s(FP)
	if FQ == 95 {
		goto ew
	}
	if 0 <= FQ {
		goto am
	}
ew:
	tY = *(*int32)(unsafe.Add(a, uint32(zu)+4))
	if hb-jh <= tY {
		goto am
	}
	ajU = *(*int32)(unsafe.Add(a, uint32(zu)))
	zA = 0
	if tY == zA {
		zE = zA
		goto ex
	}
	zB = jh
	zC = ajU
	FR = tY
od:
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(zB))))
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(zC))))
	if FS == FT {
		goto oe
	}
	zE = FS - FT
ex:
	if zE != 0 {
		goto am
	}
	tZ = int32(*(*int8)(unsafe.Add(a, uint32(tY+jh))))
	if uint32((tZ-48)&255) < 10 {
		goto am
	}
	if uint32((tZ&-33-65)&255) < 26 {
		goto am
	}
	if tZ == 95 {
		goto am
	}
	if 0 <= tZ {
		goto n1
	}
am:
	t0 = jh
	zF = j6
	zG = pM
	goto nz
ny:
	ajN = int32(*(*uint8)(unsafe.Add(a, uint32(pK))))
	if ajN != 10 {
		j5 = pK
		goto bD
	}
	FB = tV + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = FB
	j5 = FB
	goto bD
n7:
	j6 = 0
	pM = 0
	jh = j5
	goto ev
n9:
	j6 = pL
	pM = zv
	jh = FE
	goto ev
oa:
	FG = 2
	goto ob
oc:
	FI = hb - b
	*(*int32)(unsafe.Add(a, _consts[5])) = FI
	if uint32(hb) <= uint32(b) {
		goto ey
	}
	tW = *(*int32)(unsafe.Add(a, _consts[0]))
	if FI&1 != 0 {
		goto of
	}
	FK = tW
	FL = b
og:
	if hb-1 == b {
		goto ey
	}
	nk = FL
	tX = FK
oh:
	ajQ = int32(*(*uint8)(unsafe.Add(a, uint32(nk))))
	switch ajQ - 10 {
	case 0:
		goto ez
	default:
		pN = tX
	case 3:
		goto oi
	}
eA:
	ajS = int32(*(*uint8)(unsafe.Add(a, uint32(nk+1))))
	switch ajS - 10 {
	case 0:
		goto eB
	default:
		zz = pN
	case 3:
		goto oj
	}
eC:
	FO = nk + 2
	if FO != hb {
		nk = FO
		tX = zz
		goto oh
	}
ey:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	cS = l
	cN = h
	cO = 268
	cP = c
	cQ = e
	goto p
of:
	ajO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ajO - 10 {
	case 0:
		goto eD
	default:
		zy = tW
	case 3:
		goto ok
	}
eE:
	FK = zy
	FL = b + 1
	goto og
eD:
	FJ = tW + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = FJ
	zy = FJ
	goto eE
ok:
	ajP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ajP == 10 {
		zy = tW
		goto eE
	}
	goto eD
ez:
	FM = tX + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = FM
	pN = FM
	goto eA
oi:
	ajR = int32(*(*uint8)(unsafe.Add(a, uint32(nk+1))))
	if ajR == 10 {
		pN = tX
		goto eA
	}
	goto ez
eB:
	FN = pN + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = FN
	zz = FN
	goto eC
oj:
	ajT = int32(*(*uint8)(unsafe.Add(a, uint32(nk+2))))
	if ajT == 10 {
		zz = pN
		goto eC
	}
	goto eB
oe:
	zD = 1
	FU = FR - zD
	if FU != 0 {
		zB = zB + zD
		zC = zC + zD
		FR = FU
		goto od
	}
	zE = zA
	goto ex
n2:
	ajV = *(*int32)(unsafe.Add(a, _consts[27]))
	ajW = Fn9980(m, ajV, 8894741, 0)
	a = m.M
	ajX = m.ExcPending
	if ajX != 0 {
		goto c
	}
	if h == 0 {
		ajY = *(*int32)(unsafe.Add(a, _consts[1]))
		t1 = ajY
		goto n3
	}
	o = 412
	p = c
	q = e
	goto d
n4:
	aj0 = int32(*(*uint8)(unsafe.Add(a, uint32(t1+(j6^-1)))))
	if aj0 == 10 {
		FV = 2
		goto n6
	}
	goto n5
nA:
	base.MemoryCopy(m, FY, t2, pO)
	goto nB
aZ:
	F2 = 268
	F3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if F3 == nl {
		cS = l
		cN = h
		cO = F2
		cP = c
		cQ = e
		goto p
	}
	F4 = *(*int32)(unsafe.Add(a, _consts[2]))
	aj8 = *(*int32)(unsafe.Add(a, _consts[0]))
	t4 = F4
	t5 = aj8
ol:
	aj9 = int32(*(*uint8)(unsafe.Add(a, uint32(t4))))
	switch aj9 - 10 {
	case 0:
		goto eF
	default:
		zJ = t5
	case 3:
		goto om
	}
eG:
	F6 = t4 + 1
	if uint32(F6) < uint32(F4+(F3-nl)) {
		t4 = F6
		t5 = zJ
		goto ol
	}
	cS = l
	cN = h
	cO = F2
	cP = c
	cQ = e
	goto p
eF:
	F5 = t5 + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = F5
	zJ = F5
	goto eG
om:
	aka = int32(*(*uint8)(unsafe.Add(a, uint32(t4+1))))
	if aka == 10 {
		zJ = t5
		goto eG
	}
	goto eF
nn:
	f = 0
	g = c
	goto b
bC:
	Gh = Fn27941(m, t8, 60, iA-t8)
	a = m.M
	if Gh != 0 {
		goto on
	}
	pR = iA
oo:
	*(*int32)(unsafe.Add(a, _consts[1])) = pR
	if uint32(iA) <= uint32(pR) {
		zU = pR
		goto eH
	}
	akx = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	ji = pR
op:
	aky = int32(*(*uint8)(unsafe.Add(a, uint32(ji))))
	if aky != 63 {
		goto a1
	}
	if akx&1 != 0 {
		goto bF
	}
	akz = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+1)))
	if akz == 61 {
		goto bF
	}
	Gi = 8629387
	Gj = int32(*(*uint8)(unsafe.Add(a, uint32(ji+1))))
	if Gj != 0 {
		goto oq
	}
	Gm = Gi
or:
	t9 = Gm
	ua = 0
bG:
	akC = Fn27806(m, ua)
	a = m.M
	akD = int32(*(*uint8)(unsafe.Add(a, uint32(t9))))
	akE = Fn27806(m, akD)
	a = m.M
	if akC-akE != 0 {
		goto a1
	}
	Gn = ji + 4
	if Gn == iA {
		goto bF
	}
	akF = int32(*(*uint8)(unsafe.Add(a, uint32(Gn))))
	Go = akF - 9
	if 23 < uint32(Go) {
		goto a1
	}
	if int32(1)<<(uint(Go)%32)&8388627 == 0 {
		goto a1
	}
bF:
	Gp = ji - 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Gp
	zU = Gp
eH:
	j7 = zU - b
	*(*int32)(unsafe.Add(a, _consts[5])) = j7
	Gr = *(*int32)(unsafe.Add(a, _consts[12]))
	if Gr != 0 {
		goto os
	}
	if j7 == 1 {
		goto ot
	}
	pV = Fn9485(m, j7&-8+24)
	a = m.M
	akQ = m.ExcPending
	if akQ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pV)+12)) = j7
	*(*int32)(unsafe.Add(a, uint32(pV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(pV))) = 94489280513
	Gu = pV + 16
	if j7 != 0 {
		goto ou
	}
ov:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l))) = pV
	akR = 0
	*(*uint8)(unsafe.Add(a, uint32(j7+Gu))) = uint8(akR)
bH:
	Gv = 267
	Gw = *(*int32)(unsafe.Add(a, _consts[5]))
	if Gw == 0 {
		cS = l
		cN = h
		cO = Gv
		cP = c
		cQ = e
		goto p
	}
	Gx = *(*int32)(unsafe.Add(a, _consts[2]))
	akS = *(*int32)(unsafe.Add(a, _consts[0]))
	ub = Gx
	uc = akS
ow:
	akT = int32(*(*uint8)(unsafe.Add(a, uint32(ub))))
	switch akT - 10 {
	case 0:
		goto eI
	default:
		zW = uc
	case 3:
		goto ox
	}
eJ:
	Gz = ub + 1
	if uint32(Gz) < uint32(Gx+Gw) {
		ub = Gz
		uc = zW
		goto ow
	}
	cS = l
	cN = h
	cO = Gv
	cP = c
	cQ = e
	goto p
no:
	akm = int32(*(*uint8)(unsafe.Add(a, uint32(zK))))
	if akm != 63 {
		t7 = b + 1
		goto np
	}
	pQ = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = pQ
	*(*int32)(unsafe.Add(a, _consts[1])) = pQ
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(zL) <= 79 {
		goto oy
	}
	if zL&223 != 80 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	akn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if akn&223 != 72 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	ako = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ako&223 != 80 {
		goto eK
	}
	zM = b + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = zM
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if uint32(zN) <= 12 {
		goto oz
	}
	switch zN - 13 {
	case 0:
		goto oA
	default:
	case 19:
		zO = 5
		goto bJ
	}
oB:
	*(*int32)(unsafe.Add(a, _consts[5])) = 5
	if zM == iA {
		goto a2
	}
	akp = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if akp != 1 {
		t8 = zM
		goto bC
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = pQ
oC:
	Ge = 394
	if h != 0 {
		y3 = l
		y4 = h
		y5 = j3
		EG = Ge
		y6 = fk
		y7 = c
		y8 = eM
		y9 = eN
		zr = ev
		za = ci
		zb = cj
		EH = e
		zc = fH
		zd = eD
		ze = em
		zf = ck
		zg = ew
		goto bm
	}
	o = Ge
	p = c
	q = e
	goto d
a2:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	goto oC
bI:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	aku = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if aku != 1 {
		t8 = pQ
		goto bC
	}
	goto a2
oy:
	if zL != 61 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	Ga = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = Ga
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Ga
	if h != 0 {
		aia = h
		aib = b
		aic = 291
		aid = c
		aie = e
		goto cq
	}
	o = 395
	p = c
	q = e
	goto d
eK:
	*(*int32)(unsafe.Add(a, _consts[1])) = pQ
	goto bI
eL:
	*(*int32)(unsafe.Add(a, _consts[5])) = zP - b
	akr = int32(*(*uint8)(unsafe.Add(a, uint32(zP-1))))
	switch akr - 10 {
	case 0, 3:
		goto oD
	default:
		goto a2
	}
bJ:
	Gd = b + zO + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Gd
	zP = Gd
	goto eL
oA:
	Gb = 6
	Gc = b + Gb
	*(*int32)(unsafe.Add(a, _consts[1])) = Gc
	akq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if akq != 10 {
		zP = Gc
		goto eL
	}
	zO = Gb
	goto bJ
oz:
	if 2 <= uint32((zN-9)&255) {
		goto oB
	}
	zO = 5
	goto bJ
oD:
	aks = 25635608
	akt = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = akt + 1
	goto a2
nq:
	Gf = 412
	goto nr
ns:
	Gg = Gf
	goto nt
on:
	pR = Gh + 1
	goto oo
oE:
	zU = pS
	goto eH
a1:
	Gq = Fn27941(m, ji, 60, iA-ji)
	a = m.M
	if Gq != 0 {
		goto oF
	}
	pS = iA
oG:
	*(*int32)(unsafe.Add(a, _consts[1])) = pS
	if uint32(pS) < uint32(iA) {
		ji = pS
		goto op
	}
	goto oE
oq:
	ajj = 2
	zQ = ji + ajj
	nm = Gi
	zR = ajj
	nn = Gj
oH:
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	if zS == 0 {
		t9 = nm
		ua = nn
		goto bG
	}
	if zR == 0 {
		t9 = nm
		ua = nn
		goto bG
	}
	if nn != zS {
		goto oI
	}
oJ:
	zT = 1
	Gk = nm + zT
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(zQ))))
	if Gl != 0 {
		zQ = zQ + zT
		nm = Gk
		zR = zR - zT
		nn = Gl
		goto oH
	}
	Gm = Gk
	goto or
oI:
	akA = Fn27806(m, nn)
	a = m.M
	akB = Fn27806(m, zS)
	a = m.M
	if akA != akB {
		t9 = nm
		ua = nn
		goto bG
	}
	goto oJ
oF:
	pS = Gq + 1
	goto oG
os:
	Gs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Gs
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Gs
	zV = m.T0[Gr].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+56, c+40, b, j7)
	a = m.M
	akG = m.ExcPending
	if akG != 0 {
		goto c
	}
	akH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	pT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	pU = Fn9485(m, pT&-8+24)
	a = m.M
	akI = m.ExcPending
	if akI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pU)+12)) = pT
	*(*int32)(unsafe.Add(a, uint32(pU)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(pU))) = 94489280513
	Gt = pU + 16
	if pT != 0 {
		goto oK
	}
oL:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l))) = pU
	akJ = 0
	*(*uint8)(unsafe.Add(a, uint32(pT+Gt))) = uint8(akJ)
	akK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Fn9438(m, akK)
	a = m.M
	akL = m.ExcPending
	if akL != 0 {
		goto c
	}
	akM = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(akM) <= uint32(zV) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = zV
	akN = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = akN + zV
	goto bH
oK:
	base.MemoryCopy(m, Gt, akH, pT)
	goto oL
ot:
	akO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	akP = *(*int32)(unsafe.Add(a, uint32(akO<<2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l))) = akP
	goto bH
ou:
	base.MemoryCopy(m, Gu, b, j7)
	goto ov
eI:
	Gy = uc + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = Gy
	zW = Gy
	goto eJ
ox:
	akU = int32(*(*uint8)(unsafe.Add(a, uint32(ub+1))))
	if akU == 10 {
		zW = uc
		goto eJ
	}
	goto eI
es:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	goto au
nm:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	GD = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = ud + GD
	*(*int32)(unsafe.Add(a, _consts[1])) = zX + GD
	akY = 25635608
	akZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = akZ + 1
	goto au
bB:
	G7 = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = G7
	G8 = b + G7
	*(*int32)(unsafe.Add(a, _consts[1])) = G8
	if uint32(G8) <= uint32(Fk) {
		goto oM
	}
	alx = Fn11482(m)
	a = m.M
	aly = m.ExcPending
	if aly != 0 {
		goto c
	}
	if alx != 0 {
		goto oN
	}
	G9 = 0
oO:
	if h != 0 {
		goto oP
	}
	Ha = 0
oQ:
	o = Ha
	p = c
	q = e
	goto d
aJ:
	G4 = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = G4
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	alr = 25640724
	G5 = *(*int32)(unsafe.Add(a, _consts[16]))
	if G5 <= G4 {
		goto oR
	}
	als = *(*int32)(unsafe.Add(a, _consts[18]))
	alt = *(*int32)(unsafe.Add(a, _consts[19]))
	G6 = als + alt*(G5-1)
oS:
	alu = *(*int32)(unsafe.Add(a, uint32(G6)))
	*(*int32)(unsafe.Add(a, _consts[3])) = alu
	alv = 25640724
	alw = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = alw - 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	cS = l
	cN = h
	cO = 268
	cP = c
	cQ = e
	goto p
aK:
	*(*int32)(unsafe.Add(a, _consts[5])) = p2 - b
	alo = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	o = alo
	p = c
	q = e
	goto d
V:
	uk = j8 - b
	*(*int32)(unsafe.Add(a, _consts[5])) = uk
	if 10 <= uint32(uk) {
		goto oT
	}
oU:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	alh = Fn27940(m, b, c+56, 10)
	a = m.M
	ali = m.ExcPending
	if ali != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = alh
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	alj = *(*int32)(unsafe.Add(a, _consts[11]))
	if alj != 68 {
		goto oV
	}
	alk = *(*int32)(unsafe.Add(a, _consts[5]))
	all = *(*int32)(unsafe.Add(a, _consts[2]))
	Aa = all
	lC = alk
eM:
	p1 = Fn9485(m, lC&-8+24)
	a = m.M
	alm = m.ExcPending
	if alm != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p1)+12)) = lC
	*(*int32)(unsafe.Add(a, uint32(p1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p1))) = 94489280513
	G2 = p1 + 16
	if lC != 0 {
		goto oW
	}
oX:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l))) = p1
	aln = 0
	*(*uint8)(unsafe.Add(a, uint32(lC+G2))) = uint8(aln)
	cS = l
	cN = h
	cO = 271
	cP = c
	cQ = e
	goto p
an:
	lB = nu - b
	*(*int32)(unsafe.Add(a, _consts[5])) = lB
	if lB == 1 {
		goto oY
	}
	p0 = Fn9485(m, lB&-8+24)
	a = m.M
	ale = m.ExcPending
	if ale != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p0)+12)) = lB
	*(*int32)(unsafe.Add(a, uint32(p0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p0))) = 94489280513
	GY = p0 + 16
	if lB != 0 {
		goto oZ
	}
o0:
	alf = 0
	*(*uint8)(unsafe.Add(a, uint32(lB+GY))) = uint8(alf)
	GZ = p0
	G1 = 262
o1:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G1
	*(*int32)(unsafe.Add(a, uint32(l))) = GZ
	cS = l
	cN = h
	cO = 271
	cP = c
	cQ = e
	goto p
a3:
	*(*int32)(unsafe.Add(a, _consts[1])) = nt
	if uj == 0 {
		j8 = nt
		goto V
	}
	nu = nt
	goto an
eN:
	pZ = gp
	GV = em
o2:
	GW = pZ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = GW
	ui = pZ + 2
	if uint32(dT) <= uint32(ui) {
		f = eO
		g = c
		goto b
	}
	alb = int32(*(*uint8)(unsafe.Add(a, uint32(GW))))
	if uint32((alb-50)&255) < 254 {
		goto o3
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = ui
	*(*int32)(unsafe.Add(a, _consts[1])) = ui
	if uint32(dT) <= uint32(pZ+3) {
		f = eO
		g = c
		goto b
	}
	ns = ui
o4:
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(ns))))
	if 253 < uint32((GX-50)&255) {
		goto o5
	}
	if GX&255 == 95 {
		pZ = ns
		GV = 1
		goto o2
	}
	nu = ns
	goto an
eO:
	pY = gp
	GS = em
o6:
	GT = pY + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = GT
	uh = pY + 2
	if uint32(dT) <= uint32(uh) {
		f = eO
		g = c
		goto b
	}
	ak8 = int32(*(*uint8)(unsafe.Add(a, uint32(GT))))
	ak9 = int32(*(*int8)(unsafe.Add(a, uint32(ak8)+uint32(_consts[21]))))
	if 0 <= ak9 {
		goto o7
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = uh
	*(*int32)(unsafe.Add(a, _consts[1])) = uh
	if uint32(dT) <= uint32(pY+3) {
		f = eO
		g = c
		goto b
	}
	nr = uh
o8:
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	ala = int32(*(*int8)(unsafe.Add(a, uint32(GU)+uint32(_consts[21]))))
	if ala < 0 {
		goto o9
	}
	if GU == 95 {
		pY = nr
		GS = 1
		goto o6
	}
	nu = nr
	goto an
pa:
	if h4 != 120 {
		j8 = gp
		goto V
	}
	goto eO
eP:
	ug = GO
	z2 = GQ
	z3 = GP
	GR = em
eQ:
	if z2 == 0 {
		goto pb
	}
	z5 = z3 + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = z5
	*(*int32)(unsafe.Add(a, _consts[1])) = z5
	if uint32(dT) <= uint32(z3+2) {
		f = eO
		g = c
		goto b
	}
	lA = z5
pc:
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	if uint32(z6) < 48 {
		nu = lA
		goto an
	}
	if uint32(z6) < 58 {
		goto pd
	}
	if z6 != 95 {
		nu = lA
		goto an
	}
	ug = lA
	z2 = 0
	GR = 1
	goto eQ
eR:
	GO = GN
	GP = eD
	GQ = 0
	goto eP
pe:
	gp = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = gp
	*(*int32)(unsafe.Add(a, _consts[1])) = gp
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h4) <= 88 {
		goto pf
	}
	if uint32(h4) <= 98 {
		goto pg
	}
	if 111 < uint32(h4) {
		goto pa
	}
	if h4 != 111 {
		j8 = gp
		goto V
	}
ph:
	pX = gp
	GK = em
pi:
	GL = pX + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = GL
	uf = pX + 2
	if uint32(dT) <= uint32(uf) {
		f = eO
		g = c
		goto b
	}
	ak6 = int32(*(*uint8)(unsafe.Add(a, uint32(GL))))
	if ak6&248 != 48 {
		goto pj
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = uf
	*(*int32)(unsafe.Add(a, _consts[1])) = uf
	if uint32(dT) <= uint32(pX+3) {
		f = eO
		g = c
		goto b
	}
	nq = uf
pk:
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(nq))))
	if GM&248 == 48 {
		goto pl
	}
	if GM == 95 {
		pX = nq
		GK = 1
		goto pi
	}
	nu = nq
	goto an
pm:
	np = zY
pn:
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	if 245 < uint32((GJ-58)&255) {
		goto po
	}
	if GJ&255 != 95 {
		j8 = np
		goto V
	}
	GN = np
	goto eR
pp:
	GG = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = GG
	*(*int32)(unsafe.Add(a, _consts[1])) = b + GG
	ak0 = 25640724
	GH = *(*int32)(unsafe.Add(a, _consts[16]))
	if GH <= 0 {
		goto pq
	}
	ak1 = *(*int32)(unsafe.Add(a, _consts[18]))
	ak2 = *(*int32)(unsafe.Add(a, _consts[19]))
	GI = ak1 + ak2*(GH-1)
pr:
	ak3 = *(*int32)(unsafe.Add(a, uint32(GI)))
	*(*int32)(unsafe.Add(a, _consts[3])) = ak3
	ak4 = 25640724
	ak5 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ak5 - 1
	o = 93
	p = c
	q = e
	goto d
ps:
	pW = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = pW
	no = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(no) <= 95 {
		goto pt
	}
	if uint32(no-123) < 5 {
		p2 = pW
		goto aK
	}
	if no == 96 {
		p2 = pW
		goto aK
	}
eS:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	if uint32(dT) <= uint32(b+3) {
		f = eO
		g = c
		goto b
	}
	ue = 2
pu:
	zZ = b + ue
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(zZ))))
	if uint32(lz) <= 94 {
		goto pv
	}
	if uint32(lz) <= 96 {
		goto pw
	}
	if base.I32_extend8_s(lz) < 123 {
		goto a4
	}
bK:
	*(*int32)(unsafe.Add(a, _consts[5])) = ue
	goto U
al:
	GE = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = GE
	p2 = GE
	goto aK
nf:
	if uint32(eP) <= 32 {
		goto px
	}
	if uint32(eP) <= 36 {
		goto py
	}
	switch eP - 39 {
	case 0:
		goto aJ
	default:
		goto al
	case 9:
		goto pe
	}
px:
	if uint32(eP) <= 12 {
		goto pz
	}
	switch eP - 13 {
	case 0, 19:
		goto aJ
	default:
		goto bB
	}
pz:
	if uint32((eP-9)&255) < 2 {
		goto aJ
	}
	goto bB
py:
	if uint32(eP) < 35 {
		goto al
	}
	if eP == 36 {
		goto ps
	}
	goto aJ
pA:
	if 65 <= uint32(eP) {
		goto bA
	}
	goto al
ng:
	if uint32(eP) <= 90 {
		goto pB
	}
	switch eP - 91 {
	case 0:
		goto al
	default:
		goto aJ
	case 2:
		goto pp
	}
pB:
	if 57 < uint32(eP) {
		goto pA
	}
	zY = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = zY
	*(*int32)(unsafe.Add(a, _consts[1])) = zY
	if uint32(dT) <= uint32(b+2) {
		f = eO
		g = c
		goto b
	}
	goto pm
nh:
	if eP == 95 {
		goto bA
	}
	goto al
pt:
	if uint32(no) < 65 {
		p2 = pW
		goto aK
	}
	if uint32(no) < 91 {
		goto eS
	}
	if no != 95 {
		p2 = pW
		goto aK
	}
	goto eS
pC:
	f = eO
	g = c
	goto b
a4:
	GF = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = zZ + GF
	if uint32(zZ+2) < uint32(dT) {
		ue = ue + GF
		goto pu
	}
	goto pC
pv:
	if uint32(lz) <= 57 {
		goto pD
	}
	if uint32((lz-65)&255) < 26 {
		goto a4
	}
	goto bK
pD:
	if 48 <= uint32(lz) {
		goto a4
	}
	goto bK
pw:
	if lz != 95 {
		goto bK
	}
	goto a4
pq:
	GI = 0
	goto pr
po:
	z0 = np + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = z0
	*(*int32)(unsafe.Add(a, _consts[1])) = z0
	if uint32(np+2) < uint32(dT) {
		np = z0
		goto pn
	}
	f = eO
	g = c
	goto b
pE:
	GO = gp
	GP = gp
	GQ = 1
	goto eP
pf:
	if uint32(h4) <= 66 {
		goto pF
	}
	switch h4 - 79 {
	case 0:
		goto ph
	default:
		j8 = gp
		goto V
	case 9:
		goto eO
	}
pF:
	if uint32(h4) < 48 {
		j8 = gp
		goto V
	}
	if uint32(h4) < 58 {
		goto pE
	}
	if h4 != 66 {
		j8 = gp
		goto V
	}
	goto eN
pg:
	switch h4 - 95 {
	case 0:
		GN = gp
		goto eR
	default:
		j8 = gp
		goto V
	case 3:
		goto eN
	}
pj:
	nt = pX
	uj = GK
	goto a3
pl:
	z1 = nq + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = z1
	*(*int32)(unsafe.Add(a, _consts[1])) = z1
	if uint32(nq+2) < uint32(dT) {
		nq = z1
		goto pk
	}
	f = eO
	g = c
	goto b
pb:
	z4 = ug + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = z4
	if uint32(dT) <= uint32(ug+2) {
		f = eO
		g = c
		goto b
	}
	ak7 = int32(*(*uint8)(unsafe.Add(a, uint32(z4))))
	if 9 < uint32((ak7-48)&255) {
		nt = ug
		uj = GR
		goto a3
	}
	z2 = 1
	z3 = z4
	goto eQ
pd:
	z7 = lA + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = z7
	*(*int32)(unsafe.Add(a, _consts[1])) = z7
	if uint32(dT) <= uint32(lA+2) {
		f = eO
		g = c
		goto b
	}
	lA = z7
	goto pc
o7:
	nt = pY
	uj = GS
	goto a3
o9:
	z8 = nr + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = z8
	*(*int32)(unsafe.Add(a, _consts[1])) = z8
	if uint32(nr+2) < uint32(dT) {
		nr = z8
		goto o8
	}
	f = eO
	g = c
	goto b
o3:
	nt = pZ
	uj = GV
	goto a3
o5:
	z9 = ns + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = z9
	*(*int32)(unsafe.Add(a, _consts[1])) = z9
	if uint32(ns+2) < uint32(dT) {
		ns = z9
		goto o4
	}
	f = eO
	g = c
	goto b
oY:
	alc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ald = *(*int32)(unsafe.Add(a, uint32(alc<<2)+uint32(_consts[29])))
	GZ = ald
	G1 = 6
	goto o1
oZ:
	base.MemoryCopy(m, GY, b, lB)
	goto o0
oT:
	if uk != 10 {
		Aa = b
		lC = uk
		goto eM
	}
	alg = Fn27948(m, b, 23221504)
	a = m.M
	if 0 <= alg {
		Aa = b
		lC = 10
		goto eM
	}
	goto oU
oV:
	cS = l
	cN = h
	cO = 271
	cP = c
	cQ = e
	goto p
oW:
	base.MemoryCopy(m, G2, Aa, lC)
	goto oX
nj:
	G3 = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ab + G3
	if uint32(Ab+2) < uint32(dT) {
		ul = ul + G3
		goto ni
	}
	f = eO
	g = c
	goto b
oR:
	G6 = 0
	goto oS
oM:
	o = 411
	p = c
	q = e
	goto d
oN:
	G9 = 412
	goto oO
oP:
	Ha = G9
	goto oQ
L:
	Hh = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = Hh
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	alF = 25640724
	Hi = *(*int32)(unsafe.Add(a, _consts[16]))
	if Hi <= Hh {
		goto pG
	}
	alG = *(*int32)(unsafe.Add(a, _consts[18]))
	alH = *(*int32)(unsafe.Add(a, _consts[19]))
	Hj = alG + alH*(Hi-1)
pH:
	alI = *(*int32)(unsafe.Add(a, uint32(Hj)))
	*(*int32)(unsafe.Add(a, _consts[3])) = alI
	alJ = 25640724
	alK = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = alK - 1
	alL = Fn11746(m, 25640724, 25640720)
	a = m.M
	alM = m.ExcPending
	if alM != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	goto au
na:
	if uint32(nv) < 65 {
		goto L
	}
	if uint32(nv) < 91 {
		goto eq
	}
	if nv != 95 {
		goto L
	}
	goto eq
nb:
	if uint32(hc) <= 64 {
		goto pI
	}
	if uint32(hc) < 92 {
		goto aI
	}
	if hc != 95 {
		goto L
	}
	goto aI
pI:
	if 10 <= uint32((hc-48)&255) {
		goto L
	}
	goto aI
nc:
	if hc == 96 {
		goto L
	}
	if 123 <= uint32(hc) {
		goto L
	}
	goto aI
er:
	if uint32(um) < 65 {
		goto L
	}
	if base.B2i32(um != 125)&base.B2i32(92 <= uint32(um)) != 0 {
		goto L
	}
	He = Hd - b + 1
	*(*int32)(unsafe.Add(a, _consts[5])) = He
	*(*int32)(unsafe.Add(a, _consts[1])) = b + He
	Hf = 25640724
	alB = Fn11747(m, Hf)
	a = m.M
	alC = *(*int32)(unsafe.Add(a, uint32(alB)))
	*(*int32)(unsafe.Add(a, _consts[3])) = alC
	Fn11748(m, Hf)
	a = m.M
	alD = Fn11746(m, 25640724, 25640720)
	a = m.M
	alE = m.ExcPending
	if alE != 0 {
		goto c
	}
	Hg = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = Hg
	eL = l
	gx = h
	gl = Hg
	gy = 270
	eC = c
	gz = e
	goto H
pG:
	Hj = 0
	goto pH
ak:
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	if uint32(b1) < uint32(un) {
		goto pJ
	}
	amd = *(*int32)(unsafe.Add(a, _consts[24]))
	ame = *(*int32)(unsafe.Add(a, _consts[23]))
	uo = *(*int32)(unsafe.Add(a, uint32(amd+ame<<2-4)))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	if uint32(b1) <= uint32(b) {
		goto pK
	}
	lE = b
pL:
	gq = lE + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gq
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	switch Af - 10 {
	case 0:
		ka = gq
		goto bL
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		iB = gq
		goto W
	case 3:
		goto pM
	case 26:
		goto pN
	default:
	}
	if Af == 92 {
		goto pO
	}
	if Af != 123 {
		iB = gq
		goto W
	}
	amf = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if amf != 36 {
		iB = gq
		goto W
	}
a5:
	*(*int32)(unsafe.Add(a, _consts[1])) = lE
	p8 = b
	uu = lE
	lF = 0
bM:
	H3 = uu - p8
	*(*int32)(unsafe.Add(a, _consts[5])) = H3
	p9 = H3 - lF
	lG = Fn9485(m, p9&-8+24)
	a = m.M
	amx = m.ExcPending
	if amx != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(lG)+12)) = p9
	*(*int32)(unsafe.Add(a, uint32(lG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(lG))) = 94489280513
	Ar = lG + 16
	if p9 != 0 {
		goto pP
	}
pQ:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l))) = lG
	H4 = 0
	*(*uint8)(unsafe.Add(a, uint32(p9+Ar))) = uint8(H4)
	As = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == H4 {
		goto bN
	}
	amy = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if amy&1 != 0 {
		goto bN
	}
	amz = *(*int32)(unsafe.Add(a, _consts[25]))
	if amz != 0 {
		goto bN
	}
	H5 = 412
	amA = *(*int32)(unsafe.Add(a, uint32(uo)+8))
	amB = int32(*(*uint8)(unsafe.Add(a, uint32(uo)+12)))
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(As-1))))
	amC = Fn11483(m, l, amA, amB, base.B2i32(H6 == 10)|base.B2i32(H6 == 13), base.B2i32(lF != 0))
	a = m.M
	amD = m.ExcPending
	if amD != 0 {
		goto c
	}
	if amC == 0 {
		o = H5
		p = c
		q = e
		goto d
	}
	amE = *(*int32)(unsafe.Add(a, uint32(lG)+12))
	amF = Fn11485(m, l, Ar, amE, 0)
	a = m.M
	amG = m.ExcPending
	if amG != 0 {
		goto c
	}
	Fn9438(m, lG)
	a = m.M
	amH = m.ExcPending
	if amH != 0 {
		goto c
	}
	if amF != 0 {
		o = H5
		p = c
		q = e
		goto d
	}
	EK = l
	ai8 = h
	ai9 = 268
	aja = c
	EL = e
	goto cc
M:
	*(*int32)(unsafe.Add(a, _consts[1])) = h5 + 2
	goto ep
pR:
	Hx = h5 + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Hx
	al8 = int32(*(*uint8)(unsafe.Add(a, uint32(Hx))))
	if al8 != 62 {
		goto M
	}
	Hy = h5 + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Hy
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(Hy))))
	if uint32(nx) <= 95 {
		goto pS
	}
	if uint32(nx-123) < 5 {
		goto M
	}
	if nx == 96 {
		goto M
	}
eT:
	Hz = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = lD + Hz
	*(*int32)(unsafe.Add(a, _consts[1])) = h5 + Hz
	al9 = Fn11746(m, 25640724, 25640720)
	a = m.M
	ama = m.ExcPending
	if ama != 0 {
		goto c
	}
	HA = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = HA
	eL = l
	gx = h
	gl = HA
	gy = 266
	eC = c
	gz = e
	goto H
bO:
	Hv = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = lD + Hv
	*(*int32)(unsafe.Add(a, _consts[1])) = h5 + Hv
	al6 = Fn11746(m, 25640724, 25640720)
	a = m.M
	al7 = m.ExcPending
	if al7 != 0 {
		goto c
	}
	Hw = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = Hw
	eL = l
	gx = h
	gl = Hw
	gy = 266
	eC = c
	gz = e
	goto H
pT:
	if uint32(nw-123) < 5 {
		goto M
	}
	if nw == 96 {
		goto M
	}
	goto bO
m8:
	Hu = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = lD + Hu
	*(*int32)(unsafe.Add(a, _consts[1])) = h5 + Hu
	al4 = Fn11746(m, 25640724, 25640720)
	a = m.M
	al5 = m.ExcPending
	if al5 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 6
	goto U
m7:
	Ht = h5 + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ht
	al3 = int32(*(*uint8)(unsafe.Add(a, uint32(Ht))))
	if al3 == 45 {
		goto pR
	}
	goto M
pU:
	alV = int32(*(*uint8)(unsafe.Add(a, uint32(un))))
	if alV != 36 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = jg
	alW = Fn11746(m, 25640724, 25640720)
	a = m.M
	alX = m.ExcPending
	if alX != 0 {
		goto c
	}
	Ae = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = Ae
	Hs = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Hs
	alY = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = alY + Hs
	*(*uint16)(unsafe.Add(a, uint32(c)+57)) = uint16(Ae)
	alZ = 123
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(alZ)
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(Ae)
	al0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = al0
	al1 = Fn11746(m, 25640760, c+56)
	a = m.M
	al2 = m.ExcPending
	if al2 != 0 {
		goto c
	}
	o = 401
	p = c
	q = e
	goto d
m0:
	if Hl == 123 {
		goto pU
	}
	goto ak
m3:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = jg
	alP = Fn11746(m, 25640724, 25640720)
	a = m.M
	alQ = m.ExcPending
	if alQ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 5
	Hr = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+57)) = uint16(Hr)
	alR = 123
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(alR)
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(Hr)
	alS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = alS
	alT = Fn11746(m, 25640760, c+56)
	a = m.M
	alU = m.ExcPending
	if alU != 0 {
		goto c
	}
	o = 400
	p = c
	q = e
	goto d
m1:
	if uint32(j9) < 65 {
		goto ak
	}
	if uint32(j9) < 91 {
		goto bz
	}
	if j9 != 95 {
		goto ak
	}
	goto bz
m2:
	if j9 == 96 {
		goto ak
	}
	goto bz
m5:
	Hn = h5 + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Hn
	*(*int32)(unsafe.Add(a, _consts[1])) = Hn
	Ho = lD + 1
	if uint32(b+Ho+6) < uint32(jf) {
		lD = Ho
		goto m4
	}
	f = 0
	g = c
	goto b
m6:
	if p4 != 45 {
		goto ep
	}
	Hp = h5 + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Hp
	alO = int32(*(*uint8)(unsafe.Add(a, uint32(Hp))))
	if alO != 62 {
		goto M
	}
	Hq = h5 + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Hq
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(Hq))))
	if 95 < uint32(nw) {
		goto pT
	}
	if uint32(nw) < 65 {
		goto M
	}
	if uint32(nw) < 91 {
		goto bO
	}
	if nw != 95 {
		goto M
	}
	goto bO
pS:
	if uint32(nx) < 65 {
		goto M
	}
	if uint32(nx) < 91 {
		goto eT
	}
	if nx != 95 {
		goto M
	}
	goto eT
pJ:
	amb = Fn11482(m)
	a = m.M
	amc = m.ExcPending
	if amc != 0 {
		goto c
	}
	if amb != 0 {
		goto pV
	}
	HB = 0
pW:
	if h != 0 {
		goto pX
	}
	HC = 0
pY:
	o = HC
	p = c
	q = e
	goto d
pV:
	HB = 412
	goto pW
pX:
	HC = HB
	goto pY
pK:
	p8 = b
	uu = b
	lF = 0
	goto bM
pZ:
	p8 = b
	uu = iB
	lF = 0
	goto bM
W:
	if uint32(iB) < uint32(b1) {
		lE = iB
		goto pL
	}
	goto pZ
pO:
	if uint32(b1) <= uint32(gq) {
		iB = gq
		goto W
	}
	amw = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	switch amw - 10 {
	case 0, 3:
		iB = gq
		goto W
	default:
	}
	H2 = lE + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = H2
	iB = H2
	goto W
pN:
	H1 = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	Aq = base.I32_extend8_s(H1)
	if Aq < 0 {
		goto a5
	}
	if uint32((H1&-33-65)&255) < 26 {
		goto a5
	}
	if Aq == 95 {
		goto a5
	}
	if Aq&255 == 123 {
		goto a5
	}
	iB = gq
	goto W
bL:
	if uint32(b1) <= uint32(ka) {
		goto p0
	}
	HE = b1 - ka
	HF = 0
	p5 = HF
	Ag = HF
p1:
	HG = p5 + ka
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(HG))))
	if base.B2i32(Ah != 32)&base.B2i32(Ah != 9) != 0 {
		goto p2
	}
	HH = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = p5 + ka + HH
	if Ah == 9 {
		goto p3
	}
	HI = HH
p4:
	HJ = HI | Ag
	Ai = p5 + 1
	if HE != Ai {
		p5 = Ai
		Ag = HJ
		goto p1
	}
	ny = HE
	jj = Ai + ka
	up = HJ
eU:
	if jj == b1 {
		goto p5
	}
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	if uint32((HR&223-65)&255) < 26 {
		goto eV
	}
	HS = base.I32_extend8_s(HR)
	if HS == 95 {
		goto eV
	}
	if 0 <= HS {
		goto ao
	}
eV:
	us = *(*int32)(unsafe.Add(a, uint32(uo)+4))
	if b1-jj <= us {
		goto ao
	}
	amn = *(*int32)(unsafe.Add(a, uint32(uo)))
	Al = 0
	if us == Al {
		Ap = Al
		goto eW
	}
	Am = jj
	An = amn
	HT = us
p6:
	HU = int32(*(*uint8)(unsafe.Add(a, uint32(Am))))
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(An))))
	if HU == HV {
		goto p7
	}
	Ap = HU - HV
eW:
	if Ap != 0 {
		goto ao
	}
	ut = int32(*(*int8)(unsafe.Add(a, uint32(us+jj))))
	if uint32((ut-48)&255) < 10 {
		goto ao
	}
	if uint32((ut&-33-65)&255) < 26 {
		goto ao
	}
	if ut == 95 {
		goto ao
	}
	if 0 <= ut {
		goto p8
	}
ao:
	iB = jj
	goto W
pM:
	amg = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if amg != 10 {
		ka = gq
		goto bL
	}
	HD = lE + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = HD
	ka = HD
	goto bL
p0:
	ny = 0
	jj = ka
	up = 0
	goto eU
p2:
	ny = p5
	jj = HG
	up = Ag
	goto eU
p3:
	HI = 2
	goto p4
p5:
	HK = b1 - b
	*(*int32)(unsafe.Add(a, _consts[5])) = HK
	if uint32(b1) <= uint32(b) {
		goto eX
	}
	uq = *(*int32)(unsafe.Add(a, _consts[0]))
	if HK&1 != 0 {
		goto p9
	}
	HM = uq
	HN = b
qa:
	if b1-1 == b {
		goto eX
	}
	nz = HN
	ur = HM
qb:
	amj = int32(*(*uint8)(unsafe.Add(a, uint32(nz))))
	switch amj - 10 {
	case 0:
		goto eY
	default:
		p6 = ur
	case 3:
		goto qc
	}
eZ:
	aml = int32(*(*uint8)(unsafe.Add(a, uint32(nz+1))))
	switch aml - 10 {
	case 0:
		goto e0
	default:
		Ak = p6
	case 3:
		goto qd
	}
e1:
	HQ = nz + 2
	if HQ != b1 {
		nz = HQ
		ur = Ak
		goto qb
	}
eX:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	cS = l
	cN = h
	cO = 268
	cP = c
	cQ = e
	goto p
p9:
	amh = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch amh - 10 {
	case 0:
		goto e2
	default:
		Aj = uq
	case 3:
		goto qe
	}
e3:
	HM = Aj
	HN = b + 1
	goto qa
e2:
	HL = uq + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = HL
	Aj = HL
	goto e3
qe:
	ami = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ami == 10 {
		Aj = uq
		goto e3
	}
	goto e2
eY:
	HO = ur + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = HO
	p6 = HO
	goto eZ
qc:
	amk = int32(*(*uint8)(unsafe.Add(a, uint32(nz+1))))
	if amk == 10 {
		p6 = ur
		goto eZ
	}
	goto eY
e0:
	HP = p6 + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = HP
	Ak = HP
	goto e1
qd:
	amm = int32(*(*uint8)(unsafe.Add(a, uint32(nz+2))))
	if amm == 10 {
		Ak = p6
		goto e1
	}
	goto e0
p8:
	if up == 3 {
		goto qf
	}
	p7 = jj
qg:
	ams = int32(*(*uint8)(unsafe.Add(a, uint32(p7-ny-2))))
	if ams == 13 {
		goto qh
	}
qi:
	HX = 1
qj:
	HY = 1
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(HY)
	amu = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if amu == HY {
		goto qk
	}
	HZ = p7 - ny
	*(*int32)(unsafe.Add(a, _consts[1])) = HZ
	H0 = HZ
ql:
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	amv = *(*int32)(unsafe.Add(a, _consts[2]))
	p8 = amv
	uu = H0
	lF = HX
	goto bM
p7:
	Ao = 1
	HW = HT - Ao
	if HW != 0 {
		Am = Am + Ao
		An = An + Ao
		HT = HW
		goto p6
	}
	Ap = Al
	goto eW
qf:
	amo = *(*int32)(unsafe.Add(a, _consts[27]))
	amp = Fn9980(m, amo, 8894741, 0)
	a = m.M
	amq = m.ExcPending
	if amq != 0 {
		goto c
	}
	if h == 0 {
		amr = *(*int32)(unsafe.Add(a, _consts[1]))
		p7 = amr
		goto qg
	}
	o = 412
	p = c
	q = e
	goto d
qh:
	amt = int32(*(*uint8)(unsafe.Add(a, uint32(p7+(ny^-1)))))
	if amt == 10 {
		HX = 2
		goto qj
	}
	goto qi
qk:
	*(*int32)(unsafe.Add(a, _consts[31])) = ny
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(base.B2i32(up == 1))
	H0 = p7
	goto ql
pP:
	base.MemoryCopy(m, Ar, p8, p9)
	goto pQ
bN:
	H7 = 268
	H8 = *(*int32)(unsafe.Add(a, _consts[5]))
	if H8 == lF {
		cS = l
		cN = h
		cO = H7
		cP = c
		cQ = e
		goto p
	}
	amI = *(*int32)(unsafe.Add(a, _consts[0]))
	uv = As
	uw = amI
qm:
	amJ = int32(*(*uint8)(unsafe.Add(a, uint32(uv))))
	switch amJ - 10 {
	case 0:
		goto e4
	default:
		At = uw
	case 3:
		goto qn
	}
e5:
	Ia = uv + 1
	if uint32(Ia) < uint32(As+(H8-lF)) {
		uv = Ia
		uw = At
		goto qm
	}
	cS = l
	cN = h
	cO = H7
	cP = c
	cQ = e
	goto p
e4:
	H9 = uw + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = H9
	At = H9
	goto e5
qn:
	amK = int32(*(*uint8)(unsafe.Add(a, uint32(uv+1))))
	if amK == 10 {
		At = uw
		goto e5
	}
	goto e4
bP:
	*(*int32)(unsafe.Add(a, _consts[5])) = lH + 2
	goto U
N:
	*(*int32)(unsafe.Add(a, _consts[1])) = h6 + 2
	goto bP
qo:
	Ir = h6 + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Ir
	am6 = int32(*(*uint8)(unsafe.Add(a, uint32(Ir))))
	if am6 != 62 {
		goto N
	}
	Is = h6 + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Is
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(Is))))
	if uint32(nB) <= 95 {
		goto qp
	}
	if uint32(nB-123) < 5 {
		goto N
	}
	if nB == 96 {
		goto N
	}
e6:
	It = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = lH + It
	*(*int32)(unsafe.Add(a, _consts[1])) = h6 + It
	am7 = Fn11746(m, 25640724, 25640720)
	a = m.M
	am8 = m.ExcPending
	if am8 != 0 {
		goto c
	}
	Iu = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = Iu
	eL = l
	gx = h
	gl = Iu
	gy = 266
	eC = c
	gz = e
	goto H
bQ:
	Ip = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = lH + Ip
	*(*int32)(unsafe.Add(a, _consts[1])) = h6 + Ip
	am4 = Fn11746(m, 25640724, 25640720)
	a = m.M
	am5 = m.ExcPending
	if am5 != 0 {
		goto c
	}
	Iq = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = Iq
	eL = l
	gx = h
	gl = Iq
	gy = 266
	eC = c
	gz = e
	goto H
qq:
	if uint32(nA-123) < 5 {
		goto N
	}
	if nA == 96 {
		goto N
	}
	goto bQ
qr:
	Io = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = lH + Io
	*(*int32)(unsafe.Add(a, _consts[1])) = h6 + Io
	am2 = Fn11746(m, 25640724, 25640720)
	a = m.M
	am3 = m.ExcPending
	if am3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 6
	goto U
qs:
	In = h6 + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = In
	am1 = int32(*(*uint8)(unsafe.Add(a, uint32(In))))
	if am1 == 45 {
		goto qo
	}
	goto N
mP:
	Il = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Il
	amT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if amT != 36 {
		iC = Il
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = jg
	amU = Fn11746(m, 25640724, 25640720)
	a = m.M
	amV = m.ExcPending
	if amV != 0 {
		goto c
	}
	Au = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = Au
	Im = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Im
	amW = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = amW + Im
	*(*uint16)(unsafe.Add(a, uint32(c)+57)) = uint16(Au)
	amX = 123
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(amX)
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(Au)
	amY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = amY
	amZ = Fn11746(m, 25640760, c+56)
	a = m.M
	am0 = m.ExcPending
	if am0 != 0 {
		goto c
	}
	o = 401
	p = c
	q = e
	goto d
mO:
	qa = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qa
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(kb) <= 95 {
		goto qt
	}
	if uint32(kb) <= 122 {
		goto qu
	}
	if kb == 123 {
		goto qv
	}
	if 0 <= base.I32_extend8_s(kb) {
		iC = qa
		goto aG
	}
bR:
	If = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = If
	*(*int32)(unsafe.Add(a, _consts[1])) = If
	if uint32(jf) <= uint32(b+6) {
		f = Ib
		g = c
		goto b
	}
	lH = 0
qw:
	h6 = b + lH
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(h6+2))))
	amL = int32(*(*int8)(unsafe.Add(a, uint32(qb)+uint32(_consts[20]))))
	if amL < 0 {
		goto qx
	}
	if uint32(qb) <= 62 {
		goto qy
	}
	if qb == 63 {
		goto qs
	}
	if uint32((qb-65)&255) < 27 {
		goto qr
	}
	goto bP
mN:
	Ic = 34
	if ux != Ic {
		goto mQ
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	Id = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Id
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Id
	o = Ic
	p = c
	q = e
	goto d
qv:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = jg
	amN = Fn11746(m, 25640724, 25640720)
	a = m.M
	amO = m.ExcPending
	if amO != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 5
	Ik = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+57)) = uint16(Ik)
	amP = 123
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(amP)
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(Ik)
	amQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = amQ
	amR = Fn11746(m, 25640760, c+56)
	a = m.M
	amS = m.ExcPending
	if amS != 0 {
		goto c
	}
	o = 400
	p = c
	q = e
	goto d
qt:
	if uint32(kb) < 65 {
		iC = qa
		goto aG
	}
	if uint32(kb) < 91 {
		goto bR
	}
	if kb != 95 {
		iC = qa
		goto aG
	}
	goto bR
qu:
	if kb == 96 {
		iC = qa
		goto aG
	}
	goto bR
qx:
	Ig = h6 + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Ig
	*(*int32)(unsafe.Add(a, _consts[1])) = Ig
	Ih = lH + 1
	if uint32(b+Ih+6) < uint32(jf) {
		lH = Ih
		goto qw
	}
	f = 0
	g = c
	goto b
qy:
	if qb != 45 {
		goto bP
	}
	Ii = h6 + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ii
	amM = int32(*(*uint8)(unsafe.Add(a, uint32(Ii))))
	if amM != 62 {
		goto N
	}
	Ij = h6 + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Ij
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(Ij))))
	if 95 < uint32(nA) {
		goto qq
	}
	if uint32(nA) < 65 {
		goto N
	}
	if uint32(nA) < 91 {
		goto bQ
	}
	if nA != 95 {
		goto N
	}
	goto bQ
qp:
	if uint32(nB) < 65 {
		goto N
	}
	if uint32(nB) < 91 {
		goto e6
	}
	if nB != 95 {
		goto N
	}
	goto e6
mR:
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	Iw = b + Iv
	*(*int32)(unsafe.Add(a, _consts[1])) = Iw
	uy = Iw
	goto by
mS:
	am9 = Fn11482(m)
	a = m.M
	ana = m.ExcPending
	if ana != 0 {
		goto c
	}
	if am9 != 0 {
		goto qz
	}
	Ix = 0
qA:
	if h != 0 {
		goto qB
	}
	Iy = 0
qC:
	o = Iy
	p = c
	q = e
	goto d
qz:
	Ix = 412
	goto qA
qB:
	Iy = Ix
	goto qC
aj:
	if uint32(kc) < uint32(b1) {
		nC = kc
		goto mT
	}
	uy = kc
	goto by
mV:
	if uint32(b1) <= uint32(jk) {
		kc = jk
		goto aj
	}
	IB = nC + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = IB
	kc = IB
	goto aj
mU:
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	Aw = base.I32_extend8_s(IA)
	if Aw < 0 {
		goto aH
	}
	if uint32((IA&-33-65)&255) < 26 {
		goto aH
	}
	if Aw == 95 {
		goto aH
	}
	if Aw&255 == 123 {
		goto aH
	}
	kc = jk
	goto aj
mW:
	cS = l
	cN = h
	cO = 268
	cP = c
	cQ = e
	goto p
mX:
	ID = 412
	goto mY
bS:
	*(*int32)(unsafe.Add(a, _consts[5])) = lI + 2
	goto U
O:
	*(*int32)(unsafe.Add(a, _consts[1])) = h7 + 2
	goto bS
qD:
	IU = h7 + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = IU
	anB = int32(*(*uint8)(unsafe.Add(a, uint32(IU))))
	if anB != 62 {
		goto O
	}
	IV = h7 + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = IV
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(IV))))
	if uint32(nE) <= 95 {
		goto qE
	}
	if uint32(nE-123) < 5 {
		goto O
	}
	if nE == 96 {
		goto O
	}
e7:
	IW = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = lI + IW
	*(*int32)(unsafe.Add(a, _consts[1])) = h7 + IW
	anC = Fn11746(m, 25640724, 25640720)
	a = m.M
	anD = m.ExcPending
	if anD != 0 {
		goto c
	}
	IX = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = IX
	eL = l
	gx = h
	gl = IX
	gy = 266
	eC = c
	gz = e
	goto H
bT:
	IS = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = lI + IS
	*(*int32)(unsafe.Add(a, _consts[1])) = h7 + IS
	anz = Fn11746(m, 25640724, 25640720)
	a = m.M
	anA = m.ExcPending
	if anA != 0 {
		goto c
	}
	IT = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = IT
	eL = l
	gx = h
	gl = IT
	gy = 266
	eC = c
	gz = e
	goto H
qF:
	if uint32(nD-123) < 5 {
		goto O
	}
	if nD == 96 {
		goto O
	}
	goto bT
qG:
	IR = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = lI + IR
	*(*int32)(unsafe.Add(a, _consts[1])) = h7 + IR
	anw = Fn11746(m, 25640724, 25640720)
	a = m.M
	anx = m.ExcPending
	if anx != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 6
	goto U
qH:
	IQ = h7 + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = IQ
	anv = int32(*(*uint8)(unsafe.Add(a, uint32(IQ))))
	if anv == 45 {
		goto qD
	}
	goto O
mD:
	IO = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = IO
	ann = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ann != 36 {
		iD = IO
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = jg
	ano = Fn11746(m, 25640724, 25640720)
	a = m.M
	anp = m.ExcPending
	if anp != 0 {
		goto c
	}
	Ax = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = Ax
	IP = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = IP
	anq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = anq + IP
	*(*uint16)(unsafe.Add(a, uint32(c)+57)) = uint16(Ax)
	anr = 123
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(anr)
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(Ax)
	ans = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ans
	ant = Fn11746(m, 25640760, c+56)
	a = m.M
	anu = m.ExcPending
	if anu != 0 {
		goto c
	}
	o = 401
	p = c
	q = e
	goto d
qI:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = jg
	anh = Fn11746(m, 25640724, 25640720)
	a = m.M
	ani = m.ExcPending
	if ani != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 5
	IN = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+57)) = uint16(IN)
	anj = 123
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(anj)
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(IN)
	ank = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ank
	anl = Fn11746(m, 25640760, c+56)
	a = m.M
	anm = m.ExcPending
	if anm != 0 {
		goto c
	}
	o = 400
	p = c
	q = e
	goto d
qJ:
	lI = 0
qK:
	h7 = b + lI
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(h7+2))))
	anf = int32(*(*int8)(unsafe.Add(a, uint32(qe)+uint32(_consts[20]))))
	if anf < 0 {
		goto qL
	}
	if uint32(qe) <= 62 {
		goto qM
	}
	if qe == 63 {
		goto qH
	}
	if uint32((qe-65)&255) < 27 {
		goto qG
	}
	goto bS
mC:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	II = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = II
	*(*int32)(unsafe.Add(a, _consts[1])) = b + II
	o = IF
	p = c
	q = e
	goto d
a6:
	IH = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = IH
	*(*int32)(unsafe.Add(a, _consts[1])) = IH
	if uint32(jf) <= uint32(b+6) {
		f = IE
		g = c
		goto b
	}
	goto qJ
qN:
	if uint32(kd) <= 122 {
		goto qO
	}
	if kd == 123 {
		goto qI
	}
	if 0 <= base.I32_extend8_s(kd) {
		iD = qd
		goto aE
	}
	goto a6
mB:
	if uz != 36 {
		goto mE
	}
	qd = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qd
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 95 < uint32(kd) {
		goto qN
	}
	if uint32(kd) < 65 {
		iD = qd
		goto aE
	}
	if uint32(kd) < 91 {
		goto a6
	}
	if kd != 95 {
		iD = qd
		goto aE
	}
	goto a6
qO:
	if kd == 96 {
		iD = qd
		goto aE
	}
	goto a6
qL:
	IJ = h7 + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = IJ
	*(*int32)(unsafe.Add(a, _consts[1])) = IJ
	IK = lI + 1
	if uint32(b+IK+6) < uint32(jf) {
		lI = IK
		goto qK
	}
	f = 0
	g = c
	goto b
qM:
	if qe != 45 {
		goto bS
	}
	IL = h7 + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = IL
	ang = int32(*(*uint8)(unsafe.Add(a, uint32(IL))))
	if ang != 62 {
		goto O
	}
	IM = h7 + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = IM
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(IM))))
	if 95 < uint32(nD) {
		goto qF
	}
	if uint32(nD) < 65 {
		goto O
	}
	if uint32(nD) < 91 {
		goto bT
	}
	if nD != 95 {
		goto O
	}
	goto bT
qE:
	if uint32(nE) < 65 {
		goto O
	}
	if uint32(nE) < 91 {
		goto e7
	}
	if nE != 95 {
		goto O
	}
	goto e7
mF:
	anE = Fn11482(m)
	a = m.M
	anF = m.ExcPending
	if anF != 0 {
		goto c
	}
	if anE != 0 {
		goto qP
	}
	IY = 0
qQ:
	if h != 0 {
		goto qR
	}
	IZ = 0
qS:
	o = IZ
	p = c
	q = e
	goto d
qP:
	IY = 412
	goto qQ
qR:
	IZ = IY
	goto qS
qT:
	AA = ke
	goto en
ai:
	if uint32(ke) < uint32(b1) {
		nF = ke
		goto mG
	}
	goto qT
mI:
	anH = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	if anH != 36 {
		ke = jl
		goto ai
	}
	goto aF
mH:
	if uint32(b1) <= uint32(jl) {
		ke = jl
		goto ai
	}
	I2 = nF + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = I2
	ke = I2
	goto ai
mJ:
	cS = l
	cN = h
	cO = 268
	cP = c
	cQ = e
	goto p
mK:
	I4 = 412
	goto mL
Q:
	Jr = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = Jr
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	aom = 25640724
	Js = *(*int32)(unsafe.Add(a, _consts[16]))
	if Js <= Jr {
		goto qU
	}
	aon = *(*int32)(unsafe.Add(a, _consts[18]))
	aoo = *(*int32)(unsafe.Add(a, _consts[19]))
	Jt = aon + aoo*(Js-1)
qV:
	aop = *(*int32)(unsafe.Add(a, uint32(Jt)))
	*(*int32)(unsafe.Add(a, _consts[3])) = aop
	aoq = 25640724
	aor = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = aor - 1
	goto au
e8:
	qn = Jp + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qn
	*(*int32)(unsafe.Add(a, _consts[5])) = qn - b
	if uint32(b1) <= uint32(qn) {
		AK = qn
		goto e9
	}
	qo = qn
qW:
	uF = qo + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = uF
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(qo))))
	if Jq != 63 {
		goto qX
	}
	aol = int32(*(*uint8)(unsafe.Add(a, uint32(uF))))
	if aol == 62 {
		goto fa
	}
qY:
	if uF != b1 {
		qo = uF
		goto qW
	}
	AK = b1
e9:
	*(*int32)(unsafe.Add(a, _consts[5])) = AK - b
	yR = l
	tP = h
	yS = j3
	yT = fk
	tQ = c
	yU = eM
	yV = eN
	zq = ev
	yW = ci
	yX = cj
	tR = e
	yY = fH
	yZ = eD
	y0 = em
	y1 = ck
	y2 = ew
	goto aR
bU:
	uC = lK - b
	*(*int32)(unsafe.Add(a, _consts[5])) = uC
	an0 = base.B2i32(uint32(uC) < 3)
	if uint32(uC) < 3 {
		qi = lK
		nH = b1
		goto fb
	}
	qh = *(*int32)(unsafe.Add(a, _consts[10]))
	if qh == 0 {
		qi = lK
		nH = b1
		goto fb
	}
	an1 = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+4)))
	if an1&64 != 0 {
		AF = lK
		AG = b1
		goto fc
	}
	an2 = *(*int32)(unsafe.Add(a, uint32(qh)))
	Jf = an2 - 1
	*(*int32)(unsafe.Add(a, uint32(qh))) = Jf
	if Jf != 0 {
		AF = lK
		AG = b1
		goto fc
	}
	Fn9438(m, qh)
	a = m.M
	an3 = m.ExcPending
	if an3 != 0 {
		goto c
	}
	an4 = *(*int32)(unsafe.Add(a, _consts[1]))
	an5 = *(*int32)(unsafe.Add(a, _consts[4]))
	AF = an4
	AG = an5
fc:
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	qi = AF
	nH = AG
fb:
	if uint32(nH) <= uint32(qi) {
		qj = qi
		goto bV
	}
	AH = qi
fd:
	Jg = 1
	iE = AH + Jg
	*(*int32)(unsafe.Add(a, _consts[1])) = iE
	an6 = int32(*(*uint8)(unsafe.Add(a, uint32(iE-Jg))))
	if an6 == 42 {
		goto qZ
	}
	if uint32(iE) < uint32(nH) {
		AH = iE
		goto fd
	}
	qj = iE
bV:
	if uint32(qj) < uint32(nH) {
		goto q0
	}
	an8 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c))) = an8
	an9 = *(*int32)(unsafe.Add(a, _consts[27]))
	aoa = Fn10001(m, an9, 0, 8432420, c)
	a = m.M
	aob = m.ExcPending
	if aob != 0 {
		goto c
	}
	if h != 0 {
		goto q1
	}
	aoc = *(*int32)(unsafe.Add(a, _consts[1]))
	qk = aoc
q2:
	kf = *(*int32)(unsafe.Add(a, _consts[2]))
	lL = qk - kf
	*(*int32)(unsafe.Add(a, _consts[5])) = lL
	if uint32(qk) <= uint32(kf) {
		goto fe
	}
	uD = *(*int32)(unsafe.Add(a, _consts[0]))
	if lL&1 != 0 {
		goto q3
	}
	Jj = uD
	Jk = kf
q4:
	if qk-1 == kf {
		goto fe
	}
	nI = Jk
	uE = Jj
q5:
	aof = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	switch aof - 10 {
	case 0:
		goto ff
	default:
		ql = uE
	case 3:
		goto q6
	}
fg:
	aoh = int32(*(*uint8)(unsafe.Add(a, uint32(nI+1))))
	switch aoh - 10 {
	case 0:
		goto fh
	default:
		AJ = ql
	case 3:
		goto q7
	}
fi:
	Jn = nI + 2
	if Jn != qk {
		nI = Jn
		uE = AJ
		goto q5
	}
fe:
	if uint32(uC) < 3 {
		yR = l
		tP = h
		yS = j3
		yT = fk
		tQ = c
		yU = eM
		yV = eN
		zq = ev
		yW = ci
		yX = cj
		tR = e
		yY = fH
		yZ = eD
		y0 = em
		y1 = ck
		y2 = ew
		goto aR
	}
	qm = Fn9485(m, lL&-8+24)
	a = m.M
	aoj = m.ExcPending
	if aoj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(qm)+12)) = lL
	*(*int32)(unsafe.Add(a, uint32(qm)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(qm))) = 94489280513
	Jo = qm + 16
	if lL != 0 {
		goto q8
	}
q9:
	*(*int32)(unsafe.Add(a, _consts[10])) = qm
	aok = 0
	*(*uint8)(unsafe.Add(a, uint32(Jo+lL))) = uint8(aok)
	aiG = l
	EC = h
	aiH = j3
	aiI = fk
	ED = c
	aiJ = eM
	aiK = eN
	ajw = ev
	aiL = ci
	aiM = cj
	EE = e
	aiN = fH
	aiO = eD
	aiP = em
	aiQ = ck
	aiR = ew
	goto ch
fj:
	lK = uB
	goto bU
ra:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(AD) <= 12 {
		goto rb
	}
	switch AD - 13 {
	case 0, 19:
		goto fk
	default:
	}
rc:
	*(*int32)(unsafe.Add(a, _consts[1])) = uB
	goto fj
rd:
	Jc = b + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Jc
	*(*int32)(unsafe.Add(a, _consts[1])) = Jc
	anY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if anY != 45 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	anZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if anZ != 62 {
		goto Q
	}
	Jd = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = Jd
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Jd
	o = 390
	p = c
	q = e
	goto d
re:
	uB = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = uB
	*(*int32)(unsafe.Add(a, _consts[1])) = uB
	anX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if anX == 42 {
		goto ra
	}
	goto fj
rf:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	anW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if anW != 62 {
		goto Q
	}
	Jb = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Jb
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Jb
	o = 389
	p = c
	q = e
	goto d
rg:
	I7 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = I7
	anN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch anN - 42 {
	case 0:
		goto re
	default:
		goto Q
	case 5:
		Jp = I7
		goto e8
	}
rh:
	Jp = b
	goto e8
ri:
	qg = I5
rj:
	anL = int32(*(*uint8)(unsafe.Add(a, uint32(qg))))
	anM = int32(*(*uint8)(unsafe.Add(a, uint32(anL)+uint32(_consts[17]))))
	if anM&64 == 0 {
		EO = qg
		goto b8
	}
	I6 = qg + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = I6
	if uint32(qg+2) < uint32(aV) {
		qg = I6
		goto rj
	}
	f = lJ
	g = c
	goto b
mt:
	I5 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = I5
	if uint32(b+2) < uint32(aV) {
		goto ri
	}
	f = lJ
	g = c
	goto b
mu:
	if uint32(h8) <= 45 {
		goto rk
	}
	switch h8 - 47 {
	case 0:
		goto rg
	default:
		goto Q
	case 16:
		goto rd
	}
rk:
	switch h8 - 35 {
	case 0:
		goto rh
	default:
		goto Q
	case 10:
		goto rf
	}
mv:
	if h8 == 64 {
		goto Q
	}
	if uint32(h8) < 91 {
		goto el
	}
	if h8 == 95 {
		goto el
	}
	goto Q
mx:
	I8 = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = AC + I8
	if uint32(AC+2) < uint32(aV) {
		uA = uA + I8
		goto mw
	}
	f = lJ
	g = c
	goto b
my:
	Ja = 0
	goto mz
fk:
	*(*int32)(unsafe.Add(a, _consts[1])) = AB
	if uint32(aV) <= uint32(b+5) {
		f = lJ
		g = c
		goto b
	}
	nG = AB
rl:
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(nG))))
	if uint32(AE) <= 12 {
		goto rm
	}
	switch AE - 13 {
	case 0, 19:
		goto fl
	default:
		lK = nG
		goto bU
	}
rb:
	if uint32((AD-9)&255) < 2 {
		goto fk
	}
	goto rc
rn:
	f = lJ
	g = c
	goto b
fl:
	Je = nG + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Je
	if uint32(nG+2) < uint32(aV) {
		nG = Je
		goto rl
	}
	goto rn
rm:
	if 1 < uint32((AE-9)&255) {
		lK = nG
		goto bU
	}
	goto fl
qZ:
	an7 = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if an7 == 47 {
		qj = iE
		goto bV
	}
	if uint32(iE) < uint32(nH) {
		AH = iE
		goto fd
	}
	qj = iE
	goto bV
q0:
	Jh = qj + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Jh
	qk = Jh
	goto q2
q1:
	o = 412
	p = c
	q = e
	goto d
q3:
	aod = int32(*(*uint8)(unsafe.Add(a, uint32(kf))))
	switch aod - 10 {
	case 0:
		goto fm
	default:
		AI = uD
	case 3:
		goto ro
	}
fn:
	Jj = AI
	Jk = kf + 1
	goto q4
fm:
	Ji = uD + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = Ji
	AI = Ji
	goto fn
ro:
	aoe = int32(*(*uint8)(unsafe.Add(a, uint32(kf)+1)))
	if aoe == 10 {
		AI = uD
		goto fn
	}
	goto fm
ff:
	Jl = uE + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = Jl
	ql = Jl
	goto fg
q6:
	aog = int32(*(*uint8)(unsafe.Add(a, uint32(nI+1))))
	if aog == 10 {
		ql = uE
		goto fg
	}
	goto ff
fh:
	Jm = ql + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = Jm
	AJ = Jm
	goto fi
q7:
	aoi = int32(*(*uint8)(unsafe.Add(a, uint32(nI+2))))
	if aoi == 10 {
		AJ = ql
		goto fi
	}
	goto fh
q8:
	base.MemoryCopy(m, Jo, kf, lL)
	goto q9
fa:
	*(*int32)(unsafe.Add(a, _consts[1])) = qo
	AK = qo
	goto e9
qX:
	switch Jq - 10 {
	case 0, 3:
		goto fa
	default:
		goto qY
	}
qU:
	Jt = 0
	goto qV
mr:
	LG = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = LG
	*(*int32)(unsafe.Add(a, _consts[1])) = LG
	LH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if LH&223 != 82 {
		d = LH
		goto a
	}
	LI = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = LI
	*(*int32)(unsafe.Add(a, _consts[1])) = LI
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if LJ&223 != 65 {
		d = LJ
		goto a
	}
	LK = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = LK
	*(*int32)(unsafe.Add(a, _consts[1])) = LK
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if LL&223 != 73 {
		d = LL
		goto a
	}
	LM = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = LM
	*(*int32)(unsafe.Add(a, _consts[1])) = LM
	LN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if LN&223 != 84 {
		d = LN
		goto a
	}
	LO = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = LO
	*(*int32)(unsafe.Add(a, _consts[1])) = LO
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if LP != 95 {
		d = LP
		goto a
	}
	LQ = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = LQ
	*(*int32)(unsafe.Add(a, _consts[1])) = LQ
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if AU != 95 {
		d = AU
		goto a
	}
	qy = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = qy
	*(*int32)(unsafe.Add(a, _consts[1])) = qy
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aoB = int32(*(*int8)(unsafe.Add(a, uint32(LR)+uint32(_consts[15]))))
	if aoB < 0 {
		aq = qy
		ar = AU
		goto f
	}
	if LR != 92 {
		afd = h
		afe = qy
		aff = c
		afg = e
		goto cY
	}
	ia = 82
	ib = qy
	goto K
mq:
	Lo = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Lo
	*(*int32)(unsafe.Add(a, _consts[1])) = Lo
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Lp&223 != 82 {
		d = Lp
		goto a
	}
	Lq = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Lq
	*(*int32)(unsafe.Add(a, _consts[1])) = Lq
	Lr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Lr&223 != 79 {
		d = Lr
		goto a
	}
	Ls = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Ls
	*(*int32)(unsafe.Add(a, _consts[1])) = Ls
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Lt&223 != 80 {
		d = Lt
		goto a
	}
	Lu = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Lu
	*(*int32)(unsafe.Add(a, _consts[1])) = Lu
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Lv&223 != 69 {
		d = Lv
		goto a
	}
	Lw = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = Lw
	*(*int32)(unsafe.Add(a, _consts[1])) = Lw
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Lx&223 != 82 {
		d = Lx
		goto a
	}
	Ly = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = Ly
	*(*int32)(unsafe.Add(a, _consts[1])) = Ly
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Lz&223 != 84 {
		d = Lz
		goto a
	}
	LA = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = LA
	*(*int32)(unsafe.Add(a, _consts[1])) = LA
	LB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if LB&223 != 89 {
		d = LB
		goto a
	}
	LC = b + 10
	*(*int32)(unsafe.Add(a, _consts[13])) = LC
	*(*int32)(unsafe.Add(a, _consts[1])) = LC
	LD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if LD != 95 {
		d = LD
		goto a
	}
	LE = b + 11
	*(*int32)(unsafe.Add(a, _consts[13])) = LE
	*(*int32)(unsafe.Add(a, _consts[1])) = LE
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if AT != 95 {
		d = AT
		goto a
	}
	qx = b + 12
	*(*int32)(unsafe.Add(a, _consts[13])) = qx
	*(*int32)(unsafe.Add(a, _consts[1])) = qx
	LF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aoA = int32(*(*int8)(unsafe.Add(a, uint32(LF)+uint32(_consts[15]))))
	if aoA < 0 {
		aq = qx
		ar = AT
		goto f
	}
	if LF != 92 {
		afU = h
		DH = b
		afV = qx
		afW = c
		afX = e
		goto cO
	}
	ia = 93
	ib = qx
	goto K
mp:
	K4 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = K4
	*(*int32)(unsafe.Add(a, _consts[1])) = K4
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if K5&223 != 65 {
		d = K5
		goto a
	}
	K6 = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = K6
	*(*int32)(unsafe.Add(a, _consts[1])) = K6
	K7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if K7&223 != 77 {
		d = K7
		goto a
	}
	K8 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = K8
	*(*int32)(unsafe.Add(a, _consts[1])) = K8
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if K9&223 != 69 {
		d = K9
		goto a
	}
	La = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = La
	*(*int32)(unsafe.Add(a, _consts[1])) = La
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Lb&223 != 83 {
		d = Lb
		goto a
	}
	Lc = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = Lc
	*(*int32)(unsafe.Add(a, _consts[1])) = Lc
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Ld&223 != 80 {
		d = Ld
		goto a
	}
	Le = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = Le
	*(*int32)(unsafe.Add(a, _consts[1])) = Le
	Lf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Lf&223 != 65 {
		d = Lf
		goto a
	}
	Lg = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = Lg
	*(*int32)(unsafe.Add(a, _consts[1])) = Lg
	Lh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Lh&223 != 67 {
		d = Lh
		goto a
	}
	Li = b + 10
	*(*int32)(unsafe.Add(a, _consts[13])) = Li
	*(*int32)(unsafe.Add(a, _consts[1])) = Li
	Lj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Lj&223 != 69 {
		d = Lj
		goto a
	}
	Lk = b + 11
	*(*int32)(unsafe.Add(a, _consts[13])) = Lk
	*(*int32)(unsafe.Add(a, _consts[1])) = Lk
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if Ll != 95 {
		d = Ll
		goto a
	}
	Lm = b + 12
	*(*int32)(unsafe.Add(a, _consts[13])) = Lm
	*(*int32)(unsafe.Add(a, _consts[1])) = Lm
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if AS != 95 {
		d = AS
		goto a
	}
	qw = b + 13
	*(*int32)(unsafe.Add(a, _consts[13])) = qw
	*(*int32)(unsafe.Add(a, _consts[1])) = qw
	Ln = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	aoz = int32(*(*int8)(unsafe.Add(a, uint32(Ln)+uint32(_consts[15]))))
	if aoz < 0 {
		aq = qw
		ar = AS
		goto f
	}
	if Ln != 92 {
		afY = h
		afZ = qw
		af0 = c
		af1 = e
		goto cN
	}
	ia = 95
	ib = qw
	goto K
mo:
	KQ = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = KQ
	*(*int32)(unsafe.Add(a, _consts[1])) = KQ
	KR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if KR&223 != 69 {
		d = KR
		goto a
	}
	KS = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = KS
	*(*int32)(unsafe.Add(a, _consts[1])) = KS
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KT&223 != 84 {
		d = KT
		goto a
	}
	KU = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = KU
	*(*int32)(unsafe.Add(a, _consts[1])) = KU
	KV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if KV&223 != 72 {
		d = KV
		goto a
	}
	KW = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = KW
	*(*int32)(unsafe.Add(a, _consts[1])) = KW
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if KX&223 != 79 {
		d = KX
		goto a
	}
	KY = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = KY
	*(*int32)(unsafe.Add(a, _consts[1])) = KY
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if KZ&223 != 68 {
		d = KZ
		goto a
	}
	K0 = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = K0
	*(*int32)(unsafe.Add(a, _consts[1])) = K0
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if K1 != 95 {
		d = K1
		goto a
	}
	K2 = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = K2
	*(*int32)(unsafe.Add(a, _consts[1])) = K2
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if AR != 95 {
		d = AR
		goto a
	}
	qv = b + 10
	*(*int32)(unsafe.Add(a, _consts[13])) = qv
	*(*int32)(unsafe.Add(a, _consts[1])) = qv
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	aoy = int32(*(*int8)(unsafe.Add(a, uint32(K3)+uint32(_consts[15]))))
	if aoy < 0 {
		aq = qv
		ar = AR
		goto f
	}
	if K3 != 92 {
		afC = h
		afD = qv
		afE = c
		afF = e
		goto cT
	}
	ia = 87
	ib = qv
	goto K
mn:
	KG = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = KG
	*(*int32)(unsafe.Add(a, _consts[1])) = KG
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if KH&223 != 73 {
		d = KH
		goto a
	}
	KI = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = KI
	*(*int32)(unsafe.Add(a, _consts[1])) = KI
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KJ&223 != 78 {
		d = KJ
		goto a
	}
	KK = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = KK
	*(*int32)(unsafe.Add(a, _consts[1])) = KK
	KL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if KL&223 != 69 {
		d = KL
		goto a
	}
	KM = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = KM
	*(*int32)(unsafe.Add(a, _consts[1])) = KM
	KN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if KN != 95 {
		d = KN
		goto a
	}
	KO = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = KO
	*(*int32)(unsafe.Add(a, _consts[1])) = KO
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if AQ != 95 {
		d = AQ
		goto a
	}
	qu = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = qu
	*(*int32)(unsafe.Add(a, _consts[1])) = qu
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aox = int32(*(*int8)(unsafe.Add(a, uint32(KP)+uint32(_consts[15]))))
	if aox < 0 {
		aq = qu
		ar = AQ
		goto f
	}
	if KP != 92 {
		aeG = h
		aeH = qu
		aeI = c
		aeJ = e
		goto c5
	}
	ia = 75
	ib = qu
	goto K
mm:
	Ki = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Ki
	*(*int32)(unsafe.Add(a, _consts[1])) = Ki
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Kj&223 != 65 {
		d = Kj
		goto a
	}
	Kk = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Kk
	*(*int32)(unsafe.Add(a, _consts[1])) = Kk
	Kl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Kl&223 != 76 {
		d = Kl
		goto a
	}
	Km = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Km
	*(*int32)(unsafe.Add(a, _consts[1])) = Km
	Kn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Kn&223 != 84 {
		d = Kn
		goto a
	}
	Ko = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Ko
	*(*int32)(unsafe.Add(a, _consts[1])) = Ko
	Kp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Kp != 95 {
		d = Kp
		goto a
	}
	Kq = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = Kq
	*(*int32)(unsafe.Add(a, _consts[1])) = Kq
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Kr&223 != 67 {
		d = Kr
		goto a
	}
	Ks = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = Ks
	*(*int32)(unsafe.Add(a, _consts[1])) = Ks
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Kt&223 != 79 {
		d = Kt
		goto a
	}
	Ku = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = Ku
	*(*int32)(unsafe.Add(a, _consts[1])) = Ku
	Kv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Kv&223 != 77 {
		d = Kv
		goto a
	}
	Kw = b + 10
	*(*int32)(unsafe.Add(a, _consts[13])) = Kw
	*(*int32)(unsafe.Add(a, _consts[1])) = Kw
	Kx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Kx&223 != 80 {
		d = Kx
		goto a
	}
	Ky = b + 11
	*(*int32)(unsafe.Add(a, _consts[13])) = Ky
	*(*int32)(unsafe.Add(a, _consts[1])) = Ky
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if Kz&223 != 73 {
		d = Kz
		goto a
	}
	KA = b + 12
	*(*int32)(unsafe.Add(a, _consts[13])) = KA
	*(*int32)(unsafe.Add(a, _consts[1])) = KA
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if KB&223 != 76 {
		d = KB
		goto a
	}
	KC = b + 13
	*(*int32)(unsafe.Add(a, _consts[13])) = KC
	*(*int32)(unsafe.Add(a, _consts[1])) = KC
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if KD&223 != 69 {
		d = KD
		goto a
	}
	KE = b + 14
	*(*int32)(unsafe.Add(a, _consts[13])) = KE
	*(*int32)(unsafe.Add(a, _consts[1])) = KE
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if AP&223 != 82 {
		d = AP
		goto a
	}
	qt = b + 15
	*(*int32)(unsafe.Add(a, _consts[13])) = qt
	*(*int32)(unsafe.Add(a, _consts[1])) = qt
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aow = int32(*(*int8)(unsafe.Add(a, uint32(KF)+uint32(_consts[15]))))
	if aow < 0 {
		aq = qt
		ar = AP
		goto f
	}
	if KF != 92 {
		af3 = h
		af4 = qt
		af5 = c
		af6 = e
		goto cM
	}
	ia = 96
	ib = qt
	goto K
fo:
	J1 = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = J1
	*(*int32)(unsafe.Add(a, _consts[1])) = J1
	J2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J2&223 != 78 {
		d = J2
		goto a
	}
	J3 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = J3
	*(*int32)(unsafe.Add(a, _consts[1])) = J3
	J4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if J4&223 != 67 {
		d = J4
		goto a
	}
	J5 = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = J5
	*(*int32)(unsafe.Add(a, _consts[1])) = J5
	J6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if J6&223 != 84 {
		d = J6
		goto a
	}
	J7 = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = J7
	*(*int32)(unsafe.Add(a, _consts[1])) = J7
	J8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if J8&223 != 73 {
		d = J8
		goto a
	}
	J9 = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = J9
	*(*int32)(unsafe.Add(a, _consts[1])) = J9
	Ka = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Ka&223 != 79 {
		d = Ka
		goto a
	}
	Kb = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = Kb
	*(*int32)(unsafe.Add(a, _consts[1])) = Kb
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Kc&223 != 78 {
		d = Kc
		goto a
	}
	Kd = b + 10
	*(*int32)(unsafe.Add(a, _consts[13])) = Kd
	*(*int32)(unsafe.Add(a, _consts[1])) = Kd
	Ke = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Ke != 95 {
		d = Ke
		goto a
	}
	Kf = b + 11
	*(*int32)(unsafe.Add(a, _consts[13])) = Kf
	*(*int32)(unsafe.Add(a, _consts[1])) = Kf
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if AO != 95 {
		d = AO
		goto a
	}
	qs = b + 12
	*(*int32)(unsafe.Add(a, _consts[13])) = qs
	*(*int32)(unsafe.Add(a, _consts[1])) = qs
	Kg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aov = int32(*(*int8)(unsafe.Add(a, uint32(Kg)+uint32(_consts[15]))))
	if aov < 0 {
		aq = qs
		ar = AO
		goto f
	}
	Kh = 92
	if Kg != Kh {
		aaU = h
		Dy = b
		aaV = qs
		aaW = c
		aaX = e
		goto dO
	}
	ia = Kh
	ib = qs
	goto K
rp:
	if kg != 117 {
		d = kg
		goto a
	}
	goto fo
mk:
	JT = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = JT
	*(*int32)(unsafe.Add(a, _consts[1])) = JT
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if JU&223 != 73 {
		d = JU
		goto a
	}
	JV = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = JV
	*(*int32)(unsafe.Add(a, _consts[1])) = JV
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if JW&223 != 82 {
		d = JW
		goto a
	}
	JX = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = JX
	*(*int32)(unsafe.Add(a, _consts[1])) = JX
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if JY != 95 {
		d = JY
		goto a
	}
	JZ = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = JZ
	*(*int32)(unsafe.Add(a, _consts[1])) = JZ
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if AN != 95 {
		d = AN
		goto a
	}
	qr = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = qr
	*(*int32)(unsafe.Add(a, _consts[1])) = qr
	J0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aou = int32(*(*int8)(unsafe.Add(a, uint32(J0)+uint32(_consts[15]))))
	if aou < 0 {
		aq = qr
		ar = AN
		goto f
	}
	if J0 != 92 {
		ad2 = h
		ad3 = qr
		ad4 = c
		ad5 = e
		goto dd
	}
	ia = 67
	ib = qr
	goto K
mj:
	JH = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = JH
	*(*int32)(unsafe.Add(a, _consts[1])) = JH
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if JI&223 != 76 {
		d = JI
		goto a
	}
	JJ = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = JJ
	*(*int32)(unsafe.Add(a, _consts[1])) = JJ
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if JK&223 != 65 {
		d = JK
		goto a
	}
	JL = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = JL
	*(*int32)(unsafe.Add(a, _consts[1])) = JL
	JM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if JM&223 != 83 {
		d = JM
		goto a
	}
	JN = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = JN
	*(*int32)(unsafe.Add(a, _consts[1])) = JN
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if JO&223 != 83 {
		d = JO
		goto a
	}
	JP = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = JP
	*(*int32)(unsafe.Add(a, _consts[1])) = JP
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if JQ != 95 {
		d = JQ
		goto a
	}
	JR = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = JR
	*(*int32)(unsafe.Add(a, _consts[1])) = JR
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if AM != 95 {
		d = AM
		goto a
	}
	qq = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = qq
	*(*int32)(unsafe.Add(a, _consts[1])) = qq
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aot = int32(*(*int8)(unsafe.Add(a, uint32(JS)+uint32(_consts[15]))))
	if aot < 0 {
		aq = qq
		ar = AM
		goto f
	}
	if JS != 92 {
		ae8 = h
		ae9 = qq
		afa = c
		afb = e
		goto cZ
	}
	ia = 81
	ib = qq
	goto K
ml:
	Jy = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Jy
	*(*int32)(unsafe.Add(a, _consts[1])) = Jy
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(kg) <= 85 {
		goto rq
	}
	if 105 < uint32(kg) {
		goto rp
	}
	if kg != 105 {
		d = kg
		goto a
	}
rr:
	Jz = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Jz
	*(*int32)(unsafe.Add(a, _consts[1])) = Jz
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if JA&223 != 76 {
		d = JA
		goto a
	}
	JB = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = JB
	*(*int32)(unsafe.Add(a, _consts[1])) = JB
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if JC&223 != 69 {
		d = JC
		goto a
	}
	JD = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = JD
	*(*int32)(unsafe.Add(a, _consts[1])) = JD
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if JE != 95 {
		d = JE
		goto a
	}
	JF = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = JF
	*(*int32)(unsafe.Add(a, _consts[1])) = JF
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if AL != 95 {
		d = AL
		goto a
	}
	qp = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = qp
	*(*int32)(unsafe.Add(a, _consts[1])) = qp
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aos = int32(*(*int8)(unsafe.Add(a, uint32(JG)+uint32(_consts[15]))))
	if aos < 0 {
		aq = qp
		ar = AL
		goto f
	}
	if JG != 92 {
		aeB = h
		aeC = qp
		aeD = c
		aeE = e
		goto c6
	}
	ia = 74
	ib = qp
	goto K
rq:
	switch kg - 73 {
	case 0:
		goto rr
	default:
		d = kg
		goto a
	case 12:
		goto fo
	}
mg:
	if uint32(jm) <= 12 {
		goto rs
	}
	switch jm - 13 {
	case 0, 19:
		L0 = 50
		goto ek
	default:
		sZ = h
		s0 = h9
		s1 = c
		s2 = e
		goto aB
	}
rs:
	if 2 <= uint32((jm-9)&255) {
		sZ = h
		s0 = h9
		s1 = c
		s2 = e
		goto aB
	}
	L0 = 50
	goto ek
mh:
	if jm != 35 {
		sZ = h
		s0 = h9
		s1 = c
		s2 = e
		goto aB
	}
	AV = 50
	AW = h9
	AX = 0
	goto bw
rt:
	uH = 0
	kh = A6
	jo = ks
	goto bx
Z:
	it = lY
	iu = lZ + 1
	iv = l2
	iw = l3
	goto P
fp:
	*(*int32)(unsafe.Add(a, _consts[1])) = eE + 1
	aoL = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+1)))
	if aoL&223 != 82 {
		C = ku
		x = ht
		w = kv
		D = kw
		y = hu
		E = eE
		F = kx
		O = lx
		G = ky
		H = kz
		z = hv
		I = kA
		J = kB
		K = kC
		L = kD
		N = kE
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = eE + 2
	aoM = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+2)))
	if aoM&223 != 79 {
		C = ku
		x = ht
		w = kv
		D = kw
		y = hu
		E = eE
		F = kx
		O = lx
		G = ky
		H = kz
		z = hv
		I = kA
		J = kB
		K = kC
		L = kD
		N = kE
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = eE + 3
	aoN = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+3)))
	if aoN&223 != 77 {
		C = ku
		x = ht
		w = kv
		D = kw
		y = hu
		E = eE
		F = kx
		O = lx
		G = ky
		H = kz
		z = hv
		I = kA
		J = kB
		K = kC
		L = kD
		N = kE
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = eE + 4
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+4)))
	if uint32(lX) <= 94 {
		goto ru
	}
	if 96 < uint32(lX) {
		goto rv
	}
	if lX == 95 {
		C = ku
		x = ht
		w = kv
		D = kw
		y = hu
		E = eE
		F = kx
		O = lx
		G = ky
		H = kz
		z = hv
		I = kA
		J = kB
		K = kC
		L = kD
		N = kE
		goto e
	}
	lY = ht
	lZ = eE + 4
	l2 = hu
	l3 = hv
	goto Z
rw:
	if lW&223 != 70 {
		C = hd
		x = he
		w = hf
		D = hg
		y = fN
		E = ks
		F = hh
		O = h1
		G = hi
		H = hj
		z = hk
		I = hl
		J = hm
		K = hn
		L = ho
		N = hp
		goto e
	}
	ku = hd
	ht = he
	kv = hf
	kw = hg
	hu = fN
	eE = ks
	kx = hh
	lx = h1
	ky = hi
	kz = hj
	hv = hk
	kA = hl
	kB = hm
	kC = hn
	kD = ho
	kE = hp
	goto fp
fq:
	hd = MV
	he = MW
	uH = 1
	hf = MX
	qz = MY
	jn = MZ
	hg = M0
	kh = M1
	fN = M2
	jo = M3
	hh = M4
	h1 = ajk
	hi = M5
	hj = M6
	hk = M7
	hl = M8
	hm = M9
	hn = Na
	ho = Nb
	hp = Nc
	goto bx
mb:
	if 69 < uint32(lW) {
		goto rw
	}
	switch lW - 35 {
	case 0:
		goto rt
	default:
		C = hd
		x = he
		w = hf
		D = hg
		y = fN
		E = ks
		F = hh
		O = h1
		G = hi
		H = hj
		z = hk
		I = hl
		J = hm
		K = hn
		L = ho
		N = hp
		goto e
	case 12:
		MV = hd
		MW = he
		MX = hf
		MY = qz
		MZ = jn
		M0 = hg
		M1 = A6
		M2 = fN
		M3 = ks
		M4 = hh
		ajk = h1
		M5 = hi
		M6 = hj
		M7 = hk
		M8 = hl
		M9 = hm
		Na = hn
		Nb = ho
		Nc = hp
		goto fq
	}
D:
	hd = fP
	he = fQ
	uH = 2
	hf = fR
	qz = fS
	jn = fT
	hg = fU
	kh = fV
	fN = fW
	jo = fX
	hh = fY
	h1 = gm
	hi = fZ
	hj = f0
	hk = f1
	hl = f2
	hm = f3
	hn = f4
	ho = f5
	hp = f6
	goto bx
fr:
	A8 = MN
	A9 = MK
	qO = MM
fs:
	if A8 == 0 {
		goto rx
	}
	MR = A9 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = MR
	aoK = *(*int32)(unsafe.Add(a, _consts[4]))
	MS = aoK + 32
	if uint32(MS) <= uint32(A9+2) {
		f = n5
		g = kt
		goto b
	}
	n7 = MR
ry:
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(n7))))
	if MT == 0 {
		C = u0
		x = u1
		w = u2
		D = u3
		y = kt
		E = u4
		F = n7
		O = zm
		G = u5
		H = u6
		z = u7
		I = u8
		J = u9
		K = va
		L = vb
		N = vc
		goto e
	}
	if MT != 42 {
		goto rz
	}
	A8 = 0
	qO = n7
	goto fs
r:
	u0 = dj
	u1 = dk
	u2 = dl
	MK = dm
	n5 = dn
	u3 = do
	ML = dp
	kt = dq
	u4 = dr
	MM = ds
	zm = dB
	u5 = dt
	u6 = du
	u7 = dv
	u8 = dw
	u9 = dx
	va = dy
	vb = dz
	vc = dA
	MN = 1
	goto fr
q:
	MH = df + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = MH
	aoI = *(*int32)(unsafe.Add(a, _consts[4]))
	MI = aoI + 32
	if uint32(MI) <= uint32(df+2) {
		f = cX
		g = cV
		goto b
	}
	n4 = MH
rA:
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(n4))))
	if uint32(A7) <= 10 {
		goto rB
	}
	if A7 == 13 {
		fP = cY
		fQ = cZ
		fR = c0
		fS = n4
		fT = cX
		fU = c1
		fV = dg
		fW = cV
		fX = c2
		fY = c3
		gm = de
		fZ = c4
		f0 = c5
		f1 = c6
		f2 = c7
		f3 = c8
		f4 = c9
		f5 = da
		f6 = db
		goto D
	}
rC:
	MJ = n4 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = MJ
	if uint32(n4+2) < uint32(MI) {
		n4 = MJ
		goto rA
	}
	f = cX
	g = cV
	goto b
l9:
	uZ = jo + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = uZ
	if uint32(kh+32) <= uint32(jo+2) {
		f = jn
		g = fN
		goto b
	}
	aoH = int32(*(*uint8)(unsafe.Add(a, uint32(uZ))))
	switch aoH - 42 {
	case 0:
		dj = hd
		dk = he
		dl = hf
		dm = uZ
		dn = jn
		do = hg
		dp = kh
		dq = fN
		dr = jo
		ds = hh
		dB = h1
		dt = hi
		du = hj
		dv = hk
		dw = hl
		dx = hm
		dy = hn
		dz = ho
		dA = hp
		goto r
	default:
		C = hd
		x = he
		w = hf
		D = hg
		y = fN
		E = jo
		F = hh
		O = h1
		G = hi
		H = hj
		z = hk
		I = hl
		J = hm
		K = hn
		L = ho
		N = hp
		goto e
	case 5:
		cY = hd
		cZ = he
		c0 = hf
		df = uZ
		cX = jn
		c1 = hg
		dg = kh
		cV = fN
		c2 = jo
		c3 = hh
		de = h1
		c4 = hi
		c5 = hj
		c6 = hk
		c7 = hl
		c8 = hm
		c9 = hn
		da = ho
		db = hp
		goto q
	}
l8:
	nJ = hd
	nK = he
	nL = hf
	nM = jn
	nN = hg
	uI = kh
	uJ = kh + 32
	ki = fN
	jp = jo
	nO = hh
	pF = h1
	nP = hi
	nQ = hj
	nR = hk
	nS = hl
	nT = hm
	nU = hn
	nV = ho
	nW = hp
rD:
	qA = jp + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qA
	AY = jp + 2
	if uint32(uJ) <= uint32(AY) {
		f = nM
		g = ki
		goto b
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(qA))))
	if uint32(qB) <= 12 {
		goto rE
	}
	if qB == 13 {
		goto ft
	}
	if qB == 91 {
		C = nJ
		x = nK
		w = nL
		D = nN
		y = ki
		E = jp
		F = nO
		O = pF
		G = nP
		H = nQ
		z = nR
		I = nS
		J = nT
		K = nU
		L = nV
		N = nW
		goto e
	}
	cY = nJ
	cZ = nK
	c0 = nL
	df = qA
	cX = nM
	c1 = nN
	dg = uI
	cV = ki
	c2 = jp
	c3 = nO
	de = pF
	c4 = nP
	c5 = nQ
	c6 = nR
	c7 = nS
	c8 = nT
	c9 = nU
	da = nV
	db = nW
	goto q
rF:
	f = bG
	g = a7
	goto b
ft:
	*(*int32)(unsafe.Add(a, _consts[1])) = AY
	L2 = jp + 3
	if uint32(uJ) <= uint32(L2) {
		f = nM
		g = ki
		goto b
	}
	bK = nJ
	be = nK
	ic = qA
	cH = nL
	fI = L2
	bG = nM
	id = AY
	bL = nN
	cm = uI
	hq = uJ
	a7 = ki
	cR = jp
	bM = nO
	bU = pF
	bN = nP
	bO = nQ
	bf = nR
	bP = nS
	bQ = nT
	bR = nU
	bS = nV
	bT = nW
fu:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	if uint32(gC) <= 32 {
		goto rG
	}
	if uint32(gC) <= 47 {
		goto rH
	}
	if uint32(gC) <= 70 {
		goto rI
	}
	if gC == 102 {
		goto fv
	}
	cY = bK
	cZ = be
	c0 = cH
	df = id
	cX = bG
	c1 = bL
	dg = cm
	cV = a7
	c2 = cR
	c3 = bM
	de = bU
	c4 = bN
	c5 = bO
	c6 = bf
	c7 = bP
	c8 = bQ
	c9 = bR
	da = bS
	db = bT
	goto q
rE:
	if qB == 10 {
		goto ft
	}
	if qB == 0 {
		C = nJ
		x = nK
		w = nL
		D = nN
		y = ki
		E = jp
		F = nO
		O = pF
		G = nP
		H = nQ
		z = nR
		I = nS
		J = nT
		K = nU
		L = nV
		N = nW
		goto e
	}
	cY = nJ
	cZ = nK
	c0 = nL
	df = qA
	cX = nM
	c1 = nN
	dg = uI
	cV = ki
	c2 = jp
	c3 = nO
	de = pF
	c4 = nP
	c5 = nQ
	c6 = nR
	c7 = nS
	c8 = nT
	c9 = nU
	da = nV
	db = nW
	goto q
bW:
	MC = qN + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = MC
	MD = qN + 2
	if uint32(MD) < uint32(hq) {
		ic = qN
		fI = MD
		id = MC
		goto fu
	}
	goto rF
fw:
	qN = id
	goto bW
fv:
	lS = ic + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = lS
	kp = ic + 3
	if uint32(hq) <= uint32(kp) {
		f = bG
		g = a7
		goto b
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(lS))))
	if uint32(lT) <= 13 {
		goto rJ
	}
	if uint32(lT) <= 82 {
		goto rK
	}
	if lT != 114 {
		cY = bK
		cZ = be
		c0 = cH
		df = lS
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = cR
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
rL:
	*(*int32)(unsafe.Add(a, _consts[1])) = kp
	jy = ic + 4
	if uint32(hq) <= uint32(jy) {
		f = bG
		g = a7
		goto b
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(kp))))
	if uint32(lU) <= 13 {
		goto rM
	}
	if uint32(lU) <= 79 {
		goto rN
	}
	if lU == 111 {
		goto fx
	}
	cY = bK
	cZ = be
	c0 = cH
	df = kp
	cX = bG
	c1 = bL
	dg = cm
	cV = a7
	c2 = cR
	c3 = bM
	de = bU
	c4 = bN
	c5 = bO
	c6 = bf
	c7 = bP
	c8 = bQ
	c9 = bR
	da = bS
	db = bT
	goto q
rO:
	fP = bK
	fQ = be
	fR = cH
	fS = id
	fT = bG
	fU = bL
	fV = cm
	fW = a7
	fX = cR
	fY = bM
	gm = bU
	fZ = bN
	f0 = bO
	f1 = bf
	f2 = bP
	f3 = bQ
	f4 = bR
	f5 = bS
	f6 = bT
	goto D
rG:
	if uint32(gC) <= 10 {
		goto rP
	}
	if gC == 32 {
		goto fw
	}
	if gC != 13 {
		cY = bK
		cZ = be
		c0 = cH
		df = id
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = cR
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
	fP = bK
	fQ = be
	fR = cH
	fS = id
	fT = bG
	fU = bL
	fV = cm
	fW = a7
	fX = cR
	fY = bM
	gm = bU
	fZ = bN
	f0 = bO
	f1 = bf
	f2 = bP
	f3 = bQ
	f4 = bR
	f5 = bS
	f6 = bT
	goto D
rP:
	if gC == 0 {
		C = bK
		x = be
		w = cH
		D = bL
		y = a7
		E = cR
		F = bM
		O = bU
		G = bN
		H = bO
		z = bf
		I = bP
		J = bQ
		K = bR
		L = bS
		N = bT
		goto e
	}
	if uint32(gC) < 9 {
		goto rQ
	}
	if gC == 10 {
		goto rO
	}
	goto fw
rQ:
	cY = bK
	cZ = be
	c0 = cH
	df = id
	cX = bG
	c1 = bL
	dg = cm
	cV = a7
	c2 = cR
	c3 = bM
	de = bU
	c4 = bN
	c5 = bO
	c6 = bf
	c7 = bP
	c8 = bQ
	c9 = bR
	da = bS
	db = bT
	goto q
rR:
	*(*int32)(unsafe.Add(a, _consts[1])) = fI
	if uint32(hq) <= uint32(ic+3) {
		f = bG
		g = a7
		goto b
	}
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if uint32(uL) <= 12 {
		goto rS
	}
	if uL != 42 {
		goto rT
	}
	Ma = fI + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ma
	if uint32(hq) <= uint32(fI+2) {
		f = bG
		g = a7
		goto b
	}
	P = bK
	A = be
	qC = cH
	u = bG
	qD = Ma
	Q = bL
	az = cm
	aW = hq
	k = a7
	R = cR
	aC = bM
	Z = bU
	S = bN
	T = bO
	B = bf
	U = bP
	V = bQ
	W = bR
	X = bS
	Y = bT
rU:
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(qD))))
	if uint32(uM) < 13 {
		goto rV
	}
	if uM == 13 {
		goto fy
	}
	if uM != 42 {
		b2 = P
		b3 = A
		bW = qD
		b4 = qC
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
	Mb = 0
rW:
	AZ = Mb
	kj = qC
	nX = qD
fz:
	if AZ == 0 {
		goto rX
	}
	Md = nX + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Md
	if uint32(aW) <= uint32(nX+2) {
		f = u
		g = k
		goto b
	}
	qE = kj
	qF = Md
rY:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(qF))))
	if 36 <= uint32(nY) {
		goto rZ
	}
	if 13 <= uint32(nY) {
		goto r0
	}
	if nY == 0 {
		C = P
		x = A
		w = qE
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	Mo = nY
	A3 = qE
	A4 = qF
r1:
	if uint32((Mo-9)&255) < 2 {
		fO = A3
		fK = A4
		goto E
	}
	dj = P
	dk = A
	dl = A3
	dm = A4
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = aC
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
r2:
	*(*int32)(unsafe.Add(a, _consts[1])) = fI
	if uint32(hq) <= uint32(ic+3) {
		f = bG
		g = a7
		goto b
	}
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if uint32(uK) <= 10 {
		goto r3
	}
	if uK != 13 {
		cY = bK
		cZ = be
		c0 = cH
		df = fI
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = cR
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
	qN = fI
	goto bW
rH:
	if gC == 35 {
		goto r2
	}
	if gC == 47 {
		goto rR
	}
	cY = bK
	cZ = be
	c0 = cH
	df = id
	cX = bG
	c1 = bL
	dg = cm
	cV = a7
	c2 = cR
	c3 = bM
	de = bU
	c4 = bN
	c5 = bO
	c6 = bf
	c7 = bP
	c8 = bQ
	c9 = bR
	da = bS
	db = bT
	goto q
rI:
	if gC == 70 {
		goto fv
	}
	cY = bK
	cZ = be
	c0 = cH
	df = id
	cX = bG
	c1 = bL
	dg = cm
	cV = a7
	c2 = cR
	c3 = bM
	de = bU
	c4 = bN
	c5 = bO
	c6 = bf
	c7 = bP
	c8 = bQ
	c9 = bR
	da = bS
	db = bT
	goto q
r3:
	if uK == 10 {
		qN = fI
		goto bW
	}
	if uK == 0 {
		C = bK
		x = be
		w = cH
		D = bL
		y = a7
		E = cR
		F = bM
		O = bU
		G = bN
		H = bO
		z = bf
		I = bP
		J = bQ
		K = bR
		L = bS
		N = bT
		goto e
	}
	cY = bK
	cZ = be
	c0 = cH
	df = fI
	cX = bG
	c1 = bL
	dg = cm
	cV = a7
	c2 = cR
	c3 = bM
	de = bU
	c4 = bN
	c5 = bO
	c6 = bf
	c7 = bP
	c8 = bQ
	c9 = bR
	da = bS
	db = bT
	goto q
rS:
	switch uL {
	case 0:
		C = bK
		x = be
		w = cH
		D = bL
		y = a7
		E = cR
		F = bM
		O = bU
		G = bN
		H = bO
		z = bf
		I = bP
		J = bQ
		K = bR
		L = bS
		N = bT
		goto e
	default:
		cY = bK
		cZ = be
		c0 = cH
		df = fI
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = cR
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	case 10:
		fP = bK
		fQ = be
		fR = cH
		fS = fI
		fT = bG
		fU = bL
		fV = cm
		fW = a7
		fX = cR
		fY = bM
		gm = bU
		fZ = bN
		f0 = bO
		f1 = bf
		f2 = bP
		f3 = bQ
		f4 = bR
		f5 = bS
		f6 = bT
		goto D
	}
rT:
	if uL != 13 {
		cY = bK
		cZ = be
		c0 = cH
		df = fI
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = cR
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
	fP = bK
	fQ = be
	fR = cH
	fS = fI
	fT = bG
	fU = bL
	fV = cm
	fW = a7
	fX = cR
	fY = bM
	gm = bU
	fZ = bN
	f0 = bO
	f1 = bf
	f2 = bP
	f3 = bQ
	f4 = bR
	f5 = bS
	f6 = bT
	goto D
r4:
	f = bX
	g = bZ
	goto b
m:
	My = bW + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = My
	if uint32(bW+2) < uint32(bY) {
		P = b2
		A = b3
		qC = b4
		u = bX
		qD = My
		Q = b5
		az = b6
		aW = bY
		k = bZ
		R = b7
		aC = b8
		Z = ch
		S = b9
		T = ca
		B = cb
		U = cc
		V = cd
		W = ce
		X = cf
		Y = cg
		goto rU
	}
	goto r4
fy:
	Mb = 1
	goto rW
rV:
	switch uM {
	case 0:
		C = P
		x = A
		w = qC
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	default:
		b2 = P
		b3 = A
		bW = qD
		b4 = qC
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	case 10:
		goto fy
	}
fA:
	Mw = uX + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Mw
	Mx = uX + 2
	if uint32(aW) <= uint32(Mx) {
		f = u
		g = k
		goto b
	}
	bK = P
	be = A
	ic = uX
	cH = Mv
	fI = Mx
	bG = u
	id = Mw
	bL = Q
	cm = az
	hq = aW
	a7 = k
	cR = R
	bM = aC
	bU = Z
	bN = S
	bO = T
	bf = B
	bP = U
	bQ = V
	bR = W
	bS = X
	bT = Y
	goto fu
r5:
	if lR != 47 {
		b2 = P
		b3 = A
		bW = iM
		b4 = kj
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
	uX = iM
	Mv = kj
	goto fA
r6:
	iM = Mc
r7:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(iM))))
	if uint32(lR) <= 13 {
		goto r8
	}
	if 42 < uint32(lR) {
		goto r5
	}
	if lR != 42 {
		b2 = P
		b3 = A
		bW = iM
		b4 = kj
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
	Mu = iM + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Mu
	if uint32(iM+2) < uint32(aW) {
		iM = Mu
		goto r7
	}
	f = u
	g = k
	goto b
rX:
	Mc = nX + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Mc
	if uint32(nX+2) < uint32(aW) {
		goto r6
	}
	f = u
	g = k
	goto b
r9:
	f = u
	g = k
	goto b
E:
	Mt = fK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Mt
	if uint32(fK+2) < uint32(aW) {
		qE = fO
		qF = Mt
		goto rY
	}
	goto r9
X:
	u0 = P
	u1 = A
	u2 = km
	MK = kn
	n5 = u
	u3 = Q
	ML = az
	kt = k
	u4 = R
	MM = ko
	zm = Z
	u5 = S
	u6 = T
	u7 = B
	u8 = U
	u9 = V
	va = W
	vb = X
	vc = Y
	MN = 0
	goto fr
sa:
	if uT&223 != 79 {
		goto sb
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ie
	ig = iK + 4
	if uint32(n3) <= uint32(ig) {
		f = u
		g = k
		goto b
	}
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	if uint32(uV) <= 76 {
		goto sc
	}
	if uV&223 != 77 {
		dj = P
		dk = A
		dl = eQ
		dm = ie
		dn = u
		do = Q
		dp = az
		dq = k
		dr = R
		ds = gt
		dB = Z
		dt = S
		du = T
		dv = B
		dw = U
		dx = V
		dy = W
		dz = X
		dA = Y
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ig
	en = iK + 5
	if uint32(n3) <= uint32(en) {
		f = u
		g = k
		goto b
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	if uint32(iL) <= 64 {
		goto sd
	}
	if uint32(iL) <= 95 {
		goto se
	}
	if uint32(iL-123) < 5 {
		qM = ie
		goto aL
	}
	if iL == 96 {
		qM = ig
		goto aL
	}
	dj = P
	dk = A
	dl = eQ
	dm = ig
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = en
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
sf:
	*(*int32)(unsafe.Add(a, _consts[1])) = jx
	if uint32(aW) <= uint32(uQ+3) {
		f = u
		g = k
		goto b
	}
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(jx))))
	if uint32(uU) <= 42 {
		goto sg
	}
	if uU == 47 {
		fO = iJ
		fK = jx
		goto E
	}
	dj = P
	dk = A
	dl = iJ
	dm = jx
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = aC
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
a7:
	lQ = iK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = lQ
	gt = iK + 2
	aoE = *(*int32)(unsafe.Add(a, _consts[4]))
	n3 = aoE + 32
	if uint32(n3) <= uint32(gt) {
		f = u
		g = k
		goto b
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(lQ))))
	if uint32(uS) <= 81 {
		goto sh
	}
	if uS&223 != 82 {
		dj = P
		dk = A
		dl = eQ
		dm = lQ
		dn = u
		do = Q
		dp = az
		dq = k
		dr = R
		ds = gt
		dB = Z
		dt = S
		du = T
		dv = B
		dw = U
		dx = V
		dy = W
		dz = X
		dA = Y
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = gt
	ie = iK + 3
	if uint32(n3) <= uint32(ie) {
		f = u
		g = k
		goto b
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if 78 < uint32(uT) {
		goto sa
	}
	if uT == 0 {
		C = P
		x = A
		w = eQ
		D = Q
		y = k
		E = R
		F = gt
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	if uT == 42 {
		km = eQ
		kn = gt
		ko = gt
		goto X
	}
	dj = P
	dk = A
	dl = eQ
	dm = gt
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = gt
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
si:
	if lP != 102 {
		dj = P
		dk = A
		dl = kl
		dm = iI
		dn = u
		do = Q
		dp = az
		dq = k
		dr = R
		ds = aC
		dB = Z
		dt = S
		du = T
		dv = B
		dw = U
		dx = V
		dy = W
		dz = X
		dA = Y
		goto r
	}
	eQ = kl
	iK = iI
	goto a7
sj:
	if uR == 47 {
		b2 = P
		b3 = A
		bW = qL
		b4 = iJ
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
	dj = P
	dk = A
	dl = iJ
	dm = qL
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = aC
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
sk:
	if 70 < uint32(lP) {
		goto si
	}
	if lP == 70 {
		eQ = kl
		iK = iI
		goto a7
	}
	dj = P
	dk = A
	dl = kl
	dm = iI
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = aC
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
sl:
	if lP == 42 {
		km = kl
		kn = iI
		ko = iI
		goto X
	}
	dj = P
	dk = A
	dl = kl
	dm = iI
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = iI
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
fB:
	qL = uQ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qL
	jx = uQ + 2
	if uint32(aW) <= uint32(jx) {
		f = u
		g = k
		goto b
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(qL))))
	if 42 < uint32(uR) {
		goto sj
	}
	if uR == 42 {
		goto sf
	}
	if uR == 0 {
		C = P
		x = A
		w = iJ
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	dj = P
	dk = A
	dl = iJ
	dm = qL
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = aC
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
fC:
	if 47 < uint32(lP) {
		goto sk
	}
	if lP != 47 {
		goto sl
	}
	iJ = kl
	uQ = iI
	goto fB
rZ:
	lP = nY
	kl = qE
	iI = qF
	goto fC
r0:
	Me = nY
	nZ = qE
	n0 = qF
sm:
	uN = Me & 255
	if uint32(uN) <= 31 {
		goto sn
	}
	if uN != 35 {
		goto so
	}
	a8 = nZ
	uO = n0
sp:
	jq = uO + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = jq
	A0 = uO + 2
	if uint32(aW) <= uint32(A0) {
		f = u
		g = k
		goto b
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(jq))))
	if uint32(lM) <= 13 {
		goto sq
	}
	if uint32(lM) <= 42 {
		goto sr
	}
	if lM != 91 {
		b2 = P
		b3 = A
		bW = jq
		b4 = a8
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
	dj = P
	dk = A
	dl = a8
	dm = jq
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = aC
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
ss:
	if n1 == 0 {
		BO = P
		BP = A
		BQ = A2
		BR = k
		BS = B
		goto bt
	}
	Mo = n1
	A3 = A2
	A4 = qK
	goto r1
st:
	AZ = 0
	kj = jv
	nX = jw
	goto fz
sn:
	if uN != 13 {
		dj = P
		dk = A
		dl = nZ
		dm = n0
		dn = u
		do = Q
		dp = az
		dq = k
		dr = R
		ds = aC
		dB = Z
		dt = S
		du = T
		dv = B
		dw = U
		dx = V
		dy = W
		dz = X
		dA = Y
		goto r
	}
	fO = nZ
	fK = n0
	goto E
so:
	if uN == 32 {
		fO = nZ
		fK = n0
		goto E
	}
	dj = P
	dk = A
	dl = nZ
	dm = n0
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = aC
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
S:
	goto st
su:
	*(*int32)(unsafe.Add(a, _consts[1])) = A0
	Mf = uO + 3
	if uint32(aW) <= uint32(Mf) {
		f = u
		g = k
		goto b
	}
	gr = Mf
	gD = A0
	eU = jq
sv:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	if uint32(fJ) <= 34 {
		goto sw
	}
	if uint32(fJ) <= 47 {
		goto sx
	}
	if uint32(fJ) <= 70 {
		goto sy
	}
	if fJ == 102 {
		goto fD
	}
	b2 = P
	b3 = A
	bW = gD
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sq:
	if uint32(lM) <= 9 {
		goto sz
	}
	switch lM - 10 {
	case 0, 3:
		goto su
	default:
		b2 = P
		b3 = A
		bW = jq
		b4 = a8
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
sz:
	if lM == 0 {
		C = P
		x = A
		w = a8
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	b2 = P
	b3 = A
	bW = jq
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sr:
	if lM == 42 {
		jv = a8
		jw = jq
		goto S
	}
	b2 = P
	b3 = A
	bW = jq
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sA:
	f = u
	g = k
	goto b
a8:
	Mm = n2 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Mm
	Mn = n2 + 2
	if uint32(Mn) < uint32(aW) {
		gr = Mn
		gD = Mm
		eU = n2
		goto sv
	}
	goto sA
fE:
	n2 = gD
	goto a8
fF:
	jv = 91
	jw = dK
	goto S
fG:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(qK))))
	if 36 <= uint32(n1) {
		goto sB
	}
	A2 = 91
	if uint32(n1) < 13 {
		goto ss
	}
	Me = n1
	nZ = A2
	n0 = qK
	goto sm
ap:
	qI = eU + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = qI
	if uint32(aW) <= uint32(eU+8) {
		f = u
		g = k
		goto b
	}
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI))))
	if uint32(qJ) < 13 {
		goto sC
	}
	if qJ == 13 {
		goto fH
	}
	Mk = 91
	if qJ == 42 {
		jv = Mk
		jw = qI
		goto S
	}
	b2 = P
	b3 = A
	bW = qI
	b4 = Mk
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sD:
	fO = a8
	fK = gD
	goto E
sw:
	if uint32(fJ) <= 10 {
		goto sE
	}
	if uint32(fJ) <= 13 {
		goto sF
	}
	if fJ == 32 {
		goto fE
	}
	b2 = P
	b3 = A
	bW = gD
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sE:
	if fJ == 0 {
		C = P
		x = A
		w = a8
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	if uint32(fJ) < 9 {
		goto sG
	}
	if fJ == 10 {
		goto sD
	}
	goto fE
sG:
	b2 = P
	b3 = A
	bW = gD
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sF:
	if fJ == 13 {
		fO = a8
		fK = gD
		goto E
	}
	b2 = P
	b3 = A
	bW = gD
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
fI:
	*(*int32)(unsafe.Add(a, _consts[1])) = iG
	iH = eU + 4
	if uint32(aW) <= uint32(iH) {
		f = u
		g = k
		goto b
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	if uint32(jt) <= 41 {
		goto sH
	}
	if uint32(jt) <= 79 {
		goto sI
	}
	if jt != 111 {
		b2 = P
		b3 = A
		bW = iG
		b4 = a8
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
sJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = iH
	kk = eU + 5
	if uint32(aW) <= uint32(kk) {
		f = u
		g = k
		goto b
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if uint32(ju) <= 41 {
		goto sK
	}
	if uint32(ju) <= 77 {
		goto sL
	}
	if ju == 109 {
		goto fJ
	}
	b2 = P
	b3 = A
	bW = iH
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sM:
	*(*int32)(unsafe.Add(a, _consts[1])) = iF
	if uint32(aW) <= uint32(eU+4) {
		f = u
		g = k
		goto b
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	if uint32(lN) <= 13 {
		goto sN
	}
	if uint32(lN) <= 42 {
		goto sO
	}
	if lN != 47 {
		b2 = P
		b3 = A
		bW = iF
		b4 = a8
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
	n2 = iF
	goto a8
fD:
	jr = eU + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = jr
	iG = eU + 3
	if uint32(aW) <= uint32(iG) {
		f = u
		g = k
		goto b
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(jr))))
	if uint32(js) <= 41 {
		goto sP
	}
	if uint32(js) <= 82 {
		goto sQ
	}
	if js == 114 {
		goto fI
	}
	b2 = P
	b3 = A
	bW = jr
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sR:
	*(*int32)(unsafe.Add(a, _consts[1])) = gr
	iF = eU + 3
	if uint32(aW) <= uint32(iF) {
		f = u
		g = k
		goto b
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	if uint32(qH) <= 12 {
		goto sS
	}
	if qH == 42 {
		goto sM
	}
	if qH == 13 {
		fO = a8
		fK = gr
		goto E
	}
	b2 = P
	b3 = A
	bW = gr
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sT:
	*(*int32)(unsafe.Add(a, _consts[1])) = gr
	if uint32(aW) <= uint32(eU+3) {
		f = u
		g = k
		goto b
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	if uint32(qG) <= 12 {
		goto sU
	}
	if qG == 13 {
		n2 = gr
		goto a8
	}
	if qG == 42 {
		jv = a8
		jw = gr
		goto S
	}
	b2 = P
	b3 = A
	bW = gr
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sx:
	if uint32(fJ) <= 41 {
		goto sV
	}
	if fJ == 47 {
		goto sR
	}
	if fJ == 42 {
		jv = a8
		jw = gD
		goto S
	}
	b2 = P
	b3 = A
	bW = gD
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sV:
	if fJ == 35 {
		goto sT
	}
	b2 = P
	b3 = A
	bW = gD
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sy:
	if fJ == 70 {
		goto fD
	}
	b2 = P
	b3 = A
	bW = gD
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sU:
	if qG == 10 {
		n2 = gr
		goto a8
	}
	if qG == 0 {
		C = P
		x = A
		w = a8
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	b2 = P
	b3 = A
	bW = gr
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sS:
	if qH == 10 {
		fO = a8
		fK = gr
		goto E
	}
	if qH == 0 {
		C = P
		x = A
		w = a8
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	b2 = P
	b3 = A
	bW = gr
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sP:
	if uint32(js) <= 10 {
		goto sW
	}
	if js == 13 {
		fO = a8
		fK = jr
		goto E
	}
	b2 = P
	b3 = A
	bW = jr
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sW:
	if js == 10 {
		fO = a8
		fK = jr
		goto E
	}
	if js == 0 {
		C = P
		x = A
		w = a8
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	b2 = P
	b3 = A
	bW = jr
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sQ:
	if js == 82 {
		goto fI
	}
	if js == 42 {
		jv = a8
		jw = jr
		goto S
	}
	b2 = P
	b3 = A
	bW = jr
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sN:
	if uint32(lN) <= 9 {
		goto sX
	}
	switch lN - 10 {
	case 0, 3:
		fO = a8
		fK = iF
		goto E
	default:
		b2 = P
		b3 = A
		bW = iF
		b4 = a8
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
sX:
	if lN == 0 {
		C = P
		x = A
		w = a8
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	b2 = P
	b3 = A
	bW = iF
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sO:
	if lN == 42 {
		jv = a8
		jw = iF
		goto S
	}
	b2 = P
	b3 = A
	bW = iF
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sH:
	if uint32(jt) <= 10 {
		goto sY
	}
	if jt == 13 {
		fO = a8
		fK = iG
		goto E
	}
	b2 = P
	b3 = A
	bW = iG
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sY:
	if jt == 10 {
		goto sZ
	}
	if jt == 0 {
		C = P
		x = A
		w = a8
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	b2 = P
	b3 = A
	bW = iG
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sZ:
	fO = a8
	fK = iG
	goto E
sI:
	if jt == 79 {
		goto sJ
	}
	if jt == 42 {
		jv = a8
		jw = iG
		goto S
	}
	b2 = P
	b3 = A
	bW = iG
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
sK:
	if uint32(ju) <= 10 {
		goto s0
	}
	if ju == 13 {
		fO = a8
		fK = iH
		goto E
	}
	b2 = P
	b3 = A
	bW = iH
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
s0:
	if ju == 10 {
		fO = a8
		fK = iH
		goto E
	}
	if ju == 0 {
		C = P
		x = A
		w = a8
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	b2 = P
	b3 = A
	bW = iH
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
fJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = kk
	dK = eU + 6
	if uint32(aW) <= uint32(dK) {
		f = u
		g = k
		goto b
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(kk))))
	if uint32(hr) <= 47 {
		goto s1
	}
	if uint32(hr) <= 94 {
		goto s2
	}
	if uint32(hr) <= 96 {
		goto s3
	}
	if base.I32_extend8_s(hr) <= 122 {
		b2 = P
		b3 = A
		bW = kk
		b4 = a8
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
a9:
	*(*int32)(unsafe.Add(a, _consts[13])) = dK
	*(*int32)(unsafe.Add(a, _consts[1])) = dK
	if uint32(aW) <= uint32(eU+7) {
		f = u
		g = k
		goto b
	}
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if uint32(uP) <= 12 {
		goto s4
	}
	if uP == 13 {
		goto aq
	}
	if uP != 42 {
		goto ap
	}
	goto fF
sL:
	if ju == 77 {
		goto fJ
	}
	if ju == 42 {
		jv = a8
		jw = iH
		goto S
	}
	b2 = P
	b3 = A
	bW = iH
	b4 = a8
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
s5:
	if uint32(lO) <= 42 {
		goto s6
	}
	if lO != 47 {
		goto ap
	}
	uX = dK
	Mv = 91
	goto fA
aq:
	Mi = eU + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Mi
	if uint32(aW) <= uint32(eU+8) {
		f = u
		g = k
		goto b
	}
	qK = Mi
	goto fG
s7:
	switch lO - 10 {
	case 0, 3:
		goto aq
	default:
		goto ap
	}
fK:
	*(*int32)(unsafe.Add(a, _consts[13])) = dK
	*(*int32)(unsafe.Add(a, _consts[1])) = dK
	if uint32(aW) <= uint32(eU+7) {
		f = u
		g = k
		goto b
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if uint32(gs) <= 35 {
		goto s8
	}
	if uint32(gs) <= 47 {
		goto s9
	}
	if uint32(gs) <= 70 {
		goto ta
	}
	Mh = 91
	if gs == 102 {
		eQ = Mh
		iK = dK
		goto a7
	}
	dj = P
	dk = A
	dl = Mh
	dm = dK
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = aC
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
s1:
	if uint32(hr) <= 12 {
		goto tb
	}
	if hr == 13 {
		goto fK
	}
	if hr != 42 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = dK
	*(*int32)(unsafe.Add(a, _consts[1])) = dK
	if uint32(aW) <= uint32(eU+7) {
		f = u
		g = k
		goto b
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if 13 < uint32(lO) {
		goto s5
	}
	if 9 < uint32(lO) {
		goto s7
	}
	if lO == 0 {
		it = A
		iu = dK
		iv = k
		iw = B
		goto P
	}
	goto ap
tb:
	if hr == 10 {
		goto fK
	}
	if hr == 0 {
		lY = A
		lZ = kk
		l2 = k
		l3 = B
		goto Z
	}
	goto a9
s2:
	if uint32(hr) < 58 {
		b2 = P
		b3 = A
		bW = kk
		b4 = a8
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
	if uint32((hr-65)&255) < 26 {
		b2 = P
		b3 = A
		bW = kk
		b4 = a8
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
	goto a9
s3:
	if hr == 95 {
		b2 = P
		b3 = A
		bW = kk
		b4 = a8
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
	goto a9
s4:
	switch uP {
	case 0:
		it = A
		iu = dK
		iv = k
		iw = B
		goto P
	default:
		goto ap
	case 10:
		goto aq
	}
s8:
	if uint32(gs) <= 12 {
		goto tc
	}
	if uint32(gs) <= 31 {
		goto td
	}
	if gs == 35 {
		a8 = 91
		uO = dK
		goto sp
	}
	if gs == 32 {
		goto aq
	}
fL:
	dj = P
	dk = A
	dl = 91
	dm = dK
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = aC
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
tc:
	if gs == 0 {
		it = A
		iu = dK
		iv = k
		iw = B
		goto P
	}
	if uint32((gs-9)&255) < 2 {
		goto aq
	}
	goto fL
td:
	if gs == 13 {
		goto aq
	}
	goto fL
s9:
	A1 = 91
	if gs == 47 {
		iJ = A1
		uQ = dK
		goto fB
	}
	if gs == 42 {
		km = A1
		kn = dK
		ko = dK
		goto X
	}
	dj = P
	dk = A
	dl = A1
	dm = dK
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = dK
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
ta:
	Mg = 91
	if gs == 70 {
		eQ = Mg
		iK = dK
		goto a7
	}
	dj = P
	dk = A
	dl = Mg
	dm = dK
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = aC
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
s6:
	if lO == 42 {
		goto fF
	}
	goto ap
fH:
	Ml = eU + 8
	*(*int32)(unsafe.Add(a, _consts[1])) = Ml
	if uint32(aW) <= uint32(eU+9) {
		f = u
		g = k
		goto b
	}
	qK = Ml
	goto fG
sC:
	if qJ == 10 {
		goto fH
	}
	Mj = 91
	if qJ != 0 {
		b2 = P
		b3 = A
		bW = qI
		b4 = Mj
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
	BO = P
	BP = A
	BQ = Mj
	BR = k
	BS = B
	goto bt
sB:
	lP = n1
	kl = 91
	iI = qK
	goto fC
sh:
	if uS == 0 {
		C = P
		x = A
		w = eQ
		D = Q
		y = k
		E = R
		F = gt
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	if uS == 42 {
		km = eQ
		kn = lQ
		ko = lQ
		goto X
	}
	dj = P
	dk = A
	dl = eQ
	dm = lQ
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = lQ
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
sg:
	if uU == 0 {
		C = P
		x = A
		w = iJ
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	if uU == 42 {
		km = iJ
		kn = jx
		ko = jx
		goto X
	}
	dj = P
	dk = A
	dl = iJ
	dm = jx
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = jx
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
sb:
	dj = P
	dk = A
	dl = eQ
	dm = gt
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = gt
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
sc:
	if uV == 0 {
		C = P
		x = A
		w = eQ
		D = Q
		y = k
		E = R
		F = gt
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	if uV == 42 {
		km = eQ
		kn = ie
		ko = ie
		goto X
	}
	dj = P
	dk = A
	dl = eQ
	dm = ie
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = ie
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
te:
	*(*int32)(unsafe.Add(a, _consts[13])) = en
	*(*int32)(unsafe.Add(a, _consts[1])) = en
	if uint32(n3) <= uint32(iK+6) {
		f = u
		g = k
		goto b
	}
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if uint32(uW) <= 42 {
		goto tf
	}
	Ms = 91
	if uW == 47 {
		fP = P
		fQ = A
		fR = Ms
		fS = en
		fT = u
		fU = Q
		fV = az
		fW = k
		fX = R
		fY = en
		gm = Z
		fZ = S
		f0 = T
		f1 = B
		f2 = U
		f3 = V
		f4 = W
		f5 = X
		f6 = Y
		goto D
	}
	dj = P
	dk = A
	dl = Ms
	dm = en
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = en
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
aL:
	*(*int32)(unsafe.Add(a, _consts[13])) = en
	*(*int32)(unsafe.Add(a, _consts[1])) = en
	if uint32(n3) <= uint32(iK+6) {
		f = u
		g = k
		goto b
	}
	Mp = 91
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if Mq == 42 {
		km = Mp
		kn = qM
		ko = en
		goto X
	}
	if Mq != 0 {
		dj = P
		dk = A
		dl = Mp
		dm = en
		dn = u
		do = Q
		dp = az
		dq = k
		dr = R
		ds = en
		dB = Z
		dt = S
		du = T
		dv = B
		dw = U
		dx = V
		dy = W
		dz = X
		dA = Y
		goto r
	}
	it = A
	iu = en
	iv = k
	iw = B
	goto P
tg:
	if uint32((iL-48)&255) < 10 {
		dj = P
		dk = A
		dl = eQ
		dm = ig
		dn = u
		do = Q
		dp = az
		dq = k
		dr = R
		ds = en
		dB = Z
		dt = S
		du = T
		dv = B
		dw = U
		dx = V
		dy = W
		dz = X
		dA = Y
		goto r
	}
	qM = ig
	goto aL
sd:
	if 42 < uint32(iL) {
		goto tg
	}
	if iL == 42 {
		goto te
	}
	if iL == 0 {
		lY = A
		lZ = ig
		l2 = k
		l3 = B
		goto Z
	}
	qM = ie
	goto aL
se:
	if uint32(iL) < 91 {
		goto th
	}
	if iL != 95 {
		qM = ig
		goto aL
	}
	dj = P
	dk = A
	dl = eQ
	dm = ig
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = en
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
th:
	dj = P
	dk = A
	dl = eQ
	dm = ig
	dn = u
	do = Q
	dp = az
	dq = k
	dr = R
	ds = en
	dB = Z
	dt = S
	du = T
	dv = B
	dw = U
	dx = V
	dy = W
	dz = X
	dA = Y
	goto r
tf:
	Mr = 91
	if uW == 42 {
		km = Mr
		kn = ie
		ko = en
		goto X
	}
	if uW != 0 {
		dj = P
		dk = A
		dl = Mr
		dm = en
		dn = u
		do = Q
		dp = az
		dq = k
		dr = R
		ds = en
		dB = Z
		dt = S
		du = T
		dv = B
		dw = U
		dx = V
		dy = W
		dz = X
		dA = Y
		goto r
	}
	it = A
	iu = en
	iv = k
	iw = B
	goto P
ti:
	AZ = 1
	nX = iM
	goto fz
r8:
	if uint32(lR) <= 9 {
		goto tj
	}
	switch lR - 10 {
	case 0, 3:
		goto ti
	default:
		b2 = P
		b3 = A
		bW = iM
		b4 = kj
		bX = u
		b5 = Q
		b6 = az
		bY = aW
		bZ = k
		b7 = R
		b8 = aC
		ch = Z
		b9 = S
		ca = T
		cb = B
		cc = U
		cd = V
		ce = W
		cf = X
		cg = Y
		goto m
	}
tj:
	if lR == 0 {
		C = P
		x = A
		w = kj
		D = Q
		y = k
		E = R
		F = aC
		O = Z
		G = S
		H = T
		z = B
		I = U
		J = V
		K = W
		L = X
		N = Y
		goto e
	}
	b2 = P
	b3 = A
	bW = iM
	b4 = kj
	bX = u
	b5 = Q
	b6 = az
	bY = aW
	bZ = k
	b7 = R
	b8 = aC
	ch = Z
	b9 = S
	ca = T
	cb = B
	cc = U
	cd = V
	ce = W
	cf = X
	cg = Y
	goto m
rJ:
	if uint32(lT) <= 9 {
		goto tk
	}
	switch lT - 10 {
	case 0, 3:
		fP = bK
		fQ = be
		fR = cH
		fS = lS
		fT = bG
		fU = bL
		fV = cm
		fW = a7
		fX = cR
		fY = bM
		gm = bU
		fZ = bN
		f0 = bO
		f1 = bf
		f2 = bP
		f3 = bQ
		f4 = bR
		f5 = bS
		f6 = bT
		goto D
	default:
		cY = bK
		cZ = be
		c0 = cH
		df = lS
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = cR
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
tk:
	if lT == 0 {
		C = bK
		x = be
		w = cH
		D = bL
		y = a7
		E = cR
		F = bM
		O = bU
		G = bN
		H = bO
		z = bf
		I = bP
		J = bQ
		K = bR
		L = bS
		N = bT
		goto e
	}
	cY = bK
	cZ = be
	c0 = cH
	df = lS
	cX = bG
	c1 = bL
	dg = cm
	cV = a7
	c2 = cR
	c3 = bM
	de = bU
	c4 = bN
	c5 = bO
	c6 = bf
	c7 = bP
	c8 = bQ
	c9 = bR
	da = bS
	db = bT
	goto q
rK:
	if lT != 82 {
		cY = bK
		cZ = be
		c0 = cH
		df = lS
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = cR
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
	goto rL
rM:
	if uint32(lU) <= 9 {
		goto tl
	}
	switch lU - 10 {
	case 0, 3:
		fP = bK
		fQ = be
		fR = cH
		fS = kp
		fT = bG
		fU = bL
		fV = cm
		fW = a7
		fX = cR
		fY = bM
		gm = bU
		fZ = bN
		f0 = bO
		f1 = bf
		f2 = bP
		f3 = bQ
		f4 = bR
		f5 = bS
		f6 = bT
		goto D
	default:
		cY = bK
		cZ = be
		c0 = cH
		df = kp
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = cR
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
tl:
	if lU == 0 {
		C = bK
		x = be
		w = cH
		D = bL
		y = a7
		E = cR
		F = bM
		O = bU
		G = bN
		H = bO
		z = bf
		I = bP
		J = bQ
		K = bR
		L = bS
		N = bT
		goto e
	}
	cY = bK
	cZ = be
	c0 = cH
	df = kp
	cX = bG
	c1 = bL
	dg = cm
	cV = a7
	c2 = cR
	c3 = bM
	de = bU
	c4 = bN
	c5 = bO
	c6 = bf
	c7 = bP
	c8 = bQ
	c9 = bR
	da = bS
	db = bT
	goto q
fx:
	*(*int32)(unsafe.Add(a, _consts[1])) = jy
	kq = ic + 5
	if uint32(hq) <= uint32(kq) {
		f = bG
		g = a7
		goto b
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	if uint32(lV) <= 13 {
		goto tm
	}
	if uint32(lV) <= 77 {
		goto tn
	}
	if lV != 109 {
		cY = bK
		cZ = be
		c0 = cH
		df = jy
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = cR
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
to:
	*(*int32)(unsafe.Add(a, _consts[1])) = kq
	di = ic + 6
	if uint32(hq) <= uint32(di) {
		f = bG
		g = a7
		goto b
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(kq))))
	if uint32(hs) <= 57 {
		goto tp
	}
	if uint32(hs) <= 95 {
		goto tq
	}
	if uint32(hs-123) < 5 {
		goto aM
	}
	if hs != 96 {
		cY = bK
		cZ = be
		c0 = cH
		df = kq
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = di
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[13])) = di
	*(*int32)(unsafe.Add(a, _consts[1])) = di
	aoF = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aoF+32) <= uint32(ic+7) {
		f = bG
		g = a7
		goto b
	}
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if uint32(A5) <= 10 {
		goto tr
	}
	MA = 91
	if A5 != 13 {
		cY = bK
		cZ = be
		c0 = MA
		df = di
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = di
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
	fP = bK
	fQ = be
	fR = MA
	fS = di
	fT = bG
	fU = bL
	fV = cm
	fW = a7
	fX = di
	fY = bM
	gm = bU
	fZ = bN
	f0 = bO
	f1 = bf
	f2 = bP
	f3 = bQ
	f4 = bR
	f5 = bS
	f6 = bT
	goto D
rN:
	if lU == 79 {
		goto fx
	}
	cY = bK
	cZ = be
	c0 = cH
	df = kp
	cX = bG
	c1 = bL
	dg = cm
	cV = a7
	c2 = cR
	c3 = bM
	de = bU
	c4 = bN
	c5 = bO
	c6 = bf
	c7 = bP
	c8 = bQ
	c9 = bR
	da = bS
	db = bT
	goto q
tm:
	if uint32(lV) <= 9 {
		goto ts
	}
	switch lV - 10 {
	case 0, 3:
		fP = bK
		fQ = be
		fR = cH
		fS = jy
		fT = bG
		fU = bL
		fV = cm
		fW = a7
		fX = cR
		fY = bM
		gm = bU
		fZ = bN
		f0 = bO
		f1 = bf
		f2 = bP
		f3 = bQ
		f4 = bR
		f5 = bS
		f6 = bT
		goto D
	default:
		cY = bK
		cZ = be
		c0 = cH
		df = jy
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = cR
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
ts:
	if lV == 0 {
		C = bK
		x = be
		w = cH
		D = bL
		y = a7
		E = cR
		F = bM
		O = bU
		G = bN
		H = bO
		z = bf
		I = bP
		J = bQ
		K = bR
		L = bS
		N = bT
		goto e
	}
	cY = bK
	cZ = be
	c0 = cH
	df = jy
	cX = bG
	c1 = bL
	dg = cm
	cV = a7
	c2 = cR
	c3 = bM
	de = bU
	c4 = bN
	c5 = bO
	c6 = bf
	c7 = bP
	c8 = bQ
	c9 = bR
	da = bS
	db = bT
	goto q
tn:
	if lV != 77 {
		cY = bK
		cZ = be
		c0 = cH
		df = jy
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = cR
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
	goto to
fM:
	*(*int32)(unsafe.Add(a, _consts[13])) = di
	*(*int32)(unsafe.Add(a, _consts[1])) = di
	if uint32(hq) <= uint32(ic+11) {
		f = bG
		g = a7
		goto b
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if uint32(kr) <= 34 {
		goto tt
	}
	if uint32(kr) <= 69 {
		goto tu
	}
	if kr&223 == 70 {
		ku = bK
		ht = be
		kv = 91
		kw = bL
		hu = a7
		eE = di
		kx = bM
		lx = bU
		ky = bN
		kz = bO
		hv = bf
		kA = bP
		kB = bQ
		kC = bR
		kD = bS
		kE = bT
		goto fp
	}
fN:
	it = be
	iu = di
	iv = a7
	iw = bf
	goto P
tp:
	if uint32(hs) <= 10 {
		goto tv
	}
	if hs == 13 {
		goto fM
	}
	if 48 <= uint32(hs) {
		cY = bK
		cZ = be
		c0 = cH
		df = kq
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = di
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
	goto aM
tv:
	if hs == 10 {
		goto fM
	}
	if hs != 0 {
		goto aM
	}
	lY = be
	lZ = kq
	l2 = a7
	l3 = bf
	goto Z
tw:
	if hs == 95 {
		cY = bK
		cZ = be
		c0 = cH
		df = kq
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = di
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	}
	goto aM
tq:
	if uint32(hs) < 65 {
		goto aM
	}
	if 91 <= uint32(hs) {
		goto tw
	}
	cY = bK
	cZ = be
	c0 = cH
	df = kq
	cX = bG
	c1 = bL
	dg = cm
	cV = a7
	c2 = di
	c3 = bM
	de = bU
	c4 = bN
	c5 = bO
	c6 = bf
	c7 = bP
	c8 = bQ
	c9 = bR
	da = bS
	db = bT
	goto q
tr:
	Mz = 91
	switch A5 {
	case 0:
		it = be
		iu = di
		iv = a7
		iw = bf
		goto P
	default:
		cY = bK
		cZ = be
		c0 = Mz
		df = di
		cX = bG
		c1 = bL
		dg = cm
		cV = a7
		c2 = di
		c3 = bM
		de = bU
		c4 = bN
		c5 = bO
		c6 = bf
		c7 = bP
		c8 = bQ
		c9 = bR
		da = bS
		db = bT
		goto q
	case 10:
		fP = bK
		fQ = be
		fR = Mz
		fS = di
		fT = bG
		fU = bL
		fV = cm
		fW = a7
		fX = di
		fY = bM
		gm = bU
		fZ = bN
		f0 = bO
		f1 = bf
		f2 = bP
		f3 = bQ
		f4 = bR
		f5 = bS
		f6 = bT
		goto D
	}
tt:
	if uint32(kr) <= 12 {
		goto tx
	}
	switch kr - 13 {
	case 0, 19:
		fP = bK
		fQ = be
		fR = 91
		fS = di
		fT = bG
		fU = bL
		fV = cm
		fW = a7
		fX = di
		fY = bM
		gm = bU
		fZ = bN
		f0 = bO
		f1 = bf
		f2 = bP
		f3 = bQ
		f4 = bR
		f5 = bS
		f6 = bT
		goto D
	default:
		it = be
		iu = di
		iv = a7
		iw = bf
		goto P
	}
tx:
	if 2 <= uint32((kr-9)&255) {
		goto fN
	}
	fP = bK
	fQ = be
	fR = 91
	fS = di
	fT = bG
	fU = bL
	fV = cm
	fW = a7
	fX = di
	fY = bM
	gm = bU
	fZ = bN
	f0 = bO
	f1 = bf
	f2 = bP
	f3 = bQ
	f4 = bR
	f5 = bS
	f6 = bT
	goto D
tu:
	MB = 91
	if kr == 35 {
		nJ = bK
		nK = be
		nL = MB
		nM = bG
		nN = bL
		uI = cm
		uJ = hq
		ki = a7
		jp = di
		nO = bM
		pF = bU
		nP = bN
		nQ = bO
		nR = bf
		nS = bP
		nT = bQ
		nU = bR
		nV = bS
		nW = bT
		goto rD
	}
	if kr != 47 {
		goto fN
	}
	aoG = *(*int32)(unsafe.Add(a, _consts[4]))
	MV = bK
	MW = be
	MX = MB
	MY = jy
	MZ = bG
	M0 = bL
	M1 = aoG
	M2 = a7
	M3 = di
	M4 = bM
	ajk = bU
	M5 = bN
	M6 = bO
	M7 = bf
	M8 = bP
	M9 = bQ
	Na = bR
	Nb = bS
	Nc = bT
	goto fq
mc:
	switch lW - 13 {
	case 0, 19:
		goto md
	default:
		C = hd
		x = he
		w = hf
		D = hg
		y = fN
		E = ks
		F = hh
		O = h1
		G = hi
		H = hj
		z = hk
		I = hl
		J = hm
		K = hn
		L = ho
		N = hp
		goto e
	}
rB:
	switch A7 {
	case 0:
		C = cY
		x = cZ
		w = c0
		D = c1
		y = cV
		E = c2
		F = c3
		O = de
		G = c4
		H = c5
		z = c6
		I = c7
		J = c8
		K = c9
		L = da
		N = db
		goto e
	default:
		goto rC
	case 10:
		fP = cY
		fQ = cZ
		fR = c0
		fS = n4
		fT = cX
		fU = c1
		fV = dg
		fW = cV
		fX = c2
		fY = c3
		gm = de
		fZ = c4
		f0 = c5
		f1 = c6
		f2 = c7
		f3 = c8
		f4 = c9
		f5 = da
		f6 = db
		goto D
	}
fO:
	A8 = 1
	A9 = n6
	goto fs
rx:
	MO = qO + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = MO
	aoJ = *(*int32)(unsafe.Add(a, _consts[4]))
	MP = aoJ + 32
	if uint32(MP) <= uint32(qO+2) {
		f = n5
		g = kt
		goto b
	}
	n6 = MO
ty:
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(n6))))
	if 42 < uint32(vd) {
		goto tz
	}
	if vd == 42 {
		goto tA
	}
	if vd == 0 {
		C = u0
		x = u1
		w = u2
		D = u3
		y = kt
		E = u4
		F = qO
		O = zm
		G = u5
		H = u6
		z = u7
		I = u8
		J = u9
		K = va
		L = vb
		N = vc
		goto e
	}
	goto fO
tz:
	if vd == 47 {
		fP = u0
		fQ = u1
		fR = u2
		fS = n6
		fT = n5
		fU = u3
		fV = ML
		fW = kt
		fX = u4
		fY = qO
		gm = zm
		fZ = u5
		f0 = u6
		f1 = u7
		f2 = u8
		f3 = u9
		f4 = va
		f5 = vb
		f6 = vc
		goto D
	}
	goto fO
tA:
	MQ = n6 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = MQ
	if uint32(MP) <= uint32(n6+2) {
		f = n5
		g = kt
		goto b
	}
	n6 = MQ
	goto ty
rz:
	MU = n7 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = MU
	if uint32(MS) <= uint32(n7+2) {
		f = n5
		g = kt
		goto b
	}
	n7 = MU
	goto ry
rv:
	if base.I32_extend8_s(lX) <= 122 {
		C = ku
		x = ht
		w = kv
		D = kw
		y = hu
		E = eE
		F = kx
		O = lx
		G = ky
		H = kz
		z = hv
		I = kA
		J = kB
		K = kC
		L = kD
		N = kE
		goto e
	}
	lY = ht
	lZ = eE + 4
	l2 = hu
	l3 = hv
	goto Z
tB:
	if uint32((lX-65)&255) < 26 {
		C = ku
		x = ht
		w = kv
		D = kw
		y = hu
		E = eE
		F = kx
		O = lx
		G = ky
		H = kz
		z = hv
		I = kA
		J = kB
		K = kC
		L = kD
		N = kE
		goto e
	}
	lY = ht
	lZ = eE + 4
	l2 = hu
	l3 = hv
	goto Z
ru:
	if 57 < uint32(lX) {
		goto tB
	}
	if 48 <= uint32(lX) {
		C = ku
		x = ht
		w = kv
		D = kw
		y = hu
		E = eE
		F = kx
		O = lx
		G = ky
		H = kz
		z = hv
		I = kA
		J = kB
		K = kC
		L = kD
		N = kE
		goto e
	}
	lY = ht
	lZ = eE + 4
	l2 = hu
	l3 = hv
	goto Z
tC:
	if uint32(kF) <= 96 {
		goto tD
	}
	if base.I32_extend8_s(kF) < 123 {
		e2 = iN
		e3 = n8
		goto z
	}
	s7 = h
	s8 = iN
	s9 = c
	ta = e
	goto az
tE:
	if uint32(kF) < 91 {
		aq = iN
		ar = n8
		goto f
	}
	if kF != 92 {
		s7 = h
		s8 = iN
		s9 = c
		ta = e
		goto az
	}
	aB = 66
	aT = iN
	aE = n8
	goto h
fP:
	NN = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = NN
	*(*int32)(unsafe.Add(a, _consts[1])) = NN
	NO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if NO&223 != 85 {
		d = NO
		goto a
	}
	NP = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = NP
	*(*int32)(unsafe.Add(a, _consts[1])) = NP
	NQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if NQ&223 != 82 {
		d = NQ
		goto a
	}
	NR = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = NR
	*(*int32)(unsafe.Add(a, _consts[1])) = NR
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if vi&223 != 78 {
		d = vi
		goto a
	}
	qT = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = qT
	*(*int32)(unsafe.Add(a, _consts[1])) = qT
	NS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aoS = int32(*(*int8)(unsafe.Add(a, uint32(NS)+uint32(_consts[15]))))
	if aoS < 0 {
		aq = qT
		ar = vi
		goto f
	}
	if NS != 92 {
		adg = h
		adh = qT
		adi = c
		adj = e
		goto dm
	}
	aB = 56
	aT = qT
	aE = vi
	goto h
fQ:
	NG = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = NG
	*(*int32)(unsafe.Add(a, _consts[1])) = NG
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if NH&223 != 85 {
		d = NH
		goto a
	}
	NI = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = NI
	*(*int32)(unsafe.Add(a, _consts[1])) = NI
	NJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if NJ&223 != 73 {
		d = NJ
		goto a
	}
	NK = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = NK
	*(*int32)(unsafe.Add(a, _consts[1])) = NK
	NL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if NL&223 != 82 {
		d = NL
		goto a
	}
	NM = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = NM
	*(*int32)(unsafe.Add(a, _consts[1])) = NM
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if n8&223 != 69 {
		d = n8
		goto a
	}
	iN = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = iN
	*(*int32)(unsafe.Add(a, _consts[1])) = iN
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if 92 < uint32(kF) {
		goto tC
	}
	if 64 < uint32(kF) {
		goto tE
	}
	if uint32((kF-48)&255) < 10 {
		e2 = iN
		e3 = n8
		goto z
	}
	s7 = h
	s8 = iN
	s9 = c
	ta = e
	goto az
l3:
	switch ih - 113 {
	case 0:
		goto fQ
	default:
		d = ih
		goto a
	case 3:
		goto fP
	}
l2:
	if uint32(ih) <= 80 {
		goto tF
	}
	switch ih - 81 {
	case 0:
		goto fQ
	default:
		d = ih
		goto a
	case 3:
		goto fP
	}
tF:
	if ih == 65 {
		goto l4
	}
	d = ih
	goto a
tD:
	if kF != 95 {
		s7 = h
		s8 = iN
		s9 = c
		ta = e
		goto az
	}
	NT = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = NT
	*(*int32)(unsafe.Add(a, _consts[1])) = NT
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if NU&223 != 79 {
		d = NU
		goto a
	}
	NV = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = NV
	*(*int32)(unsafe.Add(a, _consts[1])) = NV
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if NW&223 != 78 {
		d = NW
		goto a
	}
	NX = b + 10
	*(*int32)(unsafe.Add(a, _consts[13])) = NX
	*(*int32)(unsafe.Add(a, _consts[1])) = NX
	NY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if NY&223 != 67 {
		d = NY
		goto a
	}
	NZ = b + 11
	*(*int32)(unsafe.Add(a, _consts[13])) = NZ
	*(*int32)(unsafe.Add(a, _consts[1])) = NZ
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if vj&223 != 69 {
		d = vj
		goto a
	}
	qU = b + 12
	*(*int32)(unsafe.Add(a, _consts[13])) = qU
	*(*int32)(unsafe.Add(a, _consts[1])) = qU
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aoT = int32(*(*int8)(unsafe.Add(a, uint32(N0)+uint32(_consts[15]))))
	if aoT < 0 {
		aq = qU
		ar = vj
		goto f
	}
	if N0 != 92 {
		afP = h
		afQ = qU
		afR = c
		afS = e
		goto cP
	}
	aB = 90
	aT = qU
	aE = vj
	goto h
lP:
	ao1 = int32(*(*uint8)(unsafe.Add(a, uint32(qY)+4)))
	if ao1&64 != 0 {
		goto fR
	}
	ao2 = *(*int32)(unsafe.Add(a, uint32(qY)))
	Ok = ao2 - 1
	*(*int32)(unsafe.Add(a, uint32(qY))) = Ok
	if Ok != 0 {
		goto fR
	}
	Fn9438(m, qY)
	a = m.M
	ao3 = m.ExcPending
	if ao3 != 0 {
		goto c
	}
fR:
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	goto lQ
lR:
	Ol = 25640724
	ao5 = Fn11747(m, Ol)
	a = m.M
	ao6 = *(*int32)(unsafe.Add(a, uint32(ao5)))
	*(*int32)(unsafe.Add(a, _consts[3])) = ao6
	Fn11748(m, Ol)
	a = m.M
	goto lS
lT:
	On = 412
	goto lU
lV:
	Oo = On
	goto lW
lN:
	if uint32(vn) < 61 {
		ek = b
		es = Ba
		et = c
		eu = e
		goto x
	}
	Op = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Op
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Op
	if vn == 62 {
		goto tG
	}
	Oq = 363
tH:
	o = Oq
	p = c
	q = e
	goto d
tG:
	Oq = 408
	goto tH
aY:
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	o = 403
	p = c
	q = e
	goto d
lF:
	if uint32(n9) < 65 {
		goto aY
	}
	if uint32(n9) < 91 {
		goto ej
	}
	if n9 == 95 {
		goto ej
	}
	goto aY
tI:
	f = aZ
	g = c
	goto b
T:
	Bd = iP + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Bd
	*(*int32)(unsafe.Add(a, _consts[1])) = Bd
	OC = iP + 2
	if uint32(OC) < uint32(aV) {
		Oz = iP
		iO = Bd
		l4 = OC
		goto lG
	}
	goto tI
bX:
	OB = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[1])) = OB
	pc = l
	pd = h
	pe = OB
	pf = c
	pg = e
	goto ae
tJ:
	OA = qZ - 96
	if 31 < uint32(OA) {
		goto tK
	}
	if int32(1)<<(uint(OA)%32)&-134217727 == 0 {
		iP = l4
		goto T
	}
	goto bX
tL:
	if qZ == 95 {
		iP = l4
		goto T
	}
	goto bX
lH:
	if uint32(kG) <= 64 {
		goto tM
	}
	if uint32(kG) <= 90 {
		goto tN
	}
	if kG != 92 {
		pc = l
		pd = h
		pe = iO
		pf = c
		pg = e
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = l4
	if uint32(aV) <= uint32(Oz+3) {
		f = aZ
		g = c
		goto b
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if 95 < uint32(qZ) {
		goto tJ
	}
	if uint32(qZ) < 65 {
		goto bX
	}
	if 91 <= uint32(qZ) {
		goto tL
	}
	iP = l4
	goto T
tM:
	if uint32((kG-48)&255) < 10 {
		iP = iO
		goto T
	}
	pc = l
	pd = h
	pe = iO
	pf = c
	pg = e
	goto ae
tN:
	iP = iO
	goto T
lI:
	if kG == 95 {
		iP = iO
		goto T
	}
	pc = l
	pd = h
	pe = iO
	pf = c
	pg = e
	goto ae
tK:
	iP = l4
	goto T
fS:
	OL = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = OL
	*(*int32)(unsafe.Add(a, _consts[1])) = OL
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if vp&223 != 69 {
		d = vp
		goto a
	}
	q1 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = q1
	*(*int32)(unsafe.Add(a, _consts[1])) = q1
	OM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	apg = int32(*(*int8)(unsafe.Add(a, uint32(OM)+uint32(_consts[15]))))
	if apg < 0 {
		aq = q1
		ar = vp
		goto f
	}
	if OM != 92 {
		ah0 = h
		ah1 = q1
		ah2 = c
		ah3 = e
		goto cr
	}
	aB = 23
	aT = q1
	aE = vp
	goto h
lB:
	if kH != 115 {
		d = kH
		goto a
	}
	goto fS
lA:
	switch kH - 78 {
	case 0:
		goto lC
	default:
		d = kH
		goto a
	case 5:
		goto fS
	}
fT:
	OU = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = OU
	*(*int32)(unsafe.Add(a, _consts[1])) = OU
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(ii) <= 89 {
		goto tO
	}
	if 97 < uint32(ii) {
		goto tP
	}
	if ii != 97 {
		d = ii
		goto a
	}
tQ:
	OV = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = OV
	*(*int32)(unsafe.Add(a, _consts[1])) = OV
	OW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if OW&223 != 73 {
		d = OW
		goto a
	}
	OX = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = OX
	*(*int32)(unsafe.Add(a, _consts[1])) = OX
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if vr&223 != 84 {
		d = vr
		goto a
	}
	q3 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = q3
	*(*int32)(unsafe.Add(a, _consts[1])) = q3
	OY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	api = int32(*(*int8)(unsafe.Add(a, uint32(OY)+uint32(_consts[15]))))
	if api < 0 {
		aq = q3
		ar = vr
		goto f
	}
	if OY != 92 {
		acN = h
		acO = q3
		acP = c
		acQ = e
		goto ds
	}
	aB = 47
	aT = q3
	aE = vr
	goto h
lx:
	if kI != 114 {
		d = kI
		goto a
	}
	goto fT
lw:
	switch kI - 72 {
	case 0:
		goto ly
	default:
		d = kI
		goto a
	case 10:
		goto fT
	}
fU:
	q4 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = q4
	*(*int32)(unsafe.Add(a, _consts[1])) = q4
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	apj = int32(*(*int8)(unsafe.Add(a, uint32(OZ)+uint32(_consts[15]))))
	if apj < 0 {
		aq = q4
		ar = ii
		goto f
	}
	if OZ != 92 {
		ahV = h
		ahW = q4
		ahX = c
		ahY = e
		goto cs
	}
	aB = 22
	aT = q4
	aE = ii
	goto h
tP:
	if ii != 121 {
		d = ii
		goto a
	}
	goto fU
tO:
	if ii == 65 {
		goto tQ
	}
	if ii == 89 {
		goto fU
	}
	d = ii
	goto a
fV:
	O9 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = O9
	*(*int32)(unsafe.Add(a, _consts[1])) = O9
	Pa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Pa&223 != 73 {
		d = Pa
		goto a
	}
	Pb = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Pb
	*(*int32)(unsafe.Add(a, _consts[1])) = Pb
	Pc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Pc&223 != 84 {
		d = Pc
		goto a
	}
	Pd = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Pd
	*(*int32)(unsafe.Add(a, _consts[1])) = Pd
	Pe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Pe&223 != 67 {
		d = Pe
		goto a
	}
	Pf = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Pf
	*(*int32)(unsafe.Add(a, _consts[1])) = Pf
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if vt&223 != 72 {
		d = vt
		goto a
	}
	q6 = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = q6
	*(*int32)(unsafe.Add(a, _consts[1])) = q6
	Pg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	apl = int32(*(*int8)(unsafe.Add(a, uint32(Pg)+uint32(_consts[15]))))
	if apl < 0 {
		aq = q6
		ar = vt
		goto f
	}
	if Pg != 92 {
		adq = h
		adr = q6
		ads = c
		adt = e
		goto dk
	}
	aB = 58
	aT = q6
	aE = vt
	goto h
lt:
	if kJ != 119 {
		d = kJ
		goto a
	}
	goto fV
ls:
	switch kJ - 84 {
	case 0:
		goto lu
	default:
		d = kJ
		goto a
	case 3:
		goto fV
	}
tR:
	if Bf != 40 {
		ae4 = h
		DE = b
		ae5 = jA
		ae6 = c
		ae7 = e
		goto c0
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	vA = 80
	apy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if apy&223 != 83 {
		a2 = l
		a3 = h
		a4 = vA
		a1 = jA
		a5 = c
		a6 = e
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 11
	apz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if apz&223 != 69 {
		a2 = l
		a3 = h
		a4 = vA
		a1 = jA
		a5 = c
		a6 = e
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	apA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if apA&223 != 84 {
		a2 = l
		a3 = h
		a4 = vA
		a1 = jA
		a5 = c
		a6 = e
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 13
	apB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if apB != 41 {
		a2 = l
		a3 = h
		a4 = vA
		a1 = jA
		a5 = c
		a6 = e
		goto j
	}
	PL = 14
	*(*int32)(unsafe.Add(a, _consts[1])) = b + PL
	as = h
	at = b
	au = PL
	av = 328
	aw = c
	ax = e
	goto g
tS:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	vz = 65
	apu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if apu&223 != 83 {
		a2 = l
		a3 = h
		a4 = vz
		a1 = jB
		a5 = c
		a6 = e
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 9
	apv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if apv&223 != 69 {
		a2 = l
		a3 = h
		a4 = vz
		a1 = jB
		a5 = c
		a6 = e
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	apw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if apw&223 != 84 {
		a2 = l
		a3 = h
		a4 = vz
		a1 = jB
		a5 = c
		a6 = e
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 11
	apx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if apx != 41 {
		a2 = l
		a3 = h
		a4 = vz
		a1 = jB
		a5 = c
		a6 = e
		goto j
	}
	PK = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + PK
	as = h
	at = b
	au = PK
	av = 327
	aw = c
	ax = e
	goto g
tT:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 7
	vy = 55
	apq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if apq&223 != 83 {
		a2 = l
		a3 = h
		a4 = vy
		a1 = jz
		a5 = c
		a6 = e
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	apr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if apr&223 != 69 {
		a2 = l
		a3 = h
		a4 = vy
		a1 = jz
		a5 = c
		a6 = e
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 9
	aps = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aps&223 != 84 {
		a2 = l
		a3 = h
		a4 = vy
		a1 = jz
		a5 = c
		a6 = e
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	apt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if apt != 41 {
		a2 = l
		a3 = h
		a4 = vy
		a1 = jz
		a5 = c
		a6 = e
		goto j
	}
	PJ = 11
	*(*int32)(unsafe.Add(a, _consts[1])) = b + PJ
	as = h
	at = b
	au = PJ
	av = 329
	aw = c
	ax = e
	goto g
tU:
	if Bg == 40 {
		goto tS
	}
	adX = h
	DC = b
	adY = jB
	adZ = c
	ad0 = e
	goto de
tV:
	if Be == 40 {
		goto tT
	}
	adc = h
	DB = b
	add = jz
	ade = c
	adf = e
	goto dn
ei:
	PE = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = PE
	*(*int32)(unsafe.Add(a, _consts[1])) = PE
	PF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if PF&223 != 65 {
		d = PF
		goto a
	}
	PG = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = PG
	*(*int32)(unsafe.Add(a, _consts[1])) = PG
	PH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if PH&223 != 84 {
		d = PH
		goto a
	}
	PI = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = PI
	*(*int32)(unsafe.Add(a, _consts[1])) = PI
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if vx&223 != 69 {
		d = vx
		goto a
	}
	jB = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = jB
	*(*int32)(unsafe.Add(a, _consts[1])) = jB
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	app = int32(*(*int8)(unsafe.Add(a, uint32(Bg)+uint32(_consts[15]))))
	if app < 0 {
		aq = jB
		ar = vx
		goto f
	}
	if Bg != 92 {
		goto tU
	}
	aB = 65
	aT = jB
	aE = vx
	goto h
tW:
	if kM != 118 {
		d = kM
		goto a
	}
	goto ei
fW:
	Pt = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Pt
	*(*int32)(unsafe.Add(a, _consts[1])) = Pt
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Pu&223 != 84 {
		d = Pu
		goto a
	}
	Pv = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Pv
	*(*int32)(unsafe.Add(a, _consts[1])) = Pv
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Pw&223 != 69 {
		d = Pw
		goto a
	}
	Px = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Px
	*(*int32)(unsafe.Add(a, _consts[1])) = Px
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Py&223 != 67 {
		d = Py
		goto a
	}
	Pz = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Pz
	*(*int32)(unsafe.Add(a, _consts[1])) = Pz
	PA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if PA&223 != 84 {
		d = PA
		goto a
	}
	PB = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = PB
	*(*int32)(unsafe.Add(a, _consts[1])) = PB
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if PC&223 != 69 {
		d = PC
		goto a
	}
	PD = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = PD
	*(*int32)(unsafe.Add(a, _consts[1])) = PD
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if vw&223 != 68 {
		d = vw
		goto a
	}
	jA = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = jA
	*(*int32)(unsafe.Add(a, _consts[1])) = jA
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	apo = int32(*(*int8)(unsafe.Add(a, uint32(Bf)+uint32(_consts[15]))))
	if apo < 0 {
		aq = jA
		ar = vw
		goto f
	}
	if Bf != 92 {
		goto tR
	}
	aB = 80
	aT = jA
	aE = vw
	goto h
lo:
	if kL != 111 {
		d = kL
		goto a
	}
	goto fW
eh:
	Pr = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Pr
	*(*int32)(unsafe.Add(a, _consts[1])) = Pr
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if vv&223 != 84 {
		d = vv
		goto a
	}
	q7 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = q7
	*(*int32)(unsafe.Add(a, _consts[1])) = q7
	Ps = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	apn = int32(*(*int8)(unsafe.Add(a, uint32(Ps)+uint32(_consts[15]))))
	if apn < 0 {
		aq = q7
		ar = vv
		goto f
	}
	if Ps != 92 {
		acD = h
		acE = q7
		acF = c
		acG = e
		goto du
	}
	aB = 45
	aT = q7
	aE = vv
	goto h
lq:
	if 110 < uint32(kM) {
		goto tW
	}
	if kM != 110 {
		d = kM
		goto a
	}
	goto eh
fX:
	Pk = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Pk
	*(*int32)(unsafe.Add(a, _consts[1])) = Pk
	Pl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Pl&223 != 66 {
		d = Pl
		goto a
	}
	Pm = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Pm
	*(*int32)(unsafe.Add(a, _consts[1])) = Pm
	Pn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Pn&223 != 76 {
		d = Pn
		goto a
	}
	Po = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Po
	*(*int32)(unsafe.Add(a, _consts[1])) = Po
	Pp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Pp&223 != 73 {
		d = Pp
		goto a
	}
	Pq = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Pq
	*(*int32)(unsafe.Add(a, _consts[1])) = Pq
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if vu&223 != 67 {
		d = vu
		goto a
	}
	jz = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = jz
	*(*int32)(unsafe.Add(a, _consts[1])) = jz
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	apm = int32(*(*int8)(unsafe.Add(a, uint32(Be)+uint32(_consts[15]))))
	if apm < 0 {
		aq = jz
		ar = vu
		goto f
	}
	if Be != 92 {
		goto tV
	}
	aB = 55
	aT = jz
	aE = vu
	goto h
ll:
	if kK != 117 {
		d = kK
		goto a
	}
	goto fX
lk:
	switch kK - 82 {
	case 0:
		goto lm
	default:
		d = kK
		goto a
	case 3:
		goto fX
	}
ln:
	switch kL - 73 {
	case 0:
		goto lp
	default:
		d = kL
		goto a
	case 6:
		goto fW
	}
fY:
	P3 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = P3
	*(*int32)(unsafe.Add(a, _consts[1])) = P3
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if vD&223 != 87 {
		d = vD
		goto a
	}
	ra = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = ra
	*(*int32)(unsafe.Add(a, _consts[1])) = ra
	P4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	apD = int32(*(*int8)(unsafe.Add(a, uint32(P4)+uint32(_consts[15]))))
	if apD < 0 {
		aq = ra
		ar = vD
		goto f
	}
	if P4 != 92 {
		ahQ = h
		ahR = ra
		ahS = c
		ahT = e
		goto ct
	}
	aB = 21
	aT = ra
	aE = vD
	goto h
lc:
	if kN != 101 {
		d = kN
		goto a
	}
	goto fY
lb:
	switch kN - 65 {
	case 0:
		goto ld
	default:
		d = kN
		goto a
	case 4:
		goto fY
	}
lf:
	if uint32(q9) < 65 {
		a2 = l
		a3 = h
		a4 = vB
		a1 = l5
		a5 = c
		a6 = e
		goto j
	}
	if uint32(q9) < 91 {
		goto bu
	}
	if q9 != 95 {
		a2 = l
		a3 = h
		a4 = vB
		a1 = l5
		a5 = c
		a6 = e
		goto j
	}
	goto bu
lh:
	if uint32(kO) <= 64 {
		goto tX
	}
	if uint32(kO) <= 90 {
		goto bv
	}
	if kO == 92 {
		vB = 88
		l5 = jC
		goto le
	}
	tb = l
	tc = h
	td = jC
	te = c
	tf = e
	goto ay
tX:
	if uint32((kO-48)&255) < 10 {
		goto bv
	}
	tb = l
	tc = h
	td = jC
	te = c
	tf = e
	goto ay
li:
	if kO == 95 {
		goto bv
	}
	tb = l
	tc = h
	td = jC
	te = c
	tf = e
	goto ay
fZ:
	rh = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = rh
	*(*int32)(unsafe.Add(a, _consts[1])) = rh
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	apK = int32(*(*int8)(unsafe.Add(a, uint32(Rf)+uint32(_consts[15]))))
	if apK < 0 {
		aq = rh
		ar = f7
		goto f
	}
	if Rf != 92 {
		agj = h
		agk = rh
		agl = c
		agm = e
		goto cI
	}
	aB = 11
	aT = rh
	aE = f7
	goto h
eg:
	Q9 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Q9
	*(*int32)(unsafe.Add(a, _consts[1])) = Q9
	Ra = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Ra&223 != 83 {
		d = Ra
		goto a
	}
	Rb = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Rb
	*(*int32)(unsafe.Add(a, _consts[1])) = Rb
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Rc&223 != 69 {
		d = Rc
		goto a
	}
	Rd = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Rd
	*(*int32)(unsafe.Add(a, _consts[1])) = Rd
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if vJ&223 != 84 {
		d = vJ
		goto a
	}
	rg = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = rg
	*(*int32)(unsafe.Add(a, _consts[1])) = rg
	Re = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	apJ = int32(*(*int8)(unsafe.Add(a, uint32(Re)+uint32(_consts[15]))))
	if apJ < 0 {
		aq = rg
		ar = vJ
		goto f
	}
	if Re != 92 {
		act = h
		acu = rg
		acv = c
		acw = e
		goto dw
	}
	aB = 43
	aT = rg
	aE = vJ
	goto h
f0:
	QO = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = QO
	*(*int32)(unsafe.Add(a, _consts[1])) = QO
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if QP&223 != 84 {
		d = QP
		goto a
	}
	QQ = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = QQ
	*(*int32)(unsafe.Add(a, _consts[1])) = QQ
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uint32(kQ) <= 69 {
		goto tY
	}
	if 97 < uint32(kQ) {
		goto tZ
	}
	if kQ != 97 {
		d = kQ
		goto a
	}
t0:
	QR = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = QR
	*(*int32)(unsafe.Add(a, _consts[1])) = QR
	QS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if QS&223 != 78 {
		d = QS
		goto a
	}
	QT = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = QT
	*(*int32)(unsafe.Add(a, _consts[1])) = QT
	QU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if QU&223 != 67 {
		d = QU
		goto a
	}
	QV = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = QV
	*(*int32)(unsafe.Add(a, _consts[1])) = QV
	QW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if QW&223 != 69 {
		d = QW
		goto a
	}
	QX = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = QX
	*(*int32)(unsafe.Add(a, _consts[1])) = QX
	QY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if QY&223 != 79 {
		d = QY
		goto a
	}
	QZ = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = QZ
	*(*int32)(unsafe.Add(a, _consts[1])) = QZ
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if vH&223 != 70 {
		d = vH
		goto a
	}
	re = b + 10
	*(*int32)(unsafe.Add(a, _consts[13])) = re
	*(*int32)(unsafe.Add(a, _consts[1])) = re
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	apH = int32(*(*int8)(unsafe.Add(a, uint32(Q0)+uint32(_consts[15]))))
	if apH < 0 {
		aq = re
		ar = vH
		goto f
	}
	if Q0 != 92 {
		afx = h
		afy = re
		afz = c
		afA = e
		goto cU
	}
	aB = 86
	aT = re
	aE = vH
	goto h
t1:
	if uint32(kP) <= 96 {
		goto t2
	}
	if base.I32_extend8_s(kP) < 123 {
		e2 = iQ
		e3 = oa
		goto z
	}
	s3 = h
	s4 = iQ
	s5 = c
	s6 = e
	goto aA
t3:
	if uint32(kP) < 91 {
		aq = iQ
		ar = oa
		goto f
	}
	if kP != 92 {
		s3 = h
		s4 = iQ
		s5 = c
		s6 = e
		goto aA
	}
	aB = 64
	aT = iQ
	aE = oa
	goto h
f1:
	Qq = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Qq
	*(*int32)(unsafe.Add(a, _consts[1])) = Qq
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Qr&223 != 80 {
		d = Qr
		goto a
	}
	Qs = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Qs
	*(*int32)(unsafe.Add(a, _consts[1])) = Qs
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Qt&223 != 76 {
		d = Qt
		goto a
	}
	Qu = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Qu
	*(*int32)(unsafe.Add(a, _consts[1])) = Qu
	Qv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Qv&223 != 69 {
		d = Qv
		goto a
	}
	Qw = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Qw
	*(*int32)(unsafe.Add(a, _consts[1])) = Qw
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Qx&223 != 77 {
		d = Qx
		goto a
	}
	Qy = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Qy
	*(*int32)(unsafe.Add(a, _consts[1])) = Qy
	Qz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Qz&223 != 69 {
		d = Qz
		goto a
	}
	QA = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = QA
	*(*int32)(unsafe.Add(a, _consts[1])) = QA
	QB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if QB&223 != 78 {
		d = QB
		goto a
	}
	QC = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = QC
	*(*int32)(unsafe.Add(a, _consts[1])) = QC
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if QD&223 != 84 {
		d = QD
		goto a
	}
	QE = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = QE
	*(*int32)(unsafe.Add(a, _consts[1])) = QE
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if vF&223 != 83 {
		d = vF
		goto a
	}
	rc = b + 10
	*(*int32)(unsafe.Add(a, _consts[13])) = rc
	*(*int32)(unsafe.Add(a, _consts[1])) = rc
	QF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	apF = int32(*(*int8)(unsafe.Add(a, uint32(QF)+uint32(_consts[15]))))
	if apF < 0 {
		aq = rc
		ar = vF
		goto f
	}
	if QF != 92 {
		afs = h
		aft = rc
		afu = c
		afv = e
		goto cV
	}
	aB = 85
	aT = rc
	aE = vF
	goto h
ef:
	P6 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = P6
	*(*int32)(unsafe.Add(a, _consts[1])) = P6
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(gE) <= 84 {
		goto t4
	}
	if 114 < uint32(gE) {
		goto t5
	}
	if gE != 99 {
		d = gE
		goto a
	}
t6:
	P7 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = P7
	*(*int32)(unsafe.Add(a, _consts[1])) = P7
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if P8&223 != 76 {
		d = P8
		goto a
	}
	P9 = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = P9
	*(*int32)(unsafe.Add(a, _consts[1])) = P9
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Qa&223 != 85 {
		d = Qa
		goto a
	}
	Qb = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Qb
	*(*int32)(unsafe.Add(a, _consts[1])) = Qb
	Qc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Qc&223 != 68 {
		d = Qc
		goto a
	}
	Qd = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Qd
	*(*int32)(unsafe.Add(a, _consts[1])) = Qd
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if oa&223 != 69 {
		d = oa
		goto a
	}
	iQ = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = iQ
	*(*int32)(unsafe.Add(a, _consts[1])) = iQ
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if 92 < uint32(kP) {
		goto t1
	}
	if 64 < uint32(kP) {
		goto t3
	}
	if uint32((kP-48)&255) < 10 {
		e2 = iQ
		e3 = oa
		goto z
	}
	s3 = h
	s4 = iQ
	s5 = c
	s6 = e
	goto aA
k8:
	if uint32(f7) <= 76 {
		goto t7
	}
	if f7 == 77 {
		goto f1
	}
	if uint32(f7) < 79 {
		goto ef
	}
	if f7 != 83 {
		d = f7
		goto a
	}
	goto eg
t7:
	if f7 != 70 {
		d = f7
		goto a
	}
	goto fZ
k9:
	switch f7 - 102 {
	case 0:
		goto fZ
	default:
		d = f7
		goto a
	case 7:
		goto f1
	}
f2:
	Qe = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Qe
	*(*int32)(unsafe.Add(a, _consts[1])) = Qe
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Qf&223 != 69 {
		d = Qf
		goto a
	}
	Qg = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Qg
	*(*int32)(unsafe.Add(a, _consts[1])) = Qg
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Qh&223 != 82 {
		d = Qh
		goto a
	}
	Qi = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Qi
	*(*int32)(unsafe.Add(a, _consts[1])) = Qi
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Qj&223 != 70 {
		d = Qj
		goto a
	}
	Qk = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Qk
	*(*int32)(unsafe.Add(a, _consts[1])) = Qk
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Ql&223 != 65 {
		d = Ql
		goto a
	}
	Qm = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = Qm
	*(*int32)(unsafe.Add(a, _consts[1])) = Qm
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Qn&223 != 67 {
		d = Qn
		goto a
	}
	Qo = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = Qo
	*(*int32)(unsafe.Add(a, _consts[1])) = Qo
	vE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if vE&223 != 69 {
		d = vE
		goto a
	}
	rb = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = rb
	*(*int32)(unsafe.Add(a, _consts[1])) = rb
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	apE = int32(*(*int8)(unsafe.Add(a, uint32(Qp)+uint32(_consts[15]))))
	if apE < 0 {
		aq = rb
		ar = vE
		goto f
	}
	if Qp != 92 {
		aeV = h
		aeW = rb
		aeX = c
		aeY = e
		goto c2
	}
	aB = 78
	aT = rb
	aE = vE
	goto h
t5:
	if gE == 115 {
		goto f0
	}
	if 117 <= uint32(gE) {
		d = gE
		goto a
	}
	goto f2
t4:
	if uint32(gE) <= 67 {
		goto t8
	}
	if uint32(gE) < 83 {
		d = gE
		goto a
	}
	if gE == 84 {
		goto f2
	}
	goto f0
t8:
	if gE == 67 {
		goto t6
	}
	d = gE
	goto a
t2:
	if kP != 95 {
		s3 = h
		s4 = iQ
		s5 = c
		s6 = e
		goto aA
	}
	QG = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = QG
	*(*int32)(unsafe.Add(a, _consts[1])) = QG
	QH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if QH&223 != 79 {
		d = QH
		goto a
	}
	QI = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = QI
	*(*int32)(unsafe.Add(a, _consts[1])) = QI
	QJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if QJ&223 != 78 {
		d = QJ
		goto a
	}
	QK = b + 10
	*(*int32)(unsafe.Add(a, _consts[13])) = QK
	*(*int32)(unsafe.Add(a, _consts[1])) = QK
	QL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if QL&223 != 67 {
		d = QL
		goto a
	}
	QM = b + 11
	*(*int32)(unsafe.Add(a, _consts[13])) = QM
	*(*int32)(unsafe.Add(a, _consts[1])) = QM
	vG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if vG&223 != 69 {
		d = vG
		goto a
	}
	rd = b + 12
	*(*int32)(unsafe.Add(a, _consts[13])) = rd
	*(*int32)(unsafe.Add(a, _consts[1])) = rd
	QN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	apG = int32(*(*int8)(unsafe.Add(a, uint32(QN)+uint32(_consts[15]))))
	if apG < 0 {
		aq = rd
		ar = vG
		goto f
	}
	if QN != 92 {
		afK = h
		afL = rd
		afM = c
		afN = e
		goto cQ
	}
	aB = 89
	aT = rd
	aE = vG
	goto h
f3:
	Q1 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Q1
	*(*int32)(unsafe.Add(a, _consts[1])) = Q1
	Q2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Q2&223 != 65 {
		d = Q2
		goto a
	}
	Q3 = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Q3
	*(*int32)(unsafe.Add(a, _consts[1])) = Q3
	Q4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Q4&223 != 68 {
		d = Q4
		goto a
	}
	Q5 = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = Q5
	*(*int32)(unsafe.Add(a, _consts[1])) = Q5
	Q6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Q6&223 != 79 {
		d = Q6
		goto a
	}
	Q7 = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = Q7
	*(*int32)(unsafe.Add(a, _consts[1])) = Q7
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if vI&223 != 70 {
		d = vI
		goto a
	}
	rf = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = rf
	*(*int32)(unsafe.Add(a, _consts[1])) = rf
	Q8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	apI = int32(*(*int8)(unsafe.Add(a, uint32(Q8)+uint32(_consts[15]))))
	if apI < 0 {
		aq = rf
		ar = vI
		goto f
	}
	if Q8 != 92 {
		aeQ = h
		aeR = rf
		aeS = c
		aeT = e
		goto c3
	}
	aB = 77
	aT = rf
	aE = vI
	goto h
tZ:
	if kQ != 101 {
		d = kQ
		goto a
	}
	goto f3
tY:
	switch kQ - 65 {
	case 0:
		goto t0
	default:
		d = kQ
		goto a
	case 4:
		goto f3
	}
k6:
	if Ro != 92 {
		ac7 = h
		ac8 = ri
		ac9 = c
		ada = e
		goto do
	}
	aB = 54
	aT = ri
	aE = vK
	goto h
f4:
	Rp = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Rp
	*(*int32)(unsafe.Add(a, _consts[1])) = Rp
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Rq&223 != 84 {
		d = Rq
		goto a
	}
	Rr = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Rr
	*(*int32)(unsafe.Add(a, _consts[1])) = Rr
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if vL&223 != 79 {
		d = vL
		goto a
	}
	rj = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = rj
	*(*int32)(unsafe.Add(a, _consts[1])) = rj
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	apM = int32(*(*int8)(unsafe.Add(a, uint32(Rs)+uint32(_consts[15]))))
	if apM < 0 {
		aq = rj
		ar = vL
		goto f
	}
	if Rs != 92 {
		abD = h
		abE = rj
		abF = c
		abG = e
		goto dG
	}
	aB = 32
	aT = rj
	aE = vL
	goto h
k4:
	if kR != 111 {
		d = kR
		goto a
	}
	goto f4
k3:
	switch kR - 76 {
	case 0:
		goto k5
	default:
		d = kR
		goto a
	case 3:
		goto f4
	}
f5:
	RO = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = RO
	*(*int32)(unsafe.Add(a, _consts[1])) = RO
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if RP&223 != 78 {
		d = RP
		goto a
	}
	RQ = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = RQ
	*(*int32)(unsafe.Add(a, _consts[1])) = RQ
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if RR&223 != 65 {
		d = RR
		goto a
	}
	RS = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = RS
	*(*int32)(unsafe.Add(a, _consts[1])) = RS
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kT&223 != 76 {
		d = kT
		goto a
	}
	gG = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = gG
	*(*int32)(unsafe.Add(a, _consts[1])) = gG
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if uint32(hx) <= 92 {
		goto t9
	}
	if uint32(hx) <= 107 {
		goto ua
	}
	if hx == 108 {
		goto f6
	}
	if base.I32_extend8_s(hx) < 123 {
		e2 = gG
		e3 = kT
		goto z
	}
	o1 = h
	o2 = gG
	o3 = c
	o4 = e
	goto ag
ee:
	RC = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = RC
	*(*int32)(unsafe.Add(a, _consts[1])) = RC
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if RD&223 != 78 {
		d = RD
		goto a
	}
	RE = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = RE
	*(*int32)(unsafe.Add(a, _consts[1])) = RE
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if RF&223 != 67 {
		d = RF
		goto a
	}
	RG = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = RG
	*(*int32)(unsafe.Add(a, _consts[1])) = RG
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if RH&223 != 84 {
		d = RH
		goto a
	}
	RI = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = RI
	*(*int32)(unsafe.Add(a, _consts[1])) = RI
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if RJ&223 != 73 {
		d = RJ
		goto a
	}
	RK = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = RK
	*(*int32)(unsafe.Add(a, _consts[1])) = RK
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if RL&223 != 79 {
		d = RL
		goto a
	}
	RM = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = RM
	*(*int32)(unsafe.Add(a, _consts[1])) = RM
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if vN&223 != 78 {
		d = vN
		goto a
	}
	rm = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = rm
	*(*int32)(unsafe.Add(a, _consts[1])) = rm
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	apP = int32(*(*int8)(unsafe.Add(a, uint32(RN)+uint32(_consts[15]))))
	if apP < 0 {
		aq = rm
		ar = vN
		goto f
	}
	if RN != 92 {
		aer = h
		aes = rm
		aet = c
		aeu = e
		goto c8
	}
	aB = 72
	aT = rm
	aE = vN
	goto h
ed:
	Rv = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Rv
	*(*int32)(unsafe.Add(a, _consts[1])) = Rv
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if kS&223 != 82 {
		d = kS
		goto a
	}
	gF = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = gF
	*(*int32)(unsafe.Add(a, _consts[1])) = gF
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(hw) <= 92 {
		goto ub
	}
	if uint32(hw) <= 100 {
		goto uc
	}
	if hw == 101 {
		goto f7
	}
	if base.I32_extend8_s(hw) < 123 {
		e2 = gF
		e3 = kS
		goto z
	}
	pm = h
	pn = gF
	po = c
	pp = e
	goto ad
f8:
	rk = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = rk
	*(*int32)(unsafe.Add(a, _consts[1])) = rk
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	apN = int32(*(*int8)(unsafe.Add(a, uint32(Ru)+uint32(_consts[15]))))
	if apN < 0 {
		aq = rk
		ar = f8
		goto f
	}
	if Ru != 92 {
		age = h
		agf = rk
		agg = c
		agh = e
		goto cJ
	}
	aB = 10
	aT = rk
	aE = f8
	goto h
k0:
	if uint32(f8) <= 77 {
		goto ud
	}
	if f8 == 78 {
		goto f8
	}
	if uint32(f8) < 80 {
		goto ed
	}
	if f8 != 85 {
		d = f8
		goto a
	}
	goto ee
ud:
	if f8 != 73 {
		d = f8
		goto a
	}
	goto f5
k1:
	switch f8 - 105 {
	case 0:
		goto f5
	default:
		d = f8
		goto a
	case 5:
		goto f8
	}
f7:
	Rw = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Rw
	*(*int32)(unsafe.Add(a, _consts[1])) = Rw
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Rx&223 != 65 {
		d = Rx
		goto a
	}
	Ry = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Ry
	*(*int32)(unsafe.Add(a, _consts[1])) = Ry
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Rz&223 != 67 {
		d = Rz
		goto a
	}
	RA = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = RA
	*(*int32)(unsafe.Add(a, _consts[1])) = RA
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if vM&223 != 72 {
		d = vM
		goto a
	}
	rl = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = rl
	*(*int32)(unsafe.Add(a, _consts[1])) = rl
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	apO = int32(*(*int8)(unsafe.Add(a, uint32(RB)+uint32(_consts[15]))))
	if apO < 0 {
		aq = rl
		ar = vM
		goto f
	}
	if RB != 92 {
		adR = h
		adS = rl
		adT = c
		adU = e
		goto df
	}
	aB = 63
	aT = rl
	aE = vM
	goto h
ub:
	if uint32(hw) <= 68 {
		goto ue
	}
	if hw == 69 {
		goto f7
	}
	if uint32(hw) < 91 {
		aq = gF
		ar = kS
		goto f
	}
	if hw != 92 {
		pm = h
		pn = gF
		po = c
		pp = e
		goto ad
	}
	aB = 20
	aT = gF
	aE = kS
	goto h
ue:
	if uint32(hw) < 48 {
		pm = h
		pn = gF
		po = c
		pp = e
		goto ad
	}
	if uint32((hw-65)&255) < 249 {
		e2 = gF
		e3 = kS
		goto z
	}
	pm = h
	pn = gF
	po = c
	pp = e
	goto ad
uc:
	if hw == 95 {
		aq = gF
		ar = kS
		goto f
	}
	if 96 < uint32(hw) {
		e2 = gF
		e3 = kS
		goto z
	}
	pm = h
	pn = gF
	po = c
	pp = e
	goto ad
f6:
	RT = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = RT
	*(*int32)(unsafe.Add(a, _consts[1])) = RT
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if vO&223 != 89 {
		d = vO
		goto a
	}
	rn = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = rn
	*(*int32)(unsafe.Add(a, _consts[1])) = rn
	RU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	apQ = int32(*(*int8)(unsafe.Add(a, uint32(RU)+uint32(_consts[15]))))
	if apQ < 0 {
		aq = rn
		ar = vO
		goto f
	}
	if RU != 92 {
		adM = h
		adN = rn
		adO = c
		adP = e
		goto dg
	}
	aB = 62
	aT = rn
	aE = vO
	goto h
t9:
	if uint32(hx) <= 75 {
		goto uf
	}
	if hx == 76 {
		goto f6
	}
	if uint32(hx) < 91 {
		aq = gG
		ar = kT
		goto f
	}
	if hx != 92 {
		o1 = h
		o2 = gG
		o3 = c
		o4 = e
		goto ag
	}
	aB = 42
	aT = gG
	aE = kT
	goto h
uf:
	if uint32(hx) < 48 {
		o1 = h
		o2 = gG
		o3 = c
		o4 = e
		goto ag
	}
	if uint32((hx-65)&255) < 249 {
		e2 = gG
		e3 = kT
		goto z
	}
	o1 = h
	o2 = gG
	o3 = c
	o4 = e
	goto ag
ua:
	if hx == 95 {
		aq = gG
		ar = kT
		goto f
	}
	if 96 < uint32(hx) {
		e2 = gG
		e3 = kT
		goto z
	}
	o1 = h
	o2 = gG
	o3 = c
	o4 = e
	goto ag
bY:
	dC = l
	cT = h
	v0 = Bl
	f9 = Bk
	gJ = Bj
	ij = aZ
	ga = hz
	iR = b1
	cI = c
	gb = eM
	gc = eN
	gn = ev
	gd = ci
	ge = cj
	cU = e
	gf = fH
	gg = eD
	gh = em
	gi = ck
	gj = ew
bZ:
	switch v0 {
	case 0:
		goto ug
	case 1:
		goto uh
	default:
	}
	v1 = gJ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = v1
	if uint32(iR+32) <= uint32(gJ+2) {
		f = ij
		g = cI
		goto b
	}
	aqg = int32(*(*uint8)(unsafe.Add(a, uint32(v1))))
	switch aqg - 42 {
	case 0:
		cn = dC
		co = cT
		cp = v1
		cq = f9
		cr = gJ
		cs = ij
		ct = ga
		cu = iR
		cv = cI
		cw = gb
		cx = gc
		cG = gn
		cy = gd
		cz = ge
		cA = cU
		cB = gf
		cC = gg
		cD = gh
		cE = gi
		cF = gj
		goto n
	default:
		C = dC
		x = cT
		w = f9
		D = ga
		y = cI
		E = gb
		F = gc
		O = gn
		G = gd
		H = ge
		z = cU
		I = gf
		J = gg
		K = gh
		L = gi
		N = gj
		goto e
	case 5:
		aF = dC
		aG = cT
		aX = v1
		aH = f9
		aD = ij
		aI = ga
		aY = iR
		aA = cI
		aJ = gb
		aK = gc
		aU = gn
		aL = gd
		aM = ge
		aN = cU
		aO = gf
		aP = gg
		aQ = gh
		aR = gi
		aS = gj
		goto i
	}
f9:
	Bk = Tc
	Bl = 0
	goto bY
ui:
	Bk = Su
	Bl = 1
	goto bY
ga:
	S6 = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = S6
	*(*int32)(unsafe.Add(a, _consts[1])) = S6
	S7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if S7&223 != 65 {
		d = S7
		goto a
	}
	S8 = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = S8
	*(*int32)(unsafe.Add(a, _consts[1])) = S8
	S9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if S9&223 != 67 {
		d = S9
		goto a
	}
	Ta = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = Ta
	*(*int32)(unsafe.Add(a, _consts[1])) = Ta
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if vZ&223 != 72 {
		d = vZ
		goto a
	}
	ry = b + 10
	*(*int32)(unsafe.Add(a, _consts[13])) = ry
	*(*int32)(unsafe.Add(a, _consts[1])) = ry
	Tb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ap1 = int32(*(*int8)(unsafe.Add(a, uint32(Tb)+uint32(_consts[15]))))
	if ap1 < 0 {
		aq = ry
		ar = vZ
		goto f
	}
	if Tb != 92 {
		afn = h
		afo = ry
		afp = c
		afq = e
		goto cW
	}
	aB = 84
	aT = ry
	aE = vZ
	goto h
uj:
	if uint32(hA) <= 100 {
		goto uk
	}
	if hA == 101 {
		goto ga
	}
	if base.I32_extend8_s(hA) < 123 {
		e2 = gI
		e3 = kX
		goto z
	}
	o5 = h
	o6 = gI
	o7 = c
	o8 = e
	goto af
ul:
	if hA == 69 {
		goto ga
	}
	if uint32(hA) < 91 {
		aq = gI
		ar = kX
		goto f
	}
	if hA != 92 {
		o5 = h
		o6 = gI
		o7 = c
		o8 = e
		goto af
	}
	aB = 52
	aT = gI
	aE = kX
	goto h
gb:
	S4 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = S4
	*(*int32)(unsafe.Add(a, _consts[1])) = S4
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if vY&223 != 70 {
		d = vY
		goto a
	}
	rx = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = rx
	*(*int32)(unsafe.Add(a, _consts[1])) = rx
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ap0 = int32(*(*int8)(unsafe.Add(a, uint32(S5)+uint32(_consts[15]))))
	if ap0 < 0 {
		aq = rx
		ar = vY
		goto f
	}
	if S5 != 92 {
		ac2 = h
		DA = b
		ac3 = rx
		ac4 = c
		ac5 = e
		goto dp
	}
	aB = 51
	aT = rx
	aE = vY
	goto h
um:
	if hz != 47 {
		d = hz
		goto a
	}
	Bk = 4
	Bl = 2
	goto bY
un:
	SW = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = SW
	*(*int32)(unsafe.Add(a, _consts[1])) = SW
	SX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if SX&223 != 72 {
		d = SX
		goto a
	}
	SY = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = SY
	*(*int32)(unsafe.Add(a, _consts[1])) = SY
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if SZ&223 != 73 {
		d = SZ
		goto a
	}
	S0 = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = S0
	*(*int32)(unsafe.Add(a, _consts[1])) = S0
	S1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if S1&223 != 76 {
		d = S1
		goto a
	}
	S2 = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = S2
	*(*int32)(unsafe.Add(a, _consts[1])) = S2
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if vX&223 != 69 {
		d = vX
		goto a
	}
	rw = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = rw
	*(*int32)(unsafe.Add(a, _consts[1])) = rw
	S3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	apZ = int32(*(*int8)(unsafe.Add(a, uint32(S3)+uint32(_consts[15]))))
	if apZ < 0 {
		aq = rw
		ar = vX
		goto f
	}
	if S3 != 92 {
		aem = h
		aen = rw
		aeo = c
		aep = e
		goto c9
	}
	aB = 71
	aT = rw
	aE = vX
	goto h
uo:
	SM = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = SM
	*(*int32)(unsafe.Add(a, _consts[1])) = SM
	SN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if SN&223 != 87 {
		d = SN
		goto a
	}
	SO = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = SO
	*(*int32)(unsafe.Add(a, _consts[1])) = SO
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if SP&223 != 73 {
		d = SP
		goto a
	}
	SQ = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = SQ
	*(*int32)(unsafe.Add(a, _consts[1])) = SQ
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if SR&223 != 84 {
		d = SR
		goto a
	}
	SS = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = SS
	*(*int32)(unsafe.Add(a, _consts[1])) = SS
	ST = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ST&223 != 67 {
		d = ST
		goto a
	}
	SU = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = SU
	*(*int32)(unsafe.Add(a, _consts[1])) = SU
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if vW&223 != 72 {
		d = vW
		goto a
	}
	rv = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = rv
	*(*int32)(unsafe.Add(a, _consts[1])) = rv
	SV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	apY = int32(*(*int8)(unsafe.Add(a, uint32(SV)+uint32(_consts[15]))))
	if apY < 0 {
		aq = rv
		ar = vW
		goto f
	}
	if SV != 92 {
		aeL = h
		aeM = rv
		aeN = c
		aeO = e
		goto c4
	}
	aB = 76
	aT = rv
	aE = vW
	goto h
up:
	SK = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = SK
	*(*int32)(unsafe.Add(a, _consts[1])) = SK
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if vV&223 != 70 {
		d = vV
		goto a
	}
	ru = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = ru
	*(*int32)(unsafe.Add(a, _consts[1])) = ru
	SL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	apX = int32(*(*int8)(unsafe.Add(a, uint32(SL)+uint32(_consts[15]))))
	if apX < 0 {
		aq = ru
		ar = vV
		goto f
	}
	if SL != 92 {
		acn = h
		aco = ru
		acp = c
		acq = e
		goto dx
	}
	aB = 41
	aT = ru
	aE = vV
	goto h
uq:
	SH = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = SH
	*(*int32)(unsafe.Add(a, _consts[1])) = SH
	SI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if SI&223 != 79 {
		d = SI
		goto a
	}
	SJ = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = SJ
	*(*int32)(unsafe.Add(a, _consts[1])) = SJ
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if kX&223 != 82 {
		d = kX
		goto a
	}
	gI = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = gI
	*(*int32)(unsafe.Add(a, _consts[1])) = gI
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if 92 < uint32(hA) {
		goto uj
	}
	if 68 < uint32(hA) {
		goto ul
	}
	if uint32(hA) < 48 {
		o5 = h
		o6 = gI
		o7 = c
		o8 = e
		goto af
	}
	if uint32((hA-65)&255) < 249 {
		e2 = gI
		e3 = kX
		goto z
	}
	o5 = h
	o6 = gI
	o7 = c
	o8 = e
	goto af
ur:
	Sv = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Sv
	*(*int32)(unsafe.Add(a, _consts[1])) = Sv
	Sw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Sw&223 != 69 {
		d = Sw
		goto a
	}
	Sx = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Sx
	*(*int32)(unsafe.Add(a, _consts[1])) = Sx
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Sy&223 != 67 {
		d = Sy
		goto a
	}
	Sz = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Sz
	*(*int32)(unsafe.Add(a, _consts[1])) = Sz
	SA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if SA&223 != 76 {
		d = SA
		goto a
	}
	SB = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = SB
	*(*int32)(unsafe.Add(a, _consts[1])) = SB
	SC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if SC&223 != 65 {
		d = SC
		goto a
	}
	SD = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = SD
	*(*int32)(unsafe.Add(a, _consts[1])) = SD
	SE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if SE&223 != 82 {
		d = SE
		goto a
	}
	SF = b + 9
	*(*int32)(unsafe.Add(a, _consts[13])) = SF
	*(*int32)(unsafe.Add(a, _consts[1])) = SF
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if vU&223 != 69 {
		d = vU
		goto a
	}
	rt = b + 10
	*(*int32)(unsafe.Add(a, _consts[13])) = rt
	*(*int32)(unsafe.Add(a, _consts[1])) = rt
	SG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	apW = int32(*(*int8)(unsafe.Add(a, uint32(SG)+uint32(_consts[15]))))
	if apW < 0 {
		aq = rt
		ar = vU
		goto f
	}
	if SG != 92 {
		afi = h
		afj = rt
		afk = c
		afl = e
		goto cX
	}
	aB = 83
	aT = rt
	aE = vU
	goto h
us:
	if 35 < uint32(hz) {
		goto um
	}
	Su = 4
	switch hz - 32 {
	case 0:
		Tc = Su
		goto f9
	default:
		d = hz
		goto a
	case 3:
		goto ui
	}
gc:
	Tc = 4
	goto f9
ut:
	if hz != 13 {
		d = hz
		goto a
	}
	goto gc
uu:
	if uint32(hy) <= 104 {
		goto uv
	}
	if hy == 105 {
		goto gb
	}
	if base.I32_extend8_s(hy) < 123 {
		e2 = gH
		e3 = kW
		goto z
	}
	oX = h
	oY = gH
	oZ = c
	o0 = e
	goto ah
uw:
	if hy == 73 {
		goto gb
	}
	if uint32(hy) < 91 {
		aq = gH
		ar = kW
		goto f
	}
	if hy != 92 {
		oX = h
		oY = gH
		oZ = c
		o0 = e
		goto ah
	}
	aB = 29
	aT = gH
	aE = kW
	goto h
gd:
	Sm = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Sm
	*(*int32)(unsafe.Add(a, _consts[1])) = Sm
	Sn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Sn&223 != 69 {
		d = Sn
		goto a
	}
	So = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = So
	*(*int32)(unsafe.Add(a, _consts[1])) = So
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Sp&223 != 78 {
		d = Sp
		goto a
	}
	Sq = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Sq
	*(*int32)(unsafe.Add(a, _consts[1])) = Sq
	Sr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Sr&223 != 68 {
		d = Sr
		goto a
	}
	Ss = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Ss
	*(*int32)(unsafe.Add(a, _consts[1])) = Ss
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if vT&223 != 83 {
		d = vT
		goto a
	}
	rs = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = rs
	*(*int32)(unsafe.Add(a, _consts[1])) = rs
	St = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	apV = int32(*(*int8)(unsafe.Add(a, uint32(St)+uint32(_consts[15]))))
	if apV < 0 {
		aq = rs
		ar = vT
		goto f
	}
	if St != 92 {
		adH = h
		adI = rs
		adJ = c
		adK = e
		goto dh
	}
	aB = 61
	aT = rs
	aE = vT
	goto h
ux:
	if kV != 116 {
		d = kV
		goto a
	}
	goto gd
kX:
	Si = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Si
	*(*int32)(unsafe.Add(a, _consts[1])) = Si
	Sj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Sj&223 != 65 {
		d = Sj
		goto a
	}
	Sk = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Sk
	*(*int32)(unsafe.Add(a, _consts[1])) = Sk
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if vS&223 != 76 {
		d = vS
		goto a
	}
	rr = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = rr
	*(*int32)(unsafe.Add(a, _consts[1])) = rr
	Sl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	apU = int32(*(*int8)(unsafe.Add(a, uint32(Sl)+uint32(_consts[15]))))
	if apU < 0 {
		aq = rr
		ar = vS
		goto f
	}
	if Sl != 92 {
		abu = h
		abv = rr
		abw = c
		abx = e
		goto dI
	}
	aB = 30
	aT = rr
	aE = vS
	goto h
ge:
	Sg = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Sg
	*(*int32)(unsafe.Add(a, _consts[1])) = Sg
	Sh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Sh&223 != 77 {
		d = Sh
		goto a
	}
	Bj = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Bj
	*(*int32)(unsafe.Add(a, _consts[1])) = Bj
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 31 < uint32(hz) {
		goto us
	}
	if 10 < uint32(hz) {
		goto ut
	}
	if uint32(hz) < 9 {
		d = hz
		goto a
	}
	goto gc
uy:
	if kU != 117 {
		d = kU
		goto a
	}
	goto ge
kV:
	Sa = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Sa
	*(*int32)(unsafe.Add(a, _consts[1])) = Sa
	Sb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Sb&223 != 80 {
		d = Sb
		goto a
	}
	Sc = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Sc
	*(*int32)(unsafe.Add(a, _consts[1])) = Sc
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Sd&223 != 84 {
		d = Sd
		goto a
	}
	Se = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Se
	*(*int32)(unsafe.Add(a, _consts[1])) = Se
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if vR&223 != 89 {
		d = vR
		goto a
	}
	rq = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = rq
	*(*int32)(unsafe.Add(a, _consts[1])) = rq
	Sf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	apT = int32(*(*int8)(unsafe.Add(a, uint32(Sf)+uint32(_consts[15]))))
	if apT < 0 {
		aq = rq
		ar = vR
		goto f
	}
	if Sf != 92 {
		aci = h
		acj = rq
		ack = c
		acl = e
		goto dy
	}
	aB = 40
	aT = rq
	aE = vR
	goto h
kU:
	R7 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = R7
	*(*int32)(unsafe.Add(a, _consts[1])) = R7
	R8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if R8&223 != 83 {
		d = R8
		goto a
	}
	R9 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = R9
	*(*int32)(unsafe.Add(a, _consts[1])) = R9
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if kW&223 != 69 {
		d = kW
		goto a
	}
	gH = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = gH
	*(*int32)(unsafe.Add(a, _consts[1])) = gH
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 92 < uint32(hy) {
		goto uu
	}
	if 72 < uint32(hy) {
		goto uw
	}
	if uint32(hy) < 48 {
		oX = h
		oY = gH
		oZ = c
		o0 = e
		goto ah
	}
	if uint32((hy-65)&255) < 249 {
		e2 = gH
		e3 = kW
		goto z
	}
	oX = h
	oY = gH
	oZ = c
	o0 = e
	goto ah
kT:
	R3 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = R3
	*(*int32)(unsafe.Add(a, _consts[1])) = R3
	R4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if R4&223 != 72 {
		d = R4
		goto a
	}
	R5 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = R5
	*(*int32)(unsafe.Add(a, _consts[1])) = R5
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if vQ&223 != 79 {
		d = vQ
		goto a
	}
	rp = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = rp
	*(*int32)(unsafe.Add(a, _consts[1])) = rp
	R6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	apS = int32(*(*int8)(unsafe.Add(a, uint32(R6)+uint32(_consts[15]))))
	if apS < 0 {
		aq = rp
		ar = vQ
		goto f
	}
	if R6 != 92 {
		abo = h
		abp = rp
		abq = c
		abr = e
		goto dJ
	}
	aB = 28
	aT = rp
	aE = vQ
	goto h
kY:
	R0 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = R0
	*(*int32)(unsafe.Add(a, _consts[1])) = R0
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(kV) <= 84 {
		goto uz
	}
	if 105 < uint32(kV) {
		goto ux
	}
	if kV != 105 {
		d = kV
		goto a
	}
uA:
	R1 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = R1
	*(*int32)(unsafe.Add(a, _consts[1])) = R1
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if vP&223 != 84 {
		d = vP
		goto a
	}
	ro = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = ro
	*(*int32)(unsafe.Add(a, _consts[1])) = ro
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	apR = int32(*(*int8)(unsafe.Add(a, uint32(R2)+uint32(_consts[15]))))
	if apR < 0 {
		aq = ro
		ar = vP
		goto f
	}
	if R2 != 92 {
		abz = h
		abA = ro
		abB = c
		abC = e
		goto dH
	}
	aB = 31
	aT = ro
	aE = vP
	goto h
kW:
	RX = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = RX
	*(*int32)(unsafe.Add(a, _consts[1])) = RX
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(kU) <= 85 {
		goto uB
	}
	if 100 < uint32(kU) {
		goto uy
	}
	if kU != 100 {
		d = kU
		goto a
	}
uC:
	RY = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = RY
	*(*int32)(unsafe.Add(a, _consts[1])) = RY
	RZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	switch RZ - 68 {
	case 0, 32:
		goto ur
	default:
		d = RZ
		goto a
	case 2, 34:
		goto uq
	case 5, 37:
		goto up
	case 15, 47:
		goto uo
	case 19, 51:
		goto un
	}
uB:
	switch kU - 68 {
	case 0:
		goto uC
	default:
		d = kU
		goto a
	case 17:
		goto ge
	}
uz:
	switch kV - 73 {
	case 0:
		goto uA
	default:
		d = kV
		goto a
	case 11:
		goto gd
	}
uv:
	if hy == 95 {
		aq = gH
		ar = kW
		goto f
	}
	if 96 < uint32(hy) {
		e2 = gH
		e3 = kW
		goto z
	}
	oX = h
	oY = gH
	oZ = c
	o0 = e
	goto ah
uk:
	if hA == 95 {
		aq = gI
		ar = kX
		goto f
	}
	if 96 < uint32(hA) {
		e2 = gI
		e3 = kX
		goto z
	}
	o5 = h
	o6 = gI
	o7 = c
	o8 = e
	goto af
w:
	dC = dY
	cT = dZ
	v0 = 0
	f9 = d0
	gJ = d1
	ij = d2
	ga = d3
	iR = d4
	cI = d5
	gb = d6
	gc = d7
	gn = el
	gd = d8
	ge = d9
	cU = ea
	gf = eb
	gg = ec
	gh = ed
	gi = ee
	gj = ef
	goto bZ
i:
	U2 = aX + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = U2
	aql = *(*int32)(unsafe.Add(a, _consts[4]))
	U3 = aql + 32
	if uint32(U3) <= uint32(aX+2) {
		f = aD
		g = aA
		goto b
	}
	ou = U2
uD:
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(ou))))
	if uint32(BN) <= 10 {
		goto uE
	}
	if BN == 13 {
		dY = aF
		dZ = aG
		d0 = aH
		d1 = ou
		d2 = aD
		d3 = aI
		d4 = aY
		d5 = aA
		d6 = aJ
		d7 = aK
		el = aU
		d8 = aL
		d9 = aM
		ea = aN
		eb = aO
		ec = aP
		ed = aQ
		ee = aR
		ef = aS
		goto w
	}
uF:
	U4 = ou + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = U4
	if uint32(ou+2) < uint32(U3) {
		ou = U4
		goto uD
	}
	f = aD
	g = aA
	goto b
b0:
	ot = BJ
	wq = BM
	wr = BK
b1:
	switch wq {
	case 0:
		goto uG
	case 1:
		goto uH
	default:
	}
	UX = ot + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = UX
	aqk = *(*int32)(unsafe.Add(a, _consts[4]))
	UY = aqk + 32
	if uint32(UY) <= uint32(ot+2) {
		f = my
		g = jU
		goto b
	}
	lb = UX
uI:
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(lb))))
	if 42 < uint32(ws) {
		goto uJ
	}
	if ws == 42 {
		goto uK
	}
	if ws == 0 {
		C = rN
		x = rO
		w = rP
		D = rQ
		y = jU
		E = rR
		F = rS
		O = tT
		G = rT
		H = rU
		z = rV
		I = rW
		J = rX
		K = rY
		L = rZ
		N = r0
		goto e
	}
	wq = 0
	wr = lb
	goto b1
n:
	rN = cn
	rO = co
	BJ = cp
	rP = cq
	BK = cr
	my = cs
	rQ = ct
	BL = cu
	jU = cv
	rR = cw
	rS = cx
	tT = cG
	rT = cy
	rU = cz
	rV = cA
	rW = cB
	rX = cC
	rY = cD
	rZ = cE
	r0 = cF
	BM = 1
	goto b0
uh:
	rA = gJ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = rA
	Bn = iR + 32
	if uint32(Bn) <= uint32(gJ+2) {
		f = ij
		g = cI
		goto b
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(rA))))
	if uint32(v2) <= 12 {
		goto uL
	}
	if v2 == 91 {
		C = dC
		x = cT
		w = f9
		D = ga
		y = cI
		E = gb
		F = gc
		O = gn
		G = gd
		H = ge
		z = cU
		I = gf
		J = gg
		K = gh
		L = gi
		N = gj
		goto e
	}
	if v2 == 13 {
		goto gf
	}
	aF = dC
	aG = cT
	aX = rA
	aH = f9
	aD = ij
	aI = ga
	aY = iR
	aA = cI
	aJ = gb
	aK = gc
	aU = gn
	aL = gd
	aM = ge
	aN = cU
	aO = gf
	aP = gg
	aQ = gh
	aR = gi
	aS = gj
	goto i
ug:
	*(*int32)(unsafe.Add(a, _consts[1])) = gJ + 1
	Bm = *(*int32)(unsafe.Add(a, _consts[4]))
	Td = Bm + 32
	if uint32(Td) <= uint32(gJ+11) {
		f = ij
		g = cI
		goto b
	}
	eF = gJ
uM:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eF+1))))
	if uint32(eV) <= 69 {
		goto uN
	}
	if uint32(eV) <= 96 {
		goto uO
	}
	if 104 < uint32(eV) {
		goto uP
	}
	if eV != 101 {
		fD = cT
		fE = cI
		fF = cU
		goto B
	}
uQ:
	kY = eF + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = kY
	*(*int32)(unsafe.Add(a, _consts[1])) = kY
	ap2 = int32(*(*uint8)(unsafe.Add(a, uint32(kY))))
	if ap2&223 != 88 {
		fD = cT
		fE = cI
		fF = cU
		goto B
	}
	Tf = eF + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Tf
	rz = 53
	ap3 = int32(*(*uint8)(unsafe.Add(a, uint32(Tf))))
	if ap3&223 != 84 {
		a2 = dC
		a3 = cT
		a4 = rz
		a1 = kY
		a5 = cI
		a6 = cU
		goto j
	}
	Tg = eF + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Tg
	ap4 = int32(*(*uint8)(unsafe.Add(a, uint32(Tg))))
	if ap4&223 != 69 {
		a2 = dC
		a3 = cT
		a4 = rz
		a1 = kY
		a5 = cI
		a6 = cU
		goto j
	}
	Th = eF + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Th
	ap5 = int32(*(*uint8)(unsafe.Add(a, uint32(Th))))
	if ap5&223 != 78 {
		a2 = dC
		a3 = cT
		a4 = rz
		a1 = kY
		a5 = cI
		a6 = cU
		goto j
	}
	Ti = 6
	Tj = eF + Ti
	*(*int32)(unsafe.Add(a, _consts[1])) = Tj
	ap6 = int32(*(*uint8)(unsafe.Add(a, uint32(Tj))))
	if ap6&223 != 68 {
		a2 = dC
		a3 = cT
		a4 = rz
		a1 = kY
		a5 = cI
		a6 = cU
		goto j
	}
	Ts = rz
	Tt = kY
	Tu = Ti
uR:
	Tv = eF + Tu + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Tv
	aqf = int32(*(*uint8)(unsafe.Add(a, uint32(Tv))))
	if aqf&223 == 83 {
		sV = dC
		sW = cT
		sX = cI
		sY = cU
		goto aC
	}
	a2 = dC
	a3 = cT
	a4 = Ts
	a1 = Tt
	a5 = cI
	a6 = cU
	goto j
uS:
	f = ij
	g = cI
	goto b
gg:
	*(*int32)(unsafe.Add(a, _consts[1])) = eF + 2
	if uint32(eF+12) < uint32(Td) {
		eF = eF + 1
		goto uM
	}
	goto uS
gh:
	ik = eF + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = ik
	*(*int32)(unsafe.Add(a, _consts[1])) = ik
	ap7 = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	if ap7&223 != 77 {
		fD = cT
		fE = cI
		fF = cU
		goto B
	}
	Tk = eF + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Tk
	kZ = 53
	ap8 = int32(*(*uint8)(unsafe.Add(a, uint32(Tk))))
	if ap8&223 != 80 {
		a2 = dC
		a3 = cT
		a4 = kZ
		a1 = ik
		a5 = cI
		a6 = cU
		goto j
	}
	Tl = eF + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Tl
	ap9 = int32(*(*uint8)(unsafe.Add(a, uint32(Tl))))
	if ap9&223 != 76 {
		a2 = dC
		a3 = cT
		a4 = kZ
		a1 = ik
		a5 = cI
		a6 = cU
		goto j
	}
	Tm = eF + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Tm
	aqa = int32(*(*uint8)(unsafe.Add(a, uint32(Tm))))
	if aqa&223 != 69 {
		a2 = dC
		a3 = cT
		a4 = kZ
		a1 = ik
		a5 = cI
		a6 = cU
		goto j
	}
	Tn = eF + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Tn
	aqb = int32(*(*uint8)(unsafe.Add(a, uint32(Tn))))
	if aqb&223 != 77 {
		a2 = dC
		a3 = cT
		a4 = kZ
		a1 = ik
		a5 = cI
		a6 = cU
		goto j
	}
	To = eF + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = To
	aqc = int32(*(*uint8)(unsafe.Add(a, uint32(To))))
	if aqc&223 != 69 {
		a2 = dC
		a3 = cT
		a4 = kZ
		a1 = ik
		a5 = cI
		a6 = cU
		goto j
	}
	Tp = eF + 8
	*(*int32)(unsafe.Add(a, _consts[1])) = Tp
	aqd = int32(*(*uint8)(unsafe.Add(a, uint32(Tp))))
	if aqd&223 != 78 {
		a2 = dC
		a3 = cT
		a4 = kZ
		a1 = ik
		a5 = cI
		a6 = cU
		goto j
	}
	Tq = 9
	Tr = eF + Tq
	*(*int32)(unsafe.Add(a, _consts[1])) = Tr
	aqe = int32(*(*uint8)(unsafe.Add(a, uint32(Tr))))
	if aqe&223 != 84 {
		a2 = dC
		a3 = cT
		a4 = kZ
		a1 = ik
		a5 = cI
		a6 = cU
		goto j
	}
	Ts = kZ
	Tt = ik
	Tu = Tq
	goto uR
uT:
	v0 = 2
	gJ = Te
	iR = Bm
	goto bZ
uP:
	if eV == 105 {
		goto gh
	}
	if 122 < base.I32_extend8_s(eV) {
		C = dC
		x = cT
		w = f9
		D = ga
		y = cI
		E = gb
		F = gc
		O = gn
		G = gd
		H = ge
		z = cU
		I = gf
		J = gg
		K = gh
		L = gi
		N = gj
		goto e
	}
	fD = cT
	fE = cI
	fF = cU
	goto B
uN:
	if uint32(eV) <= 32 {
		goto uU
	}
	Te = eF + 1
	if uint32(eV) <= 46 {
		goto uV
	}
	if eV == 47 {
		goto uT
	}
	if uint32(eV) < 65 {
		C = dC
		x = cT
		w = f9
		D = ga
		y = cI
		E = gb
		F = gc
		O = gn
		G = gd
		H = ge
		z = cU
		I = gf
		J = gg
		K = gh
		L = gi
		N = gj
		goto e
	}
	if eV == 69 {
		goto uQ
	}
	fD = cT
	fE = cI
	fF = cU
	goto B
uU:
	if uint32(eV) <= 12 {
		goto uW
	}
	switch eV - 13 {
	case 0, 19:
		goto gg
	default:
		C = dC
		x = cT
		w = f9
		D = ga
		y = cI
		E = gb
		F = gc
		O = gn
		G = gd
		H = ge
		z = cU
		I = gf
		J = gg
		K = gh
		L = gi
		N = gj
		goto e
	}
uW:
	if 1 < uint32((eV-9)&255) {
		C = dC
		x = cT
		w = f9
		D = ga
		y = cI
		E = gb
		F = gc
		O = gn
		G = gd
		H = ge
		z = cU
		I = gf
		J = gg
		K = gh
		L = gi
		N = gj
		goto e
	}
	goto gg
uV:
	if eV != 35 {
		C = dC
		x = cT
		w = f9
		D = ga
		y = cI
		E = gb
		F = gc
		O = gn
		G = gd
		H = ge
		z = cU
		I = gf
		J = gg
		K = gh
		L = gi
		N = gj
		goto e
	}
	v0 = 1
	gJ = Te
	iR = Bm
	goto bZ
uO:
	if uint32(eV) <= 90 {
		goto uX
	}
	if eV != 95 {
		C = dC
		x = cT
		w = f9
		D = ga
		y = cI
		E = gb
		F = gc
		O = gn
		G = gd
		H = ge
		z = cU
		I = gf
		J = gg
		K = gh
		L = gi
		N = gj
		goto e
	}
	fD = cT
	fE = cI
	fF = cU
	goto B
uX:
	if eV != 73 {
		fD = cT
		fE = cI
		fF = cU
		goto B
	}
	goto gh
gf:
	Tw = gJ + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Tw
	Tx = gJ + 3
	if uint32(Bn) <= uint32(Tx) {
		f = ij
		g = cI
		goto b
	}
	v = dC
	s = cT
	hB = Tw
	eW = f9
	eo = rA
	fl = Tx
	r = ij
	aa = ga
	am = iR
	ob = Bn
	n = cI
	ab = gb
	ac = gc
	ak = gn
	ad = gd
	ae = ge
	t = cU
	af = gf
	ag = gg
	ah = gh
	ai = gi
	aj = gj
gi:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if uint32(eR) <= 68 {
		goto uY
	}
	if uint32(eR) <= 96 {
		goto uZ
	}
	if 104 < uint32(eR) {
		goto u0
	}
	if eR != 101 {
		goto ar
	}
u1:
	gu = eo + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = gu
	*(*int32)(unsafe.Add(a, _consts[1])) = gu
	Bo = *(*int32)(unsafe.Add(a, _consts[4]))
	rB = Bo + 32
	if uint32(rB) <= uint32(eo+3) {
		f = r
		g = n
		goto b
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if 13 < uint32(l6) {
		goto u2
	}
	if 9 < uint32(l6) {
		goto u3
	}
	if l6 != 0 {
		aF = v
		aG = s
		aX = gu
		aH = 53
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	fD = s
	fE = n
	fF = t
	goto B
uL:
	switch v2 {
	case 0:
		C = dC
		x = cT
		w = f9
		D = ga
		y = cI
		E = gb
		F = gc
		O = gn
		G = gd
		H = ge
		z = cU
		I = gf
		J = gg
		K = gh
		L = gi
		N = gj
		goto e
	default:
		aF = dC
		aG = cT
		aX = rA
		aH = f9
		aD = ij
		aI = ga
		aY = iR
		aA = cI
		aJ = gb
		aK = gc
		aU = gn
		aL = gd
		aM = ge
		aN = cU
		aO = gf
		aP = gg
		aQ = gh
		aR = gi
		aS = gj
		goto i
	case 10:
		goto gf
	}
u4:
	f = al
	g = i
	goto b
u5:
	UR = hG + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = UR
	US = hG + 2
	if uint32(US) < uint32(dc) {
		v = ay
		s = an
		hB = UR
		eW = dF
		eo = hG
		fl = US
		r = al
		aa = bg
		am = cl
		ob = dc
		n = i
		ab = bh
		ac = bi
		ak = bE
		ad = bj
		ae = bk
		t = ao
		af = bl
		ag = bm
		ah = bn
		ai = bo
		aj = bp
		goto gi
	}
	goto u4
u6:
	UQ = 53
	if Bp == 13 {
		dY = v
		dZ = s
		d0 = UQ
		d1 = l7
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	}
	aF = v
	aG = s
	aX = l7
	aH = UQ
	aD = r
	aI = aa
	aY = am
	aA = n
	aJ = ab
	aK = ac
	aU = ak
	aL = ad
	aM = ae
	aN = t
	aO = af
	aP = ag
	aQ = ah
	aR = ai
	aS = aj
	goto i
u3:
	UP = 53
	switch l6 - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = UP
		d1 = gu
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = gu
		aH = UP
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
ba:
	mw = os + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mw
	la = os + 2
	UM = wo + 32
	if uint32(UM) <= uint32(la) {
		f = r
		g = n
		goto b
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(mw))))
	if uint32(mx) <= 13 {
		goto u7
	}
	if uint32(mx) <= 83 {
		goto u8
	}
	if mx != 115 {
		aF = v
		aG = s
		aX = mw
		aH = jT
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
u9:
	*(*int32)(unsafe.Add(a, _consts[13])) = la
	*(*int32)(unsafe.Add(a, _consts[1])) = la
	if uint32(UM) <= uint32(os+3) {
		f = r
		g = n
		goto b
	}
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(la))))
	if uint32(BI) <= 10 {
		goto va
	}
	UO = 94
	if BI == 13 {
		dY = v
		dZ = s
		d0 = UO
		d1 = la
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	}
	aF = v
	aG = s
	aX = la
	aH = UO
	aD = r
	aI = aa
	aY = am
	aA = n
	aJ = ab
	aK = ac
	aU = ak
	aL = ad
	aM = ae
	aN = t
	aO = af
	aP = ag
	aQ = ah
	aR = ai
	aS = aj
	goto i
gj:
	mr = eo + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = mr
	k8 = eo + 4
	if uint32(rB) <= uint32(k8) {
		f = r
		g = n
		goto b
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(mr))))
	if uint32(ms) <= 13 {
		goto vb
	}
	if uint32(ms) <= 84 {
		goto vc
	}
	if ms != 116 {
		aF = v
		aG = s
		aX = mr
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
vd:
	*(*int32)(unsafe.Add(a, _consts[1])) = k8
	k9 = eo + 5
	if uint32(rB) <= uint32(k9) {
		f = r
		g = n
		goto b
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(k8))))
	if uint32(mt) <= 13 {
		goto ve
	}
	if uint32(mt) <= 69 {
		goto vf
	}
	if mt != 101 {
		aF = v
		aG = s
		aX = k8
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
vg:
	*(*int32)(unsafe.Add(a, _consts[1])) = k9
	i3 = eo + 6
	if uint32(rB) <= uint32(i3) {
		f = r
		g = n
		goto b
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(k9))))
	if uint32(mu) <= 13 {
		goto vh
	}
	if uint32(mu) <= 78 {
		goto vi
	}
	if mu != 110 {
		aF = v
		aG = s
		aX = k9
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
vj:
	*(*int32)(unsafe.Add(a, _consts[1])) = i3
	if uint32(rB) <= uint32(eo+7) {
		f = r
		g = n
		goto b
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	if uint32(mv) <= 13 {
		goto vk
	}
	if uint32(mv) <= 68 {
		goto vl
	}
	if mv != 100 {
		aF = v
		aG = s
		aX = i3
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	jT = dI
	wo = Bo
	os = i3
	wp = gu
	goto ba
as:
	aF = v
	aG = s
	aX = or
	aH = oq
	aD = r
	aI = aa
	aY = am
	aA = n
	aJ = ab
	aK = ac
	aU = ak
	aL = ad
	aM = ae
	aN = t
	aO = af
	aP = ag
	aQ = ah
	aR = ai
	aS = aj
	goto i
u2:
	if uint32(l6) <= 88 {
		goto vm
	}
	UL = 53
	if l6 == 120 {
		dI = UL
		goto gj
	}
	oq = UL
	or = gu
	goto as
gk:
	fn = eo + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = fn
	*(*int32)(unsafe.Add(a, _consts[1])) = fn
	BH = *(*int32)(unsafe.Add(a, _consts[4]))
	k2 = BH + 32
	if uint32(k2) <= uint32(eo+3) {
		f = r
		g = n
		goto b
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if uint32(mi) <= 13 {
		goto vn
	}
	if uint32(mi) <= 77 {
		goto vo
	}
	UJ = 53
	if mi != 109 {
		oq = UJ
		or = fn
		goto as
	}
	b0 = UJ
vp:
	mj = eo + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = mj
	k3 = eo + 4
	if uint32(k2) <= uint32(k3) {
		f = r
		g = n
		goto b
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(mj))))
	if uint32(mk) <= 13 {
		goto vq
	}
	if uint32(mk) <= 80 {
		goto vr
	}
	if mk != 112 {
		aF = v
		aG = s
		aX = mj
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
vs:
	*(*int32)(unsafe.Add(a, _consts[1])) = k3
	k4 = eo + 5
	if uint32(k2) <= uint32(k4) {
		f = r
		g = n
		goto b
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	if uint32(ml) <= 13 {
		goto vt
	}
	if uint32(ml) <= 76 {
		goto vu
	}
	if ml != 108 {
		aF = v
		aG = s
		aX = k3
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
vv:
	*(*int32)(unsafe.Add(a, _consts[1])) = k4
	k5 = eo + 6
	if uint32(k2) <= uint32(k5) {
		f = r
		g = n
		goto b
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	if uint32(mm) <= 13 {
		goto vw
	}
	if uint32(mm) <= 69 {
		goto vx
	}
	if mm != 101 {
		aF = v
		aG = s
		aX = k4
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
vy:
	*(*int32)(unsafe.Add(a, _consts[1])) = k5
	k6 = eo + 7
	if uint32(k2) <= uint32(k6) {
		f = r
		g = n
		goto b
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(k5))))
	if uint32(mn) <= 13 {
		goto vz
	}
	if uint32(mn) <= 77 {
		goto vA
	}
	if mn != 109 {
		aF = v
		aG = s
		aX = k5
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
vB:
	*(*int32)(unsafe.Add(a, _consts[1])) = k6
	k7 = eo + 8
	if uint32(k2) <= uint32(k7) {
		f = r
		g = n
		goto b
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	if uint32(mo) <= 13 {
		goto vC
	}
	if uint32(mo) <= 69 {
		goto vD
	}
	if mo != 101 {
		aF = v
		aG = s
		aX = k6
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
vE:
	*(*int32)(unsafe.Add(a, _consts[1])) = k7
	i2 = eo + 9
	if uint32(k2) <= uint32(i2) {
		f = r
		g = n
		goto b
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(k7))))
	if uint32(mp) <= 13 {
		goto vF
	}
	if uint32(mp) <= 78 {
		goto vG
	}
	if mp != 110 {
		aF = v
		aG = s
		aX = k7
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
vH:
	*(*int32)(unsafe.Add(a, _consts[1])) = i2
	if uint32(k2) <= uint32(eo+10) {
		f = r
		g = n
		goto b
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	if uint32(mq) <= 13 {
		goto vI
	}
	if uint32(mq) <= 84 {
		goto vJ
	}
	if mq != 116 {
		aF = v
		aG = s
		aX = i2
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	jT = b0
	wo = BH
	os = i2
	wp = fn
	goto ba
vK:
	*(*int32)(unsafe.Add(a, _consts[1])) = fl
	if uint32(ob) <= uint32(eo+3) {
		f = r
		g = n
		goto b
	}
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if uint32(v4) <= 12 {
		goto vL
	}
	if v4 != 42 {
		goto vM
	}
	TB = fl + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = TB
	if uint32(ob) <= uint32(fl+2) {
		f = r
		g = n
		goto b
	}
	ay = v
	an = s
	v5 = eW
	rC = TB
	Bq = fl
	al = r
	bg = aa
	cl = am
	dc = ob
	i = n
	bh = ab
	bi = ac
	bE = ak
	bj = ad
	bk = ae
	ao = t
	bl = af
	bm = ag
	bn = ah
	bo = ai
	bp = aj
vN:
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(rC))))
	if 13 <= uint32(Br) {
		goto vO
	}
	switch Br {
	case 0:
		C = ay
		x = an
		w = v5
		D = bg
		y = i
		E = bh
		F = bi
		O = bE
		G = bj
		H = bk
		z = ao
		I = bl
		J = bm
		K = bn
		L = bo
		N = bp
		goto e
	default:
		dG = v5
		dH = Bq
		dD = rC
	case 10:
		goto vP
	}
v:
	UG = dD + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = UG
	if uint32(dD+2) < uint32(dc) {
		v5 = dG
		rC = UG
		Bq = dH
		goto vN
	}
	f = al
	g = i
	goto b
bb:
	Tz = oc + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Tz
	TA = oc + 2
	if uint32(TA) < uint32(ob) {
		hB = Tz
		eo = oc
		fl = TA
		goto gi
	}
	f = r
	g = n
	goto b
vQ:
	*(*int32)(unsafe.Add(a, _consts[1])) = fl
	if uint32(ob) <= uint32(eo+3) {
		f = r
		g = n
		goto b
	}
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if uint32(v3) <= 10 {
		goto vR
	}
	if v3 != 13 {
		oq = eW
		or = fl
		goto as
	}
	oc = fl
	goto bb
ar:
	l7 = eo + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = l7
	*(*int32)(unsafe.Add(a, _consts[1])) = l7
	aqh = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aqh+32) <= uint32(eo+3) {
		f = r
		g = n
		goto b
	}
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if 10 < uint32(Bp) {
		goto u6
	}
	Ty = 53
	switch Bp {
	case 0:
		fD = s
		fE = n
		fF = t
		goto B
	default:
		aF = v
		aG = s
		aX = l7
		aH = Ty
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	case 10:
		dY = v
		dZ = s
		d0 = Ty
		d1 = l7
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	}
uY:
	if uint32(eR) <= 31 {
		goto vS
	}
	if uint32(eR) <= 35 {
		goto vT
	}
	if eR == 47 {
		goto vK
	}
	if uint32(eR) < 65 {
		aF = v
		aG = s
		aX = hB
		aH = eW
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto ar
vS:
	if uint32(eR) <= 9 {
		goto vU
	}
	switch eR - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = eW
		d1 = hB
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = hB
		aH = eW
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
vU:
	if eR == 9 {
		goto vV
	}
	if eR == 0 {
		C = v
		x = s
		w = eW
		D = aa
		y = n
		E = ab
		F = ac
		O = ak
		G = ad
		H = ae
		z = t
		I = af
		J = ag
		K = ah
		L = ai
		N = aj
		goto e
	}
	aF = v
	aG = s
	aX = hB
	aH = eW
	aD = r
	aI = aa
	aY = am
	aA = n
	aJ = ab
	aK = ac
	aU = ak
	aL = ad
	aM = ae
	aN = t
	aO = af
	aP = ag
	aQ = ah
	aR = ai
	aS = aj
	goto i
vV:
	oc = hB
	goto bb
vT:
	switch eR - 32 {
	case 0:
		oc = hB
		goto bb
	default:
		aF = v
		aG = s
		aX = hB
		aH = eW
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	case 3:
		goto vQ
	}
u0:
	if eR == 105 {
		goto gk
	}
	if 122 < base.I32_extend8_s(eR) {
		aF = v
		aG = s
		aX = hB
		aH = eW
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto ar
uZ:
	if uint32(eR) <= 73 {
		goto vW
	}
	if uint32(eR) < 91 {
		goto ar
	}
	if eR == 95 {
		goto ar
	}
	aF = v
	aG = s
	aX = hB
	aH = eW
	aD = r
	aI = aa
	aY = am
	aA = n
	aJ = ab
	aK = ac
	aU = ak
	aL = ad
	aM = ae
	aN = t
	aO = af
	aP = ag
	aQ = ah
	aR = ai
	aS = aj
	goto i
vW:
	switch eR - 69 {
	case 0:
		goto u1
	default:
		goto ar
	case 4:
		goto gk
	}
vR:
	if v3 == 10 {
		goto vX
	}
	if v3 == 0 {
		C = v
		x = s
		w = eW
		D = aa
		y = n
		E = ab
		F = ac
		O = ak
		G = ad
		H = ae
		z = t
		I = af
		J = ag
		K = ah
		L = ai
		N = aj
		goto e
	}
	aF = v
	aG = s
	aX = fl
	aH = eW
	aD = r
	aI = aa
	aY = am
	aA = n
	aJ = ab
	aK = ac
	aU = ak
	aL = ad
	aM = ae
	aN = t
	aO = af
	aP = ag
	aQ = ah
	aR = ai
	aS = aj
	goto i
vX:
	oc = fl
	goto bb
vL:
	switch v4 {
	case 0:
		C = v
		x = s
		w = eW
		D = aa
		y = n
		E = ab
		F = ac
		O = ak
		G = ad
		H = ae
		z = t
		I = af
		J = ag
		K = ah
		L = ai
		N = aj
		goto e
	default:
		aF = v
		aG = s
		aX = fl
		aH = eW
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	case 10:
		dY = v
		dZ = s
		d0 = eW
		d1 = fl
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	}
vM:
	if v4 == 13 {
		dY = v
		dZ = s
		d0 = eW
		d1 = fl
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	}
	oq = eW
	or = fl
	goto as
gl:
	Bs = TC
	od = v5
	TD = rC
	oe = Bq
	of = rC
	l8 = Br
gm:
	if Bs == 0 {
		goto vY
	}
	TE = od
	TF = oe
	v6 = TD
	ez = l8
vZ:
	TG = v6 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = TG
	TH = v6 + 2
	if uint32(dc) <= uint32(TH) {
		f = al
		g = i
		goto b
	}
	il = TG
	bq = TE
	j = TF
	ex = v6
	fm = TH
v0:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+1)))
	if uint32(eG) <= 64 {
		goto v1
	}
	if uint32(eG) <= 95 {
		goto v2
	}
	if 104 < uint32(eG) {
		goto v3
	}
	switch eG - 96 {
	case 0:
		cn = ay
		co = an
		cp = il
		cq = bq
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	default:
	case 5:
		goto gn
	}
bc:
	rE = ex + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = rE
	*(*int32)(unsafe.Add(a, _consts[1])) = rE
	aqi = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aqi+32) <= uint32(ex+3) {
		f = al
		g = i
		goto b
	}
	TK = 53
	TL = int32(*(*uint8)(unsafe.Add(a, uint32(rE))))
	if TL == 42 {
		eY = rE
		eZ = TK
		e0 = j
		goto A
	}
	if TL != 0 {
		cn = ay
		co = an
		cp = rE
		cq = TK
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	fD = an
	fE = i
	fF = ao
	goto B
vO:
	TC = 0
	goto gl
vP:
	TC = 1
	goto gl
gp:
	Bs = 1
	od = UB
	TD = UC
	oe = UD
	of = UE
	l8 = UF
	goto gm
y:
	Uz = ep + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Uz
	if uint32(dc) <= uint32(ep+2) {
		f = al
		g = i
		goto b
	}
	hG = Uz
v4:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	if uint32(mh) <= 13 {
		goto v5
	}
	if 42 < uint32(mh) {
		goto v6
	}
	if mh == 42 {
		goto v7
	}
	dG = dF
	dH = dV
	dD = hG
	goto v
v8:
	if l8 != 42 {
		dG = od
		dH = oe
		dD = of
		goto v
	}
	dF = od
	dV = oe
	ep = of
	eA = l8
	goto y
vY:
	if l8 != 13 {
		goto v8
	}
	UB = od
	UC = of
	UD = oe
	UE = of
	UF = l8
	goto gp
v9:
	Bs = 0
	od = a9
	oe = bb
	of = rL
	l8 = rM
	goto gm
wa:
	if rM == 0 {
		BO = ay
		BP = an
		BQ = a9
		BR = i
		BS = ao
		goto bt
	}
	dG = a9
	dH = bb
	dD = rL
	goto v
wb:
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(rL))))
	if 13 <= uint32(rM) {
		goto v9
	}
	if rM == 10 {
		TE = a9
		TF = bb
		v6 = rL
		ez = rM
		goto vZ
	}
	goto wa
o:
	Ux = cJ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ux
	Uy = cJ + 2
	if uint32(Uy) < uint32(dc) {
		il = Ux
		bq = cK
		j = cL
		ex = cJ
		fm = Uy
		goto v0
	}
	f = al
	g = i
	goto b
gq:
	cK = bq
	cL = j
	cJ = hD
	goto o
k:
	rL = bc + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = rL
	if uint32(bc+2) < uint32(dc) {
		goto wb
	}
	f = al
	g = i
	goto b
wc:
	Uw = 53
	if jL == 13 {
		cK = Uw
		cL = j
		cJ = eI
		goto o
	}
	a9 = Uw
	bb = j
	bc = eI
	goto k
gr:
	a9 = 53
	bb = j
	bc = Uv
	goto k
bd:
	jQ = op + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = jQ
	jR = op + 2
	if uint32(dc) <= uint32(jR) {
		f = al
		g = i
		goto b
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	if uint32(jS) <= 41 {
		goto wd
	}
	if uint32(jS) <= 83 {
		goto we
	}
	if jS == 115 {
		goto gs
	}
	a9 = 53
	bb = fL
	bc = jQ
	goto k
gt:
	eI = ey + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = eI
	*(*int32)(unsafe.Add(a, _consts[1])) = eI
	iZ = ey + 3
	if uint32(dc) <= uint32(iZ) {
		f = al
		g = i
		goto b
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if uint32(jL) <= 41 {
		goto wf
	}
	if uint32(jL) <= 88 {
		goto wg
	}
	if jL == 120 {
		goto gu
	}
	a9 = 53
	bb = j
	bc = eI
	goto k
A:
	rN = ay
	rO = an
	BJ = eY
	rP = eZ
	BK = e0
	my = al
	rQ = bg
	BL = cl
	jU = i
	rR = bh
	rS = bi
	tT = bE
	rT = bj
	rU = bk
	rV = ao
	rW = bl
	rX = bm
	rY = bn
	rZ = bo
	r0 = bp
	BM = 2
	goto b0
wh:
	*(*int32)(unsafe.Add(a, _consts[1])) = mb
	if uint32(dc) <= uint32(ex+4) {
		f = al
		g = i
		goto b
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	if uint32(wn) <= 42 {
		goto wi
	}
	if wn != 47 {
		cn = ay
		co = an
		cp = mb
		cq = bq
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	cK = bq
	cL = j
	cJ = mb
	goto o
gv:
	rJ = wl + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = rJ
	oo = wl + 2
	Uf = Ue + 32
	if uint32(Uf) <= uint32(oo) {
		f = al
		g = i
		goto b
	}
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(rJ))))
	if uint32(wm) <= 82 {
		goto wj
	}
	if wm&223 != 83 {
		cn = ay
		co = an
		cp = rJ
		cq = rI
		cr = mg
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = oo
	*(*int32)(unsafe.Add(a, _consts[1])) = oo
	if uint32(Uf) <= uint32(wl+3) {
		f = al
		g = i
		goto b
	}
	Ug = 94
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(oo))))
	if Uh == 42 {
		goto wk
	}
	if Uh == 0 {
		sV = ay
		sW = an
		sX = i
		sY = ao
		goto aC
	}
	cn = ay
	co = an
	cp = oo
	cq = Ug
	cr = mg
	cs = al
	ct = bg
	cu = cl
	cv = i
	cw = bh
	cx = bi
	cG = bE
	cy = bj
	cz = bk
	cA = ao
	cB = bl
	cC = bm
	cD = bn
	cE = bo
	cF = bp
	goto n
wl:
	if v9&223 != 84 {
		cn = ay
		co = an
		cp = ma
		cq = eX
		cr = dU
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = og
	on = ex + 5
	if uint32(rD) <= uint32(on) {
		f = al
		g = i
		goto b
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(og))))
	if uint32(wi) <= 68 {
		goto wm
	}
	if wi&223 != 69 {
		goto wn
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = on
	mf = ex + 6
	if uint32(rD) <= uint32(mf) {
		f = al
		g = i
		goto b
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(on))))
	if uint32(wj) <= 77 {
		goto wo
	}
	if wj&223 != 78 {
		cn = ay
		co = an
		cp = on
		cq = eX
		cr = dU
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = mf
	if uint32(rD) <= uint32(ex+7) {
		f = al
		g = i
		goto b
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	if uint32(wk) <= 67 {
		goto wp
	}
	if wk&223 != 68 {
		cn = ay
		co = an
		cp = mf
		cq = eX
		cr = dU
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	rI = eX
	mg = dU
	wl = mf
	Ue = TI
	goto gv
wq:
	if wb&223 != 80 {
		cn = ay
		co = an
		cp = mc
		cq = dh
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = oh
	oj = ex + 5
	if uint32(k0) <= uint32(oj) {
		f = al
		g = i
		goto b
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(oh))))
	if uint32(wc) <= 75 {
		goto wr
	}
	if wc&223 != 76 {
		goto ws
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = oj
	ok = ex + 6
	if uint32(k0) <= uint32(ok) {
		f = al
		g = i
		goto b
	}
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(oj))))
	if uint32(wd) <= 68 {
		goto wt
	}
	if wd&223 != 69 {
		cn = ay
		co = an
		cp = oj
		cq = dh
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ok
	ol = ex + 7
	if uint32(k0) <= uint32(ol) {
		f = al
		g = i
		goto b
	}
	we = int32(*(*uint8)(unsafe.Add(a, uint32(ok))))
	if uint32(we) <= 76 {
		goto wu
	}
	if we&223 != 77 {
		goto wv
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ol
	om = ex + 8
	if uint32(k0) <= uint32(om) {
		f = al
		g = i
		goto b
	}
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(ol))))
	if uint32(wf) <= 68 {
		goto ww
	}
	if wf&223 != 69 {
		cn = ay
		co = an
		cp = ol
		cq = dh
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = om
	me = ex + 9
	if uint32(k0) <= uint32(me) {
		f = al
		g = i
		goto b
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(om))))
	if uint32(wg) <= 77 {
		goto wx
	}
	if wg&223 != 78 {
		goto wy
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = me
	if uint32(k0) <= uint32(ex+10) {
		f = al
		g = i
		goto b
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	if uint32(wh) <= 83 {
		goto wz
	}
	if wh&223 != 84 {
		cn = ay
		co = an
		cp = me
		cq = dh
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	rI = dh
	mg = cM
	wl = me
	Ue = TM
	goto gv
gw:
	rN = ay
	rO = an
	BJ = Ub
	rP = Uc
	BK = Ud
	my = al
	rQ = bg
	BL = cl
	jU = i
	rR = bh
	rS = bi
	tT = bE
	rT = bj
	rU = bk
	rV = ao
	rW = bl
	rX = bm
	rY = bn
	rZ = bo
	r0 = bp
	BM = 0
	goto b0
wA:
	TO = fm + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = TO
	TP = fm + 2
	if uint32(dc) <= uint32(TP) {
		f = al
		g = i
		goto b
	}
	hC = TO
	hD = TP
	ey = fm
wB:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+1)))
	if uint32(eH) <= 64 {
		goto wC
	}
	if uint32(eH) <= 95 {
		goto wD
	}
	if uint32(eH) <= 104 {
		goto wE
	}
	if eH == 105 {
		goto gx
	}
	if 122 < base.I32_extend8_s(eH) {
		dG = bq
		dH = j
		dD = hC
		goto v
	}
be:
	k1 = ey + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = k1
	*(*int32)(unsafe.Add(a, _consts[1])) = k1
	if uint32(dc) <= uint32(ey+3) {
		f = al
		g = i
		goto b
	}
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(k1))))
	if 12 < uint32(rF) {
		goto wF
	}
	TQ = 53
	if rF == 10 {
		cK = TQ
		cL = j
		cJ = k1
		goto o
	}
	if rF == 0 {
		fD = an
		fE = i
		fF = ao
		goto B
	}
	a9 = TQ
	bb = j
	bc = k1
	goto k
gy:
	cM = ex + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = cM
	*(*int32)(unsafe.Add(a, _consts[1])) = cM
	mc = ex + 3
	TM = *(*int32)(unsafe.Add(a, _consts[4]))
	k0 = TM + 32
	if uint32(k0) <= uint32(mc) {
		f = al
		g = i
		goto b
	}
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if uint32(wa) <= 76 {
		goto wG
	}
	dh = 53
	if wa&223 != 77 {
		Ub = mc
		Uc = dh
		Ud = cM
		goto gw
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = mc
	oh = ex + 4
	if uint32(k0) <= uint32(oh) {
		f = al
		g = i
		goto b
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(mc))))
	if 79 < uint32(wb) {
		goto wq
	}
	if wb == 42 {
		eY = mc
		eZ = dh
		e0 = cM
		goto A
	}
	if wb != 0 {
		cn = ay
		co = an
		cp = mc
		cq = dh
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = dh
	a1 = cM
	a5 = i
	a6 = ao
	goto j
wH:
	eX = 53
	if v7&223 != 88 {
		Ub = ma
		Uc = eX
		Ud = dU
		goto gw
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ma
	og = ex + 4
	if uint32(rD) <= uint32(og) {
		f = al
		g = i
		goto b
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	if 83 < uint32(v9) {
		goto wl
	}
	if v9 == 42 {
		eY = ma
		eZ = eX
		e0 = dU
		goto A
	}
	if v9 != 0 {
		cn = ay
		co = an
		cp = ma
		cq = eX
		cr = dU
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = eX
	a1 = dU
	a5 = i
	a6 = ao
	goto j
wI:
	if v7 != 0 {
		cn = ay
		co = an
		cp = dU
		cq = TJ
		cr = dU
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	fD = an
	fE = i
	fF = ao
	goto B
wJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = fm
	mb = ex + 3
	if uint32(dc) <= uint32(mb) {
		f = al
		g = i
		goto b
	}
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if uint32(v8) <= 42 {
		goto wK
	}
	if v8 != 47 {
		cn = ay
		co = an
		cp = fm
		cq = bq
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	dG = bq
	dH = j
	dD = fm
	goto v
wL:
	if uint32(l9) <= 42 {
		goto wM
	}
	if l9 == 91 {
		cn = ay
		co = an
		cp = fm
		cq = bq
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	dG = bq
	dH = j
	dD = fm
	goto v
wN:
	switch l9 - 10 {
	case 0, 3:
		goto wA
	default:
		dG = bq
		dH = j
		dD = fm
		goto v
	}
v1:
	if uint32(eG) <= 32 {
		goto wO
	}
	if uint32(eG) <= 41 {
		goto wP
	}
	if eG == 47 {
		goto wJ
	}
	if eG != 42 {
		cn = ay
		co = an
		cp = il
		cq = bq
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	eY = il
	eZ = bq
	e0 = j
	goto A
wO:
	if uint32(eG) <= 10 {
		goto wQ
	}
	switch eG - 13 {
	case 0, 19:
		cK = bq
		cL = j
		cJ = il
		goto o
	default:
		cn = ay
		co = an
		cp = il
		cq = bq
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
wQ:
	if eG == 0 {
		C = ay
		x = an
		w = bq
		D = bg
		y = i
		E = bh
		F = bi
		O = bE
		G = bj
		H = bk
		z = ao
		I = bl
		J = bm
		K = bn
		L = bo
		N = bp
		goto e
	}
	if uint32(eG) < 9 {
		cn = ay
		co = an
		cp = il
		cq = bq
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	cK = bq
	cL = j
	cJ = il
	goto o
wP:
	if eG != 35 {
		cn = ay
		co = an
		cp = il
		cq = bq
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fm
	if uint32(dc) <= uint32(ex+3) {
		f = al
		g = i
		goto b
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if 13 < uint32(l9) {
		goto wL
	}
	if 9 < uint32(l9) {
		goto wN
	}
	if l9 == 0 {
		C = ay
		x = an
		w = bq
		D = bg
		y = i
		E = bh
		F = bi
		O = bE
		G = bj
		H = bk
		z = ao
		I = bl
		J = bm
		K = bn
		L = bo
		N = bp
		goto e
	}
	dG = bq
	dH = j
	dD = fm
	goto v
v3:
	if eG == 105 {
		goto gy
	}
	if 122 < base.I32_extend8_s(eG) {
		cn = ay
		co = an
		cp = il
		cq = bq
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	goto bc
gn:
	dU = ex + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = dU
	*(*int32)(unsafe.Add(a, _consts[1])) = dU
	ma = ex + 3
	TI = *(*int32)(unsafe.Add(a, _consts[4]))
	rD = TI + 32
	if uint32(rD) <= uint32(ma) {
		f = al
		g = i
		goto b
	}
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if 87 < uint32(v7) {
		goto wH
	}
	TJ = 53
	if v7 != 42 {
		goto wI
	}
	eY = dU
	eZ = TJ
	e0 = dU
	goto A
v2:
	if uint32(eG) <= 72 {
		goto wR
	}
	if eG == 73 {
		goto gy
	}
	if uint32(eG) < 91 {
		goto bc
	}
	if eG != 95 {
		cn = ay
		co = an
		cp = il
		cq = bq
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	goto bc
wR:
	if eG != 69 {
		goto bc
	}
	goto gn
wM:
	if l9 == 42 {
		dF = bq
		dV = j
		ep = fm
		eA = ez
		goto y
	}
	dG = bq
	dH = j
	dD = fm
	goto v
wK:
	if v8 == 42 {
		goto wh
	}
	if v8 == 0 {
		C = ay
		x = an
		w = bq
		D = bg
		y = i
		E = bh
		F = bi
		O = bE
		G = bj
		H = bk
		z = ao
		I = bl
		J = bm
		K = bn
		L = bo
		N = bp
		goto e
	}
	cn = ay
	co = an
	cp = fm
	cq = bq
	cr = j
	cs = al
	ct = bg
	cu = cl
	cv = i
	cw = bh
	cx = bi
	cG = bE
	cy = bj
	cz = bk
	cA = ao
	cB = bl
	cC = bm
	cD = bn
	cE = bo
	cF = bp
	goto n
wG:
	TN = 53
	if wa == 42 {
		goto wS
	}
	if wa != 0 {
		cn = ay
		co = an
		cp = cM
		cq = TN
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	fD = an
	fE = i
	fF = ao
	goto B
wS:
	eY = cM
	eZ = TN
	e0 = cM
	goto A
wT:
	f = al
	g = i
	goto b
bf:
	T9 = oi + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = T9
	Ua = oi + 2
	if uint32(Ua) < uint32(dc) {
		hC = T9
		hD = Ua
		ey = oi
		goto wB
	}
	goto wT
gz:
	*(*int32)(unsafe.Add(a, _consts[1])) = iT
	iU = ey + 4
	if uint32(dc) <= uint32(iU) {
		f = al
		g = i
		goto b
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	if uint32(jE) <= 41 {
		goto wU
	}
	if uint32(jE) <= 80 {
		goto wV
	}
	if jE == 112 {
		goto gA
	}
	a9 = 53
	bb = j
	bc = iT
	goto k
wW:
	*(*int32)(unsafe.Add(a, _consts[1])) = iS
	if uint32(dc) <= uint32(ey+4) {
		f = al
		g = i
		goto b
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	if uint32(md) <= 13 {
		goto wX
	}
	if uint32(md) <= 42 {
		goto wY
	}
	if md == 47 {
		oi = iS
		goto bf
	}
	dG = bq
	dH = j
	dD = iS
	goto v
gx:
	dL = ey + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = dL
	*(*int32)(unsafe.Add(a, _consts[1])) = dL
	iT = ey + 3
	if uint32(dc) <= uint32(iT) {
		f = al
		g = i
		goto b
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if uint32(jD) <= 41 {
		goto wZ
	}
	if uint32(jD) <= 77 {
		goto w0
	}
	if jD == 109 {
		goto gz
	}
	a9 = 53
	bb = j
	bc = dL
	goto k
wF:
	Bt = 53
	if rF == 13 {
		cK = Bt
		cL = j
		cJ = k1
		goto o
	}
	if rF == 42 {
		dF = Bt
		dV = j
		ep = k1
		eA = ez
		goto y
	}
	a9 = Bt
	bb = j
	bc = k1
	goto k
w1:
	*(*int32)(unsafe.Add(a, _consts[1])) = hD
	iS = ey + 3
	if uint32(dc) <= uint32(iS) {
		f = al
		g = i
		goto b
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	if uint32(rH) <= 12 {
		goto w2
	}
	if rH == 42 {
		goto wW
	}
	if rH == 13 {
		goto gq
	}
	dG = bq
	dH = j
	dD = hD
	goto v
w3:
	*(*int32)(unsafe.Add(a, _consts[1])) = hD
	if uint32(dc) <= uint32(ey+3) {
		f = al
		g = i
		goto b
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	if uint32(rG) <= 12 {
		goto w4
	}
	if rG != 13 {
		goto w5
	}
w6:
	oi = hD
	goto bf
wC:
	if uint32(eH) <= 31 {
		goto w7
	}
	if uint32(eH) <= 41 {
		goto w8
	}
	if eH == 47 {
		goto w1
	}
	if eH == 42 {
		dF = bq
		dV = j
		ep = hC
		eA = ez
		goto y
	}
	dG = bq
	dH = j
	dD = hC
	goto v
w7:
	if uint32(eH) <= 9 {
		goto w9
	}
	switch eH - 10 {
	case 0, 3:
		cK = bq
		cL = j
		cJ = hC
		goto o
	default:
		dG = bq
		dH = j
		dD = hC
		goto v
	}
w9:
	if eH == 9 {
		goto xa
	}
	if eH == 0 {
		C = ay
		x = an
		w = bq
		D = bg
		y = i
		E = bh
		F = bi
		O = bE
		G = bj
		H = bk
		z = ao
		I = bl
		J = bm
		K = bn
		L = bo
		N = bp
		goto e
	}
	dG = bq
	dH = j
	dD = hC
	goto v
xa:
	oi = hC
	goto bf
w8:
	switch eH - 32 {
	case 0:
		oi = hC
		goto bf
	default:
		dG = bq
		dH = j
		dD = hC
		goto v
	case 3:
		goto w3
	}
wD:
	if uint32(eH) <= 72 {
		goto xb
	}
	if eH == 73 {
		goto gx
	}
	if uint32(eH) < 91 {
		goto be
	}
	if eH != 95 {
		dG = bq
		dH = j
		dD = hC
		goto v
	}
	goto be
xb:
	if eH != 69 {
		goto be
	}
	goto gt
wE:
	switch eH - 96 {
	case 0:
		dG = bq
		dH = j
		dD = hC
		goto v
	default:
		goto be
	case 5:
		goto gt
	}
w5:
	if rG == 42 {
		dF = bq
		dV = j
		ep = hD
		eA = ez
		goto y
	}
	dG = bq
	dH = j
	dD = hD
	goto v
w4:
	if rG == 10 {
		goto w6
	}
	if rG == 0 {
		C = ay
		x = an
		w = bq
		D = bg
		y = i
		E = bh
		F = bi
		O = bE
		G = bj
		H = bk
		z = ao
		I = bl
		J = bm
		K = bn
		L = bo
		N = bp
		goto e
	}
	dG = bq
	dH = j
	dD = hD
	goto v
w2:
	if rH == 10 {
		goto gq
	}
	if rH == 0 {
		C = ay
		x = an
		w = bq
		D = bg
		y = i
		E = bh
		F = bi
		O = bE
		G = bj
		H = bk
		z = ao
		I = bl
		J = bm
		K = bn
		L = bo
		N = bp
		goto e
	}
	dG = bq
	dH = j
	dD = hD
	goto v
wZ:
	if uint32(jD) <= 10 {
		goto xc
	}
	TS = 53
	if jD == 13 {
		cK = TS
		cL = j
		cJ = dL
		goto o
	}
	a9 = TS
	bb = j
	bc = dL
	goto k
xc:
	TR = 53
	if jD == 10 {
		cK = TR
		cL = j
		cJ = dL
		goto o
	}
	if jD == 0 {
		fD = an
		fE = i
		fF = ao
		goto B
	}
	a9 = TR
	bb = j
	bc = dL
	goto k
w0:
	if jD == 77 {
		goto gz
	}
	TT = 53
	if jD == 42 {
		dF = TT
		dV = j
		ep = dL
		eA = ez
		goto y
	}
	a9 = TT
	bb = j
	bc = dL
	goto k
wX:
	if uint32(md) <= 9 {
		goto xd
	}
	switch md - 10 {
	case 0, 3:
		cK = bq
		cL = j
		cJ = iS
		goto o
	default:
		dG = bq
		dH = j
		dD = iS
		goto v
	}
xd:
	if md == 0 {
		C = ay
		x = an
		w = bq
		D = bg
		y = i
		E = bh
		F = bi
		O = bE
		G = bj
		H = bk
		z = ao
		I = bl
		J = bm
		K = bn
		L = bo
		N = bp
		goto e
	}
	dG = bq
	dH = j
	dD = iS
	goto v
wY:
	if md == 42 {
		dF = bq
		dV = j
		ep = iS
		eA = ez
		goto y
	}
	dG = bq
	dH = j
	dD = iS
	goto v
wU:
	if uint32(jE) <= 10 {
		goto xe
	}
	TU = 53
	if jE == 13 {
		cK = TU
		cL = j
		cJ = iT
		goto o
	}
	a9 = TU
	bb = j
	bc = iT
	goto k
xe:
	Bu = 53
	if jE == 10 {
		goto xf
	}
	if jE != 0 {
		a9 = Bu
		bb = dL
		bc = iT
		goto k
	}
	a2 = ay
	a3 = an
	a4 = Bu
	a1 = dL
	a5 = i
	a6 = ao
	goto j
xf:
	cK = Bu
	cL = j
	cJ = iT
	goto o
gA:
	*(*int32)(unsafe.Add(a, _consts[1])) = iU
	iV = ey + 5
	if uint32(dc) <= uint32(iV) {
		f = al
		g = i
		goto b
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	if uint32(jF) <= 41 {
		goto xg
	}
	if uint32(jF) <= 76 {
		goto xh
	}
	if jF == 108 {
		goto gB
	}
	a9 = 53
	bb = j
	bc = iU
	goto k
wV:
	if jE == 80 {
		goto gA
	}
	TV = 53
	if jE == 42 {
		dF = TV
		dV = j
		ep = iT
		eA = ez
		goto y
	}
	a9 = TV
	bb = j
	bc = iT
	goto k
xg:
	if uint32(jF) <= 10 {
		goto xi
	}
	TW = 53
	if jF == 13 {
		cK = TW
		cL = j
		cJ = iU
		goto o
	}
	a9 = TW
	bb = j
	bc = iU
	goto k
xi:
	Bv = 53
	if jF == 10 {
		goto xj
	}
	if jF != 0 {
		a9 = Bv
		bb = dL
		bc = iU
		goto k
	}
	a2 = ay
	a3 = an
	a4 = Bv
	a1 = dL
	a5 = i
	a6 = ao
	goto j
xj:
	cK = Bv
	cL = j
	cJ = iU
	goto o
gB:
	*(*int32)(unsafe.Add(a, _consts[1])) = iV
	iW = ey + 6
	if uint32(dc) <= uint32(iW) {
		f = al
		g = i
		goto b
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(iV))))
	if uint32(jG) <= 41 {
		goto xk
	}
	if uint32(jG) <= 69 {
		goto xl
	}
	if jG == 101 {
		goto gC
	}
	a9 = 53
	bb = j
	bc = iV
	goto k
xh:
	if jF == 76 {
		goto gB
	}
	TX = 53
	if jF == 42 {
		dF = TX
		dV = j
		ep = iU
		eA = ez
		goto y
	}
	a9 = TX
	bb = j
	bc = iU
	goto k
xk:
	if uint32(jG) <= 10 {
		goto xm
	}
	TY = 53
	if jG == 13 {
		cK = TY
		cL = j
		cJ = iV
		goto o
	}
	a9 = TY
	bb = j
	bc = iV
	goto k
xm:
	Bw = 53
	if jG == 10 {
		goto xn
	}
	if jG != 0 {
		a9 = Bw
		bb = dL
		bc = iV
		goto k
	}
	a2 = ay
	a3 = an
	a4 = Bw
	a1 = dL
	a5 = i
	a6 = ao
	goto j
xn:
	cK = Bw
	cL = j
	cJ = iV
	goto o
gC:
	*(*int32)(unsafe.Add(a, _consts[1])) = iW
	iX = ey + 7
	if uint32(dc) <= uint32(iX) {
		f = al
		g = i
		goto b
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(iW))))
	if uint32(jH) <= 41 {
		goto xo
	}
	if uint32(jH) <= 77 {
		goto xp
	}
	if jH == 109 {
		goto gD
	}
	a9 = 53
	bb = j
	bc = iW
	goto k
xl:
	if jG == 69 {
		goto gC
	}
	TZ = 53
	if jG == 42 {
		dF = TZ
		dV = j
		ep = iV
		eA = ez
		goto y
	}
	a9 = TZ
	bb = j
	bc = iV
	goto k
xo:
	if uint32(jH) <= 10 {
		goto xq
	}
	T1 = 53
	if jH == 13 {
		cK = T1
		cL = j
		cJ = iW
		goto o
	}
	a9 = T1
	bb = j
	bc = iW
	goto k
xq:
	Bx = 53
	if jH == 10 {
		goto xr
	}
	if jH != 0 {
		a9 = Bx
		bb = dL
		bc = iW
		goto k
	}
	a2 = ay
	a3 = an
	a4 = Bx
	a1 = dL
	a5 = i
	a6 = ao
	goto j
xr:
	cK = Bx
	cL = j
	cJ = iW
	goto o
gD:
	*(*int32)(unsafe.Add(a, _consts[1])) = iX
	iY = ey + 8
	if uint32(dc) <= uint32(iY) {
		f = al
		g = i
		goto b
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	if uint32(jI) <= 41 {
		goto xs
	}
	if uint32(jI) <= 69 {
		goto xt
	}
	if jI == 101 {
		goto gE
	}
	a9 = 53
	bb = j
	bc = iX
	goto k
xp:
	if jH == 77 {
		goto gD
	}
	T2 = 53
	if jH == 42 {
		dF = T2
		dV = j
		ep = iW
		eA = ez
		goto y
	}
	a9 = T2
	bb = j
	bc = iW
	goto k
xs:
	if uint32(jI) <= 10 {
		goto xu
	}
	T3 = 53
	if jI == 13 {
		cK = T3
		cL = j
		cJ = iX
		goto o
	}
	a9 = T3
	bb = j
	bc = iX
	goto k
xu:
	By = 53
	if jI == 10 {
		goto xv
	}
	if jI != 0 {
		a9 = By
		bb = dL
		bc = iX
		goto k
	}
	a2 = ay
	a3 = an
	a4 = By
	a1 = dL
	a5 = i
	a6 = ao
	goto j
xv:
	cK = By
	cL = j
	cJ = iX
	goto o
gE:
	*(*int32)(unsafe.Add(a, _consts[1])) = iY
	hE = ey + 9
	if uint32(dc) <= uint32(hE) {
		f = al
		g = i
		goto b
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	if uint32(jJ) <= 41 {
		goto xw
	}
	if uint32(jJ) <= 78 {
		goto xx
	}
	if jJ == 110 {
		goto gF
	}
	a9 = 53
	bb = j
	bc = iY
	goto k
xt:
	if jI == 69 {
		goto gE
	}
	T4 = 53
	if jI == 42 {
		dF = T4
		dV = j
		ep = iX
		eA = ez
		goto y
	}
	a9 = T4
	bb = j
	bc = iX
	goto k
xw:
	if uint32(jJ) <= 10 {
		goto xy
	}
	T5 = 53
	if jJ == 13 {
		cK = T5
		cL = j
		cJ = iY
		goto o
	}
	a9 = T5
	bb = j
	bc = iY
	goto k
xy:
	Bz = 53
	if jJ == 10 {
		goto xz
	}
	if jJ != 0 {
		a9 = Bz
		bb = dL
		bc = iY
		goto k
	}
	a2 = ay
	a3 = an
	a4 = Bz
	a1 = dL
	a5 = i
	a6 = ao
	goto j
xz:
	cK = Bz
	cL = j
	cJ = iY
	goto o
gF:
	*(*int32)(unsafe.Add(a, _consts[1])) = hE
	if uint32(dc) <= uint32(ey+10) {
		f = al
		g = i
		goto b
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	if uint32(jK) <= 41 {
		goto xA
	}
	if uint32(jK) <= 84 {
		goto xB
	}
	if jK == 116 {
		fL = dL
		op = hE
		goto bd
	}
	Uv = hE
	goto gr
xx:
	if jJ == 78 {
		goto gF
	}
	T6 = 53
	if jJ == 42 {
		dF = T6
		dV = j
		ep = iY
		eA = ez
		goto y
	}
	a9 = T6
	bb = j
	bc = iY
	goto k
xA:
	if uint32(jK) <= 10 {
		goto xC
	}
	T7 = 53
	if jK == 13 {
		cK = T7
		cL = j
		cJ = hE
		goto o
	}
	a9 = T7
	bb = j
	bc = hE
	goto k
xC:
	BA = 53
	if jK == 10 {
		goto xD
	}
	if jK != 0 {
		a9 = BA
		bb = dL
		bc = hE
		goto k
	}
	a2 = ay
	a3 = an
	a4 = BA
	a1 = dL
	a5 = i
	a6 = ao
	goto j
xD:
	cK = BA
	cL = j
	cJ = hE
	goto o
xB:
	if jK == 84 {
		fL = dL
		op = hE
		goto bd
	}
	T8 = 53
	if jK == 42 {
		dF = T8
		dV = j
		ep = hE
		eA = ez
		goto y
	}
	a9 = T8
	bb = j
	bc = hE
	goto k
wr:
	if wc == 42 {
		goto xE
	}
	if wc != 0 {
		cn = ay
		co = an
		cp = oh
		cq = dh
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = dh
	a1 = cM
	a5 = i
	a6 = ao
	goto j
xE:
	eY = oh
	eZ = dh
	e0 = cM
	goto A
ws:
	cn = ay
	co = an
	cp = oh
	cq = dh
	cr = cM
	cs = al
	ct = bg
	cu = cl
	cv = i
	cw = bh
	cx = bi
	cG = bE
	cy = bj
	cz = bk
	cA = ao
	cB = bl
	cC = bm
	cD = bn
	cE = bo
	cF = bp
	goto n
wt:
	if wd == 42 {
		eY = oj
		eZ = dh
		e0 = cM
		goto A
	}
	if wd != 0 {
		cn = ay
		co = an
		cp = oj
		cq = dh
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = dh
	a1 = cM
	a5 = i
	a6 = ao
	goto j
wu:
	if we == 42 {
		goto xF
	}
	if we != 0 {
		cn = ay
		co = an
		cp = ok
		cq = dh
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = dh
	a1 = cM
	a5 = i
	a6 = ao
	goto j
xF:
	eY = ok
	eZ = dh
	e0 = cM
	goto A
wv:
	cn = ay
	co = an
	cp = ok
	cq = dh
	cr = cM
	cs = al
	ct = bg
	cu = cl
	cv = i
	cw = bh
	cx = bi
	cG = bE
	cy = bj
	cz = bk
	cA = ao
	cB = bl
	cC = bm
	cD = bn
	cE = bo
	cF = bp
	goto n
ww:
	if wf == 42 {
		eY = ol
		eZ = dh
		e0 = cM
		goto A
	}
	if wf != 0 {
		cn = ay
		co = an
		cp = ol
		cq = dh
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = dh
	a1 = cM
	a5 = i
	a6 = ao
	goto j
wx:
	if wg == 42 {
		goto xG
	}
	if wg != 0 {
		cn = ay
		co = an
		cp = om
		cq = dh
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = dh
	a1 = cM
	a5 = i
	a6 = ao
	goto j
xG:
	eY = om
	eZ = dh
	e0 = cM
	goto A
wy:
	cn = ay
	co = an
	cp = om
	cq = dh
	cr = cM
	cs = al
	ct = bg
	cu = cl
	cv = i
	cw = bh
	cx = bi
	cG = bE
	cy = bj
	cz = bk
	cA = ao
	cB = bl
	cC = bm
	cD = bn
	cE = bo
	cF = bp
	goto n
wz:
	if wh == 42 {
		eY = me
		eZ = dh
		e0 = cM
		goto A
	}
	if wh != 0 {
		cn = ay
		co = an
		cp = me
		cq = dh
		cr = cM
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = dh
	a1 = cM
	a5 = i
	a6 = ao
	goto j
wm:
	if wi == 42 {
		goto xH
	}
	if wi != 0 {
		cn = ay
		co = an
		cp = og
		cq = eX
		cr = dU
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = eX
	a1 = dU
	a5 = i
	a6 = ao
	goto j
xH:
	eY = og
	eZ = eX
	e0 = dU
	goto A
wn:
	cn = ay
	co = an
	cp = og
	cq = eX
	cr = dU
	cs = al
	ct = bg
	cu = cl
	cv = i
	cw = bh
	cx = bi
	cG = bE
	cy = bj
	cz = bk
	cA = ao
	cB = bl
	cC = bm
	cD = bn
	cE = bo
	cF = bp
	goto n
wo:
	if wj == 42 {
		eY = on
		eZ = eX
		e0 = dU
		goto A
	}
	if wj != 0 {
		cn = ay
		co = an
		cp = on
		cq = eX
		cr = dU
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = eX
	a1 = dU
	a5 = i
	a6 = ao
	goto j
wp:
	if wk == 42 {
		goto xI
	}
	if wk != 0 {
		cn = ay
		co = an
		cp = mf
		cq = eX
		cr = dU
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = eX
	a1 = dU
	a5 = i
	a6 = ao
	goto j
xI:
	eY = mf
	eZ = eX
	e0 = dU
	goto A
wj:
	if wm == 42 {
		eY = rJ
		eZ = rI
		e0 = mg
		goto A
	}
	if wm != 0 {
		cn = ay
		co = an
		cp = rJ
		cq = rI
		cr = mg
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	a2 = ay
	a3 = an
	a4 = rI
	a1 = mg
	a5 = i
	a6 = ao
	goto j
wk:
	eY = oo
	eZ = Ug
	e0 = mg
	goto A
wi:
	if wn == 0 {
		C = ay
		x = an
		w = bq
		D = bg
		y = i
		E = bh
		F = bi
		O = bE
		G = bj
		H = bk
		z = ao
		I = bl
		J = bm
		K = bn
		L = bo
		N = bp
		goto e
	}
	if wn != 42 {
		cn = ay
		co = an
		cp = mb
		cq = bq
		cr = j
		cs = al
		ct = bg
		cu = cl
		cv = i
		cw = bh
		cx = bi
		cG = bE
		cy = bj
		cz = bk
		cA = ao
		cB = bl
		cC = bm
		cD = bn
		cE = bo
		cF = bp
		goto n
	}
	eY = mb
	eZ = bq
	e0 = j
	goto A
wf:
	if 10 < uint32(jL) {
		goto wc
	}
	Ui = 53
	if jL == 10 {
		cK = Ui
		cL = j
		cJ = eI
		goto o
	}
	if jL == 0 {
		fD = an
		fE = i
		fF = ao
		goto B
	}
	a9 = Ui
	bb = j
	bc = eI
	goto k
gu:
	*(*int32)(unsafe.Add(a, _consts[1])) = iZ
	i0 = ey + 4
	if uint32(dc) <= uint32(i0) {
		f = al
		g = i
		goto b
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	if uint32(jM) <= 41 {
		goto xJ
	}
	if uint32(jM) <= 84 {
		goto xK
	}
	if jM == 116 {
		goto gG
	}
	a9 = 53
	bb = j
	bc = iZ
	goto k
wg:
	if jL == 88 {
		goto gu
	}
	Uj = 53
	if jL == 42 {
		dF = Uj
		dV = j
		ep = eI
		eA = ez
		goto y
	}
	a9 = Uj
	bb = j
	bc = eI
	goto k
xJ:
	if uint32(jM) <= 10 {
		goto xL
	}
	Uk = 53
	if jM == 13 {
		cK = Uk
		cL = j
		cJ = iZ
		goto o
	}
	a9 = Uk
	bb = j
	bc = iZ
	goto k
xL:
	BB = 53
	if jM == 10 {
		goto xM
	}
	if jM != 0 {
		a9 = BB
		bb = eI
		bc = iZ
		goto k
	}
	a2 = ay
	a3 = an
	a4 = BB
	a1 = eI
	a5 = i
	a6 = ao
	goto j
xM:
	cK = BB
	cL = j
	cJ = iZ
	goto o
gG:
	*(*int32)(unsafe.Add(a, _consts[1])) = i0
	i1 = ey + 5
	if uint32(dc) <= uint32(i1) {
		f = al
		g = i
		goto b
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(i0))))
	if uint32(jN) <= 41 {
		goto xN
	}
	if uint32(jN) <= 69 {
		goto xO
	}
	if jN == 101 {
		goto gH
	}
	a9 = 53
	bb = j
	bc = i0
	goto k
xK:
	if jM == 84 {
		goto gG
	}
	Ul = 53
	if jM == 42 {
		dF = Ul
		dV = j
		ep = iZ
		eA = ez
		goto y
	}
	a9 = Ul
	bb = j
	bc = iZ
	goto k
xN:
	if uint32(jN) <= 10 {
		goto xP
	}
	Um = 53
	if jN == 13 {
		cK = Um
		cL = j
		cJ = i0
		goto o
	}
	a9 = Um
	bb = j
	bc = i0
	goto k
xP:
	BC = 53
	if jN == 10 {
		goto xQ
	}
	if jN != 0 {
		a9 = BC
		bb = eI
		bc = i0
		goto k
	}
	a2 = ay
	a3 = an
	a4 = BC
	a1 = eI
	a5 = i
	a6 = ao
	goto j
xQ:
	cK = BC
	cL = j
	cJ = i0
	goto o
gH:
	*(*int32)(unsafe.Add(a, _consts[1])) = i1
	hF = ey + 6
	if uint32(dc) <= uint32(hF) {
		f = al
		g = i
		goto b
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	if uint32(jO) <= 41 {
		goto xR
	}
	if uint32(jO) <= 78 {
		goto xS
	}
	if jO == 110 {
		goto gI
	}
	a9 = 53
	bb = j
	bc = i1
	goto k
xO:
	if jN == 69 {
		goto gH
	}
	Un = 53
	if jN == 42 {
		dF = Un
		dV = j
		ep = i0
		eA = ez
		goto y
	}
	a9 = Un
	bb = j
	bc = i0
	goto k
xR:
	if uint32(jO) <= 10 {
		goto xT
	}
	Uo = 53
	if jO == 13 {
		cK = Uo
		cL = j
		cJ = i1
		goto o
	}
	a9 = Uo
	bb = j
	bc = i1
	goto k
xT:
	BD = 53
	if jO == 10 {
		goto xU
	}
	if jO != 0 {
		a9 = BD
		bb = eI
		bc = i1
		goto k
	}
	a2 = ay
	a3 = an
	a4 = BD
	a1 = eI
	a5 = i
	a6 = ao
	goto j
xU:
	cK = BD
	cL = j
	cJ = i1
	goto o
gI:
	*(*int32)(unsafe.Add(a, _consts[1])) = hF
	if uint32(dc) <= uint32(ey+7) {
		f = al
		g = i
		goto b
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	if uint32(jP) <= 41 {
		goto xV
	}
	if uint32(jP) <= 68 {
		goto xW
	}
	if jP != 100 {
		Uv = hF
		goto gr
	}
	fL = eI
	op = hF
	goto bd
xS:
	if jO == 78 {
		goto gI
	}
	Up = 53
	if jO == 42 {
		dF = Up
		dV = j
		ep = i1
		eA = ez
		goto y
	}
	a9 = Up
	bb = j
	bc = i1
	goto k
xV:
	if uint32(jP) <= 10 {
		goto xX
	}
	Uq = 53
	if jP == 13 {
		cK = Uq
		cL = j
		cJ = hF
		goto o
	}
	a9 = Uq
	bb = j
	bc = hF
	goto k
xX:
	BE = 53
	if jP == 10 {
		goto xY
	}
	if jP != 0 {
		a9 = BE
		bb = eI
		bc = hF
		goto k
	}
	a2 = ay
	a3 = an
	a4 = BE
	a1 = eI
	a5 = i
	a6 = ao
	goto j
xY:
	cK = BE
	cL = j
	cJ = hF
	goto o
xW:
	if jP == 68 {
		fL = eI
		op = hF
		goto bd
	}
	Ur = 53
	if jP == 42 {
		dF = Ur
		dV = j
		ep = hF
		eA = ez
		goto y
	}
	a9 = Ur
	bb = j
	bc = hF
	goto k
wd:
	if uint32(jS) <= 10 {
		goto xZ
	}
	Us = 53
	if jS == 13 {
		cK = Us
		cL = fL
		cJ = jQ
		goto o
	}
	a9 = Us
	bb = fL
	bc = jQ
	goto k
xZ:
	BF = 53
	if jS == 10 {
		cK = BF
		cL = fL
		cJ = jQ
		goto o
	}
	if jS != 0 {
		a9 = BF
		bb = fL
		bc = jQ
		goto k
	}
	a2 = ay
	a3 = an
	a4 = BF
	a1 = fL
	a5 = i
	a6 = ao
	goto j
gs:
	*(*int32)(unsafe.Add(a, _consts[13])) = jR
	*(*int32)(unsafe.Add(a, _consts[1])) = jR
	if uint32(dc) <= uint32(op+3) {
		f = al
		g = i
		goto b
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(jR))))
	if uint32(rK) <= 12 {
		goto x0
	}
	BG = 94
	if rK == 13 {
		goto x1
	}
	if rK == 42 {
		dF = BG
		dV = fL
		ep = jR
		eA = ez
		goto y
	}
	a9 = BG
	bb = fL
	bc = jR
	goto k
we:
	if jS == 83 {
		goto gs
	}
	Ut = 53
	if jS == 42 {
		dF = Ut
		dV = fL
		ep = jQ
		eA = ez
		goto y
	}
	a9 = Ut
	bb = fL
	bc = jQ
	goto k
x0:
	Uu = 94
	if rK == 10 {
		goto x2
	}
	if rK == 0 {
		sV = ay
		sW = an
		sX = i
		sY = ao
		goto aC
	}
	a9 = Uu
	bb = fL
	bc = jR
	goto k
x2:
	cK = Uu
	cL = fL
	cJ = jR
	goto o
x1:
	cK = BG
	cL = fL
	cJ = jR
	goto o
v6:
	if mh == 47 {
		goto u5
	}
	dG = dF
	dH = dV
	dD = hG
	goto v
v5:
	if uint32(mh) <= 9 {
		goto x3
	}
	switch mh - 10 {
	case 0, 3:
		UB = dF
		UC = hG
		UD = dV
		UE = ep
		UF = eA
		goto gp
	default:
	}
	dG = dF
	dH = dV
	dD = hG
	goto v
x3:
	if mh == 0 {
		C = ay
		x = an
		w = dF
		D = bg
		y = i
		E = bh
		F = bi
		O = bE
		G = bj
		H = bk
		z = ao
		I = bl
		J = bm
		K = bn
		L = bo
		N = bp
		goto e
	}
	dG = dF
	dH = dV
	dD = hG
	goto v
v7:
	UA = hG + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = UA
	if uint32(dc) <= uint32(hG+2) {
		f = al
		g = i
		goto b
	}
	hG = UA
	goto v4
vn:
	if uint32(mi) <= 9 {
		goto x4
	}
	UH = 53
	switch mi - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = UH
		d1 = fn
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = fn
		aH = UH
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
x4:
	if mi != 0 {
		aF = v
		aG = s
		aX = fn
		aH = 53
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	fD = s
	fE = n
	fF = t
	goto B
vo:
	UI = 53
	if mi != 77 {
		oq = UI
		or = fn
		goto as
	}
	b0 = UI
	goto vp
vq:
	if uint32(mk) <= 9 {
		goto x5
	}
	switch mk - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = b0
		d1 = mj
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = mj
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
x5:
	if mk != 0 {
		aF = v
		aG = s
		aX = mj
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = b0
	a1 = fn
	a5 = n
	a6 = t
	goto j
vr:
	if mk != 80 {
		aF = v
		aG = s
		aX = mj
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto vs
vt:
	if uint32(ml) <= 9 {
		goto x6
	}
	switch ml - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = b0
		d1 = k3
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = k3
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
x6:
	if ml != 0 {
		aF = v
		aG = s
		aX = k3
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = b0
	a1 = fn
	a5 = n
	a6 = t
	goto j
vu:
	if ml != 76 {
		aF = v
		aG = s
		aX = k3
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto vv
vw:
	if uint32(mm) <= 9 {
		goto x7
	}
	switch mm - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = b0
		d1 = k4
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = k4
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
x7:
	if mm != 0 {
		aF = v
		aG = s
		aX = k4
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = b0
	a1 = fn
	a5 = n
	a6 = t
	goto j
vx:
	if mm != 69 {
		aF = v
		aG = s
		aX = k4
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto vy
vz:
	if uint32(mn) <= 9 {
		goto x8
	}
	switch mn - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = b0
		d1 = k5
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = k5
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
x8:
	if mn != 0 {
		aF = v
		aG = s
		aX = k5
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = b0
	a1 = fn
	a5 = n
	a6 = t
	goto j
vA:
	if mn != 77 {
		aF = v
		aG = s
		aX = k5
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto vB
vC:
	if uint32(mo) <= 9 {
		goto x9
	}
	switch mo - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = b0
		d1 = k6
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = k6
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
x9:
	if mo != 0 {
		aF = v
		aG = s
		aX = k6
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = b0
	a1 = fn
	a5 = n
	a6 = t
	goto j
vD:
	if mo != 69 {
		aF = v
		aG = s
		aX = k6
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto vE
vF:
	if uint32(mp) <= 9 {
		goto ya
	}
	switch mp - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = b0
		d1 = k7
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = k7
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
ya:
	if mp != 0 {
		aF = v
		aG = s
		aX = k7
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = b0
	a1 = fn
	a5 = n
	a6 = t
	goto j
vG:
	if mp != 78 {
		aF = v
		aG = s
		aX = k7
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto vH
vI:
	if uint32(mq) <= 9 {
		goto yb
	}
	switch mq - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = b0
		d1 = i2
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = i2
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
yb:
	if mq != 0 {
		aF = v
		aG = s
		aX = i2
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = b0
	a1 = fn
	a5 = n
	a6 = t
	goto j
vJ:
	if mq != 84 {
		aF = v
		aG = s
		aX = i2
		aH = b0
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	jT = b0
	wo = BH
	os = i2
	wp = fn
	goto ba
vm:
	UK = 53
	if l6 != 88 {
		oq = UK
		or = gu
		goto as
	}
	dI = UK
	goto gj
vb:
	if uint32(ms) <= 9 {
		goto yc
	}
	switch ms - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = dI
		d1 = mr
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = mr
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
yc:
	if ms != 0 {
		aF = v
		aG = s
		aX = mr
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = dI
	a1 = gu
	a5 = n
	a6 = t
	goto j
vc:
	if ms != 84 {
		aF = v
		aG = s
		aX = mr
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto vd
ve:
	if uint32(mt) <= 9 {
		goto yd
	}
	switch mt - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = dI
		d1 = k8
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = k8
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
yd:
	if mt != 0 {
		aF = v
		aG = s
		aX = k8
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = dI
	a1 = gu
	a5 = n
	a6 = t
	goto j
vf:
	if mt != 69 {
		aF = v
		aG = s
		aX = k8
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto vg
vh:
	if uint32(mu) <= 9 {
		goto ye
	}
	switch mu - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = dI
		d1 = k9
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = k9
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
ye:
	if mu != 0 {
		aF = v
		aG = s
		aX = k9
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = dI
	a1 = gu
	a5 = n
	a6 = t
	goto j
vi:
	if mu != 78 {
		aF = v
		aG = s
		aX = k9
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto vj
vk:
	if uint32(mv) <= 9 {
		goto yf
	}
	switch mv - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = dI
		d1 = i3
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = i3
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
yf:
	if mv != 0 {
		aF = v
		aG = s
		aX = i3
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = dI
	a1 = gu
	a5 = n
	a6 = t
	goto j
vl:
	if mv != 68 {
		aF = v
		aG = s
		aX = i3
		aH = dI
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	jT = dI
	wo = Bo
	os = i3
	wp = gu
	goto ba
u7:
	if uint32(mx) <= 9 {
		goto yg
	}
	switch mx - 10 {
	case 0, 3:
		dY = v
		dZ = s
		d0 = jT
		d1 = mw
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	default:
		aF = v
		aG = s
		aX = mw
		aH = jT
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
yg:
	if mx != 0 {
		aF = v
		aG = s
		aX = mw
		aH = jT
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	a2 = v
	a3 = s
	a4 = jT
	a1 = wp
	a5 = n
	a6 = t
	goto j
u8:
	if mx != 83 {
		aF = v
		aG = s
		aX = mw
		aH = jT
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	}
	goto u9
va:
	UN = 94
	switch BI {
	case 0:
		sV = v
		sW = s
		sX = n
		sY = t
		goto aC
	default:
		aF = v
		aG = s
		aX = la
		aH = UN
		aD = r
		aI = aa
		aY = am
		aA = n
		aJ = ab
		aK = ac
		aU = ak
		aL = ad
		aM = ae
		aN = t
		aO = af
		aP = ag
		aQ = ah
		aR = ai
		aS = aj
		goto i
	case 10:
		dY = v
		dZ = s
		d0 = UN
		d1 = la
		d2 = r
		d3 = aa
		d4 = am
		d5 = n
		d6 = ab
		d7 = ac
		el = ak
		d8 = ad
		d9 = ae
		ea = t
		eb = af
		ec = ag
		ed = ah
		ee = ai
		ef = aj
		goto w
	}
gJ:
	ot = U0
	wq = 1
	wr = U1
	goto b1
uH:
	UT = ot + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = UT
	aqj = *(*int32)(unsafe.Add(a, _consts[4]))
	UU = aqj + 32
	if uint32(UU) <= uint32(ot+2) {
		f = my
		g = jU
		goto b
	}
	r1 = UT
yh:
	UV = int32(*(*uint8)(unsafe.Add(a, uint32(r1))))
	if UV == 0 {
		C = rN
		x = rO
		w = rP
		D = rQ
		y = jU
		E = rR
		F = rS
		O = tT
		G = rT
		H = rU
		z = rV
		I = rW
		J = rX
		K = rY
		L = rZ
		N = r0
		goto e
	}
	if UV != 42 {
		goto yi
	}
	ot = r1
	wq = 2
	goto b1
uG:
	U0 = wr
	U1 = wr
	goto gJ
yi:
	UW = r1 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = UW
	if uint32(UU) <= uint32(r1+2) {
		f = my
		g = jU
		goto b
	}
	r1 = UW
	goto yh
uJ:
	if ws == 47 {
		dY = rN
		dZ = rO
		d0 = rP
		d1 = lb
		d2 = my
		d3 = rQ
		d4 = BL
		d5 = jU
		d6 = rR
		d7 = rS
		el = tT
		d8 = rT
		d9 = rU
		ea = rV
		eb = rW
		ec = rX
		ed = rY
		ee = rZ
		ef = r0
		goto w
	}
	U0 = lb
	U1 = lb
	goto gJ
uK:
	UZ = lb + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = UZ
	if uint32(UY) <= uint32(lb+2) {
		f = my
		g = jU
		goto b
	}
	lb = UZ
	goto uI
uE:
	switch BN {
	case 0:
		C = aF
		x = aG
		w = aH
		D = aI
		y = aA
		E = aJ
		F = aK
		O = aU
		G = aL
		H = aM
		z = aN
		I = aO
		J = aP
		K = aQ
		L = aR
		N = aS
		goto e
	default:
		goto uF
	case 10:
		dY = aF
		dZ = aG
		d0 = aH
		d1 = ou
		d2 = aD
		d3 = aI
		d4 = aY
		d5 = aA
		d6 = aJ
		d7 = aK
		el = aU
		d8 = aL
		d9 = aM
		ea = aN
		eb = aO
		ec = aP
		ed = aQ
		ee = aR
		ef = aS
		goto w
	}
gK:
	Vo = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Vo
	*(*int32)(unsafe.Add(a, _consts[1])) = Vo
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if wv&223 != 69 {
		d = wv
		goto a
	}
	r5 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = r5
	*(*int32)(unsafe.Add(a, _consts[1])) = r5
	Vp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aqq = int32(*(*int8)(unsafe.Add(a, uint32(Vp)+uint32(_consts[15]))))
	if aqq < 0 {
		aq = r5
		ar = wv
		goto f
	}
	if Vp != 92 {
		ahH = h
		ahI = r5
		ahJ = c
		ahK = e
		goto cv
	}
	aB = 19
	aT = r5
	aE = wv
	goto h
ec:
	Vg = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Vg
	*(*int32)(unsafe.Add(a, _consts[1])) = Vg
	Vh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Vh&223 != 65 {
		d = Vh
		goto a
	}
	Vi = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Vi
	*(*int32)(unsafe.Add(a, _consts[1])) = Vi
	Vj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Vj&223 != 85 {
		d = Vj
		goto a
	}
	Vk = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Vk
	*(*int32)(unsafe.Add(a, _consts[1])) = Vk
	Vl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Vl&223 != 76 {
		d = Vl
		goto a
	}
	Vm = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Vm
	*(*int32)(unsafe.Add(a, _consts[1])) = Vm
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if wu&223 != 84 {
		d = wu
		goto a
	}
	r4 = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = r4
	*(*int32)(unsafe.Add(a, _consts[1])) = r4
	Vn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aqp = int32(*(*int8)(unsafe.Add(a, uint32(Vn)+uint32(_consts[15]))))
	if aqp < 0 {
		aq = r4
		ar = wu
		goto f
	}
	if Vn != 92 {
		adA = h
		adB = r4
		adC = c
		adD = e
		goto di
	}
	aB = 60
	aT = r4
	aE = wu
	goto h
yj:
	if lc != 102 {
		d = lc
		goto a
	}
	goto ec
gL:
	r3 = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = r3
	*(*int32)(unsafe.Add(a, _consts[1])) = r3
	Vf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aqo = int32(*(*int8)(unsafe.Add(a, uint32(Vf)+uint32(_consts[15]))))
	if aqo < 0 {
		aq = r3
		ar = gK
		goto f
	}
	if Vf != 92 {
		af9 = h
		aga = r3
		agb = c
		agc = e
		goto cK
	}
	aB = 9
	aT = r3
	aE = gK
	goto h
eb:
	U7 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = U7
	*(*int32)(unsafe.Add(a, _consts[1])) = U7
	U8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if U8&223 != 76 {
		d = U8
		goto a
	}
	U9 = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = U9
	*(*int32)(unsafe.Add(a, _consts[1])) = U9
	Va = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Va&223 != 65 {
		d = Va
		goto a
	}
	Vb = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Vb
	*(*int32)(unsafe.Add(a, _consts[1])) = Vb
	Vc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Vc&223 != 82 {
		d = Vc
		goto a
	}
	Vd = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Vd
	*(*int32)(unsafe.Add(a, _consts[1])) = Vd
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if wt&223 != 69 {
		d = wt
		goto a
	}
	r2 = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = r2
	*(*int32)(unsafe.Add(a, _consts[1])) = r2
	Ve = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aqn = int32(*(*int8)(unsafe.Add(a, uint32(Ve)+uint32(_consts[15]))))
	if aqn < 0 {
		aq = r2
		ar = wt
		goto f
	}
	if Ve != 92 {
		adv = h
		adw = r2
		adx = c
		ady = e
		goto dj
	}
	aB = 59
	aT = r2
	aE = wt
	goto h
kR:
	if 99 < uint32(lc) {
		goto yj
	}
	if lc != 99 {
		d = lc
		goto a
	}
	goto eb
kP:
	switch gK - 105 {
	case 0:
		goto gK
	default:
		d = gK
		goto a
	case 6:
		goto gL
	}
kO:
	if uint32(gK) <= 72 {
		goto yk
	}
	switch gK - 73 {
	case 0:
		goto gK
	default:
		d = gK
		goto a
	case 6:
		goto gL
	}
yk:
	if gK == 69 {
		goto kQ
	}
	d = gK
	goto a
gM:
	V2 = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = V2
	*(*int32)(unsafe.Add(a, _consts[1])) = V2
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if wC&223 != 69 {
		d = wC
		goto a
	}
	sc = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = sc
	*(*int32)(unsafe.Add(a, _consts[1])) = sc
	V3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aqx = int32(*(*int8)(unsafe.Add(a, uint32(V3)+uint32(_consts[15]))))
	if aqx < 0 {
		aq = sc
		ar = wC
		goto f
	}
	if V3 != 92 {
		abj = h
		abk = sc
		abl = c
		abm = e
		goto dK
	}
	aB = 27
	aT = sc
	aE = wC
	goto h
gN:
	VP = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = VP
	*(*int32)(unsafe.Add(a, _consts[1])) = VP
	VQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if VQ&223 != 78 {
		d = VQ
		goto a
	}
	VR = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = VR
	*(*int32)(unsafe.Add(a, _consts[1])) = VR
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(jV) <= 84 {
		goto yl
	}
	if uint32(jV) < 115 {
		d = jV
		goto a
	}
	if jV == 115 {
		goto gO
	}
	if 117 <= uint32(jV) {
		d = jV
		goto a
	}
ym:
	VS = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = VS
	*(*int32)(unsafe.Add(a, _consts[1])) = VS
	VT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if VT&223 != 73 {
		d = VT
		goto a
	}
	VU = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = VU
	*(*int32)(unsafe.Add(a, _consts[1])) = VU
	VV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if VV&223 != 78 {
		d = VV
		goto a
	}
	VW = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = VW
	*(*int32)(unsafe.Add(a, _consts[1])) = VW
	VX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if VX&223 != 85 {
		d = VX
		goto a
	}
	VY = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = VY
	*(*int32)(unsafe.Add(a, _consts[1])) = VY
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if wA&223 != 69 {
		d = wA
		goto a
	}
	sa = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = sa
	*(*int32)(unsafe.Add(a, _consts[1])) = sa
	VZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aqv = int32(*(*int8)(unsafe.Add(a, uint32(VZ)+uint32(_consts[15]))))
	if aqv < 0 {
		aq = sa
		ar = wA
		goto f
	}
	if VZ != 92 {
		aeh = h
		aei = sa
		aej = c
		aek = e
		goto da
	}
	aB = 70
	aT = sa
	aE = wA
	goto h
gP:
	VG = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = VG
	*(*int32)(unsafe.Add(a, _consts[1])) = VG
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(ld) <= 79 {
		goto yn
	}
	if 97 < uint32(ld) {
		goto yo
	}
	if ld != 97 {
		d = ld
		goto a
	}
yp:
	VH = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = VH
	*(*int32)(unsafe.Add(a, _consts[1])) = VH
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if VI&223 != 83 {
		d = VI
		goto a
	}
	VJ = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = VJ
	*(*int32)(unsafe.Add(a, _consts[1])) = VJ
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if wy&223 != 83 {
		d = wy
		goto a
	}
	r8 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = r8
	*(*int32)(unsafe.Add(a, _consts[1])) = r8
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aqt = int32(*(*int8)(unsafe.Add(a, uint32(VK)+uint32(_consts[15]))))
	if aqt < 0 {
		aq = r8
		ar = wy
		goto f
	}
	if VK != 92 {
		ab3 = h
		ab4 = r8
		ab5 = c
		ab6 = e
		goto dB
	}
	aB = 37
	aT = r8
	aE = wy
	goto h
gQ:
	VC = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = VC
	*(*int32)(unsafe.Add(a, _consts[1])) = VC
	VD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if VD&223 != 67 {
		d = VD
		goto a
	}
	VE = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = VE
	*(*int32)(unsafe.Add(a, _consts[1])) = VE
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if wx&223 != 72 {
		d = wx
		goto a
	}
	r7 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = r7
	*(*int32)(unsafe.Add(a, _consts[1])) = r7
	VF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aqs = int32(*(*int8)(unsafe.Add(a, uint32(VF)+uint32(_consts[15]))))
	if aqs < 0 {
		aq = r7
		ar = wx
		goto f
	}
	if VF != 92 {
		abY = h
		abZ = r7
		ab0 = c
		ab1 = e
		goto dC
	}
	aB = 36
	aT = r7
	aE = wx
	goto h
yq:
	if gL == 115 {
		goto gM
	}
	if 117 <= uint32(gL) {
		d = gL
		goto a
	}
	goto gQ
kK:
	if 114 < uint32(gL) {
		goto yq
	}
	if gL != 108 {
		d = gL
		goto a
	}
	goto kM
kL:
	if uint32(gL) < 83 {
		d = gL
		goto a
	}
	if gL == 84 {
		goto gQ
	}
	goto gM
kI:
	switch im - 108 {
	case 0:
		goto gP
	default:
		d = im
		goto a
	case 3:
		goto gN
	}
kH:
	if uint32(im) <= 75 {
		goto yr
	}
	switch im - 76 {
	case 0:
		goto gP
	default:
		d = im
		goto a
	case 3:
		goto gN
	}
yr:
	if im == 65 {
		goto kJ
	}
	d = im
	goto a
gR:
	VL = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = VL
	*(*int32)(unsafe.Add(a, _consts[1])) = VL
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if VM&223 != 78 {
		d = VM
		goto a
	}
	VN = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = VN
	*(*int32)(unsafe.Add(a, _consts[1])) = VN
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if wz&223 != 69 {
		d = wz
		goto a
	}
	r9 = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = r9
	*(*int32)(unsafe.Add(a, _consts[1])) = r9
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aqu = int32(*(*int8)(unsafe.Add(a, uint32(VO)+uint32(_consts[15]))))
	if aqu < 0 {
		aq = r9
		ar = wz
		goto f
	}
	if VO != 92 {
		ab8 = h
		ab9 = r9
		aca = c
		acb = e
		goto dA
	}
	aB = 38
	aT = r9
	aE = wz
	goto h
yo:
	if ld != 111 {
		d = ld
		goto a
	}
	goto gR
yn:
	switch ld - 65 {
	case 0:
		goto yp
	default:
		d = ld
		goto a
	case 14:
		goto gR
	}
gO:
	V0 = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = V0
	*(*int32)(unsafe.Add(a, _consts[1])) = V0
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if wB&223 != 84 {
		d = wB
		goto a
	}
	sb = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = sb
	*(*int32)(unsafe.Add(a, _consts[1])) = sb
	V1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aqw = int32(*(*int8)(unsafe.Add(a, uint32(V1)+uint32(_consts[15]))))
	if aqw < 0 {
		aq = sb
		ar = wB
		goto f
	}
	if V1 != 92 {
		acd = h
		ace = sb
		acf = c
		acg = e
		goto dz
	}
	aB = 39
	aT = sb
	aE = wB
	goto h
yl:
	if uint32(jV) < 83 {
		d = jV
		goto a
	}
	if jV == 84 {
		goto ym
	}
	goto gO
kD:
	if uint32(gM) <= 34 {
		goto ys
	}
	if gM != 39 {
		d = gM
		goto a
	}
	ZM = b + 1
	goto dQ
ys:
	if gM != 34 {
		d = gM
		goto a
	}
	ai0 = b + 1
	goto cd
gS:
	Wc = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[1])) = Wc
	DO = l
	DP = h
	DQ = Wc
	DR = c
	DS = e
	goto bo
yt:
	Wb = b + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Wb
	aqA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aqA != 60 {
		goto gS
	}
	eg = 4
	wO = Wb
	eh = gM
	goto d1
kE:
	if gM != 60 {
		goto yu
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	aqy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aqy == 60 {
		goto yt
	}
	goto gS
yu:
	if gM != 82 {
		d = gM
		goto a
	}
	goto kF
gT:
	Wn = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Wn
	*(*int32)(unsafe.Add(a, _consts[1])) = Wn
	Wo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Wo&223 != 83 {
		d = Wo
		goto a
	}
	Wp = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Wp
	*(*int32)(unsafe.Add(a, _consts[1])) = Wp
	Wq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Wq&223 != 84 {
		d = Wq
		goto a
	}
	Wr = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Wr
	*(*int32)(unsafe.Add(a, _consts[1])) = Wr
	Ws = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ws&223 != 82 {
		d = Ws
		goto a
	}
	Wt = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = Wt
	*(*int32)(unsafe.Add(a, _consts[1])) = Wt
	Wu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Wu&223 != 65 {
		d = Wu
		goto a
	}
	Wv = b + 6
	*(*int32)(unsafe.Add(a, _consts[13])) = Wv
	*(*int32)(unsafe.Add(a, _consts[1])) = Wv
	Ww = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Ww&223 != 67 {
		d = Ww
		goto a
	}
	Wx = b + 7
	*(*int32)(unsafe.Add(a, _consts[13])) = Wx
	*(*int32)(unsafe.Add(a, _consts[1])) = Wx
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if wG&223 != 84 {
		d = wG
		goto a
	}
	sh = b + 8
	*(*int32)(unsafe.Add(a, _consts[13])) = sh
	*(*int32)(unsafe.Add(a, _consts[1])) = sh
	Wy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aqE = int32(*(*int8)(unsafe.Add(a, uint32(Wy)+uint32(_consts[15]))))
	if aqE < 0 {
		aq = sh
		ar = wG
		goto f
	}
	if Wy != 92 {
		ad7 = h
		ad8 = sh
		ad9 = c
		aea = e
		goto dc
	}
	aB = 68
	aT = sh
	aE = wG
	goto h
ea:
	Wh = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Wh
	*(*int32)(unsafe.Add(a, _consts[1])) = Wh
	Wi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Wi&223 != 82 {
		d = Wi
		goto a
	}
	Wj = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = Wj
	*(*int32)(unsafe.Add(a, _consts[1])) = Wj
	Wk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Wk&223 != 65 {
		d = Wk
		goto a
	}
	Wl = b + 4
	*(*int32)(unsafe.Add(a, _consts[13])) = Wl
	*(*int32)(unsafe.Add(a, _consts[1])) = Wl
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if wF&223 != 89 {
		d = wF
		goto a
	}
	sg = b + 5
	*(*int32)(unsafe.Add(a, _consts[13])) = sg
	*(*int32)(unsafe.Add(a, _consts[1])) = sg
	Wm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aqD = int32(*(*int8)(unsafe.Add(a, uint32(Wm)+uint32(_consts[15]))))
	if aqD < 0 {
		aq = sg
		ar = wF
		goto f
	}
	if Wm != 92 {
		abO = h
		abP = sg
		abQ = c
		abR = e
		goto dE
	}
	aB = 34
	aT = sg
	aE = wF
	goto h
gU:
	Wf = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = Wf
	*(*int32)(unsafe.Add(a, _consts[1])) = Wf
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if wE&223 != 68 {
		d = wE
		goto a
	}
	sf = b + 3
	*(*int32)(unsafe.Add(a, _consts[13])) = sf
	*(*int32)(unsafe.Add(a, _consts[1])) = sf
	Wg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aqC = int32(*(*int8)(unsafe.Add(a, uint32(Wg)+uint32(_consts[15]))))
	if aqC < 0 {
		aq = sf
		ar = wE
		goto f
	}
	if Wg != 92 {
		ahC = h
		ahD = sf
		ahE = c
		ahF = e
		goto cw
	}
	aB = 17
	aT = sf
	aE = wE
	goto h
kz:
	if uint32(e1) <= 77 {
		goto yv
	}
	if e1 == 78 {
		goto gU
	}
	if uint32(e1) < 82 {
		d = e1
		goto a
	}
	if e1 == 83 {
		goto kB
	}
	goto ea
yv:
	if e1 != 66 {
		d = e1
		goto a
	}
	goto gT
kA:
	switch e1 - 98 {
	case 0:
		goto gT
	default:
		d = e1
		goto a
	case 12:
		goto gU
	}
kw:
	BW = BT + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = BW
	*(*int32)(unsafe.Add(a, _consts[1])) = BW
	aqF = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aqF+32) <= uint32(BT+2) {
		f = aZ
		g = c
		goto b
	}
	aqG = int32(*(*uint8)(unsafe.Add(a, uint32(BW))))
	BU = 1
	BV = aqG
	goto d9
yw:
	BT = aqI
	BU = 0
	goto d9
kx:
	aqI = *(*int32)(unsafe.Add(a, _consts[1]))
	goto yw
kv:
	if uint32(ow) < 65 {
		C = l
		x = h
		w = aB
		D = aE
		y = c
		E = eM
		F = eN
		O = ev
		G = ci
		H = cj
		z = e
		I = ov
		J = eD
		K = em
		L = ck
		N = ew
		goto e
	}
	if uint32(ow) < 91 {
		goto d7
	}
	if ow != 95 {
		C = l
		x = h
		w = aB
		D = aE
		y = c
		E = eM
		F = eN
		O = ev
		G = ci
		H = cj
		z = e
		I = ov
		J = eD
		K = em
		L = ck
		N = ew
		goto e
	}
	goto d7
yx:
	wJ = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[1])) = wJ
	if 49 <= uint32(ox) {
		yf = l
		bH = h
		cW = ox
		bV = wJ
		bI = c
		bJ = e
		goto bq
	}
	if 25 <= uint32(ox) {
		ei = h
		fM = ox
		ej = wJ
		dW = c
		dX = e
		goto dP
	}
	agA = l
	lo = h
	pa = ox
	lp = wJ
	lq = c
	ajl = ev
	lr = e
	goto cE
b2:
	goto yx
kr:
	WK = wI + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = WK
	WL = wI + 2
	if uint32(wH) <= uint32(WL) {
		f = aZ
		g = c
		goto b
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(WK))))
	if uint32(sj) < 96 {
		goto yy
	}
	WM = sj - 96
	if 31 < uint32(WM) {
		goto b3
	}
	if int32(1)<<(uint(WM)%32)&-134217727 != 0 {
		goto b2
	}
b3:
	BX = 1
	si = WL
	goto d6
yy:
	if uint32(sj) < 65 {
		goto b2
	}
	if uint32(sj) < 91 {
		goto b3
	}
	if sj != 95 {
		goto b2
	}
	goto b3
yz:
	if le != 92 {
		tv = l
		tw = h
		tx = i4
		ty = c
		tz = e
		goto ax
	}
	BX = 0
	ox = 18
	wI = i4
	si = i4
	goto d6
kt:
	if uint32(le) <= 64 {
		goto yA
	}
	if 90 < uint32(le) {
		goto yz
	}
	goto bs
yA:
	if uint32((le-48)&255) < 10 {
		goto bs
	}
	tv = l
	tw = h
	tx = i4
	ty = c
	tz = e
	goto ax
ku:
	if le == 95 {
		goto bs
	}
	tv = l
	tw = h
	tx = i4
	ty = c
	tz = e
	goto ax
kk:
	if wL != 45 {
		zh = wK
		zi = c
		zj = e
		goto aQ
	}
	WN = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = b + WN
	aqK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aqK != 62 {
		br = WN
		goto l
	}
	WO = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = WO
	*(*int32)(unsafe.Add(a, _consts[1])) = b + WO
	aqL = Fn11746(m, 25640724, 25640720)
	a = m.M
	aqM = m.ExcPending
	if aqM != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 1
	o = 390
	p = c
	q = e
	goto d
yB:
	WV = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = WV
	*(*int32)(unsafe.Add(a, _consts[1])) = b + WV
	o = 367
	p = c
	q = e
	goto d
kl:
	if 64 <= uint32(wL) {
		ek = b
		es = wK
		et = c
		eu = e
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	aqN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aqN == 61 {
		goto yB
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	o = 405
	p = c
	q = e
	goto d
d3:
	WU = b + WT + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = WU
	wM = WU
	goto d4
km:
	WR = 3
	WS = b + WR
	*(*int32)(unsafe.Add(a, _consts[1])) = WS
	aqP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aqP != 10 {
		wM = WS
		goto d4
	}
	WT = WR
	goto d3
kn:
	aqR = 1
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(aqR)
	goto ko
kp:
	WW = 59
	goto kq
yC:
	WY = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = WY
	*(*int32)(unsafe.Add(a, _consts[1])) = b + WY
	o = 366
	p = c
	q = e
	goto d
ki:
	if 63 <= uint32(B0) {
		ek = b
		es = BZ
		et = c
		eu = e
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	aqS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aqS == 61 {
		goto yC
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	o = 378
	p = c
	q = e
	goto d
kf:
	if 63 <= uint32(B2) {
		ek = b
		es = B1
		et = c
		eu = e
		goto x
	}
	WZ = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = WZ
	*(*int32)(unsafe.Add(a, _consts[1])) = b + WZ
	o = 391
	p = c
	q = e
	goto d
kg:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	o = 370
	p = c
	q = e
	goto d
yD:
	W1 = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = W1
	W2 = W1
	goto d2
yE:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	aqU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aqU == 62 {
		goto j9
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	o = 374
	p = c
	q = e
	goto d
kc:
	if uint32(wN) < 62 {
		goto yE
	}
	if wN == 62 {
		goto yD
	}
	ek = b
	es = b + 1
	et = c
	eu = e
	goto x
kd:
	eg = 7
	wO = sk
	eh = fk
	goto d1
gV:
	*(*int32)(unsafe.Add(a, _consts[5])) = Xe - b
	Xf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	io = Fn9458(m)
	a = m.M
	aqZ = m.ExcPending
	if aqZ != 0 {
		goto c
	}
	aq0 = 25635608
	aq1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = aq1 + 1
	Xg = *(*int32)(unsafe.Add(a, _consts[5]))
	aq2 = base.B2i32(Xf != 60)
	if Xf != 60 {
		goto yF
	}
	Xh = -4
yG:
	Xi = *(*int32)(unsafe.Add(a, _consts[2]))
	aq3 = int32(*(*uint8)(unsafe.Add(a, uint32(Xi+Xg-2))))
	wR = Xg + Xh - base.B2i32(aq3 == 13)
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = wR
	Xj = aq2 + Xi
	wS = Xj + 3
	sl = 0
yH:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(wS))))
	if base.B2i32(sm != 32)&base.B2i32(sm != 9) == 0 {
		goto yI
	}
	if sm == 39 {
		Xn = 10
		goto gW
	}
	Xm = 4
	if sm == 34 {
		Xn = Xm
		goto gW
	}
	Cb = wS
	Xp = sl + wR
	Xq = Xm
yJ:
	*(*int32)(unsafe.Add(a, _consts[3])) = Xq
	aq4 = Fn9495(m, Cb, Xp)
	a = m.M
	aq5 = m.ExcPending
	if aq5 != 0 {
		goto c
	}
	Xr = 0
	*(*uint8)(unsafe.Add(a, uint32(io)+12)) = uint8(Xr)
	*(*int32)(unsafe.Add(a, uint32(io))) = aq4
	*(*int32)(unsafe.Add(a, uint32(io)+8)) = Xr
	Cc = *(*int32)(unsafe.Add(a, _consts[1]))
	Cd = *(*int32)(unsafe.Add(a, _consts[23]))
	Ce = *(*int32)(unsafe.Add(a, _consts[33]))
	if Cd < Ce {
		goto yK
	}
	Cf = Ce - -64
	Xs = Cd + 1
	if Xs < Cf {
		goto yL
	}
	Xt = Xs
yM:
	Cg = Cf + (Ce^-1+Xt)&-64
	*(*int32)(unsafe.Add(a, _consts[33])) = Cg
	aq7 = 25640748
	Xu = *(*int32)(unsafe.Add(a, _consts[24]))
	aq8 = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if aq8 == 1 {
		goto yN
	}
	arb = Fn9490(m, Xu, 4, Cg, 0)
	a = m.M
	arc = m.ExcPending
	if arc != 0 {
		goto c
	}
	Ch = arb
yO:
	*(*int32)(unsafe.Add(a, _consts[24])) = Ch
	Xv = *(*int32)(unsafe.Add(a, _consts[23]))
	Xw = Xv
	Ci = Ch + Xv<<2
yP:
	*(*int32)(unsafe.Add(a, _consts[22])) = Ci + 4
	*(*int32)(unsafe.Add(a, uint32(Ci))) = io
	*(*int32)(unsafe.Add(a, _consts[23])) = Xw + 1
	oD = *(*int32)(unsafe.Add(a, _consts[1]))
	wT = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(wT) <= uint32(oD) {
		goto yQ
	}
	Xx = wT - oD
	Xy = 0
	sn = Xy
	Cj = Xy
yR:
	Xz = sn + oD
	Ck = int32(*(*uint8)(unsafe.Add(a, uint32(Xz))))
	if base.B2i32(Ck != 32)&base.B2i32(Ck != 9) != 0 {
		goto yS
	}
	XA = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = sn + oD + XA
	if Ck == 9 {
		goto yT
	}
	XB = XA
yU:
	XC = XB | Cj
	Cl = sn + 1
	if Xx != Cl {
		sn = Cl
		Cj = XC
		goto yR
	}
	XD = Cl + oD
	XE = XC
	XF = Xx
yV:
	so = XD
	XG = XF
	XH = base.B2i32(XE == 3)
yW:
	if wT == so {
		goto yX
	}
	wU = *(*int32)(unsafe.Add(a, uint32(io)+4))
	if wT-so <= wU {
		goto at
	}
	Cm = 0
	if wU == Cm {
		Cq = Cm
		goto gX
	}
	Cn = so
	Co = Cb
	XI = wU
yY:
	XJ = int32(*(*uint8)(unsafe.Add(a, uint32(Cn))))
	XK = int32(*(*uint8)(unsafe.Add(a, uint32(Co))))
	if XJ == XK {
		goto yZ
	}
	Cq = XJ - XK
gX:
	if Cq != 0 {
		goto at
	}
	wV = int32(*(*int8)(unsafe.Add(a, uint32(wU+so))))
	if uint32((wV-48)&255) < 10 {
		goto at
	}
	if uint32((wV&-33-65)&255) < 26 {
		goto at
	}
	if wV == 95 {
		goto at
	}
	if wV < 0 {
		goto at
	}
	if XH == 0 {
		goto gY
	}
	ard = *(*int32)(unsafe.Add(a, _consts[27]))
	are = Fn9980(m, ard, 8894741, 0)
	a = m.M
	arf = m.ExcPending
	if arf != 0 {
		goto c
	}
	if h == 0 {
		goto gY
	}
	o = 412
	p = c
	q = e
	goto d
b4:
	Xd = Ca + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Xd
	Xe = Xd
	goto gV
gZ:
	B9 = B8 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = B9
	aqY = int32(*(*uint8)(unsafe.Add(a, uint32(B8)+1)))
	if aqY != 10 {
		Xe = B9
		goto gV
	}
	Ca = B9
	goto b4
g0:
	Xc = wQ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Xc
	aqX = int32(*(*uint8)(unsafe.Add(a, uint32(wQ)+1)))
	switch aqX - 10 {
	case 0:
		goto y0
	default:
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	case 3:
		B8 = Xc
		goto gZ
	}
j7:
	*(*int32)(unsafe.Add(a, _consts[1])) = i5
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	if B7 == 34 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	if uint32((B7-48)&255) < 10 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	oB = B7
	oC = wP
y1:
	if uint32(oB&255) <= 90 {
		goto y2
	}
	Xb = oB & 255
	if uint32(Xb) <= 96 {
		goto y3
	}
	if 122 < base.I32_extend8_s(oB) {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
g1:
	*(*int32)(unsafe.Add(a, _consts[1])) = oC
	if uint32(aV) <= uint32(oC+3) {
		f = aZ
		g = c
		goto b
	}
	aqW = int32(*(*uint8)(unsafe.Add(a, uint32(oC))))
	oB = aqW
	oC = oC + 1
	goto y1
j8:
	*(*int32)(unsafe.Add(a, _consts[1])) = i5
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	if B6 == 39 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	if uint32((B6-48)&255) < 10 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	oz = B6
	oA = wP
y4:
	if uint32(oz&255) <= 90 {
		goto y5
	}
	W9 = oz & 255
	if uint32(W9) <= 96 {
		goto y6
	}
	if 122 < base.I32_extend8_s(oz) {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
g2:
	*(*int32)(unsafe.Add(a, _consts[1])) = oA
	if uint32(aV) <= uint32(oA+3) {
		f = aZ
		g = c
		goto b
	}
	aqV = int32(*(*uint8)(unsafe.Add(a, uint32(oA))))
	oz = aqV
	oA = oA + 1
	goto y4
j5:
	if uint32(in) <= 95 {
		goto y7
	}
	if uint32(in-123) < 5 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	if in == 96 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
g3:
	*(*int32)(unsafe.Add(a, _consts[1])) = i5
	if uint32(aV) <= uint32(i5+2) {
		f = aZ
		g = c
		goto b
	}
	oy = i5
y8:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(oy))))
	if uint32(jW) <= 64 {
		goto y9
	}
	if uint32(jW) <= 95 {
		goto za
	}
	W6 = jW - 96
	if 31 < uint32(W6) {
		goto bg
	}
	if int32(1)<<(uint(W6)%32)&-134217727 != 0 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
bg:
	W7 = oy + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = W7
	if uint32(oy+3) < uint32(aV) {
		oy = W7
		goto y8
	}
	f = aZ
	g = c
	goto b
j6:
	if base.B2i32(in != 32)&base.B2i32(in != 9) != 0 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	B5 = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = B4 + B5
	if uint32(B4+3) < uint32(aV) {
		i5 = i5 + B5
		wP = wP + B5
		goto j4
	}
	f = aZ
	g = c
	goto b
y7:
	if uint32(in) < 65 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	if uint32(in) < 91 {
		goto g3
	}
	if in == 95 {
		goto g3
	}
	dM = eg
	dN = eh
	dO = ci
	dP = cj
	dQ = ck
	goto u
y9:
	if uint32(jW) <= 12 {
		goto zb
	}
	if jW == 13 {
		goto zc
	}
	if 10 <= uint32((jW-48)&255) {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	goto bg
zb:
	if jW != 10 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	Ca = oy
	goto b4
zc:
	B8 = oy
	goto gZ
za:
	if uint32(jW) < 91 {
		goto bg
	}
	if jW != 95 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	goto bg
y5:
	W8 = oz & 255
	if 47 < uint32(W8) {
		goto zd
	}
	if W8 != 39 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	wQ = oA - 1
	goto g0
zd:
	if uint32((oz-58)&255) < 7 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	goto g2
y6:
	if W9 != 95 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	goto g2
y2:
	Xa = oB & 255
	if 47 < uint32(Xa) {
		goto ze
	}
	if Xa != 34 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	wQ = oC - 1
	goto g0
ze:
	if uint32((oB-58)&255) < 7 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	goto g1
y3:
	if Xb != 95 {
		dM = eg
		dN = eh
		dO = ci
		dP = cj
		dQ = ck
		goto u
	}
	goto g1
y0:
	Ca = wQ + 1
	goto b4
yF:
	Xh = -5
	goto yG
yI:
	Xk = 1
	Xl = sl - Xk
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = Xl + wR
	wS = wS + Xk
	sl = Xl
	goto yH
gW:
	Xo = sl + wR - 2
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = Xo
	Cb = Xj - sl + 4
	Xp = Xo
	Xq = Xn
	goto yJ
yK:
	aq6 = *(*int32)(unsafe.Add(a, _consts[22]))
	Xw = Cd
	Ci = aq6
	goto yP
yL:
	Xt = Cf
	goto yM
yN:
	aq9 = Fn9491(m, Xu, 4, Cg, 0)
	a = m.M
	ara = m.ExcPending
	if ara != 0 {
		goto c
	}
	Ch = aq9
	goto yO
yQ:
	so = oD
	XG = 0
	XH = 0
	goto yW
yS:
	XD = Xz
	XE = Cj
	XF = sn
	goto yV
yT:
	XB = 2
	goto yU
yX:
	*(*int32)(unsafe.Add(a, _consts[1])) = Cc
	o = 398
	p = c
	q = e
	goto d
at:
	*(*int32)(unsafe.Add(a, _consts[1])) = Cc
	XM = 398
	if sm == 39 {
		o = XM
		p = c
		q = e
		goto d
	}
	arg = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if arg&1 != 0 {
		o = XM
		p = c
		q = e
		goto d
	}
	arh = *(*int32)(unsafe.Add(a, _consts[10]))
	eB = c + 56
	awa = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(eB))) = awa
	awb = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = awb
	awc = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(eB)+16)) = awc
	awd = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(eB)+36)) = awd
	ari = 25640724
	awe = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(eB)+28)) = awe
	Fn11745(m, ari, 4)
	a = m.M
	awf = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(eB)+72)) = awf
	arj = 25640760
	awg = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(eB)+64)) = awg
	Fn11745(m, arj, 8)
	a = m.M
	ark = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(eB)+60)) = ark
	awh = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(eB)+52)) = awh
	awi = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(eB)+44)) = awi
	Fn11733(m)
	a = m.M
	awj = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(eB)+104)) = awj
	awk = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(eB)+96)) = awk
	awl = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(eB)+112)) = awl
	arl = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(eB)+80)) = arl
	arm = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(eB)+24)) = arm
	arn = 25635604
	awm = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	aro = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(eB)+92)) = aro
	*(*int64)(unsafe.Add(a, uint32(eB)+84)) = base.I64_rotl(awm, int64(32))
	arp = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(eB)+120)) = arp
	arq = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(eB)+124)) = arq
	arr = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(eB)+128)) = arr
	ars = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(eB)+132)) = ars
	oE = 0
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(oE)
	*(*int32)(unsafe.Add(a, _consts[31])) = oE
	art = 1
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(art)
	*(*int64)(unsafe.Add(a, _consts[6])) = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = oE
	aru = *(*int32)(unsafe.Add(a, uint32(ew)))
	if oE < aru {
		goto zf
	}
zg:
	arz = 25636704
	arA = *(*int32)(unsafe.Add(a, _consts[25]))
	XP = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = XP
	sp = XP
	sq = 1
g4:
	XQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = XQ
	Cs = Fn11481(m, c+40, XQ)
	a = m.M
	arB = m.ExcPending
	if arB != 0 {
		goto c
	}
	arC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if arC == 0 {
		goto g5
	}
	XR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	arD = *(*int32)(unsafe.Add(a, uint32(XR)))
	XS = arD - 1
	*(*int32)(unsafe.Add(a, uint32(XR))) = XS
	if XS != 0 {
		goto g5
	}
	arE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn11795(m, arE)
	a = m.M
	arF = m.ExcPending
	if arF != 0 {
		goto c
	}
g5:
	arG = *(*int32)(unsafe.Add(a, _consts[25]))
	if arG != 0 {
		goto zh
	}
	if sp != 0 {
		goto zi
	}
	oF = Cs
zj:
	switch Cs - 398 {
	case 0:
		goto zk
	case 1:
		goto zl
	default:
	}
	if Cs == 0 {
		sr = oF
		goto b5
	}
	Ct = sq
zm:
	if Ct != 0 {
		sp = oF
		sq = Ct
		goto g4
	}
	sr = oF
b5:
	*(*int32)(unsafe.Add(a, _consts[25])) = arA
	Cu = *(*int32)(unsafe.Add(a, _consts[31]))
	XU = base.B2i32(Cu == 0) | base.B2i32(sr != 266)&base.B2i32(sr&-2 != 400)
	if XU != 0 {
		goto zn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Cu
	arI = *(*int32)(unsafe.Add(a, _consts[27]))
	arJ = Fn10001(m, arI, 0, 9242437, c+32)
	a = m.M
	arK = m.ExcPending
	if arK != 0 {
		goto c
	}
	arL = *(*int32)(unsafe.Add(a, _consts[31]))
	XV = arL
zo:
	*(*int32)(unsafe.Add(a, uint32(io)+8)) = XV
	arM = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(io)+12)) = uint8(arM)
	Fn11468(m, c+56)
	a = m.M
	arN = m.ExcPending
	if arN != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = arh
	XW = 0
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(XW)
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(XW)
	if XU != 0 {
		goto zp
	}
	XX = 412
zq:
	if h != 0 {
		goto zr
	}
	XY = 398
zs:
	o = XY
	p = c
	q = e
	goto d
yZ:
	Cp = 1
	XL = XI - Cp
	if XL != 0 {
		Cn = Cn + Cp
		Co = Co + Cp
		XI = XL
		goto yY
	}
	Cq = Cm
	goto gX
gY:
	*(*int32)(unsafe.Add(a, uint32(io)+8)) = XG
	*(*int32)(unsafe.Add(a, _consts[1])) = Cc
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	o = 398
	p = c
	q = e
	goto d
zf:
	Cr = oE
	XN = oE
zt:
	arv = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	arw = *(*int32)(unsafe.Add(a, uint32(arv+Cr)))
	Fn11487(m, arw)
	a = m.M
	arx = m.ExcPending
	if arx != 0 {
		goto c
	}
	XO = XN + 1
	ary = *(*int32)(unsafe.Add(a, uint32(ew)))
	if XO < ary {
		Cr = Cr + 4
		XN = XO
		goto zt
	}
	goto zg
zh:
	Fn9978(m)
	a = m.M
	arH = m.ExcPending
	if arH != 0 {
		goto c
	}
	sr = sp
	goto b5
zi:
	oF = sp
	goto zj
zl:
	Ct = sq - 1
	goto zm
zk:
	XT = sq + 1
	if XT != 0 {
		sp = oF
		sq = XT
		goto g4
	}
	sr = oF
	goto b5
zn:
	XV = Cu
	goto zo
zp:
	XX = 398
	goto zq
zr:
	XY = XX
	goto zs
aX:
	X7 = oG
	X8 = lf
	X9 = 1
	goto dZ
g6:
	X4 = 3
	wY = oG
zu:
	X5 = wY + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = X5
	wZ = wY + 2
	if uint32(aV) <= uint32(wZ) {
		f = aZ
		g = c
		goto b
	}
	arQ = int32(*(*uint8)(unsafe.Add(a, uint32(X5))))
	if arQ&248 != 48 {
		mz = X4
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = wZ
	*(*int32)(unsafe.Add(a, _consts[1])) = wZ
	if uint32(aV) <= uint32(wY+3) {
		f = aZ
		g = c
		goto b
	}
	oI = wZ
zv:
	X6 = int32(*(*uint8)(unsafe.Add(a, uint32(oI))))
	if X6&248 == 48 {
		goto zw
	}
	if X6 == 95 {
		X4 = 15
		wY = oI
		goto zu
	}
	ix = l
	tp = h
	ag2 = oI
	m8 = c
	tq = e
	goto cz
jY:
	switch lf - 111 {
	case 0:
		goto g6
	default:
		goto aX
	case 9:
		goto dY
	}
jX:
	if uint32(lf) <= 78 {
		goto zx
	}
	switch lf - 79 {
	case 0:
		goto g6
	default:
		goto aX
	case 9:
		goto dY
	}
zx:
	if lf == 66 {
		goto jZ
	}
	goto aX
j2:
	Cv = oH + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Cv
	*(*int32)(unsafe.Add(a, _consts[1])) = Cv
	if uint32(oH+2) < uint32(aV) {
		oH = Cv
		goto j1
	}
	f = aZ
	g = c
	goto b
zw:
	Cw = oI + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = Cw
	*(*int32)(unsafe.Add(a, _consts[1])) = Cw
	if uint32(oI+2) < uint32(aV) {
		oI = Cw
		goto zv
	}
	f = aZ
	g = c
	goto b
zy:
	Yn = ip
	Yo = i6
	Yp = w1
	Yq = Ya
	Yr = 1
	goto dW
jR:
	w0 = Cy + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = w0
	*(*int32)(unsafe.Add(a, _consts[1])) = w0
	if uint32(aV) <= uint32(Cy+4) {
		f = aZ
		g = c
		goto b
	}
	arR = int32(*(*uint8)(unsafe.Add(a, uint32(w0))))
	Cx = 1
	ip = w0
	i6 = arR
	goto d0
g7:
	Cx = 0
	Cy = Yb
	goto d0
jS:
	Yb = ip
	goto g7
zz:
	w1 = ip + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = w1
	*(*int32)(unsafe.Add(a, _consts[1])) = w1
	Ya = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+1)))
	if Ya != 95 {
		goto zy
	}
	st = w1
	goto aD
jT:
	if i6 == 46 {
		goto zz
	}
	if i6 != 69 {
		g9 = l
		na = h
		lu = b
		yI = ip
		iy = c
		nb = e
		goto aT
	}
	goto jV
jU:
	if i6 != 95 {
		g9 = l
		na = h
		lu = b
		yI = ip
		iy = c
		nb = e
		goto aT
	}
	Cz = ip + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Cz
	if uint32(aV) <= uint32(ip+2) {
		f = aZ
		g = c
		goto b
	}
	arT = int32(*(*uint8)(unsafe.Add(a, uint32(Cz))))
	arU = int32(*(*uint8)(unsafe.Add(a, uint32(arT)+uint32(_consts[15]))))
	if arU&64 != 0 {
		Yb = Cz
		goto g7
	}
	br = 3
	goto l
jQ:
	CA = oJ + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = CA
	*(*int32)(unsafe.Add(a, _consts[1])) = CA
	if uint32(oJ+2) < uint32(aV) {
		oJ = CA
		goto jP
	}
	f = aZ
	g = c
	goto b
zA:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	CC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(CC) <= 12 {
		goto zB
	}
	switch CC - 13 {
	case 0, 19:
		goto g8
	default:
	}
zC:
	Yj = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[1])) = Yj
	pr = l
	nc = h
	j0 = Yj
	ps = fk
	j1 = c
	pt = eM
	pu = eN
	pG = ev
	pv = ci
	pw = cj
	nd = e
	px = fH
	py = eD
	pz = em
	pA = ck
	pB = ew
	goto aw
jM:
	if w5 != 42 {
		goto bl
	}
	CB = b + 2
	*(*int32)(unsafe.Add(a, _consts[13])) = CB
	*(*int32)(unsafe.Add(a, _consts[1])) = CB
	arY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if arY == 42 {
		goto zA
	}
	pr = l
	nc = h
	j0 = CB
	ps = fk
	j1 = c
	pt = eM
	pu = eN
	pG = ev
	pv = ci
	pw = cj
	nd = e
	px = fH
	py = eD
	pz = em
	pA = ck
	pB = ew
	goto aw
jN:
	if w5 != 61 {
		goto bl
	}
	Yf = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Yf
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Yf
	o = 359
	p = c
	q = e
	goto d
g8:
	Yh = b + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Yh
	if uint32(aV) <= uint32(b+5) {
		f = aZ
		g = c
		goto b
	}
	oK = Yh
zD:
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(oK))))
	if uint32(CD) <= 12 {
		goto zE
	}
	switch CD - 13 {
	case 0, 19:
		goto g9
	default:
		pr = l
		nc = h
		j0 = oK
		ps = fk
		j1 = c
		pt = eM
		pu = eN
		pG = ev
		pv = ci
		pw = cj
		nd = e
		px = fH
		py = eD
		pz = em
		pA = ck
		pB = ew
		goto aw
	}
zB:
	if uint32((CC-9)&255) < 2 {
		goto g8
	}
	goto zC
zF:
	f = aZ
	g = c
	goto b
g9:
	Yi = oK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Yi
	if uint32(oK+2) < uint32(aV) {
		oK = Yi
		goto zD
	}
	goto zF
zE:
	if 1 < uint32((CD-9)&255) {
		pr = l
		nc = h
		j0 = oK
		ps = fk
		j1 = c
		pt = eM
		pu = eN
		pG = ev
		pv = ci
		pw = cj
		nd = e
		px = fH
		py = eD
		pz = em
		pA = ck
		pB = ew
		goto aw
	}
	goto g9
jJ:
	if w6 != 46 {
		zh = ss
		zi = c
		zj = e
		goto aQ
	}
	Yk = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Yk
	arZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if arZ != 46 {
		br = Yk
		goto l
	}
	Yl = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = Yl
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Yl
	o = 404
	p = c
	q = e
	goto d
jK:
	if w6 != 61 {
		ek = b
		es = ss
		et = c
		eu = e
		goto x
	}
	Ym = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Ym
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Ym
	o = 360
	p = c
	q = e
	goto d
jF:
	w7 = CF + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = w7
	*(*int32)(unsafe.Add(a, _consts[1])) = w7
	if uint32(aV) <= uint32(CF+3) {
		f = aZ
		g = c
		goto b
	}
	ar0 = int32(*(*uint8)(unsafe.Add(a, uint32(w7))))
	CE = 1
	i7 = w7
	jX = ar0
	goto dX
ha:
	CE = 0
	CF = Ys
	goto dX
jG:
	if uint32(jX) < 48 {
		st = i7
		goto aD
	}
	if uint32(jX) < 58 {
		goto zG
	}
	if jX != 69 {
		st = i7
		goto aD
	}
	goto dV
zG:
	Ys = i7
	goto ha
jH:
	if jX != 95 {
		st = i7
		goto aD
	}
	CG = i7 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = CG
	if uint32(aV) <= uint32(i7+2) {
		f = aZ
		g = c
		goto b
	}
	ar1 = int32(*(*uint8)(unsafe.Add(a, uint32(CG))))
	if uint32((ar1-48)&255) < 10 {
		Ys = CG
		goto ha
	}
	br = 5
	goto l
dU:
	CH = oL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = CH
	if uint32(aV) <= uint32(oL+3) {
		f = aZ
		g = c
		goto b
	}
	ar2 = int32(*(*uint8)(unsafe.Add(a, uint32(CH))))
	if uint32((ar2-58)&255) < 246 {
		dM = xb
		dN = fk
		dO = w8
		dP = w9
		dQ = xa
		goto u
	}
	Yt = CH
	goto jB
jA:
	if xc != 43 {
		dM = xb
		dN = fk
		dO = w8
		dP = w9
		dQ = xa
		goto u
	}
	goto dU
jE:
	CN = mA + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = CN
	*(*int32)(unsafe.Add(a, _consts[1])) = CN
	if uint32(aV) <= uint32(mA+2) {
		f = aZ
		g = c
		goto b
	}
	CJ = CN
	CL = mA
	mA = CJ
	CK = CL
	goto jD
jy:
	if xe != 45 {
		ek = b
		es = CP
		et = c
		eu = e
		goto x
	}
	Yv = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Yv
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Yv
	o = 380
	p = c
	q = e
	goto d
jz:
	if 63 <= uint32(xe) {
		ek = b
		es = CP
		et = c
		eu = e
		goto x
	}
	Yw = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Yw
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Yw
	ar4 = Fn11746(m, 25640724, 25640720)
	a = m.M
	ar5 = m.ExcPending
	if ar5 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 1
	o = 389
	p = c
	q = e
	goto d
jv:
	YB = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = YB
	*(*int32)(unsafe.Add(a, _consts[1])) = b + YB
	o = 356
	p = c
	q = e
	goto d
ju:
	YA = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = YA
	*(*int32)(unsafe.Add(a, _consts[1])) = b + YA
	o = 379
	p = c
	q = e
	goto d
zH:
	YE = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = YE
	*(*int32)(unsafe.Add(a, _consts[1])) = b + YE
	o = 407
	p = c
	q = e
	goto d
js:
	YD = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = YD
	*(*int32)(unsafe.Add(a, _consts[1])) = b + YD
	o = 358
	p = c
	q = e
	goto d
jr:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	ar8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ar8 == 61 {
		goto zH
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	o = 406
	p = c
	q = e
	goto d
dS:
	asc = *(*int32)(unsafe.Add(a, _consts[2]))
	asd = int32(*(*int8)(unsafe.Add(a, uint32(asc))))
	o = asd
	p = c
	q = e
	goto d
J:
	YG = eq
	dR = 9
zI:
	switch YG&255 - 9 {
	case 0, 23:
		goto zJ
	default:
	case 56, 88:
		goto zK
	case 57, 89:
		goto zL
	case 59, 91:
		goto zM
	case 61, 93:
		goto zN
	case 64, 96:
		goto zO
	case 70, 102:
		goto zP
	case 73, 105:
		goto zQ
	case 74, 106:
		goto zR
	case 76, 108:
		goto zS
	case 77, 109:
		goto zT
	}
s:
	br = 1
	goto l
jm:
	if uint32(eq) <= 68 {
		goto zU
	}
	if uint32(eq) <= 73 {
		goto zV
	}
	if eq == 79 {
		goto J
	}
	if 81 < uint32(eq) {
		goto J
	}
	gA = gv
	eT = c
	gB = e
	goto F
zU:
	if uint32(eq) <= 32 {
		goto zW
	}
	if uint32(eq) < 65 {
		gA = gv
		eT = c
		gB = e
		goto F
	}
	if eq != 67 {
		goto J
	}
	gA = gv
	eT = c
	gB = e
	goto F
zW:
	if eq == 9 {
		goto J
	}
	if eq == 32 {
		goto J
	}
	gA = gv
	eT = c
	gB = e
	goto F
zV:
	switch eq - 70 {
	case 0, 3:
		goto J
	default:
		gA = gv
		eT = c
		gB = e
		goto F
	}
jo:
	if uint32(eq) <= 115 {
		goto zX
	}
	if eq == 116 {
		gA = gv
		eT = c
		gB = e
		goto F
	}
	if 119 <= uint32(eq) {
		gA = gv
		eT = c
		gB = e
		goto F
	}
	goto J
zY:
	if eq&125 != 100 {
		gA = gv
		eT = c
		gB = e
		goto F
	}
	goto J
jn:
	if 98 < uint32(eq) {
		goto zY
	}
	if eq == 84 {
		gA = gv
		eT = c
		gB = e
		goto F
	}
	if uint32((eq-97)&255) < 246 {
		goto J
	}
	gA = gv
	eT = c
	gB = e
	goto F
zX:
	if 113 < uint32(eq) {
		goto J
	}
	gA = gv
	eT = c
	gB = e
	goto F
zL:
	gw = b + dR
	Zx = gw - 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Zx
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(Zx))))
	if uint32(sB) <= 79 {
		goto zZ
	}
	if 105 < uint32(sB) {
		goto z0
	}
	if sB != 105 {
		goto s
	}
z1:
	Zy = gw - 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Zy
	xB = 1
	asZ = int32(*(*uint8)(unsafe.Add(a, uint32(Zy))))
	if asZ&223 != 78 {
		br = xB
		goto l
	}
	Zz = gw - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Zz
	as0 = int32(*(*uint8)(unsafe.Add(a, uint32(Zz))))
	if as0&223 != 65 {
		br = xB
		goto l
	}
	ZA = gw - 4
	*(*int32)(unsafe.Add(a, _consts[1])) = ZA
	as1 = int32(*(*uint8)(unsafe.Add(a, uint32(ZA))))
	if as1&223 != 82 {
		br = xB
		goto l
	}
	ZB = gw - 3
	*(*int32)(unsafe.Add(a, _consts[1])) = ZB
	as2 = int32(*(*uint8)(unsafe.Add(a, uint32(ZB))))
	if as2&223 != 89 {
		br = xB
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = gw - 2
	if uint32(aV) <= uint32(gw-1) {
		f = aZ
		g = c
		goto b
	}
	xC = dR - 1
z2:
	C2 = b + xC
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(C2-1))))
	if uint32(xD) <= 31 {
		goto z3
	}
	if xD == 32 {
		goto hb
	}
	if xD != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = xC
	*(*int32)(unsafe.Add(a, _consts[1])) = C2
	if h == 0 {
		goto hc
	}
	Fn11863(m, 8192, 8938911, 0)
	a = m.M
	as3 = m.ExcPending
	if as3 != 0 {
		goto c
	}
	as4 = *(*int32)(unsafe.Add(a, _consts[25]))
	if as4 == 0 {
		goto hc
	}
	o = 412
	p = c
	q = e
	goto d
zM:
	mD = b + dR
	Zr = mD - 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Zr
	sA = 1
	asS = int32(*(*uint8)(unsafe.Add(a, uint32(Zr))))
	if asS&223 != 79 {
		br = sA
		goto l
	}
	Zs = mD - 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Zs
	asT = int32(*(*uint8)(unsafe.Add(a, uint32(Zs))))
	if asT&223 != 85 {
		br = sA
		goto l
	}
	Zt = mD - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Zt
	asU = int32(*(*uint8)(unsafe.Add(a, uint32(Zt))))
	if asU&223 != 66 {
		br = sA
		goto l
	}
	Zu = mD - 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Zu
	asV = int32(*(*uint8)(unsafe.Add(a, uint32(Zu))))
	if asV&223 != 76 {
		br = sA
		goto l
	}
	Zv = mD - 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Zv
	asW = int32(*(*uint8)(unsafe.Add(a, uint32(Zv))))
	if asW&223 != 69 {
		br = sA
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = mD - 2
	if uint32(aV) <= uint32(mD-1) {
		f = aZ
		g = c
		goto b
	}
	xz = dR - 1
z4:
	C1 = b + xz
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(C1-1))))
	if uint32(xA) <= 31 {
		goto z5
	}
	if xA == 32 {
		goto hd
	}
	if xA != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = xz
	*(*int32)(unsafe.Add(a, _consts[1])) = C1
	if h == 0 {
		goto he
	}
	Fn11863(m, 8192, 8938767, 0)
	a = m.M
	asX = m.ExcPending
	if asX != 0 {
		goto c
	}
	asY = *(*int32)(unsafe.Add(a, _consts[25]))
	if asY == 0 {
		goto he
	}
	o = 412
	p = c
	q = e
	goto d
zN:
	oO = b + dR
	Zm = oO - 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Zm
	xw = 1
	asO = int32(*(*uint8)(unsafe.Add(a, uint32(Zm))))
	if asO&223 != 76 {
		br = xw
		goto l
	}
	Zn = oO - 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Zn
	asP = int32(*(*uint8)(unsafe.Add(a, uint32(Zn))))
	if asP&223 != 79 {
		br = xw
		goto l
	}
	Zo = oO - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Zo
	asQ = int32(*(*uint8)(unsafe.Add(a, uint32(Zo))))
	if asQ&223 != 65 {
		br = xw
		goto l
	}
	Zp = oO - 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Zp
	asR = int32(*(*uint8)(unsafe.Add(a, uint32(Zp))))
	if asR&223 != 84 {
		br = xw
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = oO - 3
	if uint32(aV) <= uint32(oO-2) {
		f = aZ
		g = c
		goto b
	}
	xx = dR - 2
z6:
	C0 = b + xx
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(C0-1))))
	if uint32(xy) <= 31 {
		goto z7
	}
	if xy == 32 {
		goto hf
	}
	if xy != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = xx
	*(*int32)(unsafe.Add(a, _consts[1])) = C0
	o = 382
	p = c
	q = e
	goto d
zO:
	lg = b + dR
	Zd = lg - 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Zd
	sy = 1
	asG = int32(*(*uint8)(unsafe.Add(a, uint32(Zd))))
	if asG&223 != 78 {
		br = sy
		goto l
	}
	Ze = lg - 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Ze
	asH = int32(*(*uint8)(unsafe.Add(a, uint32(Ze))))
	if asH&223 != 84 {
		br = sy
		goto l
	}
	Zf = lg - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Zf
	Zg = int32(*(*uint8)(unsafe.Add(a, uint32(Zf))))
	if Zg&223 != 69 {
		goto z8
	}
	Zi = lg - 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Zi
	asJ = int32(*(*uint8)(unsafe.Add(a, uint32(Zi))))
	if asJ&223 != 71 {
		br = sy
		goto l
	}
	Zj = lg - 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Zj
	asK = int32(*(*uint8)(unsafe.Add(a, uint32(Zj))))
	if asK&223 != 69 {
		br = sy
		goto l
	}
	Zk = lg - 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Zk
	asL = int32(*(*uint8)(unsafe.Add(a, uint32(Zk))))
	if asL&223 != 82 {
		br = sy
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = lg - 1
	if uint32(aV) <= uint32(lg) {
		f = aZ
		g = c
		goto b
	}
	xu = dR
z9:
	CZ = b + xu
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(CZ-1))))
	if uint32(xv) <= 31 {
		goto Aa
	}
	if xv == 32 {
		goto hg
	}
	if xv != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = xu
	*(*int32)(unsafe.Add(a, _consts[1])) = CZ
	if h == 0 {
		goto hh
	}
	Fn11863(m, 8192, 8938696, 0)
	a = m.M
	asM = m.ExcPending
	if asM != 0 {
		goto c
	}
	asN = *(*int32)(unsafe.Add(a, _consts[25]))
	if asN == 0 {
		goto hh
	}
	o = 412
	p = c
	q = e
	goto d
zP:
	mC = b + dR
	Y7 = mC - 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Y7
	sx = 1
	asB = int32(*(*uint8)(unsafe.Add(a, uint32(Y7))))
	if asB&223 != 66 {
		br = sx
		goto l
	}
	Y8 = mC - 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Y8
	asC = int32(*(*uint8)(unsafe.Add(a, uint32(Y8))))
	if asC&223 != 74 {
		br = sx
		goto l
	}
	Y9 = mC - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Y9
	asD = int32(*(*uint8)(unsafe.Add(a, uint32(Y9))))
	if asD&223 != 69 {
		br = sx
		goto l
	}
	Za = mC - 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Za
	asE = int32(*(*uint8)(unsafe.Add(a, uint32(Za))))
	if asE&223 != 67 {
		br = sx
		goto l
	}
	Zb = mC - 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Zb
	asF = int32(*(*uint8)(unsafe.Add(a, uint32(Zb))))
	if asF&223 != 84 {
		br = sx
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = mC - 2
	if uint32(aV) <= uint32(mC-1) {
		f = aZ
		g = c
		goto b
	}
	xr = dR - 1
Ab:
	CX = b + xr
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(CX-1))))
	if uint32(xs) <= 31 {
		goto Ac
	}
	if xs == 32 {
		goto hi
	}
	if xs != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = xr
	*(*int32)(unsafe.Add(a, _consts[1])) = CX
	o = 385
	p = c
	q = e
	goto d
zQ:
	sw = b + dR
	Y3 = sw - 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Y3
	CV = 1
	asv = int32(*(*uint8)(unsafe.Add(a, uint32(Y3))))
	if asv&223 != 69 {
		br = CV
		goto l
	}
	Y4 = sw - 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Y4
	asw = int32(*(*uint8)(unsafe.Add(a, uint32(Y4))))
	if asw&223 != 65 {
		br = CV
		goto l
	}
	Y5 = sw - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Y5
	asx = int32(*(*uint8)(unsafe.Add(a, uint32(Y5))))
	if asx&223 != 76 {
		br = CV
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = sw - 4
	if uint32(aV) <= uint32(sw-3) {
		f = aZ
		g = c
		goto b
	}
	xp = dR - 3
Ad:
	CW = b + xp
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(CW-1))))
	if uint32(xq) <= 31 {
		goto Ae
	}
	if xq == 32 {
		goto hj
	}
	if xq != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = xp
	*(*int32)(unsafe.Add(a, _consts[1])) = CW
	if h == 0 {
		goto Af
	}
	asy = *(*int32)(unsafe.Add(a, _consts[27]))
	asz = Fn9980(m, asy, 8942636, 0)
	a = m.M
	asA = m.ExcPending
	if asA != 0 {
		goto c
	}
	o = 412
	p = c
	q = e
	goto d
zR:
	mB = b + dR
	YX = mB - 7
	*(*int32)(unsafe.Add(a, _consts[1])) = YX
	sv = 1
	asq = int32(*(*uint8)(unsafe.Add(a, uint32(YX))))
	if asq&223 != 84 {
		br = sv
		goto l
	}
	YY = mB - 6
	*(*int32)(unsafe.Add(a, _consts[1])) = YY
	asr = int32(*(*uint8)(unsafe.Add(a, uint32(YY))))
	if asr&223 != 82 {
		br = sv
		goto l
	}
	YZ = mB - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = YZ
	ass = int32(*(*uint8)(unsafe.Add(a, uint32(YZ))))
	if ass&223 != 73 {
		br = sv
		goto l
	}
	Y0 = mB - 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Y0
	ast = int32(*(*uint8)(unsafe.Add(a, uint32(Y0))))
	if ast&223 != 78 {
		br = sv
		goto l
	}
	Y1 = mB - 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Y1
	asu = int32(*(*uint8)(unsafe.Add(a, uint32(Y1))))
	if asu&223 != 71 {
		br = sv
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = mB - 2
	if uint32(aV) <= uint32(mB-1) {
		f = aZ
		g = c
		goto b
	}
	xn = dR - 1
Ag:
	CU = b + xn
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(CU-1))))
	if uint32(xo) <= 31 {
		goto Ah
	}
	if xo == 32 {
		goto hk
	}
	if xo != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = xn
	*(*int32)(unsafe.Add(a, _consts[1])) = CU
	o = 383
	p = c
	q = e
	goto d
zS:
	oN = b + dR
	YS = oN - 7
	*(*int32)(unsafe.Add(a, _consts[1])) = YS
	xk = 1
	asm = int32(*(*uint8)(unsafe.Add(a, uint32(YS))))
	if asm&223 != 78 {
		br = xk
		goto l
	}
	YT = oN - 6
	*(*int32)(unsafe.Add(a, _consts[1])) = YT
	asn = int32(*(*uint8)(unsafe.Add(a, uint32(YT))))
	if asn&223 != 83 {
		br = xk
		goto l
	}
	YU = oN - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = YU
	aso = int32(*(*uint8)(unsafe.Add(a, uint32(YU))))
	if aso&223 != 69 {
		br = xk
		goto l
	}
	YV = oN - 4
	*(*int32)(unsafe.Add(a, _consts[1])) = YV
	asp = int32(*(*uint8)(unsafe.Add(a, uint32(YV))))
	if asp&223 != 84 {
		br = xk
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = oN - 3
	if uint32(aV) <= uint32(oN-2) {
		f = aZ
		g = c
		goto b
	}
	xl = dR - 2
Ai:
	CT = b + xl
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(CT-1))))
	if uint32(xm) <= 31 {
		goto Aj
	}
	if xm == 32 {
		goto hl
	}
	if xm != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = xl
	*(*int32)(unsafe.Add(a, _consts[1])) = CT
	o = 387
	p = c
	q = e
	goto d
zT:
	su = b + dR
	YO = su - 7
	*(*int32)(unsafe.Add(a, _consts[1])) = YO
	CR = 1
	asj = int32(*(*uint8)(unsafe.Add(a, uint32(YO))))
	if asj&223 != 79 {
		br = CR
		goto l
	}
	YP = su - 6
	*(*int32)(unsafe.Add(a, _consts[1])) = YP
	ask = int32(*(*uint8)(unsafe.Add(a, uint32(YP))))
	if ask&223 != 73 {
		br = CR
		goto l
	}
	YQ = su - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = YQ
	asl = int32(*(*uint8)(unsafe.Add(a, uint32(YQ))))
	if asl&223 != 68 {
		br = CR
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = su - 4
	if uint32(aV) <= uint32(su-3) {
		f = aZ
		g = c
		goto b
	}
	xi = dR - 3
Ak:
	CS = b + xi
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(CS-1))))
	if uint32(xj) <= 31 {
		goto Al
	}
	if xj == 32 {
		goto hm
	}
	if xj != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = xi
	*(*int32)(unsafe.Add(a, _consts[1])) = CS
	o = 388
	p = c
	q = e
	goto d
zK:
	oM = b + dR
	YJ = oM - 7
	*(*int32)(unsafe.Add(a, _consts[1])) = YJ
	xf = 1
	asf = int32(*(*uint8)(unsafe.Add(a, uint32(YJ))))
	if asf&223 != 82 {
		br = xf
		goto l
	}
	YK = oM - 6
	*(*int32)(unsafe.Add(a, _consts[1])) = YK
	asg = int32(*(*uint8)(unsafe.Add(a, uint32(YK))))
	if asg&223 != 82 {
		br = xf
		goto l
	}
	YL = oM - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = YL
	ash = int32(*(*uint8)(unsafe.Add(a, uint32(YL))))
	if ash&223 != 65 {
		br = xf
		goto l
	}
	YM = oM - 4
	*(*int32)(unsafe.Add(a, _consts[1])) = YM
	asi = int32(*(*uint8)(unsafe.Add(a, uint32(YM))))
	if asi&223 != 89 {
		br = xf
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = oM - 3
	if uint32(aV) <= uint32(oM-2) {
		f = aZ
		g = c
		goto b
	}
	xg = dR - 2
Am:
	CQ = b + xg
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(CQ-1))))
	if uint32(xh) <= 31 {
		goto An
	}
	if xh == 32 {
		goto hn
	}
	if xh != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = xg
	*(*int32)(unsafe.Add(a, _consts[1])) = CQ
	o = 384
	p = c
	q = e
	goto d
zJ:
	YH = b + dR
	YI = YH - 7
	*(*int32)(unsafe.Add(a, _consts[1])) = YI
	if uint32(aV) <= uint32(YH) {
		f = aZ
		g = c
		goto b
	}
	ase = int32(*(*uint8)(unsafe.Add(a, uint32(YI))))
	YG = ase
	dR = dR + 1
	goto zI
Ao:
	f = aZ
	g = c
	goto b
hn:
	*(*int32)(unsafe.Add(a, _consts[1])) = CQ
	YN = xg + 1
	if uint32(b+YN) < uint32(aV) {
		xg = YN
		goto Am
	}
	goto Ao
An:
	if xh != 9 {
		goto s
	}
	goto hn
Ap:
	f = aZ
	g = c
	goto b
hm:
	*(*int32)(unsafe.Add(a, _consts[1])) = CS
	YR = xi + 1
	if uint32(b+YR) < uint32(aV) {
		xi = YR
		goto Ak
	}
	goto Ap
Al:
	if xj != 9 {
		goto s
	}
	goto hm
Aq:
	f = aZ
	g = c
	goto b
hl:
	*(*int32)(unsafe.Add(a, _consts[1])) = CT
	YW = xl + 1
	if uint32(b+YW) < uint32(aV) {
		xl = YW
		goto Ai
	}
	goto Aq
Aj:
	if xm != 9 {
		goto s
	}
	goto hl
Ar:
	f = aZ
	g = c
	goto b
hk:
	*(*int32)(unsafe.Add(a, _consts[1])) = CU
	Y2 = xn + 1
	if uint32(b+Y2) < uint32(aV) {
		xn = Y2
		goto Ag
	}
	goto Ar
Ah:
	if xo != 9 {
		goto s
	}
	goto hk
As:
	f = aZ
	g = c
	goto b
hj:
	*(*int32)(unsafe.Add(a, _consts[1])) = CW
	Y6 = xp + 1
	if uint32(b+Y6) < uint32(aV) {
		xp = Y6
		goto Ad
	}
	goto As
Ae:
	if xq != 9 {
		goto s
	}
	goto hj
Af:
	o = 382
	p = c
	q = e
	goto d
At:
	f = aZ
	g = c
	goto b
hi:
	*(*int32)(unsafe.Add(a, _consts[1])) = CX
	Zc = xr + 1
	if uint32(b+Zc) < uint32(aV) {
		xr = Zc
		goto Ab
	}
	goto At
Ac:
	if xs != 9 {
		goto s
	}
	goto hi
z8:
	sz = dR - 4
	Zh = Zg
Au:
	xt = Zh & 255
	if uint32(xt) <= 31 {
		goto Av
	}
	if xt != 32 {
		goto Aw
	}
Ax:
	CY = b + sz
	*(*int32)(unsafe.Add(a, _consts[1])) = CY
	if uint32(aV) <= uint32(CY+1) {
		f = aZ
		g = c
		goto b
	}
	asI = int32(*(*uint8)(unsafe.Add(a, uint32(CY))))
	sz = sz + 1
	Zh = asI
	goto Au
Aw:
	if xt != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = sz
	*(*int32)(unsafe.Add(a, _consts[1])) = b + sz
	o = 381
	p = c
	q = e
	goto d
Av:
	if xt != 9 {
		goto s
	}
	goto Ax
Ay:
	f = aZ
	g = c
	goto b
hg:
	*(*int32)(unsafe.Add(a, _consts[1])) = CZ
	Zl = xu + 1
	if uint32(b+Zl) < uint32(aV) {
		xu = Zl
		goto z9
	}
	goto Ay
Aa:
	if xv != 9 {
		goto s
	}
	goto hg
hh:
	o = 381
	p = c
	q = e
	goto d
Az:
	f = aZ
	g = c
	goto b
hf:
	*(*int32)(unsafe.Add(a, _consts[1])) = C0
	Zq = xx + 1
	if uint32(b+Zq) < uint32(aV) {
		xx = Zq
		goto z6
	}
	goto Az
z7:
	if xy != 9 {
		goto s
	}
	goto hf
AA:
	f = aZ
	g = c
	goto b
hd:
	*(*int32)(unsafe.Add(a, _consts[1])) = C1
	Zw = xz + 1
	if uint32(b+Zw) < uint32(aV) {
		xz = Zw
		goto z4
	}
	goto AA
z5:
	if xA != 9 {
		goto s
	}
	goto hd
he:
	o = 382
	p = c
	q = e
	goto d
ho:
	ZD = gw - 6
	*(*int32)(unsafe.Add(a, _consts[1])) = ZD
	xE = 1
	as5 = int32(*(*uint8)(unsafe.Add(a, uint32(ZD))))
	if as5&223 != 79 {
		br = xE
		goto l
	}
	ZE = gw - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = ZE
	as6 = int32(*(*uint8)(unsafe.Add(a, uint32(ZE))))
	if as6&223 != 76 {
		br = xE
		goto l
	}
	ZF = gw - 4
	*(*int32)(unsafe.Add(a, _consts[1])) = ZF
	ZG = int32(*(*uint8)(unsafe.Add(a, uint32(ZF))))
	if ZG&223 != 69 {
		goto AB
	}
	ZI = gw - 3
	*(*int32)(unsafe.Add(a, _consts[1])) = ZI
	as8 = int32(*(*uint8)(unsafe.Add(a, uint32(ZI))))
	if as8&223 != 65 {
		br = xE
		goto l
	}
	ZJ = gw - 2
	*(*int32)(unsafe.Add(a, _consts[1])) = ZJ
	as9 = int32(*(*uint8)(unsafe.Add(a, uint32(ZJ))))
	if as9&223 != 78 {
		br = xE
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = gw - 1
	if uint32(aV) <= uint32(gw) {
		f = aZ
		g = c
		goto b
	}
	xG = dR
AC:
	C4 = b + xG
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(C4-1))))
	if uint32(xH) <= 31 {
		goto AD
	}
	if xH == 32 {
		goto hp
	}
	if xH != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = xG
	*(*int32)(unsafe.Add(a, _consts[1])) = C4
	if h == 0 {
		goto hq
	}
	Fn11863(m, 8192, 8938839, 0)
	a = m.M
	ata = m.ExcPending
	if ata != 0 {
		goto c
	}
	atb = *(*int32)(unsafe.Add(a, _consts[25]))
	if atb == 0 {
		goto hq
	}
	o = 412
	p = c
	q = e
	goto d
z0:
	if sB != 111 {
		goto s
	}
	goto ho
zZ:
	switch sB - 73 {
	case 0:
		goto z1
	default:
		br = 1
		goto l
	case 6:
		goto ho
	}
AE:
	f = aZ
	g = c
	goto b
hb:
	*(*int32)(unsafe.Add(a, _consts[1])) = C2
	ZC = xC + 1
	if uint32(b+ZC) < uint32(aV) {
		xC = ZC
		goto z2
	}
	goto AE
z3:
	if xD != 9 {
		goto s
	}
	goto hb
hc:
	o = 383
	p = c
	q = e
	goto d
AB:
	sC = dR - 3
	ZH = ZG
AF:
	xF = ZH & 255
	if uint32(xF) <= 31 {
		goto AG
	}
	if xF != 32 {
		goto AH
	}
AI:
	C3 = b + sC
	*(*int32)(unsafe.Add(a, _consts[1])) = C3
	if uint32(aV) <= uint32(C3+1) {
		f = aZ
		g = c
		goto b
	}
	as7 = int32(*(*uint8)(unsafe.Add(a, uint32(C3))))
	sC = sC + 1
	ZH = as7
	goto AF
AH:
	if xF != 41 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = sC
	*(*int32)(unsafe.Add(a, _consts[1])) = b + sC
	o = 386
	p = c
	q = e
	goto d
AG:
	if xF != 9 {
		goto s
	}
	goto AI
AJ:
	f = aZ
	g = c
	goto b
hp:
	*(*int32)(unsafe.Add(a, _consts[1])) = C4
	ZK = xG + 1
	if uint32(b+ZK) < uint32(aV) {
		xG = ZK
		goto AC
	}
	goto AJ
AD:
	if xH != 9 {
		goto s
	}
	goto hp
hq:
	o = 386
	p = c
	q = e
	goto d
aN:
	Z2 = 269
	Z3 = *(*int32)(unsafe.Add(a, _consts[12]))
	if Z3 == 0 {
		cS = l
		cN = h
		cO = Z2
		cP = c
		cQ = e
		goto p
	}
	Z4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Z4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Z4
	Z5 = *(*int32)(unsafe.Add(a, uint32(l)))
	Z6 = Z5 + 16
	atv = *(*int32)(unsafe.Add(a, uint32(Z5)+12))
	atw = m.T0[Z3].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+40, c+56, Z6, atv)
	a = m.M
	atx = m.ExcPending
	if atx != 0 {
		goto c
	}
	aty = *(*int32)(unsafe.Add(a, uint32(c)+40))
	sI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	oR = Fn9485(m, sI&-8+24)
	a = m.M
	atz = m.ExcPending
	if atz != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(oR)+12)) = sI
	*(*int32)(unsafe.Add(a, uint32(oR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(oR))) = 94489280513
	Z7 = oR + 16
	if sI != 0 {
		goto AK
	}
AL:
	atA = 0
	*(*uint8)(unsafe.Add(a, uint32(sI+Z7))) = uint8(atA)
	Z8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Z6 != Z8 {
		goto AM
	}
AN:
	xO = *(*int32)(unsafe.Add(a, uint32(l)))
	atC = int32(*(*uint8)(unsafe.Add(a, uint32(xO)+4)))
	if atC&64 != 0 {
		goto hr
	}
	atD = *(*int32)(unsafe.Add(a, uint32(xO)))
	Z9 = atD - 1
	*(*int32)(unsafe.Add(a, uint32(xO))) = Z9
	if Z9 != 0 {
		goto hr
	}
	Fn9438(m, xO)
	a = m.M
	atE = m.ExcPending
	if atE != 0 {
		goto c
	}
hr:
	*(*int32)(unsafe.Add(a, uint32(l))) = oR
	atF = *(*int32)(unsafe.Add(a, uint32(oR)+4))
	if atF&64 != 0 {
		goto AO
	}
	aaa = 262
AP:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aaa
	cS = l
	cN = h
	cO = Z2
	cP = c
	cQ = e
	goto p
b6:
	if uint32(oQ) < uint32(C9) {
		goto AQ
	}
	De = oQ
AR:
	atu = 0
	*(*uint8)(unsafe.Add(a, uint32(De))) = uint8(atu)
	Z1 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(Z1)+12)) = De - Z1 - 16
	goto aN
hs:
	if C8 == 1 {
		goto aN
	}
	sG = ZU
	li = ZV
AS:
	ZW = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	switch ZW - 10 {
	case 0:
		goto ht
	case 1, 2:
		mF = sG
		goto bh
	case 3:
		goto AT
	default:
	}
	if ZW != 92 {
		mF = sG
		goto bh
	}
	oQ = li
	goto b6
bi:
	ZU = xK
	ZV = lh + 17
	goto hs
hu:
	ZT = sF + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = ZT
	xK = ZT
	goto bi
AU:
	atk = int32(*(*uint8)(unsafe.Add(a, uint32(lh)+17)))
	if atk == 10 {
		xK = sF
		goto bi
	}
	goto hu
AV:
	if ZQ != 92 {
		xK = sF
		goto bi
	}
	oQ = oP
	goto b6
AW:
	if mE == 0 {
		goto AX
	}
	ZS = int32(*(*uint8)(unsafe.Add(a, uint32(b+C7)+1)))
	switch ZS - 10 {
	case 0, 3:
		goto AY
	default:
	}
AZ:
	atj = *(*int32)(unsafe.Add(a, uint32(ZS<<2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l))) = atj
	goto aN
ji:
	atc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	C7 = base.B2i32(atc != 39)
	sD = xI
A0:
	atd = int32(*(*uint8)(unsafe.Add(a, uint32(sD))))
	sE = sD + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = sE
	if atd == 39 {
		goto A1
	}
	atf = int32(*(*uint8)(unsafe.Add(a, uint32(sD))))
	if atf != 92 {
		xJ = sE
		goto hv
	}
	if uint32(b1) <= uint32(sE) {
		xJ = sE
		goto hv
	}
	ZR = sD + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = ZR
	xJ = ZR
hv:
	if uint32(xJ) < uint32(b1) {
		sD = xJ
		goto A0
	}
	goto jj
A1:
	ZN = sE - b
	*(*int32)(unsafe.Add(a, _consts[5])) = ZN
	ZO = 2
	mE = ZN - C7 - ZO
	if uint32(mE) < uint32(ZO) {
		goto AW
	}
	lh = Fn9485(m, mE&-8+24)
	a = m.M
	ate = m.ExcPending
	if ate != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(lh)+12)) = mE
	*(*int32)(unsafe.Add(a, uint32(lh)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(lh))) = 94489280513
	oP = lh + 16
	if mE != 0 {
		goto A2
	}
A3:
	ZP = 0
	*(*uint8)(unsafe.Add(a, uint32(oP+mE))) = uint8(ZP)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l))) = lh
	C8 = *(*int32)(unsafe.Add(a, uint32(lh)+12))
	C9 = oP + C8
	sF = *(*int32)(unsafe.Add(a, _consts[0]))
	if C8&1 == ZP {
		ZU = sF
		ZV = oP
		goto hs
	}
	ZQ = int32(*(*uint8)(unsafe.Add(a, uint32(oP))))
	switch ZQ - 10 {
	case 0:
		goto hu
	case 1, 2:
		xK = sF
		goto bi
	case 3:
		goto AU
	default:
		goto AV
	}
A2:
	base.MemoryCopy(m, oP, b+C7+1, mE)
	goto A3
AX:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 6
	atg = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(l))) = atg
	goto aN
AY:
	ath = 25635608
	ati = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = ati + 1
	goto AZ
bh:
	ZY = int32(*(*uint8)(unsafe.Add(a, uint32(li+1))))
	switch ZY - 10 {
	case 0:
		goto hw
	case 1, 2:
		xL = mF
		goto bj
	case 3:
		goto A4
	default:
	}
	if ZY != 92 {
		xL = mF
		goto bj
	}
	oQ = li + 1
	goto b6
ht:
	ZX = sG + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = ZX
	mF = ZX
	goto bh
AT:
	atl = int32(*(*uint8)(unsafe.Add(a, uint32(li+1))))
	if atl == 10 {
		mF = sG
		goto bh
	}
	goto ht
bj:
	Z0 = li + 2
	if Z0 != C9 {
		sG = xL
		li = Z0
		goto AS
	}
	goto aN
hw:
	ZZ = mF + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = ZZ
	xL = ZZ
	goto bj
A4:
	atm = int32(*(*uint8)(unsafe.Add(a, uint32(li+2))))
	if atm == 10 {
		xL = mF
		goto bj
	}
	goto hw
AQ:
	Da = 92
	xM = oQ
	lj = oQ
A5:
	if Da&255 == 92 {
		goto A6
	}
	*(*uint8)(unsafe.Add(a, uint32(lj))) = uint8(Da)
	sH = xM
	xN = lj + 1
hx:
	atp = int32(*(*uint8)(unsafe.Add(a, uint32(sH))))
	switch atp - 10 {
	case 0:
		goto hy
	default:
	case 3:
		goto A7
	}
hz:
	Dd = sH + 1
	if uint32(Dd) < uint32(C9) {
		goto A8
	}
	De = xN
	goto AR
A6:
	Db = xM + 1
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(xM)+1)))
	if base.B2i32(Dc != 92)&base.B2i32(Dc != 39) != 0 {
		atn = 92
		*(*uint8)(unsafe.Add(a, uint32(lj))) = uint8(atn)
		ato = int32(*(*uint8)(unsafe.Add(a, uint32(Db))))
		*(*uint8)(unsafe.Add(a, uint32(lj)+1)) = uint8(ato)
		sH = Db
		xN = lj + 2
		goto hx
	}
	*(*uint8)(unsafe.Add(a, uint32(lj))) = uint8(Dc)
	sH = Db
	xN = lj + 1
	goto hx
hy:
	atr = 25635608
	ats = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = ats + 1
	goto hz
A7:
	atq = int32(*(*uint8)(unsafe.Add(a, uint32(sH)+1)))
	if atq == 10 {
		goto hz
	}
	goto hy
A8:
	att = int32(*(*uint8)(unsafe.Add(a, uint32(Dd))))
	Da = att
	xM = Dd
	lj = xN
	goto A5
AK:
	base.MemoryCopy(m, Z7, aty, sI)
	goto AL
AM:
	Fn9438(m, Z8)
	a = m.M
	atB = m.ExcPending
	if atB != 0 {
		goto c
	}
	goto AN
AO:
	aaa = 6
	goto AP
aW:
	e4 = l
	e5 = h
	e6 = 0
	iq = aV
	hH = mG
	mH = i8
	e7 = fk
	er = c
	e8 = eM
	e9 = eN
	fj = ev
	fa = ci
	fb = cj
	eJ = e
	fc = fH
	fd = eD
	fe = em
	ff = ck
	fg = ew
A9:
	Df = mH & 255
	if uint32(Df) <= 32 {
		goto Ba
	}
	if uint32(Df) <= 36 {
		goto Bb
	}
	aae = mH & 255
	if uint32(aae) < 46 {
		C = e4
		x = e5
		w = e6
		D = e7
		y = er
		E = e8
		F = e9
		O = fj
		G = fa
		H = fb
		z = eJ
		I = fc
		J = fd
		K = fe
		L = ff
		N = fg
		goto e
	}
	if aae == 46 {
		goto Bc
	}
	if uint32(mH&255) < 48 {
		goto Bd
	}
	C = e4
	x = e5
	w = e6
	D = e7
	y = er
	E = e8
	F = e9
	O = fj
	G = fa
	H = fb
	z = eJ
	I = fc
	J = fd
	K = fe
	L = ff
	N = fg
	goto e
Be:
	switch i8 - 13 {
	case 0, 19:
		goto aW
	default:
		tK = mG
		tL = c
		tM = e
		goto av
	}
jg:
	if 12 < uint32(i8) {
		goto Be
	}
	if 2 <= uint32((i8-9)&255) {
		tK = mG
		tL = c
		tM = e
		goto av
	}
	goto aW
jh:
	if uint32(i8) < 37 {
		goto aW
	}
	if i8 != 38 {
		tK = mG
		tL = c
		tM = e
		goto av
	}
	aab = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = aab
	*(*int32)(unsafe.Add(a, _consts[1])) = b + aab
	o = 369
	p = c
	q = e
	goto d
I:
	Dx = g7 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Dx
	if uint32(g6) <= uint32(g7+4) {
		goto Bf
	}
	atY = int32(*(*uint8)(unsafe.Add(a, uint32(Dx))))
	e4 = hM
	e5 = hN
	e6 = hO
	iq = g6
	hH = Dx
	mH = atY
	e7 = hP
	er = g8
	e8 = hQ
	e9 = hR
	fj = h2
	fa = hS
	fb = hT
	eJ = hU
	fc = hV
	fd = hW
	fe = hX
	ff = hY
	fg = hZ
	goto A9
Ba:
	if uint32(Df) <= 12 {
		goto Bg
	}
	switch mH&255 - 13 {
	case 0, 19:
		hM = e4
		hN = e5
		hO = e6
		g6 = iq
		g7 = hH
		hP = e7
		g8 = er
		hQ = e8
		hR = e9
		h2 = fj
		hS = fa
		hT = fb
		hU = eJ
		hV = fc
		hW = fd
		hX = fe
		hY = ff
		hZ = fg
		goto I
	default:
		C = e4
		x = e5
		w = e6
		D = e7
		y = er
		E = e8
		F = e9
		O = fj
		G = fa
		H = fb
		z = eJ
		I = fc
		J = fd
		K = fe
		L = ff
		N = fg
		goto e
	}
Bg:
	if uint32((mH-9)&255) < 2 {
		hM = e4
		hN = e5
		hO = e6
		g6 = iq
		g7 = hH
		hP = e7
		g8 = er
		hQ = e8
		hR = e9
		h2 = fj
		hS = fa
		hT = fb
		hU = eJ
		hV = fc
		hW = fd
		hX = fe
		hY = ff
		hZ = fg
		goto I
	}
	C = e4
	x = e5
	w = e6
	D = e7
	y = er
	E = e8
	F = e9
	O = fj
	G = fa
	H = fb
	z = eJ
	I = fc
	J = fd
	K = fe
	L = ff
	N = fg
	goto e
C:
	aaQ = fq + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aaQ
	aaR = 0
	if uint32(fi) <= uint32(fq+2) {
		f = aaR
		g = eS
		goto b
	}
	sU = aaQ
Bh:
	aaS = int32(*(*uint8)(unsafe.Add(a, uint32(sU))))
	atX = int32(*(*uint8)(unsafe.Add(a, uint32(aaS)+uint32(_consts[14]))))
	if atX&2 != 0 {
		goto Bi
	}
	if aaS == 0 {
		C = fo
		x = fp
		w = fr
		D = fs
		y = eS
		E = ft
		F = fu
		O = fG
		G = fv
		H = fw
		z = fx
		I = fy
		J = fz
		K = fA
		L = fB
		N = fC
		goto e
	}
	hM = fo
	hN = fp
	hO = fr
	g6 = fi
	g7 = sU
	hP = fs
	g8 = eS
	hQ = ft
	hR = fu
	h2 = fG
	hS = fv
	hT = fw
	hU = fx
	hV = fy
	hW = fz
	hX = fA
	hY = fB
	hZ = fC
	goto I
hA:
	Ds = aaH
	Dt = aaJ
	Du = aaI
hB:
	if Dt == 0 {
		goto Bj
	}
	aaO = Ds + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aaO
	Dv = 0
	if uint32(oU) <= uint32(Ds+2) {
		f = Dv
		g = ln
		goto b
	}
	oV = aaO
Bk:
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(oV))))
	atW = int32(*(*uint8)(unsafe.Add(a, uint32(Dw)+uint32(_consts[14]))))
	if atW&64 != 0 {
		goto Bl
	}
	if Dw != 47 {
		goto Bm
	}
	hM = x0
	hN = x1
	hO = x2
	g6 = oU
	g7 = oV
	hP = x3
	g8 = ln
	hQ = x4
	hR = x5
	h2 = zn
	hS = x6
	hT = x7
	hU = x8
	hV = x9
	hW = ya
	hX = yb
	hY = yc
	hZ = yd
	goto I
G:
	x0 = gO
	x1 = gP
	aaH = gQ
	x2 = gR
	oU = gS
	x3 = gT
	aaI = gU
	ln = gV
	x4 = gW
	x5 = gX
	zn = ha
	x6 = gY
	x7 = gZ
	x8 = g0
	x9 = g1
	ya = g2
	yb = g3
	yc = g4
	yd = g5
	aaJ = 0
	goto hA
Bn:
	bs = e4
	bt = e5
	oS = sJ
	dS = e6
	ba = iq
	eK = aaf
	bu = e7
	ir = Dg
	ap = er
	bv = e8
	bw = e9
	bF = fj
	bx = fa
	by = fb
	bd = eJ
	bz = fc
	bA = fd
	bB = fe
	bC = ff
	bD = fg
hC:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	if uint32(hI) <= 31 {
		goto Bo
	}
	if 36 < uint32(hI) {
		goto Bp
	}
	if hI != 32 {
		goto Bq
	}
Br:
	xZ = ir
Bs:
	aaF = xZ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aaF
	aaG = xZ + 2
	if uint32(aaG) < uint32(ba) {
		oS = xZ
		eK = aaG
		ir = aaF
		goto hC
	}
	f = 0
	g = ap
	goto b
Bd:
	sK = hH + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = sK
	if uint32(iq) <= uint32(hH+2) {
		goto Bt
	}
	atI = int32(*(*uint8)(unsafe.Add(a, uint32(sK))))
	switch atI - 42 {
	case 0:
		gO = e4
		gP = e5
		gQ = sK
		gR = e6
		gS = iq
		gT = e7
		gU = sK
		gV = er
		gW = e8
		gX = e9
		ha = fj
		gY = fa
		gZ = fb
		g0 = eJ
		g1 = fc
		g2 = fd
		g3 = fe
		g4 = ff
		g5 = fg
		goto G
	default:
		C = e4
		x = e5
		w = e6
		D = e7
		y = er
		E = e8
		F = e9
		O = fj
		G = fa
		H = fb
		z = eJ
		I = fc
		J = fd
		K = fe
		L = ff
		N = fg
		goto e
	case 5:
		fo = e4
		fp = e5
		fq = sK
		fr = e6
		fi = iq
		fs = e7
		eS = er
		ft = e8
		fu = e9
		fG = fj
		fv = fa
		fw = fb
		fx = eJ
		fy = fc
		fz = fd
		fA = fe
		fB = ff
		fC = fg
		goto C
	}
Bc:
	*(*int32)(unsafe.Add(a, _consts[1])) = hH + 1
	atG = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+1)))
	if atG != 46 {
		C = e4
		x = e5
		w = e6
		D = e7
		y = er
		E = e8
		F = e9
		O = fj
		G = fa
		H = fb
		z = eJ
		I = fc
		J = fd
		K = fe
		L = ff
		N = fg
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = hH + 2
	atH = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+2)))
	if atH != 46 {
		C = e4
		x = e5
		w = e6
		D = e7
		y = er
		E = e8
		F = e9
		O = fj
		G = fa
		H = fb
		z = eJ
		I = fc
		J = fd
		K = fe
		L = ff
		N = fg
		goto e
	}
	mX = er
	mY = eJ
	goto Y
Bu:
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(sJ))))
	if uint32(xP) <= 12 {
		goto Bv
	}
	if xP == 13 {
		goto hD
	}
	if xP == 91 {
		C = e4
		x = e5
		w = e6
		D = e7
		y = er
		E = e8
		F = e9
		O = fj
		G = fa
		H = fb
		z = eJ
		I = fc
		J = fd
		K = fe
		L = ff
		N = fg
		goto e
	}
	fo = e4
	fp = e5
	fq = sJ
	fr = e6
	fi = iq
	fs = e7
	eS = er
	ft = e8
	fu = e9
	fG = fj
	fv = fa
	fw = fb
	fx = eJ
	fy = fc
	fz = fd
	fA = fe
	fB = ff
	fC = fg
	goto C
Bb:
	aad = mH & 255
	if uint32(aad) < 35 {
		C = e4
		x = e5
		w = e6
		D = e7
		y = er
		E = e8
		F = e9
		O = fj
		G = fa
		H = fb
		z = eJ
		I = fc
		J = fd
		K = fe
		L = ff
		N = fg
		goto e
	}
	if aad == 36 {
		mX = er
		mY = eJ
		goto Y
	}
	sJ = hH + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = sJ
	Dg = hH + 2
	if uint32(Dg) < uint32(iq) {
		goto Bu
	}
	f = 0
	g = er
	goto b
hD:
	*(*int32)(unsafe.Add(a, _consts[1])) = Dg
	aaf = hH + 3
	if uint32(aaf) < uint32(iq) {
		goto Bn
	}
	f = 0
	g = er
	goto b
Bv:
	switch xP {
	case 0:
		C = e4
		x = e5
		w = e6
		D = e7
		y = er
		E = e8
		F = e9
		O = fj
		G = fa
		H = fb
		z = eJ
		I = fc
		J = fd
		K = fe
		L = ff
		N = fg
		goto e
	default:
		fo = e4
		fp = e5
		fq = sJ
		fr = e6
		fi = iq
		fs = e7
		eS = er
		ft = e8
		fu = e9
		fG = fj
		fv = fa
		fw = fb
		fx = eJ
		fy = fc
		fz = fd
		fA = fe
		fB = ff
		fC = fg
		goto C
	case 10:
		goto hD
	}
Bt:
	f = 0
	g = er
	goto b
Bw:
	*(*int32)(unsafe.Add(a, _consts[1])) = eK
	if uint32(ba) <= uint32(oS+3) {
		goto Bx
	}
	aaE = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	atU = int32(*(*uint8)(unsafe.Add(a, uint32(aaE)+uint32(_consts[14]))))
	if atU&2 != 0 {
		goto By
	}
	if aaE == 0 {
		C = bs
		x = bt
		w = dS
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	xZ = eK
	goto Bs
hE:
	sS = Dr + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = sS
	*(*int32)(unsafe.Add(a, _consts[1])) = sS
	if uint32(ba) <= uint32(Dr+2) {
		f = 0
		g = ap
		goto b
	}
	aaC = 26
	aaD = int32(*(*uint8)(unsafe.Add(a, uint32(sS))))
	atT = int32(*(*uint8)(unsafe.Add(a, uint32(aaD)+uint32(_consts[14]))))
	if atT&2 == 0 {
		goto Bz
	}
	fo = bs
	fp = bt
	fq = sS
	fr = aaC
	fi = ba
	fs = bu
	eS = ap
	ft = bv
	fu = bw
	fG = bF
	fv = bx
	fw = by
	fx = bd
	fy = bz
	fz = bA
	fA = bB
	fB = bC
	fC = bD
	goto C
BA:
	xT = dS
	xU = aag
BB:
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(xU))))
	atJ = int32(*(*int8)(unsafe.Add(a, uint32(Dh)+uint32(_consts[14]))))
	if atJ < 0 {
		sQ = xT
		sR = xU
		goto aO
	}
	if Dh == 0 {
		C = bs
		x = bt
		w = xT
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	aah = Dh
	aai = xT
	aaj = xU
BC:
	Di = base.B2i32(uint32(aah&255) < 14)
	ll = aai
	mI = aaj
hF:
	if Di == 0 {
		goto BD
	}
	aam = mI + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aam
	aan = mI + 2
	if uint32(ba) <= uint32(aan) {
		goto BE
	}
	dd = aan
	a0 = ll
	mK = mI
	is = aam
BF:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(mK)+1)))
	atK = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[14]))))
	if atK&64 != 0 {
		goto BG
	}
	if uint32(hK) <= 32 {
		goto BH
	}
	if uint32(hK) <= 36 {
		goto BI
	}
	if uint32(hK) < 46 {
		gO = bs
		gP = bt
		gQ = dd
		gR = a0
		gS = ba
		gT = bu
		gU = is
		gV = ap
		gW = bv
		gX = bw
		ha = bF
		gY = bx
		gZ = by
		g0 = bd
		g1 = bz
		g2 = bA
		g3 = bB
		g4 = bC
		g5 = bD
		goto G
	}
	if hK == 46 {
		goto BJ
	}
	if 48 <= uint32(hK) {
		gO = bs
		gP = bt
		gQ = dd
		gR = a0
		gS = ba
		gT = bu
		gU = is
		gV = ap
		gW = bv
		gX = bw
		ha = bF
		gY = bx
		gZ = by
		g0 = bd
		g1 = bz
		g2 = bA
		g3 = bB
		g4 = bC
		g5 = bD
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = dd
	mL = mK + 3
	if uint32(mL) < uint32(ba) {
		goto BK
	}
	f = 0
	g = ap
	goto b
BL:
	*(*int32)(unsafe.Add(a, _consts[1])) = lk
	if uint32(ba) <= uint32(oS+4) {
		goto BM
	}
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	if uint32(xS) <= 12 {
		goto BN
	}
	if xS == 13 {
		goto BO
	}
	if xS == 46 {
		Dr = lk
		goto hE
	}
	fo = bs
	fp = bt
	fq = lk
	fr = dS
	fi = ba
	fs = bu
	eS = ap
	ft = bv
	fu = bw
	fG = bF
	fv = bx
	fw = by
	fx = bd
	fy = bz
	fz = bA
	fA = bB
	fB = bC
	fC = bD
	goto C
BP:
	*(*int32)(unsafe.Add(a, _consts[1])) = eK
	if uint32(ba) <= uint32(oS+3) {
		goto BQ
	}
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if uint32(xR) <= 12 {
		goto BR
	}
	if xR != 42 {
		goto BS
	}
	aag = eK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aag
	if uint32(eK+2) < uint32(ba) {
		goto BA
	}
	f = 0
	g = ap
	goto b
BT:
	*(*int32)(unsafe.Add(a, _consts[1])) = eK
	lk = oS + 3
	if uint32(ba) <= uint32(lk) {
		goto BU
	}
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if uint32(xQ) <= 12 {
		goto BV
	}
	if xQ == 13 {
		hM = bs
		hN = bt
		hO = dS
		g6 = ba
		g7 = eK
		hP = bu
		g8 = ap
		hQ = bv
		hR = bw
		h2 = bF
		hS = bx
		hT = by
		hU = bd
		hV = bz
		hW = bA
		hX = bB
		hY = bC
		hZ = bD
		goto I
	}
	if xQ == 46 {
		goto BL
	}
	fo = bs
	fp = bt
	fq = eK
	fr = dS
	fi = ba
	fs = bu
	eS = ap
	ft = bv
	fu = bw
	fG = bF
	fv = bx
	fw = by
	fx = bd
	fy = bz
	fz = bA
	fA = bB
	fB = bC
	fC = bD
	goto C
BW:
	if hI != 36 {
		goto Bw
	}
	Dr = ir
	goto hE
Bp:
	if uint32(hI) < 46 {
		goto BX
	}
	if hI == 46 {
		goto BT
	}
	if uint32(hI) < 48 {
		goto BP
	}
	fo = bs
	fp = bt
	fq = ir
	fr = dS
	fi = ba
	fs = bu
	eS = ap
	ft = bv
	fu = bw
	fG = bF
	fv = bx
	fw = by
	fx = bd
	fy = bz
	fz = bA
	fA = bB
	fB = bC
	fC = bD
	goto C
Bq:
	if 35 <= uint32(hI) {
		goto BW
	}
	fo = bs
	fp = bt
	fq = ir
	fr = dS
	fi = ba
	fs = bu
	eS = ap
	ft = bv
	fu = bw
	fG = bF
	fv = bx
	fw = by
	fx = bd
	fy = bz
	fz = bA
	fA = bB
	fB = bC
	fC = bD
	goto C
Bo:
	if uint32(hI) <= 9 {
		goto BY
	}
	switch hI - 10 {
	case 0, 3:
		hM = bs
		hN = bt
		hO = dS
		g6 = ba
		g7 = ir
		hP = bu
		g8 = ap
		hQ = bv
		hR = bw
		h2 = bF
		hS = bx
		hT = by
		hU = bd
		hV = bz
		hW = bA
		hX = bB
		hY = bC
		hZ = bD
		goto I
	default:
		fo = bs
		fp = bt
		fq = ir
		fr = dS
		fi = ba
		fs = bu
		eS = ap
		ft = bv
		fu = bw
		fG = bF
		fv = bx
		fw = by
		fx = bd
		fy = bz
		fz = bA
		fA = bB
		fB = bC
		fC = bD
		goto C
	}
BY:
	if hI == 9 {
		goto Br
	}
	if hI == 0 {
		C = bs
		x = bt
		w = dS
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	fo = bs
	fp = bt
	fq = ir
	fr = dS
	fi = ba
	fs = bu
	eS = ap
	ft = bv
	fu = bw
	fG = bF
	fv = bx
	fw = by
	fx = bd
	fy = bz
	fz = bA
	fA = bB
	fB = bC
	fC = bD
	goto C
BX:
	fo = bs
	fp = bt
	fq = ir
	fr = dS
	fi = ba
	fs = bu
	eS = ap
	ft = bv
	fu = bw
	fG = bF
	fv = bx
	fw = by
	fx = bd
	fy = bz
	fz = bA
	fA = bB
	fB = bC
	fC = bD
	goto C
BU:
	f = 0
	g = ap
	goto b
BV:
	switch xQ {
	case 0:
		C = bs
		x = bt
		w = dS
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	default:
		fo = bs
		fp = bt
		fq = eK
		fr = dS
		fi = ba
		fs = bu
		eS = ap
		ft = bv
		fu = bw
		fG = bF
		fv = bx
		fw = by
		fx = bd
		fy = bz
		fz = bA
		fA = bB
		fB = bC
		fC = bD
		goto C
	case 10:
		hM = bs
		hN = bt
		hO = dS
		g6 = ba
		g7 = eK
		hP = bu
		g8 = ap
		hQ = bv
		hR = bw
		h2 = bF
		hS = bx
		hT = by
		hU = bd
		hV = bz
		hW = bA
		hX = bB
		hY = bC
		hZ = bD
		goto I
	}
BQ:
	f = 0
	g = ap
	goto b
BR:
	switch xR {
	case 0:
		C = bs
		x = bt
		w = dS
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	default:
		fo = bs
		fp = bt
		fq = eK
		fr = dS
		fi = ba
		fs = bu
		eS = ap
		ft = bv
		fu = bw
		fG = bF
		fv = bx
		fw = by
		fx = bd
		fy = bz
		fz = bA
		fA = bB
		fB = bC
		fC = bD
		goto C
	case 10:
		hM = bs
		hN = bt
		hO = dS
		g6 = ba
		g7 = eK
		hP = bu
		g8 = ap
		hQ = bv
		hR = bw
		h2 = bF
		hS = bx
		hT = by
		hU = bd
		hV = bz
		hW = bA
		hX = bB
		hY = bC
		hZ = bD
		goto I
	}
BS:
	if xR == 13 {
		hM = bs
		hN = bt
		hO = dS
		g6 = ba
		g7 = eK
		hP = bu
		g8 = ap
		hQ = bv
		hR = bw
		h2 = bF
		hS = bx
		hT = by
		hU = bd
		hV = bz
		hW = bA
		hX = bB
		hY = bC
		hZ = bD
		goto I
	}
	fo = bs
	fp = bt
	fq = eK
	fr = dS
	fi = ba
	fs = bu
	eS = ap
	ft = bv
	fu = bw
	fG = bF
	fv = bx
	fw = by
	fx = bd
	fy = bz
	fz = bA
	fA = bB
	fB = bC
	fC = bD
	goto C
BM:
	f = 0
	g = ap
	goto b
BN:
	switch xS {
	case 0:
		C = bs
		x = bt
		w = dS
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	default:
		fo = bs
		fp = bt
		fq = lk
		fr = dS
		fi = ba
		fs = bu
		eS = ap
		ft = bv
		fu = bw
		fG = bF
		fv = bx
		fw = by
		fx = bd
		fy = bz
		fz = bA
		fA = bB
		fB = bC
		fC = bD
		goto C
	case 10:
		hM = bs
		hN = bt
		hO = dS
		g6 = ba
		g7 = lk
		hP = bu
		g8 = ap
		hQ = bv
		hR = bw
		h2 = bF
		hS = bx
		hT = by
		hU = bd
		hV = bz
		hW = bA
		hX = bB
		hY = bC
		hZ = bD
		goto I
	}
BO:
	hM = bs
	hN = bt
	hO = dS
	g6 = ba
	g7 = lk
	hP = bu
	g8 = ap
	hQ = bv
	hR = bw
	h2 = bF
	hS = bx
	hT = by
	hU = bd
	hV = bz
	hW = bA
	hX = bB
	hY = bC
	hZ = bD
	goto I
BZ:
	f = 0
	g = ap
	goto b
t:
	aaB = dE + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aaB
	if uint32(dE+2) < uint32(ba) {
		xT = dJ
		xU = aaB
		goto BB
	}
	goto BZ
B0:
	if mJ != 47 {
		dE = hJ
		dJ = ll
		goto t
	}
	aaz = hJ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aaz
	aaA = hJ + 2
	if uint32(aaA) < uint32(ba) {
		oS = hJ
		dS = ll
		eK = aaA
		ir = aaz
		goto hC
	}
	f = 0
	g = ap
	goto b
aO:
	dE = sR
	dJ = sQ
	goto t
B1:
	mX = ap
	mY = bd
	goto Y
B2:
	aay = 26
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(xW))))
	atS = int32(*(*int8)(unsafe.Add(a, uint32(Dq)+uint32(_consts[14]))))
	if atS < 0 {
		sQ = aay
		sR = xW
		goto aO
	}
	if Dq != 0 {
		aah = Dq
		aai = aay
		aaj = xW
		goto BC
	}
	goto B1
BE:
	f = 0
	g = ap
	goto b
B3:
	f = 0
	g = ap
	goto b
BD:
	aak = mI + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aak
	if uint32(ba) <= uint32(mI+2) {
		goto B4
	}
	hJ = aak
B5:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if uint32(mJ) <= 13 {
		goto B6
	}
	if 42 < uint32(mJ) {
		goto B0
	}
	if mJ != 42 {
		dE = hJ
		dJ = ll
		goto t
	}
	aal = hJ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aal
	if uint32(hJ+2) < uint32(ba) {
		hJ = aal
		goto B5
	}
	f = 0
	g = ap
	goto b
B4:
	f = 0
	g = ap
	goto b
B6:
	if uint32(mJ) <= 9 {
		goto B7
	}
	switch mJ - 10 {
	case 0, 3:
		goto B8
	default:
		dE = hJ
		dJ = ll
		goto t
	}
B7:
	if mJ == 0 {
		C = bs
		x = bt
		w = ll
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	dE = hJ
	dJ = ll
	goto t
B8:
	Di = 1
	mI = hJ
	goto hF
R:
	aaw = hL + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aaw
	aax = hL + 2
	if uint32(aax) < uint32(ba) {
		dd = aax
		a0 = jb
		mK = hL
		is = aaw
		goto BF
	}
	goto B3
aP:
	x0 = bs
	x1 = bt
	aaH = sN
	x2 = sO
	oU = ba
	x3 = bu
	aaI = sP
	ln = ap
	x4 = bv
	x5 = bw
	zn = bF
	x6 = bx
	x7 = by
	x8 = bd
	x9 = bz
	ya = bA
	yb = bB
	yc = bC
	yd = bD
	aaJ = 1
	goto hA
BG:
	sN = is
	sO = a0
	sP = is
	goto aP
BH:
	if uint32(hK) <= 10 {
		goto B9
	}
	switch hK - 13 {
	case 0, 19:
		jb = a0
		hL = is
		goto R
	default:
		gO = bs
		gP = bt
		gQ = dd
		gR = a0
		gS = ba
		gT = bu
		gU = is
		gV = ap
		gW = bv
		gX = bw
		ha = bF
		gY = bx
		gZ = by
		g0 = bd
		g1 = bz
		g2 = bA
		g3 = bB
		g4 = bC
		g5 = bD
		goto G
	}
B9:
	if hK == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	if uint32(hK) < 9 {
		gO = bs
		gP = bt
		gQ = dd
		gR = a0
		gS = ba
		gT = bu
		gU = is
		gV = ap
		gW = bv
		gX = bw
		ha = bF
		gY = bx
		gZ = by
		g0 = bd
		g1 = bz
		g2 = bA
		g3 = bB
		g4 = bC
		g5 = bD
		goto G
	}
	jb = a0
	hL = is
	goto R
hG:
	oT = xY + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = oT
	*(*int32)(unsafe.Add(a, _consts[1])) = oT
	if uint32(ba) <= uint32(xY+2) {
		f = 0
		g = ap
		goto b
	}
	aau = 26
	aav = int32(*(*uint8)(unsafe.Add(a, uint32(oT))))
	atR = int32(*(*uint8)(unsafe.Add(a, uint32(aav)+uint32(_consts[14]))))
	if atR&4 != 0 {
		goto Ca
	}
	if aav == 0 {
		mX = ap
		mY = bd
		goto Y
	}
	sN = oT
	sO = aau
	sP = xY
	goto aP
Cb:
	*(*int32)(unsafe.Add(a, _consts[1])) = lm
	if uint32(ba) <= uint32(mK+4) {
		goto Cc
	}
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	atQ = int32(*(*uint8)(unsafe.Add(a, uint32(Dp)+uint32(_consts[14]))))
	if atQ&64 != 0 {
		goto Cd
	}
	if Dp == 46 {
		xY = lm
		goto hG
	}
	if Dp == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	gO = bs
	gP = bt
	gQ = dd
	gR = a0
	gS = ba
	gT = bu
	gU = lm
	gV = ap
	gW = bv
	gX = bw
	ha = bF
	gY = bx
	gZ = by
	g0 = bd
	g1 = bz
	g2 = bA
	g3 = bB
	g4 = bC
	g5 = bD
	goto G
Ce:
	*(*int32)(unsafe.Add(a, _consts[1])) = mL
	if uint32(ba) <= uint32(mK+4) {
		goto Cf
	}
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(mL))))
	atP = int32(*(*uint8)(unsafe.Add(a, uint32(Do)+uint32(_consts[14]))))
	if atP&64 != 0 {
		goto Cg
	}
	if Do == 47 {
		goto Ch
	}
	if Do == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	gO = bs
	gP = bt
	gQ = dd
	gR = a0
	gS = ba
	gT = bu
	gU = mL
	gV = ap
	gW = bv
	gX = bw
	ha = bF
	gY = bx
	gZ = by
	g0 = bd
	g1 = bz
	g2 = bA
	g3 = bB
	g4 = bC
	g5 = bD
	goto G
aa:
	Di = 0
	ll = mR
	mI = mS
	goto hF
Ci:
	mN = dd
	gN = aao
	fh = aap
Cj:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(mN)+1)))
	if uint32(gk) <= 32 {
		goto Ck
	}
	if uint32(gk) <= 41 {
		goto Cl
	}
	if uint32(gk) <= 45 {
		goto Cm
	}
	if gk == 46 {
		goto Cn
	}
	if uint32(gk) < 48 {
		goto Co
	}
	dE = gN
	dJ = a0
	goto t
BK:
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if uint32(xV) <= 42 {
		goto Cp
	}
	if xV != 47 {
		gO = bs
		gP = bt
		gQ = dd
		gR = a0
		gS = ba
		gT = bu
		gU = dd
		gV = ap
		gW = bv
		gX = bw
		ha = bF
		gY = bx
		gZ = by
		g0 = bd
		g1 = bz
		g2 = bA
		g3 = bB
		g4 = bC
		g5 = bD
		goto G
	}
	dE = dd
	dJ = a0
	goto t
BJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = dd
	lm = mK + 3
	if uint32(ba) <= uint32(lm) {
		goto Cq
	}
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	atL = int32(*(*uint8)(unsafe.Add(a, uint32(Dj)+uint32(_consts[14]))))
	if atL&64 != 0 {
		sN = dd
		sO = a0
		sP = lm
		goto aP
	}
	if Dj == 46 {
		goto Cb
	}
	if Dj == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	gO = bs
	gP = bt
	gQ = dd
	gR = a0
	gS = ba
	gT = bu
	gU = dd
	gV = ap
	gW = bv
	gX = bw
	ha = bF
	gY = bx
	gZ = by
	g0 = bd
	g1 = bz
	g2 = bA
	g3 = bB
	g4 = bC
	g5 = bD
	goto G
Cr:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if uint32(mM) <= 13 {
		goto Cs
	}
	if uint32(mM) <= 42 {
		goto Ct
	}
	if mM == 91 {
		gO = bs
		gP = bt
		gQ = dd
		gR = a0
		gS = ba
		gT = bu
		gU = dd
		gV = ap
		gW = bv
		gX = bw
		ha = bF
		gY = bx
		gZ = by
		g0 = bd
		g1 = bz
		g2 = bA
		g3 = bB
		g4 = bC
		g5 = bD
		goto G
	}
	dE = dd
	dJ = a0
	goto t
BI:
	if uint32(hK) < 35 {
		gO = bs
		gP = bt
		gQ = dd
		gR = a0
		gS = ba
		gT = bu
		gU = is
		gV = ap
		gW = bv
		gX = bw
		ha = bF
		gY = bx
		gZ = by
		g0 = bd
		g1 = bz
		g2 = bA
		g3 = bB
		g4 = bC
		g5 = bD
		goto G
	}
	if hK == 36 {
		xY = is
		goto hG
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = dd
	if uint32(mK+3) < uint32(ba) {
		goto Cr
	}
	f = 0
	g = ap
	goto b
Cs:
	if uint32(mM) <= 9 {
		goto Cu
	}
	switch mM - 10 {
	case 0, 3:
		goto Cv
	default:
		dE = dd
		dJ = a0
		goto t
	}
Cu:
	if mM == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	dE = dd
	dJ = a0
	goto t
Cv:
	aao = dd + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aao
	aap = dd + 2
	if uint32(aap) < uint32(ba) {
		goto Ci
	}
	f = 0
	g = ap
	goto b
Ct:
	if mM == 42 {
		mR = a0
		mS = dd
		goto aa
	}
	dE = dd
	dJ = a0
	goto t
Cq:
	f = 0
	g = ap
	goto b
Cp:
	if xV == 42 {
		goto Ce
	}
	if xV == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	gO = bs
	gP = bt
	gQ = dd
	gR = a0
	gS = ba
	gT = bu
	gU = dd
	gV = ap
	gW = bv
	gX = bw
	ha = bF
	gY = bx
	gZ = by
	g0 = bd
	g1 = bz
	g2 = bA
	g3 = bB
	g4 = bC
	g5 = bD
	goto G
Cw:
	f = 0
	g = ap
	goto b
hH:
	aas = xX + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aas
	aat = xX + 2
	if uint32(aat) < uint32(ba) {
		mN = xX
		gN = aas
		fh = aat
		goto Cj
	}
	goto Cw
b7:
	xX = Dn
	goto hH
Ck:
	if uint32(gk) <= 10 {
		goto Cx
	}
	if gk == 32 {
		Dn = gN
		goto b7
	}
	if gk != 13 {
		dE = gN
		dJ = a0
		goto t
	}
	jb = a0
	hL = gN
	goto R
Cx:
	if gk == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	if uint32(gk) < 9 {
		goto Cy
	}
	if gk == 10 {
		jb = a0
		hL = gN
		goto R
	}
	Dn = gN
	goto b7
Cy:
	dE = gN
	dJ = a0
	goto t
hI:
	sM = sL + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = sM
	*(*int32)(unsafe.Add(a, _consts[1])) = sM
	if uint32(ba) <= uint32(sL+2) {
		goto Cz
	}
	aaq = 0
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(sM))))
	atO = int32(*(*int8)(unsafe.Add(a, uint32(Dm)+uint32(_consts[14]))))
	if aaq <= atO {
		goto CA
	}
	xW = sL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = xW
	if uint32(sL+3) < uint32(ba) {
		goto B2
	}
	f = aaq
	g = ap
	goto b
CB:
	*(*int32)(unsafe.Add(a, _consts[1])) = ja
	if uint32(ba) <= uint32(mN+4) {
		goto CC
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(ja))))
	if uint32(mQ) <= 13 {
		goto CD
	}
	if uint32(mQ) <= 42 {
		goto CE
	}
	if mQ == 47 {
		Dn = ja
		goto b7
	}
	dE = ja
	dJ = a0
	goto t
CF:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	if uint32(mP) <= 13 {
		goto CG
	}
	if uint32(mP) <= 42 {
		goto CH
	}
	if mP != 46 {
		dE = i9
		dJ = a0
		goto t
	}
	sL = i9
	goto hI
Co:
	*(*int32)(unsafe.Add(a, _consts[1])) = fh
	ja = mN + 3
	if uint32(ba) <= uint32(ja) {
		goto CI
	}
	Dl = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	atN = int32(*(*int8)(unsafe.Add(a, uint32(Dl)+uint32(_consts[14]))))
	if atN < 0 {
		sQ = a0
		sR = fh
		goto aO
	}
	if Dl == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	if 14 <= uint32(Dl) {
		goto CB
	}
	jb = a0
	hL = fh
	goto R
Cn:
	*(*int32)(unsafe.Add(a, _consts[1])) = fh
	i9 = mN + 3
	if uint32(ba) <= uint32(i9) {
		goto CJ
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if uint32(mO) <= 13 {
		goto CK
	}
	if uint32(mO) <= 42 {
		goto CL
	}
	if mO != 46 {
		sQ = a0
		sR = fh
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = i9
	if uint32(mN+4) < uint32(ba) {
		goto CF
	}
	f = 0
	g = ap
	goto b
CM:
	*(*int32)(unsafe.Add(a, _consts[1])) = fh
	if uint32(ba) <= uint32(mN+3) {
		goto CN
	}
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	atM = int32(*(*int8)(unsafe.Add(a, uint32(Dk)+uint32(_consts[14]))))
	if atM < 0 {
		sQ = a0
		sR = fh
		goto aO
	}
	if Dk == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	if 14 <= uint32(Dk) {
		mR = a0
		mS = fh
		goto aa
	}
	xX = fh
	goto hH
Cl:
	if uint32(gk) < 35 {
		goto CO
	}
	if gk == 35 {
		goto CM
	}
	if 37 <= uint32(gk) {
		dE = gN
		dJ = a0
		goto t
	}
	sL = gN
	goto hI
CO:
	dE = gN
	dJ = a0
	goto t
Cm:
	if gk == 42 {
		mR = a0
		mS = gN
		goto aa
	}
	dE = gN
	dJ = a0
	goto t
CN:
	f = 0
	g = ap
	goto b
CJ:
	f = 0
	g = ap
	goto b
CK:
	if uint32(mO) <= 9 {
		goto CP
	}
	switch mO - 10 {
	case 0, 3:
		jb = a0
		hL = fh
		goto R
	default:
		dE = fh
		dJ = a0
		goto t
	}
CP:
	if mO == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	dE = fh
	dJ = a0
	goto t
CL:
	if mO == 42 {
		mR = a0
		mS = fh
		goto aa
	}
	dE = fh
	dJ = a0
	goto t
CI:
	f = 0
	g = ap
	goto b
CG:
	if uint32(mP) <= 9 {
		goto CQ
	}
	switch mP - 10 {
	case 0, 3:
		jb = a0
		hL = i9
		goto R
	default:
		dE = i9
		dJ = a0
		goto t
	}
CQ:
	if mP == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	dE = i9
	dJ = a0
	goto t
CH:
	if mP == 42 {
		mR = a0
		mS = i9
		goto aa
	}
	dE = i9
	dJ = a0
	goto t
CC:
	f = 0
	g = ap
	goto b
CD:
	if uint32(mQ) <= 9 {
		goto CR
	}
	switch mQ - 10 {
	case 0, 3:
		jb = a0
		hL = ja
		goto R
	default:
		dE = ja
		dJ = a0
		goto t
	}
CR:
	if mQ == 0 {
		C = bs
		x = bt
		w = a0
		D = bu
		y = ap
		E = bv
		F = bw
		O = bF
		G = bx
		H = by
		z = bd
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		goto e
	}
	dE = ja
	dJ = a0
	goto t
CE:
	if mQ == 42 {
		mR = a0
		mS = ja
		goto aa
	}
	dE = ja
	dJ = a0
	goto t
Cz:
	f = 0
	g = ap
	goto b
CA:
	if Dm == 0 {
		mX = ap
		mY = bd
		goto Y
	}
	aar = 26
	if 14 <= uint32(Dm) {
		mR = aar
		mS = sM
		goto aa
	}
	jb = aar
	hL = sM
	goto R
Cf:
	f = 0
	g = ap
	goto b
Cg:
	sN = mL
	sO = a0
	sP = mL
	goto aP
Ch:
	jb = a0
	hL = mL
	goto R
Cc:
	f = 0
	g = ap
	goto b
Cd:
	sN = lm
	sO = a0
	sP = lm
	goto aP
Ca:
	gO = bs
	gP = bt
	gQ = oT
	gR = aau
	gS = ba
	gT = bu
	gU = oT
	gV = ap
	gW = bv
	gX = bw
	ha = bF
	gY = bx
	gZ = by
	g0 = bd
	g1 = bz
	g2 = bA
	g3 = bB
	g4 = bC
	g5 = bD
	goto G
Bz:
	if aaD == 0 {
		mX = ap
		mY = bd
		goto Y
	}
	hM = bs
	hN = bt
	hO = aaC
	g6 = ba
	g7 = sS
	hP = bu
	g8 = ap
	hQ = bv
	hR = bw
	h2 = bF
	hS = bx
	hT = by
	hU = bd
	hV = bz
	hW = bA
	hX = bB
	hY = bC
	hZ = bD
	goto I
Bx:
	f = 0
	g = ap
	goto b
By:
	fo = bs
	fp = bt
	fq = eK
	fr = dS
	fi = ba
	fs = bu
	eS = ap
	ft = bv
	fu = bw
	fG = bF
	fv = bx
	fw = by
	fx = bd
	fy = bz
	fz = bA
	fA = bB
	fB = bC
	fC = bD
	goto C
Bj:
	aaK = Du + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aaK
	aaL = 0
	if uint32(oU) <= uint32(Du+2) {
		f = aaL
		g = ln
		goto b
	}
	sT = aaK
CS:
	aaM = int32(*(*uint8)(unsafe.Add(a, uint32(sT))))
	atV = int32(*(*uint8)(unsafe.Add(a, uint32(aaM)+uint32(_consts[14]))))
	if atV&4 != 0 {
		goto CT
	}
	if aaM == 0 {
		C = x0
		x = x1
		w = x2
		D = x3
		y = ln
		E = x4
		F = x5
		O = zn
		G = x6
		H = x7
		z = x8
		I = x9
		J = ya
		K = yb
		L = yc
		N = yd
		goto e
	}
	Ds = sT
	Dt = 1
	goto hB
CT:
	aaN = sT + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aaN
	if uint32(sT+2) < uint32(oU) {
		sT = aaN
		goto CS
	}
	f = aaL
	g = ln
	goto b
Bl:
	aaP = oV + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aaP
	if uint32(oV+2) < uint32(oU) {
		oV = aaP
		goto Bk
	}
	f = Dv
	g = ln
	goto b
Bm:
	if Dw == 0 {
		C = x0
		x = x1
		w = x2
		D = x3
		y = ln
		E = x4
		F = x5
		O = zn
		G = x6
		H = x7
		z = x8
		I = x9
		J = ya
		K = yb
		L = yc
		N = yd
		goto e
	}
	Dt = Dv
	Du = oV
	goto hB
Bi:
	aaT = sU + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aaT
	if uint32(sU+2) < uint32(fi) {
		sU = aaT
		goto Bh
	}
	f = aaR
	g = eS
	goto b
Bf:
	f = 0
	g = g8
	goto b
jc:
	if uint32(fM) <= 30 {
		goto CU
	}
	if uint32(fM) <= 33 {
		goto CV
	}
	switch fM - 34 {
	case 0:
		abO = ei
		abP = ej
		abQ = dW
		abR = dX
		goto dE
	default:
		abT = ei
		abU = ej
		abV = dW
		abW = dX
		goto dD
	case 2:
		abY = ei
		abZ = ej
		ab0 = dW
		ab1 = dX
		goto dC
	}
CU:
	if uint32(fM) <= 27 {
		goto CW
	}
	switch fM - 28 {
	case 0:
		abo = ei
		abp = ej
		abq = dW
		abr = dX
		goto dJ
	default:
		oX = ei
		oY = ej
		oZ = dW
		o0 = dX
		goto ah
	case 2:
		abu = ei
		abv = ej
		abw = dW
		abx = dX
		goto dI
	}
CW:
	switch fM - 25 {
	case 0:
		aaZ = ei
		aa0 = ej
		aa1 = dW
		aa2 = dX
		goto dN
	default:
		mX = dW
		mY = dX
		goto Y
	case 2:
		abj = ei
		abk = ej
		abl = dW
		abm = dX
		goto dK
	}
CV:
	switch fM - 31 {
	case 0:
		abz = ei
		abA = ej
		abB = dW
		abC = dX
		goto dH
	default:
		abD = ei
		abE = ej
		abF = dW
		abG = dX
		goto dG
	case 2:
		abI = ei
		abJ = ej
		abK = dW
		abL = dX
		goto dF
	}
jd:
	if uint32(fM) <= 39 {
		goto CX
	}
	switch fM - 40 {
	case 0:
		aci = ei
		acj = ej
		ack = dW
		acl = dX
		goto dy
	default:
		acn = ei
		aco = ej
		acp = dW
		acq = dX
		goto dx
	case 2:
		o1 = ei
		o2 = ej
		o3 = dW
		o4 = dX
		goto ag
	}
CX:
	switch fM - 37 {
	case 0:
		ab3 = ei
		ab4 = ej
		ab5 = dW
		ab6 = dX
		goto dB
	default:
		ab8 = ei
		ab9 = ej
		aca = dW
		acb = dX
		goto dA
	case 2:
		acd = ei
		ace = ej
		acf = dW
		acg = dX
		goto dz
	}
je:
	switch fM - 43 {
	case 0:
		act = ei
		acu = ej
		acv = dW
		acw = dX
		goto dw
	default:
		acy = ei
		acz = ej
		acA = dW
		acB = dX
		goto dv
	case 2:
		acD = ei
		acE = ej
		acF = dW
		acG = dX
		goto du
	}
i9:
	if uint32(cW) <= 60 {
		goto CY
	}
	if uint32(cW) <= 66 {
		goto CZ
	}
	if uint32(cW) <= 69 {
		goto C0
	}
	switch cW - 70 {
	case 0:
		aeh = bH
		aei = bV
		aej = bI
		aek = bJ
		goto da
	default:
		aem = bH
		aen = bV
		aeo = bI
		aep = bJ
		goto c9
	case 2:
		aer = bH
		aes = bV
		aet = bI
		aeu = bJ
		goto c8
	}
CY:
	if uint32(cW) <= 54 {
		goto C1
	}
	if uint32(cW) <= 57 {
		goto C2
	}
	switch cW - 58 {
	case 0:
		adq = bH
		adr = bV
		ads = bI
		adt = bJ
		goto dk
	default:
		adv = bH
		adw = bV
		adx = bI
		ady = bJ
		goto dj
	case 2:
		adA = bH
		adB = bV
		adC = bI
		adD = bJ
		goto di
	}
C1:
	if uint32(cW) <= 51 {
		goto C3
	}
	switch cW - 52 {
	case 0:
		o5 = bH
		o6 = bV
		o7 = bI
		o8 = bJ
		goto af
	default:
		fD = bH
		fE = bI
		fF = bJ
		goto B
	case 2:
		ac7 = bH
		ac8 = bV
		ac9 = bI
		ada = bJ
		goto do
	}
C3:
	switch cW - 49 {
	case 0:
		goto i7
	default:
		sZ = bH
		s0 = bV
		s1 = bI
		s2 = bJ
		goto aB
	case 2:
		goto i6
	}
C2:
	switch cW - 55 {
	case 0:
	default:
		adg = bH
		adh = bV
		adi = bI
		adj = bJ
		goto dm
	case 2:
		adl = bH
		adm = bV
		adn = bI
		ado = bJ
		goto dl
	}
	atZ = *(*int32)(unsafe.Add(a, _consts[2]))
	adc = bH
	DB = atZ
	add = bV
	ade = bI
	adf = bJ
	goto dn
CZ:
	if uint32(cW) <= 63 {
		goto C4
	}
	switch cW + -64 {
	case 0:
		s3 = bH
		s4 = bV
		s5 = bI
		s6 = bJ
		goto aA
	default:
	case 2:
		s7 = bH
		s8 = bV
		s9 = bI
		ta = bJ
		goto az
	}
	at0 = *(*int32)(unsafe.Add(a, _consts[2]))
	adX = bH
	DC = at0
	adY = bV
	adZ = bI
	ad0 = bJ
	goto de
C4:
	switch cW - 61 {
	case 0:
		adH = bH
		adI = bV
		adJ = bI
		adK = bJ
		goto dh
	default:
		adM = bH
		adN = bV
		adO = bI
		adP = bJ
		goto dg
	case 2:
		adR = bH
		adS = bV
		adT = bI
		adU = bJ
		goto df
	}
C0:
	switch cW - 67 {
	case 0:
		ad2 = bH
		ad3 = bV
		ad4 = bI
		ad5 = bJ
		goto dd
	default:
		ad7 = bH
		ad8 = bV
		ad9 = bI
		aea = bJ
		goto dc
	case 2:
		aec = bH
		aed = bV
		aee = bI
		aef = bJ
		goto db
	}
ja:
	if uint32(cW) <= 78 {
		goto C5
	}
	if uint32(cW) <= 81 {
		goto C6
	}
	switch cW - 82 {
	case 0:
		afd = bH
		afe = bV
		aff = bI
		afg = bJ
		goto cY
	default:
		afi = bH
		afj = bV
		afk = bI
		afl = bJ
		goto cX
	case 2:
		afn = bH
		afo = bV
		afp = bI
		afq = bJ
		goto cW
	}
C5:
	if uint32(cW) <= 75 {
		goto C7
	}
	switch cW - 76 {
	case 0:
		aeL = bH
		aeM = bV
		aeN = bI
		aeO = bJ
		goto c4
	default:
		aeQ = bH
		aeR = bV
		aeS = bI
		aeT = bJ
		goto c3
	case 2:
		aeV = bH
		aeW = bV
		aeX = bI
		aeY = bJ
		goto c2
	}
C7:
	switch cW - 73 {
	case 0:
		aew = bH
		aex = bV
		aey = bI
		aez = bJ
		goto c7
	default:
		aeB = bH
		aeC = bV
		aeD = bI
		aeE = bJ
		goto c6
	case 2:
		aeG = bH
		aeH = bV
		aeI = bI
		aeJ = bJ
		goto c5
	}
C6:
	switch cW - 79 {
	case 0:
		goto i5
	default:
	case 2:
		ae8 = bH
		ae9 = bV
		afa = bI
		afb = bJ
		goto cZ
	}
	at1 = *(*int32)(unsafe.Add(a, _consts[2]))
	ae4 = bH
	DE = at1
	ae5 = bV
	ae6 = bI
	ae7 = bJ
	goto c0
jb:
	if uint32(cW) <= 87 {
		goto C8
	}
	switch cW - 88 {
	case 0:
		tb = yf
		tc = bH
		td = bV
		te = bI
		tf = bJ
		goto ay
	default:
		afK = bH
		afL = bV
		afM = bI
		afN = bJ
		goto cQ
	case 2:
		afP = bH
		afQ = bV
		afR = bI
		afS = bJ
		goto cP
	}
C8:
	switch cW - 85 {
	case 0:
		afs = bH
		aft = bV
		afu = bI
		afv = bJ
		goto cV
	default:
		afx = bH
		afy = bV
		afz = bI
		afA = bJ
		goto cU
	case 2:
		afC = bH
		afD = bV
		afE = bI
		afF = bJ
		goto cT
	}
cR:
	afI = yh + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = afI
	DG = afI
	goto cS
i4:
	aud = int32(*(*uint8)(unsafe.Add(a, uint32(yg+1))))
	if aud == 10 {
		DG = yh
		goto cS
	}
	goto cR
i1:
	yj = Fn9495(m, mZ, DI)
	a = m.M
	aug = m.ExcPending
	if aug != 0 {
		goto c
	}
	tj = yj
	yk = yj
hJ:
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(tj))))
	if DJ != 95 {
		goto C9
	}
	tj = tj + 1
	goto hJ
Da:
	auh = 0
	*(*uint8)(unsafe.Add(a, uint32(yk))) = uint8(auh)
	av7 = Fn11780(m, yj, m0+56)
	a = m.M
	aui = m.ExcPending
	if aui != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(jZ)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(jZ))) = av7
	Fn9438(m, yj)
	a = m.M
	auj = m.ExcPending
	if auj != 0 {
		goto c
	}
	cS = jZ
	cN = th
	cO = 261
	cP = m0
	cQ = ti
	goto p
C9:
	if DJ == 0 {
		goto Da
	}
	*(*uint8)(unsafe.Add(a, uint32(yk))) = uint8(DJ)
	af8 = 1
	tj = tj + af8
	yk = yk + af8
	goto hJ
i0:
	switch yl - 7 {
	case 0:
	default:
		agt = o9
		agu = m1
		agv = m2
		agw = m3
		goto cG
	case 2:
		af9 = o9
		aga = m1
		agb = m2
		agc = m3
		goto cK
	}
	aul = *(*int32)(unsafe.Add(a, _consts[2]))
	DK = aul
	DL = m1
	DM = m2
	DN = m3
	goto bp
iZ:
	if yq == 0 {
		tK = tk
		tL = tl
		tM = tm
		goto av
	}
	gA = tk
	eT = tl
	gB = tm
	goto F
iY:
	switch yr - 13 {
	case 0:
		pc = pb
		pd = m4
		pe = m5
		pf = m6
		pg = m7
		goto ae
	default:
		ls = pb
		ys = m4
		agG = m5
		ph = m6
		E6 = E5
		yt = m7
		goto cA
	case 2:
		ix = pb
		tp = m4
		ag2 = m5
		m8 = m6
		tq = m7
		goto cz
	}
iX:
	switch pa - 19 {
	case 0:
		ahH = lo
		ahI = lp
		ahJ = lq
		ahK = lr
		goto cv
	default:
		pm = lo
		pn = lp
		po = lq
		pp = lr
		goto ad
	case 2:
		ahQ = lo
		ahR = lp
		ahS = lq
		ahT = lr
		goto ct
	}
iJ:
	pi = 0
	tn = agI
	goto cB
iL:
	DX = Fn9495(m, tn, pi)
	a = m.M
	aup = m.ExcPending
	if aup != 0 {
		goto c
	}
	to = DX
	DY = pi
	yv = DX
hK:
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(to))))
	if DZ != 95 {
		goto Db
	}
	agO = 1
	to = to + agO
	DY = DY - agO
	goto hK
Dc:
	auq = 0
	*(*uint8)(unsafe.Add(a, uint32(yv))) = uint8(auq)
	D0 = DY
	jc = DX
	goto iM
Db:
	if DZ == 0 {
		goto Dc
	}
	*(*uint8)(unsafe.Add(a, uint32(yv))) = uint8(DZ)
	agN = 1
	to = to + agN
	yv = yv + agN
	goto hK
iN:
	if D0 != 0 {
		goto Dd
	}
	agP = 0
De:
	*(*int32)(unsafe.Add(a, uint32(ls)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ls))) = agP
	agQ = 260
	if DW != 0 {
		ag1 = agQ
		goto iV
	}
	cS = ls
	cN = ys
	cO = agQ
	cP = ph
	cQ = yt
	goto p
Dd:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	aur = Fn27940(m, jc, ph+56, 2)
	a = m.M
	aus = m.ExcPending
	if aus != 0 {
		goto c
	}
	agP = aur
	goto De
iO:
	aut = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+1)))
	if aut|32 == 98 {
		auu = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+2)))
		agT = jc + 2
		D1 = auu
		goto iP
	}
	agU = jc
	agV = 48
	goto iR
iT:
	*(*int32)(unsafe.Add(a, uint32(agR))) = agZ
	goto iU
Df:
	if D4 != 0 {
		goto Dg
	}
	m9 = tr
Dh:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	auy = Fn27940(m, m9, m8+56, 8)
	a = m.M
	auz = m.ExcPending
	if auz != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = auy
	*(*int32)(unsafe.Add(a, uint32(ix)+8)) = 4
	auA = *(*int32)(unsafe.Add(a, _consts[11]))
	if auA == 0 {
		goto Di
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	D8 = m8 + 56
	zo = float64(0)
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(m9))))
	if D9 != 0 {
		goto Dj
	}
	if D8 == 0 {
		E9 = zo
		goto hL
	}
	ahg = m9
	ajq = zo
Dk:
	*(*int32)(unsafe.Add(a, uint32(D8))) = ahg
	E9 = ajq
hL:
	*(*int32)(unsafe.Add(a, uint32(ix)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(ix))) = E9
	ahh = 261
	if D4 == 0 {
		cS = ix
		cN = tp
		cO = ahh
		cP = m8
		cQ = tq
		goto p
	}
	ahi = ahh
Dl:
	Fn9438(m, m9)
	a = m.M
	auB = m.ExcPending
	if auB != 0 {
		goto c
	}
	cS = ix
	cN = tp
	cO = ahi
	cP = m8
	cQ = tq
	goto p
iH:
	tr = ag6
	D5 = D3
Dm:
	ag7 = int32(*(*uint8)(unsafe.Add(a, uint32(tr))))
	if base.B2i32(ag7 != 95)&base.B2i32(ag7 != 48) != 0 {
		goto Df
	}
	ag8 = 1
	ag9 = D5 - ag8
	if ag9 != 0 {
		tr = tr + ag8
		D5 = ag9
		goto Dm
	}
	goto iI
Dg:
	D6 = Fn9495(m, tr, D5)
	a = m.M
	auw = m.ExcPending
	if auw != 0 {
		goto c
	}
	ts = D6
	yw = D6
hM:
	D7 = int32(*(*uint8)(unsafe.Add(a, uint32(ts))))
	if D7 != 95 {
		goto Dn
	}
	ts = ts + 1
	goto hM
Do:
	aux = 0
	*(*uint8)(unsafe.Add(a, uint32(yw))) = uint8(aux)
	m9 = D6
	goto Dh
Dn:
	if D7 == 0 {
		goto Do
	}
	*(*uint8)(unsafe.Add(a, uint32(yw))) = uint8(D7)
	aha = 1
	ts = ts + aha
	yw = yw + aha
	goto hM
Di:
	ahb = 260
	if D4 != 0 {
		ahi = ahb
		goto Dl
	}
	cS = ix
	cN = tp
	cO = ahb
	cP = m8
	cQ = tq
	goto p
Dj:
	if 248 <= uint32((D9-56)&255) {
		goto Dp
	}
	ahf = m9
	E8 = zo
Dq:
	if D8 == 0 {
		E9 = E8
		goto hL
	}
	ahg = ahf
	ajq = E8
	goto Dk
Dp:
	ahc = m9
	ajo = zo
	ahd = D9
Dr:
	ajp = base.F64_add(base.F64_add(base.F64_mul(ajo, float64(8)), base.F64_convert_i32_u(ahd)), float64(-48))
	Ea = ahc + 1
	ahe = int32(*(*uint8)(unsafe.Add(a, uint32(Ea))))
	if 247 < uint32((ahe-56)&255) {
		ahc = Ea
		ajo = ajp
		ahd = ahe
		goto Dr
	}
	ahf = Ea
	E8 = ajp
	goto Dq
iC:
	pk = 0
	tt = ahl
	goto cy
iE:
	Ef = Fn9495(m, tt, pk)
	a = m.M
	auC = m.ExcPending
	if auC != 0 {
		goto c
	}
	tu = Ef
	Eg = pk
	yA = Ef
hN:
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(tu))))
	if Eh != 95 {
		goto Ds
	}
	ahr = 1
	tu = tu + ahr
	Eg = Eg - ahr
	goto hN
Dt:
	auD = 0
	*(*uint8)(unsafe.Add(a, uint32(yA))) = uint8(auD)
	yB = Eg
	h0 = Ef
	goto iF
Ds:
	if Eh == 0 {
		goto Dt
	}
	*(*uint8)(unsafe.Add(a, uint32(yA))) = uint8(Eh)
	ahq = 1
	tu = tu + ahq
	yA = yA + ahq
	goto hN
hO:
	ahs = pj + 56
	aht = int32(*(*uint8)(unsafe.Add(a, uint32(h0))))
	if aht == 48 {
		goto Du
	}
	Ei = aht
	ahu = h0
Dv:
	if Ei != 0 {
		ahv = Ei
		ahw = ahu
		goto hP
	}
	En = h0
	Fd = Fa
hQ:
	if ahs != 0 {
		goto Dw
	}
Dx:
	*(*int32)(unsafe.Add(a, uint32(lt)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(lt))) = Fd
	ahB = 261
	if Ee == 0 {
		cS = lt
		cN = yx
		cO = ahB
		cP = pj
		cQ = yy
		goto p
	}
	aij = ahB
	goto cm
iG:
	if yB != 8 {
		goto hO
	}
	auE = int32(*(*int8)(unsafe.Add(a, uint32(h0))))
	if 56 <= auE {
		goto hO
	}
	goto co
hP:
	Ej = h0
	Ek = ahv
	El = ahw + 1
	Fc = Fa
	ahx = Ej
	pl = Ek
	yC = El
	Fb = Fc
Dy:
	ahy = pl - 48
	if uint32(ahy&255) < 10 {
		Em = ahy
		goto hR
	}
	if uint32((pl-65)&255) <= 5 {
		goto Dz
	}
	if 5 < uint32((pl-97)&255) {
		goto DA
	}
	Em = pl - 87
hR:
	ajr = base.F64_add(base.F64_mul(Fb, float64(16)), base.F64_convert_i32_u(Em&255))
	ahz = yC + 1
	ahA = int32(*(*uint8)(unsafe.Add(a, uint32(yC))))
	if ahA != 0 {
		Ej = yC
		Ek = ahA
		El = ahz
		Fc = ajr
		ahx = Ej
		pl = Ek
		yC = El
		Fb = Fc
		goto Dy
	}
	En = ahz - 1
	Fd = ajr
	goto hQ
Du:
	auF = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+1)))
	if auF|32 != 120 {
		ahv = 48
		ahw = h0
		goto hP
	}
	auG = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+2)))
	Ei = auG
	ahu = h0 + 2
	goto Dv
Dz:
	Em = pl - 55
	goto hR
DA:
	En = ahx
	Fd = Fb
	goto hQ
Dw:
	*(*int32)(unsafe.Add(a, uint32(ahs))) = En
	goto Dx
iy:
	ah6 = 0
	*(*int32)(unsafe.Add(a, uint32(eC)+56)) = ah6
	*(*int32)(unsafe.Add(a, uint32(eC)+40)) = ah6
	auJ = *(*int32)(unsafe.Add(a, _consts[2]))
	auK = *(*int32)(unsafe.Add(a, _consts[5]))
	auL = m.T0[ah5].(func(*base.Module, int32, int32, int32, int32) int32)(m, eC+40, eC+56, auJ+gl, auK-gl)
	a = m.M
	auM = m.ExcPending
	if auM != 0 {
		goto c
	}
	auN = *(*int32)(unsafe.Add(a, uint32(eC)+40))
	tA = *(*int32)(unsafe.Add(a, uint32(eC)+56))
	tB = Fn9485(m, tA&-8+24)
	a = m.M
	auO = m.ExcPending
	if auO != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(tB)+12)) = tA
	*(*int32)(unsafe.Add(a, uint32(tB)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(tB))) = 94489280513
	ah7 = tB + 16
	if tA != 0 {
		goto DB
	}
DC:
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(eL))) = tB
	auP = 0
	*(*uint8)(unsafe.Add(a, uint32(tA+ah7))) = uint8(auP)
	auQ = *(*int32)(unsafe.Add(a, uint32(eC)+40))
	Fn9438(m, auQ)
	a = m.M
	auR = m.ExcPending
	if auR != 0 {
		goto c
	}
	cS = eL
	cN = gx
	cO = gy
	cP = eC
	cQ = gz
	goto p
DB:
	base.MemoryCopy(m, ah7, auN, tA)
	goto DC
iz:
	auU = int32(*(*uint8)(unsafe.Add(a, uint32(ah8))))
	auV = *(*int32)(unsafe.Add(a, uint32(auU<<2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(eL))) = auV
	cS = eL
	cN = gx
	cO = gy
	cP = eC
	cQ = gz
	goto p
iA:
	base.MemoryCopy(m, ah9, ah8, pq)
	goto iB
ip:
	Es = Fn9495(m, lu, tD)
	a = m.M
	au5 = m.ExcPending
	if au5 != 0 {
		goto c
	}
	tE = Es
	yK = Es
	Et = tD
hS:
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(tE))))
	if Eu != 95 {
		goto DD
	}
	ail = 1
	tE = tE + ail
	Et = Et - ail
	goto hS
DE:
	au6 = 0
	*(*uint8)(unsafe.Add(a, uint32(yK))) = uint8(au6)
	iz = Es
	yL = Et
	goto iq
DD:
	if Eu == 0 {
		goto DE
	}
	*(*uint8)(unsafe.Add(a, uint32(yK))) = uint8(Eu)
	aik = 1
	tE = tE + aik
	yK = yK + aik
	goto hS
is:
	au8 = *(*int32)(unsafe.Add(a, _consts[27]))
	au9 = Fn9980(m, au8, 8716016, 0)
	a = m.M
	ava = m.ExcPending
	if ava != 0 {
		goto c
	}
	if na == 0 {
		ain = yM
		goto it
	}
	if yJ != 0 {
		goto DF
	}
DG:
	*(*int32)(unsafe.Add(a, uint32(g9)+8)) = 0
	o = 412
	p = iy
	q = nb
	goto d
DF:
	Fn9438(m, iz)
	a = m.M
	avb = m.ExcPending
	if avb != 0 {
		goto c
	}
	goto DG
cl:
	aiv = 260
	if yJ == 0 {
		cS = g9
		cN = na
		cO = aiv
		cP = iy
		cQ = nb
		goto p
	}
	aiw = aiv
	goto ix
iu:
	if Er&255 == 48 {
		goto DH
	}
	aio = 10
DI:
	avc = Fn27940(m, iz, iy+56, aio)
	a = m.M
	avd = m.ExcPending
	if avd != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g9)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(g9))) = avc
	goto cl
DH:
	aio = 8
	goto DI
iv:
	Ev = iy + 56
	zp = float64(0)
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if Ew != 0 {
		goto DJ
	}
	if Ev == 0 {
		Ff = zp
		goto hT
	}
	ait = iz
	aju = zp
DK:
	*(*int32)(unsafe.Add(a, uint32(Ev))) = ait
	Ff = aju
hT:
	ajv = Ff
	goto iw
DJ:
	if 248 <= uint32((Ew-56)&255) {
		goto DL
	}
	ais = iz
	Fe = zp
DM:
	if Ev == 0 {
		Ff = Fe
		goto hT
	}
	ait = ais
	aju = Fe
	goto DK
DL:
	aip = iz
	ajs = zp
	aiq = Ew
DN:
	ajt = base.F64_add(base.F64_add(base.F64_mul(ajs, float64(8)), base.F64_convert_i32_u(aiq)), float64(-48))
	Ex = aip + 1
	air = int32(*(*uint8)(unsafe.Add(a, uint32(Ex))))
	if 247 < uint32((air-56)&255) {
		aip = Ex
		ajs = ajt
		aiq = air
		goto DN
	}
	ais = Ex
	Fe = ajt
	goto DM
aS:
	if uint32(ne) < uint32(yN) {
		goto DO
	}
	avq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j1)+16)) = avq
	avr = *(*int32)(unsafe.Add(a, _consts[27]))
	avs = Fn10001(m, avr, 0, 8432420, j1+16)
	a = m.M
	avt = m.ExcPending
	if avt != 0 {
		goto c
	}
	if nc != 0 {
		goto DP
	}
	avu = *(*int32)(unsafe.Add(a, _consts[1]))
	tH = avu
DQ:
	lv = *(*int32)(unsafe.Add(a, _consts[2]))
	nf = tH - lv
	*(*int32)(unsafe.Add(a, _consts[5])) = nf
	if uint32(tH) <= uint32(lv) {
		goto hU
	}
	yO = *(*int32)(unsafe.Add(a, _consts[0]))
	if nf&1 != 0 {
		goto DR
	}
	aiA = yO
	aiB = lv
DS:
	if tH-1 == lv {
		goto hU
	}
	pC = aiB
	yP = aiA
DT:
	avx = int32(*(*uint8)(unsafe.Add(a, uint32(pC))))
	switch avx - 10 {
	case 0:
		goto hV
	default:
		tI = yP
	case 3:
		goto DU
	}
hW:
	avz = int32(*(*uint8)(unsafe.Add(a, uint32(pC+1))))
	switch avz - 10 {
	case 0:
		goto hX
	default:
		EB = tI
	case 3:
		goto DV
	}
hY:
	aiE = pC + 2
	if aiE != tH {
		pC = aiE
		yP = EB
		goto DT
	}
hU:
	if uint32(Ey) < 3 {
		yR = pr
		tP = nc
		yS = ne
		yT = ps
		tQ = j1
		yU = pt
		yV = pu
		zq = pG
		yW = pv
		yX = pw
		tR = nd
		yY = px
		yZ = py
		y0 = pz
		y1 = pA
		y2 = pB
		goto aR
	}
	tJ = Fn9485(m, nf&-8+24)
	a = m.M
	avB = m.ExcPending
	if avB != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(tJ)+12)) = nf
	*(*int32)(unsafe.Add(a, uint32(tJ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(tJ))) = 94489280513
	aiF = tJ + 16
	if nf != 0 {
		goto DW
	}
DX:
	*(*int32)(unsafe.Add(a, _consts[10])) = tJ
	avC = 0
	*(*uint8)(unsafe.Add(a, uint32(aiF+nf))) = uint8(avC)
	aiG = pr
	EC = nc
	aiH = ne
	aiI = ps
	ED = j1
	aiJ = pt
	aiK = pu
	ajw = pG
	aiL = pv
	aiM = pw
	EE = nd
	aiN = px
	aiO = py
	aiP = pz
	aiQ = pA
	aiR = pB
	goto ch
in:
	avp = int32(*(*uint8)(unsafe.Add(a, uint32(jd))))
	if avp == 47 {
		ne = jd
		goto aS
	}
	if uint32(jd) < uint32(yN) {
		goto io
	}
	ne = jd
	goto aS
DO:
	aiy = ne + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aiy
	tH = aiy
	goto DQ
DP:
	o = 412
	p = j1
	q = nd
	goto d
DR:
	avv = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	switch avv - 10 {
	case 0:
		goto hZ
	default:
		EA = yO
	case 3:
		goto DY
	}
h0:
	aiA = EA
	aiB = lv + 1
	goto DS
hZ:
	aiz = yO + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = aiz
	EA = aiz
	goto h0
DY:
	avw = int32(*(*uint8)(unsafe.Add(a, uint32(lv)+1)))
	if avw == 10 {
		EA = yO
		goto h0
	}
	goto hZ
hV:
	aiC = yP + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = aiC
	tI = aiC
	goto hW
DU:
	avy = int32(*(*uint8)(unsafe.Add(a, uint32(pC+1))))
	if avy == 10 {
		tI = yP
		goto hW
	}
	goto hV
hX:
	aiD = tI + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = aiD
	EB = aiD
	goto hY
DV:
	avA = int32(*(*uint8)(unsafe.Add(a, uint32(pC+2))))
	if avA == 10 {
		EB = tI
		goto hY
	}
	goto hX
DW:
	base.MemoryCopy(m, aiF, lv, nf)
	goto DX
cg:
	*(*int32)(unsafe.Add(a, _consts[1])) = tO
	EF = tO
	goto cf
ij:
	switch aiX - 10 {
	case 0, 3:
		goto cg
	default:
		goto ik
	}
DZ:
	ng = lw
	goto ab
ac:
	if uint32(lw) < uint32(b1) {
		j2 = lw
		goto id
	}
	goto DZ
ih:
	if uint32(b1) <= uint32(je) {
		lw = je
		goto ac
	}
	ai7 = j2 + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = ai7
	lw = ai7
	goto ac
ig:
	ai6 = int32(*(*uint8)(unsafe.Add(a, uint32(je))))
	EJ = base.I32_extend8_s(ai6)
	if EJ < 0 {
		ng = j2
		goto ab
	}
	if uint32((ai6&-33-65)&255) < 26 {
		ng = j2
		goto ab
	}
	if EJ == 95 {
		ng = j2
		goto ab
	}
	if EJ&255 != 123 {
		lw = je
		goto ac
	}
	ng = j2
	goto ab
ie:
	ai3 = je - b
	*(*int32)(unsafe.Add(a, _consts[5])) = ai3
	if ai2 != 34 {
		goto D0
	}
	ai4 = -2
D1:
	avR = Fn11485(m, l, b+base.B2i32(ai2 != 34)+1, ai4+ai3, 34)
	a = m.M
	avS = m.ExcPending
	if avS != 0 {
		goto c
	}
	if avR == 0 {
		goto D2
	}
	if h != 0 {
		goto D3
	}
	ai5 = 269
D4:
	o = ai5
	p = c
	q = e
	goto d
D0:
	ai4 = -3
	goto D1
D2:
	cS = l
	cN = h
	cO = 269
	cP = c
	cQ = e
	goto p
D3:
	ai5 = 412
	goto D4
h9:
	*(*int32)(unsafe.Add(a, uint32(tS))) = EM + 24
	pE = EM
	goto ic
ia:
	EN = ajc
	goto ib
b9:
	ajg = zl + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = ajg
	EP = ajg
	goto ca
h7:
	av3 = int32(*(*uint8)(unsafe.Add(a, uint32(zk+1))))
	if av3 == 10 {
		EP = zl
		goto ca
	}
	goto b9
h8:
	av4 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[aji].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, 397, e, b, ajf, av4)
	a = m.M
	av5 = m.ExcPending
	if av5 != 0 {
		goto c
	}
	goto cb
	goto cb
}
