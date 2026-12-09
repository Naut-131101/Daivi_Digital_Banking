"use client";
// Tab "Chi tiêu và tiết kiệm" trên trang Tổng quan của khách gồm:
// A. tiền vào / ra 6 tháng, B. chi tiêu tháng này theo danh mục, C. mục tiêu tiết kiệm, D. máy tính lãi tiết kiệm.
import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  type FormEvent,
} from "react";
import { apiGet } from "@/shared/api/client";
import { useCustomer } from "@/shared/auth/customer";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import { Alert, Field, useErr, useFmt } from "@/shared/ui/kit";
import { Modal, fieldErrors } from "@/shared/ui/settings-kit";
import { toast } from "@/shared/toast";
import { useTT } from "@/shared/i18n/toast";
import "./spending.css";

// Kiểu Month: tiền vào / ra của một tháng
type Month = { month: string; in: number; out: number };
// Kiểu Cat: số tiền chi của một danh mục
type Cat = { key: string; amount: number };
// Kiểu Goal: một hũ tiết kiệm
type Goal = {
  id: number;
  name: string;
  target: number;
  saved: number;
  deadline: string;
};
// Kiểu Insights: dữ liệu backend trả về cho tab này
type Insights = {
  months: Month[];
  categories: Cat[];
  spent: number;
  goals: Goal[];
};
// Kiểu Rate: lãi suất của một kỳ hạn
type Rate = { term_months: number; rate: number };

const COLORS: Record<string, string> = {
  TRANSFER: "#1F4FB0",
  FOOD: "#E8833A",
  SHOPPING: "#8B5CF6",
  TRANSPORT: "#14A3A3",
  BILLS: "#D9A400",
  OTHER: "#94A0B4",
};

const vi = {
  flowTitle: "Tiền vào / tiền ra 6 tháng",
  in: "Tiền vào",
  out: "Tiền ra",
  saved: "Tháng này để dành được",
  overspent: "Tháng này chi nhiều hơn thu",
  catTitle: "Chi tiêu theo danh mục",
  catMonth: (m: string) => `Tháng ${m}`,
  noSpend: "Tháng này chưa có khoản chi nào.",
  cat: {
    TRANSFER: "Chuyển khoản",
    FOOD: "Ăn uống",
    SHOPPING: "Mua sắm",
    TRANSPORT: "Di chuyển",
    BILLS: "Hóa đơn",
    OTHER: "Khác",
  } as Record<string, string>,
  goalTitle: "Mục tiêu tiết kiệm",
  addGoal: "Thêm mục tiêu",
  noGoal:
    "Chưa có mục tiêu. Đặt mục tiêu (mua xe, du lịch…) để theo dõi số tiền cần để dành mỗi tháng.",
  left: (m: number) => (m <= 0 ? "đến hạn" : `còn ${m} tháng`),
  need: (n: string) => `cần để dành ${n}/tháng`,
  reached: "Đã đạt mục tiêu",
  addMoney: "Ghi thêm",
  del: "Xóa",
  goalName: "Tên mục tiêu",
  goalTarget: "Số tiền cần",
  goalDeadline: "Hạn hoàn thành",
  create: "Tạo mục tiêu",
  addTitle: (n: string) => `Ghi thêm vào "${n}"`,
  addHint:
    "Số tiền bạn vừa để dành cho mục tiêu này. Nhập số âm nếu đã rút ra.",
  amount: "Số tiền",
  delAsk: (n: string) =>
    `Xóa mục tiêu "${n}"? Không ảnh hưởng số dư tài khoản.`,
  cancel: "Hủy",
  save: "Lưu",
  max5: "Tối đa 5 mục tiêu",
  calcTitle: "Tính lãi gửi tiết kiệm",
  calcSub: "Theo lãi suất DAIVI đang niêm yết",
  deposit: "Số tiền gửi",
  term: "Kỳ hạn",
  termOpt: (m: number, r: string) => `${m} tháng · ${r}%/năm`,
  interest: "Tiền lãi nhận cuối kỳ",
  receive: (n: string) => `Nhận về ${n}`,
  calcNote: "Lãi đơn, trả cuối kỳ, năm tính 365 ngày.",
};
const en: typeof vi = {
  flowTitle: "Money in / out, last 6 months",
  in: "In",
  out: "Out",
  saved: "Saved this month",
  overspent: "Spent more than earned this month",
  catTitle: "Spending by category",
  catMonth: (m) => `Month ${m}`,
  noSpend: "No spending this month yet.",
  cat: {
    TRANSFER: "Transfers",
    FOOD: "Food & drink",
    SHOPPING: "Shopping",
    TRANSPORT: "Transport",
    BILLS: "Bills",
    OTHER: "Other",
  },
  goalTitle: "Savings goals",
  addGoal: "Add goal",
  noGoal:
    "No goals yet. Set a goal (a bike, a trip…) to see how much to save each month.",
  left: (m) => (m <= 0 ? "due" : `${m} months left`),
  need: (n) => `save ${n}/month`,
  reached: "Goal reached",
  addMoney: "Add",
  del: "Delete",
  goalName: "Goal name",
  goalTarget: "Target amount",
  goalDeadline: "Deadline",
  create: "Create goal",
  addTitle: (n) => `Add to "${n}"`,
  addHint:
    "Amount you just put aside for this goal. Use a negative number if you took money out.",
  amount: "Amount",
  delAsk: (n) => `Delete goal "${n}"? Your account balance is not affected.`,
  cancel: "Cancel",
  save: "Save",
  max5: "Up to 5 goals",
  calcTitle: "Savings interest calculator",
  calcSub: "Using DAIVI's current rates",
  deposit: "Deposit amount",
  term: "Term",
  termOpt: (m, r) => `${m} months · ${r}%/yr`,
  interest: "Interest at maturity",
  receive: (n) => `You receive ${n}`,
  calcNote: "Simple interest paid at maturity, 365-day year.",
};

