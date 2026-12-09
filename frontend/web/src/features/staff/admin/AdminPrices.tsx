"use client";
// AD-14: Admin quản lý lãi suất cho vay, lãi suất thẻ tín dụng và biểu phí. Mỗi lần lưu là một phiên bản có ngày hiệu lực
// (hôm nay hoặc hẹn trước tối đa 6 tháng), xác nhận bằng OTP (PRICES_UPDATE). Mức đã hẹn mà chưa tới ngày thì hủy được.
// Chốt 28/11: thêm bảng Lãi tham chiếu và biên độ thả nổi, Tiết kiệm (lãi cộng thêm khi gửi online);
// biểu phí và lãi thẻ tín dụng phải hẹn từ hôm nay + 7 ngày (báo trước khách 7 ngày, giống ACB).
import { useCallback, useEffect, useState } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useP } from "@/shared/i18n/prod";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import { Alert, dmy, useFmt } from "@/shared/ui/kit";
import { fieldErrors } from "@/shared/ui/settings-kit";
import ActionOtp from "@/features/staff/auth/ActionOtp";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { toast } from "@/shared/toast";

// Kiểu Ver: một lần thay đổi giá
type Ver = {
  value: number;
  effective_from: string;
  created_by: string;
  created_at: string;
};
// Kiểu Item: một loại phí / giá
type Item = {
  code: string;
  group: string;
  name: string;
  name_en: string;
  unit: string;
  min: number;
  max: number;
  current: number;
  since: string;
  scheduled: Ver | null;
  history: Ver[];
};
// Kiểu Board: bảng giá backend trả về
type Board = { items: Item[]; today: string };

