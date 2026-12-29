//go:build !arm64 && !amd64

package p9

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p8"
	"unsafe"
)

func Fn2738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dR, x6, g, x7, lP, lQ, x8, gn, x9, ya, lR, lS, yb, aG, lT, lU int32
	var lV, lW, lX, yc, gp, gq, gr, gs, yd, gt, p, lY, ye, yf, lZ, yg int32
	var yh, yi, yj, yk, yl, ym, yn, q, yo, l2, gu, j, t, yp, yq, yr int32
	var c, ys, yt, gv, yu, gw, yv, yw, yx, gx, yy, yz, yA, h, yB, yC int32
	var f, yD, gy, au, av, yE, aw, yF, ax, yG, ay, yH, aH, yI, aI, yJ int32
	var aJ, yK, aK, yL, aL, yM, bd, yN, yO, yP, yQ, yR, l3, yS, yT, yU int32
	var yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7, y8, y9, za int32
	var l4, zb, zc, zd, ze, zf, zg, zh, zi, zj, l5, zk, zl, zm, zn, zo int32
	var zp, zq, zr, zs, l6, zt, zu, zv, zw, zx, zy, l7, l8, aM, zz, zA int32
	var zB, l9, gz, zC, zD, gA, ma, zE, zF, zG, mb, zH, zI, zJ, aT, zK int32
	var gB, zL, zM, zN, zO, zP, mc, zQ, s, zR, md, zS, b, zT, zU, zV int32
	var bI, zW, zX, zY, zZ, me, mf, be, cj, z0, z1, z2, z3, z4, z5, mg int32
	var z6, z7, z8, z9, D, Aa, e, mh, mi, Ab, mj, dS, mk, ml, Ac, Ad int32
	var Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, dT, gC, mm, mn, mo, ck, gD, cl int32
	var mp, mq, mr, ms, mt, gE, mu, mv, mw, Am, dU, mx, An, cm, cn, co int32
	var my, mz, Ao, dV, mA, mB, Ap, Aq, Ar, mC, As, At, Au, Av, Aw, bf int32
	var bJ, bg, Ax, Ay, Az, dW, gF, mD, mE, mF, cp, gG, cq, mG, mH, mI int32
	var mJ, mK, gH, mL, mM, mN, AA, dX, mO, AB, cr, cs, ct, mP, mQ, AC int32
	var dY, mR, mS, AD, AE, AF, mT, AG, AH, AI, AJ, AK, bh, bK, bi, AL int32
	var AM, AN, mU, mV, AO, mW, dZ, mX, mY, AP, AQ, AR, AS, AT, AU, AV int32
	var AW, AX, AY, gI, AZ, A0, mZ, m0, A1, d0, m1, m2, A2, A3, A4, A5 int32
	var A6, A7, A8, A9, Ba, Bb, m3, Bc, Bd, Be, gJ, bL, m4, m5, m6, cu int32
	var m7, Bf, Bg, Bh, m8, Bi, Bj, Bk, Bl, Bm, m9, Bn, Bo, d1, na, Bp int32
	var Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, nb, BA, BB, nc, BC, nd int32
	var BD, gK, BE, d2, BF, ne, BG, BH, BI, BJ, BK, nf, ng, d3, bM, BL int32
	var BM, BN, BO, BP, BQ, gL, gM, cv, BR, BS, BT, BU, nh, ni, nj, nk int32
	var nl, BV, d4, nm, nn, no, BW, d5, np, d6, nq, nr, BX, d7, ns, gN int32
	var nt, nu, BY, BZ, B0, B1, B2, B3, gO, B4, B5, B6, B7, B8, d8, nv int32
	var nw, B9, d9, nx, gP, ny, nz, Ca, Cb, Cc, Cd, Ce, Cf, gQ, Cg, Ch int32
	var Ci, Cj, Ck, ea, nA, nB, Cl, eb, nC, gR, nD, nE, Cm, Cn, Co, Cp int32
	var Cq, Cr, gS, Cs, Ct, Cu, Cv, Cw, nF, nG, Cx, nH, ec, nI, nJ, Cy int32
	var Cz, CA, CB, CC, CD, cw, CE, CF, CG, CH, CI, bj, cx, CJ, CK, nK int32
	var nL, nM, CL, CM, CN, nN, nO, CO, nP, CP, CQ, CR, nQ, nR, CS, nS int32
	var ed, nT, nU, CT, CU, CV, CW, CX, CY, cy, CZ, C0, C1, C2, C3, az int32
	var C4, gT, C5, C6, C7, C8, C9, Da, Db, Dc, nV, nW, Dd, nX, De, Df int32
	var Dg, nY, nZ, Dh, n0, ee, n1, n2, Di, Dj, Dk, Dl, Dm, Dn, cz, Do int32
	var Dp, n3, Dq, Dr, Ds, n4, n5, n6, Dt, Du, Dv, Dw, n7, n8, Dx, n9 int32
	var ef, oa, ob, Dy, Dz, DA, DB, DC, DD, gU, DE, DF, DG, DH, DI, DJ int32
	var oc, ah, DK, od, DL, DM, DN, eg, oe, of, og, oh, oi, DO, eh, oj int32
	var DP, gV, ok, DQ, ol, DR, DS, DT, DU, om, on, DV, ei, oo, DW, DX int32
	var DY, op, DZ, k, D0, J, D1, gW, D2, D3, D4, D5, oq, D6, or, D7 int32
	var os, gX, D8, gY, ot, D9, ou, Ea, Eb, ov, Ec, ow, Ed, Ee, Ef, Eg int32
	var Eh, Ei, Ej, Ek, El, Em, N, En, gZ, Eo, Ep, Eq, Er, ox, oy, Es int32
	var oz, Et, oA, g0, Eu, g1, oB, Ev, oC, Ew, ej, Ex, Ey, Ez, oD, EA int32
	var EB, O, EC, g2, ED, EE, EF, EG, oE, oF, EH, oG, EI, oH, g3, EJ int32
	var g4, oI, EK, oJ, EL, ek, EM, EN, EO, oK, EP, EQ, P, ER, g5, ES int32
	var ET, EU, EV, oL, oM, EW, oN, EX, oO, g6, EY, g7, oP, EZ, oQ, E0 int32
	var el, E1, E2, E3, oR, E4, E5, Q, E6, g8, E7, E8, E9, Fa, oS, oT int32
	var Fb, oU, Fc, oV, g9, Fd, ha, oW, Fe, oX, Ff, em, Fg, Fh, Fi, oY int32
	var Fj, Fk, R, Fl, hb, Fm, Fn, Fo, Fp, oZ, o0, Fq, o1, Fr, o2, hc int32
	var Fs, hd, o3, Ft, o4, Fu, en, Fv, Fw, Fx, Fy, Fz, FA, FB, S, FC int32
	var he, FD, FE, FF, FG, o5, o6, FH, o7, FI, o8, hf, FJ, hg, o9, FK int32
	var pa, FL, eo, FM, FN, FO, FP, FQ, FR, FS, T, FT, hh, FU, FV, FW int32
	var FX, pb, pc, FY, pd, FZ, pe, hi, F0, hj, pf, F1, pg, F2, ep, F3 int32
	var F4, F5, ph, F6, F7, F8, F9, Ga, Gb, Gc, Gd, pi, pj, Ge, eq, pk int32
	var Gf, Gg, Gh, pl, pm, Gi, pn, er, po, pp, Gj, Gk, Gl, Gm, Gn, Go int32
	var pq, Gp, Gq, Gr, Gs, Gt, Gu, Gv, bN, Gw, pr, ps, Gx, es, pt, pu int32
	var Gy, pv, Gz, pw, GA, GB, GC, px, GD, GE, GF, GG, GH, GI, GJ, py int32
	var pz, GK, et, pA, pB, pC, GL, eu, pD, GM, ai, GN, GO, GP, hk, F int32
	var GQ, pE, pF, GR, ev, pG, GS, GT, GU, GV, GW, pH, pI, pJ, GX, ew int32
	var pK, bO, GY, GZ, G1, pL, G2, hl, pM, pN, G3, ex, pO, G4, G5, G6 int32
	var G7, G8, pP, G9, hm, Ha, pQ, pR, bP, hn, pS, Hb, ey, pT, Hc, Hd int32
	var He, Hf, Hg, pU, Hh, pV, Hi, pW, pX, Hj, cA, ho, Hk, Hl, Hm, Hn int32
	var ez, Ho, pY, Hp, Hq, pZ, p0, p1, Hr, Hs, Ht, Hu, Hv, Hw, Hx, Hy int32
	var Hz, HA, HB, HC, HD, p2, p3, HE, eA, p4, HF, HG, HH, HI, A, p5 int32
	var p6, HJ, p7, eB, p8, p9, qa, HK, eC, qb, qc, HL, HM, qd, HN, eD int32
	var qe, qf, eE, qg, HO, eF, qh, eG, cB, hp, hq, hr, eH, hs, HP, eI int32
	var qi, qj, HQ, l, HR, v, aU, HS, ht, HT, qk, HU, HV, HW, HX, HY int32
	var HZ, H0, ql, qm, H1, H2, H3, hu, qn, eJ, hv, H4, qo, H5, eK, cC int32
	var H6, cD, H7, H8, eL, qp, qq, hw, qr, G, qs, H9, hx, qt, Ia, cE int32
	var Ib, Ic, hy, Id, Ie, If, Ig, Ih, Ii, Ij, hz, qu, Ik, cF, Il, Im int32
	var hA, In, Io, Ip, Iq, Ir, Is, It, Iu, Iv, Iw, Ix, Iy, Iz, IA, IB int32
	var IC, ID, qv, hB, IE, qw, eM, hC, IF, IG, IH, eN, qx, H, bQ, qy int32
	var cG, II, IJ, IK, IL, IM, IN, qz, IO, IP, qA, IQ, hD, cH, hE, IR int32
	var IS, IT, hF, qB, bR, IU, hG, hH, IV, qC, eO, qD, IW, hI, eP, hJ int32
	var qE, qF, qG, cI, IX, qH, eQ, IY, hK, hL, qI, qJ, hM, qK, hN, qL int32
	var qM, qN, qO, qP, cJ, qQ, cK, qR, qS, qT, cL, hO, IZ, I0, I1, hP int32
	var I2, qU, I3, qV, qW, qX, bk, qY, qZ, q0, bl, I4, I5, I6, q1, q2 int32
	var I7, eR, I8, cM, hQ, I9, Ja, Jb, hR, Jc, q3, Jd, q4, Je, q5, hS int32
	var hT, Jf, Jg, Jh, Ji, Jj, q6, q7, Jk, Jl, Jm, hU, eS, cN, q8, Jn int32
	var Jo, Jp, Jq, Jr, Js, Jt, Ju, q9, hV, Jv, Jw, Jx, eT, Jy, Jz, JA int32
	var JB, d, JC, ra, JD, rb, JE, JF, JG, rc, JH, rd, re, JI, JJ, rf int32
	var JK, JL, JM, JN, JO, JP, JQ, JR, rg, JS, rh, bS, JT, JU, JV, JW int32
	var JX, JY, ri, JZ, rj, eU, J0, J1, J2, J3, J4, J5, J6, J7, J8, rk int32
	var J9, rl, Ka, rm, aN, Kb, Kc, Kd, Ke, Kf, Kg, Kh, rn, ro, Ki, rp int32
	var hW, Kj, rq, Kk, Kl, Km, Kn, Ko, Kp, Kq, aA, Kr, Ks, hX, Kt, Ku int32
	var rr, Kv, Kw, Kx, Ky, Kz, KA, KB, KC, KD, bm, KE, KF, KG, KH, KI int32
	var KJ, KK, KL, KM, KN, KO, rs, KP, KQ, rt, KR, cO, KS, bT, KT, ru int32
	var KU, KV, rv, KW, bU, KX, KY, KZ, bV, K0, K1, cP, hY, K2, K3, K4 int32
	var eV, K5, K6, K7, rw, K8, K9, La, Lb, cQ, hZ, Lc, Ld, Le, cR, Lf int32
	var Lg, Lh, Li, cS, h0, Lj, Lk, Ll, cT, Lm, Ln, Lo, Lp, Lq, Lr, rx int32
	var Ls, ry, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, rz, LB, LC, LD, LE, LF int32
	var LG, rA, LH, eW, LI, rB, cU, h1, LJ, LK, LL, cV, LM, LN, LO, LP int32
	var LQ, LR, rC, LS, LT, LU, LV, LW, LX, bn, K, LY, cW, LZ, rD, L0 int32
	var rE, L2, L9, Ma, rF, Mb, rG, Mc, Md, Me, Mf, Mg, rH, Mh, Mi, Mj int32
	var Mk, Ml, L, Mm, cX, Mn, rI, Mo, rJ, rK, Mp, Mq, Mr, rL, Ms, Mt int32
	var Mu, rM, Mv, rN, rO, Mw, Mx, My, Mz, MA, MB, MC, MD, ME, MF, MG int32
	var MH, rP, MI, eX, bW, h2, MJ, MK, ML, bo, MM, rQ, rR, MN, MO, bX int32
	var rS, MP, rT, h3, cY, cZ, h4, MQ, MR, MS, c0, MT, MU, rU, MV, rV int32
	var MW, MX, h5, MY, MZ, aV, rW, rX, M0, rY, M1, h6, bY, h7, M2, M3 int32
	var M4, h8, M5, M6, M7, rZ, r0, M8, aO, M9, eY, Na, r1, Nb, r2, Nc int32
	var Nd, Ne, r3, Nf, r4, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, r5 int32
	var r6, Nq, Nr, r7, r8, r9, Ns, h9, Nt, Nu, Nv, ia, Nw, Nx, Ny, ib int32
	var Nz, NA, NB, NC, c1, c2, c3, c4, c5, c6, c7, c8, c9, ic, ND, NE int32
	var NF, id, NG, NH, NI, ie, NJ, NK, NL, NM, aj, ak, i, al, am, an int32
	var ao, ap, aq, sa, NN, NO, NP, NQ, NR, NS, sb, NT, NU, NV, NW, NX int32
	var NY, NZ, sc, N0, ig, da, ih, N1, N2, N3, bZ, sd, N4, ii, bp, db int32
	var se, eZ, ij, N5, N6, N7, e0, N8, ik, il, sf, N9, Oa, Ob, e1, sg int32
	var im, sh, si, in, sj, sk, io, sl, sm, ip, sn, Oc, so, sp, dc, iq int32
	var ir, Od, Oe, Of, e2, Og, sq, is, Oh, Oi, sr, ss, Oj, st, su, Ok int32
	var sv, Ol, it, sw, Om, b0, On, sx, Oo, Op, Oq, Or, Os, Ot, Ou, dd int32
	var iu, Ov, Ow, Ox, de, sy, Oy, df, iv, iw, Oz, OA, OB, b1, OC, OD int32
	var OE, sz, ix, sA, OF, OG, sB, iy, sC, e3, iz, sD, OH, OI, OJ, iA int32
	var sE, sF, OK, sG, OL, OM, ON, sH, sI, OO, iB, sJ, OP, b2, OQ, OR int32
	var OS, OT, OU, OV, OW, OX, dg, iC, OY, OZ, O0, e4, sK, O1, dh, iD int32
	var iE, O2, O3, O4, e5, O5, O6, O7, iF, iG, sL, O8, O9, Pa, iH, sM int32
	var sN, Pb, sO, Pc, Pd, Pe, sP, sQ, Pf, bq, sR, Pg, b3, Ph, sS, Pi int32
	var Pj, Pk, Pl, Pm, Pn, Po, iI, iJ, b4, e6, di, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, Pp, Pq, Pr, iS, sT, Ps, Pt, Pu, Pv, dj, dk, iT, sU int32
	var Pw, Px, Py, Pz, PA, PB, PC, PD, iU, PE, PF, PG, e7, PH, PI, PJ int32
	var iV, iW, sV, sW, PK, PL, sX, PM, y, iX, sY, PN, iY, b5, e8, PO int32
	var PP, PQ, e9, sZ, iZ, s0, s1, PR, br, aW, PS, i0, i1, s2, s3, s4 int32
	var fa, PT, s5, PU, bs, i2, s6, i3, PV, s7, s8, PW, s9, i4, b6, ta int32
	var PX, tb, tc, dl, PY, PZ, td, P0, P1, te, P2, P3, tf, P4, tg, th int32
	var P5, P6, P7, ti, tj, P8, i5, i6, tk, i7, fb, i8, i9, ja, jb, jc int32
	var jd, je, tl, P9, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, Qa int32
	var Qb, tm, tn, I, to, tp, tq, tr, ts, tt, tu, tv, Qc, tw, Qd, Qe int32
	var Qf, Qg, Qh, Qi, Qj, tx, Qk, jf, dm, jg, Ql, Qm, Qn, aX, ar, Qo int32
	var ty, Qp, jh, aB, tz, ji, Qq, Qr, Qs, jj, Qt, Qu, tA, jk, Qv, Qw int32
	var Qx, jl, jm, tB, bt, jn, Qy, Qz, QA, jo, QB, tC, jp, jq, QC, QD int32
	var QE, jr, js, jt, ju, jv, tD, QF, tE, QG, QH, tF, QI, tG, QJ, QK int32
	var QL, QM, QN, dn, QO, QP, jw, QQ, QR, QS, jx, QT, QU, tH, QV, tI int32
	var tJ, QW, X, Y, w, Z, aa, x, ab, ac, QX, aC, do, bu, QY, tK int32
	var QZ, Q0, tL, tM, tN, tO, Q1, Q2, Q3, Q4, Q5, Q6, jy, tP, tQ, tR int32
	var jz, jA, jB, fn, jC, Q7, Q8, jD, tS, fo, Q9, Ra, dp, fp, Rb, Rc int32
	var jE, tT, tU, jF, jG, dq, tV, jH, tW, Rd, fq, jI, tX, tY, Re, tZ int32
	var fr, t0, t1, Rf, t2, dr, t3, jJ, Rg, Rh, Ri, jK, fs, Rj, t4, Rk int32
	var t5, jL, t6, Rl, t7, t8, Rm, t9, ua, ub, ds, bv, Rn, uc, Ro, Rp int32
	var ud, ue, uf, ug, Rq, Rr, Rs, Rt, Ru, Rv, jM, uh, ui, uj, jN, jO int32
	var jP, ft, jQ, Rw, Rx, jR, uk, fu, Ry, Rz, dt, fv, RA, RB, jS, ul int32
	var um, jT, un, RC, RD, RE, RF, RG, RH, z, RI, u, RJ, RK, RL, jU int32
	var bw, RM, uo, du, dv, dw, fw, dx, up, jV, RN, RO, RP, jW, uq, RQ int32
	var RR, RS, fx, ur, jX, RT, RU, RV, jY, us, RW, RX, RY, fy, RZ, jZ int32
	var R0, R1, R2, R3, ut, uu, uv, R4, R5, dy, j0, R6, R7, uw, ux, uy int32
	var j1, R8, R9, Sa, Sb, Sc, Sd, uz, Se, uA, Sf, Sg, Sh, j2, fz, Si int32
	var uB, uC, uD, dz, uE, j3, Sj, Sk, Sl, j4, Sm, Sn, uF, So, j5, j6 int32
	var uG, j7, uH, j8, Sp, uI, uJ, Sq, uK, Sr, fA, j9, Ss, St, Su, ka int32
	var Sv, uL, Sw, kb, kc, aY, uM, Sx, kd, uN, uO, Sy, fB, Sz, fC, uP int32
	var SA, fD, SB, ke, kf, uQ, SC, uR, uS, uT, SD, uU, fE, kg, kh, SE int32
	var uV, SF, uW, ki, kj, uX, uY, uZ, kk, u0, u1, fF, fG, u2, SG, SH int32
	var kl, SI, SJ, u3, dA, u4, km, SK, SL, SM, aP, SN, u5, kn, u6, fH int32
	var ko, SO, kp, u7, SP, u8, SQ, fI, u9, SR, va, vb, aZ, vc, SS, kq int32
	var vd, ve, ST, fJ, SU, fK, vf, SV, fL, SW, kr, ks, vg, SX, vh, vi int32
	var vj, SY, vk, fM, kt, ku, SZ, vl, S0, vm, kv, kw, vn, vo, vp, kx int32
	var vq, vr, fN, fO, S1, S2, S3, S4, S5, dB, S6, S7, S8, vs, dC, fP int32
	var S9, B, bx, dD, r, Ta, Tb, ky, vt, vu, kz, vv, vw, Tc, kA, Td int32
	var vx, vy, Te, kB, kC, Tf, Tg, Th, vz, fQ, dE, vA, Ti, Tj, fR, vB int32
	var vC, vD, vE, kD, vF, vG, vH, fS, a0, vI, vJ, vK, kE, vL, dF, vM int32
	var vN, vO, vP, fT, kF, Tk, Tl, Tm, Tn, To, E, kG, vQ, vR, Tp, Tq int32
	var vS, vT, kH, vU, fU, vV, kI, kJ, o, kK, kL, fV, kM, kN, dG, Tr int32
	var ad, Ts, Tt, Tu, aQ, Tv, vW, kO, a1, Tw, kP, kQ, Tx, kR, vX, aR int32
	var vY, vZ, v0, by, kS, Ty, Tz, TA, TB, TC, v1, v2, b7, v3, v4, v5 int32
	var TD, fW, a2, v6, TE, v7, v8, dH, TF, v9, fX, wa, wb, fY, TG, TH int32
	var TI, TJ, fZ, TK, TL, TM, TN, TO, TP, wc, TQ, TR, wd, we, kT, wf int32
	var TS, TT, TU, wg, TV, TW, wh, wi, aS, wj, TX, dI, wk, TY, TZ, T1 int32
	var T2, wl, T3, wm, ae, T4, T5, T6, kU, kV, T7, wn, f0, wo, wp, kW int32
	var dJ, kX, a3, wq, T8, T9, Ua, Ub, wr, Uc, Ud, ws, kY, f1, kZ, wt int32
	var wu, dK, a4, k0, Ue, dL, Uf, Ug, f2, k1, f3, wv, ww, wx, wy, f4 int32
	var Uh, k2, Ui, wz, Uj, Uk, wA, wB, wC, wD, Ul, wE, f5, n, Um, Un int32
	var wF, Uo, Up, wG, Uq, U, as, Ur, Us, Ut, Uu, Uv, Uw, wH, bz, Ux int32
	var wI, Uy, Uz, UA, UB, wJ, k3, wK, wL, UC, UD, wM, wN, wO, UE, UF int32
	var UG, UH, UI, wP, wQ, wR, wS, bA, b8, wT, k4, UJ, UK, UL, V, UM int32
	var k5, a5, wU, UN, UO, UP, UQ, b9, wV, f6, wW, UR, US, UT, wX, wY int32
	var k6, wZ, UU, UV, UW, w0, w1, w2, f7, w3, UX, UY, UZ, w4, U0, U1 int32
	var dM, f8, f9, w5, U2, U3, U4, w6, w7, U5, U6, U7, w8, w9, ga, xa int32
	var U8, U9, Va, xb, ca, xc, Vb, Vc, aD, xd, bB, Vd, Ve, Vf, Vg, Vh int32
	var xe, bC, Vi, gb, Vj, Vk, cb, xf, k7, Vl, Vm, Vn, aE, Vo, k8, gc int32
	var Vp, Vq, xg, xh, gd, k9, Vr, la, xi, Vs, xj, Vt, xk, xl, xm, xn int32
	var ge, lb, Vu, lc, xo, Vv, xp, Vw, xq, xr, xs, Vx, ld, at, Vy, aF int32
	var le, lf, Vz, xt, gf, xu, xv, lg, dN, lh, xw, VA, VB, VC, VD, xx int32
	var VE, VF, xy, li, gg, lj, xz, xA, xB, VG, VH, lk, dO, ll, lm, VI int32
	var VJ, VK, ln, xC, xD, VL, xE, lo, VM, VN, lp, VO, xF, VP, gh, VQ int32
	var lq, VR, xG, xH, xI, xJ, VS, xK, xL, VT, xM, a6, a7, a8, bD, a9 int32
	var C, ba, bb, gi, VU, xN, VV, cc, VW, af, VX, VY, xO, VZ, V0, V1 int32
	var V2, xP, xQ, V3, xR, V4, V5, V6, V7, V8, V9, bE, bF, cd, bc, ce int32
	var cf, bG, cg, Wa, Wb, Wc, Wd, We, Wf, Wg, lr, ls, lt, xS, ag, dP int32
	var Wh, Wi, Wj, bH, xT, Wk, Wl, Wm, Wn, Wo, xU, Wp, Wq, Wr, Ws, gj int32
	var Wt, Wu, lu, Wv, lv, xV, ch, dQ, Ww, Wx, lw, Wy, W, Wz, WA, xW int32
	var WB, WC, WD, WE, WF, xX, xY, WG, xZ, WH, gk, WI, WJ, WK, WL, WM int32
	var WN, WO, WP, WQ, WR, WS, WT, WU, WV, ci, x0, x1 int32
	var gl, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, gm, WW, WX, WY, WZ int64
	var x2, W0, W1, W2, W3, W4, W5, W6, W7, W8, W9, Xa, Xb, Xc, Xd, Xe int64
	var Xf, Xg, Xh, Xi, x3, Xj, Xk, Xl, Xm, Xn, Xo, Xp, Xq, lH, Xr, Xs int64
	var Xt, Xu, Xv, Xw, Xx, lI, Xy, Xz, lJ, lK, lL, x4, x5, lM, lN, lO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ym, ys, yw, yz, yU, yW, y6, zd, zf, zm, zo, zv, zx, CM, Da, Ed
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ei, Ek, Ex, EA, EM, EP, E1, E4, Fg, Fj, Fv, FA, FM, FP, FR, F3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ga, Gc, Gf, Hv, Hx, Hz, Jy, JA, Lu, Lw, Ly, OM, Pd, Qa, R0, R2
	_, _, _, _, _, _, _, _, _, _, _, _, _ = R9, Sm, S4, TA, TG, TI, Vk, VR, Wa, Wl, Wt, WK, WP
	dR = 0
	x6 = m.G0
	g = x6 - 160
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = dR
	Fn2376(m, dR)
	a = m.M
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(lP-3) <= 4294967293 {
		goto cl
	}
	gn = l0 + 48
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x9 == 6 {
		goto cm
	}
	lR = 1
	lS = Fn9547(m, gn, lR)
	a = m.M
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	if lS != 0 {
		aG = lS
		goto aA
	}
	gp = 9
	gq = gn
	gr = lR
	gs = 4
aB:
	Fn9530(m, gp, gr, 0, gs, gq)
	a = m.M
	yd = m.ExcPending
	if yd != 0 {
		goto a
	}
	ci = g
m:
	m.G0 = ci + 160
	return
a:
	return
T:
	p = l0 + 16
	lY = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2376(m, lY-40)
	a = m.M
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	yf = *(*int32)(unsafe.Add(a, uint32(lY-32)))
	if yf != 0 {
		goto cn
	}
	if gt == 0 {
		goto co
	}
	lu = Fn25472(m, 304)
	a = m.M
	Wv = m.ExcPending
	if Wv != 0 {
		goto a
	}
	if lu == 0 {
		goto aC
	}
	lv = aG + 16
	xV = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	ch = g + 156
	dQ = Fn25849(m, lu, ch)
	a = m.M
	Ww = m.ExcPending
	if Ww != 0 {
		goto a
	}
	Wx = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 0 < Wx {
		goto n
	}
	lw = 1
	if lv == 0 {
		gk = lw
		goto U
	}
	if uint32(xV) < 80 {
		gk = lw
		goto U
	}
	Wy = *(*int32)(unsafe.Add(a, uint32(lv)+8))
	if uint32(xV) < uint32(Wy) {
		gk = lw
		goto U
	}
	W = Fn25472(m, 104)
	a = m.M
	Wz = m.ExcPending
	if Wz != 0 {
		goto a
	}
	if W != 0 {
		goto cp
	}
	xZ = 0
	*(*int32)(unsafe.Add(a, uint32(dQ)+224)) = xZ
	WH = *(*int32)(unsafe.Add(a, uint32(ch)))
	if xZ < WH {
		goto n
	}
cq:
	gk = 7
U:
	*(*int32)(unsafe.Add(a, uint32(ch))) = gk
n:
	WI = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if WI <= 0 {
		goto aC
	}
	WJ = *(*int32)(unsafe.Add(a, _consts[0]))
	WK = Fn9987(m, WJ, 8547262, 0)
	a = m.M
	WL = m.ExcPending
	if WL != 0 {
		goto a
	}
	WM = *(*int32)(unsafe.Add(a, uint32(dQ)))
	WN = *(*int32)(unsafe.Add(a, uint32(WM)+4))
	m.T0[WN].(func(*base.Module, int32))(m, dQ)
	a = m.M
	WO = m.ExcPending
	if WO != 0 {
		goto a
	}
	ci = g
	goto m
cr:
	gt = base.B2i32(lX != 0)
	goto T
aD:
	gt = 0
	goto T
cl:
	lQ = 1
	Fn9529(m, lQ, 2)
	a = m.M
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	gp = lQ
	gq = dR
	gr = dR
	gs = 0
	goto aB
aA:
	lT = 1
	if lP == lT {
		goto aD
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if lU == 3 {
		gt = lT
		goto T
	}
	lV = 2
	if lU == lV {
		goto aD
	}
	lW = l0 - -64
	lX = Fn9550(m, lW, 2)
	a = m.M
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	if lX != 2 {
		goto cr
	}
	gp = 9
	gq = lW
	gr = lV
	gs = 2
	goto aB
cm:
	ya = *(*int32)(unsafe.Add(a, uint32(gn)))
	aG = ya
	goto aA
cn:
	lZ = 0
	Fn11878(m, lZ, 8906593, lZ)
	a = m.M
	yg = m.ExcPending
	if yg != 0 {
		goto a
	}
	ci = g
	goto m
aC:
	Fn2702(m, p, lu, 0)
	a = m.M
	WS = m.ExcPending
	if WS != 0 {
		goto a
	}
	WT = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if WT&64 == 0 {
		goto cs
	}
ct:
	WV = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(WV-8))) = aG
	ci = g
	goto m
cu:
	WP = Fn26714(m, ag+92)
	a = m.M
	WQ = m.ExcPending
	if WQ != 0 {
		goto a
	}
	Fn2702(m, xS, dP, 0)
	a = m.M
	WR = m.ExcPending
	if WR != 0 {
		goto a
	}
	ci = ag
	goto m
co:
	yh = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+96)) = uint16(yh)
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = 24309316
	base.MemoryFill(m, g+20, int32(0), int32(72))
	yi = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	yj = Fn2395(m, g+92, aG+16, yi, g+156)
	a = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	if yj == -1 {
		goto cv
	}
	q = Fn25472(m, 304)
	a = m.M
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	if q != 0 {
		goto cw
	}
	xS = p
	ag = g
	dP = q
cx:
	Wh = *(*int32)(unsafe.Add(a, uint32(ag)+156))
	*(*int32)(unsafe.Add(a, _consts[1])) = Wh
	Wi = *(*int32)(unsafe.Add(a, uint32(ag)+156))
	if Wi <= 0 {
		goto cu
	}
	Fn2386(m, ag+12, ag+20)
	a = m.M
	Wj = m.ExcPending
	if Wj != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if bH != 0 {
		goto cy
	}
	xT = 9357320
cz:
	*(*int32)(unsafe.Add(a, uint32(ag))) = xT
	Wk = *(*int32)(unsafe.Add(a, _consts[0]))
	Wl = Fn10008(m, Wk, 0, 9233921, ag)
	a = m.M
	Wm = m.ExcPending
	if Wm != 0 {
		goto a
	}
	if bH == 0 {
		goto V
	}
	Wn = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if Wn&64 != 0 {
		goto V
	}
	Wo = *(*int32)(unsafe.Add(a, uint32(bH)))
	xU = Wo - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = xU
	if xU != 0 {
		goto V
	}
	Fn9443(m, bH)
	a = m.M
	Wp = m.ExcPending
	if Wp != 0 {
		goto a
	}
V:
	if dP == 0 {
		gj = ag
		goto aE
	}
	Wq = *(*int32)(unsafe.Add(a, uint32(dP)))
	Wr = *(*int32)(unsafe.Add(a, uint32(Wq)+4))
	m.T0[Wr].(func(*base.Module, int32))(m, dP)
	a = m.M
	Ws = m.ExcPending
	if Ws != 0 {
		goto a
	}
	gj = ag
aE:
	Wt = Fn26714(m, gj+92)
	a = m.M
	Wu = m.ExcPending
	if Wu != 0 {
		goto a
	}
	ci = gj
	goto m
cv:
	yl = *(*int32)(unsafe.Add(a, _consts[0]))
	ym = Fn9987(m, yl, 8758364, 0)
	a = m.M
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	gj = g
	goto aE
cw:
	l2 = g + 92
	gu = g + 20
	j = g + 156
	t = Fn25849(m, q, j)
	a = m.M
	yp = m.ExcPending
	if yp != 0 {
		goto a
	}
	yq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < yq {
		lr = p
		ls = g
		lt = q
		goto W
	}
	yr = m.G0
	c = yr - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = 24041200
	ys = Fn26707(m, c+20, l2)
	a = m.M
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	gl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = gl
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gv
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gl
	*(*uint16)(unsafe.Add(a, uint32(c)+108)) = uint16(gv)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c + 88
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = gl
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = gv
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = gl
	if gu != 0 {
		goto cA
	}
cB:
	yu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < yu {
		goto B
	}
	gw = Fn25472(m, 24)
	a = m.M
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	if gw != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = gw
	gx = Fn25472(m, 24)
	a = m.M
	yy = m.ExcPending
	if yy != 0 {
		goto a
	}
	if gx != 0 {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = gx
	h = Fn25472(m, 2272)
	a = m.M
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	if h != 0 {
		goto cG
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h
	aT = Fn25472(m, 36)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	if aT != 0 {
		goto cI
	}
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(c+112))) = mc
	zQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if mc < zQ {
		goto B
	}
X:
	*(*int32)(unsafe.Add(a, uint32(j))) = 7
B:
	s = 0
	zR = *(*int32)(unsafe.Add(a, uint32(j)))
	if s < zR {
		bE = p
		bF = g
		cd = c
		bc = s
		ce = c
		cf = j
		bG = q
		cg = t
		goto f
	}
	md = 0
	zS = *(*int32)(unsafe.Add(a, uint32(j)))
	if md < zS {
		a6 = p
		a7 = g
		a8 = c
		bD = s
		a9 = c
		C = j
		ba = q
		bb = t
		gi = md
		goto C
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+84))
	zT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zU = *(*int32)(unsafe.Add(a, uint32(zT)+8))
	zV = *(*int32)(unsafe.Add(a, uint32(zU)))
	if 0 < zV {
		goto g
	}
	bI = b + 32
	Fn25907(m, b, bI)
	a = m.M
	zW = m.ExcPending
	if zW != 0 {
		goto a
	}
	zX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+8))
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	if 0 < zZ {
		goto g
	}
	me = b + 108
	mf = 1
cJ:
	be = mf&65535<<3 + 24041632
cK:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(be+4))))
	if 126 < uint32(cj) {
		goto aF
	}
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if z0 != 0 {
		goto aF
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if z1 == cj {
		goto h
	}
aF:
	switch cj - 252 {
	case 0:
		goto cL
	case 1:
		goto cM
	case 2:
		goto cN
	case 3:
		goto h
	default:
	}
	if -17 < base.I32_extend8_s(cj) {
		goto e
	}
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if z5 != 0 {
		goto e
	}
	mg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if mg == -1 {
		goto e
	}
	z6 = Fn26618(m, b-18728+cj*152, mg)
	a = m.M
	z7 = m.ExcPending
	if z7 != 0 {
		goto a
	}
	if z6 != 0 {
		goto h
	}
e:
	be = be + 8
	goto cK
W:
	xS = lr
	ag = ls
	dP = lt
	goto cx
cA:
	base.MemoryFill(m, gu, int32(0), int32(72))
	goto cB
cC:
	yw = Fn27063(m, gw, j)
	a = m.M
	yx = m.ExcPending
	if yx != 0 {
		goto a
	}
	goto cD
cE:
	yz = Fn27063(m, gx, j)
	a = m.M
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	goto cF
cG:
	yC = m.G0
	f = yC - 256
	m.G0 = f
	yD = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+44)) = uint16(yD)
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(gy)
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = gy
	*(*int32)(unsafe.Add(a, uint32(h))) = 24041256
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 24309316
	au = h + 728
	lx = 0
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = lx
	*(*uint8)(unsafe.Add(a, uint32(au)+20)) = uint8(gy)
	*(*int64)(unsafe.Add(a, uint32(au)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = lx
	*(*int64)(unsafe.Add(a, uint32(au)+40)) = lx
	*(*int64)(unsafe.Add(a, uint32(au)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = h + 780
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(au))) = 24309032
	av = h + 880
	ly = 0
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = ly
	yE = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+20)) = uint8(yE)
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(av)+32)) = ly
	*(*int64)(unsafe.Add(a, uint32(av)+40)) = ly
	*(*int64)(unsafe.Add(a, uint32(av)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = h + 932
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(av))) = 24309032
	aw = h + 1032
	lz = 0
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = lz
	yF = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+20)) = uint8(yF)
	*(*int64)(unsafe.Add(a, uint32(aw)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(aw)+32)) = lz
	*(*int64)(unsafe.Add(a, uint32(aw)+40)) = lz
	*(*int64)(unsafe.Add(a, uint32(aw)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = h + 1084
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(aw))) = 24309032
	ax = h + 1184
	lA = 0
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = lA
	yG = 0
	*(*uint8)(unsafe.Add(a, uint32(ax)+20)) = uint8(yG)
	*(*int64)(unsafe.Add(a, uint32(ax)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(ax)+32)) = lA
	*(*int64)(unsafe.Add(a, uint32(ax)+40)) = lA
	*(*int64)(unsafe.Add(a, uint32(ax)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = h + 1236
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(ax))) = 24309032
	ay = h + 1336
	lB = 0
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = lB
	yH = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+20)) = uint8(yH)
	*(*int64)(unsafe.Add(a, uint32(ay)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(ay)+32)) = lB
	*(*int64)(unsafe.Add(a, uint32(ay)+40)) = lB
	*(*int64)(unsafe.Add(a, uint32(ay)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = h + 1388
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(ay))) = 24309032
	aH = h + 1488
	lC = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = lC
	yI = 0
	*(*uint8)(unsafe.Add(a, uint32(aH)+20)) = uint8(yI)
	*(*int64)(unsafe.Add(a, uint32(aH)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(aH)+32)) = lC
	*(*int64)(unsafe.Add(a, uint32(aH)+40)) = lC
	*(*int64)(unsafe.Add(a, uint32(aH)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = h + 1540
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(aH))) = 24309032
	aI = h + 1640
	lD = 0
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = lD
	yJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aI)+20)) = uint8(yJ)
	*(*int64)(unsafe.Add(a, uint32(aI)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(aI)+32)) = lD
	*(*int64)(unsafe.Add(a, uint32(aI)+40)) = lD
	*(*int64)(unsafe.Add(a, uint32(aI)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = h + 1692
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(aI))) = 24309032
	aJ = h + 1792
	lE = 0
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = lE
	yK = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ)+20)) = uint8(yK)
	*(*int64)(unsafe.Add(a, uint32(aJ)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(aJ)+32)) = lE
	*(*int64)(unsafe.Add(a, uint32(aJ)+40)) = lE
	*(*int64)(unsafe.Add(a, uint32(aJ)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = h + 1844
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 24309032
	aK = h + 1944
	lF = 0
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = lF
	yL = 0
	*(*uint8)(unsafe.Add(a, uint32(aK)+20)) = uint8(yL)
	*(*int64)(unsafe.Add(a, uint32(aK)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(aK)+32)) = lF
	*(*int64)(unsafe.Add(a, uint32(aK)+40)) = lF
	*(*int64)(unsafe.Add(a, uint32(aK)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = h + 1996
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(aK))) = 24309032
	aL = h + 2096
	lG = 0
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = lG
	yM = 0
	*(*uint8)(unsafe.Add(a, uint32(aL)+20)) = uint8(yM)
	*(*int64)(unsafe.Add(a, uint32(aL)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(aL)+32)) = lG
	*(*int64)(unsafe.Add(a, uint32(aL)+40)) = lG
	*(*int64)(unsafe.Add(a, uint32(aL)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = h + 2148
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(aL))) = 24309032
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(h)+712)) = bd
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bd)
	gm = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = gm
	*(*int32)(unsafe.Add(a, uint32(h)+715)) = bd
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+2248)) = gm
	*(*int64)(unsafe.Add(a, uint32(h)+720)) = gm
	*(*int64)(unsafe.Add(a, uint32(h)+308)) = gm
	*(*uint16)(unsafe.Add(a, uint32(h)+108)) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = bd
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bd
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 1
	yN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	if bd < yO {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = 39
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 24041264
	yP = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+44)) = uint16(yP)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 24309316
	WW = *(*int64)(unsafe.Add(a, uint32(f)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = WW
	Fn26754(m, f+40, f+32)
	a = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	yR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l3 = Fn26674(m, f+104, f+40, yR)
	a = m.M
	yS = m.ExcPending
	if yS != 0 {
		goto a
	}
	Fn26603(m, ax, l3)
	a = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto a
	}
	yU = Fn26607(m, l3)
	a = m.M
	yV = m.ExcPending
	if yV != 0 {
		goto a
	}
	yW = Fn26714(m, f+40)
	a = m.M
	yX = m.ExcPending
	if yX != 0 {
		goto a
	}
	yY = Fn26597(m, ay, 9, 13)
	a = m.M
	yZ = m.ExcPending
	if yZ != 0 {
		goto a
	}
	y0 = Fn26600(m, yY, 32)
	a = m.M
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	y2 = Fn26600(m, y0, 133)
	a = m.M
	y3 = m.ExcPending
	if y3 != 0 {
		goto a
	}
	y4 = Fn26597(m, y2, 8206, 8207)
	a = m.M
	y5 = m.ExcPending
	if y5 != 0 {
		goto a
	}
	y6 = Fn26597(m, y4, 8232, 8233)
	a = m.M
	y7 = m.ExcPending
	if y7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = 13
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 24041344
	y8 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+44)) = uint16(y8)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 24309316
	WX = *(*int64)(unsafe.Add(a, uint32(f)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = WX
	Fn26754(m, f+40, f+24)
	a = m.M
	y9 = m.ExcPending
	if y9 != 0 {
		goto a
	}
	za = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l4 = Fn26674(m, f+104, f+40, za)
	a = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	Fn26603(m, av, l4)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	zd = Fn26607(m, l4)
	a = m.M
	ze = m.ExcPending
	if ze != 0 {
		goto a
	}
	zf = Fn26714(m, f+40)
	a = m.M
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 24041376
	zh = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+44)) = uint16(zh)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 24309316
	WY = *(*int64)(unsafe.Add(a, uint32(f)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = WY
	Fn26754(m, f+40, f+16)
	a = m.M
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	zj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l5 = Fn26674(m, f+104, f+40, zj)
	a = m.M
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
	Fn26603(m, aw, l5)
	a = m.M
	zl = m.ExcPending
	if zl != 0 {
		goto a
	}
	zm = Fn26607(m, l5)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	zo = Fn26714(m, f+40)
	a = m.M
	zp = m.ExcPending
	if zp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = 5
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 24041394
	zq = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+44)) = uint16(zq)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 24309316
	WZ = *(*int64)(unsafe.Add(a, uint32(f)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = WZ
	Fn26754(m, f+40, f+8)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	zs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l6 = Fn26674(m, f+104, f+40, zs)
	a = m.M
	zt = m.ExcPending
	if zt != 0 {
		goto a
	}
	Fn26603(m, au, l6)
	a = m.M
	zu = m.ExcPending
	if zu != 0 {
		goto a
	}
	zv = Fn26607(m, l6)
	a = m.M
	zw = m.ExcPending
	if zw != 0 {
		goto a
	}
	zx = Fn26714(m, f+40)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if l8 == 1 {
		goto cO
	}
	if 0 < l8 {
		goto D
	}
	aM = Fn25472(m, 88)
	a = m.M
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	if aM == 0 {
		goto cP
	}
	zB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = zB
	*(*int32)(unsafe.Add(a, uint32(aM))) = 24042552
	gz = aM + 16
	zC = 65535
	*(*uint16)(unsafe.Add(a, uint32(gz)+6)) = uint16(zC)
	zD = 34
	*(*uint16)(unsafe.Add(a, uint32(gz)+4)) = uint16(zD)
	*(*int32)(unsafe.Add(a, uint32(gz))) = 24309316
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+80)) = gA
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = gA
	ma = Fn26433(m, 15835, 15836, gA, l9)
	a = m.M
	zE = m.ExcPending
	if zE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = ma
	zF = *(*int32)(unsafe.Add(a, uint32(l9)))
	if zF <= 0 {
		goto cQ
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(h)+720)) = aM
	zG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mb = Fn26433(m, 15835, 15836, 0, zG)
	a = m.M
	zH = m.ExcPending
	if zH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+724)) = mb
	zI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	if !(0 < zJ) {
		*(*int32)(unsafe.Add(a, uint32(mb)+20)) = 17733
	}
D:
	m.G0 = f + 256
	goto cH
cO:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 66058
	goto D
cP:
	*(*int32)(unsafe.Add(a, uint32(h)+720)) = 0
	zA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(zA))) = 7
	goto D
cQ:
	*(*int32)(unsafe.Add(a, uint32(ma)+20)) = 17736
	goto cR
cI:
	*(*int32)(unsafe.Add(a, uint32(aT))) = c
	gB = 0
	*(*uint8)(unsafe.Add(a, uint32(aT)+32)) = uint8(gB)
	zL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = gB
	x2 = 0
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = x2
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = x2
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = zL
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aT
	zM = *(*int32)(unsafe.Add(a, uint32(j)))
	if gB < zM {
		goto B
	}
	zN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if zN == 0 {
		goto X
	}
	zO = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if zO == 0 {
		goto X
	}
	zP = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if zP != 0 {
		goto B
	}
	goto X
f:
	Wa = Fn25899(m, cd)
	a = m.M
	Wb = m.ExcPending
	if Wb != 0 {
		goto a
	}
	m.G0 = ce + 128
	Wc = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 0 < Wc {
		lr = bE
		ls = bF
		lt = bG
		goto W
	}
	Fn25850(m, cg, bc)
	a = m.M
	Wd = m.ExcPending
	if Wd != 0 {
		goto a
	}
	We = *(*int32)(unsafe.Add(a, uint32(bc)))
	Wf = *(*int32)(unsafe.Add(a, uint32(We)+4))
	m.T0[Wf].(func(*base.Module, int32))(m, bc)
	a = m.M
	Wg = m.ExcPending
	if Wg != 0 {
		goto a
	}
	lr = bE
	ls = bF
	lt = bG
	goto W
C:
	VU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < VU {
		bE = a6
		bF = a7
		cd = a8
		bc = bD
		ce = a9
		cf = C
		bG = ba
		cg = bb
		goto f
	}
	xN = Fn25472(m, 304)
	a = m.M
	VV = m.ExcPending
	if VV != 0 {
		goto a
	}
	if xN != 0 {
		goto cS
	}
	V6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < V6 {
		bE = a6
		bF = a7
		cd = a8
		bc = bD
		ce = a9
		cf = C
		bG = ba
		cg = bb
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 7
	bE = a6
	bF = a7
	cd = a8
	bc = bD
	ce = a9
	cf = C
	bG = ba
	cg = bb
	goto f
g:
	qj = 0
	HQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if qj < HQ {
		a6 = p
		a7 = g
		a8 = c
		bD = s
		a9 = c
		C = j
		ba = q
		bb = t
		gi = qj
		goto C
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+112))
	HR = m.G0
	v = HR - 160
	m.G0 = v
	aU = Fn25472(m, 24)
	a = m.M
	HS = m.ExcPending
	if HS != 0 {
		goto a
	}
	if aU != 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	HX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(HX))) = 7
o:
	m.G0 = v + 160
	d = Fn25472(m, 28)
	a = m.M
	JC = m.ExcPending
	if JC != 0 {
		goto a
	}
	if d == 0 {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	JD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < JD {
		goto Y
	}
	rb = Fn25472(m, 24)
	a = m.M
	JE = m.ExcPending
	if JE != 0 {
		goto a
	}
	if rb != 0 {
		goto cV
	}
	rc = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = rc
	JH = *(*int32)(unsafe.Add(a, uint32(j)))
	if rc < JH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 7
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = d
	rd = 0
	re = *(*int32)(unsafe.Add(a, uint32(d)+8))
	JI = *(*int32)(unsafe.Add(a, uint32(re)))
	if rd < JI {
		X = p
		Y = g
		w = c
		Z = s
		aa = c
		x = j
		ab = q
		ac = t
		goto d
	}
	JJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(JJ)))
	if rf == 0 {
		X = p
		Y = g
		w = c
		Z = s
		aa = c
		x = j
		ab = q
		ac = t
		goto d
	}
	JK = Fn25896(m, rf, re, 0)
	a = m.M
	JL = m.ExcPending
	if JL != 0 {
		goto a
	}
	JM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(JM))) = JK
	JN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	JO = *(*int32)(unsafe.Add(a, uint32(JN)))
	if 0 < JO {
		X = p
		Y = g
		w = c
		Z = s
		aa = c
		x = j
		ab = q
		ac = t
		goto d
	}
	JP = *(*int32)(unsafe.Add(a, uint32(d)))
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)+112))
	JR = int32(*(*int8)(unsafe.Add(a, uint32(JQ)+32)))
	if JR != 0 {
		goto cW
	}
cX:
	rl = Fn25472(m, 120)
	a = m.M
	Ka = m.ExcPending
	if Ka != 0 {
		goto a
	}
	rm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if rl == 0 {
		goto cY
	}
	aN = Fn25892(m, rl, 8, rm)
	a = m.M
	Kb = m.ExcPending
	if Kb != 0 {
		goto a
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Kd = *(*int32)(unsafe.Add(a, uint32(Kc)))
	if 0 < Kd {
		goto cZ
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(Kh)))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = rn
	*(*int32)(unsafe.Add(a, uint32(rn)+4)) = aN
	ro = Fn25472(m, 120)
	a = m.M
	Ki = m.ExcPending
	if Ki != 0 {
		goto a
	}
	rp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ro == 0 {
		goto c0
	}
	hW = Fn25892(m, ro, 6, rp)
	a = m.M
	Kj = m.ExcPending
	if Kj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = hW
	rq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Kk = *(*int32)(unsafe.Add(a, uint32(rq)))
	if Kk <= 0 {
		goto c1
	}
c2:
	Kl = Fn25893(m, aN)
	a = m.M
	Km = m.ExcPending
	if Km != 0 {
		goto a
	}
	Fn24939(m, Kl)
	a = m.M
	Kn = m.ExcPending
	if Kn != 0 {
		goto a
	}
	X = p
	Y = g
	w = c
	Z = s
	aa = c
	x = j
	ab = q
	ac = t
d:
	QX = m.G0
	aC = QX - 32
	m.G0 = aC
aG:
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = 3
	do = *(*int32)(unsafe.Add(a, uint32(w)+120))
	bu = aC + 24
	QY = *(*int32)(unsafe.Add(a, uint32(do)+12))
	tK = *(*int32)(unsafe.Add(a, uint32(QY)+4))
	QZ = *(*int32)(unsafe.Add(a, uint32(do)))
	Q0 = *(*int32)(unsafe.Add(a, uint32(QZ)+112))
	tL = Fn25910(m, Q0)
	a = m.M
	tM = *(*int32)(unsafe.Add(a, uint32(bu)))
	tN = tL - 1
	if tM < tN {
		goto c3
	}
c4:
	jG = 0
c5:
	if jG != 0 {
		goto aH
	}
c6:
	RC = *(*int32)(unsafe.Add(a, uint32(w)+120))
	RD = Fn25927(m, RC)
	a = m.M
	RE = m.ExcPending
	if RE != 0 {
		goto a
	}
	if 0 < RD {
		goto aI
	}
	if jG != 0 {
		goto aG
	}
	m.G0 = aC + 32
	z = *(*int32)(unsafe.Add(a, uint32(w)+120))
	RI = m.G0
	u = RI - 96
	m.G0 = u
	RJ = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+36)) = uint16(RJ)
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = 24309316
	RK = *(*int32)(unsafe.Add(a, uint32(z)))
	RL = *(*int32)(unsafe.Add(a, uint32(RK)+112))
	jU = *(*int32)(unsafe.Add(a, uint32(RL)+24))
	bw = jU + 3
	if 0 < bw {
		goto c7
	}
c8:
	uv = Fn25472(m, 24)
	a = m.M
	R4 = m.ExcPending
	if R4 != 0 {
		goto a
	}
	if uv == 0 {
		goto c9
	}
	dy = jU + 5
	j0 = Fn27064(m, uv, 15819, 15836, dy, x)
	a = m.M
	R6 = m.ExcPending
	if R6 != 0 {
		goto a
	}
	R7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if R7 <= 0 {
		goto da
	}
	S1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	S2 = *(*int32)(unsafe.Add(a, uint32(S1)+4))
	m.T0[S2].(func(*base.Module, int32))(m, j0)
	a = m.M
	S3 = m.ExcPending
	if S3 != 0 {
		goto a
	}
p:
	S4 = Fn26714(m, u+32)
	a = m.M
	S5 = m.ExcPending
	if S5 != 0 {
		goto a
	}
	m.G0 = u + 96
	dB = *(*int32)(unsafe.Add(a, uint32(w)+112))
	S6 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	S7 = Fn26545(m, S6)
	a = m.M
	S8 = m.ExcPending
	if S8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = S7
	vs = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if vs == 0 {
		kI = X
		kJ = Y
		o = w
		kK = Z
		kL = aa
		fV = x
		kM = ab
		kN = ac
		goto aJ
	}
	dC = vs
db:
	fP = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	S9 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 0 < S9 {
		kI = X
		kJ = Y
		o = w
		kK = Z
		kL = aa
		fV = x
		kM = ab
		kN = ac
		goto aJ
	}
	B = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	Ta = *(*int32)(unsafe.Add(a, uint32(fP)))
	if Ta <= 0 {
		goto dc
	}
dd:
	vV = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	if vV != 0 {
		dC = vV
		goto db
	}
	kI = X
	kJ = Y
	o = w
	kK = Z
	kL = aa
	fV = x
	kM = ab
	kN = ac
aJ:
	dG = 0
	Tr = m.G0
	ad = Tr + -64
	m.G0 = ad
	Ts = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Tt = *(*int32)(unsafe.Add(a, uint32(Ts)))
	if Tt <= dG {
		goto de
	}
	xK = dG
df:
	m.G0 = ad - -64
	xL = 0
	VT = *(*int32)(unsafe.Add(a, uint32(fV)))
	if VT <= xL {
		goto dg
	}
	xM = xL
dh:
	a6 = kI
	a7 = kJ
	a8 = o
	bD = kK
	a9 = kL
	C = fV
	ba = kM
	bb = kN
	gi = xM
	goto C
h:
	z9 = *(*int32)(unsafe.Add(a, uint32(be)))
	D = 0
	Aa = m.G0
	e = Aa - 208
	m.G0 = e
	switch z9 {
	case 0:
		goto di
	case 1:
		goto dj
	case 2:
		goto dk
	case 3:
		goto dl
	case 4:
		goto dm
	case 5:
		A = D
		goto c
	case 6:
		goto dn
	case 7, 12:
		goto b
	case 8:
		goto do
	case 9:
		goto dp
	case 10:
		goto dq
	case 11:
		goto dr
	case 13:
		goto ds
	case 14:
		goto dt
	case 15:
		goto du
	case 16:
		goto dv
	case 17:
		goto dw
	case 18:
		goto dx
	case 19:
		goto dy
	case 20:
		goto dz
	case 21:
		goto dA
	case 22:
		goto dB
	case 23:
		goto dC
	case 24:
		goto dD
	case 25:
		goto dE
	case 26:
		goto dF
	case 27:
		goto dG
	case 28:
		goto dH
	case 29:
		goto dI
	case 30:
		goto dJ
	case 31:
		goto dK
	default:
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+8))
	HE = *(*int32)(unsafe.Add(a, uint32(p3)))
	if 0 < HE {
		A = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p3))) = 66048
	eA = *(*int32)(unsafe.Add(a, uint32(p2)+12))
	if eA == 0 {
		A = D
		goto c
	}
	p4 = 0
	*(*uint16)(unsafe.Add(a, uint32(eA)+40)) = uint16(p4)
	*(*uint16)(unsafe.Add(a, uint32(eA)+8)) = uint16(p4)
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(eA))) = Xu
	A = D
c:
	m.G0 = e + 208
	if A == 0 {
		goto dL
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(be+6))))
	if p7 != 0 {
		goto dM
	}
dN:
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(be+7))))
	if HL != 0 {
		goto dO
	}
dP:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(be+5))))
	if qd != 255 {
		goto dQ
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+308))
	qe = 1
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eD - qe
	qf = int32(*(*uint16)(unsafe.Add(a, uint32(me+eD<<(uint(qe)%32)))))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < eD {
		eG = qf
		cB = eE
		goto aK
	}
	qg = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	HO = *(*int32)(unsafe.Add(a, uint32(qg)))
	if 0 < HO {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(qg))) = 66048
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	if eF == 0 {
		goto aL
	}
	qh = 0
	*(*uint16)(unsafe.Add(a, uint32(eF)+40)) = uint16(qh)
	*(*uint16)(unsafe.Add(a, uint32(eF)+8)) = uint16(qh)
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(eF))) = Xw
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eD
	eG = qf
	cB = eE
aK:
	hp = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 0 < hq {
		hr = hq
		eH = cB
		hs = hp
		goto aM
	}
	if eG&65535 != 0 {
		mf = eG
		goto cJ
	}
	hr = hq
	eH = cB
	hs = hp
aM:
	if 0 < hr {
		goto g
	}
	HP = *(*int32)(unsafe.Add(a, uint32(eH)+88))
	if HP != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(hs))) = 66051
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	if eI == 0 {
		goto g
	}
	qi = 0
	*(*uint16)(unsafe.Add(a, uint32(eI)+40)) = uint16(qi)
	*(*uint16)(unsafe.Add(a, uint32(eI)+8)) = uint16(qi)
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(eI))) = Xx
	goto g
cN:
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if z8 == 0 {
		goto e
	}
	goto h
cL:
	z4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if z4 != -1 {
		goto e
	}
	goto h
cM:
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if z2 == 0 {
		goto e
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if z3|32 != 112 {
		goto e
	}
	goto h
b:
	HG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	HH = *(*int32)(unsafe.Add(a, uint32(HG)+8))
	HI = *(*int32)(unsafe.Add(a, uint32(HH)))
	A = base.B2i32(HI <= 0)
	goto c
ds:
	HF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+718)) = uint8(HF)
	goto b
dz:
	GM = m.G0
	ai = GM - 176
	m.G0 = ai
	*(*int64)(unsafe.Add(a, uint32(ai)+168)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(ai)+164)) = 23990908
	GN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+8))
	GP = *(*int32)(unsafe.Add(a, uint32(GO)))
	if 0 < GP {
		goto q
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+168)) = hk
	*(*int32)(unsafe.Add(a, uint32(ai)+160)) = 0
	F = Fn25472(m, 152)
	a = m.M
	GQ = m.ExcPending
	if GQ != 0 {
		goto a
	}
	if F == 0 {
		goto dR
	}
	lH = 0
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = lH
	GS = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+20)) = uint8(GS)
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = lH
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = lH
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 52
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(F))) = 24309032
	GT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+16))
	GV = *(*int32)(unsafe.Add(a, uint32(b)+720))
	Fn26675(m, F, GU, ai+164, GV, ai+160)
	a = m.M
	GW = m.ExcPending
	if GW != 0 {
		goto a
	}
	pH = *(*int32)(unsafe.Add(a, uint32(ai)+160))
	if 0 < pH {
		goto dS
	}
	bO = Fn26601(m, ai+8, F)
	a = m.M
	GY = m.ExcPending
	if GY != 0 {
		goto a
	}
	Fn26638(m, bO)
	a = m.M
	GZ = m.ExcPending
	if GZ != 0 {
		goto a
	}
	G1 = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	if G1 != 1 {
		hl = 0
		goto aN
	}
	pL = *(*int32)(unsafe.Add(a, uint32(bO)+44))
	if pL == 0 {
		hl = 1
		goto aN
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(pL)+4))
	hl = base.B2i32(G2 == 0)
aN:
	if hl != 0 {
		goto dT
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G5 = *(*int32)(unsafe.Add(a, uint32(G4)+8))
	G6 = *(*int32)(unsafe.Add(a, uint32(G5)))
	if 0 < G6 {
		goto E
	}
	G7 = *(*int32)(unsafe.Add(a, uint32(ai)+168))
dU:
	G8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G8 < G7 {
		goto dV
	}
	ez = Fn25904(m, b, 0)
	a = m.M
	Ho = m.ExcPending
	if Ho != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Hp = *(*int32)(unsafe.Add(a, uint32(pY)+8))
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp)))
	if 0 < Hq {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ez)+88)) = hk
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ez)+92)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(pY)+16))
	p1 = ez + 24
	Hr = *(*int32)(unsafe.Add(a, uint32(p0)))
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+12))
	m.T0[Hs].(func(*base.Module, int32, int32, int32, int32))(m, p0, hk, pZ, p1)
	a = m.M
	Ht = m.ExcPending
	if Ht != 0 {
		goto a
	}
	Fn25905(m, b, p1, ez, F)
	a = m.M
	Hu = m.ExcPending
	if Hu != 0 {
		goto a
	}
	Hv = Fn26607(m, bO)
	a = m.M
	Hw = m.ExcPending
	if Hw != 0 {
		goto a
	}
q:
	m.G0 = ai + 176
	goto b
dy:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+8))
	GL = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 0 < GL {
		A = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pC))) = 66053
	eu = *(*int32)(unsafe.Add(a, uint32(pB)+12))
	if eu == 0 {
		A = D
		goto c
	}
	pD = 0
	*(*uint16)(unsafe.Add(a, uint32(eu)+40)) = uint16(pD)
	*(*uint16)(unsafe.Add(a, uint32(eu)+8)) = uint16(pD)
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(eu))) = Xp
	A = D
	goto c
di:
	GH = *(*int32)(unsafe.Add(a, uint32(b)+712))
	GI = *(*int32)(unsafe.Add(a, uint32(b+GH<<2+312)))
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)+8))
	if GJ != 0 {
		goto b
	}
	py = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(py)+8))
	GK = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 0 < GK {
		A = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pz))) = 66057
	et = *(*int32)(unsafe.Add(a, uint32(py)+12))
	if et == 0 {
		A = D
		goto c
	}
	pA = 0
	*(*uint16)(unsafe.Add(a, uint32(et)+40)) = uint16(pA)
	*(*uint16)(unsafe.Add(a, uint32(et)+8)) = uint16(pA)
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(et))) = Xo
	A = D
	goto c
dm:
	Gv = *(*int32)(unsafe.Add(a, uint32(b)+712))
	bN = *(*int32)(unsafe.Add(a, uint32(b+Gv<<2+312)))
	if bN != 0 {
		goto dW
	}
dX:
	pr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+8))
	Gx = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 0 < Gx {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ps))) = 66048
	es = *(*int32)(unsafe.Add(a, uint32(pr)+12))
	if es == 0 {
		goto b
	}
	pt = 0
	*(*uint16)(unsafe.Add(a, uint32(es)+40)) = uint16(pt)
	*(*uint16)(unsafe.Add(a, uint32(es)+8)) = uint16(pt)
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(es))) = Xn
	goto b
dD:
	pl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+8))
	Gi = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 0 < Gi {
		goto b
	}
	pn = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if 99 <= pn {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = pn + 1
	pp = Fn25472(m, 120)
	a = m.M
	Gj = m.ExcPending
	if Gj != 0 {
		goto a
	}
	if pp == 0 {
		goto dZ
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)+8))
	pq = Fn25892(m, pp, 2, Go)
	a = m.M
	Gp = m.ExcPending
	if Gp != 0 {
		goto a
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+Gq<<2+312))) = pq
	Gr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)+8))
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)))
	if 0 < Gt {
		goto b
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(pq)+88)) = Gu
	goto b
dv:
	Gh = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+716)) = uint8(Gh)
	goto b
dt:
	DX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DY = *(*int32)(unsafe.Add(a, uint32(DX)+16))
	op = *(*int32)(unsafe.Add(a, uint32(b)+2252))
	DZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = Fn26712(m, e+144, DY, op, DZ-op)
	a = m.M
	D0 = m.ExcPending
	if D0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 24041414
	J = e + 76
	D1 = 8
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(D1)
	*(*int32)(unsafe.Add(a, uint32(J))) = 24309316
	gW = *(*int32)(unsafe.Add(a, uint32(e+72)))
	if gW == 0 {
		goto d0
	}
	D3 = int32(*(*uint16)(unsafe.Add(a, uint32(gW+10))))
	if D3 != 0 {
		goto d1
	}
	D5 = 168
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = gW
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(D5)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 6
aP:
	oq = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if oq&1 != 0 {
		goto d2
	}
	or = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if or&1 != 0 {
		goto aQ
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	os = base.I32_extend16_s(oq)
	if os < 0 {
		goto d3
	}
	gX = os >> 5
d4:
	D8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gY = base.I32_extend16_s(or)
	if gY < 0 {
		goto d5
	}
	ot = gY >> 5
d6:
	if gX != ot {
		goto aQ
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if gY&2 != 0 {
		goto d7
	}
	ou = D9
d8:
	Ea = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Eb = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if Eb&2 != 0 {
		goto d9
	}
	ov = Ea
ea:
	Ec = Fn28009(m, ov, ou, gX<<1)
	a = m.M
	ow = base.B2i32(base.B2i32(Ec == 0) != 0)
eb:
	Ed = Fn26714(m, J)
	a = m.M
	Ee = m.ExcPending
	if Ee != 0 {
		goto a
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Ef
	if ow&1 == 0 {
		goto aR
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Eh = 1
	*(*uint8)(unsafe.Add(a, uint32(Eg)+108)) = uint8(Eh)
	Ei = Fn26714(m, k)
	a = m.M
	Ej = m.ExcPending
	if Ej != 0 {
		goto a
	}
	goto b
du:
	DW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = DW
	goto b
dF:
	om = *(*int32)(unsafe.Add(a, uint32(b)+4))
	on = *(*int32)(unsafe.Add(a, uint32(om)+8))
	DV = *(*int32)(unsafe.Add(a, uint32(on)))
	if 0 < DV {
		A = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(on))) = 66061
	ei = *(*int32)(unsafe.Add(a, uint32(om)+12))
	if ei == 0 {
		A = D
		goto c
	}
	oo = 0
	*(*uint16)(unsafe.Add(a, uint32(ei)+40)) = uint16(oo)
	*(*uint16)(unsafe.Add(a, uint32(ei)+8)) = uint16(oo)
	Xk = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ei))) = Xk
	A = D
	goto c
dG:
	DP = *(*int32)(unsafe.Add(a, uint32(b)+712))
	gV = *(*int32)(unsafe.Add(a, uint32(b+DP<<2+312)))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gV)+92)) = ok
	DQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(DQ)+16))
	DR = *(*int32)(unsafe.Add(a, uint32(gV)+88))
	DS = *(*int32)(unsafe.Add(a, uint32(ol)))
	DT = *(*int32)(unsafe.Add(a, uint32(DS)+12))
	m.T0[DT].(func(*base.Module, int32, int32, int32, int32))(m, ol, DR, ok, gV+24)
	a = m.M
	DU = m.ExcPending
	if DU != 0 {
		goto a
	}
	goto b
dE:
	DJ = *(*int32)(unsafe.Add(a, uint32(b)+712))
	oc = *(*int32)(unsafe.Add(a, uint32(b+DJ<<2+312)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(ah) <= 55295 {
		goto ec
	}
	if uint32(ah) <= 65535 {
		goto ed
	}
	if 1114111 < uint32(ah) {
		eg = 4756
		goto Z
	}
	DM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ah)>>10)&4194302)+uint32(_consts[2]))))
	DN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ah)>>4)&126+DM<<1)+uint32(_consts[3]))))
	eg = ah&31 + DN<<2
Z:
	oe = 1
	of = int32(*(*uint16)(unsafe.Add(a, uint32(eg<<(uint(oe)%32))+uint32(_consts[3]))))
	if 704 <= uint32(of) {
		goto ee
	}
	og = int32(uint32(of)>>6) - oe
ef:
	Xi = int64(*(*int32)(unsafe.Add(a, uint32(oc)+100)))
	x3 = base.I64_extend_i32_u(og) + Xi*10
	if 2147483648 <= x3 {
		goto eg
	}
	*(*uint32)(unsafe.Add(a, uint32(oc)+100)) = uint32(x3)
	goto b
dC:
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+8))
	Dx = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 0 < Dx {
		goto b
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if 99 <= n9 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = n9 + 1
	ob = Fn25472(m, 120)
	a = m.M
	Dy = m.ExcPending
	if Dy != 0 {
		goto a
	}
	if ob == 0 {
		goto ei
	}
	DC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+8))
	gU = Fn25892(m, ob, 5, DD)
	a = m.M
	DE = m.ExcPending
	if DE != 0 {
		goto a
	}
	DF = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+DF<<2+312))) = gU
	DG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DH = *(*int32)(unsafe.Add(a, uint32(DG)+8))
	DI = *(*int32)(unsafe.Add(a, uint32(DH)))
	if 0 < DI {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(gU)+100)) = 0
	Xh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(gU)+88)) = Xh
	goto b
dA:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+8))
	Dh = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 0 < Dh {
		goto b
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if 99 <= n0 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = n0 + 1
	n2 = Fn25472(m, 120)
	a = m.M
	Di = m.ExcPending
	if Di != 0 {
		goto a
	}
	if n2 == 0 {
		goto ek
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)+8))
	cz = Fn25892(m, n2, 4, Dn)
	a = m.M
	Do = m.ExcPending
	if Do != 0 {
		goto a
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+Dp<<2+312))) = cz
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Dq = *(*int32)(unsafe.Add(a, uint32(n3)+8))
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	if 0 < Dr {
		goto b
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	*(*int32)(unsafe.Add(a, uint32(cz)+100)) = Ds
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cz)+88)) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cz)+92)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(n3)+16))
	Dt = *(*int32)(unsafe.Add(a, uint32(n6)))
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+12))
	m.T0[Du].(func(*base.Module, int32, int32, int32, int32))(m, n6, n4, n5, cz+24)
	a = m.M
	Dv = m.ExcPending
	if Dv != 0 {
		goto a
	}
	Dw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+717)) = uint8(Dw)
	goto b
dj:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+8))
	CS = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 0 < CS {
		goto b
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if 99 <= nS {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = nS + 1
	nU = Fn25472(m, 120)
	a = m.M
	CT = m.ExcPending
	if CT != 0 {
		goto a
	}
	if nU == 0 {
		goto em
	}
	CX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+8))
	cy = Fn25892(m, nU, 0, CY)
	a = m.M
	CZ = m.ExcPending
	if CZ != 0 {
		goto a
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+C0<<2+312))) = cy
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+8))
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	if 0 < C3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = 24041406
	az = e + 144
	C4 = 8
	*(*uint16)(unsafe.Add(a, uint32(az)+4)) = uint16(C4)
	*(*int32)(unsafe.Add(a, uint32(az))) = 24309316
	gT = *(*int32)(unsafe.Add(a, uint32(e+140)))
	if gT == 0 {
		goto en
	}
	C6 = int32(*(*uint16)(unsafe.Add(a, uint32(gT+6))))
	if C6 != 0 {
		goto eo
	}
	C8 = 104
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = gT
	*(*uint16)(unsafe.Add(a, uint32(az)+4)) = uint16(C8)
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 4
aS:
	Fn25905(m, b, az, cy, 0)
	a = m.M
	C9 = m.ExcPending
	if C9 != 0 {
		goto a
	}
	Da = Fn26714(m, az)
	a = m.M
	Db = m.ExcPending
	if Db != 0 {
		goto a
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(e)+140))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Dc
	nV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cy)+88)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cy)+92)) = nW
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(Dd)+16))
	De = *(*int32)(unsafe.Add(a, uint32(nX)))
	Df = *(*int32)(unsafe.Add(a, uint32(De)+12))
	m.T0[Df].(func(*base.Module, int32, int32, int32, int32))(m, nX, nV, nW, cy+24)
	a = m.M
	Dg = m.ExcPending
	if Dg != 0 {
		goto a
	}
	goto b
dw:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+8))
	Cx = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 0 < Cx {
		goto b
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if 99 <= nH {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = nH + 1
	nJ = Fn25472(m, 120)
	a = m.M
	Cy = m.ExcPending
	if Cy != 0 {
		goto a
	}
	if nJ == 0 {
		goto eq
	}
	CC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+8))
	cw = Fn25892(m, nJ, 0, CD)
	a = m.M
	CE = m.ExcPending
	if CE != 0 {
		goto a
	}
	CF = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+CF<<2+312))) = cw
	CG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+8))
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	if 0 < CI {
		goto b
	}
	bj = e + 144
	cx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	CJ = 2
	*(*uint16)(unsafe.Add(a, uint32(bj)+4)) = uint16(CJ)
	*(*int32)(unsafe.Add(a, uint32(bj))) = 24309316
	if uint32(cx) <= 65535 {
		goto er
	}
	if 1114111 < uint32(cx) {
		goto es
	}
	CK = int32(uint32(cx)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(bj)+6)) = uint16(CK)
	nK = cx&1023 | -9216
	nL = 8
	nM = 66
et:
	*(*uint16)(unsafe.Add(a, uint32(bj+nL))) = uint16(nK)
	*(*uint16)(unsafe.Add(a, uint32(bj)+4)) = uint16(nM)
es:
	Fn25905(m, b, bj, cw, 0)
	a = m.M
	CL = m.ExcPending
	if CL != 0 {
		goto a
	}
	CM = Fn26714(m, bj)
	a = m.M
	CN = m.ExcPending
	if CN != 0 {
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cw)+88)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cw)+92)) = nO
	CO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(CO)+16))
	CP = *(*int32)(unsafe.Add(a, uint32(nP)))
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+12))
	m.T0[CQ].(func(*base.Module, int32, int32, int32, int32))(m, nP, nN, nO, cw+24)
	a = m.M
	CR = m.ExcPending
	if CR != 0 {
		goto a
	}
	goto b
dJ:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ea - 1
	nA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+8))
	Cl = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 0 < Cl {
		goto b
	}
	if 100 <= ea {
		goto eu
	}
	gR = b + 312
	nD = *(*int32)(unsafe.Add(a, uint32(gR+ea<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ea
	nE = Fn25472(m, 120)
	a = m.M
	Cm = m.ExcPending
	if Cm != 0 {
		goto a
	}
	if nE == 0 {
		goto ev
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)+8))
	gS = Fn25892(m, nE, 10, Cr)
	a = m.M
	Cs = m.ExcPending
	if Cs != 0 {
		goto a
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(gR+Ct<<2))) = gS
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+8))
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)))
	if 0 < Cw {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(nD)+4)) = gS
	*(*int32)(unsafe.Add(a, uint32(gS)+8)) = nD
	goto b
dI:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = d8 - 1
	nv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+8))
	B9 = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 0 < B9 {
		goto b
	}
	if 100 <= d8 {
		goto ew
	}
	gP = b + 312
	ny = *(*int32)(unsafe.Add(a, uint32(gP+d8<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = d8
	nz = Fn25472(m, 120)
	a = m.M
	Ca = m.ExcPending
	if Ca != 0 {
		goto a
	}
	if nz == 0 {
		goto ex
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+8))
	gQ = Fn25892(m, nz, 12, Cf)
	a = m.M
	Cg = m.ExcPending
	if Cg != 0 {
		goto a
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(gP+Ch<<2))) = gQ
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+8))
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	if 0 < Ck {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ny)+4)) = gQ
	*(*int32)(unsafe.Add(a, uint32(gQ)+8)) = ny
	goto b
dH:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = d6 - 1
	nq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+8))
	BX = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 0 < BX {
		goto b
	}
	if 100 <= d6 {
		goto ey
	}
	gN = b + 312
	nt = *(*int32)(unsafe.Add(a, uint32(gN+d6<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = d6
	nu = Fn25472(m, 120)
	a = m.M
	BY = m.ExcPending
	if BY != 0 {
		goto a
	}
	if nu == 0 {
		goto ez
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+8))
	gO = Fn25892(m, nu, 11, B3)
	a = m.M
	B4 = m.ExcPending
	if B4 != 0 {
		goto a
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(gN+B5<<2))) = gO
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+8))
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	if 0 < B8 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(nt)+4)) = gO
	*(*int32)(unsafe.Add(a, uint32(gO)+8)) = nt
	goto b
dK:
	nn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	no = *(*int32)(unsafe.Add(a, uint32(nn)+8))
	BW = *(*int32)(unsafe.Add(a, uint32(no)))
	if 0 < BW {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(no))) = 66051
	d5 = *(*int32)(unsafe.Add(a, uint32(nn)+12))
	if d5 == 0 {
		goto b
	}
	np = 0
	*(*uint16)(unsafe.Add(a, uint32(d5)+40)) = uint16(np)
	*(*uint16)(unsafe.Add(a, uint32(d5)+8)) = uint16(np)
	W9 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d5))) = W9
	goto b
dx:
	nk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+8))
	BV = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 0 < BV {
		A = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(nl))) = 66051
	d4 = *(*int32)(unsafe.Add(a, uint32(nk)+12))
	if d4 == 0 {
		A = D
		goto c
	}
	nm = 0
	*(*uint16)(unsafe.Add(a, uint32(d4)+40)) = uint16(nm)
	*(*uint16)(unsafe.Add(a, uint32(d4)+8)) = uint16(nm)
	W8 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d4))) = W8
	A = D
	goto c
dl:
	Fn25903(m, b, 1)
	a = m.M
	Bz = m.ExcPending
	if Bz != 0 {
		goto a
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	BA = *(*int32)(unsafe.Add(a, uint32(nb)+8))
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	if 0 < BB {
		goto b
	}
	nc = b + 312
	BC = *(*int32)(unsafe.Add(a, uint32(b)+712))
	nd = *(*int32)(unsafe.Add(a, uint32(nc+BC<<2)))
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+717)))
	if BD == 0 {
		goto eA
	}
	gK = Fn25904(m, b, 6)
	a = m.M
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	d2 = Fn25904(m, b, 8)
	a = m.M
	BF = m.ExcPending
	if BF != 0 {
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(ne)+8))
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	if 0 < BH {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = gK
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = nd
	BI = 1
	*(*uint8)(unsafe.Add(a, uint32(gK)+104)) = uint8(BI)
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	*(*int32)(unsafe.Add(a, uint32(gK)+100)) = BJ
	BK = *(*int32)(unsafe.Add(a, uint32(b)+712))
	nf = 2
	ng = BK - nf
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ng
	*(*int32)(unsafe.Add(a, uint32(nc+ng<<(uint(nf)%32)))) = d2
	d3 = ne
	bM = d2
eB:
	BL = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+105)) = uint8(BL)
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+108)))
	if BM == 0 {
		goto aT
	}
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+718)))
	if BN != 0 {
		goto aT
	}
	BO = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+106)) = uint8(BO)
aT:
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+716)))
	if BP != 0 {
		goto eC
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(d3)+104))
	gL = BQ
eD:
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if gM == 0 {
		goto eE
	}
	cv = Fn25904(m, b, 9)
	a = m.M
	BR = m.ExcPending
	if BR != 0 {
		goto a
	}
	BS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+8))
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	if 0 < BU {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(gM)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = gM
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = cv
	nh = cv
eF:
	*(*int32)(unsafe.Add(a, uint32(gL))) = nh
	ni = b + 712
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(ni)+3)) = nj
	*(*int32)(unsafe.Add(a, uint32(ni))) = nj
	goto b
dk:
	Fn25903(m, b, 1)
	a = m.M
	Bb = m.ExcPending
	if Bb != 0 {
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Bc = *(*int32)(unsafe.Add(a, uint32(m3)+8))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	if 0 < Bd {
		goto b
	}
	Be = *(*int32)(unsafe.Add(a, uint32(b)+712))
	gJ = b + Be<<2
	bL = *(*int32)(unsafe.Add(a, uint32(gJ+312)))
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bL)+92)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(gJ+304)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+88))
	*(*int32)(unsafe.Add(a, uint32(bL)+88)) = m6
	cu = *(*int32)(unsafe.Add(a, uint32(gJ+308)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m3)+16))
	Bf = *(*int32)(unsafe.Add(a, uint32(m7)))
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+12))
	m.T0[Bg].(func(*base.Module, int32, int32, int32, int32))(m, m7, m6, m4, bL+24)
	a = m.M
	Bh = m.ExcPending
	if Bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = bL
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+720))
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+8))
	Bk = *(*int32)(unsafe.Add(a, uint32(m8)))
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+24))
	m.T0[Bl].(func(*base.Module, int32, int32, int32, int32))(m, m8, cu+24, cu, Bj)
	a = m.M
	Bm = m.ExcPending
	if Bm != 0 {
		goto a
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Bn = *(*int32)(unsafe.Add(a, uint32(m9)+8))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	if 0 < Bo {
		goto eG
	}
eH:
	Bv = Fn25893(m, m5)
	a = m.M
	Bw = m.ExcPending
	if Bw != 0 {
		goto a
	}
	Fn24939(m, Bv)
	a = m.M
	Bx = m.ExcPending
	if Bx != 0 {
		goto a
	}
	By = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = By - 3
	goto b
dB:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+712))
	AZ = *(*int32)(unsafe.Add(a, uint32(b+gI<<2+308)))
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(AZ)+88)) = A0
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+8))
	A1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 0 < A1 {
		goto b
	}
	if 99 <= gI {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = gI + 1
	m2 = Fn25472(m, 120)
	a = m.M
	A2 = m.ExcPending
	if A2 != 0 {
		goto a
	}
	if m2 != 0 {
		goto eJ
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+8))
	*(*int32)(unsafe.Add(a, uint32(A9))) = 7
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+Ba<<2+312))) = 0
	goto b
dp:
	Fn25903(m, b, 2)
	a = m.M
	AY = m.ExcPending
	if AY != 0 {
		goto a
	}
	goto b
dr:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+8))
	AO = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 0 < AO {
		goto b
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if 99 <= mW {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = mW + 1
	mY = Fn25472(m, 120)
	a = m.M
	AP = m.ExcPending
	if AP != 0 {
		goto a
	}
	if mY != 0 {
		goto eL
	}
	AV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+8))
	*(*int32)(unsafe.Add(a, uint32(AW))) = 7
	AX = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+AX<<2+312))) = 0
	goto b
dn:
	dW = b + 312
	gF = *(*int32)(unsafe.Add(a, uint32(b)+712))
	mD = dW + gF<<2
	mE = *(*int32)(unsafe.Add(a, uint32(mD-4)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+20))
	if mF != 0 {
		goto eM
	}
	gH = gF
eN:
	mL = 0
	mM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+8))
	AA = *(*int32)(unsafe.Add(a, uint32(mN)))
	if mL < AA {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(mN))) = 66048
	dX = *(*int32)(unsafe.Add(a, uint32(mM)+12))
	if dX == 0 {
		goto aU
	}
	mO = 0
	*(*uint16)(unsafe.Add(a, uint32(dX)+40)) = uint16(mO)
	*(*uint16)(unsafe.Add(a, uint32(dX)+8)) = uint16(mO)
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(dX))) = W3
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = gH - 1
	AB = *(*int32)(unsafe.Add(a, uint32(dW+gH<<2)))
	bh = AB
	bK = b + 4
	bi = mL
r:
	AL = *(*int32)(unsafe.Add(a, uint32(bK)))
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+8))
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	if 0 < AN {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bh
	goto b
do:
	dT = b + 312
	gC = *(*int32)(unsafe.Add(a, uint32(b)+712))
	mm = dT + gC<<2
	mn = *(*int32)(unsafe.Add(a, uint32(mm-4)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+20))
	if mo != 0 {
		goto eO
	}
	gE = gC
eP:
	mu = 0
	mv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+8))
	Am = *(*int32)(unsafe.Add(a, uint32(mw)))
	if mu < Am {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(mw))) = 66048
	dU = *(*int32)(unsafe.Add(a, uint32(mv)+12))
	if dU == 0 {
		goto aV
	}
	mx = 0
	*(*uint16)(unsafe.Add(a, uint32(dU)+40)) = uint16(mx)
	*(*uint16)(unsafe.Add(a, uint32(dU)+8)) = uint16(mx)
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(dU))) = W1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = gE - 1
	An = *(*int32)(unsafe.Add(a, uint32(dT+gE<<2)))
	bf = An
	bJ = b + 4
	bg = mu
s:
	Ax = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+8))
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	if 0 < Az {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	goto b
dq:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	Ab = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 0 < Ab {
		goto F
	}
	mj = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if 99 <= mj {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = mj + 1
	ml = Fn25472(m, 120)
	a = m.M
	Ac = m.ExcPending
	if Ac != 0 {
		goto a
	}
	if ml != 0 {
		goto eR
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)+8))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = 7
	Ak = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+Ak<<2+312))) = 0
F:
	Al = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = Al + 1
	goto b
eQ:
	*(*int32)(unsafe.Add(a, uint32(mi))) = 66051
	dS = *(*int32)(unsafe.Add(a, uint32(mh)+12))
	if dS == 0 {
		goto F
	}
	mk = 0
	*(*uint16)(unsafe.Add(a, uint32(dS)+40)) = uint16(mk)
	*(*uint16)(unsafe.Add(a, uint32(dS)+8)) = uint16(mk)
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(dS))) = W0
	goto F
eR:
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+8))
	Af = Fn25892(m, ml, 7, Ae)
	a = m.M
	Ag = m.ExcPending
	if Ag != 0 {
		goto a
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+Ah<<2+312))) = Af
	goto F
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = cl - 1
	cm = b + 4
	cn = 0
	co = *(*int32)(unsafe.Add(a, uint32(ck)))
	my = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+8))
	Ao = *(*int32)(unsafe.Add(a, uint32(mz)))
	if cn < Ao {
		bf = co
		bJ = cm
		bg = cn
		goto s
	}
	if 100 <= cl {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = cl
	mB = Fn25472(m, 120)
	a = m.M
	Ap = m.ExcPending
	if Ap != 0 {
		goto a
	}
	if mB != 0 {
		goto eU
	}
	Au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+8))
	*(*int32)(unsafe.Add(a, uint32(Av))) = 7
	Aw = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(dT+Aw<<2))) = 0
	bf = co
	bJ = cm
	bg = cn
	goto s
eO:
	ck = mm
	gD = mn
	cl = gC
	mp = mo
eV:
	if mp < 4 {
		goto eS
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(mq)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(gD)+12)) = mq
	mr = cl - 1
	ms = *(*int32)(unsafe.Add(a, uint32(ck-8)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+20))
	if mt != 0 {
		ck = ck - 4
		gD = ms
		cl = mr
		mp = mt
		goto eV
	}
	gE = mr
	goto eP
eT:
	*(*int32)(unsafe.Add(a, uint32(mz))) = 66051
	dV = *(*int32)(unsafe.Add(a, uint32(my)+12))
	if dV == 0 {
		bf = co
		bJ = cm
		bg = cn
		goto s
	}
	mA = 0
	*(*uint16)(unsafe.Add(a, uint32(dV)+40)) = uint16(mA)
	*(*uint16)(unsafe.Add(a, uint32(dV)+8)) = uint16(mA)
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(dV))) = W2
	bf = co
	bJ = cm
	bg = cn
	goto s
eU:
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)+8))
	mC = Fn25892(m, mB, 9, Ar)
	a = m.M
	As = m.ExcPending
	if As != 0 {
		goto a
	}
	At = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(dT+At<<2))) = mC
	bf = co
	bJ = cm
	bg = mC
	goto s
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = cq - 1
	cr = b + 4
	cs = 0
	ct = *(*int32)(unsafe.Add(a, uint32(cp)))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+8))
	AC = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if cs < AC {
		bh = ct
		bK = cr
		bi = cs
		goto r
	}
	if 100 <= cq {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = cq
	mS = Fn25472(m, 120)
	a = m.M
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	if mS != 0 {
		goto eY
	}
	AI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)+8))
	*(*int32)(unsafe.Add(a, uint32(AJ))) = 7
	AK = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(dW+AK<<2))) = 0
	bh = ct
	bK = cr
	bi = cs
	goto r
eM:
	cp = mD
	gG = mE
	cq = gF
	mG = mF
eZ:
	if mG < 4 {
		goto eW
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(mH)+4)) = gG
	*(*int32)(unsafe.Add(a, uint32(gG)+12)) = mH
	mI = cq - 1
	mJ = *(*int32)(unsafe.Add(a, uint32(cp-8)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+20))
	if mK != 0 {
		cp = cp - 4
		gG = mJ
		cq = mI
		mG = mK
		goto eZ
	}
	gH = mI
	goto eN
eX:
	*(*int32)(unsafe.Add(a, uint32(mQ))) = 66051
	dY = *(*int32)(unsafe.Add(a, uint32(mP)+12))
	if dY == 0 {
		bh = ct
		bK = cr
		bi = cs
		goto r
	}
	mR = 0
	*(*uint16)(unsafe.Add(a, uint32(dY)+40)) = uint16(mR)
	*(*uint16)(unsafe.Add(a, uint32(dY)+8)) = uint16(mR)
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(dY))) = W4
	bh = ct
	bK = cr
	bi = cs
	goto r
eY:
	AE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+8))
	mT = Fn25892(m, mS, 8, AF)
	a = m.M
	AG = m.ExcPending
	if AG != 0 {
		goto a
	}
	AH = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(dW+AH<<2))) = mT
	bh = ct
	bK = cr
	bi = mT
	goto r
eK:
	*(*int32)(unsafe.Add(a, uint32(mV))) = 66051
	dZ = *(*int32)(unsafe.Add(a, uint32(mU)+12))
	if dZ == 0 {
		goto b
	}
	mX = 0
	*(*uint16)(unsafe.Add(a, uint32(dZ)+40)) = uint16(mX)
	*(*uint16)(unsafe.Add(a, uint32(dZ)+8)) = uint16(mX)
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(dZ))) = W5
	goto b
eL:
	AQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+8))
	AS = Fn25892(m, mY, 15, AR)
	a = m.M
	AT = m.ExcPending
	if AT != 0 {
		goto a
	}
	AU = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+AU<<2+312))) = AS
	goto b
eI:
	*(*int32)(unsafe.Add(a, uint32(m0))) = 66051
	d0 = *(*int32)(unsafe.Add(a, uint32(mZ)+12))
	if d0 == 0 {
		goto b
	}
	m1 = 0
	*(*uint16)(unsafe.Add(a, uint32(d0)+40)) = uint16(m1)
	*(*uint16)(unsafe.Add(a, uint32(d0)+8)) = uint16(m1)
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d0))) = W6
	goto b
eJ:
	A3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+8))
	A5 = Fn25892(m, m2, 7, A4)
	a = m.M
	A6 = m.ExcPending
	if A6 != 0 {
		goto a
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+A7<<2+312))) = A5
	goto b
eG:
	d1 = *(*int32)(unsafe.Add(a, uint32(m9)+12))
	if d1 != 0 {
		goto e0
	}
e1:
	Bp = Fn25893(m, bL)
	a = m.M
	Bq = m.ExcPending
	if Bq != 0 {
		goto a
	}
	Fn24939(m, Bp)
	a = m.M
	Br = m.ExcPending
	if Br != 0 {
		goto a
	}
	Bs = Fn25893(m, cu)
	a = m.M
	Bt = m.ExcPending
	if Bt != 0 {
		goto a
	}
	Fn24939(m, Bs)
	a = m.M
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	goto eH
e0:
	na = 0
	*(*uint16)(unsafe.Add(a, uint32(d1)+40)) = uint16(na)
	*(*uint16)(unsafe.Add(a, uint32(d1)+8)) = uint16(na)
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d1))) = W7
	goto e1
eA:
	d3 = nb
	bM = nd
	goto eB
eC:
	gL = d3 + 100
	goto eD
eE:
	nh = bM
	goto eF
ey:
	*(*int32)(unsafe.Add(a, uint32(nr))) = 66051
	d7 = *(*int32)(unsafe.Add(a, uint32(nq)+12))
	if d7 == 0 {
		goto b
	}
	ns = 0
	*(*uint16)(unsafe.Add(a, uint32(d7)+40)) = uint16(ns)
	*(*uint16)(unsafe.Add(a, uint32(d7)+8)) = uint16(ns)
	Xa = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d7))) = Xa
	goto b
ez:
	BZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+8))
	*(*int32)(unsafe.Add(a, uint32(B0))) = 7
	B1 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(gN+B1<<2))) = 0
	goto b
ew:
	*(*int32)(unsafe.Add(a, uint32(nw))) = 66051
	d9 = *(*int32)(unsafe.Add(a, uint32(nv)+12))
	if d9 == 0 {
		goto b
	}
	nx = 0
	*(*uint16)(unsafe.Add(a, uint32(d9)+40)) = uint16(nx)
	*(*uint16)(unsafe.Add(a, uint32(d9)+8)) = uint16(nx)
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d9))) = Xb
	goto b
ex:
	Cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+8))
	*(*int32)(unsafe.Add(a, uint32(Cc))) = 7
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(gP+Cd<<2))) = 0
	goto b
eu:
	*(*int32)(unsafe.Add(a, uint32(nB))) = 66051
	eb = *(*int32)(unsafe.Add(a, uint32(nA)+12))
	if eb == 0 {
		goto b
	}
	nC = 0
	*(*uint16)(unsafe.Add(a, uint32(eb)+40)) = uint16(nC)
	*(*uint16)(unsafe.Add(a, uint32(eb)+8)) = uint16(nC)
	Xc = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(eb))) = Xc
	goto b
ev:
	Cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+8))
	*(*int32)(unsafe.Add(a, uint32(Co))) = 7
	Cp = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(gR+Cp<<2))) = 0
	goto b
ep:
	*(*int32)(unsafe.Add(a, uint32(nG))) = 66051
	ec = *(*int32)(unsafe.Add(a, uint32(nF)+12))
	if ec == 0 {
		goto b
	}
	nI = 0
	*(*uint16)(unsafe.Add(a, uint32(ec)+40)) = uint16(nI)
	*(*uint16)(unsafe.Add(a, uint32(ec)+8)) = uint16(nI)
	Xd = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ec))) = Xd
	goto b
eq:
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+8))
	*(*int32)(unsafe.Add(a, uint32(CA))) = 7
	CB = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+CB<<2+312))) = 0
	goto b
er:
	nK = cx
	nL = 6
	nM = 34
	goto et
el:
	*(*int32)(unsafe.Add(a, uint32(nR))) = 66051
	ed = *(*int32)(unsafe.Add(a, uint32(nQ)+12))
	if ed == 0 {
		goto b
	}
	nT = 0
	*(*uint16)(unsafe.Add(a, uint32(ed)+40)) = uint16(nT)
	*(*uint16)(unsafe.Add(a, uint32(ed)+8)) = uint16(nT)
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ed))) = Xe
	goto b
em:
	CU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	CV = *(*int32)(unsafe.Add(a, uint32(CU)+8))
	*(*int32)(unsafe.Add(a, uint32(CV))) = 7
	CW = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+CW<<2+312))) = 0
	goto b
en:
	C5 = 2
	*(*uint16)(unsafe.Add(a, uint32(az)+4)) = uint16(C5)
	goto aS
eo:
	C7 = 1
	*(*uint16)(unsafe.Add(a, uint32(az)+4)) = uint16(C7)
	*(*int64)(unsafe.Add(a, uint32(az)+12)) = 0
	goto aS
ej:
	*(*int32)(unsafe.Add(a, uint32(nZ))) = 66051
	ee = *(*int32)(unsafe.Add(a, uint32(nY)+12))
	if ee == 0 {
		goto b
	}
	n1 = 0
	*(*uint16)(unsafe.Add(a, uint32(ee)+40)) = uint16(n1)
	*(*uint16)(unsafe.Add(a, uint32(ee)+8)) = uint16(n1)
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ee))) = Xf
	goto b
ek:
	Dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+8))
	*(*int32)(unsafe.Add(a, uint32(Dk))) = 7
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+Dl<<2+312))) = 0
	goto b
eh:
	*(*int32)(unsafe.Add(a, uint32(n8))) = 66051
	ef = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	if ef == 0 {
		goto b
	}
	oa = 0
	*(*uint16)(unsafe.Add(a, uint32(ef)+40)) = uint16(oa)
	*(*uint16)(unsafe.Add(a, uint32(ef)+8)) = uint16(oa)
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ef))) = Xg
	goto b
ei:
	Dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+8))
	*(*int32)(unsafe.Add(a, uint32(DA))) = 7
	DB = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+DB<<2+312))) = 0
	goto b
ec:
	DK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ah)>>4)&268435454)+uint32(_consts[3]))))
	eg = ah&31 + DK<<2
	goto Z
ed:
	if uint32(ah) < 56320 {
		goto e2
	}
	od = 0
e3:
	DL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ah)>>4)&268435454+od)+uint32(_consts[3]))))
	eg = ah&31 + DL<<2
	goto Z
e2:
	od = 640
	goto e3
ee:
	og = -1
	goto ef
eg:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+8))
	DO = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 0 < DO {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(oi))) = 66051
	eh = *(*int32)(unsafe.Add(a, uint32(oh)+12))
	if eh == 0 {
		goto b
	}
	oj = 0
	*(*uint16)(unsafe.Add(a, uint32(eh)+40)) = uint16(oj)
	*(*uint16)(unsafe.Add(a, uint32(eh)+8)) = uint16(oj)
	Xj = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(eh))) = Xj
	goto b
d0:
	D2 = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(D2)
	goto aP
d1:
	D4 = 1
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(D4)
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = 0
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 24041426
	N = e + 76
	En = 8
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(En)
	*(*int32)(unsafe.Add(a, uint32(N))) = 24309316
	gZ = *(*int32)(unsafe.Add(a, uint32(e+68)))
	if gZ == 0 {
		goto e4
	}
	Ep = int32(*(*uint16)(unsafe.Add(a, uint32(gZ+14))))
	if Ep != 0 {
		goto e5
	}
	Er = 232
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = gZ
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(Er)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 8
aW:
	ox = 0
	oy = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if oy&1 != 0 {
		goto e6
	}
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if oz&1 != 0 {
		ej = ox
		goto aa
	}
	Et = *(*int32)(unsafe.Add(a, uint32(k)+8))
	oA = base.I32_extend16_s(oy)
	if oA < 0 {
		goto e7
	}
	g0 = oA >> 5
e8:
	Eu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	g1 = base.I32_extend16_s(oz)
	if g1 < 0 {
		goto e9
	}
	oB = g1 >> 5
fa:
	if g0 != oB {
		ej = ox
		goto aa
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if g1&2 != 0 {
		goto fb
	}
	oC = Ev
fc:
	Ew = Fn26726(m, k, oC, g0)
	a = m.M
	ej = base.B2i32(Ew != 0)
aa:
	Ex = Fn26714(m, N)
	a = m.M
	Ey = m.ExcPending
	if Ey != 0 {
		goto a
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Ez
	if ej&1 != 0 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 24041442
	O = e + 76
	EC = 8
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(EC)
	*(*int32)(unsafe.Add(a, uint32(O))) = 24309316
	g2 = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	if g2 == 0 {
		goto fe
	}
	EE = int32(*(*uint16)(unsafe.Add(a, uint32(g2+14))))
	if EE != 0 {
		goto ff
	}
	EG = 232
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = g2
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(EG)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 8
aX:
	oE = 0
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if oF&1 != 0 {
		goto fg
	}
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if oG&1 != 0 {
		ek = oE
		goto ab
	}
	EI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	oH = base.I32_extend16_s(oF)
	if oH < 0 {
		goto fh
	}
	g3 = oH >> 5
fi:
	EJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	g4 = base.I32_extend16_s(oG)
	if g4 < 0 {
		goto fj
	}
	oI = g4 >> 5
fk:
	if g3 != oI {
		ek = oE
		goto ab
	}
	EK = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if g4&2 != 0 {
		goto fl
	}
	oJ = EK
fm:
	EL = Fn26726(m, k, oJ, g3)
	a = m.M
	ek = base.B2i32(EL != 0)
ab:
	EM = Fn26714(m, O)
	a = m.M
	EN = m.ExcPending
	if EN != 0 {
		goto a
	}
	EO = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = EO
	if ek&1 != 0 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 24041458
	P = e + 76
	ER = 8
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(ER)
	*(*int32)(unsafe.Add(a, uint32(P))) = 24309316
	g5 = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if g5 == 0 {
		goto fo
	}
	ET = int32(*(*uint16)(unsafe.Add(a, uint32(g5+24))))
	if ET != 0 {
		goto fp
	}
	EV = 392
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = g5
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(EV)
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 13
aY:
	oL = 0
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if oM&1 != 0 {
		goto fq
	}
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if oN&1 != 0 {
		el = oL
		goto ac
	}
	EX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	oO = base.I32_extend16_s(oM)
	if oO < 0 {
		goto fr
	}
	g6 = oO >> 5
fs:
	EY = *(*int32)(unsafe.Add(a, uint32(P)+8))
	g7 = base.I32_extend16_s(oN)
	if g7 < 0 {
		goto ft
	}
	oP = g7 >> 5
fu:
	if g6 != oP {
		el = oL
		goto ac
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if g7&2 != 0 {
		goto fv
	}
	oQ = EZ
fw:
	E0 = Fn26726(m, k, oQ, g6)
	a = m.M
	el = base.B2i32(E0 != 0)
ac:
	E1 = Fn26714(m, P)
	a = m.M
	E2 = m.ExcPending
	if E2 != 0 {
		goto a
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E3
	if el&1 != 0 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 24041484
	Q = e + 76
	E6 = 8
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(E6)
	*(*int32)(unsafe.Add(a, uint32(Q))) = 24309316
	g8 = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if g8 == 0 {
		goto fy
	}
	E8 = int32(*(*uint16)(unsafe.Add(a, uint32(g8+24))))
	if E8 != 0 {
		goto fz
	}
	Fa = 392
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = g8
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(Fa)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 13
aZ:
	oS = 0
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if oT&1 != 0 {
		goto fA
	}
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if oU&1 != 0 {
		em = oS
		goto ad
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	oV = base.I32_extend16_s(oT)
	if oV < 0 {
		goto fB
	}
	g9 = oV >> 5
fC:
	Fd = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ha = base.I32_extend16_s(oU)
	if ha < 0 {
		goto fD
	}
	oW = ha >> 5
fE:
	if g9 != oW {
		em = oS
		goto ad
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if ha&2 != 0 {
		goto fF
	}
	oX = Fe
fG:
	Ff = Fn26726(m, k, oX, g9)
	a = m.M
	em = base.B2i32(Ff != 0)
ad:
	Fg = Fn26714(m, Q)
	a = m.M
	Fh = m.ExcPending
	if Fh != 0 {
		goto a
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Fi
	if em&1 != 0 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 24041510
	R = e + 76
	Fl = 8
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(Fl)
	*(*int32)(unsafe.Add(a, uint32(R))) = 24309316
	hb = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if hb == 0 {
		goto fI
	}
	Fn = int32(*(*uint16)(unsafe.Add(a, uint32(hb+36))))
	if Fn != 0 {
		goto fJ
	}
	Fp = 584
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = hb
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(Fp)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 19
a0:
	oZ = 0
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if o0&1 != 0 {
		goto fK
	}
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if o1&1 != 0 {
		en = oZ
		goto ae
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o2 = base.I32_extend16_s(o0)
	if o2 < 0 {
		goto fL
	}
	hc = o2 >> 5
fM:
	Fs = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hd = base.I32_extend16_s(o1)
	if hd < 0 {
		goto fN
	}
	o3 = hd >> 5
fO:
	if hc != o3 {
		en = oZ
		goto ae
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if hd&2 != 0 {
		goto fP
	}
	o4 = Ft
fQ:
	Fu = Fn26726(m, k, o4, hc)
	a = m.M
	en = base.B2i32(Fu != 0)
ae:
	Fv = Fn26714(m, R)
	a = m.M
	Fw = m.ExcPending
	if Fw != 0 {
		goto a
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Fx
	if en&1 != 0 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 24041548
	S = e + 76
	FC = 8
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(FC)
	*(*int32)(unsafe.Add(a, uint32(S))) = 24309316
	he = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if he == 0 {
		goto fS
	}
	FE = int32(*(*uint16)(unsafe.Add(a, uint32(he+40))))
	if FE != 0 {
		goto fT
	}
	FG = 648
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = he
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(FG)
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 21
a1:
	o5 = 0
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if o6&1 != 0 {
		goto fU
	}
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if o7&1 != 0 {
		eo = o5
		goto af
	}
	FI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o8 = base.I32_extend16_s(o6)
	if o8 < 0 {
		goto fV
	}
	hf = o8 >> 5
fW:
	FJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hg = base.I32_extend16_s(o7)
	if hg < 0 {
		goto fX
	}
	o9 = hg >> 5
fY:
	if hf != o9 {
		eo = o5
		goto af
	}
	FK = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if hg&2 != 0 {
		goto fZ
	}
	pa = FK
f0:
	FL = Fn26726(m, k, pa, hf)
	a = m.M
	eo = base.B2i32(FL != 0)
af:
	FM = Fn26714(m, S)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto a
	}
	FO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = FO
	if eo&1 != 0 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 24041590
	T = e + 76
	FT = 8
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(FT)
	*(*int32)(unsafe.Add(a, uint32(T))) = 24309316
	hh = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if hh == 0 {
		goto f2
	}
	FV = int32(*(*uint16)(unsafe.Add(a, uint32(hh+34))))
	if FV != 0 {
		goto f3
	}
	FX = 552
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = hh
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(FX)
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 18
a2:
	pb = 0
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if pc&1 != 0 {
		goto f4
	}
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if pd&1 != 0 {
		ep = pb
		goto ag
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	pe = base.I32_extend16_s(pc)
	if pe < 0 {
		goto f5
	}
	hi = pe >> 5
f6:
	F0 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hj = base.I32_extend16_s(pd)
	if hj < 0 {
		goto f7
	}
	pf = hj >> 5
f8:
	if hi != pf {
		ep = pb
		goto ag
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if hj&2 != 0 {
		goto f9
	}
	pg = F1
ga:
	F2 = Fn26726(m, k, pg, hi)
	a = m.M
	ep = base.B2i32(F2 != 0)
ag:
	F3 = Fn26714(m, T)
	a = m.M
	F4 = m.ExcPending
	if F4 != 0 {
		goto a
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F5
	if ep&1 != 0 {
		goto gb
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+8))
	Ge = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 0 < Ge {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(pj))) = 66060
	eq = *(*int32)(unsafe.Add(a, uint32(pi)+12))
	if eq == 0 {
		goto a3
	}
	pk = 0
	*(*uint16)(unsafe.Add(a, uint32(eq)+40)) = uint16(pk)
	*(*uint16)(unsafe.Add(a, uint32(eq)+8)) = uint16(pk)
	Xl = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(eq))) = Xl
a3:
	Gf = Fn26714(m, k)
	a = m.M
	Gg = m.ExcPending
	if Gg != 0 {
		goto a
	}
	goto b
aQ:
	Ek = Fn26714(m, J)
	a = m.M
	El = m.ExcPending
	if El != 0 {
		goto a
	}
	Em = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Em
	goto aR
d2:
	D6 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	ow = D6
	goto eb
d3:
	gX = D7
	goto d4
d5:
	ot = D8
	goto d6
d7:
	ou = e + 82
	goto d8
d9:
	ov = k + 6
	goto ea
e4:
	Eo = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(Eo)
	goto aW
e5:
	Eq = 1
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(Eq)
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 0
	goto aW
e6:
	Es = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	ej = Es
	goto aa
e7:
	g0 = Et
	goto e8
e9:
	oB = Eu
	goto fa
fb:
	oC = e + 82
	goto fc
fd:
	oD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(oD)+104)) = oD + 88
	EA = Fn26714(m, k)
	a = m.M
	EB = m.ExcPending
	if EB != 0 {
		goto a
	}
	goto b
fe:
	ED = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(ED)
	goto aX
ff:
	EF = 1
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(EF)
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = 0
	goto aX
fg:
	EH = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	ek = EH
	goto ab
fh:
	g3 = EI
	goto fi
fj:
	oI = EJ
	goto fk
fl:
	oJ = e + 82
	goto fm
fn:
	oK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(oK)+104)) = oK + 92
	EP = Fn26714(m, k)
	a = m.M
	EQ = m.ExcPending
	if EQ != 0 {
		goto a
	}
	goto b
fo:
	ES = 2
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(ES)
	goto aY
fp:
	EU = 1
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(EU)
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = 0
	goto aY
fq:
	EW = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	el = EW
	goto ac
fr:
	g6 = EX
	goto fs
ft:
	oP = EY
	goto fu
fv:
	oQ = e + 82
	goto fw
fx:
	oR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(oR)+104)) = oR + 96
	E4 = Fn26714(m, k)
	a = m.M
	E5 = m.ExcPending
	if E5 != 0 {
		goto a
	}
	goto b
fy:
	E7 = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(E7)
	goto aZ
fz:
	E9 = 1
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(E9)
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 0
	goto aZ
fA:
	Fb = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	em = Fb
	goto ad
fB:
	g9 = Fc
	goto fC
fD:
	oW = Fd
	goto fE
fF:
	oX = e + 82
	goto fG
fH:
	oY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(oY)+104)) = oY + 100
	Fj = Fn26714(m, k)
	a = m.M
	Fk = m.ExcPending
	if Fk != 0 {
		goto a
	}
	goto b
fI:
	Fm = 2
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(Fm)
	goto a0
fJ:
	Fo = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(Fo)
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = 0
	goto a0
fK:
	Fq = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	en = Fq
	goto ae
fL:
	hc = Fr
	goto fM
fN:
	o3 = Fs
	goto fO
fP:
	o4 = e + 82
	goto fQ
fR:
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fz = 1
	*(*uint8)(unsafe.Add(a, uint32(Fy)+109)) = uint8(Fz)
	FA = Fn26714(m, k)
	a = m.M
	FB = m.ExcPending
	if FB != 0 {
		goto a
	}
	goto b
fS:
	FD = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(FD)
	goto a1
fT:
	FF = 1
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(FF)
	*(*int64)(unsafe.Add(a, uint32(S)+12)) = 0
	goto a1
fU:
	FH = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	eo = FH
	goto af
fV:
	hf = FI
	goto fW
fX:
	o9 = FJ
	goto fY
fZ:
	pa = e + 82
	goto f0
f1:
	FP = Fn26631(m, b+1184)
	a = m.M
	FQ = m.ExcPending
	if FQ != 0 {
		goto a
	}
	FR = Fn26714(m, k)
	a = m.M
	FS = m.ExcPending
	if FS != 0 {
		goto a
	}
	goto b
f2:
	FU = 2
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(FU)
	goto a2
f3:
	FW = 1
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(FW)
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = 0
	goto a2
f4:
	FY = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	ep = FY
	goto ag
f5:
	hi = FZ
	goto f6
f7:
	pf = F0
	goto f8
f9:
	pg = e + 82
	goto ga
gb:
	ph = Fn23722(m, e+76, 24041264)
	a = m.M
	F6 = m.ExcPending
	if F6 != 0 {
		goto a
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+8))
	Fn26676(m, b+1184, ph, F8)
	a = m.M
	F9 = m.ExcPending
	if F9 != 0 {
		goto a
	}
	Ga = Fn26714(m, ph)
	a = m.M
	Gb = m.ExcPending
	if Gb != 0 {
		goto a
	}
	Gc = Fn26714(m, k)
	a = m.M
	Gd = m.ExcPending
	if Gd != 0 {
		goto a
	}
	goto b
dY:
	*(*int32)(unsafe.Add(a, uint32(pm))) = 66051
	er = *(*int32)(unsafe.Add(a, uint32(pl)+12))
	if er == 0 {
		goto b
	}
	po = 0
	*(*uint16)(unsafe.Add(a, uint32(er)+40)) = uint16(po)
	*(*uint16)(unsafe.Add(a, uint32(er)+8)) = uint16(po)
	Xm = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(er))) = Xm
	goto b
dZ:
	Gk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+8))
	*(*int32)(unsafe.Add(a, uint32(Gl))) = 7
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+Gm<<2+312))) = 0
	goto b
gc:
	pu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bN)+92)) = pu
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(Gy)+16))
	Gz = *(*int32)(unsafe.Add(a, uint32(bN)+88))
	pw = bN + 24
	GA = *(*int32)(unsafe.Add(a, uint32(pv)))
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+12))
	m.T0[GB].(func(*base.Module, int32, int32, int32, int32))(m, pv, Gz+1, pu, pw)
	a = m.M
	GC = m.ExcPending
	if GC != 0 {
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(b)+720))
	GD = *(*int32)(unsafe.Add(a, uint32(px)))
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+20))
	GF = m.T0[GE].(func(*base.Module, int32, int32) int32)(m, px, pw)
	a = m.M
	GG = m.ExcPending
	if GG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = GF
	goto b
dW:
	Gw = *(*int32)(unsafe.Add(a, uint32(bN)))
	if Gw == 2 {
		goto gc
	}
	goto dX
dR:
	pE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+8))
	GR = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 0 < GR {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(pF))) = 7
	ev = *(*int32)(unsafe.Add(a, uint32(pE)+12))
	if ev == 0 {
		goto q
	}
	pG = 0
	*(*uint16)(unsafe.Add(a, uint32(ev)+40)) = uint16(pG)
	*(*uint16)(unsafe.Add(a, uint32(ev)+8)) = uint16(pG)
	Xq = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ev))) = Xq
	goto q
t:
	HB = Fn26607(m, F)
	a = m.M
	HC = m.ExcPending
	if HC != 0 {
		goto a
	}
	Fn24939(m, HB)
	a = m.M
	HD = m.ExcPending
	if HD != 0 {
		goto a
	}
	goto q
dS:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+8))
	GX = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 0 < GX {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pH
	ew = *(*int32)(unsafe.Add(a, uint32(pI)+12))
	if ew == 0 {
		goto t
	}
	pK = 0
	*(*uint16)(unsafe.Add(a, uint32(ew)+40)) = uint16(pK)
	*(*uint16)(unsafe.Add(a, uint32(ew)+8)) = uint16(pK)
	Xr = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ew))) = Xr
	goto t
E:
	Hz = Fn26607(m, bO)
	a = m.M
	HA = m.ExcPending
	if HA != 0 {
		goto a
	}
	goto t
dT:
	pM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+8))
	G3 = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 0 < G3 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(pN))) = 66059
	ex = *(*int32)(unsafe.Add(a, uint32(pM)+12))
	if ex == 0 {
		goto E
	}
	pO = 0
	*(*uint16)(unsafe.Add(a, uint32(ex)+40)) = uint16(pO)
	*(*uint16)(unsafe.Add(a, uint32(ex)+8)) = uint16(pO)
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ex))) = Xs
	goto E
aO:
	Hx = Fn26607(m, bO)
	a = m.M
	Hy = m.ExcPending
	if Hy != 0 {
		goto a
	}
	goto t
dV:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(G9)+16))
	Ha = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	pQ = int32(*(*int16)(unsafe.Add(a, uint32(hm)+4)))
	if pQ < 0 {
		goto gd
	}
	pR = pQ >> 5
ge:
	if pR <= pP {
		goto u
	}
	bP = Fn26731(m, hm, pP)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bP&-2048 == 55296 {
		goto gf
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(hn)+16))
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	He = Fn26734(m, Hc, Hd, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = He
	switch bP - 10 {
	case 0:
		goto gg
	case 1, 2:
		goto gh
	case 3:
		goto G
	default:
	}
	if bP == 133 {
		goto G
	}
	if bP == 8232 {
		goto G
	}
gh:
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Hf + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bP
u:
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+8))
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)))
	if Hn <= 0 {
		goto dU
	}
	goto aO
gd:
	pR = Ha
	goto ge
gf:
	pS = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	Hb = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 0 < Hb {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(pS))) = 12
	ey = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	if ey == 0 {
		goto u
	}
	pT = 0
	*(*uint16)(unsafe.Add(a, uint32(ey)+40)) = uint16(pT)
	*(*uint16)(unsafe.Add(a, uint32(ey)+8)) = uint16(pT)
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ey))) = Xt
	goto u
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bP
	goto u
G:
	pU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pU
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pV = Hh + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pV
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Hi == pU {
		goto ah
	}
	pW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+8))
	Hj = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 0 < Hj {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(pX))) = 66056
	cA = *(*int32)(unsafe.Add(a, uint32(pW)+12))
	if cA == 0 {
		goto a4
	}
	ho = 0
	*(*uint16)(unsafe.Add(a, uint32(cA)+40)) = uint16(ho)
	*(*uint16)(unsafe.Add(a, uint32(cA)+8)) = uint16(ho)
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = ho
	*(*int32)(unsafe.Add(a, uint32(cA))) = pV
a4:
	Hk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(Hk)
	goto ah
gg:
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Hg == 13 {
		goto ah
	}
	goto G
dL:
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+8))
	HJ = *(*int32)(unsafe.Add(a, uint32(p6)))
	hr = HJ
	eH = p5
	hs = p6
	goto aM
dM:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+308))
	p8 = eB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = p8
	if 99 <= eB {
		goto gi
	}
	qc = p8
gj:
	*(*uint16)(unsafe.Add(a, uint32(me+qc<<1))) = uint16(p7)
	goto dN
gi:
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+8))
	HK = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 0 < HK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(qa))) = 66048
	eC = *(*int32)(unsafe.Add(a, uint32(p9)+12))
	if eC == 0 {
		goto a5
	}
	qb = 0
	*(*uint16)(unsafe.Add(a, uint32(eC)+40)) = uint16(qb)
	*(*uint16)(unsafe.Add(a, uint32(eC)+8)) = uint16(qb)
	Xv = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(eC))) = Xv
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eB
	qc = eB
	goto gj
dO:
	Fn25907(m, b, bI)
	a = m.M
	HM = m.ExcPending
	if HM != 0 {
		goto a
	}
	goto dP
dQ:
	HN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eG = qd
	cB = HN
	goto aK
ai:
	*(*int64)(unsafe.Add(a, uint32(aU))) = 4785070309113856
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aU
	HY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)))
	if 0 < HZ {
		goto o
	}
	H0 = *(*int32)(unsafe.Add(a, uint32(l)))
	ql = *(*int32)(unsafe.Add(a, uint32(H0)+116))
	qm = 0
	H1 = *(*int32)(unsafe.Add(a, uint32(ql)+4))
	if H1 <= qm {
		hu = qm
		goto gk
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(ql)+12))
	H3 = *(*int32)(unsafe.Add(a, uint32(H2+0)))
	hu = H3
gk:
	if hu != 0 {
		goto gl
	}
gm:
	qx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if qx != 0 {
		goto gn
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = q5 + 3
	hS = q5
	hT = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = hS + hT
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 24042504
	Jf = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+92)) = uint16(Jf)
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 24309316
	Xy = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = Xy
	Fn26754(m, v+88, v+8)
	a = m.M
	Jg = m.ExcPending
	if Jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = 3
	*(*int32)(unsafe.Add(a, uint32(v)+152)) = 24042512
	Jh = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(Jh)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 24309316
	Xz = *(*int64)(unsafe.Add(a, uint32(v)+152))
	*(*int64)(unsafe.Add(a, uint32(v))) = Xz
	Fn26754(m, v+24, v)
	a = m.M
	Ji = m.ExcPending
	if Ji != 0 {
		goto a
	}
	Jj = *(*int32)(unsafe.Add(a, uint32(l)))
	q6 = *(*int32)(unsafe.Add(a, uint32(Jj)+116))
	q7 = 0
	Jk = *(*int32)(unsafe.Add(a, uint32(q6)+4))
	if Jk <= q7 {
		hU = q7
		goto gp
	}
	Jl = *(*int32)(unsafe.Add(a, uint32(q6)+12))
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl+0)))
	hU = Jm
gp:
	if hU != 0 {
		goto gq
	}
gr:
	Jy = Fn26714(m, v+24)
	a = m.M
	Jz = m.ExcPending
	if Jz != 0 {
		goto a
	}
	JA = Fn26714(m, v+88)
	a = m.M
	JB = m.ExcPending
	if JB != 0 {
		goto a
	}
	goto o
gs:
	*(*int32)(unsafe.Add(a, uint32(ht))) = 7
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = 0
	goto ai
cT:
	ht = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lI = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = lI
	*(*int64)(unsafe.Add(a, uint32(aU)+6)) = lI
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = lI
	HT = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 0 < HT {
		goto ai
	}
	qk = Fn25472(m, 24)
	a = m.M
	HU = m.ExcPending
	if HU != 0 {
		goto a
	}
	if qk == 0 {
		goto gs
	}
	HV = Fn27063(m, qk, ht)
	a = m.M
	HW = m.ExcPending
	if HW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = HV
	goto ai
gl:
	qn = 0
	eJ = hu
gt:
	hv = *(*int32)(unsafe.Add(a, uint32(eJ)+16))
	H4 = *(*int32)(unsafe.Add(a, uint32(hv)+16))
	qo = base.I32_div_s(H4, int32(2))
	if 0 < qo {
		goto gu
	}
gv:
	IE = *(*int32)(unsafe.Add(a, uint32(l)))
	qw = *(*int32)(unsafe.Add(a, uint32(IE)+116))
	eM = qn + 1
	hC = 0
	if eM < hC {
		eN = hC
		goto a7
	}
	IF = *(*int32)(unsafe.Add(a, uint32(qw)+4))
	if IF <= eM {
		eN = hC
		goto a7
	}
	IG = *(*int32)(unsafe.Add(a, uint32(qw)+12))
	IH = *(*int32)(unsafe.Add(a, uint32(IG+eM<<2)))
	eN = IH
a7:
	if eN != 0 {
		qn = eM
		eJ = eN
		goto gt
	}
	goto gm
gu:
	H5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eK = H5
	cC = 0
gw:
	H6 = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(H6+cC<<3)))
	H7 = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	H8 = *(*int32)(unsafe.Add(a, uint32(H7+cC<<3+4)))
	eL = H8 - 1
	qp = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if qp < cD {
		goto gx
	}
	G = eK
	qs = qp
gy:
	H9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if H9 < cD {
		goto gz
	}
	if eL < qs {
		goto gA
	}
gB:
	Iu = *(*int32)(unsafe.Add(a, uint32(G)+16))
	Iv = Fn27080(m, Iu, eJ)
	a = m.M
	Iw = m.ExcPending
	if Iw != 0 {
		goto a
	}
	if Iv == -1 {
		goto gC
	}
gD:
	IC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ID = *(*int32)(unsafe.Add(a, uint32(G)+20))
	qv = ID
	hB = cC + base.B2i32(eL == IC)
gE:
	if hB < qo {
		eK = qv
		cC = hB
		goto gw
	}
	goto gv
gx:
	qq = eK
gF:
	hw = *(*int32)(unsafe.Add(a, uint32(qq)+20))
	qr = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	if qr < cD {
		qq = hw
		goto gF
	}
	G = hw
	qs = qr
	goto gy
gz:
	hx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qt = Fn25472(m, 24)
	a = m.M
	Ia = m.ExcPending
	if Ia != 0 {
		goto a
	}
	if qt == 0 {
		goto gG
	}
	cE = Fn25908(m, qt, G, hx)
	a = m.M
	Ib = m.ExcPending
	if Ib != 0 {
		goto a
	}
	Ic = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 0 < Ic {
		goto gH
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(cE)+20)) = Ih
	*(*int32)(unsafe.Add(a, uint32(cE))) = cD
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cD - 1
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = cE
a8:
	Ii = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)))
	if Ij <= 0 {
		qv = G
		hB = cC
		goto gE
	}
	goto o
gG:
	*(*int32)(unsafe.Add(a, uint32(hx))) = 7
	goto a8
gH:
	hy = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	if hy != 0 {
		goto gI
	}
gJ:
	Fn24939(m, cE)
	a = m.M
	Ig = m.ExcPending
	if Ig != 0 {
		goto a
	}
	goto a8
gI:
	Id = *(*int32)(unsafe.Add(a, uint32(hy)))
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)+4))
	m.T0[Ie].(func(*base.Module, int32))(m, hy)
	a = m.M
	If = m.ExcPending
	if If != 0 {
		goto a
	}
	goto gJ
gA:
	hz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qu = Fn25472(m, 24)
	a = m.M
	Ik = m.ExcPending
	if Ik != 0 {
		goto a
	}
	if qu == 0 {
		goto gK
	}
	cF = Fn25908(m, qu, G, hz)
	a = m.M
	Il = m.ExcPending
	if Il != 0 {
		goto a
	}
	Im = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 0 < Im {
		goto gL
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(cF)+20)) = Ir
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(cF))) = eL + 1
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = cF
a9:
	Is = *(*int32)(unsafe.Add(a, uint32(l)+4))
	It = *(*int32)(unsafe.Add(a, uint32(Is)))
	if 0 < It {
		goto o
	}
	goto gB
gK:
	*(*int32)(unsafe.Add(a, uint32(hz))) = 7
	goto a9
gL:
	hA = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	if hA != 0 {
		goto gM
	}
gN:
	Fn24939(m, cF)
	a = m.M
	Iq = m.ExcPending
	if Iq != 0 {
		goto a
	}
	goto a9
gM:
	In = *(*int32)(unsafe.Add(a, uint32(hA)))
	Io = *(*int32)(unsafe.Add(a, uint32(In)+4))
	m.T0[Io].(func(*base.Module, int32))(m, hA)
	a = m.M
	Ip = m.ExcPending
	if Ip != 0 {
		goto a
	}
	goto gN
gC:
	Ix = *(*int32)(unsafe.Add(a, uint32(G)+16))
	Iy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn27071(m, Ix, eJ, Iy)
	a = m.M
	Iz = m.ExcPending
	if Iz != 0 {
		goto a
	}
	IA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	IB = *(*int32)(unsafe.Add(a, uint32(IA)))
	if 0 < IB {
		goto o
	}
	goto gD
gn:
	H = qx
	bQ = 0
gO:
	qy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if qy == H {
		goto ba
	}
	cG = qy
gP:
	II = *(*int32)(unsafe.Add(a, uint32(H)+16))
	IJ = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	IK = Fn27081(m, II, IJ)
	a = m.M
	IL = m.ExcPending
	if IL != 0 {
		goto a
	}
	if IK != 0 {
		goto gQ
	}
	qz = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	if qz != H {
		cG = qz
		goto gP
	}
ba:
	IO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if IO != 0 {
		bk = bQ
		goto H
	}
	IP = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+13)) = uint8(IP)
	qA = *(*int32)(unsafe.Add(a, uint32(H)+16))
	IQ = *(*int32)(unsafe.Add(a, uint32(qA)+4))
	if 0 < IQ {
		goto gR
	}
	qV = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = qV + 3
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = qV + 1
	bk = bQ
H:
	qY = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if qY != 0 {
		H = qY
		bQ = bk
		goto gO
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = qZ + 3
	q0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if q0 == 0 {
		hS = qZ
		hT = bk
		goto a6
	}
	bl = q0
gS:
	I4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+12)))
	if I4 != 1 {
		goto aj
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	I6 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	q1 = 1
	q2 = I5 + I6 - q1
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = q2
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+13)))
	if I7 != q1 {
		goto aj
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	I8 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if I8 <= 0 {
		goto aj
	}
	cM = 0
gT:
	hQ = 0
	if cM < hQ {
		hR = hQ
		goto bb
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if I9 <= cM {
		hR = hQ
		goto bb
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja+cM<<2)))
	hR = Jb
bb:
	Fn25909(m, l, hR, q2)
	a = m.M
	Jc = m.ExcPending
	if Jc != 0 {
		goto a
	}
	q3 = cM + 1
	Jd = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if q3 < Jd {
		cM = q3
		goto gT
	}
aj:
	q4 = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if q4 != 0 {
		bl = q4
		goto gS
	}
	Je = *(*int32)(unsafe.Add(a, uint32(l)+24))
	hS = Je
	hT = bk
	goto a6
gQ:
	IM = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = IM
	IN = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+12)))
	*(*uint8)(unsafe.Add(a, uint32(H)+12)) = uint8(IN)
	goto ba
gU:
	qW = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+12)) = uint8(qW)
	qX = bQ + qW
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = qX
	bk = qX
	goto H
gR:
	hD = qA
	cH = 0
gV:
	hE = 0
	if cH < hE {
		hF = hE
		goto bc
	}
	IR = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	if IR <= cH {
		hF = hE
		goto bc
	}
	IS = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	IT = *(*int32)(unsafe.Add(a, uint32(IS+cH<<2)))
	hF = IT
bc:
	qB = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	if qB == 0 {
		goto ak
	}
	bR = *(*int32)(unsafe.Add(a, uint32(qB)+4))
	if bR == 0 {
		goto ak
	}
	IU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if IU != 2 {
		goto ak
	}
	hG = bR + 24
	hH = 0
	IV = *(*int32)(unsafe.Add(a, uint32(bR)+32))
	qC = int32(*(*int16)(unsafe.Add(a, uint32(bR)+28)))
	if qC < hH {
		goto gW
	}
	eO = qC >> 5
gX:
	qD = int32(*(*uint16)(unsafe.Add(a, uint32(hG)+4)))
	if qD&1 != 0 {
		cJ = 255
		goto I
	}
	IW = *(*int32)(unsafe.Add(a, uint32(hG)+8))
	hI = base.I32_extend16_s(qD)
	if hI < 0 {
		goto gY
	}
	eP = hI >> 5
gZ:
	if hH < eP {
		goto g0
	}
	hJ = eP
g1:
	qE = eP - hJ
	if eO < qE {
		goto g2
	}
	qF = qE
g3:
	qG = 0
	if qG <= eO {
		goto g4
	}
	cI = qG
g5:
	IX = *(*int32)(unsafe.Add(a, uint32(hG)+16))
	qH = 24042520
	eQ = Fn26959(m, 24042520)
	a = m.M
	IY = base.B2i32(cI < eQ)
	hK = base.B2i32(eQ < cI) - IY
	if cI < eQ {
		goto g6
	}
	hL = eQ
g7:
	if hL <= 0 {
		cJ = hK
		goto I
	}
	if hI&2 != 0 {
		goto g8
	}
	qI = IX
g9:
	qJ = hJ<<1 + qI
	if qJ == qH {
		cJ = hK
		goto I
	}
	hM = qJ
	qK = hL + 1
	hN = qH
ha:
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(hM))))
	qM = int32(*(*uint16)(unsafe.Add(a, uint32(hN))))
	if qL == qM {
		goto hb
	}
	cJ = int32(uint32(qL-qM)>>15) | 1
I:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 24042520
	if base.I32_extend8_s(cJ) == 0 {
		goto gU
	}
ak:
	qQ = cH + 1
	cK = *(*int32)(unsafe.Add(a, uint32(H)+16))
	qR = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if qQ < qR {
		hD = cK
		cH = qQ
		goto gV
	}
	qS = *(*int32)(unsafe.Add(a, uint32(l)+24))
	qT = qS + 3
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = qT
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = qS + 1
	if qR <= 0 {
		bk = bQ
		goto H
	}
	cL = 0
hc:
	hO = 0
	if cL < hO {
		hP = hO
		goto bd
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if IZ <= cL {
		hP = hO
		goto bd
	}
	I0 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	I1 = *(*int32)(unsafe.Add(a, uint32(I0+cL<<2)))
	hP = I1
bd:
	Fn25909(m, l, hP, qT)
	a = m.M
	I2 = m.ExcPending
	if I2 != 0 {
		goto a
	}
	qU = cL + 1
	I3 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if qU < I3 {
		cL = qU
		goto hc
	}
	bk = bQ
	goto H
gW:
	eO = IV
	goto gX
gY:
	eP = IW
	goto gZ
g0:
	hJ = hH
	goto g1
g2:
	qF = eO
	goto g3
g4:
	cI = qF
	goto g5
g6:
	hL = cI
	goto g7
g8:
	qI = bR + 30
	goto g9
hb:
	qN = 2
	qO = 1
	qP = qK - qO
	if qO < qP {
		hM = hM + qN
		qK = qP
		hN = hN + qN
		goto ha
	}
	cJ = hK
	goto I
gq:
	eS = hU
	cN = 1
hd:
	q8 = *(*int32)(unsafe.Add(a, uint32(eS)+16))
	Jn = Fn26619(m, q8, v+88)
	a = m.M
	Jo = m.ExcPending
	if Jo != 0 {
		goto a
	}
	if Jn != 0 {
		goto he
	}
hf:
	Jq = Fn26619(m, q8, v+24)
	a = m.M
	Jr = m.ExcPending
	if Jr != 0 {
		goto a
	}
	if Jq != 0 {
		goto hg
	}
hh:
	Ju = *(*int32)(unsafe.Add(a, uint32(l)))
	q9 = *(*int32)(unsafe.Add(a, uint32(Ju)+116))
	hV = 0
	if cN < hV {
		eT = hV
		goto be
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(q9)+4))
	if Jv <= cN {
		eT = hV
		goto be
	}
	Jw = *(*int32)(unsafe.Add(a, uint32(q9)+12))
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw+cN<<2)))
	eT = Jx
be:
	if eT != 0 {
		eS = eT
		cN = cN + 1
		goto hd
	}
	goto gr
he:
	Fn25909(m, l, eS, 1)
	a = m.M
	Jp = m.ExcPending
	if Jp != 0 {
		goto a
	}
	goto hf
hg:
	Fn25909(m, l, eS, 2)
	a = m.M
	Js = m.ExcPending
	if Js != 0 {
		goto a
	}
	Jt = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(Jt)
	goto hh
cU:
	*(*int32)(unsafe.Add(a, uint32(j))) = 7
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ra
	a6 = p
	a7 = g
	a8 = c
	bD = s
	a9 = c
	C = j
	ba = q
	bb = t
	gi = ra
	goto C
cV:
	JF = Fn27063(m, rb, j)
	a = m.M
	JG = m.ExcPending
	if JG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = JF
	goto Y
cW:
	rg = Fn25472(m, 120)
	a = m.M
	JS = m.ExcPending
	if JS != 0 {
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if rg == 0 {
		goto hi
	}
	bS = Fn25892(m, rg, 8, rh)
	a = m.M
	JT = m.ExcPending
	if JT != 0 {
		goto a
	}
	JU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	JV = *(*int32)(unsafe.Add(a, uint32(JU)))
	if 0 < JV {
		goto hj
	}
	ri = Fn25472(m, 120)
	a = m.M
	JZ = m.ExcPending
	if JZ != 0 {
		goto a
	}
	rj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ri == 0 {
		goto hk
	}
	eU = Fn25892(m, ri, 3, rj)
	a = m.M
	J0 = m.ExcPending
	if J0 != 0 {
		goto a
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)))
	if J2 <= 0 {
		goto hl
	}
	J3 = Fn25893(m, eU)
	a = m.M
	J4 = m.ExcPending
	if J4 != 0 {
		goto a
	}
	Fn24939(m, J3)
	a = m.M
	J5 = m.ExcPending
	if J5 != 0 {
		goto a
	}
hm:
	J6 = Fn25893(m, bS)
	a = m.M
	J7 = m.ExcPending
	if J7 != 0 {
		goto a
	}
	Fn24939(m, J6)
	a = m.M
	J8 = m.ExcPending
	if J8 != 0 {
		goto a
	}
	X = p
	Y = g
	w = c
	Z = s
	aa = c
	x = j
	ab = q
	ac = t
	goto d
hi:
	*(*int32)(unsafe.Add(a, uint32(rh))) = 7
	X = p
	Y = g
	w = c
	Z = s
	aa = c
	x = j
	ab = q
	ac = t
	goto d
hj:
	JW = Fn25893(m, bS)
	a = m.M
	JX = m.ExcPending
	if JX != 0 {
		goto a
	}
	Fn24939(m, JW)
	a = m.M
	JY = m.ExcPending
	if JY != 0 {
		goto a
	}
	X = p
	Y = g
	w = c
	Z = s
	aa = c
	x = j
	ab = q
	ac = t
	goto d
hl:
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = eU
	rk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J9 = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = J9
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(eU)+100)) = 2
	*(*int32)(unsafe.Add(a, uint32(rk))) = bS
	goto cX
hk:
	*(*int32)(unsafe.Add(a, uint32(rj))) = 7
	goto hm
cY:
	*(*int32)(unsafe.Add(a, uint32(rm))) = 7
	X = p
	Y = g
	w = c
	Z = s
	aa = c
	x = j
	ab = q
	ac = t
	goto d
cZ:
	Ke = Fn25893(m, aN)
	a = m.M
	Kf = m.ExcPending
	if Kf != 0 {
		goto a
	}
	Fn24939(m, Ke)
	a = m.M
	Kg = m.ExcPending
	if Kg != 0 {
		goto a
	}
	X = p
	Y = g
	w = c
	Z = s
	aa = c
	x = j
	ab = q
	ac = t
	goto d
c1:
	*(*int32)(unsafe.Add(a, uint32(hW)+4)) = aN
	Ko = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(Ko))) = aN
	Fn25897(m, aN, rq, 0)
	a = m.M
	Kp = m.ExcPending
	if Kp != 0 {
		goto a
	}
	Kq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Kq)))
	Kr = m.G0
	m.G0 = Kr - 32
	Ks = m.G0
	if Ks < 0 {
		goto hn
	}
	if aA != 0 {
		goto ho
	}
hp:
	KF = m.G0
	m.G0 = KF + 32
	KG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	KH = *(*int32)(unsafe.Add(a, uint32(KG)))
	Fn25919(m, d, KH)
	a = m.M
	KI = m.ExcPending
	if KI != 0 {
		goto a
	}
	KJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)))
	Fn25920(m, d, KK)
	a = m.M
	KL = m.ExcPending
	if KL != 0 {
		goto a
	}
	KM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	KN = *(*int32)(unsafe.Add(a, uint32(KM)))
	Fn25921(m, d, KN)
	a = m.M
	KO = m.ExcPending
	if KO != 0 {
		goto a
	}
	rs = *(*int32)(unsafe.Add(a, uint32(d)))
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(rs)+108)))
	if KP != 0 {
		goto hq
	}
	rz = rs
hr:
	LB = *(*int32)(unsafe.Add(a, uint32(rz)+112))
	LC = int32(*(*int8)(unsafe.Add(a, uint32(LB)+32)))
	if LC != 0 {
		goto hs
	}
ht:
	LT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	LU = *(*int32)(unsafe.Add(a, uint32(LT)))
	if 0 < LU {
		aj = p
		ak = g
		i = d
		al = c
		am = s
		an = c
		ao = j
		ap = q
		aq = t
		goto i
	}
	LV = *(*int32)(unsafe.Add(a, uint32(d)))
	LW = *(*int32)(unsafe.Add(a, uint32(LV)+112))
	LX = *(*int32)(unsafe.Add(a, uint32(LW)+24))
	bn = LX + 3
	K = Fn25472(m, 28)
	a = m.M
	LY = m.ExcPending
	if LY != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K != 0 {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = 7
	aj = p
	ak = g
	i = d
	al = c
	am = s
	an = c
	ao = j
	ap = q
	aq = t
i:
	sa = Fn25472(m, 20)
	a = m.M
	NN = m.ExcPending
	if NN != 0 {
		goto a
	}
	if sa == 0 {
		goto hv
	}
	NP = *(*int32)(unsafe.Add(a, uint32(i)))
	NQ = *(*int32)(unsafe.Add(a, uint32(NP)+84))
	NR = *(*int32)(unsafe.Add(a, uint32(NQ)+2248))
	NS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	sb = Fn27088(m, sa, NR+1, NS)
	a = m.M
	NT = m.ExcPending
	if NT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = sb
	NU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	NV = *(*int32)(unsafe.Add(a, uint32(NU)))
	if 0 < NV {
		goto al
	}
	NW = *(*int32)(unsafe.Add(a, uint32(i)))
	NX = *(*int32)(unsafe.Add(a, uint32(NW)+84))
	NY = *(*int32)(unsafe.Add(a, uint32(NX)+2248))
	Fn27091(m, sb, NY+1)
	a = m.M
	NZ = m.ExcPending
	if NZ != 0 {
		goto a
	}
	sc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N0 = *(*int32)(unsafe.Add(a, uint32(sc)+4))
	if N0 <= 0 {
		goto al
	}
	ig = sc
	da = 0
hw:
	ih = 0
	if da < ih {
		bZ = ih
		goto bf
	}
	N1 = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	if N1 <= da {
		bZ = ih
		goto bf
	}
	N2 = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	N3 = *(*int32)(unsafe.Add(a, uint32(N2+da<<2)))
	bZ = N3
bf:
	sd = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	N4 = *(*int32)(unsafe.Add(a, uint32(sd)+4))
	if N4 <= 0 {
		goto am
	}
	ii = 0
	bp = ii
	db = ii
	se = ii
	eZ = sd
bg:
	ij = 0
	if bp < ij {
		e0 = ij
		goto bh
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	if N5 <= bp {
		e0 = ij
		goto bh
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	N7 = *(*int32)(unsafe.Add(a, uint32(N6+bp<<2)))
	e0 = N7
bh:
	N8 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if N8 == 4 {
		goto hx
	}
	sk = bp + 1
	io = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	sl = *(*int32)(unsafe.Add(a, uint32(io)+4))
	if sk < sl {
		bp = sk
		eZ = io
		goto bg
	}
	if se&1 == 0 {
		goto am
	}
	sm = sl
	ip = db
	sn = io
hy:
	if ip == 0 {
		goto hz
	}
	sp = ip
hA:
	if sm <= 0 {
		goto am
	}
	dc = 0
	iq = sn
hB:
	ir = 0
	if dc < ir {
		e2 = ir
		goto bi
	}
	Od = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	if Od <= dc {
		e2 = ir
		goto bi
	}
	Oe = *(*int32)(unsafe.Add(a, uint32(iq)+12))
	Of = *(*int32)(unsafe.Add(a, uint32(Oe+dc<<2)))
	e2 = Of
bi:
	Og = *(*int32)(unsafe.Add(a, uint32(e2)))
	if Og == 4 {
		goto hC
	}
hD:
	sr = dc + 1
	ss = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	Oj = *(*int32)(unsafe.Add(a, uint32(ss)+4))
	if sr < Oj {
		dc = sr
		iq = ss
		goto hB
	}
am:
	st = da + 1
	su = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Ok = *(*int32)(unsafe.Add(a, uint32(su)+4))
	if st < Ok {
		ig = su
		da = st
		goto hw
	}
al:
	sv = 0
	Ol = m.G0
	it = Ol - 32
	m.G0 = it
	sw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Om = *(*int32)(unsafe.Add(a, uint32(sw)))
	if Om <= sv {
		goto hE
	}
hF:
	sH = 32
	m.G0 = it + sH
	sI = 0
	OO = m.G0
	iB = OO - sH
	m.G0 = iB
	sJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	OP = *(*int32)(unsafe.Add(a, uint32(sJ)))
	if OP <= sI {
		goto hG
	}
hH:
	sP = 32
	m.G0 = iB + sP
	sQ = 0
	Pf = m.G0
	bq = Pf - sP
	m.G0 = bq
	sR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Pg = *(*int32)(unsafe.Add(a, uint32(sR)))
	if Pg <= sQ {
		goto hI
	}
	tm = aj
	tn = ak
	I = i
	to = bq
	tp = al
	tq = am
	tr = an
	ts = ao
	tt = ap
	tu = aq
hJ:
	m.G0 = to + 32
	tv = 0
	Qc = *(*int32)(unsafe.Add(a, uint32(I)))
	tw = *(*int32)(unsafe.Add(a, uint32(Qc)+124))
	Qd = *(*int32)(unsafe.Add(a, uint32(tw)+4))
	if Qd == tv {
		goto hK
	}
hL:
	tx = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Qk = *(*int32)(unsafe.Add(a, uint32(tx)+4))
	if 0 < Qk {
		goto hM
	}
hN:
	X = tm
	Y = tn
	w = tp
	Z = tq
	aa = tr
	x = ts
	ab = tt
	ac = tu
	goto d
c0:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(rp))) = 7
	goto c2
hn:
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	hX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(uint32(hX) <= 6)&(int32(base.Ui32(int32(113))>>(uint(hX)%32))&1) == 0 {
		goto hO
	}
	bm = int32(base.Ui32(int32(48)) >> (uint(hX) % 32))
j:
	KE = bm & 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+96)) = uint8(KE)
	goto hp
hO:
	Kt = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	Fn25918(m, d, Kt)
	a = m.M
	Ku = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Fn25918(m, d, Ku)
	a = m.M
	rr = 1
	Kv = *(*int32)(unsafe.Add(a, uint32(aA)))
	switch Kv - 8 {
	case 0:
		goto hP
	case 1:
		goto hQ
	case 2, 4:
		bm = rr
		goto j
	default:
	}
	bm = 0
	goto j
hP:
	KA = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(KA)+96)))
	if KB == 0 {
		goto hR
	}
	KC = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(KC)+96)))
	bm = base.B2i32(KD != 0)
	goto j
hQ:
	Kw = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	Kx = int32(*(*uint8)(unsafe.Add(a, uint32(Kw)+96)))
	if Kx != 0 {
		bm = rr
		goto j
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(Ky)+96)))
	bm = base.B2i32(Kz != 0)
	goto j
hR:
	bm = 0
	goto j
hq:
	KQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rt = *(*int32)(unsafe.Add(a, uint32(KQ)))
	KR = m.G0
	cO = KR - 80
	m.G0 = cO
	KS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = Fn27063(m, cO+56, KS)
	a = m.M
	KT = m.ExcPending
	if KT != 0 {
		goto a
	}
	ru = *(*int32)(unsafe.Add(a, uint32(d)+8))
	KU = *(*int32)(unsafe.Add(a, uint32(ru)))
	if 0 < KU {
		goto bj
	}
	Fn25898(m, rt, bT, 3, ru)
	a = m.M
	KV = m.ExcPending
	if KV != 0 {
		goto a
	}
	rv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	KW = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 0 < KW {
		goto bj
	}
	bU = Fn27063(m, cO+32, rv)
	a = m.M
	KX = m.ExcPending
	if KX != 0 {
		goto a
	}
	Fn25923(m, d, bU, rt)
	a = m.M
	KY = m.ExcPending
	if KY != 0 {
		goto a
	}
	KZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bV = Fn27063(m, cO+8, KZ)
	a = m.M
	K0 = m.ExcPending
	if K0 != 0 {
		goto a
	}
	K1 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if 0 < K1 {
		goto hS
	}
hT:
	K9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	if 0 < La {
		goto bk
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if Lb <= 0 {
		goto bk
	}
	cQ = rd
hU:
	hZ = 0
	if cQ < hZ {
		cR = hZ
		goto bl
	}
	Lc = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if Lc <= cQ {
		cR = hZ
		goto bl
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	Le = *(*int32)(unsafe.Add(a, uint32(Ld+cQ<<2)))
	cR = Le
bl:
	Lf = *(*int32)(unsafe.Add(a, uint32(cR)+116))
	Lg = Fn27080(m, Lf, hW)
	a = m.M
	Lh = m.ExcPending
	if Lh != 0 {
		goto a
	}
	if Lg < 0 {
		goto bm
	}
	Li = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if Li <= 0 {
		goto bm
	}
	cS = 0
hV:
	h0 = 0
	if cS < h0 {
		cT = h0
		goto bn
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if Lj <= cS {
		cT = h0
		goto bn
	}
	Lk = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk+cS<<2)))
	cT = Ll
bn:
	Lm = *(*int32)(unsafe.Add(a, uint32(cT)))
	if Lm != 3 {
		goto bo
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(cR)+100))
	Lo = *(*int32)(unsafe.Add(a, uint32(cT)+100))
	if Ln != Lo {
		goto bo
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(cR)+116))
	Lq = *(*int32)(unsafe.Add(a, uint32(cT)+116))
	Fn25922(m, d, Lp, Lq)
	a = m.M
	Lr = m.ExcPending
	if Lr != 0 {
		goto a
	}
bo:
	rx = cS + 1
	Ls = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if rx < Ls {
		cS = rx
		goto hV
	}
bm:
	ry = cQ + 1
	Lt = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if ry < Lt {
		cQ = ry
		goto hU
	}
bk:
	Lu = Fn27067(m, bV)
	a = m.M
	Lv = m.ExcPending
	if Lv != 0 {
		goto a
	}
	Lw = Fn27067(m, bU)
	a = m.M
	Lx = m.ExcPending
	if Lx != 0 {
		goto a
	}
bj:
	Ly = Fn27067(m, bT)
	a = m.M
	Lz = m.ExcPending
	if Lz != 0 {
		goto a
	}
	m.G0 = cO + 80
	LA = *(*int32)(unsafe.Add(a, uint32(d)))
	rz = LA
	goto hr
hS:
	cP = 0
hW:
	hY = 0
	if cP < hY {
		eV = hY
		goto bp
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if K2 <= cP {
		eV = hY
		goto bp
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	K4 = *(*int32)(unsafe.Add(a, uint32(K3+cP<<2)))
	eV = K4
bp:
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+106)))
	if K5 != 0 {
		goto hX
	}
hY:
	rw = cP + 1
	K8 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if rw < K8 {
		cP = rw
		goto hW
	}
	goto hT
hX:
	K6 = *(*int32)(unsafe.Add(a, uint32(eV)+108))
	Fn25922(m, d, bV, K6)
	a = m.M
	K7 = m.ExcPending
	if K7 != 0 {
		goto a
	}
	goto hY
hs:
	LD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	LE = *(*int32)(unsafe.Add(a, uint32(LD)))
	if 0 < LE {
		goto bq
	}
	LF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	rA = *(*int32)(unsafe.Add(a, uint32(LG)+8))
	LH = *(*int32)(unsafe.Add(a, uint32(rA)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(LH)+108))
	LI = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if LI <= 0 {
		goto bq
	}
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+8))
	cU = 0
hZ:
	h1 = 0
	if cU < h1 {
		cV = h1
		goto br
	}
	LJ = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if LJ <= cU {
		cV = h1
		goto br
	}
	LK = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	LL = *(*int32)(unsafe.Add(a, uint32(LK+cU<<2)))
	cV = LL
br:
	LM = *(*int32)(unsafe.Add(a, uint32(cV)))
	if LM != 3 {
		goto bs
	}
	LN = *(*int32)(unsafe.Add(a, uint32(cV)+100))
	LO = *(*int32)(unsafe.Add(a, uint32(rB)+100))
	if LN != LO {
		goto bs
	}
	LP = *(*int32)(unsafe.Add(a, uint32(rB)+116))
	LQ = *(*int32)(unsafe.Add(a, uint32(cV)+116))
	Fn25922(m, d, LP, LQ)
	a = m.M
	LR = m.ExcPending
	if LR != 0 {
		goto a
	}
bs:
	rC = cU + 1
	LS = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if rC < LS {
		cU = rC
		goto hZ
	}
bq:
	goto ht
v:
	ic = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ic != 0 {
		goto h0
	}
h1:
	id = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if id != 0 {
		goto h2
	}
h3:
	ie = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ie != 0 {
		goto h4
	}
h5:
	Fn24939(m, K)
	a = m.M
	NM = m.ExcPending
	if NM != 0 {
		goto a
	}
	aj = c1
	ak = c2
	i = c3
	al = c4
	am = c5
	an = c6
	ao = c7
	ap = c8
	aq = c9
	goto i
k:
	h9 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if h9 != 0 {
		goto h6
	}
h7:
	ia = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if ia != 0 {
		goto h8
	}
h9:
	ib = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if ib != 0 {
		goto ia
	}
ib:
	Fn24939(m, L)
	a = m.M
	NC = m.ExcPending
	if NC != 0 {
		goto a
	}
	c1 = p
	c2 = g
	c3 = d
	c4 = c
	c5 = s
	c6 = c
	c7 = j
	c8 = q
	c9 = t
	goto v
hu:
	lJ = 0
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = lJ
	LZ = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(LZ)
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = lJ
	*(*int64)(unsafe.Add(a, uint32(K)+20)) = lJ
	rD = Fn25472(m, 20)
	a = m.M
	L0 = m.ExcPending
	if L0 != 0 {
		goto a
	}
	if rD != 0 {
		goto ic
	}
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = rF
	Mb = *(*int32)(unsafe.Add(a, uint32(cW)))
	if rF < Mb {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = 7
an:
	rG = Fn25472(m, 24)
	a = m.M
	Mc = m.ExcPending
	if Mc != 0 {
		goto a
	}
	if rG == 0 {
		goto id
	}
	Me = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Mf = Fn27063(m, rG, Me)
	a = m.M
	Mg = m.ExcPending
	if Mg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = Mf
	rH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Mh = *(*int32)(unsafe.Add(a, uint32(rH)))
	if 0 < Mh {
		c1 = p
		c2 = g
		c3 = d
		c4 = c
		c5 = s
		c6 = c
		c7 = j
		c8 = q
		c9 = t
		goto v
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27071(m, Mi, K, rH)
	a = m.M
	Mj = m.ExcPending
	if Mj != 0 {
		goto a
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)))
	if 0 < Ml {
		c1 = p
		c2 = g
		c3 = d
		c4 = c
		c5 = s
		c6 = c
		c7 = j
		c8 = q
		c9 = t
		goto v
	}
	L = Fn25472(m, 28)
	a = m.M
	Mm = m.ExcPending
	if Mm != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == 0 {
		goto ie
	}
	lK = 0
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = lK
	Mn = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(Mn)
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = lK
	*(*int64)(unsafe.Add(a, uint32(L)+20)) = lK
	rI = Fn25472(m, 20)
	a = m.M
	Mo = m.ExcPending
	if Mo != 0 {
		goto a
	}
	if rI != 0 {
		goto ig
	}
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = rL
	Ms = *(*int32)(unsafe.Add(a, uint32(cX)))
	if rL < Ms {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = 7
ao:
	Mt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	if 0 < Mu {
		goto k
	}
	rM = Fn25472(m, 24)
	a = m.M
	Mv = m.ExcPending
	if Mv != 0 {
		goto a
	}
	rN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if rM == 0 {
		goto ih
	}
	rO = Fn27063(m, rM, rN)
	a = m.M
	Mw = m.ExcPending
	if Mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = rO
	Mx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	My = *(*int32)(unsafe.Add(a, uint32(Mx)))
	if 0 < My {
		goto k
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	MA = *(*int32)(unsafe.Add(a, uint32(Mz)))
	MB = *(*int32)(unsafe.Add(a, uint32(MA)+108))
	Fn25922(m, d, rO, MB)
	a = m.M
	MC = m.ExcPending
	if MC != 0 {
		goto a
	}
	MD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ME = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn27071(m, MD, L, ME)
	a = m.M
	MF = m.ExcPending
	if MF != 0 {
		goto a
	}
	MG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	MH = *(*int32)(unsafe.Add(a, uint32(MG)))
	if 0 < MH {
		goto k
	}
	rP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	MI = *(*int32)(unsafe.Add(a, uint32(rP)+4))
	if MI < 2 {
		aj = p
		ak = g
		i = d
		al = c
		am = s
		an = c
		ao = j
		ap = q
		aq = t
		goto i
	}
	eX = rP
	bW = 1
bt:
	h2 = 0
	if bW < h2 {
		bo = h2
		goto bu
	}
	MJ = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	if MJ <= bW {
		bo = h2
		goto bu
	}
	MK = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	ML = *(*int32)(unsafe.Add(a, uint32(MK+bW<<2)))
	bo = ML
bu:
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if MM != 0 {
		goto ii
	}
	MO = 1
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(MO)
	if base.B2i32(bn < 2) == 0 {
		goto ij
	}
ik:
	r8 = 1
	r9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Ns = *(*int32)(unsafe.Add(a, uint32(r9)+4))
	if r8 < Ns {
		eX = r9
		bW = r8
		goto bt
	}
	aj = p
	ak = g
	i = d
	al = c
	am = s
	an = c
	ao = j
	ap = q
	aq = t
	goto i
ic:
	rE = Fn27088(m, rD, bn, cW)
	a = m.M
	L2 = m.ExcPending
	if L2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = rE
	L9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 0 < L9 {
		goto an
	}
	Fn27091(m, rE, bn)
	a = m.M
	Ma = m.ExcPending
	if Ma != 0 {
		goto a
	}
	goto an
id:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 0
	Md = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Md))) = 7
	c1 = p
	c2 = g
	c3 = d
	c4 = c
	c5 = s
	c6 = c
	c7 = j
	c8 = q
	c9 = t
	goto v
ie:
	*(*int32)(unsafe.Add(a, uint32(cX))) = 7
	c1 = p
	c2 = g
	c3 = d
	c4 = c
	c5 = s
	c6 = c
	c7 = j
	c8 = q
	c9 = t
	goto v
ig:
	rJ = bn - 1 + 1
	rK = Fn27088(m, rI, rJ, cX)
	a = m.M
	Mp = m.ExcPending
	if Mp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = rK
	Mq = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 0 < Mq {
		goto ao
	}
	Fn27091(m, rK, rJ)
	a = m.M
	Mr = m.ExcPending
	if Mr != 0 {
		goto a
	}
	goto ao
ih:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(rN))) = 7
	goto k
ii:
	rQ = bW + 1
	rR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	MN = *(*int32)(unsafe.Add(a, uint32(rR)+4))
	if MN <= rQ {
		aj = p
		ak = g
		i = d
		al = c
		am = s
		an = c
		ao = j
		ap = q
		aq = t
		goto i
	}
	eX = rR
	bW = rQ
	goto bt
ij:
	bX = 1
il:
	rS = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	MP = *(*int32)(unsafe.Add(a, uint32(rS)+4))
	if MP <= 0 {
		goto J
	}
	rT = 0
	h3 = rS
	cY = rT
	cZ = rT
im:
	h4 = 0
	if cZ < h4 {
		c0 = h4
		goto bv
	}
	MQ = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	if MQ <= cZ {
		c0 = h4
		goto bv
	}
	MR = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	MS = *(*int32)(unsafe.Add(a, uint32(MR+cZ<<2)))
	c0 = MS
bv:
	MT = *(*int32)(unsafe.Add(a, uint32(c0)))
	if MT != 3 {
		aV = cY
		goto bw
	}
	MU = *(*int32)(unsafe.Add(a, uint32(c0)+100))
	if MU != bX {
		aV = cY
		goto bw
	}
	if cY == 0 {
		goto in
	}
	h5 = cY
io:
	MY = *(*int32)(unsafe.Add(a, uint32(c0)+116))
	Fn25922(m, d, h5, MY)
	a = m.M
	MZ = m.ExcPending
	if MZ != 0 {
		goto a
	}
	aV = h5
bw:
	rW = cZ + 1
	rX = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	M0 = *(*int32)(unsafe.Add(a, uint32(rX)+4))
	if rW < M0 {
		h3 = rX
		cY = aV
		cZ = rW
		goto im
	}
	if aV == 0 {
		goto J
	}
	rY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	M1 = *(*int32)(unsafe.Add(a, uint32(rY)+4))
	if 0 < M1 {
		goto ip
	}
iq:
	aO = Fn25472(m, 28)
	a = m.M
	M9 = m.ExcPending
	if M9 != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aO != 0 {
		goto ir
	}
is:
	*(*int32)(unsafe.Add(a, uint32(eY))) = 7
ap:
	r4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Ng = *(*int32)(unsafe.Add(a, uint32(r4)))
	if 0 < Ng {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = aV
	Nh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27071(m, Nh, aO, r4)
	a = m.M
	Ni = m.ExcPending
	if Ni != 0 {
		goto a
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Nk = *(*int32)(unsafe.Add(a, uint32(Nj)))
	if 0 < Nk {
		aj = p
		ak = g
		i = d
		al = c
		am = s
		an = c
		ao = j
		ap = q
		aq = t
		goto i
	}
	Nl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+4))
	r5 = Nm - 1
it:
	r6 = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	if bX < 0 {
		goto J
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(r6)+4))
	if Nq <= bX {
		goto J
	}
	Nr = *(*int32)(unsafe.Add(a, uint32(r6)+16))
	*(*int32)(unsafe.Add(a, uint32(Nr+bX<<2))) = r5
J:
	r7 = bX + 1
	if r7 != bn {
		bX = r7
		goto il
	}
	goto ik
iu:
	Nn = *(*int32)(unsafe.Add(a, uint32(aV)))
	No = *(*int32)(unsafe.Add(a, uint32(Nn)+4))
	m.T0[No].(func(*base.Module, int32))(m, aV)
	a = m.M
	Np = m.ExcPending
	if Np != 0 {
		goto a
	}
	r5 = bY
	goto it
iv:
	*(*int32)(unsafe.Add(a, uint32(rV))) = 7
	goto k
in:
	rU = Fn25472(m, 24)
	a = m.M
	MV = m.ExcPending
	if MV != 0 {
		goto a
	}
	rV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if rU == 0 {
		goto iv
	}
	MW = Fn27063(m, rU, rV)
	a = m.M
	MX = m.ExcPending
	if MX != 0 {
		goto a
	}
	h5 = MW
	goto io
ip:
	h6 = rY
	bY = 0
iw:
	h7 = 0
	if bY < h7 {
		h8 = h7
		goto bx
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	if M2 <= bY {
		h8 = h7
		goto bx
	}
	M3 = *(*int32)(unsafe.Add(a, uint32(h6)+12))
	M4 = *(*int32)(unsafe.Add(a, uint32(M3+bY<<2)))
	h8 = M4
bx:
	M5 = *(*int32)(unsafe.Add(a, uint32(h8)+20))
	M6 = Fn27081(m, aV, M5)
	a = m.M
	M7 = m.ExcPending
	if M7 != 0 {
		goto a
	}
	if M6 != 0 {
		goto iu
	}
	rZ = bY + 1
	r0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	M8 = *(*int32)(unsafe.Add(a, uint32(r0)+4))
	if rZ < M8 {
		h6 = r0
		bY = rZ
		goto iw
	}
	goto iq
ir:
	lL = 0
	*(*int64)(unsafe.Add(a, uint32(aO)+4)) = lL
	Na = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(Na)
	*(*int64)(unsafe.Add(a, uint32(aO)+12)) = lL
	*(*int64)(unsafe.Add(a, uint32(aO)+20)) = lL
	r1 = Fn25472(m, 20)
	a = m.M
	Nb = m.ExcPending
	if Nb != 0 {
		goto a
	}
	if r1 != 0 {
		goto ix
	}
	r3 = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = r3
	Nf = *(*int32)(unsafe.Add(a, uint32(eY)))
	if r3 < Nf {
		goto ap
	}
	goto is
ix:
	r2 = Fn27088(m, r1, bn, eY)
	a = m.M
	Nc = m.ExcPending
	if Nc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = r2
	Nd = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 0 < Nd {
		goto ap
	}
	Fn27091(m, r2, bn)
	a = m.M
	Ne = m.ExcPending
	if Ne != 0 {
		goto a
	}
	goto ap
h6:
	Nt = *(*int32)(unsafe.Add(a, uint32(h9)))
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+4))
	m.T0[Nu].(func(*base.Module, int32))(m, h9)
	a = m.M
	Nv = m.ExcPending
	if Nv != 0 {
		goto a
	}
	goto h7
h8:
	Nw = *(*int32)(unsafe.Add(a, uint32(ia)))
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)+4))
	m.T0[Nx].(func(*base.Module, int32))(m, ia)
	a = m.M
	Ny = m.ExcPending
	if Ny != 0 {
		goto a
	}
	goto h9
ia:
	Nz = *(*int32)(unsafe.Add(a, uint32(ib)))
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)+4))
	m.T0[NA].(func(*base.Module, int32))(m, ib)
	a = m.M
	NB = m.ExcPending
	if NB != 0 {
		goto a
	}
	goto ib
h0:
	ND = *(*int32)(unsafe.Add(a, uint32(ic)))
	NE = *(*int32)(unsafe.Add(a, uint32(ND)+4))
	m.T0[NE].(func(*base.Module, int32))(m, ic)
	a = m.M
	NF = m.ExcPending
	if NF != 0 {
		goto a
	}
	goto h1
h2:
	NG = *(*int32)(unsafe.Add(a, uint32(id)))
	NH = *(*int32)(unsafe.Add(a, uint32(NG)+4))
	m.T0[NH].(func(*base.Module, int32))(m, id)
	a = m.M
	NI = m.ExcPending
	if NI != 0 {
		goto a
	}
	goto h3
h4:
	NJ = *(*int32)(unsafe.Add(a, uint32(ie)))
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)+4))
	m.T0[NK].(func(*base.Module, int32))(m, ie)
	a = m.M
	NL = m.ExcPending
	if NL != 0 {
		goto a
	}
	goto h5
hv:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	NO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(NO))) = 7
	goto al
hx:
	ik = 0
	il = *(*int32)(unsafe.Add(a, uint32(e0)+100))
	if il < ik {
		e1 = ik
		goto by
	}
	sf = *(*int32)(unsafe.Add(a, uint32(i)+20))
	N9 = *(*int32)(unsafe.Add(a, uint32(sf)+4))
	if N9 <= il {
		e1 = ik
		goto by
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(sf)+16))
	Ob = *(*int32)(unsafe.Add(a, uint32(Oa+il<<2)))
	e1 = Ob
by:
	if db != 0 {
		goto iy
	}
	sg = e1
iz:
	if e1 != 0 {
		goto iA
	}
	im = db
iB:
	sh = 1
	si = bp + sh
	in = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	sj = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if si < sj {
		bp = si
		db = im
		se = sh
		eZ = in
		goto bg
	}
	sm = sj
	ip = im
	sn = in
	goto hy
iy:
	sg = db
	goto iz
iA:
	im = sg
	goto iB
hz:
	Oc = *(*int32)(unsafe.Add(a, uint32(i)+24))
	so = Oc + 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = so
	sp = so
	goto hA
hC:
	sq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	is = *(*int32)(unsafe.Add(a, uint32(e2)+100))
	if is < 0 {
		goto bz
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(sq)+4))
	if Oh <= is {
		goto bz
	}
	Oi = *(*int32)(unsafe.Add(a, uint32(sq)+16))
	*(*int32)(unsafe.Add(a, uint32(Oi+is<<2))) = sp
bz:
	goto hD
hE:
	b0 = Fn27063(m, it+8, sw)
	a = m.M
	On = m.ExcPending
	if On != 0 {
		goto a
	}
	sx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Oo = *(*int32)(unsafe.Add(a, uint32(sx)))
	if 0 < Oo {
		goto aq
	}
	Op = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Oq = *(*int32)(unsafe.Add(a, uint32(Op)))
	Fn25898(m, Oq, b0, 6, sx)
	a = m.M
	Or = m.ExcPending
	if Or != 0 {
		goto a
	}
	Os = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ot = *(*int32)(unsafe.Add(a, uint32(Os)))
	if 0 < Ot {
		goto aq
	}
	Ou = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if Ou <= 0 {
		goto aq
	}
	dd = sv
iC:
	iu = 0
	if dd < iu {
		de = iu
		goto bA
	}
	Ov = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if Ov <= dd {
		de = iu
		goto bA
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	Ox = *(*int32)(unsafe.Add(a, uint32(Ow+dd<<2)))
	de = Ox
bA:
	sy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Oy = *(*int32)(unsafe.Add(a, uint32(sy)+4))
	if 0 < Oy {
		goto iD
	}
iE:
	sG = dd + 1
	OL = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if sG < OL {
		dd = sG
		goto iC
	}
aq:
	OM = Fn27067(m, b0)
	a = m.M
	ON = m.ExcPending
	if ON != 0 {
		goto a
	}
	goto hF
iD:
	df = 0
	iv = sy
iF:
	iw = 0
	if df < iw {
		b1 = iw
		goto bB
	}
	Oz = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	if Oz <= df {
		b1 = iw
		goto bB
	}
	OA = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	OB = *(*int32)(unsafe.Add(a, uint32(OA+df<<2)))
	b1 = OB
bB:
	OC = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	OD = Fn27080(m, OC, de)
	a = m.M
	OE = m.ExcPending
	if OE != 0 {
		goto a
	}
	if OD < 0 {
		goto ar
	}
	sz = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if sz == 0 {
		goto iG
	}
	sC = sz
iH:
	if sC != 1 {
		goto ar
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(de)+100))
	if e3 == 0 {
		goto ar
	}
	iz = 0
	if e3 < iz {
		iA = iz
		goto bC
	}
	sD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	OH = *(*int32)(unsafe.Add(a, uint32(sD)+4))
	if OH <= e3 {
		iA = iz
		goto bC
	}
	OI = *(*int32)(unsafe.Add(a, uint32(sD)+16))
	OJ = *(*int32)(unsafe.Add(a, uint32(OI+e3<<2)))
	iA = OJ
bC:
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = iA
ar:
	sE = df + 1
	sF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	OK = *(*int32)(unsafe.Add(a, uint32(sF)+4))
	if sE < OK {
		df = sE
		iv = sF
		goto iF
	}
	goto iE
iG:
	ix = *(*int32)(unsafe.Add(a, uint32(de)+100))
	if ix < 0 {
		goto bD
	}
	sA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	OF = *(*int32)(unsafe.Add(a, uint32(sA)+4))
	if OF <= ix {
		goto bD
	}
	OG = *(*int32)(unsafe.Add(a, uint32(sA)+16))
	sB = *(*int32)(unsafe.Add(a, uint32(OG+ix<<2)))
	if sB != 0 {
		iy = sB
		goto iI
	}
bD:
	iy = 1
iI:
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = iy
	sC = iy
	goto iH
hG:
	b2 = Fn27063(m, iB+8, sJ)
	a = m.M
	OQ = m.ExcPending
	if OQ != 0 {
		goto a
	}
	OR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	OS = *(*int32)(unsafe.Add(a, uint32(OR)))
	OT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn25898(m, OS, b2, 4, OT)
	a = m.M
	OU = m.ExcPending
	if OU != 0 {
		goto a
	}
	OV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	OW = *(*int32)(unsafe.Add(a, uint32(OV)))
	if 0 < OW {
		goto bE
	}
	OX = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if OX <= 0 {
		goto bE
	}
	dg = sI
iJ:
	iC = 0
	if dg < iC {
		e4 = iC
		goto bF
	}
	OY = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if OY <= dg {
		e4 = iC
		goto bF
	}
	OZ = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	O0 = *(*int32)(unsafe.Add(a, uint32(OZ+dg<<2)))
	e4 = O0
bF:
	sK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O1 = *(*int32)(unsafe.Add(a, uint32(sK)+4))
	if 0 < O1 {
		goto iK
	}
iL:
	sO = dg + 1
	Pc = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if sO < Pc {
		dg = sO
		goto iJ
	}
bE:
	Pd = Fn27067(m, b2)
	a = m.M
	Pe = m.ExcPending
	if Pe != 0 {
		goto a
	}
	goto hH
iK:
	dh = 0
	iD = sK
iM:
	iE = 0
	if dh < iE {
		e5 = iE
		goto bG
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	if O2 <= dh {
		e5 = iE
		goto bG
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	O4 = *(*int32)(unsafe.Add(a, uint32(O3+dh<<2)))
	e5 = O4
bG:
	O5 = *(*int32)(unsafe.Add(a, uint32(e5)+20))
	O6 = Fn27080(m, O5, e4)
	a = m.M
	O7 = m.ExcPending
	if O7 != 0 {
		goto a
	}
	if 0 <= O6 {
		goto iN
	}
iO:
	sM = dh + 1
	sN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Pb = *(*int32)(unsafe.Add(a, uint32(sN)+4))
	if sM < Pb {
		dh = sM
		iD = sN
		goto iM
	}
	goto iL
iN:
	iF = 0
	iG = *(*int32)(unsafe.Add(a, uint32(e4)+100))
	if iG < iF {
		iH = iF
		goto bH
	}
	sL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	O8 = *(*int32)(unsafe.Add(a, uint32(sL)+4))
	if O8 <= iG {
		iH = iF
		goto bH
	}
	O9 = *(*int32)(unsafe.Add(a, uint32(sL)+16))
	Pa = *(*int32)(unsafe.Add(a, uint32(O9+iG<<2)))
	iH = Pa
bH:
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = iH
	goto iO
hI:
	b3 = Fn27063(m, bq+8, sR)
	a = m.M
	Ph = m.ExcPending
	if Ph != 0 {
		goto a
	}
	sS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Pi = *(*int32)(unsafe.Add(a, uint32(sS)))
	if 0 < Pi {
		fc = aj
		fd = ak
		fe = i
		ff = b3
		fg = bq
		fh = al
		fi = am
		fj = an
		fk = ao
		fl = ap
		fm = aq
		goto as
	}
	Pj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Pk = *(*int32)(unsafe.Add(a, uint32(Pj)))
	Fn25898(m, Pk, b3, 5, sS)
	a = m.M
	Pl = m.ExcPending
	if Pl != 0 {
		goto a
	}
	Pm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)))
	if 0 < Pn {
		fc = aj
		fd = ak
		fe = i
		ff = b3
		fg = bq
		fh = al
		fi = am
		fj = an
		fk = ao
		fl = ap
		fm = aq
		goto as
	}
	Po = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if Po <= 0 {
		fc = aj
		fd = ak
		fe = i
		ff = b3
		fg = bq
		fh = al
		fi = am
		fj = an
		fk = ao
		fl = ap
		fm = aq
		goto as
	}
	iI = aj
	iJ = ak
	b4 = sQ
	e6 = i
	di = b3
	iK = bq
	iL = al
	iM = am
	iN = an
	iO = ao
	iP = ap
	iQ = aq
iP:
	iR = 0
	if b4 < iR {
		iS = iR
		goto bI
	}
	Pp = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if Pp <= b4 {
		iS = iR
		goto bI
	}
	Pq = *(*int32)(unsafe.Add(a, uint32(di)+12))
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq+b4<<2)))
	iS = Pr
bI:
	sT = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	Ps = *(*int32)(unsafe.Add(a, uint32(sT)+4))
	if 0 < Ps {
		goto iQ
	}
	i5 = iI
	i6 = iJ
	tk = b4
	i7 = e6
	fb = di
	i8 = iK
	i9 = iL
	ja = iM
	jb = iN
	jc = iO
	jd = iP
	je = iQ
iR:
	tl = tk + 1
	P9 = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	if tl < P9 {
		iI = i5
		iJ = i6
		b4 = tl
		e6 = i7
		di = fb
		iK = i8
		iL = i9
		iM = ja
		iN = jb
		iO = jc
		iP = jd
		iQ = je
		goto iP
	}
	fc = i5
	fd = i6
	fe = i7
	ff = fb
	fg = i8
	fh = i9
	fi = ja
	fj = jb
	fk = jc
	fl = jd
	fm = je
as:
	Qa = Fn27067(m, ff)
	a = m.M
	Qb = m.ExcPending
	if Qb != 0 {
		goto a
	}
	tm = fc
	tn = fd
	I = fe
	to = fg
	tp = fh
	tq = fi
	tr = fj
	ts = fk
	tt = fl
	tu = fm
	goto hJ
iQ:
	Pt = iI
	Pu = iJ
	Pv = b4
	dj = e6
	dk = 0
	iT = sT
	sU = iS
	Pw = di
	Px = iK
	Py = iL
	Pz = iM
	PA = iN
	PB = iO
	PC = iP
	PD = iQ
iS:
	iU = 0
	if dk < iU {
		e7 = iU
		goto bJ
	}
	PE = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	if PE <= dk {
		e7 = iU
		goto bJ
	}
	PF = *(*int32)(unsafe.Add(a, uint32(iT)+12))
	PG = *(*int32)(unsafe.Add(a, uint32(PF+dk<<2)))
	e7 = PG
bJ:
	PH = *(*int32)(unsafe.Add(a, uint32(e7)+20))
	PI = Fn27080(m, PH, sU)
	a = m.M
	PJ = m.ExcPending
	if PJ != 0 {
		goto a
	}
	if 0 <= PI {
		goto iT
	}
iU:
	ti = dk + 1
	tj = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	P8 = *(*int32)(unsafe.Add(a, uint32(tj)+4))
	if ti < P8 {
		dk = ti
		iT = tj
		goto iS
	}
	i5 = Pt
	i6 = Pu
	tk = Pv
	i7 = dj
	fb = Pw
	i8 = Px
	i9 = Py
	ja = Pz
	jb = PA
	jc = PB
	jd = PC
	je = PD
	goto iR
iT:
	iV = *(*int32)(unsafe.Add(a, uint32(sU)+100))
	iW = e7 + 12
	sV = *(*int32)(unsafe.Add(a, uint32(iW)))
	if sV == 0 {
		goto iV
	}
	y = sV
iW:
	iX = 0
	sY = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	PN = *(*int32)(unsafe.Add(a, uint32(sY)))
	if iX < PN {
		goto K
	}
	iY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 0 < iY {
		goto iX
	}
	br = sY
	aW = iX
iY:
	PS = *(*int32)(unsafe.Add(a, uint32(br)))
	if PS <= 0 {
		goto iZ
	}
K:
	goto iU
iV:
	sW = Fn25472(m, 24)
	a = m.M
	PK = m.ExcPending
	if PK != 0 {
		goto a
	}
	if sW == 0 {
		goto i0
	}
	PL = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	sX = Fn27063(m, sW, PL)
	a = m.M
	PM = m.ExcPending
	if PM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = sX
	y = sX
	goto iW
i0:
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	goto K
iX:
	b5 = iX
i1:
	e8 = 0
	if b5 < e8 {
		e9 = e8
		goto bK
	}
	PO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if PO <= b5 {
		e9 = e8
		goto bK
	}
	PP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	PQ = *(*int32)(unsafe.Add(a, uint32(PP+b5<<2)))
	e9 = PQ
bK:
	if iV < e9 {
		goto i2
	}
	sZ = e8
i3:
	if e9 == iV {
		goto i4
	}
	iZ = sZ
i5:
	if iZ != 0 {
		goto i6
	}
	s0 = b5 + 1
	if iY != s0 {
		b5 = s0
		goto i1
	}
	s1 = iY
i7:
	PR = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	br = PR
	aW = s1
	goto iY
i2:
	sZ = 2
	goto i3
i4:
	iZ = 1
	goto i5
i6:
	if iZ == 2 {
		s1 = b5
		goto i7
	}
	goto K
iZ:
	i0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if i0 <= -2 {
		goto i8
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if i1 <= i0 {
		goto i9
	}
ja:
	if aW < 0 {
		goto bL
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bs < aW {
		goto bL
	}
	if uint32(bs) <= uint32(aW) {
		goto bM
	}
	i2 = (bs - aW) & 3
	if i2 != 0 {
		goto jb
	}
	i4 = bs
jc:
	if 4294967292 < uint32(aW-bs) {
		goto bM
	}
	b6 = i4<<2 - 8
	ta = i4
jd:
	PX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	tb = PX + b6
	tc = 8
	dl = 4
	PY = *(*int32)(unsafe.Add(a, uint32(tb+dl)))
	*(*int32)(unsafe.Add(a, uint32(tb+tc))) = PY
	PZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	td = PZ + b6
	P0 = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(td+dl))) = P0
	P1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	te = P1 + b6
	P2 = *(*int32)(unsafe.Add(a, uint32(te-dl)))
	*(*int32)(unsafe.Add(a, uint32(te))) = P2
	P3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	tf = P3 + b6
	P4 = *(*int32)(unsafe.Add(a, uint32(tf-tc)))
	*(*int32)(unsafe.Add(a, uint32(tf-dl))) = P4
	tg = ta - dl
	if uint32(aW) < uint32(tg) {
		b6 = b6 - 16
		ta = tg
		goto jd
	}
bM:
	th = aW << 2
	P5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(th+P5))) = 0
	P6 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(P6+th))) = iV
	P7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P7 + 1
w:
	goto K
i8:
	*(*int32)(unsafe.Add(a, uint32(br))) = 1
	goto w
i9:
	if 1073741824 <= i1 {
		goto je
	}
	s2 = 1
	s3 = i1 << (uint(s2) % 32)
	s4 = i0 + s2
	if s4 < s3 {
		goto jf
	}
	fa = s4
jg:
	if 536870912 <= uint32(fa) {
		goto jh
	}
	PT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	s5 = Fn25473(m, PT, fa<<2)
	a = m.M
	PU = m.ExcPending
	if PU != 0 {
		goto a
	}
	if s5 == 0 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = s5
	goto ja
je:
	*(*int32)(unsafe.Add(a, uint32(br))) = 1
	goto w
jf:
	fa = s3
	goto jg
jh:
	*(*int32)(unsafe.Add(a, uint32(br))) = 1
	goto w
ji:
	*(*int32)(unsafe.Add(a, uint32(br))) = 7
	goto w
bL:
	*(*int32)(unsafe.Add(a, uint32(br))) = 1
	goto w
jb:
	s6 = i2
	i3 = bs << 2
jj:
	PV = *(*int32)(unsafe.Add(a, uint32(y)+12))
	s7 = PV + i3
	s8 = 4
	PW = *(*int32)(unsafe.Add(a, uint32(s7-s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = PW
	s9 = s6 - 1
	if s9 != 0 {
		s6 = s9
		i3 = i3 - s8
		goto jj
	}
	i4 = bs - i2
	goto jc
hK:
	Qe = *(*int32)(unsafe.Add(a, uint32(I)+8))
	Fn27073(m, tw, 1, Qe)
	a = m.M
	Qf = m.ExcPending
	if Qf != 0 {
		goto a
	}
	Qg = *(*int32)(unsafe.Add(a, uint32(I)))
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg)+124))
	Qi = *(*int32)(unsafe.Add(a, uint32(I)+8))
	Fn27073(m, Qh, 0, Qi)
	a = m.M
	Qj = m.ExcPending
	if Qj != 0 {
		goto a
	}
	goto hL
hM:
	jf = tx
	dm = tv
jk:
	jg = 0
	if dm < jg {
		aX = jg
		goto bN
	}
	Ql = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	if Ql <= dm {
		aX = jg
		goto bN
	}
	Qm = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	Qn = *(*int32)(unsafe.Add(a, uint32(Qm+dm<<2)))
	aX = Qn
bN:
	ar = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if ar == 0 {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = -1
	Qo = *(*int32)(unsafe.Add(a, uint32(I)))
	ty = *(*int32)(unsafe.Add(a, uint32(Qo)+124))
	Qp = *(*int32)(unsafe.Add(a, uint32(ty)+4))
	if 0 < Qp {
		goto jm
	}
jn:
	QI = *(*int32)(unsafe.Add(a, uint32(I)))
	tG = *(*int32)(unsafe.Add(a, uint32(QI)+124))
	QJ = *(*int32)(unsafe.Add(a, uint32(tG)+4))
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = QJ
	QK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	QL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	Fn27073(m, tG, QK, QL)
	a = m.M
	QM = m.ExcPending
	if QM != 0 {
		goto a
	}
	QN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if QN <= 0 {
		goto at
	}
	dn = 0
jo:
	QO = *(*int32)(unsafe.Add(a, uint32(I)))
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+124))
	jw = 0
	if dn < jw {
		jx = jw
		goto bO
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if QQ <= dn {
		jx = jw
		goto bO
	}
	QR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	QS = *(*int32)(unsafe.Add(a, uint32(QR+dn<<2)))
	jx = QS
bO:
	QT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	Fn27073(m, QP, jx, QT)
	a = m.M
	QU = m.ExcPending
	if QU != 0 {
		goto a
	}
	tH = dn + 1
	QV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if tH < QV {
		dn = tH
		goto jo
	}
at:
	tI = dm + 1
	tJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	QW = *(*int32)(unsafe.Add(a, uint32(tJ)+4))
	if tI < QW {
		jf = tJ
		dm = tI
		goto jk
	}
	goto hN
jl:
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = 0
	goto at
jm:
	jh = ty
	aB = 0
jp:
	tz = aB + 1
	ji = 0
	if aB < ji {
		jj = ji
		goto bP
	}
	Qq = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	if Qq <= aB {
		jj = ji
		goto bP
	}
	Qr = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr+aB<<2)))
	jj = Qs
bP:
	Qt = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	Qu = *(*int32)(unsafe.Add(a, uint32(I)))
	tA = *(*int32)(unsafe.Add(a, uint32(Qu)+124))
	jk = 0
	if aB < jk {
		jl = jk
		goto bQ
	}
	Qv = *(*int32)(unsafe.Add(a, uint32(tA)+4))
	if Qv <= aB {
		jl = jk
		goto bQ
	}
	Qw = *(*int32)(unsafe.Add(a, uint32(tA)+12))
	Qx = *(*int32)(unsafe.Add(a, uint32(Qw+aB<<2)))
	jl = Qx
bQ:
	if Qt != jl {
		goto bR
	}
	jm = 0
	tB = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if tB <= jm {
		ju = jm
		jv = tB
		goto bS
	}
	bt = jm
jq:
	jn = 0
	if bt < jn {
		jo = jn
		goto bT
	}
	Qy = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if Qy <= bt {
		jo = jn
		goto bT
	}
	Qz = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	QA = *(*int32)(unsafe.Add(a, uint32(Qz+bt<<2)))
	jo = QA
bT:
	QB = *(*int32)(unsafe.Add(a, uint32(I)))
	tC = *(*int32)(unsafe.Add(a, uint32(QB)+124))
	jp = bt + tz
	jq = 0
	if jp < jq {
		jr = jq
		goto bU
	}
	QC = *(*int32)(unsafe.Add(a, uint32(tC)+4))
	if QC <= jp {
		jr = jq
		goto bU
	}
	QD = *(*int32)(unsafe.Add(a, uint32(tC)+12))
	QE = *(*int32)(unsafe.Add(a, uint32(QD+jp<<2)))
	jr = QE
bU:
	js = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if jr != jo {
		ju = bt
		jv = js
		goto bS
	}
	jt = bt + 1
	if jt < js {
		bt = jt
		goto jq
	}
	ju = jt
	jv = js
bS:
	if ju != jv {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = aB
	tF = aB
jr:
	if tF != -1 {
		goto at
	}
	goto jn
js:
	QH = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	tF = QH
	goto jr
bR:
	tD = tz + jj
	QF = *(*int32)(unsafe.Add(a, uint32(I)))
	tE = *(*int32)(unsafe.Add(a, uint32(QF)+124))
	QG = *(*int32)(unsafe.Add(a, uint32(tE)+4))
	if tD < QG {
		jh = tE
		aB = tD
		goto jp
	}
	goto js
c3:
	tO = tM
jt:
	Q1 = *(*int32)(unsafe.Add(a, uint32(do)))
	Q2 = *(*int32)(unsafe.Add(a, uint32(Q1)+112))
	Q3 = *(*int32)(unsafe.Add(a, uint32(Q2)+28))
	if tO < Q3 {
		goto ju
	}
	jy = tL
jv:
	tP = *(*int32)(unsafe.Add(a, uint32(bu)))
	tQ = tP
	tR = tP
jw:
	jz = tR + 1
	if jy <= jz {
		tU = jz
		goto bV
	}
	jA = jz
jx:
	if tK <= 0 {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = jA
	fn = 1
jz:
	jC = 0
	Q7 = *(*int32)(unsafe.Add(a, uint32(do)+12))
	Q8 = Fn27076(m, Q7, fn-1)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(Q8)+24))
	tS = *(*int32)(unsafe.Add(a, uint32(jD)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(bu)))
	if fo < jC {
		dp = jC
		goto bW
	}
	if tS <= fo {
		dp = jC
		goto bW
	}
	Q9 = *(*int32)(unsafe.Add(a, uint32(jD)+16))
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9+fo<<2)))
	dp = Ra
bW:
	fp = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if fp < 0 {
		jE = dp
		goto bX
	}
	if tS <= fp {
		jE = dp
		goto bX
	}
	Rb = *(*int32)(unsafe.Add(a, uint32(jD)+16))
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb+fp<<2)))
	jE = Rc ^ dp
bX:
	tT = jE & 65535
	if tT == 0 {
		goto jA
	}
jB:
	if tT != 0 {
		tQ = fo
		tR = fp
		goto jw
	}
	jG = 1
	goto c5
ju:
	Q4 = *(*int32)(unsafe.Add(a, uint32(do)))
	Q5 = *(*int32)(unsafe.Add(a, uint32(Q4)+112))
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)+28))
	jy = Q6
	goto jv
bV:
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = tU
	jF = tQ + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jF
	if jF < tN {
		tO = jF
		goto jt
	}
	goto c4
jy:
	jB = jA + 1
	if jB < jy {
		jA = jB
		goto jx
	}
	tU = jB
	goto bV
jA:
	if fn < tK {
		fn = fn + 1
		goto jz
	}
	goto jB
aH:
	x4 = *(*int64)(unsafe.Add(a, uint32(aC)+24))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = x4
	dq = *(*int32)(unsafe.Add(a, uint32(w)+112))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = x4
	tV = aC + 8
	jH = *(*int32)(unsafe.Add(a, uint32(tV)+4))
	tW = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	if tW != 0 {
		goto jC
	}
jD:
	Re = *(*int32)(unsafe.Add(a, uint32(dq)+24))
	*(*int32)(unsafe.Add(a, uint32(dq)+24)) = Re - 1
	tZ = *(*int32)(unsafe.Add(a, uint32(dq)+28))
	if jH <= tZ {
		goto jE
	}
jF:
	fr = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	t0 = 0
	t1 = *(*int32)(unsafe.Add(a, uint32(w)+120))
	Rf = *(*int32)(unsafe.Add(a, uint32(t1)+12))
	t2 = *(*int32)(unsafe.Add(a, uint32(Rf)+4))
	if t0 < t2 {
		goto jG
	}
jH:
	ds = *(*int32)(unsafe.Add(a, uint32(w)+120))
	bv = aC + 24
	Rn = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	uc = *(*int32)(unsafe.Add(a, uint32(Rn)+4))
	Ro = *(*int32)(unsafe.Add(a, uint32(ds)))
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+112))
	ud = Fn25910(m, Rp)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(bv)))
	uf = ud - 1
	if ue < uf {
		goto jI
	}
jJ:
	un = 0
jK:
	if un != 0 {
		goto aH
	}
	goto c6
jC:
	Rd = *(*int32)(unsafe.Add(a, uint32(tV)))
	fq = tW
jL:
	jI = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	if jH != jI {
		goto jM
	}
	tX = Rd
jN:
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = tX
jO:
	tY = *(*int32)(unsafe.Add(a, uint32(fq)+20))
	if tY != 0 {
		fq = tY
		goto jL
	}
	goto jD
jM:
	if jI <= jH {
		goto jO
	}
	tX = jI - 1
	goto jN
jE:
	*(*int32)(unsafe.Add(a, uint32(dq)+28)) = tZ - 1
	goto jF
jG:
	dr = t0
jP:
	t3 = *(*int32)(unsafe.Add(a, uint32(t1)+12))
	jJ = 0
	if dr < jJ {
		jK = jJ
		goto bY
	}
	Rg = *(*int32)(unsafe.Add(a, uint32(t3)+4))
	if Rg <= dr {
		jK = jJ
		goto bY
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(t3)+12))
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh+dr<<2)))
	jK = Ri
bY:
	fs = *(*int32)(unsafe.Add(a, uint32(jK)+24))
	if 0 <= fr {
		goto jQ
	}
jR:
	ub = dr + 1
	if t2 != ub {
		dr = ub
		goto jP
	}
	goto jH
jQ:
	Rj = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	t4 = Rj - 1
	if fr < t4 {
		goto jS
	}
	ua = t4
jT:
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = ua
	goto jR
jS:
	Rk = *(*int32)(unsafe.Add(a, uint32(fs)+16))
	t5 = fr
	jL = Rk + fr<<2
jU:
	t6 = jL + 4
	Rl = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = Rl
	t7 = 1
	t8 = t5 + t7
	Rm = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	t9 = Rm - t7
	if t8 < t9 {
		t5 = t8
		jL = t6
		goto jU
	}
	ua = t9
	goto jT
jI:
	ug = ue
jV:
	Rq = *(*int32)(unsafe.Add(a, uint32(ds)))
	Rr = *(*int32)(unsafe.Add(a, uint32(Rq)+112))
	Rs = *(*int32)(unsafe.Add(a, uint32(Rr)+28))
	if ug < Rs {
		goto jW
	}
	jM = ud
jX:
	uh = *(*int32)(unsafe.Add(a, uint32(bv)))
	ui = uh
	uj = uh
jY:
	jN = uj + 1
	if jM <= jN {
		um = jN
		goto bZ
	}
	jO = jN
jZ:
	if uc <= 0 {
		goto j0
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = jO
	ft = 1
j1:
	jQ = 0
	Rw = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	Rx = Fn27076(m, Rw, ft-1)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(Rx)+24))
	uk = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fu < jQ {
		dt = jQ
		goto b0
	}
	if uk <= fu {
		dt = jQ
		goto b0
	}
	Ry = *(*int32)(unsafe.Add(a, uint32(jR)+16))
	Rz = *(*int32)(unsafe.Add(a, uint32(Ry+fu<<2)))
	dt = Rz
b0:
	fv = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if fv < 0 {
		jS = dt
		goto b1
	}
	if uk <= fv {
		jS = dt
		goto b1
	}
	RA = *(*int32)(unsafe.Add(a, uint32(jR)+16))
	RB = *(*int32)(unsafe.Add(a, uint32(RA+fv<<2)))
	jS = RB ^ dt
b1:
	ul = jS & 65535
	if ul == 0 {
		goto j2
	}
j3:
	if ul != 0 {
		ui = fu
		uj = fv
		goto jY
	}
	un = 1
	goto jK
jW:
	Rt = *(*int32)(unsafe.Add(a, uint32(ds)))
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)+112))
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)+28))
	jM = Rv
	goto jX
bZ:
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = um
	jT = ui + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jT
	if jT < uf {
		ug = jT
		goto jV
	}
	goto jJ
j0:
	jP = jO + 1
	if jP < jM {
		jO = jP
		goto jZ
	}
	um = jP
	goto bZ
j2:
	if ft < uc {
		ft = ft + 1
		goto j1
	}
	goto j3
aI:
	RF = *(*int32)(unsafe.Add(a, uint32(w)+120))
	RG = Fn25927(m, RF)
	a = m.M
	RH = m.ExcPending
	if RH != 0 {
		goto a
	}
	if 0 < RG {
		goto aI
	}
	goto aG
c7:
	RM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	uo = *(*int32)(unsafe.Add(a, uint32(RM)+4))
	du = 0
j4:
	dv = 0
j5:
	if uo < 2 {
		goto b2
	}
	dw = -1
	fw = 2
j6:
	dx = 0
	up = *(*int32)(unsafe.Add(a, uint32(z)+12))
	jV = fw - 1
	if jV < dx {
		jW = dx
		goto b3
	}
	RN = *(*int32)(unsafe.Add(a, uint32(up)+4))
	if RN <= jV {
		jW = dx
		goto b3
	}
	RO = *(*int32)(unsafe.Add(a, uint32(up)+12))
	RP = *(*int32)(unsafe.Add(a, uint32(RO+jV<<2)))
	jW = RP
b3:
	uq = *(*int32)(unsafe.Add(a, uint32(jW)+24))
	RQ = *(*int32)(unsafe.Add(a, uint32(uq)+4))
	if du < RQ {
		goto j7
	}
	fx = dx
j8:
	ur = *(*int32)(unsafe.Add(a, uint32(z)+12))
	jX = 0
	if fx < jX {
		jY = jX
		goto b4
	}
	RT = *(*int32)(unsafe.Add(a, uint32(ur)+4))
	if RT <= fx {
		jY = jX
		goto b4
	}
	RU = *(*int32)(unsafe.Add(a, uint32(ur)+12))
	RV = *(*int32)(unsafe.Add(a, uint32(RU+fx<<2)))
	jY = RV
b4:
	us = *(*int32)(unsafe.Add(a, uint32(jY)+24))
	RW = *(*int32)(unsafe.Add(a, uint32(us)+4))
	if dv < RW {
		goto j9
	}
	fy = dx
ka:
	RZ = base.B2i32(dw < 0)
	if dw < 0 {
		goto kb
	}
	jZ = dw
kc:
	if base.B2i32(dw == fy)|RZ == 1 {
		goto kd
	}
ke:
	if jZ != fy {
		goto b2
	}
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(du)
	R0 = Fn26695(m, u+32, u+24, 0, 1)
	a = m.M
	R1 = m.ExcPending
	if R1 != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(dv)
	R2 = Fn26695(m, u+32, u+24, 0, 1)
	a = m.M
	R3 = m.ExcPending
	if R3 != 0 {
		goto a
	}
b2:
	ut = dv + 1
	if ut != bw {
		dv = ut
		goto j5
	}
	uu = du + 1
	if uu != bw {
		du = uu
		goto j4
	}
	goto c8
j7:
	RR = *(*int32)(unsafe.Add(a, uint32(uq)+16))
	RS = *(*int32)(unsafe.Add(a, uint32(RR+du<<2)))
	fx = RS
	goto j8
j9:
	RX = *(*int32)(unsafe.Add(a, uint32(us)+16))
	RY = *(*int32)(unsafe.Add(a, uint32(RX+dv<<2)))
	fy = RY
	goto ka
kb:
	jZ = fy
	goto kc
kd:
	if fw < uo {
		dw = jZ
		fw = fw + 1
		goto j6
	}
	goto ke
c9:
	R5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 < R5 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 7
	goto p
da:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j0
	if -1 <= bw {
		goto kf
	}
kg:
	Se = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 < Se {
		goto p
	}
	uA = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Sf = *(*int32)(unsafe.Add(a, uint32(uA)+4))
	if Sf <= 1 {
		j2 = 0
		goto kh
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(uA)+12))
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg+4)))
	j2 = Sh
kh:
	if 0 < bw {
		goto ki
	}
kj:
	So = *(*int32)(unsafe.Add(a, uint32(u)+40))
	j5 = int32(*(*int16)(unsafe.Add(a, uint32(u)+36)))
	if j5 < 0 {
		goto kk
	}
	j6 = j5 >> 5
kl:
	if 0 < j6 {
		goto km
	}
kn:
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 1
	aY = u + 24
	uM = *(*int32)(unsafe.Add(a, uint32(aY)))
	Sx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(Sx)+4))
	uN = kd - 1
	if uN <= uM {
		fG = 0
		goto au
	}
	uO = uM
ko:
	Sy = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fB = Fn27076(m, Sy, uO)
	a = m.M
	Sz = *(*int32)(unsafe.Add(a, uint32(aY)))
	fC = Sz + 1
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = fC
	if kd <= fC {
		fF = fC
		goto kp
	}
	uP = fC
kq:
	SA = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fD = Fn27076(m, SA, uP)
	a = m.M
	SB = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	ke = int32(*(*int16)(unsafe.Add(a, uint32(fB)+4)))
	if ke < 0 {
		goto kr
	}
	kf = ke >> 5
ks:
	if kf <= 0 {
		fG = 1
		goto au
	}
	uQ = 0
	SC = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	uR = int32(*(*uint16)(unsafe.Add(a, uint32(fD)+4)))
	uS = base.I32_extend16_s(uR)
	if uS < uQ {
		goto kt
	}
	uT = uS >> 5
ku:
	SD = *(*int32)(unsafe.Add(a, uint32(fB)+16))
	if ke&2 != 0 {
		goto kv
	}
	uU = SD
kw:
	fE = uQ
	kg = 0
kx:
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(fE+uU))))
	if uint32(kg) < uint32(uT) {
		goto ky
	}
	uW = 65535
kz:
	ki = uW & 65535
	if kh == ki {
		goto av
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if kh != kj {
		goto kA
	}
kB:
	if ki == kj {
		goto av
	}
	uY = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if uY == ki {
		goto av
	}
	uZ = uY
kC:
	kk = uZ + 1
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = kk
	if kk < kd {
		uP = kk
		goto kq
	}
	fF = kj + 1
kp:
	*(*int32)(unsafe.Add(a, uint32(aY))) = fF
	if fF < uN {
		uO = fF
		goto ko
	}
	fG = 0
au:
	if fG == 0 {
		goto p
	}
kD:
	x5 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = x5
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = x5
	u2 = u + 8
	SG = *(*int32)(unsafe.Add(a, uint32(u2)))
	SH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	kl = *(*int32)(unsafe.Add(a, uint32(u2)+4))
	Fn27077(m, SH, kl)
	a = m.M
	SI = m.ExcPending
	if SI != 0 {
		goto a
	}
	SJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	u3 = *(*int32)(unsafe.Add(a, uint32(SJ)+4))
	if 0 < u3 {
		goto kE
	}
kF:
	aZ = u + 24
	vc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	SS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(SS)+4))
	vd = kq - 1
	if vd <= vc {
		fO = 0
		goto aw
	}
	ve = vc
kG:
	ST = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fJ = Fn27076(m, ST, ve)
	a = m.M
	SU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fK = SU + 1
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = fK
	if kq <= fK {
		fN = fK
		goto kH
	}
	vf = fK
kI:
	SV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fL = Fn27076(m, SV, vf)
	a = m.M
	SW = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	kr = int32(*(*int16)(unsafe.Add(a, uint32(fJ)+4)))
	if kr < 0 {
		goto kJ
	}
	ks = kr >> 5
kK:
	if ks <= 0 {
		fO = 1
		goto aw
	}
	vg = 0
	SX = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(fL)+4)))
	vi = base.I32_extend16_s(vh)
	if vi < vg {
		goto kL
	}
	vj = vi >> 5
kM:
	SY = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	if kr&2 != 0 {
		goto kN
	}
	vk = SY
kO:
	fM = vg
	kt = 0
kP:
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(fM+vk))))
	if uint32(kt) < uint32(vj) {
		goto kQ
	}
	vm = 65535
kR:
	kv = vm & 65535
	if ku == kv {
		goto ax
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ku != kw {
		goto kS
	}
kT:
	if kv == kw {
		goto ax
	}
	vo = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if vo == kv {
		goto ax
	}
	vp = vo
kU:
	kx = vp + 1
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = kx
	if kx < kq {
		vf = kx
		goto kI
	}
	fN = kw + 1
kH:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fN
	if fN < vd {
		ve = fN
		goto kG
	}
	fO = 0
aw:
	if fO != 0 {
		goto kD
	}
	goto p
kf:
	uw = 1
	if dy <= uw {
		goto kV
	}
	ux = dy
kW:
	uy = ux
kX:
	j1 = Fn25472(m, 64)
	a = m.M
	R8 = m.ExcPending
	if R8 != 0 {
		goto a
	}
	if j1 != 0 {
		goto kY
	}
	Sb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 < Sb {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 7
b5:
	Sc = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Fn27072(m, Sc, j1, x)
	a = m.M
	Sd = m.ExcPending
	if Sd != 0 {
		goto a
	}
	uz = uy - 1
	if uz != 0 {
		uy = uz
		goto kX
	}
	goto kg
kV:
	ux = uw
	goto kW
kY:
	R9 = Fn26698(m, j1, bw, jU+7)
	a = m.M
	Sa = m.ExcPending
	if Sa != 0 {
		goto a
	}
	goto b5
ki:
	fz = 0
kZ:
	Fn26749(m, j2, fz, (fz+2)&65535)
	a = m.M
	Si = m.ExcPending
	if Si != 0 {
		goto a
	}
	uB = fz + 1
	if bw != uB {
		fz = uB
		goto kZ
	}
	uC = 3
	if dy <= uC {
		goto k0
	}
	uD = dy
k1:
	dz = 2
k2:
	uE = *(*int32)(unsafe.Add(a, uint32(z)+16))
	j3 = 0
	if dz < j3 {
		j4 = j3
		goto b6
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(uE)+4))
	if Sj <= dz {
		j4 = j3
		goto b6
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(uE)+12))
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk+dz<<2)))
	j4 = Sl
b6:
	Sm = Fn26720(m, j4, j2)
	a = m.M
	Sn = m.ExcPending
	if Sn != 0 {
		goto a
	}
	uF = dz + 1
	if uD != uF {
		dz = uF
		goto k2
	}
	goto kj
k0:
	uD = uC
	goto k1
kk:
	j6 = So
	goto kl
km:
	uG = j5
	j7 = 0
	uH = j6
	j8 = 2
k3:
	Sp = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if uG&2 != 0 {
		goto k4
	}
	uI = Sp
k5:
	uJ = uI + j8
	Sq = int32(*(*uint16)(unsafe.Add(a, uint32(uJ-2))))
	uK = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if uint32(j7+1) < uint32(uH) {
		goto k6
	}
	fA = 65537
k7:
	j9 = 0
	if fA < j9 {
		ka = j9
		goto b7
	}
	Ss = *(*int32)(unsafe.Add(a, uint32(uK)+4))
	if Ss <= fA {
		ka = j9
		goto b7
	}
	St = *(*int32)(unsafe.Add(a, uint32(uK)+12))
	Su = *(*int32)(unsafe.Add(a, uint32(St+fA<<2)))
	ka = Su
b7:
	Fn26749(m, ka, Sq, 0)
	a = m.M
	Sv = m.ExcPending
	if Sv != 0 {
		goto a
	}
	uL = j7 + 2
	Sw = *(*int32)(unsafe.Add(a, uint32(u)+40))
	kb = int32(*(*int16)(unsafe.Add(a, uint32(u)+36)))
	if kb < 0 {
		goto k8
	}
	kc = kb >> 5
k9:
	if uL < kc {
		uG = kb
		j7 = uL
		uH = kc
		j8 = j8 + 4
		goto k3
	}
	goto kn
k4:
	uI = u + 38
	goto k5
k6:
	Sr = int32(*(*uint16)(unsafe.Add(a, uint32(uJ))))
	fA = Sr + 2
	goto k7
k8:
	kc = Sw
	goto k9
la:
	fG = u0
	goto au
kr:
	kf = SB
	goto ks
kt:
	uT = SC
	goto ku
kv:
	uU = fB + 6
	goto kw
av:
	u0 = 1
	u1 = kg + u0
	if kf != u1 {
		fE = fE + 2
		kg = u1
		goto kx
	}
	goto la
ky:
	SE = *(*int32)(unsafe.Add(a, uint32(fD)+16))
	if uR&2 != 0 {
		goto lb
	}
	uV = SE
lc:
	SF = int32(*(*uint16)(unsafe.Add(a, uint32(uV+fE))))
	uW = SF
	goto kz
lb:
	uV = fD + 6
	goto lc
kA:
	uX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if kh != uX {
		uZ = uX
		goto kC
	}
	goto kB
kE:
	dA = 0
ld:
	u4 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	km = 0
	if dA < km {
		aP = km
		goto b8
	}
	SK = *(*int32)(unsafe.Add(a, uint32(u4)+4))
	if SK <= dA {
		aP = km
		goto b8
	}
	SL = *(*int32)(unsafe.Add(a, uint32(u4)+12))
	SM = *(*int32)(unsafe.Add(a, uint32(SL+dA<<2)))
	aP = SM
b8:
	SN = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	u5 = int32(*(*int16)(unsafe.Add(a, uint32(aP)+4)))
	if u5 < 0 {
		goto le
	}
	kn = u5 >> 5
lf:
	if 0 < kn {
		goto lg
	}
lh:
	vb = dA + 1
	if vb != u3 {
		dA = vb
		goto ld
	}
	goto kF
le:
	kn = SN
	goto lf
lg:
	u6 = 0
	fH = u6
	ko = u6
li:
	SO = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	kp = int32(*(*int16)(unsafe.Add(a, uint32(aP)+4)))
	if kp < 0 {
		goto lj
	}
	u7 = kp >> 5
lk:
	if uint32(fH) < uint32(u7) {
		goto ll
	}
	fI = 65535
lm:
	if fI == kl {
		goto ln
	}
	u9 = fI - base.B2i32(kl < fI)
lo:
	Fn26749(m, aP, fH, u9&65535)
	a = m.M
	SR = m.ExcPending
	if SR != 0 {
		goto a
	}
	va = fH + 1
	if kn != va {
		fH = va
		ko = ko + 2
		goto li
	}
	goto lh
lj:
	u7 = SO
	goto lk
ll:
	SP = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if kp&2 != 0 {
		goto lp
	}
	u8 = SP
lq:
	SQ = int32(*(*uint16)(unsafe.Add(a, uint32(u8+ko))))
	fI = SQ
	goto lm
lp:
	u8 = aP + 6
	goto lq
ln:
	u9 = SG
	goto lo
lr:
	fO = vq
	goto aw
kJ:
	ks = SW
	goto kK
kL:
	vj = SX
	goto kM
kN:
	vk = fJ + 6
	goto kO
ax:
	vq = 1
	vr = kt + vq
	if ks != vr {
		fM = fM + 2
		kt = vr
		goto kP
	}
	goto lr
kQ:
	SZ = *(*int32)(unsafe.Add(a, uint32(fL)+16))
	if vh&2 != 0 {
		goto ls
	}
	vl = SZ
lt:
	S0 = int32(*(*uint16)(unsafe.Add(a, uint32(vl+fM))))
	vm = S0
	goto kR
ls:
	vl = fL + 6
	goto lt
kS:
	vn = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if ku != vn {
		vp = vn
		goto kU
	}
	goto kT
dc:
	Tb = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 0 < Tb {
		goto x
	}
	ky = 1
	if dD < bx {
		fU = ky
		goto L
	}
	if 1114111 < uint32(bx) {
		fU = ky
		goto L
	}
	if 1114111 < uint32(dD) {
		fU = ky
		goto L
	}
	vt = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if vt <= dD {
		goto lu
	}
lv:
	fQ = dD + 1
	dE = bx & 15
	if dE != 0 {
		goto lw
	}
	dF = bx
lx:
	vM = fQ & 15
	vN = fQ & 4194288
	if uint32(dF) < uint32(vN) {
		goto ly
	}
	vQ = dF
lz:
	if vM == 0 {
		goto x
	}
	vR = Fn26549(m, B, int32(uint32(vQ)>>4))
	a = m.M
	Tp = m.ExcPending
	if Tp != 0 {
		goto a
	}
	if vR < 0 {
		goto ay
	}
	Tq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	vS = 2
	vT = Tq + vR<<(uint(vS)%32)
	kH = vT
lA:
	*(*int32)(unsafe.Add(a, uint32(kH))) = r
	vU = kH + 4
	if uint32(vU) < uint32(vT+vM<<(uint(vS)%32)) {
		kH = vU
		goto lA
	}
x:
	goto dd
L:
	*(*int32)(unsafe.Add(a, uint32(fP))) = fU
	goto x
ay:
	fU = 7
	goto L
lu:
	vu = 4
	kz = vt >> (uint(vu) % 32)
	vv = (dD + 512) & 4193792
	vw = int32(uint32(vv) >> (uint(vu) % 32))
	Tc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if Tc < vw {
		goto lB
	}
lC:
	kB = kz
	kC = kz << 2
lD:
	Tf = 0
	*(*uint8)(unsafe.Add(a, uint32(kB+B+52))) = uint8(Tf)
	Tg = *(*int32)(unsafe.Add(a, uint32(B)))
	Th = *(*int32)(unsafe.Add(a, uint32(B)+32))
	*(*int32)(unsafe.Add(a, uint32(Tg+kC))) = Th
	vz = kB + 1
	if vz < vw {
		kB = vz
		kC = kC + 4
		goto lD
	}
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = vv
	goto lv
lB:
	kA = Fn25472(m, 278528)
	a = m.M
	Td = m.ExcPending
	if Td != 0 {
		goto a
	}
	if kA == 0 {
		goto ay
	}
	vx = *(*int32)(unsafe.Add(a, uint32(B)))
	vy = kz << 2
	if vy != 0 {
		goto lE
	}
lF:
	Fn25474(m, vx)
	a = m.M
	Te = m.ExcPending
	if Te != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 69632
	*(*int32)(unsafe.Add(a, uint32(B))) = kA
	goto lC
lE:
	base.MemoryCopy(m, kA, vx, vy)
	goto lF
lw:
	vA = Fn26549(m, B, int32(uint32(bx)>>4))
	a = m.M
	Ti = m.ExcPending
	if Ti != 0 {
		goto a
	}
	if vA < 0 {
		goto ay
	}
	Tj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fR = Tj + vA<<2
	vB = (bx + 15) & 4194288
	if uint32(vB) <= uint32(fQ) {
		goto lG
	}
	vJ = fQ & 15
	if uint32(vJ) <= uint32(dE) {
		goto x
	}
	vK = 2
	kE = fR + dE<<(uint(vK)%32)
lH:
	*(*int32)(unsafe.Add(a, uint32(kE))) = r
	vL = kE + 4
	if uint32(vL) < uint32(fR+vJ<<(uint(vK)%32)) {
		kE = vL
		goto lH
	}
	goto x
b9:
	dF = vB
	goto lx
lG:
	vC = dE << 2
	vD = (0 - bx) & 7
	if vD != 0 {
		goto lI
	}
	vH = vC
lJ:
	if uint32(dE^15) < 7 {
		goto b9
	}
	fS = vH
lK:
	a0 = fS + fR
	*(*int32)(unsafe.Add(a, uint32(a0))) = r
	*(*int32)(unsafe.Add(a, uint32(a0+28))) = r
	*(*int32)(unsafe.Add(a, uint32(a0+24))) = r
	*(*int32)(unsafe.Add(a, uint32(a0+20))) = r
	*(*int32)(unsafe.Add(a, uint32(a0+16))) = r
	*(*int32)(unsafe.Add(a, uint32(a0+12))) = r
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = r
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = r
	vI = 32
	if uint32(fS) < uint32(vI) {
		fS = fS + vI
		goto lK
	}
	goto b9
lI:
	vE = vD
	kD = vC
lL:
	*(*int32)(unsafe.Add(a, uint32(kD+fR))) = r
	vF = kD + 4
	vG = vE - 1
	if vG != 0 {
		vE = vG
		kD = vF
		goto lL
	}
	vH = vF
	goto lJ
ly:
	vO = int32(uint32(dF) >> 4)
	vP = dF
	fT = vO << 2
	kF = vO + B + 52
lM:
	Tk = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	if Tk == 0 {
		goto lN
	}
	Tm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Tn = *(*int32)(unsafe.Add(a, uint32(B)))
	To = *(*int32)(unsafe.Add(a, uint32(Tn+fT)))
	E = Tm + To<<2
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(E))) = r
lO:
	kG = vP + 16
	if kG < vN {
		vP = kG
		fT = fT + 4
		kF = kF + 1
		goto lM
	}
	vQ = kG
	goto lz
lN:
	Tl = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(Tl+fT))) = r
	goto lO
de:
	Tu = 2
	*(*uint16)(unsafe.Add(a, uint32(ad)+4)) = uint16(Tu)
	*(*int32)(unsafe.Add(a, uint32(ad))) = 24309316
	aQ = o + 20
	Tv = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	vW = int32(*(*int16)(unsafe.Add(a, uint32(aQ)+4)))
	if vW < 0 {
		goto lP
	}
	kO = vW >> 5
lQ:
	if 0 < kO {
		goto lR
	}
lS:
	TG = Fn26722(m, aQ, ad)
	a = m.M
	TH = m.ExcPending
	if TH != 0 {
		goto a
	}
	TI = Fn26714(m, ad)
	a = m.M
	TJ = m.ExcPending
	if TJ != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+120))
	TK = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	TL = *(*int32)(unsafe.Add(a, uint32(TK)))
	if TL != 0 {
		goto lT
	}
	we = 0
lU:
	kT = *(*int32)(unsafe.Add(a, uint32(o)+120))
	wf = *(*int32)(unsafe.Add(a, uint32(kT)+16))
	if wf != 0 {
		goto lV
	}
	wi = 0
lW:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+112))
	wj = 0
	TX = m.G0
	dI = TX - 16
	m.G0 = dI
	wk = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	TY = *(*int32)(unsafe.Add(a, uint32(wk)))
	if wj < TY {
		dL = wj
		goto M
	}
	TZ = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if TZ != 0 {
		goto lX
	}
	T2 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	wl = 0
	T3 = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if T3 < 253 {
		goto lY
	}
	wm = wl
lZ:
	ae = Fn26550(m, T2, wl, wm, wk)
	a = m.M
	T4 = m.ExcPending
	if T4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = ae
	T5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	T6 = *(*int32)(unsafe.Add(a, uint32(T5)))
	*(*int32)(unsafe.Add(a, uint32(dI)+12)) = T6
	kU = 0
	kV = dI + 12
	T7 = *(*int32)(unsafe.Add(a, uint32(kV)))
	if kU < T7 {
		dK = kU
		goto y
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+22)))
	if 1 < uint32(wn) {
		goto ca
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+23)))
	if 2 < uint32(f0) {
		goto ca
	}
	wo = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	wp = 1
	kW = wo << (uint(wp) % 32)
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	switch f0 - wp {
	case 0:
		goto l0
	case 1:
		kX = dJ
		goto cb
	default:
	}
	kX = dJ << 1
cb:
	a3 = kX + (kW + 16)
	if kU < a3 {
		goto l1
	}
	*(*int32)(unsafe.Add(a, 0)) = 1416784179
	*(*uint16)(unsafe.Add(a, 8)) = uint16(dJ)
	*(*uint16)(unsafe.Add(a, 6)) = uint16(wo)
	wq = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*uint16)(unsafe.Add(a, 12)) = uint16(wq)
	T8 = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+30)))
	*(*uint16)(unsafe.Add(a, 10)) = uint16(T8)
	T9 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	Ua = int32(uint32(T9) >> 9)
	*(*uint16)(unsafe.Add(a, 14)) = uint16(Ua)
	Ub = int32(uint32(wq)>>8)&3840 | (int32(uint32(dJ)>>4)&61440 | (f0|wn<<6)&255)
	*(*uint16)(unsafe.Add(a, 4)) = uint16(Ub)
	wr = 16
	if kW != 0 {
		goto l2
	}
l3:
	Ud = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ws = 1
	kY = wr + Ud<<(uint(ws)%32)
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	switch f0 - ws {
	case 0:
		goto l4
	case 1:
		goto l5
	default:
	}
	wt = f1 << 1
	if wt == 0 {
		dK = a3
		goto y
	}
	base.MemoryCopy(m, kY, kZ, wt)
	a4 = a3
N:
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = a4
	k0 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	if k0 == 15 {
		dL = a4
		goto M
	}
	if k0 <= 0 {
		dL = a4
		goto M
	}
	Ue = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	*(*int32)(unsafe.Add(a, uint32(Ue))) = k0
	dL = a4
M:
	m.G0 = dI + 16
	Uf = *(*int32)(unsafe.Add(a, uint32(o)+124))
	Ug = *(*int32)(unsafe.Add(a, uint32(Uf)+4))
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = f2
	k1 = 7
	f3 = -8
	wv = (we + k1) & f3
	ww = (wi + k1) & f3
	wx = (dL + k1) & f3
	wy = (Ug<<2 + 4) & f3
	f4 = int32(*(*int16)(unsafe.Add(a, uint32(o)+24)))
	if f4&17 != 0 {
		k2 = f2
		goto cc
	}
	if f4&2 != 0 {
		k2 = o + 26
		goto cc
	}
	Uh = *(*int32)(unsafe.Add(a, uint32(o)+36))
	k2 = Uh
cc:
	Ui = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if f4 < 0 {
		goto l6
	}
	wz = f4 >> 5
l7:
	Uj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn26979(m, f2, f2, ad, k2, wz, 65533, Uj)
	a = m.M
	Uk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(Uk))) = 0
	wA = wv + 80
	wB = ww + wA
	wC = wx + wB
	wD = wC + wy
	Ul = *(*int32)(unsafe.Add(a, uint32(ad)))
	wE = Ul&-8 + 8
	f5 = wD + wE
	n = Fn25472(m, f5)
	a = m.M
	Um = m.ExcPending
	if Um != 0 {
		goto a
	}
	if n == 0 {
		goto l8
	}
	if f5 != 0 {
		goto l9
	}
ma:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f5
	*(*int64)(unsafe.Add(a, uint32(n))) = 25769849248
	Uo = *(*int32)(unsafe.Add(a, uint32(o)+112))
	Up = *(*int32)(unsafe.Add(a, uint32(Uo)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = wy
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = wC
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = wx
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = wB
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ww
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = wA
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = wv
	wG = 80
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = wG
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Up + 3
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = wD
	lM = 0
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = lM
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = lM
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = lM
	Uq = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = Uq
	U = n + wG
	as = *(*int32)(unsafe.Add(a, uint32(o)+120))
	Ur = *(*int32)(unsafe.Add(a, uint32(as)+8))
	Us = *(*int32)(unsafe.Add(a, uint32(Ur)))
	if 0 < Us {
		goto O
	}
	Ut = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)))
	if Uu == 0 {
		goto O
	}
	Uv = *(*int32)(unsafe.Add(a, uint32(as)))
	Uw = *(*int32)(unsafe.Add(a, uint32(Uv)+112))
	wH = *(*int32)(unsafe.Add(a, uint32(Uw)+24))
	bz = wH + 3
	if bz <= 32767 {
		goto mb
	}
mc:
	Uy = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(Uy))) = 66048
O:
	Vc = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aD = n + Vc
	xd = 0
	bB = *(*int32)(unsafe.Add(a, uint32(o)+120))
	Vd = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	Ve = *(*int32)(unsafe.Add(a, uint32(Vd)))
	if xd < Ve {
		goto P
	}
	Vf = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if Vf == 0 {
		goto P
	}
	Vg = *(*int32)(unsafe.Add(a, uint32(bB)))
	Vh = *(*int32)(unsafe.Add(a, uint32(Vg)+112))
	xe = *(*int32)(unsafe.Add(a, uint32(Vh)+24))
	bC = xe + 3
	if bC <= 32767 {
		goto md
	}
me:
	Vj = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(Vj))) = 66048
P:
	ld = *(*int32)(unsafe.Add(a, uint32(o)+112))
	at = *(*int32)(unsafe.Add(a, uint32(ld)+16))
	Vy = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aF = n + Vy
	le = *(*int32)(unsafe.Add(a, uint32(ld)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	Vz = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 0 < Vz {
		goto z
	}
	if le < 0 {
		goto Q
	}
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(at)+22)))
	if 1 < uint32(xt) {
		goto Q
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(at)+23)))
	if 2 < uint32(gf) {
		goto Q
	}
	if le == 0 {
		goto cd
	}
	if aF == 0 {
		goto Q
	}
	if aF&3 == 0 {
		goto cd
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(lf))) = 1
R:
	xB = *(*int32)(unsafe.Add(a, uint32(o)+124))
	VG = *(*int32)(unsafe.Add(a, uint32(xB)+4))
	if 0 < VG {
		goto mf
	}
mg:
	xE = int32(*(*uint16)(unsafe.Add(a, uint32(o)+24)))
	lo = base.I32_extend16_s(xE)
	VM = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if xE&17 != 0 {
		lp = 0
		goto ce
	}
	if lo&2 != 0 {
		lp = o + 26
		goto ce
	}
	VN = *(*int32)(unsafe.Add(a, uint32(o)+36))
	lp = VN
ce:
	VO = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if lo < 0 {
		goto mh
	}
	xF = lo >> 5
mi:
	VP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn26979(m, n+VM, wE, ad, lp, xF, 65533, VP)
	a = m.M
	gh = 0
	VQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(VQ)))
	VR = base.B2i32(lq <= gh)
	if lq <= gh {
		goto mj
	}
	xG = gh
mk:
	if lq <= gh {
		goto ml
	}
	xH = n
mm:
	xI = xG
	xJ = xH
mn:
	Fn25474(m, xJ)
	a = m.M
	VS = m.ExcPending
	if VS != 0 {
		goto a
	}
	xK = xI
	goto df
lP:
	kO = Tv
	goto lQ
lR:
	a1 = dG
mo:
	Tw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	kP = int32(*(*int16)(unsafe.Add(a, uint32(aQ)+4)))
	if kP < 0 {
		goto mp
	}
	kQ = kP >> 5
mq:
	if uint32(kQ) <= uint32(a1) {
		by = 65535
		goto l
	}
	Tx = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if kP&2 != 0 {
		goto mr
	}
	kR = Tx
ms:
	vX = kR + a1<<1
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(vX))))
	if aR&63488 != 55296 {
		by = aR
		goto l
	}
	if aR&1024 == 0 {
		goto mt
	}
	if a1 <= 0 {
		by = aR
		goto l
	}
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(vX-2))))
	if v0&64512 != 55296 {
		by = aR
		goto l
	}
	by = aR + v0<<10 - 56613888
l:
	kS = by
mu:
	Ty = Fn26776(m, kS, 43)
	a = m.M
	Tz = m.ExcPending
	if Tz != 0 {
		goto a
	}
	if Ty == 0 {
		goto mv
	}
mw:
	TC = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	v1 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+4)))
	v2 = base.I32_extend16_s(v1)
	if v2 < 0 {
		goto mx
	}
	b7 = v2 >> 5
my:
	if a1 < b7 {
		goto mz
	}
	v3 = b7
mA:
	v4 = 0
	if v4 <= a1 {
		goto mB
	}
	v5 = v4
mC:
	TD = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if v1&2 != 0 {
		goto mD
	}
	fW = TD
mE:
	a2 = v5
	v6 = 2
mF:
	if a2 < b7 {
		goto mG
	}
	if 0 <= b7 {
		fY = a2
		goto cf
	}
	v7 = int32(*(*uint16)(unsafe.Add(a, uint32(fW+a2<<1))))
	if v7 == 0 {
		fY = a2
		goto cf
	}
	v8 = v7
mH:
	dH = a2 + 1
	if v8&64512 != 55296 {
		fX = dH
		goto cg
	}
	if dH == b7 {
		fX = dH
		goto cg
	}
	TF = int32(*(*uint16)(unsafe.Add(a, uint32(fW+dH<<1))))
	if TF&64512 == 56320 {
		goto mI
	}
	v9 = dH
mJ:
	fX = v9
cg:
	wa = 1
	wb = v6 - wa
	if wa < wb {
		a2 = fX
		v6 = wb
		goto mF
	}
	fY = fX
cf:
	if fY < kO {
		a1 = fY
		goto mo
	}
	goto lS
mp:
	kQ = Tw
	goto mq
mr:
	kR = o + 26
	goto ms
mt:
	vY = a1 + 1
	if vY == kQ {
		by = aR
		goto l
	}
	vZ = int32(*(*uint16)(unsafe.Add(a, uint32(kR+vY<<1))))
	if vZ&64512 != 56320 {
		by = aR
		goto l
	}
	kS = aR<<10 + vZ - 56613888
	goto mu
mv:
	TA = Fn26725(m, ad, kS)
	a = m.M
	TB = m.ExcPending
	if TB != 0 {
		goto a
	}
	goto mw
mx:
	b7 = TC
	goto my
mz:
	v3 = a1
	goto mA
mB:
	v5 = v3
	goto mC
mD:
	fW = o + 26
	goto mE
mG:
	TE = int32(*(*uint16)(unsafe.Add(a, uint32(fW+a2<<1))))
	v8 = TE
	goto mH
mI:
	v9 = a2 + 2
	goto mJ
lT:
	TM = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+4))
	TO = *(*int32)(unsafe.Add(a, uint32(fZ)))
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+112))
	wc = *(*int32)(unsafe.Add(a, uint32(TP)+24))
	x0 = 6
	TQ = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	TR = *(*int32)(unsafe.Add(a, uint32(TQ)+4))
	if TR < 256 {
		goto mK
	}
	wd = (wc+3)<<1 + x0
mL:
	we = TN*wd + 20
	goto lU
mK:
	wd = wc + x0
	goto mL
lV:
	TS = *(*int32)(unsafe.Add(a, uint32(wf)+4))
	TT = *(*int32)(unsafe.Add(a, uint32(kT)))
	TU = *(*int32)(unsafe.Add(a, uint32(TT)+112))
	wg = *(*int32)(unsafe.Add(a, uint32(TU)+24))
	x1 = 6
	TV = *(*int32)(unsafe.Add(a, uint32(kT)+16))
	TW = *(*int32)(unsafe.Add(a, uint32(TV)+4))
	if TW < 256 {
		goto mM
	}
	wh = (wg+3)<<1 + x1
mN:
	wi = TS*wh + 20
	goto lW
mM:
	wh = wg + x1
	goto mN
lX:
	T1 = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	dL = T1
	goto M
lY:
	wm = 2
	goto lZ
y:
	a4 = dK
	goto N
ca:
	*(*int32)(unsafe.Add(a, uint32(kV))) = 1
	a4 = 0
	goto N
l0:
	kX = dJ << 2
	goto cb
l1:
	*(*int32)(unsafe.Add(a, uint32(kV))) = 15
	a4 = a3
	goto N
l2:
	Uc = *(*int32)(unsafe.Add(a, uint32(ae)))
	base.MemoryCopy(m, wr, Uc, kW)
	goto l3
l5:
	if f1 == 0 {
		dK = a3
		goto y
	}
	base.MemoryCopy(m, kY, kZ, f1)
	dK = a3
	goto y
l4:
	wu = f1 << 2
	if wu == 0 {
		dK = a3
		goto y
	}
	base.MemoryCopy(m, kY, kZ, wu)
	a4 = a3
	goto N
l6:
	wz = Ui
	goto l7
l8:
	Un = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(Un))) = 7
	wF = 0
	xI = wF
	xJ = wF
	goto mn
l9:
	base.MemoryFill(m, n, int32(0), f5)
	goto ma
mO:
	*(*int32)(unsafe.Add(a, uint32(U))) = wI
	Uz = *(*int32)(unsafe.Add(a, uint32(as)))
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)+112))
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+28))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = UB
	wJ = 0
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = wJ
	k3 = 1
	wK = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if wK != k3 {
		goto mP
	}
	wL = wJ
mQ:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = wL
	UC = *(*int32)(unsafe.Add(a, uint32(as)+12))
	UD = *(*int32)(unsafe.Add(a, uint32(UC)+4))
	if UD <= 255 {
		goto mR
	}
	wM = k3
	wN = bz<<1 + 6
mS:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = wN
	wO = *(*int32)(unsafe.Add(a, uint32(as)))
	UE = int32(*(*uint8)(unsafe.Add(a, uint32(wO)+109)))
	if UE != 0 {
		goto mT
	}
mU:
	UF = *(*int32)(unsafe.Add(a, uint32(wO)+112))
	UG = int32(*(*int8)(unsafe.Add(a, uint32(UF)+32)))
	if UG != 0 {
		goto mV
	}
mW:
	UI = *(*int32)(unsafe.Add(a, uint32(U)))
	if UI == 0 {
		goto O
	}
	wP = bz & 2147483646
	wQ = 1
	wR = bz & wQ
	wS = bz - wQ
	bA = dG
	b8 = dG
mX:
	wT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	k4 = 0
	if b8 < k4 {
		V = k4
		goto ch
	}
	UJ = *(*int32)(unsafe.Add(a, uint32(wT)+4))
	if UJ <= b8 {
		V = k4
		goto ch
	}
	UK = *(*int32)(unsafe.Add(a, uint32(wT)+12))
	UL = *(*int32)(unsafe.Add(a, uint32(UK+b8<<2)))
	V = UL
ch:
	UM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	k5 = UM * b8
	a5 = n + 100 + k5
	wU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	UN = *(*int32)(unsafe.Add(a, uint32(as)+12))
	UO = *(*int32)(unsafe.Add(a, uint32(UN)+4))
	if UO <= 255 {
		goto mY
	}
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(wU)
	U0 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*uint16)(unsafe.Add(a, uint32(a5)+2)) = uint16(U0)
	U1 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*uint16)(unsafe.Add(a, uint32(a5)+4)) = uint16(U1)
	if bz <= 0 {
		ca = bA
		goto A
	}
	if wS != 0 {
		goto mZ
	}
	ga = 0
m0:
	xa = *(*int32)(unsafe.Add(a, uint32(V)+24))
	U8 = *(*int32)(unsafe.Add(a, uint32(xa)+4))
	if ga < U8 {
		goto m1
	}
	xb = 0
m2:
	*(*uint16)(unsafe.Add(a, uint32(a5+6+ga<<1))) = uint16(xb)
	ca = bA
A:
	xc = b8 + 1
	Vb = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(xc) < uint32(Vb) {
		bA = ca
		b8 = xc
		goto mX
	}
	goto O
mb:
	Ux = *(*int32)(unsafe.Add(a, uint32(as)+12))
	wI = *(*int32)(unsafe.Add(a, uint32(Ux)+4))
	if wI < 32768 {
		goto mO
	}
	goto mc
mP:
	wL = wK + k3
	goto mQ
mR:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 4
	wM = 5
	wN = wH + 6
	goto mS
mT:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = wM
	goto mU
mV:
	UH = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = UH | 2
	goto mW
mY:
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(wU)
	UP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*uint8)(unsafe.Add(a, uint32(a5)+1)) = uint8(UP)
	UQ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*uint8)(unsafe.Add(a, uint32(a5)+2)) = uint8(UQ)
	if bz <= 0 {
		ca = bA
		goto A
	}
	if wS != 0 {
		goto m3
	}
	w2 = bA
	f7 = 0
m4:
	w3 = *(*int32)(unsafe.Add(a, uint32(V)+24))
	UX = *(*int32)(unsafe.Add(a, uint32(w3)+4))
	if f7 < UX {
		goto m5
	}
	w4 = 0
m6:
	*(*uint8)(unsafe.Add(a, uint32(a5+3+f7))) = uint8(w4)
	ca = w2
	goto A
m3:
	b9 = 0
	wV = bA
	f6 = 4
m7:
	wW = *(*int32)(unsafe.Add(a, uint32(V)+24))
	UR = *(*int32)(unsafe.Add(a, uint32(wW)+4))
	if b9 < UR {
		goto m8
	}
	wX = wV
m9:
	wY = k5 + U + b9
	*(*uint8)(unsafe.Add(a, uint32(wY+23))) = uint8(wX)
	k6 = 0
	wZ = *(*int32)(unsafe.Add(a, uint32(V)+24))
	UU = *(*int32)(unsafe.Add(a, uint32(wZ)+4))
	if b9+1 < UU {
		goto na
	}
	w0 = 0
nb:
	*(*uint8)(unsafe.Add(a, uint32(wY+24))) = uint8(w0)
	w1 = b9 + 2
	if w1 != wP {
		b9 = w1
		wV = k6
		f6 = f6 + 8
		goto m7
	}
	if wR == 0 {
		ca = k6
		goto A
	}
	w2 = k6
	f7 = b9 + 2
	goto m4
m8:
	US = *(*int32)(unsafe.Add(a, uint32(wW)+16))
	UT = *(*int32)(unsafe.Add(a, uint32(US+f6-4)))
	wX = UT
	goto m9
na:
	UV = *(*int32)(unsafe.Add(a, uint32(wZ)+16))
	UW = *(*int32)(unsafe.Add(a, uint32(UV+f6)))
	w0 = UW
	goto nb
m5:
	UY = *(*int32)(unsafe.Add(a, uint32(w3)+16))
	UZ = *(*int32)(unsafe.Add(a, uint32(UY+f7<<2)))
	w4 = UZ
	goto m6
mZ:
	dM = 0
	f8 = 4
	f9 = n + 108 + k5
nc:
	w5 = *(*int32)(unsafe.Add(a, uint32(V)+24))
	U2 = *(*int32)(unsafe.Add(a, uint32(w5)+4))
	if dM < U2 {
		goto nd
	}
	w6 = 0
ne:
	*(*uint16)(unsafe.Add(a, uint32(f9-2))) = uint16(w6)
	w7 = *(*int32)(unsafe.Add(a, uint32(V)+24))
	U5 = *(*int32)(unsafe.Add(a, uint32(w7)+4))
	if dM+1 < U5 {
		goto nf
	}
	w8 = 0
ng:
	*(*uint16)(unsafe.Add(a, uint32(f9))) = uint16(w8)
	w9 = dM + 2
	if w9 != wP {
		dM = w9
		f8 = f8 + 8
		f9 = f9 + 4
		goto nc
	}
	if wR == 0 {
		ca = bA
		goto A
	}
	ga = dM + 2
	goto m0
nd:
	U3 = *(*int32)(unsafe.Add(a, uint32(w5)+16))
	U4 = *(*int32)(unsafe.Add(a, uint32(U3+f8-4)))
	w6 = U4
	goto ne
nf:
	U6 = *(*int32)(unsafe.Add(a, uint32(w7)+16))
	U7 = *(*int32)(unsafe.Add(a, uint32(U6+f8)))
	w8 = U7
	goto ng
m1:
	U9 = *(*int32)(unsafe.Add(a, uint32(xa)+16))
	Va = *(*int32)(unsafe.Add(a, uint32(U9+ga<<2)))
	xb = Va
	goto m2
nh:
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = gb
	if 256 <= gb {
		goto ni
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = xe + 6
	if gb == 0 {
		goto P
	}
nj:
	Vk = base.B2i32(bC <= 0)
	cb = xd
nk:
	xf = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	k7 = 0
	if cb < k7 {
		aE = k7
		goto ci
	}
	Vl = *(*int32)(unsafe.Add(a, uint32(xf)+4))
	if Vl <= cb {
		aE = k7
		goto ci
	}
	Vm = *(*int32)(unsafe.Add(a, uint32(xf)+12))
	Vn = *(*int32)(unsafe.Add(a, uint32(Vm+cb<<2)))
	aE = Vn
ci:
	Vo = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	k8 = Vo * cb
	gc = aD + 20 + k8
	Vp = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	Vq = *(*int32)(unsafe.Add(a, uint32(Vp)+4))
	if Vq <= 255 {
		goto nl
	}
	xm = 0
	*(*uint16)(unsafe.Add(a, uint32(gc)+4)) = uint16(xm)
	*(*int32)(unsafe.Add(a, uint32(gc))) = xm
	if bC <= 0 {
		goto az
	}
	xn = 0
	ge = xn
	lb = xn
nm:
	Vu = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	lc = int32(*(*int16)(unsafe.Add(a, uint32(aE)+4)))
	if lc < 0 {
		goto nn
	}
	xo = lc >> 5
no:
	if uint32(lb) < uint32(xo) {
		goto np
	}
	xq = 65535
nq:
	*(*uint16)(unsafe.Add(a, uint32(aD+26+k8+ge))) = uint16(xq)
	xr = lb + 1
	if bC != xr {
		ge = ge + 2
		lb = xr
		goto nm
	}
az:
	xs = cb + 1
	Vx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(xs) < uint32(Vx) {
		cb = xs
		goto nk
	}
	goto P
md:
	Vi = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(Vi)+4))
	if gb < 32768 {
		goto nh
	}
	goto me
ni:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bC<<1 + 6
	goto nj
nl:
	xg = 0
	*(*uint8)(unsafe.Add(a, uint32(gc)+2)) = uint8(xg)
	*(*uint16)(unsafe.Add(a, uint32(gc))) = uint16(xg)
	if bC <= 0 {
		goto az
	}
	xh = 0
	gd = xh
	k9 = xh
nr:
	Vr = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	la = int32(*(*int16)(unsafe.Add(a, uint32(aE)+4)))
	if la < 0 {
		goto ns
	}
	xi = la >> 5
nt:
	if uint32(gd) < uint32(xi) {
		goto nu
	}
	xk = 255
nv:
	*(*uint8)(unsafe.Add(a, uint32(aD+23+k8+gd))) = uint8(xk)
	xl = gd + 1
	if bC != xl {
		gd = xl
		k9 = k9 + 2
		goto nr
	}
	goto az
ns:
	xi = Vr
	goto nt
nu:
	Vs = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if la&2 != 0 {
		goto nw
	}
	xj = Vs
nx:
	Vt = int32(*(*uint8)(unsafe.Add(a, uint32(xj+k9))))
	xk = Vt
	goto nv
nw:
	xj = aE + 6
	goto nx
nn:
	xo = Vu
	goto no
np:
	Vv = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if lc&2 != 0 {
		goto ny
	}
	xp = Vv
nz:
	Vw = int32(*(*uint16)(unsafe.Add(a, uint32(xp+ge))))
	xq = Vw
	goto nq
ny:
	xp = aE + 6
	goto nz
z:
	goto R
cd:
	xu = *(*int32)(unsafe.Add(a, uint32(at)+8))
	xv = 1
	lg = xu << (uint(xv) % 32)
	dN = *(*int32)(unsafe.Add(a, uint32(at)+12))
	switch gf - xv {
	case 0:
		goto nA
	case 1:
		lh = dN
		goto cj
	default:
	}
	lh = dN << 1
cj:
	if le < lh+(lg+16) {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 1416784179
	*(*uint16)(unsafe.Add(a, uint32(aF)+8)) = uint16(dN)
	*(*uint16)(unsafe.Add(a, uint32(aF)+6)) = uint16(xu)
	xw = *(*int32)(unsafe.Add(a, uint32(at)+32))
	*(*uint16)(unsafe.Add(a, uint32(aF)+12)) = uint16(xw)
	VA = int32(*(*uint16)(unsafe.Add(a, uint32(at)+30)))
	*(*uint16)(unsafe.Add(a, uint32(aF)+10)) = uint16(VA)
	VB = *(*int32)(unsafe.Add(a, uint32(at)+16))
	VC = int32(uint32(VB) >> 9)
	*(*uint16)(unsafe.Add(a, uint32(aF)+14)) = uint16(VC)
	VD = int32(uint32(xw)>>8)&3840 | (int32(uint32(dN)>>4)&61440 | (gf|xt<<6)&255)
	*(*uint16)(unsafe.Add(a, uint32(aF)+4)) = uint16(VD)
	xx = aF + 16
	if lg != 0 {
		goto nC
	}
nD:
	VF = *(*int32)(unsafe.Add(a, uint32(at)+8))
	xy = 1
	li = xx + VF<<(uint(xy)%32)
	gg = *(*int32)(unsafe.Add(a, uint32(at)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	switch gf - xy {
	case 0:
		goto nE
	case 1:
		goto nF
	default:
	}
	xz = gg << 1
	if xz == 0 {
		goto z
	}
	base.MemoryCopy(m, li, lj, xz)
	goto R
nA:
	lh = dN << 2
	goto cj
nB:
	*(*int32)(unsafe.Add(a, uint32(lf))) = 15
	goto R
nC:
	VE = *(*int32)(unsafe.Add(a, uint32(at)))
	base.MemoryCopy(m, xx, VE, lg)
	goto nD
nF:
	if gg == 0 {
		goto z
	}
	base.MemoryCopy(m, li, lj, gg)
	goto z
nE:
	xA = gg << 2
	if xA == 0 {
		goto z
	}
	base.MemoryCopy(m, li, lj, xA)
	goto R
mf:
	VH = *(*int32)(unsafe.Add(a, uint32(n)+48))
	lk = n + VH
	dO = 0
	ll = xB
nG:
	lm = 0
	if dO < lm {
		ln = lm
		goto ck
	}
	VI = *(*int32)(unsafe.Add(a, uint32(ll)+4))
	if VI <= dO {
		ln = lm
		goto ck
	}
	VJ = *(*int32)(unsafe.Add(a, uint32(ll)+12))
	VK = *(*int32)(unsafe.Add(a, uint32(VJ+dO<<2)))
	ln = VK
ck:
	*(*int32)(unsafe.Add(a, uint32(lk))) = ln
	xC = dO + 1
	xD = *(*int32)(unsafe.Add(a, uint32(o)+124))
	VL = *(*int32)(unsafe.Add(a, uint32(xD)+4))
	if xC < VL {
		lk = lk + 4
		dO = xC
		ll = xD
		goto nG
	}
	goto mg
mh:
	xF = VO
	goto mi
mj:
	xG = n
	goto mk
ml:
	xH = 0
	goto mm
dg:
	xM = xK
	goto dh
nH:
	V7 = *(*int32)(unsafe.Add(a, uint32(cc)))
	V8 = *(*int32)(unsafe.Add(a, uint32(V7)+4))
	m.T0[V8].(func(*base.Module, int32))(m, cc)
	a = m.M
	V9 = m.ExcPending
	if V9 != 0 {
		goto a
	}
	bE = a6
	bF = a7
	cd = a8
	bc = bD
	ce = a9
	cf = C
	bG = ba
	cg = bb
	goto f
cS:
	cc = Fn25849(m, xN, C)
	a = m.M
	VW = m.ExcPending
	if VW != 0 {
		goto a
	}
	af = Fn25472(m, 104)
	a = m.M
	VX = m.ExcPending
	if VX != 0 {
		goto a
	}
	if af != 0 {
		goto nI
	}
	xR = 0
	*(*int32)(unsafe.Add(a, uint32(cc)+224)) = xR
	V4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if xR < V4 {
		goto S
	}
nJ:
	*(*int32)(unsafe.Add(a, uint32(C))) = 7
S:
	V5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < V5 {
		goto nH
	}
	bE = a6
	bF = a7
	cd = a8
	bc = cc
	ce = a9
	cf = C
	bG = ba
	cg = bb
	goto f
nI:
	VY = 2
	*(*uint16)(unsafe.Add(a, uint32(af)+40)) = uint16(VY)
	xO = 0
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = xO
	lN = 0
	*(*int64)(unsafe.Add(a, uint32(af))) = lN
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = lN
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = xO
	VZ = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+100)) = uint8(VZ)
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = lN
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = 24309316
	Fn25890(m, af, gi, C)
	a = m.M
	V0 = m.ExcPending
	if V0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+224)) = af
	V1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < V1 {
		goto S
	}
	V2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	xP = *(*int32)(unsafe.Add(a, uint32(V2)+12))
	if xP == 0 {
		goto S
	}
	xQ = Fn25472(m, xP<<2)
	a = m.M
	V3 = m.ExcPending
	if V3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+292)) = xQ
	if xQ != 0 {
		goto S
	}
	goto nJ
cy:
	xT = bH + 16
	goto cz
cp:
	WA = 2
	*(*uint16)(unsafe.Add(a, uint32(W)+40)) = uint16(WA)
	xW = 0
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = xW
	lO = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = lO
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = lO
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = xW
	WB = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+100)) = uint8(WB)
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = lO
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = 24309316
	Fn25890(m, W, lv, ch)
	a = m.M
	WC = m.ExcPending
	if WC != 0 {
		goto a
	}
	WD = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+100)) = uint8(WD)
	*(*int32)(unsafe.Add(a, uint32(dQ)+224)) = W
	WE = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 0 < WE {
		goto n
	}
	WF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	xX = *(*int32)(unsafe.Add(a, uint32(WF)+12))
	if xX == 0 {
		goto n
	}
	xY = Fn25472(m, xX<<2)
	a = m.M
	WG = m.ExcPending
	if WG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dQ)+292)) = xY
	if xY == 0 {
		goto cq
	}
	goto n
cs:
	WU = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = WU + 1
	goto ct
}
func Fn9393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var qB, a8c, i, a8d, qC, hr, a8e, Ku, Kv, hs, b, a8f, Kw, Kx, qD, qE int32
	var Ky, Kz, k, KA, a8g, eA, bb, a8h, a8i, eB, eC, KB, jC, jD, KC, KD int32
	var qF, KE, a8j, qG, KF, a8k, qH, qI, qJ, KG, KH, KI, KJ, a8l, qK, KK int32
	var a8m, KL, KM, KN, a8n, qL, KO, KP, a8o, jE, y, jF, a8p, a8q, qM, bf int32
	var cC, qN, qO, a8r, KQ, qP, a8s, a8t, KR, a8u, qQ, qR, KS, KT, KU, jG int32
	var KV, jH, KW, a8v, bg, bh, H, eD, KX, KY, ht, KZ, K0, a8w, hu, a8x int32
	var jI, K1, K2, qS, K3, qT, a8y, K4, K5, hv, bi, K6, a8z, K7, K8, cD int32
	var K9, La, a8A, a8B, a8C, a8D, Lb, a8E, Lc, jJ, a8F, Ld, a8G, a8H, Le, Lf int32
	var Lg, Lh, a8I, jK, I, qU, Li, a8J, qV, Lj, a8K, qW, Lk, a8L, a8M, qX int32
	var Ll, a8N, qY, Lm, a8O, Ln, Lo, a8P, a8Q, qZ, Lp, a8R, q0, Lq, a8S, Lr int32
	var q1, Ls, a8T, a8U, a8V, Lt, Lu, Lv, a8W, Lw, Lx, a8X, a8Y, Ly, Lz, cE int32
	var LA, LB, a8Z, a80, a81, a82, LC, a83, LD, jL, a84, LE, a85, a86, LF, LG int32
	var LH, LI, a87, jM, J, q2, LJ, a88, q3, LK, a89, q4, LL, a9a, a9b, q5 int32
	var LM, a9c, q6, LN, a9d, LO, LP, a9e, a9f, q7, LQ, a9g, q8, LR, a9h, LS int32
	var q9, LT, a9i, a9j, a9k, LU, LV, LW, a9l, ra, a9m, LX, LY, LZ, L0, a9n int32
	var a9o, L2, L7, cF, L8, L9, a9p, a9q, a9r, a9s, Ma, a9t, Mb, jN, a9u, Mc int32
	var a9v, a9w, Md, Me, Mf, Mg, a9x, jO, K, rb, Mh, a9y, rc, Mi, a9z, rd int32
	var Mj, a9A, a9B, re, Mk, a9C, rf, Ml, a9D, Mm, Mn, a9E, a9F, rg, Mo, a9G int32
	var rh, Mp, a9H, Mq, ri, Mr, a9I, a9J, a9K, Ms, Mt, Mu, rj, rk, Mv, hw int32
	var Mw, Mx, a9L, hx, a9M, jP, My, Mz, rl, MA, rm, a9N, MB, MC, hy, MD int32
	var ME, a9O, MF, MG, cG, MH, MI, a9P, a9Q, a9R, a9S, MJ, a9T, MK, jQ, a9U int32
	var ML, a9V, a9W, MM, MN, MO, MP, a9X, jR, L, rn, MQ, a9Y, ro, MR, a9Z int32
	var rp, MS, a90, a91, rq, MT, a92, rr, MU, a93, MV, MW, a94, a95, rs, MX int32
	var a96, rt, MY, a97, MZ, ru, M0, a98, a99, baa, M1, M2, M3, bab, bac, rv int32
	var M4, M5, bad, rw, bp, rx, ry, rz, bae, hz, baf, bag, M6, bah, bai, M7 int32
	var rA, eE, rB, baj, M8, M9, Na, Nb, rC, bak, Nc, Nd, Ne, Nf, rD, jS int32
	var jT, jU, jV, bal, bam, Ng, ban, bao, Nh, rE, rF, rG, rH, jW, rI, rJ int32
	var rK, bap, baq, jX, bar, bas, rL, rM, Ni, Nj, Nk, cH, jY, hA, Nl, Nm int32
	var Nn, bat, No, rN, rO, jZ, Np, bau, Nq, Nr, Ns, bav, baw, Nt, Nu, cI int32
	var Nv, Nw, bax, bay, baz, baA, Nx, baB, Ny, j0, baC, Nz, baD, baE, NA, NB int32
	var NC, ND, baF, j1, N, rP, NE, baG, rQ, NF, baH, rR, NG, baI, baJ, rS int32
	var NH, baK, rT, NI, baL, NJ, NK, baM, baN, rU, NL, baO, rV, NM, baP, NN int32
	var rW, NO, baQ, baR, baS, NP, NQ, NR, c, j2, d, h, NS, NT, NU, rX int32
	var baT, NV, e, rY, g, ce, baU, baV, baW, baX, hB, rZ, baY, cJ, eF, baZ int32
	var ba0, r0, NW, r1, NX, NY, NZ, N0, N1, r2, N2, N3, N4, N5, N6, N7 int32
	var N8, r3, N9, Oa, eG, Ob, Oc, Od, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol int32
	var hC, r4, Om, On, ba1, Oo, ba2, Op, Oq, r5, Or, r6, eH, Os, ba3, Ot int32
	var r7, Ou, ba4, Ov, r8, Ow, Ox, ba5, Oy, Oz, ba6, B, j3, j4, OA, OB int32
	var OC, OD, cK, cL, r9, ba7, ba8, ba9, bba, hD, sa, bbb, cM, eI, bbc, bbd int32
	var sb, OE, sc, OF, OG, OH, OI, OJ, sd, OK, OL, OM, ON, OO, OP, OQ int32
	var se, OR, OS, eJ, OT, OU, OV, OW, OX, OY, OZ, O0, O1, O2, O3, hE int32
	var sf, O4, O5, bbe, O6, bbf, O7, O8, sg, O9, sh, eK, Pa, bbg, Pb, si int32
	var Pc, bbh, Pd, sj, Pe, Pf, bbi, Pg, sk, Ph, bbj, hF, f, j, bj, t int32
	var C, sl, bbk, bbl, bbm, bbn, bbo, hG, sm, bbp, bq, j5, bbq, j6, cf, bbr int32
	var Pi, Pj, Pk, Pl, Pm, sn, Pn, Po, Pp, Pq, Pr, Ps, Pt, so, Pu, Pv int32
	var eL, Pw, Px, Py, Pz, PA, PB, PC, PD, PE, PF, sp, PG, PH, bbs, PI int32
	var bbt, PJ, PK, sq, PL, sr, eM, PM, bbu, PN, ss, PO, bbv, PP, st, PQ int32
	var PR, bbw, PS, bbx, bk, u, bby, bbz, bbA, bbB, bbC, hH, su, bbD, br, j7 int32
	var bbE, j8, cg, bbF, PT, PU, PV, PW, PX, sv, PY, PZ, P0, P1, P2, P3 int32
	var P4, sw, P5, P6, eN, P7, P8, P9, Qa, Qb, Qc, Qd, Qe, Qf, Qg, sx int32
	var Qh, Qi, bbG, Qj, bbH, Qk, Ql, sy, Qm, sz, eO, Qn, bbI, Qo, sA, Qp int32
	var bbJ, Qq, sB, Qr, Qs, bbK, Qt, Qu, bbL, bl, ch, Qv, j9, Qw, bbM, bbN int32
	var bbO, Qx, Qy, Qz, sC, QA, sD, bbP, bbQ, QB, QC, cN, QD, QE, bbR, bbS int32
	var bbT, bbU, QF, bbV, QG, ka, bbW, QH, bbX, bbY, QI, QJ, QK, QL, bbZ, kb int32
	var O, sE, QM, bb0, sF, QN, bb1, sG, QO, bb2, bb3, sH, QP, bb4, sI, QQ int32
	var bb5, QR, QS, bb6, bb7, sJ, QT, bb8, sK, QU, bb9, QV, sL, QW, bca, bcb int32
	var bcc, QX, QY, QZ, ci, Q0, kc, Q1, bcd, bce, bcf, Q2, Q3, Q4, sM, Q5 int32
	var sN, bcg, bch, Q6, Q7, cO, Q8, Q9, bci, bcj, bck, bcl, Ra, bcm, Rb, kd int32
	var bcn, Rc, bco, bcp, Rd, Re, Rf, Rg, bcq, ke, P, sO, Rh, bcr, sP, Ri int32
	var bcs, sQ, Rj, bct, bcu, sR, Rk, bcv, sS, Rl, bcw, Rm, Rn, bcx, bcy, sT int32
	var Ro, bcz, sU, Rp, bcA, Rq, sV, Rr, bcB, bcC, bcD, Rs, Rt, Ru, cj, Rv int32
	var kf, Rw, bcE, bcF, bcG, Rx, Ry, Rz, sW, RA, sX, bcH, bcI, RB, RC, cP int32
	var RD, RE, bcJ, bcK, bcL, bcM, RF, bcN, RG, kg, bcO, RH, bcP, bcQ, RI, RJ int32
	var RK, RL, bcR, kh, Q, sY, RM, bcS, sZ, RN, bcT, s0, RO, bcU, bcV, s1 int32
	var RP, bcW, s2, RQ, bcX, RR, RS, bcY, bcZ, s3, RT, bc0, s4, RU, bc1, RV int32
	var s5, RW, bc2, bc3, bc4, RX, RY, RZ, R0, ck, R1, ki, R2, bc5, bc6, bc7 int32
	var R3, R4, R5, s6, R6, s7, bc8, bc9, R7, R8, cQ, R9, Sa, bda, bdb, bdc int32
	var bdd, Sb, bde, Sc, kj, bdf, Sd, bdg, bdh, Se, Sf, Sg, Sh, bdi, kk, R int32
	var s8, Si, bdj, s9, Sj, bdk, ta, Sk, bdl, bdm, tb, Sl, bdn, tc, Sm, bdo int32
	var Sn, So, bdp, bdq, td, Sp, bdr, te, Sq, bds, Sr, tf, Ss, bdt, bdu, bdv int32
	var St, Su, Sv, F, Sw, tg, Sx, w, Sy, th, Sz, cR, cS, bdw, ti, bdx int32
	var bdy, bdz, SA, bdA, tj, bdB, bdC, bdD, SB, SC, tk, SD, SE, z, SF, hI int32
	var SG, SH, SI, bdE, eP, bdF, SJ, SK, bdG, SL, SM, SN, SO, kl, SP, SQ int32
	var tl, SR, SS, ST, SU, SV, tm, SW, SX, bdH, bdI, SY, SZ, cT, S0, S1 int32
	var bdJ, bdK, bdL, bdM, S2, bdN, S3, km, bdO, S4, bdP, bdQ, S5, S6, S7, S8 int32
	var bdR, kn, S, tn, S9, bdS, to, Ta, bdT, tp, Tb, bdU, bdV, tq, Tc, bdW int32
	var tr, Td, bdX, Te, Tf, bdY, bdZ, ts, Tg, bd0, tt, Th, bd1, Ti, tu, Tj int32
	var bd2, bd3, bd4, Tk, Tl, Tm, bs, Tn, ko, To, hJ, Tp, Tq, Tr, bd5, eQ int32
	var bd6, Ts, Tt, bd7, Tu, Tv, Tw, Tx, kp, Ty, Tz, tv, TA, TB, TC, TD int32
	var TE, tw, TF, TG, bd8, bd9, TH, TI, cU, TJ, TK, bea, beb, bec, bed, TL int32
	var bee, TM, kq, bef, TN, beg, beh, TO, TP, TQ, TR, bei, kr, T, tx, TS int32
	var bej, ty, TT, bek, tz, TU, bel, bem, tA, TV, ben, tB, TW, beo, TX, TY int32
	var bep, beq, tC, TZ, ber, tD, T1, bes, T2, tE, T3, bet, beu, bev, T4, T5 int32
	var T6, bt, T7, bew, bex, T8, T9, bey, Ua, Ub, Uc, tF, Ud, Ue, Uf, tG int32
	var Ug, Uh, bez, beA, Ui, Uj, cV, Uk, Ul, beB, beC, beD, beE, Um, beF, Un int32
	var ks, beG, Uo, beH, beI, Up, Uq, Ur, Us, beJ, kt, U, tH, Ut, beK, tI int32
	var Uu, beL, tJ, Uv, beM, beN, tK, Uw, beO, tL, Ux, beP, Uy, Uz, beQ, beR int32
	var tM, UA, beS, tN, UB, beT, UC, tO, UD, beU, beV, beW, UE, UF, UG, bu int32
	var UH, beX, beY, UI, UJ, beZ, UK, UL, UM, tP, UN, UO, UP, tQ, UQ, UR int32
	var be0, be1, US, UT, cW, UU, UV, be2, be3, be4, be5, UW, be6, UX, ku, be7 int32
	var UY, be8, be9, UZ, U0, U1, U2, bfa, kv, V, tR, U3, bfb, tS, U4, bfc int32
	var tT, U5, bfd, bfe, tU, U6, bff, tV, U7, bfg, U8, U9, bfh, bfi, tW, Va int32
	var bfj, tX, Vb, bfk, Vc, tY, Vd, bfl, bfm, bfn, Ve, Vf, Vg, bv, bfo, bfp int32
	var Vh, kw, Vi, hK, Vj, Vk, Vl, bfq, eR, bfr, Vm, Vn, bfs, Vo, Vp, Vq int32
	var Vr, kx, Vs, Vt, tZ, Vu, Vv, Vw, Vx, Vy, t0, Vz, VA, bft, bfu, VB int32
	var VC, cX, VD, VE, bfv, bfw, bfx, bfy, VF, bfz, VG, ky, bfA, VH, bfB, bfC int32
	var VI, VJ, VK, VL, bfD, kz, W, t1, VM, bfE, t2, VN, bfF, t3, VO, bfG int32
	var bfH, t4, VP, bfI, t5, VQ, bfJ, VR, VS, bfK, bfL, t6, VT, bfM, t7, VU int32
	var bfN, VV, t8, VW, bfO, bfP, bfQ, VX, VY, VZ, V0, t9, bfR, kA, ua, hL int32
	var bfS, bfT, ub, bfU, V1, V2, bfV, V3, V4, V5, bfW, bfX, uc, kB, V6, bfY int32
	var bfZ, kC, bf0, V7, V8, cY, V9, Wa, bf1, bf2, bf3, bf4, Wb, bf5, Wc, kD int32
	var bf6, Wd, bf7, bf8, We, Wf, Wg, Wh, bf9, kE, X, ud, Wi, bga, ue, Wj int32
	var bgb, uf, Wk, bgc, bgd, ug, Wl, bge, uh, Wm, bgf, Wn, Wo, bgg, bgh, ui int32
	var Wp, bgi, uj, Wq, bgj, Wr, uk, Ws, bgk, bgl, bgm, Wt, Wu, Wv, hM, eS int32
	var Ww, Wx, Wy, eT, ul, Wz, WA, WB, eU, bw, WC, hN, WD, WE, WF, bgn int32
	var eV, bgo, WG, WH, bgp, WI, WJ, WK, WL, kF, WM, WN, um, WO, WP, WQ int32
	var WR, WS, un, WT, WU, bgq, bgr, WV, WW, cZ, WX, WY, bgs, bgt, bgu, bgv int32
	var WZ, bgw, W0, kG, bgx, W1, bgy, bgz, W2, W3, W4, W5, bgA, kH, Y, uo int32
	var W6, bgB, up, W7, bgC, uq, W8, bgD, bgE, ur, W9, bgF, us, Xa, bgG, Xb int32
	var Xc, bgH, bgI, ut, Xd, bgJ, uu, Xe, bgK, Xf, uv, Xg, bgL, bgM, bgN, Xh int32
	var Xi, Xj, bx, uw, Xk, hO, Xl, Xm, Xn, bgO, eW, bgP, Xo, Xp, bgQ, Xq int32
	var Xr, Xs, Xt, kI, Xu, Xv, ux, Xw, Xx, Xy, Xz, XA, uy, XB, XC, bgR int32
	var bgS, XD, XE, c0, XF, XG, bgT, bgU, bgV, bgW, XH, bgX, XI, kJ, bgY, XJ int32
	var bgZ, bg0, XK, XL, XM, XN, bg1, kK, Z, uz, XO, bg2, uA, XP, bg3, uB int32
	var XQ, bg4, bg5, uC, XR, bg6, uD, XS, bg7, XT, XU, bg8, bg9, uE, XV, bha int32
	var uF, XW, bhb, XX, uG, XY, bhc, bhd, bhe, XZ, X0, X1, X2, uH, bhf, kL int32
	var uI, hP, bhg, bhh, uJ, bhi, X3, X4, bhj, X5, X6, X7, bhk, bhl, uK, kM int32
	var X8, bhm, bhn, kN, bho, X9, Ya, c1, Yb, Yc, bhp, bhq, bhr, bhs, Yd, bht int32
	var Ye, kO, bhu, Yf, bhv, bhw, Yg, Yh, Yi, Yj, bhx, kP, aa, uL, Yk, bhy int32
	var uM, Yl, bhz, uN, Ym, bhA, bhB, uO, Yn, bhC, uP, Yo, bhD, Yp, Yq, bhE int32
	var bhF, uQ, Yr, bhG, uR, Ys, bhH, Yt, uS, Yu, bhI, bhJ, bhK, Yv, Yw, Yx int32
	var kQ, bhL, Yy, Yz, uT, bhM, YA, YB, uU, kR, YC, kS, by, YD, hQ, YE int32
	var YF, YG, bhN, eX, bhO, YH, YI, bhP, YJ, YK, YL, YM, kT, YN, YO, uV int32
	var YP, YQ, YR, YS, YT, uW, YU, YV, bhQ, bhR, YW, YX, c2, YY, YZ, bhS int32
	var bhT, bhU, bhV, Y0, bhW, Y1, kU, bhX, Y2, bhY, bhZ, Y3, Y4, Y5, Y6, bh0 int32
	var kV, ab, uX, Y7, bh1, uY, Y8, bh2, uZ, Y9, bh3, bh4, u0, Za, bh5, u1 int32
	var Zb, bh6, Zc, Zd, bh7, bh8, u2, Ze, bh9, u3, Zf, bia, Zg, u4, Zh, bib int32
	var bic, bid, Zi, Zj, Zk, Zl, u5, bie, kW, u6, hR, bif, big, u7, bih, Zm int32
	var Zn, bii, Zo, Zp, Zq, bij, kX, bik, Zr, Zs, c3, Zt, Zu, bil, bim, bin int32
	var bio, Zv, bip, Zw, kY, biq, Zx, bir, bis, Zy, Zz, ZA, ZB, bit, kZ, ac int32
	var u8, ZC, biu, u9, ZD, biv, va, ZE, biw, bix, vb, ZF, biy, vc, ZG, biz int32
	var ZH, ZI, biA, biB, vd, ZJ, biC, ve, ZK, biD, ZL, vf, ZM, biE, biF, biG int32
	var ZN, ZO, ZP, biH, vg, k0, ZQ, biI, biJ, ZR, k1, biK, ZS, ZT, c4, ZU int32
	var ZV, biL, biM, biN, biO, ZW, biP, ZX, k2, biQ, ZY, biR, biS, ZZ, Z0, Z1 int32
	var Z2, biT, k3, ad, vh, Z3, biU, vi, Z4, biV, vj, Z5, biW, biX, vk, Z6 int32
	var biY, vl, Z7, biZ, Z8, Z9, bi0, bi1, vm, aaa, bi2, vn, aab, bi3, aac, vo int32
	var aad, bi4, bi5, bi6, aae, aaf, aag, bi7, hS, bz, aah, bi8, bi9, aai, aaj, bja int32
	var aak, aal, aam, aan, aao, aap, aaq, vp, aar, aas, bjb, bjc, aat, aau, c5, aav int32
	var aaw, bjd, bje, bjf, bjg, aax, bjh, aay, k4, bji, aaz, bjj, bjk, aaA, aaB, aaC int32
	var aaD, bjl, k5, ae, vq, aaE, bjm, vr, aaF, bjn, vs, aaG, bjo, bjp, vt, aaH int32
	var bjq, vu, aaI, bjr, aaJ, aaK, bjs, bjt, vv, aaL, bju, vw, aaM, bjv, aaN, vx int32
	var aaO, bjw, bjx, bjy, aaP, aaQ, aaR, vy, bjz, bjA, bjB, aaS, bjC, aaT, k6, bjD int32
	var bjE, bjF, bjG, aaU, hT, aaV, bjH, bjI, bjJ, bjK, aaW, aaX, k7, bjL, bjM, k8 int32
	var bjN, aaY, k9, G, bjO, bjP, cl, bjQ, la, bjR, bjS, bjT, bjU, hU, vz, bjV int32
	var c6, eY, bjW, bjX, vA, aaZ, vB, aa0, aa1, aa2, aa3, vC, aa4, aa5, aa6, aa7 int32
	var aa8, aa9, aba, abb, abc, vD, eZ, abd, abe, abf, abg, abh, abi, abj, abk, abl int32
	var abm, abn, abo, hV, vE, abp, abq, bjY, abr, bjZ, abs, abt, vF, abu, e0, vG int32
	var abv, bj0, abw, vH, abx, bj1, aby, vI, abz, e1, abA, abB, bj2, abC, abD, abE int32
	var vJ, abF, bj3, c7, c8, abG, vK, abH, vL, vM, abI, abJ, c9, bj4, bj5, bj6 int32
	var bj7, bj8, hW, vN, bj9, da, e2, bka, bkb, vO, abK, vP, abL, abM, abN, abO int32
	var vQ, abP, abQ, abR, abS, abT, abU, abV, abW, abX, vR, e3, abY, abZ, ab0, ab1 int32
	var ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, hX, vS, aca, acb, bkc, acc, bkd, acd int32
	var ace, vT, acf, e4, vU, acg, bke, ach, vV, aci, bkf, acj, vW, ack, e5, acl int32
	var acm, bkg, acn, aco, acp, bkh, bc, bki, bkj, bkk, bkl, bkm, vX, bkn, bko, bkp int32
	var bkq, bkr, bks, acq, bkt, bku, e6, bkv, bkw, bkx, bky, acr, hY, acs, bkz, bkA int32
	var bkB, bkC, act, acu, lb, bkD, bkE, lc, bkF, s, bkG, bkH, cm, bkI, cn, bkJ int32
	var bkK, bkL, bkM, hZ, vY, bkN, db, e7, bkO, bkP, vZ, acv, v0, acw, acx, acy int32
	var acz, v1, acA, acB, acC, acD, acE, acF, acG, acH, acI, v2, e8, acJ, acK, acL int32
	var acM, acN, acO, acP, acQ, acR, acS, acT, acU, h0, v3, acV, acW, bkQ, acX, bkR int32
	var acY, acZ, v4, ac0, e9, v5, ac1, bkS, ac2, v6, ac3, bkT, ac4, v7, ac5, fa int32
	var ac6, ac7, bkU, ac8, ac9, ada, adb, v8, adc, bkV, add, l, r, n, q, p int32
	var ade, adf, h1, adg, v9, adh, x, adi, wa, adj, dc, dd, bkW, wb, bkX, bkY int32
	var bkZ, adk, bk0, wc, bk1, bk2, bk3, adl, adm, wd, adn, ado, A, adp, adq, we int32
	var h2, adr, bk4, ads, adt, wf, adu, D, adv, wg, adw, de, df, adx, ady, adz int32
	var wh, adA, E, adB, adC, wi, v, bk5, adD, bk6, bk7, bk8, bk9, h3, wj, bla int32
	var dg, fb, blb, blc, wk, adE, wl, adF, adG, adH, adI, wm, adJ, adK, adL, adM int32
	var adN, adO, adP, adQ, adR, wn, fc, adS, adT, adU, adV, adW, adX, adY, adZ, ad0 int32
	var ad1, ad2, ad3, h4, wo, ad4, ad5, bld, ad6, ble, ad7, ad8, wp, ad9, fd, wq int32
	var aea, blf, aeb, wr, aec, blg, aed, ws, aee, fe, aef, aeg, blh, aeh, aei, aej int32
	var aek, bli, dh, bA, ld, le, lf, blj, wt, ael, h5, aem, aen, aeo, blk, ff int32
	var bll, aep, aeq, blm, aer, aes, aet, aeu, lg, aev, aew, wu, aex, aey, aez, aeA int32
	var aeB, wv, aeC, aeD, bln, blo, aeE, aeF, di, aeG, aeH, blp, blq, blr, bls, aeI int32
	var blt, aeJ, lh, blu, aeK, blv, blw, aeL, aeM, aeN, aeO, blx, li, af, ww, aeP int32
	var bly, wx, aeQ, blz, wy, aeR, blA, blB, wz, aeS, blC, wA, aeT, blD, aeU, aeV int32
	var blE, blF, wB, aeW, blG, wC, aeX, blH, aeY, wD, aeZ, blI, blJ, blK, ae0, ae1 int32
	var ae2, ae3, wE, blL, lj, wF, h6, blM, blN, wG, blO, ae4, ae5, blP, ae6, ae7 int32
	var ae8, blQ, blR, blS, wH, lk, ae9, blT, blU, blV, blW, bB, ll, afa, blX, blY int32
	var afb, afc, blZ, afd, afe, aff, afg, afh, afi, afj, wI, afk, afl, bl0, bl1, afm int32
	var afn, dj, afo, afp, bl2, bl3, bl4, bl5, afq, bl6, afr, lm, bl7, afs, bl8, bl9 int32
	var aft, afu, afv, afw, bma, ln, ag, wJ, afx, bmb, wK, afy, bmc, wL, afz, bmd int32
	var bme, wM, afA, bmf, wN, afB, bmg, afC, afD, bmh, bmi, wO, afE, bmj, wP, afF int32
	var bmk, afG, wQ, afH, bml, bmm, bmn, afI, afJ, afK, afL, wR, bmo, lo, wS, h7 int32
	var bmp, bmq, wT, bmr, afM, afN, bms, afO, afP, afQ, bmt, bmu, bmv, wU, lp, afR int32
	var bmw, bmx, bmy, bmz, dk, dl, afS, h8, afT, afU, afV, bmA, fg, bmB, afW, afX int32
	var bmC, afY, afZ, af0, af1, lq, af2, af3, wV, af4, af5, af6, af7, af8, wW, af9 int32
	var aga, bmD, h9, co, bmE, agb, agc, dm, agd, age, bmF, bmG, bmH, bmI, agf, bmJ int32
	var agg, lr, bmK, agh, bmL, bmM, agi, agj, agk, agl, bmN, ls, ah, wX, agm, bmO int32
	var wY, agn, bmP, wZ, ago, bmQ, bmR, w0, agp, bmS, w1, agq, bmT, agr, ags, bmU int32
	var bmV, w2, agt, bmW, w3, agu, bmX, agv, w4, agw, bmY, bmZ, bm0, agx, agy, agz int32
	var o, bm1, bm2, agA, bm3, bm4, bm5, bm6, ia, w5, bm7, dn, fh, bm8, bm9, w6 int32
	var agB, w7, agC, agD, agE, agF, w8, agG, agH, agI, agJ, agK, agL, agM, agN, agO int32
	var w9, fi, agP, agQ, agR, agS, agT, agU, agV, agW, agX, agY, agZ, ag0, ib, xa int32
	var ag1, ag2, bna, ag3, bnb, ag4, ag5, xb, ag6, fj, xc, ag7, bnc, ag8, xd, ag9 int32
	var bnd, aha, xe, ahb, fk, ahc, ahd, bne, ahe, ahf, ahg, ahh, bnf, do, ahi, ahj int32
	var bng, bnh, bni, bnj, bnk, ic, xf, bnl, dp, fl, bnm, bnn, xg, ahk, xh, ahl int32
	var ahm, ahn, aho, xi, ahp, ahq, ahr, ahs, aht, ahu, ahv, ahw, ahx, xj, fm, ahy int32
	var ahz, ahA, ahB, ahC, ahD, ahE, ahF, ahG, ahH, ahI, ahJ, id, xk, ahK, ahL, bno int32
	var ahM, bnp, ahN, ahO, xl, ahP, fn, xm, ahQ, bnq, ahR, xn, ahS, bnr, ahT, xo int32
	var ahU, fo, ahV, ahW, bns, ahX, ahY, ahZ, ah0, bnt, dq, ah1, lt, ah2, ah3, lu int32
	var bnu, xp, ah4, lv, bnv, xq, ah5, bC, bD, xr, ah6, ah7, ah8, bnw, fp, bnx int32
	var ah9, aia, bny, aib, aic, aid, aie, lw, aif, aig, xs, aih, aii, aij, aik, ail int32
	var xt, aim, ain, bnz, bnA, aio, aip, dr, aiq, air, bnB, bnC, bnD, bnE, ais, bnF int32
	var ait, lx, bnG, aiu, bnH, bnI, aiv, aiw, aix, aiy, bnJ, ly, ai, xu, aiz, bnK int32
	var xv, aiA, bnL, xw, aiB, bnM, bnN, xx, aiC, bnO, xy, aiD, bnP, aiE, aiF, bnQ int32
	var bnR, xz, aiG, bnS, xA, aiH, bnT, aiI, xB, aiJ, bnU, bnV, bnW, aiK, aiL, aiM int32
	var lz, aiN, bnX, aiO, lA, aiP, bnY, aiQ, aiR, bnZ, lB, bn0, aiS, aiT, ds, aiU int32
	var aiV, bn1, bn2, bn3, bn4, aiW, bn5, aiX, lC, bn6, aiY, bn7, bn8, aiZ, ai0, ai1 int32
	var ai2, bn9, lD, aj, xC, ai3, boa, xD, ai4, bob, xE, ai5, boc, bod, xF, ai6 int32
	var boe, xG, ai7, bof, ai8, ai9, bog, boh, xH, aja, boi, xI, ajb, boj, ajc, xJ int32
	var ajd, bok, bol, bom, aje, ajf, ajg, bon, fq, boo, ie, bop, boq, bor, bos, bot int32
	var lE, ajh, aji, bE, ajj, lF, ajk, ajl, ajm, bou, fr, bov, ajn, ajo, bow, ajp int32
	var ajq, ajr, ajs, lG, ajt, aju, xK, ajv, ajw, ajx, ajy, ajz, xL, ajA, ajB, box int32
	var boy, ajC, ajD, dt, ajE, ajF, boz, boA, boB, boC, ajG, boD, ajH, lH, boE, ajI int32
	var boF, boG, ajJ, ajK, ajL, ajM, boH, lI, ak, xM, ajN, boI, xN, ajO, boJ, xO int32
	var ajP, boK, boL, xP, ajQ, boM, xQ, ajR, boN, ajS, ajT, boO, boP, xR, ajU, boQ int32
	var xS, ajV, boR, ajW, xT, ajX, boS, boT, boU, ajY, ajZ, aj0, aj1, aj2, fs, boV int32
	var ig, boW, boX, boY, boZ, bo0, bo1, bo2, lJ, aj3, aj4, bo3, bo4, bo5, bo6, bo7 int32
	var ih, xU, bo8, du, ft, bo9, bpa, xV, aj5, xW, aj6, aj7, aj8, aj9, xX, aka int32
	var akb, akc, akd, ake, akf, akg, akh, aki, xY, fu, akj, akk, akl, akm, akn, ako int32
	var akp, akq, akr, aks, akt, aku, ii, xZ, akv, akw, bpb, akx, bpc, aky, akz, x0 int32
	var akA, fv, x1, akB, bpd, akC, x2, akD, bpe, akE, x3, akF, fw, akG, akH, bpf int32
	var akI, akJ, akK, bpg, dv, cp, akL, lK, lL, lM, lN, bph, x4, akM, lO, akN int32
	var akO, akP, bpi, fx, bpj, bpk, akQ, akR, akS, akT, lP, akU, akV, x5, akW, akX int32
	var akY, x6, bpl, bpm, akZ, ak0, dw, ak1, ak2, bpn, bpo, bpp, bpq, ak3, bpr, ak4 int32
	var lQ, bps, ak5, bpt, bpu, ak6, ak7, ak8, ak9, bpv, lR, al, x7, ala, bpw, x8 int32
	var alb, bpx, x9, alc, bpy, bpz, ya, ald, bpA, yb, ale, bpB, alf, alg, bpC, bpD int32
	var yc, alh, bpE, yd, ali, bpF, alj, ye, alk, bpG, bpH, bpI, all, alm, aln, alo int32
	var yf, bpJ, lS, yg, ij, bpK, bpL, yh, bpM, alp, alq, bpN, alr, als, alt, bpO int32
	var bpP, yi, lT, alu, bpQ, bpR, lU, bpS, alv, alw, dx, alx, aly, bpT, bpU, bpV int32
	var bpW, alz, bpX, alA, lV, bpY, alB, bpZ, bp0, alC, alD, alE, alF, bp1, lW, am int32
	var yj, alG, bp2, yk, alH, bp3, yl, alI, bp4, bp5, ym, alJ, bp6, yn, alK, bp7 int32
	var alL, alM, bp8, bp9, yo, alN, bqa, yp, alO, bqb, alP, yq, alQ, bqc, bqd, bqe int32
	var alR, alS, alT, bF, lX, bqf, bqg, alU, alV, bqh, alW, yr, ik, ys, alX, bqi int32
	var alY, alZ, al0, al1, al2, al3, bqj, dy, fy, bqk, bql, yt, al4, yu, al5, al6 int32
	var al7, al8, yv, al9, ama, amb, amc, amd, ame, amf, amg, amh, yw, fz, ami, amj int32
	var amk, aml, amm, amn, amo, amp, amq, amr, ams, amt, il, yx, amu, amv, bqm, amw int32
	var bqn, amx, amy, yy, amz, fA, yz, amA, bqo, amB, yA, amC, bqp, amD, yB, amE int32
	var fB, amF, lY, lZ, bqq, im, yC, bqr, dz, fC, bqs, bqt, yD, amG, yE, amH int32
	var amI, amJ, amK, yF, amL, amM, amN, amO, amP, amQ, amR, amS, amT, yG, fD, amU int32
	var amV, amW, amX, amY, amZ, am0, am1, am2, am3, am4, am5, in, yH, am6, am7, bqu int32
	var am8, bqv, am9, ana, yI, anb, fE, yJ, anc, bqw, and, yK, ane, bqx, anf, yL int32
	var ang, fF, anh, ani, bqy, anj, dA, dB, ank, yM, yN, anl, yO, anm, bqz, bqA int32
	var ann, ano, bqB, anp, anq, anr, ans, ant, anu, anv, yP, anw, anx, bqC, bqD, anz int32
	var anA, dC, anB, anC, bqE, bqF, bqG, bqH, anD, bqI, anE, l5, bqJ, anF, bqK, bqL int32
	var anG, anH, anI, anJ, bqM, l6, an, yQ, anK, bqN, yR, anL, bqO, yS, anM, bqP int32
	var bqQ, yT, anN, bqR, yU, anO, bqS, anP, anQ, bqT, bqU, yV, anR, bqV, yW, anS int32
	var bqW, anT, yX, anU, bqX, bqY, bqZ, anV, anW, anX, bG, bq0, bq1, bq2, bq3, bq4 int32
	var io, yY, bq5, dD, fG, bq6, bq7, yZ, anY, y0, anZ, an0, an1, an2, y1, an3 int32
	var an4, an5, an6, an7, an8, an9, aoa, aob, y2, fH, aoc, aod, aoe, aof, aog, aoh int32
	var aoi, aoj, aok, aol, aom, aon, ip, y3, aoo, aop, bq8, aoq, bq9, aor, aos, y4 int32
	var aot, fI, y5, aou, bra, aov, y6, aow, brb, aox, y7, aoy, fJ, aoz, aoA, brc int32
	var aoB, aoC, aoD, aoE, brd, bd, aoF, y8, aoG, iq, aoH, aoI, aoJ, bre, fK, brf int32
	var aoK, aoL, brg, aoM, aoN, aoO, aoP, l7, aoQ, aoR, y9, aoS, aoT, aoU, aoV, aoW int32
	var za, aoX, aoY, brh, bri, aoZ, ao0, dE, ao1, ao2, brj, brk, brl, brm, ao3, brn int32
	var ao4, l8, bro, ao5, brp, brq, ao6, ao7, ao8, ao9, brr, l9, ao, zb, apa, brs int32
	var zc, apb, brt, zd, apc, bru, brv, ze, apd, brw, zf, ape, brx, apf, apg, bry int32
	var brz, zg, aph, brA, zh, api, brB, apj, zi, apk, brC, brD, brE, apl, apm, apn int32
	var ma, apo, mb, app, mc, brF, brG, brH, brI, brJ, fL, bH, ir, apq, apr, aps int32
	var brK, fM, brL, apt, apu, brM, apv, apw, apx, apy, md, apz, apA, zj, apB, apC int32
	var apD, apE, apF, zk, apG, apH, brN, brO, apI, apJ, dF, apK, apL, brP, brQ, brR int32
	var brS, apM, brT, apN, me, brU, apO, brV, brW, apP, apQ, apR, apS, brX, mf, ap int32
	var zl, apT, brY, zm, apU, brZ, zn, apV, br0, br1, zo, apW, br2, zp, apX, br3 int32
	var apY, apZ, br4, br5, zq, ap0, br6, zr, ap1, br7, ap2, zs, ap3, br8, br9, bsa int32
	var ap4, ap5, ap6, bsb, is, zt, bsc, mg, zu, it, bsd, bse, zv, bsf, ap7, ap8 int32
	var bsg, ap9, aqa, aqb, bsh, bsi, zw, mh, aqc, bsj, bsk, mi, bsl, aqd, aqe, dG int32
	var aqf, aqg, bsm, bsn, bso, bsp, aqh, bsq, aqi, mj, bsr, aqj, bss, bst, aqk, aql int32
	var aqm, aqn, bsu, mk, aq, zx, aqo, bsv, zy, aqp, bsw, zz, aqq, bsx, bsy, zA int32
	var aqr, bsz, zB, aqs, bsA, aqt, aqu, bsB, bsC, zC, aqv, bsD, zD, aqw, bsE, aqx int32
	var zE, aqy, bsF, bsG, bsH, aqz, aqA, aqB, bsI, zF, bsJ, bsK, bsL, aqC, bsM, aqD int32
	var ml, bsN, bsO, bsP, bsQ, aqE, iu, aqF, bsR, bsS, bsT, bsU, aqG, aqH, mm, bsV int32
	var bsW, mn, bsX, aqI, mo, fN, bsY, bsZ, zG, bI, aqJ, iv, aqK, aqL, aqM, bs0 int32
	var fO, bs1, aqN, aqO, bs2, aqP, aqQ, aqR, aqS, mp, aqT, aqU, zH, aqV, aqW, aqX int32
	var aqY, aqZ, zI, aq0, aq1, bs3, bs4, aq2, aq3, dH, aq4, aq5, bs5, bs6, bs7, bs8 int32
	var aq6, bs9, aq7, mq, bta, aq8, btb, btc, aq9, ara, arb, arc, btd, mr, ar, zJ int32
	var ard, bte, zK, are, btf, zL, arf, btg, bth, zM, arg, bti, zN, arh, btj, ari int32
	var arj, btk, btl, zO, ark, btm, zP, arl, btn, arm, zQ, arn, bto, btp, btq, aro int32
	var arp, arq, ms, arr, btr, ars, mt, art, bts, aru, arv, btt, mu, btu, arw, arx int32
	var dI, ary, arz, btv, btw, btx, bty, arA, btz, arB, mv, btA, arC, btB, btC, arD int32
	var arE, arF, arG, btD, mw, as, zR, arH, btE, zS, arI, btF, zT, arJ, btG, btH int32
	var zU, arK, btI, zV, arL, btJ, arM, arN, btK, btL, zW, arO, btM, zX, arP, btN int32
	var arQ, zY, arR, btO, btP, btQ, arS, arT, arU, bJ, btR, btS, btT, btU, btV, iw int32
	var zZ, btW, dJ, fP, btX, btY, z0, arV, z1, arW, arX, arY, arZ, z2, ar0, ar1 int32
	var ar2, ar3, ar4, ar5, ar6, ar7, ar8, z3, fQ, ar9, asa, asb, asc, asd, ase, asf int32
	var asg, ash, asi, asj, ask, ix, z4, asl, asm, btZ, asn, bt0, aso, asp, z5, asq int32
	var fR, z6, asr, bt1, ass, z7, ast, bt2, asu, z8, asv, fS, asw, asx, bt3, asy int32
	var asz, asA, asB, bt4, bK, asC, mx, asD, asE, asF, bt5, fT, bt6, asG, asH, bt7 int32
	var asI, asJ, asK, asL, my, asM, asN, z9, asO, asP, asQ, asR, asS, Aa, asT, asU int32
	var bt8, bt9, asV, asW, dK, asX, asY, bua, bub, buc, bud, asZ, bue, as0, mz, buf int32
	var as1, bug, buh, as2, as3, as4, as5, bui, mA, at, Ab, as6, buj, Ac, as7, buk int32
	var Ad, as8, bul, bum, Ae, as9, bun, Af, ata, buo, atb, atc, bup, buq, Ag, atd int32
	var bur, Ah, ate, bus, atf, Ai, atg, but, buu, buv, ath, ati, atj, bL, atk, buw int32
	var bux, atl, atm, buy, Aj, atn, ato, atp, Ak, atq, atr, buz, buA, ats, att, dL int32
	var atu, atv, buB, buC, buD, buE, atw, buF, atx, mB, buG, aty, buH, buI, atz, atA int32
	var atB, atC, buJ, mC, au, Al, atD, buK, Am, atE, buL, An, atF, buM, buN, Ao int32
	var atG, buO, Ap, atH, buP, atI, atJ, buQ, buR, Aq, atK, buS, Ar, atL, buT, atM int32
	var As, atN, buU, buV, buW, atO, atP, atQ, bM, buX, buY, buZ, bu0, bu1, iy, At int32
	var bu2, dM, fU, bu3, bu4, Au, atR, Av, atS, atT, atU, atV, Aw, atW, atX, atY int32
	var atZ, at0, at1, at2, at3, at4, Ax, fV, at5, at6, at7, at8, at9, aua, aub, auc int32
	var aud, aue, auf, aug, iz, Ay, auh, aui, bu5, auj, bu6, auk, aul, Az, aum, fW int32
	var AA, aun, bu7, auo, AB, aup, bu8, auq, AC, aur, fX, aus, aut, bu9, auu, auv int32
	var auw, aux, bva, bN, auy, mD, auz, auA, auB, bvb, fY, bvc, auC, auD, bvd, auE int32
	var auF, auG, auH, mE, auI, auJ, AD, auK, auL, auM, auN, auO, AE, auP, auQ, bve int32
	var bvf, auR, auS, dN, auT, auU, bvg, bvh, bvi, bvj, auV, bvk, auW, mF, bvl, auX int32
	var bvm, bvn, auY, auZ, au0, au1, bvo, mG, av, AF, au2, bvp, AG, au3, bvq, AH int32
	var au4, bvr, bvs, AI, au5, bvt, AJ, au6, bvu, au7, au8, bvv, bvw, AK, au9, bvx int32
	var AL, ava, bvy, avb, AM, avc, bvz, bvA, bvB, avd, ave, avf, bO, mH, avg, bvC int32
	var bvD, avh, avi, bvE, avj, avk, avl, avm, avn, avo, avp, AN, avq, avr, bvF, bvG int32
	var avs, avt, dO, avu, avv, bvH, bvI, bvJ, bvK, avw, bvL, avx, mI, bvM, avy, bvN int32
	var bvO, avz, avA, avB, avC, bvP, mJ, aw, AO, avD, bvQ, AP, avE, bvR, AQ, avF int32
	var bvS, bvT, AR, avG, bvU, AS, avH, bvV, avI, avJ, bvW, bvX, AT, avK, bvY, AU int32
	var avL, bvZ, avM, AV, avN, bv0, bv1, bv2, avO, avP, avQ, avR, AW, bv3, mK, AX int32
	var iA, bv4, bv5, AY, bv6, avS, avT, bv7, avU, avV, avW, bv8, bv9, AZ, mL, avX int32
	var bwa, bwb, mM, bwc, avY, avZ, dP, av0, av1, bwd, bwe, bwf, bwg, av2, bwh, av3 int32
	var mN, bwi, av4, bwj, bwk, av5, av6, av7, av8, bwl, mO, ax, A0, av9, bwm, A1 int32
	var awa, bwn, A2, awb, bwo, bwp, A3, awc, bwq, A4, awd, bwr, awe, awf, bws, bwt int32
	var A5, awg, bwu, A6, awh, bwv, awi, A7, awj, bww, bwx, bwy, awk, awl, awm, bP int32
	var awn, bwz, bwA, awo, awp, bwB, A8, awq, awr, aws, A9, awt, awu, bwC, bwD, awv int32
	var aww, dQ, awx, awy, bwE, bwF, bwG, bwH, awz, bwI, awA, mP, bwJ, awB, bwK, bwL int32
	var awC, awD, awE, awF, bwM, mQ, ay, Ba, awG, bwN, Bb, awH, bwO, Bc, awI, bwP int32
	var bwQ, Bd, awJ, bwR, Be, awK, bwS, awL, awM, bwT, bwU, Bf, awN, bwV, Bg, awO int32
	var bwW, awP, Bh, awQ, bwX, bwY, bwZ, awR, awS, awT, awU, bQ, mR, awV, mS, awW int32
	var awX, awY, bw0, fZ, bw1, awZ, aw0, bw2, aw1, aw2, aw3, aw4, mT, aw5, aw6, Bi int32
	var aw7, aw8, aw9, axa, axb, Bj, axc, axd, bw3, bw4, axe, axf, dR, axg, axh, bw5 int32
	var bw6, bw7, bw8, axi, bw9, axj, mU, bxa, axk, bxb, bxc, axl, axm, axn, axo, bxd int32
	var mV, az, Bk, axp, bxe, Bl, axq, bxf, Bm, axr, bxg, bxh, Bn, axs, bxi, Bo int32
	var axt, bxj, axu, axv, bxk, bxl, Bp, axw, bxm, Bq, axx, bxn, axy, Br, axz, bxo int32
	var bxp, bxq, axA, axB, axC, mW, mX, bxr, axD, f0, axE, bxs, mY, cq, mZ, bxt int32
	var cr, axF, iB, axG, axH, axI, bxu, f1, bxv, axJ, bxw, axK, axL, axM, axN, m0 int32
	var axO, axP, Bs, axQ, axR, axS, axT, Bt, axU, bxx, bxy, axV, axW, dS, axX, axY int32
	var bxz, bxA, bxB, bxC, axZ, bxD, ax0, m1, bxE, ax1, bxF, bxG, ax2, ax3, ax4, ax5 int32
	var bxH, m2, aA, Bu, ax6, bxI, Bv, ax7, bxJ, Bw, ax8, bxK, bxL, Bx, ax9, bxM int32
	var By, aya, bxN, ayb, ayc, bxO, bxP, Bz, ayd, bxQ, BA, aye, bxR, ayf, BB, ayg int32
	var bxS, bxT, bxU, ayh, ayi, ayj, ayk, BC, bxV, m3, BD, iC, bxW, bxX, BE, bxY int32
	var ayl, aym, bxZ, ayn, ayo, ayp, bx0, bx1, BF, m4, ayq, bx2, bx3, m5, bx4, ayr int32
	var ays, dT, ayt, ayu, bx5, bx6, bx7, bx8, ayv, bx9, ayw, m6, bya, ayx, byb, byc int32
	var ayy, ayz, ayA, ayB, byd, m7, aB, BG, ayC, bye, BH, ayD, byf, BI, ayE, byg int32
	var byh, BJ, ayF, byi, BK, ayG, byj, ayH, ayI, byk, byl, BL, ayJ, bym, BM, ayK int32
	var byn, ayL, BN, ayM, byo, byp, byq, ayN, ayO, ayP, cs, bm, iD, byr, ayQ, ayR int32
	var bys, m8, ayS, iE, ayT, ayU, ayV, byt, f2, byu, ayW, ayX, byv, ayY, ayZ, ay0 int32
	var ay1, m9, ay2, ay3, BO, ay4, ay5, ay6, ay7, ay8, BP, ay9, aza, byw, byx, azb int32
	var azc, dU, azd, aze, byy, byz, byA, byB, azf, byC, azg, na, byD, azh, byE, byF int32
	var azi, azj, azk, azl, byG, nb, aC, BQ, azm, byH, BR, azn, byI, BS, azo, byJ int32
	var byK, BT, azp, byL, BU, azq, byM, azr, azs, byN, byO, BV, azt, byP, BW, azu int32
	var byQ, azv, BX, azw, byR, byS, byT, azx, azy, azz, azA, BY, byU, nc, BZ, iF int32
	var byV, byW, B0, byX, azB, azC, byY, azD, azE, azF, byZ, nd, by0, azG, azH, dV int32
	var azI, azJ, by1, by2, by3, by4, azK, by5, azL, ne, by6, azM, by7, by8, azN, azO int32
	var azP, azQ, by9, nf, aD, B1, azR, bza, B2, azS, bzb, B3, azT, bzc, bzd, B4 int32
	var azU, bze, B5, azV, bzf, azW, azX, bzg, bzh, B6, azY, bzi, B7, azZ, bzj, az0 int32
	var B8, az1, bzk, bzl, bzm, az2, az3, az4, bzn, B9, ng, az5, bzo, bzp, az6, nh int32
	var bzq, az7, az8, dW, az9, aAa, bzr, bzs, bzt, bzu, aAb, bzv, aAc, ni, bzw, aAd int32
	var bzx, bzy, aAe, aAf, aAg, aAh, bzz, nj, aE, Ca, aAi, bzA, Cb, aAj, bzB, Cc int32
	var aAk, bzC, bzD, Cd, aAl, bzE, Ce, aAm, bzF, aAn, aAo, bzG, bzH, Cf, aAp, bzI int32
	var Cg, aAq, bzJ, aAr, Ch, aAs, bzK, bzL, bzM, aAt, aAu, aAv, bR, Ci, aAw, bzN int32
	var bzO, aAx, aAy, bzP, aAz, aAA, aAB, Cj, aAC, aAD, bzQ, bzR, aAE, aAF, dX, aAG int32
	var aAH, bzS, bzT, bzU, bzV, aAI, bzW, aAJ, nk, bzX, aAK, bzY, bzZ, aAL, aAM, aAN int32
	var aAO, bz0, nl, aF, Ck, aAP, bz1, Cl, aAQ, bz2, Cm, aAR, bz3, bz4, Cn, aAS int32
	var bz5, Co, aAT, bz6, aAU, aAV, bz7, bz8, Cp, aAW, bz9, Cq, aAX, bAa, aAY, Cr int32
	var aAZ, bAb, bAc, bAd, aA0, aA1, aA2, f3, bS, aA3, bAe, bAf, aA4, aA5, bAg, aA6 int32
	var aA7, aA8, aA9, Cs, aBa, bAh, bAi, aBb, aBc, dY, aBd, aBe, bAj, bAk, bAl, bAm int32
	var aBf, bAn, aBg, nm, bAo, aBh, bAp, bAq, aBi, aBj, aBk, aBl, bAr, nn, aG, Ct int32
	var aBm, bAs, Cu, aBn, bAt, Cv, aBo, bAu, bAv, Cw, aBp, bAw, Cx, aBq, bAx, aBr int32
	var aBs, bAy, bAz, Cy, aBt, bAA, Cz, aBu, bAB, aBv, CA, aBw, bAC, bAD, bAE, aBx int32
	var aBy, aBz, bT, aBA, bAF, bAG, aBB, aBC, bAH, aBD, aBE, aBF, CB, aBG, aBH, bAI int32
	var bAJ, aBI, aBJ, dZ, aBK, aBL, bAK, bAL, bAM, bAN, aBM, bAO, aBN, no, bAP, aBO int32
	var bAQ, bAR, aBP, aBQ, aBR, aBS, bAS, np, aH, CC, aBT, bAT, CD, aBU, bAU, CE int32
	var aBV, bAV, bAW, CF, aBW, bAX, CG, aBX, bAY, aBY, aBZ, bAZ, bA0, CH, aB0, bA1 int32
	var CI, aB1, bA2, aB2, CJ, aB3, bA3, bA4, bA5, aB4, aB5, aB6, bU, CK, aB7, iG int32
	var aB8, aB9, aCa, bA6, f4, bA7, aCb, aCc, bA8, aCd, aCe, aCf, aCg, nq, aCh, aCi int32
	var CL, aCj, aCk, aCl, aCm, aCn, CM, aCo, aCp, bA9, bBa, aCq, aCr, d0, aCs, aCt int32
	var bBb, bBc, bBd, bBe, aCu, bBf, aCv, nr, bBg, aCw, bBh, bBi, aCx, aCy, aCz, aCA int32
	var bBj, ns, aI, CN, aCB, bBk, CO, aCC, bBl, CP, aCD, bBm, bBn, CQ, aCE, bBo int32
	var CR, aCF, bBp, aCG, aCH, bBq, bBr, CS, aCI, bBs, CT, aCJ, bBt, aCK, CU, aCL int32
	var bBu, bBv, bBw, aCM, aCN, aCO, aCP, CV, bBx, nt, CW, iH, bBy, bBz, CX, bBA int32
	var aCQ, aCR, bBB, aCS, aCT, aCU, bBC, bBD, CY, nu, aCV, bBE, bBF, nv, bBG, aCW int32
	var aCX, d1, aCY, aCZ, bBH, bBI, bBJ, bBK, aC0, bBL, aC1, nw, bBM, aC2, bBN, bBO int32
	var aC3, aC4, aC5, aC6, bBP, nx, aJ, CZ, aC7, bBQ, C0, aC8, bBR, C1, aC9, bBS int32
	var bBT, C2, aDa, bBU, C3, aDb, bBV, aDc, aDd, bBW, bBX, C4, aDe, bBY, C5, aDf int32
	var bBZ, aDg, C6, aDh, bB0, bB1, bB2, aDi, aDj, aDk, ny, bB3, bB4, bB5, bB6, iI int32
	var C7, bB7, d2, f5, bB8, bB9, C8, aDl, C9, aDm, aDn, aDo, aDp, Da, aDq, aDr int32
	var aDs, aDt, aDu, aDv, aDw, aDx, aDy, Db, f6, aDz, aDA, aDB, aDC, aDD, aDE, aDF int32
	var aDG, aDH, aDI, aDJ, aDK, iJ, Dc, aDL, aDM, bCa, aDN, bCb, aDO, aDP, Dd, aDQ int32
	var f7, De, aDR, bCc, aDS, Df, aDT, bCd, aDU, Dg, aDV, f8, aDW, aDX, bCe, aDY int32
	var aDZ, aD0, aD1, bCf, ct, bV, Dh, aD2, bCg, bCh, aD3, aD4, bCi, aD5, aD6, aD7 int32
	var Di, aD8, aD9, bCj, bCk, aEa, aEb, d3, aEc, aEd, bCl, bCm, bCn, bCo, aEe, bCp int32
	var aEf, nz, bCq, aEg, bCr, bCs, aEh, aEi, aEj, aEk, bCt, nA, aK, Dj, aEl, bCu int32
	var Dk, aEm, bCv, Dl, aEn, bCw, bCx, Dm, aEo, bCy, Dn, aEp, bCz, aEq, aEr, bCA int32
	var bCB, Do, aEs, bCC, Dp, aEt, bCD, aEu, Dq, aEv, bCE, bCF, bCG, aEw, aEx, aEy int32
	var bCH, nB, bW, Dr, aEz, bCI, bCJ, aEA, aEB, bCK, aEC, aED, aEE, Ds, aEF, aEG int32
	var bCL, bCM, aEH, aEI, d4, aEJ, aEK, bCN, bCO, bCP, bCQ, aEL, bCR, aEM, nC, bCS int32
	var aEN, bCT, bCU, aEO, aEP, aEQ, aER, bCV, nD, aL, Dt, aES, bCW, Du, aET, bCX int32
	var Dv, aEU, bCY, bCZ, Dw, aEV, bC0, Dx, aEW, bC1, aEX, aEY, bC2, bC3, Dy, aEZ int32
	var bC4, Dz, aE0, bC5, aE1, DA, aE2, bC6, bC7, bC8, aE3, aE4, aE5, bX, aE6, bC9 int32
	var bDa, aE7, aE8, bDb, aE9, aFa, aFb, DB, aFc, aFd, aFe, DC, aFf, aFg, bDc, bDd int32
	var aFh, aFi, d5, aFj, aFk, bDe, bDf, bDg, bDh, aFl, bDi, aFm, nE, bDj, aFn, bDk int32
	var bDl, aFo, aFp, aFq, aFr, bDm, nF, aM, DD, aFs, bDn, DE, aFt, bDo, DF, aFu int32
	var bDp, bDq, DG, aFv, bDr, DH, aFw, bDs, aFx, aFy, bDt, bDu, DI, aFz, bDv, DJ int32
	var aFA, bDw, aFB, DK, aFC, bDx, bDy, bDz, aFD, aFE, aFF, bDA, bY, aFG, bDB, bDC int32
	var aFH, aFI, bDD, aFJ, aFK, aFL, DL, aFM, aFN, aFO, DM, aFP, aFQ, bDE, bDF, aFR int32
	var aFS, d6, aFT, aFU, bDG, bDH, bDI, bDJ, aFV, bDK, aFW, nG, bDL, aFX, bDM, bDN int32
	var aFY, aFZ, aF0, aF1, bDO, nH, aN, DN, aF2, bDP, DO, aF3, bDQ, DP, aF4, bDR int32
	var bDS, DQ, aF5, bDT, DR, aF6, bDU, aF7, aF8, bDV, bDW, DS, aF9, bDX, DT, aGa int32
	var bDY, aGb, DU, aGc, bDZ, bD0, bD1, aGd, aGe, aGf, bZ, aGg, bD2, bD3, aGh, aGi int32
	var bD4, aGj, aGk, aGl, DV, aGm, aGn, aGo, DW, aGp, aGq, bD5, bD6, aGr, aGs, d7 int32
	var aGt, aGu, bD7, bD8, bD9, bEa, aGv, bEb, aGw, nI, bEc, aGx, bEd, bEe, aGy, aGz int32
	var aGA, aGB, bEf, nJ, aO, DX, aGC, bEg, DY, aGD, bEh, DZ, aGE, bEi, bEj, D0 int32
	var aGF, bEk, D1, aGG, bEl, aGH, aGI, bEm, bEn, D2, aGJ, bEo, D3, aGK, bEp, aGL int32
	var D4, aGM, bEq, bEr, bEs, aGN, aGO, aGP, b0, aGQ, D5, aGR, aGS, iK, aGT, aGU int32
	var aGV, bEt, f9, bEu, aGW, aGX, bEv, aGY, aGZ, aG0, aG1, nK, aG2, aG3, D6, aG4 int32
	var aG5, aG6, aG7, aG8, D7, aG9, aHa, bEw, bEx, aHb, aHc, d8, aHd, aHe, bEy, bEz int32
	var bEA, bEB, aHf, bEC, aHg, nL, bED, aHh, bEE, bEF, aHi, aHj, aHk, aHl, bEG, nM int32
	var aP, D8, aHm, bEH, D9, aHn, bEI, Ea, aHo, bEJ, bEK, Eb, aHp, bEL, Ec, aHq int32
	var bEM, aHr, aHs, bEN, bEO, Ed, aHt, bEP, Ee, aHu, bEQ, aHv, Ef, aHw, bER, bES int32
	var bET, aHx, aHy, aHz, d9, aHA, aHB, bEU, bEV, aHC, aHD, ea, aHE, aHF, bEW, bEX int32
	var bEY, bEZ, aHG, bE0, aHH, nN, bE1, aHI, bE2, bE3, aHJ, aHK, aHL, aHM, bE4, nO int32
	var aQ, Eg, aHN, bE5, Eh, aHO, bE6, Ei, aHP, bE7, bE8, Ej, aHQ, bE9, Ek, aHR int32
	var bFa, aHS, aHT, bFb, bFc, El, aHU, bFd, Em, aHV, bFe, aHW, En, aHX, bFf, bFg int32
	var bFh, aHY, aHZ, aH0, b1, Eo, aH1, iL, aH2, aH3, aH4, bFi, ga, bFj, aH5, aH6 int32
	var bFk, aH7, aH8, aH9, aIa, nP, aIb, aIc, Ep, aId, aIe, aIf, aIg, aIh, Eq, aIi int32
	var aIj, bFl, bFm, aIk, aIl, eb, aIm, aIn, bFn, bFo, bFp, bFq, aIo, bFr, aIp, nQ int32
	var bFs, aIq, bFt, bFu, aIr, aIs, aIt, aIu, bFv, nR, aR, Er, aIv, bFw, Es, aIw int32
	var bFx, Et, aIx, bFy, bFz, Eu, aIy, bFA, Ev, aIz, bFB, aIA, aIB, bFC, bFD, Ew int32
	var aIC, bFE, Ex, aID, bFF, aIE, Ey, aIF, bFG, bFH, bFI, aIG, aIH, aII, aIJ, Ez int32
	var bFJ, nS, EA, iM, bFK, bFL, EB, bFM, aIK, aIL, bFN, aIM, aIN, aIO, bFO, nT int32
	var bFP, aIP, aIQ, ec, aIR, aIS, bFQ, bFR, bFS, bFT, aIT, bFU, aIU, nU, bFV, aIV int32
	var bFW, bFX, aIW, aIX, aIY, aIZ, bFY, nV, aS, EC, aI0, bFZ, ED, aI1, bF0, EE int32
	var aI2, bF1, bF2, EF, aI3, bF3, EG, aI4, bF4, aI5, aI6, bF5, bF6, EH, aI7, bF7 int32
	var EI, aI8, bF8, aI9, EJ, aJa, bF9, bGa, bGb, aJb, aJc, aJd, bGc, EK, nW, aJe int32
	var bGd, bGe, aJf, nX, bGf, aJg, aJh, ed, aJi, aJj, bGg, bGh, bGi, bGj, aJk, bGk int32
	var aJl, nY, bGl, aJm, bGm, bGn, aJn, aJo, aJp, aJq, bGo, nZ, aT, EL, aJr, bGp int32
	var EM, aJs, bGq, EN, aJt, bGr, bGs, EO, aJu, bGt, EP, aJv, bGu, aJw, aJx, bGv int32
	var bGw, EQ, aJy, bGx, ER, aJz, bGy, aJA, ES, aJB, bGz, bGA, bGB, aJC, aJD, aJE int32
	var b2, bGC, aJF, aJG, ET, aJH, iN, aJI, aJJ, aJK, bGD, gb, bGE, aJL, aJM, bGF int32
	var aJN, aJO, aJP, aJQ, n0, aJR, aJS, EU, aJT, aJU, aJV, aJW, aJX, EV, aJY, aJZ int32
	var bGG, bGH, aJ0, aJ1, ee, aJ2, aJ3, bGI, bGJ, bGK, bGL, aJ4, bGM, aJ5, n1, bGN int32
	var aJ6, bGO, bGP, aJ7, aJ8, aJ9, aKa, bGQ, n2, aU, EW, aKb, bGR, EX, aKc, bGS int32
	var EY, aKd, bGT, bGU, EZ, aKe, bGV, E0, aKf, bGW, aKg, aKh, bGX, bGY, E1, aKi int32
	var bGZ, E2, aKj, bG0, aKk, E3, aKl, bG1, bG2, bG3, aKm, aKn, aKo, aKp, E4, bG4 int32
	var n3, E5, iO, bG5, bG6, E6, bG7, aKq, aKr, bG8, aKs, aKt, aKu, bG9, n4, bHa int32
	var aKv, aKw, ef, aKx, aKy, bHb, bHc, bHd, bHe, aKz, bHf, aKA, n5, bHg, aKB, bHh int32
	var bHi, aKC, aKD, aKE, aKF, bHj, n6, aV, E7, aKG, bHk, E8, aKH, bHl, E9, aKI int32
	var bHm, bHn, Fa, aKJ, bHo, Fb, aKK, bHp, aKL, aKM, bHq, bHr, Fc, aKN, bHs, Fd int32
	var aKO, bHt, aKP, Fe, aKQ, bHu, bHv, bHw, aKR, aKS, aKT, bHx, Ff, n7, aKU, bHy int32
	var bHz, aKV, n8, bHA, aKW, aKX, eg, aKY, aKZ, bHB, bHC, bHD, bHE, aK0, bHF, aK1 int32
	var n9, bHG, aK2, bHH, bHI, aK3, aK4, aK5, aK6, bHJ, oa, aW, Fg, aK7, bHK, Fh int32
	var aK8, bHL, Fi, aK9, bHM, bHN, Fj, aLa, bHO, Fk, aLb, bHP, aLc, aLd, bHQ, bHR int32
	var Fl, aLe, bHS, Fm, aLf, bHT, aLg, Fn, aLh, bHU, bHV, bHW, aLi, aLj, aLk, b3 int32
	var bHX, aLl, aLm, Fo, aLn, iP, aLo, aLp, aLq, bHY, gc, bHZ, aLr, aLs, bH0, aLt int32
	var aLu, aLv, aLw, ob, aLx, aLy, Fp, aLz, aLA, aLB, aLC, aLD, Fq, aLE, aLF, bH1 int32
	var bH2, aLG, aLH, eh, aLI, aLJ, bH3, bH4, bH5, bH6, aLK, bH7, aLL, oc, bH8, aLM int32
	var bH9, bIa, aLN, aLO, aLP, aLQ, bIb, od, aX, Fr, aLR, bIc, Fs, aLS, bId, Ft int32
	var aLT, bIe, bIf, Fu, aLU, bIg, Fv, aLV, bIh, aLW, aLX, bIi, bIj, Fw, aLY, bIk int32
	var Fx, aLZ, bIl, aL0, Fy, aL1, bIm, bIn, bIo, aL2, aL3, aL4, aL5, Fz, bIp, oe int32
	var FA, iQ, bIq, bIr, FB, bIs, aL6, aL7, bIt, aL8, aL9, aMa, bIu, bIv, FC, of int32
	var aMb, bIw, bIx, og, bIy, aMc, aMd, ei, aMe, aMf, bIz, bIA, bIB, bIC, aMg, bID int32
	var aMh, oh, bIE, aMi, bIF, bIG, aMj, aMk, aMl, aMm, bIH, oi, aY, FD, aMn, bII int32
	var FE, aMo, bIJ, FF, aMp, bIK, bIL, FG, aMq, bIM, FH, aMr, bIN, aMs, aMt, bIO int32
	var bIP, FI, aMu, bIQ, FJ, aMv, bIR, aMw, FK, aMx, bIS, bIT, bIU, aMy, aMz, aMA int32
	var b4, aMB, bIV, bIW, aMC, aMD, bIX, FL, aME, aMF, aMG, FM, aMH, aMI, bIY, bIZ int32
	var aMJ, aMK, ej, aML, aMM, bI0, bI1, bI2, bI3, aMN, bI4, aMO, oj, bI5, aMP, bI6 int32
	var bI7, aMQ, aMR, aMS, aMT, bI8, ok, aZ, FN, aMU, bI9, FO, aMV, bJa, FP, aMW int32
	var bJb, bJc, FQ, aMX, bJd, FR, aMY, bJe, aMZ, aM0, bJf, bJg, FS, aM1, bJh, FT int32
	var aM2, bJi, aM3, FU, aM4, bJj, bJk, bJl, aM5, aM6, aM7, b5, FV, aM8, bJm, bJn int32
	var aM9, aNa, bJo, aNb, aNc, aNd, FW, aNe, aNf, bJp, bJq, aNg, aNh, ek, aNi, aNj int32
	var bJr, bJs, bJt, bJu, aNk, bJv, aNl, ol, bJw, aNm, bJx, bJy, aNn, aNo, aNp, aNq int32
	var bJz, om, a0, FX, aNr, bJA, FY, aNs, bJB, FZ, aNt, bJC, bJD, F0, aNu, bJE int32
	var F1, aNv, bJF, aNw, aNx, bJG, bJH, F2, aNy, bJI, F3, aNz, bJJ, aNA, F4, aNB int32
	var bJK, bJL, bJM, aNC, aND, aNE, b6, aNF, bJN, bJO, aNG, aNH, bJP, aNI, aNJ, aNK int32
	var F5, aNL, aNM, aNN, F6, aNO, aNP, bJQ, bJR, aNQ, aNR, el, aNS, aNT, bJS, bJT int32
	var bJU, bJV, aNU, bJW, aNV, on, bJX, aNW, bJY, bJZ, aNX, aNY, aNZ, aN0, bJ0, oo int32
	var a1, F7, aN1, bJ1, F8, aN2, bJ2, F9, aN3, bJ3, bJ4, Ga, aN4, bJ5, Gb, aN5 int32
	var bJ6, aN6, aN7, bJ7, bJ8, Gc, aN8, bJ9, Gd, aN9, bKa, aOa, Ge, aOb, bKb, bKc int32
	var bKd, aOc, aOd, aOe, b7, aOf, aOg, Gf, aOh, iR, aOi, aOj, aOk, bKe, gd, bKf int32
	var aOl, aOm, bKg, aOn, aOo, aOp, aOq, op, aOr, aOs, Gg, aOt, aOu, aOv, aOw, aOx int32
	var Gh, aOy, aOz, bKh, bKi, aOA, aOB, em, aOC, aOD, bKj, bKk, bKl, bKm, aOE, bKn int32
	var aOF, oq, bKo, aOG, bKp, bKq, aOH, aOI, aOJ, aOK, bKr, or, a2, Gi, aOL, bKs int32
	var Gj, aOM, bKt, Gk, aON, bKu, bKv, Gl, aOO, bKw, Gm, aOP, bKx, aOQ, aOR, bKy int32
	var bKz, Gn, aOS, bKA, Go, aOT, bKB, aOU, Gp, aOV, bKC, bKD, bKE, aOW, aOX, aOY int32
	var b8, aOZ, bKF, bKG, aO0, aO1, bKH, aO2, aO3, aO4, Gq, aO5, aO6, aO7, Gr, aO8 int32
	var aO9, bKI, bKJ, aPa, aPb, en, aPc, aPd, bKK, bKL, bKM, bKN, aPe, bKO, aPf, os int32
	var bKP, aPg, bKQ, bKR, aPh, aPi, aPj, aPk, bKS, ot, a3, Gs, aPl, bKT, Gt, aPm int32
	var bKU, Gu, aPn, bKV, bKW, Gv, aPo, bKX, Gw, aPp, bKY, aPq, aPr, bKZ, bK0, Gx int32
	var aPs, bK1, Gy, aPt, bK2, aPu, Gz, aPv, bK3, bK4, bK5, aPw, aPx, aPy, bK6, bK7 int32
	var aPz, aPA, bK8, bK9, ou, bLa, aPB, GA, b9, aPC, iS, aPD, aPE, aPF, bLb, ge int32
	var bLc, aPG, aPH, bLd, aPI, aPJ, aPK, aPL, ov, aPM, aPN, GB, aPO, aPP, aPQ, aPR int32
	var aPS, GC, aPT, aPU, bLe, bLf, aPV, aPW, eo, aPX, aPY, bLg, bLh, bLi, bLj, aPZ int32
	var bLk, aP0, ow, bLl, aP1, bLm, bLn, aP2, aP3, aP4, aP5, bLo, ox, a4, GD, aP6 int32
	var bLp, GE, aP7, bLq, GF, aP8, bLr, bLs, GG, aP9, bLt, GH, aQa, bLu, aQb, aQc int32
	var bLv, bLw, GI, aQd, bLx, GJ, aQe, bLy, aQf, GK, aQg, bLz, bLA, bLB, aQh, aQi int32
	var aQj, oy, oz, bLC, aQk, oA, aQl, bLD, aQm, aQn, bLE, oB, bLF, aQo, aQp, ep int32
	var aQq, aQr, bLG, bLH, bLI, bLJ, aQs, bLK, aQt, oC, bLL, aQu, bLM, bLN, aQv, aQw int32
	var aQx, aQy, bLO, oD, a5, GL, aQz, bLP, GM, aQA, bLQ, GN, aQB, bLR, bLS, GO int32
	var aQC, bLT, GP, aQD, bLU, aQE, aQF, bLV, bLW, GQ, aQG, bLX, GR, aQH, bLY, aQI int32
	var GS, aQJ, bLZ, bL0, bL1, aQK, aQL, aQM, oE, aQN, bL2, bL3, aQO, oF, bL4, aQP int32
	var aQQ, eq, aQR, aQS, bL5, bL6, bL7, bL8, aQT, bL9, aQU, oG, bMa, aQV, bMb, bMc int32
	var aQW, aQX, aQY, aQZ, bMd, oH, a6, GT, aQ0, bMe, GU, aQ1, bMf, GV, aQ2, bMg int32
	var bMh, GW, aQ3, bMi, GX, aQ4, bMj, aQ5, aQ6, bMk, bMl, GY, aQ7, bMm, GZ, aQ8 int32
	var bMn, aQ9, G1, aRa, bMo, bMp, bMq, aRb, aRc, aRd, ca, aRe, bMr, bMs, aRf, aRg int32
	var bMt, aRh, aRi, aRj, G2, aRk, aRl, aRm, G3, aRn, aRo, bMu, bMv, aRp, aRq, er int32
	var aRr, aRs, bMw, bMx, bMy, bMz, aRt, bMA, aRu, oI, bMB, aRv, bMC, bMD, aRw, aRx int32
	var aRy, aRz, bME, oJ, a7, G4, aRA, bMF, G5, aRB, bMG, G6, aRC, bMH, bMI, G7 int32
	var aRD, bMJ, G8, aRE, bMK, aRF, aRG, bML, bMM, G9, aRH, bMN, Ha, aRI, bMO, aRJ int32
	var Hb, aRK, bMP, bMQ, bMR, aRL, aRM, aRN, bMS, bMT, bMU, bMV, aRO, es, aRP, bMW int32
	var bMX, Hc, Hd, bMY, aRQ, He, aRR, oK, oL, bMZ, aRS, bM0, bM1, aRT, Hf, aRU int32
	var Hg, oM, Hh, aRV, oN, aRW, bM2, bM3, oO, bM4, aRX, aRY, et, aRZ, aR0, bM5 int32
	var bM6, bM7, bM8, aR1, bM9, aR2, oP, bNa, aR3, bNb, bNc, aR4, aR5, aR6, aR7, bNd int32
	var oQ, a8, Hi, aR8, bNe, Hj, aR9, bNf, Hk, aSa, bNg, bNh, Hl, aSb, bNi, Hm int32
	var aSc, bNj, aSd, aSe, bNk, bNl, Hn, aSf, bNm, Ho, aSg, bNn, aSh, Hp, aSi, bNo int32
	var bNp, bNq, aSj, aSk, aSl, cb, aSm, bNr, bNs, aSn, aSo, bNt, aSp, aSq, aSr, Hq int32
	var aSs, aSt, aSu, Hr, aSv, aSw, bNu, bNv, aSx, aSy, eu, aSz, aSA, bNw, bNx, bNy int32
	var bNz, aSB, bNA, aSC, oR, bNB, aSD, bNC, bND, aSE, aSF, aSG, aSH, bNE, oS, a9 int32
	var Hs, aSI, bNF, Ht, aSJ, bNG, Hu, aSK, bNH, bNI, Hv, aSL, bNJ, Hw, aSM, bNK int32
	var aSN, aSO, bNL, bNM, Hx, aSP, bNN, Hy, aSQ, bNO, aSR, Hz, aSS, bNP, bNQ, bNR int32
	var aST, aSU, aSV, bNS, oT, bNT, oU, HA, oV, aSW, bNU, bNV, oW, bNW, aSX, aSY int32
	var ev, aSZ, aS0, bNX, bNY, bNZ, bN0, aS1, bN1, aS2, oX, bN2, aS3, bN3, bN4, aS4 int32
	var aS5, aS6, aS7, bN5, oY, ba, HB, aS8, bN6, HC, aS9, bN7, HD, aTa, bN8, bN9 int32
	var HE, aTb, bOa, HF, aTc, bOb, aTd, aTe, bOc, bOd, HG, aTf, bOe, HH, aTg, bOf int32
	var aTh, HI, aTi, bOg, bOh, bOi, aTj, aTk, aTl, oZ, aTm, bOj, bOk, bOl, HJ, HK int32
	var bOm, aTn, o0, aTo, bOn, bOo, bOp, aTp, o1, aTq, bOq, bOr, bOs, o2, bOt, HL int32
	var bOu, o3, aTr, bOv, bOw, bOx, aTs, o4, aTt, bOy, bOz, bOA, bOB, bOC, bOD, bOE int32
	var HM, bOF, o5, aTu, bOG, bOH, HN, bOI, aTv, gf, bOJ, bOK, bOL, bOM, bON, bOO int32
	var bOP, aTw, iT, aTx, aTy, bOQ, HO, aTz, bOR, bOS, cu, o6, aTA, o7, aTB, bOT int32
	var bOU, bOV, aTC, o8, aTD, bOW, bOX, bOY, aTE, HP, bOZ, o9, HQ, iU, bO0, bO1 int32
	var HR, bO2, aTF, aTG, bO3, aTH, aTI, aTJ, bO4, bO5, bO6, HS, pa, aTK, bO7, bO8 int32
	var bO9, bPa, bPb, bPc, bPd, bPe, HT, bPf, bPg, bPh, pb, bPi, aTL, bPj, HU, ew int32
	var aTM, pc, aTN, bPk, bPl, bPm, aTO, aTP, pd, pe, bPn, HV, bPo, aTQ, aTR, pf int32
	var aTS, bPp, aTT, aTU, bPq, bPr, bPs, HW, aTV, bPt, bPu, HX, HY, aTW, pg, aTX int32
	var bPv, bPw, bPx, gg, aTY, bPy, bPz, aTZ, aT0, bPA, aT1, aT2, aT3, HZ, aT4, aT5 int32
	var aT6, H0, aT7, aT8, bPB, aT9, H1, bPC, ph, H2, iV, bPD, bPE, H3, bPF, aUa int32
	var aUb, bPG, aUc, aUd, aUe, bPH, bPI, bPJ, H4, pi, aUf, bPK, bPL, bPM, gh, aUg int32
	var bPN, iW, aUh, iX, aUi, aUj, aUk, bPO, gi, bPP, aUl, aUm, bPQ, aUn, aUo, aUp int32
	var aUq, pj, aUr, aUs, H5, aUt, aUu, aUv, aUw, aUx, H6, aUy, aUz, bPR, gj, bPS int32
	var bPT, bPU, bPV, bPW, bPX, pk, H7, bPY, aUA, bPZ, aUB, aUC, aUD, aUE, bP0, cv int32
	var bP1, aUF, aUG, aUH, aUI, pl, aUJ, aUK, bP2, aUL, bP3, aUM, pm, aUN, iY, aUO int32
	var aUP, aUQ, bP4, gk, bP5, aUR, aUS, bP6, aUT, aUU, aUV, aUW, pn, aUX, aUY, H8 int32
	var aUZ, aU0, aU1, aU2, aU3, H9, aU4, aU5, bP7, po, aU6, aU7, aU8, gl, aU9, Ia int32
	var aVa, iZ, aVb, aVc, aVd, bP8, gm, bP9, aVe, aVf, bQa, aVg, aVh, aVi, aVj, pp int32
	var aVk, aVl, Ib, aVm, aVn, aVo, aVp, aVq, Ic, aVr, aVs, bQb, gn, bQc, i0, aVt int32
	var aVu, aVv, bQd, gp, bQe, aVw, aVx, bQf, aVy, aVz, aVA, aVB, pq, aVC, aVD, Id int32
	var aVE, aVF, aVG, aVH, aVI, Ie, aVJ, aVK, bQg, gq, aVL, i1, aVM, aVN, aVO, bQh int32
	var gr, bQi, aVP, aVQ, bQj, aVR, aVS, aVT, aVU, pr, aVV, aVW, If, aVX, aVY, aVZ int32
	var aV0, aV1, Ig, aV2, aV3, bQk, aV4, Ih, bQl, ps, Ii, i2, bQm, bQn, Ij, bQo int32
	var aV5, aV6, bQp, aV7, aV8, aV9, bQq, bQr, bQs, Ik, pt, aWa, bQt, bQu, bQv, gs int32
	var aWb, aWc, aWd, i3, aWe, aWf, aWg, bQw, gt, bQx, aWh, aWi, bQy, aWj, aWk, aWl int32
	var aWm, pu, aWn, aWo, Il, aWp, aWq, aWr, aWs, aWt, Im, aWu, aWv, bQz, aWw, In int32
	var bQA, pv, Io, i4, bQB, bQC, Ip, bQD, aWx, aWy, bQE, aWz, aWA, aWB, bQF, bQG int32
	var Iq, pw, aWC, bQH, bQI, bQJ, gu, bQK, Ir, aWD, i5, aWE, aWF, aWG, bQL, gv int32
	var bQM, aWH, aWI, bQN, aWJ, aWK, aWL, aWM, px, aWN, aWO, Is, aWP, aWQ, aWR, aWS int32
	var aWT, It, aWU, aWV, bQO, aWW, Iu, bQP, py, Iv, i6, bQQ, bQR, Iw, bQS, aWX int32
	var aWY, bQT, aWZ, aW0, aW1, bQU, bQV, bQW, Ix, pz, aW2, bQX, bQY, bQZ, aW3, aW4 int32
	var aW5, aW6, pA, aW7, aW8, Iy, i7, aW9, aXa, Iz, pB, IA, gw, aXb, i8, aXc int32
	var aXd, aXe, bQ0, gx, bQ1, aXf, aXg, bQ2, aXh, aXi, aXj, aXk, pC, aXl, aXm, IB int32
	var aXn, aXo, aXp, aXq, aXr, IC, aXs, aXt, bQ3, gy, aXu, aXv, bQ4, bQ5, bQ6, bQ7 int32
	var bQ8, pD, ID, bQ9, aXw, bRa, aXx, aXy, bRb, cw, pE, IE, aXz, IF, aXA, i9 int32
	var aXB, aXC, aXD, bRc, gz, bRd, aXE, aXF, bRe, aXG, aXH, aXI, aXJ, pF, aXK, aXL int32
	var IG, aXM, aXN, aXO, aXP, aXQ, IH, aXR, aXS, bRf, aXT, gA, ja, aXU, pG, II int32
	var aXV, IJ, aXW, aXX, IK, aXY, aXZ, IL, aX0, aX1, jb, aX2, IM, aX3, aX4, jc int32
	var jd, aX5, aX6, bn, IN, aX7, aX8, bRg, aX9, pH, bRh, IO, pI, bRi, pJ, aYa int32
	var bRj, aYb, aYc, bRk, bRl, gB, aYd, bRm, bRn, aYe, aYf, bRo, aYg, aYh, aYi, IP int32
	var aYj, aYk, aYl, IQ, aYm, aYn, bRp, bRq, aYo, aYp, IR, aYq, aYr, bRr, bRs, be int32
	var aYs, bRt, aYt, aYu, aYv, aYw, bRu, aYx, bRv, aYy, pK, bRw, bRx, bRy, bRz, aYz int32
	var bRA, IS, aYA, aYB, bRB, bRC, aYC, je, bRD, aYD, bRE, bRF, aYE, bRG, jf, aYF int32
	var cx, aYG, jg, gC, aYH, jh, aYI, aYJ, aYK, bRH, gD, bRI, aYL, aYM, bRJ, aYN int32
	var aYO, aYP, aYQ, pL, aYR, aYS, IT, aYT, aYU, aYV, aYW, aYX, IU, aYY, aYZ, bRK int32
	var pM, aY0, bRL, aY1, pN, aY2, bRM, aY3, aY4, bRN, bRO, aY5, bRP, bRQ, cy, aY6 int32
	var bRR, bRS, aY7, bRT, pO, aY8, aY9, bRU, bRV, aZa, ji, bRW, bRX, bRY, bRZ, ex int32
	var aZb, ey, IV, aZc, jj, aZd, aZe, aZf, bR0, gE, bR1, aZg, aZh, bR2, aZi, aZj int32
	var aZk, aZl, pP, aZm, aZn, IW, aZo, aZp, aZq, aZr, aZs, IX, aZt, aZu, bR3, pQ int32
	var aZv, bR4, aZw, pR, aZx, bR5, aZy, aZz, bR6, bR7, gF, bR8, IY, aZA, pS, aZB int32
	var aZC, aZD, bR9, gG, bSa, aZE, aZF, bSb, aZG, aZH, aZI, aZJ, pT, aZK, aZL, IZ int32
	var aZM, aZN, aZO, aZP, aZQ, I0, aZR, aZS, bSc, gH, bSd, bSe, I1, aZT, pU, aZU int32
	var aZV, aZW, bSf, gI, bSg, aZX, aZY, bSh, aZZ, aZ0, aZ1, aZ2, pV, aZ3, aZ4, I2 int32
	var aZ5, aZ6, aZ7, aZ8, aZ9, I3, a0a, a0b, bSi, bSj, gJ, bSk, bSl, I4, a0c, pW int32
	var a0d, a0e, a0f, bSm, gK, bSn, a0g, a0h, bSo, a0i, a0j, a0k, a0l, pX, a0m, a0n int32
	var I5, a0o, a0p, a0q, a0r, a0s, I6, a0t, a0u, bSp, bSq, bSr, a0v, a0w, bSs, bSt int32
	var ez, I7, jk, pY, gL, bSu, bSv, gM, bSw, I8, a0x, bSx, a0y, I9, a0z, pZ int32
	var p0, bSy, a0A, bSz, bSA, a0B, Ja, a0C, Jb, p1, a0D, a0E, bSB, bSC, a0F, Jc int32
	var bSD, bSE, bSF, bSG, bSH, p2, bSI, bSJ, a0G, bSK, a0H, bSL, Jd, p3, bSM, bSN int32
	var jl, Je, gN, a0I, jm, a0J, a0K, a0L, bSO, gO, bSP, a0M, a0N, bSQ, a0O, a0P int32
	var a0Q, a0R, p4, a0S, a0T, Jf, a0U, a0V, a0W, a0X, a0Y, Jg, a0Z, a00, p5, a01 int32
	var bSR, bSS, a02, a03, p6, a04, bST, a05, bSU, bSV, bSW, cz, a06, bSX, bSY, a07 int32
	var a08, bSZ, a09, a1a, a1b, Jh, a1c, a1d, a1e, Ji, a1f, a1g, bS0, a1h, Jj, p7 int32
	var a1i, a1j, bS1, bS2, bS3, gP, a1k, bS4, bS5, a1l, a1m, bS6, Jk, a1n, a1o, a1p int32
	var Jl, a1q, a1r, bS7, Jm, bS8, gQ, a1s, bS9, bTa, a1t, a1u, bTb, Jn, a1v, a1w int32
	var a1x, Jo, a1y, a1z, bTc, a1A, bTd, gR, a1B, jn, a1C, a1D, a1E, bTe, gS, bTf int32
	var a1F, a1G, bTg, a1H, a1I, a1J, a1K, p8, a1L, a1M, Jp, a1N, a1O, a1P, a1Q, a1R int32
	var Jq, a1S, a1T, bTh, p9, a1U, bTi, a1V, qa, a1W, bTj, a1X, a1Y, bTk, bTl, gT int32
	var a1Z, bTm, bTn, a10, a11, bTo, a12, a13, a14, Jr, a15, a16, a17, Js, a18, a19 int32
	var bTp, gU, a2a, bTq, bTr, a2b, a2c, bTs, a2d, a2e, a2f, Jt, a2g, a2h, a2i, Ju int32
	var a2j, a2k, bTt, gV, a2l, bTu, bTv, a2m, a2n, bTw, a2o, a2p, a2q, Jv, a2r, a2s int32
	var a2t, Jw, a2u, a2v, bTx, gW, a2w, bTy, bTz, a2x, a2y, bTA, a2z, a2A, a2B, Jx int32
	var a2C, a2D, a2E, Jy, a2F, a2G, bTB, gX, a2H, a2I, a2J, a2K, Jz, qb, a2L, bTC int32
	var bTD, a2M, a2N, bTE, a2O, a2P, a2Q, a2R, a2S, a2T, a2U, JA, a2V, a2W, bTF, gY int32
	var a2X, bTG, bTH, a2Y, a2Z, bTI, a20, a21, a22, JB, a23, a24, a25, JC, a26, a27 int32
	var bTJ, bTK, a28, bTL, a29, a3a, a3b, jo, a3c, gZ, a3d, jp, a3e, a3f, a3g, bTM int32
	var g0, bTN, a3h, a3i, bTO, a3j, a3k, a3l, a3m, qc, a3n, a3o, JD, a3p, a3q, a3r int32
	var a3s, a3t, JE, a3u, a3v, bTP, qd, qe, bTQ, a3w, qf, a3x, bTR, a3y, a3z, bTS int32
	var bTT, qg, a3A, bTU, bTV, bTW, g1, a3B, jq, a3C, a3D, a3E, bTX, g2, bTY, a3F int32
	var a3G, bTZ, a3H, a3I, a3J, a3K, qh, a3L, a3M, JF, a3N, a3O, a3P, a3Q, a3R, JG int32
	var a3S, a3T, bT0, qi, qj, bT1, a3U, qk, a3V, bT2, a3W, a3X, bT3, bT4, ql, a3Y int32
	var bT5, bT6, bT7, g3, a3Z, bT8, bT9, a30, a31, bUa, a32, a33, a34, JH, a35, a36 int32
	var a37, JI, a38, a39, bUb, g4, a4a, bUc, bUd, a4b, a4c, bUe, a4d, a4e, a4f, JJ int32
	var a4g, a4h, a4i, JK, a4j, a4k, bUf, g5, a4l, bUg, bUh, a4m, a4n, bUi, a4o, a4p int32
	var a4q, JL, a4r, a4s, a4t, JM, a4u, a4v, bUj, g6, a4w, bUk, bUl, a4x, a4y, bUm int32
	var a4z, a4A, a4B, JN, a4C, a4D, a4E, JO, a4F, a4G, bUn, cA, a4H, bUo, bUp, a4I int32
	var a4J, bUq, a4K, a4L, a4M, JP, a4N, a4O, a4P, JQ, a4Q, a4R, bUr, a4S, JR, qm int32
	var a4T, a4U, bUs, bUt, bUu, bUv, a4V, JS, bUw, g7, a4W, a4X, qn, a4Y, a4Z, bUx int32
	var a40, jr, bUy, a41, a42, bUz, a43, a44, a45, a46, a47, a48, qo, a49, a5a, JT int32
	var a5b, a5c, a5d, a5e, a5f, JU, a5g, a5h, bUA, g8, a5i, bUB, bUC, a5j, a5k, bUD int32
	var a5l, a5m, a5n, JV, a5o, a5p, a5q, JW, a5r, a5s, bUE, g9, a5t, bUF, bUG, a5u int32
	var a5v, bUH, JX, a5w, a5x, a5y, JY, a5z, a5A, bUI, ha, a5B, bUJ, bUK, a5C, a5D int32
	var bUL, a5E, a5F, a5G, JZ, a5H, a5I, a5J, J0, a5K, a5L, bUM, hb, bUN, bUO, js int32
	var a5M, bUP, bUQ, a5N, a5O, bUR, a5P, a5Q, a5R, J1, a5S, a5T, bUS, J2, a5U, a5V int32
	var bUT, jt, bo, bUU, a5W, hc, J3, bUV, bUW, a5X, a5Y, a5Z, qp, a50, cc, a51 int32
	var a52, ju, a53, a54, bUX, a55, hd, bUY, a56, a57, bUZ, a58, a59, a6a, a6b, qq int32
	var a6c, a6d, J4, a6e, a6f, a6g, a6h, a6i, J5, a6j, a6k, bU0, a6l, J6, bU1, qr int32
	var J7, jv, bU2, bU3, J8, bU4, a6m, a6n, bU5, a6o, a6p, a6q, bU6, bU7, J9, qs int32
	var a6r, bU8, bU9, bVa, he, bVb, cd, bVc, a6s, a6t, a6u, qt, Ka, bVd, Kb, a6v int32
	var qu, a6w, a6x, hf, a6y, a6z, Kc, a6A, a6B, a6C, Kd, Ke, a6D, Kf, a6E, Kg int32
	var a6F, hg, bVe, bVf, bVg, a6G, a6H, bVh, jw, hh, a6I, jx, a6J, a6K, a6L, bVi int32
	var hi, bVj, a6M, a6N, bVk, a6O, a6P, a6Q, a6R, qv, a6S, a6T, Kh, a6U, a6V, a6W int32
	var a6X, a6Y, Ki, a6Z, a60, bVl, hj, a61, bVm, bVn, bVo, bVp, a62, cB, hk, a63 int32
	var a64, bVq, a65, a66, bVr, a67, a68, a69, Kj, a7a, a7b, bVs, Kk, Kl, a7c, a7d int32
	var bVt, Km, qw, a7e, bVu, bVv, bVw, qx, hl, a7f, jy, a7g, a7h, a7i, bVx, hm int32
	var bVy, a7j, a7k, bVz, a7l, a7m, a7n, a7o, qy, a7p, a7q, Kn, a7r, a7s, a7t, a7u int32
	var a7v, Ko, a7w, a7x, bVA, jz, hn, a7y, jA, a7z, a7A, a7B, bVB, ho, bVC, a7C int32
	var a7D, bVD, a7E, a7F, a7G, a7H, qz, a7I, a7J, Kp, a7K, a7L, a7M, a7N, a7O, Kq int32
	var a7P, a7Q, bVE, hp, a7R, a7S, a7T, jB, a7U, a7V, a7W, bVF, hq, bVG, a7X, a7Y int32
	var bVH, a7Z, a70, a71, a72, qA, a73, a74, Kr, a75, a76, a77, a78, a79, Ks, a8a int32
	var a8b, bVI, bVJ, Kt int32
	var bVK, bVL, bVM, bVN, bVO, bVP, bVQ, bVR, bVS, bVT, bVU int64
	_, _, _, _, _, _ = baT, bjJ, bkB, bsT, bMW, bSw
	qB = 0
	a8c = m.G0
	i = a8c - 112
	m.G0 = i
	a8d = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	qC = int32(uint32(a8d+31) >> 5)
	if qC == qB {
		Kt = qB
		goto b5
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	a8e = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	Ku = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Kv = l1 + 204
	hs = l0 + 12
	b = qB
a:
	a8f = *(*int32)(unsafe.Add(a, uint32(l3+b<<2)))
	if a8f == 0 {
		goto f3
	}
	Kx = 0
	qD = Kx
	qE = Kx
f4:
	Ky = *(*int32)(unsafe.Add(a, uint32(l3+qD)))
	if Ky != 0 {
		goto f5
	}
	Kz = qD + 4
	if qC<<2 != Kz {
		qD = Kz
		qE = qE - 32
		goto f4
	}
	k = -1
f6:
	KA = l3 + int32(uint32(k)>>3)&536870908
	a8g = *(*int32)(unsafe.Add(a, uint32(KA)))
	*(*int32)(unsafe.Add(a, uint32(KA))) = a8g & base.I32_rotl(int32(-2), k)
	eA = a8e + k<<5
	bb = *(*int32)(unsafe.Add(a, uint32(eA)+16))
	if bb != 0 {
		goto f7
	}
	c = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	if j2 < c {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	NS = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	NT = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	NU = NT + j2*28
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(NU)+24)))
	baT = base.B2i32(rX == 137)
	if rX == 137 {
		goto f8
	}
	NV = 0
f9:
	e = NS + j2*36 + NV
	if rX == 137 {
		goto ga
	}
	rY = 0
gb:
	g = NU + rY
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if ce == 1 {
		goto gc
	}
	if d == 0 {
		goto gd
	}
	Oz = *(*int32)(unsafe.Add(a, uint32(e)))
	if Oz < 0 {
		goto ge
	}
	ba6 = *(*int32)(unsafe.Add(a, uint32(d+Oz*24)))
	B = ba6
i:
	j3 = g + 26
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if j4 == 1 {
		cK = B
		cL = j3
		goto eD
	}
	OA = -486539265
	if d != 0 {
		goto gf
	}
	f = B
	j = OA
	bj = 0
	t = j4
	C = j3
k:
	if f&16778239 == 0 {
		goto b6
	}
	if j&16778239 == 0 {
		goto b6
	}
	sl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if sl < 0 {
		goto b7
	}
	bbk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	if bbk == 1 {
		goto gg
	}
	if d == 0 {
		goto b7
	}
	bbx = *(*int32)(unsafe.Add(a, uint32(d+sl*24)))
	bk = bbx
l:
	if bk&16778239 == 0 {
		goto b6
	}
b7:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if 29 < uint32(u) {
		goto u
	}
	if int32(1)<<(uint(u)%32)&964689920 == 0 {
		goto u
	}
	bby = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	if bby == 1 {
		goto gh
	}
	if d == 0 {
		goto u
	}
	Qu = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if Qu < 0 {
		goto u
	}
	bbL = *(*int32)(unsafe.Add(a, uint32(d+Qu*24)))
	bl = bbL
m:
	if bl&16778239 != 0 {
		goto u
	}
b6:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ch < 0 {
		goto Q
	}
	Qv = d + ch*24
	j9 = *(*int32)(unsafe.Add(a, uint32(Qv)))
	if j9&1024 != 0 {
		goto Q
	}
	Qw = h + ch<<5
	bbM = *(*int32)(unsafe.Add(a, uint32(Qw)))
	bbN = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bbM < bbN {
		goto gi
	}
	QA = 0
	if j9 == QA {
		goto Q
	}
	sD = QA
gj:
	if j9&(sD^-1) != 0 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(Qv))) = sD
	bbQ = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	QB = bbQ + ch<<5
	QC = *(*int32)(unsafe.Add(a, uint32(QB)+20))
	if QC == 0 {
		goto b8
	}
	cN = QC
gl:
	QD = *(*int32)(unsafe.Add(a, uint32(cN)+44))
	QE = l3 + int32(uint32(QD)>>3)&536870908
	bbR = *(*int32)(unsafe.Add(a, uint32(QE)))
	*(*int32)(unsafe.Add(a, uint32(QE))) = int32(int64(bbR) | int64(int32(1)<<(uint(QD)%32)))
	bbS = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if bbS < 0 {
		goto gm
	}
	bbY = *(*int32)(unsafe.Add(a, uint32(cN)+56))
	QI = bbY
gn:
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)))
	if QJ != 0 {
		cN = QJ
		goto gl
	}
b8:
	QK = *(*int32)(unsafe.Add(a, uint32(QB)+12))
	if 0 <= QK {
		goto gp
	}
Q:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ci < 0 {
		goto R
	}
	Q0 = d + ci*24
	kc = *(*int32)(unsafe.Add(a, uint32(Q0)))
	if kc&1024 != 0 {
		goto R
	}
	Q1 = h + ci<<5
	bcd = *(*int32)(unsafe.Add(a, uint32(Q1)))
	bce = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bcd < bce {
		goto gq
	}
	Q5 = 0
	if kc == Q5 {
		goto R
	}
	sN = Q5
gr:
	if kc&(sN^-1) != 0 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(Q0))) = sN
	bch = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	Q6 = bch + ci<<5
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+20))
	if Q7 == 0 {
		goto b9
	}
	cO = Q7
gt:
	Q8 = *(*int32)(unsafe.Add(a, uint32(cO)+44))
	Q9 = l3 + int32(uint32(Q8)>>3)&536870908
	bci = *(*int32)(unsafe.Add(a, uint32(Q9)))
	*(*int32)(unsafe.Add(a, uint32(Q9))) = int32(int64(bci) | int64(int32(1)<<(uint(Q8)%32)))
	bcj = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if bcj < 0 {
		goto gu
	}
	bcp = *(*int32)(unsafe.Add(a, uint32(cO)+56))
	Rd = bcp
gv:
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)))
	if Re != 0 {
		cO = Re
		goto gt
	}
b9:
	Rf = *(*int32)(unsafe.Add(a, uint32(Q6)+12))
	if 0 <= Rf {
		goto gw
	}
R:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cj < 0 {
		goto S
	}
	Rv = d + cj*24
	kf = *(*int32)(unsafe.Add(a, uint32(Rv)))
	if kf&1024 != 0 {
		goto S
	}
	Rw = h + cj<<5
	bcE = *(*int32)(unsafe.Add(a, uint32(Rw)))
	bcF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bcE < bcF {
		goto gx
	}
	RA = 0
	if kf == RA {
		goto S
	}
	sX = RA
gy:
	if kf&(sX^-1) != 0 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(Rv))) = sX
	bcI = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	RB = bcI + cj<<5
	RC = *(*int32)(unsafe.Add(a, uint32(RB)+20))
	if RC == 0 {
		goto ca
	}
	cP = RC
gA:
	RD = *(*int32)(unsafe.Add(a, uint32(cP)+44))
	RE = l3 + int32(uint32(RD)>>3)&536870908
	bcJ = *(*int32)(unsafe.Add(a, uint32(RE)))
	*(*int32)(unsafe.Add(a, uint32(RE))) = int32(int64(bcJ) | int64(int32(1)<<(uint(RD)%32)))
	bcK = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if bcK < 0 {
		goto gB
	}
	bcQ = *(*int32)(unsafe.Add(a, uint32(cP)+56))
	RI = bcQ
gC:
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)))
	if RJ != 0 {
		cP = RJ
		goto gA
	}
ca:
	RK = *(*int32)(unsafe.Add(a, uint32(RB)+12))
	if 0 <= RK {
		goto gD
	}
S:
	R0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if 29 < uint32(R0) {
		b = c
		goto a
	}
	if int32(1)<<(uint(R0)%32)&964689920 == 0 {
		b = c
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if ck < 0 {
		b = c
		goto a
	}
	R1 = d + ck*24
	ki = *(*int32)(unsafe.Add(a, uint32(R1)))
	if ki&1024 != 0 {
		b = c
		goto a
	}
	R2 = h + ck<<5
	bc5 = *(*int32)(unsafe.Add(a, uint32(R2)))
	bc6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bc5 < bc6 {
		goto gE
	}
	R6 = 0
	if ki == R6 {
		b = c
		goto a
	}
	s7 = R6
gF:
	if ki&(s7^-1) != 0 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(R1))) = s7
	bc9 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	R7 = bc9 + ck<<5
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)+20))
	if R8 == 0 {
		goto cb
	}
	cQ = R8
gH:
	R9 = *(*int32)(unsafe.Add(a, uint32(cQ)+44))
	Sa = l3 + int32(uint32(R9)>>3)&536870908
	bda = *(*int32)(unsafe.Add(a, uint32(Sa)))
	*(*int32)(unsafe.Add(a, uint32(Sa))) = int32(int64(bda) | int64(int32(1)<<(uint(R9)%32)))
	bdb = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if bdb < 0 {
		goto gI
	}
	bdh = *(*int32)(unsafe.Add(a, uint32(cQ)+56))
	Se = bdh
gJ:
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)))
	if Sf != 0 {
		cQ = Sf
		goto gH
	}
cb:
	Sg = *(*int32)(unsafe.Add(a, uint32(R7)+12))
	if 0 <= Sg {
		goto gK
	}
gL:
	b = c
	goto a
b5:
	m.G0 = i + 112
	return Kt
c:
	Kt = -1
	goto b5
gM:
	Fn9384(m, l0, l2, k)
	a = m.M
	bVJ = m.ExcPending
	if bVJ != 0 {
		goto b
	}
	goto c
f3:
	Kw = b + 1
	if Kw != qC {
		b = Kw
		goto a
	}
	Kt = 0
	goto b5
f5:
	k = base.I32_ctz(Ky) - qE
	goto f6
eE:
	goto gM
f7:
	a8h = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if a8h < 0 {
		goto gN
	}
	a8m = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	KL = *(*int32)(unsafe.Add(a, uint32(a8m)))
	KM = KL * 24
	KN = hr + KM
	a8n = int32(*(*uint8)(unsafe.Add(a, uint32(KN)+4)))
	qL = a8n & 2
	KO = -486539265
	if KL < 0 {
		jE = KO
		goto eF
	}
	KP = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if KP == 0 {
		jE = KO
		goto eF
	}
	a8o = *(*int32)(unsafe.Add(a, uint32(KP+KM)))
	jE = a8o
eF:
	y = *(*int32)(unsafe.Add(a, uint32(KN)+20))
	jF = base.B2i32(qL != 0)
	a8p = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+52)))
	if a8p != 0 {
		bg = jE
		bh = jF
		H = y
		goto n
	}
	a8q = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	qM = a8q & jE
	if qM&960 != 0 {
		goto gO
	}
	bf = qM & 1073740863
gP:
	if bf&256 == 0 {
		bg = bf
		bh = jF
		H = y
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if cC == 0 {
		bg = bf
		bh = jF
		H = y
		goto n
	}
	if cC == y {
		bg = bf
		bh = jF
		H = y
		goto n
	}
	if y != 0 {
		goto gQ
	}
	qN = cC
gR:
	qO = 0
	a8r = base.B2i32(y == qO)
	KQ = a8r | base.B2i32(qL&255 != qO)
	if y == qO {
		goto gS
	}
	if qL == 0 {
		goto gT
	}
	qP = 1
	a8s = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+16)))
	if a8s&8 == 0 {
		bg = bf
		bh = qP
		H = y
		goto n
	}
	a8t = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if a8t&1 != 0 {
		goto gU
	}
	KU = cC
gV:
	jG = *(*int32)(unsafe.Add(a, uint32(KU)+8))
	KV = base.B2i32(jG == y)
	if jG == y {
		jH = KV
		goto cc
	}
	if jG != 0 {
		KU = jG
		goto gV
	}
	jH = KV
cc:
	KW = jH
gW:
	if KW == 0 {
		bg = bf
		bh = qP
		H = y
		goto n
	}
	a8v = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bg = bf
	bh = qP
	H = a8v
n:
	eD = 0
	if k < eD {
		b = eD
		goto a
	}
	KX = bg & -268435457
	KY = bg & 1024
	if KY != 0 {
		goto gX
	}
	ht = KX
gY:
	if ht&1073741824 != 0 {
		goto gZ
	}
	KZ = ht
g0:
	K0 = *(*int32)(unsafe.Add(a, uint32(eA)))
	a8w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a8w) <= uint32(K0) {
		goto g1
	}
	hu = KZ
g2:
	a8x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a8x <= K0 {
		hv = hu
		goto eG
	}
	if hu&-2147482624 != 0 {
		goto g3
	}
	jI = hu
g4:
	K1 = jI | -2147483648
	K2 = 1073741888
	if jI&K2 == K2 {
		goto g5
	}
	qS = jI
g6:
	K3 = 1073742080
	if qS&K3 == K3 {
		goto g7
	}
	qT = qS
g8:
	a8y = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+28)))
	K4 = int32(uint32(a8y)>>2) & 3
	if K4 == 0 {
		hv = qT
		goto eG
	}
	if K4 == 2 {
		goto g9
	}
	K5 = -520093697
ha:
	hv = K5 | qT
eG:
	bi = hr + k*24
	K6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if hv != K6 {
		goto hb
	}
hc:
	if KY != 0 {
		goto hd
	}
	if H != 0 {
		goto he
	}
	ra = bh
hf:
	a9m = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	LX = 0
	LY = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+4)))
	if ra^base.B2i32(LY&2 == LX) != 0 {
		goto hg
	}
	LZ = LX
hh:
	if LZ != 0 {
		b = eD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+20)) = H
	if ra != 0 {
		goto hi
	}
	L0 = 0
hj:
	a9n = LY&253 | L0
	*(*uint8)(unsafe.Add(a, uint32(bi)+4)) = uint8(a9n)
	a9o = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	L2 = a9o + k<<5
	L7 = *(*int32)(unsafe.Add(a, uint32(L2)+20))
	if L7 == 0 {
		goto cd
	}
	cF = L7
hk:
	L8 = *(*int32)(unsafe.Add(a, uint32(cF)+44))
	L9 = l3 + int32(uint32(L8)>>3)&536870908
	a9p = *(*int32)(unsafe.Add(a, uint32(L9)))
	*(*int32)(unsafe.Add(a, uint32(L9))) = int32(int64(a9p) | int64(int32(1)<<(uint(L8)%32)))
	a9q = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if a9q < 0 {
		goto hl
	}
	a9w = *(*int32)(unsafe.Add(a, uint32(cF)+56))
	Md = a9w
hm:
	Me = *(*int32)(unsafe.Add(a, uint32(Md)))
	if Me != 0 {
		cF = Me
		goto hk
	}
cd:
	Mf = *(*int32)(unsafe.Add(a, uint32(L2)+12))
	if 0 <= Mf {
		goto hn
	}
ho:
	b = eD
	goto a
eH:
	jZ = hr + k*24
	Np = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+4)))
	bau = *(*int32)(unsafe.Add(a, uint32(jZ)+20))
	if rN == bau {
		goto hp
	}
hq:
	*(*int32)(unsafe.Add(a, uint32(jZ)+20)) = rN
	Nr = 0
	if rO != 0 {
		goto hr
	}
	Ns = Nr
hs:
	bav = Np&253 | Ns
	*(*uint8)(unsafe.Add(a, uint32(jZ)+4)) = uint8(bav)
	baw = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	Nt = baw + k<<5
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+20))
	if Nu == 0 {
		goto ce
	}
	cI = Nu
ht:
	Nv = *(*int32)(unsafe.Add(a, uint32(cI)+44))
	Nw = l3 + int32(uint32(Nv)>>3)&536870908
	bax = *(*int32)(unsafe.Add(a, uint32(Nw)))
	*(*int32)(unsafe.Add(a, uint32(Nw))) = int32(int64(bax) | int64(int32(1)<<(uint(Nv)%32)))
	bay = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if bay < 0 {
		goto hu
	}
	baE = *(*int32)(unsafe.Add(a, uint32(cI)+56))
	NA = baE
hv:
	NB = *(*int32)(unsafe.Add(a, uint32(NA)))
	if NB != 0 {
		cI = NB
		goto ht
	}
ce:
	NC = *(*int32)(unsafe.Add(a, uint32(Nt)+12))
	if 0 <= NC {
		goto hw
	}
hx:
	b = Nr
	goto a
hy:
	bat = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+16)))
	No = 0
	rN = cH
	rO = base.B2i32(bat&32 == No) & base.B2i32(hA&255 != No)
	goto eH
eI:
	Nn = 0
	rN = Nn
	rO = Nn
	goto eH
eJ:
	bad = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	rw = 0
	bp = rw
	rx = 1
	ry = rw
	rz = rw
hz:
	bae = *(*int32)(unsafe.Add(a, uint32(bad+ry<<2)))
	hz = hr + bae*24
	baf = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+1)))
	if baf&1 == 0 {
		cH = bp
		jY = rx
		hA = rz
		goto cf
	}
	if rx&1 != 0 {
		goto hA
	}
	bai = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+4)))
	M7 = 1
	rA = int32(uint32(bai)>>(uint(M7)%32))&M7 | rz
	eE = *(*int32)(unsafe.Add(a, uint32(hz)+20))
	if eE != bp {
		goto hB
	}
	Nj = bp
	Nk = rA
hC:
	cH = Nj
	jY = 0
	hA = Nk
cf:
	Nl = ry + 1
	if Nl != M4 {
		bp = cH
		rx = jY
		ry = Nl
		rz = hA
		goto hz
	}
	Nm = 0
	if M5 == Nm {
		b = Nm
		goto a
	}
	if cH != 0 {
		goto hy
	}
	goto eI
eK:
	Mv = rk & -268435457
	if rk&1024 != 0 {
		goto hD
	}
	hw = Mv
hE:
	if hw&1073741824 != 0 {
		goto hF
	}
	Mw = hw
hG:
	Mx = *(*int32)(unsafe.Add(a, uint32(eA)))
	a9L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a9L) <= uint32(Mx) {
		goto hH
	}
	hx = Mw
hI:
	a9M = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a9M <= Mx {
		hy = hx
		goto eL
	}
	if hx&-2147482624 != 0 {
		goto hJ
	}
	jP = hx
hK:
	My = jP | -2147483648
	Mz = 1073741888
	if jP&Mz == Mz {
		goto hL
	}
	rl = jP
hM:
	MA = 1073742080
	if rl&MA == MA {
		goto hN
	}
	rm = rl
hO:
	a9N = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+28)))
	MB = int32(uint32(a9N)>>2) & 3
	if MB == 0 {
		hy = rm
		goto eL
	}
	if MB == 2 {
		goto hP
	}
	MC = -520093697
hQ:
	hy = MC | rm
eL:
	MD = hr + k*24
	ME = *(*int32)(unsafe.Add(a, uint32(MD)))
	if hy != ME {
		goto hR
	}
	rv = eB
hS:
	if rv == 0 {
		goto eI
	}
	M4 = rv
	M5 = 1
	goto eJ
hT:
	rj = 0
	if k < rj {
		b = rj
		goto a
	}
	rk = rj
	goto eK
gN:
	a8i = *(*int32)(unsafe.Add(a, uint32(bb)+48))
	eB = *(*int32)(unsafe.Add(a, uint32(Ku+a8i*56)+20))
	if eB == 0 {
		goto hT
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	KB = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	jC = 0
	if eB != 1 {
		goto hU
	}
	KG = jC
	KH = jC
hV:
	KI = -486539265
	KJ = *(*int32)(unsafe.Add(a, uint32(KB+KG<<2)))
	if KJ < 0 {
		qK = KI
		goto eM
	}
	if eC == 0 {
		qK = KI
		goto eM
	}
	a8l = *(*int32)(unsafe.Add(a, uint32(eC+KJ*24)))
	qK = a8l
eM:
	KK = qK | KH
hW:
	if 0 <= k {
		rk = KK
		goto eK
	}
	M4 = eB
	M5 = 0
	goto eJ
hU:
	jD = KB
	KC = jC
	KD = jC
hX:
	qF = -486539265
	KE = *(*int32)(unsafe.Add(a, uint32(jD)))
	if KE < 0 {
		qG = qF
		goto eN
	}
	if eC == 0 {
		qG = -486539265
		goto eN
	}
	a8j = *(*int32)(unsafe.Add(a, uint32(eC+KE*24)))
	qG = a8j
eN:
	KF = *(*int32)(unsafe.Add(a, uint32(jD+4)))
	if KF < 0 {
		qH = qF
		goto eO
	}
	if eC == 0 {
		qH = qF
		goto eO
	}
	a8k = *(*int32)(unsafe.Add(a, uint32(eC+KF*24)))
	qH = a8k
eO:
	qI = qH | (qG | KD)
	qJ = KC + 2
	if eB&-2 != qJ {
		jD = jD + 8
		KC = qJ
		KD = qI
		goto hX
	}
	if eB&1 == 0 {
		KK = qI
		goto hW
	}
	KG = qJ
	KH = qI
	goto hV
gO:
	bf = qM
	goto gP
gQ:
	qN = y
	goto gR
gS:
	bg = bf
	bh = KQ
	H = qN
	goto n
gT:
	bg = bf
	bh = KQ
	H = qN
	goto n
gU:
	KR = *(*int32)(unsafe.Add(a, uint32(cC)+272))
	if KR == 0 {
		goto hY
	}
	a8u = *(*int32)(unsafe.Add(a, uint32(cC)+288))
	qQ = a8u
	qR = KR - 1
hZ:
	KS = *(*int32)(unsafe.Add(a, uint32(qQ)))
	KT = base.B2i32(KS == y)
	if KS == y {
		jH = KT
		goto cc
	}
	if qR != 0 {
		qQ = qQ + 4
		qR = qR - 1
		goto hZ
	}
	jH = KT
	goto cc
hY:
	KW = 0
	goto gW
gX:
	ht = KX | -520094722
	goto gY
gZ:
	KZ = ht | -2147483648
	goto g0
g1:
	hu = ht
	goto g2
g3:
	jI = hu | -1073741824
	goto g4
g5:
	qS = K1
	goto g6
g7:
	qT = K1
	goto g8
g9:
	K5 = -1067384704
	goto ha
hb:
	if K6&(hv^-1) != 0 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hv
	a8z = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	K7 = a8z + k<<5
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)+20))
	if K8 == 0 {
		goto cg
	}
	cD = K8
h0:
	K9 = *(*int32)(unsafe.Add(a, uint32(cD)+44))
	La = l3 + int32(uint32(K9)>>3)&536870908
	a8A = *(*int32)(unsafe.Add(a, uint32(La)))
	*(*int32)(unsafe.Add(a, uint32(La))) = int32(int64(a8A) | int64(int32(1)<<(uint(K9)%32)))
	a8B = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if a8B < 0 {
		goto h1
	}
	a8H = *(*int32)(unsafe.Add(a, uint32(cD)+56))
	Le = a8H
h2:
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)))
	if Lf != 0 {
		cD = Lf
		goto h0
	}
cg:
	Lg = *(*int32)(unsafe.Add(a, uint32(K7)+12))
	if 0 <= Lg {
		goto h3
	}
h4:
	goto hc
h1:
	a8C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a8D = *(*int32)(unsafe.Add(a, uint32(cD)+48))
	Lb = *(*int32)(unsafe.Add(a, uint32(a8C+a8D*56)+20))
	if Lb == 0 {
		goto cg
	}
	a8E = *(*int32)(unsafe.Add(a, uint32(cD)+64))
	Lc = Lb
	jJ = 0
h5:
	a8F = *(*int32)(unsafe.Add(a, uint32(a8E+jJ)))
	if k == a8F {
		a8G = *(*int32)(unsafe.Add(a, uint32(cD)+56))
		Le = a8G + jJ
		goto h2
	}
	Ld = Lc - 1
	if Ld != 0 {
		Lc = Ld
		jJ = jJ + 4
		goto h5
	}
	goto cg
h3:
	Lh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a8I = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	jK = Lg
h6:
	I = a8I + jK*36
	qU = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if 0 <= qU {
		goto h7
	}
h8:
	qV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 0 <= qV {
		goto h9
	}
ia:
	qW = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if 0 <= qW {
		goto ib
	}
ic:
	a8M = int32(*(*uint8)(unsafe.Add(a, uint32(Lh+jK*28)+24)))
	if a8M == 137 {
		goto id
	}
	Lo = jK + 1
	a8P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(a8P) <= uint32(Lo) {
		goto ao
	}
	a8Q = int32(*(*uint8)(unsafe.Add(a, uint32(Lh+Lo*28)+24)))
	if a8Q != 137 {
		goto ao
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(I)+56))
	if 0 <= qZ {
		goto ie
	}
ig:
	q0 = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if 0 <= q0 {
		goto ih
	}
ii:
	Lr = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if Lr < 0 {
		goto ao
	}
	q1 = Lr
ij:
	Ls = l3 + int32(uint32(q1)>>3)&536870908
	a8T = *(*int32)(unsafe.Add(a, uint32(Ls)))
	*(*int32)(unsafe.Add(a, uint32(Ls))) = int32(int64(a8T) | int64(int32(1)<<(uint(q1)%32)))
ao:
	a8U = *(*int32)(unsafe.Add(a, uint32(I)))
	if k != a8U {
		goto ik
	}
	Lu = 24
il:
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu+I)))
	if 0 <= Lv {
		jK = Lv
		goto h6
	}
	goto h4
h7:
	Li = l3 + int32(uint32(qU)>>3)&536870908
	a8J = *(*int32)(unsafe.Add(a, uint32(Li)))
	*(*int32)(unsafe.Add(a, uint32(Li))) = int32(int64(a8J) | int64(int32(1)<<(uint(qU)%32)))
	goto h8
h9:
	Lj = l3 + int32(uint32(qV)>>3)&536870908
	a8K = *(*int32)(unsafe.Add(a, uint32(Lj)))
	*(*int32)(unsafe.Add(a, uint32(Lj))) = int32(int64(a8K) | int64(int32(1)<<(uint(qV)%32)))
	goto ia
ib:
	Lk = l3 + int32(uint32(qW)>>3)&536870908
	a8L = *(*int32)(unsafe.Add(a, uint32(Lk)))
	*(*int32)(unsafe.Add(a, uint32(Lk))) = int32(int64(a8L) | int64(int32(1)<<(uint(qW)%32)))
	goto ic
id:
	qX = *(*int32)(unsafe.Add(a, uint32(I-16)))
	if 0 <= qX {
		goto im
	}
in:
	qY = *(*int32)(unsafe.Add(a, uint32(I-24)))
	if 0 <= qY {
		goto io
	}
ip:
	Ln = *(*int32)(unsafe.Add(a, uint32(I-20)))
	if 0 <= Ln {
		q1 = Ln
		goto ij
	}
	goto ao
im:
	Ll = l3 + int32(uint32(qX)>>3)&536870908
	a8N = *(*int32)(unsafe.Add(a, uint32(Ll)))
	*(*int32)(unsafe.Add(a, uint32(Ll))) = int32(int64(a8N) | int64(int32(1)<<(uint(qX)%32)))
	goto in
io:
	Lm = l3 + int32(uint32(qY)>>3)&536870908
	a8O = *(*int32)(unsafe.Add(a, uint32(Lm)))
	*(*int32)(unsafe.Add(a, uint32(Lm))) = int32(int64(a8O) | int64(int32(1)<<(uint(qY)%32)))
	goto ip
ie:
	Lp = l3 + int32(uint32(qZ)>>3)&536870908
	a8R = *(*int32)(unsafe.Add(a, uint32(Lp)))
	*(*int32)(unsafe.Add(a, uint32(Lp))) = int32(int64(a8R) | int64(int32(1)<<(uint(qZ)%32)))
	goto ig
ih:
	Lq = l3 + int32(uint32(q0)>>3)&536870908
	a8S = *(*int32)(unsafe.Add(a, uint32(Lq)))
	*(*int32)(unsafe.Add(a, uint32(Lq))) = int32(int64(a8S) | int64(int32(1)<<(uint(q0)%32)))
	goto ii
ik:
	a8V = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if a8V == k {
		goto iq
	}
	Lt = 32
ir:
	Lu = Lt
	goto il
iq:
	Lt = 28
	goto ir
hd:
	a8W = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	Lw = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+4)))
	if a8W|Lw&2 == 0 {
		b = eD
		goto a
	}
	Lx = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+20)) = Lx
	a8X = Lw & 253
	*(*uint8)(unsafe.Add(a, uint32(bi)+4)) = uint8(a8X)
	a8Y = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	Ly = a8Y + k<<5
	Lz = *(*int32)(unsafe.Add(a, uint32(Ly)+20))
	if Lz == Lx {
		goto ch
	}
	cE = Lz
is:
	LA = *(*int32)(unsafe.Add(a, uint32(cE)+44))
	LB = l3 + int32(uint32(LA)>>3)&536870908
	a8Z = *(*int32)(unsafe.Add(a, uint32(LB)))
	*(*int32)(unsafe.Add(a, uint32(LB))) = int32(int64(a8Z) | int64(int32(1)<<(uint(LA)%32)))
	a80 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if a80 < 0 {
		goto it
	}
	a86 = *(*int32)(unsafe.Add(a, uint32(cE)+56))
	LF = a86
iu:
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	if LG != 0 {
		cE = LG
		goto is
	}
ch:
	LH = *(*int32)(unsafe.Add(a, uint32(Ly)+12))
	if 0 <= LH {
		goto iv
	}
iw:
	b = eD
	goto a
it:
	a81 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a82 = *(*int32)(unsafe.Add(a, uint32(cE)+48))
	LC = *(*int32)(unsafe.Add(a, uint32(a81+a82*56)+20))
	if LC == 0 {
		goto ch
	}
	a83 = *(*int32)(unsafe.Add(a, uint32(cE)+64))
	LD = LC
	jL = 0
ix:
	a84 = *(*int32)(unsafe.Add(a, uint32(a83+jL)))
	if k == a84 {
		a85 = *(*int32)(unsafe.Add(a, uint32(cE)+56))
		LF = a85 + jL
		goto iu
	}
	LE = LD - 1
	if LE != 0 {
		LD = LE
		jL = jL + 4
		goto ix
	}
	goto ch
iv:
	LI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a87 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	jM = LH
iy:
	J = a87 + jM*36
	q2 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if 0 <= q2 {
		goto iz
	}
iA:
	q3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if 0 <= q3 {
		goto iB
	}
iC:
	q4 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if 0 <= q4 {
		goto iD
	}
iE:
	a9b = int32(*(*uint8)(unsafe.Add(a, uint32(LI+jM*28)+24)))
	if a9b == 137 {
		goto iF
	}
	LP = jM + 1
	a9e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(a9e) <= uint32(LP) {
		goto ap
	}
	a9f = int32(*(*uint8)(unsafe.Add(a, uint32(LI+LP*28)+24)))
	if a9f != 137 {
		goto ap
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(J)+56))
	if 0 <= q7 {
		goto iG
	}
iH:
	q8 = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if 0 <= q8 {
		goto iI
	}
iJ:
	LS = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if LS < 0 {
		goto ap
	}
	q9 = LS
iK:
	LT = l3 + int32(uint32(q9)>>3)&536870908
	a9i = *(*int32)(unsafe.Add(a, uint32(LT)))
	*(*int32)(unsafe.Add(a, uint32(LT))) = int32(int64(a9i) | int64(int32(1)<<(uint(q9)%32)))
ap:
	a9j = *(*int32)(unsafe.Add(a, uint32(J)))
	if k != a9j {
		goto iL
	}
	LV = 24
iM:
	LW = *(*int32)(unsafe.Add(a, uint32(LV+J)))
	if 0 <= LW {
		jM = LW
		goto iy
	}
	goto iw
iz:
	LJ = l3 + int32(uint32(q2)>>3)&536870908
	a88 = *(*int32)(unsafe.Add(a, uint32(LJ)))
	*(*int32)(unsafe.Add(a, uint32(LJ))) = int32(int64(a88) | int64(int32(1)<<(uint(q2)%32)))
	goto iA
iB:
	LK = l3 + int32(uint32(q3)>>3)&536870908
	a89 = *(*int32)(unsafe.Add(a, uint32(LK)))
	*(*int32)(unsafe.Add(a, uint32(LK))) = int32(int64(a89) | int64(int32(1)<<(uint(q3)%32)))
	goto iC
iD:
	LL = l3 + int32(uint32(q4)>>3)&536870908
	a9a = *(*int32)(unsafe.Add(a, uint32(LL)))
	*(*int32)(unsafe.Add(a, uint32(LL))) = int32(int64(a9a) | int64(int32(1)<<(uint(q4)%32)))
	goto iE
iF:
	q5 = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if 0 <= q5 {
		goto iN
	}
iO:
	q6 = *(*int32)(unsafe.Add(a, uint32(J-24)))
	if 0 <= q6 {
		goto iP
	}
iQ:
	LO = *(*int32)(unsafe.Add(a, uint32(J-20)))
	if 0 <= LO {
		q9 = LO
		goto iK
	}
	goto ap
iN:
	LM = l3 + int32(uint32(q5)>>3)&536870908
	a9c = *(*int32)(unsafe.Add(a, uint32(LM)))
	*(*int32)(unsafe.Add(a, uint32(LM))) = int32(int64(a9c) | int64(int32(1)<<(uint(q5)%32)))
	goto iO
iP:
	LN = l3 + int32(uint32(q6)>>3)&536870908
	a9d = *(*int32)(unsafe.Add(a, uint32(LN)))
	*(*int32)(unsafe.Add(a, uint32(LN))) = int32(int64(a9d) | int64(int32(1)<<(uint(q6)%32)))
	goto iQ
iG:
	LQ = l3 + int32(uint32(q7)>>3)&536870908
	a9g = *(*int32)(unsafe.Add(a, uint32(LQ)))
	*(*int32)(unsafe.Add(a, uint32(LQ))) = int32(int64(a9g) | int64(int32(1)<<(uint(q7)%32)))
	goto iH
iI:
	LR = l3 + int32(uint32(q8)>>3)&536870908
	a9h = *(*int32)(unsafe.Add(a, uint32(LR)))
	*(*int32)(unsafe.Add(a, uint32(LR))) = int32(int64(a9h) | int64(int32(1)<<(uint(q8)%32)))
	goto iJ
iL:
	a9k = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if a9k == k {
		goto iR
	}
	LU = 32
iS:
	LV = LU
	goto iM
iR:
	LU = 28
	goto iS
he:
	a9l = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	ra = base.B2i32(a9l&32 == 0) & bh
	goto hf
hg:
	LZ = base.B2i32(H == a9m)
	goto hh
hi:
	L0 = 2
	goto hj
hl:
	a9r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a9s = *(*int32)(unsafe.Add(a, uint32(cF)+48))
	Ma = *(*int32)(unsafe.Add(a, uint32(a9r+a9s*56)+20))
	if Ma == 0 {
		goto cd
	}
	a9t = *(*int32)(unsafe.Add(a, uint32(cF)+64))
	Mb = Ma
	jN = 0
iT:
	a9u = *(*int32)(unsafe.Add(a, uint32(a9t+jN)))
	if k == a9u {
		a9v = *(*int32)(unsafe.Add(a, uint32(cF)+56))
		Md = a9v + jN
		goto hm
	}
	Mc = Mb - 1
	if Mc != 0 {
		Mb = Mc
		jN = jN + 4
		goto iT
	}
	goto cd
hn:
	Mg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a9x = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	jO = Mf
iU:
	K = a9x + jO*36
	rb = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if 0 <= rb {
		goto iV
	}
iW:
	rc = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if 0 <= rc {
		goto iX
	}
iY:
	rd = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if 0 <= rd {
		goto iZ
	}
i0:
	a9B = int32(*(*uint8)(unsafe.Add(a, uint32(Mg+jO*28)+24)))
	if a9B == 137 {
		goto i1
	}
	Mn = jO + 1
	a9E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(a9E) <= uint32(Mn) {
		goto aq
	}
	a9F = int32(*(*uint8)(unsafe.Add(a, uint32(Mg+Mn*28)+24)))
	if a9F != 137 {
		goto aq
	}
	rg = *(*int32)(unsafe.Add(a, uint32(K)+56))
	if 0 <= rg {
		goto i2
	}
i3:
	rh = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if 0 <= rh {
		goto i4
	}
i5:
	Mq = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if Mq < 0 {
		goto aq
	}
	ri = Mq
i6:
	Mr = l3 + int32(uint32(ri)>>3)&536870908
	a9I = *(*int32)(unsafe.Add(a, uint32(Mr)))
	*(*int32)(unsafe.Add(a, uint32(Mr))) = int32(int64(a9I) | int64(int32(1)<<(uint(ri)%32)))
aq:
	a9J = *(*int32)(unsafe.Add(a, uint32(K)))
	if k != a9J {
		goto i7
	}
	Mt = 24
i8:
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt+K)))
	if 0 <= Mu {
		jO = Mu
		goto iU
	}
	goto ho
iV:
	Mh = l3 + int32(uint32(rb)>>3)&536870908
	a9y = *(*int32)(unsafe.Add(a, uint32(Mh)))
	*(*int32)(unsafe.Add(a, uint32(Mh))) = int32(int64(a9y) | int64(int32(1)<<(uint(rb)%32)))
	goto iW
iX:
	Mi = l3 + int32(uint32(rc)>>3)&536870908
	a9z = *(*int32)(unsafe.Add(a, uint32(Mi)))
	*(*int32)(unsafe.Add(a, uint32(Mi))) = int32(int64(a9z) | int64(int32(1)<<(uint(rc)%32)))
	goto iY
iZ:
	Mj = l3 + int32(uint32(rd)>>3)&536870908
	a9A = *(*int32)(unsafe.Add(a, uint32(Mj)))
	*(*int32)(unsafe.Add(a, uint32(Mj))) = int32(int64(a9A) | int64(int32(1)<<(uint(rd)%32)))
	goto i0
i1:
	re = *(*int32)(unsafe.Add(a, uint32(K-16)))
	if 0 <= re {
		goto i9
	}
ja:
	rf = *(*int32)(unsafe.Add(a, uint32(K-24)))
	if 0 <= rf {
		goto jb
	}
jc:
	Mm = *(*int32)(unsafe.Add(a, uint32(K-20)))
	if 0 <= Mm {
		ri = Mm
		goto i6
	}
	goto aq
i9:
	Mk = l3 + int32(uint32(re)>>3)&536870908
	a9C = *(*int32)(unsafe.Add(a, uint32(Mk)))
	*(*int32)(unsafe.Add(a, uint32(Mk))) = int32(int64(a9C) | int64(int32(1)<<(uint(re)%32)))
	goto ja
jb:
	Ml = l3 + int32(uint32(rf)>>3)&536870908
	a9D = *(*int32)(unsafe.Add(a, uint32(Ml)))
	*(*int32)(unsafe.Add(a, uint32(Ml))) = int32(int64(a9D) | int64(int32(1)<<(uint(rf)%32)))
	goto jc
i2:
	Mo = l3 + int32(uint32(rg)>>3)&536870908
	a9G = *(*int32)(unsafe.Add(a, uint32(Mo)))
	*(*int32)(unsafe.Add(a, uint32(Mo))) = int32(int64(a9G) | int64(int32(1)<<(uint(rg)%32)))
	goto i3
i4:
	Mp = l3 + int32(uint32(rh)>>3)&536870908
	a9H = *(*int32)(unsafe.Add(a, uint32(Mp)))
	*(*int32)(unsafe.Add(a, uint32(Mp))) = int32(int64(a9H) | int64(int32(1)<<(uint(rh)%32)))
	goto i5
i7:
	a9K = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if a9K == k {
		goto jd
	}
	Ms = 32
je:
	Mt = Ms
	goto i8
jd:
	Ms = 28
	goto je
hD:
	hw = Mv | -520094722
	goto hE
hF:
	Mw = hw | -2147483648
	goto hG
hH:
	hx = hw
	goto hI
hJ:
	jP = hx | -1073741824
	goto hK
hL:
	rl = My
	goto hM
hN:
	rm = My
	goto hO
hP:
	MC = -1067384704
	goto hQ
hR:
	if ME&(hy^-1) != 0 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(MD))) = hy
	a9O = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	MF = a9O + k<<5
	MG = *(*int32)(unsafe.Add(a, uint32(MF)+20))
	if MG == 0 {
		goto ci
	}
	cG = MG
jf:
	MH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
	MI = l3 + int32(uint32(MH)>>3)&536870908
	a9P = *(*int32)(unsafe.Add(a, uint32(MI)))
	*(*int32)(unsafe.Add(a, uint32(MI))) = int32(int64(a9P) | int64(int32(1)<<(uint(MH)%32)))
	a9Q = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if a9Q < 0 {
		goto jg
	}
	a9W = *(*int32)(unsafe.Add(a, uint32(cG)+56))
	MM = a9W
jh:
	MN = *(*int32)(unsafe.Add(a, uint32(MM)))
	if MN != 0 {
		cG = MN
		goto jf
	}
ci:
	MO = *(*int32)(unsafe.Add(a, uint32(MF)+12))
	if 0 <= MO {
		goto ji
	}
jj:
	bab = *(*int32)(unsafe.Add(a, uint32(bb)+48))
	bac = *(*int32)(unsafe.Add(a, uint32(Ku+bab*56)+20))
	rv = bac
	goto hS
jg:
	a9R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a9S = *(*int32)(unsafe.Add(a, uint32(cG)+48))
	MJ = *(*int32)(unsafe.Add(a, uint32(a9R+a9S*56)+20))
	if MJ == 0 {
		goto ci
	}
	a9T = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	MK = MJ
	jQ = 0
jk:
	a9U = *(*int32)(unsafe.Add(a, uint32(a9T+jQ)))
	if k == a9U {
		a9V = *(*int32)(unsafe.Add(a, uint32(cG)+56))
		MM = a9V + jQ
		goto jh
	}
	ML = MK - 1
	if ML != 0 {
		MK = ML
		jQ = jQ + 4
		goto jk
	}
	goto ci
ji:
	MP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a9X = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	jR = MO
jl:
	L = a9X + jR*36
	rn = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if 0 <= rn {
		goto jm
	}
jn:
	ro = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 0 <= ro {
		goto jo
	}
jp:
	rp = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if 0 <= rp {
		goto jq
	}
jr:
	a91 = int32(*(*uint8)(unsafe.Add(a, uint32(MP+jR*28)+24)))
	if a91 == 137 {
		goto js
	}
	MW = jR + 1
	a94 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(a94) <= uint32(MW) {
		goto ar
	}
	a95 = int32(*(*uint8)(unsafe.Add(a, uint32(MP+MW*28)+24)))
	if a95 != 137 {
		goto ar
	}
	rs = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if 0 <= rs {
		goto jt
	}
ju:
	rt = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if 0 <= rt {
		goto jv
	}
jw:
	MZ = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if MZ < 0 {
		goto ar
	}
	ru = MZ
jx:
	M0 = l3 + int32(uint32(ru)>>3)&536870908
	a98 = *(*int32)(unsafe.Add(a, uint32(M0)))
	*(*int32)(unsafe.Add(a, uint32(M0))) = int32(int64(a98) | int64(int32(1)<<(uint(ru)%32)))
ar:
	a99 = *(*int32)(unsafe.Add(a, uint32(L)))
	if k != a99 {
		goto jy
	}
	M2 = 24
jz:
	M3 = *(*int32)(unsafe.Add(a, uint32(M2+L)))
	if 0 <= M3 {
		jR = M3
		goto jl
	}
	goto jj
jm:
	MQ = l3 + int32(uint32(rn)>>3)&536870908
	a9Y = *(*int32)(unsafe.Add(a, uint32(MQ)))
	*(*int32)(unsafe.Add(a, uint32(MQ))) = int32(int64(a9Y) | int64(int32(1)<<(uint(rn)%32)))
	goto jn
jo:
	MR = l3 + int32(uint32(ro)>>3)&536870908
	a9Z = *(*int32)(unsafe.Add(a, uint32(MR)))
	*(*int32)(unsafe.Add(a, uint32(MR))) = int32(int64(a9Z) | int64(int32(1)<<(uint(ro)%32)))
	goto jp
jq:
	MS = l3 + int32(uint32(rp)>>3)&536870908
	a90 = *(*int32)(unsafe.Add(a, uint32(MS)))
	*(*int32)(unsafe.Add(a, uint32(MS))) = int32(int64(a90) | int64(int32(1)<<(uint(rp)%32)))
	goto jr
js:
	rq = *(*int32)(unsafe.Add(a, uint32(L-16)))
	if 0 <= rq {
		goto jA
	}
jB:
	rr = *(*int32)(unsafe.Add(a, uint32(L-24)))
	if 0 <= rr {
		goto jC
	}
jD:
	MV = *(*int32)(unsafe.Add(a, uint32(L-20)))
	if 0 <= MV {
		ru = MV
		goto jx
	}
	goto ar
jA:
	MT = l3 + int32(uint32(rq)>>3)&536870908
	a92 = *(*int32)(unsafe.Add(a, uint32(MT)))
	*(*int32)(unsafe.Add(a, uint32(MT))) = int32(int64(a92) | int64(int32(1)<<(uint(rq)%32)))
	goto jB
jC:
	MU = l3 + int32(uint32(rr)>>3)&536870908
	a93 = *(*int32)(unsafe.Add(a, uint32(MU)))
	*(*int32)(unsafe.Add(a, uint32(MU))) = int32(int64(a93) | int64(int32(1)<<(uint(rr)%32)))
	goto jD
jt:
	MX = l3 + int32(uint32(rs)>>3)&536870908
	a96 = *(*int32)(unsafe.Add(a, uint32(MX)))
	*(*int32)(unsafe.Add(a, uint32(MX))) = int32(int64(a96) | int64(int32(1)<<(uint(rs)%32)))
	goto ju
jv:
	MY = l3 + int32(uint32(rt)>>3)&536870908
	a97 = *(*int32)(unsafe.Add(a, uint32(MY)))
	*(*int32)(unsafe.Add(a, uint32(MY))) = int32(int64(a97) | int64(int32(1)<<(uint(rt)%32)))
	goto jw
jy:
	baa = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if baa == k {
		goto jE
	}
	M1 = 32
jF:
	M2 = M1
	goto jz
jE:
	M1 = 28
	goto jF
hA:
	bag = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+4)))
	M6 = 1
	bah = *(*int32)(unsafe.Add(a, uint32(hz)+20))
	cH = bah
	jY = 0
	hA = int32(uint32(bag)>>(uint(M6)%32)) & M6
	goto cf
eP:
	cH = 0
	jY = rB
	hA = rA
	goto cf
hB:
	rB = 0
	if bp == rB {
		goto eP
	}
	if eE == 0 {
		goto eP
	}
	baj = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+16)))
	if baj&8 != 0 {
		goto jG
	}
	rC = rB
jH:
	bak = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+16)))
	if bak&8 != 0 {
		goto jI
	}
	rD = 0
jJ:
	if rC != rD {
		goto jK
	}
	jW = bp
	rI = eE
jL:
	if jW != rI {
		goto jM
	}
	rM = jW
jN:
	if rM != 0 {
		goto jO
	}
	Ni = rA
jP:
	Nj = rM
	Nk = Ni
	goto hC
jG:
	M8 = -1
	M9 = bp
jQ:
	Na = M8 + 1
	Nb = *(*int32)(unsafe.Add(a, uint32(M9)+8))
	if Nb != 0 {
		M8 = Na
		M9 = Nb
		goto jQ
	}
	rC = Na
	goto jH
jI:
	Nc = eE
	Nd = -1
jR:
	Ne = Nd + 1
	Nf = *(*int32)(unsafe.Add(a, uint32(Nc)+8))
	if Nf != 0 {
		Nc = Nf
		Nd = Ne
		goto jR
	}
	rD = Ne
	goto jJ
jK:
	jS = bp
	jT = rC
	jU = eE
	jV = rD
jS:
	if uint32(jV) < uint32(jT) {
		goto jT
	}
	ban = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+16)))
	if ban&8 != 0 {
		goto jU
	}
	Nh = 0
jV:
	rE = jS
	rF = jT
	rG = Nh
	rH = jV - 1
jW:
	if rF != rH {
		jS = rE
		jT = rF
		jU = rG
		jV = rH
		goto jS
	}
	jW = rE
	rI = rG
	goto jL
jT:
	bal = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+16)))
	if bal&8 != 0 {
		goto jX
	}
	Ng = 0
jY:
	rE = Ng
	rF = jT - 1
	rG = jU
	rH = jV
	goto jW
jX:
	bam = *(*int32)(unsafe.Add(a, uint32(jS)+8))
	Ng = bam
	goto jY
jU:
	bao = *(*int32)(unsafe.Add(a, uint32(jU)+8))
	Nh = bao
	goto jV
jM:
	rJ = jW
	rK = rI
jZ:
	bap = int32(*(*uint8)(unsafe.Add(a, uint32(rJ)+16)))
	if bap&8 != 0 {
		goto j0
	}
	jX = 0
j1:
	bar = int32(*(*uint8)(unsafe.Add(a, uint32(rK)+16)))
	if bar&8 != 0 {
		goto j2
	}
	rL = 0
j3:
	if rL != jX {
		rJ = jX
		rK = rL
		goto jZ
	}
	rM = jX
	goto jN
j0:
	baq = *(*int32)(unsafe.Add(a, uint32(rJ)+8))
	jX = baq
	goto j1
j2:
	bas = *(*int32)(unsafe.Add(a, uint32(rK)+8))
	rL = bas
	goto j3
jO:
	Ni = 1
	goto jP
hp:
	Nq = 0
	if rO^base.B2i32(Np&2 == Nq) != 0 {
		b = Nq
		goto a
	}
	goto hq
hr:
	Ns = 2
	goto hs
hu:
	baz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	baA = *(*int32)(unsafe.Add(a, uint32(cI)+48))
	Nx = *(*int32)(unsafe.Add(a, uint32(baz+baA*56)+20))
	if Nx == 0 {
		goto ce
	}
	baB = *(*int32)(unsafe.Add(a, uint32(cI)+64))
	Ny = Nx
	j0 = 0
j4:
	baC = *(*int32)(unsafe.Add(a, uint32(baB+j0)))
	if k == baC {
		baD = *(*int32)(unsafe.Add(a, uint32(cI)+56))
		NA = baD + j0
		goto hv
	}
	Nz = Ny - 1
	if Nz != 0 {
		Ny = Nz
		j0 = j0 + 4
		goto j4
	}
	goto ce
hw:
	ND = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	baF = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	j1 = NC
j5:
	N = baF + j1*36
	rP = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if 0 <= rP {
		goto j6
	}
j7:
	rQ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if 0 <= rQ {
		goto j8
	}
j9:
	rR = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if 0 <= rR {
		goto ka
	}
kb:
	baJ = int32(*(*uint8)(unsafe.Add(a, uint32(ND+j1*28)+24)))
	if baJ == 137 {
		goto kc
	}
	NK = j1 + 1
	baM = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(baM) <= uint32(NK) {
		goto as
	}
	baN = int32(*(*uint8)(unsafe.Add(a, uint32(ND+NK*28)+24)))
	if baN != 137 {
		goto as
	}
	rU = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if 0 <= rU {
		goto kd
	}
ke:
	rV = *(*int32)(unsafe.Add(a, uint32(N)+48))
	if 0 <= rV {
		goto kf
	}
kg:
	NN = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if NN < 0 {
		goto as
	}
	rW = NN
kh:
	NO = l3 + int32(uint32(rW)>>3)&536870908
	baQ = *(*int32)(unsafe.Add(a, uint32(NO)))
	*(*int32)(unsafe.Add(a, uint32(NO))) = int32(int64(baQ) | int64(int32(1)<<(uint(rW)%32)))
as:
	baR = *(*int32)(unsafe.Add(a, uint32(N)))
	if k != baR {
		goto ki
	}
	NQ = 24
kj:
	NR = *(*int32)(unsafe.Add(a, uint32(NQ+N)))
	if 0 <= NR {
		j1 = NR
		goto j5
	}
	goto hx
j6:
	NE = l3 + int32(uint32(rP)>>3)&536870908
	baG = *(*int32)(unsafe.Add(a, uint32(NE)))
	*(*int32)(unsafe.Add(a, uint32(NE))) = int32(int64(baG) | int64(int32(1)<<(uint(rP)%32)))
	goto j7
j8:
	NF = l3 + int32(uint32(rQ)>>3)&536870908
	baH = *(*int32)(unsafe.Add(a, uint32(NF)))
	*(*int32)(unsafe.Add(a, uint32(NF))) = int32(int64(baH) | int64(int32(1)<<(uint(rQ)%32)))
	goto j9
ka:
	NG = l3 + int32(uint32(rR)>>3)&536870908
	baI = *(*int32)(unsafe.Add(a, uint32(NG)))
	*(*int32)(unsafe.Add(a, uint32(NG))) = int32(int64(baI) | int64(int32(1)<<(uint(rR)%32)))
	goto kb
kc:
	rS = *(*int32)(unsafe.Add(a, uint32(N-16)))
	if 0 <= rS {
		goto kk
	}
kl:
	rT = *(*int32)(unsafe.Add(a, uint32(N-24)))
	if 0 <= rT {
		goto km
	}
kn:
	NJ = *(*int32)(unsafe.Add(a, uint32(N-20)))
	if 0 <= NJ {
		rW = NJ
		goto kh
	}
	goto as
kk:
	NH = l3 + int32(uint32(rS)>>3)&536870908
	baK = *(*int32)(unsafe.Add(a, uint32(NH)))
	*(*int32)(unsafe.Add(a, uint32(NH))) = int32(int64(baK) | int64(int32(1)<<(uint(rS)%32)))
	goto kl
km:
	NI = l3 + int32(uint32(rT)>>3)&536870908
	baL = *(*int32)(unsafe.Add(a, uint32(NI)))
	*(*int32)(unsafe.Add(a, uint32(NI))) = int32(int64(baL) | int64(int32(1)<<(uint(rT)%32)))
	goto kn
kd:
	NL = l3 + int32(uint32(rU)>>3)&536870908
	baO = *(*int32)(unsafe.Add(a, uint32(NL)))
	*(*int32)(unsafe.Add(a, uint32(NL))) = int32(int64(baO) | int64(int32(1)<<(uint(rU)%32)))
	goto ke
kf:
	NM = l3 + int32(uint32(rV)>>3)&536870908
	baP = *(*int32)(unsafe.Add(a, uint32(NM)))
	*(*int32)(unsafe.Add(a, uint32(NM))) = int32(int64(baP) | int64(int32(1)<<(uint(rV)%32)))
	goto kg
ki:
	baS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if baS == k {
		goto ko
	}
	NP = 32
kp:
	NQ = NP
	goto kj
ko:
	NP = 28
	goto kp
f8:
	NV = -36
	goto f9
T:
	f = cK
	j = hF
	bj = 1
	t = r9
	C = cL
	goto k
gf:
	sk = 0
	Ph = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Ph < sk {
		f = B
		j = OA
		bj = sk
		t = j4
		C = j3
		goto k
	}
	bbj = *(*int32)(unsafe.Add(a, uint32(d+Ph*24)))
	f = B
	j = bbj
	bj = sk
	t = j4
	C = j3
	goto k
eD:
	r9 = 1
	ba7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ba7&2 != 0 {
		goto kq
	}
	ba9 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hD = ba9 + bba<<4
kr:
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+8)))
	switch sa - 7 {
	case 0:
		goto ks
	default:
	case 4:
		f = cK
		j = -521143298
		bj = r9
		t = r9
		C = cL
		goto k
	}
	Pf = int32(1) << (uint(sa) % 32)
	bbi = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+9)))
	if bbi != 0 {
		goto kt
	}
	if sa == 6 {
		goto ku
	}
	Pg = Pf
kv:
	hF = Pg
	goto T
gd:
	OB = g + 26
	OC = -486539265
	OD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if OD == 1 {
		cK = OC
		cL = OB
		goto eD
	}
	f = OC
	j = -486539265
	bj = 0
	t = OD
	C = OB
	goto k
ga:
	rY = -28
	goto gb
gc:
	baU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if baU&2 != 0 {
		goto kw
	}
	baW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	baX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hB = baW + baX<<4
kx:
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+8)))
	switch rZ - 7 {
	case 0:
		goto ky
	default:
	case 4:
		B = -521143298
		goto i
	}
	Ox = int32(1) << (uint(rZ) % 32)
	ba5 = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+9)))
	if ba5 != 0 {
		goto kz
	}
	if rZ == 6 {
		goto kA
	}
	Oy = Ox
kB:
	B = Oy
	goto i
ky:
	baY = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+9)))
	if baY != 0 {
		goto kC
	}
	cJ = -2147483520
kD:
	eF = *(*int32)(unsafe.Add(a, uint32(hB)))
	baZ = *(*int32)(unsafe.Add(a, uint32(eF)+24))
	if baZ == 0 {
		goto kE
	}
	ba0 = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+8)))
	if ba0&4 != 0 {
		goto kF
	}
	Ol = *(*int32)(unsafe.Add(a, uint32(eF)+20))
	if Ol == 0 {
		B = cJ
		goto i
	}
	hC = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	r4 = 24
	Om = Ol * r4
	On = Om - r4
	ba1 = base.I32_div_u_s(On, r4)
	if ba1&1 != 0 {
		goto kG
	}
	Oo = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+8)))
	if Oo != 0 {
		goto kH
	}
	Oq = cJ
kI:
	r5 = Oq
	Or = hC + 24
kJ:
	if uint32(On) < 24 {
		B = r5
		goto i
	}
	r6 = r5
	eH = Or
kK:
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(eH+8))))
	if Os != 0 {
		goto kL
	}
	r7 = r6
kM:
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(eH+32))))
	if Ou != 0 {
		goto kN
	}
	r8 = r7
kO:
	Ow = eH + 48
	if Ow != hC+Om {
		r6 = r8
		eH = Ow
		goto kK
	}
	B = r8
	goto i
kw:
	baV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hB = baV
	goto kx
kC:
	cJ = -1073741696
	goto kD
kE:
	B = cJ | 536870912
	goto i
kF:
	r0 = cJ | 2097152
	NW = *(*int32)(unsafe.Add(a, uint32(eF)+20))
	if NW == 0 {
		B = r0
		goto i
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	NX = 4
	NY = NW << (uint(NX) % 32)
	NZ = NY - 16
	N0 = (int32(uint32(NZ)>>(uint(NX)%32)) + 1) & 3
	if N0 == 0 {
		goto kP
	}
	N1 = r0
	r2 = r1
	N2 = N0 << 4
kQ:
	N3 = int32(*(*uint8)(unsafe.Add(a, uint32(r2+8))))
	if N3 != 0 {
		goto kR
	}
	N4 = 0
kS:
	N5 = N4 | N1
	N6 = 16
	N7 = r2 + N6
	N8 = N2 - N6
	if N8 != 0 {
		N1 = N5
		r2 = N7
		N2 = N8
		goto kQ
	}
	r3 = N5
	N9 = N7
kT:
	if uint32(NZ) < 48 {
		B = r3
		goto i
	}
	Oa = r3
	eG = N9
kU:
	Ob = int32(*(*uint8)(unsafe.Add(a, uint32(eG+56))))
	if Ob != 0 {
		goto kV
	}
	Oc = 0
kW:
	Od = int32(*(*uint8)(unsafe.Add(a, uint32(eG+40))))
	if Od != 0 {
		goto kX
	}
	Oe = 0
kY:
	Of = int32(*(*uint8)(unsafe.Add(a, uint32(eG+24))))
	if Of != 0 {
		goto kZ
	}
	Og = 0
k0:
	Oh = int32(*(*uint8)(unsafe.Add(a, uint32(eG+8))))
	if Oh != 0 {
		goto k1
	}
	Oi = 0
k2:
	Oj = Oc | (Oe | (Og | (Oi | Oa)))
	Ok = eG - -64
	if Ok != r1+NY {
		Oa = Oj
		eG = Ok
		goto kU
	}
	B = Oj
	goto i
kP:
	r3 = r0
	N9 = r1
	goto kT
kR:
	N4 = int32(1024) << (uint(N3) % 32)
	goto kS
kV:
	Oc = int32(1024) << (uint(Ob) % 32)
	goto kW
kX:
	Oe = int32(1024) << (uint(Od) % 32)
	goto kY
kZ:
	Og = int32(1024) << (uint(Of) % 32)
	goto k0
k1:
	Oi = int32(1024) << (uint(Oh) % 32)
	goto k2
kG:
	r5 = cJ
	Or = hC
	goto kJ
kH:
	ba2 = *(*int32)(unsafe.Add(a, uint32(hC)+20))
	if ba2 != 0 {
		goto k3
	}
	Op = 4194304
k4:
	Oq = int32(int64(int32(1024)<<(uint(Oo)%32))|int64(Op)) | cJ
	goto kI
k3:
	Op = 8388608
	goto k4
kL:
	ba3 = *(*int32)(unsafe.Add(a, uint32(eH+20)))
	if ba3 != 0 {
		goto k5
	}
	Ot = 4194304
k6:
	r7 = int32(int64(int32(1024)<<(uint(Os)%32))|int64(Ot)) | r6
	goto kM
k5:
	Ot = 8388608
	goto k6
kN:
	ba4 = *(*int32)(unsafe.Add(a, uint32(eH+44)))
	if ba4 != 0 {
		goto k7
	}
	Ov = 4194304
k8:
	r8 = int32(int64(int32(1024)<<(uint(Ou)%32))|int64(Ov)) | r7
	goto kO
k7:
	Ov = 8388608
	goto k8
kz:
	B = int32(int64(Ox) | int64(int32(-1073741824)))
	goto i
kA:
	Oy = -2147483584
	goto kB
ge:
	B = -486539265
	goto i
ks:
	bbb = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+9)))
	if bbb != 0 {
		goto k9
	}
	cM = -2147483520
la:
	eI = *(*int32)(unsafe.Add(a, uint32(hD)))
	bbc = *(*int32)(unsafe.Add(a, uint32(eI)+24))
	if bbc == 0 {
		goto lb
	}
	bbd = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+8)))
	if bbd&4 != 0 {
		goto lc
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	if O3 == 0 {
		hF = cM
		goto T
	}
	hE = *(*int32)(unsafe.Add(a, uint32(eI)+16))
	sf = 24
	O4 = O3 * sf
	O5 = O4 - sf
	bbe = base.I32_div_u_s(O5, sf)
	if bbe&1 != 0 {
		goto ld
	}
	O6 = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+8)))
	if O6 != 0 {
		goto le
	}
	O8 = cM
lf:
	sg = O8
	O9 = hE + 24
lg:
	if uint32(O5) < 24 {
		goto lh
	}
	sh = sg
	eK = O9
li:
	Pa = int32(*(*uint8)(unsafe.Add(a, uint32(eK+8))))
	if Pa != 0 {
		goto lj
	}
	si = sh
lk:
	Pc = int32(*(*uint8)(unsafe.Add(a, uint32(eK+32))))
	if Pc != 0 {
		goto ll
	}
	sj = si
lm:
	Pe = eK + 48
	if Pe != hE+O4 {
		sh = sj
		eK = Pe
		goto li
	}
	f = cK
	j = sj
	bj = 1
	t = 1
	C = cL
	goto k
kq:
	ba8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hD = ba8
	goto kr
k9:
	cM = -1073741696
	goto la
lb:
	hF = cM | 536870912
	goto T
lc:
	sb = cM | 2097152
	OE = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	if OE == 0 {
		hF = sb
		goto T
	}
	sc = *(*int32)(unsafe.Add(a, uint32(eI)+16))
	OF = 4
	OG = OE << (uint(OF) % 32)
	OH = OG - 16
	OI = (int32(uint32(OH)>>(uint(OF)%32)) + 1) & 3
	if OI == 0 {
		goto ln
	}
	OJ = sb
	sd = sc
	OK = OI << 4
lo:
	OL = int32(*(*uint8)(unsafe.Add(a, uint32(sd+8))))
	if OL != 0 {
		goto lp
	}
	OM = 0
lq:
	ON = OM | OJ
	OO = 16
	OP = sd + OO
	OQ = OK - OO
	if OQ != 0 {
		OJ = ON
		sd = OP
		OK = OQ
		goto lo
	}
	se = ON
	OR = OP
lr:
	if uint32(OH) < 48 {
		goto ls
	}
	OS = se
	eJ = OR
lt:
	OT = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+56))))
	if OT != 0 {
		goto lu
	}
	OU = 0
lv:
	OV = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+40))))
	if OV != 0 {
		goto lw
	}
	OW = 0
lx:
	OX = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+24))))
	if OX != 0 {
		goto ly
	}
	OY = 0
lz:
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+8))))
	if OZ != 0 {
		goto lA
	}
	O0 = 0
lB:
	O1 = OU | (OW | (OY | (O0 | OS)))
	O2 = eJ - -64
	if O2 != sc+OG {
		OS = O1
		eJ = O2
		goto lt
	}
	f = cK
	j = O1
	bj = 1
	t = 1
	C = cL
	goto k
ln:
	se = sb
	OR = sc
	goto lr
lp:
	OM = int32(1024) << (uint(OL) % 32)
	goto lq
ls:
	f = cK
	j = se
	bj = 1
	t = 1
	C = cL
	goto k
lu:
	OU = int32(1024) << (uint(OT) % 32)
	goto lv
lw:
	OW = int32(1024) << (uint(OV) % 32)
	goto lx
ly:
	OY = int32(1024) << (uint(OX) % 32)
	goto lz
lA:
	O0 = int32(1024) << (uint(OZ) % 32)
	goto lB
ld:
	sg = cM
	O9 = hE
	goto lg
le:
	bbf = *(*int32)(unsafe.Add(a, uint32(hE)+20))
	if bbf != 0 {
		goto lC
	}
	O7 = 4194304
lD:
	O8 = int32(int64(int32(1024)<<(uint(O6)%32))|int64(O7)) | cM
	goto lf
lC:
	O7 = 8388608
	goto lD
lh:
	f = cK
	j = sg
	bj = 1
	t = 1
	C = cL
	goto k
lj:
	bbg = *(*int32)(unsafe.Add(a, uint32(eK+20)))
	if bbg != 0 {
		goto lE
	}
	Pb = 4194304
lF:
	si = int32(int64(int32(1024)<<(uint(Pa)%32))|int64(Pb)) | sh
	goto lk
lE:
	Pb = 8388608
	goto lF
ll:
	bbh = *(*int32)(unsafe.Add(a, uint32(eK+44)))
	if bbh != 0 {
		goto lG
	}
	Pd = 4194304
lH:
	sj = int32(int64(int32(1024)<<(uint(Pc)%32))|int64(Pd)) | si
	goto lm
lG:
	Pd = 8388608
	goto lH
kt:
	hF = int32(int64(Pf) | int64(int32(-1073741824)))
	goto T
ku:
	Pg = -2147483584
	goto kv
u:
	switch u - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto lI
	case 12:
		goto lJ
	case 13, 14, 15, 16, 17, 18, 19, 20, 45, 46, 47, 51, 113, 114, 137, 147, 150, 153, 179, 188, 193, 195:
		goto lK
	case 21:
		goto lL
	case 22:
		goto lM
	case 23:
		goto lN
	case 24:
		goto lO
	case 25, 26, 27, 28:
		goto lP
	case 29:
		goto lQ
	case 30, 151, 166, 168:
		goto lR
	case 31:
		goto lS
	case 32:
		goto lT
	case 33, 34:
		goto lU
	case 35, 36:
		goto lV
	case 37, 38, 39, 40:
		goto lW
	default:
	case 50:
		goto lX
	case 52, 53, 54, 55:
		goto lY
	case 56:
		goto lZ
	case 59, 128, 129, 130, 203:
		goto v
	case 62, 63, 163:
		goto l0
	case 65, 184:
		goto l1
	case 66:
		goto l2
	case 67:
		goto l3
	case 70, 71:
		goto l4
	case 74, 75:
		goto l5
	case 76, 124:
		goto l6
	case 77, 125:
		goto l7
	case 80, 83, 86, 89, 92, 95, 97, 154:
		goto l8
	case 81, 84, 87, 90, 93, 96:
		goto l9
	case 98:
		goto ma
	case 108:
		goto mb
	case 109:
		goto mc
	case 116:
		goto md
	case 120, 170, 189:
		goto me
	case 121:
		goto mf
	case 122:
		goto mg
	case 123:
		goto mh
	case 131, 132, 133, 134:
		goto mi
	case 139:
		goto mj
	case 141:
		goto mk
	case 145:
		goto ml
	case 146:
		goto mm
	case 152:
		goto mn
	case 156:
		goto mo
	case 159:
		goto mp
	case 164:
		goto mq
	case 167:
		goto mr
	case 169:
		goto ms
	case 171:
		goto mt
	case 172, 173, 174, 175, 176, 177:
		goto mu
	case 180:
		goto mv
	case 181:
		goto mw
	case 182:
		goto mx
	case 183:
		goto my
	case 185:
		goto mz
	case 190, 191:
		goto mA
	case 192:
		goto mB
	case 197:
		goto mC
	case 199:
		goto mD
	case 201, 211:
		goto mE
	case 202:
		goto mF
	case 204, 205, 206:
		goto mG
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ha < 0 {
		goto o
	}
	a5B = h + ha<<5
	bUJ = *(*int32)(unsafe.Add(a, uint32(a5B)))
	bUK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bUJ < bUK {
		goto mH
	}
	a5H = -520093698
	a5I = d + ha*24
	a5J = *(*int32)(unsafe.Add(a, uint32(a5I)))
	if a5J == a5H {
		goto o
	}
	J0 = a5H
	a5K = a5J
	a5L = a5I
mI:
	if a5K&(J0^-1) != 0 {
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(a5L))) = J0
	Fn9396(m, l0, l2, l3, ha)
	a = m.M
o:
	hb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hb < 0 {
		b = c
		goto a
	}
	bUN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	switch bUN - 2 {
	case 0, 6:
		js = -520094722
		goto eQ
	default:
	}
	bUO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	switch bUO - 83 {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11, 12, 13, 14, 91, 92, 94, 95:
		goto mK
	default:
		js = -520093698
	}
eQ:
	a5M = h + hb<<5
	bUP = *(*int32)(unsafe.Add(a, uint32(a5M)))
	bUQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bUP < bUQ {
		goto mL
	}
	a5Q = d + hb*24
	a5R = *(*int32)(unsafe.Add(a, uint32(a5Q)))
	if a5R == js {
		b = c
		goto a
	}
	J1 = js
	a5S = a5R
	a5T = a5Q
mM:
	if a5S&(J1^-1) != 0 {
		goto mN
	}
	*(*int32)(unsafe.Add(a, uint32(a5T))) = J1
	Fn9396(m, l0, l2, l3, hb)
	a = m.M
	b = c
	goto a
gg:
	bbl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bbl&2 != 0 {
		goto mO
	}
	bbn = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bbo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hG = bbn + bbo<<4
mP:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+8)))
	switch sm - 7 {
	case 0:
		goto mQ
	default:
	case 4:
		goto b7
	}
	PR = int32(1) << (uint(sm) % 32)
	bbw = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+9)))
	if bbw != 0 {
		bk = PR
		goto l
	}
	if sm == 6 {
		goto mR
	}
	PS = PR
mS:
	bk = PS
	goto l
mQ:
	bbp = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+9)))
	if bbp != 0 {
		goto mT
	}
	bq = -2147483520
mU:
	j5 = *(*int32)(unsafe.Add(a, uint32(hG)))
	bbq = *(*int32)(unsafe.Add(a, uint32(j5)+24))
	if bbq == 0 {
		bk = bq
		goto l
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(j5)+16))
	bbr = int32(*(*uint8)(unsafe.Add(a, uint32(j5)+8)))
	if bbr&4 != 0 {
		goto mV
	}
	if j6 == 0 {
		bk = bq
		goto l
	}
	sp = 24
	PG = j6 * sp
	PH = PG - sp
	bbs = base.I32_div_u_s(PH, sp)
	if bbs&1 != 0 {
		goto mW
	}
	PI = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+8)))
	if PI != 0 {
		goto mX
	}
	PK = bq
mY:
	sq = PK
	PL = cf + 24
mZ:
	if uint32(PH) < 24 {
		bk = sq
		goto l
	}
	sr = sq
	eM = PL
m0:
	PM = int32(*(*uint8)(unsafe.Add(a, uint32(eM+8))))
	if PM != 0 {
		goto m1
	}
	ss = sr
m2:
	PO = int32(*(*uint8)(unsafe.Add(a, uint32(eM+32))))
	if PO != 0 {
		goto m3
	}
	st = ss
m4:
	PQ = eM + 48
	if PQ != PG+cf {
		sr = st
		eM = PQ
		goto m0
	}
	bk = st
	goto l
mO:
	bbm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hG = bbm
	goto mP
mT:
	bq = -1073741696
	goto mU
mV:
	if j6 == 0 {
		bk = bq
		goto l
	}
	Pi = 4
	Pj = j6 << (uint(Pi) % 32)
	Pk = Pj - 16
	Pl = (int32(uint32(Pk)>>(uint(Pi)%32)) + 1) & 3
	if Pl == 0 {
		goto m5
	}
	Pm = bq
	sn = cf
	Pn = Pl << 4
m6:
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(sn+8))))
	if Po != 0 {
		goto m7
	}
	Pp = 0
m8:
	Pq = Pp | Pm
	Pr = 16
	Ps = sn + Pr
	Pt = Pn - Pr
	if Pt != 0 {
		Pm = Pq
		sn = Ps
		Pn = Pt
		goto m6
	}
	so = Pq
	Pu = Ps
m9:
	if uint32(Pk) < 48 {
		bk = so
		goto l
	}
	Pv = so
	eL = Pu
na:
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(eL+56))))
	if Pw != 0 {
		goto nb
	}
	Px = 0
nc:
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(eL+40))))
	if Py != 0 {
		goto nd
	}
	Pz = 0
ne:
	PA = int32(*(*uint8)(unsafe.Add(a, uint32(eL+24))))
	if PA != 0 {
		goto nf
	}
	PB = 0
ng:
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(eL+8))))
	if PC != 0 {
		goto nh
	}
	PD = 0
ni:
	PE = Px | (Pz | (PB | (PD | Pv)))
	PF = eL - -64
	if PF != cf+Pj {
		Pv = PE
		eL = PF
		goto na
	}
	bk = PE
	goto l
m5:
	so = bq
	Pu = cf
	goto m9
m7:
	Pp = int32(1024) << (uint(Po) % 32)
	goto m8
nb:
	Px = int32(1024) << (uint(Pw) % 32)
	goto nc
nd:
	Pz = int32(1024) << (uint(Py) % 32)
	goto ne
nf:
	PB = int32(1024) << (uint(PA) % 32)
	goto ng
nh:
	PD = int32(1024) << (uint(PC) % 32)
	goto ni
mW:
	sq = bq
	PL = cf
	goto mZ
mX:
	bbt = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	if bbt != 0 {
		goto nj
	}
	PJ = 4194304
nk:
	PK = int32(int64(int32(1024)<<(uint(PI)%32))|int64(PJ)) | bq
	goto mY
nj:
	PJ = 8388608
	goto nk
m1:
	bbu = *(*int32)(unsafe.Add(a, uint32(eM+20)))
	if bbu != 0 {
		goto nl
	}
	PN = 4194304
nm:
	ss = int32(int64(int32(1024)<<(uint(PM)%32))|int64(PN)) | sr
	goto m2
nl:
	PN = 8388608
	goto nm
m3:
	bbv = *(*int32)(unsafe.Add(a, uint32(eM+44)))
	if bbv != 0 {
		goto nn
	}
	PP = 4194304
no:
	st = int32(int64(int32(1024)<<(uint(PO)%32))|int64(PP)) | ss
	goto m4
nn:
	PP = 8388608
	goto no
mR:
	PS = -2147483584
	goto mS
gh:
	bbz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bbz&2 != 0 {
		goto np
	}
	bbB = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bbC = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hH = bbB + bbC<<4
nq:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+8)))
	switch su - 7 {
	case 0:
		goto nr
	default:
	case 4:
		goto u
	}
	Qs = int32(1) << (uint(su) % 32)
	bbK = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+9)))
	if bbK != 0 {
		bl = Qs
		goto m
	}
	if su == 6 {
		goto ns
	}
	Qt = Qs
nt:
	bl = Qt
	goto m
nr:
	bbD = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+9)))
	if bbD != 0 {
		goto nu
	}
	br = -2147483520
nv:
	j7 = *(*int32)(unsafe.Add(a, uint32(hH)))
	bbE = *(*int32)(unsafe.Add(a, uint32(j7)+24))
	if bbE == 0 {
		bl = br
		goto m
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(j7)+16))
	bbF = int32(*(*uint8)(unsafe.Add(a, uint32(j7)+8)))
	if bbF&4 != 0 {
		goto nw
	}
	if j8 == 0 {
		bl = br
		goto m
	}
	sx = 24
	Qh = j8 * sx
	Qi = Qh - sx
	bbG = base.I32_div_u_s(Qi, sx)
	if bbG&1 != 0 {
		goto nx
	}
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+8)))
	if Qj != 0 {
		goto ny
	}
	Ql = br
nz:
	sy = Ql
	Qm = cg + 24
nA:
	if uint32(Qi) < 24 {
		bl = sy
		goto m
	}
	sz = sy
	eO = Qm
nB:
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(eO+8))))
	if Qn != 0 {
		goto nC
	}
	sA = sz
nD:
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(eO+32))))
	if Qp != 0 {
		goto nE
	}
	sB = sA
nF:
	Qr = eO + 48
	if Qr != Qh+cg {
		sz = sB
		eO = Qr
		goto nB
	}
	bl = sB
	goto m
np:
	bbA = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hH = bbA
	goto nq
nu:
	br = -1073741696
	goto nv
nw:
	if j8 == 0 {
		bl = br
		goto m
	}
	PT = 4
	PU = j8 << (uint(PT) % 32)
	PV = PU - 16
	PW = (int32(uint32(PV)>>(uint(PT)%32)) + 1) & 3
	if PW == 0 {
		goto nG
	}
	PX = br
	sv = cg
	PY = PW << 4
nH:
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(sv+8))))
	if PZ != 0 {
		goto nI
	}
	P0 = 0
nJ:
	P1 = P0 | PX
	P2 = 16
	P3 = sv + P2
	P4 = PY - P2
	if P4 != 0 {
		PX = P1
		sv = P3
		PY = P4
		goto nH
	}
	sw = P1
	P5 = P3
nK:
	if uint32(PV) < 48 {
		bl = sw
		goto m
	}
	P6 = sw
	eN = P5
nL:
	P7 = int32(*(*uint8)(unsafe.Add(a, uint32(eN+56))))
	if P7 != 0 {
		goto nM
	}
	P8 = 0
nN:
	P9 = int32(*(*uint8)(unsafe.Add(a, uint32(eN+40))))
	if P9 != 0 {
		goto nO
	}
	Qa = 0
nP:
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(eN+24))))
	if Qb != 0 {
		goto nQ
	}
	Qc = 0
nR:
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(eN+8))))
	if Qd != 0 {
		goto nS
	}
	Qe = 0
nT:
	Qf = P8 | (Qa | (Qc | (Qe | P6)))
	Qg = eN - -64
	if Qg != cg+PU {
		P6 = Qf
		eN = Qg
		goto nL
	}
	bl = Qf
	goto m
nG:
	sw = br
	P5 = cg
	goto nK
nI:
	P0 = int32(1024) << (uint(PZ) % 32)
	goto nJ
nM:
	P8 = int32(1024) << (uint(P7) % 32)
	goto nN
nO:
	Qa = int32(1024) << (uint(P9) % 32)
	goto nP
nQ:
	Qc = int32(1024) << (uint(Qb) % 32)
	goto nR
nS:
	Qe = int32(1024) << (uint(Qd) % 32)
	goto nT
nx:
	sy = br
	Qm = cg
	goto nA
ny:
	bbH = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	if bbH != 0 {
		goto nU
	}
	Qk = 4194304
nV:
	Ql = int32(int64(int32(1024)<<(uint(Qj)%32))|int64(Qk)) | br
	goto nz
nU:
	Qk = 8388608
	goto nV
nC:
	bbI = *(*int32)(unsafe.Add(a, uint32(eO+20)))
	if bbI != 0 {
		goto nW
	}
	Qo = 4194304
nX:
	sA = int32(int64(int32(1024)<<(uint(Qn)%32))|int64(Qo)) | sz
	goto nD
nW:
	Qo = 8388608
	goto nX
nE:
	bbJ = *(*int32)(unsafe.Add(a, uint32(eO+44)))
	if bbJ != 0 {
		goto nY
	}
	Qq = 4194304
nZ:
	sB = int32(int64(int32(1024)<<(uint(Qp)%32))|int64(Qq)) | sA
	goto nF
nY:
	Qq = 8388608
	goto nZ
ns:
	Qt = -2147483584
	goto nt
gi:
	bbO = int32(*(*uint8)(unsafe.Add(a, uint32(Qw)+28)))
	Qx = 2
	Qy = int32(uint32(bbO)>>(uint(Qx)%32)) & 3
	if Qy == Qx {
		goto n0
	}
	Qz = -520093697
n1:
	if Qy != 0 {
		goto n2
	}
	sC = 0
n3:
	if j9 != sC {
		sD = sC
		goto gj
	}
	goto Q
n0:
	Qz = -1067384704
	goto n1
n2:
	sC = Qz
	goto n3
gk:
	Fn9384(m, l0, l2, ch)
	a = m.M
	bbP = m.ExcPending
	if bbP == 0 {
		goto c
	}
b:
	return 0
gm:
	bbT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bbU = *(*int32)(unsafe.Add(a, uint32(cN)+48))
	QF = *(*int32)(unsafe.Add(a, uint32(bbT+bbU*56)+20))
	if QF == 0 {
		goto b8
	}
	bbV = *(*int32)(unsafe.Add(a, uint32(cN)+64))
	QG = QF
	ka = 0
n4:
	bbW = *(*int32)(unsafe.Add(a, uint32(bbV+ka)))
	if ch == bbW {
		bbX = *(*int32)(unsafe.Add(a, uint32(cN)+56))
		QI = bbX + ka
		goto gn
	}
	QH = QG - 1
	if QH != 0 {
		QG = QH
		ka = ka + 4
		goto n4
	}
	goto b8
gp:
	QL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bbZ = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kb = QK
n5:
	O = bbZ + kb*36
	sE = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if 0 <= sE {
		goto n6
	}
n7:
	sF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if 0 <= sF {
		goto n8
	}
n9:
	sG = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if 0 <= sG {
		goto oa
	}
ob:
	bb3 = int32(*(*uint8)(unsafe.Add(a, uint32(QL+kb*28)+24)))
	if bb3 == 137 {
		goto oc
	}
	QS = kb + 1
	bb6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bb6) <= uint32(QS) {
		goto at
	}
	bb7 = int32(*(*uint8)(unsafe.Add(a, uint32(QL+QS*28)+24)))
	if bb7 != 137 {
		goto at
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if 0 <= sJ {
		goto od
	}
oe:
	sK = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if 0 <= sK {
		goto of
	}
og:
	QV = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if QV < 0 {
		goto at
	}
	sL = QV
oh:
	QW = l3 + int32(uint32(sL)>>3)&536870908
	bca = *(*int32)(unsafe.Add(a, uint32(QW)))
	*(*int32)(unsafe.Add(a, uint32(QW))) = int32(int64(bca) | int64(int32(1)<<(uint(sL)%32)))
at:
	bcb = *(*int32)(unsafe.Add(a, uint32(O)))
	if ch != bcb {
		goto oi
	}
	QY = 24
oj:
	QZ = *(*int32)(unsafe.Add(a, uint32(QY+O)))
	if 0 <= QZ {
		kb = QZ
		goto n5
	}
	goto Q
n6:
	QM = l3 + int32(uint32(sE)>>3)&536870908
	bb0 = *(*int32)(unsafe.Add(a, uint32(QM)))
	*(*int32)(unsafe.Add(a, uint32(QM))) = int32(int64(bb0) | int64(int32(1)<<(uint(sE)%32)))
	goto n7
n8:
	QN = l3 + int32(uint32(sF)>>3)&536870908
	bb1 = *(*int32)(unsafe.Add(a, uint32(QN)))
	*(*int32)(unsafe.Add(a, uint32(QN))) = int32(int64(bb1) | int64(int32(1)<<(uint(sF)%32)))
	goto n9
oa:
	QO = l3 + int32(uint32(sG)>>3)&536870908
	bb2 = *(*int32)(unsafe.Add(a, uint32(QO)))
	*(*int32)(unsafe.Add(a, uint32(QO))) = int32(int64(bb2) | int64(int32(1)<<(uint(sG)%32)))
	goto ob
oc:
	sH = *(*int32)(unsafe.Add(a, uint32(O-16)))
	if 0 <= sH {
		goto ok
	}
ol:
	sI = *(*int32)(unsafe.Add(a, uint32(O-24)))
	if 0 <= sI {
		goto om
	}
on:
	QR = *(*int32)(unsafe.Add(a, uint32(O-20)))
	if 0 <= QR {
		sL = QR
		goto oh
	}
	goto at
ok:
	QP = l3 + int32(uint32(sH)>>3)&536870908
	bb4 = *(*int32)(unsafe.Add(a, uint32(QP)))
	*(*int32)(unsafe.Add(a, uint32(QP))) = int32(int64(bb4) | int64(int32(1)<<(uint(sH)%32)))
	goto ol
om:
	QQ = l3 + int32(uint32(sI)>>3)&536870908
	bb5 = *(*int32)(unsafe.Add(a, uint32(QQ)))
	*(*int32)(unsafe.Add(a, uint32(QQ))) = int32(int64(bb5) | int64(int32(1)<<(uint(sI)%32)))
	goto on
od:
	QT = l3 + int32(uint32(sJ)>>3)&536870908
	bb8 = *(*int32)(unsafe.Add(a, uint32(QT)))
	*(*int32)(unsafe.Add(a, uint32(QT))) = int32(int64(bb8) | int64(int32(1)<<(uint(sJ)%32)))
	goto oe
of:
	QU = l3 + int32(uint32(sK)>>3)&536870908
	bb9 = *(*int32)(unsafe.Add(a, uint32(QU)))
	*(*int32)(unsafe.Add(a, uint32(QU))) = int32(int64(bb9) | int64(int32(1)<<(uint(sK)%32)))
	goto og
oi:
	bcc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bcc == ch {
		goto oo
	}
	QX = 32
op:
	QY = QX
	goto oj
oo:
	QX = 28
	goto op
gq:
	bcf = int32(*(*uint8)(unsafe.Add(a, uint32(Q1)+28)))
	Q2 = 2
	Q3 = int32(uint32(bcf)>>(uint(Q2)%32)) & 3
	if Q3 == Q2 {
		goto oq
	}
	Q4 = -520093697
or:
	if Q3 != 0 {
		goto os
	}
	sM = 0
ot:
	if kc != sM {
		sN = sM
		goto gr
	}
	goto R
oq:
	Q4 = -1067384704
	goto or
os:
	sM = Q4
	goto ot
gs:
	Fn9384(m, l0, l2, ci)
	a = m.M
	bcg = m.ExcPending
	if bcg != 0 {
		goto b
	}
	goto c
gu:
	bck = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bcl = *(*int32)(unsafe.Add(a, uint32(cO)+48))
	Ra = *(*int32)(unsafe.Add(a, uint32(bck+bcl*56)+20))
	if Ra == 0 {
		goto b9
	}
	bcm = *(*int32)(unsafe.Add(a, uint32(cO)+64))
	Rb = Ra
	kd = 0
ou:
	bcn = *(*int32)(unsafe.Add(a, uint32(bcm+kd)))
	if ci == bcn {
		bco = *(*int32)(unsafe.Add(a, uint32(cO)+56))
		Rd = bco + kd
		goto gv
	}
	Rc = Rb - 1
	if Rc != 0 {
		Rb = Rc
		kd = kd + 4
		goto ou
	}
	goto b9
gw:
	Rg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bcq = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ke = Rf
ov:
	P = bcq + ke*36
	sO = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if 0 <= sO {
		goto ow
	}
ox:
	sP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if 0 <= sP {
		goto oy
	}
oz:
	sQ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if 0 <= sQ {
		goto oA
	}
oB:
	bcu = int32(*(*uint8)(unsafe.Add(a, uint32(Rg+ke*28)+24)))
	if bcu == 137 {
		goto oC
	}
	Rn = ke + 1
	bcx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bcx) <= uint32(Rn) {
		goto au
	}
	bcy = int32(*(*uint8)(unsafe.Add(a, uint32(Rg+Rn*28)+24)))
	if bcy != 137 {
		goto au
	}
	sT = *(*int32)(unsafe.Add(a, uint32(P)+56))
	if 0 <= sT {
		goto oD
	}
oE:
	sU = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if 0 <= sU {
		goto oF
	}
oG:
	Rq = *(*int32)(unsafe.Add(a, uint32(P)+52))
	if Rq < 0 {
		goto au
	}
	sV = Rq
oH:
	Rr = l3 + int32(uint32(sV)>>3)&536870908
	bcB = *(*int32)(unsafe.Add(a, uint32(Rr)))
	*(*int32)(unsafe.Add(a, uint32(Rr))) = int32(int64(bcB) | int64(int32(1)<<(uint(sV)%32)))
au:
	bcC = *(*int32)(unsafe.Add(a, uint32(P)))
	if ci != bcC {
		goto oI
	}
	Rt = 24
oJ:
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt+P)))
	if 0 <= Ru {
		ke = Ru
		goto ov
	}
	goto R
ow:
	Rh = l3 + int32(uint32(sO)>>3)&536870908
	bcr = *(*int32)(unsafe.Add(a, uint32(Rh)))
	*(*int32)(unsafe.Add(a, uint32(Rh))) = int32(int64(bcr) | int64(int32(1)<<(uint(sO)%32)))
	goto ox
oy:
	Ri = l3 + int32(uint32(sP)>>3)&536870908
	bcs = *(*int32)(unsafe.Add(a, uint32(Ri)))
	*(*int32)(unsafe.Add(a, uint32(Ri))) = int32(int64(bcs) | int64(int32(1)<<(uint(sP)%32)))
	goto oz
oA:
	Rj = l3 + int32(uint32(sQ)>>3)&536870908
	bct = *(*int32)(unsafe.Add(a, uint32(Rj)))
	*(*int32)(unsafe.Add(a, uint32(Rj))) = int32(int64(bct) | int64(int32(1)<<(uint(sQ)%32)))
	goto oB
oC:
	sR = *(*int32)(unsafe.Add(a, uint32(P-16)))
	if 0 <= sR {
		goto oK
	}
oL:
	sS = *(*int32)(unsafe.Add(a, uint32(P-24)))
	if 0 <= sS {
		goto oM
	}
oN:
	Rm = *(*int32)(unsafe.Add(a, uint32(P-20)))
	if 0 <= Rm {
		sV = Rm
		goto oH
	}
	goto au
oK:
	Rk = l3 + int32(uint32(sR)>>3)&536870908
	bcv = *(*int32)(unsafe.Add(a, uint32(Rk)))
	*(*int32)(unsafe.Add(a, uint32(Rk))) = int32(int64(bcv) | int64(int32(1)<<(uint(sR)%32)))
	goto oL
oM:
	Rl = l3 + int32(uint32(sS)>>3)&536870908
	bcw = *(*int32)(unsafe.Add(a, uint32(Rl)))
	*(*int32)(unsafe.Add(a, uint32(Rl))) = int32(int64(bcw) | int64(int32(1)<<(uint(sS)%32)))
	goto oN
oD:
	Ro = l3 + int32(uint32(sT)>>3)&536870908
	bcz = *(*int32)(unsafe.Add(a, uint32(Ro)))
	*(*int32)(unsafe.Add(a, uint32(Ro))) = int32(int64(bcz) | int64(int32(1)<<(uint(sT)%32)))
	goto oE
oF:
	Rp = l3 + int32(uint32(sU)>>3)&536870908
	bcA = *(*int32)(unsafe.Add(a, uint32(Rp)))
	*(*int32)(unsafe.Add(a, uint32(Rp))) = int32(int64(bcA) | int64(int32(1)<<(uint(sU)%32)))
	goto oG
oI:
	bcD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bcD == ci {
		goto oO
	}
	Rs = 32
oP:
	Rt = Rs
	goto oJ
oO:
	Rs = 28
	goto oP
gx:
	bcG = int32(*(*uint8)(unsafe.Add(a, uint32(Rw)+28)))
	Rx = 2
	Ry = int32(uint32(bcG)>>(uint(Rx)%32)) & 3
	if Ry == Rx {
		goto oQ
	}
	Rz = -520093697
oR:
	if Ry != 0 {
		goto oS
	}
	sW = 0
oT:
	if kf != sW {
		sX = sW
		goto gy
	}
	goto S
oQ:
	Rz = -1067384704
	goto oR
oS:
	sW = Rz
	goto oT
gz:
	Fn9384(m, l0, l2, cj)
	a = m.M
	bcH = m.ExcPending
	if bcH != 0 {
		goto b
	}
	goto c
gB:
	bcL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bcM = *(*int32)(unsafe.Add(a, uint32(cP)+48))
	RF = *(*int32)(unsafe.Add(a, uint32(bcL+bcM*56)+20))
	if RF == 0 {
		goto ca
	}
	bcN = *(*int32)(unsafe.Add(a, uint32(cP)+64))
	RG = RF
	kg = 0
oU:
	bcO = *(*int32)(unsafe.Add(a, uint32(bcN+kg)))
	if cj == bcO {
		bcP = *(*int32)(unsafe.Add(a, uint32(cP)+56))
		RI = bcP + kg
		goto gC
	}
	RH = RG - 1
	if RH != 0 {
		RG = RH
		kg = kg + 4
		goto oU
	}
	goto ca
gD:
	RL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bcR = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kh = RK
oV:
	Q = bcR + kh*36
	sY = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if 0 <= sY {
		goto oW
	}
oX:
	sZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if 0 <= sZ {
		goto oY
	}
oZ:
	s0 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if 0 <= s0 {
		goto o0
	}
o1:
	bcV = int32(*(*uint8)(unsafe.Add(a, uint32(RL+kh*28)+24)))
	if bcV == 137 {
		goto o2
	}
	RS = kh + 1
	bcY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bcY) <= uint32(RS) {
		goto av
	}
	bcZ = int32(*(*uint8)(unsafe.Add(a, uint32(RL+RS*28)+24)))
	if bcZ != 137 {
		goto av
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	if 0 <= s3 {
		goto o3
	}
o4:
	s4 = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	if 0 <= s4 {
		goto o5
	}
o6:
	RV = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	if RV < 0 {
		goto av
	}
	s5 = RV
o7:
	RW = l3 + int32(uint32(s5)>>3)&536870908
	bc2 = *(*int32)(unsafe.Add(a, uint32(RW)))
	*(*int32)(unsafe.Add(a, uint32(RW))) = int32(int64(bc2) | int64(int32(1)<<(uint(s5)%32)))
av:
	bc3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cj != bc3 {
		goto o8
	}
	RY = 24
o9:
	RZ = *(*int32)(unsafe.Add(a, uint32(RY+Q)))
	if 0 <= RZ {
		kh = RZ
		goto oV
	}
	goto S
oW:
	RM = l3 + int32(uint32(sY)>>3)&536870908
	bcS = *(*int32)(unsafe.Add(a, uint32(RM)))
	*(*int32)(unsafe.Add(a, uint32(RM))) = int32(int64(bcS) | int64(int32(1)<<(uint(sY)%32)))
	goto oX
oY:
	RN = l3 + int32(uint32(sZ)>>3)&536870908
	bcT = *(*int32)(unsafe.Add(a, uint32(RN)))
	*(*int32)(unsafe.Add(a, uint32(RN))) = int32(int64(bcT) | int64(int32(1)<<(uint(sZ)%32)))
	goto oZ
o0:
	RO = l3 + int32(uint32(s0)>>3)&536870908
	bcU = *(*int32)(unsafe.Add(a, uint32(RO)))
	*(*int32)(unsafe.Add(a, uint32(RO))) = int32(int64(bcU) | int64(int32(1)<<(uint(s0)%32)))
	goto o1
o2:
	s1 = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	if 0 <= s1 {
		goto pa
	}
pb:
	s2 = *(*int32)(unsafe.Add(a, uint32(Q-24)))
	if 0 <= s2 {
		goto pc
	}
pd:
	RR = *(*int32)(unsafe.Add(a, uint32(Q-20)))
	if 0 <= RR {
		s5 = RR
		goto o7
	}
	goto av
pa:
	RP = l3 + int32(uint32(s1)>>3)&536870908
	bcW = *(*int32)(unsafe.Add(a, uint32(RP)))
	*(*int32)(unsafe.Add(a, uint32(RP))) = int32(int64(bcW) | int64(int32(1)<<(uint(s1)%32)))
	goto pb
pc:
	RQ = l3 + int32(uint32(s2)>>3)&536870908
	bcX = *(*int32)(unsafe.Add(a, uint32(RQ)))
	*(*int32)(unsafe.Add(a, uint32(RQ))) = int32(int64(bcX) | int64(int32(1)<<(uint(s2)%32)))
	goto pd
o3:
	RT = l3 + int32(uint32(s3)>>3)&536870908
	bc0 = *(*int32)(unsafe.Add(a, uint32(RT)))
	*(*int32)(unsafe.Add(a, uint32(RT))) = int32(int64(bc0) | int64(int32(1)<<(uint(s3)%32)))
	goto o4
o5:
	RU = l3 + int32(uint32(s4)>>3)&536870908
	bc1 = *(*int32)(unsafe.Add(a, uint32(RU)))
	*(*int32)(unsafe.Add(a, uint32(RU))) = int32(int64(bc1) | int64(int32(1)<<(uint(s4)%32)))
	goto o6
o8:
	bc4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bc4 == cj {
		goto pe
	}
	RX = 32
pf:
	RY = RX
	goto o9
pe:
	RX = 28
	goto pf
gE:
	bc7 = int32(*(*uint8)(unsafe.Add(a, uint32(R2)+28)))
	R3 = 2
	R4 = int32(uint32(bc7)>>(uint(R3)%32)) & 3
	if R4 == R3 {
		goto pg
	}
	R5 = -520093697
ph:
	if R4 != 0 {
		goto pi
	}
	s6 = 0
pj:
	if ki == s6 {
		b = c
		goto a
	}
	s7 = s6
	goto gF
pg:
	R5 = -1067384704
	goto ph
pi:
	s6 = R5
	goto pj
gG:
	Fn9384(m, l0, l2, ck)
	a = m.M
	bc8 = m.ExcPending
	if bc8 != 0 {
		goto b
	}
	goto c
gI:
	bdc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bdd = *(*int32)(unsafe.Add(a, uint32(cQ)+48))
	Sb = *(*int32)(unsafe.Add(a, uint32(bdc+bdd*56)+20))
	if Sb == 0 {
		goto cb
	}
	bde = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	Sc = Sb
	kj = 0
pk:
	bdf = *(*int32)(unsafe.Add(a, uint32(bde+kj)))
	if ck == bdf {
		bdg = *(*int32)(unsafe.Add(a, uint32(cQ)+56))
		Se = bdg + kj
		goto gJ
	}
	Sd = Sc - 1
	if Sd != 0 {
		Sc = Sd
		kj = kj + 4
		goto pk
	}
	goto cb
gK:
	Sh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bdi = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kk = Sg
pl:
	R = bdi + kk*36
	s8 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if 0 <= s8 {
		goto pm
	}
pn:
	s9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if 0 <= s9 {
		goto po
	}
pp:
	ta = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if 0 <= ta {
		goto pq
	}
pr:
	bdm = int32(*(*uint8)(unsafe.Add(a, uint32(Sh+kk*28)+24)))
	if bdm == 137 {
		goto ps
	}
	So = kk + 1
	bdp = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bdp) <= uint32(So) {
		goto aw
	}
	bdq = int32(*(*uint8)(unsafe.Add(a, uint32(Sh+So*28)+24)))
	if bdq != 137 {
		goto aw
	}
	td = *(*int32)(unsafe.Add(a, uint32(R)+56))
	if 0 <= td {
		goto pt
	}
pu:
	te = *(*int32)(unsafe.Add(a, uint32(R)+48))
	if 0 <= te {
		goto pv
	}
pw:
	Sr = *(*int32)(unsafe.Add(a, uint32(R)+52))
	if Sr < 0 {
		goto aw
	}
	tf = Sr
px:
	Ss = l3 + int32(uint32(tf)>>3)&536870908
	bdt = *(*int32)(unsafe.Add(a, uint32(Ss)))
	*(*int32)(unsafe.Add(a, uint32(Ss))) = int32(int64(bdt) | int64(int32(1)<<(uint(tf)%32)))
aw:
	bdu = *(*int32)(unsafe.Add(a, uint32(R)))
	if ck != bdu {
		goto py
	}
	Su = 24
pz:
	Sv = *(*int32)(unsafe.Add(a, uint32(Su+R)))
	if 0 <= Sv {
		kk = Sv
		goto pl
	}
	goto gL
pm:
	Si = l3 + int32(uint32(s8)>>3)&536870908
	bdj = *(*int32)(unsafe.Add(a, uint32(Si)))
	*(*int32)(unsafe.Add(a, uint32(Si))) = int32(int64(bdj) | int64(int32(1)<<(uint(s8)%32)))
	goto pn
po:
	Sj = l3 + int32(uint32(s9)>>3)&536870908
	bdk = *(*int32)(unsafe.Add(a, uint32(Sj)))
	*(*int32)(unsafe.Add(a, uint32(Sj))) = int32(int64(bdk) | int64(int32(1)<<(uint(s9)%32)))
	goto pp
pq:
	Sk = l3 + int32(uint32(ta)>>3)&536870908
	bdl = *(*int32)(unsafe.Add(a, uint32(Sk)))
	*(*int32)(unsafe.Add(a, uint32(Sk))) = int32(int64(bdl) | int64(int32(1)<<(uint(ta)%32)))
	goto pr
ps:
	tb = *(*int32)(unsafe.Add(a, uint32(R-16)))
	if 0 <= tb {
		goto pA
	}
pB:
	tc = *(*int32)(unsafe.Add(a, uint32(R-24)))
	if 0 <= tc {
		goto pC
	}
pD:
	Sn = *(*int32)(unsafe.Add(a, uint32(R-20)))
	if 0 <= Sn {
		tf = Sn
		goto px
	}
	goto aw
pA:
	Sl = l3 + int32(uint32(tb)>>3)&536870908
	bdn = *(*int32)(unsafe.Add(a, uint32(Sl)))
	*(*int32)(unsafe.Add(a, uint32(Sl))) = int32(int64(bdn) | int64(int32(1)<<(uint(tb)%32)))
	goto pB
pC:
	Sm = l3 + int32(uint32(tc)>>3)&536870908
	bdo = *(*int32)(unsafe.Add(a, uint32(Sm)))
	*(*int32)(unsafe.Add(a, uint32(Sm))) = int32(int64(bdo) | int64(int32(1)<<(uint(tc)%32)))
	goto pD
pt:
	Sp = l3 + int32(uint32(td)>>3)&536870908
	bdr = *(*int32)(unsafe.Add(a, uint32(Sp)))
	*(*int32)(unsafe.Add(a, uint32(Sp))) = int32(int64(bdr) | int64(int32(1)<<(uint(td)%32)))
	goto pu
pv:
	Sq = l3 + int32(uint32(te)>>3)&536870908
	bds = *(*int32)(unsafe.Add(a, uint32(Sq)))
	*(*int32)(unsafe.Add(a, uint32(Sq))) = int32(int64(bds) | int64(int32(1)<<(uint(te)%32)))
	goto pw
py:
	bdv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if bdv == ck {
		goto pE
	}
	St = 32
pF:
	Su = St
	goto pz
pE:
	St = 28
	goto pF
cj:
	hn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hn < 0 {
		goto ck
	}
	a7y = jz & -268435457
	if jz&1024 != 0 {
		goto pG
	}
	jA = a7y
pH:
	if jA&1073741824 != 0 {
		goto pI
	}
	a7z = jA
pJ:
	a7A = h + hn<<5
	a7B = *(*int32)(unsafe.Add(a, uint32(a7A)))
	bVB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bVB) <= uint32(a7B) {
		goto pK
	}
	ho = a7z
pL:
	bVC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a7B < bVC {
		goto pM
	}
	a7N = d + hn*24
	a7O = *(*int32)(unsafe.Add(a, uint32(a7N)))
	if a7O == ho {
		goto ck
	}
	Kq = ho
	a7P = a7O
	a7Q = a7N
pN:
	if a7P&(Kq^-1) != 0 {
		goto pO
	}
	*(*int32)(unsafe.Add(a, uint32(a7Q))) = Kq
	Fn9396(m, l0, l2, l3, hn)
	a = m.M
ck:
	hp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if hp < 0 {
		b = c
		goto a
	}
	a7R = 1024
	a7S = jz | f&a7R
	a7T = a7S & -268435457
	if a7S&a7R != 0 {
		goto pP
	}
	jB = a7T
pQ:
	if jB&1073741824 != 0 {
		goto pR
	}
	a7U = jB
pS:
	a7V = h + hp<<5
	a7W = *(*int32)(unsafe.Add(a, uint32(a7V)))
	bVF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bVF) <= uint32(a7W) {
		goto pT
	}
	hq = a7U
pU:
	bVG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a7W < bVG {
		goto pV
	}
	a78 = d + hp*24
	a79 = *(*int32)(unsafe.Add(a, uint32(a78)))
	if a79 == hq {
		b = c
		goto a
	}
	Ks = hq
	a8a = a79
	a8b = a78
pW:
	if a8a&(Ks^-1) != 0 {
		goto pX
	}
	*(*int32)(unsafe.Add(a, uint32(a8b))) = Ks
	Fn9396(m, l0, l2, l3, hp)
	a = m.M
	b = c
	goto a
eR:
	jz = fq | 16
	goto cj
cl:
	hl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if hl < 0 {
		b = c
		goto a
	}
	a7f = qx & 1879048191
	if qx&1024 != 0 {
		goto pY
	}
	jy = a7f
pZ:
	if jy&1073741824 != 0 {
		goto p0
	}
	a7g = jy
p1:
	a7h = h + hl<<5
	a7i = *(*int32)(unsafe.Add(a, uint32(a7h)))
	bVx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bVx) <= uint32(a7i) {
		goto p2
	}
	hm = a7g
p3:
	bVy = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a7i < bVy {
		goto p4
	}
	a7u = d + hl*24
	a7v = *(*int32)(unsafe.Add(a, uint32(a7u)))
	if a7v == hm {
		b = c
		goto a
	}
	Ko = hm
	a7w = a7v
	a7x = a7u
p5:
	if a7w&(Ko^-1) != 0 {
		goto p6
	}
	*(*int32)(unsafe.Add(a, uint32(a7x))) = Ko
	Fn9396(m, l0, l2, l3, hl)
	a = m.M
	b = c
	goto a
cm:
	qx = fs | 16
	goto cl
eS:
	if Km < 0 {
		b = c
		goto a
	}
	qw = d + Km*24
	a7e = int32(*(*uint8)(unsafe.Add(a, uint32(qw)+4)))
	bVu = *(*int32)(unsafe.Add(a, uint32(qw)+20))
	if bVu|a7e&2 == 0 {
		b = c
		goto a
	}
	bVv = a7e & 253
	*(*uint8)(unsafe.Add(a, uint32(qw)+4)) = uint8(bVv)
	*(*int32)(unsafe.Add(a, uint32(qw)+20)) = 0
	bVw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bVw)
	a = m.M
	b = c
	goto a
p:
	hk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hk < 0 {
		b = c
		goto a
	}
	a63 = h + hk<<5
	a64 = *(*int32)(unsafe.Add(a, uint32(a63)))
	bVq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a64 < bVq {
		goto p7
	}
	a7a = d + hk*24
	a7b = *(*int32)(unsafe.Add(a, uint32(a7a)))
	bVs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a64) < uint32(bVs) {
		goto p8
	}
	Kk = cB
p9:
	if a7b == Kk {
		b = c
		goto a
	}
	Kl = Kk
	a7c = a7b
	a7d = a7a
qa:
	if a7c&(Kl^-1) != 0 {
		goto qb
	}
	*(*int32)(unsafe.Add(a, uint32(a7d))) = Kl
	Fn9396(m, l0, l2, l3, hk)
	a = m.M
	b = c
	goto a
ax:
	a61 = -1073741568
	bVm = *(*int32)(unsafe.Add(a, uint32(hj)+188))
	if bVm != 0 {
		cB = a61
		goto p
	}
	bVn = *(*int32)(unsafe.Add(a, uint32(hj)+252))
	if bVn != 0 {
		cB = a61
		goto p
	}
	bVo = *(*int32)(unsafe.Add(a, uint32(hj)+240))
	bVp = *(*int32)(unsafe.Add(a, uint32(bVo)+64))
	if bVp == 7274 {
		goto qc
	}
	a62 = -1073741568
qd:
	cB = a62
	goto p
w:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	bVb = base.B2i32(he != 98)
	if he != 98 {
		goto qe
	}
	cd = f&-67 | 2
qf:
	bVc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	switch he - 81 {
	case 0, 9:
		a6t = -520094722
		a6u = f
		qt = aXT
		goto qg
	default:
	}
	if he != 98 {
		goto qh
	}
	a6s = -520094722
qi:
	a6t = a6s
	a6u = cd
	qt = bVb
qg:
	Ka = a6u << 23 >> 31 & a6t
	if cd&128 != 0 {
		goto qj
	}
	a6z = Ka
qk:
	Kc = qt & 1
	if Kc != 0 {
		goto ql
	}
	a6A = 2
qm:
	if cd&7 != 0 {
		goto qn
	}
	a6B = 0
qo:
	if Kc != 0 {
		goto qp
	}
	a6C = 1073741888
qq:
	Kd = a6z | (a6B | cd<<25>>31&a6C)
	Ke = Kd | 2
	if Kc != 0 {
		goto qr
	}
	a6D = Ke
qs:
	if cd&568 != 0 {
		goto qt
	}
	Kf = Kd
qu:
	if f&568 != 0 {
		goto qv
	}
	a6E = Kf
qw:
	if he != 93 {
		goto qx
	}
	Kg = a6E
qy:
	if f&64 != 0 {
		goto qz
	}
	a6F = Kg
qA:
	if he != 90 {
		goto qB
	}
	hg = a6F
qC:
	if -1073741825 < hg {
		jw = hg
		goto cn
	}
	bVe = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	if bVe != 2 {
		jw = hg
		goto cn
	}
	bVf = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	bVg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6G = *(*int32)(unsafe.Add(a, uint32(bVf+bVg<<5)+12))
	if 0 <= a6G {
		goto qD
	}
qE:
	jw = hg | 1073741824
cn:
	hh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hh < 0 {
		b = c
		goto a
	}
	a6I = jw & -268435457
	if jw&1024 != 0 {
		goto qF
	}
	jx = a6I
qG:
	if jx&1073741824 != 0 {
		goto qH
	}
	a6J = jx
qI:
	a6K = h + hh<<5
	a6L = *(*int32)(unsafe.Add(a, uint32(a6K)))
	bVi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bVi) <= uint32(a6L) {
		goto qJ
	}
	hi = a6J
qK:
	bVj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a6L < bVj {
		goto qL
	}
	a6X = d + hh*24
	a6Y = *(*int32)(unsafe.Add(a, uint32(a6X)))
	if a6Y == hi {
		b = c
		goto a
	}
	Ki = hi
	a6Z = a6Y
	a60 = a6X
qM:
	if a6Z&(Ki^-1) == 0 {
		goto qN
	}
	Fn9384(m, l0, l2, hh)
	a = m.M
	bVl = m.ExcPending
	if bVl != 0 {
		goto b
	}
	goto c
q:
	if cc&551551104 == 128 {
		goto qO
	}
qP:
	a52 = cc & -268435457
	if cc&1024 != 0 {
		goto qQ
	}
	ju = a52
qR:
	a53 = h + gA<<5
	a54 = *(*int32)(unsafe.Add(a, uint32(a53)))
	bUX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bUX) <= uint32(a54) {
		goto qS
	}
	a55 = ju | -2147483648
qT:
	if ju&1073741824 != 0 {
		goto qU
	}
	hd = ju
qV:
	bUY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a54 < bUY {
		goto qW
	}
	a6h = d + gA*24
	a6i = *(*int32)(unsafe.Add(a, uint32(a6h)))
	if a6i == hd {
		goto eT
	}
	J5 = hd
	a6j = a6i
	a6k = a6h
qX:
	if a6j&(J5^-1) != 0 {
		goto qY
	}
	*(*int32)(unsafe.Add(a, uint32(a6k))) = J5
	Fn9396(m, l0, l2, l3, gA)
	a = m.M
eT:
	a6l = *(*int32)(unsafe.Add(a, uint32(e)))
	if a6l < 0 {
		goto co
	}
	J6 = d + a6l*24
	bU1 = int32(*(*uint8)(unsafe.Add(a, uint32(J6)+1)))
	if bU1&1 == 0 {
		goto co
	}
	qr = *(*int32)(unsafe.Add(a, uint32(J6)+20))
	if qr == 0 {
		goto co
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jv = d + J7*24
	bU2 = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+1)))
	if bU2&4 != 0 {
		J9 = J7
		goto eU
	}
	if J7 < 0 {
		goto w
	}
	bU3 = int32(*(*uint8)(unsafe.Add(a, uint32(qr)+16)))
	J8 = 0
	bU4 = int32(*(*uint8)(unsafe.Add(a, uint32(J6)+4)))
	a6m = 2
	a6n = base.B2i32(bU3&32 == J8) & int32(uint32(bU4&a6m)>>1)
	bU5 = *(*int32)(unsafe.Add(a, uint32(jv)+20))
	a6o = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+4)))
	if a6n^base.B2i32(a6o&a6m == J8) != 0 {
		goto qZ
	}
	a6p = J8
q0:
	if a6p != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(jv)+20)) = qr
	if a6n != 0 {
		goto q1
	}
	a6q = 0
q2:
	bU6 = a6o&253 | a6q
	*(*uint8)(unsafe.Add(a, uint32(jv)+4)) = uint8(bU6)
q3:
	bVa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9396(m, l0, l2, l3, bVa)
	a = m.M
	goto w
eV:
	J2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a5U = *(*int32)(unsafe.Add(a, uint32(h+J2<<5)+12))
	a5V = 28
	bUT = base.I32_div_s(j2*a5V+rY, a5V)
	jt = a5U
	bo = (bn|2176)&(a5U>>31) | IN
q4:
	if jt < 0 {
		qp = bo
		goto eW
	}
	if jt != bUT+1 {
		goto q5
	}
	bUU = int32(*(*uint8)(unsafe.Add(a, uint32(NT+jt*28)+24)))
	switch bUU - 24 {
	case 0, 4, 8, 46, 57, 61, 64, 70, 93, 108, 109, 110, 111:
		hc = bo
		goto ay
	case 1, 2, 5, 7, 9, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 44, 45, 49, 50, 51, 52, 53, 54, 55, 56, 58, 59, 62, 65, 66, 67, 68, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 83, 84, 85, 86, 88, 89, 90, 91, 92, 94, 95, 96, 97, 98, 99, 102, 103, 104, 105, 106, 107, 112, 113, 114, 115, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160:
		goto q6
	default:
	case 6, 26, 42, 43, 47, 48, 82, 87, 100, 101, 116, 136, 161:
		goto q7
	case 10, 11, 12, 13:
		goto q8
	}
	hc = bo | (bn | 131200)
ay:
	J3 = NS + jt*36
	bUV = *(*int32)(unsafe.Add(a, uint32(J3)))
	if J2 != bUV {
		goto q9
	}
	a5Y = 24
ra:
	a5Z = *(*int32)(unsafe.Add(a, uint32(J3+a5Y)))
	if a5Z < 0 {
		jt = a5Z
		bo = hc
		goto q4
	}
	qp = hc | bn | 2095104
eW:
	if u == 93 {
		goto rb
	}
	a50 = qp & -536870913
rc:
	cc = a50
	goto q
eX:
	if u != 155 {
		cc = IN
		goto q
	}
	goto eV
mD:
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g9 < 0 {
		b = c
		goto a
	}
	a5t = h + g9<<5
	bUF = *(*int32)(unsafe.Add(a, uint32(a5t)))
	bUG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bUF < bUG {
		goto rd
	}
	a5w = -520095616
	a5x = d + g9*24
	a5y = *(*int32)(unsafe.Add(a, uint32(a5x)))
	if a5y == a5w {
		b = c
		goto a
	}
	JY = a5w
	a5z = a5x
	a5A = a5y
re:
	if a5A&(JY^-1) != 0 {
		goto rf
	}
	*(*int32)(unsafe.Add(a, uint32(a5z))) = JY
	Fn9396(m, l0, l2, l3, g9)
	a = m.M
	b = c
	goto a
ms:
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g8 < 0 {
		b = c
		goto a
	}
	a5i = h + g8<<5
	bUB = *(*int32)(unsafe.Add(a, uint32(a5i)))
	bUC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bUB < bUC {
		goto rg
	}
	a5o = 16
	a5p = d + g8*24
	a5q = *(*int32)(unsafe.Add(a, uint32(a5p)))
	if a5q == a5o {
		b = c
		goto a
	}
	JW = a5o
	a5r = a5p
	a5s = a5q
rh:
	if a5s&(JW^-1) != 0 {
		goto ri
	}
	*(*int32)(unsafe.Add(a, uint32(a5r))) = JW
	Fn9396(m, l0, l2, l3, g8)
	a = m.M
	b = c
	goto a
lW:
	bUv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bUv < 0 {
		b = c
		goto a
	}
	a4V = Fn9387(m, l1, l0, g)
	a = m.M
	if a4V == 0 {
		goto o
	}
	bVU = *(*int64)(unsafe.Add(a, uint32(a4V)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = bVU
	JS = Fn9383(m, l1, i+88, i+104)
	a = m.M
	bUw = m.ExcPending
	if bUw != 0 {
		goto b
	}
	if JS&256 != 0 {
		goto o
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g7 < 0 {
		b = c
		goto a
	}
	a4W = JS & 126
	a4X = JS & 64
	if a4X != 0 {
		goto rj
	}
	qn = a4W
rk:
	a4Y = h + g7<<5
	a4Z = *(*int32)(unsafe.Add(a, uint32(a4Y)))
	bUx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a40 = base.B2i32(qn&1073741824 == 0) | base.B2i32(uint32(bUx) <= uint32(a4Z))
	if a40 != 0 {
		goto rl
	}
	jr = qn | -2147483648
rm:
	bUy = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a4Z < bUy {
		goto rn
	}
	a5e = d + g7*24
	a5f = *(*int32)(unsafe.Add(a, uint32(a5e)))
	if a5f == jr {
		b = c
		goto a
	}
	JU = jr
	a5g = a5f
	a5h = a5e
ro:
	if a5g&(JU^-1) == 0 {
		goto rp
	}
	Fn9384(m, l0, l2, g7)
	a = m.M
	bUA = m.ExcPending
	if bUA != 0 {
		goto b
	}
	goto c
mk:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cA < 0 {
		b = c
		goto a
	}
	a4H = h + cA<<5
	bUo = *(*int32)(unsafe.Add(a, uint32(a4H)))
	bUp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bUo < bUp {
		goto rq
	}
	a4N = -1073741568
	a4O = d + cA*24
	a4P = *(*int32)(unsafe.Add(a, uint32(a4O)))
	if a4P == a4N {
		JR = cA
		goto eY
	}
	JQ = a4N
	a4Q = a4O
	a4R = a4P
rr:
	if a4R&(JQ^-1) != 0 {
		goto rs
	}
	*(*int32)(unsafe.Add(a, uint32(a4Q))) = JQ
	Fn9396(m, l0, l2, l3, cA)
	a = m.M
	a4S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a4S < 0 {
		b = c
		goto a
	}
	JR = a4S
eY:
	qm = d + JR*24
	a4T = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+4)))
	a4U = *(*int32)(unsafe.Add(a, _consts[4]))
	bUs = *(*int32)(unsafe.Add(a, uint32(qm)+20))
	if base.B2i32(a4T&2 == 0)&base.B2i32(a4U == bUs) != 0 {
		b = c
		goto a
	}
	bUt = a4T & 253
	*(*uint8)(unsafe.Add(a, uint32(qm)+4)) = uint8(bUt)
	*(*int32)(unsafe.Add(a, uint32(qm)+20)) = a4U
	bUu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bUu)
	a = m.M
	b = c
	goto a
mz:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g6 < 0 {
		b = c
		goto a
	}
	a4w = h + g6<<5
	bUk = *(*int32)(unsafe.Add(a, uint32(a4w)))
	bUl = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bUk < bUl {
		goto rt
	}
	a4C = 12
	a4D = d + g6*24
	a4E = *(*int32)(unsafe.Add(a, uint32(a4D)))
	if a4E == a4C {
		b = c
		goto a
	}
	JO = a4C
	a4F = a4D
	a4G = a4E
ru:
	if a4G&(JO^-1) != 0 {
		goto rv
	}
	*(*int32)(unsafe.Add(a, uint32(a4F))) = JO
	Fn9396(m, l0, l2, l3, g6)
	a = m.M
	b = c
	goto a
mo:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g5 < 0 {
		b = c
		goto a
	}
	a4l = h + g5<<5
	bUg = *(*int32)(unsafe.Add(a, uint32(a4l)))
	bUh = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bUg < bUh {
		goto rw
	}
	a4r = -2147483584
	a4s = d + g5*24
	a4t = *(*int32)(unsafe.Add(a, uint32(a4s)))
	if a4t == a4r {
		b = c
		goto a
	}
	JM = a4r
	a4u = a4s
	a4v = a4t
rx:
	if a4v&(JM^-1) != 0 {
		goto ry
	}
	*(*int32)(unsafe.Add(a, uint32(a4u))) = JM
	Fn9396(m, l0, l2, l3, g5)
	a = m.M
	b = c
	goto a
mj:
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g3 < 0 {
		goto cp
	}
	a3Z = h + g3<<5
	bT8 = *(*int32)(unsafe.Add(a, uint32(a3Z)))
	bT9 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bT8 < bT9 {
		goto rz
	}
	a35 = -520093698
	a36 = d + g3*24
	a37 = *(*int32)(unsafe.Add(a, uint32(a36)))
	if a37 == a35 {
		goto cp
	}
	JI = a35
	a38 = a36
	a39 = a37
rA:
	if a39&(JI^-1) != 0 {
		goto rB
	}
	*(*int32)(unsafe.Add(a, uint32(a38))) = JI
	Fn9396(m, l0, l2, l3, g3)
	a = m.M
cp:
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g4 < 0 {
		b = c
		goto a
	}
	a4a = h + g4<<5
	bUc = *(*int32)(unsafe.Add(a, uint32(a4a)))
	bUd = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bUc < bUd {
		goto rC
	}
	a4g = -520093698
	a4h = d + g4*24
	a4i = *(*int32)(unsafe.Add(a, uint32(a4h)))
	if a4i == a4g {
		b = c
		goto a
	}
	JK = a4g
	a4j = a4h
	a4k = a4i
rD:
	if a4k&(JK^-1) != 0 {
		goto rE
	}
	*(*int32)(unsafe.Add(a, uint32(a4j))) = JK
	Fn9396(m, l0, l2, l3, g4)
	a = m.M
	b = c
	goto a
mh:
	if f&1024 != 0 {
		goto rF
	}
	bTK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bVT = *(*int64)(unsafe.Add(a, uint32(bTK-16)))
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = bVT
	a28 = Fn9383(m, l1, i+80, i+108)
	a = m.M
	bTL = m.ExcPending
	if bTL != 0 {
		goto b
	}
	a29 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	a3a = a28 | (f&33554432 | int32(uint32(a28)>>1)&base.B2i32(a29 == 8))
	if f&(a3a^-1) != 0 {
		goto rG
	}
	a3b = f
rH:
	jo = a3b & a3a
	a3c = a29
rI:
	if a3c&14 != 0 {
		goto rJ
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g1 < 0 {
		goto cq
	}
	a3B = jo & -268435457
	if jo&1024 != 0 {
		goto rK
	}
	jq = a3B
rL:
	if jq&1073741824 != 0 {
		goto rM
	}
	a3C = jq
rN:
	a3D = h + g1<<5
	a3E = *(*int32)(unsafe.Add(a, uint32(a3D)))
	bTX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bTX) <= uint32(a3E) {
		goto rO
	}
	g2 = a3C
rP:
	bTY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a3E < bTY {
		goto rQ
	}
	a3Q = d + g1*24
	a3R = *(*int32)(unsafe.Add(a, uint32(a3Q)))
	if a3R == g2 {
		goto cq
	}
	JG = g2
	a3S = a3R
	a3T = a3Q
rR:
	if a3S&(JG^-1) != 0 {
		goto rS
	}
	*(*int32)(unsafe.Add(a, uint32(a3T))) = JG
	Fn9396(m, l0, l2, l3, g1)
	a = m.M
cq:
	qi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	qj = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if qj != 0 {
		goto rT
	}
	if qi < 0 {
		b = c
		goto a
	}
	ql = d + qi*24
	a3Y = int32(*(*uint8)(unsafe.Add(a, uint32(ql)+4)))
	bT5 = *(*int32)(unsafe.Add(a, uint32(ql)+20))
	if bT5|a3Y&2 == 0 {
		b = c
		goto a
	}
	bT6 = a3Y & 253
	*(*uint8)(unsafe.Add(a, uint32(ql)+4)) = uint8(bT6)
	*(*int32)(unsafe.Add(a, uint32(ql)+20)) = 0
	bT7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bT7)
	a = m.M
	b = c
	goto a
mf:
	gY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gY < 0 {
		b = c
		goto a
	}
	a2X = h + gY<<5
	bTG = *(*int32)(unsafe.Add(a, uint32(a2X)))
	bTH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bTG < bTH {
		goto rU
	}
	a23 = 12
	a24 = d + gY*24
	a25 = *(*int32)(unsafe.Add(a, uint32(a24)))
	if a25 == a23 {
		b = c
		goto a
	}
	JC = a23
	a26 = a24
	a27 = a25
rV:
	if a27&(JC^-1) != 0 {
		goto rW
	}
	*(*int32)(unsafe.Add(a, uint32(a26))) = JC
	Fn9396(m, l0, l2, l3, gY)
	a = m.M
	b = c
	goto a
mg:
	gX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gX < 0 {
		b = c
		goto a
	}
	a2H = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2I = f<<1&2 | f
	a2J = a2H & a2I
	if a2J&512 != 0 {
		goto rX
	}
	a2K = 8
rY:
	if a2J != 0 {
		goto rZ
	}
	Jz = 0
r0:
	if (1022-a2H)&a2I != 0 {
		goto r1
	}
	qb = Jz
r2:
	a2L = h + gX<<5
	bTC = *(*int32)(unsafe.Add(a, uint32(a2L)))
	bTD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bTC < bTD {
		goto r3
	}
	a2T = d + gX*24
	a2U = *(*int32)(unsafe.Add(a, uint32(a2T)))
	if a2U == qb {
		b = c
		goto a
	}
	JA = qb
	a2V = a2U
	a2W = a2T
r4:
	if a2V&(JA^-1) != 0 {
		goto r5
	}
	*(*int32)(unsafe.Add(a, uint32(a2W))) = JA
	Fn9396(m, l0, l2, l3, gX)
	a = m.M
	b = c
	goto a
mB:
	gW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gW < 0 {
		b = c
		goto a
	}
	a2w = h + gW<<5
	bTy = *(*int32)(unsafe.Add(a, uint32(a2w)))
	bTz = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bTy < bTz {
		goto r6
	}
	a2C = -1073741760
	a2D = d + gW*24
	a2E = *(*int32)(unsafe.Add(a, uint32(a2D)))
	if a2E == a2C {
		b = c
		goto a
	}
	Jy = a2C
	a2F = a2D
	a2G = a2E
r7:
	if a2G&(Jy^-1) != 0 {
		goto r8
	}
	*(*int32)(unsafe.Add(a, uint32(a2F))) = Jy
	Fn9396(m, l0, l2, l3, gW)
	a = m.M
	b = c
	goto a
mA:
	gV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gV < 0 {
		b = c
		goto a
	}
	a2l = h + gV<<5
	bTu = *(*int32)(unsafe.Add(a, uint32(a2l)))
	bTv = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bTu < bTv {
		goto r9
	}
	a2r = -2147483584
	a2s = d + gV*24
	a2t = *(*int32)(unsafe.Add(a, uint32(a2s)))
	if a2t == a2r {
		b = c
		goto a
	}
	Jw = a2r
	a2u = a2s
	a2v = a2t
sa:
	if a2v&(Jw^-1) != 0 {
		goto sb
	}
	*(*int32)(unsafe.Add(a, uint32(a2u))) = Jw
	Fn9396(m, l0, l2, l3, gV)
	a = m.M
	b = c
	goto a
mt:
	gU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gU < 0 {
		b = c
		goto a
	}
	a2a = h + gU<<5
	bTq = *(*int32)(unsafe.Add(a, uint32(a2a)))
	bTr = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bTq < bTr {
		goto sc
	}
	a2g = -533727104
	a2h = d + gU*24
	a2i = *(*int32)(unsafe.Add(a, uint32(a2h)))
	if a2i == a2g {
		b = c
		goto a
	}
	Ju = a2g
	a2j = a2h
	a2k = a2i
sd:
	if a2k&(Ju^-1) != 0 {
		goto se
	}
	*(*int32)(unsafe.Add(a, uint32(a2j))) = Ju
	Fn9396(m, l0, l2, l3, gU)
	a = m.M
	b = c
	goto a
me:
	gT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gT < 0 {
		b = c
		goto a
	}
	a1Z = h + gT<<5
	bTm = *(*int32)(unsafe.Add(a, uint32(a1Z)))
	bTn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bTm < bTn {
		goto sf
	}
	a15 = 16
	a16 = d + gT*24
	a17 = *(*int32)(unsafe.Add(a, uint32(a16)))
	if a17 == a15 {
		b = c
		goto a
	}
	Js = a15
	a18 = a16
	a19 = a17
sg:
	if a19&(Js^-1) != 0 {
		goto sh
	}
	*(*int32)(unsafe.Add(a, uint32(a18))) = Js
	Fn9396(m, l0, l2, l3, gT)
	a = m.M
	b = c
	goto a
mv:
	Jm = Fn9416(m, l1, l0, g, i+104)
	a = m.M
	if Jm != 0 {
		goto si
	}
sj:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gQ < 0 {
		b = c
		goto a
	}
	a1s = h + gQ<<5
	bS9 = *(*int32)(unsafe.Add(a, uint32(a1s)))
	bTa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bS9 < bTa {
		goto sk
	}
	a1v = -521143298
	a1w = d + gQ*24
	a1x = *(*int32)(unsafe.Add(a, uint32(a1w)))
	if a1x == a1v {
		b = c
		goto a
	}
	Jo = a1v
	a1y = a1w
	a1z = a1x
sl:
	if a1z&(Jo^-1) == 0 {
		goto sm
	}
	Fn9384(m, l0, l2, gQ)
	a = m.M
	bTc = m.ExcPending
	if bTc != 0 {
		goto b
	}
	goto c
ma:
	gP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gP < 0 {
		b = c
		goto a
	}
	a1k = h + gP<<5
	bS4 = *(*int32)(unsafe.Add(a, uint32(a1k)))
	bS5 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bS4 < bS5 {
		goto sn
	}
	a1n = -521143298
	a1o = d + gP*24
	a1p = *(*int32)(unsafe.Add(a, uint32(a1o)))
	if a1p == a1n {
		b = c
		goto a
	}
	Jl = a1n
	a1q = a1o
	a1r = a1p
so:
	if a1r&(Jl^-1) != 0 {
		goto sp
	}
	*(*int32)(unsafe.Add(a, uint32(a1q))) = Jl
	Fn9396(m, l0, l2, l3, gP)
	a = m.M
	b = c
	goto a
mE:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cz < 0 {
		b = c
		goto a
	}
	a06 = h + cz<<5
	bSX = *(*int32)(unsafe.Add(a, uint32(a06)))
	bSY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bSX < bSY {
		goto sq
	}
	a1c = -1073741568
	a1d = d + cz*24
	a1e = *(*int32)(unsafe.Add(a, uint32(a1d)))
	if a1e == a1c {
		Jj = cz
		goto eZ
	}
	Ji = a1c
	a1f = a1d
	a1g = a1e
sr:
	if a1g&(Ji^-1) != 0 {
		goto ss
	}
	*(*int32)(unsafe.Add(a, uint32(a1f))) = Ji
	Fn9396(m, l0, l2, l3, cz)
	a = m.M
	a1h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a1h < 0 {
		b = c
		goto a
	}
	Jj = a1h
eZ:
	p7 = d + Jj*24
	a1i = int32(*(*uint8)(unsafe.Add(a, uint32(p7)+4)))
	a1j = *(*int32)(unsafe.Add(a, _consts[4]))
	bS1 = *(*int32)(unsafe.Add(a, uint32(p7)+20))
	if base.B2i32(a1i&2 == 0)&base.B2i32(a1j == bS1) != 0 {
		b = c
		goto a
	}
	bS2 = a1i & 253
	*(*uint8)(unsafe.Add(a, uint32(p7)+4)) = uint8(bS2)
	*(*int32)(unsafe.Add(a, uint32(p7)+20)) = a1j
	bS3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bS3)
	a = m.M
	b = c
	goto a
v:
	bSq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bSq < 0 {
		b = c
		goto a
	}
	bSr = *(*int32)(unsafe.Add(a, _consts[5]))
	a0v = *(*int32)(unsafe.Add(a, uint32(l0+132+bSr<<2)))
	if a0v == 0 {
		goto o
	}
	a0w = *(*int32)(unsafe.Add(a, uint32(a0v)+64))
	if a0w == 0 {
		goto o
	}
	bSs = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bSt = base.I32_div_s(g-bSs, int32(7))
	ez = *(*int32)(unsafe.Add(a, uint32(a0w+bSt)))
	if ez == 0 {
		goto o
	}
	I7 = 0
	jk = i + 104
	*(*int32)(unsafe.Add(a, uint32(jk))) = I7
	pY = i + 103
	*(*uint8)(unsafe.Add(a, uint32(pY))) = uint8(I7)
	gL = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	bSu = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if bSu == 1 {
		goto st
	}
	bSG = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+27)))
	if bSG != 0 {
		Jd = I7
		goto e0
	}
	bSH = *(*int32)(unsafe.Add(a, _consts[5]))
	p2 = *(*int32)(unsafe.Add(a, uint32(gL+bSH<<2+132)))
	if p2 == 0 {
		goto su
	}
	bSI = *(*int32)(unsafe.Add(a, uint32(p2)+88))
	*(*int32)(unsafe.Add(a, uint32(jk))) = bSI
	bSJ = int32(*(*uint8)(unsafe.Add(a, uint32(p2)+72)))
	a0G = 1
	bSK = int32(uint32(bSJ)>>(uint(a0G)%32)) & a0G
	*(*uint8)(unsafe.Add(a, uint32(pY))) = uint8(bSK)
	a0H = *(*int32)(unsafe.Add(a, uint32(p2)+68))
	if a0H != 0 {
		jl = a0H
		goto az
	}
	bSL = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+27)))
	Jd = bSL ^ 1
e0:
	p3 = Fn9390(m, gL, jk, pY, Jd&1)
	a = m.M
	bSM = m.ExcPending
	if bSM != 0 {
		goto b
	}
	bSN = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+27)))
	if bSN != 1 {
		jl = p3
		goto az
	}
	if p3&-1025 == 0 {
		jl = p3
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = 0
	jl = p3 | 1024
az:
	Je = jl
sv:
	gN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gN < 0 {
		goto cr
	}
	a0I = Je & -268435457
	if Je&1024 != 0 {
		goto sw
	}
	jm = a0I
sx:
	if jm&1073741824 != 0 {
		goto sy
	}
	a0J = jm
sz:
	a0K = h + gN<<5
	a0L = *(*int32)(unsafe.Add(a, uint32(a0K)))
	bSO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bSO) <= uint32(a0L) {
		goto sA
	}
	gO = a0J
sB:
	bSP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a0L < bSP {
		goto sC
	}
	a0X = d + gN*24
	a0Y = *(*int32)(unsafe.Add(a, uint32(a0X)))
	if a0Y == gO {
		goto cr
	}
	Jg = gO
	a0Z = a0Y
	a00 = a0X
sD:
	if a0Z&(Jg^-1) != 0 {
		goto sE
	}
	*(*int32)(unsafe.Add(a, uint32(a00))) = Jg
	Fn9396(m, l0, l2, l3, gN)
	a = m.M
cr:
	p5 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if p5 == 0 {
		b = c
		goto a
	}
	a01 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a01 < 0 {
		b = c
		goto a
	}
	bSR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+103)))
	bSS = int32(*(*uint8)(unsafe.Add(a, uint32(p5)+16)))
	a02 = 0
	a03 = bSR & base.B2i32(bSS&32 == a02)
	p6 = d + a01*24
	a04 = int32(*(*uint8)(unsafe.Add(a, uint32(p6)+4)))
	bST = *(*int32)(unsafe.Add(a, uint32(p6)+20))
	if (a03^base.B2i32(a04&2 == a02))&base.B2i32(p5 == bST) != 0 {
		b = c
		goto a
	}
	if a03 != 0 {
		goto sF
	}
	a05 = 0
sG:
	bSU = a04&253 | a05
	*(*uint8)(unsafe.Add(a, uint32(p6)+4)) = uint8(bSU)
	*(*int32)(unsafe.Add(a, uint32(p6)+20)) = p5
	bSV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bSV)
	a = m.M
	b = c
	goto a
mG:
	gF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gF < 0 {
		goto cs
	}
	bR8 = *(*int32)(unsafe.Add(a, uint32(e)))
	IY = *(*int32)(unsafe.Add(a, uint32(d+bR8*24)))
	if IY&1024 != 0 {
		goto sH
	}
	aZA = IY << 1 & -2147483648
sI:
	pS = aZA | IY&-268435457
	if pS&1073741824 != 0 {
		goto sJ
	}
	aZB = pS
sK:
	aZC = h + gF<<5
	aZD = *(*int32)(unsafe.Add(a, uint32(aZC)))
	bR9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bR9) <= uint32(aZD) {
		goto sL
	}
	gG = aZB
sM:
	bSa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aZD < bSa {
		goto sN
	}
	aZP = d + gF*24
	aZQ = *(*int32)(unsafe.Add(a, uint32(aZP)))
	if aZQ == gG {
		goto cs
	}
	I0 = gG
	aZR = aZQ
	aZS = aZP
sO:
	if aZR&(I0^-1) != 0 {
		goto sP
	}
	*(*int32)(unsafe.Add(a, uint32(aZS))) = I0
	Fn9396(m, l0, l2, l3, gF)
	a = m.M
cs:
	gH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if gH < 0 {
		goto ct
	}
	bSd = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	bSe = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I1 = *(*int32)(unsafe.Add(a, uint32(bSd+bSe*24)))
	if I1&1024 != 0 {
		goto sQ
	}
	aZT = I1 << 1 & -2147483648
sR:
	pU = aZT | I1&-268435457
	if pU&1073741824 != 0 {
		goto sS
	}
	aZU = pU
sT:
	aZV = h + gH<<5
	aZW = *(*int32)(unsafe.Add(a, uint32(aZV)))
	bSf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bSf) <= uint32(aZW) {
		goto sU
	}
	gI = aZU
sV:
	bSg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aZW < bSg {
		goto sW
	}
	aZ8 = d + gH*24
	aZ9 = *(*int32)(unsafe.Add(a, uint32(aZ8)))
	if aZ9 == gI {
		goto ct
	}
	I3 = gI
	a0a = aZ9
	a0b = aZ8
sX:
	if a0a&(I3^-1) != 0 {
		goto sY
	}
	*(*int32)(unsafe.Add(a, uint32(a0b))) = I3
	Fn9396(m, l0, l2, l3, gH)
	a = m.M
ct:
	bSj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if bSj != 207 {
		goto v
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if gJ < 0 {
		goto v
	}
	bSk = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	bSl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	I4 = *(*int32)(unsafe.Add(a, uint32(bSk+bSl*24)))
	if I4&1024 != 0 {
		goto sZ
	}
	a0c = I4 << 1 & -2147483648
s0:
	pW = a0c | I4&-268435457
	if pW&1073741824 != 0 {
		goto s1
	}
	a0d = pW
s2:
	a0e = h + gJ<<5
	a0f = *(*int32)(unsafe.Add(a, uint32(a0e)))
	bSm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bSm) <= uint32(a0f) {
		goto s3
	}
	gK = a0d
s4:
	bSn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a0f < bSn {
		goto s5
	}
	a0r = d + gJ*24
	a0s = *(*int32)(unsafe.Add(a, uint32(a0r)))
	if a0s == gK {
		goto v
	}
	I6 = gK
	a0t = a0s
	a0u = a0r
s6:
	if a0t&(I6^-1) != 0 {
		goto s7
	}
	*(*int32)(unsafe.Add(a, uint32(a0u))) = I6
	Fn9396(m, l0, l2, l3, gJ)
	a = m.M
	goto v
mu:
	aY5 = Fn9387(m, l1, l0, g)
	a = m.M
	if aY5 == 0 {
		goto s8
	}
	bVR = *(*int64)(unsafe.Add(a, uint32(aY5)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = bVR
	bRP = Fn9383(m, l1, i - -64, i+108)
	a = m.M
	bRQ = m.ExcPending
	if bRQ != 0 {
		goto b
	}
	cy = bRP
s9:
	aY6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	switch aY6 - 173 {
	case 0, 3:
		goto ta
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	bRR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bRS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bRS&3 == 2 {
		goto tb
	}
	aY7 = 33555456
tc:
	ey = bRR
	IV = aY7 | cy
td:
	if ey < 0 {
		goto cu
	}
	aZc = IV & -268435457
	if IV&1024 != 0 {
		goto te
	}
	jj = aZc
tf:
	if jj&1073741824 != 0 {
		goto tg
	}
	aZd = jj
th:
	aZe = h + ey<<5
	aZf = *(*int32)(unsafe.Add(a, uint32(aZe)))
	bR0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bR0) <= uint32(aZf) {
		goto ti
	}
	gE = aZd
tj:
	bR1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aZf < bR1 {
		goto tk
	}
	aZr = d + ey*24
	aZs = *(*int32)(unsafe.Add(a, uint32(aZr)))
	if aZs == gE {
		goto cu
	}
	IX = gE
	aZt = aZs
	aZu = aZr
tl:
	if aZt&(IX^-1) != 0 {
		goto tm
	}
	*(*int32)(unsafe.Add(a, uint32(aZu))) = IX
	Fn9396(m, l0, l2, l3, ey)
	a = m.M
cu:
	pQ = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if pQ == 0 {
		b = c
		goto a
	}
	aZv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aZv < 0 {
		b = c
		goto a
	}
	bR4 = *(*int32)(unsafe.Add(a, uint32(pQ)+16))
	aZw = bR4 & 32
	pR = d + aZv*24
	aZx = int32(*(*uint8)(unsafe.Add(a, uint32(pR)+4)))
	bR5 = *(*int32)(unsafe.Add(a, uint32(pR)+20))
	if pQ == bR5 {
		goto tn
	}
to:
	if aZw != 0 {
		goto tp
	}
	aZz = 2
tq:
	bR6 = aZx&253 | aZz
	*(*uint8)(unsafe.Add(a, uint32(pR)+4)) = uint8(bR6)
	*(*int32)(unsafe.Add(a, uint32(pR)+20)) = pQ
	bR7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bR7)
	a = m.M
	b = c
	goto a
l9:
	bRq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bRq < 0 {
		b = c
		goto a
	}
	aYo = 0
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = aYo
	if f&767 != 0 {
		goto tr
	}
	aYp = aYo
ts:
	if ce != 0 {
		goto tt
	}
	IR = 0
tu:
	if f&256 != 0 {
		goto tv
	}
	aYq = ce
tw:
	if aYq != 0 {
		jg = IR
		goto cv
	}
	aYr = Fn9386(m, l0, l2, g, e)
	a = m.M
	if aYr == 0 {
		goto tx
	}
	bVQ = *(*int64)(unsafe.Add(a, uint32(aYr)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = bVQ
	bRr = Fn9383(m, l1, i+56, i+108)
	a = m.M
	bRs = m.ExcPending
	if bRs != 0 {
		goto b
	}
	be = bRr | IR
ty:
	aYs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	switch aYs - 82 {
	case 0, 9:
		goto tz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	bRt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bRt&3 == 2 {
		goto tA
	}
	aYt = 33555456
tB:
	jg = aYt | be
cv:
	gC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gC < 0 {
		goto cw
	}
	aYH = jg & -268435457
	if jg&1024 != 0 {
		goto tC
	}
	jh = aYH
tD:
	if jh&1073741824 != 0 {
		goto tE
	}
	aYI = jh
tF:
	aYJ = h + gC<<5
	aYK = *(*int32)(unsafe.Add(a, uint32(aYJ)))
	bRH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bRH) <= uint32(aYK) {
		goto tG
	}
	gD = aYI
tH:
	bRI = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aYK < bRI {
		goto tI
	}
	aYW = d + gC*24
	aYX = *(*int32)(unsafe.Add(a, uint32(aYW)))
	if aYX == gD {
		goto cw
	}
	IU = gD
	aYY = aYX
	aYZ = aYW
tJ:
	if aYY&(IU^-1) != 0 {
		goto tK
	}
	*(*int32)(unsafe.Add(a, uint32(aYZ))) = IU
	Fn9396(m, l0, l2, l3, gC)
	a = m.M
cw:
	pM = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if pM == 0 {
		b = c
		goto a
	}
	aY0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aY0 < 0 {
		b = c
		goto a
	}
	bRL = *(*int32)(unsafe.Add(a, uint32(pM)+16))
	aY1 = bRL & 32
	pN = d + aY0*24
	aY2 = int32(*(*uint8)(unsafe.Add(a, uint32(pN)+4)))
	bRM = *(*int32)(unsafe.Add(a, uint32(pN)+20))
	if pM == bRM {
		goto tL
	}
tM:
	if aY1 != 0 {
		goto tN
	}
	aY4 = 2
tO:
	bRN = aY2&253 | aY4
	*(*uint8)(unsafe.Add(a, uint32(pN)+4)) = uint8(bRN)
	*(*int32)(unsafe.Add(a, uint32(pN)+20)) = pM
	bRO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bRO)
	a = m.M
	b = c
	goto a
my:
	bRg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if bRg&16 != 0 {
		goto cx
	}
	aX9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aX9 < 0 {
		goto cx
	}
	pH = *(*int32)(unsafe.Add(a, uint32(hs)))
	if pH != 0 {
		goto tP
	}
	IO = 0
tQ:
	pI = 0
	bRi = base.B2i32(IO == pI)
	pJ = d + aX9*24
	aYa = int32(*(*uint8)(unsafe.Add(a, uint32(pJ)+4)))
	bRj = *(*int32)(unsafe.Add(a, uint32(pJ)+20))
	if bRi^base.B2i32(aYa&2 == pI) != 0 {
		goto tR
	}
	aYb = pI
tS:
	if aYb != 0 {
		goto cx
	}
	if IO == pI {
		goto tT
	}
	aYc = 0
tU:
	bRk = aYa&253 | aYc
	*(*uint8)(unsafe.Add(a, uint32(pJ)+4)) = uint8(bRk)
	*(*int32)(unsafe.Add(a, uint32(pJ)+20)) = pH
	bRl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bRl)
	a = m.M
cx:
	gB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gB < 0 {
		b = c
		goto a
	}
	aYd = h + gB<<5
	bRm = *(*int32)(unsafe.Add(a, uint32(aYd)))
	bRn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bRm < bRn {
		goto tV
	}
	aYj = -2147483392
	aYk = d + gB*24
	aYl = *(*int32)(unsafe.Add(a, uint32(aYk)))
	if aYl == aYj {
		b = c
		goto a
	}
	IQ = aYj
	aYm = aYk
	aYn = aYl
tW:
	if aYn&(IQ^-1) != 0 {
		goto tX
	}
	*(*int32)(unsafe.Add(a, uint32(aYm))) = IQ
	Fn9396(m, l0, l2, l3, gB)
	a = m.M
	b = c
	goto a
l8:
	aXT = 0
	gA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gA < aXT {
		goto w
	}
	ja = f & 1073741823
	switch u - 84 {
	case 0, 3, 9:
		goto tY
	case 1, 2, 4, 5, 6, 7, 8, 10, 11:
		cc = ja
		goto q
	case 12:
		goto tZ
	default:
	}
	if u != 155 {
		cc = ja
		goto q
	}
tY:
	if u == 93 {
		goto t0
	}
	aXU = f & 1073741688
t1:
	pG = f & 7
	if pG != 0 {
		goto t2
	}
	II = ja
t3:
	if f&192 == 0 {
		IJ = II
		goto e1
	}
	aXV = II | 1073741824
	if u != 93 {
		IJ = aXV
		goto e1
	}
	IJ = aXV | f&-2147483648
e1:
	aXW = 0
	if f&768 != 0 {
		goto t4
	}
	aXX = aXW
t5:
	if t == 0 {
		goto t6
	}
	if j&572 == 0 {
		jb = aXW
		goto e2
	}
	if pG != 0 {
		goto t7
	}
	IL = 0
t8:
	if f&128 == 0 {
		jb = IL
		goto e2
	}
	if f&538968064 != 0 {
		goto t9
	}
	aX0 = 4194304
ua:
	if f&12582912 != 0 {
		goto ub
	}
	aX1 = 6291456
uc:
	jb = aX1
e2:
	if j&64 == 0 {
		jc = jb
		goto cy
	}
	aX2 = jb | 8388608
	if bj != 0 {
		goto ud
	}
	if pG != 0 {
		goto ue
	}
	IM = aX2
uf:
	if f&128 == 0 {
		jc = IM
		goto cy
	}
	if f&538968064 != 0 {
		goto ug
	}
	aX3 = 4194304
uh:
	if f&12582912 != 0 {
		goto ui
	}
	aX4 = 6291456
uj:
	jc = IM | aX4
cy:
	if j&3 != 0 {
		goto uk
	}
	jd = jc
ul:
	if f&2097152 != 0 {
		goto um
	}
	aX5 = jd
un:
	if jd&8388608 != 0 {
		goto uo
	}
	aX6 = jd
up:
	bn = aX6
e3:
	IN = IJ | aXX
	if bn&14680064 == 0 {
		cc = IN
		goto q
	}
	aX7 = u - 84
	if uint32(aX7) <= 9 {
		goto uq
	}
	goto eX
l7:
	aW3 = j & 1024
	aW4 = f & 256
	if aW4 != 0 {
		goto ur
	}
	if t == 8 {
		goto us
	}
	aW6 = 0
ut:
	pA = aW6
uu:
	if f&128 != 0 {
		goto uv
	}
	pB = pA
	IA = 1
e4:
	gw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if gw < 0 {
		goto cz
	}
	aXb = pB & -268435457
	if pB&1024 != 0 {
		goto uw
	}
	i8 = aXb
ux:
	if i8&1073741824 != 0 {
		goto uy
	}
	aXc = i8
uz:
	aXd = h + gw<<5
	aXe = *(*int32)(unsafe.Add(a, uint32(aXd)))
	bQ0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bQ0) <= uint32(aXe) {
		goto uA
	}
	gx = aXc
uB:
	bQ1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aXe < bQ1 {
		goto uC
	}
	aXq = d + gw*24
	aXr = *(*int32)(unsafe.Add(a, uint32(aXq)))
	if aXr == gx {
		goto cz
	}
	IC = gx
	aXs = aXr
	aXt = aXq
uD:
	if aXs&(IC^-1) != 0 {
		goto uE
	}
	*(*int32)(unsafe.Add(a, uint32(aXt))) = IC
	Fn9396(m, l0, l2, l3, gw)
	a = m.M
cz:
	gy = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gy < 0 {
		b = c
		goto a
	}
	aXu = 0
	aXv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aXv < aXu {
		cw = aXu
		goto x
	}
	bQ4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	if bQ4 == 1 {
		goto uF
	}
	aXy = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aXy == 0 {
		goto uG
	}
	bRb = *(*int32)(unsafe.Add(a, uint32(aXy+aXv*24)))
	cw = bRb
x:
	if aW4 != 0 {
		goto uH
	}
	pE = cw
uI:
	if IA == 0 {
		goto uJ
	}
	IF = pE
uK:
	aXA = IF & -268435457
	if IF&1024 != 0 {
		goto uL
	}
	i9 = aXA
uM:
	if i9&1073741824 != 0 {
		goto uN
	}
	aXB = i9
uO:
	aXC = h + gy<<5
	aXD = *(*int32)(unsafe.Add(a, uint32(aXC)))
	bRc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bRc) <= uint32(aXD) {
		goto uP
	}
	gz = aXB
uQ:
	bRd = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aXD < bRd {
		goto uR
	}
	aXP = d + gy*24
	aXQ = *(*int32)(unsafe.Add(a, uint32(aXP)))
	if aXQ == gz {
		b = c
		goto a
	}
	IH = gz
	aXR = aXQ
	aXS = aXP
uS:
	if aXR&(IH^-1) != 0 {
		goto uT
	}
	*(*int32)(unsafe.Add(a, uint32(aXS))) = IH
	Fn9396(m, l0, l2, l3, gy)
	a = m.M
	b = c
	goto a
l6:
	gs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gs < 0 {
		goto U
	}
	if u == 125 {
		goto uU
	}
	aWb = f << 1 & -2147483648
uV:
	aWc = f | aWb
	aWd = aWc & -268435457
	if aWc&1024 != 0 {
		goto uW
	}
	i3 = aWd
uX:
	if i3&1073741824 != 0 {
		goto uY
	}
	aWe = i3
uZ:
	aWf = h + gs<<5
	aWg = *(*int32)(unsafe.Add(a, uint32(aWf)))
	bQw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bQw) <= uint32(aWg) {
		goto u0
	}
	gt = aWe
u1:
	bQx = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aWg < bQx {
		goto u2
	}
	aWs = d + gs*24
	aWt = *(*int32)(unsafe.Add(a, uint32(aWs)))
	if aWt == gt {
		goto e5
	}
	Im = gt
	aWu = aWt
	aWv = aWs
u3:
	if aWu&(Im^-1) != 0 {
		goto u4
	}
	*(*int32)(unsafe.Add(a, uint32(aWv))) = Im
	Fn9396(m, l0, l2, l3, gs)
	a = m.M
e5:
	aWw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aWw < 0 {
		goto cA
	}
	In = d + aWw*24
	bQA = int32(*(*uint8)(unsafe.Add(a, uint32(In)+1)))
	if bQA&1 == 0 {
		goto cA
	}
	pv = *(*int32)(unsafe.Add(a, uint32(In)+20))
	if pv == 0 {
		goto cA
	}
	Io = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i4 = d + Io*24
	bQB = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+1)))
	if bQB&4 != 0 {
		Iq = Io
		goto e6
	}
	if Io < 0 {
		goto U
	}
	bQC = int32(*(*uint8)(unsafe.Add(a, uint32(pv)+16)))
	Ip = 0
	bQD = int32(*(*uint8)(unsafe.Add(a, uint32(In)+4)))
	aWx = 2
	aWy = base.B2i32(bQC&32 == Ip) & int32(uint32(bQD&aWx)>>1)
	bQE = *(*int32)(unsafe.Add(a, uint32(i4)+20))
	aWz = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+4)))
	if aWy^base.B2i32(aWz&aWx == Ip) != 0 {
		goto u5
	}
	aWA = Ip
u6:
	if aWA != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i4)+20)) = pv
	if aWy != 0 {
		goto u7
	}
	aWB = 0
u8:
	bQF = aWz&253 | aWB
	*(*uint8)(unsafe.Add(a, uint32(i4)+4)) = uint8(bQF)
u9:
	bQJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9396(m, l0, l2, l3, bQJ)
	a = m.M
U:
	gu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gu < 0 {
		goto cB
	}
	bQK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if bQK == 125 {
		goto va
	}
	Ir = f&553646464 | -1073741824
vb:
	aWD = Ir | base.B2i32(f&639 != 0)
	if Ir&1024 != 0 {
		goto vc
	}
	i5 = aWD
vd:
	if i5&1073741824 != 0 {
		goto ve
	}
	aWE = i5
vf:
	aWF = h + gu<<5
	aWG = *(*int32)(unsafe.Add(a, uint32(aWF)))
	bQL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bQL) <= uint32(aWG) {
		goto vg
	}
	gv = aWE
vh:
	bQM = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aWG < bQM {
		goto vi
	}
	aWS = d + gu*24
	aWT = *(*int32)(unsafe.Add(a, uint32(aWS)))
	if aWT == gv {
		goto cB
	}
	It = gv
	aWU = aWT
	aWV = aWS
vj:
	if aWU&(It^-1) != 0 {
		goto vk
	}
	*(*int32)(unsafe.Add(a, uint32(aWV))) = It
	Fn9396(m, l0, l2, l3, gu)
	a = m.M
cB:
	aWW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aWW < 0 {
		goto cC
	}
	Iu = d + aWW*24
	bQP = int32(*(*uint8)(unsafe.Add(a, uint32(Iu)+1)))
	if bQP&1 == 0 {
		goto cC
	}
	py = *(*int32)(unsafe.Add(a, uint32(Iu)+20))
	if py == 0 {
		goto cC
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	i6 = d + Iv*24
	bQQ = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+1)))
	if bQQ&4 != 0 {
		Ix = Iv
		goto e7
	}
	if Iv < 0 {
		b = c
		goto a
	}
	bQR = int32(*(*uint8)(unsafe.Add(a, uint32(py)+16)))
	Iw = 0
	bQS = int32(*(*uint8)(unsafe.Add(a, uint32(Iu)+4)))
	aWX = 2
	aWY = base.B2i32(bQR&32 == Iw) & int32(uint32(bQS&aWX)>>1)
	bQT = *(*int32)(unsafe.Add(a, uint32(i6)+20))
	aWZ = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+4)))
	if aWY^base.B2i32(aWZ&aWX == Iw) != 0 {
		goto vl
	}
	aW0 = Iw
vm:
	if aW0 != 0 {
		b = c
		goto a
	}
	if aWY != 0 {
		goto vn
	}
	aW1 = 0
vo:
	bQU = aWZ&253 | aW1
	*(*uint8)(unsafe.Add(a, uint32(i6)+4)) = uint8(bQU)
	*(*int32)(unsafe.Add(a, uint32(i6)+20)) = py
	bQV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bQV)
	a = m.M
	b = c
	goto a
l5:
	gq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gq < 0 {
		b = c
		goto a
	}
	aVL = f & -268435457
	if f&1024 != 0 {
		goto vp
	}
	i1 = aVL
vq:
	if i1&1073741824 != 0 {
		goto vr
	}
	aVM = i1
vs:
	aVN = h + gq<<5
	aVO = *(*int32)(unsafe.Add(a, uint32(aVN)))
	bQh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bQh) <= uint32(aVO) {
		goto vt
	}
	gr = aVM
vu:
	bQi = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aVO < bQi {
		goto vv
	}
	aV0 = d + gq*24
	aV1 = *(*int32)(unsafe.Add(a, uint32(aV0)))
	if aV1 == gr {
		goto e8
	}
	Ig = gr
	aV2 = aV1
	aV3 = aV0
vw:
	if aV2&(Ig^-1) != 0 {
		goto vx
	}
	*(*int32)(unsafe.Add(a, uint32(aV3))) = Ig
	Fn9396(m, l0, l2, l3, gq)
	a = m.M
e8:
	aV4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV4 < 0 {
		goto cD
	}
	Ih = d + aV4*24
	bQl = int32(*(*uint8)(unsafe.Add(a, uint32(Ih)+1)))
	if bQl&1 == 0 {
		goto cD
	}
	ps = *(*int32)(unsafe.Add(a, uint32(Ih)+20))
	if ps == 0 {
		goto cD
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i2 = d + Ii*24
	bQm = int32(*(*uint8)(unsafe.Add(a, uint32(i2)+1)))
	if bQm&4 != 0 {
		Ik = Ii
		goto e9
	}
	if Ii < 0 {
		b = c
		goto a
	}
	bQn = int32(*(*uint8)(unsafe.Add(a, uint32(ps)+16)))
	Ij = 0
	bQo = int32(*(*uint8)(unsafe.Add(a, uint32(Ih)+4)))
	aV5 = 2
	aV6 = base.B2i32(bQn&32 == Ij) & int32(uint32(bQo&aV5)>>1)
	bQp = *(*int32)(unsafe.Add(a, uint32(i2)+20))
	aV7 = int32(*(*uint8)(unsafe.Add(a, uint32(i2)+4)))
	if aV6^base.B2i32(aV7&aV5 == Ij) != 0 {
		goto vy
	}
	aV8 = Ij
vz:
	if aV8 != 0 {
		b = c
		goto a
	}
	if aV6 != 0 {
		goto vA
	}
	aV9 = 0
vB:
	bQq = aV7&253 | aV9
	*(*uint8)(unsafe.Add(a, uint32(i2)+4)) = uint8(bQq)
	*(*int32)(unsafe.Add(a, uint32(i2)+20)) = ps
	bQr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9396(m, l0, l2, l3, bQr)
	a = m.M
	b = c
	goto a
mn:
	gn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gn < 0 {
		b = c
		goto a
	}
	bQc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bQc != 0 {
		goto vC
	}
	i0 = -520093697
vD:
	if i0&1073741824 != 0 {
		goto vE
	}
	aVt = i0
vF:
	aVu = h + gn<<5
	aVv = *(*int32)(unsafe.Add(a, uint32(aVu)))
	bQd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bQd) <= uint32(aVv) {
		goto vG
	}
	gp = aVt
vH:
	bQe = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aVv < bQe {
		goto vI
	}
	aVH = d + gn*24
	aVI = *(*int32)(unsafe.Add(a, uint32(aVH)))
	if aVI == gp {
		b = c
		goto a
	}
	Ie = gp
	aVJ = aVI
	aVK = aVH
vJ:
	if aVJ&(Ie^-1) != 0 {
		goto vK
	}
	*(*int32)(unsafe.Add(a, uint32(aVK))) = Ie
	Fn9396(m, l0, l2, l3, gn)
	a = m.M
	b = c
	goto a
mm:
	po = *(*int32)(unsafe.Add(a, uint32(d+sl*24)))
	if f&6291456 != 0 {
		goto vL
	}
	aU8 = po
vM:
	gl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gl < 0 {
		b = c
		goto a
	}
	aU9 = aU8 | f&10483712
	if f&256 != 0 {
		goto vN
	}
	Ia = aU9
vO:
	aVa = Ia & -268435457
	if Ia&1024 != 0 {
		goto vP
	}
	iZ = aVa
vQ:
	if iZ&1073741824 != 0 {
		goto vR
	}
	aVb = iZ
vS:
	aVc = h + gl<<5
	aVd = *(*int32)(unsafe.Add(a, uint32(aVc)))
	bP8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bP8) <= uint32(aVd) {
		goto vT
	}
	gm = aVb
vU:
	bP9 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aVd < bP9 {
		goto vV
	}
	aVp = d + gl*24
	aVq = *(*int32)(unsafe.Add(a, uint32(aVp)))
	if aVq == gm {
		b = c
		goto a
	}
	Ic = gm
	aVr = aVq
	aVs = aVp
vW:
	if aVr&(Ic^-1) != 0 {
		goto vX
	}
	*(*int32)(unsafe.Add(a, uint32(aVs))) = Ic
	Fn9396(m, l0, l2, l3, gl)
	a = m.M
	b = c
	goto a
l4:
	gh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gh < 0 {
		goto cE
	}
	if f&1 != 0 {
		goto vY
	}
	aUg = 1024
vZ:
	bPN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bPN&1 != 0 {
		iW = f&1073740798 | aUg
		goto cF
	}
	if f&-1073740800 == 1024 {
		iW = f<<1&2 | f&1073741822
		goto cF
	}
	if f&1024 != 0 {
		iW = f | -1073740800
		goto cF
	}
	iW = f<<1&-2147483648 | f
cF:
	aUh = iW & -268435457
	if iW&1024 != 0 {
		goto v0
	}
	iX = aUh
v1:
	if iX&1073741824 != 0 {
		goto v2
	}
	aUi = iX
v3:
	aUj = h + gh<<5
	aUk = *(*int32)(unsafe.Add(a, uint32(aUj)))
	bPO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bPO) <= uint32(aUk) {
		goto v4
	}
	gi = aUi
v5:
	bPP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aUk < bPP {
		goto v6
	}
	aUw = d + gh*24
	aUx = *(*int32)(unsafe.Add(a, uint32(aUw)))
	if aUx == gi {
		goto cE
	}
	H6 = gi
	aUy = aUx
	aUz = aUw
v7:
	if aUy&(H6^-1) != 0 {
		goto v8
	}
	*(*int32)(unsafe.Add(a, uint32(aUz))) = H6
	Fn9396(m, l0, l2, l3, gh)
	a = m.M
cE:
	gj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gj < 0 {
		b = c
		goto a
	}
	bPS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if bPS != 71 {
		goto v9
	}
	aUF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if aUF != 0 {
		goto wa
	}
	aUG = 1610612864
wb:
	aUH = 0
	aUI = aUF
	pl = aUG
wc:
	if aUI&255 == 0 {
		pm = pl
		goto fa
	}
	aUJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if j&639 != 0 {
		goto wd
	}
	aUK = aUJ
we:
	if aUK != 0 {
		pm = pl
		goto fa
	}
	bP2 = Fn9389(m, aUH, j, f, aUJ)
	a = m.M
	aUL = bP2 | pl
	bP3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bP3&1 != 0 {
		goto wf
	}
	aUM = aUL
wg:
	pm = aUM
fa:
	aUN = pm & -268435457
	if pm&1024 != 0 {
		goto wh
	}
	iY = aUN
wi:
	if iY&1073741824 != 0 {
		goto wj
	}
	aUO = iY
wk:
	aUP = h + gj<<5
	aUQ = *(*int32)(unsafe.Add(a, uint32(aUP)))
	bP4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bP4) <= uint32(aUQ) {
		goto wl
	}
	gk = aUO
wm:
	bP5 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aUQ < bP5 {
		goto wn
	}
	aU2 = d + gj*24
	aU3 = *(*int32)(unsafe.Add(a, uint32(aU2)))
	if aU3 == gk {
		b = c
		goto a
	}
	H9 = gk
	aU4 = aU3
	aU5 = aU2
wo:
	if aU4&(H9^-1) != 0 {
		goto wp
	}
	*(*int32)(unsafe.Add(a, uint32(aU5))) = H9
	Fn9396(m, l0, l2, l3, gj)
	a = m.M
	b = c
	goto a
mc:
	gg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gg < 0 {
		goto cG
	}
	aTY = h + gg<<5
	bPy = *(*int32)(unsafe.Add(a, uint32(aTY)))
	bPz = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bPy < bPz {
		goto wq
	}
	aT4 = -1073741568
	aT5 = d + gg*24
	aT6 = *(*int32)(unsafe.Add(a, uint32(aT5)))
	if aT6 == aT4 {
		goto cG
	}
	H0 = aT4
	aT7 = aT5
	aT8 = aT6
wr:
	if aT8&(H0^-1) != 0 {
		goto ws
	}
	*(*int32)(unsafe.Add(a, uint32(aT7))) = H0
	Fn9396(m, l0, l2, l3, gg)
	a = m.M
cG:
	aT9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT9 < 0 {
		goto cH
	}
	H1 = d + aT9*24
	bPC = int32(*(*uint8)(unsafe.Add(a, uint32(H1)+1)))
	if bPC&1 == 0 {
		goto cH
	}
	ph = *(*int32)(unsafe.Add(a, uint32(H1)+20))
	if ph == 0 {
		goto cH
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	iV = d + H2*24
	bPD = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+1)))
	if bPD&4 != 0 {
		H4 = H2
		goto fb
	}
	if H2 < 0 {
		b = c
		goto a
	}
	bPE = int32(*(*uint8)(unsafe.Add(a, uint32(ph)+16)))
	H3 = 0
	bPF = int32(*(*uint8)(unsafe.Add(a, uint32(H1)+4)))
	aUa = 2
	aUb = base.B2i32(bPE&32 == H3) & int32(uint32(bPF&aUa)>>1)
	bPG = *(*int32)(unsafe.Add(a, uint32(iV)+20))
	aUc = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+4)))
	if aUb^base.B2i32(aUc&aUa == H3) != 0 {
		goto wt
	}
	aUd = H3
wu:
	if aUd != 0 {
		b = c
		goto a
	}
	if aUb != 0 {
		goto wv
	}
	aUe = 0
ww:
	bPH = aUc&253 | aUe
	*(*uint8)(unsafe.Add(a, uint32(iV)+4)) = uint8(bPH)
	*(*int32)(unsafe.Add(a, uint32(iV)+20)) = ph
	bPI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bPI)
	a = m.M
	b = c
	goto a
l3:
	bPa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	switch bPa {
	case 0:
		goto wx
	case 1:
		goto wy
	default:
	}
y:
	HU = 0
fc:
	ew = HU
wz:
	if ew != 0 {
		goto wA
	}
	if f&16777216 == 0 {
		goto cI
	}
	aTO = *(*int32)(unsafe.Add(a, uint32(e)))
	if aTO < 0 {
		goto cI
	}
	aTP = d + aTO*24
	pd = *(*int32)(unsafe.Add(a, uint32(aTP)+20))
	if pd == 0 {
		goto cI
	}
	pe = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if pe < 0 {
		HW = pe
		goto fd
	}
	bPn = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+16)))
	HV = 0
	bPo = int32(*(*uint8)(unsafe.Add(a, uint32(aTP)+4)))
	aTQ = 2
	aTR = base.B2i32(bPn&32 == HV) & int32(uint32(bPo&aTQ)>>1)
	pf = d + pe*24
	aTS = int32(*(*uint8)(unsafe.Add(a, uint32(pf)+4)))
	bPp = *(*int32)(unsafe.Add(a, uint32(pf)+20))
	if aTR^base.B2i32(aTS&aTQ == HV) != 0 {
		goto wB
	}
	aTT = HV
wC:
	if aTT != 0 {
		HW = pe
		goto fd
	}
	if aTR != 0 {
		goto wD
	}
	aTU = 0
wE:
	bPq = aTS&253 | aTU
	*(*uint8)(unsafe.Add(a, uint32(pf)+4)) = uint8(bPq)
	*(*int32)(unsafe.Add(a, uint32(pf)+20)) = pd
	bPr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bPr)
	a = m.M
	bPs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	HW = bPs
fd:
	aTV = -1073741568
	bPt = int32(*(*uint8)(unsafe.Add(a, uint32(d+HW*24)+4)))
	if bPt&2 != 0 {
		cB = aTV
		goto p
	}
	bPu = *(*int32)(unsafe.Add(a, uint32(e)))
	HX = *(*int32)(unsafe.Add(a, uint32(d+bPu*24)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = HX
	if HX != 0 {
		hj = HX
		goto ax
	}
	cB = aTV
	goto p
mb:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cb < 0 {
		oT = t
		goto cJ
	}
	aSm = h + cb<<5
	bNr = *(*int32)(unsafe.Add(a, uint32(aSm)))
	bNs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bNr < bNs {
		goto wF
	}
	aSs = 16777216
	aSt = d + cb*24
	aSu = *(*int32)(unsafe.Add(a, uint32(aSt)))
	if aSu == aSs {
		oT = t
		goto cJ
	}
	Hr = aSs
	aSv = aSu
	aSw = aSt
wG:
	if aSv&(Hr^-1) != 0 {
		goto wH
	}
	*(*int32)(unsafe.Add(a, uint32(aSw))) = Hr
	bNv = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aSx = bNv + cb<<5
	aSy = *(*int32)(unsafe.Add(a, uint32(aSx)+20))
	if aSy == 0 {
		goto cK
	}
	eu = aSy
wI:
	aSz = *(*int32)(unsafe.Add(a, uint32(eu)+44))
	aSA = l3 + int32(uint32(aSz)>>3)&536870908
	bNw = *(*int32)(unsafe.Add(a, uint32(aSA)))
	*(*int32)(unsafe.Add(a, uint32(aSA))) = int32(int64(bNw) | int64(int32(1)<<(uint(aSz)%32)))
	bNx = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if bNx < 0 {
		goto wJ
	}
	bND = *(*int32)(unsafe.Add(a, uint32(eu)+56))
	aSE = bND
wK:
	aSF = *(*int32)(unsafe.Add(a, uint32(aSE)))
	if aSF != 0 {
		eu = aSF
		goto wI
	}
cK:
	aSG = *(*int32)(unsafe.Add(a, uint32(aSx)+12))
	if 0 <= aSG {
		goto wL
	}
wM:
	bNS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	oT = bNS
cJ:
	switch oT & 255 {
	case 0:
		goto wN
	case 1:
		goto wO
	default:
	}
	aTE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aTE < 0 {
		goto cL
	}
	HP = d + aTE*24
	bOZ = int32(*(*uint8)(unsafe.Add(a, uint32(HP)+1)))
	if bOZ&1 == 0 {
		goto cL
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(HP)+20))
	if o9 == 0 {
		goto cL
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	iU = d + HQ*24
	bO0 = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+1)))
	if bO0&4 != 0 {
		HS = HQ
		goto fe
	}
	if HQ < 0 {
		b = c
		goto a
	}
	bO1 = int32(*(*uint8)(unsafe.Add(a, uint32(o9)+16)))
	HR = 0
	bO2 = int32(*(*uint8)(unsafe.Add(a, uint32(HP)+4)))
	aTF = 2
	aTG = base.B2i32(bO1&32 == HR) & int32(uint32(bO2&aTF)>>1)
	bO3 = *(*int32)(unsafe.Add(a, uint32(iU)+20))
	aTH = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+4)))
	if aTG^base.B2i32(aTH&aTF == HR) != 0 {
		goto wP
	}
	aTI = HR
wQ:
	if aTI != 0 {
		b = c
		goto a
	}
	if aTG != 0 {
		goto wR
	}
	aTJ = 0
wS:
	bO4 = aTH&253 | aTJ
	*(*uint8)(unsafe.Add(a, uint32(iU)+4)) = uint8(bO4)
	*(*int32)(unsafe.Add(a, uint32(iU)+20)) = o9
	bO5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bO5)
	a = m.M
	b = c
	goto a
ml:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ca < 0 {
		goto aA
	}
	aRe = h + ca<<5
	bMr = *(*int32)(unsafe.Add(a, uint32(aRe)))
	bMs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bMr < bMs {
		goto wT
	}
	aRk = 16777216
	aRl = d + ca*24
	aRm = *(*int32)(unsafe.Add(a, uint32(aRl)))
	if aRm == aRk {
		goto aA
	}
	G3 = aRk
	aRn = aRm
	aRo = aRl
wU:
	if aRn&(G3^-1) != 0 {
		goto wV
	}
	*(*int32)(unsafe.Add(a, uint32(aRo))) = G3
	bMv = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aRp = bMv + ca<<5
	aRq = *(*int32)(unsafe.Add(a, uint32(aRp)+20))
	if aRq == 0 {
		goto cM
	}
	er = aRq
wW:
	aRr = *(*int32)(unsafe.Add(a, uint32(er)+44))
	aRs = l3 + int32(uint32(aRr)>>3)&536870908
	bMw = *(*int32)(unsafe.Add(a, uint32(aRs)))
	*(*int32)(unsafe.Add(a, uint32(aRs))) = int32(int64(bMw) | int64(int32(1)<<(uint(aRr)%32)))
	bMx = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if bMx < 0 {
		goto wX
	}
	bMD = *(*int32)(unsafe.Add(a, uint32(er)+56))
	aRw = bMD
wY:
	aRx = *(*int32)(unsafe.Add(a, uint32(aRw)))
	if aRx != 0 {
		er = aRx
		goto wW
	}
cM:
	aRy = *(*int32)(unsafe.Add(a, uint32(aRp)+12))
	if 0 <= aRy {
		goto wZ
	}
aA:
	if l1 == 0 {
		b = c
		goto a
	}
	bMS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bMS&2 != 0 {
		goto w0
	}
	bMU = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bMV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aRO = bMU + bMV<<4
w1:
	es = *(*int32)(unsafe.Add(a, uint32(aRO)))
	aRP = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if aRP == 0 {
		goto w2
	}
	Hc = aRP
w3:
	Hd = *(*int32)(unsafe.Add(a, uint32(Kv)+16))
	bMY = *(*int32)(unsafe.Add(a, uint32(Kv)+12))
	aRQ = *(*int32)(unsafe.Add(a, uint32(Hd+(bMY|Hc)<<2)))
	if aRQ == -1 {
		goto w4
	}
	He = aRQ + Hd
	aRR = *(*int32)(unsafe.Add(a, uint32(He)+20))
	if aRR == es {
		Hg = He
		goto ff
	}
	oK = He
	oL = aRR
w5:
	bMZ = *(*int32)(unsafe.Add(a, uint32(oK)+16))
	if bMZ != Hc {
		goto cN
	}
	if oL == 0 {
		goto cN
	}
	aRS = *(*int32)(unsafe.Add(a, uint32(oL)+12))
	bM0 = *(*int32)(unsafe.Add(a, uint32(es)+12))
	if aRS != bM0 {
		goto cN
	}
	bM1 = Fn28009(m, oL+16, es+16, aRS)
	a = m.M
	if bM1 == 0 {
		Hg = oK
		goto ff
	}
cN:
	aRT = *(*int32)(unsafe.Add(a, uint32(oK)+12))
	if aRT == -1 {
		goto w6
	}
	Hf = aRT + Hd
	aRU = *(*int32)(unsafe.Add(a, uint32(Hf)+20))
	if aRU != es {
		oK = Hf
		oL = aRU
		goto w5
	}
	Hg = Hf
ff:
	oM = Hg
fg:
	if oM == 0 {
		goto w7
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = Hh
	aRV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aRV < 0 {
		b = c
		goto a
	}
	oN = d + aRV*24
	aRW = int32(*(*uint8)(unsafe.Add(a, uint32(oN)+4)))
	bM2 = *(*int32)(unsafe.Add(a, uint32(oN)+20))
	if base.B2i32(aRW&2 == 0)&base.B2i32(Hh == bM2) != 0 {
		b = c
		goto a
	}
	bM3 = aRW & 253
	*(*uint8)(unsafe.Add(a, uint32(oN)+4)) = uint8(bM3)
	*(*int32)(unsafe.Add(a, uint32(oN)+20)) = Hh
	oO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM4 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aRX = bM4 + oO<<5
	aRY = *(*int32)(unsafe.Add(a, uint32(aRX)+20))
	if aRY == 0 {
		goto cO
	}
	et = aRY
w8:
	aRZ = *(*int32)(unsafe.Add(a, uint32(et)+44))
	aR0 = l3 + int32(uint32(aRZ)>>3)&536870908
	bM5 = *(*int32)(unsafe.Add(a, uint32(aR0)))
	*(*int32)(unsafe.Add(a, uint32(aR0))) = int32(int64(bM5) | int64(int32(1)<<(uint(aRZ)%32)))
	bM6 = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if bM6 < 0 {
		goto w9
	}
	bNc = *(*int32)(unsafe.Add(a, uint32(et)+56))
	aR4 = bNc
xa:
	aR5 = *(*int32)(unsafe.Add(a, uint32(aR4)))
	if aR5 != 0 {
		et = aR5
		goto w8
	}
cO:
	aR6 = *(*int32)(unsafe.Add(a, uint32(aRX)+12))
	if 0 <= aR6 {
		goto xb
	}
xc:
	b = c
	goto a
l0:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	bK6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bK7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aPz = bK6 + bK7*20
	bVP = *(*int64)(unsafe.Add(a, uint32(aPz-16)))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bVP
	aPA = Fn9383(m, l1, i+48, i+108)
	a = m.M
	bK8 = m.ExcPending
	if bK8 != 0 {
		goto b
	}
	bK9 = int32(*(*uint8)(unsafe.Add(a, uint32(aPz-9))))
	if bK9&6 != 0 {
		goto xd
	}
	ou = aPA
xe:
	bLa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if bLa == 164 {
		goto xf
	}
	GA = ou
xg:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b9 < 0 {
		goto aB
	}
	aPC = GA & -268435457
	if GA&1024 != 0 {
		goto xh
	}
	iS = aPC
xi:
	if iS&1073741824 != 0 {
		goto xj
	}
	aPD = iS
xk:
	aPE = h + b9<<5
	aPF = *(*int32)(unsafe.Add(a, uint32(aPE)))
	bLb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bLb) <= uint32(aPF) {
		goto xl
	}
	ge = aPD
xm:
	bLc = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aPF < bLc {
		goto xn
	}
	aPR = d + b9*24
	aPS = *(*int32)(unsafe.Add(a, uint32(aPR)))
	if aPS == ge {
		goto aB
	}
	GC = ge
	aPT = aPS
	aPU = aPR
xo:
	if aPT&(GC^-1) != 0 {
		goto xp
	}
	*(*int32)(unsafe.Add(a, uint32(aPU))) = GC
	bLf = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aPV = bLf + b9<<5
	aPW = *(*int32)(unsafe.Add(a, uint32(aPV)+20))
	if aPW == 0 {
		goto cP
	}
	eo = aPW
xq:
	aPX = *(*int32)(unsafe.Add(a, uint32(eo)+44))
	aPY = l3 + int32(uint32(aPX)>>3)&536870908
	bLg = *(*int32)(unsafe.Add(a, uint32(aPY)))
	*(*int32)(unsafe.Add(a, uint32(aPY))) = int32(int64(bLg) | int64(int32(1)<<(uint(aPX)%32)))
	bLh = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if bLh < 0 {
		goto xr
	}
	bLn = *(*int32)(unsafe.Add(a, uint32(eo)+56))
	aP2 = bLn
xs:
	aP3 = *(*int32)(unsafe.Add(a, uint32(aP2)))
	if aP3 != 0 {
		eo = aP3
		goto xq
	}
cP:
	aP4 = *(*int32)(unsafe.Add(a, uint32(aPV)+12))
	if 0 <= aP4 {
		goto xt
	}
aB:
	oy = *(*int32)(unsafe.Add(a, uint32(e)+20))
	oz = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if oz != 0 {
		goto xu
	}
	if oy < 0 {
		b = c
		goto a
	}
	oE = d + oy*24
	aQN = int32(*(*uint8)(unsafe.Add(a, uint32(oE)+4)))
	bL2 = *(*int32)(unsafe.Add(a, uint32(oE)+20))
	if bL2|aQN&2 == 0 {
		b = c
		goto a
	}
	bL3 = aQN & 253
	*(*uint8)(unsafe.Add(a, uint32(oE)+4)) = uint8(bL3)
	aQO = 0
	*(*int32)(unsafe.Add(a, uint32(oE)+20)) = aQO
	oF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bL4 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aQP = bL4 + oF<<5
	aQQ = *(*int32)(unsafe.Add(a, uint32(aQP)+20))
	if aQQ == aQO {
		goto cQ
	}
	eq = aQQ
xv:
	aQR = *(*int32)(unsafe.Add(a, uint32(eq)+44))
	aQS = l3 + int32(uint32(aQR)>>3)&536870908
	bL5 = *(*int32)(unsafe.Add(a, uint32(aQS)))
	*(*int32)(unsafe.Add(a, uint32(aQS))) = int32(int64(bL5) | int64(int32(1)<<(uint(aQR)%32)))
	bL6 = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if bL6 < 0 {
		goto xw
	}
	bMc = *(*int32)(unsafe.Add(a, uint32(eq)+56))
	aQW = bMc
xx:
	aQX = *(*int32)(unsafe.Add(a, uint32(aQW)))
	if aQX != 0 {
		eq = aQX
		goto xv
	}
cQ:
	aQY = *(*int32)(unsafe.Add(a, uint32(aQP)+12))
	if 0 <= aQY {
		goto xy
	}
xz:
	b = c
	goto a
lY:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b8 < 0 {
		b = c
		goto a
	}
	aOZ = h + b8<<5
	bKF = *(*int32)(unsafe.Add(a, uint32(aOZ)))
	bKG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bKF < bKG {
		goto xA
	}
	aO5 = -1073741760
	aO6 = d + b8*24
	aO7 = *(*int32)(unsafe.Add(a, uint32(aO6)))
	if aO7 == aO5 {
		b = c
		goto a
	}
	Gr = aO5
	aO8 = aO6
	aO9 = aO7
xB:
	if aO9&(Gr^-1) != 0 {
		goto xC
	}
	*(*int32)(unsafe.Add(a, uint32(aO8))) = Gr
	bKJ = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aPa = bKJ + b8<<5
	aPb = *(*int32)(unsafe.Add(a, uint32(aPa)+20))
	if aPb == 0 {
		goto cR
	}
	en = aPb
xD:
	aPc = *(*int32)(unsafe.Add(a, uint32(en)+44))
	aPd = l3 + int32(uint32(aPc)>>3)&536870908
	bKK = *(*int32)(unsafe.Add(a, uint32(aPd)))
	*(*int32)(unsafe.Add(a, uint32(aPd))) = int32(int64(bKK) | int64(int32(1)<<(uint(aPc)%32)))
	bKL = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if bKL < 0 {
		goto xE
	}
	bKR = *(*int32)(unsafe.Add(a, uint32(en)+56))
	aPh = bKR
xF:
	aPi = *(*int32)(unsafe.Add(a, uint32(aPh)))
	if aPi != 0 {
		en = aPi
		goto xD
	}
cR:
	aPj = *(*int32)(unsafe.Add(a, uint32(aPa)+12))
	if 0 <= aPj {
		goto xG
	}
xH:
	b = c
	goto a
mq:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b7 < 0 {
		b = c
		goto a
	}
	if f&1046528 != 0 {
		goto xI
	}
	aOf = -1073741824
xJ:
	aOg = f | f<<24>>31&aOf
	if f&256 != 0 {
		goto xK
	}
	Gf = aOg
xL:
	aOh = Gf & -268435457
	if Gf&1024 != 0 {
		goto xM
	}
	iR = aOh
xN:
	if iR&1073741824 != 0 {
		goto xO
	}
	aOi = iR
xP:
	aOj = h + b7<<5
	aOk = *(*int32)(unsafe.Add(a, uint32(aOj)))
	bKe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bKe) <= uint32(aOk) {
		goto xQ
	}
	gd = aOi
xR:
	bKf = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aOk < bKf {
		goto xS
	}
	aOw = d + b7*24
	aOx = *(*int32)(unsafe.Add(a, uint32(aOw)))
	if aOx == gd {
		b = c
		goto a
	}
	Gh = gd
	aOy = aOx
	aOz = aOw
xT:
	if aOy&(Gh^-1) != 0 {
		goto xU
	}
	*(*int32)(unsafe.Add(a, uint32(aOz))) = Gh
	bKi = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aOA = bKi + b7<<5
	aOB = *(*int32)(unsafe.Add(a, uint32(aOA)+20))
	if aOB == 0 {
		goto cS
	}
	em = aOB
xV:
	aOC = *(*int32)(unsafe.Add(a, uint32(em)+44))
	aOD = l3 + int32(uint32(aOC)>>3)&536870908
	bKj = *(*int32)(unsafe.Add(a, uint32(aOD)))
	*(*int32)(unsafe.Add(a, uint32(aOD))) = int32(int64(bKj) | int64(int32(1)<<(uint(aOC)%32)))
	bKk = *(*int32)(unsafe.Add(a, uint32(em)+4))
	if bKk < 0 {
		goto xW
	}
	bKq = *(*int32)(unsafe.Add(a, uint32(em)+56))
	aOH = bKq
xX:
	aOI = *(*int32)(unsafe.Add(a, uint32(aOH)))
	if aOI != 0 {
		em = aOI
		goto xV
	}
cS:
	aOJ = *(*int32)(unsafe.Add(a, uint32(aOA)+12))
	if 0 <= aOJ {
		goto xY
	}
xZ:
	b = c
	goto a
l2:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b6 < 0 {
		b = c
		goto a
	}
	aNF = h + b6<<5
	bJN = *(*int32)(unsafe.Add(a, uint32(aNF)))
	bJO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bJN < bJO {
		goto x0
	}
	aNL = -520093698
	aNM = d + b6*24
	aNN = *(*int32)(unsafe.Add(a, uint32(aNM)))
	if aNN == aNL {
		b = c
		goto a
	}
	F6 = aNL
	aNO = aNM
	aNP = aNN
x1:
	if aNP&(F6^-1) != 0 {
		goto x2
	}
	*(*int32)(unsafe.Add(a, uint32(aNO))) = F6
	bJR = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aNQ = bJR + b6<<5
	aNR = *(*int32)(unsafe.Add(a, uint32(aNQ)+20))
	if aNR == 0 {
		goto cT
	}
	el = aNR
x3:
	aNS = *(*int32)(unsafe.Add(a, uint32(el)+44))
	aNT = l3 + int32(uint32(aNS)>>3)&536870908
	bJS = *(*int32)(unsafe.Add(a, uint32(aNT)))
	*(*int32)(unsafe.Add(a, uint32(aNT))) = int32(int64(bJS) | int64(int32(1)<<(uint(aNS)%32)))
	bJT = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if bJT < 0 {
		goto x4
	}
	bJZ = *(*int32)(unsafe.Add(a, uint32(el)+56))
	aNX = bJZ
x5:
	aNY = *(*int32)(unsafe.Add(a, uint32(aNX)))
	if aNY != 0 {
		el = aNY
		goto x3
	}
cT:
	aNZ = *(*int32)(unsafe.Add(a, uint32(aNQ)+12))
	if 0 <= aNZ {
		goto x6
	}
x7:
	b = c
	goto a
l1:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b5 < 0 {
		b = c
		goto a
	}
	FV = f&1 | -520093698
	aM8 = h + b5<<5
	bJm = *(*int32)(unsafe.Add(a, uint32(aM8)))
	bJn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bJm < bJn {
		goto x8
	}
	aNc = d + b5*24
	aNd = *(*int32)(unsafe.Add(a, uint32(aNc)))
	if aNd == FV {
		b = c
		goto a
	}
	FW = FV
	aNe = aNd
	aNf = aNc
x9:
	if aNe&(FW^-1) != 0 {
		goto ya
	}
	*(*int32)(unsafe.Add(a, uint32(aNf))) = FW
	bJq = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aNg = bJq + b5<<5
	aNh = *(*int32)(unsafe.Add(a, uint32(aNg)+20))
	if aNh == 0 {
		goto cU
	}
	ek = aNh
yb:
	aNi = *(*int32)(unsafe.Add(a, uint32(ek)+44))
	aNj = l3 + int32(uint32(aNi)>>3)&536870908
	bJr = *(*int32)(unsafe.Add(a, uint32(aNj)))
	*(*int32)(unsafe.Add(a, uint32(aNj))) = int32(int64(bJr) | int64(int32(1)<<(uint(aNi)%32)))
	bJs = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	if bJs < 0 {
		goto yc
	}
	bJy = *(*int32)(unsafe.Add(a, uint32(ek)+56))
	aNn = bJy
yd:
	aNo = *(*int32)(unsafe.Add(a, uint32(aNn)))
	if aNo != 0 {
		ek = aNo
		goto yb
	}
cU:
	aNp = *(*int32)(unsafe.Add(a, uint32(aNg)+12))
	if 0 <= aNp {
		goto ye
	}
yf:
	b = c
	goto a
mp:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b3 < 0 {
		goto z
	}
	bHX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if bHX&16 != 0 {
		goto yg
	}
	aLl = f & 1073741823
	if uint32(f) < 1073741824 {
		goto yh
	}
	aLm = aLl | -2147483648
yi:
	Fo = aLm
yj:
	aLn = Fo & -268435457
	if Fo&1024 != 0 {
		goto yk
	}
	iP = aLn
yl:
	if iP&1073741824 != 0 {
		goto ym
	}
	aLo = iP
yn:
	aLp = h + b3<<5
	aLq = *(*int32)(unsafe.Add(a, uint32(aLp)))
	bHY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bHY) <= uint32(aLq) {
		goto yo
	}
	gc = aLo
yp:
	bHZ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aLq < bHZ {
		goto yq
	}
	aLC = d + b3*24
	aLD = *(*int32)(unsafe.Add(a, uint32(aLC)))
	if aLD == gc {
		goto cV
	}
	Fq = gc
	aLE = aLD
	aLF = aLC
yr:
	if aLE&(Fq^-1) != 0 {
		goto ys
	}
	*(*int32)(unsafe.Add(a, uint32(aLF))) = Fq
	bH2 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aLG = bH2 + b3<<5
	aLH = *(*int32)(unsafe.Add(a, uint32(aLG)+20))
	if aLH == 0 {
		goto cW
	}
	eh = aLH
yt:
	aLI = *(*int32)(unsafe.Add(a, uint32(eh)+44))
	aLJ = l3 + int32(uint32(aLI)>>3)&536870908
	bH3 = *(*int32)(unsafe.Add(a, uint32(aLJ)))
	*(*int32)(unsafe.Add(a, uint32(aLJ))) = int32(int64(bH3) | int64(int32(1)<<(uint(aLI)%32)))
	bH4 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if bH4 < 0 {
		goto yu
	}
	bIa = *(*int32)(unsafe.Add(a, uint32(eh)+56))
	aLN = bIa
yv:
	aLO = *(*int32)(unsafe.Add(a, uint32(aLN)))
	if aLO != 0 {
		eh = aLO
		goto yt
	}
cW:
	aLP = *(*int32)(unsafe.Add(a, uint32(aLG)+12))
	if 0 <= aLP {
		goto yw
	}
cV:
	aL5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if aL5 < 0 {
		goto cX
	}
	Fz = d + aL5*24
	bIp = int32(*(*uint8)(unsafe.Add(a, uint32(Fz)+1)))
	if bIp&1 == 0 {
		goto cX
	}
	oe = *(*int32)(unsafe.Add(a, uint32(Fz)+20))
	if oe == 0 {
		goto cX
	}
	FA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iQ = d + FA*24
	bIq = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+1)))
	if bIq&4 != 0 {
		FC = FA
		goto fh
	}
	if FA < 0 {
		goto z
	}
	bIr = int32(*(*uint8)(unsafe.Add(a, uint32(oe)+16)))
	FB = 0
	bIs = int32(*(*uint8)(unsafe.Add(a, uint32(Fz)+4)))
	aL6 = 2
	aL7 = base.B2i32(bIr&32 == FB) & int32(uint32(bIs&aL6)>>1)
	bIt = *(*int32)(unsafe.Add(a, uint32(iQ)+20))
	aL8 = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+4)))
	if aL7^base.B2i32(aL8&aL6 == FB) != 0 {
		goto yx
	}
	aL9 = FB
yy:
	if aL9 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(iQ)+20)) = oe
	if aL7 != 0 {
		goto yz
	}
	aMa = 0
yA:
	bIu = aL8&253 | aMa
	*(*uint8)(unsafe.Add(a, uint32(iQ)+4)) = uint8(bIu)
yB:
	og = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bIy = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aMc = bIy + og<<5
	aMd = *(*int32)(unsafe.Add(a, uint32(aMc)+20))
	if aMd == 0 {
		goto cY
	}
	ei = aMd
yC:
	aMe = *(*int32)(unsafe.Add(a, uint32(ei)+44))
	aMf = l3 + int32(uint32(aMe)>>3)&536870908
	bIz = *(*int32)(unsafe.Add(a, uint32(aMf)))
	*(*int32)(unsafe.Add(a, uint32(aMf))) = int32(int64(bIz) | int64(int32(1)<<(uint(aMe)%32)))
	bIA = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if bIA < 0 {
		goto yD
	}
	bIG = *(*int32)(unsafe.Add(a, uint32(ei)+56))
	aMj = bIG
yE:
	aMk = *(*int32)(unsafe.Add(a, uint32(aMj)))
	if aMk != 0 {
		ei = aMk
		goto yC
	}
cY:
	aMl = *(*int32)(unsafe.Add(a, uint32(aMc)+12))
	if 0 <= aMl {
		goto yF
	}
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b4 < 0 {
		b = c
		goto a
	}
	aMB = h + b4<<5
	bIV = *(*int32)(unsafe.Add(a, uint32(aMB)))
	bIW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bIV < bIW {
		goto yG
	}
	aME = -520094722
	aMF = d + b4*24
	aMG = *(*int32)(unsafe.Add(a, uint32(aMF)))
	if aMG == aME {
		b = c
		goto a
	}
	FM = aME
	aMH = aMF
	aMI = aMG
yH:
	if aMI&(FM^-1) != 0 {
		goto yI
	}
	*(*int32)(unsafe.Add(a, uint32(aMH))) = FM
	bIZ = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aMJ = bIZ + b4<<5
	aMK = *(*int32)(unsafe.Add(a, uint32(aMJ)+20))
	if aMK == 0 {
		goto cZ
	}
	ej = aMK
yJ:
	aML = *(*int32)(unsafe.Add(a, uint32(ej)+44))
	aMM = l3 + int32(uint32(aML)>>3)&536870908
	bI0 = *(*int32)(unsafe.Add(a, uint32(aMM)))
	*(*int32)(unsafe.Add(a, uint32(aMM))) = int32(int64(bI0) | int64(int32(1)<<(uint(aML)%32)))
	bI1 = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if bI1 < 0 {
		goto yK
	}
	bI7 = *(*int32)(unsafe.Add(a, uint32(ej)+56))
	aMQ = bI7
yL:
	aMR = *(*int32)(unsafe.Add(a, uint32(aMQ)))
	if aMR != 0 {
		ej = aMR
		goto yJ
	}
cZ:
	aMS = *(*int32)(unsafe.Add(a, uint32(aMJ)+12))
	if 0 <= aMS {
		goto yM
	}
yN:
	b = c
	goto a
mw:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if b2 < 0 {
		b = c
		goto a
	}
	bGC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bGC&1 != 0 {
		goto yO
	}
	aJF = j & 1073741823
	if uint32(j) < 1073741824 {
		goto yP
	}
	aJG = aJF | -2147483648
yQ:
	ET = aJG
yR:
	aJH = ET & -268435457
	if ET&1024 != 0 {
		goto yS
	}
	iN = aJH
yT:
	if iN&1073741824 != 0 {
		goto yU
	}
	aJI = iN
yV:
	aJJ = h + b2<<5
	aJK = *(*int32)(unsafe.Add(a, uint32(aJJ)))
	bGD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bGD) <= uint32(aJK) {
		goto yW
	}
	gb = aJI
yX:
	bGE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aJK < bGE {
		goto yY
	}
	aJW = d + b2*24
	aJX = *(*int32)(unsafe.Add(a, uint32(aJW)))
	if aJX == gb {
		goto c0
	}
	EV = gb
	aJY = aJX
	aJZ = aJW
yZ:
	if aJY&(EV^-1) != 0 {
		goto y0
	}
	*(*int32)(unsafe.Add(a, uint32(aJZ))) = EV
	bGH = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aJ0 = bGH + b2<<5
	aJ1 = *(*int32)(unsafe.Add(a, uint32(aJ0)+20))
	if aJ1 == 0 {
		goto c1
	}
	ee = aJ1
y1:
	aJ2 = *(*int32)(unsafe.Add(a, uint32(ee)+44))
	aJ3 = l3 + int32(uint32(aJ2)>>3)&536870908
	bGI = *(*int32)(unsafe.Add(a, uint32(aJ3)))
	*(*int32)(unsafe.Add(a, uint32(aJ3))) = int32(int64(bGI) | int64(int32(1)<<(uint(aJ2)%32)))
	bGJ = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	if bGJ < 0 {
		goto y2
	}
	bGP = *(*int32)(unsafe.Add(a, uint32(ee)+56))
	aJ7 = bGP
y3:
	aJ8 = *(*int32)(unsafe.Add(a, uint32(aJ7)))
	if aJ8 != 0 {
		ee = aJ8
		goto y1
	}
c1:
	aJ9 = *(*int32)(unsafe.Add(a, uint32(aJ0)+12))
	if 0 <= aJ9 {
		goto y4
	}
c0:
	aKp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aKp < 0 {
		goto c2
	}
	E4 = d + aKp*24
	bG4 = int32(*(*uint8)(unsafe.Add(a, uint32(E4)+1)))
	if bG4&1 == 0 {
		goto c2
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(E4)+20))
	if n3 == 0 {
		goto c2
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iO = d + E5*24
	bG5 = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+1)))
	if bG5&4 != 0 {
		Ff = E5
		goto fi
	}
	if E5 < 0 {
		b = c
		goto a
	}
	bG6 = int32(*(*uint8)(unsafe.Add(a, uint32(n3)+16)))
	E6 = 0
	bG7 = int32(*(*uint8)(unsafe.Add(a, uint32(E4)+4)))
	aKq = 2
	aKr = base.B2i32(bG6&32 == E6) & int32(uint32(bG7&aKq)>>1)
	bG8 = *(*int32)(unsafe.Add(a, uint32(iO)+20))
	aKs = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+4)))
	if aKr^base.B2i32(aKs&aKq == E6) != 0 {
		goto y5
	}
	aKt = E6
y6:
	if aKt != 0 {
		b = c
		goto a
	}
	if aKr != 0 {
		goto y7
	}
	aKu = 0
y8:
	bG9 = aKs&253 | aKu
	*(*uint8)(unsafe.Add(a, uint32(iO)+4)) = uint8(bG9)
	*(*int32)(unsafe.Add(a, uint32(iO)+20)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bHa = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aKv = bHa + n4<<5
	aKw = *(*int32)(unsafe.Add(a, uint32(aKv)+20))
	if aKw == 0 {
		goto c3
	}
	ef = aKw
y9:
	aKx = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	aKy = l3 + int32(uint32(aKx)>>3)&536870908
	bHb = *(*int32)(unsafe.Add(a, uint32(aKy)))
	*(*int32)(unsafe.Add(a, uint32(aKy))) = int32(int64(bHb) | int64(int32(1)<<(uint(aKx)%32)))
	bHc = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if bHc < 0 {
		goto za
	}
	bHi = *(*int32)(unsafe.Add(a, uint32(ef)+56))
	aKC = bHi
zb:
	aKD = *(*int32)(unsafe.Add(a, uint32(aKC)))
	if aKD != 0 {
		ef = aKD
		goto y9
	}
c3:
	aKE = *(*int32)(unsafe.Add(a, uint32(aKv)+12))
	if 0 <= aKE {
		goto zc
	}
zd:
	b = c
	goto a
md:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b1 < 0 {
		b = c
		goto a
	}
	if f&1073742848 != 0 {
		goto ze
	}
	Eo = f
zf:
	aH1 = Eo & -268435457
	if Eo&1024 != 0 {
		goto zg
	}
	iL = aH1
zh:
	if iL&1073741824 != 0 {
		goto zi
	}
	aH2 = iL
zj:
	aH3 = h + b1<<5
	aH4 = *(*int32)(unsafe.Add(a, uint32(aH3)))
	bFi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bFi) <= uint32(aH4) {
		goto zk
	}
	ga = aH2
zl:
	bFj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aH4 < bFj {
		goto zm
	}
	aIg = d + b1*24
	aIh = *(*int32)(unsafe.Add(a, uint32(aIg)))
	if aIh == ga {
		goto c4
	}
	Eq = ga
	aIi = aIh
	aIj = aIg
zn:
	if aIi&(Eq^-1) != 0 {
		goto zo
	}
	*(*int32)(unsafe.Add(a, uint32(aIj))) = Eq
	bFm = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aIk = bFm + b1<<5
	aIl = *(*int32)(unsafe.Add(a, uint32(aIk)+20))
	if aIl == 0 {
		goto c5
	}
	eb = aIl
zp:
	aIm = *(*int32)(unsafe.Add(a, uint32(eb)+44))
	aIn = l3 + int32(uint32(aIm)>>3)&536870908
	bFn = *(*int32)(unsafe.Add(a, uint32(aIn)))
	*(*int32)(unsafe.Add(a, uint32(aIn))) = int32(int64(bFn) | int64(int32(1)<<(uint(aIm)%32)))
	bFo = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if bFo < 0 {
		goto zq
	}
	bFu = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	aIr = bFu
zr:
	aIs = *(*int32)(unsafe.Add(a, uint32(aIr)))
	if aIs != 0 {
		eb = aIs
		goto zp
	}
c5:
	aIt = *(*int32)(unsafe.Add(a, uint32(aIk)+12))
	if 0 <= aIt {
		goto zs
	}
c4:
	aIJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aIJ < 0 {
		goto c6
	}
	Ez = d + aIJ*24
	bFJ = int32(*(*uint8)(unsafe.Add(a, uint32(Ez)+1)))
	if bFJ&1 == 0 {
		goto c6
	}
	nS = *(*int32)(unsafe.Add(a, uint32(Ez)+20))
	if nS == 0 {
		goto c6
	}
	EA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iM = d + EA*24
	bFK = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+1)))
	if bFK&4 != 0 {
		EK = EA
		goto fj
	}
	if EA < 0 {
		b = c
		goto a
	}
	bFL = int32(*(*uint8)(unsafe.Add(a, uint32(nS)+16)))
	EB = 0
	bFM = int32(*(*uint8)(unsafe.Add(a, uint32(Ez)+4)))
	aIK = 2
	aIL = base.B2i32(bFL&32 == EB) & int32(uint32(bFM&aIK)>>1)
	bFN = *(*int32)(unsafe.Add(a, uint32(iM)+20))
	aIM = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+4)))
	if aIL^base.B2i32(aIM&aIK == EB) != 0 {
		goto zt
	}
	aIN = EB
zu:
	if aIN != 0 {
		b = c
		goto a
	}
	if aIL != 0 {
		goto zv
	}
	aIO = 0
zw:
	bFO = aIM&253 | aIO
	*(*uint8)(unsafe.Add(a, uint32(iM)+4)) = uint8(bFO)
	*(*int32)(unsafe.Add(a, uint32(iM)+20)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bFP = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aIP = bFP + nT<<5
	aIQ = *(*int32)(unsafe.Add(a, uint32(aIP)+20))
	if aIQ == 0 {
		goto c7
	}
	ec = aIQ
zx:
	aIR = *(*int32)(unsafe.Add(a, uint32(ec)+44))
	aIS = l3 + int32(uint32(aIR)>>3)&536870908
	bFQ = *(*int32)(unsafe.Add(a, uint32(aIS)))
	*(*int32)(unsafe.Add(a, uint32(aIS))) = int32(int64(bFQ) | int64(int32(1)<<(uint(aIR)%32)))
	bFR = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	if bFR < 0 {
		goto zy
	}
	bFX = *(*int32)(unsafe.Add(a, uint32(ec)+56))
	aIW = bFX
zz:
	aIX = *(*int32)(unsafe.Add(a, uint32(aIW)))
	if aIX != 0 {
		ec = aIX
		goto zx
	}
c7:
	aIY = *(*int32)(unsafe.Add(a, uint32(aIP)+12))
	if 0 <= aIY {
		goto zA
	}
zB:
	b = c
	goto a
mF:
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d9 < 0 {
		b = c
		goto a
	}
	aHA = d + d9*24
	aHB = *(*int32)(unsafe.Add(a, uint32(aHA)))
	if aHB == -520093697 {
		b = c
		goto a
	}
	if aHB&520093696 != 0 {
		goto zC
	}
	*(*int32)(unsafe.Add(a, uint32(aHA))) = -520093697
	bEV = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aHC = bEV + d9<<5
	aHD = *(*int32)(unsafe.Add(a, uint32(aHC)+20))
	if aHD == 0 {
		goto c8
	}
	ea = aHD
zD:
	aHE = *(*int32)(unsafe.Add(a, uint32(ea)+44))
	aHF = l3 + int32(uint32(aHE)>>3)&536870908
	bEW = *(*int32)(unsafe.Add(a, uint32(aHF)))
	*(*int32)(unsafe.Add(a, uint32(aHF))) = int32(int64(bEW) | int64(int32(1)<<(uint(aHE)%32)))
	bEX = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	if bEX < 0 {
		goto zE
	}
	bE3 = *(*int32)(unsafe.Add(a, uint32(ea)+56))
	aHJ = bE3
zF:
	aHK = *(*int32)(unsafe.Add(a, uint32(aHJ)))
	if aHK != 0 {
		ea = aHK
		goto zD
	}
c8:
	aHL = *(*int32)(unsafe.Add(a, uint32(aHC)+12))
	if 0 <= aHL {
		goto zG
	}
zH:
	b = c
	goto a
mx:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b0 < 0 {
		b = c
		goto a
	}
	aGQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aGQ&1 != 0 {
		goto zI
	}
	D5 = -520094722
zJ:
	aGR = 1
	aGS = D5 | int32(uint32(aGQ)>>(uint(aGR)%32))&aGR
	if D5&1024 != 0 {
		goto zK
	}
	iK = aGS
zL:
	if iK&1073741824 != 0 {
		goto zM
	}
	aGT = iK
zN:
	aGU = h + b0<<5
	aGV = *(*int32)(unsafe.Add(a, uint32(aGU)))
	bEt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bEt) <= uint32(aGV) {
		goto zO
	}
	f9 = aGT
zP:
	bEu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aGV < bEu {
		goto zQ
	}
	aG7 = d + b0*24
	aG8 = *(*int32)(unsafe.Add(a, uint32(aG7)))
	if aG8 == f9 {
		b = c
		goto a
	}
	D7 = f9
	aG9 = aG8
	aHa = aG7
zR:
	if aG9&(D7^-1) != 0 {
		goto zS
	}
	*(*int32)(unsafe.Add(a, uint32(aHa))) = D7
	bEx = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aHb = bEx + b0<<5
	aHc = *(*int32)(unsafe.Add(a, uint32(aHb)+20))
	if aHc == 0 {
		goto c9
	}
	d8 = aHc
zT:
	aHd = *(*int32)(unsafe.Add(a, uint32(d8)+44))
	aHe = l3 + int32(uint32(aHd)>>3)&536870908
	bEy = *(*int32)(unsafe.Add(a, uint32(aHe)))
	*(*int32)(unsafe.Add(a, uint32(aHe))) = int32(int64(bEy) | int64(int32(1)<<(uint(aHd)%32)))
	bEz = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if bEz < 0 {
		goto zU
	}
	bEF = *(*int32)(unsafe.Add(a, uint32(d8)+56))
	aHi = bEF
zV:
	aHj = *(*int32)(unsafe.Add(a, uint32(aHi)))
	if aHj != 0 {
		d8 = aHj
		goto zT
	}
c9:
	aHk = *(*int32)(unsafe.Add(a, uint32(aHb)+12))
	if 0 <= aHk {
		goto zW
	}
zX:
	b = c
	goto a
mr:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bZ < 0 {
		b = c
		goto a
	}
	aGg = h + bZ<<5
	bD2 = *(*int32)(unsafe.Add(a, uint32(aGg)))
	bD3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bD2 < bD3 {
		goto zY
	}
	aGm = -520093698
	aGn = d + bZ*24
	aGo = *(*int32)(unsafe.Add(a, uint32(aGn)))
	if aGo == aGm {
		b = c
		goto a
	}
	DW = aGm
	aGp = aGn
	aGq = aGo
zZ:
	if aGq&(DW^-1) != 0 {
		goto z0
	}
	*(*int32)(unsafe.Add(a, uint32(aGp))) = DW
	bD6 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aGr = bD6 + bZ<<5
	aGs = *(*int32)(unsafe.Add(a, uint32(aGr)+20))
	if aGs == 0 {
		goto da
	}
	d7 = aGs
z1:
	aGt = *(*int32)(unsafe.Add(a, uint32(d7)+44))
	aGu = l3 + int32(uint32(aGt)>>3)&536870908
	bD7 = *(*int32)(unsafe.Add(a, uint32(aGu)))
	*(*int32)(unsafe.Add(a, uint32(aGu))) = int32(int64(bD7) | int64(int32(1)<<(uint(aGt)%32)))
	bD8 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	if bD8 < 0 {
		goto z2
	}
	bEe = *(*int32)(unsafe.Add(a, uint32(d7)+56))
	aGy = bEe
z3:
	aGz = *(*int32)(unsafe.Add(a, uint32(aGy)))
	if aGz != 0 {
		d7 = aGz
		goto z1
	}
da:
	aGA = *(*int32)(unsafe.Add(a, uint32(aGr)+12))
	if 0 <= aGA {
		goto z4
	}
z5:
	b = c
	goto a
lT:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bX < 0 {
		goto aC
	}
	aE6 = h + bX<<5
	bC9 = *(*int32)(unsafe.Add(a, uint32(aE6)))
	bDa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bC9 < bDa {
		goto z6
	}
	aFc = -520093698
	aFd = d + bX*24
	aFe = *(*int32)(unsafe.Add(a, uint32(aFd)))
	if aFe == aFc {
		goto aC
	}
	DC = aFc
	aFf = aFe
	aFg = aFd
z7:
	if aFf&(DC^-1) != 0 {
		goto z8
	}
	*(*int32)(unsafe.Add(a, uint32(aFg))) = DC
	bDd = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aFh = bDd + bX<<5
	aFi = *(*int32)(unsafe.Add(a, uint32(aFh)+20))
	if aFi == 0 {
		goto db
	}
	d5 = aFi
z9:
	aFj = *(*int32)(unsafe.Add(a, uint32(d5)+44))
	aFk = l3 + int32(uint32(aFj)>>3)&536870908
	bDe = *(*int32)(unsafe.Add(a, uint32(aFk)))
	*(*int32)(unsafe.Add(a, uint32(aFk))) = int32(int64(bDe) | int64(int32(1)<<(uint(aFj)%32)))
	bDf = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if bDf < 0 {
		goto Aa
	}
	bDl = *(*int32)(unsafe.Add(a, uint32(d5)+56))
	aFo = bDl
Ab:
	aFp = *(*int32)(unsafe.Add(a, uint32(aFo)))
	if aFp != 0 {
		d5 = aFp
		goto z9
	}
db:
	aFq = *(*int32)(unsafe.Add(a, uint32(aFh)+12))
	if 0 <= aFq {
		goto Ac
	}
aC:
	bDA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	if bDA != 8 {
		b = c
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if bY < 0 {
		b = c
		goto a
	}
	aFG = h + bY<<5
	bDB = *(*int32)(unsafe.Add(a, uint32(aFG)))
	bDC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bDB < bDC {
		goto Ad
	}
	aFM = -520093698
	aFN = d + bY*24
	aFO = *(*int32)(unsafe.Add(a, uint32(aFN)))
	if aFO == aFM {
		b = c
		goto a
	}
	DM = aFM
	aFP = aFN
	aFQ = aFO
Ae:
	if aFQ&(DM^-1) != 0 {
		goto Af
	}
	*(*int32)(unsafe.Add(a, uint32(aFP))) = DM
	bDF = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aFR = bDF + bY<<5
	aFS = *(*int32)(unsafe.Add(a, uint32(aFR)+20))
	if aFS == 0 {
		goto dc
	}
	d6 = aFS
Ag:
	aFT = *(*int32)(unsafe.Add(a, uint32(d6)+44))
	aFU = l3 + int32(uint32(aFT)>>3)&536870908
	bDG = *(*int32)(unsafe.Add(a, uint32(aFU)))
	*(*int32)(unsafe.Add(a, uint32(aFU))) = int32(int64(bDG) | int64(int32(1)<<(uint(aFT)%32)))
	bDH = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if bDH < 0 {
		goto Ah
	}
	bDN = *(*int32)(unsafe.Add(a, uint32(d6)+56))
	aFY = bDN
Ai:
	aFZ = *(*int32)(unsafe.Add(a, uint32(aFY)))
	if aFZ != 0 {
		d6 = aFZ
		goto Ag
	}
dc:
	aF0 = *(*int32)(unsafe.Add(a, uint32(aFR)+12))
	if 0 <= aF0 {
		goto Aj
	}
Ak:
	b = c
	goto a
lS:
	if ce != 8 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bU < 0 {
		goto r
	}
	if f&256 != 0 {
		goto Al
	}
	CK = f
Am:
	aB7 = CK & -268435457
	if CK&1024 != 0 {
		goto An
	}
	iG = aB7
Ao:
	if iG&1073741824 != 0 {
		goto Ap
	}
	aB8 = iG
Aq:
	aB9 = h + bU<<5
	aCa = *(*int32)(unsafe.Add(a, uint32(aB9)))
	bA6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bA6) <= uint32(aCa) {
		goto Ar
	}
	f4 = aB8
As:
	bA7 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aCa < bA7 {
		goto At
	}
	aCm = d + bU*24
	aCn = *(*int32)(unsafe.Add(a, uint32(aCm)))
	if aCn == f4 {
		goto dd
	}
	CM = f4
	aCo = aCn
	aCp = aCm
Au:
	if aCo&(CM^-1) != 0 {
		goto Av
	}
	*(*int32)(unsafe.Add(a, uint32(aCp))) = CM
	bBa = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aCq = bBa + bU<<5
	aCr = *(*int32)(unsafe.Add(a, uint32(aCq)+20))
	if aCr == 0 {
		goto de
	}
	d0 = aCr
Aw:
	aCs = *(*int32)(unsafe.Add(a, uint32(d0)+44))
	aCt = l3 + int32(uint32(aCs)>>3)&536870908
	bBb = *(*int32)(unsafe.Add(a, uint32(aCt)))
	*(*int32)(unsafe.Add(a, uint32(aCt))) = int32(int64(bBb) | int64(int32(1)<<(uint(aCs)%32)))
	bBc = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if bBc < 0 {
		goto Ax
	}
	bBi = *(*int32)(unsafe.Add(a, uint32(d0)+56))
	aCx = bBi
Ay:
	aCy = *(*int32)(unsafe.Add(a, uint32(aCx)))
	if aCy != 0 {
		d0 = aCy
		goto Aw
	}
de:
	aCz = *(*int32)(unsafe.Add(a, uint32(aCq)+12))
	if 0 <= aCz {
		goto Az
	}
dd:
	aCP = *(*int32)(unsafe.Add(a, uint32(e)))
	if aCP < 0 {
		goto df
	}
	CV = d + aCP*24
	bBx = int32(*(*uint8)(unsafe.Add(a, uint32(CV)+1)))
	if bBx&1 == 0 {
		goto df
	}
	nt = *(*int32)(unsafe.Add(a, uint32(CV)+20))
	if nt == 0 {
		goto df
	}
	CW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iH = d + CW*24
	bBy = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+1)))
	if bBy&4 != 0 {
		CY = CW
		goto fk
	}
	if CW < 0 {
		goto r
	}
	bBz = int32(*(*uint8)(unsafe.Add(a, uint32(nt)+16)))
	CX = 0
	bBA = int32(*(*uint8)(unsafe.Add(a, uint32(CV)+4)))
	aCQ = 2
	aCR = base.B2i32(bBz&32 == CX) & int32(uint32(bBA&aCQ)>>1)
	bBB = *(*int32)(unsafe.Add(a, uint32(iH)+20))
	aCS = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+4)))
	if aCR^base.B2i32(aCS&aCQ == CX) != 0 {
		goto AA
	}
	aCT = CX
AB:
	if aCT != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(iH)+20)) = nt
	if aCR != 0 {
		goto AC
	}
	aCU = 0
AD:
	bBC = aCS&253 | aCU
	*(*uint8)(unsafe.Add(a, uint32(iH)+4)) = uint8(bBC)
AE:
	nv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bBG = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aCW = bBG + nv<<5
	aCX = *(*int32)(unsafe.Add(a, uint32(aCW)+20))
	if aCX == 0 {
		goto dg
	}
	d1 = aCX
AF:
	aCY = *(*int32)(unsafe.Add(a, uint32(d1)+44))
	aCZ = l3 + int32(uint32(aCY)>>3)&536870908
	bBH = *(*int32)(unsafe.Add(a, uint32(aCZ)))
	*(*int32)(unsafe.Add(a, uint32(aCZ))) = int32(int64(bBH) | int64(int32(1)<<(uint(aCY)%32)))
	bBI = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	if bBI < 0 {
		goto AG
	}
	bBO = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	aC3 = bBO
AH:
	aC4 = *(*int32)(unsafe.Add(a, uint32(aC3)))
	if aC4 != 0 {
		d1 = aC4
		goto AF
	}
dg:
	aC5 = *(*int32)(unsafe.Add(a, uint32(aCW)+12))
	if 0 <= aC5 {
		goto AI
	}
r:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	if ny == 1 {
		goto AJ
	}
	aDZ = -486539265
	aD0 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aD0 == 0 {
		ct = aDZ
		goto A
	}
	aD1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aD1 < 0 {
		ct = aDZ
		goto A
	}
	bCf = *(*int32)(unsafe.Add(a, uint32(aD0+aD1*24)))
	ct = bCf
A:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bV < 0 {
		nB = ny
		goto dh
	}
	Dh = ct&251658240 | -520093698
	aD2 = h + bV<<5
	bCg = *(*int32)(unsafe.Add(a, uint32(aD2)))
	bCh = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bCg < bCh {
		goto AK
	}
	aD6 = d + bV*24
	aD7 = *(*int32)(unsafe.Add(a, uint32(aD6)))
	if aD7 == Dh {
		nB = ny
		goto dh
	}
	Di = Dh
	aD8 = aD7
	aD9 = aD6
AL:
	if aD8&(Di^-1) != 0 {
		goto AM
	}
	*(*int32)(unsafe.Add(a, uint32(aD9))) = Di
	bCk = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aEa = bCk + bV<<5
	aEb = *(*int32)(unsafe.Add(a, uint32(aEa)+20))
	if aEb == 0 {
		goto di
	}
	d3 = aEb
AN:
	aEc = *(*int32)(unsafe.Add(a, uint32(d3)+44))
	aEd = l3 + int32(uint32(aEc)>>3)&536870908
	bCl = *(*int32)(unsafe.Add(a, uint32(aEd)))
	*(*int32)(unsafe.Add(a, uint32(aEd))) = int32(int64(bCl) | int64(int32(1)<<(uint(aEc)%32)))
	bCm = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if bCm < 0 {
		goto AO
	}
	bCs = *(*int32)(unsafe.Add(a, uint32(d3)+56))
	aEh = bCs
AP:
	aEi = *(*int32)(unsafe.Add(a, uint32(aEh)))
	if aEi != 0 {
		d3 = aEi
		goto AN
	}
di:
	aEj = *(*int32)(unsafe.Add(a, uint32(aEa)+12))
	if 0 <= aEj {
		goto AQ
	}
AR:
	bCH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	nB = bCH
dh:
	if nB&255 != 8 {
		b = c
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if bW < 0 {
		b = c
		goto a
	}
	Dr = ct&251658240 | -520093698
	aEz = h + bW<<5
	bCI = *(*int32)(unsafe.Add(a, uint32(aEz)))
	bCJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bCI < bCJ {
		goto AS
	}
	aED = d + bW*24
	aEE = *(*int32)(unsafe.Add(a, uint32(aED)))
	if aEE == Dr {
		b = c
		goto a
	}
	Ds = Dr
	aEF = aEE
	aEG = aED
AT:
	if aEF&(Ds^-1) != 0 {
		goto AU
	}
	*(*int32)(unsafe.Add(a, uint32(aEG))) = Ds
	bCM = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aEH = bCM + bW<<5
	aEI = *(*int32)(unsafe.Add(a, uint32(aEH)+20))
	if aEI == 0 {
		goto dj
	}
	d4 = aEI
AV:
	aEJ = *(*int32)(unsafe.Add(a, uint32(d4)+44))
	aEK = l3 + int32(uint32(aEJ)>>3)&536870908
	bCN = *(*int32)(unsafe.Add(a, uint32(aEK)))
	*(*int32)(unsafe.Add(a, uint32(aEK))) = int32(int64(bCN) | int64(int32(1)<<(uint(aEJ)%32)))
	bCO = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if bCO < 0 {
		goto AW
	}
	bCU = *(*int32)(unsafe.Add(a, uint32(d4)+56))
	aEO = bCU
AX:
	aEP = *(*int32)(unsafe.Add(a, uint32(aEO)))
	if aEP != 0 {
		d4 = aEP
		goto AV
	}
dj:
	aEQ = *(*int32)(unsafe.Add(a, uint32(aEH)+12))
	if 0 <= aEQ {
		goto AY
	}
AZ:
	b = c
	goto a
lQ:
	if t != 8 {
		goto V
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bR < 0 {
		goto V
	}
	Ci = j&251658240 | -520093698
	aAw = h + bR<<5
	bzN = *(*int32)(unsafe.Add(a, uint32(aAw)))
	bzO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bzN < bzO {
		goto A0
	}
	aAA = d + bR*24
	aAB = *(*int32)(unsafe.Add(a, uint32(aAA)))
	if aAB == Ci {
		goto V
	}
	Cj = Ci
	aAC = aAB
	aAD = aAA
A1:
	if aAC&(Cj^-1) != 0 {
		goto A2
	}
	*(*int32)(unsafe.Add(a, uint32(aAD))) = Cj
	bzR = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aAE = bzR + bR<<5
	aAF = *(*int32)(unsafe.Add(a, uint32(aAE)+20))
	if aAF == 0 {
		goto dk
	}
	dX = aAF
A3:
	aAG = *(*int32)(unsafe.Add(a, uint32(dX)+44))
	aAH = l3 + int32(uint32(aAG)>>3)&536870908
	bzS = *(*int32)(unsafe.Add(a, uint32(aAH)))
	*(*int32)(unsafe.Add(a, uint32(aAH))) = int32(int64(bzS) | int64(int32(1)<<(uint(aAG)%32)))
	bzT = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	if bzT < 0 {
		goto A4
	}
	bzZ = *(*int32)(unsafe.Add(a, uint32(dX)+56))
	aAL = bzZ
A5:
	aAM = *(*int32)(unsafe.Add(a, uint32(aAL)))
	if aAM != 0 {
		dX = aAM
		goto A3
	}
dk:
	aAN = *(*int32)(unsafe.Add(a, uint32(aAE)+12))
	if 0 <= aAN {
		goto A6
	}
V:
	f3 = j&251658240 | -520093698
	bS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bS < 0 {
		goto aD
	}
	aA3 = h + bS<<5
	bAe = *(*int32)(unsafe.Add(a, uint32(aA3)))
	bAf = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bAe < bAf {
		goto A7
	}
	aA7 = d + bS*24
	aA8 = *(*int32)(unsafe.Add(a, uint32(aA7)))
	if aA8 == f3 {
		goto aD
	}
	aA9 = aA8
	Cs = f3
	aBa = aA7
A8:
	if aA9&(Cs^-1) != 0 {
		goto A9
	}
	*(*int32)(unsafe.Add(a, uint32(aBa))) = Cs
	bAi = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aBb = bAi + bS<<5
	aBc = *(*int32)(unsafe.Add(a, uint32(aBb)+20))
	if aBc == 0 {
		goto dl
	}
	dY = aBc
Ba:
	aBd = *(*int32)(unsafe.Add(a, uint32(dY)+44))
	aBe = l3 + int32(uint32(aBd)>>3)&536870908
	bAj = *(*int32)(unsafe.Add(a, uint32(aBe)))
	*(*int32)(unsafe.Add(a, uint32(aBe))) = int32(int64(bAj) | int64(int32(1)<<(uint(aBd)%32)))
	bAk = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if bAk < 0 {
		goto Bb
	}
	bAq = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	aBi = bAq
Bc:
	aBj = *(*int32)(unsafe.Add(a, uint32(aBi)))
	if aBj != 0 {
		dY = aBj
		goto Ba
	}
dl:
	aBk = *(*int32)(unsafe.Add(a, uint32(aBb)+12))
	if 0 <= aBk {
		goto Bd
	}
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bT < 0 {
		b = c
		goto a
	}
	aBA = h + bT<<5
	bAF = *(*int32)(unsafe.Add(a, uint32(aBA)))
	bAG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bAF < bAG {
		goto Be
	}
	aBE = d + bT*24
	aBF = *(*int32)(unsafe.Add(a, uint32(aBE)))
	if aBF == f3 {
		b = c
		goto a
	}
	CB = f3
	aBG = aBF
	aBH = aBE
Bf:
	if aBG&(CB^-1) != 0 {
		goto Bg
	}
	*(*int32)(unsafe.Add(a, uint32(aBH))) = CB
	bAJ = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aBI = bAJ + bT<<5
	aBJ = *(*int32)(unsafe.Add(a, uint32(aBI)+20))
	if aBJ == 0 {
		goto dm
	}
	dZ = aBJ
Bh:
	aBK = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
	aBL = l3 + int32(uint32(aBK)>>3)&536870908
	bAK = *(*int32)(unsafe.Add(a, uint32(aBL)))
	*(*int32)(unsafe.Add(a, uint32(aBL))) = int32(int64(bAK) | int64(int32(1)<<(uint(aBK)%32)))
	bAL = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if bAL < 0 {
		goto Bi
	}
	bAR = *(*int32)(unsafe.Add(a, uint32(dZ)+56))
	aBP = bAR
Bj:
	aBQ = *(*int32)(unsafe.Add(a, uint32(aBP)))
	if aBQ != 0 {
		dZ = aBQ
		goto Bh
	}
dm:
	aBR = *(*int32)(unsafe.Add(a, uint32(aBI)+12))
	if 0 <= aBR {
		goto Bk
	}
Bl:
	b = c
	goto a
lL:
	awU = j << 1
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bQ < 0 {
		goto Bm
	}
	mR = j & 1024
	if mR != 0 {
		goto Bn
	}
	awV = awU & -2147483648
Bo:
	mS = j&-268435457 | awV
	if mS&1073741824 != 0 {
		goto Bp
	}
	awW = mS
Bq:
	awX = h + bQ<<5
	awY = *(*int32)(unsafe.Add(a, uint32(awX)))
	bw0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bw0) <= uint32(awY) {
		goto Br
	}
	fZ = awW
Bs:
	bw1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if awY < bw1 {
		goto Bt
	}
	axa = d + bQ*24
	axb = *(*int32)(unsafe.Add(a, uint32(axa)))
	if axb == fZ {
		mW = mR
		goto dn
	}
	Bj = fZ
	axc = axb
	axd = axa
Bu:
	if axc&(Bj^-1) != 0 {
		goto Bv
	}
	*(*int32)(unsafe.Add(a, uint32(axd))) = Bj
	bw4 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	axe = bw4 + bQ<<5
	axf = *(*int32)(unsafe.Add(a, uint32(axe)+20))
	if axf == 0 {
		goto do
	}
	dR = axf
Bw:
	axg = *(*int32)(unsafe.Add(a, uint32(dR)+44))
	axh = l3 + int32(uint32(axg)>>3)&536870908
	bw5 = *(*int32)(unsafe.Add(a, uint32(axh)))
	*(*int32)(unsafe.Add(a, uint32(axh))) = int32(int64(bw5) | int64(int32(1)<<(uint(axg)%32)))
	bw6 = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if bw6 < 0 {
		goto Bx
	}
	bxc = *(*int32)(unsafe.Add(a, uint32(dR)+56))
	axl = bxc
By:
	axm = *(*int32)(unsafe.Add(a, uint32(axl)))
	if axm != 0 {
		dR = axm
		goto Bw
	}
do:
	axn = *(*int32)(unsafe.Add(a, uint32(axe)+12))
	if 0 <= axn {
		goto Bz
	}
BA:
	mW = mR
dn:
	mX = awU&2 | (j&1073740798 | f&1024)
	if mW != 0 {
		f0 = mX | -1073741824
		goto fl
	}
	bxr = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bxr&6 != 0 {
		f0 = mX | j&-1073741824
		goto fl
	}
	if uint32(j) < 1073741824 {
		goto BB
	}
	axD = mX | -2147483648
BC:
	f0 = axD
fl:
	if f0&1073741824 != 0 {
		goto BD
	}
	axE = f0
BE:
	bxs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	if bxs != 0 {
		goto BF
	}
	mY = f0
BG:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cq < 0 {
		cs = mY
		goto W
	}
	mZ = d + cq*24
	bxt = int32(*(*uint8)(unsafe.Add(a, uint32(mZ)+4)))
	if bxt&8 != 0 {
		goto BH
	}
	cr = mY
BI:
	axF = cr & -268435457
	if cr&1024 != 0 {
		goto BJ
	}
	iB = axF
BK:
	if iB&1073741824 != 0 {
		goto BL
	}
	axG = iB
BM:
	axH = h + cq<<5
	axI = *(*int32)(unsafe.Add(a, uint32(axH)))
	bxu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bxu) <= uint32(axI) {
		goto BN
	}
	f1 = axG
BO:
	bxv = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if axI < bxv {
		goto BP
	}
	axT = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if axT == f1 {
		goto dp
	}
	Bt = f1
	axU = axT
BQ:
	if axU&(Bt^-1) != 0 {
		goto BR
	}
	*(*int32)(unsafe.Add(a, uint32(mZ))) = Bt
	bxy = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	axV = bxy + cq<<5
	axW = *(*int32)(unsafe.Add(a, uint32(axV)+20))
	if axW == 0 {
		goto dq
	}
	dS = axW
BS:
	axX = *(*int32)(unsafe.Add(a, uint32(dS)+44))
	axY = l3 + int32(uint32(axX)>>3)&536870908
	bxz = *(*int32)(unsafe.Add(a, uint32(axY)))
	*(*int32)(unsafe.Add(a, uint32(axY))) = int32(int64(bxz) | int64(int32(1)<<(uint(axX)%32)))
	bxA = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if bxA < 0 {
		goto BT
	}
	bxG = *(*int32)(unsafe.Add(a, uint32(dS)+56))
	ax2 = bxG
BU:
	ax3 = *(*int32)(unsafe.Add(a, uint32(ax2)))
	if ax3 != 0 {
		dS = ax3
		goto BS
	}
dq:
	ax4 = *(*int32)(unsafe.Add(a, uint32(axV)+12))
	if 0 <= ax4 {
		goto BV
	}
dp:
	ayk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ayk < 0 {
		goto dr
	}
	BC = d + ayk*24
	bxV = int32(*(*uint8)(unsafe.Add(a, uint32(BC)+1)))
	if bxV&1 == 0 {
		goto dr
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(BC)+20))
	if m3 == 0 {
		goto dr
	}
	BD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iC = d + BD*24
	bxW = int32(*(*uint8)(unsafe.Add(a, uint32(iC)+1)))
	if bxW&4 != 0 {
		BF = BD
		goto fm
	}
	if BD < 0 {
		cs = cr
		goto W
	}
	bxX = int32(*(*uint8)(unsafe.Add(a, uint32(m3)+16)))
	BE = 0
	bxY = int32(*(*uint8)(unsafe.Add(a, uint32(BC)+4)))
	ayl = 2
	aym = base.B2i32(bxX&32 == BE) & int32(uint32(bxY&ayl)>>1)
	bxZ = *(*int32)(unsafe.Add(a, uint32(iC)+20))
	ayn = int32(*(*uint8)(unsafe.Add(a, uint32(iC)+4)))
	if aym^base.B2i32(ayn&ayl == BE) != 0 {
		goto BW
	}
	ayo = BE
BX:
	if ayo != 0 {
		cs = cr
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(iC)+20)) = m3
	if aym != 0 {
		goto BY
	}
	ayp = 0
BZ:
	bx0 = ayn&253 | ayp
	*(*uint8)(unsafe.Add(a, uint32(iC)+4)) = uint8(bx0)
B0:
	m5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx4 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	ayr = bx4 + m5<<5
	ays = *(*int32)(unsafe.Add(a, uint32(ayr)+20))
	if ays == 0 {
		goto ds
	}
	dT = ays
B1:
	ayt = *(*int32)(unsafe.Add(a, uint32(dT)+44))
	ayu = l3 + int32(uint32(ayt)>>3)&536870908
	bx5 = *(*int32)(unsafe.Add(a, uint32(ayu)))
	*(*int32)(unsafe.Add(a, uint32(ayu))) = int32(int64(bx5) | int64(int32(1)<<(uint(ayt)%32)))
	bx6 = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if bx6 < 0 {
		goto B2
	}
	byc = *(*int32)(unsafe.Add(a, uint32(dT)+56))
	ayy = byc
B3:
	ayz = *(*int32)(unsafe.Add(a, uint32(ayy)))
	if ayz != 0 {
		dT = ayz
		goto B1
	}
ds:
	ayA = *(*int32)(unsafe.Add(a, uint32(ayr)+12))
	if 0 <= ayA {
		goto B4
	}
B5:
	cs = cr
W:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bm < 0 {
		b = c
		goto a
	}
	if cs&1024 != 0 {
		goto B6
	}
	iD = cs
B7:
	if -1073741825 < iD {
		m8 = iD
		goto fn
	}
	byr = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	ayQ = *(*int32)(unsafe.Add(a, uint32(byr+bm<<5)+12))
	if 0 <= ayQ {
		goto B8
	}
B9:
	m8 = iD | 1073741824
fn:
	ayS = m8 & -268435457
	if m8&1024 != 0 {
		goto Ca
	}
	iE = ayS
Cb:
	if iE&1073741824 != 0 {
		goto Cc
	}
	ayT = iE
Cd:
	ayU = h + bm<<5
	ayV = *(*int32)(unsafe.Add(a, uint32(ayU)))
	byt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(byt) <= uint32(ayV) {
		goto Ce
	}
	f2 = ayT
Cf:
	byu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ayV < byu {
		goto Cg
	}
	ay7 = d + bm*24
	ay8 = *(*int32)(unsafe.Add(a, uint32(ay7)))
	if ay8 == f2 {
		goto dt
	}
	BP = f2
	ay9 = ay8
	aza = ay7
Ch:
	if ay9&(BP^-1) != 0 {
		goto Ci
	}
	*(*int32)(unsafe.Add(a, uint32(aza))) = BP
	byx = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	azb = byx + bm<<5
	azc = *(*int32)(unsafe.Add(a, uint32(azb)+20))
	if azc == 0 {
		goto du
	}
	dU = azc
Cj:
	azd = *(*int32)(unsafe.Add(a, uint32(dU)+44))
	aze = l3 + int32(uint32(azd)>>3)&536870908
	byy = *(*int32)(unsafe.Add(a, uint32(aze)))
	*(*int32)(unsafe.Add(a, uint32(aze))) = int32(int64(byy) | int64(int32(1)<<(uint(azd)%32)))
	byz = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	if byz < 0 {
		goto Ck
	}
	byF = *(*int32)(unsafe.Add(a, uint32(dU)+56))
	azi = byF
Cl:
	azj = *(*int32)(unsafe.Add(a, uint32(azi)))
	if azj != 0 {
		dU = azj
		goto Cj
	}
du:
	azk = *(*int32)(unsafe.Add(a, uint32(azb)+12))
	if 0 <= azk {
		goto Cm
	}
dt:
	azA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if azA < 0 {
		goto dv
	}
	BY = d + azA*24
	byU = int32(*(*uint8)(unsafe.Add(a, uint32(BY)+1)))
	if byU&1 == 0 {
		goto dv
	}
	nc = *(*int32)(unsafe.Add(a, uint32(BY)+20))
	if nc == 0 {
		goto dv
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	iF = d + BZ*24
	byV = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+1)))
	if byV&4 != 0 {
		B9 = BZ
		goto fo
	}
	if BZ < 0 {
		b = c
		goto a
	}
	byW = int32(*(*uint8)(unsafe.Add(a, uint32(nc)+16)))
	B0 = 0
	byX = int32(*(*uint8)(unsafe.Add(a, uint32(BY)+4)))
	azB = 2
	azC = base.B2i32(byW&32 == B0) & int32(uint32(byX&azB)>>1)
	byY = *(*int32)(unsafe.Add(a, uint32(iF)+20))
	azD = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+4)))
	if azC^base.B2i32(azD&azB == B0) != 0 {
		goto Cn
	}
	azE = B0
Co:
	if azE != 0 {
		b = c
		goto a
	}
	if azC != 0 {
		goto Cp
	}
	azF = 0
Cq:
	byZ = azD&253 | azF
	*(*uint8)(unsafe.Add(a, uint32(iF)+4)) = uint8(byZ)
	*(*int32)(unsafe.Add(a, uint32(iF)+20)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by0 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	azG = by0 + nd<<5
	azH = *(*int32)(unsafe.Add(a, uint32(azG)+20))
	if azH == 0 {
		goto dw
	}
	dV = azH
Cr:
	azI = *(*int32)(unsafe.Add(a, uint32(dV)+44))
	azJ = l3 + int32(uint32(azI)>>3)&536870908
	by1 = *(*int32)(unsafe.Add(a, uint32(azJ)))
	*(*int32)(unsafe.Add(a, uint32(azJ))) = int32(int64(by1) | int64(int32(1)<<(uint(azI)%32)))
	by2 = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if by2 < 0 {
		goto Cs
	}
	by8 = *(*int32)(unsafe.Add(a, uint32(dV)+56))
	azN = by8
Ct:
	azO = *(*int32)(unsafe.Add(a, uint32(azN)))
	if azO != 0 {
		dV = azO
		goto Cr
	}
dw:
	azP = *(*int32)(unsafe.Add(a, uint32(azG)+12))
	if 0 <= azP {
		goto Cu
	}
Cv:
	b = c
	goto a
mi:
	if ce != 8 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bO < 0 {
		goto aE
	}
	if f&1024 != 0 {
		goto Cw
	}
	mH = f&1280 | -1073741824
Cx:
	avg = h + bO<<5
	bvC = *(*int32)(unsafe.Add(a, uint32(avg)))
	bvD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bvC < bvD {
		goto Cy
	}
	avo = d + bO*24
	avp = *(*int32)(unsafe.Add(a, uint32(avo)))
	if avp == mH {
		goto aE
	}
	AN = mH
	avq = avp
	avr = avo
Cz:
	if avq&(AN^-1) != 0 {
		goto CA
	}
	*(*int32)(unsafe.Add(a, uint32(avr))) = AN
	bvG = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	avs = bvG + bO<<5
	avt = *(*int32)(unsafe.Add(a, uint32(avs)+20))
	if avt == 0 {
		goto dx
	}
	dO = avt
CB:
	avu = *(*int32)(unsafe.Add(a, uint32(dO)+44))
	avv = l3 + int32(uint32(avu)>>3)&536870908
	bvH = *(*int32)(unsafe.Add(a, uint32(avv)))
	*(*int32)(unsafe.Add(a, uint32(avv))) = int32(int64(bvH) | int64(int32(1)<<(uint(avu)%32)))
	bvI = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	if bvI < 0 {
		goto CC
	}
	bvO = *(*int32)(unsafe.Add(a, uint32(dO)+56))
	avz = bvO
CD:
	avA = *(*int32)(unsafe.Add(a, uint32(avz)))
	if avA != 0 {
		dO = avA
		goto CB
	}
dx:
	avB = *(*int32)(unsafe.Add(a, uint32(avs)+12))
	if 0 <= avB {
		goto CE
	}
aE:
	avR = *(*int32)(unsafe.Add(a, uint32(e)))
	if avR < 0 {
		goto dy
	}
	AW = d + avR*24
	bv3 = int32(*(*uint8)(unsafe.Add(a, uint32(AW)+1)))
	if bv3&1 == 0 {
		goto dy
	}
	mK = *(*int32)(unsafe.Add(a, uint32(AW)+20))
	if mK == 0 {
		goto dy
	}
	AX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iA = d + AX*24
	bv4 = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+1)))
	if bv4&4 != 0 {
		AZ = AX
		goto fp
	}
	if AX < 0 {
		goto B
	}
	bv5 = int32(*(*uint8)(unsafe.Add(a, uint32(mK)+16)))
	AY = 0
	bv6 = int32(*(*uint8)(unsafe.Add(a, uint32(AW)+4)))
	avS = 2
	avT = base.B2i32(bv5&32 == AY) & int32(uint32(bv6&avS)>>1)
	bv7 = *(*int32)(unsafe.Add(a, uint32(iA)+20))
	avU = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+4)))
	if avT^base.B2i32(avU&avS == AY) != 0 {
		goto CF
	}
	avV = AY
CG:
	if avV != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(iA)+20)) = mK
	if avT != 0 {
		goto CH
	}
	avW = 0
CI:
	bv8 = avU&253 | avW
	*(*uint8)(unsafe.Add(a, uint32(iA)+4)) = uint8(bv8)
CJ:
	mM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bwc = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	avY = bwc + mM<<5
	avZ = *(*int32)(unsafe.Add(a, uint32(avY)+20))
	if avZ == 0 {
		goto dz
	}
	dP = avZ
CK:
	av0 = *(*int32)(unsafe.Add(a, uint32(dP)+44))
	av1 = l3 + int32(uint32(av0)>>3)&536870908
	bwd = *(*int32)(unsafe.Add(a, uint32(av1)))
	*(*int32)(unsafe.Add(a, uint32(av1))) = int32(int64(bwd) | int64(int32(1)<<(uint(av0)%32)))
	bwe = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if bwe < 0 {
		goto CL
	}
	bwk = *(*int32)(unsafe.Add(a, uint32(dP)+56))
	av5 = bwk
CM:
	av6 = *(*int32)(unsafe.Add(a, uint32(av5)))
	if av6 != 0 {
		dP = av6
		goto CK
	}
dz:
	av7 = *(*int32)(unsafe.Add(a, uint32(avY)+12))
	if 0 <= av7 {
		goto CN
	}
B:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bP < 0 {
		b = c
		goto a
	}
	awn = h + bP<<5
	bwz = *(*int32)(unsafe.Add(a, uint32(awn)))
	bwA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bwz < bwA {
		goto CO
	}
	awq = -520094722
	awr = d + bP*24
	aws = *(*int32)(unsafe.Add(a, uint32(awr)))
	if aws == awq {
		b = c
		goto a
	}
	A9 = awq
	awt = awr
	awu = aws
CP:
	if awu&(A9^-1) != 0 {
		goto CQ
	}
	*(*int32)(unsafe.Add(a, uint32(awt))) = A9
	bwD = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	awv = bwD + bP<<5
	aww = *(*int32)(unsafe.Add(a, uint32(awv)+20))
	if aww == 0 {
		goto dA
	}
	dQ = aww
CR:
	awx = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
	awy = l3 + int32(uint32(awx)>>3)&536870908
	bwE = *(*int32)(unsafe.Add(a, uint32(awy)))
	*(*int32)(unsafe.Add(a, uint32(awy))) = int32(int64(bwE) | int64(int32(1)<<(uint(awx)%32)))
	bwF = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if bwF < 0 {
		goto CS
	}
	bwL = *(*int32)(unsafe.Add(a, uint32(dQ)+56))
	awC = bwL
CT:
	awD = *(*int32)(unsafe.Add(a, uint32(awC)))
	if awD != 0 {
		dQ = awD
		goto CR
	}
dA:
	awE = *(*int32)(unsafe.Add(a, uint32(awv)+12))
	if 0 <= awE {
		goto CU
	}
CV:
	b = c
	goto a
lO:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bL < 0 {
		goto aF
	}
	atk = h + bL<<5
	buw = *(*int32)(unsafe.Add(a, uint32(atk)))
	bux = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if buw < bux {
		goto CW
	}
	atn = -520094722
	ato = d + bL*24
	atp = *(*int32)(unsafe.Add(a, uint32(ato)))
	if atp == atn {
		goto aF
	}
	Ak = atn
	atq = atp
	atr = ato
CX:
	if atq&(Ak^-1) != 0 {
		goto CY
	}
	*(*int32)(unsafe.Add(a, uint32(atr))) = Ak
	buA = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	ats = buA + bL<<5
	att = *(*int32)(unsafe.Add(a, uint32(ats)+20))
	if att == 0 {
		goto dB
	}
	dL = att
CZ:
	atu = *(*int32)(unsafe.Add(a, uint32(dL)+44))
	atv = l3 + int32(uint32(atu)>>3)&536870908
	buB = *(*int32)(unsafe.Add(a, uint32(atv)))
	*(*int32)(unsafe.Add(a, uint32(atv))) = int32(int64(buB) | int64(int32(1)<<(uint(atu)%32)))
	buC = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if buC < 0 {
		goto C0
	}
	buI = *(*int32)(unsafe.Add(a, uint32(dL)+56))
	atz = buI
C1:
	atA = *(*int32)(unsafe.Add(a, uint32(atz)))
	if atA != 0 {
		dL = atA
		goto CZ
	}
dB:
	atB = *(*int32)(unsafe.Add(a, uint32(ats)+12))
	if 0 <= atB {
		goto C2
	}
aF:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if bM < 0 {
		b = c
		goto a
	}
	buX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	if buX == 1 {
		goto C3
	}
	auv = -486539265
	auw = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if auw == 0 {
		bN = auv
		goto C
	}
	aux = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aux < 0 {
		bN = auv
		goto C
	}
	bva = *(*int32)(unsafe.Add(a, uint32(auw+aux*24)))
	bN = bva
C:
	if bN&1024 != 0 {
		goto C4
	}
	auy = bN << 1 & -2147483648
C5:
	mD = bN&-268435457 | auy
	if mD&1073741824 != 0 {
		goto C6
	}
	auz = mD
C7:
	auA = h + bM<<5
	auB = *(*int32)(unsafe.Add(a, uint32(auA)))
	bvb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bvb) <= uint32(auB) {
		goto C8
	}
	fY = auz
C9:
	bvc = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if auB < bvc {
		goto Da
	}
	auN = d + bM*24
	auO = *(*int32)(unsafe.Add(a, uint32(auN)))
	if auO == fY {
		b = c
		goto a
	}
	AE = fY
	auP = auO
	auQ = auN
Db:
	if auP&(AE^-1) != 0 {
		goto Dc
	}
	*(*int32)(unsafe.Add(a, uint32(auQ))) = AE
	bvf = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	auR = bvf + bM<<5
	auS = *(*int32)(unsafe.Add(a, uint32(auR)+20))
	if auS == 0 {
		goto dC
	}
	dN = auS
Dd:
	auT = *(*int32)(unsafe.Add(a, uint32(dN)+44))
	auU = l3 + int32(uint32(auT)>>3)&536870908
	bvg = *(*int32)(unsafe.Add(a, uint32(auU)))
	*(*int32)(unsafe.Add(a, uint32(auU))) = int32(int64(bvg) | int64(int32(1)<<(uint(auT)%32)))
	bvh = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if bvh < 0 {
		goto De
	}
	bvn = *(*int32)(unsafe.Add(a, uint32(dN)+56))
	auY = bvn
Df:
	auZ = *(*int32)(unsafe.Add(a, uint32(auY)))
	if auZ != 0 {
		dN = auZ
		goto Dd
	}
dC:
	au0 = *(*int32)(unsafe.Add(a, uint32(auR)+12))
	if 0 <= au0 {
		goto Dg
	}
Dh:
	b = c
	goto a
lN:
	if ce != 8 {
		goto D
	}
	ma = *(*int32)(unsafe.Add(a, uint32(e)))
	apo = 0
	if f&1280 == apo {
		fL = apo
		goto X
	}
	mb = -1073741824
	app = d + ma*24
	mc = *(*int32)(unsafe.Add(a, uint32(app)+20))
	if mc == 0 {
		fL = mb
		goto X
	}
	brF = *(*int32)(unsafe.Add(a, uint32(mc)+204))
	if brF != 0 {
		fL = mb
		goto X
	}
	brG = *(*int32)(unsafe.Add(a, uint32(mc)+252))
	if brG != 0 {
		fL = mb
		goto X
	}
	brH = *(*int32)(unsafe.Add(a, uint32(mc)+240))
	brI = *(*int32)(unsafe.Add(a, uint32(brH)+24))
	if brI != 4550 {
		fL = mb
		goto X
	}
	brJ = int32(*(*uint8)(unsafe.Add(a, uint32(app)+4)))
	fL = brJ << 30 >> 31 & -1073741824
X:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bH < 0 {
		is = ma
		goto dD
	}
	if f&1024 != 0 {
		goto Di
	}
	ir = fL | f&-1073740544
Dj:
	if ir&1073741824 != 0 {
		goto Dk
	}
	apq = ir
Dl:
	apr = h + bH<<5
	aps = *(*int32)(unsafe.Add(a, uint32(apr)))
	brK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(brK) <= uint32(aps) {
		goto Dm
	}
	fM = apq
Dn:
	brL = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aps < brL {
		goto Do
	}
	apE = d + bH*24
	apF = *(*int32)(unsafe.Add(a, uint32(apE)))
	if apF == fM {
		is = ma
		goto dD
	}
	zk = fM
	apG = apF
	apH = apE
Dp:
	if apG&(zk^-1) != 0 {
		goto Dq
	}
	*(*int32)(unsafe.Add(a, uint32(apH))) = zk
	brO = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	apI = brO + bH<<5
	apJ = *(*int32)(unsafe.Add(a, uint32(apI)+20))
	if apJ == 0 {
		goto dE
	}
	dF = apJ
Dr:
	apK = *(*int32)(unsafe.Add(a, uint32(dF)+44))
	apL = l3 + int32(uint32(apK)>>3)&536870908
	brP = *(*int32)(unsafe.Add(a, uint32(apL)))
	*(*int32)(unsafe.Add(a, uint32(apL))) = int32(int64(brP) | int64(int32(1)<<(uint(apK)%32)))
	brQ = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if brQ < 0 {
		goto Ds
	}
	brW = *(*int32)(unsafe.Add(a, uint32(dF)+56))
	apP = brW
Dt:
	apQ = *(*int32)(unsafe.Add(a, uint32(apP)))
	if apQ != 0 {
		dF = apQ
		goto Dr
	}
dE:
	apR = *(*int32)(unsafe.Add(a, uint32(apI)+12))
	if 0 <= apR {
		goto Du
	}
Dv:
	bsb = *(*int32)(unsafe.Add(a, uint32(e)))
	is = bsb
dD:
	if is < 0 {
		goto dF
	}
	zt = d + is*24
	bsc = int32(*(*uint8)(unsafe.Add(a, uint32(zt)+1)))
	if bsc&1 == 0 {
		goto dF
	}
	mg = *(*int32)(unsafe.Add(a, uint32(zt)+20))
	if mg == 0 {
		goto dF
	}
	zu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	it = d + zu*24
	bsd = int32(*(*uint8)(unsafe.Add(a, uint32(it)+1)))
	if bsd&4 != 0 {
		zw = zu
		goto fq
	}
	if zu < 0 {
		goto D
	}
	bse = int32(*(*uint8)(unsafe.Add(a, uint32(mg)+16)))
	zv = 0
	bsf = int32(*(*uint8)(unsafe.Add(a, uint32(zt)+4)))
	ap7 = 2
	ap8 = base.B2i32(bse&32 == zv) & int32(uint32(bsf&ap7)>>1)
	bsg = *(*int32)(unsafe.Add(a, uint32(it)+20))
	ap9 = int32(*(*uint8)(unsafe.Add(a, uint32(it)+4)))
	if ap8^base.B2i32(ap9&ap7 == zv) != 0 {
		goto Dw
	}
	aqa = zv
Dx:
	if aqa != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(it)+20)) = mg
	if ap8 != 0 {
		goto Dy
	}
	aqb = 0
Dz:
	bsh = ap9&253 | aqb
	*(*uint8)(unsafe.Add(a, uint32(it)+4)) = uint8(bsh)
DA:
	mi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bsl = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aqd = bsl + mi<<5
	aqe = *(*int32)(unsafe.Add(a, uint32(aqd)+20))
	if aqe == 0 {
		goto dG
	}
	dG = aqe
DB:
	aqf = *(*int32)(unsafe.Add(a, uint32(dG)+44))
	aqg = l3 + int32(uint32(aqf)>>3)&536870908
	bsm = *(*int32)(unsafe.Add(a, uint32(aqg)))
	*(*int32)(unsafe.Add(a, uint32(aqg))) = int32(int64(bsm) | int64(int32(1)<<(uint(aqf)%32)))
	bsn = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if bsn < 0 {
		goto DC
	}
	bst = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	aqk = bst
DD:
	aql = *(*int32)(unsafe.Add(a, uint32(aqk)))
	if aql != 0 {
		dG = aql
		goto DB
	}
dG:
	aqm = *(*int32)(unsafe.Add(a, uint32(aqd)+12))
	if 0 <= aqm {
		goto DE
	}
D:
	bsI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bsI < 0 {
		goto Y
	}
	zF = 0
	bsJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if bsJ != 1 {
		goto DF
	}
	bsK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if bsK != 0 {
		goto fr
	}
	bsL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if bsL&16 != 0 {
		goto fr
	}
	aqD = l0 + 12
DG:
	ml = *(*int32)(unsafe.Add(a, uint32(aqD)))
	if ml == 0 {
		goto DH
	}
	bsN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bsN&2 != 0 {
		goto DI
	}
	bsP = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bsQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aqE = bsP + bsQ<<4
DJ:
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aqF = *(*int32)(unsafe.Add(a, uint32(aqE)))
	bsR = int32(*(*uint8)(unsafe.Add(a, uint32(ml)+16)))
	if bsR&8 == 0 {
		goto fs
	}
	if iu != 0 {
		goto DK
	}
DL:
	bsT = 25638380
	bsU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = iu
	aqG = Fn11548(m, ml, aqF)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[6])) = bsU
	if 2 <= uint32(aqG+1) {
		mn = aqG
		goto dH
	}
	mo = zF
dI:
	fN = mo
aG:
	if fN == 0 {
		goto DM
	}
	bVO = *(*int64)(unsafe.Add(a, uint32(fN)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bVO
	bsY = Fn9383(m, l1, i+40, i+108)
	a = m.M
	bsZ = m.ExcPending
	if bsZ != 0 {
		goto b
	}
	zG = bsY
DN:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bI < 0 {
		goto aH
	}
	aqJ = zG & -268435457
	if zG&1024 != 0 {
		goto DO
	}
	iv = aqJ
DP:
	if iv&1073741824 != 0 {
		goto DQ
	}
	aqK = iv
DR:
	aqL = h + bI<<5
	aqM = *(*int32)(unsafe.Add(a, uint32(aqL)))
	bs0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bs0) <= uint32(aqM) {
		goto DS
	}
	fO = aqK
DT:
	bs1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aqM < bs1 {
		goto DU
	}
	aqY = d + bI*24
	aqZ = *(*int32)(unsafe.Add(a, uint32(aqY)))
	if aqZ == fO {
		goto aH
	}
	zI = fO
	aq0 = aqZ
	aq1 = aqY
DV:
	if aq0&(zI^-1) != 0 {
		goto DW
	}
	*(*int32)(unsafe.Add(a, uint32(aq1))) = zI
	bs4 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aq2 = bs4 + bI<<5
	aq3 = *(*int32)(unsafe.Add(a, uint32(aq2)+20))
	if aq3 == 0 {
		goto dJ
	}
	dH = aq3
DX:
	aq4 = *(*int32)(unsafe.Add(a, uint32(dH)+44))
	aq5 = l3 + int32(uint32(aq4)>>3)&536870908
	bs5 = *(*int32)(unsafe.Add(a, uint32(aq5)))
	*(*int32)(unsafe.Add(a, uint32(aq5))) = int32(int64(bs5) | int64(int32(1)<<(uint(aq4)%32)))
	bs6 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if bs6 < 0 {
		goto DY
	}
	btc = *(*int32)(unsafe.Add(a, uint32(dH)+56))
	aq9 = btc
DZ:
	ara = *(*int32)(unsafe.Add(a, uint32(aq9)))
	if ara != 0 {
		dH = ara
		goto DX
	}
dJ:
	arb = *(*int32)(unsafe.Add(a, uint32(aq2)+12))
	if 0 <= arb {
		goto D0
	}
aH:
	ms = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if ms == 0 {
		goto Y
	}
	arr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if arr < 0 {
		goto Y
	}
	btr = *(*int32)(unsafe.Add(a, uint32(ms)+16))
	ars = btr & 32
	mt = d + arr*24
	art = int32(*(*uint8)(unsafe.Add(a, uint32(mt)+4)))
	bts = *(*int32)(unsafe.Add(a, uint32(mt)+20))
	if ms == bts {
		goto D1
	}
D2:
	if ars != 0 {
		goto D3
	}
	arv = 2
D4:
	btt = art&253 | arv
	*(*uint8)(unsafe.Add(a, uint32(mt)+4)) = uint8(btt)
	*(*int32)(unsafe.Add(a, uint32(mt)+20)) = ms
	mu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	btu = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	arw = btu + mu<<5
	arx = *(*int32)(unsafe.Add(a, uint32(arw)+20))
	if arx == 0 {
		goto dK
	}
	dI = arx
D5:
	ary = *(*int32)(unsafe.Add(a, uint32(dI)+44))
	arz = l3 + int32(uint32(ary)>>3)&536870908
	btv = *(*int32)(unsafe.Add(a, uint32(arz)))
	*(*int32)(unsafe.Add(a, uint32(arz))) = int32(int64(btv) | int64(int32(1)<<(uint(ary)%32)))
	btw = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if btw < 0 {
		goto D6
	}
	btC = *(*int32)(unsafe.Add(a, uint32(dI)+56))
	arD = btC
D7:
	arE = *(*int32)(unsafe.Add(a, uint32(arD)))
	if arE != 0 {
		dI = arE
		goto D5
	}
dK:
	arF = *(*int32)(unsafe.Add(a, uint32(arw)+12))
	if 0 <= arF {
		goto D8
	}
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if bJ < 0 {
		b = c
		goto a
	}
	btR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	if btR == 1 {
		goto D9
	}
	asz = -486539265
	asA = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if asA == 0 {
		bK = asz
		goto E
	}
	asB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if asB < 0 {
		bK = asz
		goto E
	}
	bt4 = *(*int32)(unsafe.Add(a, uint32(asA+asB*24)))
	bK = bt4
E:
	if bK&1024 != 0 {
		goto Ea
	}
	asC = bK << 1 & -2147483648
Eb:
	mx = bK&-268435457 | asC
	if mx&1073741824 != 0 {
		goto Ec
	}
	asD = mx
Ed:
	asE = h + bJ<<5
	asF = *(*int32)(unsafe.Add(a, uint32(asE)))
	bt5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bt5) <= uint32(asF) {
		goto Ee
	}
	fT = asD
Ef:
	bt6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if asF < bt6 {
		goto Eg
	}
	asR = d + bJ*24
	asS = *(*int32)(unsafe.Add(a, uint32(asR)))
	if asS == fT {
		b = c
		goto a
	}
	Aa = fT
	asT = asS
	asU = asR
Eh:
	if asT&(Aa^-1) != 0 {
		goto Ei
	}
	*(*int32)(unsafe.Add(a, uint32(asU))) = Aa
	bt9 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	asV = bt9 + bJ<<5
	asW = *(*int32)(unsafe.Add(a, uint32(asV)+20))
	if asW == 0 {
		goto dL
	}
	dK = asW
Ej:
	asX = *(*int32)(unsafe.Add(a, uint32(dK)+44))
	asY = l3 + int32(uint32(asX)>>3)&536870908
	bua = *(*int32)(unsafe.Add(a, uint32(asY)))
	*(*int32)(unsafe.Add(a, uint32(asY))) = int32(int64(bua) | int64(int32(1)<<(uint(asX)%32)))
	bub = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if bub < 0 {
		goto Ek
	}
	buh = *(*int32)(unsafe.Add(a, uint32(dK)+56))
	as2 = buh
El:
	as3 = *(*int32)(unsafe.Add(a, uint32(as2)))
	if as3 != 0 {
		dK = as3
		goto Ej
	}
dL:
	as4 = *(*int32)(unsafe.Add(a, uint32(asV)+12))
	if 0 <= as4 {
		goto Em
	}
En:
	b = c
	goto a
lM:
	if ce != 8 {
		goto F
	}
	bo3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	if bo3 == 1 {
		goto Eo
	}
	akJ = -486539265
	if d == 0 {
		dv = akJ
		goto G
	}
	akK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if akK < 0 {
		dv = akJ
		goto G
	}
	bpg = *(*int32)(unsafe.Add(a, uint32(d+akK*24)))
	dv = bpg
G:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cp < 0 {
		goto aI
	}
	akL = d + cp*24
	lK = *(*int32)(unsafe.Add(a, uint32(akL)))
	if f&7 != 0 {
		goto Ep
	}
	lL = f & 1073741823
Eq:
	if lL&192 != 0 {
		goto Er
	}
	lM = lL
Es:
	if lM&768 != 0 {
		goto Et
	}
	lN = lM
Eu:
	if lN&128 != 0 {
		goto Ev
	}
	x4 = lN
Ew:
	if x4&1024 != 0 {
		goto Ex
	}
	akM = lK & 14680064
Ey:
	lO = akM | x4&-268435457
	if lO&1073741824 != 0 {
		goto Ez
	}
	akN = lO
EA:
	akO = h + cp<<5
	akP = *(*int32)(unsafe.Add(a, uint32(akO)))
	bpi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bpi) <= uint32(akP) {
		goto EB
	}
	fx = akN
EC:
	bpj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if akP < bpj {
		goto ED
	}
	if fx == lK {
		goto aI
	}
	x6 = fx
EE:
	if lK&(x6^-1) != 0 {
		goto EF
	}
	*(*int32)(unsafe.Add(a, uint32(akL))) = x6
	bpm = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	akZ = bpm + cp<<5
	ak0 = *(*int32)(unsafe.Add(a, uint32(akZ)+20))
	if ak0 == 0 {
		goto dM
	}
	dw = ak0
EG:
	ak1 = *(*int32)(unsafe.Add(a, uint32(dw)+44))
	ak2 = l3 + int32(uint32(ak1)>>3)&536870908
	bpn = *(*int32)(unsafe.Add(a, uint32(ak2)))
	*(*int32)(unsafe.Add(a, uint32(ak2))) = int32(int64(bpn) | int64(int32(1)<<(uint(ak1)%32)))
	bpo = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if bpo < 0 {
		goto EH
	}
	bpu = *(*int32)(unsafe.Add(a, uint32(dw)+56))
	ak6 = bpu
EI:
	ak7 = *(*int32)(unsafe.Add(a, uint32(ak6)))
	if ak7 != 0 {
		dw = ak7
		goto EG
	}
dM:
	ak8 = *(*int32)(unsafe.Add(a, uint32(akZ)+12))
	if 0 <= ak8 {
		goto EJ
	}
aI:
	alo = *(*int32)(unsafe.Add(a, uint32(e)))
	if alo < 0 {
		goto dN
	}
	yf = d + alo*24
	bpJ = int32(*(*uint8)(unsafe.Add(a, uint32(yf)+1)))
	if bpJ&1 == 0 {
		goto dN
	}
	lS = *(*int32)(unsafe.Add(a, uint32(yf)+20))
	if lS == 0 {
		goto dN
	}
	yg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ij = d + yg*24
	bpK = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+1)))
	if bpK&4 != 0 {
		yi = yg
		goto ft
	}
	if yg < 0 {
		goto F
	}
	bpL = int32(*(*uint8)(unsafe.Add(a, uint32(lS)+16)))
	yh = 0
	bpM = int32(*(*uint8)(unsafe.Add(a, uint32(yf)+4)))
	alp = 2
	alq = base.B2i32(bpL&32 == yh) & int32(uint32(bpM&alp)>>1)
	bpN = *(*int32)(unsafe.Add(a, uint32(ij)+20))
	alr = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+4)))
	if alq^base.B2i32(alr&alp == yh) != 0 {
		goto EK
	}
	als = yh
EL:
	if als != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ij)+20)) = lS
	if alq != 0 {
		goto EM
	}
	alt = 0
EN:
	bpO = alr&253 | alt
	*(*uint8)(unsafe.Add(a, uint32(ij)+4)) = uint8(bpO)
EO:
	lU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bpS = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	alv = bpS + lU<<5
	alw = *(*int32)(unsafe.Add(a, uint32(alv)+20))
	if alw == 0 {
		goto dO
	}
	dx = alw
EP:
	alx = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	aly = l3 + int32(uint32(alx)>>3)&536870908
	bpT = *(*int32)(unsafe.Add(a, uint32(aly)))
	*(*int32)(unsafe.Add(a, uint32(aly))) = int32(int64(bpT) | int64(int32(1)<<(uint(alx)%32)))
	bpU = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if bpU < 0 {
		goto EQ
	}
	bp0 = *(*int32)(unsafe.Add(a, uint32(dx)+56))
	alC = bp0
ER:
	alD = *(*int32)(unsafe.Add(a, uint32(alC)))
	if alD != 0 {
		dx = alD
		goto EP
	}
dO:
	alE = *(*int32)(unsafe.Add(a, uint32(alv)+12))
	if 0 <= alE {
		goto ES
	}
F:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bF < 0 {
		goto aJ
	}
	if f&256 != 0 {
		goto ET
	}
	lX = f << 25 >> 31 & 66
EU:
	if f&135 != 0 {
		goto EV
	}
	yM = lX
EW:
	if f&568 != 0 {
		goto EX
	}
	yN = yM
EY:
	if yN&1024 != 0 {
		goto EZ
	}
	anl = -1073741824
E0:
	yO = anl | yN&805306367
	anm = h + bF<<5
	bqz = *(*int32)(unsafe.Add(a, uint32(anm)))
	bqA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bqz < bqA {
		goto E1
	}
	anu = d + bF*24
	anv = *(*int32)(unsafe.Add(a, uint32(anu)))
	if anv == yO {
		goto aJ
	}
	yP = yO
	anw = anv
	anx = anu
E2:
	if anw&(yP^-1) != 0 {
		goto E3
	}
	*(*int32)(unsafe.Add(a, uint32(anx))) = yP
	bqD = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	anz = bqD + bF<<5
	anA = *(*int32)(unsafe.Add(a, uint32(anz)+20))
	if anA == 0 {
		goto dP
	}
	dC = anA
E4:
	anB = *(*int32)(unsafe.Add(a, uint32(dC)+44))
	anC = l3 + int32(uint32(anB)>>3)&536870908
	bqE = *(*int32)(unsafe.Add(a, uint32(anC)))
	*(*int32)(unsafe.Add(a, uint32(anC))) = int32(int64(bqE) | int64(int32(1)<<(uint(anB)%32)))
	bqF = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if bqF < 0 {
		goto E5
	}
	bqL = *(*int32)(unsafe.Add(a, uint32(dC)+56))
	anG = bqL
E6:
	anH = *(*int32)(unsafe.Add(a, uint32(anG)))
	if anH != 0 {
		dC = anH
		goto E4
	}
dP:
	anI = *(*int32)(unsafe.Add(a, uint32(anz)+12))
	if 0 <= anI {
		goto E7
	}
aJ:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if bG < 0 {
		b = c
		goto a
	}
	bq0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	if bq0 == 1 {
		goto E8
	}
	aoC = -486539265
	aoD = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aoD == 0 {
		bd = aoC
		goto H
	}
	aoE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aoE < 0 {
		bd = aoC
		goto H
	}
	brd = *(*int32)(unsafe.Add(a, uint32(aoD+aoE*24)))
	bd = brd
H:
	if bd&1073741824 != 0 {
		goto E9
	}
	aoF = bd
Fa:
	if bd&2046 != 0 {
		goto Fb
	}
	y8 = bd
Fc:
	aoG = y8 & -268435457
	if y8&1024 != 0 {
		goto Fd
	}
	iq = aoG
Fe:
	if iq&1073741824 != 0 {
		goto Ff
	}
	aoH = iq
Fg:
	aoI = h + bG<<5
	aoJ = *(*int32)(unsafe.Add(a, uint32(aoI)))
	bre = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bre) <= uint32(aoJ) {
		goto Fh
	}
	fK = aoH
Fi:
	brf = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aoJ < brf {
		goto Fj
	}
	aoV = d + bG*24
	aoW = *(*int32)(unsafe.Add(a, uint32(aoV)))
	if aoW == fK {
		b = c
		goto a
	}
	za = fK
	aoX = aoW
	aoY = aoV
Fk:
	if aoX&(za^-1) != 0 {
		goto Fl
	}
	*(*int32)(unsafe.Add(a, uint32(aoY))) = za
	bri = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aoZ = bri + bG<<5
	ao0 = *(*int32)(unsafe.Add(a, uint32(aoZ)+20))
	if ao0 == 0 {
		goto dQ
	}
	dE = ao0
Fm:
	ao1 = *(*int32)(unsafe.Add(a, uint32(dE)+44))
	ao2 = l3 + int32(uint32(ao1)>>3)&536870908
	brj = *(*int32)(unsafe.Add(a, uint32(ao2)))
	*(*int32)(unsafe.Add(a, uint32(ao2))) = int32(int64(brj) | int64(int32(1)<<(uint(ao1)%32)))
	brk = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if brk < 0 {
		goto Fn
	}
	brq = *(*int32)(unsafe.Add(a, uint32(dE)+56))
	ao6 = brq
Fo:
	ao7 = *(*int32)(unsafe.Add(a, uint32(ao6)))
	if ao7 != 0 {
		dE = ao7
		goto Fm
	}
dQ:
	ao8 = *(*int32)(unsafe.Add(a, uint32(aoZ)+12))
	if 0 <= ao8 {
		goto Fp
	}
Fq:
	b = c
	goto a
lV:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bE < 0 {
		goto aK
	}
	if 1073741824 <= uint32(f) {
		goto Fr
	}
	ajj = 0
Fs:
	lF = f<<1&2 | f&1879047166 | ajj
	if lF&1073741824 != 0 {
		goto Ft
	}
	ajk = lF
Fu:
	ajl = h + bE<<5
	ajm = *(*int32)(unsafe.Add(a, uint32(ajl)))
	bou = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bou) <= uint32(ajm) {
		goto Fv
	}
	fr = ajk
Fw:
	bov = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ajm < bov {
		goto Fx
	}
	ajy = d + bE*24
	ajz = *(*int32)(unsafe.Add(a, uint32(ajy)))
	if ajz == fr {
		goto aK
	}
	xL = fr
	ajA = ajz
	ajB = ajy
Fy:
	if ajA&(xL^-1) != 0 {
		goto Fz
	}
	*(*int32)(unsafe.Add(a, uint32(ajB))) = xL
	boy = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	ajC = boy + bE<<5
	ajD = *(*int32)(unsafe.Add(a, uint32(ajC)+20))
	if ajD == 0 {
		goto dR
	}
	dt = ajD
FA:
	ajE = *(*int32)(unsafe.Add(a, uint32(dt)+44))
	ajF = l3 + int32(uint32(ajE)>>3)&536870908
	boz = *(*int32)(unsafe.Add(a, uint32(ajF)))
	*(*int32)(unsafe.Add(a, uint32(ajF))) = int32(int64(boz) | int64(int32(1)<<(uint(ajE)%32)))
	boA = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if boA < 0 {
		goto FB
	}
	boG = *(*int32)(unsafe.Add(a, uint32(dt)+56))
	ajJ = boG
FC:
	ajK = *(*int32)(unsafe.Add(a, uint32(ajJ)))
	if ajK != 0 {
		dt = ajK
		goto FA
	}
dR:
	ajL = *(*int32)(unsafe.Add(a, uint32(ajC)+12))
	if 0 <= ajL {
		goto FD
	}
aK:
	aj1 = f & 1024
	aj2 = 1073741824
	if uint32(f) < uint32(aj2) {
		goto FE
	}
	fs = aj1 | aj2
FF:
	if f&1023 == 16 {
		goto FG
	}
	if f&3 == 0 {
		lJ = fs
		goto fu
	}
	bo2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if bo2 == 36 {
		goto FH
	}
	lJ = fs | 2
fu:
	if f&64 != 0 {
		goto FI
	}
	aj3 = f & 32
FJ:
	if f&16 != 0 {
		goto FK
	}
	aj4 = lJ
FL:
	qx = f&553646988 | aj3 | aj4
	goto cl
lU:
	if 1073741824 <= uint32(f) {
		goto FM
	}
	fq = 0
FN:
	if f&1023 == 16 {
		goto FO
	}
	if f&3 == 0 {
		lE = fq
		goto fv
	}
	if u == 34 {
		goto FP
	}
	lE = fq | 2
fv:
	if f&64 != 0 {
		goto FQ
	}
	ajh = f & 32
FR:
	if f&16 != 0 {
		goto FS
	}
	aji = lE
FT:
	jz = f&268 | ajh | aji
	goto cj
lP:
	switch u - 27 {
	case 0:
		goto FU
	case 1:
		goto FV
	case 2:
		goto FW
	default:
	}
	add = 0
	l = j
	r = f & 1024
	n = f
	q = add
	p = add
d:
	ade = *(*int32)(unsafe.Add(a, uint32(g)+16))
	adf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if adf == 26 {
		goto FX
	}
	adt = 0
	wf = n | l
	if int32(uint32(wf&256)>>8) != 0 {
		goto FY
	}
	adu = adt
FZ:
	if l4&65536 != 0 {
		goto F0
	}
	D = adu
F1:
	adv = 1
	wg = 2
	adw = 1022
	de = l<<(uint(adv)%32)&wg | l&adw
	df = n<<(uint(adv)%32)&wg | n&adw
	switch ade&255 - wg {
	case 0, 1:
		goto F2
	case 2, 10:
		goto F3
	case 3:
		goto F4
	case 4, 5:
		goto F5
	case 6, 51:
		goto F6
	case 7, 8, 9:
		goto F7
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
		goto F8
	default:
	}
	if df != 16 {
		goto fw
	}
	if de != 16 {
		goto fw
	}
	E = D | 48
h:
	adB = E | r
	adC = adB | -1073741824
	if E&192 != 0 {
		goto F9
	}
	wi = adB
Ga:
	if wi&768 != 0 {
		goto Gb
	}
	v = wi
Gc:
	switch adf - 27 {
	case 0:
		goto Gd
	case 1:
		goto Ge
	case 2:
		o = v
		goto e
	default:
	}
	bmz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dk = v
	dl = bmz
Gf:
	if dl < 0 {
		o = dk
		goto e
	}
	afS = dk & -268435457
	if dk&1024 != 0 {
		goto Gg
	}
	h8 = afS
Gh:
	if h8&1073741824 != 0 {
		goto Gi
	}
	afT = h8
Gj:
	afU = h + dl<<5
	afV = *(*int32)(unsafe.Add(a, uint32(afU)))
	bmA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bmA) <= uint32(afV) {
		goto Gk
	}
	fg = afT
Gl:
	bmB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if afV < bmB {
		goto Gm
	}
	af7 = d + dl*24
	af8 = *(*int32)(unsafe.Add(a, uint32(af7)))
	if af8 == fg {
		o = dk
		goto e
	}
	wW = fg
	af9 = af8
	aga = af7
Gn:
	if af9&(wW^-1) != 0 {
		goto Go
	}
	*(*int32)(unsafe.Add(a, uint32(aga))) = wW
	h9 = dk
	co = dl
aL:
	bmE = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	agb = bmE + co<<5
	agc = *(*int32)(unsafe.Add(a, uint32(agb)+20))
	if agc == 0 {
		goto dS
	}
	dm = agc
Gp:
	agd = *(*int32)(unsafe.Add(a, uint32(dm)+44))
	age = l3 + int32(uint32(agd)>>3)&536870908
	bmF = *(*int32)(unsafe.Add(a, uint32(age)))
	*(*int32)(unsafe.Add(a, uint32(age))) = int32(int64(bmF) | int64(int32(1)<<(uint(agd)%32)))
	bmG = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if bmG < 0 {
		goto Gq
	}
	bmM = *(*int32)(unsafe.Add(a, uint32(dm)+56))
	agi = bmM
Gr:
	agj = *(*int32)(unsafe.Add(a, uint32(agi)))
	if agj != 0 {
		dm = agj
		goto Gp
	}
dS:
	agk = *(*int32)(unsafe.Add(a, uint32(agb)+12))
	if 0 <= agk {
		goto Gs
	}
Gt:
	o = h9
e:
	bm1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bm1 < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	bm2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	switch bm2 - 27 {
	case 0:
		goto Gu
	case 1:
		goto Gv
	case 2:
		goto Gw
	default:
	}
	if o&1024 != 0 {
		goto Gx
	}
	ah5 = o
Gy:
	bC = ah5
s:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bD < 0 {
		goto aM
	}
	xr = bC & -268436481
	if bC&1073741824 != 0 {
		goto Gz
	}
	ah6 = xr
GA:
	ah7 = h + bD<<5
	ah8 = *(*int32)(unsafe.Add(a, uint32(ah7)))
	bnw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bnw) <= uint32(ah8) {
		goto GB
	}
	fp = ah6
GC:
	bnx = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ah8 < bnx {
		goto GD
	}
	aik = d + bD*24
	ail = *(*int32)(unsafe.Add(a, uint32(aik)))
	if ail == fp {
		goto aM
	}
	xt = fp
	aim = ail
	ain = aik
GE:
	if aim&(xt^-1) != 0 {
		goto GF
	}
	*(*int32)(unsafe.Add(a, uint32(ain))) = xt
	bnA = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aio = bnA + bD<<5
	aip = *(*int32)(unsafe.Add(a, uint32(aio)+20))
	if aip == 0 {
		goto dT
	}
	dr = aip
GG:
	aiq = *(*int32)(unsafe.Add(a, uint32(dr)+44))
	air = l3 + int32(uint32(aiq)>>3)&536870908
	bnB = *(*int32)(unsafe.Add(a, uint32(air)))
	*(*int32)(unsafe.Add(a, uint32(air))) = int32(int64(bnB) | int64(int32(1)<<(uint(aiq)%32)))
	bnC = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if bnC < 0 {
		goto GH
	}
	bnI = *(*int32)(unsafe.Add(a, uint32(dr)+56))
	aiv = bnI
GI:
	aiw = *(*int32)(unsafe.Add(a, uint32(aiv)))
	if aiw != 0 {
		dr = aiw
		goto GG
	}
dT:
	aix = *(*int32)(unsafe.Add(a, uint32(aio)+12))
	if 0 <= aix {
		goto GJ
	}
aM:
	lz = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if lz == 0 {
		b = c
		goto a
	}
	aiN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aiN < 0 {
		b = c
		goto a
	}
	bnX = *(*int32)(unsafe.Add(a, uint32(lz)+16))
	aiO = bnX & 32
	lA = d + aiN*24
	aiP = int32(*(*uint8)(unsafe.Add(a, uint32(lA)+4)))
	bnY = *(*int32)(unsafe.Add(a, uint32(lA)+20))
	if lz == bnY {
		goto GK
	}
GL:
	if aiO != 0 {
		goto GM
	}
	aiR = 2
GN:
	bnZ = aiP&253 | aiR
	*(*uint8)(unsafe.Add(a, uint32(lA)+4)) = uint8(bnZ)
	*(*int32)(unsafe.Add(a, uint32(lA)+20)) = lz
	lB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn0 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aiS = bn0 + lB<<5
	aiT = *(*int32)(unsafe.Add(a, uint32(aiS)+20))
	if aiT == 0 {
		goto dU
	}
	ds = aiT
GO:
	aiU = *(*int32)(unsafe.Add(a, uint32(ds)+44))
	aiV = l3 + int32(uint32(aiU)>>3)&536870908
	bn1 = *(*int32)(unsafe.Add(a, uint32(aiV)))
	*(*int32)(unsafe.Add(a, uint32(aiV))) = int32(int64(bn1) | int64(int32(1)<<(uint(aiU)%32)))
	bn2 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if bn2 < 0 {
		goto GP
	}
	bn8 = *(*int32)(unsafe.Add(a, uint32(ds)+56))
	aiZ = bn8
GQ:
	ai0 = *(*int32)(unsafe.Add(a, uint32(aiZ)))
	if ai0 != 0 {
		ds = ai0
		goto GO
	}
dU:
	ai1 = *(*int32)(unsafe.Add(a, uint32(aiS)+12))
	if 0 <= ai1 {
		goto GR
	}
GS:
	b = c
	goto a
mC:
	bi7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	switch bi7 & 3 {
	case 0:
		hS = 2
		goto fx
	case 1:
		goto GT
	default:
	}
	hS = 8
fx:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bz < 0 {
		b = c
		goto a
	}
	aah = h + bz<<5
	bi8 = *(*int32)(unsafe.Add(a, uint32(aah)))
	bi9 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bi8 < bi9 {
		goto GU
	}
	aap = d + bz*24
	aaq = *(*int32)(unsafe.Add(a, uint32(aap)))
	if aaq == hS {
		b = c
		goto a
	}
	vp = hS
	aar = aaq
	aas = aap
GV:
	if aar&(vp^-1) != 0 {
		goto GW
	}
	*(*int32)(unsafe.Add(a, uint32(aas))) = vp
	bjc = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aat = bjc + bz<<5
	aau = *(*int32)(unsafe.Add(a, uint32(aat)+20))
	if aau == 0 {
		goto dV
	}
	c5 = aau
GX:
	aav = *(*int32)(unsafe.Add(a, uint32(c5)+44))
	aaw = l3 + int32(uint32(aav)>>3)&536870908
	bjd = *(*int32)(unsafe.Add(a, uint32(aaw)))
	*(*int32)(unsafe.Add(a, uint32(aaw))) = int32(int64(bjd) | int64(int32(1)<<(uint(aav)%32)))
	bje = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if bje < 0 {
		goto GY
	}
	bjk = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	aaA = bjk
GZ:
	aaB = *(*int32)(unsafe.Add(a, uint32(aaA)))
	if aaB != 0 {
		c5 = aaB
		goto GX
	}
dV:
	aaC = *(*int32)(unsafe.Add(a, uint32(aat)+12))
	if 0 <= aaC {
		goto G0
	}
G1:
	b = c
	goto a
lR:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bx < 0 {
		goto I
	}
	if f&1073742848 != 0 {
		goto G2
	}
	uw = f
G3:
	Xk = uw & -268435457
	if uw&1024 != 0 {
		goto G4
	}
	hO = Xk
G5:
	if hO&1073741824 != 0 {
		goto G6
	}
	Xl = hO
G7:
	Xm = h + bx<<5
	Xn = *(*int32)(unsafe.Add(a, uint32(Xm)))
	bgO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bgO) <= uint32(Xn) {
		goto G8
	}
	eW = Xl
G9:
	bgP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Xn < bgP {
		goto Ha
	}
	Xz = d + bx*24
	XA = *(*int32)(unsafe.Add(a, uint32(Xz)))
	if XA == eW {
		goto dW
	}
	uy = eW
	XB = XA
	XC = Xz
Hb:
	if XB&(uy^-1) != 0 {
		goto Hc
	}
	*(*int32)(unsafe.Add(a, uint32(XC))) = uy
	bgS = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	XD = bgS + bx<<5
	XE = *(*int32)(unsafe.Add(a, uint32(XD)+20))
	if XE == 0 {
		goto dX
	}
	c0 = XE
Hd:
	XF = *(*int32)(unsafe.Add(a, uint32(c0)+44))
	XG = l3 + int32(uint32(XF)>>3)&536870908
	bgT = *(*int32)(unsafe.Add(a, uint32(XG)))
	*(*int32)(unsafe.Add(a, uint32(XG))) = int32(int64(bgT) | int64(int32(1)<<(uint(XF)%32)))
	bgU = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if bgU < 0 {
		goto He
	}
	bg0 = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	XK = bg0
Hf:
	XL = *(*int32)(unsafe.Add(a, uint32(XK)))
	if XL != 0 {
		c0 = XL
		goto Hd
	}
dX:
	XM = *(*int32)(unsafe.Add(a, uint32(XD)+12))
	if 0 <= XM {
		goto Hg
	}
dW:
	X2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if X2 < 0 {
		goto dY
	}
	uH = d + X2*24
	bhf = int32(*(*uint8)(unsafe.Add(a, uint32(uH)+1)))
	if bhf&1 == 0 {
		goto dY
	}
	kL = *(*int32)(unsafe.Add(a, uint32(uH)+20))
	if kL == 0 {
		goto dY
	}
	uI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hP = d + uI*24
	bhg = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+1)))
	if bhg&4 != 0 {
		uK = uI
		goto fy
	}
	if uI < 0 {
		goto I
	}
	bhh = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+16)))
	uJ = 0
	bhi = int32(*(*uint8)(unsafe.Add(a, uint32(uH)+4)))
	X3 = 2
	X4 = base.B2i32(bhh&32 == uJ) & int32(uint32(bhi&X3)>>1)
	bhj = *(*int32)(unsafe.Add(a, uint32(hP)+20))
	X5 = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+4)))
	if X4^base.B2i32(X5&X3 == uJ) != 0 {
		goto Hh
	}
	X6 = uJ
Hi:
	if X6 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(hP)+20)) = kL
	if X4 != 0 {
		goto Hj
	}
	X7 = 0
Hk:
	bhk = X5&253 | X7
	*(*uint8)(unsafe.Add(a, uint32(hP)+4)) = uint8(bhk)
Hl:
	kN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bho = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	X9 = bho + kN<<5
	Ya = *(*int32)(unsafe.Add(a, uint32(X9)+20))
	if Ya == 0 {
		goto dZ
	}
	c1 = Ya
Hm:
	Yb = *(*int32)(unsafe.Add(a, uint32(c1)+44))
	Yc = l3 + int32(uint32(Yb)>>3)&536870908
	bhp = *(*int32)(unsafe.Add(a, uint32(Yc)))
	*(*int32)(unsafe.Add(a, uint32(Yc))) = int32(int64(bhp) | int64(int32(1)<<(uint(Yb)%32)))
	bhq = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if bhq < 0 {
		goto Hn
	}
	bhw = *(*int32)(unsafe.Add(a, uint32(c1)+56))
	Yg = bhw
Ho:
	Yh = *(*int32)(unsafe.Add(a, uint32(Yg)))
	if Yh != 0 {
		c1 = Yh
		goto Hm
	}
dZ:
	Yi = *(*int32)(unsafe.Add(a, uint32(X9)+12))
	if 0 <= Yi {
		goto Hp
	}
I:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if kQ == 167 {
		goto Hq
	}
Hr:
	Yy = f&-1026 | f<<1&2
	Yz = f & -1073741824
	if Yz == 0 {
		kR = Yy
		goto fz
	}
	uT = Yz | Yy
	if kQ == 167 {
		uU = uT
		goto d0
	}
	bhM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if bhM == 8 {
		uU = uT
		goto d0
	}
	kR = uT
fz:
	switch kQ - 152 {
	case 0, 17:
		goto Hs
	default:
		kS = kR
	}
fA:
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if by < 0 {
		goto aN
	}
	YD = kS & -268435457
	if kS&1024 != 0 {
		goto Ht
	}
	hQ = YD
Hu:
	if hQ&1073741824 != 0 {
		goto Hv
	}
	YE = hQ
Hw:
	YF = h + by<<5
	YG = *(*int32)(unsafe.Add(a, uint32(YF)))
	bhN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bhN) <= uint32(YG) {
		goto Hx
	}
	eX = YE
Hy:
	bhO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if YG < bhO {
		goto Hz
	}
	YS = d + by*24
	YT = *(*int32)(unsafe.Add(a, uint32(YS)))
	if YT == eX {
		goto aN
	}
	uW = eX
	YU = YT
	YV = YS
HA:
	if YU&(uW^-1) != 0 {
		goto HB
	}
	*(*int32)(unsafe.Add(a, uint32(YV))) = uW
	bhR = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	YW = bhR + by<<5
	YX = *(*int32)(unsafe.Add(a, uint32(YW)+20))
	if YX == 0 {
		goto d1
	}
	c2 = YX
HC:
	YY = *(*int32)(unsafe.Add(a, uint32(c2)+44))
	YZ = l3 + int32(uint32(YY)>>3)&536870908
	bhS = *(*int32)(unsafe.Add(a, uint32(YZ)))
	*(*int32)(unsafe.Add(a, uint32(YZ))) = int32(int64(bhS) | int64(int32(1)<<(uint(YY)%32)))
	bhT = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if bhT < 0 {
		goto HD
	}
	bhZ = *(*int32)(unsafe.Add(a, uint32(c2)+56))
	Y3 = bhZ
HE:
	Y4 = *(*int32)(unsafe.Add(a, uint32(Y3)))
	if Y4 != 0 {
		c2 = Y4
		goto HC
	}
d1:
	Y5 = *(*int32)(unsafe.Add(a, uint32(YW)+12))
	if 0 <= Y5 {
		goto HF
	}
aN:
	Zl = *(*int32)(unsafe.Add(a, uint32(e)))
	if Zl < 0 {
		goto d2
	}
	u5 = d + Zl*24
	bie = int32(*(*uint8)(unsafe.Add(a, uint32(u5)+1)))
	if bie&1 == 0 {
		goto d2
	}
	kW = *(*int32)(unsafe.Add(a, uint32(u5)+20))
	if kW == 0 {
		goto d2
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hR = d + u6*24
	bif = int32(*(*uint8)(unsafe.Add(a, uint32(hR)+1)))
	if bif&4 != 0 {
		vg = u6
		goto fB
	}
	if u6 < 0 {
		b = c
		goto a
	}
	big = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+16)))
	u7 = 0
	bih = int32(*(*uint8)(unsafe.Add(a, uint32(u5)+4)))
	Zm = 2
	Zn = base.B2i32(big&32 == u7) & int32(uint32(bih&Zm)>>1)
	bii = *(*int32)(unsafe.Add(a, uint32(hR)+20))
	Zo = int32(*(*uint8)(unsafe.Add(a, uint32(hR)+4)))
	if Zn^base.B2i32(Zo&Zm == u7) != 0 {
		goto HG
	}
	Zp = u7
HH:
	if Zp != 0 {
		b = c
		goto a
	}
	if Zn != 0 {
		goto HI
	}
	Zq = 0
HJ:
	bij = Zo&253 | Zq
	*(*uint8)(unsafe.Add(a, uint32(hR)+4)) = uint8(bij)
	*(*int32)(unsafe.Add(a, uint32(hR)+20)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bik = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	Zr = bik + kX<<5
	Zs = *(*int32)(unsafe.Add(a, uint32(Zr)+20))
	if Zs == 0 {
		goto d3
	}
	c3 = Zs
HK:
	Zt = *(*int32)(unsafe.Add(a, uint32(c3)+44))
	Zu = l3 + int32(uint32(Zt)>>3)&536870908
	bil = *(*int32)(unsafe.Add(a, uint32(Zu)))
	*(*int32)(unsafe.Add(a, uint32(Zu))) = int32(int64(bil) | int64(int32(1)<<(uint(Zt)%32)))
	bim = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if bim < 0 {
		goto HL
	}
	bis = *(*int32)(unsafe.Add(a, uint32(c3)+56))
	Zy = bis
HM:
	Zz = *(*int32)(unsafe.Add(a, uint32(Zy)))
	if Zz != 0 {
		c3 = Zz
		goto HK
	}
d3:
	ZA = *(*int32)(unsafe.Add(a, uint32(Zr)+12))
	if 0 <= ZA {
		goto HN
	}
HO:
	b = c
	goto a
lX:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bv < 0 {
		goto J
	}
	if f&384 == 0 {
		goto fC
	}
	bfo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 1 < uint32(bfo-7) {
		goto fC
	}
	kw = f | -2147483648
fD:
	Vi = kw & -268435457
	if kw&1024 != 0 {
		goto HP
	}
	hK = Vi
HQ:
	if hK&1073741824 != 0 {
		goto HR
	}
	Vj = hK
HS:
	Vk = h + bv<<5
	Vl = *(*int32)(unsafe.Add(a, uint32(Vk)))
	bfq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bfq) <= uint32(Vl) {
		goto HT
	}
	eR = Vj
HU:
	bfr = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Vl < bfr {
		goto HV
	}
	Vx = d + bv*24
	Vy = *(*int32)(unsafe.Add(a, uint32(Vx)))
	if Vy == eR {
		goto d4
	}
	t0 = eR
	Vz = Vy
	VA = Vx
HW:
	if Vz&(t0^-1) != 0 {
		goto HX
	}
	*(*int32)(unsafe.Add(a, uint32(VA))) = t0
	bfu = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	VB = bfu + bv<<5
	VC = *(*int32)(unsafe.Add(a, uint32(VB)+20))
	if VC == 0 {
		goto d5
	}
	cX = VC
HY:
	VD = *(*int32)(unsafe.Add(a, uint32(cX)+44))
	VE = l3 + int32(uint32(VD)>>3)&536870908
	bfv = *(*int32)(unsafe.Add(a, uint32(VE)))
	*(*int32)(unsafe.Add(a, uint32(VE))) = int32(int64(bfv) | int64(int32(1)<<(uint(VD)%32)))
	bfw = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if bfw < 0 {
		goto HZ
	}
	bfC = *(*int32)(unsafe.Add(a, uint32(cX)+56))
	VI = bfC
H0:
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)))
	if VJ != 0 {
		cX = VJ
		goto HY
	}
d5:
	VK = *(*int32)(unsafe.Add(a, uint32(VB)+12))
	if 0 <= VK {
		goto H1
	}
d4:
	V0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if V0 < 0 {
		goto d6
	}
	t9 = d + V0*24
	bfR = int32(*(*uint8)(unsafe.Add(a, uint32(t9)+1)))
	if bfR&1 == 0 {
		goto d6
	}
	kA = *(*int32)(unsafe.Add(a, uint32(t9)+20))
	if kA == 0 {
		goto d6
	}
	ua = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hL = d + ua*24
	bfS = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+1)))
	if bfS&4 != 0 {
		uc = ua
		goto fE
	}
	if ua < 0 {
		goto J
	}
	bfT = int32(*(*uint8)(unsafe.Add(a, uint32(kA)+16)))
	ub = 0
	bfU = int32(*(*uint8)(unsafe.Add(a, uint32(t9)+4)))
	V1 = 2
	V2 = base.B2i32(bfT&32 == ub) & int32(uint32(bfU&V1)>>1)
	bfV = *(*int32)(unsafe.Add(a, uint32(hL)+20))
	V3 = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+4)))
	if V2^base.B2i32(V3&V1 == ub) != 0 {
		goto H2
	}
	V4 = ub
H3:
	if V4 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(hL)+20)) = kA
	if V2 != 0 {
		goto H4
	}
	V5 = 0
H5:
	bfW = V3&253 | V5
	*(*uint8)(unsafe.Add(a, uint32(hL)+4)) = uint8(bfW)
H6:
	kC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf0 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	V7 = bf0 + kC<<5
	V8 = *(*int32)(unsafe.Add(a, uint32(V7)+20))
	if V8 == 0 {
		goto d7
	}
	cY = V8
H7:
	V9 = *(*int32)(unsafe.Add(a, uint32(cY)+44))
	Wa = l3 + int32(uint32(V9)>>3)&536870908
	bf1 = *(*int32)(unsafe.Add(a, uint32(Wa)))
	*(*int32)(unsafe.Add(a, uint32(Wa))) = int32(int64(bf1) | int64(int32(1)<<(uint(V9)%32)))
	bf2 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if bf2 < 0 {
		goto H8
	}
	bf8 = *(*int32)(unsafe.Add(a, uint32(cY)+56))
	We = bf8
H9:
	Wf = *(*int32)(unsafe.Add(a, uint32(We)))
	if Wf != 0 {
		cY = Wf
		goto H7
	}
d7:
	Wg = *(*int32)(unsafe.Add(a, uint32(V7)+12))
	if 0 <= Wg {
		goto Ia
	}
J:
	hM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eS = int32(1) << (uint(hM) % 32)
	if eS&960 == 0 {
		eT = eS
		goto d8
	}
	if int32(int64(f)^int64(eS))&1022 == 0 {
		goto Ib
	}
	if uint32(hM-9) < 4294967294 {
		goto fF
	}
	if f&384 == 0 {
		goto fF
	}
	eT = int32(int64(eS) | int64(int32(-1073741824)))
d8:
	if hM != 7 {
		goto Ic
	}
	if f&3 != 0 {
		goto Id
	}
	ul = eT
Ie:
	if f&256 != 0 {
		goto If
	}
	Wz = ul | f&(f<<24>>31)&553646080
	WA = f & 764
	if WA == 0 {
		eU = Wz
		goto aO
	}
	if f&2 != 0 {
		goto Ig
	}
	WB = 2097152
Ih:
	eU = Wz | (WA<<10 | WB)
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bw < 0 {
		b = c
		goto a
	}
	WC = eU & -268435457
	if eU&1024 != 0 {
		goto Ii
	}
	hN = WC
Ij:
	if hN&1073741824 != 0 {
		goto Ik
	}
	WD = hN
Il:
	WE = h + bw<<5
	WF = *(*int32)(unsafe.Add(a, uint32(WE)))
	bgn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bgn) <= uint32(WF) {
		goto Im
	}
	eV = WD
In:
	bgo = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if WF < bgo {
		goto Io
	}
	WR = d + bw*24
	WS = *(*int32)(unsafe.Add(a, uint32(WR)))
	if WS == eV {
		b = c
		goto a
	}
	un = eV
	WT = WS
	WU = WR
Ip:
	if WT&(un^-1) != 0 {
		goto Iq
	}
	*(*int32)(unsafe.Add(a, uint32(WU))) = un
	bgr = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	WV = bgr + bw<<5
	WW = *(*int32)(unsafe.Add(a, uint32(WV)+20))
	if WW == 0 {
		goto d9
	}
	cZ = WW
Ir:
	WX = *(*int32)(unsafe.Add(a, uint32(cZ)+44))
	WY = l3 + int32(uint32(WX)>>3)&536870908
	bgs = *(*int32)(unsafe.Add(a, uint32(WY)))
	*(*int32)(unsafe.Add(a, uint32(WY))) = int32(int64(bgs) | int64(int32(1)<<(uint(WX)%32)))
	bgt = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if bgt < 0 {
		goto Is
	}
	bgz = *(*int32)(unsafe.Add(a, uint32(cZ)+56))
	W2 = bgz
It:
	W3 = *(*int32)(unsafe.Add(a, uint32(W2)))
	if W3 != 0 {
		cZ = W3
		goto Ir
	}
d9:
	W4 = *(*int32)(unsafe.Add(a, uint32(WV)+12))
	if 0 <= W4 {
		goto Iu
	}
Iv:
	b = c
	goto a
lK:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bu < 0 {
		b = c
		goto a
	}
	UH = h + bu<<5
	beX = *(*int32)(unsafe.Add(a, uint32(UH)))
	beY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if beX < beY {
		goto Iw
	}
	UN = 12
	UO = d + bu*24
	UP = *(*int32)(unsafe.Add(a, uint32(UO)))
	if UP == UN {
		b = c
		goto a
	}
	tQ = UN
	UQ = UO
	UR = UP
Ix:
	if UR&(tQ^-1) != 0 {
		goto Iy
	}
	*(*int32)(unsafe.Add(a, uint32(UQ))) = tQ
	be1 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	US = be1 + bu<<5
	UT = *(*int32)(unsafe.Add(a, uint32(US)+20))
	if UT == 0 {
		goto ea
	}
	cW = UT
Iz:
	UU = *(*int32)(unsafe.Add(a, uint32(cW)+44))
	UV = l3 + int32(uint32(UU)>>3)&536870908
	be2 = *(*int32)(unsafe.Add(a, uint32(UV)))
	*(*int32)(unsafe.Add(a, uint32(UV))) = int32(int64(be2) | int64(int32(1)<<(uint(UU)%32)))
	be3 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if be3 < 0 {
		goto IA
	}
	be9 = *(*int32)(unsafe.Add(a, uint32(cW)+56))
	UZ = be9
IB:
	U0 = *(*int32)(unsafe.Add(a, uint32(UZ)))
	if U0 != 0 {
		cW = U0
		goto Iz
	}
ea:
	U1 = *(*int32)(unsafe.Add(a, uint32(US)+12))
	if 0 <= U1 {
		goto IC
	}
ID:
	b = c
	goto a
lZ:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bt < 0 {
		b = c
		goto a
	}
	T7 = h + bt<<5
	bew = *(*int32)(unsafe.Add(a, uint32(T7)))
	bex = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bew < bex {
		goto IE
	}
	Ud = 16
	Ue = d + bt*24
	Uf = *(*int32)(unsafe.Add(a, uint32(Ue)))
	if Uf == Ud {
		b = c
		goto a
	}
	tG = Ud
	Ug = Ue
	Uh = Uf
IF:
	if Uh&(tG^-1) != 0 {
		goto IG
	}
	*(*int32)(unsafe.Add(a, uint32(Ug))) = tG
	beA = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	Ui = beA + bt<<5
	Uj = *(*int32)(unsafe.Add(a, uint32(Ui)+20))
	if Uj == 0 {
		goto eb
	}
	cV = Uj
IH:
	Uk = *(*int32)(unsafe.Add(a, uint32(cV)+44))
	Ul = l3 + int32(uint32(Uk)>>3)&536870908
	beB = *(*int32)(unsafe.Add(a, uint32(Ul)))
	*(*int32)(unsafe.Add(a, uint32(Ul))) = int32(int64(beB) | int64(int32(1)<<(uint(Uk)%32)))
	beC = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if beC < 0 {
		goto II
	}
	beI = *(*int32)(unsafe.Add(a, uint32(cV)+56))
	Up = beI
IJ:
	Uq = *(*int32)(unsafe.Add(a, uint32(Up)))
	if Uq != 0 {
		cV = Uq
		goto IH
	}
eb:
	Ur = *(*int32)(unsafe.Add(a, uint32(Ui)+12))
	if 0 <= Ur {
		goto IK
	}
IL:
	b = c
	goto a
lJ:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bs < 0 {
		b = c
		goto a
	}
	Tn = f << 25 >> 31 & -1073741760
	if f&958 != 0 {
		goto IM
	}
	ko = Tn
IN:
	if f&256 != 0 {
		goto IO
	}
	To = ko
IP:
	if l4&65536 != 0 {
		goto IQ
	}
	hJ = To
IR:
	if hJ&1073741824 != 0 {
		goto IS
	}
	Tp = hJ
IT:
	Tq = h + bs<<5
	Tr = *(*int32)(unsafe.Add(a, uint32(Tq)))
	bd5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bd5) <= uint32(Tr) {
		goto IU
	}
	eQ = Tp
IV:
	bd6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Tr < bd6 {
		goto IW
	}
	TD = d + bs*24
	TE = *(*int32)(unsafe.Add(a, uint32(TD)))
	if TE == eQ {
		b = c
		goto a
	}
	tw = eQ
	TF = TE
	TG = TD
IX:
	if TF&(tw^-1) != 0 {
		goto IY
	}
	*(*int32)(unsafe.Add(a, uint32(TG))) = tw
	bd9 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	TH = bd9 + bs<<5
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+20))
	if TI == 0 {
		goto ec
	}
	cU = TI
IZ:
	TJ = *(*int32)(unsafe.Add(a, uint32(cU)+44))
	TK = l3 + int32(uint32(TJ)>>3)&536870908
	bea = *(*int32)(unsafe.Add(a, uint32(TK)))
	*(*int32)(unsafe.Add(a, uint32(TK))) = int32(int64(bea) | int64(int32(1)<<(uint(TJ)%32)))
	beb = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if beb < 0 {
		goto I0
	}
	beh = *(*int32)(unsafe.Add(a, uint32(cU)+56))
	TO = beh
I1:
	TP = *(*int32)(unsafe.Add(a, uint32(TO)))
	if TP != 0 {
		cU = TP
		goto IZ
	}
ec:
	TQ = *(*int32)(unsafe.Add(a, uint32(TH)+12))
	if 0 <= TQ {
		goto I2
	}
I3:
	b = c
	goto a
lI:
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if F < 0 {
		b = c
		goto a
	}
	Sw = 0
	tg = f | j
	if int32(uint32(tg&256)>>8) != 0 {
		goto I4
	}
	Sx = Sw
I5:
	if l4&65536 != 0 {
		goto I6
	}
	w = Sx
I7:
	Sy = 1
	th = 2
	Sz = 1022
	cR = j<<(uint(Sy)%32)&th | j&Sz
	cS = f<<(uint(Sy)%32)&th | f&Sz
	switch u - th {
	case 0, 1:
		goto I8
	case 2, 10:
		goto I9
	case 3:
		goto Ja
	case 4, 5:
		goto Jb
	case 6, 51:
		SE = -1073741760
		goto fG
	case 7, 8, 9:
		goto Jc
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
		goto Jd
	default:
	}
	if cS != 16 {
		goto fH
	}
	if cR != 16 {
		goto fH
	}
	if F < 0 {
		goto ed
	}
	bdw = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	ti = bdw + F*24
	bdx = int32(*(*uint8)(unsafe.Add(a, uint32(ti)+4)))
	if bdx&1 == 0 {
		goto ed
	}
	bdy = int32(*(*uint8)(unsafe.Add(a, uint32(ti)+16)))
	if bdy != 0 {
		goto ed
	}
	bdz = int32(*(*uint8)(unsafe.Add(a, uint32(ti)+17)))
	if bdz != 1 {
		goto Je
	}
ed:
	z = w | 48
f:
	SF = z & -268435457
	if z&1024 != 0 {
		goto Jf
	}
	hI = SF
Jg:
	if hI&1073741824 != 0 {
		goto Jh
	}
	SG = hI
Ji:
	SH = h + F<<5
	SI = *(*int32)(unsafe.Add(a, uint32(SH)))
	bdE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bdE) <= uint32(SI) {
		goto Jj
	}
	eP = SG
Jk:
	bdF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if SI < bdF {
		goto Jl
	}
	SU = d + F*24
	SV = *(*int32)(unsafe.Add(a, uint32(SU)))
	if SV == eP {
		b = c
		goto a
	}
	tm = eP
	SW = SV
	SX = SU
Jm:
	if SW&(tm^-1) != 0 {
		goto Jn
	}
	*(*int32)(unsafe.Add(a, uint32(SX))) = tm
	bdI = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	SY = bdI + F<<5
	SZ = *(*int32)(unsafe.Add(a, uint32(SY)+20))
	if SZ == 0 {
		goto ee
	}
	cT = SZ
Jo:
	S0 = *(*int32)(unsafe.Add(a, uint32(cT)+44))
	S1 = l3 + int32(uint32(S0)>>3)&536870908
	bdJ = *(*int32)(unsafe.Add(a, uint32(S1)))
	*(*int32)(unsafe.Add(a, uint32(S1))) = int32(int64(bdJ) | int64(int32(1)<<(uint(S0)%32)))
	bdK = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if bdK < 0 {
		goto Jp
	}
	bdQ = *(*int32)(unsafe.Add(a, uint32(cT)+56))
	S5 = bdQ
Jq:
	S6 = *(*int32)(unsafe.Add(a, uint32(S5)))
	if S6 != 0 {
		cT = S6
		goto Jo
	}
ee:
	S7 = *(*int32)(unsafe.Add(a, uint32(SY)+12))
	if 0 <= S7 {
		goto Jr
	}
Js:
	b = c
	goto a
I4:
	Sx = 1073742084
	goto I5
I6:
	w = Sw
	goto I7
fG:
	z = SE
	goto f
Je:
	SE = w | 16
	goto fG
Jd:
	base.Wasm_trap_unreachable()
	for {
	}
Jb:
	z = w | 16
	goto f
Jc:
	if f&j&64 != 0 {
		goto Jt
	}
	tk = w
Ju:
	if (cR|cS)&958 != 0 {
		goto Jv
	}
	SD = tk
Jw:
	z = SD
	goto f
Ja:
	z = w | 16
	goto f
I9:
	SC = 32
	if base.B2i32(cS != SC)&base.B2i32(cR != SC) == 0 {
		goto Jx
	}
	z = w | 48
	goto f
I8:
	if cS != 16 {
		goto fI
	}
	if cR != 16 {
		goto fI
	}
	if F < 0 {
		goto ef
	}
	bdA = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	tj = bdA + F*24
	bdB = int32(*(*uint8)(unsafe.Add(a, uint32(tj)+4)))
	if bdB&1 == 0 {
		goto ef
	}
	bdC = int32(*(*uint8)(unsafe.Add(a, uint32(tj)+16)))
	if bdC != 0 {
		goto ef
	}
	bdD = int32(*(*uint8)(unsafe.Add(a, uint32(tj)+17)))
	if bdD != 1 {
		goto Jy
	}
ef:
	z = w | 48
	goto f
fH:
	SA = 32
	if base.B2i32(cS != SA)&base.B2i32(cR != SA) == 0 {
		goto Jz
	}
	if cS != 128 {
		goto fJ
	}
	if cR != 128 {
		goto fJ
	}
	z = tg&553646080 | w | 1073741952
	goto f
Jz:
	z = w | 32
	goto f
fJ:
	if f&j&128 != 0 {
		z = tg&553646080 | w | 1073742000
		goto f
	}
	z = w | 48
	goto f
fI:
	SB = 32
	if base.B2i32(cS != SB)&base.B2i32(cR != SB) == 0 {
		goto JA
	}
	z = w | 48
	goto f
Jy:
	z = w | 16
	goto f
JA:
	z = w | 32
	goto f
Jx:
	z = w | 32
	goto f
Jt:
	tk = w | -1073741760
	goto Ju
Jv:
	SD = tk | 16
	goto Jw
Jf:
	hI = SF | -520094722
	goto Jg
Jh:
	SG = hI | -2147483648
	goto Ji
Jj:
	eP = hI
	goto Jk
Jl:
	SJ = d + F*24
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)))
	bdG = int32(*(*uint8)(unsafe.Add(a, uint32(SH)+28)))
	SL = 2
	SM = int32(uint32(bdG)>>(uint(SL)%32)) & 3
	if SM == SL {
		goto JB
	}
	SN = -520093697
JC:
	if SM != 0 {
		goto JD
	}
	SO = 0
JE:
	if eP&-2147482624 != 0 {
		goto JF
	}
	kl = eP
JG:
	SP = kl | -2147483648
	SQ = 1073741888
	if kl&SQ == SQ {
		goto JH
	}
	tl = kl
JI:
	SR = 1073742080
	if tl&SR == SR {
		goto JJ
	}
	SS = tl
JK:
	ST = SO | SS
	if SK == ST {
		b = c
		goto a
	}
	tm = ST
	SW = SK
	SX = SJ
	goto Jm
JB:
	SN = -1067384704
	goto JC
JD:
	SO = SN
	goto JE
JF:
	kl = eP | -1073741824
	goto JG
JH:
	tl = SP
	goto JI
JJ:
	SS = SP
	goto JK
Jn:
	Fn9384(m, l0, l2, F)
	a = m.M
	bdH = m.ExcPending
	if bdH != 0 {
		goto b
	}
	goto c
Jp:
	bdL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bdM = *(*int32)(unsafe.Add(a, uint32(cT)+48))
	S2 = *(*int32)(unsafe.Add(a, uint32(bdL+bdM*56)+20))
	if S2 == 0 {
		goto ee
	}
	bdN = *(*int32)(unsafe.Add(a, uint32(cT)+64))
	S3 = S2
	km = 0
JL:
	bdO = *(*int32)(unsafe.Add(a, uint32(bdN+km)))
	if F == bdO {
		bdP = *(*int32)(unsafe.Add(a, uint32(cT)+56))
		S5 = bdP + km
		goto Jq
	}
	S4 = S3 - 1
	if S4 != 0 {
		S3 = S4
		km = km + 4
		goto JL
	}
	goto ee
Jr:
	S8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bdR = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kn = S7
JM:
	S = bdR + kn*36
	tn = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if 0 <= tn {
		goto JN
	}
JO:
	to = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if 0 <= to {
		goto JP
	}
JQ:
	tp = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if 0 <= tp {
		goto JR
	}
JS:
	bdV = int32(*(*uint8)(unsafe.Add(a, uint32(S8+kn*28)+24)))
	if bdV == 137 {
		goto JT
	}
	Tf = kn + 1
	bdY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bdY) <= uint32(Tf) {
		goto aP
	}
	bdZ = int32(*(*uint8)(unsafe.Add(a, uint32(S8+Tf*28)+24)))
	if bdZ != 137 {
		goto aP
	}
	ts = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if 0 <= ts {
		goto JU
	}
JV:
	tt = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if 0 <= tt {
		goto JW
	}
JX:
	Ti = *(*int32)(unsafe.Add(a, uint32(S)+52))
	if Ti < 0 {
		goto aP
	}
	tu = Ti
JY:
	Tj = l3 + int32(uint32(tu)>>3)&536870908
	bd2 = *(*int32)(unsafe.Add(a, uint32(Tj)))
	*(*int32)(unsafe.Add(a, uint32(Tj))) = int32(int64(bd2) | int64(int32(1)<<(uint(tu)%32)))
aP:
	bd3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if F != bd3 {
		goto JZ
	}
	Tl = 24
J0:
	Tm = *(*int32)(unsafe.Add(a, uint32(Tl+S)))
	if 0 <= Tm {
		kn = Tm
		goto JM
	}
	goto Js
JN:
	S9 = l3 + int32(uint32(tn)>>3)&536870908
	bdS = *(*int32)(unsafe.Add(a, uint32(S9)))
	*(*int32)(unsafe.Add(a, uint32(S9))) = int32(int64(bdS) | int64(int32(1)<<(uint(tn)%32)))
	goto JO
JP:
	Ta = l3 + int32(uint32(to)>>3)&536870908
	bdT = *(*int32)(unsafe.Add(a, uint32(Ta)))
	*(*int32)(unsafe.Add(a, uint32(Ta))) = int32(int64(bdT) | int64(int32(1)<<(uint(to)%32)))
	goto JQ
JR:
	Tb = l3 + int32(uint32(tp)>>3)&536870908
	bdU = *(*int32)(unsafe.Add(a, uint32(Tb)))
	*(*int32)(unsafe.Add(a, uint32(Tb))) = int32(int64(bdU) | int64(int32(1)<<(uint(tp)%32)))
	goto JS
JT:
	tq = *(*int32)(unsafe.Add(a, uint32(S-16)))
	if 0 <= tq {
		goto J1
	}
J2:
	tr = *(*int32)(unsafe.Add(a, uint32(S-24)))
	if 0 <= tr {
		goto J3
	}
J4:
	Te = *(*int32)(unsafe.Add(a, uint32(S-20)))
	if 0 <= Te {
		tu = Te
		goto JY
	}
	goto aP
J1:
	Tc = l3 + int32(uint32(tq)>>3)&536870908
	bdW = *(*int32)(unsafe.Add(a, uint32(Tc)))
	*(*int32)(unsafe.Add(a, uint32(Tc))) = int32(int64(bdW) | int64(int32(1)<<(uint(tq)%32)))
	goto J2
J3:
	Td = l3 + int32(uint32(tr)>>3)&536870908
	bdX = *(*int32)(unsafe.Add(a, uint32(Td)))
	*(*int32)(unsafe.Add(a, uint32(Td))) = int32(int64(bdX) | int64(int32(1)<<(uint(tr)%32)))
	goto J4
JU:
	Tg = l3 + int32(uint32(ts)>>3)&536870908
	bd0 = *(*int32)(unsafe.Add(a, uint32(Tg)))
	*(*int32)(unsafe.Add(a, uint32(Tg))) = int32(int64(bd0) | int64(int32(1)<<(uint(ts)%32)))
	goto JV
JW:
	Th = l3 + int32(uint32(tt)>>3)&536870908
	bd1 = *(*int32)(unsafe.Add(a, uint32(Th)))
	*(*int32)(unsafe.Add(a, uint32(Th))) = int32(int64(bd1) | int64(int32(1)<<(uint(tt)%32)))
	goto JX
JZ:
	bd4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bd4 == F {
		goto J5
	}
	Tk = 32
J6:
	Tl = Tk
	goto J0
J5:
	Tk = 28
	goto J6
IM:
	ko = Tn | 16
	goto IN
IO:
	To = ko | 1073742080
	goto IP
IQ:
	hJ = ko
	goto IR
IS:
	Tp = hJ | -2147483648
	goto IT
IU:
	eQ = hJ
	goto IV
IW:
	Ts = d + bs*24
	Tt = *(*int32)(unsafe.Add(a, uint32(Ts)))
	bd7 = int32(*(*uint8)(unsafe.Add(a, uint32(Tq)+28)))
	Tu = 2
	Tv = int32(uint32(bd7)>>(uint(Tu)%32)) & 3
	if Tv == Tu {
		goto J7
	}
	Tw = -520093697
J8:
	if Tv != 0 {
		goto J9
	}
	Tx = 0
Ka:
	if eQ&-2147482624 != 0 {
		goto Kb
	}
	kp = eQ
Kc:
	Ty = kp | -2147483648
	Tz = 1073741888
	if kp&Tz == Tz {
		goto Kd
	}
	tv = kp
Ke:
	TA = 1073742080
	if tv&TA == TA {
		goto Kf
	}
	TB = tv
Kg:
	TC = Tx | TB
	if Tt == TC {
		b = c
		goto a
	}
	tw = TC
	TF = Tt
	TG = Ts
	goto IX
J7:
	Tw = -1067384704
	goto J8
J9:
	Tx = Tw
	goto Ka
Kb:
	kp = eQ | -1073741824
	goto Kc
Kd:
	tv = Ty
	goto Ke
Kf:
	TB = Ty
	goto Kg
IY:
	Fn9384(m, l0, l2, bs)
	a = m.M
	bd8 = m.ExcPending
	if bd8 != 0 {
		goto b
	}
	goto c
I0:
	bec = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bed = *(*int32)(unsafe.Add(a, uint32(cU)+48))
	TL = *(*int32)(unsafe.Add(a, uint32(bec+bed*56)+20))
	if TL == 0 {
		goto ec
	}
	bee = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	TM = TL
	kq = 0
Kh:
	bef = *(*int32)(unsafe.Add(a, uint32(bee+kq)))
	if bs == bef {
		beg = *(*int32)(unsafe.Add(a, uint32(cU)+56))
		TO = beg + kq
		goto I1
	}
	TN = TM - 1
	if TN != 0 {
		TM = TN
		kq = kq + 4
		goto Kh
	}
	goto ec
I2:
	TR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bei = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kr = TQ
Ki:
	T = bei + kr*36
	tx = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if 0 <= tx {
		goto Kj
	}
Kk:
	ty = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if 0 <= ty {
		goto Kl
	}
Km:
	tz = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if 0 <= tz {
		goto Kn
	}
Ko:
	bem = int32(*(*uint8)(unsafe.Add(a, uint32(TR+kr*28)+24)))
	if bem == 137 {
		goto Kp
	}
	TY = kr + 1
	bep = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bep) <= uint32(TY) {
		goto aQ
	}
	beq = int32(*(*uint8)(unsafe.Add(a, uint32(TR+TY*28)+24)))
	if beq != 137 {
		goto aQ
	}
	tC = *(*int32)(unsafe.Add(a, uint32(T)+56))
	if 0 <= tC {
		goto Kq
	}
Kr:
	tD = *(*int32)(unsafe.Add(a, uint32(T)+48))
	if 0 <= tD {
		goto Ks
	}
Kt:
	T2 = *(*int32)(unsafe.Add(a, uint32(T)+52))
	if T2 < 0 {
		goto aQ
	}
	tE = T2
Ku:
	T3 = l3 + int32(uint32(tE)>>3)&536870908
	bet = *(*int32)(unsafe.Add(a, uint32(T3)))
	*(*int32)(unsafe.Add(a, uint32(T3))) = int32(int64(bet) | int64(int32(1)<<(uint(tE)%32)))
aQ:
	beu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bs != beu {
		goto Kv
	}
	T5 = 24
Kw:
	T6 = *(*int32)(unsafe.Add(a, uint32(T5+T)))
	if 0 <= T6 {
		kr = T6
		goto Ki
	}
	goto I3
Kj:
	TS = l3 + int32(uint32(tx)>>3)&536870908
	bej = *(*int32)(unsafe.Add(a, uint32(TS)))
	*(*int32)(unsafe.Add(a, uint32(TS))) = int32(int64(bej) | int64(int32(1)<<(uint(tx)%32)))
	goto Kk
Kl:
	TT = l3 + int32(uint32(ty)>>3)&536870908
	bek = *(*int32)(unsafe.Add(a, uint32(TT)))
	*(*int32)(unsafe.Add(a, uint32(TT))) = int32(int64(bek) | int64(int32(1)<<(uint(ty)%32)))
	goto Km
Kn:
	TU = l3 + int32(uint32(tz)>>3)&536870908
	bel = *(*int32)(unsafe.Add(a, uint32(TU)))
	*(*int32)(unsafe.Add(a, uint32(TU))) = int32(int64(bel) | int64(int32(1)<<(uint(tz)%32)))
	goto Ko
Kp:
	tA = *(*int32)(unsafe.Add(a, uint32(T-16)))
	if 0 <= tA {
		goto Kx
	}
Ky:
	tB = *(*int32)(unsafe.Add(a, uint32(T-24)))
	if 0 <= tB {
		goto Kz
	}
KA:
	TX = *(*int32)(unsafe.Add(a, uint32(T-20)))
	if 0 <= TX {
		tE = TX
		goto Ku
	}
	goto aQ
Kx:
	TV = l3 + int32(uint32(tA)>>3)&536870908
	ben = *(*int32)(unsafe.Add(a, uint32(TV)))
	*(*int32)(unsafe.Add(a, uint32(TV))) = int32(int64(ben) | int64(int32(1)<<(uint(tA)%32)))
	goto Ky
Kz:
	TW = l3 + int32(uint32(tB)>>3)&536870908
	beo = *(*int32)(unsafe.Add(a, uint32(TW)))
	*(*int32)(unsafe.Add(a, uint32(TW))) = int32(int64(beo) | int64(int32(1)<<(uint(tB)%32)))
	goto KA
Kq:
	TZ = l3 + int32(uint32(tC)>>3)&536870908
	ber = *(*int32)(unsafe.Add(a, uint32(TZ)))
	*(*int32)(unsafe.Add(a, uint32(TZ))) = int32(int64(ber) | int64(int32(1)<<(uint(tC)%32)))
	goto Kr
Ks:
	T1 = l3 + int32(uint32(tD)>>3)&536870908
	bes = *(*int32)(unsafe.Add(a, uint32(T1)))
	*(*int32)(unsafe.Add(a, uint32(T1))) = int32(int64(bes) | int64(int32(1)<<(uint(tD)%32)))
	goto Kt
Kv:
	bev = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if bev == bs {
		goto KB
	}
	T4 = 32
KC:
	T5 = T4
	goto Kw
KB:
	T4 = 28
	goto KC
IE:
	T8 = d + bt*24
	T9 = *(*int32)(unsafe.Add(a, uint32(T8)))
	bey = int32(*(*uint8)(unsafe.Add(a, uint32(T7)+28)))
	Ua = 2
	Ub = int32(uint32(bey)>>(uint(Ua)%32)) & 3
	if Ub == Ua {
		goto KD
	}
	Uc = -520093697
KE:
	if Ub != 0 {
		goto KF
	}
	tF = 16
KG:
	if T9 == tF {
		b = c
		goto a
	}
	tG = tF
	Ug = T8
	Uh = T9
	goto IF
KD:
	Uc = -1067384688
	goto KE
KF:
	tF = Uc
	goto KG
IG:
	Fn9384(m, l0, l2, bt)
	a = m.M
	bez = m.ExcPending
	if bez != 0 {
		goto b
	}
	goto c
II:
	beD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	beE = *(*int32)(unsafe.Add(a, uint32(cV)+48))
	Um = *(*int32)(unsafe.Add(a, uint32(beD+beE*56)+20))
	if Um == 0 {
		goto eb
	}
	beF = *(*int32)(unsafe.Add(a, uint32(cV)+64))
	Un = Um
	ks = 0
KH:
	beG = *(*int32)(unsafe.Add(a, uint32(beF+ks)))
	if bt == beG {
		beH = *(*int32)(unsafe.Add(a, uint32(cV)+56))
		Up = beH + ks
		goto IJ
	}
	Uo = Un - 1
	if Uo != 0 {
		Un = Uo
		ks = ks + 4
		goto KH
	}
	goto eb
IK:
	Us = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	beJ = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kt = Ur
KI:
	U = beJ + kt*36
	tH = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if 0 <= tH {
		goto KJ
	}
KK:
	tI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if 0 <= tI {
		goto KL
	}
KM:
	tJ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if 0 <= tJ {
		goto KN
	}
KO:
	beN = int32(*(*uint8)(unsafe.Add(a, uint32(Us+kt*28)+24)))
	if beN == 137 {
		goto KP
	}
	Uz = kt + 1
	beQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(beQ) <= uint32(Uz) {
		goto aR
	}
	beR = int32(*(*uint8)(unsafe.Add(a, uint32(Us+Uz*28)+24)))
	if beR != 137 {
		goto aR
	}
	tM = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if 0 <= tM {
		goto KQ
	}
KR:
	tN = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if 0 <= tN {
		goto KS
	}
KT:
	UC = *(*int32)(unsafe.Add(a, uint32(U)+52))
	if UC < 0 {
		goto aR
	}
	tO = UC
KU:
	UD = l3 + int32(uint32(tO)>>3)&536870908
	beU = *(*int32)(unsafe.Add(a, uint32(UD)))
	*(*int32)(unsafe.Add(a, uint32(UD))) = int32(int64(beU) | int64(int32(1)<<(uint(tO)%32)))
aR:
	beV = *(*int32)(unsafe.Add(a, uint32(U)))
	if bt != beV {
		goto KV
	}
	UF = 24
KW:
	UG = *(*int32)(unsafe.Add(a, uint32(UF+U)))
	if 0 <= UG {
		kt = UG
		goto KI
	}
	goto IL
KJ:
	Ut = l3 + int32(uint32(tH)>>3)&536870908
	beK = *(*int32)(unsafe.Add(a, uint32(Ut)))
	*(*int32)(unsafe.Add(a, uint32(Ut))) = int32(int64(beK) | int64(int32(1)<<(uint(tH)%32)))
	goto KK
KL:
	Uu = l3 + int32(uint32(tI)>>3)&536870908
	beL = *(*int32)(unsafe.Add(a, uint32(Uu)))
	*(*int32)(unsafe.Add(a, uint32(Uu))) = int32(int64(beL) | int64(int32(1)<<(uint(tI)%32)))
	goto KM
KN:
	Uv = l3 + int32(uint32(tJ)>>3)&536870908
	beM = *(*int32)(unsafe.Add(a, uint32(Uv)))
	*(*int32)(unsafe.Add(a, uint32(Uv))) = int32(int64(beM) | int64(int32(1)<<(uint(tJ)%32)))
	goto KO
KP:
	tK = *(*int32)(unsafe.Add(a, uint32(U-16)))
	if 0 <= tK {
		goto KX
	}
KY:
	tL = *(*int32)(unsafe.Add(a, uint32(U-24)))
	if 0 <= tL {
		goto KZ
	}
K0:
	Uy = *(*int32)(unsafe.Add(a, uint32(U-20)))
	if 0 <= Uy {
		tO = Uy
		goto KU
	}
	goto aR
KX:
	Uw = l3 + int32(uint32(tK)>>3)&536870908
	beO = *(*int32)(unsafe.Add(a, uint32(Uw)))
	*(*int32)(unsafe.Add(a, uint32(Uw))) = int32(int64(beO) | int64(int32(1)<<(uint(tK)%32)))
	goto KY
KZ:
	Ux = l3 + int32(uint32(tL)>>3)&536870908
	beP = *(*int32)(unsafe.Add(a, uint32(Ux)))
	*(*int32)(unsafe.Add(a, uint32(Ux))) = int32(int64(beP) | int64(int32(1)<<(uint(tL)%32)))
	goto K0
KQ:
	UA = l3 + int32(uint32(tM)>>3)&536870908
	beS = *(*int32)(unsafe.Add(a, uint32(UA)))
	*(*int32)(unsafe.Add(a, uint32(UA))) = int32(int64(beS) | int64(int32(1)<<(uint(tM)%32)))
	goto KR
KS:
	UB = l3 + int32(uint32(tN)>>3)&536870908
	beT = *(*int32)(unsafe.Add(a, uint32(UB)))
	*(*int32)(unsafe.Add(a, uint32(UB))) = int32(int64(beT) | int64(int32(1)<<(uint(tN)%32)))
	goto KT
KV:
	beW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if beW == bt {
		goto K1
	}
	UE = 32
K2:
	UF = UE
	goto KW
K1:
	UE = 28
	goto K2
Iw:
	UI = d + bu*24
	UJ = *(*int32)(unsafe.Add(a, uint32(UI)))
	beZ = int32(*(*uint8)(unsafe.Add(a, uint32(UH)+28)))
	UK = 2
	UL = int32(uint32(beZ)>>(uint(UK)%32)) & 3
	if UL == UK {
		goto K3
	}
	UM = -520093697
K4:
	if UL != 0 {
		goto K5
	}
	tP = 12
K6:
	if UJ != tP {
		tQ = tP
		UQ = UI
		UR = UJ
		goto Ix
	}
	b = c
	goto a
K3:
	UM = -1067384692
	goto K4
K5:
	tP = UM
	goto K6
Iy:
	Fn9384(m, l0, l2, bu)
	a = m.M
	be0 = m.ExcPending
	if be0 != 0 {
		goto b
	}
	goto c
IA:
	be4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	be5 = *(*int32)(unsafe.Add(a, uint32(cW)+48))
	UW = *(*int32)(unsafe.Add(a, uint32(be4+be5*56)+20))
	if UW == 0 {
		goto ea
	}
	be6 = *(*int32)(unsafe.Add(a, uint32(cW)+64))
	UX = UW
	ku = 0
K7:
	be7 = *(*int32)(unsafe.Add(a, uint32(be6+ku)))
	if bu == be7 {
		be8 = *(*int32)(unsafe.Add(a, uint32(cW)+56))
		UZ = be8 + ku
		goto IB
	}
	UY = UX - 1
	if UY != 0 {
		UX = UY
		ku = ku + 4
		goto K7
	}
	goto ea
IC:
	U2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bfa = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kv = U1
K8:
	V = bfa + kv*36
	tR = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if 0 <= tR {
		goto K9
	}
La:
	tS = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if 0 <= tS {
		goto Lb
	}
Lc:
	tT = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if 0 <= tT {
		goto Ld
	}
Le:
	bfe = int32(*(*uint8)(unsafe.Add(a, uint32(U2+kv*28)+24)))
	if bfe == 137 {
		goto Lf
	}
	U9 = kv + 1
	bfh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bfh) <= uint32(U9) {
		goto aS
	}
	bfi = int32(*(*uint8)(unsafe.Add(a, uint32(U2+U9*28)+24)))
	if bfi != 137 {
		goto aS
	}
	tW = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if 0 <= tW {
		goto Lg
	}
Lh:
	tX = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if 0 <= tX {
		goto Li
	}
Lj:
	Vc = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if Vc < 0 {
		goto aS
	}
	tY = Vc
Lk:
	Vd = l3 + int32(uint32(tY)>>3)&536870908
	bfl = *(*int32)(unsafe.Add(a, uint32(Vd)))
	*(*int32)(unsafe.Add(a, uint32(Vd))) = int32(int64(bfl) | int64(int32(1)<<(uint(tY)%32)))
aS:
	bfm = *(*int32)(unsafe.Add(a, uint32(V)))
	if bu != bfm {
		goto Ll
	}
	Vf = 24
Lm:
	Vg = *(*int32)(unsafe.Add(a, uint32(Vf+V)))
	if 0 <= Vg {
		kv = Vg
		goto K8
	}
	goto ID
K9:
	U3 = l3 + int32(uint32(tR)>>3)&536870908
	bfb = *(*int32)(unsafe.Add(a, uint32(U3)))
	*(*int32)(unsafe.Add(a, uint32(U3))) = int32(int64(bfb) | int64(int32(1)<<(uint(tR)%32)))
	goto La
Lb:
	U4 = l3 + int32(uint32(tS)>>3)&536870908
	bfc = *(*int32)(unsafe.Add(a, uint32(U4)))
	*(*int32)(unsafe.Add(a, uint32(U4))) = int32(int64(bfc) | int64(int32(1)<<(uint(tS)%32)))
	goto Lc
Ld:
	U5 = l3 + int32(uint32(tT)>>3)&536870908
	bfd = *(*int32)(unsafe.Add(a, uint32(U5)))
	*(*int32)(unsafe.Add(a, uint32(U5))) = int32(int64(bfd) | int64(int32(1)<<(uint(tT)%32)))
	goto Le
Lf:
	tU = *(*int32)(unsafe.Add(a, uint32(V-16)))
	if 0 <= tU {
		goto Ln
	}
Lo:
	tV = *(*int32)(unsafe.Add(a, uint32(V-24)))
	if 0 <= tV {
		goto Lp
	}
Lq:
	U8 = *(*int32)(unsafe.Add(a, uint32(V-20)))
	if 0 <= U8 {
		tY = U8
		goto Lk
	}
	goto aS
Ln:
	U6 = l3 + int32(uint32(tU)>>3)&536870908
	bff = *(*int32)(unsafe.Add(a, uint32(U6)))
	*(*int32)(unsafe.Add(a, uint32(U6))) = int32(int64(bff) | int64(int32(1)<<(uint(tU)%32)))
	goto Lo
Lp:
	U7 = l3 + int32(uint32(tV)>>3)&536870908
	bfg = *(*int32)(unsafe.Add(a, uint32(U7)))
	*(*int32)(unsafe.Add(a, uint32(U7))) = int32(int64(bfg) | int64(int32(1)<<(uint(tV)%32)))
	goto Lq
Lg:
	Va = l3 + int32(uint32(tW)>>3)&536870908
	bfj = *(*int32)(unsafe.Add(a, uint32(Va)))
	*(*int32)(unsafe.Add(a, uint32(Va))) = int32(int64(bfj) | int64(int32(1)<<(uint(tW)%32)))
	goto Lh
Li:
	Vb = l3 + int32(uint32(tX)>>3)&536870908
	bfk = *(*int32)(unsafe.Add(a, uint32(Vb)))
	*(*int32)(unsafe.Add(a, uint32(Vb))) = int32(int64(bfk) | int64(int32(1)<<(uint(tX)%32)))
	goto Lj
Ll:
	bfn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if bfn == bu {
		goto Lr
	}
	Ve = 32
Ls:
	Vf = Ve
	goto Lm
Lr:
	Ve = 28
	goto Ls
fC:
	if f&64 == 0 {
		kw = f
		goto fD
	}
	bfp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bfp == 6 {
		goto Lt
	}
	Vh = f
Lu:
	kw = Vh
	goto fD
Lt:
	Vh = f | -2147483648
	goto Lu
HP:
	hK = Vi | -520094722
	goto HQ
HR:
	Vj = hK | -2147483648
	goto HS
HT:
	eR = hK
	goto HU
HV:
	Vm = d + bv*24
	Vn = *(*int32)(unsafe.Add(a, uint32(Vm)))
	bfs = int32(*(*uint8)(unsafe.Add(a, uint32(Vk)+28)))
	Vo = 2
	Vp = int32(uint32(bfs)>>(uint(Vo)%32)) & 3
	if Vp == Vo {
		goto Lv
	}
	Vq = -520093697
Lw:
	if Vp != 0 {
		goto Lx
	}
	Vr = 0
Ly:
	if eR&-2147482624 != 0 {
		goto Lz
	}
	kx = eR
LA:
	Vs = kx | -2147483648
	Vt = 1073741888
	if kx&Vt == Vt {
		goto LB
	}
	tZ = kx
LC:
	Vu = 1073742080
	if tZ&Vu == Vu {
		goto LD
	}
	Vv = tZ
LE:
	Vw = Vr | Vv
	if Vn != Vw {
		t0 = Vw
		Vz = Vn
		VA = Vm
		goto HW
	}
	goto d4
Lv:
	Vq = -1067384704
	goto Lw
Lx:
	Vr = Vq
	goto Ly
Lz:
	kx = eR | -1073741824
	goto LA
LB:
	tZ = Vs
	goto LC
LD:
	Vv = Vs
	goto LE
HX:
	Fn9384(m, l0, l2, bv)
	a = m.M
	bft = m.ExcPending
	if bft != 0 {
		goto b
	}
	goto c
HZ:
	bfx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bfy = *(*int32)(unsafe.Add(a, uint32(cX)+48))
	VF = *(*int32)(unsafe.Add(a, uint32(bfx+bfy*56)+20))
	if VF == 0 {
		goto d5
	}
	bfz = *(*int32)(unsafe.Add(a, uint32(cX)+64))
	VG = VF
	ky = 0
LF:
	bfA = *(*int32)(unsafe.Add(a, uint32(bfz+ky)))
	if bv == bfA {
		bfB = *(*int32)(unsafe.Add(a, uint32(cX)+56))
		VI = bfB + ky
		goto H0
	}
	VH = VG - 1
	if VH != 0 {
		VG = VH
		ky = ky + 4
		goto LF
	}
	goto d5
H1:
	VL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bfD = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kz = VK
LG:
	W = bfD + kz*36
	t1 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if 0 <= t1 {
		goto LH
	}
LI:
	t2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if 0 <= t2 {
		goto LJ
	}
LK:
	t3 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if 0 <= t3 {
		goto LL
	}
LM:
	bfH = int32(*(*uint8)(unsafe.Add(a, uint32(VL+kz*28)+24)))
	if bfH == 137 {
		goto LN
	}
	VS = kz + 1
	bfK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bfK) <= uint32(VS) {
		goto aT
	}
	bfL = int32(*(*uint8)(unsafe.Add(a, uint32(VL+VS*28)+24)))
	if bfL != 137 {
		goto aT
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(W)+56))
	if 0 <= t6 {
		goto LO
	}
LP:
	t7 = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if 0 <= t7 {
		goto LQ
	}
LR:
	VV = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if VV < 0 {
		goto aT
	}
	t8 = VV
LS:
	VW = l3 + int32(uint32(t8)>>3)&536870908
	bfO = *(*int32)(unsafe.Add(a, uint32(VW)))
	*(*int32)(unsafe.Add(a, uint32(VW))) = int32(int64(bfO) | int64(int32(1)<<(uint(t8)%32)))
aT:
	bfP = *(*int32)(unsafe.Add(a, uint32(W)))
	if bv != bfP {
		goto LT
	}
	VY = 24
LU:
	VZ = *(*int32)(unsafe.Add(a, uint32(VY+W)))
	if 0 <= VZ {
		kz = VZ
		goto LG
	}
	goto d4
LH:
	VM = l3 + int32(uint32(t1)>>3)&536870908
	bfE = *(*int32)(unsafe.Add(a, uint32(VM)))
	*(*int32)(unsafe.Add(a, uint32(VM))) = int32(int64(bfE) | int64(int32(1)<<(uint(t1)%32)))
	goto LI
LJ:
	VN = l3 + int32(uint32(t2)>>3)&536870908
	bfF = *(*int32)(unsafe.Add(a, uint32(VN)))
	*(*int32)(unsafe.Add(a, uint32(VN))) = int32(int64(bfF) | int64(int32(1)<<(uint(t2)%32)))
	goto LK
LL:
	VO = l3 + int32(uint32(t3)>>3)&536870908
	bfG = *(*int32)(unsafe.Add(a, uint32(VO)))
	*(*int32)(unsafe.Add(a, uint32(VO))) = int32(int64(bfG) | int64(int32(1)<<(uint(t3)%32)))
	goto LM
LN:
	t4 = *(*int32)(unsafe.Add(a, uint32(W-16)))
	if 0 <= t4 {
		goto LV
	}
LW:
	t5 = *(*int32)(unsafe.Add(a, uint32(W-24)))
	if 0 <= t5 {
		goto LX
	}
LY:
	VR = *(*int32)(unsafe.Add(a, uint32(W-20)))
	if 0 <= VR {
		t8 = VR
		goto LS
	}
	goto aT
LV:
	VP = l3 + int32(uint32(t4)>>3)&536870908
	bfI = *(*int32)(unsafe.Add(a, uint32(VP)))
	*(*int32)(unsafe.Add(a, uint32(VP))) = int32(int64(bfI) | int64(int32(1)<<(uint(t4)%32)))
	goto LW
LX:
	VQ = l3 + int32(uint32(t5)>>3)&536870908
	bfJ = *(*int32)(unsafe.Add(a, uint32(VQ)))
	*(*int32)(unsafe.Add(a, uint32(VQ))) = int32(int64(bfJ) | int64(int32(1)<<(uint(t5)%32)))
	goto LY
LO:
	VT = l3 + int32(uint32(t6)>>3)&536870908
	bfM = *(*int32)(unsafe.Add(a, uint32(VT)))
	*(*int32)(unsafe.Add(a, uint32(VT))) = int32(int64(bfM) | int64(int32(1)<<(uint(t6)%32)))
	goto LP
LQ:
	VU = l3 + int32(uint32(t7)>>3)&536870908
	bfN = *(*int32)(unsafe.Add(a, uint32(VU)))
	*(*int32)(unsafe.Add(a, uint32(VU))) = int32(int64(bfN) | int64(int32(1)<<(uint(t7)%32)))
	goto LR
LT:
	bfQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bfQ == bv {
		goto LZ
	}
	VX = 32
L0:
	VY = VX
	goto LU
LZ:
	VX = 28
	goto L0
fE:
	if uc < 0 {
		goto J
	}
	kB = d + uc*24
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(kB)+4)))
	bfY = *(*int32)(unsafe.Add(a, uint32(kB)+20))
	if bfY|V6&2 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(kB)+20)) = 0
	bfZ = V6 & 253
	*(*uint8)(unsafe.Add(a, uint32(kB)+4)) = uint8(bfZ)
	goto H6
d6:
	bfX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	uc = bfX
	goto fE
H2:
	V4 = base.B2i32(kA == bfV)
	goto H3
H4:
	V5 = 2
	goto H5
H8:
	bf3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bf4 = *(*int32)(unsafe.Add(a, uint32(cY)+48))
	Wb = *(*int32)(unsafe.Add(a, uint32(bf3+bf4*56)+20))
	if Wb == 0 {
		goto d7
	}
	bf5 = *(*int32)(unsafe.Add(a, uint32(cY)+64))
	Wc = Wb
	kD = 0
L1:
	bf6 = *(*int32)(unsafe.Add(a, uint32(bf5+kD)))
	if kC == bf6 {
		bf7 = *(*int32)(unsafe.Add(a, uint32(cY)+56))
		We = bf7 + kD
		goto H9
	}
	Wd = Wc - 1
	if Wd != 0 {
		Wc = Wd
		kD = kD + 4
		goto L1
	}
	goto d7
Ia:
	Wh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bf9 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kE = Wg
L2:
	X = bf9 + kE*36
	ud = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if 0 <= ud {
		goto L3
	}
L4:
	ue = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if 0 <= ue {
		goto L5
	}
L6:
	uf = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if 0 <= uf {
		goto L7
	}
L8:
	bgd = int32(*(*uint8)(unsafe.Add(a, uint32(Wh+kE*28)+24)))
	if bgd == 137 {
		goto L9
	}
	Wo = kE + 1
	bgg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bgg) <= uint32(Wo) {
		goto aU
	}
	bgh = int32(*(*uint8)(unsafe.Add(a, uint32(Wh+Wo*28)+24)))
	if bgh != 137 {
		goto aU
	}
	ui = *(*int32)(unsafe.Add(a, uint32(X)+56))
	if 0 <= ui {
		goto Ma
	}
Mb:
	uj = *(*int32)(unsafe.Add(a, uint32(X)+48))
	if 0 <= uj {
		goto Mc
	}
Md:
	Wr = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if Wr < 0 {
		goto aU
	}
	uk = Wr
Me:
	Ws = l3 + int32(uint32(uk)>>3)&536870908
	bgk = *(*int32)(unsafe.Add(a, uint32(Ws)))
	*(*int32)(unsafe.Add(a, uint32(Ws))) = int32(int64(bgk) | int64(int32(1)<<(uint(uk)%32)))
aU:
	bgl = *(*int32)(unsafe.Add(a, uint32(X)))
	if kC != bgl {
		goto Mf
	}
	Wu = 24
Mg:
	Wv = *(*int32)(unsafe.Add(a, uint32(Wu+X)))
	if 0 <= Wv {
		kE = Wv
		goto L2
	}
	goto J
L3:
	Wi = l3 + int32(uint32(ud)>>3)&536870908
	bga = *(*int32)(unsafe.Add(a, uint32(Wi)))
	*(*int32)(unsafe.Add(a, uint32(Wi))) = int32(int64(bga) | int64(int32(1)<<(uint(ud)%32)))
	goto L4
L5:
	Wj = l3 + int32(uint32(ue)>>3)&536870908
	bgb = *(*int32)(unsafe.Add(a, uint32(Wj)))
	*(*int32)(unsafe.Add(a, uint32(Wj))) = int32(int64(bgb) | int64(int32(1)<<(uint(ue)%32)))
	goto L6
L7:
	Wk = l3 + int32(uint32(uf)>>3)&536870908
	bgc = *(*int32)(unsafe.Add(a, uint32(Wk)))
	*(*int32)(unsafe.Add(a, uint32(Wk))) = int32(int64(bgc) | int64(int32(1)<<(uint(uf)%32)))
	goto L8
L9:
	ug = *(*int32)(unsafe.Add(a, uint32(X-16)))
	if 0 <= ug {
		goto Mh
	}
Mi:
	uh = *(*int32)(unsafe.Add(a, uint32(X-24)))
	if 0 <= uh {
		goto Mj
	}
Mk:
	Wn = *(*int32)(unsafe.Add(a, uint32(X-20)))
	if 0 <= Wn {
		uk = Wn
		goto Me
	}
	goto aU
Mh:
	Wl = l3 + int32(uint32(ug)>>3)&536870908
	bge = *(*int32)(unsafe.Add(a, uint32(Wl)))
	*(*int32)(unsafe.Add(a, uint32(Wl))) = int32(int64(bge) | int64(int32(1)<<(uint(ug)%32)))
	goto Mi
Mj:
	Wm = l3 + int32(uint32(uh)>>3)&536870908
	bgf = *(*int32)(unsafe.Add(a, uint32(Wm)))
	*(*int32)(unsafe.Add(a, uint32(Wm))) = int32(int64(bgf) | int64(int32(1)<<(uint(uh)%32)))
	goto Mk
Ma:
	Wp = l3 + int32(uint32(ui)>>3)&536870908
	bgi = *(*int32)(unsafe.Add(a, uint32(Wp)))
	*(*int32)(unsafe.Add(a, uint32(Wp))) = int32(int64(bgi) | int64(int32(1)<<(uint(ui)%32)))
	goto Mb
Mc:
	Wq = l3 + int32(uint32(uj)>>3)&536870908
	bgj = *(*int32)(unsafe.Add(a, uint32(Wq)))
	*(*int32)(unsafe.Add(a, uint32(Wq))) = int32(int64(bgj) | int64(int32(1)<<(uint(uj)%32)))
	goto Md
Mf:
	bgm = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if bgm == kC {
		goto Ml
	}
	Wt = 32
Mm:
	Wu = Wt
	goto Mg
Ml:
	Wt = 28
	goto Mm
Ib:
	eT = int32(int64(f&1073741824)|int64(eS)) | -2147483648
	goto d8
fF:
	if hM == 6 {
		goto Mn
	}
Mo:
	Ww = 1073741824
	if f&3 != 0 {
		goto Mp
	}
	Wx = Ww
Mq:
	if hM != 7 {
		goto Mr
	}
	Wy = Wx
Ms:
	eT = int32(int64(Wy) | int64(eS))
	goto d8
Mn:
	if f&320 != 0 {
		eU = -1073741760
		goto aO
	}
	goto Mo
Mp:
	Wx = -1073741824
	goto Mq
Mr:
	Wy = Ww
	goto Ms
Ic:
	eU = eT
	goto aO
Id:
	ul = eT | 536870912
	goto Ie
If:
	eU = ul | 553646080
	goto aO
Ig:
	WB = 6291456
	goto Ih
Ii:
	hN = WC | -520094722
	goto Ij
Ik:
	WD = hN | -2147483648
	goto Il
Im:
	eV = hN
	goto In
Io:
	WG = d + bw*24
	WH = *(*int32)(unsafe.Add(a, uint32(WG)))
	bgp = int32(*(*uint8)(unsafe.Add(a, uint32(WE)+28)))
	WI = 2
	WJ = int32(uint32(bgp)>>(uint(WI)%32)) & 3
	if WJ == WI {
		goto Mt
	}
	WK = -520093697
Mu:
	if WJ != 0 {
		goto Mv
	}
	WL = 0
Mw:
	if eV&-2147482624 != 0 {
		goto Mx
	}
	kF = eV
My:
	WM = kF | -2147483648
	WN = 1073741888
	if kF&WN == WN {
		goto Mz
	}
	um = kF
MA:
	WO = 1073742080
	if um&WO == WO {
		goto MB
	}
	WP = um
MC:
	WQ = WL | WP
	if WH != WQ {
		un = WQ
		WT = WH
		WU = WG
		goto Ip
	}
	b = c
	goto a
Mt:
	WK = -1067384704
	goto Mu
Mv:
	WL = WK
	goto Mw
Mx:
	kF = eV | -1073741824
	goto My
Mz:
	um = WM
	goto MA
MB:
	WP = WM
	goto MC
Iq:
	Fn9384(m, l0, l2, bw)
	a = m.M
	bgq = m.ExcPending
	if bgq != 0 {
		goto b
	}
	goto c
Is:
	bgu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bgv = *(*int32)(unsafe.Add(a, uint32(cZ)+48))
	WZ = *(*int32)(unsafe.Add(a, uint32(bgu+bgv*56)+20))
	if WZ == 0 {
		goto d9
	}
	bgw = *(*int32)(unsafe.Add(a, uint32(cZ)+64))
	W0 = WZ
	kG = 0
MD:
	bgx = *(*int32)(unsafe.Add(a, uint32(bgw+kG)))
	if bw == bgx {
		bgy = *(*int32)(unsafe.Add(a, uint32(cZ)+56))
		W2 = bgy + kG
		goto It
	}
	W1 = W0 - 1
	if W1 != 0 {
		W0 = W1
		kG = kG + 4
		goto MD
	}
	goto d9
Iu:
	W5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bgA = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kH = W4
ME:
	Y = bgA + kH*36
	uo = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if 0 <= uo {
		goto MF
	}
MG:
	up = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if 0 <= up {
		goto MH
	}
MI:
	uq = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if 0 <= uq {
		goto MJ
	}
MK:
	bgE = int32(*(*uint8)(unsafe.Add(a, uint32(W5+kH*28)+24)))
	if bgE == 137 {
		goto ML
	}
	Xc = kH + 1
	bgH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bgH) <= uint32(Xc) {
		goto aV
	}
	bgI = int32(*(*uint8)(unsafe.Add(a, uint32(W5+Xc*28)+24)))
	if bgI != 137 {
		goto aV
	}
	ut = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	if 0 <= ut {
		goto MM
	}
MN:
	uu = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if 0 <= uu {
		goto MO
	}
MP:
	Xf = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if Xf < 0 {
		goto aV
	}
	uv = Xf
MQ:
	Xg = l3 + int32(uint32(uv)>>3)&536870908
	bgL = *(*int32)(unsafe.Add(a, uint32(Xg)))
	*(*int32)(unsafe.Add(a, uint32(Xg))) = int32(int64(bgL) | int64(int32(1)<<(uint(uv)%32)))
aV:
	bgM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bw != bgM {
		goto MR
	}
	Xi = 24
MS:
	Xj = *(*int32)(unsafe.Add(a, uint32(Xi+Y)))
	if 0 <= Xj {
		kH = Xj
		goto ME
	}
	goto Iv
MF:
	W6 = l3 + int32(uint32(uo)>>3)&536870908
	bgB = *(*int32)(unsafe.Add(a, uint32(W6)))
	*(*int32)(unsafe.Add(a, uint32(W6))) = int32(int64(bgB) | int64(int32(1)<<(uint(uo)%32)))
	goto MG
MH:
	W7 = l3 + int32(uint32(up)>>3)&536870908
	bgC = *(*int32)(unsafe.Add(a, uint32(W7)))
	*(*int32)(unsafe.Add(a, uint32(W7))) = int32(int64(bgC) | int64(int32(1)<<(uint(up)%32)))
	goto MI
MJ:
	W8 = l3 + int32(uint32(uq)>>3)&536870908
	bgD = *(*int32)(unsafe.Add(a, uint32(W8)))
	*(*int32)(unsafe.Add(a, uint32(W8))) = int32(int64(bgD) | int64(int32(1)<<(uint(uq)%32)))
	goto MK
ML:
	ur = *(*int32)(unsafe.Add(a, uint32(Y-16)))
	if 0 <= ur {
		goto MT
	}
MU:
	us = *(*int32)(unsafe.Add(a, uint32(Y-24)))
	if 0 <= us {
		goto MV
	}
MW:
	Xb = *(*int32)(unsafe.Add(a, uint32(Y-20)))
	if 0 <= Xb {
		uv = Xb
		goto MQ
	}
	goto aV
MT:
	W9 = l3 + int32(uint32(ur)>>3)&536870908
	bgF = *(*int32)(unsafe.Add(a, uint32(W9)))
	*(*int32)(unsafe.Add(a, uint32(W9))) = int32(int64(bgF) | int64(int32(1)<<(uint(ur)%32)))
	goto MU
MV:
	Xa = l3 + int32(uint32(us)>>3)&536870908
	bgG = *(*int32)(unsafe.Add(a, uint32(Xa)))
	*(*int32)(unsafe.Add(a, uint32(Xa))) = int32(int64(bgG) | int64(int32(1)<<(uint(us)%32)))
	goto MW
MM:
	Xd = l3 + int32(uint32(ut)>>3)&536870908
	bgJ = *(*int32)(unsafe.Add(a, uint32(Xd)))
	*(*int32)(unsafe.Add(a, uint32(Xd))) = int32(int64(bgJ) | int64(int32(1)<<(uint(ut)%32)))
	goto MN
MO:
	Xe = l3 + int32(uint32(uu)>>3)&536870908
	bgK = *(*int32)(unsafe.Add(a, uint32(Xe)))
	*(*int32)(unsafe.Add(a, uint32(Xe))) = int32(int64(bgK) | int64(int32(1)<<(uint(uu)%32)))
	goto MP
MR:
	bgN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if bgN == bw {
		goto MX
	}
	Xh = 32
MY:
	Xi = Xh
	goto MS
MX:
	Xh = 28
	goto MY
G2:
	uw = f | -2147483648
	goto G3
G4:
	hO = Xk | -520094722
	goto G5
G6:
	Xl = hO | -2147483648
	goto G7
G8:
	eW = hO
	goto G9
Ha:
	Xo = d + bx*24
	Xp = *(*int32)(unsafe.Add(a, uint32(Xo)))
	bgQ = int32(*(*uint8)(unsafe.Add(a, uint32(Xm)+28)))
	Xq = 2
	Xr = int32(uint32(bgQ)>>(uint(Xq)%32)) & 3
	if Xr == Xq {
		goto MZ
	}
	Xs = -520093697
M0:
	if Xr != 0 {
		goto M1
	}
	Xt = 0
M2:
	if eW&-2147482624 != 0 {
		goto M3
	}
	kI = eW
M4:
	Xu = kI | -2147483648
	Xv = 1073741888
	if kI&Xv == Xv {
		goto M5
	}
	ux = kI
M6:
	Xw = 1073742080
	if ux&Xw == Xw {
		goto M7
	}
	Xx = ux
M8:
	Xy = Xt | Xx
	if Xp != Xy {
		uy = Xy
		XB = Xp
		XC = Xo
		goto Hb
	}
	goto dW
MZ:
	Xs = -1067384704
	goto M0
M1:
	Xt = Xs
	goto M2
M3:
	kI = eW | -1073741824
	goto M4
M5:
	ux = Xu
	goto M6
M7:
	Xx = Xu
	goto M8
Hc:
	Fn9384(m, l0, l2, bx)
	a = m.M
	bgR = m.ExcPending
	if bgR != 0 {
		goto b
	}
	goto c
He:
	bgV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bgW = *(*int32)(unsafe.Add(a, uint32(c0)+48))
	XH = *(*int32)(unsafe.Add(a, uint32(bgV+bgW*56)+20))
	if XH == 0 {
		goto dX
	}
	bgX = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	XI = XH
	kJ = 0
M9:
	bgY = *(*int32)(unsafe.Add(a, uint32(bgX+kJ)))
	if bx == bgY {
		bgZ = *(*int32)(unsafe.Add(a, uint32(c0)+56))
		XK = bgZ + kJ
		goto Hf
	}
	XJ = XI - 1
	if XJ != 0 {
		XI = XJ
		kJ = kJ + 4
		goto M9
	}
	goto dX
Hg:
	XN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bg1 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kK = XM
Na:
	Z = bg1 + kK*36
	uz = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if 0 <= uz {
		goto Nb
	}
Nc:
	uA = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if 0 <= uA {
		goto Nd
	}
Ne:
	uB = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if 0 <= uB {
		goto Nf
	}
Ng:
	bg5 = int32(*(*uint8)(unsafe.Add(a, uint32(XN+kK*28)+24)))
	if bg5 == 137 {
		goto Nh
	}
	XU = kK + 1
	bg8 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bg8) <= uint32(XU) {
		goto aW
	}
	bg9 = int32(*(*uint8)(unsafe.Add(a, uint32(XN+XU*28)+24)))
	if bg9 != 137 {
		goto aW
	}
	uE = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	if 0 <= uE {
		goto Ni
	}
Nj:
	uF = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if 0 <= uF {
		goto Nk
	}
Nl:
	XX = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if XX < 0 {
		goto aW
	}
	uG = XX
Nm:
	XY = l3 + int32(uint32(uG)>>3)&536870908
	bhc = *(*int32)(unsafe.Add(a, uint32(XY)))
	*(*int32)(unsafe.Add(a, uint32(XY))) = int32(int64(bhc) | int64(int32(1)<<(uint(uG)%32)))
aW:
	bhd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bx != bhd {
		goto Nn
	}
	X0 = 24
No:
	X1 = *(*int32)(unsafe.Add(a, uint32(X0+Z)))
	if 0 <= X1 {
		kK = X1
		goto Na
	}
	goto dW
Nb:
	XO = l3 + int32(uint32(uz)>>3)&536870908
	bg2 = *(*int32)(unsafe.Add(a, uint32(XO)))
	*(*int32)(unsafe.Add(a, uint32(XO))) = int32(int64(bg2) | int64(int32(1)<<(uint(uz)%32)))
	goto Nc
Nd:
	XP = l3 + int32(uint32(uA)>>3)&536870908
	bg3 = *(*int32)(unsafe.Add(a, uint32(XP)))
	*(*int32)(unsafe.Add(a, uint32(XP))) = int32(int64(bg3) | int64(int32(1)<<(uint(uA)%32)))
	goto Ne
Nf:
	XQ = l3 + int32(uint32(uB)>>3)&536870908
	bg4 = *(*int32)(unsafe.Add(a, uint32(XQ)))
	*(*int32)(unsafe.Add(a, uint32(XQ))) = int32(int64(bg4) | int64(int32(1)<<(uint(uB)%32)))
	goto Ng
Nh:
	uC = *(*int32)(unsafe.Add(a, uint32(Z-16)))
	if 0 <= uC {
		goto Np
	}
Nq:
	uD = *(*int32)(unsafe.Add(a, uint32(Z-24)))
	if 0 <= uD {
		goto Nr
	}
Ns:
	XT = *(*int32)(unsafe.Add(a, uint32(Z-20)))
	if 0 <= XT {
		uG = XT
		goto Nm
	}
	goto aW
Np:
	XR = l3 + int32(uint32(uC)>>3)&536870908
	bg6 = *(*int32)(unsafe.Add(a, uint32(XR)))
	*(*int32)(unsafe.Add(a, uint32(XR))) = int32(int64(bg6) | int64(int32(1)<<(uint(uC)%32)))
	goto Nq
Nr:
	XS = l3 + int32(uint32(uD)>>3)&536870908
	bg7 = *(*int32)(unsafe.Add(a, uint32(XS)))
	*(*int32)(unsafe.Add(a, uint32(XS))) = int32(int64(bg7) | int64(int32(1)<<(uint(uD)%32)))
	goto Ns
Ni:
	XV = l3 + int32(uint32(uE)>>3)&536870908
	bha = *(*int32)(unsafe.Add(a, uint32(XV)))
	*(*int32)(unsafe.Add(a, uint32(XV))) = int32(int64(bha) | int64(int32(1)<<(uint(uE)%32)))
	goto Nj
Nk:
	XW = l3 + int32(uint32(uF)>>3)&536870908
	bhb = *(*int32)(unsafe.Add(a, uint32(XW)))
	*(*int32)(unsafe.Add(a, uint32(XW))) = int32(int64(bhb) | int64(int32(1)<<(uint(uF)%32)))
	goto Nl
Nn:
	bhe = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if bhe == bx {
		goto Nt
	}
	XZ = 32
Nu:
	X0 = XZ
	goto No
Nt:
	XZ = 28
	goto Nu
fy:
	if uK < 0 {
		goto I
	}
	kM = d + uK*24
	X8 = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+4)))
	bhm = *(*int32)(unsafe.Add(a, uint32(kM)+20))
	if bhm|X8&2 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(kM)+20)) = 0
	bhn = X8 & 253
	*(*uint8)(unsafe.Add(a, uint32(kM)+4)) = uint8(bhn)
	goto Hl
dY:
	bhl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	uK = bhl
	goto fy
Hh:
	X6 = base.B2i32(kL == bhj)
	goto Hi
Hj:
	X7 = 2
	goto Hk
Hn:
	bhr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bhs = *(*int32)(unsafe.Add(a, uint32(c1)+48))
	Yd = *(*int32)(unsafe.Add(a, uint32(bhr+bhs*56)+20))
	if Yd == 0 {
		goto dZ
	}
	bht = *(*int32)(unsafe.Add(a, uint32(c1)+64))
	Ye = Yd
	kO = 0
Nv:
	bhu = *(*int32)(unsafe.Add(a, uint32(bht+kO)))
	if kN == bhu {
		bhv = *(*int32)(unsafe.Add(a, uint32(c1)+56))
		Yg = bhv + kO
		goto Ho
	}
	Yf = Ye - 1
	if Yf != 0 {
		Ye = Yf
		kO = kO + 4
		goto Nv
	}
	goto dZ
Hp:
	Yj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bhx = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kP = Yi
Nw:
	aa = bhx + kP*36
	uL = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if 0 <= uL {
		goto Nx
	}
Ny:
	uM = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if 0 <= uM {
		goto Nz
	}
NA:
	uN = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if 0 <= uN {
		goto NB
	}
NC:
	bhB = int32(*(*uint8)(unsafe.Add(a, uint32(Yj+kP*28)+24)))
	if bhB == 137 {
		goto ND
	}
	Yq = kP + 1
	bhE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bhE) <= uint32(Yq) {
		goto aX
	}
	bhF = int32(*(*uint8)(unsafe.Add(a, uint32(Yj+Yq*28)+24)))
	if bhF != 137 {
		goto aX
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if 0 <= uQ {
		goto NE
	}
NF:
	uR = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if 0 <= uR {
		goto NG
	}
NH:
	Yt = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if Yt < 0 {
		goto aX
	}
	uS = Yt
NI:
	Yu = l3 + int32(uint32(uS)>>3)&536870908
	bhI = *(*int32)(unsafe.Add(a, uint32(Yu)))
	*(*int32)(unsafe.Add(a, uint32(Yu))) = int32(int64(bhI) | int64(int32(1)<<(uint(uS)%32)))
aX:
	bhJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if kN != bhJ {
		goto NJ
	}
	Yw = 24
NK:
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw+aa)))
	if 0 <= Yx {
		kP = Yx
		goto Nw
	}
	goto I
Nx:
	Yk = l3 + int32(uint32(uL)>>3)&536870908
	bhy = *(*int32)(unsafe.Add(a, uint32(Yk)))
	*(*int32)(unsafe.Add(a, uint32(Yk))) = int32(int64(bhy) | int64(int32(1)<<(uint(uL)%32)))
	goto Ny
Nz:
	Yl = l3 + int32(uint32(uM)>>3)&536870908
	bhz = *(*int32)(unsafe.Add(a, uint32(Yl)))
	*(*int32)(unsafe.Add(a, uint32(Yl))) = int32(int64(bhz) | int64(int32(1)<<(uint(uM)%32)))
	goto NA
NB:
	Ym = l3 + int32(uint32(uN)>>3)&536870908
	bhA = *(*int32)(unsafe.Add(a, uint32(Ym)))
	*(*int32)(unsafe.Add(a, uint32(Ym))) = int32(int64(bhA) | int64(int32(1)<<(uint(uN)%32)))
	goto NC
ND:
	uO = *(*int32)(unsafe.Add(a, uint32(aa-16)))
	if 0 <= uO {
		goto NL
	}
NM:
	uP = *(*int32)(unsafe.Add(a, uint32(aa-24)))
	if 0 <= uP {
		goto NN
	}
NO:
	Yp = *(*int32)(unsafe.Add(a, uint32(aa-20)))
	if 0 <= Yp {
		uS = Yp
		goto NI
	}
	goto aX
NL:
	Yn = l3 + int32(uint32(uO)>>3)&536870908
	bhC = *(*int32)(unsafe.Add(a, uint32(Yn)))
	*(*int32)(unsafe.Add(a, uint32(Yn))) = int32(int64(bhC) | int64(int32(1)<<(uint(uO)%32)))
	goto NM
NN:
	Yo = l3 + int32(uint32(uP)>>3)&536870908
	bhD = *(*int32)(unsafe.Add(a, uint32(Yo)))
	*(*int32)(unsafe.Add(a, uint32(Yo))) = int32(int64(bhD) | int64(int32(1)<<(uint(uP)%32)))
	goto NO
NE:
	Yr = l3 + int32(uint32(uQ)>>3)&536870908
	bhG = *(*int32)(unsafe.Add(a, uint32(Yr)))
	*(*int32)(unsafe.Add(a, uint32(Yr))) = int32(int64(bhG) | int64(int32(1)<<(uint(uQ)%32)))
	goto NF
NG:
	Ys = l3 + int32(uint32(uR)>>3)&536870908
	bhH = *(*int32)(unsafe.Add(a, uint32(Ys)))
	*(*int32)(unsafe.Add(a, uint32(Ys))) = int32(int64(bhH) | int64(int32(1)<<(uint(uR)%32)))
	goto NH
NJ:
	bhK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bhK == kN {
		goto NP
	}
	Yv = 32
NQ:
	Yw = Yv
	goto NK
NP:
	Yv = 28
	goto NQ
d0:
	kR = uU | -2147483648
	goto fz
NR:
	YA = f&-2 | f<<1&2
	YB = f & -1073741824
	if YB == 0 {
		kS = YA
		goto fA
	}
	uU = YB | YA
	goto d0
Hq:
	bhL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if bhL == 4 {
		goto NR
	}
	goto Hr
Hs:
	if kQ == 152 {
		goto NS
	}
	YC = -3
NT:
	kS = kR & YC
	goto fA
NS:
	YC = -7
	goto NT
Ht:
	hQ = YD | -520094722
	goto Hu
Hv:
	YE = hQ | -2147483648
	goto Hw
Hx:
	eX = hQ
	goto Hy
Hz:
	YH = d + by*24
	YI = *(*int32)(unsafe.Add(a, uint32(YH)))
	bhP = int32(*(*uint8)(unsafe.Add(a, uint32(YF)+28)))
	YJ = 2
	YK = int32(uint32(bhP)>>(uint(YJ)%32)) & 3
	if YK == YJ {
		goto NU
	}
	YL = -520093697
NV:
	if YK != 0 {
		goto NW
	}
	YM = 0
NX:
	if eX&-2147482624 != 0 {
		goto NY
	}
	kT = eX
NZ:
	YN = kT | -2147483648
	YO = 1073741888
	if kT&YO == YO {
		goto N0
	}
	uV = kT
N1:
	YP = 1073742080
	if uV&YP == YP {
		goto N2
	}
	YQ = uV
N3:
	YR = YM | YQ
	if YI != YR {
		uW = YR
		YU = YI
		YV = YH
		goto HA
	}
	goto aN
NU:
	YL = -1067384704
	goto NV
NW:
	YM = YL
	goto NX
NY:
	kT = eX | -1073741824
	goto NZ
N0:
	uV = YN
	goto N1
N2:
	YQ = YN
	goto N3
HB:
	Fn9384(m, l0, l2, by)
	a = m.M
	bhQ = m.ExcPending
	if bhQ != 0 {
		goto b
	}
	goto c
HD:
	bhU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bhV = *(*int32)(unsafe.Add(a, uint32(c2)+48))
	Y0 = *(*int32)(unsafe.Add(a, uint32(bhU+bhV*56)+20))
	if Y0 == 0 {
		goto d1
	}
	bhW = *(*int32)(unsafe.Add(a, uint32(c2)+64))
	Y1 = Y0
	kU = 0
N4:
	bhX = *(*int32)(unsafe.Add(a, uint32(bhW+kU)))
	if by == bhX {
		bhY = *(*int32)(unsafe.Add(a, uint32(c2)+56))
		Y3 = bhY + kU
		goto HE
	}
	Y2 = Y1 - 1
	if Y2 != 0 {
		Y1 = Y2
		kU = kU + 4
		goto N4
	}
	goto d1
HF:
	Y6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bh0 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kV = Y5
N5:
	ab = bh0 + kV*36
	uX = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if 0 <= uX {
		goto N6
	}
N7:
	uY = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if 0 <= uY {
		goto N8
	}
N9:
	uZ = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if 0 <= uZ {
		goto Oa
	}
Ob:
	bh4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y6+kV*28)+24)))
	if bh4 == 137 {
		goto Oc
	}
	Zd = kV + 1
	bh7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bh7) <= uint32(Zd) {
		goto aY
	}
	bh8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y6+Zd*28)+24)))
	if bh8 != 137 {
		goto aY
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if 0 <= u2 {
		goto Od
	}
Oe:
	u3 = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if 0 <= u3 {
		goto Of
	}
Og:
	Zg = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if Zg < 0 {
		goto aY
	}
	u4 = Zg
Oh:
	Zh = l3 + int32(uint32(u4)>>3)&536870908
	bib = *(*int32)(unsafe.Add(a, uint32(Zh)))
	*(*int32)(unsafe.Add(a, uint32(Zh))) = int32(int64(bib) | int64(int32(1)<<(uint(u4)%32)))
aY:
	bic = *(*int32)(unsafe.Add(a, uint32(ab)))
	if by != bic {
		goto Oi
	}
	Zj = 24
Oj:
	Zk = *(*int32)(unsafe.Add(a, uint32(Zj+ab)))
	if 0 <= Zk {
		kV = Zk
		goto N5
	}
	goto aN
N6:
	Y7 = l3 + int32(uint32(uX)>>3)&536870908
	bh1 = *(*int32)(unsafe.Add(a, uint32(Y7)))
	*(*int32)(unsafe.Add(a, uint32(Y7))) = int32(int64(bh1) | int64(int32(1)<<(uint(uX)%32)))
	goto N7
N8:
	Y8 = l3 + int32(uint32(uY)>>3)&536870908
	bh2 = *(*int32)(unsafe.Add(a, uint32(Y8)))
	*(*int32)(unsafe.Add(a, uint32(Y8))) = int32(int64(bh2) | int64(int32(1)<<(uint(uY)%32)))
	goto N9
Oa:
	Y9 = l3 + int32(uint32(uZ)>>3)&536870908
	bh3 = *(*int32)(unsafe.Add(a, uint32(Y9)))
	*(*int32)(unsafe.Add(a, uint32(Y9))) = int32(int64(bh3) | int64(int32(1)<<(uint(uZ)%32)))
	goto Ob
Oc:
	u0 = *(*int32)(unsafe.Add(a, uint32(ab-16)))
	if 0 <= u0 {
		goto Ok
	}
Ol:
	u1 = *(*int32)(unsafe.Add(a, uint32(ab-24)))
	if 0 <= u1 {
		goto Om
	}
On:
	Zc = *(*int32)(unsafe.Add(a, uint32(ab-20)))
	if 0 <= Zc {
		u4 = Zc
		goto Oh
	}
	goto aY
Ok:
	Za = l3 + int32(uint32(u0)>>3)&536870908
	bh5 = *(*int32)(unsafe.Add(a, uint32(Za)))
	*(*int32)(unsafe.Add(a, uint32(Za))) = int32(int64(bh5) | int64(int32(1)<<(uint(u0)%32)))
	goto Ol
Om:
	Zb = l3 + int32(uint32(u1)>>3)&536870908
	bh6 = *(*int32)(unsafe.Add(a, uint32(Zb)))
	*(*int32)(unsafe.Add(a, uint32(Zb))) = int32(int64(bh6) | int64(int32(1)<<(uint(u1)%32)))
	goto On
Od:
	Ze = l3 + int32(uint32(u2)>>3)&536870908
	bh9 = *(*int32)(unsafe.Add(a, uint32(Ze)))
	*(*int32)(unsafe.Add(a, uint32(Ze))) = int32(int64(bh9) | int64(int32(1)<<(uint(u2)%32)))
	goto Oe
Of:
	Zf = l3 + int32(uint32(u3)>>3)&536870908
	bia = *(*int32)(unsafe.Add(a, uint32(Zf)))
	*(*int32)(unsafe.Add(a, uint32(Zf))) = int32(int64(bia) | int64(int32(1)<<(uint(u3)%32)))
	goto Og
Oi:
	bid = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bid == by {
		goto Oo
	}
	Zi = 32
Op:
	Zj = Zi
	goto Oj
Oo:
	Zi = 28
	goto Op
fB:
	if vg < 0 {
		b = c
		goto a
	}
	k0 = d + vg*24
	ZQ = int32(*(*uint8)(unsafe.Add(a, uint32(k0)+4)))
	biI = *(*int32)(unsafe.Add(a, uint32(k0)+20))
	if biI|ZQ&2 == 0 {
		b = c
		goto a
	}
	biJ = ZQ & 253
	*(*uint8)(unsafe.Add(a, uint32(k0)+4)) = uint8(biJ)
	ZR = 0
	*(*int32)(unsafe.Add(a, uint32(k0)+20)) = ZR
	k1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	biK = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	ZS = biK + k1<<5
	ZT = *(*int32)(unsafe.Add(a, uint32(ZS)+20))
	if ZT == ZR {
		goto eg
	}
	c4 = ZT
Oq:
	ZU = *(*int32)(unsafe.Add(a, uint32(c4)+44))
	ZV = l3 + int32(uint32(ZU)>>3)&536870908
	biL = *(*int32)(unsafe.Add(a, uint32(ZV)))
	*(*int32)(unsafe.Add(a, uint32(ZV))) = int32(int64(biL) | int64(int32(1)<<(uint(ZU)%32)))
	biM = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if biM < 0 {
		goto Or
	}
	biS = *(*int32)(unsafe.Add(a, uint32(c4)+56))
	ZZ = biS
Os:
	Z0 = *(*int32)(unsafe.Add(a, uint32(ZZ)))
	if Z0 != 0 {
		c4 = Z0
		goto Oq
	}
eg:
	Z1 = *(*int32)(unsafe.Add(a, uint32(ZS)+12))
	if 0 <= Z1 {
		goto Ot
	}
Ou:
	b = c
	goto a
d2:
	biH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	vg = biH
	goto fB
HG:
	Zp = base.B2i32(kW == bii)
	goto HH
HI:
	Zq = 2
	goto HJ
HL:
	bin = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bio = *(*int32)(unsafe.Add(a, uint32(c3)+48))
	Zv = *(*int32)(unsafe.Add(a, uint32(bin+bio*56)+20))
	if Zv == 0 {
		goto d3
	}
	bip = *(*int32)(unsafe.Add(a, uint32(c3)+64))
	Zw = Zv
	kY = 0
Ov:
	biq = *(*int32)(unsafe.Add(a, uint32(bip+kY)))
	if kX == biq {
		bir = *(*int32)(unsafe.Add(a, uint32(c3)+56))
		Zy = bir + kY
		goto HM
	}
	Zx = Zw - 1
	if Zx != 0 {
		Zw = Zx
		kY = kY + 4
		goto Ov
	}
	goto d3
HN:
	ZB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bit = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	kZ = ZA
Ow:
	ac = bit + kZ*36
	u8 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if 0 <= u8 {
		goto Ox
	}
Oy:
	u9 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if 0 <= u9 {
		goto Oz
	}
OA:
	va = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if 0 <= va {
		goto OB
	}
OC:
	bix = int32(*(*uint8)(unsafe.Add(a, uint32(ZB+kZ*28)+24)))
	if bix == 137 {
		goto OD
	}
	ZI = kZ + 1
	biA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(biA) <= uint32(ZI) {
		goto aZ
	}
	biB = int32(*(*uint8)(unsafe.Add(a, uint32(ZB+ZI*28)+24)))
	if biB != 137 {
		goto aZ
	}
	vd = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	if 0 <= vd {
		goto OE
	}
OF:
	ve = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	if 0 <= ve {
		goto OG
	}
OH:
	ZL = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	if ZL < 0 {
		goto aZ
	}
	vf = ZL
OI:
	ZM = l3 + int32(uint32(vf)>>3)&536870908
	biE = *(*int32)(unsafe.Add(a, uint32(ZM)))
	*(*int32)(unsafe.Add(a, uint32(ZM))) = int32(int64(biE) | int64(int32(1)<<(uint(vf)%32)))
aZ:
	biF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if kX != biF {
		goto OJ
	}
	ZO = 24
OK:
	ZP = *(*int32)(unsafe.Add(a, uint32(ZO+ac)))
	if 0 <= ZP {
		kZ = ZP
		goto Ow
	}
	goto HO
Ox:
	ZC = l3 + int32(uint32(u8)>>3)&536870908
	biu = *(*int32)(unsafe.Add(a, uint32(ZC)))
	*(*int32)(unsafe.Add(a, uint32(ZC))) = int32(int64(biu) | int64(int32(1)<<(uint(u8)%32)))
	goto Oy
Oz:
	ZD = l3 + int32(uint32(u9)>>3)&536870908
	biv = *(*int32)(unsafe.Add(a, uint32(ZD)))
	*(*int32)(unsafe.Add(a, uint32(ZD))) = int32(int64(biv) | int64(int32(1)<<(uint(u9)%32)))
	goto OA
OB:
	ZE = l3 + int32(uint32(va)>>3)&536870908
	biw = *(*int32)(unsafe.Add(a, uint32(ZE)))
	*(*int32)(unsafe.Add(a, uint32(ZE))) = int32(int64(biw) | int64(int32(1)<<(uint(va)%32)))
	goto OC
OD:
	vb = *(*int32)(unsafe.Add(a, uint32(ac-16)))
	if 0 <= vb {
		goto OL
	}
OM:
	vc = *(*int32)(unsafe.Add(a, uint32(ac-24)))
	if 0 <= vc {
		goto ON
	}
OO:
	ZH = *(*int32)(unsafe.Add(a, uint32(ac-20)))
	if 0 <= ZH {
		vf = ZH
		goto OI
	}
	goto aZ
OL:
	ZF = l3 + int32(uint32(vb)>>3)&536870908
	biy = *(*int32)(unsafe.Add(a, uint32(ZF)))
	*(*int32)(unsafe.Add(a, uint32(ZF))) = int32(int64(biy) | int64(int32(1)<<(uint(vb)%32)))
	goto OM
ON:
	ZG = l3 + int32(uint32(vc)>>3)&536870908
	biz = *(*int32)(unsafe.Add(a, uint32(ZG)))
	*(*int32)(unsafe.Add(a, uint32(ZG))) = int32(int64(biz) | int64(int32(1)<<(uint(vc)%32)))
	goto OO
OE:
	ZJ = l3 + int32(uint32(vd)>>3)&536870908
	biC = *(*int32)(unsafe.Add(a, uint32(ZJ)))
	*(*int32)(unsafe.Add(a, uint32(ZJ))) = int32(int64(biC) | int64(int32(1)<<(uint(vd)%32)))
	goto OF
OG:
	ZK = l3 + int32(uint32(ve)>>3)&536870908
	biD = *(*int32)(unsafe.Add(a, uint32(ZK)))
	*(*int32)(unsafe.Add(a, uint32(ZK))) = int32(int64(biD) | int64(int32(1)<<(uint(ve)%32)))
	goto OH
OJ:
	biG = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if biG == kX {
		goto OP
	}
	ZN = 32
OQ:
	ZO = ZN
	goto OK
OP:
	ZN = 28
	goto OQ
Or:
	biN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	biO = *(*int32)(unsafe.Add(a, uint32(c4)+48))
	ZW = *(*int32)(unsafe.Add(a, uint32(biN+biO*56)+20))
	if ZW == 0 {
		goto eg
	}
	biP = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	ZX = ZW
	k2 = 0
OR:
	biQ = *(*int32)(unsafe.Add(a, uint32(biP+k2)))
	if k1 == biQ {
		biR = *(*int32)(unsafe.Add(a, uint32(c4)+56))
		ZZ = biR + k2
		goto Os
	}
	ZY = ZX - 1
	if ZY != 0 {
		ZX = ZY
		k2 = k2 + 4
		goto OR
	}
	goto eg
Ot:
	Z2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	biT = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	k3 = Z1
OS:
	ad = biT + k3*36
	vh = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if 0 <= vh {
		goto OT
	}
OU:
	vi = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if 0 <= vi {
		goto OV
	}
OW:
	vj = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if 0 <= vj {
		goto OX
	}
OY:
	biX = int32(*(*uint8)(unsafe.Add(a, uint32(Z2+k3*28)+24)))
	if biX == 137 {
		goto OZ
	}
	Z9 = k3 + 1
	bi0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bi0) <= uint32(Z9) {
		goto a0
	}
	bi1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z2+Z9*28)+24)))
	if bi1 != 137 {
		goto a0
	}
	vm = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	if 0 <= vm {
		goto O0
	}
O1:
	vn = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	if 0 <= vn {
		goto O2
	}
O3:
	aac = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if aac < 0 {
		goto a0
	}
	vo = aac
O4:
	aad = l3 + int32(uint32(vo)>>3)&536870908
	bi4 = *(*int32)(unsafe.Add(a, uint32(aad)))
	*(*int32)(unsafe.Add(a, uint32(aad))) = int32(int64(bi4) | int64(int32(1)<<(uint(vo)%32)))
a0:
	bi5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if k1 != bi5 {
		goto O5
	}
	aaf = 24
O6:
	aag = *(*int32)(unsafe.Add(a, uint32(aaf+ad)))
	if 0 <= aag {
		k3 = aag
		goto OS
	}
	goto Ou
OT:
	Z3 = l3 + int32(uint32(vh)>>3)&536870908
	biU = *(*int32)(unsafe.Add(a, uint32(Z3)))
	*(*int32)(unsafe.Add(a, uint32(Z3))) = int32(int64(biU) | int64(int32(1)<<(uint(vh)%32)))
	goto OU
OV:
	Z4 = l3 + int32(uint32(vi)>>3)&536870908
	biV = *(*int32)(unsafe.Add(a, uint32(Z4)))
	*(*int32)(unsafe.Add(a, uint32(Z4))) = int32(int64(biV) | int64(int32(1)<<(uint(vi)%32)))
	goto OW
OX:
	Z5 = l3 + int32(uint32(vj)>>3)&536870908
	biW = *(*int32)(unsafe.Add(a, uint32(Z5)))
	*(*int32)(unsafe.Add(a, uint32(Z5))) = int32(int64(biW) | int64(int32(1)<<(uint(vj)%32)))
	goto OY
OZ:
	vk = *(*int32)(unsafe.Add(a, uint32(ad-16)))
	if 0 <= vk {
		goto O7
	}
O8:
	vl = *(*int32)(unsafe.Add(a, uint32(ad-24)))
	if 0 <= vl {
		goto O9
	}
Pa:
	Z8 = *(*int32)(unsafe.Add(a, uint32(ad-20)))
	if 0 <= Z8 {
		vo = Z8
		goto O4
	}
	goto a0
O7:
	Z6 = l3 + int32(uint32(vk)>>3)&536870908
	biY = *(*int32)(unsafe.Add(a, uint32(Z6)))
	*(*int32)(unsafe.Add(a, uint32(Z6))) = int32(int64(biY) | int64(int32(1)<<(uint(vk)%32)))
	goto O8
O9:
	Z7 = l3 + int32(uint32(vl)>>3)&536870908
	biZ = *(*int32)(unsafe.Add(a, uint32(Z7)))
	*(*int32)(unsafe.Add(a, uint32(Z7))) = int32(int64(biZ) | int64(int32(1)<<(uint(vl)%32)))
	goto Pa
O0:
	aaa = l3 + int32(uint32(vm)>>3)&536870908
	bi2 = *(*int32)(unsafe.Add(a, uint32(aaa)))
	*(*int32)(unsafe.Add(a, uint32(aaa))) = int32(int64(bi2) | int64(int32(1)<<(uint(vm)%32)))
	goto O1
O2:
	aab = l3 + int32(uint32(vn)>>3)&536870908
	bi3 = *(*int32)(unsafe.Add(a, uint32(aab)))
	*(*int32)(unsafe.Add(a, uint32(aab))) = int32(int64(bi3) | int64(int32(1)<<(uint(vn)%32)))
	goto O3
O5:
	bi6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bi6 == k1 {
		goto Pb
	}
	aae = 32
Pc:
	aaf = aae
	goto O6
Pb:
	aae = 28
	goto Pc
GT:
	hS = 4
	goto fx
GU:
	aai = d + bz*24
	aaj = *(*int32)(unsafe.Add(a, uint32(aai)))
	bja = int32(*(*uint8)(unsafe.Add(a, uint32(aah)+28)))
	aak = 2
	aal = int32(uint32(bja)>>(uint(aak)%32)) & 3
	if aal == aak {
		goto Pd
	}
	aam = -520093697
Pe:
	if aal != 0 {
		goto Pf
	}
	aan = 0
Pg:
	aao = aan | hS
	if aaj != aao {
		vp = aao
		aar = aaj
		aas = aai
		goto GV
	}
	b = c
	goto a
Pd:
	aam = -1067384704
	goto Pe
Pf:
	aan = aam
	goto Pg
GW:
	Fn9384(m, l0, l2, bz)
	a = m.M
	bjb = m.ExcPending
	if bjb != 0 {
		goto b
	}
	goto c
GY:
	bjf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bjg = *(*int32)(unsafe.Add(a, uint32(c5)+48))
	aax = *(*int32)(unsafe.Add(a, uint32(bjf+bjg*56)+20))
	if aax == 0 {
		goto dV
	}
	bjh = *(*int32)(unsafe.Add(a, uint32(c5)+64))
	aay = aax
	k4 = 0
Ph:
	bji = *(*int32)(unsafe.Add(a, uint32(bjh+k4)))
	if bz == bji {
		bjj = *(*int32)(unsafe.Add(a, uint32(c5)+56))
		aaA = bjj + k4
		goto GZ
	}
	aaz = aay - 1
	if aaz != 0 {
		aay = aaz
		k4 = k4 + 4
		goto Ph
	}
	goto dV
G0:
	aaD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bjl = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	k5 = aaC
Pi:
	ae = bjl + k5*36
	vq = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if 0 <= vq {
		goto Pj
	}
Pk:
	vr = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if 0 <= vr {
		goto Pl
	}
Pm:
	vs = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if 0 <= vs {
		goto Pn
	}
Po:
	bjp = int32(*(*uint8)(unsafe.Add(a, uint32(aaD+k5*28)+24)))
	if bjp == 137 {
		goto Pp
	}
	aaK = k5 + 1
	bjs = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bjs) <= uint32(aaK) {
		goto a1
	}
	bjt = int32(*(*uint8)(unsafe.Add(a, uint32(aaD+aaK*28)+24)))
	if bjt != 137 {
		goto a1
	}
	vv = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	if 0 <= vv {
		goto Pq
	}
Pr:
	vw = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if 0 <= vw {
		goto Ps
	}
Pt:
	aaN = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	if aaN < 0 {
		goto a1
	}
	vx = aaN
Pu:
	aaO = l3 + int32(uint32(vx)>>3)&536870908
	bjw = *(*int32)(unsafe.Add(a, uint32(aaO)))
	*(*int32)(unsafe.Add(a, uint32(aaO))) = int32(int64(bjw) | int64(int32(1)<<(uint(vx)%32)))
a1:
	bjx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bz != bjx {
		goto Pv
	}
	aaQ = 24
Pw:
	aaR = *(*int32)(unsafe.Add(a, uint32(aaQ+ae)))
	if 0 <= aaR {
		k5 = aaR
		goto Pi
	}
	goto G1
Pj:
	aaE = l3 + int32(uint32(vq)>>3)&536870908
	bjm = *(*int32)(unsafe.Add(a, uint32(aaE)))
	*(*int32)(unsafe.Add(a, uint32(aaE))) = int32(int64(bjm) | int64(int32(1)<<(uint(vq)%32)))
	goto Pk
Pl:
	aaF = l3 + int32(uint32(vr)>>3)&536870908
	bjn = *(*int32)(unsafe.Add(a, uint32(aaF)))
	*(*int32)(unsafe.Add(a, uint32(aaF))) = int32(int64(bjn) | int64(int32(1)<<(uint(vr)%32)))
	goto Pm
Pn:
	aaG = l3 + int32(uint32(vs)>>3)&536870908
	bjo = *(*int32)(unsafe.Add(a, uint32(aaG)))
	*(*int32)(unsafe.Add(a, uint32(aaG))) = int32(int64(bjo) | int64(int32(1)<<(uint(vs)%32)))
	goto Po
Pp:
	vt = *(*int32)(unsafe.Add(a, uint32(ae-16)))
	if 0 <= vt {
		goto Px
	}
Py:
	vu = *(*int32)(unsafe.Add(a, uint32(ae-24)))
	if 0 <= vu {
		goto Pz
	}
PA:
	aaJ = *(*int32)(unsafe.Add(a, uint32(ae-20)))
	if 0 <= aaJ {
		vx = aaJ
		goto Pu
	}
	goto a1
Px:
	aaH = l3 + int32(uint32(vt)>>3)&536870908
	bjq = *(*int32)(unsafe.Add(a, uint32(aaH)))
	*(*int32)(unsafe.Add(a, uint32(aaH))) = int32(int64(bjq) | int64(int32(1)<<(uint(vt)%32)))
	goto Py
Pz:
	aaI = l3 + int32(uint32(vu)>>3)&536870908
	bjr = *(*int32)(unsafe.Add(a, uint32(aaI)))
	*(*int32)(unsafe.Add(a, uint32(aaI))) = int32(int64(bjr) | int64(int32(1)<<(uint(vu)%32)))
	goto PA
Pq:
	aaL = l3 + int32(uint32(vv)>>3)&536870908
	bju = *(*int32)(unsafe.Add(a, uint32(aaL)))
	*(*int32)(unsafe.Add(a, uint32(aaL))) = int32(int64(bju) | int64(int32(1)<<(uint(vv)%32)))
	goto Pr
Ps:
	aaM = l3 + int32(uint32(vw)>>3)&536870908
	bjv = *(*int32)(unsafe.Add(a, uint32(aaM)))
	*(*int32)(unsafe.Add(a, uint32(aaM))) = int32(int64(bjv) | int64(int32(1)<<(uint(vw)%32)))
	goto Pt
Pv:
	bjy = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bjy == bz {
		goto PB
	}
	aaP = 32
PC:
	aaQ = aaP
	goto Pw
PB:
	aaP = 28
	goto PC
FW:
	bc = 0
	bki = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if bki != 1 {
		s = bc
		goto j
	}
	bkj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	switch bkj {
	case 0:
		goto PD
	case 1:
		goto PE
	default:
		s = bc
	}
j:
	if s != 0 {
		goto PF
	}
	cm = -520094722
PG:
	bkI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	if bkI == 1 {
		goto PH
	}
	ac9 = -486539265
	ada = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ada == 0 {
		goto PI
	}
	v8 = 0
	adc = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if adc < v8 {
		goto PJ
	}
	bkV = *(*int32)(unsafe.Add(a, uint32(ada+adc*24)))
	l = bkV
	r = 0
	n = cm
	q = s
	p = v8
	goto d
FU:
	c7 = int32(uint32(f)>>10) & 1024
	c8 = 0
	abG = f << 23 >> 31 & -486539266
	if f&128 != 0 {
		goto PK
	}
	abI = abG
PL:
	if f&7 != 0 {
		goto PM
	}
	abJ = 0
PN:
	c9 = abI | (f<<25>>31&1073741890 | abJ)
	bj4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	if bj4 == 1 {
		goto PO
	}
	aco = -486539265
	if d == 0 {
		goto PP
	}
	acp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if acp < 0 {
		goto PQ
	}
	bkh = *(*int32)(unsafe.Add(a, uint32(d+acp*24)))
	l = bkh
	r = c7
	n = c9
	q = c8
	p = f
	goto d
FV:
	vy = 0
	bjz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if bjz != 1 {
		goto PR
	}
	bjA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if bjA != 0 {
		goto fK
	}
	bjB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if bjB&16 != 0 {
		goto fK
	}
	aaT = l0 + 12
PS:
	k6 = *(*int32)(unsafe.Add(a, uint32(aaT)))
	if k6 == 0 {
		goto PT
	}
	bjD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bjD&2 != 0 {
		goto PU
	}
	bjF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bjG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aaU = bjF + bjG<<4
PV:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aaV = *(*int32)(unsafe.Add(a, uint32(aaU)))
	bjH = int32(*(*uint8)(unsafe.Add(a, uint32(k6)+16)))
	if bjH&8 == 0 {
		goto fL
	}
	if hT != 0 {
		goto PW
	}
PX:
	bjJ = 25638380
	bjK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = hT
	aaW = Fn11548(m, k6, aaV)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[6])) = bjK
	if 2 <= uint32(aaW+1) {
		k8 = aaW
		goto eh
	}
	k9 = vy
ei:
	G = k9
a2:
	if G != 0 {
		goto PY
	}
	cl = -520094722
PZ:
	bjQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	if bjQ == 1 {
		goto P0
	}
	abD = -486539265
	abE = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if abE == 0 {
		goto P1
	}
	vJ = 0
	abF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if abF < vJ {
		goto P2
	}
	bj3 = *(*int32)(unsafe.Add(a, uint32(abE+abF*24)))
	l = bj3
	r = vJ
	n = cl
	q = G
	p = f
	goto d
PR:
	G = 0
	goto a2
fK:
	aaS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aaS < 0 {
		k9 = vy
		goto ei
	}
	bjC = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	aaT = bjC + aaS*24 + 20
	goto PS
PT:
	G = 0
	goto a2
PU:
	bjE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aaU = bjE
	goto PV
eh:
	bjN = int32(*(*uint8)(unsafe.Add(a, uint32(k8)+4)))
	if bjN&16 != 0 {
		goto P3
	}
	aaY = k8
P4:
	k9 = aaY
	goto ei
fL:
	aaX = Fn11331(m, k6+88, aaV)
	a = m.M
	if aaX == 0 {
		goto P5
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aaX)))
	bjL = *(*int32)(unsafe.Add(a, uint32(k7)+20))
	if bjL == hT {
		k8 = k7
		goto eh
	}
	if hT != 0 {
		goto P6
	}
	bjM = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+4)))
	if bjM&1 == 0 {
		k9 = vy
		goto ei
	}
	k8 = k7
	goto eh
PW:
	bjI = int32(*(*uint8)(unsafe.Add(a, uint32(hT)+16)))
	if bjI&8 == 0 {
		goto fL
	}
	goto PX
P5:
	G = 0
	goto a2
P6:
	G = 0
	goto a2
P3:
	aaY = 0
	goto P4
PY:
	bVK = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bVK
	bjO = Fn9383(m, l1, i+24, 0)
	a = m.M
	bjP = m.ExcPending
	if bjP != 0 {
		goto b
	}
	cl = bjO
	goto PZ
P0:
	la = 0
	bjR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bjR&2 != 0 {
		goto P7
	}
	bjT = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bjU = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hU = bjT + bjU<<4
P8:
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+8)))
	switch vz - 7 {
	case 0:
		goto P9
	default:
	case 4:
		l = -521143298
		r = la
		n = cl
		q = G
		p = f
		goto d
	}
	abB = int32(1) << (uint(vz) % 32)
	bj2 = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+9)))
	if bj2 != 0 {
		goto Qa
	}
	if vz == 6 {
		goto Qb
	}
	abC = abB
Qc:
	l = abC
	r = la
	n = cl
	q = G
	p = f
	goto d
P9:
	bjV = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+9)))
	if bjV != 0 {
		goto Qd
	}
	c6 = -2147483520
Qe:
	eY = *(*int32)(unsafe.Add(a, uint32(hU)))
	bjW = *(*int32)(unsafe.Add(a, uint32(eY)+24))
	if bjW == 0 {
		goto Qf
	}
	bjX = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+8)))
	if bjX&4 != 0 {
		goto Qg
	}
	abo = *(*int32)(unsafe.Add(a, uint32(eY)+20))
	if abo == 0 {
		e1 = c6
		goto Z
	}
	hV = *(*int32)(unsafe.Add(a, uint32(eY)+16))
	vE = 24
	abp = abo * vE
	abq = abp - vE
	bjY = base.I32_div_u_s(abq, vE)
	if bjY&1 != 0 {
		goto Qh
	}
	abr = int32(*(*uint8)(unsafe.Add(a, uint32(hV)+8)))
	if abr != 0 {
		goto Qi
	}
	abt = c6
Qj:
	vF = abt
	abu = hV + 24
Qk:
	if uint32(abq) < 24 {
		e1 = vF
		goto Z
	}
	e0 = abu
	vG = vF
Ql:
	abv = int32(*(*uint8)(unsafe.Add(a, uint32(e0+8))))
	if abv != 0 {
		goto Qm
	}
	vH = vG
Qn:
	abx = int32(*(*uint8)(unsafe.Add(a, uint32(e0+32))))
	if abx != 0 {
		goto Qo
	}
	vI = vH
Qp:
	abz = e0 + 48
	if abz != hV+abp {
		e0 = abz
		vG = vI
		goto Ql
	}
	e1 = vI
Z:
	abA = e1
Qq:
	l = abA
	r = la
	n = cl
	q = G
	p = f
	goto d
P7:
	bjS = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hU = bjS
	goto P8
Qd:
	c6 = -1073741696
	goto Qe
Qf:
	abA = c6 | 536870912
	goto Qq
Qg:
	vA = c6 | 2097152
	aaZ = *(*int32)(unsafe.Add(a, uint32(eY)+20))
	if aaZ == 0 {
		e1 = vA
		goto Z
	}
	vB = *(*int32)(unsafe.Add(a, uint32(eY)+16))
	aa0 = 4
	aa1 = aaZ << (uint(aa0) % 32)
	aa2 = aa1 - 16
	aa3 = (int32(uint32(aa2)>>(uint(aa0)%32)) + 1) & 3
	if aa3 == 0 {
		goto Qr
	}
	vC = vB
	aa4 = aa3 << 4
	aa5 = vA
Qs:
	aa6 = int32(*(*uint8)(unsafe.Add(a, uint32(vC+8))))
	if aa6 != 0 {
		goto Qt
	}
	aa7 = 0
Qu:
	aa8 = aa7 | aa5
	aa9 = 16
	aba = vC + aa9
	abb = aa4 - aa9
	if abb != 0 {
		vC = aba
		aa4 = abb
		aa5 = aa8
		goto Qs
	}
	abc = aba
	vD = aa8
Qv:
	if uint32(aa2) < 48 {
		e1 = vD
		goto Z
	}
	eZ = abc
	abd = vD
Qw:
	abe = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+56))))
	if abe != 0 {
		goto Qx
	}
	abf = 0
Qy:
	abg = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+40))))
	if abg != 0 {
		goto Qz
	}
	abh = 0
QA:
	abi = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+24))))
	if abi != 0 {
		goto QB
	}
	abj = 0
QC:
	abk = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+8))))
	if abk != 0 {
		goto QD
	}
	abl = 0
QE:
	abm = abf | (abh | (abj | (abl | abd)))
	abn = eZ - -64
	if abn != vB+aa1 {
		eZ = abn
		abd = abm
		goto Qw
	}
	e1 = abm
	goto Z
Qr:
	abc = vB
	vD = vA
	goto Qv
Qt:
	aa7 = int32(1024) << (uint(aa6) % 32)
	goto Qu
Qx:
	abf = int32(1024) << (uint(abe) % 32)
	goto Qy
Qz:
	abh = int32(1024) << (uint(abg) % 32)
	goto QA
QB:
	abj = int32(1024) << (uint(abi) % 32)
	goto QC
QD:
	abl = int32(1024) << (uint(abk) % 32)
	goto QE
Qh:
	vF = c6
	abu = hV
	goto Qk
Qi:
	bjZ = *(*int32)(unsafe.Add(a, uint32(hV)+20))
	if bjZ != 0 {
		goto QF
	}
	abs = 4194304
QG:
	abt = int32(int64(int32(1024)<<(uint(abr)%32))|int64(abs)) | c6
	goto Qj
QF:
	abs = 8388608
	goto QG
Qm:
	bj0 = *(*int32)(unsafe.Add(a, uint32(e0+20)))
	if bj0 != 0 {
		goto QH
	}
	abw = 4194304
QI:
	vH = int32(int64(int32(1024)<<(uint(abv)%32))|int64(abw)) | vG
	goto Qn
QH:
	abw = 8388608
	goto QI
Qo:
	bj1 = *(*int32)(unsafe.Add(a, uint32(e0+44)))
	if bj1 != 0 {
		goto QJ
	}
	aby = 4194304
QK:
	vI = int32(int64(int32(1024)<<(uint(abx)%32))|int64(aby)) | vH
	goto Qp
QJ:
	aby = 8388608
	goto QK
Qa:
	l = int32(int64(abB) | int64(int32(-1073741824)))
	r = la
	n = cl
	q = G
	p = f
	goto d
Qb:
	abC = -2147483584
	goto Qc
P1:
	l = abD
	r = 0
	n = cl
	q = G
	p = f
	goto d
P2:
	l = abD
	r = vJ
	n = cl
	q = G
	p = f
	goto d
PK:
	vK = int32(uint32(f)>>10)&1020 | abG
	if vK&128 != 0 {
		goto QL
	}
	abH = 2
QM:
	vL = vK | abH
	if vK&960 == 0 {
		vM = vL
		goto fM
	}
	if f&1048576 != 0 {
		goto QN
	}
	vM = vL | -1073741824
fM:
	abI = vM | 33554432
	goto PL
QL:
	abH = 553646082
	goto QM
QN:
	vM = vL | -1073740800
	goto fM
PM:
	abJ = 33554434
	goto PN
PO:
	bj5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bj5&2 != 0 {
		goto QO
	}
	bj7 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bj8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hW = bj7 + bj8<<4
QP:
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+8)))
	switch vN - 7 {
	case 0:
		goto QQ
	default:
	case 4:
		l = -521143298
		r = c7
		n = c9
		q = c8
		p = f
		goto d
	}
	acm = int32(1) << (uint(vN) % 32)
	bkg = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+9)))
	if bkg != 0 {
		goto QR
	}
	if vN == 6 {
		goto QS
	}
	acn = acm
QT:
	l = acn
	r = c7
	n = c9
	q = c8
	p = f
	goto d
QQ:
	bj9 = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+9)))
	if bj9 != 0 {
		goto QU
	}
	da = -2147483520
QV:
	e2 = *(*int32)(unsafe.Add(a, uint32(hW)))
	bka = *(*int32)(unsafe.Add(a, uint32(e2)+24))
	if bka == 0 {
		goto QW
	}
	bkb = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+8)))
	if bkb&4 != 0 {
		goto QX
	}
	ab9 = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	if ab9 == 0 {
		e5 = da
		goto aa
	}
	hX = *(*int32)(unsafe.Add(a, uint32(e2)+16))
	vS = 24
	aca = ab9 * vS
	acb = aca - vS
	bkc = base.I32_div_u_s(acb, vS)
	if bkc&1 != 0 {
		goto QY
	}
	acc = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+8)))
	if acc != 0 {
		goto QZ
	}
	ace = da
Q0:
	vT = ace
	acf = hX + 24
Q1:
	if uint32(acb) < 24 {
		e5 = vT
		goto aa
	}
	e4 = acf
	vU = vT
Q2:
	acg = int32(*(*uint8)(unsafe.Add(a, uint32(e4+8))))
	if acg != 0 {
		goto Q3
	}
	vV = vU
Q4:
	aci = int32(*(*uint8)(unsafe.Add(a, uint32(e4+32))))
	if aci != 0 {
		goto Q5
	}
	vW = vV
Q6:
	ack = e4 + 48
	if ack != hX+aca {
		e4 = ack
		vU = vW
		goto Q2
	}
	e5 = vW
aa:
	acl = e5
Q7:
	l = acl
	r = c7
	n = c9
	q = c8
	p = f
	goto d
QO:
	bj6 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hW = bj6
	goto QP
QU:
	da = -1073741696
	goto QV
QW:
	acl = da | 536870912
	goto Q7
QX:
	vO = da | 2097152
	abK = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	if abK == 0 {
		e5 = vO
		goto aa
	}
	vP = *(*int32)(unsafe.Add(a, uint32(e2)+16))
	abL = 4
	abM = abK << (uint(abL) % 32)
	abN = abM - 16
	abO = (int32(uint32(abN)>>(uint(abL)%32)) + 1) & 3
	if abO == 0 {
		goto Q8
	}
	vQ = vP
	abP = abO << 4
	abQ = vO
Q9:
	abR = int32(*(*uint8)(unsafe.Add(a, uint32(vQ+8))))
	if abR != 0 {
		goto Ra
	}
	abS = 0
Rb:
	abT = abS | abQ
	abU = 16
	abV = vQ + abU
	abW = abP - abU
	if abW != 0 {
		vQ = abV
		abP = abW
		abQ = abT
		goto Q9
	}
	abX = abV
	vR = abT
Rc:
	if uint32(abN) < 48 {
		e5 = vR
		goto aa
	}
	e3 = abX
	abY = vR
Rd:
	abZ = int32(*(*uint8)(unsafe.Add(a, uint32(e3+56))))
	if abZ != 0 {
		goto Re
	}
	ab0 = 0
Rf:
	ab1 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+40))))
	if ab1 != 0 {
		goto Rg
	}
	ab2 = 0
Rh:
	ab3 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+24))))
	if ab3 != 0 {
		goto Ri
	}
	ab4 = 0
Rj:
	ab5 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+8))))
	if ab5 != 0 {
		goto Rk
	}
	ab6 = 0
Rl:
	ab7 = ab0 | (ab2 | (ab4 | (ab6 | abY)))
	ab8 = e3 - -64
	if ab8 != vP+abM {
		e3 = ab8
		abY = ab7
		goto Rd
	}
	e5 = ab7
	goto aa
Q8:
	abX = vP
	vR = vO
	goto Rc
Ra:
	abS = int32(1024) << (uint(abR) % 32)
	goto Rb
Re:
	ab0 = int32(1024) << (uint(abZ) % 32)
	goto Rf
Rg:
	ab2 = int32(1024) << (uint(ab1) % 32)
	goto Rh
Ri:
	ab4 = int32(1024) << (uint(ab3) % 32)
	goto Rj
Rk:
	ab6 = int32(1024) << (uint(ab5) % 32)
	goto Rl
QY:
	vT = da
	acf = hX
	goto Q1
QZ:
	bkd = *(*int32)(unsafe.Add(a, uint32(hX)+20))
	if bkd != 0 {
		goto Rm
	}
	acd = 4194304
Rn:
	ace = int32(int64(int32(1024)<<(uint(acc)%32))|int64(acd)) | da
	goto Q0
Rm:
	acd = 8388608
	goto Rn
Q3:
	bke = *(*int32)(unsafe.Add(a, uint32(e4+20)))
	if bke != 0 {
		goto Ro
	}
	ach = 4194304
Rp:
	vV = int32(int64(int32(1024)<<(uint(acg)%32))|int64(ach)) | vU
	goto Q4
Ro:
	ach = 8388608
	goto Rp
Q5:
	bkf = *(*int32)(unsafe.Add(a, uint32(e4+44)))
	if bkf != 0 {
		goto Rq
	}
	acj = 4194304
Rr:
	vW = int32(int64(int32(1024)<<(uint(aci)%32))|int64(acj)) | vV
	goto Q6
Rq:
	acj = 8388608
	goto Rr
QR:
	l = int32(int64(acm) | int64(int32(-1073741824)))
	r = c7
	n = c9
	q = c8
	p = f
	goto d
QS:
	acn = -2147483584
	goto QT
PP:
	l = aco
	r = c7
	n = c9
	q = c8
	p = f
	goto d
PQ:
	l = aco
	r = c7
	n = c9
	q = c8
	p = f
	goto d
ej:
	if e6 == 0 {
		s = bc
		goto j
	}
	bkv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bkv&2 != 0 {
		goto Rs
	}
	bkx = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bky = *(*int32)(unsafe.Add(a, uint32(g)+4))
	acr = bkx + bky<<4
Rt:
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	acs = *(*int32)(unsafe.Add(a, uint32(acr)))
	bkz = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+16)))
	if bkz&8 == 0 {
		goto fN
	}
	if hY != 0 {
		goto Ru
	}
Rv:
	bkB = 25638380
	bkC = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = hY
	act = Fn11548(m, e6, acs)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[6])) = bkC
	if 2 <= uint32(act+1) {
		lc = act
		goto ek
	}
	s = bc
	goto j
PE:
	bkp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bkp&2 != 0 {
		goto Rw
	}
	bkr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bks = *(*int32)(unsafe.Add(a, uint32(g)+8))
	acq = bkr + bks<<4
Rx:
	bkt = *(*int32)(unsafe.Add(a, uint32(acq)+16))
	bku = Fn9414(m, l1, l0, bkt)
	a = m.M
	e6 = bku
	goto ej
PD:
	bkk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if bkk&16 != 0 {
		s = bc
		goto j
	}
	bkl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	switch bkl&15 - 1 {
	case 0, 2:
		goto Ry
	case 1:
	default:
		s = bc
		goto j
	}
	vX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if vX == 0 {
		s = bc
		goto j
	}
	bkn = int32(*(*uint8)(unsafe.Add(a, uint32(vX)+16)))
	if bkn&8 == 0 {
		s = bc
		goto j
	}
	bko = *(*int32)(unsafe.Add(a, uint32(vX)+8))
	e6 = bko
	goto ej
Ry:
	bkm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e6 = bkm
	goto ej
Rw:
	bkq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	acq = bkq
	goto Rx
Rs:
	bkw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	acr = bkw
	goto Rt
ek:
	bkF = *(*int32)(unsafe.Add(a, uint32(lc)+4))
	s = bkF << 27 >> 31 & lc
	goto j
fN:
	acu = Fn11331(m, e6+88, acs)
	a = m.M
	if acu == 0 {
		s = bc
		goto j
	}
	lb = *(*int32)(unsafe.Add(a, uint32(acu)))
	bkD = *(*int32)(unsafe.Add(a, uint32(lb)+20))
	if bkD == hY {
		lc = lb
		goto ek
	}
	if hY != 0 {
		s = bc
		goto j
	}
	bkE = int32(*(*uint8)(unsafe.Add(a, uint32(lb)+4)))
	if bkE&1 == 0 {
		s = bc
		goto j
	}
	lc = lb
	goto ek
Ru:
	bkA = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+16)))
	if bkA&8 == 0 {
		goto fN
	}
	goto Rv
PF:
	bVL = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bVL
	bkG = Fn9383(m, l1, i+32, 0)
	a = m.M
	bkH = m.ExcPending
	if bkH != 0 {
		goto b
	}
	cm = bkG
	goto PG
PH:
	cn = 0
	bkJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bkJ&2 != 0 {
		goto Rz
	}
	bkL = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bkM = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hZ = bkL + bkM<<4
RA:
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+8)))
	switch vY - 7 {
	case 0:
		goto RB
	default:
	case 4:
		l = -521143298
		r = cn
		n = cm
		q = s
		p = cn
		goto d
	}
	ac7 = int32(1) << (uint(vY) % 32)
	bkU = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+9)))
	if bkU != 0 {
		goto RC
	}
	if vY == 6 {
		goto RD
	}
	ac8 = ac7
RE:
	l = ac8
	r = cn
	n = cm
	q = s
	p = cn
	goto d
RB:
	bkN = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+9)))
	if bkN != 0 {
		goto RF
	}
	db = -2147483520
RG:
	e7 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	bkO = *(*int32)(unsafe.Add(a, uint32(e7)+24))
	if bkO == 0 {
		goto RH
	}
	bkP = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+8)))
	if bkP&4 != 0 {
		goto RI
	}
	acU = *(*int32)(unsafe.Add(a, uint32(e7)+20))
	if acU == 0 {
		fa = db
		goto ab
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	v3 = 24
	acV = acU * v3
	acW = acV - v3
	bkQ = base.I32_div_u_s(acW, v3)
	if bkQ&1 != 0 {
		goto RJ
	}
	acX = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+8)))
	if acX != 0 {
		goto RK
	}
	acZ = db
RL:
	v4 = acZ
	ac0 = h0 + 24
RM:
	if uint32(acW) < 24 {
		fa = v4
		goto ab
	}
	e9 = ac0
	v5 = v4
RN:
	ac1 = int32(*(*uint8)(unsafe.Add(a, uint32(e9+8))))
	if ac1 != 0 {
		goto RO
	}
	v6 = v5
RP:
	ac3 = int32(*(*uint8)(unsafe.Add(a, uint32(e9+32))))
	if ac3 != 0 {
		goto RQ
	}
	v7 = v6
RR:
	ac5 = e9 + 48
	if ac5 != h0+acV {
		e9 = ac5
		v5 = v7
		goto RN
	}
	fa = v7
ab:
	ac6 = fa
RS:
	l = ac6
	r = cn
	n = cm
	q = s
	p = cn
	goto d
Rz:
	bkK = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hZ = bkK
	goto RA
RF:
	db = -1073741696
	goto RG
RH:
	ac6 = db | 536870912
	goto RS
RI:
	vZ = db | 2097152
	acv = *(*int32)(unsafe.Add(a, uint32(e7)+20))
	if acv == 0 {
		fa = vZ
		goto ab
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	acw = 4
	acx = acv << (uint(acw) % 32)
	acy = acx - 16
	acz = (int32(uint32(acy)>>(uint(acw)%32)) + 1) & 3
	if acz == 0 {
		goto RT
	}
	v1 = v0
	acA = acz << 4
	acB = vZ
RU:
	acC = int32(*(*uint8)(unsafe.Add(a, uint32(v1+8))))
	if acC != 0 {
		goto RV
	}
	acD = 0
RW:
	acE = acD | acB
	acF = 16
	acG = v1 + acF
	acH = acA - acF
	if acH != 0 {
		v1 = acG
		acA = acH
		acB = acE
		goto RU
	}
	acI = acG
	v2 = acE
RX:
	if uint32(acy) < 48 {
		fa = v2
		goto ab
	}
	e8 = acI
	acJ = v2
RY:
	acK = int32(*(*uint8)(unsafe.Add(a, uint32(e8+56))))
	if acK != 0 {
		goto RZ
	}
	acL = 0
R0:
	acM = int32(*(*uint8)(unsafe.Add(a, uint32(e8+40))))
	if acM != 0 {
		goto R1
	}
	acN = 0
R2:
	acO = int32(*(*uint8)(unsafe.Add(a, uint32(e8+24))))
	if acO != 0 {
		goto R3
	}
	acP = 0
R4:
	acQ = int32(*(*uint8)(unsafe.Add(a, uint32(e8+8))))
	if acQ != 0 {
		goto R5
	}
	acR = 0
R6:
	acS = acL | (acN | (acP | (acR | acJ)))
	acT = e8 - -64
	if acT != v0+acx {
		e8 = acT
		acJ = acS
		goto RY
	}
	fa = acS
	goto ab
RT:
	acI = v0
	v2 = vZ
	goto RX
RV:
	acD = int32(1024) << (uint(acC) % 32)
	goto RW
RZ:
	acL = int32(1024) << (uint(acK) % 32)
	goto R0
R1:
	acN = int32(1024) << (uint(acM) % 32)
	goto R2
R3:
	acP = int32(1024) << (uint(acO) % 32)
	goto R4
R5:
	acR = int32(1024) << (uint(acQ) % 32)
	goto R6
RJ:
	v4 = db
	ac0 = h0
	goto RM
RK:
	bkR = *(*int32)(unsafe.Add(a, uint32(h0)+20))
	if bkR != 0 {
		goto R7
	}
	acY = 4194304
R8:
	acZ = int32(int64(int32(1024)<<(uint(acX)%32))|int64(acY)) | db
	goto RL
R7:
	acY = 8388608
	goto R8
RO:
	bkS = *(*int32)(unsafe.Add(a, uint32(e9+20)))
	if bkS != 0 {
		goto R9
	}
	ac2 = 4194304
Sa:
	v6 = int32(int64(int32(1024)<<(uint(ac1)%32))|int64(ac2)) | v5
	goto RP
R9:
	ac2 = 8388608
	goto Sa
RQ:
	bkT = *(*int32)(unsafe.Add(a, uint32(e9+44)))
	if bkT != 0 {
		goto Sb
	}
	ac4 = 4194304
Sc:
	v7 = int32(int64(int32(1024)<<(uint(ac3)%32))|int64(ac4)) | v6
	goto RR
Sb:
	ac4 = 8388608
	goto Sc
RC:
	l = int32(int64(ac7) | int64(int32(-1073741824)))
	r = cn
	n = cm
	q = s
	p = cn
	goto d
RD:
	ac8 = -2147483584
	goto RE
PI:
	adb = 0
	l = ac9
	r = adb
	n = cm
	q = s
	p = adb
	goto d
PJ:
	l = ac9
	r = 0
	n = cm
	q = s
	p = v8
	goto d
FX:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	adg = 0
	v9 = n | l
	if int32(uint32(v9&256)>>8) != 0 {
		goto Sd
	}
	adh = adg
Se:
	if l4&65536 != 0 {
		goto Sf
	}
	x = adh
Sg:
	adi = 1
	wa = 2
	adj = 1022
	dc = l<<(uint(adi)%32)&wa | l&adj
	dd = n<<(uint(adi)%32)&wa | n&adj
	switch ade&255 - wa {
	case 0, 1:
		goto Sh
	case 2, 10:
		goto Si
	case 3:
		goto Sj
	case 4, 5:
		goto Sk
	case 6, 51:
		ado = -1073741760
		goto fO
	case 7, 8, 9:
		goto Sl
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
		goto Sm
	default:
	}
	if dd != 16 {
		goto fP
	}
	if dc != 16 {
		goto fP
	}
	if h1 < 0 {
		goto el
	}
	bkW = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	wb = bkW + h1*24
	bkX = int32(*(*uint8)(unsafe.Add(a, uint32(wb)+4)))
	if bkX&1 == 0 {
		goto el
	}
	bkY = int32(*(*uint8)(unsafe.Add(a, uint32(wb)+16)))
	if bkY != 0 {
		goto el
	}
	bkZ = int32(*(*uint8)(unsafe.Add(a, uint32(wb)+17)))
	if bkZ != 1 {
		goto Sn
	}
el:
	A = x | 48
g:
	adp = A | r
	adq = adp | -1073741824
	if A&192 != 0 {
		goto So
	}
	we = adp
Sp:
	if we&768 != 0 {
		goto Sq
	}
	h2 = we
Sr:
	if h2&1073741824 != 0 {
		goto Ss
	}
	adr = h2
St:
	bk4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bk4 < 0 {
		goto Su
	}
	ads = adr
Sv:
	dk = ads
	dl = h1
	goto Gf
Sd:
	adh = 1073742084
	goto Se
Sf:
	x = adg
	goto Sg
fO:
	A = ado
	goto g
Sn:
	ado = x | 16
	goto fO
Sm:
	base.Wasm_trap_unreachable()
	for {
	}
Sk:
	A = x | 16
	goto g
Sl:
	if n&l&64 != 0 {
		goto Sw
	}
	wd = x
Sx:
	if (dc|dd)&958 != 0 {
		goto Sy
	}
	adn = wd
Sz:
	A = adn
	goto g
Sj:
	A = x | 16
	goto g
Si:
	adm = 32
	if base.B2i32(dd != adm)&base.B2i32(dc != adm) == 0 {
		goto SA
	}
	A = x | 48
	goto g
Sh:
	if dd != 16 {
		goto fQ
	}
	if dc != 16 {
		goto fQ
	}
	if h1 < 0 {
		goto em
	}
	bk0 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	wc = bk0 + h1*24
	bk1 = int32(*(*uint8)(unsafe.Add(a, uint32(wc)+4)))
	if bk1&1 == 0 {
		goto em
	}
	bk2 = int32(*(*uint8)(unsafe.Add(a, uint32(wc)+16)))
	if bk2 != 0 {
		goto em
	}
	bk3 = int32(*(*uint8)(unsafe.Add(a, uint32(wc)+17)))
	if bk3 != 1 {
		goto SB
	}
em:
	A = x | 48
	goto g
fP:
	adk = 32
	if base.B2i32(dd != adk)&base.B2i32(dc != adk) == 0 {
		goto SC
	}
	if dd != 128 {
		goto fR
	}
	if dc != 128 {
		goto fR
	}
	A = v9&553646080 | x | 1073741952
	goto g
SC:
	A = x | 32
	goto g
fR:
	if n&l&128 != 0 {
		A = v9&553646080 | x | 1073742000
		goto g
	}
	A = x | 48
	goto g
fQ:
	adl = 32
	if base.B2i32(dd != adl)&base.B2i32(dc != adl) == 0 {
		goto SD
	}
	A = x | 48
	goto g
SB:
	A = x | 16
	goto g
SD:
	A = x | 32
	goto g
SA:
	A = x | 32
	goto g
Sw:
	wd = x | -1073741760
	goto Sx
Sy:
	adn = wd | 16
	goto Sz
So:
	we = adq
	goto Sp
Sq:
	h2 = adq
	goto Sr
Ss:
	adr = h2 | -2147483648
	goto St
Su:
	ads = h2
	goto Sv
FY:
	adu = 1073742084
	goto FZ
F0:
	D = adt
	goto F1
F6:
	E = -1073741760
	goto h
F8:
	base.Wasm_trap_unreachable()
	for {
	}
F5:
	E = D | 16
	goto h
F7:
	if n&l&64 != 0 {
		goto SE
	}
	wh = D
SF:
	if (de|df)&958 != 0 {
		goto SG
	}
	adA = wh
SH:
	E = adA
	goto h
F4:
	E = D | 16
	goto h
F3:
	adz = 32
	if base.B2i32(df != adz)&base.B2i32(de != adz) == 0 {
		goto SI
	}
	E = D | 48
	goto h
F2:
	if df != 16 {
		goto fS
	}
	if de != 16 {
		goto fS
	}
	E = D | 48
	goto h
fw:
	adx = 32
	if base.B2i32(df != adx)&base.B2i32(de != adx) == 0 {
		goto SJ
	}
	if df != 128 {
		goto fT
	}
	if de != 128 {
		goto fT
	}
	E = wf&553646080 | D | 1073741952
	goto h
SJ:
	E = D | 32
	goto h
fT:
	if n&l&128 != 0 {
		E = wf&553646080 | D | 1073742000
		goto h
	}
	E = D | 48
	goto h
fS:
	ady = 32
	if base.B2i32(df != ady)&base.B2i32(de != ady) != 0 {
		E = D | 48
		goto h
	}
	E = D | 32
	goto h
SI:
	E = D | 32
	goto h
SE:
	wh = D | -1073741760
	goto SF
SG:
	adA = wh | 16
	goto SH
F9:
	wi = adC
	goto Ga
Gb:
	v = adC
	goto Gc
Ge:
	blW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if blW != 8 {
		o = v
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bB < 0 {
		goto a3
	}
	if p&1024 != 0 {
		goto SK
	}
	ll = p&1280 | -1073741824
SL:
	afa = h + bB<<5
	blX = *(*int32)(unsafe.Add(a, uint32(afa)))
	blY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if blX < blY {
		goto SM
	}
	afi = d + bB*24
	afj = *(*int32)(unsafe.Add(a, uint32(afi)))
	if afj == ll {
		goto a3
	}
	wI = ll
	afk = afj
	afl = afi
SN:
	if afk&(wI^-1) != 0 {
		goto SO
	}
	*(*int32)(unsafe.Add(a, uint32(afl))) = wI
	bl1 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	afm = bl1 + bB<<5
	afn = *(*int32)(unsafe.Add(a, uint32(afm)+20))
	if afn == 0 {
		goto en
	}
	dj = afn
SP:
	afo = *(*int32)(unsafe.Add(a, uint32(dj)+44))
	afp = l3 + int32(uint32(afo)>>3)&536870908
	bl2 = *(*int32)(unsafe.Add(a, uint32(afp)))
	*(*int32)(unsafe.Add(a, uint32(afp))) = int32(int64(bl2) | int64(int32(1)<<(uint(afo)%32)))
	bl3 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if bl3 < 0 {
		goto SQ
	}
	bl9 = *(*int32)(unsafe.Add(a, uint32(dj)+56))
	aft = bl9
SR:
	afu = *(*int32)(unsafe.Add(a, uint32(aft)))
	if afu != 0 {
		dj = afu
		goto SP
	}
en:
	afv = *(*int32)(unsafe.Add(a, uint32(afm)+12))
	if 0 <= afv {
		goto SS
	}
a3:
	afL = *(*int32)(unsafe.Add(a, uint32(e)))
	if afL < 0 {
		goto eo
	}
	wR = d + afL*24
	bmo = int32(*(*uint8)(unsafe.Add(a, uint32(wR)+1)))
	if bmo&1 == 0 {
		goto eo
	}
	lo = *(*int32)(unsafe.Add(a, uint32(wR)+20))
	if lo == 0 {
		goto eo
	}
	wS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h7 = d + wS*24
	bmp = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+1)))
	if bmp&4 != 0 {
		wU = wS
		goto fU
	}
	if wS < 0 {
		o = v
		goto e
	}
	bmq = int32(*(*uint8)(unsafe.Add(a, uint32(lo)+16)))
	wT = 0
	bmr = int32(*(*uint8)(unsafe.Add(a, uint32(wR)+4)))
	afM = 2
	afN = base.B2i32(bmq&32 == wT) & int32(uint32(bmr&afM)>>1)
	bms = *(*int32)(unsafe.Add(a, uint32(h7)+20))
	afO = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+4)))
	if afN^base.B2i32(afO&afM == wT) != 0 {
		goto ST
	}
	afP = wT
SU:
	if afP != 0 {
		o = v
		goto e
	}
	if afN != 0 {
		goto SV
	}
	afQ = 0
SW:
	bmt = afO&253 | afQ
	*(*uint8)(unsafe.Add(a, uint32(h7)+4)) = uint8(bmt)
	*(*int32)(unsafe.Add(a, uint32(h7)+20)) = lo
	bmu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h9 = v
	co = bmu
	goto aL
Gd:
	bk5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if bk5 != 8 {
		o = v
		goto e
	}
	adD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if adD == 1 {
		goto SX
	}
	aei = -486539265
	aej = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aej == 0 {
		dh = aei
		goto K
	}
	aek = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aek < 0 {
		dh = aei
		goto K
	}
	bli = *(*int32)(unsafe.Add(a, uint32(aej+aek*24)))
	dh = bli
K:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bA < 0 {
		goto a4
	}
	if p&7 != 0 {
		goto SY
	}
	ld = p & 1073741823
SZ:
	if ld&192 != 0 {
		goto S0
	}
	le = ld
S1:
	if le&768 != 0 {
		goto S2
	}
	lf = le
S3:
	if lf&128 != 0 {
		goto S4
	}
	wt = lf
S5:
	ael = wt & -268435457
	if wt&1024 != 0 {
		goto S6
	}
	h5 = ael
S7:
	if h5&1073741824 != 0 {
		goto S8
	}
	aem = h5
S9:
	aen = h + bA<<5
	aeo = *(*int32)(unsafe.Add(a, uint32(aen)))
	blk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(blk) <= uint32(aeo) {
		goto Ta
	}
	ff = aem
Tb:
	bll = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aeo < bll {
		goto Tc
	}
	aeA = d + bA*24
	aeB = *(*int32)(unsafe.Add(a, uint32(aeA)))
	if aeB == ff {
		goto a4
	}
	wv = ff
	aeC = aeB
	aeD = aeA
Td:
	if aeC&(wv^-1) != 0 {
		goto Te
	}
	*(*int32)(unsafe.Add(a, uint32(aeD))) = wv
	blo = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aeE = blo + bA<<5
	aeF = *(*int32)(unsafe.Add(a, uint32(aeE)+20))
	if aeF == 0 {
		goto ep
	}
	di = aeF
Tf:
	aeG = *(*int32)(unsafe.Add(a, uint32(di)+44))
	aeH = l3 + int32(uint32(aeG)>>3)&536870908
	blp = *(*int32)(unsafe.Add(a, uint32(aeH)))
	*(*int32)(unsafe.Add(a, uint32(aeH))) = int32(int64(blp) | int64(int32(1)<<(uint(aeG)%32)))
	blq = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if blq < 0 {
		goto Tg
	}
	blw = *(*int32)(unsafe.Add(a, uint32(di)+56))
	aeL = blw
Th:
	aeM = *(*int32)(unsafe.Add(a, uint32(aeL)))
	if aeM != 0 {
		di = aeM
		goto Tf
	}
ep:
	aeN = *(*int32)(unsafe.Add(a, uint32(aeE)+12))
	if 0 <= aeN {
		goto Ti
	}
a4:
	ae3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae3 < 0 {
		goto eq
	}
	wE = d + ae3*24
	blL = int32(*(*uint8)(unsafe.Add(a, uint32(wE)+1)))
	if blL&1 == 0 {
		goto eq
	}
	lj = *(*int32)(unsafe.Add(a, uint32(wE)+20))
	if lj == 0 {
		goto eq
	}
	wF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h6 = d + wF*24
	blM = int32(*(*uint8)(unsafe.Add(a, uint32(h6)+1)))
	if blM&4 != 0 {
		wH = wF
		goto fV
	}
	if wF < 0 {
		o = v
		goto e
	}
	blN = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+16)))
	wG = 0
	blO = int32(*(*uint8)(unsafe.Add(a, uint32(wE)+4)))
	ae4 = 2
	ae5 = base.B2i32(blN&32 == wG) & int32(uint32(blO&ae4)>>1)
	blP = *(*int32)(unsafe.Add(a, uint32(h6)+20))
	ae6 = int32(*(*uint8)(unsafe.Add(a, uint32(h6)+4)))
	if ae5^base.B2i32(ae6&ae4 == wG) != 0 {
		goto Tj
	}
	ae7 = wG
Tk:
	if ae7 != 0 {
		o = v
		goto e
	}
	if ae5 != 0 {
		goto Tl
	}
	ae8 = 0
Tm:
	blQ = ae6&253 | ae8
	*(*uint8)(unsafe.Add(a, uint32(h6)+4)) = uint8(blQ)
	*(*int32)(unsafe.Add(a, uint32(h6)+20)) = lj
	blR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h9 = v
	co = blR
	goto aL
SX:
	bk6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bk6&2 != 0 {
		goto Tn
	}
	bk8 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bk9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h3 = bk8 + bk9<<4
To:
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(h3)+8)))
	switch wj - 7 {
	case 0:
		goto Tp
	default:
	case 4:
		dh = -521143298
		goto K
	}
	aeg = int32(1) << (uint(wj) % 32)
	blh = int32(*(*uint8)(unsafe.Add(a, uint32(h3)+9)))
	if blh != 0 {
		goto Tq
	}
	if wj == 6 {
		goto Tr
	}
	aeh = aeg
Ts:
	dh = aeh
	goto K
Tp:
	bla = int32(*(*uint8)(unsafe.Add(a, uint32(h3)+9)))
	if bla != 0 {
		goto Tt
	}
	dg = -2147483520
Tu:
	fb = *(*int32)(unsafe.Add(a, uint32(h3)))
	blb = *(*int32)(unsafe.Add(a, uint32(fb)+24))
	if blb == 0 {
		goto Tv
	}
	blc = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+8)))
	if blc&4 != 0 {
		goto Tw
	}
	ad3 = *(*int32)(unsafe.Add(a, uint32(fb)+20))
	if ad3 == 0 {
		fe = dg
		goto ac
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(fb)+16))
	wo = 24
	ad4 = ad3 * wo
	ad5 = ad4 - wo
	bld = base.I32_div_u_s(ad5, wo)
	if bld&1 != 0 {
		goto Tx
	}
	ad6 = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+8)))
	if ad6 != 0 {
		goto Ty
	}
	ad8 = dg
Tz:
	wp = ad8
	ad9 = h4 + 24
TA:
	if uint32(ad5) < 24 {
		fe = wp
		goto ac
	}
	fd = ad9
	wq = wp
TB:
	aea = int32(*(*uint8)(unsafe.Add(a, uint32(fd+8))))
	if aea != 0 {
		goto TC
	}
	wr = wq
TD:
	aec = int32(*(*uint8)(unsafe.Add(a, uint32(fd+32))))
	if aec != 0 {
		goto TE
	}
	ws = wr
TF:
	aee = fd + 48
	if aee != h4+ad4 {
		fd = aee
		wq = ws
		goto TB
	}
	fe = ws
ac:
	aef = fe
TG:
	dh = aef
	goto K
Tn:
	bk7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h3 = bk7
	goto To
Tt:
	dg = -1073741696
	goto Tu
Tv:
	aef = dg | 536870912
	goto TG
Tw:
	wk = dg | 2097152
	adE = *(*int32)(unsafe.Add(a, uint32(fb)+20))
	if adE == 0 {
		fe = wk
		goto ac
	}
	wl = *(*int32)(unsafe.Add(a, uint32(fb)+16))
	adF = 4
	adG = adE << (uint(adF) % 32)
	adH = adG - 16
	adI = (int32(uint32(adH)>>(uint(adF)%32)) + 1) & 3
	if adI == 0 {
		goto TH
	}
	wm = wl
	adJ = adI << 4
	adK = wk
TI:
	adL = int32(*(*uint8)(unsafe.Add(a, uint32(wm+8))))
	if adL != 0 {
		goto TJ
	}
	adM = 0
TK:
	adN = adM | adK
	adO = 16
	adP = wm + adO
	adQ = adJ - adO
	if adQ != 0 {
		wm = adP
		adJ = adQ
		adK = adN
		goto TI
	}
	adR = adP
	wn = adN
TL:
	if uint32(adH) < 48 {
		fe = wn
		goto ac
	}
	fc = adR
	adS = wn
TM:
	adT = int32(*(*uint8)(unsafe.Add(a, uint32(fc+56))))
	if adT != 0 {
		goto TN
	}
	adU = 0
TO:
	adV = int32(*(*uint8)(unsafe.Add(a, uint32(fc+40))))
	if adV != 0 {
		goto TP
	}
	adW = 0
TQ:
	adX = int32(*(*uint8)(unsafe.Add(a, uint32(fc+24))))
	if adX != 0 {
		goto TR
	}
	adY = 0
TS:
	adZ = int32(*(*uint8)(unsafe.Add(a, uint32(fc+8))))
	if adZ != 0 {
		goto TT
	}
	ad0 = 0
TU:
	ad1 = adU | (adW | (adY | (ad0 | adS)))
	ad2 = fc - -64
	if ad2 != wl+adG {
		fc = ad2
		adS = ad1
		goto TM
	}
	fe = ad1
	goto ac
TH:
	adR = wl
	wn = wk
	goto TL
TJ:
	adM = int32(1024) << (uint(adL) % 32)
	goto TK
TN:
	adU = int32(1024) << (uint(adT) % 32)
	goto TO
TP:
	adW = int32(1024) << (uint(adV) % 32)
	goto TQ
TR:
	adY = int32(1024) << (uint(adX) % 32)
	goto TS
TT:
	ad0 = int32(1024) << (uint(adZ) % 32)
	goto TU
Tx:
	wp = dg
	ad9 = h4
	goto TA
Ty:
	ble = *(*int32)(unsafe.Add(a, uint32(h4)+20))
	if ble != 0 {
		goto TV
	}
	ad7 = 4194304
TW:
	ad8 = int32(int64(int32(1024)<<(uint(ad6)%32))|int64(ad7)) | dg
	goto Tz
TV:
	ad7 = 8388608
	goto TW
TC:
	blf = *(*int32)(unsafe.Add(a, uint32(fd+20)))
	if blf != 0 {
		goto TX
	}
	aeb = 4194304
TY:
	wr = int32(int64(int32(1024)<<(uint(aea)%32))|int64(aeb)) | wq
	goto TD
TX:
	aeb = 8388608
	goto TY
TE:
	blg = *(*int32)(unsafe.Add(a, uint32(fd+44)))
	if blg != 0 {
		goto TZ
	}
	aed = 4194304
T0:
	ws = int32(int64(int32(1024)<<(uint(aec)%32))|int64(aed)) | wr
	goto TF
TZ:
	aed = 8388608
	goto T0
Tq:
	dh = int32(int64(aeg) | int64(int32(-1073741824)))
	goto K
Tr:
	aeh = -2147483584
	goto Ts
SY:
	ld = p&1073741688 | 1073741952
	goto SZ
S0:
	le = ld | 1073741824
	goto S1
S2:
	lf = le | -1073741824
	goto S3
S4:
	blj = Fn9389(m, p, dh, v, adD)
	a = m.M
	wt = blj | lf
	goto S5
S6:
	h5 = ael | -520094722
	goto S7
S8:
	aem = h5 | -2147483648
	goto S9
Ta:
	ff = h5
	goto Tb
Tc:
	aep = d + bA*24
	aeq = *(*int32)(unsafe.Add(a, uint32(aep)))
	blm = int32(*(*uint8)(unsafe.Add(a, uint32(aen)+28)))
	aer = 2
	aes = int32(uint32(blm)>>(uint(aer)%32)) & 3
	if aes == aer {
		goto T1
	}
	aet = -520093697
T2:
	if aes != 0 {
		goto T3
	}
	aeu = 0
T4:
	if ff&-2147482624 != 0 {
		goto T5
	}
	lg = ff
T6:
	aev = lg | -2147483648
	aew = 1073741888
	if lg&aew == aew {
		goto T7
	}
	wu = lg
T8:
	aex = 1073742080
	if wu&aex == aex {
		goto T9
	}
	aey = wu
Ua:
	aez = aeu | aey
	if aeq != aez {
		wv = aez
		aeC = aeq
		aeD = aep
		goto Td
	}
	goto a4
T1:
	aet = -1067384704
	goto T2
T3:
	aeu = aet
	goto T4
T5:
	lg = ff | -1073741824
	goto T6
T7:
	wu = aev
	goto T8
T9:
	aey = aev
	goto Ua
Te:
	Fn9384(m, l0, l2, bA)
	a = m.M
	bln = m.ExcPending
	if bln != 0 {
		goto b
	}
	goto c
Tg:
	blr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bls = *(*int32)(unsafe.Add(a, uint32(di)+48))
	aeI = *(*int32)(unsafe.Add(a, uint32(blr+bls*56)+20))
	if aeI == 0 {
		goto ep
	}
	blt = *(*int32)(unsafe.Add(a, uint32(di)+64))
	aeJ = aeI
	lh = 0
Ub:
	blu = *(*int32)(unsafe.Add(a, uint32(blt+lh)))
	if bA == blu {
		blv = *(*int32)(unsafe.Add(a, uint32(di)+56))
		aeL = blv + lh
		goto Th
	}
	aeK = aeJ - 1
	if aeK != 0 {
		aeJ = aeK
		lh = lh + 4
		goto Ub
	}
	goto ep
Ti:
	aeO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	blx = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	li = aeN
Uc:
	af = blx + li*36
	ww = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if 0 <= ww {
		goto Ud
	}
Ue:
	wx = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if 0 <= wx {
		goto Uf
	}
Ug:
	wy = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if 0 <= wy {
		goto Uh
	}
Ui:
	blB = int32(*(*uint8)(unsafe.Add(a, uint32(aeO+li*28)+24)))
	if blB == 137 {
		goto Uj
	}
	aeV = li + 1
	blE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(blE) <= uint32(aeV) {
		goto a5
	}
	blF = int32(*(*uint8)(unsafe.Add(a, uint32(aeO+aeV*28)+24)))
	if blF != 137 {
		goto a5
	}
	wB = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if 0 <= wB {
		goto Uk
	}
Ul:
	wC = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if 0 <= wC {
		goto Um
	}
Un:
	aeY = *(*int32)(unsafe.Add(a, uint32(af)+52))
	if aeY < 0 {
		goto a5
	}
	wD = aeY
Uo:
	aeZ = l3 + int32(uint32(wD)>>3)&536870908
	blI = *(*int32)(unsafe.Add(a, uint32(aeZ)))
	*(*int32)(unsafe.Add(a, uint32(aeZ))) = int32(int64(blI) | int64(int32(1)<<(uint(wD)%32)))
a5:
	blJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bA != blJ {
		goto Up
	}
	ae1 = 24
Uq:
	ae2 = *(*int32)(unsafe.Add(a, uint32(ae1+af)))
	if 0 <= ae2 {
		li = ae2
		goto Uc
	}
	goto a4
Ud:
	aeP = l3 + int32(uint32(ww)>>3)&536870908
	bly = *(*int32)(unsafe.Add(a, uint32(aeP)))
	*(*int32)(unsafe.Add(a, uint32(aeP))) = int32(int64(bly) | int64(int32(1)<<(uint(ww)%32)))
	goto Ue
Uf:
	aeQ = l3 + int32(uint32(wx)>>3)&536870908
	blz = *(*int32)(unsafe.Add(a, uint32(aeQ)))
	*(*int32)(unsafe.Add(a, uint32(aeQ))) = int32(int64(blz) | int64(int32(1)<<(uint(wx)%32)))
	goto Ug
Uh:
	aeR = l3 + int32(uint32(wy)>>3)&536870908
	blA = *(*int32)(unsafe.Add(a, uint32(aeR)))
	*(*int32)(unsafe.Add(a, uint32(aeR))) = int32(int64(blA) | int64(int32(1)<<(uint(wy)%32)))
	goto Ui
Uj:
	wz = *(*int32)(unsafe.Add(a, uint32(af-16)))
	if 0 <= wz {
		goto Ur
	}
Us:
	wA = *(*int32)(unsafe.Add(a, uint32(af-24)))
	if 0 <= wA {
		goto Ut
	}
Uu:
	aeU = *(*int32)(unsafe.Add(a, uint32(af-20)))
	if 0 <= aeU {
		wD = aeU
		goto Uo
	}
	goto a5
Ur:
	aeS = l3 + int32(uint32(wz)>>3)&536870908
	blC = *(*int32)(unsafe.Add(a, uint32(aeS)))
	*(*int32)(unsafe.Add(a, uint32(aeS))) = int32(int64(blC) | int64(int32(1)<<(uint(wz)%32)))
	goto Us
Ut:
	aeT = l3 + int32(uint32(wA)>>3)&536870908
	blD = *(*int32)(unsafe.Add(a, uint32(aeT)))
	*(*int32)(unsafe.Add(a, uint32(aeT))) = int32(int64(blD) | int64(int32(1)<<(uint(wA)%32)))
	goto Uu
Uk:
	aeW = l3 + int32(uint32(wB)>>3)&536870908
	blG = *(*int32)(unsafe.Add(a, uint32(aeW)))
	*(*int32)(unsafe.Add(a, uint32(aeW))) = int32(int64(blG) | int64(int32(1)<<(uint(wB)%32)))
	goto Ul
Um:
	aeX = l3 + int32(uint32(wC)>>3)&536870908
	blH = *(*int32)(unsafe.Add(a, uint32(aeX)))
	*(*int32)(unsafe.Add(a, uint32(aeX))) = int32(int64(blH) | int64(int32(1)<<(uint(wC)%32)))
	goto Un
Up:
	blK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if blK == bA {
		goto Uv
	}
	ae0 = 32
Uw:
	ae1 = ae0
	goto Uq
Uv:
	ae0 = 28
	goto Uw
fV:
	if wH < 0 {
		o = v
		goto e
	}
	lk = d + wH*24
	ae9 = int32(*(*uint8)(unsafe.Add(a, uint32(lk)+4)))
	blT = *(*int32)(unsafe.Add(a, uint32(lk)+20))
	if blT|ae9&2 == 0 {
		o = v
		goto e
	}
	blU = ae9 & 253
	*(*uint8)(unsafe.Add(a, uint32(lk)+4)) = uint8(blU)
	*(*int32)(unsafe.Add(a, uint32(lk)+20)) = 0
	blV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h9 = v
	co = blV
	goto aL
eq:
	blS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	wH = blS
	goto fV
Tj:
	ae7 = base.B2i32(lj == blP)
	goto Tk
Tl:
	ae8 = 2
	goto Tm
SK:
	ll = -520093698
	goto SL
SM:
	afb = d + bB*24
	afc = *(*int32)(unsafe.Add(a, uint32(afb)))
	blZ = int32(*(*uint8)(unsafe.Add(a, uint32(afa)+28)))
	afd = 2
	afe = int32(uint32(blZ)>>(uint(afd)%32)) & 3
	if afe == afd {
		goto Ux
	}
	aff = 553648127
Uy:
	if afe != 0 {
		goto Uz
	}
	afg = 0
UA:
	afh = afg | ll
	if afc != afh {
		wI = afh
		afk = afc
		afl = afb
		goto SN
	}
	goto a3
Ux:
	aff = 6357120
	goto Uy
Uz:
	afg = aff
	goto UA
SO:
	Fn9384(m, l0, l2, bB)
	a = m.M
	bl0 = m.ExcPending
	if bl0 != 0 {
		goto b
	}
	goto c
SQ:
	bl4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bl5 = *(*int32)(unsafe.Add(a, uint32(dj)+48))
	afq = *(*int32)(unsafe.Add(a, uint32(bl4+bl5*56)+20))
	if afq == 0 {
		goto en
	}
	bl6 = *(*int32)(unsafe.Add(a, uint32(dj)+64))
	afr = afq
	lm = 0
UB:
	bl7 = *(*int32)(unsafe.Add(a, uint32(bl6+lm)))
	if bB == bl7 {
		bl8 = *(*int32)(unsafe.Add(a, uint32(dj)+56))
		aft = bl8 + lm
		goto SR
	}
	afs = afr - 1
	if afs != 0 {
		afr = afs
		lm = lm + 4
		goto UB
	}
	goto en
SS:
	afw = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bma = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ln = afv
UC:
	ag = bma + ln*36
	wJ = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if 0 <= wJ {
		goto UD
	}
UE:
	wK = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if 0 <= wK {
		goto UF
	}
UG:
	wL = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if 0 <= wL {
		goto UH
	}
UI:
	bme = int32(*(*uint8)(unsafe.Add(a, uint32(afw+ln*28)+24)))
	if bme == 137 {
		goto UJ
	}
	afD = ln + 1
	bmh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bmh) <= uint32(afD) {
		goto a6
	}
	bmi = int32(*(*uint8)(unsafe.Add(a, uint32(afw+afD*28)+24)))
	if bmi != 137 {
		goto a6
	}
	wO = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if 0 <= wO {
		goto UK
	}
UL:
	wP = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if 0 <= wP {
		goto UM
	}
UN:
	afG = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	if afG < 0 {
		goto a6
	}
	wQ = afG
UO:
	afH = l3 + int32(uint32(wQ)>>3)&536870908
	bml = *(*int32)(unsafe.Add(a, uint32(afH)))
	*(*int32)(unsafe.Add(a, uint32(afH))) = int32(int64(bml) | int64(int32(1)<<(uint(wQ)%32)))
a6:
	bmm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bB != bmm {
		goto UP
	}
	afJ = 24
UQ:
	afK = *(*int32)(unsafe.Add(a, uint32(afJ+ag)))
	if 0 <= afK {
		ln = afK
		goto UC
	}
	goto a3
UD:
	afx = l3 + int32(uint32(wJ)>>3)&536870908
	bmb = *(*int32)(unsafe.Add(a, uint32(afx)))
	*(*int32)(unsafe.Add(a, uint32(afx))) = int32(int64(bmb) | int64(int32(1)<<(uint(wJ)%32)))
	goto UE
UF:
	afy = l3 + int32(uint32(wK)>>3)&536870908
	bmc = *(*int32)(unsafe.Add(a, uint32(afy)))
	*(*int32)(unsafe.Add(a, uint32(afy))) = int32(int64(bmc) | int64(int32(1)<<(uint(wK)%32)))
	goto UG
UH:
	afz = l3 + int32(uint32(wL)>>3)&536870908
	bmd = *(*int32)(unsafe.Add(a, uint32(afz)))
	*(*int32)(unsafe.Add(a, uint32(afz))) = int32(int64(bmd) | int64(int32(1)<<(uint(wL)%32)))
	goto UI
UJ:
	wM = *(*int32)(unsafe.Add(a, uint32(ag-16)))
	if 0 <= wM {
		goto UR
	}
US:
	wN = *(*int32)(unsafe.Add(a, uint32(ag-24)))
	if 0 <= wN {
		goto UT
	}
UU:
	afC = *(*int32)(unsafe.Add(a, uint32(ag-20)))
	if 0 <= afC {
		wQ = afC
		goto UO
	}
	goto a6
UR:
	afA = l3 + int32(uint32(wM)>>3)&536870908
	bmf = *(*int32)(unsafe.Add(a, uint32(afA)))
	*(*int32)(unsafe.Add(a, uint32(afA))) = int32(int64(bmf) | int64(int32(1)<<(uint(wM)%32)))
	goto US
UT:
	afB = l3 + int32(uint32(wN)>>3)&536870908
	bmg = *(*int32)(unsafe.Add(a, uint32(afB)))
	*(*int32)(unsafe.Add(a, uint32(afB))) = int32(int64(bmg) | int64(int32(1)<<(uint(wN)%32)))
	goto UU
UK:
	afE = l3 + int32(uint32(wO)>>3)&536870908
	bmj = *(*int32)(unsafe.Add(a, uint32(afE)))
	*(*int32)(unsafe.Add(a, uint32(afE))) = int32(int64(bmj) | int64(int32(1)<<(uint(wO)%32)))
	goto UL
UM:
	afF = l3 + int32(uint32(wP)>>3)&536870908
	bmk = *(*int32)(unsafe.Add(a, uint32(afF)))
	*(*int32)(unsafe.Add(a, uint32(afF))) = int32(int64(bmk) | int64(int32(1)<<(uint(wP)%32)))
	goto UN
UP:
	bmn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bmn == bB {
		goto UV
	}
	afI = 32
UW:
	afJ = afI
	goto UQ
UV:
	afI = 28
	goto UW
fU:
	if wU < 0 {
		o = v
		goto e
	}
	lp = d + wU*24
	afR = int32(*(*uint8)(unsafe.Add(a, uint32(lp)+4)))
	bmw = *(*int32)(unsafe.Add(a, uint32(lp)+20))
	if bmw|afR&2 == 0 {
		o = v
		goto e
	}
	bmx = afR & 253
	*(*uint8)(unsafe.Add(a, uint32(lp)+4)) = uint8(bmx)
	*(*int32)(unsafe.Add(a, uint32(lp)+20)) = 0
	bmy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h9 = v
	co = bmy
	goto aL
eo:
	bmv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	wU = bmv
	goto fU
ST:
	afP = base.B2i32(lo == bms)
	goto SU
SV:
	afQ = 2
	goto SW
Gg:
	h8 = afS | -520094722
	goto Gh
Gi:
	afT = h8 | -2147483648
	goto Gj
Gk:
	fg = h8
	goto Gl
Gm:
	afW = d + dl*24
	afX = *(*int32)(unsafe.Add(a, uint32(afW)))
	bmC = int32(*(*uint8)(unsafe.Add(a, uint32(afU)+28)))
	afY = 2
	afZ = int32(uint32(bmC)>>(uint(afY)%32)) & 3
	if afZ == afY {
		goto UX
	}
	af0 = -520093697
UY:
	if afZ != 0 {
		goto UZ
	}
	af1 = 0
U0:
	if fg&-2147482624 != 0 {
		goto U1
	}
	lq = fg
U2:
	af2 = lq | -2147483648
	af3 = 1073741888
	if lq&af3 == af3 {
		goto U3
	}
	wV = lq
U4:
	af4 = 1073742080
	if wV&af4 == af4 {
		goto U5
	}
	af5 = wV
U6:
	af6 = af1 | af5
	if afX != af6 {
		wW = af6
		af9 = afX
		aga = afW
		goto Gn
	}
	o = dk
	goto e
UX:
	af0 = -1067384704
	goto UY
UZ:
	af1 = af0
	goto U0
U1:
	lq = fg | -1073741824
	goto U2
U3:
	wV = af2
	goto U4
U5:
	af5 = af2
	goto U6
Go:
	Fn9384(m, l0, l2, dl)
	a = m.M
	bmD = m.ExcPending
	if bmD != 0 {
		goto b
	}
	goto c
Gq:
	bmH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bmI = *(*int32)(unsafe.Add(a, uint32(dm)+48))
	agf = *(*int32)(unsafe.Add(a, uint32(bmH+bmI*56)+20))
	if agf == 0 {
		goto dS
	}
	bmJ = *(*int32)(unsafe.Add(a, uint32(dm)+64))
	agg = agf
	lr = 0
U7:
	bmK = *(*int32)(unsafe.Add(a, uint32(bmJ+lr)))
	if co == bmK {
		bmL = *(*int32)(unsafe.Add(a, uint32(dm)+56))
		agi = bmL + lr
		goto Gr
	}
	agh = agg - 1
	if agh != 0 {
		agg = agh
		lr = lr + 4
		goto U7
	}
	goto dS
Gs:
	agl = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bmN = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ls = agk
U8:
	ah = bmN + ls*36
	wX = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if 0 <= wX {
		goto U9
	}
Va:
	wY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if 0 <= wY {
		goto Vb
	}
Vc:
	wZ = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if 0 <= wZ {
		goto Vd
	}
Ve:
	bmR = int32(*(*uint8)(unsafe.Add(a, uint32(agl+ls*28)+24)))
	if bmR == 137 {
		goto Vf
	}
	ags = ls + 1
	bmU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bmU) <= uint32(ags) {
		goto a7
	}
	bmV = int32(*(*uint8)(unsafe.Add(a, uint32(agl+ags*28)+24)))
	if bmV != 137 {
		goto a7
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	if 0 <= w2 {
		goto Vg
	}
Vh:
	w3 = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if 0 <= w3 {
		goto Vi
	}
Vj:
	agv = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	if agv < 0 {
		goto a7
	}
	w4 = agv
Vk:
	agw = l3 + int32(uint32(w4)>>3)&536870908
	bmY = *(*int32)(unsafe.Add(a, uint32(agw)))
	*(*int32)(unsafe.Add(a, uint32(agw))) = int32(int64(bmY) | int64(int32(1)<<(uint(w4)%32)))
a7:
	bmZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if co != bmZ {
		goto Vl
	}
	agy = 24
Vm:
	agz = *(*int32)(unsafe.Add(a, uint32(agy+ah)))
	if 0 <= agz {
		ls = agz
		goto U8
	}
	goto Gt
U9:
	agm = l3 + int32(uint32(wX)>>3)&536870908
	bmO = *(*int32)(unsafe.Add(a, uint32(agm)))
	*(*int32)(unsafe.Add(a, uint32(agm))) = int32(int64(bmO) | int64(int32(1)<<(uint(wX)%32)))
	goto Va
Vb:
	agn = l3 + int32(uint32(wY)>>3)&536870908
	bmP = *(*int32)(unsafe.Add(a, uint32(agn)))
	*(*int32)(unsafe.Add(a, uint32(agn))) = int32(int64(bmP) | int64(int32(1)<<(uint(wY)%32)))
	goto Vc
Vd:
	ago = l3 + int32(uint32(wZ)>>3)&536870908
	bmQ = *(*int32)(unsafe.Add(a, uint32(ago)))
	*(*int32)(unsafe.Add(a, uint32(ago))) = int32(int64(bmQ) | int64(int32(1)<<(uint(wZ)%32)))
	goto Ve
Vf:
	w0 = *(*int32)(unsafe.Add(a, uint32(ah-16)))
	if 0 <= w0 {
		goto Vn
	}
Vo:
	w1 = *(*int32)(unsafe.Add(a, uint32(ah-24)))
	if 0 <= w1 {
		goto Vp
	}
Vq:
	agr = *(*int32)(unsafe.Add(a, uint32(ah-20)))
	if 0 <= agr {
		w4 = agr
		goto Vk
	}
	goto a7
Vn:
	agp = l3 + int32(uint32(w0)>>3)&536870908
	bmS = *(*int32)(unsafe.Add(a, uint32(agp)))
	*(*int32)(unsafe.Add(a, uint32(agp))) = int32(int64(bmS) | int64(int32(1)<<(uint(w0)%32)))
	goto Vo
Vp:
	agq = l3 + int32(uint32(w1)>>3)&536870908
	bmT = *(*int32)(unsafe.Add(a, uint32(agq)))
	*(*int32)(unsafe.Add(a, uint32(agq))) = int32(int64(bmT) | int64(int32(1)<<(uint(w1)%32)))
	goto Vq
Vg:
	agt = l3 + int32(uint32(w2)>>3)&536870908
	bmW = *(*int32)(unsafe.Add(a, uint32(agt)))
	*(*int32)(unsafe.Add(a, uint32(agt))) = int32(int64(bmW) | int64(int32(1)<<(uint(w2)%32)))
	goto Vh
Vi:
	agu = l3 + int32(uint32(w3)>>3)&536870908
	bmX = *(*int32)(unsafe.Add(a, uint32(agu)))
	*(*int32)(unsafe.Add(a, uint32(agu))) = int32(int64(bmX) | int64(int32(1)<<(uint(w3)%32)))
	goto Vj
Vl:
	bm0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bm0 == co {
		goto Vr
	}
	agx = 32
Vs:
	agy = agx
	goto Vm
Vr:
	agx = 28
	goto Vs
Gw:
	if q != 0 {
		goto Vt
	}
	bC = o | 80
	goto s
Gv:
	if q != 0 {
		goto Vu
	}
	bC = o | 80
	goto s
Gu:
	agA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if agA == 1 {
		goto Vv
	}
	ahf = -486539265
	ahg = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ahg == 0 {
		do = ahf
		goto L
	}
	ahh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ahh < 0 {
		do = ahf
		goto L
	}
	bnf = *(*int32)(unsafe.Add(a, uint32(ahg+ahh*24)))
	do = bnf
L:
	ahi = o | 2
	ahj = 0
	bng = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if bng == 1 {
		goto Vw
	}
	ahY = -486539265
	ahZ = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ahZ == 0 {
		dq = ahY
		goto M
	}
	ah0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah0 < 0 {
		dq = ahY
		goto M
	}
	bnt = *(*int32)(unsafe.Add(a, uint32(ahZ+ah0*24)))
	dq = bnt
M:
	if base.B2i32(do&384 == ahj)&base.B2i32(agA != ahj)&1 != 0 {
		goto Vx
	}
	ah1 = ahi
Vy:
	if dq&824 != 0 {
		goto Vz
	}
	lt = ah1
VA:
	if lt&1024 != 0 {
		goto VB
	}
	ah2 = lt
VC:
	bC = ah2
	goto s
Vv:
	bm3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bm3&2 != 0 {
		goto VD
	}
	bm5 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bm6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ia = bm5 + bm6<<4
VE:
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+8)))
	switch w5 - 7 {
	case 0:
		goto VF
	default:
	case 4:
		do = -521143298
		goto L
	}
	ahd = int32(1) << (uint(w5) % 32)
	bne = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+9)))
	if bne != 0 {
		do = ahd
		goto L
	}
	if w5 == 6 {
		goto VG
	}
	ahe = ahd
VH:
	do = ahe
	goto L
VF:
	bm7 = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+9)))
	if bm7 != 0 {
		goto VI
	}
	dn = -2147483520
VJ:
	fh = *(*int32)(unsafe.Add(a, uint32(ia)))
	bm8 = *(*int32)(unsafe.Add(a, uint32(fh)+24))
	if bm8 == 0 {
		goto VK
	}
	bm9 = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+8)))
	if bm9&4 != 0 {
		goto VL
	}
	ag0 = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	if ag0 == 0 {
		fk = dn
		goto ad
	}
	ib = *(*int32)(unsafe.Add(a, uint32(fh)+16))
	xa = 24
	ag1 = ag0 * xa
	ag2 = ag1 - xa
	bna = base.I32_div_u_s(ag2, xa)
	if bna&1 != 0 {
		goto VM
	}
	ag3 = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+8)))
	if ag3 != 0 {
		goto VN
	}
	ag5 = dn
VO:
	xb = ag5
	ag6 = ib + 24
VP:
	if uint32(ag2) < 24 {
		fk = xb
		goto ad
	}
	fj = ag6
	xc = xb
VQ:
	ag7 = int32(*(*uint8)(unsafe.Add(a, uint32(fj+8))))
	if ag7 != 0 {
		goto VR
	}
	xd = xc
VS:
	ag9 = int32(*(*uint8)(unsafe.Add(a, uint32(fj+32))))
	if ag9 != 0 {
		goto VT
	}
	xe = xd
VU:
	ahb = fj + 48
	if ahb != ib+ag1 {
		fj = ahb
		xc = xe
		goto VQ
	}
	fk = xe
ad:
	ahc = fk
VV:
	do = ahc
	goto L
VD:
	bm4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ia = bm4
	goto VE
VI:
	dn = -1073741696
	goto VJ
VK:
	ahc = dn | 536870912
	goto VV
VL:
	w6 = dn | 2097152
	agB = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	if agB == 0 {
		fk = w6
		goto ad
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(fh)+16))
	agC = 4
	agD = agB << (uint(agC) % 32)
	agE = agD - 16
	agF = (int32(uint32(agE)>>(uint(agC)%32)) + 1) & 3
	if agF == 0 {
		goto VW
	}
	w8 = w7
	agG = agF << 4
	agH = w6
VX:
	agI = int32(*(*uint8)(unsafe.Add(a, uint32(w8+8))))
	if agI != 0 {
		goto VY
	}
	agJ = 0
VZ:
	agK = agJ | agH
	agL = 16
	agM = w8 + agL
	agN = agG - agL
	if agN != 0 {
		w8 = agM
		agG = agN
		agH = agK
		goto VX
	}
	agO = agM
	w9 = agK
V0:
	if uint32(agE) < 48 {
		fk = w9
		goto ad
	}
	fi = agO
	agP = w9
V1:
	agQ = int32(*(*uint8)(unsafe.Add(a, uint32(fi+56))))
	if agQ != 0 {
		goto V2
	}
	agR = 0
V3:
	agS = int32(*(*uint8)(unsafe.Add(a, uint32(fi+40))))
	if agS != 0 {
		goto V4
	}
	agT = 0
V5:
	agU = int32(*(*uint8)(unsafe.Add(a, uint32(fi+24))))
	if agU != 0 {
		goto V6
	}
	agV = 0
V7:
	agW = int32(*(*uint8)(unsafe.Add(a, uint32(fi+8))))
	if agW != 0 {
		goto V8
	}
	agX = 0
V9:
	agY = agR | (agT | (agV | (agX | agP)))
	agZ = fi - -64
	if agZ != w7+agD {
		fi = agZ
		agP = agY
		goto V1
	}
	fk = agY
	goto ad
VW:
	agO = w7
	w9 = w6
	goto V0
VY:
	agJ = int32(1024) << (uint(agI) % 32)
	goto VZ
V2:
	agR = int32(1024) << (uint(agQ) % 32)
	goto V3
V4:
	agT = int32(1024) << (uint(agS) % 32)
	goto V5
V6:
	agV = int32(1024) << (uint(agU) % 32)
	goto V7
V8:
	agX = int32(1024) << (uint(agW) % 32)
	goto V9
VM:
	xb = dn
	ag6 = ib
	goto VP
VN:
	bnb = *(*int32)(unsafe.Add(a, uint32(ib)+20))
	if bnb != 0 {
		goto Wa
	}
	ag4 = 4194304
Wb:
	ag5 = int32(int64(int32(1024)<<(uint(ag3)%32))|int64(ag4)) | dn
	goto VO
Wa:
	ag4 = 8388608
	goto Wb
VR:
	bnc = *(*int32)(unsafe.Add(a, uint32(fj+20)))
	if bnc != 0 {
		goto Wc
	}
	ag8 = 4194304
Wd:
	xd = int32(int64(int32(1024)<<(uint(ag7)%32))|int64(ag8)) | xc
	goto VS
Wc:
	ag8 = 8388608
	goto Wd
VT:
	bnd = *(*int32)(unsafe.Add(a, uint32(fj+44)))
	if bnd != 0 {
		goto We
	}
	aha = 4194304
Wf:
	xe = int32(int64(int32(1024)<<(uint(ag9)%32))|int64(aha)) | xd
	goto VU
We:
	aha = 8388608
	goto Wf
VG:
	ahe = -2147483584
	goto VH
Vw:
	bnh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bnh&2 != 0 {
		goto Wg
	}
	bnj = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bnk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ic = bnj + bnk<<4
Wh:
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+8)))
	switch xf - 7 {
	case 0:
		goto Wi
	default:
	case 4:
		dq = -521143298
		goto M
	}
	ahW = int32(1) << (uint(xf) % 32)
	bns = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+9)))
	if bns != 0 {
		dq = ahW
		goto M
	}
	if xf == 6 {
		goto Wj
	}
	ahX = ahW
Wk:
	dq = ahX
	goto M
Wg:
	bni = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ic = bni
	goto Wh
Wi:
	bnl = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+9)))
	if bnl != 0 {
		goto Wl
	}
	dp = -2147483520
Wm:
	fl = *(*int32)(unsafe.Add(a, uint32(ic)))
	bnm = *(*int32)(unsafe.Add(a, uint32(fl)+24))
	if bnm == 0 {
		goto Wn
	}
	bnn = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+8)))
	if bnn&4 != 0 {
		goto Wo
	}
	ahJ = *(*int32)(unsafe.Add(a, uint32(fl)+20))
	if ahJ == 0 {
		fo = dp
		goto ae
	}
	id = *(*int32)(unsafe.Add(a, uint32(fl)+16))
	xk = 24
	ahK = ahJ * xk
	ahL = ahK - xk
	bno = base.I32_div_u_s(ahL, xk)
	if bno&1 != 0 {
		goto Wp
	}
	ahM = int32(*(*uint8)(unsafe.Add(a, uint32(id)+8)))
	if ahM != 0 {
		goto Wq
	}
	ahO = dp
Wr:
	xl = ahO
	ahP = id + 24
Ws:
	if uint32(ahL) < 24 {
		fo = xl
		goto ae
	}
	fn = ahP
	xm = xl
Wt:
	ahQ = int32(*(*uint8)(unsafe.Add(a, uint32(fn+8))))
	if ahQ != 0 {
		goto Wu
	}
	xn = xm
Wv:
	ahS = int32(*(*uint8)(unsafe.Add(a, uint32(fn+32))))
	if ahS != 0 {
		goto Ww
	}
	xo = xn
Wx:
	ahU = fn + 48
	if ahU != id+ahK {
		fn = ahU
		xm = xo
		goto Wt
	}
	fo = xo
ae:
	ahV = fo
Wy:
	dq = ahV
	goto M
Wl:
	dp = -1073741696
	goto Wm
Wn:
	ahV = dp | 536870912
	goto Wy
Wo:
	xg = dp | 2097152
	ahk = *(*int32)(unsafe.Add(a, uint32(fl)+20))
	if ahk == 0 {
		fo = xg
		goto ae
	}
	xh = *(*int32)(unsafe.Add(a, uint32(fl)+16))
	ahl = 4
	ahm = ahk << (uint(ahl) % 32)
	ahn = ahm - 16
	aho = (int32(uint32(ahn)>>(uint(ahl)%32)) + 1) & 3
	if aho == 0 {
		goto Wz
	}
	xi = xh
	ahp = aho << 4
	ahq = xg
WA:
	ahr = int32(*(*uint8)(unsafe.Add(a, uint32(xi+8))))
	if ahr != 0 {
		goto WB
	}
	ahs = 0
WC:
	aht = ahs | ahq
	ahu = 16
	ahv = xi + ahu
	ahw = ahp - ahu
	if ahw != 0 {
		xi = ahv
		ahp = ahw
		ahq = aht
		goto WA
	}
	ahx = ahv
	xj = aht
WD:
	if uint32(ahn) < 48 {
		fo = xj
		goto ae
	}
	fm = ahx
	ahy = xj
WE:
	ahz = int32(*(*uint8)(unsafe.Add(a, uint32(fm+56))))
	if ahz != 0 {
		goto WF
	}
	ahA = 0
WG:
	ahB = int32(*(*uint8)(unsafe.Add(a, uint32(fm+40))))
	if ahB != 0 {
		goto WH
	}
	ahC = 0
WI:
	ahD = int32(*(*uint8)(unsafe.Add(a, uint32(fm+24))))
	if ahD != 0 {
		goto WJ
	}
	ahE = 0
WK:
	ahF = int32(*(*uint8)(unsafe.Add(a, uint32(fm+8))))
	if ahF != 0 {
		goto WL
	}
	ahG = 0
WM:
	ahH = ahA | (ahC | (ahE | (ahG | ahy)))
	ahI = fm - -64
	if ahI != xh+ahm {
		fm = ahI
		ahy = ahH
		goto WE
	}
	fo = ahH
	goto ae
Wz:
	ahx = xh
	xj = xg
	goto WD
WB:
	ahs = int32(1024) << (uint(ahr) % 32)
	goto WC
WF:
	ahA = int32(1024) << (uint(ahz) % 32)
	goto WG
WH:
	ahC = int32(1024) << (uint(ahB) % 32)
	goto WI
WJ:
	ahE = int32(1024) << (uint(ahD) % 32)
	goto WK
WL:
	ahG = int32(1024) << (uint(ahF) % 32)
	goto WM
Wp:
	xl = dp
	ahP = id
	goto Ws
Wq:
	bnp = *(*int32)(unsafe.Add(a, uint32(id)+20))
	if bnp != 0 {
		goto WN
	}
	ahN = 4194304
WO:
	ahO = int32(int64(int32(1024)<<(uint(ahM)%32))|int64(ahN)) | dp
	goto Wr
WN:
	ahN = 8388608
	goto WO
Wu:
	bnq = *(*int32)(unsafe.Add(a, uint32(fn+20)))
	if bnq != 0 {
		goto WP
	}
	ahR = 4194304
WQ:
	xn = int32(int64(int32(1024)<<(uint(ahQ)%32))|int64(ahR)) | xm
	goto Wv
WP:
	ahR = 8388608
	goto WQ
Ww:
	bnr = *(*int32)(unsafe.Add(a, uint32(fn+44)))
	if bnr != 0 {
		goto WR
	}
	ahT = 4194304
WS:
	xo = int32(int64(int32(1024)<<(uint(ahS)%32))|int64(ahT)) | xn
	goto Wx
WR:
	ahT = 8388608
	goto WS
Wj:
	ahX = -2147483584
	goto Wk
Vx:
	ah1 = o
	goto Vy
Vz:
	lt = ahi
	goto VA
VB:
	ah2 = lt | 1022
	goto VC
Vu:
	bVM = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bVM
	ah3 = o & 48
	lu = Fn9383(m, l1, i+8, i+108)
	a = m.M
	bnu = m.ExcPending
	if bnu != 0 {
		goto b
	}
	if lu&48 != 16 {
		goto WT
	}
	if ah3 == 32 {
		bC = (o&-49 | 16) & lu
		goto s
	}
WT:
	if lu&112 != 64 {
		xp = o
		goto fW
	}
	if ah3 == 0 {
		xp = o
		goto fW
	}
	xp = o&-113 | 64
fW:
	bC = xp & lu
	goto s
Vt:
	bVN = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bVN
	ah4 = o & 48
	lv = Fn9383(m, l1, i+16, i+108)
	a = m.M
	bnv = m.ExcPending
	if bnv != 0 {
		goto b
	}
	if lv&48 != 16 {
		goto WU
	}
	if ah4 == 32 {
		bC = (o&-49 | 16) & lv
		goto s
	}
WU:
	if lv&112 != 64 {
		xq = o
		goto fX
	}
	if ah4 == 0 {
		xq = o
		goto fX
	}
	xq = o&-113 | 64
fX:
	bC = xq & lv
	goto s
Gx:
	ah5 = o | 1022
	goto Gy
Gz:
	ah6 = xr | -2147483648
	goto GA
GB:
	fp = xr
	goto GC
GD:
	ah9 = d + bD*24
	aia = *(*int32)(unsafe.Add(a, uint32(ah9)))
	bny = int32(*(*uint8)(unsafe.Add(a, uint32(ah7)+28)))
	aib = 2
	aic = int32(uint32(bny)>>(uint(aib)%32)) & 3
	if aic == aib {
		goto WV
	}
	aid = -520093697
WW:
	if aic != 0 {
		goto WX
	}
	aie = 0
WY:
	if fp < 0 {
		goto WZ
	}
	lw = fp
W0:
	aif = lw | -2147483648
	aig = 1073741888
	if lw&aig == aig {
		goto W1
	}
	xs = lw
W2:
	aih = 1073742080
	if xs&aih == aih {
		goto W3
	}
	aii = xs
W4:
	aij = aie | aii
	if aia != aij {
		xt = aij
		aim = aia
		ain = ah9
		goto GE
	}
	goto aM
WV:
	aid = -1067384704
	goto WW
WX:
	aie = aid
	goto WY
WZ:
	lw = fp | -1073741824
	goto W0
W1:
	xs = aif
	goto W2
W3:
	aii = aif
	goto W4
GF:
	Fn9384(m, l0, l2, bD)
	a = m.M
	bnz = m.ExcPending
	if bnz != 0 {
		goto b
	}
	goto c
GH:
	bnD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bnE = *(*int32)(unsafe.Add(a, uint32(dr)+48))
	ais = *(*int32)(unsafe.Add(a, uint32(bnD+bnE*56)+20))
	if ais == 0 {
		goto dT
	}
	bnF = *(*int32)(unsafe.Add(a, uint32(dr)+64))
	ait = ais
	lx = 0
W5:
	bnG = *(*int32)(unsafe.Add(a, uint32(bnF+lx)))
	if bD == bnG {
		bnH = *(*int32)(unsafe.Add(a, uint32(dr)+56))
		aiv = bnH + lx
		goto GI
	}
	aiu = ait - 1
	if aiu != 0 {
		ait = aiu
		lx = lx + 4
		goto W5
	}
	goto dT
GJ:
	aiy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bnJ = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ly = aix
W6:
	ai = bnJ + ly*36
	xu = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if 0 <= xu {
		goto W7
	}
W8:
	xv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if 0 <= xv {
		goto W9
	}
Xa:
	xw = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if 0 <= xw {
		goto Xb
	}
Xc:
	bnN = int32(*(*uint8)(unsafe.Add(a, uint32(aiy+ly*28)+24)))
	if bnN == 137 {
		goto Xd
	}
	aiF = ly + 1
	bnQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bnQ) <= uint32(aiF) {
		goto a8
	}
	bnR = int32(*(*uint8)(unsafe.Add(a, uint32(aiy+aiF*28)+24)))
	if bnR != 137 {
		goto a8
	}
	xz = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if 0 <= xz {
		goto Xe
	}
Xf:
	xA = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	if 0 <= xA {
		goto Xg
	}
Xh:
	aiI = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if aiI < 0 {
		goto a8
	}
	xB = aiI
Xi:
	aiJ = l3 + int32(uint32(xB)>>3)&536870908
	bnU = *(*int32)(unsafe.Add(a, uint32(aiJ)))
	*(*int32)(unsafe.Add(a, uint32(aiJ))) = int32(int64(bnU) | int64(int32(1)<<(uint(xB)%32)))
a8:
	bnV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bD != bnV {
		goto Xj
	}
	aiL = 24
Xk:
	aiM = *(*int32)(unsafe.Add(a, uint32(aiL+ai)))
	if 0 <= aiM {
		ly = aiM
		goto W6
	}
	goto aM
W7:
	aiz = l3 + int32(uint32(xu)>>3)&536870908
	bnK = *(*int32)(unsafe.Add(a, uint32(aiz)))
	*(*int32)(unsafe.Add(a, uint32(aiz))) = int32(int64(bnK) | int64(int32(1)<<(uint(xu)%32)))
	goto W8
W9:
	aiA = l3 + int32(uint32(xv)>>3)&536870908
	bnL = *(*int32)(unsafe.Add(a, uint32(aiA)))
	*(*int32)(unsafe.Add(a, uint32(aiA))) = int32(int64(bnL) | int64(int32(1)<<(uint(xv)%32)))
	goto Xa
Xb:
	aiB = l3 + int32(uint32(xw)>>3)&536870908
	bnM = *(*int32)(unsafe.Add(a, uint32(aiB)))
	*(*int32)(unsafe.Add(a, uint32(aiB))) = int32(int64(bnM) | int64(int32(1)<<(uint(xw)%32)))
	goto Xc
Xd:
	xx = *(*int32)(unsafe.Add(a, uint32(ai-16)))
	if 0 <= xx {
		goto Xl
	}
Xm:
	xy = *(*int32)(unsafe.Add(a, uint32(ai-24)))
	if 0 <= xy {
		goto Xn
	}
Xo:
	aiE = *(*int32)(unsafe.Add(a, uint32(ai-20)))
	if 0 <= aiE {
		xB = aiE
		goto Xi
	}
	goto a8
Xl:
	aiC = l3 + int32(uint32(xx)>>3)&536870908
	bnO = *(*int32)(unsafe.Add(a, uint32(aiC)))
	*(*int32)(unsafe.Add(a, uint32(aiC))) = int32(int64(bnO) | int64(int32(1)<<(uint(xx)%32)))
	goto Xm
Xn:
	aiD = l3 + int32(uint32(xy)>>3)&536870908
	bnP = *(*int32)(unsafe.Add(a, uint32(aiD)))
	*(*int32)(unsafe.Add(a, uint32(aiD))) = int32(int64(bnP) | int64(int32(1)<<(uint(xy)%32)))
	goto Xo
Xe:
	aiG = l3 + int32(uint32(xz)>>3)&536870908
	bnS = *(*int32)(unsafe.Add(a, uint32(aiG)))
	*(*int32)(unsafe.Add(a, uint32(aiG))) = int32(int64(bnS) | int64(int32(1)<<(uint(xz)%32)))
	goto Xf
Xg:
	aiH = l3 + int32(uint32(xA)>>3)&536870908
	bnT = *(*int32)(unsafe.Add(a, uint32(aiH)))
	*(*int32)(unsafe.Add(a, uint32(aiH))) = int32(int64(bnT) | int64(int32(1)<<(uint(xA)%32)))
	goto Xh
Xj:
	bnW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bnW == bD {
		goto Xp
	}
	aiK = 32
Xq:
	aiL = aiK
	goto Xk
Xp:
	aiK = 28
	goto Xq
GK:
	aiQ = 0
	if base.B2i32(aiO == aiQ)^base.B2i32(aiP&2 == aiQ) != 0 {
		b = c
		goto a
	}
	goto GL
GM:
	aiR = 0
	goto GN
GP:
	bn3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bn4 = *(*int32)(unsafe.Add(a, uint32(ds)+48))
	aiW = *(*int32)(unsafe.Add(a, uint32(bn3+bn4*56)+20))
	if aiW == 0 {
		goto dU
	}
	bn5 = *(*int32)(unsafe.Add(a, uint32(ds)+64))
	aiX = aiW
	lC = 0
Xr:
	bn6 = *(*int32)(unsafe.Add(a, uint32(bn5+lC)))
	if lB == bn6 {
		bn7 = *(*int32)(unsafe.Add(a, uint32(ds)+56))
		aiZ = bn7 + lC
		goto GQ
	}
	aiY = aiX - 1
	if aiY != 0 {
		aiX = aiY
		lC = lC + 4
		goto Xr
	}
	goto dU
GR:
	ai2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bn9 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	lD = ai1
Xs:
	aj = bn9 + lD*36
	xC = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if 0 <= xC {
		goto Xt
	}
Xu:
	xD = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if 0 <= xD {
		goto Xv
	}
Xw:
	xE = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if 0 <= xE {
		goto Xx
	}
Xy:
	bod = int32(*(*uint8)(unsafe.Add(a, uint32(ai2+lD*28)+24)))
	if bod == 137 {
		goto Xz
	}
	ai9 = lD + 1
	bog = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bog) <= uint32(ai9) {
		goto a9
	}
	boh = int32(*(*uint8)(unsafe.Add(a, uint32(ai2+ai9*28)+24)))
	if boh != 137 {
		goto a9
	}
	xH = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if 0 <= xH {
		goto XA
	}
XB:
	xI = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	if 0 <= xI {
		goto XC
	}
XD:
	ajc = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	if ajc < 0 {
		goto a9
	}
	xJ = ajc
XE:
	ajd = l3 + int32(uint32(xJ)>>3)&536870908
	bok = *(*int32)(unsafe.Add(a, uint32(ajd)))
	*(*int32)(unsafe.Add(a, uint32(ajd))) = int32(int64(bok) | int64(int32(1)<<(uint(xJ)%32)))
a9:
	bol = *(*int32)(unsafe.Add(a, uint32(aj)))
	if lB != bol {
		goto XF
	}
	ajf = 24
XG:
	ajg = *(*int32)(unsafe.Add(a, uint32(ajf+aj)))
	if 0 <= ajg {
		lD = ajg
		goto Xs
	}
	goto GS
Xt:
	ai3 = l3 + int32(uint32(xC)>>3)&536870908
	boa = *(*int32)(unsafe.Add(a, uint32(ai3)))
	*(*int32)(unsafe.Add(a, uint32(ai3))) = int32(int64(boa) | int64(int32(1)<<(uint(xC)%32)))
	goto Xu
Xv:
	ai4 = l3 + int32(uint32(xD)>>3)&536870908
	bob = *(*int32)(unsafe.Add(a, uint32(ai4)))
	*(*int32)(unsafe.Add(a, uint32(ai4))) = int32(int64(bob) | int64(int32(1)<<(uint(xD)%32)))
	goto Xw
Xx:
	ai5 = l3 + int32(uint32(xE)>>3)&536870908
	boc = *(*int32)(unsafe.Add(a, uint32(ai5)))
	*(*int32)(unsafe.Add(a, uint32(ai5))) = int32(int64(boc) | int64(int32(1)<<(uint(xE)%32)))
	goto Xy
Xz:
	xF = *(*int32)(unsafe.Add(a, uint32(aj-16)))
	if 0 <= xF {
		goto XH
	}
XI:
	xG = *(*int32)(unsafe.Add(a, uint32(aj-24)))
	if 0 <= xG {
		goto XJ
	}
XK:
	ai8 = *(*int32)(unsafe.Add(a, uint32(aj-20)))
	if 0 <= ai8 {
		xJ = ai8
		goto XE
	}
	goto a9
XH:
	ai6 = l3 + int32(uint32(xF)>>3)&536870908
	boe = *(*int32)(unsafe.Add(a, uint32(ai6)))
	*(*int32)(unsafe.Add(a, uint32(ai6))) = int32(int64(boe) | int64(int32(1)<<(uint(xF)%32)))
	goto XI
XJ:
	ai7 = l3 + int32(uint32(xG)>>3)&536870908
	bof = *(*int32)(unsafe.Add(a, uint32(ai7)))
	*(*int32)(unsafe.Add(a, uint32(ai7))) = int32(int64(bof) | int64(int32(1)<<(uint(xG)%32)))
	goto XK
XA:
	aja = l3 + int32(uint32(xH)>>3)&536870908
	boi = *(*int32)(unsafe.Add(a, uint32(aja)))
	*(*int32)(unsafe.Add(a, uint32(aja))) = int32(int64(boi) | int64(int32(1)<<(uint(xH)%32)))
	goto XB
XC:
	ajb = l3 + int32(uint32(xI)>>3)&536870908
	boj = *(*int32)(unsafe.Add(a, uint32(ajb)))
	*(*int32)(unsafe.Add(a, uint32(ajb))) = int32(int64(boj) | int64(int32(1)<<(uint(xI)%32)))
	goto XD
XF:
	bom = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bom == lB {
		goto XL
	}
	aje = 32
XM:
	ajf = aje
	goto XG
XL:
	aje = 28
	goto XM
FM:
	bon = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fq = bon&-2147483648 ^ -1073741824
	goto FN
FO:
	boo = *(*int32)(unsafe.Add(a, uint32(e)))
	ie = d + boo*24
	bop = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+4)))
	if bop&1 == 0 {
		goto ba
	}
	if u == 35 {
		goto XN
	}
	bos = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+17)))
	if bos != 0 {
		goto ba
	}
	bot = *(*int32)(unsafe.Add(a, uint32(ie)+12))
	if bot != 2147483647 {
		goto eR
	}
ba:
	jz = fq | 48
	goto cj
XN:
	boq = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+16)))
	if boq != 0 {
		goto ba
	}
	bor = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	if bor == -2147483648 {
		goto ba
	}
	goto eR
FP:
	lE = fq | 16
	goto fv
FQ:
	ajh = 112
	goto FR
FS:
	aji = lE | 48
	goto FT
Fr:
	ajj = -1073741824
	goto Fs
Ft:
	ajk = lF | -2147483648
	goto Fu
Fv:
	fr = lF
	goto Fw
Fx:
	ajn = d + bE*24
	ajo = *(*int32)(unsafe.Add(a, uint32(ajn)))
	bow = int32(*(*uint8)(unsafe.Add(a, uint32(ajl)+28)))
	ajp = 2
	ajq = int32(uint32(bow)>>(uint(ajp)%32)) & 3
	if ajq == ajp {
		goto XO
	}
	ajr = -520093697
XP:
	if ajq != 0 {
		goto XQ
	}
	ajs = 0
XR:
	if fr < 0 {
		goto XS
	}
	lG = fr
XT:
	ajt = lG | -2147483648
	aju = 1073741888
	if lG&aju == aju {
		goto XU
	}
	xK = lG
XV:
	ajv = 1073742080
	if xK&ajv == ajv {
		goto XW
	}
	ajw = xK
XX:
	ajx = ajs | ajw
	if ajo != ajx {
		xL = ajx
		ajA = ajo
		ajB = ajn
		goto Fy
	}
	goto aK
XO:
	ajr = -1067384704
	goto XP
XQ:
	ajs = ajr
	goto XR
XS:
	lG = fr | -1073741824
	goto XT
XU:
	xK = ajt
	goto XV
XW:
	ajw = ajt
	goto XX
Fz:
	Fn9384(m, l0, l2, bE)
	a = m.M
	box = m.ExcPending
	if box != 0 {
		goto b
	}
	goto c
FB:
	boB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	boC = *(*int32)(unsafe.Add(a, uint32(dt)+48))
	ajG = *(*int32)(unsafe.Add(a, uint32(boB+boC*56)+20))
	if ajG == 0 {
		goto dR
	}
	boD = *(*int32)(unsafe.Add(a, uint32(dt)+64))
	ajH = ajG
	lH = 0
XY:
	boE = *(*int32)(unsafe.Add(a, uint32(boD+lH)))
	if bE == boE {
		boF = *(*int32)(unsafe.Add(a, uint32(dt)+56))
		ajJ = boF + lH
		goto FC
	}
	ajI = ajH - 1
	if ajI != 0 {
		ajH = ajI
		lH = lH + 4
		goto XY
	}
	goto dR
FD:
	ajM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	boH = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	lI = ajL
XZ:
	ak = boH + lI*36
	xM = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if 0 <= xM {
		goto X0
	}
X1:
	xN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if 0 <= xN {
		goto X2
	}
X3:
	xO = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if 0 <= xO {
		goto X4
	}
X5:
	boL = int32(*(*uint8)(unsafe.Add(a, uint32(ajM+lI*28)+24)))
	if boL == 137 {
		goto X6
	}
	ajT = lI + 1
	boO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(boO) <= uint32(ajT) {
		goto bb
	}
	boP = int32(*(*uint8)(unsafe.Add(a, uint32(ajM+ajT*28)+24)))
	if boP != 137 {
		goto bb
	}
	xR = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if 0 <= xR {
		goto X7
	}
X8:
	xS = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if 0 <= xS {
		goto X9
	}
Ya:
	ajW = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if ajW < 0 {
		goto bb
	}
	xT = ajW
Yb:
	ajX = l3 + int32(uint32(xT)>>3)&536870908
	boS = *(*int32)(unsafe.Add(a, uint32(ajX)))
	*(*int32)(unsafe.Add(a, uint32(ajX))) = int32(int64(boS) | int64(int32(1)<<(uint(xT)%32)))
bb:
	boT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bE != boT {
		goto Yc
	}
	ajZ = 24
Yd:
	aj0 = *(*int32)(unsafe.Add(a, uint32(ajZ+ak)))
	if 0 <= aj0 {
		lI = aj0
		goto XZ
	}
	goto aK
X0:
	ajN = l3 + int32(uint32(xM)>>3)&536870908
	boI = *(*int32)(unsafe.Add(a, uint32(ajN)))
	*(*int32)(unsafe.Add(a, uint32(ajN))) = int32(int64(boI) | int64(int32(1)<<(uint(xM)%32)))
	goto X1
X2:
	ajO = l3 + int32(uint32(xN)>>3)&536870908
	boJ = *(*int32)(unsafe.Add(a, uint32(ajO)))
	*(*int32)(unsafe.Add(a, uint32(ajO))) = int32(int64(boJ) | int64(int32(1)<<(uint(xN)%32)))
	goto X3
X4:
	ajP = l3 + int32(uint32(xO)>>3)&536870908
	boK = *(*int32)(unsafe.Add(a, uint32(ajP)))
	*(*int32)(unsafe.Add(a, uint32(ajP))) = int32(int64(boK) | int64(int32(1)<<(uint(xO)%32)))
	goto X5
X6:
	xP = *(*int32)(unsafe.Add(a, uint32(ak-16)))
	if 0 <= xP {
		goto Ye
	}
Yf:
	xQ = *(*int32)(unsafe.Add(a, uint32(ak-24)))
	if 0 <= xQ {
		goto Yg
	}
Yh:
	ajS = *(*int32)(unsafe.Add(a, uint32(ak-20)))
	if 0 <= ajS {
		xT = ajS
		goto Yb
	}
	goto bb
Ye:
	ajQ = l3 + int32(uint32(xP)>>3)&536870908
	boM = *(*int32)(unsafe.Add(a, uint32(ajQ)))
	*(*int32)(unsafe.Add(a, uint32(ajQ))) = int32(int64(boM) | int64(int32(1)<<(uint(xP)%32)))
	goto Yf
Yg:
	ajR = l3 + int32(uint32(xQ)>>3)&536870908
	boN = *(*int32)(unsafe.Add(a, uint32(ajR)))
	*(*int32)(unsafe.Add(a, uint32(ajR))) = int32(int64(boN) | int64(int32(1)<<(uint(xQ)%32)))
	goto Yh
X7:
	ajU = l3 + int32(uint32(xR)>>3)&536870908
	boQ = *(*int32)(unsafe.Add(a, uint32(ajU)))
	*(*int32)(unsafe.Add(a, uint32(ajU))) = int32(int64(boQ) | int64(int32(1)<<(uint(xR)%32)))
	goto X8
X9:
	ajV = l3 + int32(uint32(xS)>>3)&536870908
	boR = *(*int32)(unsafe.Add(a, uint32(ajV)))
	*(*int32)(unsafe.Add(a, uint32(ajV))) = int32(int64(boR) | int64(int32(1)<<(uint(xS)%32)))
	goto Ya
Yc:
	boU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if boU == bE {
		goto Yi
	}
	ajY = 32
Yj:
	ajZ = ajY
	goto Yd
Yi:
	ajY = 28
	goto Yj
FE:
	fs = aj1
	goto FF
FG:
	boV = *(*int32)(unsafe.Add(a, uint32(e)))
	ig = d + boV*24
	boW = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+4)))
	if boW&1 == 0 {
		goto af
	}
	boX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	switch boX - 36 {
	case 0:
		goto Yk
	case 1:
		goto Yl
	default:
		goto cm
	}
af:
	qx = fs | 48
	goto cl
Yk:
	bo0 = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+17)))
	if bo0 != 0 {
		goto af
	}
	bo1 = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	if bo1 != 2147483647 {
		goto cm
	}
	goto af
Yl:
	boY = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+16)))
	if boY != 0 {
		goto af
	}
	boZ = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	if boZ == -2147483648 {
		goto af
	}
	goto cm
FH:
	lJ = fs | 16
	goto fu
FI:
	aj3 = 112
	goto FJ
FK:
	aj4 = lJ | 48
	goto FL
Eo:
	bo4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bo4&2 != 0 {
		goto Ym
	}
	bo6 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bo7 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ih = bo6 + bo7<<4
Yn:
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+8)))
	switch xU - 7 {
	case 0:
		goto Yo
	default:
	case 4:
		dv = -521143298
		goto G
	}
	akH = int32(1) << (uint(xU) % 32)
	bpf = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+9)))
	if bpf != 0 {
		goto Yp
	}
	if xU == 6 {
		goto Yq
	}
	akI = akH
Yr:
	dv = akI
	goto G
Yo:
	bo8 = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+9)))
	if bo8 != 0 {
		goto Ys
	}
	du = -2147483520
Yt:
	ft = *(*int32)(unsafe.Add(a, uint32(ih)))
	bo9 = *(*int32)(unsafe.Add(a, uint32(ft)+24))
	if bo9 == 0 {
		goto Yu
	}
	bpa = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+8)))
	if bpa&4 != 0 {
		goto Yv
	}
	aku = *(*int32)(unsafe.Add(a, uint32(ft)+20))
	if aku == 0 {
		fw = du
		goto ag
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ft)+16))
	xZ = 24
	akv = aku * xZ
	akw = akv - xZ
	bpb = base.I32_div_u_s(akw, xZ)
	if bpb&1 != 0 {
		goto Yw
	}
	akx = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+8)))
	if akx != 0 {
		goto Yx
	}
	akz = du
Yy:
	x0 = akz
	akA = ii + 24
Yz:
	if uint32(akw) < 24 {
		fw = x0
		goto ag
	}
	fv = akA
	x1 = x0
YA:
	akB = int32(*(*uint8)(unsafe.Add(a, uint32(fv+8))))
	if akB != 0 {
		goto YB
	}
	x2 = x1
YC:
	akD = int32(*(*uint8)(unsafe.Add(a, uint32(fv+32))))
	if akD != 0 {
		goto YD
	}
	x3 = x2
YE:
	akF = fv + 48
	if akF != ii+akv {
		fv = akF
		x1 = x3
		goto YA
	}
	fw = x3
ag:
	akG = fw
YF:
	dv = akG
	goto G
Ym:
	bo5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ih = bo5
	goto Yn
Ys:
	du = -1073741696
	goto Yt
Yu:
	akG = du | 536870912
	goto YF
Yv:
	xV = du | 2097152
	aj5 = *(*int32)(unsafe.Add(a, uint32(ft)+20))
	if aj5 == 0 {
		fw = xV
		goto ag
	}
	xW = *(*int32)(unsafe.Add(a, uint32(ft)+16))
	aj6 = 4
	aj7 = aj5 << (uint(aj6) % 32)
	aj8 = aj7 - 16
	aj9 = (int32(uint32(aj8)>>(uint(aj6)%32)) + 1) & 3
	if aj9 == 0 {
		goto YG
	}
	xX = xW
	aka = aj9 << 4
	akb = xV
YH:
	akc = int32(*(*uint8)(unsafe.Add(a, uint32(xX+8))))
	if akc != 0 {
		goto YI
	}
	akd = 0
YJ:
	ake = akd | akb
	akf = 16
	akg = xX + akf
	akh = aka - akf
	if akh != 0 {
		xX = akg
		aka = akh
		akb = ake
		goto YH
	}
	aki = akg
	xY = ake
YK:
	if uint32(aj8) < 48 {
		fw = xY
		goto ag
	}
	fu = aki
	akj = xY
YL:
	akk = int32(*(*uint8)(unsafe.Add(a, uint32(fu+56))))
	if akk != 0 {
		goto YM
	}
	akl = 0
YN:
	akm = int32(*(*uint8)(unsafe.Add(a, uint32(fu+40))))
	if akm != 0 {
		goto YO
	}
	akn = 0
YP:
	ako = int32(*(*uint8)(unsafe.Add(a, uint32(fu+24))))
	if ako != 0 {
		goto YQ
	}
	akp = 0
YR:
	akq = int32(*(*uint8)(unsafe.Add(a, uint32(fu+8))))
	if akq != 0 {
		goto YS
	}
	akr = 0
YT:
	aks = akl | (akn | (akp | (akr | akj)))
	akt = fu - -64
	if akt != xW+aj7 {
		fu = akt
		akj = aks
		goto YL
	}
	fw = aks
	goto ag
YG:
	aki = xW
	xY = xV
	goto YK
YI:
	akd = int32(1024) << (uint(akc) % 32)
	goto YJ
YM:
	akl = int32(1024) << (uint(akk) % 32)
	goto YN
YO:
	akn = int32(1024) << (uint(akm) % 32)
	goto YP
YQ:
	akp = int32(1024) << (uint(ako) % 32)
	goto YR
YS:
	akr = int32(1024) << (uint(akq) % 32)
	goto YT
Yw:
	x0 = du
	akA = ii
	goto Yz
Yx:
	bpc = *(*int32)(unsafe.Add(a, uint32(ii)+20))
	if bpc != 0 {
		goto YU
	}
	aky = 4194304
YV:
	akz = int32(int64(int32(1024)<<(uint(akx)%32))|int64(aky)) | du
	goto Yy
YU:
	aky = 8388608
	goto YV
YB:
	bpd = *(*int32)(unsafe.Add(a, uint32(fv+20)))
	if bpd != 0 {
		goto YW
	}
	akC = 4194304
YX:
	x2 = int32(int64(int32(1024)<<(uint(akB)%32))|int64(akC)) | x1
	goto YC
YW:
	akC = 8388608
	goto YX
YD:
	bpe = *(*int32)(unsafe.Add(a, uint32(fv+44)))
	if bpe != 0 {
		goto YY
	}
	akE = 4194304
YZ:
	x3 = int32(int64(int32(1024)<<(uint(akD)%32))|int64(akE)) | x2
	goto YE
YY:
	akE = 8388608
	goto YZ
Yp:
	dv = int32(int64(akH) | int64(int32(-1073741824)))
	goto G
Yq:
	akI = -2147483584
	goto Yr
Ep:
	lL = f&1073741688 | 1073741952
	goto Eq
Er:
	lM = lL | 1073741824
	goto Es
Et:
	lN = lM | -1073741824
	goto Eu
Ev:
	bph = Fn9389(m, f, j, dv, t)
	a = m.M
	x4 = bph | lN
	goto Ew
Ex:
	akM = -520094722
	goto Ey
Ez:
	akN = lO | -2147483648
	goto EA
EB:
	fx = lO
	goto EC
ED:
	bpk = int32(*(*uint8)(unsafe.Add(a, uint32(akO)+28)))
	akQ = 2
	akR = int32(uint32(bpk)>>(uint(akQ)%32)) & 3
	if akR == akQ {
		goto Y0
	}
	akS = -520093697
Y1:
	if akR != 0 {
		goto Y2
	}
	akT = 0
Y3:
	if fx&-2147482624 != 0 {
		goto Y4
	}
	lP = fx
Y5:
	akU = lP | -2147483648
	akV = 1073741888
	if lP&akV == akV {
		goto Y6
	}
	x5 = lP
Y7:
	akW = 1073742080
	if x5&akW == akW {
		goto Y8
	}
	akX = x5
Y9:
	akY = akT | akX
	if lK != akY {
		x6 = akY
		goto EE
	}
	goto aI
Y0:
	akS = -1067384704
	goto Y1
Y2:
	akT = akS
	goto Y3
Y4:
	lP = fx | -1073741824
	goto Y5
Y6:
	x5 = akU
	goto Y7
Y8:
	akX = akU
	goto Y9
EF:
	Fn9384(m, l0, l2, cp)
	a = m.M
	bpl = m.ExcPending
	if bpl != 0 {
		goto b
	}
	goto c
EH:
	bpp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bpq = *(*int32)(unsafe.Add(a, uint32(dw)+48))
	ak3 = *(*int32)(unsafe.Add(a, uint32(bpp+bpq*56)+20))
	if ak3 == 0 {
		goto dM
	}
	bpr = *(*int32)(unsafe.Add(a, uint32(dw)+64))
	ak4 = ak3
	lQ = 0
Za:
	bps = *(*int32)(unsafe.Add(a, uint32(bpr+lQ)))
	if cp == bps {
		bpt = *(*int32)(unsafe.Add(a, uint32(dw)+56))
		ak6 = bpt + lQ
		goto EI
	}
	ak5 = ak4 - 1
	if ak5 != 0 {
		ak4 = ak5
		lQ = lQ + 4
		goto Za
	}
	goto dM
EJ:
	ak9 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bpv = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	lR = ak8
Zb:
	al = bpv + lR*36
	x7 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if 0 <= x7 {
		goto Zc
	}
Zd:
	x8 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if 0 <= x8 {
		goto Ze
	}
Zf:
	x9 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if 0 <= x9 {
		goto Zg
	}
Zh:
	bpz = int32(*(*uint8)(unsafe.Add(a, uint32(ak9+lR*28)+24)))
	if bpz == 137 {
		goto Zi
	}
	alg = lR + 1
	bpC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bpC) <= uint32(alg) {
		goto bc
	}
	bpD = int32(*(*uint8)(unsafe.Add(a, uint32(ak9+alg*28)+24)))
	if bpD != 137 {
		goto bc
	}
	yc = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if 0 <= yc {
		goto Zj
	}
Zk:
	yd = *(*int32)(unsafe.Add(a, uint32(al)+48))
	if 0 <= yd {
		goto Zl
	}
Zm:
	alj = *(*int32)(unsafe.Add(a, uint32(al)+52))
	if alj < 0 {
		goto bc
	}
	ye = alj
Zn:
	alk = l3 + int32(uint32(ye)>>3)&536870908
	bpG = *(*int32)(unsafe.Add(a, uint32(alk)))
	*(*int32)(unsafe.Add(a, uint32(alk))) = int32(int64(bpG) | int64(int32(1)<<(uint(ye)%32)))
bc:
	bpH = *(*int32)(unsafe.Add(a, uint32(al)))
	if cp != bpH {
		goto Zo
	}
	alm = 24
Zp:
	aln = *(*int32)(unsafe.Add(a, uint32(alm+al)))
	if 0 <= aln {
		lR = aln
		goto Zb
	}
	goto aI
Zc:
	ala = l3 + int32(uint32(x7)>>3)&536870908
	bpw = *(*int32)(unsafe.Add(a, uint32(ala)))
	*(*int32)(unsafe.Add(a, uint32(ala))) = int32(int64(bpw) | int64(int32(1)<<(uint(x7)%32)))
	goto Zd
Ze:
	alb = l3 + int32(uint32(x8)>>3)&536870908
	bpx = *(*int32)(unsafe.Add(a, uint32(alb)))
	*(*int32)(unsafe.Add(a, uint32(alb))) = int32(int64(bpx) | int64(int32(1)<<(uint(x8)%32)))
	goto Zf
Zg:
	alc = l3 + int32(uint32(x9)>>3)&536870908
	bpy = *(*int32)(unsafe.Add(a, uint32(alc)))
	*(*int32)(unsafe.Add(a, uint32(alc))) = int32(int64(bpy) | int64(int32(1)<<(uint(x9)%32)))
	goto Zh
Zi:
	ya = *(*int32)(unsafe.Add(a, uint32(al-16)))
	if 0 <= ya {
		goto Zq
	}
Zr:
	yb = *(*int32)(unsafe.Add(a, uint32(al-24)))
	if 0 <= yb {
		goto Zs
	}
Zt:
	alf = *(*int32)(unsafe.Add(a, uint32(al-20)))
	if 0 <= alf {
		ye = alf
		goto Zn
	}
	goto bc
Zq:
	ald = l3 + int32(uint32(ya)>>3)&536870908
	bpA = *(*int32)(unsafe.Add(a, uint32(ald)))
	*(*int32)(unsafe.Add(a, uint32(ald))) = int32(int64(bpA) | int64(int32(1)<<(uint(ya)%32)))
	goto Zr
Zs:
	ale = l3 + int32(uint32(yb)>>3)&536870908
	bpB = *(*int32)(unsafe.Add(a, uint32(ale)))
	*(*int32)(unsafe.Add(a, uint32(ale))) = int32(int64(bpB) | int64(int32(1)<<(uint(yb)%32)))
	goto Zt
Zj:
	alh = l3 + int32(uint32(yc)>>3)&536870908
	bpE = *(*int32)(unsafe.Add(a, uint32(alh)))
	*(*int32)(unsafe.Add(a, uint32(alh))) = int32(int64(bpE) | int64(int32(1)<<(uint(yc)%32)))
	goto Zk
Zl:
	ali = l3 + int32(uint32(yd)>>3)&536870908
	bpF = *(*int32)(unsafe.Add(a, uint32(ali)))
	*(*int32)(unsafe.Add(a, uint32(ali))) = int32(int64(bpF) | int64(int32(1)<<(uint(yd)%32)))
	goto Zm
Zo:
	bpI = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bpI == cp {
		goto Zu
	}
	all = 32
Zv:
	alm = all
	goto Zp
Zu:
	all = 28
	goto Zv
ft:
	if yi < 0 {
		goto F
	}
	lT = d + yi*24
	alu = int32(*(*uint8)(unsafe.Add(a, uint32(lT)+4)))
	bpQ = *(*int32)(unsafe.Add(a, uint32(lT)+20))
	if bpQ|alu&2 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(lT)+20)) = 0
	bpR = alu & 253
	*(*uint8)(unsafe.Add(a, uint32(lT)+4)) = uint8(bpR)
	goto EO
dN:
	bpP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	yi = bpP
	goto ft
EK:
	als = base.B2i32(lS == bpN)
	goto EL
EM:
	alt = 2
	goto EN
EQ:
	bpV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bpW = *(*int32)(unsafe.Add(a, uint32(dx)+48))
	alz = *(*int32)(unsafe.Add(a, uint32(bpV+bpW*56)+20))
	if alz == 0 {
		goto dO
	}
	bpX = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	alA = alz
	lV = 0
Zw:
	bpY = *(*int32)(unsafe.Add(a, uint32(bpX+lV)))
	if lU == bpY {
		bpZ = *(*int32)(unsafe.Add(a, uint32(dx)+56))
		alC = bpZ + lV
		goto ER
	}
	alB = alA - 1
	if alB != 0 {
		alA = alB
		lV = lV + 4
		goto Zw
	}
	goto dO
ES:
	alF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bp1 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	lW = alE
Zx:
	am = bp1 + lW*36
	yj = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if 0 <= yj {
		goto Zy
	}
Zz:
	yk = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if 0 <= yk {
		goto ZA
	}
ZB:
	yl = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if 0 <= yl {
		goto ZC
	}
ZD:
	bp5 = int32(*(*uint8)(unsafe.Add(a, uint32(alF+lW*28)+24)))
	if bp5 == 137 {
		goto ZE
	}
	alM = lW + 1
	bp8 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bp8) <= uint32(alM) {
		goto bd
	}
	bp9 = int32(*(*uint8)(unsafe.Add(a, uint32(alF+alM*28)+24)))
	if bp9 != 137 {
		goto bd
	}
	yo = *(*int32)(unsafe.Add(a, uint32(am)+56))
	if 0 <= yo {
		goto ZF
	}
ZG:
	yp = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if 0 <= yp {
		goto ZH
	}
ZI:
	alP = *(*int32)(unsafe.Add(a, uint32(am)+52))
	if alP < 0 {
		goto bd
	}
	yq = alP
ZJ:
	alQ = l3 + int32(uint32(yq)>>3)&536870908
	bqc = *(*int32)(unsafe.Add(a, uint32(alQ)))
	*(*int32)(unsafe.Add(a, uint32(alQ))) = int32(int64(bqc) | int64(int32(1)<<(uint(yq)%32)))
bd:
	bqd = *(*int32)(unsafe.Add(a, uint32(am)))
	if lU != bqd {
		goto ZK
	}
	alS = 24
ZL:
	alT = *(*int32)(unsafe.Add(a, uint32(alS+am)))
	if 0 <= alT {
		lW = alT
		goto Zx
	}
	goto F
Zy:
	alG = l3 + int32(uint32(yj)>>3)&536870908
	bp2 = *(*int32)(unsafe.Add(a, uint32(alG)))
	*(*int32)(unsafe.Add(a, uint32(alG))) = int32(int64(bp2) | int64(int32(1)<<(uint(yj)%32)))
	goto Zz
ZA:
	alH = l3 + int32(uint32(yk)>>3)&536870908
	bp3 = *(*int32)(unsafe.Add(a, uint32(alH)))
	*(*int32)(unsafe.Add(a, uint32(alH))) = int32(int64(bp3) | int64(int32(1)<<(uint(yk)%32)))
	goto ZB
ZC:
	alI = l3 + int32(uint32(yl)>>3)&536870908
	bp4 = *(*int32)(unsafe.Add(a, uint32(alI)))
	*(*int32)(unsafe.Add(a, uint32(alI))) = int32(int64(bp4) | int64(int32(1)<<(uint(yl)%32)))
	goto ZD
ZE:
	ym = *(*int32)(unsafe.Add(a, uint32(am-16)))
	if 0 <= ym {
		goto ZM
	}
ZN:
	yn = *(*int32)(unsafe.Add(a, uint32(am-24)))
	if 0 <= yn {
		goto ZO
	}
ZP:
	alL = *(*int32)(unsafe.Add(a, uint32(am-20)))
	if 0 <= alL {
		yq = alL
		goto ZJ
	}
	goto bd
ZM:
	alJ = l3 + int32(uint32(ym)>>3)&536870908
	bp6 = *(*int32)(unsafe.Add(a, uint32(alJ)))
	*(*int32)(unsafe.Add(a, uint32(alJ))) = int32(int64(bp6) | int64(int32(1)<<(uint(ym)%32)))
	goto ZN
ZO:
	alK = l3 + int32(uint32(yn)>>3)&536870908
	bp7 = *(*int32)(unsafe.Add(a, uint32(alK)))
	*(*int32)(unsafe.Add(a, uint32(alK))) = int32(int64(bp7) | int64(int32(1)<<(uint(yn)%32)))
	goto ZP
ZF:
	alN = l3 + int32(uint32(yo)>>3)&536870908
	bqa = *(*int32)(unsafe.Add(a, uint32(alN)))
	*(*int32)(unsafe.Add(a, uint32(alN))) = int32(int64(bqa) | int64(int32(1)<<(uint(yo)%32)))
	goto ZG
ZH:
	alO = l3 + int32(uint32(yp)>>3)&536870908
	bqb = *(*int32)(unsafe.Add(a, uint32(alO)))
	*(*int32)(unsafe.Add(a, uint32(alO))) = int32(int64(bqb) | int64(int32(1)<<(uint(yp)%32)))
	goto ZI
ZK:
	bqe = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bqe == lU {
		goto ZQ
	}
	alR = 32
ZR:
	alS = alR
	goto ZL
ZQ:
	alR = 28
	goto ZR
ET:
	lX = 553647102
	goto EU
EV:
	bqf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+53)))
	if bqf == 1 {
		goto ZS
	}
	alZ = -486539265
	al0 = 553647102
	al1 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if al1 == 0 {
		dA = alZ
		dB = al0
		goto N
	}
	al2 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if al2 < 0 {
		dA = alZ
		dB = al0
		goto N
	}
	al3 = *(*int32)(unsafe.Add(a, uint32(al1+al2*24)))
	dA = al3
	dB = al3&553647102 | lX
N:
	if f&1048576 != 0 {
		goto ZT
	}
	ank = dA << 1 & 2
ZU:
	yM = ank | dB
	goto EW
be:
	lZ = lX | lY&553647102
	if alU == 0 {
		goto ZV
	}
	im = yr
ZW:
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(im)+8)))
	switch yC - 7 {
	case 0:
		goto ZX
	default:
	case 4:
		dA = -521143298
		dB = lZ
		goto N
	}
	ani = int32(1) << (uint(yC) % 32)
	bqy = int32(*(*uint8)(unsafe.Add(a, uint32(im)+9)))
	if bqy != 0 {
		dA = ani
		dB = lZ
		goto N
	}
	if yC == 6 {
		goto ZY
	}
	anj = ani
ZZ:
	dA = anj
	dB = lZ
	goto N
Z0:
	bqj = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+9)))
	if bqj != 0 {
		goto Z1
	}
	dy = -2147483520
Z2:
	fy = *(*int32)(unsafe.Add(a, uint32(ik)))
	bqk = *(*int32)(unsafe.Add(a, uint32(fy)+24))
	if bqk == 0 {
		goto Z3
	}
	bql = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+8)))
	if bql&4 != 0 {
		goto Z4
	}
	amt = *(*int32)(unsafe.Add(a, uint32(fy)+20))
	if amt == 0 {
		fB = dy
		goto ah
	}
	il = *(*int32)(unsafe.Add(a, uint32(fy)+16))
	yx = 24
	amu = amt * yx
	amv = amu - yx
	bqm = base.I32_div_u_s(amv, yx)
	if bqm&1 != 0 {
		goto Z5
	}
	amw = int32(*(*uint8)(unsafe.Add(a, uint32(il)+8)))
	if amw != 0 {
		goto Z6
	}
	amy = dy
Z7:
	yy = amy
	amz = il + 24
Z8:
	if uint32(amv) < 24 {
		fB = yy
		goto ah
	}
	fA = amz
	yz = yy
Z9:
	amA = int32(*(*uint8)(unsafe.Add(a, uint32(fA+8))))
	if amA != 0 {
		goto aaa
	}
	yA = yz
aab:
	amC = int32(*(*uint8)(unsafe.Add(a, uint32(fA+32))))
	if amC != 0 {
		goto aac
	}
	yB = yA
aad:
	amE = fA + 48
	if amE != il+amu {
		fA = amE
		yz = yB
		goto Z9
	}
	fB = yB
ah:
	amF = fB
aae:
	lY = amF
	goto be
ZS:
	bqg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	alU = bqg & 33554432
	if alU != 0 {
		goto aaf
	}
	bqh = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	alW = *(*int32)(unsafe.Add(a, uint32(g)+32))
	yr = alW
	ik = bqh + alW<<4
aag:
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+8)))
	switch ys - 7 {
	case 0:
		goto Z0
	default:
	case 4:
		lY = -521143298
		goto be
	}
	alX = int32(1) << (uint(ys) % 32)
	bqi = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+9)))
	if bqi != 0 {
		lY = alX
		goto be
	}
	if ys == 6 {
		goto aah
	}
	alY = alX
aai:
	lY = alY
	goto be
aaf:
	alV = *(*int32)(unsafe.Add(a, uint32(g)+32))
	yr = alV
	ik = alV
	goto aag
aah:
	alY = -2147483584
	goto aai
Z1:
	dy = -1073741696
	goto Z2
Z3:
	amF = dy | 536870912
	goto aae
Z4:
	yt = dy | 2097152
	al4 = *(*int32)(unsafe.Add(a, uint32(fy)+20))
	if al4 == 0 {
		fB = yt
		goto ah
	}
	yu = *(*int32)(unsafe.Add(a, uint32(fy)+16))
	al5 = 4
	al6 = al4 << (uint(al5) % 32)
	al7 = al6 - 16
	al8 = (int32(uint32(al7)>>(uint(al5)%32)) + 1) & 3
	if al8 == 0 {
		goto aaj
	}
	yv = yu
	al9 = al8 << 4
	ama = yt
aak:
	amb = int32(*(*uint8)(unsafe.Add(a, uint32(yv+8))))
	if amb != 0 {
		goto aal
	}
	amc = 0
aam:
	amd = amc | ama
	ame = 16
	amf = yv + ame
	amg = al9 - ame
	if amg != 0 {
		yv = amf
		al9 = amg
		ama = amd
		goto aak
	}
	amh = amf
	yw = amd
aan:
	if uint32(al7) < 48 {
		fB = yw
		goto ah
	}
	fz = amh
	ami = yw
aao:
	amj = int32(*(*uint8)(unsafe.Add(a, uint32(fz+56))))
	if amj != 0 {
		goto aap
	}
	amk = 0
aaq:
	aml = int32(*(*uint8)(unsafe.Add(a, uint32(fz+40))))
	if aml != 0 {
		goto aar
	}
	amm = 0
aas:
	amn = int32(*(*uint8)(unsafe.Add(a, uint32(fz+24))))
	if amn != 0 {
		goto aat
	}
	amo = 0
aau:
	amp = int32(*(*uint8)(unsafe.Add(a, uint32(fz+8))))
	if amp != 0 {
		goto aav
	}
	amq = 0
aaw:
	amr = amk | (amm | (amo | (amq | ami)))
	ams = fz - -64
	if ams != yu+al6 {
		fz = ams
		ami = amr
		goto aao
	}
	fB = amr
	goto ah
aaj:
	amh = yu
	yw = yt
	goto aan
aal:
	amc = int32(1024) << (uint(amb) % 32)
	goto aam
aap:
	amk = int32(1024) << (uint(amj) % 32)
	goto aaq
aar:
	amm = int32(1024) << (uint(aml) % 32)
	goto aas
aat:
	amo = int32(1024) << (uint(amn) % 32)
	goto aau
aav:
	amq = int32(1024) << (uint(amp) % 32)
	goto aaw
Z5:
	yy = dy
	amz = il
	goto Z8
Z6:
	bqn = *(*int32)(unsafe.Add(a, uint32(il)+20))
	if bqn != 0 {
		goto aax
	}
	amx = 4194304
aay:
	amy = int32(int64(int32(1024)<<(uint(amw)%32))|int64(amx)) | dy
	goto Z7
aax:
	amx = 8388608
	goto aay
aaa:
	bqo = *(*int32)(unsafe.Add(a, uint32(fA+20)))
	if bqo != 0 {
		goto aaz
	}
	amB = 4194304
aaA:
	yA = int32(int64(int32(1024)<<(uint(amA)%32))|int64(amB)) | yz
	goto aab
aaz:
	amB = 8388608
	goto aaA
aac:
	bqp = *(*int32)(unsafe.Add(a, uint32(fA+44)))
	if bqp != 0 {
		goto aaB
	}
	amD = 4194304
aaC:
	yB = int32(int64(int32(1024)<<(uint(amC)%32))|int64(amD)) | yA
	goto aad
aaB:
	amD = 8388608
	goto aaC
ZV:
	bqq = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	im = bqq + yr<<4
	goto ZW
ZX:
	bqr = int32(*(*uint8)(unsafe.Add(a, uint32(im)+9)))
	if bqr != 0 {
		goto aaD
	}
	dz = -2147483520
aaE:
	fC = *(*int32)(unsafe.Add(a, uint32(im)))
	bqs = *(*int32)(unsafe.Add(a, uint32(fC)+24))
	if bqs == 0 {
		goto aaF
	}
	bqt = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+8)))
	if bqt&4 != 0 {
		goto aaG
	}
	am5 = *(*int32)(unsafe.Add(a, uint32(fC)+20))
	if am5 == 0 {
		fF = dz
		goto ai
	}
	in = *(*int32)(unsafe.Add(a, uint32(fC)+16))
	yH = 24
	am6 = am5 * yH
	am7 = am6 - yH
	bqu = base.I32_div_u_s(am7, yH)
	if bqu&1 != 0 {
		goto aaH
	}
	am8 = int32(*(*uint8)(unsafe.Add(a, uint32(in)+8)))
	if am8 != 0 {
		goto aaI
	}
	ana = dz
aaJ:
	yI = ana
	anb = in + 24
aaK:
	if uint32(am7) < 24 {
		fF = yI
		goto ai
	}
	fE = anb
	yJ = yI
aaL:
	anc = int32(*(*uint8)(unsafe.Add(a, uint32(fE+8))))
	if anc != 0 {
		goto aaM
	}
	yK = yJ
aaN:
	ane = int32(*(*uint8)(unsafe.Add(a, uint32(fE+32))))
	if ane != 0 {
		goto aaO
	}
	yL = yK
aaP:
	ang = fE + 48
	if ang != in+am6 {
		fE = ang
		yJ = yL
		goto aaL
	}
	fF = yL
ai:
	anh = fF
aaQ:
	dA = anh
	dB = lZ
	goto N
aaD:
	dz = -1073741696
	goto aaE
aaF:
	anh = dz | 536870912
	goto aaQ
aaG:
	yD = dz | 2097152
	amG = *(*int32)(unsafe.Add(a, uint32(fC)+20))
	if amG == 0 {
		fF = yD
		goto ai
	}
	yE = *(*int32)(unsafe.Add(a, uint32(fC)+16))
	amH = 4
	amI = amG << (uint(amH) % 32)
	amJ = amI - 16
	amK = (int32(uint32(amJ)>>(uint(amH)%32)) + 1) & 3
	if amK == 0 {
		goto aaR
	}
	yF = yE
	amL = amK << 4
	amM = yD
aaS:
	amN = int32(*(*uint8)(unsafe.Add(a, uint32(yF+8))))
	if amN != 0 {
		goto aaT
	}
	amO = 0
aaU:
	amP = amO | amM
	amQ = 16
	amR = yF + amQ
	amS = amL - amQ
	if amS != 0 {
		yF = amR
		amL = amS
		amM = amP
		goto aaS
	}
	amT = amR
	yG = amP
aaV:
	if uint32(amJ) < 48 {
		fF = yG
		goto ai
	}
	fD = amT
	amU = yG
aaW:
	amV = int32(*(*uint8)(unsafe.Add(a, uint32(fD+56))))
	if amV != 0 {
		goto aaX
	}
	amW = 0
aaY:
	amX = int32(*(*uint8)(unsafe.Add(a, uint32(fD+40))))
	if amX != 0 {
		goto aaZ
	}
	amY = 0
aa0:
	amZ = int32(*(*uint8)(unsafe.Add(a, uint32(fD+24))))
	if amZ != 0 {
		goto aa1
	}
	am0 = 0
aa2:
	am1 = int32(*(*uint8)(unsafe.Add(a, uint32(fD+8))))
	if am1 != 0 {
		goto aa3
	}
	am2 = 0
aa4:
	am3 = amW | (amY | (am0 | (am2 | amU)))
	am4 = fD - -64
	if am4 != yE+amI {
		fD = am4
		amU = am3
		goto aaW
	}
	fF = am3
	goto ai
aaR:
	amT = yE
	yG = yD
	goto aaV
aaT:
	amO = int32(1024) << (uint(amN) % 32)
	goto aaU
aaX:
	amW = int32(1024) << (uint(amV) % 32)
	goto aaY
aaZ:
	amY = int32(1024) << (uint(amX) % 32)
	goto aa0
aa1:
	am0 = int32(1024) << (uint(amZ) % 32)
	goto aa2
aa3:
	am2 = int32(1024) << (uint(am1) % 32)
	goto aa4
aaH:
	yI = dz
	anb = in
	goto aaK
aaI:
	bqv = *(*int32)(unsafe.Add(a, uint32(in)+20))
	if bqv != 0 {
		goto aa5
	}
	am9 = 4194304
aa6:
	ana = int32(int64(int32(1024)<<(uint(am8)%32))|int64(am9)) | dz
	goto aaJ
aa5:
	am9 = 8388608
	goto aa6
aaM:
	bqw = *(*int32)(unsafe.Add(a, uint32(fE+20)))
	if bqw != 0 {
		goto aa7
	}
	and = 4194304
aa8:
	yK = int32(int64(int32(1024)<<(uint(anc)%32))|int64(and)) | yJ
	goto aaN
aa7:
	and = 8388608
	goto aa8
aaO:
	bqx = *(*int32)(unsafe.Add(a, uint32(fE+44)))
	if bqx != 0 {
		goto aa9
	}
	anf = 4194304
aba:
	yL = int32(int64(int32(1024)<<(uint(ane)%32))|int64(anf)) | yK
	goto aaP
aa9:
	anf = 8388608
	goto aba
ZY:
	anj = -2147483584
	goto ZZ
ZT:
	ank = 126
	goto ZU
EX:
	yN = yM | 2
	goto EY
EZ:
	anl = -520094722
	goto E0
E1:
	ann = d + bF*24
	ano = *(*int32)(unsafe.Add(a, uint32(ann)))
	bqB = int32(*(*uint8)(unsafe.Add(a, uint32(anm)+28)))
	anp = 2
	anq = int32(uint32(bqB)>>(uint(anp)%32)) & 3
	if anq == anp {
		goto abb
	}
	anr = 553648127
abc:
	if anq != 0 {
		goto abd
	}
	ans = 0
abe:
	ant = ans | yO
	if ano != ant {
		yP = ant
		anw = ano
		anx = ann
		goto E2
	}
	goto aJ
abb:
	anr = 6357120
	goto abc
abd:
	ans = anr
	goto abe
E3:
	Fn9384(m, l0, l2, bF)
	a = m.M
	bqC = m.ExcPending
	if bqC != 0 {
		goto b
	}
	goto c
E5:
	bqG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bqH = *(*int32)(unsafe.Add(a, uint32(dC)+48))
	anD = *(*int32)(unsafe.Add(a, uint32(bqG+bqH*56)+20))
	if anD == 0 {
		goto dP
	}
	bqI = *(*int32)(unsafe.Add(a, uint32(dC)+64))
	anE = anD
	l5 = 0
abf:
	bqJ = *(*int32)(unsafe.Add(a, uint32(bqI+l5)))
	if bF == bqJ {
		bqK = *(*int32)(unsafe.Add(a, uint32(dC)+56))
		anG = bqK + l5
		goto E6
	}
	anF = anE - 1
	if anF != 0 {
		anE = anF
		l5 = l5 + 4
		goto abf
	}
	goto dP
E7:
	anJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bqM = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	l6 = anI
abg:
	an = bqM + l6*36
	yQ = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if 0 <= yQ {
		goto abh
	}
abi:
	yR = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if 0 <= yR {
		goto abj
	}
abk:
	yS = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if 0 <= yS {
		goto abl
	}
abm:
	bqQ = int32(*(*uint8)(unsafe.Add(a, uint32(anJ+l6*28)+24)))
	if bqQ == 137 {
		goto abn
	}
	anQ = l6 + 1
	bqT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bqT) <= uint32(anQ) {
		goto bf
	}
	bqU = int32(*(*uint8)(unsafe.Add(a, uint32(anJ+anQ*28)+24)))
	if bqU != 137 {
		goto bf
	}
	yV = *(*int32)(unsafe.Add(a, uint32(an)+56))
	if 0 <= yV {
		goto abo
	}
abp:
	yW = *(*int32)(unsafe.Add(a, uint32(an)+48))
	if 0 <= yW {
		goto abq
	}
abr:
	anT = *(*int32)(unsafe.Add(a, uint32(an)+52))
	if anT < 0 {
		goto bf
	}
	yX = anT
abs:
	anU = l3 + int32(uint32(yX)>>3)&536870908
	bqX = *(*int32)(unsafe.Add(a, uint32(anU)))
	*(*int32)(unsafe.Add(a, uint32(anU))) = int32(int64(bqX) | int64(int32(1)<<(uint(yX)%32)))
bf:
	bqY = *(*int32)(unsafe.Add(a, uint32(an)))
	if bF != bqY {
		goto abt
	}
	anW = 24
abu:
	anX = *(*int32)(unsafe.Add(a, uint32(anW+an)))
	if 0 <= anX {
		l6 = anX
		goto abg
	}
	goto aJ
abh:
	anK = l3 + int32(uint32(yQ)>>3)&536870908
	bqN = *(*int32)(unsafe.Add(a, uint32(anK)))
	*(*int32)(unsafe.Add(a, uint32(anK))) = int32(int64(bqN) | int64(int32(1)<<(uint(yQ)%32)))
	goto abi
abj:
	anL = l3 + int32(uint32(yR)>>3)&536870908
	bqO = *(*int32)(unsafe.Add(a, uint32(anL)))
	*(*int32)(unsafe.Add(a, uint32(anL))) = int32(int64(bqO) | int64(int32(1)<<(uint(yR)%32)))
	goto abk
abl:
	anM = l3 + int32(uint32(yS)>>3)&536870908
	bqP = *(*int32)(unsafe.Add(a, uint32(anM)))
	*(*int32)(unsafe.Add(a, uint32(anM))) = int32(int64(bqP) | int64(int32(1)<<(uint(yS)%32)))
	goto abm
abn:
	yT = *(*int32)(unsafe.Add(a, uint32(an-16)))
	if 0 <= yT {
		goto abv
	}
abw:
	yU = *(*int32)(unsafe.Add(a, uint32(an-24)))
	if 0 <= yU {
		goto abx
	}
aby:
	anP = *(*int32)(unsafe.Add(a, uint32(an-20)))
	if 0 <= anP {
		yX = anP
		goto abs
	}
	goto bf
abv:
	anN = l3 + int32(uint32(yT)>>3)&536870908
	bqR = *(*int32)(unsafe.Add(a, uint32(anN)))
	*(*int32)(unsafe.Add(a, uint32(anN))) = int32(int64(bqR) | int64(int32(1)<<(uint(yT)%32)))
	goto abw
abx:
	anO = l3 + int32(uint32(yU)>>3)&536870908
	bqS = *(*int32)(unsafe.Add(a, uint32(anO)))
	*(*int32)(unsafe.Add(a, uint32(anO))) = int32(int64(bqS) | int64(int32(1)<<(uint(yU)%32)))
	goto aby
abo:
	anR = l3 + int32(uint32(yV)>>3)&536870908
	bqV = *(*int32)(unsafe.Add(a, uint32(anR)))
	*(*int32)(unsafe.Add(a, uint32(anR))) = int32(int64(bqV) | int64(int32(1)<<(uint(yV)%32)))
	goto abp
abq:
	anS = l3 + int32(uint32(yW)>>3)&536870908
	bqW = *(*int32)(unsafe.Add(a, uint32(anS)))
	*(*int32)(unsafe.Add(a, uint32(anS))) = int32(int64(bqW) | int64(int32(1)<<(uint(yW)%32)))
	goto abr
abt:
	bqZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bqZ == bF {
		goto abz
	}
	anV = 32
abA:
	anW = anV
	goto abu
abz:
	anV = 28
	goto abA
E8:
	bq1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bq1&2 != 0 {
		goto abB
	}
	bq3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bq4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	io = bq3 + bq4<<4
abC:
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(io)+8)))
	switch yY - 7 {
	case 0:
		goto abD
	default:
	case 4:
		bd = -521143298
		goto H
	}
	aoA = int32(1) << (uint(yY) % 32)
	brc = int32(*(*uint8)(unsafe.Add(a, uint32(io)+9)))
	if brc != 0 {
		goto abE
	}
	if yY == 6 {
		goto abF
	}
	aoB = aoA
abG:
	bd = aoB
	goto H
abD:
	bq5 = int32(*(*uint8)(unsafe.Add(a, uint32(io)+9)))
	if bq5 != 0 {
		goto abH
	}
	dD = -2147483520
abI:
	fG = *(*int32)(unsafe.Add(a, uint32(io)))
	bq6 = *(*int32)(unsafe.Add(a, uint32(fG)+24))
	if bq6 == 0 {
		goto abJ
	}
	bq7 = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+8)))
	if bq7&4 != 0 {
		goto abK
	}
	aon = *(*int32)(unsafe.Add(a, uint32(fG)+20))
	if aon == 0 {
		fJ = dD
		goto aj
	}
	ip = *(*int32)(unsafe.Add(a, uint32(fG)+16))
	y3 = 24
	aoo = aon * y3
	aop = aoo - y3
	bq8 = base.I32_div_u_s(aop, y3)
	if bq8&1 != 0 {
		goto abL
	}
	aoq = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+8)))
	if aoq != 0 {
		goto abM
	}
	aos = dD
abN:
	y4 = aos
	aot = ip + 24
abO:
	if uint32(aop) < 24 {
		fJ = y4
		goto aj
	}
	fI = aot
	y5 = y4
abP:
	aou = int32(*(*uint8)(unsafe.Add(a, uint32(fI+8))))
	if aou != 0 {
		goto abQ
	}
	y6 = y5
abR:
	aow = int32(*(*uint8)(unsafe.Add(a, uint32(fI+32))))
	if aow != 0 {
		goto abS
	}
	y7 = y6
abT:
	aoy = fI + 48
	if aoy != ip+aoo {
		fI = aoy
		y5 = y7
		goto abP
	}
	fJ = y7
aj:
	aoz = fJ
abU:
	bd = aoz
	goto H
abB:
	bq2 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	io = bq2
	goto abC
abH:
	dD = -1073741696
	goto abI
abJ:
	aoz = dD | 536870912
	goto abU
abK:
	yZ = dD | 2097152
	anY = *(*int32)(unsafe.Add(a, uint32(fG)+20))
	if anY == 0 {
		fJ = yZ
		goto aj
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(fG)+16))
	anZ = 4
	an0 = anY << (uint(anZ) % 32)
	an1 = an0 - 16
	an2 = (int32(uint32(an1)>>(uint(anZ)%32)) + 1) & 3
	if an2 == 0 {
		goto abV
	}
	y1 = y0
	an3 = an2 << 4
	an4 = yZ
abW:
	an5 = int32(*(*uint8)(unsafe.Add(a, uint32(y1+8))))
	if an5 != 0 {
		goto abX
	}
	an6 = 0
abY:
	an7 = an6 | an4
	an8 = 16
	an9 = y1 + an8
	aoa = an3 - an8
	if aoa != 0 {
		y1 = an9
		an3 = aoa
		an4 = an7
		goto abW
	}
	aob = an9
	y2 = an7
abZ:
	if uint32(an1) < 48 {
		fJ = y2
		goto aj
	}
	fH = aob
	aoc = y2
ab0:
	aod = int32(*(*uint8)(unsafe.Add(a, uint32(fH+56))))
	if aod != 0 {
		goto ab1
	}
	aoe = 0
ab2:
	aof = int32(*(*uint8)(unsafe.Add(a, uint32(fH+40))))
	if aof != 0 {
		goto ab3
	}
	aog = 0
ab4:
	aoh = int32(*(*uint8)(unsafe.Add(a, uint32(fH+24))))
	if aoh != 0 {
		goto ab5
	}
	aoi = 0
ab6:
	aoj = int32(*(*uint8)(unsafe.Add(a, uint32(fH+8))))
	if aoj != 0 {
		goto ab7
	}
	aok = 0
ab8:
	aol = aoe | (aog | (aoi | (aok | aoc)))
	aom = fH - -64
	if aom != y0+an0 {
		fH = aom
		aoc = aol
		goto ab0
	}
	fJ = aol
	goto aj
abV:
	aob = y0
	y2 = yZ
	goto abZ
abX:
	an6 = int32(1024) << (uint(an5) % 32)
	goto abY
ab1:
	aoe = int32(1024) << (uint(aod) % 32)
	goto ab2
ab3:
	aog = int32(1024) << (uint(aof) % 32)
	goto ab4
ab5:
	aoi = int32(1024) << (uint(aoh) % 32)
	goto ab6
ab7:
	aok = int32(1024) << (uint(aoj) % 32)
	goto ab8
abL:
	y4 = dD
	aot = ip
	goto abO
abM:
	bq9 = *(*int32)(unsafe.Add(a, uint32(ip)+20))
	if bq9 != 0 {
		goto ab9
	}
	aor = 4194304
aca:
	aos = int32(int64(int32(1024)<<(uint(aoq)%32))|int64(aor)) | dD
	goto abN
ab9:
	aor = 8388608
	goto aca
abQ:
	bra = *(*int32)(unsafe.Add(a, uint32(fI+20)))
	if bra != 0 {
		goto acb
	}
	aov = 4194304
acc:
	y6 = int32(int64(int32(1024)<<(uint(aou)%32))|int64(aov)) | y5
	goto abR
acb:
	aov = 8388608
	goto acc
abS:
	brb = *(*int32)(unsafe.Add(a, uint32(fI+44)))
	if brb != 0 {
		goto acd
	}
	aox = 4194304
ace:
	y7 = int32(int64(int32(1024)<<(uint(aow)%32))|int64(aox)) | y6
	goto abT
acd:
	aox = 8388608
	goto ace
abE:
	bd = int32(int64(aoA) | int64(int32(-1073741824)))
	goto H
abF:
	aoB = -2147483584
	goto abG
E9:
	aoF = bd | -2147483648
	goto Fa
Fb:
	y8 = aoF
	goto Fc
Fd:
	iq = aoG | -520094722
	goto Fe
Ff:
	aoH = iq | -2147483648
	goto Fg
Fh:
	fK = iq
	goto Fi
Fj:
	aoK = d + bG*24
	aoL = *(*int32)(unsafe.Add(a, uint32(aoK)))
	brg = int32(*(*uint8)(unsafe.Add(a, uint32(aoI)+28)))
	aoM = 2
	aoN = int32(uint32(brg)>>(uint(aoM)%32)) & 3
	if aoN == aoM {
		goto acf
	}
	aoO = -520093697
acg:
	if aoN != 0 {
		goto ach
	}
	aoP = 0
aci:
	if fK&-2147482624 != 0 {
		goto acj
	}
	l7 = fK
ack:
	aoQ = l7 | -2147483648
	aoR = 1073741888
	if l7&aoR == aoR {
		goto acl
	}
	y9 = l7
acm:
	aoS = 1073742080
	if y9&aoS == aoS {
		goto acn
	}
	aoT = y9
aco:
	aoU = aoP | aoT
	if aoL != aoU {
		za = aoU
		aoX = aoL
		aoY = aoK
		goto Fk
	}
	b = c
	goto a
acf:
	aoO = -1067384704
	goto acg
ach:
	aoP = aoO
	goto aci
acj:
	l7 = fK | -1073741824
	goto ack
acl:
	y9 = aoQ
	goto acm
acn:
	aoT = aoQ
	goto aco
Fl:
	Fn9384(m, l0, l2, bG)
	a = m.M
	brh = m.ExcPending
	if brh != 0 {
		goto b
	}
	goto c
Fn:
	brl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	brm = *(*int32)(unsafe.Add(a, uint32(dE)+48))
	ao3 = *(*int32)(unsafe.Add(a, uint32(brl+brm*56)+20))
	if ao3 == 0 {
		goto dQ
	}
	brn = *(*int32)(unsafe.Add(a, uint32(dE)+64))
	ao4 = ao3
	l8 = 0
acp:
	bro = *(*int32)(unsafe.Add(a, uint32(brn+l8)))
	if bG == bro {
		brp = *(*int32)(unsafe.Add(a, uint32(dE)+56))
		ao6 = brp + l8
		goto Fo
	}
	ao5 = ao4 - 1
	if ao5 != 0 {
		ao4 = ao5
		l8 = l8 + 4
		goto acp
	}
	goto dQ
Fp:
	ao9 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	brr = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	l9 = ao8
acq:
	ao = brr + l9*36
	zb = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if 0 <= zb {
		goto acr
	}
acs:
	zc = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if 0 <= zc {
		goto act
	}
acu:
	zd = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if 0 <= zd {
		goto acv
	}
acw:
	brv = int32(*(*uint8)(unsafe.Add(a, uint32(ao9+l9*28)+24)))
	if brv == 137 {
		goto acx
	}
	apg = l9 + 1
	bry = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bry) <= uint32(apg) {
		goto bg
	}
	brz = int32(*(*uint8)(unsafe.Add(a, uint32(ao9+apg*28)+24)))
	if brz != 137 {
		goto bg
	}
	zg = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if 0 <= zg {
		goto acy
	}
acz:
	zh = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	if 0 <= zh {
		goto acA
	}
acB:
	apj = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	if apj < 0 {
		goto bg
	}
	zi = apj
acC:
	apk = l3 + int32(uint32(zi)>>3)&536870908
	brC = *(*int32)(unsafe.Add(a, uint32(apk)))
	*(*int32)(unsafe.Add(a, uint32(apk))) = int32(int64(brC) | int64(int32(1)<<(uint(zi)%32)))
bg:
	brD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bG != brD {
		goto acD
	}
	apm = 24
acE:
	apn = *(*int32)(unsafe.Add(a, uint32(apm+ao)))
	if 0 <= apn {
		l9 = apn
		goto acq
	}
	goto Fq
acr:
	apa = l3 + int32(uint32(zb)>>3)&536870908
	brs = *(*int32)(unsafe.Add(a, uint32(apa)))
	*(*int32)(unsafe.Add(a, uint32(apa))) = int32(int64(brs) | int64(int32(1)<<(uint(zb)%32)))
	goto acs
act:
	apb = l3 + int32(uint32(zc)>>3)&536870908
	brt = *(*int32)(unsafe.Add(a, uint32(apb)))
	*(*int32)(unsafe.Add(a, uint32(apb))) = int32(int64(brt) | int64(int32(1)<<(uint(zc)%32)))
	goto acu
acv:
	apc = l3 + int32(uint32(zd)>>3)&536870908
	bru = *(*int32)(unsafe.Add(a, uint32(apc)))
	*(*int32)(unsafe.Add(a, uint32(apc))) = int32(int64(bru) | int64(int32(1)<<(uint(zd)%32)))
	goto acw
acx:
	ze = *(*int32)(unsafe.Add(a, uint32(ao-16)))
	if 0 <= ze {
		goto acF
	}
acG:
	zf = *(*int32)(unsafe.Add(a, uint32(ao-24)))
	if 0 <= zf {
		goto acH
	}
acI:
	apf = *(*int32)(unsafe.Add(a, uint32(ao-20)))
	if 0 <= apf {
		zi = apf
		goto acC
	}
	goto bg
acF:
	apd = l3 + int32(uint32(ze)>>3)&536870908
	brw = *(*int32)(unsafe.Add(a, uint32(apd)))
	*(*int32)(unsafe.Add(a, uint32(apd))) = int32(int64(brw) | int64(int32(1)<<(uint(ze)%32)))
	goto acG
acH:
	ape = l3 + int32(uint32(zf)>>3)&536870908
	brx = *(*int32)(unsafe.Add(a, uint32(ape)))
	*(*int32)(unsafe.Add(a, uint32(ape))) = int32(int64(brx) | int64(int32(1)<<(uint(zf)%32)))
	goto acI
acy:
	aph = l3 + int32(uint32(zg)>>3)&536870908
	brA = *(*int32)(unsafe.Add(a, uint32(aph)))
	*(*int32)(unsafe.Add(a, uint32(aph))) = int32(int64(brA) | int64(int32(1)<<(uint(zg)%32)))
	goto acz
acA:
	api = l3 + int32(uint32(zh)>>3)&536870908
	brB = *(*int32)(unsafe.Add(a, uint32(api)))
	*(*int32)(unsafe.Add(a, uint32(api))) = int32(int64(brB) | int64(int32(1)<<(uint(zh)%32)))
	goto acB
acD:
	brE = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if brE == bG {
		goto acJ
	}
	apl = 32
acK:
	apm = apl
	goto acE
acJ:
	apl = 28
	goto acK
Di:
	ir = -520093698
	goto Dj
Dk:
	apq = ir | -2147483648
	goto Dl
Dm:
	fM = ir
	goto Dn
Do:
	apt = d + bH*24
	apu = *(*int32)(unsafe.Add(a, uint32(apt)))
	brM = int32(*(*uint8)(unsafe.Add(a, uint32(apr)+28)))
	apv = 2
	apw = int32(uint32(brM)>>(uint(apv)%32)) & 3
	if apw == apv {
		goto acL
	}
	apx = -520093697
acM:
	if apw != 0 {
		goto acN
	}
	apy = 0
acO:
	if fM&-2147482624 != 0 {
		goto acP
	}
	md = fM
acQ:
	apz = md | -2147483648
	apA = 1073741888
	if md&apA == apA {
		goto acR
	}
	zj = md
acS:
	apB = 1073742080
	if zj&apB == apB {
		goto acT
	}
	apC = zj
acU:
	apD = apy | apC
	if apu != apD {
		zk = apD
		apG = apu
		apH = apt
		goto Dp
	}
	is = ma
	goto dD
acL:
	apx = -1067384704
	goto acM
acN:
	apy = apx
	goto acO
acP:
	md = fM | -1073741824
	goto acQ
acR:
	zj = apz
	goto acS
acT:
	apC = apz
	goto acU
Dq:
	Fn9384(m, l0, l2, bH)
	a = m.M
	brN = m.ExcPending
	if brN != 0 {
		goto b
	}
	goto c
Ds:
	brR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	brS = *(*int32)(unsafe.Add(a, uint32(dF)+48))
	apM = *(*int32)(unsafe.Add(a, uint32(brR+brS*56)+20))
	if apM == 0 {
		goto dE
	}
	brT = *(*int32)(unsafe.Add(a, uint32(dF)+64))
	apN = apM
	me = 0
acV:
	brU = *(*int32)(unsafe.Add(a, uint32(brT+me)))
	if bH == brU {
		brV = *(*int32)(unsafe.Add(a, uint32(dF)+56))
		apP = brV + me
		goto Dt
	}
	apO = apN - 1
	if apO != 0 {
		apN = apO
		me = me + 4
		goto acV
	}
	goto dE
Du:
	apS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	brX = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	mf = apR
acW:
	ap = brX + mf*36
	zl = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if 0 <= zl {
		goto acX
	}
acY:
	zm = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if 0 <= zm {
		goto acZ
	}
ac0:
	zn = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if 0 <= zn {
		goto ac1
	}
ac2:
	br1 = int32(*(*uint8)(unsafe.Add(a, uint32(apS+mf*28)+24)))
	if br1 == 137 {
		goto ac3
	}
	apZ = mf + 1
	br4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(br4) <= uint32(apZ) {
		goto bh
	}
	br5 = int32(*(*uint8)(unsafe.Add(a, uint32(apS+apZ*28)+24)))
	if br5 != 137 {
		goto bh
	}
	zq = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	if 0 <= zq {
		goto ac4
	}
ac5:
	zr = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if 0 <= zr {
		goto ac6
	}
ac7:
	ap2 = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	if ap2 < 0 {
		goto bh
	}
	zs = ap2
ac8:
	ap3 = l3 + int32(uint32(zs)>>3)&536870908
	br8 = *(*int32)(unsafe.Add(a, uint32(ap3)))
	*(*int32)(unsafe.Add(a, uint32(ap3))) = int32(int64(br8) | int64(int32(1)<<(uint(zs)%32)))
bh:
	br9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bH != br9 {
		goto ac9
	}
	ap5 = 24
ada:
	ap6 = *(*int32)(unsafe.Add(a, uint32(ap5+ap)))
	if 0 <= ap6 {
		mf = ap6
		goto acW
	}
	goto Dv
acX:
	apT = l3 + int32(uint32(zl)>>3)&536870908
	brY = *(*int32)(unsafe.Add(a, uint32(apT)))
	*(*int32)(unsafe.Add(a, uint32(apT))) = int32(int64(brY) | int64(int32(1)<<(uint(zl)%32)))
	goto acY
acZ:
	apU = l3 + int32(uint32(zm)>>3)&536870908
	brZ = *(*int32)(unsafe.Add(a, uint32(apU)))
	*(*int32)(unsafe.Add(a, uint32(apU))) = int32(int64(brZ) | int64(int32(1)<<(uint(zm)%32)))
	goto ac0
ac1:
	apV = l3 + int32(uint32(zn)>>3)&536870908
	br0 = *(*int32)(unsafe.Add(a, uint32(apV)))
	*(*int32)(unsafe.Add(a, uint32(apV))) = int32(int64(br0) | int64(int32(1)<<(uint(zn)%32)))
	goto ac2
ac3:
	zo = *(*int32)(unsafe.Add(a, uint32(ap-16)))
	if 0 <= zo {
		goto adb
	}
adc:
	zp = *(*int32)(unsafe.Add(a, uint32(ap-24)))
	if 0 <= zp {
		goto add
	}
ade:
	apY = *(*int32)(unsafe.Add(a, uint32(ap-20)))
	if 0 <= apY {
		zs = apY
		goto ac8
	}
	goto bh
adb:
	apW = l3 + int32(uint32(zo)>>3)&536870908
	br2 = *(*int32)(unsafe.Add(a, uint32(apW)))
	*(*int32)(unsafe.Add(a, uint32(apW))) = int32(int64(br2) | int64(int32(1)<<(uint(zo)%32)))
	goto adc
add:
	apX = l3 + int32(uint32(zp)>>3)&536870908
	br3 = *(*int32)(unsafe.Add(a, uint32(apX)))
	*(*int32)(unsafe.Add(a, uint32(apX))) = int32(int64(br3) | int64(int32(1)<<(uint(zp)%32)))
	goto ade
ac4:
	ap0 = l3 + int32(uint32(zq)>>3)&536870908
	br6 = *(*int32)(unsafe.Add(a, uint32(ap0)))
	*(*int32)(unsafe.Add(a, uint32(ap0))) = int32(int64(br6) | int64(int32(1)<<(uint(zq)%32)))
	goto ac5
ac6:
	ap1 = l3 + int32(uint32(zr)>>3)&536870908
	br7 = *(*int32)(unsafe.Add(a, uint32(ap1)))
	*(*int32)(unsafe.Add(a, uint32(ap1))) = int32(int64(br7) | int64(int32(1)<<(uint(zr)%32)))
	goto ac7
ac9:
	bsa = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bsa == bH {
		goto adf
	}
	ap4 = 32
adg:
	ap5 = ap4
	goto ada
adf:
	ap4 = 28
	goto adg
fq:
	if zw < 0 {
		goto D
	}
	mh = d + zw*24
	aqc = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+4)))
	bsj = *(*int32)(unsafe.Add(a, uint32(mh)+20))
	if bsj|aqc&2 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(mh)+20)) = 0
	bsk = aqc & 253
	*(*uint8)(unsafe.Add(a, uint32(mh)+4)) = uint8(bsk)
	goto DA
dF:
	bsi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	zw = bsi
	goto fq
Dw:
	aqa = base.B2i32(mg == bsg)
	goto Dx
Dy:
	aqb = 2
	goto Dz
DC:
	bso = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bsp = *(*int32)(unsafe.Add(a, uint32(dG)+48))
	aqh = *(*int32)(unsafe.Add(a, uint32(bso+bsp*56)+20))
	if aqh == 0 {
		goto dG
	}
	bsq = *(*int32)(unsafe.Add(a, uint32(dG)+64))
	aqi = aqh
	mj = 0
adh:
	bsr = *(*int32)(unsafe.Add(a, uint32(bsq+mj)))
	if mi == bsr {
		bss = *(*int32)(unsafe.Add(a, uint32(dG)+56))
		aqk = bss + mj
		goto DD
	}
	aqj = aqi - 1
	if aqj != 0 {
		aqi = aqj
		mj = mj + 4
		goto adh
	}
	goto dG
DE:
	aqn = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bsu = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	mk = aqm
adi:
	aq = bsu + mk*36
	zx = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if 0 <= zx {
		goto adj
	}
adk:
	zy = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if 0 <= zy {
		goto adl
	}
adm:
	zz = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if 0 <= zz {
		goto adn
	}
ado:
	bsy = int32(*(*uint8)(unsafe.Add(a, uint32(aqn+mk*28)+24)))
	if bsy == 137 {
		goto adp
	}
	aqu = mk + 1
	bsB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bsB) <= uint32(aqu) {
		goto bi
	}
	bsC = int32(*(*uint8)(unsafe.Add(a, uint32(aqn+aqu*28)+24)))
	if bsC != 137 {
		goto bi
	}
	zC = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if 0 <= zC {
		goto adq
	}
adr:
	zD = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if 0 <= zD {
		goto ads
	}
adt:
	aqx = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	if aqx < 0 {
		goto bi
	}
	zE = aqx
adu:
	aqy = l3 + int32(uint32(zE)>>3)&536870908
	bsF = *(*int32)(unsafe.Add(a, uint32(aqy)))
	*(*int32)(unsafe.Add(a, uint32(aqy))) = int32(int64(bsF) | int64(int32(1)<<(uint(zE)%32)))
bi:
	bsG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if mi != bsG {
		goto adv
	}
	aqA = 24
adw:
	aqB = *(*int32)(unsafe.Add(a, uint32(aqA+aq)))
	if 0 <= aqB {
		mk = aqB
		goto adi
	}
	goto D
adj:
	aqo = l3 + int32(uint32(zx)>>3)&536870908
	bsv = *(*int32)(unsafe.Add(a, uint32(aqo)))
	*(*int32)(unsafe.Add(a, uint32(aqo))) = int32(int64(bsv) | int64(int32(1)<<(uint(zx)%32)))
	goto adk
adl:
	aqp = l3 + int32(uint32(zy)>>3)&536870908
	bsw = *(*int32)(unsafe.Add(a, uint32(aqp)))
	*(*int32)(unsafe.Add(a, uint32(aqp))) = int32(int64(bsw) | int64(int32(1)<<(uint(zy)%32)))
	goto adm
adn:
	aqq = l3 + int32(uint32(zz)>>3)&536870908
	bsx = *(*int32)(unsafe.Add(a, uint32(aqq)))
	*(*int32)(unsafe.Add(a, uint32(aqq))) = int32(int64(bsx) | int64(int32(1)<<(uint(zz)%32)))
	goto ado
adp:
	zA = *(*int32)(unsafe.Add(a, uint32(aq-16)))
	if 0 <= zA {
		goto adx
	}
ady:
	zB = *(*int32)(unsafe.Add(a, uint32(aq-24)))
	if 0 <= zB {
		goto adz
	}
adA:
	aqt = *(*int32)(unsafe.Add(a, uint32(aq-20)))
	if 0 <= aqt {
		zE = aqt
		goto adu
	}
	goto bi
adx:
	aqr = l3 + int32(uint32(zA)>>3)&536870908
	bsz = *(*int32)(unsafe.Add(a, uint32(aqr)))
	*(*int32)(unsafe.Add(a, uint32(aqr))) = int32(int64(bsz) | int64(int32(1)<<(uint(zA)%32)))
	goto ady
adz:
	aqs = l3 + int32(uint32(zB)>>3)&536870908
	bsA = *(*int32)(unsafe.Add(a, uint32(aqs)))
	*(*int32)(unsafe.Add(a, uint32(aqs))) = int32(int64(bsA) | int64(int32(1)<<(uint(zB)%32)))
	goto adA
adq:
	aqv = l3 + int32(uint32(zC)>>3)&536870908
	bsD = *(*int32)(unsafe.Add(a, uint32(aqv)))
	*(*int32)(unsafe.Add(a, uint32(aqv))) = int32(int64(bsD) | int64(int32(1)<<(uint(zC)%32)))
	goto adr
ads:
	aqw = l3 + int32(uint32(zD)>>3)&536870908
	bsE = *(*int32)(unsafe.Add(a, uint32(aqw)))
	*(*int32)(unsafe.Add(a, uint32(aqw))) = int32(int64(bsE) | int64(int32(1)<<(uint(zD)%32)))
	goto adt
adv:
	bsH = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bsH == mi {
		goto adB
	}
	aqz = 32
adC:
	aqA = aqz
	goto adw
adB:
	aqz = 28
	goto adC
DF:
	fN = 0
	goto aG
fr:
	aqC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aqC < 0 {
		mo = zF
		goto dI
	}
	bsM = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	aqD = bsM + aqC*24 + 20
	goto DG
DH:
	fN = 0
	goto aG
DI:
	bsO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aqE = bsO
	goto DJ
dH:
	bsX = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+4)))
	if bsX&16 != 0 {
		goto adD
	}
	aqI = mn
adE:
	mo = aqI
	goto dI
fs:
	aqH = Fn11331(m, ml+88, aqF)
	a = m.M
	if aqH == 0 {
		goto adF
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aqH)))
	bsV = *(*int32)(unsafe.Add(a, uint32(mm)+20))
	if bsV == iu {
		mn = mm
		goto dH
	}
	if iu != 0 {
		goto adG
	}
	bsW = int32(*(*uint8)(unsafe.Add(a, uint32(mm)+4)))
	if bsW&1 == 0 {
		mo = zF
		goto dI
	}
	mn = mm
	goto dH
DK:
	bsS = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+16)))
	if bsS&8 == 0 {
		goto fs
	}
	goto DL
adF:
	fN = 0
	goto aG
adG:
	fN = 0
	goto aG
adD:
	aqI = 0
	goto adE
DM:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	zG = -520094722
	goto DN
DO:
	iv = aqJ | -520094722
	goto DP
DQ:
	aqK = iv | -2147483648
	goto DR
DS:
	fO = iv
	goto DT
DU:
	aqN = d + bI*24
	aqO = *(*int32)(unsafe.Add(a, uint32(aqN)))
	bs2 = int32(*(*uint8)(unsafe.Add(a, uint32(aqL)+28)))
	aqP = 2
	aqQ = int32(uint32(bs2)>>(uint(aqP)%32)) & 3
	if aqQ == aqP {
		goto adH
	}
	aqR = -520093697
adI:
	if aqQ != 0 {
		goto adJ
	}
	aqS = 0
adK:
	if fO&-2147482624 != 0 {
		goto adL
	}
	mp = fO
adM:
	aqT = mp | -2147483648
	aqU = 1073741888
	if mp&aqU == aqU {
		goto adN
	}
	zH = mp
adO:
	aqV = 1073742080
	if zH&aqV == aqV {
		goto adP
	}
	aqW = zH
adQ:
	aqX = aqS | aqW
	if aqO != aqX {
		zI = aqX
		aq0 = aqO
		aq1 = aqN
		goto DV
	}
	goto aH
adH:
	aqR = -1067384704
	goto adI
adJ:
	aqS = aqR
	goto adK
adL:
	mp = fO | -1073741824
	goto adM
adN:
	zH = aqT
	goto adO
adP:
	aqW = aqT
	goto adQ
DW:
	Fn9384(m, l0, l2, bI)
	a = m.M
	bs3 = m.ExcPending
	if bs3 != 0 {
		goto b
	}
	goto c
DY:
	bs7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bs8 = *(*int32)(unsafe.Add(a, uint32(dH)+48))
	aq6 = *(*int32)(unsafe.Add(a, uint32(bs7+bs8*56)+20))
	if aq6 == 0 {
		goto dJ
	}
	bs9 = *(*int32)(unsafe.Add(a, uint32(dH)+64))
	aq7 = aq6
	mq = 0
adR:
	bta = *(*int32)(unsafe.Add(a, uint32(bs9+mq)))
	if bI == bta {
		btb = *(*int32)(unsafe.Add(a, uint32(dH)+56))
		aq9 = btb + mq
		goto DZ
	}
	aq8 = aq7 - 1
	if aq8 != 0 {
		aq7 = aq8
		mq = mq + 4
		goto adR
	}
	goto dJ
D0:
	arc = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	btd = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	mr = arb
adS:
	ar = btd + mr*36
	zJ = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if 0 <= zJ {
		goto adT
	}
adU:
	zK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if 0 <= zK {
		goto adV
	}
adW:
	zL = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if 0 <= zL {
		goto adX
	}
adY:
	bth = int32(*(*uint8)(unsafe.Add(a, uint32(arc+mr*28)+24)))
	if bth == 137 {
		goto adZ
	}
	arj = mr + 1
	btk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(btk) <= uint32(arj) {
		goto bj
	}
	btl = int32(*(*uint8)(unsafe.Add(a, uint32(arc+arj*28)+24)))
	if btl != 137 {
		goto bj
	}
	zO = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	if 0 <= zO {
		goto ad0
	}
ad1:
	zP = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if 0 <= zP {
		goto ad2
	}
ad3:
	arm = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	if arm < 0 {
		goto bj
	}
	zQ = arm
ad4:
	arn = l3 + int32(uint32(zQ)>>3)&536870908
	bto = *(*int32)(unsafe.Add(a, uint32(arn)))
	*(*int32)(unsafe.Add(a, uint32(arn))) = int32(int64(bto) | int64(int32(1)<<(uint(zQ)%32)))
bj:
	btp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bI != btp {
		goto ad5
	}
	arp = 24
ad6:
	arq = *(*int32)(unsafe.Add(a, uint32(arp+ar)))
	if 0 <= arq {
		mr = arq
		goto adS
	}
	goto aH
adT:
	ard = l3 + int32(uint32(zJ)>>3)&536870908
	bte = *(*int32)(unsafe.Add(a, uint32(ard)))
	*(*int32)(unsafe.Add(a, uint32(ard))) = int32(int64(bte) | int64(int32(1)<<(uint(zJ)%32)))
	goto adU
adV:
	are = l3 + int32(uint32(zK)>>3)&536870908
	btf = *(*int32)(unsafe.Add(a, uint32(are)))
	*(*int32)(unsafe.Add(a, uint32(are))) = int32(int64(btf) | int64(int32(1)<<(uint(zK)%32)))
	goto adW
adX:
	arf = l3 + int32(uint32(zL)>>3)&536870908
	btg = *(*int32)(unsafe.Add(a, uint32(arf)))
	*(*int32)(unsafe.Add(a, uint32(arf))) = int32(int64(btg) | int64(int32(1)<<(uint(zL)%32)))
	goto adY
adZ:
	zM = *(*int32)(unsafe.Add(a, uint32(ar-16)))
	if 0 <= zM {
		goto ad7
	}
ad8:
	zN = *(*int32)(unsafe.Add(a, uint32(ar-24)))
	if 0 <= zN {
		goto ad9
	}
aea:
	ari = *(*int32)(unsafe.Add(a, uint32(ar-20)))
	if 0 <= ari {
		zQ = ari
		goto ad4
	}
	goto bj
ad7:
	arg = l3 + int32(uint32(zM)>>3)&536870908
	bti = *(*int32)(unsafe.Add(a, uint32(arg)))
	*(*int32)(unsafe.Add(a, uint32(arg))) = int32(int64(bti) | int64(int32(1)<<(uint(zM)%32)))
	goto ad8
ad9:
	arh = l3 + int32(uint32(zN)>>3)&536870908
	btj = *(*int32)(unsafe.Add(a, uint32(arh)))
	*(*int32)(unsafe.Add(a, uint32(arh))) = int32(int64(btj) | int64(int32(1)<<(uint(zN)%32)))
	goto aea
ad0:
	ark = l3 + int32(uint32(zO)>>3)&536870908
	btm = *(*int32)(unsafe.Add(a, uint32(ark)))
	*(*int32)(unsafe.Add(a, uint32(ark))) = int32(int64(btm) | int64(int32(1)<<(uint(zO)%32)))
	goto ad1
ad2:
	arl = l3 + int32(uint32(zP)>>3)&536870908
	btn = *(*int32)(unsafe.Add(a, uint32(arl)))
	*(*int32)(unsafe.Add(a, uint32(arl))) = int32(int64(btn) | int64(int32(1)<<(uint(zP)%32)))
	goto ad3
ad5:
	btq = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if btq == bI {
		goto aeb
	}
	aro = 32
aec:
	arp = aro
	goto ad6
aeb:
	aro = 28
	goto aec
D1:
	aru = 0
	if base.B2i32(ars == aru)^base.B2i32(art&2 == aru) != 0 {
		goto Y
	}
	goto D2
D3:
	arv = 0
	goto D4
D6:
	btx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bty = *(*int32)(unsafe.Add(a, uint32(dI)+48))
	arA = *(*int32)(unsafe.Add(a, uint32(btx+bty*56)+20))
	if arA == 0 {
		goto dK
	}
	btz = *(*int32)(unsafe.Add(a, uint32(dI)+64))
	arB = arA
	mv = 0
aed:
	btA = *(*int32)(unsafe.Add(a, uint32(btz+mv)))
	if mu == btA {
		btB = *(*int32)(unsafe.Add(a, uint32(dI)+56))
		arD = btB + mv
		goto D7
	}
	arC = arB - 1
	if arC != 0 {
		arB = arC
		mv = mv + 4
		goto aed
	}
	goto dK
D8:
	arG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	btD = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	mw = arF
aee:
	as = btD + mw*36
	zR = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if 0 <= zR {
		goto aef
	}
aeg:
	zS = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if 0 <= zS {
		goto aeh
	}
aei:
	zT = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if 0 <= zT {
		goto aej
	}
aek:
	btH = int32(*(*uint8)(unsafe.Add(a, uint32(arG+mw*28)+24)))
	if btH == 137 {
		goto ael
	}
	arN = mw + 1
	btK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(btK) <= uint32(arN) {
		goto bk
	}
	btL = int32(*(*uint8)(unsafe.Add(a, uint32(arG+arN*28)+24)))
	if btL != 137 {
		goto bk
	}
	zW = *(*int32)(unsafe.Add(a, uint32(as)+56))
	if 0 <= zW {
		goto aem
	}
aen:
	zX = *(*int32)(unsafe.Add(a, uint32(as)+48))
	if 0 <= zX {
		goto aeo
	}
aep:
	arQ = *(*int32)(unsafe.Add(a, uint32(as)+52))
	if arQ < 0 {
		goto bk
	}
	zY = arQ
aeq:
	arR = l3 + int32(uint32(zY)>>3)&536870908
	btO = *(*int32)(unsafe.Add(a, uint32(arR)))
	*(*int32)(unsafe.Add(a, uint32(arR))) = int32(int64(btO) | int64(int32(1)<<(uint(zY)%32)))
bk:
	btP = *(*int32)(unsafe.Add(a, uint32(as)))
	if mu != btP {
		goto aer
	}
	arT = 24
aes:
	arU = *(*int32)(unsafe.Add(a, uint32(arT+as)))
	if 0 <= arU {
		mw = arU
		goto aee
	}
	goto Y
aef:
	arH = l3 + int32(uint32(zR)>>3)&536870908
	btE = *(*int32)(unsafe.Add(a, uint32(arH)))
	*(*int32)(unsafe.Add(a, uint32(arH))) = int32(int64(btE) | int64(int32(1)<<(uint(zR)%32)))
	goto aeg
aeh:
	arI = l3 + int32(uint32(zS)>>3)&536870908
	btF = *(*int32)(unsafe.Add(a, uint32(arI)))
	*(*int32)(unsafe.Add(a, uint32(arI))) = int32(int64(btF) | int64(int32(1)<<(uint(zS)%32)))
	goto aei
aej:
	arJ = l3 + int32(uint32(zT)>>3)&536870908
	btG = *(*int32)(unsafe.Add(a, uint32(arJ)))
	*(*int32)(unsafe.Add(a, uint32(arJ))) = int32(int64(btG) | int64(int32(1)<<(uint(zT)%32)))
	goto aek
ael:
	zU = *(*int32)(unsafe.Add(a, uint32(as-16)))
	if 0 <= zU {
		goto aet
	}
aeu:
	zV = *(*int32)(unsafe.Add(a, uint32(as-24)))
	if 0 <= zV {
		goto aev
	}
aew:
	arM = *(*int32)(unsafe.Add(a, uint32(as-20)))
	if 0 <= arM {
		zY = arM
		goto aeq
	}
	goto bk
aet:
	arK = l3 + int32(uint32(zU)>>3)&536870908
	btI = *(*int32)(unsafe.Add(a, uint32(arK)))
	*(*int32)(unsafe.Add(a, uint32(arK))) = int32(int64(btI) | int64(int32(1)<<(uint(zU)%32)))
	goto aeu
aev:
	arL = l3 + int32(uint32(zV)>>3)&536870908
	btJ = *(*int32)(unsafe.Add(a, uint32(arL)))
	*(*int32)(unsafe.Add(a, uint32(arL))) = int32(int64(btJ) | int64(int32(1)<<(uint(zV)%32)))
	goto aew
aem:
	arO = l3 + int32(uint32(zW)>>3)&536870908
	btM = *(*int32)(unsafe.Add(a, uint32(arO)))
	*(*int32)(unsafe.Add(a, uint32(arO))) = int32(int64(btM) | int64(int32(1)<<(uint(zW)%32)))
	goto aen
aeo:
	arP = l3 + int32(uint32(zX)>>3)&536870908
	btN = *(*int32)(unsafe.Add(a, uint32(arP)))
	*(*int32)(unsafe.Add(a, uint32(arP))) = int32(int64(btN) | int64(int32(1)<<(uint(zX)%32)))
	goto aep
aer:
	btQ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if btQ == mu {
		goto aex
	}
	arS = 32
aey:
	arT = arS
	goto aes
aex:
	arS = 28
	goto aey
D9:
	btS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if btS&2 != 0 {
		goto aez
	}
	btU = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	btV = *(*int32)(unsafe.Add(a, uint32(g)+32))
	iw = btU + btV<<4
aeA:
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(iw)+8)))
	switch zZ - 7 {
	case 0:
		goto aeB
	default:
	case 4:
		bK = -521143298
		goto E
	}
	asx = int32(1) << (uint(zZ) % 32)
	bt3 = int32(*(*uint8)(unsafe.Add(a, uint32(iw)+9)))
	if bt3 != 0 {
		goto aeC
	}
	if zZ == 6 {
		goto aeD
	}
	asy = asx
aeE:
	bK = asy
	goto E
aeB:
	btW = int32(*(*uint8)(unsafe.Add(a, uint32(iw)+9)))
	if btW != 0 {
		goto aeF
	}
	dJ = -2147483520
aeG:
	fP = *(*int32)(unsafe.Add(a, uint32(iw)))
	btX = *(*int32)(unsafe.Add(a, uint32(fP)+24))
	if btX == 0 {
		goto aeH
	}
	btY = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+8)))
	if btY&4 != 0 {
		goto aeI
	}
	ask = *(*int32)(unsafe.Add(a, uint32(fP)+20))
	if ask == 0 {
		fS = dJ
		goto ak
	}
	ix = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	z4 = 24
	asl = ask * z4
	asm = asl - z4
	btZ = base.I32_div_u_s(asm, z4)
	if btZ&1 != 0 {
		goto aeJ
	}
	asn = int32(*(*uint8)(unsafe.Add(a, uint32(ix)+8)))
	if asn != 0 {
		goto aeK
	}
	asp = dJ
aeL:
	z5 = asp
	asq = ix + 24
aeM:
	if uint32(asm) < 24 {
		fS = z5
		goto ak
	}
	fR = asq
	z6 = z5
aeN:
	asr = int32(*(*uint8)(unsafe.Add(a, uint32(fR+8))))
	if asr != 0 {
		goto aeO
	}
	z7 = z6
aeP:
	ast = int32(*(*uint8)(unsafe.Add(a, uint32(fR+32))))
	if ast != 0 {
		goto aeQ
	}
	z8 = z7
aeR:
	asv = fR + 48
	if asv != ix+asl {
		fR = asv
		z6 = z8
		goto aeN
	}
	fS = z8
ak:
	asw = fS
aeS:
	bK = asw
	goto E
aez:
	btT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	iw = btT
	goto aeA
aeF:
	dJ = -1073741696
	goto aeG
aeH:
	asw = dJ | 536870912
	goto aeS
aeI:
	z0 = dJ | 2097152
	arV = *(*int32)(unsafe.Add(a, uint32(fP)+20))
	if arV == 0 {
		fS = z0
		goto ak
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	arW = 4
	arX = arV << (uint(arW) % 32)
	arY = arX - 16
	arZ = (int32(uint32(arY)>>(uint(arW)%32)) + 1) & 3
	if arZ == 0 {
		goto aeT
	}
	z2 = z1
	ar0 = arZ << 4
	ar1 = z0
aeU:
	ar2 = int32(*(*uint8)(unsafe.Add(a, uint32(z2+8))))
	if ar2 != 0 {
		goto aeV
	}
	ar3 = 0
aeW:
	ar4 = ar3 | ar1
	ar5 = 16
	ar6 = z2 + ar5
	ar7 = ar0 - ar5
	if ar7 != 0 {
		z2 = ar6
		ar0 = ar7
		ar1 = ar4
		goto aeU
	}
	ar8 = ar6
	z3 = ar4
aeX:
	if uint32(arY) < 48 {
		fS = z3
		goto ak
	}
	fQ = ar8
	ar9 = z3
aeY:
	asa = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+56))))
	if asa != 0 {
		goto aeZ
	}
	asb = 0
ae0:
	asc = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+40))))
	if asc != 0 {
		goto ae1
	}
	asd = 0
ae2:
	ase = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+24))))
	if ase != 0 {
		goto ae3
	}
	asf = 0
ae4:
	asg = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+8))))
	if asg != 0 {
		goto ae5
	}
	ash = 0
ae6:
	asi = asb | (asd | (asf | (ash | ar9)))
	asj = fQ - -64
	if asj != z1+arX {
		fQ = asj
		ar9 = asi
		goto aeY
	}
	fS = asi
	goto ak
aeT:
	ar8 = z1
	z3 = z0
	goto aeX
aeV:
	ar3 = int32(1024) << (uint(ar2) % 32)
	goto aeW
aeZ:
	asb = int32(1024) << (uint(asa) % 32)
	goto ae0
ae1:
	asd = int32(1024) << (uint(asc) % 32)
	goto ae2
ae3:
	asf = int32(1024) << (uint(ase) % 32)
	goto ae4
ae5:
	ash = int32(1024) << (uint(asg) % 32)
	goto ae6
aeJ:
	z5 = dJ
	asq = ix
	goto aeM
aeK:
	bt0 = *(*int32)(unsafe.Add(a, uint32(ix)+20))
	if bt0 != 0 {
		goto ae7
	}
	aso = 4194304
ae8:
	asp = int32(int64(int32(1024)<<(uint(asn)%32))|int64(aso)) | dJ
	goto aeL
ae7:
	aso = 8388608
	goto ae8
aeO:
	bt1 = *(*int32)(unsafe.Add(a, uint32(fR+20)))
	if bt1 != 0 {
		goto ae9
	}
	ass = 4194304
afa:
	z7 = int32(int64(int32(1024)<<(uint(asr)%32))|int64(ass)) | z6
	goto aeP
ae9:
	ass = 8388608
	goto afa
aeQ:
	bt2 = *(*int32)(unsafe.Add(a, uint32(fR+44)))
	if bt2 != 0 {
		goto afb
	}
	asu = 4194304
afc:
	z8 = int32(int64(int32(1024)<<(uint(ast)%32))|int64(asu)) | z7
	goto aeR
afb:
	asu = 8388608
	goto afc
aeC:
	bK = int32(int64(asx) | int64(int32(-1073741824)))
	goto E
aeD:
	asy = -2147483584
	goto aeE
Ea:
	asC = -520094722
	goto Eb
Ec:
	asD = mx | -2147483648
	goto Ed
Ee:
	fT = mx
	goto Ef
Eg:
	asG = d + bJ*24
	asH = *(*int32)(unsafe.Add(a, uint32(asG)))
	bt7 = int32(*(*uint8)(unsafe.Add(a, uint32(asE)+28)))
	asI = 2
	asJ = int32(uint32(bt7)>>(uint(asI)%32)) & 3
	if asJ == asI {
		goto afd
	}
	asK = -520093697
afe:
	if asJ != 0 {
		goto aff
	}
	asL = 0
afg:
	if fT&-2147482624 != 0 {
		goto afh
	}
	my = fT
afi:
	asM = my | -2147483648
	asN = 1073741888
	if my&asN == asN {
		goto afj
	}
	z9 = my
afk:
	asO = 1073742080
	if z9&asO == asO {
		goto afl
	}
	asP = z9
afm:
	asQ = asL | asP
	if asH != asQ {
		Aa = asQ
		asT = asH
		asU = asG
		goto Eh
	}
	b = c
	goto a
afd:
	asK = -1067384704
	goto afe
aff:
	asL = asK
	goto afg
afh:
	my = fT | -1073741824
	goto afi
afj:
	z9 = asM
	goto afk
afl:
	asP = asM
	goto afm
Ei:
	Fn9384(m, l0, l2, bJ)
	a = m.M
	bt8 = m.ExcPending
	if bt8 != 0 {
		goto b
	}
	goto c
Ek:
	buc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bud = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	asZ = *(*int32)(unsafe.Add(a, uint32(buc+bud*56)+20))
	if asZ == 0 {
		goto dL
	}
	bue = *(*int32)(unsafe.Add(a, uint32(dK)+64))
	as0 = asZ
	mz = 0
afn:
	buf = *(*int32)(unsafe.Add(a, uint32(bue+mz)))
	if bJ == buf {
		bug = *(*int32)(unsafe.Add(a, uint32(dK)+56))
		as2 = bug + mz
		goto El
	}
	as1 = as0 - 1
	if as1 != 0 {
		as0 = as1
		mz = mz + 4
		goto afn
	}
	goto dL
Em:
	as5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bui = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	mA = as4
afo:
	at = bui + mA*36
	Ab = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if 0 <= Ab {
		goto afp
	}
afq:
	Ac = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if 0 <= Ac {
		goto afr
	}
afs:
	Ad = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if 0 <= Ad {
		goto aft
	}
afu:
	bum = int32(*(*uint8)(unsafe.Add(a, uint32(as5+mA*28)+24)))
	if bum == 137 {
		goto afv
	}
	atc = mA + 1
	bup = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bup) <= uint32(atc) {
		goto bl
	}
	buq = int32(*(*uint8)(unsafe.Add(a, uint32(as5+atc*28)+24)))
	if buq != 137 {
		goto bl
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if 0 <= Ag {
		goto afw
	}
afx:
	Ah = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if 0 <= Ah {
		goto afy
	}
afz:
	atf = *(*int32)(unsafe.Add(a, uint32(at)+52))
	if atf < 0 {
		goto bl
	}
	Ai = atf
afA:
	atg = l3 + int32(uint32(Ai)>>3)&536870908
	but = *(*int32)(unsafe.Add(a, uint32(atg)))
	*(*int32)(unsafe.Add(a, uint32(atg))) = int32(int64(but) | int64(int32(1)<<(uint(Ai)%32)))
bl:
	buu = *(*int32)(unsafe.Add(a, uint32(at)))
	if bJ != buu {
		goto afB
	}
	ati = 24
afC:
	atj = *(*int32)(unsafe.Add(a, uint32(ati+at)))
	if 0 <= atj {
		mA = atj
		goto afo
	}
	goto En
afp:
	as6 = l3 + int32(uint32(Ab)>>3)&536870908
	buj = *(*int32)(unsafe.Add(a, uint32(as6)))
	*(*int32)(unsafe.Add(a, uint32(as6))) = int32(int64(buj) | int64(int32(1)<<(uint(Ab)%32)))
	goto afq
afr:
	as7 = l3 + int32(uint32(Ac)>>3)&536870908
	buk = *(*int32)(unsafe.Add(a, uint32(as7)))
	*(*int32)(unsafe.Add(a, uint32(as7))) = int32(int64(buk) | int64(int32(1)<<(uint(Ac)%32)))
	goto afs
aft:
	as8 = l3 + int32(uint32(Ad)>>3)&536870908
	bul = *(*int32)(unsafe.Add(a, uint32(as8)))
	*(*int32)(unsafe.Add(a, uint32(as8))) = int32(int64(bul) | int64(int32(1)<<(uint(Ad)%32)))
	goto afu
afv:
	Ae = *(*int32)(unsafe.Add(a, uint32(at-16)))
	if 0 <= Ae {
		goto afD
	}
afE:
	Af = *(*int32)(unsafe.Add(a, uint32(at-24)))
	if 0 <= Af {
		goto afF
	}
afG:
	atb = *(*int32)(unsafe.Add(a, uint32(at-20)))
	if 0 <= atb {
		Ai = atb
		goto afA
	}
	goto bl
afD:
	as9 = l3 + int32(uint32(Ae)>>3)&536870908
	bun = *(*int32)(unsafe.Add(a, uint32(as9)))
	*(*int32)(unsafe.Add(a, uint32(as9))) = int32(int64(bun) | int64(int32(1)<<(uint(Ae)%32)))
	goto afE
afF:
	ata = l3 + int32(uint32(Af)>>3)&536870908
	buo = *(*int32)(unsafe.Add(a, uint32(ata)))
	*(*int32)(unsafe.Add(a, uint32(ata))) = int32(int64(buo) | int64(int32(1)<<(uint(Af)%32)))
	goto afG
afw:
	atd = l3 + int32(uint32(Ag)>>3)&536870908
	bur = *(*int32)(unsafe.Add(a, uint32(atd)))
	*(*int32)(unsafe.Add(a, uint32(atd))) = int32(int64(bur) | int64(int32(1)<<(uint(Ag)%32)))
	goto afx
afy:
	ate = l3 + int32(uint32(Ah)>>3)&536870908
	bus = *(*int32)(unsafe.Add(a, uint32(ate)))
	*(*int32)(unsafe.Add(a, uint32(ate))) = int32(int64(bus) | int64(int32(1)<<(uint(Ah)%32)))
	goto afz
afB:
	buv = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if buv == bJ {
		goto afH
	}
	ath = 32
afI:
	ati = ath
	goto afC
afH:
	ath = 28
	goto afI
CW:
	atl = d + bL*24
	atm = *(*int32)(unsafe.Add(a, uint32(atl)))
	buy = int32(*(*uint8)(unsafe.Add(a, uint32(atk)+28)))
	if buy&4 != 0 {
		goto afJ
	}
	Aj = -520094722
afK:
	if atm != Aj {
		Ak = Aj
		atq = atm
		atr = atl
		goto CX
	}
	goto aF
afJ:
	Aj = -520093697
	goto afK
CY:
	Fn9384(m, l0, l2, bL)
	a = m.M
	buz = m.ExcPending
	if buz != 0 {
		goto b
	}
	goto c
C0:
	buD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	buE = *(*int32)(unsafe.Add(a, uint32(dL)+48))
	atw = *(*int32)(unsafe.Add(a, uint32(buD+buE*56)+20))
	if atw == 0 {
		goto dB
	}
	buF = *(*int32)(unsafe.Add(a, uint32(dL)+64))
	atx = atw
	mB = 0
afL:
	buG = *(*int32)(unsafe.Add(a, uint32(buF+mB)))
	if bL == buG {
		buH = *(*int32)(unsafe.Add(a, uint32(dL)+56))
		atz = buH + mB
		goto C1
	}
	aty = atx - 1
	if aty != 0 {
		atx = aty
		mB = mB + 4
		goto afL
	}
	goto dB
C2:
	atC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	buJ = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	mC = atB
afM:
	au = buJ + mC*36
	Al = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if 0 <= Al {
		goto afN
	}
afO:
	Am = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if 0 <= Am {
		goto afP
	}
afQ:
	An = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if 0 <= An {
		goto afR
	}
afS:
	buN = int32(*(*uint8)(unsafe.Add(a, uint32(atC+mC*28)+24)))
	if buN == 137 {
		goto afT
	}
	atJ = mC + 1
	buQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(buQ) <= uint32(atJ) {
		goto bm
	}
	buR = int32(*(*uint8)(unsafe.Add(a, uint32(atC+atJ*28)+24)))
	if buR != 137 {
		goto bm
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if 0 <= Aq {
		goto afU
	}
afV:
	Ar = *(*int32)(unsafe.Add(a, uint32(au)+48))
	if 0 <= Ar {
		goto afW
	}
afX:
	atM = *(*int32)(unsafe.Add(a, uint32(au)+52))
	if atM < 0 {
		goto bm
	}
	As = atM
afY:
	atN = l3 + int32(uint32(As)>>3)&536870908
	buU = *(*int32)(unsafe.Add(a, uint32(atN)))
	*(*int32)(unsafe.Add(a, uint32(atN))) = int32(int64(buU) | int64(int32(1)<<(uint(As)%32)))
bm:
	buV = *(*int32)(unsafe.Add(a, uint32(au)))
	if bL != buV {
		goto afZ
	}
	atP = 24
af0:
	atQ = *(*int32)(unsafe.Add(a, uint32(atP+au)))
	if 0 <= atQ {
		mC = atQ
		goto afM
	}
	goto aF
afN:
	atD = l3 + int32(uint32(Al)>>3)&536870908
	buK = *(*int32)(unsafe.Add(a, uint32(atD)))
	*(*int32)(unsafe.Add(a, uint32(atD))) = int32(int64(buK) | int64(int32(1)<<(uint(Al)%32)))
	goto afO
afP:
	atE = l3 + int32(uint32(Am)>>3)&536870908
	buL = *(*int32)(unsafe.Add(a, uint32(atE)))
	*(*int32)(unsafe.Add(a, uint32(atE))) = int32(int64(buL) | int64(int32(1)<<(uint(Am)%32)))
	goto afQ
afR:
	atF = l3 + int32(uint32(An)>>3)&536870908
	buM = *(*int32)(unsafe.Add(a, uint32(atF)))
	*(*int32)(unsafe.Add(a, uint32(atF))) = int32(int64(buM) | int64(int32(1)<<(uint(An)%32)))
	goto afS
afT:
	Ao = *(*int32)(unsafe.Add(a, uint32(au-16)))
	if 0 <= Ao {
		goto af1
	}
af2:
	Ap = *(*int32)(unsafe.Add(a, uint32(au-24)))
	if 0 <= Ap {
		goto af3
	}
af4:
	atI = *(*int32)(unsafe.Add(a, uint32(au-20)))
	if 0 <= atI {
		As = atI
		goto afY
	}
	goto bm
af1:
	atG = l3 + int32(uint32(Ao)>>3)&536870908
	buO = *(*int32)(unsafe.Add(a, uint32(atG)))
	*(*int32)(unsafe.Add(a, uint32(atG))) = int32(int64(buO) | int64(int32(1)<<(uint(Ao)%32)))
	goto af2
af3:
	atH = l3 + int32(uint32(Ap)>>3)&536870908
	buP = *(*int32)(unsafe.Add(a, uint32(atH)))
	*(*int32)(unsafe.Add(a, uint32(atH))) = int32(int64(buP) | int64(int32(1)<<(uint(Ap)%32)))
	goto af4
afU:
	atK = l3 + int32(uint32(Aq)>>3)&536870908
	buS = *(*int32)(unsafe.Add(a, uint32(atK)))
	*(*int32)(unsafe.Add(a, uint32(atK))) = int32(int64(buS) | int64(int32(1)<<(uint(Aq)%32)))
	goto afV
afW:
	atL = l3 + int32(uint32(Ar)>>3)&536870908
	buT = *(*int32)(unsafe.Add(a, uint32(atL)))
	*(*int32)(unsafe.Add(a, uint32(atL))) = int32(int64(buT) | int64(int32(1)<<(uint(Ar)%32)))
	goto afX
afZ:
	buW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if buW == bL {
		goto af5
	}
	atO = 32
af6:
	atP = atO
	goto af0
af5:
	atO = 28
	goto af6
C3:
	buY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if buY&2 != 0 {
		goto af7
	}
	bu0 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bu1 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	iy = bu0 + bu1<<4
af8:
	At = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+8)))
	switch At - 7 {
	case 0:
		goto af9
	default:
	case 4:
		bN = -521143298
		goto C
	}
	aut = int32(1) << (uint(At) % 32)
	bu9 = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+9)))
	if bu9 != 0 {
		goto aga
	}
	if At == 6 {
		goto agb
	}
	auu = aut
agc:
	bN = auu
	goto C
af9:
	bu2 = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+9)))
	if bu2 != 0 {
		goto agd
	}
	dM = -2147483520
age:
	fU = *(*int32)(unsafe.Add(a, uint32(iy)))
	bu3 = *(*int32)(unsafe.Add(a, uint32(fU)+24))
	if bu3 == 0 {
		goto agf
	}
	bu4 = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+8)))
	if bu4&4 != 0 {
		goto agg
	}
	aug = *(*int32)(unsafe.Add(a, uint32(fU)+20))
	if aug == 0 {
		fX = dM
		goto al
	}
	iz = *(*int32)(unsafe.Add(a, uint32(fU)+16))
	Ay = 24
	auh = aug * Ay
	aui = auh - Ay
	bu5 = base.I32_div_u_s(aui, Ay)
	if bu5&1 != 0 {
		goto agh
	}
	auj = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+8)))
	if auj != 0 {
		goto agi
	}
	aul = dM
agj:
	Az = aul
	aum = iz + 24
agk:
	if uint32(aui) < 24 {
		fX = Az
		goto al
	}
	fW = aum
	AA = Az
agl:
	aun = int32(*(*uint8)(unsafe.Add(a, uint32(fW+8))))
	if aun != 0 {
		goto agm
	}
	AB = AA
agn:
	aup = int32(*(*uint8)(unsafe.Add(a, uint32(fW+32))))
	if aup != 0 {
		goto ago
	}
	AC = AB
agp:
	aur = fW + 48
	if aur != iz+auh {
		fW = aur
		AA = AC
		goto agl
	}
	fX = AC
al:
	aus = fX
agq:
	bN = aus
	goto C
af7:
	buZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	iy = buZ
	goto af8
agd:
	dM = -1073741696
	goto age
agf:
	aus = dM | 536870912
	goto agq
agg:
	Au = dM | 2097152
	atR = *(*int32)(unsafe.Add(a, uint32(fU)+20))
	if atR == 0 {
		fX = Au
		goto al
	}
	Av = *(*int32)(unsafe.Add(a, uint32(fU)+16))
	atS = 4
	atT = atR << (uint(atS) % 32)
	atU = atT - 16
	atV = (int32(uint32(atU)>>(uint(atS)%32)) + 1) & 3
	if atV == 0 {
		goto agr
	}
	Aw = Av
	atW = atV << 4
	atX = Au
ags:
	atY = int32(*(*uint8)(unsafe.Add(a, uint32(Aw+8))))
	if atY != 0 {
		goto agt
	}
	atZ = 0
agu:
	at0 = atZ | atX
	at1 = 16
	at2 = Aw + at1
	at3 = atW - at1
	if at3 != 0 {
		Aw = at2
		atW = at3
		atX = at0
		goto ags
	}
	at4 = at2
	Ax = at0
agv:
	if uint32(atU) < 48 {
		fX = Ax
		goto al
	}
	fV = at4
	at5 = Ax
agw:
	at6 = int32(*(*uint8)(unsafe.Add(a, uint32(fV+56))))
	if at6 != 0 {
		goto agx
	}
	at7 = 0
agy:
	at8 = int32(*(*uint8)(unsafe.Add(a, uint32(fV+40))))
	if at8 != 0 {
		goto agz
	}
	at9 = 0
agA:
	aua = int32(*(*uint8)(unsafe.Add(a, uint32(fV+24))))
	if aua != 0 {
		goto agB
	}
	aub = 0
agC:
	auc = int32(*(*uint8)(unsafe.Add(a, uint32(fV+8))))
	if auc != 0 {
		goto agD
	}
	aud = 0
agE:
	aue = at7 | (at9 | (aub | (aud | at5)))
	auf = fV - -64
	if auf != Av+atT {
		fV = auf
		at5 = aue
		goto agw
	}
	fX = aue
	goto al
agr:
	at4 = Av
	Ax = Au
	goto agv
agt:
	atZ = int32(1024) << (uint(atY) % 32)
	goto agu
agx:
	at7 = int32(1024) << (uint(at6) % 32)
	goto agy
agz:
	at9 = int32(1024) << (uint(at8) % 32)
	goto agA
agB:
	aub = int32(1024) << (uint(aua) % 32)
	goto agC
agD:
	aud = int32(1024) << (uint(auc) % 32)
	goto agE
agh:
	Az = dM
	aum = iz
	goto agk
agi:
	bu6 = *(*int32)(unsafe.Add(a, uint32(iz)+20))
	if bu6 != 0 {
		goto agF
	}
	auk = 4194304
agG:
	aul = int32(int64(int32(1024)<<(uint(auj)%32))|int64(auk)) | dM
	goto agj
agF:
	auk = 8388608
	goto agG
agm:
	bu7 = *(*int32)(unsafe.Add(a, uint32(fW+20)))
	if bu7 != 0 {
		goto agH
	}
	auo = 4194304
agI:
	AB = int32(int64(int32(1024)<<(uint(aun)%32))|int64(auo)) | AA
	goto agn
agH:
	auo = 8388608
	goto agI
ago:
	bu8 = *(*int32)(unsafe.Add(a, uint32(fW+44)))
	if bu8 != 0 {
		goto agJ
	}
	auq = 4194304
agK:
	AC = int32(int64(int32(1024)<<(uint(aup)%32))|int64(auq)) | AB
	goto agp
agJ:
	auq = 8388608
	goto agK
aga:
	bN = int32(int64(aut) | int64(int32(-1073741824)))
	goto C
agb:
	auu = -2147483584
	goto agc
C4:
	auy = -520094722
	goto C5
C6:
	auz = mD | -2147483648
	goto C7
C8:
	fY = mD
	goto C9
Da:
	auC = d + bM*24
	auD = *(*int32)(unsafe.Add(a, uint32(auC)))
	bvd = int32(*(*uint8)(unsafe.Add(a, uint32(auA)+28)))
	auE = 2
	auF = int32(uint32(bvd)>>(uint(auE)%32)) & 3
	if auF == auE {
		goto agL
	}
	auG = -520093697
agM:
	if auF != 0 {
		goto agN
	}
	auH = 0
agO:
	if fY&-2147482624 != 0 {
		goto agP
	}
	mE = fY
agQ:
	auI = mE | -2147483648
	auJ = 1073741888
	if mE&auJ == auJ {
		goto agR
	}
	AD = mE
agS:
	auK = 1073742080
	if AD&auK == auK {
		goto agT
	}
	auL = AD
agU:
	auM = auH | auL
	if auD != auM {
		AE = auM
		auP = auD
		auQ = auC
		goto Db
	}
	b = c
	goto a
agL:
	auG = -1067384704
	goto agM
agN:
	auH = auG
	goto agO
agP:
	mE = fY | -1073741824
	goto agQ
agR:
	AD = auI
	goto agS
agT:
	auL = auI
	goto agU
Dc:
	Fn9384(m, l0, l2, bM)
	a = m.M
	bve = m.ExcPending
	if bve != 0 {
		goto b
	}
	goto c
De:
	bvi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bvj = *(*int32)(unsafe.Add(a, uint32(dN)+48))
	auV = *(*int32)(unsafe.Add(a, uint32(bvi+bvj*56)+20))
	if auV == 0 {
		goto dC
	}
	bvk = *(*int32)(unsafe.Add(a, uint32(dN)+64))
	auW = auV
	mF = 0
agV:
	bvl = *(*int32)(unsafe.Add(a, uint32(bvk+mF)))
	if bM == bvl {
		bvm = *(*int32)(unsafe.Add(a, uint32(dN)+56))
		auY = bvm + mF
		goto Df
	}
	auX = auW - 1
	if auX != 0 {
		auW = auX
		mF = mF + 4
		goto agV
	}
	goto dC
Dg:
	au1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bvo = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	mG = au0
agW:
	av = bvo + mG*36
	AF = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if 0 <= AF {
		goto agX
	}
agY:
	AG = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if 0 <= AG {
		goto agZ
	}
ag0:
	AH = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if 0 <= AH {
		goto ag1
	}
ag2:
	bvs = int32(*(*uint8)(unsafe.Add(a, uint32(au1+mG*28)+24)))
	if bvs == 137 {
		goto ag3
	}
	au8 = mG + 1
	bvv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bvv) <= uint32(au8) {
		goto bn
	}
	bvw = int32(*(*uint8)(unsafe.Add(a, uint32(au1+au8*28)+24)))
	if bvw != 137 {
		goto bn
	}
	AK = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if 0 <= AK {
		goto ag4
	}
ag5:
	AL = *(*int32)(unsafe.Add(a, uint32(av)+48))
	if 0 <= AL {
		goto ag6
	}
ag7:
	avb = *(*int32)(unsafe.Add(a, uint32(av)+52))
	if avb < 0 {
		goto bn
	}
	AM = avb
ag8:
	avc = l3 + int32(uint32(AM)>>3)&536870908
	bvz = *(*int32)(unsafe.Add(a, uint32(avc)))
	*(*int32)(unsafe.Add(a, uint32(avc))) = int32(int64(bvz) | int64(int32(1)<<(uint(AM)%32)))
bn:
	bvA = *(*int32)(unsafe.Add(a, uint32(av)))
	if bM != bvA {
		goto ag9
	}
	ave = 24
aha:
	avf = *(*int32)(unsafe.Add(a, uint32(ave+av)))
	if 0 <= avf {
		mG = avf
		goto agW
	}
	goto Dh
agX:
	au2 = l3 + int32(uint32(AF)>>3)&536870908
	bvp = *(*int32)(unsafe.Add(a, uint32(au2)))
	*(*int32)(unsafe.Add(a, uint32(au2))) = int32(int64(bvp) | int64(int32(1)<<(uint(AF)%32)))
	goto agY
agZ:
	au3 = l3 + int32(uint32(AG)>>3)&536870908
	bvq = *(*int32)(unsafe.Add(a, uint32(au3)))
	*(*int32)(unsafe.Add(a, uint32(au3))) = int32(int64(bvq) | int64(int32(1)<<(uint(AG)%32)))
	goto ag0
ag1:
	au4 = l3 + int32(uint32(AH)>>3)&536870908
	bvr = *(*int32)(unsafe.Add(a, uint32(au4)))
	*(*int32)(unsafe.Add(a, uint32(au4))) = int32(int64(bvr) | int64(int32(1)<<(uint(AH)%32)))
	goto ag2
ag3:
	AI = *(*int32)(unsafe.Add(a, uint32(av-16)))
	if 0 <= AI {
		goto ahb
	}
ahc:
	AJ = *(*int32)(unsafe.Add(a, uint32(av-24)))
	if 0 <= AJ {
		goto ahd
	}
ahe:
	au7 = *(*int32)(unsafe.Add(a, uint32(av-20)))
	if 0 <= au7 {
		AM = au7
		goto ag8
	}
	goto bn
ahb:
	au5 = l3 + int32(uint32(AI)>>3)&536870908
	bvt = *(*int32)(unsafe.Add(a, uint32(au5)))
	*(*int32)(unsafe.Add(a, uint32(au5))) = int32(int64(bvt) | int64(int32(1)<<(uint(AI)%32)))
	goto ahc
ahd:
	au6 = l3 + int32(uint32(AJ)>>3)&536870908
	bvu = *(*int32)(unsafe.Add(a, uint32(au6)))
	*(*int32)(unsafe.Add(a, uint32(au6))) = int32(int64(bvu) | int64(int32(1)<<(uint(AJ)%32)))
	goto ahe
ag4:
	au9 = l3 + int32(uint32(AK)>>3)&536870908
	bvx = *(*int32)(unsafe.Add(a, uint32(au9)))
	*(*int32)(unsafe.Add(a, uint32(au9))) = int32(int64(bvx) | int64(int32(1)<<(uint(AK)%32)))
	goto ag5
ag6:
	ava = l3 + int32(uint32(AL)>>3)&536870908
	bvy = *(*int32)(unsafe.Add(a, uint32(ava)))
	*(*int32)(unsafe.Add(a, uint32(ava))) = int32(int64(bvy) | int64(int32(1)<<(uint(AL)%32)))
	goto ag7
ag9:
	bvB = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bvB == bM {
		goto ahf
	}
	avd = 32
ahg:
	ave = avd
	goto aha
ahf:
	avd = 28
	goto ahg
Cw:
	mH = -520093698
	goto Cx
Cy:
	avh = d + bO*24
	avi = *(*int32)(unsafe.Add(a, uint32(avh)))
	bvE = int32(*(*uint8)(unsafe.Add(a, uint32(avg)+28)))
	avj = 2
	avk = int32(uint32(bvE)>>(uint(avj)%32)) & 3
	if avk == avj {
		goto ahh
	}
	avl = 553648127
ahi:
	if avk != 0 {
		goto ahj
	}
	avm = 0
ahk:
	avn = avm | mH
	if avi != avn {
		AN = avn
		avq = avi
		avr = avh
		goto Cz
	}
	goto aE
ahh:
	avl = 6357120
	goto ahi
ahj:
	avm = avl
	goto ahk
CA:
	Fn9384(m, l0, l2, bO)
	a = m.M
	bvF = m.ExcPending
	if bvF != 0 {
		goto b
	}
	goto c
CC:
	bvJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bvK = *(*int32)(unsafe.Add(a, uint32(dO)+48))
	avw = *(*int32)(unsafe.Add(a, uint32(bvJ+bvK*56)+20))
	if avw == 0 {
		goto dx
	}
	bvL = *(*int32)(unsafe.Add(a, uint32(dO)+64))
	avx = avw
	mI = 0
ahl:
	bvM = *(*int32)(unsafe.Add(a, uint32(bvL+mI)))
	if bO == bvM {
		bvN = *(*int32)(unsafe.Add(a, uint32(dO)+56))
		avz = bvN + mI
		goto CD
	}
	avy = avx - 1
	if avy != 0 {
		avx = avy
		mI = mI + 4
		goto ahl
	}
	goto dx
CE:
	avC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bvP = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	mJ = avB
ahm:
	aw = bvP + mJ*36
	AO = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if 0 <= AO {
		goto ahn
	}
aho:
	AP = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if 0 <= AP {
		goto ahp
	}
ahq:
	AQ = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if 0 <= AQ {
		goto ahr
	}
ahs:
	bvT = int32(*(*uint8)(unsafe.Add(a, uint32(avC+mJ*28)+24)))
	if bvT == 137 {
		goto aht
	}
	avJ = mJ + 1
	bvW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bvW) <= uint32(avJ) {
		goto bo
	}
	bvX = int32(*(*uint8)(unsafe.Add(a, uint32(avC+avJ*28)+24)))
	if bvX != 137 {
		goto bo
	}
	AT = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	if 0 <= AT {
		goto ahu
	}
ahv:
	AU = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	if 0 <= AU {
		goto ahw
	}
ahx:
	avM = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	if avM < 0 {
		goto bo
	}
	AV = avM
ahy:
	avN = l3 + int32(uint32(AV)>>3)&536870908
	bv0 = *(*int32)(unsafe.Add(a, uint32(avN)))
	*(*int32)(unsafe.Add(a, uint32(avN))) = int32(int64(bv0) | int64(int32(1)<<(uint(AV)%32)))
bo:
	bv1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bO != bv1 {
		goto ahz
	}
	avP = 24
ahA:
	avQ = *(*int32)(unsafe.Add(a, uint32(avP+aw)))
	if 0 <= avQ {
		mJ = avQ
		goto ahm
	}
	goto aE
ahn:
	avD = l3 + int32(uint32(AO)>>3)&536870908
	bvQ = *(*int32)(unsafe.Add(a, uint32(avD)))
	*(*int32)(unsafe.Add(a, uint32(avD))) = int32(int64(bvQ) | int64(int32(1)<<(uint(AO)%32)))
	goto aho
ahp:
	avE = l3 + int32(uint32(AP)>>3)&536870908
	bvR = *(*int32)(unsafe.Add(a, uint32(avE)))
	*(*int32)(unsafe.Add(a, uint32(avE))) = int32(int64(bvR) | int64(int32(1)<<(uint(AP)%32)))
	goto ahq
ahr:
	avF = l3 + int32(uint32(AQ)>>3)&536870908
	bvS = *(*int32)(unsafe.Add(a, uint32(avF)))
	*(*int32)(unsafe.Add(a, uint32(avF))) = int32(int64(bvS) | int64(int32(1)<<(uint(AQ)%32)))
	goto ahs
aht:
	AR = *(*int32)(unsafe.Add(a, uint32(aw-16)))
	if 0 <= AR {
		goto ahB
	}
ahC:
	AS = *(*int32)(unsafe.Add(a, uint32(aw-24)))
	if 0 <= AS {
		goto ahD
	}
ahE:
	avI = *(*int32)(unsafe.Add(a, uint32(aw-20)))
	if 0 <= avI {
		AV = avI
		goto ahy
	}
	goto bo
ahB:
	avG = l3 + int32(uint32(AR)>>3)&536870908
	bvU = *(*int32)(unsafe.Add(a, uint32(avG)))
	*(*int32)(unsafe.Add(a, uint32(avG))) = int32(int64(bvU) | int64(int32(1)<<(uint(AR)%32)))
	goto ahC
ahD:
	avH = l3 + int32(uint32(AS)>>3)&536870908
	bvV = *(*int32)(unsafe.Add(a, uint32(avH)))
	*(*int32)(unsafe.Add(a, uint32(avH))) = int32(int64(bvV) | int64(int32(1)<<(uint(AS)%32)))
	goto ahE
ahu:
	avK = l3 + int32(uint32(AT)>>3)&536870908
	bvY = *(*int32)(unsafe.Add(a, uint32(avK)))
	*(*int32)(unsafe.Add(a, uint32(avK))) = int32(int64(bvY) | int64(int32(1)<<(uint(AT)%32)))
	goto ahv
ahw:
	avL = l3 + int32(uint32(AU)>>3)&536870908
	bvZ = *(*int32)(unsafe.Add(a, uint32(avL)))
	*(*int32)(unsafe.Add(a, uint32(avL))) = int32(int64(bvZ) | int64(int32(1)<<(uint(AU)%32)))
	goto ahx
ahz:
	bv2 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bv2 == bO {
		goto ahF
	}
	avO = 32
ahG:
	avP = avO
	goto ahA
ahF:
	avO = 28
	goto ahG
fp:
	if AZ < 0 {
		goto B
	}
	mL = d + AZ*24
	avX = int32(*(*uint8)(unsafe.Add(a, uint32(mL)+4)))
	bwa = *(*int32)(unsafe.Add(a, uint32(mL)+20))
	if bwa|avX&2 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(mL)+20)) = 0
	bwb = avX & 253
	*(*uint8)(unsafe.Add(a, uint32(mL)+4)) = uint8(bwb)
	goto CJ
dy:
	bv9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	AZ = bv9
	goto fp
CF:
	avV = base.B2i32(mK == bv7)
	goto CG
CH:
	avW = 2
	goto CI
CL:
	bwf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bwg = *(*int32)(unsafe.Add(a, uint32(dP)+48))
	av2 = *(*int32)(unsafe.Add(a, uint32(bwf+bwg*56)+20))
	if av2 == 0 {
		goto dz
	}
	bwh = *(*int32)(unsafe.Add(a, uint32(dP)+64))
	av3 = av2
	mN = 0
ahH:
	bwi = *(*int32)(unsafe.Add(a, uint32(bwh+mN)))
	if mM == bwi {
		bwj = *(*int32)(unsafe.Add(a, uint32(dP)+56))
		av5 = bwj + mN
		goto CM
	}
	av4 = av3 - 1
	if av4 != 0 {
		av3 = av4
		mN = mN + 4
		goto ahH
	}
	goto dz
CN:
	av8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bwl = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	mO = av7
ahI:
	ax = bwl + mO*36
	A0 = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if 0 <= A0 {
		goto ahJ
	}
ahK:
	A1 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if 0 <= A1 {
		goto ahL
	}
ahM:
	A2 = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if 0 <= A2 {
		goto ahN
	}
ahO:
	bwp = int32(*(*uint8)(unsafe.Add(a, uint32(av8+mO*28)+24)))
	if bwp == 137 {
		goto ahP
	}
	awf = mO + 1
	bws = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bws) <= uint32(awf) {
		goto bp
	}
	bwt = int32(*(*uint8)(unsafe.Add(a, uint32(av8+awf*28)+24)))
	if bwt != 137 {
		goto bp
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if 0 <= A5 {
		goto ahQ
	}
ahR:
	A6 = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if 0 <= A6 {
		goto ahS
	}
ahT:
	awi = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	if awi < 0 {
		goto bp
	}
	A7 = awi
ahU:
	awj = l3 + int32(uint32(A7)>>3)&536870908
	bww = *(*int32)(unsafe.Add(a, uint32(awj)))
	*(*int32)(unsafe.Add(a, uint32(awj))) = int32(int64(bww) | int64(int32(1)<<(uint(A7)%32)))
bp:
	bwx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if mM != bwx {
		goto ahV
	}
	awl = 24
ahW:
	awm = *(*int32)(unsafe.Add(a, uint32(awl+ax)))
	if 0 <= awm {
		mO = awm
		goto ahI
	}
	goto B
ahJ:
	av9 = l3 + int32(uint32(A0)>>3)&536870908
	bwm = *(*int32)(unsafe.Add(a, uint32(av9)))
	*(*int32)(unsafe.Add(a, uint32(av9))) = int32(int64(bwm) | int64(int32(1)<<(uint(A0)%32)))
	goto ahK
ahL:
	awa = l3 + int32(uint32(A1)>>3)&536870908
	bwn = *(*int32)(unsafe.Add(a, uint32(awa)))
	*(*int32)(unsafe.Add(a, uint32(awa))) = int32(int64(bwn) | int64(int32(1)<<(uint(A1)%32)))
	goto ahM
ahN:
	awb = l3 + int32(uint32(A2)>>3)&536870908
	bwo = *(*int32)(unsafe.Add(a, uint32(awb)))
	*(*int32)(unsafe.Add(a, uint32(awb))) = int32(int64(bwo) | int64(int32(1)<<(uint(A2)%32)))
	goto ahO
ahP:
	A3 = *(*int32)(unsafe.Add(a, uint32(ax-16)))
	if 0 <= A3 {
		goto ahX
	}
ahY:
	A4 = *(*int32)(unsafe.Add(a, uint32(ax-24)))
	if 0 <= A4 {
		goto ahZ
	}
ah0:
	awe = *(*int32)(unsafe.Add(a, uint32(ax-20)))
	if 0 <= awe {
		A7 = awe
		goto ahU
	}
	goto bp
ahX:
	awc = l3 + int32(uint32(A3)>>3)&536870908
	bwq = *(*int32)(unsafe.Add(a, uint32(awc)))
	*(*int32)(unsafe.Add(a, uint32(awc))) = int32(int64(bwq) | int64(int32(1)<<(uint(A3)%32)))
	goto ahY
ahZ:
	awd = l3 + int32(uint32(A4)>>3)&536870908
	bwr = *(*int32)(unsafe.Add(a, uint32(awd)))
	*(*int32)(unsafe.Add(a, uint32(awd))) = int32(int64(bwr) | int64(int32(1)<<(uint(A4)%32)))
	goto ah0
ahQ:
	awg = l3 + int32(uint32(A5)>>3)&536870908
	bwu = *(*int32)(unsafe.Add(a, uint32(awg)))
	*(*int32)(unsafe.Add(a, uint32(awg))) = int32(int64(bwu) | int64(int32(1)<<(uint(A5)%32)))
	goto ahR
ahS:
	awh = l3 + int32(uint32(A6)>>3)&536870908
	bwv = *(*int32)(unsafe.Add(a, uint32(awh)))
	*(*int32)(unsafe.Add(a, uint32(awh))) = int32(int64(bwv) | int64(int32(1)<<(uint(A6)%32)))
	goto ahT
ahV:
	bwy = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bwy == mM {
		goto ah1
	}
	awk = 32
ah2:
	awl = awk
	goto ahW
ah1:
	awk = 28
	goto ah2
CO:
	awo = d + bP*24
	awp = *(*int32)(unsafe.Add(a, uint32(awo)))
	bwB = int32(*(*uint8)(unsafe.Add(a, uint32(awn)+28)))
	if bwB&4 != 0 {
		goto ah3
	}
	A8 = -520094722
ah4:
	if awp != A8 {
		A9 = A8
		awt = awo
		awu = awp
		goto CP
	}
	b = c
	goto a
ah3:
	A8 = -520093697
	goto ah4
CQ:
	Fn9384(m, l0, l2, bP)
	a = m.M
	bwC = m.ExcPending
	if bwC != 0 {
		goto b
	}
	goto c
CS:
	bwG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bwH = *(*int32)(unsafe.Add(a, uint32(dQ)+48))
	awz = *(*int32)(unsafe.Add(a, uint32(bwG+bwH*56)+20))
	if awz == 0 {
		goto dA
	}
	bwI = *(*int32)(unsafe.Add(a, uint32(dQ)+64))
	awA = awz
	mP = 0
ah5:
	bwJ = *(*int32)(unsafe.Add(a, uint32(bwI+mP)))
	if bP == bwJ {
		bwK = *(*int32)(unsafe.Add(a, uint32(dQ)+56))
		awC = bwK + mP
		goto CT
	}
	awB = awA - 1
	if awB != 0 {
		awA = awB
		mP = mP + 4
		goto ah5
	}
	goto dA
CU:
	awF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bwM = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	mQ = awE
ah6:
	ay = bwM + mQ*36
	Ba = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if 0 <= Ba {
		goto ah7
	}
ah8:
	Bb = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if 0 <= Bb {
		goto ah9
	}
aia:
	Bc = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if 0 <= Bc {
		goto aib
	}
aic:
	bwQ = int32(*(*uint8)(unsafe.Add(a, uint32(awF+mQ*28)+24)))
	if bwQ == 137 {
		goto aid
	}
	awM = mQ + 1
	bwT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bwT) <= uint32(awM) {
		goto bq
	}
	bwU = int32(*(*uint8)(unsafe.Add(a, uint32(awF+awM*28)+24)))
	if bwU != 137 {
		goto bq
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if 0 <= Bf {
		goto aie
	}
aif:
	Bg = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	if 0 <= Bg {
		goto aig
	}
aih:
	awP = *(*int32)(unsafe.Add(a, uint32(ay)+52))
	if awP < 0 {
		goto bq
	}
	Bh = awP
aii:
	awQ = l3 + int32(uint32(Bh)>>3)&536870908
	bwX = *(*int32)(unsafe.Add(a, uint32(awQ)))
	*(*int32)(unsafe.Add(a, uint32(awQ))) = int32(int64(bwX) | int64(int32(1)<<(uint(Bh)%32)))
bq:
	bwY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bP != bwY {
		goto aij
	}
	awS = 24
aik:
	awT = *(*int32)(unsafe.Add(a, uint32(awS+ay)))
	if 0 <= awT {
		mQ = awT
		goto ah6
	}
	goto CV
ah7:
	awG = l3 + int32(uint32(Ba)>>3)&536870908
	bwN = *(*int32)(unsafe.Add(a, uint32(awG)))
	*(*int32)(unsafe.Add(a, uint32(awG))) = int32(int64(bwN) | int64(int32(1)<<(uint(Ba)%32)))
	goto ah8
ah9:
	awH = l3 + int32(uint32(Bb)>>3)&536870908
	bwO = *(*int32)(unsafe.Add(a, uint32(awH)))
	*(*int32)(unsafe.Add(a, uint32(awH))) = int32(int64(bwO) | int64(int32(1)<<(uint(Bb)%32)))
	goto aia
aib:
	awI = l3 + int32(uint32(Bc)>>3)&536870908
	bwP = *(*int32)(unsafe.Add(a, uint32(awI)))
	*(*int32)(unsafe.Add(a, uint32(awI))) = int32(int64(bwP) | int64(int32(1)<<(uint(Bc)%32)))
	goto aic
aid:
	Bd = *(*int32)(unsafe.Add(a, uint32(ay-16)))
	if 0 <= Bd {
		goto ail
	}
aim:
	Be = *(*int32)(unsafe.Add(a, uint32(ay-24)))
	if 0 <= Be {
		goto ain
	}
aio:
	awL = *(*int32)(unsafe.Add(a, uint32(ay-20)))
	if 0 <= awL {
		Bh = awL
		goto aii
	}
	goto bq
ail:
	awJ = l3 + int32(uint32(Bd)>>3)&536870908
	bwR = *(*int32)(unsafe.Add(a, uint32(awJ)))
	*(*int32)(unsafe.Add(a, uint32(awJ))) = int32(int64(bwR) | int64(int32(1)<<(uint(Bd)%32)))
	goto aim
ain:
	awK = l3 + int32(uint32(Be)>>3)&536870908
	bwS = *(*int32)(unsafe.Add(a, uint32(awK)))
	*(*int32)(unsafe.Add(a, uint32(awK))) = int32(int64(bwS) | int64(int32(1)<<(uint(Be)%32)))
	goto aio
aie:
	awN = l3 + int32(uint32(Bf)>>3)&536870908
	bwV = *(*int32)(unsafe.Add(a, uint32(awN)))
	*(*int32)(unsafe.Add(a, uint32(awN))) = int32(int64(bwV) | int64(int32(1)<<(uint(Bf)%32)))
	goto aif
aig:
	awO = l3 + int32(uint32(Bg)>>3)&536870908
	bwW = *(*int32)(unsafe.Add(a, uint32(awO)))
	*(*int32)(unsafe.Add(a, uint32(awO))) = int32(int64(bwW) | int64(int32(1)<<(uint(Bg)%32)))
	goto aih
aij:
	bwZ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bwZ == bP {
		goto aip
	}
	awR = 32
aiq:
	awS = awR
	goto aik
aip:
	awR = 28
	goto aiq
Bm:
	mW = j & 1024
	goto dn
Bn:
	awV = -520094722
	goto Bo
Bp:
	awW = mS | -2147483648
	goto Bq
Br:
	fZ = mS
	goto Bs
Bt:
	awZ = d + bQ*24
	aw0 = *(*int32)(unsafe.Add(a, uint32(awZ)))
	bw2 = int32(*(*uint8)(unsafe.Add(a, uint32(awX)+28)))
	aw1 = 2
	aw2 = int32(uint32(bw2)>>(uint(aw1)%32)) & 3
	if aw2 == aw1 {
		goto air
	}
	aw3 = -520093697
ais:
	if aw2 != 0 {
		goto ait
	}
	aw4 = 0
aiu:
	if fZ&-2147482624 != 0 {
		goto aiv
	}
	mT = fZ
aiw:
	aw5 = mT | -2147483648
	aw6 = 1073741888
	if mT&aw6 == aw6 {
		goto aix
	}
	Bi = mT
aiy:
	aw7 = 1073742080
	if Bi&aw7 == aw7 {
		goto aiz
	}
	aw8 = Bi
aiA:
	aw9 = aw4 | aw8
	if aw0 != aw9 {
		Bj = aw9
		axc = aw0
		axd = awZ
		goto Bu
	}
	mW = mR
	goto dn
air:
	aw3 = -1067384704
	goto ais
ait:
	aw4 = aw3
	goto aiu
aiv:
	mT = fZ | -1073741824
	goto aiw
aix:
	Bi = aw5
	goto aiy
aiz:
	aw8 = aw5
	goto aiA
Bv:
	Fn9384(m, l0, l2, bQ)
	a = m.M
	bw3 = m.ExcPending
	if bw3 != 0 {
		goto b
	}
	goto c
Bx:
	bw7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bw8 = *(*int32)(unsafe.Add(a, uint32(dR)+48))
	axi = *(*int32)(unsafe.Add(a, uint32(bw7+bw8*56)+20))
	if axi == 0 {
		goto do
	}
	bw9 = *(*int32)(unsafe.Add(a, uint32(dR)+64))
	axj = axi
	mU = 0
aiB:
	bxa = *(*int32)(unsafe.Add(a, uint32(bw9+mU)))
	if bQ == bxa {
		bxb = *(*int32)(unsafe.Add(a, uint32(dR)+56))
		axl = bxb + mU
		goto By
	}
	axk = axj - 1
	if axk != 0 {
		axj = axk
		mU = mU + 4
		goto aiB
	}
	goto do
Bz:
	axo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bxd = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	mV = axn
aiC:
	az = bxd + mV*36
	Bk = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if 0 <= Bk {
		goto aiD
	}
aiE:
	Bl = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if 0 <= Bl {
		goto aiF
	}
aiG:
	Bm = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if 0 <= Bm {
		goto aiH
	}
aiI:
	bxh = int32(*(*uint8)(unsafe.Add(a, uint32(axo+mV*28)+24)))
	if bxh == 137 {
		goto aiJ
	}
	axv = mV + 1
	bxk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bxk) <= uint32(axv) {
		goto br
	}
	bxl = int32(*(*uint8)(unsafe.Add(a, uint32(axo+axv*28)+24)))
	if bxl != 137 {
		goto br
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if 0 <= Bp {
		goto aiK
	}
aiL:
	Bq = *(*int32)(unsafe.Add(a, uint32(az)+48))
	if 0 <= Bq {
		goto aiM
	}
aiN:
	axy = *(*int32)(unsafe.Add(a, uint32(az)+52))
	if axy < 0 {
		goto br
	}
	Br = axy
aiO:
	axz = l3 + int32(uint32(Br)>>3)&536870908
	bxo = *(*int32)(unsafe.Add(a, uint32(axz)))
	*(*int32)(unsafe.Add(a, uint32(axz))) = int32(int64(bxo) | int64(int32(1)<<(uint(Br)%32)))
br:
	bxp = *(*int32)(unsafe.Add(a, uint32(az)))
	if bQ != bxp {
		goto aiP
	}
	axB = 24
aiQ:
	axC = *(*int32)(unsafe.Add(a, uint32(axB+az)))
	if 0 <= axC {
		mV = axC
		goto aiC
	}
	goto BA
aiD:
	axp = l3 + int32(uint32(Bk)>>3)&536870908
	bxe = *(*int32)(unsafe.Add(a, uint32(axp)))
	*(*int32)(unsafe.Add(a, uint32(axp))) = int32(int64(bxe) | int64(int32(1)<<(uint(Bk)%32)))
	goto aiE
aiF:
	axq = l3 + int32(uint32(Bl)>>3)&536870908
	bxf = *(*int32)(unsafe.Add(a, uint32(axq)))
	*(*int32)(unsafe.Add(a, uint32(axq))) = int32(int64(bxf) | int64(int32(1)<<(uint(Bl)%32)))
	goto aiG
aiH:
	axr = l3 + int32(uint32(Bm)>>3)&536870908
	bxg = *(*int32)(unsafe.Add(a, uint32(axr)))
	*(*int32)(unsafe.Add(a, uint32(axr))) = int32(int64(bxg) | int64(int32(1)<<(uint(Bm)%32)))
	goto aiI
aiJ:
	Bn = *(*int32)(unsafe.Add(a, uint32(az-16)))
	if 0 <= Bn {
		goto aiR
	}
aiS:
	Bo = *(*int32)(unsafe.Add(a, uint32(az-24)))
	if 0 <= Bo {
		goto aiT
	}
aiU:
	axu = *(*int32)(unsafe.Add(a, uint32(az-20)))
	if 0 <= axu {
		Br = axu
		goto aiO
	}
	goto br
aiR:
	axs = l3 + int32(uint32(Bn)>>3)&536870908
	bxi = *(*int32)(unsafe.Add(a, uint32(axs)))
	*(*int32)(unsafe.Add(a, uint32(axs))) = int32(int64(bxi) | int64(int32(1)<<(uint(Bn)%32)))
	goto aiS
aiT:
	axt = l3 + int32(uint32(Bo)>>3)&536870908
	bxj = *(*int32)(unsafe.Add(a, uint32(axt)))
	*(*int32)(unsafe.Add(a, uint32(axt))) = int32(int64(bxj) | int64(int32(1)<<(uint(Bo)%32)))
	goto aiU
aiK:
	axw = l3 + int32(uint32(Bp)>>3)&536870908
	bxm = *(*int32)(unsafe.Add(a, uint32(axw)))
	*(*int32)(unsafe.Add(a, uint32(axw))) = int32(int64(bxm) | int64(int32(1)<<(uint(Bp)%32)))
	goto aiL
aiM:
	axx = l3 + int32(uint32(Bq)>>3)&536870908
	bxn = *(*int32)(unsafe.Add(a, uint32(axx)))
	*(*int32)(unsafe.Add(a, uint32(axx))) = int32(int64(bxn) | int64(int32(1)<<(uint(Bq)%32)))
	goto aiN
aiP:
	bxq = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if bxq == bQ {
		goto aiV
	}
	axA = 32
aiW:
	axB = axA
	goto aiQ
aiV:
	axA = 28
	goto aiW
BB:
	axD = mX
	goto BC
BD:
	axE = f0 | -2147483648
	goto BE
BF:
	mY = axE
	goto BG
BH:
	cr = mY&-49 | 32
	goto BI
BJ:
	iB = axF | -520094722
	goto BK
BL:
	axG = iB | -2147483648
	goto BM
BN:
	f1 = iB
	goto BO
BP:
	axJ = *(*int32)(unsafe.Add(a, uint32(mZ)))
	bxw = int32(*(*uint8)(unsafe.Add(a, uint32(axH)+28)))
	axK = 2
	axL = int32(uint32(bxw)>>(uint(axK)%32)) & 3
	if axL == axK {
		goto aiX
	}
	axM = -520093697
aiY:
	if axL != 0 {
		goto aiZ
	}
	axN = 0
ai0:
	if f1&-2147482624 != 0 {
		goto ai1
	}
	m0 = f1
ai2:
	axO = m0 | -2147483648
	axP = 1073741888
	if m0&axP == axP {
		goto ai3
	}
	Bs = m0
ai4:
	axQ = 1073742080
	if Bs&axQ == axQ {
		goto ai5
	}
	axR = Bs
ai6:
	axS = axN | axR
	if axJ != axS {
		Bt = axS
		axU = axJ
		goto BQ
	}
	goto dp
aiX:
	axM = -1067384704
	goto aiY
aiZ:
	axN = axM
	goto ai0
ai1:
	m0 = f1 | -1073741824
	goto ai2
ai3:
	Bs = axO
	goto ai4
ai5:
	axR = axO
	goto ai6
BR:
	Fn9384(m, l0, l2, cq)
	a = m.M
	bxx = m.ExcPending
	if bxx != 0 {
		goto b
	}
	goto c
BT:
	bxB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bxC = *(*int32)(unsafe.Add(a, uint32(dS)+48))
	axZ = *(*int32)(unsafe.Add(a, uint32(bxB+bxC*56)+20))
	if axZ == 0 {
		goto dq
	}
	bxD = *(*int32)(unsafe.Add(a, uint32(dS)+64))
	ax0 = axZ
	m1 = 0
ai7:
	bxE = *(*int32)(unsafe.Add(a, uint32(bxD+m1)))
	if cq == bxE {
		bxF = *(*int32)(unsafe.Add(a, uint32(dS)+56))
		ax2 = bxF + m1
		goto BU
	}
	ax1 = ax0 - 1
	if ax1 != 0 {
		ax0 = ax1
		m1 = m1 + 4
		goto ai7
	}
	goto dq
BV:
	ax5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bxH = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m2 = ax4
ai8:
	aA = bxH + m2*36
	Bu = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if 0 <= Bu {
		goto ai9
	}
aja:
	Bv = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if 0 <= Bv {
		goto ajb
	}
ajc:
	Bw = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if 0 <= Bw {
		goto ajd
	}
aje:
	bxL = int32(*(*uint8)(unsafe.Add(a, uint32(ax5+m2*28)+24)))
	if bxL == 137 {
		goto ajf
	}
	ayc = m2 + 1
	bxO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bxO) <= uint32(ayc) {
		goto bs
	}
	bxP = int32(*(*uint8)(unsafe.Add(a, uint32(ax5+ayc*28)+24)))
	if bxP != 137 {
		goto bs
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	if 0 <= Bz {
		goto ajg
	}
ajh:
	BA = *(*int32)(unsafe.Add(a, uint32(aA)+48))
	if 0 <= BA {
		goto aji
	}
ajj:
	ayf = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	if ayf < 0 {
		goto bs
	}
	BB = ayf
ajk:
	ayg = l3 + int32(uint32(BB)>>3)&536870908
	bxS = *(*int32)(unsafe.Add(a, uint32(ayg)))
	*(*int32)(unsafe.Add(a, uint32(ayg))) = int32(int64(bxS) | int64(int32(1)<<(uint(BB)%32)))
bs:
	bxT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if cq != bxT {
		goto ajl
	}
	ayi = 24
ajm:
	ayj = *(*int32)(unsafe.Add(a, uint32(ayi+aA)))
	if 0 <= ayj {
		m2 = ayj
		goto ai8
	}
	goto dp
ai9:
	ax6 = l3 + int32(uint32(Bu)>>3)&536870908
	bxI = *(*int32)(unsafe.Add(a, uint32(ax6)))
	*(*int32)(unsafe.Add(a, uint32(ax6))) = int32(int64(bxI) | int64(int32(1)<<(uint(Bu)%32)))
	goto aja
ajb:
	ax7 = l3 + int32(uint32(Bv)>>3)&536870908
	bxJ = *(*int32)(unsafe.Add(a, uint32(ax7)))
	*(*int32)(unsafe.Add(a, uint32(ax7))) = int32(int64(bxJ) | int64(int32(1)<<(uint(Bv)%32)))
	goto ajc
ajd:
	ax8 = l3 + int32(uint32(Bw)>>3)&536870908
	bxK = *(*int32)(unsafe.Add(a, uint32(ax8)))
	*(*int32)(unsafe.Add(a, uint32(ax8))) = int32(int64(bxK) | int64(int32(1)<<(uint(Bw)%32)))
	goto aje
ajf:
	Bx = *(*int32)(unsafe.Add(a, uint32(aA-16)))
	if 0 <= Bx {
		goto ajn
	}
ajo:
	By = *(*int32)(unsafe.Add(a, uint32(aA-24)))
	if 0 <= By {
		goto ajp
	}
ajq:
	ayb = *(*int32)(unsafe.Add(a, uint32(aA-20)))
	if 0 <= ayb {
		BB = ayb
		goto ajk
	}
	goto bs
ajn:
	ax9 = l3 + int32(uint32(Bx)>>3)&536870908
	bxM = *(*int32)(unsafe.Add(a, uint32(ax9)))
	*(*int32)(unsafe.Add(a, uint32(ax9))) = int32(int64(bxM) | int64(int32(1)<<(uint(Bx)%32)))
	goto ajo
ajp:
	aya = l3 + int32(uint32(By)>>3)&536870908
	bxN = *(*int32)(unsafe.Add(a, uint32(aya)))
	*(*int32)(unsafe.Add(a, uint32(aya))) = int32(int64(bxN) | int64(int32(1)<<(uint(By)%32)))
	goto ajq
ajg:
	ayd = l3 + int32(uint32(Bz)>>3)&536870908
	bxQ = *(*int32)(unsafe.Add(a, uint32(ayd)))
	*(*int32)(unsafe.Add(a, uint32(ayd))) = int32(int64(bxQ) | int64(int32(1)<<(uint(Bz)%32)))
	goto ajh
aji:
	aye = l3 + int32(uint32(BA)>>3)&536870908
	bxR = *(*int32)(unsafe.Add(a, uint32(aye)))
	*(*int32)(unsafe.Add(a, uint32(aye))) = int32(int64(bxR) | int64(int32(1)<<(uint(BA)%32)))
	goto ajj
ajl:
	bxU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bxU == cq {
		goto ajr
	}
	ayh = 32
ajs:
	ayi = ayh
	goto ajm
ajr:
	ayh = 28
	goto ajs
fm:
	if BF < 0 {
		cs = cr
		goto W
	}
	m4 = d + BF*24
	ayq = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+4)))
	bx2 = *(*int32)(unsafe.Add(a, uint32(m4)+20))
	if bx2|ayq&2 == 0 {
		cs = cr
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(m4)+20)) = 0
	bx3 = ayq & 253
	*(*uint8)(unsafe.Add(a, uint32(m4)+4)) = uint8(bx3)
	goto B0
dr:
	bx1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	BF = bx1
	goto fm
BW:
	ayo = base.B2i32(m3 == bxZ)
	goto BX
BY:
	ayp = 2
	goto BZ
B2:
	bx7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bx8 = *(*int32)(unsafe.Add(a, uint32(dT)+48))
	ayv = *(*int32)(unsafe.Add(a, uint32(bx7+bx8*56)+20))
	if ayv == 0 {
		goto ds
	}
	bx9 = *(*int32)(unsafe.Add(a, uint32(dT)+64))
	ayw = ayv
	m6 = 0
ajt:
	bya = *(*int32)(unsafe.Add(a, uint32(bx9+m6)))
	if m5 == bya {
		byb = *(*int32)(unsafe.Add(a, uint32(dT)+56))
		ayy = byb + m6
		goto B3
	}
	ayx = ayw - 1
	if ayx != 0 {
		ayw = ayx
		m6 = m6 + 4
		goto ajt
	}
	goto ds
B4:
	ayB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	byd = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m7 = ayA
aju:
	aB = byd + m7*36
	BG = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if 0 <= BG {
		goto ajv
	}
ajw:
	BH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if 0 <= BH {
		goto ajx
	}
ajy:
	BI = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if 0 <= BI {
		goto ajz
	}
ajA:
	byh = int32(*(*uint8)(unsafe.Add(a, uint32(ayB+m7*28)+24)))
	if byh == 137 {
		goto ajB
	}
	ayI = m7 + 1
	byk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(byk) <= uint32(ayI) {
		goto bt
	}
	byl = int32(*(*uint8)(unsafe.Add(a, uint32(ayB+ayI*28)+24)))
	if byl != 137 {
		goto bt
	}
	BL = *(*int32)(unsafe.Add(a, uint32(aB)+56))
	if 0 <= BL {
		goto ajC
	}
ajD:
	BM = *(*int32)(unsafe.Add(a, uint32(aB)+48))
	if 0 <= BM {
		goto ajE
	}
ajF:
	ayL = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	if ayL < 0 {
		goto bt
	}
	BN = ayL
ajG:
	ayM = l3 + int32(uint32(BN)>>3)&536870908
	byo = *(*int32)(unsafe.Add(a, uint32(ayM)))
	*(*int32)(unsafe.Add(a, uint32(ayM))) = int32(int64(byo) | int64(int32(1)<<(uint(BN)%32)))
bt:
	byp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if m5 != byp {
		goto ajH
	}
	ayO = 24
ajI:
	ayP = *(*int32)(unsafe.Add(a, uint32(ayO+aB)))
	if 0 <= ayP {
		m7 = ayP
		goto aju
	}
	goto B5
ajv:
	ayC = l3 + int32(uint32(BG)>>3)&536870908
	bye = *(*int32)(unsafe.Add(a, uint32(ayC)))
	*(*int32)(unsafe.Add(a, uint32(ayC))) = int32(int64(bye) | int64(int32(1)<<(uint(BG)%32)))
	goto ajw
ajx:
	ayD = l3 + int32(uint32(BH)>>3)&536870908
	byf = *(*int32)(unsafe.Add(a, uint32(ayD)))
	*(*int32)(unsafe.Add(a, uint32(ayD))) = int32(int64(byf) | int64(int32(1)<<(uint(BH)%32)))
	goto ajy
ajz:
	ayE = l3 + int32(uint32(BI)>>3)&536870908
	byg = *(*int32)(unsafe.Add(a, uint32(ayE)))
	*(*int32)(unsafe.Add(a, uint32(ayE))) = int32(int64(byg) | int64(int32(1)<<(uint(BI)%32)))
	goto ajA
ajB:
	BJ = *(*int32)(unsafe.Add(a, uint32(aB-16)))
	if 0 <= BJ {
		goto ajJ
	}
ajK:
	BK = *(*int32)(unsafe.Add(a, uint32(aB-24)))
	if 0 <= BK {
		goto ajL
	}
ajM:
	ayH = *(*int32)(unsafe.Add(a, uint32(aB-20)))
	if 0 <= ayH {
		BN = ayH
		goto ajG
	}
	goto bt
ajJ:
	ayF = l3 + int32(uint32(BJ)>>3)&536870908
	byi = *(*int32)(unsafe.Add(a, uint32(ayF)))
	*(*int32)(unsafe.Add(a, uint32(ayF))) = int32(int64(byi) | int64(int32(1)<<(uint(BJ)%32)))
	goto ajK
ajL:
	ayG = l3 + int32(uint32(BK)>>3)&536870908
	byj = *(*int32)(unsafe.Add(a, uint32(ayG)))
	*(*int32)(unsafe.Add(a, uint32(ayG))) = int32(int64(byj) | int64(int32(1)<<(uint(BK)%32)))
	goto ajM
ajC:
	ayJ = l3 + int32(uint32(BL)>>3)&536870908
	bym = *(*int32)(unsafe.Add(a, uint32(ayJ)))
	*(*int32)(unsafe.Add(a, uint32(ayJ))) = int32(int64(bym) | int64(int32(1)<<(uint(BL)%32)))
	goto ajD
ajE:
	ayK = l3 + int32(uint32(BM)>>3)&536870908
	byn = *(*int32)(unsafe.Add(a, uint32(ayK)))
	*(*int32)(unsafe.Add(a, uint32(ayK))) = int32(int64(byn) | int64(int32(1)<<(uint(BM)%32)))
	goto ajF
ajH:
	byq = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if byq == m5 {
		goto ajN
	}
	ayN = 32
ajO:
	ayO = ayN
	goto ajI
ajN:
	ayN = 28
	goto ajO
B6:
	iD = cs&1073740673 | -1073741698
	goto B7
B8:
	ayR = 28
	bys = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g+ayR == bys+ayQ*ayR {
		m8 = iD
		goto fn
	}
	goto B9
Ca:
	iE = ayS | -520094722
	goto Cb
Cc:
	ayT = iE | -2147483648
	goto Cd
Ce:
	f2 = iE
	goto Cf
Cg:
	ayW = d + bm*24
	ayX = *(*int32)(unsafe.Add(a, uint32(ayW)))
	byv = int32(*(*uint8)(unsafe.Add(a, uint32(ayU)+28)))
	ayY = 2
	ayZ = int32(uint32(byv)>>(uint(ayY)%32)) & 3
	if ayZ == ayY {
		goto ajP
	}
	ay0 = -520093697
ajQ:
	if ayZ != 0 {
		goto ajR
	}
	ay1 = 0
ajS:
	if f2&-2147482624 != 0 {
		goto ajT
	}
	m9 = f2
ajU:
	ay2 = m9 | -2147483648
	ay3 = 1073741888
	if m9&ay3 == ay3 {
		goto ajV
	}
	BO = m9
ajW:
	ay4 = 1073742080
	if BO&ay4 == ay4 {
		goto ajX
	}
	ay5 = BO
ajY:
	ay6 = ay1 | ay5
	if ayX != ay6 {
		BP = ay6
		ay9 = ayX
		aza = ayW
		goto Ch
	}
	goto dt
ajP:
	ay0 = -1067384704
	goto ajQ
ajR:
	ay1 = ay0
	goto ajS
ajT:
	m9 = f2 | -1073741824
	goto ajU
ajV:
	BO = ay2
	goto ajW
ajX:
	ay5 = ay2
	goto ajY
Ci:
	Fn9384(m, l0, l2, bm)
	a = m.M
	byw = m.ExcPending
	if byw != 0 {
		goto b
	}
	goto c
Ck:
	byA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	byB = *(*int32)(unsafe.Add(a, uint32(dU)+48))
	azf = *(*int32)(unsafe.Add(a, uint32(byA+byB*56)+20))
	if azf == 0 {
		goto du
	}
	byC = *(*int32)(unsafe.Add(a, uint32(dU)+64))
	azg = azf
	na = 0
ajZ:
	byD = *(*int32)(unsafe.Add(a, uint32(byC+na)))
	if bm == byD {
		byE = *(*int32)(unsafe.Add(a, uint32(dU)+56))
		azi = byE + na
		goto Cl
	}
	azh = azg - 1
	if azh != 0 {
		azg = azh
		na = na + 4
		goto ajZ
	}
	goto du
Cm:
	azl = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	byG = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nb = azk
aj0:
	aC = byG + nb*36
	BQ = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if 0 <= BQ {
		goto aj1
	}
aj2:
	BR = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if 0 <= BR {
		goto aj3
	}
aj4:
	BS = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if 0 <= BS {
		goto aj5
	}
aj6:
	byK = int32(*(*uint8)(unsafe.Add(a, uint32(azl+nb*28)+24)))
	if byK == 137 {
		goto aj7
	}
	azs = nb + 1
	byN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(byN) <= uint32(azs) {
		goto bu
	}
	byO = int32(*(*uint8)(unsafe.Add(a, uint32(azl+azs*28)+24)))
	if byO != 137 {
		goto bu
	}
	BV = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	if 0 <= BV {
		goto aj8
	}
aj9:
	BW = *(*int32)(unsafe.Add(a, uint32(aC)+48))
	if 0 <= BW {
		goto aka
	}
akb:
	azv = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	if azv < 0 {
		goto bu
	}
	BX = azv
akc:
	azw = l3 + int32(uint32(BX)>>3)&536870908
	byR = *(*int32)(unsafe.Add(a, uint32(azw)))
	*(*int32)(unsafe.Add(a, uint32(azw))) = int32(int64(byR) | int64(int32(1)<<(uint(BX)%32)))
bu:
	byS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bm != byS {
		goto akd
	}
	azy = 24
ake:
	azz = *(*int32)(unsafe.Add(a, uint32(azy+aC)))
	if 0 <= azz {
		nb = azz
		goto aj0
	}
	goto dt
aj1:
	azm = l3 + int32(uint32(BQ)>>3)&536870908
	byH = *(*int32)(unsafe.Add(a, uint32(azm)))
	*(*int32)(unsafe.Add(a, uint32(azm))) = int32(int64(byH) | int64(int32(1)<<(uint(BQ)%32)))
	goto aj2
aj3:
	azn = l3 + int32(uint32(BR)>>3)&536870908
	byI = *(*int32)(unsafe.Add(a, uint32(azn)))
	*(*int32)(unsafe.Add(a, uint32(azn))) = int32(int64(byI) | int64(int32(1)<<(uint(BR)%32)))
	goto aj4
aj5:
	azo = l3 + int32(uint32(BS)>>3)&536870908
	byJ = *(*int32)(unsafe.Add(a, uint32(azo)))
	*(*int32)(unsafe.Add(a, uint32(azo))) = int32(int64(byJ) | int64(int32(1)<<(uint(BS)%32)))
	goto aj6
aj7:
	BT = *(*int32)(unsafe.Add(a, uint32(aC-16)))
	if 0 <= BT {
		goto akf
	}
akg:
	BU = *(*int32)(unsafe.Add(a, uint32(aC-24)))
	if 0 <= BU {
		goto akh
	}
aki:
	azr = *(*int32)(unsafe.Add(a, uint32(aC-20)))
	if 0 <= azr {
		BX = azr
		goto akc
	}
	goto bu
akf:
	azp = l3 + int32(uint32(BT)>>3)&536870908
	byL = *(*int32)(unsafe.Add(a, uint32(azp)))
	*(*int32)(unsafe.Add(a, uint32(azp))) = int32(int64(byL) | int64(int32(1)<<(uint(BT)%32)))
	goto akg
akh:
	azq = l3 + int32(uint32(BU)>>3)&536870908
	byM = *(*int32)(unsafe.Add(a, uint32(azq)))
	*(*int32)(unsafe.Add(a, uint32(azq))) = int32(int64(byM) | int64(int32(1)<<(uint(BU)%32)))
	goto aki
aj8:
	azt = l3 + int32(uint32(BV)>>3)&536870908
	byP = *(*int32)(unsafe.Add(a, uint32(azt)))
	*(*int32)(unsafe.Add(a, uint32(azt))) = int32(int64(byP) | int64(int32(1)<<(uint(BV)%32)))
	goto aj9
aka:
	azu = l3 + int32(uint32(BW)>>3)&536870908
	byQ = *(*int32)(unsafe.Add(a, uint32(azu)))
	*(*int32)(unsafe.Add(a, uint32(azu))) = int32(int64(byQ) | int64(int32(1)<<(uint(BW)%32)))
	goto akb
akd:
	byT = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if byT == bm {
		goto akj
	}
	azx = 32
akk:
	azy = azx
	goto ake
akj:
	azx = 28
	goto akk
fo:
	if B9 < 0 {
		b = c
		goto a
	}
	ng = d + B9*24
	az5 = int32(*(*uint8)(unsafe.Add(a, uint32(ng)+4)))
	bzo = *(*int32)(unsafe.Add(a, uint32(ng)+20))
	if bzo|az5&2 == 0 {
		b = c
		goto a
	}
	bzp = az5 & 253
	*(*uint8)(unsafe.Add(a, uint32(ng)+4)) = uint8(bzp)
	az6 = 0
	*(*int32)(unsafe.Add(a, uint32(ng)+20)) = az6
	nh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bzq = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	az7 = bzq + nh<<5
	az8 = *(*int32)(unsafe.Add(a, uint32(az7)+20))
	if az8 == az6 {
		goto er
	}
	dW = az8
akl:
	az9 = *(*int32)(unsafe.Add(a, uint32(dW)+44))
	aAa = l3 + int32(uint32(az9)>>3)&536870908
	bzr = *(*int32)(unsafe.Add(a, uint32(aAa)))
	*(*int32)(unsafe.Add(a, uint32(aAa))) = int32(int64(bzr) | int64(int32(1)<<(uint(az9)%32)))
	bzs = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	if bzs < 0 {
		goto akm
	}
	bzy = *(*int32)(unsafe.Add(a, uint32(dW)+56))
	aAe = bzy
akn:
	aAf = *(*int32)(unsafe.Add(a, uint32(aAe)))
	if aAf != 0 {
		dW = aAf
		goto akl
	}
er:
	aAg = *(*int32)(unsafe.Add(a, uint32(az7)+12))
	if 0 <= aAg {
		goto ako
	}
akp:
	b = c
	goto a
dv:
	bzn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B9 = bzn
	goto fo
Cn:
	azE = base.B2i32(nc == byY)
	goto Co
Cp:
	azF = 2
	goto Cq
Cs:
	by3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	by4 = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	azK = *(*int32)(unsafe.Add(a, uint32(by3+by4*56)+20))
	if azK == 0 {
		goto dw
	}
	by5 = *(*int32)(unsafe.Add(a, uint32(dV)+64))
	azL = azK
	ne = 0
akq:
	by6 = *(*int32)(unsafe.Add(a, uint32(by5+ne)))
	if nd == by6 {
		by7 = *(*int32)(unsafe.Add(a, uint32(dV)+56))
		azN = by7 + ne
		goto Ct
	}
	azM = azL - 1
	if azM != 0 {
		azL = azM
		ne = ne + 4
		goto akq
	}
	goto dw
Cu:
	azQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	by9 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nf = azP
akr:
	aD = by9 + nf*36
	B1 = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if 0 <= B1 {
		goto aks
	}
akt:
	B2 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if 0 <= B2 {
		goto aku
	}
akv:
	B3 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if 0 <= B3 {
		goto akw
	}
akx:
	bzd = int32(*(*uint8)(unsafe.Add(a, uint32(azQ+nf*28)+24)))
	if bzd == 137 {
		goto aky
	}
	azX = nf + 1
	bzg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bzg) <= uint32(azX) {
		goto bv
	}
	bzh = int32(*(*uint8)(unsafe.Add(a, uint32(azQ+azX*28)+24)))
	if bzh != 137 {
		goto bv
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if 0 <= B6 {
		goto akz
	}
akA:
	B7 = *(*int32)(unsafe.Add(a, uint32(aD)+48))
	if 0 <= B7 {
		goto akB
	}
akC:
	az0 = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	if az0 < 0 {
		goto bv
	}
	B8 = az0
akD:
	az1 = l3 + int32(uint32(B8)>>3)&536870908
	bzk = *(*int32)(unsafe.Add(a, uint32(az1)))
	*(*int32)(unsafe.Add(a, uint32(az1))) = int32(int64(bzk) | int64(int32(1)<<(uint(B8)%32)))
bv:
	bzl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if nd != bzl {
		goto akE
	}
	az3 = 24
akF:
	az4 = *(*int32)(unsafe.Add(a, uint32(az3+aD)))
	if 0 <= az4 {
		nf = az4
		goto akr
	}
	goto Cv
aks:
	azR = l3 + int32(uint32(B1)>>3)&536870908
	bza = *(*int32)(unsafe.Add(a, uint32(azR)))
	*(*int32)(unsafe.Add(a, uint32(azR))) = int32(int64(bza) | int64(int32(1)<<(uint(B1)%32)))
	goto akt
aku:
	azS = l3 + int32(uint32(B2)>>3)&536870908
	bzb = *(*int32)(unsafe.Add(a, uint32(azS)))
	*(*int32)(unsafe.Add(a, uint32(azS))) = int32(int64(bzb) | int64(int32(1)<<(uint(B2)%32)))
	goto akv
akw:
	azT = l3 + int32(uint32(B3)>>3)&536870908
	bzc = *(*int32)(unsafe.Add(a, uint32(azT)))
	*(*int32)(unsafe.Add(a, uint32(azT))) = int32(int64(bzc) | int64(int32(1)<<(uint(B3)%32)))
	goto akx
aky:
	B4 = *(*int32)(unsafe.Add(a, uint32(aD-16)))
	if 0 <= B4 {
		goto akG
	}
akH:
	B5 = *(*int32)(unsafe.Add(a, uint32(aD-24)))
	if 0 <= B5 {
		goto akI
	}
akJ:
	azW = *(*int32)(unsafe.Add(a, uint32(aD-20)))
	if 0 <= azW {
		B8 = azW
		goto akD
	}
	goto bv
akG:
	azU = l3 + int32(uint32(B4)>>3)&536870908
	bze = *(*int32)(unsafe.Add(a, uint32(azU)))
	*(*int32)(unsafe.Add(a, uint32(azU))) = int32(int64(bze) | int64(int32(1)<<(uint(B4)%32)))
	goto akH
akI:
	azV = l3 + int32(uint32(B5)>>3)&536870908
	bzf = *(*int32)(unsafe.Add(a, uint32(azV)))
	*(*int32)(unsafe.Add(a, uint32(azV))) = int32(int64(bzf) | int64(int32(1)<<(uint(B5)%32)))
	goto akJ
akz:
	azY = l3 + int32(uint32(B6)>>3)&536870908
	bzi = *(*int32)(unsafe.Add(a, uint32(azY)))
	*(*int32)(unsafe.Add(a, uint32(azY))) = int32(int64(bzi) | int64(int32(1)<<(uint(B6)%32)))
	goto akA
akB:
	azZ = l3 + int32(uint32(B7)>>3)&536870908
	bzj = *(*int32)(unsafe.Add(a, uint32(azZ)))
	*(*int32)(unsafe.Add(a, uint32(azZ))) = int32(int64(bzj) | int64(int32(1)<<(uint(B7)%32)))
	goto akC
akE:
	bzm = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bzm == nd {
		goto akK
	}
	az2 = 32
akL:
	az3 = az2
	goto akF
akK:
	az2 = 28
	goto akL
akm:
	bzt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bzu = *(*int32)(unsafe.Add(a, uint32(dW)+48))
	aAb = *(*int32)(unsafe.Add(a, uint32(bzt+bzu*56)+20))
	if aAb == 0 {
		goto er
	}
	bzv = *(*int32)(unsafe.Add(a, uint32(dW)+64))
	aAc = aAb
	ni = 0
akM:
	bzw = *(*int32)(unsafe.Add(a, uint32(bzv+ni)))
	if nh == bzw {
		bzx = *(*int32)(unsafe.Add(a, uint32(dW)+56))
		aAe = bzx + ni
		goto akn
	}
	aAd = aAc - 1
	if aAd != 0 {
		aAc = aAd
		ni = ni + 4
		goto akM
	}
	goto er
ako:
	aAh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bzz = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nj = aAg
akN:
	aE = bzz + nj*36
	Ca = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if 0 <= Ca {
		goto akO
	}
akP:
	Cb = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if 0 <= Cb {
		goto akQ
	}
akR:
	Cc = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if 0 <= Cc {
		goto akS
	}
akT:
	bzD = int32(*(*uint8)(unsafe.Add(a, uint32(aAh+nj*28)+24)))
	if bzD == 137 {
		goto akU
	}
	aAo = nj + 1
	bzG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bzG) <= uint32(aAo) {
		goto bw
	}
	bzH = int32(*(*uint8)(unsafe.Add(a, uint32(aAh+aAo*28)+24)))
	if bzH != 137 {
		goto bw
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if 0 <= Cf {
		goto akV
	}
akW:
	Cg = *(*int32)(unsafe.Add(a, uint32(aE)+48))
	if 0 <= Cg {
		goto akX
	}
akY:
	aAr = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if aAr < 0 {
		goto bw
	}
	Ch = aAr
akZ:
	aAs = l3 + int32(uint32(Ch)>>3)&536870908
	bzK = *(*int32)(unsafe.Add(a, uint32(aAs)))
	*(*int32)(unsafe.Add(a, uint32(aAs))) = int32(int64(bzK) | int64(int32(1)<<(uint(Ch)%32)))
bw:
	bzL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if nh != bzL {
		goto ak0
	}
	aAu = 24
ak1:
	aAv = *(*int32)(unsafe.Add(a, uint32(aAu+aE)))
	if 0 <= aAv {
		nj = aAv
		goto akN
	}
	goto akp
akO:
	aAi = l3 + int32(uint32(Ca)>>3)&536870908
	bzA = *(*int32)(unsafe.Add(a, uint32(aAi)))
	*(*int32)(unsafe.Add(a, uint32(aAi))) = int32(int64(bzA) | int64(int32(1)<<(uint(Ca)%32)))
	goto akP
akQ:
	aAj = l3 + int32(uint32(Cb)>>3)&536870908
	bzB = *(*int32)(unsafe.Add(a, uint32(aAj)))
	*(*int32)(unsafe.Add(a, uint32(aAj))) = int32(int64(bzB) | int64(int32(1)<<(uint(Cb)%32)))
	goto akR
akS:
	aAk = l3 + int32(uint32(Cc)>>3)&536870908
	bzC = *(*int32)(unsafe.Add(a, uint32(aAk)))
	*(*int32)(unsafe.Add(a, uint32(aAk))) = int32(int64(bzC) | int64(int32(1)<<(uint(Cc)%32)))
	goto akT
akU:
	Cd = *(*int32)(unsafe.Add(a, uint32(aE-16)))
	if 0 <= Cd {
		goto ak2
	}
ak3:
	Ce = *(*int32)(unsafe.Add(a, uint32(aE-24)))
	if 0 <= Ce {
		goto ak4
	}
ak5:
	aAn = *(*int32)(unsafe.Add(a, uint32(aE-20)))
	if 0 <= aAn {
		Ch = aAn
		goto akZ
	}
	goto bw
ak2:
	aAl = l3 + int32(uint32(Cd)>>3)&536870908
	bzE = *(*int32)(unsafe.Add(a, uint32(aAl)))
	*(*int32)(unsafe.Add(a, uint32(aAl))) = int32(int64(bzE) | int64(int32(1)<<(uint(Cd)%32)))
	goto ak3
ak4:
	aAm = l3 + int32(uint32(Ce)>>3)&536870908
	bzF = *(*int32)(unsafe.Add(a, uint32(aAm)))
	*(*int32)(unsafe.Add(a, uint32(aAm))) = int32(int64(bzF) | int64(int32(1)<<(uint(Ce)%32)))
	goto ak5
akV:
	aAp = l3 + int32(uint32(Cf)>>3)&536870908
	bzI = *(*int32)(unsafe.Add(a, uint32(aAp)))
	*(*int32)(unsafe.Add(a, uint32(aAp))) = int32(int64(bzI) | int64(int32(1)<<(uint(Cf)%32)))
	goto akW
akX:
	aAq = l3 + int32(uint32(Cg)>>3)&536870908
	bzJ = *(*int32)(unsafe.Add(a, uint32(aAq)))
	*(*int32)(unsafe.Add(a, uint32(aAq))) = int32(int64(bzJ) | int64(int32(1)<<(uint(Cg)%32)))
	goto akY
ak0:
	bzM = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bzM == nh {
		goto ak6
	}
	aAt = 32
ak7:
	aAu = aAt
	goto ak1
ak6:
	aAt = 28
	goto ak7
A0:
	aAx = d + bR*24
	aAy = *(*int32)(unsafe.Add(a, uint32(aAx)))
	bzP = int32(*(*uint8)(unsafe.Add(a, uint32(aAw)+28)))
	aAz = Ci | int32(uint32(bzP)>>2)
	if aAy != aAz {
		Cj = aAz
		aAC = aAy
		aAD = aAx
		goto A1
	}
	goto V
A2:
	Fn9384(m, l0, l2, bR)
	a = m.M
	bzQ = m.ExcPending
	if bzQ != 0 {
		goto b
	}
	goto c
A4:
	bzU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bzV = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	aAI = *(*int32)(unsafe.Add(a, uint32(bzU+bzV*56)+20))
	if aAI == 0 {
		goto dk
	}
	bzW = *(*int32)(unsafe.Add(a, uint32(dX)+64))
	aAJ = aAI
	nk = 0
ak8:
	bzX = *(*int32)(unsafe.Add(a, uint32(bzW+nk)))
	if bR == bzX {
		bzY = *(*int32)(unsafe.Add(a, uint32(dX)+56))
		aAL = bzY + nk
		goto A5
	}
	aAK = aAJ - 1
	if aAK != 0 {
		aAJ = aAK
		nk = nk + 4
		goto ak8
	}
	goto dk
A6:
	aAO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bz0 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nl = aAN
ak9:
	aF = bz0 + nl*36
	Ck = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if 0 <= Ck {
		goto ala
	}
alb:
	Cl = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if 0 <= Cl {
		goto alc
	}
ald:
	Cm = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if 0 <= Cm {
		goto ale
	}
alf:
	bz4 = int32(*(*uint8)(unsafe.Add(a, uint32(aAO+nl*28)+24)))
	if bz4 == 137 {
		goto alg
	}
	aAV = nl + 1
	bz7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bz7) <= uint32(aAV) {
		goto bx
	}
	bz8 = int32(*(*uint8)(unsafe.Add(a, uint32(aAO+aAV*28)+24)))
	if bz8 != 137 {
		goto bx
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	if 0 <= Cp {
		goto alh
	}
ali:
	Cq = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	if 0 <= Cq {
		goto alj
	}
alk:
	aAY = *(*int32)(unsafe.Add(a, uint32(aF)+52))
	if aAY < 0 {
		goto bx
	}
	Cr = aAY
all:
	aAZ = l3 + int32(uint32(Cr)>>3)&536870908
	bAb = *(*int32)(unsafe.Add(a, uint32(aAZ)))
	*(*int32)(unsafe.Add(a, uint32(aAZ))) = int32(int64(bAb) | int64(int32(1)<<(uint(Cr)%32)))
bx:
	bAc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bR != bAc {
		goto alm
	}
	aA1 = 24
aln:
	aA2 = *(*int32)(unsafe.Add(a, uint32(aA1+aF)))
	if 0 <= aA2 {
		nl = aA2
		goto ak9
	}
	goto V
ala:
	aAP = l3 + int32(uint32(Ck)>>3)&536870908
	bz1 = *(*int32)(unsafe.Add(a, uint32(aAP)))
	*(*int32)(unsafe.Add(a, uint32(aAP))) = int32(int64(bz1) | int64(int32(1)<<(uint(Ck)%32)))
	goto alb
alc:
	aAQ = l3 + int32(uint32(Cl)>>3)&536870908
	bz2 = *(*int32)(unsafe.Add(a, uint32(aAQ)))
	*(*int32)(unsafe.Add(a, uint32(aAQ))) = int32(int64(bz2) | int64(int32(1)<<(uint(Cl)%32)))
	goto ald
ale:
	aAR = l3 + int32(uint32(Cm)>>3)&536870908
	bz3 = *(*int32)(unsafe.Add(a, uint32(aAR)))
	*(*int32)(unsafe.Add(a, uint32(aAR))) = int32(int64(bz3) | int64(int32(1)<<(uint(Cm)%32)))
	goto alf
alg:
	Cn = *(*int32)(unsafe.Add(a, uint32(aF-16)))
	if 0 <= Cn {
		goto alo
	}
alp:
	Co = *(*int32)(unsafe.Add(a, uint32(aF-24)))
	if 0 <= Co {
		goto alq
	}
alr:
	aAU = *(*int32)(unsafe.Add(a, uint32(aF-20)))
	if 0 <= aAU {
		Cr = aAU
		goto all
	}
	goto bx
alo:
	aAS = l3 + int32(uint32(Cn)>>3)&536870908
	bz5 = *(*int32)(unsafe.Add(a, uint32(aAS)))
	*(*int32)(unsafe.Add(a, uint32(aAS))) = int32(int64(bz5) | int64(int32(1)<<(uint(Cn)%32)))
	goto alp
alq:
	aAT = l3 + int32(uint32(Co)>>3)&536870908
	bz6 = *(*int32)(unsafe.Add(a, uint32(aAT)))
	*(*int32)(unsafe.Add(a, uint32(aAT))) = int32(int64(bz6) | int64(int32(1)<<(uint(Co)%32)))
	goto alr
alh:
	aAW = l3 + int32(uint32(Cp)>>3)&536870908
	bz9 = *(*int32)(unsafe.Add(a, uint32(aAW)))
	*(*int32)(unsafe.Add(a, uint32(aAW))) = int32(int64(bz9) | int64(int32(1)<<(uint(Cp)%32)))
	goto ali
alj:
	aAX = l3 + int32(uint32(Cq)>>3)&536870908
	bAa = *(*int32)(unsafe.Add(a, uint32(aAX)))
	*(*int32)(unsafe.Add(a, uint32(aAX))) = int32(int64(bAa) | int64(int32(1)<<(uint(Cq)%32)))
	goto alk
alm:
	bAd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bAd == bR {
		goto als
	}
	aA0 = 32
alt:
	aA1 = aA0
	goto aln
als:
	aA0 = 28
	goto alt
A7:
	aA4 = d + bS*24
	aA5 = *(*int32)(unsafe.Add(a, uint32(aA4)))
	bAg = int32(*(*uint8)(unsafe.Add(a, uint32(aA3)+28)))
	aA6 = f3 | int32(uint32(bAg)>>2)
	if aA5 != aA6 {
		aA9 = aA5
		Cs = aA6
		aBa = aA4
		goto A8
	}
	goto aD
A9:
	Fn9384(m, l0, l2, bS)
	a = m.M
	bAh = m.ExcPending
	if bAh != 0 {
		goto b
	}
	goto c
Bb:
	bAl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bAm = *(*int32)(unsafe.Add(a, uint32(dY)+48))
	aBf = *(*int32)(unsafe.Add(a, uint32(bAl+bAm*56)+20))
	if aBf == 0 {
		goto dl
	}
	bAn = *(*int32)(unsafe.Add(a, uint32(dY)+64))
	aBg = aBf
	nm = 0
alu:
	bAo = *(*int32)(unsafe.Add(a, uint32(bAn+nm)))
	if bS == bAo {
		bAp = *(*int32)(unsafe.Add(a, uint32(dY)+56))
		aBi = bAp + nm
		goto Bc
	}
	aBh = aBg - 1
	if aBh != 0 {
		aBg = aBh
		nm = nm + 4
		goto alu
	}
	goto dl
Bd:
	aBl = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bAr = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nn = aBk
alv:
	aG = bAr + nn*36
	Ct = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if 0 <= Ct {
		goto alw
	}
alx:
	Cu = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if 0 <= Cu {
		goto aly
	}
alz:
	Cv = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if 0 <= Cv {
		goto alA
	}
alB:
	bAv = int32(*(*uint8)(unsafe.Add(a, uint32(aBl+nn*28)+24)))
	if bAv == 137 {
		goto alC
	}
	aBs = nn + 1
	bAy = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bAy) <= uint32(aBs) {
		goto by
	}
	bAz = int32(*(*uint8)(unsafe.Add(a, uint32(aBl+aBs*28)+24)))
	if bAz != 137 {
		goto by
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	if 0 <= Cy {
		goto alD
	}
alE:
	Cz = *(*int32)(unsafe.Add(a, uint32(aG)+48))
	if 0 <= Cz {
		goto alF
	}
alG:
	aBv = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	if aBv < 0 {
		goto by
	}
	CA = aBv
alH:
	aBw = l3 + int32(uint32(CA)>>3)&536870908
	bAC = *(*int32)(unsafe.Add(a, uint32(aBw)))
	*(*int32)(unsafe.Add(a, uint32(aBw))) = int32(int64(bAC) | int64(int32(1)<<(uint(CA)%32)))
by:
	bAD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bS != bAD {
		goto alI
	}
	aBy = 24
alJ:
	aBz = *(*int32)(unsafe.Add(a, uint32(aBy+aG)))
	if 0 <= aBz {
		nn = aBz
		goto alv
	}
	goto aD
alw:
	aBm = l3 + int32(uint32(Ct)>>3)&536870908
	bAs = *(*int32)(unsafe.Add(a, uint32(aBm)))
	*(*int32)(unsafe.Add(a, uint32(aBm))) = int32(int64(bAs) | int64(int32(1)<<(uint(Ct)%32)))
	goto alx
aly:
	aBn = l3 + int32(uint32(Cu)>>3)&536870908
	bAt = *(*int32)(unsafe.Add(a, uint32(aBn)))
	*(*int32)(unsafe.Add(a, uint32(aBn))) = int32(int64(bAt) | int64(int32(1)<<(uint(Cu)%32)))
	goto alz
alA:
	aBo = l3 + int32(uint32(Cv)>>3)&536870908
	bAu = *(*int32)(unsafe.Add(a, uint32(aBo)))
	*(*int32)(unsafe.Add(a, uint32(aBo))) = int32(int64(bAu) | int64(int32(1)<<(uint(Cv)%32)))
	goto alB
alC:
	Cw = *(*int32)(unsafe.Add(a, uint32(aG-16)))
	if 0 <= Cw {
		goto alK
	}
alL:
	Cx = *(*int32)(unsafe.Add(a, uint32(aG-24)))
	if 0 <= Cx {
		goto alM
	}
alN:
	aBr = *(*int32)(unsafe.Add(a, uint32(aG-20)))
	if 0 <= aBr {
		CA = aBr
		goto alH
	}
	goto by
alK:
	aBp = l3 + int32(uint32(Cw)>>3)&536870908
	bAw = *(*int32)(unsafe.Add(a, uint32(aBp)))
	*(*int32)(unsafe.Add(a, uint32(aBp))) = int32(int64(bAw) | int64(int32(1)<<(uint(Cw)%32)))
	goto alL
alM:
	aBq = l3 + int32(uint32(Cx)>>3)&536870908
	bAx = *(*int32)(unsafe.Add(a, uint32(aBq)))
	*(*int32)(unsafe.Add(a, uint32(aBq))) = int32(int64(bAx) | int64(int32(1)<<(uint(Cx)%32)))
	goto alN
alD:
	aBt = l3 + int32(uint32(Cy)>>3)&536870908
	bAA = *(*int32)(unsafe.Add(a, uint32(aBt)))
	*(*int32)(unsafe.Add(a, uint32(aBt))) = int32(int64(bAA) | int64(int32(1)<<(uint(Cy)%32)))
	goto alE
alF:
	aBu = l3 + int32(uint32(Cz)>>3)&536870908
	bAB = *(*int32)(unsafe.Add(a, uint32(aBu)))
	*(*int32)(unsafe.Add(a, uint32(aBu))) = int32(int64(bAB) | int64(int32(1)<<(uint(Cz)%32)))
	goto alG
alI:
	bAE = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bAE == bS {
		goto alO
	}
	aBx = 32
alP:
	aBy = aBx
	goto alJ
alO:
	aBx = 28
	goto alP
Be:
	aBB = d + bT*24
	aBC = *(*int32)(unsafe.Add(a, uint32(aBB)))
	bAH = int32(*(*uint8)(unsafe.Add(a, uint32(aBA)+28)))
	aBD = f3 | int32(uint32(bAH)>>2)
	if aBC != aBD {
		CB = aBD
		aBG = aBC
		aBH = aBB
		goto Bf
	}
	b = c
	goto a
Bg:
	Fn9384(m, l0, l2, bT)
	a = m.M
	bAI = m.ExcPending
	if bAI != 0 {
		goto b
	}
	goto c
Bi:
	bAM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bAN = *(*int32)(unsafe.Add(a, uint32(dZ)+48))
	aBM = *(*int32)(unsafe.Add(a, uint32(bAM+bAN*56)+20))
	if aBM == 0 {
		goto dm
	}
	bAO = *(*int32)(unsafe.Add(a, uint32(dZ)+64))
	aBN = aBM
	no = 0
alQ:
	bAP = *(*int32)(unsafe.Add(a, uint32(bAO+no)))
	if bT == bAP {
		bAQ = *(*int32)(unsafe.Add(a, uint32(dZ)+56))
		aBP = bAQ + no
		goto Bj
	}
	aBO = aBN - 1
	if aBO != 0 {
		aBN = aBO
		no = no + 4
		goto alQ
	}
	goto dm
Bk:
	aBS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bAS = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	np = aBR
alR:
	aH = bAS + np*36
	CC = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if 0 <= CC {
		goto alS
	}
alT:
	CD = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if 0 <= CD {
		goto alU
	}
alV:
	CE = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if 0 <= CE {
		goto alW
	}
alX:
	bAW = int32(*(*uint8)(unsafe.Add(a, uint32(aBS+np*28)+24)))
	if bAW == 137 {
		goto alY
	}
	aBZ = np + 1
	bAZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bAZ) <= uint32(aBZ) {
		goto bz
	}
	bA0 = int32(*(*uint8)(unsafe.Add(a, uint32(aBS+aBZ*28)+24)))
	if bA0 != 137 {
		goto bz
	}
	CH = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	if 0 <= CH {
		goto alZ
	}
al0:
	CI = *(*int32)(unsafe.Add(a, uint32(aH)+48))
	if 0 <= CI {
		goto al1
	}
al2:
	aB2 = *(*int32)(unsafe.Add(a, uint32(aH)+52))
	if aB2 < 0 {
		goto bz
	}
	CJ = aB2
al3:
	aB3 = l3 + int32(uint32(CJ)>>3)&536870908
	bA3 = *(*int32)(unsafe.Add(a, uint32(aB3)))
	*(*int32)(unsafe.Add(a, uint32(aB3))) = int32(int64(bA3) | int64(int32(1)<<(uint(CJ)%32)))
bz:
	bA4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bT != bA4 {
		goto al4
	}
	aB5 = 24
al5:
	aB6 = *(*int32)(unsafe.Add(a, uint32(aB5+aH)))
	if 0 <= aB6 {
		np = aB6
		goto alR
	}
	goto Bl
alS:
	aBT = l3 + int32(uint32(CC)>>3)&536870908
	bAT = *(*int32)(unsafe.Add(a, uint32(aBT)))
	*(*int32)(unsafe.Add(a, uint32(aBT))) = int32(int64(bAT) | int64(int32(1)<<(uint(CC)%32)))
	goto alT
alU:
	aBU = l3 + int32(uint32(CD)>>3)&536870908
	bAU = *(*int32)(unsafe.Add(a, uint32(aBU)))
	*(*int32)(unsafe.Add(a, uint32(aBU))) = int32(int64(bAU) | int64(int32(1)<<(uint(CD)%32)))
	goto alV
alW:
	aBV = l3 + int32(uint32(CE)>>3)&536870908
	bAV = *(*int32)(unsafe.Add(a, uint32(aBV)))
	*(*int32)(unsafe.Add(a, uint32(aBV))) = int32(int64(bAV) | int64(int32(1)<<(uint(CE)%32)))
	goto alX
alY:
	CF = *(*int32)(unsafe.Add(a, uint32(aH-16)))
	if 0 <= CF {
		goto al6
	}
al7:
	CG = *(*int32)(unsafe.Add(a, uint32(aH-24)))
	if 0 <= CG {
		goto al8
	}
al9:
	aBY = *(*int32)(unsafe.Add(a, uint32(aH-20)))
	if 0 <= aBY {
		CJ = aBY
		goto al3
	}
	goto bz
al6:
	aBW = l3 + int32(uint32(CF)>>3)&536870908
	bAX = *(*int32)(unsafe.Add(a, uint32(aBW)))
	*(*int32)(unsafe.Add(a, uint32(aBW))) = int32(int64(bAX) | int64(int32(1)<<(uint(CF)%32)))
	goto al7
al8:
	aBX = l3 + int32(uint32(CG)>>3)&536870908
	bAY = *(*int32)(unsafe.Add(a, uint32(aBX)))
	*(*int32)(unsafe.Add(a, uint32(aBX))) = int32(int64(bAY) | int64(int32(1)<<(uint(CG)%32)))
	goto al9
alZ:
	aB0 = l3 + int32(uint32(CH)>>3)&536870908
	bA1 = *(*int32)(unsafe.Add(a, uint32(aB0)))
	*(*int32)(unsafe.Add(a, uint32(aB0))) = int32(int64(bA1) | int64(int32(1)<<(uint(CH)%32)))
	goto al0
al1:
	aB1 = l3 + int32(uint32(CI)>>3)&536870908
	bA2 = *(*int32)(unsafe.Add(a, uint32(aB1)))
	*(*int32)(unsafe.Add(a, uint32(aB1))) = int32(int64(bA2) | int64(int32(1)<<(uint(CI)%32)))
	goto al2
al4:
	bA5 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if bA5 == bT {
		goto ama
	}
	aB4 = 32
amb:
	aB5 = aB4
	goto al5
ama:
	aB4 = 28
	goto amb
Al:
	CK = f | -1073741824
	goto Am
An:
	iG = aB7 | -520094722
	goto Ao
Ap:
	aB8 = iG | -2147483648
	goto Aq
Ar:
	f4 = iG
	goto As
At:
	aCb = d + bU*24
	aCc = *(*int32)(unsafe.Add(a, uint32(aCb)))
	bA8 = int32(*(*uint8)(unsafe.Add(a, uint32(aB9)+28)))
	aCd = 2
	aCe = int32(uint32(bA8)>>(uint(aCd)%32)) & 3
	if aCe == aCd {
		goto amc
	}
	aCf = -520093697
amd:
	if aCe != 0 {
		goto ame
	}
	aCg = 0
amf:
	if f4&-2147482624 != 0 {
		goto amg
	}
	nq = f4
amh:
	aCh = nq | -2147483648
	aCi = 1073741888
	if nq&aCi == aCi {
		goto ami
	}
	CL = nq
amj:
	aCj = 1073742080
	if CL&aCj == aCj {
		goto amk
	}
	aCk = CL
aml:
	aCl = aCg | aCk
	if aCc != aCl {
		CM = aCl
		aCo = aCc
		aCp = aCb
		goto Au
	}
	goto dd
amc:
	aCf = -1067384704
	goto amd
ame:
	aCg = aCf
	goto amf
amg:
	nq = f4 | -1073741824
	goto amh
ami:
	CL = aCh
	goto amj
amk:
	aCk = aCh
	goto aml
Av:
	Fn9384(m, l0, l2, bU)
	a = m.M
	bA9 = m.ExcPending
	if bA9 != 0 {
		goto b
	}
	goto c
Ax:
	bBd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bBe = *(*int32)(unsafe.Add(a, uint32(d0)+48))
	aCu = *(*int32)(unsafe.Add(a, uint32(bBd+bBe*56)+20))
	if aCu == 0 {
		goto de
	}
	bBf = *(*int32)(unsafe.Add(a, uint32(d0)+64))
	aCv = aCu
	nr = 0
amm:
	bBg = *(*int32)(unsafe.Add(a, uint32(bBf+nr)))
	if bU == bBg {
		bBh = *(*int32)(unsafe.Add(a, uint32(d0)+56))
		aCx = bBh + nr
		goto Ay
	}
	aCw = aCv - 1
	if aCw != 0 {
		aCv = aCw
		nr = nr + 4
		goto amm
	}
	goto de
Az:
	aCA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bBj = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ns = aCz
amn:
	aI = bBj + ns*36
	CN = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if 0 <= CN {
		goto amo
	}
amp:
	CO = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if 0 <= CO {
		goto amq
	}
amr:
	CP = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if 0 <= CP {
		goto ams
	}
amt:
	bBn = int32(*(*uint8)(unsafe.Add(a, uint32(aCA+ns*28)+24)))
	if bBn == 137 {
		goto amu
	}
	aCH = ns + 1
	bBq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bBq) <= uint32(aCH) {
		goto bA
	}
	bBr = int32(*(*uint8)(unsafe.Add(a, uint32(aCA+aCH*28)+24)))
	if bBr != 137 {
		goto bA
	}
	CS = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	if 0 <= CS {
		goto amv
	}
amw:
	CT = *(*int32)(unsafe.Add(a, uint32(aI)+48))
	if 0 <= CT {
		goto amx
	}
amy:
	aCK = *(*int32)(unsafe.Add(a, uint32(aI)+52))
	if aCK < 0 {
		goto bA
	}
	CU = aCK
amz:
	aCL = l3 + int32(uint32(CU)>>3)&536870908
	bBu = *(*int32)(unsafe.Add(a, uint32(aCL)))
	*(*int32)(unsafe.Add(a, uint32(aCL))) = int32(int64(bBu) | int64(int32(1)<<(uint(CU)%32)))
bA:
	bBv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bU != bBv {
		goto amA
	}
	aCN = 24
amB:
	aCO = *(*int32)(unsafe.Add(a, uint32(aCN+aI)))
	if 0 <= aCO {
		ns = aCO
		goto amn
	}
	goto dd
amo:
	aCB = l3 + int32(uint32(CN)>>3)&536870908
	bBk = *(*int32)(unsafe.Add(a, uint32(aCB)))
	*(*int32)(unsafe.Add(a, uint32(aCB))) = int32(int64(bBk) | int64(int32(1)<<(uint(CN)%32)))
	goto amp
amq:
	aCC = l3 + int32(uint32(CO)>>3)&536870908
	bBl = *(*int32)(unsafe.Add(a, uint32(aCC)))
	*(*int32)(unsafe.Add(a, uint32(aCC))) = int32(int64(bBl) | int64(int32(1)<<(uint(CO)%32)))
	goto amr
ams:
	aCD = l3 + int32(uint32(CP)>>3)&536870908
	bBm = *(*int32)(unsafe.Add(a, uint32(aCD)))
	*(*int32)(unsafe.Add(a, uint32(aCD))) = int32(int64(bBm) | int64(int32(1)<<(uint(CP)%32)))
	goto amt
amu:
	CQ = *(*int32)(unsafe.Add(a, uint32(aI-16)))
	if 0 <= CQ {
		goto amC
	}
amD:
	CR = *(*int32)(unsafe.Add(a, uint32(aI-24)))
	if 0 <= CR {
		goto amE
	}
amF:
	aCG = *(*int32)(unsafe.Add(a, uint32(aI-20)))
	if 0 <= aCG {
		CU = aCG
		goto amz
	}
	goto bA
amC:
	aCE = l3 + int32(uint32(CQ)>>3)&536870908
	bBo = *(*int32)(unsafe.Add(a, uint32(aCE)))
	*(*int32)(unsafe.Add(a, uint32(aCE))) = int32(int64(bBo) | int64(int32(1)<<(uint(CQ)%32)))
	goto amD
amE:
	aCF = l3 + int32(uint32(CR)>>3)&536870908
	bBp = *(*int32)(unsafe.Add(a, uint32(aCF)))
	*(*int32)(unsafe.Add(a, uint32(aCF))) = int32(int64(bBp) | int64(int32(1)<<(uint(CR)%32)))
	goto amF
amv:
	aCI = l3 + int32(uint32(CS)>>3)&536870908
	bBs = *(*int32)(unsafe.Add(a, uint32(aCI)))
	*(*int32)(unsafe.Add(a, uint32(aCI))) = int32(int64(bBs) | int64(int32(1)<<(uint(CS)%32)))
	goto amw
amx:
	aCJ = l3 + int32(uint32(CT)>>3)&536870908
	bBt = *(*int32)(unsafe.Add(a, uint32(aCJ)))
	*(*int32)(unsafe.Add(a, uint32(aCJ))) = int32(int64(bBt) | int64(int32(1)<<(uint(CT)%32)))
	goto amy
amA:
	bBw = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bBw == bU {
		goto amG
	}
	aCM = 32
amH:
	aCN = aCM
	goto amB
amG:
	aCM = 28
	goto amH
fk:
	if CY < 0 {
		goto r
	}
	nu = d + CY*24
	aCV = int32(*(*uint8)(unsafe.Add(a, uint32(nu)+4)))
	bBE = *(*int32)(unsafe.Add(a, uint32(nu)+20))
	if bBE|aCV&2 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(nu)+20)) = 0
	bBF = aCV & 253
	*(*uint8)(unsafe.Add(a, uint32(nu)+4)) = uint8(bBF)
	goto AE
df:
	bBD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	CY = bBD
	goto fk
AA:
	aCT = base.B2i32(nt == bBB)
	goto AB
AC:
	aCU = 2
	goto AD
AG:
	bBJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bBK = *(*int32)(unsafe.Add(a, uint32(d1)+48))
	aC0 = *(*int32)(unsafe.Add(a, uint32(bBJ+bBK*56)+20))
	if aC0 == 0 {
		goto dg
	}
	bBL = *(*int32)(unsafe.Add(a, uint32(d1)+64))
	aC1 = aC0
	nw = 0
amI:
	bBM = *(*int32)(unsafe.Add(a, uint32(bBL+nw)))
	if nv == bBM {
		bBN = *(*int32)(unsafe.Add(a, uint32(d1)+56))
		aC3 = bBN + nw
		goto AH
	}
	aC2 = aC1 - 1
	if aC2 != 0 {
		aC1 = aC2
		nw = nw + 4
		goto amI
	}
	goto dg
AI:
	aC6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bBP = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nx = aC5
amJ:
	aJ = bBP + nx*36
	CZ = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if 0 <= CZ {
		goto amK
	}
amL:
	C0 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if 0 <= C0 {
		goto amM
	}
amN:
	C1 = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if 0 <= C1 {
		goto amO
	}
amP:
	bBT = int32(*(*uint8)(unsafe.Add(a, uint32(aC6+nx*28)+24)))
	if bBT == 137 {
		goto amQ
	}
	aDd = nx + 1
	bBW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bBW) <= uint32(aDd) {
		goto bB
	}
	bBX = int32(*(*uint8)(unsafe.Add(a, uint32(aC6+aDd*28)+24)))
	if bBX != 137 {
		goto bB
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	if 0 <= C4 {
		goto amR
	}
amS:
	C5 = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	if 0 <= C5 {
		goto amT
	}
amU:
	aDg = *(*int32)(unsafe.Add(a, uint32(aJ)+52))
	if aDg < 0 {
		goto bB
	}
	C6 = aDg
amV:
	aDh = l3 + int32(uint32(C6)>>3)&536870908
	bB0 = *(*int32)(unsafe.Add(a, uint32(aDh)))
	*(*int32)(unsafe.Add(a, uint32(aDh))) = int32(int64(bB0) | int64(int32(1)<<(uint(C6)%32)))
bB:
	bB1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if nv != bB1 {
		goto amW
	}
	aDj = 24
amX:
	aDk = *(*int32)(unsafe.Add(a, uint32(aDj+aJ)))
	if 0 <= aDk {
		nx = aDk
		goto amJ
	}
	goto r
amK:
	aC7 = l3 + int32(uint32(CZ)>>3)&536870908
	bBQ = *(*int32)(unsafe.Add(a, uint32(aC7)))
	*(*int32)(unsafe.Add(a, uint32(aC7))) = int32(int64(bBQ) | int64(int32(1)<<(uint(CZ)%32)))
	goto amL
amM:
	aC8 = l3 + int32(uint32(C0)>>3)&536870908
	bBR = *(*int32)(unsafe.Add(a, uint32(aC8)))
	*(*int32)(unsafe.Add(a, uint32(aC8))) = int32(int64(bBR) | int64(int32(1)<<(uint(C0)%32)))
	goto amN
amO:
	aC9 = l3 + int32(uint32(C1)>>3)&536870908
	bBS = *(*int32)(unsafe.Add(a, uint32(aC9)))
	*(*int32)(unsafe.Add(a, uint32(aC9))) = int32(int64(bBS) | int64(int32(1)<<(uint(C1)%32)))
	goto amP
amQ:
	C2 = *(*int32)(unsafe.Add(a, uint32(aJ-16)))
	if 0 <= C2 {
		goto amY
	}
amZ:
	C3 = *(*int32)(unsafe.Add(a, uint32(aJ-24)))
	if 0 <= C3 {
		goto am0
	}
am1:
	aDc = *(*int32)(unsafe.Add(a, uint32(aJ-20)))
	if 0 <= aDc {
		C6 = aDc
		goto amV
	}
	goto bB
amY:
	aDa = l3 + int32(uint32(C2)>>3)&536870908
	bBU = *(*int32)(unsafe.Add(a, uint32(aDa)))
	*(*int32)(unsafe.Add(a, uint32(aDa))) = int32(int64(bBU) | int64(int32(1)<<(uint(C2)%32)))
	goto amZ
am0:
	aDb = l3 + int32(uint32(C3)>>3)&536870908
	bBV = *(*int32)(unsafe.Add(a, uint32(aDb)))
	*(*int32)(unsafe.Add(a, uint32(aDb))) = int32(int64(bBV) | int64(int32(1)<<(uint(C3)%32)))
	goto am1
amR:
	aDe = l3 + int32(uint32(C4)>>3)&536870908
	bBY = *(*int32)(unsafe.Add(a, uint32(aDe)))
	*(*int32)(unsafe.Add(a, uint32(aDe))) = int32(int64(bBY) | int64(int32(1)<<(uint(C4)%32)))
	goto amS
amT:
	aDf = l3 + int32(uint32(C5)>>3)&536870908
	bBZ = *(*int32)(unsafe.Add(a, uint32(aDf)))
	*(*int32)(unsafe.Add(a, uint32(aDf))) = int32(int64(bBZ) | int64(int32(1)<<(uint(C5)%32)))
	goto amU
amW:
	bB2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bB2 == nv {
		goto am2
	}
	aDi = 32
am3:
	aDj = aDi
	goto amX
am2:
	aDi = 28
	goto am3
AJ:
	bB3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bB3&2 != 0 {
		goto am4
	}
	bB5 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bB6 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	iI = bB5 + bB6<<4
am5:
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+8)))
	switch C7 - 7 {
	case 0:
		goto am6
	default:
	case 4:
		ct = -521143298
		goto A
	}
	aDX = int32(1) << (uint(C7) % 32)
	bCe = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+9)))
	if bCe != 0 {
		ct = aDX
		goto A
	}
	if C7 == 6 {
		goto am7
	}
	aDY = aDX
am8:
	ct = aDY
	goto A
am6:
	bB7 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+9)))
	if bB7 != 0 {
		goto am9
	}
	d2 = -2147483520
ana:
	f5 = *(*int32)(unsafe.Add(a, uint32(iI)))
	bB8 = *(*int32)(unsafe.Add(a, uint32(f5)+24))
	if bB8 == 0 {
		goto anb
	}
	bB9 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+8)))
	if bB9&4 != 0 {
		goto anc
	}
	aDK = *(*int32)(unsafe.Add(a, uint32(f5)+20))
	if aDK == 0 {
		f8 = d2
		goto am
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(f5)+16))
	Dc = 24
	aDL = aDK * Dc
	aDM = aDL - Dc
	bCa = base.I32_div_u_s(aDM, Dc)
	if bCa&1 != 0 {
		goto and
	}
	aDN = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+8)))
	if aDN != 0 {
		goto ane
	}
	aDP = d2
anf:
	Dd = aDP
	aDQ = iJ + 24
ang:
	if uint32(aDM) < 24 {
		f8 = Dd
		goto am
	}
	f7 = aDQ
	De = Dd
anh:
	aDR = int32(*(*uint8)(unsafe.Add(a, uint32(f7+8))))
	if aDR != 0 {
		goto ani
	}
	Df = De
anj:
	aDT = int32(*(*uint8)(unsafe.Add(a, uint32(f7+32))))
	if aDT != 0 {
		goto ank
	}
	Dg = Df
anl:
	aDV = f7 + 48
	if aDV != iJ+aDL {
		f7 = aDV
		De = Dg
		goto anh
	}
	f8 = Dg
am:
	aDW = f8
anm:
	ct = aDW
	goto A
am4:
	bB4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	iI = bB4
	goto am5
am9:
	d2 = -1073741696
	goto ana
anb:
	aDW = d2 | 536870912
	goto anm
anc:
	C8 = d2 | 2097152
	aDl = *(*int32)(unsafe.Add(a, uint32(f5)+20))
	if aDl == 0 {
		f8 = C8
		goto am
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(f5)+16))
	aDm = 4
	aDn = aDl << (uint(aDm) % 32)
	aDo = aDn - 16
	aDp = (int32(uint32(aDo)>>(uint(aDm)%32)) + 1) & 3
	if aDp == 0 {
		goto ann
	}
	Da = C9
	aDq = aDp << 4
	aDr = C8
ano:
	aDs = int32(*(*uint8)(unsafe.Add(a, uint32(Da+8))))
	if aDs != 0 {
		goto anp
	}
	aDt = 0
anq:
	aDu = aDt | aDr
	aDv = 16
	aDw = Da + aDv
	aDx = aDq - aDv
	if aDx != 0 {
		Da = aDw
		aDq = aDx
		aDr = aDu
		goto ano
	}
	aDy = aDw
	Db = aDu
anr:
	if uint32(aDo) < 48 {
		f8 = Db
		goto am
	}
	f6 = aDy
	aDz = Db
ans:
	aDA = int32(*(*uint8)(unsafe.Add(a, uint32(f6+56))))
	if aDA != 0 {
		goto ant
	}
	aDB = 0
anu:
	aDC = int32(*(*uint8)(unsafe.Add(a, uint32(f6+40))))
	if aDC != 0 {
		goto anv
	}
	aDD = 0
anw:
	aDE = int32(*(*uint8)(unsafe.Add(a, uint32(f6+24))))
	if aDE != 0 {
		goto anx
	}
	aDF = 0
anz:
	aDG = int32(*(*uint8)(unsafe.Add(a, uint32(f6+8))))
	if aDG != 0 {
		goto anA
	}
	aDH = 0
anB:
	aDI = aDB | (aDD | (aDF | (aDH | aDz)))
	aDJ = f6 - -64
	if aDJ != C9+aDn {
		f6 = aDJ
		aDz = aDI
		goto ans
	}
	f8 = aDI
	goto am
ann:
	aDy = C9
	Db = C8
	goto anr
anp:
	aDt = int32(1024) << (uint(aDs) % 32)
	goto anq
ant:
	aDB = int32(1024) << (uint(aDA) % 32)
	goto anu
anv:
	aDD = int32(1024) << (uint(aDC) % 32)
	goto anw
anx:
	aDF = int32(1024) << (uint(aDE) % 32)
	goto anz
anA:
	aDH = int32(1024) << (uint(aDG) % 32)
	goto anB
and:
	Dd = d2
	aDQ = iJ
	goto ang
ane:
	bCb = *(*int32)(unsafe.Add(a, uint32(iJ)+20))
	if bCb != 0 {
		goto anC
	}
	aDO = 4194304
anD:
	aDP = int32(int64(int32(1024)<<(uint(aDN)%32))|int64(aDO)) | d2
	goto anf
anC:
	aDO = 8388608
	goto anD
ani:
	bCc = *(*int32)(unsafe.Add(a, uint32(f7+20)))
	if bCc != 0 {
		goto anE
	}
	aDS = 4194304
anF:
	Df = int32(int64(int32(1024)<<(uint(aDR)%32))|int64(aDS)) | De
	goto anj
anE:
	aDS = 8388608
	goto anF
ank:
	bCd = *(*int32)(unsafe.Add(a, uint32(f7+44)))
	if bCd != 0 {
		goto anG
	}
	aDU = 4194304
anH:
	Dg = int32(int64(int32(1024)<<(uint(aDT)%32))|int64(aDU)) | Df
	goto anl
anG:
	aDU = 8388608
	goto anH
am7:
	aDY = -2147483584
	goto am8
AK:
	aD3 = d + bV*24
	aD4 = *(*int32)(unsafe.Add(a, uint32(aD3)))
	bCi = int32(*(*uint8)(unsafe.Add(a, uint32(aD2)+28)))
	aD5 = Dh | int32(uint32(bCi)>>2)
	if aD4 != aD5 {
		Di = aD5
		aD8 = aD4
		aD9 = aD3
		goto AL
	}
	nB = ny
	goto dh
AM:
	Fn9384(m, l0, l2, bV)
	a = m.M
	bCj = m.ExcPending
	if bCj != 0 {
		goto b
	}
	goto c
AO:
	bCn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bCo = *(*int32)(unsafe.Add(a, uint32(d3)+48))
	aEe = *(*int32)(unsafe.Add(a, uint32(bCn+bCo*56)+20))
	if aEe == 0 {
		goto di
	}
	bCp = *(*int32)(unsafe.Add(a, uint32(d3)+64))
	aEf = aEe
	nz = 0
anI:
	bCq = *(*int32)(unsafe.Add(a, uint32(bCp+nz)))
	if bV == bCq {
		bCr = *(*int32)(unsafe.Add(a, uint32(d3)+56))
		aEh = bCr + nz
		goto AP
	}
	aEg = aEf - 1
	if aEg != 0 {
		aEf = aEg
		nz = nz + 4
		goto anI
	}
	goto di
AQ:
	aEk = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bCt = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nA = aEj
anJ:
	aK = bCt + nA*36
	Dj = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if 0 <= Dj {
		goto anK
	}
anL:
	Dk = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if 0 <= Dk {
		goto anM
	}
anN:
	Dl = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if 0 <= Dl {
		goto anO
	}
anP:
	bCx = int32(*(*uint8)(unsafe.Add(a, uint32(aEk+nA*28)+24)))
	if bCx == 137 {
		goto anQ
	}
	aEr = nA + 1
	bCA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bCA) <= uint32(aEr) {
		goto bC
	}
	bCB = int32(*(*uint8)(unsafe.Add(a, uint32(aEk+aEr*28)+24)))
	if bCB != 137 {
		goto bC
	}
	Do = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	if 0 <= Do {
		goto anR
	}
anS:
	Dp = *(*int32)(unsafe.Add(a, uint32(aK)+48))
	if 0 <= Dp {
		goto anT
	}
anU:
	aEu = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	if aEu < 0 {
		goto bC
	}
	Dq = aEu
anV:
	aEv = l3 + int32(uint32(Dq)>>3)&536870908
	bCE = *(*int32)(unsafe.Add(a, uint32(aEv)))
	*(*int32)(unsafe.Add(a, uint32(aEv))) = int32(int64(bCE) | int64(int32(1)<<(uint(Dq)%32)))
bC:
	bCF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bV != bCF {
		goto anW
	}
	aEx = 24
anX:
	aEy = *(*int32)(unsafe.Add(a, uint32(aEx+aK)))
	if 0 <= aEy {
		nA = aEy
		goto anJ
	}
	goto AR
anK:
	aEl = l3 + int32(uint32(Dj)>>3)&536870908
	bCu = *(*int32)(unsafe.Add(a, uint32(aEl)))
	*(*int32)(unsafe.Add(a, uint32(aEl))) = int32(int64(bCu) | int64(int32(1)<<(uint(Dj)%32)))
	goto anL
anM:
	aEm = l3 + int32(uint32(Dk)>>3)&536870908
	bCv = *(*int32)(unsafe.Add(a, uint32(aEm)))
	*(*int32)(unsafe.Add(a, uint32(aEm))) = int32(int64(bCv) | int64(int32(1)<<(uint(Dk)%32)))
	goto anN
anO:
	aEn = l3 + int32(uint32(Dl)>>3)&536870908
	bCw = *(*int32)(unsafe.Add(a, uint32(aEn)))
	*(*int32)(unsafe.Add(a, uint32(aEn))) = int32(int64(bCw) | int64(int32(1)<<(uint(Dl)%32)))
	goto anP
anQ:
	Dm = *(*int32)(unsafe.Add(a, uint32(aK-16)))
	if 0 <= Dm {
		goto anY
	}
anZ:
	Dn = *(*int32)(unsafe.Add(a, uint32(aK-24)))
	if 0 <= Dn {
		goto an0
	}
an1:
	aEq = *(*int32)(unsafe.Add(a, uint32(aK-20)))
	if 0 <= aEq {
		Dq = aEq
		goto anV
	}
	goto bC
anY:
	aEo = l3 + int32(uint32(Dm)>>3)&536870908
	bCy = *(*int32)(unsafe.Add(a, uint32(aEo)))
	*(*int32)(unsafe.Add(a, uint32(aEo))) = int32(int64(bCy) | int64(int32(1)<<(uint(Dm)%32)))
	goto anZ
an0:
	aEp = l3 + int32(uint32(Dn)>>3)&536870908
	bCz = *(*int32)(unsafe.Add(a, uint32(aEp)))
	*(*int32)(unsafe.Add(a, uint32(aEp))) = int32(int64(bCz) | int64(int32(1)<<(uint(Dn)%32)))
	goto an1
anR:
	aEs = l3 + int32(uint32(Do)>>3)&536870908
	bCC = *(*int32)(unsafe.Add(a, uint32(aEs)))
	*(*int32)(unsafe.Add(a, uint32(aEs))) = int32(int64(bCC) | int64(int32(1)<<(uint(Do)%32)))
	goto anS
anT:
	aEt = l3 + int32(uint32(Dp)>>3)&536870908
	bCD = *(*int32)(unsafe.Add(a, uint32(aEt)))
	*(*int32)(unsafe.Add(a, uint32(aEt))) = int32(int64(bCD) | int64(int32(1)<<(uint(Dp)%32)))
	goto anU
anW:
	bCG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bCG == bV {
		goto an2
	}
	aEw = 32
an3:
	aEx = aEw
	goto anX
an2:
	aEw = 28
	goto an3
AS:
	aEA = d + bW*24
	aEB = *(*int32)(unsafe.Add(a, uint32(aEA)))
	bCK = int32(*(*uint8)(unsafe.Add(a, uint32(aEz)+28)))
	aEC = Dr | int32(uint32(bCK)>>2)
	if aEB != aEC {
		Ds = aEC
		aEF = aEB
		aEG = aEA
		goto AT
	}
	b = c
	goto a
AU:
	Fn9384(m, l0, l2, bW)
	a = m.M
	bCL = m.ExcPending
	if bCL != 0 {
		goto b
	}
	goto c
AW:
	bCP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bCQ = *(*int32)(unsafe.Add(a, uint32(d4)+48))
	aEL = *(*int32)(unsafe.Add(a, uint32(bCP+bCQ*56)+20))
	if aEL == 0 {
		goto dj
	}
	bCR = *(*int32)(unsafe.Add(a, uint32(d4)+64))
	aEM = aEL
	nC = 0
an4:
	bCS = *(*int32)(unsafe.Add(a, uint32(bCR+nC)))
	if bW == bCS {
		bCT = *(*int32)(unsafe.Add(a, uint32(d4)+56))
		aEO = bCT + nC
		goto AX
	}
	aEN = aEM - 1
	if aEN != 0 {
		aEM = aEN
		nC = nC + 4
		goto an4
	}
	goto dj
AY:
	aER = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bCV = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nD = aEQ
an5:
	aL = bCV + nD*36
	Dt = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if 0 <= Dt {
		goto an6
	}
an7:
	Du = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if 0 <= Du {
		goto an8
	}
an9:
	Dv = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if 0 <= Dv {
		goto aoa
	}
aob:
	bCZ = int32(*(*uint8)(unsafe.Add(a, uint32(aER+nD*28)+24)))
	if bCZ == 137 {
		goto aoc
	}
	aEY = nD + 1
	bC2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bC2) <= uint32(aEY) {
		goto bD
	}
	bC3 = int32(*(*uint8)(unsafe.Add(a, uint32(aER+aEY*28)+24)))
	if bC3 != 137 {
		goto bD
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(aL)+56))
	if 0 <= Dy {
		goto aod
	}
aoe:
	Dz = *(*int32)(unsafe.Add(a, uint32(aL)+48))
	if 0 <= Dz {
		goto aof
	}
aog:
	aE1 = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	if aE1 < 0 {
		goto bD
	}
	DA = aE1
aoh:
	aE2 = l3 + int32(uint32(DA)>>3)&536870908
	bC6 = *(*int32)(unsafe.Add(a, uint32(aE2)))
	*(*int32)(unsafe.Add(a, uint32(aE2))) = int32(int64(bC6) | int64(int32(1)<<(uint(DA)%32)))
bD:
	bC7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bW != bC7 {
		goto aoi
	}
	aE4 = 24
aoj:
	aE5 = *(*int32)(unsafe.Add(a, uint32(aE4+aL)))
	if 0 <= aE5 {
		nD = aE5
		goto an5
	}
	goto AZ
an6:
	aES = l3 + int32(uint32(Dt)>>3)&536870908
	bCW = *(*int32)(unsafe.Add(a, uint32(aES)))
	*(*int32)(unsafe.Add(a, uint32(aES))) = int32(int64(bCW) | int64(int32(1)<<(uint(Dt)%32)))
	goto an7
an8:
	aET = l3 + int32(uint32(Du)>>3)&536870908
	bCX = *(*int32)(unsafe.Add(a, uint32(aET)))
	*(*int32)(unsafe.Add(a, uint32(aET))) = int32(int64(bCX) | int64(int32(1)<<(uint(Du)%32)))
	goto an9
aoa:
	aEU = l3 + int32(uint32(Dv)>>3)&536870908
	bCY = *(*int32)(unsafe.Add(a, uint32(aEU)))
	*(*int32)(unsafe.Add(a, uint32(aEU))) = int32(int64(bCY) | int64(int32(1)<<(uint(Dv)%32)))
	goto aob
aoc:
	Dw = *(*int32)(unsafe.Add(a, uint32(aL-16)))
	if 0 <= Dw {
		goto aok
	}
aol:
	Dx = *(*int32)(unsafe.Add(a, uint32(aL-24)))
	if 0 <= Dx {
		goto aom
	}
aon:
	aEX = *(*int32)(unsafe.Add(a, uint32(aL-20)))
	if 0 <= aEX {
		DA = aEX
		goto aoh
	}
	goto bD
aok:
	aEV = l3 + int32(uint32(Dw)>>3)&536870908
	bC0 = *(*int32)(unsafe.Add(a, uint32(aEV)))
	*(*int32)(unsafe.Add(a, uint32(aEV))) = int32(int64(bC0) | int64(int32(1)<<(uint(Dw)%32)))
	goto aol
aom:
	aEW = l3 + int32(uint32(Dx)>>3)&536870908
	bC1 = *(*int32)(unsafe.Add(a, uint32(aEW)))
	*(*int32)(unsafe.Add(a, uint32(aEW))) = int32(int64(bC1) | int64(int32(1)<<(uint(Dx)%32)))
	goto aon
aod:
	aEZ = l3 + int32(uint32(Dy)>>3)&536870908
	bC4 = *(*int32)(unsafe.Add(a, uint32(aEZ)))
	*(*int32)(unsafe.Add(a, uint32(aEZ))) = int32(int64(bC4) | int64(int32(1)<<(uint(Dy)%32)))
	goto aoe
aof:
	aE0 = l3 + int32(uint32(Dz)>>3)&536870908
	bC5 = *(*int32)(unsafe.Add(a, uint32(aE0)))
	*(*int32)(unsafe.Add(a, uint32(aE0))) = int32(int64(bC5) | int64(int32(1)<<(uint(Dz)%32)))
	goto aog
aoi:
	bC8 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bC8 == bW {
		goto aoo
	}
	aE3 = 32
aop:
	aE4 = aE3
	goto aoj
aoo:
	aE3 = 28
	goto aop
z6:
	aE7 = d + bX*24
	aE8 = *(*int32)(unsafe.Add(a, uint32(aE7)))
	bDb = int32(*(*uint8)(unsafe.Add(a, uint32(aE6)+28)))
	aE9 = 2
	aFa = int32(uint32(bDb)>>(uint(aE9)%32)) & 3
	aFb = -520093698
	if aFa != 0 {
		goto aoq
	}
	DB = aFb
aor:
	if aE8 != DB {
		DC = DB
		aFf = aE8
		aFg = aE7
		goto z7
	}
	goto aC
aoq:
	DB = base.B2i32(aFa != aE9) | aFb
	goto aor
z8:
	Fn9384(m, l0, l2, bX)
	a = m.M
	bDc = m.ExcPending
	if bDc != 0 {
		goto b
	}
	goto c
Aa:
	bDg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bDh = *(*int32)(unsafe.Add(a, uint32(d5)+48))
	aFl = *(*int32)(unsafe.Add(a, uint32(bDg+bDh*56)+20))
	if aFl == 0 {
		goto db
	}
	bDi = *(*int32)(unsafe.Add(a, uint32(d5)+64))
	aFm = aFl
	nE = 0
aos:
	bDj = *(*int32)(unsafe.Add(a, uint32(bDi+nE)))
	if bX == bDj {
		bDk = *(*int32)(unsafe.Add(a, uint32(d5)+56))
		aFo = bDk + nE
		goto Ab
	}
	aFn = aFm - 1
	if aFn != 0 {
		aFm = aFn
		nE = nE + 4
		goto aos
	}
	goto db
Ac:
	aFr = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bDm = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nF = aFq
aot:
	aM = bDm + nF*36
	DD = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if 0 <= DD {
		goto aou
	}
aov:
	DE = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if 0 <= DE {
		goto aow
	}
aox:
	DF = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if 0 <= DF {
		goto aoy
	}
aoz:
	bDq = int32(*(*uint8)(unsafe.Add(a, uint32(aFr+nF*28)+24)))
	if bDq == 137 {
		goto aoA
	}
	aFy = nF + 1
	bDt = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bDt) <= uint32(aFy) {
		goto bE
	}
	bDu = int32(*(*uint8)(unsafe.Add(a, uint32(aFr+aFy*28)+24)))
	if bDu != 137 {
		goto bE
	}
	DI = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	if 0 <= DI {
		goto aoB
	}
aoC:
	DJ = *(*int32)(unsafe.Add(a, uint32(aM)+48))
	if 0 <= DJ {
		goto aoD
	}
aoE:
	aFB = *(*int32)(unsafe.Add(a, uint32(aM)+52))
	if aFB < 0 {
		goto bE
	}
	DK = aFB
aoF:
	aFC = l3 + int32(uint32(DK)>>3)&536870908
	bDx = *(*int32)(unsafe.Add(a, uint32(aFC)))
	*(*int32)(unsafe.Add(a, uint32(aFC))) = int32(int64(bDx) | int64(int32(1)<<(uint(DK)%32)))
bE:
	bDy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bX != bDy {
		goto aoG
	}
	aFE = 24
aoH:
	aFF = *(*int32)(unsafe.Add(a, uint32(aFE+aM)))
	if 0 <= aFF {
		nF = aFF
		goto aot
	}
	goto aC
aou:
	aFs = l3 + int32(uint32(DD)>>3)&536870908
	bDn = *(*int32)(unsafe.Add(a, uint32(aFs)))
	*(*int32)(unsafe.Add(a, uint32(aFs))) = int32(int64(bDn) | int64(int32(1)<<(uint(DD)%32)))
	goto aov
aow:
	aFt = l3 + int32(uint32(DE)>>3)&536870908
	bDo = *(*int32)(unsafe.Add(a, uint32(aFt)))
	*(*int32)(unsafe.Add(a, uint32(aFt))) = int32(int64(bDo) | int64(int32(1)<<(uint(DE)%32)))
	goto aox
aoy:
	aFu = l3 + int32(uint32(DF)>>3)&536870908
	bDp = *(*int32)(unsafe.Add(a, uint32(aFu)))
	*(*int32)(unsafe.Add(a, uint32(aFu))) = int32(int64(bDp) | int64(int32(1)<<(uint(DF)%32)))
	goto aoz
aoA:
	DG = *(*int32)(unsafe.Add(a, uint32(aM-16)))
	if 0 <= DG {
		goto aoI
	}
aoJ:
	DH = *(*int32)(unsafe.Add(a, uint32(aM-24)))
	if 0 <= DH {
		goto aoK
	}
aoL:
	aFx = *(*int32)(unsafe.Add(a, uint32(aM-20)))
	if 0 <= aFx {
		DK = aFx
		goto aoF
	}
	goto bE
aoI:
	aFv = l3 + int32(uint32(DG)>>3)&536870908
	bDr = *(*int32)(unsafe.Add(a, uint32(aFv)))
	*(*int32)(unsafe.Add(a, uint32(aFv))) = int32(int64(bDr) | int64(int32(1)<<(uint(DG)%32)))
	goto aoJ
aoK:
	aFw = l3 + int32(uint32(DH)>>3)&536870908
	bDs = *(*int32)(unsafe.Add(a, uint32(aFw)))
	*(*int32)(unsafe.Add(a, uint32(aFw))) = int32(int64(bDs) | int64(int32(1)<<(uint(DH)%32)))
	goto aoL
aoB:
	aFz = l3 + int32(uint32(DI)>>3)&536870908
	bDv = *(*int32)(unsafe.Add(a, uint32(aFz)))
	*(*int32)(unsafe.Add(a, uint32(aFz))) = int32(int64(bDv) | int64(int32(1)<<(uint(DI)%32)))
	goto aoC
aoD:
	aFA = l3 + int32(uint32(DJ)>>3)&536870908
	bDw = *(*int32)(unsafe.Add(a, uint32(aFA)))
	*(*int32)(unsafe.Add(a, uint32(aFA))) = int32(int64(bDw) | int64(int32(1)<<(uint(DJ)%32)))
	goto aoE
aoG:
	bDz = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if bDz == bX {
		goto aoM
	}
	aFD = 32
aoN:
	aFE = aFD
	goto aoH
aoM:
	aFD = 28
	goto aoN
Ad:
	aFH = d + bY*24
	aFI = *(*int32)(unsafe.Add(a, uint32(aFH)))
	bDD = int32(*(*uint8)(unsafe.Add(a, uint32(aFG)+28)))
	aFJ = 2
	aFK = int32(uint32(bDD)>>(uint(aFJ)%32)) & 3
	aFL = -520093698
	if aFK != 0 {
		goto aoO
	}
	DL = aFL
aoP:
	if aFI != DL {
		DM = DL
		aFP = aFH
		aFQ = aFI
		goto Ae
	}
	b = c
	goto a
aoO:
	DL = base.B2i32(aFK != aFJ) | aFL
	goto aoP
Af:
	Fn9384(m, l0, l2, bY)
	a = m.M
	bDE = m.ExcPending
	if bDE != 0 {
		goto b
	}
	goto c
Ah:
	bDI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bDJ = *(*int32)(unsafe.Add(a, uint32(d6)+48))
	aFV = *(*int32)(unsafe.Add(a, uint32(bDI+bDJ*56)+20))
	if aFV == 0 {
		goto dc
	}
	bDK = *(*int32)(unsafe.Add(a, uint32(d6)+64))
	aFW = aFV
	nG = 0
aoQ:
	bDL = *(*int32)(unsafe.Add(a, uint32(bDK+nG)))
	if bY == bDL {
		bDM = *(*int32)(unsafe.Add(a, uint32(d6)+56))
		aFY = bDM + nG
		goto Ai
	}
	aFX = aFW - 1
	if aFX != 0 {
		aFW = aFX
		nG = nG + 4
		goto aoQ
	}
	goto dc
Aj:
	aF1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bDO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nH = aF0
aoR:
	aN = bDO + nH*36
	DN = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if 0 <= DN {
		goto aoS
	}
aoT:
	DO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if 0 <= DO {
		goto aoU
	}
aoV:
	DP = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if 0 <= DP {
		goto aoW
	}
aoX:
	bDS = int32(*(*uint8)(unsafe.Add(a, uint32(aF1+nH*28)+24)))
	if bDS == 137 {
		goto aoY
	}
	aF8 = nH + 1
	bDV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bDV) <= uint32(aF8) {
		goto bF
	}
	bDW = int32(*(*uint8)(unsafe.Add(a, uint32(aF1+aF8*28)+24)))
	if bDW != 137 {
		goto bF
	}
	DS = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	if 0 <= DS {
		goto aoZ
	}
ao0:
	DT = *(*int32)(unsafe.Add(a, uint32(aN)+48))
	if 0 <= DT {
		goto ao1
	}
ao2:
	aGb = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	if aGb < 0 {
		goto bF
	}
	DU = aGb
ao3:
	aGc = l3 + int32(uint32(DU)>>3)&536870908
	bDZ = *(*int32)(unsafe.Add(a, uint32(aGc)))
	*(*int32)(unsafe.Add(a, uint32(aGc))) = int32(int64(bDZ) | int64(int32(1)<<(uint(DU)%32)))
bF:
	bD0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bY != bD0 {
		goto ao4
	}
	aGe = 24
ao5:
	aGf = *(*int32)(unsafe.Add(a, uint32(aGe+aN)))
	if 0 <= aGf {
		nH = aGf
		goto aoR
	}
	goto Ak
aoS:
	aF2 = l3 + int32(uint32(DN)>>3)&536870908
	bDP = *(*int32)(unsafe.Add(a, uint32(aF2)))
	*(*int32)(unsafe.Add(a, uint32(aF2))) = int32(int64(bDP) | int64(int32(1)<<(uint(DN)%32)))
	goto aoT
aoU:
	aF3 = l3 + int32(uint32(DO)>>3)&536870908
	bDQ = *(*int32)(unsafe.Add(a, uint32(aF3)))
	*(*int32)(unsafe.Add(a, uint32(aF3))) = int32(int64(bDQ) | int64(int32(1)<<(uint(DO)%32)))
	goto aoV
aoW:
	aF4 = l3 + int32(uint32(DP)>>3)&536870908
	bDR = *(*int32)(unsafe.Add(a, uint32(aF4)))
	*(*int32)(unsafe.Add(a, uint32(aF4))) = int32(int64(bDR) | int64(int32(1)<<(uint(DP)%32)))
	goto aoX
aoY:
	DQ = *(*int32)(unsafe.Add(a, uint32(aN-16)))
	if 0 <= DQ {
		goto ao6
	}
ao7:
	DR = *(*int32)(unsafe.Add(a, uint32(aN-24)))
	if 0 <= DR {
		goto ao8
	}
ao9:
	aF7 = *(*int32)(unsafe.Add(a, uint32(aN-20)))
	if 0 <= aF7 {
		DU = aF7
		goto ao3
	}
	goto bF
ao6:
	aF5 = l3 + int32(uint32(DQ)>>3)&536870908
	bDT = *(*int32)(unsafe.Add(a, uint32(aF5)))
	*(*int32)(unsafe.Add(a, uint32(aF5))) = int32(int64(bDT) | int64(int32(1)<<(uint(DQ)%32)))
	goto ao7
ao8:
	aF6 = l3 + int32(uint32(DR)>>3)&536870908
	bDU = *(*int32)(unsafe.Add(a, uint32(aF6)))
	*(*int32)(unsafe.Add(a, uint32(aF6))) = int32(int64(bDU) | int64(int32(1)<<(uint(DR)%32)))
	goto ao9
aoZ:
	aF9 = l3 + int32(uint32(DS)>>3)&536870908
	bDX = *(*int32)(unsafe.Add(a, uint32(aF9)))
	*(*int32)(unsafe.Add(a, uint32(aF9))) = int32(int64(bDX) | int64(int32(1)<<(uint(DS)%32)))
	goto ao0
ao1:
	aGa = l3 + int32(uint32(DT)>>3)&536870908
	bDY = *(*int32)(unsafe.Add(a, uint32(aGa)))
	*(*int32)(unsafe.Add(a, uint32(aGa))) = int32(int64(bDY) | int64(int32(1)<<(uint(DT)%32)))
	goto ao2
ao4:
	bD1 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bD1 == bY {
		goto apa
	}
	aGd = 32
apb:
	aGe = aGd
	goto ao5
apa:
	aGd = 28
	goto apb
zY:
	aGh = d + bZ*24
	aGi = *(*int32)(unsafe.Add(a, uint32(aGh)))
	bD4 = int32(*(*uint8)(unsafe.Add(a, uint32(aGg)+28)))
	aGj = 2
	aGk = int32(uint32(bD4)>>(uint(aGj)%32)) & 3
	aGl = -520093698
	if aGk != 0 {
		goto apc
	}
	DV = aGl
apd:
	if aGi != DV {
		DW = DV
		aGp = aGh
		aGq = aGi
		goto zZ
	}
	b = c
	goto a
apc:
	DV = base.B2i32(aGk != aGj) | aGl
	goto apd
z0:
	Fn9384(m, l0, l2, bZ)
	a = m.M
	bD5 = m.ExcPending
	if bD5 != 0 {
		goto b
	}
	goto c
z2:
	bD9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bEa = *(*int32)(unsafe.Add(a, uint32(d7)+48))
	aGv = *(*int32)(unsafe.Add(a, uint32(bD9+bEa*56)+20))
	if aGv == 0 {
		goto da
	}
	bEb = *(*int32)(unsafe.Add(a, uint32(d7)+64))
	aGw = aGv
	nI = 0
ape:
	bEc = *(*int32)(unsafe.Add(a, uint32(bEb+nI)))
	if bZ == bEc {
		bEd = *(*int32)(unsafe.Add(a, uint32(d7)+56))
		aGy = bEd + nI
		goto z3
	}
	aGx = aGw - 1
	if aGx != 0 {
		aGw = aGx
		nI = nI + 4
		goto ape
	}
	goto da
z4:
	aGB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bEf = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nJ = aGA
apf:
	aO = bEf + nJ*36
	DX = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if 0 <= DX {
		goto apg
	}
aph:
	DY = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if 0 <= DY {
		goto api
	}
apj:
	DZ = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if 0 <= DZ {
		goto apk
	}
apl:
	bEj = int32(*(*uint8)(unsafe.Add(a, uint32(aGB+nJ*28)+24)))
	if bEj == 137 {
		goto apm
	}
	aGI = nJ + 1
	bEm = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bEm) <= uint32(aGI) {
		goto bG
	}
	bEn = int32(*(*uint8)(unsafe.Add(a, uint32(aGB+aGI*28)+24)))
	if bEn != 137 {
		goto bG
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	if 0 <= D2 {
		goto apn
	}
apo:
	D3 = *(*int32)(unsafe.Add(a, uint32(aO)+48))
	if 0 <= D3 {
		goto app
	}
apq:
	aGL = *(*int32)(unsafe.Add(a, uint32(aO)+52))
	if aGL < 0 {
		goto bG
	}
	D4 = aGL
apr:
	aGM = l3 + int32(uint32(D4)>>3)&536870908
	bEq = *(*int32)(unsafe.Add(a, uint32(aGM)))
	*(*int32)(unsafe.Add(a, uint32(aGM))) = int32(int64(bEq) | int64(int32(1)<<(uint(D4)%32)))
bG:
	bEr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bZ != bEr {
		goto aps
	}
	aGO = 24
apt:
	aGP = *(*int32)(unsafe.Add(a, uint32(aGO+aO)))
	if 0 <= aGP {
		nJ = aGP
		goto apf
	}
	goto z5
apg:
	aGC = l3 + int32(uint32(DX)>>3)&536870908
	bEg = *(*int32)(unsafe.Add(a, uint32(aGC)))
	*(*int32)(unsafe.Add(a, uint32(aGC))) = int32(int64(bEg) | int64(int32(1)<<(uint(DX)%32)))
	goto aph
api:
	aGD = l3 + int32(uint32(DY)>>3)&536870908
	bEh = *(*int32)(unsafe.Add(a, uint32(aGD)))
	*(*int32)(unsafe.Add(a, uint32(aGD))) = int32(int64(bEh) | int64(int32(1)<<(uint(DY)%32)))
	goto apj
apk:
	aGE = l3 + int32(uint32(DZ)>>3)&536870908
	bEi = *(*int32)(unsafe.Add(a, uint32(aGE)))
	*(*int32)(unsafe.Add(a, uint32(aGE))) = int32(int64(bEi) | int64(int32(1)<<(uint(DZ)%32)))
	goto apl
apm:
	D0 = *(*int32)(unsafe.Add(a, uint32(aO-16)))
	if 0 <= D0 {
		goto apu
	}
apv:
	D1 = *(*int32)(unsafe.Add(a, uint32(aO-24)))
	if 0 <= D1 {
		goto apw
	}
apx:
	aGH = *(*int32)(unsafe.Add(a, uint32(aO-20)))
	if 0 <= aGH {
		D4 = aGH
		goto apr
	}
	goto bG
apu:
	aGF = l3 + int32(uint32(D0)>>3)&536870908
	bEk = *(*int32)(unsafe.Add(a, uint32(aGF)))
	*(*int32)(unsafe.Add(a, uint32(aGF))) = int32(int64(bEk) | int64(int32(1)<<(uint(D0)%32)))
	goto apv
apw:
	aGG = l3 + int32(uint32(D1)>>3)&536870908
	bEl = *(*int32)(unsafe.Add(a, uint32(aGG)))
	*(*int32)(unsafe.Add(a, uint32(aGG))) = int32(int64(bEl) | int64(int32(1)<<(uint(D1)%32)))
	goto apx
apn:
	aGJ = l3 + int32(uint32(D2)>>3)&536870908
	bEo = *(*int32)(unsafe.Add(a, uint32(aGJ)))
	*(*int32)(unsafe.Add(a, uint32(aGJ))) = int32(int64(bEo) | int64(int32(1)<<(uint(D2)%32)))
	goto apo
app:
	aGK = l3 + int32(uint32(D3)>>3)&536870908
	bEp = *(*int32)(unsafe.Add(a, uint32(aGK)))
	*(*int32)(unsafe.Add(a, uint32(aGK))) = int32(int64(bEp) | int64(int32(1)<<(uint(D3)%32)))
	goto apq
aps:
	bEs = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bEs == bZ {
		goto apy
	}
	aGN = 32
apz:
	aGO = aGN
	goto apt
apy:
	aGN = 28
	goto apz
zI:
	D5 = 553648126
	goto zJ
zK:
	iK = aGS | -520094722
	goto zL
zM:
	aGT = iK | -2147483648
	goto zN
zO:
	f9 = iK
	goto zP
zQ:
	aGW = d + b0*24
	aGX = *(*int32)(unsafe.Add(a, uint32(aGW)))
	bEv = int32(*(*uint8)(unsafe.Add(a, uint32(aGU)+28)))
	aGY = 2
	aGZ = int32(uint32(bEv)>>(uint(aGY)%32)) & 3
	if aGZ == aGY {
		goto apA
	}
	aG0 = -520093697
apB:
	if aGZ != 0 {
		goto apC
	}
	aG1 = 0
apD:
	if f9&-2147482624 != 0 {
		goto apE
	}
	nK = f9
apF:
	aG2 = nK | -2147483648
	aG3 = 1073741888
	if nK&aG3 == aG3 {
		goto apG
	}
	D6 = nK
apH:
	aG4 = 1073742080
	if D6&aG4 == aG4 {
		goto apI
	}
	aG5 = D6
apJ:
	aG6 = aG1 | aG5
	if aGX != aG6 {
		D7 = aG6
		aG9 = aGX
		aHa = aGW
		goto zR
	}
	b = c
	goto a
apA:
	aG0 = -1067384704
	goto apB
apC:
	aG1 = aG0
	goto apD
apE:
	nK = f9 | -1073741824
	goto apF
apG:
	D6 = aG2
	goto apH
apI:
	aG5 = aG2
	goto apJ
zS:
	Fn9384(m, l0, l2, b0)
	a = m.M
	bEw = m.ExcPending
	if bEw != 0 {
		goto b
	}
	goto c
zU:
	bEA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bEB = *(*int32)(unsafe.Add(a, uint32(d8)+48))
	aHf = *(*int32)(unsafe.Add(a, uint32(bEA+bEB*56)+20))
	if aHf == 0 {
		goto c9
	}
	bEC = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	aHg = aHf
	nL = 0
apK:
	bED = *(*int32)(unsafe.Add(a, uint32(bEC+nL)))
	if b0 == bED {
		bEE = *(*int32)(unsafe.Add(a, uint32(d8)+56))
		aHi = bEE + nL
		goto zV
	}
	aHh = aHg - 1
	if aHh != 0 {
		aHg = aHh
		nL = nL + 4
		goto apK
	}
	goto c9
zW:
	aHl = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bEG = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nM = aHk
apL:
	aP = bEG + nM*36
	D8 = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if 0 <= D8 {
		goto apM
	}
apN:
	D9 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if 0 <= D9 {
		goto apO
	}
apP:
	Ea = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if 0 <= Ea {
		goto apQ
	}
apR:
	bEK = int32(*(*uint8)(unsafe.Add(a, uint32(aHl+nM*28)+24)))
	if bEK == 137 {
		goto apS
	}
	aHs = nM + 1
	bEN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bEN) <= uint32(aHs) {
		goto bH
	}
	bEO = int32(*(*uint8)(unsafe.Add(a, uint32(aHl+aHs*28)+24)))
	if bEO != 137 {
		goto bH
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(aP)+56))
	if 0 <= Ed {
		goto apT
	}
apU:
	Ee = *(*int32)(unsafe.Add(a, uint32(aP)+48))
	if 0 <= Ee {
		goto apV
	}
apW:
	aHv = *(*int32)(unsafe.Add(a, uint32(aP)+52))
	if aHv < 0 {
		goto bH
	}
	Ef = aHv
apX:
	aHw = l3 + int32(uint32(Ef)>>3)&536870908
	bER = *(*int32)(unsafe.Add(a, uint32(aHw)))
	*(*int32)(unsafe.Add(a, uint32(aHw))) = int32(int64(bER) | int64(int32(1)<<(uint(Ef)%32)))
bH:
	bES = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b0 != bES {
		goto apY
	}
	aHy = 24
apZ:
	aHz = *(*int32)(unsafe.Add(a, uint32(aHy+aP)))
	if 0 <= aHz {
		nM = aHz
		goto apL
	}
	goto zX
apM:
	aHm = l3 + int32(uint32(D8)>>3)&536870908
	bEH = *(*int32)(unsafe.Add(a, uint32(aHm)))
	*(*int32)(unsafe.Add(a, uint32(aHm))) = int32(int64(bEH) | int64(int32(1)<<(uint(D8)%32)))
	goto apN
apO:
	aHn = l3 + int32(uint32(D9)>>3)&536870908
	bEI = *(*int32)(unsafe.Add(a, uint32(aHn)))
	*(*int32)(unsafe.Add(a, uint32(aHn))) = int32(int64(bEI) | int64(int32(1)<<(uint(D9)%32)))
	goto apP
apQ:
	aHo = l3 + int32(uint32(Ea)>>3)&536870908
	bEJ = *(*int32)(unsafe.Add(a, uint32(aHo)))
	*(*int32)(unsafe.Add(a, uint32(aHo))) = int32(int64(bEJ) | int64(int32(1)<<(uint(Ea)%32)))
	goto apR
apS:
	Eb = *(*int32)(unsafe.Add(a, uint32(aP-16)))
	if 0 <= Eb {
		goto ap0
	}
ap1:
	Ec = *(*int32)(unsafe.Add(a, uint32(aP-24)))
	if 0 <= Ec {
		goto ap2
	}
ap3:
	aHr = *(*int32)(unsafe.Add(a, uint32(aP-20)))
	if 0 <= aHr {
		Ef = aHr
		goto apX
	}
	goto bH
ap0:
	aHp = l3 + int32(uint32(Eb)>>3)&536870908
	bEL = *(*int32)(unsafe.Add(a, uint32(aHp)))
	*(*int32)(unsafe.Add(a, uint32(aHp))) = int32(int64(bEL) | int64(int32(1)<<(uint(Eb)%32)))
	goto ap1
ap2:
	aHq = l3 + int32(uint32(Ec)>>3)&536870908
	bEM = *(*int32)(unsafe.Add(a, uint32(aHq)))
	*(*int32)(unsafe.Add(a, uint32(aHq))) = int32(int64(bEM) | int64(int32(1)<<(uint(Ec)%32)))
	goto ap3
apT:
	aHt = l3 + int32(uint32(Ed)>>3)&536870908
	bEP = *(*int32)(unsafe.Add(a, uint32(aHt)))
	*(*int32)(unsafe.Add(a, uint32(aHt))) = int32(int64(bEP) | int64(int32(1)<<(uint(Ed)%32)))
	goto apU
apV:
	aHu = l3 + int32(uint32(Ee)>>3)&536870908
	bEQ = *(*int32)(unsafe.Add(a, uint32(aHu)))
	*(*int32)(unsafe.Add(a, uint32(aHu))) = int32(int64(bEQ) | int64(int32(1)<<(uint(Ee)%32)))
	goto apW
apY:
	bET = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if bET == b0 {
		goto ap4
	}
	aHx = 32
ap5:
	aHy = aHx
	goto apZ
ap4:
	aHx = 28
	goto ap5
zC:
	Fn9384(m, l0, l2, d9)
	a = m.M
	bEU = m.ExcPending
	if bEU != 0 {
		goto b
	}
	goto c
zE:
	bEY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bEZ = *(*int32)(unsafe.Add(a, uint32(ea)+48))
	aHG = *(*int32)(unsafe.Add(a, uint32(bEY+bEZ*56)+20))
	if aHG == 0 {
		goto c8
	}
	bE0 = *(*int32)(unsafe.Add(a, uint32(ea)+64))
	aHH = aHG
	nN = 0
ap6:
	bE1 = *(*int32)(unsafe.Add(a, uint32(bE0+nN)))
	if d9 == bE1 {
		bE2 = *(*int32)(unsafe.Add(a, uint32(ea)+56))
		aHJ = bE2 + nN
		goto zF
	}
	aHI = aHH - 1
	if aHI != 0 {
		aHH = aHI
		nN = nN + 4
		goto ap6
	}
	goto c8
zG:
	aHM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bE4 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nO = aHL
ap7:
	aQ = bE4 + nO*36
	Eg = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if 0 <= Eg {
		goto ap8
	}
ap9:
	Eh = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if 0 <= Eh {
		goto aqa
	}
aqb:
	Ei = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if 0 <= Ei {
		goto aqc
	}
aqd:
	bE8 = int32(*(*uint8)(unsafe.Add(a, uint32(aHM+nO*28)+24)))
	if bE8 == 137 {
		goto aqe
	}
	aHT = nO + 1
	bFb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bFb) <= uint32(aHT) {
		goto bI
	}
	bFc = int32(*(*uint8)(unsafe.Add(a, uint32(aHM+aHT*28)+24)))
	if bFc != 137 {
		goto bI
	}
	El = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	if 0 <= El {
		goto aqf
	}
aqg:
	Em = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	if 0 <= Em {
		goto aqh
	}
aqi:
	aHW = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	if aHW < 0 {
		goto bI
	}
	En = aHW
aqj:
	aHX = l3 + int32(uint32(En)>>3)&536870908
	bFf = *(*int32)(unsafe.Add(a, uint32(aHX)))
	*(*int32)(unsafe.Add(a, uint32(aHX))) = int32(int64(bFf) | int64(int32(1)<<(uint(En)%32)))
bI:
	bFg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if d9 != bFg {
		goto aqk
	}
	aHZ = 24
aql:
	aH0 = *(*int32)(unsafe.Add(a, uint32(aHZ+aQ)))
	if 0 <= aH0 {
		nO = aH0
		goto ap7
	}
	goto zH
ap8:
	aHN = l3 + int32(uint32(Eg)>>3)&536870908
	bE5 = *(*int32)(unsafe.Add(a, uint32(aHN)))
	*(*int32)(unsafe.Add(a, uint32(aHN))) = int32(int64(bE5) | int64(int32(1)<<(uint(Eg)%32)))
	goto ap9
aqa:
	aHO = l3 + int32(uint32(Eh)>>3)&536870908
	bE6 = *(*int32)(unsafe.Add(a, uint32(aHO)))
	*(*int32)(unsafe.Add(a, uint32(aHO))) = int32(int64(bE6) | int64(int32(1)<<(uint(Eh)%32)))
	goto aqb
aqc:
	aHP = l3 + int32(uint32(Ei)>>3)&536870908
	bE7 = *(*int32)(unsafe.Add(a, uint32(aHP)))
	*(*int32)(unsafe.Add(a, uint32(aHP))) = int32(int64(bE7) | int64(int32(1)<<(uint(Ei)%32)))
	goto aqd
aqe:
	Ej = *(*int32)(unsafe.Add(a, uint32(aQ-16)))
	if 0 <= Ej {
		goto aqm
	}
aqn:
	Ek = *(*int32)(unsafe.Add(a, uint32(aQ-24)))
	if 0 <= Ek {
		goto aqo
	}
aqp:
	aHS = *(*int32)(unsafe.Add(a, uint32(aQ-20)))
	if 0 <= aHS {
		En = aHS
		goto aqj
	}
	goto bI
aqm:
	aHQ = l3 + int32(uint32(Ej)>>3)&536870908
	bE9 = *(*int32)(unsafe.Add(a, uint32(aHQ)))
	*(*int32)(unsafe.Add(a, uint32(aHQ))) = int32(int64(bE9) | int64(int32(1)<<(uint(Ej)%32)))
	goto aqn
aqo:
	aHR = l3 + int32(uint32(Ek)>>3)&536870908
	bFa = *(*int32)(unsafe.Add(a, uint32(aHR)))
	*(*int32)(unsafe.Add(a, uint32(aHR))) = int32(int64(bFa) | int64(int32(1)<<(uint(Ek)%32)))
	goto aqp
aqf:
	aHU = l3 + int32(uint32(El)>>3)&536870908
	bFd = *(*int32)(unsafe.Add(a, uint32(aHU)))
	*(*int32)(unsafe.Add(a, uint32(aHU))) = int32(int64(bFd) | int64(int32(1)<<(uint(El)%32)))
	goto aqg
aqh:
	aHV = l3 + int32(uint32(Em)>>3)&536870908
	bFe = *(*int32)(unsafe.Add(a, uint32(aHV)))
	*(*int32)(unsafe.Add(a, uint32(aHV))) = int32(int64(bFe) | int64(int32(1)<<(uint(Em)%32)))
	goto aqi
aqk:
	bFh = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bFh == d9 {
		goto aqq
	}
	aHY = 32
aqr:
	aHZ = aHY
	goto aql
aqq:
	aHY = 28
	goto aqr
ze:
	Eo = f | -2147483648
	goto zf
zg:
	iL = aH1 | -520094722
	goto zh
zi:
	aH2 = iL | -2147483648
	goto zj
zk:
	ga = iL
	goto zl
zm:
	aH5 = d + b1*24
	aH6 = *(*int32)(unsafe.Add(a, uint32(aH5)))
	bFk = int32(*(*uint8)(unsafe.Add(a, uint32(aH3)+28)))
	aH7 = 2
	aH8 = int32(uint32(bFk)>>(uint(aH7)%32)) & 3
	if aH8 == aH7 {
		goto aqs
	}
	aH9 = -520093697
aqt:
	if aH8 != 0 {
		goto aqu
	}
	aIa = 0
aqv:
	if ga&-2147482624 != 0 {
		goto aqw
	}
	nP = ga
aqx:
	aIb = nP | -2147483648
	aIc = 1073741888
	if nP&aIc == aIc {
		goto aqy
	}
	Ep = nP
aqz:
	aId = 1073742080
	if Ep&aId == aId {
		goto aqA
	}
	aIe = Ep
aqB:
	aIf = aIa | aIe
	if aH6 != aIf {
		Eq = aIf
		aIi = aH6
		aIj = aH5
		goto zn
	}
	goto c4
aqs:
	aH9 = -1067384704
	goto aqt
aqu:
	aIa = aH9
	goto aqv
aqw:
	nP = ga | -1073741824
	goto aqx
aqy:
	Ep = aIb
	goto aqz
aqA:
	aIe = aIb
	goto aqB
zo:
	Fn9384(m, l0, l2, b1)
	a = m.M
	bFl = m.ExcPending
	if bFl != 0 {
		goto b
	}
	goto c
zq:
	bFp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bFq = *(*int32)(unsafe.Add(a, uint32(eb)+48))
	aIo = *(*int32)(unsafe.Add(a, uint32(bFp+bFq*56)+20))
	if aIo == 0 {
		goto c5
	}
	bFr = *(*int32)(unsafe.Add(a, uint32(eb)+64))
	aIp = aIo
	nQ = 0
aqC:
	bFs = *(*int32)(unsafe.Add(a, uint32(bFr+nQ)))
	if b1 == bFs {
		bFt = *(*int32)(unsafe.Add(a, uint32(eb)+56))
		aIr = bFt + nQ
		goto zr
	}
	aIq = aIp - 1
	if aIq != 0 {
		aIp = aIq
		nQ = nQ + 4
		goto aqC
	}
	goto c5
zs:
	aIu = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bFv = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nR = aIt
aqD:
	aR = bFv + nR*36
	Er = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if 0 <= Er {
		goto aqE
	}
aqF:
	Es = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if 0 <= Es {
		goto aqG
	}
aqH:
	Et = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if 0 <= Et {
		goto aqI
	}
aqJ:
	bFz = int32(*(*uint8)(unsafe.Add(a, uint32(aIu+nR*28)+24)))
	if bFz == 137 {
		goto aqK
	}
	aIB = nR + 1
	bFC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bFC) <= uint32(aIB) {
		goto bJ
	}
	bFD = int32(*(*uint8)(unsafe.Add(a, uint32(aIu+aIB*28)+24)))
	if bFD != 137 {
		goto bJ
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(aR)+56))
	if 0 <= Ew {
		goto aqL
	}
aqM:
	Ex = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	if 0 <= Ex {
		goto aqN
	}
aqO:
	aIE = *(*int32)(unsafe.Add(a, uint32(aR)+52))
	if aIE < 0 {
		goto bJ
	}
	Ey = aIE
aqP:
	aIF = l3 + int32(uint32(Ey)>>3)&536870908
	bFG = *(*int32)(unsafe.Add(a, uint32(aIF)))
	*(*int32)(unsafe.Add(a, uint32(aIF))) = int32(int64(bFG) | int64(int32(1)<<(uint(Ey)%32)))
bJ:
	bFH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b1 != bFH {
		goto aqQ
	}
	aIH = 24
aqR:
	aII = *(*int32)(unsafe.Add(a, uint32(aIH+aR)))
	if 0 <= aII {
		nR = aII
		goto aqD
	}
	goto c4
aqE:
	aIv = l3 + int32(uint32(Er)>>3)&536870908
	bFw = *(*int32)(unsafe.Add(a, uint32(aIv)))
	*(*int32)(unsafe.Add(a, uint32(aIv))) = int32(int64(bFw) | int64(int32(1)<<(uint(Er)%32)))
	goto aqF
aqG:
	aIw = l3 + int32(uint32(Es)>>3)&536870908
	bFx = *(*int32)(unsafe.Add(a, uint32(aIw)))
	*(*int32)(unsafe.Add(a, uint32(aIw))) = int32(int64(bFx) | int64(int32(1)<<(uint(Es)%32)))
	goto aqH
aqI:
	aIx = l3 + int32(uint32(Et)>>3)&536870908
	bFy = *(*int32)(unsafe.Add(a, uint32(aIx)))
	*(*int32)(unsafe.Add(a, uint32(aIx))) = int32(int64(bFy) | int64(int32(1)<<(uint(Et)%32)))
	goto aqJ
aqK:
	Eu = *(*int32)(unsafe.Add(a, uint32(aR-16)))
	if 0 <= Eu {
		goto aqS
	}
aqT:
	Ev = *(*int32)(unsafe.Add(a, uint32(aR-24)))
	if 0 <= Ev {
		goto aqU
	}
aqV:
	aIA = *(*int32)(unsafe.Add(a, uint32(aR-20)))
	if 0 <= aIA {
		Ey = aIA
		goto aqP
	}
	goto bJ
aqS:
	aIy = l3 + int32(uint32(Eu)>>3)&536870908
	bFA = *(*int32)(unsafe.Add(a, uint32(aIy)))
	*(*int32)(unsafe.Add(a, uint32(aIy))) = int32(int64(bFA) | int64(int32(1)<<(uint(Eu)%32)))
	goto aqT
aqU:
	aIz = l3 + int32(uint32(Ev)>>3)&536870908
	bFB = *(*int32)(unsafe.Add(a, uint32(aIz)))
	*(*int32)(unsafe.Add(a, uint32(aIz))) = int32(int64(bFB) | int64(int32(1)<<(uint(Ev)%32)))
	goto aqV
aqL:
	aIC = l3 + int32(uint32(Ew)>>3)&536870908
	bFE = *(*int32)(unsafe.Add(a, uint32(aIC)))
	*(*int32)(unsafe.Add(a, uint32(aIC))) = int32(int64(bFE) | int64(int32(1)<<(uint(Ew)%32)))
	goto aqM
aqN:
	aID = l3 + int32(uint32(Ex)>>3)&536870908
	bFF = *(*int32)(unsafe.Add(a, uint32(aID)))
	*(*int32)(unsafe.Add(a, uint32(aID))) = int32(int64(bFF) | int64(int32(1)<<(uint(Ex)%32)))
	goto aqO
aqQ:
	bFI = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bFI == b1 {
		goto aqW
	}
	aIG = 32
aqX:
	aIH = aIG
	goto aqR
aqW:
	aIG = 28
	goto aqX
fj:
	if EK < 0 {
		b = c
		goto a
	}
	nW = d + EK*24
	aJe = int32(*(*uint8)(unsafe.Add(a, uint32(nW)+4)))
	bGd = *(*int32)(unsafe.Add(a, uint32(nW)+20))
	if bGd|aJe&2 == 0 {
		b = c
		goto a
	}
	bGe = aJe & 253
	*(*uint8)(unsafe.Add(a, uint32(nW)+4)) = uint8(bGe)
	aJf = 0
	*(*int32)(unsafe.Add(a, uint32(nW)+20)) = aJf
	nX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bGf = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aJg = bGf + nX<<5
	aJh = *(*int32)(unsafe.Add(a, uint32(aJg)+20))
	if aJh == aJf {
		goto es
	}
	ed = aJh
aqY:
	aJi = *(*int32)(unsafe.Add(a, uint32(ed)+44))
	aJj = l3 + int32(uint32(aJi)>>3)&536870908
	bGg = *(*int32)(unsafe.Add(a, uint32(aJj)))
	*(*int32)(unsafe.Add(a, uint32(aJj))) = int32(int64(bGg) | int64(int32(1)<<(uint(aJi)%32)))
	bGh = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if bGh < 0 {
		goto aqZ
	}
	bGn = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	aJn = bGn
aq0:
	aJo = *(*int32)(unsafe.Add(a, uint32(aJn)))
	if aJo != 0 {
		ed = aJo
		goto aqY
	}
es:
	aJp = *(*int32)(unsafe.Add(a, uint32(aJg)+12))
	if 0 <= aJp {
		goto aq1
	}
aq2:
	b = c
	goto a
c6:
	bGc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	EK = bGc
	goto fj
zt:
	aIN = base.B2i32(nS == bFN)
	goto zu
zv:
	aIO = 2
	goto zw
zy:
	bFS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bFT = *(*int32)(unsafe.Add(a, uint32(ec)+48))
	aIT = *(*int32)(unsafe.Add(a, uint32(bFS+bFT*56)+20))
	if aIT == 0 {
		goto c7
	}
	bFU = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	aIU = aIT
	nU = 0
aq3:
	bFV = *(*int32)(unsafe.Add(a, uint32(bFU+nU)))
	if nT == bFV {
		bFW = *(*int32)(unsafe.Add(a, uint32(ec)+56))
		aIW = bFW + nU
		goto zz
	}
	aIV = aIU - 1
	if aIV != 0 {
		aIU = aIV
		nU = nU + 4
		goto aq3
	}
	goto c7
zA:
	aIZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bFY = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nV = aIY
aq4:
	aS = bFY + nV*36
	EC = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if 0 <= EC {
		goto aq5
	}
aq6:
	ED = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if 0 <= ED {
		goto aq7
	}
aq8:
	EE = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if 0 <= EE {
		goto aq9
	}
ara:
	bF2 = int32(*(*uint8)(unsafe.Add(a, uint32(aIZ+nV*28)+24)))
	if bF2 == 137 {
		goto arb
	}
	aI6 = nV + 1
	bF5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bF5) <= uint32(aI6) {
		goto bK
	}
	bF6 = int32(*(*uint8)(unsafe.Add(a, uint32(aIZ+aI6*28)+24)))
	if bF6 != 137 {
		goto bK
	}
	EH = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	if 0 <= EH {
		goto arc
	}
ard:
	EI = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	if 0 <= EI {
		goto are
	}
arf:
	aI9 = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	if aI9 < 0 {
		goto bK
	}
	EJ = aI9
arg:
	aJa = l3 + int32(uint32(EJ)>>3)&536870908
	bF9 = *(*int32)(unsafe.Add(a, uint32(aJa)))
	*(*int32)(unsafe.Add(a, uint32(aJa))) = int32(int64(bF9) | int64(int32(1)<<(uint(EJ)%32)))
bK:
	bGa = *(*int32)(unsafe.Add(a, uint32(aS)))
	if nT != bGa {
		goto arh
	}
	aJc = 24
ari:
	aJd = *(*int32)(unsafe.Add(a, uint32(aJc+aS)))
	if 0 <= aJd {
		nV = aJd
		goto aq4
	}
	goto zB
aq5:
	aI0 = l3 + int32(uint32(EC)>>3)&536870908
	bFZ = *(*int32)(unsafe.Add(a, uint32(aI0)))
	*(*int32)(unsafe.Add(a, uint32(aI0))) = int32(int64(bFZ) | int64(int32(1)<<(uint(EC)%32)))
	goto aq6
aq7:
	aI1 = l3 + int32(uint32(ED)>>3)&536870908
	bF0 = *(*int32)(unsafe.Add(a, uint32(aI1)))
	*(*int32)(unsafe.Add(a, uint32(aI1))) = int32(int64(bF0) | int64(int32(1)<<(uint(ED)%32)))
	goto aq8
aq9:
	aI2 = l3 + int32(uint32(EE)>>3)&536870908
	bF1 = *(*int32)(unsafe.Add(a, uint32(aI2)))
	*(*int32)(unsafe.Add(a, uint32(aI2))) = int32(int64(bF1) | int64(int32(1)<<(uint(EE)%32)))
	goto ara
arb:
	EF = *(*int32)(unsafe.Add(a, uint32(aS-16)))
	if 0 <= EF {
		goto arj
	}
ark:
	EG = *(*int32)(unsafe.Add(a, uint32(aS-24)))
	if 0 <= EG {
		goto arl
	}
arm:
	aI5 = *(*int32)(unsafe.Add(a, uint32(aS-20)))
	if 0 <= aI5 {
		EJ = aI5
		goto arg
	}
	goto bK
arj:
	aI3 = l3 + int32(uint32(EF)>>3)&536870908
	bF3 = *(*int32)(unsafe.Add(a, uint32(aI3)))
	*(*int32)(unsafe.Add(a, uint32(aI3))) = int32(int64(bF3) | int64(int32(1)<<(uint(EF)%32)))
	goto ark
arl:
	aI4 = l3 + int32(uint32(EG)>>3)&536870908
	bF4 = *(*int32)(unsafe.Add(a, uint32(aI4)))
	*(*int32)(unsafe.Add(a, uint32(aI4))) = int32(int64(bF4) | int64(int32(1)<<(uint(EG)%32)))
	goto arm
arc:
	aI7 = l3 + int32(uint32(EH)>>3)&536870908
	bF7 = *(*int32)(unsafe.Add(a, uint32(aI7)))
	*(*int32)(unsafe.Add(a, uint32(aI7))) = int32(int64(bF7) | int64(int32(1)<<(uint(EH)%32)))
	goto ard
are:
	aI8 = l3 + int32(uint32(EI)>>3)&536870908
	bF8 = *(*int32)(unsafe.Add(a, uint32(aI8)))
	*(*int32)(unsafe.Add(a, uint32(aI8))) = int32(int64(bF8) | int64(int32(1)<<(uint(EI)%32)))
	goto arf
arh:
	bGb = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bGb == nT {
		goto arn
	}
	aJb = 32
aro:
	aJc = aJb
	goto ari
arn:
	aJb = 28
	goto aro
aqZ:
	bGi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bGj = *(*int32)(unsafe.Add(a, uint32(ed)+48))
	aJk = *(*int32)(unsafe.Add(a, uint32(bGi+bGj*56)+20))
	if aJk == 0 {
		goto es
	}
	bGk = *(*int32)(unsafe.Add(a, uint32(ed)+64))
	aJl = aJk
	nY = 0
arp:
	bGl = *(*int32)(unsafe.Add(a, uint32(bGk+nY)))
	if nX == bGl {
		bGm = *(*int32)(unsafe.Add(a, uint32(ed)+56))
		aJn = bGm + nY
		goto aq0
	}
	aJm = aJl - 1
	if aJm != 0 {
		aJl = aJm
		nY = nY + 4
		goto arp
	}
	goto es
aq1:
	aJq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bGo = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	nZ = aJp
arq:
	aT = bGo + nZ*36
	EL = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if 0 <= EL {
		goto arr
	}
ars:
	EM = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if 0 <= EM {
		goto art
	}
aru:
	EN = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if 0 <= EN {
		goto arv
	}
arw:
	bGs = int32(*(*uint8)(unsafe.Add(a, uint32(aJq+nZ*28)+24)))
	if bGs == 137 {
		goto arx
	}
	aJx = nZ + 1
	bGv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bGv) <= uint32(aJx) {
		goto bL
	}
	bGw = int32(*(*uint8)(unsafe.Add(a, uint32(aJq+aJx*28)+24)))
	if bGw != 137 {
		goto bL
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if 0 <= EQ {
		goto ary
	}
arz:
	ER = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	if 0 <= ER {
		goto arA
	}
arB:
	aJA = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	if aJA < 0 {
		goto bL
	}
	ES = aJA
arC:
	aJB = l3 + int32(uint32(ES)>>3)&536870908
	bGz = *(*int32)(unsafe.Add(a, uint32(aJB)))
	*(*int32)(unsafe.Add(a, uint32(aJB))) = int32(int64(bGz) | int64(int32(1)<<(uint(ES)%32)))
bL:
	bGA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if nX != bGA {
		goto arD
	}
	aJD = 24
arE:
	aJE = *(*int32)(unsafe.Add(a, uint32(aJD+aT)))
	if 0 <= aJE {
		nZ = aJE
		goto arq
	}
	goto aq2
arr:
	aJr = l3 + int32(uint32(EL)>>3)&536870908
	bGp = *(*int32)(unsafe.Add(a, uint32(aJr)))
	*(*int32)(unsafe.Add(a, uint32(aJr))) = int32(int64(bGp) | int64(int32(1)<<(uint(EL)%32)))
	goto ars
art:
	aJs = l3 + int32(uint32(EM)>>3)&536870908
	bGq = *(*int32)(unsafe.Add(a, uint32(aJs)))
	*(*int32)(unsafe.Add(a, uint32(aJs))) = int32(int64(bGq) | int64(int32(1)<<(uint(EM)%32)))
	goto aru
arv:
	aJt = l3 + int32(uint32(EN)>>3)&536870908
	bGr = *(*int32)(unsafe.Add(a, uint32(aJt)))
	*(*int32)(unsafe.Add(a, uint32(aJt))) = int32(int64(bGr) | int64(int32(1)<<(uint(EN)%32)))
	goto arw
arx:
	EO = *(*int32)(unsafe.Add(a, uint32(aT-16)))
	if 0 <= EO {
		goto arF
	}
arG:
	EP = *(*int32)(unsafe.Add(a, uint32(aT-24)))
	if 0 <= EP {
		goto arH
	}
arI:
	aJw = *(*int32)(unsafe.Add(a, uint32(aT-20)))
	if 0 <= aJw {
		ES = aJw
		goto arC
	}
	goto bL
arF:
	aJu = l3 + int32(uint32(EO)>>3)&536870908
	bGt = *(*int32)(unsafe.Add(a, uint32(aJu)))
	*(*int32)(unsafe.Add(a, uint32(aJu))) = int32(int64(bGt) | int64(int32(1)<<(uint(EO)%32)))
	goto arG
arH:
	aJv = l3 + int32(uint32(EP)>>3)&536870908
	bGu = *(*int32)(unsafe.Add(a, uint32(aJv)))
	*(*int32)(unsafe.Add(a, uint32(aJv))) = int32(int64(bGu) | int64(int32(1)<<(uint(EP)%32)))
	goto arI
ary:
	aJy = l3 + int32(uint32(EQ)>>3)&536870908
	bGx = *(*int32)(unsafe.Add(a, uint32(aJy)))
	*(*int32)(unsafe.Add(a, uint32(aJy))) = int32(int64(bGx) | int64(int32(1)<<(uint(EQ)%32)))
	goto arz
arA:
	aJz = l3 + int32(uint32(ER)>>3)&536870908
	bGy = *(*int32)(unsafe.Add(a, uint32(aJz)))
	*(*int32)(unsafe.Add(a, uint32(aJz))) = int32(int64(bGy) | int64(int32(1)<<(uint(ER)%32)))
	goto arB
arD:
	bGB = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if bGB == nX {
		goto arJ
	}
	aJC = 32
arK:
	aJD = aJC
	goto arE
arJ:
	aJC = 28
	goto arK
yO:
	ET = j | 1024
	goto yR
yP:
	aJG = aJF
	goto yQ
yS:
	iN = aJH | -520094722
	goto yT
yU:
	aJI = iN | -2147483648
	goto yV
yW:
	gb = iN
	goto yX
yY:
	aJL = d + b2*24
	aJM = *(*int32)(unsafe.Add(a, uint32(aJL)))
	bGF = int32(*(*uint8)(unsafe.Add(a, uint32(aJJ)+28)))
	aJN = 2
	aJO = int32(uint32(bGF)>>(uint(aJN)%32)) & 3
	if aJO == aJN {
		goto arL
	}
	aJP = -520093697
arM:
	if aJO != 0 {
		goto arN
	}
	aJQ = 0
arO:
	if gb&-2147482624 != 0 {
		goto arP
	}
	n0 = gb
arQ:
	aJR = n0 | -2147483648
	aJS = 1073741888
	if n0&aJS == aJS {
		goto arR
	}
	EU = n0
arS:
	aJT = 1073742080
	if EU&aJT == aJT {
		goto arT
	}
	aJU = EU
arU:
	aJV = aJQ | aJU
	if aJM != aJV {
		EV = aJV
		aJY = aJM
		aJZ = aJL
		goto yZ
	}
	goto c0
arL:
	aJP = -1067384704
	goto arM
arN:
	aJQ = aJP
	goto arO
arP:
	n0 = gb | -1073741824
	goto arQ
arR:
	EU = aJR
	goto arS
arT:
	aJU = aJR
	goto arU
y0:
	Fn9384(m, l0, l2, b2)
	a = m.M
	bGG = m.ExcPending
	if bGG != 0 {
		goto b
	}
	goto c
y2:
	bGK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bGL = *(*int32)(unsafe.Add(a, uint32(ee)+48))
	aJ4 = *(*int32)(unsafe.Add(a, uint32(bGK+bGL*56)+20))
	if aJ4 == 0 {
		goto c1
	}
	bGM = *(*int32)(unsafe.Add(a, uint32(ee)+64))
	aJ5 = aJ4
	n1 = 0
arV:
	bGN = *(*int32)(unsafe.Add(a, uint32(bGM+n1)))
	if b2 == bGN {
		bGO = *(*int32)(unsafe.Add(a, uint32(ee)+56))
		aJ7 = bGO + n1
		goto y3
	}
	aJ6 = aJ5 - 1
	if aJ6 != 0 {
		aJ5 = aJ6
		n1 = n1 + 4
		goto arV
	}
	goto c1
y4:
	aKa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bGQ = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	n2 = aJ9
arW:
	aU = bGQ + n2*36
	EW = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if 0 <= EW {
		goto arX
	}
arY:
	EX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if 0 <= EX {
		goto arZ
	}
ar0:
	EY = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if 0 <= EY {
		goto ar1
	}
ar2:
	bGU = int32(*(*uint8)(unsafe.Add(a, uint32(aKa+n2*28)+24)))
	if bGU == 137 {
		goto ar3
	}
	aKh = n2 + 1
	bGX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bGX) <= uint32(aKh) {
		goto bM
	}
	bGY = int32(*(*uint8)(unsafe.Add(a, uint32(aKa+aKh*28)+24)))
	if bGY != 137 {
		goto bM
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if 0 <= E1 {
		goto ar4
	}
ar5:
	E2 = *(*int32)(unsafe.Add(a, uint32(aU)+48))
	if 0 <= E2 {
		goto ar6
	}
ar7:
	aKk = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	if aKk < 0 {
		goto bM
	}
	E3 = aKk
ar8:
	aKl = l3 + int32(uint32(E3)>>3)&536870908
	bG1 = *(*int32)(unsafe.Add(a, uint32(aKl)))
	*(*int32)(unsafe.Add(a, uint32(aKl))) = int32(int64(bG1) | int64(int32(1)<<(uint(E3)%32)))
bM:
	bG2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b2 != bG2 {
		goto ar9
	}
	aKn = 24
asa:
	aKo = *(*int32)(unsafe.Add(a, uint32(aKn+aU)))
	if 0 <= aKo {
		n2 = aKo
		goto arW
	}
	goto c0
arX:
	aKb = l3 + int32(uint32(EW)>>3)&536870908
	bGR = *(*int32)(unsafe.Add(a, uint32(aKb)))
	*(*int32)(unsafe.Add(a, uint32(aKb))) = int32(int64(bGR) | int64(int32(1)<<(uint(EW)%32)))
	goto arY
arZ:
	aKc = l3 + int32(uint32(EX)>>3)&536870908
	bGS = *(*int32)(unsafe.Add(a, uint32(aKc)))
	*(*int32)(unsafe.Add(a, uint32(aKc))) = int32(int64(bGS) | int64(int32(1)<<(uint(EX)%32)))
	goto ar0
ar1:
	aKd = l3 + int32(uint32(EY)>>3)&536870908
	bGT = *(*int32)(unsafe.Add(a, uint32(aKd)))
	*(*int32)(unsafe.Add(a, uint32(aKd))) = int32(int64(bGT) | int64(int32(1)<<(uint(EY)%32)))
	goto ar2
ar3:
	EZ = *(*int32)(unsafe.Add(a, uint32(aU-16)))
	if 0 <= EZ {
		goto asb
	}
asc:
	E0 = *(*int32)(unsafe.Add(a, uint32(aU-24)))
	if 0 <= E0 {
		goto asd
	}
ase:
	aKg = *(*int32)(unsafe.Add(a, uint32(aU-20)))
	if 0 <= aKg {
		E3 = aKg
		goto ar8
	}
	goto bM
asb:
	aKe = l3 + int32(uint32(EZ)>>3)&536870908
	bGV = *(*int32)(unsafe.Add(a, uint32(aKe)))
	*(*int32)(unsafe.Add(a, uint32(aKe))) = int32(int64(bGV) | int64(int32(1)<<(uint(EZ)%32)))
	goto asc
asd:
	aKf = l3 + int32(uint32(E0)>>3)&536870908
	bGW = *(*int32)(unsafe.Add(a, uint32(aKf)))
	*(*int32)(unsafe.Add(a, uint32(aKf))) = int32(int64(bGW) | int64(int32(1)<<(uint(E0)%32)))
	goto ase
ar4:
	aKi = l3 + int32(uint32(E1)>>3)&536870908
	bGZ = *(*int32)(unsafe.Add(a, uint32(aKi)))
	*(*int32)(unsafe.Add(a, uint32(aKi))) = int32(int64(bGZ) | int64(int32(1)<<(uint(E1)%32)))
	goto ar5
ar6:
	aKj = l3 + int32(uint32(E2)>>3)&536870908
	bG0 = *(*int32)(unsafe.Add(a, uint32(aKj)))
	*(*int32)(unsafe.Add(a, uint32(aKj))) = int32(int64(bG0) | int64(int32(1)<<(uint(E2)%32)))
	goto ar7
ar9:
	bG3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if bG3 == b2 {
		goto asf
	}
	aKm = 32
asg:
	aKn = aKm
	goto asa
asf:
	aKm = 28
	goto asg
fi:
	if Ff < 0 {
		b = c
		goto a
	}
	n7 = d + Ff*24
	aKU = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+4)))
	bHy = *(*int32)(unsafe.Add(a, uint32(n7)+20))
	if bHy|aKU&2 == 0 {
		b = c
		goto a
	}
	bHz = aKU & 253
	*(*uint8)(unsafe.Add(a, uint32(n7)+4)) = uint8(bHz)
	aKV = 0
	*(*int32)(unsafe.Add(a, uint32(n7)+20)) = aKV
	n8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bHA = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aKW = bHA + n8<<5
	aKX = *(*int32)(unsafe.Add(a, uint32(aKW)+20))
	if aKX == aKV {
		goto et
	}
	eg = aKX
ash:
	aKY = *(*int32)(unsafe.Add(a, uint32(eg)+44))
	aKZ = l3 + int32(uint32(aKY)>>3)&536870908
	bHB = *(*int32)(unsafe.Add(a, uint32(aKZ)))
	*(*int32)(unsafe.Add(a, uint32(aKZ))) = int32(int64(bHB) | int64(int32(1)<<(uint(aKY)%32)))
	bHC = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if bHC < 0 {
		goto asi
	}
	bHI = *(*int32)(unsafe.Add(a, uint32(eg)+56))
	aK3 = bHI
asj:
	aK4 = *(*int32)(unsafe.Add(a, uint32(aK3)))
	if aK4 != 0 {
		eg = aK4
		goto ash
	}
et:
	aK5 = *(*int32)(unsafe.Add(a, uint32(aKW)+12))
	if 0 <= aK5 {
		goto ask
	}
asl:
	b = c
	goto a
c2:
	bHx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Ff = bHx
	goto fi
y5:
	aKt = base.B2i32(n3 == bG8)
	goto y6
y7:
	aKu = 2
	goto y8
za:
	bHd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bHe = *(*int32)(unsafe.Add(a, uint32(ef)+48))
	aKz = *(*int32)(unsafe.Add(a, uint32(bHd+bHe*56)+20))
	if aKz == 0 {
		goto c3
	}
	bHf = *(*int32)(unsafe.Add(a, uint32(ef)+64))
	aKA = aKz
	n5 = 0
asm:
	bHg = *(*int32)(unsafe.Add(a, uint32(bHf+n5)))
	if n4 == bHg {
		bHh = *(*int32)(unsafe.Add(a, uint32(ef)+56))
		aKC = bHh + n5
		goto zb
	}
	aKB = aKA - 1
	if aKB != 0 {
		aKA = aKB
		n5 = n5 + 4
		goto asm
	}
	goto c3
zc:
	aKF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bHj = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	n6 = aKE
asn:
	aV = bHj + n6*36
	E7 = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if 0 <= E7 {
		goto aso
	}
asp:
	E8 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if 0 <= E8 {
		goto asq
	}
asr:
	E9 = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if 0 <= E9 {
		goto ass
	}
ast:
	bHn = int32(*(*uint8)(unsafe.Add(a, uint32(aKF+n6*28)+24)))
	if bHn == 137 {
		goto asu
	}
	aKM = n6 + 1
	bHq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bHq) <= uint32(aKM) {
		goto bN
	}
	bHr = int32(*(*uint8)(unsafe.Add(a, uint32(aKF+aKM*28)+24)))
	if bHr != 137 {
		goto bN
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(aV)+56))
	if 0 <= Fc {
		goto asv
	}
asw:
	Fd = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	if 0 <= Fd {
		goto asx
	}
asy:
	aKP = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	if aKP < 0 {
		goto bN
	}
	Fe = aKP
asz:
	aKQ = l3 + int32(uint32(Fe)>>3)&536870908
	bHu = *(*int32)(unsafe.Add(a, uint32(aKQ)))
	*(*int32)(unsafe.Add(a, uint32(aKQ))) = int32(int64(bHu) | int64(int32(1)<<(uint(Fe)%32)))
bN:
	bHv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if n4 != bHv {
		goto asA
	}
	aKS = 24
asB:
	aKT = *(*int32)(unsafe.Add(a, uint32(aKS+aV)))
	if 0 <= aKT {
		n6 = aKT
		goto asn
	}
	goto zd
aso:
	aKG = l3 + int32(uint32(E7)>>3)&536870908
	bHk = *(*int32)(unsafe.Add(a, uint32(aKG)))
	*(*int32)(unsafe.Add(a, uint32(aKG))) = int32(int64(bHk) | int64(int32(1)<<(uint(E7)%32)))
	goto asp
asq:
	aKH = l3 + int32(uint32(E8)>>3)&536870908
	bHl = *(*int32)(unsafe.Add(a, uint32(aKH)))
	*(*int32)(unsafe.Add(a, uint32(aKH))) = int32(int64(bHl) | int64(int32(1)<<(uint(E8)%32)))
	goto asr
ass:
	aKI = l3 + int32(uint32(E9)>>3)&536870908
	bHm = *(*int32)(unsafe.Add(a, uint32(aKI)))
	*(*int32)(unsafe.Add(a, uint32(aKI))) = int32(int64(bHm) | int64(int32(1)<<(uint(E9)%32)))
	goto ast
asu:
	Fa = *(*int32)(unsafe.Add(a, uint32(aV-16)))
	if 0 <= Fa {
		goto asC
	}
asD:
	Fb = *(*int32)(unsafe.Add(a, uint32(aV-24)))
	if 0 <= Fb {
		goto asE
	}
asF:
	aKL = *(*int32)(unsafe.Add(a, uint32(aV-20)))
	if 0 <= aKL {
		Fe = aKL
		goto asz
	}
	goto bN
asC:
	aKJ = l3 + int32(uint32(Fa)>>3)&536870908
	bHo = *(*int32)(unsafe.Add(a, uint32(aKJ)))
	*(*int32)(unsafe.Add(a, uint32(aKJ))) = int32(int64(bHo) | int64(int32(1)<<(uint(Fa)%32)))
	goto asD
asE:
	aKK = l3 + int32(uint32(Fb)>>3)&536870908
	bHp = *(*int32)(unsafe.Add(a, uint32(aKK)))
	*(*int32)(unsafe.Add(a, uint32(aKK))) = int32(int64(bHp) | int64(int32(1)<<(uint(Fb)%32)))
	goto asF
asv:
	aKN = l3 + int32(uint32(Fc)>>3)&536870908
	bHs = *(*int32)(unsafe.Add(a, uint32(aKN)))
	*(*int32)(unsafe.Add(a, uint32(aKN))) = int32(int64(bHs) | int64(int32(1)<<(uint(Fc)%32)))
	goto asw
asx:
	aKO = l3 + int32(uint32(Fd)>>3)&536870908
	bHt = *(*int32)(unsafe.Add(a, uint32(aKO)))
	*(*int32)(unsafe.Add(a, uint32(aKO))) = int32(int64(bHt) | int64(int32(1)<<(uint(Fd)%32)))
	goto asy
asA:
	bHw = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if bHw == n4 {
		goto asG
	}
	aKR = 32
asH:
	aKS = aKR
	goto asB
asG:
	aKR = 28
	goto asH
asi:
	bHD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bHE = *(*int32)(unsafe.Add(a, uint32(eg)+48))
	aK0 = *(*int32)(unsafe.Add(a, uint32(bHD+bHE*56)+20))
	if aK0 == 0 {
		goto et
	}
	bHF = *(*int32)(unsafe.Add(a, uint32(eg)+64))
	aK1 = aK0
	n9 = 0
asI:
	bHG = *(*int32)(unsafe.Add(a, uint32(bHF+n9)))
	if n8 == bHG {
		bHH = *(*int32)(unsafe.Add(a, uint32(eg)+56))
		aK3 = bHH + n9
		goto asj
	}
	aK2 = aK1 - 1
	if aK2 != 0 {
		aK1 = aK2
		n9 = n9 + 4
		goto asI
	}
	goto et
ask:
	aK6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bHJ = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	oa = aK5
asJ:
	aW = bHJ + oa*36
	Fg = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if 0 <= Fg {
		goto asK
	}
asL:
	Fh = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if 0 <= Fh {
		goto asM
	}
asN:
	Fi = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if 0 <= Fi {
		goto asO
	}
asP:
	bHN = int32(*(*uint8)(unsafe.Add(a, uint32(aK6+oa*28)+24)))
	if bHN == 137 {
		goto asQ
	}
	aLd = oa + 1
	bHQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bHQ) <= uint32(aLd) {
		goto bO
	}
	bHR = int32(*(*uint8)(unsafe.Add(a, uint32(aK6+aLd*28)+24)))
	if bHR != 137 {
		goto bO
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	if 0 <= Fl {
		goto asR
	}
asS:
	Fm = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	if 0 <= Fm {
		goto asT
	}
asU:
	aLg = *(*int32)(unsafe.Add(a, uint32(aW)+52))
	if aLg < 0 {
		goto bO
	}
	Fn = aLg
asV:
	aLh = l3 + int32(uint32(Fn)>>3)&536870908
	bHU = *(*int32)(unsafe.Add(a, uint32(aLh)))
	*(*int32)(unsafe.Add(a, uint32(aLh))) = int32(int64(bHU) | int64(int32(1)<<(uint(Fn)%32)))
bO:
	bHV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if n8 != bHV {
		goto asW
	}
	aLj = 24
asX:
	aLk = *(*int32)(unsafe.Add(a, uint32(aLj+aW)))
	if 0 <= aLk {
		oa = aLk
		goto asJ
	}
	goto asl
asK:
	aK7 = l3 + int32(uint32(Fg)>>3)&536870908
	bHK = *(*int32)(unsafe.Add(a, uint32(aK7)))
	*(*int32)(unsafe.Add(a, uint32(aK7))) = int32(int64(bHK) | int64(int32(1)<<(uint(Fg)%32)))
	goto asL
asM:
	aK8 = l3 + int32(uint32(Fh)>>3)&536870908
	bHL = *(*int32)(unsafe.Add(a, uint32(aK8)))
	*(*int32)(unsafe.Add(a, uint32(aK8))) = int32(int64(bHL) | int64(int32(1)<<(uint(Fh)%32)))
	goto asN
asO:
	aK9 = l3 + int32(uint32(Fi)>>3)&536870908
	bHM = *(*int32)(unsafe.Add(a, uint32(aK9)))
	*(*int32)(unsafe.Add(a, uint32(aK9))) = int32(int64(bHM) | int64(int32(1)<<(uint(Fi)%32)))
	goto asP
asQ:
	Fj = *(*int32)(unsafe.Add(a, uint32(aW-16)))
	if 0 <= Fj {
		goto asY
	}
asZ:
	Fk = *(*int32)(unsafe.Add(a, uint32(aW-24)))
	if 0 <= Fk {
		goto as0
	}
as1:
	aLc = *(*int32)(unsafe.Add(a, uint32(aW-20)))
	if 0 <= aLc {
		Fn = aLc
		goto asV
	}
	goto bO
asY:
	aLa = l3 + int32(uint32(Fj)>>3)&536870908
	bHO = *(*int32)(unsafe.Add(a, uint32(aLa)))
	*(*int32)(unsafe.Add(a, uint32(aLa))) = int32(int64(bHO) | int64(int32(1)<<(uint(Fj)%32)))
	goto asZ
as0:
	aLb = l3 + int32(uint32(Fk)>>3)&536870908
	bHP = *(*int32)(unsafe.Add(a, uint32(aLb)))
	*(*int32)(unsafe.Add(a, uint32(aLb))) = int32(int64(bHP) | int64(int32(1)<<(uint(Fk)%32)))
	goto as1
asR:
	aLe = l3 + int32(uint32(Fl)>>3)&536870908
	bHS = *(*int32)(unsafe.Add(a, uint32(aLe)))
	*(*int32)(unsafe.Add(a, uint32(aLe))) = int32(int64(bHS) | int64(int32(1)<<(uint(Fl)%32)))
	goto asS
asT:
	aLf = l3 + int32(uint32(Fm)>>3)&536870908
	bHT = *(*int32)(unsafe.Add(a, uint32(aLf)))
	*(*int32)(unsafe.Add(a, uint32(aLf))) = int32(int64(bHT) | int64(int32(1)<<(uint(Fm)%32)))
	goto asU
asW:
	bHW = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if bHW == n8 {
		goto as2
	}
	aLi = 32
as3:
	aLj = aLi
	goto asX
as2:
	aLi = 28
	goto as3
yg:
	Fo = f | 1024
	goto yj
yh:
	aLm = aLl
	goto yi
yk:
	iP = aLn | -520094722
	goto yl
ym:
	aLo = iP | -2147483648
	goto yn
yo:
	gc = iP
	goto yp
yq:
	aLr = d + b3*24
	aLs = *(*int32)(unsafe.Add(a, uint32(aLr)))
	bH0 = int32(*(*uint8)(unsafe.Add(a, uint32(aLp)+28)))
	aLt = 2
	aLu = int32(uint32(bH0)>>(uint(aLt)%32)) & 3
	if aLu == aLt {
		goto as4
	}
	aLv = -520093697
as5:
	if aLu != 0 {
		goto as6
	}
	aLw = 0
as7:
	if gc&-2147482624 != 0 {
		goto as8
	}
	ob = gc
as9:
	aLx = ob | -2147483648
	aLy = 1073741888
	if ob&aLy == aLy {
		goto ata
	}
	Fp = ob
atb:
	aLz = 1073742080
	if Fp&aLz == aLz {
		goto atc
	}
	aLA = Fp
atd:
	aLB = aLw | aLA
	if aLs != aLB {
		Fq = aLB
		aLE = aLs
		aLF = aLr
		goto yr
	}
	goto cV
as4:
	aLv = -1067384704
	goto as5
as6:
	aLw = aLv
	goto as7
as8:
	ob = gc | -1073741824
	goto as9
ata:
	Fp = aLx
	goto atb
atc:
	aLA = aLx
	goto atd
ys:
	Fn9384(m, l0, l2, b3)
	a = m.M
	bH1 = m.ExcPending
	if bH1 != 0 {
		goto b
	}
	goto c
yu:
	bH5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bH6 = *(*int32)(unsafe.Add(a, uint32(eh)+48))
	aLK = *(*int32)(unsafe.Add(a, uint32(bH5+bH6*56)+20))
	if aLK == 0 {
		goto cW
	}
	bH7 = *(*int32)(unsafe.Add(a, uint32(eh)+64))
	aLL = aLK
	oc = 0
ate:
	bH8 = *(*int32)(unsafe.Add(a, uint32(bH7+oc)))
	if b3 == bH8 {
		bH9 = *(*int32)(unsafe.Add(a, uint32(eh)+56))
		aLN = bH9 + oc
		goto yv
	}
	aLM = aLL - 1
	if aLM != 0 {
		aLL = aLM
		oc = oc + 4
		goto ate
	}
	goto cW
yw:
	aLQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bIb = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	od = aLP
atf:
	aX = bIb + od*36
	Fr = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if 0 <= Fr {
		goto atg
	}
ath:
	Fs = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if 0 <= Fs {
		goto ati
	}
atj:
	Ft = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if 0 <= Ft {
		goto atk
	}
atl:
	bIf = int32(*(*uint8)(unsafe.Add(a, uint32(aLQ+od*28)+24)))
	if bIf == 137 {
		goto atm
	}
	aLX = od + 1
	bIi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bIi) <= uint32(aLX) {
		goto bP
	}
	bIj = int32(*(*uint8)(unsafe.Add(a, uint32(aLQ+aLX*28)+24)))
	if bIj != 137 {
		goto bP
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	if 0 <= Fw {
		goto atn
	}
ato:
	Fx = *(*int32)(unsafe.Add(a, uint32(aX)+48))
	if 0 <= Fx {
		goto atp
	}
atq:
	aL0 = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	if aL0 < 0 {
		goto bP
	}
	Fy = aL0
atr:
	aL1 = l3 + int32(uint32(Fy)>>3)&536870908
	bIm = *(*int32)(unsafe.Add(a, uint32(aL1)))
	*(*int32)(unsafe.Add(a, uint32(aL1))) = int32(int64(bIm) | int64(int32(1)<<(uint(Fy)%32)))
bP:
	bIn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if b3 != bIn {
		goto ats
	}
	aL3 = 24
att:
	aL4 = *(*int32)(unsafe.Add(a, uint32(aL3+aX)))
	if 0 <= aL4 {
		od = aL4
		goto atf
	}
	goto cV
atg:
	aLR = l3 + int32(uint32(Fr)>>3)&536870908
	bIc = *(*int32)(unsafe.Add(a, uint32(aLR)))
	*(*int32)(unsafe.Add(a, uint32(aLR))) = int32(int64(bIc) | int64(int32(1)<<(uint(Fr)%32)))
	goto ath
ati:
	aLS = l3 + int32(uint32(Fs)>>3)&536870908
	bId = *(*int32)(unsafe.Add(a, uint32(aLS)))
	*(*int32)(unsafe.Add(a, uint32(aLS))) = int32(int64(bId) | int64(int32(1)<<(uint(Fs)%32)))
	goto atj
atk:
	aLT = l3 + int32(uint32(Ft)>>3)&536870908
	bIe = *(*int32)(unsafe.Add(a, uint32(aLT)))
	*(*int32)(unsafe.Add(a, uint32(aLT))) = int32(int64(bIe) | int64(int32(1)<<(uint(Ft)%32)))
	goto atl
atm:
	Fu = *(*int32)(unsafe.Add(a, uint32(aX-16)))
	if 0 <= Fu {
		goto atu
	}
atv:
	Fv = *(*int32)(unsafe.Add(a, uint32(aX-24)))
	if 0 <= Fv {
		goto atw
	}
atx:
	aLW = *(*int32)(unsafe.Add(a, uint32(aX-20)))
	if 0 <= aLW {
		Fy = aLW
		goto atr
	}
	goto bP
atu:
	aLU = l3 + int32(uint32(Fu)>>3)&536870908
	bIg = *(*int32)(unsafe.Add(a, uint32(aLU)))
	*(*int32)(unsafe.Add(a, uint32(aLU))) = int32(int64(bIg) | int64(int32(1)<<(uint(Fu)%32)))
	goto atv
atw:
	aLV = l3 + int32(uint32(Fv)>>3)&536870908
	bIh = *(*int32)(unsafe.Add(a, uint32(aLV)))
	*(*int32)(unsafe.Add(a, uint32(aLV))) = int32(int64(bIh) | int64(int32(1)<<(uint(Fv)%32)))
	goto atx
atn:
	aLY = l3 + int32(uint32(Fw)>>3)&536870908
	bIk = *(*int32)(unsafe.Add(a, uint32(aLY)))
	*(*int32)(unsafe.Add(a, uint32(aLY))) = int32(int64(bIk) | int64(int32(1)<<(uint(Fw)%32)))
	goto ato
atp:
	aLZ = l3 + int32(uint32(Fx)>>3)&536870908
	bIl = *(*int32)(unsafe.Add(a, uint32(aLZ)))
	*(*int32)(unsafe.Add(a, uint32(aLZ))) = int32(int64(bIl) | int64(int32(1)<<(uint(Fx)%32)))
	goto atq
ats:
	bIo = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bIo == b3 {
		goto aty
	}
	aL2 = 32
atz:
	aL3 = aL2
	goto att
aty:
	aL2 = 28
	goto atz
fh:
	if FC < 0 {
		goto z
	}
	of = d + FC*24
	aMb = int32(*(*uint8)(unsafe.Add(a, uint32(of)+4)))
	bIw = *(*int32)(unsafe.Add(a, uint32(of)+20))
	if bIw|aMb&2 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(of)+20)) = 0
	bIx = aMb & 253
	*(*uint8)(unsafe.Add(a, uint32(of)+4)) = uint8(bIx)
	goto yB
cX:
	bIv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	FC = bIv
	goto fh
yx:
	aL9 = base.B2i32(oe == bIt)
	goto yy
yz:
	aMa = 2
	goto yA
yD:
	bIB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bIC = *(*int32)(unsafe.Add(a, uint32(ei)+48))
	aMg = *(*int32)(unsafe.Add(a, uint32(bIB+bIC*56)+20))
	if aMg == 0 {
		goto cY
	}
	bID = *(*int32)(unsafe.Add(a, uint32(ei)+64))
	aMh = aMg
	oh = 0
atA:
	bIE = *(*int32)(unsafe.Add(a, uint32(bID+oh)))
	if og == bIE {
		bIF = *(*int32)(unsafe.Add(a, uint32(ei)+56))
		aMj = bIF + oh
		goto yE
	}
	aMi = aMh - 1
	if aMi != 0 {
		aMh = aMi
		oh = oh + 4
		goto atA
	}
	goto cY
yF:
	aMm = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bIH = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	oi = aMl
atB:
	aY = bIH + oi*36
	FD = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if 0 <= FD {
		goto atC
	}
atD:
	FE = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if 0 <= FE {
		goto atE
	}
atF:
	FF = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if 0 <= FF {
		goto atG
	}
atH:
	bIL = int32(*(*uint8)(unsafe.Add(a, uint32(aMm+oi*28)+24)))
	if bIL == 137 {
		goto atI
	}
	aMt = oi + 1
	bIO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bIO) <= uint32(aMt) {
		goto bQ
	}
	bIP = int32(*(*uint8)(unsafe.Add(a, uint32(aMm+aMt*28)+24)))
	if bIP != 137 {
		goto bQ
	}
	FI = *(*int32)(unsafe.Add(a, uint32(aY)+56))
	if 0 <= FI {
		goto atJ
	}
atK:
	FJ = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	if 0 <= FJ {
		goto atL
	}
atM:
	aMw = *(*int32)(unsafe.Add(a, uint32(aY)+52))
	if aMw < 0 {
		goto bQ
	}
	FK = aMw
atN:
	aMx = l3 + int32(uint32(FK)>>3)&536870908
	bIS = *(*int32)(unsafe.Add(a, uint32(aMx)))
	*(*int32)(unsafe.Add(a, uint32(aMx))) = int32(int64(bIS) | int64(int32(1)<<(uint(FK)%32)))
bQ:
	bIT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if og != bIT {
		goto atO
	}
	aMz = 24
atP:
	aMA = *(*int32)(unsafe.Add(a, uint32(aMz+aY)))
	if 0 <= aMA {
		oi = aMA
		goto atB
	}
	goto z
atC:
	aMn = l3 + int32(uint32(FD)>>3)&536870908
	bII = *(*int32)(unsafe.Add(a, uint32(aMn)))
	*(*int32)(unsafe.Add(a, uint32(aMn))) = int32(int64(bII) | int64(int32(1)<<(uint(FD)%32)))
	goto atD
atE:
	aMo = l3 + int32(uint32(FE)>>3)&536870908
	bIJ = *(*int32)(unsafe.Add(a, uint32(aMo)))
	*(*int32)(unsafe.Add(a, uint32(aMo))) = int32(int64(bIJ) | int64(int32(1)<<(uint(FE)%32)))
	goto atF
atG:
	aMp = l3 + int32(uint32(FF)>>3)&536870908
	bIK = *(*int32)(unsafe.Add(a, uint32(aMp)))
	*(*int32)(unsafe.Add(a, uint32(aMp))) = int32(int64(bIK) | int64(int32(1)<<(uint(FF)%32)))
	goto atH
atI:
	FG = *(*int32)(unsafe.Add(a, uint32(aY-16)))
	if 0 <= FG {
		goto atQ
	}
atR:
	FH = *(*int32)(unsafe.Add(a, uint32(aY-24)))
	if 0 <= FH {
		goto atS
	}
atT:
	aMs = *(*int32)(unsafe.Add(a, uint32(aY-20)))
	if 0 <= aMs {
		FK = aMs
		goto atN
	}
	goto bQ
atQ:
	aMq = l3 + int32(uint32(FG)>>3)&536870908
	bIM = *(*int32)(unsafe.Add(a, uint32(aMq)))
	*(*int32)(unsafe.Add(a, uint32(aMq))) = int32(int64(bIM) | int64(int32(1)<<(uint(FG)%32)))
	goto atR
atS:
	aMr = l3 + int32(uint32(FH)>>3)&536870908
	bIN = *(*int32)(unsafe.Add(a, uint32(aMr)))
	*(*int32)(unsafe.Add(a, uint32(aMr))) = int32(int64(bIN) | int64(int32(1)<<(uint(FH)%32)))
	goto atT
atJ:
	aMu = l3 + int32(uint32(FI)>>3)&536870908
	bIQ = *(*int32)(unsafe.Add(a, uint32(aMu)))
	*(*int32)(unsafe.Add(a, uint32(aMu))) = int32(int64(bIQ) | int64(int32(1)<<(uint(FI)%32)))
	goto atK
atL:
	aMv = l3 + int32(uint32(FJ)>>3)&536870908
	bIR = *(*int32)(unsafe.Add(a, uint32(aMv)))
	*(*int32)(unsafe.Add(a, uint32(aMv))) = int32(int64(bIR) | int64(int32(1)<<(uint(FJ)%32)))
	goto atM
atO:
	bIU = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if bIU == og {
		goto atU
	}
	aMy = 32
atV:
	aMz = aMy
	goto atP
atU:
	aMy = 28
	goto atV
yG:
	aMC = d + b4*24
	aMD = *(*int32)(unsafe.Add(a, uint32(aMC)))
	bIX = int32(*(*uint8)(unsafe.Add(a, uint32(aMB)+28)))
	if bIX&4 != 0 {
		goto atW
	}
	FL = -520094722
atX:
	if aMD != FL {
		FM = FL
		aMH = aMC
		aMI = aMD
		goto yH
	}
	b = c
	goto a
atW:
	FL = -520093697
	goto atX
yI:
	Fn9384(m, l0, l2, b4)
	a = m.M
	bIY = m.ExcPending
	if bIY != 0 {
		goto b
	}
	goto c
yK:
	bI2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bI3 = *(*int32)(unsafe.Add(a, uint32(ej)+48))
	aMN = *(*int32)(unsafe.Add(a, uint32(bI2+bI3*56)+20))
	if aMN == 0 {
		goto cZ
	}
	bI4 = *(*int32)(unsafe.Add(a, uint32(ej)+64))
	aMO = aMN
	oj = 0
atY:
	bI5 = *(*int32)(unsafe.Add(a, uint32(bI4+oj)))
	if b4 == bI5 {
		bI6 = *(*int32)(unsafe.Add(a, uint32(ej)+56))
		aMQ = bI6 + oj
		goto yL
	}
	aMP = aMO - 1
	if aMP != 0 {
		aMO = aMP
		oj = oj + 4
		goto atY
	}
	goto cZ
yM:
	aMT = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bI8 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ok = aMS
atZ:
	aZ = bI8 + ok*36
	FN = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if 0 <= FN {
		goto at0
	}
at1:
	FO = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if 0 <= FO {
		goto at2
	}
at3:
	FP = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if 0 <= FP {
		goto at4
	}
at5:
	bJc = int32(*(*uint8)(unsafe.Add(a, uint32(aMT+ok*28)+24)))
	if bJc == 137 {
		goto at6
	}
	aM0 = ok + 1
	bJf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bJf) <= uint32(aM0) {
		goto bR
	}
	bJg = int32(*(*uint8)(unsafe.Add(a, uint32(aMT+aM0*28)+24)))
	if bJg != 137 {
		goto bR
	}
	FS = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if 0 <= FS {
		goto at7
	}
at8:
	FT = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	if 0 <= FT {
		goto at9
	}
aua:
	aM3 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	if aM3 < 0 {
		goto bR
	}
	FU = aM3
aub:
	aM4 = l3 + int32(uint32(FU)>>3)&536870908
	bJj = *(*int32)(unsafe.Add(a, uint32(aM4)))
	*(*int32)(unsafe.Add(a, uint32(aM4))) = int32(int64(bJj) | int64(int32(1)<<(uint(FU)%32)))
bR:
	bJk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if b4 != bJk {
		goto auc
	}
	aM6 = 24
aud:
	aM7 = *(*int32)(unsafe.Add(a, uint32(aM6+aZ)))
	if 0 <= aM7 {
		ok = aM7
		goto atZ
	}
	goto yN
at0:
	aMU = l3 + int32(uint32(FN)>>3)&536870908
	bI9 = *(*int32)(unsafe.Add(a, uint32(aMU)))
	*(*int32)(unsafe.Add(a, uint32(aMU))) = int32(int64(bI9) | int64(int32(1)<<(uint(FN)%32)))
	goto at1
at2:
	aMV = l3 + int32(uint32(FO)>>3)&536870908
	bJa = *(*int32)(unsafe.Add(a, uint32(aMV)))
	*(*int32)(unsafe.Add(a, uint32(aMV))) = int32(int64(bJa) | int64(int32(1)<<(uint(FO)%32)))
	goto at3
at4:
	aMW = l3 + int32(uint32(FP)>>3)&536870908
	bJb = *(*int32)(unsafe.Add(a, uint32(aMW)))
	*(*int32)(unsafe.Add(a, uint32(aMW))) = int32(int64(bJb) | int64(int32(1)<<(uint(FP)%32)))
	goto at5
at6:
	FQ = *(*int32)(unsafe.Add(a, uint32(aZ-16)))
	if 0 <= FQ {
		goto aue
	}
auf:
	FR = *(*int32)(unsafe.Add(a, uint32(aZ-24)))
	if 0 <= FR {
		goto aug
	}
auh:
	aMZ = *(*int32)(unsafe.Add(a, uint32(aZ-20)))
	if 0 <= aMZ {
		FU = aMZ
		goto aub
	}
	goto bR
aue:
	aMX = l3 + int32(uint32(FQ)>>3)&536870908
	bJd = *(*int32)(unsafe.Add(a, uint32(aMX)))
	*(*int32)(unsafe.Add(a, uint32(aMX))) = int32(int64(bJd) | int64(int32(1)<<(uint(FQ)%32)))
	goto auf
aug:
	aMY = l3 + int32(uint32(FR)>>3)&536870908
	bJe = *(*int32)(unsafe.Add(a, uint32(aMY)))
	*(*int32)(unsafe.Add(a, uint32(aMY))) = int32(int64(bJe) | int64(int32(1)<<(uint(FR)%32)))
	goto auh
at7:
	aM1 = l3 + int32(uint32(FS)>>3)&536870908
	bJh = *(*int32)(unsafe.Add(a, uint32(aM1)))
	*(*int32)(unsafe.Add(a, uint32(aM1))) = int32(int64(bJh) | int64(int32(1)<<(uint(FS)%32)))
	goto at8
at9:
	aM2 = l3 + int32(uint32(FT)>>3)&536870908
	bJi = *(*int32)(unsafe.Add(a, uint32(aM2)))
	*(*int32)(unsafe.Add(a, uint32(aM2))) = int32(int64(bJi) | int64(int32(1)<<(uint(FT)%32)))
	goto aua
auc:
	bJl = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if bJl == b4 {
		goto aui
	}
	aM5 = 32
auj:
	aM6 = aM5
	goto aud
aui:
	aM5 = 28
	goto auj
x8:
	aM9 = d + b5*24
	aNa = *(*int32)(unsafe.Add(a, uint32(aM9)))
	bJo = int32(*(*uint8)(unsafe.Add(a, uint32(aM8)+28)))
	aNb = FV | int32(uint32(bJo)>>2)
	if aNa != aNb {
		FW = aNb
		aNe = aNa
		aNf = aM9
		goto x9
	}
	b = c
	goto a
ya:
	Fn9384(m, l0, l2, b5)
	a = m.M
	bJp = m.ExcPending
	if bJp != 0 {
		goto b
	}
	goto c
yc:
	bJt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bJu = *(*int32)(unsafe.Add(a, uint32(ek)+48))
	aNk = *(*int32)(unsafe.Add(a, uint32(bJt+bJu*56)+20))
	if aNk == 0 {
		goto cU
	}
	bJv = *(*int32)(unsafe.Add(a, uint32(ek)+64))
	aNl = aNk
	ol = 0
auk:
	bJw = *(*int32)(unsafe.Add(a, uint32(bJv+ol)))
	if b5 == bJw {
		bJx = *(*int32)(unsafe.Add(a, uint32(ek)+56))
		aNn = bJx + ol
		goto yd
	}
	aNm = aNl - 1
	if aNm != 0 {
		aNl = aNm
		ol = ol + 4
		goto auk
	}
	goto cU
ye:
	aNq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bJz = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	om = aNp
aul:
	a0 = bJz + om*36
	FX = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if 0 <= FX {
		goto aum
	}
aun:
	FY = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if 0 <= FY {
		goto auo
	}
aup:
	FZ = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if 0 <= FZ {
		goto auq
	}
aur:
	bJD = int32(*(*uint8)(unsafe.Add(a, uint32(aNq+om*28)+24)))
	if bJD == 137 {
		goto aus
	}
	aNx = om + 1
	bJG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bJG) <= uint32(aNx) {
		goto bS
	}
	bJH = int32(*(*uint8)(unsafe.Add(a, uint32(aNq+aNx*28)+24)))
	if bJH != 137 {
		goto bS
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if 0 <= F2 {
		goto aut
	}
auu:
	F3 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	if 0 <= F3 {
		goto auv
	}
auw:
	aNA = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	if aNA < 0 {
		goto bS
	}
	F4 = aNA
aux:
	aNB = l3 + int32(uint32(F4)>>3)&536870908
	bJK = *(*int32)(unsafe.Add(a, uint32(aNB)))
	*(*int32)(unsafe.Add(a, uint32(aNB))) = int32(int64(bJK) | int64(int32(1)<<(uint(F4)%32)))
bS:
	bJL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if b5 != bJL {
		goto auy
	}
	aND = 24
auz:
	aNE = *(*int32)(unsafe.Add(a, uint32(aND+a0)))
	if 0 <= aNE {
		om = aNE
		goto aul
	}
	goto yf
aum:
	aNr = l3 + int32(uint32(FX)>>3)&536870908
	bJA = *(*int32)(unsafe.Add(a, uint32(aNr)))
	*(*int32)(unsafe.Add(a, uint32(aNr))) = int32(int64(bJA) | int64(int32(1)<<(uint(FX)%32)))
	goto aun
auo:
	aNs = l3 + int32(uint32(FY)>>3)&536870908
	bJB = *(*int32)(unsafe.Add(a, uint32(aNs)))
	*(*int32)(unsafe.Add(a, uint32(aNs))) = int32(int64(bJB) | int64(int32(1)<<(uint(FY)%32)))
	goto aup
auq:
	aNt = l3 + int32(uint32(FZ)>>3)&536870908
	bJC = *(*int32)(unsafe.Add(a, uint32(aNt)))
	*(*int32)(unsafe.Add(a, uint32(aNt))) = int32(int64(bJC) | int64(int32(1)<<(uint(FZ)%32)))
	goto aur
aus:
	F0 = *(*int32)(unsafe.Add(a, uint32(a0-16)))
	if 0 <= F0 {
		goto auA
	}
auB:
	F1 = *(*int32)(unsafe.Add(a, uint32(a0-24)))
	if 0 <= F1 {
		goto auC
	}
auD:
	aNw = *(*int32)(unsafe.Add(a, uint32(a0-20)))
	if 0 <= aNw {
		F4 = aNw
		goto aux
	}
	goto bS
auA:
	aNu = l3 + int32(uint32(F0)>>3)&536870908
	bJE = *(*int32)(unsafe.Add(a, uint32(aNu)))
	*(*int32)(unsafe.Add(a, uint32(aNu))) = int32(int64(bJE) | int64(int32(1)<<(uint(F0)%32)))
	goto auB
auC:
	aNv = l3 + int32(uint32(F1)>>3)&536870908
	bJF = *(*int32)(unsafe.Add(a, uint32(aNv)))
	*(*int32)(unsafe.Add(a, uint32(aNv))) = int32(int64(bJF) | int64(int32(1)<<(uint(F1)%32)))
	goto auD
aut:
	aNy = l3 + int32(uint32(F2)>>3)&536870908
	bJI = *(*int32)(unsafe.Add(a, uint32(aNy)))
	*(*int32)(unsafe.Add(a, uint32(aNy))) = int32(int64(bJI) | int64(int32(1)<<(uint(F2)%32)))
	goto auu
auv:
	aNz = l3 + int32(uint32(F3)>>3)&536870908
	bJJ = *(*int32)(unsafe.Add(a, uint32(aNz)))
	*(*int32)(unsafe.Add(a, uint32(aNz))) = int32(int64(bJJ) | int64(int32(1)<<(uint(F3)%32)))
	goto auw
auy:
	bJM = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if bJM == b5 {
		goto auE
	}
	aNC = 32
auF:
	aND = aNC
	goto auz
auE:
	aNC = 28
	goto auF
x0:
	aNG = d + b6*24
	aNH = *(*int32)(unsafe.Add(a, uint32(aNG)))
	bJP = int32(*(*uint8)(unsafe.Add(a, uint32(aNF)+28)))
	aNI = 2
	aNJ = int32(uint32(bJP)>>(uint(aNI)%32)) & 3
	aNK = -520093698
	if aNJ != 0 {
		goto auG
	}
	F5 = aNK
auH:
	if aNH != F5 {
		F6 = F5
		aNO = aNG
		aNP = aNH
		goto x1
	}
	b = c
	goto a
auG:
	F5 = base.B2i32(aNJ != aNI) | aNK
	goto auH
x2:
	Fn9384(m, l0, l2, b6)
	a = m.M
	bJQ = m.ExcPending
	if bJQ != 0 {
		goto b
	}
	goto c
x4:
	bJU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bJV = *(*int32)(unsafe.Add(a, uint32(el)+48))
	aNU = *(*int32)(unsafe.Add(a, uint32(bJU+bJV*56)+20))
	if aNU == 0 {
		goto cT
	}
	bJW = *(*int32)(unsafe.Add(a, uint32(el)+64))
	aNV = aNU
	on = 0
auI:
	bJX = *(*int32)(unsafe.Add(a, uint32(bJW+on)))
	if b6 == bJX {
		bJY = *(*int32)(unsafe.Add(a, uint32(el)+56))
		aNX = bJY + on
		goto x5
	}
	aNW = aNV - 1
	if aNW != 0 {
		aNV = aNW
		on = on + 4
		goto auI
	}
	goto cT
x6:
	aN0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bJ0 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	oo = aNZ
auJ:
	a1 = bJ0 + oo*36
	F7 = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if 0 <= F7 {
		goto auK
	}
auL:
	F8 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if 0 <= F8 {
		goto auM
	}
auN:
	F9 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if 0 <= F9 {
		goto auO
	}
auP:
	bJ4 = int32(*(*uint8)(unsafe.Add(a, uint32(aN0+oo*28)+24)))
	if bJ4 == 137 {
		goto auQ
	}
	aN7 = oo + 1
	bJ7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bJ7) <= uint32(aN7) {
		goto bT
	}
	bJ8 = int32(*(*uint8)(unsafe.Add(a, uint32(aN0+aN7*28)+24)))
	if bJ8 != 137 {
		goto bT
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if 0 <= Gc {
		goto auR
	}
auS:
	Gd = *(*int32)(unsafe.Add(a, uint32(a1)+48))
	if 0 <= Gd {
		goto auT
	}
auU:
	aOa = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	if aOa < 0 {
		goto bT
	}
	Ge = aOa
auV:
	aOb = l3 + int32(uint32(Ge)>>3)&536870908
	bKb = *(*int32)(unsafe.Add(a, uint32(aOb)))
	*(*int32)(unsafe.Add(a, uint32(aOb))) = int32(int64(bKb) | int64(int32(1)<<(uint(Ge)%32)))
bT:
	bKc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if b6 != bKc {
		goto auW
	}
	aOd = 24
auX:
	aOe = *(*int32)(unsafe.Add(a, uint32(aOd+a1)))
	if 0 <= aOe {
		oo = aOe
		goto auJ
	}
	goto x7
auK:
	aN1 = l3 + int32(uint32(F7)>>3)&536870908
	bJ1 = *(*int32)(unsafe.Add(a, uint32(aN1)))
	*(*int32)(unsafe.Add(a, uint32(aN1))) = int32(int64(bJ1) | int64(int32(1)<<(uint(F7)%32)))
	goto auL
auM:
	aN2 = l3 + int32(uint32(F8)>>3)&536870908
	bJ2 = *(*int32)(unsafe.Add(a, uint32(aN2)))
	*(*int32)(unsafe.Add(a, uint32(aN2))) = int32(int64(bJ2) | int64(int32(1)<<(uint(F8)%32)))
	goto auN
auO:
	aN3 = l3 + int32(uint32(F9)>>3)&536870908
	bJ3 = *(*int32)(unsafe.Add(a, uint32(aN3)))
	*(*int32)(unsafe.Add(a, uint32(aN3))) = int32(int64(bJ3) | int64(int32(1)<<(uint(F9)%32)))
	goto auP
auQ:
	Ga = *(*int32)(unsafe.Add(a, uint32(a1-16)))
	if 0 <= Ga {
		goto auY
	}
auZ:
	Gb = *(*int32)(unsafe.Add(a, uint32(a1-24)))
	if 0 <= Gb {
		goto au0
	}
au1:
	aN6 = *(*int32)(unsafe.Add(a, uint32(a1-20)))
	if 0 <= aN6 {
		Ge = aN6
		goto auV
	}
	goto bT
auY:
	aN4 = l3 + int32(uint32(Ga)>>3)&536870908
	bJ5 = *(*int32)(unsafe.Add(a, uint32(aN4)))
	*(*int32)(unsafe.Add(a, uint32(aN4))) = int32(int64(bJ5) | int64(int32(1)<<(uint(Ga)%32)))
	goto auZ
au0:
	aN5 = l3 + int32(uint32(Gb)>>3)&536870908
	bJ6 = *(*int32)(unsafe.Add(a, uint32(aN5)))
	*(*int32)(unsafe.Add(a, uint32(aN5))) = int32(int64(bJ6) | int64(int32(1)<<(uint(Gb)%32)))
	goto au1
auR:
	aN8 = l3 + int32(uint32(Gc)>>3)&536870908
	bJ9 = *(*int32)(unsafe.Add(a, uint32(aN8)))
	*(*int32)(unsafe.Add(a, uint32(aN8))) = int32(int64(bJ9) | int64(int32(1)<<(uint(Gc)%32)))
	goto auS
auT:
	aN9 = l3 + int32(uint32(Gd)>>3)&536870908
	bKa = *(*int32)(unsafe.Add(a, uint32(aN9)))
	*(*int32)(unsafe.Add(a, uint32(aN9))) = int32(int64(bKa) | int64(int32(1)<<(uint(Gd)%32)))
	goto auU
auW:
	bKd = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if bKd == b6 {
		goto au2
	}
	aOc = 32
au3:
	aOd = aOc
	goto auX
au2:
	aOc = 28
	goto au3
xI:
	aOf = -1071646720
	goto xJ
xK:
	Gf = aOg | -1073741824
	goto xL
xM:
	iR = aOh | -520094722
	goto xN
xO:
	aOi = iR | -2147483648
	goto xP
xQ:
	gd = iR
	goto xR
xS:
	aOl = d + b7*24
	aOm = *(*int32)(unsafe.Add(a, uint32(aOl)))
	bKg = int32(*(*uint8)(unsafe.Add(a, uint32(aOj)+28)))
	aOn = 2
	aOo = int32(uint32(bKg)>>(uint(aOn)%32)) & 3
	if aOo == aOn {
		goto au4
	}
	aOp = -520093697
au5:
	if aOo != 0 {
		goto au6
	}
	aOq = 0
au7:
	if gd&-2147482624 != 0 {
		goto au8
	}
	op = gd
au9:
	aOr = op | -2147483648
	aOs = 1073741888
	if op&aOs == aOs {
		goto ava
	}
	Gg = op
avb:
	aOt = 1073742080
	if Gg&aOt == aOt {
		goto avc
	}
	aOu = Gg
avd:
	aOv = aOq | aOu
	if aOm != aOv {
		Gh = aOv
		aOy = aOm
		aOz = aOl
		goto xT
	}
	b = c
	goto a
au4:
	aOp = -1067384704
	goto au5
au6:
	aOq = aOp
	goto au7
au8:
	op = gd | -1073741824
	goto au9
ava:
	Gg = aOr
	goto avb
avc:
	aOu = aOr
	goto avd
xU:
	Fn9384(m, l0, l2, b7)
	a = m.M
	bKh = m.ExcPending
	if bKh != 0 {
		goto b
	}
	goto c
xW:
	bKl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bKm = *(*int32)(unsafe.Add(a, uint32(em)+48))
	aOE = *(*int32)(unsafe.Add(a, uint32(bKl+bKm*56)+20))
	if aOE == 0 {
		goto cS
	}
	bKn = *(*int32)(unsafe.Add(a, uint32(em)+64))
	aOF = aOE
	oq = 0
ave:
	bKo = *(*int32)(unsafe.Add(a, uint32(bKn+oq)))
	if b7 == bKo {
		bKp = *(*int32)(unsafe.Add(a, uint32(em)+56))
		aOH = bKp + oq
		goto xX
	}
	aOG = aOF - 1
	if aOG != 0 {
		aOF = aOG
		oq = oq + 4
		goto ave
	}
	goto cS
xY:
	aOK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bKr = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	or = aOJ
avf:
	a2 = bKr + or*36
	Gi = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if 0 <= Gi {
		goto avg
	}
avh:
	Gj = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if 0 <= Gj {
		goto avi
	}
avj:
	Gk = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if 0 <= Gk {
		goto avk
	}
avl:
	bKv = int32(*(*uint8)(unsafe.Add(a, uint32(aOK+or*28)+24)))
	if bKv == 137 {
		goto avm
	}
	aOR = or + 1
	bKy = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bKy) <= uint32(aOR) {
		goto bU
	}
	bKz = int32(*(*uint8)(unsafe.Add(a, uint32(aOK+aOR*28)+24)))
	if bKz != 137 {
		goto bU
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if 0 <= Gn {
		goto avn
	}
avo:
	Go = *(*int32)(unsafe.Add(a, uint32(a2)+48))
	if 0 <= Go {
		goto avp
	}
avq:
	aOU = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	if aOU < 0 {
		goto bU
	}
	Gp = aOU
avr:
	aOV = l3 + int32(uint32(Gp)>>3)&536870908
	bKC = *(*int32)(unsafe.Add(a, uint32(aOV)))
	*(*int32)(unsafe.Add(a, uint32(aOV))) = int32(int64(bKC) | int64(int32(1)<<(uint(Gp)%32)))
bU:
	bKD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if b7 != bKD {
		goto avs
	}
	aOX = 24
avt:
	aOY = *(*int32)(unsafe.Add(a, uint32(aOX+a2)))
	if 0 <= aOY {
		or = aOY
		goto avf
	}
	goto xZ
avg:
	aOL = l3 + int32(uint32(Gi)>>3)&536870908
	bKs = *(*int32)(unsafe.Add(a, uint32(aOL)))
	*(*int32)(unsafe.Add(a, uint32(aOL))) = int32(int64(bKs) | int64(int32(1)<<(uint(Gi)%32)))
	goto avh
avi:
	aOM = l3 + int32(uint32(Gj)>>3)&536870908
	bKt = *(*int32)(unsafe.Add(a, uint32(aOM)))
	*(*int32)(unsafe.Add(a, uint32(aOM))) = int32(int64(bKt) | int64(int32(1)<<(uint(Gj)%32)))
	goto avj
avk:
	aON = l3 + int32(uint32(Gk)>>3)&536870908
	bKu = *(*int32)(unsafe.Add(a, uint32(aON)))
	*(*int32)(unsafe.Add(a, uint32(aON))) = int32(int64(bKu) | int64(int32(1)<<(uint(Gk)%32)))
	goto avl
avm:
	Gl = *(*int32)(unsafe.Add(a, uint32(a2-16)))
	if 0 <= Gl {
		goto avu
	}
avv:
	Gm = *(*int32)(unsafe.Add(a, uint32(a2-24)))
	if 0 <= Gm {
		goto avw
	}
avx:
	aOQ = *(*int32)(unsafe.Add(a, uint32(a2-20)))
	if 0 <= aOQ {
		Gp = aOQ
		goto avr
	}
	goto bU
avu:
	aOO = l3 + int32(uint32(Gl)>>3)&536870908
	bKw = *(*int32)(unsafe.Add(a, uint32(aOO)))
	*(*int32)(unsafe.Add(a, uint32(aOO))) = int32(int64(bKw) | int64(int32(1)<<(uint(Gl)%32)))
	goto avv
avw:
	aOP = l3 + int32(uint32(Gm)>>3)&536870908
	bKx = *(*int32)(unsafe.Add(a, uint32(aOP)))
	*(*int32)(unsafe.Add(a, uint32(aOP))) = int32(int64(bKx) | int64(int32(1)<<(uint(Gm)%32)))
	goto avx
avn:
	aOS = l3 + int32(uint32(Gn)>>3)&536870908
	bKA = *(*int32)(unsafe.Add(a, uint32(aOS)))
	*(*int32)(unsafe.Add(a, uint32(aOS))) = int32(int64(bKA) | int64(int32(1)<<(uint(Gn)%32)))
	goto avo
avp:
	aOT = l3 + int32(uint32(Go)>>3)&536870908
	bKB = *(*int32)(unsafe.Add(a, uint32(aOT)))
	*(*int32)(unsafe.Add(a, uint32(aOT))) = int32(int64(bKB) | int64(int32(1)<<(uint(Go)%32)))
	goto avq
avs:
	bKE = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if bKE == b7 {
		goto avy
	}
	aOW = 32
avz:
	aOX = aOW
	goto avt
avy:
	aOW = 28
	goto avz
xA:
	aO0 = d + b8*24
	aO1 = *(*int32)(unsafe.Add(a, uint32(aO0)))
	bKH = int32(*(*uint8)(unsafe.Add(a, uint32(aOZ)+28)))
	aO2 = 2
	aO3 = int32(uint32(bKH)>>(uint(aO2)%32)) & 3
	if aO3 == aO2 {
		goto avA
	}
	aO4 = -520093697
avB:
	if aO3 != 0 {
		goto avC
	}
	Gq = -1073741760
avD:
	if aO1 != Gq {
		Gr = Gq
		aO8 = aO0
		aO9 = aO1
		goto xB
	}
	b = c
	goto a
avA:
	aO4 = -1067384640
	goto avB
avC:
	Gq = aO4
	goto avD
xC:
	Fn9384(m, l0, l2, b8)
	a = m.M
	bKI = m.ExcPending
	if bKI != 0 {
		goto b
	}
	goto c
xE:
	bKM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bKN = *(*int32)(unsafe.Add(a, uint32(en)+48))
	aPe = *(*int32)(unsafe.Add(a, uint32(bKM+bKN*56)+20))
	if aPe == 0 {
		goto cR
	}
	bKO = *(*int32)(unsafe.Add(a, uint32(en)+64))
	aPf = aPe
	os = 0
avE:
	bKP = *(*int32)(unsafe.Add(a, uint32(bKO+os)))
	if b8 == bKP {
		bKQ = *(*int32)(unsafe.Add(a, uint32(en)+56))
		aPh = bKQ + os
		goto xF
	}
	aPg = aPf - 1
	if aPg != 0 {
		aPf = aPg
		os = os + 4
		goto avE
	}
	goto cR
xG:
	aPk = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bKS = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ot = aPj
avF:
	a3 = bKS + ot*36
	Gs = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if 0 <= Gs {
		goto avG
	}
avH:
	Gt = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if 0 <= Gt {
		goto avI
	}
avJ:
	Gu = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if 0 <= Gu {
		goto avK
	}
avL:
	bKW = int32(*(*uint8)(unsafe.Add(a, uint32(aPk+ot*28)+24)))
	if bKW == 137 {
		goto avM
	}
	aPr = ot + 1
	bKZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bKZ) <= uint32(aPr) {
		goto bV
	}
	bK0 = int32(*(*uint8)(unsafe.Add(a, uint32(aPk+aPr*28)+24)))
	if bK0 != 137 {
		goto bV
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(a3)+56))
	if 0 <= Gx {
		goto avN
	}
avO:
	Gy = *(*int32)(unsafe.Add(a, uint32(a3)+48))
	if 0 <= Gy {
		goto avP
	}
avQ:
	aPu = *(*int32)(unsafe.Add(a, uint32(a3)+52))
	if aPu < 0 {
		goto bV
	}
	Gz = aPu
avR:
	aPv = l3 + int32(uint32(Gz)>>3)&536870908
	bK3 = *(*int32)(unsafe.Add(a, uint32(aPv)))
	*(*int32)(unsafe.Add(a, uint32(aPv))) = int32(int64(bK3) | int64(int32(1)<<(uint(Gz)%32)))
bV:
	bK4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if b8 != bK4 {
		goto avS
	}
	aPx = 24
avT:
	aPy = *(*int32)(unsafe.Add(a, uint32(aPx+a3)))
	if 0 <= aPy {
		ot = aPy
		goto avF
	}
	goto xH
avG:
	aPl = l3 + int32(uint32(Gs)>>3)&536870908
	bKT = *(*int32)(unsafe.Add(a, uint32(aPl)))
	*(*int32)(unsafe.Add(a, uint32(aPl))) = int32(int64(bKT) | int64(int32(1)<<(uint(Gs)%32)))
	goto avH
avI:
	aPm = l3 + int32(uint32(Gt)>>3)&536870908
	bKU = *(*int32)(unsafe.Add(a, uint32(aPm)))
	*(*int32)(unsafe.Add(a, uint32(aPm))) = int32(int64(bKU) | int64(int32(1)<<(uint(Gt)%32)))
	goto avJ
avK:
	aPn = l3 + int32(uint32(Gu)>>3)&536870908
	bKV = *(*int32)(unsafe.Add(a, uint32(aPn)))
	*(*int32)(unsafe.Add(a, uint32(aPn))) = int32(int64(bKV) | int64(int32(1)<<(uint(Gu)%32)))
	goto avL
avM:
	Gv = *(*int32)(unsafe.Add(a, uint32(a3-16)))
	if 0 <= Gv {
		goto avU
	}
avV:
	Gw = *(*int32)(unsafe.Add(a, uint32(a3-24)))
	if 0 <= Gw {
		goto avW
	}
avX:
	aPq = *(*int32)(unsafe.Add(a, uint32(a3-20)))
	if 0 <= aPq {
		Gz = aPq
		goto avR
	}
	goto bV
avU:
	aPo = l3 + int32(uint32(Gv)>>3)&536870908
	bKX = *(*int32)(unsafe.Add(a, uint32(aPo)))
	*(*int32)(unsafe.Add(a, uint32(aPo))) = int32(int64(bKX) | int64(int32(1)<<(uint(Gv)%32)))
	goto avV
avW:
	aPp = l3 + int32(uint32(Gw)>>3)&536870908
	bKY = *(*int32)(unsafe.Add(a, uint32(aPp)))
	*(*int32)(unsafe.Add(a, uint32(aPp))) = int32(int64(bKY) | int64(int32(1)<<(uint(Gw)%32)))
	goto avX
avN:
	aPs = l3 + int32(uint32(Gx)>>3)&536870908
	bK1 = *(*int32)(unsafe.Add(a, uint32(aPs)))
	*(*int32)(unsafe.Add(a, uint32(aPs))) = int32(int64(bK1) | int64(int32(1)<<(uint(Gx)%32)))
	goto avO
avP:
	aPt = l3 + int32(uint32(Gy)>>3)&536870908
	bK2 = *(*int32)(unsafe.Add(a, uint32(aPt)))
	*(*int32)(unsafe.Add(a, uint32(aPt))) = int32(int64(bK2) | int64(int32(1)<<(uint(Gy)%32)))
	goto avQ
avS:
	bK5 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bK5 == b8 {
		goto avY
	}
	aPw = 32
avZ:
	aPx = aPw
	goto avT
avY:
	aPw = 28
	goto avZ
xd:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	ou = aPA | 1024
	goto xe
xf:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	if ou&1024 != 0 {
		goto av0
	}
	aPB = ou<<10&1046528 | -522190720
av1:
	GA = aPB
	goto xg
av0:
	aPB = -520095616
	goto av1
xh:
	iS = aPC | -520094722
	goto xi
xj:
	aPD = iS | -2147483648
	goto xk
xl:
	ge = iS
	goto xm
xn:
	aPG = d + b9*24
	aPH = *(*int32)(unsafe.Add(a, uint32(aPG)))
	bLd = int32(*(*uint8)(unsafe.Add(a, uint32(aPE)+28)))
	aPI = 2
	aPJ = int32(uint32(bLd)>>(uint(aPI)%32)) & 3
	if aPJ == aPI {
		goto av2
	}
	aPK = -520093697
av3:
	if aPJ != 0 {
		goto av4
	}
	aPL = 0
av5:
	if ge&-2147482624 != 0 {
		goto av6
	}
	ov = ge
av7:
	aPM = ov | -2147483648
	aPN = 1073741888
	if ov&aPN == aPN {
		goto av8
	}
	GB = ov
av9:
	aPO = 1073742080
	if GB&aPO == aPO {
		goto awa
	}
	aPP = GB
awb:
	aPQ = aPL | aPP
	if aPH != aPQ {
		GC = aPQ
		aPT = aPH
		aPU = aPG
		goto xo
	}
	goto aB
av2:
	aPK = -1067384704
	goto av3
av4:
	aPL = aPK
	goto av5
av6:
	ov = ge | -1073741824
	goto av7
av8:
	GB = aPM
	goto av9
awa:
	aPP = aPM
	goto awb
xp:
	Fn9384(m, l0, l2, b9)
	a = m.M
	bLe = m.ExcPending
	if bLe != 0 {
		goto b
	}
	goto c
xr:
	bLi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bLj = *(*int32)(unsafe.Add(a, uint32(eo)+48))
	aPZ = *(*int32)(unsafe.Add(a, uint32(bLi+bLj*56)+20))
	if aPZ == 0 {
		goto cP
	}
	bLk = *(*int32)(unsafe.Add(a, uint32(eo)+64))
	aP0 = aPZ
	ow = 0
awc:
	bLl = *(*int32)(unsafe.Add(a, uint32(bLk+ow)))
	if b9 == bLl {
		bLm = *(*int32)(unsafe.Add(a, uint32(eo)+56))
		aP2 = bLm + ow
		goto xs
	}
	aP1 = aP0 - 1
	if aP1 != 0 {
		aP0 = aP1
		ow = ow + 4
		goto awc
	}
	goto cP
xt:
	aP5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bLo = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	ox = aP4
awd:
	a4 = bLo + ox*36
	GD = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	if 0 <= GD {
		goto awe
	}
awf:
	GE = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if 0 <= GE {
		goto awg
	}
awh:
	GF = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if 0 <= GF {
		goto awi
	}
awj:
	bLs = int32(*(*uint8)(unsafe.Add(a, uint32(aP5+ox*28)+24)))
	if bLs == 137 {
		goto awk
	}
	aQc = ox + 1
	bLv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bLv) <= uint32(aQc) {
		goto bW
	}
	bLw = int32(*(*uint8)(unsafe.Add(a, uint32(aP5+aQc*28)+24)))
	if bLw != 137 {
		goto bW
	}
	GI = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	if 0 <= GI {
		goto awl
	}
awm:
	GJ = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	if 0 <= GJ {
		goto awn
	}
awo:
	aQf = *(*int32)(unsafe.Add(a, uint32(a4)+52))
	if aQf < 0 {
		goto bW
	}
	GK = aQf
awp:
	aQg = l3 + int32(uint32(GK)>>3)&536870908
	bLz = *(*int32)(unsafe.Add(a, uint32(aQg)))
	*(*int32)(unsafe.Add(a, uint32(aQg))) = int32(int64(bLz) | int64(int32(1)<<(uint(GK)%32)))
bW:
	bLA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if b9 != bLA {
		goto awq
	}
	aQi = 24
awr:
	aQj = *(*int32)(unsafe.Add(a, uint32(aQi+a4)))
	if 0 <= aQj {
		ox = aQj
		goto awd
	}
	goto aB
awe:
	aP6 = l3 + int32(uint32(GD)>>3)&536870908
	bLp = *(*int32)(unsafe.Add(a, uint32(aP6)))
	*(*int32)(unsafe.Add(a, uint32(aP6))) = int32(int64(bLp) | int64(int32(1)<<(uint(GD)%32)))
	goto awf
awg:
	aP7 = l3 + int32(uint32(GE)>>3)&536870908
	bLq = *(*int32)(unsafe.Add(a, uint32(aP7)))
	*(*int32)(unsafe.Add(a, uint32(aP7))) = int32(int64(bLq) | int64(int32(1)<<(uint(GE)%32)))
	goto awh
awi:
	aP8 = l3 + int32(uint32(GF)>>3)&536870908
	bLr = *(*int32)(unsafe.Add(a, uint32(aP8)))
	*(*int32)(unsafe.Add(a, uint32(aP8))) = int32(int64(bLr) | int64(int32(1)<<(uint(GF)%32)))
	goto awj
awk:
	GG = *(*int32)(unsafe.Add(a, uint32(a4-16)))
	if 0 <= GG {
		goto aws
	}
awt:
	GH = *(*int32)(unsafe.Add(a, uint32(a4-24)))
	if 0 <= GH {
		goto awu
	}
awv:
	aQb = *(*int32)(unsafe.Add(a, uint32(a4-20)))
	if 0 <= aQb {
		GK = aQb
		goto awp
	}
	goto bW
aws:
	aP9 = l3 + int32(uint32(GG)>>3)&536870908
	bLt = *(*int32)(unsafe.Add(a, uint32(aP9)))
	*(*int32)(unsafe.Add(a, uint32(aP9))) = int32(int64(bLt) | int64(int32(1)<<(uint(GG)%32)))
	goto awt
awu:
	aQa = l3 + int32(uint32(GH)>>3)&536870908
	bLu = *(*int32)(unsafe.Add(a, uint32(aQa)))
	*(*int32)(unsafe.Add(a, uint32(aQa))) = int32(int64(bLu) | int64(int32(1)<<(uint(GH)%32)))
	goto awv
awl:
	aQd = l3 + int32(uint32(GI)>>3)&536870908
	bLx = *(*int32)(unsafe.Add(a, uint32(aQd)))
	*(*int32)(unsafe.Add(a, uint32(aQd))) = int32(int64(bLx) | int64(int32(1)<<(uint(GI)%32)))
	goto awm
awn:
	aQe = l3 + int32(uint32(GJ)>>3)&536870908
	bLy = *(*int32)(unsafe.Add(a, uint32(aQe)))
	*(*int32)(unsafe.Add(a, uint32(aQe))) = int32(int64(bLy) | int64(int32(1)<<(uint(GJ)%32)))
	goto awo
awq:
	bLB = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if bLB == b9 {
		goto aww
	}
	aQh = 32
awx:
	aQi = aQh
	goto awr
aww:
	aQh = 28
	goto awx
xu:
	if oy < 0 {
		b = c
		goto a
	}
	bLC = *(*int32)(unsafe.Add(a, uint32(oz)+16))
	aQk = bLC & 32
	oA = d + oy*24
	aQl = int32(*(*uint8)(unsafe.Add(a, uint32(oA)+4)))
	bLD = *(*int32)(unsafe.Add(a, uint32(oA)+20))
	if oz == bLD {
		goto awy
	}
awz:
	if aQk != 0 {
		goto awA
	}
	aQn = 2
awB:
	bLE = aQl&253 | aQn
	*(*uint8)(unsafe.Add(a, uint32(oA)+4)) = uint8(bLE)
	*(*int32)(unsafe.Add(a, uint32(oA)+20)) = oz
	oB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bLF = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aQo = bLF + oB<<5
	aQp = *(*int32)(unsafe.Add(a, uint32(aQo)+20))
	if aQp == 0 {
		goto eu
	}
	ep = aQp
awC:
	aQq = *(*int32)(unsafe.Add(a, uint32(ep)+44))
	aQr = l3 + int32(uint32(aQq)>>3)&536870908
	bLG = *(*int32)(unsafe.Add(a, uint32(aQr)))
	*(*int32)(unsafe.Add(a, uint32(aQr))) = int32(int64(bLG) | int64(int32(1)<<(uint(aQq)%32)))
	bLH = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	if bLH < 0 {
		goto awD
	}
	bLN = *(*int32)(unsafe.Add(a, uint32(ep)+56))
	aQv = bLN
awE:
	aQw = *(*int32)(unsafe.Add(a, uint32(aQv)))
	if aQw != 0 {
		ep = aQw
		goto awC
	}
eu:
	aQx = *(*int32)(unsafe.Add(a, uint32(aQo)+12))
	if 0 <= aQx {
		goto awF
	}
awG:
	b = c
	goto a
awy:
	aQm = 0
	if base.B2i32(aQk == aQm)^base.B2i32(aQl&2 == aQm) != 0 {
		b = c
		goto a
	}
	goto awz
awA:
	aQn = 0
	goto awB
awD:
	bLI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bLJ = *(*int32)(unsafe.Add(a, uint32(ep)+48))
	aQs = *(*int32)(unsafe.Add(a, uint32(bLI+bLJ*56)+20))
	if aQs == 0 {
		goto eu
	}
	bLK = *(*int32)(unsafe.Add(a, uint32(ep)+64))
	aQt = aQs
	oC = 0
awH:
	bLL = *(*int32)(unsafe.Add(a, uint32(bLK+oC)))
	if oB == bLL {
		bLM = *(*int32)(unsafe.Add(a, uint32(ep)+56))
		aQv = bLM + oC
		goto awE
	}
	aQu = aQt - 1
	if aQu != 0 {
		aQt = aQu
		oC = oC + 4
		goto awH
	}
	goto eu
awF:
	aQy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bLO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	oD = aQx
awI:
	a5 = bLO + oD*36
	GL = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if 0 <= GL {
		goto awJ
	}
awK:
	GM = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if 0 <= GM {
		goto awL
	}
awM:
	GN = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if 0 <= GN {
		goto awN
	}
awO:
	bLS = int32(*(*uint8)(unsafe.Add(a, uint32(aQy+oD*28)+24)))
	if bLS == 137 {
		goto awP
	}
	aQF = oD + 1
	bLV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bLV) <= uint32(aQF) {
		goto bX
	}
	bLW = int32(*(*uint8)(unsafe.Add(a, uint32(aQy+aQF*28)+24)))
	if bLW != 137 {
		goto bX
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if 0 <= GQ {
		goto awQ
	}
awR:
	GR = *(*int32)(unsafe.Add(a, uint32(a5)+48))
	if 0 <= GR {
		goto awS
	}
awT:
	aQI = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	if aQI < 0 {
		goto bX
	}
	GS = aQI
awU:
	aQJ = l3 + int32(uint32(GS)>>3)&536870908
	bLZ = *(*int32)(unsafe.Add(a, uint32(aQJ)))
	*(*int32)(unsafe.Add(a, uint32(aQJ))) = int32(int64(bLZ) | int64(int32(1)<<(uint(GS)%32)))
bX:
	bL0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if oB != bL0 {
		goto awV
	}
	aQL = 24
awW:
	aQM = *(*int32)(unsafe.Add(a, uint32(aQL+a5)))
	if 0 <= aQM {
		oD = aQM
		goto awI
	}
	goto awG
awJ:
	aQz = l3 + int32(uint32(GL)>>3)&536870908
	bLP = *(*int32)(unsafe.Add(a, uint32(aQz)))
	*(*int32)(unsafe.Add(a, uint32(aQz))) = int32(int64(bLP) | int64(int32(1)<<(uint(GL)%32)))
	goto awK
awL:
	aQA = l3 + int32(uint32(GM)>>3)&536870908
	bLQ = *(*int32)(unsafe.Add(a, uint32(aQA)))
	*(*int32)(unsafe.Add(a, uint32(aQA))) = int32(int64(bLQ) | int64(int32(1)<<(uint(GM)%32)))
	goto awM
awN:
	aQB = l3 + int32(uint32(GN)>>3)&536870908
	bLR = *(*int32)(unsafe.Add(a, uint32(aQB)))
	*(*int32)(unsafe.Add(a, uint32(aQB))) = int32(int64(bLR) | int64(int32(1)<<(uint(GN)%32)))
	goto awO
awP:
	GO = *(*int32)(unsafe.Add(a, uint32(a5-16)))
	if 0 <= GO {
		goto awX
	}
awY:
	GP = *(*int32)(unsafe.Add(a, uint32(a5-24)))
	if 0 <= GP {
		goto awZ
	}
aw0:
	aQE = *(*int32)(unsafe.Add(a, uint32(a5-20)))
	if 0 <= aQE {
		GS = aQE
		goto awU
	}
	goto bX
awX:
	aQC = l3 + int32(uint32(GO)>>3)&536870908
	bLT = *(*int32)(unsafe.Add(a, uint32(aQC)))
	*(*int32)(unsafe.Add(a, uint32(aQC))) = int32(int64(bLT) | int64(int32(1)<<(uint(GO)%32)))
	goto awY
awZ:
	aQD = l3 + int32(uint32(GP)>>3)&536870908
	bLU = *(*int32)(unsafe.Add(a, uint32(aQD)))
	*(*int32)(unsafe.Add(a, uint32(aQD))) = int32(int64(bLU) | int64(int32(1)<<(uint(GP)%32)))
	goto aw0
awQ:
	aQG = l3 + int32(uint32(GQ)>>3)&536870908
	bLX = *(*int32)(unsafe.Add(a, uint32(aQG)))
	*(*int32)(unsafe.Add(a, uint32(aQG))) = int32(int64(bLX) | int64(int32(1)<<(uint(GQ)%32)))
	goto awR
awS:
	aQH = l3 + int32(uint32(GR)>>3)&536870908
	bLY = *(*int32)(unsafe.Add(a, uint32(aQH)))
	*(*int32)(unsafe.Add(a, uint32(aQH))) = int32(int64(bLY) | int64(int32(1)<<(uint(GR)%32)))
	goto awT
awV:
	bL1 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if bL1 == oB {
		goto aw1
	}
	aQK = 32
aw2:
	aQL = aQK
	goto awW
aw1:
	aQK = 28
	goto aw2
xw:
	bL7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bL8 = *(*int32)(unsafe.Add(a, uint32(eq)+48))
	aQT = *(*int32)(unsafe.Add(a, uint32(bL7+bL8*56)+20))
	if aQT == 0 {
		goto cQ
	}
	bL9 = *(*int32)(unsafe.Add(a, uint32(eq)+64))
	aQU = aQT
	oG = 0
aw3:
	bMa = *(*int32)(unsafe.Add(a, uint32(bL9+oG)))
	if oF == bMa {
		bMb = *(*int32)(unsafe.Add(a, uint32(eq)+56))
		aQW = bMb + oG
		goto xx
	}
	aQV = aQU - 1
	if aQV != 0 {
		aQU = aQV
		oG = oG + 4
		goto aw3
	}
	goto cQ
xy:
	aQZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bMd = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	oH = aQY
aw4:
	a6 = bMd + oH*36
	GT = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if 0 <= GT {
		goto aw5
	}
aw6:
	GU = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if 0 <= GU {
		goto aw7
	}
aw8:
	GV = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if 0 <= GV {
		goto aw9
	}
axa:
	bMh = int32(*(*uint8)(unsafe.Add(a, uint32(aQZ+oH*28)+24)))
	if bMh == 137 {
		goto axb
	}
	aQ6 = oH + 1
	bMk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bMk) <= uint32(aQ6) {
		goto bY
	}
	bMl = int32(*(*uint8)(unsafe.Add(a, uint32(aQZ+aQ6*28)+24)))
	if bMl != 137 {
		goto bY
	}
	GY = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	if 0 <= GY {
		goto axc
	}
axd:
	GZ = *(*int32)(unsafe.Add(a, uint32(a6)+48))
	if 0 <= GZ {
		goto axe
	}
axf:
	aQ9 = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	if aQ9 < 0 {
		goto bY
	}
	G1 = aQ9
axg:
	aRa = l3 + int32(uint32(G1)>>3)&536870908
	bMo = *(*int32)(unsafe.Add(a, uint32(aRa)))
	*(*int32)(unsafe.Add(a, uint32(aRa))) = int32(int64(bMo) | int64(int32(1)<<(uint(G1)%32)))
bY:
	bMp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if oF != bMp {
		goto axh
	}
	aRc = 24
axi:
	aRd = *(*int32)(unsafe.Add(a, uint32(aRc+a6)))
	if 0 <= aRd {
		oH = aRd
		goto aw4
	}
	goto xz
aw5:
	aQ0 = l3 + int32(uint32(GT)>>3)&536870908
	bMe = *(*int32)(unsafe.Add(a, uint32(aQ0)))
	*(*int32)(unsafe.Add(a, uint32(aQ0))) = int32(int64(bMe) | int64(int32(1)<<(uint(GT)%32)))
	goto aw6
aw7:
	aQ1 = l3 + int32(uint32(GU)>>3)&536870908
	bMf = *(*int32)(unsafe.Add(a, uint32(aQ1)))
	*(*int32)(unsafe.Add(a, uint32(aQ1))) = int32(int64(bMf) | int64(int32(1)<<(uint(GU)%32)))
	goto aw8
aw9:
	aQ2 = l3 + int32(uint32(GV)>>3)&536870908
	bMg = *(*int32)(unsafe.Add(a, uint32(aQ2)))
	*(*int32)(unsafe.Add(a, uint32(aQ2))) = int32(int64(bMg) | int64(int32(1)<<(uint(GV)%32)))
	goto axa
axb:
	GW = *(*int32)(unsafe.Add(a, uint32(a6-16)))
	if 0 <= GW {
		goto axj
	}
axk:
	GX = *(*int32)(unsafe.Add(a, uint32(a6-24)))
	if 0 <= GX {
		goto axl
	}
axm:
	aQ5 = *(*int32)(unsafe.Add(a, uint32(a6-20)))
	if 0 <= aQ5 {
		G1 = aQ5
		goto axg
	}
	goto bY
axj:
	aQ3 = l3 + int32(uint32(GW)>>3)&536870908
	bMi = *(*int32)(unsafe.Add(a, uint32(aQ3)))
	*(*int32)(unsafe.Add(a, uint32(aQ3))) = int32(int64(bMi) | int64(int32(1)<<(uint(GW)%32)))
	goto axk
axl:
	aQ4 = l3 + int32(uint32(GX)>>3)&536870908
	bMj = *(*int32)(unsafe.Add(a, uint32(aQ4)))
	*(*int32)(unsafe.Add(a, uint32(aQ4))) = int32(int64(bMj) | int64(int32(1)<<(uint(GX)%32)))
	goto axm
axc:
	aQ7 = l3 + int32(uint32(GY)>>3)&536870908
	bMm = *(*int32)(unsafe.Add(a, uint32(aQ7)))
	*(*int32)(unsafe.Add(a, uint32(aQ7))) = int32(int64(bMm) | int64(int32(1)<<(uint(GY)%32)))
	goto axd
axe:
	aQ8 = l3 + int32(uint32(GZ)>>3)&536870908
	bMn = *(*int32)(unsafe.Add(a, uint32(aQ8)))
	*(*int32)(unsafe.Add(a, uint32(aQ8))) = int32(int64(bMn) | int64(int32(1)<<(uint(GZ)%32)))
	goto axf
axh:
	bMq = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if bMq == oF {
		goto axn
	}
	aRb = 32
axo:
	aRc = aRb
	goto axi
axn:
	aRb = 28
	goto axo
wT:
	aRf = d + ca*24
	aRg = *(*int32)(unsafe.Add(a, uint32(aRf)))
	bMt = int32(*(*uint8)(unsafe.Add(a, uint32(aRe)+28)))
	aRh = 2
	aRi = int32(uint32(bMt)>>(uint(aRh)%32)) & 3
	if aRi == aRh {
		goto axp
	}
	aRj = -503316481
axq:
	if aRi != 0 {
		goto axr
	}
	G2 = 16777216
axs:
	if aRg != G2 {
		G3 = G2
		aRn = aRg
		aRo = aRf
		goto wU
	}
	goto aA
axp:
	aRj = -1050607488
	goto axq
axr:
	G2 = aRj
	goto axs
wV:
	Fn9384(m, l0, l2, ca)
	a = m.M
	bMu = m.ExcPending
	if bMu != 0 {
		goto b
	}
	goto c
wX:
	bMy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bMz = *(*int32)(unsafe.Add(a, uint32(er)+48))
	aRt = *(*int32)(unsafe.Add(a, uint32(bMy+bMz*56)+20))
	if aRt == 0 {
		goto cM
	}
	bMA = *(*int32)(unsafe.Add(a, uint32(er)+64))
	aRu = aRt
	oI = 0
axt:
	bMB = *(*int32)(unsafe.Add(a, uint32(bMA+oI)))
	if ca == bMB {
		bMC = *(*int32)(unsafe.Add(a, uint32(er)+56))
		aRw = bMC + oI
		goto wY
	}
	aRv = aRu - 1
	if aRv != 0 {
		aRu = aRv
		oI = oI + 4
		goto axt
	}
	goto cM
wZ:
	aRz = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bME = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	oJ = aRy
axu:
	a7 = bME + oJ*36
	G4 = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if 0 <= G4 {
		goto axv
	}
axw:
	G5 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if 0 <= G5 {
		goto axx
	}
axy:
	G6 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if 0 <= G6 {
		goto axz
	}
axA:
	bMI = int32(*(*uint8)(unsafe.Add(a, uint32(aRz+oJ*28)+24)))
	if bMI == 137 {
		goto axB
	}
	aRG = oJ + 1
	bML = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bML) <= uint32(aRG) {
		goto bZ
	}
	bMM = int32(*(*uint8)(unsafe.Add(a, uint32(aRz+aRG*28)+24)))
	if bMM != 137 {
		goto bZ
	}
	G9 = *(*int32)(unsafe.Add(a, uint32(a7)+56))
	if 0 <= G9 {
		goto axC
	}
axD:
	Ha = *(*int32)(unsafe.Add(a, uint32(a7)+48))
	if 0 <= Ha {
		goto axE
	}
axF:
	aRJ = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	if aRJ < 0 {
		goto bZ
	}
	Hb = aRJ
axG:
	aRK = l3 + int32(uint32(Hb)>>3)&536870908
	bMP = *(*int32)(unsafe.Add(a, uint32(aRK)))
	*(*int32)(unsafe.Add(a, uint32(aRK))) = int32(int64(bMP) | int64(int32(1)<<(uint(Hb)%32)))
bZ:
	bMQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ca != bMQ {
		goto axH
	}
	aRM = 24
axI:
	aRN = *(*int32)(unsafe.Add(a, uint32(aRM+a7)))
	if 0 <= aRN {
		oJ = aRN
		goto axu
	}
	goto aA
axv:
	aRA = l3 + int32(uint32(G4)>>3)&536870908
	bMF = *(*int32)(unsafe.Add(a, uint32(aRA)))
	*(*int32)(unsafe.Add(a, uint32(aRA))) = int32(int64(bMF) | int64(int32(1)<<(uint(G4)%32)))
	goto axw
axx:
	aRB = l3 + int32(uint32(G5)>>3)&536870908
	bMG = *(*int32)(unsafe.Add(a, uint32(aRB)))
	*(*int32)(unsafe.Add(a, uint32(aRB))) = int32(int64(bMG) | int64(int32(1)<<(uint(G5)%32)))
	goto axy
axz:
	aRC = l3 + int32(uint32(G6)>>3)&536870908
	bMH = *(*int32)(unsafe.Add(a, uint32(aRC)))
	*(*int32)(unsafe.Add(a, uint32(aRC))) = int32(int64(bMH) | int64(int32(1)<<(uint(G6)%32)))
	goto axA
axB:
	G7 = *(*int32)(unsafe.Add(a, uint32(a7-16)))
	if 0 <= G7 {
		goto axJ
	}
axK:
	G8 = *(*int32)(unsafe.Add(a, uint32(a7-24)))
	if 0 <= G8 {
		goto axL
	}
axM:
	aRF = *(*int32)(unsafe.Add(a, uint32(a7-20)))
	if 0 <= aRF {
		Hb = aRF
		goto axG
	}
	goto bZ
axJ:
	aRD = l3 + int32(uint32(G7)>>3)&536870908
	bMJ = *(*int32)(unsafe.Add(a, uint32(aRD)))
	*(*int32)(unsafe.Add(a, uint32(aRD))) = int32(int64(bMJ) | int64(int32(1)<<(uint(G7)%32)))
	goto axK
axL:
	aRE = l3 + int32(uint32(G8)>>3)&536870908
	bMK = *(*int32)(unsafe.Add(a, uint32(aRE)))
	*(*int32)(unsafe.Add(a, uint32(aRE))) = int32(int64(bMK) | int64(int32(1)<<(uint(G8)%32)))
	goto axM
axC:
	aRH = l3 + int32(uint32(G9)>>3)&536870908
	bMN = *(*int32)(unsafe.Add(a, uint32(aRH)))
	*(*int32)(unsafe.Add(a, uint32(aRH))) = int32(int64(bMN) | int64(int32(1)<<(uint(G9)%32)))
	goto axD
axE:
	aRI = l3 + int32(uint32(Ha)>>3)&536870908
	bMO = *(*int32)(unsafe.Add(a, uint32(aRI)))
	*(*int32)(unsafe.Add(a, uint32(aRI))) = int32(int64(bMO) | int64(int32(1)<<(uint(Ha)%32)))
	goto axF
axH:
	bMR = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if bMR == ca {
		goto axN
	}
	aRL = 32
axO:
	aRM = aRL
	goto axI
axN:
	aRL = 28
	goto axO
w0:
	bMT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aRO = bMT
	goto w1
w2:
	bMW = Fn11774(m, es)
	a = m.M
	bMX = *(*int32)(unsafe.Add(a, uint32(es)+8))
	Hc = bMX
	goto w3
w4:
	oM = 0
	goto fg
w6:
	oM = 0
	goto fg
w7:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	b = c
	goto a
w9:
	bM7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bM8 = *(*int32)(unsafe.Add(a, uint32(et)+48))
	aR1 = *(*int32)(unsafe.Add(a, uint32(bM7+bM8*56)+20))
	if aR1 == 0 {
		goto cO
	}
	bM9 = *(*int32)(unsafe.Add(a, uint32(et)+64))
	aR2 = aR1
	oP = 0
axP:
	bNa = *(*int32)(unsafe.Add(a, uint32(bM9+oP)))
	if oO == bNa {
		bNb = *(*int32)(unsafe.Add(a, uint32(et)+56))
		aR4 = bNb + oP
		goto xa
	}
	aR3 = aR2 - 1
	if aR3 != 0 {
		aR2 = aR3
		oP = oP + 4
		goto axP
	}
	goto cO
xb:
	aR7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bNd = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	oQ = aR6
axQ:
	a8 = bNd + oQ*36
	Hi = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if 0 <= Hi {
		goto axR
	}
axS:
	Hj = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if 0 <= Hj {
		goto axT
	}
axU:
	Hk = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if 0 <= Hk {
		goto axV
	}
axW:
	bNh = int32(*(*uint8)(unsafe.Add(a, uint32(aR7+oQ*28)+24)))
	if bNh == 137 {
		goto axX
	}
	aSe = oQ + 1
	bNk = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bNk) <= uint32(aSe) {
		goto b0
	}
	bNl = int32(*(*uint8)(unsafe.Add(a, uint32(aR7+aSe*28)+24)))
	if bNl != 137 {
		goto b0
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	if 0 <= Hn {
		goto axY
	}
axZ:
	Ho = *(*int32)(unsafe.Add(a, uint32(a8)+48))
	if 0 <= Ho {
		goto ax0
	}
ax1:
	aSh = *(*int32)(unsafe.Add(a, uint32(a8)+52))
	if aSh < 0 {
		goto b0
	}
	Hp = aSh
ax2:
	aSi = l3 + int32(uint32(Hp)>>3)&536870908
	bNo = *(*int32)(unsafe.Add(a, uint32(aSi)))
	*(*int32)(unsafe.Add(a, uint32(aSi))) = int32(int64(bNo) | int64(int32(1)<<(uint(Hp)%32)))
b0:
	bNp = *(*int32)(unsafe.Add(a, uint32(a8)))
	if oO != bNp {
		goto ax3
	}
	aSk = 24
ax4:
	aSl = *(*int32)(unsafe.Add(a, uint32(aSk+a8)))
	if 0 <= aSl {
		oQ = aSl
		goto axQ
	}
	goto xc
axR:
	aR8 = l3 + int32(uint32(Hi)>>3)&536870908
	bNe = *(*int32)(unsafe.Add(a, uint32(aR8)))
	*(*int32)(unsafe.Add(a, uint32(aR8))) = int32(int64(bNe) | int64(int32(1)<<(uint(Hi)%32)))
	goto axS
axT:
	aR9 = l3 + int32(uint32(Hj)>>3)&536870908
	bNf = *(*int32)(unsafe.Add(a, uint32(aR9)))
	*(*int32)(unsafe.Add(a, uint32(aR9))) = int32(int64(bNf) | int64(int32(1)<<(uint(Hj)%32)))
	goto axU
axV:
	aSa = l3 + int32(uint32(Hk)>>3)&536870908
	bNg = *(*int32)(unsafe.Add(a, uint32(aSa)))
	*(*int32)(unsafe.Add(a, uint32(aSa))) = int32(int64(bNg) | int64(int32(1)<<(uint(Hk)%32)))
	goto axW
axX:
	Hl = *(*int32)(unsafe.Add(a, uint32(a8-16)))
	if 0 <= Hl {
		goto ax5
	}
ax6:
	Hm = *(*int32)(unsafe.Add(a, uint32(a8-24)))
	if 0 <= Hm {
		goto ax7
	}
ax8:
	aSd = *(*int32)(unsafe.Add(a, uint32(a8-20)))
	if 0 <= aSd {
		Hp = aSd
		goto ax2
	}
	goto b0
ax5:
	aSb = l3 + int32(uint32(Hl)>>3)&536870908
	bNi = *(*int32)(unsafe.Add(a, uint32(aSb)))
	*(*int32)(unsafe.Add(a, uint32(aSb))) = int32(int64(bNi) | int64(int32(1)<<(uint(Hl)%32)))
	goto ax6
ax7:
	aSc = l3 + int32(uint32(Hm)>>3)&536870908
	bNj = *(*int32)(unsafe.Add(a, uint32(aSc)))
	*(*int32)(unsafe.Add(a, uint32(aSc))) = int32(int64(bNj) | int64(int32(1)<<(uint(Hm)%32)))
	goto ax8
axY:
	aSf = l3 + int32(uint32(Hn)>>3)&536870908
	bNm = *(*int32)(unsafe.Add(a, uint32(aSf)))
	*(*int32)(unsafe.Add(a, uint32(aSf))) = int32(int64(bNm) | int64(int32(1)<<(uint(Hn)%32)))
	goto axZ
ax0:
	aSg = l3 + int32(uint32(Ho)>>3)&536870908
	bNn = *(*int32)(unsafe.Add(a, uint32(aSg)))
	*(*int32)(unsafe.Add(a, uint32(aSg))) = int32(int64(bNn) | int64(int32(1)<<(uint(Ho)%32)))
	goto ax1
ax3:
	bNq = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if bNq == oO {
		goto ax9
	}
	aSj = 32
aya:
	aSk = aSj
	goto ax4
ax9:
	aSj = 28
	goto aya
wF:
	aSn = d + cb*24
	aSo = *(*int32)(unsafe.Add(a, uint32(aSn)))
	bNt = int32(*(*uint8)(unsafe.Add(a, uint32(aSm)+28)))
	aSp = 2
	aSq = int32(uint32(bNt)>>(uint(aSp)%32)) & 3
	if aSq == aSp {
		goto ayb
	}
	aSr = -503316481
ayc:
	if aSq != 0 {
		goto ayd
	}
	Hq = 16777216
aye:
	if aSo != Hq {
		Hr = Hq
		aSv = aSo
		aSw = aSn
		goto wG
	}
	oT = t
	goto cJ
ayb:
	aSr = -1050607488
	goto ayc
ayd:
	Hq = aSr
	goto aye
wH:
	Fn9384(m, l0, l2, cb)
	a = m.M
	bNu = m.ExcPending
	if bNu != 0 {
		goto b
	}
	goto c
wJ:
	bNy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bNz = *(*int32)(unsafe.Add(a, uint32(eu)+48))
	aSB = *(*int32)(unsafe.Add(a, uint32(bNy+bNz*56)+20))
	if aSB == 0 {
		goto cK
	}
	bNA = *(*int32)(unsafe.Add(a, uint32(eu)+64))
	aSC = aSB
	oR = 0
ayf:
	bNB = *(*int32)(unsafe.Add(a, uint32(bNA+oR)))
	if cb == bNB {
		bNC = *(*int32)(unsafe.Add(a, uint32(eu)+56))
		aSE = bNC + oR
		goto wK
	}
	aSD = aSC - 1
	if aSD != 0 {
		aSC = aSD
		oR = oR + 4
		goto ayf
	}
	goto cK
wL:
	aSH = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bNE = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	oS = aSG
ayg:
	a9 = bNE + oS*36
	Hs = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if 0 <= Hs {
		goto ayh
	}
ayi:
	Ht = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if 0 <= Ht {
		goto ayj
	}
ayk:
	Hu = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if 0 <= Hu {
		goto ayl
	}
aym:
	bNI = int32(*(*uint8)(unsafe.Add(a, uint32(aSH+oS*28)+24)))
	if bNI == 137 {
		goto ayn
	}
	aSO = oS + 1
	bNL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bNL) <= uint32(aSO) {
		goto b1
	}
	bNM = int32(*(*uint8)(unsafe.Add(a, uint32(aSH+aSO*28)+24)))
	if bNM != 137 {
		goto b1
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	if 0 <= Hx {
		goto ayo
	}
ayp:
	Hy = *(*int32)(unsafe.Add(a, uint32(a9)+48))
	if 0 <= Hy {
		goto ayq
	}
ayr:
	aSR = *(*int32)(unsafe.Add(a, uint32(a9)+52))
	if aSR < 0 {
		goto b1
	}
	Hz = aSR
ays:
	aSS = l3 + int32(uint32(Hz)>>3)&536870908
	bNP = *(*int32)(unsafe.Add(a, uint32(aSS)))
	*(*int32)(unsafe.Add(a, uint32(aSS))) = int32(int64(bNP) | int64(int32(1)<<(uint(Hz)%32)))
b1:
	bNQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cb != bNQ {
		goto ayt
	}
	aSU = 24
ayu:
	aSV = *(*int32)(unsafe.Add(a, uint32(aSU+a9)))
	if 0 <= aSV {
		oS = aSV
		goto ayg
	}
	goto wM
ayh:
	aSI = l3 + int32(uint32(Hs)>>3)&536870908
	bNF = *(*int32)(unsafe.Add(a, uint32(aSI)))
	*(*int32)(unsafe.Add(a, uint32(aSI))) = int32(int64(bNF) | int64(int32(1)<<(uint(Hs)%32)))
	goto ayi
ayj:
	aSJ = l3 + int32(uint32(Ht)>>3)&536870908
	bNG = *(*int32)(unsafe.Add(a, uint32(aSJ)))
	*(*int32)(unsafe.Add(a, uint32(aSJ))) = int32(int64(bNG) | int64(int32(1)<<(uint(Ht)%32)))
	goto ayk
ayl:
	aSK = l3 + int32(uint32(Hu)>>3)&536870908
	bNH = *(*int32)(unsafe.Add(a, uint32(aSK)))
	*(*int32)(unsafe.Add(a, uint32(aSK))) = int32(int64(bNH) | int64(int32(1)<<(uint(Hu)%32)))
	goto aym
ayn:
	Hv = *(*int32)(unsafe.Add(a, uint32(a9-16)))
	if 0 <= Hv {
		goto ayv
	}
ayw:
	Hw = *(*int32)(unsafe.Add(a, uint32(a9-24)))
	if 0 <= Hw {
		goto ayx
	}
ayy:
	aSN = *(*int32)(unsafe.Add(a, uint32(a9-20)))
	if 0 <= aSN {
		Hz = aSN
		goto ays
	}
	goto b1
ayv:
	aSL = l3 + int32(uint32(Hv)>>3)&536870908
	bNJ = *(*int32)(unsafe.Add(a, uint32(aSL)))
	*(*int32)(unsafe.Add(a, uint32(aSL))) = int32(int64(bNJ) | int64(int32(1)<<(uint(Hv)%32)))
	goto ayw
ayx:
	aSM = l3 + int32(uint32(Hw)>>3)&536870908
	bNK = *(*int32)(unsafe.Add(a, uint32(aSM)))
	*(*int32)(unsafe.Add(a, uint32(aSM))) = int32(int64(bNK) | int64(int32(1)<<(uint(Hw)%32)))
	goto ayy
ayo:
	aSP = l3 + int32(uint32(Hx)>>3)&536870908
	bNN = *(*int32)(unsafe.Add(a, uint32(aSP)))
	*(*int32)(unsafe.Add(a, uint32(aSP))) = int32(int64(bNN) | int64(int32(1)<<(uint(Hx)%32)))
	goto ayp
ayq:
	aSQ = l3 + int32(uint32(Hy)>>3)&536870908
	bNO = *(*int32)(unsafe.Add(a, uint32(aSQ)))
	*(*int32)(unsafe.Add(a, uint32(aSQ))) = int32(int64(bNO) | int64(int32(1)<<(uint(Hy)%32)))
	goto ayr
ayt:
	bNR = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if bNR == cb {
		goto ayz
	}
	aST = 32
ayA:
	aSU = aST
	goto ayu
ayz:
	aST = 28
	goto ayA
wO:
	bOB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bOB&2 != 0 {
		goto ayB
	}
	bOD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bOE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	HM = bOD + bOE<<4
ayC:
	bOF = int32(*(*uint8)(unsafe.Add(a, uint32(HM)+8)))
	if bOF == 6 {
		goto ayD
	}
	aTC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aTC < 0 {
		b = c
		goto a
	}
	o8 = d + aTC*24
	aTD = int32(*(*uint8)(unsafe.Add(a, uint32(o8)+4)))
	bOW = *(*int32)(unsafe.Add(a, uint32(o8)+20))
	if bOW|aTD&2 == 0 {
		b = c
		goto a
	}
	bOX = aTD & 253
	*(*uint8)(unsafe.Add(a, uint32(o8)+4)) = uint8(bOX)
	*(*int32)(unsafe.Add(a, uint32(o8)+20)) = 0
	bOY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bOY)
	a = m.M
	b = c
	goto a
wN:
	bNT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch bNT&15 - 1 {
	case 0:
		goto ayE
	case 1:
		goto ayF
	case 2:
		goto ayG
	default:
	}
	aTs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aTs < 0 {
		b = c
		goto a
	}
	o4 = d + aTs*24
	aTt = int32(*(*uint8)(unsafe.Add(a, uint32(o4)+4)))
	bOy = *(*int32)(unsafe.Add(a, uint32(o4)+20))
	if bOy|aTt&2 == 0 {
		b = c
		goto a
	}
	bOz = aTt & 253
	*(*uint8)(unsafe.Add(a, uint32(o4)+4)) = uint8(bOz)
	*(*int32)(unsafe.Add(a, uint32(o4)+20)) = 0
	bOA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bOA)
	a = m.M
	b = c
	goto a
ayG:
	o2 = *(*int32)(unsafe.Add(a, uint32(hs)))
	if o2 == 0 {
		goto ayH
	}
	HL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bOu = int32(*(*uint8)(unsafe.Add(a, uint32(o2)+16)))
	if bOu&32 == 0 {
		Km = HL
		goto eS
	}
	if HL < 0 {
		b = c
		goto a
	}
	o3 = d + HL*24
	aTr = int32(*(*uint8)(unsafe.Add(a, uint32(o3)+4)))
	bOv = *(*int32)(unsafe.Add(a, uint32(o3)+20))
	if base.B2i32(aTr&2 == 0)&base.B2i32(o2 == bOv) != 0 {
		b = c
		goto a
	}
	bOw = aTr & 253
	*(*uint8)(unsafe.Add(a, uint32(o3)+4)) = uint8(bOw)
	*(*int32)(unsafe.Add(a, uint32(o3)+20)) = o2
	bOx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bOx)
	a = m.M
	b = c
	goto a
ayF:
	HJ = *(*int32)(unsafe.Add(a, uint32(hs)))
	if HJ == 0 {
		goto ev
	}
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+8))
	if HK == 0 {
		goto ev
	}
	bOm = int32(*(*uint8)(unsafe.Add(a, uint32(HJ)+16)))
	if bOm&8 == 0 {
		goto ev
	}
	aTn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aTn < 0 {
		b = c
		goto a
	}
	o0 = d + aTn*24
	aTo = int32(*(*uint8)(unsafe.Add(a, uint32(o0)+4)))
	bOn = *(*int32)(unsafe.Add(a, uint32(o0)+20))
	if base.B2i32(aTo&2 == 0)&base.B2i32(HK == bOn) != 0 {
		b = c
		goto a
	}
	bOo = aTo & 253
	*(*uint8)(unsafe.Add(a, uint32(o0)+4)) = uint8(bOo)
	*(*int32)(unsafe.Add(a, uint32(o0)+20)) = HK
	bOp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bOp)
	a = m.M
	b = c
	goto a
ayE:
	oU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	HA = *(*int32)(unsafe.Add(a, uint32(hs)))
	if HA != 0 {
		goto ayI
	}
	if oU < 0 {
		b = c
		goto a
	}
	oZ = d + oU*24
	aTm = int32(*(*uint8)(unsafe.Add(a, uint32(oZ)+4)))
	bOj = *(*int32)(unsafe.Add(a, uint32(oZ)+20))
	if bOj|aTm&2 == 0 {
		b = c
		goto a
	}
	bOk = aTm & 253
	*(*uint8)(unsafe.Add(a, uint32(oZ)+4)) = uint8(bOk)
	*(*int32)(unsafe.Add(a, uint32(oZ)+20)) = 0
	bOl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bOl)
	a = m.M
	b = c
	goto a
ayI:
	if oU < 0 {
		b = c
		goto a
	}
	oV = d + oU*24
	aSW = int32(*(*uint8)(unsafe.Add(a, uint32(oV)+4)))
	bNU = *(*int32)(unsafe.Add(a, uint32(oV)+20))
	if base.B2i32(aSW&2 == 0)&base.B2i32(HA == bNU) != 0 {
		b = c
		goto a
	}
	bNV = aSW & 253
	*(*uint8)(unsafe.Add(a, uint32(oV)+4)) = uint8(bNV)
	*(*int32)(unsafe.Add(a, uint32(oV)+20)) = HA
	oW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bNW = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aSX = bNW + oW<<5
	aSY = *(*int32)(unsafe.Add(a, uint32(aSX)+20))
	if aSY == 0 {
		goto ew
	}
	ev = aSY
ayJ:
	aSZ = *(*int32)(unsafe.Add(a, uint32(ev)+44))
	aS0 = l3 + int32(uint32(aSZ)>>3)&536870908
	bNX = *(*int32)(unsafe.Add(a, uint32(aS0)))
	*(*int32)(unsafe.Add(a, uint32(aS0))) = int32(int64(bNX) | int64(int32(1)<<(uint(aSZ)%32)))
	bNY = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if bNY < 0 {
		goto ayK
	}
	bN4 = *(*int32)(unsafe.Add(a, uint32(ev)+56))
	aS4 = bN4
ayL:
	aS5 = *(*int32)(unsafe.Add(a, uint32(aS4)))
	if aS5 != 0 {
		ev = aS5
		goto ayJ
	}
ew:
	aS6 = *(*int32)(unsafe.Add(a, uint32(aSX)+12))
	if 0 <= aS6 {
		goto ayM
	}
ayN:
	b = c
	goto a
ayK:
	bNZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bN0 = *(*int32)(unsafe.Add(a, uint32(ev)+48))
	aS1 = *(*int32)(unsafe.Add(a, uint32(bNZ+bN0*56)+20))
	if aS1 == 0 {
		goto ew
	}
	bN1 = *(*int32)(unsafe.Add(a, uint32(ev)+64))
	aS2 = aS1
	oX = 0
ayO:
	bN2 = *(*int32)(unsafe.Add(a, uint32(bN1+oX)))
	if oW == bN2 {
		bN3 = *(*int32)(unsafe.Add(a, uint32(ev)+56))
		aS4 = bN3 + oX
		goto ayL
	}
	aS3 = aS2 - 1
	if aS3 != 0 {
		aS2 = aS3
		oX = oX + 4
		goto ayO
	}
	goto ew
ayM:
	aS7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bN5 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	oY = aS6
ayP:
	ba = bN5 + oY*36
	HB = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if 0 <= HB {
		goto ayQ
	}
ayR:
	HC = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if 0 <= HC {
		goto ayS
	}
ayT:
	HD = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if 0 <= HD {
		goto ayU
	}
ayV:
	bN9 = int32(*(*uint8)(unsafe.Add(a, uint32(aS7+oY*28)+24)))
	if bN9 == 137 {
		goto ayW
	}
	aTe = oY + 1
	bOc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(bOc) <= uint32(aTe) {
		goto b2
	}
	bOd = int32(*(*uint8)(unsafe.Add(a, uint32(aS7+aTe*28)+24)))
	if bOd != 137 {
		goto b2
	}
	HG = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if 0 <= HG {
		goto ayX
	}
ayY:
	HH = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	if 0 <= HH {
		goto ayZ
	}
ay0:
	aTh = *(*int32)(unsafe.Add(a, uint32(ba)+52))
	if aTh < 0 {
		goto b2
	}
	HI = aTh
ay1:
	aTi = l3 + int32(uint32(HI)>>3)&536870908
	bOg = *(*int32)(unsafe.Add(a, uint32(aTi)))
	*(*int32)(unsafe.Add(a, uint32(aTi))) = int32(int64(bOg) | int64(int32(1)<<(uint(HI)%32)))
b2:
	bOh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if oW != bOh {
		goto ay2
	}
	aTk = 24
ay3:
	aTl = *(*int32)(unsafe.Add(a, uint32(aTk+ba)))
	if 0 <= aTl {
		oY = aTl
		goto ayP
	}
	goto ayN
ayQ:
	aS8 = l3 + int32(uint32(HB)>>3)&536870908
	bN6 = *(*int32)(unsafe.Add(a, uint32(aS8)))
	*(*int32)(unsafe.Add(a, uint32(aS8))) = int32(int64(bN6) | int64(int32(1)<<(uint(HB)%32)))
	goto ayR
ayS:
	aS9 = l3 + int32(uint32(HC)>>3)&536870908
	bN7 = *(*int32)(unsafe.Add(a, uint32(aS9)))
	*(*int32)(unsafe.Add(a, uint32(aS9))) = int32(int64(bN7) | int64(int32(1)<<(uint(HC)%32)))
	goto ayT
ayU:
	aTa = l3 + int32(uint32(HD)>>3)&536870908
	bN8 = *(*int32)(unsafe.Add(a, uint32(aTa)))
	*(*int32)(unsafe.Add(a, uint32(aTa))) = int32(int64(bN8) | int64(int32(1)<<(uint(HD)%32)))
	goto ayV
ayW:
	HE = *(*int32)(unsafe.Add(a, uint32(ba-16)))
	if 0 <= HE {
		goto ay4
	}
ay5:
	HF = *(*int32)(unsafe.Add(a, uint32(ba-24)))
	if 0 <= HF {
		goto ay6
	}
ay7:
	aTd = *(*int32)(unsafe.Add(a, uint32(ba-20)))
	if 0 <= aTd {
		HI = aTd
		goto ay1
	}
	goto b2
ay4:
	aTb = l3 + int32(uint32(HE)>>3)&536870908
	bOa = *(*int32)(unsafe.Add(a, uint32(aTb)))
	*(*int32)(unsafe.Add(a, uint32(aTb))) = int32(int64(bOa) | int64(int32(1)<<(uint(HE)%32)))
	goto ay5
ay6:
	aTc = l3 + int32(uint32(HF)>>3)&536870908
	bOb = *(*int32)(unsafe.Add(a, uint32(aTc)))
	*(*int32)(unsafe.Add(a, uint32(aTc))) = int32(int64(bOb) | int64(int32(1)<<(uint(HF)%32)))
	goto ay7
ayX:
	aTf = l3 + int32(uint32(HG)>>3)&536870908
	bOe = *(*int32)(unsafe.Add(a, uint32(aTf)))
	*(*int32)(unsafe.Add(a, uint32(aTf))) = int32(int64(bOe) | int64(int32(1)<<(uint(HG)%32)))
	goto ayY
ayZ:
	aTg = l3 + int32(uint32(HH)>>3)&536870908
	bOf = *(*int32)(unsafe.Add(a, uint32(aTg)))
	*(*int32)(unsafe.Add(a, uint32(aTg))) = int32(int64(bOf) | int64(int32(1)<<(uint(HH)%32)))
	goto ay0
ay2:
	bOi = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if bOi == oW {
		goto ay8
	}
	aTj = 32
ay9:
	aTk = aTj
	goto ay3
ay8:
	aTj = 28
	goto ay9
ev:
	aTp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aTp < 0 {
		b = c
		goto a
	}
	o1 = d + aTp*24
	aTq = int32(*(*uint8)(unsafe.Add(a, uint32(o1)+4)))
	bOq = *(*int32)(unsafe.Add(a, uint32(o1)+20))
	if bOq|aTq&2 == 0 {
		b = c
		goto a
	}
	bOr = aTq & 253
	*(*uint8)(unsafe.Add(a, uint32(o1)+4)) = uint8(bOr)
	*(*int32)(unsafe.Add(a, uint32(o1)+20)) = 0
	bOs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bOs)
	a = m.M
	b = c
	goto a
ayH:
	bOt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Km = bOt
	goto eS
ayB:
	bOC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	HM = bOC
	goto ayC
ayD:
	o5 = *(*int32)(unsafe.Add(a, uint32(HM)+16))
	if l1 == 0 {
		goto fY
	}
	aTu = Fn11331(m, l1+204, o5)
	a = m.M
	if aTu == 0 {
		goto fY
	}
	bOG = *(*int32)(unsafe.Add(a, uint32(aTu)))
	o6 = bOG
aza:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = o6
	aTA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aTA < 0 {
		b = c
		goto a
	}
	o7 = d + aTA*24
	aTB = int32(*(*uint8)(unsafe.Add(a, uint32(o7)+4)))
	bOT = *(*int32)(unsafe.Add(a, uint32(o7)+20))
	if base.B2i32(aTB&2 == 0)&base.B2i32(o6 == bOT) != 0 {
		b = c
		goto a
	}
	bOU = aTB & 253
	*(*uint8)(unsafe.Add(a, uint32(o7)+4)) = uint8(bOU)
	*(*int32)(unsafe.Add(a, uint32(o7)+20)) = o6
	bOV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bOV)
	a = m.M
	b = c
	goto a
fY:
	bOH = *(*int32)(unsafe.Add(a, _consts[7]))
	HN = Fn11331(m, bOH, o5)
	a = m.M
	if HN == 0 {
		goto ex
	}
	if l0 != 0 {
		goto azb
	}
	aTv = 0
azc:
	gf = *(*int32)(unsafe.Add(a, uint32(HN)))
	bOJ = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+17)))
	if bOJ&4 != 0 {
		goto azd
	}
aze:
	bOP = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	if bOP != 2 {
		cu = gf
		goto t
	}
	aTw = *(*int32)(unsafe.Add(a, uint32(gf)+320))
	if aTw == 0 {
		goto ex
	}
	if aTw == aTv {
		cu = gf
		goto t
	}
ex:
	iT = 0
	if l0 == iT {
		cu = iT
		goto t
	}
	aTx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aTx == 0 {
		cu = iT
		goto t
	}
	aTy = *(*int32)(unsafe.Add(a, uint32(aTx)+4))
	bOQ = *(*int32)(unsafe.Add(a, uint32(aTy)+12))
	HO = *(*int32)(unsafe.Add(a, uint32(o5)+12))
	if bOQ != HO {
		cu = iT
		goto t
	}
	aTz = 16
	bOR = Fn11678(m, aTy+aTz, HO, o5+aTz, HO)
	a = m.M
	if bOR != 0 {
		cu = iT
		goto t
	}
	bOS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cu = bOS
t:
	o6 = cu
	goto aza
azb:
	bOI = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aTv = bOI
	goto azc
azd:
	bOK = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if bOK&16 != 0 {
		goto ex
	}
	bOL = *(*int32)(unsafe.Add(a, _consts[9]))
	bOM = *(*int32)(unsafe.Add(a, _consts[10]))
	bON = *(*int32)(unsafe.Add(a, uint32(bOM)+16))
	bOO = base.I32_div_s(HN-bON, int32(24))
	if uint32(bOO) < uint32(bOL) {
		cu = gf
		goto t
	}
	goto aze
fe:
	if HS < 0 {
		b = c
		goto a
	}
	pa = d + HS*24
	aTK = int32(*(*uint8)(unsafe.Add(a, uint32(pa)+4)))
	bO7 = *(*int32)(unsafe.Add(a, uint32(pa)+20))
	if bO7|aTK&2 == 0 {
		b = c
		goto a
	}
	bO8 = aTK & 253
	*(*uint8)(unsafe.Add(a, uint32(pa)+4)) = uint8(bO8)
	*(*int32)(unsafe.Add(a, uint32(pa)+20)) = 0
	bO9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bO9)
	a = m.M
	b = c
	goto a
cL:
	bO6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	HS = bO6
	goto fe
wP:
	aTI = base.B2i32(o9 == bO3)
	goto wQ
wR:
	aTJ = 2
	goto wS
wx:
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if pb == 0 {
		goto y
	}
	bPi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if bPi&16 != 0 {
		goto y
	}
	aTL = *(*int32)(unsafe.Add(a, uint32(pb)+16))
	if aTL&2 != 0 {
		goto y
	}
	bPj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch bPj&15 - 1 {
	case 0:
		HU = pb
		goto fc
	default:
		goto y
	case 2:
		goto azf
	}
wy:
	bPb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bPb&2 != 0 {
		goto azg
	}
	bPd = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bPe = *(*int32)(unsafe.Add(a, uint32(g)+4))
	HT = bPd + bPe<<4
azh:
	bPf = int32(*(*uint8)(unsafe.Add(a, uint32(HT)+8)))
	if bPf != 6 {
		goto y
	}
	bPg = *(*int32)(unsafe.Add(a, uint32(HT)+16))
	bPh = Fn9414(m, l1, l0, bPg)
	a = m.M
	ew = bPh
	goto wz
azg:
	bPc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	HT = bPc
	goto azh
azf:
	if aTL&32 != 0 {
		HU = pb
		goto fc
	}
	goto y
wA:
	aTM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aTM < 0 {
		hj = ew
		goto ax
	}
	pc = d + aTM*24
	aTN = int32(*(*uint8)(unsafe.Add(a, uint32(pc)+4)))
	bPk = *(*int32)(unsafe.Add(a, uint32(pc)+20))
	if base.B2i32(aTN&2 == 0)&base.B2i32(ew == bPk) != 0 {
		hj = ew
		goto ax
	}
	bPl = aTN & 253
	*(*uint8)(unsafe.Add(a, uint32(pc)+4)) = uint8(bPl)
	*(*int32)(unsafe.Add(a, uint32(pc)+20)) = ew
	bPm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bPm)
	a = m.M
	hj = ew
	goto ax
cI:
	HY = -1073741568
	aTW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aTW < 0 {
		cB = HY
		goto p
	}
	pg = d + aTW*24
	aTX = int32(*(*uint8)(unsafe.Add(a, uint32(pg)+4)))
	bPv = *(*int32)(unsafe.Add(a, uint32(pg)+20))
	if bPv|aTX&2 == 0 {
		cB = HY
		goto p
	}
	bPw = aTX & 253
	*(*uint8)(unsafe.Add(a, uint32(pg)+4)) = uint8(bPw)
	*(*int32)(unsafe.Add(a, uint32(pg)+20)) = 0
	bPx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bPx)
	a = m.M
	cB = HY
	goto p
wB:
	aTT = base.B2i32(pd == bPp)
	goto wC
wD:
	aTU = 2
	goto wE
wq:
	aTZ = d + gg*24
	aT0 = *(*int32)(unsafe.Add(a, uint32(aTZ)))
	bPA = int32(*(*uint8)(unsafe.Add(a, uint32(aTY)+28)))
	aT1 = 2
	aT2 = int32(uint32(bPA)>>(uint(aT1)%32)) & 3
	if aT2 == aT1 {
		goto azi
	}
	aT3 = -520093697
azj:
	if aT2 != 0 {
		goto azk
	}
	HZ = -1073741568
azl:
	if aT0 != HZ {
		H0 = HZ
		aT7 = aTZ
		aT8 = aT0
		goto wr
	}
	goto cG
azi:
	aT3 = -1067384448
	goto azj
azk:
	HZ = aT3
	goto azl
ws:
	Fn9384(m, l0, l2, gg)
	a = m.M
	bPB = m.ExcPending
	if bPB != 0 {
		goto b
	}
	goto c
fb:
	if H4 < 0 {
		b = c
		goto a
	}
	pi = d + H4*24
	aUf = int32(*(*uint8)(unsafe.Add(a, uint32(pi)+4)))
	bPK = *(*int32)(unsafe.Add(a, uint32(pi)+20))
	if bPK|aUf&2 == 0 {
		b = c
		goto a
	}
	bPL = aUf & 253
	*(*uint8)(unsafe.Add(a, uint32(pi)+4)) = uint8(bPL)
	*(*int32)(unsafe.Add(a, uint32(pi)+20)) = 0
	bPM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bPM)
	a = m.M
	b = c
	goto a
cH:
	bPJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H4 = bPJ
	goto fb
wt:
	aUd = base.B2i32(ph == bPG)
	goto wu
wv:
	aUe = 2
	goto ww
vY:
	aUg = 1026
	goto vZ
v0:
	iX = aUh | -520094722
	goto v1
v2:
	aUi = iX | -2147483648
	goto v3
v4:
	gi = iX
	goto v5
v6:
	aUl = d + gh*24
	aUm = *(*int32)(unsafe.Add(a, uint32(aUl)))
	bPQ = int32(*(*uint8)(unsafe.Add(a, uint32(aUj)+28)))
	aUn = 2
	aUo = int32(uint32(bPQ)>>(uint(aUn)%32)) & 3
	if aUo == aUn {
		goto azm
	}
	aUp = -520093697
azn:
	if aUo != 0 {
		goto azo
	}
	aUq = 0
azp:
	if gi&-2147482624 != 0 {
		goto azq
	}
	pj = gi
azr:
	aUr = pj | -2147483648
	aUs = 1073741888
	if pj&aUs == aUs {
		goto azs
	}
	H5 = pj
azt:
	aUt = 1073742080
	if H5&aUt == aUt {
		goto azu
	}
	aUu = H5
azv:
	aUv = aUq | aUu
	if aUm != aUv {
		H6 = aUv
		aUy = aUm
		aUz = aUl
		goto v7
	}
	goto cE
azm:
	aUp = -1067384704
	goto azn
azo:
	aUq = aUp
	goto azp
azq:
	pj = gi | -1073741824
	goto azr
azs:
	H5 = aUr
	goto azt
azu:
	aUu = aUr
	goto azv
v8:
	Fn9384(m, l0, l2, gh)
	a = m.M
	bPR = m.ExcPending
	if bPR != 0 {
		goto b
	}
	goto c
v9:
	bPT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	if bPT == 1 {
		goto azw
	}
	aUC = -486539265
	aUD = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aUD == 0 {
		cv = aUC
		goto O
	}
	aUE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aUE < 0 {
		cv = aUC
		goto O
	}
	bP0 = *(*int32)(unsafe.Add(a, uint32(aUD+aUE*24)))
	cv = bP0
O:
	bP1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	aUH = cv
	aUI = bP1
	pl = cv | 1073741952
	goto wc
azw:
	bPU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bPU&2 != 0 {
		goto azx
	}
	bPW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bPX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	pk = bPW + bPX<<4
azy:
	H7 = int32(*(*uint8)(unsafe.Add(a, uint32(pk)+8)))
	switch H7 - 7 {
	case 0:
		goto azz
	default:
	case 4:
		cv = -521143298
		goto O
	}
	aUA = int32(1) << (uint(H7) % 32)
	bPZ = int32(*(*uint8)(unsafe.Add(a, uint32(pk)+9)))
	if bPZ != 0 {
		goto azA
	}
	if H7 == 6 {
		goto azB
	}
	aUB = aUA
azC:
	cv = aUB
	goto O
azz:
	bPY = Fn9382(m, pk)
	a = m.M
	cv = bPY
	goto O
azx:
	bPV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	pk = bPV
	goto azy
azA:
	cv = int32(int64(aUA) | int64(int32(-1073741824)))
	goto O
azB:
	aUB = -2147483584
	goto azC
wa:
	aUG = 1073741952
	goto wb
wd:
	aUK = 0
	goto we
wf:
	aUM = aUL | 2095104
	goto wg
wh:
	iY = aUN | -520094722
	goto wi
wj:
	aUO = iY | -2147483648
	goto wk
wl:
	gk = iY
	goto wm
wn:
	aUR = d + gj*24
	aUS = *(*int32)(unsafe.Add(a, uint32(aUR)))
	bP6 = int32(*(*uint8)(unsafe.Add(a, uint32(aUP)+28)))
	aUT = 2
	aUU = int32(uint32(bP6)>>(uint(aUT)%32)) & 3
	if aUU == aUT {
		goto azD
	}
	aUV = -520093697
azE:
	if aUU != 0 {
		goto azF
	}
	aUW = 0
azG:
	if gk&-2147482624 != 0 {
		goto azH
	}
	pn = gk
azI:
	aUX = pn | -2147483648
	aUY = 1073741888
	if pn&aUY == aUY {
		goto azJ
	}
	H8 = pn
azK:
	aUZ = 1073742080
	if H8&aUZ == aUZ {
		goto azL
	}
	aU0 = H8
azM:
	aU1 = aUW | aU0
	if aUS != aU1 {
		H9 = aU1
		aU4 = aUS
		aU5 = aUR
		goto wo
	}
	b = c
	goto a
azD:
	aUV = -1067384704
	goto azE
azF:
	aUW = aUV
	goto azG
azH:
	pn = gk | -1073741824
	goto azI
azJ:
	H8 = aUX
	goto azK
azL:
	aU0 = aUX
	goto azM
wp:
	Fn9384(m, l0, l2, gj)
	a = m.M
	bP7 = m.ExcPending
	if bP7 != 0 {
		goto b
	}
	goto c
vL:
	if po&538968064 != 0 {
		goto azN
	}
	aU6 = 4194304
azO:
	if po&12582912 != 0 {
		goto azP
	}
	aU7 = 6291456
azQ:
	aU8 = aU7 | po
	goto vM
azN:
	aU6 = 6291456
	goto azO
azP:
	aU7 = aU6
	goto azQ
vN:
	Ia = aU9 | 552597504
	goto vO
vP:
	iZ = aVa | -520094722
	goto vQ
vR:
	aVb = iZ | -2147483648
	goto vS
vT:
	gm = iZ
	goto vU
vV:
	aVe = d + gl*24
	aVf = *(*int32)(unsafe.Add(a, uint32(aVe)))
	bQa = int32(*(*uint8)(unsafe.Add(a, uint32(aVc)+28)))
	aVg = 2
	aVh = int32(uint32(bQa)>>(uint(aVg)%32)) & 3
	if aVh == aVg {
		goto azR
	}
	aVi = -520093697
azS:
	if aVh != 0 {
		goto azT
	}
	aVj = 0
azU:
	if gm&-2147482624 != 0 {
		goto azV
	}
	pp = gm
azW:
	aVk = pp | -2147483648
	aVl = 1073741888
	if pp&aVl == aVl {
		goto azX
	}
	Ib = pp
azY:
	aVm = 1073742080
	if Ib&aVm == aVm {
		goto azZ
	}
	aVn = Ib
az0:
	aVo = aVj | aVn
	if aVf != aVo {
		Ic = aVo
		aVr = aVf
		aVs = aVe
		goto vW
	}
	b = c
	goto a
azR:
	aVi = -1067384704
	goto azS
azT:
	aVj = aVi
	goto azU
azV:
	pp = gm | -1073741824
	goto azW
azX:
	Ib = aVk
	goto azY
azZ:
	aVn = aVk
	goto az0
vX:
	Fn9384(m, l0, l2, gl)
	a = m.M
	bQb = m.ExcPending
	if bQb != 0 {
		goto b
	}
	goto c
vC:
	i0 = 1
	goto vD
vE:
	aVt = i0 | -2147483648
	goto vF
vG:
	gp = i0
	goto vH
vI:
	aVw = d + gn*24
	aVx = *(*int32)(unsafe.Add(a, uint32(aVw)))
	bQf = int32(*(*uint8)(unsafe.Add(a, uint32(aVu)+28)))
	aVy = 2
	aVz = int32(uint32(bQf)>>(uint(aVy)%32)) & 3
	if aVz == aVy {
		goto az1
	}
	aVA = -520093697
az2:
	if aVz != 0 {
		goto az3
	}
	aVB = 0
az4:
	if gp&-2147482624 != 0 {
		goto az5
	}
	pq = gp
az6:
	aVC = pq | -2147483648
	aVD = 1073741888
	if pq&aVD == aVD {
		goto az7
	}
	Id = pq
az8:
	aVE = 1073742080
	if Id&aVE == aVE {
		goto az9
	}
	aVF = Id
aAa:
	aVG = aVB | aVF
	if aVx != aVG {
		Ie = aVG
		aVJ = aVx
		aVK = aVw
		goto vJ
	}
	b = c
	goto a
az1:
	aVA = -1067384704
	goto az2
az3:
	aVB = aVA
	goto az4
az5:
	pq = gp | -1073741824
	goto az6
az7:
	Id = aVC
	goto az8
az9:
	aVF = aVC
	goto aAa
vK:
	Fn9384(m, l0, l2, gn)
	a = m.M
	bQg = m.ExcPending
	if bQg != 0 {
		goto b
	}
	goto c
vp:
	i1 = aVL | -520094722
	goto vq
vr:
	aVM = i1 | -2147483648
	goto vs
vt:
	gr = i1
	goto vu
vv:
	aVP = d + gq*24
	aVQ = *(*int32)(unsafe.Add(a, uint32(aVP)))
	bQj = int32(*(*uint8)(unsafe.Add(a, uint32(aVN)+28)))
	aVR = 2
	aVS = int32(uint32(bQj)>>(uint(aVR)%32)) & 3
	if aVS == aVR {
		goto aAb
	}
	aVT = -520093697
aAc:
	if aVS != 0 {
		goto aAd
	}
	aVU = 0
aAe:
	if gr&-2147482624 != 0 {
		goto aAf
	}
	pr = gr
aAg:
	aVV = pr | -2147483648
	aVW = 1073741888
	if pr&aVW == aVW {
		goto aAh
	}
	If = pr
aAi:
	aVX = 1073742080
	if If&aVX == aVX {
		goto aAj
	}
	aVY = If
aAk:
	aVZ = aVU | aVY
	if aVQ != aVZ {
		Ig = aVZ
		aV2 = aVQ
		aV3 = aVP
		goto vw
	}
	goto e8
aAb:
	aVT = -1067384704
	goto aAc
aAd:
	aVU = aVT
	goto aAe
aAf:
	pr = gr | -1073741824
	goto aAg
aAh:
	If = aVV
	goto aAi
aAj:
	aVY = aVV
	goto aAk
vx:
	Fn9384(m, l0, l2, gq)
	a = m.M
	bQk = m.ExcPending
	if bQk != 0 {
		goto b
	}
	goto c
e9:
	if Ik < 0 {
		b = c
		goto a
	}
	pt = d + Ik*24
	aWa = int32(*(*uint8)(unsafe.Add(a, uint32(pt)+4)))
	bQt = *(*int32)(unsafe.Add(a, uint32(pt)+20))
	if bQt|aWa&2 == 0 {
		b = c
		goto a
	}
	bQu = aWa & 253
	*(*uint8)(unsafe.Add(a, uint32(pt)+4)) = uint8(bQu)
	*(*int32)(unsafe.Add(a, uint32(pt)+20)) = 0
	bQv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9396(m, l0, l2, l3, bQv)
	a = m.M
	b = c
	goto a
cD:
	bQs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Ik = bQs
	goto e9
vy:
	aV8 = base.B2i32(ps == bQp)
	goto vz
vA:
	aV9 = 2
	goto vB
uU:
	aWb = 1024
	goto uV
uW:
	i3 = aWd | -520094722
	goto uX
uY:
	aWe = i3 | -2147483648
	goto uZ
u0:
	gt = i3
	goto u1
u2:
	aWh = d + gs*24
	aWi = *(*int32)(unsafe.Add(a, uint32(aWh)))
	bQy = int32(*(*uint8)(unsafe.Add(a, uint32(aWf)+28)))
	aWj = 2
	aWk = int32(uint32(bQy)>>(uint(aWj)%32)) & 3
	if aWk == aWj {
		goto aAl
	}
	aWl = -520093697
aAm:
	if aWk != 0 {
		goto aAn
	}
	aWm = 0
aAo:
	if gt&-2147482624 != 0 {
		goto aAp
	}
	pu = gt
aAq:
	aWn = pu | -2147483648
	aWo = 1073741888
	if pu&aWo == aWo {
		goto aAr
	}
	Il = pu
aAs:
	aWp = 1073742080
	if Il&aWp == aWp {
		goto aAt
	}
	aWq = Il
aAu:
	aWr = aWm | aWq
	if aWi != aWr {
		Im = aWr
		aWu = aWi
		aWv = aWh
		goto u3
	}
	goto e5
aAl:
	aWl = -1067384704
	goto aAm
aAn:
	aWm = aWl
	goto aAo
aAp:
	pu = gt | -1073741824
	goto aAq
aAr:
	Il = aWn
	goto aAs
aAt:
	aWq = aWn
	goto aAu
u4:
	Fn9384(m, l0, l2, gs)
	a = m.M
	bQz = m.ExcPending
	if bQz != 0 {
		goto b
	}
	goto c
e6:
	if Iq < 0 {
		goto U
	}
	pw = d + Iq*24
	aWC = int32(*(*uint8)(unsafe.Add(a, uint32(pw)+4)))
	bQH = *(*int32)(unsafe.Add(a, uint32(pw)+20))
	if bQH|aWC&2 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(pw)+20)) = 0
	bQI = aWC & 253
	*(*uint8)(unsafe.Add(a, uint32(pw)+4)) = uint8(bQI)
	goto u9
cA:
	bQG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Iq = bQG
	goto e6
u5:
	aWA = base.B2i32(pv == bQE)
	goto u6
u7:
	aWB = 2
	goto u8
va:
	Ir = f&384 | 1024
	goto vb
vc:
	i5 = aWD | -520094722
	goto vd
ve:
	aWE = i5 | -2147483648
	goto vf
vg:
	gv = i5
	goto vh
vi:
	aWH = d + gu*24
	aWI = *(*int32)(unsafe.Add(a, uint32(aWH)))
	bQN = int32(*(*uint8)(unsafe.Add(a, uint32(aWF)+28)))
	aWJ = 2
	aWK = int32(uint32(bQN)>>(uint(aWJ)%32)) & 3
	if aWK == aWJ {
		goto aAv
	}
	aWL = -520093697
aAw:
	if aWK != 0 {
		goto aAx
	}
	aWM = 0
aAy:
	if gv&-2147482624 != 0 {
		goto aAz
	}
	px = gv
aAA:
	aWN = px | -2147483648
	aWO = 1073741888
	if px&aWO == aWO {
		goto aAB
	}
	Is = px
aAC:
	aWP = 1073742080
	if Is&aWP == aWP {
		goto aAD
	}
	aWQ = Is
aAE:
	aWR = aWM | aWQ
	if aWI != aWR {
		It = aWR
		aWU = aWI
		aWV = aWH
		goto vj
	}
	goto cB
aAv:
	aWL = -1067384704
	goto aAw
aAx:
	aWM = aWL
	goto aAy
aAz:
	px = gv | -1073741824
	goto aAA
aAB:
	Is = aWN
	goto aAC
aAD:
	aWQ = aWN
	goto aAE
vk:
	Fn9384(m, l0, l2, gu)
	a = m.M
	bQO = m.ExcPending
	if bQO != 0 {
		goto b
	}
	goto c
e7:
	if Ix < 0 {
		b = c
		goto a
	}
	pz = d + Ix*24
	aW2 = int32(*(*uint8)(unsafe.Add(a, uint32(pz)+4)))
	bQX = *(*int32)(unsafe.Add(a, uint32(pz)+20))
	if bQX|aW2&2 == 0 {
		b = c
		goto a
	}
	bQY = aW2 & 253
	*(*uint8)(unsafe.Add(a, uint32(pz)+4)) = uint8(bQY)
	*(*int32)(unsafe.Add(a, uint32(pz)+20)) = 0
	bQZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bQZ)
	a = m.M
	b = c
	goto a
cC:
	bQW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Ix = bQW
	goto e7
vl:
	aW0 = base.B2i32(py == bQT)
	goto vm
vn:
	aW1 = 2
	goto vo
ey:
	pB = Iz
	IA = 0
	goto e4
aAF:
	Iy = pA | int32(uint32(f)>>10)&1022
	if Iy&128 != 0 {
		goto aAG
	}
	i7 = Iy
aAH:
	if t == 8 {
		goto aAI
	}
	aW9 = -1073740800
aAJ:
	if f&1048576 != 0 {
		Iz = i7 | aW9
		goto ey
	}
	if i7&960 != 0 {
		goto aAK
	}
	aXa = i7
aAL:
	Iz = aXa
	goto ey
fZ:
	Iz = aW8 | -1593835522
	goto ey
uv:
	if u != 126 {
		goto aAF
	}
	aW8 = pA
	goto fZ
aAM:
	aW7 = 553648126
	if f&128 != 0 {
		aW8 = aW7
		goto fZ
	}
	pB = aW7
	IA = 1
	goto e4
ur:
	if u == 126 {
		goto aAM
	}
	if t != 8 {
		goto aAN
	}
	aW5 = aW3 | -1593836546
aAO:
	pA = aW5
	goto uu
aAN:
	aW5 = -1593835522
	goto aAO
us:
	aW6 = aW3
	goto ut
aAG:
	i7 = Iy | 553646080
	goto aAH
aAI:
	aW9 = -1073741824
	goto aAJ
aAK:
	aXa = i7 | -1073741824
	goto aAL
uw:
	i8 = aXb | -520094722
	goto ux
uy:
	aXc = i8 | -2147483648
	goto uz
uA:
	gx = i8
	goto uB
uC:
	aXf = d + gw*24
	aXg = *(*int32)(unsafe.Add(a, uint32(aXf)))
	bQ2 = int32(*(*uint8)(unsafe.Add(a, uint32(aXd)+28)))
	aXh = 2
	aXi = int32(uint32(bQ2)>>(uint(aXh)%32)) & 3
	if aXi == aXh {
		goto aAP
	}
	aXj = -520093697
aAQ:
	if aXi != 0 {
		goto aAR
	}
	aXk = 0
aAS:
	if gx&-2147482624 != 0 {
		goto aAT
	}
	pC = gx
aAU:
	aXl = pC | -2147483648
	aXm = 1073741888
	if pC&aXm == aXm {
		goto aAV
	}
	IB = pC
aAW:
	aXn = 1073742080
	if IB&aXn == aXn {
		goto aAX
	}
	aXo = IB
aAY:
	aXp = aXk | aXo
	if aXg != aXp {
		IC = aXp
		aXs = aXg
		aXt = aXf
		goto uD
	}
	goto cz
aAP:
	aXj = -1067384704
	goto aAQ
aAR:
	aXk = aXj
	goto aAS
aAT:
	pC = gx | -1073741824
	goto aAU
aAV:
	IB = aXl
	goto aAW
aAX:
	aXo = aXl
	goto aAY
uE:
	Fn9384(m, l0, l2, gw)
	a = m.M
	bQ3 = m.ExcPending
	if bQ3 != 0 {
		goto b
	}
	goto c
uF:
	bQ5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bQ5&2 != 0 {
		goto aAZ
	}
	bQ7 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bQ8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	pD = bQ7 + bQ8<<4
aA0:
	ID = int32(*(*uint8)(unsafe.Add(a, uint32(pD)+8)))
	switch ID - 7 {
	case 0:
		goto aA1
	default:
	case 4:
		cw = -521143298
		goto x
	}
	aXw = int32(1) << (uint(ID) % 32)
	bRa = int32(*(*uint8)(unsafe.Add(a, uint32(pD)+9)))
	if bRa != 0 {
		goto aA2
	}
	if ID == 6 {
		goto aA3
	}
	aXx = aXw
aA4:
	cw = aXx
	goto x
aA1:
	bQ9 = Fn9382(m, pD)
	a = m.M
	cw = bQ9
	goto x
aAZ:
	bQ6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	pD = bQ6
	goto aA0
aA2:
	cw = int32(int64(aXw) | int64(int32(-1073741824)))
	goto x
aA3:
	aXx = -2147483584
	goto aA4
uG:
	cw = -486539265
	goto x
uH:
	pE = cw | -520094722
	goto uI
uJ:
	if f&6291456 != 0 {
		goto aA5
	}
	IE = pE
aA6:
	if f&8388608 != 0 {
		goto aA7
	}
	aXz = IE
aA8:
	IF = aXz
	goto uK
aA5:
	IE = pE | 16
	goto aA6
aA7:
	aXz = IE | -2147483584
	goto aA8
uL:
	i9 = aXA | -520094722
	goto uM
uN:
	aXB = i9 | -2147483648
	goto uO
uP:
	gz = i9
	goto uQ
uR:
	aXE = d + gy*24
	aXF = *(*int32)(unsafe.Add(a, uint32(aXE)))
	bRe = int32(*(*uint8)(unsafe.Add(a, uint32(aXC)+28)))
	aXG = 2
	aXH = int32(uint32(bRe)>>(uint(aXG)%32)) & 3
	if aXH == aXG {
		goto aA9
	}
	aXI = -520093697
aBa:
	if aXH != 0 {
		goto aBb
	}
	aXJ = 0
aBc:
	if gz&-2147482624 != 0 {
		goto aBd
	}
	pF = gz
aBe:
	aXK = pF | -2147483648
	aXL = 1073741888
	if pF&aXL == aXL {
		goto aBf
	}
	IG = pF
aBg:
	aXM = 1073742080
	if IG&aXM == aXM {
		goto aBh
	}
	aXN = IG
aBi:
	aXO = aXJ | aXN
	if aXF != aXO {
		IH = aXO
		aXR = aXF
		aXS = aXE
		goto uS
	}
	b = c
	goto a
aA9:
	aXI = -1067384704
	goto aBa
aBb:
	aXJ = aXI
	goto aBc
aBd:
	pF = gz | -1073741824
	goto aBe
aBf:
	IG = aXK
	goto aBg
aBh:
	aXN = aXK
	goto aBi
uT:
	Fn9384(m, l0, l2, gy)
	a = m.M
	bRf = m.ExcPending
	if bRf != 0 {
		goto b
	}
	goto c
uq:
	if int32(1)<<(uint(aX7)%32)&521 == 0 {
		goto eX
	}
	goto eV
tZ:
	aX8 = f<<23&1073741824 | ja
	if f&768 == 0 {
		cc = aX8
		goto q
	}
	cc = aX8 | f&-1073741824
	goto q
t0:
	aXU = ja
	goto t1
t2:
	II = aXU | 1073741952
	goto t3
t4:
	aXX = f & -1073741824
	goto t5
t6:
	if pG != 0 {
		goto aBj
	}
	IK = 0
aBk:
	if f&128 == 0 {
		bn = IK
		goto e3
	}
	if f&538968064 != 0 {
		goto aBl
	}
	aXY = 4194304
aBm:
	if f&12582912 != 0 {
		goto aBn
	}
	aXZ = 6291456
aBo:
	bn = aXZ
	goto e3
aBj:
	IK = 2097152
	goto aBk
aBl:
	aXY = 6291456
	goto aBm
aBn:
	aXZ = IK | aXY
	goto aBo
t7:
	IL = 2097152
	goto t8
t9:
	aX0 = 6291456
	goto ua
ub:
	aX1 = IL | aX0
	goto uc
ud:
	jc = aX2
	goto cy
ue:
	IM = jb | 10485760
	goto uf
ug:
	aX3 = 6291456
	goto uh
ui:
	aX4 = aX3
	goto uj
uk:
	jd = jc | 8388608
	goto ul
um:
	aX5 = jd | 4194304
	goto un
uo:
	aX6 = aX5
	goto up
tP:
	bRh = int32(*(*uint8)(unsafe.Add(a, uint32(pH)+16)))
	IO = bRh & 32
	goto tQ
tR:
	aYb = base.B2i32(pH == bRj)
	goto tS
tT:
	aYc = 2
	goto tU
tV:
	aYe = d + gB*24
	aYf = *(*int32)(unsafe.Add(a, uint32(aYe)))
	bRo = int32(*(*uint8)(unsafe.Add(a, uint32(aYd)+28)))
	aYg = 2
	aYh = int32(uint32(bRo)>>(uint(aYg)%32)) & 3
	if aYh == aYg {
		goto aBp
	}
	aYi = -520093697
aBq:
	if aYh != 0 {
		goto aBr
	}
	IP = -1073741568
aBs:
	if aYf != IP {
		IQ = IP
		aYm = aYe
		aYn = aYf
		goto tW
	}
	b = c
	goto a
aBp:
	aYi = -1067384448
	goto aBq
aBr:
	IP = aYi
	goto aBs
tX:
	Fn9384(m, l0, l2, gB)
	a = m.M
	bRp = m.ExcPending
	if bRp != 0 {
		goto b
	}
	goto c
tr:
	aYp = 2
	goto ts
tt:
	IR = aYp
	goto tu
tv:
	aYq = 0
	goto tw
tx:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	be = -520094722
	goto ty
tz:
	aYu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if f&1073741824 != 0 {
		goto aBt
	}
	aYv = 0
aBu:
	if aYv != 0 {
		jg = be
		goto cv
	}
	if aYu != 0 {
		goto aBv
	}
	aYy = hs
aBw:
	pK = *(*int32)(unsafe.Add(a, uint32(aYy)))
	if pK == 0 {
		cx = be
		goto P
	}
	bRw = *(*int32)(unsafe.Add(a, uint32(pK)+252))
	if bRw != 0 {
		cx = be
		goto P
	}
	bRx = *(*int32)(unsafe.Add(a, uint32(pK)+240))
	bRy = *(*int32)(unsafe.Add(a, uint32(bRx)+20))
	if bRy != 7283 {
		cx = be
		goto P
	}
	bRz = *(*int32)(unsafe.Add(a, uint32(pK)+200))
	if bRz != 0 {
		cx = be
		goto P
	}
	aYz = 1
	bRA = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	IS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aYA = bRA + IS<<5
	aYB = *(*int32)(unsafe.Add(a, uint32(aYA)+12))
	if aYB < 0 {
		jf = aYz
		goto b3
	}
	bRB = *(*int32)(unsafe.Add(a, uint32(aYA)+20))
	if bRB != 0 {
		jf = aYz
		goto b3
	}
	bRC = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	aYC = 36
	je = bRC + aYB*aYC
	if je != e+aYC {
		goto f0
	}
	bRD = *(*int32)(unsafe.Add(a, uint32(je)))
	if IS == bRD {
		goto aBx
	}
aBy:
	bRF = *(*int32)(unsafe.Add(a, uint32(je)+4))
	if bRF != IS {
		goto f0
	}
	aYE = 0
	bRG = *(*int32)(unsafe.Add(a, uint32(je)+28))
	if bRG < aYE {
		jf = aYE
		goto b3
	}
f0:
	jf = 1
b3:
	if jf != 0 {
		goto aBz
	}
	aYF = be & -1073741825
aBA:
	cx = aYF
P:
	if aYs == 91 {
		goto aBB
	}
	aYG = cx
aBC:
	jg = aYG
	goto cv
tA:
	aYt = 33555457
	goto tB
aBt:
	aYv = aYu & 6
	goto aBu
aBv:
	aYw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aYw < 0 {
		cx = be
		goto P
	}
	bRu = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	aYx = bRu + aYw*24
	bRv = int32(*(*uint8)(unsafe.Add(a, uint32(aYx)+4)))
	if bRv&2 != 0 {
		cx = be
		goto P
	}
	aYy = aYx + 20
	goto aBw
aBx:
	aYD = 0
	bRE = *(*int32)(unsafe.Add(a, uint32(je)+24))
	if bRE < aYD {
		jf = aYD
		goto b3
	}
	goto aBy
aBz:
	aYF = be
	goto aBA
aBB:
	aYG = cx | 2
	goto aBC
tC:
	jh = aYH | -520094722
	goto tD
tE:
	aYI = jh | -2147483648
	goto tF
tG:
	gD = jh
	goto tH
tI:
	aYL = d + gC*24
	aYM = *(*int32)(unsafe.Add(a, uint32(aYL)))
	bRJ = int32(*(*uint8)(unsafe.Add(a, uint32(aYJ)+28)))
	aYN = 2
	aYO = int32(uint32(bRJ)>>(uint(aYN)%32)) & 3
	if aYO == aYN {
		goto aBD
	}
	aYP = -520093697
aBE:
	if aYO != 0 {
		goto aBF
	}
	aYQ = 0
aBG:
	if gD&-2147482624 != 0 {
		goto aBH
	}
	pL = gD
aBI:
	aYR = pL | -2147483648
	aYS = 1073741888
	if pL&aYS == aYS {
		goto aBJ
	}
	IT = pL
aBK:
	aYT = 1073742080
	if IT&aYT == aYT {
		goto aBL
	}
	aYU = IT
aBM:
	aYV = aYQ | aYU
	if aYM != aYV {
		IU = aYV
		aYY = aYM
		aYZ = aYL
		goto tJ
	}
	goto cw
aBD:
	aYP = -1067384704
	goto aBE
aBF:
	aYQ = aYP
	goto aBG
aBH:
	pL = gD | -1073741824
	goto aBI
aBJ:
	IT = aYR
	goto aBK
aBL:
	aYU = aYR
	goto aBM
tK:
	Fn9384(m, l0, l2, gC)
	a = m.M
	bRK = m.ExcPending
	if bRK != 0 {
		goto b
	}
	goto c
tL:
	aY3 = 0
	if base.B2i32(aY1 == aY3)^base.B2i32(aY2&2 == aY3) != 0 {
		b = c
		goto a
	}
	goto tM
tN:
	aY4 = 0
	goto tO
s8:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	cy = -520094722
	goto s9
ta:
	bRT = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	pO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aY8 = bRT + pO<<5
	aY9 = *(*int32)(unsafe.Add(a, uint32(aY8)+12))
	if aY9 < 0 {
		ex = cy
		goto an
	}
	bRU = *(*int32)(unsafe.Add(a, uint32(aY8)+20))
	if bRU != 0 {
		ex = cy
		goto an
	}
	bRV = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	aZa = 36
	ji = bRV + aY9*aZa
	if ji != e+aZa {
		ex = cy
		goto an
	}
	bRW = *(*int32)(unsafe.Add(a, uint32(ji)))
	if pO == bRW {
		goto aBN
	}
aBO:
	bRY = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	if bRY != pO {
		ex = cy
		goto an
	}
	bRZ = *(*int32)(unsafe.Add(a, uint32(ji)+28))
	if 0 <= bRZ {
		ex = cy
		goto an
	}
aBP:
	ex = cy & -1073741825
an:
	if aY6 == 176 {
		goto aBQ
	}
	aZb = ex
aBR:
	ey = pO
	IV = aZb
	goto td
tb:
	aY7 = 33555457
	goto tc
aBN:
	bRX = *(*int32)(unsafe.Add(a, uint32(ji)+24))
	if bRX < 0 {
		goto aBP
	}
	goto aBO
aBQ:
	aZb = ex | 2
	goto aBR
te:
	jj = aZc | -520094722
	goto tf
tg:
	aZd = jj | -2147483648
	goto th
ti:
	gE = jj
	goto tj
tk:
	aZg = d + ey*24
	aZh = *(*int32)(unsafe.Add(a, uint32(aZg)))
	bR2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZe)+28)))
	aZi = 2
	aZj = int32(uint32(bR2)>>(uint(aZi)%32)) & 3
	if aZj == aZi {
		goto aBS
	}
	aZk = -520093697
aBT:
	if aZj != 0 {
		goto aBU
	}
	aZl = 0
aBV:
	if gE&-2147482624 != 0 {
		goto aBW
	}
	pP = gE
aBX:
	aZm = pP | -2147483648
	aZn = 1073741888
	if pP&aZn == aZn {
		goto aBY
	}
	IW = pP
aBZ:
	aZo = 1073742080
	if IW&aZo == aZo {
		goto aB0
	}
	aZp = IW
aB1:
	aZq = aZl | aZp
	if aZh != aZq {
		IX = aZq
		aZt = aZh
		aZu = aZg
		goto tl
	}
	goto cu
aBS:
	aZk = -1067384704
	goto aBT
aBU:
	aZl = aZk
	goto aBV
aBW:
	pP = gE | -1073741824
	goto aBX
aBY:
	IW = aZm
	goto aBZ
aB0:
	aZp = aZm
	goto aB1
tm:
	Fn9384(m, l0, l2, ey)
	a = m.M
	bR3 = m.ExcPending
	if bR3 != 0 {
		goto b
	}
	goto c
tn:
	aZy = 0
	if base.B2i32(aZw == aZy)^base.B2i32(aZx&2 == aZy) != 0 {
		b = c
		goto a
	}
	goto to
tp:
	aZz = 0
	goto tq
sH:
	aZA = -520094722
	goto sI
sJ:
	aZB = pS | -2147483648
	goto sK
sL:
	gG = pS
	goto sM
sN:
	aZE = d + gF*24
	aZF = *(*int32)(unsafe.Add(a, uint32(aZE)))
	bSb = int32(*(*uint8)(unsafe.Add(a, uint32(aZC)+28)))
	aZG = 2
	aZH = int32(uint32(bSb)>>(uint(aZG)%32)) & 3
	if aZH == aZG {
		goto aB2
	}
	aZI = -520093697
aB3:
	if aZH != 0 {
		goto aB4
	}
	aZJ = 0
aB5:
	if gG&-2147482624 != 0 {
		goto aB6
	}
	pT = gG
aB7:
	aZK = pT | -2147483648
	aZL = 1073741888
	if pT&aZL == aZL {
		goto aB8
	}
	IZ = pT
aB9:
	aZM = 1073742080
	if IZ&aZM == aZM {
		goto aCa
	}
	aZN = IZ
aCb:
	aZO = aZJ | aZN
	if aZF != aZO {
		I0 = aZO
		aZR = aZF
		aZS = aZE
		goto sO
	}
	goto cs
aB2:
	aZI = -1067384704
	goto aB3
aB4:
	aZJ = aZI
	goto aB5
aB6:
	pT = gG | -1073741824
	goto aB7
aB8:
	IZ = aZK
	goto aB9
aCa:
	aZN = aZK
	goto aCb
sP:
	Fn9384(m, l0, l2, gF)
	a = m.M
	bSc = m.ExcPending
	if bSc != 0 {
		goto b
	}
	goto c
sQ:
	aZT = -520094722
	goto sR
sS:
	aZU = pU | -2147483648
	goto sT
sU:
	gI = pU
	goto sV
sW:
	aZX = d + gH*24
	aZY = *(*int32)(unsafe.Add(a, uint32(aZX)))
	bSh = int32(*(*uint8)(unsafe.Add(a, uint32(aZV)+28)))
	aZZ = 2
	aZ0 = int32(uint32(bSh)>>(uint(aZZ)%32)) & 3
	if aZ0 == aZZ {
		goto aCc
	}
	aZ1 = -520093697
aCd:
	if aZ0 != 0 {
		goto aCe
	}
	aZ2 = 0
aCf:
	if gI&-2147482624 != 0 {
		goto aCg
	}
	pV = gI
aCh:
	aZ3 = pV | -2147483648
	aZ4 = 1073741888
	if pV&aZ4 == aZ4 {
		goto aCi
	}
	I2 = pV
aCj:
	aZ5 = 1073742080
	if I2&aZ5 == aZ5 {
		goto aCk
	}
	aZ6 = I2
aCl:
	aZ7 = aZ2 | aZ6
	if aZY != aZ7 {
		I3 = aZ7
		a0a = aZY
		a0b = aZX
		goto sX
	}
	goto ct
aCc:
	aZ1 = -1067384704
	goto aCd
aCe:
	aZ2 = aZ1
	goto aCf
aCg:
	pV = gI | -1073741824
	goto aCh
aCi:
	I2 = aZ3
	goto aCj
aCk:
	aZ6 = aZ3
	goto aCl
sY:
	Fn9384(m, l0, l2, gH)
	a = m.M
	bSi = m.ExcPending
	if bSi != 0 {
		goto b
	}
	goto c
sZ:
	a0c = -520094722
	goto s0
s1:
	a0d = pW | -2147483648
	goto s2
s3:
	gK = pW
	goto s4
s5:
	a0g = d + gJ*24
	a0h = *(*int32)(unsafe.Add(a, uint32(a0g)))
	bSo = int32(*(*uint8)(unsafe.Add(a, uint32(a0e)+28)))
	a0i = 2
	a0j = int32(uint32(bSo)>>(uint(a0i)%32)) & 3
	if a0j == a0i {
		goto aCm
	}
	a0k = -520093697
aCn:
	if a0j != 0 {
		goto aCo
	}
	a0l = 0
aCp:
	if gK&-2147482624 != 0 {
		goto aCq
	}
	pX = gK
aCr:
	a0m = pX | -2147483648
	a0n = 1073741888
	if pX&a0n == a0n {
		goto aCs
	}
	I5 = pX
aCt:
	a0o = 1073742080
	if I5&a0o == a0o {
		goto aCu
	}
	a0p = I5
aCv:
	a0q = a0l | a0p
	if a0h != a0q {
		I6 = a0q
		a0t = a0h
		a0u = a0g
		goto s6
	}
	goto v
aCm:
	a0k = -1067384704
	goto aCn
aCo:
	a0l = a0k
	goto aCp
aCq:
	pX = gK | -1073741824
	goto aCr
aCs:
	I5 = a0m
	goto aCt
aCu:
	a0p = a0m
	goto aCv
s7:
	Fn9384(m, l0, l2, gJ)
	a = m.M
	bSp = m.ExcPending
	if bSp != 0 {
		goto b
	}
	goto c
st:
	bSv = *(*int32)(unsafe.Add(a, uint32(gL)+12))
	if bSv != 0 {
		goto ez
	}
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+8))
	if gM == 0 {
		goto ez
	}
	bSw = 25637068
	I8 = *(*int32)(unsafe.Add(a, _consts[11]))
	a0x = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	bSx = *(*int32)(unsafe.Add(a, _consts[12]))
	a0y = *(*int32)(unsafe.Add(a, uint32(I8+(a0x|bSx)<<2)))
	if a0y == -1 {
		goto aCw
	}
	I9 = a0y + I8
	a0z = *(*int32)(unsafe.Add(a, uint32(I9)+20))
	if a0z == gM {
		Jb = I9
		goto f1
	}
	pZ = I9
	p0 = a0z
aCx:
	bSy = *(*int32)(unsafe.Add(a, uint32(pZ)+16))
	if bSy != a0x {
		goto eA
	}
	if p0 == 0 {
		goto eA
	}
	a0A = *(*int32)(unsafe.Add(a, uint32(p0)+12))
	bSz = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	if a0A != bSz {
		goto eA
	}
	bSA = Fn28009(m, p0+16, gM+16, a0A)
	a = m.M
	if bSA == 0 {
		Jb = pZ
		goto f1
	}
eA:
	a0B = *(*int32)(unsafe.Add(a, uint32(pZ)+12))
	if a0B == -1 {
		goto aCy
	}
	Ja = a0B + I8
	a0C = *(*int32)(unsafe.Add(a, uint32(Ja)+20))
	if a0C != gM {
		pZ = Ja
		p0 = a0C
		goto aCx
	}
	Jb = Ja
f1:
	p1 = Jb
f2:
	if p1 == 0 {
		goto ez
	}
	a0D = *(*int32)(unsafe.Add(a, uint32(p1)))
	a0E = *(*int32)(unsafe.Add(a, uint32(a0D)+12))
	if a0E != 0 {
		goto aCz
	}
	a0F = *(*int32)(unsafe.Add(a, uint32(a0D)+8))
	Jc = a0F<<22&536870912 | a0F
aCA:
	if Jc != 0 {
		jl = Jc
		goto az
	}
ez:
	bSD = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+27)))
	bSE = Fn9390(m, gL, jk, pY, (bSD^-1)&1)
	a = m.M
	bSF = m.ExcPending
	if bSF != 0 {
		goto b
	}
	Je = bSE
	goto sv
aCw:
	p1 = 0
	goto f2
aCy:
	p1 = 0
	goto f2
aCz:
	bSB = m.T0[a0E].(func(*base.Module, int32, int32) int32)(m, ez, l2)
	a = m.M
	bSC = m.ExcPending
	if bSC != 0 {
		goto b
	}
	Jc = bSB
	goto aCA
su:
	Jd = 1
	goto e0
sE:
	Fn9384(m, l0, l2, gN)
	a = m.M
	bSW = m.ExcPending
	if bSW != 0 {
		goto b
	}
	goto c
sw:
	jm = a0I | -520094722
	goto sx
sy:
	a0J = jm | -2147483648
	goto sz
sA:
	gO = jm
	goto sB
sC:
	a0M = d + gN*24
	a0N = *(*int32)(unsafe.Add(a, uint32(a0M)))
	bSQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0K)+28)))
	a0O = 2
	a0P = int32(uint32(bSQ)>>(uint(a0O)%32)) & 3
	if a0P == a0O {
		goto aCB
	}
	a0Q = -520093697
aCC:
	if a0P != 0 {
		goto aCD
	}
	a0R = 0
aCE:
	if gO&-2147482624 != 0 {
		goto aCF
	}
	p4 = gO
aCG:
	a0S = p4 | -2147483648
	a0T = 1073741888
	if p4&a0T == a0T {
		goto aCH
	}
	Jf = p4
aCI:
	a0U = 1073742080
	if Jf&a0U == a0U {
		goto aCJ
	}
	a0V = Jf
aCK:
	a0W = a0R | a0V
	if a0N != a0W {
		Jg = a0W
		a0Z = a0N
		a00 = a0M
		goto sD
	}
	goto cr
aCB:
	a0Q = -1067384704
	goto aCC
aCD:
	a0R = a0Q
	goto aCE
aCF:
	p4 = gO | -1073741824
	goto aCG
aCH:
	Jf = a0S
	goto aCI
aCJ:
	a0V = a0S
	goto aCK
sF:
	a05 = 2
	goto sG
sq:
	a07 = d + cz*24
	a08 = *(*int32)(unsafe.Add(a, uint32(a07)))
	bSZ = int32(*(*uint8)(unsafe.Add(a, uint32(a06)+28)))
	a09 = 2
	a1a = int32(uint32(bSZ)>>(uint(a09)%32)) & 3
	if a1a == a09 {
		goto aCL
	}
	a1b = -520093697
aCM:
	if a1a != 0 {
		goto aCN
	}
	Jh = -1073741568
aCO:
	if a08 != Jh {
		Ji = Jh
		a1f = a07
		a1g = a08
		goto sr
	}
	Jj = cz
	goto eZ
aCL:
	a1b = -1067384448
	goto aCM
aCN:
	Jh = a1b
	goto aCO
ss:
	Fn9384(m, l0, l2, cz)
	a = m.M
	bS0 = m.ExcPending
	if bS0 != 0 {
		goto b
	}
	goto c
sn:
	a1l = d + gP*24
	a1m = *(*int32)(unsafe.Add(a, uint32(a1l)))
	bS6 = int32(*(*uint8)(unsafe.Add(a, uint32(a1k)+28)))
	if bS6&4 != 0 {
		goto aCP
	}
	Jk = -521143298
aCQ:
	if a1m != Jk {
		Jl = Jk
		a1q = a1l
		a1r = a1m
		goto so
	}
	b = c
	goto a
aCP:
	Jk = -520093697
	goto aCQ
sp:
	Fn9384(m, l0, l2, gP)
	a = m.M
	bS7 = m.ExcPending
	if bS7 != 0 {
		goto b
	}
	goto c
aCR:
	bVS = *(*int64)(unsafe.Add(a, uint32(Jm)+28))
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = bVS
	a1A = Fn9383(m, l1, i+72, i+108)
	a = m.M
	bTd = m.ExcPending
	if bTd != 0 {
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gR < 0 {
		goto eB
	}
	a1B = a1A & -268435457
	if a1A&1024 != 0 {
		goto aCS
	}
	jn = a1B
aCT:
	if jn&1073741824 != 0 {
		goto aCU
	}
	a1C = jn
aCV:
	a1D = h + gR<<5
	a1E = *(*int32)(unsafe.Add(a, uint32(a1D)))
	bTe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bTe) <= uint32(a1E) {
		goto aCW
	}
	gS = a1C
aCX:
	bTf = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a1E < bTf {
		goto aCY
	}
	a1Q = d + gR*24
	a1R = *(*int32)(unsafe.Add(a, uint32(a1Q)))
	if a1R == gS {
		goto eB
	}
	Jq = gS
	a1S = a1R
	a1T = a1Q
aCZ:
	if a1S&(Jq^-1) != 0 {
		goto aC0
	}
	*(*int32)(unsafe.Add(a, uint32(a1T))) = Jq
	Fn9396(m, l0, l2, l3, gR)
	a = m.M
eB:
	p9 = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if p9 == 0 {
		b = c
		goto a
	}
	a1U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a1U < 0 {
		b = c
		goto a
	}
	bTi = *(*int32)(unsafe.Add(a, uint32(p9)+16))
	a1V = bTi & 32
	qa = d + a1U*24
	a1W = int32(*(*uint8)(unsafe.Add(a, uint32(qa)+4)))
	bTj = *(*int32)(unsafe.Add(a, uint32(qa)+20))
	if p9 == bTj {
		goto aC1
	}
aC2:
	if a1V != 0 {
		goto aC3
	}
	a1Y = 2
aC4:
	bTk = a1W&253 | a1Y
	*(*uint8)(unsafe.Add(a, uint32(qa)+4)) = uint8(bTk)
	*(*int32)(unsafe.Add(a, uint32(qa)+20)) = p9
	bTl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bTl)
	a = m.M
	b = c
	goto a
si:
	bS8 = *(*int32)(unsafe.Add(a, uint32(Jm)+32))
	if bS8&33554431 != 0 {
		goto aCR
	}
	goto sj
sk:
	a1t = d + gQ*24
	a1u = *(*int32)(unsafe.Add(a, uint32(a1t)))
	bTb = int32(*(*uint8)(unsafe.Add(a, uint32(a1s)+28)))
	if bTb&4 != 0 {
		goto aC5
	}
	Jn = -521143298
aC6:
	if a1u == Jn {
		b = c
		goto a
	}
	Jo = Jn
	a1y = a1t
	a1z = a1u
	goto sl
aC5:
	Jn = -520093697
	goto aC6
sm:
	*(*int32)(unsafe.Add(a, uint32(a1y))) = Jo
	Fn9396(m, l0, l2, l3, gQ)
	a = m.M
	b = c
	goto a
aCS:
	jn = a1B | -520094722
	goto aCT
aCU:
	a1C = jn | -2147483648
	goto aCV
aCW:
	gS = jn
	goto aCX
aCY:
	a1F = d + gR*24
	a1G = *(*int32)(unsafe.Add(a, uint32(a1F)))
	bTg = int32(*(*uint8)(unsafe.Add(a, uint32(a1D)+28)))
	a1H = 2
	a1I = int32(uint32(bTg)>>(uint(a1H)%32)) & 3
	if a1I == a1H {
		goto aC7
	}
	a1J = -520093697
aC8:
	if a1I != 0 {
		goto aC9
	}
	a1K = 0
aDa:
	if gS&-2147482624 != 0 {
		goto aDb
	}
	p8 = gS
aDc:
	a1L = p8 | -2147483648
	a1M = 1073741888
	if p8&a1M == a1M {
		goto aDd
	}
	Jp = p8
aDe:
	a1N = 1073742080
	if Jp&a1N == a1N {
		goto aDf
	}
	a1O = Jp
aDg:
	a1P = a1K | a1O
	if a1G != a1P {
		Jq = a1P
		a1S = a1G
		a1T = a1F
		goto aCZ
	}
	goto eB
aC7:
	a1J = -1067384704
	goto aC8
aC9:
	a1K = a1J
	goto aDa
aDb:
	p8 = gS | -1073741824
	goto aDc
aDd:
	Jp = a1L
	goto aDe
aDf:
	a1O = a1L
	goto aDg
aC0:
	Fn9384(m, l0, l2, gR)
	a = m.M
	bTh = m.ExcPending
	if bTh != 0 {
		goto b
	}
	goto c
aC1:
	a1X = 0
	if base.B2i32(a1V == a1X)^base.B2i32(a1W&2 == a1X) != 0 {
		b = c
		goto a
	}
	goto aC2
aC3:
	a1Y = 0
	goto aC4
sf:
	a10 = d + gT*24
	a11 = *(*int32)(unsafe.Add(a, uint32(a10)))
	bTo = int32(*(*uint8)(unsafe.Add(a, uint32(a1Z)+28)))
	a12 = 2
	a13 = int32(uint32(bTo)>>(uint(a12)%32)) & 3
	if a13 == a12 {
		goto aDh
	}
	a14 = -520093697
aDi:
	if a13 != 0 {
		goto aDj
	}
	Jr = 16
aDk:
	if a11 != Jr {
		Js = Jr
		a18 = a10
		a19 = a11
		goto sg
	}
	b = c
	goto a
aDh:
	a14 = -1067384688
	goto aDi
aDj:
	Jr = a14
	goto aDk
sh:
	Fn9384(m, l0, l2, gT)
	a = m.M
	bTp = m.ExcPending
	if bTp != 0 {
		goto b
	}
	goto c
sc:
	a2b = d + gU*24
	a2c = *(*int32)(unsafe.Add(a, uint32(a2b)))
	bTs = int32(*(*uint8)(unsafe.Add(a, uint32(a2a)+28)))
	a2d = 2
	a2e = int32(uint32(bTs)>>(uint(a2d)%32)) & 3
	if a2e == a2d {
		goto aDl
	}
	a2f = -520093697
aDm:
	if a2e != 0 {
		goto aDn
	}
	Jt = -533727104
aDo:
	if a2c != Jt {
		Ju = Jt
		a2j = a2b
		a2k = a2c
		goto sd
	}
	b = c
	goto a
aDl:
	a2f = -529532800
	goto aDm
aDn:
	Jt = a2f
	goto aDo
se:
	Fn9384(m, l0, l2, gU)
	a = m.M
	bTt = m.ExcPending
	if bTt != 0 {
		goto b
	}
	goto c
r9:
	a2m = d + gV*24
	a2n = *(*int32)(unsafe.Add(a, uint32(a2m)))
	bTw = int32(*(*uint8)(unsafe.Add(a, uint32(a2l)+28)))
	a2o = 2
	a2p = int32(uint32(bTw)>>(uint(a2o)%32)) & 3
	if a2p == a2o {
		goto aDp
	}
	a2q = -520093697
aDq:
	if a2p != 0 {
		goto aDr
	}
	Jv = -1073741760
aDs:
	if a2n != Jv {
		Jw = Jv
		a2u = a2m
		a2v = a2n
		goto sa
	}
	b = c
	goto a
aDp:
	a2q = -1067384640
	goto aDq
aDr:
	Jv = a2q
	goto aDs
sb:
	Fn9384(m, l0, l2, gV)
	a = m.M
	bTx = m.ExcPending
	if bTx != 0 {
		goto b
	}
	goto c
r6:
	a2x = d + gW*24
	a2y = *(*int32)(unsafe.Add(a, uint32(a2x)))
	bTA = int32(*(*uint8)(unsafe.Add(a, uint32(a2w)+28)))
	a2z = 2
	a2A = int32(uint32(bTA)>>(uint(a2z)%32)) & 3
	if a2A == a2z {
		goto aDt
	}
	a2B = -520093697
aDu:
	if a2A != 0 {
		goto aDv
	}
	Jx = -1073741760
aDw:
	if a2y != Jx {
		Jy = Jx
		a2F = a2x
		a2G = a2y
		goto r7
	}
	b = c
	goto a
aDt:
	a2B = -1067384640
	goto aDu
aDv:
	Jx = a2B
	goto aDw
r8:
	Fn9384(m, l0, l2, gW)
	a = m.M
	bTB = m.ExcPending
	if bTB != 0 {
		goto b
	}
	goto c
rX:
	a2K = 12
	goto rY
rZ:
	Jz = a2K
	goto r0
r1:
	qb = Jz | 4
	goto r2
r3:
	a2M = d + gX*24
	a2N = *(*int32)(unsafe.Add(a, uint32(a2M)))
	bTE = int32(*(*uint8)(unsafe.Add(a, uint32(a2L)+28)))
	a2O = 2
	a2P = int32(uint32(bTE)>>(uint(a2O)%32)) & 3
	if a2P == a2O {
		goto aDx
	}
	a2Q = -520093697
aDy:
	if a2P != 0 {
		goto aDz
	}
	a2R = 0
aDA:
	a2S = a2R | qb
	if a2N != a2S {
		JA = a2S
		a2V = a2N
		a2W = a2M
		goto r4
	}
	b = c
	goto a
aDx:
	a2Q = -1067384704
	goto aDy
aDz:
	a2R = a2Q
	goto aDA
r5:
	Fn9384(m, l0, l2, gX)
	a = m.M
	bTF = m.ExcPending
	if bTF != 0 {
		goto b
	}
	goto c
rU:
	a2Y = d + gY*24
	a2Z = *(*int32)(unsafe.Add(a, uint32(a2Y)))
	bTI = int32(*(*uint8)(unsafe.Add(a, uint32(a2X)+28)))
	a20 = 2
	a21 = int32(uint32(bTI)>>(uint(a20)%32)) & 3
	if a21 == a20 {
		goto aDB
	}
	a22 = -520093697
aDC:
	if a21 != 0 {
		goto aDD
	}
	JB = 12
aDE:
	if a2Z != JB {
		JC = JB
		a26 = a2Y
		a27 = a2Z
		goto rV
	}
	b = c
	goto a
aDB:
	a22 = -1067384692
	goto aDC
aDD:
	JB = a22
	goto aDE
rW:
	Fn9384(m, l0, l2, gY)
	a = m.M
	bTJ = m.ExcPending
	if bTJ != 0 {
		goto b
	}
	goto c
rF:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 0
	jo = f
	a3c = ce
	goto rI
rG:
	a3b = -1
	goto rH
rJ:
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gZ < 0 {
		goto eC
	}
	a3d = jo & -268435457
	if jo&1024 != 0 {
		goto aDF
	}
	jp = a3d
aDG:
	if jp&1073741824 != 0 {
		goto aDH
	}
	a3e = jp
aDI:
	a3f = h + gZ<<5
	a3g = *(*int32)(unsafe.Add(a, uint32(a3f)))
	bTM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bTM) <= uint32(a3g) {
		goto aDJ
	}
	g0 = a3e
aDK:
	bTN = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a3g < bTN {
		goto aDL
	}
	a3s = d + gZ*24
	a3t = *(*int32)(unsafe.Add(a, uint32(a3s)))
	if a3t == g0 {
		goto eC
	}
	JE = g0
	a3u = a3t
	a3v = a3s
aDM:
	if a3u&(JE^-1) != 0 {
		goto aDN
	}
	*(*int32)(unsafe.Add(a, uint32(a3v))) = JE
	Fn9396(m, l0, l2, l3, gZ)
	a = m.M
eC:
	qd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	qe = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if qe != 0 {
		goto aDO
	}
	if qd < 0 {
		b = c
		goto a
	}
	qg = d + qd*24
	a3A = int32(*(*uint8)(unsafe.Add(a, uint32(qg)+4)))
	bTU = *(*int32)(unsafe.Add(a, uint32(qg)+20))
	if bTU|a3A&2 == 0 {
		b = c
		goto a
	}
	bTV = a3A & 253
	*(*uint8)(unsafe.Add(a, uint32(qg)+4)) = uint8(bTV)
	*(*int32)(unsafe.Add(a, uint32(qg)+20)) = 0
	bTW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9396(m, l0, l2, l3, bTW)
	a = m.M
	b = c
	goto a
aDF:
	jp = a3d | -520094722
	goto aDG
aDH:
	a3e = jp | -2147483648
	goto aDI
aDJ:
	g0 = jp
	goto aDK
aDL:
	a3h = d + gZ*24
	a3i = *(*int32)(unsafe.Add(a, uint32(a3h)))
	bTO = int32(*(*uint8)(unsafe.Add(a, uint32(a3f)+28)))
	a3j = 2
	a3k = int32(uint32(bTO)>>(uint(a3j)%32)) & 3
	if a3k == a3j {
		goto aDP
	}
	a3l = -520093697
aDQ:
	if a3k != 0 {
		goto aDR
	}
	a3m = 0
aDS:
	if g0&-2147482624 != 0 {
		goto aDT
	}
	qc = g0
aDU:
	a3n = qc | -2147483648
	a3o = 1073741888
	if qc&a3o == a3o {
		goto aDV
	}
	JD = qc
aDW:
	a3p = 1073742080
	if JD&a3p == a3p {
		goto aDX
	}
	a3q = JD
aDY:
	a3r = a3m | a3q
	if a3i != a3r {
		JE = a3r
		a3u = a3i
		a3v = a3h
		goto aDM
	}
	goto eC
aDP:
	a3l = -1067384704
	goto aDQ
aDR:
	a3m = a3l
	goto aDS
aDT:
	qc = g0 | -1073741824
	goto aDU
aDV:
	JD = a3n
	goto aDW
aDX:
	a3q = a3n
	goto aDY
aDN:
	Fn9384(m, l0, l2, gZ)
	a = m.M
	bTP = m.ExcPending
	if bTP != 0 {
		goto b
	}
	goto c
aDO:
	if qd < 0 {
		b = c
		goto a
	}
	bTQ = *(*int32)(unsafe.Add(a, uint32(qe)+16))
	a3w = bTQ & 32
	qf = d + qd*24
	a3x = int32(*(*uint8)(unsafe.Add(a, uint32(qf)+4)))
	bTR = *(*int32)(unsafe.Add(a, uint32(qf)+20))
	if qe == bTR {
		goto aDZ
	}
aD0:
	if a3w != 0 {
		goto aD1
	}
	a3z = 2
aD2:
	bTS = a3x&253 | a3z
	*(*uint8)(unsafe.Add(a, uint32(qf)+4)) = uint8(bTS)
	*(*int32)(unsafe.Add(a, uint32(qf)+20)) = qe
	bTT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9396(m, l0, l2, l3, bTT)
	a = m.M
	b = c
	goto a
aDZ:
	a3y = 0
	if base.B2i32(a3w == a3y)^base.B2i32(a3x&2 == a3y) != 0 {
		b = c
		goto a
	}
	goto aD0
aD1:
	a3z = 0
	goto aD2
rK:
	jq = a3B | -520094722
	goto rL
rM:
	a3C = jq | -2147483648
	goto rN
rO:
	g2 = jq
	goto rP
rQ:
	a3F = d + g1*24
	a3G = *(*int32)(unsafe.Add(a, uint32(a3F)))
	bTZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3D)+28)))
	a3H = 2
	a3I = int32(uint32(bTZ)>>(uint(a3H)%32)) & 3
	if a3I == a3H {
		goto aD3
	}
	a3J = -520093697
aD4:
	if a3I != 0 {
		goto aD5
	}
	a3K = 0
aD6:
	if g2&-2147482624 != 0 {
		goto aD7
	}
	qh = g2
aD8:
	a3L = qh | -2147483648
	a3M = 1073741888
	if qh&a3M == a3M {
		goto aD9
	}
	JF = qh
aEa:
	a3N = 1073742080
	if JF&a3N == a3N {
		goto aEb
	}
	a3O = JF
aEc:
	a3P = a3K | a3O
	if a3G != a3P {
		JG = a3P
		a3S = a3G
		a3T = a3F
		goto rR
	}
	goto cq
aD3:
	a3J = -1067384704
	goto aD4
aD5:
	a3K = a3J
	goto aD6
aD7:
	qh = g2 | -1073741824
	goto aD8
aD9:
	JF = a3L
	goto aEa
aEb:
	a3O = a3L
	goto aEc
rS:
	Fn9384(m, l0, l2, g1)
	a = m.M
	bT0 = m.ExcPending
	if bT0 != 0 {
		goto b
	}
	goto c
rT:
	if qi < 0 {
		b = c
		goto a
	}
	bT1 = *(*int32)(unsafe.Add(a, uint32(qj)+16))
	a3U = bT1 & 32
	qk = d + qi*24
	a3V = int32(*(*uint8)(unsafe.Add(a, uint32(qk)+4)))
	bT2 = *(*int32)(unsafe.Add(a, uint32(qk)+20))
	if qj == bT2 {
		goto aEd
	}
aEe:
	if a3U != 0 {
		goto aEf
	}
	a3X = 2
aEg:
	bT3 = a3V&253 | a3X
	*(*uint8)(unsafe.Add(a, uint32(qk)+4)) = uint8(bT3)
	*(*int32)(unsafe.Add(a, uint32(qk)+20)) = qj
	bT4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn9396(m, l0, l2, l3, bT4)
	a = m.M
	b = c
	goto a
aEd:
	a3W = 0
	if base.B2i32(a3U == a3W)^base.B2i32(a3V&2 == a3W) != 0 {
		b = c
		goto a
	}
	goto aEe
aEf:
	a3X = 0
	goto aEg
rz:
	a30 = d + g3*24
	a31 = *(*int32)(unsafe.Add(a, uint32(a30)))
	bUa = int32(*(*uint8)(unsafe.Add(a, uint32(a3Z)+28)))
	a32 = 2
	a33 = int32(uint32(bUa)>>(uint(a32)%32)) & 3
	a34 = -520093698
	if a33 != 0 {
		goto aEh
	}
	JH = a34
aEi:
	if a31 != JH {
		JI = JH
		a38 = a30
		a39 = a31
		goto rA
	}
	goto cp
aEh:
	JH = base.B2i32(a33 != a32) | a34
	goto aEi
rB:
	Fn9384(m, l0, l2, g3)
	a = m.M
	bUb = m.ExcPending
	if bUb != 0 {
		goto b
	}
	goto c
rC:
	a4b = d + g4*24
	a4c = *(*int32)(unsafe.Add(a, uint32(a4b)))
	bUe = int32(*(*uint8)(unsafe.Add(a, uint32(a4a)+28)))
	a4d = 2
	a4e = int32(uint32(bUe)>>(uint(a4d)%32)) & 3
	a4f = -520093698
	if a4e != 0 {
		goto aEj
	}
	JJ = a4f
aEk:
	if a4c != JJ {
		JK = JJ
		a4j = a4b
		a4k = a4c
		goto rD
	}
	b = c
	goto a
aEj:
	JJ = base.B2i32(a4e != a4d) | a4f
	goto aEk
rE:
	Fn9384(m, l0, l2, g4)
	a = m.M
	bUf = m.ExcPending
	if bUf != 0 {
		goto b
	}
	goto c
rw:
	a4m = d + g5*24
	a4n = *(*int32)(unsafe.Add(a, uint32(a4m)))
	bUi = int32(*(*uint8)(unsafe.Add(a, uint32(a4l)+28)))
	a4o = 2
	a4p = int32(uint32(bUi)>>(uint(a4o)%32)) & 3
	if a4p == a4o {
		goto aEl
	}
	a4q = -520093697
aEm:
	if a4p != 0 {
		goto aEn
	}
	JL = -1073741760
aEo:
	if a4n != JL {
		JM = JL
		a4u = a4m
		a4v = a4n
		goto rx
	}
	b = c
	goto a
aEl:
	a4q = -1067384640
	goto aEm
aEn:
	JL = a4q
	goto aEo
ry:
	Fn9384(m, l0, l2, g5)
	a = m.M
	bUj = m.ExcPending
	if bUj != 0 {
		goto b
	}
	goto c
rt:
	a4x = d + g6*24
	a4y = *(*int32)(unsafe.Add(a, uint32(a4x)))
	bUm = int32(*(*uint8)(unsafe.Add(a, uint32(a4w)+28)))
	a4z = 2
	a4A = int32(uint32(bUm)>>(uint(a4z)%32)) & 3
	if a4A == a4z {
		goto aEp
	}
	a4B = -520093697
aEq:
	if a4A != 0 {
		goto aEr
	}
	JN = 12
aEs:
	if a4y != JN {
		JO = JN
		a4F = a4x
		a4G = a4y
		goto ru
	}
	b = c
	goto a
aEp:
	a4B = -1067384692
	goto aEq
aEr:
	JN = a4B
	goto aEs
rv:
	Fn9384(m, l0, l2, g6)
	a = m.M
	bUn = m.ExcPending
	if bUn != 0 {
		goto b
	}
	goto c
rq:
	a4I = d + cA*24
	a4J = *(*int32)(unsafe.Add(a, uint32(a4I)))
	bUq = int32(*(*uint8)(unsafe.Add(a, uint32(a4H)+28)))
	a4K = 2
	a4L = int32(uint32(bUq)>>(uint(a4K)%32)) & 3
	if a4L == a4K {
		goto aEt
	}
	a4M = -520093697
aEu:
	if a4L != 0 {
		goto aEv
	}
	JP = -1073741568
aEw:
	if a4J != JP {
		JQ = JP
		a4Q = a4I
		a4R = a4J
		goto rr
	}
	JR = cA
	goto eY
aEt:
	a4M = -1067384448
	goto aEu
aEv:
	JP = a4M
	goto aEw
rs:
	Fn9384(m, l0, l2, cA)
	a = m.M
	bUr = m.ExcPending
	if bUr != 0 {
		goto b
	}
	goto c
rj:
	qn = a4W | -1073741824
	goto rk
rl:
	jr = qn
	goto rm
rn:
	a41 = d + g7*24
	a42 = *(*int32)(unsafe.Add(a, uint32(a41)))
	bUz = int32(*(*uint8)(unsafe.Add(a, uint32(a4Y)+28)))
	a43 = 2
	a44 = int32(uint32(bUz)>>(uint(a43)%32)) & 3
	if a44 == a43 {
		goto aEx
	}
	a45 = -520093697
aEy:
	if a44 != 0 {
		goto aEz
	}
	a46 = 0
aEA:
	a47 = jr | -1073741824
	if a40 != 0 {
		goto aEB
	}
	a48 = a47
aEC:
	if a4X != 0 {
		goto aED
	}
	qo = a48
aEE:
	a49 = qo | -2147483648
	a5a = 1073741888
	if qo&a5a == a5a {
		goto aEF
	}
	JT = qo
aEG:
	a5b = 1073742080
	if JT&a5b == a5b {
		goto aEH
	}
	a5c = JT
aEI:
	a5d = a46 | a5c
	if a42 == a5d {
		b = c
		goto a
	}
	JU = a5d
	a5g = a42
	a5h = a41
	goto ro
aEx:
	a45 = -1067384704
	goto aEy
aEz:
	a46 = a45
	goto aEA
aEB:
	a48 = jr
	goto aEC
aED:
	qo = a47
	goto aEE
aEF:
	JT = a49
	goto aEG
aEH:
	a5c = a49
	goto aEI
rp:
	*(*int32)(unsafe.Add(a, uint32(a5h))) = JU
	Fn9396(m, l0, l2, l3, g7)
	a = m.M
	b = c
	goto a
rg:
	a5j = d + g8*24
	a5k = *(*int32)(unsafe.Add(a, uint32(a5j)))
	bUD = int32(*(*uint8)(unsafe.Add(a, uint32(a5i)+28)))
	a5l = 2
	a5m = int32(uint32(bUD)>>(uint(a5l)%32)) & 3
	if a5m == a5l {
		goto aEJ
	}
	a5n = -520093697
aEK:
	if a5m != 0 {
		goto aEL
	}
	JV = 16
aEM:
	if a5k != JV {
		JW = JV
		a5r = a5j
		a5s = a5k
		goto rh
	}
	b = c
	goto a
aEJ:
	a5n = -1067384688
	goto aEK
aEL:
	JV = a5n
	goto aEM
ri:
	Fn9384(m, l0, l2, g8)
	a = m.M
	bUE = m.ExcPending
	if bUE != 0 {
		goto b
	}
	goto c
rd:
	a5u = d + g9*24
	a5v = *(*int32)(unsafe.Add(a, uint32(a5u)))
	bUH = int32(*(*uint8)(unsafe.Add(a, uint32(a5t)+28)))
	if bUH&4 != 0 {
		goto aEN
	}
	JX = -520095616
aEO:
	if a5v != JX {
		JY = JX
		a5z = a5u
		a5A = a5v
		goto re
	}
	b = c
	goto a
aEN:
	JX = -520093697
	goto aEO
rf:
	Fn9384(m, l0, l2, g9)
	a = m.M
	bUI = m.ExcPending
	if bUI != 0 {
		goto b
	}
	goto c
mH:
	a5C = d + ha*24
	a5D = *(*int32)(unsafe.Add(a, uint32(a5C)))
	bUL = int32(*(*uint8)(unsafe.Add(a, uint32(a5B)+28)))
	a5E = 2
	a5F = int32(uint32(bUL)>>(uint(a5E)%32)) & 3
	a5G = -520093698
	if a5F != 0 {
		goto aEP
	}
	JZ = a5G
aEQ:
	if a5D != JZ {
		J0 = JZ
		a5K = a5D
		a5L = a5C
		goto mI
	}
	goto o
aEP:
	JZ = base.B2i32(a5F != a5E) | a5G
	goto aEQ
mJ:
	Fn9384(m, l0, l2, ha)
	a = m.M
	bUM = m.ExcPending
	if bUM != 0 {
		goto b
	}
	goto c
mK:
	js = -486539266
	goto eQ
mL:
	a5N = d + hb*24
	a5O = *(*int32)(unsafe.Add(a, uint32(a5N)))
	bUR = int32(*(*uint8)(unsafe.Add(a, uint32(a5M)+28)))
	a5P = bUR<<29>>31&1025 | js
	if a5O == a5P {
		b = c
		goto a
	}
	J1 = a5P
	a5S = a5O
	a5T = a5N
	goto mM
mN:
	Fn9384(m, l0, l2, hb)
	a = m.M
	bUS = m.ExcPending
	if bUS != 0 {
		goto b
	}
	goto c
q5:
	qp = bo | bn | 2095104
	goto eW
q6:
	base.Wasm_trap_unreachable()
	for {
	}
q8:
	if bo&16384 != 0 {
		goto aER
	}
	if bo&32768 != 0 {
		goto aES
	}
	a5W = bn | 49152
aET:
	hc = bo | a5W
	goto ay
q7:
	hc = bo | (bn | 2095104)
	goto ay
aER:
	hc = bo | (bn | 32768)
	goto ay
aES:
	a5W = 0
	goto aET
q9:
	bUW = *(*int32)(unsafe.Add(a, uint32(J3)+4))
	if bUW == J2 {
		goto aEU
	}
	a5X = 32
aEV:
	a5Y = a5X
	goto ra
aEU:
	a5X = 28
	goto aEV
rb:
	a50 = qp
	goto rc
qO:
	a51 = u - 81
	if 17 < uint32(a51) {
		b = c
		goto a
	}
	if int32(1)<<(uint(a51)%32)&168449 == 0 {
		b = c
		goto a
	}
	goto qP
qQ:
	ju = a52 | -520094722
	goto qR
qS:
	a55 = ju
	goto qT
qU:
	hd = a55
	goto qV
qW:
	a56 = d + gA*24
	a57 = *(*int32)(unsafe.Add(a, uint32(a56)))
	bUZ = int32(*(*uint8)(unsafe.Add(a, uint32(a53)+28)))
	a58 = 2
	a59 = int32(uint32(bUZ)>>(uint(a58)%32)) & 3
	if a59 == a58 {
		goto aEW
	}
	a6a = -520093697
aEX:
	if a59 != 0 {
		goto aEY
	}
	a6b = 0
aEZ:
	if hd&-2147482624 != 0 {
		goto aE0
	}
	qq = hd
aE1:
	a6c = qq | -2147483648
	a6d = 1073741888
	if qq&a6d == a6d {
		goto aE2
	}
	J4 = qq
aE3:
	a6e = 1073742080
	if J4&a6e == a6e {
		goto aE4
	}
	a6f = J4
aE5:
	a6g = a6b | a6f
	if a57 != a6g {
		J5 = a6g
		a6j = a57
		a6k = a56
		goto qX
	}
	goto eT
aEW:
	a6a = -1067384704
	goto aEX
aEY:
	a6b = a6a
	goto aEZ
aE0:
	qq = hd | -1073741824
	goto aE1
aE2:
	J4 = a6c
	goto aE3
aE4:
	a6f = a6c
	goto aE5
qY:
	Fn9384(m, l0, l2, gA)
	a = m.M
	bU0 = m.ExcPending
	if bU0 != 0 {
		goto b
	}
	goto c
eU:
	if J9 < 0 {
		goto w
	}
	qs = d + J9*24
	a6r = int32(*(*uint8)(unsafe.Add(a, uint32(qs)+4)))
	bU8 = *(*int32)(unsafe.Add(a, uint32(qs)+20))
	if bU8|a6r&2 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(qs)+20)) = 0
	bU9 = a6r & 253
	*(*uint8)(unsafe.Add(a, uint32(qs)+4)) = uint8(bU9)
	goto q3
co:
	bU7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J9 = bU7
	goto eU
qZ:
	a6p = base.B2i32(qr == bU5)
	goto q0
q1:
	a6q = 2
	goto q2
qe:
	cd = f
	goto qf
qh:
	a6s = -486539266
	goto qi
qj:
	bVd = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bVd == 0 {
		goto aE6
	}
	Kb = Ka | int32(uint32(cd)>>10)&1020
	if Kb&128 != 0 {
		goto aE7
	}
	a6v = 2
aE8:
	qu = a6v | Kb
	if Kb&960 == 0 {
		hf = qu
		goto b4
	}
	if qt == 0 {
		goto aE9
	}
	if cd&1048576 != 0 {
		goto aFa
	}
	hf = qu | -1073741824
b4:
	if qt != 0 {
		goto aFb
	}
	a6y = hf
aFc:
	a6z = a6y
	goto qk
aE6:
	hf = Ka | 2
	goto b4
aE7:
	a6v = 553646082
	goto aE8
aE9:
	if cd&1073741824 != 0 {
		goto aFd
	}
	a6w = -2147483648
aFe:
	if bVc&6 != 0 {
		goto aFf
	}
	a6x = -2147483648
aFg:
	hf = qu | a6x
	goto b4
aFd:
	a6w = -1073741824
	goto aFe
aFf:
	a6x = a6w
	goto aFg
aFa:
	hf = qu | -1073740800
	goto b4
aFb:
	a6y = hf | 33554432
	goto aFc
ql:
	a6A = 33554434
	goto qm
qn:
	a6B = a6A
	goto qo
qp:
	a6C = 1073741890
	goto qq
qr:
	a6D = Kd
	goto qs
qt:
	Kf = a6D
	goto qu
qv:
	a6E = Ke
	goto qw
qx:
	Kg = Kf
	goto qy
qz:
	a6F = Ke
	goto qA
qB:
	hg = Kg
	goto qC
qD:
	a6H = 28
	bVh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g+a6H == bVh+a6G*a6H {
		jw = hg
		goto cn
	}
	goto qE
qF:
	jx = a6I | -520094722
	goto qG
qH:
	a6J = jx | -2147483648
	goto qI
qJ:
	hi = jx
	goto qK
qL:
	a6M = d + hh*24
	a6N = *(*int32)(unsafe.Add(a, uint32(a6M)))
	bVk = int32(*(*uint8)(unsafe.Add(a, uint32(a6K)+28)))
	a6O = 2
	a6P = int32(uint32(bVk)>>(uint(a6O)%32)) & 3
	if a6P == a6O {
		goto aFh
	}
	a6Q = -520093697
aFi:
	if a6P != 0 {
		goto aFj
	}
	a6R = 0
aFk:
	if hi&-2147482624 != 0 {
		goto aFl
	}
	qv = hi
aFm:
	a6S = qv | -2147483648
	a6T = 1073741888
	if qv&a6T == a6T {
		goto aFn
	}
	Kh = qv
aFo:
	a6U = 1073742080
	if Kh&a6U == a6U {
		goto aFp
	}
	a6V = Kh
aFq:
	a6W = a6R | a6V
	if a6N != a6W {
		Ki = a6W
		a6Z = a6N
		a60 = a6M
		goto qM
	}
	b = c
	goto a
aFh:
	a6Q = -1067384704
	goto aFi
aFj:
	a6R = a6Q
	goto aFk
aFl:
	qv = hi | -1073741824
	goto aFm
aFn:
	Kh = a6S
	goto aFo
aFp:
	a6V = a6S
	goto aFq
qN:
	*(*int32)(unsafe.Add(a, uint32(a60))) = Ki
	Fn9396(m, l0, l2, l3, hh)
	a = m.M
	b = c
	goto a
qc:
	a62 = 1073742080
	goto qd
p7:
	a65 = d + hk*24
	a66 = *(*int32)(unsafe.Add(a, uint32(a65)))
	bVr = int32(*(*uint8)(unsafe.Add(a, uint32(a63)+28)))
	a67 = 2
	a68 = int32(uint32(bVr)>>(uint(a67)%32)) & 3
	if a68 == a67 {
		goto aFr
	}
	a69 = -520093697
aFs:
	if a68 != 0 {
		goto aFt
	}
	Kj = -1073741568
aFu:
	if a66 != Kj {
		Kl = Kj
		a7c = a66
		a7d = a65
		goto qa
	}
	b = c
	goto a
aFr:
	a69 = -1067384448
	goto aFs
aFt:
	Kj = a69
	goto aFu
p8:
	Kk = -1073741568
	goto p9
qb:
	Fn9384(m, l0, l2, hk)
	a = m.M
	bVt = m.ExcPending
	if bVt != 0 {
		goto b
	}
	goto c
pY:
	jy = a7f | -520094722
	goto pZ
p0:
	a7g = jy | -2147483648
	goto p1
p2:
	hm = jy
	goto p3
p4:
	a7j = d + hl*24
	a7k = *(*int32)(unsafe.Add(a, uint32(a7j)))
	bVz = int32(*(*uint8)(unsafe.Add(a, uint32(a7h)+28)))
	a7l = 2
	a7m = int32(uint32(bVz)>>(uint(a7l)%32)) & 3
	if a7m == a7l {
		goto aFv
	}
	a7n = -520093697
aFw:
	if a7m != 0 {
		goto aFx
	}
	a7o = 0
aFy:
	if hm&-2147482624 != 0 {
		goto aFz
	}
	qy = hm
aFA:
	a7p = qy | -2147483648
	a7q = 1073741888
	if qy&a7q == a7q {
		goto aFB
	}
	Kn = qy
aFC:
	a7r = 1073742080
	if Kn&a7r == a7r {
		goto aFD
	}
	a7s = Kn
aFE:
	a7t = a7o | a7s
	if a7k != a7t {
		Ko = a7t
		a7w = a7k
		a7x = a7j
		goto p5
	}
	b = c
	goto a
aFv:
	a7n = -1067384704
	goto aFw
aFx:
	a7o = a7n
	goto aFy
aFz:
	qy = hm | -1073741824
	goto aFA
aFB:
	Kn = a7p
	goto aFC
aFD:
	a7s = a7p
	goto aFE
p6:
	Fn9384(m, l0, l2, hl)
	a = m.M
	bVA = m.ExcPending
	if bVA != 0 {
		goto b
	}
	goto c
pG:
	jA = a7y | -520094722
	goto pH
pI:
	a7z = jA | -2147483648
	goto pJ
pK:
	ho = jA
	goto pL
pM:
	a7C = d + hn*24
	a7D = *(*int32)(unsafe.Add(a, uint32(a7C)))
	bVD = int32(*(*uint8)(unsafe.Add(a, uint32(a7A)+28)))
	a7E = 2
	a7F = int32(uint32(bVD)>>(uint(a7E)%32)) & 3
	if a7F == a7E {
		goto aFF
	}
	a7G = -520093697
aFG:
	if a7F != 0 {
		goto aFH
	}
	a7H = 0
aFI:
	if ho&-2147482624 != 0 {
		goto aFJ
	}
	qz = ho
aFK:
	a7I = qz | -2147483648
	a7J = 1073741888
	if qz&a7J == a7J {
		goto aFL
	}
	Kp = qz
aFM:
	a7K = 1073742080
	if Kp&a7K == a7K {
		goto aFN
	}
	a7L = Kp
aFO:
	a7M = a7H | a7L
	if a7D != a7M {
		Kq = a7M
		a7P = a7D
		a7Q = a7C
		goto pN
	}
	goto ck
aFF:
	a7G = -1067384704
	goto aFG
aFH:
	a7H = a7G
	goto aFI
aFJ:
	qz = ho | -1073741824
	goto aFK
aFL:
	Kp = a7I
	goto aFM
aFN:
	a7L = a7I
	goto aFO
pO:
	Fn9384(m, l0, l2, hn)
	a = m.M
	bVE = m.ExcPending
	if bVE != 0 {
		goto b
	}
	goto c
pP:
	jB = a7T | -520094722
	goto pQ
pR:
	a7U = jB | -2147483648
	goto pS
pT:
	hq = jB
	goto pU
pV:
	a7X = d + hp*24
	a7Y = *(*int32)(unsafe.Add(a, uint32(a7X)))
	bVH = int32(*(*uint8)(unsafe.Add(a, uint32(a7V)+28)))
	a7Z = 2
	a70 = int32(uint32(bVH)>>(uint(a7Z)%32)) & 3
	if a70 == a7Z {
		goto aFP
	}
	a71 = -520093697
aFQ:
	if a70 != 0 {
		goto aFR
	}
	a72 = 0
aFS:
	if hq&-2147482624 != 0 {
		goto aFT
	}
	qA = hq
aFU:
	a73 = qA | -2147483648
	a74 = 1073741888
	if qA&a74 == a74 {
		goto aFV
	}
	Kr = qA
aFW:
	a75 = 1073742080
	if Kr&a75 == a75 {
		goto aFX
	}
	a76 = Kr
aFY:
	a77 = a72 | a76
	if a7Y != a77 {
		Ks = a77
		a8a = a7Y
		a8b = a7X
		goto pW
	}
	b = c
	goto a
aFP:
	a71 = -1067384704
	goto aFQ
aFR:
	a72 = a71
	goto aFS
aFT:
	qA = hq | -1073741824
	goto aFU
aFV:
	Kr = a73
	goto aFW
aFX:
	a76 = a73
	goto aFY
pX:
	Fn9384(m, l0, l2, hp)
	a = m.M
	bVI = m.ExcPending
	if bVI != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, i, d, j, e, f, g int32
	if l0 != l1 {
		goto a
	}
b:
	g = 0
c:
	return g
a:
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	b = l0
	c = l1
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
	e = i - j
	if e != 0 {
		g = e
		goto c
	}
	f = 1
	if d != 0 {
		b = b + f
		c = c + f
		goto f
	}
	goto b
d:
	return -1
e:
	return 1
}
