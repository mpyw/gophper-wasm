//go:build !arm64 && !amd64

package p11

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p10"
	"unsafe"
)

func Fn9326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fU, Tk, Tl, Tm, Tn, fV, aK, nU, nV, nW, wo, d1, jq, To, fW, wp int32
	var wq, wr, d2, ws, Tp, jr, wt, Tq, js, wu, Tr, wv, Ts, Tt, ww, Tu int32
	var Tv, wx, Tw, nX, wy, nY, wz, Tx, wA, Ty, wB, wC, c5, wD, Tz, wE int32
	var jt, ju, fX, wF, nZ, wG, wH, n0, d3, TA, wI, jv, fY, jw, TB, wJ int32
	var TC, wK, wL, wM, n1, jx, jy, TD, wN, n2, fZ, wO, TE, wP, n3, wQ int32
	var TF, wR, wS, jz, TG, wT, TH, TI, TJ, n4, wU, TK, jA, wV, TL, TM int32
	var TN, f0, X, d4, jB, TO, TP, wW, bz, TQ, wX, n5, n6, TR, TS, n7 int32
	var TT, TU, n8, TV, n9, wY, TW, TX, wZ, TY, w0, TZ, w1, oa, ob, f1 int32
	var f2, T0, w2, T1, T2, d5, oc, jC, T3, jD, jE, w3, w4, od, w5, oe int32
	var w6, of, jF, w7, og, T4, oh, c6, w8, T5, d6, w9, c7, jG, T6, xa int32
	var xb, jH, xc, xd, xe, jI, xf, jJ, xg, T7, xh, oi, oj, xi, xj, xk int32
	var xl, T8, ok, ol, jK, ba, xm, xn, jL, T9, Ua, om, on, oo, xo, xp int32
	var xq, cl, cm, jM, Ub, Uc, xr, bA, f3, xs, xt, jN, xu, xv, xw, f4 int32
	var f5, xx, xy, op, xz, xA, Ud, jO, oq, xB, f6, xC, xD, xE, xF, Ue int32
	var xG, or, jP, Uf, xH, xI, xJ, xK, xL, xM, os, xN, xO, xP, bB, ot int32
	var ou, ov, jQ, ow, Ug, xQ, xR, ox, oy, xS, xT, oz, xU, oA, xV, xW int32
	var oB, oC, f7, oD, f8, cn, xX, xY, xZ, Uh, Ui, Uj, x0, bC, d7, oE int32
	var bD, x1, Uk, x2, x3, oF, Ul, x4, Um, x5, x6, x7, x8, x9, Un, Uo int32
	var Up, Uq, Ur, co, cp, ya, yb, f9, Us, jR, ga, yc, Ut, yd, Uu, Uv int32
	var ye, oG, jS, jT, yf, yg, yh, oH, yi, gb, jU, Uw, Ux, oI, Uy, yj int32
	var Uz, gc, gd, UA, UB, oJ, yk, yl, ym, UC, UD, UE, UF, UG, UH, UI int32
	var UJ, yn, oK, oL, yo, UK, UL, UM, UN, oM, yp, UO, oN, yq, ge, yr int32
	var d, bb, UP, UQ, UR, ys, yt, oO, jV, gf, yu, oP, yv, yw, oQ, d8 int32
	var US, yx, gg, UT, UU, yy, oR, aL, yz, c8, UV, UW, oS, jW, oT, yA int32
	var yB, gh, yC, yD, d9, yE, yF, ea, yG, jX, yH, yI, jY, yJ, ak, c9 int32
	var jZ, oU, UX, yK, UY, UZ, yL, yM, yN, I, aM, n, gi, aN, yO, yP int32
	var U0, oV, yQ, U1, yR, U2, j0, U3, oW, yS, U4, yT, U5, U6, U7, oX int32
	var yU, U8, yV, U9, Va, yW, yX, yY, Vb, Vc, yZ, y0, y1, Vd, y2, Ve int32
	var oY, y3, y4, oZ, Vf, y5, Vg, Vh, y6, Vi, o0, y7, y8, o1, Vj, y9 int32
	var Vk, Vl, za, Vm, o2, zb, zc, o3, Vn, zd, Vo, Vp, ze, Vq, o4, zf int32
	var zg, o5, Vr, zh, Vs, Vt, Vu, Vv, o6, zi, Vw, zj, Vx, Vy, Vz, o7 int32
	var zk, VA, zl, VB, VC, o8, zm, VD, zn, VE, VF, o9, zo, VG, zp, VH int32
	var VI, VJ, VK, zq, zr, zs, VL, VM, VN, zt, zu, zv, VO, zw, VP, zx int32
	var zy, zz, VQ, VR, VS, zA, zB, zC, VT, zD, zE, pa, gj, j1, VU, VV int32
	var zF, aO, zG, j2, zH, zI, VW, pb, pc, zJ, VX, zK, bc, zL, da, VY int32
	var zM, VZ, pd, pe, zN, zO, zP, zQ, zR, zS, zT, eb, zU, V0, zV, cq int32
	var V1, j3, pf, gk, V2, V3, V4, V5, V6, pg, zW, zX, j4, zY, gl, V7 int32
	var j5, V8, ph, zZ, V9, Wa, z0, z1, Wb, Wc, z2, z3, Wd, We, pi, z4 int32
	var z5, j6, pj, z6, Wf, Wg, z7, z8, z9, Wh, Aa, Ab, Ac, ec, Ad, Ae int32
	var Af, Wi, Ag, Wj, Ah, Wk, Ai, j7, Wl, Wm, Wn, pk, Aj, j8, Wo, Wp int32
	var Wq, j9, gm, Ak, pl, pm, Al, Am, An, pn, Ao, po, ka, Wr, Ws, Ap int32
	var Aq, kb, Ar, As, At, Au, Av, Wt, Aw, Ax, Ay, Wu, pp, Az, AA, AB int32
	var AC, Wv, cr, Ww, db, ed, Wx, Wy, pq, AD, AE, pr, Wz, WA, WB, WC int32
	var WD, WE, WF, WG, WH, dc, WI, WJ, WK, WL, WM, WN, WO, WP, WQ, WR int32
	var WS, WT, WU, WV, AF, WW, WX, WY, ps, AG, WZ, bE, o, W0, pt, W1 int32
	var W2, AH, f, pu, W3, W4, W5, W6, pv, W7, W8, AI, W9, Xa, Xb, Xc int32
	var pw, Xd, Xe, AJ, AK, AL, Xf, al, P, AM, ee, AN, Xg, Xh, kc, AO int32
	var AP, Xi, Xj, Q, AQ, A, Xk, Xl, Xm, Xn, Xo, AR, AS, Xp, Xq, Xr int32
	var AT, Xs, px, Xt, AU, Xu, Xv, Xw, Xx, py, Xy, AV, Xz, XA, XB, XC int32
	var XD, AW, XE, pz, XF, XG, pA, pB, pC, XH, K, bd, AX, XI, XJ, R int32
	var AY, B, XK, XL, XM, XN, XO, AZ, A0, XP, XQ, XR, A1, XS, pD, XT int32
	var A2, XU, XV, XW, XX, pE, XY, A3, XZ, X0, X1, X2, X3, A4, X4, pF int32
	var X5, X6, pG, pH, pI, X7, L, ef, pJ, A5, A6, cs, ct, A7, pK, eg int32
	var pL, A8, A9, X8, X9, Ya, Yb, pM, Yc, Yd, dd, pN, pO, Ba, pP, pQ int32
	var Ye, Yf, Yg, Bb, Bc, Yh, Bd, Yi, Be, Yj, kd, cu, pR, Bf, Yk, Yl int32
	var Ym, Yn, pS, Y, Yo, Yp, Bg, de, Yq, Bh, Yr, Ys, Bi, df, Yt, Bj int32
	var Yu, Yv, Yw, Yx, Yy, Bk, dg, Yz, Bl, YA, dh, YB, YC, Bm, YD, YE int32
	var YF, di, YG, Bn, ke, YH, Bo, pT, Bp, kf, YI, Bq, Br, Bs, Bt, YJ int32
	var YK, YL, YM, Bu, YN, YO, YP, YQ, YR, Bv, YS, YT, YU, YV, kg, kh int32
	var Bw, ki, eh, kj, YW, Bx, By, kk, YX, Bz, BA, BB, kl, YY, BC, BD int32
	var km, YZ, BE, BF, BG, Y0, Y1, Y2, Y3, Y4, Y5, Y6, Y7, Y8, BH, kn int32
	var BI, Y9, Za, pU, Zb, BJ, ei, Zc, Zd, Ze, Zf, Zg, Zh, Zi, BK, gn int32
	var BL, BM, Zj, pV, BN, Zk, Zl, cv, pW, ko, Zm, Zn, kp, F, w, bF int32
	var Zo, Zp, BO, BP, bG, Zq, BQ, Zr, BR, bH, Zs, Zt, BS, BT, bI, Zu int32
	var BU, Zv, BV, pX, bJ, Zw, pY, cw, Zx, Zy, Zz, bK, ZA, pZ, BW, cx int32
	var ZB, BX, ZC, G, C, ZD, bL, ZE, ZF, BY, BZ, B0, ZG, bM, ZH, ZI int32
	var B1, B2, B3, ZJ, p0, cy, ZK, B4, ZL, B5, ZM, cz, ZN, p1, ZO, ZP int32
	var B6, ZQ, B7, B8, B9, aP, p2, p3, p4, p5, p6, ZR, ZS, Ca, kq, kr int32
	var gp, gq, be, bN, cA, cB, ks, gr, dj, gs, kt, ej, ek, ku, kv, kw int32
	var p7, el, kx, cC, bO, ky, gt, Cb, Cc, p8, p9, Cd, ZT, Ce, qa, ZU int32
	var Cf, Cg, kz, ZV, Ch, Ci, gu, Cj, qb, ZW, Ck, ZX, Cl, ZY, qc, Cm int32
	var ZZ, Z0, Z1, qd, Cn, qe, Co, Z2, Z3, Z4, Cp, Z5, qf, Cq, qg, Cr int32
	var qh, qi, Cs, gv, Z6, kA, Z7, qj, Ct, Z8, Z9, Cu, Cv, aaa, aab, Cw int32
	var Cx, aac, aad, Cy, qk, Cz, CA, kB, CB, ql, aae, aaf, CC, CD, CE, qm int32
	var qn, aag, aah, CF, CG, qo, qp, CH, gw, aai, kC, aaj, qq, CI, aak, aal int32
	var CJ, CK, aam, aan, CL, CM, aao, aap, CN, qr, CO, CP, kD, CQ, qs, aaq int32
	var aar, CR, CS, CT, CU, kE, kF, kG, qt, kH, kI, qu, qv, kJ, qw, qx int32
	var qy, kK, qz, kL, gx, kM, kN, qA, kO, qB, kP, qC, CV, CW, Z, cD int32
	var aQ, em, qD, kQ, dk, CX, qE, CY, qF, CZ, kR, aas, aat, kS, C0, aau int32
	var C1, C2, en, qG, gy, C3, qH, aav, qI, C4, aaw, C5, qJ, qK, C6, qL int32
	var C7, C8, aax, C9, Da, Db, Dc, kT, gz, Dd, qM, De, Df, qN, eo, aay int32
	var Dg, bf, qO, aaz, Dh, Di, aaA, aaB, qP, kU, aaC, Dj, Dk, aaD, dl, Dl int32
	var Dm, bg, aaE, aaF, qQ, Dn, Do, qR, aaG, aaH, aaI, aaJ, aaK, aaL, aaM, aaN int32
	var kV, kW, aaO, aaP, aaQ, aaR, aaS, aaT, aaU, aaV, aaW, Dp, qS, aaX, aaY, aaZ int32
	var aa0, Dq, aa1, aa2, Dr, Ds, qT, kX, gA, Dt, qU, Du, Dv, qV, ep, aa3 int32
	var Dw, kY, aa4, Dx, eq, aa5, Dy, Dz, DA, bh, bi, DB, DC, qW, qX, qY int32
	var DD, qZ, DE, DF, q0, aa6, kZ, aa7, aa8, q1, DG, q2, aa9, DH, q3, aba int32
	var abb, DI, q4, bj, k0, aq, k1, k2, S, k3, dm, gB, er, k4, k5, k6 int32
	var gC, k7, k8, k9, q5, la, DJ, gD, bk, abc, abd, abe, q6, abf, abg, abh int32
	var DK, abi, DL, abj, abk, i, lb, q7, DM, r, DN, DO, es, gE, DP, abl int32
	var abm, q8, DQ, q9, gF, DR, dn, DS, ra, abn, DT, DU, rb, c, lc, h int32
	var ld, s, ar, DV, abo, abp, gG, abq, abr, abs, DW, abt, abu, abv, le, abw int32
	var rc, DX, DY, DZ, D0, abx, aby, abz, do, abA, abB, dp, D1, D2, D3, D4 int32
	var abC, abD, abE, D5, D6, D7, D8, abF, abG, abH, D9, Ea, Eb, Ec, abI, abJ int32
	var abK, abL, Ed, abM, abN, abO, rd, abP, Ee, abQ, abR, Ef, abS, abT, Eg, abU int32
	var abV, abW, abX, abY, abZ, ab0, ab1, ab2, gH, ab3, bP, Eh, Ei, Ej, Ek, ab4 int32
	var ab5, ab6, aR, ab7, bQ, j, ab8, El, ab9, dq, Em, En, Eo, aca, acb, re int32
	var et, dr, acc, rf, lf, acd, Ep, Eq, Er, Es, Et, lg, aa, cE, Eu, ace int32
	var Ev, acf, Ew, acg, ach, aci, rg, Ex, acj, ack, Ey, acl, acm, Ez, acn, aco int32
	var EA, acp, rh, EB, EC, acq, ED, acr, EE, EF, acs, EG, act, acu, bl, EH int32
	var EI, gI, EJ, lh, gJ, acv, acw, acx, EK, acy, acz, EL, acA, ri, EM, EN int32
	var acB, EO, acC, acD, EP, eu, EQ, acE, acF, gK, gL, ev, ER, gM, ES, ET int32
	var gN, li, gO, gP, bR, gQ, gR, gS, gT, gU, gV, gW, gX, EU, EV, EW int32
	var rj, rk, lj, rl, EX, lk, EY, gY, EZ, E0, E1, E2, E3, E4, ll, gZ int32
	var rm, acG, acH, E5, acI, E6, E7, acJ, E8, rn, ro, E9, Fa, acK, Fb, acL int32
	var Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, rp, Fl, lm, Fm, Fn, Fo, Fp int32
	var Fq, Fr, Fs, acM, acN, acO, Ft, ew, ex, ey, g0, g1, ln, ez, g2, g3 int32
	var lo, g4, g5, g6, lp, g7, g8, eA, acP, acQ, acR, Fu, Fv, Fw, Fx, Fy int32
	var rq, Fz, acS, acT, aS, cF, am, lq, lr, eB, acU, acV, acW, acX, FA, acY int32
	var eC, FB, ls, acZ, FC, eD, g9, FD, rr, FE, FF, rs, eE, ac0, FG, lt int32
	var an, as, FH, FI, ab, eF, lu, FJ, rt, ru, FK, ha, rv, FL, FM, eG int32
	var rw, lv, FN, FO, rx, H, FP, FQ, lw, ac1, FR, hb, aT, FS, cG, lx int32
	var FT, ac2, ly, FU, ac3, lz, FV, ac4, FW, ac5, ac6, FX, FY, ac7, FZ, ac8 int32
	var F0, F1, ac9, ada, F2, F3, adb, ry, rz, rA, rB, rC, rD, rE, lA, lB int32
	var rF, rG, F4, adc, add, rH, ade, hc, adf, adg, rI, adh, adi, x, adj, adk int32
	var F5, adl, adm, F6, F7, adn, rJ, F8, F9, Ga, hd, Gb, Gc, eH, ado, adp int32
	var Gd, adq, lC, Ge, adr, Gf, ads, adt, Gg, lD, Gh, Gi, lE, adu, Gj, adv int32
	var Gk, Gl, he, Gm, Gn, eI, adw, adx, ady, Go, adz, lF, Gp, adA, Gq, adB int32
	var adC, Gr, lG, Gs, Gt, lH, adD, adE, Gu, Gv, Gw, Gx, adF, Gy, rK, rL int32
	var rM, rN, rO, rP, rQ, Gz, GA, rR, rS, GB, adG, cH, rT, y, rU, lI int32
	var GC, GD, rV, GE, GF, lJ, rW, adH, adI, lK, adJ, GG, adK, adL, GH, GI int32
	var adM, lL, rX, GJ, lM, GK, GL, adN, GM, adO, adP, adQ, adR, rY, GN, GO int32
	var adS, hf, GP, rZ, r0, hg, lN, adT, adU, GQ, cI, ac, GR, r1, GS, adV int32
	var adW, GT, adX, adY, r2, GU, ds, cJ, adZ, ad0, ad1, ad2, ad3, ad4, ad5, ad6 int32
	var GV, ad7, r3, ad8, ad9, GW, GX, GY, GZ, lO, hh, G1, G2, r4, hi, G3 int32
	var aea, eJ, cK, aeb, G4, G5, aec, aed, lP, G6, r5, G7, G8, aee, G9, aef int32
	var aeg, Ha, aeh, aei, Hb, Hc, Hd, aej, aek, ael, r6, He, r7, Hf, aem, aen int32
	var aeo, Hg, Hh, aep, aeq, Hi, Hj, aer, dt, Hk, Hl, r8, lQ, aes, r9, Hm int32
	var aet, aU, lR, aeu, hj, aev, aew, sa, sb, sc, aex, hk, aey, aez, sd, Hn int32
	var se, Ho, hl, aeA, aeB, aeC, Hp, sf, lS, aeD, cL, eK, k, eL, eM, du int32
	var hm, hn, ho, eN, eO, eP, hp, hq, hr, hs, ht, dv, bS, lT, hu, hv int32
	var cM, hw, eQ, Hq, lU, aeE, aeF, Hr, aeG, aeH, sg, Hs, Ht, Hu, dw, sh int32
	var cN, si, sj, sk, sl, sm, sn, so, sp, bm, Hv, bn, z, aeI, sq, lV int32
	var hx, aV, aW, at, hy, aX, sr, hz, Hw, Hx, lW, aeJ, aeK, aeL, aeM, aeN int32
	var aeO, aeP, aeQ, aeR, aeS, aeT, aeU, aeV, aeW, aeX, aeY, aeZ, ae0, ae1, ae2, ae3 int32
	var bT, bU, bV, bW, bX, bY, bo, au, av, lX, aw, D, eR, ss, st, Hy int32
	var Hz, ae4, su, HA, ae5, sv, HB, ae6, HC, ae7, sw, sx, HD, ae8, sy, HE int32
	var HF, ae9, sz, HG, afa, sA, afb, afc, sB, sC, HH, afd, sD, HI, afe, sE int32
	var HJ, aff, afg, sF, afh, afi, HK, HL, afj, afk, HM, HN, HO, sG, sH, sI int32
	var sJ, sK, sL, hA, eS, sM, cO, sN, HP, HQ, afl, afm, sO, afn, afo, HR int32
	var afp, lY, HS, afq, HT, afr, afs, aft, afu, afv, lZ, HU, HV, sP, sQ, sR int32
	var sS, HW, sT, sU, sV, hB, HX, sW, l3, sX, hC, HY, HZ, afw, l4, l5 int32
	var sY, sZ, s0, s1, s2, s3, H0, s4, s5, H1, H2, H3, H4, H5, H6, H7 int32
	var H8, afx, s6, s7, s8, s9, ta, tb, tc, hD, td, te, afy, afz, tf, tg int32
	var l6, afA, H9, afB, afC, th, Ia, ti, tj, tk, tl, Ib, Ic, bp, bZ, b0 int32
	var b1, b2, b3, b4, hE, l7, l8, l9, ma, mb, mc, md, tm, me, Id, tn int32
	var afD, afE, afF, to, Ie, If, Ig, b5, dx, l, hF, dy, hG, hH, hI, hJ int32
	var dz, dA, dB, hK, hL, hM, hN, hO, dC, dD, hP, hQ, dE, hR, dF, Ih int32
	var dG, hS, Ii, Ij, hT, Ik, Il, Im, In, tp, Io, Ip, Iq, eT, Ir, ax int32
	var Is, afG, It, afH, mf, hU, hV, Iu, Iv, tq, afI, afJ, afK, afL, afM, hW int32
	var Iw, Ix, tr, afN, afO, afP, afQ, afR, ts, Iy, Iz, tt, afS, afT, afU, afV int32
	var IA, afW, tu, IB, IC, tv, afX, afY, afZ, af0, af1, hX, ID, IE, IF, tw int32
	var af2, af3, af4, af5, af6, tx, IG, IH, II, af7, af8, ty, af9, aga, tz, tA int32
	var IJ, IK, tB, agb, agc, agd, age, agf, hY, IL, IM, tC, agg, agh, agi, agj int32
	var agk, tD, IN, IO, IP, agl, agm, tE, agn, ago, IQ, tF, agp, agq, IR, IS int32
	var IT, agr, IU, IV, dH, IW, ags, tG, agt, agu, agv, agw, agx, agy, agz, IX int32
	var agA, mg, IY, agB, IZ, agC, agD, I0, I1, I2, agE, ad, cP, u, tH, tI int32
	var tJ, tK, tL, tM, tN, mh, agF, agG, agH, I3, I4, agI, eU, I5, tO, eV int32
	var hZ, I6, tP, I7, I8, tQ, eW, agJ, I9, mi, mj, mk, agK, h0, tR, Ja int32
	var Jb, agL, agM, agN, agO, Jc, Jd, Je, Jf, ml, Jg, Jh, agP, agQ, Ji, Jj int32
	var eX, agR, mm, Jk, Jl, agS, agT, Jm, agU, Jn, Jo, agV, tS, h1, mn, agW int32
	var agX, Jp, bq, Jq, agY, tT, eY, h2, tU, agZ, ag0, ag1, ag2, ag3, ag4, cQ int32
	var ag5, Jr, ag6, ag7, ag8, ag9, aha, ahb, Js, ahc, ahd, ahe, ahf, tV, ahg, Jt int32
	var ahh, Ju, mo, h3, Jv, Jw, aY, tW, Jx, ahi, h4, Jy, ahj, ahk, Jz, JA int32
	var dI, tX, ahl, JB, ahm, ahn, aho, ahp, JC, ahq, JD, mp, ahr, JE, ahs, aht int32
	var JF, JG, tY, JH, ahu, tZ, b6, ahv, ahw, JI, ahx, mq, mr, ahy, ahz, ahA int32
	var ahB, JJ, ahC, dJ, ahD, ms, ahE, JK, ahF, ahG, mt, ahH, JL, ahI, eZ, mu int32
	var JM, JN, t0, mv, ahJ, t1, JO, ahK, ahL, mw, JP, t2, JQ, ahM, JR, JS int32
	var JT, h5, ahN, ahO, JU, mx, my, h6, JV, cR, JW, JX, JY, JZ, mz, mA int32
	var h7, J0, J1, J2, ahP, ahQ, J3, J4, ahR, ahS, t3, mB, J5, J6, t4, ahT int32
	var ahU, h8, mC, aZ, mD, e0, e1, mE, mF, e2, e3, b7, mG, mH, e4, mI int32
	var J7, J8, mJ, ahV, t5, ahW, ahX, J9, ahY, ahZ, e5, ah0, ah1, ah2, Ka, ah3 int32
	var Kb, ah4, t6, ah5, t7, mK, Kc, t8, ah6, ah7, Kd, mL, Ke, Kf, Kg, J int32
	var Kh, b, Ki, e6, Kj, Kk, Kl, e, ao, g, ae, ay, v, t9, af, ah8 int32
	var mM, Km, ah9, Kn, aia, aib, Ko, Kp, Kq, aic, e7, aid, aie, aif, Kr, aig int32
	var Ks, mN, h9, Kt, Ku, a0, ua, Kv, Kw, aih, cS, aii, aij, az, Kx, aik int32
	var ub, ail, Ky, aim, uc, ain, Kz, aio, aip, aiq, air, ais, ait, aiu, aiv, KA int32
	var aiw, a1, KB, KC, KD, KE, mO, b8, e8, aix, aiy, aiz, KF, aiA, KG, aiB int32
	var e9, aiC, aiD, aiE, KH, aiF, KI, aiG, fa, aiH, aiI, aiJ, KJ, aiK, KK, aiL int32
	var aiM, fb, aiN, aiO, aiP, KL, aiQ, KM, aiR, fc, aiS, aiT, aiU, KN, aiV, KO int32
	var aiW, fd, aiX, aiY, aiZ, KP, ai0, ud, ai1, ai2, ue, fe, ai3, ai4, ai5, KQ int32
	var ai6, KR, ai7, ff, ai8, ai9, aja, KS, ajb, KT, ajc, fg, ajd, aje, ajf, KU int32
	var ajg, KV, KW, KX, ajh, aji, ajj, KY, KZ, K0, K1, dK, ia, ajk, ajl, ajm int32
	var K2, ajn, K3, ajo, ajp, ajq, ajr, K4, ajs, K5, mP, ajt, K6, aju, ajv, K7 int32
	var K8, cT, K9, La, uf, mQ, ajw, ug, Lb, Lc, ajx, ajy, ajz, ib, ajA, Ld int32
	var ajB, Le, mR, ic, Lf, Lg, br, uh, Lh, ajC, ajD, ajE, aA, Li, ajF, ajG int32
	var ajH, Lj, ajI, Lk, ui, Ll, ajJ, ajK, Lm, ajL, Ln, uj, Lo, ajM, ajN, ajO int32
	var ajP, ajQ, a2, Lp, Lq, Lr, Ls, mS, b9, id, ajR, ajS, ajT, Lt, ajU, ie int32
	var ajV, ajW, ajX, Lu, ajY, ig, ajZ, aj0, aj1, Lv, aj2, aj3, ih, aj4, aj5, aj6 int32
	var Lw, aj7, ii, aj8, aj9, aka, Lx, akb, mT, akc, akd, ake, uk, akf, akg, ul int32
	var ij, akh, aki, akj, Ly, akk, ik, akl, akm, akn, Lz, ako, mU, akp, akq, akr int32
	var um, LA, aks, akt, aku, LB, LC, LD, il, LE, dL, mV, akv, akw, akx, LF int32
	var aky, akz, akA, akB, LG, akC, LH, mW, akD, LI, akE, akF, LJ, LK, dM, LL int32
	var LM, un, mX, akG, uo, LN, akH, LO, LP, akI, LQ, LR, LS, LT, LU, LV int32
	var akJ, LW, akK, akL, akM, mY, LX, akN, mZ, dN, LY, up, LZ, akO, akP, T int32
	var L0, akQ, a3, L2, L4, L5, L9, m0, ca, im, akR, akS, Ma, akT, in, akU int32
	var akV, Mb, akW, io, akX, akY, Mc, akZ, ak0, ip, ak1, ak2, Md, ak3, iq, ak4 int32
	var ak5, Me, ak6, m1, ak7, ak8, uq, ak9, ala, ur, ir, alb, alc, Mf, ald, is int32
	var ale, alf, Mg, alg, m2, alh, ali, us, Mh, alj, alk, all, Mi, Mj, Mk, Ml int32
	var dO, m3, alm, aln, Mm, alo, alp, alq, alr, Mn, als, Mo, m4, alt, Mp, alu int32
	var alv, Mq, Mr, fh, Ms, m5, it, Mt, Mu, bs, ut, Mv, alw, alx, aly, aB int32
	var Mw, alz, alA, alB, Mx, alC, My, uu, Mz, alD, alE, MA, alF, MB, uv, MC int32
	var alG, alH, alI, alJ, alK, a4, MD, ME, MF, MG, m6, cb, iu, alL, alM, alN int32
	var MH, alO, iv, alP, alQ, alR, MI, alS, iw, alT, alU, alV, MJ, alW, alX, ix int32
	var alY, alZ, al0, MK, al1, iy, al2, al3, al4, ML, al5, m7, al6, al7, al8, uw int32
	var al9, ama, ux, iz, amb, amc, amd, MM, ame, iA, amf, amg, amh, MN, ami, m8 int32
	var amj, amk, aml, uy, MO, amm, amn, amo, MP, MQ, MR, iB, MS, dP, m9, amp int32
	var amq, amr, MT, ams, amt, amu, amv, MU, amw, MV, na, amx, MW, amy, amz, MX int32
	var MY, dQ, MZ, M0, uz, nb, amA, uA, M1, M2, cU, amB, M3, amC, amD, amE int32
	var amF, U, amG, amH, aC, M4, amI, uB, amJ, M5, amK, uC, amL, M6, amM, amN int32
	var amO, amP, amQ, amR, amS, amT, M7, amU, M8, nc, iC, M9, Na, bt, uD, Nb int32
	var amV, fi, amW, V, amX, amY, aD, Nc, amZ, uE, am0, Nd, am1, uF, am2, Ne int32
	var am3, am4, am5, am6, am7, am8, am9, ana, uG, aE, uH, Nf, Ng, Nh, nd, cc int32
	var iD, anb, anc, and, Ni, ane, iE, anf, ang, anh, Nj, ani, iF, anj, ank, anl int32
	var Nk, anm, ann, iG, ano, anp, anq, Nl, anr, iH, ans, ant, anu, Nm, anv, ne int32
	var anw, anx, anz, uI, anA, anB, uJ, iI, anC, anD, anE, Nn, anF, iJ, anG, anH int32
	var anI, No, anJ, nf, anK, anL, anM, uK, Np, anN, anO, anP, Nq, Nr, Ns, Nt int32
	var dR, ng, anQ, anR, anS, Nu, anT, anU, anV, anW, Nv, anX, nh, Nw, anY, Nx int32
	var anZ, an0, Ny, Nz, NA, uL, ni, an1, an2, an3, NB, an4, NC, iK, ND, NE int32
	var uM, nj, an5, uN, NF, iL, iM, fj, iN, nk, nl, iO, iP, nm, iQ, iR int32
	var nn, iS, no, iT, NG, an6, ap, iU, N, uO, np, iV, NH, NI, NJ, iW int32
	var an7, ag, iX, iY, nq, nr, an8, an9, NK, cd, fk, NL, NM, NN, aoa, NO int32
	var iZ, NP, NQ, NR, aob, uP, NS, NT, aoc, NU, NV, aod, aoe, NW, aof, fl int32
	var fm, NX, aog, aoh, NY, cV, ns, uQ, NZ, N0, N1, aoi, N2, N3, N4, i0 int32
	var ce, N5, aoj, aok, aol, N6, N7, aom, aon, fn, aoo, aop, aoq, aor, aos, aot int32
	var aou, aov, N8, aow, aox, aoy, N9, aoz, aoA, uR, Oa, uS, uT, Ob, uU, uV int32
	var aoB, Oc, aoC, Od, Oe, Of, nt, i1, aoD, nu, aoE, Og, Oh, aoF, aoG, Oi int32
	var Oj, aoH, aoI, Ok, Ol, aoJ, aoK, Om, On, Oo, nv, Op, aoL, aoM, Oq, aF int32
	var Or, aoN, aoO, aoP, aoQ, cf, uW, uX, uY, Os, uZ, u0, u1, aoR, q, u2 int32
	var aoS, aoT, aoU, Ot, Ou, Ov, Ow, Ox, aoV, Oy, Oz, bu, u3, dS, a5, cg int32
	var cW, a6, bv, fo, aG, u4, aoW, u5, OA, OB, OC, fp, i2, nw, u6, aoX int32
	var cX, OD, OE, OF, u7, aoY, OG, aoZ, bw, ao0, OH, ao1, ao2, ao3, i3, u8 int32
	var ao4, dT, fq, ao5, ao6, u9, OI, va, OJ, OK, OL, OM, ON, OO, vb, OP int32
	var OQ, OR, OS, OT, OU, vc, OV, OW, fr, OX, OY, OZ, O0, O1, O2, O3 int32
	var O4, O5, O6, O7, i4, vd, O8, O9, ao7, Pa, ao8, Pb, Pc, ve, Pd, vf int32
	var fs, Pe, ao9, Pf, vg, Pg, apa, Ph, vh, Pi, Pj, apb, Pk, Pl, Pm, Pn int32
	var apc, ah, Po, apd, vi, Pp, Pq, nx, Pr, Ps, Pt, ape, Pu, Pv, ft, i5 int32
	var vj, Pw, ny, nz, apf, apg, aph, i6, api, Px, Py, Pz, PA, vk, vl, PB int32
	var PC, PD, PE, bx, apj, vm, apk, apl, apm, apn, apo, vn, app, PF, PG, vo int32
	var vp, apq, PH, PI, cY, cZ, c0, c1, c2, c3, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, PJ, PK, PL, PM, nA, vq, PN, PO, PP, PQ, apr, PR, PS int32
	var PT, PU, aps, PV, PW, PX, PY, apt, PZ, P0, P1, P2, P3, P4, P5, P6 int32
	var apu, t, nB, p, vr, vs, vt, fD, P7, P8, apv, vu, nC, nD, ai, nE int32
	var aj, vv, vw, vx, P9, apw, apx, apy, Qa, nF, nG, apz, apA, apB, vy, apC int32
	var apD, c4, i7, vz, nH, ch, i8, nI, apE, dU, dV, apF, apG, apH, apI, Qb int32
	var vA, apJ, apK, apL, fE, apM, Qc, apN, Qd, apO, apP, apQ, apR, apS, vB, apT int32
	var apU, apV, nJ, apW, Qe, apX, vC, a7, apY, Qf, apZ, ap0, ap1, ap2, ap3, ap4 int32
	var ap5, ap6, ap7, ap8, ap9, Qg, Qh, Qi, Qj, Qk, aqa, i9, aqb, aqc, aqd, aqe int32
	var a8, Ql, vD, aqf, ja, a9, Qm, Qn, aqg, vE, aqh, aqi, Qo, jb, vF, aqj int32
	var E, aqk, aH, Qp, aql, Qq, Qr, Qs, aqm, aqn, Qt, aqo, aqp, vG, aqq, nK int32
	var aqr, aqs, aqt, Qu, aqu, aqv, aqw, aqx, aqy, aqz, aqA, jc, vH, aqB, dW, fF int32
	var aqC, aqD, vI, Qv, vJ, Qw, Qx, Qy, Qz, vK, QA, QB, QC, QD, QE, QF int32
	var QG, QH, QI, vL, fG, QJ, QK, QL, QM, QN, QO, QP, QQ, QR, QS, QT int32
	var QU, jd, vM, QV, QW, aqE, QX, aqF, QY, QZ, vN, Q0, fH, vO, Q1, aqG int32
	var Q2, vP, Q3, aqH, Q4, vQ, Q5, fI, Q6, Q7, aqI, Q8, Q9, aqJ, nL, aqK int32
	var aqL, aqM, aqN, aqO, aqP, je, vR, aqQ, dX, fJ, aqR, aqS, vS, Ra, vT, Rb int32
	var Rc, Rd, Re, vU, Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, Rn, vV, fK, Ro int32
	var Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry, Rz, jf, vW, RA, RB, aqT int32
	var RC, aqU, RD, RE, vX, RF, fL, vY, RG, aqV, RH, vZ, RI, aqW, RJ, v0 int32
	var RK, fM, RL, RM, aqX, RN, RO, aqY, nM, aqZ, RP, v1, RQ, aq0, RR, RS int32
	var aq1, aq2, aI, W, aq3, aq4, aq5, v2, RT, aq6, RU, aq7, aq8, RV, aq9, ara int32
	var arb, arc, ard, jg, v3, are, dY, fN, arf, arg, v4, RW, v5, RX, RY, RZ int32
	var R0, v6, R1, R2, R3, R4, R5, R6, R7, R8, R9, v7, fO, Sa, Sb, Sc int32
	var Sd, Se, Sf, Sg, Sh, Si, Sj, Sk, Sl, jh, v8, Sm, Sn, arh, So, ari int32
	var Sp, Sq, v9, Sr, fP, wa, Ss, arj, St, wb, Su, ark, Sv, wc, Sw, fQ int32
	var Sx, Sy, arl, Sz, arm, nN, arn, SA, aro, arp, SB, SC, fR, nO, SD, SE int32
	var SF, SG, nP, ji, fS, SH, SI, arq, SJ, SK, arr, SL, wd, ci, aJ, ars int32
	var jj, we, art, SM, SN, SO, aru, SP, SQ, arv, SR, SS, ST, SU, arw, arx int32
	var wf, nQ, SV, SW, by, cj, jk, jl, SX, nR, jm, jn, SY, SZ, ary, arz int32
	var arA, S0, arB, arC, arD, S1, nS, S2, S3, S4, arE, arF, arG, S5, S6, S7 int32
	var arH, jo, wg, wh, wi, arI, arJ, dZ, arK, ck, arL, arM, wj, S8, S9, wk int32
	var arN, arO, arP, arQ, arR, arS, arT, arU, arV, Ta, wl, jp, arW, arX, arY, arZ int32
	var ar0, ar1, Tb, ar2, ar3, Tc, ar4, ar5, ar6, ar7, ar8, ar9, asa, asb, Td, asc int32
	var d0 int32
	var fT, wm, wn, Te, Tf, Tg, Th, Ti, nT, Tj, O, asd, ase, asf, asg, ash int64
	var asi, asj, ask int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = UA, UC, UE, UG, UI, Wx, Wz, WB, WD, WF, WI, aaE, aaG, aaI, aaK, aaM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aaO, aaR, aaT, aaX, aa1, aoO, apd, arL, arN, arP, arR, arT, arW, ar4, ar8, asa
	fU = -1
	Tk = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if Tk != 0 {
		d0 = fU
		goto B
	}
	fT = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = fT
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = fT
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = fT
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fT
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fT
	*(*int64)(unsafe.Add(a, uint32(l2))) = fT
	Fn9365(m, l1, l0, 33554432, l2)
	a = m.M
	Tl = m.ExcPending
	if Tl != 0 {
		goto a
	}
	Tm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if Tm&1 != 0 {
		d0 = fU
		goto B
	}
	Tn = m.G0
	fV = Tn - 16
	m.G0 = fV
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(l2)))
	nV = aK + nU*56
	if nU != 0 {
		goto dF
	}
	wE = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = wE
	jt = wE
dG:
	ju = (jt + 4) & -8
	fX = *(*int32)(unsafe.Add(a, uint32(l1)))
	wF = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(fX)))
	if uint32(ju) <= uint32(wF-nZ) {
		goto dH
	}
	wG = ju + 16
	wH = wF - fX
	if uint32(wH) < uint32(wG) {
		goto dI
	}
	n0 = wH
dJ:
	d3 = Fn9490(m, n0)
	a = m.M
	TA = m.ExcPending
	if TA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d3)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(l1))) = d3
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = d3 + n0
	wI = d3 + 16
	*(*int32)(unsafe.Add(a, uint32(d3))) = wI + ju
	jv = wI
dK:
	if jt != 0 {
		goto dL
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = jv
	if nU != 0 {
		goto dN
	}
dO:
	wM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if wM != 0 {
		goto dP
	}
dQ:
	m.G0 = fV + 16
	TL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if TL&128 != 0 {
		goto dR
	}
dS:
	TN = m.G0
	f0 = TN - 16
	m.G0 = f0
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d4 == 1 {
		goto dT
	}
	jB = d4 << 2
	if 32769 <= uint32(jB) {
		goto dU
	}
	wW = f0 - (jB+15)&-16
	m.G0 = wW
	bz = wW
dV:
	TQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	wX = TQ << 2
	if wX != 0 {
		goto dW
	}
dX:
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(f0)+12)) = n5
	n6 = f0 + 12
	TR = m.G0
	m.G0 = TR - 32
	TS = m.G0
	if TS < n5 {
		goto dY
	}
	n7 = bz + 0
	TT = *(*int32)(unsafe.Add(a, uint32(n7)))
	if TT == -1 {
		goto dZ
	}
d0:
	TZ = m.G0
	m.G0 = TZ + 32
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = 0
	w1 = 2
	if uint32(d4) <= uint32(w1) {
		goto d1
	}
	oa = d4
bO:
	if d4 == 0 {
		goto d2
	}
	ob = 1
	f1 = 0
d3:
	f2 = X + ob*56
	T0 = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	if 0 <= T0 {
		d6 = f1
		goto aa
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(f2)+20))
	if w2 == 0 {
		d6 = f1
		goto aa
	}
	T1 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	T2 = *(*int32)(unsafe.Add(a, uint32(f2)+24))
	d5 = -1
	oc = 0
d4:
	jC = *(*int32)(unsafe.Add(a, uint32(T1+T2<<2+oc<<2)))
	T3 = *(*int32)(unsafe.Add(a, uint32(X+jC*56)+28))
	if T3 < 0 {
		c6 = d5
		goto ay
	}
	if d5 < 0 {
		goto d5
	}
	if d5 == jC {
		c6 = d5
		goto ay
	}
	jD = jC
	jE = d5
d6:
	w3 = 2
	w4 = *(*int32)(unsafe.Add(a, uint32(bz+jD<<(uint(w3)%32))))
	od = *(*int32)(unsafe.Add(a, uint32(bz+jE<<(uint(w3)%32))))
	if w4 < od {
		goto d7
	}
	of = w4
	jF = jD
d8:
	if od < of {
		goto d9
	}
	oh = jE
ea:
	if oh != jF {
		jD = jF
		jE = oh
		goto d6
	}
	c6 = jF
ay:
	w8 = oc + 1
	if w8 != w2 {
		d5 = c6
		oc = w8
		goto d4
	}
	if c6 < 0 {
		d6 = f1
		goto aa
	}
	T5 = *(*int32)(unsafe.Add(a, uint32(f2)+28))
	if T5 == c6 {
		d6 = f1
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f2)+28)) = c6
	d6 = 1
aa:
	w9 = ob + 1
	if w9 != oa {
		ob = w9
		f1 = d6
		goto d3
	}
	if d6 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = -1
	c7 = 1
eb:
	jG = X + c7*56
	T6 = *(*int32)(unsafe.Add(a, uint32(jG)+4))
	if 0 <= T6 {
		goto az
	}
	xa = *(*int32)(unsafe.Add(a, uint32(jG)+28))
	if xa < 0 {
		goto az
	}
	xb = X + xa*56
	jH = *(*int32)(unsafe.Add(a, uint32(xb)+40))
	xc = 0
	if base.B2i32(xc <= jH)&base.B2i32(uint32(jH) <= uint32(c7)) == xc {
		goto ec
	}
	xd = jH
ed:
	xe = X + xd*56
	jI = *(*int32)(unsafe.Add(a, uint32(xe)+44))
	if base.B2i32(0 <= jI)&base.B2i32(uint32(jI) < uint32(c7)) != 0 {
		xd = jI
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(jG)+44)) = jI
	*(*int32)(unsafe.Add(a, uint32(xe)+44)) = c7
az:
	xf = c7 + 1
	if xf != oa {
		c7 = xf
		goto eb
	}
	jJ = 0
ee:
	xg = X + jJ*56
	T7 = *(*int32)(unsafe.Add(a, uint32(xg)+4))
	if T7 < 0 {
		goto ef
	}
eg:
	xl = jJ + 1
	if xl != d4 {
		jJ = xl
		goto ee
	}
	if uint32(jB) < 32769 {
		goto aA
	}
	Fn9443(m, bz)
	a = m.M
	T8 = m.ExcPending
	if T8 != 0 {
		goto a
	}
aA:
	m.G0 = f0 + 16
	ok = m.G0
	ol = 8
	jK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if jK == 1 {
		oI = ol
		goto bP
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	xm = (jK<<2 + 4) & -8
	xn = int32(uint32(jK+31)>>3) & 536870908
	jL = xm + xn
	if 32769 <= uint32(jL) {
		goto eh
	}
	on = ok - (jL+15)&-16
	m.G0 = on
	oo = xn
	xo = on
	xp = jK
	xq = xm
	cl = on
ei:
	cm = xq + cl
	if oo != 0 {
		goto ej
	}
ek:
	jM = xp * 12
	if 32769 <= uint32(jM) {
		goto el
	}
	xr = xo - (jM+15)&-16
	m.G0 = xr
	bA = xr
em:
	f3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	xs = f3 << 3
	if xs != 0 {
		goto en
	}
eo:
	xt = f3 << 2
	jN = bA + xt
	xu = jN + xt
	xv = *(*int32)(unsafe.Add(a, uint32(cm)))
	if xv&1 != 0 {
		goto ep
	}
	xw = 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = xv | xw
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	f4 = 0
	f5 = xw
bQ:
	xx = 2
	xy = cl + f5<<(uint(xx)%32)
	op = *(*int32)(unsafe.Add(a, uint32(xy-4)))
	xz = op << (uint(xx) % 32)
	xA = bA + xz
	Ud = *(*int32)(unsafe.Add(a, uint32(xA)))
	if Ud == -1 {
		goto eq
	}
	jO = f4
er:
	oq = ba + op*56
	xB = *(*int32)(unsafe.Add(a, uint32(oq)+40))
	if 0 <= xB {
		goto es
	}
et:
	xF = *(*int32)(unsafe.Add(a, uint32(oq)+16))
	if xF != 0 {
		goto eu
	}
ev:
	*(*int32)(unsafe.Add(a, uint32(jN+xz))) = jO
	xK = 1
	xL = f5 - xK
	if xL != 0 {
		f4 = jO + xK
		f5 = xL
		goto bQ
	}
ep:
	xP = 0
	*(*int32)(unsafe.Add(a, uint32(xu))) = xP
	ot = 1
	ov = xP
	bB = ot
	ou = ov
ew:
	if ou < bB {
		goto ex
	}
	oA = bB
ey:
	if bB != oA {
		ot = oA
		ov = bB
		bB = ot
		ou = ov
		goto ew
	}
	if bB <= 0 {
		jU = ol
		goto bR
	}
	xV = 3
	xW = int32(uint32(f3+31)>>(uint(xV)%32)) & 536870908
	oB = bB
	oC = ol
ez:
	f7 = oB
	oD = f3<<(uint(xV)%32) + bA - 4 + oB<<2
eA:
	f8 = *(*int32)(unsafe.Add(a, uint32(oD)))
	cn = ba + f8*56
	xX = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if uint32(xX) < 2 {
		goto eB
	}
	xY = 2
	xZ = f8 << (uint(xY) % 32)
	Uh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Ui = *(*int32)(unsafe.Add(a, uint32(cn)+24))
	Uj = *(*int32)(unsafe.Add(a, uint32(cn)+28))
	x0 = 0
	bC = x0
	d7 = oC
	oE = x0
eC:
	bD = *(*int32)(unsafe.Add(a, uint32(Uh+Ui<<(uint(xY)%32)+oE<<2)))
	if Uj == bD {
		co = bC
		cp = d7
		goto L
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(cn)+36))
	Uk = *(*int32)(unsafe.Add(a, uint32(ba+bD*56)+36))
	if x1 < Uk {
		goto eD
	}
	x4 = bD
eE:
	if x4 == f8 {
		goto eF
	}
	x9 = bD << 2
	Un = *(*int32)(unsafe.Add(a, uint32(bA+x9)))
	Uo = *(*int32)(unsafe.Add(a, uint32(xZ+bA)))
	if Un <= Uo {
		co = bC
		cp = d7
		goto L
	}
	Up = *(*int32)(unsafe.Add(a, uint32(x9+jN)))
	Uq = *(*int32)(unsafe.Add(a, uint32(jN+xZ)))
	if Uq <= Up {
		co = bC
		cp = d7
		goto L
	}
	Ur = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = Ur | 131072
	co = bC
	cp = d7&-25 | 16
L:
	ya = oE + 1
	if uint32(ya) < uint32(xX) {
		bC = co
		d7 = cp
		oE = ya
		goto eC
	}
	if co != 0 {
		goto eG
	}
eH:
	if 2 <= f7 {
		oB = f7 - 1
		oC = cp
		goto ez
	}
	jU = cp
bR:
	if 32769 <= uint32(jM) {
		goto eI
	}
eJ:
	if uint32(jL) < 32769 {
		oI = jU
		goto bP
	}
	Fn9443(m, cl)
	a = m.M
	Ux = m.ExcPending
	if Ux != 0 {
		goto a
	}
	oI = jU
bP:
	Uy = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = Uy | oI
	m.G0 = ok
	yj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if yj&16777216 != 0 {
		goto eK
	}
	oN = yj
eL:
	yq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ge = oN<<4&536870912 | oN<<2&268435456
	yr = m.G0
	d = yr + -64
	m.G0 = d
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	UP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	UQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 4194304 < uint32(bb*(UP+UQ)) {
		aS = l0
		cF = l1
		am = l2
		lq = -1
		lr = d
		eB = fU
		goto ab
	}
	UR = base.B2i32(uint32(bb) < 1073741824)
	if UR == 0 {
		goto eM
	}
	ys = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(bb) < 1073741824 {
		goto eN
	}
	yt = 1073741824
eO:
	oO = yt << 2
	jV = (oO + 4) & -8
	gf = *(*int32)(unsafe.Add(a, uint32(l1)))
	yu = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	oP = *(*int32)(unsafe.Add(a, uint32(gf)))
	if uint32(jV) <= uint32(yu-oP) {
		goto eP
	}
	yv = jV + 16
	yw = yu - gf
	if uint32(yw) < uint32(yv) {
		goto eQ
	}
	oQ = yw
eR:
	d8 = Fn9490(m, oQ)
	a = m.M
	US = m.ExcPending
	if US != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(l1))) = d8
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = d8 + oQ
	yx = d8 + 16
	*(*int32)(unsafe.Add(a, uint32(d8))) = yx + jV
	gg = yx
eS:
	if oO != 0 {
		goto eT
	}
eU:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = gg
	UT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	UU = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	yy = UT + UU
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = yy
	oR = yy + 31
	aL = int32(uint32(oR) >> 5)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aL
	yz = 2
	c8 = aL * (bb<<(uint(yz)%32) | 1) << (uint(yz) % 32)
	if 32769 <= uint32(c8) {
		goto eV
	}
	oS = d - (c8+15)&-16
	m.G0 = oS
	jW = oS
	oT = oS
eW:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = jW
	if c8 != 0 {
		goto eX
	}
eY:
	yA = 2
	yB = jW + aL<<(uint(yA)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = yB
	gh = aL * bb << (uint(yA) % 32)
	yC = yB + gh
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = yC
	yD = gh + yC
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = yD
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gh + yD
	d9 = yr + -36
	yE = 0
	yF = m.G0
	ea = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ea == yE {
		goto ac
	}
	yG = *(*int32)(unsafe.Add(a, uint32(d9)+24))
	jX = *(*int32)(unsafe.Add(a, uint32(d9)+20))
	yH = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	yI = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	yJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	c9 = ge & 134217728
	jZ = yE
eZ:
	oU = yJ + jZ*56
	UX = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	if 0 <= UX {
		goto bS
	}
	yK = *(*int32)(unsafe.Add(a, uint32(oU)+12))
	if yK == 0 {
		goto bS
	}
	UY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	UZ = *(*int32)(unsafe.Add(a, uint32(oU)+8))
	yL = 28
	yM = UY + UZ*yL
	yN = ak * jZ << 2
	I = yI + yN
	aM = yN + yH
	n = yM
e0:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if gi == 137 {
		goto bT
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n+25))))
	yO = aN & 14
	if yO == 0 {
		goto bU
	}
	yP = 4
	U0 = *(*int32)(unsafe.Add(a, uint32(n+yP)))
	oV = int32(uint32(U0)>>(uint(yP)%32)) - 3
	yQ = int32(uint32(oV)>>5) << 2
	U1 = *(*int32)(unsafe.Add(a, uint32(I+yQ)))
	if int32(uint32(U1)>>(uint(oV)%32))&1 != 0 {
		goto bU
	}
	yR = yQ + aM
	U2 = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = int32(int64(U2) | int64(int32(1)<<(uint(oV)%32)))
bU:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(n+26))))
	if j0&6 == 0 {
		goto bV
	}
	if gi == 126 {
		goto bV
	}
	if gi != 78 {
		goto e1
	}
bV:
	if j0 != 8 {
		goto bW
	}
e1:
	U3 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	oW = int32(uint32(U3)>>4) - 3
	yS = int32(uint32(oW)>>5) << 2
	U4 = *(*int32)(unsafe.Add(a, uint32(I+yS)))
	if int32(uint32(U4)>>(uint(oW)%32))&1 != 0 {
		goto bW
	}
	yT = aM + yS
	U5 = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = int32(int64(U5) | int64(int32(1)<<(uint(oW)%32)))
bW:
	if ge&4194304 == 0 {
		goto aB
	}
	U6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+27))))
	if U6 != 8 {
		goto aB
	}
	if gi == 63 {
		goto d
	}
	U7 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	oX = int32(uint32(U7)>>4) - 3
	yU = int32(uint32(oX)>>5) << 2
	U8 = *(*int32)(unsafe.Add(a, uint32(I+yU)))
	if int32(uint32(U8)>>(uint(oX)%32))&1 != 0 {
		goto aB
	}
	yV = aM + yU
	U9 = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yV))) = int32(int64(U9) | int64(int32(1)<<(uint(oX)%32)))
aB:
	switch gi - 22 {
	case 0:
		goto e2
	case 1, 2:
		goto e3
	case 3:
		goto e4
	case 4, 12, 13, 14, 15, 28, 44, 45, 53, 54, 62, 65, 71, 74, 84, 103, 110, 111, 112, 113, 118, 133, 143, 146, 161, 163, 181:
		goto e5
	case 5, 6:
		goto e6
	case 7, 185:
		goto e7
	case 8:
		goto e8
	case 9, 29, 55, 95, 130, 147:
		goto e9
	case 10:
		goto fa
	case 11:
		goto fb
	default:
	case 49:
		goto aC
	case 50:
		goto fc
	case 56, 104:
		goto fd
	case 102:
		goto fe
	case 125:
		goto ff
	case 131:
		goto i
	case 138:
		goto fg
	case 160:
		goto fh
	}
d:
	VR = int32(*(*uint8)(unsafe.Add(a, uint32(n+27))))
	if VR&14 == 0 {
		goto bT
	}
	VS = *(*int32)(unsafe.Add(a, uint32(n+12)))
	zA = 3
	zB = int32(uint32(VS)>>4) - zA
	zC = I + int32(uint32(zB)>>(uint(zA)%32))&536870908
	VT = *(*int32)(unsafe.Add(a, uint32(zC)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = int32(int64(VT) | int64(int32(1)<<(uint(zB)%32)))
bT:
	zD = n + 28
	if uint32(zD) < uint32(yM+yK*yL) {
		n = zD
		goto e0
	}
bS:
	zE = jZ + 1
	if zE != ea {
		jZ = zE
		goto eZ
	}
	pa = ea + 31
	gj = int32(uint32(pa) >> 5)
	j1 = gj << 2
	if 262176 <= uint32(pa) {
		goto fi
	}
	zF = yF - (j1+15)&1073741808
	m.G0 = zF
	aO = zF
fj:
	zG = 0
	if j1 != 0 {
		goto fk
	}
fl:
	if ea != 1 {
		goto fm
	}
	pc = zG
fn:
	zJ = aO + int32(uint32(pc)>>3)&536870908
	VX = *(*int32)(unsafe.Add(a, uint32(zJ)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = int32(int64(VX) | int64(int32(1)<<(uint(pc)%32)))
fo:
	if gj == 0 {
		goto ac
	}
	zK = 2
	bc = ak << (uint(zK) % 32)
	zL = ak & 3
fp:
	da = 0
M:
	VY = *(*int32)(unsafe.Add(a, uint32(aO+da<<2)))
	if VY == 0 {
		goto fq
	}
	pd = gj<<5 - 33
	pe = gj << (uint(zK) % 32)
fr:
	zN = *(*int32)(unsafe.Add(a, uint32(pe+(aO-4))))
	if zN != 0 {
		goto fs
	}
	zO = pe - 4
	if zO != 0 {
		pd = pd - 32
		pe = zO
		goto fr
	}
	eb = -1
ft:
	zU = aO + int32(uint32(eb)>>3)&536870908
	V0 = *(*int32)(unsafe.Add(a, uint32(zU)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = V0 & base.I32_rotl(int32(-2), eb)
	zV = 0
	cq = yJ + eb*56
	V1 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if zV <= V1 {
		da = zV
		goto M
	}
	j3 = eb * ak
	pf = j3 << 2
	gk = yG + pf
	V2 = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	if V2 != 0 {
		goto fu
	}
	if bc == 0 {
		goto bX
	}
	base.MemoryFill(m, gk, int32(0), bc)
bX:
	if ak == 0 {
		j9 = j3
		goto aD
	}
fv:
	Aa = yI + pf
	Ab = yH + pf
	Ac = 0
	if ak != 1 {
		goto fw
	}
	Aj = Ac
fx:
	j8 = Aj << 2
	Wo = *(*int32)(unsafe.Add(a, uint32(j8+Ab)))
	Wp = *(*int32)(unsafe.Add(a, uint32(j8+gk)))
	Wq = *(*int32)(unsafe.Add(a, uint32(j8+Aa)))
	*(*int32)(unsafe.Add(a, uint32(jY+j8))) = Wo | Wp&(Wq^-1)
	j9 = j3
aD:
	gm = 0
	Ak = jX + j9<<2
	if bc == gm {
		po = gm
		goto bY
	}
	pl = Ak
	pm = jY
	Al = bc
fy:
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(pl))))
	An = int32(*(*uint8)(unsafe.Add(a, uint32(pm))))
	if Am == An {
		goto fz
	}
	po = Am - An
bY:
	if po == 0 {
		da = gm
		goto M
	}
	if bc != 0 {
		goto fA
	}
fB:
	ka = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	if ka == 0 {
		da = gm
		goto M
	}
	Wr = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Ws = *(*int32)(unsafe.Add(a, uint32(cq)+24))
	Ap = Wr + Ws<<2
	Aq = 0
	if ka != 1 {
		goto fC
	}
	AA = Aq
fD:
	AB = *(*int32)(unsafe.Add(a, uint32(Ap+AA<<2)))
	AC = aO + int32(uint32(AB)>>3)&536870908
	Wv = *(*int32)(unsafe.Add(a, uint32(AC)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = int32(int64(Wv) | int64(int32(1)<<(uint(AB)%32)))
	goto fp
B:
	return d0
a:
	return 0
dF:
	nW = aK
fE:
	*(*int32)(unsafe.Add(a, uint32(nW+20))) = 0
	wo = nW + 56
	if uint32(wo) < uint32(nV) {
		nW = wo
		goto fE
	}
	d1 = aK
	jq = 0
fF:
	To = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	if To < 0 {
		goto fG
	}
	*(*int64)(unsafe.Add(a, uint32(d1)+16)) = 0
	c5 = jq
bZ:
	wD = d1 + 56
	if uint32(wD) < uint32(nV) {
		d1 = wD
		jq = c5
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c5
	if uint32(c5) < 1073741824 {
		jt = c5 << 2
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(fV))) = c5
	Fn11874(m, 1, 9229884, fV)
	a = m.M
	Tz = m.ExcPending
	if Tz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	fW = *(*int32)(unsafe.Add(a, uint32(d1)+16))
	if fW == 0 {
		c5 = jq
		goto bZ
	}
	wp = fW & 3
	wq = *(*int32)(unsafe.Add(a, uint32(d1)))
	wr = 0
	if 4 <= uint32(fW) {
		goto fH
	}
	wy = wr
fI:
	nY = wq + wy<<2
	wz = wp
fJ:
	Tx = *(*int32)(unsafe.Add(a, uint32(nY)))
	wA = aK + Tx*56
	Ty = *(*int32)(unsafe.Add(a, uint32(wA)+20))
	wB = 1
	*(*int32)(unsafe.Add(a, uint32(wA)+20)) = Ty + wB
	wC = wz - wB
	if wC != 0 {
		nY = nY + 4
		wz = wC
		goto fJ
	}
fK:
	c5 = jq + fW
	goto bZ
fH:
	d2 = wq
	ws = wr
fL:
	Tp = *(*int32)(unsafe.Add(a, uint32(d2)))
	jr = 56
	wt = aK + Tp*jr
	Tq = *(*int32)(unsafe.Add(a, uint32(wt)+20))
	js = 1
	*(*int32)(unsafe.Add(a, uint32(wt)+20)) = Tq + js
	wu = 4
	Tr = *(*int32)(unsafe.Add(a, uint32(d2+wu)))
	wv = aK + Tr*jr
	Ts = *(*int32)(unsafe.Add(a, uint32(wv)+20))
	*(*int32)(unsafe.Add(a, uint32(wv)+20)) = Ts + js
	Tt = *(*int32)(unsafe.Add(a, uint32(d2+8)))
	ww = aK + Tt*jr
	Tu = *(*int32)(unsafe.Add(a, uint32(ww)+20))
	*(*int32)(unsafe.Add(a, uint32(ww)+20)) = Tu + js
	Tv = *(*int32)(unsafe.Add(a, uint32(d2+12)))
	wx = aK + Tv*jr
	Tw = *(*int32)(unsafe.Add(a, uint32(wx)+20))
	*(*int32)(unsafe.Add(a, uint32(wx)+20)) = Tw + js
	nX = ws + wu
	if fW&-4 != nX {
		d2 = d2 + 16
		ws = nX
		goto fL
	}
	if wp == 0 {
		goto fK
	}
	wy = nX
	goto fI
dH:
	*(*int32)(unsafe.Add(a, uint32(fX))) = ju + nZ
	jv = nZ
	goto dK
dI:
	n0 = wG
	goto dJ
dL:
	base.MemoryFill(m, jv, int32(0), jt)
	goto dM
dN:
	fY = aK
	jw = 0
fM:
	TB = *(*int32)(unsafe.Add(a, uint32(fY+4)))
	if TB < 0 {
		goto fN
	}
	wK = jw
fO:
	wL = fY + 56
	if uint32(wL) < uint32(nV) {
		fY = wL
		jw = wK
		goto fM
	}
	goto dO
fN:
	*(*int32)(unsafe.Add(a, uint32(fY+24))) = jw
	wJ = fY + 20
	TC = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = 0
	wK = TC + jw
	goto fO
dP:
	n1 = wM
	jx = 0
fP:
	jy = aK + jx*56
	TD = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	if 0 <= TD {
		jA = n1
		goto b0
	}
	wN = *(*int32)(unsafe.Add(a, uint32(jy)+16))
	if wN == 0 {
		jA = n1
		goto b0
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(jy)))
	fZ = 0
	wO = wN
fQ:
	if fZ == 0 {
		goto fR
	}
	wP = *(*int32)(unsafe.Add(a, uint32(n2+fZ<<2)))
	n3 = n2
	wQ = fZ
fS:
	TF = *(*int32)(unsafe.Add(a, uint32(n3)))
	if TF == wP {
		n4 = wO
		goto fT
	}
	wR = wQ - 1
	if wR != 0 {
		n3 = n3 + 4
		wQ = wR
		goto fS
	}
	wS = wP
fU:
	jz = aK + wS*56
	TG = *(*int32)(unsafe.Add(a, uint32(jz)+24))
	wT = 2
	TH = *(*int32)(unsafe.Add(a, uint32(jz)+20))
	*(*int32)(unsafe.Add(a, uint32(jv+TG<<(uint(wT)%32)+TH<<(uint(wT)%32)))) = jx
	TI = *(*int32)(unsafe.Add(a, uint32(jz)+20))
	*(*int32)(unsafe.Add(a, uint32(jz)+20)) = TI + 1
	TJ = *(*int32)(unsafe.Add(a, uint32(jy)+16))
	n4 = TJ
fT:
	wU = fZ + 1
	if uint32(wU) < uint32(n4) {
		fZ = wU
		wO = n4
		goto fQ
	}
	TK = *(*int32)(unsafe.Add(a, uint32(l2)))
	jA = TK
b0:
	wV = jx + 1
	if uint32(wV) < uint32(jA) {
		n1 = jA
		jx = wV
		goto fP
	}
	goto dQ
fR:
	TE = *(*int32)(unsafe.Add(a, uint32(n2)))
	wS = TE
	goto fU
dR:
	Fn9375(m, l0, 4, 8766995, l2)
	a = m.M
	TM = m.ExcPending
	if TM != 0 {
		goto a
	}
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = 0
	goto aA
dU:
	TO = Fn9490(m, jB)
	a = m.M
	TP = m.ExcPending
	if TP != 0 {
		goto a
	}
	bz = TO
	goto dV
dW:
	base.MemoryFill(m, bz, int32(255), wX)
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	TU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(n7))) = -2
	n8 = TU + 0
	TV = *(*int32)(unsafe.Add(a, uint32(n8)+16))
	if TV != 0 {
		goto fV
	}
fW:
	w0 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = w0 + 1
	*(*int32)(unsafe.Add(a, uint32(n7))) = w0
	goto d0
fV:
	n9 = 0
	wY = n5
fX:
	TW = *(*int32)(unsafe.Add(a, uint32(n8)))
	TX = *(*int32)(unsafe.Add(a, uint32(TW+n9)))
	Fn9366(m, bz, n6, l2, TX)
	a = m.M
	wZ = wY + 1
	TY = *(*int32)(unsafe.Add(a, uint32(n8)+16))
	if uint32(wZ) < uint32(TY) {
		n9 = n9 + 4
		wY = wZ
		goto fX
	}
	goto fW
d1:
	oa = w1
	goto bO
d2:
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = -1
	goto aA
d5:
	c6 = jC
	goto ay
d7:
	w5 = jD
fY:
	oe = *(*int32)(unsafe.Add(a, uint32(X+w5*56)+28))
	w6 = *(*int32)(unsafe.Add(a, uint32(bz+oe<<2)))
	if w6 < od {
		w5 = oe
		goto fY
	}
	of = w6
	jF = oe
	goto d8
d9:
	w7 = jE
fZ:
	og = *(*int32)(unsafe.Add(a, uint32(X+w7*56)+28))
	T4 = *(*int32)(unsafe.Add(a, uint32(bz+og<<2)))
	if T4 < of {
		w7 = og
		goto fZ
	}
	oh = og
	goto ea
ec:
	*(*int32)(unsafe.Add(a, uint32(xb)+40)) = c7
	*(*int32)(unsafe.Add(a, uint32(jG)+44)) = jH
	goto az
ef:
	xh = jJ
	oi = 0
f0:
	oj = *(*int32)(unsafe.Add(a, uint32(X+xh*56)+28))
	if oj < 0 {
		xk = oi
		goto f1
	}
	xi = oi + 1
	xj = *(*int32)(unsafe.Add(a, uint32(X+oj*56)+36))
	if xj < 0 {
		xh = oj
		oi = xi
		goto f0
	}
	xk = xj + xi
f1:
	*(*int32)(unsafe.Add(a, uint32(xg)+36)) = xk
	goto eg
eh:
	T9 = Fn9490(m, jL)
	a = m.M
	Ua = m.ExcPending
	if Ua != 0 {
		goto a
	}
	om = *(*int32)(unsafe.Add(a, uint32(l2)))
	oo = int32(uint32(om+31)>>3) & 536870908
	xo = ok
	xp = om
	xq = (om<<2 + 4) & -8
	cl = T9
	goto ei
ej:
	base.MemoryFill(m, cm, int32(0), oo)
	goto ek
el:
	Ub = Fn9490(m, jM)
	a = m.M
	Uc = m.ExcPending
	if Uc != 0 {
		goto a
	}
	bA = Ub
	goto em
en:
	base.MemoryFill(m, bA, int32(255), xs)
	goto eo
eq:
	*(*int32)(unsafe.Add(a, uint32(xA))) = f4
	jO = f4 + 1
	goto er
b1:
	xO = 1
	*(*int32)(unsafe.Add(a, uint32(xN))) = int32(int64(xM) | int64(xO<<(uint(os)%32)))
	*(*int32)(unsafe.Add(a, uint32(xy))) = os
	f4 = jO
	f5 = f5 + xO
	goto bQ
es:
	f6 = xB
f2:
	xC = cm + int32(uint32(f6)>>3)&536870908
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	if int32(uint32(xD)>>(uint(f6)%32))&1 == 0 {
		xM = xD
		os = f6
		xN = xC
		goto b1
	}
	xE = *(*int32)(unsafe.Add(a, uint32(ba+f6*56)+44))
	if 0 <= xE {
		f6 = xE
		goto f2
	}
	goto et
eu:
	Ue = *(*int32)(unsafe.Add(a, uint32(oq)))
	xG = xF
	or = Ue
f3:
	jP = *(*int32)(unsafe.Add(a, uint32(or)))
	Uf = *(*int32)(unsafe.Add(a, uint32(ba+jP*56)+28))
	if op != Uf {
		goto f4
	}
f5:
	xJ = xG - 1
	if xJ != 0 {
		xG = xJ
		or = or + 4
		goto f3
	}
	goto ev
f4:
	xH = cm + int32(uint32(jP)>>3)&536870908
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	if int32(uint32(xI)>>(uint(jP)%32))&1 == 0 {
		xM = xI
		os = jP
		xN = xH
		goto b1
	}
	goto f5
ex:
	jQ = bB
	ow = ou
f6:
	Ug = *(*int32)(unsafe.Add(a, uint32(xu+ow<<2)))
	xQ = *(*int32)(unsafe.Add(a, uint32(ba+Ug*56)+40))
	if 0 <= xQ {
		goto f7
	}
	oz = jQ
f8:
	xU = ow + 1
	if xU != bB {
		jQ = oz
		ow = xU
		goto f6
	}
	oA = oz
	goto ey
f7:
	xR = jQ
	ox = bA + f3<<3 + jQ<<2
	oy = xQ
f9:
	*(*int32)(unsafe.Add(a, uint32(ox))) = oy
	xS = xR + 1
	xT = *(*int32)(unsafe.Add(a, uint32(ba+oy*56)+44))
	if 0 <= xT {
		xR = xS
		ox = ox + 4
		oy = xT
		goto f9
	}
	oz = xS
	goto f8
eB:
	if base.B2i32(f7 < 2) == 0 {
		f7 = f7 - 1
		oD = oD - 4
		goto eA
	}
	jU = oC
	goto bR
eD:
	x2 = bD
ga:
	x3 = 56
	oF = *(*int32)(unsafe.Add(a, uint32(ba+x2*x3)+28))
	Ul = *(*int32)(unsafe.Add(a, uint32(ba+oF*x3)+36))
	if x1 < Ul {
		x2 = oF
		goto ga
	}
	x4 = oF
	goto eE
eF:
	Um = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = Um | 65536
	if bC != 0 {
		goto b2
	}
	if xW == 0 {
		goto b2
	}
	base.MemoryFill(m, cm, int32(0), xW)
b2:
	x5 = d7 & -9
	x6 = cm + int32(uint32(bD)>>3)&536870908
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	if int32(uint32(x7)>>(uint(bD)%32))&1 != 0 {
		co = bC
		cp = x5
		goto L
	}
	x8 = 1
	*(*int32)(unsafe.Add(a, uint32(x6))) = int32(int64(x7) | int64(x8<<(uint(bD)%32)))
	*(*int32)(unsafe.Add(a, uint32(cl+bC<<2))) = bD
	co = bC + x8
	cp = x5
	goto L
eG:
	yb = co
gb:
	f9 = yb - 1
	Us = *(*int32)(unsafe.Add(a, uint32(cl+f9<<2)))
	jR = Us
gc:
	ga = ba + jR*56
	yc = *(*int32)(unsafe.Add(a, uint32(ga)+32))
	if 0 <= yc {
		jR = yc
		goto gc
	}
	if jR == f8 {
		gb = f9
		goto aE
	}
	if jR != 0 {
		goto gd
	}
ge:
	*(*int32)(unsafe.Add(a, uint32(ga)+32)) = f8
	yd = *(*int32)(unsafe.Add(a, uint32(ga)+20))
	if yd == 0 {
		gb = f9
		goto aE
	}
	Uu = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Uv = *(*int32)(unsafe.Add(a, uint32(ga)+24))
	ye = 0
	oG = Uu + Uv<<2
	jS = f9
gf:
	jT = *(*int32)(unsafe.Add(a, uint32(oG)))
	yf = cm + int32(uint32(jT)>>3)&536870908
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	if int32(uint32(yg)>>(uint(jT)%32))&1 == 0 {
		goto gg
	}
	oH = jS
gh:
	yi = ye + 1
	if uint32(yi) < uint32(yd) {
		ye = yi
		oG = oG + 4
		jS = oH
		goto gf
	}
	gb = oH
aE:
	if gb != 0 {
		yb = gb
		goto gb
	}
	goto eH
gd:
	Ut = *(*int32)(unsafe.Add(a, uint32(ga)+28))
	if Ut < 0 {
		gb = f9
		goto aE
	}
	goto ge
gg:
	yh = 1
	*(*int32)(unsafe.Add(a, uint32(yf))) = int32(int64(yg) | int64(yh<<(uint(jT)%32)))
	*(*int32)(unsafe.Add(a, uint32(cl+jS<<2))) = jT
	oH = jS + yh
	goto gh
eI:
	Fn9443(m, bA)
	a = m.M
	Uw = m.ExcPending
	if Uw != 0 {
		goto a
	}
	goto eJ
eK:
	Uz = m.G0
	gc = Uz - 16
	m.G0 = gc
	gd = *(*int32)(unsafe.Add(a, _consts[0]))
	UA = Fn27978(m, 9287820, 22, 1, gd)
	a = m.M
	UB = m.ExcPending
	if UB != 0 {
		goto a
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if oJ != 0 {
		goto gi
	}
	UG = Fn27978(m, 8676231, 6, 1, gd)
	a = m.M
	UH = m.ExcPending
	if UH != 0 {
		goto a
	}
b3:
	UI = Fn27978(m, 9349437, 2, 1, gd)
	a = m.M
	UJ = m.ExcPending
	if UJ != 0 {
		goto a
	}
	yn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if yn != 0 {
		goto gj
	}
gk:
	m.G0 = gc + 16
	UO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	oN = UO
	goto eL
gi:
	yk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if yk == 0 {
		goto b4
	}
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+4))
	if yl == 0 {
		goto b4
	}
	ym = 16
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = oJ + ym
	*(*int32)(unsafe.Add(a, uint32(gc))) = yl + ym
	UC = Fn27967(m, gd, 8561973, gc)
	a = m.M
	UD = m.ExcPending
	if UD != 0 {
		goto a
	}
	goto b3
b4:
	UE = Fn27971(m, oJ+16, gd)
	a = m.M
	UF = m.ExcPending
	if UF != 0 {
		goto a
	}
	goto b3
gj:
	oK = 0
	oL = 4
	yo = yn
gl:
	UK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	UL = *(*int32)(unsafe.Add(a, uint32(UK+oL)))
	if UL < 0 {
		goto gm
	}
	oM = yo
gn:
	yp = oK + 1
	if uint32(yp) < uint32(oM) {
		oK = yp
		oL = oL + 56
		yo = oM
		goto gl
	}
	goto gk
gm:
	Fn9376(m, l2, oK, 0)
	a = m.M
	UM = m.ExcPending
	if UM != 0 {
		goto a
	}
	UN = *(*int32)(unsafe.Add(a, uint32(l2)))
	oM = UN
	goto gn
gp:
	if lq == -1 {
		d0 = eB
		goto B
	}
	acW = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+19)))
	if acW&8 != 0 {
		goto gq
	}
gr:
	FA = 0
	acY = m.G0
	eC = acY - 16
	m.G0 = eC
	FB = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if FB == FA {
		goto gs
	}
	an = FB
gt:
	as = *(*int32)(unsafe.Add(a, uint32(aS)+60))
	if as <= 0 {
		goto b5
	}
	FH = as & 3
	FI = 0
	if 4 <= uint32(as) {
		goto gu
	}
	ru = FI
gv:
	FK = FH
	ha = an + ru<<5
	rv = ru
gw:
	*(*int32)(unsafe.Add(a, uint32(ha))) = rv
	*(*int32)(unsafe.Add(a, uint32(ha+12))) = -1
	*(*int64)(unsafe.Add(a, uint32(ha+4))) = -1
	FL = 1
	FM = FK - FL
	if FM != 0 {
		FK = FM
		ha = ha + 32
		rv = rv + FL
		goto gw
	}
b5:
	eG = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if eG <= as {
		goto b6
	}
	rw = (eG - as) & 7
	if rw != 0 {
		goto gx
	}
	rx = as
gy:
	if 4294967288 < uint32(as-eG) {
		goto b6
	}
	H = an + rx<<5
	FP = eG - rx
gz:
	O = -1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(H))) = O
	*(*int64)(unsafe.Add(a, uint32(H+32))) = O
	*(*int64)(unsafe.Add(a, uint32(H+40))) = O
	*(*int64)(unsafe.Add(a, uint32(H - -64))) = O
	*(*int64)(unsafe.Add(a, uint32(H+72))) = O
	*(*int64)(unsafe.Add(a, uint32(H+96))) = O
	*(*int64)(unsafe.Add(a, uint32(H+104))) = O
	*(*int64)(unsafe.Add(a, uint32(H+128))) = O
	*(*int64)(unsafe.Add(a, uint32(H+136))) = O
	*(*int64)(unsafe.Add(a, uint32(H+160))) = O
	*(*int64)(unsafe.Add(a, uint32(H+168))) = O
	*(*int64)(unsafe.Add(a, uint32(H+192))) = O
	*(*int64)(unsafe.Add(a, uint32(H+200))) = O
	*(*int64)(unsafe.Add(a, uint32(H+232))) = O
	*(*int64)(unsafe.Add(a, uint32(H+224))) = O
	FQ = FP - 8
	if FQ != 0 {
		H = H + 256
		FP = FQ
		goto gz
	}
b6:
	lw = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if 0 <= lw-1 {
		goto gA
	}
gB:
	F3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if F3 == 0 {
		cH = aS
		rT = cF
		y = am
		rU = as
		lI = an
		GC = eC
		GD = eG
		rV = eB
		goto gC
	}
	adb = *(*int32)(unsafe.Add(a, uint32(am)+32))
	ry = aS
	rz = cF
	rA = am
	rB = as
	rC = an
	rD = F3
	rE = eC
	lA = FA
	lB = adb
	rF = eG
	rG = eB
gD:
	F4 = *(*int32)(unsafe.Add(a, uint32(lB+lA<<2)))
	if F4 != 0 {
		goto gE
	}
	rK = ry
	rL = rz
	rM = rA
	rN = rB
	rO = rC
	rP = rD
	rQ = rE
	Gz = lA
	GA = lB
	rR = rF
	rS = rG
gF:
	GB = Gz + 1
	if GB != rP {
		ry = rK
		rz = rL
		rA = rM
		rB = rN
		rC = rO
		rD = rP
		rE = rQ
		lA = GB
		lB = GA
		rF = rR
		rG = rS
		goto gD
	}
	cH = rK
	rT = rL
	y = rM
	rU = rN
	lI = rO
	GC = rQ
	GD = rR
	rV = rS
gC:
	if 0 < rU {
		goto gG
	}
	lL = rU
	rX = GD
gH:
	if lL < rX {
		goto gI
	}
gJ:
	m.G0 = GC + 16
	GO = m.G0
	adS = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if adS == 0 {
		goto ad
	}
	hf = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hf == 0 {
		goto ad
	}
	GP = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if GP == 0 {
		goto ad
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	r0 = rZ + 31
	hg = int32(uint32(r0) >> 5)
	lN = hg << 2
	if 262176 <= uint32(r0) {
		goto gK
	}
	GQ = GO - (lN+15)&1073741808
	m.G0 = GQ
	cI = GQ
gL:
	if lN != 0 {
		goto gM
	}
gN:
	if 0 < rZ {
		goto gO
	}
gP:
	if hg != 0 {
		goto gQ
	}
gR:
	if uint32(r0) < 262176 {
		goto ad
	}
	Fn9443(m, cI)
	a = m.M
	aet = m.ExcPending
	if aet != 0 {
		goto a
	}
ad:
	m.G0 = GO
	aU = 0
	lR = m.G0
	aeu = *(*int32)(unsafe.Add(a, uint32(y)+24))
	hj = aeu * 12
	if 32769 <= uint32(hj) {
		goto gS
	}
	sa = lR - (hj+15)&-16
	m.G0 = sa
	sb = sa
	sc = sa
gT:
	aex = *(*int32)(unsafe.Add(a, uint32(y)+24))
	hk = aex << 2
	if 32769 <= uint32(hk) {
		goto gU
	}
	sd = sb - (hk+15)&-16
	m.G0 = sd
	Hn = sd
	se = sd
gV:
	Ho = *(*int32)(unsafe.Add(a, uint32(y)+24))
	hl = Ho << 2
	if 32769 <= uint32(hl) {
		goto gW
	}
	Hp = Hn - (hl+15)&-16
	m.G0 = Hp
	sf = Ho
	lS = Hp
gX:
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = sf
	if sf <= 0 {
		goto gY
	}
	aeD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	cL = cH
	eK = rT
	k = y
	eL = 0
	eM = hj
	du = lS - 4
	hm = aU
	hn = aU
	ho = aU
	eN = lR
	eO = hl
	eP = hk
	hp = aU
	hq = aU
	hr = aU
	hs = aU
	ht = aU
	dv = lS
	bS = sc
	lT = aeD
	hu = aU
	hv = aU
	cM = se
	hw = aU
	eQ = rV
gZ:
	Hq = hu << 5
	lU = lT + Hq
	aeE = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+28)))
	if aeE&1 != 0 {
		b5 = cL
		dx = eK
		l = k
		hF = eL
		dy = eM
		hG = du
		hH = hm
		hI = hn
		hJ = ho
		dz = eN
		dA = eO
		dB = eP
		hK = hp
		hL = hq
		hM = hr
		hN = hs
		hO = ht
		dC = dv
		dD = bS
		hP = lT
		hQ = hv
		dE = cM
		hR = hw
		dF = eQ
		goto N
	}
	aeF = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	if 0 <= aeF {
		b5 = cL
		dx = eK
		l = k
		hF = eL
		dy = eM
		hG = du
		hH = hm
		hI = hn
		hJ = ho
		dz = eN
		dA = eO
		dB = eP
		hK = hp
		hL = hq
		hM = hr
		hN = hs
		hO = ht
		dC = dv
		dD = bS
		hP = lT
		hQ = hv
		dE = cM
		hR = hw
		dF = eQ
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(bS+hu*12))) = -4294967296
	Hr = 2
	*(*int32)(unsafe.Add(a, uint32(cM+eL<<(uint(Hr)%32)))) = hu
	aeG = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+28)))
	aeH = aeG | Hr
	*(*uint8)(unsafe.Add(a, uint32(lU)+28)) = uint8(aeH)
	sg = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(sg+Hq)+4)) = hn
	Hs = 1
	Ht = hn + Hs
	Hu = eL + Hs
	if eL < 0 {
		goto g0
	}
	dw = Hu
	sh = hm
	cN = Ht
	si = ho
	sj = hp
	sk = hq
	sl = hr
	sm = hs
	sn = ht
	so = sg
	sp = hv
	bm = hw
b7:
	Hv = cM + dw<<2
	bn = *(*int32)(unsafe.Add(a, uint32(Hv-4)))
	z = bS + bn*12
	aeI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	sq = aeI
	lV = sh
	hx = si
	aV = sj
	aW = sk
	at = sl
	hy = sm
	aX = sn
	sr = so
	hz = sp
g1:
	if sq < 0 {
		goto b8
	}
	Hw = 5
	Hx = *(*int32)(unsafe.Add(a, uint32(sr+sq<<(uint(Hw)%32))+4))
	lW = sr + bn<<(uint(Hw)%32)
	aeJ = *(*int32)(unsafe.Add(a, uint32(lW)+4))
	if aeJ <= Hx {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(lW)+4)) = Hx
	aeK = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+28)))
	aeL = aeK & 253
	*(*uint8)(unsafe.Add(a, uint32(lW)+28)) = uint8(aeL)
b8:
	aeM = *(*int32)(unsafe.Add(a, uint32(z)))
	switch aeM - 1 {
	case 0:
		goto g2
	case 1:
		goto g3
	case 2:
		goto g4
	case 3:
		goto g5
	case 4:
		goto g6
	case 5:
		goto g7
	case 6:
		goto g8
	case 7:
		goto g9
	case 8:
		goto ha
	case 9:
		goto hb
	case 10:
		H1 = lV
		H2 = hx
		H3 = aV
		H4 = aW
		H5 = at
		H6 = hy
		H7 = aX
		H8 = hz
		goto b9
	default:
	}
	aeR = *(*int32)(unsafe.Add(a, uint32(k)+40))
	bT = aV
	bU = aW
	bV = aeR + bn<<5 + 12
	bW = aX
	bX = hz
	bY = 0
v:
	bo = bY
	au = bT
	av = bU
	lX = bV
	aw = bW
	D = bX
p:
	switch bo {
	case 0:
		goto hc
	case 1:
		goto hd
	case 2:
		goto he
	case 3:
		goto hf
	case 4:
		goto hg
	case 5:
		goto hh
	case 6:
		goto hi
	case 7:
		goto hj
	default:
	}
	afg = *(*int32)(unsafe.Add(a, uint32(k)+36))
	sF = afg + D*36
	afh = *(*int32)(unsafe.Add(a, uint32(sF)))
	if bn != afh {
		goto hk
	}
	HL = 24
hl:
	bo = 0
	lX = HL + sF
	goto p
eM:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	Fn11874(m, 1, 9229884, d)
	a = m.M
	acV = m.ExcPending
	if acV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	*(*int32)(unsafe.Add(a, uint32(dk)+20)) = Ds
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = 36
	Fn11874(m, 1, 9229884, dk+16)
	a = m.M
	acU = m.ExcPending
	if acU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.G0 = lr - -64
	goto gp
eN:
	yt = bb
	goto eO
eP:
	*(*int32)(unsafe.Add(a, uint32(gf))) = jV + oP
	gg = oP
	goto eS
eQ:
	oQ = yv
	goto eR
eT:
	base.MemoryFill(m, gg, int32(0), oO)
	goto eU
eV:
	UV = Fn9490(m, c8)
	a = m.M
	UW = m.ExcPending
	if UW != 0 {
		goto a
	}
	jW = UV
	oT = d
	goto eW
eX:
	base.MemoryFill(m, jW, int32(0), c8)
	goto eY
ac:
	m.G0 = yF
	if ge&536870912 != 0 {
		goto hn
	}
ho:
	WX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	WY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ps = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if gh != 0 {
		goto hp
	}
hq:
	AG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if AG != 0 {
		goto hr
	}
hs:
	if bb != 0 {
		goto ht
	}
	Z = l0
	cD = l1
	aQ = l2
	em = aL
	qD = ps
	kQ = ge
	dk = d
	CX = ys
	qE = bb
	CY = oT
	qF = c8
	CZ = gg
	kR = fU
hu:
	aas = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	aat = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	kS = (aas + aat) << 2
	if 32769 <= uint32(kS) {
		goto hv
	}
	C2 = CY - (kS+15)&-16
	m.G0 = C2
	en = C2
hw:
	if qE != 0 {
		goto hx
	}
hy:
	if kQ&268435456 != 0 {
		goto hz
	}
hA:
	Ds = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	Ti = base.I64_extend_i32_u(Ds) * 36
	if base.I32_wrap_i64(int64(uint64(Ti)>>32)) != 0 {
		goto hm
	}
	qT = base.I32_wrap_i64(Ti)
	kX = (qT + 4) & -8
	gA = *(*int32)(unsafe.Add(a, uint32(cD)))
	Dt = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(gA)))
	if uint32(kX) <= uint32(Dt-qU) {
		goto hB
	}
	Du = kX + 16
	Dv = Dt - gA
	if uint32(Dv) < uint32(Du) {
		goto hC
	}
	qV = Dv
hD:
	ep = Fn9490(m, qV)
	a = m.M
	aa3 = m.ExcPending
	if aa3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(cD))) = ep
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = qV + ep
	Dw = ep + 16
	*(*int32)(unsafe.Add(a, uint32(ep))) = Dw + kX
	kY = Dw
hE:
	if qT != 0 {
		goto hF
	}
hG:
	*(*int32)(unsafe.Add(a, uint32(aQ)+36)) = kY
	aa4 = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	Dx = aa4 * 36
	if Dx != 0 {
		goto hH
	}
hI:
	eq = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	aa5 = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	Dy = aa5 << 2
	if Dy != 0 {
		goto hJ
	}
hK:
	if eq <= 0 {
		goto ca
	}
	Dz = eq & 7
	DA = 0
	if 8 <= uint32(eq) {
		goto hL
	}
	qX = DA
hM:
	qY = qX
	DD = Dz
	qZ = en + qX<<2
hN:
	*(*int32)(unsafe.Add(a, uint32(qZ))) = qY
	DE = 1
	DF = DD - DE
	if DF != 0 {
		qY = qY + DE
		DD = DF
		qZ = qZ + 4
		goto hN
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = eq
	q0 = m.G0
	aa6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	kZ = aa6 << 2
	if 32769 <= uint32(kZ) {
		goto hO
	}
	q1 = q0 - (kZ+15)&-16
	m.G0 = q1
	DG = q1
	q2 = q1
hP:
	*(*int32)(unsafe.Add(a, uint32(q2))) = 1
	aa9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	DH = aa9 << 2
	q3 = DH + 4
	if 32769 <= uint32(q3) {
		goto hQ
	}
	DI = DG - (DH+19)&-16
	m.G0 = DI
	q4 = DI
hR:
	*(*int32)(unsafe.Add(a, uint32(q4))) = en
	bj = Z
	k0 = cD
	aq = aQ
	k1 = en
	k2 = 1
	S = kQ & 134217728
	k3 = dk
	dm = q4
	gB = q2
	er = 0
	k4 = q3
	k5 = qF
	k6 = kZ
	gC = kQ & 4194304
	k7 = kS
	k8 = q0
	k9 = kR
hS:
	q5 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	la = k2 - 1
	DJ = gB + la<<2
	gD = *(*int32)(unsafe.Add(a, uint32(DJ)))
	if 0 < gD {
		goto hT
	}
	Fc = bj
	Fd = k0
	Fe = aq
	Ff = gD ^ -1
	Fg = k1
	Fh = la
	Fi = S
	Fj = q5
	Fk = k3
	rp = dm
	Fl = gB
	lm = er
	Fm = k4
	Fn = k5
	Fo = k6
	Fp = gC
	Fq = k7
	Fr = k8
	Fs = k9
hU:
	acM = *(*int32)(unsafe.Add(a, uint32(Fj+Ff*56)+44))
	if 0 <= acM {
		goto hV
	}
	Ft = lm
hW:
	ew = Fc
	ex = Fd
	ey = Fe
	g0 = Fg
	g1 = Fh
	ln = Fi
	ez = Fk
	g2 = rp
	g3 = Fl
	lo = Ft
	g4 = Fm
	g5 = Fn
	g6 = Fo
	lp = Fp
	g7 = Fq
	g8 = Fr
	eA = Fs
aF:
	if g1 != 0 {
		bj = ew
		k0 = ex
		aq = ey
		k1 = g0
		k2 = g1
		S = ln
		k3 = ez
		dm = g2
		gB = g3
		er = lo
		k4 = g4
		k5 = g5
		k6 = g6
		gC = lp
		k7 = g7
		k8 = g8
		k9 = eA
		goto hS
	}
	if 32769 <= uint32(g4) {
		goto hX
	}
hY:
	if 32769 <= uint32(g6) {
		goto hZ
	}
h0:
	m.G0 = g8
	if 32769 <= uint32(g7) {
		goto h1
	}
h2:
	Fu = 0
	if uint32(g5) < 32769 {
		aS = ew
		cF = ex
		am = ey
		lq = Fu
		lr = ez
		eB = eA
		goto ab
	}
	Fv = ew
	Fw = ex
	Fx = ey
	Fy = Fu
	rq = ez
	Fz = eA
h3:
	acS = *(*int32)(unsafe.Add(a, uint32(rq)+36))
	Fn9443(m, acS)
	a = m.M
	acT = m.ExcPending
	if acT != 0 {
		goto a
	}
	aS = Fv
	cF = Fw
	am = Fx
	lq = Fy
	lr = rq
	eB = Fz
	goto ab
i:
	zw = 4
	VP = *(*int32)(unsafe.Add(a, uint32(n+zw)))
	zx = 3
	zy = int32(uint32(VP)>>(uint(zw)%32)) - zx
	zz = I + int32(uint32(zy)>>(uint(zx)%32))&536870908
	VQ = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = int32(int64(VQ) | int64(int32(1)<<(uint(zy)%32)))
	goto d
fh:
	VM = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if VM&1|c9 == 0 {
		goto d
	}
	VN = *(*int32)(unsafe.Add(a, uint32(n+8)))
	zt = 3
	zu = int32(uint32(VN)>>4) - zt
	zv = I + int32(uint32(zu)>>(uint(zt)%32))&536870908
	VO = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zv))) = int32(int64(VO) | int64(int32(1)<<(uint(zu)%32)))
	goto d
fd:
	VK = *(*int32)(unsafe.Add(a, uint32(n+8)))
	zq = 3
	zr = int32(uint32(VK)>>4) - zq
	zs = I + int32(uint32(zr)>>(uint(zq)%32))&536870908
	VL = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = int32(int64(VL) | int64(int32(1)<<(uint(zr)%32)))
	goto d
fe:
	if yO != 0 {
		goto i
	}
	goto d
fg:
	if aN != 8 {
		goto d
	}
	VJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if VJ&4096|c9 != 0 {
		goto i
	}
	goto d
aC:
	if c9 == 0 {
		goto h4
	}
	if aN == 8 {
		goto i
	}
	goto d
fc:
	VF = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o9 = int32(uint32(VF)>>4) - 3
	zo = int32(uint32(o9)>>5) << 2
	VG = *(*int32)(unsafe.Add(a, uint32(I+zo)))
	if int32(uint32(VG)>>(uint(o9)%32))&1 != 0 {
		goto aC
	}
	zp = zo + aM
	VH = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = int32(int64(VH) | int64(int32(1)<<(uint(o9)%32)))
	goto aC
ff:
	VC = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o8 = int32(uint32(VC)>>4) - 3
	zm = int32(uint32(o8)>>5) << 2
	VD = *(*int32)(unsafe.Add(a, uint32(I+zm)))
	if int32(uint32(VD)>>(uint(o8)%32))&1 != 0 {
		goto d
	}
	zn = zm + aM
	VE = *(*int32)(unsafe.Add(a, uint32(zn)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = int32(int64(VE) | int64(int32(1)<<(uint(o8)%32)))
	goto d
e9:
	if c9 == 0 {
		goto d
	}
	if aN == 8 {
		goto i
	}
	goto d
e5:
	if aN == 8 {
		goto i
	}
	goto d
e6:
	Vy = int32(*(*uint8)(unsafe.Add(a, uint32(n+53))))
	if Vy&14 == 0 {
		goto cb
	}
	Vz = *(*int32)(unsafe.Add(a, uint32(n+32)))
	o7 = int32(uint32(Vz)>>4) - 3
	zk = int32(uint32(o7)>>5) << 2
	VA = *(*int32)(unsafe.Add(a, uint32(I+zk)))
	if int32(uint32(VA)>>(uint(o7)%32))&1 != 0 {
		goto cb
	}
	zl = zk + aM
	VB = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = int32(int64(VB) | int64(int32(1)<<(uint(o7)%32)))
cb:
	if aN == 8 {
		goto i
	}
	goto d
e7:
	Vu = int32(*(*uint8)(unsafe.Add(a, uint32(n+53))))
	if Vu&14 == 0 {
		goto d
	}
	Vv = *(*int32)(unsafe.Add(a, uint32(n+32)))
	o6 = int32(uint32(Vv)>>4) - 3
	zi = int32(uint32(o6)>>5) << 2
	Vw = *(*int32)(unsafe.Add(a, uint32(I+zi)))
	if int32(uint32(Vw)>>(uint(o6)%32))&1 != 0 {
		goto d
	}
	zj = zi + aM
	Vx = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = int32(int64(Vx) | int64(int32(1)<<(uint(o6)%32)))
	goto d
fb:
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(n+53))))
	if ze&14 == 0 {
		goto d
	}
	Vq = *(*int32)(unsafe.Add(a, uint32(n+32)))
	o4 = int32(uint32(Vq)>>4) - 3
	zf = o4 & 31
	zg = int32(uint32(o4)>>5) << 2
	o5 = I + zg
	Vr = *(*int32)(unsafe.Add(a, uint32(o5)))
	if int32(uint32(Vr)>>(uint(o4)%32))&1 == 0 {
		goto h5
	}
h6:
	if ze != 8 {
		goto d
	}
	Vt = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = int32(int64(Vt) | int64(int32(1)<<(uint(zf)%32)))
	goto d
e4:
	za = int32(*(*uint8)(unsafe.Add(a, uint32(n+53))))
	if za&14 == 0 {
		goto d
	}
	Vm = *(*int32)(unsafe.Add(a, uint32(n+32)))
	o2 = int32(uint32(Vm)>>4) - 3
	zb = o2 & 31
	zc = int32(uint32(o2)>>5) << 2
	o3 = I + zc
	Vn = *(*int32)(unsafe.Add(a, uint32(o3)))
	if int32(uint32(Vn)>>(uint(o2)%32))&1 == 0 {
		goto h7
	}
h8:
	if c9 == 0 {
		goto d
	}
	if za != 8 {
		goto d
	}
	Vp = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = int32(int64(Vp) | int64(int32(1)<<(uint(zb)%32)))
	goto d
fa:
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+53))))
	if y6&14 == 0 {
		goto cc
	}
	Vi = *(*int32)(unsafe.Add(a, uint32(n+32)))
	o0 = int32(uint32(Vi)>>4) - 3
	y7 = o0 & 31
	y8 = int32(uint32(o0)>>5) << 2
	o1 = I + y8
	Vj = *(*int32)(unsafe.Add(a, uint32(o1)))
	if int32(uint32(Vj)>>(uint(o0)%32))&1 == 0 {
		goto h9
	}
ia:
	if y6 != 8 {
		goto cc
	}
	Vl = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = int32(int64(Vl) | int64(int32(1)<<(uint(y7)%32)))
cc:
	if aN == 8 {
		goto i
	}
	goto d
e3:
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+53))))
	if y2&14 == 0 {
		goto aG
	}
	Ve = *(*int32)(unsafe.Add(a, uint32(n+32)))
	oY = int32(uint32(Ve)>>4) - 3
	y3 = oY & 31
	y4 = int32(uint32(oY)>>5) << 2
	oZ = I + y4
	Vf = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if int32(uint32(Vf)>>(uint(oY)%32))&1 == 0 {
		goto ib
	}
ic:
	if c9 == 0 {
		goto aG
	}
	if y2 != 8 {
		goto aG
	}
	Vh = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = int32(int64(Vh) | int64(int32(1)<<(uint(y3)%32)))
aG:
	if aN == 8 {
		goto i
	}
	goto d
e8:
	if j0 == 8 {
		goto id
	}
ie:
	if aN == 8 {
		goto i
	}
	goto d
e2:
	if c9 == 0 {
		goto cd
	}
	if j0 != 8 {
		goto cd
	}
	Va = *(*int32)(unsafe.Add(a, uint32(n+8)))
	yW = 3
	yX = int32(uint32(Va)>>4) - yW
	yY = I + int32(uint32(yX)>>(uint(yW)%32))&536870908
	Vb = *(*int32)(unsafe.Add(a, uint32(yY)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = int32(int64(Vb) | int64(int32(1)<<(uint(yX)%32)))
cd:
	if aN != 8 {
		goto d
	}
	goto i
id:
	Vc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	yZ = 3
	y0 = int32(uint32(Vc)>>4) - yZ
	y1 = I + int32(uint32(y0)>>(uint(yZ)%32))&536870908
	Vd = *(*int32)(unsafe.Add(a, uint32(y1)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = int32(int64(Vd) | int64(int32(1)<<(uint(y0)%32)))
	goto ie
ib:
	y5 = aM + y4
	Vg = *(*int32)(unsafe.Add(a, uint32(y5)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = int32(int64(Vg) | int64(int32(1)<<(uint(y3)%32)))
	goto ic
h9:
	y9 = aM + y8
	Vk = *(*int32)(unsafe.Add(a, uint32(y9)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = int32(int64(Vk) | int64(int32(1)<<(uint(y7)%32)))
	goto ia
h7:
	zd = aM + zc
	Vo = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(zd))) = int32(int64(Vo) | int64(int32(1)<<(uint(zb)%32)))
	goto h8
h5:
	zh = aM + zg
	Vs = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = int32(int64(Vs) | int64(int32(1)<<(uint(zf)%32)))
	goto h6
h4:
	if aN != 8 {
		goto d
	}
	VI = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if VI&1 != 0 {
		goto i
	}
	goto d
fi:
	VU = Fn9490(m, j1)
	a = m.M
	VV = m.ExcPending
	if VV != 0 {
		goto a
	}
	aO = VU
	goto fj
fk:
	base.MemoryFill(m, aO, int32(0), j1)
	goto fl
fm:
	j2 = zG
ig:
	zH = 3
	zI = aO + int32(uint32(j2)>>(uint(zH)%32))&536870908
	VW = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zI))) = int32(int64(VW) | int64(zH<<(uint(j2&30)%32)))
	pb = j2 + 2
	if ea&-2 != pb {
		j2 = pb
		goto ig
	}
	if ea&1 == 0 {
		goto fo
	}
	pc = pb
	goto fn
fq:
	zM = da + 1
	if zM != gj {
		da = zM
		goto M
	}
	if uint32(pa) < 262176 {
		goto ac
	}
	Fn9443(m, aO)
	a = m.M
	VZ = m.ExcPending
	if VZ != 0 {
		goto a
	}
	goto ac
fs:
	zP = pd
	zQ = zN
ih:
	zR = 1
	zS = zP + zR
	zT = int32(uint32(zQ) >> (uint(zR) % 32))
	if zT != 0 {
		zP = zS
		zQ = zT
		goto ih
	}
	eb = zS
	goto ft
fu:
	if bc != 0 {
		goto ii
	}
ij:
	V5 = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	if uint32(V5) < 2 {
		goto bX
	}
	if ak == 0 {
		goto ik
	}
	V6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	pg = 1
il:
	zW = *(*int32)(unsafe.Add(a, uint32(V6+pg<<2)))
	zX = 0
	if 4 <= uint32(ak) {
		goto im
	}
	z4 = zX
in:
	z5 = z4 << 2
	j6 = z5 + (yG + eb*bc)
	pj = jX + (z5 + bc*zW)
	z6 = zL
io:
	Wf = *(*int32)(unsafe.Add(a, uint32(j6)))
	Wg = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = Wf | Wg
	z7 = 4
	z8 = z6 - 1
	if z8 != 0 {
		j6 = j6 + z7
		pj = pj + z7
		z6 = z8
		goto io
	}
ip:
	z9 = pg + 1
	Wh = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	if uint32(z9) < uint32(Wh) {
		pg = z9
		goto il
	}
	goto fv
ii:
	V3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	V4 = *(*int32)(unsafe.Add(a, uint32(V3)))
	base.MemoryCopy(m, gk, jX+V4*ak<<2, bc)
	goto ij
ik:
	j9 = 0
	goto aD
im:
	j4 = 0
	zY = zX
iq:
	gl = j4 + gk
	V7 = *(*int32)(unsafe.Add(a, uint32(gl)))
	j5 = j4 + (jX + zW*ak<<2)
	V8 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = V7 | V8
	ph = 4
	zZ = gl + ph
	V9 = *(*int32)(unsafe.Add(a, uint32(zZ)))
	Wa = *(*int32)(unsafe.Add(a, uint32(j5+ph)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = V9 | Wa
	z0 = 8
	z1 = gl + z0
	Wb = *(*int32)(unsafe.Add(a, uint32(z1)))
	Wc = *(*int32)(unsafe.Add(a, uint32(j5+z0)))
	*(*int32)(unsafe.Add(a, uint32(z1))) = Wb | Wc
	z2 = 12
	z3 = gl + z2
	Wd = *(*int32)(unsafe.Add(a, uint32(z3)))
	We = *(*int32)(unsafe.Add(a, uint32(j5+z2)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = Wd | We
	pi = zY + ph
	if ak&-4 != pi {
		j4 = j4 + 16
		zY = pi
		goto iq
	}
	if zL == 0 {
		goto ip
	}
	z4 = pi
	goto in
fw:
	ec = 0
	Ad = Ac
ir:
	Ae = ec + jY
	Af = ec + Ab
	Wi = *(*int32)(unsafe.Add(a, uint32(Af)))
	Ag = ec + gk
	Wj = *(*int32)(unsafe.Add(a, uint32(Ag)))
	Ah = ec + Aa
	Wk = *(*int32)(unsafe.Add(a, uint32(Ah)))
	Ai = -1
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Wi | Wj&(Wk^Ai)
	j7 = 4
	Wl = *(*int32)(unsafe.Add(a, uint32(Af+j7)))
	Wm = *(*int32)(unsafe.Add(a, uint32(Ag+j7)))
	Wn = *(*int32)(unsafe.Add(a, uint32(Ah+j7)))
	*(*int32)(unsafe.Add(a, uint32(Ae+j7))) = Wl | Wm&(Wn^Ai)
	pk = Ad + 2
	if ak&-2 != pk {
		ec = ec + 8
		Ad = pk
		goto ir
	}
	if ak&1 == 0 {
		j9 = j3
		goto aD
	}
	Aj = pk
	goto fx
fz:
	pn = 1
	Ao = Al - pn
	if Ao != 0 {
		pl = pl + pn
		pm = pm + pn
		Al = Ao
		goto fy
	}
	po = gm
	goto bY
fA:
	base.MemoryCopy(m, Ak, jY, bc)
	goto fB
fC:
	kb = Ap
	Ar = Aq
is:
	As = *(*int32)(unsafe.Add(a, uint32(kb)))
	At = 3
	Au = 536870908
	Av = aO + int32(uint32(As)>>(uint(At)%32))&Au
	Wt = *(*int32)(unsafe.Add(a, uint32(Av)))
	Aw = 1
	*(*int32)(unsafe.Add(a, uint32(Av))) = int32(int64(Wt) | int64(Aw<<(uint(As)%32)))
	Ax = *(*int32)(unsafe.Add(a, uint32(kb+4)))
	Ay = aO + int32(uint32(Ax)>>(uint(At)%32))&Au
	Wu = *(*int32)(unsafe.Add(a, uint32(Ay)))
	*(*int32)(unsafe.Add(a, uint32(Ay))) = int32(int64(Wu) | int64(Aw<<(uint(Ax)%32)))
	pp = Ar + 2
	if ka&-2 != pp {
		kb = kb + 8
		Ar = pp
		goto is
	}
	Az = 0
	if ka&1 == Az {
		da = Az
		goto M
	}
	AA = pp
	goto fD
hn:
	cr = d + 28
	Ww = m.G0
	db = Ww - 32
	m.G0 = db
	ed = *(*int32)(unsafe.Add(a, _consts[0]))
	Wx = Fn27978(m, 9287756, 24, 1, ed)
	a = m.M
	Wy = m.ExcPending
	if Wy != 0 {
		goto a
	}
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if pq != 0 {
		goto it
	}
	WD = Fn27978(m, 8676231, 6, 1, ed)
	a = m.M
	WE = m.ExcPending
	if WE != 0 {
		goto a
	}
ce:
	WF = Fn27978(m, 9349437, 2, 1, ed)
	a = m.M
	WG = m.ExcPending
	if WG != 0 {
		goto a
	}
	WH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if WH != 0 {
		goto iu
	}
iv:
	m.G0 = db + 32
	goto ho
it:
	AD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if AD == 0 {
		goto cf
	}
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+4))
	if AE == 0 {
		goto cf
	}
	pr = 16
	*(*int32)(unsafe.Add(a, uint32(db)+20)) = pq + pr
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = AE + pr
	Wz = Fn27967(m, ed, 8561973, db+pr)
	a = m.M
	WA = m.ExcPending
	if WA != 0 {
		goto a
	}
	goto ce
cf:
	WB = Fn27971(m, pq+16, ed)
	a = m.M
	WC = m.ExcPending
	if WC != 0 {
		goto a
	}
	goto ce
iu:
	dc = 0
iw:
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	WI = Fn27967(m, ed, 9339006, db)
	a = m.M
	WJ = m.ExcPending
	if WJ != 0 {
		goto a
	}
	WK = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	WL = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	Fn9377(m, l0, 8771839, WK+WL*dc<<2)
	a = m.M
	WM = m.ExcPending
	if WM != 0 {
		goto a
	}
	WN = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	WO = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	Fn9377(m, l0, 8798007, WN+WO*dc<<2)
	a = m.M
	WP = m.ExcPending
	if WP != 0 {
		goto a
	}
	WQ = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	WR = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	Fn9377(m, l0, 9293510, WQ+WR*dc<<2)
	a = m.M
	WS = m.ExcPending
	if WS != 0 {
		goto a
	}
	WT = *(*int32)(unsafe.Add(a, uint32(cr)+24))
	WU = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	Fn9377(m, l0, 8438063, WT+WU*dc<<2)
	a = m.M
	WV = m.ExcPending
	if WV != 0 {
		goto a
	}
	AF = dc + 1
	WW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(AF) < uint32(WW) {
		dc = AF
		goto iw
	}
	goto iv
hp:
	base.MemoryFill(m, ps, int32(0), gh)
	goto hq
hr:
	WZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bE = WZ
	o = 0
ix:
	W0 = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	if 0 <= W0 {
		goto b
	}
	pt = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	if pt == 0 {
		goto b
	}
	W1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	W2 = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	AH = 28
	f = W1 + W2*AH + pt*AH
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	switch pu - 43 {
	case 0:
		goto iy
	case 1:
		goto iz
	default:
	}
	if pu == 169 {
		goto iA
	}
	if pu != 198 {
		goto b
	}
	W3 = int32(*(*uint8)(unsafe.Add(a, uint32(f-3))))
	if W3 != 8 {
		goto b
	}
	W4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)+4))
	W6 = *(*int32)(unsafe.Add(a, uint32(f-24)))
	pv = Fn9427(m, l1, d+28, l2, o, W5, int32(uint32(W6)>>4)-3)
	a = m.M
	W7 = m.ExcPending
	if W7 != 0 {
		goto a
	}
	if pv == 0 {
		goto b
	}
	W8 = 0
	*(*uint8)(unsafe.Add(a, uint32(pv)+52)) = uint8(W8)
	*(*int64)(unsafe.Add(a, uint32(pv)+8)) = 3774873596
b:
	Ca = o + 1
	if AG != Ca {
		bE = bE + 56
		o = Ca
		goto ix
	}
	goto hs
cg:
	if pt == 1 {
		goto b
	}
	Xf = int32(*(*uint8)(unsafe.Add(a, uint32(f-3))))
	if Xf != 2 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(AL)))
	P = *(*int32)(unsafe.Add(a, uint32(AK)))
	AM = f - 32
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(AM))))
	AN = ee - 18
	if 3 < uint32(AN&255) {
		goto ch
	}
	Xg = *(*int32)(unsafe.Add(a, uint32(f-24)))
	Xh = *(*int32)(unsafe.Add(a, uint32(f-44)))
	if Xg != Xh {
		goto ch
	}
	kc = f - 28
	AO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = AO
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = AO
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(f-31))))
	switch AP - 2 {
	case 0:
		goto iB
	default:
		bd = -1
	case 6:
		goto iC
	}
ci:
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(f-30))))
	switch AX - 2 {
	case 0:
		goto iD
	default:
	case 6:
		goto iE
	}
	A7 = 0
	pK = base.B2i32(A7 <= bd)
	eg = -1
	pL = A7
cj:
	if pK == 0 {
		goto ck
	}
	if 0 <= eg {
		goto ck
	}
	A8 = -1
	A9 = 0
	if AX != 1 {
		dd = A9
		pN = A8
		goto cl
	}
	X8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if X8&2 != 0 {
		goto iF
	}
	Ya = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Yb = *(*int32)(unsafe.Add(a, uint32(f-48)))
	pM = Ya + Yb<<4
iG:
	Yc = int32(*(*uint8)(unsafe.Add(a, uint32(pM)+8)))
	if Yc != 4 {
		dd = A9
		pN = A8
		goto cl
	}
	Yd = *(*int32)(unsafe.Add(a, uint32(pM)))
	dd = Yd
	pN = bd
cl:
	pO = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if base.B2i32(0 < dd)&base.B2i32(dd^2147483647 < pO) != 0 {
		goto b
	}
	if base.B2i32(dd < 0)&base.B2i32(pO < -2147483648-dd) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = pO + dd
	kp = pN
iH:
	if kp < 0 {
		G = kp
		C = eg
		goto m
	}
	F = kp
	w = eg
iI:
	switch AN - 1 {
	case 0:
		goto iJ
	case 1:
		goto iK
	case 2:
		goto iL
	default:
	}
	bF = Fn9427(m, l1, d+28, l2, o, P, F)
	a = m.M
	Zo = m.ExcPending
	if Zo != 0 {
		goto a
	}
	if bF != 0 {
		goto iM
	}
iN:
	bG = Fn9427(m, l1, d+28, l2, o, al, F)
	a = m.M
	Zq = m.ExcPending
	if Zq != 0 {
		goto a
	}
	if bG == 0 {
		G = F
		C = w
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(bG)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = w
	BQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bG)+52)) = uint8(BQ)
	*(*int32)(unsafe.Add(a, uint32(bG)+36)) = BQ
	Zr = 0
	*(*uint16)(unsafe.Add(a, uint32(bG)+16)) = uint16(Zr)
	BR = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = BR
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = BR
	G = F
	C = w
m:
	if C < 0 {
		goto b
	}
	ZD = int32(*(*uint8)(unsafe.Add(a, uint32(AM))))
	switch ZD - 18 {
	case 0:
		goto iO
	case 1:
		goto iP
	case 2:
		goto iQ
	case 3:
		goto iR
	default:
		goto b
	}
iy:
	AJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	AK = AJ + 4
	AL = AJ
	goto cg
iA:
	W9 = int32(*(*uint8)(unsafe.Add(a, uint32(f-3))))
	if W9 != 8 {
		goto b
	}
	Xa = *(*int32)(unsafe.Add(a, uint32(bE)))
	Xb = *(*int32)(unsafe.Add(a, uint32(Xa)))
	Xc = *(*int32)(unsafe.Add(a, uint32(f-24)))
	pw = Fn9427(m, l1, d+28, l2, o, Xb, int32(uint32(Xc)>>4)-3)
	a = m.M
	Xd = m.ExcPending
	if Xd != 0 {
		goto a
	}
	if pw == 0 {
		goto b
	}
	Xe = 0
	*(*uint8)(unsafe.Add(a, uint32(pw)+52)) = uint8(Xe)
	*(*int64)(unsafe.Add(a, uint32(pw)+8)) = 3774873596
	goto b
iz:
	AI = *(*int32)(unsafe.Add(a, uint32(bE)))
	AK = AI
	AL = AI + 4
	goto cg
ch:
	Bf = ee & 254
	switch Bf - 34 {
	case 0:
		goto iS
	default:
	case 2:
		goto iT
	}
	if ee == 123 {
		goto iU
	}
	if Bf == 16 {
		goto iV
	}
	if ee != 138 {
		goto b
	}
	Y0 = *(*int32)(unsafe.Add(a, uint32(f-24)))
	Y1 = *(*int32)(unsafe.Add(a, uint32(f-44)))
	if Y0 != Y1 {
		goto b
	}
	Y2 = int32(*(*uint8)(unsafe.Add(a, uint32(f-31))))
	if Y2 != 8 {
		goto b
	}
	Y3 = int32(*(*uint8)(unsafe.Add(a, uint32(f-30))))
	if Y3 != 1 {
		goto b
	}
	Y4 = *(*int32)(unsafe.Add(a, uint32(f-52)))
	Y5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if Y5&2 != 0 {
		goto iW
	}
	Y7 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Y8 = *(*int32)(unsafe.Add(a, uint32(f-48)))
	BH = Y7 + Y8<<4
iX:
	kn = *(*int32)(unsafe.Add(a, uint32(BH)+16))
	if yq == 0 {
		goto cm
	}
	BI = Fn11331(m, yq+204, kn)
	a = m.M
	if BI == 0 {
		goto cm
	}
	Y9 = *(*int32)(unsafe.Add(a, uint32(BI)))
	pW = Y9
iY:
	if pW == 0 {
		goto b
	}
	ko = Fn9427(m, l1, d+28, l2, o, P, int32(uint32(Y4)>>4)-3)
	a = m.M
	Zm = m.ExcPending
	if Zm != 0 {
		goto a
	}
	if ko == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ko)+12)) = pW
	*(*int32)(unsafe.Add(a, uint32(ko)+8)) = -1073740544
	Zn = 0
	*(*uint8)(unsafe.Add(a, uint32(ko)+52)) = uint8(Zn)
	goto b
iB:
	Xj = *(*int32)(unsafe.Add(a, uint32(f-52)))
	Q = -1
	AQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if kc == AQ {
		K = Q
		goto f
	}
	A = kc - 24
iZ:
	Xk = int32(*(*uint8)(unsafe.Add(a, uint32(A+23))))
	if Xk == 2 {
		goto i0
	}
i1:
	if A-4 != AQ {
		A = A - 28
		goto iZ
	}
	K = Q
f:
	bd = K
	goto ci
iC:
	Xi = *(*int32)(unsafe.Add(a, uint32(f-52)))
	bd = int32(uint32(Xi)>>4) - 3
	goto ci
i2:
	Xm = int32(*(*uint8)(unsafe.Add(a, uint32(A+20))))
	switch Xm - 1 {
	case 0:
		goto i3
	case 1:
		goto i4
	default:
		K = Q
		goto f
	case 35:
		goto i5
	case 36:
		goto i6
	}
i7:
	goto i2
i0:
	Xl = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if Xl == Xj {
		goto i7
	}
	goto i1
aH:
	*(*int32)(unsafe.Add(a, uint32(d+56))) = pB
	XH = *(*int32)(unsafe.Add(a, uint32(A+pC+24)))
	K = int32(uint32(XH)>>4) - 3
	goto f
aI:
	pB = pA
	pC = -24
	goto aH
i4:
	Xz = int32(*(*uint8)(unsafe.Add(a, uint32(A+21))))
	if Xz != 8 {
		K = Q
		goto f
	}
	XA = int32(*(*uint8)(unsafe.Add(a, uint32(A+22))))
	if XA != 1 {
		K = Q
		goto f
	}
	XB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if XB&2 != 0 {
		goto i8
	}
	XD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	AW = 4
	XE = *(*int32)(unsafe.Add(a, uint32(A+AW)))
	pz = XD + XE<<(uint(AW)%32)
i9:
	XF = int32(*(*uint8)(unsafe.Add(a, uint32(pz)+8)))
	if XF != 4 {
		K = Q
		goto f
	}
	XG = *(*int32)(unsafe.Add(a, uint32(pz)))
	pA = XG
	goto aI
i3:
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(A+22))))
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(A+21))))
	if AS == 8 {
		goto ja
	}
	if AS != 1 {
		K = Q
		goto f
	}
	if AR&255 != 8 {
		K = Q
		goto f
	}
	Xu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if Xu&2 != 0 {
		goto jb
	}
	Xw = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Xx = *(*int32)(unsafe.Add(a, uint32(A)))
	py = Xw + Xx<<4
jc:
	Xy = int32(*(*uint8)(unsafe.Add(a, uint32(py)+8)))
	if Xy != 4 {
		K = Q
		goto f
	}
	AV = *(*int32)(unsafe.Add(a, uint32(py)))
	if AV == -2147483648 {
		K = Q
		goto f
	}
	pB = 0 - AV
	pC = -20
	goto aH
i5:
	Xo = int32(*(*uint8)(unsafe.Add(a, uint32(A+21))))
	if Xo != 8 {
		K = Q
		goto f
	}
	pB = 1
	pC = -24
	goto aH
i6:
	Xn = int32(*(*uint8)(unsafe.Add(a, uint32(A+21))))
	if Xn == 8 {
		pA = -1
		goto aI
	}
	K = Q
	goto f
ja:
	if AR&255 != 1 {
		K = Q
		goto f
	}
	Xp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if Xp&2 != 0 {
		goto jd
	}
	Xr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	AT = 4
	Xs = *(*int32)(unsafe.Add(a, uint32(A+AT)))
	px = Xr + Xs<<(uint(AT)%32)
je:
	Xt = int32(*(*uint8)(unsafe.Add(a, uint32(px)+8)))
	if Xt != 4 {
		K = Q
		goto f
	}
	AU = *(*int32)(unsafe.Add(a, uint32(px)))
	if AU == -2147483648 {
		K = Q
		goto f
	}
	pA = 0 - AU
	goto aI
jd:
	Xq = *(*int32)(unsafe.Add(a, uint32(A+4)))
	px = Xq
	goto je
jb:
	Xv = *(*int32)(unsafe.Add(a, uint32(A)))
	py = Xv
	goto jc
i8:
	XC = *(*int32)(unsafe.Add(a, uint32(A+4)))
	pz = XC
	goto i9
cn:
	pJ = 0
	A5 = base.B2i32(pJ <= ef)
	A6 = base.B2i32(pJ <= bd)
	if bd < pJ {
		pK = A6
		eg = ef
		pL = A5
		goto cj
	}
	if ef < 0 {
		pK = A6
		eg = ef
		pL = A5
		goto cj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if base.B2i32(0 < cs)&base.B2i32(ct < cs|-2147483648) != 0 {
		goto b
	}
	if base.B2i32(cs < 0)&base.B2i32(cs+2147483647 < ct) != 0 {
		goto b
	}
	if base.B2i32(cs < ct|-2147483648)&base.B2i32(0 < ct) != 0 {
		goto b
	}
	if base.B2i32(ct < 0)&base.B2i32(ct+2147483647 < cs) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cs - ct
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ct - cs
	F = bd
	w = ef
	goto iI
iD:
	XJ = *(*int32)(unsafe.Add(a, uint32(f-48)))
	R = -1
	AY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if kc == AY {
		L = R
		goto g
	}
	B = kc - 24
jf:
	XK = int32(*(*uint8)(unsafe.Add(a, uint32(B+23))))
	if XK == 2 {
		goto jg
	}
jh:
	if B-4 != AY {
		B = B - 28
		goto jf
	}
	L = R
g:
	ef = L
	goto cn
iE:
	XI = *(*int32)(unsafe.Add(a, uint32(f-48)))
	ef = int32(uint32(XI)>>4) - 3
	goto cn
ji:
	XM = int32(*(*uint8)(unsafe.Add(a, uint32(B+20))))
	switch XM - 1 {
	case 0:
		goto jj
	case 1:
		goto jk
	default:
		L = R
		goto g
	case 35:
		goto jl
	case 36:
		goto jm
	}
jn:
	goto ji
jg:
	XL = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if XL == XJ {
		goto jn
	}
	goto jh
aJ:
	*(*int32)(unsafe.Add(a, uint32(d+60))) = pH
	X7 = *(*int32)(unsafe.Add(a, uint32(B+pI+24)))
	L = int32(uint32(X7)>>4) - 3
	goto g
aK:
	pH = pG
	pI = -24
	goto aJ
jk:
	XZ = int32(*(*uint8)(unsafe.Add(a, uint32(B+21))))
	if XZ != 8 {
		L = R
		goto g
	}
	X0 = int32(*(*uint8)(unsafe.Add(a, uint32(B+22))))
	if X0 != 1 {
		L = R
		goto g
	}
	X1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if X1&2 != 0 {
		goto jo
	}
	X3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	A4 = 4
	X4 = *(*int32)(unsafe.Add(a, uint32(B+A4)))
	pF = X3 + X4<<(uint(A4)%32)
jp:
	X5 = int32(*(*uint8)(unsafe.Add(a, uint32(pF)+8)))
	if X5 != 4 {
		L = R
		goto g
	}
	X6 = *(*int32)(unsafe.Add(a, uint32(pF)))
	pG = X6
	goto aK
jj:
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(B+22))))
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(B+21))))
	if A0 == 8 {
		goto jq
	}
	if A0 != 1 {
		L = R
		goto g
	}
	if AZ&255 != 8 {
		L = R
		goto g
	}
	XU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if XU&2 != 0 {
		goto jr
	}
	XW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	XX = *(*int32)(unsafe.Add(a, uint32(B)))
	pE = XW + XX<<4
js:
	XY = int32(*(*uint8)(unsafe.Add(a, uint32(pE)+8)))
	if XY != 4 {
		L = R
		goto g
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(pE)))
	if A3 == -2147483648 {
		L = R
		goto g
	}
	pH = 0 - A3
	pI = -20
	goto aJ
jl:
	XO = int32(*(*uint8)(unsafe.Add(a, uint32(B+21))))
	if XO != 8 {
		L = R
		goto g
	}
	pH = 1
	pI = -24
	goto aJ
jm:
	XN = int32(*(*uint8)(unsafe.Add(a, uint32(B+21))))
	if XN == 8 {
		pG = -1
		goto aK
	}
	L = R
	goto g
jq:
	if AZ&255 != 1 {
		L = R
		goto g
	}
	XP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if XP&2 != 0 {
		goto jt
	}
	XR = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	A1 = 4
	XS = *(*int32)(unsafe.Add(a, uint32(B+A1)))
	pD = XR + XS<<(uint(A1)%32)
ju:
	XT = int32(*(*uint8)(unsafe.Add(a, uint32(pD)+8)))
	if XT != 4 {
		L = R
		goto g
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(pD)))
	if A2 == -2147483648 {
		L = R
		goto g
	}
	pG = 0 - A2
	goto aK
jt:
	XQ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	pD = XQ
	goto ju
jr:
	XV = *(*int32)(unsafe.Add(a, uint32(B)))
	pE = XV
	goto js
jo:
	X2 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	pF = X2
	goto jp
ck:
	Ba = 0
	if base.B2i32(bd < Ba)&pL == Ba {
		kp = bd
		goto iH
	}
	pP = -1
	pQ = 0
	if AP != 1 {
		kd = pP
		cu = pQ
		goto aL
	}
	Ye = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if Ye&2 == 0 {
		goto jv
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(f-52)))
	Yi = int32(*(*uint8)(unsafe.Add(a, uint32(Bd)+8)))
	if Yi != 4 {
		kd = pP
		cu = pQ
		goto aL
	}
	Be = Bd
jw:
	Yj = *(*int32)(unsafe.Add(a, uint32(Be)))
	kd = eg
	cu = Yj
aL:
	pR = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if base.B2i32(0 < cu)&base.B2i32(cu^2147483647 < pR) != 0 {
		goto b
	}
	if base.B2i32(cu < 0)&base.B2i32(pR < -2147483648-cu) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = pR + cu
	G = bd
	C = kd
	goto m
iF:
	X9 = *(*int32)(unsafe.Add(a, uint32(f-48)))
	pM = X9
	goto iG
jv:
	Yf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Yg = *(*int32)(unsafe.Add(a, uint32(f-52)))
	Bb = 4
	Bc = Yf + Yg<<(uint(Bb)%32)
	Yh = int32(*(*uint8)(unsafe.Add(a, uint32(Bc)+8)))
	if Yh == Bb {
		Be = Bc
		goto jw
	}
	kd = pP
	cu = pQ
	goto aL
iS:
	Yv = *(*int32)(unsafe.Add(a, uint32(f-24)))
	Yw = *(*int32)(unsafe.Add(a, uint32(f-44)))
	if Yv != Yw {
		goto b
	}
	Yx = int32(*(*uint8)(unsafe.Add(a, uint32(f-31))))
	if Yx != 8 {
		goto b
	}
	Yy = *(*int32)(unsafe.Add(a, uint32(f-52)))
	Bk = int32(uint32(Yy)>>4) - 3
	dg = Fn9427(m, l1, d+28, l2, o, al, Bk)
	a = m.M
	Yz = m.ExcPending
	if Yz != 0 {
		goto a
	}
	if dg != 0 {
		goto jx
	}
jy:
	dh = Fn9427(m, l1, d+28, l2, o, P, Bk)
	a = m.M
	YB = m.ExcPending
	if YB != 0 {
		goto a
	}
	if dh == 0 {
		goto b
	}
	Th = -1
	*(*int64)(unsafe.Add(a, uint32(dh)+28)) = Th
	*(*int64)(unsafe.Add(a, uint32(dh)+20)) = Th
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = 0
	YC = 0
	*(*uint16)(unsafe.Add(a, uint32(dh)+16)) = uint16(YC)
	Bm = 1
	*(*uint8)(unsafe.Add(a, uint32(dh)+52)) = uint8(Bm)
	*(*int32)(unsafe.Add(a, uint32(dh)+36)) = Bm
	goto b
iT:
	Yk = *(*int32)(unsafe.Add(a, uint32(f-24)))
	Yl = *(*int32)(unsafe.Add(a, uint32(f-44)))
	if Yk != Yl {
		goto b
	}
	Ym = int32(*(*uint8)(unsafe.Add(a, uint32(f-31))))
	if Ym != 8 {
		goto b
	}
	Yn = *(*int32)(unsafe.Add(a, uint32(f-52)))
	pS = int32(uint32(Yn)>>4) - 3
	Y = Fn9427(m, l1, d+28, l2, o, al, pS)
	a = m.M
	Yo = m.ExcPending
	if Yo != 0 {
		goto a
	}
	if ee == 37 {
		goto jz
	}
	if Y != 0 {
		goto jA
	}
jB:
	df = Fn9427(m, l1, d+28, l2, o, P, pS)
	a = m.M
	Yt = m.ExcPending
	if Yt != 0 {
		goto a
	}
	if df == 0 {
		goto b
	}
	Tf = -1
	*(*int64)(unsafe.Add(a, uint32(df)+28)) = Tf
	*(*int64)(unsafe.Add(a, uint32(df)+20)) = Tf
	Bj = 1
	*(*uint8)(unsafe.Add(a, uint32(df)+52)) = uint8(Bj)
	*(*int32)(unsafe.Add(a, uint32(df)+36)) = Bj
	Yu = 0
	*(*uint16)(unsafe.Add(a, uint32(df)+16)) = uint16(Yu)
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = 4294967297
	goto b
jz:
	if Y != 0 {
		goto jC
	}
jD:
	de = Fn9427(m, l1, d+28, l2, o, P, pS)
	a = m.M
	Yq = m.ExcPending
	if Yq != 0 {
		goto a
	}
	if de == 0 {
		goto b
	}
	wn = -1
	*(*int64)(unsafe.Add(a, uint32(de)+20)) = wn
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = wn
	*(*int64)(unsafe.Add(a, uint32(de)+28)) = wn
	Bh = 1
	*(*uint8)(unsafe.Add(a, uint32(de)+52)) = uint8(Bh)
	*(*int32)(unsafe.Add(a, uint32(de)+36)) = Bh
	Yr = 0
	*(*uint16)(unsafe.Add(a, uint32(de)+16)) = uint16(Yr)
	goto b
jC:
	wm = -1
	*(*int64)(unsafe.Add(a, uint32(Y)+20)) = wm
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = wm
	*(*int64)(unsafe.Add(a, uint32(Y)+28)) = wm
	Yp = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+52)) = uint8(Yp)
	Bg = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = Bg
	*(*uint16)(unsafe.Add(a, uint32(Y)+16)) = uint16(Bg)
	goto jD
jA:
	Te = -1
	*(*int64)(unsafe.Add(a, uint32(Y)+28)) = Te
	*(*int64)(unsafe.Add(a, uint32(Y)+20)) = Te
	Ys = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+52)) = uint8(Ys)
	Bi = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = Bi
	*(*uint16)(unsafe.Add(a, uint32(Y)+16)) = uint16(Bi)
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4294967297
	goto jB
jx:
	Tg = -1
	*(*int64)(unsafe.Add(a, uint32(dg)+28)) = Tg
	*(*int64)(unsafe.Add(a, uint32(dg)+20)) = Tg
	Bl = 0
	*(*int32)(unsafe.Add(a, uint32(dg)+36)) = Bl
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(dg)+16)) = uint16(Bl)
	YA = 1
	*(*uint8)(unsafe.Add(a, uint32(dg)+52)) = uint8(YA)
	goto jy
iU:
	YD = *(*int32)(unsafe.Add(a, uint32(f-24)))
	YE = *(*int32)(unsafe.Add(a, uint32(f-44)))
	if YD != YE {
		goto b
	}
	YF = int32(*(*uint8)(unsafe.Add(a, uint32(f-31))))
	if YF != 8 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(f-40)))
	YG = *(*int32)(unsafe.Add(a, uint32(f-52)))
	Bn = int32(uint32(YG)>>4) - 3
	ke = Fn9427(m, l1, d+28, l2, o, P, Bn)
	a = m.M
	YH = m.ExcPending
	if YH != 0 {
		goto a
	}
	if ke != 0 {
		goto jE
	}
jF:
	if di == 512 {
		goto b
	}
	kf = Fn9427(m, l1, d+28, l2, o, al, Bn)
	a = m.M
	YI = m.ExcPending
	if YI != 0 {
		goto a
	}
	if kf == 0 {
		goto b
	}
	Bq = 0
	*(*int32)(unsafe.Add(a, uint32(kf)+12)) = Bq
	*(*uint8)(unsafe.Add(a, uint32(kf)+52)) = uint8(Bq)
	if di&128 != 0 {
		goto jG
	}
	Br = di
jH:
	Bs = Br ^ -1
	if Bs&2 != 0 {
		goto jI
	}
	Bt = -1073740800
jJ:
	*(*int32)(unsafe.Add(a, uint32(kf)+8)) = Bt | Bs&553647102
	goto b
jE:
	Bo = 0
	*(*int32)(unsafe.Add(a, uint32(ke)+12)) = Bo
	*(*uint8)(unsafe.Add(a, uint32(ke)+52)) = uint8(Bo)
	if di&128 != 0 {
		goto jK
	}
	pT = di
jL:
	if pT&2 != 0 {
		goto jM
	}
	Bp = -1073740800
jN:
	*(*int32)(unsafe.Add(a, uint32(ke)+8)) = Bp | pT
	goto jF
jK:
	pT = di | 553646080
	goto jL
jM:
	Bp = -1073740799
	goto jN
jG:
	Br = di | 553646080
	goto jH
jI:
	Bt = -1073740799
	goto jJ
iV:
	YJ = *(*int32)(unsafe.Add(a, uint32(f-24)))
	YK = *(*int32)(unsafe.Add(a, uint32(f-44)))
	if YJ != YK {
		goto b
	}
	YL = int32(*(*uint8)(unsafe.Add(a, uint32(f-31))))
	switch YL - 1 {
	case 0:
		goto jO
	default:
		goto b
	case 7:
		goto jP
	}
ae:
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(kh)+8)))
	if 2 < uint32((Bw-1)&255) {
		goto b
	}
	ki = int32(uint32(kg)>>4) - 3
	eh = int32(1) << (uint(Bw) % 32)
	if ee == 16 {
		goto jQ
	}
	kl = Fn9427(m, l1, d+28, l2, o, al, ki)
	a = m.M
	YY = m.ExcPending
	if YY != 0 {
		goto a
	}
	if kl != 0 {
		goto jR
	}
jS:
	km = Fn9427(m, l1, d+28, l2, o, P, ki)
	a = m.M
	YZ = m.ExcPending
	if YZ != 0 {
		goto a
	}
	if km == 0 {
		goto b
	}
	BE = 0
	*(*int32)(unsafe.Add(a, uint32(km)+12)) = BE
	*(*uint8)(unsafe.Add(a, uint32(km)+52)) = uint8(BE)
	BF = eh&14 ^ 553647102
	if BF&2 != 0 {
		goto jT
	}
	BG = -1073740800
jU:
	*(*int32)(unsafe.Add(a, uint32(km)+8)) = BG | BF
	goto b
jO:
	YR = int32(*(*uint8)(unsafe.Add(a, uint32(f-30))))
	if YR != 8 {
		goto b
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(f-48)))
	YS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if YS&2 != 0 {
		goto jV
	}
	YU = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	YV = *(*int32)(unsafe.Add(a, uint32(f-52)))
	kg = Bv
	kh = YU + YV<<4
	goto ae
jP:
	YM = int32(*(*uint8)(unsafe.Add(a, uint32(f-30))))
	if YM != 1 {
		goto b
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(f-52)))
	YN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if YN&2 == 0 {
		YP = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		YQ = *(*int32)(unsafe.Add(a, uint32(f-48)))
		kg = Bu
		kh = YP + YQ<<4
		goto ae
	}
	YO = *(*int32)(unsafe.Add(a, uint32(f-48)))
	kg = Bu
	kh = YO
	goto ae
jV:
	YT = *(*int32)(unsafe.Add(a, uint32(f-52)))
	kg = Bv
	kh = YT
	goto ae
jQ:
	kj = Fn9427(m, l1, d+28, l2, o, P, ki)
	a = m.M
	YW = m.ExcPending
	if YW != 0 {
		goto a
	}
	if kj != 0 {
		goto jW
	}
jX:
	kk = Fn9427(m, l1, d+28, l2, o, al, ki)
	a = m.M
	YX = m.ExcPending
	if YX != 0 {
		goto a
	}
	if kk == 0 {
		goto b
	}
	Bz = 0
	*(*int32)(unsafe.Add(a, uint32(kk)+12)) = Bz
	*(*uint8)(unsafe.Add(a, uint32(kk)+52)) = uint8(Bz)
	BA = eh&14 ^ 553647102
	if BA&2 != 0 {
		goto jY
	}
	BB = -1073740800
jZ:
	*(*int32)(unsafe.Add(a, uint32(kk)+8)) = BB | BA
	goto b
jW:
	Bx = 0
	*(*int32)(unsafe.Add(a, uint32(kj)+12)) = Bx
	*(*uint8)(unsafe.Add(a, uint32(kj)+52)) = uint8(Bx)
	if eh&2 != 0 {
		goto j0
	}
	By = -1073740800
j1:
	*(*int32)(unsafe.Add(a, uint32(kj)+8)) = int32(int64(By) | int64(eh))
	goto jX
j0:
	By = -1073740799
	goto j1
jY:
	BB = -1073740799
	goto jZ
jR:
	BC = 0
	*(*int32)(unsafe.Add(a, uint32(kl)+12)) = BC
	*(*uint8)(unsafe.Add(a, uint32(kl)+52)) = uint8(BC)
	if eh&2 != 0 {
		goto j2
	}
	BD = -1073740800
j3:
	*(*int32)(unsafe.Add(a, uint32(kl)+8)) = int32(int64(BD) | int64(eh))
	goto jS
j2:
	BD = -1073740799
	goto j3
jT:
	BG = -1073740799
	goto jU
iW:
	Y6 = *(*int32)(unsafe.Add(a, uint32(f-48)))
	BH = Y6
	goto iX
cm:
	Za = *(*int32)(unsafe.Add(a, _consts[1]))
	pU = Fn11331(m, Za, kn)
	a = m.M
	if pU == 0 {
		goto aM
	}
	if l0 != 0 {
		goto j4
	}
	BJ = 0
j5:
	ei = *(*int32)(unsafe.Add(a, uint32(pU)))
	Zc = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+17)))
	if Zc&4 != 0 {
		goto j6
	}
j7:
	Zi = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if Zi != 2 {
		cv = ei
		goto C
	}
	BK = *(*int32)(unsafe.Add(a, uint32(ei)+320))
	if BK == 0 {
		goto aM
	}
	if BK == BJ {
		cv = ei
		goto C
	}
aM:
	gn = 0
	if l0 == gn {
		cv = gn
		goto C
	}
	BL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if BL == 0 {
		cv = gn
		goto C
	}
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+4))
	Zj = *(*int32)(unsafe.Add(a, uint32(BM)+12))
	pV = *(*int32)(unsafe.Add(a, uint32(kn)+12))
	if Zj != pV {
		cv = gn
		goto C
	}
	BN = 16
	Zk = Fn11678(m, BM+BN, pV, kn+BN, pV)
	a = m.M
	if Zk != 0 {
		cv = gn
		goto C
	}
	Zl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cv = Zl
C:
	pW = cv
	goto iY
j4:
	Zb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	BJ = Zb
	goto j5
j6:
	Zd = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if Zd&16 != 0 {
		goto aM
	}
	Ze = *(*int32)(unsafe.Add(a, _consts[3]))
	Zf = *(*int32)(unsafe.Add(a, _consts[4]))
	Zg = *(*int32)(unsafe.Add(a, uint32(Zf)+16))
	Zh = base.I32_div_s(pU-Zg, int32(24))
	if uint32(Zh) < uint32(Ze) {
		cv = ei
		goto C
	}
	goto j7
iL:
	bK = Fn9427(m, l1, d+28, l2, o, P, F)
	a = m.M
	ZA = m.ExcPending
	if ZA != 0 {
		goto a
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if bK != 0 {
		goto j8
	}
j9:
	if pZ == 2147483647 {
		G = F
		C = w
		goto m
	}
	cx = Fn9427(m, l1, d+28, l2, o, al, F)
	a = m.M
	ZB = m.ExcPending
	if ZB != 0 {
		goto a
	}
	if cx == 0 {
		G = F
		C = w
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(cx)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(cx)+20)) = w
	BX = 1
	*(*uint8)(unsafe.Add(a, uint32(cx)+52)) = uint8(BX)
	*(*int64)(unsafe.Add(a, uint32(cx)+32)) = 4294967295
	ZC = 256
	*(*uint16)(unsafe.Add(a, uint32(cx)+16)) = uint16(ZC)
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = pZ + BX
	G = F
	C = w
	goto m
iK:
	pX = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if pX == -2147483648 {
		goto co
	}
	bJ = Fn9427(m, l1, d+28, l2, o, P, F)
	a = m.M
	Zw = m.ExcPending
	if Zw != 0 {
		goto a
	}
	if bJ == 0 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(bJ)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(bJ)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(bJ)+20)) = -1
	pY = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ)+52)) = uint8(pY)
	*(*int32)(unsafe.Add(a, uint32(bJ)+36)) = 0
	*(*uint16)(unsafe.Add(a, uint32(bJ)+16)) = uint16(pY)
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = pX - pY
co:
	cw = Fn9427(m, l1, d+28, l2, o, al, F)
	a = m.M
	Zx = m.ExcPending
	if Zx != 0 {
		goto a
	}
	if cw == 0 {
		G = F
		C = w
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(cw)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(cw)+20)) = w
	Zy = 1
	*(*uint8)(unsafe.Add(a, uint32(cw)+52)) = uint8(Zy)
	*(*int64)(unsafe.Add(a, uint32(cw)+32)) = 4294967295
	Zz = 256
	*(*uint16)(unsafe.Add(a, uint32(cw)+16)) = uint16(Zz)
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = pX
	G = F
	C = w
	goto m
iJ:
	bH = Fn9427(m, l1, d+28, l2, o, al, F)
	a = m.M
	Zs = m.ExcPending
	if Zs != 0 {
		goto a
	}
	if bH != 0 {
		goto ka
	}
kb:
	bI = Fn9427(m, l1, d+28, l2, o, P, F)
	a = m.M
	Zu = m.ExcPending
	if Zu != 0 {
		goto a
	}
	if bI == 0 {
		G = F
		C = w
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(bI)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(bI)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = w
	BU = 1
	*(*uint8)(unsafe.Add(a, uint32(bI)+52)) = uint8(BU)
	*(*int32)(unsafe.Add(a, uint32(bI)+36)) = BU
	Zv = 0
	*(*uint16)(unsafe.Add(a, uint32(bI)+16)) = uint16(Zv)
	BV = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = BV
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = BV
	G = F
	C = w
	goto m
iM:
	*(*int64)(unsafe.Add(a, uint32(bF)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(bF)+20)) = w
	Zp = 1
	*(*uint8)(unsafe.Add(a, uint32(bF)+52)) = uint8(Zp)
	BO = 0
	*(*int32)(unsafe.Add(a, uint32(bF)+36)) = BO
	*(*uint16)(unsafe.Add(a, uint32(bF)+16)) = uint16(BO)
	BP = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = BP
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = BP
	goto iN
ka:
	*(*int64)(unsafe.Add(a, uint32(bH)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(bH)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(bH)+20)) = w
	Zt = 1
	*(*uint8)(unsafe.Add(a, uint32(bH)+52)) = uint8(Zt)
	BS = 0
	*(*int32)(unsafe.Add(a, uint32(bH)+36)) = BS
	*(*uint16)(unsafe.Add(a, uint32(bH)+16)) = uint16(BS)
	BT = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = BT
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = BT
	goto kb
j8:
	*(*int64)(unsafe.Add(a, uint32(bK)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(bK)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = -1
	BW = 1
	*(*uint8)(unsafe.Add(a, uint32(bK)+52)) = uint8(BW)
	*(*int32)(unsafe.Add(a, uint32(bK)+36)) = 0
	*(*uint16)(unsafe.Add(a, uint32(bK)+16)) = uint16(BW)
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = pZ
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = -2147483648
	goto j9
aN:
	*(*int64)(unsafe.Add(a, uint32(aP)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = p6
	ZR = 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+52)) = uint8(ZR)
	*(*int32)(unsafe.Add(a, uint32(aP)+36)) = p3
	ZS = 0
	*(*uint8)(unsafe.Add(a, uint32(aP)+17)) = uint8(ZS)
	*(*uint8)(unsafe.Add(a, uint32(aP)+16)) = uint8(p4)
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = p2
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = p5
	goto b
cp:
	B9 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aP = B8
	p2 = B9
	p3 = 1
	p4 = 0
	p5 = B9
	p6 = G
	goto aN
iR:
	cz = Fn9427(m, l1, d+28, l2, o, P, C)
	a = m.M
	ZN = m.ExcPending
	if ZN != 0 {
		goto a
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cz != 0 {
		goto kc
	}
kd:
	if p1 == -2147483648 {
		goto b
	}
	B6 = Fn9427(m, l1, d+28, l2, o, al, C)
	a = m.M
	ZQ = m.ExcPending
	if ZQ != 0 {
		goto a
	}
	if B6 == 0 {
		goto b
	}
	B7 = 1
	aP = B6
	p2 = p1 - B7
	p3 = 0
	p4 = B7
	p5 = -2147483648
	p6 = -1
	goto aN
iQ:
	p0 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if p0 == 2147483647 {
		goto cq
	}
	cy = Fn9427(m, l1, d+28, l2, o, P, C)
	a = m.M
	ZK = m.ExcPending
	if ZK != 0 {
		goto a
	}
	if cy == 0 {
		goto cq
	}
	*(*int64)(unsafe.Add(a, uint32(cy)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(cy)+20)) = G
	B4 = 1
	*(*uint8)(unsafe.Add(a, uint32(cy)+52)) = uint8(B4)
	*(*int64)(unsafe.Add(a, uint32(cy)+32)) = 4294967295
	ZL = 256
	*(*uint16)(unsafe.Add(a, uint32(cy)+16)) = uint16(ZL)
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = p0 + B4
cq:
	B5 = Fn9427(m, l1, d+28, l2, o, al, C)
	a = m.M
	ZM = m.ExcPending
	if ZM != 0 {
		goto a
	}
	if B5 == 0 {
		goto b
	}
	aP = B5
	p2 = p0
	p3 = 0
	p4 = 1
	p5 = -2147483648
	p6 = -1
	goto aN
iP:
	bM = Fn9427(m, l1, d+28, l2, o, al, C)
	a = m.M
	ZH = m.ExcPending
	if ZH != 0 {
		goto a
	}
	if bM != 0 {
		goto ke
	}
kf:
	B3 = Fn9427(m, l1, d+28, l2, o, P, C)
	a = m.M
	ZJ = m.ExcPending
	if ZJ != 0 {
		goto a
	}
	if B3 != 0 {
		B8 = B3
		goto cp
	}
	goto b
iO:
	bL = Fn9427(m, l1, d+28, l2, o, P, C)
	a = m.M
	ZE = m.ExcPending
	if ZE != 0 {
		goto a
	}
	if bL != 0 {
		goto kg
	}
kh:
	B0 = Fn9427(m, l1, d+28, l2, o, al, C)
	a = m.M
	ZG = m.ExcPending
	if ZG != 0 {
		goto a
	}
	if B0 == 0 {
		goto b
	}
	B8 = B0
	goto cp
kg:
	*(*int64)(unsafe.Add(a, uint32(bL)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(bL)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = G
	ZF = 1
	*(*uint8)(unsafe.Add(a, uint32(bL)+52)) = uint8(ZF)
	BY = 0
	*(*int32)(unsafe.Add(a, uint32(bL)+36)) = BY
	*(*uint16)(unsafe.Add(a, uint32(bL)+16)) = uint16(BY)
	BZ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = BZ
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = BZ
	goto kh
ke:
	*(*int64)(unsafe.Add(a, uint32(bM)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = G
	ZI = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+52)) = uint8(ZI)
	B1 = 0
	*(*int32)(unsafe.Add(a, uint32(bM)+36)) = B1
	*(*uint16)(unsafe.Add(a, uint32(bM)+16)) = uint16(B1)
	B2 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = B2
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = B2
	goto kf
kc:
	*(*int64)(unsafe.Add(a, uint32(cz)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(cz)+20)) = G
	ZO = 1
	*(*uint8)(unsafe.Add(a, uint32(cz)+52)) = uint8(ZO)
	*(*int64)(unsafe.Add(a, uint32(cz)+32)) = 4294967295
	ZP = 256
	*(*uint16)(unsafe.Add(a, uint32(cz)+16)) = uint16(ZP)
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = p1
	goto kd
ht:
	kq = l0
	kr = l1
	gp = l2
	gq = oR & 32
	be = aL
	bN = ps
	cA = aL & 3
	cB = WY
	ks = ge
	gr = aL & 134217726
	dj = WX
	gs = base.B2i32(uint32(oR) < 128)
	kt = d
	ej = aL & 134217724
	ek = ys
	ku = bb
	kv = oT
	kw = c8
	p7 = 0
	el = aL - 1
	kx = gg
	cC = aL << 2
	bO = 0
	ky = fU
cr:
	gt = ek + bO*56
	Cb = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	if 0 <= Cb {
		goto af
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(gt)+20))
	if uint32(Cc) < 2 {
		goto af
	}
	p8 = be * bO << 2
	p9 = bN + p8
	if Cb&131072 == 0 {
		goto ki
	}
	if be == 0 {
		goto af
	}
	qg = 0
	if gs == qg {
		goto kj
	}
	Cz = qg
kk:
	CA = cC*bO + Cz<<2
	kB = CA + bN
	CB = cA
	ql = dj + CA
kl:
	aae = *(*int32)(unsafe.Add(a, uint32(kB)))
	aaf = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = aae | aaf
	CC = 4
	CD = CB - 1
	if CD != 0 {
		kB = kB + CC
		CB = CD
		ql = ql + CC
		goto kl
	}
cs:
	CE = be
	qm = p8 + cB
	qn = p9
km:
	aag = *(*int32)(unsafe.Add(a, uint32(qn)))
	aah = *(*int32)(unsafe.Add(a, uint32(qm)))
	if aag&(aah^-1) != 0 {
		goto kn
	}
	CT = 4
	CU = CE - 1
	if CU != 0 {
		CE = CU
		qm = qm + CT
		qn = qn + CT
		goto km
	}
af:
	kE = kq
	kF = kr
	kG = gp
	qt = gq
	kH = be
	kI = bN
	qu = cA
	qv = cB
	kJ = ks
	qw = gr
	qx = dj
	qy = gs
	kK = kt
	qz = ej
	kL = ek
	gx = ku
	kM = kv
	kN = kw
	qA = el
	kO = kx
	qB = cC
	kP = ky
	qC = p7
ko:
	CV = bO + 1
	if CV != gx {
		kq = kE
		kr = kF
		gp = kG
		gq = qt
		be = kH
		bN = kI
		cA = qu
		cB = qv
		ks = kJ
		gr = qw
		dj = qx
		gs = qy
		kt = kK
		ej = qz
		ek = kL
		ku = gx
		kv = kM
		kw = kN
		p7 = qC
		el = qA
		kx = kO
		cC = qB
		bO = CV
		ky = kP
		goto cr
	}
	CW = 0
	if qC != 0 {
		kq = kE
		kr = kF
		gp = kG
		gq = qt
		be = kH
		bN = kI
		cA = qu
		cB = qv
		ks = kJ
		gr = qw
		dj = qx
		gs = qy
		kt = kK
		ej = qz
		ek = kL
		ku = gx
		kv = kM
		kw = kN
		p7 = CW
		el = qA
		kx = kO
		cC = qB
		bO = CW
		ky = kP
		goto cr
	}
	Z = kE
	cD = kF
	aQ = kG
	em = kH
	qD = kI
	kQ = kJ
	dk = kK
	CX = kL
	qE = gx
	CY = kM
	qF = kN
	CZ = kO
	kR = kP
	goto hu
ki:
	Cd = p8 + dj
	ZT = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	Ce = Cc
	qa = 0
kp:
	ZU = *(*int32)(unsafe.Add(a, uint32(gt)+24))
	Cf = 2
	Cg = *(*int32)(unsafe.Add(a, uint32(ZT+ZU<<(uint(Cf)%32)+qa<<(uint(Cf)%32))))
	if Cg != -1 {
		goto kq
	}
	qf = Ce
kr:
	Cq = qa + 1
	if uint32(Cq) < uint32(qf) {
		Ce = qf
		qa = Cq
		goto kp
	}
	if be != 0 {
		goto cs
	}
	goto af
kq:
	kz = Cg
ks:
	ZV = *(*int32)(unsafe.Add(a, uint32(gt)+28))
	if ZV != kz {
		goto kt
	}
ku:
	Z5 = *(*int32)(unsafe.Add(a, uint32(gt)+20))
	qf = Z5
	goto kr
kt:
	if be == 0 {
		goto ct
	}
	Ch = cB + kz*be<<2
	if el == 0 {
		goto kv
	}
	Ci = 0
	gu = Ci
	Cj = Ci
kw:
	qb = gu + p9
	ZW = *(*int32)(unsafe.Add(a, uint32(qb)))
	Ck = gu + Cd
	ZX = *(*int32)(unsafe.Add(a, uint32(Ck)))
	Cl = gu + Ch
	ZY = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = ZW | ZX&ZY
	qc = 4
	Cm = qb + qc
	ZZ = *(*int32)(unsafe.Add(a, uint32(Cm)))
	Z0 = *(*int32)(unsafe.Add(a, uint32(Ck+qc)))
	Z1 = *(*int32)(unsafe.Add(a, uint32(Cl+qc)))
	*(*int32)(unsafe.Add(a, uint32(Cm))) = ZZ | Z0&Z1
	qd = Cj + 2
	if gr != qd {
		gu = gu + 8
		Cj = qd
		goto kw
	}
	if gq == 0 {
		goto ct
	}
	Cn = qd
kx:
	qe = Cn << 2
	Co = p9 + qe
	Z2 = *(*int32)(unsafe.Add(a, uint32(Co)))
	Z3 = *(*int32)(unsafe.Add(a, uint32(qe+Cd)))
	Z4 = *(*int32)(unsafe.Add(a, uint32(qe+Ch)))
	*(*int32)(unsafe.Add(a, uint32(Co))) = Z2 | Z3&Z4
ct:
	Cp = *(*int32)(unsafe.Add(a, uint32(ek+kz*56)+28))
	if Cp != -1 {
		kz = Cp
		goto ks
	}
	goto ku
kv:
	Cn = 0
	goto kx
kj:
	Cr = cC * bO
	qh = bN
	qi = dj
	Cs = qg
ky:
	gv = qh + Cr
	Z6 = *(*int32)(unsafe.Add(a, uint32(gv)))
	kA = qi + Cr
	Z7 = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = Z6 | Z7
	qj = 4
	Ct = gv + qj
	Z8 = *(*int32)(unsafe.Add(a, uint32(Ct)))
	Z9 = *(*int32)(unsafe.Add(a, uint32(kA+qj)))
	*(*int32)(unsafe.Add(a, uint32(Ct))) = Z8 | Z9
	Cu = 8
	Cv = gv + Cu
	aaa = *(*int32)(unsafe.Add(a, uint32(Cv)))
	aab = *(*int32)(unsafe.Add(a, uint32(kA+Cu)))
	*(*int32)(unsafe.Add(a, uint32(Cv))) = aaa | aab
	Cw = 12
	Cx = gv + Cw
	aac = *(*int32)(unsafe.Add(a, uint32(Cx)))
	aad = *(*int32)(unsafe.Add(a, uint32(kA+Cw)))
	*(*int32)(unsafe.Add(a, uint32(Cx))) = aac | aad
	Cy = 16
	qk = Cs + qj
	if ej != qk {
		qh = qh + Cy
		qi = qi + Cy
		Cs = qk
		goto ky
	}
	if cA == 0 {
		goto cs
	}
	Cz = qk
	goto kk
kn:
	CF = 0
	if 3 <= uint32(el) {
		goto kz
	}
	CO = CF
kA:
	CP = cC*bO + CO<<2
	kD = CP + cB
	CQ = cA
	qs = bN + CP
kB:
	aaq = *(*int32)(unsafe.Add(a, uint32(kD)))
	aar = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = aaq | aar
	CR = 4
	CS = CQ - 1
	if CS != 0 {
		kD = kD + CR
		CQ = CS
		qs = qs + CR
		goto kB
	}
kC:
	kE = kq
	kF = kr
	kG = gp
	qt = gq
	kH = be
	kI = bN
	qu = cA
	qv = cB
	kJ = ks
	qw = gr
	qx = dj
	qy = gs
	kK = kt
	qz = ej
	kL = ek
	gx = ku
	kM = kv
	kN = kw
	qA = el
	kO = kx
	qB = cC
	kP = ky
	qC = 1
	goto ko
kz:
	CG = cC * bO
	qo = cB
	qp = bN
	CH = CF
kD:
	gw = qo + CG
	aai = *(*int32)(unsafe.Add(a, uint32(gw)))
	kC = qp + CG
	aaj = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = aai | aaj
	qq = 4
	CI = gw + qq
	aak = *(*int32)(unsafe.Add(a, uint32(CI)))
	aal = *(*int32)(unsafe.Add(a, uint32(kC+qq)))
	*(*int32)(unsafe.Add(a, uint32(CI))) = aak | aal
	CJ = 8
	CK = gw + CJ
	aam = *(*int32)(unsafe.Add(a, uint32(CK)))
	aan = *(*int32)(unsafe.Add(a, uint32(kC+CJ)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = aam | aan
	CL = 12
	CM = gw + CL
	aao = *(*int32)(unsafe.Add(a, uint32(CM)))
	aap = *(*int32)(unsafe.Add(a, uint32(kC+CL)))
	*(*int32)(unsafe.Add(a, uint32(CM))) = aao | aap
	CN = 16
	qr = CH + qq
	if ej != qr {
		qo = qo + CN
		qp = qp + CN
		CH = qr
		goto kD
	}
	if cA == 0 {
		goto kC
	}
	CO = qr
	goto kA
hv:
	C0 = Fn9490(m, kS)
	a = m.M
	aau = m.ExcPending
	if aau != 0 {
		goto a
	}
	if C0 != 0 {
		en = C0
		goto hw
	}
	C1 = -1
	if 32768 < uint32(qF) {
		Fv = Z
		Fw = cD
		Fx = aQ
		Fy = C1
		rq = dk
		Fz = kR
		goto h3
	}
	aS = Z
	cF = cD
	am = aQ
	lq = C1
	lr = dk
	eB = kR
	goto ab
hx:
	qG = qD
	gy = 0
kE:
	C3 = gy * 56
	qH = CX + C3
	aav = *(*int32)(unsafe.Add(a, uint32(qH)+4))
	if 0 <= aav {
		goto aO
	}
	if em == 0 {
		goto aO
	}
	qI = qG
	C4 = em
kF:
	aaw = *(*int32)(unsafe.Add(a, uint32(qI)))
	if aaw == 0 {
		goto kG
	}
	qJ = em
kH:
	qK = qJ - 1
	C6 = *(*int32)(unsafe.Add(a, uint32(qD+em*gy<<2+qK<<2)))
	if C6 != 0 {
		goto kI
	}
kJ:
	if qK != 0 {
		qJ = qK
		goto kH
	}
aO:
	Dk = gy + 1
	if Dk != qE {
		qG = qG + em<<2
		gy = Dk
		goto kE
	}
	goto hy
kG:
	C5 = C4 - 1
	if C5 != 0 {
		qI = qI + 4
		C4 = C5
		goto kF
	}
	goto aO
kI:
	qL = C6
	C7 = qJ << 5
kK:
	C8 = C7 - 1
	if qL < 0 {
		goto kL
	}
kM:
	Dj = qL << 1
	if Dj != 0 {
		qL = Dj
		C7 = C8
		goto kK
	}
	goto kJ
kL:
	aax = *(*int32)(unsafe.Add(a, uint32(qH)+20))
	C9 = aax << 2
	Da = -8
	Db = C9 + (C9+4)&Da
	Dc = Db + 72
	kT = (Db + 76) & Da
	gz = *(*int32)(unsafe.Add(a, uint32(cD)))
	Dd = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	qM = *(*int32)(unsafe.Add(a, uint32(gz)))
	if uint32(kT) <= uint32(Dd-qM) {
		goto kN
	}
	De = kT + 16
	Df = Dd - gz
	if uint32(Df) < uint32(De) {
		goto kO
	}
	qN = Df
kP:
	eo = Fn9490(m, qN)
	a = m.M
	aay = m.ExcPending
	if aay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(cD))) = eo
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = qN + eo
	Dg = eo + 16
	*(*int32)(unsafe.Add(a, uint32(eo))) = Dg + kT
	bf = Dg
kQ:
	if Dc != 0 {
		goto kR
	}
kS:
	qO = bf + 72
	*(*int32)(unsafe.Add(a, uint32(bf)+64)) = qO
	aaz = *(*int32)(unsafe.Add(a, uint32(qH)+20))
	Dh = aaz << 2
	if Dh != 0 {
		goto kT
	}
kU:
	Di = -1
	*(*int32)(unsafe.Add(a, uint32(bf)+44)) = Di
	*(*int32)(unsafe.Add(a, uint32(bf)+40)) = C8
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = Di
	aaA = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aaB = *(*int32)(unsafe.Add(a, uint32(aaA+C3)+20))
	*(*int32)(unsafe.Add(a, uint32(bf)+56)) = qO + (aaB<<2+4)&-8
	qP = CZ + gy<<2
kV:
	kU = *(*int32)(unsafe.Add(a, uint32(qP)))
	if kU != 0 {
		goto kW
	}
kX:
	*(*int32)(unsafe.Add(a, uint32(bf))) = kU
	*(*int32)(unsafe.Add(a, uint32(qP))) = bf
	goto kM
kN:
	*(*int32)(unsafe.Add(a, uint32(gz))) = qM + kT
	bf = qM
	goto kQ
kO:
	qN = De
	goto kP
kR:
	base.MemoryFill(m, bf, int32(0), Dc)
	goto kS
kT:
	base.MemoryFill(m, qO, int32(255), Dh)
	goto kU
kW:
	aaC = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	if 0 <= aaC {
		qP = kU
		goto kV
	}
	goto kX
hz:
	aaD = m.G0
	dl = aaD - 32
	m.G0 = dl
	Dl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Dm = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	aaE = Fn27978(m, 9287729, 26, 1, bg)
	a = m.M
	aaF = m.ExcPending
	if aaF != 0 {
		goto a
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if qQ != 0 {
		goto kY
	}
	aaK = Fn27978(m, 8676231, 6, 1, bg)
	a = m.M
	aaL = m.ExcPending
	if aaL != 0 {
		goto a
	}
cu:
	aaM = Fn27978(m, 9349437, 2, 1, bg)
	a = m.M
	aaN = m.ExcPending
	if aaN != 0 {
		goto a
	}
	if Dl == 0 {
		goto cv
	}
	if Dm == 0 {
		goto cv
	}
	kV = 0
kZ:
	kW = *(*int32)(unsafe.Add(a, uint32(Dm+kV<<2)))
	if kW != 0 {
		goto k0
	}
k1:
	Dr = kV + 1
	if Dr != Dl {
		kV = Dr
		goto kZ
	}
cv:
	m.G0 = dl + 32
	goto hA
kY:
	Dn = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if Dn == 0 {
		goto cw
	}
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+4))
	if Do == 0 {
		goto cw
	}
	qR = 16
	*(*int32)(unsafe.Add(a, uint32(dl)+20)) = qQ + qR
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = Do + qR
	aaG = Fn27967(m, bg, 8561973, dl+qR)
	a = m.M
	aaH = m.ExcPending
	if aaH != 0 {
		goto a
	}
	goto cu
cw:
	aaI = Fn27971(m, qQ+16, bg)
	a = m.M
	aaJ = m.ExcPending
	if aaJ != 0 {
		goto a
	}
	goto cu
k0:
	*(*int32)(unsafe.Add(a, uint32(dl))) = kV
	aaO = Fn27967(m, bg, 9339006, dl)
	a = m.M
	aaP = m.ExcPending
	if aaP != 0 {
		goto a
	}
	aaQ = *(*int32)(unsafe.Add(a, uint32(kW)+4))
	if 0 <= aaQ {
		goto k2
	}
	aaT = Fn27978(m, 8389081, 11, 1, bg)
	a = m.M
	aaU = m.ExcPending
	if aaU != 0 {
		goto a
	}
k3:
	aaV = *(*int32)(unsafe.Add(a, uint32(kW)+40))
	Fn9369(m, Z, 8, aaV)
	a = m.M
	aaW = m.ExcPending
	if aaW != 0 {
		goto a
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(kW)))
	if Dp != 0 {
		goto k4
	}
k5:
	aa1 = Fn27978(m, 9301560, 2, 1, bg)
	a = m.M
	aa2 = m.ExcPending
	if aa2 != 0 {
		goto a
	}
	goto k1
k2:
	aaR = Fn27978(m, 8389070, 10, 1, bg)
	a = m.M
	aaS = m.ExcPending
	if aaS != 0 {
		goto a
	}
	goto k3
k4:
	qS = Dp
k6:
	aaX = Fn27978(m, 9299655, 2, 1, bg)
	a = m.M
	aaY = m.ExcPending
	if aaY != 0 {
		goto a
	}
	aaZ = *(*int32)(unsafe.Add(a, uint32(qS)+40))
	Fn9369(m, Z, 8, aaZ)
	a = m.M
	aa0 = m.ExcPending
	if aa0 != 0 {
		goto a
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(qS)))
	if Dq != 0 {
		qS = Dq
		goto k6
	}
	goto k5
hB:
	*(*int32)(unsafe.Add(a, uint32(gA))) = qU + kX
	kY = qU
	goto hE
hC:
	qV = Du
	goto hD
hF:
	base.MemoryFill(m, kY, int32(0), qT)
	goto hG
hH:
	base.MemoryFill(m, kY, int32(255), Dx)
	goto hI
hJ:
	base.MemoryFill(m, en+eq<<2, int32(255), Dy)
	goto hK
hL:
	bh = DA
	bi = en
k7:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi+28))) = bh + 7
	*(*int32)(unsafe.Add(a, uint32(bi+24))) = bh + 6
	*(*int32)(unsafe.Add(a, uint32(bi+20))) = bh + 5
	DB = 4
	*(*int32)(unsafe.Add(a, uint32(bi+16))) = bh + DB
	*(*int32)(unsafe.Add(a, uint32(bi+12))) = bh + 3
	DC = 8
	*(*int32)(unsafe.Add(a, uint32(bi+DC))) = bh + 2
	*(*int32)(unsafe.Add(a, uint32(bi+DB))) = bh + 1
	qW = bh + DC
	if qW != eq&2147483640 {
		bh = qW
		bi = bi + 32
		goto k7
	}
	if Dz == 0 {
		goto ca
	}
	qX = qW
	goto hM
hO:
	aa7 = Fn9490(m, kZ)
	a = m.M
	aa8 = m.ExcPending
	if aa8 != 0 {
		goto a
	}
	DG = q0
	q2 = aa7
	goto hP
hQ:
	aba = Fn9490(m, q3)
	a = m.M
	abb = m.ExcPending
	if abb != 0 {
		goto a
	}
	q4 = aba
	goto hR
hT:
	bk = gD - 1
	abc = *(*int32)(unsafe.Add(a, uint32(gD*56+q5-12)))
	if 0 <= abc {
		goto k8
	}
	abk = *(*int32)(unsafe.Add(a, uint32(dm+er<<2)))
	i = abk
	lb = q5
	q7 = er
k9:
	DM = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	r = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	DN = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	DO = *(*int32)(unsafe.Add(a, uint32(DN+bk<<2)))
	if DO != 0 {
		goto la
	}
	q9 = DM
lb:
	gF = 0
	DR = bk * 56
	dn = lb + DR
	DS = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if DS == gF {
		et = q9
		dr = gF
		goto ag
	}
	ra = *(*int32)(unsafe.Add(a, uint32(bj)+68))
	abn = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	DT = 28
	DU = abn * DT
	rb = ra + DU + DS*DT
	c = q9
	lc = DU
lc:
	h = ra + lc
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(h+24))))
	if ld == 137 {
		dq = c
		goto cx
	}
	s = base.I32_div_s(lc, int32(28))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+25))))
	DV = ar & 14
	if DV != 0 {
		goto ld
	}
le:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(h+26))))
	if gG&14 != 0 {
		goto lf
	}
lg:
	if gC == 0 {
		goto cy
	}
	abs = int32(*(*uint8)(unsafe.Add(a, uint32(h+27))))
	if abs != 8 {
		goto cy
	}
	if ld == 63 {
		j = c
		goto c
	}
	DW = 12
	abt = *(*int32)(unsafe.Add(a, uint32(h+DW)))
	abu = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abt)>>2)&1073741820-DW)))
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+8)) = abu
cy:
	switch ld - 22 {
	case 0:
		goto lh
	case 1, 2:
		goto li
	case 3:
		goto lj
	case 4, 12, 13, 14, 15, 28, 44, 45, 53, 54, 62, 65, 71, 74, 84, 103, 110, 111, 112, 113, 118, 133, 143, 146, 161, 163, 181:
		goto lk
	case 5, 6:
		goto ll
	case 7:
		goto lm
	case 8:
		goto ln
	case 9, 29, 55, 95, 130, 147:
		goto lo
	case 10:
		goto lp
	case 11:
		goto lq
	default:
		j = c
	case 49:
		goto cz
	case 50:
		goto lr
	case 56, 104:
		goto ls
	case 102:
		goto lt
	case 125:
		goto lu
	case 131:
		aR = c
		goto q
	case 138:
		goto lv
	case 145:
		goto lw
	case 160:
		goto lx
	case 183, 184, 185:
		goto ly
	}
c:
	ab8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+27))))
	if ab8&14 == 0 {
		dq = j
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+20)) = j
	El = 12
	ab9 = *(*int32)(unsafe.Add(a, uint32(h+El)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ab9)>>2)&1073741820-El))) = j
	dq = j + 1
cx:
	Em = lc + 28
	if uint32(ra+Em) < uint32(rb) {
		c = dq
		lc = Em
		goto lc
	}
	En = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if En == 0 {
		et = dq
		dr = gF
		goto ag
	}
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(rb-4))))
	if base.B2i32(Eo != 126)&base.B2i32(Eo != 78) != 0 {
		et = dq
		dr = gF
		goto ag
	}
	aca = int32(*(*uint8)(unsafe.Add(a, uint32(rb-2))))
	if aca != 8 {
		et = dq
		dr = gF
		goto ag
	}
	acb = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	re = 36
	et = dq
	dr = r + acb*re + En*re - re
ag:
	acc = *(*int32)(unsafe.Add(a, uint32(dn)+16))
	if acc != 0 {
		goto lz
	}
	gK = bj
	gL = k0
	ev = aq
	ER = bk
	gM = k1
	ES = et
	ET = la
	gN = S
	li = lb
	gO = k3
	gP = dm
	bR = gB
	gQ = q7
	gR = k4
	gS = k5
	gT = k6
	gU = gC
	gV = k7
	gW = k8
	gX = k9
lA:
	*(*int32)(unsafe.Add(a, uint32(ev)+24)) = ES
	EU = *(*int32)(unsafe.Add(a, uint32(li+DR)+40))
	if EU < 0 {
		Fc = gK
		Fd = gL
		Fe = ev
		Ff = ER
		Fg = gM
		Fh = ET
		Fi = gN
		Fj = li
		Fk = gO
		rp = gP
		Fl = bR
		lm = gQ
		Fm = gR
		Fn = gS
		Fo = gT
		Fp = gU
		Fq = gV
		Fr = gW
		Fs = gX
		goto hU
	}
	EV = 0
	*(*int32)(unsafe.Add(a, uint32(DJ))) = EV - gD
	EW = k2 << 2
	rj = bR + EW
	rk = EU
	lj = 1
	rl = k2
	EX = EV
lB:
	lk = 1
	*(*int32)(unsafe.Add(a, uint32(bR+rl<<2))) = rk + lk
	EY = EX + lk
	gY = rl + lk
	EZ = *(*int32)(unsafe.Add(a, uint32(li+rk*56)+44))
	if 0 <= EZ {
		rj = rj + 4
		rk = EZ
		lj = lj + lk
		rl = gY
		EX = EY
		goto lB
	}
	if uint32(EY) < 2 {
		ew = gK
		ex = gL
		ey = ev
		g0 = gM
		g1 = gY
		ln = gN
		ez = gO
		g2 = gP
		g3 = bR
		lo = gQ
		g4 = gR
		g5 = gS
		g6 = gT
		lp = gU
		g7 = gV
		g8 = gW
		eA = gX
		goto aF
	}
	E0 = bR + gY<<2
	E1 = EW + bR
	E2 = 0
	E3 = 1
	E4 = int32(uint32(lj) >> (uint(E3) % 32))
	if E4 != E3 {
		goto lC
	}
	ro = E2
lD:
	E9 = 2
	Fa = E1 + ro<<(uint(E9)%32)
	acK = *(*int32)(unsafe.Add(a, uint32(Fa)))
	Fb = E0 + (ro^-1)<<(uint(E9)%32)
	acL = *(*int32)(unsafe.Add(a, uint32(Fb)))
	*(*int32)(unsafe.Add(a, uint32(Fa))) = acL
	*(*int32)(unsafe.Add(a, uint32(Fb))) = acK
	ew = gK
	ex = gL
	ey = ev
	g0 = gM
	g1 = gY
	ln = gN
	ez = gO
	g2 = gP
	g3 = bR
	lo = gQ
	g4 = gR
	g5 = gS
	g6 = gT
	lp = gU
	g7 = gV
	g8 = gW
	eA = gX
	goto aF
k8:
	abd = *(*int32)(unsafe.Add(a, uint32(bj)+44))
	abe = *(*int32)(unsafe.Add(a, uint32(bj)+60))
	q6 = Fn9490(m, (abd+abe)<<2)
	a = m.M
	abf = m.ExcPending
	if abf != 0 {
		goto a
	}
	abg = *(*int32)(unsafe.Add(a, uint32(bj)+44))
	abh = *(*int32)(unsafe.Add(a, uint32(bj)+60))
	DK = (abg + abh) << 2
	if DK != 0 {
		goto lE
	}
lF:
	DL = er + 1
	*(*int32)(unsafe.Add(a, uint32(dm+DL<<2))) = q6
	abj = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	i = q6
	lb = abj
	q7 = DL
	goto k9
lE:
	abi = *(*int32)(unsafe.Add(a, uint32(dm+er<<2)))
	base.MemoryCopy(m, q6, abi, DK)
	goto lF
la:
	es = DO
	gE = DM
lG:
	DP = *(*int32)(unsafe.Add(a, uint32(es)+44))
	if DP < 0 {
		goto lH
	}
	abm = *(*int32)(unsafe.Add(a, uint32(es)+40))
	*(*int32)(unsafe.Add(a, uint32(i+abm<<2))) = DP
	q8 = gE
lI:
	DQ = *(*int32)(unsafe.Add(a, uint32(es)))
	if DQ != 0 {
		es = DQ
		gE = q8
		goto lG
	}
	q9 = q8
	goto lb
lH:
	*(*int32)(unsafe.Add(a, uint32(es)+44)) = gE
	abl = *(*int32)(unsafe.Add(a, uint32(es)+40))
	*(*int32)(unsafe.Add(a, uint32(i+abl<<2))) = gE
	q8 = gE + 1
	goto lI
ld:
	abo = *(*int32)(unsafe.Add(a, uint32(h+4)))
	abp = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abo)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(r+s*36))) = abp
	goto le
lf:
	abq = *(*int32)(unsafe.Add(a, uint32(h+8)))
	abr = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abq)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+4)) = abr
	goto lg
r:
	j = bQ + 1
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+12)) = aR
	ab7 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ab7)>>2)&1073741820-12))) = aR
	bQ = aR
	goto r
ly:
	if S == 0 {
		bP = c
		goto cA
	}
	if ar == 8 {
		goto lJ
	}
	gH = c
lK:
	if gG != 8 {
		bP = gH
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+16)) = gH
	ab3 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ab3)>>2)&1073741820-12))) = gH
	bP = gH + 1
cA:
	if ld != 207 {
		j = bP
		goto c
	}
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(h+53))))
	if Eh&14 == 0 {
		j = bP
		goto c
	}
	Ei = 36
	Ej = r + s*Ei
	Ek = h + 32
	ab4 = *(*int32)(unsafe.Add(a, uint32(Ek)))
	ab5 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ab4)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(Ej+Ei))) = ab5
	if S == 0 {
		j = bP
		goto c
	}
	if Eh != 8 {
		j = bP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Ej+48))) = bP
	ab6 = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ab6)>>2)&1073741820-12))) = bP
	bQ = bP
	goto r
lw:
	if S == 0 {
		j = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+12)) = c
	ab1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ab1)>>2)&1073741820-12))) = c
	bQ = c
	goto r
lx:
	abZ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if abZ&1|S == 0 {
		j = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+16)) = c
	ab0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ab0)>>2)&1073741820-12))) = c
	bQ = c
	goto r
ls:
	if gG != 8 {
		goto lL
	}
lM:
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+16)) = c
	abY = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abY)>>2)&1073741820-12))) = c
	bQ = c
	goto r
lt:
	if DV != 0 {
		aR = c
		goto q
	}
	j = c
	goto c
lv:
	if ar != 8 {
		j = c
		goto c
	}
	abX = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if abX&4096|S != 0 {
		aR = c
		goto q
	}
	j = c
	goto c
cz:
	if S == 0 {
		goto lN
	}
	if ar == 8 {
		aR = c
		goto q
	}
	j = c
	goto c
lr:
	Eg = 12
	abU = *(*int32)(unsafe.Add(a, uint32(h+Eg)))
	abV = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abU)>>2)&1073741820-Eg)))
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+8)) = abV
	goto cz
lu:
	Ef = 12
	abS = *(*int32)(unsafe.Add(a, uint32(h+Ef)))
	abT = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abS)>>2)&1073741820-Ef)))
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+8)) = abT
	j = c
	goto c
lo:
	if S == 0 {
		j = c
		goto c
	}
	if ar == 8 {
		aR = c
		goto q
	}
	j = c
	goto c
lk:
	if ar == 8 {
		aR = c
		goto q
	}
	j = c
	goto c
ll:
	if ar == 8 {
		goto lO
	}
	rd = c
lP:
	abP = int32(*(*uint8)(unsafe.Add(a, uint32(h+53))))
	if abP&14 == 0 {
		j = rd
		goto c
	}
	Ee = 36
	abQ = *(*int32)(unsafe.Add(a, uint32(h+32)))
	abR = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abQ)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(r+s*Ee+Ee))) = abR
	j = rd
	goto c
lm:
	abL = int32(*(*uint8)(unsafe.Add(a, uint32(h+53))))
	if abL&14 == 0 {
		j = c
		goto c
	}
	Ed = 36
	abM = *(*int32)(unsafe.Add(a, uint32(h+32)))
	abN = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abM)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(r+s*Ed+Ed))) = abN
	j = c
	goto c
lq:
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+53))))
	if D9&14 == 0 {
		j = c
		goto c
	}
	Ea = 36
	Eb = r + s*Ea
	Ec = h + 32
	abI = *(*int32)(unsafe.Add(a, uint32(Ec)))
	abJ = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abI)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(Eb+Ea))) = abJ
	if D9 != 8 {
		j = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Eb+48))) = c
	abK = *(*int32)(unsafe.Add(a, uint32(Ec)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abK)>>2)&1073741820-12))) = c
	bQ = c
	goto r
lj:
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+53))))
	if D5&14 == 0 {
		j = c
		goto c
	}
	D6 = 36
	D7 = r + s*D6
	D8 = h + 32
	abF = *(*int32)(unsafe.Add(a, uint32(D8)))
	abG = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abF)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(D7+D6))) = abG
	if S == 0 {
		j = c
		goto c
	}
	if D5 != 8 {
		j = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D7+48))) = c
	abH = *(*int32)(unsafe.Add(a, uint32(D8)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abH)>>2)&1073741820-12))) = c
	bQ = c
	goto r
lp:
	if S == 0 {
		dp = c
		goto cB
	}
	if ar != 8 {
		dp = c
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+12)) = c
	abB = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abB)>>2)&1073741820-12))) = c
	dp = c + 1
cB:
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+53))))
	if D1&14 == 0 {
		j = dp
		goto c
	}
	D2 = 36
	D3 = r + s*D2
	D4 = h + 32
	abC = *(*int32)(unsafe.Add(a, uint32(D4)))
	abD = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abC)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(D3+D2))) = abD
	if D1 != 8 {
		j = dp
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D3+48))) = dp
	abE = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abE)>>2)&1073741820-12))) = dp
	bQ = dp
	goto r
li:
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(h+53))))
	if DX&14 == 0 {
		do = c
		goto aP
	}
	DY = 36
	DZ = r + s*DY
	D0 = h + 32
	abx = *(*int32)(unsafe.Add(a, uint32(D0)))
	aby = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abx)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(DZ+DY))) = aby
	if S == 0 {
		do = c
		goto aP
	}
	if DX != 8 {
		do = c
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(DZ+48))) = c
	abz = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abz)>>2)&1073741820-12))) = c
	do = c + 1
aP:
	if ar != 8 {
		j = do
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+12)) = do
	abA = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abA)>>2)&1073741820-12))) = do
	bQ = do
	goto r
ln:
	if gG == 8 {
		goto lQ
	}
	rc = c
lR:
	if ar == 8 {
		aR = rc
		goto q
	}
	j = rc
	goto c
lh:
	if S == 0 {
		le = c
		goto cC
	}
	if gG != 8 {
		le = c
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+16)) = c
	abv = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abv)>>2)&1073741820-12))) = c
	le = c + 1
cC:
	if ar != 8 {
		j = le
		goto c
	}
	aR = le
	goto q
lQ:
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+16)) = c
	abw = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abw)>>2)&1073741820-12))) = c
	rc = c + 1
	goto lR
lO:
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+12)) = c
	abO = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(abO)>>2)&1073741820-12))) = c
	rd = c + 1
	goto lP
lN:
	if ar != 8 {
		j = c
		goto c
	}
	abW = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if abW&1 != 0 {
		aR = c
		goto q
	}
	j = c
	goto c
lL:
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+4)) = -1
	goto lM
lJ:
	*(*int32)(unsafe.Add(a, uint32(r+s*36)+12)) = c
	ab2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ab2)>>2)&1073741820-12))) = c
	gH = c + 1
	goto lK
lz:
	rf = et
	lf = 0
lS:
	acd = *(*int32)(unsafe.Add(a, uint32(dn)))
	Ep = 2
	Eq = *(*int32)(unsafe.Add(a, uint32(acd+lf<<(uint(Ep)%32))))
	Er = DN + Eq<<(uint(Ep)%32)
	Es = *(*int32)(unsafe.Add(a, uint32(Er)))
	if Es == 0 {
		eu = rf
		goto ah
	}
	Et = 0
	lg = lb + Eq*56
	aa = Es
	cE = rf
lT:
	Eu = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bk == Eu {
		goto lU
	}
	if 0 <= Eu {
		bl = cE
		goto O
	}
	Ez = 0
	acn = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aco = *(*int32)(unsafe.Add(a, uint32(lg)+24))
	EA = acn + aco<<2
	acp = *(*int32)(unsafe.Add(a, uint32(EA)))
	if bk != acp {
		goto lV
	}
	ED = Ez
lW:
	acr = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	EE = 2
	EF = acr + ED<<(uint(EE)%32)
	acs = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	EG = *(*int32)(unsafe.Add(a, uint32(i+acs<<(uint(EE)%32))))
	*(*int32)(unsafe.Add(a, uint32(EF))) = EG
	if base.B2i32(lf == Et)&base.B2i32(dr != Et) == 0 {
		bl = cE
		goto O
	}
	act = *(*int32)(unsafe.Add(a, uint32(dr)+16))
	if EG != act {
		bl = cE
		goto O
	}
	acu = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	*(*int32)(unsafe.Add(a, uint32(EF))) = acu
	bl = cE
O:
	EH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if EH != 0 {
		aa = EH
		cE = bl
		goto lT
	}
	EI = *(*int32)(unsafe.Add(a, uint32(Er)))
	if EI == 0 {
		eu = bl
		goto ah
	}
	gI = EI
lX:
	EJ = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	if EJ < 0 {
		eu = bl
		goto ah
	}
	lh = *(*int32)(unsafe.Add(a, uint32(gI)))
	if EJ == bk {
		goto lY
	}
lZ:
	if lh != 0 {
		gI = lh
		goto lX
	}
	eu = bl
ah:
	EQ = lf + 1
	acE = *(*int32)(unsafe.Add(a, uint32(dn)+16))
	if uint32(EQ) < uint32(acE) {
		rf = eu
		lf = EQ
		goto lS
	}
	acF = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gK = bj
	gL = k0
	ev = aq
	ER = bk
	gM = k1
	ES = eu
	ET = la
	gN = S
	li = acF
	gO = k3
	gP = dm
	bR = gB
	gQ = q7
	gR = k4
	gS = k5
	gT = k6
	gU = gC
	gV = k7
	gW = k8
	gX = k9
	goto lA
lU:
	ace = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+52)))
	if ace != 1 {
		goto cD
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if 0 <= Ev {
		goto l0
	}
l1:
	Ew = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if Ew < 0 {
		goto cD
	}
	acg = *(*int32)(unsafe.Add(a, uint32(i+Ew<<2)))
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = acg
cD:
	ach = *(*int32)(unsafe.Add(a, uint32(lg)+20))
	if ach != 0 {
		goto l2
	}
l3:
	acm = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if 0 <= acm {
		bl = cE
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = cE
	bl = cE + 1
	goto O
l0:
	acf = *(*int32)(unsafe.Add(a, uint32(i+Ev<<2)))
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = acf
	goto l1
l2:
	aci = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	rg = aci
	Ex = 0
l4:
	acj = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	ack = *(*int32)(unsafe.Add(a, uint32(i+acj<<2)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ack
	Ey = Ex + 1
	acl = *(*int32)(unsafe.Add(a, uint32(lg)+20))
	if uint32(Ey) < uint32(acl) {
		rg = rg + 4
		Ex = Ey
		goto l4
	}
	goto l3
lV:
	rh = EA + 4
	EB = Ez
l5:
	EC = EB + 1
	acq = *(*int32)(unsafe.Add(a, uint32(rh)))
	if acq != bk {
		rh = rh + 4
		EB = EC
		goto l5
	}
	ED = EC
	goto lW
lY:
	if lh == 0 {
		eu = bl
		goto ah
	}
	gJ = lh
l6:
	acv = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if 0 <= acv {
		goto cE
	}
	acw = *(*int32)(unsafe.Add(a, uint32(gJ)+40))
	acx = *(*int32)(unsafe.Add(a, uint32(gI)+40))
	if acw != acx {
		goto cE
	}
	EK = 0
	acy = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	acz = *(*int32)(unsafe.Add(a, uint32(lg)+24))
	EL = acy + acz<<2
	acA = *(*int32)(unsafe.Add(a, uint32(EL)))
	if bk != acA {
		goto l7
	}
	EO = EK
l8:
	acC = *(*int32)(unsafe.Add(a, uint32(gJ)+64))
	acD = *(*int32)(unsafe.Add(a, uint32(gI)+44))
	*(*int32)(unsafe.Add(a, uint32(acC+EO<<2))) = acD
cE:
	EP = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if EP != 0 {
		gJ = EP
		goto l6
	}
	goto lZ
l7:
	ri = EL + 4
	EM = EK
l9:
	EN = EM + 1
	acB = *(*int32)(unsafe.Add(a, uint32(ri)))
	if acB != bk {
		ri = ri + 4
		EM = EN
		goto l9
	}
	EO = EN
	goto l8
lC:
	ll = rj
	gZ = E1
	rm = E2
ma:
	acG = *(*int32)(unsafe.Add(a, uint32(gZ)))
	acH = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = acH
	*(*int32)(unsafe.Add(a, uint32(ll))) = acG
	E5 = gZ + 4
	acI = *(*int32)(unsafe.Add(a, uint32(E5)))
	E6 = 2
	E7 = E0 + (rm^1073741822)<<(uint(E6)%32)
	acJ = *(*int32)(unsafe.Add(a, uint32(E7)))
	*(*int32)(unsafe.Add(a, uint32(E5))) = acJ
	*(*int32)(unsafe.Add(a, uint32(E7))) = acI
	E8 = 8
	rn = rm + E6
	if E4&2147483646 != rn {
		ll = ll - E8
		gZ = gZ + E8
		rm = rn
		goto ma
	}
	if lj&2 == 0 {
		ew = gK
		ex = gL
		ey = ev
		g0 = gM
		g1 = gY
		ln = gN
		ez = gO
		g2 = gP
		g3 = bR
		lo = gQ
		g4 = gR
		g5 = gS
		g6 = gT
		lp = gU
		g7 = gV
		g8 = gW
		eA = gX
		goto aF
	}
	ro = rn
	goto lD
hV:
	acN = *(*int32)(unsafe.Add(a, uint32(rp+lm<<2)))
	Fn9443(m, acN)
	a = m.M
	acO = m.ExcPending
	if acO != 0 {
		goto a
	}
	Ft = lm - 1
	goto hW
hX:
	Fn9443(m, g2)
	a = m.M
	acP = m.ExcPending
	if acP != 0 {
		goto a
	}
	goto hY
hZ:
	Fn9443(m, g3)
	a = m.M
	acQ = m.ExcPending
	if acQ != 0 {
		goto a
	}
	goto h0
h1:
	Fn9443(m, g0)
	a = m.M
	acR = m.ExcPending
	if acR != 0 {
		goto a
	}
	goto h2
gq:
	Fn9375(m, aS, 8, 9001048, am)
	a = m.M
	acX = m.ExcPending
	if acX != 0 {
		goto a
	}
	goto gr
mb:
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = ls
	*(*int32)(unsafe.Add(a, uint32(eC))) = 32
	Fn11874(m, 1, 9229884, eC)
	a = m.M
	adG = m.ExcPending
	if adG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	ls = *(*int32)(unsafe.Add(a, uint32(am)+24))
	acZ = base.B2i32(uint32(ls) < 134217728)
	if acZ == 0 {
		goto mb
	}
	if uint32(ls) < 134217728 {
		goto mc
	}
	FC = 134217728
md:
	eD = FC << 5
	g9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	FD = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(g9)))
	if uint32(eD) <= uint32(FD-rr) {
		goto me
	}
	FE = eD | 16
	FF = FD - g9
	if uint32(FF) < uint32(FE) {
		goto mf
	}
	rs = FF
mg:
	eE = Fn9490(m, rs)
	a = m.M
	ac0 = m.ExcPending
	if ac0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = g9
	*(*int32)(unsafe.Add(a, uint32(cF))) = eE
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = rs + eE
	FG = eE + 16
	*(*int32)(unsafe.Add(a, uint32(eE))) = FG + eD
	lt = FG
mh:
	if eD != 0 {
		goto mi
	}
mj:
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = lt
	an = lt
	goto gt
mc:
	FC = ls
	goto md
me:
	*(*int32)(unsafe.Add(a, uint32(g9))) = rr + eD
	lt = rr
	goto mh
mf:
	rs = FE
	goto mg
mi:
	base.MemoryFill(m, lt, int32(0), eD)
	goto mj
gu:
	ab = an
	eF = FI
mk:
	*(*int32)(unsafe.Add(a, uint32(ab))) = eF
	lu = -1
	*(*int32)(unsafe.Add(a, uint32(ab+108))) = lu
	nT = -1
	*(*int64)(unsafe.Add(a, uint32(ab+100))) = nT
	*(*int32)(unsafe.Add(a, uint32(ab+96))) = eF + 3
	*(*int32)(unsafe.Add(a, uint32(ab+76))) = lu
	*(*int64)(unsafe.Add(a, uint32(ab+68))) = nT
	*(*int32)(unsafe.Add(a, uint32(ab - -64))) = eF + 2
	*(*int32)(unsafe.Add(a, uint32(ab+44))) = lu
	*(*int64)(unsafe.Add(a, uint32(ab+36))) = nT
	*(*int32)(unsafe.Add(a, uint32(ab+32))) = eF + 1
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = lu
	FJ = 4
	*(*int64)(unsafe.Add(a, uint32(ab+FJ))) = nT
	rt = eF + FJ
	if rt != as&2147483644 {
		ab = ab + 128
		eF = rt
		goto mk
	}
	if FH == 0 {
		goto b5
	}
	ru = rt
	goto gv
gx:
	lv = an + as<<5
	FN = rw
ml:
	Tj = -1
	*(*int64)(unsafe.Add(a, uint32(lv)+8)) = Tj
	*(*int64)(unsafe.Add(a, uint32(lv))) = Tj
	FO = FN - 1
	if FO != 0 {
		lv = lv + 32
		FN = FO
		goto ml
	}
	rx = as + rw
	goto gy
gA:
	ac1 = *(*int32)(unsafe.Add(a, uint32(am)+36))
	FR = 36
	hb = lw*28 - 24
	aT = ac1 + lw*FR - FR
	FS = lw
mm:
	cG = FS - 1
	lx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 0 <= lx {
		goto mn
	}
mo:
	ly = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	if ly < 0 {
		goto cF
	}
	if lx == ly {
		goto cF
	}
	FU = an + ly<<5
	ac3 = *(*int32)(unsafe.Add(a, uint32(FU)+12))
	*(*int32)(unsafe.Add(a, uint32(aT+28))) = ac3
	*(*int32)(unsafe.Add(a, uint32(FU)+12)) = cG
cF:
	lz = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if lz == ly {
		goto aQ
	}
	if lz < 0 {
		goto aQ
	}
	if lx == lz {
		goto aQ
	}
	FV = an + lz<<5
	ac4 = *(*int32)(unsafe.Add(a, uint32(FV)+12))
	*(*int32)(unsafe.Add(a, uint32(aT+32))) = ac4
	*(*int32)(unsafe.Add(a, uint32(FV)+12)) = cG
aQ:
	FW = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	if 0 <= FW {
		goto mp
	}
mq:
	FY = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	if 0 <= FY {
		goto mr
	}
ms:
	F1 = *(*int32)(unsafe.Add(a, uint32(aT+20)))
	if 0 <= F1 {
		goto mt
	}
mu:
	if 0 < cG {
		hb = hb - 28
		aT = aT - 36
		FS = cG
		goto mm
	}
	goto gB
mn:
	FT = an + lx<<5
	ac2 = *(*int32)(unsafe.Add(a, uint32(FT)+12))
	*(*int32)(unsafe.Add(a, uint32(aT+24))) = ac2
	*(*int32)(unsafe.Add(a, uint32(FT)+12)) = cG
	goto mo
mp:
	ac5 = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	ac6 = *(*int32)(unsafe.Add(a, uint32(ac5+hb)))
	FX = an + FW<<5
	*(*int32)(unsafe.Add(a, uint32(FX)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(FX))) = int32(uint32(ac6)>>4) - 3
	goto mq
mr:
	ac7 = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	FZ = 4
	ac8 = *(*int32)(unsafe.Add(a, uint32(ac7+hb+FZ)))
	F0 = an + FY<<5
	*(*int32)(unsafe.Add(a, uint32(F0)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(F0))) = int32(uint32(ac8)>>(uint(FZ)%32)) - 3
	goto ms
mt:
	ac9 = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	ada = *(*int32)(unsafe.Add(a, uint32(ac9+hb+8)))
	F2 = an + F1<<5
	*(*int32)(unsafe.Add(a, uint32(F2)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(F2))) = int32(uint32(ada)>>4) - 3
	goto mu
gE:
	adc = ry
	add = rz
	rH = rA
	ade = rB
	hc = rC
	adf = rD
	adg = rE
	rI = lA
	adh = lB
	adi = rF
	x = F4
	adj = rG
mv:
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = rI
	adk = *(*int32)(unsafe.Add(a, uint32(x)+44))
	F5 = hc + adk<<5
	*(*int32)(unsafe.Add(a, uint32(F5)+16)) = x
	adl = *(*int32)(unsafe.Add(a, uint32(x)+40))
	*(*int32)(unsafe.Add(a, uint32(F5))) = adl
	adm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if adm < 0 {
		goto mw
	}
	adv = *(*int32)(unsafe.Add(a, uint32(x)+64))
	Gk = *(*int32)(unsafe.Add(a, uint32(adv)))
	Gl = hc + Gk<<5
	he = *(*int32)(unsafe.Add(a, uint32(Gl)+20))
	Gm = 0
	Gn = base.B2i32(he != Gm)
	if he == Gm {
		lH = Gn
		goto aR
	}
	if he == x {
		lH = Gn
		goto aR
	}
	eI = he
mx:
	adw = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if adw < 0 {
		goto my
	}
	adC = *(*int32)(unsafe.Add(a, uint32(eI)+56))
	Gr = adC
mz:
	lG = *(*int32)(unsafe.Add(a, uint32(Gr)))
	Gs = 0
	Gt = base.B2i32(lG != Gs)
	if lG == Gs {
		lH = Gt
		goto aR
	}
	if lG != x {
		eI = lG
		goto mx
	}
	lH = Gt
aR:
	if lH != 0 {
		goto mA
	}
cG:
	adD = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(adD))) = he
	*(*int32)(unsafe.Add(a, uint32(Gl)+20)) = x
mA:
	adE = int32(*(*uint8)(unsafe.Add(a, uint32(x)+52)))
	if adE != 1 {
		goto ai
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if Gu < 0 {
		goto mB
	}
	Gw = Gu
mC:
	Gx = hc + Gw<<5
	adF = *(*int32)(unsafe.Add(a, uint32(Gx)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = adF
	*(*int32)(unsafe.Add(a, uint32(Gx)+24)) = x
ai:
	Gy = *(*int32)(unsafe.Add(a, uint32(x)))
	if Gy != 0 {
		x = Gy
		goto mv
	}
	rK = adc
	rL = add
	rM = rH
	rN = ade
	rO = hc
	rP = adf
	rQ = adg
	Gz = rI
	GA = adh
	rR = adi
	rS = adj
	goto gF
mw:
	F6 = *(*int32)(unsafe.Add(a, uint32(rH)+8))
	F7 = *(*int32)(unsafe.Add(a, uint32(F6+rI*56)+20))
	if F7 == 0 {
		goto ai
	}
	adn = *(*int32)(unsafe.Add(a, uint32(x)+64))
	rJ = 0
mD:
	F8 = rJ << 2
	F9 = *(*int32)(unsafe.Add(a, uint32(adn+F8)))
	Ga = hc + F9<<5
	hd = *(*int32)(unsafe.Add(a, uint32(Ga)+20))
	Gb = 0
	Gc = base.B2i32(hd != Gb)
	if hd == Gb {
		lE = Gc
		goto aS
	}
	if hd == x {
		lE = Gc
		goto aS
	}
	eH = hd
mE:
	ado = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if ado < 0 {
		goto mF
	}
	adt = *(*int32)(unsafe.Add(a, uint32(eH)+56))
	Gg = adt
mG:
	lD = *(*int32)(unsafe.Add(a, uint32(Gg)))
	Gh = 0
	Gi = base.B2i32(lD != Gh)
	if lD == Gh {
		lE = Gi
		goto aS
	}
	if lD != x {
		eH = lD
		goto mE
	}
	lE = Gi
aS:
	if lE != 0 {
		goto mH
	}
cH:
	adu = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(adu+F8))) = hd
	*(*int32)(unsafe.Add(a, uint32(Ga)+20)) = x
mH:
	Gj = rJ + 1
	if Gj != F7 {
		rJ = Gj
		goto mD
	}
	goto ai
mF:
	adp = *(*int32)(unsafe.Add(a, uint32(eH)+48))
	Gd = *(*int32)(unsafe.Add(a, uint32(F6+adp*56)+20))
	if Gd == 0 {
		goto cH
	}
	adq = *(*int32)(unsafe.Add(a, uint32(eH)+64))
	lC = 0
	Ge = Gd
mI:
	adr = *(*int32)(unsafe.Add(a, uint32(lC+adq)))
	if F9 == adr {
		ads = *(*int32)(unsafe.Add(a, uint32(eH)+56))
		Gg = ads + lC
		goto mG
	}
	Gf = Ge - 1
	if Gf != 0 {
		lC = lC + 4
		Ge = Gf
		goto mI
	}
	goto cH
my:
	adx = *(*int32)(unsafe.Add(a, uint32(rH)+8))
	ady = *(*int32)(unsafe.Add(a, uint32(eI)+48))
	Go = *(*int32)(unsafe.Add(a, uint32(adx+ady*56)+20))
	if Go == 0 {
		goto cG
	}
	adz = *(*int32)(unsafe.Add(a, uint32(eI)+64))
	lF = 0
	Gp = Go
mJ:
	adA = *(*int32)(unsafe.Add(a, uint32(lF+adz)))
	if Gk == adA {
		adB = *(*int32)(unsafe.Add(a, uint32(eI)+56))
		Gr = adB + lF
		goto mz
	}
	Gq = Gp - 1
	if Gq != 0 {
		lF = lF + 4
		Gp = Gq
		goto mJ
	}
	goto cG
mB:
	Gv = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if Gv < 0 {
		goto ai
	}
	Gw = Gv
	goto mC
gG:
	GE = 0
	GF = GE
	lJ = lI + 28
	rW = GE
mK:
	adH = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	if adH&1 != 0 {
		goto mL
	}
	adI = *(*int32)(unsafe.Add(a, uint32(cH)+80))
	lK = *(*int32)(unsafe.Add(a, uint32(adI+rW)))
	adJ = *(*int32)(unsafe.Add(a, uint32(lK)+12))
	if adJ != 20 {
		goto cI
	}
	asd = *(*int64)(unsafe.Add(a, uint32(lK)+16))
	ase = *(*int64)(unsafe.Add(a, uint32(lK+24)))
	asf = int64(*(*uint32)(unsafe.Add(a, uint32(lK+32))))
	if asd^8315178041243628648|(ase^7307195284741582704)|(asf^1919247457) != 0 {
		goto cI
	}
	GG = 8
mM:
	adK = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	adL = GG | adK&243
	*(*uint8)(unsafe.Add(a, uint32(lJ))) = uint8(adL)
cI:
	GH = GF + 1
	GI = *(*int32)(unsafe.Add(a, uint32(cH)+60))
	if GH < GI {
		GF = GH
		lJ = lJ + 32
		rW = rW + 4
		goto mK
	}
	adM = *(*int32)(unsafe.Add(a, uint32(y)+24))
	lL = GI
	rX = adM
	goto gH
mL:
	GG = 4
	goto mM
gI:
	GJ = lL
	lM = lI + lL<<5
	GK = rX
mN:
	GL = *(*int32)(unsafe.Add(a, uint32(lM)))
	adN = *(*int32)(unsafe.Add(a, uint32(cH)+60))
	if GL < adN {
		goto mO
	}
	rY = GK
mP:
	GN = GJ + 1
	if GN < rY {
		GJ = GN
		lM = lM + 32
		GK = rY
		goto mN
	}
	goto gJ
mO:
	GM = lM + 28
	adO = int32(*(*uint8)(unsafe.Add(a, uint32(GM))))
	adP = int32(*(*uint8)(unsafe.Add(a, uint32(lI+GL<<5)+28)))
	adQ = adO&243 | adP&12
	*(*uint8)(unsafe.Add(a, uint32(GM))) = uint8(adQ)
	adR = *(*int32)(unsafe.Add(a, uint32(y)+24))
	rY = adR
	goto mP
gK:
	adT = Fn9490(m, lN)
	a = m.M
	adU = m.ExcPending
	if adU != 0 {
		goto a
	}
	cI = adT
	goto gL
gM:
	base.MemoryFill(m, cI, int32(0), lN)
	goto gN
gO:
	ac = 0
mQ:
	GR = ac << 5
	r1 = hf + GR
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(r1)+28)))
	adV = GS | 1
	*(*uint8)(unsafe.Add(a, uint32(r1)+28)) = uint8(adV)
	adW = *(*int32)(unsafe.Add(a, uint32(y)+40))
	GT = *(*int32)(unsafe.Add(a, uint32(adW+GR)+12))
	if GT < 0 {
		goto cJ
	}
	adX = *(*int32)(unsafe.Add(a, uint32(y)+36))
	adY = *(*int32)(unsafe.Add(a, uint32(cH)+68))
	r2 = GT
mR:
	GU = r2 * 36
	ds = adX + GU
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(adY+r2*28)+24)))
	if uint32(cJ) <= 152 {
		goto mS
	}
	switch cJ - 168 {
	case 0, 15:
		goto cK
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto aT
	default:
	}
	if cJ != 153 {
		goto aT
	}
cK:
	ad1 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if ad1 != ac {
		goto w
	}
	ad2 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if ad2 != ac {
		goto aU
	}
w:
	ad6 = GS & 254
	*(*uint8)(unsafe.Add(a, uint32(r1)+28)) = uint8(ad6)
	GV = cI + int32(uint32(ac)>>3)&536870908
	ad7 = *(*int32)(unsafe.Add(a, uint32(GV)))
	*(*int32)(unsafe.Add(a, uint32(GV))) = int32(int64(ad7) | int64(int32(1)<<(uint(ac)%32)))
cJ:
	GZ = ac + 1
	if GZ != rZ {
		ac = GZ
		goto mQ
	}
	goto gP
aU:
	r3 = GU + GP
	ad8 = *(*int32)(unsafe.Add(a, uint32(r3)))
	if ac != ad8 {
		goto mT
	}
	GX = 24
mU:
	GY = *(*int32)(unsafe.Add(a, uint32(GX+r3)))
	if 0 <= GY {
		r2 = GY
		goto mR
	}
	goto cJ
aT:
	ad3 = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if ad3 != ac {
		goto w
	}
	if cJ == 72 {
		goto w
	}
	if cJ == 147 {
		goto w
	}
	ad4 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if ad4 == ac {
		goto w
	}
	ad5 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if ad5 != ac {
		goto aU
	}
	goto w
mS:
	if cJ == 22 {
		goto cK
	}
	if base.B2i32(cJ != 78)&base.B2i32(cJ != 126) != 0 {
		goto aT
	}
	adZ = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if adZ != ac {
		goto w
	}
	ad0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if ad0 == ac {
		goto w
	}
	goto aU
mT:
	ad9 = *(*int32)(unsafe.Add(a, uint32(r3)+4))
	if ad9 == ac {
		goto mV
	}
	GW = 32
mW:
	GX = GW
	goto mU
mV:
	GW = 28
	goto mW
gQ:
	lO = 1
	hh = 0
cL:
	G1 = *(*int32)(unsafe.Add(a, uint32(cI+hh<<2)))
	if G1 == 0 {
		goto mX
	}
	G2 = lO
	r4 = G1
	hi = hh << 5
mY:
	if r4&1 == 0 {
		dt = G2
		goto P
	}
	G3 = cI + int32(uint32(hi)>>3)&536870908
	aea = *(*int32)(unsafe.Add(a, uint32(G3)))
	*(*int32)(unsafe.Add(a, uint32(G3))) = aea & base.I32_rotl(int32(-2), hi)
	eJ = 0
	cK = *(*int32)(unsafe.Add(a, uint32(hf+hi<<5)+16))
	if cK == eJ {
		dt = eJ
		goto P
	}
	aeb = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if aeb < 0 {
		goto mZ
	}
	aen = *(*int32)(unsafe.Add(a, uint32(cK)+64))
	aeo = *(*int32)(unsafe.Add(a, uint32(aen)))
	Hg = hf + aeo<<5
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(Hg)+28)))
	if Hh&1 == 0 {
		dt = eJ
		goto P
	}
	aep = Hh & 254
	*(*uint8)(unsafe.Add(a, uint32(Hg)+28)) = uint8(aep)
	aeq = *(*int32)(unsafe.Add(a, uint32(cK)+64))
	Hi = *(*int32)(unsafe.Add(a, uint32(aeq)))
	Hj = cI + int32(uint32(Hi)>>3)&536870908
	aer = *(*int32)(unsafe.Add(a, uint32(Hj)))
	*(*int32)(unsafe.Add(a, uint32(Hj))) = int32(int64(aer) | int64(int32(1)<<(uint(Hi)%32)))
	dt = eJ
P:
	Hk = 1
	Hl = int32(uint32(r4) >> (uint(Hk) % 32))
	if Hl != 0 {
		G2 = dt
		r4 = Hl
		hi = hi + Hk
		goto mY
	}
	r8 = dt
m0:
	lQ = hh + 1
	aes = base.B2i32(uint32(hg) <= uint32(lQ))
	if uint32(hg) <= uint32(lQ) {
		goto m1
	}
	r9 = lQ
m2:
	Hm = aes | r8
	if uint32(lQ) < uint32(hg) {
		lO = Hm
		hh = r9
		goto cL
	}
	if r8&1 == 0 {
		lO = Hm
		hh = r9
		goto cL
	}
	goto gR
mX:
	r8 = lO
	goto m0
mZ:
	G4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	G5 = *(*int32)(unsafe.Add(a, uint32(cK)+48))
	aec = *(*int32)(unsafe.Add(a, uint32(G4+G5*56)+20))
	if aec == 0 {
		dt = eJ
		goto P
	}
	aed = *(*int32)(unsafe.Add(a, uint32(cK)+64))
	lP = eJ
	G6 = G5
	r5 = aed
	G7 = G4
	G8 = 0
m3:
	aee = *(*int32)(unsafe.Add(a, uint32(lP+r5)))
	G9 = aee << 5
	aef = *(*int32)(unsafe.Add(a, uint32(y)+40))
	aeg = int32(*(*uint8)(unsafe.Add(a, uint32(G9+aef)+28)))
	if aeg&1 != 0 {
		goto m4
	}
	r6 = G6
	He = r5
	r7 = G7
m5:
	Hf = G8 + 1
	aem = *(*int32)(unsafe.Add(a, uint32(r7+r6*56)+20))
	if uint32(Hf) < uint32(aem) {
		lP = lP + 4
		G6 = r6
		r5 = He
		G7 = r7
		G8 = Hf
		goto m3
	}
	dt = 0
	goto P
m4:
	Ha = G9 + hf
	aeh = int32(*(*uint8)(unsafe.Add(a, uint32(Ha)+28)))
	aei = aeh & 254
	*(*uint8)(unsafe.Add(a, uint32(Ha)+28)) = uint8(aei)
	Hb = *(*int32)(unsafe.Add(a, uint32(cK)+64))
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb+lP)))
	Hd = cI + int32(uint32(Hc)>>3)&536870908
	aej = *(*int32)(unsafe.Add(a, uint32(Hd)))
	*(*int32)(unsafe.Add(a, uint32(Hd))) = int32(int64(aej) | int64(int32(1)<<(uint(Hc)%32)))
	aek = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ael = *(*int32)(unsafe.Add(a, uint32(cK)+48))
	r6 = ael
	He = Hb
	r7 = aek
	goto m5
m1:
	r9 = 0
	goto m2
gS:
	aev = Fn9490(m, hj)
	a = m.M
	aew = m.ExcPending
	if aew != 0 {
		goto a
	}
	sb = lR
	sc = aev
	goto gT
gU:
	aey = Fn9490(m, hk)
	a = m.M
	aez = m.ExcPending
	if aez != 0 {
		goto a
	}
	Hn = sb
	se = aey
	goto gV
gW:
	aeA = Fn9490(m, hl)
	a = m.M
	aeB = m.ExcPending
	if aeB != 0 {
		goto a
	}
	aeC = *(*int32)(unsafe.Add(a, uint32(y)+24))
	sf = aeC
	lS = aeA
	goto gX
aV:
	if 32769 <= uint32(tJ) {
		goto m6
	}
m7:
	if 32769 <= uint32(tK) {
		goto m8
	}
m9:
	if 32769 <= uint32(tH) {
		goto na
	}
nb:
	m.G0 = tI
	I3 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	I4 = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	agI = m.G0
	eU = agI - 16
	m.G0 = eU
	I5 = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if I5 == 0 {
		goto nc
	}
	mj = I5
nd:
	mk = *(*int32)(unsafe.Add(a, uint32(ad)+60))
	agK = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if agK != 0 {
		goto ne
	}
	if mk <= 0 {
		eX = mk
		goto aW
	}
	ml = mj
	Jg = 0
nf:
	Jh = ml + 4
	agP = int32(*(*uint8)(unsafe.Add(a, uint32(Jh))))
	agQ = agP & 254
	*(*uint8)(unsafe.Add(a, uint32(Jh))) = uint8(agQ)
	*(*int32)(unsafe.Add(a, uint32(ml))) = -520093697
	Ji = Jg + 1
	Jj = *(*int32)(unsafe.Add(a, uint32(ad)+60))
	if Ji < Jj {
		ml = ml + 24
		Jg = Ji
		goto nf
	}
	eX = Jj
aW:
	agR = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if eX < agR {
		goto ng
	}
nh:
	Jn = 0
	Jo = m.G0
	agV = *(*int32)(unsafe.Add(a, uint32(u)+24))
	tS = agV + 31
	h1 = int32(uint32(tS) >> 5)
	mn = h1 << 2
	if 262176 <= uint32(tS) {
		goto ni
	}
	Jp = Jo - (mn+15)&1073741808
	m.G0 = Jp
	bq = Jp
nj:
	if mn != 0 {
		goto nk
	}
nl:
	Jq = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if 0 < Jq {
		goto nm
	}
nn:
	if h1 != 0 {
		goto no
	}
np:
	if 262176 <= uint32(tS) {
		goto nq
	}
nr:
	m.G0 = Jo
	ahL = m.G0
	mw = ahL - 32
	m.G0 = mw
	JP = *(*int32)(unsafe.Add(a, uint32(u)+24))
	t2 = 2
	JQ = 4
	ahM = *(*int32)(unsafe.Add(a, uint32(u)+28))
	JR = int32(uint32(JP+31) >> 5)
	JS = JR << (uint(t2) % 32)
	JT = (JS + JQ) & 1073741816
	h5 = (JP<<(uint(t2)%32)+JQ)&-8 + ahM<<(uint(t2)%32) + JT
	if 32769 <= uint32(h5) {
		goto ns
	}
	JU = mw - (h5+15)&-16
	m.G0 = JU
	mx = JU
nt:
	my = JT + mx
	h6 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	JV = 2
	cR = my + (h6<<(uint(JV)%32)+4)&-8
	JW = *(*int32)(unsafe.Add(a, uint32(u)+28))
	JX = JW << (uint(JV) % 32)
	if JX != 0 {
		goto nu
	}
nv:
	if h6 <= 0 {
		goto aX
	}
	JY = *(*int32)(unsafe.Add(a, uint32(u)+40))
	JZ = 0
	if h6 != 1 {
		goto nw
	}
	mB = JZ
nx:
	J5 = JY + mB<<5
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)+4))
	if J6 < 0 {
		goto aX
	}
	t4 = 2
	ahT = *(*int32)(unsafe.Add(a, uint32(cR+J6<<(uint(t4)%32))))
	*(*int32)(unsafe.Add(a, uint32(my+mB<<(uint(t4)%32)))) = ahT
	ahU = *(*int32)(unsafe.Add(a, uint32(J5)+4))
	*(*int32)(unsafe.Add(a, uint32(cR+ahU<<(uint(t4)%32)))) = mB
aX:
	if 0 < JW {
		goto ny
	}
	ap = ad
	iU = cP
	N = u
	uO = I3
	np = I4
	iV = eU
	NH = mx
	NI = mw
	NJ = h5
	iW = mh
nz:
	if 32769 <= uint32(NJ) {
		goto nA
	}
nB:
	m.G0 = NI + 32
	ag = 0
	iX = m.G0
	iY = *(*int32)(unsafe.Add(a, uint32(N)+24))
	nq = iY + 31
	nr = int32(uint32(nq)>>3) & 536870908
	if 262176 <= uint32(nq) {
		goto nC
	}
	NK = iX - (nr+15)&1073741808
	m.G0 = NK
	cd = NK
nD:
	if nr != 0 {
		goto nE
	}
nF:
	fk = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	if iY <= fk {
		goto cM
	}
	NL = 1
	NM = fk + NL
	if (iY-fk)&NL != 0 {
		goto nG
	}
	NO = fk
nH:
	if NM == iY {
		goto cM
	}
	iZ = NO
nI:
	NP = 3
	NQ = 536870908
	NR = cd + int32(uint32(iZ)>>(uint(NP)%32))&NQ
	aob = *(*int32)(unsafe.Add(a, uint32(NR)))
	uP = 1
	*(*int32)(unsafe.Add(a, uint32(NR))) = int32(int64(aob) | int64(uP<<(uint(iZ)%32)))
	NS = iZ + uP
	NT = cd + int32(uint32(NS)>>(uint(NP)%32))&NQ
	aoc = *(*int32)(unsafe.Add(a, uint32(NT)))
	*(*int32)(unsafe.Add(a, uint32(NT))) = int32(int64(aoc) | int64(uP<<(uint(NS)%32)))
	NU = iZ + 2
	if iY != NU {
		iZ = NU
		goto nI
	}
cM:
	NV = -1
	aod = Fn9393(m, ap, uO, N, cd, np)
	a = m.M
	aoe = m.ExcPending
	if aoe != 0 {
		goto a
	}
	if aod == -1 {
		goto nJ
	}
	if np&131072 != 0 {
		goto nK
	}
	cf = ap
	uW = iU
	uX = N
	uY = iV
	Os = cd
	uZ = iX
	u0 = iW
nL:
	u1 = 0
	aoR = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(cf+aoR<<2+132)))
	if q == u1 {
		goto cN
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if u2&16777216 != 0 {
		goto nM
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Ou = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if Ou == 0 {
		goto nN
	}
	Ow = Ou
nO:
	if Ot == 0 {
		goto nP
	}
	aoV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	Oy = u2 & 33554432
	Oz = -1
	bu = ag
	u3 = 0
	dS = ag
	a5 = ag
	cg = Oz
	cW = Oz
	a6 = ag
	bv = ag
	fo = ag
	aG = ag
nQ:
	u4 = aoV + u3*56
	aoW = *(*int32)(unsafe.Add(a, uint32(u4)+4))
	if 0 <= aoW {
		fu = bu
		fv = dS
		fw = a5
		fx = cg
		fy = cW
		fz = a6
		fA = bv
		fB = fo
		fC = aG
		goto aj
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+12))
	if u5 == 0 {
		fu = bu
		fv = dS
		fw = a5
		fx = cg
		fy = cW
		fz = a6
		fA = bv
		fB = fo
		fC = aG
		goto aj
	}
	OA = *(*int32)(unsafe.Add(a, uint32(cf)+68))
	OB = *(*int32)(unsafe.Add(a, uint32(u4)+8))
	OC = 28
	fp = OA + OB*OC + u5*OC
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(fp-4))))
	if base.B2i32(i2 != 111)&base.B2i32(i2 != 62) != 0 {
		fu = bu
		fv = dS
		fw = a5
		fx = cg
		fy = cW
		fz = a6
		fA = bv
		fB = fo
		fC = aG
		goto aj
	}
	nw = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if nw == 0 {
		goto nR
	}
	u6 = 28
	aoX = base.I32_div_s((OB+u5)*u6-u6, u6)
	cX = nw + aoX*36
	OD = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if OD == 0 {
		bw = cX
		goto D
	}
	OE = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if OE == 0 {
		bw = cX
		goto D
	}
	OF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if OF < 0 {
		bw = cX
		goto D
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(OD+OF<<5)+8))
	if u7 < 0 {
		bw = cX
		goto D
	}
	aoY = int32(*(*uint8)(unsafe.Add(a, uint32(OA+u7*28)+24)))
	if aoY != 130 {
		bw = cX
		goto D
	}
	OG = *(*int32)(unsafe.Add(a, uint32(OE+u7<<2)))
	if OG == 0 {
		bw = cX
		goto D
	}
	aoZ = *(*int32)(unsafe.Add(a, uint32(OG)+12))
	if cf == aoZ {
		fu = bu
		fv = dS
		fw = a5
		fx = cg
		fy = cW
		fz = a6
		fA = bv
		fB = fo
		fC = aG
		goto aj
	}
	bw = cX
D:
	ao0 = int32(*(*uint8)(unsafe.Add(a, uint32(fp-3))))
	OH = base.B2i32(ao0 != 1)
	if OH == 0 {
		goto nS
	}
	Pl = -486539265
	Pm = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if Pm == 0 {
		ah = Pl
		goto j
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if Pn < 0 {
		ah = Pl
		goto j
	}
	apc = *(*int32)(unsafe.Add(a, uint32(Pm+Pn*24)))
	ah = apc
j:
	Po = ah << 1
	apd = base.B2i32(i2 == 62)
	if i2 == 62 {
		goto nT
	}
	vi = 1024
nU:
	if i2 == 62 {
		goto nV
	}
	Pp = 1073740798
nW:
	if nw == 0 {
		goto aY
	}
	Pq = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if Pq == 0 {
		goto aY
	}
	nx = 0
	Pr = *(*int32)(unsafe.Add(a, uint32(bw)))
	if Pr < nx {
		ft = nx
		i5 = nx
		goto aZ
	}
	if vi&1024 != 0 {
		ft = nx
		i5 = 0
		goto aZ
	}
	Ps = Pq + Pr*24
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)+20))
	if Pt == 0 {
		goto aY
	}
	ape = int32(*(*uint8)(unsafe.Add(a, uint32(Ps)+4)))
	Pu = 1
	ft = Pt
	i5 = int32(uint32(ape)>>(uint(Pu)%32)) & Pu
aZ:
	if cW < 0 {
		goto nX
	}
	vj = 0
	if ft == vj {
		goto nY
	}
	if ft != dS {
		ny = 0
		nz = vj
		goto a0
	}
	if i5 != cW {
		goto nZ
	}
	Pw = cW
n0:
	ny = dS
	nz = Pw
a0:
	if OH == 0 {
		goto n1
	}
	if nw == 0 {
		goto G
	}
	PD = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if PD == 0 {
		goto G
	}
	PE = *(*int32)(unsafe.Add(a, uint32(bw)))
	if PE < 0 {
		goto G
	}
	bx = PD + PE*24
	apj = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+4)))
	if apj&1 == 0 {
		goto n2
	}
	if cg < 0 {
		goto n3
	}
	if cg == 0 {
		goto G
	}
	vn = 1
	app = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+16)))
	if app == 0 {
		goto n4
	}
	vo = vn
	vp = -2147483648
n5:
	apq = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+17)))
	if apq != 0 {
		goto n6
	}
	PH = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if PH < a6 {
		goto n7
	}
	PI = PH
n8:
	cY = vo
	cZ = vp
	c0 = vn
	c1 = PI
	c2 = bv
	c3 = aG
E:
	fu = cY
	fv = ny
	fw = cZ
	fx = c0
	fy = nz
	fz = c1
	fA = c2
	fB = vi | ((Po&2|ah)&Pp | fo)
	fC = c3
aj:
	PJ = u3 + 1
	if PJ != Ot {
		bu = fu
		u3 = PJ
		dS = fv
		a5 = fw
		cg = fx
		cW = fy
		a6 = fz
		bv = fA
		fo = fB
		aG = fC
		goto nQ
	}
	PK = fu
	PL = fv
	PM = fw
	nA = fx
	vq = fy
	PN = fz
	PO = fA
	PP = fC
	PQ = Ow & fB
n9:
	if u2&8192 != 0 {
		goto oa
	}
	PR = 0
	if PR <= vq {
		goto ob
	}
	PS = PR
oc:
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = PS
	PT = 0
	if PT < nA {
		goto od
	}
	PU = PT
oe:
	aps = int32(*(*uint8)(unsafe.Add(a, uint32(q)+72)))
	PV = 0
	if PV < vq {
		goto of
	}
	PW = PV
og:
	PX = PU
	PY = aps&-3 | PW
oh:
	*(*uint16)(unsafe.Add(a, uint32(q)+86)) = uint16(PP)
	*(*uint8)(unsafe.Add(a, uint32(q)+85)) = uint8(PO)
	*(*uint8)(unsafe.Add(a, uint32(q)+84)) = uint8(PK)
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = PN
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = PM
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = PQ
	apt = PY&254 | base.B2i32(PX != 0)
	*(*uint8)(unsafe.Add(a, uint32(q)+72)) = uint8(apt)
cN:
	if uint32(nq) < 262176 {
		t = cf
		nB = uW
		p = uX
		vr = uY
		vs = u1
		vt = uZ
		fD = u0
		goto cO
	}
	PZ = cf
	P0 = uW
	P1 = uX
	P2 = uY
	P3 = Os
	P4 = u1
	P5 = uZ
	P6 = u0
oi:
	Fn9443(m, P3)
	a = m.M
	apu = m.ExcPending
	if apu != 0 {
		goto a
	}
	t = PZ
	nB = P0
	p = P1
	vr = P2
	vs = P4
	vt = P5
	fD = P6
cO:
	m.G0 = vt
	m.G0 = vr + 16
	P7 = -1
	if vs == P7 {
		goto oj
	}
	P8 = 0
ok:
	if P8 == -1 {
		d0 = fD
		goto B
	}
	vu = *(*int32)(unsafe.Add(a, uint32(nB)+4))
	nC = 0
	nD = m.G0
	ai = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if ai == nC {
		jo = nC
		goto Q
	}
	nE = *(*int32)(unsafe.Add(a, uint32(t)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aj <= nE {
		jo = nC
		goto Q
	}
	vv = nE<<5 + ai + 8
	vw = nE
	vx = nE * 24
ol:
	P9 = *(*int32)(unsafe.Add(a, uint32(vv)))
	if P9 < 0 {
		goto cP
	}
	apw = *(*int32)(unsafe.Add(a, uint32(p)+44))
	apx = int32(*(*uint16)(unsafe.Add(a, uint32(apw+vx))))
	if apx&384 == 0 {
		goto cP
	}
	apy = Fn9334(m, t, p, P9, vw, vu)
	a = m.M
	if apy != 0 {
		goto om
	}
cP:
	Qa = vw + 1
	if aj != Qa {
		vv = vv + 32
		vw = Qa
		vx = vx + 24
		goto ol
	}
	m.G0 = nD
	wg = fD
	wh = 0
cQ:
	if wh == -1 {
		d0 = wg
		goto B
	}
	wi = 0
	arI = int32(*(*uint8)(unsafe.Add(a, uint32(nB)+19)))
	if arI&16 == wi {
		d0 = wi
		goto B
	}
	arJ = m.G0
	dZ = arJ - 32
	m.G0 = dZ
	arK = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if arK == 0 {
		goto cR
	}
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	arL = Fn27978(m, 9287800, 19, 1, ck)
	a = m.M
	arM = m.ExcPending
	if arM != 0 {
		goto a
	}
	wj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if wj != 0 {
		goto on
	}
	arR = Fn27978(m, 8676231, 6, 1, ck)
	a = m.M
	arS = m.ExcPending
	if arS != 0 {
		goto a
	}
cS:
	arT = Fn27978(m, 9349437, 2, 1, ck)
	a = m.M
	arU = m.ExcPending
	if arU != 0 {
		goto a
	}
	arV = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if arV <= 0 {
		goto cR
	}
	Ta = 0
	wl = Ta
	jp = Ta
oo:
	arW = Fn27978(m, 9300056, 4, 1, ck)
	a = m.M
	arX = m.ExcPending
	if arX != 0 {
		goto a
	}
	arY = *(*int32)(unsafe.Add(a, uint32(p)+40))
	arZ = *(*int32)(unsafe.Add(a, uint32(arY+jp)))
	Fn9370(m, t, p, wl, 8, arZ, 0)
	a = m.M
	ar0 = m.ExcPending
	if ar0 != 0 {
		goto a
	}
	ar1 = *(*int32)(unsafe.Add(a, uint32(p)+40))
	Tb = ar1 + jp
	ar2 = *(*int32)(unsafe.Add(a, uint32(Tb+4)))
	if 0 <= ar2 {
		goto op
	}
oq:
	asa = Fn27970(m, 10, ck)
	a = m.M
	asb = m.ExcPending
	if asb != 0 {
		goto a
	}
	Td = wl + 1
	asc = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if Td < asc {
		wl = Td
		jp = jp + 32
		goto oo
	}
cR:
	m.G0 = dZ + 32
	d0 = wi
	goto B
gY:
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = 0
	ad = cH
	cP = rT
	u = y
	tH = hj
	tI = lR
	tJ = hl
	tK = hk
	tL = lS
	tM = sc
	tN = se
	mh = rV
	goto aV
or:
	hS = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if hS == 0 {
		goto ak
	}
	if dG <= 0 {
		goto ak
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(l)+40))
	Ij = 0
	if dG != 1 {
		goto os
	}
	Io = Ij
ot:
	Ip = Ii + Io<<5
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+4))
	if Iq < 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Ip)+4)) = Iq - hS
ak:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = dG - hS
	if dG <= 0 {
		ad = b5
		cP = dx
		u = l
		tH = dy
		tI = dz
		tJ = dA
		tK = dB
		tL = dC
		tM = dD
		tN = dE
		mh = dF
		goto aV
	}
	eT = 0
ou:
	Ir = *(*int32)(unsafe.Add(a, uint32(l)+40))
	ax = eT << 5
	Is = Ir + ax
	afG = *(*int32)(unsafe.Add(a, uint32(Is)+4))
	if afG < 0 {
		goto al
	}
	It = *(*int32)(unsafe.Add(a, uint32(Is)+12))
	if 0 <= It {
		goto ov
	}
	IU = Ir
ow:
	IV = *(*int32)(unsafe.Add(a, uint32(IU+ax)+20))
	if IV == 0 {
		goto al
	}
	dH = IV
ox:
	IW = *(*int32)(unsafe.Add(a, uint32(l)+40))
	ags = *(*int32)(unsafe.Add(a, uint32(dH)+44))
	tG = IW + ags<<5
	agt = *(*int32)(unsafe.Add(a, uint32(tG)+4))
	agu = *(*int32)(unsafe.Add(a, uint32(IW+ax)+4))
	if agt != agu {
		goto oy
	}
oz:
	agx = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if agx < 0 {
		goto oA
	}
	agD = *(*int32)(unsafe.Add(a, uint32(dH)+56))
	I0 = agD
oB:
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)))
	if I1 != 0 {
		dH = I1
		goto ox
	}
al:
	I2 = eT + 1
	agE = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if I2 < agE {
		eT = I2
		goto ou
	}
	ad = b5
	cP = dx
	u = l
	tH = dy
	tI = dz
	tJ = dA
	tK = dB
	tL = dC
	tM = dD
	tN = dE
	mh = dF
	goto aV
N:
	Ih = hu + 1
	dG = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if Ih < dG {
		cL = b5
		eK = dx
		k = l
		eL = hF
		eM = dy
		du = hG
		hm = hH
		hn = hI
		ho = hJ
		eN = dz
		eO = dA
		eP = dB
		hp = hK
		hq = hL
		hr = hM
		hs = hN
		ht = hO
		dv = dC
		bS = dD
		lT = hP
		hu = Ih
		hv = hQ
		cM = dE
		hw = hR
		eQ = dF
		goto gZ
	}
	goto or
g0:
	b5 = cL
	dx = eK
	l = k
	hF = Hu
	dy = eM
	hG = du
	hH = hm
	hI = Ht
	hJ = ho
	dz = eN
	dA = eO
	dB = eP
	hK = hp
	hL = hq
	hM = hr
	hN = hs
	hO = ht
	dC = dv
	dD = bS
	hP = sg
	hQ = hv
	dE = cM
	hR = hw
	dF = eQ
	goto N
oC:
	b5 = cL
	dx = eK
	l = k
	hF = Ig
	dy = eM
	hG = du
	hH = l7
	hI = If
	hJ = l8
	dz = eN
	dA = eO
	dB = eP
	hK = l9
	hL = ma
	hM = mb
	hN = mc
	hO = md
	dC = dv
	dD = bS
	hP = to
	hQ = me
	dE = cM
	hR = bm
	dF = eQ
	goto N
oD:
	*(*int32)(unsafe.Add(a, uint32(Hv))) = hE
	*(*int64)(unsafe.Add(a, uint32(bS+hE*12))) = -4294967296
	afE = int32(*(*uint8)(unsafe.Add(a, uint32(tn)+28)))
	afF = afE | 2
	*(*uint8)(unsafe.Add(a, uint32(tn)+28)) = uint8(afF)
	to = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(to+Id)+4)) = cN
	Ie = 1
	If = cN + Ie
	Ig = dw + Ie
	if 0 <= dw {
		dw = Ig
		sh = l7
		cN = If
		si = l8
		sj = l9
		sk = ma
		sl = mb
		sm = mc
		sn = md
		so = to
		sp = me
		goto b7
	}
	goto oC
cT:
	Id = hE << 5
	tn = tm + Id
	afD = *(*int32)(unsafe.Add(a, uint32(tn)+4))
	if 0 <= afD {
		sq = hE
		lV = l7
		hx = l8
		aV = l9
		aW = ma
		at = mb
		hy = mc
		aX = md
		sr = tm
		hz = me
		goto g1
	}
	goto oD
s:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	hE = bp
	l7 = lV
	l8 = hx
	l9 = bZ
	ma = b0
	mb = lX
	mc = hy
	md = b1
	tm = b3
	me = b4
	goto cT
cU:
	te = hD + bn<<5
	afy = int32(*(*uint8)(unsafe.Add(a, uint32(te)+28)))
	if afy&2 != 0 {
		goto oE
	}
	*(*int32)(unsafe.Add(a, uint32(dv+bm<<2))) = bn
	tk = cN
	tl = bm + 1
oF:
	Ib = 1
	Ic = dw - Ib
	if Ib < dw {
		dw = Ic
		sh = s6
		cN = tk
		si = s7
		sj = s8
		sk = s9
		sl = ta
		sm = tb
		sn = tc
		so = hD
		sp = td
		bm = tl
		goto b7
	}
	b5 = cL
	dx = eK
	l = k
	hF = Ic
	dy = eM
	hG = du
	hH = s6
	hI = tk
	hJ = s7
	dz = eN
	dA = eO
	dB = eP
	hK = s8
	hL = s9
	hM = ta
	hN = tb
	hO = tc
	dC = dv
	dD = bS
	hP = hD
	hQ = td
	dE = cM
	hR = tl
	dF = eQ
	goto N
b9:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = -1
	afx = *(*int32)(unsafe.Add(a, uint32(k)+40))
	s6 = H1
	s7 = H2
	s8 = H3
	s9 = H4
	ta = H5
	tb = H6
	tc = H7
	hD = afx
	td = H8
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(z))) = H0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l4
	if l4 < 0 {
		s6 = l5
		s7 = sY
		s8 = sZ
		s9 = s0
		ta = s1
		tb = s2
		tc = s3
		hD = s4
		td = s5
		goto cU
	}
	hE = l4
	l7 = l5
	l8 = sY
	l9 = sZ
	ma = s0
	mb = s1
	mc = s2
	md = s3
	tm = s4
	me = s5
	goto cT
cW:
	hB = HU
	sW = HV
	sX = HW
	sV = hB
	HX = sW
	l3 = sX
cX:
	if sV == 0 {
		goto oG
	}
	hB = 0
	sX = HX + 60
	sV = hB
	l3 = sX
	goto cX
cY:
	hA = HM
	sM = HN
	sN = HO
	sL = hA
	eS = sM
	cO = sN
cZ:
	if sL == 0 {
		goto oH
	}
	afm = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if 0 <= afm {
		goto oI
	}
	sO = 0
	afn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	afo = *(*int32)(unsafe.Add(a, uint32(cO)+48))
	HR = *(*int32)(unsafe.Add(a, uint32(afn+afo*56)+20))
	if HR == sO {
		lZ = sO
		goto a1
	}
	afp = *(*int32)(unsafe.Add(a, uint32(cO)+64))
	lY = 0
	HS = HR
oJ:
	afq = *(*int32)(unsafe.Add(a, uint32(lY+afp)))
	if bn != afq {
		goto oK
	}
	afr = *(*int32)(unsafe.Add(a, uint32(cO)+56))
	afs = *(*int32)(unsafe.Add(a, uint32(afr+lY)))
	lZ = afs
a1:
	hA = 0
	sM = lZ
	sL = hA
	eS = sM
	goto cZ
oL:
	bT = aV
	bU = aW
	bV = at
	bW = aeP
	bX = aeQ
	bY = 5
	goto v
oM:
	bT = aV
	bU = aeN
	bV = at
	bW = aX
	bX = aeO
	bY = 1
	goto v
hb:
	ae3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	HU = 1
	HV = ae3
	sP = hx
	sQ = aV
	sR = aW
	sS = at
	HW = hy
	sT = aX
	sU = hz
	goto cW
ha:
	ae2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	HM = 1
	HN = lV
	HO = ae2
	sG = aV
	sH = aW
	sI = at
	sJ = aX
	sK = hz
	goto cY
g9:
	ae1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bT = aV
	bU = aW
	bV = at
	bW = aX
	bX = ae1
	bY = 8
	goto v
g8:
	aeZ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ae0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bT = aeZ
	bU = aW
	bV = at
	bW = aX
	bX = ae0
	bY = 7
	goto v
g7:
	aeX = *(*int32)(unsafe.Add(a, uint32(k)+36))
	aeY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bT = aeX
	bU = aW
	bV = at
	bW = aX
	bX = aeY
	bY = 6
	goto v
g5:
	aeV = *(*int32)(unsafe.Add(a, uint32(k)+36))
	aeW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bT = aV
	bU = aW
	bV = at
	bW = aeV
	bX = aeW
	bY = 4
	goto v
g4:
	aeU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bT = aV
	bU = aW
	bV = at
	bW = aX
	bX = aeU
	bY = 3
	goto v
g3:
	aeS = *(*int32)(unsafe.Add(a, uint32(k)+36))
	aeT = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bT = aV
	bU = aeS
	bV = at
	bW = aX
	bX = aeT
	bY = 2
	goto v
g6:
	aeP = *(*int32)(unsafe.Add(a, uint32(k)+36))
	aeQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	goto oL
g2:
	aeN = *(*int32)(unsafe.Add(a, uint32(k)+36))
	aeO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	goto oM
H:
	bo = 8
	goto p
c0:
	bo = 7
	goto p
c1:
	bo = 6
	au = sB
	goto p
c2:
	bo = 4
	aw = sw
	goto p
c3:
	bo = 3
	goto p
c4:
	bo = 2
	goto p
oN:
	afj = *(*int32)(unsafe.Add(a, uint32(k)+40))
	afk = *(*int32)(unsafe.Add(a, uint32(afj+bn<<5)+20))
	HM = 0
	HN = afk
	HO = hx
	sG = au
	sH = av
	sI = lX
	sJ = aw
	sK = eR
	goto cY
hj:
	sE = *(*int32)(unsafe.Add(a, uint32(au+D*36+56)))
	if sE < 0 {
		goto H
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	aff = int32(*(*uint8)(unsafe.Add(a, uint32(HJ+sE<<5)+28)))
	if aff&1 != 0 {
		goto H
	}
	bp = sE
	bZ = au
	b0 = av
	b1 = aw
	b2 = 8
	b3 = HJ
	b4 = D
	goto s
hi:
	sD = *(*int32)(unsafe.Add(a, uint32(au+D*36+52)))
	if sD < 0 {
		goto c0
	}
	HI = *(*int32)(unsafe.Add(a, uint32(k)+40))
	afe = int32(*(*uint8)(unsafe.Add(a, uint32(HI+sD<<5)+28)))
	if afe&1 != 0 {
		goto c0
	}
	bp = sD
	bZ = au
	b0 = av
	b1 = aw
	b2 = 7
	b3 = HI
	b4 = D
	goto s
oO:
	sA = D + 1
	afb = *(*int32)(unsafe.Add(a, uint32(cL)+64))
	if uint32(afb) <= uint32(sA) {
		goto H
	}
	afc = int32(*(*uint8)(unsafe.Add(a, uint32(HC+sA*28)+24)))
	if afc != 137 {
		goto H
	}
	sB = *(*int32)(unsafe.Add(a, uint32(k)+36))
	sC = *(*int32)(unsafe.Add(a, uint32(sB+sA*36)+12))
	if sC < 0 {
		goto c1
	}
	HH = *(*int32)(unsafe.Add(a, uint32(k)+40))
	afd = int32(*(*uint8)(unsafe.Add(a, uint32(HH+sC<<5)+28)))
	if afd&1 != 0 {
		goto c1
	}
	bp = sC
	bZ = sB
	b0 = av
	b1 = aw
	b2 = 6
	b3 = HH
	b4 = D
	goto s
hh:
	sz = *(*int32)(unsafe.Add(a, uint32(aw+D*36-16)))
	if sz < 0 {
		goto H
	}
	HG = *(*int32)(unsafe.Add(a, uint32(k)+40))
	afa = int32(*(*uint8)(unsafe.Add(a, uint32(HG+sz<<5)+28)))
	if afa&1 != 0 {
		goto H
	}
	bp = sz
	bZ = au
	b0 = av
	b1 = aw
	b2 = 8
	b3 = HG
	b4 = D
	goto s
hg:
	sy = *(*int32)(unsafe.Add(a, uint32(aw+D*36-20)))
	if 0 <= sy {
		goto oP
	}
oQ:
	bo = 5
	goto p
hf:
	HC = *(*int32)(unsafe.Add(a, uint32(cL)+68))
	ae7 = int32(*(*uint8)(unsafe.Add(a, uint32(HC+D*28)+24)))
	if ae7 != 137 {
		goto oO
	}
	sw = *(*int32)(unsafe.Add(a, uint32(k)+36))
	sx = *(*int32)(unsafe.Add(a, uint32(sw+D*36-24)))
	if sx < 0 {
		goto c2
	}
	HD = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ae8 = int32(*(*uint8)(unsafe.Add(a, uint32(HD+sx<<5)+28)))
	if ae8&1 != 0 {
		goto c2
	}
	bp = sx
	bZ = au
	b0 = av
	b1 = sw
	b2 = 4
	b3 = HD
	b4 = D
	goto s
he:
	sv = *(*int32)(unsafe.Add(a, uint32(av+D*36)+20))
	if sv < 0 {
		goto c3
	}
	HB = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ae6 = int32(*(*uint8)(unsafe.Add(a, uint32(HB+sv<<5)+28)))
	if ae6&1 != 0 {
		goto c3
	}
	bp = sv
	bZ = au
	b0 = av
	b1 = aw
	b2 = 3
	b3 = HB
	b4 = D
	goto s
hd:
	su = *(*int32)(unsafe.Add(a, uint32(av+D*36)+16))
	if su < 0 {
		goto c4
	}
	HA = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ae5 = int32(*(*uint8)(unsafe.Add(a, uint32(HA+su<<5)+28)))
	if ae5&1 != 0 {
		goto c4
	}
	bp = su
	bZ = au
	b0 = av
	b1 = aw
	b2 = 2
	b3 = HA
	b4 = D
	goto s
hc:
	eR = *(*int32)(unsafe.Add(a, uint32(lX)))
	if eR < 0 {
		goto oN
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = eR
	ss = *(*int32)(unsafe.Add(a, uint32(k)+36))
	st = *(*int32)(unsafe.Add(a, uint32(ss+eR*36)+12))
	if 0 <= st {
		goto oR
	}
oS:
	bo = 1
	av = ss
	D = eR
	goto p
oR:
	Hy = 1
	Hz = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ae4 = int32(*(*uint8)(unsafe.Add(a, uint32(Hz+st<<5)+28)))
	if ae4&Hy == 0 {
		bp = st
		bZ = au
		b0 = ss
		b1 = aw
		b2 = Hy
		b3 = Hz
		b4 = eR
		goto s
	}
	goto oS
oP:
	HE = 5
	HF = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ae9 = int32(*(*uint8)(unsafe.Add(a, uint32(HF+sy<<(uint(HE)%32))+28)))
	if ae9&1 == 0 {
		bp = sy
		bZ = au
		b0 = av
		b1 = aw
		b2 = HE
		b3 = HF
		b4 = D
		goto s
	}
	goto oQ
hk:
	afi = *(*int32)(unsafe.Add(a, uint32(sF)+4))
	if afi == bn {
		goto oT
	}
	HK = 32
oU:
	HL = HK
	goto hl
oT:
	HK = 28
	goto oU
oV:
	hA = 1
	sN = eS
	sL = hA
	cO = sN
	goto cZ
oI:
	afu = *(*int32)(unsafe.Add(a, uint32(cO)+56))
	afv = *(*int32)(unsafe.Add(a, uint32(afu)))
	lZ = afv
	goto a1
oW:
	l4 = HQ
	l5 = eS
	sY = cO
	sZ = sG
	s0 = sH
	s1 = sI
	s2 = hy
	s3 = sJ
	H0 = 9
	s4 = HP
	s5 = sK
	goto cV
oX:
	aft = *(*int32)(unsafe.Add(a, uint32(k)+40))
	HU = 0
	HV = eS
	sP = cO
	sQ = sG
	sR = sH
	sS = sI
	HW = aft + bn<<5 + 24
	sT = sJ
	sU = sK
	goto cW
oH:
	if eS == 0 {
		goto oX
	}
	HP = *(*int32)(unsafe.Add(a, uint32(k)+40))
	HQ = *(*int32)(unsafe.Add(a, uint32(eS)+44))
	afl = int32(*(*uint8)(unsafe.Add(a, uint32(HP+HQ<<5)+28)))
	if afl&1 == 0 {
		goto oW
	}
	goto oV
oK:
	HT = HS - 1
	if HT != 0 {
		lY = lY + 4
		HS = HT
		goto oJ
	}
	lZ = sO
	goto a1
oY:
	hB = 1
	sW = hC
	sV = hB
	HX = sW
	goto cX
oZ:
	*(*int32)(unsafe.Add(a, uint32(z))) = 11
	H1 = hC
	H2 = sP
	H3 = sQ
	H4 = sR
	H5 = sS
	H6 = l3
	H7 = sT
	H8 = sU
	goto b9
oG:
	hC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hC == 0 {
		goto oZ
	}
	HY = *(*int32)(unsafe.Add(a, uint32(k)+40))
	HZ = *(*int32)(unsafe.Add(a, uint32(hC)+44))
	afw = int32(*(*uint8)(unsafe.Add(a, uint32(HY+HZ<<5)+28)))
	if afw&1 != 0 {
		goto oY
	}
	l4 = HZ
	l5 = hC
	sY = sP
	sZ = sQ
	s0 = sR
	s1 = sS
	s2 = l3
	s3 = sT
	H0 = 10
	s4 = HY
	s5 = sU
	goto cV
oE:
	afz = *(*int32)(unsafe.Add(a, uint32(k)+28))
	tf = afz - 1
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = tf
	if bm <= 0 {
		goto o0
	}
	tg = du + bm<<2
	l6 = 0
o1:
	afA = *(*int32)(unsafe.Add(a, uint32(tg)))
	H9 = hD + afA<<5
	afB = *(*int32)(unsafe.Add(a, uint32(H9)+4))
	afC = *(*int32)(unsafe.Add(a, uint32(te)+4))
	if afB < afC {
		goto o2
	}
	*(*int32)(unsafe.Add(a, uint32(H9)+4)) = tf
	th = 1
	Ia = l6 - th
	if th < bm+Ia+th {
		tg = tg - 4
		l6 = Ia
		goto o1
	}
	ti = cN - bm
	tj = 0
c5:
	*(*int32)(unsafe.Add(a, uint32(te)+4)) = tf
	tk = ti - 1
	tl = tj
	goto oF
o0:
	ti = cN
	tj = bm
	goto c5
o2:
	ti = l6 + cN
	tj = l6 + bm
	goto c5
os:
	hT = Ii + 36
	Ik = Ij
o3:
	Il = hT - 32
	Im = *(*int32)(unsafe.Add(a, uint32(Il)))
	if 0 <= Im {
		goto o4
	}
o5:
	In = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 0 <= In {
		goto o6
	}
o7:
	tp = Ik + 2
	if dG&2147483646 != tp {
		hT = hT - -64
		Ik = tp
		goto o3
	}
	if dG&1 == 0 {
		goto ak
	}
	Io = tp
	goto ot
o4:
	*(*int32)(unsafe.Add(a, uint32(Il))) = Im - hS
	goto o5
o6:
	*(*int32)(unsafe.Add(a, uint32(hT))) = In - hS
	goto o7
ov:
	afH = *(*int32)(unsafe.Add(a, uint32(l)+36))
	mf = afH
	hU = It
o8:
	hV = hU * 36
	Iu = *(*int32)(unsafe.Add(a, uint32(mf+hV)+12))
	if Iu < 0 {
		hW = mf
		goto c6
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(l)+40))
	tq = Iv + Iu<<5
	afI = *(*int32)(unsafe.Add(a, uint32(tq)+4))
	afJ = *(*int32)(unsafe.Add(a, uint32(Iv+ax)+4))
	if afI == afJ {
		hW = mf
		goto c6
	}
	afK = int32(*(*uint8)(unsafe.Add(a, uint32(tq)+28)))
	afL = afK | 2
	*(*uint8)(unsafe.Add(a, uint32(tq)+28)) = uint8(afL)
	afM = *(*int32)(unsafe.Add(a, uint32(l)+36))
	hW = afM
c6:
	Iw = *(*int32)(unsafe.Add(a, uint32(hW+hV)+16))
	if Iw < 0 {
		ts = hW
		goto c7
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(l)+40))
	tr = Ix + Iw<<5
	afN = *(*int32)(unsafe.Add(a, uint32(tr)+4))
	afO = *(*int32)(unsafe.Add(a, uint32(Ix+ax)+4))
	if afN == afO {
		ts = hW
		goto c7
	}
	afP = int32(*(*uint8)(unsafe.Add(a, uint32(tr)+28)))
	afQ = afP | 2
	*(*uint8)(unsafe.Add(a, uint32(tr)+28)) = uint8(afQ)
	afR = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ts = afR
c7:
	Iy = *(*int32)(unsafe.Add(a, uint32(ts+hV)+20))
	if Iy < 0 {
		goto c8
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(l)+40))
	tt = Iz + Iy<<5
	afS = *(*int32)(unsafe.Add(a, uint32(tt)+4))
	afT = *(*int32)(unsafe.Add(a, uint32(Iz+ax)+4))
	if afS == afT {
		goto c8
	}
	afU = int32(*(*uint8)(unsafe.Add(a, uint32(tt)+28)))
	afV = afU | 2
	*(*uint8)(unsafe.Add(a, uint32(tt)+28)) = uint8(afV)
c8:
	IA = *(*int32)(unsafe.Add(a, uint32(b5)+68))
	afW = int32(*(*uint8)(unsafe.Add(a, uint32(IA+hU*28)+24)))
	if afW == 137 {
		goto o9
	}
	ty = hU + 1
	af9 = *(*int32)(unsafe.Add(a, uint32(b5)+64))
	if uint32(af9) <= uint32(ty) {
		goto I
	}
	aga = int32(*(*uint8)(unsafe.Add(a, uint32(IA+ty*28)+24)))
	if aga != 137 {
		goto I
	}
	tz = *(*int32)(unsafe.Add(a, uint32(l)+36))
	tA = ty * 36
	IJ = *(*int32)(unsafe.Add(a, uint32(tz+tA)+12))
	if IJ < 0 {
		hY = tz
		goto c9
	}
	IK = *(*int32)(unsafe.Add(a, uint32(l)+40))
	tB = IK + IJ<<5
	agb = *(*int32)(unsafe.Add(a, uint32(tB)+4))
	agc = *(*int32)(unsafe.Add(a, uint32(IK+ax)+4))
	if agb == agc {
		hY = tz
		goto c9
	}
	agd = int32(*(*uint8)(unsafe.Add(a, uint32(tB)+28)))
	age = agd | 2
	*(*uint8)(unsafe.Add(a, uint32(tB)+28)) = uint8(age)
	agf = *(*int32)(unsafe.Add(a, uint32(l)+36))
	hY = agf
c9:
	IL = *(*int32)(unsafe.Add(a, uint32(hY+tA)+16))
	if IL < 0 {
		tD = hY
		goto da
	}
	IM = *(*int32)(unsafe.Add(a, uint32(l)+40))
	tC = IM + IL<<5
	agg = *(*int32)(unsafe.Add(a, uint32(tC)+4))
	agh = *(*int32)(unsafe.Add(a, uint32(IM+ax)+4))
	if agg == agh {
		tD = hY
		goto da
	}
	agi = int32(*(*uint8)(unsafe.Add(a, uint32(tC)+28)))
	agj = agi | 2
	*(*uint8)(unsafe.Add(a, uint32(tC)+28)) = uint8(agj)
	agk = *(*int32)(unsafe.Add(a, uint32(l)+36))
	tD = agk
da:
	IN = *(*int32)(unsafe.Add(a, uint32(tD+tA)+20))
	if IN < 0 {
		goto I
	}
	IO = *(*int32)(unsafe.Add(a, uint32(l)+40))
	IP = IO + IN<<5
	agl = *(*int32)(unsafe.Add(a, uint32(IP)+4))
	agm = *(*int32)(unsafe.Add(a, uint32(IO+ax)+4))
	if agl == agm {
		goto I
	}
	tE = IP
pa:
	agn = int32(*(*uint8)(unsafe.Add(a, uint32(tE)+28)))
	ago = agn | 2
	*(*uint8)(unsafe.Add(a, uint32(tE)+28)) = uint8(ago)
I:
	IQ = *(*int32)(unsafe.Add(a, uint32(l)+36))
	tF = IQ + hV
	agp = *(*int32)(unsafe.Add(a, uint32(tF)))
	if eT != agp {
		goto pb
	}
	IS = 24
pc:
	IT = *(*int32)(unsafe.Add(a, uint32(IS+tF)))
	if 0 <= IT {
		mf = IQ
		hU = IT
		goto o8
	}
	agr = *(*int32)(unsafe.Add(a, uint32(l)+40))
	IU = agr
	goto ow
o9:
	tu = *(*int32)(unsafe.Add(a, uint32(l)+36))
	IB = *(*int32)(unsafe.Add(a, uint32(hV+tu-24)))
	if IB < 0 {
		hX = tu
		goto db
	}
	IC = *(*int32)(unsafe.Add(a, uint32(l)+40))
	tv = IC + IB<<5
	afX = *(*int32)(unsafe.Add(a, uint32(tv)+4))
	afY = *(*int32)(unsafe.Add(a, uint32(IC+ax)+4))
	if afX == afY {
		hX = tu
		goto db
	}
	afZ = int32(*(*uint8)(unsafe.Add(a, uint32(tv)+28)))
	af0 = afZ | 2
	*(*uint8)(unsafe.Add(a, uint32(tv)+28)) = uint8(af0)
	af1 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	hX = af1
db:
	ID = (hU - 1) * 36
	IE = *(*int32)(unsafe.Add(a, uint32(hX+ID)+16))
	if IE < 0 {
		tx = hX
		goto dc
	}
	IF = *(*int32)(unsafe.Add(a, uint32(l)+40))
	tw = IF + IE<<5
	af2 = *(*int32)(unsafe.Add(a, uint32(tw)+4))
	af3 = *(*int32)(unsafe.Add(a, uint32(IF+ax)+4))
	if af2 == af3 {
		tx = hX
		goto dc
	}
	af4 = int32(*(*uint8)(unsafe.Add(a, uint32(tw)+28)))
	af5 = af4 | 2
	*(*uint8)(unsafe.Add(a, uint32(tw)+28)) = uint8(af5)
	af6 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	tx = af6
dc:
	IG = *(*int32)(unsafe.Add(a, uint32(tx+ID)+20))
	if IG < 0 {
		goto I
	}
	IH = *(*int32)(unsafe.Add(a, uint32(l)+40))
	II = IH + IG<<5
	af7 = *(*int32)(unsafe.Add(a, uint32(II)+4))
	af8 = *(*int32)(unsafe.Add(a, uint32(IH+ax)+4))
	if af7 != af8 {
		tE = II
		goto pa
	}
	goto I
pb:
	agq = *(*int32)(unsafe.Add(a, uint32(tF)+4))
	if agq == eT {
		goto pd
	}
	IR = 32
pe:
	IS = IR
	goto pc
pd:
	IR = 28
	goto pe
oy:
	agv = int32(*(*uint8)(unsafe.Add(a, uint32(tG)+28)))
	agw = agv | 2
	*(*uint8)(unsafe.Add(a, uint32(tG)+28)) = uint8(agw)
	goto oz
oA:
	agy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	agz = *(*int32)(unsafe.Add(a, uint32(dH)+48))
	IX = *(*int32)(unsafe.Add(a, uint32(agy+agz*56)+20))
	if IX == 0 {
		goto al
	}
	agA = *(*int32)(unsafe.Add(a, uint32(dH)+64))
	mg = 0
	IY = IX
pf:
	agB = *(*int32)(unsafe.Add(a, uint32(mg+agA)))
	if eT == agB {
		agC = *(*int32)(unsafe.Add(a, uint32(dH)+56))
		I0 = agC + mg
		goto oB
	}
	IZ = IY - 1
	if IZ != 0 {
		mg = mg + 4
		IY = IZ
		goto pf
	}
	goto al
m6:
	Fn9443(m, tL)
	a = m.M
	agF = m.ExcPending
	if agF != 0 {
		goto a
	}
	goto m7
m8:
	Fn9443(m, tN)
	a = m.M
	agG = m.ExcPending
	if agG != 0 {
		goto a
	}
	goto m9
na:
	Fn9443(m, tM)
	a = m.M
	agH = m.ExcPending
	if agH != 0 {
		goto a
	}
	goto nb
pg:
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = tO
	*(*int32)(unsafe.Add(a, uint32(eU))) = 24
	Fn11874(m, 1, 9229884, eU)
	a = m.M
	apv = m.ExcPending
	if apv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
nc:
	tO = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if 178956971 <= uint32(tO) {
		goto pg
	}
	eV = tO * 24
	hZ = *(*int32)(unsafe.Add(a, uint32(cP)))
	I6 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	tP = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if uint32(eV) <= uint32(I6-tP) {
		goto ph
	}
	I7 = eV + 16
	I8 = I6 - hZ
	if uint32(I8) < uint32(I7) {
		goto pi
	}
	tQ = I8
pj:
	eW = Fn9490(m, tQ)
	a = m.M
	agJ = m.ExcPending
	if agJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eW)+8)) = hZ
	*(*int32)(unsafe.Add(a, uint32(cP))) = eW
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = tQ + eW
	I9 = eW + 16
	*(*int32)(unsafe.Add(a, uint32(eW))) = I9 + eV
	mi = I9
pk:
	if eV != 0 {
		goto pl
	}
pm:
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = mi
	mj = mi
	goto nd
ph:
	*(*int32)(unsafe.Add(a, uint32(hZ))) = tP + eV
	mi = tP
	goto pk
pi:
	tQ = I7
	goto pj
pl:
	base.MemoryFill(m, mi, int32(0), eV)
	goto pm
ne:
	if mk <= 0 {
		eX = mk
		goto aW
	}
	h0 = mj
	tR = 28
	Ja = 0
pn:
	Jb = h0 + 4
	agL = int32(*(*uint8)(unsafe.Add(a, uint32(Jb))))
	agM = agL & 254
	*(*uint8)(unsafe.Add(a, uint32(Jb))) = uint8(agM)
	*(*int32)(unsafe.Add(a, uint32(h0))) = 1
	agN = *(*int32)(unsafe.Add(a, uint32(u)+40))
	agO = int32(*(*uint8)(unsafe.Add(a, uint32(agN+tR))))
	Jc = int32(uint32(agO)>>2) & 3
	if Jc != 0 {
		goto po
	}
pp:
	Je = Ja + 1
	Jf = *(*int32)(unsafe.Add(a, uint32(ad)+60))
	if Je < Jf {
		h0 = h0 + 24
		tR = tR + 32
		Ja = Je
		goto pn
	}
	eX = Jf
	goto aW
po:
	if Jc == 2 {
		goto pq
	}
	Jd = -520093697
pr:
	*(*int32)(unsafe.Add(a, uint32(h0))) = Jd
	goto pp
pq:
	Jd = -1067384703
	goto pr
ng:
	mm = mj + eX*24
	Jk = eX
ps:
	Jl = mm + 4
	agS = int32(*(*uint8)(unsafe.Add(a, uint32(Jl))))
	agT = agS & 254
	*(*uint8)(unsafe.Add(a, uint32(Jl))) = uint8(agT)
	*(*int32)(unsafe.Add(a, uint32(mm))) = 0
	Jm = Jk + 1
	agU = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if Jm < agU {
		mm = mm + 24
		Jk = Jm
		goto ps
	}
	goto nh
ni:
	agW = Fn9490(m, mn)
	a = m.M
	agX = m.ExcPending
	if agX != 0 {
		goto a
	}
	bq = agW
	goto nj
nk:
	base.MemoryFill(m, bq, int32(0), mn)
	goto nl
nm:
	agY = *(*int32)(unsafe.Add(a, uint32(u)+40))
	tT = Jn
	eY = 0
	h2 = agY
pt:
	tU = *(*int32)(unsafe.Add(a, uint32(h2+8)))
	if 0 <= tU {
		goto pu
	}
pv:
	ag1 = *(*int32)(unsafe.Add(a, uint32(u)+44))
	ag2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag1+tT)+1)))
	if ag2&4 != 0 {
		goto k
	}
	ag3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+28))))
	if ag3&12 == 4 {
		goto k
	}
l:
	Ju = eY + 1
	if Jq != Ju {
		tT = tT + 24
		eY = Ju
		h2 = h2 + 32
		goto pt
	}
	goto nn
k:
	Jt = bq + int32(uint32(eY)>>3)&536870908
	ahh = *(*int32)(unsafe.Add(a, uint32(Jt)))
	*(*int32)(unsafe.Add(a, uint32(Jt))) = int32(int64(ahh) | int64(int32(1)<<(uint(eY)%32)))
	goto l
pw:
	ag4 = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	cQ = ag4 + tU*28
	ag5 = *(*int32)(unsafe.Add(a, uint32(u)+36))
	Jr = ag5 + tU*36
	ag6 = *(*int32)(unsafe.Add(a, uint32(Jr)+20))
	if ag6 == eY {
		goto px
	}
	ahb = *(*int32)(unsafe.Add(a, uint32(Jr)+12))
	if ahb == eY {
		goto py
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+24)))
	if tV == 30 {
		goto k
	}
	if tV == 126 {
		goto k
	}
	if tV != 182 {
		goto l
	}
	ahg = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+16)))
	if ahg&1 == 0 {
		goto l
	}
	goto k
pu:
	agZ = *(*int32)(unsafe.Add(a, uint32(h2)))
	ag0 = *(*int32)(unsafe.Add(a, uint32(ad)+60))
	if agZ < ag0 {
		goto pw
	}
	goto pv
px:
	ag7 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+24)))
	if 1 < uint32((ag7-63)&255) {
		goto l
	}
	ag8 = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	ag9 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	aha = int32(*(*uint8)(unsafe.Add(a, uint32(ag8+ag9*20-9))))
	if aha&6 != 0 {
		goto k
	}
	goto l
py:
	Js = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+24)))
	switch Js - 125 {
	case 0, 15, 43, 60, 78:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 41, 42, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77:
		goto l
	case 12:
		goto pz
	case 35:
		goto pA
	case 58:
		goto pB
	default:
	}
	switch Js - 30 {
	case 0, 36, 37:
		goto k
	default:
		goto l
	case 41, 42:
		goto pC
	}
pz:
	ahf = int32(*(*uint8)(unsafe.Add(a, uint32(cQ-4))))
	if ahf&254 == 32 {
		goto k
	}
	goto l
pA:
	ahe = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+5)))
	if ahe&16 != 0 {
		goto k
	}
	goto l
pB:
	ahd = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+16)))
	if ahd&1 != 0 {
		goto k
	}
	goto l
pC:
	ahc = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+16)))
	if ahc&1 != 0 {
		goto k
	}
	goto l
no:
	mo = 1
	h3 = Jn
dd:
	Jv = *(*int32)(unsafe.Add(a, uint32(bq+h3<<2)))
	if Jv == 0 {
		goto pD
	}
	Jw = mo
	aY = h3 << 5
	tW = Jv
pE:
	if tW&1 == 0 {
		mu = Jw
		goto de
	}
	Jx = bq + int32(uint32(aY)>>3)&536870908
	ahi = *(*int32)(unsafe.Add(a, uint32(Jx)))
	*(*int32)(unsafe.Add(a, uint32(Jx))) = ahi & base.I32_rotl(int32(-2), aY)
	h4 = *(*int32)(unsafe.Add(a, uint32(u)+44))
	Jy = h4 + aY*24
	ahj = *(*int32)(unsafe.Add(a, uint32(Jy)))
	*(*int32)(unsafe.Add(a, uint32(Jy))) = ahj | -520093698
	ahk = *(*int32)(unsafe.Add(a, uint32(u)+40))
	Jz = ahk + aY<<5
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)+20))
	if JA == 0 {
		goto a2
	}
	dI = JA
pF:
	tX = *(*int32)(unsafe.Add(a, uint32(dI)+44))
	ahl = int32(*(*uint8)(unsafe.Add(a, uint32(h4+tX*24)+1)))
	if ahl&4 == 0 {
		goto pG
	}
pH:
	ahn = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if ahn < 0 {
		goto pI
	}
	aht = *(*int32)(unsafe.Add(a, uint32(dI)+56))
	JF = aht
pJ:
	JG = *(*int32)(unsafe.Add(a, uint32(JF)))
	if JG != 0 {
		dI = JG
		goto pF
	}
a2:
	tY = 0
	JH = *(*int32)(unsafe.Add(a, uint32(Jz)+12))
	if JH < tY {
		mu = tY
		goto de
	}
	ahu = *(*int32)(unsafe.Add(a, uint32(u)+36))
	tZ = JH
pK:
	b6 = ahu + tZ*36
	ahv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if aY != ahv {
		goto pL
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b6)+24))
	mr = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if mr < 0 {
		dJ = mq
		goto a3
	}
	ahy = int32(*(*uint8)(unsafe.Add(a, uint32(h4+mr*24)+1)))
	if ahy&4 != 0 {
		dJ = mq
		goto a3
	}
	ahz = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	ahA = int32(*(*uint8)(unsafe.Add(a, uint32(ahz+tZ*28)+24)))
	if ahA == 153 {
		goto pM
	}
pN:
	JJ = bq + int32(uint32(mr)>>3)&536870908
	ahC = *(*int32)(unsafe.Add(a, uint32(JJ)))
	*(*int32)(unsafe.Add(a, uint32(JJ))) = int32(int64(ahC) | int64(int32(1)<<(uint(mr)%32)))
	dJ = mq
a3:
	ahD = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if ahD != aY {
		goto a4
	}
	ms = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	if ms < 0 {
		goto a4
	}
	ahE = int32(*(*uint8)(unsafe.Add(a, uint32(h4+ms*24)+1)))
	if ahE&4 != 0 {
		goto a4
	}
	JK = bq + int32(uint32(ms)>>3)&536870908
	ahF = *(*int32)(unsafe.Add(a, uint32(JK)))
	*(*int32)(unsafe.Add(a, uint32(JK))) = int32(int64(ahF) | int64(int32(1)<<(uint(ms)%32)))
a4:
	ahG = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if ahG != aY {
		eZ = dJ
		goto am
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	if mt < 0 {
		eZ = dJ
		goto am
	}
	ahH = int32(*(*uint8)(unsafe.Add(a, uint32(h4+mt*24)+1)))
	if ahH&4 != 0 {
		eZ = dJ
		goto am
	}
	JL = bq + int32(uint32(mt)>>3)&536870908
	ahI = *(*int32)(unsafe.Add(a, uint32(JL)))
	*(*int32)(unsafe.Add(a, uint32(JL))) = int32(int64(ahI) | int64(int32(1)<<(uint(mt)%32)))
	eZ = dJ
am:
	if 0 <= eZ {
		tZ = eZ
		goto pK
	}
	mu = tY
de:
	JM = 1
	JN = int32(uint32(tW) >> (uint(JM) % 32))
	if JN != 0 {
		Jw = mu
		aY = aY + JM
		tW = JN
		goto pE
	}
	t0 = mu
pO:
	mv = h3 + 1
	ahJ = base.B2i32(uint32(h1) <= uint32(mv))
	if uint32(h1) <= uint32(mv) {
		goto pP
	}
	t1 = mv
pQ:
	JO = t0 | ahJ
	if uint32(mv) < uint32(h1) {
		mo = JO
		h3 = t1
		goto dd
	}
	if t0&1 == 0 {
		mo = JO
		h3 = t1
		goto dd
	}
	goto np
pD:
	t0 = mo
	goto pO
pG:
	JB = bq + int32(uint32(tX)>>3)&536870908
	ahm = *(*int32)(unsafe.Add(a, uint32(JB)))
	*(*int32)(unsafe.Add(a, uint32(JB))) = int32(int64(ahm) | int64(int32(1)<<(uint(tX)%32)))
	goto pH
pI:
	aho = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ahp = *(*int32)(unsafe.Add(a, uint32(dI)+48))
	JC = *(*int32)(unsafe.Add(a, uint32(aho+ahp*56)+20))
	if JC == 0 {
		goto a2
	}
	ahq = *(*int32)(unsafe.Add(a, uint32(dI)+64))
	JD = JC
	mp = 0
pR:
	ahr = *(*int32)(unsafe.Add(a, uint32(mp+ahq)))
	if aY == ahr {
		ahs = *(*int32)(unsafe.Add(a, uint32(dI)+56))
		JF = ahs + mp
		goto pJ
	}
	JE = JD - 1
	if JE != 0 {
		JD = JE
		mp = mp + 4
		goto pR
	}
	goto a2
pL:
	ahw = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if ahw == aY {
		goto pS
	}
	JI = 32
pT:
	ahx = *(*int32)(unsafe.Add(a, uint32(b6+JI)))
	dJ = ahx
	goto a3
pS:
	JI = 28
	goto pT
pM:
	ahB = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if ahB != 0 {
		eZ = mq
		goto am
	}
	goto pN
pP:
	t1 = 0
	goto pQ
nq:
	Fn9443(m, bq)
	a = m.M
	ahK = m.ExcPending
	if ahK != 0 {
		goto a
	}
	goto nr
ns:
	ahN = Fn9490(m, h5)
	a = m.M
	ahO = m.ExcPending
	if ahO != 0 {
		goto a
	}
	mx = ahN
	goto nt
nu:
	base.MemoryFill(m, cR, int32(255), JX)
	goto nv
nw:
	mz = my
	mA = JZ
	h7 = JY + 36
pU:
	J0 = h7 - 32
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)))
	if 0 <= J1 {
		goto pV
	}
pW:
	J3 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 0 <= J3 {
		goto pX
	}
pY:
	t3 = mA + 2
	if h6&2147483646 != t3 {
		mz = mz + 8
		mA = t3
		h7 = h7 - -64
		goto pU
	}
	if h6&1 == 0 {
		goto aX
	}
	mB = t3
	goto nx
pV:
	J2 = 2
	ahP = *(*int32)(unsafe.Add(a, uint32(cR+J1<<(uint(J2)%32))))
	*(*int32)(unsafe.Add(a, uint32(mz))) = ahP
	ahQ = *(*int32)(unsafe.Add(a, uint32(J0)))
	*(*int32)(unsafe.Add(a, uint32(cR+ahQ<<(uint(J2)%32)))) = mA
	goto pW
pX:
	J4 = 2
	ahR = *(*int32)(unsafe.Add(a, uint32(cR+J3<<(uint(J4)%32))))
	*(*int32)(unsafe.Add(a, uint32(mz+4))) = ahR
	ahS = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(cR+ahS<<(uint(J4)%32)))) = mA + 1
	goto pY
ny:
	h8 = ad
	mC = cP
	aZ = u
	mD = I3
	e0 = my
	e1 = cR
	mE = I4
	mF = eU
	e2 = 0
	e3 = mx
	b7 = mw
	mG = JR
	mH = h5
	e4 = JS
	mI = mh
pZ:
	J7 = 2
	J8 = e1 + e2<<(uint(J7)%32)
	mJ = *(*int32)(unsafe.Add(a, uint32(J8)))
	ahV = *(*int32)(unsafe.Add(a, uint32(e0+mJ<<(uint(J7)%32))))
	if ahV < 0 {
		goto p0
	}
	if e4 != 0 {
		goto p1
	}
p2:
	ahZ = *(*int32)(unsafe.Add(a, uint32(aZ)+40))
	e5 = mJ
p3:
	ah0 = int32(*(*uint8)(unsafe.Add(a, uint32(ahZ+e5<<5)+28)))
	if ah0&2 == 0 {
		goto df
	}
	ah1 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	ah2 = int32(*(*uint8)(unsafe.Add(a, uint32(ah1+e5*24)+1)))
	if ah2&4 != 0 {
		goto df
	}
	Ka = e3 + int32(uint32(e5)>>3)&536870908
	ah3 = *(*int32)(unsafe.Add(a, uint32(Ka)))
	*(*int32)(unsafe.Add(a, uint32(Ka))) = int32(int64(ah3) | int64(int32(1)<<(uint(e5)%32)))
df:
	Kb = *(*int32)(unsafe.Add(a, uint32(e0+e5<<2)))
	if 0 <= Kb {
		e5 = Kb
		goto p3
	}
	ah4 = m.G0
	t6 = ah4 - 16
	m.G0 = t6
	ah5 = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	t7 = ah5 + 31
	mK = int32(uint32(t7) >> 5)
	Kc = mK << 3
	t8 = mK << 2
	if 131104 <= uint32(t7) {
		goto p4
	}
	Kd = t6 - (Kc+15)&2147483632
	m.G0 = Kd
	mL = Kd
p5:
	Ke = 0
	Kf = base.B2i32(t8 == Ke)
	if Kf == Ke {
		goto p6
	}
p7:
	Kg = 2
	J = h8
	Kh = mC
	b = aZ
	Ki = mD
	e6 = e0
	Kj = e1
	Kk = mE
	Kl = mF
	e = e2
	ao = mL
	g = e3
	ae = t6
	ay = mL + mK<<(uint(Kg)%32)
	v = b7
	t9 = J8
	af = mG
	ah8 = t8
	mM = mK
	Km = 0
	ah9 = t7
	Kn = mH
	aia = Kf
	aib = e1 + e2<<(uint(Kg)%32)
	Ko = e4
	Kp = mI
p8:
	Kq = *(*int32)(unsafe.Add(a, uint32(aib)))
	if 0 <= Kq {
		goto p9
	}
qa:
	if aia == 0 {
		goto qb
	}
qc:
	if mM != 0 {
		goto qd
	}
qe:
	Lc = Km + 1
	if Lc != 16 {
		Km = Lc
		goto p8
	}
	if 131104 <= uint32(ah9) {
		goto qf
	}
qg:
	m.G0 = ae + 16
	ajy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ajz = *(*int32)(unsafe.Add(a, uint32(t9)))
	ib = ajz
qh:
	ajA = int32(*(*uint8)(unsafe.Add(a, uint32(ajy+ib*24)+1)))
	if ajA&4 == 0 {
		goto qi
	}
qj:
	Le = *(*int32)(unsafe.Add(a, uint32(e6+ib<<2)))
	if 0 <= Le {
		ib = Le
		goto qh
	}
	if af == 0 {
		goto qk
	}
	mR = 1
	ic = 0
dg:
	Lf = *(*int32)(unsafe.Add(a, uint32(g+ic<<2)))
	if Lf == 0 {
		goto ql
	}
	Lg = mR
	br = ic << 5
	uh = Lf
qm:
	if uh&1 == 0 {
		dM = Lg
		goto R
	}
	Lh = g + int32(uint32(br)>>3)&536870908
	ajC = *(*int32)(unsafe.Add(a, uint32(Lh)))
	*(*int32)(unsafe.Add(a, uint32(Lh))) = ajC & base.I32_rotl(int32(-2), br)
	ajD = Fn9391(m, J, b, br, 0, v+20)
	a = m.M
	if ajD != 0 {
		goto qn
	}
qo:
	dM = 0
R:
	LL = 1
	LM = int32(uint32(uh) >> (uint(LL) % 32))
	if LM != 0 {
		Lg = dM
		br = br + LL
		uh = LM
		goto qm
	}
	un = dM
qp:
	mX = ic + 1
	akG = base.B2i32(uint32(af) <= uint32(mX))
	if uint32(af) <= uint32(mX) {
		goto qq
	}
	uo = mX
qr:
	LN = akG | un
	if uint32(mX) < uint32(af) {
		mR = LN
		ic = uo
		goto dg
	}
	if un&1 == 0 {
		mR = LN
		ic = uo
		goto dg
	}
qk:
	LX = *(*int32)(unsafe.Add(a, uint32(t9)))
	if 0 <= LX {
		goto qs
	}
qt:
	if af != 0 {
		goto qu
	}
qv:
	M2 = *(*int32)(unsafe.Add(a, uint32(t9)))
	if 0 <= M2 {
		goto qw
	}
qx:
	if af == 0 {
		iL = J
		iM = Kh
		fj = b
		iN = Ki
		nk = e6
		nl = Kj
		iO = Kk
		iP = Kl
		nm = e
		iQ = g
		iR = v
		nn = af
		iS = Kn
		no = Ko
		iT = Kp
		goto a5
	}
	nc = 1
	iC = 0
dh:
	M9 = *(*int32)(unsafe.Add(a, uint32(g+iC<<2)))
	if M9 == 0 {
		goto qy
	}
	Na = nc
	bt = iC << 5
	uD = M9
qz:
	if uD&1 == 0 {
		iK = Na
		goto a6
	}
	Nb = g + int32(uint32(bt)>>3)&536870908
	amV = *(*int32)(unsafe.Add(a, uint32(Nb)))
	*(*int32)(unsafe.Add(a, uint32(Nb))) = amV & base.I32_rotl(int32(-2), bt)
	fi = 0
	amW = m.G0
	V = amW - 16
	m.G0 = V
	amX = Fn9391(m, J, b, bt, 1, V+4)
	a = m.M
	if amX == fi {
		uG = fi
		goto di
	}
	amY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aD = amY + bt*24
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if Nc&1 == 0 {
		goto qA
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(V)+12)))
	if uE != 0 {
		goto a7
	}
	am0 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if am0 != 0 {
		goto a7
	}
	Nd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	am1 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if am1 <= Nd {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = Nd
a7:
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(V)+13)))
	if uF != 0 {
		goto a8
	}
	am2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+17)))
	if am2 != 0 {
		goto a8
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	am3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if Ne <= am3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = Ne
a8:
	if uE != 0 {
		goto qB
	}
qC:
	if uF != 0 {
		goto qD
	}
qE:
	am4 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	am5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if am4 != am5 {
		goto an
	}
	am6 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	am7 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if am6 != am7 {
		goto an
	}
	am8 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if am8 != uE {
		goto an
	}
	am9 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+17)))
	if am9 == uF {
		uG = fi
		goto di
	}
an:
	ana = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = ana
	ask = *(*int64)(unsafe.Add(a, uint32(V)+4))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = ask
	uG = 1
di:
	m.G0 = V + 16
	if uG == 0 {
		iK = fi
		goto a6
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uH = aE + bt<<5
	Nf = *(*int32)(unsafe.Add(a, uint32(uH)+12))
	if 0 <= Nf {
		goto qF
	}
qG:
	Nt = *(*int32)(unsafe.Add(a, uint32(uH)+20))
	if Nt == 0 {
		goto a9
	}
	dR = Nt
qH:
	ng = *(*int32)(unsafe.Add(a, uint32(dR)+44))
	anQ = *(*int32)(unsafe.Add(a, uint32(aE+ng<<5)+4))
	if anQ != e {
		goto dj
	}
	anR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anS = int32(*(*uint8)(unsafe.Add(a, uint32(anR+ng*24)+1)))
	if anS&4 != 0 {
		goto dj
	}
	Nu = g + int32(uint32(ng)>>3)&536870908
	anT = *(*int32)(unsafe.Add(a, uint32(Nu)))
	*(*int32)(unsafe.Add(a, uint32(Nu))) = int32(int64(anT) | int64(int32(1)<<(uint(ng)%32)))
dj:
	anU = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if anU < 0 {
		goto qI
	}
	an0 = *(*int32)(unsafe.Add(a, uint32(dR)+56))
	Ny = an0
qJ:
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	if Nz != 0 {
		dR = Nz
		goto qH
	}
a9:
	NA = *(*int32)(unsafe.Add(a, uint32(uH)+24))
	if NA == 0 {
		iK = fi
		goto a6
	}
	uL = NA
qK:
	ni = *(*int32)(unsafe.Add(a, uint32(uL)+44))
	an1 = *(*int32)(unsafe.Add(a, uint32(aE+ni<<5)+4))
	if an1 != e {
		goto dk
	}
	an2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	an3 = int32(*(*uint8)(unsafe.Add(a, uint32(an2+ni*24)+1)))
	if an3&4 != 0 {
		goto dk
	}
	NB = g + int32(uint32(ni)>>3)&536870908
	an4 = *(*int32)(unsafe.Add(a, uint32(NB)))
	*(*int32)(unsafe.Add(a, uint32(NB))) = int32(int64(an4) | int64(int32(1)<<(uint(ni)%32)))
dk:
	NC = *(*int32)(unsafe.Add(a, uint32(uL)+60))
	if NC != 0 {
		uL = NC
		goto qK
	}
	iK = fi
a6:
	ND = 1
	NE = int32(uint32(uD) >> (uint(ND) % 32))
	if NE != 0 {
		Na = iK
		bt = bt + ND
		uD = NE
		goto qz
	}
	uM = iK
qL:
	nj = iC + 1
	an5 = base.B2i32(uint32(af) <= uint32(nj))
	if uint32(af) <= uint32(nj) {
		goto qM
	}
	uN = nj
qN:
	NF = an5 | uM
	if uint32(nj) < uint32(af) {
		nc = NF
		iC = uN
		goto dh
	}
	if uM&1 == 0 {
		nc = NF
		iC = uN
		goto dh
	}
	iL = J
	iM = Kh
	fj = b
	iN = Ki
	nk = e6
	nl = Kj
	iO = Kk
	iP = Kl
	nm = e
	iQ = g
	iR = v
	nn = af
	iS = Kn
	no = Ko
	iT = Kp
a5:
	NG = nm + 1
	an6 = *(*int32)(unsafe.Add(a, uint32(fj)+28))
	if NG < an6 {
		h8 = iL
		mC = iM
		aZ = fj
		mD = iN
		e0 = nk
		e1 = nl
		mE = iO
		mF = iP
		e2 = NG
		e3 = iQ
		b7 = iR
		mG = nn
		mH = iS
		e4 = no
		mI = iT
		goto pZ
	}
	ap = iL
	iU = iM
	N = fj
	uO = iN
	np = iO
	iV = iP
	NH = iQ
	NI = iR
	NJ = iS
	iW = iT
	goto nz
dl:
	akJ = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	LW = akJ + t5
	akK = int32(*(*uint8)(unsafe.Add(a, uint32(LW)+4)))
	akL = akK | 1
	*(*uint8)(unsafe.Add(a, uint32(LW)+4)) = uint8(akL)
	akM = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	mY = akM + t5
	*(*uint8)(unsafe.Add(a, uint32(mY)+16)) = uint8(LT)
	*(*uint8)(unsafe.Add(a, uint32(mY)+17)) = uint8(LS)
	*(*int32)(unsafe.Add(a, uint32(mY)+12)) = LU
	*(*int32)(unsafe.Add(a, uint32(mY)+8)) = LV
	iL = h8
	iM = mC
	fj = aZ
	iN = mD
	nk = e0
	nl = e1
	iO = mE
	iP = mF
	nm = e2
	iQ = e3
	iR = b7
	nn = mG
	iS = mH
	no = e4
	iT = mI
	goto a5
qO:
	akH = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	LO = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+17)))
	if LO != 0 {
		goto qP
	}
	LP = akH
qQ:
	akI = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+16)))
	if LQ != 0 {
		goto qR
	}
	LR = akI
qS:
	LS = LO
	LT = LQ
	LU = LP
	LV = LR
	goto dl
p0:
	t5 = mJ * 24
	ahW = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	ahX = int32(*(*uint8)(unsafe.Add(a, uint32(t5+ahW)+1)))
	if ahX&4 != 0 {
		iL = h8
		iM = mC
		fj = aZ
		iN = mD
		nk = e0
		nl = e1
		iO = mE
		iP = mF
		nm = e2
		iQ = e3
		iR = b7
		nn = mG
		iS = mH
		no = e4
		iT = mI
		goto a5
	}
	J9 = 1
	ahY = Fn9391(m, h8, aZ, mJ, J9, b7+8)
	a = m.M
	if ahY != 0 {
		goto qO
	}
	LS = 1
	LT = J9
	LU = 2147483647
	LV = -2147483648
	goto dl
p1:
	base.MemoryFill(m, e3, int32(0), e4)
	goto p2
p4:
	ah6 = Fn9490(m, Kc)
	a = m.M
	ah7 = m.ExcPending
	if ah7 != 0 {
		goto a
	}
	mL = ah6
	goto p5
p6:
	base.MemoryFill(m, mL, int32(0), t8)
	goto p7
p9:
	aic = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e7 = Kq
qT:
	aid = int32(*(*uint8)(unsafe.Add(a, uint32(aic+e7<<5)+28)))
	if aid&2 == 0 {
		goto dm
	}
	aie = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aif = int32(*(*uint8)(unsafe.Add(a, uint32(aie+e7*24)+1)))
	if aif&4 != 0 {
		goto dm
	}
	Kr = ao + int32(uint32(e7)>>3)&536870908
	aig = *(*int32)(unsafe.Add(a, uint32(Kr)))
	*(*int32)(unsafe.Add(a, uint32(Kr))) = int32(int64(aig) | int64(int32(1)<<(uint(e7)%32)))
dm:
	Ks = *(*int32)(unsafe.Add(a, uint32(e6+e7<<2)))
	if 0 <= Ks {
		e7 = Ks
		goto qT
	}
	goto qa
qb:
	base.MemoryFill(m, ay, int32(0), ah8)
	goto qc
qd:
	mN = 1
	h9 = 0
dn:
	Kt = *(*int32)(unsafe.Add(a, uint32(ao+h9<<2)))
	if Kt == 0 {
		goto qU
	}
	Ku = mN
	a0 = h9 << 5
	ua = Kt
qV:
	if ua&1 == 0 {
		cT = Ku
		goto J
	}
	Kv = int32(uint32(a0)>>5) << 2
	Kw = ao + Kv
	aih = *(*int32)(unsafe.Add(a, uint32(Kw)))
	*(*int32)(unsafe.Add(a, uint32(Kw))) = aih & base.I32_rotl(int32(-2), a0)
	cS = 0
	aii = Fn9391(m, J, b, a0, cS, ae+4)
	a = m.M
	if aii == cS {
		cT = cS
		goto J
	}
	aij = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = aij + a0*24
	Kx = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if Kx&1 == 0 {
		goto qW
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+12)))
	if ub != 0 {
		goto ba
	}
	ail = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	if ail != 0 {
		goto ba
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aim = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aim <= Ky {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = Ky
ba:
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+13)))
	if uc != 0 {
		goto bb
	}
	ain = int32(*(*uint8)(unsafe.Add(a, uint32(az)+17)))
	if ain != 0 {
		goto bb
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aio = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if Kz <= aio {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = Kz
bb:
	if ub != 0 {
		goto qX
	}
qY:
	if uc != 0 {
		goto qZ
	}
q0:
	aip = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aiq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aip != aiq {
		goto ao
	}
	air = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ais = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if air != ais {
		goto ao
	}
	ait = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	if ait != ub {
		goto ao
	}
	aiu = int32(*(*uint8)(unsafe.Add(a, uint32(az)+17)))
	if aiu == uc {
		cT = cS
		goto J
	}
ao:
	aiv = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = aiv
	asg = *(*int64)(unsafe.Add(a, uint32(ae)+4))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = asg
	KA = Kv + ay
	aiw = *(*int32)(unsafe.Add(a, uint32(KA)))
	*(*int32)(unsafe.Add(a, uint32(KA))) = int32(int64(aiw) | int64(int32(1)<<(uint(a0)%32)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	KB = a1 + a0<<5
	KC = *(*int32)(unsafe.Add(a, uint32(KB)+12))
	if 0 <= KC {
		goto q1
	}
q2:
	K1 = *(*int32)(unsafe.Add(a, uint32(KB)+20))
	if K1 == 0 {
		cT = cS
		goto J
	}
	dK = K1
q3:
	ia = *(*int32)(unsafe.Add(a, uint32(dK)+44))
	ajk = *(*int32)(unsafe.Add(a, uint32(a1+ia<<5)+4))
	if ajk != e {
		goto bc
	}
	ajl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ajm = int32(*(*uint8)(unsafe.Add(a, uint32(ajl+ia*24)+1)))
	if ajm&4 != 0 {
		goto bc
	}
	K2 = int32(uint32(ia)>>5) << 2
	ajn = *(*int32)(unsafe.Add(a, uint32(ay+K2)))
	if int32(uint32(ajn)>>(uint(ia)%32))&1 != 0 {
		goto bc
	}
	K3 = K2 + ao
	ajo = *(*int32)(unsafe.Add(a, uint32(K3)))
	*(*int32)(unsafe.Add(a, uint32(K3))) = int32(int64(ajo) | int64(int32(1)<<(uint(ia)%32)))
bc:
	ajp = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if ajp < 0 {
		goto q4
	}
	ajv = *(*int32)(unsafe.Add(a, uint32(dK)+56))
	K7 = ajv
q5:
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)))
	if K8 != 0 {
		dK = K8
		goto q3
	}
	cT = cS
J:
	K9 = 1
	La = int32(uint32(ua) >> (uint(K9) % 32))
	if La != 0 {
		Ku = cT
		a0 = a0 + K9
		ua = La
		goto qV
	}
	uf = cT
q6:
	mQ = h9 + 1
	ajw = base.B2i32(uint32(mM) <= uint32(mQ))
	if uint32(mM) <= uint32(mQ) {
		goto q7
	}
	ug = mQ
q8:
	Lb = ajw | uf
	if uint32(mQ) < uint32(mM) {
		mN = Lb
		h9 = ug
		goto dn
	}
	if uf&1 == 0 {
		mN = Lb
		h9 = ug
		goto dn
	}
	goto qe
qU:
	uf = mN
	goto q6
qW:
	aik = Kx | 1
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(aik)
	goto ao
qX:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = -2147483648
	goto qY
qZ:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 2147483647
	goto q0
q1:
	KD = *(*int32)(unsafe.Add(a, uint32(J)+68))
	KE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mO = KC
q9:
	b8 = KE + mO*36
	e8 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if e8 < 0 {
		goto ap
	}
	aix = *(*int32)(unsafe.Add(a, uint32(a1+e8<<5)+4))
	if aix != e {
		goto ap
	}
	aiy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aiz = int32(*(*uint8)(unsafe.Add(a, uint32(aiy+e8*24)+1)))
	if aiz&4 != 0 {
		goto ap
	}
	KF = int32(uint32(e8)>>5) << 2
	aiA = *(*int32)(unsafe.Add(a, uint32(ay+KF)))
	if int32(uint32(aiA)>>(uint(e8)%32))&1 != 0 {
		goto ap
	}
	KG = KF + ao
	aiB = *(*int32)(unsafe.Add(a, uint32(KG)))
	*(*int32)(unsafe.Add(a, uint32(KG))) = int32(int64(aiB) | int64(int32(1)<<(uint(e8)%32)))
ap:
	e9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if e9 < 0 {
		goto aq
	}
	aiC = *(*int32)(unsafe.Add(a, uint32(a1+e9<<5)+4))
	if aiC != e {
		goto aq
	}
	aiD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aiE = int32(*(*uint8)(unsafe.Add(a, uint32(aiD+e9*24)+1)))
	if aiE&4 != 0 {
		goto aq
	}
	KH = int32(uint32(e9)>>5) << 2
	aiF = *(*int32)(unsafe.Add(a, uint32(ay+KH)))
	if int32(uint32(aiF)>>(uint(e9)%32))&1 != 0 {
		goto aq
	}
	KI = KH + ao
	aiG = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(KI))) = int32(int64(aiG) | int64(int32(1)<<(uint(e9)%32)))
aq:
	fa = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if fa < 0 {
		goto ar
	}
	aiH = *(*int32)(unsafe.Add(a, uint32(a1+fa<<5)+4))
	if aiH != e {
		goto ar
	}
	aiI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aiJ = int32(*(*uint8)(unsafe.Add(a, uint32(aiI+fa*24)+1)))
	if aiJ&4 != 0 {
		goto ar
	}
	KJ = int32(uint32(fa)>>5) << 2
	aiK = *(*int32)(unsafe.Add(a, uint32(ay+KJ)))
	if int32(uint32(aiK)>>(uint(fa)%32))&1 != 0 {
		goto ar
	}
	KK = KJ + ao
	aiL = *(*int32)(unsafe.Add(a, uint32(KK)))
	*(*int32)(unsafe.Add(a, uint32(KK))) = int32(int64(aiL) | int64(int32(1)<<(uint(fa)%32)))
ar:
	aiM = int32(*(*uint8)(unsafe.Add(a, uint32(KD+mO*28)+24)))
	if aiM == 137 {
		goto ra
	}
	ud = mO + 1
	ai1 = *(*int32)(unsafe.Add(a, uint32(J)+64))
	if uint32(ai1) <= uint32(ud) {
		goto n
	}
	ai2 = int32(*(*uint8)(unsafe.Add(a, uint32(KD+ud*28)+24)))
	if ai2 != 137 {
		goto n
	}
	ue = KE + ud*36
	fe = *(*int32)(unsafe.Add(a, uint32(ue)+12))
	if fe < 0 {
		goto as
	}
	ai3 = *(*int32)(unsafe.Add(a, uint32(a1+fe<<5)+4))
	if ai3 != e {
		goto as
	}
	ai4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ai5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai4+fe*24)+1)))
	if ai5&4 != 0 {
		goto as
	}
	KQ = int32(uint32(fe)>>5) << 2
	ai6 = *(*int32)(unsafe.Add(a, uint32(ay+KQ)))
	if int32(uint32(ai6)>>(uint(fe)%32))&1 != 0 {
		goto as
	}
	KR = KQ + ao
	ai7 = *(*int32)(unsafe.Add(a, uint32(KR)))
	*(*int32)(unsafe.Add(a, uint32(KR))) = int32(int64(ai7) | int64(int32(1)<<(uint(fe)%32)))
as:
	ff = *(*int32)(unsafe.Add(a, uint32(ue)+16))
	if ff < 0 {
		goto at
	}
	ai8 = *(*int32)(unsafe.Add(a, uint32(a1+ff<<5)+4))
	if ai8 != e {
		goto at
	}
	ai9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aja = int32(*(*uint8)(unsafe.Add(a, uint32(ai9+ff*24)+1)))
	if aja&4 != 0 {
		goto at
	}
	KS = int32(uint32(ff)>>5) << 2
	ajb = *(*int32)(unsafe.Add(a, uint32(ay+KS)))
	if int32(uint32(ajb)>>(uint(ff)%32))&1 != 0 {
		goto at
	}
	KT = KS + ao
	ajc = *(*int32)(unsafe.Add(a, uint32(KT)))
	*(*int32)(unsafe.Add(a, uint32(KT))) = int32(int64(ajc) | int64(int32(1)<<(uint(ff)%32)))
at:
	fg = *(*int32)(unsafe.Add(a, uint32(ue)+20))
	if fg < 0 {
		goto n
	}
	ajd = *(*int32)(unsafe.Add(a, uint32(a1+fg<<5)+4))
	if ajd != e {
		goto n
	}
	aje = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ajf = int32(*(*uint8)(unsafe.Add(a, uint32(aje+fg*24)+1)))
	if ajf&4 != 0 {
		goto n
	}
	KU = int32(uint32(fg) >> 5)
	ajg = *(*int32)(unsafe.Add(a, uint32(ay+KU<<2)))
	if int32(uint32(ajg)>>(uint(fg)%32))&1 != 0 {
		goto n
	}
	KV = KU
	KW = fg & 31
rb:
	KX = ao + KV<<2
	ajh = *(*int32)(unsafe.Add(a, uint32(KX)))
	*(*int32)(unsafe.Add(a, uint32(KX))) = int32(int64(ajh) | int64(int32(1)<<(uint(KW)%32)))
n:
	aji = *(*int32)(unsafe.Add(a, uint32(b8)))
	if a0 != aji {
		goto rc
	}
	KZ = 24
rd:
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ+b8)))
	if 0 <= K0 {
		mO = K0
		goto q9
	}
	goto q2
ra:
	fb = *(*int32)(unsafe.Add(a, uint32(b8-24)))
	if fb < 0 {
		goto au
	}
	aiN = *(*int32)(unsafe.Add(a, uint32(a1+fb<<5)+4))
	if aiN != e {
		goto au
	}
	aiO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aiP = int32(*(*uint8)(unsafe.Add(a, uint32(aiO+fb*24)+1)))
	if aiP&4 != 0 {
		goto au
	}
	KL = int32(uint32(fb)>>5) << 2
	aiQ = *(*int32)(unsafe.Add(a, uint32(ay+KL)))
	if int32(uint32(aiQ)>>(uint(fb)%32))&1 != 0 {
		goto au
	}
	KM = KL + ao
	aiR = *(*int32)(unsafe.Add(a, uint32(KM)))
	*(*int32)(unsafe.Add(a, uint32(KM))) = int32(int64(aiR) | int64(int32(1)<<(uint(fb)%32)))
au:
	fc = *(*int32)(unsafe.Add(a, uint32(b8-20)))
	if fc < 0 {
		goto av
	}
	aiS = *(*int32)(unsafe.Add(a, uint32(a1+fc<<5)+4))
	if aiS != e {
		goto av
	}
	aiT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aiU = int32(*(*uint8)(unsafe.Add(a, uint32(aiT+fc*24)+1)))
	if aiU&4 != 0 {
		goto av
	}
	KN = int32(uint32(fc)>>5) << 2
	aiV = *(*int32)(unsafe.Add(a, uint32(ay+KN)))
	if int32(uint32(aiV)>>(uint(fc)%32))&1 != 0 {
		goto av
	}
	KO = KN + ao
	aiW = *(*int32)(unsafe.Add(a, uint32(KO)))
	*(*int32)(unsafe.Add(a, uint32(KO))) = int32(int64(aiW) | int64(int32(1)<<(uint(fc)%32)))
av:
	fd = *(*int32)(unsafe.Add(a, uint32(b8-16)))
	if fd < 0 {
		goto n
	}
	aiX = *(*int32)(unsafe.Add(a, uint32(a1+fd<<5)+4))
	if aiX != e {
		goto n
	}
	aiY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aiZ = int32(*(*uint8)(unsafe.Add(a, uint32(aiY+fd*24)+1)))
	if aiZ&4 != 0 {
		goto n
	}
	KP = int32(uint32(fd) >> 5)
	ai0 = *(*int32)(unsafe.Add(a, uint32(ay+KP<<2)))
	if int32(uint32(ai0)>>(uint(fd)%32))&1 != 0 {
		goto n
	}
	KV = KP
	KW = fd & 31
	goto rb
rc:
	ajj = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if ajj == a0 {
		goto re
	}
	KY = 32
rf:
	KZ = KY
	goto rd
re:
	KY = 28
	goto rf
q4:
	ajq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ajr = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	K4 = *(*int32)(unsafe.Add(a, uint32(ajq+ajr*56)+20))
	if K4 == 0 {
		cT = cS
		goto J
	}
	ajs = *(*int32)(unsafe.Add(a, uint32(dK)+64))
	K5 = K4
	mP = 0
rg:
	ajt = *(*int32)(unsafe.Add(a, uint32(mP+ajs)))
	if ajt == a0 {
		goto rh
	}
	K6 = K5 - 1
	if K6 != 0 {
		K5 = K6
		mP = mP + 4
		goto rg
	}
	cT = cS
	goto J
rh:
	aju = *(*int32)(unsafe.Add(a, uint32(dK)+56))
	K7 = aju + mP
	goto q5
q7:
	ug = 0
	goto q8
qf:
	Fn9443(m, ao)
	a = m.M
	ajx = m.ExcPending
	if ajx != 0 {
		goto a
	}
	goto qg
qi:
	Ld = g + int32(uint32(ib)>>3)&536870908
	ajB = *(*int32)(unsafe.Add(a, uint32(Ld)))
	*(*int32)(unsafe.Add(a, uint32(Ld))) = int32(int64(ajB) | int64(int32(1)<<(uint(ib)%32)))
	goto qj
ql:
	un = mR
	goto qp
S:
	ajQ = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = ajQ
	ash = *(*int64)(unsafe.Add(a, uint32(v)+20))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = ash
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Lp = a2 + br<<5
	Lq = *(*int32)(unsafe.Add(a, uint32(Lp)+12))
	if 0 <= Lq {
		goto ri
	}
rj:
	il = 0
	LE = *(*int32)(unsafe.Add(a, uint32(Lp)+20))
	if LE == il {
		dM = il
		goto R
	}
	dL = LE
rk:
	mV = *(*int32)(unsafe.Add(a, uint32(dL)+44))
	akv = *(*int32)(unsafe.Add(a, uint32(a2+mV<<5)+4))
	if akv != e {
		goto do
	}
	akw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	akx = int32(*(*uint8)(unsafe.Add(a, uint32(akw+mV*24)+1)))
	if akx&4 != 0 {
		goto do
	}
	LF = g + int32(uint32(mV)>>3)&536870908
	aky = *(*int32)(unsafe.Add(a, uint32(LF)))
	*(*int32)(unsafe.Add(a, uint32(LF))) = int32(int64(aky) | int64(int32(1)<<(uint(mV)%32)))
do:
	akz = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if akz < 0 {
		goto rl
	}
	akF = *(*int32)(unsafe.Add(a, uint32(dL)+56))
	LJ = akF
rm:
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)))
	if LK != 0 {
		dL = LK
		goto rk
	}
	dM = il
	goto R
qn:
	ajE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aA = ajE + br*24
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if Li&1 == 0 {
		goto rn
	}
	ajG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if ajG != 0 {
		goto dp
	}
	ajH = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	if ajH != 0 {
		goto dp
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ajI = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Lj <= ajI {
		ui = Lj
		Ll = 0
		goto ro
	}
dp:
	Lk = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(Lk)
	ui = -2147483648
	Ll = Lk
ro:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ui
	ajJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+29)))
	if ajJ != 0 {
		goto dq
	}
	ajK = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+17)))
	if ajK != 0 {
		goto dq
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	ajL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if ajL <= Lm {
		uj = Lm
		Lo = 0
		goto rp
	}
dq:
	Ln = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+29)) = uint8(Ln)
	uj = 2147483647
	Lo = Ln
rp:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = uj
	ajM = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if ajM != ui {
		goto S
	}
	ajN = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if ajN != uj {
		goto S
	}
	ajO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	if ajO != Ll {
		goto S
	}
	ajP = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+17)))
	if ajP != Lo {
		goto S
	}
	goto qo
rn:
	ajF = Li | 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(ajF)
	goto S
ri:
	Lr = *(*int32)(unsafe.Add(a, uint32(J)+68))
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mS = Lq
rq:
	b9 = Ls + mS*36
	id = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	if id < 0 {
		goto bd
	}
	ajR = *(*int32)(unsafe.Add(a, uint32(a2+id<<5)+4))
	if ajR != e {
		goto bd
	}
	ajS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ajT = int32(*(*uint8)(unsafe.Add(a, uint32(ajS+id*24)+1)))
	if ajT&4 != 0 {
		goto bd
	}
	Lt = g + int32(uint32(id)>>3)&536870908
	ajU = *(*int32)(unsafe.Add(a, uint32(Lt)))
	*(*int32)(unsafe.Add(a, uint32(Lt))) = int32(int64(ajU) | int64(int32(1)<<(uint(id)%32)))
bd:
	ie = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	if ie < 0 {
		goto be
	}
	ajV = *(*int32)(unsafe.Add(a, uint32(a2+ie<<5)+4))
	if ajV != e {
		goto be
	}
	ajW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ajX = int32(*(*uint8)(unsafe.Add(a, uint32(ajW+ie*24)+1)))
	if ajX&4 != 0 {
		goto be
	}
	Lu = g + int32(uint32(ie)>>3)&536870908
	ajY = *(*int32)(unsafe.Add(a, uint32(Lu)))
	*(*int32)(unsafe.Add(a, uint32(Lu))) = int32(int64(ajY) | int64(int32(1)<<(uint(ie)%32)))
be:
	ig = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if ig < 0 {
		goto bf
	}
	ajZ = *(*int32)(unsafe.Add(a, uint32(a2+ig<<5)+4))
	if ajZ != e {
		goto bf
	}
	aj0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aj1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj0+ig*24)+1)))
	if aj1&4 != 0 {
		goto bf
	}
	Lv = g + int32(uint32(ig)>>3)&536870908
	aj2 = *(*int32)(unsafe.Add(a, uint32(Lv)))
	*(*int32)(unsafe.Add(a, uint32(Lv))) = int32(int64(aj2) | int64(int32(1)<<(uint(ig)%32)))
bf:
	aj3 = int32(*(*uint8)(unsafe.Add(a, uint32(Lr+mS*28)+24)))
	if aj3 == 137 {
		goto rr
	}
	uk = mS + 1
	akf = *(*int32)(unsafe.Add(a, uint32(J)+64))
	if uint32(akf) <= uint32(uk) {
		goto x
	}
	akg = int32(*(*uint8)(unsafe.Add(a, uint32(Lr+uk*28)+24)))
	if akg != 137 {
		goto x
	}
	ul = Ls + uk*36
	ij = *(*int32)(unsafe.Add(a, uint32(ul)+12))
	if ij < 0 {
		goto bg
	}
	akh = *(*int32)(unsafe.Add(a, uint32(a2+ij<<5)+4))
	if akh != e {
		goto bg
	}
	aki = *(*int32)(unsafe.Add(a, uint32(b)+44))
	akj = int32(*(*uint8)(unsafe.Add(a, uint32(aki+ij*24)+1)))
	if akj&4 != 0 {
		goto bg
	}
	Ly = g + int32(uint32(ij)>>3)&536870908
	akk = *(*int32)(unsafe.Add(a, uint32(Ly)))
	*(*int32)(unsafe.Add(a, uint32(Ly))) = int32(int64(akk) | int64(int32(1)<<(uint(ij)%32)))
bg:
	ik = *(*int32)(unsafe.Add(a, uint32(ul)+16))
	if ik < 0 {
		goto bh
	}
	akl = *(*int32)(unsafe.Add(a, uint32(a2+ik<<5)+4))
	if akl != e {
		goto bh
	}
	akm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	akn = int32(*(*uint8)(unsafe.Add(a, uint32(akm+ik*24)+1)))
	if akn&4 != 0 {
		goto bh
	}
	Lz = g + int32(uint32(ik)>>3)&536870908
	ako = *(*int32)(unsafe.Add(a, uint32(Lz)))
	*(*int32)(unsafe.Add(a, uint32(Lz))) = int32(int64(ako) | int64(int32(1)<<(uint(ik)%32)))
bh:
	mU = *(*int32)(unsafe.Add(a, uint32(ul)+20))
	if mU < 0 {
		goto x
	}
	akp = *(*int32)(unsafe.Add(a, uint32(a2+mU<<5)+4))
	if akp != e {
		goto x
	}
	akq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	akr = int32(*(*uint8)(unsafe.Add(a, uint32(akq+mU*24)+1)))
	if akr&4 != 0 {
		goto x
	}
	um = mU
rs:
	LA = g + int32(uint32(um)>>3)&536870908
	aks = *(*int32)(unsafe.Add(a, uint32(LA)))
	*(*int32)(unsafe.Add(a, uint32(LA))) = int32(int64(aks) | int64(int32(1)<<(uint(um)%32)))
x:
	akt = *(*int32)(unsafe.Add(a, uint32(b9)))
	if br != akt {
		goto rt
	}
	LC = 24
ru:
	LD = *(*int32)(unsafe.Add(a, uint32(LC+b9)))
	if 0 <= LD {
		mS = LD
		goto rq
	}
	goto rj
rr:
	ih = *(*int32)(unsafe.Add(a, uint32(b9-24)))
	if ih < 0 {
		goto bi
	}
	aj4 = *(*int32)(unsafe.Add(a, uint32(a2+ih<<5)+4))
	if aj4 != e {
		goto bi
	}
	aj5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aj6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj5+ih*24)+1)))
	if aj6&4 != 0 {
		goto bi
	}
	Lw = g + int32(uint32(ih)>>3)&536870908
	aj7 = *(*int32)(unsafe.Add(a, uint32(Lw)))
	*(*int32)(unsafe.Add(a, uint32(Lw))) = int32(int64(aj7) | int64(int32(1)<<(uint(ih)%32)))
bi:
	ii = *(*int32)(unsafe.Add(a, uint32(b9-20)))
	if ii < 0 {
		goto bj
	}
	aj8 = *(*int32)(unsafe.Add(a, uint32(a2+ii<<5)+4))
	if aj8 != e {
		goto bj
	}
	aj9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aka = int32(*(*uint8)(unsafe.Add(a, uint32(aj9+ii*24)+1)))
	if aka&4 != 0 {
		goto bj
	}
	Lx = g + int32(uint32(ii)>>3)&536870908
	akb = *(*int32)(unsafe.Add(a, uint32(Lx)))
	*(*int32)(unsafe.Add(a, uint32(Lx))) = int32(int64(akb) | int64(int32(1)<<(uint(ii)%32)))
bj:
	mT = *(*int32)(unsafe.Add(a, uint32(b9-16)))
	if mT < 0 {
		goto x
	}
	akc = *(*int32)(unsafe.Add(a, uint32(a2+mT<<5)+4))
	if akc != e {
		goto x
	}
	akd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ake = int32(*(*uint8)(unsafe.Add(a, uint32(akd+mT*24)+1)))
	if ake&4 == 0 {
		um = mT
		goto rs
	}
	goto x
rt:
	aku = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if aku == br {
		goto rv
	}
	LB = 32
rw:
	LC = LB
	goto ru
rv:
	LB = 28
	goto rw
rl:
	akA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	akB = *(*int32)(unsafe.Add(a, uint32(dL)+48))
	LG = *(*int32)(unsafe.Add(a, uint32(akA+akB*56)+20))
	if LG == 0 {
		dM = il
		goto R
	}
	akC = *(*int32)(unsafe.Add(a, uint32(dL)+64))
	LH = LG
	mW = 0
rx:
	akD = *(*int32)(unsafe.Add(a, uint32(mW+akC)))
	if akD == br {
		goto ry
	}
	LI = LH - 1
	if LI != 0 {
		LH = LI
		mW = mW + 4
		goto rx
	}
	dM = il
	goto R
ry:
	akE = *(*int32)(unsafe.Add(a, uint32(dL)+56))
	LJ = akE + mW
	goto rm
qq:
	uo = 0
	goto qr
qP:
	LP = 2147483647
	goto qQ
qR:
	LR = -2147483648
	goto qS
qs:
	akN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mZ = akN
	dN = LX
rz:
	LY = dN * 24
	up = mZ + LY
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(up)+4)))
	if LZ&1 != 0 {
		fh = mZ
		goto T
	}
	akO = int32(*(*uint8)(unsafe.Add(a, uint32(up)+1)))
	if akO&4 != 0 {
		fh = mZ
		goto T
	}
	akP = LZ | 1
	*(*uint8)(unsafe.Add(a, uint32(up)+4)) = uint8(akP)
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	L0 = T + LY
	*(*int64)(unsafe.Add(a, uint32(L0)+8)) = 9223372034707292160
	akQ = 257
	*(*uint16)(unsafe.Add(a, uint32(L0)+16)) = uint16(akQ)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L2 = a3 + dN<<5
	L4 = *(*int32)(unsafe.Add(a, uint32(L2)+12))
	if 0 <= L4 {
		goto rA
	}
rB:
	Ml = *(*int32)(unsafe.Add(a, uint32(L2)+20))
	if Ml == 0 {
		fh = T
		goto T
	}
	dO = Ml
rC:
	m3 = *(*int32)(unsafe.Add(a, uint32(dO)+44))
	alm = *(*int32)(unsafe.Add(a, uint32(a3+m3<<5)+4))
	if alm != e {
		goto dr
	}
	aln = int32(*(*uint8)(unsafe.Add(a, uint32(T+m3*24)+1)))
	if aln&4 != 0 {
		goto dr
	}
	Mm = g + int32(uint32(m3)>>3)&536870908
	alo = *(*int32)(unsafe.Add(a, uint32(Mm)))
	*(*int32)(unsafe.Add(a, uint32(Mm))) = int32(int64(alo) | int64(int32(1)<<(uint(m3)%32)))
dr:
	alp = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	if alp < 0 {
		goto rD
	}
	alv = *(*int32)(unsafe.Add(a, uint32(dO)+56))
	Mq = alv
rE:
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)))
	if Mr != 0 {
		dO = Mr
		goto rC
	}
	fh = T
T:
	Ms = *(*int32)(unsafe.Add(a, uint32(e6+dN<<2)))
	if 0 <= Ms {
		mZ = fh
		dN = Ms
		goto rz
	}
	goto qt
rA:
	L5 = *(*int32)(unsafe.Add(a, uint32(J)+68))
	L9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m0 = L4
rF:
	ca = L9 + m0*36
	im = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if im < 0 {
		goto bk
	}
	akR = *(*int32)(unsafe.Add(a, uint32(a3+im<<5)+4))
	if akR != e {
		goto bk
	}
	akS = int32(*(*uint8)(unsafe.Add(a, uint32(T+im*24)+1)))
	if akS&4 != 0 {
		goto bk
	}
	Ma = g + int32(uint32(im)>>3)&536870908
	akT = *(*int32)(unsafe.Add(a, uint32(Ma)))
	*(*int32)(unsafe.Add(a, uint32(Ma))) = int32(int64(akT) | int64(int32(1)<<(uint(im)%32)))
bk:
	in = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if in < 0 {
		goto bl
	}
	akU = *(*int32)(unsafe.Add(a, uint32(a3+in<<5)+4))
	if akU != e {
		goto bl
	}
	akV = int32(*(*uint8)(unsafe.Add(a, uint32(T+in*24)+1)))
	if akV&4 != 0 {
		goto bl
	}
	Mb = g + int32(uint32(in)>>3)&536870908
	akW = *(*int32)(unsafe.Add(a, uint32(Mb)))
	*(*int32)(unsafe.Add(a, uint32(Mb))) = int32(int64(akW) | int64(int32(1)<<(uint(in)%32)))
bl:
	io = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	if io < 0 {
		goto bm
	}
	akX = *(*int32)(unsafe.Add(a, uint32(a3+io<<5)+4))
	if akX != e {
		goto bm
	}
	akY = int32(*(*uint8)(unsafe.Add(a, uint32(T+io*24)+1)))
	if akY&4 != 0 {
		goto bm
	}
	Mc = g + int32(uint32(io)>>3)&536870908
	akZ = *(*int32)(unsafe.Add(a, uint32(Mc)))
	*(*int32)(unsafe.Add(a, uint32(Mc))) = int32(int64(akZ) | int64(int32(1)<<(uint(io)%32)))
bm:
	ak0 = int32(*(*uint8)(unsafe.Add(a, uint32(L5+m0*28)+24)))
	if ak0 == 137 {
		goto rG
	}
	uq = m0 + 1
	ak9 = *(*int32)(unsafe.Add(a, uint32(J)+64))
	if uint32(ak9) <= uint32(uq) {
		goto y
	}
	ala = int32(*(*uint8)(unsafe.Add(a, uint32(L5+uq*28)+24)))
	if ala != 137 {
		goto y
	}
	ur = L9 + uq*36
	ir = *(*int32)(unsafe.Add(a, uint32(ur)+12))
	if ir < 0 {
		goto bn
	}
	alb = *(*int32)(unsafe.Add(a, uint32(a3+ir<<5)+4))
	if alb != e {
		goto bn
	}
	alc = int32(*(*uint8)(unsafe.Add(a, uint32(T+ir*24)+1)))
	if alc&4 != 0 {
		goto bn
	}
	Mf = g + int32(uint32(ir)>>3)&536870908
	ald = *(*int32)(unsafe.Add(a, uint32(Mf)))
	*(*int32)(unsafe.Add(a, uint32(Mf))) = int32(int64(ald) | int64(int32(1)<<(uint(ir)%32)))
bn:
	is = *(*int32)(unsafe.Add(a, uint32(ur)+16))
	if is < 0 {
		goto bo
	}
	ale = *(*int32)(unsafe.Add(a, uint32(a3+is<<5)+4))
	if ale != e {
		goto bo
	}
	alf = int32(*(*uint8)(unsafe.Add(a, uint32(T+is*24)+1)))
	if alf&4 != 0 {
		goto bo
	}
	Mg = g + int32(uint32(is)>>3)&536870908
	alg = *(*int32)(unsafe.Add(a, uint32(Mg)))
	*(*int32)(unsafe.Add(a, uint32(Mg))) = int32(int64(alg) | int64(int32(1)<<(uint(is)%32)))
bo:
	m2 = *(*int32)(unsafe.Add(a, uint32(ur)+20))
	if m2 < 0 {
		goto y
	}
	alh = *(*int32)(unsafe.Add(a, uint32(a3+m2<<5)+4))
	if alh != e {
		goto y
	}
	ali = int32(*(*uint8)(unsafe.Add(a, uint32(T+m2*24)+1)))
	if ali&4 != 0 {
		goto y
	}
	us = m2
rH:
	Mh = g + int32(uint32(us)>>3)&536870908
	alj = *(*int32)(unsafe.Add(a, uint32(Mh)))
	*(*int32)(unsafe.Add(a, uint32(Mh))) = int32(int64(alj) | int64(int32(1)<<(uint(us)%32)))
y:
	alk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if dN != alk {
		goto rI
	}
	Mj = 24
rJ:
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj+ca)))
	if 0 <= Mk {
		m0 = Mk
		goto rF
	}
	goto rB
rG:
	ip = *(*int32)(unsafe.Add(a, uint32(ca-24)))
	if ip < 0 {
		goto bp
	}
	ak1 = *(*int32)(unsafe.Add(a, uint32(a3+ip<<5)+4))
	if ak1 != e {
		goto bp
	}
	ak2 = int32(*(*uint8)(unsafe.Add(a, uint32(T+ip*24)+1)))
	if ak2&4 != 0 {
		goto bp
	}
	Md = g + int32(uint32(ip)>>3)&536870908
	ak3 = *(*int32)(unsafe.Add(a, uint32(Md)))
	*(*int32)(unsafe.Add(a, uint32(Md))) = int32(int64(ak3) | int64(int32(1)<<(uint(ip)%32)))
bp:
	iq = *(*int32)(unsafe.Add(a, uint32(ca-20)))
	if iq < 0 {
		goto bq
	}
	ak4 = *(*int32)(unsafe.Add(a, uint32(a3+iq<<5)+4))
	if ak4 != e {
		goto bq
	}
	ak5 = int32(*(*uint8)(unsafe.Add(a, uint32(T+iq*24)+1)))
	if ak5&4 != 0 {
		goto bq
	}
	Me = g + int32(uint32(iq)>>3)&536870908
	ak6 = *(*int32)(unsafe.Add(a, uint32(Me)))
	*(*int32)(unsafe.Add(a, uint32(Me))) = int32(int64(ak6) | int64(int32(1)<<(uint(iq)%32)))
bq:
	m1 = *(*int32)(unsafe.Add(a, uint32(ca-16)))
	if m1 < 0 {
		goto y
	}
	ak7 = *(*int32)(unsafe.Add(a, uint32(a3+m1<<5)+4))
	if ak7 != e {
		goto y
	}
	ak8 = int32(*(*uint8)(unsafe.Add(a, uint32(T+m1*24)+1)))
	if ak8&4 == 0 {
		us = m1
		goto rH
	}
	goto y
rI:
	all = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if all == dN {
		goto rK
	}
	Mi = 32
rL:
	Mj = Mi
	goto rJ
rK:
	Mi = 28
	goto rL
rD:
	alq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	alr = *(*int32)(unsafe.Add(a, uint32(dO)+48))
	Mn = *(*int32)(unsafe.Add(a, uint32(alq+alr*56)+20))
	if Mn == 0 {
		fh = T
		goto T
	}
	als = *(*int32)(unsafe.Add(a, uint32(dO)+64))
	Mo = Mn
	m4 = 0
rM:
	alt = *(*int32)(unsafe.Add(a, uint32(m4+als)))
	if dN == alt {
		alu = *(*int32)(unsafe.Add(a, uint32(dO)+56))
		Mq = alu + m4
		goto rE
	}
	Mp = Mo - 1
	if Mp != 0 {
		Mo = Mp
		m4 = m4 + 4
		goto rM
	}
	fh = T
	goto T
qu:
	m5 = 1
	it = 0
ds:
	Mt = *(*int32)(unsafe.Add(a, uint32(g+it<<2)))
	if Mt == 0 {
		goto rN
	}
	Mu = m5
	bs = it << 5
	ut = Mt
rO:
	if ut&1 == 0 {
		dQ = Mu
		goto U
	}
	Mv = g + int32(uint32(bs)>>3)&536870908
	alw = *(*int32)(unsafe.Add(a, uint32(Mv)))
	*(*int32)(unsafe.Add(a, uint32(Mv))) = alw & base.I32_rotl(int32(-2), bs)
	alx = Fn9391(m, J, b, bs, 0, v+20)
	a = m.M
	if alx != 0 {
		goto rP
	}
rQ:
	dQ = 0
U:
	MZ = 1
	M0 = int32(uint32(ut) >> (uint(MZ) % 32))
	if M0 != 0 {
		Mu = dQ
		bs = bs + MZ
		ut = M0
		goto rO
	}
	uz = dQ
rR:
	nb = it + 1
	amA = base.B2i32(uint32(af) <= uint32(nb))
	if uint32(af) <= uint32(nb) {
		goto rS
	}
	uA = nb
rT:
	M1 = amA | uz
	if uint32(nb) < uint32(af) {
		m5 = M1
		it = uA
		goto ds
	}
	if uz&1 == 0 {
		m5 = M1
		it = uA
		goto ds
	}
	goto qv
rN:
	uz = m5
	goto rR
V:
	alK = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = alK
	asi = *(*int64)(unsafe.Add(a, uint32(v)+20))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = asi
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	MD = a4 + bs<<5
	ME = *(*int32)(unsafe.Add(a, uint32(MD)+12))
	if 0 <= ME {
		goto rU
	}
rV:
	iB = 0
	MS = *(*int32)(unsafe.Add(a, uint32(MD)+20))
	if MS == iB {
		dQ = iB
		goto U
	}
	dP = MS
rW:
	m9 = *(*int32)(unsafe.Add(a, uint32(dP)+44))
	amp = *(*int32)(unsafe.Add(a, uint32(a4+m9<<5)+4))
	if amp != e {
		goto dt
	}
	amq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	amr = int32(*(*uint8)(unsafe.Add(a, uint32(amq+m9*24)+1)))
	if amr&4 != 0 {
		goto dt
	}
	MT = g + int32(uint32(m9)>>3)&536870908
	ams = *(*int32)(unsafe.Add(a, uint32(MT)))
	*(*int32)(unsafe.Add(a, uint32(MT))) = int32(int64(ams) | int64(int32(1)<<(uint(m9)%32)))
dt:
	amt = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if amt < 0 {
		goto rX
	}
	amz = *(*int32)(unsafe.Add(a, uint32(dP)+56))
	MX = amz
rY:
	MY = *(*int32)(unsafe.Add(a, uint32(MX)))
	if MY != 0 {
		dP = MY
		goto rW
	}
	dQ = iB
	goto U
rP:
	aly = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aB = aly + bs*24
	Mw = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if Mw&1 == 0 {
		goto rZ
	}
	alA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if alA != 0 {
		goto du
	}
	alB = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if alB != 0 {
		goto du
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	alC = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Mx <= alC {
		uu = Mx
		Mz = 0
		goto r0
	}
du:
	My = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(My)
	uu = -2147483648
	Mz = My
r0:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = uu
	alD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+29)))
	if alD != 0 {
		goto dv
	}
	alE = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+17)))
	if alE != 0 {
		goto dv
	}
	MA = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	alF = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if alF <= MA {
		uv = MA
		MC = 0
		goto r1
	}
dv:
	MB = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+29)) = uint8(MB)
	uv = 2147483647
	MC = MB
r1:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = uv
	alG = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if alG != uu {
		goto V
	}
	alH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if alH != uv {
		goto V
	}
	alI = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if alI != Mz {
		goto V
	}
	alJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+17)))
	if alJ != MC {
		goto V
	}
	goto rQ
rZ:
	alz = Mw | 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(alz)
	goto V
rU:
	MF = *(*int32)(unsafe.Add(a, uint32(J)+68))
	MG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m6 = ME
r2:
	cb = MG + m6*36
	iu = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if iu < 0 {
		goto br
	}
	alL = *(*int32)(unsafe.Add(a, uint32(a4+iu<<5)+4))
	if alL != e {
		goto br
	}
	alM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	alN = int32(*(*uint8)(unsafe.Add(a, uint32(alM+iu*24)+1)))
	if alN&4 != 0 {
		goto br
	}
	MH = g + int32(uint32(iu)>>3)&536870908
	alO = *(*int32)(unsafe.Add(a, uint32(MH)))
	*(*int32)(unsafe.Add(a, uint32(MH))) = int32(int64(alO) | int64(int32(1)<<(uint(iu)%32)))
br:
	iv = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if iv < 0 {
		goto bs
	}
	alP = *(*int32)(unsafe.Add(a, uint32(a4+iv<<5)+4))
	if alP != e {
		goto bs
	}
	alQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	alR = int32(*(*uint8)(unsafe.Add(a, uint32(alQ+iv*24)+1)))
	if alR&4 != 0 {
		goto bs
	}
	MI = g + int32(uint32(iv)>>3)&536870908
	alS = *(*int32)(unsafe.Add(a, uint32(MI)))
	*(*int32)(unsafe.Add(a, uint32(MI))) = int32(int64(alS) | int64(int32(1)<<(uint(iv)%32)))
bs:
	iw = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	if iw < 0 {
		goto bt
	}
	alT = *(*int32)(unsafe.Add(a, uint32(a4+iw<<5)+4))
	if alT != e {
		goto bt
	}
	alU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	alV = int32(*(*uint8)(unsafe.Add(a, uint32(alU+iw*24)+1)))
	if alV&4 != 0 {
		goto bt
	}
	MJ = g + int32(uint32(iw)>>3)&536870908
	alW = *(*int32)(unsafe.Add(a, uint32(MJ)))
	*(*int32)(unsafe.Add(a, uint32(MJ))) = int32(int64(alW) | int64(int32(1)<<(uint(iw)%32)))
bt:
	alX = int32(*(*uint8)(unsafe.Add(a, uint32(MF+m6*28)+24)))
	if alX == 137 {
		goto r3
	}
	uw = m6 + 1
	al9 = *(*int32)(unsafe.Add(a, uint32(J)+64))
	if uint32(al9) <= uint32(uw) {
		goto z
	}
	ama = int32(*(*uint8)(unsafe.Add(a, uint32(MF+uw*28)+24)))
	if ama != 137 {
		goto z
	}
	ux = MG + uw*36
	iz = *(*int32)(unsafe.Add(a, uint32(ux)+12))
	if iz < 0 {
		goto bu
	}
	amb = *(*int32)(unsafe.Add(a, uint32(a4+iz<<5)+4))
	if amb != e {
		goto bu
	}
	amc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	amd = int32(*(*uint8)(unsafe.Add(a, uint32(amc+iz*24)+1)))
	if amd&4 != 0 {
		goto bu
	}
	MM = g + int32(uint32(iz)>>3)&536870908
	ame = *(*int32)(unsafe.Add(a, uint32(MM)))
	*(*int32)(unsafe.Add(a, uint32(MM))) = int32(int64(ame) | int64(int32(1)<<(uint(iz)%32)))
bu:
	iA = *(*int32)(unsafe.Add(a, uint32(ux)+16))
	if iA < 0 {
		goto bv
	}
	amf = *(*int32)(unsafe.Add(a, uint32(a4+iA<<5)+4))
	if amf != e {
		goto bv
	}
	amg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	amh = int32(*(*uint8)(unsafe.Add(a, uint32(amg+iA*24)+1)))
	if amh&4 != 0 {
		goto bv
	}
	MN = g + int32(uint32(iA)>>3)&536870908
	ami = *(*int32)(unsafe.Add(a, uint32(MN)))
	*(*int32)(unsafe.Add(a, uint32(MN))) = int32(int64(ami) | int64(int32(1)<<(uint(iA)%32)))
bv:
	m8 = *(*int32)(unsafe.Add(a, uint32(ux)+20))
	if m8 < 0 {
		goto z
	}
	amj = *(*int32)(unsafe.Add(a, uint32(a4+m8<<5)+4))
	if amj != e {
		goto z
	}
	amk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aml = int32(*(*uint8)(unsafe.Add(a, uint32(amk+m8*24)+1)))
	if aml&4 != 0 {
		goto z
	}
	uy = m8
r4:
	MO = g + int32(uint32(uy)>>3)&536870908
	amm = *(*int32)(unsafe.Add(a, uint32(MO)))
	*(*int32)(unsafe.Add(a, uint32(MO))) = int32(int64(amm) | int64(int32(1)<<(uint(uy)%32)))
z:
	amn = *(*int32)(unsafe.Add(a, uint32(cb)))
	if bs != amn {
		goto r5
	}
	MQ = 24
r6:
	MR = *(*int32)(unsafe.Add(a, uint32(MQ+cb)))
	if 0 <= MR {
		m6 = MR
		goto r2
	}
	goto rV
r3:
	ix = *(*int32)(unsafe.Add(a, uint32(cb-24)))
	if ix < 0 {
		goto bw
	}
	alY = *(*int32)(unsafe.Add(a, uint32(a4+ix<<5)+4))
	if alY != e {
		goto bw
	}
	alZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al0 = int32(*(*uint8)(unsafe.Add(a, uint32(alZ+ix*24)+1)))
	if al0&4 != 0 {
		goto bw
	}
	MK = g + int32(uint32(ix)>>3)&536870908
	al1 = *(*int32)(unsafe.Add(a, uint32(MK)))
	*(*int32)(unsafe.Add(a, uint32(MK))) = int32(int64(al1) | int64(int32(1)<<(uint(ix)%32)))
bw:
	iy = *(*int32)(unsafe.Add(a, uint32(cb-20)))
	if iy < 0 {
		goto bx
	}
	al2 = *(*int32)(unsafe.Add(a, uint32(a4+iy<<5)+4))
	if al2 != e {
		goto bx
	}
	al3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al4 = int32(*(*uint8)(unsafe.Add(a, uint32(al3+iy*24)+1)))
	if al4&4 != 0 {
		goto bx
	}
	ML = g + int32(uint32(iy)>>3)&536870908
	al5 = *(*int32)(unsafe.Add(a, uint32(ML)))
	*(*int32)(unsafe.Add(a, uint32(ML))) = int32(int64(al5) | int64(int32(1)<<(uint(iy)%32)))
bx:
	m7 = *(*int32)(unsafe.Add(a, uint32(cb-16)))
	if m7 < 0 {
		goto z
	}
	al6 = *(*int32)(unsafe.Add(a, uint32(a4+m7<<5)+4))
	if al6 != e {
		goto z
	}
	al7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al8 = int32(*(*uint8)(unsafe.Add(a, uint32(al7+m7*24)+1)))
	if al8&4 == 0 {
		uy = m7
		goto r4
	}
	goto z
r5:
	amo = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if amo == bs {
		goto r7
	}
	MP = 32
r8:
	MQ = MP
	goto r6
r7:
	MP = 28
	goto r8
rX:
	amu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	amv = *(*int32)(unsafe.Add(a, uint32(dP)+48))
	MU = *(*int32)(unsafe.Add(a, uint32(amu+amv*56)+20))
	if MU == 0 {
		dQ = iB
		goto U
	}
	amw = *(*int32)(unsafe.Add(a, uint32(dP)+64))
	MV = MU
	na = 0
r9:
	amx = *(*int32)(unsafe.Add(a, uint32(na+amw)))
	if amx == bs {
		goto sa
	}
	MW = MV - 1
	if MW != 0 {
		MV = MW
		na = na + 4
		goto r9
	}
	dQ = iB
	goto U
sa:
	amy = *(*int32)(unsafe.Add(a, uint32(dP)+56))
	MX = amy + na
	goto rY
rS:
	uA = 0
	goto rT
qw:
	cU = M2
sb:
	amB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	M3 = *(*int32)(unsafe.Add(a, uint32(amB+cU<<5)+16))
	if M3 == 0 {
		goto by
	}
	amC = *(*int32)(unsafe.Add(a, uint32(M3)+4))
	if 0 <= amC {
		goto by
	}
	amD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	amE = int32(*(*uint8)(unsafe.Add(a, uint32(amD+cU*24)+1)))
	if amE&4 != 0 {
		goto by
	}
	amF = m.G0
	U = amF - 16
	m.G0 = U
	amG = Fn9391(m, J, b, cU, 1, U+4)
	a = m.M
	if amG == 0 {
		goto dw
	}
	amH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aC = amH + cU*24
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if M4&1 == 0 {
		goto sc
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+12)))
	if uB != 0 {
		goto bz
	}
	amJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	if amJ != 0 {
		goto bz
	}
	M5 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	amK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if amK <= M5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = M5
bz:
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+13)))
	if uC != 0 {
		goto bA
	}
	amL = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+17)))
	if amL != 0 {
		goto bA
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	amM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if M6 <= amM {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = M6
bA:
	if uB != 0 {
		goto sd
	}
se:
	if uC != 0 {
		goto sf
	}
sg:
	amN = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	amO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if amN != amO {
		goto aw
	}
	amP = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	amQ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if amP != amQ {
		goto aw
	}
	amR = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	if amR != uB {
		goto aw
	}
	amS = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+17)))
	if amS == uC {
		goto dw
	}
aw:
	amT = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = amT
	asj = *(*int64)(unsafe.Add(a, uint32(U)+4))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = asj
dw:
	m.G0 = U + 16
by:
	M7 = g + int32(uint32(cU)>>3)&536870908
	amU = *(*int32)(unsafe.Add(a, uint32(M7)))
	*(*int32)(unsafe.Add(a, uint32(M7))) = int32(int64(amU) | int64(int32(1)<<(uint(cU)%32)))
	M8 = *(*int32)(unsafe.Add(a, uint32(e6+cU<<2)))
	if 0 <= M8 {
		cU = M8
		goto sb
	}
	goto qx
sc:
	amI = M4 | 1
	*(*uint8)(unsafe.Add(a, uint32(aC)+4)) = uint8(amI)
	goto aw
sd:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = -2147483648
	goto se
sf:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 2147483647
	goto sg
qy:
	uM = nc
	goto qL
qA:
	amZ = Nc | 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+4)) = uint8(amZ)
	goto an
qB:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = -2147483648
	goto qC
qD:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 2147483647
	goto qE
qF:
	Ng = *(*int32)(unsafe.Add(a, uint32(J)+68))
	Nh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	nd = Nf
sh:
	cc = Nh + nd*36
	iD = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	if iD < 0 {
		goto bB
	}
	anb = *(*int32)(unsafe.Add(a, uint32(aE+iD<<5)+4))
	if anb != e {
		goto bB
	}
	anc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	and = int32(*(*uint8)(unsafe.Add(a, uint32(anc+iD*24)+1)))
	if and&4 != 0 {
		goto bB
	}
	Ni = g + int32(uint32(iD)>>3)&536870908
	ane = *(*int32)(unsafe.Add(a, uint32(Ni)))
	*(*int32)(unsafe.Add(a, uint32(Ni))) = int32(int64(ane) | int64(int32(1)<<(uint(iD)%32)))
bB:
	iE = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	if iE < 0 {
		goto bC
	}
	anf = *(*int32)(unsafe.Add(a, uint32(aE+iE<<5)+4))
	if anf != e {
		goto bC
	}
	ang = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anh = int32(*(*uint8)(unsafe.Add(a, uint32(ang+iE*24)+1)))
	if anh&4 != 0 {
		goto bC
	}
	Nj = g + int32(uint32(iE)>>3)&536870908
	ani = *(*int32)(unsafe.Add(a, uint32(Nj)))
	*(*int32)(unsafe.Add(a, uint32(Nj))) = int32(int64(ani) | int64(int32(1)<<(uint(iE)%32)))
bC:
	iF = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if iF < 0 {
		goto bD
	}
	anj = *(*int32)(unsafe.Add(a, uint32(aE+iF<<5)+4))
	if anj != e {
		goto bD
	}
	ank = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anl = int32(*(*uint8)(unsafe.Add(a, uint32(ank+iF*24)+1)))
	if anl&4 != 0 {
		goto bD
	}
	Nk = g + int32(uint32(iF)>>3)&536870908
	anm = *(*int32)(unsafe.Add(a, uint32(Nk)))
	*(*int32)(unsafe.Add(a, uint32(Nk))) = int32(int64(anm) | int64(int32(1)<<(uint(iF)%32)))
bD:
	ann = int32(*(*uint8)(unsafe.Add(a, uint32(Ng+nd*28)+24)))
	if ann == 137 {
		goto si
	}
	uI = nd + 1
	anA = *(*int32)(unsafe.Add(a, uint32(J)+64))
	if uint32(anA) <= uint32(uI) {
		goto A
	}
	anB = int32(*(*uint8)(unsafe.Add(a, uint32(Ng+uI*28)+24)))
	if anB != 137 {
		goto A
	}
	uJ = Nh + uI*36
	iI = *(*int32)(unsafe.Add(a, uint32(uJ)+12))
	if iI < 0 {
		goto bE
	}
	anC = *(*int32)(unsafe.Add(a, uint32(aE+iI<<5)+4))
	if anC != e {
		goto bE
	}
	anD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anE = int32(*(*uint8)(unsafe.Add(a, uint32(anD+iI*24)+1)))
	if anE&4 != 0 {
		goto bE
	}
	Nn = g + int32(uint32(iI)>>3)&536870908
	anF = *(*int32)(unsafe.Add(a, uint32(Nn)))
	*(*int32)(unsafe.Add(a, uint32(Nn))) = int32(int64(anF) | int64(int32(1)<<(uint(iI)%32)))
bE:
	iJ = *(*int32)(unsafe.Add(a, uint32(uJ)+16))
	if iJ < 0 {
		goto bF
	}
	anG = *(*int32)(unsafe.Add(a, uint32(aE+iJ<<5)+4))
	if anG != e {
		goto bF
	}
	anH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anI = int32(*(*uint8)(unsafe.Add(a, uint32(anH+iJ*24)+1)))
	if anI&4 != 0 {
		goto bF
	}
	No = g + int32(uint32(iJ)>>3)&536870908
	anJ = *(*int32)(unsafe.Add(a, uint32(No)))
	*(*int32)(unsafe.Add(a, uint32(No))) = int32(int64(anJ) | int64(int32(1)<<(uint(iJ)%32)))
bF:
	nf = *(*int32)(unsafe.Add(a, uint32(uJ)+20))
	if nf < 0 {
		goto A
	}
	anK = *(*int32)(unsafe.Add(a, uint32(aE+nf<<5)+4))
	if anK != e {
		goto A
	}
	anL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anM = int32(*(*uint8)(unsafe.Add(a, uint32(anL+nf*24)+1)))
	if anM&4 != 0 {
		goto A
	}
	uK = nf
sj:
	Np = g + int32(uint32(uK)>>3)&536870908
	anN = *(*int32)(unsafe.Add(a, uint32(Np)))
	*(*int32)(unsafe.Add(a, uint32(Np))) = int32(int64(anN) | int64(int32(1)<<(uint(uK)%32)))
A:
	anO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if bt != anO {
		goto sk
	}
	Nr = 24
sl:
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr+cc)))
	if 0 <= Ns {
		nd = Ns
		goto sh
	}
	goto qG
si:
	iG = *(*int32)(unsafe.Add(a, uint32(cc-24)))
	if iG < 0 {
		goto bG
	}
	ano = *(*int32)(unsafe.Add(a, uint32(aE+iG<<5)+4))
	if ano != e {
		goto bG
	}
	anp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anq = int32(*(*uint8)(unsafe.Add(a, uint32(anp+iG*24)+1)))
	if anq&4 != 0 {
		goto bG
	}
	Nl = g + int32(uint32(iG)>>3)&536870908
	anr = *(*int32)(unsafe.Add(a, uint32(Nl)))
	*(*int32)(unsafe.Add(a, uint32(Nl))) = int32(int64(anr) | int64(int32(1)<<(uint(iG)%32)))
bG:
	iH = *(*int32)(unsafe.Add(a, uint32(cc-20)))
	if iH < 0 {
		goto bH
	}
	ans = *(*int32)(unsafe.Add(a, uint32(aE+iH<<5)+4))
	if ans != e {
		goto bH
	}
	ant = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anu = int32(*(*uint8)(unsafe.Add(a, uint32(ant+iH*24)+1)))
	if anu&4 != 0 {
		goto bH
	}
	Nm = g + int32(uint32(iH)>>3)&536870908
	anv = *(*int32)(unsafe.Add(a, uint32(Nm)))
	*(*int32)(unsafe.Add(a, uint32(Nm))) = int32(int64(anv) | int64(int32(1)<<(uint(iH)%32)))
bH:
	ne = *(*int32)(unsafe.Add(a, uint32(cc-16)))
	if ne < 0 {
		goto A
	}
	anw = *(*int32)(unsafe.Add(a, uint32(aE+ne<<5)+4))
	if anw != e {
		goto A
	}
	anx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	anz = int32(*(*uint8)(unsafe.Add(a, uint32(anx+ne*24)+1)))
	if anz&4 == 0 {
		uK = ne
		goto sj
	}
	goto A
sk:
	anP = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if anP == bt {
		goto sm
	}
	Nq = 32
sn:
	Nr = Nq
	goto sl
sm:
	Nq = 28
	goto sn
qI:
	anV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	anW = *(*int32)(unsafe.Add(a, uint32(dR)+48))
	Nv = *(*int32)(unsafe.Add(a, uint32(anV+anW*56)+20))
	if Nv == 0 {
		goto a9
	}
	anX = *(*int32)(unsafe.Add(a, uint32(dR)+64))
	nh = 0
	Nw = Nv
so:
	anY = *(*int32)(unsafe.Add(a, uint32(nh+anX)))
	if bt == anY {
		anZ = *(*int32)(unsafe.Add(a, uint32(dR)+56))
		Ny = anZ + nh
		goto qJ
	}
	Nx = Nw - 1
	if Nx != 0 {
		nh = nh + 4
		Nw = Nx
		goto so
	}
	goto a9
qM:
	uN = 0
	goto qN
nA:
	Fn9443(m, NH)
	a = m.M
	an7 = m.ExcPending
	if an7 != 0 {
		goto a
	}
	goto nB
nC:
	an8 = Fn9490(m, nr)
	a = m.M
	an9 = m.ExcPending
	if an9 != 0 {
		goto a
	}
	cd = an8
	goto nD
nE:
	base.MemoryFill(m, cd, int32(0), nr)
	goto nF
nG:
	NN = cd + int32(uint32(fk)>>3)&536870908
	aoa = *(*int32)(unsafe.Add(a, uint32(NN)))
	*(*int32)(unsafe.Add(a, uint32(NN))) = int32(int64(aoa) | int64(int32(1)<<(uint(fk)%32)))
	NO = NM
	goto nH
nJ:
	if 262175 < uint32(nq) {
		PZ = ap
		P0 = iU
		P1 = N
		P2 = iV
		P3 = cd
		P4 = NV
		P5 = iX
		P6 = iW
		goto oi
	}
	t = ap
	nB = iU
	p = N
	vr = iV
	vs = NV
	vt = iX
	fD = iW
	goto cO
nK:
	NW = m.G0
	aof = *(*int32)(unsafe.Add(a, uint32(N)+24))
	fl = aof + 31
	fm = int32(uint32(fl) >> 5)
	NX = fm << 3
	if 131104 <= uint32(fl) {
		goto sp
	}
	NY = NW - (NX+15)&2147483632
	m.G0 = NY
	cV = NY
sq:
	ns = fm << 2
	uQ = cV + ns
	NZ = 0
	N0 = base.B2i32(ns == NZ)
	if N0 == NZ {
		goto sr
	}
ss:
	N1 = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	aoi = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if N1 < aoi {
		goto st
	}
su:
	if 131103 < uint32(fl) {
		goto dx
	}
dy:
	m.G0 = NW
	cf = ap
	uW = iU
	uX = N
	uY = iV
	Os = cd
	uZ = iX
	u0 = iW
	goto nL
sp:
	aog = Fn9490(m, NX)
	a = m.M
	aoh = m.ExcPending
	if aoh != 0 {
		goto a
	}
	cV = aog
	goto sq
sr:
	base.MemoryFill(m, uQ, int32(0), ns)
	goto ss
dx:
	Fn9443(m, cV)
	a = m.M
	aoQ = m.ExcPending
	if aoQ != 0 {
		goto a
	}
	goto dy
sv:
	aoO = Fn9393(m, ap, uO, N, uQ, np)
	a = m.M
	aoP = m.ExcPending
	if aoP != 0 {
		goto a
	}
	if uint32(fl) < 131104 {
		goto dy
	}
	goto dx
st:
	N2 = 2
	N3 = fm & 3
	N4 = int32(uint32(fl) >> 7)
	i0 = N1
	ce = ag
sw:
	N5 = i0 * 24
	aoj = *(*int32)(unsafe.Add(a, uint32(N)+44))
	aok = *(*int32)(unsafe.Add(a, uint32(N5+aoj)))
	if aok&2047 != 16 {
		aF = ce
		goto o
	}
	aol = *(*int32)(unsafe.Add(a, uint32(N)+40))
	N6 = aol + i0<<5
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+8))
	if N7 < 0 {
		aF = ce
		goto o
	}
	aom = int32(*(*uint8)(unsafe.Add(a, uint32(N6)+28)))
	if aom&1 != 0 {
		aF = ce
		goto o
	}
	aon = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	fn = aon + N7*28
	aoo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+24)))
	if aoo != 22 {
		aF = ce
		goto o
	}
	aop = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+27)))
	if aop != 0 {
		aF = ce
		goto o
	}
	aoq = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+25)))
	if aoq != 8 {
		aF = ce
		goto o
	}
	aor = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+26)))
	if aor != 1 {
		aF = ce
		goto o
	}
	aos = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+7)))
	if aos&2 != 0 {
		goto sx
	}
	aou = *(*int32)(unsafe.Add(a, uint32(ap)+124))
	aov = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	N8 = aou + aov<<4
sy:
	if N0 == 0 {
		goto sz
	}
sA:
	aow = Fn9397(m, ap, N, i0, N8, cV)
	a = m.M
	aox = m.ExcPending
	if aox != 0 {
		goto a
	}
	if aow == 0 {
		aF = ce
		goto o
	}
	aoy = *(*int32)(unsafe.Add(a, uint32(N)+44))
	N9 = aoy + N5
	aoz = int32(*(*uint8)(unsafe.Add(a, uint32(N9)+4)))
	aoA = aoz | 8
	*(*uint8)(unsafe.Add(a, uint32(N9)+4)) = uint8(aoA)
	uR = 1
	if fm == 0 {
		aF = uR
		goto o
	}
	Oa = 0
	uS = Oa
	uT = Oa
sB:
	Ob = *(*int32)(unsafe.Add(a, uint32(cV+uT<<2)))
	if Ob != 0 {
		goto sC
	}
sD:
	Oe = uT + 1
	if Oe != fm {
		uS = uS + 768
		uT = Oe
		goto sB
	}
	Of = 0
	if base.B2i32(uint32(fl) < 128) == Of {
		goto sE
	}
	On = Of
sF:
	Oo = N3
	nv = cV + On<<2
sG:
	Op = nv + fm<<(uint(N2)%32)
	aoL = *(*int32)(unsafe.Add(a, uint32(Op)))
	aoM = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(Op))) = aoL | aoM
	Oq = Oo - 1
	if Oq != 0 {
		Oo = Oq
		nv = nv + 4
		goto sG
	}
	aF = uR
o:
	Or = i0 + 1
	aoN = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if Or < aoN {
		i0 = Or
		ce = aF
		goto sw
	}
	if aF != 0 {
		goto sv
	}
	goto su
sx:
	aot = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	N8 = aot
	goto sy
sz:
	base.MemoryFill(m, cV, int32(0), ns)
	goto sA
sC:
	uU = uS
	uV = Ob
sH:
	if uV&1 != 0 {
		goto sI
	}
sJ:
	Od = int32(uint32(uV) >> 1)
	if Od != 0 {
		uU = uU + 24
		uV = Od
		goto sH
	}
	goto sD
sI:
	aoB = *(*int32)(unsafe.Add(a, uint32(N)+44))
	Oc = aoB + uU
	aoC = *(*int32)(unsafe.Add(a, uint32(Oc)))
	*(*int32)(unsafe.Add(a, uint32(Oc))) = aoC & -1023
	goto sJ
sE:
	nt = 0
sK:
	i1 = nt + uQ
	aoD = *(*int32)(unsafe.Add(a, uint32(i1)))
	nu = nt + cV
	aoE = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = aoD | aoE
	Og = 4
	Oh = i1 + Og
	aoF = *(*int32)(unsafe.Add(a, uint32(Oh)))
	aoG = *(*int32)(unsafe.Add(a, uint32(nu+Og)))
	*(*int32)(unsafe.Add(a, uint32(Oh))) = aoF | aoG
	Oi = 8
	Oj = i1 + Oi
	aoH = *(*int32)(unsafe.Add(a, uint32(Oj)))
	aoI = *(*int32)(unsafe.Add(a, uint32(nu+Oi)))
	*(*int32)(unsafe.Add(a, uint32(Oj))) = aoH | aoI
	Ok = 12
	Ol = i1 + Ok
	aoJ = *(*int32)(unsafe.Add(a, uint32(Ol)))
	aoK = *(*int32)(unsafe.Add(a, uint32(nu+Ok)))
	*(*int32)(unsafe.Add(a, uint32(Ol))) = aoJ | aoK
	Om = nt + 16
	if N4<<4 != Om {
		nt = Om
		goto sK
	}
	if N3 == 0 {
		aF = uR
		goto o
	}
	On = N4 << (uint(N2) % 32)
	goto sF
nM:
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = -1073741568
	*(*int64)(unsafe.Add(a, uint32(q)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = 0
	aoS = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = aoS
	aoT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+72)))
	aoU = aoT & 252
	*(*uint8)(unsafe.Add(a, uint32(q)+72)) = uint8(aoU)
	goto cN
nN:
	Ov = -520093698
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = Ov
	Ow = Ov
	goto nO
nP:
	Ox = -1
	PK = ag
	PL = ag
	PM = ag
	nA = Ox
	vq = Ox
	PN = ag
	PO = ag
	PP = ag
	PQ = 0
	goto n9
nR:
	bw = 0
	goto D
nS:
	if Oy != 0 {
		goto sL
	}
	ao2 = *(*int32)(unsafe.Add(a, uint32(cf)+124))
	ao3 = *(*int32)(unsafe.Add(a, uint32(fp-24)))
	i3 = ao2 + ao3<<4
sM:
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+8)))
	switch u8 - 7 {
	case 0:
		goto sN
	default:
	case 4:
		ah = -521143298
		goto j
	}
	Pj = int32(1) << (uint(u8) % 32)
	apb = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+9)))
	if apb != 0 {
		goto sO
	}
	if u8 == 6 {
		goto sP
	}
	Pk = Pj
sQ:
	ah = Pk
	goto j
sN:
	ao4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+9)))
	if ao4 != 0 {
		goto sR
	}
	dT = -2147483520
sS:
	fq = *(*int32)(unsafe.Add(a, uint32(i3)))
	ao5 = *(*int32)(unsafe.Add(a, uint32(fq)+24))
	if ao5 == 0 {
		goto sT
	}
	ao6 = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+8)))
	if ao6&4 != 0 {
		goto sU
	}
	O7 = *(*int32)(unsafe.Add(a, uint32(fq)+20))
	if O7 == 0 {
		ah = dT
		goto j
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(fq)+16))
	vd = 24
	O8 = O7 * vd
	O9 = O8 - vd
	ao7 = base.I32_div_u_s(O9, vd)
	if ao7&1 != 0 {
		goto sV
	}
	Pa = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+8)))
	if Pa != 0 {
		goto sW
	}
	Pc = dT
sX:
	ve = Pc
	Pd = i4 + 24
sY:
	if uint32(O9) < 24 {
		ah = ve
		goto j
	}
	vf = ve
	fs = Pd
sZ:
	Pe = int32(*(*uint8)(unsafe.Add(a, uint32(fs+8))))
	if Pe != 0 {
		goto s0
	}
	vg = vf
s1:
	Pg = int32(*(*uint8)(unsafe.Add(a, uint32(fs+32))))
	if Pg != 0 {
		goto s2
	}
	vh = vg
s3:
	Pi = fs + 48
	if Pi != O8+i4 {
		vf = vh
		fs = Pi
		goto sZ
	}
	ah = vh
	goto j
sL:
	ao1 = *(*int32)(unsafe.Add(a, uint32(fp-24)))
	i3 = ao1
	goto sM
sR:
	dT = -1073741696
	goto sS
sT:
	ah = dT | 536870912
	goto j
sU:
	u9 = dT | 2097152
	OI = *(*int32)(unsafe.Add(a, uint32(fq)+20))
	if OI == 0 {
		ah = u9
		goto j
	}
	va = *(*int32)(unsafe.Add(a, uint32(fq)+16))
	OJ = 4
	OK = OI << (uint(OJ) % 32)
	OL = OK - 16
	OM = (int32(uint32(OL)>>(uint(OJ)%32)) + 1) & 3
	if OM == 0 {
		goto s4
	}
	ON = u9
	OO = OM << 4
	vb = va
s5:
	OP = int32(*(*uint8)(unsafe.Add(a, uint32(vb+8))))
	if OP != 0 {
		goto s6
	}
	OQ = 0
s7:
	OR = OQ | ON
	OS = 16
	OT = vb + OS
	OU = OO - OS
	if OU != 0 {
		ON = OR
		OO = OU
		vb = OT
		goto s5
	}
	vc = OR
	OV = OT
s8:
	if uint32(OL) < 48 {
		ah = vc
		goto j
	}
	OW = vc
	fr = OV
s9:
	OX = int32(*(*uint8)(unsafe.Add(a, uint32(fr+56))))
	if OX != 0 {
		goto ta
	}
	OY = 0
tb:
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(fr+40))))
	if OZ != 0 {
		goto tc
	}
	O0 = 0
td:
	O1 = int32(*(*uint8)(unsafe.Add(a, uint32(fr+24))))
	if O1 != 0 {
		goto te
	}
	O2 = 0
tf:
	O3 = int32(*(*uint8)(unsafe.Add(a, uint32(fr+8))))
	if O3 != 0 {
		goto tg
	}
	O4 = 0
th:
	O5 = OY | (O0 | (O2 | (O4 | OW)))
	O6 = fr - -64
	if O6 != va+OK {
		OW = O5
		fr = O6
		goto s9
	}
	ah = O5
	goto j
s4:
	vc = u9
	OV = va
	goto s8
s6:
	OQ = int32(1024) << (uint(OP) % 32)
	goto s7
ta:
	OY = int32(1024) << (uint(OX) % 32)
	goto tb
tc:
	O0 = int32(1024) << (uint(OZ) % 32)
	goto td
te:
	O2 = int32(1024) << (uint(O1) % 32)
	goto tf
tg:
	O4 = int32(1024) << (uint(O3) % 32)
	goto th
sV:
	ve = dT
	Pd = i4
	goto sY
sW:
	ao8 = *(*int32)(unsafe.Add(a, uint32(i4)+20))
	if ao8 != 0 {
		goto ti
	}
	Pb = 4194304
tj:
	Pc = int32(int64(int32(1024)<<(uint(Pa)%32))|int64(Pb)) | dT
	goto sX
ti:
	Pb = 8388608
	goto tj
s0:
	ao9 = *(*int32)(unsafe.Add(a, uint32(fs+20)))
	if ao9 != 0 {
		goto tk
	}
	Pf = 4194304
tl:
	vg = int32(int64(int32(1024)<<(uint(Pe)%32))|int64(Pf)) | vf
	goto s1
tk:
	Pf = 8388608
	goto tl
s2:
	apa = *(*int32)(unsafe.Add(a, uint32(fs+44)))
	if apa != 0 {
		goto tm
	}
	Ph = 4194304
tn:
	vh = int32(int64(int32(1024)<<(uint(Pg)%32))|int64(Ph)) | vg
	goto s3
tm:
	Ph = 8388608
	goto tn
sO:
	ah = int32(int64(Pj) | int64(int32(-1073741824)))
	goto j
sP:
	Pk = -2147483584
	goto sQ
nT:
	vi = Po & -2147483648
	goto nU
nV:
	Pp = -1026
	goto nW
aY:
	Pv = 0
	ft = Pv
	i5 = Pv
	goto aZ
nX:
	ny = ft
	nz = i5
	goto a0
nY:
	ny = 0
	nz = vj
	goto a0
nZ:
	Pw = 1
	goto n0
G:
	cY = bu
	cZ = a5
	c0 = 0
	c1 = a6
	c2 = bv
	c3 = aG
	goto E
n1:
	if Oy != 0 {
		goto to
	}
	apg = *(*int32)(unsafe.Add(a, uint32(cf)+124))
	aph = *(*int32)(unsafe.Add(a, uint32(fp-24)))
	i6 = apg + aph<<4
tp:
	api = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+8)))
	if api != 4 {
		goto G
	}
	if cg < 0 {
		goto tq
	}
	if cg == 0 {
		goto G
	}
	if bu&1 == 0 {
		goto tr
	}
	vk = a5
ts:
	vl = 1
	if bv&vl != 0 {
		cY = bu
		cZ = vk
		c0 = vl
		c1 = a6
		c2 = bv
		c3 = aG
		goto E
	}
	PB = *(*int32)(unsafe.Add(a, uint32(i6)))
	if PB < a6 {
		goto tt
	}
	PC = PB
tu:
	cY = bu
	cZ = vk
	c0 = vl
	c1 = PC
	c2 = bv
	c3 = aG
	goto E
to:
	apf = *(*int32)(unsafe.Add(a, uint32(fp-24)))
	i6 = apf
	goto tp
tq:
	Px = 0
	Py = *(*int32)(unsafe.Add(a, uint32(i6)))
	cY = Px
	cZ = Py
	c0 = 1
	c1 = Py
	c2 = Px
	c3 = aG
	goto E
tr:
	Pz = *(*int32)(unsafe.Add(a, uint32(i6)))
	if a5 < Pz {
		goto tv
	}
	PA = Pz
tw:
	vk = PA
	goto ts
tv:
	PA = a5
	goto tw
tt:
	PC = a6
	goto tu
n2:
	vm = 1
	cY = vm
	cZ = -2147483648
	c0 = vm
	c1 = 2147483647
	c2 = vm
	c3 = aG
	goto E
n3:
	apk = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+18)))
	apl = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+17)))
	apm = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+16)))
	apn = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	apo = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	cY = apm
	cZ = apo
	c0 = 1
	c1 = apn
	c2 = apl
	c3 = apk
	goto E
n4:
	PF = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if a5 < PF {
		goto tx
	}
	PG = PF
ty:
	vo = bu
	vp = PG
	goto n5
tx:
	PG = a5
	goto ty
n6:
	cY = vo
	cZ = vp
	c0 = vn
	c1 = 2147483647
	c2 = 1
	c3 = aG
	goto E
n7:
	PI = a6
	goto n8
oa:
	apr = int32(*(*uint8)(unsafe.Add(a, uint32(q)+72)))
	PX = nA
	PY = apr
	goto oh
ob:
	PS = PL
	goto oc
od:
	PU = nA
	goto oe
of:
	PW = 2
	goto og
oj:
	P8 = P7
	goto ok
Q:
	m.G0 = nD
	wg = fD
	wh = jo
	goto cQ
om:
	nF = aj << 2
	if 32769 <= uint32(nF) {
		goto tz
	}
	vy = nD - (nF+15)&-16
	m.G0 = vy
	apC = Fn9335(m, vy, t, p)
	a = m.M
	apD = m.ExcPending
	if apD != 0 {
		goto a
	}
	if apC == -1 {
		jo = -1
		goto Q
	}
	c4 = vy
tA:
	i7 = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if aj <= i7 {
		goto bI
	}
	vz = c4 + i7<<2
	nH = i7 * 24
	ch = nC
	i8 = i7
	nI = i7<<5 + ai + 28
tB:
	apE = *(*int32)(unsafe.Add(a, uint32(vz)))
	dU = ai + apE<<5
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+28)))
	if dV&32 != 0 {
		a8 = ch
		goto F
	}
	apF = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	if apF&12 == 0 {
		goto dz
	}
	apG = *(*int32)(unsafe.Add(a, uint32(p)+44))
	apH = int32(*(*uint8)(unsafe.Add(a, uint32(apG+nH)+1)))
	if apH&4 == 0 {
		goto dz
	}
	apI = dV | 48
	*(*uint8)(unsafe.Add(a, uint32(dU)+28)) = uint8(apI)
	a8 = ch + base.I32_extend8_s(dV<<3)>>7
F:
	Ql = i8 + 1
	if aj != Ql {
		vz = vz + 4
		nH = nH + 24
		ch = a8
		i8 = Ql
		nI = nI + 32
		goto tB
	}
	if a8 == 0 {
		goto bI
	}
	vD = 0
	aqf = base.B2i32(aj <= vD)
	if aqf == vD {
		goto tC
	}
	SE = a8
tD:
	SF = SE
tE:
	if aj <= vD {
		goto ax
	}
	SG = 0
	nP = SG
	ji = SF
	fS = SG
tF:
	SH = ai + fS<<5
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+12))
	if SI < 0 {
		jk = nP
		jl = ji
		goto bJ
	}
	arq = *(*int32)(unsafe.Add(a, uint32(c4+fS<<2)))
	SJ = ai + arq<<5
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(SJ)+28)))
	if SK&48 != 16 {
		jk = nP
		jl = ji
		goto bJ
	}
	arr = *(*int32)(unsafe.Add(a, uint32(p)+40))
	SL = (SH - arr) >> 5
	wd = SI
	ci = nP
	aJ = SK
tG:
	ars = *(*int32)(unsafe.Add(a, uint32(p)+36))
	jj = ars + wd*36
	we = *(*int32)(unsafe.Add(a, uint32(jj)))
	if SL != we {
		goto tH
	}
	SN = 24
tI:
	SO = *(*int32)(unsafe.Add(a, uint32(SN+jj)))
	aru = *(*int32)(unsafe.Add(a, uint32(t)+68))
	SP = wd*28 + aru
	SQ = int32(*(*uint8)(unsafe.Add(a, uint32(SP)+24)))
	if SQ == 137 {
		goto tJ
	}
	if fS != we {
		by = ci
		cj = aJ
		goto t
	}
	if 1 < uint32((SQ-71)&255) {
		by = ci
		cj = aJ
		goto t
	}
	ST = *(*int32)(unsafe.Add(a, uint32(jj)+20))
	if ST < 0 {
		by = ci
		cj = aJ
		goto t
	}
	SU = ST
tK:
	arw = *(*int32)(unsafe.Add(a, uint32(c4+SU<<2)))
	arx = int32(*(*uint8)(unsafe.Add(a, uint32(ai+arw<<5)+28)))
	wf = int32(uint32(arx)>>4) & 3
	if wf != 0 {
		goto tL
	}
	nQ = aJ | 48
tM:
	*(*uint8)(unsafe.Add(a, uint32(SJ)+28)) = uint8(nQ)
	SV = 48
	if nQ&SV != SV {
		by = 1
		cj = nQ
		goto t
	}
	SW = ji - 1
	jk = base.B2i32(SW != 0)
	jl = SW
bJ:
	SX = fS + 1
	if SX != aj {
		nP = jk
		ji = jl
		fS = SX
		goto tF
	}
	if jk&1 != 0 {
		SF = jl
		goto tE
	}
bI:
	if aj <= 0 {
		goto ax
	}
	if aj != 1 {
		goto tN
	}
	nS = 0
tO:
	S2 = *(*int32)(unsafe.Add(a, uint32(c4+nS<<2)))
	if nS == S2 {
		goto ax
	}
	S3 = 5
	S4 = ai + nS<<(uint(S3)%32)
	arE = int32(*(*uint8)(unsafe.Add(a, uint32(S4)+28)))
	arF = int32(*(*uint8)(unsafe.Add(a, uint32(ai+S2<<(uint(S3)%32))+28)))
	arG = arE&207 | arF&48
	*(*uint8)(unsafe.Add(a, uint32(S4)+28)) = uint8(arG)
ax:
	S5 = 0
	if uint32(nF) < 32769 {
		jo = S5
		goto Q
	}
	S6 = S5
	S7 = c4
tP:
	Fn9443(m, S7)
	a = m.M
	arH = m.ExcPending
	if arH != 0 {
		goto a
	}
	jo = S6
	goto Q
tz:
	nG = Fn9490(m, nF)
	a = m.M
	apz = m.ExcPending
	if apz != 0 {
		goto a
	}
	if nG == 0 {
		goto tQ
	}
	apA = Fn9335(m, nG, t, p)
	a = m.M
	apB = m.ExcPending
	if apB != 0 {
		goto a
	}
	if apA != -1 {
		c4 = nG
		goto tA
	}
	S6 = -1
	S7 = nG
	goto tP
tQ:
	m.G0 = nD
	wg = fD
	wh = -1
	goto cQ
dz:
	Qb = nI - 20
	vA = *(*int32)(unsafe.Add(a, uint32(Qb)))
	if vA < 0 {
		a8 = ch
		goto F
	}
	apJ = *(*int32)(unsafe.Add(a, uint32(p)+44))
	apK = int32(*(*uint16)(unsafe.Add(a, uint32(apJ+nH))))
	if apK&384 == 0 {
		a8 = ch
		goto F
	}
	apL = *(*int32)(unsafe.Add(a, uint32(t)+68))
	fE = apL + vA*28
	apM = *(*int32)(unsafe.Add(a, uint32(p)+36))
	Qc = apM + vA*36
	apN = *(*int32)(unsafe.Add(a, uint32(Qc)+20))
	if apN == i8 {
		goto tR
	}
	ap9 = *(*int32)(unsafe.Add(a, uint32(Qc)+12))
	if i8 != ap9 {
		goto h
	}
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+24)))
	Qh = Qg - 22
	if int32(1)<<(uint(Qh)%32)&1127 != 0 {
		goto tS
	}
	Qi = 0
tT:
	if Qi != 0 {
		i9 = dV
		goto W
	}
	if uint32(Qg-132) < 4 {
		i9 = dV
		goto W
	}
h:
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+28)))
	Qk = 48
	aqa = Qj | Qk
	*(*uint8)(unsafe.Add(a, uint32(dU)+28)) = uint8(aqa)
	a8 = ch - base.B2i32(Qj&Qk == 16)
	goto F
W:
	if i9&48 != 0 {
		a8 = ch
		goto F
	}
	aqb = *(*int32)(unsafe.Add(a, uint32(Qb)))
	aqc = Fn9334(m, t, p, aqb, i8, vu)
	a = m.M
	if aqc == 0 {
		a8 = ch
		goto F
	}
	aqd = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+28)))
	aqe = aqd&207 | 16
	*(*uint8)(unsafe.Add(a, uint32(dU)+28)) = uint8(aqe)
	a8 = ch + 1
	goto F
tR:
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+24)))
	switch Qd - 68 {
	case 0:
		goto tU
	case 1, 2:
		goto h
	case 3, 4:
		i9 = dV
		goto W
	default:
	}
	switch Qd - 22 {
	case 0, 9:
		i9 = dV
		goto W
	default:
		goto h
	}
tU:
	apO = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+25)))
	switch apO {
	case 0:
		goto tV
	case 1:
		goto tW
	default:
	}
K:
	vC = 0
dA:
	a7 = vC
tX:
	if a7 == 0 {
		goto h
	}
	apY = *(*int32)(unsafe.Add(a, uint32(a7)+252))
	if apY != 0 {
		goto h
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(a7)+240))
	apZ = *(*int32)(unsafe.Add(a, uint32(Qf)+64))
	if apZ != 7274 {
		goto h
	}
	ap0 = *(*int32)(unsafe.Add(a, uint32(Qf)+8))
	if ap0 != 7275 {
		goto h
	}
	ap1 = *(*int32)(unsafe.Add(a, uint32(a7)+188))
	if ap1 != 0 {
		goto h
	}
	ap2 = *(*int32)(unsafe.Add(a, uint32(a7)+192))
	if ap2 != 0 {
		goto h
	}
	ap3 = *(*int32)(unsafe.Add(a, uint32(a7)+200))
	if ap3 != 0 {
		goto h
	}
	ap4 = *(*int32)(unsafe.Add(a, uint32(a7)+204))
	if ap4 != 0 {
		goto h
	}
	ap5 = *(*int32)(unsafe.Add(a, uint32(a7)+212))
	if ap5 != 0 {
		goto h
	}
	ap6 = *(*int32)(unsafe.Add(a, uint32(a7)+280))
	if ap6 != 0 {
		goto h
	}
	ap7 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if ap7 != 0 {
		goto h
	}
	ap8 = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+28)))
	i9 = ap8
	goto W
tV:
	nJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if nJ == 0 {
		goto K
	}
	apW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	if apW&16 != 0 {
		goto K
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(nJ)+16))
	if Qe&2 != 0 {
		goto K
	}
	apX = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	switch apX&15 - 1 {
	case 0:
		vC = nJ
		goto dA
	default:
		goto K
	case 2:
		goto tY
	}
tW:
	apP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+7)))
	if apP&2 != 0 {
		goto tZ
	}
	apR = *(*int32)(unsafe.Add(a, uint32(t)+124))
	apS = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	vB = apR + apS<<4
t0:
	apT = int32(*(*uint8)(unsafe.Add(a, uint32(vB)+8)))
	if apT != 6 {
		goto K
	}
	apU = *(*int32)(unsafe.Add(a, uint32(vB)+16))
	apV = Fn9414(m, vu, t, apU)
	a = m.M
	a7 = apV
	goto tX
tZ:
	apQ = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	vB = apQ
	goto t0
tY:
	if Qe&32 != 0 {
		vC = nJ
		goto dA
	}
	goto K
tS:
	Qi = base.B2i32(uint32(Qh) <= 10)
	goto tT
tC:
	ja = a8
	a9 = 0
t1:
	Qm = ai + a9<<5
	Qn = *(*int32)(unsafe.Add(a, uint32(Qm)+12))
	if Qn < 0 {
		fR = ja
		nO = a9
		goto bK
	}
	aqg = *(*int32)(unsafe.Add(a, uint32(c4+a9<<2)))
	vE = ai + aqg<<5
	aqh = int32(*(*uint8)(unsafe.Add(a, uint32(vE)+28)))
	if aqh&48 != 16 {
		fR = ja
		nO = a9
		goto bK
	}
	aqi = *(*int32)(unsafe.Add(a, uint32(p)+40))
	Qo = (Qm - aqi) >> 5
	jb = a9 * 24
	vF = Qn
t2:
	aqj = *(*int32)(unsafe.Add(a, uint32(t)+68))
	E = aqj + vF*28
	aqk = *(*int32)(unsafe.Add(a, uint32(p)+36))
	aH = aqk + vF*36
	Qp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if Qo != Qp {
		goto t3
	}
	Qr = 24
t4:
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr+aH)))
	if a9 != Qp {
		aI = aH
		W = E
		goto u
	}
	aqm = int32(*(*uint8)(unsafe.Add(a, uint32(E)+24)))
	switch aqm - 22 {
	case 0, 2, 6, 7, 60, 69, 110, 111, 112, 113, 126:
		aI = aH
		W = E
		goto u
	case 1, 5, 59, 68, 93:
		goto t5
	default:
	case 9:
		goto t6
	case 49, 50:
		goto t7
	case 115:
		goto t8
	}
e:
	aro = int32(*(*uint8)(unsafe.Add(a, uint32(vE)+28)))
	arp = aro | 48
	*(*uint8)(unsafe.Add(a, uint32(vE)+28)) = uint8(arp)
	SB = ja - 1
	if SB != 0 {
		goto t9
	}
	SC = aj
ua:
	fR = SB
	nO = SC
bK:
	SD = nO + 1
	if SD < aj {
		ja = fR
		a9 = SD
		goto t1
	}
	if fR == 0 {
		goto bI
	}
	SE = fR
	goto tD
t3:
	aql = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aql == Qo {
		goto ub
	}
	Qq = 32
uc:
	Qr = Qq
	goto t4
ub:
	Qq = 28
	goto uc
u:
	aq3 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aq3 != a9 {
		goto dB
	}
	aq4 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+24)))
	if aq4 != 22 {
		goto e
	}
	aq5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+25)))
	if aq5 != 8 {
		goto e
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if v2 == 0 {
		goto e
	}
	RT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if RT < 0 {
		goto e
	}
	aq6 = int32(*(*uint8)(unsafe.Add(a, uint32(v2+RT*24)+1)))
	if aq6&4 != 0 {
		goto e
	}
	RU = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if 0 <= RU {
		goto ud
	}
ue:
	RV = int32(*(*uint8)(unsafe.Add(a, uint32(W)+26)))
	if RV == 8 {
		goto dC
	}
	aq9 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+27)))
	if aq9 == 0 {
		goto dB
	}
	if RV != 1 {
		goto dC
	}
	ara = int32(*(*uint8)(unsafe.Add(a, uint32(t)+7)))
	if ara&2 != 0 {
		goto uf
	}
	arc = *(*int32)(unsafe.Add(a, uint32(t)+124))
	ard = *(*int32)(unsafe.Add(a, uint32(W)+8))
	jg = arc + ard<<4
ug:
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+8)))
	switch v3 - 7 {
	case 0:
		goto uh
	default:
	case 4:
		goto e
	}
	Sy = int32(1) << (uint(v3) % 32)
	arl = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+9)))
	if arl != 0 {
		nN = Sy
		goto bL
	}
	if v3 == 6 {
		goto ui
	}
	Sz = Sy
uj:
	nN = Sz
bL:
	if nN&256 != 0 {
		goto e
	}
dB:
	arn = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if arn != a9 {
		goto dD
	}
	SA = int32(*(*uint8)(unsafe.Add(a, uint32(W)+24)))
	switch SA - 22 {
	case 0, 9:
		goto dD
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto e
	default:
	}
	if 2 <= uint32(SA-71) {
		goto e
	}
dD:
	if 0 <= Qs {
		vF = Qs
		goto t2
	}
	fR = ja
	nO = a9
	goto bK
t8:
	aqK = int32(*(*uint8)(unsafe.Add(a, uint32(E-4))))
	if 1 < uint32((aqK-23)&255) {
		goto e
	}
	aqL = int32(*(*uint8)(unsafe.Add(a, uint32(E)+25)))
	if aqL == 1 {
		goto uk
	}
	RO = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if RO == 0 {
		goto e
	}
	aqY = *(*int32)(unsafe.Add(a, uint32(jb+RO)))
	nM = aqY
bM:
	if nM&256 != 0 {
		goto e
	}
	aqZ = int32(*(*uint8)(unsafe.Add(a, uint32(E-3))))
	if aqZ != 8 {
		goto e
	}
	RP = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if RP == 0 {
		goto e
	}
	v1 = aH - 36
	RQ = *(*int32)(unsafe.Add(a, uint32(v1)))
	if RQ < 0 {
		goto e
	}
	aq0 = int32(*(*uint8)(unsafe.Add(a, uint32(RP+RQ*24)+1)))
	if aq0&4 != 0 {
		goto e
	}
	RR = E - 28
	RS = *(*int32)(unsafe.Add(a, uint32(aH-24)))
	if RS < 0 {
		goto ul
	}
	aq1 = *(*int32)(unsafe.Add(a, uint32(p)+40))
	aq2 = int32(*(*uint8)(unsafe.Add(a, uint32(aq1+RS<<5)+28)))
	if aq2&12 != 0 {
		goto e
	}
	aI = v1
	W = RR
	goto u
t7:
	aqv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if aqv&1 != 0 {
		goto e
	}
	aqw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+25)))
	if aqw == 1 {
		goto um
	}
	Q9 = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if Q9 == 0 {
		goto e
	}
	aqJ = *(*int32)(unsafe.Add(a, uint32(jb+Q9)))
	nL = aqJ
bN:
	if nL&256 == 0 {
		aI = aH
		W = E
		goto u
	}
	goto e
t5:
	aqp = *(*int32)(unsafe.Add(a, uint32(p)+44))
	vG = aqp + jb
	aqq = int32(*(*uint8)(unsafe.Add(a, uint32(vG)+1)))
	if aqq&1 == 0 {
		aI = aH
		W = E
		goto u
	}
	nK = *(*int32)(unsafe.Add(a, uint32(vG)+20))
	if nK == 0 {
		goto e
	}
	aqr = int32(*(*uint8)(unsafe.Add(a, uint32(vG)+4)))
	if aqr&2 != 0 {
		goto e
	}
	aqs = int32(*(*uint8)(unsafe.Add(a, uint32(nK)+16)))
	if aqs&8 != 0 {
		goto un
	}
	aqt = *(*int32)(unsafe.Add(a, uint32(nK)+272))
	if aqt != 0 {
		goto e
	}
	Qu = 8
uo:
	aqu = *(*int32)(unsafe.Add(a, uint32(Qu+nK)))
	if aqu != 0 {
		goto e
	}
	aI = aH
	W = E
	goto u
t6:
	aqn = int32(*(*uint8)(unsafe.Add(a, uint32(E)+25)))
	if aqn != 8 {
		aI = aH
		W = E
		goto u
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if Qt == 0 {
		goto e
	}
	aqo = int32(*(*uint8)(unsafe.Add(a, uint32(jb+Qt)+1)))
	if aqo&1 != 0 {
		goto e
	}
	aI = aH
	W = E
	goto u
un:
	Qu = 248
	goto uo
um:
	aqx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+7)))
	if aqx&2 != 0 {
		goto up
	}
	aqz = *(*int32)(unsafe.Add(a, uint32(t)+124))
	aqA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jc = aqz + aqA<<4
uq:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+8)))
	switch vH - 7 {
	case 0:
		goto ur
	default:
	case 4:
		goto e
	}
	Q7 = int32(1) << (uint(vH) % 32)
	aqI = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+9)))
	if aqI != 0 {
		nL = Q7
		goto bN
	}
	if vH == 6 {
		goto us
	}
	Q8 = Q7
ut:
	nL = Q8
	goto bN
ur:
	aqB = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+9)))
	if aqB != 0 {
		goto uu
	}
	dW = -2147483520
uv:
	fF = *(*int32)(unsafe.Add(a, uint32(jc)))
	aqC = *(*int32)(unsafe.Add(a, uint32(fF)+24))
	if aqC == 0 {
		goto uw
	}
	aqD = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+8)))
	if aqD&4 != 0 {
		goto ux
	}
	QU = *(*int32)(unsafe.Add(a, uint32(fF)+20))
	if QU == 0 {
		fI = dW
		goto X
	}
	jd = *(*int32)(unsafe.Add(a, uint32(fF)+16))
	vM = 24
	QV = QU * vM
	QW = QV - vM
	aqE = base.I32_div_u_s(QW, vM)
	if aqE&1 != 0 {
		goto uy
	}
	QX = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+8)))
	if QX != 0 {
		goto uz
	}
	QZ = dW
uA:
	vN = QZ
	Q0 = jd + 24
uB:
	if uint32(QW) < 24 {
		fI = vN
		goto X
	}
	fH = Q0
	vO = vN
uC:
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+8))))
	if Q1 != 0 {
		goto uD
	}
	vP = vO
uE:
	Q3 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+32))))
	if Q3 != 0 {
		goto uF
	}
	vQ = vP
uG:
	Q5 = fH + 48
	if Q5 != jd+QV {
		fH = Q5
		vO = vQ
		goto uC
	}
	fI = vQ
X:
	Q6 = fI
uH:
	nL = Q6
	goto bN
up:
	aqy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jc = aqy
	goto uq
uu:
	dW = -1073741696
	goto uv
uw:
	Q6 = dW | 536870912
	goto uH
ux:
	vI = dW | 2097152
	Qv = *(*int32)(unsafe.Add(a, uint32(fF)+20))
	if Qv == 0 {
		fI = vI
		goto X
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(fF)+16))
	Qw = 4
	Qx = Qv << (uint(Qw) % 32)
	Qy = Qx - 16
	Qz = (int32(uint32(Qy)>>(uint(Qw)%32)) + 1) & 3
	if Qz == 0 {
		goto uI
	}
	vK = vJ
	QA = Qz << 4
	QB = vI
uJ:
	QC = int32(*(*uint8)(unsafe.Add(a, uint32(vK+8))))
	if QC != 0 {
		goto uK
	}
	QD = 0
uL:
	QE = QD | QB
	QF = 16
	QG = vK + QF
	QH = QA - QF
	if QH != 0 {
		vK = QG
		QA = QH
		QB = QE
		goto uJ
	}
	QI = QG
	vL = QE
uM:
	if uint32(Qy) < 48 {
		fI = vL
		goto X
	}
	fG = QI
	QJ = vL
uN:
	QK = int32(*(*uint8)(unsafe.Add(a, uint32(fG+56))))
	if QK != 0 {
		goto uO
	}
	QL = 0
uP:
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(fG+40))))
	if QM != 0 {
		goto uQ
	}
	QN = 0
uR:
	QO = int32(*(*uint8)(unsafe.Add(a, uint32(fG+24))))
	if QO != 0 {
		goto uS
	}
	QP = 0
uT:
	QQ = int32(*(*uint8)(unsafe.Add(a, uint32(fG+8))))
	if QQ != 0 {
		goto uU
	}
	QR = 0
uV:
	QS = QL | (QN | (QP | (QR | QJ)))
	QT = fG - -64
	if QT != vJ+Qx {
		fG = QT
		QJ = QS
		goto uN
	}
	fI = QS
	goto X
uI:
	QI = vJ
	vL = vI
	goto uM
uK:
	QD = int32(1024) << (uint(QC) % 32)
	goto uL
uO:
	QL = int32(1024) << (uint(QK) % 32)
	goto uP
uQ:
	QN = int32(1024) << (uint(QM) % 32)
	goto uR
uS:
	QP = int32(1024) << (uint(QO) % 32)
	goto uT
uU:
	QR = int32(1024) << (uint(QQ) % 32)
	goto uV
uy:
	vN = dW
	Q0 = jd
	goto uB
uz:
	aqF = *(*int32)(unsafe.Add(a, uint32(jd)+20))
	if aqF != 0 {
		goto uW
	}
	QY = 4194304
uX:
	QZ = int32(int64(int32(1024)<<(uint(QX)%32))|int64(QY)) | dW
	goto uA
uW:
	QY = 8388608
	goto uX
uD:
	aqG = *(*int32)(unsafe.Add(a, uint32(fH+20)))
	if aqG != 0 {
		goto uY
	}
	Q2 = 4194304
uZ:
	vP = int32(int64(int32(1024)<<(uint(Q1)%32))|int64(Q2)) | vO
	goto uE
uY:
	Q2 = 8388608
	goto uZ
uF:
	aqH = *(*int32)(unsafe.Add(a, uint32(fH+44)))
	if aqH != 0 {
		goto u0
	}
	Q4 = 4194304
u1:
	vQ = int32(int64(int32(1024)<<(uint(Q3)%32))|int64(Q4)) | vP
	goto uG
u0:
	Q4 = 8388608
	goto u1
us:
	Q8 = -2147483584
	goto ut
uk:
	aqM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+7)))
	if aqM&2 != 0 {
		goto u2
	}
	aqO = *(*int32)(unsafe.Add(a, uint32(t)+124))
	aqP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	je = aqO + aqP<<4
u3:
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(je)+8)))
	switch vR - 7 {
	case 0:
		goto u4
	default:
	case 4:
		goto e
	}
	RM = int32(1) << (uint(vR) % 32)
	aqX = int32(*(*uint8)(unsafe.Add(a, uint32(je)+9)))
	if aqX != 0 {
		nM = RM
		goto bM
	}
	if vR == 6 {
		goto u5
	}
	RN = RM
u6:
	nM = RN
	goto bM
u4:
	aqQ = int32(*(*uint8)(unsafe.Add(a, uint32(je)+9)))
	if aqQ != 0 {
		goto u7
	}
	dX = -2147483520
u8:
	fJ = *(*int32)(unsafe.Add(a, uint32(je)))
	aqR = *(*int32)(unsafe.Add(a, uint32(fJ)+24))
	if aqR == 0 {
		goto u9
	}
	aqS = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+8)))
	if aqS&4 != 0 {
		goto va
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(fJ)+20))
	if Rz == 0 {
		fM = dX
		goto Y
	}
	jf = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	vW = 24
	RA = Rz * vW
	RB = RA - vW
	aqT = base.I32_div_u_s(RB, vW)
	if aqT&1 != 0 {
		goto vb
	}
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+8)))
	if RC != 0 {
		goto vc
	}
	RE = dX
vd:
	vX = RE
	RF = jf + 24
ve:
	if uint32(RB) < 24 {
		fM = vX
		goto Y
	}
	fL = RF
	vY = vX
vf:
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(fL+8))))
	if RG != 0 {
		goto vg
	}
	vZ = vY
vh:
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(fL+32))))
	if RI != 0 {
		goto vi
	}
	v0 = vZ
vj:
	RK = fL + 48
	if RK != jf+RA {
		fL = RK
		vY = v0
		goto vf
	}
	fM = v0
Y:
	RL = fM
vk:
	nM = RL
	goto bM
u2:
	aqN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	je = aqN
	goto u3
u7:
	dX = -1073741696
	goto u8
u9:
	RL = dX | 536870912
	goto vk
va:
	vS = dX | 2097152
	Ra = *(*int32)(unsafe.Add(a, uint32(fJ)+20))
	if Ra == 0 {
		fM = vS
		goto Y
	}
	vT = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	Rb = 4
	Rc = Ra << (uint(Rb) % 32)
	Rd = Rc - 16
	Re = (int32(uint32(Rd)>>(uint(Rb)%32)) + 1) & 3
	if Re == 0 {
		goto vl
	}
	vU = vT
	Rf = Re << 4
	Rg = vS
vm:
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(vU+8))))
	if Rh != 0 {
		goto vn
	}
	Ri = 0
vo:
	Rj = Ri | Rg
	Rk = 16
	Rl = vU + Rk
	Rm = Rf - Rk
	if Rm != 0 {
		vU = Rl
		Rf = Rm
		Rg = Rj
		goto vm
	}
	Rn = Rl
	vV = Rj
vp:
	if uint32(Rd) < 48 {
		fM = vV
		goto Y
	}
	fK = Rn
	Ro = vV
vq:
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(fK+56))))
	if Rp != 0 {
		goto vr
	}
	Rq = 0
vs:
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(fK+40))))
	if Rr != 0 {
		goto vt
	}
	Rs = 0
vu:
	Rt = int32(*(*uint8)(unsafe.Add(a, uint32(fK+24))))
	if Rt != 0 {
		goto vv
	}
	Ru = 0
vw:
	Rv = int32(*(*uint8)(unsafe.Add(a, uint32(fK+8))))
	if Rv != 0 {
		goto vx
	}
	Rw = 0
vy:
	Rx = Rq | (Rs | (Ru | (Rw | Ro)))
	Ry = fK - -64
	if Ry != vT+Rc {
		fK = Ry
		Ro = Rx
		goto vq
	}
	fM = Rx
	goto Y
vl:
	Rn = vT
	vV = vS
	goto vp
vn:
	Ri = int32(1024) << (uint(Rh) % 32)
	goto vo
vr:
	Rq = int32(1024) << (uint(Rp) % 32)
	goto vs
vt:
	Rs = int32(1024) << (uint(Rr) % 32)
	goto vu
vv:
	Ru = int32(1024) << (uint(Rt) % 32)
	goto vw
vx:
	Rw = int32(1024) << (uint(Rv) % 32)
	goto vy
vb:
	vX = dX
	RF = jf
	goto ve
vc:
	aqU = *(*int32)(unsafe.Add(a, uint32(jf)+20))
	if aqU != 0 {
		goto vz
	}
	RD = 4194304
vA:
	RE = int32(int64(int32(1024)<<(uint(RC)%32))|int64(RD)) | dX
	goto vd
vz:
	RD = 8388608
	goto vA
vg:
	aqV = *(*int32)(unsafe.Add(a, uint32(fL+20)))
	if aqV != 0 {
		goto vB
	}
	RH = 4194304
vC:
	vZ = int32(int64(int32(1024)<<(uint(RG)%32))|int64(RH)) | vY
	goto vh
vB:
	RH = 8388608
	goto vC
vi:
	aqW = *(*int32)(unsafe.Add(a, uint32(fL+44)))
	if aqW != 0 {
		goto vD
	}
	RJ = 4194304
vE:
	v0 = int32(int64(int32(1024)<<(uint(RI)%32))|int64(RJ)) | vZ
	goto vj
vD:
	RJ = 8388608
	goto vE
u5:
	RN = -2147483584
	goto u6
ul:
	aI = v1
	W = RR
	goto u
ud:
	aq7 = *(*int32)(unsafe.Add(a, uint32(p)+40))
	aq8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq7+RU<<5)+28)))
	if aq8&12 != 0 {
		goto e
	}
	goto ue
dC:
	arm = *(*int32)(unsafe.Add(a, uint32(jb+v2)))
	nN = arm
	goto bL
uh:
	are = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+9)))
	if are != 0 {
		goto vF
	}
	dY = -2147483520
vG:
	fN = *(*int32)(unsafe.Add(a, uint32(jg)))
	arf = *(*int32)(unsafe.Add(a, uint32(fN)+24))
	if arf == 0 {
		goto vH
	}
	arg = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+8)))
	if arg&4 != 0 {
		goto vI
	}
	Sl = *(*int32)(unsafe.Add(a, uint32(fN)+20))
	if Sl == 0 {
		fQ = dY
		goto Z
	}
	jh = *(*int32)(unsafe.Add(a, uint32(fN)+16))
	v8 = 24
	Sm = Sl * v8
	Sn = Sm - v8
	arh = base.I32_div_u_s(Sn, v8)
	if arh&1 != 0 {
		goto vJ
	}
	So = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+8)))
	if So != 0 {
		goto vK
	}
	Sq = dY
vL:
	v9 = Sq
	Sr = jh + 24
vM:
	if uint32(Sn) < 24 {
		fQ = v9
		goto Z
	}
	fP = Sr
	wa = v9
vN:
	Ss = int32(*(*uint8)(unsafe.Add(a, uint32(fP+8))))
	if Ss != 0 {
		goto vO
	}
	wb = wa
vP:
	Su = int32(*(*uint8)(unsafe.Add(a, uint32(fP+32))))
	if Su != 0 {
		goto vQ
	}
	wc = wb
vR:
	Sw = fP + 48
	if Sw != jh+Sm {
		fP = Sw
		wa = wc
		goto vN
	}
	fQ = wc
Z:
	Sx = fQ
vS:
	nN = Sx
	goto bL
uf:
	arb = *(*int32)(unsafe.Add(a, uint32(W)+8))
	jg = arb
	goto ug
vF:
	dY = -1073741696
	goto vG
vH:
	Sx = dY | 536870912
	goto vS
vI:
	v4 = dY | 2097152
	RW = *(*int32)(unsafe.Add(a, uint32(fN)+20))
	if RW == 0 {
		fQ = v4
		goto Z
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(fN)+16))
	RX = 4
	RY = RW << (uint(RX) % 32)
	RZ = RY - 16
	R0 = (int32(uint32(RZ)>>(uint(RX)%32)) + 1) & 3
	if R0 == 0 {
		goto vT
	}
	v6 = v5
	R1 = R0 << 4
	R2 = v4
vU:
	R3 = int32(*(*uint8)(unsafe.Add(a, uint32(v6+8))))
	if R3 != 0 {
		goto vV
	}
	R4 = 0
vW:
	R5 = R4 | R2
	R6 = 16
	R7 = v6 + R6
	R8 = R1 - R6
	if R8 != 0 {
		v6 = R7
		R1 = R8
		R2 = R5
		goto vU
	}
	R9 = R7
	v7 = R5
vX:
	if uint32(RZ) < 48 {
		fQ = v7
		goto Z
	}
	fO = R9
	Sa = v7
vY:
	Sb = int32(*(*uint8)(unsafe.Add(a, uint32(fO+56))))
	if Sb != 0 {
		goto vZ
	}
	Sc = 0
v0:
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(fO+40))))
	if Sd != 0 {
		goto v1
	}
	Se = 0
v2:
	Sf = int32(*(*uint8)(unsafe.Add(a, uint32(fO+24))))
	if Sf != 0 {
		goto v3
	}
	Sg = 0
v4:
	Sh = int32(*(*uint8)(unsafe.Add(a, uint32(fO+8))))
	if Sh != 0 {
		goto v5
	}
	Si = 0
v6:
	Sj = Sc | (Se | (Sg | (Si | Sa)))
	Sk = fO - -64
	if Sk != v5+RY {
		fO = Sk
		Sa = Sj
		goto vY
	}
	fQ = Sj
	goto Z
vT:
	R9 = v5
	v7 = v4
	goto vX
vV:
	R4 = int32(1024) << (uint(R3) % 32)
	goto vW
vZ:
	Sc = int32(1024) << (uint(Sb) % 32)
	goto v0
v1:
	Se = int32(1024) << (uint(Sd) % 32)
	goto v2
v3:
	Sg = int32(1024) << (uint(Sf) % 32)
	goto v4
v5:
	Si = int32(1024) << (uint(Sh) % 32)
	goto v6
vJ:
	v9 = dY
	Sr = jh
	goto vM
vK:
	ari = *(*int32)(unsafe.Add(a, uint32(jh)+20))
	if ari != 0 {
		goto v7
	}
	Sp = 4194304
v8:
	Sq = int32(int64(int32(1024)<<(uint(So)%32))|int64(Sp)) | dY
	goto vL
v7:
	Sp = 8388608
	goto v8
vO:
	arj = *(*int32)(unsafe.Add(a, uint32(fP+20)))
	if arj != 0 {
		goto v9
	}
	St = 4194304
wa:
	wb = int32(int64(int32(1024)<<(uint(Ss)%32))|int64(St)) | wa
	goto vP
v9:
	St = 8388608
	goto wa
vQ:
	ark = *(*int32)(unsafe.Add(a, uint32(fP+44)))
	if ark != 0 {
		goto wb
	}
	Sv = 4194304
wc:
	wc = int32(int64(int32(1024)<<(uint(Su)%32))|int64(Sv)) | wb
	goto vR
wb:
	Sv = 8388608
	goto wc
ui:
	Sz = -2147483584
	goto uj
t9:
	SC = a9
	goto ua
wd:
	jk = by
	jl = ji
	goto bJ
tH:
	art = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	if art == SL {
		goto we
	}
	SM = 32
wf:
	SN = SM
	goto tI
we:
	SM = 28
	goto wf
t:
	if 0 <= SO {
		wd = SO
		ci = by
		aJ = cj
		goto tG
	}
	goto wd
tJ:
	arv = int32(*(*uint8)(unsafe.Add(a, uint32(SP-4))))
	SR = arv - 23
	if 9 < uint32(SR) {
		by = ci
		cj = aJ
		goto t
	}
	if int32(1)<<(uint(SR)%32)&515 == 0 {
		by = ci
		cj = aJ
		goto t
	}
	if fS != we {
		by = ci
		cj = aJ
		goto t
	}
	SS = *(*int32)(unsafe.Add(a, uint32(jj-36)))
	if 0 <= SS {
		SU = SS
		goto tK
	}
	by = ci
	cj = aJ
	goto t
tL:
	if uint32(wf) <= uint32(int32(uint32(aJ)>>4)&3) {
		by = ci
		cj = aJ
		goto t
	}
	nQ = aJ&-49 | wf<<4
	goto tM
tN:
	nR = c4
	jm = 0
	jn = ai + 60
wg:
	SY = *(*int32)(unsafe.Add(a, uint32(nR)))
	if jm != SY {
		goto wh
	}
wi:
	S0 = *(*int32)(unsafe.Add(a, uint32(nR+4)))
	if jm+1 != S0 {
		goto wj
	}
wk:
	S1 = jm + 2
	if S1 != aj&2147483646 {
		nR = nR + 8
		jm = S1
		jn = jn - -64
		goto wg
	}
	if aj&1 == 0 {
		goto ax
	}
	nS = jm + 2
	goto tO
wh:
	SZ = jn - 32
	ary = int32(*(*uint8)(unsafe.Add(a, uint32(SZ))))
	arz = int32(*(*uint8)(unsafe.Add(a, uint32(ai+SY<<5)+28)))
	arA = ary&207 | arz&48
	*(*uint8)(unsafe.Add(a, uint32(SZ))) = uint8(arA)
	goto wi
wj:
	arB = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	arC = int32(*(*uint8)(unsafe.Add(a, uint32(ai+S0<<5)+28)))
	arD = arB&207 | arC&48
	*(*uint8)(unsafe.Add(a, uint32(jn))) = uint8(arD)
	goto wk
on:
	S8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if S8 == 0 {
		goto dE
	}
	S9 = *(*int32)(unsafe.Add(a, uint32(S8)+4))
	if S9 == 0 {
		goto dE
	}
	wk = 16
	*(*int32)(unsafe.Add(a, uint32(dZ)+20)) = wj + wk
	*(*int32)(unsafe.Add(a, uint32(dZ)+16)) = S9 + wk
	arN = Fn27967(m, ck, 8561973, dZ+wk)
	a = m.M
	arO = m.ExcPending
	if arO != 0 {
		goto a
	}
	goto cS
dE:
	arP = Fn27971(m, wj+16, ck)
	a = m.M
	arQ = m.ExcPending
	if arQ != 0 {
		goto a
	}
	goto cS
op:
	ar3 = int32(*(*uint8)(unsafe.Add(a, uint32(Tb+28))))
	if ar3&2 != 0 {
		goto wl
	}
	Tc = 9300114
wm:
	ar4 = Fn27978(m, Tc, 2, 1, ck)
	a = m.M
	ar5 = m.ExcPending
	if ar5 != 0 {
		goto a
	}
	ar6 = *(*int32)(unsafe.Add(a, uint32(p)+40))
	ar7 = *(*int32)(unsafe.Add(a, uint32(ar6+jp+4)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ar7
	ar8 = Fn27967(m, ck, 8953433, dZ)
	a = m.M
	ar9 = m.ExcPending
	if ar9 != 0 {
		goto a
	}
	goto oq
wl:
	Tc = 9227880
	goto wm
}
func Fn11874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, l, n, o, f, p, g, q, r int32
	var s, t, u int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = b + 12
	d = b + 8
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	e = base.I32_ctz(l0)
	if 14 < uint32(e) {
		goto a
	}
	if int32(1)<<(uint(e)%32)&30671 == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if i != 0 {
		goto c
	}
	l = Fn10023(m)
	a = m.M
	if l == 0 {
		goto a
	}
	n = Fn10031(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = Fn10032(m)
	a = m.M
	f = o
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11871(m, l0, s, t, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	goto e
a:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto b
c:
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	f = k
	goto d
f:
	return
}
func Fn24649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j3, rK, b, ca, fr, rL, j4, j5, rM, rN, j6, ik, rO, rP, j7, j8 int32
	var rQ, il, rR, rS, j9, rT, im, rU, rV, ka, rW, rX, in, io, kb, rY int32
	var kc, kd, ke, kf, ip, rZ, kg, iq, kh, O, r0, i, r1, r2, r3, ki int32
	var kj, j, r4, r5, kk, kl, r6, r7, km, ir, is, r8, r9, sa, sb, sc int32
	var it, sd, se, sf, sg, sh, si, sj, sk, kn, sl, sm, sn, so, sp, sq int32
	var sr, iu, ss, st, su, ko, fs, sv, sw, sx, sy, sz, sA, sB, sC, kp int32
	var sD, L, sE, cb, kq, cc, iv, sF, sG, sH, sI, sJ, sK, sL, sM, sN int32
	var sO, sP, sQ, kr, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2 int32
	var s3, ks, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, kt int32
	var th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, ku, tu, tv int32
	var tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, kv, tH, tI, tJ, tK int32
	var tL, tM, tN, tO, tP, tQ, tR, tS, tT, kw, tU, tV, tW, tX, tY, tZ int32
	var t0, t1, t2, t3, t4, t5, t6, bj, t7, t8, t9, ua, ub, f4, uc, ud int32
	var ue, uf, f5, ug, uh, ui, uj, gM, uk, ul, um, kx, ky, iw, un, uo int32
	var up, kz, uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD int32
	var uE, uF, uG, uH, gN, uI, uJ, kA, uK, uL, uM, uN, uO, uP, uQ, uR int32
	var kB, uS, uT, uU, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, gO, u9, va, kC, vb, vc, vd, ve, vf, vg, vh, vi, kD, vj int32
	var vk, kE, kF, kG, kH, aO, vl, vm, ix, vn, vo, iy, cd, vp, vq, kI int32
	var kJ, vr, vs, kK, kL, vt, iz, vu, kM, iA, kN, f6, vv, vw, vx, N int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, P, Q, vy int32
	var k1, vz, vA, f7, vB, iB, k2, iC, vC, iD, vD, iE, vE, vF, k3, vG int32
	var vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW int32
	var vX, vY, k4, k5, k6, k7, k8, iF, vZ, v0, v1, v2, k9, v3, la, lb int32
	var v4, v5, iG, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi int32
	var lc, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ld, ww int32
	var wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, le, wJ, wK, wL int32
	var wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, lf, wW, wX, wY, wZ, w0 int32
	var w1, w2, w3, w4, w5, w6, w7, w8, lg, w9, xa, xb, xc, xd, xe, xf int32
	var xg, xh, xi, xj, xk, xl, xm, xn, lh, ce, aj, xo, li, lj, xp, xq int32
	var xr, xs, xt, lk, ll, xu, xv, xw, xx, xy, lm, ln, xz, xA, xB, xC int32
	var xD, lo, lp, xE, xF, xG, xH, xI, lq, lr, xJ, xK, xL, xM, ls, xN int32
	var cf, cg, ch, xO, xP, xQ, xR, xS, f8, iH, lt, xT, xU, xV, xW, xX int32
	var lu, xY, xZ, x0, x1, x2, f9, iI, lv, x3, x4, x5, x6, x7, iJ, aP int32
	var x8, x9, ya, yb, gP, ci, cj, lw, aX, yc, aY, yd, lx, ye, yf, yg int32
	var yh, yi, yj, yk, yl, ly, gQ, ym, lz, yn, yo, yp, yq, yr, ys, yt int32
	var yu, yv, yw, lA, ft, lB, ga, lC, lD, iK, yx, gR, lE, gS, lF, yy int32
	var lG, lH, lI, t, bk, bl, lJ, gT, lK, yz, yA, yB, lL, lM, yC, yD int32
	var yE, yF, yG, yH, yI, yJ, yK, yL, lN, fu, lO, gb, lP, lQ, iL, yM int32
	var gU, lR, gV, lS, yN, lT, lU, lV, u, bm, bn, lW, gW, lX, yO, yP int32
	var yQ, lY, lZ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3 int32
	var gX, y4, y5, l5, y6, y7, y8, y9, za, zb, zc, zd, l6, ze, zf, zg int32
	var zh, zi, zj, zk, zl, zm, zn, zo, zp, zq, gY, zr, zs, l7, zt, zu int32
	var zv, zw, zx, zy, zz, zA, l8, zB, zC, zD, zE, zF, zG, zH, zI, zJ int32
	var zK, zL, l9, zM, gZ, zN, zO, ma, zP, zQ, zR, zS, zT, zU, zV, zW int32
	var zX, mb, mc, md, fv, me, gc, mf, mg, iM, zY, g0, mh, g1, mi, zZ int32
	var mj, mk, ml, v, bo, bp, mm, g2, mn, z0, z1, z2, mo, mp, z3, z4 int32
	var z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, mq, Ae, g3, Af, Ag, mr, Ah int32
	var Ai, Aj, Ak, Al, Am, An, Ao, Ap, ms, mt, mu, fw, mv, gd, mw, mx int32
	var iN, Aq, g4, my, g5, mz, Ar, mA, mB, mC, w, bq, br, mD, g6, mE int32
	var As, At, Au, mF, aQ, aZ, mG, g7, Av, Aw, Ax, Ay, Az, AA, AB, AC int32
	var AD, AE, AF, AG, AH, g8, AI, AJ, mH, AK, AL, AM, AN, AO, AP, AQ int32
	var AR, aR, a0, mI, AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, A2, A3 int32
	var g9, A4, A5, mJ, A6, A7, A8, A9, Ba, Bb, mK, Bc, Bd, ha, iO, mL int32
	var fx, mM, ge, mN, mO, iP, Be, hb, mP, hc, mQ, Bf, mR, mS, mT, x int32
	var bs, bt, mU, hd, mV, Bg, Bh, Bi, mW, mX, fy, mY, gf, mZ, m0, iQ int32
	var Bj, he, m1, hf, m2, Bk, m3, m4, m5, y, bu, bv, m6, hg, m7, Bl int32
	var Bm, Bn, m8, Bo, Bp, Bq, Br, Bs, Bt, iR, Bu, iS, Bv, Bw, Bx, By int32
	var hh, Bz, BA, m9, BB, BC, BD, BE, BF, BG, BH, BI, na, BJ, BK, BL int32
	var BM, BN, hi, BO, BP, nb, BQ, BR, BS, BT, BU, BV, BW, BX, BY, nc int32
	var fz, nd, gg, ne, nf, iT, BZ, hj, ng, hk, nh, B0, ni, nj, nk, z int32
	var bw, bx, nl, hl, nm, B1, B2, B3, nn, no, B4, B5, B6, B7, B8, hm int32
	var B9, Ca, np, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, nq, fA, nr, gh int32
	var ns, nt, iU, Ck, hn, nu, ho, nv, Cl, nw, nx, ny, A, by, bz, nz int32
	var hp, nA, Cm, Cn, Co, nB, nC, Cp, Cq, Cr, Cs, Ct, Cu, Cv, Cw, Cx int32
	var Cy, Cz, CA, CB, hq, CC, CD, nD, CE, CF, CG, CH, CI, CJ, CK, CL int32
	var nE, CM, CN, CO, CP, CQ, CR, CS, CT, CU, CV, CW, nF, CX, hr, CY int32
	var CZ, nG, C0, C1, C2, C3, C4, C5, C6, C7, C8, nH, nI, nJ, fB, nK int32
	var gi, nL, nM, iV, C9, hs, nN, ht, nO, Da, nP, nQ, nR, B, bA, bB int32
	var nS, hu, nT, Db, Dc, Dd, nU, nV, De, Df, Dg, Dh, Di, Dj, Dk, Dl int32
	var Dm, Dn, Do, nW, Dp, hv, Dq, Dr, nX, Ds, Dt, Du, Dv, Dw, Dx, Dy int32
	var Dz, DA, nY, nZ, n0, fC, n1, gj, n2, n3, iW, DB, hw, n4, hx, n5 int32
	var DC, n6, n7, n8, C, bC, bD, n9, hy, oa, DD, DE, DF, ob, oc, DG int32
	var DH, DI, DJ, DK, DL, DM, DN, DO, DP, DQ, od, DR, hz, DS, DT, oe int32
	var DU, DV, DW, DX, DY, DZ, D0, D1, D2, of, og, oh, fD, oi, gk, oj int32
	var ok, iX, D3, hA, ol, hB, om, D4, on, oo, op, D, bE, bF, oq, hC int32
	var or, D5, D6, D7, os, ot, D8, D9, Ea, Eb, Ec, Ed, Ee, Ef, Eg, Eh int32
	var Ei, Ej, Ek, hD, El, Em, ou, En, Eo, Ep, Eq, Er, Es, Et, Eu, ov int32
	var Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, ow, EG, hE, EH, EI int32
	var ox, EJ, EK, EL, EM, EN, EO, EP, EQ, ER, oy, aS, am, an, ao, fE int32
	var fF, oz, oA, fG, oB, gl, oC, oD, iY, ES, hF, oE, hG, oF, ET, oG int32
	var oH, oI, E, bG, bH, oJ, hH, oK, EU, EV, EW, oL, a1, aT, ck, EX int32
	var EY, oM, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa, oN, Fb int32
	var Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, oO, Fn, Fo, Fp, Fq int32
	var Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, oP, oQ, fH, oR, gm, oS, oT int32
	var iZ, FA, hI, oU, hJ, oV, FB, oW, oX, oY, F, bI, bJ, oZ, hK, o0 int32
	var FC, FD, FE, o1, a2, aU, o2, FF, FG, FH, FI, FJ, FK, FL, FM, FN int32
	var FO, FP, FQ, FR, o3, o4, fI, o5, gn, o6, o7, i0, FS, hL, o8, hM int32
	var o9, FT, pa, pb, pc, G, bK, bL, pd, hN, pe, FU, FV, FW, pf, a3 int32
	var aV, pg, FX, FY, FZ, F0, F1, F2, F3, F4, F5, F6, F7, F8, F9, ph int32
	var pi, fJ, pj, gp, pk, pl, i1, Ga, hO, pm, hP, pn, Gb, po, pp, pq int32
	var H, bM, bN, pr, hQ, ps, Gc, Gd, Ge, pt, ap, ak, aq, al, pu, Gf int32
	var Gg, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, pv, pw, fK, px int32
	var gq, py, pz, i2, Gs, hR, pA, hS, pB, Gt, pC, pD, pE, I, bO, bP int32
	var pF, hT, pG, Gu, Gv, Gw, pH, pI, Gx, Gy, Gz, GA, GB, GC, GD, GE int32
	var GF, GG, GH, GI, GJ, pJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, GT int32
	var GU, GV, GW, i3, i4, pK, fL, pL, gr, pM, pN, i5, GX, hU, pO, hV int32
	var pP, GY, pQ, pR, pS, J, bQ, bR, pT, hW, pU, GZ, G1, G2, pV, pW int32
	var fM, pX, gs, pY, pZ, i6, G3, hX, p0, hY, p1, G4, p2, p3, p4, K int32
	var bS, bT, p5, hZ, p6, G5, G6, G7, p7, G8, G9, Ha, Hb, Hc, Hd, He int32
	var cl, Hf, i7, p8, Hg, p9, i8, i9, qa, Hh, Hi, Hj, qb, Hk, Hl, cm int32
	var Hm, ja, qc, Hn, qd, jb, jc, qe, Ho, Hp, Hq, qf, Hr, Hs, cn, Ht int32
	var jd, qg, Hu, qh, je, jf, qi, Hv, Hw, Hx, qj, Hy, qk, ql, qm, Hz int32
	var c, HA, R, S, HB, qn, jg, jh, qo, HC, HD, HE, qp, HF, HG, d int32
	var HH, T, U, HI, qq, ji, jj, qr, HJ, HK, HL, qs, HM, HN, e, HO int32
	var V, W, HP, qt, jk, jl, qu, HQ, HR, HS, qv, HT, HU, f, HV, X int32
	var Y, HW, qw, jm, jn, qx, HX, HY, HZ, qy, H0, qz, H1, g, H2, Z int32
	var aa, H3, qA, jo, jp, qB, H4, H5, H6, qC, H7, H8, h, H9, ab, ac int32
	var Ia, qD, jq, jr, qE, Ib, Ic, Id, qF, Ie, qG, co, a4, ar, cp, cq int32
	var cr, cs, ct, cu, cv, cw, gt, cx, cy, gu, cz, cA, cB, cC, cD, fN int32
	var cE, cF, cG, cH, cI, cJ, If, k, Ig, bU, bV, Ih, qH, js, jt, qI int32
	var Ii, Ij, Ik, qJ, Il, cK, a5, as, cL, gv, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, gw, fO, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, Im, l int32
	var In, bW, bX, Io, qK, ju, jv, qL, Ip, Iq, Ir, qM, Is, qN, qO, c4 int32
	var a6, at, gx, fP, c5, c6, c7, c8, gy, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, It, n, Iu, bY, bZ, Iv, qP, jw, jx, qQ int32
	var Iw, Ix, Iy, qR, Iz, dm, a7, au, fQ, gz, dn, do, dp, dq, dr, ds int32
	var gA, dt, du, dv, dw, dx, dy, dz, dA, dB, IA, o, IB, b0, b1, IC int32
	var qS, jy, jz, qT, ID, IE, IF, qU, IG, qV, qW, dC, a8, av, fR, dD int32
	var dE, gB, dF, dG, dH, gC, dI, dJ, dK, dL, dM, dN, dO, dP, IH, p int32
	var II, b2, b3, IJ, qX, jA, jB, qY, IK, IL, IM, qZ, IN, dQ, a9, aw int32
	var gD, dR, fS, dS, dT, dU, gE, dV, dW, dX, dY, dZ, d0, d1, IO, q int32
	var IP, b4, b5, IQ, q0, jC, jD, q1, IR, IS, IT, q2, IU, q3, q4, d2 int32
	var ba, ax, fT, gF, gG, d3, d4, d5, d6, d7, d8, d9, ea, eb, IV, r int32
	var IW, b6, b7, IX, q5, jE, jF, q6, IY, IZ, I0, q7, I1, ec, bb, ay int32
	var fU, ed, ee, ef, eg, eh, ei, ej, ek, el, I2, s, I3, b8, b9, I4 int32
	var q8, jG, jH, q9, I5, I6, I7, ra, I8, rb, rc, ad, bc, az, em, en int32
	var eo, ep, eq, er, es, et, I9, eu, Ja, jI, rd, Jb, re, jJ, jK, rf int32
	var Jc, Jd, Je, rg, Jf, ae, bd, aA, ev, ew, ex, ey, ez, eA, eB, eC int32
	var Jg, eD, Jh, jL, rh, Ji, ri, jM, jN, rj, Jj, Jk, Jl, rk, Jm, af int32
	var be, aB, eE, eF, eG, eH, eI, eJ, eK, eL, Jn, aC, Jo, h0, rl, h1 int32
	var Jp, rm, jO, jP, rn, Jq, Jr, Js, ro, Jt, ag, bf, aD, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, Ju, aE, Jv, h2, rp, h3, Jw, rq, jQ, jR, rr int32
	var Jx, Jy, Jz, rs, JA, ah, bg, aF, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var JB, aG, JC, h4, rt, h5, JD, ru, jS, jT, rv, JE, JF, JG, rw, JH int32
	var ai, bh, aH, e2, e3, e4, e5, e6, e7, e8, e9, JI, aI, JJ, h6, rx int32
	var h7, JK, ry, jU, jV, rz, JL, JM, JN, rA, JO, aJ, fa, aK, fb, fc int32
	var fd, fe, ff, fg, fh, fi, JP, aL, JQ, h8, rB, h9, JR, rC, jW, jX int32
	var rD, JS, JT, JU, rE, JV, bi, gH, aM, fj, fk, fl, fm, fn, fo, fp int32
	var fq, JW, aN, JX, ia, rF, ib, JY, rG, jY, jZ, rH, JZ, J0, J1, rI int32
	var J2, aW, fV, fW, fX, fY, fZ, f0, f1, f2, J3, J4, f3, ic, id, ie int32
	var ig, ih, ii, ij, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, gI, gJ, gK int32
	var gL, Ke, Kf, j0, j1, j2, Kg, Kh, Ki, Kj, rJ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r6, sg, sn, t9, ud, uh, ul, uQ, vh, vM, vO, v4, xr, xw, xB, xG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xL, xU, xW, x4, x6, yA, yP, zc, zz, zV, z1, An, At, AQ, Bc, Bh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bm, BH, BW, B2, Ch, Cn, CK, C6, Dc, Dy, DE, D0, D6, Et, EP, EV
	_, _, _, _, _, _, _, _ = FD, FV, Gd, Gv, G1, G6, Ke, Ki
	j3 = 0
	rK = m.G0
	b = rK - 800
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = j3
	ca = l0 + 4
	base.MemoryFill(m, ca, j3, int32(160))
	fr = l0 + 164
	Fn26696(m, fr)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	j4 = 0
	base.MemoryFill(m, l0+228, j4, int32(88))
	j5 = l0 + 416
	base.MemoryFill(m, j5, j4, int32(76))
	Fn25597(m, l0+316, l1)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	rN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if rN <= 0 {
		goto aK
	}
	rJ = b
aL:
	m.G0 = rJ + 800
	return
a:
	return
aK:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 23938436
	ik = b + 296
	Fn26436(m, ik, 15835, 15836, j6, l3)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	rP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < rP {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ik
	*(*int32)(unsafe.Add(a, uint32(ik)+16)) = 15819
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = j8
	rQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if rQ <= j8 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 0
h:
	ka = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(ka)
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 476
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 8
	rW = Fn27066(m, b+508, 15819, 15836, l3)
	a = m.M
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	in = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+668)) = uint16(in)
	io = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = io
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = kb
	*(*uint16)(unsafe.Add(a, uint32(b)+600)) = uint16(in)
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = io
	*(*uint16)(unsafe.Add(a, uint32(b)+536)) = uint16(in)
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = io
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch rY {
	case 0:
		iq = 9357320
		goto m
	case 1:
		goto aP
	case 2:
		goto aQ
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = j7
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = j7
	goto h
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = il
	*(*int32)(unsafe.Add(a, uint32(il)+16)) = 15819
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = j9
	rT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j9 < rT {
		goto h
	}
	im = b + 408
	Fn26436(m, im, 15835, 15836, 0, l3)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	rV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < rV {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = im
	*(*int32)(unsafe.Add(a, uint32(im)+16)) = 15819
	goto h
aN:
	il = b + 352
	Fn26436(m, il, 15835, 15836, 0, l3)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	rS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if rS <= 0 {
		goto aR
	}
	goto aO
ad:
	O = Fn26851(m, kb, kh, l3)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	i = Fn26859(m, O, 23937728, 0, l3)
	a = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r2 <= 0 {
		goto aS
	}
	j0 = b
	j1 = i
	j2 = O
aT:
	if j1 != 0 {
		goto aU
	}
aV:
	if j2 != 0 {
		goto aW
	}
ae:
	Ki = Fn24655(m, j0+288)
	a = m.M
	Kj = m.ExcPending
	if Kj != 0 {
		goto a
	}
	rJ = j0
	goto aL
m:
	kh = iq
	goto ad
aP:
	iq = l1 + 19
	goto m
aQ:
	kc = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+8))
	if kd != 0 {
		iq = kd
		goto m
	}
	ke = 9357320
	kf = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	if kf != 0 {
		goto aX
	}
	ip = ke
aY:
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	if rZ == 64 {
		goto aZ
	}
	kg = ip
a0:
	kh = kg
	goto ad
aX:
	ip = kf
	goto aY
aZ:
	kg = ke
	goto a0
aS:
	if l2 != 0 {
		goto a1
	}
	kj = 23938063
a2:
	j = Fn26705(m, b+224, kj, -1)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if r5&1 != 0 {
		goto n
	}
	kk = b + 596
a3:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = b + 745
	*(*uint16)(unsafe.Add(a, uint32(b)+744)) = uint16(kl)
	r6 = Fn25470(m, b+736, j, l3)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	km = *(*int32)(unsafe.Add(a, uint32(l3)))
	if km <= 0 {
		goto a4
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+744)))
	if sz == 0 {
		gI = b
		gJ = j
		gK = i
		gL = O
		goto i
	}
	sA = *(*int32)(unsafe.Add(a, uint32(b)+736))
	Fn25474(m, sA)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	gI = b
	gJ = j
	gK = i
	gL = O
i:
	Ke = Fn26714(m, gJ)
	a = m.M
	Kf = m.ExcPending
	if Kf != 0 {
		goto a
	}
	j0 = gI
	j1 = gK
	j2 = gL
	goto aT
n:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+168)) = uint16(kp)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 169
	sD = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sD
	L = Fn25472(m, 452)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	if L == 0 {
		goto a5
	}
	cb = 2
	*(*uint16)(unsafe.Add(a, uint32(L)+8)) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(L))) = 7
	*(*uint16)(unsafe.Add(a, uint32(L)+392)) = uint16(cb)
	*(*uint16)(unsafe.Add(a, uint32(L)+328)) = uint16(cb)
	*(*uint16)(unsafe.Add(a, uint32(L)+264)) = uint16(cb)
	*(*uint16)(unsafe.Add(a, uint32(L)+200)) = uint16(cb)
	*(*uint16)(unsafe.Add(a, uint32(L)+136)) = uint16(cb)
	*(*uint16)(unsafe.Add(a, uint32(L)+72)) = uint16(cb)
	kq = L + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = kq
	cc = 24309316
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(L)+388)) = cc
	*(*int32)(unsafe.Add(a, uint32(L)+324)) = cc
	*(*int32)(unsafe.Add(a, uint32(L)+260)) = cc
	*(*int32)(unsafe.Add(a, uint32(L)+196)) = cc
	*(*int32)(unsafe.Add(a, uint32(L)+132)) = cc
	*(*int32)(unsafe.Add(a, uint32(L)+68)) = cc
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iv
	sF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(sF))) = uint8(iv)
	sG = Fn25464(m, b+160, 23937762, -1, b+156)
	a = m.M
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	sI = Fn25467(m, sG, 47, b+156)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	sK = Fn25464(m, sI, 23937776, -1, b+156)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	sM = Fn25467(m, sK, 47, b+156)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	sO = Fn25464(m, sM, 23937783, -1, b+156)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	Fn24650(m, kq, iv, b+288, sO, b+156)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kr
	sR = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	sS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(sS))) = uint8(kr)
	sT = Fn25464(m, b+160, 23937762, -1, b+156)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	sV = Fn25467(m, sT, 47, b+156)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	sX = Fn25464(m, sV, 23937776, -1, b+156)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	sZ = Fn25467(m, sX, 47, b+156)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	s1 = Fn25464(m, sZ, 23937788, -1, b+156)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	Fn24650(m, sR, 1, b+288, s1, b+156)
	a = m.M
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ks
	s4 = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(s5))) = uint8(ks)
	s6 = Fn25464(m, b+160, 23937762, -1, b+156)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	s8 = Fn25467(m, s6, 47, b+156)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	ta = Fn25464(m, s8, 23937776, -1, b+156)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	tc = Fn25467(m, ta, 47, b+156)
	a = m.M
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	te = Fn25464(m, tc, 23937800, -1, b+156)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	Fn24650(m, s4, 2, b+288, te, b+156)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kt
	th = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	ti = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(ti))) = uint8(kt)
	tj = Fn25464(m, b+160, 23937762, -1, b+156)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	tl = Fn25467(m, tj, 47, b+156)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	tn = Fn25464(m, tl, 23937807, -1, b+156)
	a = m.M
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	tp = Fn25467(m, tn, 47, b+156)
	a = m.M
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	tr = Fn25464(m, tp, 23937783, -1, b+156)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	Fn24650(m, th, 3, b+288, tr, b+156)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ku
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	tv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(tv))) = uint8(ku)
	tw = Fn25464(m, b+160, 23937762, -1, b+156)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	ty = Fn25467(m, tw, 47, b+156)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	tA = Fn25464(m, ty, 23937807, -1, b+156)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	tC = Fn25467(m, tA, 47, b+156)
	a = m.M
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	tE = Fn25464(m, tC, 23937788, -1, b+156)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	Fn24650(m, tu, 4, b+288, tE, b+156)
	a = m.M
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kv
	tH = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	tI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(tI))) = uint8(kv)
	tJ = Fn25464(m, b+160, 23937762, -1, b+156)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	tL = Fn25467(m, tJ, 47, b+156)
	a = m.M
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	tN = Fn25464(m, tL, 23937807, -1, b+156)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	tP = Fn25467(m, tN, 47, b+156)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	tR = Fn25464(m, tP, 23937800, -1, b+156)
	a = m.M
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	Fn24650(m, tH, 5, b+288, tR, b+156)
	a = m.M
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kw
	tU = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	tV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(tV))) = uint8(kw)
	tW = Fn25464(m, b+160, 23937762, -1, b+156)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	tY = Fn25467(m, tW, 47, b+156)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	t0 = Fn25464(m, tY, 23937819, -1, b+156)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	t2 = Fn25467(m, t0, 47, b+156)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	t4 = Fn25464(m, t2, 23937827, -1, b+156)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	Fn24650(m, tU, 6, b+288, t4, b+156)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if t7 <= 0 {
		goto a6
	}
	if bj != 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 0
af:
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kz
	uq = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = uq
	ur = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(ur))) = uint8(kz)
	us = Fn25464(m, b+160, 23937831, -1, b+156)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	uu = Fn25467(m, us, 47, b+156)
	a = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	uw = Fn25464(m, uu, 23937846, -1, b+156)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	uy = Fn25467(m, uw, 47, b+156)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	uA = Fn25464(m, uy, 23937776, -1, b+156)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	uC = Fn25467(m, uA, 47, b+156)
	a = m.M
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	uE = Fn25464(m, uC, 23937788, -1, b+156)
	a = m.M
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	uG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uG <= 0 {
		goto a9
	}
ba:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kB
	uS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(uS))) = uint8(kB)
	uT = Fn25464(m, b+160, 23937831, -1, b+156)
	a = m.M
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	uV = Fn25467(m, uT, 47, b+156)
	a = m.M
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	uX = Fn25464(m, uV, 23937852, -1, b+156)
	a = m.M
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	uZ = Fn25467(m, uX, 47, b+156)
	a = m.M
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	u1 = Fn25464(m, uZ, 23937776, -1, b+156)
	a = m.M
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	u3 = Fn25467(m, u1, 47, b+156)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	u5 = Fn25464(m, u3, 23937788, -1, b+156)
	a = m.M
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if u7 <= 0 {
		goto bb
	}
bc:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kD
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch vj {
	case 0:
		kG = 9357320
		goto ag
	case 1:
		goto bd
	case 2:
		goto be
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if r3 != 0 {
		goto bf
	}
	ki = 23938063
bg:
	kj = ki
	goto a2
bf:
	ki = l2
	goto bg
bh:
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if sC&1 == 0 {
		goto a3
	}
	goto n
a4:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+736))
	is = Fn26853(m, i, ir, 0, l3)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r9 == 2 {
		goto bi
	}
	sg = Fn26720(m, b+532, j)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	Fn26696(m, kk)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	Fn27068(m, rW)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	Fn26857(m, is, 9357320, b+288, l3)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	kn = 3
	sl = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < sl {
		fs = kn
		goto f
	}
	sm = Fn28015(m, ir, 23938063)
	a = m.M
	if sm == 0 {
		fs = kn
		goto f
	}
	sn = Fn26720(m, j, kk)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if sp&1 == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 23937744
	Fn26706(m, j, 0, b+216, 9)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	sr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = sr
	iu = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if iu != 0 {
		goto bk
	}
bl:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ko
	fs = ko
f:
	if is != 0 {
		goto bm
	}
bn:
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+744)))
	if sw != 0 {
		goto bo
	}
bp:
	switch fs - 1 {
	case 0:
		gI = b
		gJ = j
		gK = i
		gL = O
		goto i
	default:
		goto bh
	case 2:
		goto n
	}
bi:
	sa = Fn28015(m, ir, 23938063)
	a = m.M
	if sa == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 23937744
	Fn26706(m, j, 0, b+220, 9)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	sc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = sc
	it = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if it != 0 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(l3))) = km
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 0
	fs = 2
	goto f
bq:
	fs = 1
	goto f
br:
	sd = *(*int32)(unsafe.Add(a, uint32(it)))
	se = *(*int32)(unsafe.Add(a, uint32(sd)+4))
	m.T0[se].(func(*base.Module, int32))(m, it)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	goto bs
bj:
	fs = 0
	goto f
bk:
	ss = *(*int32)(unsafe.Add(a, uint32(iu)))
	st = *(*int32)(unsafe.Add(a, uint32(ss)+4))
	m.T0[st].(func(*base.Module, int32))(m, iu)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto bl
bm:
	Fn26834(m, is)
	a = m.M
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	goto bn
bo:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+736))
	Fn25474(m, sx)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	goto bp
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 0
	goto af
a6:
	t8 = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+68)))
	if uint32(t8) <= 31 {
		goto bt
	}
	f4 = bj
bu:
	uc = int32(*(*uint16)(unsafe.Add(a, uint32(f4)+132)))
	if uint32(uc) <= 31 {
		goto bv
	}
	f5 = f4
bw:
	ug = int32(*(*uint16)(unsafe.Add(a, uint32(f5)+196)))
	if uint32(ug) <= 31 {
		goto bx
	}
	gM = f5
by:
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(gM)+260)))
	if uint32(uk) <= 31 {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = 7
	goto af
bt:
	t9 = Fn26708(m, bj - -64, bj, 0)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	ub = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	f4 = ub
	goto bu
bv:
	ud = Fn26708(m, f4+128, f4+320, 0)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	uf = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	f5 = uf
	goto bw
bx:
	uh = Fn26708(m, f5+192, f5, 0)
	a = m.M
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	gM = uj
	goto by
bz:
	ul = Fn26708(m, gM+256, gM - -64, 0)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	goto bA
a7:
	kx = bj - 4
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	if ky != 0 {
		goto bB
	}
bC:
	Fn24939(m, kx)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	goto a8
bB:
	iw = ky<<6 + bj + -64
bD:
	un = Fn26714(m, iw)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	if un != bj {
		iw = iw + -64
		goto bD
	}
	goto bC
a9:
	uH = *(*int32)(unsafe.Add(a, uint32(uE)))
	gN = Fn26705(m, b+736, uH, -1)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	kA = Fn26443(m, uJ, gN)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	if kA != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 2
bF:
	uQ = Fn26714(m, gN)
	a = m.M
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	goto ba
bE:
	uL = *(*int32)(unsafe.Add(a, uint32(b)+348))
	uM = Fn26443(m, uL, gN)
	a = m.M
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = kA
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = uM
	uO = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, uO, gN)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	goto bF
bb:
	u8 = *(*int32)(unsafe.Add(a, uint32(u5)))
	gO = Fn26705(m, b+736, u8, -1)
	a = m.M
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	va = *(*int32)(unsafe.Add(a, uint32(b)+292))
	kC = Fn26443(m, va, gO)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	if kC != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 2
bH:
	vh = Fn26714(m, gO)
	a = m.M
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	goto bc
bG:
	vc = *(*int32)(unsafe.Add(a, uint32(b)+348))
	vd = Fn26443(m, vc, gO)
	a = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = kC
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = vd
	vf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, vf, gO)
	a = m.M
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	goto bH
ah:
	aO = Fn26851(m, kD, kH, b+156)
	a = m.M
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	vm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if 0 < vm {
		goto o
	}
	ix = Fn26853(m, aO, 23937872, 0, b+156)
	a = m.M
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	vo = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if 0 < vo {
		goto ai
	}
	iy = 0
bI:
	cd = Fn26847(m, ix, 0, b+156)
	a = m.M
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	if iy != 0 {
		goto bJ
	}
bK:
	if cd == 0 {
		goto ai
	}
	kI = b + 728
	kJ = 0
	if l3 != 0 {
		goto bL
	}
bM:
	f6 = 0
aj:
	vv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if 0 < vv {
		goto e
	}
	if f6 == 0 {
		goto e
	}
	vw = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if vw < 2 {
		goto e
	}
	if cd == 0 {
		goto bN
	}
	vx = *(*int32)(unsafe.Add(a, uint32(cd)))
	N = vx
bO:
	if N == 0 {
		goto e
	}
	kO = Fn28015(m, N, 8422877)
	a = m.M
	if kO <= 0 {
		P = kO
		Q = 23937904
		goto b
	}
	kP = Fn28015(m, N, 8422866)
	a = m.M
	if kP <= 0 {
		P = kP
		Q = 23937912
		goto b
	}
	kQ = Fn28015(m, N, 8422929)
	a = m.M
	if kQ <= 0 {
		P = kQ
		Q = 23937920
		goto b
	}
	kR = Fn28015(m, N, 8620255)
	a = m.M
	if kR <= 0 {
		P = kR
		Q = 23937928
		goto b
	}
	kS = Fn28015(m, N, 8825956)
	a = m.M
	if kS <= 0 {
		P = kS
		Q = 23937936
		goto b
	}
	kT = Fn28015(m, N, 8423040)
	a = m.M
	if kT <= 0 {
		P = kT
		Q = 23937944
		goto b
	}
	kU = Fn28015(m, N, 8747003)
	a = m.M
	if kU <= 0 {
		P = kU
		Q = 23937952
		goto b
	}
	kV = Fn28015(m, N, 8448416)
	a = m.M
	if kV <= 0 {
		P = kV
		Q = 23937960
		goto b
	}
	kW = Fn28015(m, N, 8422902)
	a = m.M
	if kW <= 0 {
		P = kW
		Q = 23937968
		goto b
	}
	kX = Fn28015(m, N, 8423011)
	a = m.M
	if kX <= 0 {
		P = kX
		Q = 23937976
		goto b
	}
	kY = Fn28015(m, N, 8422958)
	a = m.M
	if kY <= 0 {
		P = kY
		Q = 23937984
		goto b
	}
	kZ = Fn28015(m, N, 8747007)
	a = m.M
	if kZ <= 0 {
		P = kZ
		Q = 23937992
		goto b
	}
	k0 = Fn28015(m, N, 8448420)
	a = m.M
	if 0 < k0 {
		goto e
	}
	P = k0
	Q = 23938000
b:
	if P != 0 {
		goto e
	}
	vy = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	k1 = j5 + vy<<1
	vz = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*uint8)(unsafe.Add(a, uint32(k1))) = uint8(vz)
	vA = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	*(*uint8)(unsafe.Add(a, uint32(k1)+1)) = uint8(vA)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	iy = cd
	goto bI
ag:
	kH = kG
	goto ah
bd:
	kG = l1 + 19
	goto ag
be:
	vk = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	kE = *(*int32)(unsafe.Add(a, uint32(vk)+4))
	if kE != 0 {
		goto bP
	}
	kF = 9357320
bQ:
	kH = kF
	goto ah
bP:
	kF = kE
	goto bQ
o:
	k4 = l0 + 488
	k5 = l0 + 480
	k6 = l0 + 472
	k7 = l0 + 464
	k8 = l0 + 456
	iF = l0 + 448
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if vZ&1 != 0 {
		goto bR
	}
bS:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iG
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(v6))) = uint8(iG)
	v7 = Fn25464(m, b+160, 23938053, -1, l3)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	v9 = Fn25467(m, v7, 47, l3)
	a = m.M
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	wb = Fn25464(m, v9, 23937776, -1, l3)
	a = m.M
	wc = m.ExcPending
	if wc != 0 {
		goto a
	}
	wd = Fn25467(m, wb, 47, l3)
	a = m.M
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	wf = Fn25464(m, wd, 23937788, -1, l3)
	a = m.M
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	wh = Fn24651(m, b+288, wf, iF, l3)
	a = m.M
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = wh
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lc
	wj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(wj))) = uint8(lc)
	wk = Fn25464(m, b+160, 23938053, -1, l3)
	a = m.M
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	wm = Fn25467(m, wk, 47, l3)
	a = m.M
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	wo = Fn25464(m, wm, 23937776, -1, l3)
	a = m.M
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	wq = Fn25467(m, wo, 47, l3)
	a = m.M
	wr = m.ExcPending
	if wr != 0 {
		goto a
	}
	ws = Fn25464(m, wq, 23937783, -1, l3)
	a = m.M
	wt = m.ExcPending
	if wt != 0 {
		goto a
	}
	wu = Fn24651(m, b+288, ws, k8, l3)
	a = m.M
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = wu
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ld
	ww = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(ww))) = uint8(ld)
	wx = Fn25464(m, b+160, 23938053, -1, l3)
	a = m.M
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	wz = Fn25467(m, wx, 47, l3)
	a = m.M
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	wB = Fn25464(m, wz, 23937776, -1, l3)
	a = m.M
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
	wD = Fn25467(m, wB, 47, l3)
	a = m.M
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	wF = Fn25464(m, wD, 23937800, -1, l3)
	a = m.M
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
	wH = Fn24651(m, b+288, wF, k7, l3)
	a = m.M
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+460)) = wH
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = le
	wJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(wJ))) = uint8(le)
	wK = Fn25464(m, b+160, 23938053, -1, l3)
	a = m.M
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
	wM = Fn25467(m, wK, 47, l3)
	a = m.M
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	wO = Fn25464(m, wM, 23937807, -1, l3)
	a = m.M
	wP = m.ExcPending
	if wP != 0 {
		goto a
	}
	wQ = Fn25467(m, wO, 47, l3)
	a = m.M
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	wS = Fn25464(m, wQ, 23937788, -1, l3)
	a = m.M
	wT = m.ExcPending
	if wT != 0 {
		goto a
	}
	wU = Fn24651(m, b+288, wS, k6, l3)
	a = m.M
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = wU
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lf
	wW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(wW))) = uint8(lf)
	wX = Fn25464(m, b+160, 23938053, -1, l3)
	a = m.M
	wY = m.ExcPending
	if wY != 0 {
		goto a
	}
	wZ = Fn25467(m, wX, 47, l3)
	a = m.M
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	w1 = Fn25464(m, wZ, 23937807, -1, l3)
	a = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	w3 = Fn25467(m, w1, 47, l3)
	a = m.M
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
	w5 = Fn25464(m, w3, 23937783, -1, l3)
	a = m.M
	w6 = m.ExcPending
	if w6 != 0 {
		goto a
	}
	w7 = Fn24651(m, b+288, w5, k5, l3)
	a = m.M
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = w7
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lg
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(w9))) = uint8(lg)
	xa = Fn25464(m, b+160, 23938053, -1, l3)
	a = m.M
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	xc = Fn25467(m, xa, 47, l3)
	a = m.M
	xd = m.ExcPending
	if xd != 0 {
		goto a
	}
	xe = Fn25464(m, xc, 23937807, -1, l3)
	a = m.M
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	xg = Fn25467(m, xe, 47, l3)
	a = m.M
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	xi = Fn25464(m, xg, 23937800, -1, l3)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	xk = Fn24651(m, b+288, xi, k4, l3)
	a = m.M
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = xk
	xm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < xm {
		goto ak
	}
	xn = *(*int32)(unsafe.Add(a, uint32(iF)))
	if xn <= 0 {
		goto ak
	}
	lh = 0
	ce = lh
	aj = lh
bT:
	xo = *(*int32)(unsafe.Add(a, uint32(k8)))
	if xo <= ce {
		goto p
	}
	li = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if li == 0 {
		goto p
	}
	lj = aj + li
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(lj+4))))
	if xp&1 == 0 {
		goto p
	}
	xq = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	xr = Fn26721(m, lj, xq+aj)
	a = m.M
	xs = m.ExcPending
	if xs != 0 {
		goto a
	}
p:
	xt = *(*int32)(unsafe.Add(a, uint32(k7)))
	if xt <= ce {
		goto q
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	if lk == 0 {
		goto q
	}
	ll = aj + lk
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(ll+4))))
	if xu&1 == 0 {
		goto q
	}
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	xw = Fn26721(m, ll, xv+aj)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
q:
	xy = *(*int32)(unsafe.Add(a, uint32(k6)))
	if xy <= ce {
		goto r
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	if lm == 0 {
		goto r
	}
	ln = aj + lm
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(ln+4))))
	if xz&1 == 0 {
		goto r
	}
	xA = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	xB = Fn26721(m, ln, xA+aj)
	a = m.M
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
r:
	xD = *(*int32)(unsafe.Add(a, uint32(k5)))
	if xD <= ce {
		goto s
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if lo == 0 {
		goto s
	}
	lp = aj + lo
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(lp+4))))
	if xE&1 == 0 {
		goto s
	}
	xF = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	xG = Fn26721(m, lp, xF+aj)
	a = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
s:
	xI = *(*int32)(unsafe.Add(a, uint32(k4)))
	if xI <= ce {
		goto t
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if lq == 0 {
		goto t
	}
	lr = aj + lq
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(lr+4))))
	if xJ&1 == 0 {
		goto t
	}
	xK = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	xL = Fn26721(m, lr, xK+aj)
	a = m.M
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
t:
	ls = ce + 1
	xN = *(*int32)(unsafe.Add(a, uint32(iF)))
	if ls < xN {
		ce = ls
		aj = aj - -64
		goto bT
	}
ak:
	cf = l0 + 16
	cg = l0 + 12
	ch = l0 + 8
	if l3 == 0 {
		goto bU
	}
	xO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if xO <= 0 {
		goto bV
	}
bW:
	f8 = 0
j:
	iH = 0
	lt = Fn25594(m, b+736, f8, iH, iH, iH)
	a = m.M
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	xU = Fn25598(m, l0+492, lt)
	a = m.M
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	xW = Fn25590(m, lt)
	a = m.M
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	lu = 0
	if l3 == lu {
		goto bX
	}
	xY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if xY <= 0 {
		goto bY
	}
bZ:
	f9 = 0
k:
	iI = 0
	lv = Fn25594(m, b+736, f9, iI, iI, iI)
	a = m.M
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	x4 = Fn25598(m, l0+528, lv)
	a = m.M
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	x6 = Fn25590(m, lv)
	a = m.M
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	if l2 != 0 {
		goto b0
	}
	iJ = 23938063
b1:
	aP = Fn23439(m, iJ, 0, l3)
	a = m.M
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x9 <= 0 {
		goto b2
	}
	gP = iG
b3:
	ci = l0 + 24
	cj = l0 + 20
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = lw
	aX = Fn26853(m, i, iJ, lw, b+732)
	a = m.M
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	aY = Fn26853(m, aX, 23938073, 0, b+732)
	a = m.M
	yd = m.ExcPending
	if yd != 0 {
		goto a
	}
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lx
	ye = *(*int32)(unsafe.Add(a, uint32(b)+732))
	yf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(yf))) = uint8(lx)
	yg = Fn25464(m, b+160, 23938073, -1, l3)
	a = m.M
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	yi = Fn25467(m, yg, 47, l3)
	a = m.M
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	yk = Fn25464(m, yi, 23937788, -1, l3)
	a = m.M
	yl = m.ExcPending
	if yl != 0 {
		goto a
	}
	ly = 0
	if ye <= ly {
		goto b4
	}
	gQ = ly
b5:
	Fn24652(m, ca, ch, b+288, yk, gQ, 23937788, gP, l3)
	a = m.M
	ym = m.ExcPending
	if ym != 0 {
		goto a
	}
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lz
	yn = *(*int32)(unsafe.Add(a, uint32(l3)))
	yo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(yo))) = uint8(lz)
	yp = Fn25464(m, b+160, 23938073, -1, l3)
	a = m.M
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	yr = Fn25467(m, yp, 47, l3)
	a = m.M
	ys = m.ExcPending
	if ys != 0 {
		goto a
	}
	yt = Fn25464(m, yr, 23937783, -1, l3)
	a = m.M
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	Fn24652(m, cg, cf, b+288, yt, gQ, 23937783, gP, l3)
	a = m.M
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	yw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if yw != 2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = yn
	lA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if lA == 0 {
		goto b6
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ft
	lB = 1
	if uint32(ft) <= uint32(lB) {
		goto b7
	}
	ga = ft
b8:
	lC = ga << 6
	if 67108863 < uint32(ft) {
		goto b9
	}
	lD = lC | 4
ca:
	iK = Fn25472(m, lD)
	a = m.M
	yx = m.ExcPending
	if yx != 0 {
		goto a
	}
	if iK == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = ga
	gR = iK + 4
	lE = ga & 7
	if lE != 0 {
		goto cb
	}
	lI = gR
cc:
	if 7 <= uint32((ga-1)&67108863) {
		goto cd
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(cg))) = gR
	if ft <= 0 {
		goto u
	}
	gT = 0
	lK = ft
cf:
	yz = *(*int32)(unsafe.Add(a, uint32(cg)))
	yA = Fn26721(m, yz+gT, gT+lA)
	a = m.M
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	lL = lK - 1
	if lL != 0 {
		gT = gT - -64
		lK = lL
		goto cf
	}
u:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lM
	yC = *(*int32)(unsafe.Add(a, uint32(l3)))
	yD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(yD))) = uint8(lM)
	yE = Fn25464(m, b+160, 23938073, -1, l3)
	a = m.M
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	yG = Fn25467(m, yE, 47, l3)
	a = m.M
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	yI = Fn25464(m, yG, 23937800, -1, l3)
	a = m.M
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	Fn24652(m, cj, ci, b+288, yI, gQ, 23937800, gP, l3)
	a = m.M
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	yL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if yL != 2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = yC
	lN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if lN == 0 {
		goto cg
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = fu
	lO = 1
	if uint32(fu) <= uint32(lO) {
		goto ch
	}
	gb = fu
ci:
	lP = gb << 6
	if 67108863 < uint32(fu) {
		goto cj
	}
	lQ = lP | 4
ck:
	iL = Fn25472(m, lQ)
	a = m.M
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
	if iL == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = gb
	gU = iL + 4
	lR = gb & 7
	if lR != 0 {
		goto cl
	}
	lV = gU
cm:
	if 7 <= uint32((gb-1)&67108863) {
		goto cn
	}
co:
	*(*int32)(unsafe.Add(a, uint32(cj))) = gU
	if fu <= 0 {
		goto v
	}
	gW = 0
	lX = fu
cp:
	yO = *(*int32)(unsafe.Add(a, uint32(cj)))
	yP = Fn26721(m, yO+gW, gW+lN)
	a = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	lY = lX - 1
	if lY != 0 {
		gW = gW - -64
		lX = lY
		goto cp
	}
v:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lZ
	yR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(yR))) = uint8(lZ)
	yS = Fn25464(m, b+160, 23938078, -1, l3)
	a = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto a
	}
	yU = Fn25467(m, yS, 47, l3)
	a = m.M
	yV = m.ExcPending
	if yV != 0 {
		goto a
	}
	yW = Fn25464(m, yU, 23937776, -1, l3)
	a = m.M
	yX = m.ExcPending
	if yX != 0 {
		goto a
	}
	yY = Fn25467(m, yW, 47, l3)
	a = m.M
	yZ = m.ExcPending
	if yZ != 0 {
		goto a
	}
	y0 = Fn25464(m, yY, 23937783, -1, l3)
	a = m.M
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if y2 <= 0 {
		goto cq
	}
cr:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l6
	ze = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(ze))) = uint8(l6)
	zf = Fn25464(m, b+160, 23938078, -1, l3)
	a = m.M
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	zh = Fn25467(m, zf, 47, l3)
	a = m.M
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	zj = Fn25464(m, zh, 23937776, -1, l3)
	a = m.M
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
	zl = Fn25467(m, zj, 47, l3)
	a = m.M
	zm = m.ExcPending
	if zm != 0 {
		goto a
	}
	zn = Fn25464(m, zl, 23937788, -1, l3)
	a = m.M
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	zp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if zp <= 0 {
		goto cs
	}
ct:
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l8
	zB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(zB))) = uint8(l8)
	zC = Fn25464(m, b+160, 23938078, -1, l3)
	a = m.M
	zD = m.ExcPending
	if zD != 0 {
		goto a
	}
	zE = Fn25467(m, zC, 47, l3)
	a = m.M
	zF = m.ExcPending
	if zF != 0 {
		goto a
	}
	zG = Fn25464(m, zE, 23937807, -1, l3)
	a = m.M
	zH = m.ExcPending
	if zH != 0 {
		goto a
	}
	zI = Fn25467(m, zG, 47, l3)
	a = m.M
	zJ = m.ExcPending
	if zJ != 0 {
		goto a
	}
	zK = Fn25464(m, zI, 23937783, -1, l3)
	a = m.M
	zL = m.ExcPending
	if zL != 0 {
		goto a
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l9 <= 0 {
		goto cu
	}
	mb = l9
cv:
	if mb != 2 {
		goto w
	}
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = mc
	md = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if md == mc {
		goto cw
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = fv
	me = 1
	if uint32(fv) <= uint32(me) {
		goto cx
	}
	gc = fv
cy:
	mf = gc << 6
	if 67108863 < uint32(fv) {
		goto cz
	}
	mg = mf | 4
cA:
	iM = Fn25472(m, mg)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	if iM == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = gc
	g0 = iM + 4
	mh = gc & 7
	if mh != 0 {
		goto cB
	}
	ml = g0
cC:
	if 7 <= uint32((gc-1)&67108863) {
		goto cD
	}
cE:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g0
	if fv <= 0 {
		goto w
	}
	g2 = 0
	mn = fv
cF:
	z0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	z1 = Fn26721(m, z0+g2, g2+md)
	a = m.M
	z2 = m.ExcPending
	if z2 != 0 {
		goto a
	}
	mo = mn - 1
	if mo != 0 {
		g2 = g2 - -64
		mn = mo
		goto cF
	}
w:
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mp
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(z3))) = uint8(mp)
	z4 = Fn25464(m, b+160, 23938078, -1, l3)
	a = m.M
	z5 = m.ExcPending
	if z5 != 0 {
		goto a
	}
	z6 = Fn25467(m, z4, 47, l3)
	a = m.M
	z7 = m.ExcPending
	if z7 != 0 {
		goto a
	}
	z8 = Fn25464(m, z6, 23937807, -1, l3)
	a = m.M
	z9 = m.ExcPending
	if z9 != 0 {
		goto a
	}
	Aa = Fn25467(m, z8, 47, l3)
	a = m.M
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	Ac = Fn25464(m, Aa, 23937788, -1, l3)
	a = m.M
	Ad = m.ExcPending
	if Ad != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if mq <= 0 {
		goto cG
	}
	ms = mq
cH:
	if ms != 2 {
		goto x
	}
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if mu == mt {
		goto cI
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = fw
	mv = 1
	if uint32(fw) <= uint32(mv) {
		goto cJ
	}
	gd = fw
cK:
	mw = gd << 6
	if 67108863 < uint32(fw) {
		goto cL
	}
	mx = mw | 4
cM:
	iN = Fn25472(m, mx)
	a = m.M
	Aq = m.ExcPending
	if Aq != 0 {
		goto a
	}
	if iN == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = gd
	g4 = iN + 4
	my = gd & 7
	if my != 0 {
		goto cN
	}
	mC = g4
cO:
	if 7 <= uint32((gd-1)&67108863) {
		goto cP
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g4
	if fw <= 0 {
		goto x
	}
	g6 = 0
	mE = fw
cR:
	As = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	At = Fn26721(m, As+g6, g6+mu)
	a = m.M
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	mF = mE - 1
	if mF != 0 {
		g6 = g6 - -64
		mE = mF
		goto cR
	}
x:
	aQ = l0 + 48
	aZ = l0 + 44
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mG
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g7
	Av = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(Av))) = uint8(mG)
	Aw = Fn25464(m, b+160, 23938078, -1, b+152)
	a = m.M
	Ax = m.ExcPending
	if Ax != 0 {
		goto a
	}
	Ay = Fn25467(m, Aw, 47, b+152)
	a = m.M
	Az = m.ExcPending
	if Az != 0 {
		goto a
	}
	AA = Fn25464(m, Ay, 23937776, -1, b+152)
	a = m.M
	AB = m.ExcPending
	if AB != 0 {
		goto a
	}
	AC = Fn25467(m, AA, 47, b+152)
	a = m.M
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	AE = Fn25464(m, AC, 23937800, -1, b+152)
	a = m.M
	AF = m.ExcPending
	if AF != 0 {
		goto a
	}
	AG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if AG <= 0 {
		goto cS
	}
cT:
	aR = l0 + 72
	a0 = l0 + 68
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mI
	AS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(AS))) = uint8(mI)
	AT = Fn25464(m, b+160, 23938078, -1, b+152)
	a = m.M
	AU = m.ExcPending
	if AU != 0 {
		goto a
	}
	AV = Fn25467(m, AT, 47, b+152)
	a = m.M
	AW = m.ExcPending
	if AW != 0 {
		goto a
	}
	AX = Fn25464(m, AV, 23937807, -1, b+152)
	a = m.M
	AY = m.ExcPending
	if AY != 0 {
		goto a
	}
	AZ = Fn25467(m, AX, 47, b+152)
	a = m.M
	A0 = m.ExcPending
	if A0 != 0 {
		goto a
	}
	A1 = Fn25464(m, AZ, 23937800, -1, b+152)
	a = m.M
	A2 = m.ExcPending
	if A2 != 0 {
		goto a
	}
	if g7 <= 0 {
		goto cU
	}
	ha = g7
cV:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if iO != 2 {
		goto ap
	}
	if ha == 2 {
		goto ap
	}
	mL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if mL == 0 {
		goto cW
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fx
	mM = 1
	if uint32(fx) <= uint32(mM) {
		goto cX
	}
	ge = fx
cY:
	mN = ge << 6
	if 67108863 < uint32(fx) {
		goto cZ
	}
	mO = mN | 4
c0:
	iP = Fn25472(m, mO)
	a = m.M
	Be = m.ExcPending
	if Be != 0 {
		goto a
	}
	if iP == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = ge
	hb = iP + 4
	mP = ge & 7
	if mP != 0 {
		goto c1
	}
	mT = hb
c2:
	if 7 <= uint32((ge-1)&67108863) {
		goto c3
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hb
	if fx <= 0 {
		goto c
	}
	hd = 0
	mV = fx
c5:
	Bg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Bh = Fn26721(m, Bg+hd, hd+mL)
	a = m.M
	Bi = m.ExcPending
	if Bi != 0 {
		goto a
	}
	mW = mV - 1
	if mW != 0 {
		hd = hd - -64
		mV = mW
		goto c5
	}
c:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iR
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iR
	Bu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(Bu))) = uint8(iR)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 23951088
	iS = b + 148
	Bv = Fn25464(m, b+160, 23938096, -1, iS)
	a = m.M
	Bw = m.ExcPending
	if Bw != 0 {
		goto a
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if Bx <= 0 {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(b+144)+4)) = 0
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = na
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(BJ))) = uint8(na)
	BK = Fn25464(m, b+160, 23938112, -1, iS)
	a = m.M
	BL = m.ExcPending
	if BL != 0 {
		goto a
	}
	BM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if BM <= 0 {
		goto c8
	}
c9:
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if nc == 0 {
		goto da
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fz
	nd = 1
	if uint32(fz) <= uint32(nd) {
		goto db
	}
	gg = fz
dc:
	ne = gg << 6
	if 67108863 < uint32(fz) {
		goto dd
	}
	nf = ne | 4
de:
	iT = Fn25472(m, nf)
	a = m.M
	BZ = m.ExcPending
	if BZ != 0 {
		goto a
	}
	if iT == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(iT))) = gg
	hj = iT + 4
	ng = gg & 7
	if ng != 0 {
		goto df
	}
	nk = hj
dg:
	if 7 <= uint32((gg-1)&67108863) {
		goto dh
	}
di:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = hj
	if fz <= 0 {
		goto y
	}
	hl = 0
	nm = fz
dj:
	B1 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	B2 = Fn26721(m, B1+hl, hl+nc)
	a = m.M
	B3 = m.ExcPending
	if B3 != 0 {
		goto a
	}
	nn = nm - 1
	if nn != 0 {
		hl = hl - -64
		nm = nn
		goto dj
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+144)+4)) = 0
	no = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = no
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(B4))) = uint8(no)
	B5 = Fn25464(m, b+160, 23938130, -1, iS)
	a = m.M
	B6 = m.ExcPending
	if B6 != 0 {
		goto a
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if B7 <= 0 {
		goto dk
	}
dl:
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if nq == 0 {
		goto dm
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = fA
	nr = 1
	if uint32(fA) <= uint32(nr) {
		goto dn
	}
	gh = fA
do:
	ns = gh << 6
	if 67108863 < uint32(fA) {
		goto dp
	}
	nt = ns | 4
dq:
	iU = Fn25472(m, nt)
	a = m.M
	Ck = m.ExcPending
	if Ck != 0 {
		goto a
	}
	if iU == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = gh
	hn = iU + 4
	nu = gh & 7
	if nu != 0 {
		goto dr
	}
	ny = hn
ds:
	if 7 <= uint32((gh-1)&67108863) {
		goto dt
	}
du:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = hn
	if fA <= 0 {
		goto z
	}
	hp = 0
	nA = fA
dv:
	Cm = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	Cn = Fn26721(m, Cm+hp, hp+nq)
	a = m.M
	Co = m.ExcPending
	if Co != 0 {
		goto a
	}
	nB = nA - 1
	if nB != 0 {
		hp = hp - -64
		nA = nB
		goto dv
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+144)+4)) = 0
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nC
	Cp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(Cp))) = uint8(nC)
	Cq = Fn25464(m, b+160, 23938142, -1, l3)
	a = m.M
	Cr = m.ExcPending
	if Cr != 0 {
		goto a
	}
	Cs = Fn25467(m, Cq, 47, l3)
	a = m.M
	Ct = m.ExcPending
	if Ct != 0 {
		goto a
	}
	Cu = Fn25464(m, Cs, 23937776, -1, l3)
	a = m.M
	Cv = m.ExcPending
	if Cv != 0 {
		goto a
	}
	Cw = Fn25467(m, Cu, 47, l3)
	a = m.M
	Cx = m.ExcPending
	if Cx != 0 {
		goto a
	}
	Cy = Fn25464(m, Cw, 23937783, -1, l3)
	a = m.M
	Cz = m.ExcPending
	if Cz != 0 {
		goto a
	}
	CA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if CA <= 0 {
		goto dw
	}
dx:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nE
	CM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(CM))) = uint8(nE)
	CN = Fn25464(m, b+160, 23938142, -1, l3)
	a = m.M
	CO = m.ExcPending
	if CO != 0 {
		goto a
	}
	CP = Fn25467(m, CN, 47, l3)
	a = m.M
	CQ = m.ExcPending
	if CQ != 0 {
		goto a
	}
	CR = Fn25464(m, CP, 23937776, -1, l3)
	a = m.M
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	CT = Fn25467(m, CR, 47, l3)
	a = m.M
	CU = m.ExcPending
	if CU != 0 {
		goto a
	}
	CV = Fn25464(m, CT, 23937788, -1, l3)
	a = m.M
	CW = m.ExcPending
	if CW != 0 {
		goto a
	}
	nF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nF <= 0 {
		goto dy
	}
	nH = nF
dz:
	if nH != 2 {
		goto A
	}
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if nJ == nI {
		goto dA
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = fB
	nK = 1
	if uint32(fB) <= uint32(nK) {
		goto dB
	}
	gi = fB
dC:
	nL = gi << 6
	if 67108863 < uint32(fB) {
		goto dD
	}
	nM = nL | 4
dE:
	iV = Fn25472(m, nM)
	a = m.M
	C9 = m.ExcPending
	if C9 != 0 {
		goto a
	}
	if iV == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(iV))) = gi
	hs = iV + 4
	nN = gi & 7
	if nN != 0 {
		goto dF
	}
	nR = hs
dG:
	if 7 <= uint32((gi-1)&67108863) {
		goto dH
	}
dI:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = hs
	if fB <= 0 {
		goto A
	}
	hu = 0
	nT = fB
dJ:
	Db = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	Dc = Fn26721(m, Db+hu, hu+nJ)
	a = m.M
	Dd = m.ExcPending
	if Dd != 0 {
		goto a
	}
	nU = nT - 1
	if nU != 0 {
		hu = hu - -64
		nT = nU
		goto dJ
	}
A:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nV
	De = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(De))) = uint8(nV)
	Df = Fn25464(m, b+160, 23938142, -1, l3)
	a = m.M
	Dg = m.ExcPending
	if Dg != 0 {
		goto a
	}
	Dh = Fn25467(m, Df, 47, l3)
	a = m.M
	Di = m.ExcPending
	if Di != 0 {
		goto a
	}
	Dj = Fn25464(m, Dh, 23937807, -1, l3)
	a = m.M
	Dk = m.ExcPending
	if Dk != 0 {
		goto a
	}
	Dl = Fn25467(m, Dj, 47, l3)
	a = m.M
	Dm = m.ExcPending
	if Dm != 0 {
		goto a
	}
	Dn = Fn25464(m, Dl, 23937783, -1, l3)
	a = m.M
	Do = m.ExcPending
	if Do != 0 {
		goto a
	}
	nW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nW <= 0 {
		goto dK
	}
	nY = nW
dL:
	if nY != 2 {
		goto B
	}
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if n0 == nZ {
		goto dM
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = fC
	n1 = 1
	if uint32(fC) <= uint32(n1) {
		goto dN
	}
	gj = fC
dO:
	n2 = gj << 6
	if 67108863 < uint32(fC) {
		goto dP
	}
	n3 = n2 | 4
dQ:
	iW = Fn25472(m, n3)
	a = m.M
	DB = m.ExcPending
	if DB != 0 {
		goto a
	}
	if iW == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = gj
	hw = iW + 4
	n4 = gj & 7
	if n4 != 0 {
		goto dR
	}
	n8 = hw
dS:
	if 7 <= uint32((gj-1)&67108863) {
		goto dT
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = hw
	if fC <= 0 {
		goto B
	}
	hy = 0
	oa = fC
dV:
	DD = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	DE = Fn26721(m, DD+hy, hy+n0)
	a = m.M
	DF = m.ExcPending
	if DF != 0 {
		goto a
	}
	ob = oa - 1
	if ob != 0 {
		hy = hy - -64
		oa = ob
		goto dV
	}
B:
	oc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oc
	DG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(DG))) = uint8(oc)
	DH = Fn25464(m, b+160, 23938142, -1, l3)
	a = m.M
	DI = m.ExcPending
	if DI != 0 {
		goto a
	}
	DJ = Fn25467(m, DH, 47, l3)
	a = m.M
	DK = m.ExcPending
	if DK != 0 {
		goto a
	}
	DL = Fn25464(m, DJ, 23937807, -1, l3)
	a = m.M
	DM = m.ExcPending
	if DM != 0 {
		goto a
	}
	DN = Fn25467(m, DL, 47, l3)
	a = m.M
	DO = m.ExcPending
	if DO != 0 {
		goto a
	}
	DP = Fn25464(m, DN, 23937788, -1, l3)
	a = m.M
	DQ = m.ExcPending
	if DQ != 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, uint32(l3)))
	if od <= 0 {
		goto dW
	}
	of = od
dX:
	if of != 2 {
		goto C
	}
	og = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = og
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if oh == og {
		goto dY
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = fD
	oi = 1
	if uint32(fD) <= uint32(oi) {
		goto dZ
	}
	gk = fD
d0:
	oj = gk << 6
	if 67108863 < uint32(fD) {
		goto d1
	}
	ok = oj | 4
d2:
	iX = Fn25472(m, ok)
	a = m.M
	D3 = m.ExcPending
	if D3 != 0 {
		goto a
	}
	if iX == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = gk
	hA = iX + 4
	ol = gk & 7
	if ol != 0 {
		goto d3
	}
	op = hA
d4:
	if 7 <= uint32((gk-1)&67108863) {
		goto d5
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = hA
	if fD <= 0 {
		goto C
	}
	hC = 0
	or = fD
d7:
	D5 = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	D6 = Fn26721(m, D5+hC, hC+oh)
	a = m.M
	D7 = m.ExcPending
	if D7 != 0 {
		goto a
	}
	os = or - 1
	if os != 0 {
		hC = hC - -64
		or = os
		goto d7
	}
C:
	ot = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ot
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(D8))) = uint8(ot)
	D9 = Fn25464(m, b+160, 23938142, -1, l3)
	a = m.M
	Ea = m.ExcPending
	if Ea != 0 {
		goto a
	}
	Eb = Fn25467(m, D9, 47, l3)
	a = m.M
	Ec = m.ExcPending
	if Ec != 0 {
		goto a
	}
	Ed = Fn25464(m, Eb, 23937807, -1, l3)
	a = m.M
	Ee = m.ExcPending
	if Ee != 0 {
		goto a
	}
	Ef = Fn25467(m, Ed, 47, l3)
	a = m.M
	Eg = m.ExcPending
	if Eg != 0 {
		goto a
	}
	Eh = Fn25464(m, Ef, 23937800, -1, l3)
	a = m.M
	Ei = m.ExcPending
	if Ei != 0 {
		goto a
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Ej <= 0 {
		goto d8
	}
d9:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ov
	Ev = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(Ev))) = uint8(ov)
	Ew = Fn25464(m, b+160, 23938142, -1, l3)
	a = m.M
	Ex = m.ExcPending
	if Ex != 0 {
		goto a
	}
	Ey = Fn25467(m, Ew, 47, l3)
	a = m.M
	Ez = m.ExcPending
	if Ez != 0 {
		goto a
	}
	EA = Fn25464(m, Ey, 23937776, -1, l3)
	a = m.M
	EB = m.ExcPending
	if EB != 0 {
		goto a
	}
	EC = Fn25467(m, EA, 47, l3)
	a = m.M
	ED = m.ExcPending
	if ED != 0 {
		goto a
	}
	EE = Fn25464(m, EC, 23937800, -1, l3)
	a = m.M
	EF = m.ExcPending
	if EF != 0 {
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ow <= 0 {
		goto ea
	}
	oy = ow
eb:
	aS = l0 + 96
	am = l0 + 92
	an = l0 + 88
	ao = l0 + 84
	fE = l0 + 80
	fF = l0 + 76
	if oy != 2 {
		goto D
	}
	oz = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if oA == oz {
		goto ec
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = fG
	oB = 1
	if uint32(fG) <= uint32(oB) {
		goto ed
	}
	gl = fG
ee:
	oC = gl << 6
	if 67108863 < uint32(fG) {
		goto ef
	}
	oD = oC | 4
eg:
	iY = Fn25472(m, oD)
	a = m.M
	ES = m.ExcPending
	if ES != 0 {
		goto a
	}
	if iY == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = gl
	hF = iY + 4
	oE = gl & 7
	if oE != 0 {
		goto eh
	}
	oI = hF
ei:
	if 7 <= uint32((gl-1)&67108863) {
		goto ej
	}
ek:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = hF
	if fG <= 0 {
		goto D
	}
	hH = 0
	oK = fG
el:
	EU = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	EV = Fn26721(m, EU+hH, hH+oA)
	a = m.M
	EW = m.ExcPending
	if EW != 0 {
		goto a
	}
	oL = oK - 1
	if oL != 0 {
		hH = hH - -64
		oK = oL
		goto el
	}
D:
	a1 = l0 + 112
	aT = l0 + 108
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 23937520
	ck = l0 + 352
	Fn26706(m, ck, 1, b+140, 37)
	a = m.M
	EX = m.ExcPending
	if EX != 0 {
		goto a
	}
	EY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = EY
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oM
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(EZ))) = uint8(oM)
	E0 = Fn25464(m, b+160, 23938151, -1, l3)
	a = m.M
	E1 = m.ExcPending
	if E1 != 0 {
		goto a
	}
	E2 = Fn25467(m, E0, 47, l3)
	a = m.M
	E3 = m.ExcPending
	if E3 != 0 {
		goto a
	}
	E4 = Fn25464(m, E2, 23937776, -1, l3)
	a = m.M
	E5 = m.ExcPending
	if E5 != 0 {
		goto a
	}
	E6 = Fn25467(m, E4, 47, l3)
	a = m.M
	E7 = m.ExcPending
	if E7 != 0 {
		goto a
	}
	E8 = Fn25464(m, E6, 23937783, -1, l3)
	a = m.M
	E9 = m.ExcPending
	if E9 != 0 {
		goto a
	}
	Fn24654(m, fF, fE, b+288, E8, l3)
	a = m.M
	Fa = m.ExcPending
	if Fa != 0 {
		goto a
	}
	oN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oN
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(Fb))) = uint8(oN)
	Fc = Fn25464(m, b+160, 23938151, -1, l3)
	a = m.M
	Fd = m.ExcPending
	if Fd != 0 {
		goto a
	}
	Fe = Fn25467(m, Fc, 47, l3)
	a = m.M
	Ff = m.ExcPending
	if Ff != 0 {
		goto a
	}
	Fg = Fn25464(m, Fe, 23937776, -1, l3)
	a = m.M
	Fh = m.ExcPending
	if Fh != 0 {
		goto a
	}
	Fi = Fn25467(m, Fg, 47, l3)
	a = m.M
	Fj = m.ExcPending
	if Fj != 0 {
		goto a
	}
	Fk = Fn25464(m, Fi, 23937788, -1, l3)
	a = m.M
	Fl = m.ExcPending
	if Fl != 0 {
		goto a
	}
	Fn24654(m, ao, an, b+288, Fk, l3)
	a = m.M
	Fm = m.ExcPending
	if Fm != 0 {
		goto a
	}
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oO
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(Fn))) = uint8(oO)
	Fo = Fn25464(m, b+160, 23938151, -1, l3)
	a = m.M
	Fp = m.ExcPending
	if Fp != 0 {
		goto a
	}
	Fq = Fn25467(m, Fo, 47, l3)
	a = m.M
	Fr = m.ExcPending
	if Fr != 0 {
		goto a
	}
	Fs = Fn25464(m, Fq, 23937776, -1, l3)
	a = m.M
	Ft = m.ExcPending
	if Ft != 0 {
		goto a
	}
	Fu = Fn25467(m, Fs, 47, l3)
	a = m.M
	Fv = m.ExcPending
	if Fv != 0 {
		goto a
	}
	Fw = Fn25464(m, Fu, 23938160, -1, l3)
	a = m.M
	Fx = m.ExcPending
	if Fx != 0 {
		goto a
	}
	Fn24654(m, am, aS, b+288, Fw, l3)
	a = m.M
	Fy = m.ExcPending
	if Fy != 0 {
		goto a
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Fz != 2 {
		goto E
	}
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if oQ == oP {
		goto em
	}
	fH = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = fH
	oR = 1
	if uint32(fH) <= uint32(oR) {
		goto en
	}
	gm = fH
eo:
	oS = gm << 6
	if 67108863 < uint32(fH) {
		goto ep
	}
	oT = oS | 4
eq:
	iZ = Fn25472(m, oT)
	a = m.M
	FA = m.ExcPending
	if FA != 0 {
		goto a
	}
	if iZ == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = gm
	hI = iZ + 4
	oU = gm & 7
	if oU != 0 {
		goto er
	}
	oY = hI
es:
	if 7 <= uint32((gm-1)&67108863) {
		goto et
	}
eu:
	*(*int32)(unsafe.Add(a, uint32(am))) = hI
	if fH <= 0 {
		goto E
	}
	hK = 0
	o0 = fH
ev:
	FC = *(*int32)(unsafe.Add(a, uint32(am)))
	FD = Fn26721(m, FC+hK, hK+oQ)
	a = m.M
	FE = m.ExcPending
	if FE != 0 {
		goto a
	}
	o1 = o0 - 1
	if o1 != 0 {
		hK = hK - -64
		o0 = o1
		goto ev
	}
E:
	a2 = l0 + 120
	aU = l0 + 116
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o2
	FF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(FF))) = uint8(o2)
	FG = Fn25464(m, b+160, 23938151, -1, l3)
	a = m.M
	FH = m.ExcPending
	if FH != 0 {
		goto a
	}
	FI = Fn25467(m, FG, 47, l3)
	a = m.M
	FJ = m.ExcPending
	if FJ != 0 {
		goto a
	}
	FK = Fn25464(m, FI, 23937807, -1, l3)
	a = m.M
	FL = m.ExcPending
	if FL != 0 {
		goto a
	}
	FM = Fn25467(m, FK, 47, l3)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto a
	}
	FO = Fn25464(m, FM, 23937783, -1, l3)
	a = m.M
	FP = m.ExcPending
	if FP != 0 {
		goto a
	}
	Fn24654(m, aT, a1, b+288, FO, l3)
	a = m.M
	FQ = m.ExcPending
	if FQ != 0 {
		goto a
	}
	FR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if FR != 2 {
		goto F
	}
	o3 = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if o4 == o3 {
		goto ew
	}
	fI = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = fI
	o5 = 1
	if uint32(fI) <= uint32(o5) {
		goto ex
	}
	gn = fI
ey:
	o6 = gn << 6
	if 67108863 < uint32(fI) {
		goto ez
	}
	o7 = o6 | 4
eA:
	i0 = Fn25472(m, o7)
	a = m.M
	FS = m.ExcPending
	if FS != 0 {
		goto a
	}
	if i0 == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = gn
	hL = i0 + 4
	o8 = gn & 7
	if o8 != 0 {
		goto eB
	}
	pc = hL
eC:
	if 7 <= uint32((gn-1)&67108863) {
		goto eD
	}
eE:
	*(*int32)(unsafe.Add(a, uint32(aT))) = hL
	if fI <= 0 {
		goto F
	}
	hN = 0
	pe = fI
eF:
	FU = *(*int32)(unsafe.Add(a, uint32(aT)))
	FV = Fn26721(m, FU+hN, hN+o4)
	a = m.M
	FW = m.ExcPending
	if FW != 0 {
		goto a
	}
	pf = pe - 1
	if pf != 0 {
		hN = hN - -64
		pe = pf
		goto eF
	}
F:
	a3 = l0 + 128
	aV = l0 + 124
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = pg
	FX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(FX))) = uint8(pg)
	FY = Fn25464(m, b+160, 23938151, -1, l3)
	a = m.M
	FZ = m.ExcPending
	if FZ != 0 {
		goto a
	}
	F0 = Fn25467(m, FY, 47, l3)
	a = m.M
	F1 = m.ExcPending
	if F1 != 0 {
		goto a
	}
	F2 = Fn25464(m, F0, 23937807, -1, l3)
	a = m.M
	F3 = m.ExcPending
	if F3 != 0 {
		goto a
	}
	F4 = Fn25467(m, F2, 47, l3)
	a = m.M
	F5 = m.ExcPending
	if F5 != 0 {
		goto a
	}
	F6 = Fn25464(m, F4, 23937788, -1, l3)
	a = m.M
	F7 = m.ExcPending
	if F7 != 0 {
		goto a
	}
	Fn24654(m, aU, a2, b+288, F6, l3)
	a = m.M
	F8 = m.ExcPending
	if F8 != 0 {
		goto a
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if F9 != 2 {
		goto G
	}
	ph = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if pi == ph {
		goto eG
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = fJ
	pj = 1
	if uint32(fJ) <= uint32(pj) {
		goto eH
	}
	gp = fJ
eI:
	pk = gp << 6
	if 67108863 < uint32(fJ) {
		goto eJ
	}
	pl = pk | 4
eK:
	i1 = Fn25472(m, pl)
	a = m.M
	Ga = m.ExcPending
	if Ga != 0 {
		goto a
	}
	if i1 == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = gp
	hO = i1 + 4
	pm = gp & 7
	if pm != 0 {
		goto eL
	}
	pq = hO
eM:
	if 7 <= uint32((gp-1)&67108863) {
		goto eN
	}
eO:
	*(*int32)(unsafe.Add(a, uint32(aU))) = hO
	if fJ <= 0 {
		goto G
	}
	hQ = 0
	ps = fJ
eP:
	Gc = *(*int32)(unsafe.Add(a, uint32(aU)))
	Gd = Fn26721(m, Gc+hQ, hQ+pi)
	a = m.M
	Ge = m.ExcPending
	if Ge != 0 {
		goto a
	}
	pt = ps - 1
	if pt != 0 {
		hQ = hQ - -64
		ps = pt
		goto eP
	}
G:
	ap = l0 + 136
	ak = l0 + 132
	aq = l0 + 104
	al = l0 + 100
	pu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = pu
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(Gf))) = uint8(pu)
	Gg = Fn25464(m, b+160, 23938151, -1, l3)
	a = m.M
	Gh = m.ExcPending
	if Gh != 0 {
		goto a
	}
	Gi = Fn25467(m, Gg, 47, l3)
	a = m.M
	Gj = m.ExcPending
	if Gj != 0 {
		goto a
	}
	Gk = Fn25464(m, Gi, 23937807, -1, l3)
	a = m.M
	Gl = m.ExcPending
	if Gl != 0 {
		goto a
	}
	Gm = Fn25467(m, Gk, 47, l3)
	a = m.M
	Gn = m.ExcPending
	if Gn != 0 {
		goto a
	}
	Go = Fn25464(m, Gm, 23938160, -1, l3)
	a = m.M
	Gp = m.ExcPending
	if Gp != 0 {
		goto a
	}
	Fn24654(m, aV, a3, b+288, Go, l3)
	a = m.M
	Gq = m.ExcPending
	if Gq != 0 {
		goto a
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Gr != 2 {
		goto H
	}
	pv = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(am)))
	if pw == pv {
		goto eQ
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = fK
	px = 1
	if uint32(fK) <= uint32(px) {
		goto eR
	}
	gq = fK
eS:
	py = gq << 6
	if 67108863 < uint32(fK) {
		goto eT
	}
	pz = py | 4
eU:
	i2 = Fn25472(m, pz)
	a = m.M
	Gs = m.ExcPending
	if Gs != 0 {
		goto a
	}
	if i2 == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = gq
	hR = i2 + 4
	pA = gq & 7
	if pA != 0 {
		goto eV
	}
	pE = hR
eW:
	if 7 <= uint32((gq-1)&67108863) {
		goto eX
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(aV))) = hR
	if fK <= 0 {
		goto H
	}
	hT = 0
	pG = fK
eZ:
	Gu = *(*int32)(unsafe.Add(a, uint32(aV)))
	Gv = Fn26721(m, Gu+hT, hT+pw)
	a = m.M
	Gw = m.ExcPending
	if Gw != 0 {
		goto a
	}
	pH = pG - 1
	if pH != 0 {
		hT = hT - -64
		pG = pH
		goto eZ
	}
H:
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = pI
	Gx = *(*int32)(unsafe.Add(a, uint32(l3)))
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(Gy))) = uint8(pI)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Gx
	Gz = Fn25464(m, b+160, 23938151, -1, l3)
	a = m.M
	GA = m.ExcPending
	if GA != 0 {
		goto a
	}
	GB = Fn25467(m, Gz, 47, l3)
	a = m.M
	GC = m.ExcPending
	if GC != 0 {
		goto a
	}
	GD = Fn25464(m, GB, 23937776, -1, l3)
	a = m.M
	GE = m.ExcPending
	if GE != 0 {
		goto a
	}
	GF = Fn25467(m, GD, 47, l3)
	a = m.M
	GG = m.ExcPending
	if GG != 0 {
		goto a
	}
	GH = Fn25464(m, GF, 23937800, -1, l3)
	a = m.M
	GI = m.ExcPending
	if GI != 0 {
		goto a
	}
	Fn24654(m, al, aq, b+288, GH, b+136)
	a = m.M
	GJ = m.ExcPending
	if GJ != 0 {
		goto a
	}
	pJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = pJ
	GK = *(*int32)(unsafe.Add(a, uint32(l3)))
	GL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*uint8)(unsafe.Add(a, uint32(GL))) = uint8(pJ)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = GK
	GM = Fn25464(m, b+160, 23938151, -1, l3)
	a = m.M
	GN = m.ExcPending
	if GN != 0 {
		goto a
	}
	GO = Fn25467(m, GM, 47, l3)
	a = m.M
	GP = m.ExcPending
	if GP != 0 {
		goto a
	}
	GQ = Fn25464(m, GO, 23937807, -1, l3)
	a = m.M
	GR = m.ExcPending
	if GR != 0 {
		goto a
	}
	GS = Fn25467(m, GQ, 47, l3)
	a = m.M
	GT = m.ExcPending
	if GT != 0 {
		goto a
	}
	GU = Fn25464(m, GS, 23937800, -1, l3)
	a = m.M
	GV = m.ExcPending
	if GV != 0 {
		goto a
	}
	Fn24654(m, ak, ap, b+288, GU, b+132)
	a = m.M
	GW = m.ExcPending
	if GW != 0 {
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if i4 != 2 {
		goto aB
	}
	if i3 == 2 {
		goto aB
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if pK == 0 {
		goto e0
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = fL
	pL = 1
	if uint32(fL) <= uint32(pL) {
		goto e1
	}
	gr = fL
e2:
	pM = gr << 6
	if 67108863 < uint32(fL) {
		goto e3
	}
	pN = pM | 4
e4:
	i5 = Fn25472(m, pN)
	a = m.M
	GX = m.ExcPending
	if GX != 0 {
		goto a
	}
	if i5 == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i5))) = gr
	hU = i5 + 4
	pO = gr & 7
	if pO != 0 {
		goto e5
	}
	pS = hU
e6:
	if 7 <= uint32((gr-1)&67108863) {
		goto e7
	}
e8:
	*(*int32)(unsafe.Add(a, uint32(al))) = hU
	if fL <= 0 {
		goto d
	}
	hW = 0
	pU = fL
e9:
	GZ = *(*int32)(unsafe.Add(a, uint32(al)))
	G1 = Fn26721(m, GZ+hW, hW+pK)
	a = m.M
	G2 = m.ExcPending
	if G2 != 0 {
		goto a
	}
	pV = pU - 1
	if pV != 0 {
		hW = hW - -64
		pU = pV
		goto e9
	}
d:
	if l4 == 0 {
		f3 = b
		ic = j
		id = i
		ie = aO
		ig = aP
		ih = aY
		ii = O
		ij = aX
		goto aD
	}
	He = *(*int32)(unsafe.Add(a, uint32(l3)))
	if He <= 0 {
		f3 = b
		ic = j
		id = i
		ie = aO
		ig = aP
		ih = aY
		ii = O
		ij = aX
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = -128
	*(*int32)(unsafe.Add(a, uint32(ch))) = 2
	cl = Fn25472(m, 132)
	a = m.M
	Hf = m.ExcPending
	if Hf != 0 {
		goto a
	}
	if cl != 0 {
		goto fa
	}
	qk = 0
	*(*int32)(unsafe.Add(a, uint32(ch))) = qk
	*(*int32)(unsafe.Add(a, uint32(ca))) = qk
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
l:
	Hz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Hz {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 13
	c = Fn25472(m, 836)
	a = m.M
	HA = m.ExcPending
	if HA != 0 {
		goto a
	}
	if c == 0 {
		goto fb
	}
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+776)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+712)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+648)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+584)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+520)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+456)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+392)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+264)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+200)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c))) = 13
	S = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+772)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+708)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c + 4
	HB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if HB <= 0 {
		goto J
	}
	qn = 0
	jg = 23938192
	jh = qn
	qo = qn
fc:
	HC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = jg
	Fn26706(m, jh+HC, 1, b+736, -1)
	a = m.M
	HD = m.ExcPending
	if HD != 0 {
		goto a
	}
	HE = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = HE
	qp = qo + 1
	HF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if qp < HF {
		jg = jg + 6
		jh = jh - -64
		qo = qp
		goto fc
	}
J:
	HG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < HG {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 13
	d = Fn25472(m, 836)
	a = m.M
	HH = m.ExcPending
	if HH != 0 {
		goto a
	}
	if d == 0 {
		goto fd
	}
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+776)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+712)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+648)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+584)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+520)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+456)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+392)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+328)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+264)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+200)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+136)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(d))) = 13
	U = 24309316
	*(*int32)(unsafe.Add(a, uint32(d)+772)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+708)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+644)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+580)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+516)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d + 4
	HI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if HI <= 0 {
		goto I
	}
	qq = 0
	ji = 23938192
	jj = qq
	qr = qq
fe:
	HJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = ji
	Fn26706(m, jj+HJ, 1, b+736, -1)
	a = m.M
	HK = m.ExcPending
	if HK != 0 {
		goto a
	}
	HL = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = HL
	qs = qr + 1
	HM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if qs < HM {
		ji = ji + 6
		jj = jj - -64
		qr = qs
		goto fe
	}
I:
	HN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < HN {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 13
	e = Fn25472(m, 836)
	a = m.M
	HO = m.ExcPending
	if HO != 0 {
		goto a
	}
	if e == 0 {
		goto ff
	}
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+776)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+712)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+648)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+584)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+520)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+456)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+392)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+328)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+264)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+200)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+136)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+72)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(e))) = 13
	W = 24309316
	*(*int32)(unsafe.Add(a, uint32(e)+772)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+708)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+644)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+580)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+516)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+452)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+324)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+260)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e + 4
	HP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if HP <= 0 {
		goto K
	}
	qt = 0
	jk = 23938192
	jl = qt
	qu = qt
fg:
	HQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = jk
	Fn26706(m, jl+HQ, 1, b+736, -1)
	a = m.M
	HR = m.ExcPending
	if HR != 0 {
		goto a
	}
	HS = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = HS
	qv = qu + 1
	HT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if qv < HT {
		jk = jk + 6
		jl = jl - -64
		qu = qv
		goto fg
	}
K:
	HU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < HU {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 13
	f = Fn25472(m, 836)
	a = m.M
	HV = m.ExcPending
	if HV != 0 {
		goto a
	}
	if f == 0 {
		goto fh
	}
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+776)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+712)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+648)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+584)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+520)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+456)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+392)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+328)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+264)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+200)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+136)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+72)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(f))) = 13
	Y = 24309316
	*(*int32)(unsafe.Add(a, uint32(f)+772)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+708)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+644)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+580)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+516)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+452)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+388)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+324)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 4
	HW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if HW <= 0 {
		goto L
	}
	qw = 0
	jm = 23938192
	jn = qw
	qx = qw
fi:
	HX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = jm
	Fn26706(m, jn+HX, 1, b+736, -1)
	a = m.M
	HY = m.ExcPending
	if HY != 0 {
		goto a
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = HZ
	qy = qx + 1
	H0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if qy < H0 {
		jm = jm + 6
		jn = jn - -64
		qx = qy
		goto fi
	}
L:
	H1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < H1 {
		co = l0
		a4 = l3
		ar = b
		cp = al
		cq = am
		cr = aT
		cs = aV
		ct = ak
		cu = aU
		cv = aq
		cw = ap
		gt = an
		cx = j
		cy = aS
		gu = ao
		cz = a1
		cA = a2
		cB = a3
		cC = i
		cD = fE
		fN = fF
		cE = aO
		cF = aP
		cG = aY
		cH = O
		cI = aX
		cJ = ck
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 13
	g = Fn25472(m, 836)
	a = m.M
	H2 = m.ExcPending
	if H2 != 0 {
		goto a
	}
	if g == 0 {
		goto fj
	}
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+776)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+712)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+648)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+584)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+520)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+456)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+392)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+328)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+264)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+200)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+136)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+72)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(g))) = 13
	aa = 24309316
	*(*int32)(unsafe.Add(a, uint32(g)+772)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+708)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+644)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+580)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+516)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+452)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+388)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+260)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+132)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g + 4
	H3 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if H3 <= 0 {
		goto M
	}
	qA = 0
	jo = 23938192
	jp = qA
	qB = qA
fk:
	H4 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = jo
	Fn26706(m, jp+H4, 1, b+736, -1)
	a = m.M
	H5 = m.ExcPending
	if H5 != 0 {
		goto a
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H6
	qC = qB + 1
	H7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if qC < H7 {
		jo = jo + 6
		jp = jp - -64
		qB = qC
		goto fk
	}
M:
	H8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < H8 {
		cK = l0
		a5 = l3
		as = b
		cL = al
		gv = am
		cM = aT
		cN = aV
		cO = ak
		cP = aU
		cQ = aq
		cR = ap
		cS = an
		cT = j
		gw = aS
		fO = ao
		cU = a1
		cV = a2
		cW = a3
		cX = i
		cY = aO
		cZ = aP
		c0 = aY
		c1 = O
		c2 = aX
		c3 = ck
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 13
	h = Fn25472(m, 836)
	a = m.M
	H9 = m.ExcPending
	if H9 != 0 {
		goto a
	}
	if h == 0 {
		goto fl
	}
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+776)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+712)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+648)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+584)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+520)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+456)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+392)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+328)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+264)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+200)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+136)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+72)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(h))) = 13
	ac = 24309316
	*(*int32)(unsafe.Add(a, uint32(h)+772)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+708)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+644)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+580)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+516)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+452)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+388)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+324)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+132)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(a0))) = h + 4
	Ia = *(*int32)(unsafe.Add(a, uint32(aR)))
	if Ia <= 0 {
		co = l0
		a4 = l3
		ar = b
		cp = al
		cq = am
		cr = aT
		cs = aV
		ct = ak
		cu = aU
		cv = aq
		cw = ap
		gt = an
		cx = j
		cy = aS
		gu = ao
		cz = a1
		cA = a2
		cB = a3
		cC = i
		cD = fE
		fN = fF
		cE = aO
		cF = aP
		cG = aY
		cH = O
		cI = aX
		cJ = ck
		goto N
	}
	qD = 0
	jq = 23938192
	jr = qD
	qE = qD
fm:
	Ib = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = jq
	Fn26706(m, jr+Ib, 1, b+736, -1)
	a = m.M
	Ic = m.ExcPending
	if Ic != 0 {
		goto a
	}
	Id = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Id
	qF = qE + 1
	Ie = *(*int32)(unsafe.Add(a, uint32(aR)))
	if qF < Ie {
		jq = jq + 6
		jr = jr - -64
		qE = qF
		goto fm
	}
	co = l0
	a4 = l3
	ar = b
	cp = al
	cq = am
	cr = aT
	cs = aV
	ct = ak
	cu = aU
	cv = aq
	cw = ap
	gt = an
	cx = j
	cy = aS
	gu = ao
	cz = a1
	cA = a2
	cB = a3
	cC = i
	cD = fE
	fN = fF
	cE = aO
	cF = aP
	cG = aY
	cH = O
	cI = aX
	cJ = ck
N:
	If = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 0 < If {
		c4 = co
		a6 = a4
		at = ar
		gx = cp
		fP = cq
		c5 = cr
		c6 = cs
		c7 = ct
		c8 = cu
		gy = cv
		c9 = cw
		da = cx
		db = cy
		dc = cz
		dd = cA
		de = cB
		df = cC
		dg = cE
		dh = cF
		di = cG
		dj = cH
		dk = cI
		dl = cJ
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = 8
	k = Fn25472(m, 516)
	a = m.M
	Ig = m.ExcPending
	if Ig != 0 {
		goto a
	}
	if k == 0 {
		goto fn
	}
	bU = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+456)) = uint16(bU)
	*(*uint16)(unsafe.Add(a, uint32(k)+392)) = uint16(bU)
	*(*uint16)(unsafe.Add(a, uint32(k)+328)) = uint16(bU)
	*(*uint16)(unsafe.Add(a, uint32(k)+264)) = uint16(bU)
	*(*uint16)(unsafe.Add(a, uint32(k)+200)) = uint16(bU)
	*(*uint16)(unsafe.Add(a, uint32(k)+136)) = uint16(bU)
	*(*uint16)(unsafe.Add(a, uint32(k)+72)) = uint16(bU)
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(k))) = 8
	bV = 24309316
	*(*int32)(unsafe.Add(a, uint32(k)+452)) = bV
	*(*int32)(unsafe.Add(a, uint32(k)+388)) = bV
	*(*int32)(unsafe.Add(a, uint32(k)+324)) = bV
	*(*int32)(unsafe.Add(a, uint32(k)+260)) = bV
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = bV
	*(*int32)(unsafe.Add(a, uint32(k)+132)) = bV
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(fN))) = k + 4
	Ih = *(*int32)(unsafe.Add(a, uint32(cD)))
	if Ih <= 0 {
		cK = co
		a5 = a4
		as = ar
		cL = cp
		gv = cq
		cM = cr
		cN = cs
		cO = ct
		cP = cu
		cQ = cv
		cR = cw
		cS = gt
		cT = cx
		gw = cy
		fO = gu
		cU = cz
		cV = cA
		cW = cB
		cX = cC
		cY = cE
		cZ = cF
		c0 = cG
		c1 = cH
		c2 = cI
		c3 = cJ
		goto O
	}
	qH = 0
	js = 23938272
	jt = qH
	qI = qH
fo:
	Ii = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(ar)+736)) = js
	Fn26706(m, jt+Ii, 1, ar+736, -1)
	a = m.M
	Ij = m.ExcPending
	if Ij != 0 {
		goto a
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(ar)+736))
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = Ik
	qJ = qI + 1
	Il = *(*int32)(unsafe.Add(a, uint32(cD)))
	if qJ < Il {
		js = js + 4
		jt = jt - -64
		qI = qJ
		goto fo
	}
	cK = co
	a5 = a4
	as = ar
	cL = cp
	gv = cq
	cM = cr
	cN = cs
	cO = ct
	cP = cu
	cQ = cv
	cR = cw
	cS = gt
	cT = cx
	gw = cy
	fO = gu
	cU = cz
	cV = cA
	cW = cB
	cX = cC
	cY = cE
	cZ = cF
	c0 = cG
	c1 = cH
	c2 = cI
	c3 = cJ
O:
	Im = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 0 < Im {
		dm = cK
		a7 = a5
		au = as
		fQ = cL
		gz = cM
		dn = cN
		do = cO
		dp = cP
		dq = cQ
		dr = cR
		ds = cT
		gA = cU
		dt = cV
		du = cW
		dv = cX
		dw = cY
		dx = cZ
		dy = c0
		dz = c1
		dA = c2
		dB = c3
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = 8
	l = Fn25472(m, 516)
	a = m.M
	In = m.ExcPending
	if In != 0 {
		goto a
	}
	if l == 0 {
		goto fp
	}
	bW = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+456)) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(l)+392)) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(l)+328)) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(l)+264)) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(l)+200)) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(l)+136)) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(l)+72)) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(l))) = 8
	bX = 24309316
	*(*int32)(unsafe.Add(a, uint32(l)+452)) = bX
	*(*int32)(unsafe.Add(a, uint32(l)+388)) = bX
	*(*int32)(unsafe.Add(a, uint32(l)+324)) = bX
	*(*int32)(unsafe.Add(a, uint32(l)+260)) = bX
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = bX
	*(*int32)(unsafe.Add(a, uint32(l)+132)) = bX
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = bX
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(fO))) = l + 4
	Io = *(*int32)(unsafe.Add(a, uint32(cS)))
	if Io <= 0 {
		c4 = cK
		a6 = a5
		at = as
		gx = cL
		fP = gv
		c5 = cM
		c6 = cN
		c7 = cO
		c8 = cP
		gy = cQ
		c9 = cR
		da = cT
		db = gw
		dc = cU
		dd = cV
		de = cW
		df = cX
		dg = cY
		dh = cZ
		di = c0
		dj = c1
		dk = c2
		dl = c3
		goto P
	}
	qK = 0
	ju = 23938272
	jv = qK
	qL = qK
fq:
	Ip = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(as)+736)) = ju
	Fn26706(m, jv+Ip, 1, as+736, -1)
	a = m.M
	Iq = m.ExcPending
	if Iq != 0 {
		goto a
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(as)+736))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = Ir
	qM = qL + 1
	Is = *(*int32)(unsafe.Add(a, uint32(cS)))
	if qM < Is {
		ju = ju + 4
		jv = jv - -64
		qL = qM
		goto fq
	}
	c4 = cK
	a6 = a5
	at = as
	gx = cL
	fP = gv
	c5 = cM
	c6 = cN
	c7 = cO
	c8 = cP
	gy = cQ
	c9 = cR
	da = cT
	db = gw
	dc = cU
	dd = cV
	de = cW
	df = cX
	dg = cY
	dh = cZ
	di = c0
	dj = c1
	dk = c2
	dl = c3
P:
	It = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 0 < It {
		dC = c4
		a8 = a6
		av = at
		fR = c5
		dD = c6
		dE = c7
		gB = c8
		dF = c9
		dG = da
		dH = dc
		gC = dd
		dI = de
		dJ = df
		dK = dg
		dL = dh
		dM = di
		dN = dj
		dO = dk
		dP = dl
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = 8
	n = Fn25472(m, 516)
	a = m.M
	Iu = m.ExcPending
	if Iu != 0 {
		goto a
	}
	if n == 0 {
		goto fr
	}
	bY = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+456)) = uint16(bY)
	*(*uint16)(unsafe.Add(a, uint32(n)+392)) = uint16(bY)
	*(*uint16)(unsafe.Add(a, uint32(n)+328)) = uint16(bY)
	*(*uint16)(unsafe.Add(a, uint32(n)+264)) = uint16(bY)
	*(*uint16)(unsafe.Add(a, uint32(n)+200)) = uint16(bY)
	*(*uint16)(unsafe.Add(a, uint32(n)+136)) = uint16(bY)
	*(*uint16)(unsafe.Add(a, uint32(n)+72)) = uint16(bY)
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(n))) = 8
	bZ = 24309316
	*(*int32)(unsafe.Add(a, uint32(n)+452)) = bZ
	*(*int32)(unsafe.Add(a, uint32(n)+388)) = bZ
	*(*int32)(unsafe.Add(a, uint32(n)+324)) = bZ
	*(*int32)(unsafe.Add(a, uint32(n)+260)) = bZ
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = bZ
	*(*int32)(unsafe.Add(a, uint32(n)+132)) = bZ
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = bZ
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(fP))) = n + 4
	Iv = *(*int32)(unsafe.Add(a, uint32(db)))
	if Iv <= 0 {
		dm = c4
		a7 = a6
		au = at
		fQ = gx
		gz = c5
		dn = c6
		do = c7
		dp = c8
		dq = gy
		dr = c9
		ds = da
		gA = dc
		dt = dd
		du = de
		dv = df
		dw = dg
		dx = dh
		dy = di
		dz = dj
		dA = dk
		dB = dl
		goto Q
	}
	qP = 0
	jw = 23938272
	jx = qP
	qQ = qP
fs:
	Iw = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(at)+736)) = jw
	Fn26706(m, jx+Iw, 1, at+736, -1)
	a = m.M
	Ix = m.ExcPending
	if Ix != 0 {
		goto a
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(at)+736))
	*(*int32)(unsafe.Add(a, uint32(at)+60)) = Iy
	qR = qQ + 1
	Iz = *(*int32)(unsafe.Add(a, uint32(db)))
	if qR < Iz {
		jw = jw + 4
		jx = jx - -64
		qQ = qR
		goto fs
	}
	dm = c4
	a7 = a6
	au = at
	fQ = gx
	gz = c5
	dn = c6
	do = c7
	dp = c8
	dq = gy
	dr = c9
	ds = da
	gA = dc
	dt = dd
	du = de
	dv = df
	dw = dg
	dx = dh
	dy = di
	dz = dj
	dA = dk
	dB = dl
Q:
	IA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 0 < IA {
		dQ = dm
		a9 = a7
		aw = au
		gD = dn
		dR = do
		fS = dp
		dS = dr
		dT = ds
		dU = dt
		gE = du
		dV = dv
		dW = dw
		dX = dx
		dY = dy
		dZ = dz
		d0 = dA
		d1 = dB
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = 8
	o = Fn25472(m, 516)
	a = m.M
	IB = m.ExcPending
	if IB != 0 {
		goto a
	}
	if o == 0 {
		goto ft
	}
	b0 = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+456)) = uint16(b0)
	*(*uint16)(unsafe.Add(a, uint32(o)+392)) = uint16(b0)
	*(*uint16)(unsafe.Add(a, uint32(o)+328)) = uint16(b0)
	*(*uint16)(unsafe.Add(a, uint32(o)+264)) = uint16(b0)
	*(*uint16)(unsafe.Add(a, uint32(o)+200)) = uint16(b0)
	*(*uint16)(unsafe.Add(a, uint32(o)+136)) = uint16(b0)
	*(*uint16)(unsafe.Add(a, uint32(o)+72)) = uint16(b0)
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(b0)
	*(*int32)(unsafe.Add(a, uint32(o))) = 8
	b1 = 24309316
	*(*int32)(unsafe.Add(a, uint32(o)+452)) = b1
	*(*int32)(unsafe.Add(a, uint32(o)+388)) = b1
	*(*int32)(unsafe.Add(a, uint32(o)+324)) = b1
	*(*int32)(unsafe.Add(a, uint32(o)+260)) = b1
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = b1
	*(*int32)(unsafe.Add(a, uint32(o)+132)) = b1
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = b1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = o + 4
	IC = *(*int32)(unsafe.Add(a, uint32(dq)))
	if IC <= 0 {
		dC = dm
		a8 = a7
		av = au
		fR = gz
		dD = dn
		dE = do
		gB = dp
		dF = dr
		dG = ds
		dH = gA
		gC = dt
		dI = du
		dJ = dv
		dK = dw
		dL = dx
		dM = dy
		dN = dz
		dO = dA
		dP = dB
		goto R
	}
	qS = 0
	jy = 23938272
	jz = qS
	qT = qS
fu:
	ID = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(au)+736)) = jy
	Fn26706(m, jz+ID, 1, au+736, -1)
	a = m.M
	IE = m.ExcPending
	if IE != 0 {
		goto a
	}
	IF = *(*int32)(unsafe.Add(a, uint32(au)+736))
	*(*int32)(unsafe.Add(a, uint32(au)+56)) = IF
	qU = qT + 1
	IG = *(*int32)(unsafe.Add(a, uint32(dq)))
	if qU < IG {
		jy = jy + 4
		jz = jz - -64
		qT = qU
		goto fu
	}
	dC = dm
	a8 = a7
	av = au
	fR = gz
	dD = dn
	dE = do
	gB = dp
	dF = dr
	dG = ds
	dH = gA
	gC = dt
	dI = du
	dJ = dv
	dK = dw
	dL = dx
	dM = dy
	dN = dz
	dO = dA
	dP = dB
R:
	IH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 0 < IH {
		d2 = dC
		ba = a8
		ax = av
		fT = dD
		gF = dE
		gG = dF
		d3 = dG
		d4 = dI
		d5 = dJ
		d6 = dK
		d7 = dL
		d8 = dM
		d9 = dN
		ea = dO
		eb = dP
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = 8
	p = Fn25472(m, 516)
	a = m.M
	II = m.ExcPending
	if II != 0 {
		goto a
	}
	if p == 0 {
		goto fv
	}
	b2 = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+456)) = uint16(b2)
	*(*uint16)(unsafe.Add(a, uint32(p)+392)) = uint16(b2)
	*(*uint16)(unsafe.Add(a, uint32(p)+328)) = uint16(b2)
	*(*uint16)(unsafe.Add(a, uint32(p)+264)) = uint16(b2)
	*(*uint16)(unsafe.Add(a, uint32(p)+200)) = uint16(b2)
	*(*uint16)(unsafe.Add(a, uint32(p)+136)) = uint16(b2)
	*(*uint16)(unsafe.Add(a, uint32(p)+72)) = uint16(b2)
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(p))) = 8
	b3 = 24309316
	*(*int32)(unsafe.Add(a, uint32(p)+452)) = b3
	*(*int32)(unsafe.Add(a, uint32(p)+388)) = b3
	*(*int32)(unsafe.Add(a, uint32(p)+324)) = b3
	*(*int32)(unsafe.Add(a, uint32(p)+260)) = b3
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = b3
	*(*int32)(unsafe.Add(a, uint32(p)+132)) = b3
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = b3
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(fR))) = p + 4
	IJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if IJ <= 0 {
		dQ = dC
		a9 = a8
		aw = av
		gD = dD
		dR = dE
		fS = gB
		dS = dF
		dT = dG
		dU = gC
		gE = dI
		dV = dJ
		dW = dK
		dX = dL
		dY = dM
		dZ = dN
		d0 = dO
		d1 = dP
		goto S
	}
	qX = 0
	jA = 23938272
	jB = qX
	qY = qX
fw:
	IK = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(av)+736)) = jA
	Fn26706(m, jB+IK, 1, av+736, -1)
	a = m.M
	IL = m.ExcPending
	if IL != 0 {
		goto a
	}
	IM = *(*int32)(unsafe.Add(a, uint32(av)+736))
	*(*int32)(unsafe.Add(a, uint32(av)+52)) = IM
	qZ = qY + 1
	IN = *(*int32)(unsafe.Add(a, uint32(dH)))
	if qZ < IN {
		jA = jA + 4
		jB = jB - -64
		qY = qZ
		goto fw
	}
	dQ = dC
	a9 = a8
	aw = av
	gD = dD
	dR = dE
	fS = gB
	dS = dF
	dT = dG
	dU = gC
	gE = dI
	dV = dJ
	dW = dK
	dX = dL
	dY = dM
	dZ = dN
	d0 = dO
	d1 = dP
S:
	IO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 0 < IO {
		ec = dQ
		bb = a9
		ay = aw
		fU = dR
		ed = dS
		ee = dT
		ef = dV
		eg = dW
		eh = dX
		ei = dY
		ej = dZ
		ek = d0
		el = d1
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = 8
	q = Fn25472(m, 516)
	a = m.M
	IP = m.ExcPending
	if IP != 0 {
		goto a
	}
	if q == 0 {
		goto fx
	}
	b4 = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+456)) = uint16(b4)
	*(*uint16)(unsafe.Add(a, uint32(q)+392)) = uint16(b4)
	*(*uint16)(unsafe.Add(a, uint32(q)+328)) = uint16(b4)
	*(*uint16)(unsafe.Add(a, uint32(q)+264)) = uint16(b4)
	*(*uint16)(unsafe.Add(a, uint32(q)+200)) = uint16(b4)
	*(*uint16)(unsafe.Add(a, uint32(q)+136)) = uint16(b4)
	*(*uint16)(unsafe.Add(a, uint32(q)+72)) = uint16(b4)
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(q))) = 8
	b5 = 24309316
	*(*int32)(unsafe.Add(a, uint32(q)+452)) = b5
	*(*int32)(unsafe.Add(a, uint32(q)+388)) = b5
	*(*int32)(unsafe.Add(a, uint32(q)+324)) = b5
	*(*int32)(unsafe.Add(a, uint32(q)+260)) = b5
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = b5
	*(*int32)(unsafe.Add(a, uint32(q)+132)) = b5
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = b5
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(fS))) = q + 4
	IQ = *(*int32)(unsafe.Add(a, uint32(dU)))
	if IQ <= 0 {
		d2 = dQ
		ba = a9
		ax = aw
		fT = gD
		gF = dR
		gG = dS
		d3 = dT
		d4 = gE
		d5 = dV
		d6 = dW
		d7 = dX
		d8 = dY
		d9 = dZ
		ea = d0
		eb = d1
		goto T
	}
	q0 = 0
	jC = 23938272
	jD = q0
	q1 = q0
fy:
	IR = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(aw)+736)) = jC
	Fn26706(m, jD+IR, 1, aw+736, -1)
	a = m.M
	IS = m.ExcPending
	if IS != 0 {
		goto a
	}
	IT = *(*int32)(unsafe.Add(a, uint32(aw)+736))
	*(*int32)(unsafe.Add(a, uint32(aw)+48)) = IT
	q2 = q1 + 1
	IU = *(*int32)(unsafe.Add(a, uint32(dU)))
	if q2 < IU {
		jC = jC + 4
		jD = jD - -64
		q1 = q2
		goto fy
	}
	d2 = dQ
	ba = a9
	ax = aw
	fT = gD
	gF = dR
	gG = dS
	d3 = dT
	d4 = gE
	d5 = dV
	d6 = dW
	d7 = dX
	d8 = dY
	d9 = dZ
	ea = d0
	eb = d1
T:
	IV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 0 < IV {
		ad = d2
		bc = ba
		az = ax
		em = d3
		en = d5
		eo = d6
		ep = d7
		eq = d8
		er = d9
		es = ea
		et = eb
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = 8
	r = Fn25472(m, 516)
	a = m.M
	IW = m.ExcPending
	if IW != 0 {
		goto a
	}
	if r == 0 {
		goto fz
	}
	b6 = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+456)) = uint16(b6)
	*(*uint16)(unsafe.Add(a, uint32(r)+392)) = uint16(b6)
	*(*uint16)(unsafe.Add(a, uint32(r)+328)) = uint16(b6)
	*(*uint16)(unsafe.Add(a, uint32(r)+264)) = uint16(b6)
	*(*uint16)(unsafe.Add(a, uint32(r)+200)) = uint16(b6)
	*(*uint16)(unsafe.Add(a, uint32(r)+136)) = uint16(b6)
	*(*uint16)(unsafe.Add(a, uint32(r)+72)) = uint16(b6)
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(r))) = 8
	b7 = 24309316
	*(*int32)(unsafe.Add(a, uint32(r)+452)) = b7
	*(*int32)(unsafe.Add(a, uint32(r)+388)) = b7
	*(*int32)(unsafe.Add(a, uint32(r)+324)) = b7
	*(*int32)(unsafe.Add(a, uint32(r)+260)) = b7
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = b7
	*(*int32)(unsafe.Add(a, uint32(r)+132)) = b7
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = b7
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(fT))) = r + 4
	IX = *(*int32)(unsafe.Add(a, uint32(d4)))
	if IX <= 0 {
		ec = d2
		bb = ba
		ay = ax
		fU = gF
		ed = gG
		ee = d3
		ef = d5
		eg = d6
		eh = d7
		ei = d8
		ej = d9
		ek = ea
		el = eb
		goto U
	}
	q5 = 0
	jE = 23938272
	jF = q5
	q6 = q5
fA:
	IY = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(ax)+736)) = jE
	Fn26706(m, jF+IY, 1, ax+736, -1)
	a = m.M
	IZ = m.ExcPending
	if IZ != 0 {
		goto a
	}
	I0 = *(*int32)(unsafe.Add(a, uint32(ax)+736))
	*(*int32)(unsafe.Add(a, uint32(ax)+44)) = I0
	q7 = q6 + 1
	I1 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if q7 < I1 {
		jE = jE + 4
		jF = jF - -64
		q6 = q7
		goto fA
	}
	ec = d2
	bb = ba
	ay = ax
	fU = gF
	ed = gG
	ee = d3
	ef = d5
	eg = d6
	eh = d7
	ei = d8
	ej = d9
	ek = ea
	el = eb
U:
	I2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 0 < I2 {
		ae = ec
		bd = bb
		aA = ay
		ev = ee
		ew = ef
		ex = eg
		ey = eh
		ez = ei
		eA = ej
		eB = ek
		eC = el
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = 8
	s = Fn25472(m, 516)
	a = m.M
	I3 = m.ExcPending
	if I3 != 0 {
		goto a
	}
	if s == 0 {
		goto fB
	}
	b8 = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+456)) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(s)+392)) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(s)+328)) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(s)+264)) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(s)+200)) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(s)+136)) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(s)+72)) = uint16(b8)
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(s))) = 8
	b9 = 24309316
	*(*int32)(unsafe.Add(a, uint32(s)+452)) = b9
	*(*int32)(unsafe.Add(a, uint32(s)+388)) = b9
	*(*int32)(unsafe.Add(a, uint32(s)+324)) = b9
	*(*int32)(unsafe.Add(a, uint32(s)+260)) = b9
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = b9
	*(*int32)(unsafe.Add(a, uint32(s)+132)) = b9
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = b9
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(fU))) = s + 4
	I4 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if I4 <= 0 {
		ad = ec
		bc = bb
		az = ay
		em = ee
		en = ef
		eo = eg
		ep = eh
		eq = ei
		er = ej
		es = ek
		et = el
		goto V
	}
	q8 = 0
	jG = 23938272
	jH = q8
	q9 = q8
fC:
	I5 = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(ay)+736)) = jG
	Fn26706(m, jH+I5, 1, ay+736, -1)
	a = m.M
	I6 = m.ExcPending
	if I6 != 0 {
		goto a
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(ay)+736))
	*(*int32)(unsafe.Add(a, uint32(ay)+40)) = I7
	ra = q9 + 1
	I8 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if ra < I8 {
		jG = jG + 4
		jH = jH - -64
		q9 = ra
		goto fC
	}
	ad = ec
	bc = bb
	az = ay
	em = ee
	en = ef
	eo = eg
	ep = eh
	eq = ei
	er = ej
	es = ek
	et = el
V:
	I9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 0 < I9 {
		af = ad
		be = bc
		aB = az
		eE = em
		eF = en
		eG = eo
		eH = ep
		eI = eq
		eJ = er
		eK = es
		eL = et
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+144)) = 2
	eu = Fn25472(m, 132)
	a = m.M
	Ja = m.ExcPending
	if Ja != 0 {
		goto a
	}
	if eu == 0 {
		goto fD
	}
	jI = 2
	*(*uint16)(unsafe.Add(a, uint32(eu)+72)) = uint16(jI)
	*(*uint16)(unsafe.Add(a, uint32(eu)+8)) = uint16(jI)
	*(*int32)(unsafe.Add(a, uint32(eu))) = jI
	rd = 24309316
	*(*int32)(unsafe.Add(a, uint32(eu)+68)) = rd
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = rd
	*(*int32)(unsafe.Add(a, uint32(ad)+140)) = eu + 4
	Jb = *(*int32)(unsafe.Add(a, uint32(ad)+144))
	if Jb <= 0 {
		ae = ad
		bd = bc
		aA = az
		ev = em
		ew = en
		ex = eo
		ey = ep
		ez = eq
		eA = er
		eB = es
		eC = et
		goto W
	}
	re = 0
	jJ = 23938304
	jK = re
	rf = re
fE:
	Jc = *(*int32)(unsafe.Add(a, uint32(ad)+140))
	*(*int32)(unsafe.Add(a, uint32(az)+736)) = jJ
	Fn26706(m, jK+Jc, 1, az+736, -1)
	a = m.M
	Jd = m.ExcPending
	if Jd != 0 {
		goto a
	}
	Je = *(*int32)(unsafe.Add(a, uint32(az)+736))
	*(*int32)(unsafe.Add(a, uint32(az)+36)) = Je
	rg = rf + 1
	Jf = *(*int32)(unsafe.Add(a, uint32(ad)+144))
	if rg < Jf {
		jJ = jJ + 6
		jK = jK - -64
		rf = rg
		goto fE
	}
	ae = ad
	bd = bc
	aA = az
	ev = em
	ew = en
	ex = eo
	ey = ep
	ez = eq
	eA = er
	eB = es
	eC = et
W:
	Jg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 0 < Jg {
		ag = ae
		bf = bd
		aD = aA
		eM = ev
		eN = ew
		eO = ex
		eP = ey
		eQ = ez
		eR = eA
		eS = eB
		eT = eC
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+160)) = 2
	eD = Fn25472(m, 132)
	a = m.M
	Jh = m.ExcPending
	if Jh != 0 {
		goto a
	}
	if eD == 0 {
		goto fF
	}
	jL = 2
	*(*uint16)(unsafe.Add(a, uint32(eD)+72)) = uint16(jL)
	*(*uint16)(unsafe.Add(a, uint32(eD)+8)) = uint16(jL)
	*(*int32)(unsafe.Add(a, uint32(eD))) = jL
	rh = 24309316
	*(*int32)(unsafe.Add(a, uint32(eD)+68)) = rh
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = rh
	*(*int32)(unsafe.Add(a, uint32(ae)+156)) = eD + 4
	Ji = *(*int32)(unsafe.Add(a, uint32(ae)+160))
	if Ji <= 0 {
		af = ae
		be = bd
		aB = aA
		eE = ev
		eF = ew
		eG = ex
		eH = ey
		eI = ez
		eJ = eA
		eK = eB
		eL = eC
		goto X
	}
	ri = 0
	jM = 23938304
	jN = ri
	rj = ri
fG:
	Jj = *(*int32)(unsafe.Add(a, uint32(ae)+156))
	*(*int32)(unsafe.Add(a, uint32(aA)+736)) = jM
	Fn26706(m, jN+Jj, 1, aA+736, -1)
	a = m.M
	Jk = m.ExcPending
	if Jk != 0 {
		goto a
	}
	Jl = *(*int32)(unsafe.Add(a, uint32(aA)+736))
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = Jl
	rk = rj + 1
	Jm = *(*int32)(unsafe.Add(a, uint32(ae)+160))
	if rk < Jm {
		jM = jM + 6
		jN = jN - -64
		rj = rk
		goto fG
	}
	af = ae
	be = bd
	aB = aA
	eE = ev
	eF = ew
	eG = ex
	eH = ey
	eI = ez
	eJ = eA
	eK = eB
	eL = eC
X:
	Jn = *(*int32)(unsafe.Add(a, uint32(be)))
	if 0 < Jn {
		ah = af
		bg = be
		aF = aB
		eU = eE
		eV = eF
		eW = eG
		eX = eH
		eY = eI
		eZ = eJ
		e0 = eK
		e1 = eL
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(af)+232)) = 4
	aC = Fn25472(m, 260)
	a = m.M
	Jo = m.ExcPending
	if Jo != 0 {
		goto a
	}
	if aC == 0 {
		goto fH
	}
	h0 = 2
	*(*uint16)(unsafe.Add(a, uint32(aC)+200)) = uint16(h0)
	*(*uint16)(unsafe.Add(a, uint32(aC)+136)) = uint16(h0)
	*(*uint16)(unsafe.Add(a, uint32(aC)+72)) = uint16(h0)
	*(*uint16)(unsafe.Add(a, uint32(aC)+8)) = uint16(h0)
	rl = 4
	*(*int32)(unsafe.Add(a, uint32(aC))) = rl
	h1 = 24309316
	*(*int32)(unsafe.Add(a, uint32(aC)+196)) = h1
	*(*int32)(unsafe.Add(a, uint32(aC)+132)) = h1
	*(*int32)(unsafe.Add(a, uint32(aC)+68)) = h1
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = h1
	*(*int32)(unsafe.Add(a, uint32(af)+228)) = aC + rl
	Jp = *(*int32)(unsafe.Add(a, uint32(af)+232))
	if Jp <= 0 {
		ag = af
		bf = be
		aD = aB
		eM = eE
		eN = eF
		eO = eG
		eP = eH
		eQ = eI
		eR = eJ
		eS = eK
		eT = eL
		goto Y
	}
	rm = 0
	jO = 23938320
	jP = rm
	rn = rm
fI:
	Jq = *(*int32)(unsafe.Add(a, uint32(af)+228))
	*(*int32)(unsafe.Add(a, uint32(aB)+736)) = jO
	Fn26706(m, jP+Jq, 1, aB+736, -1)
	a = m.M
	Jr = m.ExcPending
	if Jr != 0 {
		goto a
	}
	Js = *(*int32)(unsafe.Add(a, uint32(aB)+736))
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = Js
	ro = rn + 1
	Jt = *(*int32)(unsafe.Add(a, uint32(af)+232))
	if ro < Jt {
		jO = jO + 4
		jP = jP - -64
		rn = ro
		goto fI
	}
	ag = af
	bf = be
	aD = aB
	eM = eE
	eN = eF
	eO = eG
	eP = eH
	eQ = eI
	eR = eJ
	eS = eK
	eT = eL
Y:
	Ju = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 0 < Ju {
		ai = ag
		bh = bf
		aH = aD
		e2 = eM
		e3 = eN
		e4 = eO
		e5 = eP
		e6 = eQ
		e7 = eR
		e8 = eS
		e9 = eT
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+240)) = 4
	aE = Fn25472(m, 260)
	a = m.M
	Jv = m.ExcPending
	if Jv != 0 {
		goto a
	}
	if aE == 0 {
		goto fJ
	}
	h2 = 2
	*(*uint16)(unsafe.Add(a, uint32(aE)+200)) = uint16(h2)
	*(*uint16)(unsafe.Add(a, uint32(aE)+136)) = uint16(h2)
	*(*uint16)(unsafe.Add(a, uint32(aE)+72)) = uint16(h2)
	*(*uint16)(unsafe.Add(a, uint32(aE)+8)) = uint16(h2)
	rp = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = rp
	h3 = 24309316
	*(*int32)(unsafe.Add(a, uint32(aE)+196)) = h3
	*(*int32)(unsafe.Add(a, uint32(aE)+132)) = h3
	*(*int32)(unsafe.Add(a, uint32(aE)+68)) = h3
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = h3
	*(*int32)(unsafe.Add(a, uint32(ag)+236)) = aE + rp
	Jw = *(*int32)(unsafe.Add(a, uint32(ag)+240))
	if Jw <= 0 {
		ah = ag
		bg = bf
		aF = aD
		eU = eM
		eV = eN
		eW = eO
		eX = eP
		eY = eQ
		eZ = eR
		e0 = eS
		e1 = eT
		goto Z
	}
	rq = 0
	jQ = 23938320
	jR = rq
	rr = rq
fK:
	Jx = *(*int32)(unsafe.Add(a, uint32(ag)+236))
	*(*int32)(unsafe.Add(a, uint32(aD)+736)) = jQ
	Fn26706(m, jR+Jx, 1, aD+736, -1)
	a = m.M
	Jy = m.ExcPending
	if Jy != 0 {
		goto a
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(aD)+736))
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = Jz
	rs = rr + 1
	JA = *(*int32)(unsafe.Add(a, uint32(ag)+240))
	if rs < JA {
		jQ = jQ + 4
		jR = jR - -64
		rr = rs
		goto fK
	}
	ah = ag
	bg = bf
	aF = aD
	eU = eM
	eV = eN
	eW = eO
	eX = eP
	eY = eQ
	eZ = eR
	e0 = eS
	e1 = eT
Z:
	JB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 0 < JB {
		aJ = ah
		fa = bg
		aK = aF
		fb = eU
		fc = eV
		fd = eW
		fe = eX
		ff = eY
		fg = eZ
		fh = e0
		fi = e1
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+248)) = 4
	aG = Fn25472(m, 260)
	a = m.M
	JC = m.ExcPending
	if JC != 0 {
		goto a
	}
	if aG == 0 {
		goto fL
	}
	h4 = 2
	*(*uint16)(unsafe.Add(a, uint32(aG)+200)) = uint16(h4)
	*(*uint16)(unsafe.Add(a, uint32(aG)+136)) = uint16(h4)
	*(*uint16)(unsafe.Add(a, uint32(aG)+72)) = uint16(h4)
	*(*uint16)(unsafe.Add(a, uint32(aG)+8)) = uint16(h4)
	rt = 4
	*(*int32)(unsafe.Add(a, uint32(aG))) = rt
	h5 = 24309316
	*(*int32)(unsafe.Add(a, uint32(aG)+196)) = h5
	*(*int32)(unsafe.Add(a, uint32(aG)+132)) = h5
	*(*int32)(unsafe.Add(a, uint32(aG)+68)) = h5
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(ah)+244)) = aG + rt
	JD = *(*int32)(unsafe.Add(a, uint32(ah)+248))
	if JD <= 0 {
		ai = ah
		bh = bg
		aH = aF
		e2 = eU
		e3 = eV
		e4 = eW
		e5 = eX
		e6 = eY
		e7 = eZ
		e8 = e0
		e9 = e1
		goto aa
	}
	ru = 0
	jS = 23938320
	jT = ru
	rv = ru
fM:
	JE = *(*int32)(unsafe.Add(a, uint32(ah)+244))
	*(*int32)(unsafe.Add(a, uint32(aF)+736)) = jS
	Fn26706(m, jT+JE, 1, aF+736, -1)
	a = m.M
	JF = m.ExcPending
	if JF != 0 {
		goto a
	}
	JG = *(*int32)(unsafe.Add(a, uint32(aF)+736))
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = JG
	rw = rv + 1
	JH = *(*int32)(unsafe.Add(a, uint32(ah)+248))
	if rw < JH {
		jS = jS + 4
		jT = jT - -64
		rv = rw
		goto fM
	}
	ai = ah
	bh = bg
	aH = aF
	e2 = eU
	e3 = eV
	e4 = eW
	e5 = eX
	e6 = eY
	e7 = eZ
	e8 = e0
	e9 = e1
aa:
	JI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 0 < JI {
		bi = ai
		gH = bh
		aM = aH
		fj = e2
		fk = e3
		fl = e4
		fm = e5
		fn = e6
		fo = e7
		fp = e8
		fq = e9
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+256)) = 4
	aI = Fn25472(m, 260)
	a = m.M
	JJ = m.ExcPending
	if JJ != 0 {
		goto a
	}
	if aI == 0 {
		goto fN
	}
	h6 = 2
	*(*uint16)(unsafe.Add(a, uint32(aI)+200)) = uint16(h6)
	*(*uint16)(unsafe.Add(a, uint32(aI)+136)) = uint16(h6)
	*(*uint16)(unsafe.Add(a, uint32(aI)+72)) = uint16(h6)
	*(*uint16)(unsafe.Add(a, uint32(aI)+8)) = uint16(h6)
	rx = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = rx
	h7 = 24309316
	*(*int32)(unsafe.Add(a, uint32(aI)+196)) = h7
	*(*int32)(unsafe.Add(a, uint32(aI)+132)) = h7
	*(*int32)(unsafe.Add(a, uint32(aI)+68)) = h7
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = h7
	*(*int32)(unsafe.Add(a, uint32(ai)+252)) = aI + rx
	JK = *(*int32)(unsafe.Add(a, uint32(ai)+256))
	if JK <= 0 {
		aJ = ai
		fa = bh
		aK = aH
		fb = e2
		fc = e3
		fd = e4
		fe = e5
		ff = e6
		fg = e7
		fh = e8
		fi = e9
		goto ab
	}
	ry = 0
	jU = 23938320
	jV = ry
	rz = ry
fO:
	JL = *(*int32)(unsafe.Add(a, uint32(ai)+252))
	*(*int32)(unsafe.Add(a, uint32(aH)+736)) = jU
	Fn26706(m, jV+JL, 1, aH+736, -1)
	a = m.M
	JM = m.ExcPending
	if JM != 0 {
		goto a
	}
	JN = *(*int32)(unsafe.Add(a, uint32(aH)+736))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = JN
	rA = rz + 1
	JO = *(*int32)(unsafe.Add(a, uint32(ai)+256))
	if rA < JO {
		jU = jU + 4
		jV = jV - -64
		rz = rA
		goto fO
	}
	aJ = ai
	fa = bh
	aK = aH
	fb = e2
	fc = e3
	fd = e4
	fe = e5
	ff = e6
	fg = e7
	fh = e8
	fi = e9
ab:
	JP = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 0 < JP {
		aW = aK
		fV = fb
		fW = fc
		fX = fd
		fY = fe
		fZ = ff
		f0 = fg
		f1 = fh
		f2 = fi
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+264)) = 4
	aL = Fn25472(m, 260)
	a = m.M
	JQ = m.ExcPending
	if JQ != 0 {
		goto a
	}
	if aL == 0 {
		goto fP
	}
	h8 = 2
	*(*uint16)(unsafe.Add(a, uint32(aL)+200)) = uint16(h8)
	*(*uint16)(unsafe.Add(a, uint32(aL)+136)) = uint16(h8)
	*(*uint16)(unsafe.Add(a, uint32(aL)+72)) = uint16(h8)
	*(*uint16)(unsafe.Add(a, uint32(aL)+8)) = uint16(h8)
	rB = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = rB
	h9 = 24309316
	*(*int32)(unsafe.Add(a, uint32(aL)+196)) = h9
	*(*int32)(unsafe.Add(a, uint32(aL)+132)) = h9
	*(*int32)(unsafe.Add(a, uint32(aL)+68)) = h9
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = h9
	*(*int32)(unsafe.Add(a, uint32(aJ)+260)) = aL + rB
	JR = *(*int32)(unsafe.Add(a, uint32(aJ)+264))
	if JR <= 0 {
		bi = aJ
		gH = fa
		aM = aK
		fj = fb
		fk = fc
		fl = fd
		fm = fe
		fn = ff
		fo = fg
		fp = fh
		fq = fi
		goto ac
	}
	rC = 0
	jW = 23938320
	jX = rC
	rD = rC
fQ:
	JS = *(*int32)(unsafe.Add(a, uint32(aJ)+260))
	*(*int32)(unsafe.Add(a, uint32(aK)+736)) = jW
	Fn26706(m, jX+JS, 1, aK+736, -1)
	a = m.M
	JT = m.ExcPending
	if JT != 0 {
		goto a
	}
	JU = *(*int32)(unsafe.Add(a, uint32(aK)+736))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = JU
	rE = rD + 1
	JV = *(*int32)(unsafe.Add(a, uint32(aJ)+264))
	if rE < JV {
		jW = jW + 4
		jX = jX - -64
		rD = rE
		goto fQ
	}
	bi = aJ
	gH = fa
	aM = aK
	fj = fb
	fk = fc
	fl = fd
	fm = fe
	fn = ff
	fo = fg
	fp = fh
	fq = fi
ac:
	JW = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 0 < JW {
		aW = aM
		fV = fj
		fW = fk
		fX = fl
		fY = fm
		fZ = fn
		f0 = fo
		f1 = fp
		f2 = fq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+272)) = 4
	aN = Fn25472(m, 260)
	a = m.M
	JX = m.ExcPending
	if JX != 0 {
		goto a
	}
	if aN != 0 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = 7
	*(*int64)(unsafe.Add(a, uint32(bi)+268)) = 0
	aW = aM
	fV = fj
	fW = fk
	fX = fl
	fY = fm
	fZ = fn
	f0 = fo
	f1 = fp
	f2 = fq
g:
	*(*int32)(unsafe.Add(a, uint32(aW)+128)) = 23937520
	Fn26706(m, f2, 1, aW+128, 37)
	a = m.M
	J3 = m.ExcPending
	if J3 != 0 {
		goto a
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = J4
	f3 = aW
	ic = fV
	id = fW
	ie = fX
	ig = fY
	ih = fZ
	ii = f0
	ij = f1
aD:
	if ih != 0 {
		goto fS
	}
fT:
	if ij != 0 {
		goto fU
	}
fV:
	if ig != 0 {
		goto fW
	}
fX:
	if ie != 0 {
		goto fY
	}
fZ:
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+168)))
	if Kb == 0 {
		gI = f3
		gJ = ic
		gK = id
		gL = ii
		goto i
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(f3)+160))
	Fn25474(m, Kc)
	a = m.M
	Kd = m.ExcPending
	if Kd != 0 {
		goto a
	}
	gI = f3
	gJ = ic
	gK = id
	gL = ii
	goto i
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f7 = Fn24110(m, l1, b+156)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	iB = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if base.B2i32(f7 == iB)&base.B2i32(k2 <= iB) == iB {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 7
aE:
	if ix == 0 {
		goto o
	}
	Fn26834(m, ix)
	a = m.M
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
	goto o
bJ:
	Fn26834(m, iy)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	goto bK
bL:
	vr = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < vr {
		f6 = kJ
		goto aj
	}
	if cd != 0 {
		goto f1
	}
	kN = 1
f2:
	*(*int32)(unsafe.Add(a, uint32(l3))) = kN
	goto bM
f1:
	vs = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(cd)+88))
	if kK&-268435456 == -536870912 {
		goto f3
	}
	kM = 0
	iA = kJ
f4:
	if kI != 0 {
		goto f5
	}
f6:
	if iA != 0 {
		f6 = iA
		goto aj
	}
	kN = 17
	goto f2
f3:
	kL = kK & 268435455
	if kL != 0 {
		goto f7
	}
	iz = 24327688
f8:
	vu = *(*int32)(unsafe.Add(a, uint32(iz)))
	kM = vu
	iA = iz + 4
	goto f4
f7:
	vt = *(*int32)(unsafe.Add(a, uint32(vs+20)+4))
	iz = vt + kL<<2
	goto f8
f5:
	*(*int32)(unsafe.Add(a, uint32(kI))) = kM
	goto f6
bN:
	N = 0
	goto bO
f0:
	if k2 <= 0 {
		goto f9
	}
	if f7 == 0 {
		goto aE
	}
aF:
	vV = *(*int32)(unsafe.Add(a, uint32(f7)))
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+4))
	m.T0[vW].(func(*base.Module, int32))(m, f7)
	a = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	goto aE
f9:
	iC = Fn26853(m, aO, 23938016, 0, b+156)
	a = m.M
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	iD = Fn26853(m, iC, f7+73, 0, b+156)
	a = m.M
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	iE = Fn26853(m, iD, 23938031, 0, b+156)
	a = m.M
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	vF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+740)) = uint16(vF)
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	k3 = Fn26861(m, iE, 23938039, b+144, b+156)
	a = m.M
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k3
	vH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if vH <= 0 {
		goto ga
	}
	Fn26696(m, b+736)
	a = m.M
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
gb:
	vM = Fn26722(m, fr, b+736)
	a = m.M
	vN = m.ExcPending
	if vN != 0 {
		goto a
	}
	vO = Fn26714(m, b+736)
	a = m.M
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if 0 < vQ {
		goto gc
	}
gd:
	if iE != 0 {
		goto ge
	}
gf:
	if iD != 0 {
		goto gg
	}
gh:
	if iC == 0 {
		goto aF
	}
	Fn26834(m, iC)
	a = m.M
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	goto aF
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = k3
	vI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn26706(m, b+736, 1, b+732, vI)
	a = m.M
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	vK = *(*int32)(unsafe.Add(a, uint32(b)+732))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = vK
	goto gb
gc:
	Fn26696(m, fr)
	a = m.M
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	goto gd
ge:
	Fn26834(m, iE)
	a = m.M
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	goto gf
gg:
	Fn26834(m, iD)
	a = m.M
	vT = m.ExcPending
	if vT != 0 {
		goto a
	}
	goto gh
bR:
	v0 = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+736)) = uint16(v0)
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+4)))
	if v1&1 != 0 {
		goto gi
	}
gj:
	k9 = 0
	v3 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	la = int32(*(*int16)(unsafe.Add(a, uint32(l0)+168)))
	if la < k9 {
		goto gk
	}
	lb = la >> 5
gl:
	v4 = Fn26711(m, fr, k9, lb, b+736, 0, 1)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	goto bS
gi:
	v2 = 2
	*(*uint16)(unsafe.Add(a, uint32(fr)+4)) = uint16(v2)
	goto gj
gk:
	lb = v3
	goto gl
bU:
	f8 = 0
	goto j
bV:
	if i == 0 {
		goto gm
	}
	switch int32(1) {
	case 0:
		goto gn
	case 1:
		goto gp
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto bW
gm:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	f8 = 0
	goto j
gp:
	xR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	f8 = xS
	goto j
gn:
	xP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	f8 = xQ
	goto j
bX:
	f9 = 0
	goto k
bY:
	if i == 0 {
		goto gq
	}
	switch lu {
	case 0:
		goto gr
	case 1:
		goto gs
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto bZ
gq:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	f9 = 0
	goto k
gs:
	x1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	f9 = x2
	goto k
gr:
	xZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	f9 = x0
	goto k
b0:
	iJ = l2
	goto b1
b2:
	ya = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	yb = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gP = ya + yb - 1
	goto b3
b4:
	gQ = aY
	goto b5
al:
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	goto u
b6:
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	goto al
b7:
	ga = lB
	goto b8
b9:
	lD = -1
	goto ca
cb:
	gS = gR
	lF = lE
gt:
	yy = 2
	*(*uint16)(unsafe.Add(a, uint32(gS+4))) = uint16(yy)
	*(*int32)(unsafe.Add(a, uint32(gS))) = 24309316
	lG = gS - -64
	lH = lF - 1
	if lH != 0 {
		gS = lG
		lF = lH
		goto gt
	}
	lI = lG
	goto cc
cd:
	t = lI
gu:
	bk = 2
	*(*uint16)(unsafe.Add(a, uint32(t+452))) = uint16(bk)
	bl = 24309316
	*(*int32)(unsafe.Add(a, uint32(t+448))) = bl
	*(*uint16)(unsafe.Add(a, uint32(t+388))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(t+384))) = bl
	*(*uint16)(unsafe.Add(a, uint32(t+324))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(t+320))) = bl
	*(*uint16)(unsafe.Add(a, uint32(t+260))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(t+256))) = bl
	*(*uint16)(unsafe.Add(a, uint32(t+196))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(t+192))) = bl
	*(*uint16)(unsafe.Add(a, uint32(t+132))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(t+128))) = bl
	*(*uint16)(unsafe.Add(a, uint32(t+68))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(t - -64))) = bl
	*(*uint16)(unsafe.Add(a, uint32(t+4))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	lJ = t + 512
	if lJ != gR+lC {
		t = lJ
		goto gu
	}
	goto ce
am:
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	goto v
cg:
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	goto am
ch:
	gb = lO
	goto ci
cj:
	lQ = -1
	goto ck
cl:
	gV = gU
	lS = lR
gv:
	yN = 2
	*(*uint16)(unsafe.Add(a, uint32(gV+4))) = uint16(yN)
	*(*int32)(unsafe.Add(a, uint32(gV))) = 24309316
	lT = gV - -64
	lU = lS - 1
	if lU != 0 {
		gV = lT
		lS = lU
		goto gv
	}
	lV = lT
	goto cm
cn:
	u = lV
gw:
	bm = 2
	*(*uint16)(unsafe.Add(a, uint32(u+452))) = uint16(bm)
	bn = 24309316
	*(*int32)(unsafe.Add(a, uint32(u+448))) = bn
	*(*uint16)(unsafe.Add(a, uint32(u+388))) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(u+384))) = bn
	*(*uint16)(unsafe.Add(a, uint32(u+324))) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(u+320))) = bn
	*(*uint16)(unsafe.Add(a, uint32(u+260))) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(u+256))) = bn
	*(*uint16)(unsafe.Add(a, uint32(u+196))) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(u+192))) = bn
	*(*uint16)(unsafe.Add(a, uint32(u+132))) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(u+128))) = bn
	*(*uint16)(unsafe.Add(a, uint32(u+68))) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(u - -64))) = bn
	*(*uint16)(unsafe.Add(a, uint32(u+4))) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	lW = u + 512
	if lW != gU+lP {
		u = lW
		goto gw
	}
	goto co
cq:
	y3 = *(*int32)(unsafe.Add(a, uint32(y0)))
	gX = Fn26705(m, b+736, y3, -1)
	a = m.M
	y4 = m.ExcPending
	if y4 != 0 {
		goto a
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	l5 = Fn26443(m, y5, gX)
	a = m.M
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	if l5 != 0 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
gy:
	zc = Fn26714(m, gX)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	goto cr
gx:
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	y8 = Fn26443(m, y7, gX)
	a = m.M
	y9 = m.ExcPending
	if y9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y8
	za = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, za, gX)
	a = m.M
	zb = m.ExcPending
	if zb != 0 {
		goto a
	}
	goto gy
cs:
	zq = *(*int32)(unsafe.Add(a, uint32(zn)))
	gY = Fn26705(m, b+736, zq, -1)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	zs = *(*int32)(unsafe.Add(a, uint32(b)+292))
	l7 = Fn26443(m, zs, gY)
	a = m.M
	zt = m.ExcPending
	if zt != 0 {
		goto a
	}
	if l7 != 0 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
gA:
	zz = Fn26714(m, gY)
	a = m.M
	zA = m.ExcPending
	if zA != 0 {
		goto a
	}
	goto ct
gz:
	zu = *(*int32)(unsafe.Add(a, uint32(b)+348))
	zv = Fn26443(m, zu, gY)
	a = m.M
	zw = m.ExcPending
	if zw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = zv
	zx = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, zx, gY)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	goto gA
cu:
	zM = *(*int32)(unsafe.Add(a, uint32(zK)))
	gZ = Fn26705(m, b+736, zM, -1)
	a = m.M
	zN = m.ExcPending
	if zN != 0 {
		goto a
	}
	zO = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ma = Fn26443(m, zO, gZ)
	a = m.M
	zP = m.ExcPending
	if zP != 0 {
		goto a
	}
	if ma != 0 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
gC:
	zV = Fn26714(m, gZ)
	a = m.M
	zW = m.ExcPending
	if zW != 0 {
		goto a
	}
	zX = *(*int32)(unsafe.Add(a, uint32(l3)))
	mb = zX
	goto cv
gB:
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+348))
	zR = Fn26443(m, zQ, gZ)
	a = m.M
	zS = m.ExcPending
	if zS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ma
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = zR
	zT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, zT, gZ)
	a = m.M
	zU = m.ExcPending
	if zU != 0 {
		goto a
	}
	goto gC
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto w
cw:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto an
cx:
	gc = me
	goto cy
cz:
	mg = -1
	goto cA
cB:
	g1 = g0
	mi = mh
gD:
	zZ = 2
	*(*uint16)(unsafe.Add(a, uint32(g1+4))) = uint16(zZ)
	*(*int32)(unsafe.Add(a, uint32(g1))) = 24309316
	mj = g1 - -64
	mk = mi - 1
	if mk != 0 {
		g1 = mj
		mi = mk
		goto gD
	}
	ml = mj
	goto cC
cD:
	v = ml
gE:
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(v+452))) = uint16(bo)
	bp = 24309316
	*(*int32)(unsafe.Add(a, uint32(v+448))) = bp
	*(*uint16)(unsafe.Add(a, uint32(v+388))) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(v+384))) = bp
	*(*uint16)(unsafe.Add(a, uint32(v+324))) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(v+320))) = bp
	*(*uint16)(unsafe.Add(a, uint32(v+260))) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(v+256))) = bp
	*(*uint16)(unsafe.Add(a, uint32(v+196))) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(v+192))) = bp
	*(*uint16)(unsafe.Add(a, uint32(v+132))) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(v+128))) = bp
	*(*uint16)(unsafe.Add(a, uint32(v+68))) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(v - -64))) = bp
	*(*uint16)(unsafe.Add(a, uint32(v+4))) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	mm = v + 512
	if mm != g0+mf {
		v = mm
		goto gE
	}
	goto cE
cG:
	Ae = *(*int32)(unsafe.Add(a, uint32(Ac)))
	g3 = Fn26705(m, b+736, Ae, -1)
	a = m.M
	Af = m.ExcPending
	if Af != 0 {
		goto a
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+292))
	mr = Fn26443(m, Ag, g3)
	a = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto a
	}
	if mr != 0 {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
gG:
	An = Fn26714(m, g3)
	a = m.M
	Ao = m.ExcPending
	if Ao != 0 {
		goto a
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	ms = Ap
	goto cH
gF:
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+348))
	Aj = Fn26443(m, Ai, g3)
	a = m.M
	Ak = m.ExcPending
	if Ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = mr
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = Aj
	Al = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, Al, g3)
	a = m.M
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	goto gG
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto x
cI:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto ao
cJ:
	gd = mv
	goto cK
cL:
	mx = -1
	goto cM
cN:
	g5 = g4
	mz = my
gH:
	Ar = 2
	*(*uint16)(unsafe.Add(a, uint32(g5+4))) = uint16(Ar)
	*(*int32)(unsafe.Add(a, uint32(g5))) = 24309316
	mA = g5 - -64
	mB = mz - 1
	if mB != 0 {
		g5 = mA
		mz = mB
		goto gH
	}
	mC = mA
	goto cO
cP:
	w = mC
gI:
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(w+452))) = uint16(bq)
	br = 24309316
	*(*int32)(unsafe.Add(a, uint32(w+448))) = br
	*(*uint16)(unsafe.Add(a, uint32(w+388))) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(w+384))) = br
	*(*uint16)(unsafe.Add(a, uint32(w+324))) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(w+320))) = br
	*(*uint16)(unsafe.Add(a, uint32(w+260))) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(w+256))) = br
	*(*uint16)(unsafe.Add(a, uint32(w+196))) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(w+192))) = br
	*(*uint16)(unsafe.Add(a, uint32(w+132))) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(w+128))) = br
	*(*uint16)(unsafe.Add(a, uint32(w+68))) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(w - -64))) = br
	*(*uint16)(unsafe.Add(a, uint32(w+4))) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	mD = w + 512
	if mD != g4+mw {
		w = mD
		goto gI
	}
	goto cQ
cS:
	AH = *(*int32)(unsafe.Add(a, uint32(AE)))
	g8 = Fn26705(m, b+736, AH, -1)
	a = m.M
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	mH = Fn26443(m, AJ, g8)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	if mH != 0 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
gK:
	AQ = Fn26714(m, g8)
	a = m.M
	AR = m.ExcPending
	if AR != 0 {
		goto a
	}
	goto cT
gJ:
	AL = *(*int32)(unsafe.Add(a, uint32(b)+348))
	AM = Fn26443(m, AL, g8)
	a = m.M
	AN = m.ExcPending
	if AN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mH
	*(*int32)(unsafe.Add(a, uint32(aQ))) = AM
	AO = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, AO, g8)
	a = m.M
	AP = m.ExcPending
	if AP != 0 {
		goto a
	}
	goto gK
cU:
	A3 = *(*int32)(unsafe.Add(a, uint32(A1)))
	g9 = Fn26705(m, b+736, A3, -1)
	a = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	mJ = Fn26443(m, A5, g9)
	a = m.M
	A6 = m.ExcPending
	if A6 != 0 {
		goto a
	}
	if mJ != 0 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	mK = 2
gM:
	Bc = Fn26714(m, g9)
	a = m.M
	Bd = m.ExcPending
	if Bd != 0 {
		goto a
	}
	ha = mK
	goto cV
gL:
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	A8 = Fn26443(m, A7, g9)
	a = m.M
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = mJ
	*(*int32)(unsafe.Add(a, uint32(aR))) = A8
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, Ba, g9)
	a = m.M
	Bb = m.ExcPending
	if Bb != 0 {
		goto a
	}
	mK = g7
	goto gM
aq:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	goto c
ap:
	if iO == 2 {
		goto aG
	}
	if ha != 2 {
		goto aG
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if mX == 0 {
		goto gN
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = fy
	mY = 1
	if uint32(fy) <= uint32(mY) {
		goto gO
	}
	gf = fy
gP:
	mZ = gf << 6
	if 67108863 < uint32(fy) {
		goto gQ
	}
	m0 = mZ | 4
gR:
	iQ = Fn25472(m, m0)
	a = m.M
	Bj = m.ExcPending
	if Bj != 0 {
		goto a
	}
	if iQ == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = gf
	he = iQ + 4
	m1 = gf & 7
	if m1 != 0 {
		goto gS
	}
	m5 = he
gT:
	if 7 <= uint32((gf-1)&67108863) {
		goto gU
	}
gV:
	*(*int32)(unsafe.Add(a, uint32(a0))) = he
	if fy <= 0 {
		goto c
	}
	hg = 0
	m7 = fy
gW:
	Bl = *(*int32)(unsafe.Add(a, uint32(a0)))
	Bm = Fn26721(m, Bl+hg, hg+mX)
	a = m.M
	Bn = m.ExcPending
	if Bn != 0 {
		goto a
	}
	m8 = m7 - 1
	if m8 != 0 {
		hg = hg - -64
		m7 = m8
		goto gW
	}
	goto c
cW:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	goto aq
cX:
	ge = mM
	goto cY
cZ:
	mO = -1
	goto c0
c1:
	hc = hb
	mQ = mP
gX:
	Bf = 2
	*(*uint16)(unsafe.Add(a, uint32(hc+4))) = uint16(Bf)
	*(*int32)(unsafe.Add(a, uint32(hc))) = 24309316
	mR = hc - -64
	mS = mQ - 1
	if mS != 0 {
		hc = mR
		mQ = mS
		goto gX
	}
	mT = mR
	goto c2
c3:
	x = mT
gY:
	bs = 2
	*(*uint16)(unsafe.Add(a, uint32(x+452))) = uint16(bs)
	bt = 24309316
	*(*int32)(unsafe.Add(a, uint32(x+448))) = bt
	*(*uint16)(unsafe.Add(a, uint32(x+388))) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(x+384))) = bt
	*(*uint16)(unsafe.Add(a, uint32(x+324))) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(x+320))) = bt
	*(*uint16)(unsafe.Add(a, uint32(x+260))) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(x+256))) = bt
	*(*uint16)(unsafe.Add(a, uint32(x+196))) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(x+192))) = bt
	*(*uint16)(unsafe.Add(a, uint32(x+132))) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(x+128))) = bt
	*(*uint16)(unsafe.Add(a, uint32(x+68))) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(x - -64))) = bt
	*(*uint16)(unsafe.Add(a, uint32(x+4))) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(x))) = bt
	mU = x + 512
	if mU != hb+mN {
		x = mU
		goto gY
	}
	goto c4
aH:
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	goto c
aG:
	if iO != 2 {
		goto c
	}
	if ha != 2 {
		goto c
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Bp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn24653(m, aZ, aQ, Bo, Bp)
	a = m.M
	Bq = m.ExcPending
	if Bq != 0 {
		goto a
	}
	Br = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn24653(m, a0, aR, Br, Bs)
	a = m.M
	Bt = m.ExcPending
	if Bt != 0 {
		goto a
	}
	goto c
gN:
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	goto aH
gO:
	gf = mY
	goto gP
gQ:
	m0 = -1
	goto gR
gS:
	hf = he
	m2 = m1
gZ:
	Bk = 2
	*(*uint16)(unsafe.Add(a, uint32(hf+4))) = uint16(Bk)
	*(*int32)(unsafe.Add(a, uint32(hf))) = 24309316
	m3 = hf - -64
	m4 = m2 - 1
	if m4 != 0 {
		hf = m3
		m2 = m4
		goto gZ
	}
	m5 = m3
	goto gT
gU:
	y = m5
g0:
	bu = 2
	*(*uint16)(unsafe.Add(a, uint32(y+452))) = uint16(bu)
	bv = 24309316
	*(*int32)(unsafe.Add(a, uint32(y+448))) = bv
	*(*uint16)(unsafe.Add(a, uint32(y+388))) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(y+384))) = bv
	*(*uint16)(unsafe.Add(a, uint32(y+324))) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(y+320))) = bv
	*(*uint16)(unsafe.Add(a, uint32(y+260))) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(y+256))) = bv
	*(*uint16)(unsafe.Add(a, uint32(y+196))) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(y+192))) = bv
	*(*uint16)(unsafe.Add(a, uint32(y+132))) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(y+128))) = bv
	*(*uint16)(unsafe.Add(a, uint32(y+68))) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(y - -64))) = bv
	*(*uint16)(unsafe.Add(a, uint32(y+4))) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	m6 = y + 512
	if m6 != he+mZ {
		y = m6
		goto g0
	}
	goto gV
c6:
	By = *(*int32)(unsafe.Add(a, uint32(Bv)))
	hh = Fn26705(m, b+736, By, -1)
	a = m.M
	Bz = m.ExcPending
	if Bz != 0 {
		goto a
	}
	BA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	m9 = Fn26443(m, BA, hh)
	a = m.M
	BB = m.ExcPending
	if BB != 0 {
		goto a
	}
	if m9 != 0 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 2
g2:
	BH = Fn26714(m, hh)
	a = m.M
	BI = m.ExcPending
	if BI != 0 {
		goto a
	}
	goto c7
g1:
	BC = *(*int32)(unsafe.Add(a, uint32(b)+348))
	BD = Fn26443(m, BC, hh)
	a = m.M
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = m9
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = BD
	BF = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, BF, hh)
	a = m.M
	BG = m.ExcPending
	if BG != 0 {
		goto a
	}
	goto g2
c8:
	BN = *(*int32)(unsafe.Add(a, uint32(BK)))
	hi = Fn26705(m, b+736, BN, -1)
	a = m.M
	BO = m.ExcPending
	if BO != 0 {
		goto a
	}
	BP = *(*int32)(unsafe.Add(a, uint32(b)+292))
	nb = Fn26443(m, BP, hi)
	a = m.M
	BQ = m.ExcPending
	if BQ != 0 {
		goto a
	}
	if nb != 0 {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 2
g4:
	BW = Fn26714(m, hi)
	a = m.M
	BX = m.ExcPending
	if BX != 0 {
		goto a
	}
	BY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if BY <= 0 {
		goto y
	}
	goto c9
g3:
	BR = *(*int32)(unsafe.Add(a, uint32(b)+348))
	BS = Fn26443(m, BR, hi)
	a = m.M
	BT = m.ExcPending
	if BT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = nb
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = BS
	BU = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, BU, hi)
	a = m.M
	BV = m.ExcPending
	if BV != 0 {
		goto a
	}
	goto g4
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	goto y
da:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	goto ar
db:
	gg = nd
	goto dc
dd:
	nf = -1
	goto de
df:
	hk = hj
	nh = ng
g5:
	B0 = 2
	*(*uint16)(unsafe.Add(a, uint32(hk+4))) = uint16(B0)
	*(*int32)(unsafe.Add(a, uint32(hk))) = 24309316
	ni = hk - -64
	nj = nh - 1
	if nj != 0 {
		hk = ni
		nh = nj
		goto g5
	}
	nk = ni
	goto dg
dh:
	z = nk
g6:
	bw = 2
	*(*uint16)(unsafe.Add(a, uint32(z+452))) = uint16(bw)
	bx = 24309316
	*(*int32)(unsafe.Add(a, uint32(z+448))) = bx
	*(*uint16)(unsafe.Add(a, uint32(z+388))) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(z+384))) = bx
	*(*uint16)(unsafe.Add(a, uint32(z+324))) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(z+320))) = bx
	*(*uint16)(unsafe.Add(a, uint32(z+260))) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(z+256))) = bx
	*(*uint16)(unsafe.Add(a, uint32(z+196))) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(z+192))) = bx
	*(*uint16)(unsafe.Add(a, uint32(z+132))) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(z+128))) = bx
	*(*uint16)(unsafe.Add(a, uint32(z+68))) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(z - -64))) = bx
	*(*uint16)(unsafe.Add(a, uint32(z+4))) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	nl = z + 512
	if nl != hj+ne {
		z = nl
		goto g6
	}
	goto di
dk:
	B8 = *(*int32)(unsafe.Add(a, uint32(B5)))
	hm = Fn26705(m, b+736, B8, -1)
	a = m.M
	B9 = m.ExcPending
	if B9 != 0 {
		goto a
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(b)+292))
	np = Fn26443(m, Ca, hm)
	a = m.M
	Cb = m.ExcPending
	if Cb != 0 {
		goto a
	}
	if np != 0 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 2
g8:
	Ch = Fn26714(m, hm)
	a = m.M
	Ci = m.ExcPending
	if Ci != 0 {
		goto a
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if Cj <= 0 {
		goto z
	}
	goto dl
g7:
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+348))
	Cd = Fn26443(m, Cc, hm)
	a = m.M
	Ce = m.ExcPending
	if Ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = np
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = Cd
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, Cf, hm)
	a = m.M
	Cg = m.ExcPending
	if Cg != 0 {
		goto a
	}
	goto g8
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto z
dm:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto as
dn:
	gh = nr
	goto do
dp:
	nt = -1
	goto dq
dr:
	ho = hn
	nv = nu
g9:
	Cl = 2
	*(*uint16)(unsafe.Add(a, uint32(ho+4))) = uint16(Cl)
	*(*int32)(unsafe.Add(a, uint32(ho))) = 24309316
	nw = ho - -64
	nx = nv - 1
	if nx != 0 {
		ho = nw
		nv = nx
		goto g9
	}
	ny = nw
	goto ds
dt:
	A = ny
ha:
	by = 2
	*(*uint16)(unsafe.Add(a, uint32(A+452))) = uint16(by)
	bz = 24309316
	*(*int32)(unsafe.Add(a, uint32(A+448))) = bz
	*(*uint16)(unsafe.Add(a, uint32(A+388))) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(A+384))) = bz
	*(*uint16)(unsafe.Add(a, uint32(A+324))) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(A+320))) = bz
	*(*uint16)(unsafe.Add(a, uint32(A+260))) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(A+256))) = bz
	*(*uint16)(unsafe.Add(a, uint32(A+196))) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(A+192))) = bz
	*(*uint16)(unsafe.Add(a, uint32(A+132))) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(A+128))) = bz
	*(*uint16)(unsafe.Add(a, uint32(A+68))) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(A - -64))) = bz
	*(*uint16)(unsafe.Add(a, uint32(A+4))) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	nz = A + 512
	if nz != hn+ns {
		A = nz
		goto ha
	}
	goto du
dw:
	CB = *(*int32)(unsafe.Add(a, uint32(Cy)))
	hq = Fn26705(m, b+736, CB, -1)
	a = m.M
	CC = m.ExcPending
	if CC != 0 {
		goto a
	}
	CD = *(*int32)(unsafe.Add(a, uint32(b)+292))
	nD = Fn26443(m, CD, hq)
	a = m.M
	CE = m.ExcPending
	if CE != 0 {
		goto a
	}
	if nD != 0 {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
hc:
	CK = Fn26714(m, hq)
	a = m.M
	CL = m.ExcPending
	if CL != 0 {
		goto a
	}
	goto dx
hb:
	CF = *(*int32)(unsafe.Add(a, uint32(b)+348))
	CG = Fn26443(m, CF, hq)
	a = m.M
	CH = m.ExcPending
	if CH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = nD
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = CG
	CI = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, CI, hq)
	a = m.M
	CJ = m.ExcPending
	if CJ != 0 {
		goto a
	}
	goto hc
dy:
	CX = *(*int32)(unsafe.Add(a, uint32(CV)))
	hr = Fn26705(m, b+736, CX, -1)
	a = m.M
	CY = m.ExcPending
	if CY != 0 {
		goto a
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	nG = Fn26443(m, CZ, hr)
	a = m.M
	C0 = m.ExcPending
	if C0 != 0 {
		goto a
	}
	if nG != 0 {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
he:
	C6 = Fn26714(m, hr)
	a = m.M
	C7 = m.ExcPending
	if C7 != 0 {
		goto a
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	nH = C8
	goto dz
hd:
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	C2 = Fn26443(m, C1, hr)
	a = m.M
	C3 = m.ExcPending
	if C3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = nG
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = C2
	C4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, C4, hr)
	a = m.M
	C5 = m.ExcPending
	if C5 != 0 {
		goto a
	}
	goto he
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	goto A
dA:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	goto at
dB:
	gi = nK
	goto dC
dD:
	nM = -1
	goto dE
dF:
	ht = hs
	nO = nN
hf:
	Da = 2
	*(*uint16)(unsafe.Add(a, uint32(ht+4))) = uint16(Da)
	*(*int32)(unsafe.Add(a, uint32(ht))) = 24309316
	nP = ht - -64
	nQ = nO - 1
	if nQ != 0 {
		ht = nP
		nO = nQ
		goto hf
	}
	nR = nP
	goto dG
dH:
	B = nR
hg:
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(B+452))) = uint16(bA)
	bB = 24309316
	*(*int32)(unsafe.Add(a, uint32(B+448))) = bB
	*(*uint16)(unsafe.Add(a, uint32(B+388))) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(B+384))) = bB
	*(*uint16)(unsafe.Add(a, uint32(B+324))) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(B+320))) = bB
	*(*uint16)(unsafe.Add(a, uint32(B+260))) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(B+256))) = bB
	*(*uint16)(unsafe.Add(a, uint32(B+196))) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(B+192))) = bB
	*(*uint16)(unsafe.Add(a, uint32(B+132))) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(B+128))) = bB
	*(*uint16)(unsafe.Add(a, uint32(B+68))) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(B - -64))) = bB
	*(*uint16)(unsafe.Add(a, uint32(B+4))) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	nS = B + 512
	if nS != hs+nL {
		B = nS
		goto hg
	}
	goto dI
dK:
	Dp = *(*int32)(unsafe.Add(a, uint32(Dn)))
	hv = Fn26705(m, b+736, Dp, -1)
	a = m.M
	Dq = m.ExcPending
	if Dq != 0 {
		goto a
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+292))
	nX = Fn26443(m, Dr, hv)
	a = m.M
	Ds = m.ExcPending
	if Ds != 0 {
		goto a
	}
	if nX != 0 {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 0
hi:
	Dy = Fn26714(m, hv)
	a = m.M
	Dz = m.ExcPending
	if Dz != 0 {
		goto a
	}
	DA = *(*int32)(unsafe.Add(a, uint32(l3)))
	nY = DA
	goto dL
hh:
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+348))
	Du = Fn26443(m, Dt, hv)
	a = m.M
	Dv = m.ExcPending
	if Dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = nX
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = Du
	Dw = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, Dw, hv)
	a = m.M
	Dx = m.ExcPending
	if Dx != 0 {
		goto a
	}
	goto hi
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 0
	goto B
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 0
	goto au
dN:
	gj = n1
	goto dO
dP:
	n3 = -1
	goto dQ
dR:
	hx = hw
	n5 = n4
hj:
	DC = 2
	*(*uint16)(unsafe.Add(a, uint32(hx+4))) = uint16(DC)
	*(*int32)(unsafe.Add(a, uint32(hx))) = 24309316
	n6 = hx - -64
	n7 = n5 - 1
	if n7 != 0 {
		hx = n6
		n5 = n7
		goto hj
	}
	n8 = n6
	goto dS
dT:
	C = n8
hk:
	bC = 2
	*(*uint16)(unsafe.Add(a, uint32(C+452))) = uint16(bC)
	bD = 24309316
	*(*int32)(unsafe.Add(a, uint32(C+448))) = bD
	*(*uint16)(unsafe.Add(a, uint32(C+388))) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(C+384))) = bD
	*(*uint16)(unsafe.Add(a, uint32(C+324))) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(C+320))) = bD
	*(*uint16)(unsafe.Add(a, uint32(C+260))) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(C+256))) = bD
	*(*uint16)(unsafe.Add(a, uint32(C+196))) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(C+192))) = bD
	*(*uint16)(unsafe.Add(a, uint32(C+132))) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(C+128))) = bD
	*(*uint16)(unsafe.Add(a, uint32(C+68))) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(C - -64))) = bD
	*(*uint16)(unsafe.Add(a, uint32(C+4))) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	n9 = C + 512
	if n9 != hw+n2 {
		C = n9
		goto hk
	}
	goto dU
dW:
	DR = *(*int32)(unsafe.Add(a, uint32(DP)))
	hz = Fn26705(m, b+736, DR, -1)
	a = m.M
	DS = m.ExcPending
	if DS != 0 {
		goto a
	}
	DT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	oe = Fn26443(m, DT, hz)
	a = m.M
	DU = m.ExcPending
	if DU != 0 {
		goto a
	}
	if oe != 0 {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 0
hm:
	D0 = Fn26714(m, hz)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto a
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	of = D2
	goto dX
hl:
	DV = *(*int32)(unsafe.Add(a, uint32(b)+348))
	DW = Fn26443(m, DV, hz)
	a = m.M
	DX = m.ExcPending
	if DX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = oe
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = DW
	DY = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, DY, hz)
	a = m.M
	DZ = m.ExcPending
	if DZ != 0 {
		goto a
	}
	goto hm
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 0
	goto C
dY:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 0
	goto av
dZ:
	gk = oi
	goto d0
d1:
	ok = -1
	goto d2
d3:
	hB = hA
	om = ol
hn:
	D4 = 2
	*(*uint16)(unsafe.Add(a, uint32(hB+4))) = uint16(D4)
	*(*int32)(unsafe.Add(a, uint32(hB))) = 24309316
	on = hB - -64
	oo = om - 1
	if oo != 0 {
		hB = on
		om = oo
		goto hn
	}
	op = on
	goto d4
d5:
	D = op
ho:
	bE = 2
	*(*uint16)(unsafe.Add(a, uint32(D+452))) = uint16(bE)
	bF = 24309316
	*(*int32)(unsafe.Add(a, uint32(D+448))) = bF
	*(*uint16)(unsafe.Add(a, uint32(D+388))) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(D+384))) = bF
	*(*uint16)(unsafe.Add(a, uint32(D+324))) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(D+320))) = bF
	*(*uint16)(unsafe.Add(a, uint32(D+260))) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(D+256))) = bF
	*(*uint16)(unsafe.Add(a, uint32(D+196))) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(D+192))) = bF
	*(*uint16)(unsafe.Add(a, uint32(D+132))) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(D+128))) = bF
	*(*uint16)(unsafe.Add(a, uint32(D+68))) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(D - -64))) = bF
	*(*uint16)(unsafe.Add(a, uint32(D+4))) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	oq = D + 512
	if oq != hA+oj {
		D = oq
		goto ho
	}
	goto d6
d8:
	Ek = *(*int32)(unsafe.Add(a, uint32(Eh)))
	hD = Fn26705(m, b+736, Ek, -1)
	a = m.M
	El = m.ExcPending
	if El != 0 {
		goto a
	}
	Em = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ou = Fn26443(m, Em, hD)
	a = m.M
	En = m.ExcPending
	if En != 0 {
		goto a
	}
	if ou != 0 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = 0
hq:
	Et = Fn26714(m, hD)
	a = m.M
	Eu = m.ExcPending
	if Eu != 0 {
		goto a
	}
	goto d9
hp:
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+348))
	Ep = Fn26443(m, Eo, hD)
	a = m.M
	Eq = m.ExcPending
	if Eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = ou
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = Ep
	Er = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, Er, hD)
	a = m.M
	Es = m.ExcPending
	if Es != 0 {
		goto a
	}
	goto hq
ea:
	EG = *(*int32)(unsafe.Add(a, uint32(EE)))
	hE = Fn26705(m, b+736, EG, -1)
	a = m.M
	EH = m.ExcPending
	if EH != 0 {
		goto a
	}
	EI = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ox = Fn26443(m, EI, hE)
	a = m.M
	EJ = m.ExcPending
	if EJ != 0 {
		goto a
	}
	if ox != 0 {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
hs:
	EP = Fn26714(m, hE)
	a = m.M
	EQ = m.ExcPending
	if EQ != 0 {
		goto a
	}
	ER = *(*int32)(unsafe.Add(a, uint32(l3)))
	oy = ER
	goto eb
hr:
	EK = *(*int32)(unsafe.Add(a, uint32(b)+348))
	EL = Fn26443(m, EK, hE)
	a = m.M
	EM = m.ExcPending
	if EM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = ox
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = EL
	EN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn26452(m, EN, hE)
	a = m.M
	EO = m.ExcPending
	if EO != 0 {
		goto a
	}
	goto hs
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	goto D
ec:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	goto aw
ed:
	gl = oB
	goto ee
ef:
	oD = -1
	goto eg
eh:
	hG = hF
	oF = oE
ht:
	ET = 2
	*(*uint16)(unsafe.Add(a, uint32(hG+4))) = uint16(ET)
	*(*int32)(unsafe.Add(a, uint32(hG))) = 24309316
	oG = hG - -64
	oH = oF - 1
	if oH != 0 {
		hG = oG
		oF = oH
		goto ht
	}
	oI = oG
	goto ei
ej:
	E = oI
hu:
	bG = 2
	*(*uint16)(unsafe.Add(a, uint32(E+452))) = uint16(bG)
	bH = 24309316
	*(*int32)(unsafe.Add(a, uint32(E+448))) = bH
	*(*uint16)(unsafe.Add(a, uint32(E+388))) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(E+384))) = bH
	*(*uint16)(unsafe.Add(a, uint32(E+324))) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(E+320))) = bH
	*(*uint16)(unsafe.Add(a, uint32(E+260))) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(E+256))) = bH
	*(*uint16)(unsafe.Add(a, uint32(E+196))) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(E+192))) = bH
	*(*uint16)(unsafe.Add(a, uint32(E+132))) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(E+128))) = bH
	*(*uint16)(unsafe.Add(a, uint32(E+68))) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(E - -64))) = bH
	*(*uint16)(unsafe.Add(a, uint32(E+4))) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	oJ = E + 512
	if oJ != hF+oC {
		E = oJ
		goto hu
	}
	goto ek
ax:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	goto E
em:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	goto ax
en:
	gm = oR
	goto eo
ep:
	oT = -1
	goto eq
er:
	hJ = hI
	oV = oU
hv:
	FB = 2
	*(*uint16)(unsafe.Add(a, uint32(hJ+4))) = uint16(FB)
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 24309316
	oW = hJ - -64
	oX = oV - 1
	if oX != 0 {
		hJ = oW
		oV = oX
		goto hv
	}
	oY = oW
	goto es
et:
	F = oY
hw:
	bI = 2
	*(*uint16)(unsafe.Add(a, uint32(F+452))) = uint16(bI)
	bJ = 24309316
	*(*int32)(unsafe.Add(a, uint32(F+448))) = bJ
	*(*uint16)(unsafe.Add(a, uint32(F+388))) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(F+384))) = bJ
	*(*uint16)(unsafe.Add(a, uint32(F+324))) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(F+320))) = bJ
	*(*uint16)(unsafe.Add(a, uint32(F+260))) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(F+256))) = bJ
	*(*uint16)(unsafe.Add(a, uint32(F+196))) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(F+192))) = bJ
	*(*uint16)(unsafe.Add(a, uint32(F+132))) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(F+128))) = bJ
	*(*uint16)(unsafe.Add(a, uint32(F+68))) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(F - -64))) = bJ
	*(*uint16)(unsafe.Add(a, uint32(F+4))) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	oZ = F + 512
	if oZ != hI+oS {
		F = oZ
		goto hw
	}
	goto eu
ay:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	goto F
ew:
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	goto ay
ex:
	gn = o5
	goto ey
ez:
	o7 = -1
	goto eA
eB:
	hM = hL
	o9 = o8
hx:
	FT = 2
	*(*uint16)(unsafe.Add(a, uint32(hM+4))) = uint16(FT)
	*(*int32)(unsafe.Add(a, uint32(hM))) = 24309316
	pa = hM - -64
	pb = o9 - 1
	if pb != 0 {
		hM = pa
		o9 = pb
		goto hx
	}
	pc = pa
	goto eC
eD:
	G = pc
hy:
	bK = 2
	*(*uint16)(unsafe.Add(a, uint32(G+452))) = uint16(bK)
	bL = 24309316
	*(*int32)(unsafe.Add(a, uint32(G+448))) = bL
	*(*uint16)(unsafe.Add(a, uint32(G+388))) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(G+384))) = bL
	*(*uint16)(unsafe.Add(a, uint32(G+324))) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(G+320))) = bL
	*(*uint16)(unsafe.Add(a, uint32(G+260))) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(G+256))) = bL
	*(*uint16)(unsafe.Add(a, uint32(G+196))) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(G+192))) = bL
	*(*uint16)(unsafe.Add(a, uint32(G+132))) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(G+128))) = bL
	*(*uint16)(unsafe.Add(a, uint32(G+68))) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(G - -64))) = bL
	*(*uint16)(unsafe.Add(a, uint32(G+4))) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	pd = G + 512
	if pd != hL+o6 {
		G = pd
		goto hy
	}
	goto eE
az:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	goto G
eG:
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	goto az
eH:
	gp = pj
	goto eI
eJ:
	pl = -1
	goto eK
eL:
	hP = hO
	pn = pm
hz:
	Gb = 2
	*(*uint16)(unsafe.Add(a, uint32(hP+4))) = uint16(Gb)
	*(*int32)(unsafe.Add(a, uint32(hP))) = 24309316
	po = hP - -64
	pp = pn - 1
	if pp != 0 {
		hP = po
		pn = pp
		goto hz
	}
	pq = po
	goto eM
eN:
	H = pq
hA:
	bM = 2
	*(*uint16)(unsafe.Add(a, uint32(H+452))) = uint16(bM)
	bN = 24309316
	*(*int32)(unsafe.Add(a, uint32(H+448))) = bN
	*(*uint16)(unsafe.Add(a, uint32(H+388))) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(H+384))) = bN
	*(*uint16)(unsafe.Add(a, uint32(H+324))) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(H+320))) = bN
	*(*uint16)(unsafe.Add(a, uint32(H+260))) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(H+256))) = bN
	*(*uint16)(unsafe.Add(a, uint32(H+196))) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(H+192))) = bN
	*(*uint16)(unsafe.Add(a, uint32(H+132))) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(H+128))) = bN
	*(*uint16)(unsafe.Add(a, uint32(H+68))) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(H - -64))) = bN
	*(*uint16)(unsafe.Add(a, uint32(H+4))) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	pr = H + 512
	if pr != hO+pk {
		H = pr
		goto hA
	}
	goto eO
aA:
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	goto H
eQ:
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	goto aA
eR:
	gq = px
	goto eS
eT:
	pz = -1
	goto eU
eV:
	hS = hR
	pB = pA
hB:
	Gt = 2
	*(*uint16)(unsafe.Add(a, uint32(hS+4))) = uint16(Gt)
	*(*int32)(unsafe.Add(a, uint32(hS))) = 24309316
	pC = hS - -64
	pD = pB - 1
	if pD != 0 {
		hS = pC
		pB = pD
		goto hB
	}
	pE = pC
	goto eW
eX:
	I = pE
hC:
	bO = 2
	*(*uint16)(unsafe.Add(a, uint32(I+452))) = uint16(bO)
	bP = 24309316
	*(*int32)(unsafe.Add(a, uint32(I+448))) = bP
	*(*uint16)(unsafe.Add(a, uint32(I+388))) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(I+384))) = bP
	*(*uint16)(unsafe.Add(a, uint32(I+324))) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(I+320))) = bP
	*(*uint16)(unsafe.Add(a, uint32(I+260))) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(I+256))) = bP
	*(*uint16)(unsafe.Add(a, uint32(I+196))) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(I+192))) = bP
	*(*uint16)(unsafe.Add(a, uint32(I+132))) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(I+128))) = bP
	*(*uint16)(unsafe.Add(a, uint32(I+68))) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(I - -64))) = bP
	*(*uint16)(unsafe.Add(a, uint32(I+4))) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	pF = I + 512
	if pF != hR+py {
		I = pF
		goto hC
	}
	goto eY
aC:
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	goto d
aB:
	if i4 == 2 {
		goto aI
	}
	if i3 != 2 {
		goto aI
	}
	pW = *(*int32)(unsafe.Add(a, uint32(al)))
	if pW == 0 {
		goto hD
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = fM
	pX = 1
	if uint32(fM) <= uint32(pX) {
		goto hE
	}
	gs = fM
hF:
	pY = gs << 6
	if 67108863 < uint32(fM) {
		goto hG
	}
	pZ = pY | 4
hH:
	i6 = Fn25472(m, pZ)
	a = m.M
	G3 = m.ExcPending
	if G3 != 0 {
		goto a
	}
	if i6 == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(i6))) = gs
	hX = i6 + 4
	p0 = gs & 7
	if p0 != 0 {
		goto hI
	}
	p4 = hX
hJ:
	if 7 <= uint32((gs-1)&67108863) {
		goto hK
	}
hL:
	*(*int32)(unsafe.Add(a, uint32(ak))) = hX
	if fM <= 0 {
		goto d
	}
	hZ = 0
	p6 = fM
hM:
	G5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	G6 = Fn26721(m, G5+hZ, hZ+pW)
	a = m.M
	G7 = m.ExcPending
	if G7 != 0 {
		goto a
	}
	p7 = p6 - 1
	if p7 != 0 {
		hZ = hZ - -64
		p6 = p7
		goto hM
	}
	goto d
e0:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto aC
e1:
	gr = pL
	goto e2
e3:
	pN = -1
	goto e4
e5:
	hV = hU
	pP = pO
hN:
	GY = 2
	*(*uint16)(unsafe.Add(a, uint32(hV+4))) = uint16(GY)
	*(*int32)(unsafe.Add(a, uint32(hV))) = 24309316
	pQ = hV - -64
	pR = pP - 1
	if pR != 0 {
		hV = pQ
		pP = pR
		goto hN
	}
	pS = pQ
	goto e6
e7:
	J = pS
hO:
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(J+452))) = uint16(bQ)
	bR = 24309316
	*(*int32)(unsafe.Add(a, uint32(J+448))) = bR
	*(*uint16)(unsafe.Add(a, uint32(J+388))) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(J+384))) = bR
	*(*uint16)(unsafe.Add(a, uint32(J+324))) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(J+320))) = bR
	*(*uint16)(unsafe.Add(a, uint32(J+260))) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(J+256))) = bR
	*(*uint16)(unsafe.Add(a, uint32(J+196))) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(J+192))) = bR
	*(*uint16)(unsafe.Add(a, uint32(J+132))) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(J+128))) = bR
	*(*uint16)(unsafe.Add(a, uint32(J+68))) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(J - -64))) = bR
	*(*uint16)(unsafe.Add(a, uint32(J+4))) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	pT = J + 512
	if pT != hU+pM {
		J = pT
		goto hO
	}
	goto e8
aJ:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	goto d
aI:
	if i4 != 2 {
		goto d
	}
	if i3 != 2 {
		goto d
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	G9 = *(*int32)(unsafe.Add(a, uint32(an)))
	Fn24653(m, al, aq, G8, G9)
	a = m.M
	Ha = m.ExcPending
	if Ha != 0 {
		goto a
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(ao)))
	Hc = *(*int32)(unsafe.Add(a, uint32(an)))
	Fn24653(m, ak, ap, Hb, Hc)
	a = m.M
	Hd = m.ExcPending
	if Hd != 0 {
		goto a
	}
	goto d
hD:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	goto aJ
hE:
	gs = pX
	goto hF
hG:
	pZ = -1
	goto hH
hI:
	hY = hX
	p1 = p0
hP:
	G4 = 2
	*(*uint16)(unsafe.Add(a, uint32(hY+4))) = uint16(G4)
	*(*int32)(unsafe.Add(a, uint32(hY))) = 24309316
	p2 = hY - -64
	p3 = p1 - 1
	if p3 != 0 {
		hY = p2
		p1 = p3
		goto hP
	}
	p4 = p2
	goto hJ
hK:
	K = p4
hQ:
	bS = 2
	*(*uint16)(unsafe.Add(a, uint32(K+452))) = uint16(bS)
	bT = 24309316
	*(*int32)(unsafe.Add(a, uint32(K+448))) = bT
	*(*uint16)(unsafe.Add(a, uint32(K+388))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(K+384))) = bT
	*(*uint16)(unsafe.Add(a, uint32(K+324))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(K+320))) = bT
	*(*uint16)(unsafe.Add(a, uint32(K+260))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(K+256))) = bT
	*(*uint16)(unsafe.Add(a, uint32(K+196))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(K+192))) = bT
	*(*uint16)(unsafe.Add(a, uint32(K+132))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(K+128))) = bT
	*(*uint16)(unsafe.Add(a, uint32(K+68))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(K - -64))) = bT
	*(*uint16)(unsafe.Add(a, uint32(K+4))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	p5 = K + 512
	if p5 != hX+pY {
		K = p5
		goto hQ
	}
	goto hL
fP:
	*(*int32)(unsafe.Add(a, uint32(fa))) = 7
	*(*int64)(unsafe.Add(a, uint32(aJ)+260)) = 0
	aW = aK
	fV = fb
	fW = fc
	fX = fd
	fY = fe
	fZ = ff
	f0 = fg
	f1 = fh
	f2 = fi
	goto g
fN:
	*(*int32)(unsafe.Add(a, uint32(bh))) = 7
	*(*int64)(unsafe.Add(a, uint32(ai)+252)) = 0
	bi = ai
	gH = bh
	aM = aH
	fj = e2
	fk = e3
	fl = e4
	fm = e5
	fn = e6
	fo = e7
	fp = e8
	fq = e9
	goto ac
fL:
	*(*int32)(unsafe.Add(a, uint32(bg))) = 7
	*(*int64)(unsafe.Add(a, uint32(ah)+244)) = 0
	aJ = ah
	fa = bg
	aK = aF
	fb = eU
	fc = eV
	fd = eW
	fe = eX
	ff = eY
	fg = eZ
	fh = e0
	fi = e1
	goto ab
fJ:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 7
	*(*int64)(unsafe.Add(a, uint32(ag)+236)) = 0
	ai = ag
	bh = bf
	aH = aD
	e2 = eM
	e3 = eN
	e4 = eO
	e5 = eP
	e6 = eQ
	e7 = eR
	e8 = eS
	e9 = eT
	goto aa
fH:
	*(*int32)(unsafe.Add(a, uint32(be))) = 7
	*(*int64)(unsafe.Add(a, uint32(af)+228)) = 0
	ah = af
	bg = be
	aF = aB
	eU = eE
	eV = eF
	eW = eG
	eX = eH
	eY = eI
	eZ = eJ
	e0 = eK
	e1 = eL
	goto Z
fF:
	*(*int32)(unsafe.Add(a, uint32(bd))) = 7
	*(*int64)(unsafe.Add(a, uint32(ae)+156)) = 0
	ag = ae
	bf = bd
	aD = aA
	eM = ev
	eN = ew
	eO = ex
	eP = ey
	eQ = ez
	eR = eA
	eS = eB
	eT = eC
	goto Y
fD:
	*(*int32)(unsafe.Add(a, uint32(bc))) = 7
	*(*int64)(unsafe.Add(a, uint32(ad)+140)) = 0
	af = ad
	be = bc
	aB = az
	eE = em
	eF = en
	eG = eo
	eH = ep
	eI = eq
	eJ = er
	eK = es
	eL = et
	goto X
fB:
	rc = 0
	*(*int32)(unsafe.Add(a, uint32(ed))) = rc
	*(*int32)(unsafe.Add(a, uint32(fU))) = rc
	*(*int32)(unsafe.Add(a, uint32(bb))) = 7
	ae = ec
	bd = bb
	aA = ay
	ev = ee
	ew = ef
	ex = eg
	ey = eh
	ez = ei
	eA = ej
	eB = ek
	eC = el
	goto W
fz:
	rb = 0
	*(*int32)(unsafe.Add(a, uint32(d4))) = rb
	*(*int32)(unsafe.Add(a, uint32(fT))) = rb
	*(*int32)(unsafe.Add(a, uint32(ba))) = 7
	ad = d2
	bc = ba
	az = ax
	em = d3
	en = d5
	eo = d6
	ep = d7
	eq = d8
	er = d9
	es = ea
	et = eb
	goto V
fx:
	q4 = 0
	*(*int32)(unsafe.Add(a, uint32(dU))) = q4
	*(*int32)(unsafe.Add(a, uint32(fS))) = q4
	*(*int32)(unsafe.Add(a, uint32(a9))) = 7
	ec = dQ
	bb = a9
	ay = aw
	fU = dR
	ed = dS
	ee = dT
	ef = dV
	eg = dW
	eh = dX
	ei = dY
	ej = dZ
	ek = d0
	el = d1
	goto U
fv:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(dH))) = q3
	*(*int32)(unsafe.Add(a, uint32(fR))) = q3
	*(*int32)(unsafe.Add(a, uint32(a8))) = 7
	d2 = dC
	ba = a8
	ax = av
	fT = dD
	gF = dE
	gG = dF
	d3 = dG
	d4 = dI
	d5 = dJ
	d6 = dK
	d7 = dL
	d8 = dM
	d9 = dN
	ea = dO
	eb = dP
	goto T
ft:
	qW = 0
	*(*int32)(unsafe.Add(a, uint32(dq))) = qW
	*(*int32)(unsafe.Add(a, uint32(fQ))) = qW
	*(*int32)(unsafe.Add(a, uint32(a7))) = 7
	dQ = dm
	a9 = a7
	aw = au
	gD = dn
	dR = do
	fS = dp
	dS = dr
	dT = ds
	dU = dt
	gE = du
	dV = dv
	dW = dw
	dX = dx
	dY = dy
	dZ = dz
	d0 = dA
	d1 = dB
	goto S
fr:
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(db))) = qV
	*(*int32)(unsafe.Add(a, uint32(fP))) = qV
	*(*int32)(unsafe.Add(a, uint32(a6))) = 7
	dC = c4
	a8 = a6
	av = at
	fR = c5
	dD = c6
	dE = c7
	gB = c8
	dF = c9
	dG = da
	dH = dc
	gC = dd
	dI = de
	dJ = df
	dK = dg
	dL = dh
	dM = di
	dN = dj
	dO = dk
	dP = dl
	goto R
fp:
	qO = 0
	*(*int32)(unsafe.Add(a, uint32(cS))) = qO
	*(*int32)(unsafe.Add(a, uint32(fO))) = qO
	*(*int32)(unsafe.Add(a, uint32(a5))) = 7
	dm = cK
	a7 = a5
	au = as
	fQ = cL
	gz = cM
	dn = cN
	do = cO
	dp = cP
	dq = cQ
	dr = cR
	ds = cT
	gA = cU
	dt = cV
	du = cW
	dv = cX
	dw = cY
	dx = cZ
	dy = c0
	dz = c1
	dA = c2
	dB = c3
	goto Q
fn:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(cD))) = qN
	*(*int32)(unsafe.Add(a, uint32(fN))) = qN
	*(*int32)(unsafe.Add(a, uint32(a4))) = 7
	c4 = co
	a6 = a4
	at = ar
	gx = cp
	fP = cq
	c5 = cr
	c6 = cs
	c7 = ct
	c8 = cu
	gy = cv
	c9 = cw
	da = cx
	db = cy
	dc = cz
	dd = cA
	de = cB
	df = cC
	dg = cE
	dh = cF
	di = cG
	dj = cH
	dk = cI
	dl = cJ
	goto P
fl:
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = qG
	*(*int32)(unsafe.Add(a, uint32(a0))) = qG
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	cK = l0
	a5 = l3
	as = b
	cL = al
	gv = am
	cM = aT
	cN = aV
	cO = ak
	cP = aU
	cQ = aq
	cR = ap
	cS = an
	cT = j
	gw = aS
	fO = ao
	cU = a1
	cV = a2
	cW = a3
	cX = i
	cY = aO
	cZ = aP
	c0 = aY
	c1 = O
	c2 = aX
	c3 = ck
	goto O
fj:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 0
	co = l0
	a4 = l3
	ar = b
	cp = al
	cq = am
	cr = aT
	cs = aV
	ct = ak
	cu = aU
	cv = aq
	cw = ap
	gt = an
	cx = j
	cy = aS
	gu = ao
	cz = a1
	cA = a2
	cB = a3
	cC = i
	cD = fE
	fN = fF
	cE = aO
	cF = aP
	cG = aY
	cH = O
	cI = aX
	cJ = ck
	goto N
fh:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto M
ff:
	qz = 0
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qz
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qz
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto L
fd:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto K
fb:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto I
hR:
	qm = 0
	*(*int32)(unsafe.Add(a, uint32(ci))) = qm
	*(*int32)(unsafe.Add(a, uint32(cj))) = qm
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto J
hS:
	ql = 0
	*(*int32)(unsafe.Add(a, uint32(cf))) = ql
	*(*int32)(unsafe.Add(a, uint32(cg))) = ql
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto l
fa:
	i7 = 2
	*(*uint16)(unsafe.Add(a, uint32(cl)+72)) = uint16(i7)
	*(*uint16)(unsafe.Add(a, uint32(cl)+8)) = uint16(i7)
	*(*int32)(unsafe.Add(a, uint32(cl))) = i7
	p8 = 24309316
	*(*int32)(unsafe.Add(a, uint32(cl)+68)) = p8
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = p8
	*(*int32)(unsafe.Add(a, uint32(ca))) = cl + 4
	Hg = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 0 < Hg {
		goto hT
	}
hU:
	Hl = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Hl {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = 2
	cm = Fn25472(m, 132)
	a = m.M
	Hm = m.ExcPending
	if Hm != 0 {
		goto a
	}
	if cm == 0 {
		goto hS
	}
	ja = 2
	*(*uint16)(unsafe.Add(a, uint32(cm)+72)) = uint16(ja)
	*(*uint16)(unsafe.Add(a, uint32(cm)+8)) = uint16(ja)
	*(*int32)(unsafe.Add(a, uint32(cm))) = ja
	qc = 24309316
	*(*int32)(unsafe.Add(a, uint32(cm)+68)) = qc
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = qc
	*(*int32)(unsafe.Add(a, uint32(cg))) = cm + 4
	Hn = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 0 < Hn {
		goto hV
	}
hW:
	Hs = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Hs {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = 2
	cn = Fn25472(m, 132)
	a = m.M
	Ht = m.ExcPending
	if Ht != 0 {
		goto a
	}
	if cn == 0 {
		goto hR
	}
	jd = 2
	*(*uint16)(unsafe.Add(a, uint32(cn)+72)) = uint16(jd)
	*(*uint16)(unsafe.Add(a, uint32(cn)+8)) = uint16(jd)
	*(*int32)(unsafe.Add(a, uint32(cn))) = jd
	qg = 24309316
	*(*int32)(unsafe.Add(a, uint32(cn)+68)) = qg
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = qg
	*(*int32)(unsafe.Add(a, uint32(cj))) = cn + 4
	Hu = *(*int32)(unsafe.Add(a, uint32(ci)))
	if Hu <= 0 {
		goto l
	}
	qh = 0
	je = 23938166
	jf = qh
	qi = qh
hX:
	Hv = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = je
	Fn26706(m, jf+Hv, 1, b+736, -1)
	a = m.M
	Hw = m.ExcPending
	if Hw != 0 {
		goto a
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Hx
	qj = qi + 1
	Hy = *(*int32)(unsafe.Add(a, uint32(ci)))
	if qj < Hy {
		je = je + 6
		jf = jf - -64
		qi = qj
		goto hX
	}
	goto l
hT:
	p9 = 0
	i8 = 23938166
	i9 = p9
	qa = p9
hY:
	Hh = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = i8
	Fn26706(m, Hh+i9, 1, b+736, -1)
	a = m.M
	Hi = m.ExcPending
	if Hi != 0 {
		goto a
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Hj
	qb = qa + 1
	Hk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if qb < Hk {
		i8 = i8 + 6
		i9 = i9 - -64
		qa = qb
		goto hY
	}
	goto hU
hV:
	qd = 0
	jb = 23938166
	jc = qd
	qe = qd
hZ:
	Ho = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = jb
	Fn26706(m, jc+Ho, 1, b+736, -1)
	a = m.M
	Hp = m.ExcPending
	if Hp != 0 {
		goto a
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Hq
	qf = qe + 1
	Hr = *(*int32)(unsafe.Add(a, uint32(cf)))
	if qf < Hr {
		jb = jb + 6
		jc = jc - -64
		qe = qf
		goto hZ
	}
	goto hW
fR:
	ia = 2
	*(*uint16)(unsafe.Add(a, uint32(aN)+200)) = uint16(ia)
	*(*uint16)(unsafe.Add(a, uint32(aN)+136)) = uint16(ia)
	*(*uint16)(unsafe.Add(a, uint32(aN)+72)) = uint16(ia)
	*(*uint16)(unsafe.Add(a, uint32(aN)+8)) = uint16(ia)
	rF = 4
	*(*int32)(unsafe.Add(a, uint32(aN))) = rF
	ib = 24309316
	*(*int32)(unsafe.Add(a, uint32(aN)+196)) = ib
	*(*int32)(unsafe.Add(a, uint32(aN)+132)) = ib
	*(*int32)(unsafe.Add(a, uint32(aN)+68)) = ib
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ib
	*(*int32)(unsafe.Add(a, uint32(bi)+268)) = aN + rF
	JY = *(*int32)(unsafe.Add(a, uint32(bi)+272))
	if JY <= 0 {
		aW = aM
		fV = fj
		fW = fk
		fX = fl
		fY = fm
		fZ = fn
		f0 = fo
		f1 = fp
		f2 = fq
		goto g
	}
	rG = 0
	jY = rG
	jZ = 23938320
	rH = rG
h0:
	JZ = *(*int32)(unsafe.Add(a, uint32(bi)+268))
	*(*int32)(unsafe.Add(a, uint32(aM)+736)) = jZ
	Fn26706(m, jY+JZ, 1, aM+736, -1)
	a = m.M
	J0 = m.ExcPending
	if J0 != 0 {
		goto a
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(aM)+736))
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = J1
	rI = rH + 1
	J2 = *(*int32)(unsafe.Add(a, uint32(bi)+272))
	if rI < J2 {
		jY = jY - -64
		jZ = jZ + 4
		rH = rI
		goto h0
	}
	aW = aM
	fV = fj
	fW = fk
	fX = fl
	fY = fm
	fZ = fn
	f0 = fo
	f1 = fp
	f2 = fq
	goto g
fS:
	Fn26834(m, ih)
	a = m.M
	J5 = m.ExcPending
	if J5 != 0 {
		goto a
	}
	goto fT
fU:
	Fn26834(m, ij)
	a = m.M
	J6 = m.ExcPending
	if J6 != 0 {
		goto a
	}
	goto fV
fW:
	J7 = Fn23438(m, ig)
	a = m.M
	J8 = m.ExcPending
	if J8 != 0 {
		goto a
	}
	Fn24939(m, J7)
	a = m.M
	J9 = m.ExcPending
	if J9 != 0 {
		goto a
	}
	goto fX
fY:
	Fn26834(m, ie)
	a = m.M
	Ka = m.ExcPending
	if Ka != 0 {
		goto a
	}
	goto fZ
aU:
	Fn26834(m, j1)
	a = m.M
	Kg = m.ExcPending
	if Kg != 0 {
		goto a
	}
	goto aV
aW:
	Fn26834(m, j2)
	a = m.M
	Kh = m.ExcPending
	if Kh != 0 {
		goto a
	}
	goto ae
	goto ae
}
