"use client";
// Phiên đăng nhập của KHÁCH HÀNG trên web.
// - Access token chỉ giữ trong bộ nhớ (biến), không lưu localStorage.
// - Refresh token nằm trong cookie HttpOnly do backend đặt: JavaScript không đọc được, tải lại trang vẫn giữ phiên.
// - Không thao tác 4 phút 30 giây thì hiện hộp "Phiên sắp hết hạn", đủ 5 phút thì tự đăng xuất (U-06).
// - Đang thao tác thì cứ mỗi phút báo máy chủ một lần để phiên phía máy chủ không bị hết hạn.
// - Nhiều tab cùng trình duyệt dùng chung 1 phiên (chung cookie refresh). Các tab báo cho nhau qua
//   BroadcastChannel "daivi-customer": tab này đăng xuất thì tab kia cũng đăng xuất, tab này có
//   thao tác thì tab kia cũng tính là có thao tác (để không bị tab bỏ quên tự đăng xuất cả phiên).
// - Cứ 5 giây hỏi máy chủ phiên còn sống không (không tính là thao tác). Tài khoản vừa đăng nhập ở thiết bị khác
//   thì hiện popup giữa màn hình rồi tự về trang đăng nhập.
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { useRouter } from "next/navigation";
import { api, ApiError } from "@/shared/api/client";
import type { CustomerView } from "@/shared/api/types";
import { useT } from "@/shared/i18n";
import { SessionEnded } from "@/shared/ui/SessionEnded";

// Kiểu Ctx: dữ liệu và hàm dùng chung của phiên khách
type Ctx = {
  customer: CustomerView | null;
  /** Gọi API cần đăng nhập; token hết hạn thì tự làm mới rồi gọi lại */
  call: <T>(
    path: string,
    opts?: { method?: string; body?: unknown },
  ) => Promise<T>;
  logout: (reason?: "USER" | "IDLE") => Promise<void>;
  idleLeft: number | null; // số giây còn lại khi đang hiện hộp cảnh báo
  stayActive: () => void;
  /** Kết thúc phiên trên máy (không gọi máy chủ) và về trang đăng nhập với thông báo out */
  end: (out: string) => void;
};

const C = createContext<Ctx | null>(null);
// Hook useCustomer: lấy phiên đăng nhập của khách
export const useCustomer = () => {
  const v = useContext(C);
  if (!v) throw new Error("useCustomer phải nằm trong CustomerSession");
  return v;
};

// Thời gian không thao tác lấy theo máy chủ (Admin chỉnh trong Cấu hình hệ thống); mặc định 5 phút
const IDLE_DEFAULT = 300; // giây

// Chỉ một lần làm mới token tại một thời điểm (React chạy effect 2 lần khi dev, nhiều API cùng hết hạn...)
let refreshing: Promise<string> | null = null;
// Hàm refreshToken: lấy access token mới bằng cookie refresh
function refreshToken(): Promise<string> {
  if (!refreshing) {
    const once = () =>
      api<{ access_token: string }>("/api/v1/customer/auth/refresh", {
        method: "POST",
        body: {},
      });
    refreshing = once()
      // U-12: tab khác vừa làm mới cùng lúc (máy chủ báo REFRESH_RACE) thì chờ 1 giây rồi thử lại 1 lần,
      // lúc đó cookie đã là refresh token mới
      .catch(async (e) => {
        if (e instanceof ApiError && e.code === "REFRESH_RACE") {
          await new Promise((r) => setTimeout(r, 1000));
          return once();
        }
        throw e;
      })
      .then((r) => r.access_token)
      .finally(() => {
        setTimeout(() => {
          refreshing = null;
        }, 0);
      });
  }
  return refreshing;
}

// Kênh nói chuyện giữa các tab. Trình duyệt cũ không có BroadcastChannel thì bỏ qua (mỗi tab tự lo)
type TabMsg = { type: "out"; out: string } | { type: "act" };
function openChannel(): BroadcastChannel | null {
  try {
    return typeof BroadcastChannel === "undefined"
      ? null
      : new BroadcastChannel("daivi-customer");
  } catch {
    return null;
  }
}

// Bộ nhớ tạm dùng chung giữa các trang của khách (chốt 10/12).
// Mỗi trang tự bọc CustomerSession nên khi chuyển trang bị dựng lại; giữ token và thông tin khách ở đây
// để trang mới hiện ngay, không gọi lại refresh và không hiện vòng quay toàn màn hình.
const memo: {
  token: string | null;
  customer: CustomerView | null;
  idle: number;
} = { token: null, customer: null, idle: 0 };

