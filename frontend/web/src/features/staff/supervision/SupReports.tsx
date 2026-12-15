"use client";
// KS-11: báo cáo tổng hợp hồ sơ mở tài khoản theo ngày. Chọn khoảng ngày, xem chỉ số, biểu đồ cột, bảng chi tiết, xuất CSV.
import { downloadExcel } from "@/shared/lib/excel";
import { useCallback, useEffect, useMemo, useState } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useO } from "@/shared/i18n/ops";
import Icon from "@/shared/ui/Icon";
import {
  PageBar,
  PageBox,
  dmy,
  useFmt,
  usePage,
  useErrToast,
} from "@/shared/ui/kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import Tabs from "@/features/staff/layout/Tabs";

// Kiểu Day: số liệu một ngày
type Day = {
  day: string;
  submitted: number;
  approved: number;
  rejected: number;
  needs_info: number;
  ekyc: number;
  vneid: number;
  loans: number;
  cards: number;
  savings: number;
  tickets: number;
  tickets_overdue: number;
  holds: number;
}; // chốt 28/11 (KS-11) thêm sản phẩm, khiếu nại, tạm giữ
// Kiểu R: dữ liệu báo cáo
type R = {
  days: Day[];
  avg_hours: number | null;
  approve_rate: number | null;
  unlock_approved: number;
  unlock_rejected: number;
  alerts: number;
};

// Hàm iso: đổi ngày sang YYYY-MM-DD
const iso = (d: Date) => d.toLocaleDateString("sv-SE"); // YYYY-MM-DD theo giờ máy
const SERIES: {
  k: keyof Day;
  c: string;
  n: "submitted" | "approved" | "rejected" | "needs";
}[] = [
  { k: "submitted", c: "var(--pr)", n: "submitted" },
  { k: "approved", c: "var(--ok)", n: "approved" },
  { k: "rejected", c: "var(--bad)", n: "rejected" },
  { k: "needs_info", c: "var(--warn)", n: "needs" },
];

