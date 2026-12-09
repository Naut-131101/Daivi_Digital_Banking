// Thông báo nổi góc trên phải (đăng nhập thành công, đã lưu, đã đổi…). Gọi ở bất cứ đâu: toast.ok("Đã lưu").
// Hộp tự ẩn sau vài giây, có thanh thời gian chạy ngược; rê chuột vào thì dừng, bấm vào hộp thì đóng ngay.
// Kiểu ToastKind: loại thông báo
export type ToastKind = "ok" | "err" | "warn" | "info";
// Kiểu ToastItem: một thông báo đang hiện
export type ToastItem = {
  id: number;
  kind: ToastKind;
  text: string;
  ms: number;
};

let items: ToastItem[] = [];
let seq = 0;
const subs = new Set<() => void>();
// Hàm emit: báo cho các nơi đang nghe là danh sách đã đổi
const emit = () => subs.forEach((f) => f());

// Hàm push: thêm một thông báo
function push(kind: ToastKind, text: string, ms = 4000) {
  if (!text) return;
  // Cùng nội dung đang hiện thì không chồng thêm hộp mới
  items = items.filter((t) => t.text !== text);
  items = [...items, { id: ++seq, kind, text, ms }].slice(-4);
  emit();
}

// Các hàm gọi nhanh: toast.ok, toast.err, toast.warn, toast.info
export const toast = {
  ok: (text: string, ms?: number) => push("ok", text, ms),
  err: (text: string, ms?: number) => push("err", text, ms ?? 5000),
  warn: (text: string, ms?: number) => push("warn", text, ms ?? 5000),
  info: (text: string, ms?: number) => push("info", text, ms),
  close: (id: number) => {
    items = items.filter((t) => t.id !== id);
    emit();
  },
  subscribe: (f: () => void) => {
    subs.add(f);
    return () => {
      subs.delete(f);
    };
  },
  get: () => items,
};

// Thông báo cần hiện sau khi chuyển trang (vd. đăng nhập xong mới vào Tổng quan): lưu tạm qua sessionStorage
const KEY = "daivi-toast-next";
// Hàm toastNext: hẹn hiện thông báo ở trang sau (lưu tạm trong sessionStorage)
export function toastNext(kind: ToastKind, text: string) {
  try {
    sessionStorage.setItem(KEY, JSON.stringify({ kind, text }));
  } catch {
    push(kind, text);
  }
}
// Hàm flushNext: hiện thông báo đã hẹn (gọi khi vào trang mới)
export function flushNext() {
  try {
    const raw = sessionStorage.getItem(KEY);
    if (!raw) return;
    sessionStorage.removeItem(KEY);
    const { kind, text } = JSON.parse(raw) as { kind: ToastKind; text: string };
    push(kind, text);
  } catch {
    /* bỏ qua */
  }
}
