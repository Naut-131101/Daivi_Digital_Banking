"use client";
// Nội dung trang /app.
// - Khách hàng: giới thiệu ứng dụng, 2 nút App Store / Google Play
// - Nhân viên (?from=staff): báo trang nội bộ chỉ dùng trên máy tính
import { useSearchParams } from "next/navigation";
import Icon, { type IconName } from "@/shared/ui/Icon";
import { useT } from "@/shared/i18n";
import StoreButtons from "@/features/landing/StoreButtons";
import QrCode from "@/features/landing/QrCode";
import "./get-app.css";

const POINT_ICONS: IconName[] = ["face", "id", "send"];

// Component GetApp: trang tải ứng dụng
export default function GetApp() {
  const { t } = useT();
  const g = t.getApp;
  const staff = useSearchParams().get("from") === "staff";
  return (
    <main className="ga">
      <div className="ga-in">
        <a href="/" className="ga-logo" aria-label="DAIVI">
          <img src="/images/logo-white.png" alt="DAIVI" />
        </a>
        <span className="ga-ic">
          <Icon n={staff ? "lock" : "phone"} s={30} />
        </span>
        <h1>{staff ? g.staffTitle : g.title}</h1>
        <p className="ga-sub">{staff ? g.staffSub : g.sub}</p>
        {!staff && (
          <>
            <ul>
              {g.points.map((x, i) => (
                <li key={x}>
                  <i>
                    <Icon n={POINT_ICONS[i]} s={18} />
                  </i>
                  {x}
                </li>
              ))}
            </ul>
            <div className="ga-qr">
              <span>
                <QrCode label={t.app.qrAria} />
              </span>
              <b>{g.qr}</b>
            </div>
            <StoreButtons />
          </>
        )}
        <a href="/" className="ga-home">
          <Icon n="home" s={18} />
          {g.home}
        </a>
      </div>
    </main>
  );
}