// Hàm monthsLeft: còn bao nhiêu tháng nữa tới hạn của hũ
const monthsLeft = (deadline: string) => {
  const d = new Date(deadline),
    n = new Date();
  return (d.getFullYear() - n.getFullYear()) * 12 + d.getMonth() - n.getMonth();
};

// Component Spending: tab chi tiêu và tiết kiệm
export default function Spending({
  monthIn,
  monthOut,
}: {
  monthIn?: number;
  monthOut?: number;
}) {
  const { lang } = useT();
  const L = lang === "en" ? en : vi;
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const [d, setD] = useState<Insights | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => {
    call<Insights>("/api/v1/customer/insights")
      .then(setD)
      .catch((e) => setErr(errText(e)));
  }, [call, errText]);
  useEffect(() => {
    load();
  }, [load]);

  return (
    <div className="sp">
      <div className="sp-stats">
        <div className="pnl stat">
          <i style={{ background: "var(--okl)", color: "var(--ok)" }}>
            <Icon n="up" s={18} />
          </i>
          <div>
            <small>
              {lang === "en" ? "Money in this month" : "Tiền vào tháng này"}
            </small>
            <b>{monthIn != null ? f.money(monthIn) : "…"}</b>
          </div>
        </div>
        <div className="pnl stat">
          <i>
            <Icon n="send" s={18} />
          </i>
          <div>
            <small>
              {lang === "en" ? "Money out this month" : "Tiền ra tháng này"}
            </small>
            <b>{monthOut != null ? f.money(monthOut) : "…"}</b>
          </div>
        </div>
      </div>
      {err && <Alert>{err}</Alert>}
      {!d ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 260, borderRadius: 18 }}
        />
      ) : (
        <>
          <Flows L={L} months={d.months} />
          <Categories L={L} cats={d.categories} spent={d.spent} />
          <Goals L={L} goals={d.goals} reload={load} />
        </>
      )}
      <Calculator L={L} />
    </div>
  );
}

