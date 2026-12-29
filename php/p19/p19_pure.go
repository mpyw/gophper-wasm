//go:build !arm64 && !amd64

package p19

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p18"
	"math"
	"unsafe"
)

func Fn7367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, RV, v, gp, RW, RX, RY, b, l, wi, RZ, R0, l8, R1, wj, l9 int32
	var w, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx, o int32
	var g, ma, fu, mb, wy, R2, mc, wz, wA, gq, R3, md, gr, R4, wB, me int32
	var fv, iw, gs, mf, wC, R5, mg, wD, wE, gt, R6, mh, gu, R7, wF, mi int32
	var fw, mj, wG, R8, mk, wH, wI, gv, R9, ml, gw, Sa, wJ, mm, mn, wK int32
	var Sb, mo, wL, wM, gx, Sc, mp, gy, Sd, wN, mq, mr, wO, Se, ms, wP int32
	var wQ, gz, Sf, mt, gA, Sg, wR, mu, mv, wS, Sh, mw, wT, wU, gB, Si int32
	var mx, gC, Sj, wV, my, H, gD, wW, wX, mz, Sk, wY, ix, wZ, Sl, Sm int32
	var w0, w1, w2, w3, w4, Sn, So, Sp, Sq, iy, Sr, Ss, St, Su, Sv, Sw int32
	var Sx, Sy, Sz, SA, SB, SC, SD, SE, SF, SG, SH, SI, gE, fx, iz, w5 int32
	var cT, mA, w6, SJ, mB, w7, w8, gF, SK, mC, gG, SL, w9, mD, xa, mE int32
	var fy, gH, gI, mF, xb, SM, mG, xc, xd, gJ, SN, mH, gK, SO, xe, mI int32
	var xf, SP, SQ, iA, fz, gL, xg, xh, mJ, gM, xi, xj, gN, xk, mK, xl int32
	var gO, xm, xn, gP, xo, xp, mL, gQ, xq, xr, gR, xs, xt, ag, aa, ah int32
	var cU, SR, iB, iC, mM, mN, xu, mO, xv, xw, mP, gS, gT, gU, fA, fB int32
	var fC, iD, iE, xx, xy, mQ, xz, xA, xB, iF, iG, SS, xC, ST, SU, SV int32
	var I, u, gV, xD, xE, mR, SW, xF, iH, xG, SX, SY, xH, xI, xJ, xK int32
	var xL, SZ, S0, S1, S2, iI, S3, S4, S5, S6, S7, S8, S9, Ta, Tb, Tc int32
	var Td, Te, Tf, Tg, Th, Ti, Tj, Tk, iJ, xM, mS, xN, Tl, mT, xO, xP int32
	var gW, Tm, mU, gX, Tn, xQ, mV, iK, gY, mW, xR, To, mX, xS, xT, gZ int32
	var Tp, mY, g0, Tq, xU, mZ, xV, Tr, m0, xW, Ts, m1, xX, xY, g1, Tt int32
	var m2, g2, Tu, xZ, m3, Tv, m4, x0, Tw, m5, x1, x2, g3, Tx, m6, g4 int32
	var Ty, x3, m7, iL, g5, m8, x4, Tz, m9, x5, x6, g6, TA, na, g7, TB int32
	var x7, nb, nc, x8, TC, nd, x9, ya, g8, TD, ne, g9, TE, yb, nf, J int32
	var ha, yc, yd, ng, TF, ye, iM, yf, TG, TH, yg, yh, yi, yj, yk, TI int32
	var TJ, TK, TL, iN, TM, TN, TO, TP, TQ, TR, TS, TT, TU, TV, TW, TX int32
	var TY, TZ, T0, T1, T2, T3, yl, ym, hb, T4, yn, K, T5, yo, T6, yp int32
	var T7, T8, hc, yq, fD, hd, T9, fE, Ua, Ub, yr, Uc, Ud, ys, Ue, yt int32
	var Uf, yu, Ug, Uh, Ui, yv, Uj, yw, Uk, yx, Ul, yy, Um, Un, yz, Uo int32
	var Up, Uq, yA, Ur, Us, Ut, yB, Uu, Uv, he, hf, Uw, yC, Ux, Uy, cV int32
	var Uz, UA, c, yD, yE, yF, UB, nh, yG, hg, yH, yI, ni, fF, nj, hh int32
	var yJ, nk, yK, yL, iO, iP, yM, yN, UC, yO, UD, yP, yQ, yR, yS, cg int32
	var iQ, yT, UE, UF, cW, nl, UG, UH, nm, nn, yU, UI, yV, yW, yX, no int32
	var np, UJ, nq, yY, iR, yZ, h, y0, y1, UK, UL, nr, y2, ns, nt, L int32
	var nu, nv, nw, y3, r, y4, iS, iT, UM, nx, ny, ab, nz, bg, iU, nA int32
	var y5, dt, y6, du, dv, y7, nB, y8, hi, y9, nC, za, zb, nD, nE, hj int32
	var nF, zc, nG, zd, iV, nH, bh, iW, nI, ze, dw, zf, dx, dy, zg, nJ int32
	var zh, hk, zi, nK, zj, zk, nL, nM, hl, nN, zl, nO, zm, iX, nP, bi int32
	var iY, nQ, zn, dz, zo, dA, dB, zp, nR, zq, hm, zr, nS, zs, zt, nT int32
	var nU, hn, nV, zu, nW, zv, iZ, nX, bj, i0, nY, zw, dC, zx, dD, dE int32
	var zy, nZ, zz, ho, zA, n0, zB, zC, n1, n2, hp, n3, zD, n4, zE, i1 int32
	var n5, bk, i2, n6, zF, dF, zG, dG, dH, zH, n7, zI, hq, zJ, n8, zK int32
	var zL, n9, oa, hr, ob, zM, oc, zN, i3, od, ch, e, zO, i4, bl, i5 int32
	var oe, zP, dI, zQ, dJ, dK, zR, of, zS, hs, zT, og, zU, zV, oh, oi int32
	var ht, oj, zW, ok, zX, i6, ol, fG, bm, i7, om, zY, dL, zZ, dM, dN int32
	var z0, on, z1, hu, z2, oo, z3, z4, op, oq, hv, or, z5, os, z6, i8 int32
	var ot, bn, i9, ou, z7, dO, z8, dP, dQ, z9, ov, Aa, hw, Ab, ow, Ac int32
	var Ad, ox, oy, hx, oz, Ae, oA, Af, ja, oB, oC, jb, bo, jc, oD, Ag int32
	var dR, Ah, dS, dT, Ai, oE, Aj, hy, Ak, oF, Al, Am, oG, oH, hz, oI int32
	var An, oJ, Ao, jd, oK, bp, je, oL, Ap, dU, Aq, dV, dW, Ar, oM, As int32
	var hA, At, oN, Au, Av, oO, oP, hB, oQ, Aw, oR, Ax, jf, oS, Ay, UN int32
	var Az, bq, jg, oT, AA, dX, AB, dY, dZ, AC, oU, AD, hC, AE, oV, AF int32
	var AG, oW, oX, hD, oY, AH, oZ, AI, jh, o0, AJ, UO, br, UP, UQ, fH int32
	var AK, o1, bs, AL, AM, AN, o2, AO, AP, o3, ac, fI, AQ, bt, ji, o4 int32
	var AR, d0, AS, d1, d2, AT, o5, AU, hE, AV, o6, AW, AX, o7, o8, hF int32
	var o9, AY, pa, AZ, jj, pb, A0, UR, A1, fJ, d3, A2, US, UT, A3, bu int32
	var jk, pc, A4, d4, A5, d5, d6, A6, pd, A7, hG, A8, pe, A9, Ba, pf int32
	var pg, hH, ph, Bb, pi, Bc, jl, pj, jm, bv, jn, pk, Bd, d7, Be, d8 int32
	var d9, Bf, pl, Bg, hI, Bh, pm, Bi, Bj, pn, po, hJ, pp, Bk, pq, Bl int32
	var jo, pr, bw, jp, ps, Bm, ea, Bn, eb, ec, Bo, pt, Bp, hK, Bq, pu int32
	var Br, Bs, pv, pw, hL, px, Bt, py, Bu, jq, pz, bx, jr, pA, Bv, ed int32
	var Bw, ee, ef, Bx, pB, By, hM, Bz, pC, BA, BB, pD, pE, hN, pF, BC int32
	var pG, BD, js, pH, jt, by, ju, pI, BE, eg, BF, eh, ei, BG, pJ, BH int32
	var hO, BI, pK, BJ, BK, pL, pM, hP, pN, BL, pO, BM, jv, pP, bz, jw int32
	var pQ, BN, ej, BO, ek, el, BP, pR, BQ, hQ, BR, pS, BS, BT, pT, pU int32
	var hR, pV, BU, pW, BV, jx, pX, UU, BW, BX, pY, BY, UV, BZ, pZ, B0 int32
	var B1, UW, jy, B2, B3, p0, hS, B4, UX, B5, ci, cX, UY, B6, UZ, B7 int32
	var U0, B8, B9, Ca, U1, Cb, U2, Cc, U3, Cd, ai, aj, Ce, U4, Cf, U5 int32
	var Cg, Ch, U6, Ci, U7, Cj, U8, Ck, ak, al, Cl, U9, Cm, Va, Cn, Co int32
	var Vb, Cp, Vc, Cq, Vd, Cr, am, an, Cs, Ve, Ct, Vf, Cu, Cv, Vg, Cw int32
	var Vh, Cx, Vi, Cy, ao, ap, Cz, Vj, CA, Vk, CB, CC, Vl, CD, Vm, CE int32
	var Vn, CF, aq, ar, CG, Vo, CH, Vp, CI, CJ, Vq, CK, Vr, CL, Vs, CM int32
	var as, at, CN, Vt, CO, Vu, CP, CQ, Vv, CR, Vw, CS, Vx, CT, au, av int32
	var CU, Vy, CV, Vz, CW, CX, VA, CY, VB, CZ, VC, C0, aw, ax, C1, VD int32
	var C2, VE, C3, C4, VF, C5, VG, C6, VH, C7, ay, az, C8, VI, C9, VJ int32
	var Da, Db, VK, Dc, VL, Dd, VM, De, aA, aB, Df, VN, Dg, VO, Dh, Di int32
	var VP, Dj, VQ, Dk, VR, Dl, aC, aD, Dm, VS, Dn, VT, Do, Dp, VU, Dq int32
	var VV, Dr, VW, Ds, aE, aF, Dt, VX, Du, VY, Dv, Dw, VZ, Dx, V0, Dy int32
	var V1, Dz, aG, aH, DA, V2, DB, V3, DC, DD, V4, DE, V5, DF, V6, DG int32
	var aI, aJ, DH, V7, DI, V8, DJ, DK, V9, DL, Wa, DM, Wb, DN, aK, aL int32
	var DO, Wc, DP, Wd, DQ, DR, We, DS, Wf, DT, Wg, DU, aM, aN, DV, Wh int32
	var DW, Wi, DX, DY, Wj, DZ, Wk, D0, Wl, D1, aO, aP, D2, Wm, D3, Wn int32
	var D4, D5, Wo, D6, Wp, D7, Wq, D8, aQ, aR, D9, Wr, Ea, Ws, Eb, Ec int32
	var Wt, Ed, Wu, Ee, Wv, Ef, aS, aT, Eg, Ww, Eh, Wx, Ei, Ej, Wy, Ek int32
	var Wz, El, WA, Em, aU, aV, En, WB, Eo, WC, Ep, Eq, WD, Er, WE, Es int32
	var WF, Et, fK, fL, Eu, WG, WH, WI, p1, WJ, Ev, WK, WL, WM, p2, WN int32
	var hT, hU, WO, Ew, WP, WQ, WR, ad, WS, WT, d, Ex, Ey, Ez, WU, p3 int32
	var EA, hV, EB, EC, p4, fM, p5, hW, ED, p6, EE, EF, jz, jA, EG, EH int32
	var WV, EI, WW, EJ, EK, EL, EM, cj, jB, EN, WX, WY, cY, p7, WZ, W0 int32
	var p8, p9, EO, W1, EP, EQ, ER, qa, qb, W2, qc, ES, jC, ET, i, EU int32
	var EV, W3, W4, qd, EW, qe, qf, N, qg, qh, qi, EX, s, EY, jD, jE int32
	var W5, y, qj, qk, ql, bA, jF, jG, EZ, fN, qm, E0, W6, qn, em, en int32
	var ck, bB, E1, E2, E3, E4, qo, E5, E6, qp, qq, hX, qr, E7, qs, jH int32
	var qt, bC, jI, jJ, E8, fO, qu, E9, W7, qv, eo, ep, cl, bD, Fa, Fb int32
	var Fc, Fd, qw, Fe, Ff, qx, qy, hY, qz, Fg, qA, jK, qB, bE, jL, jM int32
	var Fh, fP, qC, Fi, W8, qD, eq, er, cm, bF, Fj, Fk, Fl, Fm, qE, Fn int32
	var Fo, qF, qG, hZ, qH, Fp, qI, jN, qJ, bG, jO, jP, Fq, fQ, qK, Fr int32
	var W9, qL, es, et, cn, bH, Fs, Ft, Fu, Fv, qM, Fw, Fx, qN, qO, h0 int32
	var qP, Fy, qQ, jQ, qR, bI, jR, jS, Fz, fR, qS, FA, Xa, qT, eu, ev int32
	var co, bJ, FB, FC, FD, FE, qU, FF, FG, qV, qW, h1, qX, FH, qY, jT int32
	var qZ, S, f, FI, jU, ew, FJ, FK, jV, q0, FL, jW, FM, FN, FO, FP int32
	var FQ, FR, FS, FT, B, q1, cZ, c0, q2, q3, q4, q5, q6, q7, q8, FU int32
	var jX, bK, jY, jZ, FV, fS, q9, FW, Xb, ra, ex, ey, cp, bL, FX, FY int32
	var FZ, F0, rb, F1, F2, rc, rd, h2, re, F3, rf, j0, rg, F4, fT, bM int32
	var j1, j2, F5, fU, rh, F6, Xc, ri, ez, eA, cq, bN, F7, F8, F9, Ga int32
	var rj, Gb, Gc, rk, rl, h3, rm, Gd, rn, j3, ro, bO, j4, j5, Ge, fV int32
	var rp, Gf, Xd, rq, eB, eC, cr, bP, Gg, Gh, Gi, Gj, rr, Gk, Gl, rs int32
	var rt, h4, ru, Gm, rv, j6, rw, rx, j7, bQ, j8, j9, Gn, fW, ry, Go int32
	var Xe, rz, eD, eE, cs, bR, Gp, Gq, Gr, Gs, rA, Gt, Gu, rB, rC, h5 int32
	var rD, Gv, rE, ka, rF, bS, kb, kc, Gw, fX, rG, Gx, Xf, rH, eF, eG int32
	var ct, bT, Gy, Gz, GA, GB, rI, GC, GD, rJ, rK, h6, rL, GE, rM, kd int32
	var rN, GF, GG, T, GH, ke, eH, GI, GJ, kf, rO, GK, kg, GL, GM, GN int32
	var GO, GP, GQ, GR, GS, C, rP, c1, c2, rQ, rR, rS, rT, rU, rV, rW int32
	var GT, GU, bU, kh, ki, GV, fY, rX, GW, Xg, rY, eI, eJ, cu, bV, GX int32
	var GY, GZ, G1, rZ, G2, G3, r0, r1, h7, r2, G4, r3, kj, r4, G5, U int32
	var x, G6, kk, eK, G7, G8, kl, r5, G9, km, Ha, Hb, Hc, Hd, He, Hf int32
	var Hg, Hh, D, r6, c3, c4, r7, r8, r9, sa, sb, sc, sd, Xh, Xi, fZ int32
	var Hi, se, f0, Hj, Hk, Hl, sf, Hm, sg, Hn, ae, Ho, Hp, bW, kn, ko int32
	var Hq, f1, sh, Hr, Xj, si, eL, eM, cv, bX, Hs, Ht, Hu, Hv, sj, Hw int32
	var Hx, sk, sl, h8, sm, Hy, sn, kp, so, Hz, Xk, V, HA, kq, eN, HB int32
	var HC, kr, sp, HD, ks, HE, HF, HG, HH, HI, HJ, HK, HL, E, sq, c5 int32
	var c6, sr, ss, st, su, sv, sw, sx, f2, eO, HM, Xl, Xm, HN, bY, kt int32
	var ku, HO, f3, sy, HP, Xn, sz, eP, eQ, cw, bZ, HQ, HR, HS, HT, sA int32
	var HU, HV, sB, sC, h9, sD, HW, sE, kv, sF, kw, b0, kx, ky, HX, f4 int32
	var sG, HY, Xo, sH, eR, eS, cx, b1, HZ, H0, H1, H2, sI, H3, H4, sJ int32
	var sK, ia, sL, H5, sM, kz, sN, b2, kA, kB, H6, f5, sO, H7, Xp, sP int32
	var eT, eU, cy, b3, H8, H9, Ia, Ib, sQ, Ic, Id, sR, sS, ib, sT, Ie int32
	var sU, kC, sV, b4, kD, kE, If, f6, sW, Ig, Xq, sX, eV, eW, cz, b5 int32
	var Ih, Ii, Ij, Ik, sY, Il, Im, sZ, s0, ic, s1, In, s2, kF, s3, kG int32
	var b6, kH, kI, Io, f7, s4, Ip, Xr, s5, eX, eY, cA, b7, Iq, Ir, Is int32
	var It, s6, Iu, Iv, s7, s8, id, s9, Iw, ta, kJ, tb, b8, kK, kL, Ix int32
	var f8, tc, Iy, Xs, td, eZ, e0, cB, b9, Iz, IA, IB, IC, te, ID, IE int32
	var tf, tg, ie, th, IF, ti, kM, tj, W, IG, kN, e1, IH, II, kO, tk int32
	var IJ, kP, IK, IL, IM, IN, IO, IP, IQ, IR, F, tl, c7, c8, tm, tn int32
	var to, tp, tq, tr, ts, IS, tt, tu, Xt, tv, kQ, kR, tw, IT, tx, IU int32
	var IV, ty, tz, tA, IW, IX, IY, IZ, tB, kS, tC, I0, tD, I1, I2, I3 int32
	var kT, tE, tF, I4, I5, Xu, kU, af, I6, I7, tG, X, I8, I9, Ja, tH int32
	var tI, kV, Jb, tJ, Jc, tK, tL, kW, Jd, tM, Je, kX, tN, kY, Jf, tO int32
	var Jg, tP, Jh, cC, cD, c9, f9, Xv, tQ, kZ, k0, tR, Ji, tS, Jj, Jk int32
	var tT, k1, k2, tU, Jl, Jm, Jn, tV, k3, tW, Jo, tX, Jp, Jq, tY, da int32
	var e2, db, Jr, cE, Xw, Js, Jt, Xx, Ju, Jv, Xy, Jw, Xz, Jx, XA, Jy int32
	var XB, Jz, aW, aX, JA, XC, JB, JC, XD, JD, XE, JE, XF, JF, XG, JG int32
	var aY, aZ, JH, XH, JI, JJ, XI, JK, XJ, JL, XK, JM, XL, JN, a0, a1 int32
	var JO, XM, JP, JQ, XN, JR, XO, JS, XP, JT, XQ, JU, a2, a3, JV, XR int32
	var JW, JX, XS, JY, XT, JZ, XU, J0, XV, J1, a4, a5, J2, XW, J3, J4 int32
	var XX, J5, XY, J6, XZ, J7, X0, J8, a6, a7, J9, X1, Ka, Kb, X2, Kc int32
	var X3, Kd, X4, Ke, X5, Kf, a8, a9, Kg, X6, Kh, Ki, X7, Kj, X8, Kk int32
	var X9, Kl, Ya, Km, ba, bb, Kn, Yb, Ko, Kp, Yc, Kq, Yd, Kr, Ye, Ks int32
	var Yf, Kt, bc, bd, Ku, Yg, Kv, Kw, Yh, Kx, Yi, Ky, Yj, Kz, Yk, KA int32
	var cF, cG, KB, Yl, KC, KD, Ym, Yn, tZ, t0, Yo, t1, Y, KE, k4, e3 int32
	var KF, KG, k5, t2, KH, k6, KI, KJ, KK, KL, KM, KN, KO, KP, G, t3 int32
	var dc, dd, t4, t5, t6, t7, t8, t9, ua, KQ, Yp, Yq, Yr, ub, Ys, ig int32
	var ih, Yt, KR, Yu, Yv, Yw, Yx, KS, Yy, q, Yz, YA, YB, YC, KT, KU int32
	var YD, YE, ga, KV, YF, KW, ca, YG, YH, uc, ii, ud, KX, ue, KY, uf int32
	var KZ, ug, K0, K1, YI, K2, K3, YJ, ij, uh, K4, ui, K5, uj, K6, uk int32
	var K7, K8, YK, K9, La, YL, ul, um, Lb, Lc, Ld, un, Le, Lf, uo, up int32
	var Lg, Lh, Li, uq, Lj, Lk, YM, YN, YO, YP, YQ, Ll, ik, il, YR, Lm int32
	var YS, Ln, Lo, Lp, YT, YU, YV, j, ur, k7, Lq, Lr, Ls, Lt, YW, YX int32
	var Lu, Lv, us, k8, Lw, Lx, Ly, YY, YZ, Lz, LA, ut, k9, LB, LC, LD int32
	var Y0, Y1, LE, LF, uu, la, LG, LH, LI, Y2, Y3, LJ, LK, uv, lb, LL int32
	var LM, LN, Y4, Y5, LO, LP, uw, lc, LQ, LR, LS, Y6, Y7, LT, LU, ux int32
	var ld, LV, LW, LX, Y8, Y9, LY, LZ, uy, le, L0, L3, L4, Za, Zb, L6 int32
	var uz, uA, Zc, lf, lg, lh, li, Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, L8 int32
	var L9, uB, uC, Zl, lj, lk, ll, lm, Zm, Zn, Zo, Zp, Zq, Zr, Zs, Zt int32
	var Ma, Mb, uD, uE, Zu, ln, lo, lp, lq, Zv, Zw, Zx, Zy, Zz, ZA, ZB int32
	var ZC, Mc, Md, uF, uG, ZD, lr, ls, lt, lu, ZE, ZF, ZG, ZH, ZI, ZJ int32
	var ZK, ZL, Me, Mf, e4, Mg, ZM, lv, Mh, Mi, Mj, ZN, Mk, ZO, Ml, cb int32
	var ZP, lw, ZQ, ZR, ZS, ZT, ZU, ZV, Mm, cc, ZW, lx, ZX, ZY, ZZ, Z0 int32
	var Z1, Z2, Mn, uH, uI, im, uJ, ly, lz, cH, lA, Mo, Mp, Mq, Mr, in int32
	var lB, lC, lD, lE, Z3, Ms, Mt, Z4, Mu, Z5, Mv, uK, uL, Mw, Mx, Z6 int32
	var My, Z7, Mz, uM, uN, uO, uP, MA, MB, e5, e6, p, cI, de, MC, uQ int32
	var MD, ME, MF, e7, e8, MG, uR, MH, Z8, MI, Z9, MJ, e9, fa, MK, uS int32
	var ML, aaa, MM, aab, MN, fb, fc, MO, uT, MP, aac, MQ, aad, MR, fd, fe int32
	var MS, uU, MT, aae, MU, aaf, MV, ff, fg, MW, uV, MX, aag, MY, aah, MZ int32
	var lF, lG, M0, uW, M1, aai, aaj, gb, uX, M2, M3, M4, uY, io, ip, uZ int32
	var M5, aak, M6, aal, M7, fh, fi, u0, M8, aam, M9, aan, Na, fj, fk, u1 int32
	var Nb, aao, Nc, aap, Nd, fl, fm, u2, Ne, aaq, Nf, aar, Ng, fn, fo, u3 int32
	var Nh, aas, Ni, aat, Nj, lH, lI, u4, Nk, aau, aav, Nl, u5, Nm, cd, aaw int32
	var iq, aax, aay, aaz, aaA, aaB, aaC, Nn, u6, u7, df, be, ce, No, aaD, Np int32
	var u8, aaE, aaF, Nq, u9, aaG, aaH, Nr, va, aaI, aaJ, Ns, vb, aaK, aaL, Nt int32
	var vc, aaM, aaN, Nu, vd, aaO, aaP, Nv, Nw, aaQ, aaR, Nx, Ny, aaS, n, t int32
	var aaT, Nz, dg, NA, dh, NB, NC, ND, NE, NF, NG, NH, NI, NJ, NK, NL int32
	var NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY, NZ, N0, N1 int32
	var N2, ve, N3, N4, N5, N6, vf, aaU, aaV, di, dj, N7, aaW, N8, aaX, N9 int32
	var aaY, Oa, aaZ, Ob, aa0, Oc, aa1, Od, aa2, Oe, aa3, Of, aa4, aa5, aa6, aa7 int32
	var aa8, aa9, aba, abb, Og, lJ, lK, Oh, vg, Oi, abc, lL, Oj, lM, Ok, gc int32
	var Ol, abd, Om, On, abe, Oo, Op, abf, Oq, Or, Os, abg, lN, Ot, abh, Ou int32
	var abi, Ov, abj, Ow, abk, Ox, abl, abm, abn, abo, abp, abq, abr, abs, Oy, Oz int32
	var OA, fp, vh, OB, OC, OD, OE, abt, vi, OF, OG, OH, OI, abu, vj, OJ int32
	var OK, OL, OM, abv, vk, ON, OO, OP, OQ, abw, OR, vl, OS, OT, OU, OV int32
	var abx, vm, OW, OX, OY, OZ, aby, vn, O0, O1, O2, O3, abz, vo, O4, O5 int32
	var O6, O7, abA, O8, abB, z, O9, Pa, Pb, Pc, Pd, Pe, Pf, Pg, Ph, abC int32
	var dk, vp, Pi, Pj, lO, lP, Pk, gd, Pl, abD, Pm, Pn, abE, Po, Pp, abF int32
	var Pq, Pr, abG, Ps, abH, Pt, abI, Pu, abJ, Pv, abK, abL, abM, abN, abO, abP int32
	var abQ, abR, abS, abT, Pw, Px, Py, lQ, vq, Pz, vr, O, vs, PA, PB, PC int32
	var PD, abU, PE, PF, PG, PH, abV, lR, abW, PI, abX, abY, abZ, PJ, ab0, ab1 int32
	var ab2, ab3, ge, PK, PL, PM, dl, PN, ab4, PO, PP, ab5, PQ, PR, ab6, PS int32
	var ab7, PT, ab8, PU, ab9, PV, PW, aca, PX, acb, acc, acd, ace, acf, acg, ach int32
	var aci, acj, bf, lS, PY, gf, R, dm, fq, PZ, gg, lT, vt, P0, P1, cJ int32
	var P2, dn, P3, fr, P4, gh, P5, ir, P6, lU, P7, vu, P8, P9, cf, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, Qa, Qb, Qc, Qd, Qe, Qf, Qg, vv, Qh int32
	var Qi, Qj, Qk, vw, ack, acl, do, dp, Ql, acm, Qm, acn, Qn, aco, Qo, acp int32
	var Qp, acq, Qq, acr, Qr, acs, Qs, act, Qt, acu, acv, acw, acx, acy, acz, acA int32
	var acB, Qu, lV, lW, Qv, vx, Qw, acC, lX, Qx, lY, Qy, gi, Qz, acD, QA int32
	var QB, acE, QC, QD, acF, QE, QF, QG, acG, lZ, QH, acH, QI, acI, QJ, acJ int32
	var QK, acK, QL, acL, acM, acN, acO, acP, acQ, acR, acS, QM, QN, QO, acT, acU int32
	var acV, is, acW, QP, QQ, QR, QS, Z, gj, fs, acX, gk, gl, QT, QU, QV int32
	var QW, QX, QY, QZ, Q0, Q1, Q2, vy, Q3, vz, Q4, acY, acZ, ac0, ac1, ac2 int32
	var ac3, ac4, ac5, ac6, ac7, ac8, ac9, ada, adb, adc, add, ade, Q5, Q6, adf, Q7 int32
	var Q8, Q9, l2, vA, Ra, vB, P, vC, Rb, Rc, Rd, Re, adg, Rf, Rg, Rh int32
	var Ri, adh, l3, adi, Rj, adj, adk, adl, Rk, adm, adn, ado, adp, gm, Rl, Rm int32
	var Rn, dq, Ro, adq, Rp, Rq, adr, Rr, Rs, ads, Rt, adt, Ru, adu, Rv, adv int32
	var Rw, Rx, adw, Ry, adx, ady, adz, adA, adB, adC, adD, adE, adF, adG, gn, adH int32
	var cS, adI, adJ, adK, it, Rz, adL, adM, adN, RA, RB, adO, adP, adQ, adR, Q int32
	var adS, adT, iu, iv, adU, RC, adV, A int32
	var l4, l5, vD, vE, adW, RD, vF, vG, adX, RE, l6, vH, vI, adY, RF, vJ int64
	var vK, adZ, RG, vL, vM, ad0, RH, vN, vO, ad1, RI, vP, vQ, ad2, RJ, vR int64
	var vS, ad3, RK, vT, vU, ad4, RL, vV, vW, ad5, RM, vX, vY, vZ, ad6, RN int64
	var v0, ad7, ad8, ad9, aea, aeb, aec, aed, aee, v1, v2, v3, aef, RO, v4, v5 int64
	var v6, aeg, RP, v7, v8, aeh, RQ, v9, wa, aei, RR, wb, wc, aej, RS, wd int64
	var we, aek, RT, wf, wg, ael, RU, wh, l7, aem, aen, aeo, aep, aeq, aer, aes int64
	var aet, aeu, aev, aew, aex, aey, aez, aeA, aeB, aeC, aeD, aeE, aeF, aeG, aeH, aeI int64
	var aeJ, aeK, aeL, aeM, aeN, aeO, aeP, aeQ, aeR, aeS, aeT, aeU, aeV, aeW, aeX, aeY int64
	var aeZ, ae0, ae1, ae2, ae3, ae4, ae5, ae6, ae7, ae8, ae9, afa, afb, afc, afd, afe int64
	var aff, afg, afh, afi, afj, afk, afl, afm, afn, afo, afp, afq, afr, afs, aft, afu int64
	var afv, afw, afx, afy, afz, afA, afB, afC, afD, afE, afF, afG, afH, afI, afJ, afK int64
	var afL, afM, afN, afO, afP, afQ, afR, afS, afT, afU, afV, afW, afX, afY, afZ, af0 int64
	var af1, af2, af3, af4, af5, af6, af7, af8, af9, aga, agb, agc, agd, age, agf, agg int64
	var agh, agi, agj, agk, agl, agm, agn, ago, agp, agq, agr, ags, agt, agu, agv, agw int64
	var agx, agy, agz, agA, agB, agC, agD, agE, agF, agG, agH, agI, agJ, agK, agL, agM int64
	var agN, dr, agO, agP, agQ, agR, agS, agT, agU, agV, agW, agX, agY, agZ, ag0, ag1 int64
	var ag2, ag3, ds, ft, ag4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R3, R6, R9, Sc, Sf, Si, Sl, So, SK, SN, ST, SX, S0, Tm, Tp, Tt
	_, _, _, _, _, _, _, _, _, _, _, _ = Tx, TA, TD, TG, TJ, UE, UN, UO, UU, WJ, WX, ade
	k = 0
	RV = m.G0
	v = RV - 432
	m.G0 = v
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if gp == 42 {
		goto cN
	}
	if gp == 95 {
		goto av
	}
	if gp == 36 {
		goto cO
	}
	if 12 <= uint32((gp-46)&255) {
		goto cP
	}
cQ:
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((Lo-46)&255) < 12 {
		goto av
	}
	if 25 < uint32((Lo&-33-65)&255) {
		A = k
		goto c
	}
av:
	Lp = 0
	base.MemoryFill(m, v+132, Lp, int32(300))
	YT = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if YT == Lp {
		goto cR
	}
cS:
	aaS = m.G0
	n = aaS - 16
	m.G0 = n
	t = v + 132
	aaT = *(*int32)(unsafe.Add(a, uint32(t)))
	if aaT == 0 {
		goto cT
	}
cU:
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	dg = 1
	NA = Nz << (uint(dg) % 32)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(NA)
	dh = 0
	NB = l0 + base.B2i32(Nz != dh)
	NC = int32(*(*uint8)(unsafe.Add(a, uint32(NB))))
	ND = NC << (uint(dg) % 32)
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(ND)
	NE = NB + base.B2i32(NC != dh)
	NF = int32(*(*uint8)(unsafe.Add(a, uint32(NE))))
	NG = NF << (uint(dg) % 32)
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(NG)
	NH = NE + base.B2i32(NF != dh)
	NI = int32(*(*uint8)(unsafe.Add(a, uint32(NH))))
	NJ = NI << (uint(dg) % 32)
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(NJ)
	NK = NH + base.B2i32(NI != dh)
	NL = int32(*(*uint8)(unsafe.Add(a, uint32(NK))))
	NM = NL << (uint(dg) % 32)
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(NM)
	NN = NK + base.B2i32(NL != dh)
	NO = int32(*(*uint8)(unsafe.Add(a, uint32(NN))))
	NP = NO << (uint(dg) % 32)
	*(*uint8)(unsafe.Add(a, uint32(n)+5)) = uint8(NP)
	NQ = NN + base.B2i32(NO != dh)
	NR = int32(*(*uint8)(unsafe.Add(a, uint32(NQ))))
	NS = NR << (uint(dg) % 32)
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(NS)
	NT = NQ + base.B2i32(NR != dh)
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(NT))))
	NV = NU << (uint(dg) % 32)
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(NV)
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	NX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	NY = 8
	NZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	N0 = 16
	N1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	N2 = 24
	ve = NW | (NX<<(uint(NY)%32) | NZ<<(uint(N0)%32) | N1<<(uint(N2)%32))
	N3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	N4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	N6 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	vf = N3 | (N4<<(uint(NY)%32) | N5<<(uint(N0)%32) | N6<<(uint(N2)%32))
	if ve|vf == dh {
		goto aw
	}
	aaU = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if vf != aaU {
		goto aw
	}
	aaV = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ve == aaV {
		goto cV
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(t)+272)) = ve
	*(*int32)(unsafe.Add(a, uint32(t)+268)) = vf
	di = 1
	dj = 508
	N7 = NW << (uint(di) % 32) & dj
	aaW = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[1])))
	N8 = NX << (uint(di) % 32) & dj
	aaX = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[2])))
	N9 = NZ << (uint(di) % 32) & dj
	aaY = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[3])))
	Oa = N4 << (uint(di) % 32) & dj
	aaZ = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[4])))
	Ob = N5 << (uint(di) % 32) & dj
	aa0 = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[5])))
	Oc = N6 << (uint(di) % 32) & dj
	aa1 = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[6])))
	Od = N3 << (uint(di) % 32) & dj
	aa2 = *(*int32)(unsafe.Add(a, uint32(Od)+uint32(_consts[7])))
	Oe = N1 << (uint(di) % 32) & dj
	aa3 = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[8])))
	Of = aaW | (aaX | (aaY | (aaZ | (aa0 | aa1) | aa2 | aa3)))
	aa4 = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[9])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[10])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[11])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[12])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(Od)+uint32(_consts[13])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[14])))
	aba = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[15])))
	abb = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[16])))
	Og = aa4 | (aa5 | (aa6 | (aa7 | (aa8 | (aa9 | (aba | abb))))))
	lJ = v + 396
	lK = v + 208
	Oh = 0
	vg = -16
cW:
	Oi = -64
	abc = int32(*(*uint8)(unsafe.Add(a, uint32(vg)+uint32(_consts[17]))))
	lL = Oh + abc
	Oj = 28 - lL
	lM = int32(int64(int32(uint32(Og)>>(uint(Oj)%32))) | int64(Og<<(uint(lL)%32)))
	Ok = 12
	gc = 508
	Ol = int32(uint32(lM)>>(uint(Ok)%32)) & gc
	abd = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[18])))
	Om = 19
	On = int32(uint32(lM)>>(uint(Om)%32)) & gc
	abe = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[19])))
	Oo = 5
	Op = int32(uint32(lM)>>(uint(Oo)%32)) & gc
	abf = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[20])))
	Oq = 127
	Or = 2
	Os = lM & Oq << (uint(Or) % 32)
	abg = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[21])))
	lN = int32(int64(Of<<(uint(lL)%32)) | int64(int32(uint32(Of)>>(uint(Oj)%32))))
	Ot = int32(uint32(lN)>>(uint(Om)%32)) & gc
	abh = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[22])))
	Ou = int32(uint32(lN)>>(uint(Ok)%32)) & gc
	abi = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[23])))
	Ov = int32(uint32(lN)>>(uint(Oo)%32)) & gc
	abj = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[24])))
	Ow = lN & Oq << (uint(Or) % 32)
	abk = *(*int32)(unsafe.Add(a, uint32(Ow)+uint32(_consts[25])))
	Ox = abd | abe | abf | abg | abh | abi | abj | abk
	*(*int32)(unsafe.Add(a, uint32(lK+Oi))) = Ox
	*(*int32)(unsafe.Add(a, uint32(lJ+Oi))) = Ox
	abl = *(*int32)(unsafe.Add(a, uint32(Ow)+uint32(_consts[26])))
	abm = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[27])))
	abn = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[28])))
	abo = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[29])))
	abp = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[30])))
	abq = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[31])))
	abr = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[32])))
	abs = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[33])))
	Oy = abl | (abm | (abn | (abo | (abp | (abq | (abr | abs))))))
	*(*int32)(unsafe.Add(a, uint32(lK))) = Oy
	*(*int32)(unsafe.Add(a, uint32(lJ))) = Oy
	Oz = 4
	OA = vg + 1
	if OA != 0 {
		lJ = lJ - Oz
		lK = lK + Oz
		Oh = lL
		vg = OA
		goto cW
	}
cV:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch fp {
	case 0, 10:
		Q = k
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto ax
	default:
	}
	if fp == 58 {
		Q = k
		goto e
	}
	if fp != 95 {
		goto ax
	}
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 96 < uint32(vh) {
		goto cX
	}
	OB = 11
cY:
	OC = base.I32_extend8_s(vh)
	if OC <= 64 {
		goto cZ
	}
	OD = OB
c0:
	OE = (OD + vh) & 63
	abt = int32(*(*uint8)(unsafe.Add(a, uint32(OE)+uint32(_consts[34]))))
	if abt != OC {
		Q = k
		goto e
	}
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 96 < uint32(vi) {
		goto c1
	}
	OF = 11
c2:
	OG = base.I32_extend8_s(vi)
	if OG <= 64 {
		goto c3
	}
	OH = OF
c4:
	OI = (OH + vi) & 63
	abu = int32(*(*uint8)(unsafe.Add(a, uint32(OI)+uint32(_consts[34]))))
	if abu != OG {
		Q = k
		goto e
	}
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if 96 < uint32(vj) {
		goto c5
	}
	OJ = 11
c6:
	OK = base.I32_extend8_s(vj)
	if OK <= 64 {
		goto c7
	}
	OL = OJ
c8:
	OM = (OL + vj) & 63
	abv = int32(*(*uint8)(unsafe.Add(a, uint32(OM)+uint32(_consts[34]))))
	if abv != OK {
		Q = k
		goto e
	}
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if 96 < uint32(vk) {
		goto c9
	}
	ON = 11
da:
	OO = base.I32_extend8_s(vk)
	if OO <= 64 {
		goto db
	}
	OP = ON
dc:
	OQ = (OP + vk) & 63
	abw = int32(*(*uint8)(unsafe.Add(a, uint32(OQ)+uint32(_consts[34]))))
	if abw != OO {
		Q = k
		goto e
	}
	OR = OI<<6 | OM<<12 | OQ<<18 | OE
	if OR == 0 {
		Q = k
		goto e
	}
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if 96 < uint32(vl) {
		goto dd
	}
	OS = 11
de:
	OT = base.I32_extend8_s(vl)
	if OT <= 64 {
		goto df
	}
	OU = OS
dg:
	OV = (OU + vl) & 63
	abx = int32(*(*uint8)(unsafe.Add(a, uint32(OV)+uint32(_consts[34]))))
	if abx != OT {
		Q = k
		goto e
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if 96 < uint32(vm) {
		goto dh
	}
	OW = 11
di:
	OX = base.I32_extend8_s(vm)
	if OX <= 64 {
		goto dj
	}
	OY = OW
dk:
	OZ = (OY + vm) & 63
	aby = int32(*(*uint8)(unsafe.Add(a, uint32(OZ)+uint32(_consts[34]))))
	if aby != OX {
		Q = k
		goto e
	}
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if 96 < uint32(vn) {
		goto dl
	}
	O0 = 11
dm:
	O1 = base.I32_extend8_s(vn)
	if O1 <= 64 {
		goto dn
	}
	O2 = O0
do:
	O3 = (O2 + vn) & 63
	abz = int32(*(*uint8)(unsafe.Add(a, uint32(O3)+uint32(_consts[34]))))
	if abz != O1 {
		Q = k
		goto e
	}
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if 96 < uint32(vo) {
		goto dp
	}
	O4 = 11
dq:
	O5 = base.I32_extend8_s(vo)
	if O5 <= 64 {
		goto dr
	}
	O6 = O4
ds:
	O7 = (O6 + vo) & 63
	abA = int32(*(*uint8)(unsafe.Add(a, uint32(O7)+uint32(_consts[34]))))
	if abA != O5 {
		Q = k
		goto e
	}
	O8 = NT + base.B2i32(NU != 0)
	abB = int32(*(*uint8)(unsafe.Add(a, uint32(O8))))
	if abB != 0 {
		goto dt
	}
du:
	acU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(t)+284)) = uint8(acU)
	ag4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(t)+276)) = ag4
	acV = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+285)) = uint8(acV)
	Z = v + 417
	gj = OR
	fs = OZ<<6 | O3<<12 | O7<<18 | OV
dv:
	acX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fs != acX {
		goto dw
	}
dx:
	vz = 0
	Q4 = gj >> 31
	acY = *(*int32)(unsafe.Add(a, _consts[35]))
	acZ = *(*int32)(unsafe.Add(a, _consts[36]))
	ac0 = *(*int32)(unsafe.Add(a, _consts[37]))
	ac1 = *(*int32)(unsafe.Add(a, _consts[38]))
	ac2 = *(*int32)(unsafe.Add(a, _consts[39]))
	ac3 = *(*int32)(unsafe.Add(a, _consts[40]))
	ac4 = *(*int32)(unsafe.Add(a, _consts[41]))
	ac5 = *(*int32)(unsafe.Add(a, _consts[42]))
	ac6 = *(*int32)(unsafe.Add(a, _consts[43]))
	ac7 = *(*int32)(unsafe.Add(a, _consts[44]))
	ac8 = *(*int32)(unsafe.Add(a, _consts[45]))
	ac9 = *(*int32)(unsafe.Add(a, _consts[46]))
	ada = *(*int32)(unsafe.Add(a, _consts[47]))
	adb = *(*int32)(unsafe.Add(a, _consts[48]))
	adc = *(*int32)(unsafe.Add(a, _consts[49]))
	add = *(*int32)(unsafe.Add(a, _consts[50]))
	ade = base.B2i32(vz < gj)
	if vz < gj {
		goto dy
	}
	Q5 = 204
dz:
	if vz < gj {
		goto dA
	}
	Q6 = 140
dB:
	adf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Q7 = acY | (acZ | (ac0 | (ac1 | (ac2 | (ac3 | ac4))))) | ac5
	Q8 = ac6 | (ac7 | (ac8 | (ac9 | (ada | (adb | (adc | add))))))
	Q9 = gj ^ Q4 - Q4
dC:
	vA = 0
	vB = Q8
	vC = Q7
	l2 = vA
	Ra = vB
	P = vC
dD:
	Rb = 16515072
	Rc = 258048
	Rd = 4032
	Re = base.I32_rotl(P, int32(23))&Rb | int32(uint32(P)>>11)&Rc | int32(uint32(P)>>13)&Rd | int32(uint32(P)>>15)&63
	adg = *(*int32)(unsafe.Add(a, uint32(l2+(t+Q6))))
	Rf = P<<1&62 | (P<<3&Rd | (P<<7&Rb | (P<<5&Rc | int32(uint32(P)>>31))))
	Rg = (Re ^ Rf) & adf
	Rh = Re ^ adg ^ Rg
	Ri = 4095
	adh = int32(*(*uint8)(unsafe.Add(a, uint32(Rh&Ri)+uint32(_consts[51]))))
	l3 = 2
	adi = *(*int32)(unsafe.Add(a, uint32(adh<<(uint(l3)%32))+uint32(_consts[52])))
	Rj = 12
	adj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Rh)>>(uint(Rj)%32)))+uint32(_consts[53]))))
	adk = *(*int32)(unsafe.Add(a, uint32(adj<<(uint(l3)%32))+uint32(_consts[54])))
	adl = *(*int32)(unsafe.Add(a, uint32(l2+(t+Q5))))
	Rk = Rf ^ adl ^ Rg
	adm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Rk)>>(uint(Rj)%32)))+uint32(_consts[55]))))
	adn = *(*int32)(unsafe.Add(a, uint32(adm<<(uint(l3)%32))+uint32(_consts[56])))
	ado = int32(*(*uint8)(unsafe.Add(a, uint32(Rk&Ri)+uint32(_consts[57]))))
	adp = *(*int32)(unsafe.Add(a, uint32(ado<<(uint(l3)%32))+uint32(_consts[58])))
	gm = adi | adk | adn | adp ^ Ra
	Rl = l2 + 4
	if Rl != 64 {
		vA = Rl
		vB = P
		vC = gm
		l2 = vA
		Ra = vB
		P = vC
		goto dD
	}
	Rm = Q9 - 1
	if Rm != 0 {
		Q7 = P
		Q8 = gm
		Q9 = Rm
		goto dC
	}
	Rn = 6
	dq = 1020
	Ro = int32(uint32(P)>>(uint(Rn)%32)) & dq
	adq = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[59])))
	Rp = 14
	Rq = int32(uint32(P)>>(uint(Rp)%32)) & dq
	adr = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[60])))
	Rr = 22
	Rs = int32(uint32(P)>>(uint(Rr)%32)) & dq
	ads = *(*int32)(unsafe.Add(a, uint32(Rs)+uint32(_consts[61])))
	Rt = int32(uint32(gm)>>(uint(Rn)%32)) & dq
	adt = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[62])))
	Ru = int32(uint32(gm)>>(uint(Rp)%32)) & dq
	adu = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[63])))
	Rv = int32(uint32(gm)>>(uint(Rr)%32)) & dq
	adv = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[64])))
	Rw = 2
	Rx = gm << (uint(Rw) % 32) & dq
	adw = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[65])))
	Ry = P << (uint(Rw) % 32) & dq
	adx = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = adq | (adr | (ads | (adt | (adu | adv) | adw))) | adx
	ady = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[67])))
	adz = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[68])))
	adA = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[69])))
	adB = *(*int32)(unsafe.Add(a, uint32(Rs)+uint32(_consts[70])))
	adC = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[71])))
	adD = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[72])))
	adE = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[73])))
	adF = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ady | (adz | (adA | (adB | (adC | (adD | (adE | adF))))))
	adG = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+11)) = uint8(adG)
	gn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	adH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gn)>>26))+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(adH)
	cS = 63
	adI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gn)>>8)&cS)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+3)) = uint8(adI)
	adJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gn)>>14)&cS)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+2)) = uint8(adJ)
	adK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gn)>>20)&cS)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+1)) = uint8(adK)
	it = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Rz = 2
	adL = int32(*(*uint8)(unsafe.Add(a, uint32(it<<(uint(Rz)%32)&60)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+10)) = uint8(adL)
	adM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(it)>>4)&cS)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+9)) = uint8(adM)
	adN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(it)>>10)&cS)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(adN)
	RA = 16
	RB = gn<<(uint(RA)%32) | int32(uint32(it)>>(uint(RA)%32))
	adO = int32(*(*uint8)(unsafe.Add(a, uint32(RB&cS)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+7)) = uint8(adO)
	adP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(it)>>22)&cS)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+6)) = uint8(adP)
	adQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gn)>>(uint(Rz)%32))&cS)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+4)) = uint8(adQ)
	adR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(RB)>>12)&cS)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+5)) = uint8(adR)
	Q = v + 408
e:
	m.G0 = n + 16
	if Q == 0 {
		A = k
		goto c
	}
	adS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if adS == 42 {
		goto dE
	}
dF:
	iu = Fn28022(m, Q)
	a = m.M
	iv = Fn9490(m, iu&-8+24)
	a = m.M
	adU = m.ExcPending
	if adU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(iv)+12)) = iu
	*(*int32)(unsafe.Add(a, uint32(iv)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(iv))) = 94489280513
	RC = iv + 16
	if iu != 0 {
		goto dG
	}
dH:
	adV = 0
	*(*uint8)(unsafe.Add(a, uint32(RC+iu))) = uint8(adV)
	A = iv
c:
	m.G0 = v + 432
	return A
cN:
	A = k
	goto c
cO:
	RW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch RW - 49 {
	case 0:
		goto dI
	case 1:
	default:
		A = k
		goto c
	case 4:
		goto dJ
	case 5:
		goto dK
	}
	Yw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Yw == 0 {
		A = k
		goto c
	}
	Yx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if Yx != 36 {
		A = k
		goto c
	}
	KS = 0
	base.MemoryFill(m, v, KS, int32(124))
	Yy = m.G0
	q = Yy - 416
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(KS)
	Yz = 12330
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(Yz)
	YA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if YA != 42 {
		goto ay
	}
	YB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if YB != 48 {
		goto ay
	}
	YC = 49
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(YC)
ay:
	KT = Fn8054(m, l0, l1, v, 124, 16)
	a = m.M
	agK = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(q)+320)) = agK
	agL = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(q)+328)) = agL
	agM = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(q)+336)) = agM
	agN = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(q)+342)) = agN
	if KT != 0 {
		goto dL
	}
	ga = 23084540
dM:
	KV = *(*int32)(unsafe.Add(a, _consts[79]))
	dr = 6148914691236517205
	*(*int64)(unsafe.Add(a, uint32(q)+404)) = dr
	*(*int64)(unsafe.Add(a, uint32(q)+398)) = dr
	*(*int64)(unsafe.Add(a, uint32(q)+390)) = dr
	*(*int64)(unsafe.Add(a, uint32(q)+382)) = dr
	*(*int64)(unsafe.Add(a, uint32(q)+374)) = dr
	*(*int64)(unsafe.Add(a, uint32(q)+366)) = dr
	*(*int64)(unsafe.Add(a, uint32(q)+358)) = dr
	*(*int64)(unsafe.Add(a, uint32(q)+350)) = dr
	YF = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+412)) = uint8(YF)
	KW = q + 350
	ca = Fn8054(m, 8388663, q+320, KW, 61, 1)
	a = m.M
	if ca != KW {
		uc = k
		goto az
	}
	agO = *(*int64)(unsafe.Add(a, uint32(ca)))
	agP = *(*int64)(unsafe.Add(a, uint32(q)+320))
	agQ = *(*int64)(unsafe.Add(a, uint32(ca+8)))
	agR = *(*int64)(unsafe.Add(a, uint32(q+328)))
	agS = *(*int64)(unsafe.Add(a, uint32(ca+16)))
	agT = *(*int64)(unsafe.Add(a, uint32(q+336)))
	agU = *(*int64)(unsafe.Add(a, uint32(ca+21)))
	agV = *(*int64)(unsafe.Add(a, uint32(q+341)))
	if agO^agP|(agQ^agR)|(agS^agT|(agU^agV)) != 0 {
		uc = k
		goto az
	}
	YG = int32(*(*uint16)(unsafe.Add(a, uint32(ca+61))))
	YH = int32(*(*uint16)(unsafe.Add(a, uint32(ga+32))))
	agW = *(*int64)(unsafe.Add(a, uint32(ca)+29))
	agX = *(*int64)(unsafe.Add(a, uint32(ga)))
	agY = *(*int64)(unsafe.Add(a, uint32(ca+37)))
	agZ = *(*int64)(unsafe.Add(a, uint32(ga+8)))
	ag0 = *(*int64)(unsafe.Add(a, uint32(ca+45)))
	ag1 = *(*int64)(unsafe.Add(a, uint32(ga+16)))
	ag2 = *(*int64)(unsafe.Add(a, uint32(ca+53)))
	ag3 = *(*int64)(unsafe.Add(a, uint32(ga+24)))
	uc = base.B2i32(base.I64_extend_i32_u(YG^YH)&65535|(agW^agX|(agY^agZ)|(ag0^ag1|(ag2^ag3))) == 0)
az:
	ii = 0
	ud = 9177084
dN:
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(ud))))
	if KX != 0 {
		goto dO
	}
	ue = 9177084
dP:
	KY = int32(*(*uint8)(unsafe.Add(a, uint32(ue))))
	if KY != 0 {
		goto dQ
	}
	uf = 9177084
dR:
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(uf))))
	if KZ != 0 {
		goto dS
	}
	ug = 9177084
dT:
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(ug))))
	K1 = (KY<<8|KX<<16|KZ)<<8 | K0
	*(*int32)(unsafe.Add(a, uint32(q+240+ii))) = K1
	YI = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(q+160+ii))) = K1 ^ YI
	if K0 != 0 {
		goto dU
	}
	K2 = 9177084
dV:
	K3 = ii + 4
	if K3 != 72 {
		ii = K3
		ud = K2
		goto dN
	}
	YJ = *(*int32)(unsafe.Add(a, uint32(q)+160))
	ij = 0
	uh = 9177084
dW:
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(uh))))
	if K4 != 0 {
		goto dX
	}
	ui = 9177084
dY:
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(ui))))
	if K5 != 0 {
		goto dZ
	}
	uj = 9177084
d0:
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(uj))))
	if K6 != 0 {
		goto d1
	}
	uk = 9177084
d2:
	K7 = int32(*(*uint8)(unsafe.Add(a, uint32(uk))))
	K8 = (K5<<8|K4<<16|K6)<<8 | K7
	*(*int32)(unsafe.Add(a, uint32(q+80+ij))) = K8
	YK = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(ij+q))) = K8 ^ YK
	if K7 != 0 {
		goto d3
	}
	K9 = 9177084
d4:
	La = ij + 4
	if La != 72 {
		ij = La
		uh = K9
		goto dW
	}
	if uc&base.B2i32(YJ == -610510404) == 0 {
		goto m
	}
	YL = *(*int32)(unsafe.Add(a, uint32(q)+148))
	if YL != 859059456 {
		goto m
	}
	ul = q + 240
	um = q + 80
	Lb = 72
d5:
	Lc = int32(*(*uint8)(unsafe.Add(a, uint32(ul))))
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(um))))
	if Lc == Ld {
		goto d6
	}
	Lf = Lc - Ld
d7:
	if Lf != 0 {
		goto m
	}
	uo = q + 160
	up = q
	Lg = 72
d8:
	Lh = int32(*(*uint8)(unsafe.Add(a, uint32(uo))))
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(up))))
	if Lh == Li {
		goto d9
	}
	Lk = Lh - Li
ea:
	*(*int32)(unsafe.Add(a, _consts[79])) = KV
	if Lk != 0 {
		goto aA
	}
	Ll = KT
eb:
	m.G0 = q + 416
	if Ll != 0 {
		goto ec
	}
	Ln = k
ed:
	base.MemoryFill(m, v, int32(0), int32(124))
	A = Ln
	goto c
dJ:
	WR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if WR != 36 {
		A = k
		goto c
	}
	ad = Fn9473(m)
	a = m.M
	WS = m.ExcPending
	if WS != 0 {
		goto a
	}
	WT = m.G0
	d = WT - 416
	m.G0 = d
	Ex = 5000
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Ey != 36 {
		goto ee
	}
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if Ez != 53 {
		goto ef
	}
	WU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	p3 = 36 - WU
aB:
	if p3 != 0 {
		goto eg
	}
	EA = 3
eh:
	hV = l1 + EA
	EB = 23089988
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	if EC == 0 {
		goto ei
	}
	p4 = hV + 1
	fM = EB
	p5 = 6
	hW = EC
ej:
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if hW != ED {
		jz = fM
		jA = hW
		goto n
	}
	if ED == 0 {
		jz = fM
		jA = hW
		goto n
	}
	if p5 == 0 {
		jz = fM
		jA = hW
		goto n
	}
	p6 = 1
	EE = fM + p6
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(p4))))
	if EF != 0 {
		p4 = p4 + p6
		fM = EE
		p5 = p5 - p6
		hW = EF
		goto ej
	}
	jz = EE
	jA = 0
n:
	EG = jz
	EH = jA
ek:
	WV = int32(*(*uint8)(unsafe.Add(a, uint32(EG))))
	if EH-WV != 0 {
		goto el
	}
	EI = Fn28006(m, hV+7, d+180, 10)
	a = m.M
	WW = m.ExcPending
	if WW != 0 {
		goto a
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(d)+180))
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(EJ))))
	if EK == 36 {
		goto em
	}
	EL = hV
	EM = Ex
en:
	cj = EL
	jB = EM
	EN = base.B2i32(EK == 36)
eo:
	WX = 9274008
	WY = m.G0
	cY = WY - 32
	m.G0 = cY
	p7 = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if p7 != 0 {
		goto ep
	}
eq:
	W0 = Fn28014(m, cj, base.I32_extend8_s(p7))
	a = m.M
	jC = W0
o:
	m.G0 = cY + 32
	ET = jC - cj
	i = Fn28022(m, l0)
	a = m.M
	if l0&3 != 0 {
		goto er
	}
	N = l0
	qg = d
	qh = k
	qi = k
	EX = k
es:
	if uint32(ET) < 16 {
		goto et
	}
	s = 16
eu:
	EY = cj & 3
	if EY != 0 {
		goto ev
	}
	y = cj
	qj = qg
	qk = k
	ql = k
ew:
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(d)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(d)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+212)) = 0
	bA = d + 180
	jF = *(*int32)(unsafe.Add(a, uint32(bA)+40))
	if jF != 0 {
		goto ex
	}
	em = N
	en = i
ey:
	if 64 <= uint32(en) {
		goto ez
	}
	E6 = em
	qp = en
eA:
	if qp == 0 {
		goto eB
	}
	qq = E6
	hX = qp
aC:
	qr = d + 224
	E7 = *(*int32)(unsafe.Add(a, uint32(bA)+40))
	if hX != 0 {
		goto eC
	}
eD:
	qs = hX + E7
	if uint32(qs) < 64 {
		qt = qs
		goto aD
	}
	Fn8060(m, qr, 64, bA)
	a = m.M
	jH = qs + -64
	if jH == 0 {
		qt = jH
		goto aD
	}
	base.MemoryCopy(m, qr, d+288, jH)
	qt = jH
aD:
	*(*int32)(unsafe.Add(a, uint32(bA)+40)) = qt
eB:
	bC = d + 180
	jI = *(*int32)(unsafe.Add(a, uint32(bC)+40))
	if jI != 0 {
		goto eE
	}
	eo = y
	ep = s
eF:
	if 64 <= uint32(ep) {
		goto eG
	}
	Ff = eo
	qx = ep
eH:
	if qx == 0 {
		goto eI
	}
	qy = Ff
	hY = qx
aE:
	qz = d + 224
	Fg = *(*int32)(unsafe.Add(a, uint32(bC)+40))
	if hY != 0 {
		goto eJ
	}
eK:
	qA = hY + Fg
	if uint32(qA) < 64 {
		qB = qA
		goto aF
	}
	Fn8060(m, qz, 64, bC)
	a = m.M
	jK = qA + -64
	if jK == 0 {
		qB = jK
		goto aF
	}
	base.MemoryCopy(m, qz, d+288, jK)
	qB = jK
aF:
	*(*int32)(unsafe.Add(a, uint32(bC)+40)) = qB
eI:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	bE = d + 8
	jL = *(*int32)(unsafe.Add(a, uint32(bE)+40))
	if jL != 0 {
		goto eL
	}
	eq = N
	er = i
eM:
	if 64 <= uint32(er) {
		goto eN
	}
	Fo = eq
	qF = er
eO:
	if qF == 0 {
		goto eP
	}
	qG = Fo
	hZ = qF
aG:
	qH = d + 52
	Fp = *(*int32)(unsafe.Add(a, uint32(bE)+40))
	if hZ != 0 {
		goto eQ
	}
eR:
	qI = hZ + Fp
	if uint32(qI) < 64 {
		qJ = qI
		goto aH
	}
	Fn8060(m, qH, 64, bE)
	a = m.M
	jN = qI + -64
	if jN == 0 {
		qJ = jN
		goto aH
	}
	base.MemoryCopy(m, qH, d+116, jN)
	qJ = jN
aH:
	*(*int32)(unsafe.Add(a, uint32(bE)+40)) = qJ
eP:
	bG = d + 8
	jO = *(*int32)(unsafe.Add(a, uint32(bG)+40))
	if jO != 0 {
		goto eS
	}
	es = y
	et = s
eT:
	if 64 <= uint32(et) {
		goto eU
	}
	Fx = es
	qN = et
eV:
	if qN == 0 {
		goto eW
	}
	qO = Fx
	h0 = qN
aI:
	qP = d + 52
	Fy = *(*int32)(unsafe.Add(a, uint32(bG)+40))
	if h0 != 0 {
		goto eX
	}
eY:
	qQ = h0 + Fy
	if uint32(qQ) < 64 {
		qR = qQ
		goto aJ
	}
	Fn8060(m, qP, 64, bG)
	a = m.M
	jQ = qQ + -64
	if jQ == 0 {
		qR = jQ
		goto aJ
	}
	base.MemoryCopy(m, qP, d+116, jQ)
	qR = jQ
aJ:
	*(*int32)(unsafe.Add(a, uint32(bG)+40)) = qR
eW:
	bI = d + 8
	jR = *(*int32)(unsafe.Add(a, uint32(bI)+40))
	if jR != 0 {
		goto eZ
	}
	eu = N
	ev = i
e0:
	if 64 <= uint32(ev) {
		goto e1
	}
	FG = eu
	qV = ev
e2:
	if qV == 0 {
		goto e3
	}
	qW = FG
	h1 = qV
aK:
	qX = d + 52
	FH = *(*int32)(unsafe.Add(a, uint32(bI)+40))
	if h1 != 0 {
		goto e4
	}
e5:
	qY = h1 + FH
	if uint32(qY) < 64 {
		qZ = qY
		goto aL
	}
	Fn8060(m, qX, 64, bI)
	a = m.M
	jT = qY + -64
	if jT == 0 {
		qZ = jT
		goto aL
	}
	base.MemoryCopy(m, qX, d+116, jT)
	qZ = jT
aL:
	*(*int32)(unsafe.Add(a, uint32(bI)+40)) = qZ
e3:
	S = d + 8
	f = d + 384
	FI = *(*int32)(unsafe.Add(a, uint32(S)+32))
	jU = *(*int32)(unsafe.Add(a, uint32(S)+40))
	ew = FI + jU
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = ew
	FJ = *(*int32)(unsafe.Add(a, uint32(S)+36))
	if uint32(ew) < uint32(FI) {
		goto e6
	}
	jV = FJ
e7:
	q0 = d + 52
	FL = 56
	if uint32(jU) < uint32(FL) {
		goto e8
	}
	jW = 120
e9:
	FM = jW - jU
	if FM != 0 {
		goto fa
	}
fb:
	FN = q0 + jW
	FO = 5
	FP = 65280
	FQ = 11
	FR = 16711680
	*(*int32)(unsafe.Add(a, uint32(FN)+4)) = int32(uint32(ew)>>21)&255 | (int32(uint32(ew)>>(uint(FO)%32))&FP | (ew<<(uint(FQ)%32)&FR | ew<<27))
	FS = jV << 3
	FT = 24
	*(*int32)(unsafe.Add(a, uint32(FN))) = int32(uint32(jV)>>(uint(FO)%32))&FP | (jV<<(uint(FQ)%32)&FR | (FS|int32(uint32(ew)>>29))<<(uint(FT)%32)) | int32(uint32(FS)>>(uint(FT)%32))
	B = 8
	Fn8060(m, q0, jW+B, S)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(S)))
	cZ = 16
	c0 = -16711936
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32((q1^base.I32_rotr(q1, cZ))&c0)>>(uint(B)%32)) ^ base.I32_rotr(q1, B)
	q2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32((q2^base.I32_rotr(q2, cZ))&c0)>>(uint(B)%32)) ^ base.I32_rotr(q2, B)
	q3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(uint32((q3^base.I32_rotr(q3, cZ))&c0)>>(uint(B)%32)) ^ base.I32_rotr(q3, B)
	q4 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32((q4^base.I32_rotr(q4, cZ))&c0)>>(uint(B)%32)) ^ base.I32_rotr(q4, B)
	q5 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = int32(uint32((q5^base.I32_rotr(q5, cZ))&c0)>>(uint(B)%32)) ^ base.I32_rotr(q5, B)
	q6 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = int32(uint32((q6^base.I32_rotr(q6, cZ))&c0)>>(uint(B)%32)) ^ base.I32_rotr(q6, B)
	q7 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = int32(uint32((q7^base.I32_rotr(q7, cZ))&c0)>>(uint(B)%32)) ^ base.I32_rotr(q7, B)
	q8 = *(*int32)(unsafe.Add(a, uint32(S)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = int32(uint32((q8^base.I32_rotr(q8, cZ))&c0)>>(uint(B)%32)) ^ base.I32_rotr(q8, B)
	if 33 <= uint32(i) {
		goto fc
	}
	bO = d + 180
	j4 = *(*int32)(unsafe.Add(a, uint32(bO)+40))
	if j4 != 0 {
		goto fd
	}
	eB = f
	eC = i
fe:
	if 64 <= uint32(eC) {
		goto ff
	}
	Gl = eB
	rs = eC
fg:
	if rs == 0 {
		goto fh
	}
	rt = Gl
	h4 = rs
aM:
	ru = d + 224
	Gm = *(*int32)(unsafe.Add(a, uint32(bO)+40))
	if h4 != 0 {
		goto fi
	}
fj:
	rv = h4 + Gm
	if uint32(rv) < 64 {
		rw = rv
		goto aN
	}
	Fn8060(m, ru, 64, bO)
	a = m.M
	j6 = rv + -64
	if j6 == 0 {
		rw = j6
		goto aN
	}
	base.MemoryCopy(m, ru, d+288, j6)
	rw = j6
aN:
	*(*int32)(unsafe.Add(a, uint32(bO)+40)) = rw
fh:
	if i != 0 {
		goto aO
	}
	GG = 1
fk:
	T = d + 180
	GH = *(*int32)(unsafe.Add(a, uint32(T)+32))
	ke = *(*int32)(unsafe.Add(a, uint32(T)+40))
	eH = GH + ke
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = eH
	GI = *(*int32)(unsafe.Add(a, uint32(T)+36))
	if uint32(eH) < uint32(GH) {
		goto fl
	}
	kf = GI
fm:
	rO = d + 224
	GK = 56
	if uint32(ke) < uint32(GK) {
		goto fn
	}
	kg = 120
fo:
	GL = kg - ke
	if GL != 0 {
		goto fp
	}
fq:
	GM = rO + kg
	GN = 5
	GO = 65280
	GP = 11
	GQ = 16711680
	*(*int32)(unsafe.Add(a, uint32(GM)+4)) = int32(uint32(eH)>>21)&255 | (int32(uint32(eH)>>(uint(GN)%32))&GO | (eH<<(uint(GP)%32)&GQ | eH<<27))
	GR = kf << 3
	GS = 24
	*(*int32)(unsafe.Add(a, uint32(GM))) = int32(uint32(kf)>>(uint(GN)%32))&GO | (kf<<(uint(GP)%32)&GQ | (GR|int32(uint32(eH)>>29))<<(uint(GS)%32)) | int32(uint32(GR)>>(uint(GS)%32))
	C = 8
	Fn8060(m, rO, kg+C, T)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, uint32(T)))
	c1 = 16
	c2 = -16711936
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32((rP^base.I32_rotr(rP, c1))&c2)>>(uint(C)%32)) ^ base.I32_rotr(rP, C)
	rQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32((rQ^base.I32_rotr(rQ, c1))&c2)>>(uint(C)%32)) ^ base.I32_rotr(rQ, C)
	rR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(uint32((rR^base.I32_rotr(rR, c1))&c2)>>(uint(C)%32)) ^ base.I32_rotr(rR, C)
	rS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32((rS^base.I32_rotr(rS, c1))&c2)>>(uint(C)%32)) ^ base.I32_rotr(rS, C)
	rT = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = int32(uint32((rT^base.I32_rotr(rT, c1))&c2)>>(uint(C)%32)) ^ base.I32_rotr(rT, C)
	rU = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = int32(uint32((rU^base.I32_rotr(rU, c1))&c2)>>(uint(C)%32)) ^ base.I32_rotr(rU, C)
	rV = *(*int32)(unsafe.Add(a, uint32(T)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = int32(uint32((rV^base.I32_rotr(rV, c1))&c2)>>(uint(C)%32)) ^ base.I32_rotr(rV, C)
	rW = *(*int32)(unsafe.Add(a, uint32(T)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = int32(uint32((rW^base.I32_rotr(rW, c1))&c2)>>(uint(C)%32)) ^ base.I32_rotr(rW, C)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -4942790177982912921
	GT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = GT
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	if GG == GT {
		goto fr
	}
fs:
	U = d + 8
	x = d + 352
	G6 = *(*int32)(unsafe.Add(a, uint32(U)+32))
	kk = *(*int32)(unsafe.Add(a, uint32(U)+40))
	eK = G6 + kk
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = eK
	G7 = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if uint32(eK) < uint32(G6) {
		goto ft
	}
	kl = G7
fu:
	r5 = d + 52
	G9 = 56
	if uint32(kk) < uint32(G9) {
		goto fv
	}
	km = 120
fw:
	Ha = km - kk
	if Ha != 0 {
		goto fx
	}
fy:
	Hb = r5 + km
	Hc = 5
	Hd = 65280
	He = 11
	Hf = 16711680
	*(*int32)(unsafe.Add(a, uint32(Hb)+4)) = int32(uint32(eK)>>21)&255 | (int32(uint32(eK)>>(uint(Hc)%32))&Hd | (eK<<(uint(He)%32)&Hf | eK<<27))
	Hg = kl << 3
	Hh = 24
	*(*int32)(unsafe.Add(a, uint32(Hb))) = int32(uint32(kl)>>(uint(Hc)%32))&Hd | (kl<<(uint(He)%32)&Hf | (Hg|int32(uint32(eK)>>29))<<(uint(Hh)%32)) | int32(uint32(Hg)>>(uint(Hh)%32))
	D = 8
	Fn8060(m, r5, km+D, U)
	a = m.M
	r6 = *(*int32)(unsafe.Add(a, uint32(U)))
	c3 = 16
	c4 = -16711936
	*(*int32)(unsafe.Add(a, uint32(x))) = int32(uint32((r6^base.I32_rotr(r6, c3))&c4)>>(uint(D)%32)) ^ base.I32_rotr(r6, D)
	r7 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = int32(uint32((r7^base.I32_rotr(r7, c3))&c4)>>(uint(D)%32)) ^ base.I32_rotr(r7, D)
	r8 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = int32(uint32((r8^base.I32_rotr(r8, c3))&c4)>>(uint(D)%32)) ^ base.I32_rotr(r8, D)
	r9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = int32(uint32((r9^base.I32_rotr(r9, c3))&c4)>>(uint(D)%32)) ^ base.I32_rotr(r9, D)
	sa = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = int32(uint32((sa^base.I32_rotr(sa, c3))&c4)>>(uint(D)%32)) ^ base.I32_rotr(sa, D)
	sb = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = int32(uint32((sb^base.I32_rotr(sb, c3))&c4)>>(uint(D)%32)) ^ base.I32_rotr(sb, D)
	sc = *(*int32)(unsafe.Add(a, uint32(U)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = int32(uint32((sc^base.I32_rotr(sc, c3))&c4)>>(uint(D)%32)) ^ base.I32_rotr(sc, D)
	sd = *(*int32)(unsafe.Add(a, uint32(U)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = int32(uint32((sd^base.I32_rotr(sd, c3))&c4)>>(uint(D)%32)) ^ base.I32_rotr(sd, D)
	if 32769 <= uint32(i) {
		goto fz
	}
	fZ = qj - (i+15)&-16
	m.G0 = fZ
	if uint32(i) < 32 {
		Hm = fZ
		sg = i
		Hn = fZ
		ae = fZ
		goto fA
	}
	Hi = fZ
	se = fZ
fB:
	f0 = se
	Hj = i
fC:
	afM = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(f0)+24)) = afM
	afN = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(f0)+16)) = afN
	afO = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(f0)+8)) = afO
	afP = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(f0))) = afP
	Hk = 32
	Hl = f0 + Hk
	sf = Hj - Hk
	if 31 < uint32(sf) {
		f0 = Hl
		Hj = sf
		goto fC
	}
	Hm = Hl
	sg = sf
	Hn = Hi
	ae = se
fA:
	if sg != 0 {
		goto fD
	}
fE:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -4942790177982912921
	Ho = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Ho
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	Hp = Ho
fF:
	bW = d + 8
	kn = *(*int32)(unsafe.Add(a, uint32(bW)+40))
	if kn != 0 {
		goto fG
	}
	eL = y
	eM = s
fH:
	if 64 <= uint32(eM) {
		goto fI
	}
	Hx = eL
	sk = eM
fJ:
	if sk == 0 {
		goto fK
	}
	sl = Hx
	h8 = sk
aP:
	sm = d + 52
	Hy = *(*int32)(unsafe.Add(a, uint32(bW)+40))
	if h8 != 0 {
		goto fL
	}
fM:
	sn = h8 + Hy
	if uint32(sn) < 64 {
		so = sn
		goto aQ
	}
	Fn8060(m, sm, 64, bW)
	a = m.M
	kp = sn + -64
	if kp == 0 {
		so = kp
		goto aQ
	}
	base.MemoryCopy(m, sm, d+116, kp)
	so = kp
aQ:
	*(*int32)(unsafe.Add(a, uint32(bW)+40)) = so
fK:
	Hz = Hp + 1
	Xk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(Hz) < uint32(Xk+16) {
		Hp = Hz
		goto fF
	}
	V = d + 8
	HA = *(*int32)(unsafe.Add(a, uint32(V)+32))
	kq = *(*int32)(unsafe.Add(a, uint32(V)+40))
	eN = HA + kq
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = eN
	HB = *(*int32)(unsafe.Add(a, uint32(V)+36))
	if uint32(eN) < uint32(HA) {
		goto fN
	}
	kr = HB
fO:
	sp = d + 52
	HD = 56
	if uint32(kq) < uint32(HD) {
		goto fP
	}
	ks = 120
fQ:
	HE = ks - kq
	if HE != 0 {
		goto fR
	}
fS:
	HF = sp + ks
	HG = 5
	HH = 65280
	HI = 11
	HJ = 16711680
	*(*int32)(unsafe.Add(a, uint32(HF)+4)) = int32(uint32(eN)>>21)&255 | (int32(uint32(eN)>>(uint(HG)%32))&HH | (eN<<(uint(HI)%32)&HJ | eN<<27))
	HK = kr << 3
	HL = 24
	*(*int32)(unsafe.Add(a, uint32(HF))) = int32(uint32(kr)>>(uint(HG)%32))&HH | (kr<<(uint(HI)%32)&HJ | (HK|int32(uint32(eN)>>29))<<(uint(HL)%32)) | int32(uint32(HK)>>(uint(HL)%32))
	E = 8
	Fn8060(m, sp, ks+E, V)
	a = m.M
	sq = *(*int32)(unsafe.Add(a, uint32(V)))
	c5 = 16
	c6 = -16711936
	*(*int32)(unsafe.Add(a, uint32(x))) = int32(uint32((sq^base.I32_rotr(sq, c5))&c6)>>(uint(E)%32)) ^ base.I32_rotr(sq, E)
	sr = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = int32(uint32((sr^base.I32_rotr(sr, c5))&c6)>>(uint(E)%32)) ^ base.I32_rotr(sr, E)
	ss = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = int32(uint32((ss^base.I32_rotr(ss, c5))&c6)>>(uint(E)%32)) ^ base.I32_rotr(ss, E)
	st = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = int32(uint32((st^base.I32_rotr(st, c5))&c6)>>(uint(E)%32)) ^ base.I32_rotr(st, E)
	su = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = int32(uint32((su^base.I32_rotr(su, c5))&c6)>>(uint(E)%32)) ^ base.I32_rotr(su, E)
	sv = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = int32(uint32((sv^base.I32_rotr(sv, c5))&c6)>>(uint(E)%32)) ^ base.I32_rotr(sv, E)
	sw = *(*int32)(unsafe.Add(a, uint32(V)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = int32(uint32((sw^base.I32_rotr(sw, c5))&c6)>>(uint(E)%32)) ^ base.I32_rotr(sw, E)
	sx = *(*int32)(unsafe.Add(a, uint32(V)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = int32(uint32((sx^base.I32_rotr(sx, c5))&c6)>>(uint(E)%32)) ^ base.I32_rotr(sx, E)
	f2 = Hn - (s+15)&-16
	m.G0 = f2
	if s != 0 {
		goto fT
	}
fU:
	if jB != 0 {
		goto fV
	}
fW:
	tt = 23089984
	tu = 123
	if (ad^tt)&3 != 0 {
		goto fX
	}
	Xt = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if Xt == 0 {
		goto fY
	}
	tv = tu
	kQ = ad
	kR = tt
fZ:
	tw = *(*int32)(unsafe.Add(a, uint32(kR)))
	IT = -2139062144
	if (16843008-tw|tw)&IT != IT {
		IX = tv
		IY = kQ
		IZ = kR
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = tw
	tx = 4
	IU = kQ + tx
	IV = kR + tx
	ty = tv - tx
	if 3 < uint32(ty) {
		tv = ty
		kQ = IU
		kR = IV
		goto fZ
	}
	tz = ty
	tA = IU
	IW = IV
f1:
	if tz == 0 {
		I3 = tA
		goto f2
	}
	IX = tz
	IY = tA
	IZ = IW
f0:
	tB = IX
	kS = IY
	tC = IZ
f3:
	I0 = int32(*(*uint8)(unsafe.Add(a, uint32(tC))))
	*(*uint8)(unsafe.Add(a, uint32(kS))) = uint8(I0)
	if I0 == 0 {
		goto f4
	}
	tD = 1
	I1 = kS + tD
	I2 = tB - tD
	if I2 != 0 {
		tB = I2
		kS = I1
		tC = tC + tD
		goto f3
	}
	I3 = I1
f2:
	kT = 0
	tE = I3
aR:
	if kT != 0 {
		goto f5
	}
f6:
	tF = ad + 3
	if EN != 0 {
		goto f7
	}
	kU = 120
	af = tF
f8:
	I6 = Fn28022(m, y)
	a = m.M
	I7 = 0
	if I7 < kU {
		goto f9
	}
	tG = I7
ga:
	if uint32(tG) < uint32(s) {
		goto gb
	}
	X = s
gc:
	if (af^y)&3 != 0 {
		goto gd
	}
	I8 = 0
	I9 = base.B2i32(X != I8)
	if y&3 == I8 {
		goto ge
	}
	if X == 0 {
		goto gf
	}
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(Ja)
	if Ja == 0 {
		goto gg
	}
	tH = 1
	tI = af + tH
	kV = X - tH
	Jb = 0
	tJ = y + tH
	if tJ&3 == Jb {
		goto aS
	}
	if kV == 0 {
		goto aS
	}
	Jc = int32(*(*uint8)(unsafe.Add(a, uint32(tJ))))
	*(*uint8)(unsafe.Add(a, uint32(tI))) = uint8(Jc)
	if Jc == 0 {
		da = kV
		e2 = tI
		goto i
	}
	tK = 2
	tL = af + tK
	kW = X - tK
	Jd = 0
	tM = y + tK
	if tM&3 == Jd {
		goto aT
	}
	if kW == 0 {
		goto aT
	}
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(tM))))
	*(*uint8)(unsafe.Add(a, uint32(tL))) = uint8(Je)
	if Je == 0 {
		da = kW
		e2 = tL
		goto i
	}
	kX = 3
	tN = af + kX
	kY = X - kX
	Jf = 0
	tO = y + kX
	if tO&kX == Jf {
		goto aU
	}
	if kY == 0 {
		goto aU
	}
	Jg = int32(*(*uint8)(unsafe.Add(a, uint32(tO))))
	*(*uint8)(unsafe.Add(a, uint32(tN))) = uint8(Jg)
	if Jg == 0 {
		da = kY
		e2 = tN
		goto i
	}
	tP = 4
	Jh = X - tP
	cC = Jh
	cD = af + tP
	c9 = y + tP
	f9 = base.B2i32(Jh != 0)
j:
	if f9 == 0 {
		tY = cD
		goto aV
	}
	Xv = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if Xv == 0 {
		goto gh
	}
	if uint32(cC) < 4 {
		k1 = cC
		k2 = cD
		tU = c9
		goto aW
	}
	tQ = cC
	kZ = cD
	k0 = c9
gi:
	tR = *(*int32)(unsafe.Add(a, uint32(k0)))
	Ji = -2139062144
	if (16843008-tR|tR)&Ji != Ji {
		Jl = tQ
		Jm = kZ
		Jn = k0
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(kZ))) = tR
	tS = 4
	Jj = kZ + tS
	Jk = k0 + tS
	tT = tQ - tS
	if 3 < uint32(tT) {
		tQ = tT
		kZ = Jj
		k0 = Jk
		goto gi
	}
	k1 = tT
	k2 = Jj
	tU = Jk
aW:
	if k1 == 0 {
		tY = k2
		goto aV
	}
	Jl = k1
	Jm = k2
	Jn = tU
gj:
	tV = Jl
	k3 = Jm
	tW = Jn
gk:
	Jo = int32(*(*uint8)(unsafe.Add(a, uint32(tW))))
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(Jo)
	if Jo == 0 {
		goto gl
	}
	tX = 1
	Jp = k3 + tX
	Jq = tV - tX
	if Jq != 0 {
		tV = Jq
		k3 = Jp
		tW = tW + tX
		goto gk
	}
	tY = Jp
aV:
	da = 0
	e2 = tY
i:
	if da != 0 {
		goto gm
	}
gn:
	db = kU - X
	if db <= 0 {
		goto f
	}
	if uint32(I6) < uint32(X) {
		goto gp
	}
	Jr = X
gq:
	cE = af + Jr
	Xw = 36
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(Xw)
	Js = db - 1
	if Js == 0 {
		goto f
	}
	Jt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	Xx = int32(*(*uint8)(unsafe.Add(a, uint32(Jt&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(cE)+1)) = uint8(Xx)
	if Js == 1 {
		goto gr
	}
	Jv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Xy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	Jw = Xy << 8
	Xz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Jw|Jt)>>6)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(cE)+2)) = uint8(Xz)
	if db < 4 {
		goto gs
	}
	XA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Jw|Jv<<16)>>12)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(cE)+3)) = uint8(XA)
	if db == 4 {
		goto gt
	}
	XB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Jv)>>2))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(cE)+4)) = uint8(XB)
	Jz = 5
	aW = db - Jz
	aX = cE + Jz
p:
	if aW == 0 {
		goto f
	}
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	XC = int32(*(*uint8)(unsafe.Add(a, uint32(JA&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(XC)
	if aW == 1 {
		goto gu
	}
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	XD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	JD = XD << 8
	XE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JD|JA)>>6)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(aX)+1)) = uint8(XE)
	if aW < 3 {
		goto gv
	}
	XF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JD|JC<<16)>>12)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(aX)+2)) = uint8(XF)
	if aW == 3 {
		goto gw
	}
	XG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JC)>>2))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(aX)+3)) = uint8(XG)
	JG = 4
	aY = aW - JG
	aZ = aX + JG
q:
	if aY == 0 {
		goto f
	}
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	XH = int32(*(*uint8)(unsafe.Add(a, uint32(JH&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(XH)
	if aY == 1 {
		goto gx
	}
	JJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	XI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	JK = XI << 8
	XJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JK|JH)>>6)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(aZ)+1)) = uint8(XJ)
	if aY < 3 {
		goto gy
	}
	XK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JK|JJ<<16)>>12)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(aZ)+2)) = uint8(XK)
	if aY == 3 {
		goto gz
	}
	XL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JJ)>>2))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(aZ)+3)) = uint8(XL)
	JN = 4
	a0 = aY - JN
	a1 = aZ + JN
r:
	if a0 == 0 {
		goto f
	}
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	XM = int32(*(*uint8)(unsafe.Add(a, uint32(JO&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(XM)
	if a0 == 1 {
		goto gA
	}
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	XN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	JR = XN << 8
	XO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JR|JO)>>6)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a1)+1)) = uint8(XO)
	if a0 < 3 {
		goto gB
	}
	XP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JR|JQ<<16)>>12)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a1)+2)) = uint8(XP)
	if a0 == 3 {
		goto gC
	}
	XQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JQ)>>2))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a1)+3)) = uint8(XQ)
	JU = 4
	a2 = a0 - JU
	a3 = a1 + JU
s:
	if a2 == 0 {
		goto f
	}
	JV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	XR = int32(*(*uint8)(unsafe.Add(a, uint32(JV&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(XR)
	if a2 == 1 {
		goto gD
	}
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	XS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	JY = XS << 8
	XT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JY|JV)>>6)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a3)+1)) = uint8(XT)
	if a2 < 3 {
		goto gE
	}
	XU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JY|JX<<16)>>12)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a3)+2)) = uint8(XU)
	if a2 == 3 {
		goto gF
	}
	XV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(JX)>>2))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a3)+3)) = uint8(XV)
	J1 = 4
	a4 = a2 - J1
	a5 = a3 + J1
t:
	if a4 == 0 {
		goto f
	}
	J2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	XW = int32(*(*uint8)(unsafe.Add(a, uint32(J2&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(XW)
	if a4 == 1 {
		goto gG
	}
	J4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	XX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	J5 = XX << 8
	XY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J5|J2)>>6)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a5)+1)) = uint8(XY)
	if a4 < 3 {
		goto gH
	}
	XZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J5|J4<<16)>>12)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a5)+2)) = uint8(XZ)
	if a4 == 3 {
		goto gI
	}
	X0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J4)>>2))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a5)+3)) = uint8(X0)
	J8 = 4
	a6 = a4 - J8
	a7 = a5 + J8
u:
	if a6 == 0 {
		goto f
	}
	J9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	X1 = int32(*(*uint8)(unsafe.Add(a, uint32(J9&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(X1)
	if a6 == 1 {
		goto gJ
	}
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	X2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	Kc = X2 << 8
	X3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Kc|J9)>>6)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a7)+1)) = uint8(X3)
	if a6 < 3 {
		goto gK
	}
	X4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Kc|Kb<<16)>>12)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a7)+2)) = uint8(X4)
	if a6 == 3 {
		goto gL
	}
	X5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Kb)>>2))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a7)+3)) = uint8(X5)
	Kf = 4
	a8 = a6 - Kf
	a9 = a7 + Kf
v:
	if a8 == 0 {
		goto f
	}
	Kg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	X6 = int32(*(*uint8)(unsafe.Add(a, uint32(Kg&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(X6)
	if a8 == 1 {
		goto gM
	}
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	X7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	Kj = X7 << 8
	X8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Kj|Kg)>>6)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a9)+1)) = uint8(X8)
	if a8 < 3 {
		goto gN
	}
	X9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Kj|Ki<<16)>>12)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a9)+2)) = uint8(X9)
	if a8 == 3 {
		goto gO
	}
	Ya = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ki)>>2))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(a9)+3)) = uint8(Ya)
	Km = 4
	ba = a8 - Km
	bb = a9 + Km
w:
	if ba == 0 {
		goto f
	}
	Kn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	Yb = int32(*(*uint8)(unsafe.Add(a, uint32(Kn&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(Yb)
	if ba == 1 {
		goto gP
	}
	Kp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	Yc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	Kq = Yc << 8
	Yd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Kq|Kn)>>6)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(bb)+1)) = uint8(Yd)
	if ba < 3 {
		goto gQ
	}
	Ye = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Kq|Kp<<16)>>12)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(bb)+2)) = uint8(Ye)
	if ba == 3 {
		goto gR
	}
	Yf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Kp)>>2))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(bb)+3)) = uint8(Yf)
	Kt = 4
	bc = ba - Kt
	bd = bb + Kt
x:
	if bc == 0 {
		goto f
	}
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	Yg = int32(*(*uint8)(unsafe.Add(a, uint32(Ku&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(Yg)
	if bc == 1 {
		goto gS
	}
	Kw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	Yh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	Kx = Yh << 8
	Yi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Kx|Ku)>>6)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(bd)+1)) = uint8(Yi)
	if bc < 3 {
		goto gT
	}
	Yj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Kx|Kw<<16)>>12)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(bd)+2)) = uint8(Yj)
	if bc == 3 {
		goto gU
	}
	Yk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Kw)>>2))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(bd)+3)) = uint8(Yk)
	KA = 4
	cF = bc - KA
	cG = bd + KA
y:
	if cF == 0 {
		goto f
	}
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	Yl = int32(*(*uint8)(unsafe.Add(a, uint32(KB&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(Yl)
	KC = 1
	if cF == KC {
		tZ = cF
		t0 = cG + KC
		goto aX
	}
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	Ym = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(KD<<8|KB)>>6)&63)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(cG)+1)) = uint8(Ym)
	if cF < 3 {
		goto gV
	}
	Yn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(KD)>>4))+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(cG)+2)) = uint8(Yn)
	tZ = cF - 2
	t0 = cG + 3
aX:
	if 1 < uint32(tZ) {
		goto gW
	}
f:
	*(*int32)(unsafe.Add(a, _consts[79])) = 68
	t1 = 0
gX:
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(d)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(d)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+212)) = 0
	Y = d + 180
	KE = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	k4 = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	e3 = KE + k4
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = e3
	KF = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	if uint32(e3) < uint32(KE) {
		goto gY
	}
	k5 = KF
gZ:
	t2 = d + 224
	KH = 56
	if uint32(k4) < uint32(KH) {
		goto g0
	}
	k6 = 120
g1:
	KI = k6 - k4
	if KI != 0 {
		goto g2
	}
g3:
	KJ = t2 + k6
	KK = 5
	KL = 65280
	KM = 11
	KN = 16711680
	*(*int32)(unsafe.Add(a, uint32(KJ)+4)) = int32(uint32(e3)>>21)&255 | (int32(uint32(e3)>>(uint(KK)%32))&KL | (e3<<(uint(KM)%32)&KN | e3<<27))
	KO = k5 << 3
	KP = 24
	*(*int32)(unsafe.Add(a, uint32(KJ))) = int32(uint32(k5)>>(uint(KK)%32))&KL | (k5<<(uint(KM)%32)&KN | (KO|int32(uint32(e3)>>29))<<(uint(KP)%32)) | int32(uint32(KO)>>(uint(KP)%32))
	G = 8
	Fn8060(m, t2, k6+G, Y)
	a = m.M
	t3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dc = 16
	dd = -16711936
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32((t3^base.I32_rotr(t3, dc))&dd)>>(uint(G)%32)) ^ base.I32_rotr(t3, G)
	t4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32((t4^base.I32_rotr(t4, dc))&dd)>>(uint(G)%32)) ^ base.I32_rotr(t4, G)
	t5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(uint32((t5^base.I32_rotr(t5, dc))&dd)>>(uint(G)%32)) ^ base.I32_rotr(t5, G)
	t6 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32((t6^base.I32_rotr(t6, dc))&dd)>>(uint(G)%32)) ^ base.I32_rotr(t6, G)
	t7 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = int32(uint32((t7^base.I32_rotr(t7, dc))&dd)>>(uint(G)%32)) ^ base.I32_rotr(t7, G)
	t8 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = int32(uint32((t8^base.I32_rotr(t8, dc))&dd)>>(uint(G)%32)) ^ base.I32_rotr(t8, G)
	t9 = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = int32(uint32((t9^base.I32_rotr(t9, dc))&dd)>>(uint(G)%32)) ^ base.I32_rotr(t9, G)
	ua = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = int32(uint32((ua^base.I32_rotr(ua, dc))&dd)>>(uint(G)%32)) ^ base.I32_rotr(ua, G)
	base.MemoryFill(m, x, int32(0), int32(32))
	if i != 0 {
		goto g4
	}
g5:
	if s != 0 {
		goto g6
	}
g7:
	base.MemoryFill(m, d+180, int32(0), int32(172))
	base.MemoryFill(m, d+8, int32(0), int32(172))
	if qh != 0 {
		goto g8
	}
g9:
	if qk != 0 {
		goto ha
	}
hb:
	KQ = 0
	if base.B2i32(qi == KQ)|EX == KQ {
		goto hc
	}
hd:
	if EY != 0 {
		goto aY
	}
	if ql == 0 {
		goto aY
	}
	Fn9443(m, ql)
	a = m.M
	Yq = m.ExcPending
	if Yq != 0 {
		goto a
	}
aY:
	if uint32(i) < 32769 {
		ub = t1
		goto aZ
	}
	Fn9443(m, ae)
	a = m.M
	Yr = m.ExcPending
	if Yr != 0 {
		goto a
	}
	ub = t1
aZ:
	m.G0 = d + 416
	if ub == 0 {
		goto he
	}
	ig = Fn28022(m, ad)
	a = m.M
	ih = Fn9490(m, ig&-8+24)
	a = m.M
	Yt = m.ExcPending
	if Yt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ih)+12)) = ig
	*(*int32)(unsafe.Add(a, uint32(ih)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ih))) = 94489280513
	KR = ih + 16
	if ig != 0 {
		goto hf
	}
hg:
	Yu = 0
	*(*uint8)(unsafe.Add(a, uint32(KR+ig))) = uint8(Yu)
	base.MemoryFill(m, ad, int32(0), int32(123))
	Fn9443(m, ad)
	a = m.M
	Yv = m.ExcPending
	if Yv != 0 {
		goto a
	}
	A = ih
	goto c
dK:
	Uy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Uy != 36 {
		A = k
		goto c
	}
	cV = Fn9473(m)
	a = m.M
	Uz = m.ExcPending
	if Uz != 0 {
		goto a
	}
	UA = m.G0
	c = UA - 832
	m.G0 = c
	yD = 5000
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if yE != 36 {
		goto hh
	}
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if yF != 54 {
		goto hi
	}
	UB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	nh = 36 - UB
a0:
	if nh != 0 {
		goto hj
	}
	yG = 3
hk:
	hg = l1 + yG
	yH = 23090388
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	if yI == 0 {
		goto hl
	}
	ni = hg + 1
	fF = yH
	nj = 6
	hh = yI
hm:
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if hh != yJ {
		iO = fF
		iP = hh
		goto z
	}
	if yJ == 0 {
		iO = fF
		iP = hh
		goto z
	}
	if nj == 0 {
		iO = fF
		iP = hh
		goto z
	}
	nk = 1
	yK = fF + nk
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(ni))))
	if yL != 0 {
		ni = ni + nk
		fF = yK
		nj = nj - nk
		hh = yL
		goto hm
	}
	iO = yK
	iP = 0
z:
	yM = iO
	yN = iP
hn:
	UC = int32(*(*uint8)(unsafe.Add(a, uint32(yM))))
	if yN-UC != 0 {
		goto ho
	}
	yO = Fn28006(m, hg+7, c+360, 10)
	a = m.M
	UD = m.ExcPending
	if UD != 0 {
		goto a
	}
	yP = *(*int32)(unsafe.Add(a, uint32(c)+360))
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(yP))))
	if yQ == 36 {
		goto hp
	}
	yR = hg
	yS = yD
hq:
	cg = yR
	iQ = yS
	yT = base.B2i32(yQ == 36)
hr:
	UE = 9274008
	UF = m.G0
	cW = UF - 32
	m.G0 = cW
	nl = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if nl != 0 {
		goto hs
	}
ht:
	UH = Fn28014(m, cg, base.I32_extend8_s(nl))
	a = m.M
	iR = UH
A:
	m.G0 = cW + 32
	yZ = iR - cg
	h = Fn28022(m, l0)
	a = m.M
	if l0&7 != 0 {
		goto hu
	}
	L = l0
	nu = c
	nv = k
	nw = k
	y3 = k
hv:
	if uint32(yZ) < 16 {
		goto hw
	}
	r = 16
hx:
	y4 = cg & 7
	if y4 != 0 {
		goto hy
	}
	nx = nu
	ny = k
	ab = cg
	nz = k
hz:
	l5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = l5
	bg = c + 360
	vD = *(*int64)(unsafe.Add(a, uint32(bg)+80))
	if vD != l5 {
		goto hA
	}
	du = L
	dv = h
hB:
	if 128 <= uint32(dv) {
		goto hC
	}
	zb = du
	nD = dv
hD:
	if nD == 0 {
		goto hE
	}
	nE = zb
	hj = nD
a1:
	nF = c + 448
	zc = *(*int32)(unsafe.Add(a, uint32(bg)+80))
	if hj != 0 {
		goto hF
	}
hG:
	nG = hj + zc
	if uint32(nG) < 128 {
		nH = nG
		goto a2
	}
	zd = 128
	Fn8063(m, nF, zd, bg)
	a = m.M
	iV = nG - zd
	if iV == 0 {
		nH = iV
		goto a2
	}
	base.MemoryCopy(m, nF, c+576, iV)
	nH = iV
a2:
	*(*int64)(unsafe.Add(a, uint32(bg)+80)) = base.I64_extend_i32_u(nH)
hE:
	bh = c + 360
	vF = *(*int64)(unsafe.Add(a, uint32(bh)+80))
	if vF != 0 {
		goto hH
	}
	dx = ab
	dy = r
hI:
	if 128 <= uint32(dy) {
		goto hJ
	}
	zk = dx
	nL = dy
hK:
	if nL == 0 {
		goto hL
	}
	nM = zk
	hl = nL
a3:
	nN = c + 448
	zl = *(*int32)(unsafe.Add(a, uint32(bh)+80))
	if hl != 0 {
		goto hM
	}
hN:
	nO = hl + zl
	if uint32(nO) < 128 {
		nP = nO
		goto a4
	}
	zm = 128
	Fn8063(m, nN, zm, bh)
	a = m.M
	iX = nO - zm
	if iX == 0 {
		nP = iX
		goto a4
	}
	base.MemoryCopy(m, nN, c+576, iX)
	nP = iX
a4:
	*(*int64)(unsafe.Add(a, uint32(bh)+80)) = base.I64_extend_i32_u(nP)
hL:
	l6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = l6
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = l6
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = l6
	bi = c + 16
	vH = *(*int64)(unsafe.Add(a, uint32(bi)+80))
	if vH != l6 {
		goto hO
	}
	dA = L
	dB = h
hP:
	if 128 <= uint32(dB) {
		goto hQ
	}
	zt = dA
	nT = dB
hR:
	if nT == 0 {
		goto hS
	}
	nU = zt
	hn = nT
a5:
	nV = c + 104
	zu = *(*int32)(unsafe.Add(a, uint32(bi)+80))
	if hn != 0 {
		goto hT
	}
hU:
	nW = hn + zu
	if uint32(nW) < 128 {
		nX = nW
		goto a6
	}
	zv = 128
	Fn8063(m, nV, zv, bi)
	a = m.M
	iZ = nW - zv
	if iZ == 0 {
		nX = iZ
		goto a6
	}
	base.MemoryCopy(m, nV, c+232, iZ)
	nX = iZ
a6:
	*(*int64)(unsafe.Add(a, uint32(bi)+80)) = base.I64_extend_i32_u(nX)
hS:
	bj = c + 16
	vJ = *(*int64)(unsafe.Add(a, uint32(bj)+80))
	if vJ != 0 {
		goto hV
	}
	dD = ab
	dE = r
hW:
	if 128 <= uint32(dE) {
		goto hX
	}
	zC = dD
	n1 = dE
hY:
	if n1 == 0 {
		goto hZ
	}
	n2 = zC
	hp = n1
a7:
	n3 = c + 104
	zD = *(*int32)(unsafe.Add(a, uint32(bj)+80))
	if hp != 0 {
		goto h0
	}
h1:
	n4 = hp + zD
	if uint32(n4) < 128 {
		n5 = n4
		goto a8
	}
	zE = 128
	Fn8063(m, n3, zE, bj)
	a = m.M
	i1 = n4 - zE
	if i1 == 0 {
		n5 = i1
		goto a8
	}
	base.MemoryCopy(m, n3, c+232, i1)
	n5 = i1
a8:
	*(*int64)(unsafe.Add(a, uint32(bj)+80)) = base.I64_extend_i32_u(n5)
hZ:
	bk = c + 16
	vL = *(*int64)(unsafe.Add(a, uint32(bk)+80))
	if vL != 0 {
		goto h2
	}
	dG = L
	dH = h
h3:
	if 128 <= uint32(dH) {
		goto h4
	}
	zL = dG
	n9 = dH
h5:
	if n9 == 0 {
		goto h6
	}
	oa = zL
	hr = n9
a9:
	ob = c + 104
	zM = *(*int32)(unsafe.Add(a, uint32(bk)+80))
	if hr != 0 {
		goto h7
	}
h8:
	oc = hr + zM
	if uint32(oc) < 128 {
		od = oc
		goto ba
	}
	zN = 128
	Fn8063(m, ob, zN, bk)
	a = m.M
	i3 = oc - zN
	if i3 == 0 {
		od = i3
		goto ba
	}
	base.MemoryCopy(m, ob, c+232, i3)
	od = i3
ba:
	*(*int64)(unsafe.Add(a, uint32(bk)+80)) = base.I64_extend_i32_u(od)
h6:
	ch = c + 80
	e = Fn8062(m, c+16, c+768)
	a = m.M
	if 65 <= uint32(h) {
		goto h9
	}
	bn = c + 360
	vR = *(*int64)(unsafe.Add(a, uint32(bn)+80))
	if vR != 0 {
		goto ia
	}
	dP = e
	dQ = h
ib:
	if 128 <= uint32(dQ) {
		goto ic
	}
	Ad = dP
	ox = dQ
id:
	if ox == 0 {
		goto ie
	}
	oy = Ad
	hx = ox
bb:
	oz = c + 448
	Ae = *(*int32)(unsafe.Add(a, uint32(bn)+80))
	if hx != 0 {
		goto ig
	}
ih:
	oA = hx + Ae
	if uint32(oA) < 128 {
		oB = oA
		goto bc
	}
	Af = 128
	Fn8063(m, oz, Af, bn)
	a = m.M
	ja = oA - Af
	if ja == 0 {
		oB = ja
		goto bc
	}
	base.MemoryCopy(m, oz, c+576, ja)
	oB = ja
bc:
	*(*int64)(unsafe.Add(a, uint32(bn)+80)) = base.I64_extend_i32_u(oB)
ie:
	if h == 0 {
		goto ii
	}
ij:
	oC = h
ik:
	if oC&1 != 0 {
		goto il
	}
	bp = c + 360
	vV = *(*int64)(unsafe.Add(a, uint32(bp)+80))
	if vV != 0 {
		goto im
	}
	dV = L
	dW = h
in:
	if 128 <= uint32(dW) {
		goto io
	}
	Av = dV
	oO = dW
ip:
	if oO == 0 {
		goto bd
	}
	oP = Av
	hB = oO
be:
	oQ = c + 448
	Aw = *(*int32)(unsafe.Add(a, uint32(bp)+80))
	if hB != 0 {
		goto iq
	}
ir:
	oR = hB + Aw
	if uint32(oR) < 128 {
		oS = oR
		goto bf
	}
	Ax = 128
	Fn8063(m, oQ, Ax, bp)
	a = m.M
	jf = oR - Ax
	if jf == 0 {
		oS = jf
		goto bf
	}
	base.MemoryCopy(m, oQ, c+576, jf)
	oS = jf
bf:
	*(*int64)(unsafe.Add(a, uint32(bp)+80)) = base.I64_extend_i32_u(oS)
bd:
	Ay = int32(uint32(oC) >> 1)
	if Ay != 0 {
		oC = Ay
		goto ik
	}
	UN = Fn8062(m, c+360, e)
	a = m.M
	vX = 0
	*(*int64)(unsafe.Add(a, uint32(ch))) = vX
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = vX
	*(*int64)(unsafe.Add(a, uint32(ch)+16)) = vX
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 7640891576956012808
	Az = h
is:
	bq = c + 16
	vY = *(*int64)(unsafe.Add(a, uint32(bq)+80))
	if vY != 0 {
		goto it
	}
	dY = L
	dZ = h
iu:
	if 128 <= uint32(dZ) {
		goto iv
	}
	AG = dY
	oW = dZ
iw:
	if oW == 0 {
		goto ix
	}
	oX = AG
	hD = oW
bg:
	oY = c + 104
	AH = *(*int32)(unsafe.Add(a, uint32(bq)+80))
	if hD != 0 {
		goto iy
	}
iz:
	oZ = hD + AH
	if uint32(oZ) < 128 {
		o0 = oZ
		goto bh
	}
	AI = 128
	Fn8063(m, oY, AI, bq)
	a = m.M
	jh = oZ - AI
	if jh == 0 {
		o0 = jh
		goto bh
	}
	base.MemoryCopy(m, oY, c+232, jh)
	o0 = jh
bh:
	*(*int64)(unsafe.Add(a, uint32(bq)+80)) = base.I64_extend_i32_u(o0)
ix:
	AJ = Az - 1
	if AJ != 0 {
		Az = AJ
		goto is
	}
iA:
	br = Fn8062(m, c+16, c+704)
	a = m.M
	if 32769 <= uint32(h) {
		goto iB
	}
	fH = nx - (h+15)&-16
	m.G0 = fH
	if uint32(h) < 64 {
		AO = fH
		AP = fH
		o3 = h
		ac = fH
		goto iC
	}
	AK = fH
	o1 = fH
iD:
	bs = o1
	AL = h
iE:
	ad7 = *(*int64)(unsafe.Add(a, uint32(br)+56))
	*(*int64)(unsafe.Add(a, uint32(bs)+56)) = ad7
	ad8 = *(*int64)(unsafe.Add(a, uint32(br)+48))
	*(*int64)(unsafe.Add(a, uint32(bs)+48)) = ad8
	ad9 = *(*int64)(unsafe.Add(a, uint32(br)+40))
	*(*int64)(unsafe.Add(a, uint32(bs)+40)) = ad9
	aea = *(*int64)(unsafe.Add(a, uint32(br)+32))
	*(*int64)(unsafe.Add(a, uint32(bs)+32)) = aea
	aeb = *(*int64)(unsafe.Add(a, uint32(br)+24))
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = aeb
	aec = *(*int64)(unsafe.Add(a, uint32(br)+16))
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = aec
	aed = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = aed
	aee = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = aee
	AM = -64
	AN = bs - AM
	o2 = AL + AM
	if 63 < uint32(o2) {
		bs = AN
		AL = o2
		goto iE
	}
	AO = AN
	AP = AK
	o3 = o2
	ac = o1
iC:
	if o3 != 0 {
		goto iF
	}
iG:
	fI = c + 424
	v1 = 0
	*(*int64)(unsafe.Add(a, uint32(ch))) = v1
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = v1
	*(*int64)(unsafe.Add(a, uint32(ch)+16)) = v1
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 7640891576956012808
	AQ = 0
iH:
	bt = c + 16
	v2 = *(*int64)(unsafe.Add(a, uint32(bt)+80))
	if v2 != 0 {
		goto iI
	}
	d1 = ab
	d2 = r
iJ:
	if 128 <= uint32(d2) {
		goto iK
	}
	AX = d1
	o7 = d2
iL:
	if o7 == 0 {
		goto iM
	}
	o8 = AX
	hF = o7
bi:
	o9 = c + 104
	AY = *(*int32)(unsafe.Add(a, uint32(bt)+80))
	if hF != 0 {
		goto iN
	}
iO:
	pa = hF + AY
	if uint32(pa) < 128 {
		pb = pa
		goto bj
	}
	AZ = 128
	Fn8063(m, o9, AZ, bt)
	a = m.M
	jj = pa - AZ
	if jj == 0 {
		pb = jj
		goto bj
	}
	base.MemoryCopy(m, o9, c+232, jj)
	pb = jj
bj:
	*(*int64)(unsafe.Add(a, uint32(bt)+80)) = base.I64_extend_i32_u(pb)
iM:
	A0 = AQ + 1
	UR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(A0) < uint32(UR+16) {
		AQ = A0
		goto iH
	}
	A1 = Fn8062(m, c+16, br)
	a = m.M
	fJ = AP - (r+15)&-16
	m.G0 = fJ
	if r != 0 {
		goto iP
	}
iQ:
	if iQ != 0 {
		goto iR
	}
iS:
	BX = 23090384
	pY = 123
	BY = Fn28022(m, BX)
	a = m.M
	UV = Fn28026(m, cV, BX, pY)
	a = m.M
	if uint32(BY) < uint32(pY) {
		goto iT
	}
	BZ = pY
iU:
	pZ = UV + BZ
	if yT != 0 {
		goto iV
	}
	jy = 120
	B2 = pZ
iW:
	B3 = 0
	if B3 < jy {
		goto iX
	}
	p0 = B3
iY:
	if uint32(p0) < uint32(r) {
		goto iZ
	}
	hS = r
i0:
	B4 = Fn28022(m, ab)
	a = m.M
	UX = Fn28026(m, B2, ab, hS)
	a = m.M
	if uint32(B4) < uint32(hS) {
		goto i1
	}
	B5 = hS
i2:
	ci = UX + B5
	cX = jy - hS
	if cX <= 0 {
		goto b
	}
	UY = 36
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(UY)
	B6 = cX - 1
	if B6 == 0 {
		goto b
	}
	UZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	U0 = int32(*(*uint8)(unsafe.Add(a, uint32(B7&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ci)+1)) = uint8(U0)
	if B6 == 1 {
		goto i3
	}
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Ca = UZ << 8
	U1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ca|B7)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ci)+2)) = uint8(U1)
	if cX < 4 {
		goto i4
	}
	U2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ca|B9<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ci)+3)) = uint8(U2)
	if cX == 4 {
		goto i5
	}
	U3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B9)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ci)+4)) = uint8(U3)
	Cd = 5
	ai = cX - Cd
	aj = ci + Cd
B:
	if ai == 0 {
		goto b
	}
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	U4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	Cf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	U5 = int32(*(*uint8)(unsafe.Add(a, uint32(Cf&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(U5)
	if ai == 1 {
		goto i6
	}
	Ch = U4 << 8
	U6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ch|Cf)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aj)+1)) = uint8(U6)
	if ai < 3 {
		goto i7
	}
	U7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ch|Ce<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aj)+2)) = uint8(U7)
	if ai == 3 {
		goto i8
	}
	U8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ce)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aj)+3)) = uint8(U8)
	Ck = 4
	ak = ai - Ck
	al = aj + Ck
C:
	if ak == 0 {
		goto b
	}
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	U9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+23)))
	Va = int32(*(*uint8)(unsafe.Add(a, uint32(Cm&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(Va)
	if ak == 1 {
		goto i9
	}
	Co = U9 << 8
	Vb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Co|Cm)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(al)+1)) = uint8(Vb)
	if ak < 3 {
		goto ja
	}
	Vc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Co|Cl<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(al)+2)) = uint8(Vc)
	if ak == 3 {
		goto jb
	}
	Vd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Cl)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(al)+3)) = uint8(Vd)
	Cr = 4
	am = ak - Cr
	an = al + Cr
D:
	if am == 0 {
		goto b
	}
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	Ve = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+45)))
	Vf = int32(*(*uint8)(unsafe.Add(a, uint32(Ct&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(Vf)
	if am == 1 {
		goto jc
	}
	Cv = Ve << 8
	Vg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Cv|Ct)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(an)+1)) = uint8(Vg)
	if am < 3 {
		goto jd
	}
	Vh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Cv|Cs<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(an)+2)) = uint8(Vh)
	if am == 3 {
		goto je
	}
	Vi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Cs)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(an)+3)) = uint8(Vi)
	Cy = 4
	ao = am - Cy
	ap = an + Cy
E:
	if ao == 0 {
		goto b
	}
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	Vj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+46)))
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	Vk = int32(*(*uint8)(unsafe.Add(a, uint32(CA&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(Vk)
	if ao == 1 {
		goto jf
	}
	CC = Vj << 8
	Vl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(CC|CA)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ap)+1)) = uint8(Vl)
	if ao < 3 {
		goto jg
	}
	Vm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(CC|Cz<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ap)+2)) = uint8(Vm)
	if ao == 3 {
		goto jh
	}
	Vn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Cz)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ap)+3)) = uint8(Vn)
	CF = 4
	aq = ao - CF
	ar = ap + CF
F:
	if aq == 0 {
		goto b
	}
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+47)))
	Vo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	Vp = int32(*(*uint8)(unsafe.Add(a, uint32(CH&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(Vp)
	if aq == 1 {
		goto ji
	}
	CJ = Vo << 8
	Vq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(CJ|CH)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(Vq)
	if aq < 3 {
		goto jj
	}
	Vr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(CJ|CG<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(Vr)
	if aq == 3 {
		goto jk
	}
	Vs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(CG)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+3)) = uint8(Vs)
	CM = 4
	as = aq - CM
	at = ar + CM
G:
	if as == 0 {
		goto b
	}
	CN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	Vt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	Vu = int32(*(*uint8)(unsafe.Add(a, uint32(CO&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(Vu)
	if as == 1 {
		goto jl
	}
	CQ = Vt << 8
	Vv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(CQ|CO)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(Vv)
	if as < 3 {
		goto jm
	}
	Vw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(CQ|CN<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(at)+2)) = uint8(Vw)
	if as == 3 {
		goto jn
	}
	Vx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(CN)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(at)+3)) = uint8(Vx)
	CT = 4
	au = as - CT
	av = at + CT
H:
	if au == 0 {
		goto b
	}
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	Vy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	Vz = int32(*(*uint8)(unsafe.Add(a, uint32(CV&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(Vz)
	if au == 1 {
		goto jo
	}
	CX = Vy << 8
	VA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(CX|CV)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(av)+1)) = uint8(VA)
	if au < 3 {
		goto jp
	}
	VB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(CX|CU<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(av)+2)) = uint8(VB)
	if au == 3 {
		goto jq
	}
	VC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(CU)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(av)+3)) = uint8(VC)
	C0 = 4
	aw = au - C0
	ax = av + C0
I:
	if aw == 0 {
		goto b
	}
	C1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	VD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	VE = int32(*(*uint8)(unsafe.Add(a, uint32(C2&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(VE)
	if aw == 1 {
		goto jr
	}
	C4 = VD << 8
	VF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C4|C2)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ax)+1)) = uint8(VF)
	if aw < 3 {
		goto js
	}
	VG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C4|C1<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ax)+2)) = uint8(VG)
	if aw == 3 {
		goto jt
	}
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C1)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(ax)+3)) = uint8(VH)
	C7 = 4
	ay = aw - C7
	az = ax + C7
J:
	if ay == 0 {
		goto b
	}
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+51)))
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(C9&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(VJ)
	if ay == 1 {
		goto ju
	}
	Db = VI << 8
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Db|C9)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(az)+1)) = uint8(VK)
	if ay < 3 {
		goto jv
	}
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Db|C8<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(az)+2)) = uint8(VL)
	if ay == 3 {
		goto jw
	}
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C8)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(az)+3)) = uint8(VM)
	De = 4
	aA = ay - De
	aB = az + De
K:
	if aA == 0 {
		goto b
	}
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(e)+31)))
	VN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(Dg&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(VO)
	if aA == 1 {
		goto jx
	}
	Di = VN << 8
	VP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Di|Dg)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aB)+1)) = uint8(VP)
	if aA < 3 {
		goto jy
	}
	VQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Di|Df<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aB)+2)) = uint8(VQ)
	if aA == 3 {
		goto jz
	}
	VR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Df)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aB)+3)) = uint8(VR)
	Dl = 4
	aC = aA - Dl
	aD = aB + Dl
L:
	if aC == 0 {
		goto b
	}
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+53)))
	VS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	VT = int32(*(*uint8)(unsafe.Add(a, uint32(Dn&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(VT)
	if aC == 1 {
		goto jA
	}
	Dp = VS << 8
	VU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Dp|Dn)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aD)+1)) = uint8(VU)
	if aC < 3 {
		goto jB
	}
	VV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Dp|Dm<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aD)+2)) = uint8(VV)
	if aC == 3 {
		goto jC
	}
	VW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Dm)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aD)+3)) = uint8(VW)
	Ds = 4
	aE = aC - Ds
	aF = aD + Ds
M:
	if aE == 0 {
		goto b
	}
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	VX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	VY = int32(*(*uint8)(unsafe.Add(a, uint32(Du&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(VY)
	if aE == 1 {
		goto jD
	}
	Dw = VX << 8
	VZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Dw|Du)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aF)+1)) = uint8(VZ)
	if aE < 3 {
		goto jE
	}
	V0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Dw|Dt<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aF)+2)) = uint8(V0)
	if aE == 3 {
		goto jF
	}
	V1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Dt)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aF)+3)) = uint8(V1)
	Dz = 4
	aG = aE - Dz
	aH = aF + Dz
N:
	if aG == 0 {
		goto b
	}
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+34)))
	V2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	DB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	V3 = int32(*(*uint8)(unsafe.Add(a, uint32(DB&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(V3)
	if aG == 1 {
		goto jG
	}
	DD = V2 << 8
	V4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DD|DB)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aH)+1)) = uint8(V4)
	if aG < 3 {
		goto jH
	}
	V5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DD|DA<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aH)+2)) = uint8(V5)
	if aG == 3 {
		goto jI
	}
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DA)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aH)+3)) = uint8(V6)
	DG = 4
	aI = aG - DG
	aJ = aH + DG
O:
	if aI == 0 {
		goto b
	}
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	V7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	V8 = int32(*(*uint8)(unsafe.Add(a, uint32(DI&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(V8)
	if aI == 1 {
		goto jJ
	}
	DK = V7 << 8
	V9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DK|DI)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+1)) = uint8(V9)
	if aI < 3 {
		goto jK
	}
	Wa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DK|DH<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(Wa)
	if aI == 3 {
		goto jL
	}
	Wb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DH)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+3)) = uint8(Wb)
	DN = 4
	aK = aI - DN
	aL = aJ + DN
P:
	if aK == 0 {
		goto b
	}
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	Wc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+57)))
	Wd = int32(*(*uint8)(unsafe.Add(a, uint32(DP&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(Wd)
	if aK == 1 {
		goto jM
	}
	DR = Wc << 8
	We = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DR|DP)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aL)+1)) = uint8(We)
	if aK < 3 {
		goto jN
	}
	Wf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DR|DO<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aL)+2)) = uint8(Wf)
	if aK == 3 {
		goto jO
	}
	Wg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DO)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aL)+3)) = uint8(Wg)
	DU = 4
	aM = aK - DU
	aN = aL + DU
Q:
	if aM == 0 {
		goto b
	}
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+37)))
	Wh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+58)))
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	Wi = int32(*(*uint8)(unsafe.Add(a, uint32(DW&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(Wi)
	if aM == 1 {
		goto jP
	}
	DY = Wh << 8
	Wj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DY|DW)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aN)+1)) = uint8(Wj)
	if aM < 3 {
		goto jQ
	}
	Wk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DY|DV<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aN)+2)) = uint8(Wk)
	if aM == 3 {
		goto jR
	}
	Wl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(DV)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aN)+3)) = uint8(Wl)
	D1 = 4
	aO = aM - D1
	aP = aN + D1
R:
	if aO == 0 {
		goto b
	}
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+59)))
	Wm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	Wn = int32(*(*uint8)(unsafe.Add(a, uint32(D3&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(Wn)
	if aO == 1 {
		goto jS
	}
	D5 = Wm << 8
	Wo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D5|D3)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aP)+1)) = uint8(Wo)
	if aO < 3 {
		goto jT
	}
	Wp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D5|D2<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aP)+2)) = uint8(Wp)
	if aO == 3 {
		goto jU
	}
	Wq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D2)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aP)+3)) = uint8(Wq)
	D8 = 4
	aQ = aO - D8
	aR = aP + D8
S:
	if aQ == 0 {
		goto b
	}
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	Wr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+39)))
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	Ws = int32(*(*uint8)(unsafe.Add(a, uint32(Ea&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(Ws)
	if aQ == 1 {
		goto jV
	}
	Ec = Wr << 8
	Wt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ec|Ea)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aR)+1)) = uint8(Wt)
	if aQ < 3 {
		goto jW
	}
	Wu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ec|D9<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aR)+2)) = uint8(Wu)
	if aQ == 3 {
		goto jX
	}
	Wv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D9)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aR)+3)) = uint8(Wv)
	Ef = 4
	aS = aQ - Ef
	aT = aR + Ef
T:
	if aS == 0 {
		goto b
	}
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	Ww = int32(*(*uint8)(unsafe.Add(a, uint32(e)+61)))
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	Wx = int32(*(*uint8)(unsafe.Add(a, uint32(Eh&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(Wx)
	if aS == 1 {
		goto jY
	}
	Ej = Ww << 8
	Wy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ej|Eh)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aT)+1)) = uint8(Wy)
	if aS < 3 {
		goto jZ
	}
	Wz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ej|Eg<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aT)+2)) = uint8(Wz)
	if aS == 3 {
		goto j0
	}
	WA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Eg)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aT)+3)) = uint8(WA)
	Em = 4
	aU = aS - Em
	aV = aT + Em
U:
	if aU == 0 {
		goto b
	}
	En = int32(*(*uint8)(unsafe.Add(a, uint32(e)+62)))
	WB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	WC = int32(*(*uint8)(unsafe.Add(a, uint32(Eo&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(WC)
	if aU == 1 {
		goto j1
	}
	Eq = WB << 8
	WD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Eq|Eo)>>6)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aV)+1)) = uint8(WD)
	if aU < 3 {
		goto j2
	}
	WE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Eq|En<<16)>>12)&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aV)+2)) = uint8(WE)
	if aU == 3 {
		goto j3
	}
	WF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(En)>>2))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(aV)+3)) = uint8(WF)
	Et = 4
	fK = aU - Et
	fL = aV + Et
V:
	if fK == 0 {
		goto b
	}
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+63)))
	WG = int32(*(*uint8)(unsafe.Add(a, uint32(Eu&63)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(WG)
	if fK == 1 {
		goto b
	}
	WH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Eu)>>6))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(fL)+1)) = uint8(WH)
	if 2 < fK {
		goto j4
	}
b:
	*(*int32)(unsafe.Add(a, _consts[79])) = 68
	p1 = 0
j5:
	wh = 0
	*(*int64)(unsafe.Add(a, uint32(fI))) = wh
	*(*int64)(unsafe.Add(a, uint32(fI)+8)) = wh
	*(*int64)(unsafe.Add(a, uint32(fI)+16)) = wh
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = 7640891576956012808
	WJ = Fn8062(m, c+360, e)
	a = m.M
	base.MemoryFill(m, A1, int32(0), int32(64))
	if h != 0 {
		goto j6
	}
j7:
	if r != 0 {
		goto j8
	}
j9:
	base.MemoryFill(m, c+360, int32(0), int32(344))
	base.MemoryFill(m, c+16, int32(0), int32(344))
	if nv != 0 {
		goto ka
	}
kb:
	if ny != 0 {
		goto kc
	}
kd:
	Ev = 0
	if base.B2i32(nw == Ev)|y3 == Ev {
		goto ke
	}
kf:
	if y4 != 0 {
		goto bk
	}
	if nz == 0 {
		goto bk
	}
	Fn9443(m, nz)
	a = m.M
	WL = m.ExcPending
	if WL != 0 {
		goto a
	}
bk:
	if uint32(h) < 32769 {
		p2 = p1
		goto bl
	}
	Fn9443(m, ac)
	a = m.M
	WM = m.ExcPending
	if WM != 0 {
		goto a
	}
	p2 = p1
bl:
	m.G0 = c + 832
	if p2 == 0 {
		goto kg
	}
	hT = Fn28022(m, cV)
	a = m.M
	hU = Fn9490(m, hT&-8+24)
	a = m.M
	WO = m.ExcPending
	if WO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hU)+12)) = hT
	*(*int32)(unsafe.Add(a, uint32(hU)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(hU))) = 94489280513
	Ew = hU + 16
	if hT != 0 {
		goto kh
	}
ki:
	WP = 0
	*(*uint8)(unsafe.Add(a, uint32(Ew+hT))) = uint8(WP)
	base.MemoryFill(m, cV, int32(0), int32(123))
	Fn9443(m, cV)
	a = m.M
	WQ = m.ExcPending
	if WQ != 0 {
		goto a
	}
	A = hU
	goto c
dI:
	RX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if RX != 36 {
		A = k
		goto c
	}
	RY = m.G0
	b = RY - 320
	m.G0 = b
	l = Fn28022(m, l0)
	a = m.M
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if wi == 36 {
		goto kj
	}
	wj = k
	l9 = wi
kk:
	w = l1 + wj
	if l9 == 0 {
		o = w
		g = k
		goto d
	}
	if l9 == 36 {
		o = w
		g = k
		goto d
	}
	wk = 1
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if wl == 0 {
		o = w
		g = wk
		goto d
	}
	if wl == 36 {
		o = w
		g = wk
		goto d
	}
	wm = 2
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if wn == 0 {
		o = w
		g = wm
		goto d
	}
	if wn == 36 {
		o = w
		g = wm
		goto d
	}
	wo = 3
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	if wp == 0 {
		o = w
		g = wo
		goto d
	}
	if wp == 36 {
		o = w
		g = wo
		goto d
	}
	wq = 4
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if wr == 0 {
		o = w
		g = wq
		goto d
	}
	if wr == 36 {
		o = w
		g = wq
		goto d
	}
	ws = 5
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if wt == 0 {
		o = w
		g = ws
		goto d
	}
	if wt == 36 {
		o = w
		g = ws
		goto d
	}
	wu = 6
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	if wv == 0 {
		o = w
		g = wu
		goto d
	}
	if wv == 36 {
		o = w
		g = wu
		goto d
	}
	ww = 7
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+7)))
	if wx == 0 {
		o = w
		g = ww
		goto d
	}
	if wx == 36 {
		o = w
		g = ww
		goto d
	}
	o = w
	g = 8
d:
	ma = b + 152
	*(*int64)(unsafe.Add(a, uint32(ma)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(ma)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(ma))) = 0
	fu = b + 152
	mb = *(*int32)(unsafe.Add(a, uint32(fu)))
	wy = (mb + l) & 536870911
	*(*int32)(unsafe.Add(a, uint32(fu))) = wy
	R2 = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = R2 + base.B2i32(uint32(wy) < uint32(mb)) + int32(uint32(l)>>29)
	mc = mb & 63
	if mc != 0 {
		goto kl
	}
	md = l0
	gr = l
km:
	if uint32(gr) < 64 {
		goto kn
	}
	R4 = Fn7730(m, fu, md, gr&-64)
	a = m.M
	wB = R4
	me = gr & 63
ko:
	if me == 0 {
		goto W
	}
	base.MemoryCopy(m, b+176, wB, me)
W:
	fv = b + 152
	iw = 9273922
	gs = 3
	mf = *(*int32)(unsafe.Add(a, uint32(fv)))
	wC = (mf + gs) & 536870911
	*(*int32)(unsafe.Add(a, uint32(fv))) = wC
	R5 = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = R5 + base.B2i32(uint32(wC) < uint32(mf)) + 0
	mg = mf & 63
	if mg != 0 {
		goto kp
	}
	mh = iw
	gu = gs
kq:
	if uint32(gu) < 64 {
		goto kr
	}
	R7 = Fn7730(m, fv, mh, gu&-64)
	a = m.M
	wF = R7
	mi = gu & 63
ks:
	if mi == 0 {
		goto bm
	}
	base.MemoryCopy(m, b+176, wF, mi)
bm:
	fw = b + 152
	mj = *(*int32)(unsafe.Add(a, uint32(fw)))
	wG = (mj + g) & 536870911
	*(*int32)(unsafe.Add(a, uint32(fw))) = wG
	R8 = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = R8 + base.B2i32(uint32(wG) < uint32(mj)) + int32(uint32(g)>>29)
	mk = mj & 63
	if mk != 0 {
		goto kt
	}
	ml = o
	gw = g
ku:
	if uint32(gw) < 64 {
		goto kv
	}
	Sa = Fn7730(m, fw, ml, gw&-64)
	a = m.M
	wJ = Sa
	mm = gw & 63
kw:
	if mm == 0 {
		goto X
	}
	base.MemoryCopy(m, b+176, wJ, mm)
X:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	mn = *(*int32)(unsafe.Add(a, uint32(b)))
	wK = (mn + l) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = wK
	Sb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Sb + base.B2i32(uint32(wK) < uint32(mn)) + int32(uint32(l)>>29)
	mo = mn & 63
	if mo != 0 {
		goto kx
	}
	mp = l0
	gy = l
ky:
	if uint32(gy) < 64 {
		goto kz
	}
	Sd = Fn7730(m, b, mp, gy&-64)
	a = m.M
	wN = Sd
	mq = gy & 63
kA:
	if mq == 0 {
		goto Y
	}
	base.MemoryCopy(m, b+24, wN, mq)
Y:
	mr = *(*int32)(unsafe.Add(a, uint32(b)))
	wO = (mr + g) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = wO
	Se = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Se + base.B2i32(uint32(wO) < uint32(mr)) + int32(uint32(g)>>29)
	ms = mr & 63
	if ms != 0 {
		goto kB
	}
	mt = o
	gA = g
kC:
	if uint32(gA) < 64 {
		goto kD
	}
	Sg = Fn7730(m, b, mt, gA&-64)
	a = m.M
	wR = Sg
	mu = gA & 63
kE:
	if mu == 0 {
		goto Z
	}
	base.MemoryCopy(m, b+24, wR, mu)
Z:
	mv = *(*int32)(unsafe.Add(a, uint32(b)))
	wS = (mv + l) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = wS
	Sh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Sh + base.B2i32(uint32(wS) < uint32(mv)) + int32(uint32(l)>>29)
	mw = mv & 63
	if mw != 0 {
		goto kF
	}
	mx = l0
	gC = l
kG:
	if uint32(gC) < 64 {
		goto kH
	}
	Sj = Fn7730(m, b, mx, gC&-64)
	a = m.M
	wV = Sj
	my = gC & 63
kI:
	if my == 0 {
		goto aa
	}
	base.MemoryCopy(m, b+24, wV, my)
aa:
	H = b + 304
	gD = b + 24
	wW = *(*int32)(unsafe.Add(a, uint32(b)))
	wX = 63
	mz = wW & wX
	Sk = 128
	*(*uint8)(unsafe.Add(a, uint32(gD+mz))) = uint8(Sk)
	wY = mz + 1
	ix = mz ^ wX
	if 7 < uint32(ix) {
		goto kJ
	}
	if ix != 0 {
		goto kK
	}
kL:
	wZ = 64
	Sl = Fn7730(m, b, gD, wZ)
	a = m.M
	Sm = *(*int32)(unsafe.Add(a, uint32(b)))
	w0 = wZ
	w1 = Sm
	w2 = 0
kM:
	w3 = w0 - 8
	if w3 != 0 {
		goto kN
	}
kO:
	w4 = w1 << 3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w4
	*(*int32)(unsafe.Add(a, uint32(b))) = w4
	Sn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Sn
	So = Fn7730(m, b, gD, 64)
	a = m.M
	Sp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(Sp)
	Sq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iy = 8
	Sr = int32(uint32(Sq) >> (uint(iy) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(Sr)
	Ss = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(H)+2)) = uint8(Ss)
	St = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*uint8)(unsafe.Add(a, uint32(H)+3)) = uint8(St)
	Su = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(Su)
	Sv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Sw = int32(uint32(Sv) >> (uint(iy) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H)+5)) = uint8(Sw)
	Sx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(H)+6)) = uint8(Sx)
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(H)+7)) = uint8(Sy)
	Sz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(Sz)
	SA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	SB = int32(uint32(SA) >> (uint(iy) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H)+9)) = uint8(SB)
	SC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(H)+10)) = uint8(SC)
	SD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	*(*uint8)(unsafe.Add(a, uint32(H)+11)) = uint8(SD)
	SE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(H)+12)) = uint8(SE)
	SF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	SG = int32(uint32(SF) >> (uint(iy) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H)+13)) = uint8(SG)
	SH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*uint8)(unsafe.Add(a, uint32(H)+14)) = uint8(SH)
	SI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	*(*uint8)(unsafe.Add(a, uint32(H)+15)) = uint8(SI)
	Fn22827(m, b, 152)
	a = m.M
	if 0 < l {
		goto kP
	}
	base.MemoryFill(m, b+304, int32(0), int32(16))
	if l == 0 {
		goto kQ
	}
kR:
	mE = l
kS:
	fy = b + 152
	if mE&1 != 0 {
		goto kT
	}
	gH = l0
kU:
	gI = 1
	mF = *(*int32)(unsafe.Add(a, uint32(fy)))
	xb = (mF + gI) & 536870911
	*(*int32)(unsafe.Add(a, uint32(fy))) = xb
	SM = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = SM + base.B2i32(uint32(xb) < uint32(mF)) + 0
	mG = mF & 63
	if mG != 0 {
		goto kV
	}
	mH = gH
	gK = gI
kW:
	if uint32(gK) < 64 {
		goto kX
	}
	SO = Fn7730(m, fy, mH, gK&-64)
	a = m.M
	xe = SO
	mI = gK & 63
kY:
	if mI == 0 {
		goto bn
	}
	base.MemoryCopy(m, b+176, xe, mI)
bn:
	xf = int32(uint32(mE) >> 1)
	if xf != 0 {
		mE = xf
		goto kS
	}
kQ:
	SP = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(SP)
	SQ = int32(*(*uint16)(unsafe.Add(a, _consts[86])))
	*(*uint16)(unsafe.Add(a, _consts[87])) = uint16(SQ)
	iA = 25633795
	fz = g + 1
	if fz == 0 {
		goto kZ
	}
	gL = fz - 1
	if (iA^o)&3 != 0 {
		goto k0
	}
	xg = 0
	if o&3 == xg {
		goto bo
	}
	if gL == 0 {
		goto bo
	}
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(xh)
	if xh == 0 {
		goto k1
	}
	mJ = 25633796
	gM = fz - 2
	xi = 0
	xj = base.B2i32(gM != xi)
	gN = o + 1
	if gN&3 == xi {
		ag = mJ
		aa = gN
		ah = gM
		cU = xj
		goto h
	}
	if gM == 0 {
		ag = mJ
		aa = gN
		ah = gM
		cU = xj
		goto h
	}
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(xk)
	if xk == 0 {
		fA = mJ
		fB = gN
		fC = gM
		goto k
	}
	mK = 25633797
	xl = 3
	gO = fz - xl
	xm = 0
	xn = base.B2i32(gO != xm)
	gP = o + 2
	if gP&xl == xm {
		ag = mK
		aa = gP
		ah = gO
		cU = xn
		goto h
	}
	if gO == 0 {
		ag = mK
		aa = gP
		ah = gO
		cU = xn
		goto h
	}
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(xo)
	if xo == 0 {
		fA = mK
		fB = gP
		fC = gO
		goto k
	}
	xp = 3
	mL = 25633798
	gQ = fz - 4
	xq = 0
	xr = base.B2i32(gQ != xq)
	gR = o + xp
	if gR&xp == xq {
		ag = mL
		aa = gR
		ah = gQ
		cU = xr
		goto h
	}
	if gQ == 0 {
		ag = mL
		aa = gR
		ah = gQ
		cU = xr
		goto h
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(xs)
	if xs == 0 {
		fA = mL
		fB = gR
		fC = gQ
		goto k
	}
	xt = fz - 5
	ag = 25633799
	aa = o + 4
	ah = xt
	cU = base.B2i32(xt != 0)
h:
	if cU == 0 {
		iF = ag
		iG = aa
		goto ab
	}
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if SR == 0 {
		gS = ag
		gT = aa
		gU = ah
		goto ac
	}
	if uint32(ah) < 4 {
		gS = ag
		gT = aa
		gU = ah
		goto ac
	}
	iB = ag
	iC = aa
	mM = ah
k2:
	mN = *(*int32)(unsafe.Add(a, uint32(iC)))
	xu = -2139062144
	if (16843008-mN|mN)&xu != xu {
		fA = iB
		fB = iC
		fC = mM
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = mN
	mO = 4
	xv = iB + mO
	xw = iC + mO
	mP = mM - mO
	if 3 < uint32(mP) {
		iB = xv
		iC = xw
		mM = mP
		goto k2
	}
	gS = xv
	gT = xw
	gU = mP
ac:
	if gU == 0 {
		iF = gS
		iG = gT
		goto ab
	}
	fA = gS
	fB = gT
	fC = gU
k:
	iD = fA
	iE = fB
	xx = fC
k3:
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	*(*uint8)(unsafe.Add(a, uint32(iD))) = uint8(xy)
	if xy == 0 {
		iF = iD
		iG = iE
		goto ab
	}
	mQ = 1
	xz = iD + mQ
	xA = iE + mQ
	xB = xx - mQ
	if xB != 0 {
		iD = xz
		iE = xA
		xx = xB
		goto k3
	}
	iF = xz
	iG = xA
ab:
	SS = 0
	*(*uint8)(unsafe.Add(a, uint32(iF))) = uint8(SS)
	xC = iG
k4:
	ST = Fn28022(m, xC)
	a = m.M
	SU = Fn28022(m, 25633792)
	a = m.M
	SV = 36
	*(*uint16)(unsafe.Add(a, uint32(SU)+uint32(_consts[87]))) = uint16(SV)
	I = b + 304
	u = b + 152
	gV = b + 176
	xD = *(*int32)(unsafe.Add(a, uint32(u)))
	xE = 63
	mR = xD & xE
	SW = 128
	*(*uint8)(unsafe.Add(a, uint32(gV+mR))) = uint8(SW)
	xF = mR + 1
	iH = mR ^ xE
	if 7 < uint32(iH) {
		goto k5
	}
	if iH != 0 {
		goto k6
	}
k7:
	xG = 64
	SX = Fn7730(m, u, gV, xG)
	a = m.M
	SY = *(*int32)(unsafe.Add(a, uint32(u)))
	xH = xG
	xI = SY
	xJ = 0
k8:
	xK = xH - 8
	if xK != 0 {
		goto k9
	}
la:
	xL = xI << 3
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = xL
	*(*int32)(unsafe.Add(a, uint32(u))) = xL
	SZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = SZ
	S0 = Fn7730(m, u, gV, 64)
	a = m.M
	S1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(S1)
	S2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	iI = 8
	S3 = int32(uint32(S2) >> (uint(iI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(S3)
	S4 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+10)))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(S4)
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+11)))
	*(*uint8)(unsafe.Add(a, uint32(I)+3)) = uint8(S5)
	S6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(S6)
	S7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	S8 = int32(uint32(S7) >> (uint(iI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+5)) = uint8(S8)
	S9 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+14)))
	*(*uint8)(unsafe.Add(a, uint32(I)+6)) = uint8(S9)
	Ta = int32(*(*uint8)(unsafe.Add(a, uint32(u)+15)))
	*(*uint8)(unsafe.Add(a, uint32(I)+7)) = uint8(Ta)
	Tb = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(Tb)
	Tc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Td = int32(uint32(Tc) >> (uint(iI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+9)) = uint8(Td)
	Te = int32(*(*uint16)(unsafe.Add(a, uint32(u)+18)))
	*(*uint8)(unsafe.Add(a, uint32(I)+10)) = uint8(Te)
	Tf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
	*(*uint8)(unsafe.Add(a, uint32(I)+11)) = uint8(Tf)
	Tg = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(Tg)
	Th = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Ti = int32(uint32(Th) >> (uint(iI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+13)) = uint8(Ti)
	Tj = int32(*(*uint16)(unsafe.Add(a, uint32(u)+22)))
	*(*uint8)(unsafe.Add(a, uint32(I)+14)) = uint8(Tj)
	Tk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+23)))
	*(*uint8)(unsafe.Add(a, uint32(I)+15)) = uint8(Tk)
	Fn22827(m, u, 152)
	a = m.M
	iJ = 0
lb:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	xM = iJ & 1
	if xM != 0 {
		goto lc
	}
	iK = b + 304
	gY = 16
	mW = *(*int32)(unsafe.Add(a, uint32(b)))
	xR = (mW + gY) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = xR
	To = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = To + base.B2i32(uint32(xR) < uint32(mW)) + 0
	mX = mW & 63
	if mX != 0 {
		goto ld
	}
	mY = iK
	g0 = gY
le:
	if uint32(g0) < 64 {
		goto lf
	}
	Tq = Fn7730(m, b, mY, g0&-64)
	a = m.M
	xU = Tq
	mZ = g0 & 63
lg:
	if mZ == 0 {
		goto ad
	}
	base.MemoryCopy(m, b+24, xU, mZ)
ad:
	xV = iJ & 65535
	Tr = base.I32_rem_u_s(xV, int32(3))
	if Tr != 0 {
		goto lh
	}
li:
	Tv = base.I32_rem_u_s(xV, int32(7))
	if Tv != 0 {
		goto lj
	}
lk:
	if xM != 0 {
		goto ll
	}
	nc = *(*int32)(unsafe.Add(a, uint32(b)))
	x8 = (nc + l) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = x8
	TC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = TC + base.B2i32(uint32(x8) < uint32(nc)) + int32(uint32(l)>>29)
	nd = nc & 63
	if nd != 0 {
		goto lm
	}
	ne = l0
	g9 = l
ln:
	if uint32(g9) < 64 {
		goto lo
	}
	TE = Fn7730(m, b, ne, g9&-64)
	a = m.M
	yb = TE
	nf = g9 & 63
lp:
	if nf == 0 {
		goto l
	}
	base.MemoryCopy(m, b+24, yb, nf)
l:
	J = b + 304
	ha = b + 24
	yc = *(*int32)(unsafe.Add(a, uint32(b)))
	yd = 63
	ng = yc & yd
	TF = 128
	*(*uint8)(unsafe.Add(a, uint32(ha+ng))) = uint8(TF)
	ye = ng + 1
	iM = ng ^ yd
	if 7 < uint32(iM) {
		goto lq
	}
	if iM != 0 {
		goto lr
	}
ls:
	yf = 64
	TG = Fn7730(m, b, ha, yf)
	a = m.M
	TH = *(*int32)(unsafe.Add(a, uint32(b)))
	yg = yf
	yh = TH
	yi = 0
lt:
	yj = yg - 8
	if yj != 0 {
		goto lu
	}
lv:
	yk = yh << 3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = yk
	*(*int32)(unsafe.Add(a, uint32(b))) = yk
	TI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = TI
	TJ = Fn7730(m, b, ha, 64)
	a = m.M
	TK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(TK)
	TL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iN = 8
	TM = int32(uint32(TL) >> (uint(iN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(TM)
	TN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(TN)
	TO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*uint8)(unsafe.Add(a, uint32(J)+3)) = uint8(TO)
	TP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(J)+4)) = uint8(TP)
	TQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	TR = int32(uint32(TQ) >> (uint(iN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(J)+5)) = uint8(TR)
	TS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(J)+6)) = uint8(TS)
	TT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(J)+7)) = uint8(TT)
	TU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(TU)
	TV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	TW = int32(uint32(TV) >> (uint(iN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(J)+9)) = uint8(TW)
	TX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(J)+10)) = uint8(TX)
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	*(*uint8)(unsafe.Add(a, uint32(J)+11)) = uint8(TY)
	TZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(J)+12)) = uint8(TZ)
	T0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T1 = int32(uint32(T0) >> (uint(iN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(J)+13)) = uint8(T1)
	T2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*uint8)(unsafe.Add(a, uint32(J)+14)) = uint8(T2)
	T3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	*(*uint8)(unsafe.Add(a, uint32(J)+15)) = uint8(T3)
	Fn22827(m, b, 152)
	a = m.M
	yl = iJ + 1
	if yl != 1000 {
		iJ = yl
		goto lb
	}
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	hb = 2
	T4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ym)>>(uint(hb)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[93]))) = uint8(T4)
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+316)))
	K = 63
	T5 = int32(*(*uint8)(unsafe.Add(a, uint32(yn&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[89]))) = uint8(T5)
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	T6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yo)>>(uint(hb)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[94]))) = uint8(T6)
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+317)))
	T7 = int32(*(*uint8)(unsafe.Add(a, uint32(yp&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[95]))) = uint8(T7)
	T8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+310)))
	hc = 8
	yq = T8 << (uint(hc) % 32)
	fD = 16
	hd = 12
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yq|ym<<(uint(fD)%32))>>(uint(hd)%32))&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[91]))) = uint8(T9)
	fE = 6
	Ua = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yq|yn)>>(uint(fE)%32))&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[90]))) = uint8(Ua)
	Ub = int32(*(*uint8)(unsafe.Add(a, uint32(b)+311)))
	yr = Ub << (uint(hc) % 32)
	Uc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yr|yo<<(uint(fD)%32))>>(uint(hd)%32))&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[96]))) = uint8(Uc)
	Ud = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yr|yp)>>(uint(fE)%32))&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))) = uint8(Ud)
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	Ue = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+306)))
	Uf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yt)>>(uint(hb)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[98]))) = uint8(Uf)
	yu = Ue << (uint(hc) % 32)
	Ug = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yu|yt<<(uint(fD)%32))>>(uint(hd)%32))&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[99]))) = uint8(Ug)
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ys|yu)>>(uint(fE)%32))&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[100]))) = uint8(Uh)
	Ui = int32(*(*uint8)(unsafe.Add(a, uint32(ys&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[101]))) = uint8(Ui)
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+307)))
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yv)>>(uint(hb)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[102]))) = uint8(Uj)
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+319)))
	Uk = int32(*(*uint8)(unsafe.Add(a, uint32(yw&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[103]))) = uint8(Uk)
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+308)))
	Ul = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yx)>>(uint(hb)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))) = uint8(Ul)
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+309)))
	Um = int32(*(*uint8)(unsafe.Add(a, uint32(yy&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[105]))) = uint8(Um)
	Un = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	yz = Un << (uint(hc) % 32)
	Uo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yz|yv<<(uint(fD)%32))>>(uint(hd)%32))&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))) = uint8(Uo)
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yz|yw)>>(uint(fE)%32))&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[107]))) = uint8(Up)
	Uq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+314)))
	yA = Uq << (uint(hc) % 32)
	Ur = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yA|yx<<(uint(fD)%32))>>(uint(hd)%32))&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[108]))) = uint8(Ur)
	Us = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yA|yy)>>(uint(fE)%32))&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[109]))) = uint8(Us)
	*(*int32)(unsafe.Add(a, _consts[110])) = g + 25633818
	Ut = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[111]))) = uint8(Ut)
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+315)))
	Uu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(yB)>>(uint(fE)%32)))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))) = uint8(Uu)
	Uv = int32(*(*uint8)(unsafe.Add(a, uint32(yB&K)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[113]))) = uint8(Uv)
	base.MemoryFill(m, b+304, int32(0), fD)
	m.G0 = b + 320
	he = Fn28022(m, 25633792)
	a = m.M
	hf = Fn9490(m, he&-8+24)
	a = m.M
	Uw = m.ExcPending
	if Uw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hf)+12)) = he
	*(*int32)(unsafe.Add(a, uint32(hf)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(hf))) = 94489280513
	yC = hf + 16
	if he != 0 {
		goto lw
	}
lx:
	Ux = 0
	*(*uint8)(unsafe.Add(a, uint32(yC+he))) = uint8(Ux)
	A = hf
	goto c
kj:
	RZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if RZ != 49 {
		o = l1
		g = k
		goto d
	}
	R0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if R0 == 36 {
		goto ly
	}
	l8 = 0
lz:
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l8))))
	wj = l8
	l9 = R1
	goto kk
ly:
	l8 = 3
	goto lz
kl:
	wz = b + 176
	wA = wz + mc
	gq = 64 - mc
	if uint32(l) < uint32(gq) {
		goto lA
	}
	if gq != 0 {
		goto lB
	}
lC:
	R3 = Fn7730(m, fu, wz, 64)
	a = m.M
	md = l0 + gq
	gr = l - gq
	goto km
lA:
	if l == 0 {
		goto W
	}
	base.MemoryCopy(m, wA, l0, l)
	goto W
lB:
	base.MemoryCopy(m, wA, l0, gq)
	goto lC
kn:
	wB = md
	me = gr
	goto ko
kp:
	wD = b + 176
	wE = wD + mg
	gt = 64 - mg
	if uint32(gs) < uint32(gt) {
		goto lD
	}
	if gt != 0 {
		goto lE
	}
lF:
	R6 = Fn7730(m, fv, wD, 64)
	a = m.M
	mh = iw + gt
	gu = gs - gt
	goto kq
lD:
	base.MemoryCopy(m, wE, iw, gs)
	goto bm
lE:
	base.MemoryCopy(m, wE, iw, gt)
	goto lF
kr:
	wF = mh
	mi = gu
	goto ks
kt:
	wH = b + 176
	wI = wH + mk
	gv = 64 - mk
	if uint32(g) < uint32(gv) {
		goto lG
	}
	if gv != 0 {
		goto lH
	}
lI:
	R9 = Fn7730(m, fw, wH, 64)
	a = m.M
	ml = o + gv
	gw = g - gv
	goto ku
lG:
	if g == 0 {
		goto X
	}
	base.MemoryCopy(m, wI, o, g)
	goto X
lH:
	base.MemoryCopy(m, wI, o, gv)
	goto lI
kv:
	wJ = ml
	mm = gw
	goto kw
kx:
	wL = b + 24
	wM = wL + mo
	gx = 64 - mo
	if uint32(l) < uint32(gx) {
		goto lJ
	}
	if gx != 0 {
		goto lK
	}
lL:
	Sc = Fn7730(m, b, wL, 64)
	a = m.M
	mp = l0 + gx
	gy = l - gx
	goto ky
lJ:
	if l == 0 {
		goto Y
	}
	base.MemoryCopy(m, wM, l0, l)
	goto Y
lK:
	base.MemoryCopy(m, wM, l0, gx)
	goto lL
kz:
	wN = mp
	mq = gy
	goto kA
kB:
	wP = b + 24
	wQ = wP + ms
	gz = 64 - ms
	if uint32(g) < uint32(gz) {
		goto lM
	}
	if gz != 0 {
		goto lN
	}
lO:
	Sf = Fn7730(m, b, wP, 64)
	a = m.M
	mt = o + gz
	gA = g - gz
	goto kC
lM:
	if g == 0 {
		goto Z
	}
	base.MemoryCopy(m, wQ, o, g)
	goto Z
lN:
	base.MemoryCopy(m, wQ, o, gz)
	goto lO
kD:
	wR = mt
	mu = gA
	goto kE
kF:
	wT = b + 24
	wU = wT + mw
	gB = 64 - mw
	if uint32(l) < uint32(gB) {
		goto lP
	}
	if gB != 0 {
		goto lQ
	}
lR:
	Si = Fn7730(m, b, wT, 64)
	a = m.M
	mx = l0 + gB
	gC = l - gB
	goto kG
lP:
	if l == 0 {
		goto aa
	}
	base.MemoryCopy(m, wU, l0, l)
	goto aa
lQ:
	base.MemoryCopy(m, wU, l0, gB)
	goto lR
kH:
	wV = mx
	my = gC
	goto kI
kJ:
	w0 = ix
	w1 = wW
	w2 = wY
	goto kM
kK:
	base.MemoryFill(m, gD+wY, int32(0), ix)
	goto kL
kN:
	base.MemoryFill(m, gD+w2, int32(0), w3)
	goto kO
kP:
	gE = l
lS:
	fx = b + 152
	iz = b + 304
	w5 = 16
	if uint32(w5) <= uint32(gE) {
		goto lT
	}
	cT = gE
lU:
	mA = *(*int32)(unsafe.Add(a, uint32(fx)))
	w6 = (mA + cT) & 536870911
	*(*int32)(unsafe.Add(a, uint32(fx))) = w6
	SJ = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = SJ + base.B2i32(uint32(w6) < uint32(mA)) + int32(uint32(cT)>>29)
	mB = mA & 63
	if mB != 0 {
		goto lV
	}
	mC = iz
	gG = cT
lW:
	if uint32(gG) < 64 {
		goto lX
	}
	SL = Fn7730(m, fx, mC, gG&-64)
	a = m.M
	w9 = SL
	mD = gG & 63
lY:
	if mD == 0 {
		goto ae
	}
	base.MemoryCopy(m, b+176, w9, mD)
ae:
	xa = 16
	if uint32(xa) < uint32(gE) {
		gE = gE - xa
		goto lS
	}
	base.MemoryFill(m, b+304, int32(0), int32(16))
	goto kR
lT:
	cT = w5
	goto lU
lV:
	w7 = b + 176
	w8 = w7 + mB
	gF = 64 - mB
	if uint32(cT) < uint32(gF) {
		goto lZ
	}
	if gF != 0 {
		goto l0
	}
l1:
	SK = Fn7730(m, fx, w7, 64)
	a = m.M
	mC = iz + gF
	gG = cT - gF
	goto lW
lZ:
	if cT == 0 {
		goto ae
	}
	base.MemoryCopy(m, w8, iz, cT)
	goto ae
l0:
	base.MemoryCopy(m, w8, iz, gF)
	goto l1
lX:
	w9 = mC
	mD = gG
	goto lY
kT:
	gH = b + 304
	goto kU
kV:
	xc = b + 176
	xd = xc + mG
	gJ = 64 - mG
	if uint32(gI) < uint32(gJ) {
		goto l2
	}
	if gJ != 0 {
		goto l3
	}
l4:
	SN = Fn7730(m, fy, xc, 64)
	a = m.M
	mH = gH + gJ
	gK = gI - gJ
	goto kW
l2:
	base.MemoryCopy(m, xd, gH, gI)
	goto bn
l3:
	base.MemoryCopy(m, xd, gH, gJ)
	goto l4
kX:
	xe = mH
	mI = gK
	goto kY
kZ:
	xC = o
	goto k4
k0:
	gS = iA
	gT = o
	gU = gL
	goto ac
bo:
	ag = iA
	aa = o
	ah = gL
	cU = base.B2i32(gL != xg)
	goto h
k1:
	fA = iA
	fB = o
	fC = gL
	goto k
k5:
	xH = iH
	xI = xD
	xJ = xF
	goto k8
k6:
	base.MemoryFill(m, gV+xF, int32(0), iH)
	goto k7
k9:
	base.MemoryFill(m, gV+xJ, int32(0), xK)
	goto la
lc:
	mS = *(*int32)(unsafe.Add(a, uint32(b)))
	xN = (mS + l) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = xN
	Tl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Tl + base.B2i32(uint32(xN) < uint32(mS)) + int32(uint32(l)>>29)
	mT = mS & 63
	if mT != 0 {
		goto l5
	}
	mU = l0
	gX = l
l6:
	if uint32(gX) < 64 {
		goto l7
	}
	Tn = Fn7730(m, b, mU, gX&-64)
	a = m.M
	xQ = Tn
	mV = gX & 63
l8:
	if mV == 0 {
		goto af
	}
	base.MemoryCopy(m, b+24, xQ, mV)
af:
	goto ad
l5:
	xO = b + 24
	xP = xO + mT
	gW = 64 - mT
	if uint32(l) < uint32(gW) {
		goto l9
	}
	if gW != 0 {
		goto ma
	}
mb:
	Tm = Fn7730(m, b, xO, 64)
	a = m.M
	mU = l0 + gW
	gX = l - gW
	goto l6
l9:
	if l == 0 {
		goto af
	}
	base.MemoryCopy(m, xP, l0, l)
	goto af
ma:
	base.MemoryCopy(m, xP, l0, gW)
	goto mb
l7:
	xQ = mU
	mV = gX
	goto l8
ld:
	xS = b + 24
	xT = xS + mX
	gZ = 64 - mX
	if uint32(gY) < uint32(gZ) {
		goto mc
	}
	if gZ != 0 {
		goto md
	}
me:
	Tp = Fn7730(m, b, xS, 64)
	a = m.M
	mY = iK + gZ
	g0 = gY - gZ
	goto le
mc:
	base.MemoryCopy(m, xT, iK, gY)
	goto ad
md:
	base.MemoryCopy(m, xT, iK, gZ)
	goto me
lf:
	xU = mY
	mZ = g0
	goto lg
lh:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)))
	xW = (m0 + g) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = xW
	Ts = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Ts + base.B2i32(uint32(xW) < uint32(m0)) + int32(uint32(g)>>29)
	m1 = m0 & 63
	if m1 != 0 {
		goto mf
	}
	m2 = o
	g2 = g
mg:
	if uint32(g2) < 64 {
		goto mh
	}
	Tu = Fn7730(m, b, m2, g2&-64)
	a = m.M
	xZ = Tu
	m3 = g2 & 63
mi:
	if m3 == 0 {
		goto ag
	}
	base.MemoryCopy(m, b+24, xZ, m3)
ag:
	goto li
mf:
	xX = b + 24
	xY = xX + m1
	g1 = 64 - m1
	if uint32(g) < uint32(g1) {
		goto mj
	}
	if g1 != 0 {
		goto mk
	}
ml:
	Tt = Fn7730(m, b, xX, 64)
	a = m.M
	m2 = o + g1
	g2 = g - g1
	goto mg
mj:
	if g == 0 {
		goto ag
	}
	base.MemoryCopy(m, xY, o, g)
	goto ag
mk:
	base.MemoryCopy(m, xY, o, g1)
	goto ml
mh:
	xZ = m2
	m3 = g2
	goto mi
lj:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)))
	x0 = (m4 + l) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = x0
	Tw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Tw + base.B2i32(uint32(x0) < uint32(m4)) + int32(uint32(l)>>29)
	m5 = m4 & 63
	if m5 != 0 {
		goto mm
	}
	m6 = l0
	g4 = l
mn:
	if uint32(g4) < 64 {
		goto mo
	}
	Ty = Fn7730(m, b, m6, g4&-64)
	a = m.M
	x3 = Ty
	m7 = g4 & 63
mp:
	if m7 == 0 {
		goto ah
	}
	base.MemoryCopy(m, b+24, x3, m7)
ah:
	goto lk
mm:
	x1 = b + 24
	x2 = x1 + m5
	g3 = 64 - m5
	if uint32(l) < uint32(g3) {
		goto mq
	}
	if g3 != 0 {
		goto mr
	}
ms:
	Tx = Fn7730(m, b, x1, 64)
	a = m.M
	m6 = l0 + g3
	g4 = l - g3
	goto mn
mq:
	if l == 0 {
		goto ah
	}
	base.MemoryCopy(m, x2, l0, l)
	goto ah
mr:
	base.MemoryCopy(m, x2, l0, g3)
	goto ms
mo:
	x3 = m6
	m7 = g4
	goto mp
ll:
	iL = b + 304
	g5 = 16
	m8 = *(*int32)(unsafe.Add(a, uint32(b)))
	x4 = (m8 + g5) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = x4
	Tz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Tz + base.B2i32(uint32(x4) < uint32(m8)) + 0
	m9 = m8 & 63
	if m9 != 0 {
		goto mt
	}
	na = iL
	g7 = g5
mu:
	if uint32(g7) < 64 {
		goto mv
	}
	TB = Fn7730(m, b, na, g7&-64)
	a = m.M
	x7 = TB
	nb = g7 & 63
mw:
	if nb == 0 {
		goto bp
	}
	base.MemoryCopy(m, b+24, x7, nb)
bp:
	goto l
mt:
	x5 = b + 24
	x6 = x5 + m9
	g6 = 64 - m9
	if uint32(g5) < uint32(g6) {
		goto mx
	}
	if g6 != 0 {
		goto my
	}
mz:
	TA = Fn7730(m, b, x5, 64)
	a = m.M
	na = iL + g6
	g7 = g5 - g6
	goto mu
mx:
	base.MemoryCopy(m, x6, iL, g5)
	goto bp
my:
	base.MemoryCopy(m, x6, iL, g6)
	goto mz
mv:
	x7 = na
	nb = g7
	goto mw
lm:
	x9 = b + 24
	ya = x9 + nd
	g8 = 64 - nd
	if uint32(l) < uint32(g8) {
		goto mA
	}
	if g8 != 0 {
		goto mB
	}
mC:
	TD = Fn7730(m, b, x9, 64)
	a = m.M
	ne = l0 + g8
	g9 = l - g8
	goto ln
mA:
	if l == 0 {
		goto l
	}
	base.MemoryCopy(m, ya, l0, l)
	goto l
mB:
	base.MemoryCopy(m, ya, l0, g8)
	goto mC
lo:
	yb = ne
	nf = g9
	goto lp
lq:
	yg = iM
	yh = yc
	yi = ye
	goto lt
lr:
	base.MemoryFill(m, ha+ye, int32(0), iM)
	goto ls
lu:
	base.MemoryFill(m, ha+yi, int32(0), yj)
	goto lv
a:
	return 0
lw:
	base.MemoryCopy(m, yC, int32(25633792), he)
	goto lx
mD:
	p2 = 0
	goto bl
hh:
	nh = 36 - yE
	goto a0
hi:
	nh = 54 - yF
	goto a0
hj:
	yG = 0
	goto hk
hl:
	yM = yH
	yN = 0
	goto hn
ho:
	cg = hg
	iQ = yD
	yT = 0
	goto hr
hp:
	if uint32(yO-1000000000) < 3294968296 {
		goto mD
	}
	yR = yP + 1
	yS = yO
	goto hq
mE:
	l4 = 0
	*(*int64)(unsafe.Add(a, uint32(cW)+24)) = l4
	*(*int64)(unsafe.Add(a, uint32(cW)+16)) = l4
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = l4
	*(*int64)(unsafe.Add(a, uint32(cW))) = l4
	nm = 9274009
	nn = nl
mF:
	yU = cW + int32(uint32(nn)>>3)&28
	UI = *(*int32)(unsafe.Add(a, uint32(yU)))
	yV = 1
	*(*int32)(unsafe.Add(a, uint32(yU))) = int32(int64(UI) | int64(yV<<(uint(nn)%32)))
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	if yW != 0 {
		nm = nm + yV
		nn = yW
		goto mF
	}
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if yX == 0 {
		iR = cg
		goto A
	}
	no = cg
	np = yX
mG:
	UJ = *(*int32)(unsafe.Add(a, uint32(cW+int32(uint32(np)>>3)&28)))
	if int32(uint32(UJ)>>(uint(np)%32))&1 != 0 {
		iR = no
		goto A
	}
	nq = no + 1
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(nq))))
	if yY != 0 {
		no = nq
		np = yY
		goto mG
	}
	iR = nq
	goto A
hs:
	UG = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if UG != 0 {
		goto mE
	}
	goto ht
hu:
	y0 = h + 8
	y1 = base.B2i32(uint32(y0) < 32769)
	if y1 == 0 {
		goto mH
	}
	nr = c - (h+23)&-16
	m.G0 = nr
	y2 = nr
	ns = nr
mI:
	nt = ns&-8 + 8
	if h != 0 {
		goto mJ
	}
mK:
	L = nt
	nu = y2
	nv = nt
	nw = ns
	y3 = y1
	goto hv
mH:
	UK = Fn9490(m, y0)
	a = m.M
	UL = m.ExcPending
	if UL != 0 {
		goto a
	}
	y2 = c
	ns = UK
	goto mI
mJ:
	base.MemoryCopy(m, nt, l0, h)
	goto mK
hw:
	r = yZ
	goto hx
hy:
	iS = nu - (r+24)&-16
	iT = iS + 8
	m.G0 = iS
	if r != 0 {
		goto mL
	}
mM:
	UM = 0
	*(*uint8)(unsafe.Add(a, uint32(iT+r))) = uint8(UM)
	nx = iS
	ny = iT
	ab = iT
	nz = iS
	goto hz
mL:
	base.MemoryCopy(m, iT, cg, r)
	goto mM
hA:
	iU = c + 448
	nA = base.I32_wrap_i64(vD)
	y5 = 256 - nA
	if uint32(y5) < uint32(h) {
		goto mN
	}
	dt = h
mO:
	if dt != 0 {
		goto mP
	}
mQ:
	vE = vD + base.I64_extend_i32_u(dt)
	*(*int64)(unsafe.Add(a, uint32(bg)+80)) = vE
	if uint64(vE) < 129 {
		goto bq
	}
	Fn8063(m, iU, base.I32_wrap_i64(vE)&-128, bg)
	a = m.M
	adW = *(*int64)(unsafe.Add(a, uint32(bg)+80))
	RD = adW & 127
	*(*int64)(unsafe.Add(a, uint32(bg)+80)) = RD
	y6 = base.I32_wrap_i64(RD)
	if y6 == 0 {
		goto bq
	}
	base.MemoryCopy(m, iU, iU+(dt+nA)&-128, y6)
bq:
	du = L + dt
	dv = h - dt
	goto hB
mN:
	dt = y5
	goto mO
mP:
	base.MemoryCopy(m, iU+nA, L, dt)
	goto mQ
hC:
	if du&7 == 0 {
		za = dv & -128
		Fn8063(m, du, za, bg)
		a = m.M
		zb = du + za
		nD = dv & 127
		goto hD
	}
	if dv == 128 {
		goto mR
	}
	y7 = c + 448
	nB = du
	y8 = dv
mS:
	hi = 128
	base.MemoryCopy(m, y7, nB, hi)
	Fn8063(m, y7, hi, bg)
	a = m.M
	y9 = nB + hi
	nC = y8 - hi
	if uint32(hi) < uint32(nC) {
		nB = y9
		y8 = nC
		goto mS
	}
	nE = y9
	hj = nC
	goto a1
mR:
	nE = du
	hj = 128
	goto a1
hF:
	base.MemoryCopy(m, zc+nF, nE, hj)
	goto hG
hH:
	iW = c + 448
	nI = base.I32_wrap_i64(vF)
	ze = 256 - nI
	if uint32(ze) < uint32(r) {
		goto mT
	}
	dw = r
mU:
	if dw != 0 {
		goto mV
	}
mW:
	vG = vF + base.I64_extend_i32_u(dw)
	*(*int64)(unsafe.Add(a, uint32(bh)+80)) = vG
	if uint64(vG) < 129 {
		goto br
	}
	Fn8063(m, iW, base.I32_wrap_i64(vG)&-128, bh)
	a = m.M
	adX = *(*int64)(unsafe.Add(a, uint32(bh)+80))
	RE = adX & 127
	*(*int64)(unsafe.Add(a, uint32(bh)+80)) = RE
	zf = base.I32_wrap_i64(RE)
	if zf == 0 {
		goto br
	}
	base.MemoryCopy(m, iW, iW+(dw+nI)&-128, zf)
br:
	dx = ab + dw
	dy = r - dw
	goto hI
mT:
	dw = ze
	goto mU
mV:
	base.MemoryCopy(m, iW+nI, ab, dw)
	goto mW
hJ:
	if dx&7 == 0 {
		zj = dy & -128
		Fn8063(m, dx, zj, bh)
		a = m.M
		zk = dx + zj
		nL = dy & 127
		goto hK
	}
	if dy == 128 {
		goto mX
	}
	zg = c + 448
	nJ = dx
	zh = dy
mY:
	hk = 128
	base.MemoryCopy(m, zg, nJ, hk)
	Fn8063(m, zg, hk, bh)
	a = m.M
	zi = nJ + hk
	nK = zh - hk
	if uint32(hk) < uint32(nK) {
		nJ = zi
		zh = nK
		goto mY
	}
	nM = zi
	hl = nK
	goto a3
mX:
	nM = dx
	hl = 128
	goto a3
hM:
	base.MemoryCopy(m, zl+nN, nM, hl)
	goto hN
hO:
	iY = c + 104
	nQ = base.I32_wrap_i64(vH)
	zn = 256 - nQ
	if uint32(zn) < uint32(h) {
		goto mZ
	}
	dz = h
m0:
	if dz != 0 {
		goto m1
	}
m2:
	vI = vH + base.I64_extend_i32_u(dz)
	*(*int64)(unsafe.Add(a, uint32(bi)+80)) = vI
	if uint64(vI) < 129 {
		goto bs
	}
	Fn8063(m, iY, base.I32_wrap_i64(vI)&-128, bi)
	a = m.M
	adY = *(*int64)(unsafe.Add(a, uint32(bi)+80))
	RF = adY & 127
	*(*int64)(unsafe.Add(a, uint32(bi)+80)) = RF
	zo = base.I32_wrap_i64(RF)
	if zo == 0 {
		goto bs
	}
	base.MemoryCopy(m, iY, iY+(dz+nQ)&-128, zo)
bs:
	dA = L + dz
	dB = h - dz
	goto hP
mZ:
	dz = zn
	goto m0
m1:
	base.MemoryCopy(m, iY+nQ, L, dz)
	goto m2
hQ:
	if dA&7 == 0 {
		zs = dB & -128
		Fn8063(m, dA, zs, bi)
		a = m.M
		zt = dA + zs
		nT = dB & 127
		goto hR
	}
	if dB == 128 {
		goto m3
	}
	zp = c + 104
	nR = dA
	zq = dB
m4:
	hm = 128
	base.MemoryCopy(m, zp, nR, hm)
	Fn8063(m, zp, hm, bi)
	a = m.M
	zr = nR + hm
	nS = zq - hm
	if uint32(hm) < uint32(nS) {
		nR = zr
		zq = nS
		goto m4
	}
	nU = zr
	hn = nS
	goto a5
m3:
	nU = dA
	hn = 128
	goto a5
hT:
	base.MemoryCopy(m, zu+nV, nU, hn)
	goto hU
hV:
	i0 = c + 104
	nY = base.I32_wrap_i64(vJ)
	zw = 256 - nY
	if uint32(zw) < uint32(r) {
		goto m5
	}
	dC = r
m6:
	if dC != 0 {
		goto m7
	}
m8:
	vK = vJ + base.I64_extend_i32_u(dC)
	*(*int64)(unsafe.Add(a, uint32(bj)+80)) = vK
	if uint64(vK) < 129 {
		goto bt
	}
	Fn8063(m, i0, base.I32_wrap_i64(vK)&-128, bj)
	a = m.M
	adZ = *(*int64)(unsafe.Add(a, uint32(bj)+80))
	RG = adZ & 127
	*(*int64)(unsafe.Add(a, uint32(bj)+80)) = RG
	zx = base.I32_wrap_i64(RG)
	if zx == 0 {
		goto bt
	}
	base.MemoryCopy(m, i0, i0+(dC+nY)&-128, zx)
bt:
	dD = ab + dC
	dE = r - dC
	goto hW
m5:
	dC = zw
	goto m6
m7:
	base.MemoryCopy(m, i0+nY, ab, dC)
	goto m8
hX:
	if dD&7 == 0 {
		zB = dE & -128
		Fn8063(m, dD, zB, bj)
		a = m.M
		zC = dD + zB
		n1 = dE & 127
		goto hY
	}
	if dE == 128 {
		goto m9
	}
	zy = c + 104
	nZ = dD
	zz = dE
na:
	ho = 128
	base.MemoryCopy(m, zy, nZ, ho)
	Fn8063(m, zy, ho, bj)
	a = m.M
	zA = nZ + ho
	n0 = zz - ho
	if uint32(ho) < uint32(n0) {
		nZ = zA
		zz = n0
		goto na
	}
	n2 = zA
	hp = n0
	goto a7
m9:
	n2 = dD
	hp = 128
	goto a7
h0:
	base.MemoryCopy(m, zD+n3, n2, hp)
	goto h1
h2:
	i2 = c + 104
	n6 = base.I32_wrap_i64(vL)
	zF = 256 - n6
	if uint32(zF) < uint32(h) {
		goto nb
	}
	dF = h
nc:
	if dF != 0 {
		goto nd
	}
ne:
	vM = vL + base.I64_extend_i32_u(dF)
	*(*int64)(unsafe.Add(a, uint32(bk)+80)) = vM
	if uint64(vM) < 129 {
		goto bu
	}
	Fn8063(m, i2, base.I32_wrap_i64(vM)&-128, bk)
	a = m.M
	ad0 = *(*int64)(unsafe.Add(a, uint32(bk)+80))
	RH = ad0 & 127
	*(*int64)(unsafe.Add(a, uint32(bk)+80)) = RH
	zG = base.I32_wrap_i64(RH)
	if zG == 0 {
		goto bu
	}
	base.MemoryCopy(m, i2, i2+(dF+n6)&-128, zG)
bu:
	dG = L + dF
	dH = h - dF
	goto h3
nb:
	dF = zF
	goto nc
nd:
	base.MemoryCopy(m, i2+n6, L, dF)
	goto ne
h4:
	if dG&7 == 0 {
		zK = dH & -128
		Fn8063(m, dG, zK, bk)
		a = m.M
		zL = dG + zK
		n9 = dH & 127
		goto h5
	}
	if dH == 128 {
		goto nf
	}
	zH = c + 104
	n7 = dG
	zI = dH
ng:
	hq = 128
	base.MemoryCopy(m, zH, n7, hq)
	Fn8063(m, zH, hq, bk)
	a = m.M
	zJ = n7 + hq
	n8 = zI - hq
	if uint32(hq) < uint32(n8) {
		n7 = zJ
		zI = n8
		goto ng
	}
	oa = zJ
	hr = n8
	goto a9
nf:
	oa = dG
	hr = 128
	goto a9
h7:
	base.MemoryCopy(m, zM+ob, oa, hr)
	goto h8
ii:
	UO = Fn8062(m, c+360, e)
	a = m.M
	v0 = 0
	*(*int64)(unsafe.Add(a, uint32(ch))) = v0
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = v0
	*(*int64)(unsafe.Add(a, uint32(ch)+16)) = v0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 7640891576956012808
	goto iA
h9:
	zO = h
nh:
	i4 = 64
	bl = c + 360
	vN = *(*int64)(unsafe.Add(a, uint32(bl)+80))
	if vN != 0 {
		goto ni
	}
	dJ = e
	dK = i4
nj:
	if 128 <= uint32(dK) {
		goto nk
	}
	zV = dJ
	oh = dK
nl:
	if oh == 0 {
		goto nm
	}
	oi = zV
	ht = oh
bv:
	oj = c + 448
	zW = *(*int32)(unsafe.Add(a, uint32(bl)+80))
	if ht != 0 {
		goto nn
	}
no:
	ok = ht + zW
	if uint32(ok) < 128 {
		ol = ok
		goto bw
	}
	zX = 128
	Fn8063(m, oj, zX, bl)
	a = m.M
	i6 = ok - zX
	if i6 == 0 {
		ol = i6
		goto bw
	}
	base.MemoryCopy(m, oj, c+576, i6)
	ol = i6
bw:
	*(*int64)(unsafe.Add(a, uint32(bl)+80)) = base.I64_extend_i32_u(ol)
nm:
	fG = zO + -64
	if 64 < uint32(fG) {
		zO = fG
		goto nh
	}
	bm = c + 360
	vP = *(*int64)(unsafe.Add(a, uint32(bm)+80))
	if vP != 0 {
		goto np
	}
	dM = e
	dN = fG
nq:
	if 128 <= uint32(dN) {
		goto nr
	}
	z4 = dM
	op = dN
ns:
	if op == 0 {
		goto nt
	}
	oq = z4
	hv = op
bx:
	or = c + 448
	z5 = *(*int32)(unsafe.Add(a, uint32(bm)+80))
	if hv != 0 {
		goto nu
	}
nv:
	os = hv + z5
	if uint32(os) < 128 {
		ot = os
		goto by
	}
	z6 = 128
	Fn8063(m, or, z6, bm)
	a = m.M
	i8 = os - z6
	if i8 == 0 {
		ot = i8
		goto by
	}
	base.MemoryCopy(m, or, c+576, i8)
	ot = i8
by:
	*(*int64)(unsafe.Add(a, uint32(bm)+80)) = base.I64_extend_i32_u(ot)
nt:
	goto ij
ni:
	i5 = c + 448
	oe = base.I32_wrap_i64(vN)
	zP = 256 - oe
	if uint32(zP) < uint32(i4) {
		goto nw
	}
	dI = i4
nx:
	if dI != 0 {
		goto ny
	}
nz:
	vO = vN + base.I64_extend_i32_u(dI)
	*(*int64)(unsafe.Add(a, uint32(bl)+80)) = vO
	if uint64(vO) < 129 {
		goto bz
	}
	Fn8063(m, i5, base.I32_wrap_i64(vO)&-128, bl)
	a = m.M
	ad1 = *(*int64)(unsafe.Add(a, uint32(bl)+80))
	RI = ad1 & 127
	*(*int64)(unsafe.Add(a, uint32(bl)+80)) = RI
	zQ = base.I32_wrap_i64(RI)
	if zQ == 0 {
		goto bz
	}
	base.MemoryCopy(m, i5, i5+(dI+oe)&-128, zQ)
bz:
	dJ = e + dI
	dK = i4 - dI
	goto nj
nw:
	dI = zP
	goto nx
ny:
	base.MemoryCopy(m, i5+oe, e, dI)
	goto nz
nk:
	if dJ&7 == 0 {
		zU = dK & -128
		Fn8063(m, dJ, zU, bl)
		a = m.M
		zV = dJ + zU
		oh = dK & 127
		goto nl
	}
	if dK == 128 {
		goto nA
	}
	zR = c + 448
	of = dJ
	zS = dK
nB:
	hs = 128
	base.MemoryCopy(m, zR, of, hs)
	Fn8063(m, zR, hs, bl)
	a = m.M
	zT = of + hs
	og = zS - hs
	if uint32(hs) < uint32(og) {
		of = zT
		zS = og
		goto nB
	}
	oi = zT
	ht = og
	goto bv
nA:
	oi = dJ
	ht = 128
	goto bv
nn:
	base.MemoryCopy(m, zW+oj, oi, ht)
	goto no
np:
	i7 = c + 448
	om = base.I32_wrap_i64(vP)
	zY = 256 - om
	if uint32(zY) < uint32(fG) {
		goto nC
	}
	dL = fG
nD:
	if dL != 0 {
		goto nE
	}
nF:
	vQ = vP + base.I64_extend_i32_u(dL)
	*(*int64)(unsafe.Add(a, uint32(bm)+80)) = vQ
	if uint64(vQ) < 129 {
		goto bA
	}
	Fn8063(m, i7, base.I32_wrap_i64(vQ)&-128, bm)
	a = m.M
	ad2 = *(*int64)(unsafe.Add(a, uint32(bm)+80))
	RJ = ad2 & 127
	*(*int64)(unsafe.Add(a, uint32(bm)+80)) = RJ
	zZ = base.I32_wrap_i64(RJ)
	if zZ == 0 {
		goto bA
	}
	base.MemoryCopy(m, i7, i7+(dL+om)&-128, zZ)
bA:
	dM = e + dL
	dN = fG - dL
	goto nq
nC:
	dL = zY
	goto nD
nE:
	base.MemoryCopy(m, i7+om, e, dL)
	goto nF
nr:
	if dM&7 == 0 {
		z3 = dN & -128
		Fn8063(m, dM, z3, bm)
		a = m.M
		z4 = dM + z3
		op = dN & 127
		goto ns
	}
	if dN == 128 {
		goto nG
	}
	z0 = c + 448
	on = dM
	z1 = dN
nH:
	hu = 128
	base.MemoryCopy(m, z0, on, hu)
	Fn8063(m, z0, hu, bm)
	a = m.M
	z2 = on + hu
	oo = z1 - hu
	if uint32(hu) < uint32(oo) {
		on = z2
		z1 = oo
		goto nH
	}
	oq = z2
	hv = oo
	goto bx
nG:
	oq = dM
	hv = 128
	goto bx
nu:
	base.MemoryCopy(m, z5+or, oq, hv)
	goto nv
ia:
	i9 = c + 448
	ou = base.I32_wrap_i64(vR)
	z7 = 256 - ou
	if uint32(z7) < uint32(h) {
		goto nI
	}
	dO = h
nJ:
	if dO != 0 {
		goto nK
	}
nL:
	vS = vR + base.I64_extend_i32_u(dO)
	*(*int64)(unsafe.Add(a, uint32(bn)+80)) = vS
	if uint64(vS) < 129 {
		goto bB
	}
	Fn8063(m, i9, base.I32_wrap_i64(vS)&-128, bn)
	a = m.M
	ad3 = *(*int64)(unsafe.Add(a, uint32(bn)+80))
	RK = ad3 & 127
	*(*int64)(unsafe.Add(a, uint32(bn)+80)) = RK
	z8 = base.I32_wrap_i64(RK)
	if z8 == 0 {
		goto bB
	}
	base.MemoryCopy(m, i9, i9+(dO+ou)&-128, z8)
bB:
	dP = e + dO
	dQ = h - dO
	goto ib
nI:
	dO = z7
	goto nJ
nK:
	base.MemoryCopy(m, i9+ou, e, dO)
	goto nL
ic:
	if dP&7 == 0 {
		Ac = dQ & -128
		Fn8063(m, dP, Ac, bn)
		a = m.M
		Ad = dP + Ac
		ox = dQ & 127
		goto id
	}
	if dQ == 128 {
		goto nM
	}
	z9 = c + 448
	ov = dP
	Aa = dQ
nN:
	hw = 128
	base.MemoryCopy(m, z9, ov, hw)
	Fn8063(m, z9, hw, bn)
	a = m.M
	Ab = ov + hw
	ow = Aa - hw
	if uint32(hw) < uint32(ow) {
		ov = Ab
		Aa = ow
		goto nN
	}
	oy = Ab
	hx = ow
	goto bb
nM:
	oy = dP
	hx = 128
	goto bb
ig:
	base.MemoryCopy(m, Ae+oz, oy, hx)
	goto ih
il:
	jb = 64
	bo = c + 360
	vT = *(*int64)(unsafe.Add(a, uint32(bo)+80))
	if vT != 0 {
		goto nO
	}
	dS = e
	dT = jb
nP:
	if 128 <= uint32(dT) {
		goto nQ
	}
	Am = dS
	oG = dT
nR:
	if oG == 0 {
		goto nS
	}
	oH = Am
	hz = oG
bC:
	oI = c + 448
	An = *(*int32)(unsafe.Add(a, uint32(bo)+80))
	if hz != 0 {
		goto nT
	}
nU:
	oJ = hz + An
	if uint32(oJ) < 128 {
		oK = oJ
		goto bD
	}
	Ao = 128
	Fn8063(m, oI, Ao, bo)
	a = m.M
	jd = oJ - Ao
	if jd == 0 {
		oK = jd
		goto bD
	}
	base.MemoryCopy(m, oI, c+576, jd)
	oK = jd
bD:
	*(*int64)(unsafe.Add(a, uint32(bo)+80)) = base.I64_extend_i32_u(oK)
nS:
	goto bd
nO:
	jc = c + 448
	oD = base.I32_wrap_i64(vT)
	Ag = 256 - oD
	if uint32(Ag) < uint32(jb) {
		goto nV
	}
	dR = jb
nW:
	if dR != 0 {
		goto nX
	}
nY:
	vU = vT + base.I64_extend_i32_u(dR)
	*(*int64)(unsafe.Add(a, uint32(bo)+80)) = vU
	if uint64(vU) < 129 {
		goto bE
	}
	Fn8063(m, jc, base.I32_wrap_i64(vU)&-128, bo)
	a = m.M
	ad4 = *(*int64)(unsafe.Add(a, uint32(bo)+80))
	RL = ad4 & 127
	*(*int64)(unsafe.Add(a, uint32(bo)+80)) = RL
	Ah = base.I32_wrap_i64(RL)
	if Ah == 0 {
		goto bE
	}
	base.MemoryCopy(m, jc, jc+(dR+oD)&-128, Ah)
bE:
	dS = e + dR
	dT = jb - dR
	goto nP
nV:
	dR = Ag
	goto nW
nX:
	base.MemoryCopy(m, jc+oD, e, dR)
	goto nY
nQ:
	if dS&7 == 0 {
		Al = dT & -128
		Fn8063(m, dS, Al, bo)
		a = m.M
		Am = dS + Al
		oG = dT & 127
		goto nR
	}
	if dT == 128 {
		goto nZ
	}
	Ai = c + 448
	oE = dS
	Aj = dT
n0:
	hy = 128
	base.MemoryCopy(m, Ai, oE, hy)
	Fn8063(m, Ai, hy, bo)
	a = m.M
	Ak = oE + hy
	oF = Aj - hy
	if uint32(hy) < uint32(oF) {
		oE = Ak
		Aj = oF
		goto n0
	}
	oH = Ak
	hz = oF
	goto bC
nZ:
	oH = dS
	hz = 128
	goto bC
nT:
	base.MemoryCopy(m, An+oI, oH, hz)
	goto nU
im:
	je = c + 448
	oL = base.I32_wrap_i64(vV)
	Ap = 256 - oL
	if uint32(Ap) < uint32(h) {
		goto n1
	}
	dU = h
n2:
	if dU != 0 {
		goto n3
	}
n4:
	vW = vV + base.I64_extend_i32_u(dU)
	*(*int64)(unsafe.Add(a, uint32(bp)+80)) = vW
	if uint64(vW) < 129 {
		goto bF
	}
	Fn8063(m, je, base.I32_wrap_i64(vW)&-128, bp)
	a = m.M
	ad5 = *(*int64)(unsafe.Add(a, uint32(bp)+80))
	RM = ad5 & 127
	*(*int64)(unsafe.Add(a, uint32(bp)+80)) = RM
	Aq = base.I32_wrap_i64(RM)
	if Aq == 0 {
		goto bF
	}
	base.MemoryCopy(m, je, je+(dU+oL)&-128, Aq)
bF:
	dV = L + dU
	dW = h - dU
	goto in
n1:
	dU = Ap
	goto n2
n3:
	base.MemoryCopy(m, je+oL, L, dU)
	goto n4
io:
	if dV&7 == 0 {
		Au = dW & -128
		Fn8063(m, dV, Au, bp)
		a = m.M
		Av = dV + Au
		oO = dW & 127
		goto ip
	}
	if dW == 128 {
		goto n5
	}
	Ar = c + 448
	oM = dV
	As = dW
n6:
	hA = 128
	base.MemoryCopy(m, Ar, oM, hA)
	Fn8063(m, Ar, hA, bp)
	a = m.M
	At = oM + hA
	oN = As - hA
	if uint32(hA) < uint32(oN) {
		oM = At
		As = oN
		goto n6
	}
	oP = At
	hB = oN
	goto be
n5:
	oP = dV
	hB = 128
	goto be
iq:
	base.MemoryCopy(m, Aw+oQ, oP, hB)
	goto ir
it:
	jg = c + 104
	oT = base.I32_wrap_i64(vY)
	AA = 256 - oT
	if uint32(AA) < uint32(h) {
		goto n7
	}
	dX = h
n8:
	if dX != 0 {
		goto n9
	}
oa:
	vZ = vY + base.I64_extend_i32_u(dX)
	*(*int64)(unsafe.Add(a, uint32(bq)+80)) = vZ
	if uint64(vZ) < 129 {
		goto bG
	}
	Fn8063(m, jg, base.I32_wrap_i64(vZ)&-128, bq)
	a = m.M
	ad6 = *(*int64)(unsafe.Add(a, uint32(bq)+80))
	RN = ad6 & 127
	*(*int64)(unsafe.Add(a, uint32(bq)+80)) = RN
	AB = base.I32_wrap_i64(RN)
	if AB == 0 {
		goto bG
	}
	base.MemoryCopy(m, jg, jg+(dX+oT)&-128, AB)
bG:
	dY = L + dX
	dZ = h - dX
	goto iu
n7:
	dX = AA
	goto n8
n9:
	base.MemoryCopy(m, jg+oT, L, dX)
	goto oa
iv:
	if dY&7 == 0 {
		AF = dZ & -128
		Fn8063(m, dY, AF, bq)
		a = m.M
		AG = dY + AF
		oW = dZ & 127
		goto iw
	}
	if dZ == 128 {
		goto ob
	}
	AC = c + 104
	oU = dY
	AD = dZ
oc:
	hC = 128
	base.MemoryCopy(m, AC, oU, hC)
	Fn8063(m, AC, hC, bq)
	a = m.M
	AE = oU + hC
	oV = AD - hC
	if uint32(hC) < uint32(oV) {
		oU = AE
		AD = oV
		goto oc
	}
	oX = AE
	hD = oV
	goto bg
ob:
	oX = dY
	hD = 128
	goto bg
iy:
	base.MemoryCopy(m, AH+oY, oX, hD)
	goto iz
iB:
	UP = Fn9490(m, h)
	a = m.M
	UQ = m.ExcPending
	if UQ != 0 {
		goto a
	}
	AK = nx
	o1 = UP
	goto iD
iF:
	base.MemoryCopy(m, AO, br, o3)
	goto iG
iI:
	ji = c + 104
	o4 = base.I32_wrap_i64(v2)
	AR = 256 - o4
	if uint32(AR) < uint32(r) {
		goto od
	}
	d0 = r
oe:
	if d0 != 0 {
		goto of
	}
og:
	v3 = v2 + base.I64_extend_i32_u(d0)
	*(*int64)(unsafe.Add(a, uint32(bt)+80)) = v3
	if uint64(v3) < 129 {
		goto bH
	}
	Fn8063(m, ji, base.I32_wrap_i64(v3)&-128, bt)
	a = m.M
	aef = *(*int64)(unsafe.Add(a, uint32(bt)+80))
	RO = aef & 127
	*(*int64)(unsafe.Add(a, uint32(bt)+80)) = RO
	AS = base.I32_wrap_i64(RO)
	if AS == 0 {
		goto bH
	}
	base.MemoryCopy(m, ji, ji+(d0+o4)&-128, AS)
bH:
	d1 = ab + d0
	d2 = r - d0
	goto iJ
od:
	d0 = AR
	goto oe
of:
	base.MemoryCopy(m, ji+o4, ab, d0)
	goto og
iK:
	if d1&7 == 0 {
		AW = d2 & -128
		Fn8063(m, d1, AW, bt)
		a = m.M
		AX = d1 + AW
		o7 = d2 & 127
		goto iL
	}
	if d2 == 128 {
		goto oh
	}
	AT = c + 104
	o5 = d1
	AU = d2
oi:
	hE = 128
	base.MemoryCopy(m, AT, o5, hE)
	Fn8063(m, AT, hE, bt)
	a = m.M
	AV = o5 + hE
	o6 = AU - hE
	if uint32(hE) < uint32(o6) {
		o5 = AV
		AU = o6
		goto oi
	}
	o8 = AV
	hF = o6
	goto bi
oh:
	o8 = d1
	hF = 128
	goto bi
iN:
	base.MemoryCopy(m, AY+o9, o8, hF)
	goto iO
iP:
	base.MemoryCopy(m, fJ, A1, r)
	goto iQ
iR:
	d3 = 0
oj:
	v4 = 0
	*(*int64)(unsafe.Add(a, uint32(fI))) = v4
	*(*int64)(unsafe.Add(a, uint32(fI)+8)) = v4
	*(*int64)(unsafe.Add(a, uint32(fI)+16)) = v4
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = 7640891576956012808
	A2 = 3
	US = base.I32_div_u_s(d3, A2)
	UT = base.I32_div_u_s(d3, int32(7))
	A3 = d3 & 1
	if A3 != 0 {
		goto ok
	}
	jm = 64
	bv = c + 360
	v7 = *(*int64)(unsafe.Add(a, uint32(bv)+80))
	if v7 != 0 {
		goto ol
	}
	d8 = e
	d9 = jm
om:
	if 128 <= uint32(d9) {
		goto on
	}
	Bj = d8
	pn = d9
oo:
	if pn == 0 {
		goto bI
	}
	po = Bj
	hJ = pn
bJ:
	pp = c + 448
	Bk = *(*int32)(unsafe.Add(a, uint32(bv)+80))
	if hJ != 0 {
		goto op
	}
oq:
	pq = hJ + Bk
	if uint32(pq) < 128 {
		pr = pq
		goto bK
	}
	Bl = 128
	Fn8063(m, pp, Bl, bv)
	a = m.M
	jo = pq - Bl
	if jo == 0 {
		pr = jo
		goto bK
	}
	base.MemoryCopy(m, pp, c+576, jo)
	pr = jo
bK:
	*(*int64)(unsafe.Add(a, uint32(bv)+80)) = base.I64_extend_i32_u(pr)
bI:
	if d3 != US*A2 {
		goto or
	}
os:
	if d3 != UT*7 {
		goto ot
	}
ou:
	if A3 != 0 {
		goto ov
	}
	bz = c + 360
	wf = *(*int64)(unsafe.Add(a, uint32(bz)+80))
	if wf != 0 {
		goto ow
	}
	ek = ac
	el = h
ox:
	if 128 <= uint32(el) {
		goto oy
	}
	BT = ek
	pT = el
oz:
	if pT == 0 {
		goto bL
	}
	pU = BT
	hR = pT
bM:
	pV = c + 448
	BU = *(*int32)(unsafe.Add(a, uint32(bz)+80))
	if hR != 0 {
		goto oA
	}
oB:
	pW = hR + BU
	if uint32(pW) < 128 {
		pX = pW
		goto bN
	}
	BV = 128
	Fn8063(m, pV, BV, bz)
	a = m.M
	jx = pW - BV
	if jx == 0 {
		pX = jx
		goto bN
	}
	base.MemoryCopy(m, pV, c+576, jx)
	pX = jx
bN:
	*(*int64)(unsafe.Add(a, uint32(bz)+80)) = base.I64_extend_i32_u(pX)
bL:
	UU = Fn8062(m, c+360, e)
	a = m.M
	BW = d3 + 1
	if iQ != BW {
		d3 = BW
		goto oj
	}
	goto iS
ok:
	bu = c + 360
	v5 = *(*int64)(unsafe.Add(a, uint32(bu)+80))
	if v5 != 0 {
		goto oC
	}
	d5 = ac
	d6 = h
oD:
	if 128 <= uint32(d6) {
		goto oE
	}
	Ba = d5
	pf = d6
oF:
	if pf == 0 {
		goto oG
	}
	pg = Ba
	hH = pf
bO:
	ph = c + 448
	Bb = *(*int32)(unsafe.Add(a, uint32(bu)+80))
	if hH != 0 {
		goto oH
	}
oI:
	pi = hH + Bb
	if uint32(pi) < 128 {
		pj = pi
		goto bP
	}
	Bc = 128
	Fn8063(m, ph, Bc, bu)
	a = m.M
	jl = pi - Bc
	if jl == 0 {
		pj = jl
		goto bP
	}
	base.MemoryCopy(m, ph, c+576, jl)
	pj = jl
bP:
	*(*int64)(unsafe.Add(a, uint32(bu)+80)) = base.I64_extend_i32_u(pj)
oG:
	goto bI
oC:
	jk = c + 448
	pc = base.I32_wrap_i64(v5)
	A4 = 256 - pc
	if uint32(A4) < uint32(h) {
		goto oJ
	}
	d4 = h
oK:
	if d4 != 0 {
		goto oL
	}
oM:
	v6 = v5 + base.I64_extend_i32_u(d4)
	*(*int64)(unsafe.Add(a, uint32(bu)+80)) = v6
	if uint64(v6) < 129 {
		goto bQ
	}
	Fn8063(m, jk, base.I32_wrap_i64(v6)&-128, bu)
	a = m.M
	aeg = *(*int64)(unsafe.Add(a, uint32(bu)+80))
	RP = aeg & 127
	*(*int64)(unsafe.Add(a, uint32(bu)+80)) = RP
	A5 = base.I32_wrap_i64(RP)
	if A5 == 0 {
		goto bQ
	}
	base.MemoryCopy(m, jk, jk+(d4+pc)&-128, A5)
bQ:
	d5 = ac + d4
	d6 = h - d4
	goto oD
oJ:
	d4 = A4
	goto oK
oL:
	base.MemoryCopy(m, jk+pc, ac, d4)
	goto oM
oE:
	if d5&7 == 0 {
		A9 = d6 & -128
		Fn8063(m, d5, A9, bu)
		a = m.M
		Ba = d5 + A9
		pf = d6 & 127
		goto oF
	}
	if d6 == 128 {
		goto oN
	}
	A6 = c + 448
	pd = d5
	A7 = d6
oO:
	hG = 128
	base.MemoryCopy(m, A6, pd, hG)
	Fn8063(m, A6, hG, bu)
	a = m.M
	A8 = pd + hG
	pe = A7 - hG
	if uint32(hG) < uint32(pe) {
		pd = A8
		A7 = pe
		goto oO
	}
	pg = A8
	hH = pe
	goto bO
oN:
	pg = d5
	hH = 128
	goto bO
oH:
	base.MemoryCopy(m, Bb+ph, pg, hH)
	goto oI
ol:
	jn = c + 448
	pk = base.I32_wrap_i64(v7)
	Bd = 256 - pk
	if uint32(Bd) < uint32(jm) {
		goto oP
	}
	d7 = jm
oQ:
	if d7 != 0 {
		goto oR
	}
oS:
	v8 = v7 + base.I64_extend_i32_u(d7)
	*(*int64)(unsafe.Add(a, uint32(bv)+80)) = v8
	if uint64(v8) < 129 {
		goto bR
	}
	Fn8063(m, jn, base.I32_wrap_i64(v8)&-128, bv)
	a = m.M
	aeh = *(*int64)(unsafe.Add(a, uint32(bv)+80))
	RQ = aeh & 127
	*(*int64)(unsafe.Add(a, uint32(bv)+80)) = RQ
	Be = base.I32_wrap_i64(RQ)
	if Be == 0 {
		goto bR
	}
	base.MemoryCopy(m, jn, jn+(d7+pk)&-128, Be)
bR:
	d8 = e + d7
	d9 = jm - d7
	goto om
oP:
	d7 = Bd
	goto oQ
oR:
	base.MemoryCopy(m, jn+pk, e, d7)
	goto oS
on:
	if d8&7 == 0 {
		Bi = d9 & -128
		Fn8063(m, d8, Bi, bv)
		a = m.M
		Bj = d8 + Bi
		pn = d9 & 127
		goto oo
	}
	if d9 == 128 {
		goto oT
	}
	Bf = c + 448
	pl = d8
	Bg = d9
oU:
	hI = 128
	base.MemoryCopy(m, Bf, pl, hI)
	Fn8063(m, Bf, hI, bv)
	a = m.M
	Bh = pl + hI
	pm = Bg - hI
	if uint32(hI) < uint32(pm) {
		pl = Bh
		Bg = pm
		goto oU
	}
	po = Bh
	hJ = pm
	goto bJ
oT:
	po = d8
	hJ = 128
	goto bJ
op:
	base.MemoryCopy(m, Bk+pp, po, hJ)
	goto oq
or:
	bw = c + 360
	v9 = *(*int64)(unsafe.Add(a, uint32(bw)+80))
	if v9 != 0 {
		goto oV
	}
	eb = fJ
	ec = r
oW:
	if 128 <= uint32(ec) {
		goto oX
	}
	Bs = eb
	pv = ec
oY:
	if pv == 0 {
		goto oZ
	}
	pw = Bs
	hL = pv
bS:
	px = c + 448
	Bt = *(*int32)(unsafe.Add(a, uint32(bw)+80))
	if hL != 0 {
		goto o0
	}
o1:
	py = hL + Bt
	if uint32(py) < 128 {
		pz = py
		goto bT
	}
	Bu = 128
	Fn8063(m, px, Bu, bw)
	a = m.M
	jq = py - Bu
	if jq == 0 {
		pz = jq
		goto bT
	}
	base.MemoryCopy(m, px, c+576, jq)
	pz = jq
bT:
	*(*int64)(unsafe.Add(a, uint32(bw)+80)) = base.I64_extend_i32_u(pz)
oZ:
	goto os
oV:
	jp = c + 448
	ps = base.I32_wrap_i64(v9)
	Bm = 256 - ps
	if uint32(Bm) < uint32(r) {
		goto o2
	}
	ea = r
o3:
	if ea != 0 {
		goto o4
	}
o5:
	wa = v9 + base.I64_extend_i32_u(ea)
	*(*int64)(unsafe.Add(a, uint32(bw)+80)) = wa
	if uint64(wa) < 129 {
		goto bU
	}
	Fn8063(m, jp, base.I32_wrap_i64(wa)&-128, bw)
	a = m.M
	aei = *(*int64)(unsafe.Add(a, uint32(bw)+80))
	RR = aei & 127
	*(*int64)(unsafe.Add(a, uint32(bw)+80)) = RR
	Bn = base.I32_wrap_i64(RR)
	if Bn == 0 {
		goto bU
	}
	base.MemoryCopy(m, jp, jp+(ea+ps)&-128, Bn)
bU:
	eb = fJ + ea
	ec = r - ea
	goto oW
o2:
	ea = Bm
	goto o3
o4:
	base.MemoryCopy(m, jp+ps, fJ, ea)
	goto o5
oX:
	if eb&7 == 0 {
		Br = ec & -128
		Fn8063(m, eb, Br, bw)
		a = m.M
		Bs = eb + Br
		pv = ec & 127
		goto oY
	}
	if ec == 128 {
		goto o6
	}
	Bo = c + 448
	pt = eb
	Bp = ec
o7:
	hK = 128
	base.MemoryCopy(m, Bo, pt, hK)
	Fn8063(m, Bo, hK, bw)
	a = m.M
	Bq = pt + hK
	pu = Bp - hK
	if uint32(hK) < uint32(pu) {
		pt = Bq
		Bp = pu
		goto o7
	}
	pw = Bq
	hL = pu
	goto bS
o6:
	pw = eb
	hL = 128
	goto bS
o0:
	base.MemoryCopy(m, Bt+px, pw, hL)
	goto o1
ot:
	bx = c + 360
	wb = *(*int64)(unsafe.Add(a, uint32(bx)+80))
	if wb != 0 {
		goto o8
	}
	ee = ac
	ef = h
o9:
	if 128 <= uint32(ef) {
		goto pa
	}
	BB = ee
	pD = ef
pb:
	if pD == 0 {
		goto pc
	}
	pE = BB
	hN = pD
bV:
	pF = c + 448
	BC = *(*int32)(unsafe.Add(a, uint32(bx)+80))
	if hN != 0 {
		goto pd
	}
pe:
	pG = hN + BC
	if uint32(pG) < 128 {
		pH = pG
		goto bW
	}
	BD = 128
	Fn8063(m, pF, BD, bx)
	a = m.M
	js = pG - BD
	if js == 0 {
		pH = js
		goto bW
	}
	base.MemoryCopy(m, pF, c+576, js)
	pH = js
bW:
	*(*int64)(unsafe.Add(a, uint32(bx)+80)) = base.I64_extend_i32_u(pH)
pc:
	goto ou
o8:
	jr = c + 448
	pA = base.I32_wrap_i64(wb)
	Bv = 256 - pA
	if uint32(Bv) < uint32(h) {
		goto pf
	}
	ed = h
pg:
	if ed != 0 {
		goto ph
	}
pi:
	wc = wb + base.I64_extend_i32_u(ed)
	*(*int64)(unsafe.Add(a, uint32(bx)+80)) = wc
	if uint64(wc) < 129 {
		goto bX
	}
	Fn8063(m, jr, base.I32_wrap_i64(wc)&-128, bx)
	a = m.M
	aej = *(*int64)(unsafe.Add(a, uint32(bx)+80))
	RS = aej & 127
	*(*int64)(unsafe.Add(a, uint32(bx)+80)) = RS
	Bw = base.I32_wrap_i64(RS)
	if Bw == 0 {
		goto bX
	}
	base.MemoryCopy(m, jr, jr+(ed+pA)&-128, Bw)
bX:
	ee = ac + ed
	ef = h - ed
	goto o9
pf:
	ed = Bv
	goto pg
ph:
	base.MemoryCopy(m, jr+pA, ac, ed)
	goto pi
pa:
	if ee&7 == 0 {
		BA = ef & -128
		Fn8063(m, ee, BA, bx)
		a = m.M
		BB = ee + BA
		pD = ef & 127
		goto pb
	}
	if ef == 128 {
		goto pj
	}
	Bx = c + 448
	pB = ee
	By = ef
pk:
	hM = 128
	base.MemoryCopy(m, Bx, pB, hM)
	Fn8063(m, Bx, hM, bx)
	a = m.M
	Bz = pB + hM
	pC = By - hM
	if uint32(hM) < uint32(pC) {
		pB = Bz
		By = pC
		goto pk
	}
	pE = Bz
	hN = pC
	goto bV
pj:
	pE = ee
	hN = 128
	goto bV
pd:
	base.MemoryCopy(m, BC+pF, pE, hN)
	goto pe
ov:
	jt = 64
	by = c + 360
	wd = *(*int64)(unsafe.Add(a, uint32(by)+80))
	if wd != 0 {
		goto pl
	}
	eh = e
	ei = jt
pm:
	if 128 <= uint32(ei) {
		goto pn
	}
	BK = eh
	pL = ei
po:
	if pL == 0 {
		goto pp
	}
	pM = BK
	hP = pL
bY:
	pN = c + 448
	BL = *(*int32)(unsafe.Add(a, uint32(by)+80))
	if hP != 0 {
		goto pq
	}
pr:
	pO = hP + BL
	if uint32(pO) < 128 {
		pP = pO
		goto bZ
	}
	BM = 128
	Fn8063(m, pN, BM, by)
	a = m.M
	jv = pO - BM
	if jv == 0 {
		pP = jv
		goto bZ
	}
	base.MemoryCopy(m, pN, c+576, jv)
	pP = jv
bZ:
	*(*int64)(unsafe.Add(a, uint32(by)+80)) = base.I64_extend_i32_u(pP)
pp:
	goto bL
pl:
	ju = c + 448
	pI = base.I32_wrap_i64(wd)
	BE = 256 - pI
	if uint32(BE) < uint32(jt) {
		goto ps
	}
	eg = jt
pt:
	if eg != 0 {
		goto pu
	}
pv:
	we = wd + base.I64_extend_i32_u(eg)
	*(*int64)(unsafe.Add(a, uint32(by)+80)) = we
	if uint64(we) < 129 {
		goto b0
	}
	Fn8063(m, ju, base.I32_wrap_i64(we)&-128, by)
	a = m.M
	aek = *(*int64)(unsafe.Add(a, uint32(by)+80))
	RT = aek & 127
	*(*int64)(unsafe.Add(a, uint32(by)+80)) = RT
	BF = base.I32_wrap_i64(RT)
	if BF == 0 {
		goto b0
	}
	base.MemoryCopy(m, ju, ju+(eg+pI)&-128, BF)
b0:
	eh = e + eg
	ei = jt - eg
	goto pm
ps:
	eg = BE
	goto pt
pu:
	base.MemoryCopy(m, ju+pI, e, eg)
	goto pv
pn:
	if eh&7 == 0 {
		BJ = ei & -128
		Fn8063(m, eh, BJ, by)
		a = m.M
		BK = eh + BJ
		pL = ei & 127
		goto po
	}
	if ei == 128 {
		goto pw
	}
	BG = c + 448
	pJ = eh
	BH = ei
px:
	hO = 128
	base.MemoryCopy(m, BG, pJ, hO)
	Fn8063(m, BG, hO, by)
	a = m.M
	BI = pJ + hO
	pK = BH - hO
	if uint32(hO) < uint32(pK) {
		pJ = BI
		BH = pK
		goto px
	}
	pM = BI
	hP = pK
	goto bY
pw:
	pM = eh
	hP = 128
	goto bY
pq:
	base.MemoryCopy(m, BL+pN, pM, hP)
	goto pr
ow:
	jw = c + 448
	pQ = base.I32_wrap_i64(wf)
	BN = 256 - pQ
	if uint32(BN) < uint32(h) {
		goto py
	}
	ej = h
pz:
	if ej != 0 {
		goto pA
	}
pB:
	wg = wf + base.I64_extend_i32_u(ej)
	*(*int64)(unsafe.Add(a, uint32(bz)+80)) = wg
	if uint64(wg) < 129 {
		goto b1
	}
	Fn8063(m, jw, base.I32_wrap_i64(wg)&-128, bz)
	a = m.M
	ael = *(*int64)(unsafe.Add(a, uint32(bz)+80))
	RU = ael & 127
	*(*int64)(unsafe.Add(a, uint32(bz)+80)) = RU
	BO = base.I32_wrap_i64(RU)
	if BO == 0 {
		goto b1
	}
	base.MemoryCopy(m, jw, jw+(ej+pQ)&-128, BO)
b1:
	ek = ac + ej
	el = h - ej
	goto ox
py:
	ej = BN
	goto pz
pA:
	base.MemoryCopy(m, jw+pQ, ac, ej)
	goto pB
oy:
	if ek&7 == 0 {
		BS = el & -128
		Fn8063(m, ek, BS, bz)
		a = m.M
		BT = ek + BS
		pT = el & 127
		goto oz
	}
	if el == 128 {
		goto pC
	}
	BP = c + 448
	pR = ek
	BQ = el
pD:
	hQ = 128
	base.MemoryCopy(m, BP, pR, hQ)
	Fn8063(m, BP, hQ, bz)
	a = m.M
	BR = pR + hQ
	pS = BQ - hQ
	if uint32(hQ) < uint32(pS) {
		pR = BR
		BQ = pS
		goto pD
	}
	pU = BR
	hR = pS
	goto bM
pC:
	pU = ek
	hR = 128
	goto bM
oA:
	base.MemoryCopy(m, BU+pV, pU, hR)
	goto oB
iT:
	BZ = BY
	goto iU
iV:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = iQ
	*(*int32)(unsafe.Add(a, uint32(c))) = 23090388
	B0 = 120
	B1 = Fn9116(m, pZ, B0, 9273841, c)
	a = m.M
	UW = m.ExcPending
	if UW != 0 {
		goto a
	}
	jy = B0 - B1
	B2 = pZ + B1
	goto iW
iX:
	p0 = jy
	goto iY
iZ:
	hS = p0
	goto i0
i1:
	B5 = B4
	goto i2
j4:
	WI = 0
	*(*uint8)(unsafe.Add(a, uint32(fL)+2)) = uint8(WI)
	p1 = cV
	goto j5
i3:
	B8 = 2
	ai = cX - B8
	aj = ci + B8
	goto B
i4:
	Cb = 3
	ai = cX - Cb
	aj = ci + Cb
	goto B
i5:
	Cc = 4
	ai = cX - Cc
	aj = ci + Cc
	goto B
i6:
	Cg = 1
	ak = ai - Cg
	al = aj + Cg
	goto C
i7:
	Ci = 2
	ak = ai - Ci
	al = aj + Ci
	goto C
i8:
	Cj = 3
	ak = ai - Cj
	al = aj + Cj
	goto C
i9:
	Cn = 1
	am = ak - Cn
	an = al + Cn
	goto D
ja:
	Cp = 2
	am = ak - Cp
	an = al + Cp
	goto D
jb:
	Cq = 3
	am = ak - Cq
	an = al + Cq
	goto D
jc:
	Cu = 1
	ao = am - Cu
	ap = an + Cu
	goto E
jd:
	Cw = 2
	ao = am - Cw
	ap = an + Cw
	goto E
je:
	Cx = 3
	ao = am - Cx
	ap = an + Cx
	goto E
jf:
	CB = 1
	aq = ao - CB
	ar = ap + CB
	goto F
jg:
	CD = 2
	aq = ao - CD
	ar = ap + CD
	goto F
jh:
	CE = 3
	aq = ao - CE
	ar = ap + CE
	goto F
ji:
	CI = 1
	as = aq - CI
	at = ar + CI
	goto G
jj:
	CK = 2
	as = aq - CK
	at = ar + CK
	goto G
jk:
	CL = 3
	as = aq - CL
	at = ar + CL
	goto G
jl:
	CP = 1
	au = as - CP
	av = at + CP
	goto H
jm:
	CR = 2
	au = as - CR
	av = at + CR
	goto H
jn:
	CS = 3
	au = as - CS
	av = at + CS
	goto H
jo:
	CW = 1
	aw = au - CW
	ax = av + CW
	goto I
jp:
	CY = 2
	aw = au - CY
	ax = av + CY
	goto I
jq:
	CZ = 3
	aw = au - CZ
	ax = av + CZ
	goto I
jr:
	C3 = 1
	ay = aw - C3
	az = ax + C3
	goto J
js:
	C5 = 2
	ay = aw - C5
	az = ax + C5
	goto J
jt:
	C6 = 3
	ay = aw - C6
	az = ax + C6
	goto J
ju:
	Da = 1
	aA = ay - Da
	aB = az + Da
	goto K
jv:
	Dc = 2
	aA = ay - Dc
	aB = az + Dc
	goto K
jw:
	Dd = 3
	aA = ay - Dd
	aB = az + Dd
	goto K
jx:
	Dh = 1
	aC = aA - Dh
	aD = aB + Dh
	goto L
jy:
	Dj = 2
	aC = aA - Dj
	aD = aB + Dj
	goto L
jz:
	Dk = 3
	aC = aA - Dk
	aD = aB + Dk
	goto L
jA:
	Do = 1
	aE = aC - Do
	aF = aD + Do
	goto M
jB:
	Dq = 2
	aE = aC - Dq
	aF = aD + Dq
	goto M
jC:
	Dr = 3
	aE = aC - Dr
	aF = aD + Dr
	goto M
jD:
	Dv = 1
	aG = aE - Dv
	aH = aF + Dv
	goto N
jE:
	Dx = 2
	aG = aE - Dx
	aH = aF + Dx
	goto N
jF:
	Dy = 3
	aG = aE - Dy
	aH = aF + Dy
	goto N
jG:
	DC = 1
	aI = aG - DC
	aJ = aH + DC
	goto O
jH:
	DE = 2
	aI = aG - DE
	aJ = aH + DE
	goto O
jI:
	DF = 3
	aI = aG - DF
	aJ = aH + DF
	goto O
jJ:
	DJ = 1
	aK = aI - DJ
	aL = aJ + DJ
	goto P
jK:
	DL = 2
	aK = aI - DL
	aL = aJ + DL
	goto P
jL:
	DM = 3
	aK = aI - DM
	aL = aJ + DM
	goto P
jM:
	DQ = 1
	aM = aK - DQ
	aN = aL + DQ
	goto Q
jN:
	DS = 2
	aM = aK - DS
	aN = aL + DS
	goto Q
jO:
	DT = 3
	aM = aK - DT
	aN = aL + DT
	goto Q
jP:
	DX = 1
	aO = aM - DX
	aP = aN + DX
	goto R
jQ:
	DZ = 2
	aO = aM - DZ
	aP = aN + DZ
	goto R
jR:
	D0 = 3
	aO = aM - D0
	aP = aN + D0
	goto R
jS:
	D4 = 1
	aQ = aO - D4
	aR = aP + D4
	goto S
jT:
	D6 = 2
	aQ = aO - D6
	aR = aP + D6
	goto S
jU:
	D7 = 3
	aQ = aO - D7
	aR = aP + D7
	goto S
jV:
	Eb = 1
	aS = aQ - Eb
	aT = aR + Eb
	goto T
jW:
	Ed = 2
	aS = aQ - Ed
	aT = aR + Ed
	goto T
jX:
	Ee = 3
	aS = aQ - Ee
	aT = aR + Ee
	goto T
jY:
	Ei = 1
	aU = aS - Ei
	aV = aT + Ei
	goto U
jZ:
	Ek = 2
	aU = aS - Ek
	aV = aT + Ek
	goto U
j0:
	El = 3
	aU = aS - El
	aV = aT + El
	goto U
j1:
	Ep = 1
	fK = aU - Ep
	fL = aV + Ep
	goto V
j2:
	Er = 2
	fK = aU - Er
	fL = aV + Er
	goto V
j3:
	Es = 3
	fK = aU - Es
	fL = aV + Es
	goto V
j6:
	base.MemoryFill(m, ac, int32(0), h)
	goto j7
j8:
	base.MemoryFill(m, fJ, int32(0), r)
	goto j9
ka:
	if h != 0 {
		goto pE
	}
pF:
	goto kb
pE:
	base.MemoryFill(m, nv, int32(0), h)
	goto pF
kc:
	if r != 0 {
		goto pG
	}
pH:
	goto kd
pG:
	base.MemoryFill(m, ny, int32(0), r)
	goto pH
ke:
	Fn9443(m, nw)
	a = m.M
	WK = m.ExcPending
	if WK != 0 {
		goto a
	}
	goto kf
kg:
	base.MemoryFill(m, cV, int32(0), int32(123))
	Fn9443(m, cV)
	a = m.M
	WN = m.ExcPending
	if WN != 0 {
		goto a
	}
	A = k
	goto c
kh:
	base.MemoryCopy(m, Ew, cV, hT)
	goto ki
aO:
	rx = i
pI:
	if rx&1 != 0 {
		goto pJ
	}
	bS = d + 180
	kb = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	if kb != 0 {
		goto pK
	}
	eF = N
	eG = i
pL:
	if 64 <= uint32(eG) {
		goto pM
	}
	GD = eF
	rJ = eG
pN:
	if rJ == 0 {
		goto b2
	}
	rK = GD
	h6 = rJ
b3:
	rL = d + 224
	GE = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	if h6 != 0 {
		goto pO
	}
pP:
	rM = h6 + GE
	if uint32(rM) < 64 {
		rN = rM
		goto b4
	}
	Fn8060(m, rL, 64, bS)
	a = m.M
	kd = rM + -64
	if kd == 0 {
		rN = kd
		goto b4
	}
	base.MemoryCopy(m, rL, d+288, kd)
	rN = kd
b4:
	*(*int32)(unsafe.Add(a, uint32(bS)+40)) = rN
b2:
	GF = int32(uint32(rx) >> 1)
	if GF != 0 {
		rx = GF
		goto pI
	}
	GG = 0
	goto fk
pQ:
	ub = 0
	goto aZ
ee:
	p3 = 36 - Ey
	goto aB
ef:
	p3 = 53 - Ez
	goto aB
eg:
	EA = 0
	goto eh
ei:
	EG = EB
	EH = 0
	goto ek
el:
	cj = hV
	jB = Ex
	EN = 0
	goto eo
em:
	if uint32(EI-1000000000) < 3294968296 {
		goto pQ
	}
	EL = EJ + 1
	EM = EI
	goto en
pR:
	l7 = 0
	*(*int64)(unsafe.Add(a, uint32(cY)+24)) = l7
	*(*int64)(unsafe.Add(a, uint32(cY)+16)) = l7
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = l7
	*(*int64)(unsafe.Add(a, uint32(cY))) = l7
	p8 = 9274009
	p9 = p7
pS:
	EO = cY + int32(uint32(p9)>>3)&28
	W1 = *(*int32)(unsafe.Add(a, uint32(EO)))
	EP = 1
	*(*int32)(unsafe.Add(a, uint32(EO))) = int32(int64(W1) | int64(EP<<(uint(p9)%32)))
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(p8))))
	if EQ != 0 {
		p8 = p8 + EP
		p9 = EQ
		goto pS
	}
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if ER == 0 {
		jC = cj
		goto o
	}
	qa = cj
	qb = ER
pT:
	W2 = *(*int32)(unsafe.Add(a, uint32(cY+int32(uint32(qb)>>3)&28)))
	if int32(uint32(W2)>>(uint(qb)%32))&1 != 0 {
		jC = qa
		goto o
	}
	qc = qa + 1
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(qc))))
	if ES != 0 {
		qa = qc
		qb = ES
		goto pT
	}
	jC = qc
	goto o
ep:
	WZ = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if WZ != 0 {
		goto pR
	}
	goto eq
er:
	EU = i + 4
	EV = base.B2i32(uint32(EU) < 32769)
	if EV == 0 {
		goto pU
	}
	qd = d - (i+19)&-16
	m.G0 = qd
	EW = qd
	qe = qd
pV:
	qf = qe&-4 + 4
	if i != 0 {
		goto pW
	}
pX:
	N = qf
	qg = EW
	qh = qf
	qi = qe
	EX = EV
	goto es
pU:
	W3 = Fn9490(m, EU)
	a = m.M
	W4 = m.ExcPending
	if W4 != 0 {
		goto a
	}
	EW = d
	qe = W3
	goto pV
pW:
	base.MemoryCopy(m, qf, l0, i)
	goto pX
et:
	s = ET
	goto eu
ev:
	jD = qg - (s+20)&-16
	jE = jD + 4
	m.G0 = jD
	if s != 0 {
		goto pY
	}
pZ:
	W5 = 0
	*(*uint8)(unsafe.Add(a, uint32(s+jE))) = uint8(W5)
	y = jE
	qj = jD
	qk = jE
	ql = jD
	goto ew
pY:
	base.MemoryCopy(m, jE, cj, s)
	goto pZ
ex:
	jG = d + 224
	EZ = 128 - jF
	if uint32(EZ) < uint32(i) {
		goto p0
	}
	fN = i
p1:
	if fN != 0 {
		goto p2
	}
p3:
	qm = fN + jF
	*(*int32)(unsafe.Add(a, uint32(bA)+40)) = qm
	if uint32(qm) < 65 {
		goto b5
	}
	E0 = qm & -64
	Fn8060(m, jG, E0, bA)
	a = m.M
	W6 = *(*int32)(unsafe.Add(a, uint32(bA)+40))
	qn = W6 & 63
	*(*int32)(unsafe.Add(a, uint32(bA)+40)) = qn
	if qn == 0 {
		goto b5
	}
	base.MemoryCopy(m, jG, jG+E0, qn)
b5:
	em = N + fN
	en = i - fN
	goto ey
p0:
	fN = EZ
	goto p1
p2:
	base.MemoryCopy(m, jF+jG, N, fN)
	goto p3
ez:
	if em&3 == 0 {
		E5 = en & -64
		Fn8060(m, em, E5, bA)
		a = m.M
		E6 = em + E5
		qp = en & 63
		goto eA
	}
	if en == 64 {
		goto p4
	}
	ck = d + 224
	bB = em
	E1 = en
p5:
	aem = *(*int64)(unsafe.Add(a, uint32(bB)+56))
	*(*int64)(unsafe.Add(a, uint32(ck)+56)) = aem
	aen = *(*int64)(unsafe.Add(a, uint32(bB)+48))
	*(*int64)(unsafe.Add(a, uint32(ck)+48)) = aen
	aeo = *(*int64)(unsafe.Add(a, uint32(bB)+40))
	*(*int64)(unsafe.Add(a, uint32(ck)+40)) = aeo
	aep = *(*int64)(unsafe.Add(a, uint32(bB)+32))
	*(*int64)(unsafe.Add(a, uint32(ck)+32)) = aep
	aeq = *(*int64)(unsafe.Add(a, uint32(bB)+24))
	*(*int64)(unsafe.Add(a, uint32(ck)+24)) = aeq
	aer = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	*(*int64)(unsafe.Add(a, uint32(ck)+16)) = aer
	aes = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = aes
	aet = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(ck))) = aet
	E2 = 64
	Fn8060(m, ck, E2, bA)
	a = m.M
	E3 = -64
	E4 = bB - E3
	qo = E1 + E3
	if uint32(E2) < uint32(qo) {
		bB = E4
		E1 = qo
		goto p5
	}
	qq = E4
	hX = qo
	goto aC
p4:
	qq = em
	hX = 64
	goto aC
eC:
	base.MemoryCopy(m, E7+qr, qq, hX)
	goto eD
eE:
	jJ = d + 224
	E8 = 128 - jI
	if uint32(E8) < uint32(s) {
		goto p6
	}
	fO = s
p7:
	if fO != 0 {
		goto p8
	}
p9:
	qu = fO + jI
	*(*int32)(unsafe.Add(a, uint32(bC)+40)) = qu
	if uint32(qu) < 65 {
		goto b6
	}
	E9 = qu & -64
	Fn8060(m, jJ, E9, bC)
	a = m.M
	W7 = *(*int32)(unsafe.Add(a, uint32(bC)+40))
	qv = W7 & 63
	*(*int32)(unsafe.Add(a, uint32(bC)+40)) = qv
	if qv == 0 {
		goto b6
	}
	base.MemoryCopy(m, jJ, jJ+E9, qv)
b6:
	eo = y + fO
	ep = s - fO
	goto eF
p6:
	fO = E8
	goto p7
p8:
	base.MemoryCopy(m, jI+jJ, y, fO)
	goto p9
eG:
	if eo&3 == 0 {
		Fe = ep & -64
		Fn8060(m, eo, Fe, bC)
		a = m.M
		Ff = eo + Fe
		qx = ep & 63
		goto eH
	}
	if ep == 64 {
		goto qa
	}
	cl = d + 224
	bD = eo
	Fa = ep
qb:
	aeu = *(*int64)(unsafe.Add(a, uint32(bD)+56))
	*(*int64)(unsafe.Add(a, uint32(cl)+56)) = aeu
	aev = *(*int64)(unsafe.Add(a, uint32(bD)+48))
	*(*int64)(unsafe.Add(a, uint32(cl)+48)) = aev
	aew = *(*int64)(unsafe.Add(a, uint32(bD)+40))
	*(*int64)(unsafe.Add(a, uint32(cl)+40)) = aew
	aex = *(*int64)(unsafe.Add(a, uint32(bD)+32))
	*(*int64)(unsafe.Add(a, uint32(cl)+32)) = aex
	aey = *(*int64)(unsafe.Add(a, uint32(bD)+24))
	*(*int64)(unsafe.Add(a, uint32(cl)+24)) = aey
	aez = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	*(*int64)(unsafe.Add(a, uint32(cl)+16)) = aez
	aeA = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = aeA
	aeB = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(cl))) = aeB
	Fb = 64
	Fn8060(m, cl, Fb, bC)
	a = m.M
	Fc = -64
	Fd = bD - Fc
	qw = Fa + Fc
	if uint32(Fb) < uint32(qw) {
		bD = Fd
		Fa = qw
		goto qb
	}
	qy = Fd
	hY = qw
	goto aE
qa:
	qy = eo
	hY = 64
	goto aE
eJ:
	base.MemoryCopy(m, Fg+qz, qy, hY)
	goto eK
eL:
	jM = d + 52
	Fh = 128 - jL
	if uint32(Fh) < uint32(i) {
		goto qc
	}
	fP = i
qd:
	if fP != 0 {
		goto qe
	}
qf:
	qC = fP + jL
	*(*int32)(unsafe.Add(a, uint32(bE)+40)) = qC
	if uint32(qC) < 65 {
		goto b7
	}
	Fi = qC & -64
	Fn8060(m, jM, Fi, bE)
	a = m.M
	W8 = *(*int32)(unsafe.Add(a, uint32(bE)+40))
	qD = W8 & 63
	*(*int32)(unsafe.Add(a, uint32(bE)+40)) = qD
	if qD == 0 {
		goto b7
	}
	base.MemoryCopy(m, jM, jM+Fi, qD)
b7:
	eq = N + fP
	er = i - fP
	goto eM
qc:
	fP = Fh
	goto qd
qe:
	base.MemoryCopy(m, jL+jM, N, fP)
	goto qf
eN:
	if eq&3 == 0 {
		Fn = er & -64
		Fn8060(m, eq, Fn, bE)
		a = m.M
		Fo = eq + Fn
		qF = er & 63
		goto eO
	}
	if er == 64 {
		goto qg
	}
	cm = d + 52
	bF = eq
	Fj = er
qh:
	aeC = *(*int64)(unsafe.Add(a, uint32(bF)+56))
	*(*int64)(unsafe.Add(a, uint32(cm)+56)) = aeC
	aeD = *(*int64)(unsafe.Add(a, uint32(bF)+48))
	*(*int64)(unsafe.Add(a, uint32(cm)+48)) = aeD
	aeE = *(*int64)(unsafe.Add(a, uint32(bF)+40))
	*(*int64)(unsafe.Add(a, uint32(cm)+40)) = aeE
	aeF = *(*int64)(unsafe.Add(a, uint32(bF)+32))
	*(*int64)(unsafe.Add(a, uint32(cm)+32)) = aeF
	aeG = *(*int64)(unsafe.Add(a, uint32(bF)+24))
	*(*int64)(unsafe.Add(a, uint32(cm)+24)) = aeG
	aeH = *(*int64)(unsafe.Add(a, uint32(bF)+16))
	*(*int64)(unsafe.Add(a, uint32(cm)+16)) = aeH
	aeI = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = aeI
	aeJ = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(cm))) = aeJ
	Fk = 64
	Fn8060(m, cm, Fk, bE)
	a = m.M
	Fl = -64
	Fm = bF - Fl
	qE = Fj + Fl
	if uint32(Fk) < uint32(qE) {
		bF = Fm
		Fj = qE
		goto qh
	}
	qG = Fm
	hZ = qE
	goto aG
qg:
	qG = eq
	hZ = 64
	goto aG
eQ:
	base.MemoryCopy(m, Fp+qH, qG, hZ)
	goto eR
eS:
	jP = d + 52
	Fq = 128 - jO
	if uint32(Fq) < uint32(s) {
		goto qi
	}
	fQ = s
qj:
	if fQ != 0 {
		goto qk
	}
ql:
	qK = fQ + jO
	*(*int32)(unsafe.Add(a, uint32(bG)+40)) = qK
	if uint32(qK) < 65 {
		goto b8
	}
	Fr = qK & -64
	Fn8060(m, jP, Fr, bG)
	a = m.M
	W9 = *(*int32)(unsafe.Add(a, uint32(bG)+40))
	qL = W9 & 63
	*(*int32)(unsafe.Add(a, uint32(bG)+40)) = qL
	if qL == 0 {
		goto b8
	}
	base.MemoryCopy(m, jP, jP+Fr, qL)
b8:
	es = y + fQ
	et = s - fQ
	goto eT
qi:
	fQ = Fq
	goto qj
qk:
	base.MemoryCopy(m, jO+jP, y, fQ)
	goto ql
eU:
	if es&3 == 0 {
		Fw = et & -64
		Fn8060(m, es, Fw, bG)
		a = m.M
		Fx = es + Fw
		qN = et & 63
		goto eV
	}
	if et == 64 {
		goto qm
	}
	cn = d + 52
	bH = es
	Fs = et
qn:
	aeK = *(*int64)(unsafe.Add(a, uint32(bH)+56))
	*(*int64)(unsafe.Add(a, uint32(cn)+56)) = aeK
	aeL = *(*int64)(unsafe.Add(a, uint32(bH)+48))
	*(*int64)(unsafe.Add(a, uint32(cn)+48)) = aeL
	aeM = *(*int64)(unsafe.Add(a, uint32(bH)+40))
	*(*int64)(unsafe.Add(a, uint32(cn)+40)) = aeM
	aeN = *(*int64)(unsafe.Add(a, uint32(bH)+32))
	*(*int64)(unsafe.Add(a, uint32(cn)+32)) = aeN
	aeO = *(*int64)(unsafe.Add(a, uint32(bH)+24))
	*(*int64)(unsafe.Add(a, uint32(cn)+24)) = aeO
	aeP = *(*int64)(unsafe.Add(a, uint32(bH)+16))
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = aeP
	aeQ = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = aeQ
	aeR = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(cn))) = aeR
	Ft = 64
	Fn8060(m, cn, Ft, bG)
	a = m.M
	Fu = -64
	Fv = bH - Fu
	qM = Fs + Fu
	if uint32(Ft) < uint32(qM) {
		bH = Fv
		Fs = qM
		goto qn
	}
	qO = Fv
	h0 = qM
	goto aI
qm:
	qO = es
	h0 = 64
	goto aI
eX:
	base.MemoryCopy(m, Fy+qP, qO, h0)
	goto eY
eZ:
	jS = d + 52
	Fz = 128 - jR
	if uint32(Fz) < uint32(i) {
		goto qo
	}
	fR = i
qp:
	if fR != 0 {
		goto qq
	}
qr:
	qS = fR + jR
	*(*int32)(unsafe.Add(a, uint32(bI)+40)) = qS
	if uint32(qS) < 65 {
		goto b9
	}
	FA = qS & -64
	Fn8060(m, jS, FA, bI)
	a = m.M
	Xa = *(*int32)(unsafe.Add(a, uint32(bI)+40))
	qT = Xa & 63
	*(*int32)(unsafe.Add(a, uint32(bI)+40)) = qT
	if qT == 0 {
		goto b9
	}
	base.MemoryCopy(m, jS, jS+FA, qT)
b9:
	eu = N + fR
	ev = i - fR
	goto e0
qo:
	fR = Fz
	goto qp
qq:
	base.MemoryCopy(m, jR+jS, N, fR)
	goto qr
e1:
	if eu&3 == 0 {
		FF = ev & -64
		Fn8060(m, eu, FF, bI)
		a = m.M
		FG = eu + FF
		qV = ev & 63
		goto e2
	}
	if ev == 64 {
		goto qs
	}
	co = d + 52
	bJ = eu
	FB = ev
qt:
	aeS = *(*int64)(unsafe.Add(a, uint32(bJ)+56))
	*(*int64)(unsafe.Add(a, uint32(co)+56)) = aeS
	aeT = *(*int64)(unsafe.Add(a, uint32(bJ)+48))
	*(*int64)(unsafe.Add(a, uint32(co)+48)) = aeT
	aeU = *(*int64)(unsafe.Add(a, uint32(bJ)+40))
	*(*int64)(unsafe.Add(a, uint32(co)+40)) = aeU
	aeV = *(*int64)(unsafe.Add(a, uint32(bJ)+32))
	*(*int64)(unsafe.Add(a, uint32(co)+32)) = aeV
	aeW = *(*int64)(unsafe.Add(a, uint32(bJ)+24))
	*(*int64)(unsafe.Add(a, uint32(co)+24)) = aeW
	aeX = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	*(*int64)(unsafe.Add(a, uint32(co)+16)) = aeX
	aeY = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = aeY
	aeZ = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(co))) = aeZ
	FC = 64
	Fn8060(m, co, FC, bI)
	a = m.M
	FD = -64
	FE = bJ - FD
	qU = FB + FD
	if uint32(FC) < uint32(qU) {
		bJ = FE
		FB = qU
		goto qt
	}
	qW = FE
	h1 = qU
	goto aK
qs:
	qW = eu
	h1 = 64
	goto aK
e4:
	base.MemoryCopy(m, FH+qX, qW, h1)
	goto e5
e6:
	FK = FJ + 1
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = FK
	jV = FK
	goto e7
e8:
	jW = FL
	goto e9
fa:
	base.MemoryCopy(m, q0+jU, int32(23090320), FM)
	goto fb
fc:
	FU = i
qu:
	jX = 32
	bK = d + 180
	jY = *(*int32)(unsafe.Add(a, uint32(bK)+40))
	if jY != 0 {
		goto qv
	}
	ex = f
	ey = jX
qw:
	if 64 <= uint32(ey) {
		goto qx
	}
	F2 = ex
	rc = ey
qy:
	if rc == 0 {
		goto qz
	}
	rd = F2
	h2 = rc
ca:
	re = d + 224
	F3 = *(*int32)(unsafe.Add(a, uint32(bK)+40))
	if h2 != 0 {
		goto qA
	}
qB:
	rf = h2 + F3
	if uint32(rf) < 64 {
		rg = rf
		goto cb
	}
	Fn8060(m, re, 64, bK)
	a = m.M
	j0 = rf + -64
	if j0 == 0 {
		rg = j0
		goto cb
	}
	base.MemoryCopy(m, re, d+288, j0)
	rg = j0
cb:
	*(*int32)(unsafe.Add(a, uint32(bK)+40)) = rg
qz:
	F4 = 32
	fT = FU - F4
	if uint32(F4) < uint32(fT) {
		FU = fT
		goto qu
	}
	bM = d + 180
	j1 = *(*int32)(unsafe.Add(a, uint32(bM)+40))
	if j1 != 0 {
		goto qC
	}
	ez = f
	eA = fT
qD:
	if 64 <= uint32(eA) {
		goto qE
	}
	Gc = ez
	rk = eA
qF:
	if rk == 0 {
		goto qG
	}
	rl = Gc
	h3 = rk
cc:
	rm = d + 224
	Gd = *(*int32)(unsafe.Add(a, uint32(bM)+40))
	if h3 != 0 {
		goto qH
	}
qI:
	rn = h3 + Gd
	if uint32(rn) < 64 {
		ro = rn
		goto cd
	}
	Fn8060(m, rm, 64, bM)
	a = m.M
	j3 = rn + -64
	if j3 == 0 {
		ro = j3
		goto cd
	}
	base.MemoryCopy(m, rm, d+288, j3)
	ro = j3
cd:
	*(*int32)(unsafe.Add(a, uint32(bM)+40)) = ro
qG:
	goto aO
qv:
	jZ = d + 224
	FV = 128 - jY
	if uint32(FV) < uint32(jX) {
		goto qJ
	}
	fS = jX
qK:
	if fS != 0 {
		goto qL
	}
qM:
	q9 = fS + jY
	*(*int32)(unsafe.Add(a, uint32(bK)+40)) = q9
	if uint32(q9) < 65 {
		goto ce
	}
	FW = q9 & -64
	Fn8060(m, jZ, FW, bK)
	a = m.M
	Xb = *(*int32)(unsafe.Add(a, uint32(bK)+40))
	ra = Xb & 63
	*(*int32)(unsafe.Add(a, uint32(bK)+40)) = ra
	if ra == 0 {
		goto ce
	}
	base.MemoryCopy(m, jZ, jZ+FW, ra)
ce:
	ex = f + fS
	ey = jX - fS
	goto qw
qJ:
	fS = FV
	goto qK
qL:
	base.MemoryCopy(m, jY+jZ, f, fS)
	goto qM
qx:
	if ex&3 == 0 {
		F1 = ey & -64
		Fn8060(m, ex, F1, bK)
		a = m.M
		F2 = ex + F1
		rc = ey & 63
		goto qy
	}
	if ey == 64 {
		goto qN
	}
	cp = d + 224
	bL = ex
	FX = ey
qO:
	ae0 = *(*int64)(unsafe.Add(a, uint32(bL)+56))
	*(*int64)(unsafe.Add(a, uint32(cp)+56)) = ae0
	ae1 = *(*int64)(unsafe.Add(a, uint32(bL)+48))
	*(*int64)(unsafe.Add(a, uint32(cp)+48)) = ae1
	ae2 = *(*int64)(unsafe.Add(a, uint32(bL)+40))
	*(*int64)(unsafe.Add(a, uint32(cp)+40)) = ae2
	ae3 = *(*int64)(unsafe.Add(a, uint32(bL)+32))
	*(*int64)(unsafe.Add(a, uint32(cp)+32)) = ae3
	ae4 = *(*int64)(unsafe.Add(a, uint32(bL)+24))
	*(*int64)(unsafe.Add(a, uint32(cp)+24)) = ae4
	ae5 = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = ae5
	ae6 = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = ae6
	ae7 = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(cp))) = ae7
	FY = 64
	Fn8060(m, cp, FY, bK)
	a = m.M
	FZ = -64
	F0 = bL - FZ
	rb = FX + FZ
	if uint32(FY) < uint32(rb) {
		bL = F0
		FX = rb
		goto qO
	}
	rd = F0
	h2 = rb
	goto ca
qN:
	rd = ex
	h2 = 64
	goto ca
qA:
	base.MemoryCopy(m, F3+re, rd, h2)
	goto qB
qC:
	j2 = d + 224
	F5 = 128 - j1
	if uint32(F5) < uint32(fT) {
		goto qP
	}
	fU = fT
qQ:
	if fU != 0 {
		goto qR
	}
qS:
	rh = fU + j1
	*(*int32)(unsafe.Add(a, uint32(bM)+40)) = rh
	if uint32(rh) < 65 {
		goto cf
	}
	F6 = rh & -64
	Fn8060(m, j2, F6, bM)
	a = m.M
	Xc = *(*int32)(unsafe.Add(a, uint32(bM)+40))
	ri = Xc & 63
	*(*int32)(unsafe.Add(a, uint32(bM)+40)) = ri
	if ri == 0 {
		goto cf
	}
	base.MemoryCopy(m, j2, j2+F6, ri)
cf:
	ez = f + fU
	eA = fT - fU
	goto qD
qP:
	fU = F5
	goto qQ
qR:
	base.MemoryCopy(m, j1+j2, f, fU)
	goto qS
qE:
	if ez&3 == 0 {
		Gb = eA & -64
		Fn8060(m, ez, Gb, bM)
		a = m.M
		Gc = ez + Gb
		rk = eA & 63
		goto qF
	}
	if eA == 64 {
		goto qT
	}
	cq = d + 224
	bN = ez
	F7 = eA
qU:
	ae8 = *(*int64)(unsafe.Add(a, uint32(bN)+56))
	*(*int64)(unsafe.Add(a, uint32(cq)+56)) = ae8
	ae9 = *(*int64)(unsafe.Add(a, uint32(bN)+48))
	*(*int64)(unsafe.Add(a, uint32(cq)+48)) = ae9
	afa = *(*int64)(unsafe.Add(a, uint32(bN)+40))
	*(*int64)(unsafe.Add(a, uint32(cq)+40)) = afa
	afb = *(*int64)(unsafe.Add(a, uint32(bN)+32))
	*(*int64)(unsafe.Add(a, uint32(cq)+32)) = afb
	afc = *(*int64)(unsafe.Add(a, uint32(bN)+24))
	*(*int64)(unsafe.Add(a, uint32(cq)+24)) = afc
	afd = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	*(*int64)(unsafe.Add(a, uint32(cq)+16)) = afd
	afe = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = afe
	aff = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(cq))) = aff
	F8 = 64
	Fn8060(m, cq, F8, bM)
	a = m.M
	F9 = -64
	Ga = bN - F9
	rj = F7 + F9
	if uint32(F8) < uint32(rj) {
		bN = Ga
		F7 = rj
		goto qU
	}
	rl = Ga
	h3 = rj
	goto cc
qT:
	rl = ez
	h3 = 64
	goto cc
qH:
	base.MemoryCopy(m, Gd+rm, rl, h3)
	goto qI
fd:
	j5 = d + 224
	Ge = 128 - j4
	if uint32(Ge) < uint32(i) {
		goto qV
	}
	fV = i
qW:
	if fV != 0 {
		goto qX
	}
qY:
	rp = fV + j4
	*(*int32)(unsafe.Add(a, uint32(bO)+40)) = rp
	if uint32(rp) < 65 {
		goto cg
	}
	Gf = rp & -64
	Fn8060(m, j5, Gf, bO)
	a = m.M
	Xd = *(*int32)(unsafe.Add(a, uint32(bO)+40))
	rq = Xd & 63
	*(*int32)(unsafe.Add(a, uint32(bO)+40)) = rq
	if rq == 0 {
		goto cg
	}
	base.MemoryCopy(m, j5, j5+Gf, rq)
cg:
	eB = f + fV
	eC = i - fV
	goto fe
qV:
	fV = Ge
	goto qW
qX:
	base.MemoryCopy(m, j4+j5, f, fV)
	goto qY
ff:
	if eB&3 == 0 {
		Gk = eC & -64
		Fn8060(m, eB, Gk, bO)
		a = m.M
		Gl = eB + Gk
		rs = eC & 63
		goto fg
	}
	if eC == 64 {
		goto qZ
	}
	cr = d + 224
	bP = eB
	Gg = eC
q0:
	afg = *(*int64)(unsafe.Add(a, uint32(bP)+56))
	*(*int64)(unsafe.Add(a, uint32(cr)+56)) = afg
	afh = *(*int64)(unsafe.Add(a, uint32(bP)+48))
	*(*int64)(unsafe.Add(a, uint32(cr)+48)) = afh
	afi = *(*int64)(unsafe.Add(a, uint32(bP)+40))
	*(*int64)(unsafe.Add(a, uint32(cr)+40)) = afi
	afj = *(*int64)(unsafe.Add(a, uint32(bP)+32))
	*(*int64)(unsafe.Add(a, uint32(cr)+32)) = afj
	afk = *(*int64)(unsafe.Add(a, uint32(bP)+24))
	*(*int64)(unsafe.Add(a, uint32(cr)+24)) = afk
	afl = *(*int64)(unsafe.Add(a, uint32(bP)+16))
	*(*int64)(unsafe.Add(a, uint32(cr)+16)) = afl
	afm = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = afm
	afn = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(cr))) = afn
	Gh = 64
	Fn8060(m, cr, Gh, bO)
	a = m.M
	Gi = -64
	Gj = bP - Gi
	rr = Gg + Gi
	if uint32(Gh) < uint32(rr) {
		bP = Gj
		Gg = rr
		goto q0
	}
	rt = Gj
	h4 = rr
	goto aM
qZ:
	rt = eB
	h4 = 64
	goto aM
fi:
	base.MemoryCopy(m, Gm+ru, rt, h4)
	goto fj
pJ:
	j7 = 32
	bQ = d + 180
	j8 = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	if j8 != 0 {
		goto q1
	}
	eD = f
	eE = j7
q2:
	if 64 <= uint32(eE) {
		goto q3
	}
	Gu = eD
	rB = eE
q4:
	if rB == 0 {
		goto q5
	}
	rC = Gu
	h5 = rB
ch:
	rD = d + 224
	Gv = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	if h5 != 0 {
		goto q6
	}
q7:
	rE = h5 + Gv
	if uint32(rE) < 64 {
		rF = rE
		goto ci
	}
	Fn8060(m, rD, 64, bQ)
	a = m.M
	ka = rE + -64
	if ka == 0 {
		rF = ka
		goto ci
	}
	base.MemoryCopy(m, rD, d+288, ka)
	rF = ka
ci:
	*(*int32)(unsafe.Add(a, uint32(bQ)+40)) = rF
q5:
	goto b2
q1:
	j9 = d + 224
	Gn = 128 - j8
	if uint32(Gn) < uint32(j7) {
		goto q8
	}
	fW = j7
q9:
	if fW != 0 {
		goto ra
	}
rb:
	ry = fW + j8
	*(*int32)(unsafe.Add(a, uint32(bQ)+40)) = ry
	if uint32(ry) < 65 {
		goto cj
	}
	Go = ry & -64
	Fn8060(m, j9, Go, bQ)
	a = m.M
	Xe = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	rz = Xe & 63
	*(*int32)(unsafe.Add(a, uint32(bQ)+40)) = rz
	if rz == 0 {
		goto cj
	}
	base.MemoryCopy(m, j9, j9+Go, rz)
cj:
	eD = f + fW
	eE = j7 - fW
	goto q2
q8:
	fW = Gn
	goto q9
ra:
	base.MemoryCopy(m, j8+j9, f, fW)
	goto rb
q3:
	if eD&3 == 0 {
		Gt = eE & -64
		Fn8060(m, eD, Gt, bQ)
		a = m.M
		Gu = eD + Gt
		rB = eE & 63
		goto q4
	}
	if eE == 64 {
		goto rc
	}
	cs = d + 224
	bR = eD
	Gp = eE
rd:
	afo = *(*int64)(unsafe.Add(a, uint32(bR)+56))
	*(*int64)(unsafe.Add(a, uint32(cs)+56)) = afo
	afp = *(*int64)(unsafe.Add(a, uint32(bR)+48))
	*(*int64)(unsafe.Add(a, uint32(cs)+48)) = afp
	afq = *(*int64)(unsafe.Add(a, uint32(bR)+40))
	*(*int64)(unsafe.Add(a, uint32(cs)+40)) = afq
	afr = *(*int64)(unsafe.Add(a, uint32(bR)+32))
	*(*int64)(unsafe.Add(a, uint32(cs)+32)) = afr
	afs = *(*int64)(unsafe.Add(a, uint32(bR)+24))
	*(*int64)(unsafe.Add(a, uint32(cs)+24)) = afs
	aft = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	*(*int64)(unsafe.Add(a, uint32(cs)+16)) = aft
	afu = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = afu
	afv = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(cs))) = afv
	Gq = 64
	Fn8060(m, cs, Gq, bQ)
	a = m.M
	Gr = -64
	Gs = bR - Gr
	rA = Gp + Gr
	if uint32(Gq) < uint32(rA) {
		bR = Gs
		Gp = rA
		goto rd
	}
	rC = Gs
	h5 = rA
	goto ch
rc:
	rC = eD
	h5 = 64
	goto ch
q6:
	base.MemoryCopy(m, Gv+rD, rC, h5)
	goto q7
pK:
	kc = d + 224
	Gw = 128 - kb
	if uint32(Gw) < uint32(i) {
		goto re
	}
	fX = i
rf:
	if fX != 0 {
		goto rg
	}
rh:
	rG = fX + kb
	*(*int32)(unsafe.Add(a, uint32(bS)+40)) = rG
	if uint32(rG) < 65 {
		goto ck
	}
	Gx = rG & -64
	Fn8060(m, kc, Gx, bS)
	a = m.M
	Xf = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	rH = Xf & 63
	*(*int32)(unsafe.Add(a, uint32(bS)+40)) = rH
	if rH == 0 {
		goto ck
	}
	base.MemoryCopy(m, kc, kc+Gx, rH)
ck:
	eF = N + fX
	eG = i - fX
	goto pL
re:
	fX = Gw
	goto rf
rg:
	base.MemoryCopy(m, kb+kc, N, fX)
	goto rh
pM:
	if eF&3 == 0 {
		GC = eG & -64
		Fn8060(m, eF, GC, bS)
		a = m.M
		GD = eF + GC
		rJ = eG & 63
		goto pN
	}
	if eG == 64 {
		goto ri
	}
	ct = d + 224
	bT = eF
	Gy = eG
rj:
	afw = *(*int64)(unsafe.Add(a, uint32(bT)+56))
	*(*int64)(unsafe.Add(a, uint32(ct)+56)) = afw
	afx = *(*int64)(unsafe.Add(a, uint32(bT)+48))
	*(*int64)(unsafe.Add(a, uint32(ct)+48)) = afx
	afy = *(*int64)(unsafe.Add(a, uint32(bT)+40))
	*(*int64)(unsafe.Add(a, uint32(ct)+40)) = afy
	afz = *(*int64)(unsafe.Add(a, uint32(bT)+32))
	*(*int64)(unsafe.Add(a, uint32(ct)+32)) = afz
	afA = *(*int64)(unsafe.Add(a, uint32(bT)+24))
	*(*int64)(unsafe.Add(a, uint32(ct)+24)) = afA
	afB = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	*(*int64)(unsafe.Add(a, uint32(ct)+16)) = afB
	afC = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	*(*int64)(unsafe.Add(a, uint32(ct)+8)) = afC
	afD = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = afD
	Gz = 64
	Fn8060(m, ct, Gz, bS)
	a = m.M
	GA = -64
	GB = bT - GA
	rI = Gy + GA
	if uint32(Gz) < uint32(rI) {
		bT = GB
		Gy = rI
		goto rj
	}
	rK = GB
	h6 = rI
	goto b3
ri:
	rK = eF
	h6 = 64
	goto b3
pO:
	base.MemoryCopy(m, GE+rL, rK, h6)
	goto pP
fl:
	GJ = GI + 1
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = GJ
	kf = GJ
	goto fm
fn:
	kg = GK
	goto fo
fp:
	base.MemoryCopy(m, rO+ke, int32(23090320), GL)
	goto fq
fr:
	GU = i
rk:
	bU = d + 8
	kh = *(*int32)(unsafe.Add(a, uint32(bU)+40))
	if kh != 0 {
		goto rl
	}
	eI = N
	eJ = i
rm:
	if 64 <= uint32(eJ) {
		goto rn
	}
	G3 = eI
	r0 = eJ
ro:
	if r0 == 0 {
		goto rp
	}
	r1 = G3
	h7 = r0
cl:
	r2 = d + 52
	G4 = *(*int32)(unsafe.Add(a, uint32(bU)+40))
	if h7 != 0 {
		goto rq
	}
rr:
	r3 = h7 + G4
	if uint32(r3) < 64 {
		r4 = r3
		goto cm
	}
	Fn8060(m, r2, 64, bU)
	a = m.M
	kj = r3 + -64
	if kj == 0 {
		r4 = kj
		goto cm
	}
	base.MemoryCopy(m, r2, d+116, kj)
	r4 = kj
cm:
	*(*int32)(unsafe.Add(a, uint32(bU)+40)) = r4
rp:
	G5 = GU - 1
	if G5 != 0 {
		GU = G5
		goto rk
	}
	goto fs
rl:
	ki = d + 52
	GV = 128 - kh
	if uint32(GV) < uint32(i) {
		goto rs
	}
	fY = i
rt:
	if fY != 0 {
		goto ru
	}
rv:
	rX = fY + kh
	*(*int32)(unsafe.Add(a, uint32(bU)+40)) = rX
	if uint32(rX) < 65 {
		goto cn
	}
	GW = rX & -64
	Fn8060(m, ki, GW, bU)
	a = m.M
	Xg = *(*int32)(unsafe.Add(a, uint32(bU)+40))
	rY = Xg & 63
	*(*int32)(unsafe.Add(a, uint32(bU)+40)) = rY
	if rY == 0 {
		goto cn
	}
	base.MemoryCopy(m, ki, ki+GW, rY)
cn:
	eI = N + fY
	eJ = i - fY
	goto rm
rs:
	fY = GV
	goto rt
ru:
	base.MemoryCopy(m, kh+ki, N, fY)
	goto rv
rn:
	if eI&3 == 0 {
		G2 = eJ & -64
		Fn8060(m, eI, G2, bU)
		a = m.M
		G3 = eI + G2
		r0 = eJ & 63
		goto ro
	}
	if eJ == 64 {
		goto rw
	}
	cu = d + 52
	bV = eI
	GX = eJ
rx:
	afE = *(*int64)(unsafe.Add(a, uint32(bV)+56))
	*(*int64)(unsafe.Add(a, uint32(cu)+56)) = afE
	afF = *(*int64)(unsafe.Add(a, uint32(bV)+48))
	*(*int64)(unsafe.Add(a, uint32(cu)+48)) = afF
	afG = *(*int64)(unsafe.Add(a, uint32(bV)+40))
	*(*int64)(unsafe.Add(a, uint32(cu)+40)) = afG
	afH = *(*int64)(unsafe.Add(a, uint32(bV)+32))
	*(*int64)(unsafe.Add(a, uint32(cu)+32)) = afH
	afI = *(*int64)(unsafe.Add(a, uint32(bV)+24))
	*(*int64)(unsafe.Add(a, uint32(cu)+24)) = afI
	afJ = *(*int64)(unsafe.Add(a, uint32(bV)+16))
	*(*int64)(unsafe.Add(a, uint32(cu)+16)) = afJ
	afK = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	*(*int64)(unsafe.Add(a, uint32(cu)+8)) = afK
	afL = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(cu))) = afL
	GY = 64
	Fn8060(m, cu, GY, bU)
	a = m.M
	GZ = -64
	G1 = bV - GZ
	rZ = GX + GZ
	if uint32(GY) < uint32(rZ) {
		bV = G1
		GX = rZ
		goto rx
	}
	r1 = G1
	h7 = rZ
	goto cl
rw:
	r1 = eI
	h7 = 64
	goto cl
rq:
	base.MemoryCopy(m, G4+r2, r1, h7)
	goto rr
ft:
	G8 = G7 + 1
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = G8
	kl = G8
	goto fu
fv:
	km = G9
	goto fw
fx:
	base.MemoryCopy(m, r5+kk, int32(23090320), Ha)
	goto fy
fz:
	Xh = Fn9490(m, i)
	a = m.M
	Xi = m.ExcPending
	if Xi != 0 {
		goto a
	}
	Hi = qj
	se = Xh
	goto fB
fD:
	base.MemoryCopy(m, Hm, x, sg)
	goto fE
fG:
	ko = d + 52
	Hq = 128 - kn
	if uint32(Hq) < uint32(s) {
		goto ry
	}
	f1 = s
rz:
	if f1 != 0 {
		goto rA
	}
rB:
	sh = f1 + kn
	*(*int32)(unsafe.Add(a, uint32(bW)+40)) = sh
	if uint32(sh) < 65 {
		goto co
	}
	Hr = sh & -64
	Fn8060(m, ko, Hr, bW)
	a = m.M
	Xj = *(*int32)(unsafe.Add(a, uint32(bW)+40))
	si = Xj & 63
	*(*int32)(unsafe.Add(a, uint32(bW)+40)) = si
	if si == 0 {
		goto co
	}
	base.MemoryCopy(m, ko, ko+Hr, si)
co:
	eL = y + f1
	eM = s - f1
	goto fH
ry:
	f1 = Hq
	goto rz
rA:
	base.MemoryCopy(m, kn+ko, y, f1)
	goto rB
fI:
	if eL&3 == 0 {
		Hw = eM & -64
		Fn8060(m, eL, Hw, bW)
		a = m.M
		Hx = eL + Hw
		sk = eM & 63
		goto fJ
	}
	if eM == 64 {
		goto rC
	}
	cv = d + 52
	bX = eL
	Hs = eM
rD:
	afQ = *(*int64)(unsafe.Add(a, uint32(bX)+56))
	*(*int64)(unsafe.Add(a, uint32(cv)+56)) = afQ
	afR = *(*int64)(unsafe.Add(a, uint32(bX)+48))
	*(*int64)(unsafe.Add(a, uint32(cv)+48)) = afR
	afS = *(*int64)(unsafe.Add(a, uint32(bX)+40))
	*(*int64)(unsafe.Add(a, uint32(cv)+40)) = afS
	afT = *(*int64)(unsafe.Add(a, uint32(bX)+32))
	*(*int64)(unsafe.Add(a, uint32(cv)+32)) = afT
	afU = *(*int64)(unsafe.Add(a, uint32(bX)+24))
	*(*int64)(unsafe.Add(a, uint32(cv)+24)) = afU
	afV = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	*(*int64)(unsafe.Add(a, uint32(cv)+16)) = afV
	afW = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = afW
	afX = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = afX
	Ht = 64
	Fn8060(m, cv, Ht, bW)
	a = m.M
	Hu = -64
	Hv = bX - Hu
	sj = Hs + Hu
	if uint32(Ht) < uint32(sj) {
		bX = Hv
		Hs = sj
		goto rD
	}
	sl = Hv
	h8 = sj
	goto aP
rC:
	sl = eL
	h8 = 64
	goto aP
fL:
	base.MemoryCopy(m, Hy+sm, sl, h8)
	goto fM
fN:
	HC = HB + 1
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = HC
	kr = HC
	goto fO
fP:
	ks = HD
	goto fQ
fR:
	base.MemoryCopy(m, sp+kq, int32(23090320), HE)
	goto fS
fT:
	base.MemoryCopy(m, f2, x, s)
	goto fU
fV:
	eO = 0
rE:
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(d)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(d)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+212)) = 0
	HM = 3
	Xl = base.I32_div_u_s(eO, HM)
	Xm = base.I32_div_u_s(eO, int32(7))
	HN = eO & 1
	if HN != 0 {
		goto rF
	}
	kw = 32
	b0 = d + 180
	kx = *(*int32)(unsafe.Add(a, uint32(b0)+40))
	if kx != 0 {
		goto rG
	}
	eR = f
	eS = kw
rH:
	if 64 <= uint32(eS) {
		goto rI
	}
	H4 = eR
	sJ = eS
rJ:
	if sJ == 0 {
		goto cp
	}
	sK = H4
	ia = sJ
cq:
	sL = d + 224
	H5 = *(*int32)(unsafe.Add(a, uint32(b0)+40))
	if ia != 0 {
		goto rK
	}
rL:
	sM = ia + H5
	if uint32(sM) < 64 {
		sN = sM
		goto cr
	}
	Fn8060(m, sL, 64, b0)
	a = m.M
	kz = sM + -64
	if kz == 0 {
		sN = kz
		goto cr
	}
	base.MemoryCopy(m, sL, d+288, kz)
	sN = kz
cr:
	*(*int32)(unsafe.Add(a, uint32(b0)+40)) = sN
cp:
	if eO != Xl*HM {
		goto rM
	}
rN:
	if eO != Xm*7 {
		goto rO
	}
rP:
	if HN != 0 {
		goto rQ
	}
	b8 = d + 180
	kK = *(*int32)(unsafe.Add(a, uint32(b8)+40))
	if kK != 0 {
		goto rR
	}
	eZ = ae
	e0 = i
rS:
	if 64 <= uint32(e0) {
		goto rT
	}
	IE = eZ
	tf = e0
rU:
	if tf == 0 {
		goto cs
	}
	tg = IE
	ie = tf
ct:
	th = d + 224
	IF = *(*int32)(unsafe.Add(a, uint32(b8)+40))
	if ie != 0 {
		goto rV
	}
rW:
	ti = ie + IF
	if uint32(ti) < 64 {
		tj = ti
		goto cu
	}
	Fn8060(m, th, 64, b8)
	a = m.M
	kM = ti + -64
	if kM == 0 {
		tj = kM
		goto cu
	}
	base.MemoryCopy(m, th, d+288, kM)
	tj = kM
cu:
	*(*int32)(unsafe.Add(a, uint32(b8)+40)) = tj
cs:
	W = d + 180
	IG = *(*int32)(unsafe.Add(a, uint32(W)+32))
	kN = *(*int32)(unsafe.Add(a, uint32(W)+40))
	e1 = IG + kN
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = e1
	IH = *(*int32)(unsafe.Add(a, uint32(W)+36))
	if uint32(e1) < uint32(IG) {
		goto rX
	}
	kO = IH
rY:
	tk = d + 224
	IJ = 56
	if uint32(kN) < uint32(IJ) {
		goto rZ
	}
	kP = 120
r0:
	IK = kP - kN
	if IK != 0 {
		goto r1
	}
r2:
	IL = tk + kP
	IM = 5
	IN = 65280
	IO = 11
	IP = 16711680
	*(*int32)(unsafe.Add(a, uint32(IL)+4)) = int32(uint32(e1)>>21)&255 | (int32(uint32(e1)>>(uint(IM)%32))&IN | (e1<<(uint(IO)%32)&IP | e1<<27))
	IQ = kO << 3
	IR = 24
	*(*int32)(unsafe.Add(a, uint32(IL))) = int32(uint32(kO)>>(uint(IM)%32))&IN | (kO<<(uint(IO)%32)&IP | (IQ|int32(uint32(e1)>>29))<<(uint(IR)%32)) | int32(uint32(IQ)>>(uint(IR)%32))
	F = 8
	Fn8060(m, tk, kP+F, W)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(W)))
	c7 = 16
	c8 = -16711936
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32((tl^base.I32_rotr(tl, c7))&c8)>>(uint(F)%32)) ^ base.I32_rotr(tl, F)
	tm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32((tm^base.I32_rotr(tm, c7))&c8)>>(uint(F)%32)) ^ base.I32_rotr(tm, F)
	tn = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(uint32((tn^base.I32_rotr(tn, c7))&c8)>>(uint(F)%32)) ^ base.I32_rotr(tn, F)
	to = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32((to^base.I32_rotr(to, c7))&c8)>>(uint(F)%32)) ^ base.I32_rotr(to, F)
	tp = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = int32(uint32((tp^base.I32_rotr(tp, c7))&c8)>>(uint(F)%32)) ^ base.I32_rotr(tp, F)
	tq = *(*int32)(unsafe.Add(a, uint32(W)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = int32(uint32((tq^base.I32_rotr(tq, c7))&c8)>>(uint(F)%32)) ^ base.I32_rotr(tq, F)
	tr = *(*int32)(unsafe.Add(a, uint32(W)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = int32(uint32((tr^base.I32_rotr(tr, c7))&c8)>>(uint(F)%32)) ^ base.I32_rotr(tr, F)
	ts = *(*int32)(unsafe.Add(a, uint32(W)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = int32(uint32((ts^base.I32_rotr(ts, c7))&c8)>>(uint(F)%32)) ^ base.I32_rotr(ts, F)
	IS = eO + 1
	if jB != IS {
		eO = IS
		goto rE
	}
	goto fW
rF:
	bY = d + 180
	kt = *(*int32)(unsafe.Add(a, uint32(bY)+40))
	if kt != 0 {
		goto r3
	}
	eP = ae
	eQ = i
r4:
	if 64 <= uint32(eQ) {
		goto r5
	}
	HV = eP
	sB = eQ
r6:
	if sB == 0 {
		goto r7
	}
	sC = HV
	h9 = sB
cv:
	sD = d + 224
	HW = *(*int32)(unsafe.Add(a, uint32(bY)+40))
	if h9 != 0 {
		goto r8
	}
r9:
	sE = h9 + HW
	if uint32(sE) < 64 {
		sF = sE
		goto cw
	}
	Fn8060(m, sD, 64, bY)
	a = m.M
	kv = sE + -64
	if kv == 0 {
		sF = kv
		goto cw
	}
	base.MemoryCopy(m, sD, d+288, kv)
	sF = kv
cw:
	*(*int32)(unsafe.Add(a, uint32(bY)+40)) = sF
r7:
	goto cp
r3:
	ku = d + 224
	HO = 128 - kt
	if uint32(HO) < uint32(i) {
		goto sa
	}
	f3 = i
sb:
	if f3 != 0 {
		goto sc
	}
sd:
	sy = f3 + kt
	*(*int32)(unsafe.Add(a, uint32(bY)+40)) = sy
	if uint32(sy) < 65 {
		goto cx
	}
	HP = sy & -64
	Fn8060(m, ku, HP, bY)
	a = m.M
	Xn = *(*int32)(unsafe.Add(a, uint32(bY)+40))
	sz = Xn & 63
	*(*int32)(unsafe.Add(a, uint32(bY)+40)) = sz
	if sz == 0 {
		goto cx
	}
	base.MemoryCopy(m, ku, ku+HP, sz)
cx:
	eP = ae + f3
	eQ = i - f3
	goto r4
sa:
	f3 = HO
	goto sb
sc:
	base.MemoryCopy(m, kt+ku, ae, f3)
	goto sd
r5:
	if eP&3 == 0 {
		HU = eQ & -64
		Fn8060(m, eP, HU, bY)
		a = m.M
		HV = eP + HU
		sB = eQ & 63
		goto r6
	}
	if eQ == 64 {
		goto se
	}
	cw = d + 224
	bZ = eP
	HQ = eQ
sf:
	afY = *(*int64)(unsafe.Add(a, uint32(bZ)+56))
	*(*int64)(unsafe.Add(a, uint32(cw)+56)) = afY
	afZ = *(*int64)(unsafe.Add(a, uint32(bZ)+48))
	*(*int64)(unsafe.Add(a, uint32(cw)+48)) = afZ
	af0 = *(*int64)(unsafe.Add(a, uint32(bZ)+40))
	*(*int64)(unsafe.Add(a, uint32(cw)+40)) = af0
	af1 = *(*int64)(unsafe.Add(a, uint32(bZ)+32))
	*(*int64)(unsafe.Add(a, uint32(cw)+32)) = af1
	af2 = *(*int64)(unsafe.Add(a, uint32(bZ)+24))
	*(*int64)(unsafe.Add(a, uint32(cw)+24)) = af2
	af3 = *(*int64)(unsafe.Add(a, uint32(bZ)+16))
	*(*int64)(unsafe.Add(a, uint32(cw)+16)) = af3
	af4 = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = af4
	af5 = *(*int64)(unsafe.Add(a, uint32(bZ)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = af5
	HR = 64
	Fn8060(m, cw, HR, bY)
	a = m.M
	HS = -64
	HT = bZ - HS
	sA = HQ + HS
	if uint32(HR) < uint32(sA) {
		bZ = HT
		HQ = sA
		goto sf
	}
	sC = HT
	h9 = sA
	goto cv
se:
	sC = eP
	h9 = 64
	goto cv
r8:
	base.MemoryCopy(m, HW+sD, sC, h9)
	goto r9
rG:
	ky = d + 224
	HX = 128 - kx
	if uint32(HX) < uint32(kw) {
		goto sg
	}
	f4 = kw
sh:
	if f4 != 0 {
		goto si
	}
sj:
	sG = f4 + kx
	*(*int32)(unsafe.Add(a, uint32(b0)+40)) = sG
	if uint32(sG) < 65 {
		goto cy
	}
	HY = sG & -64
	Fn8060(m, ky, HY, b0)
	a = m.M
	Xo = *(*int32)(unsafe.Add(a, uint32(b0)+40))
	sH = Xo & 63
	*(*int32)(unsafe.Add(a, uint32(b0)+40)) = sH
	if sH == 0 {
		goto cy
	}
	base.MemoryCopy(m, ky, ky+HY, sH)
cy:
	eR = f + f4
	eS = kw - f4
	goto rH
sg:
	f4 = HX
	goto sh
si:
	base.MemoryCopy(m, kx+ky, f, f4)
	goto sj
rI:
	if eR&3 == 0 {
		H3 = eS & -64
		Fn8060(m, eR, H3, b0)
		a = m.M
		H4 = eR + H3
		sJ = eS & 63
		goto rJ
	}
	if eS == 64 {
		goto sk
	}
	cx = d + 224
	b1 = eR
	HZ = eS
sl:
	af6 = *(*int64)(unsafe.Add(a, uint32(b1)+56))
	*(*int64)(unsafe.Add(a, uint32(cx)+56)) = af6
	af7 = *(*int64)(unsafe.Add(a, uint32(b1)+48))
	*(*int64)(unsafe.Add(a, uint32(cx)+48)) = af7
	af8 = *(*int64)(unsafe.Add(a, uint32(b1)+40))
	*(*int64)(unsafe.Add(a, uint32(cx)+40)) = af8
	af9 = *(*int64)(unsafe.Add(a, uint32(b1)+32))
	*(*int64)(unsafe.Add(a, uint32(cx)+32)) = af9
	aga = *(*int64)(unsafe.Add(a, uint32(b1)+24))
	*(*int64)(unsafe.Add(a, uint32(cx)+24)) = aga
	agb = *(*int64)(unsafe.Add(a, uint32(b1)+16))
	*(*int64)(unsafe.Add(a, uint32(cx)+16)) = agb
	agc = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = agc
	agd = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(cx))) = agd
	H0 = 64
	Fn8060(m, cx, H0, b0)
	a = m.M
	H1 = -64
	H2 = b1 - H1
	sI = HZ + H1
	if uint32(H0) < uint32(sI) {
		b1 = H2
		HZ = sI
		goto sl
	}
	sK = H2
	ia = sI
	goto cq
sk:
	sK = eR
	ia = 64
	goto cq
rK:
	base.MemoryCopy(m, H5+sL, sK, ia)
	goto rL
rM:
	b2 = d + 180
	kA = *(*int32)(unsafe.Add(a, uint32(b2)+40))
	if kA != 0 {
		goto sm
	}
	eT = f2
	eU = s
sn:
	if 64 <= uint32(eU) {
		goto so
	}
	Id = eT
	sR = eU
sp:
	if sR == 0 {
		goto sq
	}
	sS = Id
	ib = sR
cz:
	sT = d + 224
	Ie = *(*int32)(unsafe.Add(a, uint32(b2)+40))
	if ib != 0 {
		goto sr
	}
ss:
	sU = ib + Ie
	if uint32(sU) < 64 {
		sV = sU
		goto cA
	}
	Fn8060(m, sT, 64, b2)
	a = m.M
	kC = sU + -64
	if kC == 0 {
		sV = kC
		goto cA
	}
	base.MemoryCopy(m, sT, d+288, kC)
	sV = kC
cA:
	*(*int32)(unsafe.Add(a, uint32(b2)+40)) = sV
sq:
	goto rN
sm:
	kB = d + 224
	H6 = 128 - kA
	if uint32(H6) < uint32(s) {
		goto st
	}
	f5 = s
su:
	if f5 != 0 {
		goto sv
	}
sw:
	sO = f5 + kA
	*(*int32)(unsafe.Add(a, uint32(b2)+40)) = sO
	if uint32(sO) < 65 {
		goto cB
	}
	H7 = sO & -64
	Fn8060(m, kB, H7, b2)
	a = m.M
	Xp = *(*int32)(unsafe.Add(a, uint32(b2)+40))
	sP = Xp & 63
	*(*int32)(unsafe.Add(a, uint32(b2)+40)) = sP
	if sP == 0 {
		goto cB
	}
	base.MemoryCopy(m, kB, kB+H7, sP)
cB:
	eT = f2 + f5
	eU = s - f5
	goto sn
st:
	f5 = H6
	goto su
sv:
	base.MemoryCopy(m, kA+kB, f2, f5)
	goto sw
so:
	if eT&3 == 0 {
		Ic = eU & -64
		Fn8060(m, eT, Ic, b2)
		a = m.M
		Id = eT + Ic
		sR = eU & 63
		goto sp
	}
	if eU == 64 {
		goto sx
	}
	cy = d + 224
	b3 = eT
	H8 = eU
sy:
	age = *(*int64)(unsafe.Add(a, uint32(b3)+56))
	*(*int64)(unsafe.Add(a, uint32(cy)+56)) = age
	agf = *(*int64)(unsafe.Add(a, uint32(b3)+48))
	*(*int64)(unsafe.Add(a, uint32(cy)+48)) = agf
	agg = *(*int64)(unsafe.Add(a, uint32(b3)+40))
	*(*int64)(unsafe.Add(a, uint32(cy)+40)) = agg
	agh = *(*int64)(unsafe.Add(a, uint32(b3)+32))
	*(*int64)(unsafe.Add(a, uint32(cy)+32)) = agh
	agi = *(*int64)(unsafe.Add(a, uint32(b3)+24))
	*(*int64)(unsafe.Add(a, uint32(cy)+24)) = agi
	agj = *(*int64)(unsafe.Add(a, uint32(b3)+16))
	*(*int64)(unsafe.Add(a, uint32(cy)+16)) = agj
	agk = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	*(*int64)(unsafe.Add(a, uint32(cy)+8)) = agk
	agl = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(cy))) = agl
	H9 = 64
	Fn8060(m, cy, H9, b2)
	a = m.M
	Ia = -64
	Ib = b3 - Ia
	sQ = H8 + Ia
	if uint32(H9) < uint32(sQ) {
		b3 = Ib
		H8 = sQ
		goto sy
	}
	sS = Ib
	ib = sQ
	goto cz
sx:
	sS = eT
	ib = 64
	goto cz
sr:
	base.MemoryCopy(m, Ie+sT, sS, ib)
	goto ss
rO:
	b4 = d + 180
	kD = *(*int32)(unsafe.Add(a, uint32(b4)+40))
	if kD != 0 {
		goto sz
	}
	eV = ae
	eW = i
sA:
	if 64 <= uint32(eW) {
		goto sB
	}
	Im = eV
	sZ = eW
sC:
	if sZ == 0 {
		goto sD
	}
	s0 = Im
	ic = sZ
cC:
	s1 = d + 224
	In = *(*int32)(unsafe.Add(a, uint32(b4)+40))
	if ic != 0 {
		goto sE
	}
sF:
	s2 = ic + In
	if uint32(s2) < 64 {
		s3 = s2
		goto cD
	}
	Fn8060(m, s1, 64, b4)
	a = m.M
	kF = s2 + -64
	if kF == 0 {
		s3 = kF
		goto cD
	}
	base.MemoryCopy(m, s1, d+288, kF)
	s3 = kF
cD:
	*(*int32)(unsafe.Add(a, uint32(b4)+40)) = s3
sD:
	goto rP
sz:
	kE = d + 224
	If = 128 - kD
	if uint32(If) < uint32(i) {
		goto sG
	}
	f6 = i
sH:
	if f6 != 0 {
		goto sI
	}
sJ:
	sW = f6 + kD
	*(*int32)(unsafe.Add(a, uint32(b4)+40)) = sW
	if uint32(sW) < 65 {
		goto cE
	}
	Ig = sW & -64
	Fn8060(m, kE, Ig, b4)
	a = m.M
	Xq = *(*int32)(unsafe.Add(a, uint32(b4)+40))
	sX = Xq & 63
	*(*int32)(unsafe.Add(a, uint32(b4)+40)) = sX
	if sX == 0 {
		goto cE
	}
	base.MemoryCopy(m, kE, kE+Ig, sX)
cE:
	eV = ae + f6
	eW = i - f6
	goto sA
sG:
	f6 = If
	goto sH
sI:
	base.MemoryCopy(m, kD+kE, ae, f6)
	goto sJ
sB:
	if eV&3 == 0 {
		Il = eW & -64
		Fn8060(m, eV, Il, b4)
		a = m.M
		Im = eV + Il
		sZ = eW & 63
		goto sC
	}
	if eW == 64 {
		goto sK
	}
	cz = d + 224
	b5 = eV
	Ih = eW
sL:
	agm = *(*int64)(unsafe.Add(a, uint32(b5)+56))
	*(*int64)(unsafe.Add(a, uint32(cz)+56)) = agm
	agn = *(*int64)(unsafe.Add(a, uint32(b5)+48))
	*(*int64)(unsafe.Add(a, uint32(cz)+48)) = agn
	ago = *(*int64)(unsafe.Add(a, uint32(b5)+40))
	*(*int64)(unsafe.Add(a, uint32(cz)+40)) = ago
	agp = *(*int64)(unsafe.Add(a, uint32(b5)+32))
	*(*int64)(unsafe.Add(a, uint32(cz)+32)) = agp
	agq = *(*int64)(unsafe.Add(a, uint32(b5)+24))
	*(*int64)(unsafe.Add(a, uint32(cz)+24)) = agq
	agr = *(*int64)(unsafe.Add(a, uint32(b5)+16))
	*(*int64)(unsafe.Add(a, uint32(cz)+16)) = agr
	ags = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = ags
	agt = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(cz))) = agt
	Ii = 64
	Fn8060(m, cz, Ii, b4)
	a = m.M
	Ij = -64
	Ik = b5 - Ij
	sY = Ih + Ij
	if uint32(Ii) < uint32(sY) {
		b5 = Ik
		Ih = sY
		goto sL
	}
	s0 = Ik
	ic = sY
	goto cC
sK:
	s0 = eV
	ic = 64
	goto cC
sE:
	base.MemoryCopy(m, In+s1, s0, ic)
	goto sF
rQ:
	kG = 32
	b6 = d + 180
	kH = *(*int32)(unsafe.Add(a, uint32(b6)+40))
	if kH != 0 {
		goto sM
	}
	eX = f
	eY = kG
sN:
	if 64 <= uint32(eY) {
		goto sO
	}
	Iv = eX
	s7 = eY
sP:
	if s7 == 0 {
		goto sQ
	}
	s8 = Iv
	id = s7
cF:
	s9 = d + 224
	Iw = *(*int32)(unsafe.Add(a, uint32(b6)+40))
	if id != 0 {
		goto sR
	}
sS:
	ta = id + Iw
	if uint32(ta) < 64 {
		tb = ta
		goto cG
	}
	Fn8060(m, s9, 64, b6)
	a = m.M
	kJ = ta + -64
	if kJ == 0 {
		tb = kJ
		goto cG
	}
	base.MemoryCopy(m, s9, d+288, kJ)
	tb = kJ
cG:
	*(*int32)(unsafe.Add(a, uint32(b6)+40)) = tb
sQ:
	goto cs
sM:
	kI = d + 224
	Io = 128 - kH
	if uint32(Io) < uint32(kG) {
		goto sT
	}
	f7 = kG
sU:
	if f7 != 0 {
		goto sV
	}
sW:
	s4 = f7 + kH
	*(*int32)(unsafe.Add(a, uint32(b6)+40)) = s4
	if uint32(s4) < 65 {
		goto cH
	}
	Ip = s4 & -64
	Fn8060(m, kI, Ip, b6)
	a = m.M
	Xr = *(*int32)(unsafe.Add(a, uint32(b6)+40))
	s5 = Xr & 63
	*(*int32)(unsafe.Add(a, uint32(b6)+40)) = s5
	if s5 == 0 {
		goto cH
	}
	base.MemoryCopy(m, kI, kI+Ip, s5)
cH:
	eX = f + f7
	eY = kG - f7
	goto sN
sT:
	f7 = Io
	goto sU
sV:
	base.MemoryCopy(m, kH+kI, f, f7)
	goto sW
sO:
	if eX&3 == 0 {
		Iu = eY & -64
		Fn8060(m, eX, Iu, b6)
		a = m.M
		Iv = eX + Iu
		s7 = eY & 63
		goto sP
	}
	if eY == 64 {
		goto sX
	}
	cA = d + 224
	b7 = eX
	Iq = eY
sY:
	agu = *(*int64)(unsafe.Add(a, uint32(b7)+56))
	*(*int64)(unsafe.Add(a, uint32(cA)+56)) = agu
	agv = *(*int64)(unsafe.Add(a, uint32(b7)+48))
	*(*int64)(unsafe.Add(a, uint32(cA)+48)) = agv
	agw = *(*int64)(unsafe.Add(a, uint32(b7)+40))
	*(*int64)(unsafe.Add(a, uint32(cA)+40)) = agw
	agx = *(*int64)(unsafe.Add(a, uint32(b7)+32))
	*(*int64)(unsafe.Add(a, uint32(cA)+32)) = agx
	agy = *(*int64)(unsafe.Add(a, uint32(b7)+24))
	*(*int64)(unsafe.Add(a, uint32(cA)+24)) = agy
	agz = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	*(*int64)(unsafe.Add(a, uint32(cA)+16)) = agz
	agA = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = agA
	agB = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(cA))) = agB
	Ir = 64
	Fn8060(m, cA, Ir, b6)
	a = m.M
	Is = -64
	It = b7 - Is
	s6 = Iq + Is
	if uint32(Ir) < uint32(s6) {
		b7 = It
		Iq = s6
		goto sY
	}
	s8 = It
	id = s6
	goto cF
sX:
	s8 = eX
	id = 64
	goto cF
sR:
	base.MemoryCopy(m, Iw+s9, s8, id)
	goto sS
rR:
	kL = d + 224
	Ix = 128 - kK
	if uint32(Ix) < uint32(i) {
		goto sZ
	}
	f8 = i
s0:
	if f8 != 0 {
		goto s1
	}
s2:
	tc = f8 + kK
	*(*int32)(unsafe.Add(a, uint32(b8)+40)) = tc
	if uint32(tc) < 65 {
		goto cI
	}
	Iy = tc & -64
	Fn8060(m, kL, Iy, b8)
	a = m.M
	Xs = *(*int32)(unsafe.Add(a, uint32(b8)+40))
	td = Xs & 63
	*(*int32)(unsafe.Add(a, uint32(b8)+40)) = td
	if td == 0 {
		goto cI
	}
	base.MemoryCopy(m, kL, kL+Iy, td)
cI:
	eZ = ae + f8
	e0 = i - f8
	goto rS
sZ:
	f8 = Ix
	goto s0
s1:
	base.MemoryCopy(m, kK+kL, ae, f8)
	goto s2
rT:
	if eZ&3 == 0 {
		ID = e0 & -64
		Fn8060(m, eZ, ID, b8)
		a = m.M
		IE = eZ + ID
		tf = e0 & 63
		goto rU
	}
	if e0 == 64 {
		goto s3
	}
	cB = d + 224
	b9 = eZ
	Iz = e0
s4:
	agC = *(*int64)(unsafe.Add(a, uint32(b9)+56))
	*(*int64)(unsafe.Add(a, uint32(cB)+56)) = agC
	agD = *(*int64)(unsafe.Add(a, uint32(b9)+48))
	*(*int64)(unsafe.Add(a, uint32(cB)+48)) = agD
	agE = *(*int64)(unsafe.Add(a, uint32(b9)+40))
	*(*int64)(unsafe.Add(a, uint32(cB)+40)) = agE
	agF = *(*int64)(unsafe.Add(a, uint32(b9)+32))
	*(*int64)(unsafe.Add(a, uint32(cB)+32)) = agF
	agG = *(*int64)(unsafe.Add(a, uint32(b9)+24))
	*(*int64)(unsafe.Add(a, uint32(cB)+24)) = agG
	agH = *(*int64)(unsafe.Add(a, uint32(b9)+16))
	*(*int64)(unsafe.Add(a, uint32(cB)+16)) = agH
	agI = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = agI
	agJ = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(cB))) = agJ
	IA = 64
	Fn8060(m, cB, IA, b8)
	a = m.M
	IB = -64
	IC = b9 - IB
	te = Iz + IB
	if uint32(IA) < uint32(te) {
		b9 = IC
		Iz = te
		goto s4
	}
	tg = IC
	ie = te
	goto ct
s3:
	tg = eZ
	ie = 64
	goto ct
rV:
	base.MemoryCopy(m, IF+th, tg, ie)
	goto rW
rX:
	II = IH + 1
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = II
	kO = II
	goto rY
rZ:
	kP = IJ
	goto r0
r1:
	base.MemoryCopy(m, tk+kN, int32(23090320), IK)
	goto r2
fX:
	tz = tu
	tA = ad
	IW = tt
	goto f1
fY:
	kT = tu
	tE = ad
	goto aR
f4:
	kT = tB
	tE = kS
	goto aR
f5:
	base.MemoryFill(m, tE, int32(0), kT)
	goto f6
f7:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = jB
	*(*int32)(unsafe.Add(a, uint32(d))) = 23089988
	I4 = 120
	I5 = Fn9116(m, tF, I4, 9273841, d)
	a = m.M
	Xu = m.ExcPending
	if Xu != 0 {
		goto a
	}
	kU = I4 - I5
	af = tF + I5
	goto f8
f9:
	tG = kU
	goto ga
gb:
	X = tG
	goto gc
gd:
	k1 = X
	k2 = af
	tU = y
	goto aW
ge:
	cC = X
	cD = af
	c9 = y
	f9 = I9
	goto j
gf:
	cC = X
	cD = af
	c9 = y
	f9 = I9
	goto j
gg:
	da = X
	e2 = af
	goto i
aS:
	cC = kV
	cD = tI
	c9 = tJ
	f9 = base.B2i32(kV != Jb)
	goto j
aT:
	cC = kW
	cD = tL
	c9 = tM
	f9 = base.B2i32(kW != Jd)
	goto j
aU:
	cC = kY
	cD = tN
	c9 = tO
	f9 = base.B2i32(kY != Jf)
	goto j
gh:
	da = cC
	e2 = cD
	goto i
gl:
	da = tV
	e2 = k3
	goto i
gm:
	base.MemoryFill(m, e2, int32(0), da)
	goto gn
gW:
	Yo = 0
	*(*uint8)(unsafe.Add(a, uint32(t0))) = uint8(Yo)
	t1 = ad
	goto gX
gp:
	Jr = I6
	goto gq
gr:
	Ju = 2
	aW = db - Ju
	aX = cE + Ju
	goto p
gs:
	Jx = 3
	aW = db - Jx
	aX = cE + Jx
	goto p
gt:
	Jy = 4
	aW = db - Jy
	aX = cE + Jy
	goto p
gu:
	JB = 1
	aY = aW - JB
	aZ = aX + JB
	goto q
gv:
	JE = 2
	aY = aW - JE
	aZ = aX + JE
	goto q
gw:
	JF = 3
	aY = aW - JF
	aZ = aX + JF
	goto q
gx:
	JI = 1
	a0 = aY - JI
	a1 = aZ + JI
	goto r
gy:
	JL = 2
	a0 = aY - JL
	a1 = aZ + JL
	goto r
gz:
	JM = 3
	a0 = aY - JM
	a1 = aZ + JM
	goto r
gA:
	JP = 1
	a2 = a0 - JP
	a3 = a1 + JP
	goto s
gB:
	JS = 2
	a2 = a0 - JS
	a3 = a1 + JS
	goto s
gC:
	JT = 3
	a2 = a0 - JT
	a3 = a1 + JT
	goto s
gD:
	JW = 1
	a4 = a2 - JW
	a5 = a3 + JW
	goto t
gE:
	JZ = 2
	a4 = a2 - JZ
	a5 = a3 + JZ
	goto t
gF:
	J0 = 3
	a4 = a2 - J0
	a5 = a3 + J0
	goto t
gG:
	J3 = 1
	a6 = a4 - J3
	a7 = a5 + J3
	goto u
gH:
	J6 = 2
	a6 = a4 - J6
	a7 = a5 + J6
	goto u
gI:
	J7 = 3
	a6 = a4 - J7
	a7 = a5 + J7
	goto u
gJ:
	Ka = 1
	a8 = a6 - Ka
	a9 = a7 + Ka
	goto v
gK:
	Kd = 2
	a8 = a6 - Kd
	a9 = a7 + Kd
	goto v
gL:
	Ke = 3
	a8 = a6 - Ke
	a9 = a7 + Ke
	goto v
gM:
	Kh = 1
	ba = a8 - Kh
	bb = a9 + Kh
	goto w
gN:
	Kk = 2
	ba = a8 - Kk
	bb = a9 + Kk
	goto w
gO:
	Kl = 3
	ba = a8 - Kl
	bb = a9 + Kl
	goto w
gP:
	Ko = 1
	bc = ba - Ko
	bd = bb + Ko
	goto x
gQ:
	Kr = 2
	bc = ba - Kr
	bd = bb + Kr
	goto x
gR:
	Ks = 3
	bc = ba - Ks
	bd = bb + Ks
	goto x
gS:
	Kv = 1
	cF = bc - Kv
	cG = bd + Kv
	goto y
gT:
	Ky = 2
	cF = bc - Ky
	cG = bd + Ky
	goto y
gU:
	Kz = 3
	cF = bc - Kz
	cG = bd + Kz
	goto y
gV:
	tZ = cF - 1
	t0 = cG + 2
	goto aX
gY:
	KG = KF + 1
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = KG
	k5 = KG
	goto gZ
g0:
	k6 = KH
	goto g1
g2:
	base.MemoryCopy(m, t2+k4, int32(23090320), KI)
	goto g3
g4:
	base.MemoryFill(m, ae, int32(0), i)
	goto g5
g6:
	base.MemoryFill(m, f2, int32(0), s)
	goto g7
g8:
	if i != 0 {
		goto s5
	}
s6:
	goto g9
s5:
	base.MemoryFill(m, qh, int32(0), i)
	goto s6
ha:
	if s != 0 {
		goto s7
	}
s8:
	goto hb
s7:
	base.MemoryFill(m, qk, int32(0), s)
	goto s8
hc:
	Fn9443(m, qi)
	a = m.M
	Yp = m.ExcPending
	if Yp != 0 {
		goto a
	}
	goto hd
he:
	base.MemoryFill(m, ad, int32(0), int32(123))
	Fn9443(m, ad)
	a = m.M
	Ys = m.ExcPending
	if Ys != 0 {
		goto a
	}
	A = k
	goto c
hf:
	base.MemoryCopy(m, KR, ad, ig)
	goto hg
dL:
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(q)+322)) = uint8(KU)
	YD = int32(*(*uint8)(unsafe.Add(a, uint32(KU)+uint32(_consts[115]))))
	YE = *(*int32)(unsafe.Add(a, uint32(YD&1<<2)+uint32(_consts[116])))
	ga = YE
	goto dM
dO:
	ue = ud + 1
	goto dP
dQ:
	uf = ue + 1
	goto dR
dS:
	ug = uf + 1
	goto dT
dU:
	K2 = ug + 1
	goto dV
dX:
	ui = uh + 1
	goto dY
dZ:
	uj = ui + 1
	goto d0
d1:
	uk = uj + 1
	goto d2
d3:
	K9 = uk + 1
	goto d4
aA:
	YM = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(YM)
	YN = 12330
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(YN)
	YO = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if YO != 42 {
		goto cJ
	}
	YP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if YP != 48 {
		goto cJ
	}
	YQ = 49
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(YQ)
cJ:
	*(*int32)(unsafe.Add(a, _consts[79])) = 28
	Ll = 0
	goto eb
m:
	*(*int32)(unsafe.Add(a, _consts[79])) = KV
	goto aA
d6:
	un = 1
	Le = Lb - un
	if Le != 0 {
		ul = ul + un
		um = um + un
		Lb = Le
		goto d5
	}
	Lf = 0
	goto d7
d9:
	uq = 1
	Lj = Lg - uq
	if Lj != 0 {
		uo = uo + uq
		up = up + uq
		Lg = Lj
		goto d8
	}
	Lk = 0
	goto ea
ec:
	ik = Fn28022(m, v)
	a = m.M
	il = Fn9490(m, ik&-8+24)
	a = m.M
	YR = m.ExcPending
	if YR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(il)+12)) = ik
	*(*int32)(unsafe.Add(a, uint32(il)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(il))) = 94489280513
	Lm = il + 16
	if ik != 0 {
		goto s9
	}
ta:
	YS = 0
	*(*uint8)(unsafe.Add(a, uint32(ik+Lm))) = uint8(YS)
	Ln = il
	goto ed
s9:
	base.MemoryCopy(m, Lm, v, ik)
	goto ta
cP:
	if 25 < uint32((gp&223-65)&255) {
		A = k
		goto c
	}
	goto cQ
cR:
	YU = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(YU)
	YV = m.G0
	j = YV - 800
	m.G0 = j
	ur = k
	k7 = k
tb:
	Lq = 32
	Lr = j + Lq + k7
	Ls = 1
	Lt = k7&Lq | ur&15
	YW = int32(*(*uint8)(unsafe.Add(a, uint32(Lt)+uint32(_consts[117]))))
	*(*uint8)(unsafe.Add(a, uint32(Lr+Ls))) = uint8(YW)
	YX = int32(*(*uint8)(unsafe.Add(a, uint32(Lt)+uint32(_consts[118]))))
	*(*uint8)(unsafe.Add(a, uint32(Lr))) = uint8(YX)
	Lu = k7 + 2
	if Lu != 64 {
		ur = ur + Ls
		k7 = Lu
		goto tb
	}
	Lv = 0
	us = Lv
	k8 = Lv
tc:
	Lw = 32
	Lx = j + Lw + k8
	Ly = k8&Lw | us&15
	YY = int32(*(*uint8)(unsafe.Add(a, uint32(Ly)+uint32(_consts[119]))))
	*(*uint8)(unsafe.Add(a, uint32(Lx+65))) = uint8(YY)
	YZ = int32(*(*uint8)(unsafe.Add(a, uint32(Ly)+uint32(_consts[120]))))
	*(*uint8)(unsafe.Add(a, uint32(Lx - -64))) = uint8(YZ)
	Lz = k8 + 2
	if Lz != 64 {
		us = us + 1
		k8 = Lz
		goto tc
	}
	LA = 0
	ut = LA
	k9 = LA
td:
	LB = 32
	LC = j + LB + k9
	LD = k9&LB | ut&15
	Y0 = int32(*(*uint8)(unsafe.Add(a, uint32(LD)+uint32(_consts[121]))))
	*(*uint8)(unsafe.Add(a, uint32(LC+129))) = uint8(Y0)
	Y1 = int32(*(*uint8)(unsafe.Add(a, uint32(LD)+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(LC+128))) = uint8(Y1)
	LE = k9 + 2
	if LE != 64 {
		ut = ut + 1
		k9 = LE
		goto td
	}
	LF = 0
	uu = LF
	la = LF
te:
	LG = 32
	LH = j + LG + la
	LI = la&LG | uu&15
	Y2 = int32(*(*uint8)(unsafe.Add(a, uint32(LI)+uint32(_consts[123]))))
	*(*uint8)(unsafe.Add(a, uint32(LH+193))) = uint8(Y2)
	Y3 = int32(*(*uint8)(unsafe.Add(a, uint32(LI)+uint32(_consts[124]))))
	*(*uint8)(unsafe.Add(a, uint32(LH+192))) = uint8(Y3)
	LJ = la + 2
	if LJ != 64 {
		uu = uu + 1
		la = LJ
		goto te
	}
	LK = 0
	uv = LK
	lb = LK
tf:
	LL = 32
	LM = j + LL + lb
	LN = lb&LL | uv&15
	Y4 = int32(*(*uint8)(unsafe.Add(a, uint32(LN)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(LM+257))) = uint8(Y4)
	Y5 = int32(*(*uint8)(unsafe.Add(a, uint32(LN)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(LM+256))) = uint8(Y5)
	LO = lb + 2
	if LO != 64 {
		uv = uv + 1
		lb = LO
		goto tf
	}
	LP = 0
	uw = LP
	lc = LP
tg:
	LQ = 32
	LR = j + LQ + lc
	LS = lc&LQ | uw&15
	Y6 = int32(*(*uint8)(unsafe.Add(a, uint32(LS)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(LR+321))) = uint8(Y6)
	Y7 = int32(*(*uint8)(unsafe.Add(a, uint32(LS)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(LR+320))) = uint8(Y7)
	LT = lc + 2
	if LT != 64 {
		uw = uw + 1
		lc = LT
		goto tg
	}
	LU = 0
	ux = LU
	ld = LU
th:
	LV = 32
	LW = j + LV + ld
	LX = ld&LV | ux&15
	Y8 = int32(*(*uint8)(unsafe.Add(a, uint32(LX)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(LW+385))) = uint8(Y8)
	Y9 = int32(*(*uint8)(unsafe.Add(a, uint32(LX)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(LW+384))) = uint8(Y9)
	LY = ld + 2
	if LY != 64 {
		ux = ux + 1
		ld = LY
		goto th
	}
	LZ = 0
	uy = LZ
	le = LZ
ti:
	L0 = 32
	L3 = j + L0 + le
	L4 = le&L0 | uy&15
	Za = int32(*(*uint8)(unsafe.Add(a, uint32(L4)+uint32(_consts[131]))))
	*(*uint8)(unsafe.Add(a, uint32(L3+449))) = uint8(Za)
	Zb = int32(*(*uint8)(unsafe.Add(a, uint32(L4)+uint32(_consts[132]))))
	*(*uint8)(unsafe.Add(a, uint32(L3+448))) = uint8(Zb)
	L6 = le + 2
	if L6 != 64 {
		uy = uy + 1
		le = L6
		goto ti
	}
	uz = k
	uA = 25564144
tj:
	Zc = int32(*(*uint8)(unsafe.Add(a, uint32(j+32+uz))))
	lf = Zc << 4
	lg = -64
tk:
	lh = lg + uA
	li = j + 32 + lg
	Zd = int32(*(*uint8)(unsafe.Add(a, uint32(li+128))))
	Ze = lf | Zd
	*(*uint8)(unsafe.Add(a, uint32(lh - -64))) = uint8(Ze)
	Zf = int32(*(*uint8)(unsafe.Add(a, uint32(li+129))))
	Zg = lf | Zf
	*(*uint8)(unsafe.Add(a, uint32(lh+65))) = uint8(Zg)
	Zh = int32(*(*uint8)(unsafe.Add(a, uint32(li+130))))
	Zi = lf | Zh
	*(*uint8)(unsafe.Add(a, uint32(lh+66))) = uint8(Zi)
	Zj = int32(*(*uint8)(unsafe.Add(a, uint32(li+131))))
	Zk = lf | Zj
	*(*uint8)(unsafe.Add(a, uint32(lh+67))) = uint8(Zk)
	L8 = lg + 4
	if L8 != 0 {
		lg = L8
		goto tk
	}
	L9 = uz + 1
	if L9 != 64 {
		uz = L9
		uA = uA - -64
		goto tj
	}
	uB = 0
	uC = 25564144
tl:
	Zl = int32(*(*uint8)(unsafe.Add(a, uint32(j+160+uB))))
	lj = Zl << 4
	lk = -64
tm:
	ll = lk + uC
	lm = j + 32 + lk
	Zm = int32(*(*uint8)(unsafe.Add(a, uint32(lm+256))))
	Zn = lj | Zm
	*(*uint8)(unsafe.Add(a, uint32(ll)+uint32(_consts[133]))) = uint8(Zn)
	Zo = int32(*(*uint8)(unsafe.Add(a, uint32(lm+257))))
	Zp = lj | Zo
	*(*uint8)(unsafe.Add(a, uint32(ll)+uint32(_consts[134]))) = uint8(Zp)
	Zq = int32(*(*uint8)(unsafe.Add(a, uint32(lm+258))))
	Zr = lj | Zq
	*(*uint8)(unsafe.Add(a, uint32(ll)+uint32(_consts[135]))) = uint8(Zr)
	Zs = int32(*(*uint8)(unsafe.Add(a, uint32(lm+259))))
	Zt = lj | Zs
	*(*uint8)(unsafe.Add(a, uint32(ll)+uint32(_consts[136]))) = uint8(Zt)
	Ma = lk + 4
	if Ma != 0 {
		lk = Ma
		goto tm
	}
	Mb = uB + 1
	if Mb != 64 {
		uB = Mb
		uC = uC - -64
		goto tl
	}
	uD = 0
	uE = 25564144
tn:
	Zu = int32(*(*uint8)(unsafe.Add(a, uint32(uD+(j+288)))))
	ln = Zu << 4
	lo = -64
to:
	lp = lo + uE
	lq = j + 32 + lo
	Zv = int32(*(*uint8)(unsafe.Add(a, uint32(lq+384))))
	Zw = ln | Zv
	*(*uint8)(unsafe.Add(a, uint32(lp)+uint32(_consts[137]))) = uint8(Zw)
	Zx = int32(*(*uint8)(unsafe.Add(a, uint32(lq+385))))
	Zy = ln | Zx
	*(*uint8)(unsafe.Add(a, uint32(lp)+uint32(_consts[138]))) = uint8(Zy)
	Zz = int32(*(*uint8)(unsafe.Add(a, uint32(lq+386))))
	ZA = ln | Zz
	*(*uint8)(unsafe.Add(a, uint32(lp)+uint32(_consts[139]))) = uint8(ZA)
	ZB = int32(*(*uint8)(unsafe.Add(a, uint32(lq+387))))
	ZC = ln | ZB
	*(*uint8)(unsafe.Add(a, uint32(lp)+uint32(_consts[140]))) = uint8(ZC)
	Mc = lo + 4
	if Mc != 0 {
		lo = Mc
		goto to
	}
	Md = uD + 1
	if Md != 64 {
		uD = Md
		uE = uE - -64
		goto tn
	}
	uF = 0
	uG = 25564144
tp:
	ZD = int32(*(*uint8)(unsafe.Add(a, uint32(uF+(j+416)))))
	lr = ZD << 4
	ls = -64
tq:
	lt = ls + uG
	lu = j + 32 + ls
	ZE = int32(*(*uint8)(unsafe.Add(a, uint32(lu+512))))
	ZF = lr | ZE
	*(*uint8)(unsafe.Add(a, uint32(lt)+uint32(_consts[141]))) = uint8(ZF)
	ZG = int32(*(*uint8)(unsafe.Add(a, uint32(lu+513))))
	ZH = lr | ZG
	*(*uint8)(unsafe.Add(a, uint32(lt)+uint32(_consts[142]))) = uint8(ZH)
	ZI = int32(*(*uint8)(unsafe.Add(a, uint32(lu+514))))
	ZJ = lr | ZI
	*(*uint8)(unsafe.Add(a, uint32(lt)+uint32(_consts[143]))) = uint8(ZJ)
	ZK = int32(*(*uint8)(unsafe.Add(a, uint32(lu+515))))
	ZL = lr | ZK
	*(*uint8)(unsafe.Add(a, uint32(lt)+uint32(_consts[144]))) = uint8(ZL)
	Me = ls + 4
	if Me != 0 {
		ls = Me
		goto tq
	}
	Mf = uF + 1
	if Mf != 64 {
		uF = Mf
		uG = uG - -64
		goto tp
	}
	ds = -1
	*(*int64)(unsafe.Add(a, uint32(j)+792)) = ds
	*(*int64)(unsafe.Add(a, uint32(j)+784)) = ds
	*(*int64)(unsafe.Add(a, uint32(j)+776)) = ds
	*(*int64)(unsafe.Add(a, uint32(j)+768)) = ds
	*(*int64)(unsafe.Add(a, uint32(j)+760)) = ds
	*(*int64)(unsafe.Add(a, uint32(j)+752)) = ds
	*(*int64)(unsafe.Add(a, uint32(j)+744)) = ds
	*(*int64)(unsafe.Add(a, uint32(j)+736)) = ds
	e4 = 0
tr:
	Mg = j + 608
	ZM = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[145]))))
	lv = 1
	Mh = ZM - lv
	Mi = 255
	*(*uint8)(unsafe.Add(a, uint32(Mg+Mh&Mi))) = uint8(e4)
	Mj = j + 544 + e4
	*(*uint8)(unsafe.Add(a, uint32(Mj))) = uint8(Mh)
	ZN = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[146]))))
	Mk = ZN - lv
	*(*uint8)(unsafe.Add(a, uint32(Mj+lv))) = uint8(Mk)
	ZO = e4 + lv
	*(*uint8)(unsafe.Add(a, uint32(Mg+Mk&Mi))) = uint8(ZO)
	Ml = e4 + 2
	if Ml != 64 {
		e4 = Ml
		goto tr
	}
	ft = -1
	*(*int64)(unsafe.Add(a, uint32(j)+720)) = ft
	*(*int64)(unsafe.Add(a, uint32(j)+712)) = ft
	*(*int64)(unsafe.Add(a, uint32(j)+704)) = ft
	*(*int64)(unsafe.Add(a, uint32(j)+696)) = ft
	*(*int64)(unsafe.Add(a, uint32(j)+688)) = ft
	*(*int64)(unsafe.Add(a, uint32(j)+680)) = ft
	*(*int64)(unsafe.Add(a, uint32(j)+672)) = ft
	cb = 3
ts:
	ZP = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[147]))))
	lw = 735
	ZQ = cb - 3
	*(*uint8)(unsafe.Add(a, uint32(j+ZP+lw))) = uint8(ZQ)
	ZR = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[148]))))
	ZS = cb - 2
	*(*uint8)(unsafe.Add(a, uint32(j+ZR+lw))) = uint8(ZS)
	ZT = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[149]))))
	ZU = cb - 1
	*(*uint8)(unsafe.Add(a, uint32(j+ZT+lw))) = uint8(ZU)
	ZV = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[150]))))
	*(*uint8)(unsafe.Add(a, uint32(j+ZV+lw))) = uint8(cb)
	Mm = cb + 4
	if Mm != 59 {
		cb = Mm
		goto ts
	}
	cc = 3
tt:
	ZW = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[151]))))
	lx = 671
	ZX = cc - 3
	*(*uint8)(unsafe.Add(a, uint32(j+ZW+lx))) = uint8(ZX)
	ZY = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[152]))))
	ZZ = cc - 2
	*(*uint8)(unsafe.Add(a, uint32(j+ZY+lx))) = uint8(ZZ)
	Z0 = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[153]))))
	Z1 = cc - 1
	*(*uint8)(unsafe.Add(a, uint32(j+Z0+lx))) = uint8(Z1)
	Z2 = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(j+Z2+lx))) = uint8(cc)
	Mn = cc + 4
	if Mn != 51 {
		cc = Mn
		goto tt
	}
	uH = k
	uI = j + 608
	im = k
	uJ = j + 544
tu:
	ly = im << 10
	lz = 0
tv:
	cH = 0
	lA = lz << 2
	Mo = ly + 25588720 + lA
	*(*int32)(unsafe.Add(a, uint32(Mo))) = cH
	Mp = lA + (ly + 25580528)
	*(*int32)(unsafe.Add(a, uint32(Mp))) = cH
	Mq = lA + (ly + 25596912)
	*(*int32)(unsafe.Add(a, uint32(Mq))) = cH
	Mr = lA + (ly + 25605104)
	*(*int32)(unsafe.Add(a, uint32(Mr))) = cH
	in = cH
	lB = cH
	lC = cH
	lD = cH
	lE = cH
tw:
	Z3 = int32(*(*uint8)(unsafe.Add(a, uint32(in)+uint32(_consts[155]))))
	if lz&Z3 == 0 {
		uM = lB
		uN = lC
		uO = lD
		uP = lE
		goto cK
	}
	Ms = int32(*(*uint8)(unsafe.Add(a, uint32(in+uI))))
	Mt = Ms << 2
	if uint32(Ms) <= 31 {
		goto tx
	}
	Z5 = *(*int32)(unsafe.Add(a, uint32(Mt+23089024-128)))
	Mv = lD | Z5
	*(*int32)(unsafe.Add(a, uint32(Mo))) = Mv
	uK = lB
	uL = Mv
ty:
	Mw = int32(*(*uint8)(unsafe.Add(a, uint32(in+uJ))))
	Mx = Mw << 2
	if uint32(Mw) <= 31 {
		goto tz
	}
	Z7 = *(*int32)(unsafe.Add(a, uint32(Mx+23089024-128)))
	Mz = lC | Z7
	*(*int32)(unsafe.Add(a, uint32(Mr))) = Mz
	uM = uK
	uN = Mz
	uO = uL
	uP = lE
cK:
	MA = in + 1
	if MA != 8 {
		in = MA
		lB = uM
		lC = uN
		lD = uO
		lE = uP
		goto tw
	}
	MB = lz + 1
	if MB != 256 {
		lz = MB
		goto tv
	}
	e5 = j + 672 + im*7
	e6 = j + 736 + im<<3
	p = uH
	cI = 0
tA:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = de
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = de
	MC = cI & 64
	if MC == de {
		e7 = de
		e8 = de
		goto ai
	}
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if uQ == 255 {
		e7 = de
		e8 = de
		goto ai
	}
	MD = uQ << 2
	if uint32(uQ) <= 27 {
		goto tB
	}
	MF = *(*int32)(unsafe.Add(a, uint32(MD+23089040-112)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = MF
	e7 = MF
	e8 = 0
ai:
	MG = cI & 32
	if MG == 0 {
		e9 = e7
		fa = e8
		goto aj
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+1)))
	if uR == 255 {
		e9 = e7
		fa = e8
		goto aj
	}
	MH = uR << 2
	if 28 <= uint32(uR) {
		goto tC
	}
	Z9 = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[156])))
	MJ = e8 | Z9
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = MJ
	e9 = e7
	fa = MJ
aj:
	MK = cI & 16
	if MK == 0 {
		fb = e9
		fc = fa
		goto ak
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+2)))
	if uS == 255 {
		fb = e9
		fc = fa
		goto ak
	}
	ML = uS << 2
	if 28 <= uint32(uS) {
		goto tD
	}
	aab = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[156])))
	MN = fa | aab
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = MN
	fb = e9
	fc = MN
ak:
	MO = cI & 8
	if MO == 0 {
		fd = fb
		fe = fc
		goto al
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+3)))
	if uT == 255 {
		fd = fb
		fe = fc
		goto al
	}
	MP = uT << 2
	if 28 <= uint32(uT) {
		goto tE
	}
	aad = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[156])))
	MR = fc | aad
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = MR
	fd = fb
	fe = MR
al:
	MS = cI & 4
	if MS == 0 {
		ff = fd
		fg = fe
		goto am
	}
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+4)))
	if uU == 255 {
		ff = fd
		fg = fe
		goto am
	}
	MT = uU << 2
	if 28 <= uint32(uU) {
		goto tF
	}
	aaf = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[156])))
	MV = fe | aaf
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = MV
	ff = fd
	fg = MV
am:
	MW = cI & 2
	if MW == 0 {
		lF = ff
		lG = fg
		goto an
	}
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+5)))
	if uV == 255 {
		lF = ff
		lG = fg
		goto an
	}
	MX = uV << 2
	if 28 <= uint32(uV) {
		goto tG
	}
	aah = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[156])))
	MZ = fg | aah
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = MZ
	lF = ff
	lG = MZ
an:
	M0 = cI & 1
	if M0 == 0 {
		goto ao
	}
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+6)))
	if uW == 255 {
		goto ao
	}
	M1 = uW << 2
	if 28 <= uint32(uW) {
		goto tH
	}
	aaj = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = lG | aaj
ao:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = gb
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = gb
	if MC == gb {
		uY = gb
		goto cL
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	if uX == 255 {
		uY = gb
		goto cL
	}
	M2 = uX << 2
	if uint32(uX) <= 23 {
		goto tI
	}
	M4 = *(*int32)(unsafe.Add(a, uint32(M2+23089056-96)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = M4
	uY = M4
cL:
	io = 0
	ip = uY
tJ:
	if MG == 0 {
		fh = io
		fi = ip
		goto ap
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+1)))
	if uZ == 255 {
		fh = io
		fi = ip
		goto ap
	}
	M5 = uZ << 2
	if 24 <= uint32(uZ) {
		goto tK
	}
	aal = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[157])))
	M7 = io | aal
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = M7
	fh = M7
	fi = ip
ap:
	if MK == 0 {
		fj = fh
		fk = fi
		goto aq
	}
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+2)))
	if u0 == 255 {
		fj = fh
		fk = fi
		goto aq
	}
	M8 = u0 << 2
	if 24 <= uint32(u0) {
		goto tL
	}
	aan = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[157])))
	Na = fh | aan
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = Na
	fj = Na
	fk = fi
aq:
	if MO == 0 {
		fl = fj
		fm = fk
		goto ar
	}
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+3)))
	if u1 == 255 {
		fl = fj
		fm = fk
		goto ar
	}
	Nb = u1 << 2
	if 24 <= uint32(u1) {
		goto tM
	}
	aap = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[157])))
	Nd = fj | aap
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = Nd
	fl = Nd
	fm = fk
ar:
	if MS == 0 {
		fn = fl
		fo = fm
		goto as
	}
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+4)))
	if u2 == 255 {
		fn = fl
		fo = fm
		goto as
	}
	Ne = u2 << 2
	if 24 <= uint32(u2) {
		goto tN
	}
	aar = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[157])))
	Ng = fl | aar
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = Ng
	fn = Ng
	fo = fm
as:
	if MW == 0 {
		lH = fn
		lI = fo
		goto at
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+5)))
	if u3 == 255 {
		lH = fn
		lI = fo
		goto at
	}
	Nh = u3 << 2
	if 24 <= uint32(u3) {
		goto tO
	}
	aat = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[157])))
	Nj = fn | aat
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = Nj
	lH = Nj
	lI = fo
at:
	if M0 == 0 {
		goto au
	}
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+6)))
	if u4 == 255 {
		goto au
	}
	Nk = u4 << 2
	if 24 <= uint32(u4) {
		goto tP
	}
	aav = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = lH | aav
au:
	Nl = cI + 1
	if Nl != 128 {
		p = p + 4
		cI = Nl
		goto tA
	}
	u5 = 8
	Nm = im + 1
	if Nm != u5 {
		uH = uH + 512
		uI = uI + u5
		im = Nm
		uJ = uJ + u5
		goto tu
	}
	cd = 3
tQ:
	aaw = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[158]))))
	iq = 1
	aax = cd - 3
	*(*uint8)(unsafe.Add(a, uint32(j+aaw-iq))) = uint8(aax)
	aay = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[159]))))
	aaz = cd - 2
	*(*uint8)(unsafe.Add(a, uint32(j+aay-iq))) = uint8(aaz)
	aaA = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[160]))))
	aaB = cd - iq
	*(*uint8)(unsafe.Add(a, uint32(j+aaA-iq))) = uint8(aaB)
	aaC = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(j+aaC-iq))) = uint8(cd)
	Nn = cd + 4
	if Nn != 35 {
		cd = Nn
		goto tQ
	}
	u6 = 25629680
	u7 = 0
tR:
	df = j + u7<<3
	be = u6
	ce = 0
tS:
	No = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = No
	if ce&128 != 0 {
		goto tT
	}
	u8 = No
tU:
	if ce&64 != 0 {
		goto tV
	}
	u9 = u8
tW:
	if ce&32 != 0 {
		goto tX
	}
	va = u9
tY:
	if ce&16 != 0 {
		goto tZ
	}
	vb = va
t0:
	if ce&8 != 0 {
		goto t1
	}
	vc = vb
t2:
	if ce&4 != 0 {
		goto t3
	}
	vd = vc
t4:
	if ce&2 != 0 {
		goto t5
	}
	Nw = vd
t6:
	if ce&1 != 0 {
		goto t7
	}
t8:
	Nx = ce + 1
	if Nx != 256 {
		be = be + 4
		ce = Nx
		goto tS
	}
	Ny = u7 + 1
	if Ny != 4 {
		u6 = u6 + 1024
		u7 = Ny
		goto tR
	}
	m.G0 = j + 800
	goto cS
tx:
	Z4 = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[162])))
	Mu = lB | Z4
	*(*int32)(unsafe.Add(a, uint32(Mp))) = Mu
	uK = Mu
	uL = lD
	goto ty
tz:
	Z6 = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[162])))
	My = lE | Z6
	*(*int32)(unsafe.Add(a, uint32(Mq))) = My
	uM = uK
	uN = lC
	uO = uL
	uP = My
	goto cK
tB:
	ME = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = ME
	e7 = de
	e8 = ME
	goto ai
tC:
	Z8 = *(*int32)(unsafe.Add(a, uint32(MH+23089040-112)))
	MI = e7 | Z8
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = MI
	e9 = MI
	fa = e8
	goto aj
tD:
	aaa = *(*int32)(unsafe.Add(a, uint32(ML+23089040-112)))
	MM = e9 | aaa
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = MM
	fb = MM
	fc = fa
	goto ak
tE:
	aac = *(*int32)(unsafe.Add(a, uint32(MP+23089040-112)))
	MQ = fb | aac
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = MQ
	fd = MQ
	fe = fc
	goto al
tF:
	aae = *(*int32)(unsafe.Add(a, uint32(MT+23089040-112)))
	MU = fd | aae
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = MU
	ff = MU
	fg = fe
	goto am
tG:
	aag = *(*int32)(unsafe.Add(a, uint32(MX+23089040-112)))
	MY = ff | aag
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = MY
	lF = MY
	lG = fg
	goto an
tH:
	aai = *(*int32)(unsafe.Add(a, uint32(M1+23089040-112)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = lF | aai
	goto ao
tI:
	M3 = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = M3
	io = M3
	ip = gb
	goto tJ
tK:
	aak = *(*int32)(unsafe.Add(a, uint32(M5+23089056-96)))
	M6 = ip | aak
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = M6
	fh = io
	fi = M6
	goto ap
tL:
	aam = *(*int32)(unsafe.Add(a, uint32(M8+23089056-96)))
	M9 = fi | aam
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = M9
	fj = fh
	fk = M9
	goto aq
tM:
	aao = *(*int32)(unsafe.Add(a, uint32(Nb+23089056-96)))
	Nc = fk | aao
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = Nc
	fl = fj
	fm = Nc
	goto ar
tN:
	aaq = *(*int32)(unsafe.Add(a, uint32(Ne+23089056-96)))
	Nf = fm | aaq
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = Nf
	fn = fl
	fo = Nf
	goto as
tO:
	aas = *(*int32)(unsafe.Add(a, uint32(Nh+23089056-96)))
	Ni = fo | aas
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = Ni
	lH = fn
	lI = Ni
	goto at
tP:
	aau = *(*int32)(unsafe.Add(a, uint32(Nk+23089056-96)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = lI | aau
	goto au
tT:
	aaD = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	Np = *(*int32)(unsafe.Add(a, uint32(aaD<<2)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(be))) = Np
	u8 = Np
	goto tU
tV:
	aaE = int32(*(*uint8)(unsafe.Add(a, uint32(df)+1)))
	aaF = *(*int32)(unsafe.Add(a, uint32(aaE<<2)+uint32(_consts[162])))
	Nq = u8 | aaF
	*(*int32)(unsafe.Add(a, uint32(be))) = Nq
	u9 = Nq
	goto tW
tX:
	aaG = int32(*(*uint8)(unsafe.Add(a, uint32(df)+2)))
	aaH = *(*int32)(unsafe.Add(a, uint32(aaG<<2)+uint32(_consts[162])))
	Nr = u9 | aaH
	*(*int32)(unsafe.Add(a, uint32(be))) = Nr
	va = Nr
	goto tY
tZ:
	aaI = int32(*(*uint8)(unsafe.Add(a, uint32(df)+3)))
	aaJ = *(*int32)(unsafe.Add(a, uint32(aaI<<2)+uint32(_consts[162])))
	Ns = va | aaJ
	*(*int32)(unsafe.Add(a, uint32(be))) = Ns
	vb = Ns
	goto t0
t1:
	aaK = int32(*(*uint8)(unsafe.Add(a, uint32(df)+4)))
	aaL = *(*int32)(unsafe.Add(a, uint32(aaK<<2)+uint32(_consts[162])))
	Nt = vb | aaL
	*(*int32)(unsafe.Add(a, uint32(be))) = Nt
	vc = Nt
	goto t2
t3:
	aaM = int32(*(*uint8)(unsafe.Add(a, uint32(df)+5)))
	aaN = *(*int32)(unsafe.Add(a, uint32(aaM<<2)+uint32(_consts[162])))
	Nu = vc | aaN
	*(*int32)(unsafe.Add(a, uint32(be))) = Nu
	vd = Nu
	goto t4
t5:
	aaO = int32(*(*uint8)(unsafe.Add(a, uint32(df)+6)))
	aaP = *(*int32)(unsafe.Add(a, uint32(aaO<<2)+uint32(_consts[162])))
	Nv = vd | aaP
	*(*int32)(unsafe.Add(a, uint32(be))) = Nv
	Nw = Nv
	goto t6
t7:
	aaQ = int32(*(*uint8)(unsafe.Add(a, uint32(df)+7)))
	aaR = *(*int32)(unsafe.Add(a, uint32(aaQ<<2)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(be))) = Nw | aaR
	goto t8
cT:
	*(*int64)(unsafe.Add(a, uint32(t)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 1
	goto cU
ax:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch is {
	case 0, 10:
		Q = k
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto t9
	default:
	}
	if is == 58 {
		Q = k
		goto e
	}
t9:
	*(*uint8)(unsafe.Add(a, uint32(t)+276)) = uint8(fp)
	acW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(t)+277)) = uint8(acW)
	if 96 < uint32(is) {
		goto ua
	}
	QP = 11
ub:
	if base.I32_extend8_s(is) <= 64 {
		goto uc
	}
	QQ = QP
ud:
	if 96 < uint32(fp) {
		goto ue
	}
	QR = 11
uf:
	if base.I32_extend8_s(fp) <= 64 {
		goto ug
	}
	QS = QR
uh:
	Z = v + 410
	gj = 25
	fs = (QQ+is)<<6&4032 | (QS+fp)&63
	goto dv
cX:
	OB = 5
	goto cY
cZ:
	OD = 18
	goto c0
c1:
	OF = 5
	goto c2
c3:
	OH = 18
	goto c4
c5:
	OJ = 5
	goto c6
c7:
	OL = 18
	goto c8
c9:
	ON = 5
	goto da
db:
	OP = 18
	goto dc
dd:
	OS = 5
	goto de
df:
	OU = 18
	goto dg
dh:
	OW = 5
	goto di
dj:
	OY = 18
	goto dk
dl:
	O0 = 5
	goto dm
dn:
	O2 = 18
	goto do
dp:
	O4 = 5
	goto dq
dr:
	O6 = 18
	goto ds
dt:
	z = O8
	O9 = ND
	Pa = NV
	Pb = NA
	Pc = NG
	Pd = NM
	Pe = NJ
	Pf = NP
	Pg = NS
ui:
	Ph = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Ph
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Ph
	abC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if abC != 0 {
		goto uj
	}
uk:
	dk = 255
	vp = 8
	Pi = 16
	Pj = 24
	lO = Pe&dk | Pc&dk<<(uint(vp)%32) | O9&dk<<(uint(Pi)%32) | Pb<<(uint(Pj)%32)
	lP = Pa&dk | Pg&dk<<(uint(vp)%32) | Pf&dk<<(uint(Pi)%32) | Pd<<(uint(Pj)%32)
	Pk = 6
	gd = 1020
	Pl = int32(uint32(lP)>>(uint(Pk)%32)) & gd
	abD = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[35])))
	Pm = 14
	Pn = int32(uint32(lP)>>(uint(Pm)%32)) & gd
	abE = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[36])))
	Po = 22
	Pp = int32(uint32(lP)>>(uint(Po)%32)) & gd
	abF = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[37])))
	Pq = 2
	Pr = lO & dk << (uint(Pq) % 32)
	abG = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[38])))
	Ps = int32(uint32(lO)>>(uint(Pk)%32)) & gd
	abH = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[39])))
	Pt = int32(uint32(lO)>>(uint(Pm)%32)) & gd
	abI = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[40])))
	Pu = int32(uint32(lO)>>(uint(Po)%32)) & gd
	abJ = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[41])))
	Pv = lP & dk << (uint(Pq) % 32)
	abK = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[42])))
	abL = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[43])))
	abM = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[44])))
	abN = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[45])))
	abO = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[46])))
	abP = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[47])))
	abQ = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[48])))
	abR = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[49])))
	abS = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[50])))
	abT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Pw = abD | (abE | (abF | (abG | (abH | (abI | abJ))))) | abK
	Px = abL | (abM | (abN | (abO | (abP | (abQ | (abR | abS))))))
	Py = 1
ul:
	vq = 0
	vr = Px
	vs = Pw
	lQ = vq
	Pz = vr
	O = vs
um:
	PA = 16515072
	PB = 258048
	PC = 4032
	PD = base.I32_rotl(O, int32(23))&PA | int32(uint32(O)>>11)&PB | int32(uint32(O)>>13)&PC | int32(uint32(O)>>15)&63
	abU = *(*int32)(unsafe.Add(a, uint32(lQ+(v+144))))
	PE = O<<1&62 | (O<<3&PC | (O<<7&PA | (O<<5&PB | int32(uint32(O)>>31))))
	PF = (PD ^ PE) & abT
	PG = PD ^ abU ^ PF
	PH = 4095
	abV = int32(*(*uint8)(unsafe.Add(a, uint32(PG&PH)+uint32(_consts[51]))))
	lR = 2
	abW = *(*int32)(unsafe.Add(a, uint32(abV<<(uint(lR)%32))+uint32(_consts[52])))
	PI = 12
	abX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(PG)>>(uint(PI)%32)))+uint32(_consts[53]))))
	abY = *(*int32)(unsafe.Add(a, uint32(abX<<(uint(lR)%32))+uint32(_consts[54])))
	abZ = *(*int32)(unsafe.Add(a, uint32(lQ+(v+208))))
	PJ = PE ^ abZ ^ PF
	ab0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(PJ)>>(uint(PI)%32)))+uint32(_consts[55]))))
	ab1 = *(*int32)(unsafe.Add(a, uint32(ab0<<(uint(lR)%32))+uint32(_consts[56])))
	ab2 = int32(*(*uint8)(unsafe.Add(a, uint32(PJ&PH)+uint32(_consts[57]))))
	ab3 = *(*int32)(unsafe.Add(a, uint32(ab2<<(uint(lR)%32))+uint32(_consts[58])))
	ge = abW | abY | ab1 | ab3 ^ Pz
	PK = lQ + 4
	if PK != 64 {
		vq = PK
		vr = O
		vs = ge
		lQ = vq
		Pz = vr
		O = vs
		goto um
	}
	PL = Py - 1
	if PL != 0 {
		Pw = O
		Px = ge
		Py = PL
		goto ul
	}
	PM = 6
	dl = 1020
	PN = int32(uint32(O)>>(uint(PM)%32)) & dl
	ab4 = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[59])))
	PO = 14
	PP = int32(uint32(O)>>(uint(PO)%32)) & dl
	ab5 = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[60])))
	PQ = 22
	PR = int32(uint32(O)>>(uint(PQ)%32)) & dl
	ab6 = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[61])))
	PS = int32(uint32(ge)>>(uint(PM)%32)) & dl
	ab7 = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[62])))
	PT = int32(uint32(ge)>>(uint(PO)%32)) & dl
	ab8 = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[63])))
	PU = int32(uint32(ge)>>(uint(PQ)%32)) & dl
	ab9 = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[64])))
	PV = 2
	PW = ge << (uint(PV) % 32) & dl
	aca = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[65])))
	PX = O << (uint(PV) % 32) & dl
	acb = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ab4 | (ab5 | (ab6 | (ab7 | (ab8 | ab9) | aca))) | acb
	acc = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[67])))
	acd = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[68])))
	ace = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[69])))
	acf = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[70])))
	acg = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[71])))
	ach = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[72])))
	aci = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[73])))
	acj = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(n+vp))) = acc | (acd | (ace | (acf | (acg | (ach | (aci | acj))))))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	lS = 16
	PY = -16711936
	gf = 8
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(uint32((bf^base.I32_rotr(bf, lS))&PY)>>(uint(gf)%32)) ^ base.I32_rotr(bf, gf)
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = int32(uint32((R^base.I32_rotr(R, lS))&PY)>>(uint(gf)%32)) ^ base.I32_rotr(R, gf)
	dm = int32(uint32(R) >> (uint(gf) % 32))
	fq = int32(uint32(R) >> (uint(lS) % 32))
	PZ = 24
	gg = int32(uint32(R) >> (uint(PZ) % 32))
	lT = int32(uint32(bf) >> (uint(gf) % 32))
	vt = int32(uint32(bf) >> (uint(lS) % 32))
	P0 = int32(uint32(bf) >> (uint(PZ) % 32))
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if P1 == 0 {
		cf = z
		cK = vt
		cL = R
		cM = P0
		cN = lT
		cO = gg
		cP = bf
		cQ = fq
		cR = dm
		goto g
	}
	cJ = P1<<1 ^ P0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cJ)
	P2 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if P2 == 0 {
		goto un
	}
	dn = P2<<1 ^ vt
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dn)
	P3 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if P3 == 0 {
		goto uo
	}
	fr = P3<<1 ^ lT
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(fr)
	P4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	if P4 == 0 {
		goto up
	}
	gh = P4<<1 ^ bf
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(gh)
	P5 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if P5 == 0 {
		goto uq
	}
	ir = P5<<1 ^ gg
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(ir)
	P6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if P6 == 0 {
		goto ur
	}
	lU = P6<<1 ^ fq
	*(*uint8)(unsafe.Add(a, uint32(n)+5)) = uint8(lU)
	P7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+6)))
	if P7 == 0 {
		goto us
	}
	vu = P7<<1 ^ dm
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(vu)
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+7)))
	if P8 == 0 {
		goto ut
	}
	P9 = P8<<1 ^ R
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(P9)
	cf = z + 8
	cK = dn
	cL = P9
	cM = cJ
	cN = fr
	cO = ir
	cP = gh
	cQ = lU
	cR = vu
g:
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	Qc = 8
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	Qe = 16
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	Qg = 24
	vv = Qa | (Qb<<(uint(Qc)%32) | Qd<<(uint(Qe)%32) | Qf<<(uint(Qg)%32))
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	vw = Qh | (Qi<<(uint(Qc)%32) | Qj<<(uint(Qe)%32) | Qk<<(uint(Qg)%32))
	if vv|vw == 0 {
		goto cM
	}
	ack = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if vw != ack {
		goto cM
	}
	acl = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if vv == acl {
		goto uu
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(t)+272)) = vv
	*(*int32)(unsafe.Add(a, uint32(t)+268)) = vw
	do = 1
	dp = 508
	Ql = Qa << (uint(do) % 32) & dp
	acm = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[1])))
	Qm = Qb << (uint(do) % 32) & dp
	acn = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[2])))
	Qn = Qd << (uint(do) % 32) & dp
	aco = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[3])))
	Qo = Qi << (uint(do) % 32) & dp
	acp = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[4])))
	Qp = Qj << (uint(do) % 32) & dp
	acq = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[5])))
	Qq = Qk << (uint(do) % 32) & dp
	acr = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[6])))
	Qr = Qh << (uint(do) % 32) & dp
	acs = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[7])))
	Qs = Qf << (uint(do) % 32) & dp
	act = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[8])))
	Qt = acm | (acn | (aco | (acp | (acq | acr) | acs | act)))
	acu = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[9])))
	acv = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[10])))
	acw = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[11])))
	acx = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[12])))
	acy = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[13])))
	acz = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[14])))
	acA = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[15])))
	acB = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[16])))
	Qu = acu | (acv | (acw | (acx | (acy | (acz | (acA | acB))))))
	lV = v + 396
	lW = v + 208
	Qv = 0
	vx = -16
uv:
	Qw = -64
	acC = int32(*(*uint8)(unsafe.Add(a, uint32(vx)+uint32(_consts[17]))))
	lX = Qv + acC
	Qx = 28 - lX
	lY = int32(int64(int32(uint32(Qu)>>(uint(Qx)%32))) | int64(Qu<<(uint(lX)%32)))
	Qy = 12
	gi = 508
	Qz = int32(uint32(lY)>>(uint(Qy)%32)) & gi
	acD = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[18])))
	QA = 19
	QB = int32(uint32(lY)>>(uint(QA)%32)) & gi
	acE = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[19])))
	QC = 5
	QD = int32(uint32(lY)>>(uint(QC)%32)) & gi
	acF = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[20])))
	QE = 127
	QF = 2
	QG = lY & QE << (uint(QF) % 32)
	acG = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[21])))
	lZ = int32(int64(Qt<<(uint(lX)%32)) | int64(int32(uint32(Qt)>>(uint(Qx)%32))))
	QH = int32(uint32(lZ)>>(uint(QA)%32)) & gi
	acH = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[22])))
	QI = int32(uint32(lZ)>>(uint(Qy)%32)) & gi
	acI = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[23])))
	QJ = int32(uint32(lZ)>>(uint(QC)%32)) & gi
	acJ = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[24])))
	QK = lZ & QE << (uint(QF) % 32)
	acK = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[25])))
	QL = acD | acE | acF | acG | acH | acI | acJ | acK
	*(*int32)(unsafe.Add(a, uint32(lW+Qw))) = QL
	*(*int32)(unsafe.Add(a, uint32(lV+Qw))) = QL
	acL = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[26])))
	acM = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[27])))
	acN = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[28])))
	acO = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[29])))
	acP = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[30])))
	acQ = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[31])))
	acR = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[32])))
	acS = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[33])))
	QM = acL | (acM | (acN | (acO | (acP | (acQ | (acR | acS))))))
	*(*int32)(unsafe.Add(a, uint32(lW))) = QM
	*(*int32)(unsafe.Add(a, uint32(lV))) = QM
	QN = 4
	QO = vx + 1
	if QO != 0 {
		lV = lV - QN
		lW = lW + QN
		Qv = lX
		vx = QO
		goto uv
	}
uu:
	acT = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if acT != 0 {
		z = cf
		O9 = cK
		Pa = cL
		Pb = cM
		Pc = cN
		Pd = cO
		Pe = cP
		Pf = cQ
		Pg = cR
		goto ui
	}
	goto du
uj:
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 0
	goto uk
un:
	cf = z + 1
	cK = vt
	cL = R
	cM = cJ
	cN = lT
	cO = gg
	cP = bf
	cQ = fq
	cR = dm
	goto g
uo:
	cf = z + 2
	cK = dn
	cL = R
	cM = cJ
	cN = lT
	cO = gg
	cP = bf
	cQ = fq
	cR = dm
	goto g
up:
	cf = z + 3
	cK = dn
	cL = R
	cM = cJ
	cN = fr
	cO = gg
	cP = bf
	cQ = fq
	cR = dm
	goto g
uq:
	cf = z + 4
	cK = dn
	cL = R
	cM = cJ
	cN = fr
	cO = gg
	cP = gh
	cQ = fq
	cR = dm
	goto g
ur:
	cf = z + 5
	cK = dn
	cL = R
	cM = cJ
	cN = fr
	cO = ir
	cP = gh
	cQ = fq
	cR = dm
	goto g
us:
	cf = z + 6
	cK = dn
	cL = R
	cM = cJ
	cN = fr
	cO = ir
	cP = gh
	cQ = lU
	cR = dm
	goto g
ut:
	cf = z + 7
	cK = dn
	cL = R
	cM = cJ
	cN = fr
	cO = ir
	cP = gh
	cQ = lU
	cR = vu
	goto g
ua:
	QP = 5
	goto ub
uc:
	QQ = 18
	goto ud
ue:
	QR = 5
	goto uf
ug:
	QS = 18
	goto uh
dw:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fs
	gk = 8388608
	gl = 1
	QT = 0
	QU = 24
uw:
	if gl&fs != 0 {
		goto ux
	}
	QV = 0
uy:
	QW = 1
	if gl<<(uint(QW)%32)&fs != 0 {
		goto uz
	}
	QX = 0
uA:
	QY = 2
	if gl<<(uint(QY)%32)&fs != 0 {
		goto uB
	}
	QZ = 0
uC:
	Q0 = 3
	if gl<<(uint(Q0)%32)&fs != 0 {
		goto uD
	}
	Q1 = 0
uE:
	Q2 = QV | QT | QX | QZ | Q1
	vy = 4
	Q3 = QU - vy
	if Q3 != 0 {
		gk = int32(uint32(gk) >> (uint(vy) % 32))
		gl = gl << (uint(vy) % 32)
		QT = Q2
		QU = Q3
		goto uw
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q2
	goto dx
ux:
	QV = gk
	goto uy
uz:
	QX = int32(uint32(gk) >> (uint(QW) % 32))
	goto uA
uB:
	QZ = int32(uint32(gk) >> (uint(QY) % 32))
	goto uC
uD:
	Q1 = int32(uint32(gk) >> (uint(Q0) % 32))
	goto uE
dy:
	Q5 = 76
	goto dz
dA:
	Q6 = 12
	goto dB
dE:
	adT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if adT == 48 {
		A = k
		goto c
	}
	goto dF
dG:
	base.MemoryCopy(m, RC, Q, iu)
	goto dH
}
func Fn9368(m *base.Module, l0 int32) {
	a := m.M
	var p, b, g, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, h, G, H, e, I, J, d, K, L, i, N, f, j int32
	var k, O, P, Q, R, l, n, S, T, U, V, W, X, Y, Z, aa int32
	var c, ab, ac, o, ad int32
	var ae float64
	_, _, _, _, _, _, _, _, _, _, _ = r, u, x, B, E, K, O, Q, U, X, Z
	p = m.G0
	b = p - 48
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch g - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	W = *(*int32)(unsafe.Add(a, _consts[163]))
	X = Fn27967(m, W, 9241593, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	Z = Fn27978(m, 9260175, 2, 1, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	o = ac - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	T = *(*int32)(unsafe.Add(a, _consts[163]))
	U = Fn27978(m, 9250339, 11, 1, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn11747(m, b+40, h+16, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e != 0 {
		goto l
	}
m:
	d = *(*int32)(unsafe.Add(a, _consts[163]))
	K = Fn27978(m, 9286191, 9, 1, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N == 0 {
		goto c
	}
	f = 0
	j = i
n:
	k = int32(*(*int8)(unsafe.Add(a, uint32(f+j+16))))
	if k == 34 {
		goto o
	}
	Q = Fn27970(m, k, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	l = f + 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(l) < uint32(S) {
		f = l
		j = n
		goto n
	}
	goto c
i:
	ae = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = ae
	D = *(*int32)(unsafe.Add(a, _consts[163]))
	E = Fn27967(m, D, 9238056, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int32)(unsafe.Add(a, _consts[163]))
	B = Fn27967(m, A, 9242190, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, _consts[163]))
	x = Fn27978(m, 9238415, 11, 1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, _consts[163]))
	u = Fn27978(m, 9238493, 12, 1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, _consts[163]))
	r = Fn27978(m, 8710981, 5, 1, q)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
l:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e+I)+16)) = uint8(J)
	goto m
o:
	O = Fn27978(m, 9284449, 2, 1, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn19918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, c, i, j, k, d, l, e, n, o, p, q, r, f int32
	var s int32
	g = m.G0
	b = g - 752
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[164]))
	if h != 0 {
		goto c
	}
d:
	m.G0 = b + 752
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 700
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+748)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = b + 16
	Fn19933(m, b+728, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[164]))
	k = *(*int32)(unsafe.Add(a, _consts[165]))
	d = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+744))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(e)
	n = *(*int32)(unsafe.Add(a, uint32(b)+740))
	if n == e {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+749)))
	if o&4 != 0 {
		goto a
	}
	p = Fn19946(m, b+728)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = p
e:
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, k, l0, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto d
	}
b:
	return
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+732))
	f = r
	goto e
}
func Fn19928(m *base.Module) int32 {
	a := m.M
	var aS, cg, g, ch, ci, cj, ck, cl, cm, cn, co, cp, aT, cq, cr, cs int32
	var ct, aU, aV, cu, cv, S, k, A, cw, aW, aX, cx, cy, aY, T, l int32
	var cz, U, V, W, aZ, cA, cB, cC, a0, a1, a2, X, n, B, cD, a3 int32
	var a4, cE, cF, a5, Y, o, cG, Z, aa, ab, a6, cH, cI, cJ, a7, a8 int32
	var a9, ac, p, C, cK, ba, bb, cL, cM, bc, ad, q, cN, ae, af, ag int32
	var bd, cO, cP, cQ, be, bf, bg, ah, r, D, cR, bh, bi, cS, cT, bj int32
	var ai, s, cU, aj, ak, al, bk, cV, cW, cX, bl, bm, bn, am, t, E int32
	var cY, bo, bp, cZ, c0, bq, an, u, c1, ao, ap, aq, br, c2, c3, c4 int32
	var bs, bt, bu, c5, bv, c6, c7, bw, c8, bx, c9, F, da, db, dc, dd int32
	var by, de, df, dg, G, dh, di, dj, dk, dl, ar, dm, dn, do, as, dp int32
	var dq, bz, dr, H, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, at, h int32
	var dC, dD, dE, dF, v, w, bA, au, I, bB, dG, f, av, dH, bC, J int32
	var K, bD, aw, dI, ax, bE, ay, az, dJ, bF, dK, bG, x, bH, L, N int32
	var bI, aA, dL, aB, bJ, aC, aD, dM, bK, dN, bL, y, bM, bN, dO, dP int32
	var aE, bO, bP, bQ, aF, dQ, z, bR, aG, O, bS, dR, i, bT, dS, dT int32
	var dU, j, c, dV, b, dW, aH, bU, P, aI, bV, aJ, bW, aK, aL, bX int32
	var aM, bY, aN, d, bZ, b0, aO, b1, b2, b3, b4, b5, b6, aP, b7, b8 int32
	var b9, ca, e, dX, aQ, aR, cb, Q int32
	var cc, cd, ce, cf, R int64
	_, _, _, _ = cs, dn, dw, dy
	aS = 0
	cg = m.G0
	g = cg - 32
	m.G0 = g
	ch = *(*int32)(unsafe.Add(a, _consts[166]))
	if ch != 0 {
		Q = aS
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = 1
	ci = *(*int32)(unsafe.Add(a, _consts[168]))
	if ci == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[168])) = 1
	cr = *(*int32)(unsafe.Add(a, _consts[169]))
	if cr == 0 {
		goto p
	}
q:
	cs = 25512444
	ct = *(*int32)(unsafe.Add(a, _consts[170]))
	aU = ct + 1
	*(*int32)(unsafe.Add(a, _consts[170])) = aU
	aV = 0
	cu = *(*int32)(unsafe.Add(a, _consts[166]))
	cv = *(*int32)(unsafe.Add(a, _consts[171]))
	if cu|cv == aV {
		goto r
	}
	aQ = aU
	aR = aV
s:
	cb = 1
	*(*int32)(unsafe.Add(a, _consts[170])) = aQ - cb
	if cb < aQ {
		Q = aR
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = 0
	Q = aR
e:
	m.G0 = g + 32
	return Q
t:
	R = 0
	*(*int64)(unsafe.Add(a, _consts[172])) = R
	*(*int64)(unsafe.Add(a, _consts[173])) = R
	*(*int64)(unsafe.Add(a, _consts[174])) = R
	*(*int64)(unsafe.Add(a, _consts[175])) = R
	Q = aT
	goto e
n:
	cj = *(*int32)(unsafe.Add(a, _consts[176]))
	if cj == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[175])) = 8
	cl = *(*int32)(unsafe.Add(a, _consts[177]))
	if cl == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, _consts[178]))
	if cm < 512 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, _consts[179]))
	if 0 < cn {
		goto w
	}
g:
	*(*int64)(unsafe.Add(a, _consts[177])) = 0
w:
	co = *(*int32)(unsafe.Add(a, _consts[180]))
	cp = *(*int32)(unsafe.Add(a, _consts[181]))
	aT = m.T0[cp].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if aT != 0 {
		goto t
	}
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 23788276
	Fn19929(m, 4, g+16)
	a = m.M
	ck = m.ExcPending
	if ck == 0 {
		goto v
	}
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, _consts[169])) = 8
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[171])) = 1
	base.MemoryFill(m, int32(25704644), int32(0), int32(92))
	S = aS
x:
	k = S * 40
	A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	if A != 0 {
		goto y
	}
	aW = 0
z:
	aX = k + 25517216
	cx = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	cy = base.I32_rem_s(aW+cx, int32(23))
	aY = cy << 2
	T = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[183])))
	if T != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184]))) = T
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185]))) = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[183]))) = aX
C:
	a2 = S + 1
	if a2 != 9 {
		S = a2
		goto x
	}
	X = 0
D:
	n = X * 40
	B = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	if B != 0 {
		goto E
	}
	a3 = 0
F:
	a4 = n + 25517584
	cE = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	cF = base.I32_rem_s(a3+cE, int32(23))
	a5 = cF << 2
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[183])))
	if Y != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187]))) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188]))) = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[183]))) = a4
I:
	a9 = X + 1
	if a9 != 15 {
		X = a9
		goto D
	}
	ac = 0
J:
	p = ac * 40
	C = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	if C != 0 {
		goto K
	}
	ba = 0
L:
	bb = p + 25518192
	cL = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	cM = base.I32_rem_s(ba+cL, int32(23))
	bc = cM << 2
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[183])))
	if ad != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190]))) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191]))) = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[183]))) = bb
O:
	bg = ac + 1
	if bg != 10 {
		ac = bg
		goto J
	}
	ah = 0
P:
	r = ah * 40
	D = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	if D != 0 {
		goto Q
	}
	bh = 0
R:
	bi = r + 25518592
	cS = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	cT = base.I32_rem_s(bh+cS, int32(23))
	bj = cT << 2
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[183])))
	if ai != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193]))) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194]))) = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[183]))) = bi
U:
	bn = ah + 1
	if bn != 36 {
		ah = bn
		goto P
	}
	am = 0
V:
	t = am * 40
	E = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195])))
	if E != 0 {
		goto W
	}
	bo = 0
X:
	bp = t + 25513136
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	c0 = base.I32_rem_s(bo+cZ, int32(23))
	bq = c0 << 2
	an = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[183])))
	if an != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[196]))) = an
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197]))) = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[183]))) = bp
aa:
	bu = am + 1
	if bu != 102 {
		am = bu
		goto V
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[198]))
	if c5 == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[198])) = 1
	F = 7
	da = Fn19928(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da != 0 {
		e = F
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, _consts[199]))
	if dc != 0 {
		goto ad
	}
	dq = *(*int32)(unsafe.Add(a, _consts[176]))
	bz = m.T0[dq].(func(*base.Module, int32) int32)(m, 10)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if bz == 0 {
		e = F
		goto b
	}
	H = bz
h:
	ds = *(*int32)(unsafe.Add(a, _consts[199]))
	if ds != 0 {
		goto ae
	}
af:
	dA = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[dA].(func(*base.Module, int32))(m, H)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	at = 0
ag:
	h = at * 88
	dC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	dD = Fn28015(m, dC, 8830559)
	a = m.M
	dE = Fn19928(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[202]))
	w = h + 25511856
	if v == w {
		goto ah
	}
	if v == 0 {
		goto ai
	}
	au = v
aj:
	I = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if I != w {
		goto ak
	}
	bB = 0
al:
	if bB != 0 {
		au = I
		goto aj
	}
	if I != w {
		f = v
		goto j
	}
	dG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = dG
	f = v
j:
	if dD == 0 {
		av = f
		goto k
	}
	if f != 0 {
		goto am
	}
	av = f
k:
	*(*int32)(unsafe.Add(a, _consts[202])) = w
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203]))) = av
i:
	bC = at + 1
	if bC != 4 {
		at = bC
		goto ag
	}
	J = 9058815
	K = 0
	Fn27800(m)
	a = m.M
	bD = Fn28014(m, J, 61)
	a = m.M
	if J == bD {
		goto an
	}
	aw = bD - J
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[204]))))
	if dI != 0 {
		x = K
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[205]))
	if ax == 0 {
		x = K
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bE == 0 {
		x = K
		goto c
	}
	ay = bE
	az = ax + 4
ao:
	dJ = Fn28025(m, J, ay, aw)
	a = m.M
	if dJ == 0 {
		goto ap
	}
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	if bG != 0 {
		ay = bG
		az = az + 4
		goto ao
	}
	x = K
c:
	bH = x
ar:
	*(*int32)(unsafe.Add(a, _consts[206])) = bH
	L = 9058822
	N = 0
	Fn27800(m)
	a = m.M
	bI = Fn28014(m, L, 61)
	a = m.M
	if L == bI {
		goto as
	}
	aA = bI - L
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[207]))))
	if dL != 0 {
		y = N
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, _consts[205]))
	if aB == 0 {
		y = N
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bJ == 0 {
		y = N
		goto d
	}
	aC = bJ
	aD = aB + 4
at:
	dM = Fn28025(m, L, aC, aA)
	a = m.M
	if dM == 0 {
		goto au
	}
av:
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bL != 0 {
		aC = bL
		aD = aD + 4
		goto at
	}
	y = N
d:
	bM = y
aw:
	*(*int32)(unsafe.Add(a, _consts[208])) = bM
	bN = 1
	dO = Fn19928(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO != 0 {
		e = bN
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[202]))
	if aE == 0 {
		e = bN
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[209])) = aE
	bO = 12
	bP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if uint32(bP) <= uint32(bO) {
		goto ax
	}
	bQ = bP
ay:
	*(*int32)(unsafe.Add(a, _consts[210])) = bQ
	aF = Fn19928(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if aF == 0 {
		goto az
	}
l:
	if aF != 0 {
		e = aF
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, _consts[211]))
	if dT != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[166])) = 1
	e = 0
b:
	*(*int32)(unsafe.Add(a, _consts[171])) = 0
	dX = *(*int32)(unsafe.Add(a, _consts[170]))
	aQ = dX
	aR = e
	goto s
y:
	cw = Fn28022(m, A)
	a = m.M
	aW = cw & 1073741823
	goto z
A:
	l = T
aC:
	cz = *(*int32)(unsafe.Add(a, uint32(l)+32))
	U = A
	V = cz
aD:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if W == aZ {
		goto aE
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[212]))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[212]))))
	if cB != cC {
		goto aF
	}
aG:
	a0 = 1
	U = U + a0
	V = V + a0
	goto aD
aF:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if a1 != 0 {
		l = a1
		goto aC
	}
	goto B
aE:
	if W != 0 {
		goto aG
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185]))) = cA
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aX
	goto C
E:
	cD = Fn28022(m, B)
	a = m.M
	a3 = cD & 1073741823
	goto F
G:
	o = Y
aH:
	cG = *(*int32)(unsafe.Add(a, uint32(o)+32))
	Z = B
	aa = cG
aI:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ab == a6 {
		goto aJ
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[212]))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[212]))))
	if cI != cJ {
		goto aK
	}
aL:
	a7 = 1
	Z = Z + a7
	aa = aa + a7
	goto aI
aK:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if a8 != 0 {
		o = a8
		goto aH
	}
	goto H
aJ:
	if ab != 0 {
		goto aL
	}
	cH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188]))) = cH
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a4
	goto I
K:
	cK = Fn28022(m, C)
	a = m.M
	ba = cK & 1073741823
	goto L
M:
	q = ad
aM:
	cN = *(*int32)(unsafe.Add(a, uint32(q)+32))
	ae = C
	af = cN
aN:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ag == bd {
		goto aO
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[212]))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[212]))))
	if cP != cQ {
		goto aP
	}
aQ:
	be = 1
	ae = ae + be
	af = af + be
	goto aN
aP:
	bf = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if bf != 0 {
		q = bf
		goto aM
	}
	goto N
aO:
	if ag != 0 {
		goto aQ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191]))) = cO
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bb
	goto O
Q:
	cR = Fn28022(m, D)
	a = m.M
	bh = cR & 1073741823
	goto R
S:
	s = ai
aR:
	cU = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aj = D
	ak = cU
aS:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if al == bk {
		goto aT
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[212]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[212]))))
	if cW != cX {
		goto aU
	}
aV:
	bl = 1
	aj = aj + bl
	ak = ak + bl
	goto aS
aU:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if bm != 0 {
		s = bm
		goto aR
	}
	goto T
aT:
	if al != 0 {
		goto aV
	}
	cV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194]))) = cV
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bi
	goto U
W:
	cY = Fn28022(m, E)
	a = m.M
	bo = cY & 1073741823
	goto X
Y:
	u = an
aW:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ao = E
	ap = c1
aX:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if aq == br {
		goto aY
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[212]))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[212]))))
	if c3 != c4 {
		goto aZ
	}
a0:
	bs = 1
	ao = ao + bs
	ap = ap + bs
	goto aX
aZ:
	bt = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if bt != 0 {
		u = bt
		goto aW
	}
	goto Z
aY:
	if aq != 0 {
		goto a0
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197]))) = c2
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bp
	goto aa
ab:
	bv = *(*int32)(unsafe.Add(a, _consts[213]))
	if bv == 0 {
		goto a1
	}
	bw = bv
a2:
	c8 = *(*int32)(unsafe.Add(a, _consts[214]))
	bx = m.T0[bw].(func(*base.Module, int32) int32)(m, c8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bx != 0 {
		e = bx
		goto b
	}
	goto ac
a1:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23788308
	Fn19929(m, 18, g)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[213]))
	bw = c7
	goto a2
ad:
	dd = *(*int32)(unsafe.Add(a, _consts[215]))
	by = m.T0[dd].(func(*base.Module, int32) int32)(m, 10)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, _consts[216]))
	if uint32(df) <= 9 {
		goto a3
	}
a4:
	cc = *(*int64)(unsafe.Add(a, _consts[174]))
	if cc <= 0 {
		goto f
	}
	cd = base.I64_extend_i32_s(by)
	ce = int64(*(*uint32)(unsafe.Add(a, _consts[217])))
	if cc-cd <= ce {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[172])) = 0
f:
	dg = *(*int32)(unsafe.Add(a, _consts[176]))
	G = m.T0[dg].(func(*base.Module, int32) int32)(m, by)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if G == 0 {
		e = F
		goto b
	}
	di = *(*int32)(unsafe.Add(a, _consts[218]))
	dj = m.T0[di].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, _consts[217]))
	ar = dj + dl
	*(*int32)(unsafe.Add(a, _consts[217])) = ar
	dm = *(*int32)(unsafe.Add(a, _consts[219]))
	if uint32(dm) < uint32(ar) {
		goto a6
	}
a7:
	dn = 25704452
	do = *(*int32)(unsafe.Add(a, _consts[220]))
	as = do + 1
	*(*int32)(unsafe.Add(a, _consts[220])) = as
	dp = *(*int32)(unsafe.Add(a, _consts[221]))
	if uint32(as) <= uint32(dp) {
		H = G
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[221])) = as
	H = G
	goto h
a3:
	*(*int32)(unsafe.Add(a, _consts[216])) = 10
	goto a4
a5:
	*(*int32)(unsafe.Add(a, _consts[172])) = 1
	cf = *(*int64)(unsafe.Add(a, _consts[173]))
	if cf == 0 {
		goto f
	}
	if ce < cf-cd {
		goto f
	}
	e = F
	goto b
a6:
	*(*int32)(unsafe.Add(a, _consts[219])) = ar
	goto a7
ae:
	dt = *(*int32)(unsafe.Add(a, _consts[218]))
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = 25704416
	dx = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = dx - du
	dy = 25704452
	dz = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = dz - 1
	goto af
am:
	dH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203]))) = dH
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	goto i
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, _consts[202])) = bA
	f = bA
	goto j
ai:
	av = 0
	goto k
ak:
	bB = I
	goto al
an:
	bH = 0
	goto ar
a8:
	x = bF + 1
	goto c
ap:
	bF = ay + aw
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dK == 61 {
		goto a8
	}
	goto aq
as:
	bM = 0
	goto aw
a9:
	y = bK + 1
	goto d
au:
	bK = aC + aA
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if dN == 61 {
		goto a9
	}
	goto av
ax:
	bQ = bO
	goto ay
az:
	z = *(*int32)(unsafe.Add(a, _consts[202]))
	if z == 25512936 {
		goto ba
	}
	if z == 0 {
		goto bb
	}
	aG = z
bc:
	O = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if O != 25512936 {
		goto bd
	}
	bS = 0
be:
	if bS != 0 {
		aG = O
		goto bc
	}
	if O != 25512936 {
		i = z
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = dR
	i = z
m:
	if i != 0 {
		goto bf
	}
	bT = i
bg:
	*(*int32)(unsafe.Add(a, _consts[202])) = 25512936
	*(*int32)(unsafe.Add(a, _consts[222])) = bT
	goto l
bf:
	dS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, _consts[222])) = dS
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25512936
	goto l
ba:
	bR = *(*int32)(unsafe.Add(a, _consts[222]))
	*(*int32)(unsafe.Add(a, _consts[202])) = bR
	i = bR
	goto m
bb:
	bT = 0
	goto bg
bd:
	bS = O
	goto be
aA:
	dU = *(*int32)(unsafe.Add(a, _consts[179]))
	j = *(*int32)(unsafe.Add(a, _consts[177]))
	if j != 0 {
		goto bh
	}
	c = 0
bi:
	*(*int32)(unsafe.Add(a, _consts[223])) = c
	*(*int32)(unsafe.Add(a, _consts[224])) = c
	dV = *(*int32)(unsafe.Add(a, _consts[178]))
	if c != 0 {
		goto bj
	}
	b = 0
bk:
	*(*int32)(unsafe.Add(a, _consts[225])) = b
	if 91 <= c {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[226])) = j
	dW = base.I32_div_s(c, int32(10))
	*(*int32)(unsafe.Add(a, _consts[227])) = dW + 1
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[228])) = aH
	*(*int32)(unsafe.Add(a, _consts[229])) = aH
	if c == aH {
		ca = j
		goto bm
	}
bn:
	bU = c & 7
	if bU != 0 {
		goto bo
	}
	aM = j
	bY = c
	aN = 0
bp:
	if 7 <= uint32(c-1) {
		goto bq
	}
	b8 = aM
	b9 = aN
br:
	*(*int32)(unsafe.Add(a, _consts[229])) = b9
	ca = b8
bm:
	*(*int32)(unsafe.Add(a, _consts[230])) = ca
	goto aB
bh:
	c = dU
	goto bi
bj:
	b = dV & -8
	goto bk
bl:
	*(*int32)(unsafe.Add(a, _consts[226])) = j
	*(*int32)(unsafe.Add(a, _consts[227])) = 10
	*(*int32)(unsafe.Add(a, _consts[228])) = 0
	goto bn
bo:
	aI = j
	aJ = bU
	aK = 0
	P = aI
	bV = aJ
	bW = aK
bs:
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	aL = P + b
	bX = bV - 1
	if bX != 0 {
		aI = aL
		aJ = bX
		aK = P
		P = aI
		bV = aJ
		bW = aK
		goto bs
	}
	aM = aL
	bY = c & -8
	aN = aL - b
	goto bp
bq:
	d = aM
	bZ = bY
	b0 = aN
bt:
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	aO = d + b
	*(*int32)(unsafe.Add(a, uint32(aO))) = d
	b1 = d + b<<1
	*(*int32)(unsafe.Add(a, uint32(b1))) = aO
	b2 = d + b*3
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1
	b3 = d + b<<2
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	b4 = d + b*5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3
	b5 = d + b*6
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4
	b6 = d + b*7
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	aP = b + aO + b + b + b + b + b + b
	b7 = bZ - 8
	if b7 != 0 {
		d = aP
		bZ = b7
		b0 = b6
		goto bt
	}
	b8 = aP
	b9 = aP - b
	goto br
}
func Fn19929(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, j, f, B, C, k, g, l, D, n, E, e, F int32
	var G, H, o, I, p, c, J, K, L, q, d, N, h, O, P, i int32
	var Q, R, r, S, s, T, U, t, V, u, W, X, v, w, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, x, at int64
	y = m.G0
	b = y - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[166]))
	if z == 0 {
		goto c
	}
	if uint32(l0) <= 63 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 187811
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8796958
	Fn19918(m, 21, 9006668, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	switch l0 - 4 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 3:
		goto i
	case 5:
		goto j
	case 9:
		goto k
	case 10:
		goto a
	case 12:
		goto l
	case 13:
		goto m
	case 14:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	case 18:
		goto q
	case 20:
		goto r
	case 21:
		goto s
	case 22:
		goto t
	case 23:
		goto u
	case 25:
		goto v
	case 26:
		goto w
	}
x:
	goto a
e:
	if int64(1)<<(uint(base.I64_extend_i32_u(l0))%64)&16842752 != 0 {
		goto c
	}
	goto f
b:
	return
w:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 4
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	goto x
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = (X + 7) & -8
	at = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, _consts[233])) = at
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 8
	goto a
t:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 4
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, _consts[234])) = W
	goto a
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 4
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, _consts[235])) = V
	goto a
q:
	x = 0
	*(*int64)(unsafe.Add(a, _consts[236])) = x
	*(*int64)(unsafe.Add(a, _consts[237])) = x
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = (U+7)&-8 + 16
	goto a
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 4
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint8)(unsafe.Add(a, _consts[238])) = uint8(T)
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 4
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*uint8)(unsafe.Add(a, _consts[239])) = uint8(S)
	goto a
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 4
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, _consts[165])) = R
	*(*int32)(unsafe.Add(a, _consts[164])) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 8
	goto a
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 4
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[240])) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, _consts[241])) = P
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 8
	goto a
o:
	K = *(*int32)(unsafe.Add(a, _consts[213]))
	if K == 0 {
		goto y
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 4
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, _consts[242]))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = N
	an = *(*int64)(unsafe.Add(a, _consts[243]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[244]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[245]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[246]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[213]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[247]))
	*(*int64)(unsafe.Add(a, uint32(d))) = as
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 4
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, _consts[242])) = J
	ah = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, _consts[243])) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, _consts[244])) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, _consts[245])) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, _consts[246])) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[213])) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[247])) = am
	goto a
r:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 4
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 168
	goto a
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, _consts[178])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 4
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[177])) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[179])) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 12
	goto a
u:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 4
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*uint8)(unsafe.Add(a, _consts[248])) = uint8(E)
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 4
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, _consts[199])) = D
	goto a
h:
	B = *(*int32)(unsafe.Add(a, _consts[176]))
	if B == 0 {
		goto z
	}
A:
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 4
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int64)(unsafe.Add(a, _consts[231]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[215]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[232]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(g))) = ag
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 4
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, _consts[231])) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, _consts[215])) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, _consts[232])) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, _consts[176])) = ac
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23788276
	Fn19929(m, 4, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto A
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23788308
	Fn19929(m, 18, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn19933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gR, qq, eW, qr, jZ, qs, j0, j1, b, P, cM, c, cN, d, g, h int32
	var n, j2, j3, j4, qt, gS, qu, dC, eX, j5, j6, qv, qw, qx, qy, gT int32
	var dD, j7, cd, v, eY, j, e, o, w, x, r, l, q, i, j8, j9 int32
	var ka, gU, gV, kb, kc, kd, ke, kf, kg, gW, eZ, e0, kh, gX, gY, qz int32
	var qA, ce, gZ, qB, qC, ki, dE, qD, qE, qF, qG, qH, am, bD, kj, kk int32
	var qI, e1, e2, g0, g1, kl, km, kn, ko, kp, kq, kr, ks, g2, g3, g4 int32
	var qJ, qK, cf, g5, qL, qM, kt, dF, qN, qO, qP, qQ, qR, a4, cO, ku int32
	var kv, qS, e3, e4, e5, e6, cP, cQ, cR, cS, cT, cU, cV, cW, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, kw, kx, cq, Y, y, Q, aM, cr int32
	var a5, z, ab, an, A, aN, e7, qT, g6, ac, ky, a6, e8, qU, e9, Z int32
	var kz, kA, aO, fa, qV, g7, fb, a7, ad, aP, cX, fc, cY, ae, bE, cZ int32
	var af, g8, cs, g9, fd, qW, qX, c0, kB, qY, dG, kC, qZ, c1, q0, c2 int32
	var bF, bG, bH, ct, bI, a8, bJ, bK, bL, bM, bN, dH, fe, ff, ha, fg int32
	var dI, dJ, dK, fh, c3, dL, dM, dN, dO, dP, kD, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, fi, hr, hs, ht, hu int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, kE, kF, kG, kH, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, c4, a9, aj, bO, fj, cu, c5, bP int32
	var c6, c7, bQ, fk, hF, q1, q2, fl, hG, q3, kS, aQ, kT, kU, cv, q4 int32
	var kV, hH, bR, dQ, q5, kW, q6, q7, c8, dR, dS, q8, q9, fm, fn, fo int32
	var fp, ra, c9, ao, dT, cw, bS, hI, rb, rc, dU, kX, kY, rd, re, rf int32
	var rg, da, kZ, k0, k1, k2, k3, rh, ag, ri, rj, k4, k5, rk, rl, rm int32
	var hJ, hK, rn, ro, rp, rq, fq, R, aR, fr, fs, ft, k6, fu, k7, k8 int32
	var rr, k9, la, lb, hL, rs, rt, lc, dV, ld, le, ru, rv, rw, hM, rx int32
	var ry, rz, lf, hN, db, lg, lh, rA, rB, li, aS, dc, ba, fv, dW, bb int32
	var bc, lj, hO, rC, lk, rD, dX, ll, lm, rE, rF, rG, rH, dd, ln, fw int32
	var aa, lo, lp, rI, rJ, rK, dY, rL, rM, rN, rO, rP, rQ, rR, hP, rS int32
	var rT, rU, lq, dZ, aT, fx, aU, d0, fy, fz, fA, hQ, hR, rV, rW, d1 int32
	var lr, ls, rX, rY, rZ, r0, r1, bT, de, r2, lt, hS, r3, lu, df, lv int32
	var bU, lw, hT, lx, hU, r4, fB, ly, lz, lA, lB, lC, d2, fC, fD, fE int32
	var r5, bd, bV, lD, r6, d3, lE, r7, r8, r9, fF, sa, sb, fG, lF, sc int32
	var d4, lG, sd, se, sf, lH, lI, sg, sh, si, sj, lJ, dg, lK, sk, d5 int32
	var lL, sl, sm, hV, sn, so, lM, lN, sp, lO, sq, d6, lP, sr, ss, st int32
	var lQ, su, sv, hW, lR, sw, sx, sy, sz, sA, sB, hX, lS, B, J, fH int32
	var K, sC, bW, sD, fI, lT, sE, d7, lU, sF, sG, sH, sI, lV, sJ, sK int32
	var fJ, lW, lX, lY, d8, lZ, l3, l4, sL, sM, sN, fK, sO, l5, d9, hY int32
	var sP, S, T, U, l6, cx, fL, sQ, l7, sR, sS, l8, fM, sT, sU, sV int32
	var hZ, sW, sX, sY, sZ, L, l9, s0, h0, ea, cy, s1, s2, s3, ma, s4 int32
	var mb, s5, fN, h1, h2, h3, s6, s7, mc, s8, ap, cz, cA, eb, h4, md int32
	var me, h5, s9, h6, mf, h7, h8, fO, ta, mg, h9, mh, mi, tb, N, ah int32
	var aq, ar, ak, cB, as, at, mj, ia, mk, ml, mm, mn, tc, mo, mp, mq int32
	var ib, ic, mr, fP, td, fQ, te, tf, tg, ms, mt, mu, mv, mw, mx, my int32
	var mz, mA, mB, mC, mD, mE, mF, mG, mH, id, ie, mI, ig, ih, aV, fR int32
	var mJ, mK, ii, mL, mM, mN, mO, ij, mP, mQ, th, mR, mS, mT, mU, mV int32
	var mW, mX, mY, ik, ti, mZ, il, m0, tj, dh, ec, fS, fT, im, tk, in int32
	var m1, tl, tm, m2, ed, k, bX, fU, fV, io, m3, tn, to, tp, tq, tr int32
	var ts, tt, tu, tv, tw, tx, ty, tz, tA, ip, tB, tC, ee, fW, tD, m4 int32
	var fX, fY, fZ, m5, m6, m7, iq, m8, m9, na, O, nb, nc, nd, ne, f0 int32
	var f1, nf, ng, nh, ir, ni, nj, nk, is, di, f2, tE, f3, nl, nm, it int32
	var iu, iv, nn, tF, no, np, aW, tG, nq, nr, iw, ix, tH, ns, tI, iy int32
	var nt, tJ, tK, cC, dj, iz, nu, tL, tM, nv, iA, nw, nx, ny, tN, tO int32
	var tP, tQ, iB, tR, tS, f4, tT, iC, nz, nA, nB, nC, dk, f5, nD, nE int32
	var nF, be, iD, iE, nG, aX, nH, nI, nJ, tU, nK, tV, tW, tX, tY, iF int32
	var tZ, t0, t1, t2, iG, t3, t4, t5, t6, t7, nL, f6, aY, nM, dl, t8 int32
	var ef, eg, dm, t9, ua, ub, uc, iH, nN, nO, ud, f7, nP, cD, ue, iI int32
	var iJ, iK, eh, ei, dn, nQ, uf, ej, nR, ek, do, cE, ug, iL, el, uh int32
	var em, en, eo, nS, bY, nT, ui, uj, uk, au, f8, ul, um, nU, iM, ep int32
	var nV, nW, un, iN, f9, nX, nY, nZ, uo, up, eq, dp, bZ, n0, iO, n1 int32
	var dq, uq, ur, us, iP, iQ, iR, iS, iT, iU, av, aw, ax, ay, az, V int32
	var aA, aZ, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, iV, ut, uu, cF int32
	var iW, uv, uw, n2, er, ux, uy, uz, uA, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, n3, iX, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, b0, i8, b1, b2, a0, b3, al, b4, b5 int32
	var b6, b7, bf, cG, b8, b9, ca, cb, cc, eK, i9, uB, uC, cH, ja, uD int32
	var uE, n4, eL, uF, uG, uH, uI, n5, n6, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, n7, ai, aL, dr, eM int32
	var ga, gb, ds, dt, gc, gd, ge, gf, gg, gh, gi, du, gj, gk, n8, n9 int32
	var by, uJ, uK, oa, uL, uM, ob, gl, uN, uO, uP, oc, jb, uQ, uR, uS int32
	var uT, od, jc, jd, gm, oe, of, og, oh, uU, eN, uV, oi, eO, je, uW int32
	var oj, jf, ok, gn, gp, ol, om, gq, uX, gr, gs, on, oo, uY, op, oq int32
	var or, os, jg, ot, gt, ou, gu, ov, uZ, jh, ow, ox, oy, ji, oz, gv int32
	var f, W, p, u, C, D, s, E, F, G, X, H, I, eP, jj, oA int32
	var u0, oB, oC, oD, jk, u1, u2, oE, oF, oG, u3, u4, u5, oH, u6, u7 int32
	var u8, oI, u9, oJ, oK, oL, jl, va, vb, oM, oN, oO, vc, vd, ve, a1 int32
	var vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu int32
	var vv, oP, oQ, vw, vx, vy, vz, t int32
	var jm, vA, vB, gw, jn, vC, vD, gx, vE, vF, vG, vH, oR, vI, jo, vJ int64
	var oS, gy, jp, vK, oT, eQ, jq, oU, oV, oW, jr, oX, oY, bz, eR, dv int64
	var oZ, o0, o1, js, jt, ju, o2, o3, o4, o5, o6, o7, o8, gz, gA, gB int64
	var jv, o9, pa, a2, gC, eS, vL, cI, pb, dw, gD, eT, pc, pd, gE, pe int64
	var pf, gF, pg, gG, jw, gH, ph, pi, bA, pj, jx, jy, jz, pk, gI, vM int64
	var vN, pl, pm, vO, jA, pn, cJ, jB, bB, po, pp, jC, pq, pr, ps, pt int64
	var pu, jD, pv, jE, pw, px, dx, py, dy, pz, pA, gJ, pB, pC, pD, pE int64
	var pF, pG, pH, pI, gK, gL, pJ, jF, jG, pK, vP, jH, pL, vQ, gM, vR int64
	var vS, vT, jI, pM, pN, vU, pO, pP, pQ, vV, gN, vW, vX, vY, jJ, pR int64
	var pS, vZ, pT, jK, dz, pU, v0, pV, dA, pW, pX, gO, jL, pY, jM, pZ int64
	var p0, jN, jO, p1, p2, p3, p4, p5, p6, p7, gP, p8, p9, jP, qa, qb int64
	var qc, qd, qe, jQ, cK, v1, jR, v2, v3, cL, qf, v4, qg, v5, v6, v7 int64
	var qh, a3, dB, qi, eU, v8, jS, qj, qk, v9, jT, gQ, ql, wa, qm, wb int64
	var qn, wc int64
	var jU, jV, qo, wd, we, wf, bC, jW, qp, eV, jX, jY float64
	_, _, _, _, _, _, _, _ = qG, qI, qQ, rx, uA, uI, vq, vs
	gR = 0
	qq = m.G0
	eW = qq - 176
	m.G0 = eW
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	jZ = qr & 2
	if jZ == gR {
		goto a6
	}
	qs = *(*int32)(unsafe.Add(a, uint32(l2)))
	j0 = qs
	j1 = l2 + 4
a7:
	b = l0
	P = l1
	cM = gR
	c = eW
	cN = j1
	d = j0
	g = jZ
	h = eW + 72
	n = eW + 96 | 1
m:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if j2 == 37 {
		goto a8
	}
	if j2 == 0 {
		t = c
		goto b
	}
	j3 = 37
	j4 = Fn28014(m, P, j3)
	a = m.M
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	if qt == j3 {
		goto a9
	}
	gS = 0
ba:
	if gS == 0 {
		goto bb
	}
	dC = gS
bc:
	eX = dC - P
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j6 = eX + j5
	qv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(qv) <= uint32(j6) {
		goto bd
	}
	if P == dC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j6
	if eX == 0 {
		goto Q
	}
	qx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, qx+j5, P, eX)
Q:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if qy == 0 {
		t = c
		goto b
	}
	gT = dC
	dD = P
be:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(gT)+1)))
	if j7 != 0 {
		goto bf
	}
	oP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oQ = oP + 1
	vw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(vw) <= uint32(oQ) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oQ
	vy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vz = 37
	*(*uint8)(unsafe.Add(a, uint32(vy+oP))) = uint8(vz)
	t = c
b:
	m.G0 = t + 176
	return
a6:
	j0 = gR
	j1 = l2
	goto a7
a8:
	gT = P
	dD = cM
	goto be
a9:
	gS = j4
	goto ba
bb:
	qu = Fn28022(m, P)
	a = m.M
	dC = qu + P
	goto bc
bd:
	Fn19934(m, b, P, eX)
	a = m.M
	qw = m.ExcPending
	if qw == 0 {
		goto Q
	}
a:
	return
bf:
	cd = 0
	v = gT + 1
	eY = j7
	j = -1
	e = cN
	o = cd
	w = cd
	x = cd
	r = cd
	l = cd
	q = cd
	i = cd
bh:
	j8 = base.I32_extend8_s(eY)
	switch eY&255 - 32 {
	case 0, 11:
		goto bi
	case 1:
		goto bj
	default:
		cq = j8
		Y = j
		y = e
		Q = o
		aM = w
		cr = x
		a5 = r
		z = v
		ab = l
		an = q
		A = i
	case 3:
		goto bk
	case 10:
		goto bl
	case 12:
		goto bm
	case 13:
		cg = v
		ch = 1
		ci = j
		cj = e
		ck = o
		cl = w
		cm = x
		cn = r
		co = l
		cp = q
		goto j
	case 14:
		goto bn
	case 16:
		goto bo
	case 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto bp
	case 76:
		goto bq
	}
x:
	aN = base.I32_rem_u_s(cq, int32(23))
	e7 = aN * 7
	qT = int32(*(*int8)(unsafe.Add(a, uint32(e7)+uint32(_consts[249]))))
	if cq == qT {
		goto br
	}
	g7 = cq
	fb = 0
	a7 = Y
	ad = y
	aP = Q
	cX = aM
	fc = cr
	cY = a5
	ae = z
	bE = ab
	cZ = an
	af = A
	g8 = e7 + 23763936
ao:
	cs = int32(*(*int8)(unsafe.Add(a, uint32(g8)+6)))
	g9 = cs * 7
	fd = g9 + 23763936
	qW = int32(*(*int8)(unsafe.Add(a, uint32(g9)+uint32(_consts[249]))))
	if qW != g7 {
		t = c
		goto b
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+uint32(_consts[250]))))
	switch qX {
	case 0, 15:
		goto bs
	case 1, 2, 3:
		c4 = a7
		a9 = ad
		aj = aP
		bO = cX
		fj = fc
		cu = cs
		c5 = cY
		bP = ae
		c6 = bE
		c7 = cZ
		bQ = af
		fk = fd
		goto y
	case 4:
		c8 = ad
		dR = ae
		dS = af
		goto z
	case 5, 6:
		aS = a7
		dc = ad
		ba = aP
		fv = cs
		dW = cY
		bb = ae
		bc = af
		goto A
	case 7:
		fm = ad
		fn = aP
		fo = ae
		fp = af
		goto B
	case 8:
		c9 = a7
		ao = ad
		dT = aP
		cw = ae
		bS = af
		goto C
	case 9, 10, 14:
		dZ = a7
		aT = ad
		fx = aP
		aU = cs
		d0 = cY
		fy = ae
		fz = bE
		fA = af
		goto D
	case 11:
		B = ad
		J = ae
		fH = bE
		K = af
		goto E
	case 12:
		d2 = ad
		fC = cY
		fD = ae
		fE = af
		goto F
	case 13:
		dI = a7
		dJ = ad
		dK = aP
		fh = cX
		c3 = cs
		dL = ae
		dM = bE
		dN = cZ
		dO = af
		dP = fd
		goto G
	case 16:
		c2 = fb
		bF = a7
		bG = ad
		bH = aP
		ct = cX
		bI = fc
		a8 = cs
		bJ = ae
		bK = bE
		bL = cZ
		bM = af
		bN = fd
		goto n
	default:
		t = c
		goto b
	}
c:
	eP = W - p
	if 0 < eP {
		goto bt
	}
	oN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	oO = oN + p
	vc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(vc) <= uint32(oO) {
		goto bu
	}
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = oO
	if p == 0 {
		goto g
	}
	ve = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, ve+oN, u, p)
g:
	if s != 0 {
		goto bv
	}
bw:
	b = f
	P = F + 1
	cM = u
	c = C
	cN = D
	d = E
	g = G
	h = H
	n = I
	goto m
H:
	if gh&255 != 0 {
		goto bx
	}
	by = dr
by:
	if by < 37 {
		goto bz
	}
	qi = base.I64_extend_i32_u(by + 10)
	if dt&255 != 0 {
		goto bA
	}
	eU = qi
bB:
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+20)))
	if uK != 0 {
		t = aL
		goto b
	}
	v8 = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+8)))
	if uint64(eU) <= uint64(v8) {
		goto ap
	}
	oa = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if uint64(eU) <= uint64(base.I64_extend_i32_u(oa)) {
		goto ap
	}
	uL = 18
	*(*uint8)(unsafe.Add(a, uint32(ai)+20)) = uint8(uL)
	if oa != 0 {
		goto bC
	}
bD:
	ob = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ob == 0 {
		t = aL
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ob)+268))
	if gl == 0 {
		t = aL
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = 18
	uN = *(*int32)(unsafe.Add(a, uint32(gl)+40))
	*(*int32)(unsafe.Add(a, uint32(gl)+40)) = uN + 1
	t = aL
	goto b
R:
	ai = b0
	dB = 0
	aL = b1
	dr = b2
	eM = b3
	ga = al
	gb = b4
	ds = eK
	dt = b5
	gc = b6
	gd = a0
	ge = b7
	gf = bf
	gg = 0
	gh = b8
	gi = b9
	du = ca
	gj = cb
	gk = cc
	goto H
h:
	if a3 == 0 {
		goto bE
	}
	n7 = bs
bF:
	ai = bg
	dB = a3
	aL = bh
	dr = bi
	eM = bj
	ga = bk
	gb = bl
	ds = bm
	dt = bn
	gc = bo
	gd = bp
	ge = bq
	gf = br
	gg = n7
	gh = bt
	gi = bu
	du = bv
	gj = bw
	gk = bx
	goto H
S:
	if bf != 0 {
		goto bG
	}
	if i8 == 2 {
		goto bH
	}
	v7 = int64(*(*uint32)(unsafe.Add(a, uint32(a0))))
	n6 = a0 + 4
	qh = v7
bI:
	bg = b0
	a3 = qh
	bh = b1
	bi = b2
	bj = b3
	bk = al
	bl = b4
	bm = 0
	bn = b5
	bo = b6
	bp = n6
	bq = b7
	br = bf
	bs = cG
	bt = b8
	bu = b9
	bv = ca
	bw = cb
	bx = cc
	goto h
T:
	b0 = b
	i8 = iX
	b1 = c
	b2 = iY
	a0 = iZ
	b3 = i0
	al = d
	b4 = i1
	b5 = 0
	b6 = i2
	b7 = i3
	bf = g
	cG = i4
	b8 = i5
	b9 = i6
	ca = i7
	cb = h
	cc = n
	goto S
o:
	qf = cL >> 63
	if cL < 0 {
		goto bJ
	}
	n3 = ey
bK:
	bg = es
	a3 = cL ^ qf - qf
	bh = et
	bi = eu
	bj = ev
	bk = ew
	bl = ex
	bm = n3
	bn = ez
	bo = eA
	bp = eB
	bq = eC
	br = eD
	bs = eE
	bt = eF
	bu = eG
	bv = eH
	bw = eI
	bx = eJ
	goto h
I:
	jR = 0
	iV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ut = *(*int32)(unsafe.Add(a, uint32(V)))
	if ut <= iV {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = iV + 1
	uu = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(uu+iV<<2)))
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(cF)+16)))
	if iW&36 != 0 {
		goto bM
	}
	if iW&8 != 0 {
		goto bN
	}
	if iW&18 == 0 {
		goto bO
	}
	uv = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if uv == 0 {
		goto bP
	}
	uw = m.G0
	n2 = 16
	er = uw - n2
	m.G0 = er
	*(*int64)(unsafe.Add(a, uint32(er)+8)) = 0
	ux = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	uy = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+18)))
	uA = Fn20109(m, ux, er+8, uy, uz)
	a = m.M
	v3 = *(*int64)(unsafe.Add(a, uint32(er)+8))
	m.G0 = er + n2
	es = av
	cL = v3
	et = aw
	eu = ax
	ev = az
	ew = V
	ex = aA
	ey = aZ
	ez = aB
	eA = aC
	eB = ay
	eC = aD
	eD = aE
	eE = aF
	eF = aG
	eG = aH
	eH = aI
	eI = aJ
	eJ = aK
	goto o
U:
	f = b
	W = iS
	p = iP
	u = iQ
	C = c
	D = iR
	s = 0
	E = d
	F = iT
	G = g
	X = iU
	H = h
	I = n
	goto c
V:
	nD = cu & -9
	if nD == 3 {
		goto bQ
	}
	be = dQ
	iD = base.B2i32(nD == 1)
	iE = c5
bR:
	nG = dk - 1
	if iD != 0 {
		goto bS
	}
	aX = nG
bT:
	nH = 0
	if nH < aX {
		goto bU
	}
	nI = nH
bV:
	jQ = base.I64_extend_i32_u(nI) + (base.I64_extend_i32_s(be) + base.I64_extend_i32_u(aj)) + 10
	nJ = fj & 255
	if nJ == 0 {
		cK = jQ
		goto aq
	}
	if aX <= 0 {
		cK = jQ
		goto aq
	}
	tU = base.I32_div_u_s(aX+2, int32(3))
	cK = jQ + base.I64_extend_i32_u(tU)
aq:
	v1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v1 <= cK+base.I64_extend_i32_u(nK) {
		goto bW
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nL = t7 + nK
bX:
	f6 = 0
	aY = nL
bY:
	nM = f5 & 255
	if nM != 0 {
		goto bZ
	}
	dl = aY
b0:
	if aX < 0 {
		goto b1
	}
	if nJ != 0 {
		goto b2
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aX < nP {
		goto b3
	}
	cD = nP
b4:
	if cD != 0 {
		goto b5
	}
b6:
	iI = cD + dl
	iJ = aX - cD
	if iJ < 0 {
		eh = iJ
		ei = cD
		dn = iI
		goto W
	}
	iK = iJ + 1
	if iK != 0 {
		goto b7
	}
b8:
	eh = -1
	ei = cD
	dn = iK + iI
W:
	nQ = (c6 | base.B2i32(0 < be) | c5) & 255
	if nQ != 0 {
		goto b9
	}
	ej = dn
ca:
	if eh == -1 {
		do = ej
		cE = be
		goto ar
	}
	if be <= 0 {
		do = ej
		cE = be
		goto ar
	}
	nR = eh ^ -1
	if uint32(be) < uint32(nR) {
		goto cb
	}
	ek = nR
cc:
	if ek != 0 {
		goto cd
	}
ce:
	do = ek + ej
	cE = be - ek
ar:
	if cE <= 0 {
		eo = do
		goto X
	}
	ug = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iL = ug - ei
	if 0 < iL {
		goto cf
	}
	em = do
	en = cE
cg:
	if en <= 0 {
		eo = em
		goto X
	}
	if iE&255 != 0 {
		eo = em
		goto X
	}
	if en != 0 {
		goto ch
	}
ci:
	au = em + en
p:
	if iD != 0 {
		goto cj
	}
	eq = au
ck:
	dp = eq - aY
	if aj <= dp {
		dq = dp
		goto Y
	}
	bZ = aj - dp
	if bQ&255 != 0 {
		goto cl
	}
	if c7&255 == 0 {
		goto cm
	}
	n0 = base.B2i32(nM != 0)
	iO = aY + n0
	n1 = dp - n0
	if n1 != 0 {
		goto cn
	}
co:
	if bZ == 0 {
		goto Z
	}
	base.MemoryFill(m, iO, int32(48), bZ)
Z:
	dq = aj
Y:
	if f6 != 0 {
		goto cp
	}
	ur = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ur + dq
	us = 0
	*(*uint8)(unsafe.Add(a, uint32(dq+aY))) = uint8(us)
	P = bP + 1
	cM = eq
	cN = aQ
	goto m
as:
	jy = base.I64_reinterpret_f64(jW)
	mH = 2047
	id = base.I32_wrap_i64(int64(uint64(jy)>>52)) & mH
	if id == mH {
		goto cq
	}
	jz = jy & 4503599627370495
	mI = 18
	if uint32(bR-mI) < 4294967279 {
		goto cr
	}
	ig = bR + 1
cs:
	if id == 0 {
		goto ct
	}
	gI = jz<<11 | int64(-9223372036854775807-1)
	ih = id - 1086
cu:
	aV = ig + (ih*-78913-4971520)>>18
	fR = c + 172
	if aV < 0 {
		goto cv
	}
	if uint32(aV) <= 26 {
		goto cw
	}
	mN = 27
	mO = base.I32_div_u_s(aV, mN)
	ij = mO + 13
	pl = *(*int64)(unsafe.Add(a, uint32(ij<<3)+uint32(_consts[251])))
	mP = aV - mO*mN
	if mP != 0 {
		mS = mP
		jA = pl
		mT = ij
		goto at
	}
	pm = pl
	mQ = ij
cx:
	th = *(*int32)(unsafe.Add(a, uint32(mQ<<2)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(fR))) = th
	dx = pm
aa:
	py = 0
	dy = 32
	pz = int64(uint64(gI) >> (uint(dy) % 64))
	pA = int64(uint64(dx) >> (uint(dy) % 64))
	gJ = 4294967295
	pB = gI & gJ
	pC = dx & gJ
	pD = pB * pC
	pE = int64(uint64(pD)>>(uint(dy)%64)) + pB*pA
	pF = pC*pz + pE&gJ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dx*py + py*gI + pz*pA + int64(uint64(pE)>>(uint(dy)%64)) + int64(uint64(pF)>>(uint(dy)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = pD&gJ | pF<<(uint(dy)%64)
	mX = aV*108853>>15 + ih
	pG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ig == 18 {
		goto cy
	}
	gK = int64(uint64(pG) >> (uint(base.I64_extend_i32_u(mX^-1)) % 64))
cz:
	mY = 20
	if 10 <= uint64(gK) {
		goto cA
	}
	il = mY
	jG = gK
cB:
	if jG != 0 {
		goto cC
	}
	dh = il
cD:
	ec = 20 - dh
	fS = ec - aV
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fS
	if 0 < bR {
		goto cE
	}
	fT = dh + h
	im = fS - bR
	if im == 0 {
		goto cF
	}
	if im <= 0 {
		cC = fT
		dj = ec
		goto q
	}
	ed = im
	k = fT
	bX = ec
	fU = fS
au:
	if kW != 0 {
		goto cG
	}
	fV = 16
cH:
	if base.B2i32(bX <= fV)&base.B2i32(bX <= ed) != 0 {
		cC = k
		dj = bX
		goto q
	}
	if uint32(ed) < uint32(fV) {
		goto cI
	}
	io = fV
cJ:
	if io != 17 {
		aW = io
		goto r
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	if m3 == 57 {
		goto cK
	}
	if bX <= fU {
		goto av
	}
	ip = 17
	if m3 != 48 {
		aW = ip
		goto r
	}
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	if tB != 48 {
		aW = ip
		goto r
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+13)))
	if tC != 48 {
		aW = ip
		goto r
	}
av:
	ee = 12
cL:
	fW = ee - 1
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(ee+k))))
	if tD == 48 {
		ee = fW
		goto cL
	}
	vP = int64(*(*int8)(unsafe.Add(a, uint32(k))))
	jH = vP - 48
	m4 = 2
	fX = fW + m4
	if fX < m4 {
		dz = jH
		di = fX
		goto J
	}
	if 3 <= uint32(fW) {
		goto cM
	}
	pM = jH
	m7 = 1
cN:
	iq = k + m7
	m8 = ee & 3
	pN = pM
cO:
	vU = int64(*(*int8)(unsafe.Add(a, uint32(iq))))
	pO = vU + pN*10 - 48
	m9 = 1
	na = m8 - m9
	if na != 0 {
		iq = iq + m9
		m8 = na
		pN = pO
		goto cO
	}
	dz = pO
	di = fX
J:
	f2 = bX - (di + aV)
	qp = float64(0)
	tE = m.G0
	f3 = tE - 16
	m.G0 = f3
	if f2 < -348 {
		eV = qp
		goto K
	}
	if 347 < f2 {
		goto cP
	}
	pU = base.I64_clz(dz)
	nl = base.I32_wrap_i64(pU)
	nm = f2 * 108853 >> 15
	it = nl - nm - 11
	if 1075 <= it {
		goto cQ
	}
	iu = it
cR:
	v0 = Fn19941(m, f2, f3+12)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	pV = v0 + base.I64_extend_i32_u(base.B2i32(iv != 0))
	dA = 32
	pW = int64(uint64(pV) >> (uint(dA) % 64))
	pX = dz << (uint(pU) % 64)
	gO = 4294967295
	jL = pX & gO
	pY = pW * jL
	jM = int64(uint64(pX) >> (uint(dA) % 64))
	pZ = pV & gO
	p0 = pZ * jM
	jN = pY&gO + int64(uint64(pZ*jL)>>(uint(dA)%64)) + p0&gO
	jO = int64(uint64(pY)>>(uint(dA)%64)) + pW*jM + int64(uint64(p0)>>(uint(dA)%64)) + int64(uint64(jN)>>(uint(dA)%64))
	p1 = -1
	p2 = base.I64_extend_i32_u(nl - (iu + nm) - 3)
	if jO&(p1<<(uint(p2)%64)^p1) != 0 {
		goto cS
	}
	if iv != 0 {
		goto cT
	}
	nn = 0
cU:
	p3 = base.I64_extend_i32_u(nn)
	p4 = 32
	p5 = int64(uint64(int64(uint64(jL*p3)>>(uint(p4)%64))+p3*jM) >> (uint(p4) % 64))
	p6 = jO - base.I64_extend_i32_u(base.B2i32(uint64(jN&4294967295) < uint64(p5)))
	p7 = base.I64_extend_i32_u(base.B2i32(1 < uint32(base.I32_wrap_i64(jN)-base.I32_wrap_i64(p5))))
cV:
	gP = int64(uint64(p6) >> (uint(p2) % 64))
	tF = base.B2i32(36028797018963965 < uint64(gP))
	no = iu - tF
	if no < -971 {
		eV = math.Float64frombits(uint64(0x7ff0000000000000))
		goto K
	}
	p8 = gP | p7
	p9 = 1
	if 36028797018963965 < uint64(gP) {
		goto cW
	}
	jP = p8
cX:
	qa = 2
	qb = 1
	qc = jP + int64(uint64(jP)>>(uint(qa)%64))&qb + qb
	qd = int64(uint64(qc) >> (uint(qa) % 64))
	if qc&18014398509481984 != 0 {
		goto cY
	}
	qe = qd
cZ:
	eV = base.F64_reinterpret_i64(qe)
K:
	m.G0 = f3 + 16
	if base.F64_ne(eV, jW) != 0 {
		goto c0
	}
	np = di + 1
c1:
	aW = np
r:
	tG = int32(*(*int8)(unsafe.Add(a, uint32(k+aW))))
	if tG < 53 {
		goto c2
	}
	nq = aW
c3:
	nr = 1
	iw = nq - nr
	ix = iw + k
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	ns = tH + nr
	*(*uint8)(unsafe.Add(a, uint32(ix))) = uint8(ns)
	if base.I32_extend8_s(ns) < 58 {
		goto c4
	}
	tI = 48
	*(*uint8)(unsafe.Add(a, uint32(ix))) = uint8(tI)
	if iw != 0 {
		nq = iw
		goto c3
	}
	iy = 1
	nt = k - iy
	tJ = 49
	*(*uint8)(unsafe.Add(a, uint32(nt))) = uint8(tJ)
	tK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = tK + iy
	cC = nt
	dj = aW + iy
q:
	iz = dj + 1
c5:
	nu = iz - 1
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(iz+cC-2))))
	if tL == 48 {
		iz = nu
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nu
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+94)))
	nv = tM
	iA = cC
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iA
	switch nv & 255 {
	case 0:
		goto c7
	default:
	case 2:
		goto c8
	}
	if c7&255 != 0 {
		goto c9
	}
	tO = int32(*(*uint8)(unsafe.Add(a, _consts[253])))
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(tO)
	tP = *(*int32)(unsafe.Add(a, _consts[254]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = tP
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+93)))
	if tQ != 45 {
		goto da
	}
db:
	iB = c + 96
dc:
	tR = Fn28022(m, iB)
	a = m.M
	iP = tR & 1073741823
	iQ = iB
	iR = aQ
	iS = aj
	iT = bP
	iU = bQ
	goto U
aw:
	mG = 0
	f = mv
	W = mG
	p = mG
	u = mw
	C = mx
	D = my
	s = mz
	E = mA
	F = mB
	G = mC
	X = mD
	H = mE
	I = mF
	goto c
i:
	if cB&255 == 0 {
		goto dd
	}
	if ak <= 0 {
		goto de
	}
	if N <= 0 {
		goto df
	}
	mj = N & 3
	if mj == 0 {
		goto dg
	}
	ia = N
	mk = mj
	ml = ak
dh:
	mm = 1
	mn = ia - mm
	tc = int32(*(*int8)(unsafe.Add(a, uint32(ia+(ah-1)))))
	mo = ml + base.B2i32(tc < -64)
	mp = mk - mm
	if mp != 0 {
		ia = mn
		mk = mp
		ml = mo
		goto dh
	}
	mq = mn
	ib = mo
di:
	if uint32(N) < 4 {
		goto dj
	}
	ic = mq + 4
	mr = ib
dk:
	fP = ic + ah
	td = int32(*(*int8)(unsafe.Add(a, uint32(fP-5))))
	fQ = -64
	te = int32(*(*int8)(unsafe.Add(a, uint32(fP-6))))
	tf = int32(*(*int8)(unsafe.Add(a, uint32(fP-7))))
	tg = int32(*(*int8)(unsafe.Add(a, uint32(fP-8))))
	ms = mr + base.B2i32(td < fQ) + base.B2i32(te < fQ) + base.B2i32(tf < fQ) + base.B2i32(tg < fQ)
	mt = 4
	mu = ic - mt
	if mt < mu {
		ic = mu
		mr = ms
		goto dk
	}
	f = b
	W = ms
	p = N
	u = ah
	C = c
	D = aq
	s = ar
	E = d
	F = as
	G = g
	X = at
	H = h
	I = n
	goto c
ax:
	tb = Fn28022(m, h9)
	a = m.M
	N = tb & 2147483647
	ah = h9
	aq = mh
	ar = mi
	ak = ba
	cB = dW
	as = bb
	at = bc
	goto i
ab:
	if aS < 0 {
		h9 = ap
		mh = cz
		mi = cA
		goto ax
	}
	if dW&255 != 0 {
		goto dl
	}
	h8 = 0
	if aS == h8 {
		goto dm
	}
	fO = h8
dn:
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(fO+ap))))
	if ta == 0 {
		goto do
	}
	mg = fO + 1
	if aS != mg {
		fO = mg
		goto dn
	}
	f = b
	W = ba
	p = aS
	u = ap
	C = c
	D = cz
	s = cA
	E = d
	F = bb
	G = g
	X = bc
	H = h
	I = n
	goto c
ay:
	ap = lo
	cz = fw
	cA = lp
	goto ab
L:
	ap = aa
	cz = fw
	cA = aa
	goto ab
M:
	eS = a2 + gC + 3
	if eS < 71 {
		goto dp
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if sQ != 0 {
		t = c
		goto b
	}
	vL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if uint64(eS) <= uint64(vL) {
		goto az
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint64(eS) <= uint64(base.I64_extend_i32_u(l7)) {
		goto az
	}
	sR = 18
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(sR)
	if l7 != 0 {
		goto dq
	}
dr:
	l8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if l8 == 0 {
		t = c
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l8)+268))
	if fM == 0 {
		t = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = 18
	sT = *(*int32)(unsafe.Add(a, uint32(fM)+40))
	*(*int32)(unsafe.Add(a, uint32(fM)+40)) = sT + 1
	t = c
	goto b
ac:
	if aU == 21 {
		goto aA
	}
	if gB != 0 {
		goto aA
	}
	a2 = gz
	gC = gA
	cx = hS
	fL = 1
	goto M
aB:
	o8 = 0
	gz = o6
	gA = o7
	gB = o8
	jv = o8
	goto ac
ds:
	o5 = 0
	if lu == 0 {
		goto dt
	}
	a2 = o5
	gC = 0
	cx = hS
	fL = 1
	goto M
d:
	mv = b
	mw = dD
	mx = c
	my = S + 4
	mz = 0
	mA = d
	mB = T
	mC = g
	mD = U
	mE = h
	mF = n
	goto aw
E:
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if sC&1 == 0 {
		t = c
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if fH&255 != 0 {
		goto du
	}
	if bW == 0 {
		S = B
		T = J
		U = K
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if d8 == 0 {
		S = B
		T = J
		U = K
		goto d
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l4 = l3 + d8
	sL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(sL) <= uint32(l4) {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	if d8 == 0 {
		goto aC
	}
	sN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, sN+l3, lZ, d8)
aC:
	fK = *(*int32)(unsafe.Add(a, uint32(b)))
	if fK == 0 {
		S = B
		T = J
		U = K
		goto d
	}
	sO = *(*int32)(unsafe.Add(a, uint32(fK)+68))
	if sO != -2 {
		S = B
		T = J
		U = K
		goto d
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(fK)+268))
	if l5 == 0 {
		S = B
		T = J
		U = K
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l5)+244))
	if d9 == 0 {
		S = B
		T = J
		U = K
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bW)))
	if uint32(hY) < uint32(d9) {
		S = B
		T = J
		U = K
		goto d
	}
	sP = Fn28022(m, d9)
	a = m.M
	if uint32(sP+d9) <= uint32(hY) {
		S = B
		T = J
		U = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(fK)+68)) = hY - d9
	S = B
	T = J
	U = K
	goto d
F:
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if r5&1 == 0 {
		t = c
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d2)))
	bV = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if bV == 0 {
		goto aD
	}
	if fC&255 != 0 {
		goto aD
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r6 = Fn28022(m, bV)
	a = m.M
	d3 = r6 & 1073741823
	lE = lD + d3
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(r7) <= uint32(lE) {
		goto dw
	}
	if d3 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lE
	if d3 == 0 {
		goto e
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, r9+lD, bV, d3)
e:
	hX = 0
aE:
	lS = 0
	f = b
	W = lS
	p = lS
	u = dD
	C = c
	D = d2 + 4
	s = hX
	E = d
	F = fD
	G = g
	X = fE
	H = h
	I = n
	goto c
D:
	if g != 0 {
		goto dx
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	bT = r1
	de = aT + 4
s:
	r2 = base.B2i32(aU == 12)
	lt = 0
	hS = r2 & base.B2i32(bT != lt)
	r3 = base.B2i32(aU == 4)
	lu = r3 | base.B2i32(fz&255 == lt)
	if aU == 4 {
		goto dy
	}
	df = 39
dz:
	if aU == 12 {
		goto dA
	}
	lv = 9247502
dB:
	if bT != 0 {
		goto dC
	}
	bU = lv
dD:
	if dZ == 0 {
		goto ds
	}
	oT = 0
	eQ = oT
	jq = oT
	oU = base.I64_extend_i32_s(dZ)
dE:
	lw = base.I32_wrap_i64(eQ)
	hT = int32(*(*int8)(unsafe.Add(a, uint32(bU+lw))))
	if hT != 0 {
		goto dF
	}
	bz = eQ
	eR = jq
dG:
	if lu != 0 {
		a2 = bz
		gC = eR
		cx = hS
		fL = 1
		goto M
	}
	if bz <= 0 {
		o6 = bz
		o7 = eR
		goto aB
	}
	dv = 0
	if bz != 1 {
		goto dH
	}
	o2 = dv
	o3 = dv
	o4 = dv
dI:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(bU+base.I32_wrap_i64(o4)))))
	gz = bz
	gA = eR
	gB = o2 + base.I64_extend_i32_u(base.B2i32(uint32(lC) < 32))
	jv = o3 + base.I64_extend_i32_u(base.B2i32(lC == 92))
	goto ac
A:
	if g != 0 {
		goto dJ
	}
	fw = dc + 4
	aa = *(*int32)(unsafe.Add(a, uint32(dc)))
	if aa != 0 {
		goto dK
	}
	lo = 9357320
dL:
	lp = 0
	if fv != 7 {
		goto ay
	}
	if aa == 0 {
		goto ay
	}
	rI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if rI != 0 {
		goto L
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if rJ == 0 {
		goto L
	}
	if ba != 0 {
		goto L
	}
	if 0 <= aS {
		goto L
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if rK != 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	if dY == 0 {
		goto ad
	}
	rL = *(*int32)(unsafe.Add(a, uint32(dY)+360))
	if uint32(rL) <= uint32(aa) {
		goto ad
	}
	rM = *(*int32)(unsafe.Add(a, uint32(dY)+348))
	if uint32(rM) <= uint32(aa) {
		hP = 128
		goto aF
	}
	rN = *(*int32)(unsafe.Add(a, uint32(dY)+352))
	if uint32(aa) < uint32(rN) {
		goto ad
	}
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(dY)+310)))
	hP = rO
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hP
	rS = Fn28022(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rS & 2147483647
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	rU = rT | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(rU)
	lq = 0
	f = b
	W = lq
	p = lq
	u = aa
	C = c
	D = fw
	s = lp
	E = d
	F = bb
	G = g
	X = bc
	H = h
	I = n
	goto c
C:
	if g != 0 {
		goto dN
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(ag) <= 127 {
		goto dO
	}
	if uint32(ag) <= 2047 {
		goto dP
	}
	if uint32(ag) <= 65535 {
		goto dQ
	}
	hJ = 63
	hK = 128
	rn = ag&hJ | hK
	*(*uint8)(unsafe.Add(a, uint32(c)+99)) = uint8(rn)
	ro = int32(uint32(ag)>>6)&hJ | hK
	*(*uint8)(unsafe.Add(a, uint32(c)+98)) = uint8(ro)
	rp = int32(uint32(ag)>>12)&hJ | hK
	*(*uint8)(unsafe.Add(a, uint32(c)+97)) = uint8(rp)
	rq = int32(uint32(ag)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(rq)
	fq = 4
ae:
	R = fq
	aR = ao + 4
k:
	fr = c + 96
	fs = 1
	ft = 0
	if c9 < 2 {
		N = R
		ah = fr
		aq = aR
		ar = ft
		ak = dT
		cB = fs
		as = cw
		at = bS
		goto i
	}
	k6 = c9 - 1
	fu = dT - k6
	if fu < 2 {
		dV = fu
		goto aG
	}
	if bS&255 != 0 {
		dV = fu
		goto aG
	}
	vH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	k7 = fu - 1
	oR = base.I64_extend_i32_u(k7)
	vI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	if uint64(vH) <= uint64(oR+vI) {
		goto dR
	}
	k9 = k7
dS:
	la = k9 + 1
dT:
	lb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lb + hL
	rs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rt = 32
	*(*uint8)(unsafe.Add(a, uint32(lb+rs))) = uint8(rt)
	lc = la - hL
	if uint32(hL) < uint32(lc) {
		la = lc
		goto dT
	}
dU:
	dV = 0
aG:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+16))
	le = ld + R
	ru = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ru) <= uint32(le) {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = le
	if R == 0 {
		goto aH
	}
	rw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, rw+ld, c+96, R)
aH:
	if c9 == 2 {
		N = R
		ah = fr
		aq = aR
		ar = ft
		ak = dV
		cB = fs
		as = cw
		at = bS
		goto i
	}
	hM = k6
	jo = 1
dW:
	vJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	oS = base.I64_extend_i32_u(hM - 1)
	if jo < oS {
		goto dX
	}
	gy = oS
dY:
	jp = gy * base.I64_extend_i32_u(R)
	vK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	if vJ <= jp+vK {
		goto dZ
	}
d0:
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if rz != 0 {
		N = R
		ah = fr
		aq = aR
		ar = ft
		ak = dV
		cB = fs
		as = cw
		at = bS
		goto i
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	db = base.I32_wrap_i64(jp)
	lg = lf + (hN - db)
	lh = db + hN
	rA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(rA) <= uint32(lh) {
		goto d1
	}
	if db == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lh
	if db == 0 {
		goto af
	}
	base.MemoryCopy(m, hN+lf, lg, db)
af:
	li = hM - base.I32_wrap_i64(gy)
	if 1 < li {
		hM = li
		jo = gy << 1
		goto dW
	}
	N = R
	ah = fr
	aq = aR
	ar = ft
	ak = dV
	cB = fs
	as = cw
	at = bS
	goto i
B:
	ra = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(ra)
	iP = 1
	iQ = c + 96
	iR = fm
	iS = fn
	iT = fo
	iU = fp
	goto U
z:
	if g != 0 {
		mv = b
		mw = dD
		mx = c
		my = c8
		mz = 0
		mA = d
		mB = dR
		mC = g
		mD = dS
		mE = h
		mF = n
		goto aw
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(c8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(q8))) = q9
	S = c8
	T = dR
	U = dS
	goto d
y:
	if g != 0 {
		goto d2
	}
	kS = (a9 + 7) & -8
	wf = *(*float64)(unsafe.Add(a, uint32(kS)))
	aQ = kS + 8
	bC = wf
t:
	kT = 100000000
	if kT <= c4 {
		goto d3
	}
	kU = c4
d4:
	if c4 < 0 {
		goto d5
	}
	cv = kU
d6:
	q4 = base.B2i32(cu != 10)
	if q4 == 0 {
		goto d7
	}
	if cu&-9 == 3 {
		goto d8
	}
	bR = cv + 1
	dQ = cv
aI:
	q5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+94)) = uint8(q5)
	kW = c5 & 255
	if base.F64_lt(bC, float64(0)) != 0 {
		goto d9
	}
	q7 = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(q7)
	if base.F64_ne(bC, float64(0)) != 0 {
		jW = bC
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9213763
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 4294967297
	dk = 1
	f5 = bO
	goto V
aJ:
	kR = (kG + 7) & -8
	vF = *(*int64)(unsafe.Add(a, uint32(kR)))
	es = b
	cL = vF
	et = c
	eu = kF
	ev = kH
	ew = d
	ex = kI
	ey = kJ
	ez = kK
	eA = kL
	eB = kR + 8
	eC = kM
	eD = g
	eE = kN
	eF = kO
	eG = kP
	eH = kQ
	eI = h
	eJ = n
	goto o
ea:
	kE = 0
	if g != 0 {
		av = b
		aw = c
		ax = j
		ay = e
		az = o
		V = d
		aA = fg
		aZ = w
		aB = kE
		aC = aO
		aD = Z
		aE = g
		aF = l
		aG = q
		aH = i
		aI = c1
		aJ = h
		aK = n
		goto I
	}
	kF = j
	kG = e
	kH = o
	kI = fg
	kJ = w
	kK = kE
	kL = aO
	kM = Z
	kN = l
	kO = q
	kP = i
	kQ = c1
	goto aJ
ag:
	vE = int64(*(*int32)(unsafe.Add(a, uint32(fi))))
	es = ho
	cL = vE
	et = hp
	eu = hq
	ev = hr
	ew = hs
	ex = ht
	ey = hu
	ez = hv
	eA = hw
	eB = fi + 4
	eC = hx
	eD = hy
	eE = hz
	eF = hA
	eG = hB
	eH = hC
	eI = hD
	eJ = hE
	goto o
eb:
	if g != 0 {
		av = b
		aw = c
		ax = Y
		ay = y
		az = Q
		V = d
		aA = ff
		aZ = aM
		aB = fe
		aC = aN
		aD = z
		aE = g
		aF = ab
		aG = an
		aH = A
		aI = c0
		aJ = h
		aK = n
		goto I
	}
	ho = b
	hp = c
	hq = Y
	fi = y
	hr = Q
	hs = d
	ht = ff
	hu = aM
	hv = fe
	hw = aN
	hx = z
	hy = g
	hz = ab
	hA = an
	hB = A
	hC = c0
	hD = h
	hE = n
	goto ag
aK:
	hn = 0
	if g == hn {
		ho = b
		hp = c
		hq = hc
		fi = hd
		hr = he
		hs = d
		ht = hf
		hu = hg
		hv = hn
		hw = hh
		hx = hi
		hy = g
		hz = hj
		hA = hk
		hB = hl
		hC = hm
		hD = h
		hE = n
		goto ag
	}
	av = b
	aw = c
	ax = hc
	ay = hd
	az = he
	V = d
	aA = hf
	aZ = hg
	aB = hn
	aC = hh
	aD = hi
	aE = g
	aF = hj
	aG = hk
	aH = hl
	aI = hm
	aJ = h
	aK = n
	goto I
G:
	kD = 1
	hb = kD << (uint(c3) % 32)
	if hb&4182261 != 0 {
		iX = kD
		iY = dI
		iZ = dJ
		i0 = dK
		i1 = hb
		i2 = c3
		i3 = dL
		i4 = dM
		i5 = dN
		i6 = dO
		i7 = dP
		goto T
	}
	hc = dI
	hd = dJ
	he = dK
	hf = hb
	hg = fh
	hh = c3
	hi = dL
	hj = dM
	hk = dN
	hl = dO
	hm = dP
	goto aK
ec:
	fg = int32(1) << (uint(aO) % 32)
	if fg&4182261 == 0 {
		goto ea
	}
	iX = e9
	iY = j
	iZ = e
	i0 = o
	i1 = fg
	i2 = aO
	i3 = Z
	i4 = l
	i5 = q
	i6 = i
	i7 = c1
	goto T
ed:
	ha = int32(1) << (uint(a6) % 32)
	if ha&4182261 == 0 {
		hc = j
		hd = e
		he = o
		hf = ha
		hg = w
		hh = a6
		hi = ac
		hj = l
		hk = q
		hl = i
		hm = dG
		goto aK
	}
	iX = kC
	iY = j
	iZ = e
	i0 = o
	i1 = ha
	i2 = a6
	i3 = ac
	i4 = l
	i5 = q
	i6 = i
	i7 = dG
	goto T
ee:
	fe = 0
	ff = int32(1) << (uint(aN) % 32)
	if ff&4182261 == fe {
		goto eb
	}
	b0 = b
	i8 = kB
	b1 = c
	b2 = Y
	a0 = y
	b3 = Q
	al = d
	b4 = ff
	b5 = fe
	b6 = aN
	b7 = z
	bf = g
	cG = ab
	b8 = an
	b9 = A
	ca = c0
	cb = h
	cc = n
	goto S
n:
	dH = int32(1) << (uint(a8) % 32)
	if dH&4182261 != 0 {
		b0 = b
		i8 = c2
		b1 = c
		b2 = bF
		a0 = bG
		b3 = bH
		al = d
		b4 = dH
		b5 = bI
		b6 = a8
		b7 = bJ
		bf = g
		cG = bK
		b8 = bL
		b9 = bM
		ca = bN
		cb = h
		cc = n
		goto S
	}
	if g != 0 {
		av = b
		aw = c
		ax = bF
		ay = bG
		az = bH
		V = d
		aA = dH
		aZ = ct
		aB = bI
		aC = a8
		aD = bJ
		aE = g
		aF = bK
		aG = bL
		aH = bM
		aI = bN
		aJ = h
		aK = n
		goto I
	}
	if c2-2 != 0 {
		ho = b
		hp = c
		hq = bF
		fi = bG
		hr = bH
		hs = d
		ht = dH
		hu = ct
		hv = bI
		hw = a8
		hx = bJ
		hy = g
		hz = bK
		hA = bL
		hB = bM
		hC = bN
		hD = h
		hE = n
		goto ag
	}
	kF = bF
	kG = bG
	kH = bH
	kI = dH
	kJ = ct
	kK = bI
	kL = a8
	kM = bJ
	kN = bK
	kO = bL
	kP = bM
	kQ = bN
	goto aJ
bs:
	c2 = fb
	bF = a7
	bG = ad
	bH = aP
	ct = cX
	bI = 0
	a8 = cs
	bJ = ae
	bK = bE
	bL = cZ
	bM = af
	bN = fd
	goto n
ef:
	c1 = fa + 23763936
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[250]))))
	switch q0 {
	case 0, 15:
		goto ec
	case 1, 2, 3:
		c4 = j
		a9 = e
		aj = o
		bO = w
		fj = x
		cu = aO
		c5 = r
		bP = Z
		c6 = l
		c7 = q
		bQ = i
		fk = c1
		goto y
	case 4:
		c8 = e
		dR = Z
		dS = i
		goto z
	case 5, 6:
		aS = j
		dc = e
		ba = o
		fv = aO
		dW = r
		bb = Z
		bc = i
		goto A
	case 7:
		fm = e
		fn = o
		fo = Z
		fp = i
		goto B
	case 8:
		c9 = j
		ao = e
		dT = o
		cw = Z
		bS = i
		goto C
	case 9, 10, 14:
		dZ = j
		aT = e
		fx = o
		aU = aO
		d0 = r
		fy = Z
		fz = l
		fA = i
		goto D
	case 11:
		B = e
		J = Z
		fH = l
		K = i
		goto E
	case 12:
		d2 = e
		fC = r
		fD = Z
		fE = i
		goto F
	case 13:
		dI = j
		dJ = e
		dK = o
		fh = w
		c3 = aO
		dL = Z
		dM = l
		dN = q
		dO = i
		dP = c1
		goto G
	case 16:
		c2 = e9
		bF = j
		bG = e
		bH = o
		ct = w
		bI = x
		a8 = aO
		bJ = Z
		bK = l
		bL = q
		bM = i
		bN = c1
		goto n
	default:
		t = c
		goto b
	}
eg:
	dG = e8 + 23763936
	kC = 1
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[250]))))
	switch qZ {
	case 0, 15:
		goto ed
	case 1, 2, 3:
		c4 = j
		a9 = e
		aj = o
		bO = w
		fj = x
		cu = a6
		c5 = r
		bP = ac
		c6 = l
		c7 = q
		bQ = i
		fk = dG
		goto y
	case 4:
		c8 = e
		dR = ac
		dS = i
		goto z
	case 5, 6:
		aS = j
		dc = e
		ba = o
		fv = a6
		dW = r
		bb = ac
		bc = i
		goto A
	case 7:
		fm = e
		fn = o
		fo = ac
		fp = i
		goto B
	case 8:
		c9 = j
		ao = e
		dT = o
		cw = ac
		bS = i
		goto C
	case 9, 10, 14:
		dZ = j
		aT = e
		fx = o
		aU = a6
		d0 = r
		fy = ac
		fz = l
		fA = i
		goto D
	case 11:
		B = e
		J = ac
		fH = l
		K = i
		goto E
	case 12:
		d2 = e
		fC = r
		fD = ac
		fE = i
		goto F
	case 13:
		dI = j
		dJ = e
		dK = o
		fh = w
		c3 = a6
		dL = ac
		dM = l
		dN = q
		dO = i
		dP = dG
		goto G
	case 16:
		c2 = kC
		bF = j
		bG = e
		bH = o
		ct = w
		bI = x
		a8 = a6
		bJ = ac
		bK = l
		bL = q
		bM = i
		bN = dG
		goto n
	default:
		t = c
		goto b
	}
br:
	c0 = e7 + 23763936
	kB = 0
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[250]))))
	switch qY {
	case 0, 15:
		goto ee
	case 1, 2, 3:
		c4 = Y
		a9 = y
		aj = Q
		bO = aM
		fj = cr
		cu = aN
		c5 = a5
		bP = z
		c6 = ab
		c7 = an
		bQ = A
		fk = c0
		goto y
	case 4:
		c8 = y
		dR = z
		dS = A
		goto z
	case 5, 6:
		aS = Y
		dc = y
		ba = Q
		fv = aN
		dW = a5
		bb = z
		bc = A
		goto A
	case 7:
		fm = y
		fn = Q
		fo = z
		fp = A
		goto B
	case 8:
		c9 = Y
		ao = y
		dT = Q
		cw = z
		bS = A
		goto C
	case 9, 10, 14:
		dZ = Y
		aT = y
		fx = Q
		aU = aN
		d0 = a5
		fy = z
		fz = ab
		fA = A
		goto D
	case 11:
		B = y
		J = z
		fH = ab
		K = A
		goto E
	case 12:
		d2 = y
		fC = a5
		fD = z
		fE = A
		goto F
	case 13:
		dI = Y
		dJ = y
		dK = Q
		fh = aM
		c3 = aN
		dL = z
		dM = ab
		dN = an
		dO = A
		dP = c0
		goto G
	case 16:
		c2 = kB
		bF = Y
		bG = y
		bH = Q
		ct = aM
		bI = cr
		a8 = aN
		bJ = z
		bK = ab
		bL = an
		bM = A
		bN = c0
		goto n
	default:
		t = c
		goto b
	}
bq:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if g6 != 108 {
		goto eh
	}
	e9 = 2
	Z = v + e9
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	kA = base.I32_extend8_s(kz)
	aO = base.I32_rem_u_s(kA, int32(23))
	fa = aO * 7
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[249]))))
	if kz == qV {
		goto ef
	}
	g7 = kA
	fb = e9
	a7 = j
	ad = e
	aP = o
	cX = w
	fc = x
	cY = r
	ae = Z
	bE = l
	cZ = q
	af = i
	g8 = fa + 23763936
	goto ao
ei:
	cq = 0
	Y = ci
	y = cj
	Q = ck
	aM = cl
	cr = cm
	a5 = cn
	z = kw
	ab = co
	an = cp
	A = ch
	goto x
j:
	kw = cg + 1
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+1)))
	if kx != 0 {
		v = kw
		eY = kx
		j = ci
		e = cj
		o = ck
		w = cl
		x = cm
		r = cn
		l = co
		q = cp
		i = ch
		goto bh
	}
	goto ei
l:
	cg = cP
	ch = i
	ci = cQ
	cj = cR
	ck = cS
	cl = w
	cm = cT
	cn = cU
	co = cV
	cp = cW
	goto j
bn:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if g1 != 42 {
		goto ej
	}
	if g != 0 {
		goto ek
	}
	qR = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = qR
	cO = e + 4
u:
	if a4 == -2147483648 {
		goto el
	}
	ku = 0 - a4
em:
	if a4 < 0 {
		goto en
	}
	kv = a4
eo:
	qS = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	e3 = qS
	e4 = kv
	e5 = cO
	e6 = v + 2
aL:
	if e3 != 108 {
		cq = e3
		Y = e4
		y = e5
		Q = o
		aM = w
		cr = x
		a5 = r
		z = e6
		ab = l
		an = q
		A = i
		goto x
	}
	cP = e6 - 1
	cQ = e4
	cR = e5
	cS = o
	cT = x
	cU = r
	cV = l
	cW = q
	goto l
bl:
	if g != 0 {
		goto ep
	}
	qH = *(*int32)(unsafe.Add(a, uint32(e)))
	am = qH
	bD = e + 4
v:
	kj = 0
	if am != -2147483648 {
		goto eq
	}
	kk = kj
er:
	qI = base.B2i32(am < 0)
	if am < 0 {
		goto es
	}
	e1 = am
et:
	if am < 0 {
		goto eu
	}
	e2 = i
ev:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if g0 == 46 {
		cg = v
		ch = e2
		ci = j
		cj = bD
		ck = e1
		cl = w
		cm = x
		cn = r
		co = l
		cp = q
		goto j
	}
	if g0 == 108 {
		cg = v
		ch = e2
		ci = j
		cj = bD
		ck = e1
		cl = w
		cm = x
		cn = r
		co = l
		cp = q
		goto j
	}
	cq = base.I32_extend8_s(g0)
	Y = j
	y = bD
	Q = e1
	aM = w
	cr = x
	a5 = r
	z = v + 1
	ab = l
	an = q
	A = e2
	goto x
bp:
	j9 = 48
	ka = j8 - j9
	gU = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	if uint32((gU-j9)&255) <= 9 {
		goto ew
	}
	eZ = v
	e0 = gU
	kh = ka
ex:
	gX = kh & 2147483647
	if e0 == 46 {
		cP = eZ
		cQ = j
		cR = e
		cS = gX
		cT = x
		cU = r
		cV = l
		cW = q
		goto l
	}
	if e0&255 == 108 {
		cg = eZ
		ch = i
		ci = j
		cj = e
		ck = gX
		cl = w
		cm = x
		cn = r
		co = l
		cp = q
		goto j
	}
	cq = e0
	Y = j
	y = e
	Q = gX
	aM = w
	cr = x
	a5 = r
	z = eZ + 1
	ab = l
	an = q
	A = i
	goto x
bm:
	cP = v
	cQ = j
	cR = e
	cS = o
	cT = 44
	cU = r
	cV = l
	cW = q
	goto l
bo:
	cP = v
	cQ = j
	cR = e
	cS = o
	cT = x
	cU = r
	cV = l
	cW = 1
	goto l
bj:
	cP = v
	cQ = j
	cR = e
	cS = o
	cT = x
	cU = 1
	cV = l
	cW = q
	goto l
bk:
	cP = v
	cQ = j
	cR = e
	cS = o
	cT = x
	cU = r
	cV = 1
	cW = q
	goto l
bi:
	cg = v
	ch = i
	ci = j
	cj = e
	ck = o
	cl = eY
	cm = x
	cn = r
	co = l
	cp = q
	goto j
ew:
	gV = v
	kb = gU
	kc = ka
ey:
	kd = gV + 1
	ke = 10
	kf = 48
	kg = kb + kc*ke - kf
	gW = int32(*(*int8)(unsafe.Add(a, uint32(gV+2))))
	if uint32((gW-kf)&255) < uint32(ke) {
		gV = kd
		kb = gW
		kc = kg
		goto ey
	}
	eZ = kd
	e0 = gW
	kh = kg
	goto ex
ep:
	jm = 0
	gY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(d)))
	if qz <= gY {
		gw = jm
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gY + 1
	qA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(qA+gY<<2)))
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+16)))
	if gZ&36 != 0 {
		goto ez
	}
	if gZ&8 != 0 {
		goto eA
	}
	if gZ&18 == 0 {
		gw = jm
		goto ah
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if qB == 0 {
		gw = jm
		goto ah
	}
	qC = m.G0
	ki = 16
	dE = qC - ki
	m.G0 = dE
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = 0
	qD = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	qE = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+18)))
	qG = Fn20109(m, qD, dE+8, qE, qF)
	a = m.M
	vB = *(*int64)(unsafe.Add(a, uint32(dE)+8))
	m.G0 = dE + ki
	gw = vB
ah:
	am = base.I32_wrap_i64(gw)
	bD = e
	goto v
ez:
	vA = *(*int64)(unsafe.Add(a, uint32(ce)))
	am = base.I32_wrap_i64(vA)
	bD = e
	goto v
eA:
	jU = *(*float64)(unsafe.Add(a, uint32(ce)))
	if base.F64_lt(jU, float64(-9.223372036854775e+18)) != 0 {
		goto eB
	}
	if base.F64_gt(jU, float64(9.223372036854775e+18)) != 0 {
		goto eC
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(jU))
	bD = e
	goto v
eB:
	am = 0
	bD = e
	goto v
eC:
	am = -1
	bD = e
	goto v
eq:
	kk = kj - am
	goto er
es:
	e1 = kk
	goto et
eu:
	e2 = 1
	goto ev
ej:
	kl = v + 1
	km = base.I32_extend8_s(g1)
	if 9 < uint32((g1-48)&255) {
		e3 = km
		e4 = 0
		e5 = e
		e6 = kl
		goto aL
	}
	kn = 0
	ko = km
	kp = kl
eD:
	kq = 10
	kr = 48
	ks = ko + kn*kq - kr
	g2 = kp + 1
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(g2))))
	if uint32((g3-kr)&255) < uint32(kq) {
		kn = ks
		ko = g3
		kp = g2
		goto eD
	}
	e3 = g3
	e4 = ks & 2147483647
	e5 = e
	e6 = g2
	goto aL
ek:
	jn = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if qJ <= g4 {
		gx = jn
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g4 + 1
	qK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(qK+g4<<2)))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+16)))
	if g5&36 != 0 {
		goto eE
	}
	if g5&8 != 0 {
		goto eF
	}
	if g5&18 == 0 {
		gx = jn
		goto ai
	}
	qL = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if qL == 0 {
		gx = jn
		goto ai
	}
	qM = m.G0
	kt = 16
	dF = qM - kt
	m.G0 = dF
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = 0
	qN = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	qO = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+18)))
	qQ = Fn20109(m, qN, dF+8, qO, qP)
	a = m.M
	vD = *(*int64)(unsafe.Add(a, uint32(dF)+8))
	m.G0 = dF + kt
	gx = vD
ai:
	a4 = base.I32_wrap_i64(gx)
	cO = e
	goto u
eE:
	vC = *(*int64)(unsafe.Add(a, uint32(cf)))
	a4 = base.I32_wrap_i64(vC)
	cO = e
	goto u
eF:
	jV = *(*float64)(unsafe.Add(a, uint32(cf)))
	if base.F64_lt(jV, float64(-9.223372036854775e+18)) != 0 {
		goto eG
	}
	if base.F64_gt(jV, float64(9.223372036854775e+18)) != 0 {
		goto eH
	}
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(jV))
	cO = e
	goto u
eG:
	a4 = 0
	cO = e
	goto u
eH:
	a4 = -1
	cO = e
	goto u
el:
	ku = -1
	goto em
en:
	kv = ku
	goto eo
eh:
	ac = v + 1
	ky = base.I32_extend8_s(g6)
	a6 = base.I32_rem_u_s(ky, int32(23))
	e8 = a6 * 7
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[249]))))
	if g6 == qU {
		goto eg
	}
	g7 = ky
	fb = 1
	a7 = j
	ad = e
	aP = o
	cX = w
	fc = x
	cY = r
	ae = ac
	bE = l
	cZ = q
	af = i
	g8 = e8 + 23763936
	goto ao
d2:
	qo = float64(0)
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if q1 <= hF {
		aQ = a9
		bC = qo
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hF + 1
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(q2+hF<<2)))
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(fl)+16)))
	if hG&8 != 0 {
		goto eI
	}
	if hG&36 != 0 {
		goto eJ
	}
	if hG&18 == 0 {
		aQ = a9
		bC = qo
		goto t
	}
	we = Fn19936(m, fl)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	aQ = a9
	bC = we
	goto t
eI:
	wd = *(*float64)(unsafe.Add(a, uint32(fl)))
	aQ = a9
	bC = wd
	goto t
eJ:
	vG = *(*int64)(unsafe.Add(a, uint32(fl)))
	aQ = a9
	bC = base.F64_convert_i64_s(vG)
	goto t
d3:
	kU = kT
	goto d4
d5:
	cv = 6
	goto d6
d7:
	bR = 0 - cv
	dQ = cv
	goto aI
d8:
	kV = 1
	if uint32(cv) <= uint32(kV) {
		goto eK
	}
	hH = cv
eL:
	bR = hH
	dQ = hH
	goto aI
eK:
	hH = kV
	goto eL
d9:
	q6 = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(q6)
	jW = base.F64_neg(bC)
	goto as
dN:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(d)))
	if rb <= hI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hI + 1
	rc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(rc+hI<<2)))
	if dU == 0 {
		goto N
	}
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(dU)+16)))
	kY = 514
	if kX&kY != kY {
		goto aM
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+18)))
	if rd != 1 {
		goto aM
	}
	re = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	da = re
eM:
	if da == 0 {
		goto N
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(kZ)
	k0 = 1
	if uint32(kZ) < 192 {
		R = k0
		aR = ao
		goto k
	}
	k1 = int32(*(*int8)(unsafe.Add(a, uint32(da)+1)))
	if -65 < k1 {
		R = k0
		aR = ao
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+97)) = uint8(k1)
	k2 = int32(*(*int8)(unsafe.Add(a, uint32(da)+2)))
	if -65 < k2 {
		goto eN
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+98)) = uint8(k2)
	k3 = int32(*(*int8)(unsafe.Add(a, uint32(da)+3)))
	if -65 < k3 {
		goto eO
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+99)) = uint8(k3)
	R = 4
	aR = ao
	goto k
N:
	rh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(rh)
	R = 1
	aR = ao
	goto k
aM:
	if kX&1 != 0 {
		goto N
	}
	rf = Fn19937(m, dU, 1)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	da = rf
	goto eM
eN:
	R = 2
	aR = ao
	goto k
eO:
	R = 3
	aR = ao
	goto k
dO:
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(ag)
	fq = 1
	goto ae
dP:
	ri = ag&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+97)) = uint8(ri)
	rj = int32(uint32(ag)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(rj)
	fq = 2
	goto ae
dQ:
	k4 = 63
	k5 = 128
	rk = ag&k4 | k5
	*(*uint8)(unsafe.Add(a, uint32(c)+98)) = uint8(rk)
	rl = int32(uint32(ag)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(rl)
	rm = int32(uint32(ag)>>6)&k4 | k5
	*(*uint8)(unsafe.Add(a, uint32(c)+97)) = uint8(rm)
	fq = 3
	goto ae
dR:
	k8 = Fn19938(m, b, oR)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	if k8 <= 0 {
		goto dU
	}
	k9 = k8
	goto dS
dV:
	Fn19934(m, b, c+96, R)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	goto aH
dX:
	gy = jo
	goto dY
dZ:
	rx = Fn19938(m, b, jp)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	goto d0
d1:
	Fn19934(m, b, lg, db)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	goto af
dJ:
	lj = 0
	hO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(d)))
	if rC <= hO {
		dd = lj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hO + 1
	lk = 0
	rD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(rD+hO<<2)))
	if dX == lk {
		dd = lk
		goto O
	}
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(dX)+16)))
	lm = 514
	if ll&lm != lm {
		goto aN
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+18)))
	if rE != 1 {
		goto aN
	}
	rF = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	dd = rF
O:
	if dd != 0 {
		goto eP
	}
	ln = 9357320
eQ:
	ap = ln
	cz = dc
	cA = lj
	goto ab
aN:
	if ll&1 != 0 {
		dd = 0
		goto O
	}
	rG = Fn19937(m, dX, 1)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	dd = rG
	goto O
eP:
	ln = dd
	goto eQ
dK:
	lo = aa
	goto dL
dM:
	h9 = aa
	mh = fw
	mi = aa
	goto ax
ad:
	rP = *(*int32)(unsafe.Add(a, _consts[218]))
	rQ = m.T0[rP].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	hP = rQ
	goto aF
dx:
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rV = *(*int32)(unsafe.Add(a, uint32(d)))
	if rV <= hR {
		bT = hQ
		de = aT
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hR + 1
	rW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(rW+hR<<2)))
	if d1 == 0 {
		bT = hQ
		de = aT
		goto s
	}
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(d1)+16)))
	ls = 514
	if lr&ls != ls {
		goto eR
	}
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+18)))
	if rX == 1 {
		rY = *(*int32)(unsafe.Add(a, uint32(d1)+8))
		bT = rY
		de = aT
		goto s
	}
eR:
	if lr&1 != 0 {
		bT = hQ
		de = aT
		goto s
	}
	rZ = Fn19937(m, d1, 1)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	bT = rZ
	de = aT
	goto s
dy:
	df = 34
	goto dz
dA:
	lv = 9082591
	goto dB
dC:
	bU = bT
	goto dD
dF:
	if d0&255 == 0 {
		goto aO
	}
	lx = 192
	if hT&lx != lx {
		goto aO
	}
	hU = lw + (bU + 1)
	oV = eQ
eS:
	oW = oV + 1
	r4 = int32(*(*int8)(unsafe.Add(a, uint32(hU))))
	if r4 < -64 {
		hU = hU + 1
		oV = oW
		goto eS
	}
	jr = oW
eT:
	oX = jq + base.I64_extend_i32_u(base.B2i32(hT == df))
	oY = oU - 1
	if oY != 0 {
		eQ = jr
		jq = oX
		oU = oY
		goto dE
	}
	bz = jr
	eR = oX
	goto dG
aO:
	jr = eQ + 1
	goto eT
dH:
	fB = bU
	oZ = dv
	o0 = dv
	o1 = dv
eU:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fB+1))))
	lz = 92
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	js = base.I64_extend_i32_u(base.B2i32(ly == lz)) + (o0 + base.I64_extend_i32_u(base.B2i32(lA == lz)))
	lB = 32
	jt = base.I64_extend_i32_u(base.B2i32(uint32(ly) < uint32(lB))) + (oZ + base.I64_extend_i32_u(base.B2i32(uint32(lA) < uint32(lB))))
	ju = o1 + 2
	if bz&9223372036854775806 != ju {
		fB = fB + 2
		oZ = jt
		o0 = js
		o1 = ju
		goto eU
	}
	if bz&1 == 0 {
		gz = bz
		gA = eR
		gB = jt
		jv = js
		goto ac
	}
	o2 = jt
	o3 = js
	o4 = ju
	goto dI
aD:
	fF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fF != 0 {
		goto eV
	}
	if bV != 0 {
		goto eW
	}
	lQ = 0
	su = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+13)))
	if su&4 == lQ {
		hX = lQ
		goto aE
	}
	sv = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	hW = *(*int32)(unsafe.Add(a, uint32(sv)))
	lR = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	if lR&2048 != 0 {
		goto eX
	}
	if lR&1024 != 0 {
		goto eY
	}
	sA = *(*int32)(unsafe.Add(a, uint32(hW)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = sA
	Fn19939(m, b, 9230167, c+16)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	goto e
dw:
	Fn19934(m, b, bV, d3)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	goto e
eV:
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+15)))
	if sa&1 != 0 {
		dg = fF
		goto aj
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+13)))
	if sb&4 != 0 {
		dg = fF
		goto aj
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	if fG == 0 {
		dg = fF
		goto aj
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sc = Fn28022(m, fG)
	a = m.M
	d4 = sc & 1073741823
	lG = lF + d4
	sd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(sd) <= uint32(lG) {
		goto eZ
	}
	if d4 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lG
	if d4 == 0 {
		goto ak
	}
	sf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, sf+lF, fG, d4)
ak:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lI = lH + 1
	sg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(sg) <= uint32(lI) {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lI
	si = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sj = 46
	*(*uint8)(unsafe.Add(a, uint32(si+lH))) = uint8(sj)
e1:
	lJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if lJ == 0 {
		goto e2
	}
	dg = lJ
aj:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sk = Fn28022(m, dg)
	a = m.M
	d5 = sk & 1073741823
	lL = lK + d5
	sl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(sl) <= uint32(lL) {
		lM = d5
		lN = dg
		goto aP
	}
	if d5 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lL
	if d5 == 0 {
		goto e
	}
	sm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, sm+lK, dg, d5)
	goto e
aP:
	Fn19934(m, b, lN, lM)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	goto e
e2:
	hV = 0
	sn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	so = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(sn) < uint32(so) {
		hX = hV
		goto aE
	}
	lM = hV
	lN = hV
	goto aP
eZ:
	Fn19934(m, b, fG, d4)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	goto ak
e0:
	Fn19934(m, b, 9226930, 1)
	a = m.M
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	goto e1
eW:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sq = Fn28022(m, bV)
	a = m.M
	d6 = sq & 1073741823
	lP = lO + d6
	sr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(sr) <= uint32(lP) {
		goto e3
	}
	if d6 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lP
	if d6 == 0 {
		goto e
	}
	st = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, st+lO, bV, d6)
	goto e
e3:
	Fn19934(m, b, bV, d6)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	goto e
eX:
	sw = *(*int32)(unsafe.Add(a, uint32(hW)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = sw
	Fn19939(m, b, 9230181, c+48)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	goto e
eY:
	sy = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = sy
	Fn19939(m, b, 9107071, c+32)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	goto e
du:
	if bW == 0 {
		S = B
		T = J
		U = K
		goto d
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+5)))
	if sD&8 != 0 {
		S = B
		T = J
		U = K
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if fI != 0 {
		goto e4
	}
	sH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(sH) < uint32(sI) {
		goto P
	}
	lV = 0
e5:
	Fn19934(m, b, fI, lV)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
P:
	sK = *(*int32)(unsafe.Add(a, uint32(b)))
	fJ = bW
e6:
	lW = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if lW&3 == 0 {
		goto e7
	}
e8:
	lY = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	if lY != 0 {
		fJ = lY
		goto e6
	}
	S = B
	T = J
	U = K
	goto d
e4:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sE = Fn28022(m, fI)
	a = m.M
	d7 = sE & 1073741823
	lU = lT + d7
	sF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(sF) <= uint32(lU) {
		lV = d7
		goto e5
	}
	if d7 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lU
	if d7 == 0 {
		goto P
	}
	sG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, sG+lT, fI, d7)
	goto P
e9:
	if lW&1073741824 != 0 {
		S = B
		T = J
		U = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(sK)+68)) = lX
	S = B
	T = J
	U = K
	goto d
e7:
	lX = *(*int32)(unsafe.Add(a, uint32(fJ)+36))
	if 0 < lX {
		goto e9
	}
	goto e8
dv:
	Fn19934(m, b, lZ, d8)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	goto aC
dt:
	o6 = o5
	o7 = 0
	goto aB
aA:
	o9 = gA + jv + gB*5
	if aU == 12 {
		goto fa
	}
	pa = o9
fb:
	if aU == 12 {
		goto fc
	}
	l6 = 0
fd:
	a2 = gz
	gC = pa
	cx = l6
	fL = 0
	goto M
fa:
	pa = o9 + 10
	goto fb
fc:
	l6 = 2
	goto fd
aQ:
	if cx == 0 {
		cI = 0
		goto aR
	}
	if cx == 2 {
		goto fe
	}
	s0 = 39
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(s0)
	cI = 1
aR:
	if fL == 0 {
		goto ff
	}
	if a2 <= 0 {
		bA = cI
		goto w
	}
	pd = 0
	if a2 != 1 {
		goto fg
	}
	gH = cI
	ph = pd
fh:
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(bU+base.I32_wrap_i64(ph)))))
	*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(gH)))) = uint8(h3)
	pi = gH + 1
	if h3 != df {
		goto fi
	}
	*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(pi)))) = uint8(h3)
	bA = gH + 2
w:
	if cx == 0 {
		jx = bA
		goto aS
	}
	s6 = 39
	*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(bA)))) = uint8(s6)
	pj = bA + 1
	if cx != 2 {
		goto fj
	}
	s7 = 41
	*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(pj)))) = uint8(s7)
	jx = bA + 2
aS:
	mc = base.I32_wrap_i64(jx)
	s8 = 0
	*(*uint8)(unsafe.Add(a, uint32(L+mc))) = uint8(s8)
	N = mc
	ah = L
	aq = de
	ar = l9
	ak = fx
	cB = d0
	as = fy
	at = fA
	goto i
dp:
	L = c + 96
	l9 = 0
	goto aQ
az:
	sU = Fn19928(m)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	if base.I32_wrap_i64(eS) <= 0 {
		goto aT
	}
	if sU != 0 {
		goto aT
	}
	hZ = Fn19930(m, eS)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	if hZ != 0 {
		L = hZ
		l9 = hZ
		goto aQ
	}
aT:
	sX = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(sX)
	sY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if sY == 0 {
		t = c
		goto b
	}
	Fn19940(m, b)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	t = c
	goto b
dq:
	Fn19940(m, b)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	goto dr
fe:
	*(*int64)(unsafe.Add(a, uint32(L))) = 2821631011025677941
	cI = 8
	goto aR
ff:
	if a2 <= 0 {
		bA = cI
		goto w
	}
	h0 = bU
	pb = a2
	dw = cI
fk:
	ea = L + base.I32_wrap_i64(dw)
	cy = int32(*(*int8)(unsafe.Add(a, uint32(h0))))
	*(*uint8)(unsafe.Add(a, uint32(ea))) = uint8(cy)
	gD = dw + 1
	if cy == df {
		goto fl
	}
	if cy == 92 {
		goto fm
	}
	if 31 < uint32(cy) {
		eT = gD
		goto al
	}
	s2 = 92
	*(*uint8)(unsafe.Add(a, uint32(ea))) = uint8(s2)
	s3 = 117
	*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(gD)))) = uint8(s3)
	ma = 15
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(cy&ma)+uint32(_consts[255]))))
	*(*uint8)(unsafe.Add(a, uint32(ea+5))) = uint8(s4)
	if uint32(ma) < uint32(cy) {
		goto fn
	}
	mb = 48
fo:
	*(*uint8)(unsafe.Add(a, uint32(ea+4))) = uint8(mb)
	s5 = 12336
	*(*uint16)(unsafe.Add(a, uint32(ea+2))) = uint16(s5)
	eT = dw + 6
al:
	pc = pb - 1
	if pc != 0 {
		h0 = h0 + 1
		pb = pc
		dw = eT
		goto fk
	}
	bA = eT
	goto w
fl:
	*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(gD)))) = uint8(cy)
	eT = dw + 2
	goto al
fm:
	s1 = 92
	*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(gD)))) = uint8(s1)
	eT = dw + 2
	goto al
fn:
	mb = 49
	goto fo
fg:
	fN = bU
	gE = cI
	pe = pd
fp:
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(fN))))
	*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(gE)))) = uint8(h1)
	pf = gE + 1
	if h1 == df {
		goto fq
	}
	gF = pf
fr:
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(fN+1))))
	*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(gF)))) = uint8(h2)
	pg = gF + 1
	if h2 == df {
		goto fs
	}
	gG = pg
ft:
	jw = pe + 2
	if a2&9223372036854775806 != jw {
		fN = fN + 2
		gE = gG
		pe = jw
		goto fp
	}
	if a2&1 == 0 {
		bA = gG
		goto w
	}
	gH = gG
	ph = jw
	goto fh
fq:
	*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(pf)))) = uint8(h1)
	gF = gE + 2
	goto fr
fs:
	*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(pg)))) = uint8(h2)
	gG = gF + 2
	goto ft
fi:
	bA = pi
	goto w
fj:
	jx = pj
	goto aS
dl:
	if aS == 0 {
		h7 = ap
		goto aU
	}
	eb = ap
	h4 = aS
fu:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if md == 0 {
		h7 = eb
		goto aU
	}
	if uint32(md) < 192 {
		goto fv
	}
	me = eb
fw:
	h5 = me + 1
	s9 = int32(*(*int8)(unsafe.Add(a, uint32(h5))))
	if s9 < -64 {
		me = h5
		goto fw
	}
	h6 = h5
fx:
	mf = 1
	if uint32(mf) < uint32(h4) {
		eb = h6
		h4 = h4 - mf
		goto fu
	}
	h7 = h6
aU:
	N = h7 - ap
	ah = ap
	aq = cz
	ar = cA
	ak = ba
	cB = 1
	as = bb
	at = bc
	goto i
fv:
	h6 = eb + 1
	goto fx
dm:
	f = b
	W = ba
	p = h8
	u = ap
	C = c
	D = cz
	s = cA
	E = d
	F = bb
	G = g
	X = bc
	H = h
	I = n
	goto c
do:
	f = b
	W = ba
	p = fO
	u = ap
	C = c
	D = cz
	s = cA
	E = d
	F = bb
	G = g
	X = bc
	H = h
	I = n
	goto c
dd:
	f = b
	W = ak
	p = N
	u = ah
	C = c
	D = aq
	s = ar
	E = d
	F = as
	G = g
	X = at
	H = h
	I = n
	goto c
de:
	f = b
	W = ak
	p = N
	u = ah
	C = c
	D = aq
	s = ar
	E = d
	F = as
	G = g
	X = at
	H = h
	I = n
	goto c
df:
	f = b
	W = ak
	p = N
	u = ah
	C = c
	D = aq
	s = ar
	E = d
	F = as
	G = g
	X = at
	H = h
	I = n
	goto c
dg:
	mq = N
	ib = ak
	goto di
dj:
	f = b
	W = ib
	p = N
	u = ah
	C = c
	D = aq
	s = ar
	E = d
	F = as
	G = g
	X = at
	H = h
	I = n
	goto c
cq:
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	if jy == 9218868437227405312 {
		goto fy
	}
	ie = 2
fz:
	*(*uint8)(unsafe.Add(a, uint32(c)+94)) = uint8(ie)
	nv = ie
	iA = h
	goto c6
fy:
	ie = 1
	goto fz
cr:
	ig = mI
	goto cs
ct:
	pk = base.I64_clz(jz)
	gI = jz << (uint(pk) % 64)
	ih = -1074 - base.I32_wrap_i64(pk)
	goto cu
at:
	pn = *(*int64)(unsafe.Add(a, uint32(mS<<3)+uint32(_consts[256])))
	cJ = 4294967295
	jB = pn & cJ
	bB = 32
	po = int64(uint64(jA) >> (uint(bB) % 64))
	pp = jB * po
	jC = int64(uint64(pn) >> (uint(bB) % 64))
	pq = jA & cJ
	pr = jC * pq
	ps = pq * jB
	pt = int64(*(*uint32)(unsafe.Add(a, uint32(mT<<2)+uint32(_consts[252]))))
	pu = jC * pt
	jD = pp&cJ + pr&cJ + int64(uint64(ps)>>(uint(bB)%64)) + int64(uint64(pu)>>(uint(bB)%64)) + int64(uint64(ps&cJ+pu&cJ+int64(uint64(jB*pt)>>(uint(bB)%64)))>>(uint(bB)%64))
	mU = base.I32_wrap_i64(jD)
	pv = jC * po
	jE = pv&cJ + int64(uint64(pp)>>(uint(bB)%64)) + int64(uint64(pr)>>(uint(bB)%64)) + pv&-4294967296 + int64(uint64(jD)>>(uint(bB)%64))
	if 0 <= jE {
		goto fA
	}
	px = jE
	mW = mU
fB:
	*(*int32)(unsafe.Add(a, uint32(fR))) = mW
	dx = px
	goto aa
fC:
	mR = 12 - ii
	vO = *(*int64)(unsafe.Add(a, uint32(mR<<3)+uint32(_consts[251])))
	mS = 27 - mL
	jA = vO
	mT = mR
	goto at
cv:
	if aV == -1 {
		goto fD
	}
	mJ = 0 - aV
	mK = 27
	ii = base.I32_div_u_s(mJ, mK)
	mL = mJ - ii*mK
	if mL != 0 {
		goto fC
	}
	mM = 13 - ii
	vM = *(*int64)(unsafe.Add(a, uint32(mM<<3)+uint32(_consts[251])))
	pm = vM
	mQ = mM
	goto cx
fD:
	*(*int32)(unsafe.Add(a, uint32(fR))) = -858993460
	dx = -3689348814741910324
	goto aa
cw:
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	vN = *(*int64)(unsafe.Add(a, uint32(aV<<3)+uint32(_consts[256])))
	dx = vN
	goto aa
fA:
	pw = 1
	mV = 1
	px = int64(uint64(jD)>>31)&pw | jE<<(uint(pw)%64)
	mW = mU<<(uint(mV)%32) | mV
	goto fB
cy:
	pH = int64(uint64(pG) >> (uint(base.I64_extend_i32_u(-2-mX)) % 64))
	pI = 1
	gK = int64(uint64(pH<<(uint(pI)%64)&2+pH) >> (uint(pI) % 64))
	goto cz
cA:
	ik = mY
	gL = gK
fE:
	pJ = 100
	jF = base.I64_div_u_s(gL, pJ)
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(gL-jF*pJ)<<1)+uint32(_consts[257]))))
	*(*uint16)(unsafe.Add(a, uint32(ik+c+70))) = uint16(ti)
	mZ = ik - 2
	if 999 < uint64(gL) {
		ik = mZ
		gL = jF
		goto fE
	}
	il = mZ
	jG = jF
	goto cB
cC:
	m0 = il - 1
	tj = base.I32_wrap_i64(jG) | 48
	*(*uint8)(unsafe.Add(a, uint32(h+m0))) = uint8(tj)
	dh = m0
	goto cD
cE:
	ed = bR
	k = dh + h
	bX = ec
	fU = fS
	goto au
cF:
	tk = int32(*(*int8)(unsafe.Add(a, uint32(fT))))
	if tk < 53 {
		cC = fT
		dj = ec
		goto q
	}
	in = 1
	m1 = h + (dh - in)
	tl = 48
	*(*uint8)(unsafe.Add(a, uint32(m1))) = uint8(tl)
	tm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m2 = tm + in
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = m2
	ed = in
	k = m1
	bX = 21 - dh
	fU = m2
	goto au
cG:
	fV = 20
	goto cH
cI:
	io = ed
	goto cJ
am:
	dz = jK - 47
	di = is
	goto J
f:
	nb = 1
	nc = O - nb
	nd = 3
	ne = nc & nd
	pP = int64(*(*int8)(unsafe.Add(a, uint32(k))))
	if uint32(nd) <= uint32(O-2) {
		goto fF
	}
	pR = pP
	nh = nb
fG:
	ir = nh + k
	ni = ne
	pS = pR
fH:
	vZ = int64(*(*int8)(unsafe.Add(a, uint32(ir))))
	pT = vZ + pS*10 - 480
	nj = 1
	nk = ni - nj
	if nk != 0 {
		ir = ir + nj
		ni = nk
		pS = pT
		goto fH
	}
	jK = pT
	is = O
	goto am
cK:
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(k+14))))
	if tn == 57 {
		goto fI
	}
	if bX <= fU {
		goto av
	}
	aW = 17
	goto r
fI:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(k+13))))
	if to != 57 {
		goto fJ
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(k+12))))
	if tp != 57 {
		goto fK
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(k+11))))
	if tq != 57 {
		goto fL
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(k+10))))
	if tr != 57 {
		goto fM
	}
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if ts != 57 {
		goto fN
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if tt != 57 {
		goto fO
	}
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(k+7))))
	if tu != 57 {
		goto fP
	}
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	if tv != 57 {
		goto fQ
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	if tw != 57 {
		goto fR
	}
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if tx != 57 {
		goto fS
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if ty != 57 {
		goto fT
	}
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if tz != 57 {
		goto fU
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if tA != 57 {
		goto fV
	}
	pK = int64(*(*int8)(unsafe.Add(a, uint32(k))))
	if pK == 57 {
		goto fW
	}
	jK = pK
	is = 1
	goto am
fJ:
	O = 14
	goto f
fK:
	O = 13
	goto f
fL:
	O = 12
	goto f
fM:
	O = 11
	goto f
fN:
	O = 10
	goto f
fO:
	O = 9
	goto f
fP:
	O = 8
	goto f
fQ:
	O = 7
	goto f
fR:
	O = 6
	goto f
fS:
	O = 5
	goto f
fT:
	O = 4
	goto f
fU:
	O = 3
	goto f
fV:
	O = 2
	goto f
fW:
	dz = 1
	di = 0
	goto J
cM:
	pL = jH
	fY = 0
fX:
	fZ = k + fY
	vQ = int64(*(*int8)(unsafe.Add(a, uint32(fZ+1))))
	gM = 10
	vR = int64(*(*int8)(unsafe.Add(a, uint32(fZ+2))))
	vS = int64(*(*int8)(unsafe.Add(a, uint32(fZ+3))))
	m5 = 4
	vT = int64(*(*int8)(unsafe.Add(a, uint32(fZ+m5))))
	jI = (((vQ+pL*gM)*gM+vR)*gM+vS)*gM + vT - 53328
	m6 = fY + m5
	if ee&-4 != m6 {
		pL = jI
		fY = m6
		goto fX
	}
	if (fW+1)&3 == 0 {
		dz = jI
		di = fX
		goto J
	}
	pM = jI
	m7 = fY + 5
	goto cN
fF:
	pQ = pP
	f0 = 0
fY:
	f1 = k + f0
	vV = int64(*(*int8)(unsafe.Add(a, uint32(f1+1))))
	gN = 10
	vW = int64(*(*int8)(unsafe.Add(a, uint32(f1+2))))
	vX = int64(*(*int8)(unsafe.Add(a, uint32(f1+3))))
	nf = 4
	vY = int64(*(*int8)(unsafe.Add(a, uint32(f1+nf))))
	jJ = (((vV+pQ*gN)*gN+vW)*gN+vX)*gN + vY - 533280
	ng = f0 + nf
	if nc&-4 != ng {
		pQ = jJ
		f0 = ng
		goto fY
	}
	if ne == 0 {
		jK = jJ
		is = O
		goto am
	}
	pR = jJ
	nh = f0 + 5
	goto fG
cP:
	eV = math.Float64frombits(uint64(0x7ff0000000000000))
	goto K
cQ:
	if 1129 < uint32(it) {
		eV = qp
		goto K
	}
	iu = 1074
	goto cR
cS:
	p6 = jO
	p7 = 1
	goto cV
cT:
	nn = iv ^ -1
	goto cU
cW:
	jP = p8&p9 | int64(uint64(gP)>>(uint(p9)%64))
	goto cX
cY:
	qe = qd&4607182418800017407 | base.I64_extend_i32_u(1075-no)<<52
	goto cZ
c0:
	np = 17
	goto c1
c2:
	cC = k
	dj = aW
	goto q
c4:
	cC = k
	dj = aW
	goto q
aV:
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+93)))
	if tT != 45 {
		dk = f4
		f5 = bO
		goto V
	}
	iC = 45
	if bR < f4 {
		goto fZ
	}
	nz = 0
f0:
	if cu != 10 {
		goto f1
	}
	nA = nz
f2:
	if bO&255 != 0 {
		goto f3
	}
	nB = nA
f4:
	if c6&255 != 0 {
		goto f5
	}
	nC = 45
f6:
	dk = f4
	f5 = nC
	goto V
c7:
	tS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f4 = tS
	goto aV
c8:
	nw = c7 & 255
	if nw != 0 {
		goto f7
	}
	nx = 3
f8:
	if nw != 0 {
		goto f9
	}
	ny = 9069352
ga:
	iP = nx
	iQ = ny
	iR = aQ
	iS = aj
	iT = bP
	iU = bQ
	goto U
f7:
	nx = 4
	goto f8
f9:
	ny = 8710982
	goto ga
c9:
	tN = 57
	*(*uint8)(unsafe.Add(a, uint32(iA))) = uint8(tN)
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 4294967296001
	f4 = 1000
	goto aV
da:
	if bO&255 == 0 {
		iB = n
		goto dc
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(bO)
	goto db
fZ:
	nz = iC
	goto f0
f1:
	nA = iC
	goto f2
f3:
	nB = iC
	goto f4
f5:
	nC = nB
	goto f6
bQ:
	nE = base.B2i32(dk < -3) | base.B2i32(dQ < dk)
	if nE != 0 {
		goto gb
	}
	nF = 0 - dk
gc:
	be = nF + dQ
	iD = nE
	iE = c6 ^ 1
	goto bR
gb:
	nF = -1
	goto gc
bS:
	aX = 0
	goto bT
bU:
	nI = aX
	goto bV
bW:
	tV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if tV != 0 {
		goto aW
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if tW != 0 {
		goto aW
	}
	tX = Fn19928(m)
	a = m.M
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	if base.I32_wrap_i64(cK) <= 0 {
		goto aX
	}
	if tX != 0 {
		goto aX
	}
	iF = Fn19930(m, cK&2147483647)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	if iF != 0 {
		f6 = iF
		aY = iF
		goto bY
	}
aX:
	t0 = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(t0)
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t1 == 0 {
		t = c
		goto b
	}
	Fn19940(m, b)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	t = c
	goto b
aW:
	iG = 0
	t3 = Fn19938(m, b, cK)
	a = m.M
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	if base.I64_extend_i32_s(t3) < cK {
		f = b
		W = iG
		p = iG
		u = dD
		C = c
		D = aQ
		s = iG
		E = d
		F = bP
		G = g
		X = bQ
		H = h
		I = n
		goto c
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nL = t5 + t6
	goto bX
bZ:
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(f5)
	dl = aY + 1
	goto b0
b1:
	t8 = 48
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(t8)
	eh = nG
	ei = 0
	dn = dl + 1
	goto W
b2:
	ef = 0
	eg = dl
	dm = aX
gd:
	t9 = base.I32_div_u_s(dm, int32(3))
	ua = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ef < ua {
		goto ge
	}
	iH = ef
	nN = 48
gf:
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(nN)
	nO = eg + 1
	if uint32(dm) < 2 {
		f7 = nO
		goto aY
	}
	if t9*3 != dm {
		f7 = nO
		goto aY
	}
	ud = 44
	*(*uint8)(unsafe.Add(a, uint32(eg)+1)) = uint8(ud)
	f7 = eg + 2
aY:
	if 0 < dm {
		ef = iH
		eg = f7
		dm = dm - 1
		goto gd
	}
	eh = -1
	ei = iH
	dn = f7
	goto W
ge:
	ub = *(*int32)(unsafe.Add(a, uint32(c)+68))
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(ub+ef))))
	iH = ef + 1
	nN = uc
	goto gf
b3:
	cD = aX + 1
	goto b4
b5:
	ue = *(*int32)(unsafe.Add(a, uint32(c)+68))
	base.MemoryCopy(m, dl, ue, cD)
	goto b6
b7:
	base.MemoryFill(m, iI, int32(48), iK)
	goto b8
b9:
	uf = 46
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(uf)
	ej = dn + 1
	goto ca
cb:
	ek = be
	goto cc
cd:
	base.MemoryFill(m, ej, int32(48), ek)
	goto ce
X:
	if iE&255 == 0 {
		au = eo
		goto p
	}
	if nQ == 0 {
		au = eo
		goto p
	}
	nS = eo
gg:
	bY = nS - 1
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if nT != 48 {
		goto gh
	}
	uk = 0
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(uk)
	nS = bY
	goto gg
cf:
	if uint32(iL) < uint32(cE) {
		goto gi
	}
	el = cE
gj:
	if el != 0 {
		goto gk
	}
gl:
	em = el + do
	en = cE - el
	goto cg
gi:
	el = iL
	goto gj
gk:
	uh = *(*int32)(unsafe.Add(a, uint32(c)+68))
	base.MemoryCopy(m, do, uh+ei, el)
	goto gl
ch:
	base.MemoryFill(m, em, int32(48), en)
	goto ci
gm:
	au = bY + 1
	goto p
gh:
	if nT != 46 {
		goto gm
	}
	if kW == 0 {
		uj = 0
		*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(uj)
		au = bY
		goto p
	}
	ui = 48
	*(*uint8)(unsafe.Add(a, uint32(bY+1))) = uint8(ui)
	au = bY + 2
	goto p
cj:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+4)))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(ul)+uint32(_consts[258]))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(um)
	if f8 <= 0 {
		goto gn
	}
	nU = 43
gp:
	*(*uint8)(unsafe.Add(a, uint32(au)+1)) = uint8(nU)
	iM = 1
	if iM < f8 {
		goto gq
	}
	ep = iM - f8
gr:
	if uint32(ep) < 100 {
		goto gs
	}
	nV = 100
	nW = base.I32_div_u_s(ep, nV)
	un = nW + 48
	*(*uint8)(unsafe.Add(a, uint32(au)+2)) = uint8(un)
	iN = ep - nW*nV
	f9 = au + 3
gt:
	nX = 10
	nY = base.I32_div_u_s(iN&255, nX)
	nZ = 48
	uo = nY | nZ
	*(*uint8)(unsafe.Add(a, uint32(f9))) = uint8(uo)
	up = iN - nY*nX | nZ
	*(*uint8)(unsafe.Add(a, uint32(f9)+1)) = uint8(up)
	eq = f9 + 2
	goto ck
gn:
	nU = 45
	goto gp
gq:
	ep = f8 - iM
	goto gr
gs:
	iN = ep
	f9 = au + 2
	goto gt
cl:
	if bZ == 0 {
		dq = aj
		goto Y
	}
	base.MemoryFill(m, eq, int32(32), bZ)
	goto Z
cm:
	if dp != 0 {
		goto gu
	}
gv:
	if bZ == 0 {
		dq = aj
		goto Y
	}
	base.MemoryFill(m, aY, int32(32), bZ)
	goto Z
gu:
	base.MemoryCopy(m, bZ+aY, aY, dp)
	goto gv
cn:
	base.MemoryCopy(m, bZ+iO, iO, n1)
	goto co
cp:
	uq = 0
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(uq)
	f = b
	W = aj
	p = dq
	u = f6
	C = c
	D = aQ
	s = f6
	E = d
	F = bP
	G = g
	X = bQ
	H = h
	I = n
	goto c
bL:
	bg = av
	a3 = jR
	bh = aw
	bi = ax
	bj = az
	bk = V
	bl = aA
	bm = aZ
	bn = aB
	bo = aC
	bp = ay
	bq = aD
	br = aE
	bs = aF
	bt = aG
	bu = aH
	bv = aI
	bw = aJ
	bx = aK
	goto h
bM:
	v2 = *(*int64)(unsafe.Add(a, uint32(cF)))
	es = av
	cL = v2
	et = aw
	eu = ax
	ev = az
	ew = V
	ex = aA
	ey = aZ
	ez = aB
	eA = aC
	eB = ay
	eC = aD
	eD = aE
	eE = aF
	eF = aG
	eG = aH
	eH = aI
	eI = aJ
	eJ = aK
	goto o
bN:
	jX = *(*float64)(unsafe.Add(a, uint32(cF)))
	if base.F64_lt(jX, float64(-9.223372036854775e+18)) != 0 {
		goto gw
	}
	if base.F64_gt(jX, float64(9.223372036854775e+18)) != 0 {
		goto gx
	}
	es = av
	cL = base.I64_trunc_sat_f64_s(jX)
	et = aw
	eu = ax
	ev = az
	ew = V
	ex = aA
	ey = aZ
	ez = aB
	eA = aC
	eB = ay
	eC = aD
	eD = aE
	eE = aF
	eF = aG
	eG = aH
	eH = aI
	eI = aJ
	eJ = aK
	goto o
gw:
	bg = av
	a3 = int64(-9223372036854775807 - 1)
	bh = aw
	bi = ax
	bj = az
	bk = V
	bl = aA
	bm = 45
	bn = aB
	bo = aC
	bp = ay
	bq = aD
	br = aE
	bs = aF
	bt = aG
	bu = aH
	bv = aI
	bw = aJ
	bx = aK
	goto h
gx:
	bg = av
	a3 = 9223372036854775807
	bh = aw
	bi = ax
	bj = az
	bk = V
	bl = aA
	bm = aZ
	bn = aB
	bo = aC
	bp = ay
	bq = aD
	br = aE
	bs = aF
	bt = aG
	bu = aH
	bv = aI
	bw = aJ
	bx = aK
	goto h
bO:
	bg = av
	a3 = jR
	bh = aw
	bi = ax
	bj = az
	bk = V
	bl = aA
	bm = aZ
	bn = aB
	bo = aC
	bp = ay
	bq = aD
	br = aE
	bs = aF
	bt = aG
	bu = aH
	bv = aI
	bw = aJ
	bx = aK
	goto h
bP:
	bg = av
	a3 = jR
	bh = aw
	bi = ax
	bj = az
	bk = V
	bl = aA
	bm = aZ
	bn = aB
	bo = aC
	bp = ay
	bq = aD
	br = aE
	bs = aF
	bt = aG
	bu = aH
	bv = aI
	bw = aJ
	bx = aK
	goto h
bJ:
	n3 = 45
	goto bK
bG:
	eK = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(al)))
	if uB <= i9 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = i9 + 1
	uC = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(uC+i9<<2)))
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(cH)+16)))
	if ja&36 != 0 {
		goto gy
	}
	if ja&8 == 0 {
		goto gz
	}
	jY = *(*float64)(unsafe.Add(a, uint32(cH)))
	if base.F64_lt(jY, float64(-9.223372036854775e+18)) != 0 {
		goto gA
	}
	if base.F64_gt(jY, float64(9.223372036854775e+18)) != 0 {
		goto gB
	}
	qg = base.I64_trunc_sat_f64_s(jY)
gC:
	bg = b0
	a3 = qg
	bh = b1
	bi = b2
	bj = b3
	bk = al
	bl = b4
	bm = eK
	bn = b5
	bo = b6
	bp = a0
	bq = b7
	br = bf
	bs = cG
	bt = b8
	bu = b9
	bv = ca
	bw = cb
	bx = cc
	goto h
gz:
	if ja&18 == 0 {
		goto R
	}
	uD = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if uD == 0 {
		goto R
	}
	uE = m.G0
	n4 = 16
	eL = uE - n4
	m.G0 = eL
	*(*int64)(unsafe.Add(a, uint32(eL)+8)) = 0
	uF = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	uG = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+18)))
	uI = Fn20109(m, uF, eL+8, uG, uH)
	a = m.M
	v5 = *(*int64)(unsafe.Add(a, uint32(eL)+8))
	m.G0 = eL + n4
	bg = b0
	a3 = v5
	bh = b1
	bi = b2
	bj = b3
	bk = al
	bl = b4
	bm = eK
	bn = b5
	bo = b6
	bp = a0
	bq = b7
	br = bf
	bs = cG
	bt = b8
	bu = b9
	bv = ca
	bw = cb
	bx = cc
	goto h
gy:
	v4 = *(*int64)(unsafe.Add(a, uint32(cH)))
	qg = v4
	goto gC
gA:
	ai = b0
	dB = int64(-9223372036854775807 - 1)
	aL = b1
	dr = b2
	eM = b3
	ga = al
	gb = b4
	ds = eK
	dt = b5
	gc = b6
	gd = a0
	ge = b7
	gf = bf
	gg = cG
	gh = b8
	gi = b9
	du = ca
	gj = cb
	gk = cc
	goto H
gB:
	ai = b0
	dB = 9223372036854775807
	aL = b1
	dr = b2
	eM = b3
	ga = al
	gb = b4
	ds = eK
	dt = b5
	gc = b6
	gd = a0
	ge = b7
	gf = bf
	gg = cG
	gh = b8
	gi = b9
	du = ca
	gj = cb
	gk = cc
	goto H
bH:
	n5 = (a0 + 7) & -8
	v6 = *(*int64)(unsafe.Add(a, uint32(n5)))
	n6 = n5 + 8
	qh = v6
	goto bI
bE:
	n7 = 0
	goto bF
bx:
	n8 = eM - base.B2i32(ds&255 != 0)
	if n8 < dr {
		goto gD
	}
	n9 = n8
gE:
	by = n9
	goto by
gD:
	n9 = dr
	goto gE
aZ:
	gm = jc + jd
	oe = gm - 1
	if gc == 22 {
		goto gF
	}
	eN = oe
gG:
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(du)+4)))
	jT = int64(*(*uint8)(unsafe.Add(a, uint32(du)+1)))
	oi = 0
	gQ = dB
gH:
	eO = oi - 1
	je = eO + eN
	ql = base.I64_div_u_s(gQ, jT)
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(uV+23764112+base.I32_wrap_i64(gQ-ql*jT)))))
	*(*uint8)(unsafe.Add(a, uint32(je))) = uint8(uW)
	if uint64(jT) <= uint64(gQ) {
		oi = eO
		gQ = ql
		goto gH
	}
	oj = gm - eN + (eO ^ -1)
	if by <= oj {
		goto gI
	}
	jf = je + (by ^ -1 + gm - eN - eO)
	ok = eN + by - jd - jc + eO + 1
	if ok == 0 {
		gn = jf
		gp = by
		goto a0
	}
	base.MemoryFill(m, jf, int32(48), ok)
	gn = jf
	gp = by
a0:
	if dt&255 == 0 {
		gt = gn
		goto a1
	}
	ol = gp - 1
	om = base.I32_div_s(ol, int32(3))
	gq = gn - om
	if gp < 4 {
		gt = gq
		goto a1
	}
	uX = base.I32_rem_u_s(ol, int32(3))
	gr = 0
	gs = om
	on = uX + 1
gJ:
	oo = gr + gq
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(gs+oo))))
	*(*uint8)(unsafe.Add(a, uint32(oo))) = uint8(uY)
	op = on - 1
	if op == 0 {
		goto gK
	}
	os = gr
	jg = gs
	ot = op
gL:
	if 0 < jg {
		gr = os + 1
		gs = jg
		on = ot
		goto gJ
	}
	gt = gq
a1:
	if ds&255 != 0 {
		goto gM
	}
	gu = gt
gN:
	if gb&6684639 != 0 {
		gv = gu
		goto a2
	}
	if gg&255 == 0 {
		gv = gu
		goto a2
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(du)+5)))
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(ov)+uint32(_consts[259]))))
	jh = ov + 23764146
	ow = uZ
	ox = gu
gO:
	oy = 1
	ji = ox - oy
	*(*uint8)(unsafe.Add(a, uint32(ji))) = uint8(ow)
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	if oz != 0 {
		jh = jh + oy
		ow = oz
		ox = ji
		goto gO
	}
	gv = ji
a2:
	f = ai
	W = eM
	p = oe - gv
	u = gv
	C = aL
	D = gd
	s = od
	E = ga
	F = ge
	G = gf
	X = gi
	H = gj
	I = gk
	goto c
bz:
	od = 0
	jc = aL + 96
	jd = 70
	goto aZ
bA:
	uJ = base.I32_div_u_s(by, int32(3))
	eU = qi + base.I64_extend_i32_u(uJ)
	goto bB
ap:
	uO = Fn19928(m)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	oc = base.I32_wrap_i64(eU)
	if oc <= 0 {
		goto a3
	}
	if uO != 0 {
		goto a3
	}
	jb = Fn19930(m, eU)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	if jb != 0 {
		od = jb
		jc = jb
		jd = oc
		goto aZ
	}
a3:
	uR = 7
	*(*uint8)(unsafe.Add(a, uint32(ai)+20)) = uint8(uR)
	uS = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if uS == 0 {
		t = aL
		goto b
	}
	Fn19940(m, ai)
	a = m.M
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	t = aL
	goto b
bC:
	Fn19940(m, ai)
	a = m.M
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	goto bD
gF:
	of = gm - 3
	jS = 10
	qj = base.I64_div_u_s(dB, jS)
	qk = dB - qj*jS
	v9 = base.I64_rem_u_s(qj, jS)
	if v9 != 1 {
		goto gP
	}
	og = 0
gQ:
	if uint64(qk) <= 3 {
		goto gR
	}
	oh = 0
gS:
	uU = int32(*(*uint16)(unsafe.Add(a, uint32(oh<<1)+uint32(_consts[260]))))
	*(*uint16)(unsafe.Add(a, uint32(of))) = uint16(uU)
	eN = of
	goto gG
gP:
	og = base.I32_wrap_i64(qk)
	goto gQ
gR:
	oh = og
	goto gS
gI:
	gn = je
	gp = oj
	goto a0
gK:
	oq = 1
	or = gr + oq
	*(*uint8)(unsafe.Add(a, uint32(gq+or))) = uint8(dt)
	os = or
	jg = gs - oq
	ot = 3
	goto gL
gM:
	ou = gt - 1
	*(*uint8)(unsafe.Add(a, uint32(ou))) = uint8(ds)
	gu = ou
	goto gN
bt:
	jj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if X&255 == 0 {
		goto gT
	}
	oH = jj + p
	u6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(u6) <= uint32(oH) {
		goto gU
	}
	if p == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = oH
	if p == 0 {
		goto an
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, u8+jj, u, p)
an:
	wb = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	qn = base.I64_extend_i32_u(eP)
	wc = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	if uint64(wb) <= uint64(qn+wc) {
		goto gV
	}
	oJ = eP
gW:
	oK = oJ + 1
gX:
	oL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jl = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = oL + jl
	va = *(*int32)(unsafe.Add(a, uint32(f)+4))
	vb = 32
	*(*uint8)(unsafe.Add(a, uint32(oL+va))) = uint8(vb)
	oM = oK - jl
	if uint32(jl) < uint32(oM) {
		oK = oM
		goto gX
	}
	goto g
gT:
	wa = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	qm = base.I64_extend_i32_u(eP)
	if uint64(wa) <= uint64(qm+base.I64_extend_i32_u(jj)) {
		goto gY
	}
	oB = eP
gZ:
	oC = oB + 1
g0:
	oD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jk = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = oD + jk
	u1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u2 = 32
	*(*uint8)(unsafe.Add(a, uint32(oD+u1))) = uint8(u2)
	oE = oC - jk
	if uint32(jk) < uint32(oE) {
		oC = oE
		goto g0
	}
g1:
	oF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	oG = oF + p
	u3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(u3) <= uint32(oG) {
		goto g2
	}
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = oG
	if p == 0 {
		goto g
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, u5+oF, u, p)
	goto g
gY:
	oA = Fn19938(m, f, qm)
	a = m.M
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	if oA <= 0 {
		goto g1
	}
	oB = oA
	goto gZ
g2:
	Fn19934(m, f, u, p)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	goto g
gU:
	Fn19934(m, f, u, p)
	a = m.M
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	goto an
gV:
	oI = Fn19938(m, f, qn)
	a = m.M
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	if oI <= 0 {
		goto g
	}
	oJ = oI
	goto gW
bu:
	Fn19934(m, f, u, p)
	a = m.M
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	goto g
bv:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a1 == 0 {
		goto a4
	}
	vf = *(*int32)(unsafe.Add(a, uint32(a1)+356))
	if uint32(vf) <= uint32(s) {
		goto a5
	}
	vg = *(*int32)(unsafe.Add(a, uint32(a1)+348))
	if uint32(vg) <= uint32(s) {
		goto g3
	}
	vi = *(*int32)(unsafe.Add(a, uint32(a1)+352))
	if uint32(s) < uint32(vi) {
		goto a5
	}
	vj = *(*int32)(unsafe.Add(a, uint32(a1)+336))
	*(*int32)(unsafe.Add(a, uint32(s))) = vj
	*(*int32)(unsafe.Add(a, uint32(a1)+336)) = s
	b = f
	P = F + 1
	cM = u
	c = C
	cN = D
	d = E
	g = G
	h = H
	n = I
	goto m
a4:
	vm = *(*int32)(unsafe.Add(a, _consts[199]))
	if vm != 0 {
		goto g4
	}
g5:
	vu = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[vu].(func(*base.Module, int32))(m, s)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	goto bw
a5:
	vk = *(*int32)(unsafe.Add(a, uint32(a1)+528))
	if vk == 0 {
		goto a4
	}
	Fn19923(m, a1, s)
	a = m.M
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	b = f
	P = F + 1
	cM = u
	c = C
	cN = D
	d = E
	g = G
	h = H
	n = I
	goto m
g3:
	vh = *(*int32)(unsafe.Add(a, uint32(a1)+344))
	*(*int32)(unsafe.Add(a, uint32(s))) = vh
	*(*int32)(unsafe.Add(a, uint32(a1)+344)) = s
	b = f
	P = F + 1
	cM = u
	c = C
	cN = D
	d = E
	g = G
	h = H
	n = I
	goto m
g4:
	vn = *(*int32)(unsafe.Add(a, _consts[218]))
	vo = m.T0[vn].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	vq = 25704416
	vr = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = vr - vo
	vs = 25704452
	vt = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = vt - 1
	goto g5
bg:
	Fn19934(m, b, 9273839, 1)
	a = m.M
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	t = c
	goto b
}
func Fn19934(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = Fn19938(m, l0, base.I64_extend_i32_s(l2))
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	if 0 < b {
		if b != 0 {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			base.MemoryCopy(m, d+e, l1, b)
		} else {
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + b
	} else {
	}
	return
}
func Fn19936(m *base.Module, l0 int32) float64 {
	a := m.M
	var j, b, c, k, d, e, l, n, o, f, p, q, r, g, h, s int32
	var t, u, v, w, i, x, y, z, A int32
	var B float64
	_, _ = x, z
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if k != 1 {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if d&512 != 0 {
		goto f
	}
	if d&24578 != 2 {
		goto a
	}
	if d&4096 != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s <= h {
		goto a
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(t)
c:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	v = u | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = w
h:
	x = Fn20188(m, i, b+8)
	a = m.M
b:
	B = *(*float64)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return B
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y == 0 {
		goto i
	}
	z = Fn20307(m, l0, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto b
f:
	i = c
	goto h
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 14052 {
		goto j
	}
	g = e
k:
	if g == 14053 {
		goto c
	}
	goto a
j:
	l = *(*int32)(unsafe.Add(a, _consts[218]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f+1) <= uint32(n) {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = r
	goto k
d:
	return float64(0)
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(p+f))) = uint8(q)
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
}
func Fn19937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, w, x, j, k, y, z, l, A, B, C, D, E, d, F int32
	var n, G, H, I, J, b, K, L, N, o, p, O, P, q, Q, R int32
	var S, T, U, r, e, V, W, X, Y, Z, aa, f, s, g, ab, ac int32
	var ad, ae, t, af, ag, ah, u, ai, v, aj, ak, al, am, an, ao, ap int32
	var h int32
	_, _, _ = H, ab, al
	i = 0
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if c&18 != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 32 <= ad {
		goto i
	}
	af = Fn19985(m, l0, 32, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = ah
k:
	Fn20305(m, u, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(v)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	ak = aj | 514
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ak)
	if l1 == v {
		goto b
	}
	al = Fn20065(m, l0, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ao != l1&247 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = ap
c:
	return h
h:
	if c&1024 == 0 {
		d = c
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = w + x
	if j <= 0 {
		goto m
	}
	k = j
n:
	y = Fn19985(m, l0, k, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		h = i
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto o
	}
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + D
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	d = E & -1537
d:
	F = d | 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(F)
	n = l1 & 247
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if n != G {
		goto q
	}
r:
	if l1&8 == 0 {
		goto s
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if K&1 == 0 {
		g = b
		goto e
	}
	if b&18 == 0 {
		f = b
		goto f
	}
	if b&1024 == 0 {
		e = b
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = L + N
	if o <= 0 {
		goto t
	}
	p = o
u:
	O = Fn19985(m, l0, p, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		h = i
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto v
	}
w:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S + T
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	r = U & -1537
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(r)
	e = r
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if V != 0 {
		goto x
	}
y:
	Y = Fn20061(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto z
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	f = aa
f:
	s = f & 49151
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(s)
	g = s
e:
	if g&514 != 2 {
		goto b
	}
	ab = Fn20061(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
m:
	if c&16 == 0 {
		d = c
		goto d
	}
	k = 1
	goto n
a:
	return 0
o:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, A+B, int32(0), l)
	goto p
q:
	H = Fn20065(m, l0, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto r
s:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	g = J
	goto e
t:
	if b&16 == 0 {
		e = b
		goto g
	}
	p = 1
	goto u
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, Q+R, int32(0), q)
	goto w
x:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if W == X {
		f = e
		goto f
	}
	goto y
z:
	return 0
j:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(an)
	goto b
i:
	ae = c & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ae)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	u = t
	goto k
l:
	return 0
}
func Fn19938(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var r, A, s, B, t, h, C, D, E, l, F, b, G, H, I, J int32
	var n, u, i, K, d, L, N, O, P, Q, R, S, T, U, j, V int32
	var c, o, p, W, e, X, Y, Z, aa, ab, ac, v, ad, ae, af, ag int32
	var ah, q, ai, aj, f int32
	var w, x, y, z, k, g, ak int64
	r = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if A != 0 {
		f = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		goto j
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if l&4 != 0 {
		goto k
	}
	b = r
l:
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	x = l1 + w + 1
	y = w + x
	z = base.I64_extend_i32_u(s)
	if z < y {
		goto m
	}
	k = y
n:
	if z < k {
		goto o
	}
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(k)
	g = k & 4294967295
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto p
	}
	T = Fn19932(m, b, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = T
f:
	if j == 0 {
		goto q
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	c = j
	o = V
g:
	if o&4 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto c
	}
	if p == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, c, W, p)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(X) <= uint32(c) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(Y) <= uint32(c) {
		q = 128
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(c) < uint32(Z) {
		goto d
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+310)))
	q = aa
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	aj = ai | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aj)
	f = base.I32_wrap_i64(l1)
b:
	return f
j:
	B = 18
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(B)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 18
	C = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = C + 1
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	return D + (E ^ -1)
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = F
	goto l
m:
	k = x
	goto n
o:
	Fn19940(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 18
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 0 {
		goto r
	}
s:
	n = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == n {
		f = n
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(u)+268))
	if i == 0 {
		f = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 18
	K = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = K + 1
	return 0
a:
	return 0
r:
	Fn19940(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto s
d:
	af = *(*int32)(unsafe.Add(a, _consts[218]))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = ag
	goto h
q:
	Fn19940(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ac)
	v = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad == v {
		f = v
		goto b
	}
	Fn19940(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return 0
p:
	if b == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(O) <= uint32(b) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(P) <= uint32(b) {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(b) < uint32(Q) {
		goto e
	}
	ak = int64(*(*uint16)(unsafe.Add(a, uint32(d)+310)))
	if uint64(g) <= uint64(ak) {
		c = b
		o = l
		goto g
	}
e:
	R = Fn19944(m, d, b, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = R
	goto f
t:
	L = Fn19943(m, d, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = L
	goto f
u:
	if 129 <= uint64(g) {
		goto e
	}
	c = b
	o = l
	goto g
}
func Fn19939(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	Fn19933(m, l0, l1, l2)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn19943(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var g int64
	var h, i, j, b, k, l, c, n, o, d, p, q, e, r, s, t int32
	var u, v, f int32
	g = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+308)))
	if uint64(g) < uint64(l1) {
		goto d
	}
	if 128 < uint64(l1) {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if b != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = o + 1
	return c
c:
	return f
a:
	u = Fn20126(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	f = u
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if h == 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if j == 0 {
		goto a
	}
	f = 0
	goto c
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = i + 1
	goto a
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if d != 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if e != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = t + 1
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = l + 1
	return b
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = q + 1
	return d
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = s + 1
	return e
f:
	return 0
}
func Fn19944(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var h, p, q, r, s, t, c, u, v, w, g, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, i, P, Q, f int32
	var R, S, T, j, U, k, V, l, n, e, W, o, d, b, X int32
	_, _ = I, K
	h = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < h {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if r != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(s) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(t) <= uint32(l1) {
		goto d
	}
	c = Fn19943(m, l0, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		d = h
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(l1) < uint32(v) {
		goto h
	}
	g = 128
i:
	if g != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(x) <= uint32(l1) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(y) <= uint32(l1) {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(A) {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	b = c
c:
	X = m.G0
	m.G0 = X + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b = 0
	goto c
b:
	b = d
	goto c
d:
	i = Fn19932(m, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if Q != 0 {
		goto m
	}
	f = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if R != 0 {
		d = f
		goto b
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < T {
		goto n
	}
o:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(j)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = U + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if k == j {
		d = f
		goto b
	}
	Fn19984(m, k, 8397351, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	n = *(*int32)(unsafe.Add(a, uint32(l)+168))
	if n == 0 {
		d = f
		goto b
	}
	e = n
p:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	W = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = W + 1
	o = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if o != 0 {
		e = o
		goto p
	}
	d = f
	goto b
a:
	return 0
h:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	g = w
	goto i
j:
	base.MemoryCopy(m, c, l1, g)
	goto k
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if C != 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, _consts[199]))
	if E != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[N].(func(*base.Module, int32))(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = c
	goto c
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	b = c
	goto c
q:
	Fn19923(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = c
	goto c
r:
	F = *(*int32)(unsafe.Add(a, _consts[218]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 25704416
	J = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = J - G
	K = 25704452
	L = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = L - 1
	goto s
m:
	b = 0
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto o
}
func Fn19946(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c int64
	var d, g, h, i, j, b, k, e, l, n, o, p, q, r int32
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	c = f + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
	i = Fn19930(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = i
d:
	if b != 0 {
		goto e
	}
	p = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	return b
c:
	g = Fn19943(m, d, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto d
	}
a:
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = k + 1
	if e != 0 {
		goto g
	}
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	o = n | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	return b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, b, l, e)
	goto h
f:
	Fn19940(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19984(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, b, p, q, r, g, s, h, t, u, v, w, x, d, y int32
	var z, A, B, C, i, D, j, E, k, l, f, F, n, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, e, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at int32
	_, _, _, _ = U, W, ao, aq
	o = m.G0
	c = o - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	p = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 70
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	Fn19933(m, c+8, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(h)
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t == h {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if u&4 != 0 {
		goto e
	}
	v = Fn19946(m, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if y != 7 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if z != 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if A != 0 {
		goto b
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < C {
		goto j
	}
k:
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(i)
	D = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = D + 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if j == i {
		goto b
	}
	Fn19984(m, j, 8397351, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 7
	l = *(*int32)(unsafe.Add(a, uint32(k)+168))
	if l == 0 {
		goto b
	}
	f = l
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 7
	F = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = F + 1
	n = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if n != 0 {
		f = n
		goto l
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G <= -2 {
		goto m
	}
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	if H != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ac + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ad) <= uint32(e) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(ae) <= uint32(e) {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(e) < uint32(ag) {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
g:
	m.G0 = c + 112
	return
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	goto n
o:
	if d == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(I) <= uint32(d) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(J) <= uint32(d) {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(L) {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
d:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aa == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 7
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ab + 1
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if O != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, _consts[199]))
	if Q != 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[Y].(func(*base.Module, int32))(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto d
r:
	Fn19923(m, b, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
s:
	R = *(*int32)(unsafe.Add(a, _consts[218]))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 25704416
	V = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = V - S
	W = 25704452
	X = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = X - 1
	goto t
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if ai != 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, _consts[199]))
	if ak != 0 {
		goto v
	}
w:
	as = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[as].(func(*base.Module, int32))(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	goto c
u:
	Fn19923(m, b, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
v:
	al = *(*int32)(unsafe.Add(a, _consts[218]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25704416
	ap = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = ap - am
	aq = 25704452
	ar = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = ar - 1
	goto w
}
func Fn19985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, p, b, q, c, H, I, J, r, K, s, L, N, O, P int32
	var t, Q, R, u, S, T, v, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, j, k, ae, l, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var e, aq, d, f, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, w, aI, aJ, aK, aL, n, g, x, aM, aN, aO int32
	var y, h, aP, aQ, aR, aS, aT, aU, aV, o, z, A, aW, B, aX, aY int32
	var aZ, a0, C, a1, a2, D, a3 int32
	var i, a4, E int64
	_, _, _, _, _, _ = Y, aa, aj, al, aC, aE
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l2 == 0 {
		goto g
	}
	if p <= 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b != q {
		d = q
		goto h
	}
	i = base.I64_extend_i32_s(l1)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto m
	}
	k = Fn19932(m, b, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	if k != 0 {
		e = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, _consts[199]))
	if af != 0 {
		goto o
	}
p:
	an = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[an].(func(*base.Module, int32))(m, l)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = ap
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	g = e
	x = 1
q:
	if g == 0 {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)+360))
	if uint32(aP) <= uint32(g) {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+348))
	if uint32(aQ) <= uint32(g) {
		o = 128
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)+352))
	if uint32(g) < uint32(aR) {
		goto e
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(h)+310)))
	o = aS
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	if x != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	base.MemoryCopy(m, aW, z, A)
f:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if B&4096 != 0 {
		goto s
	}
	C = B
t:
	a1 = C & 36863
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a2
	D = 0
u:
	a3 = m.G0
	m.G0 = a3 + 32
	return D
l:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = base.I64_extend_i32_s(l1)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto v
	}
	aK = Fn19930(m, E)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = aK
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	g = n
	x = base.B2i32(l2 == 0)
	goto q
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(ar) <= uint32(d) {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+348))
	if uint32(as) <= uint32(d) {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+352))
	if uint32(d) < uint32(au) {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	*(*int32)(unsafe.Add(a, uint32(f)+336)) = d
	goto c
g:
	if p <= 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = aq
	goto h
m:
	if b != 0 {
		goto y
	}
	r = Fn19943(m, c, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	e = r
	goto b
d:
	s = Fn19944(m, c, b, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s == 0 {
		goto z
	}
	j = s
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	e = j
	goto b
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(H) <= uint32(b) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(I) <= uint32(b) {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(J) {
		goto d
	}
	a4 = int64(*(*uint16)(unsafe.Add(a, uint32(c)+310)))
	if uint64(a4) < uint64(i) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	e = b
	goto b
B:
	if 129 <= uint32(l1) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	e = b
	goto b
a:
	return 0
z:
	N = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(N) <= uint32(b) {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(O) <= uint32(b) {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if !(uint32(b) < uint32(Q)) {
		R = *(*int32)(unsafe.Add(a, uint32(c)+336))
		*(*int32)(unsafe.Add(a, uint32(b))) = R
		*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
		u = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
		e = u
		goto b
	}
C:
	S = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if S != 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, _consts[199]))
	if U != 0 {
		goto F
	}
G:
	ac = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[ac].(func(*base.Module, int32))(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = 0
	goto A
D:
	P = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	e = t
	goto b
E:
	Fn19923(m, c, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	e = v
	goto b
F:
	V = *(*int32)(unsafe.Add(a, _consts[218]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25704416
	Z = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = Z - W
	aa = 25704452
	ab = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = ab - 1
	goto G
n:
	e = 0
	goto b
o:
	ag = *(*int32)(unsafe.Add(a, _consts[218]))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 25704416
	ak = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = ak - ah
	al = 25704452
	am = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = am - 1
	goto p
j:
	if d == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[199]))
	if ay != 0 {
		goto H
	}
I:
	aG = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[aG].(func(*base.Module, int32))(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
k:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+528))
	if aw == 0 {
		goto j
	}
	Fn19923(m, f, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
x:
	at = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = d
	goto c
H:
	az = *(*int32)(unsafe.Add(a, _consts[218]))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 25704416
	aD = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = aD - aA
	aE = 25704452
	aF = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = aF - 1
	goto I
v:
	aI = Fn19943(m, w, E)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = aI
	goto w
r:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aM&144 != 0 {
		goto J
	}
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aO)
K:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	D = 7
	goto u
J:
	Fn19989(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto K
e:
	aT = *(*int32)(unsafe.Add(a, _consts[218]))
	aU = m.T0[aT].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = aU
	goto i
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[aY].(func(*base.Module, int32))(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	C = a0
	goto t
}
func Fn20061(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, n, o, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = Fn19985(m, l0, d+3, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e != 0 {
		c = 7
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		b = 0
		*(*uint8)(unsafe.Add(a, uint32(g+h))) = uint8(b)
		i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*uint8)(unsafe.Add(a, uint32(i+j+1))) = uint8(b)
		k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*uint8)(unsafe.Add(a, uint32(k+l+2))) = uint8(b)
		n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
		o = n | 512
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(o)
		c = b
	}
	return c
}
func Fn20065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, bb, bc, bd, p, be, bf, ao, ap, bg, bh, aq, bi, bj, bk, bl int32
	var bm, ar, O, bn, bo, bp, bq, br, bs, P, bt, as, at, u, au, bu int32
	var bv, av, Q, R, j, q, aw, bw, bx, by, bz, b, g, bA, c, k int32
	var ax, v, D, E, bB, ay, S, T, bC, az, aA, bD, aB, bE, bF, aC int32
	var bG, bH, aD, aE, bI, bJ, bK, U, V, W, F, h, G, X, aF, H int32
	var aG, Y, aH, aI, aJ, aK, e, l, Z, w, r, aL, bL, aM, bM, aN int32
	var aO, bN, bO, aa, ab, aP, I, i, J, ac, aQ, K, aR, ad, aS, aT int32
	var aU, aV, f, n, ae, x, y, aW, bP, aX, bQ, aY, bR, af, ag, s int32
	var bS, d, o, aZ, z, L, N, bT, a0, ah, ai, bU, a1, a2, bV, a3 int32
	var bW, bX, a4, bY, bZ, a5, a6, b0, b1, b2, aj, ak, al, A, a7, a8 int32
	var a9, b3, b4, b5, B, b6, b7, b8, b9, ca, cb, cc, am, C, cd int32
	var ba, an int64
	t = l1
	bb = m.G0
	m.G0 = bb - 32
	bc = m.G0
	if bc < 0 {
		goto r
	}
	if t == 1 {
		goto h
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if bd == 1 {
		goto h
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if p&18 == 0 {
		P = p
		goto i
	}
	if p&1024 == 0 {
		O = p
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = be + bf
	if ao <= 0 {
		goto s
	}
	ap = ao
t:
	bg = Fn19985(m, l0, ap, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq != 0 {
		goto v
	}
w:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bk + bl
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	ar = bm & -1537
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ar)
	O = ar
j:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bn != 0 {
		goto x
	}
y:
	bq = Fn20061(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto z
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	P = bs
i:
	bt = P & 49151
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(bt)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 2 <= as {
		goto A
	}
B:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(t)
	C = 0
b:
	cd = m.G0
	m.G0 = cd + 32
	return C
r:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 1 {
		goto C
	}
	j = Q
	an = base.I64_extend_i32_s(Q)<<1 + 2
D:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aw != 0 {
		goto E
	}
	by = Fn19930(m, an)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	b = by
F:
	if b == 0 {
		goto G
	}
	g = q + j
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	switch bA - 1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if j <= 0 {
		A = b
		goto e
	}
	d = b
	o = q
J:
	aZ = o + 2
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	N = z | L<<8
	if L&248 != 216 {
		goto k
	}
	if uint32(g) <= uint32(aZ) {
		goto k
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	ah = 63
	ai = 128
	bU = a0&ah | ai
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bU)
	a1 = 10
	a2 = N<<(uint(a1)%32)&983040 + 65536
	bV = int32(uint32(a2)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bV)
	a3 = z << (uint(a1) % 32)
	bW = int32(uint32(a2|a3&61440)>>12)&ah | ai
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bW)
	bX = int32(uint32(a0|bT<<8&768|a3)>>6)&ah | ai
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bX)
	a4 = 4
	ak = d + a4
	al = o + a4
K:
	if uint32(al) < uint32(g) {
		d = ak
		o = al
		goto J
	}
	A = ak
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A - b
	a7 = A
L:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	b3 = a9&2109 | 514
	if a9&36864 == a8 {
		goto M
	}
N:
	Fn20049(m, l0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
O:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(t)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B == 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+360))
	if uint32(b6) <= uint32(b) {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+348))
	if uint32(b7) <= uint32(b) {
		am = 128
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+352))
	if uint32(b) < uint32(b8) {
		goto f
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+310)))
	am = b9
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am
	C = 0
	goto b
s:
	if p&16 == 0 {
		O = p
		goto j
	}
	ap = 1
	goto t
a:
	return 0
u:
	C = 7
	goto b
v:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, bi+bj, int32(0), aq)
	goto w
x:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bo == bp {
		P = O
		goto i
	}
	goto y
z:
	C = 7
	goto b
A:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = at
P:
	au = u + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bu)
	av = u + 2
	if uint32(av) < uint32(at+as&-2) {
		u = av
		goto P
	}
	goto B
C:
	R = Q & -2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	ba = 1
	j = R
	an = base.I64_extend_i32_s(R)<<(uint(ba)%64) | ba
	goto D
E:
	bw = Fn19943(m, aw, an)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	b = bw
	goto F
G:
	C = 7
	goto b
H:
	if t != 2 {
		goto Q
	}
	if j <= 0 {
		s = b
		goto g
	}
	aP = q + j
	I = q
	i = b
R:
	J = I + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if uint32(ac) < 192 {
		goto S
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[261]))))
	if uint32(g) <= uint32(J) {
		f = aQ
		n = J
		goto m
	}
	K = J
	aR = aP - 1 - I
	ad = aQ
T:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aS&192 != 128 {
		f = ad
		n = K
		goto m
	}
	aT = aS&63 | ad<<6
	aU = 1
	aV = aR - aU
	if aV != 0 {
		K = K + aU
		aR = aV
		ad = aT
		goto T
	}
	f = aT
	n = aP
m:
	ae = 65533
	if f&-2 == 65534 {
		x = n
		y = ae
		goto c
	}
	if uint32(f) < 128 {
		x = n
		y = ae
		goto c
	}
	if f&-2048 == 55296 {
		x = n
		y = ae
		goto c
	}
	if 65535 < uint32(f) {
		goto U
	}
	x = n
	y = f
c:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(y)
	af = x
	ag = i + 2
V:
	if uint32(af) < uint32(g) {
		I = af
		i = ag
		goto R
	}
	s = ag
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s - b
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bS)
	a7 = s + 1
	goto L
I:
	if j <= 0 {
		A = b
		goto e
	}
	c = b
	k = q
W:
	ax = k + 2
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	E = v | D<<8
	if D&248 != 216 {
		goto n
	}
	if uint32(g) <= uint32(ax) {
		goto n
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	S = 63
	T = 128
	bC = ay&S | T
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bC)
	az = 10
	aA = E<<(uint(az)%32)&983040 + 65536
	bD = int32(uint32(aA)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bD)
	aB = v << (uint(az) % 32)
	bE = int32(uint32(aA|aB&61440)>>12)&S | T
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bE)
	bF = int32(uint32(ay|bB<<8&768|aB)>>6)&S | T
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bF)
	aC = 4
	V = c + aC
	W = k + aC
X:
	if uint32(W) < uint32(g) {
		c = V
		k = W
		goto W
	}
	A = V
	goto e
n:
	if uint32(E) <= 127 {
		goto Y
	}
	if uint32(D) <= 7 {
		goto Z
	}
	aD = 63
	aE = 128
	bI = v&aD | aE
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bI)
	bJ = int32(uint32(D)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bJ)
	bK = int32(uint32(E)>>6)&aD | aE
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bK)
	U = c + 3
o:
	V = U
	W = ax
	goto X
Y:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	U = c + 1
	goto o
Z:
	bG = v&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bG)
	bH = int32(uint32(E)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	U = c + 2
	goto o
Q:
	if j <= 0 {
		s = b
		goto g
	}
	F = q
	h = b
aa:
	G = F + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32(X) < 192 {
		goto ab
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[261]))))
	if uint32(g) <= uint32(G) {
		e = aF
		l = G
		goto p
	}
	H = G
	aG = g - 1 - F
	Y = aF
ac:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aH&192 != 128 {
		e = Y
		l = H
		goto p
	}
	aI = aH&63 | Y<<6
	aJ = 1
	aK = aG - aJ
	if aK != 0 {
		H = H + aJ
		aG = aK
		Y = aI
		goto ac
	}
	e = aI
	l = g
p:
	Z = 65533
	if e&-2 == 65534 {
		w = l
		r = Z
		goto d
	}
	if uint32(e) < 128 {
		w = l
		r = Z
		goto d
	}
	if e&-2048 == 55296 {
		w = l
		r = Z
		goto d
	}
	if 65535 < uint32(e) {
		goto ad
	}
	w = l
	r = e
d:
	aL = 8
	bL = r<<(uint(aL)%32) | int32(uint32(r&65280)>>(uint(aL)%32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bL)
	aa = w
	ab = h + 2
ae:
	if uint32(aa) < uint32(g) {
		F = aa
		h = ab
		goto aa
	}
	s = ab
	goto g
ad:
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(e)
	aM = 3
	bM = int32(uint32(e)>>8)&aM | 220
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bM)
	aN = e - 65536
	aO = 10
	bN = int32(uint32(aN)>>(uint(aO)%32))&192 | int32(uint32(e)>>(uint(aO)%32))&63
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bN)
	bO = int32(uint32(aN)>>18)&aM | 216
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bO)
	aa = l
	ab = h + 4
	goto ae
ab:
	w = G
	r = X
	goto d
U:
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(f)
	aW = 3
	bP = int32(uint32(f)>>8)&aW | 220
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(bP)
	aX = f - 65536
	bQ = int32(uint32(aX)>>18)&aW | 216
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bQ)
	aY = 10
	bR = int32(uint32(aX)>>(uint(aY)%32))&192 | int32(uint32(f)>>(uint(aY)%32))&63
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bR)
	af = n
	ag = i + 4
	goto V
S:
	x = J
	y = ac
	goto c
k:
	if uint32(N) <= 127 {
		goto af
	}
	if uint32(L) <= 7 {
		goto ag
	}
	a5 = 63
	a6 = 128
	b0 = z&a5 | a6
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(b0)
	b1 = int32(uint32(L)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b1)
	b2 = int32(uint32(N)>>6)&a5 | a6
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(b2)
	aj = d + 3
q:
	ak = aj
	al = aZ
	goto K
af:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	aj = d + 1
	goto q
ag:
	bY = z&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bY)
	bZ = int32(uint32(N)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bZ)
	aj = d + 2
	goto q
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b4 == 0 {
		goto O
	}
	goto N
f:
	ca = *(*int32)(unsafe.Add(a, _consts[218]))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	am = cb
	goto l
}
func Fn20126(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, i, j, k, l, n, d, o, e, p, f, g, b, q, h int32
	c = Fn19930(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if c != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if k != 0 {
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < n {
		goto c
	}
d:
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(d)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = o + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if e == d {
		goto a
	}
	Fn19984(m, e, 8397351, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 7
	g = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if g == 0 {
		goto a
	}
	b = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q + 1
	h = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if h != 0 {
		b = h
		goto e
	}
a:
	return c
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto d
}
func Fn20305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, k, l, e, C, n, o, D, h, p, E, f int32
	var q, i, F, r, G, H, I, s, t, J, u, K, v, L int32
	var c, g, d, w, j, x int64
	var N float64
	y = m.G0
	b = y - 48
	m.G0 = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if z&36 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 32
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if t != 0 {
		goto c
	}
	u = 17
d:
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn19939(m, b+24, 8768496, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+v))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
a:
	m.G0 = b + 48
	return
b:
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	if c <= 0 {
		goto f
	}
	g = c
g:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(B)
	k = 20
	if 10 <= uint64(g) {
		goto h
	}
	n = k
	x = g
i:
	o = n - 1
	D = base.I32_wrap_i64(x) | 48
	*(*uint8)(unsafe.Add(a, uint32(o+(b+24)))) = uint8(D)
	h = o
j:
	if c < 0 {
		goto k
	}
	f = h
l:
	q = 21 - f
	if q != 0 {
		goto m
	}
n:
	i = 20 - f
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if F&32 == 0 {
		goto a
	}
	r = l0 + i
	G = int32(*(*uint8)(unsafe.Add(a, _consts[262])))
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, _consts[263])))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = I + 2
	goto a
f:
	if c != 0 {
		g = 0 - c
		goto g
	}
	A = 48
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(A)
	i = 1
	goto o
h:
	l = k
	d = g
p:
	e = l - 2
	w = 100
	j = base.I64_div_u_s(d, w)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(d-j*w)<<1)+uint32(_consts[257]))))
	*(*uint16)(unsafe.Add(a, uint32(e+(b+24)))) = uint16(C)
	if 999 < uint64(d) {
		l = e
		d = j
		goto p
	}
	if uint64(d) < 100 {
		h = e
		goto j
	}
	n = e
	x = j
	goto i
k:
	p = h - 1
	E = 45
	*(*uint8)(unsafe.Add(a, uint32(p+(b+24)))) = uint8(E)
	f = p
	goto l
m:
	base.MemoryCopy(m, l0, b+24+f, q)
	goto n
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+98)))
	u = J
	goto d
e:
	return
}
func Fn20307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, J, u, K, i, c, L, v, j, d, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, k, w, ae, af, ag int32
	var ah, b, x, y, z, ai, A, l, n, B, aj, ak, C, q, D, o int32
	var p, E, al, F, am, G, r, H, f, g, an, ao, h, e, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, s int32
	var I int64
	_, _, _, _ = Y, aa, aA, aC
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if J == 1 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = base.I64_extend_i32_s(k>>1 + 2)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto j
	}
	ag = Fn19930(m, I)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b = ag
k:
	if b == 0 {
		goto l
	}
	x = k & -2
	y = x - 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ai != 2 {
		goto m
	}
	if k < 2 {
		goto d
	}
	A = 0
	l = A
	n = A
n:
	B = n + z
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(l+b))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	if ak != 0 {
		f = l
		g = n
		goto b
	}
	C = l + 1
	q = n + 2
	if q < y {
		l = C
		n = q
		goto n
	}
	f = C
	g = q
b:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(an)
	ao = Fn20188(m, b, l1)
	a = m.M
	if g < x {
		goto o
	}
	h = ao
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(ap) <= uint32(b) {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(aq) <= uint32(b) {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(b) < uint32(as) {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = b
	return h
c:
	return s
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		s = t
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn19943(m, K, base.I64_extend_i32_s(i)+1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		s = t
		goto c
	}
	if i != 0 {
		goto r
	}
s:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(v)
	j = Fn20188(m, c, l1)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == v {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(N) <= uint32(c) {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(O) <= uint32(c) {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(c) < uint32(Q) {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = c
	return j
a:
	return 0
r:
	base.MemoryCopy(m, c, u, i)
	goto s
g:
	U = *(*int32)(unsafe.Add(a, _consts[199]))
	if U != 0 {
		goto u
	}
v:
	ac = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[ac].(func(*base.Module, int32))(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return j
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if S == 0 {
		goto g
	}
	Fn19923(m, d, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return j
t:
	P = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	return j
u:
	V = *(*int32)(unsafe.Add(a, _consts[218]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25704416
	Z = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = Z - W
	aa = 25704452
	ab = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = ab - 1
	goto v
j:
	ae = Fn19943(m, w, I)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b = ae
	goto k
l:
	return 0
d:
	H = 0
	f = H
	g = H
	goto b
w:
	D = 0
	o = D
	p = D
x:
	E = p + z
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if al != 0 {
		f = o
		g = p
		goto b
	}
	F = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(E+F))))
	*(*uint8)(unsafe.Add(a, uint32(o+b))) = uint8(am)
	G = o + F
	r = p + 2
	if r < y {
		o = G
		p = r
		goto x
	}
	f = G
	g = r
	goto b
m:
	if 2 <= k {
		goto w
	}
	goto d
o:
	h = -100
	goto p
e:
	aw = *(*int32)(unsafe.Add(a, _consts[199]))
	if aw != 0 {
		goto y
	}
z:
	aE = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[aE].(func(*base.Module, int32))(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	s = h
	goto c
f:
	au = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if au == 0 {
		goto e
	}
	Fn19923(m, e, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return h
q:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = b
	return h
y:
	ax = *(*int32)(unsafe.Add(a, _consts[218]))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 25704416
	aB = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = aB - ay
	aC = 25704452
	aD = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = aD - 1
	goto z
}
func Fn20532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, H4, c, d, o5, H5, H6, H7, H8, o6, H9, f, hb, Ia, o7, Ib int32
	var Ic, Id, hc, hd, Ie, If, Ig, o8, Ih, Ii, Ij, cB, r, Ik, Il, Im int32
	var o9, dS, g, In, pa, he, Io, dT, dU, dV, pb, pc, Ip, pd, pe, pf int32
	var Iq, Ir, Is, pg, dW, bc, It, ph, hf, Iu, dX, dY, dZ, pi, pj, Iv int32
	var pk, pl, pm, Iw, b, y, Ix, Iy, x, hg, pn, Iz, IA, IB, IC, hh int32
	var ID, po, pp, IE, d0, IF, pq, hi, pr, b8, hj, ps, hk, hl, hm, pt int32
	var IG, IH, pu, d1, hn, pv, II, IJ, pw, px, py, pz, ho, pA, IK, IL int32
	var pB, IM, pC, IN, IO, IP, pD, hp, d2, IQ, IR, IS, IT, IU, IV, IW int32
	var IX, IY, hq, IZ, I0, I1, I2, I3, I4, I5, I6, I7, I8, pE, I9, Ja int32
	var Jb, Jc, hr, hs, d3, ak, pF, Jd, d4, ht, pG, hu, Je, Jf, pH, Jg int32
	var Jh, Ji, Jj, d5, Jk, hv, hw, pI, pJ, Jl, Jm, Jn, Jo, Jp, Jq, Jr int32
	var hx, Js, pK, d6, Jt, Ju, Jv, al, pL, d7, pM, Jw, pN, pO, hy, Jx int32
	var pP, pQ, hz, Jy, pR, hA, Jz, pS, pT, hB, JA, pU, pV, hC, JB, pW int32
	var hD, JC, pX, pY, pZ, hE, JD, p0, aC, aD, JE, JF, cC, JG, hF, d8 int32
	var p1, hG, p2, V, hH, p3, p4, p5, p6, p7, p8, p9, qa, qb, JH, qc int32
	var d9, JI, hI, qd, qe, ea, JJ, JK, JL, JM, JN, hJ, JO, JP, JQ, qf int32
	var eb, JR, JS, JT, am, qg, ec, qh, JU, qi, qj, hK, JV, qk, ql, hL int32
	var JW, qm, hM, JX, qn, qo, hN, JY, qp, qq, hO, JZ, qr, hP, J0, qs int32
	var qt, qu, hQ, J1, qv, aE, aF, J2, J3, cD, J4, hR, ed, qw, hS, qx int32
	var W, hT, qy, qz, qA, qB, qC, qD, qE, qF, qG, J5, qH, qI, qJ, J6 int32
	var J7, J8, b9, ee, hU, qK, J9, Ka, hV, Kb, cE, Kc, Kd, Ke, Kf, hW int32
	var bH, Kg, Kh, ef, hX, qL, qM, qN, Ki, qO, eg, qP, Kj, Kk, qQ, qR int32
	var Kl, qS, hY, qT, cF, Km, eh, qU, qV, qW, ei, hZ, h0, Kn, Ko, Kp int32
	var h1, h2, Kq, Kr, Ks, h3, qX, h4, h5, Kt, Ku, Kv, Kw, Kx, qY, Ky int32
	var Kz, h6, KA, KB, qZ, q0, KC, KD, KE, ej, KF, KG, KH, ek, q1, KI int32
	var KJ, h7, q2, cG, h8, KK, h9, ia, ib, ic, q3, KL, q4, q5, KM, KN int32
	var q6, KO, KP, q7, q8, el, KQ, KR, KS, KT, q9, ra, em, id, rb, KU int32
	var KV, en, ie, rc, KW, KX, ig, bI, rd, re, KY, rf, ih, KZ, K0, ii int32
	var K1, rg, K2, rh, K3, K4, eo, K5, ri, K6, rj, K7, rk, K8, K9, P int32
	var ij, ep, rl, rm, rn, La, Lb, eq, ro, rp, Lc, Ld, ik, il, er, rq int32
	var rr, rs, Le, Lf, es, rt, ru, Lg, Lh, im, in, et, rv, rw, rx, Li int32
	var Lj, eu, ry, rz, Lk, Ll, io, ip, ev, rA, rB, rC, Lm, Ln, ew, rD int32
	var rE, Lo, Lp, iq, ir, ex, rF, rG, rH, Lq, Lr, ey, rI, rJ, Ls, Lt int32
	var is, it, ez, rK, rL, rM, Lu, Lv, eA, rN, rO, Lw, Lx, iu, Ly, rP int32
	var Lz, bd, be, iv, eB, cH, LA, LB, LC, rQ, rR, LD, LE, LF, LG, LH int32
	var LI, LJ, LK, rS, rT, rU, LL, LM, LN, LO, iw, rV, LP, LQ, ix, rW int32
	var eC, iy, LR, iz, iA, iB, rX, rY, LS, rZ, LT, r0, LU, LV, r1, LW int32
	var eD, iC, LX, LY, LZ, L0, L3, L6, cI, eE, iD, r2, L7, L9, eF, iE int32
	var r3, Ma, Mb, eG, iF, r4, Mc, Md, r5, eH, Me, Mf, Mg, an, r6, eI int32
	var r7, Mh, r8, r9, iG, Mi, sa, sb, iH, Mj, sc, iI, Mk, sd, se, iJ int32
	var Ml, sf, sg, iK, Mm, sh, iL, Mn, si, sj, sk, iM, Mo, sl, aG, aH int32
	var Mp, Mq, cJ, Mr, iN, eJ, sm, iO, sn, X, iP, so, sp, sq, sr, ss int32
	var st, su, sv, sw, Ms, sx, sy, sz, bf, cK, Mt, Mu, Mv, sA, sB, sC int32
	var sD, Mw, cL, Mx, sE, sF, My, Mz, MA, MB, MC, MD, sG, ca, eK, ME int32
	var MF, MG, ao, sH, eL, sI, MH, sJ, sK, iQ, MI, sL, sM, iR, MJ, sN int32
	var iS, MK, sO, sP, iT, ML, sQ, sR, iU, MM, sS, iV, MN, sT, sU, sV int32
	var iW, MO, sW, aI, aJ, MP, MQ, cM, MR, iX, eM, sX, iY, sY, Y, iZ int32
	var sZ, s0, s1, s2, s3, s4, s5, s6, s7, MS, s8, cb, s9, ta, MT, MU int32
	var MV, tb, MW, MX, MY, MZ, M0, M1, M2, M3, M4, M5, M6, tc, M7, M8 int32
	var td, eN, M9, Na, Nb, ap, te, eO, tf, Nc, tg, th, i0, Nd, ti, tj int32
	var i1, Ne, tk, i2, Nf, tl, tm, i3, Ng, tn, to, i4, Nh, tp, i5, Ni int32
	var tq, tr, ts, i6, Nj, tt, aK, aL, Nk, Nl, cN, Nm, i7, eP, tu, i8 int32
	var tv, Z, i9, tw, tx, ty, tz, tA, tB, tC, tD, tE, Nn, tF, No, tG int32
	var Np, Nq, Nr, tH, tI, Ns, Nt, eQ, ja, Nu, Nv, jb, tJ, tK, Nw, cc int32
	var eR, Nx, Ny, Nz, aq, tL, eS, tM, NA, tN, tO, jc, NB, tP, tQ, jd int32
	var NC, tR, je, ND, tS, tT, jf, NE, tU, tV, jg, NF, tW, jh, NG, tX int32
	var tY, tZ, ji, NH, t0, aM, aN, NI, NJ, cO, NK, jj, eT, t1, jk, t2 int32
	var aa, jl, t3, t4, t5, t6, t7, t8, t9, ua, ub, NL, uc, cd, cP, ud int32
	var ue, NM, NN, ce, NO, NP, uf, ug, NQ, NR, uh, NS, cQ, NT, NU, NV int32
	var NW, jm, bJ, NX, NY, eU, jn, ui, uj, uk, NZ, ul, eV, um, N0, N1 int32
	var un, uo, N2, up, jo, N3, uq, N4, eW, ur, jp, us, N5, jq, bg, ut int32
	var eX, eY, jr, js, N6, eZ, uu, N7, uv, jt, ju, jv, jw, jx, N8, N9 int32
	var uw, ux, Oa, Ob, jy, uy, uz, e0, jz, uA, Oc, Od, e1, e2, uB, Oe int32
	var Of, Og, Oh, cR, cf, Oi, Oj, jA, Ok, Ol, Om, On, Oo, Op, Oq, Or int32
	var Os, uC, Ot, Ou, Ov, Ow, Ox, Oy, e3, Oz, jB, OA, OB, OC, OD, OE int32
	var OF, OG, OH, OI, OJ, OK, OL, OM, ON, OO, cS, OP, OQ, OR, OS, jC int32
	var cg, OT, OU, e4, jD, uD, uE, uF, OV, uG, e5, uH, OW, OX, uI, uJ int32
	var OY, uK, jE, e6, uL, uM, OZ, uN, O0, e7, uO, jF, uP, O1, jG, bh int32
	var uQ, e8, e9, jH, jI, O2, fa, uR, O3, uS, jJ, jK, jL, jM, jN, O4 int32
	var O5, uT, uU, O6, O7, O8, uV, O9, cT, Pa, Pb, Pc, Pd, jO, bK, Pe int32
	var Pf, fb, jP, uW, uX, uY, Pg, uZ, fc, u0, Ph, Pi, u1, u2, Pj, u3 int32
	var jQ, fd, jR, u4, Pk, Pl, Pm, Pn, ar, Po, u5, fe, Pp, u6, ff, Pq int32
	var u7, Pr, Ps, u8, u9, Pt, va, fg, aO, fh, fi, fj, vb, vc, vd, jS int32
	var jT, jU, Pu, jV, jW, Pv, ve, cU, jX, jY, Pw, vf, jZ, Px, Py, ch int32
	var vg, Pz, PA, vh, PB, PC, vi, PD, vj, vk, PE, j0, PF, vl, PG, vm int32
	var vn, vo, PH, PI, fk, vp, vq, j1, j2, j3, vr, PJ, PK, vs, j4, vt int32
	var vu, vv, vw, j5, vx, vy, j6, vz, PL, PM, Q, PN, vA, PO, PP, PQ int32
	var PR, PS, PT, PU, PV, PW, PX, PY, PZ, P0, P1, P2, P3, P4, P5, P6 int32
	var P7, P8, P9, Qa, Qb, Qc, Qd, Qe, Qf, vB, j7, vC, j8, ci, vD, j9 int32
	var ka, kb, vE, Qg, Qh, vF, Qi, Qj, vG, kc, Qk, Ql, R, bi, kd, ke int32
	var kf, kg, kh, ki, kj, bL, bM, Qm, bj, bk, Qn, Qo, fl, kk, vH, Qp int32
	var Qq, fm, kl, vI, Qr, Qs, cV, Qt, vJ, km, Qu, vK, vL, Qv, Qw, vM int32
	var Qx, Qy, kn, vN, cW, ko, Qz, kp, kq, kr, ks, vO, QA, vP, vQ, QB int32
	var QC, vR, QD, QE, vS, vT, QF, vU, QG, QH, kt, vV, cX, ku, QI, kv int32
	var kw, kx, ky, vW, QJ, vX, vY, QK, QL, vZ, QM, QN, v0, v1, QO, v2 int32
	var QP, QQ, kz, v3, cY, kA, QR, kB, kC, kD, kE, v4, QS, v5, v6, QT int32
	var QU, v7, QV, QW, v8, v9, QX, QY, QZ, Q0, Q1, Q2, Q3, wa, Q4, Q5 int32
	var kF, wb, cZ, kG, Q6, kH, kI, kJ, kK, wc, Q7, wd, we, Q8, Q9, wf int32
	var Ra, Rb, wg, wh, Rc, Rd, Re, Rf, Rg, Rh, wi, fn, Ri, Rj, Rk, as int32
	var wj, fo, wk, Rl, wl, wm, kL, Rm, wn, wo, kM, Rn, wp, kN, Ro, wq int32
	var wr, kO, Rp, ws, wt, kP, Rq, wu, kQ, Rr, wv, ww, wx, kR, Rs, wy int32
	var aP, aQ, Rt, Ru, c0, Rv, kS, fp, wz, kT, wA, ab, kU, wB, wC, wD int32
	var wE, wF, wG, wH, wI, wJ, Rw, wK, c1, cj, Rx, kV, wL, wM, wN, Ry int32
	var wO, fq, Rz, RA, RB, at, wP, fr, wQ, RC, wR, wS, kW, RD, wT, wU int32
	var kX, RE, wV, kY, RF, wW, wX, kZ, RG, wY, wZ, k0, RH, w0, k1, RI int32
	var w1, w2, w3, k2, RJ, w4, aR, aS, RK, RL, c2, RM, k3, fs, w5, k4 int32
	var w6, ac, k5, w7, w8, w9, xa, xb, xc, xd, xe, xf, RN, xg, ft, xh int32
	var k6, RO, fu, k7, fv, k8, fw, RP, k9, xi, xj, xk, fx, bl, fy, RQ int32
	var xl, RR, RS, xm, bN, la, bO, bP, RT, bm, bn, lb, lc, ld, le, lf int32
	var lg, lh, bQ, bR, RU, bo, bp, RV, RW, xn, xo, li, xp, lj, xq, RX int32
	var lk, xr, xs, fz, xt, RY, ll, RZ, R0, xu, R1, lm, xv, R2, R3, R4 int32
	var R5, R6, xw, R7, R8, R9, xx, Sa, xy, Sb, xz, xA, Sc, ln, xB, Sd int32
	var Se, Sf, Sg, Sh, Si, bq, br, xC, fA, lo, lp, Sj, Sk, Sl, xD, Sm int32
	var Sn, So, lq, fB, xE, ck, xF, xG, xH, au, Sp, Sq, Sr, Ss, lr, xI int32
	var xJ, fC, St, xK, ls, c3, xL, fD, xM, lt, Su, Sv, lu, Sw, Sx, lv int32
	var xN, lw, Sy, Sz, lx, xO, xP, SA, xQ, SB, SC, SD, SE, SF, SG, SH int32
	var ly, xR, SI, SJ, xS, fE, SK, SL, SM, av, xT, fF, xU, SN, xV, xW int32
	var lz, SO, xX, xY, lA, SP, xZ, lB, SQ, x0, x1, lC, SR, x2, x3, lD int32
	var SS, x4, lE, ST, x5, x6, x7, lF, SU, x8, aT, aU, SV, SW, c4, SX int32
	var lG, fG, x9, lH, ya, ad, lI, yb, yc, yd, ye, yf, yg, yh, yi, yj int32
	var SY, yk, c5, fH, SZ, yl, ym, S0, S1, S2, yn, fI, lJ, yo, S3, S4 int32
	var fJ, lK, yp, S5, S6, fK, lL, yq, S7, S8, fL, lM, yr, S9, Ta, c6 int32
	var ys, Tb, Tc, Td, Te, lN, Tf, Tg, yt, Th, Ti, yu, yv, yw, yx, lO int32
	var Tj, yy, Tk, yz, yA, Tl, lP, Tm, Tn, To, Tp, Tq, cl, Tr, yB, fM int32
	var Ts, Tt, Tu, aw, yC, fN, yD, Tv, yE, yF, lQ, Tw, yG, yH, lR, Tx int32
	var yI, lS, Ty, yJ, yK, lT, Tz, yL, yM, lU, TA, yN, lV, TB, yO, yP int32
	var yQ, lW, TC, yR, aV, aW, TD, TE, c7, TF, lX, fO, yS, lY, yT, ae int32
	var lZ, yU, yV, yW, yX, yY, yZ, y0, y1, y2, TG, y3, TH, y4, TI, TJ int32
	var l5, TK, y5, y6, y7, l6, TL, y8, TM, TN, TO, TP, TQ, TR, TS, TT int32
	var fP, l7, y9, TU, TV, fQ, l8, za, TW, TX, fR, l9, zb, TY, TZ, fS int32
	var ma, zc, T1, T2, fT, mb, zd, T3, T4, fU, mc, ze, T5, T6, fV, md int32
	var zf, T7, T8, fW, me, zg, T9, Ua, Ub, bs, Uc, Ud, zh, fX, zi, Ue int32
	var Uf, zj, zk, zl, zm, zn, zo, zp, fY, Ug, Uh, fZ, mf, zq, Ui, Uj int32
	var zr, mg, zs, zt, zu, zv, f0, Uk, Ul, zw, Um, zx, zy, mh, aX, cm int32
	var f1, Un, Uo, Up, ax, zz, f2, zA, Uq, zB, zC, mi, Ur, zD, zE, mj int32
	var Us, zF, mk, Ut, zG, zH, ml, Uu, zI, zJ, mm, Uv, zK, mn, Uw, zL int32
	var zM, zN, mo, Ux, zO, aY, aZ, Uy, Uz, c8, UA, mp, f3, zP, mq, zQ int32
	var af, mr, zR, zS, zT, zU, zV, zW, zX, zY, zZ, UB, z0, cn, z1, ms int32
	var UC, UD, z2, UE, UF, UG, mt, f4, z3, UH, UI, UJ, z4, n, e, s int32
	var u, a0, a1, v, a2, bS, ay, ag, a3, a4, S, a5, z5, UK, UL, UM int32
	var z6, UN, c9, z7, f5, mu, f6, UO, UP, z8, z9, Aa, Ab, Ac, Ad, co int32
	var Ae, cp, UQ, mv, Af, da, mw, db, UR, US, Ag, UT, f7, Ah, mx, my int32
	var Ai, UU, Aj, Ak, dc, Al, f8, mz, UV, UW, UX, Am, UY, UZ, An, U0 int32
	var U1, U2, U3, U4, Ao, U5, U6, U7, U8, Ap, U9, Va, Vb, Vc, Vd, Ve int32
	var Vf, Vg, Aq, Vh, Ar, bt, mA, dd, Vi, Vj, Vk, mB, mC, mD, Vl, As int32
	var At, Au, Av, mE, mF, Aw, mG, f9, Vm, Ax, ga, Vn, Vo, Vp, Vq, de int32
	var Ay, Az, Vr, gb, Vs, AA, Vt, Vu, Vv, mH, mI, Vw, Vx, Vy, Vz, AB int32
	var VA, mJ, VB, VC, VD, VE, mK, VF, VG, VH, VI, VJ, VK, AC, AD, AE int32
	var df, AF, AG, mL, t, VL, VM, gc, VN, AH, dg, VO, AI, dh, AJ, VP int32
	var AK, AL, VQ, AM, AN, AO, cq, VR, VS, VT, T, bu, AP, VU, VV, VW int32
	var VX, AQ, AR, gd, mM, VY, AS, VZ, V0, V1, ge, AT, AU, az, V2, V3 int32
	var AV, V4, mN, V5, di, AW, AX, cr, AY, V6, gf, gg, V7, V8, V9, mO int32
	var mP, AZ, A0, A1, mQ, A2, Wa, A3, A4, gh, Wb, A5, mR, Wc, Wd, mS int32
	var We, Wf, Wg, Wh, Wi, Wj, A6, dj, Wk, Wl, Wm, Wn, Wo, Wp, Wq, Wr int32
	var Ws, Wt, A7, Wu, Wv, Ww, Wx, Wy, Wz, mT, WA, WB, WC, A8, A9, Ba int32
	var WD, Bb, mU, mV, mW, Bc, WE, Bd, mX, WF, Be, Bf, WG, WH, gi, WI int32
	var WJ, WK, WL, WM, WN, Bg, WO, WP, WQ, Bh, a6, WR, gj, WS, ah, Bi int32
	var Bj, WT, WU, Bk, Bl, mY, WV, Bm, WW, mZ, dk, WX, m0, WY, Bn, WZ int32
	var W0, W1, W2, m1, W3, W4, W5, bv, W6, Bo, gk, W7, Bp, W8, m2, m3 int32
	var W9, Bq, aA, cs, Xa, m4, ct, Br, Bs, Xb, gl, gm, gn, Xc, Xd, Xe int32
	var m5, m6, Bt, Bu, m7, Bv, Bw, Xf, Bx, By, Bz, gp, Xg, Xh, m8, BA int32
	var m9, bT, bU, a7, gq, bV, Xi, na, Xj, gr, Xk, Xl, Xm, Xn, Xo, Xp int32
	var Xq, Xr, Xs, nb, Xt, Xu, BB, Xv, Xw, Xx, Xy, Xz, nc, XA, XB, BC int32
	var BD, BE, BF, XC, XD, BG, XE, XF, XG, XH, XI, XJ, XK, XL, XM, XN int32
	var BH, XO, XP, BI, XQ, XR, XS, XT, XU, XV, XW, XX, XY, BJ, XZ, X0 int32
	var X1, X2, X3, X4, X5, BK, X6, X7, X8, X9, Ya, Yb, Yc, nd, Yd, Ye int32
	var BL, BM, gs, Yf, Yg, Yh, Yi, Yj, BN, Yk, Yl, gt, Ym, Yn, Yo, Yp int32
	var Yq, BO, Yr, BP, Ys, dl, Yt, Yu, BQ, BR, BS, ne, BT, nf, BU, ng int32
	var Yv, Yw, BV, Yx, Yy, Yz, nh, YA, YB, YC, YD, YE, YF, YG, YH, YI int32
	var BW, BX, ni, w, nj, gu, BY, bW, BZ, YJ, B0, a8, YK, nk, YL, YM int32
	var YN, YO, gv, YP, a9, B1, nl, YQ, YR, YS, YT, dm, gw, YU, YV, YW int32
	var YX, dn, B2, YY, YZ, Y0, Y1, nm, B3, Y2, Y3, Y4, Y5, B4, Y6, Y7 int32
	var Y8, Y9, nn, Za, B5, Zb, Zc, Zd, no, Ze, Zf, np, Zg, B6, Zh, Zi int32
	var Zj, gx, B7, do, Zk, Zl, Zm, B8, Zn, B9, Zo, Zp, Zq, nq, nr, Zr int32
	var Zs, Zt, Zu, Ca, Zv, ns, Zw, Cb, Zx, Zy, Zz, nt, gy, ZA, Cc, ZB int32
	var ZC, ZD, nu, nv, ZE, ZF, ZG, ZH, Cd, ZI, nw, ZJ, Ce, ZK, ZL, ZM int32
	var nx, ZN, gz, ZO, Cf, ZP, ZQ, ZR, ny, cu, ZS, ZT, ZU, ZV, Cg, ZW int32
	var nz, ZX, Ch, ZY, ZZ, Z0, nA, Ci, Z1, Z2, gA, Z3, Z4, Z5, Z6, Z7 int32
	var Z8, Z9, aaa, aab, aac, aad, aae, Cj, aaf, aag, aah, aai, aaj, aak, aal, Ck int32
	var aam, aan, nB, dp, nC, gB, aao, aap, aaq, Cl, dq, nD, aar, aas, aat, aau int32
	var dr, Cm, nE, aav, aaw, aax, aay, gC, ds, Cn, aaz, aaA, aaB, aaC, aaD, Co int32
	var aaE, aaF, aaG, aaH, aaI, aaJ, aaK, Cp, aaL, aaM, aaN, cv, aaO, Cq, nF, nG int32
	var aaP, Cr, aaQ, aaR, Cs, nH, aaS, aaT, aaU, aaV, dt, Ct, Cu, aaW, aaX, aaY int32
	var aaZ, aa0, aa1, aa2, aa3, Cv, aa4, aa5, aa6, aa7, aa8, aa9, aba, abb, abc, abd int32
	var Cw, Cx, Cy, nI, gD, abe, abf, abg, abh, abi, Cz, CA, CB, abj, abk, abl int32
	var abm, abn, abo, abp, CC, CD, nJ, nK, abq, abr, CE, CF, nL, aB, abs, abt int32
	var abu, abv, nM, nN, CG, CH, nO, CI, CJ, CK, nP, CL, abw, abx, CM, CN int32
	var CO, CP, CQ, CR, gE, aby, abz, nQ, nR, nS, CS, abA, abB, abC, CT, CU int32
	var abD, CV, abE, abF, CW, CX, nT, abG, abH, abI, abJ, abK, abL, abM, abN, abO int32
	var abP, abQ, abR, abS, CY, abT, CZ, bX, bw, bx, ba, by, bY, bZ, bz, b0 int32
	var b1, b2, b3, b4, b5, C0, abU, cw, gF, nU, nV, nW, cx, abV, C1, abW int32
	var abX, abY, abZ, ab0, C2, C3, ab1, du, ab2, ab3, ab4, ab5, nX, b6, ab6, ab7 int32
	var gG, nY, C4, C5, C6, ab8, C7, gH, C8, ab9, aca, C9, Da, acb, Db, dv int32
	var acc, nZ, dw, acd, ace, Dc, acf, n0, acg, dx, ach, aci, Dd, acj, ack, gI int32
	var b7, acl, acm, De, n1, Df, gJ, Dg, acn, aco, acp, acq, z, dy, acr, acs int32
	var Dh, Di, Dj, n2, Dk, act, bA, n3, acu, acv, acw, acx, acy, Dl, acz, acA int32
	var acB, acC, Dm, gK, gL, acD, dz, Dn, acE, acF, acG, acH, acI, n4, acJ, acK int32
	var acL, acM, acN, Do, Dp, n5, acO, Dq, acP, Dr, ai, dA, acQ, n6, Ds, acR int32
	var acS, Dt, dB, Du, Dv, acT, acU, n7, Dw, n8, n9, oa, Dx, acV, ob, acW int32
	var oc, acX, acY, acZ, ac0, dC, Dy, Dz, DA, od, oe, DB, ac1, ac2, ac3, DC int32
	var DD, ac4, ac5, ac6, ac7, ac8, ac9, ada, adb, adc, add, DE, ade, adf, adg, adh int32
	var of, adi, adj, adk, adl, gM, DF, DG, gN, adm, adn, ado, adp, adq, aj, adr int32
	var ads, adt, adu, adv, adw, adx, ady, adz, adA, adB, adC, adD, adE, adF, adG, adH int32
	var DH, adI, adJ, adK, adL, adM, adN, DI, dD, adO, DJ, DK, adP, og, DL, DM int32
	var adQ, DN, adR, oh, bB, adS, gO, oi, adT, adU, DO, adV, DP, adW, DQ, adX int32
	var adY, DR, adZ, DS, ad0, ad1, ad2, DT, ad3, DU, oj, ad4, ad5, DV, DW, ok int32
	var ad6, ad7, ad8, DX, ad9, gP, DY, ol, DZ, om, bC, aea, on, D0, aeb, aec int32
	var D1, D2, aed, aee, D3, aef, aeg, D4, D5, D6, D7, oo, D8, aeh, bb, D9 int32
	var bD, aei, op, Ea, aej, aek, Eb, Ec, ael, aem, aen, aeo, Ed, Ee, Ef, oq int32
	var or, aep, aeq, aer, Eg, Eh, os, Ei, ot, aes, Ej, Ek, aet, El, aeu, ou int32
	var aev, aew, aex, ov, aey, aez, ow, Em, ox, En, aeA, Eo, oy, Ep, aeB, Eq int32
	var aeC, Er, oz, cy, aeD, aeE, aeF, aeG, Es, aeH, aeI, Et, Eu, Ev, aeJ, dE int32
	var Ew, Ex, gQ, aeK, oA, oB, oC, Ey, aeL, aeM, Ez, gR, oD, EA, aeN, aeO int32
	var EB, EC, oE, ED, EE, EF, oF, EG, aeP, aeQ, EH, EI, EJ, EK, EL, EM int32
	var EN, gS, aeR, aeS, oG, oH, oI, EO, aeT, aeU, EP, EQ, oJ, ER, ES, oK int32
	var oL, aeV, aeW, ET, gT, aeX, EU, bE, EV, aeY, oM, EW, EX, aeZ, EY, ae0 int32
	var EZ, E0, E1, ae1, ae2, oN, dF, oO, oP, ae3, oQ, ae4, ae5, E2, ae6, ae7 int32
	var ae8, ae9, afa, afb, afc, afd, afe, aff, E3, afg, afh, afi, E4, afj, gU, E5 int32
	var oR, E6, afk, oS, bF, E7, gV, gW, oT, oU, afl, gX, E8, afm, E9, oV int32
	var oW, oX, oY, oZ, afn, afo, Fa, Fb, i, h, j, k, p, l, q, o int32
	var afp, afq, afr, afs, aft, afu, afv, Fc, Fd, Fe, o0, afw, afx, afy, afz, afA int32
	var afB, afC, afD, afE, afF, bG, B, A, afG, afH, afI, afJ, afK, afL, afM, afN int32
	var afO, afP, afQ, afR, afS, afT, afU, afV, afW, C, Ff, Fg, Fh, Fi, Fj, Fk int32
	var Fl, Fm, Fn, Fo, Fp int32
	var dG, gY, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, D, FA, afX, dH int64
	var gZ, FB, FC, FD, FE, FF, FG, FH, FI, FJ, FK, E, FL, FM, FN, FO int64
	var FP, o1, FQ, FR, FS, FT, FU, FV, FW, o2, FX, dI, g0, FY, FZ, F0 int64
	var F1, F2, F3, F4, F5, F6, F7, F, F8, dJ, g1, F9, Ga, Gb, Gc, Gd int64
	var Ge, Gf, Gg, Gh, Gi, G, Gj, afY, dK, g2, Gk, Gl, Gm, Gn, Go, Gp int64
	var Gq, Gr, Gs, Gt, H, Gu, Gv, Gw, Gx, Gy, dL, g3, Gz, GA, GB, GC int64
	var GD, GE, GF, GG, GH, GI, I, GJ, afZ, af0, af1, GK, af2, af3, af4, af5 int64
	var af6, af7, af8, af9, GL, cz, GM, aga, GN, agb, agc, agd, GO, GP, GQ, GR int64
	var GS, age, GT, GU, GV, GW, agf, agg, GX, GY, GZ, G1, cA, agh, o3, G2 int64
	var agi, G3, G4, G5, G6, G7, dM, g4, G8, G9, g5, agj, agk, Ha, dN, g6 int64
	var Hb, Hc, Hd, He, Hf, Hg, Hh, Hi, Hj, Hk, J, Hl, dO, g7, Hm, Hn int64
	var Ho, Hp, Hq, Hr, Hs, Ht, Hu, Hv, K, Hw, dP, g8, Hx, Hy, Hz, HA int64
	var HB, HC, HD, HE, HF, HG, L, HH, agl, dQ, g9, HI, HJ, HK, HL, HM int64
	var HN, HO, HP, HQ, HR, N, HS, dR, ha, HT, HU, HV, HW, HX, HY, HZ int64
	var H0, H1, H2, O, H3, o4, agm, agn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ib, IV, I3, I5, Jk, JJ, Kd, KG, KQ, KS, LJ, LL, LV, MU, MX, MZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = M1, NU, OQ, Pb, Pr, PO, PR, P4, P6, Rx, R2, R5, Sd, Sf, Sh, Sj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = SZ, Tb, Td, Th, UH, UW, UY, U7, U9, Vb, VC, VF, VS, VU, VW, VZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = V2, We, Wr, Ww, Wy, W1, Xo, Xx, XC, XO, XX, X2, X4, Yd, Yk, YD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = YF, YM, YR, Y8, Zb, Ze, Zh, Zx, ZK, ZY, Z9, aaf, aas, aaw, aaE, aaT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aa5, abk, abE, abI, abO, ab3, acc, acd, ach, acL, acR, acY, ac4, ac7, ada, ade
	_, _, _, _, _, _, _, _, _, _, _ = adj, adC, adE, adI, afe, afg, afA, afC, afR, afT, af0
	U = 0
	H4 = m.G0
	c = H4 - 544
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o5 == U {
		goto cV
	}
	f = o5
cW:
	hb = *(*int32)(unsafe.Add(a, uint32(f)+108))
	Ia = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if Ia <= hb {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = hb + 1
	Id = *(*int32)(unsafe.Add(a, uint32(f)+104))
	hc = Id + hb*20
	*(*int32)(unsafe.Add(a, uint32(hc)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(hc)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(hc))) = 4294967464
cY:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	hd = *(*int32)(unsafe.Add(a, uint32(l0)))
	Ie = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Ie != 0 {
		goto cZ
	}
	Ij = int32(*(*uint8)(unsafe.Add(a, uint32(hd)+180)))
	cB = l1
	r = Ij
c0:
	Ik = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r == 1 {
		goto c1
	}
	if cB == 0 {
		C = c
		goto d
	}
c2:
	o9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if o9 == 0 {
		C = c
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	g = Fn19943(m, d, base.I64_extend_i32_u(dS)+1)
	a = m.M
	In = m.ExcPending
	if In != 0 {
		goto a
	}
	if g == 0 {
		C = c
		goto d
	}
	if dS != 0 {
		goto c3
	}
c4:
	pa = 0
	*(*uint8)(unsafe.Add(a, uint32(dS+g))) = uint8(pa)
	he = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Io = int32(*(*int8)(unsafe.Add(a, uint32(he)+uint32(_consts[264]))))
	if Io < pa {
		goto c5
	}
c6:
	if l4 != 0 {
		goto c7
	}
	if l3 == 0 {
		b = U
		goto aa
	}
	pg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if pg == 0 {
		b = U
		goto aa
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = Fn19943(m, d, base.I64_extend_i32_u(dW)+1)
	a = m.M
	It = m.ExcPending
	if It != 0 {
		goto a
	}
	if bc == 0 {
		b = U
		goto aa
	}
	if dW != 0 {
		goto c8
	}
c9:
	ph = 0
	*(*uint8)(unsafe.Add(a, uint32(bc+dW))) = uint8(ph)
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	Iu = int32(*(*int8)(unsafe.Add(a, uint32(hf)+uint32(_consts[264]))))
	if Iu < ph {
		goto da
	}
db:
	b = bc
aa:
	y = Ik + r<<4
	Ix = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Ix != 0 {
		goto dc
	}
	x = 0
dd:
	hg = *(*int32)(unsafe.Add(a, uint32(l0)))
	pn = *(*int32)(unsafe.Add(a, uint32(hg)+364))
	if pn == 0 {
		goto ab
	}
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+181)))
	if Iz != 0 {
		goto ab
	}
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if IA != 0 {
		goto ab
	}
	IB = *(*int32)(unsafe.Add(a, uint32(hg)+368))
	IC = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	hh = m.T0[pn].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, IB, 19, g, b, x, IC)
	a = m.M
	ID = m.ExcPending
	if ID != 0 {
		goto a
	}
	if hh == 1 {
		goto de
	}
	if hh&-3 == 0 {
		goto df
	}
	po = 1
	pp = 8652067
dg:
	Fn19984(m, l0, pp, 0)
	a = m.M
	IE = m.ExcPending
	if IE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = po
	i = c
	h = d
	j = b
	k = g
b:
	if h == 0 {
		Fc = i
		Fd = h
		Fe = j
		o0 = k
		goto aX
	}
	p = i
	l = h
	q = j
	o = k
c:
	afp = *(*int32)(unsafe.Add(a, uint32(l)+356))
	if uint32(afp) <= uint32(o) {
		goto aY
	}
	afq = *(*int32)(unsafe.Add(a, uint32(l)+348))
	if uint32(afq) <= uint32(o) {
		goto dh
	}
	afs = *(*int32)(unsafe.Add(a, uint32(l)+352))
	if uint32(o) < uint32(afs) {
		goto aY
	}
	aft = *(*int32)(unsafe.Add(a, uint32(l)+336))
	*(*int32)(unsafe.Add(a, uint32(o))) = aft
	*(*int32)(unsafe.Add(a, uint32(l)+336)) = o
	bG = p
	B = l
	A = q
aw:
	if A == 0 {
		C = bG
		goto d
	}
	if B == 0 {
		goto aZ
	}
	afG = *(*int32)(unsafe.Add(a, uint32(B)+356))
	if uint32(afG) <= uint32(A) {
		goto a0
	}
	afH = *(*int32)(unsafe.Add(a, uint32(B)+348))
	if uint32(afH) <= uint32(A) {
		goto di
	}
	afJ = *(*int32)(unsafe.Add(a, uint32(B)+352))
	if uint32(A) < uint32(afJ) {
		goto a0
	}
	afK = *(*int32)(unsafe.Add(a, uint32(B)+336))
	*(*int32)(unsafe.Add(a, uint32(A))) = afK
	*(*int32)(unsafe.Add(a, uint32(B)+336)) = A
	C = bG
d:
	m.G0 = C + 544
	return
cV:
	H5 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if H5 != 0 {
		goto a1
	}
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if H6&8 != 0 {
		goto a1
	}
	H7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	H8 = H7 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(H8)
a1:
	o6 = Fn20115(m, l0)
	a = m.M
	H9 = m.ExcPending
	if H9 != 0 {
		goto a
	}
	if o6 == 0 {
		C = c
		goto d
	}
	f = o6
	goto cW
a:
	return
cX:
	o7 = 1
	Ib = Fn20127(m, f, 168, o7, o7, 0)
	a = m.M
	Ic = m.ExcPending
	if Ic != 0 {
		goto a
	}
	goto cY
cZ:
	If = int32(*(*uint8)(unsafe.Add(a, uint32(hd)+181)))
	if If != 0 {
		goto dj
	}
	o8 = Fn20547(m, hd, l1)
	a = m.M
	Ih = m.ExcPending
	if Ih != 0 {
		goto a
	}
	if 0 <= o8 {
		cB = l2
		r = o8
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = l1
	Fn19984(m, l0, 9031428, c+496)
	a = m.M
	Ii = m.ExcPending
	if Ii != 0 {
		goto a
	}
	C = c
	goto d
dj:
	Fn19984(m, l0, 8802038, 0)
	a = m.M
	Ig = m.ExcPending
	if Ig != 0 {
		goto a
	}
	C = c
	goto d
c1:
	Il = Fn20002(m, l0)
	a = m.M
	Im = m.ExcPending
	if Im != 0 {
		goto a
	}
	if cB == 0 {
		C = c
		goto d
	}
	if Il == 0 {
		goto c2
	}
	C = c
	goto d
c3:
	base.MemoryCopy(m, g, o9, dS)
	goto c4
c5:
	if he == 91 {
		goto dk
	}
	dT = he
dl:
	dU = g
	dV = 1
dm:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(dV+g))))
	if dT == pb {
		goto dn
	}
	pd = dV
	pe = pb
do:
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(pe)
	pf = 1
	dU = dU + pf
	dV = pd + pf
	goto dm
dk:
	dT = 93
	goto dl
dp:
	Iq = 0
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(Iq)
	goto c6
dn:
	pc = dV + 1
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(g+pc))))
	if dT != Ip {
		goto dp
	}
	pd = pc
	pe = dT
	goto do
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = l3
	Ir = Fn20114(m, d, 9031390, c+480)
	a = m.M
	Is = m.ExcPending
	if Is != 0 {
		goto a
	}
	b = Ir
	goto aa
c8:
	base.MemoryCopy(m, bc, pg, dW)
	goto c9
da:
	if hf == 91 {
		goto dq
	}
	dX = hf
dr:
	dY = bc
	dZ = 1
ds:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(bc+dZ))))
	if dX == pi {
		goto dt
	}
	pk = dZ
	pl = pi
du:
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(pl)
	pm = 1
	dY = dY + pm
	dZ = pk + pm
	goto ds
dq:
	dX = 93
	goto dr
dv:
	Iw = 0
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(Iw)
	goto db
dt:
	pj = dZ + 1
	Iv = int32(*(*uint8)(unsafe.Add(a, uint32(bc+pj))))
	if dX != Iv {
		goto dv
	}
	pk = pj
	pl = dX
	goto du
dc:
	Iy = *(*int32)(unsafe.Add(a, uint32(y)))
	x = Iy
	goto dd
aX:
	afw = *(*int32)(unsafe.Add(a, _consts[199]))
	if afw != 0 {
		goto dw
	}
dx:
	afE = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[afE].(func(*base.Module, int32))(m, o0)
	a = m.M
	afF = m.ExcPending
	if afF != 0 {
		goto a
	}
	bG = Fc
	B = Fd
	A = Fe
	goto aw
ab:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = d0
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = d0
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = d0
	if x == d0 {
		goto dy
	}
	pq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if pq <= 0 {
		hp = 1
		goto ax
	}
	hi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	pr = pq - 1
	b8 = pr
	hj = hi + pr<<4
dz:
	ps = *(*int32)(unsafe.Add(a, uint32(hj)))
	if ps == 0 {
		goto a2
	}
	hk = x
	hl = ps
dA:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(hk))))
	if hm == pt {
		goto dB
	}
	IG = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+uint32(_consts[212]))))
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(pt)+uint32(_consts[212]))))
	if IG != IH {
		goto a2
	}
dC:
	pu = 1
	hk = hk + pu
	hl = hl + pu
	goto dA
df:
	if hh != 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	goto ab
de:
	po = 23
	pp = 8894810
	goto dg
dD:
	hr = 65
	hs = 0
dE:
	d3 = int32(uint32(hr+hs) >> 1)
	ak = d3 << 4
	pF = ak + 23769280
	Jd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[265])))
	d4 = 0
dF:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(d4+g))))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(d4+Jd))))
	if ht == pG {
		goto dG
	}
	Ji = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+uint32(_consts[212]))))
	Jj = int32(*(*uint8)(unsafe.Add(a, uint32(pG)+uint32(_consts[212]))))
	d5 = Ji - Jj
	if d5 != 0 {
		goto dH
	}
dI:
	d4 = d4 + 1
	goto dF
dJ:
	pE = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if pE != 0 {
		goto dK
	}
dL:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d2
	Jc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Jc + 1
	p = c
	l = d
	q = b
	o = g
	goto c
dM:
	Fn20673(m, f, 1)
	a = m.M
	IQ = m.ExcPending
	if IQ != 0 {
		goto a
	}
	IR = *(*int32)(unsafe.Add(a, uint32(f)))
	IS = int32(*(*uint8)(unsafe.Add(a, uint32(IR)+87)))
	if IS == 0 {
		goto dN
	}
dO:
	IX = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Fn20674(m, f, IX)
	a = m.M
	IY = m.ExcPending
	if IY != 0 {
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if hq == 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	IZ = *(*int32)(unsafe.Add(a, _consts[199]))
	if IZ != 0 {
		goto dP
	}
dQ:
	I7 = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[I7].(func(*base.Module, int32))(m, hq)
	a = m.M
	I8 = m.ExcPending
	if I8 != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
ay:
	switch d2 {
	case 0:
		goto dM
	default:
		goto dJ
	case 12:
		goto dD
	}
ax:
	d2 = hp
	goto ay
a3:
	ho = *(*int32)(unsafe.Add(a, uint32(pz+py<<4)+4))
	if ho == 0 {
		d2 = 1
		goto ay
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	IK = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(pA)+4)) = IK
	IL = *(*int32)(unsafe.Add(a, uint32(pA)))
	pB = *(*int32)(unsafe.Add(a, uint32(IL)+64))
	IM = *(*int32)(unsafe.Add(a, uint32(d)+456))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	if pC != 0 {
		goto dR
	}
	pD = 12
dS:
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = IM
	hp = pD
	goto ax
a4:
	py = 0
	pz = px
	goto a3
dy:
	IF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	px = IF
	goto a4
dT:
	hp = pw
	goto ax
a2:
	if b8 != 0 {
		goto a5
	}
	d1 = 0
dU:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[266]))))
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(x+d1))))
	if hn == pv {
		goto dV
	}
	II = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+uint32(_consts[212]))))
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(pv)+uint32(_consts[212]))))
	if II != IJ {
		goto a5
	}
dW:
	d1 = d1 + 1
	goto dU
dB:
	if hm != 0 {
		goto dC
	}
	if 0 <= b8 {
		py = b8
		pz = hi
		goto a3
	}
	d2 = 1
	goto ay
a5:
	pw = 1
	if 0 < b8 {
		b8 = b8 - pw
		hj = hj - 16
		goto dz
	}
	goto dT
dV:
	if hn == 0 {
		px = hi
		goto a4
	}
	goto dW
dR:
	IN = *(*int32)(unsafe.Add(a, uint32(pC)+40))
	IO = m.T0[IN].(func(*base.Module, int32, int32, int32) int32)(m, pB, 14, c+528)
	a = m.M
	IP = m.ExcPending
	if IP != 0 {
		goto a
	}
	pD = IO
	goto dS
dN:
	IT = *(*int32)(unsafe.Add(a, uint32(f)+116))
	IU = *(*int32)(unsafe.Add(a, uint32(c)+528))
	IV = Fn20063(m, IT, IU, -1, -1)
	a = m.M
	IW = m.ExcPending
	if IW != 0 {
		goto a
	}
	goto dO
dP:
	I0 = *(*int32)(unsafe.Add(a, _consts[218]))
	I1 = m.T0[I0].(func(*base.Module, int32) int32)(m, hq)
	a = m.M
	I2 = m.ExcPending
	if I2 != 0 {
		goto a
	}
	I3 = 25704416
	I4 = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = I4 - I1
	I5 = 25704452
	I6 = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = I6 - 1
	goto dQ
dK:
	*(*int32)(unsafe.Add(a, uint32(c))) = pE
	Fn19984(m, l0, 8580673, c)
	a = m.M
	I9 = m.ExcPending
	if I9 != 0 {
		goto a
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Fn19931(m, Ja)
	a = m.M
	Jb = m.ExcPending
	if Jb != 0 {
		goto a
	}
	goto dL
H:
	afg = Fn20552(m, f, 168)
	a = m.M
	afh = m.ExcPending
	if afh != 0 {
		goto a
	}
	afi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if afi == 0 {
		goto a6
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if E4 <= 0 {
		goto a6
	}
	afj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gU = afj + 4
	E5 = E4 + 1
dX:
	oR = *(*int32)(unsafe.Add(a, uint32(gU)))
	if oR != 0 {
		goto dY
	}
dZ:
	Fa = 1
	Fb = E5 - Fa
	if uint32(Fa) < uint32(Fb) {
		gU = gU + 16
		E5 = Fb
		goto dX
	}
a6:
	i = c
	h = d
	j = b
	k = g
	goto b
d0:
	if b == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	Eu = 0
	Ev = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Eu < Ev {
		goto d1
	}
d2:
	oK = 0
d3:
	if oK != 0 {
		bE = oK
		goto a7
	}
	oL = Fn20112(m, l0, 2, b, x)
	a = m.M
	aeV = m.ExcPending
	if aeV != 0 {
		goto a
	}
	if oL == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	aeW = int32(*(*uint8)(unsafe.Add(a, uint32(oL)+28)))
	if aeW&128 == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	ET = *(*int32)(unsafe.Add(a, uint32(oL)+8))
	if ET == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	gT = ET
d4:
	aeX = int32(*(*uint16)(unsafe.Add(a, uint32(gT)+55)))
	if aeX&3 == 2 {
		bE = gT
		goto a7
	}
	EU = *(*int32)(unsafe.Add(a, uint32(gT)+20))
	if EU != 0 {
		gT = EU
		goto d4
	}
	i = c
	h = d
	j = b
	k = g
	goto b
d5:
	if b == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	ox = Fn20122(m, d, b, x)
	a = m.M
	if ox == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	En = *(*int32)(unsafe.Add(a, uint32(ox)+60))
	if En == 0 {
		goto d6
	}
	aeA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Eo = -1
	oy = aeA + 12
d7:
	Ep = Eo + 1
	aeB = *(*int32)(unsafe.Add(a, uint32(oy)))
	if aeB != En {
		Eo = Ep
		oy = oy + 16
		goto d7
	}
	Eq = Ep
d8:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 5
	Fn20549(m, l0, Eq)
	a = m.M
	aeC = m.ExcPending
	if aeC != 0 {
		goto a
	}
	Er = *(*int32)(unsafe.Add(a, uint32(ox)+8))
	if Er == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	oz = 0
	cy = Er
d9:
	aeD = int32(*(*uint16)(unsafe.Add(a, uint32(cy)+55)))
	aeE = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+54)))
	aeF = *(*int32)(unsafe.Add(a, uint32(cy)))
	aeG = *(*int32)(unsafe.Add(a, uint32(cy)+36))
	Es = 0
	*(*int32)(unsafe.Add(a, uint32(c+160))) = base.B2i32(aeG != Es)
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aeF
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = base.B2i32(aeE != Es)
	aeH = *(*int32)(unsafe.Add(a, uint32(aeD&3<<2)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aeH
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = oz
	Fn20679(m, f, 1, 8727356, c+144)
	a = m.M
	aeI = m.ExcPending
	if aeI != 0 {
		goto a
	}
	Et = *(*int32)(unsafe.Add(a, uint32(cy)+20))
	if Et != 0 {
		oz = oz + 1
		cy = Et
		goto d9
	}
	i = c
	h = d
	j = b
	k = g
	goto b
ea:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3
	Eh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Eh <= 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	os = 0
	Ei = Eh
	ot = 4
eb:
	aes = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Ej = aes + ot
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)))
	if Ek != 0 {
		goto ec
	}
	ow = Ei
ed:
	Em = os + 1
	if Em < ow {
		os = Em
		Ei = ow
		ot = ot + 16
		goto eb
	}
	p = c
	l = d
	q = b
	o = g
	goto c
ee:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	Ef = *(*int32)(unsafe.Add(a, uint32(d)+440))
	if Ef == 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	oq = 0
	or = Ef
ef:
	aep = *(*int32)(unsafe.Add(a, uint32(or)+8))
	aeq = *(*int32)(unsafe.Add(a, uint32(aep)))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aeq
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = oq
	Fn20679(m, f, 1, 8535093, c+192)
	a = m.M
	aer = m.ExcPending
	if aer != 0 {
		goto a
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(or)))
	if Eg != 0 {
		oq = oq + 1
		or = Eg
		goto ef
	}
	p = c
	l = d
	q = b
	o = g
	goto c
eg:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 6
	ad9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gP = int32(uint32(ad9)>>5) & 1
	if gP != 0 {
		goto eh
	}
	DY = 3934208
ei:
	ol = 0
ej:
	DZ = *(*int32)(unsafe.Add(a, uint32(ol<<2)+uint32(_consts[183])))
	if DZ != 0 {
		goto ek
	}
el:
	D6 = ol + 1
	if D6 != 23 {
		ol = D6
		goto ej
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(d)+424))
	if D7 == 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	oo = D7
em:
	D8 = *(*int32)(unsafe.Add(a, uint32(oo)+8))
	aeh = m.G0
	bb = aeh - 32
	m.G0 = bb
	if D8 != 0 {
		goto en
	}
eo:
	m.G0 = bb + 32
	Ee = *(*int32)(unsafe.Add(a, uint32(oo)))
	if Ee != 0 {
		oo = Ee
		goto em
	}
	p = c
	l = d
	q = b
	o = g
	goto c
ep:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	DW = *(*int32)(unsafe.Add(a, uint32(d)+396))
	if DW == 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	ok = DW
eq:
	ad6 = *(*int32)(unsafe.Add(a, uint32(ok)+8))
	ad7 = *(*int32)(unsafe.Add(a, uint32(ad6)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ad7
	Fn20679(m, f, 1, 8580701, c+240)
	a = m.M
	ad8 = m.ExcPending
	if ad8 != 0 {
		goto a
	}
	DX = *(*int32)(unsafe.Add(a, uint32(ok)))
	if DX != 0 {
		ok = DX
		goto eq
	}
	p = c
	l = d
	q = b
	o = g
	goto c
er:
	oj = -1056
es:
	ad4 = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = ad4
	Fn20679(m, f, 1, 8580701, c+256)
	a = m.M
	ad5 = m.ExcPending
	if ad5 != 0 {
		goto a
	}
	DV = oj + 16
	if DV != 0 {
		oj = DV
		goto es
	}
	i = c
	h = d
	j = b
	k = g
	goto b
et:
	if b == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	dD = Fn20122(m, d, b, x)
	a = m.M
	if dD == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	adO = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+43)))
	if adO != 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	DJ = *(*int32)(unsafe.Add(a, uint32(dD)+48))
	if DJ == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	DK = *(*int32)(unsafe.Add(a, uint32(dD)+60))
	if DK == 0 {
		goto eu
	}
	adP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	og = adP + 12
	DL = -1
ev:
	DM = DL + 1
	adQ = *(*int32)(unsafe.Add(a, uint32(og)))
	if DK != adQ {
		og = og + 16
		DL = DM
		goto ev
	}
	DN = DM
ew:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8
	Fn20549(m, l0, DN)
	a = m.M
	adR = m.ExcPending
	if adR != 0 {
		goto a
	}
	oh = 0
	bB = DJ
ex:
	adS = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if 0 < adS {
		goto ey
	}
ez:
	DU = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if DU != 0 {
		oh = oh + 1
		bB = DU
		goto ex
	}
	i = c
	h = d
	j = b
	k = g
	goto b
eA:
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b7 = gI + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b7
	acl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	acm = *(*int32)(unsafe.Add(a, uint32(acl+r<<4)+12))
	De = *(*int32)(unsafe.Add(a, uint32(acm)+16))
	if De == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	n1 = gI + 1
	Df = x
	gJ = De
a8:
	if b != 0 {
		goto eB
	}
	acp = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	acq = *(*int32)(unsafe.Add(a, uint32(gJ)))
	z = acp
	dy = acq
eC:
	if z == 0 {
		goto a9
	}
	acr = int32(*(*uint8)(unsafe.Add(a, uint32(z)+43)))
	if acr != 0 {
		goto a9
	}
	acs = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if acs != 0 {
		goto eD
	}
a9:
	if dy == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	gJ = dy
	goto a8
eE:
	if b == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	C3 = 0
	ab1 = m.G0
	du = ab1 - 16
	m.G0 = du
	ab2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 246 <= uint32((ab2-58)&255) {
		goto eF
	}
	ab5 = Fn28022(m, b)
	a = m.M
	nX = ab5 & 1073741823
	b6 = C3
eG:
	ab6 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[269]))))
	if nX != ab6 {
		goto az
	}
	if nX != 0 {
		goto eH
	}
eI:
	if uint32(b6) <= 5 {
		goto ba
	}
az:
	Db = b6 + 1
	if Db != 8 {
		b6 = Db
		goto eG
	}
	dv = C3
bb:
	m.G0 = du + 16
	acc = base.B2i32(dv&255 != 0)
	if dv&255 != 0 {
		goto eJ
	}
	nZ = 23764532
eK:
	dw = 0
	acd = Fn20163(m, d, 8842645, 2, 1, nZ, 14155, dw, dw, dw, dw, dw)
	a = m.M
	ace = m.ExcPending
	if ace != 0 {
		goto a
	}
	Dc = Fn20165(m, d, 8842645, 2, 1, 0)
	a = m.M
	acf = m.ExcPending
	if acf != 0 {
		goto a
	}
	if dv&255 != 0 {
		goto eL
	}
	n0 = 4
eM:
	acg = *(*int32)(unsafe.Add(a, uint32(Dc)+4))
	*(*int32)(unsafe.Add(a, uint32(Dc)+4)) = n0 | acg&-2097157
	dx = 0
	ach = Fn20163(m, d, 8842645, 3, 1, nZ, 14155, dx, dx, dx, dx, dx)
	a = m.M
	aci = m.ExcPending
	if aci != 0 {
		goto a
	}
	Dd = Fn20165(m, d, 8842645, 3, 1, 0)
	a = m.M
	acj = m.ExcPending
	if acj != 0 {
		goto a
	}
	ack = *(*int32)(unsafe.Add(a, uint32(Dd)+4))
	*(*int32)(unsafe.Add(a, uint32(Dd)+4)) = ack&-2097157 | n0
	i = c
	h = d
	j = b
	k = g
	goto b
eN:
	Um = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 6
	zx = 100
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = zx
	zy = *(*int32)(unsafe.Add(a, uint32(l2)))
	mh = 0
	if b == mh {
		mt = zx
		f4 = mh
		goto bc
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	cm = 0
	dR = 0
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if f1 == 45 {
		goto eO
	}
	switch f1 - 43 {
	case 0:
		goto eP
	default:
		mp = aX
		f3 = f1
		HT = dR
	case 5:
		goto eQ
	}
eR:
	if uint32((f3-58)&255) < 246 {
		cn = cm
		goto N
	}
	if f3&255 == 48 {
		goto eS
	}
	af = mp
	mr = f3
eT:
	if 10 <= uint32((mr-48)&255) {
		O = dR
		goto e
	}
	HU = base.I64_extend_i32_u(mr) & 15
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if 9 < uint32((zR-48)&255) {
		O = HU
		goto e
	}
	HV = HU*10 + base.I64_extend_i32_u(zR)&15
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	if 9 < uint32((zS-48)&255) {
		O = HV
		goto e
	}
	HW = HV*10 + base.I64_extend_i32_u(zS)&15
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	if 9 < uint32((zT-48)&255) {
		O = HW
		goto e
	}
	HX = HW*10 + base.I64_extend_i32_u(zT)&15
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if 9 < uint32((zU-48)&255) {
		O = HX
		goto e
	}
	HY = HX*10 + base.I64_extend_i32_u(zU)&15
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(af)+5)))
	if 9 < uint32((zV-48)&255) {
		O = HY
		goto e
	}
	HZ = HY*10 + base.I64_extend_i32_u(zV)&15
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(af)+6)))
	if 9 < uint32((zW-48)&255) {
		O = HZ
		goto e
	}
	H0 = HZ*10 + base.I64_extend_i32_u(zW)&15
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(af)+7)))
	if 9 < uint32((zX-48)&255) {
		O = H0
		goto e
	}
	H1 = H0*10 + base.I64_extend_i32_u(zX)&15
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if 9 < uint32((zY-48)&255) {
		O = H1
		goto e
	}
	H2 = H1*10 + base.I64_extend_i32_u(zY)&15
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+9)))
	if 9 < uint32((zZ-48)&255) {
		O = H2
		goto e
	}
	UB = int32(*(*uint8)(unsafe.Add(a, uint32(af)+10)))
	if uint32((UB-48)&255) < 10 {
		cn = cm
		goto N
	}
	O = H2*10 + base.I64_extend_i32_u(zZ)&15
e:
	if 2147483647 < O+HT {
		cn = cm
		goto N
	}
	if f1 == 45 {
		goto eU
	}
	H3 = O
eV:
	z0 = base.I32_wrap_i64(H3)
eW:
	*(*int32)(unsafe.Add(a, uint32(c+520))) = z0
	cn = 1
N:
	if cn != 0 {
		goto eX
	}
	if zy != 0 {
		goto eY
	}
	z2 = 0
eZ:
	UE = Fn20112(m, l0, 0, b, z2)
	a = m.M
	UF = m.ExcPending
	if UF != 0 {
		goto a
	}
	UG = *(*int32)(unsafe.Add(a, uint32(c)+520))
	mt = UG
	f4 = UE
bc:
	z3 = 1
	UH = Fn20420(m, f, 73, mt-z3, z3)
	a = m.M
	UI = m.ExcPending
	if UI != 0 {
		goto a
	}
	UJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if UJ <= 0 {
		cw = f
		gF = c
		nU = d
		nV = b
		nW = g
		goto bd
	}
	z4 = base.B2i32(Um&223 == 81)
	n = l0
	e = f
	s = c
	u = d
	a0 = b
	a1 = r
	v = f4
	a2 = g
	bS = U
	ay = base.B2i32(f4 != 0)
	ag = z4
	a3 = zy
	a4 = z4
	S = d + 388
	a5 = l0 + 136
e0:
	if a1 != bS {
		goto e1
	}
	z5 = 0
e2:
	if z5 != 0 {
		bX = n
		bw = e
		bx = s
		ba = u
		by = a0
		bY = a1
		bZ = v
		bz = a2
		b0 = ay
		b1 = ag
		b2 = a3
		b3 = a4
		b4 = S
		b5 = a5
		goto I
	}
	Fn20549(m, n, bS)
	a = m.M
	UK = m.ExcPending
	if UK != 0 {
		goto a
	}
	UL = int32(*(*uint16)(unsafe.Add(a, uint32(n)+27)))
	UM = UL & 65407
	*(*uint16)(unsafe.Add(a, uint32(n)+27)) = uint16(UM)
	z6 = bS << 4
	UN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(z6+UN)+12))
	z7 = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if z7 == 0 {
		bX = n
		bw = e
		bx = s
		ba = u
		by = a0
		bY = a1
		bZ = v
		bz = a2
		b0 = ay
		b1 = ag
		b2 = a3
		b3 = a4
		b4 = S
		b5 = a5
		goto I
	}
	f5 = 0
	mu = z7
e3:
	f6 = *(*int32)(unsafe.Add(a, uint32(mu)+8))
	if v != 0 {
		goto e4
	}
	UO = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+30)))
	if UO&2 != 0 {
		co = f5
		goto aA
	}
e5:
	UP = *(*int32)(unsafe.Add(a, uint32(f6)+28))
	z8 = int32(uint32(UP^-1)>>7)&1 + f5
	z9 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	if z9 == 0 {
		co = z8
		goto aA
	}
	Aa = z9
	Ab = z8
e6:
	Ac = Ab + 1
	Ad = *(*int32)(unsafe.Add(a, uint32(Aa)+20))
	if Ad != 0 {
		Aa = Ad
		Ab = Ac
		goto e6
	}
	co = Ac
aA:
	Ae = *(*int32)(unsafe.Add(a, uint32(mu)))
	if Ae != 0 {
		f5 = co
		mu = Ae
		goto e3
	}
	if co == 0 {
		bX = n
		bw = e
		bx = s
		ba = u
		by = a0
		bY = a1
		bZ = v
		bz = a2
		b0 = ay
		b1 = ag
		b2 = a3
		b3 = a4
		b4 = S
		b5 = a5
		goto I
	}
	cp = Fn19943(m, u, base.I64_extend_i32_u((co+ay)<<2+4))
	a = m.M
	UQ = m.ExcPending
	if UQ != 0 {
		goto a
	}
	if cp == 0 {
		cw = e
		gF = s
		nU = u
		nV = a0
		nW = a2
		goto bd
	}
	if v != 0 {
		goto e7
	}
	mv = 0
e8:
	Af = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if Af != 0 {
		goto e9
	}
	f8 = mv
fa:
	*(*int32)(unsafe.Add(a, uint32(cp))) = f8
	mz = f8 + 8
	UV = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if UV < mz {
		goto fb
	}
fc:
	UW = Fn20421(m, e, 77, 0, 8, mz)
	a = m.M
	UX = m.ExcPending
	if UX != 0 {
		goto a
	}
	Am = 0
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = Am
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(Am)
	UY = Fn20544(m, e, 157, 1, f8, 8, cp, -15)
	a = m.M
	UZ = m.ExcPending
	if UZ != 0 {
		goto a
	}
	An = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if 0 < An {
		goto fd
	}
fe:
	U1 = Fn20553(m, e, 51, 2)
	a = m.M
	U2 = m.ExcPending
	if U2 != 0 {
		goto a
	}
	U3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	U4 = *(*int32)(unsafe.Add(a, uint32(U3+z6)))
	*(*int32)(unsafe.Add(a, uint32(s)+432)) = U4
	Ao = 0
	U5 = Fn20114(m, u, 9344955, s+432)
	a = m.M
	U6 = m.ExcPending
	if U6 != 0 {
		goto a
	}
	U7 = Fn20544(m, e, 118, Ao, 3, Ao, U5, -7)
	a = m.M
	U8 = m.ExcPending
	if U8 != 0 {
		goto a
	}
	Ap = 3
	U9 = Fn20421(m, e, 112, 2, Ap, Ap)
	a = m.M
	Va = m.ExcPending
	if Va != 0 {
		goto a
	}
	Vb = Fn20681(m, e)
	a = m.M
	Vc = m.ExcPending
	if Vc != 0 {
		goto a
	}
	Vd = *(*int32)(unsafe.Add(a, uint32(e)+108))
	Ve = *(*int32)(unsafe.Add(a, uint32(e)))
	Vf = int32(*(*uint8)(unsafe.Add(a, uint32(Ve)+87)))
	if Vf != 0 {
		goto ff
	}
	Vg = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Aq = Vg + U1*20
fg:
	*(*int32)(unsafe.Add(a, uint32(Aq)+8)) = Vd
	Fn20680(m, e, 2, 9291884)
	a = m.M
	Vh = m.ExcPending
	if Vh != 0 {
		goto a
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if Ar == 0 {
		bX = n
		bw = e
		bx = s
		ba = u
		by = a0
		bY = a1
		bZ = v
		bz = a2
		b0 = ay
		b1 = ag
		b2 = a3
		b3 = a4
		b4 = S
		b5 = a5
		goto I
	}
	bt = ay
	mA = Ar
fh:
	dd = *(*int32)(unsafe.Add(a, uint32(mA)+8))
	if v != 0 {
		goto fi
	}
	Vi = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+30)))
	if Vi&2 != 0 {
		df = bt
		goto ac
	}
fj:
	Vj = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+28)))
	if Vj&128 == 0 {
		goto fk
	}
	mB = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	if mB == 0 {
		df = bt
		goto ac
	}
	mC = mB
	mD = bt
fl:
	Vl = int32(*(*uint16)(unsafe.Add(a, uint32(mC)+55)))
	if Vl&3 != 2 {
		goto fm
	}
	Au = mD
fn:
	Av = Au
	mE = mB
	mF = bt
fo:
	if mE == 0 {
		goto fp
	}
	Aw = Av + 8
	mG = mF
	f9 = mE
fq:
	Vm = *(*int32)(unsafe.Add(a, uint32(f9)+36))
	if Vm == 0 {
		goto fr
	}
fs:
	AD = mG + 1
	AE = *(*int32)(unsafe.Add(a, uint32(f9)+20))
	if AE != 0 {
		mG = AD
		f9 = AE
		goto fq
	}
	df = AD
ac:
	AF = *(*int32)(unsafe.Add(a, uint32(mA)))
	if AF != 0 {
		bt = df
		mA = AF
		goto fh
	}
	AG = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if AG == 0 {
		bX = n
		bw = e
		bx = s
		ba = u
		by = a0
		bY = a1
		bZ = v
		bz = a2
		b0 = ay
		b1 = ag
		b2 = a3
		b3 = a4
		b4 = S
		b5 = a5
		goto I
	}
	mL = AG
ft:
	t = *(*int32)(unsafe.Add(a, uint32(mL)+8))
	if v != 0 {
		goto fu
	}
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+30)))
	if VL&2 != 0 {
		goto q
	}
fv:
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+43)))
	if VM != 0 {
		goto q
	}
	gc = 0
	if ag != 0 {
		T = gc
		bu = gc
		goto be
	}
	VN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if VN&128 == 0 {
		T = gc
		bu = gc
		goto be
	}
	AH = t + 8
fw:
	dg = *(*int32)(unsafe.Add(a, uint32(AH)))
	VO = int32(*(*uint16)(unsafe.Add(a, uint32(dg)+55)))
	if VO&3 != 2 {
		AH = dg + 20
		goto fw
	}
	AI = 1
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(dg)+50)))
	if dh == AI {
		goto fx
	}
	AM = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if dh <= AM {
		goto fy
	}
	AO = *(*int32)(unsafe.Add(a, uint32(n)+48))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = AO + dh
	cq = AO + 1
aB:
	VR = int32(*(*uint16)(unsafe.Add(a, uint32(dg)+50)))
	VS = Fn20421(m, e, 77, AI, cq, cq+VR-1)
	a = m.M
	VT = m.ExcPending
	if VT != 0 {
		goto a
	}
	T = dg
	bu = cq
be:
	AP = 0
	VU = Fn20646(m, n, t, 114, AP, 1, AP, s+516, s+512)
	a = m.M
	VV = m.ExcPending
	if VV != 0 {
		goto a
	}
	VW = Fn20420(m, e, 73, 0, 7)
	a = m.M
	VX = m.ExcPending
	if VX != 0 {
		goto a
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if AQ != 0 {
		goto fz
	}
fA:
	az = *(*int32)(unsafe.Add(a, uint32(s)+516))
	V2 = Fn20420(m, e, 36, az, 0)
	a = m.M
	V3 = m.ExcPending
	if V3 != 0 {
		goto a
	}
	AV = Fn20420(m, e, 88, 7, 1)
	a = m.M
	V4 = m.ExcPending
	if V4 != 0 {
		goto a
	}
	mN = t + 8
	V5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if V5&128 == 0 {
		goto fB
	}
	A5 = mN
fC:
	mR = *(*int32)(unsafe.Add(a, uint32(A5)))
	Wc = int32(*(*uint16)(unsafe.Add(a, uint32(mR)+55)))
	if Wc&3 != 2 {
		A5 = mR + 20
		goto fC
	}
	Wd = int32(*(*uint16)(unsafe.Add(a, uint32(mR)+52)))
	mS = Wd - 1
fD:
	if mS < 0 {
		goto aC
	}
	We = Fn20421(m, e, 96, az, mS, 3)
	a = m.M
	Wf = m.ExcPending
	if Wf != 0 {
		goto a
	}
	Wg = *(*int32)(unsafe.Add(a, uint32(e)))
	Wh = int32(*(*uint8)(unsafe.Add(a, uint32(Wg)+87)))
	if Wh == 0 {
		goto fE
	}
	dj = 25704920
fF:
	Wk = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if Wk != 3 {
		goto aC
	}
	Wl = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if Wl != 96 {
		goto aC
	}
	Wm = int32(*(*uint16)(unsafe.Add(a, uint32(dj)+2)))
	Wn = Wm | 128
	*(*uint16)(unsafe.Add(a, uint32(dj)+2)) = uint16(Wn)
aC:
	if ag != 0 {
		goto aD
	}
	if T == 0 {
		goto aD
	}
	Wo = int32(*(*uint16)(unsafe.Add(a, uint32(T)+50)))
	Wp = Fn20128(m, e, 42, az, 0, bu, Wo)
	a = m.M
	Wq = m.ExcPending
	if Wq != 0 {
		goto a
	}
	Wr = Fn20553(m, e, 51, bu)
	a = m.M
	Ws = m.ExcPending
	if Ws != 0 {
		goto a
	}
	Wt = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+416)) = Wt
	A7 = 0
	Wu = Fn20114(m, u, 8565012, s+416)
	a = m.M
	Wv = m.ExcPending
	if Wv != 0 {
		goto a
	}
	Ww = Fn20544(m, e, 118, A7, 3, A7, Wu, -7)
	a = m.M
	Wx = m.ExcPending
	if Wx != 0 {
		goto a
	}
	Wy = Fn20681(m, e)
	a = m.M
	Wz = m.ExcPending
	if Wz != 0 {
		goto a
	}
	mT = *(*int32)(unsafe.Add(a, uint32(e)+108))
	WA = *(*int32)(unsafe.Add(a, uint32(e)))
	WB = int32(*(*uint8)(unsafe.Add(a, uint32(WA)+87)))
	if WB != 0 {
		goto fG
	}
	WC = *(*int32)(unsafe.Add(a, uint32(e)+104))
	A8 = 20
	A9 = WC + Wp*A8
	*(*int32)(unsafe.Add(a, uint32(A9)+8)) = mT
	Ba = A9 + A8
fH:
	*(*int32)(unsafe.Add(a, uint32(Ba)+8)) = mT
	WD = int32(*(*uint16)(unsafe.Add(a, uint32(T)+50)))
	if WD == 0 {
		goto aD
	}
	Bb = 0
	mU = Bb
	mV = Bb
	mW = 8
fI:
	Bc = mU + bu
	WE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Bd = int32(*(*int16)(unsafe.Add(a, uint32(WE+mV))))
	if Bd == -2 {
		goto fJ
	}
	WL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	WM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn20645(m, WL, WM, az, Bd, Bc)
	a = m.M
	WN = m.ExcPending
	if WN != 0 {
		goto a
	}
fK:
	Bg = mU + 1
	WO = int32(*(*uint16)(unsafe.Add(a, uint32(T)+50)))
	if uint32(Bg) < uint32(WO) {
		mU = Bg
		mV = mV + 2
		mW = mW + 16
		goto fI
	}
aD:
	WP = int32(*(*int16)(unsafe.Add(a, uint32(t)+34)))
	if 0 < WP {
		goto fL
	}
fM:
	BP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if BP == 0 {
		goto aE
	}
	Ys = int32(*(*uint8)(unsafe.Add(a, uint32(u)+33)))
	if Ys&2 != 0 {
		goto aE
	}
	dl = Fn20580(m, u, BP, 0)
	a = m.M
	Yt = m.ExcPending
	if Yt != 0 {
		goto a
	}
	Yu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if Yu == 0 {
		goto fN
	}
	if dl == 0 {
		goto aE
	}
fO:
	Fn20133(m, u, dl)
	a = m.M
	YI = m.ExcPending
	if YI != 0 {
		goto a
	}
aE:
	if ag != 0 {
		goto bf
	}
	BW = *(*int32)(unsafe.Add(a, uint32(mN)))
	if BW == 0 {
		goto bf
	}
	BX = 0
	ni = -1
	w = BW
	nj = BX
	gu = BX
fP:
	BY = *(*int32)(unsafe.Add(a, uint32(n)+64))
	bW = BY - 1
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = bW
	if w != T {
		goto fQ
	}
	Cz = ni
	CA = nj
fR:
	CB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if CB != 0 {
		ni = Cz
		w = CB
		nj = CA
		gu = gu + 1
		goto fP
	}
bf:
	abj = *(*int32)(unsafe.Add(a, uint32(s)+516))
	abk = Fn20420(m, e, 40, abj, AV)
	a = m.M
	abl = m.ExcPending
	if abl != 0 {
		goto a
	}
	abm = *(*int32)(unsafe.Add(a, uint32(e)+108))
	abn = *(*int32)(unsafe.Add(a, uint32(e)))
	abo = int32(*(*uint8)(unsafe.Add(a, uint32(abn)+87)))
	if abo != 0 {
		goto fS
	}
	abp = *(*int32)(unsafe.Add(a, uint32(e)+104))
	CC = 20
	CD = abp + AV*CC - CC
fT:
	*(*int32)(unsafe.Add(a, uint32(CD)+8)) = abm
	if T == 0 {
		goto q
	}
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(T)+50)))
	if nJ == 1 {
		goto fU
	}
	abr = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if nJ <= abr {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = nJ
q:
	CE = *(*int32)(unsafe.Add(a, uint32(mL)))
	if CE != 0 {
		mL = CE
		goto ft
	}
	CF = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if CF == 0 {
		bX = n
		bw = e
		bx = s
		ba = u
		by = a0
		bY = a1
		bZ = v
		bz = a2
		b0 = ay
		b1 = ag
		b2 = a3
		b3 = a4
		b4 = S
		b5 = a5
		goto I
	}
	nL = CF
fV:
	aB = *(*int32)(unsafe.Add(a, uint32(nL)+8))
	if v != 0 {
		goto fW
	}
	abs = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+30)))
	if abs&2 != 0 {
		goto p
	}
fX:
	abt = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+43)))
	if abt != 1 {
		goto p
	}
	abu = int32(*(*int16)(unsafe.Add(a, uint32(aB)+34)))
	if abu <= 0 {
		goto fY
	}
fZ:
	abE = Fn20577(m, n, aB)
	a = m.M
	abF = m.ExcPending
	if abF != 0 {
		goto a
	}
	CW = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	if CW == 0 {
		goto p
	}
	CX = *(*int32)(unsafe.Add(a, uint32(CW)+8))
	if CX == 0 {
		goto p
	}
	nT = *(*int32)(unsafe.Add(a, uint32(CX)))
	if nT == 0 {
		goto p
	}
	abG = *(*int32)(unsafe.Add(a, uint32(nT)))
	if abG < 4 {
		goto p
	}
	abH = *(*int32)(unsafe.Add(a, uint32(nT)+96))
	if abH == 0 {
		goto p
	}
	abI = Fn20421(m, e, 176, bS, 3, a4)
	a = m.M
	abJ = m.ExcPending
	if abJ != 0 {
		goto a
	}
	abK = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = abK + 1
	Fn20654(m, e, aB, -17)
	a = m.M
	abL = m.ExcPending
	if abL != 0 {
		goto a
	}
	abM = Fn20553(m, e, 51, 3)
	a = m.M
	abN = m.ExcPending
	if abN != 0 {
		goto a
	}
	abO = Fn20681(m, e)
	a = m.M
	abP = m.ExcPending
	if abP != 0 {
		goto a
	}
	abQ = *(*int32)(unsafe.Add(a, uint32(e)))
	abR = int32(*(*uint8)(unsafe.Add(a, uint32(abQ)+87)))
	if abR != 0 {
		goto f0
	}
	abS = *(*int32)(unsafe.Add(a, uint32(e)+104))
	CY = abS + abM*20
f1:
	abT = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(CY)+8)) = abT
p:
	CZ = *(*int32)(unsafe.Add(a, uint32(nL)))
	if CZ != 0 {
		nL = CZ
		goto fV
	}
	bX = n
	bw = e
	bx = s
	ba = u
	by = a0
	bY = a1
	bZ = v
	bz = a2
	b0 = ay
	b1 = ag
	b2 = a3
	b3 = a4
	b4 = S
	b5 = a5
I:
	C0 = bS + 1
	abU = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if C0 < abU {
		n = bX
		e = bw
		s = bx
		u = ba
		a0 = by
		a1 = bY
		v = bZ
		a2 = bz
		bS = C0
		ay = b0
		ag = b1
		a3 = b2
		a4 = b3
		S = b4
		a5 = b5
		goto e0
	}
	cw = bw
	gF = bx
	nU = ba
	nV = by
	nW = bz
bd:
	cx = Fn20129(m, cw, 7, 23786720)
	a = m.M
	abV = m.ExcPending
	if abV != 0 {
		goto a
	}
	if cx != 0 {
		goto f2
	}
f3:
	abX = *(*int32)(unsafe.Add(a, uint32(cw)+108))
	abY = *(*int32)(unsafe.Add(a, uint32(cw)))
	abZ = int32(*(*uint8)(unsafe.Add(a, uint32(abY)+87)))
	if abZ != 0 {
		goto f4
	}
	ab0 = *(*int32)(unsafe.Add(a, uint32(cw)+104))
	C2 = ab0
f5:
	*(*int32)(unsafe.Add(a, uint32(C2)+12)) = abX - 2
	i = gF
	h = nU
	j = nV
	k = nW
	goto b
f6:
	if b == 0 {
		goto f7
	}
	TT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if TT&64 != 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	fP = 0
f8:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(fP+b))))
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[270]))))
	if l7 == y9 {
		goto f9
	}
	TU = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+uint32(_consts[212]))))
	TV = int32(*(*uint8)(unsafe.Add(a, uint32(y9)+uint32(_consts[212]))))
	if TU == TV {
		goto bg
	}
	fQ = 0
ga:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+b))))
	za = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+uint32(_consts[271]))))
	if l8 != za {
		goto gb
	}
	if l8 != 0 {
		goto bh
	}
	bs = 23786760
C:
	Uc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)+12))
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	if zh != 0 {
		goto gc
	}
	fX = 2
gd:
	*(*uint8)(unsafe.Add(a, uint32(Ud)+77)) = uint8(fX)
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(fX)
	zi = *(*int32)(unsafe.Add(a, uint32(d)+444))
	if zi != 0 {
		goto ge
	}
	zk = d + 436
	zl = d + 440
gf:
	zm = 25704900
	zn = *(*int32)(unsafe.Add(a, uint32(zk)))
	if zn == 0 {
		mg = zm
		goto aF
	}
	zo = zl
	zp = zn
gg:
	fY = *(*int32)(unsafe.Add(a, uint32(zo)))
	Ug = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	if Ug != -1458796171 {
		goto bi
	}
	Uh = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	fZ = 0
gh:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+Uh))))
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[272]))))
	if mf == zq {
		goto gi
	}
	Ui = int32(*(*uint8)(unsafe.Add(a, uint32(mf)+uint32(_consts[212]))))
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(zq)+uint32(_consts[212]))))
	if Ui != Uj {
		goto bi
	}
gj:
	fZ = fZ + 1
	goto gh
gk:
	yz = 1
	yA = yz << (uint(r) % 32)
	Tl = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = int32(int64(yA) | int64(Tl))
	lP = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[273])))
	if r == yz {
		goto bj
	}
	Tm = *(*int32)(unsafe.Add(a, uint32(f)))
	Tn = *(*int32)(unsafe.Add(a, uint32(Tm)+16))
	To = *(*int32)(unsafe.Add(a, uint32(Tn+r<<4)+4))
	Tp = int32(*(*uint8)(unsafe.Add(a, uint32(To)+9)))
	if Tp == 0 {
		goto bj
	}
	Tq = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = int32(int64(Tq) | int64(yA))
bj:
	if b == 0 {
		goto bk
	}
	switch d3 - 13 {
	case 0, 9:
		goto bk
	default:
	}
	cl = Fn20129(m, f, 2, 23786824)
	a = m.M
	Tr = m.ExcPending
	if Tr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+28)) = lP
	*(*int32)(unsafe.Add(a, uint32(cl)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = r
	yB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = yB
	dQ = 0
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fM == 45 {
		goto gl
	}
	switch fM - 43 {
	case 0:
		goto gm
	default:
		lX = b
		fO = fM
		HI = dQ
	case 5:
		goto gn
	}
gp:
	if uint32((fO-58)&255) < 246 {
		goto O
	}
	if fO&255 == 48 {
		goto gq
	}
	ae = lX
	lZ = fO
gr:
	if 10 <= uint32((lZ-48)&255) {
		N = dQ
		goto f
	}
	HJ = base.I64_extend_i32_u(lZ) & 15
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if 9 < uint32((yU-48)&255) {
		N = HJ
		goto f
	}
	HK = HJ*10 + base.I64_extend_i32_u(yU)&15
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	if 9 < uint32((yV-48)&255) {
		N = HK
		goto f
	}
	HL = HK*10 + base.I64_extend_i32_u(yV)&15
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	if 9 < uint32((yW-48)&255) {
		N = HL
		goto f
	}
	HM = HL*10 + base.I64_extend_i32_u(yW)&15
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if 9 < uint32((yX-48)&255) {
		N = HM
		goto f
	}
	HN = HM*10 + base.I64_extend_i32_u(yX)&15
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+5)))
	if 9 < uint32((yY-48)&255) {
		N = HN
		goto f
	}
	HO = HN*10 + base.I64_extend_i32_u(yY)&15
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+6)))
	if 9 < uint32((yZ-48)&255) {
		N = HO
		goto f
	}
	HP = HO*10 + base.I64_extend_i32_u(yZ)&15
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+7)))
	if 9 < uint32((y0-48)&255) {
		N = HP
		goto f
	}
	HQ = HP*10 + base.I64_extend_i32_u(y0)&15
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if 9 < uint32((y1-48)&255) {
		N = HQ
		goto f
	}
	HR = HQ*10 + base.I64_extend_i32_u(y1)&15
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+9)))
	if 9 < uint32((y2-48)&255) {
		N = HR
		goto f
	}
	TG = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+10)))
	if uint32((TG-48)&255) < 10 {
		goto O
	}
	N = HR*10 + base.I64_extend_i32_u(y2)&15
f:
	if 2147483647 < N+HI {
		goto O
	}
	if fM == 45 {
		goto gs
	}
	HS = N
gt:
	y3 = base.I32_wrap_i64(HS)
gu:
	*(*int32)(unsafe.Add(a, uint32(c+520))) = y3
O:
	TH = *(*int32)(unsafe.Add(a, uint32(c)+520))
	y4 = 1
	*(*uint16)(unsafe.Add(a, uint32(cl)+22)) = uint16(y4)
	*(*int32)(unsafe.Add(a, uint32(cl)+32)) = TH
	if lP != y4 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	TI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	if TI&16 == 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	TJ = 189
	*(*uint8)(unsafe.Add(a, uint32(cl)+20)) = uint8(TJ)
	p = c
	l = d
	q = b
	o = g
	goto c
gv:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	lN = -172
gw:
	Tf = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[274])))
	Fn20680(m, f, 1, Tf)
	a = m.M
	Tg = m.ExcPending
	if Tg != 0 {
		goto a
	}
	yt = 1
	Th = Fn20420(m, f, 86, yt, yt)
	a = m.M
	Ti = m.ExcPending
	if Ti != 0 {
		goto a
	}
	yu = lN + 4
	if yu != 0 {
		lN = yu
		goto gw
	}
	yv = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if yv < 2 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	yw = *(*int32)(unsafe.Add(a, uint32(f)+104))
	yx = yv - 1
	lO = yw + 20
gx:
	Tj = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	if Tj != 168 {
		goto gy
	}
	Tk = 189
	*(*uint8)(unsafe.Add(a, uint32(yw)+20)) = uint8(Tk)
	i = c
	h = d
	j = b
	k = g
	goto b
gz:
	S2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if S2 != 0 {
		goto gA
	}
	yn = 12
gB:
	if b == 0 {
		goto bl
	}
	fI = 0
gC:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI+b))))
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+uint32(_consts[275]))))
	if lJ == yo {
		goto gD
	}
	S3 = int32(*(*uint8)(unsafe.Add(a, uint32(lJ)+uint32(_consts[212]))))
	S4 = int32(*(*uint8)(unsafe.Add(a, uint32(yo)+uint32(_consts[212]))))
	if S3 == S4 {
		goto bm
	}
	fJ = 0
gE:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ+b))))
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[276]))))
	if lK == yp {
		goto gF
	}
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(lK)+uint32(_consts[212]))))
	S6 = int32(*(*uint8)(unsafe.Add(a, uint32(yp)+uint32(_consts[212]))))
	if S5 == S6 {
		goto bn
	}
	fK = 0
gG:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(fK+b))))
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+uint32(_consts[277]))))
	if lL == yq {
		goto gH
	}
	S7 = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+uint32(_consts[212]))))
	S8 = int32(*(*uint8)(unsafe.Add(a, uint32(yq)+uint32(_consts[212]))))
	if S7 == S8 {
		goto bo
	}
	fL = 0
gI:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+b))))
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+uint32(_consts[278]))))
	if lM == yr {
		goto gJ
	}
	S9 = int32(*(*uint8)(unsafe.Add(a, uint32(lM)+uint32(_consts[212]))))
	Ta = int32(*(*uint8)(unsafe.Add(a, uint32(yr)+uint32(_consts[212]))))
	if S9 != Ta {
		goto bl
	}
gK:
	fL = fL + 1
	goto gI
gL:
	if b == 0 {
		goto gM
	}
	xS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = xS
	dP = 0
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fE == 45 {
		goto gN
	}
	switch fE - 43 {
	case 0:
		goto gO
	default:
		lG = b
		fG = fE
		Hx = dP
	case 5:
		goto gP
	}
gQ:
	if uint32((fG-58)&255) < 246 {
		goto P
	}
	if fG&255 == 48 {
		goto gR
	}
	ad = lG
	lI = fG
gS:
	if 10 <= uint32((lI-48)&255) {
		L = dP
		goto g
	}
	Hy = base.I64_extend_i32_u(lI) & 15
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if 9 < uint32((yb-48)&255) {
		L = Hy
		goto g
	}
	Hz = Hy*10 + base.I64_extend_i32_u(yb)&15
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if 9 < uint32((yc-48)&255) {
		L = Hz
		goto g
	}
	HA = Hz*10 + base.I64_extend_i32_u(yc)&15
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	if 9 < uint32((yd-48)&255) {
		L = HA
		goto g
	}
	HB = HA*10 + base.I64_extend_i32_u(yd)&15
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if 9 < uint32((ye-48)&255) {
		L = HB
		goto g
	}
	HC = HB*10 + base.I64_extend_i32_u(ye)&15
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+5)))
	if 9 < uint32((yf-48)&255) {
		L = HC
		goto g
	}
	HD = HC*10 + base.I64_extend_i32_u(yf)&15
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+6)))
	if 9 < uint32((yg-48)&255) {
		L = HD
		goto g
	}
	HE = HD*10 + base.I64_extend_i32_u(yg)&15
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+7)))
	if 9 < uint32((yh-48)&255) {
		L = HE
		goto g
	}
	HF = HE*10 + base.I64_extend_i32_u(yh)&15
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if 9 < uint32((yi-48)&255) {
		L = HF
		goto g
	}
	HG = HF*10 + base.I64_extend_i32_u(yi)&15
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+9)))
	if 9 < uint32((yj-48)&255) {
		L = HG
		goto g
	}
	SY = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+10)))
	if uint32((SY-48)&255) < 10 {
		goto P
	}
	L = HG*10 + base.I64_extend_i32_u(yj)&15
g:
	if 2147483647 < L+Hx {
		goto P
	}
	if fE == 45 {
		goto gT
	}
	HH = L
gU:
	yk = base.I32_wrap_i64(HH)
gV:
	*(*int32)(unsafe.Add(a, uint32(c+520))) = yk
P:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	fH = 0
	SZ = base.B2i32(fH < c5)
	if fH < c5 {
		goto gW
	}
	yl = fH
gX:
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = yl
	if fH < c5 {
		goto gY
	}
	ym = 0
gZ:
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = ym
	if 0 < c5 {
		goto bp
	}
	Fn20676(m, f, 0)
	a = m.M
	S0 = m.ExcPending
	if S0 != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
g0:
	ls = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ls < c3 {
		goto g1
	}
g2:
	i = c
	h = d
	j = b
	k = g
	goto b
g3:
	if b == 0 {
		goto g4
	}
	wO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = wO
	dO = 0
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fq == 45 {
		goto g5
	}
	switch fq - 43 {
	case 0:
		goto g6
	default:
		k3 = b
		fs = fq
		Hm = dO
	case 5:
		goto g7
	}
g8:
	if uint32((fs-58)&255) < 246 {
		goto Q
	}
	if fs&255 == 48 {
		goto g9
	}
	ac = k3
	k5 = fs
ha:
	if 10 <= uint32((k5-48)&255) {
		K = dO
		goto h
	}
	Hn = base.I64_extend_i32_u(k5) & 15
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if 9 < uint32((w7-48)&255) {
		K = Hn
		goto h
	}
	Ho = Hn*10 + base.I64_extend_i32_u(w7)&15
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if 9 < uint32((w8-48)&255) {
		K = Ho
		goto h
	}
	Hp = Ho*10 + base.I64_extend_i32_u(w8)&15
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	if 9 < uint32((w9-48)&255) {
		K = Hp
		goto h
	}
	Hq = Hp*10 + base.I64_extend_i32_u(w9)&15
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if 9 < uint32((xa-48)&255) {
		K = Hq
		goto h
	}
	Hr = Hq*10 + base.I64_extend_i32_u(xa)&15
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+5)))
	if 9 < uint32((xb-48)&255) {
		K = Hr
		goto h
	}
	Hs = Hr*10 + base.I64_extend_i32_u(xb)&15
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+6)))
	if 9 < uint32((xc-48)&255) {
		K = Hs
		goto h
	}
	Ht = Hs*10 + base.I64_extend_i32_u(xc)&15
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+7)))
	if 9 < uint32((xd-48)&255) {
		K = Ht
		goto h
	}
	Hu = Ht*10 + base.I64_extend_i32_u(xd)&15
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if 9 < uint32((xe-48)&255) {
		K = Hu
		goto h
	}
	Hv = Hu*10 + base.I64_extend_i32_u(xe)&15
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+9)))
	if 9 < uint32((xf-48)&255) {
		K = Hv
		goto h
	}
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+10)))
	if uint32((RN-48)&255) < 10 {
		goto Q
	}
	K = Hv*10 + base.I64_extend_i32_u(xf)&15
h:
	if 2147483647 < K+Hm {
		goto Q
	}
	if fq == 45 {
		goto hb
	}
	Hw = K
hc:
	xg = base.I32_wrap_i64(Hw)
hd:
	*(*int32)(unsafe.Add(a, uint32(c+520))) = xg
Q:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if ft&2 == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	xh = 0
	if ft&16 == xh {
		fu = ft
		k7 = U
		fv = U
		k8 = xh
		goto bq
	}
	k6 = ft
he:
	RO = *(*int32)(unsafe.Add(a, uint32(d)+496))
	if uint32(RO-1) < 1999 {
		fu = k6
		k7 = U
		fv = U
		k8 = 0
		goto bq
	}
	fu = k6
	k7 = 1
	fv = 2000
	k8 = 2
bq:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fw + 1
	if x == 0 {
		goto hf
	}
	k9 = r
hg:
	xi = 0
	if r <= k9 {
		goto hh
	}
	lp = xi
hi:
	Sj = Fn20552(m, f, 168)
	a = m.M
	Sk = m.ExcPending
	if Sk != 0 {
		goto a
	}
	Sl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if Sl|(k7^1) != 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	if lp < 101 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	xD = base.I32_div_u_s(fv*100, lp)
	Sm = *(*int32)(unsafe.Add(a, uint32(f)))
	Sn = int32(*(*uint8)(unsafe.Add(a, uint32(Sm)+87)))
	if Sn == 0 {
		goto hj
	}
	lq = 25704920
hk:
	fB = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if fB <= 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	xE = 100
	if uint32(xD) <= uint32(xE) {
		goto hl
	}
	ck = xD
hm:
	xF = fB & 3
	xG = 0
	if 4 <= uint32(fB) {
		goto hn
	}
	xI = xG
ho:
	xJ = xF
	fC = lq + xI*20
hp:
	St = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if St == 150 {
		goto hq
	}
hr:
	xK = xJ - 1
	if xK != 0 {
		xJ = xK
		fC = fC + 20
		goto hp
	}
	i = c
	h = d
	j = b
	k = g
	goto b
hs:
	if b == 0 {
		goto ht
	}
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = wi
	dN = 0
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fn == 45 {
		goto hu
	}
	switch fn - 43 {
	case 0:
		goto hv
	default:
		kS = b
		fp = fn
		Hb = dN
	case 5:
		goto hw
	}
hx:
	if uint32((fp-58)&255) < 246 {
		goto R
	}
	if fp&255 == 48 {
		goto hy
	}
	ab = kS
	kU = fp
hz:
	if 10 <= uint32((kU-48)&255) {
		J = dN
		goto i
	}
	Hc = base.I64_extend_i32_u(kU) & 15
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if 9 < uint32((wB-48)&255) {
		J = Hc
		goto i
	}
	Hd = Hc*10 + base.I64_extend_i32_u(wB)&15
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if 9 < uint32((wC-48)&255) {
		J = Hd
		goto i
	}
	He = Hd*10 + base.I64_extend_i32_u(wC)&15
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	if 9 < uint32((wD-48)&255) {
		J = He
		goto i
	}
	Hf = He*10 + base.I64_extend_i32_u(wD)&15
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if 9 < uint32((wE-48)&255) {
		J = Hf
		goto i
	}
	Hg = Hf*10 + base.I64_extend_i32_u(wE)&15
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if 9 < uint32((wF-48)&255) {
		J = Hg
		goto i
	}
	Hh = Hg*10 + base.I64_extend_i32_u(wF)&15
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+6)))
	if 9 < uint32((wG-48)&255) {
		J = Hh
		goto i
	}
	Hi = Hh*10 + base.I64_extend_i32_u(wG)&15
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+7)))
	if 9 < uint32((wH-48)&255) {
		J = Hi
		goto i
	}
	Hj = Hi*10 + base.I64_extend_i32_u(wH)&15
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if 9 < uint32((wI-48)&255) {
		J = Hj
		goto i
	}
	Hk = Hj*10 + base.I64_extend_i32_u(wI)&15
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+9)))
	if 9 < uint32((wJ-48)&255) {
		J = Hk
		goto i
	}
	Rw = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+10)))
	if uint32((Rw-48)&255) < 10 {
		goto R
	}
	J = Hk*10 + base.I64_extend_i32_u(wJ)&15
i:
	if 2147483647 < J+Hb {
		goto R
	}
	if fn == 45 {
		goto hA
	}
	Hl = J
hB:
	wK = base.I32_wrap_i64(Hl)
hC:
	*(*int32)(unsafe.Add(a, uint32(c+520))) = wK
R:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = cj
	Rx = base.B2i32(cj < c1)
	if cj < c1 {
		goto hD
	}
	kV = cj
hE:
	*(*int32)(unsafe.Add(a, uint32(d)+500)) = kV
	if cj < c1 {
		goto hF
	}
	wL = 0
hG:
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = wL
	if cj < c1 {
		goto hH
	}
	wM = 0
hI:
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = wM
	wN = kV
hJ:
	Fn20676(m, f, base.I64_extend_i32_s(wN))
	a = m.M
	Ry = m.ExcPending
	if Ry != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
hK:
	if b == 0 {
		goto ad
	}
	wa = c + 520
	G4 = 0
	Q4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q4 != 48 {
		goto br
	}
	Q5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Q5|32 != 120 {
		goto br
	}
	kF = 1
hL:
	wb = 1
	cZ = kF + wb
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(b+kF+wb))))
	if kG == 48 {
		kF = cZ
		goto hL
	}
	Q6 = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+uint32(_consts[264]))))
	if Q6&8 == 0 {
		goto hM
	}
	kH = kG
	kI = cZ
	G5 = G4
hN:
	kJ = 1
	G6 = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(kH<<(uint(kJ)%32)))>>7)&9+kH)&15) | G5<<4
	kK = kI + kJ
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(b+kI+kJ))))
	Q7 = int32(*(*uint8)(unsafe.Add(a, uint32(wc)+uint32(_consts[264]))))
	if Q7&8 != 0 {
		kH = wc
		kI = kK
		G5 = G6
		goto hN
	}
	wd = kK
	G7 = G6
	we = b + kK
hO:
	*(*int64)(unsafe.Add(a, uint32(wa))) = G7
	if 16 < wd-cZ {
		wg = 2
		goto bs
	}
	Q8 = int32(*(*uint8)(unsafe.Add(a, uint32(we))))
	wh = base.B2i32(Q8 != 0)
hP:
	if wh != 0 {
		goto ad
	}
	dM = *(*int64)(unsafe.Add(a, uint32(c)+520))
	Rc = Fn19928(m)
	a = m.M
	Rd = m.ExcPending
	if Rd != 0 {
		goto a
	}
	if Rc != 0 {
		goto ad
	}
	if dM < 0 {
		goto ad
	}
	g4 = *(*int64)(unsafe.Add(a, _consts[173]))
	if dM < g4 {
		goto hQ
	}
	G8 = g4
hR:
	if dM == 0 {
		goto hS
	}
	G9 = G8
hT:
	if 0 < g4 {
		goto hU
	}
	g5 = dM
hV:
	*(*int64)(unsafe.Add(a, _consts[174])) = g5
	agj = int64(*(*uint32)(unsafe.Add(a, _consts[217])))
	*(*int32)(unsafe.Add(a, _consts[172])) = base.B2i32(g5 <= agj) & base.B2i32(0 < g5)
ad:
	Re = Fn19928(m)
	a = m.M
	Rf = m.ExcPending
	if Rf != 0 {
		goto a
	}
	agk = *(*int64)(unsafe.Add(a, _consts[174]))
	if Re != 0 {
		goto hW
	}
	Ha = agk
hX:
	Fn20676(m, f, Ha)
	a = m.M
	Rg = m.ExcPending
	if Rg != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
hY:
	if b == 0 {
		goto D
	}
	v2 = c + 520
	GX = 0
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if QP != 48 {
		goto bt
	}
	QQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if QQ|32 != 120 {
		goto bt
	}
	kz = 1
hZ:
	v3 = 1
	cY = kz + v3
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(b+kz+v3))))
	if kA == 48 {
		kz = cY
		goto hZ
	}
	QR = int32(*(*uint8)(unsafe.Add(a, uint32(kA)+uint32(_consts[264]))))
	if QR&8 == 0 {
		goto h0
	}
	kB = kA
	kC = cY
	GY = GX
h1:
	kD = 1
	GZ = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(kB<<(uint(kD)%32)))>>7)&9+kB)&15) | GY<<4
	kE = kC + kD
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+kC+kD))))
	QS = int32(*(*uint8)(unsafe.Add(a, uint32(v4)+uint32(_consts[264]))))
	if QS&8 != 0 {
		kB = v4
		kC = kE
		GY = GZ
		goto h1
	}
	v5 = kE
	G1 = GZ
	v6 = b + kE
h2:
	*(*int64)(unsafe.Add(a, uint32(v2))) = G1
	if 16 < v5-cY {
		v8 = 2
		goto bu
	}
	QT = int32(*(*uint8)(unsafe.Add(a, uint32(v6))))
	v9 = base.B2i32(QT != 0)
h3:
	if v9 != 0 {
		goto D
	}
	QX = Fn19928(m)
	a = m.M
	QY = m.ExcPending
	if QY != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(c)+520))
	if cA <= 0 {
		goto D
	}
	agh = *(*int64)(unsafe.Add(a, _consts[173]))
	if QX != 0 {
		goto h4
	}
	o3 = agh
h5:
	if base.B2i32(o3 != 0)&base.B2i32(o3 <= cA) != 0 {
		goto D
	}
	QZ = Fn19928(m)
	a = m.M
	Q0 = m.ExcPending
	if Q0 != 0 {
		goto a
	}
	if QZ != 0 {
		goto D
	}
	if cA < 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[173])) = cA
	G2 = *(*int64)(unsafe.Add(a, _consts[174]))
	if base.B2i32(G2 <= cA)&base.B2i32(G2 != 0) != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[174])) = cA
D:
	Q1 = Fn19928(m)
	a = m.M
	Q2 = m.ExcPending
	if Q2 != 0 {
		goto a
	}
	agi = *(*int64)(unsafe.Add(a, _consts[173]))
	if Q1 != 0 {
		goto h6
	}
	G3 = agi
h7:
	Fn20676(m, f, G3)
	a = m.M
	Q3 = m.ExcPending
	if Q3 != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
h8:
	if b == 0 {
		goto aG
	}
	vU = c + 520
	GT = 0
	QG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if QG != 48 {
		goto bv
	}
	QH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if QH|32 != 120 {
		goto bv
	}
	kt = 1
h9:
	vV = 1
	cX = kt + vV
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(b+kt+vV))))
	if ku == 48 {
		kt = cX
		goto h9
	}
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[264]))))
	if QI&8 == 0 {
		goto ia
	}
	kv = ku
	kw = cX
	GU = GT
ib:
	kx = 1
	GV = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(kv<<(uint(kx)%32)))>>7)&9+kv)&15) | GU<<4
	ky = kw + kx
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(b+kw+kx))))
	QJ = int32(*(*uint8)(unsafe.Add(a, uint32(vW)+uint32(_consts[264]))))
	if QJ&8 != 0 {
		kv = vW
		kw = ky
		GU = GV
		goto ib
	}
	vX = ky
	GW = GV
	vY = b + ky
ic:
	*(*int64)(unsafe.Add(a, uint32(vU))) = GW
	if 16 < vX-cX {
		v0 = 2
		goto bw
	}
	QK = int32(*(*uint8)(unsafe.Add(a, uint32(vY))))
	v1 = base.B2i32(QK != 0)
id:
	if v1 != 0 {
		goto aG
	}
	agf = *(*int64)(unsafe.Add(a, uint32(c)+520))
	if agf < 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 0
aG:
	agg = int64(*(*int32)(unsafe.Add(a, uint32(d)+164)))
	Fn20676(m, f, agg)
	a = m.M
	QO = m.ExcPending
	if QO != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
ie:
	if b == 0 {
		goto aH
	}
	vM = c + 520
	GO = 0
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Qx != 48 {
		goto bx
	}
	Qy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Qy|32 != 120 {
		goto bx
	}
	kn = 1
ig:
	vN = 1
	cW = kn + vN
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(b+kn+vN))))
	if ko == 48 {
		kn = cW
		goto ig
	}
	Qz = int32(*(*uint8)(unsafe.Add(a, uint32(ko)+uint32(_consts[264]))))
	if Qz&8 == 0 {
		goto ih
	}
	kp = ko
	kq = cW
	GP = GO
ii:
	kr = 1
	GQ = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(kp<<(uint(kr)%32)))>>7)&9+kp)&15) | GP<<4
	ks = kq + kr
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(b+kq+kr))))
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(vO)+uint32(_consts[264]))))
	if QA&8 != 0 {
		kp = vO
		kq = ks
		GP = GQ
		goto ii
	}
	vP = ks
	GR = GQ
	vQ = b + ks
ij:
	*(*int64)(unsafe.Add(a, uint32(vM))) = GR
	if 16 < vP-cW {
		vS = 2
		goto by
	}
	QB = int32(*(*uint8)(unsafe.Add(a, uint32(vQ))))
	vT = base.B2i32(QB != 0)
ik:
	if vT != 0 {
		goto aH
	}
	GS = *(*int64)(unsafe.Add(a, uint32(c)+520))
	if GS < 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+496)) = base.I32_wrap_i64(GS) & 2147483647
aH:
	age = int64(*(*int32)(unsafe.Add(a, uint32(d)+496)))
	Fn20676(m, f, age)
	a = m.M
	QF = m.ExcPending
	if QF != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
il:
	agd = *(*int64)(unsafe.Add(a, uint32(iw)+176))
	Fn20676(m, f, agd)
	a = m.M
	Qw = m.ExcPending
	if Qw != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
im:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 6
	Fn20678(m, l0, x)
	a = m.M
	PH = m.ExcPending
	if PH != 0 {
		goto a
	}
	PI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if PI <= 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	fk = 0
in:
	vp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x == 0 {
		goto bz
	}
	vq = *(*int32)(unsafe.Add(a, uint32(vp+fk<<4)))
	if vq == 0 {
		goto ae
	}
	j1 = x
	j2 = vq
io:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	if j3 == vr {
		goto ip
	}
	PJ = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+uint32(_consts[212]))))
	PK = int32(*(*uint8)(unsafe.Add(a, uint32(vr)+uint32(_consts[212]))))
	if PJ != PK {
		goto ae
	}
iq:
	vs = 1
	j1 = j1 + vs
	j2 = j2 + vs
	goto io
ir:
	if b == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	Fn20678(m, l0, x)
	a = m.M
	Pn = m.ExcPending
	if Pn != 0 {
		goto a
	}
	ar = Fn20112(m, l0, 2, b, x)
	a = m.M
	Po = m.ExcPending
	if Po != 0 {
		goto a
	}
	if ar == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if u5 == 0 {
		ff = U
		goto bA
	}
	fe = u5
is:
	Pp = int32(*(*uint16)(unsafe.Add(a, uint32(fe)+55)))
	if Pp&3 == 2 {
		goto it
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	if u6 != 0 {
		fe = u6
		goto is
	}
	ff = U
bA:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 7
	Pq = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+43)))
	if Pq != 1 {
		goto iu
	}
iv:
	Pr = Fn20577(m, l0, ar)
	a = m.M
	Ps = m.ExcPending
	if Ps != 0 {
		goto a
	}
	u8 = int32(*(*int16)(unsafe.Add(a, uint32(ar)+34)))
	if u8 <= 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	u9 = u8
iw:
	Pt = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	va = 0
	fg = va
	aO = Pt
	fh = u9
	fi = va
ix:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+10)))
	if fj&98 == 0 {
		goto iy
	}
	agb = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[273])))
	if agb == 0 {
		goto iz
	}
	if fj&32 != 0 {
		goto iA
	}
	vc = int32(uint32(fj&64) >> 6)
	if vc != 0 {
		goto iB
	}
	vd = 1
iC:
	jS = vc
	jT = vd
bB:
	jU = fj & 1
	if jU == 0 {
		cU = jU
		goto af
	}
	if ff == 0 {
		cU = jU
		goto af
	}
	if fh <= 0 {
		cU = 1
		goto af
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	jV = 0
	jW = Pu
iD:
	Pv = int32(*(*int16)(unsafe.Add(a, uint32(jW))))
	if Pv != fg {
		goto iE
	}
	cU = jV + 1
af:
	jX = 0
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+8)))
	if jY == jX {
		ch = jX
		goto ag
	}
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+43)))
	if Pw != 0 {
		ch = 0
		goto ag
	}
	vf = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	if jZ == vf {
		ch = vf
		goto ag
	}
	Px = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if Px < jY {
		ch = 0
		goto ag
	}
	Py = *(*int32)(unsafe.Add(a, uint32(jZ+jY<<4-8)))
	ch = Py
ag:
	agc = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[273])))
	if agc == 0 {
		goto iF
	}
	vg = 8730265
iG:
	Pz = *(*int32)(unsafe.Add(a, uint32(aO)))
	PA = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+10)))
	if PA&4 != 0 {
		goto iH
	}
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	vi = int32(uint32(PC) >> 4)
	if vi != 0 {
		goto iI
	}
	vj = 9357320
iJ:
	vk = vj
iK:
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	j0 = 0
	if jS|base.B2i32(ch == j0) == j0 {
		goto iL
	}
	vl = jX
iM:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = jT
	*(*int32)(unsafe.Add(a, uint32(c+52))) = cU
	*(*int32)(unsafe.Add(a, uint32(c+48))) = vl
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = base.B2i32(PE&15 != j0)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = vk
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Pz
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fg - fi
	Fn20679(m, f, 1, vg, c+32)
	a = m.M
	PG = m.ExcPending
	if PG != 0 {
		goto a
	}
	vm = fi
iN:
	vn = fg + 1
	vo = int32(*(*int16)(unsafe.Add(a, uint32(ar)+34)))
	if vn < vo {
		fg = vn
		aO = aO + 12
		fh = vo
		fi = vm
		goto ix
	}
	i = c
	h = d
	j = b
	k = g
	goto b
iO:
	if b == 0 {
		goto iP
	}
	GL = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[273])))
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if O8 != 0 {
		goto iQ
	}
	cz = GL & -16385
iR:
	uV = 0
	O9 = m.G0
	cT = O9 - 16
	m.G0 = cT
	Pa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 246 <= uint32((Pa-58)&255) {
		goto iS
	}
	Pd = Fn28022(m, b)
	a = m.M
	jO = Pd & 1073741823
	bK = uV
iT:
	Pe = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[269]))))
	if jO != Pe {
		goto aI
	}
	if jO != 0 {
		goto iU
	}
iV:
	if uint32(bK) <= 5 {
		goto bC
	}
aI:
	u3 = bK + 1
	if u3 != 8 {
		bK = u3
		goto iT
	}
	jQ = uV
bD:
	m.G0 = cT + 16
	if jQ&255 != 0 {
		goto iW
	}
	aga = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aga & (cz ^ -1)
	if cz == 524288 {
		goto iX
	}
	if cz&1 == 0 {
		goto H
	}
	fd = 0
iY:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(fd+b))))
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[279]))))
	if jR == u4 {
		goto iZ
	}
	Pl = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+uint32(_consts[212]))))
	Pm = int32(*(*uint8)(unsafe.Add(a, uint32(u4)+uint32(_consts[212]))))
	if Pl != Pm {
		goto H
	}
i0:
	fd = fd + 1
	goto iY
i1:
	if b == 0 {
		goto i2
	}
	OM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if OM == 0 {
		goto i3
	}
	if r == 1 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	OO = m.G0
	cS = OO - 16
	m.G0 = cS
	OP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 246 <= uint32((OP-58)&255) {
		goto i4
	}
	OS = Fn28022(m, b)
	a = m.M
	jC = OS & 1073741823
	cg = 0
i5:
	OT = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[269]))))
	if jC != OT {
		goto aJ
	}
	if jC != 0 {
		goto i6
	}
bE:
	OY = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[280]))))
	jE = OY
bF:
	m.G0 = cS + 16
	e6 = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+9)) = uint8(e6)
	uL = (jE&255 + e6) & 7
	if uint32(uL) <= uint32(e6) {
		goto i7
	}
	uM = uL
i8:
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(uM)
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if OZ == 0 {
		goto bG
	}
	uN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uN <= 0 {
		goto bG
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e7 = O0 + 4
	uO = uN + 1
i9:
	jF = *(*int32)(unsafe.Add(a, uint32(e7)))
	if jF != 0 {
		goto ja
	}
jb:
	uT = 1
	uU = uO - uT
	if uint32(uT) < uint32(uU) {
		e7 = e7 + 16
		uO = uU
		goto i9
	}
bG:
	p = c
	l = d
	q = b
	o = g
	goto c
jc:
	if b == 0 {
		goto jd
	}
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Os == 0 {
		goto bH
	}
	uC = *(*int32)(unsafe.Add(a, uint32(d)))
	Ot = *(*int32)(unsafe.Add(a, uint32(uC)+32))
	Ou = m.T0[Ot].(func(*base.Module, int32, int32, int32, int32) int32)(m, uC, b, 1, c+520)
	a = m.M
	Ov = m.ExcPending
	if Ov != 0 {
		goto a
	}
	if Ou == 0 {
		goto je
	}
jf:
	Fn19984(m, l0, 8396105, 0)
	a = m.M
	Ox = m.ExcPending
	if Ox != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
jg:
	if b == 0 {
		goto jh
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	uy = (jy - 48) & 255
	if uint32(uy) < 3 {
		cR = uy
		goto aK
	}
	uz = jy
	e0 = 0
ji:
	jz = uz & 255
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[281]))))
	if jz == uA {
		goto jj
	}
	Oc = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+uint32(_consts[212]))))
	Od = int32(*(*uint8)(unsafe.Add(a, uint32(uA)+uint32(_consts[212]))))
	if Oc == Od {
		goto bI
	}
	e1 = jy
	e2 = 0
jk:
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[282]))))
	if e1 == uB {
		goto jl
	}
	Oe = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[212]))))
	Of = int32(*(*uint8)(unsafe.Add(a, uint32(uB)+uint32(_consts[212]))))
	if Oe == Of {
		goto bJ
	}
	cR = 0
aK:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+86)))
	if Oi != cR {
		goto jm
	}
bK:
	i = c
	h = d
	j = b
	k = g
	goto b
jn:
	Fn20676(m, f, 0)
	a = m.M
	Oa = m.ExcPending
	if Oa != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
jo:
	if b == 0 {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 1
	cc = 0
	dL = 0
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if eR == 45 {
		goto jq
	}
	switch eR - 43 {
	case 0:
		goto jr
	default:
		jj = b
		eT = eR
		Gz = dL
	case 5:
		goto js
	}
jt:
	if uint32((eT-58)&255) < 246 {
		cd = cc
		goto S
	}
	if eT&255 == 48 {
		goto ju
	}
	aa = jj
	jl = eT
jv:
	if 10 <= uint32((jl-48)&255) {
		I = dL
		goto j
	}
	GA = base.I64_extend_i32_u(jl) & 15
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if 9 < uint32((t3-48)&255) {
		I = GA
		goto j
	}
	GB = GA*10 + base.I64_extend_i32_u(t3)&15
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if 9 < uint32((t4-48)&255) {
		I = GB
		goto j
	}
	GC = GB*10 + base.I64_extend_i32_u(t4)&15
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	if 9 < uint32((t5-48)&255) {
		I = GC
		goto j
	}
	GD = GC*10 + base.I64_extend_i32_u(t5)&15
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if 9 < uint32((t6-48)&255) {
		I = GD
		goto j
	}
	GE = GD*10 + base.I64_extend_i32_u(t6)&15
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+5)))
	if 9 < uint32((t7-48)&255) {
		I = GE
		goto j
	}
	GF = GE*10 + base.I64_extend_i32_u(t7)&15
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+6)))
	if 9 < uint32((t8-48)&255) {
		I = GF
		goto j
	}
	GG = GF*10 + base.I64_extend_i32_u(t8)&15
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+7)))
	if 9 < uint32((t9-48)&255) {
		I = GG
		goto j
	}
	GH = GG*10 + base.I64_extend_i32_u(t9)&15
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if 9 < uint32((ua-48)&255) {
		I = GH
		goto j
	}
	GI = GH*10 + base.I64_extend_i32_u(ua)&15
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if 9 < uint32((ub-48)&255) {
		I = GI
		goto j
	}
	NL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+10)))
	if uint32((NL-48)&255) < 10 {
		cd = cc
		goto S
	}
	I = GI*10 + base.I64_extend_i32_u(ub)&15
j:
	if 2147483647 < I+Gz {
		cd = cc
		goto S
	}
	if eR == 45 {
		goto jw
	}
	GJ = I
jx:
	uc = base.I32_wrap_i64(GJ)
jy:
	*(*int32)(unsafe.Add(a, uint32(c+520))) = uc
	cd = 1
S:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if cd != 0 {
		goto jz
	}
jA:
	uh = 0
	NS = m.G0
	cQ = NS - 16
	m.G0 = cQ
	NT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 246 <= uint32((NT-58)&255) {
		goto jB
	}
	NW = Fn28022(m, b)
	a = m.M
	jm = NW & 1073741823
	bJ = uh
jC:
	NX = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[269]))))
	if jm != NX {
		goto aL
	}
	if jm != 0 {
		goto jD
	}
jE:
	if uint32(bJ) <= 5 {
		goto bL
	}
aL:
	up = bJ + 1
	if up != 8 {
		bJ = up
		goto jC
	}
	jo = base.B2i32(cP != uh)
bM:
	m.G0 = cQ + 16
	af1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if jo&255 != 0 {
		goto jF
	}
	GK = 0
jG:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = af1&-33 | GK
	N3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if N3 == 0 {
		goto bN
	}
	uq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uq <= 0 {
		goto bN
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eW = N4 + 4
	ur = uq + 1
jH:
	jp = *(*int32)(unsafe.Add(a, uint32(eW)))
	if jp != 0 {
		goto jI
	}
jJ:
	uw = 1
	ux = ur - uw
	if uint32(uw) < uint32(ux) {
		eW = eW + 16
		ur = ux
		goto jH
	}
bN:
	p = c
	l = d
	q = b
	o = g
	goto c
jK:
	if b == 0 {
		goto jL
	}
	td = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = td
	dK = 0
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if eN == 45 {
		goto jM
	}
	switch eN - 43 {
	case 0:
		goto jN
	default:
		i7 = b
		eP = eN
		Gk = dK
	case 5:
		goto jO
	}
jP:
	if uint32((eP-58)&255) < 246 {
		goto T
	}
	if eP&255 == 48 {
		goto jQ
	}
	Z = i7
	i9 = eP
jR:
	if 10 <= uint32((i9-48)&255) {
		H = dK
		goto k
	}
	Gl = base.I64_extend_i32_u(i9) & 15
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if 9 < uint32((tw-48)&255) {
		H = Gl
		goto k
	}
	Gm = Gl*10 + base.I64_extend_i32_u(tw)&15
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if 9 < uint32((tx-48)&255) {
		H = Gm
		goto k
	}
	Gn = Gm*10 + base.I64_extend_i32_u(tx)&15
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	if 9 < uint32((ty-48)&255) {
		H = Gn
		goto k
	}
	Go = Gn*10 + base.I64_extend_i32_u(ty)&15
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if 9 < uint32((tz-48)&255) {
		H = Go
		goto k
	}
	Gp = Go*10 + base.I64_extend_i32_u(tz)&15
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if 9 < uint32((tA-48)&255) {
		H = Gp
		goto k
	}
	Gq = Gp*10 + base.I64_extend_i32_u(tA)&15
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+6)))
	if 9 < uint32((tB-48)&255) {
		H = Gq
		goto k
	}
	Gr = Gq*10 + base.I64_extend_i32_u(tB)&15
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+7)))
	if 9 < uint32((tC-48)&255) {
		H = Gr
		goto k
	}
	Gs = Gr*10 + base.I64_extend_i32_u(tC)&15
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if 9 < uint32((tD-48)&255) {
		H = Gs
		goto k
	}
	Gt = Gs*10 + base.I64_extend_i32_u(tD)&15
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+9)))
	if 9 < uint32((tE-48)&255) {
		H = Gt
		goto k
	}
	Nn = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+10)))
	if uint32((Nn-48)&255) < 10 {
		goto T
	}
	H = Gt*10 + base.I64_extend_i32_u(tE)&15
k:
	if 2147483647 < H+Gk {
		goto T
	}
	if eN == 45 {
		goto jS
	}
	Gu = H
jT:
	tF = base.I32_wrap_i64(Gu)
jU:
	*(*int32)(unsafe.Add(a, uint32(c+520))) = tF
T:
	No = *(*int32)(unsafe.Add(a, uint32(y)+12))
	tG = *(*int32)(unsafe.Add(a, uint32(c)+520))
	*(*int32)(unsafe.Add(a, uint32(No)+80)) = tG
	Np = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn20391(m, Np, tG)
	a = m.M
	Nq = m.ExcPending
	if Nq != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
jV:
	sG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = sG
	if b == sG {
		goto bO
	}
	ca = 0
	dJ = 0
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if eK == 45 {
		goto jW
	}
	switch eK - 43 {
	case 0:
		goto jX
	default:
		iX = b
		eM = eK
		F9 = dJ
	case 5:
		goto jY
	}
jZ:
	if uint32((eM-58)&255) < 246 {
		cb = ca
		goto U
	}
	if eM&255 == 48 {
		goto j0
	}
	Y = iX
	iZ = eM
j1:
	if 10 <= uint32((iZ-48)&255) {
		G = dJ
		goto l
	}
	Ga = base.I64_extend_i32_u(iZ) & 15
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if 9 < uint32((sZ-48)&255) {
		G = Ga
		goto l
	}
	Gb = Ga*10 + base.I64_extend_i32_u(sZ)&15
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if 9 < uint32((s0-48)&255) {
		G = Gb
		goto l
	}
	Gc = Gb*10 + base.I64_extend_i32_u(s0)&15
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+3)))
	if 9 < uint32((s1-48)&255) {
		G = Gc
		goto l
	}
	Gd = Gc*10 + base.I64_extend_i32_u(s1)&15
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if 9 < uint32((s2-48)&255) {
		G = Gd
		goto l
	}
	Ge = Gd*10 + base.I64_extend_i32_u(s2)&15
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	if 9 < uint32((s3-48)&255) {
		G = Ge
		goto l
	}
	Gf = Ge*10 + base.I64_extend_i32_u(s3)&15
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+6)))
	if 9 < uint32((s4-48)&255) {
		G = Gf
		goto l
	}
	Gg = Gf*10 + base.I64_extend_i32_u(s4)&15
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+7)))
	if 9 < uint32((s5-48)&255) {
		G = Gg
		goto l
	}
	Gh = Gg*10 + base.I64_extend_i32_u(s5)&15
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if 9 < uint32((s6-48)&255) {
		G = Gh
		goto l
	}
	Gi = Gh*10 + base.I64_extend_i32_u(s6)&15
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+9)))
	if 9 < uint32((s7-48)&255) {
		G = Gi
		goto l
	}
	MS = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+10)))
	if uint32((MS-48)&255) < 10 {
		cb = ca
		goto U
	}
	G = Gi*10 + base.I64_extend_i32_u(s7)&15
l:
	if 2147483647 < G+F9 {
		cb = ca
		goto U
	}
	if eK == 45 {
		goto j2
	}
	Gj = G
j3:
	s8 = base.I32_wrap_i64(Gj)
j4:
	*(*int32)(unsafe.Add(a, uint32(c+520))) = s8
	cb = 1
U:
	if cb == 0 {
		goto bO
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if 0 < s9 {
		ta = s9
		goto j5
	}
bO:
	ta = 2147483647
j5:
	Fn20551(m, l0, 0, r)
	a = m.M
	MT = m.ExcPending
	if MT != 0 {
		goto a
	}
	MU = Fn20420(m, f, 73, ta, 1)
	a = m.M
	MV = m.ExcPending
	if MV != 0 {
		goto a
	}
	tb = Fn20553(m, f, 64, r)
	a = m.M
	MW = m.ExcPending
	if MW != 0 {
		goto a
	}
	MX = Fn20553(m, f, 86, 1)
	a = m.M
	MY = m.ExcPending
	if MY != 0 {
		goto a
	}
	MZ = Fn20420(m, f, 88, 1, -1)
	a = m.M
	M0 = m.ExcPending
	if M0 != 0 {
		goto a
	}
	M1 = Fn20420(m, f, 61, 1, tb)
	a = m.M
	M2 = m.ExcPending
	if M2 != 0 {
		goto a
	}
	M3 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	M4 = *(*int32)(unsafe.Add(a, uint32(f)))
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(M4)+87)))
	if M5 != 0 {
		goto j6
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	tc = M6 + tb*20
j7:
	*(*int32)(unsafe.Add(a, uint32(tc)+8)) = M3
	i = c
	h = d
	j = b
	k = g
	goto b
j8:
	eD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if b == 0 {
		goto j9
	}
	L6 = m.G0
	cI = L6 - 16
	m.G0 = cI
	eE = 0
ka:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(eE+b))))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[283]))))
	if iD == r2 {
		goto kb
	}
	L7 = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+uint32(_consts[212]))))
	L9 = int32(*(*uint8)(unsafe.Add(a, uint32(r2)+uint32(_consts[212]))))
	if L7 == L9 {
		goto bP
	}
	eF = 0
kc:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(eF+b))))
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[275]))))
	if iE == r3 {
		goto kd
	}
	Ma = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+uint32(_consts[212]))))
	Mb = int32(*(*uint8)(unsafe.Add(a, uint32(r3)+uint32(_consts[212]))))
	if Ma == Mb {
		goto bQ
	}
	eG = 0
ke:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(eG+b))))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[284]))))
	if iF == r4 {
		goto kf
	}
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+uint32(_consts[212]))))
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(r4)+uint32(_consts[212]))))
	if Mc != Md {
		goto kg
	}
kh:
	eG = eG + 1
	goto ke
ki:
	LN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(LO)))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = -2
	if b == 0 {
		goto il
	}
	rV = c + 520
	FS = 0
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if LP != 48 {
		goto bR
	}
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if LQ|32 != 120 {
		goto bR
	}
	ix = 1
kj:
	rW = 1
	eC = ix + rW
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b+ix+rW))))
	if iy == 48 {
		ix = eC
		goto kj
	}
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+uint32(_consts[264]))))
	if LR&8 == 0 {
		goto kk
	}
	iz = iy
	iA = eC
	FT = FS
kl:
	iB = 1
	FU = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(iz<<(uint(iB)%32)))>>7)&9+iz)&15) | FT<<4
	rX = iA + iB
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(b+iA+iB))))
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(rY)+uint32(_consts[264]))))
	if LS&8 != 0 {
		iz = rY
		iA = rX
		FT = FU
		goto kl
	}
	rZ = rX
	FV = FU
km:
	*(*int64)(unsafe.Add(a, uint32(rV))) = FV
	if 16 < rZ-eC {
		goto bS
	}
kn:
	FW = *(*int64)(unsafe.Add(a, uint32(c)+520))
	o2 = FW | FW>>63
	*(*int64)(unsafe.Add(a, uint32(iw)+176)) = o2
	r1 = *(*int32)(unsafe.Add(a, uint32(iw)+232))
	if r1 != 0 {
		goto ko
	}
kp:
	Fn20676(m, f, o2)
	a = m.M
	LW = m.ExcPending
	if LW != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
kq:
	if b == 0 {
		goto aM
	}
	K9 = Fn28022(m, b)
	a = m.M
	P = K9 & 1073741823
	if b == 0 {
		goto kr
	}
	if 0 < P {
		goto ks
	}
kt:
	ik = 0
bT:
	if ik == 0 {
		goto ku
	}
	if b == 0 {
		goto kv
	}
	if 0 < P {
		goto kw
	}
kx:
	im = 0
bU:
	if im == 0 {
		goto ky
	}
	if b == 0 {
		goto kz
	}
	if 0 < P {
		goto kA
	}
kB:
	io = 0
bV:
	if io != 0 {
		goto kC
	}
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	if Ly&16 != 0 {
		goto aM
	}
	bd = 2
	be = r
E:
	iv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 0 < iv {
		goto kD
	}
kE:
	rU = 1
	LL = Fn20420(m, f, 86, rU, rU)
	a = m.M
	LM = m.ExcPending
	if LM != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
kF:
	q9 = 0
	ra = -1
	if b == q9 {
		ig = ra
		goto aN
	}
	em = q9
kG:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(em+b))))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[285]))))
	if id == rb {
		goto kH
	}
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[212]))))
	KV = int32(*(*uint8)(unsafe.Add(a, uint32(rb)+uint32(_consts[212]))))
	if KU == KV {
		goto bW
	}
	en = 0
kI:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(en+b))))
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[286]))))
	if ie == rc {
		goto kJ
	}
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+uint32(_consts[212]))))
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(rc)+uint32(_consts[212]))))
	if KW != KX {
		ig = ra
		goto aN
	}
kK:
	en = en + 1
	goto kI
kL:
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = 0
	Fn20549(m, l0, r)
	a = m.M
	KD = m.ExcPending
	if KD != 0 {
		goto a
	}
	KE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ej = KE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ej
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if KF&223 == 80 {
		goto kM
	}
	ek = 0
	if b == ek {
		el = ek
		goto aO
	}
	q1 = c + 520
	FM = 0
	KI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if KI != 48 {
		goto bX
	}
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if KJ|32 != 120 {
		goto bX
	}
	h7 = 1
kN:
	q2 = 1
	cG = h7 + q2
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+h7+q2))))
	if h8 == 48 {
		h7 = cG
		goto kN
	}
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+uint32(_consts[264]))))
	if KK&8 == 0 {
		goto kO
	}
	h9 = h8
	ia = cG
	FN = FM
kP:
	ib = 1
	FO = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(h9<<(uint(ib)%32)))>>7)&9+h9)&15) | FN<<4
	ic = ia + ib
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+ia+ib))))
	KL = int32(*(*uint8)(unsafe.Add(a, uint32(q3)+uint32(_consts[264]))))
	if KL&8 != 0 {
		h9 = q3
		ia = ic
		FN = FO
		goto kP
	}
	q4 = ic
	FP = FO
	q5 = b + ic
kQ:
	*(*int64)(unsafe.Add(a, uint32(q1))) = FP
	if 16 < q4-cG {
		q7 = 2
		goto bY
	}
	KM = int32(*(*uint8)(unsafe.Add(a, uint32(q5))))
	q8 = base.B2i32(KM != 0)
kR:
	if q8 != 0 {
		el = ek
		goto aO
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(c)+520))
	if o1 < 0 {
		el = ek
		goto aO
	}
	FQ = 4294967294
	if uint64(FQ) <= uint64(o1) {
		goto kS
	}
	FR = o1
kT:
	el = base.I32_wrap_i64(FR)
aO:
	KQ = Fn20421(m, f, 181, r, ej, el)
	a = m.M
	KR = m.ExcPending
	if KR != 0 {
		goto a
	}
kU:
	KS = Fn20420(m, f, 86, ej, 1)
	a = m.M
	KT = m.ExcPending
	if KT != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
kV:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if b != 0 {
		goto kW
	}
	if b9 == 0 {
		goto kX
	}
	qY = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	Ky = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(qY)+4)) = Ky
	Kz = int32(*(*uint16)(unsafe.Add(a, uint32(qY)+24)))
	q0 = Kz
kY:
	Fn20676(m, f, base.I64_extend_i32_u(int32(uint32(q0)>>2)&3))
	a = m.M
	KC = m.ExcPending
	if KC != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
kZ:
	hJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if b == 0 {
		goto k0
	}
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = qf
	dH = 0
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if eb == 45 {
		goto k1
	}
	switch eb - 43 {
	case 0:
		goto k2
	default:
		hR = b
		ed = eb
		FB = dH
	case 5:
		goto k3
	}
k4:
	if uint32((ed-58)&255) < 246 {
		goto V
	}
	if ed&255 == 48 {
		goto k5
	}
	W = hR
	hT = ed
k6:
	if 10 <= uint32((hT-48)&255) {
		E = dH
		goto m
	}
	FC = base.I64_extend_i32_u(hT) & 15
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if 9 < uint32((qy-48)&255) {
		E = FC
		goto m
	}
	FD = FC*10 + base.I64_extend_i32_u(qy)&15
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	if 9 < uint32((qz-48)&255) {
		E = FD
		goto m
	}
	FE = FD*10 + base.I64_extend_i32_u(qz)&15
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	if 9 < uint32((qA-48)&255) {
		E = FE
		goto m
	}
	FF = FE*10 + base.I64_extend_i32_u(qA)&15
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if 9 < uint32((qB-48)&255) {
		E = FF
		goto m
	}
	FG = FF*10 + base.I64_extend_i32_u(qB)&15
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	if 9 < uint32((qC-48)&255) {
		E = FG
		goto m
	}
	FH = FG*10 + base.I64_extend_i32_u(qC)&15
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+6)))
	if 9 < uint32((qD-48)&255) {
		E = FH
		goto m
	}
	FI = FH*10 + base.I64_extend_i32_u(qD)&15
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+7)))
	if 9 < uint32((qE-48)&255) {
		E = FI
		goto m
	}
	FJ = FI*10 + base.I64_extend_i32_u(qE)&15
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if 9 < uint32((qF-48)&255) {
		E = FJ
		goto m
	}
	FK = FJ*10 + base.I64_extend_i32_u(qF)&15
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	if 9 < uint32((qG-48)&255) {
		E = FK
		goto m
	}
	J5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+10)))
	if uint32((J5-48)&255) < 10 {
		goto V
	}
	E = FK*10 + base.I64_extend_i32_u(qG)&15
m:
	if 2147483647 < E+FB {
		goto V
	}
	if eb == 45 {
		goto k7
	}
	FL = E
k8:
	qH = base.I32_wrap_i64(FL)
k9:
	*(*int32)(unsafe.Add(a, uint32(c+520))) = qH
V:
	qI = *(*int32)(unsafe.Add(a, uint32(c)+520))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = qI
	qJ = 0
	J6 = Fn20006(m, hJ, qI, qJ, qJ)
	a = m.M
	J7 = m.ExcPending
	if J7 != 0 {
		goto a
	}
	if J6 != 7 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	Fn20074(m, d)
	a = m.M
	J8 = m.ExcPending
	if J8 != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
la:
	pI = 1
	pJ = pI << (uint(r) % 32)
	Jl = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = int32(int64(pJ) | int64(Jl))
	if r == pI {
		goto bZ
	}
	Jm = *(*int32)(unsafe.Add(a, uint32(f)))
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+16))
	Jo = *(*int32)(unsafe.Add(a, uint32(Jn+r<<4)+4))
	Jp = int32(*(*uint8)(unsafe.Add(a, uint32(Jo)+9)))
	if Jp == 0 {
		goto bZ
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = int32(int64(Jq) | int64(pJ))
bZ:
	if b == 0 {
		goto lb
	}
	pK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = pK
	dG = 0
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d6 == 45 {
		goto lc
	}
	switch d6 - 43 {
	case 0:
		goto ld
	default:
		hF = b
		d8 = d6
		Fq = dG
	case 5:
		goto le
	}
lf:
	if uint32((d8-58)&255) < 246 {
		goto W
	}
	if d8&255 == 48 {
		goto lg
	}
	V = hF
	hH = d8
lh:
	if 10 <= uint32((hH-48)&255) {
		D = dG
		goto n
	}
	Fr = base.I64_extend_i32_u(hH) & 15
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if 9 < uint32((p3-48)&255) {
		D = Fr
		goto n
	}
	Fs = Fr*10 + base.I64_extend_i32_u(p3)&15
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	if 9 < uint32((p4-48)&255) {
		D = Fs
		goto n
	}
	Ft = Fs*10 + base.I64_extend_i32_u(p4)&15
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	if 9 < uint32((p5-48)&255) {
		D = Ft
		goto n
	}
	Fu = Ft*10 + base.I64_extend_i32_u(p5)&15
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if 9 < uint32((p6-48)&255) {
		D = Fu
		goto n
	}
	Fv = Fu*10 + base.I64_extend_i32_u(p6)&15
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+5)))
	if 9 < uint32((p7-48)&255) {
		D = Fv
		goto n
	}
	Fw = Fv*10 + base.I64_extend_i32_u(p7)&15
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+6)))
	if 9 < uint32((p8-48)&255) {
		D = Fw
		goto n
	}
	Fx = Fw*10 + base.I64_extend_i32_u(p8)&15
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+7)))
	if 9 < uint32((p9-48)&255) {
		D = Fx
		goto n
	}
	Fy = Fx*10 + base.I64_extend_i32_u(p9)&15
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if 9 < uint32((qa-48)&255) {
		D = Fy
		goto n
	}
	Fz = Fy*10 + base.I64_extend_i32_u(qa)&15
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	if 9 < uint32((qb-48)&255) {
		D = Fz
		goto n
	}
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(V)+10)))
	if uint32((JH-48)&255) < 10 {
		goto W
	}
	D = Fz*10 + base.I64_extend_i32_u(qb)&15
n:
	if 2147483647 < D+Fq {
		goto W
	}
	if d6 == 45 {
		goto li
	}
	FA = D
lj:
	qc = base.I32_wrap_i64(FA)
lk:
	*(*int32)(unsafe.Add(a, uint32(c+520))) = qc
W:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	Fn20551(m, l0, 0, r)
	a = m.M
	JI = m.ExcPending
	if JI != 0 {
		goto a
	}
	hI = 0
	qd = hI - d9
	if base.B2i32(qd < hI)^base.B2i32(hI < d9) != 0 {
		goto ll
	}
	qe = qd
lm:
	if d9 < 0 {
		goto ln
	}
	ea = d9
lo:
	JJ = Fn20421(m, f, 102, r, 3, ea)
	a = m.M
	JK = m.ExcPending
	if JK != 0 {
		goto a
	}
	JL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(JL)+80)) = ea
	JM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn20391(m, JM, ea)
	a = m.M
	JN = m.ExcPending
	if JN != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
dH:
	Jk = base.B2i32(d5 < 0)
	if d5 < 0 {
		goto lp
	}
	hv = d3 + 1
lq:
	if d5 < 0 {
		goto lr
	}
	hw = hr
ls:
	if hw < hv {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	hr = hw
	hs = hv
	goto dE
dG:
	if ht != 0 {
		goto dI
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[287]))))
	if hu&1 != 0 {
		goto lt
	}
lu:
	if hu&2 != 0 {
		goto b0
	}
	if b != 0 {
		goto lv
	}
	pH = 0
lw:
	if pH != 0 {
		goto b0
	}
	Fn20675(m, f, pF)
	a = m.M
	Jg = m.ExcPending
	if Jg != 0 {
		goto a
	}
b0:
	Jh = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[288]))))
	switch Jh - 1 {
	case 0:
		goto ie
	case 1:
		goto gk
	case 2:
		goto j8
	case 3:
		goto iO
	default:
		goto hs
	case 5:
		goto jK
	case 6:
		goto jo
	case 7:
		goto eE
	case 8:
		goto ee
	case 9:
		goto gv
	case 11:
		goto ea
	case 12:
		goto la
	case 13:
		goto f6
	case 14:
		goto eA
	case 15:
		goto et
	case 16:
		goto eg
	case 17:
		goto hY
	case 18:
		goto jV
	case 19:
		goto d0
	case 20:
		goto d5
	case 21:
		goto eN
	case 22:
		goto kq
	case 23:
		goto ki
	case 25:
		goto kF
	case 26:
		goto kL
	case 27:
		goto jn
	case 28:
		goto ep
	case 29:
		goto g3
	case 30:
		goto kZ
	case 31:
		goto er
	case 32:
		goto kV
	case 33:
		goto g0
	case 34:
		goto hK
	case 35:
		goto i1
	case 36:
		goto ir
	case 37:
		goto im
	case 38:
		goto jg
	case 39:
		goto jc
	case 40:
		goto h8
	case 41:
		goto gL
	case 42:
		goto gz
	}
lt:
	Je = Fn20422(m, l0)
	a = m.M
	Jf = m.ExcPending
	if Jf != 0 {
		goto a
	}
	if Je != 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	goto lu
lv:
	pH = hu & 4
	goto lw
lp:
	hv = hs
	goto lq
lr:
	hw = d3 - 1
	goto ls
lb:
	Jr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Jr + 2
	hx = Fn20129(m, f, 9, 23786624)
	a = m.M
	Js = m.ExcPending
	if Js != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(hx)+124)) = -2000
	*(*int32)(unsafe.Add(a, uint32(hx)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(hx)+4)) = r
	i = c
	h = d
	j = b
	k = g
	goto b
ah:
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	hF = cC
	d8 = JG
	Fq = gY
	goto lf
lc:
	cC = b + 1
	gY = -1
	goto ah
ld:
	cC = b + 1
	gY = dG
	goto ah
le:
	Jt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Jt|32 != 120 {
		cC = b
		gY = dG
		goto ah
	}
	Ju = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Jv = int32(*(*uint8)(unsafe.Add(a, uint32(Ju)+uint32(_consts[264]))))
	if Jv&8 == 0 {
		cC = b
		gY = dG
		goto ah
	}
	al = b
lx:
	pL = al + 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(al+2))))
	if d7 == 48 {
		al = pL
		goto lx
	}
	pM = 0
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[264]))))
	if Jw&8 == pM {
		aC = pM
		aD = pK
		goto r
	}
	pN = 1
	pO = (int32(uint32(base.I32_extend8_s(d7<<(uint(pN)%32)))>>7)&9 + d7) & 15
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	Jx = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[264]))))
	if Jx&8 == 0 {
		aC = pO
		aD = pN
		goto r
	}
	pP = 4
	pQ = (int32(uint32(base.I32_extend8_s(hy<<1))>>7)&9+hy)&15 | pO<<(uint(pP)%32)
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(al+pP))))
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[264]))))
	if Jy&8 == 0 {
		goto ly
	}
	pR = (int32(uint32(base.I32_extend8_s(hz<<1))>>7)&9+hz)&15 | pQ<<4
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(al+5))))
	Jz = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+uint32(_consts[264]))))
	if Jz&8 == 0 {
		aC = pR
		aD = 3
		goto r
	}
	pS = 4
	pT = (int32(uint32(base.I32_extend8_s(hA<<1))>>7)&9+hA)&15 | pR<<(uint(pS)%32)
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(al+6))))
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[264]))))
	if JA&8 == 0 {
		aC = pT
		aD = pS
		goto r
	}
	pU = 7
	pV = (int32(uint32(base.I32_extend8_s(hB<<1))>>(uint(pU)%32))&9+hB)&15 | pT<<4
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(al+pU))))
	JB = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[264]))))
	if JB&8 == 0 {
		goto lz
	}
	pW = (int32(uint32(base.I32_extend8_s(hC<<1))>>7)&9+hC)&15 | pV<<4
	Ff = 8
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(al+Ff))))
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+uint32(_consts[264]))))
	if JC&Ff == 0 {
		aC = pW
		aD = 6
		goto r
	}
	pX = 7
	pY = 9
	pZ = (int32(uint32(base.I32_extend8_s(hD<<1))>>(uint(pX)%32))&pY+hD)&15 | pW<<4
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(al+pY))))
	JD = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[264]))))
	if JD&8 == 0 {
		aC = pZ
		aD = pX
		goto r
	}
	p0 = pZ << 4
	if p0 < 0 {
		goto W
	}
	aC = p0 | (int32(uint32(base.I32_extend8_s(hE<<1))>>7)&9+hE)&15
	aD = 8
r:
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(pL+aD+1))))
	JF = int32(*(*uint8)(unsafe.Add(a, uint32(JE)+uint32(_consts[264]))))
	if JF&8 == 0 {
		qc = aC
		goto lk
	}
	goto W
ly:
	aC = pQ
	aD = 2
	goto r
lz:
	aC = pV
	aD = 5
	goto r
lg:
	p1 = hF
lA:
	hG = p1 + 1
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	if p2 == 48 {
		p1 = hG
		goto lA
	}
	V = hG
	hH = p2
	goto lh
li:
	FA = 0 - D
	goto lj
ll:
	qe = 2147483647
	goto lm
ln:
	ea = qe
	goto lo
k0:
	if hJ == 0 {
		goto lB
	}
	JP = *(*int32)(unsafe.Add(a, uint32(hJ)+4))
	afX = int64(*(*int32)(unsafe.Add(a, uint32(JP)+36)))
	Fn20676(m, f, afX)
	a = m.M
	JQ = m.ExcPending
	if JQ != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
lB:
	Fn20676(m, f, 0)
	a = m.M
	JO = m.ExcPending
	if JO != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
ai:
	J4 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	hR = cD
	ed = J4
	FB = gZ
	goto k4
k1:
	cD = b + 1
	gZ = -1
	goto ai
k2:
	cD = b + 1
	gZ = dH
	goto ai
k3:
	JR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if JR|32 != 120 {
		cD = b
		gZ = dH
		goto ai
	}
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	JT = int32(*(*uint8)(unsafe.Add(a, uint32(JS)+uint32(_consts[264]))))
	if JT&8 == 0 {
		cD = b
		gZ = dH
		goto ai
	}
	am = b
lC:
	qg = am + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(am+2))))
	if ec == 48 {
		am = qg
		goto lC
	}
	qh = 0
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+uint32(_consts[264]))))
	if JU&8 == qh {
		aE = qh
		aF = qf
		goto s
	}
	qi = 1
	qj = (int32(uint32(base.I32_extend8_s(ec<<(uint(qi)%32)))>>7)&9 + ec) & 15
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(am+3))))
	JV = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[264]))))
	if JV&8 == 0 {
		aE = qj
		aF = qi
		goto s
	}
	qk = 4
	ql = (int32(uint32(base.I32_extend8_s(hK<<1))>>7)&9+hK)&15 | qj<<(uint(qk)%32)
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(am+qk))))
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[264]))))
	if JW&8 == 0 {
		goto lD
	}
	qm = (int32(uint32(base.I32_extend8_s(hL<<1))>>7)&9+hL)&15 | ql<<4
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(am+5))))
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+uint32(_consts[264]))))
	if JX&8 == 0 {
		aE = qm
		aF = 3
		goto s
	}
	qn = 4
	qo = (int32(uint32(base.I32_extend8_s(hM<<1))>>7)&9+hM)&15 | qm<<(uint(qn)%32)
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(am+6))))
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(hN)+uint32(_consts[264]))))
	if JY&8 == 0 {
		aE = qo
		aF = qn
		goto s
	}
	qp = 7
	qq = (int32(uint32(base.I32_extend8_s(hN<<1))>>(uint(qp)%32))&9+hN)&15 | qo<<4
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(am+qp))))
	JZ = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+uint32(_consts[264]))))
	if JZ&8 == 0 {
		goto lE
	}
	qr = (int32(uint32(base.I32_extend8_s(hO<<1))>>7)&9+hO)&15 | qq<<4
	Fg = 8
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(am+Fg))))
	J0 = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+uint32(_consts[264]))))
	if J0&Fg == 0 {
		aE = qr
		aF = 6
		goto s
	}
	qs = 7
	qt = 9
	qu = (int32(uint32(base.I32_extend8_s(hP<<1))>>(uint(qs)%32))&qt+hP)&15 | qr<<4
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(am+qt))))
	J1 = int32(*(*uint8)(unsafe.Add(a, uint32(hQ)+uint32(_consts[264]))))
	if J1&8 == 0 {
		aE = qu
		aF = qs
		goto s
	}
	qv = qu << 4
	if qv < 0 {
		goto V
	}
	aE = qv | (int32(uint32(base.I32_extend8_s(hQ<<1))>>7)&9+hQ)&15
	aF = 8
s:
	J2 = int32(*(*uint8)(unsafe.Add(a, uint32(qg+aF+1))))
	J3 = int32(*(*uint8)(unsafe.Add(a, uint32(J2)+uint32(_consts[264]))))
	if J3&8 == 0 {
		qH = aE
		goto k9
	}
	goto V
lD:
	aE = ql
	aF = 2
	goto s
lE:
	aE = qq
	aF = 5
	goto s
k5:
	qw = hR
lF:
	hS = qw + 1
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(hS))))
	if qx == 48 {
		qw = hS
		goto lF
	}
	W = hS
	hT = qx
	goto k6
k7:
	FL = 0 - E
	goto k8
lG:
	h6 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	KA = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = KA
	KB = int32(*(*uint16)(unsafe.Add(a, uint32(h6)+24)))
	qZ = KB&-13 | cF
	*(*uint16)(unsafe.Add(a, uint32(h6)+24)) = uint16(qZ)
	q0 = qZ
	goto kY
kW:
	ee = 0
lH:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(ee+b))))
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[289]))))
	if hU == qK {
		goto lI
	}
	J9 = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+uint32(_consts[212]))))
	Ka = int32(*(*uint8)(unsafe.Add(a, uint32(qK)+uint32(_consts[212]))))
	if J9 != Ka {
		goto lJ
	}
lK:
	ee = ee + 1
	goto lH
b1:
	Km = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Km != 0 {
		goto aj
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eh <= 0 {
		goto aj
	}
	qU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qV = 0
	if eh != 1 {
		goto lL
	}
	qX = qV
lM:
	h4 = *(*int32)(unsafe.Add(a, uint32(qU+qX<<4)+4))
	if h4 == 0 {
		goto aj
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	Kt = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5)+4)) = Kt
	Ku = int32(*(*uint16)(unsafe.Add(a, uint32(h5)+24)))
	Kv = Ku&65523 | cF
	*(*uint16)(unsafe.Add(a, uint32(h5)+24)) = uint16(Kv)
aj:
	if b9 != 0 {
		goto lG
	}
	Fn20676(m, f, 0)
	a = m.M
	Kw = m.ExcPending
	if Kw != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
lJ:
	hV = 0
	Kb = m.G0
	cE = Kb - 16
	m.G0 = cE
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 246 <= uint32((Kc-58)&255) {
		goto lN
	}
	Kf = Fn28022(m, b)
	a = m.M
	hW = Kf & 1073741823
	bH = hV
lO:
	Kg = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[269]))))
	if hW != Kg {
		goto aP
	}
	if hW != 0 {
		goto lP
	}
lQ:
	if uint32(bH) <= 5 {
		goto b2
	}
aP:
	qS = bH + 1
	if qS != 8 {
		bH = qS
		goto lO
	}
	hY = hV
b3:
	m.G0 = cE + 16
	if hY&255 != 0 {
		goto lR
	}
	qT = hV
lS:
	cF = qT
	goto b1
lI:
	if hU != 0 {
		goto lK
	}
	cF = 8
	goto b1
lN:
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = 0
	Kd = Fn20106(m, b, cE+12)
	a = m.M
	Ke = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	hY = Ke
	goto b3
b2:
	Kl = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[280]))))
	hY = Kl
	goto b3
b4:
	if qQ != qR {
		goto aP
	}
	if 0|base.B2i32(uint32(bH) < 6) == 0 {
		goto aP
	}
	goto b2
lT:
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	Kk = int32(*(*uint8)(unsafe.Add(a, uint32(Kj)+uint32(_consts[212]))))
	qQ = 0
	qR = Kk
	goto b4
lP:
	Kh = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[290]))))
	ef = b
	hX = Kh + 23786848
	qL = hW + 1
lU:
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	if qM == 0 {
		goto lT
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(qM)+uint32(_consts[212]))))
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(Ki)+uint32(_consts[212]))))
	if qN != qO {
		qQ = qN
		qR = qO
		goto b4
	}
	eg = 1
	qP = qL - eg
	if uint32(eg) < uint32(qP) {
		ef = ef + eg
		hX = hX + eg
		qL = qP
		goto lU
	}
	goto lQ
lR:
	qT = 4
	goto lS
lL:
	qW = qV
	ei = qU + 20
lV:
	hZ = *(*int32)(unsafe.Add(a, uint32(ei-16)))
	if hZ != 0 {
		goto lW
	}
lX:
	h1 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if h1 != 0 {
		goto lY
	}
lZ:
	h3 = qW + 2
	if eh&2147483646 != h3 {
		qW = h3
		ei = ei + 32
		goto lV
	}
	if eh&1 == 0 {
		goto aj
	}
	qX = h3
	goto lM
lW:
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	Kn = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0)+4)) = Kn
	Ko = int32(*(*uint16)(unsafe.Add(a, uint32(h0)+24)))
	Kp = Ko&65523 | cF
	*(*uint16)(unsafe.Add(a, uint32(h0)+24)) = uint16(Kp)
	goto lX
lY:
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	Kq = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = Kq
	Kr = int32(*(*uint16)(unsafe.Add(a, uint32(h2)+24)))
	Ks = Kr&65523 | cF
	*(*uint16)(unsafe.Add(a, uint32(h2)+24)) = uint16(Ks)
	goto lZ
kX:
	Fn20676(m, f, 0)
	a = m.M
	Kx = m.ExcPending
	if Kx != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
kM:
	KG = Fn20420(m, f, 180, r, ej)
	a = m.M
	KH = m.ExcPending
	if KH != 0 {
		goto a
	}
	goto kU
bY:
	q8 = q7
	goto kR
bX:
	KN = Fn28029(m, b, 9160106)
	a = m.M
	q6 = KN & 1073741823
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(b+q6))))
	KP = Fn20109(m, b, q1, q6+base.B2i32(KO != 0), 1)
	a = m.M
	q7 = KP
	goto bY
kO:
	q4 = cG
	FP = FM
	q5 = b + cG
	goto kQ
kS:
	FR = FQ
	goto kT
b5:
	rd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if rd != 0 {
		goto b6
	}
	if bI != -1 {
		goto b6
	}
	rj = d + 89
l0:
	K7 = int32(*(*uint8)(unsafe.Add(a, uint32(rj))))
	if K7 == 1 {
		goto l1
	}
	rk = 8718890
l2:
	Fn20674(m, f, rk)
	a = m.M
	K8 = m.ExcPending
	if K8 != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
aN:
	bI = ig
	goto b5
bW:
	em = em + 1
	goto kG
kH:
	if id != 0 {
		goto bW
	}
	ig = 1
	goto aN
kJ:
	if ie != 0 {
		goto kK
	}
	bI = 0
	goto b5
b6:
	if rd == 0 {
		goto l3
	}
l4:
	K3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	K4 = *(*int32)(unsafe.Add(a, uint32(K3)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(K4)))
	if bI < 0 {
		goto aQ
	}
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+12)))
	if K5 != 0 {
		goto aQ
	}
	ri = *(*int32)(unsafe.Add(a, uint32(eo)+232))
	if ri != 0 {
		goto l5
	}
l6:
	*(*uint8)(unsafe.Add(a, uint32(eo)+4)) = uint8(bI)
aQ:
	rj = eo + 4
	goto l0
l3:
	re = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if re <= 2 {
		goto b7
	}
	if bI < 0 {
		goto b7
	}
	KY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	rf = re - 2
	ih = KY + 36
l7:
	KZ = *(*int32)(unsafe.Add(a, uint32(ih)))
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(K0)))
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+12)))
	if K1 != 0 {
		goto b8
	}
	rg = *(*int32)(unsafe.Add(a, uint32(ii)+232))
	if rg != 0 {
		goto l8
	}
l9:
	*(*uint8)(unsafe.Add(a, uint32(ii)+4)) = uint8(bI)
b8:
	rh = rf - 1
	if rh != 0 {
		rf = rh
		ih = ih + 16
		goto l7
	}
b7:
	*(*uint8)(unsafe.Add(a, uint32(d)+89)) = uint8(bI)
	goto l4
l8:
	K2 = int32(*(*uint8)(unsafe.Add(a, uint32(rg)+43)))
	if K2 == 2 {
		goto b8
	}
	goto l9
l5:
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(ri)+43)))
	if K6 == 2 {
		goto aQ
	}
	goto l6
l1:
	rk = 8778426
	goto l2
aM:
	rP = -1
	Lz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Lz != 0 {
		bd = rP
		be = r
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	bd = rP
	be = 0
	goto E
kr:
	ik = -1
	goto bT
b9:
	Lc = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(Lc)+uint32(_consts[212]))))
	ik = rp - Ld
	goto bT
ks:
	ij = b
	ep = 8788485
	rl = P + 1
ma:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	if rm == 0 {
		goto mb
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(rm)+uint32(_consts[212]))))
	La = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(La)+uint32(_consts[212]))))
	if rn != Lb {
		rp = rn
		goto b9
	}
	eq = 1
	ro = rl - eq
	if uint32(eq) < uint32(ro) {
		ij = ij + eq
		ep = ep + eq
		rl = ro
		goto ma
	}
	goto kt
mb:
	rp = 0
	goto b9
ku:
	bd = 0
	be = r
	goto E
kv:
	im = -1
	goto bU
ca:
	Lg = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	Lh = int32(*(*uint8)(unsafe.Add(a, uint32(Lg)+uint32(_consts[212]))))
	im = ru - Lh
	goto bU
kw:
	il = b
	er = 8441121
	rq = P + 1
mc:
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(il))))
	if rr == 0 {
		goto md
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(rr)+uint32(_consts[212]))))
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	Lf = int32(*(*uint8)(unsafe.Add(a, uint32(Le)+uint32(_consts[212]))))
	if rs != Lf {
		ru = rs
		goto ca
	}
	es = 1
	rt = rq - es
	if uint32(es) < uint32(rt) {
		il = il + es
		er = er + es
		rq = rt
		goto mc
	}
	goto kx
md:
	ru = 0
	goto ca
ky:
	bd = 1
	be = r
	goto E
kz:
	io = -1
	goto bV
cb:
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(Lk)+uint32(_consts[212]))))
	io = rz - Ll
	goto bV
kA:
	in = b
	et = 8771463
	rv = P + 1
me:
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	if rw == 0 {
		goto mf
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(rw)+uint32(_consts[212]))))
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	Lj = int32(*(*uint8)(unsafe.Add(a, uint32(Li)+uint32(_consts[212]))))
	if rx != Lj {
		rz = rx
		goto cb
	}
	eu = 1
	ry = rv - eu
	if uint32(eu) < uint32(ry) {
		in = in + eu
		et = et + eu
		rv = ry
		goto me
	}
	goto kB
mf:
	rz = 0
	goto cb
kC:
	if b == 0 {
		goto mg
	}
	if 0 < P {
		goto mh
	}
mi:
	iq = 0
cc:
	if iq == 0 {
		goto mj
	}
	if b == 0 {
		goto mk
	}
	if 0 < P {
		goto ml
	}
mm:
	is = 0
cd:
	if is == 0 {
		goto mn
	}
	if b == 0 {
		goto mo
	}
	if 0 < P {
		goto mp
	}
mq:
	iu = 0
ce:
	if iu != 0 {
		goto aM
	}
	bd = 5
	be = r
	goto E
mg:
	iq = -1
	goto cc
cf:
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(Lo)+uint32(_consts[212]))))
	iq = rE - Lp
	goto cc
mh:
	ip = b
	ev = 8794107
	rA = P + 1
mr:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	if rB == 0 {
		goto ms
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(rB)+uint32(_consts[212]))))
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	Ln = int32(*(*uint8)(unsafe.Add(a, uint32(Lm)+uint32(_consts[212]))))
	if rC != Ln {
		rE = rC
		goto cf
	}
	ew = 1
	rD = rA - ew
	if uint32(ew) < uint32(rD) {
		ip = ip + ew
		ev = ev + ew
		rA = rD
		goto mr
	}
	goto mi
ms:
	rE = 0
	goto cf
mj:
	bd = 3
	be = r
	goto E
mk:
	is = -1
	goto cd
cg:
	Ls = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(Ls)+uint32(_consts[212]))))
	is = rJ - Lt
	goto cd
ml:
	ir = b
	ex = 8397549
	rF = P + 1
mt:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	if rG == 0 {
		goto mu
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(rG)+uint32(_consts[212]))))
	Lq = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	Lr = int32(*(*uint8)(unsafe.Add(a, uint32(Lq)+uint32(_consts[212]))))
	if rH != Lr {
		rJ = rH
		goto cg
	}
	ey = 1
	rI = rF - ey
	if uint32(ey) < uint32(rI) {
		ir = ir + ey
		ex = ex + ey
		rF = rI
		goto mt
	}
	goto mm
mu:
	rJ = 0
	goto cg
mn:
	bd = 4
	be = r
	goto E
mo:
	iu = -1
	goto ce
ch:
	Lw = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(Lw)+uint32(_consts[212]))))
	iu = rO - Lx
	goto ce
mp:
	it = b
	ez = 8715981
	rK = P + 1
mv:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	if rL == 0 {
		goto mw
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(rL)+uint32(_consts[212]))))
	Lu = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(Lu)+uint32(_consts[212]))))
	if rM != Lv {
		rO = rM
		goto ch
	}
	eA = 1
	rN = rK - eA
	if uint32(eA) < uint32(rN) {
		it = it + eA
		ez = ez + eA
		rK = rN
		goto mv
	}
	goto mq
mw:
	rO = 0
	goto ch
kD:
	eB = iv<<4 - 12
	cH = iv + 1
mx:
	LA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	LB = *(*int32)(unsafe.Add(a, uint32(LA+eB)))
	if LB == 0 {
		goto ci
	}
	if cH+(0-be) != 2 {
		goto my
	}
mz:
	rQ = cH - 2
	rR = int32(1) << (uint(rQ) % 32)
	LD = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = int32(int64(rR) | int64(LD))
	if cH == 3 {
		goto cj
	}
	LE = *(*int32)(unsafe.Add(a, uint32(f)))
	LF = *(*int32)(unsafe.Add(a, uint32(LE)+16))
	LG = *(*int32)(unsafe.Add(a, uint32(LF+eB)))
	LH = int32(*(*uint8)(unsafe.Add(a, uint32(LG)+9)))
	if LH == 0 {
		goto cj
	}
	LI = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = int32(int64(LI) | int64(rR))
cj:
	LJ = Fn20421(m, f, 4, rQ, 1, bd)
	a = m.M
	LK = m.ExcPending
	if LK != 0 {
		goto a
	}
ci:
	rS = 1
	rT = cH - rS
	if uint32(rS) < uint32(rT) {
		eB = eB - 16
		cH = rT
		goto mx
	}
	goto kE
my:
	LC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if LC != 0 {
		goto ci
	}
	goto mz
bS:
	goto kn
bR:
	LT = Fn28029(m, b, 9160106)
	a = m.M
	r0 = LT & 1073741823
	LU = int32(*(*uint8)(unsafe.Add(a, uint32(b+r0))))
	LV = Fn20109(m, b, rV, r0+base.B2i32(LU != 0), 1)
	a = m.M
	goto bS
kk:
	rZ = eC
	FV = FS
	goto km
ko:
	*(*int64)(unsafe.Add(a, uint32(r1)+16)) = o2
	goto kp
j9:
	iC = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	LX = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(iC)+4)) = LX
	LY = int32(*(*uint8)(unsafe.Add(a, uint32(iC)+17)))
	if LY == 0 {
		goto mA
	}
	L0 = int32(*(*uint8)(unsafe.Add(a, uint32(iC)+18)))
	if L0 != 0 {
		goto mB
	}
	FX = 1
mC:
	Fn20676(m, f, FX)
	a = m.M
	L3 = m.ExcPending
	if L3 != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
mA:
	Fn20676(m, f, 0)
	a = m.M
	LZ = m.ExcPending
	if LZ != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
mB:
	FX = 2
	goto mC
mD:
	m.G0 = cI + 16
	*(*uint8)(unsafe.Add(a, uint32(d)+90)) = uint8(bf)
	cK = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	Mt = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = Mt
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+24)))
	if Mu&2 != 0 {
		goto mE
	}
mF:
	*(*uint8)(unsafe.Add(a, uint32(cK)+18)) = uint8(base.B2i32(bf == 2))
	sA = 0
	*(*uint8)(unsafe.Add(a, uint32(cK)+17)) = uint8(base.B2i32(bf != sA))
	sB = sA
mG:
	if sB != 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	sC = 1
	sD = bf - sC
	if uint32(sC) < uint32(sD) {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(f)+108))
	cL = Fn20129(m, f, 5, 23786672)
	a = m.M
	Mx = m.ExcPending
	if Mx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cL)+92)) = sD
	*(*int32)(unsafe.Add(a, uint32(cL)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(cL)+48)) = Mw + 4
	*(*int32)(unsafe.Add(a, uint32(cL)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = r
	sE = 1
	sF = sE << (uint(r) % 32)
	My = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = int32(int64(sF) | int64(My))
	if r == sE {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(f)))
	MA = *(*int32)(unsafe.Add(a, uint32(Mz)+16))
	MB = *(*int32)(unsafe.Add(a, uint32(MA+r<<4)+4))
	MC = int32(*(*uint8)(unsafe.Add(a, uint32(MB)+9)))
	if MC == 0 {
		p = c
		l = d
		q = b
		o = g
		goto c
	}
	MD = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = int32(int64(MD) | int64(sF))
	p = c
	l = d
	q = b
	o = g
	goto c
ak:
	goto mD
bP:
	eE = eE + 1
	goto ka
kb:
	if iD != 0 {
		goto bP
	}
	bf = 0
	goto ak
bQ:
	eF = eF + 1
	goto kc
kd:
	if iE != 0 {
		goto bQ
	}
	bf = 1
	goto ak
kg:
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = r5
	dI = 0
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if eH == 45 {
		goto mH
	}
	switch eH - 43 {
	case 0:
		goto mI
	default:
		iN = b
		eJ = eH
		FY = dI
	case 5:
		goto mJ
	}
mK:
	if uint32((eJ-58)&255) < 246 {
		goto X
	}
	if eJ&255 == 48 {
		goto mL
	}
	X = iN
	iP = eJ
mM:
	if 10 <= uint32((iP-48)&255) {
		F = dI
		goto o
	}
	FZ = base.I64_extend_i32_u(iP) & 15
	so = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if 9 < uint32((so-48)&255) {
		F = FZ
		goto o
	}
	F0 = FZ*10 + base.I64_extend_i32_u(so)&15
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if 9 < uint32((sp-48)&255) {
		F = F0
		goto o
	}
	F1 = F0*10 + base.I64_extend_i32_u(sp)&15
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	if 9 < uint32((sq-48)&255) {
		F = F1
		goto o
	}
	F2 = F1*10 + base.I64_extend_i32_u(sq)&15
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if 9 < uint32((sr-48)&255) {
		F = F2
		goto o
	}
	F3 = F2*10 + base.I64_extend_i32_u(sr)&15
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(X)+5)))
	if 9 < uint32((ss-48)&255) {
		F = F3
		goto o
	}
	F4 = F3*10 + base.I64_extend_i32_u(ss)&15
	st = int32(*(*uint8)(unsafe.Add(a, uint32(X)+6)))
	if 9 < uint32((st-48)&255) {
		F = F4
		goto o
	}
	F5 = F4*10 + base.I64_extend_i32_u(st)&15
	su = int32(*(*uint8)(unsafe.Add(a, uint32(X)+7)))
	if 9 < uint32((su-48)&255) {
		F = F5
		goto o
	}
	F6 = F5*10 + base.I64_extend_i32_u(su)&15
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if 9 < uint32((sv-48)&255) {
		F = F6
		goto o
	}
	F7 = F6*10 + base.I64_extend_i32_u(sv)&15
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+9)))
	if 9 < uint32((sw-48)&255) {
		F = F7
		goto o
	}
	Ms = int32(*(*uint8)(unsafe.Add(a, uint32(X)+10)))
	if uint32((Ms-48)&255) < 10 {
		goto X
	}
	F = F7*10 + base.I64_extend_i32_u(sw)&15
o:
	if 2147483647 < F+FY {
		goto X
	}
	if eH == 45 {
		goto mN
	}
	F8 = F
mO:
	sx = base.I32_wrap_i64(F8)
mP:
	*(*int32)(unsafe.Add(a, uint32(cI+12))) = sx
X:
	sy = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if uint32(sy) < 3 {
		goto mQ
	}
	sz = 0
mR:
	bf = sz
	goto ak
kf:
	if iF != 0 {
		goto kh
	}
	bf = 2
	goto ak
al:
	Mr = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	iN = cJ
	eJ = Mr
	FY = g0
	goto mK
mH:
	cJ = b + 1
	g0 = -1
	goto al
mI:
	cJ = b + 1
	g0 = dI
	goto al
mJ:
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Me|32 != 120 {
		cJ = b
		g0 = dI
		goto al
	}
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Mg = int32(*(*uint8)(unsafe.Add(a, uint32(Mf)+uint32(_consts[264]))))
	if Mg&8 == 0 {
		cJ = b
		g0 = dI
		goto al
	}
	an = b
mS:
	r6 = an + 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(an+2))))
	if eI == 48 {
		an = r6
		goto mS
	}
	r7 = 0
	Mh = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+uint32(_consts[264]))))
	if Mh&8 == r7 {
		aG = r7
		aH = r5
		goto t
	}
	r8 = 1
	r9 = (int32(uint32(base.I32_extend8_s(eI<<(uint(r8)%32)))>>7)&9 + eI) & 15
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(an+3))))
	Mi = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+uint32(_consts[264]))))
	if Mi&8 == 0 {
		aG = r9
		aH = r8
		goto t
	}
	sa = 4
	sb = (int32(uint32(base.I32_extend8_s(iG<<1))>>7)&9+iG)&15 | r9<<(uint(sa)%32)
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(an+sa))))
	Mj = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+uint32(_consts[264]))))
	if Mj&8 == 0 {
		goto mT
	}
	sc = (int32(uint32(base.I32_extend8_s(iH<<1))>>7)&9+iH)&15 | sb<<4
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(an+5))))
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+uint32(_consts[264]))))
	if Mk&8 == 0 {
		aG = sc
		aH = 3
		goto t
	}
	sd = 4
	se = (int32(uint32(base.I32_extend8_s(iI<<1))>>7)&9+iI)&15 | sc<<(uint(sd)%32)
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(an+6))))
	Ml = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+uint32(_consts[264]))))
	if Ml&8 == 0 {
		aG = se
		aH = sd
		goto t
	}
	sf = 7
	sg = (int32(uint32(base.I32_extend8_s(iJ<<1))>>(uint(sf)%32))&9+iJ)&15 | se<<4
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(an+sf))))
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(iK)+uint32(_consts[264]))))
	if Mm&8 == 0 {
		goto mU
	}
	sh = (int32(uint32(base.I32_extend8_s(iK<<1))>>7)&9+iK)&15 | sg<<4
	Fh = 8
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(an+Fh))))
	Mn = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+uint32(_consts[264]))))
	if Mn&Fh == 0 {
		aG = sh
		aH = 6
		goto t
	}
	si = 7
	sj = 9
	sk = (int32(uint32(base.I32_extend8_s(iL<<1))>>(uint(si)%32))&sj+iL)&15 | sh<<4
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(an+sj))))
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+uint32(_consts[264]))))
	if Mo&8 == 0 {
		aG = sk
		aH = si
		goto t
	}
	sl = sk << 4
	if sl < 0 {
		goto X
	}
	aG = sl | (int32(uint32(base.I32_extend8_s(iM<<1))>>7)&9+iM)&15
	aH = 8
t:
	Mp = int32(*(*uint8)(unsafe.Add(a, uint32(r6+aH+1))))
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(Mp)+uint32(_consts[264]))))
	if Mq&8 == 0 {
		sx = aG
		goto mP
	}
	goto X
mT:
	aG = sb
	aH = 2
	goto t
mU:
	aG = sg
	aH = 5
	goto t
mL:
	sm = iN
mV:
	iO = sm + 1
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	if sn == 48 {
		sm = iO
		goto mV
	}
	X = iO
	iP = sn
	goto mM
mN:
	F8 = 0 - F
	goto mO
mQ:
	sz = sy & 255
	goto mR
mE:
	Mv = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+17)))
	if Mv != base.B2i32(bf != 0) {
		sB = 8
		goto mG
	}
	goto mF
am:
	MR = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	iX = cM
	eM = MR
	F9 = g1
	goto jZ
jW:
	cM = b + 1
	g1 = -1
	goto am
jX:
	cM = b + 1
	g1 = dJ
	goto am
jY:
	ME = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ME|32 != 120 {
		cM = b
		g1 = dJ
		goto am
	}
	MF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(MF)+uint32(_consts[264]))))
	if MG&8 == 0 {
		cM = b
		g1 = dJ
		goto am
	}
	ao = b
mW:
	sH = ao + 1
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ao+2))))
	if eL == 48 {
		ao = sH
		goto mW
	}
	sI = 0
	MH = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[264]))))
	if MH&8 == sI {
		aI = sI
		aJ = ca
		goto u
	}
	sJ = 1
	sK = (int32(uint32(base.I32_extend8_s(eL<<(uint(sJ)%32)))>>7)&9 + eL) & 15
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao+3))))
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+uint32(_consts[264]))))
	if MI&8 == 0 {
		aI = sK
		aJ = sJ
		goto u
	}
	sL = 4
	sM = (int32(uint32(base.I32_extend8_s(iQ<<1))>>7)&9+iQ)&15 | sK<<(uint(sL)%32)
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ao+sL))))
	MJ = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+uint32(_consts[264]))))
	if MJ&8 == 0 {
		goto mX
	}
	sN = (int32(uint32(base.I32_extend8_s(iR<<1))>>7)&9+iR)&15 | sM<<4
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(ao+5))))
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(iS)+uint32(_consts[264]))))
	if MK&8 == 0 {
		aI = sN
		aJ = 3
		goto u
	}
	sO = 4
	sP = (int32(uint32(base.I32_extend8_s(iS<<1))>>7)&9+iS)&15 | sN<<(uint(sO)%32)
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(ao+6))))
	ML = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+uint32(_consts[264]))))
	if ML&8 == 0 {
		aI = sP
		aJ = sO
		goto u
	}
	sQ = 7
	sR = (int32(uint32(base.I32_extend8_s(iT<<1))>>(uint(sQ)%32))&9+iT)&15 | sP<<4
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(ao+sQ))))
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(iU)+uint32(_consts[264]))))
	if MM&8 == 0 {
		goto mY
	}
	sS = (int32(uint32(base.I32_extend8_s(iU<<1))>>7)&9+iU)&15 | sR<<4
	Fi = 8
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(ao+Fi))))
	MN = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+uint32(_consts[264]))))
	if MN&Fi == 0 {
		aI = sS
		aJ = 6
		goto u
	}
	sT = 7
	sU = 9
	sV = (int32(uint32(base.I32_extend8_s(iV<<1))>>(uint(sT)%32))&sU+iV)&15 | sS<<4
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(ao+sU))))
	MO = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+uint32(_consts[264]))))
	if MO&8 == 0 {
		aI = sV
		aJ = sT
		goto u
	}
	sW = sV << 4
	if sW < 0 {
		cb = ca
		goto U
	}
	aI = sW | (int32(uint32(base.I32_extend8_s(iW<<1))>>7)&9+iW)&15
	aJ = 8
u:
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(sH+aJ+1))))
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(MP)+uint32(_consts[264]))))
	if MQ&8 == 0 {
		s8 = aI
		goto j4
	}
	cb = ca
	goto U
mX:
	aI = sM
	aJ = 2
	goto u
mY:
	aI = sR
	aJ = 5
	goto u
j0:
	sX = iX
mZ:
	iY = sX + 1
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	if sY == 48 {
		sX = iY
		goto mZ
	}
	Y = iY
	iZ = sY
	goto j1
j2:
	Gj = 0 - G
	goto j3
j6:
	tc = 25704920
	goto j7
jL:
	M7 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	afY = int64(*(*int32)(unsafe.Add(a, uint32(M7)+80)))
	Fn20676(m, f, afY)
	a = m.M
	M8 = m.ExcPending
	if M8 != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
an:
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	i7 = cN
	eP = Nm
	Gk = g2
	goto jP
jM:
	cN = b + 1
	g2 = -1
	goto an
jN:
	cN = b + 1
	g2 = dK
	goto an
jO:
	M9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if M9|32 != 120 {
		cN = b
		g2 = dK
		goto an
	}
	Na = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Nb = int32(*(*uint8)(unsafe.Add(a, uint32(Na)+uint32(_consts[264]))))
	if Nb&8 == 0 {
		cN = b
		g2 = dK
		goto an
	}
	ap = b
m0:
	te = ap + 1
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ap+2))))
	if eO == 48 {
		ap = te
		goto m0
	}
	tf = 0
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[264]))))
	if Nc&8 == tf {
		aK = tf
		aL = td
		goto v
	}
	tg = 1
	th = (int32(uint32(base.I32_extend8_s(eO<<(uint(tg)%32)))>>7)&9 + eO) & 15
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+3))))
	Nd = int32(*(*uint8)(unsafe.Add(a, uint32(i0)+uint32(_consts[264]))))
	if Nd&8 == 0 {
		aK = th
		aL = tg
		goto v
	}
	ti = 4
	tj = (int32(uint32(base.I32_extend8_s(i0<<1))>>7)&9+i0)&15 | th<<(uint(ti)%32)
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+ti))))
	Ne = int32(*(*uint8)(unsafe.Add(a, uint32(i1)+uint32(_consts[264]))))
	if Ne&8 == 0 {
		goto m1
	}
	tk = (int32(uint32(base.I32_extend8_s(i1<<1))>>7)&9+i1)&15 | tj<<4
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+5))))
	Nf = int32(*(*uint8)(unsafe.Add(a, uint32(i2)+uint32(_consts[264]))))
	if Nf&8 == 0 {
		aK = tk
		aL = 3
		goto v
	}
	tl = 4
	tm = (int32(uint32(base.I32_extend8_s(i2<<1))>>7)&9+i2)&15 | tk<<(uint(tl)%32)
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+6))))
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+uint32(_consts[264]))))
	if Ng&8 == 0 {
		aK = tm
		aL = tl
		goto v
	}
	tn = 7
	to = (int32(uint32(base.I32_extend8_s(i3<<1))>>(uint(tn)%32))&9+i3)&15 | tm<<4
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+tn))))
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+uint32(_consts[264]))))
	if Nh&8 == 0 {
		goto m2
	}
	tp = (int32(uint32(base.I32_extend8_s(i4<<1))>>7)&9+i4)&15 | to<<4
	Fj = 8
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+Fj))))
	Ni = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+uint32(_consts[264]))))
	if Ni&Fj == 0 {
		aK = tp
		aL = 6
		goto v
	}
	tq = 7
	tr = 9
	ts = (int32(uint32(base.I32_extend8_s(i5<<1))>>(uint(tq)%32))&tr+i5)&15 | tp<<4
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+tr))))
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+uint32(_consts[264]))))
	if Nj&8 == 0 {
		aK = ts
		aL = tq
		goto v
	}
	tt = ts << 4
	if tt < 0 {
		goto T
	}
	aK = tt | (int32(uint32(base.I32_extend8_s(i6<<1))>>7)&9+i6)&15
	aL = 8
v:
	Nk = int32(*(*uint8)(unsafe.Add(a, uint32(te+aL+1))))
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(Nk)+uint32(_consts[264]))))
	if Nl&8 == 0 {
		tF = aK
		goto jU
	}
	goto T
m1:
	aK = tj
	aL = 2
	goto v
m2:
	aK = to
	aL = 5
	goto v
jQ:
	tu = i7
m3:
	i8 = tu + 1
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	if tv == 48 {
		tu = i8
		goto m3
	}
	Z = i8
	i9 = tv
	goto jR
jS:
	Gu = 0 - H
	goto jT
jp:
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if Nr&32 != 0 {
		goto m4
	}
	Gy = 0
m5:
	Fn20676(m, f, Gy)
	a = m.M
	Nw = m.ExcPending
	if Nw != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
m4:
	tH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+4))
	Ns = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tI)+4)) = Ns
	Nt = *(*int32)(unsafe.Add(a, uint32(tI)))
	eQ = *(*int32)(unsafe.Add(a, uint32(Nt)+228))
	ja = *(*int32)(unsafe.Add(a, uint32(eQ)+24))
	if ja < 0 {
		goto m6
	}
	jb = ja
m7:
	tJ = *(*int32)(unsafe.Add(a, uint32(eQ)+28))
	if tJ < jb {
		goto m8
	}
	tK = tJ
m9:
	Gy = base.I64_extend_i32_s(tK)
	goto m5
m6:
	Gv = 1000000000
	Nu = *(*int32)(unsafe.Add(a, uint32(eQ)+36))
	Nv = *(*int32)(unsafe.Add(a, uint32(eQ)+32))
	Gw = base.I64_div_s(0-base.I64_extend_i32_s(ja)<<10, base.I64_extend_i32_s(Nu+Nv))
	if Gv <= Gw {
		goto na
	}
	Gx = Gw
nb:
	jb = base.I32_wrap_i64(Gx)
	goto m7
na:
	Gx = Gv
	goto nb
m8:
	tK = jb
	goto m9
ao:
	NK = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	jj = cO
	eT = NK
	Gz = g3
	goto jt
jq:
	cO = b + 1
	g3 = -1
	goto ao
jr:
	cO = b + 1
	g3 = dL
	goto ao
js:
	Nx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Nx|32 != 120 {
		cO = b
		g3 = dL
		goto ao
	}
	Ny = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(Ny)+uint32(_consts[264]))))
	if Nz&8 == 0 {
		cO = b
		g3 = dL
		goto ao
	}
	aq = b
nc:
	tL = aq + 1
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aq+2))))
	if eS == 48 {
		aq = tL
		goto nc
	}
	tM = 0
	NA = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[264]))))
	if NA&8 == tM {
		aM = tM
		aN = cc
		goto w
	}
	tN = 1
	tO = (int32(uint32(base.I32_extend8_s(eS<<(uint(tN)%32)))>>7)&9 + eS) & 15
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	NB = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+uint32(_consts[264]))))
	if NB&8 == 0 {
		aM = tO
		aN = tN
		goto w
	}
	tP = 4
	tQ = (int32(uint32(base.I32_extend8_s(jc<<1))>>7)&9+jc)&15 | tO<<(uint(tP)%32)
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aq+tP))))
	NC = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+uint32(_consts[264]))))
	if NC&8 == 0 {
		goto nd
	}
	tR = (int32(uint32(base.I32_extend8_s(jd<<1))>>7)&9+jd)&15 | tQ<<4
	je = int32(*(*uint8)(unsafe.Add(a, uint32(aq+5))))
	ND = int32(*(*uint8)(unsafe.Add(a, uint32(je)+uint32(_consts[264]))))
	if ND&8 == 0 {
		aM = tR
		aN = 3
		goto w
	}
	tS = 4
	tT = (int32(uint32(base.I32_extend8_s(je<<1))>>7)&9+je)&15 | tR<<(uint(tS)%32)
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aq+6))))
	NE = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+uint32(_consts[264]))))
	if NE&8 == 0 {
		aM = tT
		aN = tS
		goto w
	}
	tU = 7
	tV = (int32(uint32(base.I32_extend8_s(jf<<1))>>(uint(tU)%32))&9+jf)&15 | tT<<4
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(aq+tU))))
	NF = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+uint32(_consts[264]))))
	if NF&8 == 0 {
		goto ne
	}
	tW = (int32(uint32(base.I32_extend8_s(jg<<1))>>7)&9+jg)&15 | tV<<4
	Fk = 8
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(aq+Fk))))
	NG = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+uint32(_consts[264]))))
	if NG&Fk == 0 {
		aM = tW
		aN = 6
		goto w
	}
	tX = 7
	tY = 9
	tZ = (int32(uint32(base.I32_extend8_s(jh<<1))>>(uint(tX)%32))&tY+jh)&15 | tW<<4
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(aq+tY))))
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+uint32(_consts[264]))))
	if NH&8 == 0 {
		aM = tZ
		aN = tX
		goto w
	}
	t0 = tZ << 4
	if t0 < 0 {
		cd = cc
		goto S
	}
	aM = t0 | (int32(uint32(base.I32_extend8_s(ji<<1))>>7)&9+ji)&15
	aN = 8
w:
	NI = int32(*(*uint8)(unsafe.Add(a, uint32(tL+aN+1))))
	NJ = int32(*(*uint8)(unsafe.Add(a, uint32(NI)+uint32(_consts[264]))))
	if NJ&8 == 0 {
		uc = aM
		goto jy
	}
	cd = cc
	goto S
nd:
	aM = tQ
	aN = 2
	goto w
ne:
	aM = tV
	aN = 5
	goto w
ju:
	t1 = jj
nf:
	jk = t1 + 1
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	if t2 == 48 {
		t1 = jk
		goto nf
	}
	aa = jk
	jl = t2
	goto jv
jw:
	GJ = 0 - I
	goto jx
jz:
	ud = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+4))
	NM = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(ue)+4)) = NM
	NN = *(*int32)(unsafe.Add(a, uint32(ue)))
	ce = *(*int32)(unsafe.Add(a, uint32(NN)+228))
	if cP != 0 {
		goto ng
	}
nh:
	ug = *(*int32)(unsafe.Add(a, uint32(ce)+24))
	if ug < 0 {
		goto ni
	}
nj:
	goto jA
ng:
	if cP < 0 {
		goto nk
	}
	uf = cP
nl:
	*(*int32)(unsafe.Add(a, uint32(ce)+28)) = uf
	goto nh
nk:
	NO = *(*int32)(unsafe.Add(a, uint32(ce)+36))
	NP = *(*int32)(unsafe.Add(a, uint32(ce)+32))
	afZ = base.I64_div_s(0-base.I64_extend_i32_s(cP)<<10, base.I64_extend_i32_s(NO+NP))
	uf = base.I32_wrap_i64(afZ)
	goto nl
ni:
	NQ = *(*int32)(unsafe.Add(a, uint32(ce)+36))
	NR = *(*int32)(unsafe.Add(a, uint32(ce)+32))
	af0 = base.I64_div_s(0-base.I64_extend_i32_s(ug)<<10, base.I64_extend_i32_s(NQ+NR))
	goto nj
jB:
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = 0
	NU = Fn20106(m, b, cQ+12)
	a = m.M
	NV = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	jo = NV
	goto bM
bL:
	N2 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[280]))))
	jo = N2
	goto bM
ck:
	if un != uo {
		goto aL
	}
	if 0|base.B2i32(uint32(bJ) < 6) == 0 {
		goto aL
	}
	goto bL
nm:
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	N1 = int32(*(*uint8)(unsafe.Add(a, uint32(N0)+uint32(_consts[212]))))
	un = 0
	uo = N1
	goto ck
jD:
	NY = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[290]))))
	eU = b
	jn = NY + 23786848
	ui = jm + 1
nn:
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	if uj == 0 {
		goto nm
	}
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(uj)+uint32(_consts[212]))))
	NZ = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(NZ)+uint32(_consts[212]))))
	if uk != ul {
		un = uk
		uo = ul
		goto ck
	}
	eV = 1
	um = ui - eV
	if uint32(eV) < uint32(um) {
		eU = eU + eV
		jn = jn + eV
		ui = um
		goto nn
	}
	goto jE
jF:
	GK = 32
	goto jG
jI:
	us = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	N5 = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(us)+4)) = N5
	jq = 1
	bg = *(*int32)(unsafe.Add(a, uint32(us)))
	ut = 0
	af2 = int64(*(*uint8)(unsafe.Add(a, uint32(eW+4))))
	af3 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	eX = base.I32_wrap_i64(af2 | af3&56)
	eY = eX & 7
	if eY == jq {
		goto no
	}
	js = 0
	N6 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+12)))
	if N6 != 0 {
		jt = js
		ju = js
		jv = jq
		jw = ut
		jx = js
		goto cl
	}
	if eX&8 != 0 {
		goto np
	}
	eZ = 2
nq:
	if eX&16 != 0 {
		goto nr
	}
	uu = eZ << 2
ns:
	N7 = base.B2i32(2 < uint32(eY))
	if 2 < uint32(eY) {
		goto nt
	}
	uv = 0
nu:
	jt = eZ
	ju = uu | uv
	jv = 0
	jw = N7
	jx = base.B2i32(eY == 4)
cl:
	*(*uint8)(unsafe.Add(a, uint32(bg)+11)) = uint8(ju)
	*(*uint8)(unsafe.Add(a, uint32(bg)+10)) = uint8(jt)
	*(*uint8)(unsafe.Add(a, uint32(bg)+9)) = uint8(jx)
	*(*uint8)(unsafe.Add(a, uint32(bg)+8)) = uint8(jw)
	*(*uint8)(unsafe.Add(a, uint32(bg)+7)) = uint8(jv)
	N8 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+21)))
	N9 = base.B2i32(eX&32 == 0) | N8&254
	*(*uint8)(unsafe.Add(a, uint32(bg)+21)) = uint8(N9)
	goto jJ
no:
	jr = 0
	jt = jr
	ju = jr
	jv = jq
	jw = ut
	jx = jr
	goto cl
np:
	eZ = 3
	goto nq
nr:
	uu = 12
	goto ns
nt:
	uv = eZ
	goto nu
jh:
	af4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+86)))
	Fn20676(m, f, af4)
	a = m.M
	Ob = m.ExcPending
	if Ob != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
bI:
	Oh = int32(*(*uint8)(unsafe.Add(a, uint32(e0+(b+1)))))
	uz = Oh
	e0 = e0 + 1
	goto ji
jj:
	if jz != 0 {
		goto bI
	}
	cR = 1
	goto aK
bJ:
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(e2+(b+1)))))
	e1 = Og
	e2 = e2 + 1
	goto jk
jl:
	if e1 != 0 {
		goto bJ
	}
	cR = 2
	goto aK
cm:
	Fn19984(m, l0, 8656039, 0)
	a = m.M
	Op = m.ExcPending
	if Op != 0 {
		goto a
	}
	goto bK
jm:
	Oj = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	jA = *(*int32)(unsafe.Add(a, uint32(Oj)+20))
	if jA != 0 {
		goto nv
	}
nw:
	*(*uint8)(unsafe.Add(a, uint32(cf)+86)) = uint8(cR)
	goto bK
nv:
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+85)))
	if Ok == 0 {
		goto cm
	}
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+8)))
	if Ol != 0 {
		goto cm
	}
	Fn20044(m, jA)
	a = m.M
	Om = m.ExcPending
	if Om != 0 {
		goto a
	}
	On = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	*(*int32)(unsafe.Add(a, uint32(On)+20)) = 0
	Fn20011(m, cf)
	a = m.M
	Oo = m.ExcPending
	if Oo != 0 {
		goto a
	}
	goto nw
jd:
	Oq = *(*int32)(unsafe.Add(a, _consts[291]))
	Fn20674(m, f, Oq)
	a = m.M
	Or = m.ExcPending
	if Or != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
bH:
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+86)))
	if uint32(Oy) <= 1 {
		goto nx
	}
ny:
	OG = *(*int32)(unsafe.Add(a, _consts[291]))
	Fn19931(m, OG)
	a = m.M
	OH = m.ExcPending
	if OH != 0 {
		goto a
	}
	OI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if OI != 0 {
		goto nz
	}
	*(*int32)(unsafe.Add(a, _consts[291])) = 0
	p = c
	l = d
	q = b
	o = g
	goto c
je:
	Ow = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if Ow != 0 {
		goto bH
	}
	goto jf
nx:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Oz = *(*int32)(unsafe.Add(a, uint32(e3)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(Oz)+20))
	if jB != 0 {
		goto nA
	}
nB:
	goto ny
nA:
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+85)))
	if OA != 0 {
		goto nC
	}
nD:
	Fn19984(m, l0, 8656039, 0)
	a = m.M
	OC = m.ExcPending
	if OC != 0 {
		goto a
	}
nE:
	goto nB
nF:
	Fn20044(m, jB)
	a = m.M
	OD = m.ExcPending
	if OD != 0 {
		goto a
	}
	OE = *(*int32)(unsafe.Add(a, uint32(e3)+16))
	*(*int32)(unsafe.Add(a, uint32(OE)+20)) = 0
	Fn20011(m, e3)
	a = m.M
	OF = m.ExcPending
	if OF != 0 {
		goto a
	}
	goto nE
nC:
	OB = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+8)))
	if OB == 0 {
		goto nF
	}
	goto nD
nz:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	OJ = Fn19948(m, 8580673, c+16)
	a = m.M
	OK = m.ExcPending
	if OK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[291])) = OJ
	p = c
	l = d
	q = b
	o = g
	goto c
i2:
	af5 = int64(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	Fn20676(m, f, af5-1)
	a = m.M
	OL = m.ExcPending
	if OL != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
i3:
	Fn19984(m, l0, 8656141, 0)
	a = m.M
	ON = m.ExcPending
	if ON != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
i4:
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = 0
	OQ = Fn20106(m, b, cS+12)
	a = m.M
	OR = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	jE = OR
	goto bF
nG:
	jE = 1
	goto bF
aJ:
	uK = cg + 1
	if uK != 8 {
		cg = uK
		goto i5
	}
	goto nG
cn:
	if uI != uJ {
		goto aJ
	}
	if 1|base.B2i32(uint32(cg) < 6) == 0 {
		goto aJ
	}
	goto bE
nH:
	OW = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	OX = int32(*(*uint8)(unsafe.Add(a, uint32(OW)+uint32(_consts[212]))))
	uI = 0
	uJ = OX
	goto cn
i6:
	OU = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[290]))))
	e4 = b
	jD = OU + 23786848
	uD = jC + 1
nI:
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if uE == 0 {
		goto nH
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(uE)+uint32(_consts[212]))))
	OV = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(OV)+uint32(_consts[212]))))
	if uF != uG {
		uI = uF
		uJ = uG
		goto cn
	}
	e5 = 1
	uH = uD - e5
	if uint32(e5) < uint32(uH) {
		e4 = e4 + e5
		jD = jD + e5
		uD = uH
		goto nI
	}
	goto bE
i7:
	uM = e6
	goto i8
ja:
	uP = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	O1 = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(uP)+4)) = O1
	jG = 1
	bh = *(*int32)(unsafe.Add(a, uint32(uP)))
	uQ = 0
	af6 = int64(*(*uint8)(unsafe.Add(a, uint32(e7+4))))
	af7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	e8 = base.I32_wrap_i64(af6 | af7&56)
	e9 = e8 & 7
	if e9 == jG {
		goto nJ
	}
	jI = 0
	O2 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+12)))
	if O2 != 0 {
		jJ = jI
		jK = jI
		jL = jG
		jM = uQ
		jN = jI
		goto co
	}
	if e8&8 != 0 {
		goto nK
	}
	fa = 2
nL:
	if e8&16 != 0 {
		goto nM
	}
	uR = fa << 2
nN:
	O3 = base.B2i32(2 < uint32(e9))
	if 2 < uint32(e9) {
		goto nO
	}
	uS = 0
nP:
	jJ = fa
	jK = uR | uS
	jL = 0
	jM = O3
	jN = base.B2i32(e9 == 4)
co:
	*(*uint8)(unsafe.Add(a, uint32(bh)+11)) = uint8(jK)
	*(*uint8)(unsafe.Add(a, uint32(bh)+10)) = uint8(jJ)
	*(*uint8)(unsafe.Add(a, uint32(bh)+9)) = uint8(jN)
	*(*uint8)(unsafe.Add(a, uint32(bh)+8)) = uint8(jM)
	*(*uint8)(unsafe.Add(a, uint32(bh)+7)) = uint8(jL)
	O4 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+21)))
	O5 = base.B2i32(e8&32 == 0) | O4&254
	*(*uint8)(unsafe.Add(a, uint32(bh)+21)) = uint8(O5)
	goto jb
nJ:
	jH = 0
	jJ = jH
	jK = jH
	jL = jG
	jM = uQ
	jN = jH
	goto co
nK:
	fa = 3
	goto nL
nM:
	uR = 12
	goto nN
nO:
	uS = fa
	goto nP
iP:
	Fn20675(m, f, pF)
	a = m.M
	O6 = m.ExcPending
	if O6 != 0 {
		goto a
	}
	af8 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[273])))
	af9 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	Fn20676(m, f, base.I64_extend_i32_u(base.B2i32(af8&af9 != 0)))
	a = m.M
	O7 = m.ExcPending
	if O7 != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
iQ:
	cz = GL
	goto iR
iS:
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = 0
	Pb = Fn20106(m, b, cT+12)
	a = m.M
	Pc = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	jQ = Pc
	goto bD
bC:
	Pj = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[280]))))
	jQ = Pj
	goto bD
cp:
	if u1 != u2 {
		goto aI
	}
	if 0|base.B2i32(uint32(bK) < 6) == 0 {
		goto aI
	}
	goto bC
nQ:
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(Ph)+uint32(_consts[212]))))
	u1 = 0
	u2 = Pi
	goto cp
iU:
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[290]))))
	fb = b
	jP = Pf + 23786848
	uW = jO + 1
nR:
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	if uX == 0 {
		goto nQ
	}
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(uX)+uint32(_consts[212]))))
	Pg = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(Pg)+uint32(_consts[212]))))
	if uY != uZ {
		u1 = uY
		u2 = uZ
		goto cp
	}
	fc = 1
	u0 = uW - fc
	if uint32(fc) < uint32(u0) {
		fb = fb + fc
		jP = jP + fc
		uW = u0
		goto nR
	}
	goto iV
iW:
	GM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if base.I32_wrap_i64(cz&1)&base.B2i32(GM&268435456 != 0) != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cz | GM
	goto H
iX:
	GN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = GN
	*(*int64)(unsafe.Add(a, uint32(d)+512)) = GN
	goto H
iZ:
	if jR != 0 {
		goto i0
	}
	Fn20011(m, d)
	a = m.M
	Pk = m.ExcPending
	if Pk != 0 {
		goto a
	}
	goto H
it:
	ff = fe
	goto bA
iu:
	u7 = int32(*(*int16)(unsafe.Add(a, uint32(ar)+34)))
	if 0 < u7 {
		u9 = u7
		goto iw
	}
	goto iv
iy:
	vb = 0
	jS = vb
	jT = vb
	goto bB
iz:
	vm = fi + 1
	goto iN
iA:
	jS = 1
	jT = 2
	goto bB
iB:
	vd = 3
	goto iC
iE:
	ve = jV + 1
	if fh != ve {
		jV = ve
		jW = jW + 2
		goto iD
	}
	cU = fh + 1
	goto af
iF:
	vg = 8727349
	goto iG
iH:
	vh = *(*int32)(unsafe.Add(a, uint32(aO)))
	PB = Fn28022(m, vh)
	a = m.M
	vk = PB + vh + 1
	goto iK
iI:
	PD = *(*int32)(unsafe.Add(a, uint32(vi<<2)+uint32(_consts[292])))
	vj = PD
	goto iJ
iL:
	PF = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	vl = PF
	goto iM
nS:
	p = c
	l = d
	q = b
	o = g
	goto c
ae:
	vL = fk + 1
	Qv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if vL < Qv {
		fk = vL
		goto in
	}
	goto nS
bz:
	j4 = fk << 4
	vt = *(*int32)(unsafe.Add(a, uint32(vp+j4)+12))
	vu = vt + 8
	vv = *(*int32)(unsafe.Add(a, uint32(vt)+12))
	if vv == 0 {
		j7 = vu
		goto cq
	}
	vw = vv
	j5 = vu
nT:
	vx = vw - 1
	vy = j5 + 8
nU:
	j6 = *(*int32)(unsafe.Add(a, uint32(vy)))
	if j6 == 0 {
		j7 = j5
		goto cq
	}
	vz = *(*int32)(unsafe.Add(a, uint32(j6)+8))
	PL = int32(*(*uint16)(unsafe.Add(a, uint32(vz)+34)))
	if PL != 0 {
		vy = j6
		goto nU
	}
	PM = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = PM
	Q = Fn20114(m, d, 9274046, c+96)
	a = m.M
	PN = m.ExcPending
	if PN != 0 {
		goto a
	}
	if Q == 0 {
		goto ap
	}
	vA = 0
	PO = Fn19971(m, d, Q, -1, 144, vA, c+520, vA)
	a = m.M
	PP = m.ExcPending
	if PP != 0 {
		goto a
	}
	PQ = *(*int32)(unsafe.Add(a, uint32(c)+520))
	PR = Fn19978(m, PQ)
	a = m.M
	PS = m.ExcPending
	if PS != 0 {
		goto a
	}
	PT = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(PT) <= uint32(Q) {
		goto cr
	}
	PU = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(PU) <= uint32(Q) {
		goto nV
	}
	PW = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(Q) < uint32(PW) {
		goto cr
	}
	PX = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(Q))) = PX
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = Q
ap:
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if Qa != 0 {
		goto nW
	}
nX:
	Qe = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe+j4)+12))
	vB = Qf + 8
	if vx != 0 {
		vw = vx
		j5 = vB
		goto nT
	}
	j7 = vB
cq:
	vC = *(*int32)(unsafe.Add(a, uint32(j7)+8))
	if vC == 0 {
		goto ae
	}
	j8 = vC
nY:
	ci = *(*int32)(unsafe.Add(a, uint32(j8)+8))
	if b == 0 {
		goto cs
	}
	vD = *(*int32)(unsafe.Add(a, uint32(ci)))
	if vD == 0 {
		goto aR
	}
	j9 = b
	ka = vD
nZ:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(j9))))
	vE = int32(*(*uint8)(unsafe.Add(a, uint32(ka))))
	if kb == vE {
		goto n0
	}
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+uint32(_consts[212]))))
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(vE)+uint32(_consts[212]))))
	if Qg != Qh {
		goto aR
	}
n1:
	vF = 1
	j9 = j9 + vF
	ka = ka + vF
	goto nZ
ip:
	if j3 != 0 {
		goto iq
	}
	goto bz
cr:
	PY = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if PY != 0 {
		goto n2
	}
	P0 = *(*int32)(unsafe.Add(a, _consts[199]))
	if P0 != 0 {
		goto n3
	}
n4:
	P8 = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[P8].(func(*base.Module, int32))(m, Q)
	a = m.M
	P9 = m.ExcPending
	if P9 != 0 {
		goto a
	}
	goto ap
nV:
	PV = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(Q))) = PV
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = Q
	goto ap
n2:
	Fn19923(m, d, Q)
	a = m.M
	PZ = m.ExcPending
	if PZ != 0 {
		goto a
	}
	goto ap
n3:
	P1 = *(*int32)(unsafe.Add(a, _consts[218]))
	P2 = m.T0[P1].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	P3 = m.ExcPending
	if P3 != 0 {
		goto a
	}
	P4 = 25704416
	P5 = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = P5 - P2
	P6 = 25704452
	P7 = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = P7 - 1
	goto n4
nW:
	Qb = *(*int32)(unsafe.Add(a, uint32(d)+268))
	Fn19984(m, Qb, 8397351, 0)
	a = m.M
	Qc = m.ExcPending
	if Qc != 0 {
		goto a
	}
	Qd = *(*int32)(unsafe.Add(a, uint32(d)+268))
	*(*int32)(unsafe.Add(a, uint32(Qd)+12)) = 7
	goto nX
aR:
	vK = *(*int32)(unsafe.Add(a, uint32(j8)))
	if vK != 0 {
		j8 = vK
		goto nY
	}
	goto ae
cs:
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+43)))
	switch Qi - 1 {
	case 0:
		goto n5
	case 1:
		kc = 8425553
		goto ct
	default:
	}
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+29)))
	if Qj&16 != 0 {
		goto n6
	}
	vG = 8838654
n7:
	kc = vG
ct:
	Qk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk+j4)))
	R = *(*int32)(unsafe.Add(a, uint32(ci)))
	if R == 0 {
		goto n8
	}
	bi = 0
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if kd == bi {
		goto n9
	}
	if kd&223 != 83 {
		goto oa
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if ke == 0 {
		goto ob
	}
	if ke&223 != 81 {
		goto oc
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if kf == 0 {
		goto od
	}
	if kf&223 != 76 {
		goto oe
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	if kg == 0 {
		goto of
	}
	if kg&223 != 73 {
		goto og
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if kh == 0 {
		goto oh
	}
	if kh&223 != 84 {
		goto oi
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if ki == 0 {
		goto oj
	}
	if ki&223 != 69 {
		goto ok
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(R)+6)))
	if kj == 0 {
		goto ol
	}
	if kj == 95 {
		goto om
	}
	bL = kj + 23764176
	bM = 9006373
J:
	Qm = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	bj = bM
	bk = Qm
F:
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(Qn)+uint32(_consts[212]))))
	if bk != Qo {
		cV = R
		goto Y
	}
om:
	fl = 7
on:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(R+fl))))
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+uint32(_consts[293]))))
	if kk == vH {
		goto oo
	}
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(kk)+uint32(_consts[212]))))
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(vH)+uint32(_consts[212]))))
	if Qp == Qq {
		goto cu
	}
	fm = 7
op:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(R+fm))))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+uint32(_consts[294]))))
	if kl == vI {
		goto oq
	}
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+uint32(_consts[212]))))
	Qs = int32(*(*uint8)(unsafe.Add(a, uint32(vI)+uint32(_consts[212]))))
	if Qr != Qs {
		cV = R
		goto Y
	}
or:
	fm = fm + 1
	goto op
n0:
	if kb != 0 {
		goto n1
	}
	goto cs
n5:
	kc = 8716239
	goto ct
n6:
	vG = 8424743
	goto n7
Y:
	Qt = int32(*(*int16)(unsafe.Add(a, uint32(ci)+34)))
	vJ = *(*int32)(unsafe.Add(a, uint32(ci)+28))
	km = 1
	*(*int32)(unsafe.Add(a, uint32(c+84))) = int32(uint32(vJ)>>16) & km
	*(*int32)(unsafe.Add(a, uint32(c+80))) = int32(uint32(vJ)>>7) & km
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Qt
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = kc
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cV
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Ql
	Fn20679(m, f, km, 8730278, c - -64)
	a = m.M
	Qu = m.ExcPending
	if Qu != 0 {
		goto a
	}
	goto aR
n8:
	cV = 0
	goto Y
n9:
	bj = 9006367
	bk = bi
	goto F
oa:
	bL = kd + 23764176
	bM = 9006367
	goto J
ob:
	bj = 9006368
	bk = bi
	goto F
oc:
	bL = ke + 23764176
	bM = 9006368
	goto J
od:
	bj = 9006369
	bk = bi
	goto F
oe:
	bL = kf + 23764176
	bM = 9006369
	goto J
of:
	bj = 9006370
	bk = bi
	goto F
og:
	bL = kg + 23764176
	bM = 9006370
	goto J
oh:
	bj = 9006371
	bk = bi
	goto F
oi:
	bL = kh + 23764176
	bM = 9006371
	goto J
oj:
	bj = 9006372
	bk = bi
	goto F
ok:
	bL = ki + 23764176
	bM = 9006372
	goto J
ol:
	bj = 9006373
	bk = bi
	goto F
cu:
	fl = fl + 1
	goto on
oo:
	if kk != 0 {
		goto cu
	}
	cV = 9002966
	goto Y
oq:
	if kl != 0 {
		goto or
	}
	cV = 9002947
	goto Y
by:
	vT = vS
	goto ik
bx:
	QC = Fn28029(m, b, 9160106)
	a = m.M
	vR = QC & 1073741823
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(b+vR))))
	QE = Fn20109(m, b, vM, vR+base.B2i32(QD != 0), 1)
	a = m.M
	vS = QE
	goto by
ih:
	vP = cW
	GR = GO
	vQ = b + cW
	goto ij
bw:
	v1 = v0
	goto id
bv:
	QL = Fn28029(m, b, 9160106)
	a = m.M
	vZ = QL & 1073741823
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(b+vZ))))
	QN = Fn20109(m, b, vU, vZ+base.B2i32(QM != 0), 1)
	a = m.M
	v0 = QN
	goto bw
ia:
	vX = cX
	GW = GT
	vY = b + cX
	goto ic
bu:
	v9 = v8
	goto h3
bt:
	QU = Fn28029(m, b, 9160106)
	a = m.M
	v7 = QU & 1073741823
	QV = int32(*(*uint8)(unsafe.Add(a, uint32(b+v7))))
	QW = Fn20109(m, b, v2, v7+base.B2i32(QV != 0), 1)
	a = m.M
	v8 = QW
	goto bu
h0:
	v5 = cY
	G1 = GX
	v6 = b + cY
	goto h2
h4:
	o3 = -1
	goto h5
h6:
	G3 = -1
	goto h7
bs:
	wh = wg
	goto hP
br:
	Q9 = Fn28029(m, b, 9160106)
	a = m.M
	wf = Q9 & 1073741823
	Ra = int32(*(*uint8)(unsafe.Add(a, uint32(b+wf))))
	Rb = Fn20109(m, b, wa, wf+base.B2i32(Ra != 0), 1)
	a = m.M
	wg = Rb
	goto bs
hM:
	wd = cZ
	G7 = G4
	we = b + cZ
	goto hO
hQ:
	G8 = dM
	goto hR
hS:
	G9 = g4
	goto hT
hU:
	g5 = G9
	goto hV
hW:
	Ha = -1
	goto hX
ht:
	Rh = *(*int32)(unsafe.Add(a, uint32(d)+500))
	wN = Rh
	goto hJ
aq:
	Rv = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	kS = c0
	fp = Rv
	Hb = g6
	goto hx
hu:
	c0 = b + 1
	g6 = -1
	goto aq
hv:
	c0 = b + 1
	g6 = dN
	goto aq
hw:
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Ri|32 != 120 {
		c0 = b
		g6 = dN
		goto aq
	}
	Rj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(Rj)+uint32(_consts[264]))))
	if Rk&8 == 0 {
		c0 = b
		g6 = dN
		goto aq
	}
	as = b
os:
	wj = as + 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(as+2))))
	if fo == 48 {
		as = wj
		goto os
	}
	wk = 0
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(fo)+uint32(_consts[264]))))
	if Rl&8 == wk {
		aP = wk
		aQ = wi
		goto x
	}
	wl = 1
	wm = (int32(uint32(base.I32_extend8_s(fo<<(uint(wl)%32)))>>7)&9 + fo) & 15
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(as+3))))
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+uint32(_consts[264]))))
	if Rm&8 == 0 {
		aP = wm
		aQ = wl
		goto x
	}
	wn = 4
	wo = (int32(uint32(base.I32_extend8_s(kL<<1))>>7)&9+kL)&15 | wm<<(uint(wn)%32)
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(as+wn))))
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+uint32(_consts[264]))))
	if Rn&8 == 0 {
		goto ot
	}
	wp = (int32(uint32(base.I32_extend8_s(kM<<1))>>7)&9+kM)&15 | wo<<4
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(as+5))))
	Ro = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+uint32(_consts[264]))))
	if Ro&8 == 0 {
		aP = wp
		aQ = 3
		goto x
	}
	wq = 4
	wr = (int32(uint32(base.I32_extend8_s(kN<<1))>>7)&9+kN)&15 | wp<<(uint(wq)%32)
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(as+6))))
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[264]))))
	if Rp&8 == 0 {
		aP = wr
		aQ = wq
		goto x
	}
	ws = 7
	wt = (int32(uint32(base.I32_extend8_s(kO<<1))>>(uint(ws)%32))&9+kO)&15 | wr<<4
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(as+ws))))
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+uint32(_consts[264]))))
	if Rq&8 == 0 {
		goto ou
	}
	wu = (int32(uint32(base.I32_extend8_s(kP<<1))>>7)&9+kP)&15 | wt<<4
	Fl = 8
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(as+Fl))))
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+uint32(_consts[264]))))
	if Rr&Fl == 0 {
		aP = wu
		aQ = 6
		goto x
	}
	wv = 7
	ww = 9
	wx = (int32(uint32(base.I32_extend8_s(kQ<<1))>>(uint(wv)%32))&ww+kQ)&15 | wu<<4
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(as+ww))))
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+uint32(_consts[264]))))
	if Rs&8 == 0 {
		aP = wx
		aQ = wv
		goto x
	}
	wy = wx << 4
	if wy < 0 {
		goto R
	}
	aP = wy | (int32(uint32(base.I32_extend8_s(kR<<1))>>7)&9+kR)&15
	aQ = 8
x:
	Rt = int32(*(*uint8)(unsafe.Add(a, uint32(wj+aQ+1))))
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(Rt)+uint32(_consts[264]))))
	if Ru&8 == 0 {
		wK = aP
		goto hC
	}
	goto R
ot:
	aP = wo
	aQ = 2
	goto x
ou:
	aP = wt
	aQ = 5
	goto x
hy:
	wz = kS
ov:
	kT = wz + 1
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	if wA == 48 {
		wz = kT
		goto ov
	}
	ab = kT
	kU = wA
	goto hz
hA:
	Hl = 0 - J
	goto hB
hD:
	kV = c1
	goto hE
hF:
	wL = d
	goto hG
hH:
	wM = 14069
	goto hI
g4:
	k6 = 65534
	goto he
ar:
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	k3 = c2
	fs = RM
	Hm = g7
	goto g8
g5:
	c2 = b + 1
	g7 = -1
	goto ar
g6:
	c2 = b + 1
	g7 = dO
	goto ar
g7:
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Rz|32 != 120 {
		c2 = b
		g7 = dO
		goto ar
	}
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(RA)+uint32(_consts[264]))))
	if RB&8 == 0 {
		c2 = b
		g7 = dO
		goto ar
	}
	at = b
ow:
	wP = at + 1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(at+2))))
	if fr == 48 {
		at = wP
		goto ow
	}
	wQ = 0
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[264]))))
	if RC&8 == wQ {
		aR = wQ
		aS = wO
		goto y
	}
	wR = 1
	wS = (int32(uint32(base.I32_extend8_s(fr<<(uint(wR)%32)))>>7)&9 + fr) & 15
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+uint32(_consts[264]))))
	if RD&8 == 0 {
		aR = wS
		aS = wR
		goto y
	}
	wT = 4
	wU = (int32(uint32(base.I32_extend8_s(kW<<1))>>7)&9+kW)&15 | wS<<(uint(wT)%32)
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(at+wT))))
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(kX)+uint32(_consts[264]))))
	if RE&8 == 0 {
		goto ox
	}
	wV = (int32(uint32(base.I32_extend8_s(kX<<1))>>7)&9+kX)&15 | wU<<4
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+uint32(_consts[264]))))
	if RF&8 == 0 {
		aR = wV
		aS = 3
		goto y
	}
	wW = 4
	wX = (int32(uint32(base.I32_extend8_s(kY<<1))>>7)&9+kY)&15 | wV<<(uint(wW)%32)
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(at+6))))
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+uint32(_consts[264]))))
	if RG&8 == 0 {
		aR = wX
		aS = wW
		goto y
	}
	wY = 7
	wZ = (int32(uint32(base.I32_extend8_s(kZ<<1))>>(uint(wY)%32))&9+kZ)&15 | wX<<4
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(at+wY))))
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(k0)+uint32(_consts[264]))))
	if RH&8 == 0 {
		goto oy
	}
	w0 = (int32(uint32(base.I32_extend8_s(k0<<1))>>7)&9+k0)&15 | wZ<<4
	Fm = 8
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(at+Fm))))
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+uint32(_consts[264]))))
	if RI&Fm == 0 {
		aR = w0
		aS = 6
		goto y
	}
	w1 = 7
	w2 = 9
	w3 = (int32(uint32(base.I32_extend8_s(k1<<1))>>(uint(w1)%32))&w2+k1)&15 | w0<<4
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(at+w2))))
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(k2)+uint32(_consts[264]))))
	if RJ&8 == 0 {
		aR = w3
		aS = w1
		goto y
	}
	w4 = w3 << 4
	if w4 < 0 {
		goto Q
	}
	aR = w4 | (int32(uint32(base.I32_extend8_s(k2<<1))>>7)&9+k2)&15
	aS = 8
y:
	RK = int32(*(*uint8)(unsafe.Add(a, uint32(wP+aS+1))))
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(RK)+uint32(_consts[264]))))
	if RL&8 == 0 {
		xg = aR
		goto hd
	}
	goto Q
ox:
	aR = wU
	aS = 2
	goto y
oy:
	aR = wZ
	aS = 5
	goto y
g9:
	w5 = k3
oz:
	k4 = w5 + 1
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	if w6 == 48 {
		w5 = k4
		goto oz
	}
	ac = k4
	k5 = w6
	goto ha
hb:
	Hw = 0 - K
	goto hc
hf:
	RP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k9 = RP - 1
	goto hg
hh:
	xj = fu & 1
	xk = xj | 2
	fx = xi
	bl = r
	fy = 0
oA:
	if bl == 1 {
		fA = fx
		lo = fy
		goto cv
	}
	Fn20549(m, l0, bl)
	a = m.M
	RQ = m.ExcPending
	if RQ != 0 {
		goto a
	}
	xl = bl << 4
	RR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	RS = *(*int32)(unsafe.Add(a, uint32(xl+RR)+12))
	xm = *(*int32)(unsafe.Add(a, uint32(RS)+16))
	if xm == 0 {
		fA = fx
		lo = fy
		goto cv
	}
	bN = fx
	la = xm
	bO = fy
oB:
	bP = *(*int32)(unsafe.Add(a, uint32(la)+8))
	RT = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+43)))
	if RT != 0 {
		bq = bN
		br = bO
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bm != 0 {
		goto oC
	}
oD:
	xn = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+38)))
	xo = 0
	li = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if li != 0 {
		goto oE
	}
	fz = xn
	xt = xo
oF:
	RY = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	if RY&256|fu&65536 == 0 {
		goto oG
	}
oH:
	ll = bO + 1
	if ll == 2 {
		goto oI
	}
oJ:
	Fn20545(m, l0, fw, bl, bP, 114)
	a = m.M
	R0 = m.ExcPending
	if R0 != 0 {
		goto a
	}
	if 0 <= base.I32_extend16_s(fz) {
		goto oK
	}
	R4 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	R5 = Fn20420(m, f, 36, fw, xk+R4)
	a = m.M
	R6 = m.ExcPending
	if R6 != 0 {
		goto a
	}
oL:
	xw = bN + xt + 1
	R7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R8 = *(*int32)(unsafe.Add(a, uint32(R7+xl)))
	R9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = R9
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = R8
	xx = Fn20114(m, d, 9274121, c+464)
	a = m.M
	Sa = m.ExcPending
	if Sa != 0 {
		goto a
	}
	if xj != 0 {
		goto oM
	}
	Sh = Fn20544(m, f, 150, k8, fv, 0, xx, -7)
	a = m.M
	Si = m.ExcPending
	if Si != 0 {
		goto a
	}
	bq = xw
	br = ll
K:
	xC = *(*int32)(unsafe.Add(a, uint32(la)))
	if xC != 0 {
		bN = bq
		la = xC
		bO = br
		goto oB
	}
	fA = bq
	lo = br
cv:
	if bl != k9 {
		fx = fA
		bl = bl + 1
		fy = lo
		goto oA
	}
	lp = fA
	goto hi
oC:
	bn = 0
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if lb == bn {
		goto oN
	}
	if lb&223 != 83 {
		goto oO
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	if lc == 0 {
		goto oP
	}
	if lc&223 != 81 {
		goto oQ
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+2)))
	if ld == 0 {
		goto oR
	}
	if ld&223 != 76 {
		goto oS
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+3)))
	if le == 0 {
		goto oT
	}
	if le&223 != 73 {
		goto oU
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	if lf == 0 {
		goto oV
	}
	if lf&223 != 84 {
		goto oW
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+5)))
	if lg == 0 {
		goto oX
	}
	if lg&223 != 69 {
		goto oY
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+6)))
	if lh == 0 {
		goto oZ
	}
	if lh == 95 {
		bq = bN
		br = bO
		goto K
	}
	bQ = lh + 23764176
	bR = 9006373
L:
	RU = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	bo = RU
	bp = bR
G:
	RV = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	RW = int32(*(*uint8)(unsafe.Add(a, uint32(RV)+uint32(_consts[212]))))
	if bo == RW {
		bq = bN
		br = bO
		goto K
	}
	goto oD
oN:
	bo = bn
	bp = 9006367
	goto G
oO:
	bQ = lb + 23764176
	bR = 9006367
	goto L
oP:
	bo = bn
	bp = 9006368
	goto G
oQ:
	bQ = lc + 23764176
	bR = 9006368
	goto L
oR:
	bo = bn
	bp = 9006369
	goto G
oS:
	bQ = ld + 23764176
	bR = 9006369
	goto L
oT:
	bo = bn
	bp = 9006370
	goto G
oU:
	bQ = le + 23764176
	bR = 9006370
	goto L
oV:
	bo = bn
	bp = 9006371
	goto G
oW:
	bQ = lf + 23764176
	bR = 9006371
	goto L
oX:
	bo = bn
	bp = 9006372
	goto G
oY:
	bQ = lg + 23764176
	bR = 9006372
	goto L
oZ:
	bo = bn
	bp = 9006373
	goto G
oE:
	xp = xn
	lj = li
	xq = xo
o0:
	RX = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+55)))
	if RX&128 != 0 {
		goto o1
	}
	lk = -1
o2:
	xr = xq + 1
	xs = *(*int32)(unsafe.Add(a, uint32(lj)+20))
	if xs != 0 {
		xp = lk
		lj = xs
		xq = xr
		goto o0
	}
	fz = lk
	xt = xr
	goto oF
o1:
	lk = xp
	goto o2
oG:
	if li == 0 {
		bq = bN
		br = bO
		goto K
	}
	if 0 <= base.I32_extend16_s(fz) {
		bq = bN
		br = bO
		goto K
	}
	goto oH
oI:
	Fn20551(m, l0, 0, bl)
	a = m.M
	RZ = m.ExcPending
	if RZ != 0 {
		goto a
	}
	goto oJ
oK:
	xu = 33
	R1 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	lm = fz & 65535
	if uint32(lm) <= 32 {
		goto o3
	}
	xv = lm - xu
o4:
	R2 = Fn20128(m, f, xu, fw, xk+R1, xv, lm+33)
	a = m.M
	R3 = m.ExcPending
	if R3 != 0 {
		goto a
	}
	goto oL
o3:
	xv = -1
	goto o4
oM:
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if xy == 0 {
		goto o5
	}
	xA = xy - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(xA)
	Sc = *(*int32)(unsafe.Add(a, uint32(l0+136+xA&255<<2)))
	ln = Sc
o6:
	xB = 0
	Sd = Fn20544(m, f, 118, xB, ln, xB, xx, -7)
	a = m.M
	Se = m.ExcPending
	if Se != 0 {
		goto a
	}
	Sf = Fn20420(m, f, 86, ln, 1)
	a = m.M
	Sg = m.ExcPending
	if Sg != 0 {
		goto a
	}
	bq = xw
	br = ll
	goto K
o5:
	Sb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	xz = Sb + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = xz
	ln = xz
	goto o6
hj:
	So = *(*int32)(unsafe.Add(a, uint32(f)+104))
	lq = So
	goto hk
hl:
	ck = xE
	goto hm
hn:
	xH = xG
	au = lq
o7:
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if Sp == 150 {
		goto o8
	}
o9:
	Sq = int32(*(*uint8)(unsafe.Add(a, uint32(au+20))))
	if Sq == 150 {
		goto pa
	}
pb:
	Sr = int32(*(*uint8)(unsafe.Add(a, uint32(au+40))))
	if Sr == 150 {
		goto pc
	}
pd:
	Ss = int32(*(*uint8)(unsafe.Add(a, uint32(au+60))))
	if Ss == 150 {
		goto pe
	}
pf:
	lr = xH + 4
	if fB&2147483644 != lr {
		xH = lr
		au = au + 80
		goto o7
	}
	if xF == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	xI = lr
	goto ho
o8:
	*(*int32)(unsafe.Add(a, uint32(au+8))) = ck
	goto o9
pa:
	*(*int32)(unsafe.Add(a, uint32(au+28))) = ck
	goto pb
pc:
	*(*int32)(unsafe.Add(a, uint32(au+48))) = ck
	goto pd
pe:
	*(*int32)(unsafe.Add(a, uint32(au+68))) = ck
	goto pf
hq:
	*(*int32)(unsafe.Add(a, uint32(fC+8))) = ck
	goto hr
g1:
	xL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c3 != 1 {
		goto pg
	}
	xN = ls
ph:
	lw = *(*int32)(unsafe.Add(a, uint32(xL+xN<<4)+4))
	if lw == 0 {
		goto cw
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(lw)+4))
	Sz = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(Sy)+4)) = Sz
cw:
	lx = 4
	xO = 0
	xP = c3
pi:
	SA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	xQ = *(*int32)(unsafe.Add(a, uint32(SA+lx)))
	if xQ != 0 {
		goto pj
	}
	ly = xP
pk:
	xR = xO + 1
	if xR < ly {
		lx = lx + 16
		xO = xR
		xP = ly
		goto pi
	}
	goto g2
pg:
	fD = xL + 20
	xM = ls
pl:
	lt = *(*int32)(unsafe.Add(a, uint32(fD-16)))
	if lt != 0 {
		goto pm
	}
pn:
	lu = *(*int32)(unsafe.Add(a, uint32(fD)))
	if lu != 0 {
		goto po
	}
pp:
	lv = xM + 2
	if c3&2147483646 != lv {
		fD = fD + 32
		xM = lv
		goto pl
	}
	if c3&1 == 0 {
		goto cw
	}
	xN = lv
	goto ph
pm:
	Su = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	Sv = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(Su)+4)) = Sv
	goto pn
po:
	Sw = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	Sx = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(Sw)+4)) = Sx
	goto pp
pj:
	SB = *(*int32)(unsafe.Add(a, uint32(xQ)+4))
	SC = *(*int32)(unsafe.Add(a, uint32(SB)))
	SD = *(*int32)(unsafe.Add(a, uint32(SC)+228))
	SE = *(*int32)(unsafe.Add(a, uint32(SD)+52))
	SF = *(*int32)(unsafe.Add(a, _consts[242]))
	m.T0[SF].(func(*base.Module, int32))(m, SE)
	a = m.M
	SG = m.ExcPending
	if SG != 0 {
		goto a
	}
	SH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ly = SH
	goto pk
bp:
	agl = int64(*(*int32)(unsafe.Add(a, uint32(d)+276)))
	Fn20676(m, f, agl)
	a = m.M
	S1 = m.ExcPending
	if S1 != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
gM:
	SI = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if SI == 14073 {
		goto bp
	}
	Fn20676(m, f, 0)
	a = m.M
	SJ = m.ExcPending
	if SJ != 0 {
		goto a
	}
	p = c
	l = d
	q = b
	o = g
	goto c
as:
	SX = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	lG = c4
	fG = SX
	Hx = g8
	goto gQ
gN:
	c4 = b + 1
	g8 = -1
	goto as
gO:
	c4 = b + 1
	g8 = dP
	goto as
gP:
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if SK|32 != 120 {
		c4 = b
		g8 = dP
		goto as
	}
	SL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	SM = int32(*(*uint8)(unsafe.Add(a, uint32(SL)+uint32(_consts[264]))))
	if SM&8 == 0 {
		c4 = b
		g8 = dP
		goto as
	}
	av = b
pq:
	xT = av + 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(av+2))))
	if fF == 48 {
		av = xT
		goto pq
	}
	xU = 0
	SN = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[264]))))
	if SN&8 == xU {
		aT = xU
		aU = xS
		goto z
	}
	xV = 1
	xW = (int32(uint32(base.I32_extend8_s(fF<<(uint(xV)%32)))>>7)&9 + fF) & 15
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(av+3))))
	SO = int32(*(*uint8)(unsafe.Add(a, uint32(lz)+uint32(_consts[264]))))
	if SO&8 == 0 {
		aT = xW
		aU = xV
		goto z
	}
	xX = 4
	xY = (int32(uint32(base.I32_extend8_s(lz<<1))>>7)&9+lz)&15 | xW<<(uint(xX)%32)
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(av+xX))))
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(lA)+uint32(_consts[264]))))
	if SP&8 == 0 {
		goto pr
	}
	xZ = (int32(uint32(base.I32_extend8_s(lA<<1))>>7)&9+lA)&15 | xY<<4
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(av+5))))
	SQ = int32(*(*uint8)(unsafe.Add(a, uint32(lB)+uint32(_consts[264]))))
	if SQ&8 == 0 {
		aT = xZ
		aU = 3
		goto z
	}
	x0 = 4
	x1 = (int32(uint32(base.I32_extend8_s(lB<<1))>>7)&9+lB)&15 | xZ<<(uint(x0)%32)
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(av+6))))
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(lC)+uint32(_consts[264]))))
	if SR&8 == 0 {
		aT = x1
		aU = x0
		goto z
	}
	x2 = 7
	x3 = (int32(uint32(base.I32_extend8_s(lC<<1))>>(uint(x2)%32))&9+lC)&15 | x1<<4
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(av+x2))))
	SS = int32(*(*uint8)(unsafe.Add(a, uint32(lD)+uint32(_consts[264]))))
	if SS&8 == 0 {
		goto ps
	}
	x4 = (int32(uint32(base.I32_extend8_s(lD<<1))>>7)&9+lD)&15 | x3<<4
	Fn = 8
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(av+Fn))))
	ST = int32(*(*uint8)(unsafe.Add(a, uint32(lE)+uint32(_consts[264]))))
	if ST&Fn == 0 {
		aT = x4
		aU = 6
		goto z
	}
	x5 = 7
	x6 = 9
	x7 = (int32(uint32(base.I32_extend8_s(lE<<1))>>(uint(x5)%32))&x6+lE)&15 | x4<<4
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(av+x6))))
	SU = int32(*(*uint8)(unsafe.Add(a, uint32(lF)+uint32(_consts[264]))))
	if SU&8 == 0 {
		aT = x7
		aU = x5
		goto z
	}
	x8 = x7 << 4
	if x8 < 0 {
		goto P
	}
	aT = x8 | (int32(uint32(base.I32_extend8_s(lF<<1))>>7)&9+lF)&15
	aU = 8
z:
	SV = int32(*(*uint8)(unsafe.Add(a, uint32(xT+aU+1))))
	SW = int32(*(*uint8)(unsafe.Add(a, uint32(SV)+uint32(_consts[264]))))
	if SW&8 == 0 {
		yk = aT
		goto gV
	}
	goto P
pr:
	aT = xY
	aU = 2
	goto z
ps:
	aT = x3
	aU = 5
	goto z
gR:
	x9 = lG
pt:
	lH = x9 + 1
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	if ya == 48 {
		x9 = lH
		goto pt
	}
	ad = lH
	lI = ya
	goto gS
gT:
	HH = 0 - L
	goto gU
gW:
	yl = c5
	goto gX
gY:
	ym = 14073
	goto gZ
gA:
	yn = r
	goto gB
Z:
	ys = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ys
	Tb = Fn20421(m, f, ys, yn, c6, 1)
	a = m.M
	Tc = m.ExcPending
	if Tc != 0 {
		goto a
	}
	Td = Fn20420(m, f, 86, 1, 3)
	a = m.M
	Te = m.ExcPending
	if Te != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
bl:
	c6 = 0
	goto Z
bm:
	fI = fI + 1
	goto gC
gD:
	if lJ != 0 {
		goto bm
	}
	c6 = 1
	goto Z
bn:
	fJ = fJ + 1
	goto gE
gF:
	if lK != 0 {
		goto bn
	}
	c6 = 2
	goto Z
bo:
	fK = fK + 1
	goto gG
gH:
	if lL != 0 {
		goto bo
	}
	c6 = 3
	goto Z
gJ:
	if lM != 0 {
		goto gK
	}
	c6 = -1
	goto Z
gy:
	yy = yx - 1
	if yy != 0 {
		yx = yy
		lO = lO + 20
		goto gx
	}
	i = c
	h = d
	j = b
	k = g
	goto b
bk:
	l5 = Fn20129(m, f, 3, 23786832)
	a = m.M
	TK = m.ExcPending
	if TK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = lP
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = r
	y5 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if y5 < 2 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	y7 = y5 - 1
	l6 = y6 + 20
pu:
	TL = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	if TL != 168 {
		goto pv
	}
	TM = 189
	*(*uint8)(unsafe.Add(a, uint32(y6)+20)) = uint8(TM)
	i = c
	h = d
	j = b
	k = g
	goto b
at:
	TF = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	lX = c7
	fO = TF
	HI = g9
	goto gp
gl:
	c7 = b + 1
	g9 = -1
	goto at
gm:
	c7 = b + 1
	g9 = dQ
	goto at
gn:
	Ts = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Ts|32 != 120 {
		c7 = b
		g9 = dQ
		goto at
	}
	Tt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	Tu = int32(*(*uint8)(unsafe.Add(a, uint32(Tt)+uint32(_consts[264]))))
	if Tu&8 == 0 {
		c7 = b
		g9 = dQ
		goto at
	}
	aw = b
pw:
	yC = aw + 1
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(aw+2))))
	if fN == 48 {
		aw = yC
		goto pw
	}
	yD = 0
	Tv = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+uint32(_consts[264]))))
	if Tv&8 == yD {
		aV = yD
		aW = yB
		goto A
	}
	yE = 1
	yF = (int32(uint32(base.I32_extend8_s(fN<<(uint(yE)%32)))>>7)&9 + fN) & 15
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(lQ)+uint32(_consts[264]))))
	if Tw&8 == 0 {
		aV = yF
		aW = yE
		goto A
	}
	yG = 4
	yH = (int32(uint32(base.I32_extend8_s(lQ<<1))>>7)&9+lQ)&15 | yF<<(uint(yG)%32)
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(aw+yG))))
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(lR)+uint32(_consts[264]))))
	if Tx&8 == 0 {
		goto px
	}
	yI = (int32(uint32(base.I32_extend8_s(lR<<1))>>7)&9+lR)&15 | yH<<4
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(aw+5))))
	Ty = int32(*(*uint8)(unsafe.Add(a, uint32(lS)+uint32(_consts[264]))))
	if Ty&8 == 0 {
		aV = yI
		aW = 3
		goto A
	}
	yJ = 4
	yK = (int32(uint32(base.I32_extend8_s(lS<<1))>>7)&9+lS)&15 | yI<<(uint(yJ)%32)
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(aw+6))))
	Tz = int32(*(*uint8)(unsafe.Add(a, uint32(lT)+uint32(_consts[264]))))
	if Tz&8 == 0 {
		aV = yK
		aW = yJ
		goto A
	}
	yL = 7
	yM = (int32(uint32(base.I32_extend8_s(lT<<1))>>(uint(yL)%32))&9+lT)&15 | yK<<4
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(aw+yL))))
	TA = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+uint32(_consts[264]))))
	if TA&8 == 0 {
		goto py
	}
	yN = (int32(uint32(base.I32_extend8_s(lU<<1))>>7)&9+lU)&15 | yM<<4
	Fo = 8
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(aw+Fo))))
	TB = int32(*(*uint8)(unsafe.Add(a, uint32(lV)+uint32(_consts[264]))))
	if TB&Fo == 0 {
		aV = yN
		aW = 6
		goto A
	}
	yO = 7
	yP = 9
	yQ = (int32(uint32(base.I32_extend8_s(lV<<1))>>(uint(yO)%32))&yP+lV)&15 | yN<<4
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(aw+yP))))
	TC = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[264]))))
	if TC&8 == 0 {
		aV = yQ
		aW = yO
		goto A
	}
	yR = yQ << 4
	if yR < 0 {
		goto O
	}
	aV = yR | (int32(uint32(base.I32_extend8_s(lW<<1))>>7)&9+lW)&15
	aW = 8
A:
	TD = int32(*(*uint8)(unsafe.Add(a, uint32(yC+aW+1))))
	TE = int32(*(*uint8)(unsafe.Add(a, uint32(TD)+uint32(_consts[264]))))
	if TE&8 == 0 {
		y3 = aV
		goto gu
	}
	goto O
px:
	aV = yH
	aW = 2
	goto A
py:
	aV = yM
	aW = 5
	goto A
gq:
	yS = lX
pz:
	lY = yS + 1
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(lY))))
	if yT == 48 {
		yS = lY
		goto pz
	}
	ae = lY
	lZ = yT
	goto gr
gs:
	HS = 0 - N
	goto gt
pv:
	y8 = y7 - 1
	if y8 != 0 {
		y7 = y8
		l6 = l6 + 20
		goto pu
	}
	i = c
	h = d
	j = b
	k = g
	goto b
f7:
	TN = Fn20422(m, l0)
	a = m.M
	TO = m.ExcPending
	if TO != 0 {
		goto a
	}
	if TN != 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	TP = *(*int32)(unsafe.Add(a, uint32(l0)))
	TQ = int32(*(*uint8)(unsafe.Add(a, uint32(TP)+84)))
	TR = *(*int32)(unsafe.Add(a, uint32(TQ<<3)+uint32(_consts[295])))
	Fn20674(m, f, TR)
	a = m.M
	TS = m.ExcPending
	if TS != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
bg:
	fP = fP + 1
	goto f8
f9:
	if l7 != 0 {
		goto bg
	}
	bs = 23786752
	goto C
pA:
	fR = 0
pB:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(fR+b))))
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[296]))))
	if l9 != zb {
		goto pC
	}
	if l9 == 0 {
		goto pD
	}
pE:
	fR = fR + 1
	goto pB
bh:
	fQ = fQ + 1
	goto ga
gb:
	TW = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+uint32(_consts[212]))))
	TX = int32(*(*uint8)(unsafe.Add(a, uint32(za)+uint32(_consts[212]))))
	if TW == TX {
		goto bh
	}
	goto pA
pF:
	fS = 0
pG:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(fS+b))))
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+uint32(_consts[297]))))
	if ma != zc {
		goto pH
	}
	if ma == 0 {
		goto pI
	}
pJ:
	fS = fS + 1
	goto pG
pD:
	bs = 23786768
	goto C
pC:
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+uint32(_consts[212]))))
	TZ = int32(*(*uint8)(unsafe.Add(a, uint32(zb)+uint32(_consts[212]))))
	if TY == TZ {
		goto pE
	}
	goto pF
pK:
	fT = 0
pL:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(fT+b))))
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[298]))))
	if mb != zd {
		goto pM
	}
	if mb == 0 {
		goto pN
	}
pO:
	fT = fT + 1
	goto pL
pI:
	bs = 23786776
	goto C
pH:
	T1 = int32(*(*uint8)(unsafe.Add(a, uint32(ma)+uint32(_consts[212]))))
	T2 = int32(*(*uint8)(unsafe.Add(a, uint32(zc)+uint32(_consts[212]))))
	if T1 == T2 {
		goto pJ
	}
	goto pK
pP:
	fU = 0
pQ:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(fU+b))))
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[299]))))
	if mc != ze {
		goto pR
	}
	if mc == 0 {
		goto pS
	}
pT:
	fU = fU + 1
	goto pQ
pN:
	bs = 23786784
	goto C
pM:
	T3 = int32(*(*uint8)(unsafe.Add(a, uint32(mb)+uint32(_consts[212]))))
	T4 = int32(*(*uint8)(unsafe.Add(a, uint32(zd)+uint32(_consts[212]))))
	if T3 == T4 {
		goto pO
	}
	goto pP
pU:
	fV = 0
pV:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(fV+b))))
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[300]))))
	if md != zf {
		goto pW
	}
	if md == 0 {
		goto pX
	}
pY:
	fV = fV + 1
	goto pV
pS:
	bs = 23786792
	goto C
pR:
	T5 = int32(*(*uint8)(unsafe.Add(a, uint32(mc)+uint32(_consts[212]))))
	T6 = int32(*(*uint8)(unsafe.Add(a, uint32(ze)+uint32(_consts[212]))))
	if T5 == T6 {
		goto pT
	}
	goto pU
pZ:
	fW = 0
p0:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(fW+b))))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[301]))))
	if me != zg {
		goto p1
	}
	if me == 0 {
		goto p2
	}
p3:
	fW = fW + 1
	goto p0
pX:
	bs = 23786800
	goto C
pW:
	T7 = int32(*(*uint8)(unsafe.Add(a, uint32(md)+uint32(_consts[212]))))
	T8 = int32(*(*uint8)(unsafe.Add(a, uint32(zf)+uint32(_consts[212]))))
	if T7 == T8 {
		goto pY
	}
	goto pZ
p2:
	bs = 23786808
	goto C
p1:
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(me)+uint32(_consts[212]))))
	Ua = int32(*(*uint8)(unsafe.Add(a, uint32(zg)+uint32(_consts[212]))))
	if T9 == Ua {
		goto p3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = b
	Fn19984(m, l0, 8573638, c+448)
	a = m.M
	Ub = m.ExcPending
	if Ub != 0 {
		goto a
	}
	i = c
	h = d
	j = b
	k = g
	goto b
gc:
	fX = zh
	goto gd
p4:
	p = c
	l = d
	q = b
	o = g
	goto c
ge:
	Ue = *(*int32)(unsafe.Add(a, uint32(d)+432))
	Uf = base.I32_rem_u_s(int32(-1458796171), Ue)
	zj = zi + Uf<<3
	zk = zj
	zl = zj + 4
	goto gf
aF:
	zs = *(*int32)(unsafe.Add(a, uint32(mg)+8))
	zt = 20
	if zs != 0 {
		goto p5
	}
	zu = 0
p6:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = zu
	zv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if zv != 0 {
		goto p7
	}
p8:
	goto p4
p9:
	mg = zm
	goto aF
bi:
	zr = zp - 1
	if zr != 0 {
		zo = fY
		zp = zr
		goto gg
	}
	goto p9
gi:
	if mf != 0 {
		goto gj
	}
	mg = fY
	goto aF
p5:
	zu = zs + fX*zt - zt
	goto p6
p7:
	f0 = zv
qa:
	Uk = int32(*(*uint16)(unsafe.Add(a, uint32(f0)+152)))
	Ul = Uk&65532 | 2
	*(*uint16)(unsafe.Add(a, uint32(f0)+152)) = uint16(Ul)
	zw = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	if zw != 0 {
		f0 = zw
		goto qa
	}
	goto p8
au:
	UA = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	mp = c8
	f3 = UA
	HT = ha
	goto eR
eO:
	c8 = aX + 1
	ha = -1
	goto au
eP:
	c8 = aX + 1
	ha = dR
	goto au
eQ:
	Un = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if Un|32 != 120 {
		c8 = aX
		ha = dR
		goto au
	}
	Uo = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(Uo)+uint32(_consts[264]))))
	if Up&8 == 0 {
		c8 = aX
		ha = dR
		goto au
	}
	ax = aX
qb:
	zz = ax + 1
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+2))))
	if f2 == 48 {
		ax = zz
		goto qb
	}
	zA = 0
	Uq = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+uint32(_consts[264]))))
	if Uq&8 == zA {
		aY = zA
		aZ = cm
		goto B
	}
	zB = 1
	zC = (int32(uint32(base.I32_extend8_s(f2<<(uint(zB)%32)))>>7)&9 + f2) & 15
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(ax+3))))
	Ur = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+uint32(_consts[264]))))
	if Ur&8 == 0 {
		aY = zC
		aZ = zB
		goto B
	}
	zD = 4
	zE = (int32(uint32(base.I32_extend8_s(mi<<1))>>7)&9+mi)&15 | zC<<(uint(zD)%32)
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(ax+zD))))
	Us = int32(*(*uint8)(unsafe.Add(a, uint32(mj)+uint32(_consts[264]))))
	if Us&8 == 0 {
		goto qc
	}
	zF = (int32(uint32(base.I32_extend8_s(mj<<1))>>7)&9+mj)&15 | zE<<4
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(ax+5))))
	Ut = int32(*(*uint8)(unsafe.Add(a, uint32(mk)+uint32(_consts[264]))))
	if Ut&8 == 0 {
		aY = zF
		aZ = 3
		goto B
	}
	zG = 4
	zH = (int32(uint32(base.I32_extend8_s(mk<<1))>>7)&9+mk)&15 | zF<<(uint(zG)%32)
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(ax+6))))
	Uu = int32(*(*uint8)(unsafe.Add(a, uint32(ml)+uint32(_consts[264]))))
	if Uu&8 == 0 {
		aY = zH
		aZ = zG
		goto B
	}
	zI = 7
	zJ = (int32(uint32(base.I32_extend8_s(ml<<1))>>(uint(zI)%32))&9+ml)&15 | zH<<4
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ax+zI))))
	Uv = int32(*(*uint8)(unsafe.Add(a, uint32(mm)+uint32(_consts[264]))))
	if Uv&8 == 0 {
		goto qd
	}
	zK = (int32(uint32(base.I32_extend8_s(mm<<1))>>7)&9+mm)&15 | zJ<<4
	Fp = 8
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(ax+Fp))))
	Uw = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+uint32(_consts[264]))))
	if Uw&Fp == 0 {
		aY = zK
		aZ = 6
		goto B
	}
	zL = 7
	zM = 9
	zN = (int32(uint32(base.I32_extend8_s(mn<<1))>>(uint(zL)%32))&zM+mn)&15 | zK<<4
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(ax+zM))))
	Ux = int32(*(*uint8)(unsafe.Add(a, uint32(mo)+uint32(_consts[264]))))
	if Ux&8 == 0 {
		aY = zN
		aZ = zL
		goto B
	}
	zO = zN << 4
	if zO < 0 {
		cn = cm
		goto N
	}
	aY = zO | (int32(uint32(base.I32_extend8_s(mo<<1))>>7)&9+mo)&15
	aZ = 8
B:
	Uy = int32(*(*uint8)(unsafe.Add(a, uint32(zz+aZ+1))))
	Uz = int32(*(*uint8)(unsafe.Add(a, uint32(Uy)+uint32(_consts[264]))))
	if Uz&8 == 0 {
		z0 = aY
		goto eW
	}
	cn = cm
	goto N
qc:
	aY = zE
	aZ = 2
	goto B
qd:
	aY = zJ
	aZ = 5
	goto B
eS:
	zP = mp
qe:
	mq = zP + 1
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(mq))))
	if zQ == 48 {
		zP = mq
		goto qe
	}
	af = mq
	mr = zQ
	goto eT
eU:
	H3 = 0 - O
	goto eV
eX:
	z1 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if z1 <= 0 {
		goto qf
	}
	ms = z1
qg:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = ms
	mt = ms
	f4 = mh
	goto bc
qf:
	ms = 100
	goto qg
eY:
	UC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	UD = *(*int32)(unsafe.Add(a, uint32(UC+r<<4)))
	z2 = UD
	goto eZ
e1:
	z5 = a3
	goto e2
e4:
	if f6 == v {
		goto e5
	}
	co = f5
	goto aA
e7:
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = 0
	mv = 1
	goto e8
e9:
	da = mv
	mw = Af
qh:
	db = *(*int32)(unsafe.Add(a, uint32(mw)+8))
	if v != 0 {
		goto qi
	}
	UR = int32(*(*uint8)(unsafe.Add(a, uint32(db)+30)))
	if UR&2 != 0 {
		dc = da
		goto aS
	}
qj:
	US = int32(*(*uint8)(unsafe.Add(a, uint32(db)+28)))
	if US&128 == 0 {
		goto qk
	}
	f7 = da
ql:
	Ah = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if Ah == 0 {
		dc = f7
		goto aS
	}
	mx = cp + 4 + f7<<2
	my = Ah
	Ai = f7
qm:
	UU = *(*int32)(unsafe.Add(a, uint32(my)+44))
	*(*int32)(unsafe.Add(a, uint32(mx))) = UU
	Aj = Ai + 1
	Ak = *(*int32)(unsafe.Add(a, uint32(my)+20))
	if Ak != 0 {
		mx = mx + 4
		my = Ak
		Ai = Aj
		goto qm
	}
	dc = Aj
aS:
	Al = *(*int32)(unsafe.Add(a, uint32(mw)))
	if Al != 0 {
		da = dc
		mw = Al
		goto qh
	}
	f8 = dc
	goto fa
qi:
	if db == v {
		goto qj
	}
	dc = da
	goto aS
qk:
	Ag = da + 1
	UT = *(*int32)(unsafe.Add(a, uint32(db)+20))
	*(*int32)(unsafe.Add(a, uint32(cp+Ag<<2))) = UT
	f7 = Ag
	goto ql
fb:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = mz
	goto fc
fd:
	U0 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*uint16)(unsafe.Add(a, uint32(U0+An*20-18))) = uint16(bS)
	goto fe
ff:
	Aq = 25704920
	goto fg
fi:
	if dd == v {
		goto fj
	}
	df = bt
	goto ac
fk:
	Vk = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	Av = bt
	mE = Vk
	mF = bt + 1
	goto fo
fm:
	As = mD + 1
	At = *(*int32)(unsafe.Add(a, uint32(mC)+20))
	if At != 0 {
		mC = At
		mD = As
		goto fl
	}
	Au = As
	goto fn
fp:
	df = mF
	goto ac
fr:
	Ax = mG + 8
	ga = *(*int32)(unsafe.Add(a, uint32(e)+108))
	Vn = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if Vn <= ga {
		goto qn
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = ga + 1
	Vq = *(*int32)(unsafe.Add(a, uint32(e)+104))
	de = Vq + ga*20
	Ay = 0
	*(*int32)(unsafe.Add(a, uint32(de)+16)) = Ay
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = Aw
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = Ay
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = Ax
	*(*int32)(unsafe.Add(a, uint32(de))) = 54
	Az = ga
qo:
	Vr = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(e)+108))
	Vs = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if Vs <= gb {
		goto qp
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = gb + 1
	Vv = *(*int32)(unsafe.Add(a, uint32(e)+104))
	mH = Vv + gb*20
	*(*int32)(unsafe.Add(a, uint32(mH)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(mH)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(mH))) = 118
	mI = gb
qq:
	Vw = *(*int32)(unsafe.Add(a, uint32(e)))
	Vx = int32(*(*uint8)(unsafe.Add(a, uint32(Vw)+87)))
	if Vx == 0 {
		goto qr
	}
qs:
	mJ = *(*int32)(unsafe.Add(a, uint32(e)+108))
	VB = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if VB <= mJ {
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = mJ + 1
	VE = *(*int32)(unsafe.Add(a, uint32(e)+104))
	mK = VE + mJ*20
	*(*int32)(unsafe.Add(a, uint32(mK)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(mK)+8)) = 12884901890
	*(*int64)(unsafe.Add(a, uint32(mK))) = 17179869296
qu:
	VF = Fn20681(m, e)
	a = m.M
	VG = m.ExcPending
	if VG != 0 {
		goto a
	}
	VH = *(*int32)(unsafe.Add(a, uint32(e)+108))
	VI = *(*int32)(unsafe.Add(a, uint32(e)))
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(VI)+87)))
	if VJ != 0 {
		goto qv
	}
	VK = *(*int32)(unsafe.Add(a, uint32(e)+104))
	AC = VK + Az*20
qw:
	*(*int32)(unsafe.Add(a, uint32(AC)+8)) = VH
	goto fs
qn:
	Vo = Fn20127(m, e, 54, Ax, 0, Aw)
	a = m.M
	Vp = m.ExcPending
	if Vp != 0 {
		goto a
	}
	Az = Vo
	goto qo
qp:
	AA = 0
	Vt = Fn20127(m, e, 118, AA, 4, AA)
	a = m.M
	Vu = m.ExcPending
	if Vu != 0 {
		goto a
	}
	mI = Vt
	goto qq
qr:
	Vy = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if mI < 0 {
		goto qx
	}
	AB = mI
qy:
	Fn20118(m, e, Vy+AB*20, Vr, 0)
	a = m.M
	VA = m.ExcPending
	if VA != 0 {
		goto a
	}
	goto qs
qx:
	Vz = *(*int32)(unsafe.Add(a, uint32(e)+108))
	AB = Vz - 1
	goto qy
qt:
	VC = Fn20127(m, e, 112, 4, 2, 3)
	a = m.M
	VD = m.ExcPending
	if VD != 0 {
		goto a
	}
	goto qu
qv:
	AC = 25704920
	goto qw
fu:
	if t == v {
		goto fv
	}
	goto q
fx:
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	if AJ != 0 {
		AL = AJ - 1
		*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(AL)
		VQ = *(*int32)(unsafe.Add(a, uint32(n+AL&255<<2)+136))
		cq = VQ
		goto aB
	}
	VP = *(*int32)(unsafe.Add(a, uint32(n)+48))
	AK = VP + 1
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = AK
	cq = AK
	goto aB
fy:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = AM - dh
	AN = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = AN + dh
	cq = AN
	goto aB
fz:
	AR = AQ
	gd = 8
qz:
	mM = *(*int32)(unsafe.Add(a, uint32(e)+108))
	VY = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if VY <= mM {
		goto qA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = mM + 1
	V1 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ge = V1 + mM*20
	AT = 0
	*(*int32)(unsafe.Add(a, uint32(ge)+16)) = AT
	*(*int32)(unsafe.Add(a, uint32(ge)+12)) = AT
	*(*int32)(unsafe.Add(a, uint32(ge)+8)) = gd
	*(*int64)(unsafe.Add(a, uint32(ge))) = 73
qB:
	AU = *(*int32)(unsafe.Add(a, uint32(AR)+20))
	if AU != 0 {
		AR = AU
		gd = gd + 1
		goto qz
	}
	goto fA
qA:
	AS = 0
	VZ = Fn20127(m, e, 73, AS, gd, AS)
	a = m.M
	V0 = m.ExcPending
	if V0 != 0 {
		goto a
	}
	goto qB
fB:
	di = int32(*(*int16)(unsafe.Add(a, uint32(t)+34)))
	if di <= 0 {
		goto qC
	}
	AW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(di) < 4 {
		goto qD
	}
	AX = -1
	cr = AW + 46
	AY = 0
qE:
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	gf = 32
	gg = 0
	V7 = int32(*(*uint8)(unsafe.Add(a, uint32(cr-12))))
	V8 = int32(*(*uint8)(unsafe.Add(a, uint32(cr-24))))
	V9 = int32(*(*uint8)(unsafe.Add(a, uint32(cr-36))))
	mO = base.B2i32(V6&gf == gg) + (base.B2i32(V7&gf == gg) + (base.B2i32(V8&gf == gg) + (AX + base.B2i32(V9&gf == gg))))
	mP = AY + 4
	if di&32764 != mP {
		AX = mO
		cr = cr + 48
		AY = mP
		goto qE
	}
	if di&3 == 0 {
		gh = mO
		goto cx
	}
	AZ = mO
	A0 = mP
qF:
	A1 = AZ
	mQ = AW + A0*12 + 10
	A2 = di & 3
qG:
	Wa = int32(*(*uint8)(unsafe.Add(a, uint32(mQ))))
	A3 = A1 + base.B2i32(Wa&32 == 0)
	A4 = A2 - 1
	if A4 != 0 {
		A1 = A3
		mQ = mQ + 12
		A2 = A4
		goto qG
	}
	gh = A3
cx:
	Wb = int32(*(*int16)(unsafe.Add(a, uint32(t)+32)))
	mS = gh - base.B2i32(gh == Wb)
	goto fD
qC:
	gh = -1
	goto cx
qD:
	AZ = -1
	A0 = 0
	goto qF
fE:
	Wi = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Wj = *(*int32)(unsafe.Add(a, uint32(e)+108))
	A6 = 20
	dj = Wi + Wj*A6 - A6
	goto fF
fG:
	*(*int32)(unsafe.Add(a, _consts[302])) = mT
	Ba = 25704920
	goto fH
fJ:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = az + 1
	mX = *(*int32)(unsafe.Add(a, uint32(n)))
	WF = *(*int32)(unsafe.Add(a, uint32(T)+40))
	Be = *(*int32)(unsafe.Add(a, uint32(WF+mW)))
	if Be != 0 {
		goto qH
	}
	gi = 0
qI:
	WI = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+87)))
	if WI == 0 {
		goto qJ
	}
qK:
	if gi != 0 {
		goto qL
	}
qM:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	goto fK
qH:
	Bf = 0
	WG = Fn20565(m, mX, Be, Bf, Bf)
	a = m.M
	WH = m.ExcPending
	if WH != 0 {
		goto a
	}
	gi = WG
	goto qI
qJ:
	Fn20546(m, n, gi, Bc)
	a = m.M
	WJ = m.ExcPending
	if WJ != 0 {
		goto a
	}
	goto qK
qL:
	Fn19924(m, mX, gi)
	a = m.M
	WK = m.ExcPending
	if WK != 0 {
		goto a
	}
	goto qM
fL:
	WQ = *(*int32)(unsafe.Add(a, uint32(t)+28))
	Bh = WQ & 65536
	a6 = 0
qN:
	WR = int32(*(*int16)(unsafe.Add(a, uint32(t)+32)))
	if a6 == WR {
		goto aT
	}
	gj = a6 * 12
	WS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ah = gj + WS
	if Bh != 0 {
		goto qO
	}
	WT = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	WU = int32(*(*int8)(unsafe.Add(a, uint32(ah)+5)))
	Bk = 0
	Bl = WT
	mY = base.B2i32(65 < WU)
qP:
	if mY|Bl&15 == 0 {
		goto aT
	}
	WV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+10)))
	if WV&32 != 0 {
		goto qQ
	}
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+8)))
	if mZ == 0 {
		goto qR
	}
	*(*int32)(unsafe.Add(a, uint32(s)+508)) = 0
	dk = 5
	WX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+43)))
	if WX != 0 {
		bv = dk
		goto M
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if m0 == 0 {
		bv = dk
		goto M
	}
	WY = *(*int32)(unsafe.Add(a, uint32(m0)))
	if WY < mZ {
		bv = dk
		goto M
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(m0+mZ<<4-8)))
	if Bn == 0 {
		bv = dk
		goto M
	}
	WZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+84)))
	W0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	W1 = Fn20154(m, u, Bn, WZ, W0, s+508)
	a = m.M
	W2 = m.ExcPending
	if W2 != 0 {
		goto a
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(s)+508))
	if m1 == 0 {
		bv = dk
		goto M
	}
	W3 = int32(*(*uint16)(unsafe.Add(a, uint32(m1)+16)))
	Fn20047(m, m1)
	a = m.M
	W4 = m.ExcPending
	if W4 != 0 {
		goto a
	}
	W5 = int32(*(*uint8)(unsafe.Add(a, uint32(W3&63)+uint32(_consts[303]))))
	bv = W5
M:
	W6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if W6&128 != 0 {
		goto qS
	}
	aA = base.I32_extend16_s(a6)
	cs = 0
	if aA < cs {
		m8 = aA
		goto cy
	}
	Xa = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if Xa&32 == 0 {
		m8 = aA
		goto cy
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aA == 0 {
		goto qT
	}
	if 4 <= uint32(aA) {
		goto qU
	}
	Bt = cs
	Bu = cs
qV:
	m7 = Bu*12 + m4 + 10
	Bv = Bt
	Bw = aA & 3
qW:
	Xf = int32(*(*uint16)(unsafe.Add(a, uint32(m7))))
	Bx = 1
	By = int32(uint32(Xf^-1)>>5)&Bx + Bv
	Bz = Bw - Bx
	if Bz != 0 {
		m7 = m7 + 12
		Bv = By
		Bw = Bz
		goto qW
	}
	gp = By
cz:
	Xg = int32(*(*uint8)(unsafe.Add(a, uint32(m4+aA*12)+10)))
	if Xg&32 == 0 {
		goto qX
	}
	Xh = int32(*(*uint16)(unsafe.Add(a, uint32(t)+36)))
	m8 = Xh + (aA - gp)
cy:
	BA = base.I32_extend16_s(m8)
qY:
	m9 = BA
cA:
	bT = m9
	bU = bv
	a7 = az
cB:
	gq = *(*int32)(unsafe.Add(a, uint32(n)+64))
	bV = gq - 2
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = bV
	Xi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if Xi&15 == 0 {
		goto cC
	}
	na = Fn20128(m, e, 18, a7, bV, bT, bU)
	a = m.M
	Xj = m.ExcPending
	if Xj != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if a7 < 0 {
		goto qZ
	}
	if 0 < gr {
		goto q0
	}
q1:
	Xo = Fn20421(m, e, 96, a7, bT, 3)
	a = m.M
	Xp = m.ExcPending
	if Xp != 0 {
		goto a
	}
	Fn20683(m, e, t, a6, 3)
	a = m.M
	Xq = m.ExcPending
	if Xq != 0 {
		goto a
	}
	Xr = Fn20420(m, e, 52, 3, bV)
	a = m.M
	Xs = m.ExcPending
	if Xs != 0 {
		goto a
	}
	nb = Xr
cD:
	Xt = *(*int32)(unsafe.Add(a, uint32(t)))
	Xu = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(s)+404)) = Xu
	*(*int32)(unsafe.Add(a, uint32(s)+400)) = Xt
	BB = 0
	Xv = Fn20114(m, u, 8562347, s+400)
	a = m.M
	Xw = m.ExcPending
	if Xw != 0 {
		goto a
	}
	Xx = Fn20544(m, e, 118, BB, 3, BB, Xv, -7)
	a = m.M
	Xy = m.ExcPending
	if Xy != 0 {
		goto a
	}
	if mY == 0 {
		goto cC
	}
	Fn20561(m, e, gq-1)
	a = m.M
	Xz = m.ExcPending
	if Xz != 0 {
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(e)+108))
	XA = *(*int32)(unsafe.Add(a, uint32(e)))
	XB = int32(*(*uint8)(unsafe.Add(a, uint32(XA)+87)))
	if XB != 0 {
		goto q2
	}
	BC = *(*int32)(unsafe.Add(a, uint32(e)+104))
	BD = 20
	*(*int32)(unsafe.Add(a, uint32(BC+na*BD)+8)) = nc
	BE = BC + nb*BD
q3:
	*(*int32)(unsafe.Add(a, uint32(BE)+8)) = nc
cC:
	BF = 0
	if Bk != 0 {
		goto q4
	}
	if Bh != 0 {
		goto cE
	}
	BH = int32(*(*int8)(unsafe.Add(a, uint32(ah)+5)))
	if BH == 66 {
		goto q5
	}
	if BH < 67 {
		goto cE
	}
	XX = Fn20128(m, e, 18, a7, bV, bT, bU)
	a = m.M
	XY = m.ExcPending
	if XY != 0 {
		goto a
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if 0 < BJ {
		goto q6
	}
q7:
	if 0 <= a7 {
		goto q8
	}
q9:
	X2 = Fn20544(m, e, 98, 3, 1, 0, 9130494, -1)
	a = m.M
	X3 = m.ExcPending
	if X3 != 0 {
		goto a
	}
	X4 = Fn20128(m, e, 18, -1, bV, 3, bU)
	a = m.M
	X5 = m.ExcPending
	if X5 != 0 {
		goto a
	}
	BK = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if 0 < BK {
		goto ra
	}
rb:
	X8 = *(*int32)(unsafe.Add(a, uint32(t)))
	X9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Ya = *(*int32)(unsafe.Add(a, uint32(X9+gj)))
	*(*int32)(unsafe.Add(a, uint32(s)+388)) = Ya
	*(*int32)(unsafe.Add(a, uint32(s)+384)) = X8
	Yb = Fn20114(m, u, 8562327, s+384)
	a = m.M
	Yc = m.ExcPending
	if Yc != 0 {
		goto a
	}
	nd = Yb
cF:
	Yd = Fn20544(m, e, 118, BF, 3, BF, nd, -7)
	a = m.M
	Ye = m.ExcPending
	if Ye != 0 {
		goto a
	}
cE:
	BL = 0
	BM = BL - gq
	gs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Yf = *(*int32)(unsafe.Add(a, uint32(gs)+64))
	Yg = *(*int32)(unsafe.Add(a, uint32(gs)+68))
	if Yf+Yg < BL {
		goto rc
	}
	Yi = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	Yj = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(Yi+BM<<2))) = Yj
rd:
	BN = 1 - gq
	Yk = Fn20681(m, e)
	a = m.M
	Yl = m.ExcPending
	if Yl != 0 {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Ym = *(*int32)(unsafe.Add(a, uint32(gt)+64))
	Yn = *(*int32)(unsafe.Add(a, uint32(gt)+68))
	if Ym+Yn < 0 {
		goto re
	}
	Yp = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	Yq = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(Yp+BN<<2))) = Yq
aT:
	BO = a6 + 1
	Yr = int32(*(*int16)(unsafe.Add(a, uint32(t)+34)))
	if BO < Yr {
		a6 = BO
		goto qN
	}
	goto fM
qO:
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	Bj = base.B2i32(31 < uint32(Bi))
	Bk = Bj
	Bl = Bi
	mY = Bj
	goto qP
qQ:
	Bm = 3
	Fn20645(m, e, t, az, a6, Bm)
	a = m.M
	WW = m.ExcPending
	if WW != 0 {
		goto a
	}
	bT = Bm
	bU = 5
	a7 = -1
	goto cB
qR:
	bv = 5
	goto M
qS:
	Bo = mN
rf:
	gk = *(*int32)(unsafe.Add(a, uint32(Bo)))
	W7 = int32(*(*uint16)(unsafe.Add(a, uint32(gk)+55)))
	if W7&3 != 2 {
		Bo = gk + 20
		goto rf
	}
	Bp = int32(*(*uint16)(unsafe.Add(a, uint32(gk)+52)))
	if Bp == 0 {
		m9 = -1
		goto cA
	}
	W8 = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	m2 = 0
	m3 = W8
rg:
	W9 = int32(*(*int16)(unsafe.Add(a, uint32(m3))))
	if base.I32_extend16_s(a6) == W9 {
		m9 = m2
		goto cA
	}
	Bq = m2 + 1
	if Bp != Bq {
		m2 = Bq
		m3 = m3 + 2
		goto rg
	}
	bT = -1
	bU = bv
	a7 = az
	goto cB
qT:
	gp = cs
	goto cz
qU:
	ct = m4 + 46
	Br = cs
	Bs = cs
rh:
	Xb = int32(*(*uint16)(unsafe.Add(a, uint32(ct-36))))
	gl = -1
	gm = 5
	gn = 1
	Xc = int32(*(*uint16)(unsafe.Add(a, uint32(ct-24))))
	Xd = int32(*(*uint16)(unsafe.Add(a, uint32(ct-12))))
	Xe = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	m5 = int32(uint32(Xb^gl)>>(uint(gm)%32))&gn + Br + int32(uint32(Xc^gl)>>(uint(gm)%32))&gn + int32(uint32(Xd^gl)>>(uint(gm)%32))&gn + int32(uint32(Xe^gl)>>(uint(gm)%32))&gn
	m6 = Bs + 4
	if aA&32764 != m6 {
		ct = ct + 48
		Br = m5
		Bs = m6
		goto rh
	}
	if aA&3 == 0 {
		gp = m5
		goto cz
	}
	Bt = m5
	Bu = m6
	goto qV
qX:
	BA = base.I32_extend16_s(gp)
	goto qY
qZ:
	if gr <= 0 {
		nb = na
		goto cD
	}
	Xk = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Xl = 15
	*(*uint16)(unsafe.Add(a, uint32(Xk+gr*20-18))) = uint16(Xl)
	nb = na
	goto cD
q0:
	Xm = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Xn = 13
	*(*uint16)(unsafe.Add(a, uint32(Xm+gr*20-18))) = uint16(Xn)
	goto q1
q2:
	*(*int32)(unsafe.Add(a, _consts[302])) = nc
	BE = 25704920
	goto q3
q4:
	XC = Fn20128(m, e, 18, a7, bV, bT, bU)
	a = m.M
	XD = m.ExcPending
	if XD != 0 {
		goto a
	}
	BG = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if 0 < BG {
		goto ri
	}
rj:
	XH = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	XI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(XH)>>2)&60)+uint32(_consts[292])))
	XJ = *(*int32)(unsafe.Add(a, uint32(t)))
	XK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	XL = *(*int32)(unsafe.Add(a, uint32(XK+gj)))
	*(*int32)(unsafe.Add(a, uint32(s)+360)) = XL
	*(*int32)(unsafe.Add(a, uint32(s)+356)) = XJ
	*(*int32)(unsafe.Add(a, uint32(s)+352)) = XI
	XM = Fn20114(m, u, 8562305, s+352)
	a = m.M
	XN = m.ExcPending
	if XN != 0 {
		goto a
	}
	nd = XM
	goto cF
ri:
	XE = *(*int32)(unsafe.Add(a, uint32(e)+104))
	XF = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	XG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(XF)>>4))+uint32(_consts[304]))))
	*(*uint16)(unsafe.Add(a, uint32(XE+BG*20-18))) = uint16(XG)
	goto rj
q5:
	XO = Fn20128(m, e, 18, a7, bV, bT, bU)
	a = m.M
	XP = m.ExcPending
	if XP != 0 {
		goto a
	}
	BI = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if 0 < BI {
		goto rk
	}
rl:
	XS = *(*int32)(unsafe.Add(a, uint32(t)))
	XT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	XU = *(*int32)(unsafe.Add(a, uint32(XT+gj)))
	*(*int32)(unsafe.Add(a, uint32(s)+372)) = XU
	*(*int32)(unsafe.Add(a, uint32(s)+368)) = XS
	XV = Fn20114(m, u, 8562367, s+368)
	a = m.M
	XW = m.ExcPending
	if XW != 0 {
		goto a
	}
	nd = XV
	goto cF
rk:
	XQ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	XR = 28
	*(*uint16)(unsafe.Add(a, uint32(XQ+BI*20-18))) = uint16(XR)
	goto rl
q6:
	XZ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	X0 = 27
	*(*uint16)(unsafe.Add(a, uint32(XZ+BJ*20-18))) = uint16(X0)
	goto q7
q8:
	Fn20645(m, e, t, az, a6, 3)
	a = m.M
	X1 = m.ExcPending
	if X1 != 0 {
		goto a
	}
	goto q9
ra:
	X6 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	X7 = 28
	*(*uint16)(unsafe.Add(a, uint32(X6+BK*20-18))) = uint16(X7)
	goto rb
rc:
	Fn20684(m, gs, e, BM)
	a = m.M
	Yh = m.ExcPending
	if Yh != 0 {
		goto a
	}
	goto rd
re:
	Fn20684(m, gt, e, BN)
	a = m.M
	Yo = m.ExcPending
	if Yo != 0 {
		goto a
	}
	goto aT
fN:
	BQ = 1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = az + BQ
	BR = *(*int32)(unsafe.Add(a, uint32(n)+64))
	BS = 2
	ne = BR - BS
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ne
	BT = BR - BQ
	nf = *(*int32)(unsafe.Add(a, uint32(dl)))
	if BS <= nf {
		goto rm
	}
rn:
	Yx = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	Fn20685(m, n, Yx, ne, 16)
	a = m.M
	Yy = m.ExcPending
	if Yy != 0 {
		goto a
	}
	Fn20608(m, e, BT)
	a = m.M
	Yz = m.ExcPending
	if Yz != 0 {
		goto a
	}
	nh = 0
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = nh
	YA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+336)) = YA
	YB = Fn20114(m, u, 8566793, s+336)
	a = m.M
	YC = m.ExcPending
	if YC != 0 {
		goto a
	}
	YD = Fn20544(m, e, 118, nh, 3, nh, YB, -7)
	a = m.M
	YE = m.ExcPending
	if YE != 0 {
		goto a
	}
	YF = Fn20681(m, e)
	a = m.M
	YG = m.ExcPending
	if YG != 0 {
		goto a
	}
	Fn20608(m, e, ne)
	a = m.M
	YH = m.ExcPending
	if YH != 0 {
		goto a
	}
	goto fO
rm:
	BU = nf + 1
	ng = dl + nf<<4 - 8
ro:
	Yv = *(*int32)(unsafe.Add(a, uint32(ng)))
	Fn20621(m, n, Yv, BT, 0)
	a = m.M
	Yw = m.ExcPending
	if Yw != 0 {
		goto a
	}
	BV = BU - 1
	if 2 < uint32(BV) {
		BU = BV
		ng = ng - 16
		goto ro
	}
	goto rn
fQ:
	BZ = gu + 8
	YJ = *(*int32)(unsafe.Add(a, uint32(s)+516))
	B0 = 0
	a8 = Fn20686(m, n, w, YJ, B0, B0, s+508, nj, ni)
	a = m.M
	YK = m.ExcPending
	if YK != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(e)+108))
	YL = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if YL <= nk {
		goto rp
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = nk + 1
	YO = *(*int32)(unsafe.Add(a, uint32(e)+104))
	gv = YO + nk*20
	*(*int32)(unsafe.Add(a, uint32(gv)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(gv)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = BZ
	*(*int32)(unsafe.Add(a, uint32(gv))) = 88
rq:
	YP = *(*int32)(unsafe.Add(a, uint32(s)+512))
	a9 = YP + gu
	B1 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	nl = *(*int32)(unsafe.Add(a, uint32(e)+108))
	YQ = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if YQ <= nl {
		goto rr
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = nl + 1
	YT = *(*int32)(unsafe.Add(a, uint32(e)+104))
	dm = YT + nl*20
	*(*int32)(unsafe.Add(a, uint32(dm)+16)) = B1
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(dm))) = 64797
rs:
	gw = *(*int32)(unsafe.Add(a, uint32(e)+108))
	YU = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if YU <= gw {
		goto rt
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = gw + 1
	YX = *(*int32)(unsafe.Add(a, uint32(e)+104))
	dn = YX + gw*20
	*(*int32)(unsafe.Add(a, uint32(dn)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(dn))) = 47
	B2 = gw
ru:
	YY = *(*int32)(unsafe.Add(a, uint32(e)))
	YZ = int32(*(*uint8)(unsafe.Add(a, uint32(YY)+87)))
	if YZ != 0 {
		goto cG
	}
	Y0 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Y1 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	nm = Y0 + Y1*20
	B3 = nm - 19
	Y2 = int32(*(*uint8)(unsafe.Add(a, uint32(B3))))
	if Y2 != 0 {
		goto rv
	}
	Y4 = 250
	*(*uint8)(unsafe.Add(a, uint32(B3))) = uint8(Y4)
	*(*int32)(unsafe.Add(a, uint32(nm-4))) = w
cG:
	Y5 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(s)+320)) = Y5
	B4 = 0
	Y6 = Fn20114(m, u, 9291972, s+320)
	a = m.M
	Y7 = m.ExcPending
	if Y7 != 0 {
		goto a
	}
	Y8 = Fn20544(m, e, 118, B4, 3, B4, Y6, -7)
	a = m.M
	Y9 = m.ExcPending
	if Y9 != 0 {
		goto a
	}
	nn = *(*int32)(unsafe.Add(a, uint32(e)+108))
	Za = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if Za <= nn {
		goto rw
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = nn + 1
	Zd = *(*int32)(unsafe.Add(a, uint32(e)+104))
	no = Zd + nn*20
	*(*int32)(unsafe.Add(a, uint32(no)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(no)+8)) = 12884901891
	*(*int64)(unsafe.Add(a, uint32(no))) = 30064771184
rx:
	Ze = Fn20681(m, e)
	a = m.M
	Zf = m.ExcPending
	if Zf != 0 {
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(e)+108))
	Zg = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if Zg <= np {
		goto ry
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = np + 1
	Zj = *(*int32)(unsafe.Add(a, uint32(e)+104))
	gx = Zj + np*20
	B7 = 0
	*(*int32)(unsafe.Add(a, uint32(gx)+16)) = B7
	*(*int32)(unsafe.Add(a, uint32(gx)+12)) = B7
	*(*int32)(unsafe.Add(a, uint32(gx)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(gx))) = 9
rz:
	do = *(*int32)(unsafe.Add(a, uint32(e)+108))
	Zk = *(*int32)(unsafe.Add(a, uint32(e)))
	Zl = int32(*(*uint8)(unsafe.Add(a, uint32(Zk)+87)))
	if Zl != 0 {
		goto rA
	}
	Zm = *(*int32)(unsafe.Add(a, uint32(e)+104))
	B8 = Zm + B2*20
rB:
	*(*int32)(unsafe.Add(a, uint32(B8)+8)) = do
	Zn = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if Zn <= do {
		goto rC
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = do + 1
	Zq = *(*int32)(unsafe.Add(a, uint32(e)+104))
	nq = Zq + do*20
	*(*int32)(unsafe.Add(a, uint32(nq)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nq)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(nq))) = 118
	nr = do
rD:
	Zr = *(*int32)(unsafe.Add(a, uint32(e)))
	Zs = int32(*(*uint8)(unsafe.Add(a, uint32(Zr)+87)))
	if Zs == 0 {
		goto rE
	}
rF:
	ns = *(*int32)(unsafe.Add(a, uint32(e)+108))
	Zw = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if Zw <= ns {
		goto rG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = ns + 1
	Zz = *(*int32)(unsafe.Add(a, uint32(e)+104))
	nt = Zz + ns*20
	*(*int32)(unsafe.Add(a, uint32(nt)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nt)+8)) = 12884901891
	*(*int64)(unsafe.Add(a, uint32(nt))) = 30064771184
rH:
	gy = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ZA = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if ZA <= gy {
		goto rI
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = gy + 1
	ZD = *(*int32)(unsafe.Add(a, uint32(e)+104))
	nu = ZD + gy*20
	*(*int32)(unsafe.Add(a, uint32(nu)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nu)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(nu))) = 118
	nv = gy
rJ:
	ZE = *(*int32)(unsafe.Add(a, uint32(e)))
	ZF = int32(*(*uint8)(unsafe.Add(a, uint32(ZE)+87)))
	if ZF == 0 {
		goto rK
	}
rL:
	nw = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ZJ = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if ZJ <= nw {
		goto rM
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = nw + 1
	ZM = *(*int32)(unsafe.Add(a, uint32(e)+104))
	nx = ZM + nw*20
	*(*int32)(unsafe.Add(a, uint32(nx)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nx)+8)) = 12884901891
	*(*int64)(unsafe.Add(a, uint32(nx))) = 17179869296
rN:
	ZN = *(*int32)(unsafe.Add(a, uint32(w)))
	gz = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ZO = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if ZO <= gz {
		goto rO
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = gz + 1
	ZR = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ny = ZR + gz*20
	*(*int32)(unsafe.Add(a, uint32(ny)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ny)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(ny))) = 118
	cu = gz
rP:
	ZS = *(*int32)(unsafe.Add(a, uint32(e)))
	ZT = int32(*(*uint8)(unsafe.Add(a, uint32(ZS)+87)))
	if ZT == 0 {
		goto rQ
	}
rR:
	nz = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ZX = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if ZX <= nz {
		goto rS
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = nz + 1
	Z0 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	nA = Z0 + nz*20
	*(*int32)(unsafe.Add(a, uint32(nA)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(nA)+8)) = 12884901891
	*(*int64)(unsafe.Add(a, uint32(nA))) = 17179869296
rT:
	Ci = 0 - BY
	Z1 = Fn20681(m, e)
	a = m.M
	Z2 = m.ExcPending
	if Z2 != 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z3 = *(*int32)(unsafe.Add(a, uint32(gA)+64))
	Z4 = *(*int32)(unsafe.Add(a, uint32(gA)+68))
	if Z3+Z4 < 0 {
		goto rU
	}
	Z6 = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	Z7 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(Z6+Ci<<2))) = Z7
rV:
	Z8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if Z8&128 == 0 {
		goto rW
	}
rX:
	aan = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if aan == 0 {
		goto cH
	}
	nB = 0
	dp = nB
	nC = nB
	gB = nB
rY:
	aao = *(*int32)(unsafe.Add(a, uint32(w)+32))
	aap = *(*int32)(unsafe.Add(a, uint32(aao+nC)))
	if aap == 23767616 {
		ds = gB
		goto cI
	}
	if gB == 0 {
		goto rZ
	}
	dq = gB
r0:
	nD = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aar = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if aar <= nD {
		goto r1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = nD + 1
	aau = *(*int32)(unsafe.Add(a, uint32(e)+104))
	dr = aau + nD*20
	*(*int32)(unsafe.Add(a, uint32(dr)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(dr))) = 96
r2:
	Cm = dp + a8
	nE = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aav = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if aav <= nE {
		goto r3
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = nE + 1
	aay = *(*int32)(unsafe.Add(a, uint32(e)+104))
	gC = aay + nE*20
	*(*int32)(unsafe.Add(a, uint32(gC)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(gC)+12)) = Cm
	*(*int32)(unsafe.Add(a, uint32(gC)+8)) = dq
	*(*int64)(unsafe.Add(a, uint32(gC))) = 12884901941
	ds = dq
cI:
	Cn = dp + 1
	aaz = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if uint32(Cn) < uint32(aaz) {
		dp = Cn
		nC = nC + 4
		gB = ds
		goto rY
	}
	if ds == 0 {
		goto cH
	}
	aaA = Fn20552(m, e, 9)
	a = m.M
	aaB = m.ExcPending
	if aaB != 0 {
		goto a
	}
	Fn20608(m, e, ds)
	a = m.M
	aaC = m.ExcPending
	if aaC != 0 {
		goto a
	}
	Fn20680(m, e, 3, 9292073)
	a = m.M
	aaD = m.ExcPending
	if aaD != 0 {
		goto a
	}
	Co = 3
	aaE = Fn20421(m, e, 112, 7, Co, Co)
	a = m.M
	aaF = m.ExcPending
	if aaF != 0 {
		goto a
	}
	Fn20680(m, e, 4, 9291913)
	a = m.M
	aaG = m.ExcPending
	if aaG != 0 {
		goto a
	}
	Fn20561(m, e, cu-1)
	a = m.M
	aaH = m.ExcPending
	if aaH != 0 {
		goto a
	}
	aaI = *(*int32)(unsafe.Add(a, uint32(e)))
	aaJ = int32(*(*uint8)(unsafe.Add(a, uint32(aaI)+87)))
	if aaJ != 0 {
		goto r4
	}
	aaK = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Cp = aaK + aaA*20
r5:
	aaL = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(Cp)+8)) = aaL
cH:
	aaM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+54)))
	if aaM != 0 {
		goto r6
	}
r7:
	aba = *(*int32)(unsafe.Add(a, uint32(e)+108))
	abb = *(*int32)(unsafe.Add(a, uint32(e)))
	abc = int32(*(*uint8)(unsafe.Add(a, uint32(abb)+87)))
	if abc != 0 {
		goto r8
	}
	abd = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Cw = abd + Z1*20
r9:
	*(*int32)(unsafe.Add(a, uint32(Cw)+8)) = aba
	Cx = *(*int32)(unsafe.Add(a, uint32(s)+508))
	if Cx == 0 {
		goto cJ
	}
	Cy = Cx ^ -1
	nI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(nI)+12))
	abe = *(*int32)(unsafe.Add(a, uint32(gD)+64))
	abf = *(*int32)(unsafe.Add(a, uint32(gD)+68))
	if abe+abf < 0 {
		goto sa
	}
	abh = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	abi = *(*int32)(unsafe.Add(a, uint32(nI)+108))
	*(*int32)(unsafe.Add(a, uint32(abh+Cy<<2))) = abi
cJ:
	Cz = a8
	CA = w
	goto fR
rp:
	YM = Fn20127(m, e, 88, BZ, 1, 0)
	a = m.M
	YN = m.ExcPending
	if YN != 0 {
		goto a
	}
	goto rq
rr:
	YR = Fn20116(m, e, 29, a9, bW, a8, B1)
	a = m.M
	YS = m.ExcPending
	if YS != 0 {
		goto a
	}
	goto rs
rt:
	YV = Fn20127(m, e, 47, a9, bW, a8)
	a = m.M
	YW = m.ExcPending
	if YW != 0 {
		goto a
	}
	B2 = YV
	goto ru
rv:
	Fn20118(m, e, nm-20, w, -6)
	a = m.M
	Y3 = m.ExcPending
	if Y3 != 0 {
		goto a
	}
	goto cG
rw:
	B5 = 3
	Zb = Fn20127(m, e, 112, 7, B5, B5)
	a = m.M
	Zc = m.ExcPending
	if Zc != 0 {
		goto a
	}
	goto rx
ry:
	B6 = 0
	Zh = Fn20127(m, e, 9, B6, bW, B6)
	a = m.M
	Zi = m.ExcPending
	if Zi != 0 {
		goto a
	}
	goto rz
rA:
	B8 = 25704920
	goto rB
rC:
	B9 = 0
	Zo = Fn20127(m, e, 118, B9, 3, B9)
	a = m.M
	Zp = m.ExcPending
	if Zp != 0 {
		goto a
	}
	nr = Zo
	goto rD
rE:
	Zt = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if nr < 0 {
		goto sb
	}
	Ca = nr
sc:
	Fn20118(m, e, Zt+Ca*20, 9292073, 0)
	a = m.M
	Zv = m.ExcPending
	if Zv != 0 {
		goto a
	}
	goto rF
sb:
	Zu = *(*int32)(unsafe.Add(a, uint32(e)+108))
	Ca = Zu - 1
	goto sc
rG:
	Cb = 3
	Zx = Fn20127(m, e, 112, 7, Cb, Cb)
	a = m.M
	Zy = m.ExcPending
	if Zy != 0 {
		goto a
	}
	goto rH
rI:
	Cc = 0
	ZB = Fn20127(m, e, 118, Cc, 4, Cc)
	a = m.M
	ZC = m.ExcPending
	if ZC != 0 {
		goto a
	}
	nv = ZB
	goto rJ
rK:
	ZG = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if nv < 0 {
		goto sd
	}
	Cd = nv
se:
	Fn20118(m, e, ZG+Cd*20, 9291940, 0)
	a = m.M
	ZI = m.ExcPending
	if ZI != 0 {
		goto a
	}
	goto rL
sd:
	ZH = *(*int32)(unsafe.Add(a, uint32(e)+108))
	Cd = ZH - 1
	goto se
rM:
	Ce = 3
	ZK = Fn20127(m, e, 112, 4, Ce, Ce)
	a = m.M
	ZL = m.ExcPending
	if ZL != 0 {
		goto a
	}
	goto rN
rO:
	Cf = 0
	ZP = Fn20127(m, e, 118, Cf, 4, Cf)
	a = m.M
	ZQ = m.ExcPending
	if ZQ != 0 {
		goto a
	}
	cu = ZP
	goto rP
rQ:
	ZU = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if cu < 0 {
		goto sf
	}
	Cg = cu
sg:
	Fn20118(m, e, ZU+Cg*20, ZN, 0)
	a = m.M
	ZW = m.ExcPending
	if ZW != 0 {
		goto a
	}
	goto rR
sf:
	ZV = *(*int32)(unsafe.Add(a, uint32(e)+108))
	Cg = ZV - 1
	goto sg
rS:
	Ch = 3
	ZY = Fn20127(m, e, 112, 4, Ch, Ch)
	a = m.M
	ZZ = m.ExcPending
	if ZZ != 0 {
		goto a
	}
	goto rT
rU:
	Fn20684(m, gA, e, Ci)
	a = m.M
	Z5 = m.ExcPending
	if Z5 != 0 {
		goto a
	}
	goto rV
rW:
	Z9 = Fn20420(m, e, 144, a9, 3)
	a = m.M
	aaa = m.ExcPending
	if aaa != 0 {
		goto a
	}
	aab = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	aac = Fn20421(m, e, 54, 3, 0, a8+aab-1)
	a = m.M
	aad = m.ExcPending
	if aad != 0 {
		goto a
	}
	Fn20680(m, e, 3, 9292031)
	a = m.M
	aae = m.ExcPending
	if aae != 0 {
		goto a
	}
	Cj = 3
	aaf = Fn20421(m, e, 112, 7, Cj, Cj)
	a = m.M
	aag = m.ExcPending
	if aag != 0 {
		goto a
	}
	Fn20680(m, e, 4, 9291961)
	a = m.M
	aah = m.ExcPending
	if aah != 0 {
		goto a
	}
	Fn20561(m, e, cu-1)
	a = m.M
	aai = m.ExcPending
	if aai != 0 {
		goto a
	}
	aaj = *(*int32)(unsafe.Add(a, uint32(e)))
	aak = int32(*(*uint8)(unsafe.Add(a, uint32(aaj)+87)))
	if aak != 0 {
		goto sh
	}
	aal = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Ck = aal + aac*20
si:
	aam = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(Ck)+8)) = aam
	goto rX
sh:
	Ck = 25704920
	goto si
rZ:
	aaq = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Cl = aaq - 1
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = Cl
	dq = Cl
	goto r0
r1:
	aas = Fn20127(m, e, 96, a9, dp, 3)
	a = m.M
	aat = m.ExcPending
	if aat != 0 {
		goto a
	}
	goto r2
r3:
	aaw = Fn20127(m, e, 53, 3, dq, Cm)
	a = m.M
	aax = m.ExcPending
	if aax != 0 {
		goto a
	}
	ds = dq
	goto cI
r4:
	Cp = 25704920
	goto r5
r6:
	aaN = *(*int32)(unsafe.Add(a, uint32(n)+64))
	cv = aaN - 1
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = cv
	aaO = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if aaO != 0 {
		goto sj
	}
sk:
	aaX = Fn20553(m, e, 40, a9)
	a = m.M
	aaY = m.ExcPending
	if aaY != 0 {
		goto a
	}
	Fn20561(m, e, cv)
	a = m.M
	aaZ = m.ExcPending
	if aaZ != 0 {
		goto a
	}
	aa0 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aa1 = *(*int32)(unsafe.Add(a, uint32(e)))
	aa2 = int32(*(*uint8)(unsafe.Add(a, uint32(aa1)+87)))
	if aa2 != 0 {
		goto sl
	}
	aa3 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Cv = aa3 + aaX*20
sm:
	*(*int32)(unsafe.Add(a, uint32(Cv)+8)) = aa0
	aa4 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	aa5 = Fn20128(m, e, 42, a9, cv, a8, aa4)
	a = m.M
	aa6 = m.ExcPending
	if aa6 != 0 {
		goto a
	}
	Fn20680(m, e, 3, 9291857)
	a = m.M
	aa7 = m.ExcPending
	if aa7 != 0 {
		goto a
	}
	Fn20561(m, e, cu)
	a = m.M
	aa8 = m.ExcPending
	if aa8 != 0 {
		goto a
	}
	Fn20608(m, e, cv)
	a = m.M
	aa9 = m.ExcPending
	if aa9 != 0 {
		goto a
	}
	goto r7
sj:
	Cq = 0
	nF = Cq
	nG = Cq
sn:
	aaP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Cr = int32(*(*int16)(unsafe.Add(a, uint32(aaP+nF))))
	if 0 <= Cr {
		goto so
	}
sp:
	Cs = a8 + nG
	nH = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aaS = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if aaS <= nH {
		goto sq
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = nH + 1
	aaV = *(*int32)(unsafe.Add(a, uint32(e)+104))
	dt = aaV + nH*20
	Ct = 0
	*(*int32)(unsafe.Add(a, uint32(dt)+16)) = Ct
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = Ct
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = Cs
	*(*int32)(unsafe.Add(a, uint32(dt))) = 51
cK:
	Cu = nG + 1
	aaW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if uint32(Cu) < uint32(aaW) {
		nF = nF + 2
		nG = Cu
		goto sn
	}
	goto sk
so:
	aaQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aaR = int32(*(*uint8)(unsafe.Add(a, uint32(aaQ+Cr*12)+4)))
	if aaR&15 != 0 {
		goto cK
	}
	goto sp
sq:
	aaT = Fn20127(m, e, 51, Cs, cv, 0)
	a = m.M
	aaU = m.ExcPending
	if aaU != 0 {
		goto a
	}
	goto cK
sl:
	Cv = 25704920
	goto sm
r8:
	Cw = 25704920
	goto r9
sa:
	Fn20684(m, gD, nI, Cy)
	a = m.M
	abg = m.ExcPending
	if abg != 0 {
		goto a
	}
	goto cJ
fS:
	CD = 25704920
	goto fT
fU:
	if bu == 0 {
		goto q
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	if 7 < uint32(nK) {
		goto q
	}
	abq = nK + 1
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(abq)
	*(*int32)(unsafe.Add(a, uint32(a5+nK<<2))) = bu
	goto q
fW:
	if aB == v {
		goto fX
	}
	goto p
fY:
	abv = *(*int32)(unsafe.Add(a, uint32(aB)+48))
	nM = *(*int32)(unsafe.Add(a, uint32(abv)))
	nN = 0
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(nM))))
	if CG == nN {
		goto sr
	}
	CH = CG
	nO = nM + 1
	CI = nN
ss:
	CJ = (CI + CH&223) * -1640531535
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(nO))))
	if CK != 0 {
		CH = CK
		nO = nO + 1
		CI = CJ
		goto ss
	}
	nP = CJ
st:
	CL = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if CL != 0 {
		goto su
	}
	CN = S + 4
	CO = S + 8
sv:
	CP = *(*int32)(unsafe.Add(a, uint32(CN)))
	if CP != 0 {
		goto sw
	}
sx:
	abD = *(*int32)(unsafe.Add(a, _consts[305]))
	CV = abD
sy:
	if CV == 0 {
		goto p
	}
	goto fZ
sr:
	nP = nN
	goto st
su:
	abw = *(*int32)(unsafe.Add(a, uint32(S)))
	abx = base.I32_rem_u_s(nP, abw)
	CM = CL + abx<<3
	CN = CM
	CO = CM + 4
	goto sv
sw:
	CQ = CO
	CR = CP
sz:
	gE = *(*int32)(unsafe.Add(a, uint32(CQ)))
	aby = *(*int32)(unsafe.Add(a, uint32(gE)+16))
	if nP != aby {
		goto cL
	}
	abz = *(*int32)(unsafe.Add(a, uint32(gE)+12))
	nQ = abz
	nR = nM
sA:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(nQ))))
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(nR))))
	if nS == CS {
		goto sB
	}
	abB = int32(*(*uint8)(unsafe.Add(a, uint32(nS)+uint32(_consts[212]))))
	abC = int32(*(*uint8)(unsafe.Add(a, uint32(CS)+uint32(_consts[212]))))
	if abB != abC {
		goto cL
	}
sC:
	CT = 1
	nQ = nQ + CT
	nR = nR + CT
	goto sA
cL:
	CU = CR - 1
	if CU != 0 {
		CQ = gE
		CR = CU
		goto sz
	}
	goto sx
sB:
	if nS != 0 {
		goto sC
	}
	abA = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	CV = abA
	goto sy
f0:
	CY = 25704920
	goto f1
f2:
	*(*int32)(unsafe.Add(a, uint32(cx)+116)) = 8923353
	C1 = 255
	*(*uint8)(unsafe.Add(a, uint32(cx)+101)) = uint8(C1)
	*(*int32)(unsafe.Add(a, uint32(cx)+56)) = 8721579
	*(*uint8)(unsafe.Add(a, uint32(cx)+41)) = uint8(C1)
	abW = *(*int32)(unsafe.Add(a, uint32(gF)+520))
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = 1 - abW
	goto f3
f4:
	C2 = 25704920
	goto f5
eF:
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = 0
	ab3 = Fn20106(m, b, du+12)
	a = m.M
	ab4 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dv = ab4
	goto bb
ba:
	acb = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[280]))))
	dv = acb
	goto bb
cM:
	if C9 != Da {
		goto az
	}
	if 0|base.B2i32(uint32(b6) < 6) == 0 {
		goto az
	}
	goto ba
sD:
	ab9 = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	aca = int32(*(*uint8)(unsafe.Add(a, uint32(ab9)+uint32(_consts[212]))))
	C9 = 0
	Da = aca
	goto cM
eH:
	ab7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[290]))))
	gG = b
	nY = ab7 + 23786848
	C4 = nX + 1
sE:
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(nY))))
	if C5 == 0 {
		goto sD
	}
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(C5)+uint32(_consts[212]))))
	ab8 = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(ab8)+uint32(_consts[212]))))
	if C6 != C7 {
		C9 = C6
		Da = C7
		goto cM
	}
	gH = 1
	C8 = C4 - gH
	if uint32(gH) < uint32(C8) {
		gG = gG + gH
		nY = nY + gH
		C4 = C8
		goto sE
	}
	goto eI
eJ:
	nZ = 23786928
	goto eK
eL:
	n0 = 12
	goto eM
sF:
	i = c
	h = d
	j = b
	k = g
	goto b
eB:
	Dg = 0
	acn = Fn20112(m, l0, Dg, b, Df)
	a = m.M
	aco = m.ExcPending
	if aco != 0 {
		goto a
	}
	z = acn
	dy = Dg
	goto eC
eD:
	Dh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Di = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if Di == 0 {
		goto sG
	}
	Dj = -1
	n2 = Dh + 12
sH:
	Dk = Dj + 1
	act = *(*int32)(unsafe.Add(a, uint32(n2)))
	if act != Di {
		Dj = Dk
		n2 = n2 + 16
		goto sH
	}
	bA = Dk
sI:
	n3 = *(*int32)(unsafe.Add(a, uint32(Dh+bA<<4)))
	Fn20549(m, l0, bA)
	a = m.M
	acu = m.ExcPending
	if acu != 0 {
		goto a
	}
	acv = *(*int32)(unsafe.Add(a, uint32(z)+20))
	acw = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn20624(m, l0, bA, acv, 0, acw)
	a = m.M
	acx = m.ExcPending
	if acx != 0 {
		goto a
	}
	acy = int32(*(*int16)(unsafe.Add(a, uint32(z)+34)))
	Dl = b7 + acy
	acz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if acz < Dl {
		goto sJ
	}
sK:
	Fn20545(m, l0, 0, bA, z, 114)
	a = m.M
	acA = m.ExcPending
	if acA != 0 {
		goto a
	}
	acB = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn20680(m, f, n1, acB)
	a = m.M
	acC = m.ExcPending
	if acC != 0 {
		goto a
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if Dm == 0 {
		goto sL
	}
	gK = Dm
	gL = 1
sM:
	acD = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	dz = Fn20122(m, d, acD, n3)
	a = m.M
	if dz == 0 {
		goto cN
	}
	Dn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = Dn
	acE = *(*int32)(unsafe.Add(a, uint32(dz)+20))
	acF = *(*int32)(unsafe.Add(a, uint32(dz)))
	Fn20624(m, l0, bA, acE, Dn, acF)
	a = m.M
	acG = m.ExcPending
	if acG != 0 {
		goto a
	}
	acH = Fn20687(m, l0, dz, gK, c+520, 0)
	a = m.M
	acI = m.ExcPending
	if acI != 0 {
		goto a
	}
	if acH != 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if n4 == 0 {
		goto sN
	}
	acK = *(*int32)(unsafe.Add(a, uint32(n4)+44))
	acL = Fn20421(m, f, 114, gL, acK, bA)
	a = m.M
	acM = m.ExcPending
	if acM != 0 {
		goto a
	}
	Fn20644(m, l0, n4)
	a = m.M
	acN = m.ExcPending
	if acN != 0 {
		goto a
	}
cN:
	Do = gL + 1
	Dp = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	if Dp != 0 {
		gK = Dp
		gL = Do
		goto sM
	}
	n5 = Do
sO:
	acO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if acO < n5 {
		goto sP
	}
sQ:
	Dq = Fn20553(m, f, 36, 0)
	a = m.M
	acP = m.ExcPending
	if acP != 0 {
		goto a
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if Dr != 0 {
		goto sR
	}
sS:
	adI = Fn20420(m, f, 40, 0, Dq+1)
	a = m.M
	adJ = m.ExcPending
	if adJ != 0 {
		goto a
	}
	adK = *(*int32)(unsafe.Add(a, uint32(f)+108))
	adL = *(*int32)(unsafe.Add(a, uint32(f)))
	adM = int32(*(*uint8)(unsafe.Add(a, uint32(adL)+87)))
	if adM != 0 {
		goto sT
	}
	adN = *(*int32)(unsafe.Add(a, uint32(f)+104))
	DI = adN + Dq*20
sU:
	*(*int32)(unsafe.Add(a, uint32(DI)+8)) = adK
	if dy != 0 {
		Df = n3
		gJ = dy
		goto a8
	}
	goto sF
sG:
	bA = -32768
	goto sI
sJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Dl
	goto sK
sL:
	n5 = 1
	goto sO
sN:
	Fn20545(m, l0, gL, bA, dz, 114)
	a = m.M
	acJ = m.ExcPending
	if acJ != 0 {
		goto a
	}
	goto cN
sP:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n5
	goto sQ
sR:
	ai = Dr
	dA = 1
sV:
	acQ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	n6 = Fn20122(m, d, acQ, n3)
	a = m.M
	Ds = 0
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = Ds
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = Ds
	if n6 != 0 {
		goto sW
	}
sX:
	Dt = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dB = Dt - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dB
	Du = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	Dv = Du + b7
	acT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if acT < Dv {
		goto sY
	}
	n7 = Du
sZ:
	if 0 < n7 {
		goto s0
	}
	od = n7
s1:
	oe = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if oe != 0 {
		goto s2
	}
	if n6 == 0 {
		goto cO
	}
	ac9 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	ada = Fn20421(m, f, 30, dA, ac9+2, b7)
	a = m.M
	adb = m.ExcPending
	if adb != 0 {
		goto a
	}
	Fn20561(m, f, dB)
	a = m.M
	adc = m.ExcPending
	if adc != 0 {
		goto a
	}
cO:
	add = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if add&128 != 0 {
		goto s3
	}
	DE = 137
s4:
	ade = Fn20420(m, f, DE, 0, gI+2)
	a = m.M
	adf = m.ExcPending
	if adf != 0 {
		goto a
	}
	adg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = dA - 1
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = adg
	Fn20679(m, f, gI+3, 9013953, c+304)
	a = m.M
	adh = m.ExcPending
	if adh != 0 {
		goto a
	}
	of = *(*int32)(unsafe.Add(a, uint32(f)+108))
	adi = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if adi <= of {
		goto s5
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = of + 1
	adl = *(*int32)(unsafe.Add(a, uint32(f)+104))
	gM = adl + of*20
	*(*int32)(unsafe.Add(a, uint32(gM)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(gM)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(gM)+4)) = n1
	*(*int32)(unsafe.Add(a, uint32(gM))) = 86
s6:
	DF = 0
	DG = DF - Dt
	gN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	adm = *(*int32)(unsafe.Add(a, uint32(gN)+64))
	adn = *(*int32)(unsafe.Add(a, uint32(gN)+68))
	if adm+adn < DF {
		goto s7
	}
	adp = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	adq = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(adp+DG<<2))) = adq
s8:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+516))
	if aj == 0 {
		goto av
	}
	adr = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(adr) <= uint32(aj) {
		goto cP
	}
	ads = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(ads) <= uint32(aj) {
		goto s9
	}
	adu = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(aj) < uint32(adu) {
		goto cP
	}
	adv = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(aj))) = adv
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = aj
av:
	DH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if DH != 0 {
		ai = DH
		dA = dA + 1
		goto sV
	}
	goto sS
sW:
	acR = Fn20687(m, l0, n6, ai, c+520, c+516)
	a = m.M
	acS = m.ExcPending
	if acS != 0 {
		goto a
	}
	goto sX
sY:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Dv
	acU = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	n7 = acU
	goto sZ
s0:
	Dw = *(*int32)(unsafe.Add(a, uint32(c)+516))
	n8 = 0
	n9 = ai + 36
	oa = Dw
ta:
	if Dw != 0 {
		goto tb
	}
	Dx = n9
tc:
	acV = *(*int32)(unsafe.Add(a, uint32(Dx)))
	ob = n8 + b7
	Fn20645(m, f, z, 0, acV, ob)
	a = m.M
	acW = m.ExcPending
	if acW != 0 {
		goto a
	}
	oc = *(*int32)(unsafe.Add(a, uint32(f)+108))
	acX = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if acX <= oc {
		goto td
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = oc + 1
	ac0 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	dC = ac0 + oc*20
	Dy = 0
	*(*int32)(unsafe.Add(a, uint32(dC)+16)) = Dy
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = Dy
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = ob
	*(*int32)(unsafe.Add(a, uint32(dC))) = 51
te:
	Dz = n8 + 1
	DA = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if Dz < DA {
		n8 = Dz
		n9 = n9 + 8
		oa = oa + 4
		goto ta
	}
	od = DA
	goto s1
tb:
	Dx = oa
	goto tc
td:
	acY = Fn20127(m, f, 51, ob, dB, 0)
	a = m.M
	acZ = m.ExcPending
	if acZ != 0 {
		goto a
	}
	goto te
s2:
	DB = *(*int32)(unsafe.Add(a, uint32(oe)+16))
	if DB == 0 {
		goto tf
	}
	DC = od
	DD = DB
tg:
	ac4 = Fn20544(m, f, 98, b7, od, 0, DD, DC)
	a = m.M
	ac5 = m.ExcPending
	if ac5 != 0 {
		goto a
	}
	ac6 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	ac7 = Fn20128(m, f, 29, dA, dB, b7, ac6)
	a = m.M
	ac8 = m.ExcPending
	if ac8 != 0 {
		goto a
	}
	goto cO
tf:
	ac1 = Fn20647(m, d, oe)
	a = m.M
	ac2 = m.ExcPending
	if ac2 != 0 {
		goto a
	}
	ac3 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	DC = ac3
	DD = ac1
	goto tg
s3:
	DE = 77
	goto s4
s5:
	adj = Fn20127(m, f, 86, n1, 4, 0)
	a = m.M
	adk = m.ExcPending
	if adk != 0 {
		goto a
	}
	goto s6
s7:
	Fn20684(m, gN, f, DG)
	a = m.M
	ado = m.ExcPending
	if ado != 0 {
		goto a
	}
	goto s8
cP:
	adw = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if adw != 0 {
		goto th
	}
	ady = *(*int32)(unsafe.Add(a, _consts[199]))
	if ady != 0 {
		goto ti
	}
tj:
	adG = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[adG].(func(*base.Module, int32))(m, aj)
	a = m.M
	adH = m.ExcPending
	if adH != 0 {
		goto a
	}
	goto av
s9:
	adt = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(aj))) = adt
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = aj
	goto av
th:
	Fn19923(m, d, aj)
	a = m.M
	adx = m.ExcPending
	if adx != 0 {
		goto a
	}
	goto av
ti:
	adz = *(*int32)(unsafe.Add(a, _consts[218]))
	adA = m.T0[adz].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	adB = m.ExcPending
	if adB != 0 {
		goto a
	}
	adC = 25704416
	adD = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = adD - adA
	adE = 25704452
	adF = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = adF - 1
	goto tj
sT:
	DI = 25704920
	goto sU
eu:
	DN = -32768
	goto ew
ey:
	gO = bB + 40
	oi = 0
tk:
	adT = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	adU = *(*int32)(unsafe.Add(a, uint32(gO-4)))
	DO = 9071876
	adV = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+26)))
	DP = (adV - 7) & 255
	if uint32(DP) <= 3 {
		goto tl
	}
	DQ = DO
tm:
	adX = *(*int32)(unsafe.Add(a, uint32(adT+adU*12)))
	adY = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+25)))
	DR = (adY - 7) & 255
	if uint32(DR) <= 3 {
		goto tn
	}
	DS = DO
to:
	ad0 = *(*int32)(unsafe.Add(a, uint32(gO)))
	ad1 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(c+300))) = 9110303
	*(*int32)(unsafe.Add(a, uint32(c+296))) = DS
	*(*int32)(unsafe.Add(a, uint32(c+292))) = DQ
	*(*int32)(unsafe.Add(a, uint32(c+288))) = ad0
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = adX
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = ad1
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = oh
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = oi
	Fn20679(m, f, 1, 8509696, c+272)
	a = m.M
	ad2 = m.ExcPending
	if ad2 != 0 {
		goto a
	}
	DT = oi + 1
	ad3 = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if DT < ad3 {
		gO = gO + 8
		oi = DT
		goto tk
	}
	goto ez
tl:
	adW = *(*int32)(unsafe.Add(a, uint32(DP<<2)+uint32(_consts[306])))
	DQ = adW
	goto tm
tn:
	adZ = *(*int32)(unsafe.Add(a, uint32(DR<<2)+uint32(_consts[306])))
	DS = adZ
	goto to
eh:
	DY = -1
	goto ei
ek:
	om = DZ
tp:
	bC = om
tq:
	aea = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if aea == 0 {
		goto cQ
	}
	on = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if on&262144 != 0 {
		goto tr
	}
	D0 = 1
ts:
	if D0 == 0 {
		goto cQ
	}
	aeb = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	if aeb == 0 {
		goto tt
	}
	D2 = 8425811
tu:
	aed = *(*int32)(unsafe.Add(a, uint32(bC)+32))
	aee = int32(*(*int16)(unsafe.Add(a, uint32(bC))))
	*(*int32)(unsafe.Add(a, uint32(c+224))) = aee
	*(*int32)(unsafe.Add(a, uint32(c+228))) = on&DY ^ 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = D2
	D3 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = D3
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aed
	aef = *(*int32)(unsafe.Add(a, uint32(on&3<<2)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = aef
	Fn20679(m, f, D3, 8730258, c+208)
	a = m.M
	aeg = m.ExcPending
	if aeg != 0 {
		goto a
	}
cQ:
	D4 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if D4 != 0 {
		bC = D4
		goto tq
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(om)+36))
	if D5 != 0 {
		om = D5
		goto tp
	}
	goto el
tr:
	D0 = gP
	goto ts
tt:
	aec = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if aec != 0 {
		goto tv
	}
	D1 = 8580701
tw:
	D2 = D1
	goto tu
tv:
	D1 = 9005980
	goto tw
en:
	if gP != 0 {
		goto tx
	}
	D9 = 3934208
ty:
	bD = D8
tz:
	aei = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if aei == 0 {
		goto cR
	}
	op = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if op&262144 != 0 {
		goto tA
	}
	Ea = 1
tB:
	if Ea == 0 {
		goto cR
	}
	aej = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	if aej == 0 {
		goto tC
	}
	Ec = 8425811
tD:
	ael = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	aem = int32(*(*int16)(unsafe.Add(a, uint32(bD))))
	*(*int32)(unsafe.Add(a, uint32(bb+16))) = aem
	*(*int32)(unsafe.Add(a, uint32(bb+20))) = op&D9 ^ 2097152
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = Ec
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = ael
	aen = *(*int32)(unsafe.Add(a, uint32(op&3<<2)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = aen
	Fn20679(m, f, 1, 8730258, bb)
	a = m.M
	aeo = m.ExcPending
	if aeo != 0 {
		goto a
	}
cR:
	Ed = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if Ed != 0 {
		bD = Ed
		goto tz
	}
	goto eo
tx:
	D9 = -1
	goto ty
tA:
	Ea = gP
	goto tB
tC:
	aek = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if aek != 0 {
		goto tE
	}
	Eb = 8580701
tF:
	Ec = Eb
	goto tD
tE:
	Eb = 9005980
	goto tF
ec:
	aet = *(*int32)(unsafe.Add(a, uint32(Ej-4)))
	El = 23768686
	aeu = *(*int32)(unsafe.Add(a, uint32(Ek)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(aeu)))
	aev = int32(*(*uint8)(unsafe.Add(a, uint32(ou)+15)))
	if aev != 0 {
		ov = El
		goto cS
	}
	aew = *(*int32)(unsafe.Add(a, uint32(ou)))
	if aew == 25512936 {
		ov = El
		goto cS
	}
	aex = *(*int32)(unsafe.Add(a, uint32(ou)+184))
	ov = aex
cS:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ov
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aet
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = os
	Fn20679(m, f, 1, 8509748, c+176)
	a = m.M
	aey = m.ExcPending
	if aey != 0 {
		goto a
	}
	aez = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ow = aez
	goto ed
d6:
	Eq = -32768
	goto d8
a7:
	EV = *(*int32)(unsafe.Add(a, uint32(bE)+24))
	if EV == 0 {
		goto tG
	}
	aeY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	oM = aeY + 12
	EW = -1
tH:
	EX = EW + 1
	aeZ = *(*int32)(unsafe.Add(a, uint32(oM)))
	if EV != aeZ {
		oM = oM + 16
		EW = EX
		goto tH
	}
	EY = EX
tI:
	o4 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[273])))
	ae0 = base.B2i32(o4 == 0)
	if o4 == 0 {
		goto tJ
	}
	EZ = 6
tK:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = EZ
	if o4 == 0 {
		goto tL
	}
	E0 = 52
tM:
	E1 = int32(*(*uint16)(unsafe.Add(a, uint32(bE+E0))))
	ae1 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Fn20549(m, l0, EY)
	a = m.M
	ae2 = m.ExcPending
	if ae2 != 0 {
		goto a
	}
	if E1 == 0 {
		i = c
		h = d
		j = b
		k = g
		goto b
	}
	oN = 0
	dF = oN
	oO = oN
	oP = oN
tN:
	ae3 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	oQ = int32(*(*int16)(unsafe.Add(a, uint32(ae3+oO))))
	if 0 <= oQ {
		goto tO
	}
	E2 = 0
tP:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = E2
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = oQ
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = dF
	Fn20679(m, f, 1, 9013895, c+128)
	a = m.M
	ae6 = m.ExcPending
	if ae6 != 0 {
		goto a
	}
	if ae0 == 0 {
		goto tQ
	}
tR:
	afd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	afe = Fn20420(m, f, 86, 1, afd)
	a = m.M
	aff = m.ExcPending
	if aff != 0 {
		goto a
	}
	E3 = dF + 1
	if E3 != E1 {
		dF = E3
		oO = oO + 2
		oP = oP + 4
		goto tN
	}
	i = c
	h = d
	j = b
	k = g
	goto b
d1:
	aeJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dE = Eu
tS:
	Ew = base.B2i32(uint32(dE) < 2)
	Ex = aeJ + (dE^Ew)<<4
	gQ = *(*int32)(unsafe.Add(a, uint32(Ex)+12))
	if x == 0 {
		goto aU
	}
	aeK = *(*int32)(unsafe.Add(a, uint32(Ex)))
	oA = aeK
	oB = x
tT:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(oA))))
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(oB))))
	if oC == Ey {
		goto tU
	}
	aeL = int32(*(*uint8)(unsafe.Add(a, uint32(oC)+uint32(_consts[212]))))
	aeM = int32(*(*uint8)(unsafe.Add(a, uint32(Ey)+uint32(_consts[212]))))
	if aeL != aeM {
		goto tV
	}
tW:
	Ez = 1
	oA = oA + Ez
	oB = oB + Ez
	goto tT
aV:
	ES = dE + 1
	if ES != Ev {
		dE = ES
		goto tS
	}
	goto d2
aU:
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if EB == 0 {
		goto tX
	}
	EC = EB
	oE = b + 1
	ED = 0
tY:
	EE = (ED + EC&223) * -1640531535
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(oE))))
	if EF != 0 {
		EC = EF
		oE = oE + 1
		ED = EE
		goto tY
	}
	oF = EE
tZ:
	EG = *(*int32)(unsafe.Add(a, uint32(gQ)+36))
	if EG != 0 {
		goto t0
	}
	EI = gQ + 28
	EJ = gQ + 32
t1:
	EK = 25704900
	EL = *(*int32)(unsafe.Add(a, uint32(EI)))
	if EL == 0 {
		oJ = EK
		goto aW
	}
	EM = EJ
	EN = EL
t2:
	gS = *(*int32)(unsafe.Add(a, uint32(EM)))
	aeR = *(*int32)(unsafe.Add(a, uint32(gS)+16))
	if oF != aeR {
		goto cT
	}
	aeS = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	oG = aeS
	oH = b
t3:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(oG))))
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(oH))))
	if oI == EO {
		goto t4
	}
	aeT = int32(*(*uint8)(unsafe.Add(a, uint32(oI)+uint32(_consts[212]))))
	aeU = int32(*(*uint8)(unsafe.Add(a, uint32(EO)+uint32(_consts[212]))))
	if aeT != aeU {
		goto cT
	}
t5:
	EP = 1
	oG = oG + EP
	oH = oH + EP
	goto t3
tV:
	if Ew != dE {
		goto aV
	}
	gR = 0
t6:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+uint32(_consts[266]))))
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(gR+x))))
	if oD == EA {
		goto t7
	}
	aeN = int32(*(*uint8)(unsafe.Add(a, uint32(oD)+uint32(_consts[212]))))
	aeO = int32(*(*uint8)(unsafe.Add(a, uint32(EA)+uint32(_consts[212]))))
	if aeN != aeO {
		goto aV
	}
t8:
	gR = gR + 1
	goto t6
tU:
	if oC != 0 {
		goto tW
	}
	goto aU
t7:
	if oD != 0 {
		goto t8
	}
	goto aU
tX:
	oF = 0
	goto tZ
t0:
	aeP = *(*int32)(unsafe.Add(a, uint32(gQ)+24))
	aeQ = base.I32_rem_u_s(oF, aeP)
	EH = EG + aeQ<<3
	EI = EH
	EJ = EH + 4
	goto t1
aW:
	ER = *(*int32)(unsafe.Add(a, uint32(oJ)+8))
	if ER != 0 {
		oK = ER
		goto d3
	}
	goto aV
t9:
	oJ = EK
	goto aW
cT:
	EQ = EN - 1
	if EQ != 0 {
		EM = gS
		EN = EQ
		goto t2
	}
	goto t9
t4:
	if oI != 0 {
		goto t5
	}
	oJ = gS
	goto aW
tG:
	EY = -32768
	goto tI
tJ:
	EZ = 3
	goto tK
tL:
	E0 = 50
	goto tM
tO:
	ae4 = *(*int32)(unsafe.Add(a, uint32(ae1)+4))
	ae5 = *(*int32)(unsafe.Add(a, uint32(ae4+oQ*12)))
	E2 = ae5
	goto tP
tQ:
	ae7 = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	ae8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae7+dF))))
	ae9 = *(*int32)(unsafe.Add(a, uint32(bE)+32))
	afa = *(*int32)(unsafe.Add(a, uint32(ae9+oP)))
	afb = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+50)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = base.B2i32(uint32(dF) < uint32(afb))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = afa
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ae8
	Fn20679(m, f, 4, 9013952, c+112)
	a = m.M
	afc = m.ExcPending
	if afc != 0 {
		goto a
	}
	goto tR
dY:
	E6 = *(*int32)(unsafe.Add(a, uint32(oR)+4))
	afk = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(E6)+4)) = afk
	oS = 1
	bF = *(*int32)(unsafe.Add(a, uint32(E6)))
	E7 = 0
	agm = int64(*(*uint8)(unsafe.Add(a, uint32(gU+4))))
	agn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	gV = base.I32_wrap_i64(agm | agn&56)
	gW = gV & 7
	if gW == oS {
		goto ua
	}
	oU = 0
	afl = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+12)))
	if afl != 0 {
		oV = oU
		oW = oU
		oX = oS
		oY = E7
		oZ = oU
		goto cU
	}
	if gV&8 != 0 {
		goto ub
	}
	gX = 2
uc:
	if gV&16 != 0 {
		goto ud
	}
	E8 = gX << 2
ue:
	afm = base.B2i32(2 < uint32(gW))
	if 2 < uint32(gW) {
		goto uf
	}
	E9 = 0
ug:
	oV = gX
	oW = E8 | E9
	oX = 0
	oY = afm
	oZ = base.B2i32(gW == 4)
cU:
	*(*uint8)(unsafe.Add(a, uint32(bF)+11)) = uint8(oW)
	*(*uint8)(unsafe.Add(a, uint32(bF)+10)) = uint8(oV)
	*(*uint8)(unsafe.Add(a, uint32(bF)+9)) = uint8(oZ)
	*(*uint8)(unsafe.Add(a, uint32(bF)+8)) = uint8(oY)
	*(*uint8)(unsafe.Add(a, uint32(bF)+7)) = uint8(oX)
	afn = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+21)))
	afo = base.B2i32(gV&32 == 0) | afn&254
	*(*uint8)(unsafe.Add(a, uint32(bF)+21)) = uint8(afo)
	goto dZ
ua:
	oT = 0
	oV = oT
	oW = oT
	oX = oS
	oY = E7
	oZ = oT
	goto cU
ub:
	gX = 3
	goto uc
ud:
	E8 = 12
	goto ue
uf:
	E9 = gX
	goto ug
aY:
	afu = *(*int32)(unsafe.Add(a, uint32(l)+528))
	if afu == 0 {
		Fc = p
		Fd = l
		Fe = q
		o0 = o
		goto aX
	}
	Fn19923(m, l, o)
	a = m.M
	afv = m.ExcPending
	if afv != 0 {
		goto a
	}
	bG = p
	B = l
	A = q
	goto aw
dh:
	afr = *(*int32)(unsafe.Add(a, uint32(l)+344))
	*(*int32)(unsafe.Add(a, uint32(o))) = afr
	*(*int32)(unsafe.Add(a, uint32(l)+344)) = o
	bG = p
	B = l
	A = q
	goto aw
dw:
	afx = *(*int32)(unsafe.Add(a, _consts[218]))
	afy = m.T0[afx].(func(*base.Module, int32) int32)(m, o0)
	a = m.M
	afz = m.ExcPending
	if afz != 0 {
		goto a
	}
	afA = 25704416
	afB = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = afB - afy
	afC = 25704452
	afD = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = afD - 1
	goto dx
aZ:
	afN = *(*int32)(unsafe.Add(a, _consts[199]))
	if afN != 0 {
		goto uh
	}
ui:
	afV = *(*int32)(unsafe.Add(a, _consts[200]))
	m.T0[afV].(func(*base.Module, int32))(m, A)
	a = m.M
	afW = m.ExcPending
	if afW != 0 {
		goto a
	}
	C = bG
	goto d
a0:
	afL = *(*int32)(unsafe.Add(a, uint32(B)+528))
	if afL == 0 {
		goto aZ
	}
	Fn19923(m, B, A)
	a = m.M
	afM = m.ExcPending
	if afM != 0 {
		goto a
	}
	C = bG
	goto d
di:
	afI = *(*int32)(unsafe.Add(a, uint32(B)+344))
	*(*int32)(unsafe.Add(a, uint32(A))) = afI
	*(*int32)(unsafe.Add(a, uint32(B)+344)) = A
	C = bG
	goto d
uh:
	afO = *(*int32)(unsafe.Add(a, _consts[218]))
	afP = m.T0[afO].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	afQ = m.ExcPending
	if afQ != 0 {
		goto a
	}
	afR = 25704416
	afS = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = afS - afP
	afT = 25704452
	afU = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = afU - 1
	goto ui
}
