// Cổng nhân viên: vào /staff thì chuyển tới trang đăng nhập nhân viên
import { redirect } from "next/navigation";

// Hàm của trang: chuyển hướng sang trang khác
export default function StaffIndex() {
  redirect("/staff/login");
}
