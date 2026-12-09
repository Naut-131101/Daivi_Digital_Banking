// Chữ phía khách của đợt 3: U-08 quên mật khẩu, U-10 quên mã PIN, U-11 đăng nhập sinh trắc học, U-16 lịch sử giao dịch và sao kê.
import { useT } from "@/shared/i18n";

const vi = {
  fp: {
    heroTitle: "Lấy lại quyền truy cập", heroSub: "Xác minh bằng số CCCD đã đăng ký và mã OTP gửi tới số điện thoại của bạn.",
    bullets: ["Không cần đến quầy", "OTP chỉ gửi tới số điện thoại đã đăng ký", "Mọi thiết bị đăng xuất sau khi đặt lại"],
    t1: "Quên mật khẩu", s1: "Nhập tên đăng nhập hoặc số điện thoại và số CCCD đã đăng ký.",
    login: "Tên đăng nhập hoặc số điện thoại", loginPh: "VD: nguyenvanan hoặc 0909xxxxxx", idNo: "Số CCCD", idPh: "12 chữ số",
    next: "Tiếp tục", t2: "Nhập mã OTP", s2: (p: string) => `Mã gồm 6 số đã gửi tới ${p}`,
    t3: "Đặt mật khẩu mới", s3: (u: string) => `Cho tài khoản ${u}`, newPw: "Mật khẩu mới", confirmPw: "Nhập lại mật khẩu mới",
    note: "Sau khi đặt lại: mọi thiết bị đang đăng nhập sẽ bị đăng xuất, đăng nhập bằng vân tay / khuôn mặt trên app sẽ tắt.",
    save: "Đặt lại mật khẩu", done: "Đã đặt lại mật khẩu. Hãy đăng nhập bằng mật khẩu mới.", back: "Về trang đăng nhập", mismatch: "Mật khẩu nhập lại chưa khớp",
  },
  fpin: {
    link: "Quên mã PIN?", title: "Đặt lại mã PIN", s1: "Nhập mật khẩu đăng nhập để nhận mã OTP qua SMS.", password: "Mật khẩu đăng nhập", sendOtp: "Gửi mã OTP",
    s2: (p: string) => `Nhập OTP đã gửi tới ${p} và mã PIN mới.`, otp: "Mã OTP", newPin: "PIN mới (6 số)", confirmPin: "Nhập lại PIN mới",
    save: "Đặt lại PIN", done: "Đã đặt lại mã PIN", rule: "Không dùng 6 số giống nhau, liên tiếp, hoặc trùng ngày sinh. Đặt lại xong thì PIN đang bị khóa (nếu có) được mở.",
  },
  bio: {
    title: "Đăng nhập bằng vân tay / khuôn mặt", sub: "Chỉ bật được trên ứng dụng DAIVI của điện thoại đã gắn. Tự tắt khi đổi mật khẩu hoặc 30 ngày không dùng.",
    none: "Chưa bật trên điện thoại nào", on: (n: number) => `Đang bật trên ${n} điện thoại`, used: (t: string) => `Dùng lần cuối ${t}`, never: "Chưa dùng lần nào",
    since: (t: string) => `Bật từ ${t}`, off: "Tắt", offOk: "Đã tắt đăng nhập sinh trắc học", appOnly: "Mở app DAIVI → Cài đặt → Bảo mật để bật",
  },
  hs: {
    title: "Lịch sử giao dịch", sub: "Tra cứu giao dịch theo tài khoản, khoảng ngày (tối đa 12 tháng), loại tiền vào / ra, số tiền, nội dung. Tải sao kê PDF hoặc Excel (CSV).",
    acc: "Tài khoản", all: "Tất cả", from: "Từ ngày", to: "Đến ngày", dir: { "": "Tất cả", CREDIT: "Tiền vào", DEBIT: "Tiền ra" } as Record<string, string>,
    q: "Tìm nội dung, người nhận, mã giao dịch", min: "Từ số tiền", max: "Đến số tiền", reset: "Xóa lọc",
    quick: { 7: "7 ngày", 30: "30 ngày", 90: "3 tháng", 180: "6 tháng" } as Record<string, string>,
    tin: "Tổng tiền vào", tout: "Tổng tiền ra", count: (n: number) => `${n} giao dịch`, none: "Không có giao dịch nào phù hợp.",
    cols: ["Thời gian", "Nội dung", "Tài khoản", "Số tiền", "Số dư sau"], pdf: "Sao kê PDF", csv: "Sao kê Excel (CSV)",
    detail: "Chi tiết giao dịch", ref: "Mã giao dịch", time: "Thời gian", amount: "Số tiền", balance: "Số dư sau giao dịch", party: "Đối tác", partyAcc: "Tài khoản đối tác",
    bank: "Ngân hàng", content: "Nội dung", channel: "Kênh", account: "Tài khoản", close: "Đóng", complain: "Khiếu nại giao dịch này",
    ch: { TRANSFER: "Chuyển khoản", QR: "QR", CARD: "Thẻ", COUNTER: "Tại quầy", SYSTEM: "Hệ thống", ADJUST: "Điều chỉnh", SAVING: "Tiết kiệm" } as Record<string, string>,
    stmt: "SAO KÊ TÀI KHOẢN", holder: "Chủ tài khoản", period: "Kỳ sao kê", opening: "Số dư đầu kỳ", closing: "Số dư cuối kỳ", printed: "Ngày lập",
    pcols: ["Ngày giờ", "Mã GD", "Nội dung", "Tiền vào", "Tiền ra", "Số dư"], making: "Đang tạo file…",
  },
};

