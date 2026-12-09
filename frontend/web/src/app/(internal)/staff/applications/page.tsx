// GD-05 Giao dịch viên thẩm định hồ sơ mở tài khoản: /staff/applications
import StaffApplications from "@/features/staff/operations/StaffApplications";

// Hàm của trang: hiện component StaffApplications
export default function ReviewPage() {
  return <StaffApplications mode="review" />;
}
