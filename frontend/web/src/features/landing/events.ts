// Tiện ích nhỏ cho landing: cuộn mượt tới một mục, mở trợ lý AI từ chỗ khác (nút "Hỗ trợ")

// AUTO.on = true khi trang đang tự cuộn (bấm logo, nút lên đầu, liên kết "#mục").
// Lúc đó các cảnh ghim không được nhảy về đầu quãng ghim (nhảy kiểu "instant" làm dừng cú cuộn mượt, trang bị khựng).
export const AUTO = { on: false };
let stopTimer = 0;

// Hàm watchEnd: chờ trang cuộn xong (vị trí đứng yên 160ms) thì tắt AUTO
function watchEnd() {
  let last = -1;
  clearInterval(stopTimer);
  stopTimer = window.setInterval(() => {
    if (Math.abs(scrollY - last) < 1) {
      clearInterval(stopTimer);
      AUTO.on = false;
    }
    last = scrollY;
  }, 160);
}

// Hàm scrollToHash: cuộn mượt tới mục có id = hash ("#top" là lên đầu trang)
export function scrollToHash(hash: string) {
  const top = hash === "#top";
  const t = !top && hash.length > 1 ? document.querySelector(hash) : null;
  if (!top && !t) return false;
  AUTO.on = true;
  watchEnd();
  // người dùng tự lăn chuột / chạm màn hình thì trả lại quyền cho họ
  const stop = () => {
    AUTO.on = false;
    clearInterval(stopTimer);
  };
  addEventListener("wheel", stop, { once: true, passive: true });
  addEventListener("touchstart", stop, { once: true, passive: true });
  if (top) scrollTo({ top: 0, behavior: "smooth" });
  else t!.scrollIntoView({ behavior: "smooth" });
  return true;
}

const OPEN_AI = "daivi:open-ai";
// Hàm openAi: mở trợ lý AI từ chỗ khác
export const openAi = () => window.dispatchEvent(new Event(OPEN_AI));
// Hàm onOpenAi: nghe sự kiện mở trợ lý AI
export const onOpenAi = (fn: () => void) => {
  window.addEventListener(OPEN_AI, fn);
  return () => window.removeEventListener(OPEN_AI, fn);
};
