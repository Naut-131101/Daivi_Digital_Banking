// Trang tải ứng dụng: điện thoại / iPad mở trang khách hàng hoặc trang nhân viên thì được chuyển về đây (xem src/proxy.ts)
import { Suspense } from "react";
import GetApp from "@/features/get-app/GetApp";

// Hàm của trang: hiện component GetApp (cần Suspense vì GetApp đọc ?from=staff trên địa chỉ)
export default function AppPage() {
  return (
    <Suspense>
      <GetApp />
    </Suspense>
  );
}
