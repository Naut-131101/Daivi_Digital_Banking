"use client";
// Nhật ký hệ thống (Admin): ai đăng nhập, tạo / khóa nhân viên, đổi quyền, đổi lãi suất và tỷ giá.
// Gọi GET /api/v1/admin/audit-logs?group=&q=&from=&to=&page=&size=10 (chia trang ở backend). Chỉ xem, không sửa, không xóa.
// Chốt 28/11 (AD-10): thêm lọc theo khoảng ngày và nút Xuất Excel đúng các bản ghi theo bộ lọc đang chọn.
import { useEffect, useState } from "react";
import { staffCall } from "@/shared/auth/staff";
import { downloadExcel } from "@/shared/lib/excel";
import { useS } from "@/shared/i18n/staff";
import Icon from "@/shared/ui/Icon";
import { Pager, useFmt, useErrToast } from "@/shared/ui/kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";

// Kiểu Row: một dòng nhật ký
type Row = {
  id: number;
  actor: string | null;
  actor_name: string | null;
  action: string;
  target: string | null;
  detail: Record<string, unknown> | unknown[] | null;
  ip: string | null;
  device: string | null;
  created_at: string;
};
// Kiểu Page: một trang kết quả nhật ký
type Page = {
  items: Row[];
  page: number;
  size: number;
  total: number;
  total_pages: number;
};
const SIZE = 10;

// Component AdminAudit: trang nhật ký hệ thống của Admin
export default function AdminAudit() {
  const S = useS();
  return (
    <StaffShell need={["audit.view"]} title={S.au.title} sub={S.au.sub}>
      <Body />
    </StaffShell>
  );
}

/** Hàm browser: rút gọn User-Agent thành tên trình duyệt / công cụ */
function browser(ua: string | null) {
  if (!ua) return "";
  if (ua.includes("Postman")) return "Postman";
  if (ua.includes("Edg/")) return "Edge";
  if (ua.includes("Chrome/")) return "Chrome";
  if (ua.includes("Firefox/")) return "Firefox";
  if (ua.includes("Safari/")) return "Safari";
  return ua.slice(0, 20);
}

