"use client";
// Cách cuộn trang chung cho landing, trang khách và cổng nhân viên (chốt 07/12/2026 theo góp ý giảng viên):
// - Đang cuộn LÊN thì ẩn thanh navbar trên cùng để không che phần nội dung vừa kéo xuống.
// - Cuộn xuống, hoặc dừng cuộn 0,6 giây, thì navbar hiện lại; ở sát đầu trang navbar luôn hiện.
// - Thanh cuộn bên phải của cả trang được ẩn bằng CSS (globals.css), khung cuộn nhỏ bên trong vẫn giữ thanh mảnh.
import { useEffect } from "react";

const TOP_ZONE = 80; // px: trong khoảng này tính là đầu trang, navbar luôn hiện
const MIN_STEP = 4; // px: bỏ qua rung nhẹ của bàn di chuột / ngón tay
const IDLE_MS = 600; // dừng cuộn bao lâu thì hiện lại navbar

// Component ScrollUX: không vẽ gì, chỉ gắn class dv-up lên <html> khi đang cuộn lên
export default function ScrollUX() {
  useEffect(() => {
    const html = document.documentElement;
    let last = scrollY;
    let idle: ReturnType<typeof setTimeout> | undefined;
    // Hàm show: hiện lại navbar
    const show = () => html.classList.remove("dv-up");
    // Hàm onScroll: so vị trí mới với vị trí cũ để biết đang cuộn lên hay xuống
    const onScroll = () => {
      const y = scrollY,
        d = y - last;
      if (Math.abs(d) < MIN_STEP) return;
      last = y;
      clearTimeout(idle);
      if (d < 0 && y > TOP_ZONE) {
        html.classList.add("dv-up");
        idle = setTimeout(show, IDLE_MS);
      } else show();
    };
    addEventListener("scroll", onScroll, { passive: true });
    return () => {
      removeEventListener("scroll", onScroll);
      clearTimeout(idle);
      show();
    };
  }, []);
  return null;
}
