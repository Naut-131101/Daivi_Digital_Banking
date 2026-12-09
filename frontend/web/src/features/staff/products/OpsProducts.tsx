"use client";
// KS-06 (phần sản phẩm) và KS-13: KSV duyệt hồ sơ vay, thẻ tín dụng, đóng tài khoản, lệnh chuyển tiền quốc tế do GDV lập.
// Lọc theo loại / trạng thái, tìm theo mã, CIF, tên; mở hồ sơ xem chi tiết, ảnh chứng từ, kết quả CIC, lịch trả nợ; duyệt / từ chối bằng PIN.
import {
  useCallback,
  useEffect,
  useState,
  type FormEvent,
  type ReactNode,
} from "react";
import { staffCall } from "@/shared/auth/staff";
import { useP } from "@/shared/i18n/prod";
import { useR } from "@/shared/i18n/req";
import Icon from "@/shared/ui/Icon";
import { Alert, PageBar, PageBox, dmy, srvPg, useFmt } from "@/shared/ui/kit";
import { PinField } from "@/shared/ui/settings-kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { reqSummary, type CReq } from "./OpsCounter";
import { toast } from "@/shared/toast";

// Kiểu Sched: một kỳ trả nợ
type Sched = {
  period: number;
  due_date: string;
  principal: number;
  interest: number;
};
// Kiểu Detail: chi tiết một yêu cầu sản phẩm
type Detail = {
  request: CReq;
  schedule?: Sched[];
  balance_now?: number;
  blockers?: Record<string, number>;
};

// Component OpsProducts: trang duyệt yêu cầu sản phẩm (KSV)
export default function OpsProducts() {
  const P = useP().pa;
  return (
    <StaffShell
      need={["product.approve", "intl.approve"]}
      title={P.title}
      sub={P.sub}
    >
      <Body />
    </StaffShell>
  );
}

