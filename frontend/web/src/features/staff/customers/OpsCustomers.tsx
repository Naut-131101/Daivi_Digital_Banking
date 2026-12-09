"use client";
// GD-07: tra cứu khách hàng (dữ liệu đã che, không có số dư). Chưa nhập từ khóa thì hiện khách đang bị khóa.
// GD-10: GDV mở chi tiết khách bị khóa → "Đề xuất mở khóa" (đã đối chiếu CCCD gốc) → KSV duyệt bằng PIN.
// Mở thẳng khách: /staff/customers?id=...
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useO } from "@/shared/i18n/ops";
import Icon from "@/shared/ui/Icon";
import { Alert, PageBar, PageBox, useFmt, usePage } from "@/shared/ui/kit";
import { fieldErrors, PinField } from "@/shared/ui/settings-kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { toast } from "@/shared/toast";
import { useR } from "@/shared/i18n/req";
import {
  ChangeForm,
  ChangeHistory,
  FaceForm,
  type ChangeReq,
  type CounterProfile,
} from "@/features/staff/products/CounterServices";

// Kiểu CustRow: một khách trong danh sách
export type CustRow = {
  id: string;
  cif: string;
  full_name: string;
  gender: string;
  id_number: string;
  phone: string;
  account_no: string | null;
  status: string;
  lock_reason: string | null;
  created_at: string;
  last_login_at: string | null;
  unlock_pending: boolean;
};
// Kiểu Unlock: một yêu cầu mở khóa
type Unlock = {
  id: number;
  reason: string;
  status: string;
  requested_by: string;
  decided_by: string | null;
  decision_note: string | null;
  created_at: string;
  decided_at: string | null;
};
// Kiểu Detail: chi tiết một khách
type Detail = {
  customer: CustRow;
  extra: Record<string, string | number | null>;
  unlock_requests: Unlock[];
};

// Component OpsCustomers: trang tra cứu khách hàng
export default function OpsCustomers() {
  const O = useO().cu;
  return (
    <StaffShell need={["customer.search"]} title={O.title} sub={O.sub}>
      <Body />
    </StaffShell>
  );
}

// Component StatusTag: nhãn trạng thái của khách
export function StatusTag({
  c,
}: {
  c: Pick<CustRow, "status" | "lock_reason">;
}) {
  const o = useO();
  const tone =
    c.status === "ACTIVE" ? "s" : c.status === "PENDING_ACTIVATE" ? "w" : "e";
  return (
    <>
      <span className={"tag " + tone}>{o.cst[c.status] ?? c.status}</span>
      {c.lock_reason && (
        <small>{o.lockReason[c.lock_reason] ?? c.lock_reason}</small>
      )}
    </>
  );
}

