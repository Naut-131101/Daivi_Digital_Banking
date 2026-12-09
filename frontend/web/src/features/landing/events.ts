// Tiện ích nhỏ cho landing: cuộn mượt tới một mục, mở trợ lý AI từ chỗ khác (nút "Hỗ trợ")

export function scrollToHash(hash: string) {
  const t = hash.length > 1 ? document.querySelector(hash) : null;
  if (t) t.scrollIntoView({ behavior: "smooth" });
  return !!t;
}

const OPEN_AI = "daivi:open-ai";
// Hàm openAi: mở trợ lý AI từ chỗ khác
export const openAi = () => window.dispatchEvent(new Event(OPEN_AI));
// Hàm onOpenAi: nghe sự kiện mở trợ lý AI
export const onOpenAi = (fn: () => void) => {
  window.addEventListener(OPEN_AI, fn);
  return () => window.removeEventListener(OPEN_AI, fn);
};
