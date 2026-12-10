"use client";
// AD-17 (chốt 28/11): Admin quản lý quỹ mở của đối tác DAIVI Capital.
//   - Xem quy tắc giao dịch, NAV gần nhất, số lệnh đang chờ khớp theo ngày
//   - Nhập NAV/CCQ của ngày T (OTP FUND_NAV_UPDATE): lệch quá 10% so với NAV gần nhất thì backend từ chối;
//     lưu xong backend khớp luôn các lệnh mua / bán của ngày T và báo khách
//   - Sửa quy tắc quỹ: hẹn ngày hiệu lực (từ ngày mai, tối đa 6 tháng), OTP FUND_RULES_UPDATE
import { useCallback, useEffect, useState } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useFd } from "@/shared/i18n/fund";
import Icon from "@/shared/ui/Icon";
import { Alert, dmy, useFmt, useErrToast } from "@/shared/ui/kit";
import { fieldErrors } from "@/shared/ui/settings-kit";
import ActionOtp from "@/features/staff/auth/ActionOtp";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import Tabs from "@/features/staff/layout/Tabs";
import { toast } from "@/shared/toast";

// Kiểu Rules: quy tắc giao dịch của quỹ (giống FundRules của backend)
type Rules = {
  trade_days: number[];
  cutoff: string;
  min_buy: number;
  min_sell_units: number;
  buy_fee_pct: number;
  sell_fee: { under_days: number; pct: number }[];
  sip: string[];
};
// Kiểu Nav: NAV một ngày
type Nav = {
  nav_date: string;
  nav: number;
  entered_by: string;
  entered_at: string;
  matched: number;
};
// Kiểu Fund: một quỹ
type Fund = {
  code: string;
  name: string;
  kind: string;
  manager: string;
  rules: Rules;
  pending_rules: Rules | null;
  pending_from: string | null;
  last_nav: number | null;
  last_nav_date: string | null;
  pending_orders: number;
  navs: Nav[];
};
// Kiểu Board: dữ liệu trang
type Board = {
  items: Fund[];
  pending_by_date: Record<string, Record<string, number>>;
  today: string;
  message?: string;
};

