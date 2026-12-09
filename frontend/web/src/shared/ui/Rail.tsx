"use client";
// Menu bên trái dùng chung (khách và nhân viên).
// Máy tính: thu gọn còn cột icon + chữ D; rê chuột vào thì mở rộng đè lên nội dung, hiện logo DAIVI đầy đủ.
// Điện thoại / tablet (dưới 1080px): ẩn, bấm nút ☰ trên thanh trên để mở (open = true).
import type { ReactNode } from "react";
import Icon, { type IconName } from "./Icon";

// Kiểu RailItem: một mục trong menu
export type RailItem = {
  href?: string;
  icon: IconName;
  label: string;
  on?: boolean;
  badge?: number;
  tag?: string;
  group?: string;
};

// Component Rail: menu bên trái
export default function Rail({
  items,
  open,
  onClose,
  onNav,
  bottom,
}: {
  items: RailItem[];
  open: boolean;
  onClose: () => void;
  onNav: (href: string) => void;
  bottom: ReactNode;
}) {
  let lastGroup = "";
  return (
    <>
      <aside className={"rl" + (open ? " open" : "")}>
        <a
          className="rl-logo"
          href={items[0]?.href ?? "/"}
          onClick={(e) => {
            e.preventDefault();
            if (items[0]?.href) onNav(items[0].href);
          }}
        >
          <img className="mk" src="/images/card-logo-white.png" alt="DAIVI" />
          <img
            className="full"
            src="/images/logo-white.png"
            alt="DAIVI Digital Banking System"
          />
        </a>
        <nav>
          {items.map((i) => {
            const g = i.group && i.group !== lastGroup ? i.group : "";
            if (i.group) lastGroup = i.group;
            return (
              <div key={i.label}>
                {g && (
                  <small className="rl-g">
                    <span>{g}</span>
                  </small>
                )}
                <a
                  href={i.href}
                  className={i.on ? "on" : ""}
                  aria-disabled={!i.href}
                  title={i.label}
                  onClick={(e) => {
                    e.preventDefault();
                    if (i.href) {
                      onClose();
                      onNav(i.href);
                    }
                  }}
                >
                  <i>
                    <Icon n={i.icon} s={20} />
                    {!!i.badge && <b className="dot" />}
                  </i>
                  <span className="t">{i.label}</span>
                  {!!i.badge && <span className="badge">{i.badge}</span>}
                  {i.tag && <span className="soon">{i.tag}</span>}
                </a>
              </div>
            );
          })}
        </nav>
        <div className="rl-end">{bottom}</div>
      </aside>
      {open && <div className="rl-dim" onClick={onClose} />}
    </>
  );
}
