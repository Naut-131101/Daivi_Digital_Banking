// KS-04 Kiểm soát viên phê duyệt hồ sơ mở tài khoản: /staff/approvals
import StaffApplications from "@/features/staff/operations/StaffApplications";

// Hàm của trang: hiện component StaffApplications
export default function ApprovePage() {
  return <StaffApplications mode="approve" />;
}