const en: typeof vi = {
  fp: {
    heroTitle: "Regain access", heroSub: "Verify with your registered ID number and an OTP sent to your phone.",
    bullets: ["No branch visit needed", "OTP goes only to your registered phone", "All devices are signed out after reset"],
    t1: "Forgot password", s1: "Enter your username or phone number and your registered ID number.",
    login: "Username or phone number", loginPh: "e.g. nguyenvanan or 0909xxxxxx", idNo: "ID number", idPh: "12 digits",
    next: "Continue", t2: "Enter OTP", s2: (p: string) => `A 6-digit code was sent to ${p}`,
    t3: "Set a new password", s3: (u: string) => `For account ${u}`, newPw: "New password", confirmPw: "Repeat new password",
    note: "After the reset every signed-in device is signed out and fingerprint / face sign-in on the app is turned off.",
    save: "Reset password", done: "Password reset. Sign in with your new password.", back: "Back to sign-in", mismatch: "Passwords do not match",
  },
  fpin: {
    link: "Forgot PIN?", title: "Reset PIN", s1: "Enter your sign-in password to receive an OTP by SMS.", password: "Sign-in password", sendOtp: "Send OTP",
    s2: (p: string) => `Enter the OTP sent to ${p} and your new PIN.`, otp: "OTP", newPin: "New PIN (6 digits)", confirmPin: "Repeat new PIN",
    save: "Reset PIN", done: "PIN reset", rule: "No repeated or sequential digits, not your birth date. A locked PIN is unlocked after the reset.",
  },
  bio: {
    title: "Fingerprint / face sign-in", sub: "Can only be turned on in the DAIVI app on a linked phone. Turns off after a password change or 30 days unused.",
    none: "Not enabled on any phone", on: (n: number) => `Enabled on ${n} phone(s)`, used: (t: string) => `Last used ${t}`, never: "Never used",
    since: (t: string) => `Enabled ${t}`, off: "Turn off", offOk: "Biometric sign-in turned off", appOnly: "Open the DAIVI app → Settings → Security to enable",
  },
  hs: {
    title: "Transaction history", sub: "Search by account, date range (up to 12 months), money in / out, amount and text. Download a PDF or Excel (CSV) statement.",
    acc: "Account", all: "All", from: "From", to: "To", dir: { "": "All", CREDIT: "Money in", DEBIT: "Money out" },
    q: "Search details, payee, reference", min: "Min amount", max: "Max amount", reset: "Clear filters",
    quick: { 7: "7 days", 30: "30 days", 90: "3 months", 180: "6 months" },
    tin: "Total in", tout: "Total out", count: (n: number) => `${n} transactions`, none: "No matching transactions.",
    cols: ["Time", "Details", "Account", "Amount", "Balance after"], pdf: "PDF statement", csv: "Excel statement (CSV)",
    detail: "Transaction details", ref: "Reference", time: "Time", amount: "Amount", balance: "Balance after", party: "Counterparty", partyAcc: "Counterparty account",
    bank: "Bank", content: "Details", channel: "Channel", account: "Account", close: "Close", complain: "Dispute this transaction",
    ch: { TRANSFER: "Transfer", QR: "QR", CARD: "Card", COUNTER: "Counter", SYSTEM: "System", ADJUST: "Adjustment", SAVING: "Savings" },
    stmt: "ACCOUNT STATEMENT", holder: "Account holder", period: "Period", opening: "Opening balance", closing: "Closing balance", printed: "Issued",
    pcols: ["Date", "Ref", "Details", "In", "Out", "Balance"], making: "Generating…",
  },
};

// Hook useC3: lấy bộ chữ theo ngôn ngữ đang dùng
export function useC3() {
  const { lang } = useT();
  return lang === "en" ? en : vi;
}
