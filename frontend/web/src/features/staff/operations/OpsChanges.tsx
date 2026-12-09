"use client";
// KS-06: KSV duyệt / từ chối yêu cầu cập nhật thông tin khách do GDV lập tại quầy (GD-08). Xác nhận bằng PIN 6 số.
// Mở thẳng một yêu cầu: /staff/profile-changes?id=...
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useR } from "@/shared/i18n/req";
import Icon from "@/shared/ui/Icon";
import { Alert, PageBar, PageBox, srvPg, useFmt } from "@/shared/ui/kit";
import { PinField } from "@/shared/ui/settings-kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import type { ChangeReq } from "@/features/staff/products/CounterServices";
import "@/shared/ui/settings.css";
import { toast } from "@/shared/toast";

const ORDER = [
  "full_name",
  "id_number",
  "id_issue_date",
  "id_expiry",
  "address",
  "current_address",
  "phone",
  "email",
  "occupation",
];

// Component OpsChanges: trang duyệt yêu cầu cập nhật thông tin khách
export default function OpsChanges() {
  const A = useR().ap;
  return (
    <StaffShell need={["customer.change.approve"]} title={A.title} sub={A.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: danh sách yêu cầu
function Body() {
  const R = useR();
  const A = R.ap;
  const f = useFmt();
  const { fail, reloadCounts } = useStaff();
  const [status, setStatus] = useState("PENDING");
  const [page, setPage] = useState(1);
  const [d, setD] = useState<{ items: ChangeReq[]; total: number } | null>(
    null,
  );
  const [open, setOpen] = useState<number | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => {
    staffCall<{ items: ChangeReq[]; total: number }>(
      `/api/v1/ops/change-requests?status=${status}&page=${page}&size=10`,
    )
      .then(setD)
      .catch((e) => setErr(fail(e)));
  }, [status, page, fail]);
  useEffect(() => {
    load();
  }, [load]);
  useEffect(() => {
    const id = new URLSearchParams(location.search).get("id");
    if (id) setOpen(Number(id));
  }, []);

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
            style={{ width: "100%", height: 180, borderRadius: 12 }}
          />
        ) : d.items.length === 0 ? (
          <div className="empty">{A.none}</div>
        ) : (
          <>
            <PageBox multi={(d.total ?? 0) > 10} resetKey={status}>
              <div className="ul-list">
                {d.items.map((r) => (
                  <div key={r.id} className="ul-i">
                    <div className="ul-top">
                      <div>
                        <b>{r.customer_name}</b>
                        <small>
                          {r.code} · CIF {r.cif}
                        </small>
                      </div>
                      <span
                        className={
                          "tag " +
                          (r.status === "APPROVED"
                            ? "s"
                            : r.status === "REJECTED"
                              ? "e"
                              : r.status === "PENDING"
                                ? "w"
                                : "")
                        }
                      >
                        {R.rst[r.status]}
                      </span>
                    </div>
                    <div className="ul-why">
                      <div className="ch-tags">
                        {ORDER.filter((k) => r.changes[k]).map((k) => (
                          <span key={k} className="tag">
                            {R.field[k]}
                          </span>
                        ))}
                        <span className="tag">{R.doc[r.doc_type]}</span>
                      </div>
                      <p>“{r.reason}”</p>
                      <small>
                        {A.by(r.requested_by, f.dt(r.created_at))}
                        {r.decided_by && r.decided_at && (
                          <> · {A.decided(r.decided_by, f.dt(r.decided_at))}</>
                        )}
                        {r.decision_note && <> · “{r.decision_note}”</>}
                      </small>
                    </div>
                    <div className="ul-act">
                      <button
                        className={"b s" + (r.status === "PENDING" ? "" : " o")}
                        onClick={() => setOpen(r.id)}
                      >
                        <Icon n="eye" s={16} />
                        {A.view}
                      </button>
                    </div>
                  </div>
                ))}
              </div>
            </PageBox>
            <PageBar pg={srvPg(page, setPage, d.total, d.items.length)} />
          </>
        )}
      </div>
      {open && (
        <Detail
          id={open}
          onClose={() => {
            setOpen(null);
            history.replaceState(null, "", location.pathname);
          }}
          onDone={() => {
            setOpen(null);
            toast.ok(A.done);
            load();
            reloadCounts();
            history.replaceState(null, "", location.pathname);
          }}
        />
      )}
    </>
  );
}

