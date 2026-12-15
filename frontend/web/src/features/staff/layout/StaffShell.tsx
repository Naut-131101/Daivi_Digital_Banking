"use client";
// Khung chung của cổng nhân viên: kiểm tra phiên + quyền, menu bên trái theo quyền, thanh trên (ngôn ngữ, người dùng).
// Trang con nhận phiên đăng nhập và hàm fail() (lỗi 401 thì tự về trang đăng nhập).
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { usePathname, useRouter } from "next/navigation";
import { api, ApiError } from "@/shared/api/client";
import { SessionEnded } from "@/shared/ui/SessionEnded";
import {
  getStaff,
  setStaff,
  staffCall,
  type StaffSession,
} from "@/shared/auth/staff";
import { useT } from "@/shared/i18n";
import { useS } from "@/shared/i18n/staff";
import Icon from "@/shared/ui/Icon";
import Rail, { type RailItem } from "@/shared/ui/Rail";
import DesktopGate from "./DesktopGate";
import { PinModal } from "@/shared/ui/settings-kit";
import TopAvatar from "@/features/customer/layout/AvatarEdit";
import { DrumSpinner } from "@/shared/app/Loading";
import { useErr, useFmt } from "@/shared/ui/kit";
import "@/shared/ui/ui.css";
import "./staff.css";
import { toastNext } from "@/shared/toast";
import { useTT } from "@/shared/i18n/toast";

// Kiểu Ctx: dữ liệu dùng chung trong cổng nhân viên
type Ctx = {
  me: StaffSession;
  counts: Record<string, number>;
  reloadCounts: () => void;
  reloadNews: () => void;
  fail: (e: unknown) => string;
};
const StaffCtx = createContext<Ctx | null>(null);
// Hook useStaff: lấy dữ liệu dùng chung của cổng nhân viên
export const useStaff = () => useContext(StaffCtx)!;

// Bộ nhớ tạm dùng chung giữa các trang nhân viên.
// Mỗi trang tự bọc StaffShell nên khi chuyển trang khung bị dựng lại; giữ phiên, số đếm, tin ở đây
// để trang mới hiện ngay (không hiện vòng quay toàn màn hình, số trên menu không nhấp nháy).
// Lần đầu tải trang (chưa có gì trong bộ nhớ tạm) thì vẫn đọc như cũ để không lệch giữa máy chủ và trình duyệt.
const memo: {
  me: StaffSession | null;
  counts: Record<string, number>;
  news: unknown[];
  unread: number;
} = { me: null, counts: {}, news: [], unread: 0 };

/** Hàm staffHome: trang chủ phù hợp với quyền của nhân viên (dùng sau khi đăng nhập) */
export function staffHome(perms: string[]) {
  return perms.length ? "/staff/dashboard" : "/staff/login";
}

