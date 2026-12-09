"use client";
// KS-06: KSV duyệt / từ chối yêu cầu mở khóa tài khoản khách do GDV lập. Xác nhận bằng PIN 6 số.
import { useCallback, useEffect, useState, type FormEvent } from "react";
import Link from "next/link";
import { staffCall } from "@/shared/auth/staff";
import { useO } from "@/shared/i18n/ops";
import Icon from "@/shared/ui/Icon";
import { Alert, PageBar, PageBox, useFmt, usePage } from "@/shared/ui/kit";
import { PinField } from "@/shared/ui/settings-kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import "@/shared/ui/settings.css";
import { toast } from "@/shared/toast";

// Kiểu Req: một đề nghị mở khóa
type Req = {
  id: number;
  user_id: string;
  customer_name: string;
  cif: string;
  id_number: string;
  phone: string;
  lock_reason: string | null;
  reason: string;
  status: string;
  requested_by: string;
  decided_by: string | null;
  decision_note: string | null;
  created_at: string;
  decided_at: string | null;
};

// Component OpsUnlocks: trang duyệt mở khóa khách
export default function OpsUnlocks() {
  const O = useO().ul;
  return (
    <StaffShell need={["customer.unlock.approve"]} title={O.title} sub={O.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: danh sách đề nghị
function Body() {
  const o = useO();
  const O = o.ul;
  const f = useFmt();
  const { fail, reloadCounts } = useStaff();
  const [status, setStatus] = useState("PENDING");
  const [rows, setRows] = useState<Req[] | null>(null);
  const [act, setAct] = useState<{ r: Req; approve: boolean } | null>(null);
  const [err, setErr] = useState("");
  const pg = usePage(rows, 10, status);
  const load = useCallback(() => {
    setRows(null);
    staffCall<{ items: Req[] }>("/api/v1/ops/unlock-requests?status=" + status)
      .then((r) => setRows(r.items))
      .catch((e) => setErr(fail(e)));
  }, [status, fail]);
  useEffect(() => {
    load();
  }, [load]);

  return (
    <>
      {err && (
        <div style={{ marginBottom: 14 }}>
          <Alert>{err}</Alert>
        </div>
      )}
      <div className="pnl">
        <div className="flt" style={{ marginBottom: 14 }}>
          {Object.entries(O.tabs).map(([k, v]) => (
            <button
              key={k}
              className={status === k ? "on" : ""}
              onClick={() => setStatus(k)}
            >
              {v}
            </button>
          ))}
        </div>
        {!rows ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 180, borderRadius: 12 }}
          />
        ) : rows.length === 0 ? (
          <div className="empty">{O.none}</div>
        ) : (
          <>
            <PageBox multi={pg.pages > 1} resetKey={status}>
              <div className="ul-list">
                {pg.rows!.map((r) => (
                  <div key={r.id} className="ul-i">
                    <div className="ul-top">
                      <div>
                        <b>{r.customer_name}</b>
                        <small>
                          CIF {r.cif} · CCCD {r.id_number} · {r.phone}
                        </small>
                      </div>
                      <span
                        className={
                          "tag " +
                          (r.status === "APPROVED"
                            ? "s"
                            : r.status === "REJECTED"
                              ? "e"
                              : "w")
                        }
                      >
                        {o.ust[r.status]}
                      </span>
                    </div>
                    <div className="ul-why">
                      {r.lock_reason && (
                        <span className="tag">
                          {o.lockReason[r.lock_reason] ?? r.lock_reason}
                        </span>
                      )}
                      <p>“{r.reason}”</p>
                      <small>
                        {O.by(r.requested_by, f.dt(r.created_at))}
                        {r.decided_by && r.decided_at && (
                          <> · {O.decided(r.decided_by, f.dt(r.decided_at))}</>
                        )}
                        {r.decision_note && <> · “{r.decision_note}”</>}
                      </small>
                    </div>
                    {r.status === "PENDING" && (
                      <div className="ul-act">
                        <Link
                          className="b s o"
                          href={"/staff/customers?id=" + r.user_id}
                        >
                          <Icon n="user" s={16} />
                          {o.cu.view}
                        </Link>
                        <button
                          className="b s o"
                          style={{ color: "var(--bad)" }}
                          onClick={() => {
                            setAct({ r, approve: false });
                          }}
                        >
                          {O.reject}
                        </button>
                        <button
                          className="b s"
                          onClick={() => {
                            setAct({ r, approve: true });
                          }}
                        >
                          <Icon n="unlock" s={16} />
                          {O.approve}
                        </button>
                      </div>
                    )}
                  </div>
                ))}
              </div>
            </PageBox>
            <PageBar pg={pg} />
          </>
        )}
      </div>
      {act && (
        <DecideModal
          r={act.r}
          approve={act.approve}
          onClose={() => setAct(null)}
          onDone={() => {
            setAct(null);
            toast.ok(O.done);
            load();
            reloadCounts();
          }}
        />
      )}
    </>
  );
}

// Component DecideModal: hộp duyệt / từ chối mở khóa
function DecideModal({
  r,
  approve,
  onClose,
  onDone,
}: {
  r: Req;
  approve: boolean;
  onClose: () => void;
  onDone: () => void;
}) {
  const o = useO();
  const O = o.ul;
  const { fail } = useStaff();
  const [pin, setPin] = useState("");
  const [note, setNote] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // Hàm go: gửi quyết định
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      await staffCall(`/api/v1/ops/unlock-requests/${r.id}/decide`, {
        method: "POST",
        body: { approve, note, pin },
      });
      onDone();
    } catch (x) {
      setErr(fail(x));
      setPin("");
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="wide">
        <h3>
          {approve ? O.approve : O.reject}
          <button className="ib" onClick={onClose} aria-label={o.cancel}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        <p style={{ textAlign: "left", margin: "6px 0 16px" }}>
          {approve
            ? O.askApprove(r.customer_name)
            : O.askReject(r.customer_name)}
        </p>
        <form onSubmit={go} style={{ display: "grid", gap: 14 }}>
          <label className="fl">
            <span>{O.note}</span>
            <textarea
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder={approve ? "" : O.notePh}
            />
          </label>
          <PinField label={O.pin} len={6} value={pin} onChange={setPin} />
          <Alert>{err}</Alert>
          <div
            style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}
          >
            <button type="button" className="b o" onClick={onClose}>
              {o.cancel}
            </button>
            <button
              className={"b" + (approve ? "" : " d")}
              disabled={busy || pin.length < 6}
            >
              {approve ? O.approve : O.reject}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
