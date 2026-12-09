// Trang VNeID GIẢ LẬP (mở trên điện thoại khi quét QR ở bước mở tài khoản): đường dẫn /vneid?t=<mã>
import { Suspense } from "react";
import VneidSim from "@/features/customer/onboarding/VneidSim";

// Hàm của trang: hiện component VneidSim
export default function VneidPage() {
  return (
    <Suspense>
      <VneidSim />
    </Suspense>
  );
}
