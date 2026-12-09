"use client";
// Quầy sản phẩm của GDV (đợt 3). Tìm khách → chọn tài khoản → 5 nghiệp vụ:
// GD-13 tiết kiệm (mở / tất toán ngay, PIN) và vay có tài sản bảo đảm (KSV duyệt), GD-14 thẻ (ghi nợ / cấp lại ngay, tín dụng chờ KSV, bàn giao),
// GD-15 đóng tài khoản (KSV duyệt), lập lệnh chuyển tiền quốc tế (KS-13, KSV duyệt). Mọi nghiệp vụ đòi đối chiếu CCCD gốc.
import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type FormEvent,
  type ReactNode,
} from "react";
import { staffCall } from "@/shared/auth/staff";
import { useP } from "@/shared/i18n/prod";
import Icon from "@/shared/ui/Icon";
import {
  Alert,
  Check,
  PageBar,
  PageBox,
  dmy,
  srvPg,
  usePage,
  useFmt,
} from "@/shared/ui/kit";
import { PinField, fieldErrors } from "@/shared/ui/settings-kit";
import { shrinkImage } from "./CounterServices";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { toast } from "@/shared/toast";

// Các kiểu dữ liệu của quầy sản phẩm (giống dữ liệu backend trả về)
type Cust = {
  id: string;
  cif: string;
  full_name: string;
  id_number: string;
  phone: string;
  status: string;
};
type Acc = {
  id: string;
  account_no: string;
  type: string;
  balance: number;
  status: string;
  closed_at: string | null;
};
type Sav = {
  id: number;
  code: string;
  account_no: string;
  principal: number;
  term_months: number;
  rate: number;
  instruction: string;
  channel: string;
  status: string;
  opened_at: string;
  maturity_date: string;
};
type Sched = {
  period: number;
  due_date: string;
  principal: number;
  interest: number;
};
type Loan = {
  id: number;
  code: string;
  account_no: string;
  product: string;
  principal: number;
  outstanding: number;
  rate: number;
  term_months: number;
  status: string;
  next_due: Sched | null;
};
type Card = {
  id: string;
  account_no: string;
  last4: string;
  product: string;
  tier: string;
  physical: boolean;
  status: string;
  expiry: string;
  daily_limit: number;
  credit_limit: number | null;
};
export type CReq = {
  id: number;
  code: string;
  kind: string;
  customer: string;
  cif: string;
  account_no: string;
  payload: Record<string, unknown>;
  status: string;
  requested_by: string;
  requested_by_id: string;
  decided_by: string | null;
  decision_note: string | null;
  result: Record<string, unknown> | null;
  delivered_at: string | null;
  delivered_by: string | null;
  created_at: string;
  decided_at: string | null;
  doc_image?: string;
  doc_image2?: string;
};
type Fx = { currency: string; sell: number };
type Products = {
  customer: Cust;
  accounts: Acc[];
  close_blockers: Record<string, Record<string, number>>;
  savings: Sav[];
  loans: Loan[];
  cards: Card[];
  requests: CReq[];
  deposit_rates: { term_months: number; rate: number }[];
  fx: Fx[];
  prices: Record<string, number>;
};

const TABS = ["sav", "loan", "card", "acc", "close", "intl", "reqs"] as const;
// Kiểu Tab: tên các nghiệp vụ
type Tab = (typeof TABS)[number];
// Hàm digits: lấy số trong chuỗi
const digits = (s: string) => Number(s.replace(/\D/g, "")) || 0;

