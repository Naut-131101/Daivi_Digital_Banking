"use client";
// Trang Tổng quan của nhân viên (chốt 10/12): mỗi khung là một mục trên menu, người dùng tự chọn khung và thứ tự.
// GDV: Hồ sơ đã xử lý, Thẩm định hồ sơ, Khiếu nại, Đề xuất điều chỉnh.
// KSV: Báo cáo tổng hợp, Hồ sơ đã xử lý, Hàng chờ phê duyệt, Cảnh báo bất thường, Sổ cái, Giao dịch viên, Nhật ký GDV.
// Admin: Nhân viên, Phiên đăng nhập, Nhật ký hệ thống, Lãi suất & tỷ giá, Quỹ và NAV.
import { type ReactNode, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { staffCall } from "@/shared/auth/staff";
import { useStaff } from "@/features/staff/layout/StaffShell";
import { useS } from "@/shared/i18n/staff";
import { useO } from "@/shared/i18n/ops";
import { useR } from "@/shared/i18n/req";
import { useL } from "@/shared/i18n/ledger";
import { useT } from "@/shared/i18n";
import { useFmt } from "@/shared/ui/kit";

// Hàm useLoad: gọi API một lần khi mở trang, lỗi thì báo qua fail của khung nhân viên
function useLoad<T>(path: string) {
  const { fail } = useStaff();
  const [d, setD] = useState<T | null>(null);
  useEffect(() => {
    staffCall<T>(path).then(setD).catch(fail);
  }, [path, fail]);
  return d;
}

// Hàm hôm nay theo giờ máy (yyyy-mm-dd)
function today(addDays = 0) {
  const d = new Date(Date.now() + addDays * 86400000);
  return new Date(d.getTime() - d.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 10);
}

// Component Box: một khung trên trang Tổng quan (tiêu đề + nút "Xem tất cả" mở trang của mục đó)
function Box({
  title,
  href,
  span,
  children,
}: {
  title: string;
  href: string;
  span?: 2 | 3 | "h";
  children: ReactNode;
}) {
  const router = useRouter();
  const D = useS().dash;
  return (
    <div className={"pnl db-box" + (span ? " s" + span : "")}>
      <h3>
        {title}
        <a
          href={href}
          onClick={(e) => {
            e.preventDefault();
            router.push(href);
          }}
        >
          {D.all}
        </a>
      </h3>
      {children}
    </div>
  );
}

// Component Wait / Empty: lúc đang tải và lúc không có dữ liệu
const Wait = () => (
  <span
    className="dv-sk"
    style={{ width: "100%", height: 120, borderRadius: 12 }}
  />
);
function Empty({ text }: { text?: string }) {
  const { t } = useT();
  return <div className="empty">{text ?? t.ui.staff.none}</div>;
}

// Component Row: một dòng "nhãn ..... giá trị"
const Row = ({ l, v, tone }: { l: string; v: ReactNode; tone?: string }) => (
  <div className="dw-st">
    <span>{l}</span>
    <b className={tone}>{v}</b>
  </div>
);

// ---------- Hồ sơ đã xử lý (GDV, KSV) ----------
type Rev = {
  kind: string;
  code: string;
  full_name: string;
  decision: string;
  decided_at: string;
};
function MyReviews() {
  const S = useS();
  const O = useO().mr;
  const f = useFmt();
  const d = useLoad<{ items: Rev[]; total: number }>(
    "/api/v1/ops/my-reviews?page=1&size=5",
  );
  return (
    <Box title={S.menu.mine} href="/staff/processed">
      {!d ? (
        <Wait />
      ) : d.items.length === 0 ? (
        <Empty />
      ) : (
        <ul className="db-list">
          {d.items.map((x, i) => (
            <li key={i}>
              <div>
                <b>
                  {O.kinds[x.kind] ?? x.kind} · {x.full_name}
                </b>
                <small>
                  {x.code} · {f.dt(x.decided_at)}
                </small>
              </div>
              <span className="tag">{O.dec[x.decision] ?? x.decision}</span>
            </li>
          ))}
        </ul>
      )}
    </Box>
  );
}

// ---------- Thẩm định hồ sơ (GDV) ----------
type App = {
  id: string;
  code: string;
  full_name: string;
  id_number: string;
  method: string;
  submitted_at: string;
};
function PendingApps() {
  const S = useS();
  const { t } = useT();
  const f = useFmt();
  const router = useRouter();
  const d = useLoad<{ items: App[] }>(
    "/api/v1/ops/applications?status=PENDING_REVIEW",
  );
  return (
    <Box title={S.menu.apps} href="/staff/applications" span={2}>
      {!d ? (
        <Wait />
      ) : d.items.length === 0 ? (
        <Empty />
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
              {d.items.slice(0, 5).map((a) => (
                <tr
                  key={a.id}
                  onClick={() => router.push("/staff/applications?id=" + a.id)}
                >
                  <td>
                    <b>{a.code}</b>
                  </td>
                  <td>{a.full_name}</td>
                  <td>{a.id_number}</td>
                  <td>{a.method === "VNEID" ? "VNeID" : "eKYC"}</td>
                  <td>{f.dt(a.submitted_at)}</td>
                  <td>
                    <span className="lk">{S.dash.open}</span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Box>
  );
}

// ---------- Khiếu nại, tra soát (GDV) ----------
type Tk = {
  id: number;
  code: string;
  customer_name?: string;
  subject: string;
  status: string;
  due_at: string;
};
function Tickets() {
  const S = useS();
  const R = useR();
  const f = useFmt();
  const d = useLoad<{ items: Tk[] }>(
    "/api/v1/ops/tickets?status=ACTIVE&mine=0&page=1&size=5",
  );
  return (
    <Box title={S.menu.tickets} href="/staff/complaints" span={2}>
      {!d ? (
        <Wait />
      ) : d.items.length === 0 ? (
        <Empty text={R.gs.none} />
      ) : (
        <ul className="db-list">
          {d.items.map((x) => (
            <li key={x.id}>
              <div>
                <b>
                  {x.code} · {x.customer_name ?? "—"}
                </b>
                <small>
                  {x.subject} · {f.dt(x.due_at)}
                </small>
              </div>
              <span className={"tag " + (x.status === "OVERDUE" ? "e" : "w")}>
                {R.tk.st[x.status] ?? x.status}
              </span>
            </li>
          ))}
        </ul>
      )}
    </Box>
  );
}

// ---------- Đề xuất điều chỉnh (GDV) ----------
type Adj = {
  id: number;
  code: string;
  account_no: string;
  holder_name: string;
  direction: string;
  amount: number;
  reason: string;
  status: string;
  created_at: string;
};
function Adjustments() {
  const S = useS();
  const X = useL();
  const f = useFmt();
  const d = useLoad<{ items: Adj[] }>(
    "/api/v1/ops/adjustments?status=&page=1&size=5",
  );
  const tone = (s: string) =>
    s === "APPROVED"
      ? "s"
      : s === "REJECTED"
        ? "e"
        : s === "PENDING"
          ? "w"
          : "";
  // Cột hẹp bên phải: hiện dạng danh sách (mã · số tiền, khách, trạng thái)
  return (
    <Box title={S.menu.adjustReq} href="/staff/adjustments">
      {!d ? (
        <Wait />
      ) : d.items.length === 0 ? (
        <Empty text={X.ad.none} />
      ) : (
        <ul className="db-list">
          {d.items.map((a) => (
            <li key={a.id}>
              <div>
                <b>
                  {a.code} · {a.direction === "CREDIT" ? "+" : "−"}
                  {f.money(a.amount)}
                </b>
                <small>
                  {a.holder_name} · {f.dt(a.created_at)}
                </small>
              </div>
              <span className={"tag " + tone(a.status)}>
                {X.st[a.status] ?? a.status}
              </span>
            </li>
          ))}
        </ul>
      )}
    </Box>
  );
}

// ---------- Báo cáo tổng hợp (KSV): hồ sơ 7 ngày qua ----------
type Day = {
  day: string;
  submitted: number;
  approved: number;
  rejected: number;
};
function Report() {
  const S = useS();
  const O = useO().rp;
  const f = useFmt();
  const d = useLoad<{ report: { days: Day[] } }>(
    `/api/v1/ops/reports?from=${today(-6)}&to=${today()}`,
  );
  const days = d?.report.days ?? [];
  const max = Math.max(1, ...days.map((x) => x.submitted));
  return (
    <Box title={S.menu.reports} href="/staff/supervision/reports" span={3}>
      {!d ? (
        <Wait />
      ) : (
        <div className="db-chart">
          <div className="db-bars">
            {days.map((x) => (
              <div key={x.day} title={`${f.date(x.day)}: ${x.submitted}`}>
                <em>{x.submitted}</em>
                <i style={{ height: `${(x.submitted / max) * 100}%` }} />
                <i
                  className="ok"
                  style={{ height: `${(x.approved / max) * 100}%` }}
                />
                <small>{x.day.slice(8, 10) + "/" + x.day.slice(5, 7)}</small>
              </div>
            ))}
          </div>
          <div className="db-legend">
            <span>
              <i /> {O.series.submitted}
            </span>
            <span>
              <i className="ok" /> {O.series.approved}
            </span>
          </div>
        </div>
      )}
    </Box>
  );
}

// ---------- Hàng chờ phê duyệt (KSV) ----------
type Q = {
  kind: string;
  id: string;
  code: string;
  customer: string;
  summary: string;
  created_at: string;
};
function Queue() {
  const S = useS();
  const Qt = useR().q;
  const f = useFmt();
  const d = useLoad<{ items: Q[]; all: number }>(
    "/api/v1/ops/approvals?kind=&sort=oldest&q=&page=1&size=5",
  );
  return (
    <Box title={S.menu.queue} href="/staff/queue" span={2}>
      {!d ? (
        <Wait />
      ) : d.items.length === 0 ? (
        <Empty text={Qt.none} />
      ) : (
        <div className="scroll">
          <table className="tbl ro">
            <tbody>
              {d.items.map((x) => (
                <tr key={x.kind + x.id}>
                  <td>
                    <span className="tag b">{Qt.kinds[x.kind] ?? x.kind}</span>
                  </td>
                  <td>
                    <b>{x.customer || "—"}</b>
                    <small style={{ display: "block", color: "var(--mu)" }}>
                      {x.code}
                    </small>
                  </td>
                  <td>{x.summary}</td>
                  <td>{f.dt(x.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Box>
  );
}

// ---------- Cảnh báo bất thường (KSV): lệnh tạm giữ chờ xử lý ----------
type Hold = {
  transfer_id: string;
  customer_name: string;
  amount: number;
  to_name: string;
  created_at: string;
};
function Holds() {
  const S = useS();
  const O = useO().al;
  const f = useFmt();
  const d = useLoad<{ items: Hold[] }>("/api/v1/ops/holds?status=PENDING");
  return (
    <Box title={S.menu.alerts} href="/staff/supervision/alerts" span="h">
      {!d ? (
        <Wait />
      ) : d.items.length === 0 ? (
        <Empty text={O.noHold} />
      ) : (
        <ul className="db-list">
          {d.items.slice(0, 5).map((x) => (
            <li key={x.transfer_id}>
              <div>
                <b>{x.customer_name}</b>
                <small>
                  → {x.to_name} · {f.dt(x.created_at)}
                </small>
              </div>
              <span className="tag e">{f.money(x.amount)}</span>
            </li>
          ))}
        </ul>
      )}
    </Box>
  );
}

// ---------- Sổ cái, đối soát (KSV): số liệu hôm nay ----------
type Ledger = {
  total_debit: number;
  total_credit: number;
  issues: number;
  closing: unknown;
  recon_pending: unknown[];
};
function LedgerBox() {
  const S = useS();
  const L = useL().lg;
  const f = useFmt();
  const d = useLoad<Ledger>(
    `/api/v1/ops/ledger?date=${today()}&gl=&q=&page=1&size=1`,
  );
  const diff = d ? d.total_debit - d.total_credit : 0;
  return (
    <Box title={S.menu.ledger} href="/staff/ledger" span="h">
      {!d ? (
        <Wait />
      ) : (
        <div className="db-rows">
          <Row l={L.tDebit} v={f.money(d.total_debit)} />
          <Row l={L.tCredit} v={f.money(d.total_credit)} />
          <Row
            l={L.diff}
            v={f.money(diff)}
            tone={diff === 0 && !d.issues ? "ok" : "bad"}
          />
          <Row
            l={L.status}
            v={d.closing ? L.ok : L.notClosed}
            tone={d.closing ? "ok" : ""}
          />
        </div>
      )}
    </Box>
  );
}

// ---------- Giao dịch viên (KSV): 7 ngày qua ----------
type Teller = {
  id: string;
  full_name: string;
  online: boolean;
  reviewed: number;
  proposed: number;
  avg_minutes: number;
  tickets_closed: number;
};
function Tellers() {
  const S = useS();
  const O = useO().tl;
  const f = useFmt();
  const d = useLoad<{ items: Teller[] }>("/api/v1/ops/tellers?days=7");
  return (
    <Box title={S.menu.tellers} href="/staff/supervision/tellers" span={3}>
      {!d ? (
        <Wait />
      ) : d.items.length === 0 ? (
        <Empty />
      ) : (
        <div className="scroll">
          <table className="tbl ro">
            <thead>
              <tr>
                <th>{O.cols[0]}</th>
                <th className="num">{O.cols[1]}</th>
                <th className="num">{O.cols[2]}</th>
                <th className="num">{O.cols[6]}</th>
              </tr>
            </thead>
            <tbody>
              {d.items.slice(0, 5).map((x) => (
                <tr key={x.id}>
                  <td>
                    <b>{x.full_name}</b>
                    <small
                      style={{
                        display: "block",
                        color: x.online ? "var(--ok)" : "var(--mu)",
                      }}
                    >
                      {x.online ? O.online : "—"}
                    </small>
                  </td>
                  <td className="num">{x.reviewed}</td>
                  <td className="num">{x.proposed}</td>
                  <td className="num">
                    {x.avg_minutes ? f.num(x.avg_minutes) + "′" : "—"}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Box>
  );
}

// ---------- Nhật ký (GDV cho KSV, hệ thống cho Admin) ----------
type Log = {
  id: number;
  actor_name: string;
  action: string;
  ip: string;
  created_at: string;
};
function Logs({ admin }: { admin?: boolean }) {
  const S = useS();
  const A = S.au;
  const f = useFmt();
  const d = useLoad<{ items: Log[] }>(
    admin
      ? "/api/v1/admin/audit-logs?page=1&size=5"
      : "/api/v1/ops/teller-logs?page=1&size=5&staff_id=&q=",
  );
  return (
    <Box
      title={admin ? S.menu.audit : S.menu.tellerLog}
      href={
        admin ? "/staff/admin/audit-logs" : "/staff/supervision/teller-logs"
      }
      span={3}
    >
      {!d ? (
        <Wait />
      ) : d.items.length === 0 ? (
        <Empty />
      ) : (
        <div className="scroll">
          <table className="tbl ro">
            <tbody>
              {d.items.map((x) => (
                <tr key={x.id}>
                  <td style={{ whiteSpace: "nowrap" }}>{f.dt(x.created_at)}</td>
                  <td>
                    <b>{x.actor_name}</b>
                  </td>
                  <td>
                    <span className="tag">
                      {A.actions[x.action] ?? x.action}
                    </span>
                  </td>
                  <td style={{ color: "var(--mu)" }}>{x.ip}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Box>
  );
}

// ---------- Nhân viên (Admin) ----------
type Staff = {
  id: string;
  full_name: string;
  username: string;
  role: string;
  status: string;
  employee_code: string;
  last_login_at: string | null;
};
function StaffBox() {
  const S = useS();
  const St = S.st;
  const f = useFmt();
  const d = useLoad<{ items: Staff[] }>("/api/v1/admin/staff");
  const tone = (s: string) =>
    s === "ACTIVE" ? "s" : s === "LOCKED" ? "e" : "w";
  // Thấy luôn tên vài nhân viên, muốn xem hết thì bấm "Xem tất cả" sang trang Nhân viên
  return (
    <Box title={S.menu.staff} href="/staff/admin/employees" span={3}>
      {!d ? (
        <Wait />
      ) : d.items.length === 0 ? (
        <Empty />
      ) : (
        <div className="scroll">
          <table className="tbl ro">
            <tbody>
              {d.items.slice(0, 5).map((x) => (
                <tr key={x.id}>
                  <td>
                    <b>{x.full_name}</b>
                    <small style={{ display: "block", color: "var(--mu)" }}>
                      {x.employee_code}
                    </small>
                  </td>
                  <td>{x.username}</td>
                  <td>{St.role[x.role] ?? x.role}</td>
                  <td>
                    <span className={"tag " + tone(x.status)}>
                      {St.status[x.status] ?? x.status}
                    </span>
                  </td>
                  <td style={{ color: "var(--mu)" }}>
                    {x.last_login_at ? f.dt(x.last_login_at) : "—"}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Box>
  );
}

// ---------- Phiên đăng nhập (Admin) ----------
type Ses = {
  id: string;
  full_name: string;
  role: string;
  ip: string;
  last_active_at: string;
  current: boolean;
};
function Sessions() {
  const S = useS();
  const { t } = useT();
  const f = useFmt();
  const d = useLoad<{ items: Ses[] }>("/api/v1/admin/sessions");
  return (
    <Box title={S.menu.sessions} href="/staff/admin/sessions" span={3}>
      {!d ? (
        <Wait />
      ) : d.items.length === 0 ? (
        <Empty />
      ) : (
        <div className="scroll">
          <table className="tbl ro">
            <tbody>
              {d.items.slice(0, 5).map((x) => (
                <tr key={x.id}>
                  <td>
                    <b>{x.full_name}</b>
                    <small style={{ display: "block", color: "var(--mu)" }}>
                      {t.ui.staff.roles[x.role] ?? x.role}
                    </small>
                  </td>
                  <td style={{ color: "var(--mu)" }}>{x.ip}</td>
                  <td>{f.dt(x.last_active_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Box>
  );
}

// ---------- Lãi suất & tỷ giá (Admin) ----------
type Rates = {
  deposits: { term_months: number; rate: number }[];
  fx: { currency: string; buy: number; sell: number }[];
  fx_updated_at: string;
};
function RatesBox() {
  const S = useS();
  const R = S.rt;
  const f = useFmt();
  const d = useLoad<Rates>("/api/v1/admin/rates");
  // Rộng hết hàng: các kỳ hạn tiền gửi và các ngoại tệ xếp thành ô nhỏ
  return (
    <Box title={S.menu.rates} href="/staff/admin/rates" span={3}>
      {!d ? (
        <Wait />
      ) : (
        <>
          <div className="db-cells">
            {d.deposits.map((x) => (
              <div key={x.term_months}>
                <small>{R.months(x.term_months)}</small>
                <b>{f.num(x.rate, 2)}%</b>
              </div>
            ))}
          </div>
          <div className="db-cells" style={{ marginTop: 10 }}>
            {d.fx.map((x) => (
              <div key={x.currency}>
                <small>{x.currency}</small>
                <b>{f.num(x.buy)}</b>
                <span>{f.num(x.sell)}</span>
              </div>
            ))}
          </div>
        </>
      )}
    </Box>
  );
}

// ---------- Quỹ và NAV (Admin) ----------
type Fund = {
  code: string;
  name: string;
  last_nav: number;
  last_nav_date: string;
  pending_orders: number;
};
function Funds() {
  const S = useS();
  const f = useFmt();
  const d = useLoad<{ items: Fund[] }>("/api/v1/admin/funds");
  return (
    <Box title={S.menu.funds} href="/staff/admin/funds" span={3}>
      {!d ? (
        <Wait />
      ) : (
        <div className="db-funds">
          {d.items.map((x) => (
            <div key={x.code}>
              <small>{x.name.replace(/^Quỹ (Đầu tư )?/, "")}</small>
              <b>{f.num(x.last_nav, 2)}</b>
              <span>
                {f.date(x.last_nav_date)}
                {x.pending_orders ? ` · ${x.pending_orders} ⏳` : ""}
              </span>
            </div>
          ))}
        </div>
      )}
    </Box>
  );
}

// Component DashBoards: chọn bộ khung theo vai trò, đúng thứ tự người dùng đã chọn
export default function DashBoards() {
  const { me } = useStaff();
  const role = me.staff.role;
  return (
    <div className="db-grid">
      {/* Thứ tự và độ rộng theo người dùng chọn (10/12): rộng = 2/3 trái, hẹp = 1/3 phải, h = nửa hàng, full = cả hàng */}
      {role === "ADMIN" ? (
        <>
          <RatesBox />
          <Funds />
          <StaffBox />
          <Sessions />
          <Logs admin />
        </>
      ) : role === "SUPERVISOR" ? (
        <>
          <Report />
          <Queue />
          <MyReviews />
          <LedgerBox />
          <Holds />
          <Tellers />
          <Logs />
        </>
      ) : (
        <>
          <PendingApps />
          <MyReviews />
          <Tickets />
          <Adjustments />
        </>
      )}
    </div>
  );
}
