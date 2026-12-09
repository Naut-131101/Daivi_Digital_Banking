"use client";
// Khung báo lỗi / không tìm thấy trang, dùng chung cho trang lỗi và trang 404
import type { ReactNode } from "react";

// Component ErrorBox: hiện mã lỗi, tiêu đề, dòng mô tả và nút hành động
export default function ErrorBox({
  code,
  title,
  sub,
  action,
}: {
  code: string;
  title: string;
  sub: string;
  action: ReactNode;
}) {
  return (
    <main className="dv-err">
      <div>
        <img src="/images/logo-mark.png" alt="DAIVI" />
        <b className="code">{code}</b>
        <h1>{title}</h1>
        <p>{sub}</p>
        {action}
      </div>
    </main>
  );
}
