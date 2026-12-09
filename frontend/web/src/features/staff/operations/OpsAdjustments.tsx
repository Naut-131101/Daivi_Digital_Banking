"use client";
// KS-05: Điều chỉnh sổ cái.
// - GDV: đề xuất ghi có / ghi nợ tài khoản khách (thường từ phiếu khiếu nại GD-09), xem và rút đề xuất của mình.
// - KSV: duyệt / từ chối bằng PIN; chốt 28/11: đến 50 triệu 1 KSV duyệt, trên 50 triệu cần 2 KSV khác nhau; người lập không được duyệt.
// Hàm need: số lượt duyệt cần có theo số tiền
const need = (amount: number) => (amount > 50000000 ? 2 : 1);
// Mở từ phiếu khiếu nại: /staff/adjustments?ticket=ID&acc=SO_TK ; mở thẳng một đề xuất: ?id=...
import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type FormEvent,
} from "react";
import { getStaff, staffCall } from "@/shared/auth/staff";
import { useL } from "@/shared/i18n/ledger";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import { Alert, PageBar, PageBox, srvPg, useFmt } from "@/shared/ui/kit";
import { fieldErrors, PinField } from "@/shared/ui/settings-kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { shrinkImage } from "@/features/staff/products/CounterServices";
import type { GL } from "@/features/staff/ledger/OpsLedger";
import "@/shared/ui/settings.css";
import { toast } from "@/shared/toast";

// Kiểu Approval: một lượt duyệt
type Approval = {
  staff_id: string;
  staff_name: string;
  decision: string;
  note: string | null;
  created_at: string;
};
// Kiểu Adj: một phiếu điều chỉnh số dư
type Adj = {
  id: number;
  code: string;
  account_no: string;
  holder_name: string;
  cif: string;
  direction: string;
  amount: number;
  contra_gl: string;
  reason: string;
  ticket_id: number | null;
  ticket_code: string | null;
  status: string;
  requested_by: string;
  requested_by_id: string;
  txn_ref: string | null;
  created_at: string;
  decided_at: string | null;
  approvals: Approval[];
  doc_image?: string;
};

// Hàm tone: chọn màu theo trạng thái phiếu
const tone = (s: string) =>
  s === "APPROVED" ? "s" : s === "REJECTED" ? "e" : s === "PENDING" ? "w" : "";

// Component OpsAdjustments: trang điều chỉnh số dư
export default function OpsAdjustments() {
  const A = useL().ad;
  const { me } = useStaffMe();
  const maker = me?.permissions.includes("adjustment.request");
  const [create, setCreate] = useState(false);
  const [tick, setTick] = useState(0);
  return (
    <StaffShell
      need={["adjustment.request", "adjustment.approve"]}
      title={A.title}
      sub={maker ? A.subT : A.subV}
      actions={
        maker ? (
          <button className="b s" onClick={() => setCreate(true)}>
            <Icon n="plus" s={18} />
            {A.create}
          </button>
        ) : undefined
      }
    >
      <Body
        create={create}
        setCreate={setCreate}
        tick={tick}
        bump={() => setTick((n) => n + 1)}
      />
    </StaffShell>
  );
}

// Quyền đọc trực tiếp từ phiên (dùng được ngoài StaffShell)
function useStaffMe() {
  const [me, setMe] = useState<{ permissions: string[] } | null>(null);
  useEffect(() => {
    setMe(getStaff());
  }, []);
  return { me };
}

