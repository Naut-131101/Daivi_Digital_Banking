"use client";
// Các hiệu ứng tải trang (chốt kiểu C "kết hợp" ngày 23/11/2026):
// - Splash: logo D + vòng trống đồng, chỉ hiện lần đầu mở web
// - TopLoader: thanh xanh mảnh trên cùng khi chuyển trang (Next.js chuyển trang không tải lại cả trang)
// - Skeleton: khối xám có ánh sáng chạy ngang, dùng cho phần đang chờ dữ liệu
// - DrumSpinner: logo trống đồng nhỏ, dùng trong một khung đang tải
import { useEffect, useRef, useState } from "react";
import { usePathname } from "next/navigation";

/** Component DrumSpinner: logo D của DAIVI, có vòng hoa văn trống đồng quay xung quanh */
export function DrumSpinner({
  size = 120,
  label,
}: {
  size?: number;
  label?: string;
}) {
  return (
    <div
      className="dv-spin"
      style={{ width: size, height: size }}
      role="status"
      aria-label={label}
    >
      <svg viewBox="0 0 120 120" aria-hidden="true">
        <circle cx="60" cy="60" r="56" className="t1" />
        <circle cx="60" cy="60" r="48" className="t2" />
        <circle cx="60" cy="60" r="56" className="arc" />
      </svg>
      <img src="/images/logo-d.png" alt="" />
    </div>
  );
}

/** Component Skeleton: khối xám chờ dữ liệu. Ví dụ: <Skeleton w="60%" h={14} /> */
export function Skeleton({
  w = "100%",
  h = 14,
  r = 8,
}: {
  w?: number | string;
  h?: number;
  r?: number;
}) {
  return (
    <span
      className="dv-sk"
      style={{ width: w, height: h, borderRadius: r }}
      aria-hidden="true"
    />
  );
}

// Màn chờ (chốt 07/12/2026 theo góp ý giảng viên):
// - Mở web lần đầu trong một tab / cửa sổ mới: hiện màn chờ ít nhất 2,5 giây (khách và nhân viên đều thấy).
// - Tải lại trang, chuyển trang trong cùng tab: vào thẳng, không hiện.
// - Tải lại mà mạng chậm (sau 1,5 giây trang vẫn chưa chạy xong): mới hiện màn chờ, xong thì ẩn.
// Đánh dấu "đã thấy" bằng sessionStorage (mất khi đóng tab / cửa sổ, nên mở lại link sẽ thấy lại).
export const SPLASH_FIRST_MS = 2500;
export const SPLASH_SLOW_MS = 1500;
const SEEN_KEY = "dv-splash-seen";

/** SPLASH_SCRIPT: đoạn script nhỏ chạy trong <head> trước khi trang hiện ra.
 *  Đã thấy màn chờ trong tab này thì gắn class dv-nosplash (CSS ẩn màn chờ ngay, không nháy).
 *  Nếu sau 1,5 giây trang vẫn chưa chạy xong (mạng chậm) thì bỏ class đó để màn chờ hiện ra. */
export const SPLASH_SCRIPT = `(function(){window.__dvFirst=true;try{var d=document.documentElement;if(sessionStorage.getItem("${SEEN_KEY}")){window.__dvFirst=false;d.classList.add("dv-nosplash");setTimeout(function(){if(!window.__dvReady){d.classList.remove("dv-nosplash");d.classList.add("dv-lock","dv-slow")}},${SPLASH_SLOW_MS})}else{d.classList.add("dv-lock")}}catch(e){}})();`;

/** Component Splash: màn chờ có logo D, hiện ngay trong HTML rồi ẩn đi khi trang chạy xong.
 *  Nếu JavaScript không chạy vì lý do gì đó thì CSS tự ẩn sau 4 giây để không che trang mãi. */
