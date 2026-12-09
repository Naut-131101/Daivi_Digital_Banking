// Chữ của thông báo nổi góc trên phải dùng chung nhiều trang.
import { useT } from "@/shared/i18n";

const vi = {
  loginOk: (_name?: string) => "Đăng nhập thành công.",
  logoutOk: "Bạn đã đăng xuất.",
  activatedOk: "Kích hoạt thành công. Mời bạn đăng nhập bằng mật khẩu mới.",
  pwOk: "Đổi mật khẩu thành công.",
  pinOk: "Đổi mã PIN thành công.",
  pinSetOk: "Tạo mã PIN thành công.",
  deviceOut: "Đã đăng xuất thiết bị.",
  goalAdd: "Đã thêm mục tiêu tiết kiệm.",
  goalSave: "Đã cập nhật mục tiêu.",
  goalDel: "Đã xóa mục tiêu.",
  avatarOk: "Đã cập nhật ảnh đại diện.",
  avatarDel: "Đã xóa ảnh đại diện.",
  sessionOut: "Đã đăng xuất phiên.",
  mfaOn: "Đã bật xác thực 2 bước.",
  mfaOff: "Đã tắt xác thực 2 bước.",
  newsOk: "Đã đăng tin.",
  newsDel: "Đã xóa tin.",
};
const en: typeof vi = {
  loginOk: () => "Signed in successfully.",
  logoutOk: "You have signed out.",
  activatedOk: "Account activated. Please sign in with your new password.",
  pwOk: "Password changed.",
  pinOk: "PIN changed.",
  pinSetOk: "PIN created.",
  deviceOut: "Device signed out.",
  goalAdd: "Savings goal added.",
  goalSave: "Goal updated.",
  goalDel: "Goal deleted.",
  avatarOk: "Profile photo updated.",
  avatarDel: "Profile photo removed.",
  sessionOut: "Session signed out.",
  mfaOn: "Two-step verification turned on.",
  mfaOff: "Two-step verification turned off.",
  newsOk: "Announcement posted.",
  newsDel: "Announcement deleted.",
};

// Hook useTT: lấy bộ chữ theo ngôn ngữ đang dùng
export function useTT() {
  const { lang } = useT();
  return lang === "en" ? en : vi;
}

/** Hàm shortName: tên ngắn để chào, ví dụ "NGUYỄN VĂN AN" → "Văn An" */
export const shortName = (full: string) =>
  full
    .split(" ")
    .filter(Boolean)
    .slice(-2)
    .map((w) => w[0].toUpperCase() + w.slice(1).toLowerCase())
    .join(" ");