// Component CustomerSession: giữ phiên đăng nhập của khách, chưa đăng nhập thì hiện fallback
export function CustomerSession({
  children,
  fallback,
}: {
  children: ReactNode;
  fallback: ReactNode;
}) {
  const router = useRouter();
  const { t } = useT();
  // bye: phiên bị thay ở thiết bị khác, đang hiện popup trước khi về trang đăng nhập
  const [bye, setBye] = useState(false);
  const token = useRef<string | null>(memo.token);
  const [customer, setCustomer] = useState<CustomerView | null>(
    () => memo.customer,
  );
  const [idleLeft, setIdleLeft] = useState<number | null>(null);
  const [idleSec, setIdleSec] = useState(() => memo.idle || IDLE_DEFAULT);
  // Thông tin khách đổi (vd. sửa hồ sơ) thì ghi lại vào bộ nhớ tạm
  useEffect(() => {
    if (customer) memo.customer = customer;
  }, [customer]);
  const lastAct = useRef(Date.now());
  const lastPing = useRef(Date.now());
  const ended = useRef(false);
  const idleLeftRef = useRef<number | null>(null);
  idleLeftRef.current = idleLeft;

  const chan = useRef<BroadcastChannel | null>(null);
  const lastSent = useRef(0);

  // Hàm goLogin: xoá phiên trên tab này rồi về trang đăng nhập.
  // fromOther = true nghĩa là tab khác báo sang, khi đó không báo lại nữa (tránh báo vòng vòng)
  const goLogin = useCallback(
    (out: string, fromOther = false) => {
      if (ended.current) return;
      ended.current = true;
      token.current = null;
      memo.token = null;
      memo.customer = null;
      if (!fromOther) {
        try {
          chan.current?.postMessage({ type: "out", out } satisfies TabMsg);
        } catch {
          /* kênh đã đóng */
        }
      }
      // Đăng nhập ở thiết bị khác: hiện popup giữa màn hình, popup tự chuyển trang sau 3 giây
      if (out === "replaced") setBye(true);
      else router.replace("/login?out=" + out);
    },
    [router],
  );

  // Mở kênh giữa các tab và nghe tab khác báo sang
  useEffect(() => {
    const ch = openChannel();
    chan.current = ch;
    if (!ch) return;
    ch.onmessage = (ev: MessageEvent<TabMsg>) => {
      const m = ev.data;
      if (m?.type === "out") goLogin(m.out, true);
      // Tab khác có thao tác: coi như tab này cũng có thao tác, tắt hộp cảnh báo nếu đang hiện
      if (m?.type === "act") {
        lastAct.current = Date.now();
        lastPing.current = Date.now();
        setIdleLeft(null);
      }
    };
    return () => {
      ch.close();
      chan.current = null;
    };
  }, [goLogin]);

  const call = useCallback(
    async <T,>(
      path: string,
      opts: { method?: string; body?: unknown } = {},
    ): Promise<T> => {
      try {
        return await api<T>(path, { ...opts, token: token.current });
      } catch (e) {
        if (e instanceof ApiError && e.code === "TOKEN_EXPIRED") {
          try {
            token.current = await refreshToken();
            memo.token = token.current;
          } catch (re) {
            goLogin(
              re instanceof ApiError && re.code === "SESSION_REPLACED"
                ? "replaced"
                : "expired",
            );
            throw e;
          }
          return api<T>(path, { ...opts, token: token.current });
        }
        if (
          e instanceof ApiError &&
          [
            "SESSION_IDLE_TIMEOUT",
            "SESSION_REVOKED",
            "SESSION_REPLACED",
            "TOKEN_INVALID",
            "ACCOUNT_LOCKED",
          ].includes(e.code)
        ) {
          goLogin(
            e.code === "SESSION_IDLE_TIMEOUT"
              ? "idle"
              : e.code === "SESSION_REPLACED"
                ? "replaced"
                : "expired",
          );
        }
        throw e;
      }
    },
    [goLogin],
  );

  const logout = useCallback(
    async (reason: "USER" | "IDLE" = "USER") => {
      try {
        await api("/api/v1/customer/auth/logout", {
          method: "POST",
          body: { reason },
          token: token.current,
        });
      } catch {
        /* máy chủ đã đóng phiên */
      }
      goLogin(reason === "IDLE" ? "idle" : "user");
    },
    [goLogin],
  );

  // Lấy access token từ cookie refresh khi vào trang
  useEffect(() => {
    // Đã có phiên trong bộ nhớ tạm (vừa chuyển từ trang khác sang) thì dùng luôn
    if (memo.token && memo.customer) return;
    let alive = true;
    refreshToken()
      .then(async (t) => {
        token.current = t;
        memo.token = t;
        const me = await api<{
          customer: CustomerView;
          scope: string;
          idle_timeout?: number;
        }>("/api/v1/customer/me", { token: t });
        if (!alive) return;
        if (me.idle_timeout) {
          setIdleSec(me.idle_timeout);
          memo.idle = me.idle_timeout;
        }
        if (me.scope !== "full") return goLogin("expired");
        setCustomer(me.customer);
      })
      .catch(
        (e) =>
          alive &&
          goLogin(
            e instanceof ApiError && e.code === "SESSION_REPLACED"
              ? "replaced"
              : "expired",
          ),
      );
    return () => {
      alive = false;
    };
  }, [goLogin]);

  // Theo dõi thao tác của khách
  useEffect(() => {
    if (!customer) return;
    // Hàm mark: có thao tác thì ghi lại thời điểm
    const mark = () => {
      if (idleLeftRef.current !== null) return;
      lastAct.current = Date.now();
      // Báo các tab khác, tối đa 1 lần / 15 giây cho đỡ tốn
      if (Date.now() - lastSent.current > 15000) {
        lastSent.current = Date.now();
        try {
          chan.current?.postMessage({ type: "act" } satisfies TabMsg);
        } catch {
          /* bỏ qua */
        }
      }
    };
    const evs = ["pointerdown", "keydown", "wheel", "touchstart", "mousemove"];
    evs.forEach((e) => window.addEventListener(e, mark, { passive: true }));
    const id = setInterval(() => {
      const idle = (Date.now() - lastAct.current) / 1000;
      if (idle >= idleSec) {
        setIdleLeft(null);
        logout("IDLE");
        return;
      }
      if (idle >= idleSec - 30) {
        setIdleLeft(Math.ceil(idleSec - idle));
        return;
      }
      setIdleLeft(null);
      // Có thao tác trong phút vừa qua: báo máy chủ để giữ phiên
      if (
        lastAct.current > lastPing.current &&
        Date.now() - lastPing.current > 60000
      ) {
        lastPing.current = Date.now();
        call("/api/v1/customer/me").catch(() => {});
      }
    }, 1000);
    return () => {
      evs.forEach((e) => window.removeEventListener(e, mark));
      clearInterval(id);
    };
  }, [customer, call, logout, idleSec]);

  // Hàm byeGo: rời popup, về trang đăng nhập
  const byeGo = useCallback(
    () => router.replace("/login?out=replaced"),
    [router],
  );

  // Hỏi máy chủ phiên còn sống không: mỗi 5 giây và khi quay lại tab (không gia hạn phiên)
  useEffect(() => {
    if (!customer) return;
    // Hàm check: phiên đã bị thay / thu hồi / tài khoản bị khóa thì kết thúc phiên trên máy
    const check = () => {
      if (!token.current || ended.current) return;
      api("/api/v1/session/status", { token: token.current }).catch((e) => {
        if (!(e instanceof ApiError)) return;
        if (e.code === "SESSION_REPLACED") goLogin("replaced");
        else if (e.code === "ACCOUNT_LOCKED") goLogin("locked");
        else if (e.code === "SESSION_REVOKED") goLogin("expired");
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
  }, [customer, goLogin]);

  const stayActive = useCallback(() => {
    lastAct.current = Date.now();
    try {
      chan.current?.postMessage({ type: "act" } satisfies TabMsg);
    } catch {
      /* bỏ qua */
    }
    lastPing.current = Date.now();
    setIdleLeft(null);
    call("/api/v1/customer/me").catch(() => {});
  }, [call]);

  return (
    <C.Provider
      value={{
        customer,
        call,
        logout,
        idleLeft,
        stayActive,
        end: (out: string) => goLogin(out),
      }}
    >
      {customer ? children : fallback}
      {bye && (
        <SessionEnded
          title={t.ui.login.byeTitle}
          text={t.ui.login.byeText}
          go={t.ui.login.byeGo}
          onGo={byeGo}
        />
      )}
    </C.Provider>
  );
}
