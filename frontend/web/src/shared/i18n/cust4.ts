// Chữ phía khách của đợt 30/11: U-32 khóa khẩn cấp không cần đăng nhập, U-09 nút "Không phải tôi",
// U-15 danh sách tài khoản + tài khoản mặc định, U-13 cảnh báo CCCD sắp / đã hết hạn.
import { useT } from "@/shared/i18n";

const vi = {
  lock: {
    link: "Khóa khẩn cấp",
    heroTitle: "Khóa tài khoản ngay",
    heroSub: "Khóa ngay khi mất điện thoại hoặc nghi bị lừa đảo.",
    bullets: [
      "Không cần đăng nhập",
      "Xác minh bằng số điện thoại và CCCD",
      "Mở lại tại quầy với CCCD gốc",
    ],
    t1: "Khóa khẩn cấp",
    phone: "Số điện thoại",
    phonePh: "0912345678",
    idNo: "Số CCCD",
    idPh: "001099012345",
    next: "Gửi mã OTP",
    notMeTitle: "Không phải bạn đăng nhập?",
    notMeSub: (d: string) =>
      `Có lượt đăng nhập trên ${d || "một thiết bị lạ"}. Nhận OTP để khóa tài khoản ngay.`,
    sendOtp: "Gửi mã OTP để khóa",
    t2: "Nhập mã OTP để khóa",
    s2: (p: string) => `Mã gồm 6 số đã gửi tới ${p}`,
    warn: "Mọi thiết bị sẽ bị đăng xuất, lệnh đang tạm giữ được hoàn tiền.",
    confirm: "Khóa tài khoản",
    doneTitle: "Tài khoản đã bị khóa",
    back: "Về trang đăng nhập",
    hotline: "Hỗ trợ 24/7: 1900 xxxx",
    noToken:
      "Đường link không hợp lệ hoặc đã dùng. Bạn vẫn có thể khóa bằng số điện thoại và CCCD.",
  },
  acc: {
    title: "Tài khoản của tôi",
    def: "Mặc định",
    setDef: "Đặt mặc định",
    count: (n: number, m: number) => `${n}/${m} tài khoản thanh toán`,
    open: "Mở thêm tài khoản",
    full: "Đã đủ 5 tài khoản thanh toán",
    openInfo:
      "Mang CCCD gốc đến quầy giao dịch gần nhất để mở thêm tài khoản (chọn số đẹp có phí).",
    defTitle: "Đổi tài khoản mặc định",
    defText: (n: string) =>
      `Tài khoản ${n} sẽ dùng để nhận tiền qua QR, trừ phí dịch vụ và nhận số dư khi đóng tài khoản phụ. Nhập PIN để xác nhận.`,
    defOk: (n: string) => `Đã đặt ${n} làm tài khoản mặc định`,
    st: {
      ACTIVE: "Đang hoạt động",
      LOCKED: "Tạm khóa",
      FROZEN: "Phong tỏa",
      CLOSED: "Đã đóng",
    } as Record<string, string>,
    type: { PAYMENT: "Thanh toán" } as Record<string, string>,
  },
  lim: {
    raiseNote:
      "Bạn đang tăng hạn mức: cần quét khuôn mặt trên app DAIVI rồi nhập PIN. Giảm hạn mức chỉ cần PIN.",
  },
  pin: {
    soon: (d: string) =>
      `Mã PIN giao dịch hết hạn ngày ${d}. Hãy đổi PIN trong Cài đặt > Bảo mật để không bị gián đoạn giao dịch.`,
    expired:
      "Mã PIN giao dịch đã dùng quá 12 tháng. Vui lòng đổi PIN trong Cài đặt > Bảo mật trước khi giao dịch.",
  },
  idc: {
    expiring: (d: number, day: string) =>
      `CCCD của bạn hết hạn sau ${d} ngày (${day}). Hãy cập nhật CCCD mới để không bị gián đoạn chuyển tiền.`,
    expired: (day: string) =>
      `CCCD của bạn đã hết hạn ngày ${day}. Chuyển tiền đang tạm dừng cho tới khi bạn cập nhật CCCD mới tại quầy.`,
  },
};

const en: typeof vi = {
  lock: {
    link: "Emergency lock",
    heroTitle: "Lock your account now",
    heroSub: "Lock it right away if your phone is lost or you suspect a scam.",
    bullets: [
      "No sign-in needed",
      "Verify with your phone number and ID card",
      "Reopen at a branch with your original ID card",
    ],
    t1: "Emergency lock",
    phone: "Phone number",
    phonePh: "0912345678",
    idNo: "ID card number",
    idPh: "001099012345",
    next: "Send OTP",
    notMeTitle: "Wasn't you?",
    notMeSub: (d: string) =>
      `Someone signed in on ${d || "an unknown device"}. Get an OTP to lock your account now.`,
    sendOtp: "Send OTP to lock",
    t2: "Enter the OTP to lock",
    s2: (p: string) => `A 6-digit code was sent to ${p}`,
    warn: "All devices will be signed out and held transfers refunded.",
    confirm: "Lock account",
    doneTitle: "Your account is locked",
    back: "Back to sign in",
    hotline: "24/7 support: 1900 xxxx",
    noToken:
      "This link is invalid or already used. You can still lock with your phone number and ID card.",
  },
  acc: {
    title: "My accounts",
    def: "Default",
    setDef: "Set default",
    count: (n: number, m: number) => `${n}/${m} payment accounts`,
    open: "Open another account",
    full: "You already have 5 payment accounts",
    openInfo:
      "Bring your original ID card to the nearest branch to open another account (vanity numbers have a fee).",
    defTitle: "Change default account",
    defText: (n: string) =>
      `Account ${n} will receive QR payments, pay service fees and receive the balance when a secondary account is closed. Enter your PIN to confirm.`,
    defOk: (n: string) => `${n} is now your default account`,
    st: {
      ACTIVE: "Active",
      LOCKED: "Locked",
      FROZEN: "Frozen",
      CLOSED: "Closed",
    },
    type: { PAYMENT: "Payment" },
  },
  lim: {
    raiseNote:
      "You are raising your limits: verify your face in the DAIVI app, then enter your PIN. Lowering only needs the PIN.",
  },
  pin: {
    soon: (d: string) =>
      `Your transaction PIN expires on ${d}. Change it in Settings > Security to avoid interruptions.`,
    expired:
      "Your transaction PIN is older than 12 months. Please change it in Settings > Security before making transactions.",
  },
  idc: {
    expiring: (d: number, day: string) =>
      `Your ID card expires in ${d} days (${day}). Update it to avoid transfer interruptions.`,
    expired: (day: string) =>
      `Your ID card expired on ${day}. Transfers are paused until you update it at a branch.`,
  },
};

// Hook useC4: lấy bộ chữ theo ngôn ngữ đang dùng
export function useC4() {
  const { lang } = useT();
  return lang === "en" ? en : vi;
}
