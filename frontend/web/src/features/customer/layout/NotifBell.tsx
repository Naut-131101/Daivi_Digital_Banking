"use client";
// Chuông thông báo của khách: biến động số dư, đăng nhập thiết bị mới, tin từ DAIVI.
// Gọi GET /customer/notifications khi mở trang và cứ 60 giây gọi lại; bấm "Đánh dấu đã đọc" thì gọi POST /customer/notifications/read.
import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useCustomer } from "@/shared/auth/customer";
import { useT } from "@/shared/i18n";
import Icon, { type IconName } from "@/shared/ui/Icon";
import { PageBar, useFmt, usePage } from "@/shared/ui/kit";

// Kiểu Note: một thông báo
// action_label / action_url: nút bấm kèm thông báo (U-09: "Không phải tôi" mở trang khóa khẩn cấp)
type Note = {
  id: number;
  kind: "BALANCE" | "SECURITY" | "NEWS" | "SUPPORT";
  title: string;
  body: string | null;
  read_at: string | null;
  created_at: string;
  action_label?: string | null;
  action_url?: string | null;
};

// Component NotifBell: nút chuông và danh sách thông báo
export default function NotifBell() {
  const { t } = useT();
  const N = t.ui.home.nt;
  const f = useFmt();
  const { call } = useCustomer();
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [data, setData] = useState<{ items: Note[]; unread: number } | null>(
    null,
  );

  const load = useCallback(() => {
    call<{ items: Note[]; unread: number }>("/api/v1/customer/notifications")
      .then(setData)
      .catch(() => {});
  }, [call]);
  useEffect(() => {
    load();
    const id = setInterval(load, 60000);
    return () => clearInterval(id);
  }, [load]);

  // Hàm readAll: đánh dấu đã đọc hết thông báo
  const readAll = async () => {
    try {
      await call("/api/v1/customer/notifications/read", {
        method: "POST",
        body: {},
      });
      load();
    } catch {
      /* bỏ qua */
    }
  };
  const icon = (n: Note): [IconName, string] =>
    n.kind === "SECURITY"
      ? ["shield", "w"]
      : n.kind === "SUPPORT"
        ? ["chat", ""]
        : n.kind === "NEWS"
          ? ["spark", ""]
          : n.title.startsWith("+")
            ? ["up", "s"]
            : ["send", ""];

  const pg = usePage(data?.items, 6, open);
  return (
    <div className="nt">
      <button
        className="ib"
        onClick={() => setOpen(!open)}
        aria-label={N.title}
        title={N.title}
      >
        <Icon n="bell" s={19} />
        {!!data?.unread && (
          <span className="nt-dot">{data.unread > 9 ? "9+" : data.unread}</span>
        )}
      </button>
      {open && (
        <>
          <div className="nt-cover" onClick={() => setOpen(false)} />
          <div className="nt-pop">
            <h4>
              {N.title}
              {!!data?.unread && <button onClick={readAll}>{N.readAll}</button>}
            </h4>
            {!data ? (
              <p>…</p>
            ) : data.items.length === 0 ? (
              <p>{N.none}</p>
            ) : (
              <>
                <div className="nt-list">
                  {pg.rows!.map((n) => {
                    const [ic, tone] = icon(n);
                    return (
                      <div
                        key={n.id}
                        className={"nt-i" + (n.read_at ? "" : " new")}
                      >
                        <i className={tone}>
                          <Icon n={ic} s={16} />
                        </i>
                        <div>
                          <b>{n.title}</b>
                          {n.body && <span>{n.body}</span>}
                          <small>{f.dt(n.created_at)}</small>
                          {/* Chỉ nhận đường dẫn nội bộ (bắt đầu bằng "/") cho an toàn */}
                          {n.action_url?.startsWith("/") && n.action_label && (
                            <a
                              className="nt-act"
                              href={n.action_url}
                              onClick={(e) => {
                                e.preventDefault();
                                router.push(n.action_url!);
                              }}
                            >
                              {n.action_label}
                            </a>
                          )}
                        </div>
                      </div>
                    );
                  })}
                </div>
                {pg.pages > 1 && <PageBar pg={pg} />}
              </>
            )}
          </div>
        </>
      )}
    </div>
  );
}
