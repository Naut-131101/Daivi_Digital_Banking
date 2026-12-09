// U-02 Tra cứu trạng thái hồ sơ mở tài khoản: đường dẫn /application-lookup
import { Suspense } from "react";
import Lookup from "@/features/customer/onboarding/Lookup";

// Hàm của trang: hiện component Lookup
export default function LookupPage() {
  return (
    <Suspense>
      <Lookup />
    </Suspense>
  );
}
