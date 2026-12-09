"use client";
// Nút nổi lên đầu trang (trợ lý AI nằm ở components/ai/AiChat)
import { useEffect, useState } from "react";
import Icon from "@/shared/ui/Icon";
import { useT } from "@/shared/i18n";

// Component ScrollTop: nút lên đầu trang (cuộn quá 600px mới hiện)
export function ScrollTop() {
  const { t } = useT();
  const [show, setShow] = useState(false);
  useEffect(() => {
    // Hàm f: kiểm tra đã cuộn đủ xa chưa
    const f = () => setShow(window.scrollY > 600);
    f();
    addEventListener("scroll", f, { passive: true });
    return () => removeEventListener("scroll", f);
  }, []);
  return (
    <a
      className={"top" + (show ? " s" : "")}
      id="top2"
      href="#top"
      aria-label={t.top}
    >
      <Icon n="up" />
    </a>
  );
}
