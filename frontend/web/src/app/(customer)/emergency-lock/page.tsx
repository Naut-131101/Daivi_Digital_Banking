// U-32 Khóa khẩn cấp không cần đăng nhập: /emergency-lock (và /emergency-lock?t=... từ nút "Không phải tôi" của U-09)
import { Suspense } from "react";
import EmergencyLock from "@/features/customer/security/EmergencyLock";

// Hàm của trang: hiện component EmergencyLock (bọc Suspense vì component đọc ?t= trên đường dẫn)
export default function Page() {
  return (
    <Suspense>
      <EmergencyLock />
    </Suspense>
  );
}
