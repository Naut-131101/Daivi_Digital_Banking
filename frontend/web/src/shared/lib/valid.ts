// Kiểm tra nhanh dữ liệu nhập trên form, dùng để quyết định nút gửi sáng hay mờ.
// Backend vẫn kiểm tra lại đầy đủ, đây chỉ là kiểm tra phía trình duyệt.

/** Số điện thoại Việt Nam: 10 số, bắt đầu bằng 0 (cho phép gõ có dấu cách) */
export const isPhone = (s: string) => /^0\d{9}$/.test(s.replace(/\s/g, ""));

/** Email dạng ten@mien.duoi */
export const isEmail = (s: string) =>
  /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(s.trim());

/** Mã xác thực trong hình luôn đủ 5 ký tự */
export const isCaptcha = (s: string) => s.trim().length === 5;
