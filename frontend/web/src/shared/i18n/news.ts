// Chữ của Bảng tin nội bộ (trang /staff/news, khung trên Tổng quan, chuông thông báo nhân viên).
import { useT } from "@/shared/i18n";

const vi = {
  title: "Bảng tin nội bộ",
  sub: "Thông báo của Admin gửi cho nhân viên. Tin ghim luôn ở trên cùng.",
  post: "Đăng tin",
  seeAll: "Xem tất cả",
  none: "Chưa có tin nào.",
  noMatch: "Không có tin phù hợp.",
  search: "Tìm theo tiêu đề, nội dung",
  states: {
    ACTIVE: "Đang hiện",
    EXPIRED: "Hết hạn",
    REMOVED: "Đã gỡ",
  } as Record<string, string>,
  aud: {
    "": "Mọi người nhận",
    ALL: "Tất cả nhân viên",
    TELLER: "Giao dịch viên",
    SUPERVISOR: "Kiểm soát viên",
  } as Record<string, string>,
  by: (a: string, t: string) => `${a} · ${t}`,
  to: (x: string) => `Gửi: ${x}`,
  until: (d: string) => `Hết hạn ${d}`,
  edited: (t: string) => `Đã sửa ${t}`,
  reads: (n: number, m: number) => `Đã đọc ${n}/${m}`,
  removed: (t: string) => `Đã gỡ ${t}`,
  reason: (r: string) => `Lý do: ${r}`,
  pinned: "Đã ghim",
  pin: "Ghim",
  unpin: "Bỏ ghim",
  edit: "Sửa",
  remove: "Gỡ tin",
  unread: "Chưa đọc",
  readAll: "Đánh dấu tất cả đã đọc",
  pageInfo: (a: number, b: number, n: number) =>
    `Hiển thị ${a}–${b} trên ${n} tin`,
  // hộp đăng / sửa
  newTitle: "Đăng tin cho nhân viên",
  editTitle: "Sửa tin",
  formSub:
    "Tin hiện trên trang Tổng quan, Bảng tin và chuông thông báo của nhân viên được chọn.",
  fTitle: "Tiêu đề",
  fTitlePh: "Ví dụ: Bảo trì hệ thống 23:00 ngày 30/11",
  fBody: "Nội dung (không bắt buộc)",
  fAud: "Gửi cho",
  fExp: "Ngày hết hạn (không bắt buộc)",
  fExpHint: "Tin tự ẩn sau 23:59 ngày này.",
  fPin: "Ghim lên đầu bảng tin (tối đa 3 tin)",
  save: "Lưu thay đổi",
  cancel: "Hủy",
  close: "Đóng",
  // gỡ tin
  removeTitle: "Gỡ tin",
  removeAsk: (t: string) =>
    `Gỡ tin "${t}"? Nhân viên sẽ không còn thấy tin này. Tin vẫn được lưu ở mục Đã gỡ và trong nhật ký hệ thống.`,
  removeReason: "Lý do gỡ (không bắt buộc)",
  // thông báo nổi
  posted: "Đã đăng tin.",
  saved: "Đã sửa tin.",
  removedOk: "Đã gỡ tin.",
  pinnedOk: "Đã ghim tin.",
  unpinnedOk: "Đã bỏ ghim.",
};

const en: typeof vi = {
  title: "Internal bulletin",
  sub: "Announcements from the Admin to staff. Pinned posts stay on top.",
  post: "Post",
  seeAll: "See all",
  none: "No posts yet.",
  noMatch: "No matching posts.",
  search: "Search title or content",
  states: { ACTIVE: "Showing", EXPIRED: "Expired", REMOVED: "Removed" },
  aud: {
    "": "All audiences",
    ALL: "All staff",
    TELLER: "Tellers",
    SUPERVISOR: "Supervisors",
  },
  by: (a, t) => `${a} · ${t}`,
  to: (x) => `To: ${x}`,
  until: (d) => `Expires ${d}`,
  edited: (t) => `Edited ${t}`,
  reads: (n, m) => `Read ${n}/${m}`,
  removed: (t) => `Removed ${t}`,
  reason: (r) => `Reason: ${r}`,
  pinned: "Pinned",
  pin: "Pin",
  unpin: "Unpin",
  edit: "Edit",
  remove: "Remove",
  unread: "Unread",
  readAll: "Mark all as read",
  pageInfo: (a, b, n) => `Showing ${a}–${b} of ${n} posts`,
  newTitle: "Post to staff",
  editTitle: "Edit post",
  formSub:
    "Shown on the dashboard, bulletin page and notification bell of the selected staff.",
  fTitle: "Title",
  fTitlePh: "e.g. System maintenance 23:00 on 30/11",
  fBody: "Content (optional)",
  fAud: "Send to",
  fExp: "Expiry date (optional)",
  fExpHint: "The post hides after 23:59 that day.",
  fPin: "Pin to the top (max 3 posts)",
  save: "Save changes",
  cancel: "Cancel",
  close: "Close",
  removeTitle: "Remove post",
  removeAsk: (t) =>
    `Remove "${t}"? Staff will no longer see it. It stays under Removed and in the system log.`,
  removeReason: "Reason (optional)",
  posted: "Posted.",
  saved: "Post updated.",
  removedOk: "Post removed.",
  pinnedOk: "Post pinned.",
  unpinnedOk: "Post unpinned.",
};

// Hook useNews: lấy bộ chữ theo ngôn ngữ đang dùng
export function useNews() {
  const { lang } = useT();
  return lang === "en" ? en : vi;
}