// Component SupReports: trang báo cáo
export default function SupReports() {
  const O = useO().rp;
  return (
    <StaffShell need={["report.view"]} title={O.title} sub={O.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: chọn khoảng ngày, bảng và biểu đồ
function Body() {
  const O = useO().rp;
  const f = useFmt();
  const { fail } = useStaff();
  const today = useMemo(() => new Date(), []);
  const [range, setRange] = useState(30);
  const [from, setFrom] = useState(() =>
    iso(new Date(Date.now() - 29 * 864e5)),
  );
  const [to, setTo] = useState(() => iso(today));
  const [r, setR] = useState<R | null>(null);
  // 2 tab: biểu đồ / bảng chi tiết theo ngày (đỡ phải cuộn xuống)
  const [tab, setTab] = useState<"chart" | "table">("chart");
  const [err, setErr] = useErrToast();
  const [hover, setHover] = useState<number | null>(null);
  const load = useCallback(() => {
    setR(null);
    setErr("");
    staffCall<{ report: R }>(`/api/v1/ops/reports?from=${from}&to=${to}`)
      .then((x) => setR(x.report))
      .catch((e) => setErr(fail(e)));
  }, [from, to, fail]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm pick: chọn nhanh n ngày gần nhất
  const pick = (n: number) => {
    setRange(n);
    setFrom(iso(new Date(Date.now() - (n - 1) * 864e5)));
    setTo(iso(today));
  };

  const days = r?.days ?? [];
  // Hàm tot: tổng một cột
  const tot = (k: keyof Day) => days.reduce((a, d) => a + Number(d[k]), 0);
  const max = Math.max(
    1,
    ...days.map((d) =>
      Math.max(d.submitted, d.approved, d.rejected, d.needs_info),
    ),
  );
  // Hàm xlsx: tải báo cáo dạng Excel (bảng theo ngày và dòng tổng)
  const xlsx = () => {
    const keys: (keyof Day)[] = [
      "submitted",
      "approved",
      "rejected",
      "needs_info",
      "ekyc",
      "vneid",
      "loans",
      "cards",
      "savings",
      "tickets",
      "tickets_overdue",
      "holds",
    ];
    void downloadExcel(`DAIVI_bao-cao_${from}_${to}`, O.xlsxTitle, [
      { kind: "info", rows: [[O.period, `${dmy(from)} - ${dmy(to)}`]] },
      {
        kind: "table",
        cols: O.cols.map((h, i) => ({ h, w: i === 0 ? 16 : 13 })),
        rows: days.map((d) => [dmy(d.day), ...keys.map((k) => Number(d[k]))]),
        total: [O.total, ...keys.map((k) => tot(k))],
      },
    ]);
  };

  const ek = tot("ekyc"),
    vn = tot("vneid");
  const busy = useMemo(
    () =>
      [...days]
        .reverse()
        .filter(
          (d) =>
            d.submitted +
              d.approved +
              d.rejected +
              d.needs_info +
              d.loans +
              d.cards +
              d.savings +
              d.tickets +
              d.holds >
            0,
        ),
    [days],
  );
  const pg = usePage(busy, 10, r);

  return (
    <>
      <div className="pnl rp-bar">
        <div className="flt">
          {[7, 30, 90].map((n) => (
            <button
              key={n}
              className={range === n ? "on" : ""}
              onClick={() => pick(n)}
            >
              {O.ranges[n]}
            </button>
          ))}
        </div>
        <label className="rp-d">
          <span>{O.from}</span>
          <input
            type="date"
            value={from}
            max={to}
            onChange={(e) => {
              setRange(0);
              setFrom(e.target.value);
            }}
          />
        </label>
        <label className="rp-d">
          <span>{O.to}</span>
          <input
            type="date"
            value={to}
            min={from}
            max={iso(today)}
            onChange={(e) => {
              setRange(0);
              setTo(e.target.value);
            }}
          />
        </label>
        <span className="sp" />
        <button className="b s o" onClick={xlsx} disabled={!r}>
          <Icon n="bill" s={16} />
          {O.xlsx}
        </button>
      </div>
      {!r ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 360, borderRadius: 18 }}
        />
      ) : (
        <>
          <div className="rp-k">
            <div>
              <small>{O.k.submitted}</small>
              <b>{tot("submitted")}</b>
            </div>
            <div>
              <small>{O.k.approved}</small>
              <b style={{ color: "var(--ok)" }}>{tot("approved")}</b>
            </div>
            <div>
              <small>{O.k.rejected}</small>
              <b style={{ color: "var(--bad)" }}>{tot("rejected")}</b>
            </div>
            <div>
              <small>{O.k.rate}</small>
              <b>
                {r.approve_rate != null ? f.num(r.approve_rate, 1) + "%" : "—"}
              </b>
            </div>
            <div>
              <small>{O.k.avg}</small>
              <b>{r.avg_hours != null ? O.hours(r.avg_hours) : "—"}</b>
            </div>
            <div>
              <small>{O.k.unlock}</small>
              <b>{r.unlock_approved}</b>
            </div>
            <div>
              <small>{O.k.alerts}</small>
              <b style={{ color: r.alerts ? "var(--warn)" : undefined }}>
                {r.alerts}
              </b>
            </div>
            <div>
              <small>{O.k.loans}</small>
              <b>{tot("loans")}</b>
            </div>
            <div>
              <small>{O.k.cards}</small>
              <b>{tot("cards")}</b>
            </div>
            <div>
              <small>{O.k.savings}</small>
              <b>{tot("savings")}</b>
            </div>
            <div>
              <small>{O.k.tickets}</small>
              <b>{tot("tickets")}</b>
            </div>
            <div>
              <small>{O.k.late}</small>
              <b
                style={{
                  color: tot("tickets_overdue") ? "var(--bad)" : undefined,
                }}
              >
                {tot("tickets_overdue")}
              </b>
            </div>
            <div>
              <small>{O.k.holds}</small>
              <b>{tot("holds")}</b>
            </div>
          </div>
          <Tabs
            items={[
              ["chart", O.chart],
              ["table", O.table],
            ]}
            value={tab}
            onChange={setTab}
          />
          {tab === "chart" && (
            <div className="g2 rp-g">
              <div className="pnl">
                <h3>
                  {O.chart}
                  <span className="rp-lg">
                    {SERIES.map((s) => (
                      <span key={s.k}>
                        <i style={{ background: s.c }} />
                        {O.series[s.n]}
                      </span>
                    ))}
                  </span>
                </h3>
                {tot("submitted") + tot("approved") + tot("rejected") === 0 ? (
                  <div className="empty">{O.empty}</div>
                ) : (
                  <div className="rp-ch" onMouseLeave={() => setHover(null)}>
                    {days.map((d, i) => (
                      <div
                        key={d.day}
                        className={"rp-col" + (hover === i ? " on" : "")}
                        onMouseEnter={() => setHover(i)}
                      >
                        <div className="rp-bars">
                          {SERIES.map((s) => (
                            <i
                              key={s.k}
                              style={{
                                height: `${(Number(d[s.k]) / max) * 100}%`,
                                background: s.c,
                              }}
                            />
                          ))}
                        </div>
                        {(days.length <= 14 ||
                          i % Math.ceil(days.length / 10) === 0) && (
                          <small>{dmy(d.day).slice(0, 5)}</small>
                        )}
                        {hover === i && (
                          <div className="rp-tip">
                            <b>{dmy(d.day)}</b>
                            {SERIES.map((s) => (
                              <span key={s.k}>
                                <i style={{ background: s.c }} />
                                {O.series[s.n]}: {Number(d[s.k])}
                              </span>
                            ))}
                          </div>
                        )}
                      </div>
                    ))}
                  </div>
                )}
              </div>
              <div className="pnl">
                <h3>{O.method}</h3>
                <div className="rp-m">
                  {[
                    [O.ekyc, ek, "var(--pr)"],
                    [O.vneid, vn, "#D94A3D"],
                  ].map(([n, v, c]) => (
                    <div key={String(n)}>
                      <span>{n}</span>
                      <div className="rp-mb">
                        <i
                          style={{
                            width: `${ek + vn ? (Number(v) / (ek + vn)) * 100 : 0}%`,
                            background: String(c),
                          }}
                        />
                      </div>
                      <b>{String(v)}</b>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}
          {tab === "table" && (
            <div className="pnl">
              <h3>{O.table}</h3>
              <PageBox multi={pg.pages > 1} resetKey={r}>
                <div className="scroll">
                  <table className="tbl ro">
                    <thead>
                      <tr>
                        {O.cols.map((c, i) => (
                          <th key={i}>{c}</th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {pg.rows!.map((d) => (
                        <tr key={d.day}>
                          <td>{dmy(d.day)}</td>
                          <td>{d.submitted}</td>
                          <td>{d.approved}</td>
                          <td>{d.rejected}</td>
                          <td>{d.needs_info}</td>
                          <td>{d.ekyc}</td>
                          <td>{d.vneid}</td>
                          <td>{d.loans}</td>
                          <td>{d.cards}</td>
                          <td>{d.savings}</td>
                          <td>{d.tickets}</td>
                          <td>{d.tickets_overdue}</td>
                          <td>{d.holds}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </PageBox>
              <PageBar pg={pg} />
            </div>
          )}
        </>
      )}
    </>
  );
}
