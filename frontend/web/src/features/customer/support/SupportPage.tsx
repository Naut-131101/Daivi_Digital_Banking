"use client";
// U-31: Hỗ trợ, khiếu nại (/support). Khách gửi tra soát giao dịch hoặc khiếu nại, theo dõi phiếu, trả lời GDV, đánh giá khi phiếu đóng.
// Mở thẳng một phiếu: /support?id=...
import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type FormEvent,
} from "react";
import { useCustomer } from "@/shared/auth/customer";
import { useR } from "@/shared/i18n/req";
import Icon from "@/shared/ui/Icon";
import {
  Alert,
  PageBar,
  PageBox,
  srvPg,
  useErr,
  useFmt,
} from "@/shared/ui/kit";
import { fieldErrors, Modal } from "@/shared/ui/settings-kit";
import CustomerShell from "@/features/customer/layout/CustomerShell";
import {
  Composer,
  stTone,
  Thread,
  TxCard,
  type Ticket,
  type TicketView,
  type Tx,
} from "@/features/staff/complaints/OpsTickets";
import { shrinkImage } from "@/features/staff/products/CounterServices";
import { toast } from "@/shared/toast";
import "@/shared/ui/settings.css";
import "./support.css";

// Component SupportPage: trang hỗ trợ (bọc trong khung trang khách)
export default function SupportPage() {
  return (
    <CustomerShell>
      <Inner />
    </CustomerShell>
  );
}

// Component Inner: danh sách phiếu hỗ trợ và nút tạo phiếu
function Inner() {
  const R = useR();
  const C = R.cs;
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const [tab, setTab] = useState("");
  const [page, setPage] = useState(1);
  const [d, setD] = useState<{ items: Ticket[]; total: number } | null>(null);
  const [open, setOpen] = useState<number | null>(null);
  const [create, setCreate] = useState(false);
  const [err, setErr] = useState("");
  const load = useCallback(() => {
    call<{ items: Ticket[]; total: number }>(
      `/api/v1/customer/tickets?status=${tab}&page=${page}&size=10`,
    )
      .then(setD)
      .catch((e) => setErr(errText(e)));
  }, [call, errText, tab, page]);
  useEffect(() => {
    load();
  }, [load]);
  // ?ref=<mã giao dịch>: mở sẵn form tra soát cho giao dịch đó (từ trang Lịch sử giao dịch)
  const [preRef, setPreRef] = useState("");
  useEffect(() => {
    const p = new URLSearchParams(location.search);
    const id = p.get("id");
    if (id) setOpen(Number(id));
    if (p.get("ref")) {
      setPreRef(p.get("ref")!);
      setCreate(true);
    }
  }, []);
  // Hàm show: mở / đóng một phiếu và ghi id lên thanh địa chỉ
  const show = (id: number | null) => {
    setOpen(id);
    history.replaceState(null, "", location.pathname + (id ? "?id=" + id : ""));
  };

  return (
    <div className="pg sp">
      <div className="hd">
        <div>
          <h1>{C.title}</h1>
          <p className="st-sub">{C.sub}</p>
        </div>
        {!open && (
          <button className="b s" onClick={() => setCreate(true)}>
            <Icon n="plus" s={18} />
            {C.create}
          </button>
        )}
      </div>
      {err && <Alert>{err}</Alert>}
      {open ? (
        <Detail
          id={open}
          onBack={() => {
            show(null);
            load();
          }}
        />
      ) : (
        <div className="pnl">
          <div className="flt">
            {Object.entries(C.tabs).map(([k, v]) => (
              <button
                key={k}
                className={tab === k ? "on" : ""}
                onClick={() => {
                  setTab(k);
                  setPage(1);
                }}
              >
                {v}
              </button>
            ))}
          </div>
          <PageBox
            multi={(d?.total ?? 0) > 10}
            resetKey={tab}
            className="sp-list"
          >
            {!d ? (
              [0, 1].map((i) => (
                <span
                  key={i}
                  className="dv-sk"
                  style={{ height: 72, borderRadius: 14 }}
                />
              ))
            ) : d.items.length === 0 ? (
              <div className="empty">
                <Icon n="chat" s={30} />
                <b>{C.none}</b>
              </div>
            ) : (
              d.items.map((t) => (
                <button key={t.id} className="sp-i" onClick={() => show(t.id)}>
                  <i className="sp-ic">
                    <Icon
                      n={t.category === "INQUIRY" ? "search" : "chat"}
                      s={20}
                    />
                  </i>
                  <div className="sp-t">
                    <b>
                      {t.subject}
                      {t.unread && <i className="tk-dot" title={R.tk.unread} />}
                    </b>
                    <small>
                      {t.code} · {R.tk.cat[t.category]} · {f.dt(t.updated_at)}
                    </small>
                  </div>
                  <span className={"tag " + stTone(t.status)}>
                    {R.tk.st[t.status]}
                  </span>
                </button>
              ))
            )}
          </PageBox>
          {d && <PageBar pg={srvPg(page, setPage, d.total, d.items.length)} />}
        </div>
      )}
      {create && (
        <CreateModal
          preRef={preRef}
          onClose={() => setCreate(false)}
          onDone={(id, code) => {
            setCreate(false);
            toast.ok(C.sent(code));
            load();
            show(id);
          }}
        />
      )}
    </div>
  );
}

