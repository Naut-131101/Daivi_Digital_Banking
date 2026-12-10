"use client";
// Admin quản lý lãi suất tiền gửi online, tỷ giá trung tâm và chênh lệch mua/bán. Mỗi lần lưu cần OTP (RATES_UPDATE).
import { useCallback, useEffect, useState } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useS } from "@/shared/i18n/staff";
import { useFmt, useErrToast } from "@/shared/ui/kit";
import ActionOtp from "@/features/staff/auth/ActionOtp";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import Tabs from "@/features/staff/layout/Tabs";
import { toast } from "@/shared/toast";

// Kiểu Board: bảng lãi suất và tỷ giá
type Board = {
  deposits: {
    term_months: number;
    rate: number;
    change: number;
    updated_by?: string;
    updated_at: string;
  }[];
  fx: {
    currency: string;
    rate_date: string;
    central: number;
    buy: number;
    sell: number;
    buy_pct: number;
    sell_pct: number;
  }[];
  deposit_cap_short: number;
  fx_band_pct: number;
  updated_at: string;
  fx_version?: number;
  fx_updated_at?: string | null;
};
// Kiểu Part: phần đang sửa (dep lãi suất, cen tỷ giá trung tâm, spr biên độ)
type Part = "dep" | "cen" | "spr";