export function Splash() {
  const [hide, setHide] = useState(false);
  const [gone, setGone] = useState(false);
  useEffect(() => {
    let done = false;
    const html = document.documentElement;
    const w = window as unknown as { __dvReady?: boolean; __dvFirst?: boolean };
    w.__dvReady = true;
    // "lần đầu" do script trong <head> quyết định một lần lúc mở trang (chạy effect 2 lần ở chế độ dev vẫn đúng)
    const first = w.__dvFirst !== false;
    const slow = html.classList.contains("dv-slow");
    // Không phải lần đầu, mạng không chậm: màn chờ đang bị CSS ẩn, gỡ luôn
    if (!first && !slow) {
      html.classList.remove("dv-lock");
      setGone(true);
      return;
    }

    // Đang hiện màn chờ thì khóa cuộn trang: chuột (wheel), vuốt trên điện thoại (touchmove) và phím cuộn
    const keys = new Set([
      " ",
      "PageUp",
      "PageDown",
      "Home",
      "End",
      "ArrowUp",
      "ArrowDown",
    ]);
    const stop = (e: Event) => e.preventDefault();
    const stopKey = (e: KeyboardEvent) => {
      if (keys.has(e.key)) e.preventDefault();
    };
    html.classList.add("dv-lock");
    addEventListener("wheel", stop, { passive: false });
    addEventListener("touchmove", stop, { passive: false });
    addEventListener("keydown", stopKey);
    // Hàm unlock: mở lại cuộn trang
    const unlock = () => {
      html.classList.remove("dv-lock", "dv-slow");
      removeEventListener("wheel", stop);
      removeEventListener("touchmove", stop);
      removeEventListener("keydown", stopKey);
    };
    // Hàm finish: ẩn màn chờ (mờ dần 0,5 giây rồi gỡ hẳn), mở lại cuộn, chỉ chạy 1 lần
    // Chỉ đánh dấu "đã thấy" khi màn chờ chạy xong: trang chuyển hướng ngay lúc mở (vd. /staff → /staff/login) vẫn thấy đủ
    const finish = () => {
      if (done) return;
      done = true;
      try {
        sessionStorage.setItem(SEEN_KEY, "1");
      } catch {
        /* trình duyệt chặn lưu */
      }
      unlock();
      setHide(true);
      setTimeout(() => setGone(true), 500);
    };
    // Lần đầu: đủ 2,5 giây tính từ lúc trang bắt đầu hiện (máy chủ trả HTML về); mạng chậm: chỉ chờ phông chữ xong
    const nav = performance.getEntriesByType?.("navigation")[0] as
      | PerformanceNavigationTiming
      | undefined;
    const shownAt = nav?.responseStart || 0;
    const wait = first
      ? Math.max(0, SPLASH_FIRST_MS - (performance.now() - shownAt))
      : 300;
    const min = setTimeout(
      () => (document.fonts?.ready ?? Promise.resolve()).then(finish),
      wait,
    );
    // Chặn trường hợp phông chữ tải quá lâu: tối đa 4 giây là mở trang (khớp với CSS tự ẩn)
    const max = setTimeout(finish, Math.max(4000, wait + 500));
    return () => {
      clearTimeout(min);
      clearTimeout(max);
      unlock();
    };
  }, []);
  if (gone) return null;
  return (
    <div className={"dv-splash" + (hide ? " out" : "")} aria-hidden={hide}>
      <DrumSpinner size={132} label="DAIVI" />
    </div>
  );
}

/** Component TopLoader: thanh tiến độ trên cùng khi chuyển sang trang khác trong web */
export function TopLoader() {
  const path = usePathname();
  const [state, setState] = useState<"idle" | "run" | "done">("idle");
  const last = useRef(path);

  // Bấm vào liên kết sang trang khác của DAIVI thì cho thanh bắt đầu chạy
  useEffect(() => {
    // Hàm onClick: kiểm tra chỗ vừa bấm có phải liên kết nội bộ sang trang khác không
    const onClick = (e: MouseEvent) => {
      if (
        e.defaultPrevented ||
        e.button !== 0 ||
        e.metaKey ||
        e.ctrlKey ||
        e.shiftKey
      )
        return;
      const a = (e.target as Element).closest?.("a");
      const href = a?.getAttribute("href");
      if (!a || !href || !href.startsWith("/") || a.target === "_blank") return;
      if (href.split("#")[0] === location.pathname) return;
      setState("run");
    };
    document.addEventListener("click", onClick);
    return () => document.removeEventListener("click", onClick);
  }, []);

  // Trang mới hiện ra rồi thì chạy hết thanh rồi ẩn đi
  useEffect(() => {
    if (path === last.current) return;
    last.current = path;
    setState("done");
    const id = setTimeout(() => setState("idle"), 400);
    return () => clearTimeout(id);
  }, [path]);

  return <div className={"dv-top " + state} aria-hidden="true" />;
}