// Component CreateModal: hộp tạo phiếu tra soát / khiếu nại
function CreateModal({
  preRef,
  onClose,
  onDone,
}: {
  preRef?: string;
  onClose: () => void;
  onDone: (id: number, code: string) => void;
}) {
  const R = useR();
  const C = R.cs;
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const [cat, setCat] = useState("INQUIRY");
  const [subject, setSubject] = useState("");
  const [ref, setRef] = useState(preRef ?? "");
  const [body, setBody] = useState("");
  const [img, setImg] = useState("");
  const [txs, setTxs] = useState<Tx[] | null>(null);
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const file = useRef<HTMLInputElement>(null);
  useEffect(() => {
    call<{ items: Tx[] }>("/api/v1/customer/tickets/recent-transactions")
      .then((r) => setTxs(r.items))
      .catch(() => setTxs([]));
  }, [call]);
  // Hàm send: gửi phiếu mới lên backend
  const send = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    setFe({});
    try {
      const r = await call<{ id: number; code: string }>(
        "/api/v1/customer/tickets",
        {
          method: "POST",
          body: {
            category: cat,
            subject,
            transaction_ref: cat === "INQUIRY" ? ref : "",
            body,
            image: img,
          },
        },
      );
      onDone(r.id, r.code);
    } catch (x) {
      setFe(fieldErrors(x));
      setErr(errText(x));
    } finally {
      setBusy(false);
    }
  };
  // Hàm bad: hiện câu lỗi dưới ô có lỗi
  const bad = (k: string) =>
    fe[k] && (
      <small className="hint" style={{ color: "var(--bad)" }}>
        {fe[k]}
      </small>
    );
  return (
    <Modal title={C.newTitle} onClose={onClose}>
      <form onSubmit={send} className="sp-form">
        <div className="fl">
          <span>{C.cat}</span>
          <div className="sp-cats">
            {Object.entries(R.tk.cat).map(([k, v]) => (
              <button
                type="button"
                key={k}
                className={cat === k ? "on" : ""}
                onClick={() => setCat(k)}
              >
                {v}
              </button>
            ))}
          </div>
          {bad("category")}
        </div>
        {cat === "INQUIRY" && (
          <div className="fl">
            <span>{C.pickTx}</span>
            <div className={"sp-txs" + (fe.transaction_ref ? " err" : "")}>
              {!txs ? (
                <span
                  className="dv-sk"
                  style={{ height: 56, borderRadius: 10 }}
                />
              ) : txs.length === 0 ? (
                <small>{C.noTx}</small>
              ) : (
                txs.map((t) => (
                  <label key={t.ref} className={ref === t.ref ? "on" : ""}>
                    <input
                      type="radio"
                      name="tx"
                      checked={ref === t.ref}
                      onChange={() => {
                        setRef(t.ref);
                        if (!subject)
                          setSubject(
                            t.direction === "DEBIT"
                              ? `${t.counterparty_name ?? ""} · ${f.money(t.amount)}`.slice(
                                  0,
                                  120,
                                )
                              : subject,
                          );
                      }}
                    />
                    <div>
                      <b className={t.direction === "DEBIT" ? "" : "up"}>
                        {t.direction === "DEBIT" ? "−" : "+"}
                        {f.money(t.amount)}
                      </b>
                      <small>
                        {t.counterparty_name ?? t.description}
                        {t.counterparty_bank && <> · {t.counterparty_bank}</>}
                      </small>
                    </div>
                    <small>{f.dt(t.created_at)}</small>
                  </label>
                ))
              )}
            </div>
            {bad("transaction_ref")}
          </div>
        )}
        <label className="fl">
          <span>{C.subject}</span>
          <div className={"inp" + (fe.subject ? " err" : "")}>
            <input
              value={subject}
              maxLength={120}
              onChange={(e) => setSubject(e.target.value)}
              placeholder={C.subjectPh}
            />
          </div>
          {bad("subject")}
        </label>
        <label className="fl">
          <span>{C.body}</span>
          <textarea
            value={body}
            maxLength={2000}
            onChange={(e) => setBody(e.target.value)}
            placeholder={C.bodyPh}
          />
          <small className="hint" style={{ textAlign: "right" }}>
            {C.count(body.length)}
          </small>
          {bad("body")}
        </label>
        <div className="fl">
          <span>{C.img}</span>
          <input
            ref={file}
            type="file"
            accept="image/jpeg,image/png"
            hidden
            onChange={async (e) => {
              const x = e.target.files?.[0];
              if (x)
                try {
                  setImg(await shrinkImage(x));
                } catch {
                  setFe({ ...fe, image: "JPG / PNG" });
                }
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
                aria-label={C.imgDel}
              >
                <Icon n="close" s={14} />
              </button>
            </div>
          ) : (
            <button
              type="button"
              className="b s o"
              style={{ justifySelf: "start" }}
              onClick={() => file.current?.click()}
            >
              <Icon n="plus" s={16} />
              {C.imgPick}
            </button>
          )}
          {bad("image")}
        </div>
        {err && !Object.keys(fe).length && <Alert>{err}</Alert>}
        <div className="st-btns">
          <button type="button" className="b o" onClick={onClose}>
            {R.cancel}
          </button>
          <button className="b" disabled={busy}>
            {C.submit}
          </button>
        </div>
      </form>
    </Modal>
  );
}