// Component AdminRates: trang sửa lãi suất và tỷ giá của Admin
export default function AdminRates() {
  const S = useS();
  return (
    <StaffShell need={["rates.manage"]} title={S.rt.title} sub={S.rt.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: các bảng và nút sửa
function Body() {
  const R = useS().rt;
  const f = useFmt();
  const { fail } = useStaff();
  const [b, setB] = useState<Board | null>(null);
  const [edit, setEdit] = useState<Part | null>(null);
  const [v, setV] = useState<Record<string, string>>({});
  const [otp, setOtp] = useState(false);
  // 2 tab: lãi suất tiền gửi / tỷ giá (tỷ giá trung tâm và biên độ để cạnh nhau)
  const [tab, setTab] = useState<"dep" | "fx">("dep");
  const [err, setErr] = useErrToast();

  const load = useCallback(() => {
    staffCall<Board>("/api/v1/admin/rates")
      .then(setB)
      .catch((e) => setErr(fail(e)));
  }, [fail]);
  useEffect(() => {
    load();
  }, [load]);

  // Hàm start: bắt đầu sửa một phần, chép số hiện tại vào ô nhập
  const start = (p: Part) => {
    if (!b) return;
    const init: Record<string, string> = {};
    if (p === "dep")
      b.deposits.forEach((d) => {
        init["d" + d.term_months] = String(d.rate);
      });
    if (p === "cen")
      b.fx.forEach((x) => {
        init["c" + x.currency] = String(x.central);
      });
    if (p === "spr")
      b.fx.forEach((x) => {
        init["b" + x.currency] = String(x.buy_pct);
        init["s" + x.currency] = String(x.sell_pct);
      });
    setV(init);
    setEdit(p);
    setErr("");
  };
  // Hàm num: đổi chữ trong ô thành số (dấu phẩy cũng được)
  const num = (k: string) => {
    const n = parseFloat((v[k] ?? "").replace(",", "."));
    return Number.isFinite(n) ? n : NaN;
  };
  // Hàm bad: ô nhập sai số
  const bad = (k: string) => Number.isNaN(num(k));

  // Hàm save: lưu số mới (kèm OTP)
  const save = async (code: string) => {
    if (!b || !edit) return;
    if (edit === "dep")
      await staffCall("/api/v1/admin/rates/deposits", {
        method: "PUT",
        body: {
          rates: b.deposits.map((d) => ({
            term_months: d.term_months,
            rate: num("d" + d.term_months),
          })),
          otp: code,
        },
      });
    if (edit === "cen")
      await staffCall("/api/v1/admin/rates/fx/central", {
        method: "PUT",
        body: {
          rates: b.fx.map((x) => ({
            currency: x.currency,
            central: num("c" + x.currency),
          })),
          otp: code,
        },
      });
    if (edit === "spr")
      await staffCall("/api/v1/admin/rates/fx/spreads", {
        method: "PUT",
        body: {
          spreads: b.fx.map((x) => ({
            currency: x.currency,
            buy_pct: num("b" + x.currency),
            sell_pct: num("s" + x.currency),
          })),
          otp: code,
        },
      });
    setOtp(false);
    setEdit(null);
    toast.ok(R.saved);
    load();
  };
  // Hàm ask: kiểm tra dữ liệu rồi hỏi OTP
  const ask = () => {
    if (Object.keys(v).some(bad)) return;
    setOtp(true);
  };

  // Hàm inp: tạo ô nhập cho một số
  const inp = (k: string) => (
    <input
      className={"cell" + (bad(k) ? " bad" : "")}
      inputMode="decimal"
      value={v[k] ?? ""}
      onChange={(e) => setV({ ...v, [k]: e.target.value })}
    />
  );
  // Hàm head: tiêu đề bảng kèm nút sửa
  const head = (title: string, p: Part) => (
    <h3>
      {title}
      {edit === p ? null : (
        <button onClick={() => start(p)} disabled={!!edit}>
          {R.edit}
        </button>
      )}
    </h3>
  );
  // Hàm bar: thanh nút Lưu / Hủy khi đang sửa
  const bar = (p: Part) =>
    edit === p && (
      <div className="savebar">
        <button
          className="b o"
          onClick={() => {
            setEdit(null);
            setErr("");
          }}
        >
          {R.cancel}
        </button>
        <button className="b" onClick={ask}>
          {R.save}
        </button>
      </div>
    );
  if (!b)
    return err ? null : (
      <span
        className="dv-sk"
        style={{ width: "100%", height: 320, borderRadius: 18 }}
      />
    );
  const date = b.fx[0]?.rate_date.split("-").reverse().join("/") ?? "";

  return (
    <>
      <Tabs
        items={[
          ["dep", R.depTab],
          ["fx", R.fxTab],
        ]}
        value={tab}
        onChange={setTab}
        disabled={!!edit}
      />
      {tab === "dep" && (
        <div className="pnl">
          {head(R.deposit, "dep")}
          <div className="scroll">
            <table className="tbl ro">
              <thead>
                <tr>
                  <th>{R.term}</th>
                  <th className="num">{R.rate}</th>
                  <th className="num">{R.change}</th>
                  <th>{R.by}</th>
                </tr>
              </thead>
              <tbody>
                {b.deposits.map((d) => (
                  <tr key={d.term_months}>
                    <td>
                      <b>{R.months(d.term_months)}</b>
                    </td>
                    <td className="num">
                      {edit === "dep" ? (
                        inp("d" + d.term_months)
                      ) : (
                        <b>{f.num(d.rate, 2)}%</b>
                      )}
                    </td>
                    <td
                      className={
                        "num " +
                        (d.change > 0 ? "up" : d.change < 0 ? "dn" : "")
                      }
                    >
                      {d.change > 0 ? "+" : ""}
                      {f.num(d.change, 2)}
                    </td>
                    <td>
                      <small style={{ color: "var(--mu)" }}>
                        {d.updated_by} · {f.dt(d.updated_at)}
                      </small>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {bar("dep")}
        </div>
      )}

      {tab === "fx" && (
        <div className="g2 fd-cols">
          <div className="pnl">
            {head(R.central, "cen")}
            <p style={{ color: "var(--mu)", fontSize: 13, marginBottom: 10 }}>
              {R.centralSub(
                edit === "cen" ? f.date(new Date().toISOString()) : date,
              )}
              {b.fx_version && b.fx_updated_at ? (
                <>
                  {" "}
                  · <b>{R.ver(f.time(b.fx_updated_at), b.fx_version)}</b>
                </>
              ) : null}
            </p>
            <div className="scroll">
              <table className="tbl ro">
                <thead>
                  <tr>
                    <th>{R.cur}</th>
                    <th className="num">{R.central}</th>
                    <th className="num">{R.buy}</th>
                    <th className="num">{R.sell}</th>
                  </tr>
                </thead>
                <tbody>
                  {b.fx.map((x) => (
                    <tr key={x.currency}>
                      <td>
                        <b>{x.currency}</b>
                        <small>
                          {x.rate_date.split("-").reverse().join("/")}
                        </small>
                      </td>
                      <td className="num">
                        {edit === "cen"
                          ? inp("c" + x.currency)
                          : f.num(x.central, 2)}
                      </td>
                      <td className="num">{f.num(x.buy, 2)}</td>
                      <td className="num">{f.num(x.sell, 2)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            {bar("cen")}
          </div>

          <div className="pnl">
            {head(R.spreads, "spr")}
            <p style={{ color: "var(--mu)", fontSize: 13, marginBottom: 10 }}>
              {R.band(f.num(b.fx_band_pct, 2))}
            </p>
            <div className="scroll">
              <table className="tbl ro">
                <thead>
                  <tr>
                    <th>{R.cur}</th>
                    <th className="num">{R.buyPct}</th>
                    <th className="num">{R.sellPct}</th>
                  </tr>
                </thead>
                <tbody>
                  {b.fx.map((x) => (
                    <tr key={x.currency}>
                      <td>
                        <b>{x.currency}</b>
                      </td>
                      <td className="num">
                        {edit === "spr"
                          ? inp("b" + x.currency)
                          : f.num(x.buy_pct, 3)}
                      </td>
                      <td className="num">
                        {edit === "spr"
                          ? inp("s" + x.currency)
                          : f.num(x.sell_pct, 3)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            {bar("spr")}
          </div>
        </div>
      )}
      {otp && (
        <ActionOtp
          action="RATES_UPDATE"
          onClose={() => setOtp(false)}
          onConfirm={save}
        />
      )}
    </>
  );
}
