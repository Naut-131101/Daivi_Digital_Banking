"use client";
// KS-08: Giám sát > Cảnh báo bất thường. Đợt 30/11 làm lại theo chấm điểm rủi ro:
//   - Tab "Lệnh tạm giữ": lệnh chuyển tiền bị giữ (điểm từ 70 hoặc tài khoản nhận nghi ngờ). KSV Giải phóng hoặc Hủy bằng PIN 6 số, có ghi chú.
//   - Tab "Cảnh báo": các lần đăng nhập / giao dịch có điểm từ ngưỡng cảnh báo trong 7 ngày (loại, khách, CIF, điểm, dấu hiệu, số tiền, IP, trạng thái).
import { useCallback, useEffect, useState, type FormEvent } from "react";
import Link from "next/link";
import { staffCall } from "@/shared/auth/staff";
import { useO } from "@/shared/i18n/ops";
import Icon from "@/shared/ui/Icon";
import { Alert, PageBar, PageBox, useFmt, usePage } from "@/shared/ui/kit";
import { PinField } from "@/shared/ui/settings-kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { toast } from "@/shared/toast";
import "@/shared/ui/settings.css";

// Kiểu Reason: một dấu hiệu bị cộng điểm
type Reason = { code: string; label: string; points: number };
// Kiểu Hold: một lệnh bị tạm giữ (giống HoldRow của backend)
type Hold = {
  transfer_id: string;
  ref: string;
  customer_name: string;
  cif: string;
  amount: number;
  bank_name: string;
  to_account_no: string;
  to_name: string;
  score: number | null;
  reasons: Reason[];
  status: "PENDING" | "RELEASED" | "CANCELLED";
  customer_reply: "ME" | "NOT_ME" | null;
  decided_by: string | null;
  note: string | null;
  created_at: string;
  decided_at: string | null;
};
// Kiểu Al: một lần chấm điểm bị cảnh báo
type Al = {
  id: number;
  kind: "LOGIN" | "TRANSFER";
  action: "FACE" | "HOLD";
  score: number;
  reasons: Reason[];
  user_id: string;
  full_name: string;
  cif: string;
  ref: string | null;
  amount: number | null;
  last_at: string;
  last_ip: string | null;
  status: string;
};

