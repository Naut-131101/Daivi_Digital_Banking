// Chữ của các trang nghiệp vụ mới trong cổng nhân viên: tra cứu khách, mở khóa, hồ sơ đã xử lý,
// giám sát GDV (hiệu suất, nhật ký), cảnh báo bất thường, báo cáo, phiên đăng nhập, cấu hình hệ thống.
import { useT } from "@/shared/i18n";

const vi = {
  cancel: "Hủy", close: "Đóng", confirm: "Xác nhận", next: "Tiếp tục", none: "Không có dữ liệu.",
  role: { TELLER: "Giao dịch viên", SUPERVISOR: "Kiểm soát viên", ADMIN: "Quản trị" } as Record<string, string>,
  cst: { ACTIVE: "Hoạt động", LOCKED: "Đã khóa", TEMP_LOCKED: "Khóa tạm", PENDING_ACTIVATE: "Chưa kích hoạt" } as Record<string, string>,
  lockReason: { SELF: "Khách tự khóa khẩn cấp", FAILED_LOGIN: "Sai mật khẩu nhiều lần", STAFF: "Ngân hàng khóa" } as Record<string, string>,
  // GD-07
  pin6: "PIN 6 số của bạn",
  cu: {

    balTitle: "Số dư tài khoản", balCheck: "Khách có mặt, đã đối chiếu CCCD gốc", balBtn: "Xem số dư",    title: "Tra cứu khách hàng", sub: "Tìm theo họ tên (không cần dấu), số điện thoại, CCCD, số tài khoản hoặc mã CIF. Thông tin nhạy cảm đã được che (GD-07).",
    search: "Nhập họ tên, SĐT, CCCD, số tài khoản, CIF…", btn: "Tìm", min: "Nhập ít nhất 3 ký tự",
    lockedTitle: "Khách đang bị khóa", lockedSub: "Chưa nhập từ khóa: hiện các tài khoản đang bị khóa để xử lý mở khóa.",
    results: (n: number) => `${n} kết quả`, noLocked: "Không có khách nào đang bị khóa.", noResult: "Không tìm thấy khách hàng phù hợp.",
    cols: ["Khách hàng", "CCCD", "Số điện thoại", "Tài khoản", "Trạng thái", ""], view: "Xem",
    detail: "Thông tin khách hàng", logged: "Lần xem này được ghi vào nhật ký.",
    f: { cif: "Mã CIF", gender: "Giới tính", dob: "Năm sinh", id: "CCCD", phone: "Số điện thoại", email: "Email", acc: "Tài khoản thanh toán",
      branch: "Chi nhánh", method: "Mở tài khoản qua", code: "Mã hồ sơ", opened: "Ngày mở", last: "Đăng nhập gần nhất", devices: "Thiết bị tin cậy",
      cards: "Số thẻ", fails: "Sai mật khẩu liên tiếp", lockedAt: "Khóa lúc", lockedUntil: "Khóa tạm đến" } as Record<string, string>,
    unlockBtn: "Đề xuất mở khóa", pending: "Đang chờ KSV duyệt mở khóa",
    reqTitle: "Đề xuất mở khóa tài khoản", reqSub: "Khách phải có mặt tại quầy với CCCD gốc. Sau khi gửi, Kiểm soát viên duyệt bằng PIN thì tài khoản mở lại.",
    reason: "Lý do mở khóa", reasonPh: "Ví dụ: Khách đã tìm lại điện thoại, đến quầy yêu cầu mở khóa, CCCD khớp hồ sơ.",
    idCheck: "Tôi đã đối chiếu CCCD gốc của khách, ảnh và thông tin khớp với hồ sơ", send: "Gửi đề xuất", sent: "Đã gửi đề xuất mở khóa, chờ Kiểm soát viên duyệt.",
    history: "Lịch sử yêu cầu mở khóa",
  },
  ust: { PENDING: "Chờ duyệt", APPROVED: "Đã mở khóa", REJECTED: "Từ chối" } as Record<string, string>,
  // KS-06
  ul: {
    title: "Duyệt mở khóa tài khoản", sub: "Yêu cầu do Giao dịch viên lập khi khách đến quầy với CCCD gốc. Duyệt hoặc từ chối bằng PIN 6 số.",
    tabs: { PENDING: "Chờ duyệt", "": "Tất cả" } as Record<string, string>,
    by: (n: string, t: string) => `${n} đề xuất lúc ${t}`, decided: (n: string, t: string) => `${n} xử lý lúc ${t}`,
    approve: "Duyệt mở khóa", reject: "Từ chối", note: "Ghi chú", notePh: "Bắt buộc khi từ chối", none: "Không có yêu cầu nào.",
    askApprove: (n: string) => `Mở khóa tài khoản của ${n}? Khách đăng nhập lại được ngay và nhận SMS thông báo.`,
    askReject: (n: string) => `Từ chối yêu cầu mở khóa của ${n}? Tài khoản tiếp tục bị khóa.`,
    pin: "PIN 6 số của bạn", done: "Đã xử lý yêu cầu.",
  },
  // Hồ sơ đã xử lý
  mr: {
    title: "Hồ sơ tôi đã xử lý", sub: "Mọi hồ sơ bạn đã thẩm định, lập yêu cầu hoặc phê duyệt (mở tài khoản, vay, thẻ, đóng tài khoản, cập nhật thông tin, mở khóa, quốc tế), kèm kết quả của bước sau.",
    filters: { "": "Tất cả", PROPOSE_APPROVE: "Đề xuất duyệt", REQUEST: "Lập yêu cầu", NEEDS_INFO: "Yêu cầu bổ sung", REJECT: "Từ chối", APPROVE: "Đã duyệt", DENY: "KSV từ chối" } as Record<string, string>,
    cols: ["Hồ sơ", "Quyết định của tôi", "Thời gian", "Trạng thái hiện tại", "Bước sau"],
    dec: { PROPOSE_APPROVE: "Đề xuất duyệt", REQUEST: "Lập yêu cầu", NEEDS_INFO: "Yêu cầu bổ sung", REJECT: "Từ chối", APPROVE: "Duyệt", DENY: "Từ chối" } as Record<string, string>,
    st: { PENDING_REVIEW: "Chờ thẩm định", NEEDS_INFO: "Chờ khách bổ sung", WAITING_APPROVAL: "Chờ phê duyệt", APPROVED: "Đã duyệt", REJECTED: "Từ chối", PENDING: "Chờ duyệt", CANCELLED: "Đã rút" } as Record<string, string>,
    waiting: "Đang chờ", pageInfo: (a: number, b: number, n: number) => `Hiển thị ${a}–${b} trên ${n} hồ sơ`,
    kindL: "Loại hồ sơ", from: "Từ", to: "Đến",
    kinds: { "": "Mọi loại hồ sơ", APPLICATION: "Mở tài khoản", LOAN: "Vay", CARD: "Thẻ", CLOSE: "Đóng tài khoản", CHANGE: "Cập nhật thông tin", UNLOCK: "Mở khóa", INTL: "Chuyển tiền quốc tế" } as Record<string, string>,
  },
  // KS-09
  tl: {
    title: "Giao dịch viên", sub: "Khối lượng và chất lượng thẩm định hồ sơ của từng Giao dịch viên (KS-09). Khóa tài khoản nhân viên do Admin thực hiện.",
    days: { 7: "7 ngày", 30: "30 ngày", 90: "90 ngày" } as Record<number, string>,
    cols: ["Giao dịch viên", "Đã thẩm định", "Đề xuất duyệt", "Bổ sung", "Từ chối", "KSV bác đề xuất", "Thời gian TB", "Đề xuất mở khóa", "Khiếu nại đã đóng", "Vay / thẻ / tiết kiệm", ""], late: (n: number) => `${n} quá hạn`,
    online: "Đang trực tuyến", offline: (t: string) => `Đăng nhập gần nhất ${t}`, never: "Chưa đăng nhập", log: "Nhật ký",
    min: (m: number) => m < 1 ? "< 1 phút" : m >= 60 ? `${Math.floor(m / 60)} giờ ${Math.round(m % 60)} phút` : `${Math.round(m)} phút`,
    total: "Tổng", avgNote: "Thời gian TB: từ lúc khách gửi hồ sơ đến lúc GDV thẩm định.",
  },
  // KS-10
  lg: {
    title: "Nhật ký Giao dịch viên", sub: "Thao tác của Giao dịch viên: đăng nhập, thẩm định hồ sơ, tra cứu khách, đề xuất mở khóa (KS-10). Chỉ xem.",
    who: "Tất cả Giao dịch viên", search: "Tìm theo hành động, tên khách, mã hồ sơ",
    cols: ["Thời gian", "Giao dịch viên", "Hành động", "Chi tiết", "IP"],
    act: { LOGIN: "Đăng nhập", LOGOUT: "Đăng xuất", APPLICATION_REVIEW: "Thẩm định hồ sơ", CUSTOMER_VIEW: "Xem thông tin khách", UNLOCK_REQUEST: "Đề xuất mở khóa",
      ACTIVATE: "Kích hoạt tài khoản", PASSWORD_CHANGED: "Đổi mật khẩu", PIN_CHANGED: "Đổi PIN", MFA_ENABLED: "Bật xác thực 2 bước", MFA_DISABLED: "Tắt xác thực 2 bước",
      SESSION_REVOKED: "Đăng xuất máy khác" } as Record<string, string>,
    pageInfo: (a: number, b: number, n: number) => `Hiển thị ${a}–${b} trên ${n} dòng`,
  },
  // KS-08
  al: {
    title: "Cảnh báo bất thường", sub: "Hệ thống chấm điểm rủi ro mỗi lần đăng nhập và chuyển tiền. Điểm từ 70 hoặc tài khoản nhận nghi ngờ thì tạm giữ lệnh chờ Kiểm soát viên (KS-08).",
    tabHolds: "Lệnh tạm giữ", tabAlerts: "Cảnh báo 7 ngày",
    hst: { PENDING: "Chờ xử lý", RELEASED: "Đã giải phóng", CANCELLED: "Đã hủy" } as Record<string, string>,
    kind: { LOGIN: "Đăng nhập", TRANSFER: "Chuyển tiền" } as Record<string, string>,
    level: { HOLD: "Tạm giữ", FACE: "Bắt quét khuôn mặt" } as Record<string, string>,
    reply: { NONE: "Khách chưa trả lời \"Có phải bạn?\"", ME: "Khách xác nhận là mình thực hiện", NOT_ME: "Khách báo không phải mình (đã khóa khẩn cấp)" } as Record<string, string>,
    score: (n: number) => `${n} điểm`, heldAt: (t: string) => `Giữ lúc ${t}`, decided: (n: string, t: string) => `Xử lý bởi ${n} lúc ${t}`,
    release: "Giải phóng", cancel: "Hủy lệnh", back: "Quay lại", note: "Ghi chú", notePh: "Ví dụ: đã gọi khách xác minh qua số đăng ký", pin: "PIN 6 số của bạn",
    releaseAsk: (a: string, n: string) => `Giải phóng lệnh ${a} tới ${n}? Tiền sẽ được chuyển cho người nhận ngay.`,
    cancelAsk: (a: string, n: string) => `Hủy lệnh ${a} của ${n}? Tiền tạm giữ được hoàn lại cho khách và khách nhận thông báo.`,
    noHold: "Không có lệnh nào.", all: "Tất cả", none: "Không có cảnh báo.", view: "Xem khách", count: (h: number, m: number) => `${h} tạm giữ · ${m} bắt quét khuôn mặt`,
  },
  // KS-11
  rp: {
    title: "Báo cáo tổng hợp", sub: "Hồ sơ mở tài khoản theo ngày, tỷ lệ duyệt, thời gian xử lý, yêu cầu mở khóa (KS-11).",
    from: "Từ ngày", to: "Đến ngày", ranges: { 7: "7 ngày", 30: "30 ngày", 90: "90 ngày" } as Record<number, string>,
    k: { submitted: "Hồ sơ gửi", approved: "Đã duyệt", rejected: "Từ chối", rate: "Tỷ lệ duyệt", avg: "Thời gian duyệt TB", unlock: "Mở khóa đã duyệt", alerts: "Cảnh báo đang có", loans: "Khoản vay", cards: "Thẻ", savings: "Sổ tiết kiệm", tickets: "Phiếu khiếu nại", late: "Phiếu quá hạn", holds: "Giao dịch tạm giữ" } as Record<string, string>,
    chart: "Hồ sơ theo ngày", series: { submitted: "Gửi", approved: "Duyệt", rejected: "Từ chối", needs: "Bổ sung" } as Record<string, string>,
    method: "Phương thức mở tài khoản", ekyc: "eKYC", vneid: "VNeID",
    table: "Chi tiết theo ngày", cols: ["Ngày", "Gửi", "Duyệt", "Từ chối", "Bổ sung", "eKYC", "VNeID", "Khoản vay", "Thẻ", "Sổ tiết kiệm", "Khiếu nại", "KN quá hạn", "GD tạm giữ"],
    csv: "Xuất CSV (mở bằng Excel)", hours: (h: number) => h < 1 ? `${Math.max(1, Math.round(h * 60))} phút` : `${h} giờ`, empty: "Không có hồ sơ nào trong khoảng này.",
  },
  // AD-11
  ss: {
    title: "Phiên đăng nhập", sub: "Nhân viên đang đăng nhập hệ thống. Buộc đăng xuất ngay khi thấy phiên lạ hoặc nhân viên quên đăng xuất ở máy chung (AD-11).",
    cols: ["Nhân viên", "Máy", "Đăng nhập lúc", "Hoạt động gần nhất", ""], you: "Phiên của bạn", kick: "Buộc đăng xuất",
    ask: (n: string) => `Buộc đăng xuất phiên của ${n}? Người này phải đăng nhập lại.`, done: "Đã buộc đăng xuất.", none: "Không có phiên nào đang hoạt động.",
    count: (n: number) => `${n} phiên đang hoạt động`, why: "Lý do (nhân viên sẽ thấy)", whyPh: "Ví dụ: quên đăng xuất ở máy dùng chung tại quầy 3",
  },
  // AD-09
  cf: {
    title: "Cấu hình hệ thống", sub: "Tham số bảo mật và hạn mức áp dụng cho toàn hệ thống. Lưu cần OTP và được ghi nhật ký (AD-09).",
    groups: { sec: "Đăng nhập và phiên", money: "Hạn mức và xác thực giao dịch", risk: "Chấm điểm rủi ro (KS-08)" },
    keys: {
      otp_ttl_seconds: ["Thời hạn mã OTP", "giây"], max_login_fails: ["Số lần sai mật khẩu tối đa", "lần"], temp_lock_minutes: ["Khóa tạm khi sai quá số lần", "phút"],
      staff_idle_minutes: ["Nhân viên (cả Admin) tự đăng xuất khi không thao tác", "phút"], customer_idle_minutes: ["Khách tự đăng xuất khi không thao tác", "phút"],
      transfer_max_per_tx: ["Hạn mức tối đa mỗi lần chuyển", "₫"],
      transfer_max_per_day: ["Hạn mức tối đa mỗi ngày", "₫"], face_required_from: ["Bắt buộc xác thực khuôn mặt từ", "₫"], face_required_daily: ["Xác thực khuôn mặt khi tổng trong ngày vượt", "₫"], transfer_min: ["Số tiền chuyển tối thiểu", "₫"],
      risk_ip_new: ["IP lạ (chưa đăng nhập trong 90 ngày)", "điểm"], risk_ip_foreign: ["IP nước ngoài hoặc VPN / proxy", "điểm"], risk_device_new: ["Thiết bị mới dưới 24 giờ", "điểm"],
      risk_gps_far: ["Vị trí cách lần trước trên 100 km", "điểm"], risk_amount_big: ["Số tiền từ 5 lần trung bình 30 ngày", "điểm"], risk_night: ["Giao dịch 0h–5h", "điểm"],
      risk_payee_new: ["Người nhận mới", "điểm"], risk_login_fail: ["Đăng nhập sai từ 3 lần trong 24 giờ", "điểm"], risk_face_fail: ["Khuôn mặt sai từ 2 lần trong 24 giờ", "điểm"],
      risk_warn_from: ["Ngưỡng cảnh báo, bắt quét khuôn mặt", "điểm"], risk_hold_from: ["Ngưỡng tạm giữ chờ Kiểm soát viên", "điểm"],
    } as Record<string, [string, string]>,
    range: (a: string, b: string) => `Cho phép ${a} – ${b}`, by: (n: string, t: string) => `Sửa bởi ${n} lúc ${t}`, def: "Giá trị mặc định",
    save: "Lưu thay đổi", reset: "Bỏ thay đổi", changed: (n: number) => `${n} thay đổi chưa lưu`, saved: "Đã lưu cấu hình. Áp dụng ngay cho các lượt đăng nhập và giao dịch mới.",
    note: "Mật khẩu tạm của nhân viên và khách cố định 24 giờ. Ngưỡng tạm giữ phải lớn hơn ngưỡng cảnh báo.",
  },
};