// Component Body: bộ lọc và bảng nhật ký
function Body() {
  const SS = useS();
  const A = SS.au;
  const f = useFmt();
  const { fail } = useStaff();
  const [group, setGroup] = useState("");
  const [q, setQ] = useState("");
  const [kw, setKw] = useState("");
  const [page, setPage] = useState(1);
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [busy, setBusy] = useState(false);
  const [data, setData] = useState<Page | null>(null);
  const [err, setErr] = useErrToast();

  // Gõ tìm kiếm xong 0,4 giây mới gọi API
  useEffect(() => {
    const id = setTimeout(() => {
      setKw(q.trim());
      setPage(1);
    }, 400);
    return () => clearTimeout(id);
  }, [q]);
  useEffect(() => {
    setData(null);
    setErr("");
    const qs = new URLSearchParams({
      group,
      q: kw,
      from,
      to,
      page: String(page),
      size: String(SIZE),
    });
    staffCall<Page>("/api/v1/admin/audit-logs?" + qs)
      .then(setData)
      .catch((e) => {
        setErr(fail(e));
        setData({ items: [], page: 1, size: SIZE, total: 0, total_pages: 1 });
      });
  }, [group, kw, from, to, page, fail]);
  // Hàm exportXlsx: xuất Excel theo đúng bộ lọc đang chọn (backend ghi nhật ký AUDIT_EXPORT)
  const exportXlsx = async () => {
    setBusy(true);
    setErr("");
    const qs = new URLSearchParams({ group, q: kw, from, to, format: "json" });
    try {
      const x = await staffCall<{ cols: string[]; rows: string[][] }>(
        "/api/v1/admin/audit-logs/export?" + qs,
      );
      const w = [22, 20, 24, 26, 20, 46, 18, 30];
      await downloadExcel(
        `nhat-ky-he-thong${from ? "-" + from : ""}${to ? "-" + to : ""}`,
        A.xTitle,
        [
          ...(from || to
            ? [
                {
                  kind: "info" as const,
                  rows: [[A.xPeriod, `${from || "…"} - ${to || "…"}`]] as [
                    string,
                    string,
                  ][],
                },
              ]
            : []),
          {
            kind: "table",
            cols: x.cols.map((h, i) => ({ h, w: w[i] ?? 20 })),
            rows: x.rows,
          },
        ],
      );
    } catch (e) {
      setErr(fail(e));
    } finally {
      setBusy(false);
    }
  };

  // Chi tiết của từng loại hành động, viết thành 1 dòng dễ đọc
  const detail = (r: Row) => {
    const d = (r.detail ?? {}) as Record<string, unknown>;
    switch (r.action) {
      case "LOGIN_FAILED":
      case "LOGIN_BLOCKED":
        return A.tried(String(d.username ?? ""));
      case "STAFF_CREATE":
        return `${r.target} · ${A.roles[String(d.role)] ?? d.role} · ${d.full_name ?? ""}`;
      case "ANNOUNCE_CREATE":
      case "ANNOUNCE_DELETE":
        return (
          String(d.title ?? "") +
          (d.audience
            ? ` · ${SS.dash.aud[String(d.audience)] ?? d.audience}`
            : "")
        );
      case "CONFIG_UPDATE":
        return Object.entries(
          (d.changes ?? {}) as Record<string, [number, number]>,
        )
          .map(([k, v]) => `${k}: ${v[0]} → ${v[1]}`)
          .join(", ");
      case "STAFF_RESET_PASSWORD":
      case "STAFF_RESET_PIN":
        return String(d.username ?? "");
      case "SESSION_REVOKE":
        return d.reason ? `${A.reason}: ${d.reason}` : "";
      case "AUDIT_EXPORT":
        return A.exported(Number(d.rows ?? 0));
      case "STAFF_LOCK":
      case "STAFF_UNLOCK":
        return `${r.target} · ${A.reason}: ${d.reason ?? ""}`;
      case "RBAC_UPDATE":
        return (
          `${A.roles[r.target ?? ""] ?? r.target}: ` +
          Object.entries(d)
            .map(([k, v]) => `${k} ${v ? A.on : A.off}`)
            .join(", ")
        );
      case "RATES_DEPOSIT_UPDATE":
        return (r.detail as { term_months: number; rate: number }[])
          .map((x) => `${x.term_months}${A.m}: ${f.num(x.rate, 2)}%`)
          .join(" · ");
      case "RATES_CENTRAL_UPDATE":
        return (r.detail as { currency: string; central: number }[])
          .map((x) => `${x.currency} ${f.num(x.central, 2)}`)
          .join(" · ");
      case "RATES_SPREAD_UPDATE":
        return (
          r.detail as { currency: string; buy_pct: number; sell_pct: number }[]
        )
          .map(
            (x) =>
              `${x.currency} ${f.num(x.buy_pct, 3)}/${f.num(x.sell_pct, 3)}`,
          )
          .join(" · ");
      default:
        return "";
    }
  };
  // Hàm tone: chọn màu theo loại hành động (lỗi, khóa thì đỏ)
  const tone = (a: string) =>
    a === "LOGIN_FAILED" || a === "LOGIN_BLOCKED" || a === "STAFF_LOCK"
      ? "e"
      : a.startsWith("RATES") || a === "RBAC_UPDATE"
        ? "w"
        : a === "LOGIN"
          ? "s"
          : "";

  return (
    <>
      <div className="pnl">
        <div className="tbar">
          <label className="inp">
            <Icon n="search" s={18} />
            <input
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={A.search}
            />
          </label>
          <label className="rp-d">
            {A.from}
            <input
              type="date"
              value={from}
              max={to || undefined}
              onChange={(e) => {
                setFrom(e.target.value);
                setPage(1);
              }}
            />
          </label>
          <label className="rp-d">
            {A.to}
            <input
              type="date"
              value={to}
              min={from || undefined}
              onChange={(e) => {
                setTo(e.target.value);
                setPage(1);
              }}
            />
          </label>
          <button
            className="b s o"
            disabled={busy || !data || data.total === 0}
            onClick={exportXlsx}
          >
            <Icon n="download" s={16} />
            {A.xlsx}
          </button>
        </div>
        <div className="flt">
          {Object.entries(A.groups).map(([k, v]) => (
            <button
              key={k}
              className={group === k ? "on" : ""}
              onClick={() => {
                setGroup(k);
                setPage(1);
              }}
            >
              {v}
            </button>
          ))}
        </div>
        {!data ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 300, borderRadius: 12 }}
          />
        ) : data.items.length === 0 ? (
          <div className="empty">{A.none}</div>
        ) : (
          <div className="scroll">
            <table className="tbl ro">
              <thead>
                <tr>
                  {A.cols.map((c, i) => (
                    <th key={i}>{c}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {data.items.map((r) => (
                  <tr key={r.id}>
                    <td style={{ whiteSpace: "nowrap" }}>
                      {f.dt(r.created_at)}
                    </td>
                    <td>
                      {r.actor ? (
                        <>
                          <b>{r.actor_name}</b>
                          <small>{r.actor}</small>
                        </>
                      ) : (
                        <span style={{ color: "var(--mu)" }}>{A.unknown}</span>
                      )}
                    </td>
                    <td>
                      <span className={"tag " + tone(r.action)}>
                        {A.actions[
                          r.action === "LOGOUT" &&
                          (r.detail as { reason?: string } | null)?.reason ===
                            "IDLE"
                            ? "LOGOUT_IDLE"
                            : r.action
                        ] ?? r.action}
                      </span>
                    </td>
                    <td style={{ maxWidth: 420 }}>{detail(r)}</td>
                    <td>
                      <small style={{ color: "var(--mu)" }}>
                        {r.ip}
                        {r.device ? " · " + browser(r.device) : ""}
                      </small>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {data && data.total > 0 && (
          <Pager
            page={data.page}
            pages={data.total_pages}
            onPage={setPage}
            info={A.pageInfo(
              (data.page - 1) * data.size + 1,
              (data.page - 1) * data.size + data.items.length,
              data.total,
            )}
          />
        )}
      </div>
    </>
  );
}