// Component Flows: biểu đồ cột tiền vào / ra 6 tháng
function Flows({ L, months }: { L: typeof vi; months: Month[] }) {
  const f = useFmt();
  const max = Math.max(1, ...months.map((m) => Math.max(m.in, m.out)));
  const cur = months[months.length - 1];
  const diff = cur ? cur.in - cur.out : 0;
  // Hàm short: viết gọn số tiền (tỷ, triệu)
  const short = (n: number) =>
    n >= 1e9
      ? f.num(n / 1e9, 1) + " tỷ"
      : n >= 1e6
        ? f.num(n / 1e6, 1) + " tr"
        : f.num(n);
  return (
    <section className="pnl">
      <h3>
        {L.flowTitle}
        <span className="sp-lg">
          <i style={{ background: "var(--ok)" }} />
          {L.in}
          <i style={{ background: "var(--pr)" }} />
          {L.out}
        </span>
      </h3>
      <div className="sp-bars">
        {months.map((m) => (
          <div
            key={m.month}
            className="sp-col"
            title={`${L.in}: ${f.money(m.in)}\n${L.out}: ${f.money(m.out)}`}
          >
            <div className="sp-pair">
              <span className="in" style={{ height: `${(m.in / max) * 100}%` }}>
                {m.in > 0 && <em>{short(m.in)}</em>}
              </span>
              <span
                className="out"
                style={{ height: `${(m.out / max) * 100}%` }}
              >
                {m.out > 0 && <em>{short(m.out)}</em>}
              </span>
            </div>
            <small>T{Number(m.month.slice(5))}</small>
          </div>
        ))}
      </div>
      <div className="sp-foot">
        <span>{diff >= 0 ? L.saved : L.overspent}</span>
        <b style={{ color: diff >= 0 ? "var(--ok)" : "var(--bad)" }}>
          {diff >= 0 ? "+" : "−"}
          {f.money(Math.abs(diff))}
          {cur && cur.in > 0 && diff > 0
            ? ` (${Math.round((diff / cur.in) * 100)}%)`
            : ""}
        </b>
      </div>
    </section>
  );
}

// Component Categories: chi tiêu tháng này chia theo danh mục
function Categories({
  L,
  cats,
  spent,
}: {
  L: typeof vi;
  cats: Cat[];
  spent: number;
}) {
  const f = useFmt();
  const now = new Date();
  const R = 54,
    C = 2 * Math.PI * R;
  let acc = 0;
  return (
    <section className="pnl">
      <h3>
        {L.catTitle}
        <small className="sp-mu">
          {L.catMonth(`${now.getMonth() + 1}/${now.getFullYear()}`)}
        </small>
      </h3>
      {spent === 0 ? (
        <p className="sp-mu">{L.noSpend}</p>
      ) : (
        <div className="sp-cat">
          <svg
            viewBox="0 0 140 140"
            className="sp-donut"
            role="img"
            aria-label={L.catTitle}
          >
            <circle
              cx="70"
              cy="70"
              r={R}
              fill="none"
              stroke="var(--pl)"
              strokeWidth="20"
            />
            {cats.map((c) => {
              const len = (c.amount / spent) * C;
              const el = (
                <circle
                  key={c.key}
                  cx="70"
                  cy="70"
                  r={R}
                  fill="none"
                  stroke={COLORS[c.key]}
                  strokeWidth="20"
                  strokeDasharray={`${len} ${C - len}`}
                  strokeDashoffset={-acc}
                  transform="rotate(-90 70 70)"
                />
              );
              acc += len;
              return el;
            })}
            <text x="70" y="64" textAnchor="middle" className="sp-dm">
              {L.catMonth(String(now.getMonth() + 1))}
            </text>
            <text x="70" y="84" textAnchor="middle" className="sp-dv">
              {spent >= 1e6 ? f.num(spent / 1e6, 2) + " tr" : f.num(spent)}
            </text>
          </svg>
          <ul className="sp-leg">
            {cats
              .slice()
              .sort((a, b) => b.amount - a.amount)
              .map((c) => (
                <li key={c.key}>
                  <i style={{ background: COLORS[c.key] }} />
                  <span>{L.cat[c.key]}</span>
                  <b>{f.money(c.amount)}</b>
                  <em>{Math.round((c.amount / spent) * 100)}%</em>
                </li>
              ))}
          </ul>
        </div>
      )}
    </section>
  );
}

