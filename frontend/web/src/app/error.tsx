"use client";
// Trang này hiện khi một trang bị lỗi: chỉ phần bị lỗi hiện thông báo, bấm "Thử lại" để chạy lại mà không phải tải lại cả trang
import { useT } from "@/shared/i18n";
import ErrorBox from "@/shared/app/ErrorBox";

// Component Error: hiện khung báo lỗi (ErrorBox) có nút "Thử lại"
export default function Error({
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  const { t } = useT();
  return (
    <ErrorBox
      code="!"
      title={t.common.errTitle}
      sub={t.common.errSub}
      action={
        <button className="dv-btn" onClick={reset}>
          {t.common.retry}
        </button>
      }
    />
  );
}
