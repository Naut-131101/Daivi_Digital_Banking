"use client";
// Cổng nhân viên chỉ dùng trên máy tính: màn hình hẹp hơn 1024px (điện thoại, máy tính bảng)
// thì che toàn bộ trang bằng thông báo này (bật/tắt bằng CSS, không cần JavaScript).
import { useS } from "@/shared/i18n/staff";
import Icon from "@/shared/ui/Icon";

// Component DesktopGate: báo cổng nhân viên chỉ dùng trên máy tính
export default function DesktopGate() {
  const S = useS();
  return (
    <div className="ux dk-gate" role="alert">
      <div>
        <img src="/images/logo-white.png" alt="DAIVI" />
        <span className="dk-ico">
          <Icon n="lock" s={28} />
        </span>
        <h2>{S.desktopOnly}</h2>
        <p>{S.desktopOnlySub}</p>
      </div>
    </div>
  );
}
