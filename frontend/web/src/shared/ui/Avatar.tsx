"use client";
// Ảnh đại diện dùng chung:
// - image: ảnh khách tự tải lên (data URI) thì hiện ảnh
// - logo: Admin hiện logo chữ D
// - còn lại: hình người minh họa theo giới tính (Nam tóc ngắn, Nữ tóc dài, áo xanh DAIVI); chưa có giới tính thì chữ cái đầu
import { useId } from "react";

// Component Avatar: ảnh đại diện
export default function Avatar({
  gender,
  image,
  logo,
  size = 40,
  alt = "",
}: {
  gender?: string | null;
  image?: string | null;
  logo?: boolean;
  size?: number;
  alt?: string;
}) {
  const id = useId().replace(/:/g, "");
  const st = { width: size, height: size };
  if (image)
    return (
      <img
        className="avt"
        src={image}
        alt={alt}
        style={{ ...st, objectFit: "cover" }}
      />
    );
  if (logo)
    return (
      <span className="avt logo" style={st} role="img" aria-label={alt}>
        <img src="/images/card-logo-white.png" alt="" />
      </span>
    );
  // Nhân viên tạo trước khi có cột giới tính: chưa biết giới tính thì hiện chữ cái đầu
  if (gender !== "Nam" && gender !== "Nữ") {
    const ini = alt
      .split(" ")
      .filter(Boolean)
      .slice(-2)
      .map((w) => w[0])
      .join("")
      .toUpperCase();
    return (
      <span
        className="avt ini"
        style={{ ...st, fontSize: Math.round(size * 0.36) }}
        role="img"
        aria-label={alt}
      >
        {ini}
      </span>
    );
  }
  const female = gender === "Nữ";
  const hair = "#2B1F1A";
  return (
    <svg
      className="avt"
      width={size}
      height={size}
      viewBox="0 0 48 48"
      role="img"
      aria-label={alt}
    >
      <clipPath id={"c" + id}>
        <circle cx="24" cy="24" r="24" />
      </clipPath>
      <circle cx="24" cy="24" r="24" fill="#DCE8FA" />
      <g clipPath={`url(#c${id})`}>
        {female && (
          <path d="M10 30c0-13 6-20 14-20s14 7 14 20v12H10z" fill={hair} />
        )}
        <path d="M8 48c0-9 7-14 16-14s16 5 16 14z" fill="#1450A8" />
        <rect x="20" y="28" width="8" height="8" rx="3" fill="#F2C9A5" />
        <circle cx="24" cy="22" r="9.5" fill="#F6D2B3" />
        {female ? (
          <path
            d="M12 23c1-8 6-12 12-12s11 4 12 12c-3-5-7-7-12-7s-9 2-12 7z"
            fill={hair}
          />
        ) : (
          <path
            d="M12 22c0-8 5-13 12-13s12 5 12 13c-2-4-6-6-12-6s-10 2-12 6z"
            fill={hair}
          />
        )}
      </g>
    </svg>
  );
}