// Component Body: danh sách yêu cầu
function Body() {
  const X = useP();
  const P = X.pa;
  const Q = useR().q;
  const f = useFmt();
  const { me, fail, reloadCounts } = useStaff();
  const perms = me.permissions;
  const kinds = Object.keys(P.tabs).filter(
    (k) =>
      k === "" ||
      (k === "INTL"
        ? perms.includes("intl.approve")
        : perms.includes("product.approve")),
  );
  const [kind, setKind] = useState("");
  const [status, setStatus] = useState("PENDING");
  const [q, setQ] = useState("");
  const [kw, setKw] = useState("");
  const [page, setPage] = useState(1);
  const [d, setD] = useState<{ items: CReq[]; total: number } | null>(null);
  const [open, setOpen] = useState<number | null>(null);
  const [err, setErr] = useState("");
  useEffect(() => {
    const id = new URLSearchParams(location.search).get("id");
    if (id) setOpen(Number(id));
  }, []);
  useEffect(() => {
    const t = setTimeout(() => {
      setKw(q.trim());
      setPage(1);
    }, 300);
    return () => clearTimeout(t);
  }, [q]);
  const load = useCallback(() => {
    // GDV chỉ duyệt thẻ tín dụng: thẻ ghi nợ / cấp lại đã hoàn tất tại quầy nên không vào danh sách chờ
    const k = kind || (perms.includes("product.approve") ? "" : "INTL");
    staffCall<{ items: CReq[]; total: number }>(
      `/api/v1/ops/counter-requests?kind=${k}&status=${status}&q=${encodeURIComponent(kw)}&page=${page}&size=10`,
    )
      .then((r) =>
        setD({
          ...r,
          items: r.items.filter((x) =>
            perms.includes(
              x.kind === "INTL" ? "intl.approve" : "product.approve",
            ),
          ),
        }),
      )
      .catch((e) => setErr(fail(e)));
  }, [kind, status, kw, page, fail, perms]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm hours: đã chờ bao nhiêu giờ
  const hours = (t: string) => (Date.now() - new Date(t).getTime()) / 36e5;
  // Hàm tone: chọn màu theo trạng thái
  const tone = (s: string) =>
    s === "APPROVED"
      ? "ok"
      : s === "PENDING"
        ? "warn"
        : s === "REJECTED"
          ? "bad"
          : "";
  // Hàm clean: xóa tham số trên thanh địa chỉ
  const clean = () => history.replaceState(null, "", location.pathname);

  return (
    <>
      {err && (
        <div style={{ marginBottom: 14 }}>
          <Alert>{err}</Alert>
        </div>
      )}
      <div className="pnl">
        <div className="flt" style={{ marginBottom: 12 }}>
          {kinds.map((k) => (
            <button
              key={k}
              className={kind === k ? "on" : ""}
              onClick={() => {
                setKind(k);
                setPage(1);
              }}
            >
              {P.tabs[k]}
            </button>
          ))}
        </div>
        <div className="tbar">
          <label className="inp">
            <Icon n="search" s={18} />
            <input
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={P.search}
            />
          </label>
          <select
            className="inp nb-aud"
            style={{ flex: "none", width: 180 }}
            value={status}
            onChange={(e) => {
              setStatus(e.target.value);
              setPage(1);
            }}
          >
            {Object.entries(P.status).map(([k, v]) => (
              <option key={k} value={k}>
                {v}
              </option>
            ))}
          </select>
        </div>
        {!d ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 200, borderRadius: 12 }}
          />
        ) : d.items.length === 0 ? (
          <div className="empty">{P.none}</div>
        ) : (
          <>
            <PageBox multi={d.total > 10} resetKey={kind + status + kw}>
              <div className="scroll">
                <table className="tbl ro">
                  <thead>
                    <tr>
                      {P.cols.map((c, i) => (
                        <th key={i}>{c}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {d.items.map((x) => {
                      const h = hours(x.created_at);
                      return (
                        <tr
                          key={x.id}
                          onClick={() => setOpen(x.id)}
                          style={{ cursor: "pointer" }}
                        >
                          <td>
                            <b>{x.code}</b>
                            <small>{x.account_no}</small>
                          </td>
                          <td>
                            <b>{x.customer}</b>
                            <small>CIF {x.cif}</small>
                          </td>
                          <td>{X.kind[x.kind]}</td>
                          <td className="q-sum">{reqSummary(x, X, f)}</td>
                          <td>{x.requested_by}</td>
                          <td>
                            {x.status === "PENDING" ? (
                              <>
                                <span
                                  className={h >= 24 ? "q-late" : ""}
                                  title={f.dt(x.created_at)}
                                >
                                  {Q.wait(h)}
                                </span>
                                {h >= 24 && <small>{Q.late}</small>}
                              </>
                            ) : (
                              <small>{f.dt(x.decided_at)}</small>
                            )}
                          </td>
                          <td>
                            <span className={"tag " + tone(x.status)}>
                              {X.st[x.status]}
                            </span>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            </PageBox>
            <PageBar pg={srvPg(page, setPage, d.total, d.items.length)} />
          </>
        )}
      </div>
      {open && (
        <DetailModal
          id={open}
          onClose={() => {
            setOpen(null);
            clean();
          }}
          onDone={(m) => {
            setOpen(null);
            clean();
            toast.ok(m);
            load();
            reloadCounts();
          }}
        />
      )}
    </>
  );
}

// Component Row: một dòng nhãn - giá trị
function Row({ k, v }: { k: string; v: ReactNode }) {
  return (
    <div>
      <span>{k}</span>
      <b>{v}</b>
    </div>
  );
}

// Component DetailModal: xem yêu cầu và duyệt / từ chối
function DetailModal({
  id,
  onClose,
  onDone,
}: {
  id: number;
  onClose: () => void;
  onDone: (m: string) => void;
}) {
  const X = useP();
  const P = X.pa;
  const F = P.f;
  const f = useFmt();
  const { me, fail } = useStaff();
  const [d, setD] = useState<Detail | null>(null);
  const [act, setAct] = useState<boolean | null>(null);
  const [note, setNote] = useState("");
  const [pin, setPin] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    staffCall<Detail>(`/api/v1/ops/counter-requests/${id}`)
      .then(setD)
      .catch((e) => setErr(fail(e)));
  }, [id, fail]);
  // Hàm go: gửi quyết định duyệt
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      const r = await staffCall<{ status: string }>(
        `/api/v1/ops/counter-requests/${id}/decide`,
        { method: "POST", body: { approve: act, note, pin } },
      );
      onDone(P.decided(r.status));
    } catch (x) {
      setErr(fail(x));
      setPin("");
    } finally {
      setBusy(false);
    }
  };
  const r = d?.request;
  const p = (r?.payload ?? {}) as Record<string, never>;
  const res = (r?.result ?? {}) as Record<string, never>;
  const mine = r?.requested_by_id === me.staff.id;
  const can =
    r &&
    me.permissions.includes(
      r.kind === "INTL" ? "intl.approve" : "product.approve",
    );
  // Hàm cic: nhãn nhóm nợ CIC
  const cic = (n: number) => (
    <span className={"tag " + (n === 1 ? "ok" : n === 2 ? "warn" : "bad")}>
      {P.cicG(n)}
    </span>
  );

  // Hàm body: nội dung chi tiết theo loại yêu cầu
  const body = () => {
    if (!r) return null;
    switch (r.kind) {
      case "LOAN": {
        const col = p.collateral as Record<string, never>;
        return (
          <>
            <div className="kv pa-kv">
              <Row k={F.product} v={X.product[p.product]} />
              <Row k={F.amount} v={f.money(p.amount)} />
              <Row k={F.term} v={X.ct.months(p.term_months)} />
              <Row k={F.rate} v={`${f.num(p.rate, 2)}%/năm`} />
              <Row k={F.purpose} v={p.purpose} />
              {p.monthly_income ? (
                <Row k={F.income} v={f.money(p.monthly_income)} />
              ) : null}
              <Row
                k={F.collateral}
                v={
                  <>
                    {X.colType[col.type]}
                    {col.savings_code ? " " + col.savings_code : ""}
                    {col.doc_no ? ` · ${col.doc_no}` : ""}
                  </>
                }
              />
              {col.description && <Row k="" v={col.description} />}
              <Row k={F.value} v={f.money(col.value)} />
              <Row k={P.cic} v={cic(p.cic_group)} />
              {/* chốt 28/11 (KS-06): cách trả, thời gian cố định, biên độ, tỷ lệ trả nợ / thu nhập, cờ vàng CIC nhóm 2 */}
              <Row k={X.ct.methodL} v={X.ct.method[p.method || "EQUAL"]} />
              {p.fixed_months ? (
                <Row
                  k={P.fixed}
                  v={P.fixedV(
                    p.fixed_months,
                    f.num(p.margin, 2),
                    f.num(p.after_rate, 2),
                  )}
                />
              ) : null}
              {p.monthly_income ? (
                <Row
                  k={P.dti}
                  v={`${f.num((((d?.schedule?.[0]?.principal ?? 0) + (d?.schedule?.[0]?.interest ?? 0) + (p.existing_payments ?? 0)) / p.monthly_income) * 100, 1)}%`}
                />
              ) : null}
              {p.cic_group === 2 && (
                <Row k="" v={<span className="tag warn">{P.cicFlag}</span>} />
              )}
            </div>
            {d?.schedule && (
              <>
                <h4 className="cu-h4">{P.schedule}</h4>
                <table className="tbl ro">
                  <thead>
                    <tr>
                      {P.schedCols.map((c, i) => (
                        <th key={i} className={i > 1 ? "num" : ""}>
                          {c}
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {d.schedule.slice(0, 6).map((s) => (
                      <tr key={s.period}>
                        <td>{s.period}</td>
                        <td>{dmy(s.due_date)}</td>
                        <td className="num">{f.num(s.principal)}</td>
                        <td className="num">{f.num(s.interest)}</td>
                        <td className="num">
                          <b>{f.num(s.principal + s.interest)}</b>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
                {d.schedule.length > 6 && (
                  <small style={{ color: "var(--mu)" }}>
                    {P.more(d.schedule.length - 6)}
                  </small>
                )}
              </>
            )}
          </>
        );
      }
      case "CARD":
        return (
          <div className="kv pa-kv">
            <Row
              k={F.card}
              v={`${X.product[p.product]} ${X.tier[p.tier] ?? p.tier}`}
            />
            {p.credit_limit ? (
              <Row k={F.limit} v={f.money(p.credit_limit)} />
            ) : null}
            {p.monthly_income ? (
              <Row k={F.income} v={f.money(p.monthly_income)} />
            ) : null}
            {p.rate ? <Row k={F.rate} v={`${f.num(p.rate, 2)}%/năm`} /> : null}
            {p.cic_group ? <Row k={P.cic} v={cic(p.cic_group)} /> : null}
            {p.reason ? <Row k={F.reason} v={X.reissue[p.reason]} /> : null}
            {res.last4 ? <Row k={P.last4} v={"*" + res.last4} /> : null}
          </div>
        );
      case "CLOSE":
        return (
          <div className="kv pa-kv">
            <Row k={F.payout} v={X.payout[p.payout]} />
            {p.to_account_no ? (
              <Row k={F.to} v={`${p.to_account_no} · ${p.to_name}`} />
            ) : null}
            <Row k={F.balance} v={f.money(p.balance_at_request)} />
            {d?.balance_now !== undefined && (
              <Row k={P.nowBal} v={f.money(d.balance_now)} />
            )}
            <Row k={F.reason} v={p.reason} />
            <Row k={X.ct.closeFee} v={p.fee ? f.money(p.fee) : X.ct.free} />
            {p.last_account ? (
              <Row
                k=""
                v={
                  <span style={{ color: "var(--bad)" }}>{X.ct.closeWarn}</span>
                }
              />
            ) : null}
            {d?.blockers &&
              Object.keys(d.blockers).filter((k) => k !== "PENDING_REQUESTS")
                .length > 0 && (
                <Row
                  k=""
                  v={
                    <span style={{ color: "var(--bad)" }}>
                      {X.ct.closeBlocked}{" "}
                      {Object.entries(d.blockers)
                        .filter(([k]) => k !== "PENDING_REQUESTS")
                        .map(([k, n]) => `${n} ${X.blk[k]}`)
                        .join(", ")}
                    </span>
                  }
                />
              )}
          </div>
        );
      case "INTL":
        return (
          <div className="kv pa-kv">
            <Row
              k={F.fx}
              v={`${f.num(p.amount, 2)} ${p.currency} × ${f.num(p.rate, 2)}`}
            />
            <Row k={F.vnd} v={f.money(p.vnd)} />
            <Row k={F.fee} v={f.money(p.fee)} />
            <Row k={F.purpose} v={X.purpose[p.purpose]} />
            <Row
              k={F.ben}
              v={
                <>
                  {p.beneficiary_name}
                  <small style={{ display: "block", fontWeight: 400 }}>
                    {p.beneficiary_address}
                  </small>
                </>
              }
            />
            <Row
              k={F.bank}
              v={`${p.beneficiary_bank} · ${p.beneficiary_account}`}
            />
            <Row k={F.swift} v={`${p.swift} · ${p.country}`} />
            {p.message && <Row k={F.msg} v={p.message} />}
            {res.swift_ref ? <Row k={P.swiftRef} v={res.swift_ref} /> : null}
            <Row k={X.ct.chargeL} v={X.ct.charge[p.charge || "SHA"]} />
            {p.doc_no ? (
              <Row
                k={X.ct.docNo}
                v={`${p.doc_no} · ${f.num(p.doc_amount, 2)} ${p.currency}`}
              />
            ) : null}
            {p.usd ? <Row k="USD" v={f.num(p.usd, 2)} /> : null}
          </div>
        );
      case "ACCOUNT":
        return (
          <div className="kv pa-kv">
            <Row k={P.newAcc} v={p.account_no} />
            <Row k={X.ct.fee} v={p.fee ? f.money(p.fee) : X.ct.free} />
          </div>
        );
    }
  };

  return (
    <div className="mdl" role="dialog" aria-modal="true" onClick={onClose}>
      <div className="wide cu-m" onClick={(e) => e.stopPropagation()}>
        <h3>
          {r ? P.detail(r.code) : "…"}
          <button className="ib" onClick={onClose} aria-label={X.close}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        {!r ? (
          err ? (
            <Alert>{err}</Alert>
          ) : (
            <span
              className="dv-sk"
              style={{ width: "100%", height: 260, borderRadius: 12 }}
            />
          )
        ) : (
          <>
            <div className="cu-head">
              <div>
                <b>{r.customer}</b>
                <div>
                  <span className="tag">{X.kind[r.kind]}</span>
                  <small>
                    CIF {r.cif} · {r.account_no} ·{" "}
                    {P.by(r.requested_by, f.dt(r.created_at))}
                  </small>
                </div>
              </div>
              <span
                className={
                  "tag " +
                  (r.status === "APPROVED"
                    ? "ok"
                    : r.status === "PENDING"
                      ? "warn"
                      : "bad")
                }
              >
                {X.st[r.status]}
              </span>
            </div>
            {body()}
            {r.doc_image && (
              <a href={r.doc_image} target="_blank" rel="noreferrer">
                <img className="adj-doc" src={r.doc_image} alt="" />
              </a>
            )}
            {r.doc_image2 && (
              <a href={r.doc_image2} target="_blank" rel="noreferrer">
                <img className="adj-doc" src={r.doc_image2} alt="" />
              </a>
            )}
            {r.status !== "PENDING" && r.decided_by && (
              <p className="dw-note">
                <Icon n={r.status === "APPROVED" ? "check" : "close"} s={13} />{" "}
                {P.decidedBy(r.decided_by, f.dt(r.decided_at))}
                {r.decision_note ? ` · “${r.decision_note}”` : ""}
              </p>
            )}
            {r.status === "PENDING" &&
              can &&
              (mine ? (
                <p className="dw-note">
                  <Icon n="alert" s={13} /> {P.self}
                </p>
              ) : act === null ? (
                <div
                  style={{
                    display: "grid",
                    gridTemplateColumns: "1fr 1fr",
                    gap: 10,
                    marginTop: 14,
                  }}
                >
                  <button
                    className="b o"
                    style={{ color: "var(--bad)" }}
                    onClick={() => setAct(false)}
                  >
                    {P.reject}
                  </button>
                  <button className="b" onClick={() => setAct(true)}>
                    <Icon n="check" s={18} />
                    {P.approve}
                  </button>
                </div>
              ) : (
                <form
                  onSubmit={go}
                  style={{ display: "grid", gap: 14, marginTop: 14 }}
                >
                  <label className="fl">
                    <span>{P.note}</span>
                    <textarea
                      value={note}
                      onChange={(e) => setNote(e.target.value)}
                      placeholder={act ? "" : P.notePh}
                    />
                  </label>
                  <PinField
                    label={X.pin6}
                    len={6}
                    value={pin}
                    onChange={setPin}
                  />
                  <Alert>{err}</Alert>
                  <div
                    style={{
                      display: "grid",
                      gridTemplateColumns: "1fr 1fr",
                      gap: 10,
                    }}
                  >
                    <button
                      type="button"
                      className="b o"
                      onClick={() => {
                        setAct(null);
                        setErr("");
                      }}
                    >
                      {X.back}
                    </button>
                    <button
                      className={"b" + (act ? "" : " d")}
                      disabled={busy || pin.length < 6}
                    >
                      {act ? P.approve : P.reject}
                    </button>
                  </div>
                </form>
              ))}
            {err && act === null && <Alert>{err}</Alert>}
          </>
        )}
      </div>
    </div>
  );
}