// Component AdminPrices: trang biểu phí của Admin
export default function AdminPrices() {
  const P = useP().pr;
  return (
    <StaffShell need={["rates.manage"]} title={P.title} sub={P.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: bảng giá chia theo nhóm, sửa và hẹn ngày áp dụng
function Body() {
  const X = useP();
  const P = X.pr;
  const f = useFmt();
  const { lang } = useT();
  const { fail } = useStaff();
  const [b, setB] = useState<Board | null>(null);
  const [edit, setEdit] = useState<string | null>(null);
  const [v, setV] = useState<Record<string, string>>({});
  const [from, setFrom] = useState("");
  const [otp, setOtp] = useState(false);
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [hist, setHist] = useState<Item | null>(null);

  const load = useCallback(() => {
    staffCall<Board>("/api/v1/admin/prices")
      .then((r) => {
        setB(r);
        setFrom(r.today);
      })
      .catch((e) => setErr(fail(e)));
  }, [fail]);
  useEffect(() => {
    load();
  }, [load]);

  // Hàm fmtVal: hiện giá trị theo đơn vị (tiền hoặc phần trăm)
  const fmtVal = (it: Item, n: number) =>
    it.unit === "VND"
      ? f.money(n)
      : it.unit === "USD"
        ? `${f.num(n, 2)} USD`
        : `${f.num(n, 2)}${P.unit[it.unit]}`;
  // Hàm num: đổi chữ trong ô nhập thành số (không hợp lệ thì NaN)
  const num = (k: string) => {
    const s = (v[k] ?? "").replace(/\./g, "").replace(",", ".");
    const n = parseFloat(s);
    return Number.isFinite(n) ? n : NaN;
  };
  // Hàm start: bắt đầu sửa một nhóm giá
  const start = (g: string) => {
    if (!b) return;
    const init: Record<string, string> = {};
    b.items
      .filter((i) => i.group === g)
      .forEach((i) => {
        init[i.code] =
          i.unit === "VND"
            ? f.num(i.current)
            : String(i.current).replace(".", ",");
      });
    setV(init);
    setEdit(g);
    setFe({});
    setErr("");
    setFrom(minFrom(g));
  };
  // Hàm changed: danh sách giá trong nhóm đã bị sửa
  const changed = () =>
    b
      ? b.items.filter(
          (i) =>
            i.group === edit &&
            v[i.code] !== undefined &&
            num(i.code) !== i.current,
        )
      : [];
  // Hàm ask: kiểm tra dữ liệu rồi hỏi OTP
  const ask = () => {
    setFe({});
    setErr("");
    const bad: Record<string, string> = {};
    changed().forEach((i) => {
      const n = num(i.code);
      if (Number.isNaN(n) || n < i.min || n > i.max)
        bad[i.code] = P.range(fmtVal(i, i.min), fmtVal(i, i.max));
    });
    if (Object.keys(bad).length) return setFe(bad);
    if (!changed().length) return setErr(P.noChange);
    setOtp(true);
  };
  // Hàm save: lưu giá mới (kèm OTP)
  const save = async (code: string) => {
    const values = Object.fromEntries(
      changed().map((i) => [i.code, num(i.code)]),
    );
    try {
      const r = await staffCall<Board>("/api/v1/admin/prices", {
        method: "PUT",
        body: { values, effective_from: from, otp: code },
      });
      setB(r);
      setOtp(false);
      setEdit(null);
      toast.ok(P.saved);
    } catch (e) {
      const x = fieldErrors(e);
      if (Object.keys(x).length) {
        setFe(x);
        setOtp(false);
        setErr(fail(e));
        return;
      }
      throw e;
    }
  };
  // Hàm cancelSched: hủy giá đã hẹn ngày áp dụng
  const cancelSched = async (it: Item) => {
    if (!it.scheduled) return;
    try {
      setB(
        await staffCall<Board>(
          `/api/v1/admin/prices/${it.code}?date=${it.scheduled.effective_from.slice(0, 10)}`,
          { method: "DELETE" },
        ),
      );
      toast.ok(P.canceled);
    } catch (e) {
      setErr(fail(e));
    }
  };

  if (!b)
    return err ? (
      <Alert>{err}</Alert>
    ) : (
      <span
        className="dv-sk"
        style={{ width: "100%", height: 320, borderRadius: 18 }}
      />
    );
  // Ngày sớm nhất được hẹn: phí và thẻ thì hôm nay + 7 ngày, còn lại từ hôm nay
  function minFrom(g: string) {
    if (!b || (g !== "FEE" && g !== "CARD")) return b?.today ?? "";
    const d = new Date(b.today);
    d.setDate(d.getDate() + 7);
    return d.toISOString().slice(0, 10);
  }
  // Ngày xa nhất được hẹn: hôm nay + 6 tháng
  const maxDay = (() => {
    const d = new Date(b.today);
    d.setMonth(d.getMonth() + 6);
    return d.toISOString().slice(0, 10);
  })();

  return (
    <>
      {err && !edit && (
        <div style={{ marginBottom: 14 }}>
          <Alert>{err}</Alert>
        </div>
      )}
      <div className="stk">
        {["LOAN", "REF", "SAV", "CARD", "FEE"].map((g) => (
          <div key={g} className="pnl">
            <h3>
              {P.groups[g]}
              {edit === g ? null : (
                <button onClick={() => start(g)} disabled={!!edit}>
                  {X.edit}
                </button>
              )}
            </h3>
            {edit === g && (
              <div className="pr-from">
                <label className="fl">
                  <span>{P.from}</span>
                  <input
                    className="inp"
                    type="date"
                    min={minFrom(g)}
                    max={maxDay}
                    value={from}
                    onChange={(e) => setFrom(e.target.value)}
                  />
                </label>
                <small>
                  {g === "FEE" || g === "CARD" ? P.fromHint7 : P.fromHint}
                </small>
              </div>
            )}
            <div className="scroll">
              <table className="tbl ro">
                <thead>
                  <tr>
                    {P.cols.map((c, i) => (
                      <th key={i} className={i === 1 || i === 3 ? "num" : ""}>
                        {i === 1 && edit === g ? P.newVal : c}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {b.items
                    .filter((i) => i.group === g)
                    .map((it) => (
                      <tr key={it.code}>
                        <td>
                          <b>{lang === "en" ? it.name_en : it.name}</b>
                          <small>{it.code}</small>
                        </td>
                        <td className="num">
                          {edit === g ? (
                            <>
                              <input
                                className={"cell" + (fe[it.code] ? " bad" : "")}
                                inputMode="decimal"
                                value={v[it.code] ?? ""}
                                onChange={(e) =>
                                  setV({ ...v, [it.code]: e.target.value })
                                }
                              />
                              <small
                                style={{
                                  color: fe[it.code]
                                    ? "var(--bad)"
                                    : "var(--mu)",
                                }}
                              >
                                {fe[it.code] || fmtVal(it, it.current)}
                              </small>
                            </>
                          ) : (
                            <b>{fmtVal(it, it.current)}</b>
                          )}
                        </td>
                        <td>
                          <small>{dmy(it.since)}</small>
                          <button
                            className="sx-link"
                            style={{ fontSize: 12 }}
                            onClick={() => setHist(it)}
                          >
                            {P.history}
                          </button>
                        </td>
                        <td className="num">
                          {it.scheduled ? (
                            <>
                              <b className="pr-sched">
                                {fmtVal(it, it.scheduled.value)}
                              </b>
                              <small>{dmy(it.scheduled.effective_from)}</small>
                              {edit !== g && (
                                <button
                                  className="sx-link"
                                  style={{ fontSize: 12, color: "var(--bad)" }}
                                  onClick={() => cancelSched(it)}
                                >
                                  {P.cancelSched}
                                </button>
                              )}
                            </>
                          ) : (
                            "—"
                          )}
                        </td>
                        <td>
                          <small>
                            {P.range(fmtVal(it, it.min), fmtVal(it, it.max))}
                          </small>
                        </td>
                      </tr>
                    ))}
                </tbody>
              </table>
            </div>
            {edit === g && (
              <>
                {err && (
                  <div style={{ marginTop: 10 }}>
                    <Alert>{err}</Alert>
                  </div>
                )}
                <div className="savebar">
                  <button
                    className="b o"
                    onClick={() => {
                      setEdit(null);
                      setErr("");
                      setFe({});
                    }}
                  >
                    {X.cancel}
                  </button>
                  <button className="b" onClick={ask}>
                    <Icon n="shield" s={18} />
                    {X.save}
                  </button>
                </div>
              </>
            )}
          </div>
        ))}
      </div>
      {otp && (
        <ActionOtp
          action="PRICES_UPDATE"
          onClose={() => setOtp(false)}
          onConfirm={save}
        />
      )}
      {hist && (
        <div
          className="mdl"
          role="dialog"
          aria-modal="true"
          onClick={() => setHist(null)}
        >
          <div
            onClick={(e) => e.stopPropagation()}
            style={{ textAlign: "left" }}
          >
            <h3 style={{ display: "flex", justifyContent: "space-between" }}>
              {lang === "en" ? hist.name_en : hist.name}
              <button
                className="ib"
                onClick={() => setHist(null)}
                aria-label={X.close}
              >
                <Icon n="close" s={18} />
              </button>
            </h3>
            <table className="tbl ro" style={{ marginTop: 10 }}>
              <tbody>
                {hist.history.map((h, i) => (
                  <tr key={i}>
                    <td>{dmy(h.effective_from)}</td>
                    <td className="num">
                      <b>{fmtVal(hist, h.value)}</b>
                    </td>
                    <td>
                      <small>
                        {h.created_by} · {f.dt(h.created_at)}
                      </small>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </>
  );
}