// Kiểu O: kiểu của bộ chữ (lấy từ bản tiếng Việt)
type O = typeof vi;

const en: O = {
  cancel: "Cancel", close: "Close", confirm: "Confirm", next: "Continue", none: "No data.",
  role: { TELLER: "Teller", SUPERVISOR: "Supervisor", ADMIN: "Admin" },
  cst: { ACTIVE: "Active", LOCKED: "Locked", TEMP_LOCKED: "Temporarily locked", PENDING_ACTIVATE: "Not activated" },
  lockReason: { SELF: "Emergency lock by customer", FAILED_LOGIN: "Too many wrong passwords", STAFF: "Locked by bank" },
  pin6: "Your 6-digit PIN",
  cu: {

    balTitle: "Account balances", balCheck: "Customer present, original ID checked", balBtn: "Show balances",    title: "Customer lookup", sub: "Search by name (accents optional), phone, ID, account number or CIF. Sensitive data is masked (GD-07).",
    search: "Name, phone, ID, account number, CIF…", btn: "Search", min: "Enter at least 3 characters",
    lockedTitle: "Locked customers", lockedSub: "No keyword yet: showing locked accounts that may need unlocking.",
    results: n => `${n} result(s)`, noLocked: "No customer is locked.", noResult: "No matching customer.",
    cols: ["Customer", "ID", "Phone", "Account", "Status", ""], view: "View",
    detail: "Customer details", logged: "This view is recorded in the log.",
    f: { cif: "CIF", gender: "Gender", dob: "Birth year", id: "ID number", phone: "Phone", email: "Email", acc: "Payment account",
      branch: "Branch", method: "Opened via", code: "Application", opened: "Opened on", last: "Last sign-in", devices: "Trusted devices",
      cards: "Cards", fails: "Consecutive wrong passwords", lockedAt: "Locked at", lockedUntil: "Temporarily locked until" },
    unlockBtn: "Request unlock", pending: "Unlock awaiting supervisor approval",
    reqTitle: "Request account unlock", reqSub: "The customer must be at the counter with their original ID card. A supervisor approves with their PIN.",
    reason: "Reason", reasonPh: "e.g. Customer found their phone, came to the branch, ID card matches the record.",
    idCheck: "I have checked the customer's original ID card and it matches the record", send: "Send request", sent: "Unlock request sent, awaiting supervisor approval.",
    history: "Unlock request history",
  },
  ust: { PENDING: "Pending", APPROVED: "Unlocked", REJECTED: "Rejected" },
  ul: {
    title: "Unlock approvals", sub: "Requests created by tellers when customers come with their original ID card. Approve or reject with your 6-digit PIN.",
    tabs: { PENDING: "Pending", "": "All" },
    by: (n, t) => `Requested by ${n} at ${t}`, decided: (n, t) => `Decided by ${n} at ${t}`,
    approve: "Approve unlock", reject: "Reject", note: "Note", notePh: "Required when rejecting", none: "No requests.",
    askApprove: n => `Unlock ${n}'s account? They can sign in again immediately and get an SMS.`,
    askReject: n => `Reject the unlock request for ${n}? The account stays locked.`,
    pin: "Your 6-digit PIN", done: "Request processed.",
  },
  mr: {
    title: "My processed files", sub: "Applications you reviewed or approved, with the result of the next step.",
    filters: { "": "All", PROPOSE_APPROVE: "Proposed approval", REQUEST: "Submitted request", NEEDS_INFO: "Asked for info", REJECT: "Rejected", APPROVE: "Approved", DENY: "Denied" },
    cols: ["Application", "My decision", "Time", "Current status", "Next step"],
    dec: { PROPOSE_APPROVE: "Proposed approval", REQUEST: "Submitted request", NEEDS_INFO: "Asked for info", REJECT: "Rejected", APPROVE: "Approved", DENY: "Denied" },
    st: { PENDING_REVIEW: "Awaiting review", NEEDS_INFO: "Awaiting customer", WAITING_APPROVAL: "Awaiting approval", APPROVED: "Approved", REJECTED: "Rejected", PENDING: "Pending", CANCELLED: "Withdrawn" },
    waiting: "Pending", pageInfo: (a, b, n) => `Showing ${a}–${b} of ${n} files`,
    kindL: "File type", from: "From", to: "To",
    kinds: { "": "All file types", APPLICATION: "Account opening", LOAN: "Loan", CARD: "Card", CLOSE: "Account closing", CHANGE: "Detail update", UNLOCK: "Unlock", INTL: "International transfer" },
  },
  tl: {
    title: "Tellers", sub: "Review volume and quality per teller (KS-09). Locking staff accounts is done by the admin.",
    days: { 7: "7 days", 30: "30 days", 90: "90 days" },
    cols: ["Teller", "Reviewed", "Proposed", "Info asked", "Rejected", "Overturned", "Avg time", "Unlock requests", "Tickets closed", "Loans / cards / savings", ""], late: (n: number) => `${n} overdue`,
    online: "Online now", offline: t => `Last sign-in ${t}`, never: "Never signed in", log: "Log",
    min: m => m < 1 ? "< 1m" : m >= 60 ? `${Math.floor(m / 60)}h ${Math.round(m % 60)}m` : `${Math.round(m)}m`,
    total: "Total", avgNote: "Avg time: from submission to teller review.",
  },
  lg: {
    title: "Teller log", sub: "Teller actions: sign-ins, reviews, customer lookups, unlock requests (KS-10). Read-only.",
    who: "All tellers", search: "Search action, customer, application",
    cols: ["Time", "Teller", "Action", "Details", "IP"],
    act: { LOGIN: "Signed in", LOGOUT: "Signed out", APPLICATION_REVIEW: "Reviewed application", CUSTOMER_VIEW: "Viewed customer", UNLOCK_REQUEST: "Requested unlock",
      ACTIVATE: "Activated account", PASSWORD_CHANGED: "Changed password", PIN_CHANGED: "Changed PIN", MFA_ENABLED: "Turned on 2-step", MFA_DISABLED: "Turned off 2-step",
      SESSION_REVOKED: "Signed out another computer" },
    pageInfo: (a, b, n) => `Showing ${a}–${b} of ${n} rows`,
  },
  al: {
    title: "Risk alerts", sub: "Every sign-in and transfer gets a risk score. A score of 70+ or a suspicious recipient account holds the transfer for a supervisor (KS-08).",
    tabHolds: "Held transfers", tabAlerts: "Alerts (7 days)",
    hst: { PENDING: "Pending", RELEASED: "Released", CANCELLED: "Cancelled" },
    kind: { LOGIN: "Sign-in", TRANSFER: "Transfer" },
    level: { HOLD: "Held", FACE: "Face scan required" },
    reply: { NONE: "Customer hasn't answered \"Was it you?\"", ME: "Customer confirmed it was them", NOT_ME: "Customer said it wasn't them (account locked)" },
    score: n => `${n} pts`, heldAt: t => `Held at ${t}`, decided: (n, t) => `Handled by ${n} at ${t}`,
    release: "Release", cancel: "Cancel order", back: "Back", note: "Note", notePh: "e.g. called the customer on their registered number", pin: "Your 6-digit PIN",
    releaseAsk: (a, n) => `Release the ${a} transfer to ${n}? The money goes to the recipient right away.`,
    cancelAsk: (a, n) => `Cancel ${n}'s ${a} transfer? The held money is refunded and the customer is notified.`,
    noHold: "No transfers.", all: "All", none: "No alerts.", view: "View customer", count: (h, m) => `${h} held · ${m} face scan`,
  },
  rp: {
    title: "Reports", sub: "Account applications per day, approval rate, processing time, unlock requests (KS-11).",
    from: "From", to: "To", ranges: { 7: "7 days", 30: "30 days", 90: "90 days" },
    k: { submitted: "Submitted", approved: "Approved", rejected: "Rejected", rate: "Approval rate", avg: "Avg approval time", unlock: "Unlocks approved", alerts: "Open alerts", loans: "Loans", cards: "Cards", savings: "Savings", tickets: "Tickets", late: "Overdue tickets", holds: "Held transfers" },
    chart: "Applications per day", series: { submitted: "Submitted", approved: "Approved", rejected: "Rejected", needs: "Info asked" },
    method: "Onboarding method", ekyc: "eKYC", vneid: "VNeID",
    table: "Daily details", cols: ["Date", "Submitted", "Approved", "Rejected", "Info asked", "eKYC", "VNeID", "Loans", "Cards", "Savings", "Tickets", "Overdue", "Held transfers"],
    csv: "Export CSV (opens in Excel)", hours: h => h < 1 ? `${Math.max(1, Math.round(h * 60))} min` : `${h} h`, empty: "No applications in this range.",
  },
  ss: {
    title: "Sessions", sub: "Staff currently signed in. Force sign-out on unknown sessions or shared computers (AD-11).",
    cols: ["Staff", "Computer", "Signed in", "Last active", ""], you: "Your session", kick: "Force sign-out",
    ask: n => `Force sign-out ${n}? They will need to sign in again.`, done: "Signed out.", none: "No active sessions.",
    count: n => `${n} active session(s)`, why: "Reason (shown to the staff member)", whyPh: "e.g. left signed in on the shared counter 3 computer",
  },
  cf: {
    title: "System settings", sub: "Security and limit parameters for the whole system. Saving requires an OTP and is logged (AD-09).",
    groups: { sec: "Sign-in and sessions", money: "Limits and transaction verification", risk: "Risk scoring (KS-08)" },
    keys: {
      otp_ttl_seconds: ["OTP validity", "seconds"], max_login_fails: ["Max wrong passwords", "times"], temp_lock_minutes: ["Temporary lock after too many", "minutes"],
      staff_idle_minutes: ["Staff (incl. Admin) inactivity sign-out", "minutes"], customer_idle_minutes: ["Customer inactivity sign-out", "minutes"],
      transfer_max_per_tx: ["Max per transfer", "₫"],
      transfer_max_per_day: ["Max per day", "₫"], face_required_from: ["Face verification required from", "₫"], face_required_daily: ["Face verification when daily total exceeds", "₫"], transfer_min: ["Minimum transfer amount", "₫"],
      risk_ip_new: ["New IP (not seen in 90 days)", "points"], risk_ip_foreign: ["Foreign IP or VPN / proxy", "points"], risk_device_new: ["Device added under 24 hours ago", "points"],
      risk_gps_far: ["Location over 100 km from last time", "points"], risk_amount_big: ["Amount 5× the 30-day average", "points"], risk_night: ["Transfer between 0:00 and 5:00", "points"],
      risk_payee_new: ["New recipient", "points"], risk_login_fail: ["3+ wrong passwords in 24 hours", "points"], risk_face_fail: ["2+ face mismatches in 24 hours", "points"],
      risk_warn_from: ["Warning threshold (face scan)", "points"], risk_hold_from: ["Hold threshold (supervisor review)", "points"],
    },
    range: (a, b) => `Allowed ${a} – ${b}`, by: (n, t) => `Changed by ${n} at ${t}`, def: "Default value",
    save: "Save changes", reset: "Discard", changed: n => `${n} unsaved change(s)`, saved: "Settings saved. Applied to new sign-ins and transactions.",
    note: "Temporary passwords for staff and customers are fixed at 24 hours. The hold threshold must be above the warning threshold.",
  },
};

// Hook useO: lấy bộ chữ theo ngôn ngữ đang dùng
export function useO() {
  const { lang } = useT();
  return lang === "en" ? en : vi;
}
