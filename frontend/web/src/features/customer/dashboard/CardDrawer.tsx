"use client";
// Khung "Thẻ của tôi" (class cdw, không dùng "cd" vì mặt thẻ BankCard đã dùng tên đó).
// Khung "Tài khoản và thẻ" ẩn sát mép phải trang chủ khách (góp ý giảng viên: trang chủ ưu tiên số tài khoản, số dư).
// Rê chuột vào tay nắm thì khung ló ra một chút, bấm vào thì mở hẳn. Đóng bằng tay nắm (icon X), bấm ra ngoài hoặc phím Esc.
import { type ReactNode, useEffect, useState } from "react";
import type { CardView } from "@/shared/api/types";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import MyCards from "./MyCards";

// Component CardDrawer: khung "Tài khoản và thẻ" bên phải (cards = null là đang tải, children là khối Tài khoản của tôi)
export default function CardDrawer({
  cards,
  children,
}: {
  cards: CardView[] | null;
  children?: ReactNode;
}) {
  const { t } = useT();
  const H = t.ui.home;
  const [open, setOpen] = useState(false);

  // Bấm Esc thì đóng khung
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open]);

  return (
    <>
      {open && <div className="cdw-cover" onClick={() => setOpen(false)} />}
      <aside className={"cdw" + (open ? " on" : "")} aria-label={H.accCards}>
        <button
          className="cdw-tab"
          onClick={() => setOpen(!open)}
          aria-expanded={open}
        >
          {/* Đang mở thì icon thành dấu X để bấm đóng */}
          <Icon n={open ? "close" : "card"} s={18} />
          <span>{H.accCards}</span>
        </button>
        <div className="cdw-body">
          {children}
          <h3>{H.myCards}</h3>
          <MyCards cards={cards} />
        </div>
      </aside>
    </>
  );
}