// Component Goals: danh sách hũ tiết kiệm
function Goals({
  L,
  goals,
  reload,
}: {
  L: typeof vi;
  goals: Goal[];
  reload: () => void;
}) {
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const TT = useTT();
  const [open, setOpen] = useState<"" | "new" | { add: Goal } | { del: Goal }>(
    "",
  );
  const [err, setErr] = useState("");
  // Hàm del: xóa một hũ (hỏi lại trước)
  const del = async (g: Goal) => {
    try {
      await call("/api/v1/customer/goals/" + g.id, { method: "DELETE" });
      setOpen("");
      toast.ok(TT.goalDel);
      reload();
    } catch (e) {
      setErr(errText(e));
      setOpen("");
    }
  };
  return (
    <section className="pnl">
      <h3>
        {L.goalTitle}
        {goals.length < 5 ? (
          <button onClick={() => setOpen("new")}>+ {L.addGoal}</button>
        ) : (
          <small className="sp-mu">{L.max5}</small>
        )}
      </h3>
      {err && <Alert>{err}</Alert>}
      {goals.length === 0 && <p className="sp-mu">{L.noGoal}</p>}
      <div className="sp-goals">
        {goals.map((g, i) => {
          const pct = Math.min(100, (g.saved / g.target) * 100);
          const left = monthsLeft(g.deadline);
          const done = g.saved >= g.target;
          const per = Math.ceil(
            Math.max(0, g.target - g.saved) / Math.max(1, left),
          );
          return (
            <div key={g.id} className="sp-goal">
              <div className="sp-gh">
                <b>{g.name}</b>
                <small>· {L.left(left)}</small>
                <span>
                  <button className="b o" onClick={() => setOpen({ add: g })}>
                    {L.addMoney}
                  </button>
                  <button
                    className="ib"
                    aria-label={L.del}
                    onClick={() => setOpen({ del: g })}
                  >
                    <Icon n="trash" s={16} />
                  </button>
                </span>
              </div>
              <div className="sp-prog">
                <i
                  style={{
                    width: `${pct}%`,
                    background: done
                      ? "var(--ok)"
                      : i % 2
                        ? "#E8833A"
                        : "var(--pr)",
                  }}
                />
              </div>
              <small>
                {f.money(g.saved)} / {f.money(g.target)} ·{" "}
                {done ? L.reached : L.need(f.money(per))}
              </small>
            </div>
          );
        })}
      </div>
      {open === "new" && (
        <GoalModal
          L={L}
          onClose={() => setOpen("")}
          onDone={() => {
            setOpen("");
            toast.ok(TT.goalAdd);
            reload();
          }}
        />
      )}
      {typeof open === "object" && "add" in open && (
        <AddModal
          L={L}
          g={open.add}
          onClose={() => setOpen("")}
          onDone={() => {
            setOpen("");
            toast.ok(TT.goalSave);
            reload();
          }}
        />
      )}
      {typeof open === "object" && "del" in open && (
        <Modal title={L.del} onClose={() => setOpen("")} danger>
          <p className="st-mt">{L.delAsk(open.del.name)}</p>
          <div className="st-btns">
            <button className="b o" onClick={() => setOpen("")}>
              {L.cancel}
            </button>
            <button className="b d" onClick={() => del(open.del)}>
              {L.del}
            </button>
          </div>
        </Modal>
      )}
    </section>
  );
}

// Hàm digits: lấy số trong chuỗi
const digits = (s: string) => Number(s.replace(/[^\d]/g, "")) || 0;

// Component GoalModal: hộp tạo hũ tiết kiệm mới
function GoalModal({
  L,
  onClose,
  onDone,
}: {
  L: typeof vi;
  onClose: () => void;
  onDone: () => void;
}) {
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const [v, setV] = useState({ name: "", target: "", deadline: "" });
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const tomorrow = new Date(Date.now() + 864e5).toISOString().slice(0, 10);
  // Hàm go: gửi thông tin hũ mới lên backend
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    setFe({});
    try {
      await call("/api/v1/customer/goals", {
        method: "POST",
        body: { name: v.name, target: digits(v.target), deadline: v.deadline },
      });
      onDone();
    } catch (x) {
      setFe(fieldErrors(x));
      setErr(errText(x));
    } finally {
      setBusy(false);
    }
  };
  return (
    <Modal title={L.addGoal} onClose={onClose}>
      <form onSubmit={go} className="st-form">
        <Field
          label={L.goalName}
          icon="target"
          value={v.name}
          maxLength={60}
          autoFocus
          error={!!fe.name}
          hint={fe.name}
          onChange={(e) => setV({ ...v, name: e.target.value })}
        />
        <Field
          label={L.goalTarget}
          icon="coins"
          inputMode="numeric"
          value={digits(v.target) ? f.num(digits(v.target)) : ""}
          error={!!fe.target}
          hint={fe.target}
          onChange={(e) => setV({ ...v, target: e.target.value })}
          right={<b style={{ color: "var(--mu)" }}>₫</b>}
        />
        <Field
          label={L.goalDeadline}
          icon="clock"
          type="date"
          min={tomorrow}
          value={v.deadline}
          error={!!fe.deadline}
          hint={fe.deadline}
          onChange={(e) => setV({ ...v, deadline: e.target.value })}
        />
        {err && !Object.keys(fe).length && <Alert>{err}</Alert>}
        <div className="st-btns">
          <button type="button" className="b o" onClick={onClose}>
            {L.cancel}
          </button>
          <button
            className="b"
            disabled={busy || !v.name || !digits(v.target) || !v.deadline}
          >
            {L.create}
          </button>
        </div>
      </form>
    </Modal>
  );
}

