"use client";
// GD-09: GDV tiếp nhận và xử lý khiếu nại, tra soát. Danh sách phiếu (lọc, tìm, 10 phiếu/trang),
// mở phiếu: xem trao đổi và giao dịch liên quan, Nhận xử lý, trả lời / yêu cầu bổ sung, gửi ngân hàng nhận, đóng phiếu kèm kết quả.
import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type FormEvent,
} from "react";
import { useRouter } from "next/navigation";
import { staffCall } from "@/shared/auth/staff";
import { useR } from "@/shared/i18n/req";
import Icon from "@/shared/ui/Icon";
import { Alert, PageBar, PageBox, srvPg, useFmt } from "@/shared/ui/kit";
import { fieldErrors } from "@/shared/ui/settings-kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { shrinkImage } from "@/features/staff/products/CounterServices";
import { toast } from "@/shared/toast";
import "@/features/customer/support/support.css";

// Kiểu Ticket: một phiếu hỗ trợ
export type Ticket = {
  id: number;
  code: string;
  customer_name?: string;
  cif?: string;
  category: string;
  subject: string;
  transaction_ref: string | null;
  status: string;
  assigned_to: string | null;
  assigned_id?: string | null;
  result: string | null;
  rating: number | null;
  rating_note: string | null;
  due_at: string;
  created_at: string;
  updated_at: string;
  closed_at: string | null;
  unread: boolean;
  legal_due_at?: string;
  legal_warn?: boolean;
}; // GD-09: trần 30 ngày làm việc (thẻ quốc tế 105), còn 5 ngày thì cảnh báo
// Kiểu Msg: một tin nhắn trong phiếu
export type Msg = {
  id: number;
  author: string;
  staff_name: string | null;
  body: string;
  image: string | null;
  created_at: string;
};
// Kiểu Tx: giao dịch liên quan tới phiếu
export type Tx = {
  ref: string;
  direction: string;
  amount: number;
  counterparty_name: string | null;
  counterparty_bank: string | null;
  description: string;
  created_at: string;
};
// Kiểu TicketView: chi tiết phiếu
export type TicketView = {
  ticket: Ticket;
  messages: Msg[];
  transaction?: Tx;
  account_no?: string;
};

// Hàm stTone: chọn màu theo trạng thái phiếu
export const stTone = (s: string) =>
  s === "RESOLVED"
    ? "s"
    : s === "OPEN"
      ? "w"
      : s === "WAITING_CUSTOMER"
        ? ""
        : "i";

