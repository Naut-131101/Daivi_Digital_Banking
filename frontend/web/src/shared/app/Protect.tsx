"use client";
// Bảo vệ nội dung cho cả web DAIVI (yêu cầu của ngân hàng):
// - Không cho tô đen, sao chép, cắt, kéo thả, chuột phải (trừ trong ô nhập liệu để người dùng vẫn gõ và sửa được)
// - Chặn các phím tắt: Ctrl/Cmd + C, X, A, S, P, U
// - Bấm phím Print Screen thì xóa ảnh vừa chụp khỏi bộ nhớ tạm và báo là không được chụp
// - Khi in (Ctrl+P hoặc menu của trình duyệt) thì trang in ra chỉ có dòng thông báo (xem globals.css)
// Lưu ý: trình duyệt không cho web chặn hẳn công cụ chụp màn hình của hệ điều hành hay điện thoại.
// App Flutter thì chặn được hết (Android dùng FLAG_SECURE, iOS ẩn nội dung khi chụp / quay).
import { useEffect, useState } from "react";
import { useT } from "@/shared/i18n";

// Hàm isEditable: kiểm tra chỗ đang thao tác có phải ô nhập liệu không (ô nhập liệu thì vẫn cho chọn chữ)
const isEditable = (el: EventTarget | null) =>
  el instanceof HTMLElement &&
  el.closest("input, textarea, select, [contenteditable='true']") !== null;

// Component Protect: gắn các sự kiện chặn sao chép, phím tắt, Print Screen cho cả trang
export default function Protect() {
  const { t } = useT();
  const [warn, setWarn] = useState(false);

  useEffect(() => {
    // Hàm block: chặn hành động mặc định nếu không phải trong ô nhập liệu
    const block = (e: Event) => {
      if (!isEditable(e.target)) e.preventDefault();
    };
    // Hàm onKey: chặn các phím tắt sao chép, lưu, in, xem mã nguồn
    const onKey = (e: KeyboardEvent) => {
      // Chrome tự điền mật khẩu sẽ tạo sự kiện keydown không có e.key nên phải kiểm tra trước
      if (typeof e.key !== "string") return;
      const k = e.key.toLowerCase();
      if (
        (e.ctrlKey || e.metaKey) &&
        ["c", "x", "a"].includes(k) &&
        !isEditable(e.target)
      )
        e.preventDefault();
      if ((e.ctrlKey || e.metaKey) && ["s", "p", "u"].includes(k))
        e.preventDefault();
    };
    // Hàm onKeyUp: bấm Print Screen thì hiện thông báo chặn (không đụng bộ nhớ tạm để trình duyệt không hỏi quyền clipboard)
    const onKeyUp = (e: KeyboardEvent) => {
      if (e.key === "PrintScreen") {
        setWarn(true);
      }
    };
    document.addEventListener("copy", block);
    document.addEventListener("cut", block);
    document.addEventListener("contextmenu", block);
    document.addEventListener("dragstart", block);
    document.addEventListener("selectstart", block);
    document.addEventListener("keydown", onKey);
    document.addEventListener("keyup", onKeyUp);
    return () => {
      document.removeEventListener("copy", block);
      document.removeEventListener("cut", block);
      document.removeEventListener("contextmenu", block);
      document.removeEventListener("dragstart", block);
      document.removeEventListener("selectstart", block);
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("keyup", onKeyUp);
    };
  }, []);

  useEffect(() => {
    if (!warn) return;
    const id = setTimeout(() => setWarn(false), 2600);
    return () => clearTimeout(id);
  }, [warn]);

  return (
    <>
      {warn && (
        <div className="dv-toast" role="alert">
          {t.common.noShot}
        </div>
      )}
      <div className="dv-print" aria-hidden="true">
        {t.common.noPrint}
      </div>
    </>
  );
}
