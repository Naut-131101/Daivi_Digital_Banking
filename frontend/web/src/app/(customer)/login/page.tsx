// U-04 Đăng nhập (và U-03 bước 1: đăng nhập lần đầu bằng mật khẩu tạm): đường dẫn /login
import { Suspense } from "react";
import CustomerLogin from "@/features/customer/auth/CustomerLogin";

// Hàm của trang: hiện component CustomerLogin
export default function LoginPage() {
  return (
    <Suspense>
      <CustomerLogin />
    </Suspense>
  );
}