// Component Body: ô tìm và danh sách khách
function Body() {
  const O = useO().cu;
  const { fail } = useStaff();
  const [q, setQ] = useState("");
  const [rows, setRows] = useState<CustRow[] | null>(null);
  const [lockedOnly, setLockedOnly] = useState(true);
  const [err, setErr] = useState("");
  const [open, setOpen] = useState<string | null>(null);
  const pg = usePage(rows, 10, rows);
  const search = useCallback(
    (kw: string) => {
      setErr("");
      if (kw && kw.trim().length < 3) return setErr(O.min);
      setRows(null);
      staffCall<{ items: CustRow[]; locked_only: boolean }>(
        "/api/v1/ops/customers?q=" + encodeURIComponent(kw.trim()),
      )
        .then((r) => {
          setRows(r.items);
          setLockedOnly(r.locked_only);
        })
        .catch((e) => {
          setErr(fail(e));
          setRows([]);
        });
    },
    [fail, O.min],
  );
  useEffect(() => {
    search("");
    const id = new URLSearchParams(location.search).get("id");
    if (id) setOpen(id);
  }, [search]);
  // Hàm go: bấm tìm
  const go = (e: FormEvent) => {
    e.preventDefault();
    search(q);
  };

  return (
    <>
      <div className="pnl">
        <form className="tbar" onSubmit={go}>
          <label className="inp" style={{ flex: 1 }}>
            <Icon n="search" s={18} />
            <input
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={O.search}
              autoFocus
            />
          </label>
          <button className="b s">{O.btn}</button>
        </form>
        {err && <Alert>{err}</Alert>}
        <h3 style={{ marginTop: 6 }}>
          {lockedOnly ? O.lockedTitle : O.results(rows?.length ?? 0)}
        </h3>
        {lockedOnly && (
          <p className="dw-note" style={{ margin: "0 0 10px" }}>
            {O.lockedSub}
          </p>
        )}
        {!rows ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 160, borderRadius: 12 }}
          />
        ) : rows.length === 0 ? (
          <div className="empty">{lockedOnly ? O.noLocked : O.noResult}</div>
        ) : (
          <>
            <PageBox multi={pg.pages > 1} resetKey={rows}>
              <div className="scroll">
                <table className="tbl ro">
                  <thead>
                    <tr>
                      {O.cols.map((c, i) => (
                        <th key={i}>{c}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {pg.rows!.map((r) => (
                      <tr
                        key={r.id}
                        onClick={() => setOpen(r.id)}
                        style={{ cursor: "pointer" }}
                      >
                        <td>
                          <b>{r.full_name}</b>
                          <small>CIF {r.cif}</small>
                        </td>
                        <td>{r.id_number}</td>
                        <td>{r.phone}</td>
                        <td>{r.account_no ?? "—"}</td>
                        <td>
                          <StatusTag c={r} />
                          {r.unlock_pending && (
                            <small style={{ color: "var(--warn)" }}>
                              {O.pending}
                            </small>
                          )}
                        </td>
                        <td style={{ textAlign: "right" }}>
                          <button className="b s o">{O.view}</button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </PageBox>
            <PageBar pg={pg} />
          </>
        )}
      </div>
      {open && (
        <CustomerModal
          id={open}
          onClose={() => {
            setOpen(null);
            history.replaceState(null, "", location.pathname);
          }}
          onChanged={() => search(lockedOnly ? "" : q)}
        />
      )}
    </>
  );
}

// Component CustomerModal: hộp chi tiết khách
function CustomerModal({
  id,
  onClose,
  onChanged,
}: {
  id: string;
  onClose: () => void;
  onChanged: () => void;
}) {
  const o = useO();
  const O = o.cu;
  const f = useFmt();
  const { me, fail } = useStaff();
  const [d, setD] = useState<Detail | null>(null);
  const [err, setErr] = useState("");
  const R = useR();
  const [mode, setMode] = useState<"" | "unlock" | "change" | "face">("");
  const [cp, setCp] = useState<CounterProfile | null>(null);
  const canReq = me.permissions.includes("customer.unlock.request");
  const canChange = me.permissions.includes("customer.change.request");
  const canFace = me.permissions.includes("customer.face.register");
  const loadCp = useCallback(() => {
    if (canChange || canFace)
      staffCall<CounterProfile>(`/api/v1/ops/customers/${id}/profile`)
        .then(setCp)
        .catch(() => {});
  }, [id, canChange, canFace]);
  const load = useCallback(() => {
    staffCall<Detail>("/api/v1/ops/customers/" + id)
      .then(setD)
      .catch((e) => setErr(fail(e)));
    loadCp();
  }, [id, fail, loadCp]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm withdraw: rút lại yêu cầu cập nhật
  const withdraw = async (r: ChangeReq) => {
    try {
      await staffCall(`/api/v1/ops/change-requests/${r.id}/cancel`, {
        method: "POST",
      });
      toast.ok(R.ch.withdrawn);
      loadCp();
    } catch (x) {
      toast.err(fail(x));
    }
  };
  const c = d?.customer;
  const x = d?.extra ?? {};
  const kv: [string, React.ReactNode][] = c
    ? [
        ["cif", c.cif],
        ["gender", c.gender],
        ["dob", x.dob_year],
        ["id", c.id_number],
        ["phone", c.phone],
        ["email", x.email],
        ["acc", c.account_no ?? "—"],
        ["branch", x.branch],
        [
          "method",
          x.method === "VNEID" ? "VNeID" : x.method === "EKYC" ? "eKYC" : "—",
        ],
        ["code", x.application_code ?? "—"],
        ["opened", f.date(c.created_at)],
        ["last", c.last_login_at ? f.dt(c.last_login_at) : "—"],
        ["devices", x.devices],
        ["cards", x.cards],
        ...(c.status !== "ACTIVE" || Number(x.failed_login_count) > 0
          ? ([["fails", x.failed_login_count]] as [string, React.ReactNode][])
          : []),
        ...(x.locked_at
          ? ([["lockedAt", f.dt(String(x.locked_at))]] as [
              string,
              React.ReactNode,
            ][])
          : []),
        ...(x.locked_until
          ? ([["lockedUntil", f.dt(String(x.locked_until))]] as [
              string,
              React.ReactNode,
            ][])
          : []),
      ]
    : [];
  const locked = c && (c.status === "LOCKED" || c.status === "TEMP_LOCKED");
  return (
    <div className="mdl" role="dialog" aria-modal="true" onClick={onClose}>
      <div className="wide cu-m" onClick={(e) => e.stopPropagation()}>
        <h3>
          {O.detail}
          <button className="ib" onClick={onClose} aria-label={o.close}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        {err && <Alert>{err}</Alert>}
        {!c ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 260, borderRadius: 12 }}
          />
        ) : (
          <>
            <div className="cu-head">
              <div>
                <b>{c.full_name}</b>
                <div>
                  <StatusTag c={c} />
                </div>
              </div>
              {!mode && (
                <div className="cu-acts">
                  {canChange && cp && !cp.pending && (
                    <button className="b s o" onClick={() => setMode("change")}>
                      <Icon n="edit" s={16} />
                      {R.ch.btn}
                    </button>
                  )}
                  {canFace && cp && c.status !== "LOCKED" && (
                    <button className="b s o" onClick={() => setMode("face")}>
                      <Icon n="face" s={16} />
                      {R.fc.btn}
                    </button>
                  )}
                  {locked && canReq && !c.unlock_pending && (
                    <button className="b s" onClick={() => setMode("unlock")}>
                      <Icon n="unlock" s={16} />
                      {O.unlockBtn}
                    </button>
                  )}
                </div>
              )}
              {c.unlock_pending && <span className="tag w">{O.pending}</span>}
            </div>
            {cp?.pending && !mode && (
              <p className="dw-note" style={{ margin: "0 0 10px" }}>
                <Icon n="clock" s={13} /> {R.ch.pending}
              </p>
            )}
            {mode === "unlock" ? (
              <UnlockForm
                id={c.id}
                name={c.full_name}
                onCancel={() => setMode("")}
                onDone={() => {
                  setMode("");
                  toast.ok(O.sent);
                  load();
                  onChanged();
                }}
              />
            ) : mode === "change" && cp ? (
              <ChangeForm
                id={c.id}
                name={c.full_name}
                data={cp}
                onCancel={() => setMode("")}
                onDone={(code) => {
                  setMode("");
                  toast.ok(R.ch.sent(code));
                  load();
                }}
              />
            ) : mode === "face" && cp ? (
              <FaceForm
                id={c.id}
                name={c.full_name}
                face={cp.face}
                onCancel={() => setMode("")}
                onDone={() => {
                  setMode("");
                  toast.ok(R.fc.done);
                  load();
                }}
              />
            ) : (
              <>
                <div className="kv cu-kv">
                  {kv.map(([k, v]) => (
                    <div key={k}>
                      <span>{O.f[k]}</span>
                      <b>{v ?? "—"}</b>
                    </div>
                  ))}
                </div>
                <Balances id={c.id} />
                {cp && (
                  <ChangeHistory items={cp.requests} onWithdraw={withdraw} />
                )}
                {d.unlock_requests.length > 0 && (
                  <>
                    <h4 className="cu-h4">{O.history}</h4>
                    <div className="cu-ul">
                      {d.unlock_requests.map((u) => (
                        <div key={u.id}>
                          <span
                            className={
                              "tag " +
                              (u.status === "APPROVED"
                                ? "s"
                                : u.status === "REJECTED"
                                  ? "e"
                                  : "w")
                            }
                          >
                            {o.ust[u.status]}
                          </span>
                          <div>
                            <b>{u.reason}</b>
                            <small>
                              {o.ul.by(u.requested_by, f.dt(u.created_at))}
                              {u.decided_by && u.decided_at && (
                                <>
                                  {" "}
                                  ·{" "}
                                  {o.ul.decided(
                                    u.decided_by,
                                    f.dt(u.decided_at),
                                  )}
                                </>
                              )}
                              {u.decision_note && <> · “{u.decision_note}”</>}
                            </small>
                          </div>
                        </div>
                      ))}
                    </div>
                  </>
                )}
                <p className="dw-note">
                  <Icon n="shield" s={13} /> {O.logged}
                </p>
              </>
            )}
          </>
        )}
      </div>
    </div>
  );
}

// Component UnlockForm: form đề nghị mở khóa khách
function UnlockForm({
  id,
  name,
  onCancel,
  onDone,
}: {
  id: string;
  name: string;
  onCancel: () => void;
  onDone: () => void;
}) {
  const o = useO();
  const O = o.cu;
  const { fail } = useStaff();
  const [reason, setReason] = useState("");
  const [ok, setOk] = useState(false);
  const [pin, setPin] = useState(""); // GD-10 chốt 28/11: xác nhận bằng PIN 6 số
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // Hàm send: gửi đề nghị mở khóa
  const send = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    setFe({});
    try {
      await staffCall(`/api/v1/ops/customers/${id}/unlock-request`, {
        method: "POST",
        body: { reason, id_checked: ok, pin },
      });
      onDone();
    } catch (x) {
      setFe(fieldErrors(x));
      setErr(fail(x));
      setPin("");
    } finally {
      setBusy(false);
    }
  };
  return (
    <form onSubmit={send} className="cu-form">
      <h4 className="cu-h4">
        {O.reqTitle} · {name}
      </h4>
      <p className="dw-note" style={{ margin: 0 }}>
        {O.reqSub}
      </p>
      <label className="fl">
        <span>{O.reason}</span>
        <textarea
          value={reason}
          onChange={(e) => setReason(e.target.value)}
          placeholder={O.reasonPh}
          autoFocus
        />
        {fe.reason && (
          <small className="hint" style={{ color: "var(--bad)" }}>
            {fe.reason}
          </small>
        )}
      </label>
      <label className="chk">
        <input
          type="checkbox"
          checked={ok}
          onChange={(e) => setOk(e.target.checked)}
        />
        <span>{O.idCheck}</span>
      </label>
      {fe.id_checked && (
        <small className="hint" style={{ color: "var(--bad)" }}>
          {fe.id_checked}
        </small>
      )}
      <PinField
        label={o.pin6}
        len={6}
        value={pin}
        onChange={setPin}
        autoFocus={false}
      />
      <Alert>{err}</Alert>
      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}>
        <button type="button" className="b o" onClick={onCancel}>
          {o.cancel}
        </button>
        <button className="b" disabled={busy}>
          {O.send}
        </button>
      </div>
    </form>
  );
}