// Component SupAlerts: trang cảnh báo bất thường
export default function SupAlerts() {
  const O = useO().al;
  return (
    <StaffShell need={["alert.view"]} title={O.title} sub={O.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: 2 tab, mặc định mở tab Lệnh tạm giữ vì đó là việc KSV phải xử lý
function Body() {
  const O = useO().al;
  const [tab, setTab] = useState<"holds" | "alerts">("holds");
  const [pending, setPending] = useState<number | null>(null);
  return (
    <div className="pnl">
      <div className="flt" style={{ marginBottom: 14 }}>
        <button
          className={tab === "holds" ? "on" : ""}
          onClick={() => setTab("holds")}
        >
          {O.tabHolds}
          {pending ? ` (${pending})` : ""}
        </button>
        <button
          className={tab === "alerts" ? "on" : ""}
          onClick={() => setTab("alerts")}
        >
          {O.tabAlerts}
        </button>
      </div>
      {tab === "holds" ? <Holds onCount={setPending} /> : <Alerts />}
    </div>
  );
}

// Hàm Reasons: hiện các dấu hiệu dạng thẻ nhỏ "IP lạ +20"
function Reasons({ list }: { list: Reason[] }) {
  return (
    <div className="al-rs">
      {list.map((r) => (
        <span key={r.code} className="tag">
          {r.label}
          {r.points ? ` +${r.points}` : ""}
        </span>
      ))}
    </div>
  );
}

// ---------- Tab Lệnh tạm giữ ----------

const HST = ["PENDING", "RELEASED", "CANCELLED"] as const;

// Component Holds: danh sách lệnh tạm giữ theo trạng thái
function Holds({ onCount }: { onCount: (n: number) => void }) {
  const o = useO();
  const O = o.al;
  const f = useFmt();
  const { me, fail } = useStaff();
  const canDecide = me.permissions.includes("hold.decide");
  const [st, setSt] = useState<(typeof HST)[number]>("PENDING");
  const [rows, setRows] = useState<Hold[] | null>(null);
  const [err, setErr] = useState("");
  const [open, setOpen] = useState<{
    h: Hold;
    act: "RELEASE" | "CANCEL";
  } | null>(null);

  const load = useCallback(() => {
    setRows(null);
    setErr("");
    staffCall<{ items: Hold[]; pending: number }>(
      "/api/v1/ops/holds?status=" + st,
    )
      .then((r) => {
        setRows(r.items);
        onCount(r.pending);
      })
      .catch((e) => {
        setErr(fail(e));
        setRows([]);
      });
  }, [st, fail, onCount]);
  useEffect(() => {
    load();
  }, [load]);
  const pg = usePage(rows, 10, st);

  return (
    <>
      <div className="flt" style={{ margin: "0 0 14px" }}>
        {HST.map((k) => (
          <button
            key={k}
            className={st === k ? "on" : ""}
            onClick={() => setSt(k)}
          >
            {O.hst[k]}
          </button>
        ))}
      </div>
      {err && <Alert>{err}</Alert>}
      {!rows ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 220, borderRadius: 12 }}
        />
      ) : rows.length === 0 ? (
        <div className="empty">{O.noHold}</div>
      ) : (
        <>
          <PageBox multi={pg.pages > 1} resetKey={st}>
            <div className="al-list">
              {pg.rows!.map((h) => (
                <div
                  key={h.transfer_id}
                  className={"al-i " + (h.status === "PENDING" ? "hi" : "md")}
                >
                  <i>
                    <Icon n="send" s={18} />
                  </i>
                  <div className="al-t">
                    <b>
                      {f.money(h.amount)} → {h.to_name}
                      <span className="tag e">{O.score(h.score ?? 0)}</span>
                    </b>
                    <small>
                      {h.customer_name} · CIF {h.cif} · {h.ref}
                    </small>
                    <small>
                      {h.bank_name} · {h.to_account_no} ·{" "}
                      {O.heldAt(f.dt(h.created_at))}
                    </small>
                    <Reasons list={h.reasons} />
                    <small className={h.customer_reply === "ME" ? "al-ok" : ""}>
                      {O.reply[h.customer_reply ?? "NONE"]}
                    </small>
                    {h.status !== "PENDING" && (
                      <small>
                        {O.decided(
                          h.decided_by ?? "",
                          h.decided_at ? f.dt(h.decided_at) : "",
                        )}
                        {h.note ? ` · “${h.note}”` : ""}
                      </small>
                    )}
                  </div>
                  {h.status === "PENDING" && canDecide && (
                    <div className="al-acts">
                      <button
                        className="b s"
                        onClick={() => setOpen({ h, act: "RELEASE" })}
                      >
                        <Icon n="check" s={15} />
                        {O.release}
                      </button>
                      <button
                        className="b s o d"
                        onClick={() => setOpen({ h, act: "CANCEL" })}
                      >
                        {O.cancel}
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
      {open && (
        <Decide
          h={open.h}
          act={open.act}
          onClose={() => setOpen(null)}
          onDone={(m) => {
            toast.ok(m);
            setOpen(null);
            load();
          }}
        />
      )}
    </>
  );
}

// Component Decide: hộp nhập ghi chú + PIN 6 số để giải phóng hoặc hủy lệnh
function Decide({
  h,
  act,
  onClose,
  onDone,
}: {
  h: Hold;
  act: "RELEASE" | "CANCEL";
  onClose: () => void;
  onDone: (msg: string) => void;
}) {
  const O = useO().al;
  const f = useFmt();
  const { fail } = useStaff();
  const [note, setNote] = useState("");
  const [pin, setPin] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  // Hàm go: gửi quyết định lên backend; sai PIN thì xóa ô PIN cho nhập lại
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      const r = await staffCall<{ message: string }>(
        `/api/v1/ops/holds/${h.transfer_id}/decide`,
        { method: "POST", body: { action: act, note, pin } },
      );
      onDone(r.message);
    } catch (x) {
      setErr(fail(x));
      setPin("");
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="mdl" role="dialog" aria-modal="true" onClick={onClose}>
      <div className="cu-m" onClick={(e) => e.stopPropagation()}>
        <form onSubmit={go} style={{ display: "grid", gap: 14 }}>
          <h3>
            {act === "RELEASE" ? O.release : O.cancel} · {h.ref}
          </h3>
          <p className="st-mt">
            {act === "RELEASE"
              ? O.releaseAsk(f.money(h.amount), h.to_name)
              : O.cancelAsk(f.money(h.amount), h.customer_name)}
          </p>
          <label className="fl">
            <span>{O.note}</span>
            <textarea
              value={note}
              maxLength={250}
              onChange={(e) => setNote(e.target.value)}
              placeholder={O.notePh}
            />
          </label>
          <PinField label={O.pin} len={6} value={pin} onChange={setPin} />
          {err && <Alert>{err}</Alert>}
          <div
            style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}
          >
            <button type="button" className="b o" onClick={onClose}>
              {O.back}
            </button>
            <button
              className={"b" + (act === "CANCEL" ? " d" : "")}
              disabled={busy || pin.length < 6}
            >
              {act === "RELEASE" ? O.release : O.cancel}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

// ---------- Tab Cảnh báo ----------

// Component Alerts: các lần chấm điểm bị cảnh báo trong 7 ngày
function Alerts() {
  const o = useO();
  const O = o.al;
  const f = useFmt();
  const { fail } = useStaff();
  const [rows, setRows] = useState<Al[] | null>(null);
  const [kind, setKind] = useState("");
  const [err, setErr] = useState("");
  useEffect(() => {
    staffCall<{ items: Al[] }>("/api/v1/ops/alerts")
      .then((r) => setRows(r.items))
      .catch((e) => {
        setErr(fail(e));
        setRows([]);
      });
  }, [fail]);
  const shown = (rows ?? []).filter((r) => !kind || r.kind === kind);
  const high = (rows ?? []).filter((r) => r.action === "HOLD").length;
  const pg = usePage(shown, 10, kind);

  return (
    <>
      {err && <Alert>{err}</Alert>}
      <h3>{rows ? O.count(high, rows.length - high) : "…"}</h3>
      <div className="flt" style={{ margin: "4px 0 14px" }}>
        <button className={!kind ? "on" : ""} onClick={() => setKind("")}>
          {O.all}
        </button>
        {Object.entries(O.kind).map(([k, v]) => (
          <button
            key={k}
            className={kind === k ? "on" : ""}
            onClick={() => setKind(k)}
          >
            {v}
          </button>
        ))}
      </div>
      {!rows ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 220, borderRadius: 12 }}
        />
      ) : shown.length === 0 ? (
        <div className="empty">{O.none}</div>
      ) : (
        <>
          <PageBox multi={pg.pages > 1} resetKey={kind}>
            <div className="al-list">
              {pg.rows!.map((a) => (
                <div
                  key={a.id}
                  className={"al-i " + (a.action === "HOLD" ? "hi" : "md")}
                >
                  <i>
                    <Icon n={a.kind === "LOGIN" ? "lock" : "send"} s={18} />
                  </i>
                  <div className="al-t">
                    <b>
                      {O.kind[a.kind]}
                      <span
                        className={"tag " + (a.action === "HOLD" ? "e" : "w")}
                      >
                        {O.level[a.action]} · {O.score(a.score)}
                      </span>
                    </b>
                    <small>
                      {a.full_name} · CIF {a.cif} ·{" "}
                      {o.cst[a.status] ?? a.status}
                    </small>
                    <small>
                      {[
                        a.amount ? f.money(a.amount) : "",
                        a.ref,
                        f.dt(a.last_at),
                        a.last_ip && "IP " + a.last_ip,
                      ]
                        .filter(Boolean)
                        .join(" · ")}
                    </small>
                    <Reasons list={a.reasons} />
                  </div>
                  <Link
                    className="b s o"
                    href={"/staff/customers?id=" + a.user_id}
                  >
                    {O.view}
                  </Link>
                </div>
              ))}
            </div>
          </PageBox>
          <PageBar pg={pg} />
        </>
      )}
    </>
  );
}