// Component Detail: xem yêu cầu và duyệt / từ chối
function Detail({
  id,
  onClose,
  onDone,
}: {
  id: number;
  onClose: () => void;
  onDone: () => void;
}) {
  const R = useR();
  const A = R.ap;
  const f = useFmt();
  const { me, fail } = useStaff();
  const [r, setR] = useState<ChangeReq | null>(null);
  const [act, setAct] = useState<boolean | null>(null);
  const [pin, setPin] = useState("");
  const [note, setNote] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [zoom, setZoom] = useState(false);
  useEffect(() => {
    staffCall<{ request: ChangeReq }>(`/api/v1/ops/change-requests/${id}`)
      .then((x) => setR(x.request))
      .catch((e) => setErr(fail(e)));
  }, [id, fail]);
  const mine = r?.requested_by_id === me.staff.id;
  // Hàm go: gửi quyết định duyệt
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      await staffCall(`/api/v1/ops/change-requests/${id}/decide`, {
        method: "POST",
        body: { approve: act, note, pin },
      });
      onDone();
    } catch (x) {
      setErr(fail(x));
      setPin("");
    } finally {
      setBusy(false);
    }
  };
  // Hàm show: hiện giá trị (ngày thì đổi sang dd/mm/yyyy)
  const show = (k: string, v: string) =>
    (k === "id_issue_date" || k === "id_expiry") && v
      ? v.split("-").reverse().join("/")
      : v || "—";
  return (
    <div className="mdl" role="dialog" aria-modal="true" onClick={onClose}>
      <div className="wide cu-m" onClick={(e) => e.stopPropagation()}>
        <h3>
          {r ? A.detail(r.code) : "…"}
          <button className="ib" onClick={onClose} aria-label={R.close}>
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
                <b>{r.customer_name}</b>
                <div>
                  <span className="tag">CIF {r.cif}</span>
                  <small>{A.by(r.requested_by, f.dt(r.created_at))}</small>
                </div>
              </div>
              <span
                className={
                  "tag " +
                  (r.status === "APPROVED"
                    ? "s"
                    : r.status === "REJECTED"
                      ? "e"
                      : r.status === "PENDING"
                        ? "w"
                        : "")
                }
              >
                {R.rst[r.status]}
              </span>
            </div>
            <div className="ch-grid">
              <div className="ch-tbl">
                <div className="ch-row h">
                  <span />
                  <span>{A.old}</span>
                  <span>{A.nw}</span>
                </div>
                {ORDER.filter((k) => r.changes[k])
                  .map((k) => [k, r.changes[k]] as const)
                  .map(([k, v]) => (
                    <div key={k} className="ch-row">
                      <span>{R.field[k]}</span>
                      <span className="o">{show(k, v.old)}</span>
                      <b>{show(k, v.new)}</b>
                    </div>
                  ))}
                <div className="ch-why">
                  <span>{R.ch.reason}</span>
                  <p>“{r.reason}”</p>
                </div>
              </div>
              <div className="ch-doc">
                <span>{R.doc[r.doc_type]}</span>
                {r.doc_image && (
                  <button type="button" onClick={() => setZoom(true)}>
                    <img src={r.doc_image} alt="" />
                  </button>
                )}
              </div>
            </div>
            {r.status === "PENDING" &&
              (mine ? (
                <p className="dw-note">
                  <Icon n="alert" s={13} /> {A.self}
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
                      autoFocus={!act}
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
                      {R.back}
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
            {r.decision_note && r.status !== "PENDING" && (
              <p className="dw-note">
                “{r.decision_note}” · {r.decided_by}
              </p>
            )}
          </>
        )}
      </div>
      {zoom && r?.doc_image && (
        <div
          className="ch-zoom"
          onClick={(e) => {
            e.stopPropagation();
            setZoom(false);
          }}
        >
          <img src={r.doc_image} alt="" />
        </div>
      )}
    </div>
  );
}
