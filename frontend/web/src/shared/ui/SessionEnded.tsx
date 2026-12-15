"use client";

// Component SessionEnded: popup giữa màn hình báo phiên đã kết thúc (đăng nhập nơi khác, Admin buộc đăng xuất),
// tự chuyển về trang đăng nhập sau 3 giây, bấm nút thì chuyển ngay
import { useEffect } from "react";
import Icon from "@/shared/ui/Icon";

export function SessionEnded({
  title,
  text,
  go,
  onGo,
}: {
  title: string;
  text: string;
  go: string;
  onGo: () => void;
}) {
  useEffect(() => {
    const id = setTimeout(onGo, 3000);
    return () => clearTimeout(id);
  }, [onGo]);
  return (
    <div className="ux">
      <div className="mdl" role="alertdialog" aria-modal="true">
        <div>
          <div className="ico">
            <Icon n="lock" s={22} />
          </div>
          <h3>{title}</h3>
          <p>{text}</p>
          <div className="row" style={{ gridTemplateColumns: "1fr" }}>
            <button className="b" onClick={onGo} autoFocus>
              {go}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