// Component Body: danh sách phiếu điều chỉnh
function Body({
  create,
  setCreate,
  tick,
  bump,
}: {
  create: boolean;
  setCreate: (v: boolean) => void;
  tick: number;
  bump: () => void;
}) {
  const X = useL();
  const A = X.ad;
  const f = useFmt();
  const { fail, reloadCounts } = useStaff();
  const [status, setStatus] = useState("PENDING");
  const [page, setPage] = useState(1);
  const [d, setD] = useState<{ items: Adj[]; total: number } | null>(null);
  const [open, setOpen] = useState<number | null>(null);
  const [pre, setPre] = useState<{ ticket?: number; acc?: string }>({});
  const [err, setErr] = useState("");
  const load = useCallback(() => {
    staffCall<{ items: Adj[]; total: number }>(
      `/api/v1/ops/adjustments?status=${status}&page=${page}&size=10`,
    )
      .then(setD)
      .catch((e) => setErr(fail(e)));
  }, [status, page, fail]);
  useEffect(() => {
    load();
  }, [load, tick]);
  useEffect(() => {
    const p = new URLSearchParams(location.search);
    if (p.get("id")) setOpen(Number(p.get("id")));
    if (p.get("ticket") || p.get("acc")) {
      setPre({
        ticket: p.get("ticket") ? Number(p.get("ticket")) : undefined,
        acc: p.get("acc") ?? undefined,
      });
      setCreate(true);
    }
  }, [setCreate]);
  // Hàm clean: xóa tham số trên thanh địa chỉ
  const clean = () => history.replaceState(null, "", location.pathname);
  // Hàm nApproved: đếm số người đã đồng ý
  const nApproved = (a: Adj) =>
    a.approvals.filter((x) => x.decision === "APPROVE").length;

  return (
    <>
      {err && (
        <div style={{ marginBottom: 14 }}>
          <Alert>{err}</Alert>
        </div>
      )}
      <div className="pnl">
        <div className="flt" style={{ marginBottom: 14 }}>
          {Object.entries(A.tabs).map(([k, v]) => (
            <button
              key={k}
              className={status === k ? "on" : ""}
              onClick={() => {
                setStatus(k);
                setPage(1);
              }}
            >
              {v}
            </button>
          ))}
        </div>
        {!d ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 200, borderRadius: 12 }}
          />
        ) : d.items.length === 0 ? (
          <div className="empty">{A.none}</div>
        ) : (
          <>
            <PageBox multi={d.total > 10} resetKey={status}>
              <div className="scroll">
                <table className="tbl ro">
                  <thead>
                    <tr>
                      {A.cols.map((c, i) => (
                        <th key={i}>{c}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {d.items.map((a) => (
                      <tr
                        key={a.id}
                        onClick={() => setOpen(a.id)}
                        style={{ cursor: "pointer" }}
                      >
                        <td>
                          <b>{a.code}</b>
                          <small>
                            {A.by(a.requested_by, f.dt(a.created_at))}
                          </small>
                        </td>
                        <td>
                          {a.holder_name}
                          <small>
                            {a.account_no}
                            {a.ticket_code && <> · {a.ticket_code}</>}
                          </small>
                        </td>
                        <td>{X.dirShort[a.direction]}</td>
                        <td>
                          <b
                            className={
                              a.direction === "CREDIT" ? "adj-up" : "adj-dn"
                            }
                          >
                            {a.direction === "CREDIT" ? "+" : "−"}
                            {f.money(a.amount)}
                          </b>
                        </td>
                        <td>{a.contra_gl}</td>
                        <td>
                          <span className="adj-dots">
                            {Array.from(
                              { length: need(a.amount) },
                              (_, i) => i,
                            ).map((i) => (
                              <i
                                key={i}
                                className={i < nApproved(a) ? "on" : ""}
                              />
                            ))}
                          </span>
                          {A.count(nApproved(a), need(a.amount))}
                        </td>
                        <td>
                          <span className={"tag " + tone(a.status)}>
                            {X.st[a.status]}
                          </span>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </PageBox>
            <PageBar pg={srvPg(page, setPage, d.total, d.items.length)} />
          </>
        )}
      </div>
      {create && (
        <CreateModal
          pre={pre}
          onClose={() => {
            setCreate(false);
            setPre({});
            clean();
          }}
          onDone={(code) => {
            setCreate(false);
            setPre({});
            clean();
            toast.ok(A.sent(code));
            setStatus("PENDING");
            bump();
          }}
        />
      )}
      {open && (
        <Detail
          id={open}
          onClose={() => {
            setOpen(null);
            clean();
          }}
          onDone={(msg) => {
            setOpen(null);
            clean();
            toast.ok(msg);
            load();
            reloadCounts();
          }}
        />
      )}
    </>
  );
}

// Component CreateModal: hộp lập phiếu điều chỉnh
function CreateModal({
  pre,
  onClose,
  onDone,
}: {
  pre: { ticket?: number; acc?: string };
  onClose: () => void;
  onDone: (code: string) => void;
}) {
  const X = useL();
  const A = X.ad;
  const f = useFmt();
  const { lang } = useT();
  const { fail } = useStaff();
  const [acc, setAcc] = useState(pre.acc ?? "");
  const [who, setWho] = useState<{
    holder_name: string;
    cif: string;
    status: string;
    accounts: GL[];
  } | null>(null);
  const [dir, setDir] = useState("CREDIT");
  const [amount, setAmount] = useState("");
  const [contra, setContra] = useState("8822");
  const [reason, setReason] = useState("");
  const [img, setImg] = useState("");
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const file = useRef<HTMLInputElement>(null);
  const look = useCallback(
    async (n: string) => {
      setWho(null);
      setFe((x) => ({ ...x, account_no: "" }));
      if (!/^\d{6,20}$/.test(n)) return;
      try {
        setWho(
          await staffCall(`/api/v1/ops/adjustments/lookup?account_no=${n}`),
        );
      } catch (x) {
        setFe((v) => ({ ...v, account_no: fail(x) }));
      }
    },
    [fail],
  );
  useEffect(() => {
    if (pre.acc) look(pre.acc);
  }, [pre.acc, look]);
  // Hàm send: gửi phiếu lên backend
  const send = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    setFe({});
    try {
      const r = await staffCall<{ code: string }>("/api/v1/ops/adjustments", {
        method: "POST",
        body: {
          account_no: acc,
          direction: dir,
          amount: Number(amount.replace(/\D/g, "")) || 0,
          contra_gl: contra,
          reason,
          ticket_id: pre.ticket ?? null,
          doc_image: img,
        },
      });
      onDone(r.code);
    } catch (x) {
      setFe(fieldErrors(x));
      setErr(fail(x));
    } finally {
      setBusy(false);
    }
  };
  // Hàm bad: hiện câu lỗi dưới ô có lỗi
  const bad = (k: string) =>
    fe[k] ? (
      <small className="hint" style={{ color: "var(--bad)" }}>
        {fe[k]}
      </small>
    ) : null;
  const n = Number(amount.replace(/\D/g, "")) || 0;
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="wide cu-m">
        <h3>
          {A.create}
          <button className="ib" onClick={onClose} aria-label={X.close}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        <form onSubmit={send} className="cu-form" style={{ marginTop: 10 }}>
          <div className="sx-2">
            <label className="fl">
              <span>{A.acc}</span>
              <div className={"inp" + (fe.account_no ? " err" : "")}>
                <Icon n="bank" s={18} />
                <input
                  value={acc}
                  inputMode="numeric"
                  maxLength={20}
                  placeholder={A.accPh}
                  onChange={(e) => setAcc(e.target.value.replace(/\D/g, ""))}
                  onBlur={() => look(acc)}
                />
              </div>
              {bad("account_no")}
            </label>
            <div className="fl">
              <span>{A.holder}</span>
              <div className="adj-who">
                {who ? (
                  <>
                    <b>{who.holder_name}</b>
                    <small>CIF {who.cif}</small>
                  </>
                ) : (
                  <small>—</small>
                )}
              </div>
            </div>
          </div>
          {pre.ticket && (
            <p className="dw-note" style={{ margin: 0 }}>
              <Icon n="chat" s={13} /> {A.ticket}: #{pre.ticket}
            </p>
          )}
          <div className="fl">
            <span>{A.direction}</span>
            <div className="cs-docs adj-dir">
              {(["CREDIT", "DEBIT"] as const).map((k) => (
                <label key={k} className={dir === k ? "on" : ""}>
                  <input
                    type="radio"
                    name="dir"
                    checked={dir === k}
                    onChange={() => {
                      setDir(k);
                      setContra(k === "CREDIT" ? "8822" : "4599");
                    }}
                  />
                  {X.dir[k]}
                </label>
              ))}
            </div>
          </div>
          <div className="sx-2">
            <label className="fl">
              <span>{A.amount}</span>
              <div className={"inp" + (fe.amount ? " err" : "")}>
                <Icon n="coins" s={18} />
                <input
                  inputMode="numeric"
                  value={n ? f.num(n) : ""}
                  onChange={(e) => setAmount(e.target.value)}
                  placeholder="0"
                />
                <span className="adj-cur">₫</span>
              </div>
              {bad("amount")}
            </label>
            <label className="fl">
              <span>{A.contra}</span>
              <div className={"inp" + (fe.contra_gl ? " err" : "")}>
                <Icon n="book" s={18} />
                <select
                  value={contra}
                  onChange={(e) => setContra(e.target.value)}
                >
                  {(who?.accounts ?? [])
                    .filter((g) => g.adjustable)
                    .map((g) => (
                      <option key={g.code} value={g.code}>
                        {g.code} · {lang === "en" ? g.name_en : g.name}
                      </option>
                    ))}
                  {!who && <option value={contra}>{contra}</option>}
                </select>
              </div>
              {bad("contra_gl")}
            </label>
          </div>
          <label className="fl">
            <span>{A.reason}</span>
            <textarea
              value={reason}
              maxLength={500}
              onChange={(e) => setReason(e.target.value)}
              placeholder={A.reasonPh}
            />
            {bad("reason")}
          </label>
          <div className="fl">
            <span>{A.doc}</span>
            <input
              ref={file}
              type="file"
              accept="image/jpeg,image/png"
              hidden
              onChange={async (e) => {
                const x = e.target.files?.[0];
                if (x) setImg(await shrinkImage(x));
                e.target.value = "";
              }}
            />
            {img ? (
              <div className="tk-att">
                <img src={img} alt="" />
                <button
                  type="button"
                  className="ib"
                  onClick={() => setImg("")}
                  aria-label="x"
                >
                  <Icon n="close" s={14} />
                </button>
              </div>
            ) : (
              <button
                type="button"
                className="b s o"
                style={{ justifySelf: "start", width: "auto" }}
                onClick={() => file.current?.click()}
              >
                <Icon n="plus" s={16} />
                {A.pick}
              </button>
            )}
            {bad("doc_image")}
          </div>
          {err && !Object.keys(fe).length && <Alert>{err}</Alert>}
          <div
            style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}
          >
            <button type="button" className="b o" onClick={onClose}>
              {X.cancel}
            </button>
            <button className="b" disabled={busy}>
              {A.submit}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

// Component Detail: xem phiếu và duyệt / từ chối
function Detail({
  id,
  onClose,
  onDone,
}: {
  id: number;
  onClose: () => void;
  onDone: (msg: string) => void;
}) {
  const X = useL();
  const A = X.ad;
  const f = useFmt();
  const { me, fail } = useStaff();
  const [a, setA] = useState<Adj | null>(null);
  const [act, setAct] = useState<boolean | null>(null);
  const [note, setNote] = useState("");
  const [pin, setPin] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    staffCall<{ adjustment: Adj }>(`/api/v1/ops/adjustments/${id}`)
      .then((r) => setA(r.adjustment))
      .catch((e) => setErr(fail(e)));
  }, [id, fail]);
  const canApprove = me.permissions.includes("adjustment.approve");
  const mineMade = a?.requested_by_id === me.staff.id;
  const mineApproved = a?.approvals.some((x) => x.staff_id === me.staff.id);
  // Hàm go: gửi quyết định duyệt
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      const r = await staffCall<{ message: string }>(
        `/api/v1/ops/adjustments/${id}/decide`,
        { method: "POST", body: { approve: act, note, pin } },
      );
      onDone(r.message);
    } catch (x) {
      setErr(fail(x));
      setPin("");
    } finally {
      setBusy(false);
    }
  };
  // Hàm withdraw: người lập rút lại phiếu
  const withdraw = async () => {
    try {
      await staffCall(`/api/v1/ops/adjustments/${id}/cancel`, {
        method: "POST",
      });
      onDone(A.withdrawn);
    } catch (x) {
      setErr(fail(x));
    }
  };
  return (
    <div className="mdl" role="dialog" aria-modal="true" onClick={onClose}>
      <div className="wide cu-m" onClick={(e) => e.stopPropagation()}>
        <h3>
          {a ? A.detail(a.code) : "…"}
          <button className="ib" onClick={onClose} aria-label={X.close}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        {!a ? (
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
                <b>{a.holder_name}</b>
                <div>
                  <span className="tag">{a.account_no}</span>
                  <small>{A.by(a.requested_by, f.dt(a.created_at))}</small>
                </div>
              </div>
              <span className={"tag " + tone(a.status)}>{X.st[a.status]}</span>
            </div>
            <div className="adj-amt">
              <span>{X.dir[a.direction]}</span>
              <b className={a.direction === "CREDIT" ? "adj-up" : "adj-dn"}>
                {a.direction === "CREDIT" ? "+" : "−"}
                {f.money(a.amount)}
              </b>
              <small>
                {A.contra}: {a.contra_gl}
                {a.ticket_code && <> · {a.ticket_code}</>}
              </small>
            </div>
            <div
              className="ch-why"
              style={{ border: "1px solid var(--bd)", borderRadius: 12 }}
            >
              <span>{A.reason}</span>
              <p>“{a.reason}”</p>
            </div>
            {a.doc_image && (
              <a href={a.doc_image} target="_blank" rel="noreferrer">
                <img className="adj-doc" src={a.doc_image} alt="" />
              </a>
            )}
            <h4 className="cu-h4">{A.steps}</h4>
            <div className="adj-steps">
              {Array.from({ length: need(a.amount) }, (_, i) => i).map((i) => {
                const x = a.approvals[i];
                return (
                  <div
                    key={i}
                    className={
                      x ? (x.decision === "APPROVE" ? "ok" : "bad") : ""
                    }
                  >
                    <i>
                      <Icon
                        n={
                          x
                            ? x.decision === "APPROVE"
                              ? "check"
                              : "close"
                            : "clock"
                        }
                        s={16}
                      />
                    </i>
                    <div>
                      <b>{A.step(i + 1)}</b>
                      <small>
                        {x
                          ? `${x.staff_name} · ${f.dt(x.created_at)}${x.note ? ` · “${x.note}”` : ""}`
                          : A.waiting}
                      </small>
                    </div>
                  </div>
                );
              })}
            </div>
            {a.txn_ref && (
              <p className="dw-note">
                <Icon n="check" s={13} /> {A.posted(a.txn_ref)}
              </p>
            )}
            {a.status === "PENDING" &&
              canApprove &&
              (mineMade ? (
                <p className="dw-note">
                  <Icon n="alert" s={13} /> {A.self}
                </p>
              ) : mineApproved ? (
                <p className="dw-note">
                  <Icon n="clock" s={13} /> {A.mine}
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
                    {A.reject}
                  </button>
                  <button className="b" onClick={() => setAct(true)}>
                    <Icon n="check" s={18} />
                    {A.approve}
                  </button>
                </div>
              ) : (
                <form
                  onSubmit={go}
                  style={{ display: "grid", gap: 14, marginTop: 14 }}
                >
                  <label className="fl">
                    <span>{A.note}</span>
                    <textarea
                      value={note}
                      onChange={(e) => setNote(e.target.value)}
                      placeholder={act ? "" : A.notePh}
                    />
                  </label>
                  <PinField
                    label={A.pin}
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
                      {act ? A.approve : A.reject}
                    </button>
                  </div>
                </form>
              ))}
            {a.status === "PENDING" &&
              mineMade &&
              a.approvals.length === 0 &&
              !canApprove && (
                <button
                  className="b o"
                  style={{ marginTop: 14 }}
                  onClick={withdraw}
                >
                  {A.withdraw}
                </button>
              )}
            {err && act === null && <Alert>{err}</Alert>}
          </>
        )}
      </div>
    </div>
  );
}