// Component AdminFunds: trang Quỹ và NAV
export default function AdminFunds() {
  const F = useFd();
  return (
    <StaffShell need={["fund.manage"]} title={F.title} sub={F.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: mỗi quỹ một khung
function Body() {
  const F = useFd();
  const { fail } = useStaff();
  const [b, setB] = useState<Board | null>(null);
  const [err, setErr] = useErrToast();
  const [navFor, setNavFor] = useState<Fund | null>(null);
  const [rulesFor, setRulesFor] = useState<Fund | null>(null);
  // Mỗi quỹ một tab, mỗi lần chỉ xem 1 quỹ cho gọn
  const [tab, setTab] = useState("");
  const load = useCallback(() => {
    staffCall<Board>("/api/v1/admin/funds")
      .then(setB)
      .catch((e) => setErr(fail(e)));
  }, [fail]);
  useEffect(() => {
    load();
  }, [load]);

  if (!b)
    return err ? null : (
      <span
        className="dv-sk"
        style={{ width: "100%", height: 320, borderRadius: 18 }}
      />
    );
  return (
    <>
      {b.items.length > 1 && (
        <Tabs
          items={b.items.map(
            (fd) =>
              // Tên tab bỏ chữ "Quỹ Đầu tư" cho ngắn
              [fd.code, fd.name.replace(/^Quỹ (Đầu tư )?/, "")] as [
                string,
                string,
              ],
          )}
          value={tab || b.items[0].code}
          onChange={setTab}
        />
      )}
      <div className="stk">
        {b.items
          .filter((fd) => fd.code === (tab || b.items[0].code))
          .map((fd) => (
            <FundCard
              key={fd.code}
              fd={fd}
              pending={b.pending_by_date[fd.code] ?? {}}
              onNav={() => setNavFor(fd)}
              onRules={() => setRulesFor(fd)}
            />
          ))}
      </div>
      {navFor && (
        <NavModal
          fd={navFor}
          today={b.today}
          onClose={() => setNavFor(null)}
          onDone={(r) => {
            setB(r);
            setNavFor(null);
            toast.ok(r.message ?? F.save);
          }}
        />
      )}
      {rulesFor && (
        <RulesModal
          fd={rulesFor}
          today={b.today}
          onClose={() => setRulesFor(null)}
          onDone={(r) => {
            setB(r);
            setRulesFor(null);
            toast.ok(F.saved);
          }}
        />
      )}
    </>
  );
}

// Component FundCard: thông tin một quỹ, quy tắc, 10 NAV gần nhất
function FundCard({
  fd,
  pending,
  onNav,
  onRules,
}: {
  fd: Fund;
  pending: Record<string, number>;
  onNav: () => void;
  onRules: () => void;
}) {
  const F = useFd();
  const f = useFmt();
  const r = fd.rules;
  return (
    <div className="pnl">
      <h3>
        <span>
          {fd.name} <span className="tag">{F.kind[fd.kind] ?? fd.kind}</span>
        </span>
        <span style={{ display: "flex", gap: 8 }}>
          <button onClick={onRules}>
            <Icon n="edit" s={15} /> {F.editRules}
          </button>
          <button onClick={onNav}>
            <Icon n="plus" s={15} /> {F.enterNav}
          </button>
        </span>
      </h3>
      {/* Trái: NAV gần nhất và quy tắc; phải: lịch sử NAV. Để 2 cột cho khỏi cuộn dài */}
      <div className="g2 fd-cols">
        <div>
          <div className="kv" style={{ marginBottom: 12 }}>
            <div>
              <span>{F.lastNav}</span>
              <b>
                {fd.last_nav
                  ? `${f.num(fd.last_nav, 2)} ₫ · ${dmy(fd.last_nav_date!)}`
                  : F.noNav}
              </b>
            </div>
            <div>
              <span>{fd.code}</span>
              <b>
                {fd.pending_orders ? F.pending(fd.pending_orders) : "—"}
                {Object.entries(pending).map(([d, n]) => (
                  <small
                    key={d}
                    style={{ display: "block", color: "var(--mu)" }}
                  >
                    {F.pendingAt(dmy(d), n)}
                  </small>
                ))}
              </b>
            </div>
          </div>
          <h4 className="cu-h4">{F.rules}</h4>
          <div className="kv">
            <div>
              <span>{F.tradeDays}</span>
              <b>{r.trade_days.map((d) => F.days[d]).join(", ")}</b>
            </div>
            <div>
              <span>{F.cutoff}</span>
              <b>{F.cutoffV(r.cutoff)}</b>
            </div>
            <div>
              <span>{F.minBuy}</span>
              <b>{f.money(r.min_buy)}</b>
            </div>
            <div>
              <span>{F.minSell}</span>
              <b>
                {f.num(r.min_sell_units)} {F.units}
              </b>
            </div>
            <div>
              <span>{F.buyFee}</span>
              <b>{f.num(r.buy_fee_pct, 2)}%</b>
            </div>
            <div>
              <span>{F.sellFee}</span>
              <b>
                {r.sell_fee
                  .map(
                    (s, i) =>
                      `${s.under_days ? F.under(s.under_days) : F.over(r.sell_fee[i - 1]?.under_days ?? 0)}: ${f.num(s.pct, 2)}%`,
                  )
                  .join(" · ")}
              </b>
            </div>
            <div>
              <span>{F.sip}</span>
              <b>{r.sip.map((x) => F.sipV[x] ?? x).join(", ")}</b>
            </div>
          </div>
          {fd.pending_rules && fd.pending_from && (
            <div style={{ marginTop: 10 }}>
              <Alert kind="i">{F.pendingRules(dmy(fd.pending_from))}</Alert>
            </div>
          )}
        </div>
        <div>
          <h4 className="cu-h4" style={{ marginTop: 0 }}>
            {F.history}
          </h4>
          <div className="scroll">
            <table className="tbl ro">
              <thead>
                <tr>
                  {F.cols.map((c, i) => (
                    <th key={i} className={i === 1 || i === 2 ? "num" : ""}>
                      {c}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {fd.navs.map((n) => (
                  <tr key={n.nav_date}>
                    <td>{dmy(n.nav_date)}</td>
                    <td className="num">
                      <b>{f.num(n.nav, 2)}</b>
                    </td>
                    <td className="num">{n.matched}</td>
                    <td>
                      <small>
                        {n.entered_by} · {f.dt(n.entered_at)}
                      </small>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  );
}

// Component NavModal: nhập NAV của ngày T (kiểm tra trước ở máy khách cho nhanh, backend vẫn kiểm tra lại)
function NavModal({
  fd,
  today,
  onClose,
  onDone,
}: {
  fd: Fund;
  today: string;
  onClose: () => void;
  onDone: (b: Board) => void;
}) {
  const F = useFd();
  const f = useFmt();
  const { fail } = useStaff();
  const [day, setDay] = useState(today);
  const [nav, setNav] = useState("");
  const [otp, setOtp] = useState(false);
  const [err, setErr] = useErrToast();
  const [fe, setFe] = useState<Record<string, string>>({});
  // Hàm value: đổi chữ trong ô thành số (dấu chấm ngăn nghìn, dấu phẩy thập phân)
  const value = () => parseFloat(nav.replace(/\./g, "").replace(",", "."));
  const diff =
    fd.last_nav && value() > 0 ? Math.abs(value() / fd.last_nav - 1) * 100 : 0;
  // Hàm save: gửi NAV kèm OTP
  const save = async (code: string) => {
    try {
      onDone(
        await staffCall<Board>(`/api/v1/admin/funds/${fd.code}/nav`, {
          method: "POST",
          body: { nav_date: day, nav: value(), otp: code },
        }),
      );
    } catch (e) {
      const x = fieldErrors(e);
      setOtp(false);
      setFe(x);
      setErr(fail(e));
    }
  };
  if (otp)
    return (
      <ActionOtp
        action="FUND_NAV_UPDATE"
        onClose={() => setOtp(false)}
        onConfirm={save}
      />
    );
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="wide" style={{ textAlign: "left" }}>
        <h3>
          {F.enterNav} · {fd.code}
          <button className="ib" onClick={onClose} aria-label={F.cancel}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        <p style={{ margin: "6px 0 14px", color: "var(--mu)" }}>
          {fd.name}
          {fd.last_nav ? ` · ${F.lastNav}: ${f.num(fd.last_nav, 2)} ₫` : ""}
        </p>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            setErr("");
            setFe({});
            if (value() > 0) setOtp(true);
          }}
          style={{ display: "grid", gap: 14 }}
        >
          <label className="fl">
            <span>{F.navDate}</span>
            <input
              className={"inp" + (fe.nav_date ? " err" : "")}
              type="date"
              max={today}
              value={day}
              onChange={(e) => setDay(e.target.value)}
            />
          </label>
          <label className="fl">
            <span>{F.nav}</span>
            <input
              className={"inp" + (fe.nav ? " err" : "")}
              inputMode="decimal"
              value={nav}
              onChange={(e) => setNav(e.target.value)}
              placeholder={fd.last_nav ? f.num(fd.last_nav, 2) : ""}
              autoFocus
            />
            <small
              className="hint"
              style={{ color: diff > 10 ? "var(--bad)" : "var(--mu)" }}
            >
              {diff ? `${f.num(diff, 2)}%` : ""}
            </small>
          </label>
          <div
            style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}
          >
            <button type="button" className="b o" onClick={onClose}>
              {F.cancel}
            </button>
            <button className="b" disabled={!(value() > 0)}>
              {F.save}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

// Component RulesModal: sửa quy tắc giao dịch và hẹn ngày hiệu lực
function RulesModal({
  fd,
  today,
  onClose,
  onDone,
}: {
  fd: Fund;
  today: string;
  onClose: () => void;
  onDone: (b: Board) => void;
}) {
  const F = useFd();
  const { fail } = useStaff();
  const [r, setR] = useState<Rules>(() =>
    JSON.parse(JSON.stringify(fd.pending_rules ?? fd.rules)),
  );
  const tomorrow = (() => {
    const d = new Date(today);
    d.setDate(d.getDate() + 1);
    return d.toISOString().slice(0, 10);
  })();
  const maxDay = (() => {
    const d = new Date(today);
    d.setMonth(d.getMonth() + 6);
    return d.toISOString().slice(0, 10);
  })();
  const [from, setFrom] = useState(fd.pending_from?.slice(0, 10) ?? tomorrow);
  const [otp, setOtp] = useState(false);
  const [err, setErr] = useErrToast();
  // Hàm toggle: bật / tắt một phần tử trong mảng (ngày giao dịch, lịch định kỳ)
  const toggle = <T,>(arr: T[], x: T) =>
    arr.includes(x) ? arr.filter((y) => y !== x) : [...arr, x];
  // Hàm save: gửi quy tắc mới kèm OTP
  const save = async (code: string) => {
    try {
      onDone(
        await staffCall<Board>(`/api/v1/admin/funds/${fd.code}/rules`, {
          method: "PUT",
          body: { rules: r, effective_from: from, otp: code },
        }),
      );
    } catch (e) {
      setOtp(false);
      setErr(fail(e));
    }
  };
  if (otp)
    return (
      <ActionOtp
        action="FUND_RULES_UPDATE"
        onClose={() => setOtp(false)}
        onConfirm={save}
      />
    );
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="wide cu-m" style={{ textAlign: "left" }}>
        <h3>
          {F.editRules} · {fd.code}
          <button className="ib" onClick={onClose} aria-label={F.cancel}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            setErr("");
            setOtp(true);
          }}
          style={{ display: "grid", gap: 14, marginTop: 10 }}
        >
          <div className="fl">
            <span>{F.tradeDays}</span>
            <div className="flt" style={{ margin: 0 }}>
              {[1, 2, 3, 4, 5].map((d) => (
                <button
                  type="button"
                  key={d}
                  className={r.trade_days.includes(d) ? "on" : ""}
                  onClick={() =>
                    setR({ ...r, trade_days: toggle(r.trade_days, d).sort() })
                  }
                >
                  {F.days[d]}
                </button>
              ))}
            </div>
          </div>
          <div className="sx-2">
            <label className="fl">
              <span>{F.cutoff}</span>
              <input
                className="inp"
                type="time"
                value={r.cutoff}
                onChange={(e) => setR({ ...r, cutoff: e.target.value })}
              />
            </label>
            <label className="fl">
              <span>{F.buyFee} (%)</span>
              <input
                className="inp"
                inputMode="decimal"
                value={r.buy_fee_pct}
                onChange={(e) =>
                  setR({
                    ...r,
                    buy_fee_pct: Number(e.target.value.replace(",", ".")) || 0,
                  })
                }
              />
            </label>
          </div>
          <div className="sx-2">
            <label className="fl">
              <span>{F.minBuy} (₫)</span>
              <input
                className="inp"
                inputMode="numeric"
                value={r.min_buy}
                onChange={(e) =>
                  setR({
                    ...r,
                    min_buy: Number(e.target.value.replace(/\D/g, "")) || 0,
                  })
                }
              />
            </label>
            <label className="fl">
              <span>
                {F.minSell} ({F.units})
              </span>
              <input
                className="inp"
                inputMode="numeric"
                value={r.min_sell_units}
                onChange={(e) =>
                  setR({
                    ...r,
                    min_sell_units:
                      Number(e.target.value.replace(/\D/g, "")) || 0,
                  })
                }
              />
            </label>
          </div>
          <div className="fl">
            <span>{F.sellFee}</span>
            {r.sell_fee.map((s, i) => (
              <div key={i} className="sx-2" style={{ marginTop: 6 }}>
                <label className="fl">
                  <span>
                    {F.step} {i + 1} · {F.daysLbl} (0 ={" "}
                    {F.over(r.sell_fee[i - 1]?.under_days ?? 0)})
                  </span>
                  <input
                    className="inp"
                    inputMode="numeric"
                    value={s.under_days}
                    onChange={(e) => {
                      const x = [...r.sell_fee];
                      x[i] = {
                        ...s,
                        under_days:
                          Number(e.target.value.replace(/\D/g, "")) || 0,
                      };
                      setR({ ...r, sell_fee: x });
                    }}
                  />
                </label>
                <label className="fl">
                  <span>{F.pct}</span>
                  <input
                    className="inp"
                    inputMode="decimal"
                    value={s.pct}
                    onChange={(e) => {
                      const x = [...r.sell_fee];
                      x[i] = {
                        ...s,
                        pct: Number(e.target.value.replace(",", ".")) || 0,
                      };
                      setR({ ...r, sell_fee: x });
                    }}
                  />
                </label>
              </div>
            ))}
          </div>
          <div className="fl">
            <span>{F.sip}</span>
            <div className="flt" style={{ margin: 0 }}>
              {["WEEKLY", "BIWEEKLY", "MONTHLY"].map((c) => (
                <button
                  type="button"
                  key={c}
                  className={r.sip.includes(c) ? "on" : ""}
                  onClick={() => setR({ ...r, sip: toggle(r.sip, c) })}
                >
                  {F.sipV[c]}
                </button>
              ))}
            </div>
          </div>
          <label className="fl">
            <span>{F.effFrom}</span>
            <input
              className="inp"
              type="date"
              min={tomorrow}
              max={maxDay}
              value={from}
              onChange={(e) => setFrom(e.target.value)}
            />
          </label>
          <div
            style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}
          >
            <button type="button" className="b o" onClick={onClose}>
              {F.cancel}
            </button>
            <button className="b">{F.editRules}</button>
          </div>
        </form>
      </div>
    </div>
  );
}