// Component AddModal: hộp góp thêm tiền vào hũ
function AddModal({
  L,
  g,
  onClose,
  onDone,
}: {
  L: typeof vi;
  g: Goal;
  onClose: () => void;
  onDone: () => void;
}) {
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const [v, setV] = useState("");
  const [err, setErr] = useState("");
  const neg = v.trim().startsWith("-");
  const amt = digits(v) * (neg ? -1 : 1);
  // Hàm go: gửi số tiền góp thêm lên backend
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    try {
      await call(`/api/v1/customer/goals/${g.id}/add`, {
        method: "POST",
        body: { amount: amt },
      });
      onDone();
    } catch (x) {
      setErr(errText(x));
    }
  };
  return (
    <Modal title={L.addTitle(g.name)} onClose={onClose}>
      <form onSubmit={go} className="st-form">
        <p className="st-mt">{L.addHint}</p>
        <Field
          label={L.amount}
          icon="coins"
          inputMode="numeric"
          autoFocus
          value={
            digits(v) ? (neg ? "-" : "") + f.num(digits(v)) : neg ? "-" : ""
          }
          onChange={(e) => setV(e.target.value)}
          right={<b style={{ color: "var(--mu)" }}>₫</b>}
        />
        {err && <Alert>{err}</Alert>}
        <div className="st-btns">
          <button type="button" className="b o" onClick={onClose}>
            {L.cancel}
          </button>
          <button className="b" disabled={!amt}>
            {L.save}
          </button>
        </div>
      </form>
    </Modal>
  );
}

// Component Calculator: máy tính lãi tiết kiệm
function Calculator({ L }: { L: typeof vi }) {
  const f = useFmt();
  const [rates, setRates] = useState<Rate[]>([]);
  const [amt, setAmt] = useState("50000000");
  const [term, setTerm] = useState(12);
  useEffect(() => {
    apiGet<{ deposits: Rate[] }>("/api/v1/public/rates")
      .then((r) => setRates(r.deposits))
      .catch(() => setRates([]));
  }, []);
  const rate = useMemo(
    () => rates.find((r) => r.term_months === term)?.rate ?? 0,
    [rates, term],
  );
  const money = digits(amt);
  // Lãi đơn, trả cuối kỳ: lãi = gốc × lãi suất × số ngày thực gửi / 365
  const start = new Date();
  const end = new Date(start);
  end.setMonth(end.getMonth() + term);
  const days = Math.round((end.getTime() - start.getTime()) / 864e5);
  const interest = Math.round((money * rate * days) / 100 / 365);
  return (
    <section className="pnl">
      <h3>
        {L.calcTitle}
        <small className="sp-mu">{L.calcSub}</small>
      </h3>
      <div className="sp-calc">
        <Field
          label={L.deposit}
          icon="coins"
          inputMode="numeric"
          value={money ? f.num(money) : ""}
          onChange={(e) => setAmt(e.target.value)}
          right={<b style={{ color: "var(--mu)" }}>₫</b>}
        />
        <label className="fl">
          <span>{L.term}</span>
          <div className="inp">
            <Icon n="clock" s={18} />
            <select
              value={term}
              onChange={(e) => setTerm(Number(e.target.value))}
            >
              {rates.map((r) => (
                <option key={r.term_months} value={r.term_months}>
                  {L.termOpt(r.term_months, f.num(r.rate, 1))}
                </option>
              ))}
            </select>
          </div>
        </label>
      </div>
      <div className="sp-res">
        <div>
          <small>{L.interest}</small>
          <b>{f.money(interest)}</b>
        </div>
        <div>
          <span>{L.receive(f.money(money + interest))}</span>
          <small>{L.calcNote}</small>
        </div>
      </div>
    </section>
  );
}
