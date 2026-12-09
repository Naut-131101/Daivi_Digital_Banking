"use client";
// Trang tổng quan cổng nhân viên: nội dung theo quyền.
// - GDV: số hồ sơ theo trạng thái, hồ sơ chờ thẩm định mới nhất, lưu ý thẩm định
// - KSV: số hồ sơ chờ phê duyệt, hồ sơ mới nhất, lưu ý phê duyệt
// - Admin: số nhân viên theo trạng thái, số liệu tổng khách hàng / hồ sơ, hồ sơ xử lý chậm,
//   cảnh báo bảo mật 24 giờ, bảng tin nội bộ, lãi suất và tỷ giá đang niêm yết
// - Mọi nhân viên: bảng tin nội bộ (GDV, KSV chỉ xem tin gửi cho mình)
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import type { AppItem } from "@/shared/api/types";
import { staffCall } from "@/shared/auth/staff";
import { useT } from "@/shared/i18n";
import { useS } from "@/shared/i18n/staff";
import Icon, { type IconName } from "@/shared/ui/Icon";
import { useFmt } from "@/shared/ui/kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import {
  CustomerStats,
  NewsBoard,
  SecurityAlerts,
  SlowApps,
  type Stats,
} from "./DashWidgets";

// Kiểu StaffRow: một nhân viên (dùng để đếm)
type StaffRow = { id: string; status: string; locked_until?: string | null };
// Kiểu RateBoard: bảng lãi suất, tỷ giá rút gọn
type RateBoard = {
  deposits: { term_months: number; rate: number; change: number }[];
  fx: {
    currency: string;
    rate_date: string;
    central: number;
    buy: number;
    sell: number;
  }[];
  updated_at: string;
};

// Component StaffHome: trang tổng quan của nhân viên
export default function StaffHome() {
  const S = useS();
  return (
    <StaffShell title={S.menu.dash}>
      <Body />
    </StaffShell>
  );
}