// Component Detail: xem chi tiết một phiếu và trao đổi với GDV
function Detail({ id, onBack }: { id: number; onBack: () => void }) {
  const R = useR();
  const C = R.cs;
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const [v, setV] = useState<TicketView | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [stars, setStars] = useState(0);
  const [note, setNote] = useState("");
  const load = useCallback(() => {
    call<TicketView>(`/api/v1/customer/tickets/${id}`)
      .then(setV)
      .catch((e) => setErr(errText(e)));
  }, [call, errText, id]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm reply: gửi tin trả lời (có thể kèm ảnh)
  const reply = async (body: string, image: string) => {
    setBusy(true);
    setErr("");
    try {
      setV(
        await call<TicketView>(`/api/v1/customer/tickets/${id}/reply`, {
          method: "POST",
          body: { body, image },
        }),
      );
      return true;
    } catch (x) {
      setErr(errText(x));
      return false;
    } finally {
      setBusy(false);
    }
  };
  // Hàm rate: gửi đánh giá khi phiếu đã xong
  const rate = async () => {
    setBusy(true);
    try {
      setV(
        await call<TicketView>(`/api/v1/customer/tickets/${id}/rating`, {
          method: "POST",
          body: { rating: stars, note },
        }),
      );
      toast.ok(C.thanks);
    } catch (x) {
      setErr(errText(x));
    } finally {
      setBusy(false);
    }
  };
  const t = v?.ticket;
  return (
    <div className="pnl sp-d">
      <button className="lnk sp-back" onClick={onBack}>
        <Icon n="chev" s={16} />
        {R.back}
      </button>
      {!v || !t ? (
        err ? (
          <Alert>{err}</Alert>
        ) : (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 320, borderRadius: 12 }}
          />
        )
      ) : (
        <>
          <div className="sp-dh">
            <div>
              <h2>{t.subject}</h2>
              <small>
                {t.code} · {R.tk.cat[t.category]} · {R.tk.due(f.dt(t.due_at))}
              </small>
            </div>
            <span className={"tag " + stTone(t.status)}>
              {R.tk.st[t.status]}
            </span>
          </div>
          {v.transaction && <TxCard tx={v.transaction} />}
          {t.status === "WAITING_CUSTOMER" && (
            <Alert kind="w">{C.waitMore}</Alert>
          )}
          <Thread msgs={v.messages} side="CUSTOMER" />
          {t.status !== "RESOLVED" ? (
            <Composer ph={C.replyPh} busy={busy} onSend={reply} />
          ) : (
            <>
              {t.result && (
                <p className="dw-note">
                  <Icon n="check" s={13} /> {R.tk.res[t.result]}
                </p>
              )}
              {t.rating ? (
                <p className="sp-stars on">
                  {[1, 2, 3, 4, 5].map((i) => (
                    <span key={i} className={i <= t.rating! ? "y" : ""}>
                      ★
                    </span>
                  ))}
                  {t.rating_note && <small>“{t.rating_note}”</small>}
                </p>
              ) : (
                <div className="tk-box">
                  <b>{C.rate}</b>
                  <div className="sp-stars">
                    {[1, 2, 3, 4, 5].map((i) => (
                      <button
                        key={i}
                        type="button"
                        className={i <= stars ? "y" : ""}
                        onClick={() => setStars(i)}
                        aria-label={String(i)}
                      >
                        ★
                      </button>
                    ))}
                  </div>
                  <label className="fl">
                    <span>{C.rateNote}</span>
                    <textarea
                      value={note}
                      maxLength={300}
                      onChange={(e) => setNote(e.target.value)}
                    />
                  </label>
                  <button
                    className="b"
                    disabled={busy || !stars}
                    onClick={rate}
                  >
                    {C.rateSend}
                  </button>
                </div>
              )}
              <p className="dw-note">{C.closedNote}</p>
            </>
          )}
          {err && <Alert>{err}</Alert>}
        </>
      )}
    </div>
  );
}