// Component OpsTickets: trang xử lý phiếu hỗ trợ
export default function OpsTickets() {
  const G = useR().gs;
  return (
    <StaffShell need={["ticket.handle"]} title={G.title} sub={G.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: bộ lọc và danh sách phiếu
function Body() {
  const R = useR();
  const G = R.gs;
  const f = useFmt();
  const { fail, reloadCounts } = useStaff();
  const [tab, setTab] = useState("ACTIVE");
  const [q, setQ] = useState("");
  const [kw, setKw] = useState("");
  const [page, setPage] = useState(1);
  const [d, setD] = useState<{
    items: Ticket[];
    total: number;
    counts: Record<string, number>;
  } | null>(null);
  const [open, setOpen] = useState<number | null>(null);
  const [err, setErr] = useState("");
  useEffect(() => {
    const t = setTimeout(() => {
      setKw(q.trim());
      setPage(1);
    }, 300);
    return () => clearTimeout(t);
  }, [q]);
  const load = useCallback(() => {
    const st = tab === "MINE" ? "ACTIVE" : tab;
    staffCall<{
      items: Ticket[];
      total: number;
      counts: Record<string, number>;
    }>(
      `/api/v1/ops/tickets?status=${st}&mine=${tab === "MINE" ? 1 : 0}&q=${encodeURIComponent(kw)}&page=${page}&size=10`,
    )
      .then(setD)
      .catch((e) => setErr(fail(e)));
  }, [tab, kw, page, fail]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm late: phiếu đã quá hạn xử lý chưa
  const late = (t: Ticket) =>
    t.status !== "RESOLVED" && new Date(t.due_at).getTime() < Date.now();

  return (
    <>
      {err && (
        <div style={{ marginBottom: 14 }}>
          <Alert>{err}</Alert>
        </div>
      )}
      <div className="pnl">
        <div className="flt" style={{ marginBottom: 12 }}>
          {Object.entries(G.tabs).map(([k, v]) => (
            <button
              key={k}
              className={tab === k ? "on" : ""}
              onClick={() => {
                setTab(k);
                setPage(1);
              }}
            >
              {v}
              {d && d.counts[k] > 0 && (
                <em className={"q-n" + (k === "OVERDUE" ? " bad" : "")}>
                  {d.counts[k]}
                </em>
              )}
            </button>
          ))}
        </div>
        <div className="tbar">
          <label className="inp">
            <Icon n="search" s={18} />
            <input
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={G.search}
            />
          </label>
        </div>
        {!d ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 200, borderRadius: 12 }}
          />
        ) : d.items.length === 0 ? (
          <div className="empty">{G.none}</div>
        ) : (
          <>
            <PageBox multi={d.total > 10} resetKey={tab + kw}>
              <div className="scroll">
                <table className="tbl ro">
                  <thead>
                    <tr>
                      {G.cols.map((c, i) => (
                        <th key={i}>{c}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {d.items.map((t) => (
                      <tr
                        key={t.id}
                        onClick={() => setOpen(t.id)}
                        style={{ cursor: "pointer" }}
                      >
                        <td>
                          <b>
                            {t.code}
                            {t.unread && (
                              <i className="tk-dot" title={R.tk.unread} />
                            )}
                          </b>
                          <small>{t.subject}</small>
                        </td>
                        <td>
                          {t.customer_name}
                          <small>CIF {t.cif}</small>
                        </td>
                        <td>{R.tk.cat[t.category]}</td>
                        <td>
                          <span className={"tag " + stTone(t.status)}>
                            {R.tk.st[t.status]}
                          </span>
                          {t.result && <small>{R.tk.res[t.result]}</small>}
                        </td>
                        <td>
                          <span className={late(t) ? "q-late" : ""}>
                            {f.dt(t.due_at)}
                          </span>
                          {late(t) && <small>{R.tk.overdue}</small>}
                          {t.legal_warn && t.legal_due_at && (
                            <small
                              style={{ color: "var(--bad)", fontWeight: 700 }}
                            >
                              {R.tk.legal(f.date(t.legal_due_at))}
                            </small>
                          )}
                        </td>
                        <td>{t.assigned_to ?? "—"}</td>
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
      {open && (
        <TicketModal
          id={open}
          onClose={() => setOpen(null)}
          onChanged={() => {
            load();
            reloadCounts();
          }}
        />
      )}
    </>
  );
}

/** Component Thread: luồng trao đổi trong phiếu (dùng chung cho khách và nhân viên). side là phía người đang xem. */
export function Thread({
  msgs,
  side,
}: {
  msgs: Msg[];
  side: "CUSTOMER" | "STAFF";
}) {
  const R = useR();
  const f = useFmt();
  const end = useRef<HTMLDivElement>(null);
  useEffect(() => {
    end.current?.scrollIntoView({ block: "nearest" });
  }, [msgs.length]);
  return (
    <div className="tk-thread">
      {msgs.map((m) =>
        m.author === "SYSTEM" ? (
          <div key={m.id} className="tk-sys">
            <span>{m.body}</span>
            <small>{f.dt(m.created_at)}</small>
          </div>
        ) : (
          <div key={m.id} className={"tk-m" + (m.author === side ? " me" : "")}>
            <small>
              {m.author === side
                ? R.tk.me
                : m.author === "STAFF"
                  ? side === "STAFF"
                    ? m.staff_name
                    : R.tk.bank
                  : R.tk.cust}{" "}
              · {f.dt(m.created_at)}
            </small>
            <p>{m.body}</p>
            {m.image && (
              <a href={m.image} target="_blank" rel="noreferrer">
                <img src={m.image} alt="" />
              </a>
            )}
          </div>
        ),
      )}
      <div ref={end} />
    </div>
  );
}

// Component TxCard: thông tin giao dịch liên quan
export function TxCard({ tx }: { tx: Tx }) {
  const R = useR();
  const f = useFmt();
  return (
    <div className="tk-tx">
      <span>{R.tk.tx}</span>
      <b className={tx.direction === "DEBIT" ? "" : "up"}>
        {tx.direction === "DEBIT" ? "−" : "+"}
        {f.money(tx.amount)}
      </b>
      <small>
        {tx.counterparty_name ?? "—"}
        {tx.counterparty_bank && <> · {tx.counterparty_bank}</>} ·{" "}
        {f.dt(tx.created_at)}
      </small>
      <small>
        {tx.ref} · {tx.description}
      </small>
    </div>
  );
}

/** Component Composer: ô soạn tin + đính kèm ảnh (dùng chung) */
export function Composer({
  ph,
  busy,
  onSend,
  extra,
}: {
  ph: string;
  busy?: boolean;
  onSend: (body: string, image: string, more: boolean) => Promise<boolean>;
  extra?: string;
}) {
  const R = useR();
  const [body, setBody] = useState("");
  const [img, setImg] = useState("");
  const [err, setErr] = useState("");
  const file = useRef<HTMLInputElement>(null);
  // Hàm go: gửi tin (more = true thì gửi kèm thao tác khác)
  const go = async (more: boolean) => {
    setErr("");
    if (body.trim().length < 2) return;
    if (await onSend(body.trim(), img, more)) {
      setBody("");
      setImg("");
    }
  };
  return (
    <form
      className="tk-comp"
      onSubmit={(e: FormEvent) => {
        e.preventDefault();
        go(false);
      }}
    >
      <textarea
        value={body}
        maxLength={2000}
        onChange={(e) => setBody(e.target.value)}
        placeholder={ph}
      />
      {img && (
        <div className="tk-att">
          <img src={img} alt="" />
          <button
            type="button"
            className="ib"
            onClick={() => setImg("")}
            aria-label={R.cs.imgDel}
          >
            <Icon n="close" s={14} />
          </button>
        </div>
      )}
      {err && (
        <small className="hint" style={{ color: "var(--bad)" }}>
          {err}
        </small>
      )}
      <div className="tk-cb">
        <input
          ref={file}
          type="file"
          accept="image/jpeg,image/png"
          hidden
          onChange={async (e) => {
            const f0 = e.target.files?.[0];
            if (f0)
              try {
                setImg(await shrinkImage(f0));
              } catch {
                setErr("JPG / PNG");
              }
            e.target.value = "";
          }}
        />
        <button
          type="button"
          className="b s o"
          onClick={() => file.current?.click()}
        >
          <Icon n="plus" s={16} />
          {R.gs.attach}
        </button>
        <span style={{ flex: 1 }} />
        {extra && (
          <button
            type="button"
            className="b s o"
            disabled={busy || body.trim().length < 2}
            onClick={() => go(true)}
          >
            {extra}
          </button>
        )}
        <button className="b s" disabled={busy || body.trim().length < 2}>
          <Icon n="send" s={16} />
          {R.send}
        </button>
      </div>
    </form>
  );
}

// Component TicketModal: hộp xử lý một phiếu
function TicketModal({
  id,
  onClose,
  onChanged,
}: {
  id: number;
  onClose: () => void;
  onChanged: () => void;
}) {
  const R = useR();
  const router = useRouter();
  const G = R.gs;
  const f = useFmt();
  const { me, fail } = useStaff();
  const [v, setV] = useState<TicketView | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [mode, setMode] = useState<"" | "forward" | "close">("");
  const [result, setResult] = useState("");
  const [rbody, setRbody] = useState("");
  const [fe, setFe] = useState<Record<string, string>>({});
  const load = useCallback(() => {
    staffCall<TicketView>(`/api/v1/ops/tickets/${id}`)
      .then(setV)
      .catch((e) => setErr(fail(e)));
  }, [id, fail]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm act: gọi một thao tác trên phiếu rồi báo thành công
  const act = async (path: string, body?: unknown, msg?: string) => {
    setBusy(true);
    setErr("");
    setFe({});
    try {
      const r = await staffCall<TicketView>(
        `/api/v1/ops/tickets/${id}/${path}`,
        { method: "POST", body },
      );
      setV(r);
      onChanged();
      if (msg) toast.ok(msg);
      setMode("");
      return true;
    } catch (x) {
      setFe(fieldErrors(x));
      setErr(fail(x));
      return false;
    } finally {
      setBusy(false);
    }
  };
  const t = v?.ticket;
  const mine = t?.assigned_id === me.staff.id;
  const open = t && t.status !== "RESOLVED";
  const ext =
    v?.transaction &&
    v.transaction.counterparty_bank &&
    !/daivi/i.test(v.transaction.counterparty_bank);
  return (
    <div className="mdl" role="dialog" aria-modal="true" onClick={onClose}>
      <div className="wide cu-m tk-modal" onClick={(e) => e.stopPropagation()}>
        <h3>
          {t ? `${t.code} · ${t.subject}` : "…"}
          <button className="ib" onClick={onClose} aria-label={R.close}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        {!v || !t ? (
          err ? (
            <Alert>{err}</Alert>
          ) : (
            <span
              className="dv-sk"
              style={{ width: "100%", height: 300, borderRadius: 12 }}
            />
          )
        ) : (
          <>
            <div className="cu-head">
              <div>
                <b>{t.customer_name}</b>
                <div>
                  <span className={"tag " + stTone(t.status)}>
                    {R.tk.st[t.status]}
                  </span>
                  <small>
                    {R.tk.cat[t.category]} · {R.tk.due(f.dt(t.due_at))}
                    {t.legal_due_at && (
                      <> · {R.tk.legalMax(f.date(t.legal_due_at))}</>
                    )}
                  </small>
                </div>
              </div>
              {open && !t.assigned_id && (
                <button
                  className="b s"
                  disabled={busy}
                  onClick={() => act("take")}
                >
                  <Icon n="user" s={16} />
                  {G.take}
                </button>
              )}
              {open && t.assigned_id && !mine && (
                <span className="tag">{G.takenBy(t.assigned_to ?? "")}</span>
              )}
              {open && mine && !mode && (
                <div className="cu-acts">
                  {t.category === "INQUIRY" &&
                    ext &&
                    t.status !== "FORWARDED" && (
                      <button
                        className="b s o"
                        onClick={() => setMode("forward")}
                      >
                        <Icon n="send" s={16} />
                        {G.forward}
                      </button>
                    )}
                  {v.account_no && (
                    <a
                      className="b s o"
                      href={`/staff/adjustments?ticket=${t.id}&acc=${v.account_no}`}
                      onClick={(e) => {
                        e.preventDefault();
                        router.push(
                          `/staff/adjustments?ticket=${t.id}&acc=${v.account_no}`,
                        );
                      }}
                    >
                      <Icon n="calc" s={16} />
                      {G.adjust}
                    </a>
                  )}
                  <button className="b s o" onClick={() => setMode("close")}>
                    <Icon n="check" s={16} />
                    {G.closeT}
                  </button>
                </div>
              )}
            </div>
            {v.transaction && <TxCard tx={v.transaction} />}
            <Thread msgs={v.messages} side="STAFF" />
            {t.result && (
              <p className="dw-note">
                <Icon n="check" s={13} /> {R.tk.res[t.result]}
                {t.rating && (
                  <>
                    {" "}
                    · {G.rated(t.rating)}
                    {t.rating_note && <> “{t.rating_note}”</>}
                  </>
                )}
              </p>
            )}
            {mode === "forward" && (
              <div className="tk-box">
                <p>{G.forwardAsk}</p>
                <div
                  style={{
                    display: "grid",
                    gridTemplateColumns: "1fr 1fr",
                    gap: 10,
                  }}
                >
                  <button className="b o" onClick={() => setMode("")}>
                    {R.cancel}
                  </button>
                  <button
                    className="b"
                    disabled={busy}
                    onClick={() => act("forward", undefined, G.sent)}
                  >
                    {G.forward}
                  </button>
                </div>
              </div>
            )}
            {mode === "close" && (
              <form
                className="tk-box"
                onSubmit={(e) => {
                  e.preventDefault();
                  act("close", { result, body: rbody }, G.closed);
                }}
              >
                <div className="fl">
                  <span>{G.result}</span>
                  <div className="cs-docs">
                    {Object.entries(R.tk.res).map(([k, x]) => (
                      <label key={k} className={result === k ? "on" : ""}>
                        <input
                          type="radio"
                          name="res"
                          checked={result === k}
                          onChange={() => setResult(k)}
                        />
                        {x}
                      </label>
                    ))}
                  </div>
                  {fe.result && (
                    <small className="hint" style={{ color: "var(--bad)" }}>
                      {fe.result}
                    </small>
                  )}
                </div>
                <label className="fl">
                  <span>{G.resultBody}</span>
                  <textarea
                    value={rbody}
                    onChange={(e) => setRbody(e.target.value)}
                    placeholder={G.resultPh}
                  />
                  {fe.body && (
                    <small className="hint" style={{ color: "var(--bad)" }}>
                      {fe.body}
                    </small>
                  )}
                </label>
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
                    onClick={() => setMode("")}
                  >
                    {R.cancel}
                  </button>
                  <button className="b" disabled={busy}>
                    {G.closeT}
                  </button>
                </div>
              </form>
            )}
            {open && mine && !mode && (
              <Composer
                ph={G.replyPh}
                busy={busy}
                extra={G.askMore}
                onSend={(body, image, more) =>
                  act("reply", { body, image, ask_more: more }, G.sent)
                }
              />
            )}
            {err && !mode && <Alert>{err}</Alert>}
          </>
        )}
      </div>
    </div>
  );
}