// Component StaffShell: khung trang nhân viên (menu, thanh trên, chuông, hết phiên)
export default function StaffShell({
  need,
  title,
  sub,
  actions,
  children,
}: {
  need?: string[];
  title: string;
  sub?: string;
  actions?: ReactNode;
  children: ReactNode;
}) {
  const { t, lang, setLang, locale } = useT();
  const S = useS();
  const router = useRouter();
  const path = usePathname();
  const errText = useErr();
  const TT = useTT();
  const [me, setMe] = useState<StaffSession | null>(() => memo.me);
  const [denied, setDenied] = useState(
    () =>
      !!memo.me &&
      !!need &&
      !need.some((p) => memo.me!.permissions.includes(p)),
  );
  const [counts, setCounts] = useState<Record<string, number>>(
    () => memo.counts,
  );
  const [navOpen, setNavOpen] = useState(false);
  const [pop, setPop] = useState<"" | "bell">("");
  const fmt = useFmt();
  const [dark, setDark] = useState(false);
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const h = document.documentElement;
    setDark(
      h.dataset.theme
        ? h.dataset.theme === "dark"
        : matchMedia("(prefers-color-scheme: dark)").matches,
    );
    const id = setInterval(() => setNow(new Date()), 15000);
    return () => clearInterval(id);
  }, []);
  // Hàm toggleTheme: đổi giao diện sáng / tối
  const toggleTheme = () => {
    const next = !dark;
    document.documentElement.dataset.theme = next ? "dark" : "light";
    setDark(next);
  };
  const clock =
    now.toLocaleDateString(locale, {
      weekday: "long",
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
    }) +
    " · " +
    now.toLocaleTimeString(locale, { hour: "2-digit", minute: "2-digit" });

  const out = useCallback(
    (why?: string) => {
      setStaff(null);
      memo.me = null;
      memo.counts = {};
      memo.news = [];
      memo.unread = 0;
      router.replace("/staff/login" + (why ? "?out=" + why : ""));
    },
    [router],
  );
  // bye: phiên bị thay (đăng nhập nơi khác) hoặc bị Admin buộc đăng xuất, đang hiện popup trước khi về trang đăng nhập
  const [bye, setBye] = useState<{ why: string; text: string } | null>(null);
  const byeOn = useRef(false);
  const fail = useCallback(
    (e: unknown) => {
      if (e instanceof ApiError && e.status === 401) {
        if (byeOn.current) return "";
        // Đăng nhập nơi khác / Admin buộc đăng xuất / đổi quyền: hiện popup giữa màn hình, 3 giây sau tự về trang đăng nhập
        if (
          e.code === "SESSION_REPLACED" ||
          e.code === "SESSION_KICKED" ||
          e.code === "SESSION_ROLE_CHANGED"
        ) {
          byeOn.current = true;
          const why =
            e.code === "SESSION_REPLACED"
              ? "replaced"
              : e.code === "SESSION_KICKED"
                ? "kicked"
                : "role";
          setBye({
            why,
            text: why === "replaced" ? S.idle.replaced : e.message,
          });
          return "";
        }
        // AD-11 / AD-08: lưu câu báo của máy chủ (có lý do Admin nhập) để trang đăng nhập hiện lại
        if (e.code === "SESSION_KICKED" || e.code === "SESSION_ROLE_CHANGED") {
          try {
            sessionStorage.setItem("daivi-out-msg", e.message);
          } catch {
            /* trình duyệt chặn thì thôi */
          }
        }
        out(
          e.code === "SESSION_IDLE_TIMEOUT"
            ? "idle"
            : e.code === "SESSION_REPLACED"
              ? "replaced"
              : e.code === "SESSION_KICKED"
                ? "kicked"
                : e.code === "SESSION_ROLE_CHANGED"
                  ? "role"
                  : undefined,
        );
        return "";
      }
      return errText(e);
    },
    [out, errText, S],
  );
  // Hàm byeGo: rời popup, về trang đăng nhập
  const byeGo = useCallback(() => out(bye?.why), [out, bye]);

  useEffect(() => {
    const s = getStaff();
    if (!s) {
      memo.me = null;
      return out();
    }
    memo.me = s;
    setMe(s);
    setDenied(!!need && !need.some((p) => s.permissions.includes(p)));
    // Tab khác đăng xuất (xóa phiên trong localStorage) thì tab này cũng về trang đăng nhập
    const onStorage = (e: StorageEvent) => {
      if (e.key === "daivi-staff" && !e.newValue)
        router.replace("/staff/login");
    };
    addEventListener("storage", onStorage);
    return () => removeEventListener("storage", onStorage);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Hỏi máy chủ phiên còn sống không: mỗi 5 giây và khi quay lại tab (không gia hạn phiên)
  useEffect(() => {
    if (!me) return;
    // Hàm check: phiên đã kết thúc thì xử lý như lỗi 401
    const check = () => {
      const tk = getStaff()?.access;
      if (!tk || byeOn.current) return;
      api("/api/v1/session/status", { token: tk }).catch((e) => {
        if (e instanceof ApiError && e.code !== "TOKEN_INVALID") fail(e);
      });
    };
    const id = setInterval(check, 5000);
    const onShow = () => document.visibilityState === "visible" && check();
    document.addEventListener("visibilitychange", onShow);
    window.addEventListener("focus", onShow);
    return () => {
      clearInterval(id);
      document.removeEventListener("visibilitychange", onShow);
      window.removeEventListener("focus", onShow);
    };
  }, [me, fail]);

  const canApps =
    !!me &&
    (me.permissions.includes("application.review") ||
      me.permissions.includes("application.approve"));
  const canUnlock = !!me && me.permissions.includes("customer.unlock.approve");
  const isOps = !!me && me.staff.role !== "ADMIN";
  const reloadCounts = useCallback(() => {
    if (canApps)
      staffCall<{ counts: Record<string, number> }>(
        "/api/v1/ops/applications?status=NONE",
      )
        .then((r) => setCounts((c) => ({ ...c, ...(r.counts ?? {}) })))
        .catch(() => {});
    // KSV: số yêu cầu mở khóa tài khoản khách đang chờ duyệt
    if (canUnlock)
      staffCall<{ items: unknown[] }>(
        "/api/v1/ops/unlock-requests?status=PENDING",
      )
        .then((r) => setCounts((c) => ({ ...c, UNLOCK: r.items.length })))
        .catch(() => {});
    // Cập nhật thông tin chờ duyệt (KSV), phiếu khiếu nại cần xử lý (GDV), tổng hàng chờ (KSV)
    if (isOps)
      staffCall<{ counts: Record<string, number> }>("/api/v1/ops/counts")
        .then((r) =>
          setCounts((c) => ({
            ...c,
            ...r.counts,
            PRODUCT_ALL: (r.counts.PRODUCT ?? 0) + (r.counts.INTL ?? 0),
          })),
        )
        .catch(() => {});
  }, [canApps, canUnlock, isOps]);
  useEffect(() => {
    reloadCounts();
  }, [reloadCounts]);

  // Bảng tin nội bộ trên chuông của GDV, KSV: 5 tin mới nhất, số tin chưa đọc lấy từ máy chủ (bảng announcement_reads)
  type BellNews = {
    id: number;
    title: string;
    body: string | null;
    created_at: string;
    read: boolean;
    pinned: boolean;
  };
  const [news, setNews] = useState<BellNews[]>(() => memo.news as BellNews[]);
  const [unreadNews, setUnreadNews] = useState(() => memo.unread);
  // Ghi lại vào bộ nhớ tạm để trang sau dùng ngay
  useEffect(() => {
    memo.counts = counts;
  }, [counts]);
  useEffect(() => {
    memo.news = news;
    memo.unread = unreadNews;
  }, [news, unreadNews]);
  const reloadNews = useCallback(() => {
    if (!me || me.staff.role === "ADMIN") return;
    staffCall<{ items: BellNews[]; unread: number }>(
      "/api/v1/ops/announcements?size=5",
    )
      .then((r) => {
        setNews(r.items);
        setUnreadNews(r.unread);
      })
      .catch(() => {});
  }, [me]);
  useEffect(() => {
    reloadNews();
  }, [reloadNews]);
  // Hàm readAll: đánh dấu đã đọc hết tin
  const readAll = async () => {
    try {
      await staffCall("/api/v1/ops/announcements/read-all", { method: "POST" });
      reloadNews();
    } catch {
      /* bỏ qua */
    }
  };
  // Hàm openNews: mở một tin từ chuông
  const openNews = async (n: BellNews) => {
    setPop("");
    if (!n.read) {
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

  // Hàm logout: đăng xuất
  const logout = async () => {
    try {
      await staffCall("/api/v1/auth/logout", { method: "POST" });
    } catch {
      /* bỏ qua */
    }
    toastNext("info", TT.logoutOk);
    out();
  };

  // GDV, KSV: không thao tác gần hết thời gian (mặc định 15 phút, Admin chỉnh trong Cấu hình hệ thống) thì hiện hộp cảnh báo,
  // hết thời gian thì tự đăng xuất. Admin không giới hạn.
  const [idleMin, setIdleMin] = useState(15);
  useEffect(() => {
    if (!me) return;
    staffCall<{ idle_minutes: number }>("/api/v1/auth/me")
      .then((r) => setIdleMin(r.idle_minutes))
      .catch(() => {});
  }, [me]);
  const [idleLeft, setIdleLeft] = useState<number | null>(null);
  const lastAct = useRef(Date.now());
  const lastPing = useRef(Date.now());
  const warnRef = useRef<number | null>(null);
  warnRef.current = idleLeft;
  const watchIdle = !!me && me.staff.role !== "ADMIN" && idleMin > 0;
  useEffect(() => {
    if (!watchIdle) return;
    const LIMIT = idleMin * 60,
      WARN = LIMIT - 30;
    // Hàm mark: có thao tác thì ghi lại thời điểm
    const mark = () => {
      if (warnRef.current === null) lastAct.current = Date.now();
    };
    const evs = ["pointerdown", "keydown", "wheel", "touchstart", "mousemove"];
    evs.forEach((e) => window.addEventListener(e, mark, { passive: true }));
    const id = setInterval(() => {
      const idle = (Date.now() - lastAct.current) / 1000;
      if (idle >= LIMIT) {
        setIdleLeft(null);
        out("idle");
        return;
      }
      if (idle >= WARN) {
        setIdleLeft(Math.ceil(LIMIT - idle));
        return;
      }
      setIdleLeft(null);
      // Đang thao tác trên trang (không gọi API) thì mỗi phút báo máy chủ một lần để phiên không hết hạn
      if (
        lastAct.current > lastPing.current &&
        Date.now() - lastPing.current > 60000
      ) {
        lastPing.current = Date.now();
        staffCall("/api/v1/auth/me").catch(fail);
      }
    }, 1000);
    return () => {
      evs.forEach((e) => window.removeEventListener(e, mark));
      clearInterval(id);
    };
  }, [watchIdle, idleMin, out, fail]);
  // Hàm stayActive: bấm "Tiếp tục" trên hộp sắp hết phiên
  const stayActive = () => {
    lastAct.current = lastPing.current = Date.now();
    setIdleLeft(null);
    staffCall("/api/v1/auth/me").catch(fail);
  };

  if (!me)
    return (
      <div className="dv-center" style={{ minHeight: "100vh" }}>
        <DrumSpinner size={96} />
      </div>
    );

  const perms = me.permissions;
  const all: (RailItem & {
    perm?: string[];
    count?: string;
    quiet?: boolean;
  })[] = [
    {
      group: S.menu.work,
      href: "/staff/dashboard",
      icon: "home",
      label: S.menu.dash,
    },
    {
      group: S.menu.work,
      href: "/staff/news",
      icon: "news",
      label: S.menu.news,
    },
    {
      group: S.menu.work,
      href: "/staff/queue",
      icon: "clock",
      label: S.menu.queue,
      perm: ["approval.view"],
      count: "QUEUE",
      quiet: true,
    },
    {
      group: S.menu.work,
      href: "/staff/applications",
      icon: "bill",
      label: S.menu.apps,
      perm: ["application.review"],
      count: "PENDING_REVIEW",
    },
    {
      group: S.menu.work,
      href: "/staff/approvals",
      icon: "check",
      label: S.menu.approve,
      perm: ["application.approve"],
      count: "WAITING_APPROVAL",
    },
    {
      group: S.menu.work,
      href: "/staff/unlocks",
      icon: "unlock",
      label: S.menu.unlock,
      perm: ["customer.unlock.approve"],
      count: "UNLOCK",
    },
    {
      group: S.menu.work,
      href: "/staff/profile-changes",
      icon: "edit",
      label: S.menu.changes,
      perm: ["customer.change.approve"],
      count: "CHANGE",
    },
    {
      group: S.menu.work,
      href: "/staff/customers",
      icon: "search",
      label: S.menu.customers,
      perm: ["customer.search"],
    },
    {
      group: S.menu.work,
      href: "/staff/complaints",
      icon: "chat",
      label: S.menu.tickets,
      perm: ["ticket.handle"],
      count: "TICKET",
    },
    {
      group: S.menu.work,
      href: "/staff/product-counter",
      icon: "brief",
      label: S.menu.counter,
      perm: ["counter.product"],
    },
    {
      group: S.menu.work,
      href: "/staff/product-approvals",
      icon: "loan",
      label: S.menu.products,
      perm: ["product.approve", "intl.approve"],
      count: "PRODUCT_ALL",
    },
    {
      group: S.menu.work,
      href: "/staff/adjustments",
      icon: "calc",
      label: S.menu.adjustReq,
      perm: ["adjustment.request"],
    },
    {
      group: S.menu.work,
      href: "/staff/adjustments",
      icon: "calc",
      label: S.menu.adjustOk,
      perm: ["adjustment.approve"],
      count: "ADJUST",
    },
    {
      group: S.menu.watch,
      href: "/staff/ledger",
      icon: "book",
      label: S.menu.ledger,
      perm: ["ledger.view"],
    },
    {
      group: S.menu.work,
      href: "/staff/processed",
      icon: "history",
      label: S.menu.mine,
      perm: ["review.history"],
    },
    {
      group: S.menu.watch,
      href: "/staff/supervision/tellers",
      icon: "users",
      label: S.menu.tellers,
      perm: ["teller.monitor"],
    },
    {
      group: S.menu.watch,
      href: "/staff/supervision/teller-logs",
      icon: "news",
      label: S.menu.tellerLog,
      perm: ["teller.monitor"],
    },
    {
      group: S.menu.watch,
      href: "/staff/supervision/alerts",
      icon: "alert",
      label: S.menu.alerts,
      perm: ["alert.view"],
    },
    {
      group: S.menu.watch,
      href: "/staff/supervision/reports",
      icon: "chart",
      label: S.menu.reports,
      perm: ["report.view"],
    },
    {
      group: S.menu.admin,
      href: "/staff/admin/employees",
      icon: "user",
      label: S.menu.staff,
      perm: ["staff.view"],
    },
    {
      group: S.menu.admin,
      href: "/staff/admin/roles",
      icon: "shield",
      label: S.menu.roles,
      perm: ["rbac.manage"],
    },
    {
      group: S.menu.admin,
      href: "/staff/admin/rates",
      icon: "percent",
      label: S.menu.rates,
      perm: ["rates.manage"],
    },
    {
      group: S.menu.admin,
      href: "/staff/admin/fees",
      icon: "bill",
      label: S.menu.prices,
      perm: ["rates.manage"],
    },
    {
      group: S.menu.admin,
      href: "/staff/admin/offers",
      icon: "gift",
      label: S.menu.rewards,
      perm: ["rewards.manage"],
    },
    {
      group: S.menu.admin,
      href: "/staff/admin/funds",
      icon: "chart",
      label: S.menu.funds,
      perm: ["fund.manage"],
    }, // AD-17
    {
      group: S.menu.admin,
      href: "/staff/admin/audit-logs",
      icon: "news",
      label: S.menu.audit,
      perm: ["audit.view"],
    },
    {
      group: S.menu.admin,
      href: "/staff/admin/sessions",
      icon: "globe",
      label: S.menu.sessions,
      perm: ["session.manage"],
    },
    {
      group: S.menu.admin,
      href: "/staff/admin/config",
      icon: "sliders",
      label: S.menu.config,
      perm: ["config.manage"],
    },
  ];
  const items: (RailItem & { quiet?: boolean })[] = all
    .filter((i) => !i.perm || i.perm.some((p) => perms.includes(p)))
    .map((i) => ({
      ...i,
      on: path === i.href,
      badge: i.count ? (counts[i.count] ?? 0) : 0,
    }));
  const notes = items
    .filter((i) => i.badge && !i.quiet)
    .map((i) => ({
      href: i.href!,
      text: i.href!.endsWith("ho-so")
        ? S.dash.todoReview(i.badge!)
        : i.href!.endsWith("mo-khoa")
          ? S.dash.todoUnlock(i.badge!)
          : i.href!.endsWith("doi-thong-tin")
            ? S.dash.todoChange(i.badge!)
            : i.href!.endsWith("khieu-nai")
              ? S.dash.todoTicket(i.badge!)
              : i.href!.endsWith("dieu-chinh")
                ? S.dash.todoAdjust(i.badge!)
                : i.href!.endsWith("duyet-san-pham")
                  ? S.dash.todoProduct(i.badge!)
                  : S.dash.todoApprove(i.badge!),
    }));
  const B = S.bar;

  return (
    <StaffCtx.Provider value={{ me, counts, reloadCounts, reloadNews, fail }}>
      <DesktopGate />
      <div className="ux app sx">
        <Rail
          items={items}
          open={navOpen}
          onClose={() => setNavOpen(false)}
          onNav={(h) => router.push(h)}
          bottom={
            <>
              {/* Cài đặt nằm ngay trên Đăng xuất */}
              <a
                href="/staff/settings"
                className={"mi" + (path === "/staff/settings" ? " on" : "")}
                title={S.menu.settings}
                onClick={(e) => {
                  e.preventDefault();
                  router.push("/staff/settings");
                }}
              >
                <i>
                  <Icon n="gear" s={20} />
                </i>
                <span className="t">{S.menu.settings}</span>
              </a>
              <button className="mi" onClick={logout} title={B.logout}>
                <i>
                  <Icon n="logout" s={20} />
                </i>
                <span className="t">{B.logout}</span>
              </button>
            </>
          }
        />
        <div className="main">
          <header className="bar sx-bar">
            <div className="cx-left">
              <small>{clock}</small>
              <span className="cx-pill">{B.portal}</span>
            </div>
            <span className="sp" />
            <button
              className="ib"
              onClick={toggleTheme}
              aria-label={dark ? B.light : B.dark}
              title={dark ? B.light : B.dark}
            >
              <Icon n={dark ? "sun" : "moon"} s={19} />
            </button>
            <button
              className="ib"
              onClick={() => setLang(lang === "vi" ? "en" : "vi")}
              aria-label={B.lang}
              title={B.lang}
            >
              {lang.toUpperCase()}
            </button>
            <div className="nt">
              <button
                className="ib"
                onClick={() => setPop(pop === "bell" ? "" : "bell")}
                aria-label={B.notif}
                title={B.notif}
              >
                <Icon n="bell" s={19} />
                {notes.length + unreadNews > 0 && (
                  <span className="nt-dot">
                    {notes.length + unreadNews > 9
                      ? "9+"
                      : notes.length + unreadNews}
                  </span>
                )}
              </button>
              {pop === "bell" && (
                <div className="nt-pop">
                  <h4>
                    {B.notif}
                    {unreadNews > 0 && (
                      <button onClick={readAll}>{B.readAll}</button>
                    )}
                  </h4>
                  {notes.length === 0 && news.length === 0 ? (
                    <p>{B.noNotif}</p>
                  ) : (
                    <div className="nt-list">
                      {notes.map((n) => (
                        <button
                          key={n.href}
                          className="nt-i new"
                          onClick={() => {
                            setPop("");
                            router.push(n.href);
                          }}
                        >
                          <i className="w">
                            <Icon n="bill" s={16} />
                          </i>
                          <div>
                            <b>{n.text}</b>
                            <small>{B.taskTag}</small>
                          </div>
                        </button>
                      ))}
                      {news.map((n) => (
                        <button
                          key={"n" + n.id}
                          className={"nt-i" + (!n.read ? " new" : "")}
                          onClick={() => openNews(n)}
                        >
                          <i>
                            <Icon n={n.pinned ? "tack" : "news"} s={16} />
                          </i>
                          <div>
                            <b>{n.title}</b>
                            {n.body && <span>{n.body}</span>}
                            <small>
                              {B.newsFrom} · {fmt.dt(n.created_at)}
                            </small>
                          </div>
                        </button>
                      ))}
                    </div>
                  )}
                </div>
              )}
            </div>
            <TopAvatar
              className="who"
              nameClass="sx-name"
              name={me.staff.role === "ADMIN" ? "Admin" : me.staff.full_name}
              tag={t.ui.staff.roles[me.staff.role] ?? me.staff.role}
              gender={me.staff.gender}
              logo={me.staff.role === "ADMIN"}
              call={staffCall}
              endpoint="/api/v1/auth/settings/avatar"
            />
          </header>
          {pop && <div className="sx-cover" onClick={() => setPop("")} />}
          <div className="pg">
            {/* Trang Tổng quan cũng có tiêu đề như các trang khác (đã bỏ khung Xin chào) */}
            <div className="hd">
              <div>
                {/* Chốt 10/12: bỏ dòng mô tả dưới tiêu đề trang cho gọn (prop sub vẫn giữ để không phải sửa các trang) */}
                <h1>{title}</h1>
              </div>
              {actions && !denied && <div className="sx-act">{actions}</div>}
            </div>
            {denied ? (
              <div className="pnl empty">
                <b>{S.denied}</b>
              </div>
            ) : (
              children
            )}
          </div>
        </div>
        {/* AD-07: Admin vừa đặt lại PIN thì bắt tạo PIN mới (xác nhận bằng mật khẩu) trước khi làm việc */}
        {me.staff.pin_required && (
          <PinModal
            len={6}
            noPin
            onClose={() => {
              // đóng hộp thì hỏi lại máy chủ: tạo PIN xong thì pin_required = false, chưa tạo thì hộp hiện lại
              staffCall<{ staff: StaffSession["staff"] }>("/api/v1/auth/me")
                .then((r) => {
                  const cur = getStaff();
                  if (cur) {
                    const next = {
                      ...cur,
                      staff: { ...cur.staff, ...r.staff },
                    };
                    setStaff(next);
                    setMe(next);
                  }
                })
                .catch(() => {});
            }}
            submit={(b) =>
              staffCall("/api/v1/auth/settings/pin", {
                method: "POST",
                body: b,
              })
            }
            check={(b) =>
              staffCall("/api/v1/auth/settings/pin/check", {
                method: "POST",
                body: b,
              })
            }
          />
        )}
        {idleLeft !== null && (
          <div className="mdl" role="dialog" aria-modal="true">
            <div>
              <div className="ico">
                <Icon n="clock" s={22} />
              </div>
              <h3>{S.idle.title}</h3>
              <p>{S.idle.text("00:" + String(idleLeft).padStart(2, "0"))}</p>
              <div className="row">
                <button className="b o" onClick={logout}>
                  {S.idle.logout}
                </button>
                <button className="b" onClick={stayActive}>
                  {S.idle.cont}
                </button>
              </div>
            </div>
          </div>
        )}
      </div>
      {bye && (
        <SessionEnded
          title={S.idle.byeTitle}
          text={bye.text}
          go={S.idle.byeGo}
          onGo={byeGo}
        />
      )}
    </StaffCtx.Provider>
  );
}
