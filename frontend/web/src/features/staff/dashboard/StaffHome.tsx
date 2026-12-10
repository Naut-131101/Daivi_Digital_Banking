"use client";
// Trang tổng quan cổng nhân viên (chốt 10/12): người dùng chọn khung theo các mục trên menu của từng vai trò.
// Các khung nằm trong DashBoards.tsx, mỗi khung có nút "Xem tất cả" mở trang của mục đó.
import { useS } from "@/shared/i18n/staff";
import StaffShell from "@/features/staff/layout/StaffShell";
import DashBoards from "./DashBoards";

// Component StaffHome: trang tổng quan của nhân viên
export default function StaffHome() {
  const S = useS();
  return (
    <StaffShell title={S.menu.dash}>
      <DashBoards />
    </StaffShell>
  );
}