// Component Balances: GD-07 (chốt 28/11) mặc định ẩn số dư; khách có mặt tại quầy, GDV tick "Đã đối chiếu CCCD gốc"
// rồi bấm Xem số dư thì backend mới trả số dư (và ghi audit_logs BALANCE_VIEW)
function Balances({ id }: { id: string }) {
  const O = useO().cu;
  const f = useFmt();
  const { fail } = useStaff();
  const [ok, setOk] = useState(false);
  const [rows, setRows] = useState<
    | { account_no: string; type: string; balance: number; status: string }[]
    | null
  >(null);
  const [err, setErr] = useState("");
  // Hàm show: gọi API xem số dư
  const show = async () => {
    setErr("");
    try {
      setRows(
        (
          await staffCall<{
            accounts: {
              account_no: string;
              type: string;
              balance: number;
              status: string;
            }[];
          }>(`/api/v1/ops/customers/${id}/balances`, {
            method: "POST",
            body: { id_checked: ok },
          })
        ).accounts,
      );
    } catch (e) {
      setErr(fail(e));
    }
  };
  return (
    <>
      <h4 className="cu-h4">{O.balTitle}</h4>
      {rows ? (
        <div className="kv">
          {rows.map((a) => (
            <div key={a.account_no}>
              <span>
                {a.account_no} · {a.status}
              </span>
              <b>{f.money(a.balance)}</b>
            </div>
          ))}
        </div>
      ) : (
        <div
          style={{
            display: "flex",
            gap: 12,
            alignItems: "center",
            flexWrap: "wrap",
          }}
        >
          <label
            style={{
              display: "flex",
              gap: 8,
              alignItems: "center",
              fontSize: 14,
            }}
          >
            <input
              type="checkbox"
              checked={ok}
              onChange={(e) => setOk(e.target.checked)}
            />
            {O.balCheck}
          </label>
          <button className="b s o" disabled={!ok} onClick={show}>
            <Icon n="eye" s={16} />
            {O.balBtn}
          </button>
        </div>
      )}
      {err && <Alert>{err}</Alert>}
    </>
  );
}