// Component Body: các khối số liệu theo quyền
function Body() {
  const S = useS();
  const D = S.dash;
  const { t, locale } = useT();
  const f = useFmt();
  const router = useRouter();
  const { me, fail } = useStaff();
  const perms = me.permissions;
  const isSup = perms.includes("application.approve");
  const isTeller = perms.includes("application.review");
  const focus = isSup ? "WAITING_APPROVAL" : "PENDING_REVIEW";
  const appsPage = isSup ? "/staff/approvals" : "/staff/applications";

  const [apps, setApps] = useState<{
    items: AppItem[];
    counts: Record<string, number>;
  } | null>(null);
  const [staff, setStaffList] = useState<StaffRow[] | null>(null);
  const [rates, setRates] = useState<RateBoard | null>(null);
  const [stats, setStats] = useState<Stats | null>(null);
  // GD-03 (chốt 28/11): bảng điều khiển của GDV thêm số phiếu khiếu nại mới, chờ khách, quá hạn
  const [tk, setTk] = useState<Record<string, number> | null>(null);
  const canTicket = perms.includes("ticket.handle");
  const canStats = perms.includes("dashboard.stats");

  useEffect(() => {
    if (isTeller || isSup)
      staffCall<{ items: AppItem[]; counts: Record<string, number> }>(
        "/api/v1/ops/applications?status=" + focus,
      )
        .then(setApps)
        .catch(fail);
    if (perms.includes("staff.view"))
      staffCall<{ items: StaffRow[] }>("/api/v1/admin/staff")
        .then((r) => setStaffList(r.items))
        .catch(fail);
    if (perms.includes("rates.manage"))
      staffCall<RateBoard>("/api/v1/admin/rates").then(setRates).catch(fail);
    if (perms.includes("dashboard.stats"))
      staffCall<Stats>("/api/v1/admin/dashboard/stats")
        .then(setStats)
        .catch(fail);
    if (perms.includes("ticket.handle"))
      staffCall<{ counts: Record<string, number> }>(
        "/api/v1/ops/tickets?status=ACTIVE&page=1&size=1",
      )
        .then((r) => setTk(r.counts))
        .catch(fail);
  }, [focus, isTeller, isSup, perms, fail]);

  const now = new Date();
  const todayIso = new Date(now.getTime() - now.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 10);
  const c = apps?.counts ?? {};
  // Hàm go: tạo hàm chuyển sang trang href
  const go = (href: string) => (e: React.MouseEvent) => {
    e.preventDefault();
    router.push(href);
  };

  // Hàm tempLocked: nhân viên đang bị khóa tạm không
  const tempLocked = (s: StaffRow) =>
    !!s.locked_until && new Date(s.locked_until) > now;
  const st = staff
    ? {
        total: staff.length,
        active: staff.filter((s) => s.status === "ACTIVE" && !tempLocked(s))
          .length,
        pending: staff.filter((s) => s.status === "PENDING_ACTIVATE").length,
        locked: staff.filter((s) => s.status === "LOCKED" || tempLocked(s))
          .length,
      }
    : null;
  const fxToday = !!rates && rates.fx.every((x) => x.rate_date === todayIso);

  const todo: [IconName, string, string, boolean][] = [];
  if (isTeller && (c.PENDING_REVIEW ?? 0) > 0)
    todo.push([
      "bill",
      D.todoReview(c.PENDING_REVIEW),
      "/staff/applications",
      false,
    ]);
  if (isSup && (c.WAITING_APPROVAL ?? 0) > 0)
    todo.push([
      "check",
      D.todoApprove(c.WAITING_APPROVAL),
      "/staff/approvals",
      false,
    ]);
  if (st && st.locked > 0)
    todo.push([
      "lock",
      D.todoLocked(st.locked),
      "/staff/admin/employees",
      false,
    ]);
  if (st && st.pending > 0)
    todo.push([
      "user",
      D.todoPending(st.pending),
      "/staff/admin/employees",
      false,
    ]);
  if (tk && (tk.OPEN ?? 0) > 0)
    todo.push(["chat", D.todoTicketNew(tk.OPEN), "/staff/complaints", false]);
  if (tk && (tk.OVERDUE ?? 0) > 0)
    todo.push([
      "alert",
      D.todoTicketLate(tk.OVERDUE),
      "/staff/complaints",
      true,
    ]);
  if (isTeller && (c.NEEDS_INFO ?? 0) > 0)
    todo.push([
      "clock",
      D.todoNeeds(c.NEEDS_INFO),
      "/staff/applications",
      false,
    ]);
  if (rates && !fxToday)
    todo.push(["coins", D.todoRates, "/staff/admin/rates", false]);

  const role = me.staff.role;
  const kpiApps: [string, IconName, string][] = isSup
    ? [
        ["WAITING_APPROVAL", "check", "w"],
        ["PENDING_REVIEW", "clock", ""],
        ["APPROVED", "check", "s"],
        ["REJECTED", "close", "e"],
      ]
    : [
        ["PENDING_REVIEW", "bill", "w"],
        ["NEEDS_INFO", "clock", ""],
        ["WAITING_APPROVAL", "check", ""],
        ["APPROVED", "check", "s"],
      ];

  return (
    <>
      <div className="hello">
        <div>
          <h2>{S.hello(me.staff.full_name)}</h2>
        </div>
        <div className="meta">
          <b>{t.ui.staff.roles[role] ?? role}</b>
        </div>
      </div>

      {(isTeller || isSup) && (
        <div className="kpi">
          {kpiApps.map(([k, ic, tone]) => (
            <a key={k} href={appsPage} onClick={go(appsPage)}>
              <i className={tone}>
                <Icon n={ic} s={20} />
              </i>
              <div>
                <small>{D.k[k]}</small>
                <b>{apps ? (c[k] ?? 0) : "·"}</b>
              </div>
            </a>
          ))}
        </div>
      )}
      {canTicket && (
        <div className="kpi">
          {(
            [
              ["OPEN", "chat", "w"],
              ["WAITING_CUSTOMER", "clock", ""],
              ["OVERDUE", "alert", "e"],
              ["MINE", "user", "s"],
            ] as [string, IconName, string][]
          ).map(([k, ic, tone]) => (
            <a
              key={k}
              href="/staff/complaints"
              onClick={go("/staff/complaints")}
            >
              <i className={tone}>
                <Icon n={ic} s={20} />
              </i>
              <div>
                <small>{D.tkK[k]}</small>
                <b>{tk ? (tk[k] ?? 0) : "·"}</b>
              </div>
            </a>
          ))}
        </div>
      )}
      {st && (
        <div className="kpi">
          {(
            [
              [D.staffTotal, st.total, "user", ""],
              [D.staffActive, st.active, "check", "s"],
              [D.staffPending, st.pending, "clock", "w"],
              [D.staffLocked, st.locked, "lock", "e"],
            ] as [string, number, IconName, string][]
          ).map(([l, n, ic, tone]) => (
            <a
              key={l}
              href="/staff/admin/employees"
              onClick={go("/staff/admin/employees")}
            >
              <i className={tone}>
                <Icon n={ic} s={20} />
              </i>
              <div>
                <small>{l}</small>
                <b>{n}</b>
              </div>
            </a>
          ))}
        </div>
      )}

      <div className="g2">
        <div className="stk">
          {(isTeller || isSup) && (
            <div className="pnl">
              <h3>
                {D.recent}
                <a href={appsPage} onClick={go(appsPage)}>
                  {D.all}
                </a>
              </h3>
              {!apps ? (
                <span
                  className="dv-sk"
                  style={{ width: "100%", height: 140, borderRadius: 12 }}
                />
              ) : apps.items.length === 0 ? (
                <div className="empty">{t.ui.staff.none}</div>
              ) : (
                <div className="scroll">
                  <table className="tbl">
                    <thead>
                      <tr>
                        {t.ui.staff.cols.map((x, i) => (
                          <th key={i}>{x}</th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {apps.items.slice(0, 5).map((a) => (
                        <tr
                          key={a.id}
                          onClick={() => router.push(appsPage + "?id=" + a.id)}
                        >
                          <td>
                            <b>{a.code}</b>
                          </td>
                          <td>{a.full_name}</td>
                          <td>{a.id_number}</td>
                          <td>
                            {a.method === "VNEID"
                              ? "VNeID"
                              : `eKYC ${Math.round(a.face_match ?? 0)}%`}
                          </td>
                          <td>{f.dt(a.submitted_at)}</td>
                          <td>
                            <span className="lk">{D.open}</span>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          )}
          {canStats && <CustomerStats s={stats} />}
          {canStats && <SlowApps s={stats} />}
          {rates && (
            <div className="pnl">
              <h3>
                {D.ratesTitle}
                <a href="/staff/admin/rates" onClick={go("/staff/admin/rates")}>
                  {S.rt.edit}
                </a>
              </h3>
              <div className="rt" style={{ marginBottom: 14 }}>
                {rates.deposits.slice(0, 6).map((d) => (
                  <div key={d.term_months}>
                    <small>{D.term(d.term_months)}</small>
                    <b>{f.num(d.rate, 2)}%</b>
                  </div>
                ))}
              </div>
              <div className="scroll">
                <table className="tbl ro">
                  <thead>
                    <tr>
                      <th>{S.rt.cur}</th>
                      <th className="num">{S.rt.central}</th>
                      <th className="num">{S.rt.buy}</th>
                      <th className="num">{S.rt.sell}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {rates.fx.map((x) => (
                      <tr key={x.currency}>
                        <td>
                          <b>{x.currency}</b>
                          <small>
                            {x.rate_date.split("-").reverse().join("/")}
                          </small>
                        </td>
                        <td className="num">{f.num(x.central, 2)}</td>
                        <td className="num">{f.num(x.buy, 2)}</td>
                        <td className="num">{f.num(x.sell, 2)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <p style={{ color: "var(--mu)", fontSize: 12, marginTop: 10 }}>
                {D.ratesUpdated(f.dt(rates.updated_at))}
              </p>
            </div>
          )}
        </div>

        <div className="stk">
          <div className="pnl">
            <h3>{D.todo}</h3>
            {todo.length === 0 ? (
              <ul className="todo">
                <li>
                  <span>
                    <i className="s">
                      <Icon n="check" s={16} />
                    </i>
                    {D.todoNone}
                  </span>
                </li>
              </ul>
            ) : (
              <ul className="todo">
                {todo.map(([ic, label, href]) => (
                  <li key={label}>
                    <a href={href} onClick={go(href)}>
                      <i>
                        <Icon n={ic} s={16} />
                      </i>
                      {label}
                      <Icon n="chev" s={16} />
                    </a>
                  </li>
                ))}
              </ul>
            )}
          </div>
          {perms.includes("audit.view") && <SecurityAlerts />}
          <NewsBoard admin={perms.includes("announcement.manage")} />
        </div>
      </div>
    </>
  );
}
