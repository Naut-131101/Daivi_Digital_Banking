"use client";
// Các ô trên trang Tổng quan nhân viên:
// - CustomerStats: số liệu tổng về khách hàng và hồ sơ (Admin, không xem được thông tin từng khách)
// - SlowApps: hồ sơ chờ quá 24 giờ chưa được thẩm định / phê duyệt (Admin)
// - SecurityAlerts: đăng nhập sai mật khẩu, đăng nhập bị chặn trong 24 giờ qua (Admin, lấy từ nhật ký hệ thống)
// - News: bảng tin nội bộ. Admin đăng / xóa tin; GDV, KSV chỉ xem tin gửi cho mình
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { staffCall } from "@/shared/auth/staff";
import { useS } from "@/shared/i18n/staff";
import Icon from "@/shared/ui/Icon";
import { Alert, Field, useFmt } from "@/shared/ui/kit";
import { useStaff } from "@/features/staff/layout/StaffShell";
import {
  NewsForm,
  NewsItem,
  type News,
  type NewsPage,
} from "@/features/staff/news/NewsBoardPage";
import { useNews } from "@/shared/i18n/news";
import { toast } from "@/shared/toast";
import { useTT } from "@/shared/i18n/toast";

// Kiểu Stats: số liệu cho trang tổng quan
export type Stats = {
  customers_total: number;
  customers_week: number;
  vneid_percent: number;
  pending_review: number;
  waiting_approval: number;
  approved_week: number;
  rejected_week: number;
  slow_review: number;
  slow_approval: number;
  oldest_wait_seconds: number;
};
// Kiểu Log: một dòng nhật ký cảnh báo
type Log = {
  action: string;
  actor: string | null;
  detail: Record<string, unknown> | null;
  ip: string | null;
  created_at: string;
};

// Component Skel: khung xương khi đang tải
const Skel = ({ h = 120 }: { h?: number }) => (
  <span
    className="dv-sk"
    style={{ width: "100%", height: h, borderRadius: 12 }}
  />
);

// Component CustomerStats: thống kê khách hàng
export function CustomerStats({ s }: { s: Stats | null }) {
  const D = useS().dash;
  const f = useFmt();
  return (
    <div className="pnl">
      <h3>{D.cus}</h3>
      {!s ? (
        <Skel />
      ) : (
        <>
          <div className="dw-kp">
            <div>
              <small>{D.cusTotal}</small>
              <b>{f.num(s.customers_total)}</b>
            </div>
            <div>
              <small>{D.cusWeek}</small>
              <b>+{f.num(s.customers_week)}</b>
            </div>
            <div>
              <small>{D.vneid}</small>
              <b>{f.num(s.vneid_percent, s.vneid_percent % 1 ? 1 : 0)}%</b>
            </div>
          </div>
          <div className="dw-st">
            <span>{D.rowReview}</span>
            <b>{s.pending_review}</b>
          </div>
          <div className="dw-st">
            <span>{D.rowApprove}</span>
            <b>{s.waiting_approval}</b>
          </div>
          <div className="dw-st">
            <span>{D.rowApproved}</span>
            <b className="ok">{s.approved_week}</b>
          </div>
          <div className="dw-st">
            <span>{D.rowRejected}</span>
            <b className="bad">{s.rejected_week}</b>
          </div>
          <p className="dw-note">{D.cusNote}</p>
        </>
      )}
    </div>
  );
}

// Component SlowApps: hồ sơ mở tài khoản chờ lâu
export function SlowApps({ s }: { s: Stats | null }) {
  const D = useS().dash;
  return (
    <div className="pnl">
      <h3>{D.slow}</h3>
      {!s ? (
        <Skel h={80} />
      ) : (
        <div className="dw-kp">
          <div>
            <small>{D.slowReview}</small>
            <b className={s.slow_review ? "bad" : ""}>{s.slow_review}</b>
          </div>
          <div>
            <small>{D.slowApprove}</small>
            <b className={s.slow_approval ? "warn" : ""}>{s.slow_approval}</b>
          </div>
          <div>
            <small>{D.oldest}</small>
            <b>{s.oldest_wait_seconds ? D.dur(s.oldest_wait_seconds) : "—"}</b>
          </div>
        </div>
      )}
    </div>
  );
}

