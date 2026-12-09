"use client";
// KS-09: KSV xem danh sách Giao dịch viên và hiệu suất thẩm định (7 / 30 / 90 ngày). Bấm "Nhật ký" xem thao tác của GDV đó.
import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { staffCall } from "@/shared/auth/staff";
import { useO } from "@/shared/i18n/ops";
import Avatar from "@/shared/ui/Avatar";
import { Alert, PageBar, PageBox, useFmt, usePage } from "@/shared/ui/kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";

// Kiểu T: một GDV và số liệu
type T = {
  id: string;
  username: string;
  full_name: string;
  gender: string | null;
  status: string;
  last_login_at: string | null;
  online: boolean;
  reviewed: number;
  proposed: number;
  needs_info: number;
  rejected: number;
  overturned: number;
  avg_minutes: number | null;
  unlock_requests: number;
  tickets_closed: number;
  tickets_overdue: number;
  loans: number;
  cards: number;
  savings: number;
}; // KS-09 chốt 28/11

// Component SupTellers: trang theo dõi GDV
export default function SupTellers() {
  const O = useO().tl;
  return (
    <StaffShell need={["teller.monitor"]} title={O.title} sub={O.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: bảng GDV
function Body() {
  const o = useO();
  const O = o.tl;
  const f = useFmt();
  const { fail } = useStaff();
  const [days, setDays] = useState(30);
  const [rows, setRows] = useState<T[] | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => {
    setRows(null);
    staffCall<{ items: T[] }>("/api/v1/ops/tellers?days=" + days)
      .then((r) => setRows(r.items))
      .catch((e) => setErr(fail(e)));
  }, [days, fail]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm sum: tổng một cột
  const sum = (k: keyof T) =>
    (rows ?? []).reduce((a, r) => a + (Number(r[k]) || 0), 0);
  const max = Math.max(1, ...(rows ?? []).map((r) => r.reviewed));
  const pg = usePage(rows, 10, days);

  return (
    <div className="pnl">
      {err && <Alert>{err}</Alert>}
      <div className="flt" style={{ marginBottom: 14 }}>
        {[7, 30, 90].map((d) => (
          <button
            key={d}
            className={days === d ? "on" : ""}
            onClick={() => setDays(d)}
          >
            {O.days[d]}
          </button>
        ))}
      </div>
      {!rows ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 260, borderRadius: 12 }}
        />
      ) : rows.length === 0 ? (
        <div className="empty">{o.none}</div>
      ) : (
        <>
          <PageBox multi={pg.pages > 1} resetKey={days}>
            <div className="scroll">
              <table className="tbl ro tl-tbl">
                <thead>
                  <tr>
                    {O.cols.map((c, i) => (
                      <th key={i}>{c}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {pg.rows!.map((r) => (
                    <tr key={r.id}>
                      <td>
                        <div className="sx-person">
                          <Avatar
                            gender={r.gender}
                            size={34}
                            alt={r.full_name}
                          />
                          <div>
                            <b>
                              {r.full_name}
                              {r.status !== "ACTIVE" && (
                                <span
                                  className="tag e"
                                  style={{ marginLeft: 6 }}
                                >
                                  {o.cst[r.status] ?? r.status}
                                </span>
                              )}
                            </b>
                            <small>
                              {r.online ? (
                                <span style={{ color: "var(--ok)" }}>
                                  ● {O.online}
                                </span>
                              ) : r.last_login_at ? (
                                O.offline(f.dt(r.last_login_at))
                              ) : (
                                O.never
                              )}
                            </small>
                          </div>
                        </div>
                      </td>
                      <td>
                        <div className="tl-bar">
                          <b>{r.reviewed}</b>
                          <i
                            style={{ width: `${(r.reviewed / max) * 100}%` }}
                          />
                        </div>
                      </td>
                      <td>{r.proposed}</td>
                      <td>{r.needs_info}</td>
                      <td>{r.rejected}</td>
                      <td
                        style={{
                          color: r.overturned ? "var(--bad)" : undefined,
                        }}
                      >
                        {r.overturned}
                      </td>
                      <td>
                        {r.avg_minutes != null ? O.min(r.avg_minutes) : "—"}
                      </td>
                      <td>{r.unlock_requests}</td>
                      <td>
                        {r.tickets_closed}
                        {r.tickets_overdue > 0 && (
                          <small style={{ color: "var(--bad)" }}>
                            {O.late(r.tickets_overdue)}
                          </small>
                        )}
                      </td>
                      <td>
                        {r.loans} / {r.cards} / {r.savings}
                      </td>
                      <td style={{ textAlign: "right" }}>
                        <Link
                          className="b s o"
                          href={"/staff/supervision/teller-logs?staff=" + r.id}
                        >
                          {O.log}
                        </Link>
                      </td>
                    </tr>
                  ))}
                </tbody>
                <tfoot>
                  <tr>
                    <td>
                      <b>{O.total}</b>
                    </td>
                    <td>
                      <b>{sum("reviewed")}</b>
                    </td>
                    <td>{sum("proposed")}</td>
                    <td>{sum("needs_info")}</td>
                    <td>{sum("rejected")}</td>
                    <td>{sum("overturned")}</td>
                    <td />
                    <td>{sum("unlock_requests")}</td>
                    <td>{sum("tickets_closed")}</td>
                    <td>
                      {sum("loans")} / {sum("cards")} / {sum("savings")}
                    </td>
                    <td />
                  </tr>
                </tfoot>
              </table>
            </div>
          </PageBox>
          <PageBar pg={pg} />
          <p className="dw-note">{O.avgNote}</p>
        </>
      )}
    </div>
  );
}
