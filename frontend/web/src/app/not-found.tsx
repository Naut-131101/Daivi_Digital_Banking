"use client";
// Trang 404 (không tìm thấy trang). Dùng <Link> của Next.js để về trang chủ mà không tải lại cả trang
import Link from "next/link";
import { useT } from "@/shared/i18n";
import ErrorBox from "@/shared/app/ErrorBox";

// Component NotFound: hiện khung báo lỗi 404 (ErrorBox) có nút về trang chủ
export default function NotFound() {
  const { t } = useT();
  return (
    <ErrorBox
      code="404"
      title={t.common.nfTitle}
      sub={t.common.nfSub}
      action={
        <Link className="dv-btn" href="/">
          {t.common.home}
        </Link>
      }
    />
  );
}