// Component SecurityAlerts: cảnh báo bảo mật gần đây
export function SecurityAlerts() {
  const D = useS().dash;
  const f = useFmt();
  const router = useRouter();
  const { fail } = useStaff();
  const [logs, setLogs] = useState<Log[] | null>(null);
  useEffect(() => {
    staffCall<{ items: Log[] }>(
      "/api/v1/admin/audit-logs?group=LOGIN&page=1&size=100",
    )
      .then((r) => setLogs(r.items))
      .catch((e) => {
        fail(e);
        setLogs([]);
      });
  }, [fail]);

  // Gom đăng nhập sai theo tài khoản, đăng nhập bị chặn để riêng từng lần (mới nhất trước)
  const since = Date.now() - 86400000;
  const rows: {
    key: string;
    tone: string;
    icon: "lock" | "shield";
    title: string;
    sub: string;
  }[] = [];
  if (logs) {
    const recent = logs.filter((l) => new Date(l.created_at).getTime() > since);
    // Hàm user: lấy tên người dùng trong nhật ký
    const user = (l: Log) => String(l.detail?.username ?? l.actor ?? "?");
    const failed = new Map<string, Log[]>();
    recent
      .filter((l) => l.action === "LOGIN_FAILED")
      .forEach((l) => failed.set(user(l), [...(failed.get(user(l)) ?? []), l]));
    failed.forEach((ls, u) =>
      rows.push({
        key: "f" + u,
        tone: "",
        icon: "lock",
        title: D.failed(ls.length),
        sub: D.failedSub(u, ls[0].ip ?? "?", f.dt(ls[0].created_at)),
      }),
    );
    recent
      .filter((l) => l.action === "LOGIN_BLOCKED")
      .slice(0, 3)
      .forEach((l, i) =>
        rows.push({
          key: "b" + i,
          tone: "",
          icon: "shield",
          title: D.blocked,
          sub: D.blockedSub(user(l), f.dt(l.created_at)),
        }),
      );
  }
  // Hàm go: chuyển sang trang nhật ký
  const go = (e: React.MouseEvent) => {
    e.preventDefault();
    router.push("/staff/admin/audit-logs");
  };
  return (
    <div className="pnl">
      <h3>
        {D.sec}
        <a href="/staff/admin/audit-logs" onClick={go}>
          {D.viewLog}
        </a>
      </h3>
      {!logs ? (
        <Skel h={90} />
      ) : rows.length === 0 ? (
        <ul className="todo">
          <li>
            <span>
              <i className="s">
                <Icon n="check" s={16} />
              </i>
              {D.secNone}
            </span>
          </li>
        </ul>
      ) : (
        <div className="dw-al">
          {rows.slice(0, 5).map((r) => (
            <div key={r.key}>
              <i>
                <Icon n={r.icon} s={16} />
              </i>
              <div>
                <b>{r.title}</b>
                <small>{r.sub}</small>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

// Component NewsBoard: khung bảng tin trên trang tổng quan
export function NewsBoard({ admin }: { admin: boolean }) {
  const N = useNews();
  const { fail, reloadNews } = useStaff();
  const router = useRouter();
  const [items, setItems] = useState<News[] | null>(null);
  const [posting, setPosting] = useState(false);
  // 3 tin mới nhất (tin ghim lên trước); xem đủ ở trang Bảng tin
  const load = useCallback(() => {
    staffCall<NewsPage>("/api/v1/ops/announcements?size=3")
      .then((r) => setItems(r.items))
      .catch((e) => {
        fail(e);
        setItems([]);
      });
  }, [fail]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm open: mở một tin và đánh dấu đã đọc
  const open = async (n: News) => {
    if (!admin && !n.read) {
      try {
        await staffCall(`/api/v1/ops/announcements/${n.id}/read`, {
          method: "POST",
        });
        reloadNews();
      } catch {
        /* bỏ qua */
      }
    }
    router.push("/staff/news");
  };

  return (
    <div className="pnl">
      <h3>
        {N.title}
        <span className="dw-hact">
          <button
            className="sx-link"
            onClick={() => router.push("/staff/news")}
          >
            {N.seeAll}
          </button>
          {admin && (
            <button className="dw-post" onClick={() => setPosting(true)}>
              <Icon n="plus" s={15} />
              {N.post}
            </button>
          )}
        </span>
      </h3>
      {!items ? (
        <Skel h={90} />
      ) : items.length === 0 ? (
        <div className="empty">{N.none}</div>
      ) : (
        <div className="nb-list">
          {items.map((n) => (
            <NewsItem
              key={n.id}
              n={n}
              admin={admin}
              compact
              onOpen={() => open(n)}
            />
          ))}
        </div>
      )}
      {posting && (
        <NewsForm
          onClose={() => setPosting(false)}
          onDone={() => {
            setPosting(false);
            load();
          }}
        />
      )}
    </div>
  );
}