// Component OpsCounter: trang quầy sản phẩm của GDV
export default function OpsCounter() {
  const C = useP().ct;
  return (
    <StaffShell need={["counter.product"]} title={C.title} sub={C.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: tìm khách, chọn tài khoản và nghiệp vụ
function Body() {
  const X = useP();
  const C = X.ct;
  const f = useFmt();
  const { fail } = useStaff();
  const [q, setQ] = useState("");
  const [found, setFound] = useState<Cust[] | null>(null);
  const [cid, setCid] = useState("");
  const [d, setD] = useState<Products | null>(null);
  const [acc, setAcc] = useState("");
  const [tab, setTab] = useState<Tab>("sav");
  const [err, setErr] = useState("");
  const [tick, setTick] = useState(0);

  useEffect(() => {
    const id = new URLSearchParams(location.search).get("id");
    if (id) setCid(id);
  }, []);
  const load = useCallback(() => {
    if (!cid) return;
    staffCall<Products>(`/api/v1/ops/customers/${cid}/products`)
      .then((r) => {
        setD(r);
        setAcc((a) =>
          r.accounts.some((x) => x.account_no === a && x.status === "ACTIVE")
            ? a
            : (r.accounts.find((x) => x.status === "ACTIVE")?.account_no ?? ""),
        );
      })
      .catch((e) => setErr(fail(e)));
  }, [cid, fail]);
  useEffect(() => {
    load();
  }, [load, tick]);
  // Hàm search: tìm khách theo CIF / CCCD / SĐT
  const search = async (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    if (q.trim().length < 2) return;
    try {
      setFound(
        (
          await staffCall<{ items: Cust[] }>(
            `/api/v1/ops/customers?q=${encodeURIComponent(q.trim())}`,
          )
        ).items,
      );
    } catch (x) {
      setErr(fail(x));
    }
  };
  // Hàm done: xong nghiệp vụ thì báo và tải lại
  const done = (msg: string) => {
    toast.ok(msg);
    setTick((t) => t + 1);
  };

  if (!cid || !d)
    return (
      <div className="pnl">
        <form onSubmit={search} className="tbar">
          <label className="inp">
            <Icon n="search" s={18} />
            <input
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={C.findPh}
              autoFocus
            />
          </label>
          <button className="b" style={{ width: "auto" }}>
            {C.find}
          </button>
        </form>
        {err && <Alert>{err}</Alert>}
        {cid && !d && !err ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 120, borderRadius: 12 }}
          />
        ) : found === null ? (
          <div className="empty">{C.pickFirst}</div>
        ) : found.length === 0 ? (
          <div className="empty">{C.none}</div>
        ) : (
          <div className="scroll">
            <table className="tbl ro">
              <tbody>
                {found.map((c) => (
                  <tr
                    key={c.id}
                    style={{ cursor: "pointer" }}
                    onClick={() => {
                      setCid(c.id);
                      history.replaceState(null, "", "?id=" + c.id);
                    }}
                  >
                    <td>
                      <b>{c.full_name}</b>
                      <small>CIF {c.cif}</small>
                    </td>
                    <td>{c.id_number}</td>
                    <td>{c.phone}</td>
                    <td style={{ textAlign: "right" }}>
                      <button className="b s" style={{ width: "auto" }}>
                        {X.confirm}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    );

  const a = d.accounts.find((x) => x.account_no === acc);
  return (
    <>
      {err && (
        <div style={{ marginBottom: 14 }}>
          <Alert>{err}</Alert>
        </div>
      )}
      <div className="pnl ct-head">
        <div>
          <b>{d.customer.full_name}</b>
          <small>
            CIF {d.customer.cif} · {d.customer.id_number} · {d.customer.phone}
          </small>
        </div>
        <label className="fl">
          <span>{C.acc}</span>
          <select
            className="inp"
            value={acc}
            onChange={(e) => setAcc(e.target.value)}
          >
            {d.accounts.map((x) => (
              <option
                key={x.account_no}
                value={x.account_no}
                disabled={x.status !== "ACTIVE"}
              >
                {x.account_no} ·{" "}
                {x.status === "ACTIVE" ? f.money(x.balance) : X.st.CANCELLED}
              </option>
            ))}
          </select>
        </label>
        <button
          className="b o s"
          style={{ width: "auto" }}
          onClick={() => {
            setCid("");
            setD(null);
            setFound(null);
            history.replaceState(null, "", location.pathname);
          }}
        >
          {C.change}
        </button>
      </div>
      <div className="flt" style={{ margin: "14px 0" }}>
        {TABS.map((t) => (
          <button
            key={t}
            className={tab === t ? "on" : ""}
            onClick={() => setTab(t)}
          >
            {C.tabs[t]}
          </button>
        ))}
      </div>
      {!a && tab !== "reqs" ? (
        <div className="pnl">
          <div className="empty">{X.st.CANCELLED}</div>
        </div>
      ) : tab === "sav" ? (
        <SavingsTab d={d} a={a!} onDone={done} />
      ) : tab === "loan" ? (
        <LoanTab d={d} a={a!} onDone={done} />
      ) : tab === "card" ? (
        <CardTab d={d} a={a!} onDone={done} />
      ) : tab === "acc" ? (
        <AccTab d={d} onDone={done} />
      ) : tab === "close" ? (
        <CloseTab d={d} a={a!} onDone={done} />
      ) : tab === "intl" ? (
        <IntlTab d={d} a={a!} onDone={done} />
      ) : (
        <ReqsTab cid={cid} tick={tick} onDone={done} />
      )}
    </>
  );
}

// ---------- phần dùng chung ----------

// Hook useForm: trạng thái dùng chung của các form (đối chiếu giấy tờ, PIN, lỗi)
function useForm() {
  const { fail } = useStaff();
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // Hàm run: chạy việc gọi API, bắt lỗi và lỗi theo ô
  const run = async (fn: () => Promise<void>) => {
    setBusy(true);
    setErr("");
    setFe({});
    try {
      await fn();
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
  return { fe, err, busy, run, bad, setErr };
}

// Component Money: ô nhập số tiền
function Money({
  label,
  value,
  onChange,
  error,
  suffix = "₫",
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  error?: ReactNode;
  suffix?: string;
}) {
  const f = useFmt();
  const n = digits(value);
  return (
    <label className="fl">
      <span>{label}</span>
      <div className={"inp" + (error ? " err" : "")}>
        <Icon n="coins" s={18} />
        <input
          inputMode="numeric"
          value={n ? f.num(n) : ""}
          placeholder="0"
          onChange={(e) => onChange(e.target.value)}
        />
        <span className="adj-cur">{suffix}</span>
      </div>
      {error}
    </label>
  );
}

// Component DocPick: chọn ảnh giấy tờ
function DocPick({
  label,
  img,
  setImg,
  error,
}: {
  label: string;
  img: string;
  setImg: (s: string) => void;
  error?: ReactNode;
}) {
  const X = useP();
  const ref = useRef<HTMLInputElement>(null);
  return (
    <div className="fl">
      <span>{label}</span>
      <input
        ref={ref}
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
          onClick={() => ref.current?.click()}
        >
          <Icon n="plus" s={16} />
          {X.pick}
        </button>
      )}
      {error}
    </div>
  );
}

// Component Foot: phần cuối form (ô đã đối chiếu giấy tờ, PIN, nút gửi)
function Foot({
  checked,
  setChecked,
  pin,
  setPin,
  busy,
  err,
  fe,
  label,
  needPin,
}: {
  checked: boolean;
  setChecked: (b: boolean) => void;
  pin?: string;
  setPin?: (s: string) => void;
  busy: boolean;
  err: string;
  fe: Record<string, string>;
  label: string;
  needPin?: boolean;
}) {
  const X = useP();
  return (
    <>
      <Check checked={checked} onChange={setChecked}>
        {X.idChecked}
      </Check>
      {needPin && setPin && (
        <PinField
          label={X.pin6}
          len={6}
          value={pin ?? ""}
          onChange={setPin}
          autoFocus={false}
        />
      )}
      {err && (!Object.keys(fe).length || fe.id_checked) && (
        <Alert>{err}</Alert>
      )}
      <button
        className="b"
        disabled={busy || !checked || (needPin && (pin ?? "").length < 6)}
      >
        {label}
      </button>
    </>
  );
}

// ---------- GD-13: tiết kiệm ----------

// Component SavingsTab: mở sổ tiết kiệm
function SavingsTab({
  d,
  a,
  onDone,
}: {
  d: Products;
  a: Acc;
  onDone: (m: string) => void;
}) {
  const X = useP();
  const C = X.ct;
  const f = useFmt();
  const F = useForm();
  const [amount, setAmount] = useState("");
  const [term, setTerm] = useState(6);
  const [instr, setInstr] = useState("ROLL_PRINCIPAL");
  const [checked, setChecked] = useState(false);
  const [pin, setPin] = useState("");
  const [settle, setSettle] = useState<Sav | null>(null);
  const rate = d.deposit_rates.find((r) => r.term_months === term)?.rate ?? 0;
  // Hàm send: gửi yêu cầu mở sổ
  const send = (e: FormEvent) => {
    e.preventDefault();
    F.run(async () => {
      const r = await staffCall<{ code: string }>(
        `/api/v1/ops/customers/${d.customer.id}/savings`,
        {
          method: "POST",
          body: {
            account_no: a.account_no,
            amount: digits(amount),
            term_months: term,
            instruction: instr,
            id_checked: checked,
            pin,
          },
        },
      );
      setAmount("");
      setPin("");
      setChecked(false);
      onDone(C.opened(r.code));
    });
  };
  const pg = usePage(d.savings, 10, d.customer.id);
  return (
    <div className="g2">
      <form
        className="pnl cu-form"
        onSubmit={send}
        style={{ alignSelf: "start" }}
      >
        <h3>{C.savNew}</h3>
        <Money
          label={C.amount}
          value={amount}
          onChange={setAmount}
          error={F.bad("amount")}
        />
        <div className="sx-2">
          <label className="fl">
            <span>{C.term}</span>
            <select
              className="inp"
              value={term}
              onChange={(e) => setTerm(Number(e.target.value))}
            >
              {d.deposit_rates.map((r) => (
                <option key={r.term_months} value={r.term_months}>
                  {C.months(r.term_months)} · {f.num(r.rate, 2)}%
                </option>
              ))}
            </select>
            {F.bad("term_months")}
          </label>
          <div className="fl">
            <span>{C.rate}</span>
            <div className="adj-who">
              <b>{f.num(rate, 2)}%/năm</b>
              <small>
                {C.bal}: {f.money(a.balance)}
              </small>
            </div>
          </div>
        </div>
        <label className="fl">
          <span>{C.instr}</span>
          <select
            className="inp"
            value={instr}
            onChange={(e) => setInstr(e.target.value)}
          >
            {Object.entries(X.instr).map(([k, v]) => (
              <option key={k} value={k}>
                {v}
              </option>
            ))}
          </select>
        </label>
        <Foot
          checked={checked}
          setChecked={setChecked}
          pin={pin}
          setPin={setPin}
          needPin
          busy={F.busy}
          err={F.err}
          fe={F.fe}
          label={C.savNew}
        />
      </form>
      <div className="pnl" style={{ alignSelf: "start" }}>
        <h3>{C.savList}</h3>
        {d.savings.length === 0 ? (
          <div className="empty">{C.noSav}</div>
        ) : (
          <>
            <PageBox multi={pg.pages > 1}>
              <div className="scroll">
                <table className="tbl ro">
                  <thead>
                    <tr>
                      {C.savCols.map((c, i) => (
                        <th key={i}>{c}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {(pg.rows ?? []).map((s) => (
                      <tr key={s.id}>
                        <td>
                          <b>{s.code}</b>
                          <small>{s.account_no}</small>
                        </td>
                        <td>{f.money(s.principal)}</td>
                        <td>
                          {C.months(s.term_months)}
                          <small>{f.num(s.rate, 2)}%</small>
                        </td>
                        <td>{dmy(s.maturity_date)}</td>
                        <td>{C.channel[s.channel]}</td>
                        <td>
                          <span
                            className={
                              "tag " +
                              (s.status === "ACTIVE"
                                ? "ok"
                                : s.status === "PLEDGED"
                                  ? "warn"
                                  : "")
                            }
                          >
                            {C.savSt[s.status]}
                          </span>
                        </td>
                        <td>
                          {s.status === "ACTIVE" && (
                            <button
                              className="b s o"
                              style={{ width: "auto" }}
                              onClick={() => setSettle(s)}
                            >
                              {C.settle}
                            </button>
                          )}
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
      {settle && (
        <SettleModal
          cid={d.customer.id}
          s={settle}
          onClose={() => setSettle(null)}
          onDone={(m) => {
            setSettle(null);
            onDone(m);
          }}
        />
      )}
    </div>
  );
}

// Component SettleModal: tất toán sổ tiết kiệm
function SettleModal({
  cid,
  s,
  onClose,
  onDone,
}: {
  cid: string;
  s: Sav;
  onClose: () => void;
  onDone: (m: string) => void;
}) {
  const X = useP();
  const C = X.ct;
  const f = useFmt();
  const F = useForm();
  const [p, setP] = useState<{
    principal: number;
    interest: number;
    total: number;
    mature: boolean;
  } | null>(null);
  const [checked, setChecked] = useState(false);
  const [pin, setPin] = useState("");
  const url = `/api/v1/ops/customers/${cid}/savings/${s.code}/settle`;
  useEffect(() => {
    staffCall<typeof p>(url, { method: "POST", body: { preview: true } })
      .then(setP)
      .catch(() => {});
  }, [url]);
  // Hàm go: gửi yêu cầu tất toán
  const go = (e: FormEvent) => {
    e.preventDefault();
    F.run(async () => {
      await staffCall(url, {
        method: "POST",
        body: { id_checked: checked, pin },
      });
      onDone(C.settled(s.code));
    });
  };
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <form className="cu-form" onSubmit={go} style={{ textAlign: "left" }}>
        <h3 style={{ display: "flex", justifyContent: "space-between" }}>
          {C.settleTitle(s.code)}
          <button
            type="button"
            className="ib"
            onClick={onClose}
            aria-label={X.close}
          >
            <Icon n="close" s={18} />
          </button>
        </h3>
        {!p ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 90, borderRadius: 12 }}
          />
        ) : (
          <>
            <p className="dw-note" style={{ margin: 0 }}>
              {p.mature ? C.mature : C.early}
            </p>
            <div className="ct-sum">
              <span>{C.principal}</span>
              <b>{f.money(p.principal)}</b>
              <span>{C.interest}</span>
              <b>{f.money(p.interest)}</b>
              <span>{C.total}</span>
              <b className="adj-up">{f.money(p.total)}</b>
            </div>
          </>
        )}
        <Foot
          checked={checked}
          setChecked={setChecked}
          pin={pin}
          setPin={setPin}
          needPin
          busy={F.busy}
          err={F.err}
          fe={F.fe}
          label={C.settle}
        />
      </form>
    </div>
  );
}

// ---------- GD-13: vay ----------

// Component LoanTab: lập hồ sơ vay
function LoanTab({
  d,
  a,
  onDone,
}: {
  d: Products;
  a: Acc;
  onDone: (m: string) => void;
}) {
  const X = useP();
  const C = X.ct;
  const f = useFmt();
  const F = useForm();
  const [product, setProduct] = useState("LOAN_THE_CHAP");
  const [amount, setAmount] = useState("");
  const [term, setTerm] = useState("60");
  const [purpose, setPurpose] = useState("");
  const [income, setIncome] = useState("");
  const [colType, setColType] = useState("NHA_DAT");
  const [desc, setDesc] = useState("");
  const [docNo, setDocNo] = useState("");
  const [value, setValue] = useState("");
  const [sav, setSav] = useState("");
  const [img, setImg] = useState("");
  const [checked, setChecked] = useState(false);
  const [method, setMethod] = useState("EQUAL"); // chốt 28/11: gốc đều hoặc gốc tăng dần 10 / 15 / 20% mỗi năm
  const [pin, setPin] = useState("");
  const rate = d.prices[product] ?? 0;
  const activeSav = d.savings.filter((s) => s.status === "ACTIVE");
  const savPick = activeSav.find((s) => s.code === sav);
  const amt = digits(amount),
    t = Number(term) || 0;
  // tỷ lệ cho vay tối đa (chốt 28/11): nhà đất 70%, ô tô 90% giá trị định giá; cầm cố sổ 100% tiền gốc
  const ltv =
    product === "LOAN_THE_CHAP" ? (colType === "O_TO" ? 90 : 70) : 100;
  const maxAmt =
    product === "LOAN_THE_CHAP"
      ? Math.floor((digits(value) * ltv) / 100)
      : (savPick?.principal ?? 0);
  // Xem trước ở backend: lãi ưu đãi, lãi dự kiến sau ưu đãi, kỳ trả đầu, tỷ lệ trả nợ / thu nhập (gồm khoản vay đang có)
  type Pv = {
    rate: number;
    fixed_months: number;
    after_rate: number;
    first: number;
    existing: number;
    dti_pct: number;
    cic_group: number;
    schedule: {
      period: number;
      due_date: string;
      principal: number;
      interest: number;
    }[];
  };
  const [pv, setPv] = useState<Pv | null>(null);
  const [pvErr, setPvErr] = useState("");
  useEffect(() => {
    setPv(null);
    setPvErr("");
    if (!amt || !t || !digits(income)) return;
    const id = setTimeout(() => {
      staffCall<Pv>(`/api/v1/ops/customers/${d.customer.id}/loans`, {
        method: "POST",
        body: {
          account_no: a.account_no,
          product,
          amount: amt,
          term_months: t,
          purpose: purpose || "Xem truoc",
          monthly_income: digits(income),
          method,
          collateral: {
            type: product === "LOAN_THE_CHAP" ? colType : "SO_TIET_KIEM",
            description: desc || "Xem truoc lich tra no",
            doc_no: docNo || "XEMTRUOC",
            value: digits(value),
            savings_code: sav,
          },
          id_checked: true,
          preview: true,
        },
      })
        .then(setPv)
        .catch((e) => setPvErr((e as { message?: string }).message ?? ""));
    }, 500);
    return () => clearTimeout(id);
  }, [
    amt,
    t,
    income,
    method,
    product,
    colType,
    value,
    sav,
    d.customer.id,
    a.account_no,
  ]); // eslint-disable-line react-hooks/exhaustive-deps
  const first = pv?.first ?? 0;
  // Hàm send: gửi hồ sơ vay
  const send = (e: FormEvent) => {
    e.preventDefault();
    F.run(async () => {
      const r = await staffCall<{ code: string }>(
        `/api/v1/ops/customers/${d.customer.id}/loans`,
        {
          method: "POST",
          body: {
            account_no: a.account_no,
            product,
            amount: amt,
            term_months: t,
            purpose,
            monthly_income: digits(income),
            collateral: {
              type: product === "LOAN_THE_CHAP" ? colType : "SO_TIET_KIEM",
              description: desc,
              doc_no: docNo,
              value: digits(value),
              savings_code: sav,
            },
            doc_image: img,
            id_checked: checked,
            method,
            pin,
          },
        },
      );
      setAmount("");
      setPurpose("");
      setDesc("");
      setDocNo("");
      setValue("");
      setImg("");
      setChecked(false);
      setPin("");
      onDone(C.sent(r.code));
    });
  };
  return (
    <div className="g2">
      <form
        className="pnl cu-form"
        onSubmit={send}
        style={{ alignSelf: "start" }}
      >
        <h3>{C.loanNew}</h3>
        <div className="cs-docs adj-dir">
          {["LOAN_THE_CHAP", "LOAN_CAM_CO_STK"].map((k) => (
            <label key={k} className={product === k ? "on" : ""}>
              <input
                type="radio"
                checked={product === k}
                onChange={() => {
                  setProduct(k);
                  setTerm(k === "LOAN_THE_CHAP" ? "60" : "3");
                }}
              />
              {X.product[k]}
            </label>
          ))}
        </div>
        <p className="dw-note" style={{ margin: 0 }}>
          {C.loanRate(f.num(rate, 2))}
        </p>
        {product === "LOAN_THE_CHAP" ? (
          <>
            <div className="sx-2">
              <label className="fl">
                <span>{C.colType}</span>
                <select
                  className="inp"
                  value={colType}
                  onChange={(e) => setColType(e.target.value)}
                >
                  <option value="NHA_DAT">{X.colType.NHA_DAT}</option>
                  <option value="O_TO">{X.colType.O_TO}</option>
                </select>
              </label>
              <Money
                label={C.colValue}
                value={value}
                onChange={setValue}
                error={F.bad("collateral.value")}
              />
            </div>
            <label className="fl">
              <span>{C.colDesc}</span>
              <input
                className={
                  "inp" + (F.fe["collateral.description"] ? " err" : "")
                }
                maxLength={300}
                value={desc}
                placeholder={C.colDescPh}
                onChange={(e) => setDesc(e.target.value)}
              />
              {F.bad("collateral.description")}
            </label>
            <div className="sx-2">
              <label className="fl">
                <span>{C.colDoc}</span>
                <input
                  className={"inp" + (F.fe["collateral.doc_no"] ? " err" : "")}
                  maxLength={40}
                  value={docNo}
                  onChange={(e) => setDocNo(e.target.value)}
                />
                {F.bad("collateral.doc_no")}
              </label>
            </div>
          </>
        ) : (
          <label className="fl">
            <span>{C.savCode}</span>
            <select
              className={
                "inp" + (F.fe["collateral.savings_code"] ? " err" : "")
              }
              value={sav}
              onChange={(e) => setSav(e.target.value)}
            >
              <option value="">—</option>
              {activeSav.map((s) => (
                <option key={s.code} value={s.code}>
                  {s.code} · {f.money(s.principal)} · {dmy(s.maturity_date)}
                </option>
              ))}
            </select>
            {F.bad("collateral.savings_code")}
          </label>
        )}
        {maxAmt > 0 && (
          <p className="dw-note" style={{ margin: 0 }}>
            {C.ltv(ltv, f.money(maxAmt))}
          </p>
        )}
        <div className="sx-2">
          <Money
            label={C.income}
            value={income}
            onChange={setIncome}
            error={F.bad("monthly_income")}
          />
          <label className="fl">
            <span>{C.methodL}</span>
            <select
              className="inp"
              value={method}
              onChange={(e) => setMethod(e.target.value)}
            >
              {["EQUAL", "STEP10", "STEP15", "STEP20"].map((m) => (
                <option key={m} value={m}>
                  {C.method[m]}
                </option>
              ))}
            </select>
          </label>
        </div>
        <div className="sx-2">
          <Money
            label={C.amount}
            value={amount}
            onChange={setAmount}
            error={F.bad("amount")}
          />
          <label className="fl">
            <span>{C.term}</span>
            <div className={"inp" + (F.fe.term_months ? " err" : "")}>
              <Icon n="clock" s={18} />
              <input
                inputMode="numeric"
                value={term}
                onChange={(e) => setTerm(e.target.value.replace(/\D/g, ""))}
              />
              <span className="adj-cur">{C.months(0).replace("0 ", "")}</span>
            </div>
            {F.bad("term_months")}
          </label>
        </div>
        {first > 0 && pv && (
          <>
            <div className="adj-who">
              <span>{C.firstPay}</span>
              <b>{f.money(first)}</b>
            </div>
            {/* chốt 28/11: thế chấp ưu đãi cố định rồi thả nổi = lãi tham chiếu + biên độ; kiểm tra tổng trả nợ ≤ 60% thu nhập */}
            <p className="dw-note" style={{ margin: 0 }}>
              {pv.fixed_months
                ? C.floatNote(
                    pv.fixed_months,
                    f.num(pv.rate, 2),
                    f.num(pv.after_rate, 2),
                  )
                : C.fixedNote(f.num(pv.rate, 2))}
            </p>
            <p
              className="dw-note"
              style={{
                margin: 0,
                color: pv.dti_pct > 60 ? "var(--bad)" : undefined,
              }}
            >
              {C.dti(f.num(pv.dti_pct, 1), f.money(pv.existing))}
            </p>
            {pv.cic_group === 2 && <Alert kind="w">{C.cicYellow}</Alert>}
            <div className="scroll">
              <table className="tbl ro">
                <thead>
                  <tr>
                    {C.schedCols.map((c, i) => (
                      <th key={i} className={i > 1 ? "num" : ""}>
                        {c}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {pv.schedule
                    .filter(
                      (x, i) =>
                        i < 3 ||
                        (pv.fixed_months > 0 &&
                          x.period === pv.fixed_months + 1) ||
                        i === pv.schedule.length - 1,
                    )
                    .map((x) => (
                      <tr key={x.period}>
                        <td>{x.period}</td>
                        <td>{dmy(x.due_date)}</td>
                        <td className="num">{f.money(x.principal)}</td>
                        <td className="num">{f.money(x.interest)}</td>
                        <td className="num">
                          <b>{f.money(x.principal + x.interest)}</b>
                        </td>
                      </tr>
                    ))}
                </tbody>
              </table>
            </div>
          </>
        )}
        {pvErr && (
          <p className="dw-note" style={{ margin: 0, color: "var(--bad)" }}>
            {pvErr}
          </p>
        )}
        <label className="fl">
          <span>{C.purpose}</span>
          <input
            className={"inp" + (F.fe.purpose ? " err" : "")}
            maxLength={200}
            value={purpose}
            onChange={(e) => setPurpose(e.target.value)}
          />
          {F.bad("purpose")}
        </label>
        <DocPick
          label={X.doc}
          img={img}
          setImg={setImg}
          error={F.bad("doc_image")}
        />
        <Foot
          checked={checked}
          setChecked={setChecked}
          pin={pin}
          setPin={setPin}
          needPin
          busy={F.busy}
          err={F.err}
          fe={F.fe}
          label={X.send}
        />
      </form>
      <div className="pnl" style={{ alignSelf: "start" }}>
        <h3>{C.loanList}</h3>
        {d.loans.length === 0 ? (
          <div className="empty">{C.noLoan}</div>
        ) : (
          <div className="scroll">
            <table className="tbl ro">
              <thead>
                <tr>
                  {C.loanCols.map((c, i) => (
                    <th key={i}>{c}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {d.loans.map((l) => (
                  <tr key={l.id}>
                    <td>
                      <b>{l.code}</b>
                      <small>{l.account_no}</small>
                    </td>
                    <td>{X.product[l.product]}</td>
                    <td>
                      {f.money(l.outstanding)}
                      <small>{f.money(l.principal)}</small>
                    </td>
                    <td>
                      {f.num(l.rate, 2)}%
                      <small>{C.months(l.term_months)}</small>
                    </td>
                    <td>
                      {l.next_due ? (
                        <>
                          {dmy(l.next_due.due_date)}
                          <small>
                            {f.money(
                              l.next_due.principal + l.next_due.interest,
                            )}
                          </small>
                        </>
                      ) : (
                        "—"
                      )}
                    </td>
                    <td>
                      <span
                        className={"tag " + (l.status === "ACTIVE" ? "ok" : "")}
                      >
                        {C.loanSt[l.status]}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}

// ---------- GD-14: thẻ ----------

// Màu nền các mẫu thẻ
const DESIGNS: Record<string, string> = {
  k1: "linear-gradient(135deg,#1f66c8,#0B2A6B)",
  k2: "linear-gradient(135deg,#222a45,#05070f)",
  k3: "linear-gradient(135deg,#eef1f6,#aab5c8)",
  k4: "linear-gradient(135deg,#2FA4B8,#1450A8)",
};

// Component CardTab: phát hành / cấp lại thẻ
function CardTab({
  d,
  a,
  onDone,
}: {
  d: Products;
  a: Acc;
  onDone: (m: string) => void;
}) {
  const X = useP();
  const C = X.ct;
  const f = useFmt();
  const F = useForm();
  const [action, setAction] = useState("ISSUE");
  const [product, setProduct] = useState("DEBIT");
  const [tier, setTier] = useState("NAPAS");
  const [design, setDesign] = useState("k1");
  const [old, setOld] = useState("");
  const [reason, setReason] = useState("LOST");
  const [limit, setLimit] = useState("");
  const [income, setIncome] = useState("");
  const [img, setImg] = useState("");
  const [checked, setChecked] = useState(false);
  const [pin, setPin] = useState("");
  const credit = action === "ISSUE" && product === "CREDIT";
  const fee =
    action === "REISSUE"
      ? reason === "EXPIRED"
        ? 0
        : d.prices.FEE_CARD_REISSUE
      : product === "DEBIT"
        ? d.prices.FEE_CARD_DEBIT
        : 0;
  const reCards = d.cards.filter(
    (c) =>
      c.account_no === a.account_no &&
      !["REPLACED", "CANCELLED"].includes(c.status),
  );
  // Hàm send: gửi yêu cầu thẻ
  const send = (e: FormEvent) => {
    e.preventDefault();
    F.run(async () => {
      const r = await staffCall<{
        code: string;
        status: string;
        result?: { last4: string };
      }>(`/api/v1/ops/customers/${d.customer.id}/cards`, {
        method: "POST",
        body: {
          account_no: a.account_no,
          action,
          product,
          tier,
          design,
          old_card_id: old,
          reason,
          credit_limit: digits(limit),
          monthly_income: digits(income),
          doc_image: img,
          id_checked: checked,
          pin,
        },
      });
      setPin("");
      setChecked(false);
      setImg("");
      onDone(
        r.status === "PENDING"
          ? C.sent(r.code)
          : C.issued(r.result?.last4 ?? ""),
      );
    });
  };
  return (
    <div className="g2">
      <form
        className="pnl cu-form"
        onSubmit={send}
        style={{ alignSelf: "start" }}
      >
        <h3>{action === "ISSUE" ? C.cardNew : C.cardRe}</h3>
        <div className="cs-docs adj-dir">
          {["ISSUE", "REISSUE"].map((k) => (
            <label key={k} className={action === k ? "on" : ""}>
              <input
                type="radio"
                checked={action === k}
                onChange={() => setAction(k)}
              />
              {k === "ISSUE" ? C.cardNew : C.cardRe}
            </label>
          ))}
        </div>
        {action === "ISSUE" ? (
          <>
            <div className="sx-2">
              <label className="fl">
                <span>{C.cardProduct}</span>
                <select
                  className="inp"
                  value={product}
                  onChange={(e) => {
                    setProduct(e.target.value);
                    setTier(e.target.value === "CREDIT" ? "GOLD" : "NAPAS");
                  }}
                >
                  <option value="DEBIT">{X.product.DEBIT}</option>
                  <option value="CREDIT">{X.product.CREDIT}</option>
                </select>
              </label>
              <label className="fl">
                <span>{C.tierL}</span>
                <select
                  className="inp"
                  value={tier}
                  onChange={(e) => setTier(e.target.value)}
                >
                  {/* chốt 28/11 (giống ACB): ghi nợ Napas chip / Visa Debit / Visa Platinum Debit; tín dụng Gold / Platinum / Signature */}
                  {(product === "CREDIT"
                    ? ["GOLD", "PLATINUM", "SIGNATURE"]
                    : ["NAPAS", "VISA_DEBIT", "VISA_PLATINUM"]
                  ).map((k) => (
                    <option key={k} value={k}>
                      {X.tier[k] ?? k}
                    </option>
                  ))}
                </select>
                {F.bad("tier")}
              </label>
            </div>
            <div className="fl">
              <span>{C.design}</span>
              <div className="ct-designs">
                {Object.entries(DESIGNS).map(([k, g]) => (
                  <button
                    type="button"
                    key={k}
                    className={design === k ? "on" : ""}
                    style={{ background: g }}
                    onClick={() => setDesign(k)}
                    aria-label={k}
                  />
                ))}
              </div>
            </div>
            {credit && (
              <div className="sx-2">
                <Money
                  label={C.income}
                  value={income}
                  onChange={setIncome}
                  error={F.bad("monthly_income")}
                />
                <Money
                  label={C.limit}
                  value={limit}
                  onChange={setLimit}
                  error={F.bad("credit_limit")}
                />
              </div>
            )}
            <p className="dw-note" style={{ margin: 0 }}>
              {credit ? C.creditNote : C.debitNote}
            </p>
            {credit && (
              <p className="dw-note" style={{ margin: 0 }}>
                {C.tierRule[tier]}
              </p>
            )}
            {credit && (
              <DocPick
                label={X.doc}
                img={img}
                setImg={setImg}
                error={F.bad("doc_image")}
              />
            )}
          </>
        ) : (
          <>
            <label className="fl">
              <span>{C.oldCard}</span>
              <select
                className={"inp" + (F.fe.old_card_id ? " err" : "")}
                value={old}
                onChange={(e) => setOld(e.target.value)}
              >
                <option value="">—</option>
                {reCards.map((c) => (
                  <option key={c.id} value={c.id}>
                    *{c.last4} · {X.product[c.product]}{" "}
                    {X.tier[c.tier] ?? c.tier} ·{" "}
                    {X.cardSt[c.status] ?? c.status}
                  </option>
                ))}
              </select>
              {F.bad("old_card_id")}
            </label>
            <label className="fl">
              <span>{C.reason}</span>
              <select
                className="inp"
                value={reason}
                onChange={(e) => setReason(e.target.value)}
              >
                {Object.entries(X.reissue).map(([k, v]) => (
                  <option key={k} value={k}>
                    {v}
                  </option>
                ))}
              </select>
            </label>
          </>
        )}
        {!credit && (
          <div className="adj-who">
            <span>{C.fee}</span>
            <b>{fee ? f.money(fee) : C.free}</b>
          </div>
        )}
        <Foot
          checked={checked}
          setChecked={setChecked}
          pin={pin}
          setPin={setPin}
          needPin
          busy={F.busy}
          err={F.err}
          fe={F.fe}
          label={credit ? X.send : X.confirm}
        />
      </form>
      <div className="pnl" style={{ alignSelf: "start" }}>
        <h3>{C.cards}</h3>
        <div className="scroll">
          <table className="tbl ro">
            <thead>
              <tr>
                {C.cardCols.map((c, i) => (
                  <th key={i}>{c}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {d.cards.map((c) => (
                <tr key={c.id}>
                  <td>
                    <b>*{c.last4}</b>
                    <small>
                      {c.account_no}
                      {c.physical ? "" : " · online"}
                    </small>
                  </td>
                  <td>
                    {X.product[c.product]}
                    <small>{X.tier[c.tier] ?? c.tier}</small>
                  </td>
                  <td>{f.money(c.credit_limit ?? c.daily_limit)}</td>
                  <td>{c.expiry}</td>
                  <td>
                    <span
                      className={
                        "tag " +
                        (c.status === "ACTIVE"
                          ? "ok"
                          : c.status === "INACTIVE"
                            ? "warn"
                            : "")
                      }
                    >
                      {X.cardSt[c.status] ?? c.status}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <Deliverables d={d} onDone={onDone} />
      </div>
    </div>
  );
}

// Component Deliverables: thẻ chờ giao cho khách
function Deliverables({
  d,
  onDone,
}: {
  d: Products;
  onDone: (m: string) => void;
}) {
  const X = useP();
  const C = X.ct;
  const { fail } = useStaff();
  const [checked, setChecked] = useState<Record<number, boolean>>({});
  const [err, setErr] = useState("");
  const list = d.requests.filter(
    (r) => r.kind === "CARD" && r.status === "APPROVED" && !r.delivered_at,
  );
  if (!list.length) return null;
  // Hàm go: xác nhận đã giao thẻ
  const go = async (r: CReq) => {
    setErr("");
    try {
      await staffCall(`/api/v1/ops/counter-requests/${r.id}/deliver`, {
        method: "POST",
        body: { id_checked: !!checked[r.id] },
      });
      onDone(C.delivered);
    } catch (x) {
      setErr(fail(x));
    }
  };
  return (
    <div style={{ marginTop: 16 }}>
      <h4 className="cu-h4">{C.toDeliver}</h4>
      {list.map((r) => (
        <div key={r.id} className="ct-deliver">
          <div>
            <b>*{String(r.result?.last4 ?? "")}</b>
            <small>
              {r.code} · {X.product[String(r.payload.product)]}
            </small>
          </div>
          <Check
            checked={!!checked[r.id]}
            onChange={(v) => setChecked({ ...checked, [r.id]: v })}
          >
            {X.idChecked}
          </Check>
          <button
            className="b s"
            style={{ width: "auto" }}
            disabled={!checked[r.id]}
            onClick={() => go(r)}
          >
            {C.deliver}
          </button>
        </div>
      ))}
      {err && <Alert>{err}</Alert>}
    </div>
  );
}

// ---------- GD-15: đóng tài khoản ----------

// Component CloseTab: đóng tài khoản
function CloseTab({
  d,
  a,
  onDone,
}: {
  d: Products;
  a: Acc;
  onDone: (m: string) => void;
}) {
  const X = useP();
  const C = X.ct;
  const f = useFmt();
  const F = useForm();
  const [payout, setPayout] = useState("CASH");
  const [to, setTo] = useState("");
  const [reason, setReason] = useState("");
  const [img, setImg] = useState("");
  const [checked, setChecked] = useState(false);
  const blk = d.close_blockers[a.account_no] ?? {};
  const blocked = Object.keys(blk).length > 0;
  const last = d.accounts.filter((x) => x.status === "ACTIVE").length === 1;
  // GD-15 (chốt 28/11): hỏi backend phí đóng tài khoản (20.000 ₫, miễn nếu mở online) để hiện số tiền thực nhận
  const [pv, setPv] = useState<{
    fee: number;
    fee_free_online: boolean;
    payout_amount: number;
  } | null>(null);
  useEffect(() => {
    setPv(null);
    if (!blocked)
      staffCall<typeof pv>(`/api/v1/ops/customers/${d.customer.id}/close`, {
        method: "POST",
        body: { account_no: a.account_no, preview: true },
      })
        .then(setPv)
        .catch(() => {});
  }, [d.customer.id, a.account_no, blocked]);
  // Hàm send: gửi yêu cầu đóng tài khoản
  const send = (e: FormEvent) => {
    e.preventDefault();
    F.run(async () => {
      const r = await staffCall<{ code: string }>(
        `/api/v1/ops/customers/${d.customer.id}/close`,
        {
          method: "POST",
          body: {
            account_no: a.account_no,
            payout,
            to_account_no: to,
            reason,
            doc_image: img,
            id_checked: checked,
          },
        },
      );
      setChecked(false);
      setImg("");
      setReason("");
      onDone(C.sent(r.code));
    });
  };
  return (
    <form className="pnl cu-form" onSubmit={send} style={{ maxWidth: 640 }}>
      <h3>
        {C.closeTitle} · {a.account_no}
      </h3>
      {blocked ? (
        <Alert kind="w">
          {C.closeBlocked}{" "}
          {Object.entries(blk)
            .map(([k, n]) => `${n} ${X.blk[k]}`)
            .join(", ")}
        </Alert>
      ) : (
        <Alert kind="s">{C.closeOk}</Alert>
      )}
      <div className="adj-who">
        <span>{C.bal}</span>
        <b>{f.money(a.balance)}</b>
      </div>
      {pv && (
        <>
          <div className="adj-who">
            <span>{C.closeFee}</span>
            <b>
              {pv.fee
                ? f.money(pv.fee)
                : pv.fee_free_online
                  ? C.closeFreeOnline
                  : C.free}
            </b>
          </div>
          <div className="adj-who">
            <span>{C.closePay}</span>
            <b>{f.money(pv.payout_amount)}</b>
          </div>
        </>
      )}
      {!blocked && (
        <>
          {a.balance > 0 && (
            <>
              <div className="fl">
                <span>{C.payoutL}</span>
                <div className="cs-docs adj-dir">
                  {["CASH", "TRANSFER"].map((k) => (
                    <label key={k} className={payout === k ? "on" : ""}>
                      <input
                        type="radio"
                        checked={payout === k}
                        onChange={() => setPayout(k)}
                      />
                      {X.payout[k]}
                    </label>
                  ))}
                </div>
                {F.bad("payout")}
              </div>
              {payout === "TRANSFER" && (
                <label className="fl">
                  <span>{C.toAcc}</span>
                  <input
                    className={"inp" + (F.fe.to_account_no ? " err" : "")}
                    inputMode="numeric"
                    maxLength={20}
                    value={to}
                    onChange={(e) => setTo(e.target.value.replace(/\D/g, ""))}
                  />
                  {F.bad("to_account_no")}
                </label>
              )}
            </>
          )}
          <label className="fl">
            <span>{C.closeReason}</span>
            <textarea
              maxLength={300}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
            />
            {F.bad("reason")}
          </label>
          <DocPick
            label={C.closeDoc}
            img={img}
            setImg={setImg}
            error={F.bad("doc_image")}
          />
          {last && (
            <p className="dw-note" style={{ margin: 0, color: "var(--bad)" }}>
              <Icon n="alert" s={13} /> {C.closeWarn}
            </p>
          )}
          <Foot
            checked={checked}
            setChecked={setChecked}
            busy={F.busy}
            err={F.err}
            fe={F.fe}
            label={X.send}
          />
        </>
      )}
    </form>
  );
}

// ---------- GD-13 (chốt 28/11): mở thêm tài khoản thanh toán tại quầy ----------

// Component AccTab: số ngẫu nhiên hoặc khách tự chọn 4–6 số cuối; hệ thống báo phí số đẹp, gửi KSV duyệt (KS-06)
function AccTab({ d, onDone }: { d: Products; onDone: (m: string) => void }) {
  const X = useP();
  const C = X.ct;
  const f = useFmt();
  const F = useForm();
  const [choice, setChoice] = useState("RANDOM");
  const [last, setLast] = useState("");
  const [pv, setPv] = useState<{
    account_no: string;
    fee: number;
    fee_reason: string;
    accounts: number;
  } | null>(null);
  const [pvErr, setPvErr] = useState("");
  const [checked, setChecked] = useState(false);
  const [pin, setPin] = useState("");
  const url = `/api/v1/ops/customers/${d.customer.id}/accounts`;
  // kiểm tra số còn trống và phí mỗi khi đổi lựa chọn
  useEffect(() => {
    setPv(null);
    setPvErr("");
    if (choice === "PICK" && last.length < 4) return;
    const t = setTimeout(
      () =>
        staffCall<typeof pv>(url, {
          method: "POST",
          body: { choice, last, preview: true },
        })
          .then(setPv)
          .catch((e) => {
            const det = (e as { details?: { suggestions?: string[] } }).details;
            setPvErr(
              (e as { message?: string }).message +
                (det?.suggestions?.length
                  ? " · " + C.suggest + det.suggestions.join(", ")
                  : ""),
            );
          }),
      400,
    );
    return () => clearTimeout(t);
  }, [choice, last, url]); // eslint-disable-line react-hooks/exhaustive-deps
  // Hàm send: gửi yêu cầu chờ KSV duyệt
  const send = (e: FormEvent) => {
    e.preventDefault();
    F.run(async () => {
      const r = await staffCall<{ code: string }>(url, {
        method: "POST",
        body: { choice, last, id_checked: checked, pin },
      });
      setChecked(false);
      setPin("");
      setLast("");
      onDone(C.sent(r.code));
    });
  };
  return (
    <form className="pnl cu-form" onSubmit={send} style={{ maxWidth: 640 }}>
      <h3>{C.accTitle}</h3>
      <p className="dw-note" style={{ margin: 0 }}>
        {C.accNote}
      </p>
      <div className="cs-docs adj-dir">
        {["RANDOM", "PICK"].map((k) => (
          <label key={k} className={choice === k ? "on" : ""}>
            <input
              type="radio"
              checked={choice === k}
              onChange={() => setChoice(k)}
            />
            {C.accChoice[k]}
          </label>
        ))}
      </div>
      {choice === "PICK" && (
        <label className="fl">
          <span>{C.accLast}</span>
          <input
            className="inp"
            inputMode="numeric"
            maxLength={6}
            value={last}
            onChange={(e) => setLast(e.target.value.replace(/\D/g, ""))}
            placeholder="888888"
          />
        </label>
      )}
      {pv && (
        <>
          <div className="adj-who">
            <span>{C.accNo}</span>
            <b>{pv.account_no}</b>
          </div>
          <div className="adj-who">
            <span>{C.fee}</span>
            <b>{pv.fee ? f.money(pv.fee) : C.free}</b>
          </div>
          <p className="dw-note" style={{ margin: 0 }}>
            {C.accCount(pv.accounts)}
          </p>
        </>
      )}
      {pvErr && <Alert>{pvErr}</Alert>}
      <Foot
        checked={checked}
        setChecked={setChecked}
        pin={pin}
        setPin={setPin}
        needPin
        busy={F.busy}
        err={F.err}
        fe={F.fe}
        label={X.send}
      />
    </form>
  );
}

// ---------- KS-13: chuyển tiền quốc tế (GDV lập) ----------

// Các nước được chuyển tiền tới
const COUNTRIES = [
  "US",
  "AU",
  "GB",
  "CA",
  "JP",
  "KR",
  "SG",
  "DE",
  "FR",
  "CN",
  "TW",
  "NZ",
];

// Component IntlTab: lập lệnh chuyển tiền quốc tế
function IntlTab({
  d,
  a,
  onDone,
}: {
  d: Products;
  a: Acc;
  onDone: (m: string) => void;
}) {
  const X = useP();
  const C = X.ct;
  const f = useFmt();
  const F = useForm();
  const [cur, setCur] = useState(d.fx[0]?.currency ?? "USD");
  const [amt, setAmt] = useState("");
  const [q, setQ] = useState<{
    rate: number;
    vnd: number;
    fee: number;
    total: number;
  } | null>(null);
  const [v, setV] = useState({
    purpose: "STUDY",
    beneficiary_name: "",
    beneficiary_address: "",
    beneficiary_account: "",
    beneficiary_bank: "",
    swift: "",
    country: "US",
    message: "",
    doc_no: "",
  });
  const [img, setImg] = useState("");
  // KS-13 (chốt 28/11): SHA (mỗi bên chịu phí bên mình) hoặc OUR (thêm 25 USD); số tiền trên chứng từ; giấy tờ quan hệ khi trợ cấp thân nhân
  const [charge, setCharge] = useState("SHA");
  const [docAmt, setDocAmt] = useState("");
  const [rel, setRel] = useState("");
  const yearly = v.purpose === "TRAVEL" || v.purpose === "FAMILY"; // hạn mức theo năm theo nước nhận, còn lại theo chứng từ
  const [checked, setChecked] = useState(false);
  const amount = Number(amt.replace(",", ".")) || 0;
  useEffect(() => {
    setQ(null);
    if (amount < 10) return;
    const t = setTimeout(
      () =>
        staffCall<typeof q>(`/api/v1/ops/customers/${d.customer.id}/intl`, {
          method: "POST",
          body: {
            account_no: a.account_no,
            currency: cur,
            amount,
            purpose: v.purpose,
            charge,
            preview: true,
          },
        })
          .then(setQ)
          .catch(() => {}),
      350,
    );
    return () => clearTimeout(t);
  }, [amount, cur, v.purpose, charge, a.account_no, d.customer.id]);
  // Hàm set: tạo hàm cập nhật ô k khi gõ (một số ô tự viết hoa)
  const set = (k: keyof typeof v) => (e: { target: { value: string } }) =>
    setV({
      ...v,
      [k]:
        k === "swift" || k === "beneficiary_name" || k === "beneficiary_account"
          ? e.target.value.toUpperCase()
          : e.target.value,
    });
  // Hàm send: gửi lệnh chuyển tiền
  const send = (e: FormEvent) => {
    e.preventDefault();
    F.run(async () => {
      try {
        const r = await staffCall<{ code: string }>(
          `/api/v1/ops/customers/${d.customer.id}/intl`,
          {
            method: "POST",
            body: {
              account_no: a.account_no,
              currency: cur,
              amount,
              ...v,
              charge,
              doc_amount: Number(docAmt.replace(",", ".")) || 0,
              relation_image: rel,
              doc_image: img,
              id_checked: checked,
              confirmed_rate: q?.rate ?? 0,
            },
          },
        );
        setAmt("");
        setImg("");
        setRel("");
        setChecked(false);
        onDone(C.sent(r.code));
      } catch (x) {
        const det = (
          x as { details?: { rate: number; vnd: number; fee: number } }
        ).details;
        if (det?.rate) {
          setQ({
            rate: det.rate,
            vnd: det.vnd,
            fee: det.fee,
            total: det.vnd + det.fee,
          });
          F.setErr(C.rateChanged);
          return;
        }
        throw x;
      }
    });
  };
  // Hàm inp: tạo ô nhập chữ
  const inp = (k: keyof typeof v, label: string, max = 140) => (
    <label className="fl">
      <span>{label}</span>
      <input
        className={"inp" + (F.fe[k] ? " err" : "")}
        maxLength={max}
        value={v[k]}
        onChange={set(k)}
      />
      {F.bad(k)}
    </label>
  );
  return (
    <form className="pnl cu-form" onSubmit={send}>
      <h3>{C.intlTitle}</h3>
      <p className="dw-note" style={{ margin: 0 }}>
        {C.intlNote}
      </p>
      <div className="g2" style={{ gap: 16 }}>
        <div className="cu-form">
          <div className="sx-2">
            <label className="fl">
              <span>{C.cur}</span>
              <select
                className="inp"
                value={cur}
                onChange={(e) => setCur(e.target.value)}
              >
                {d.fx.map((x) => (
                  <option key={x.currency}>{x.currency}</option>
                ))}
              </select>
            </label>
            <label className="fl">
              <span>{C.fxAmount}</span>
              <div className={"inp" + (F.fe.amount ? " err" : "")}>
                <Icon n="globe" s={18} />
                <input
                  inputMode="decimal"
                  value={amt}
                  placeholder="0"
                  onChange={(e) =>
                    setAmt(e.target.value.replace(/[^\d.,]/g, ""))
                  }
                />
                <span className="adj-cur">{cur}</span>
              </div>
              {F.bad("amount")}
            </label>
          </div>
          <div className="ct-sum">
            <span>{C.fxRate}</span>
            <b>{q ? f.num(q.rate, 2) : "—"}</b>
            <span>{C.vnd}</span>
            <b>{q ? f.money(q.vnd) : "—"}</b>
            <span>{C.fees}</span>
            <b>{q ? f.money(q.fee) : "—"}</b>
            <span>{C.hold}</span>
            <b className={q && q.total > a.balance ? "adj-dn" : "adj-up"}>
              {q ? f.money(q.total) : "—"}
            </b>
            <span>{C.bal}</span>
            <b>{f.money(a.balance)}</b>
          </div>
          <label className="fl">
            <span>{C.purposeL}</span>
            <select
              className={"inp" + (F.fe.purpose ? " err" : "")}
              value={v.purpose}
              onChange={set("purpose")}
            >
              {Object.entries(X.purpose).map(([k, l]) => (
                <option key={k} value={k}>
                  {l}
                </option>
              ))}
            </select>
          </label>
          <div className="fl">
            <span>{C.chargeL}</span>
            <div className="cs-docs adj-dir">
              {["SHA", "OUR"].map((k) => (
                <label key={k} className={charge === k ? "on" : ""}>
                  <input
                    type="radio"
                    checked={charge === k}
                    onChange={() => setCharge(k)}
                  />
                  {C.charge[k]}
                </label>
              ))}
            </div>
          </div>
          <p className="dw-note" style={{ margin: 0 }}>
            {yearly ? C.limitYear : C.limitDoc}
          </p>
          {!yearly && (
            <div className="sx-2">
              {inp("doc_no", C.docNo, 40)}
              <label className="fl">
                <span>
                  {C.docAmt} ({cur})
                </span>
                <input
                  className={"inp" + (F.fe.doc_amount ? " err" : "")}
                  inputMode="decimal"
                  value={docAmt}
                  onChange={(e) =>
                    setDocAmt(e.target.value.replace(/[^\d.,]/g, ""))
                  }
                />
                {F.bad("doc_amount")}
              </label>
            </div>
          )}
          <DocPick
            label={C.intlDoc}
            img={img}
            setImg={setImg}
            error={F.bad("doc_image")}
          />
          {v.purpose === "FAMILY" && (
            <DocPick
              label={C.relDoc}
              img={rel}
              setImg={setRel}
              error={F.bad("relation_image")}
            />
          )}
        </div>
        <div className="cu-form">
          {inp("beneficiary_name", C.benName)}
          {inp("beneficiary_address", C.benAddr)}
          <div className="sx-2">
            {inp("beneficiary_account", C.benAcc, 34)}
            {inp("swift", C.swift, 11)}
          </div>
          <div className="sx-2">
            {inp("beneficiary_bank", C.benBank)}
            <label className="fl">
              <span>{C.country}</span>
              <select
                className={"inp" + (F.fe.country ? " err" : "")}
                value={v.country}
                onChange={set("country")}
              >
                {COUNTRIES.map((c) => (
                  <option key={c} value={c}>
                    {new Intl.DisplayNames(["vi"], { type: "region" }).of(c)} (
                    {c})
                  </option>
                ))}
              </select>
            </label>
          </div>
          {inp("message", C.msg)}
        </div>
      </div>
      <Foot
        checked={checked}
        setChecked={setChecked}
        busy={F.busy}
        err={F.err}
        fe={F.fe}
        label={X.send}
      />
    </form>
  );
}

// ---------- hồ sơ của khách ----------

// Hàm reqSummary: tóm tắt nội dung một yêu cầu
export function reqSummary(
  r: CReq,
  X: ReturnType<typeof useP>,
  f: ReturnType<typeof useFmt>,
) {
  const p = r.payload as Record<string, never>;
  switch (r.kind) {
    case "LOAN":
      return `${X.product[p.product]} · ${f.money(p.amount)} · ${X.ct.months(p.term_months)}`;
    case "CARD":
      return `${p.action === "REISSUE" ? X.ct.cardRe : X.ct.cardNew} · ${X.product[p.product]} ${p.tier}${p.credit_limit ? " · " + f.money(p.credit_limit) : ""}`;
    case "CLOSE":
      return `${X.payout[p.payout]} · ${f.money(p.balance_at_request)}`;
    case "INTL":
      return `${f.num(p.amount, 2)} ${p.currency} · ${p.beneficiary_name}`;
  }
  return "";
}

// Component ReqsTab: các yêu cầu của khách
function ReqsTab({
  cid,
  tick,
  onDone,
}: {
  cid: string;
  tick: number;
  onDone: (m: string) => void;
}) {
  const X = useP();
  const C = X.ct;
  const f = useFmt();
  const { fail } = useStaff();
  const [page, setPage] = useState(1);
  const [r, setR] = useState<{ items: CReq[]; total: number } | null>(null);
  const [err, setErr] = useState("");
  useEffect(() => {
    staffCall<{ items: CReq[]; total: number }>(
      `/api/v1/ops/counter-requests?mine=1&page=${page}&size=10`,
    )
      .then(setR)
      .catch((e) => setErr(fail(e)));
  }, [page, tick, cid, fail]);
  // Hàm withdraw: rút lại yêu cầu đang chờ
  const withdraw = async (x: CReq) => {
    try {
      await staffCall(`/api/v1/ops/counter-requests/${x.id}/cancel`, {
        method: "POST",
      });
      onDone(C.withdrawn);
    } catch (e) {
      setErr(fail(e));
    }
  };
  // Hàm tone: chọn màu theo trạng thái
  const tone = (s: string) =>
    s === "APPROVED"
      ? "ok"
      : s === "PENDING"
        ? "warn"
        : s === "REJECTED"
          ? "bad"
          : "";
  return (
    <div className="pnl">
      <h3>{C.mine}</h3>
      {err && <Alert>{err}</Alert>}
      {!r ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 160, borderRadius: 12 }}
        />
      ) : r.items.length === 0 ? (
        <div className="empty">{C.noReq}</div>
      ) : (
        <>
          <PageBox multi={r.total > 10}>
            <div className="scroll">
              <table className="tbl ro">
                <thead>
                  <tr>
                    {C.reqCols.map((c, i) => (
                      <th key={i}>{c}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {r.items.map((x) => (
                    <tr key={x.id}>
                      <td>
                        <b>{x.code}</b>
                        <small>{f.dt(x.created_at)}</small>
                      </td>
                      <td>
                        {X.kind[x.kind]}
                        <small>{x.customer}</small>
                      </td>
                      <td className="q-sum">
                        {reqSummary(x, X, f)}
                        {x.decision_note && <small>“{x.decision_note}”</small>}
                      </td>
                      <td>{x.requested_by}</td>
                      <td>
                        <span className={"tag " + tone(x.status)}>
                          {X.st[x.status]}
                        </span>
                      </td>
                      <td>
                        {x.status === "PENDING" && (
                          <button
                            className="b s o"
                            style={{ width: "auto" }}
                            onClick={() => withdraw(x)}
                          >
                            {C.withdraw}
                          </button>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </PageBox>
          <PageBar pg={srvPg(page, setPage, r.total, r.items.length)} />
        </>
      )}
    </div>
  );
}
