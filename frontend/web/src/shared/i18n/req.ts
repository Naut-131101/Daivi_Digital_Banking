// Chữ của các nghiệp vụ tại quầy và phê duyệt: cập nhật thông tin khách (GD-08, KS-06), khuôn mặt tại quầy (GD-12),
// hàng chờ phê duyệt (KS-03), khiếu nại / tra soát (GD-09 phía nhân viên, U-31 phía khách).
import { useT } from "@/shared/i18n";

const vi = {
  cancel: "Hủy", close: "Đóng", send: "Gửi", back: "Quay lại", next: "Tiếp tục",
  field: {
    full_name: "Họ tên", id_number: "Số CCCD", id_issue_date: "Ngày cấp CCCD", id_expiry: "Ngày hết hạn CCCD", address: "Nơi thường trú",
    current_address: "Nơi ở hiện tại", phone: "Số điện thoại nhận OTP", email: "Email", occupation: "Nghề nghiệp",
  } as Record<string, string>,
  doc: { CCCD: "CCCD mới", GIAY_XAC_NHAN: "Giấy xác nhận của cơ quan có thẩm quyền", KHAC: "Giấy tờ khác" } as Record<string, string>,
  rst: { PENDING: "Chờ duyệt", APPROVED: "Đã duyệt", REJECTED: "Từ chối", CANCELLED: "Đã rút" } as Record<string, string>,
  // GD-08
  ch: {
    pin: "PIN 6 số của bạn",
    btn: "Cập nhật thông tin", title: "Cập nhật thông tin khách hàng",
    sub: "Khách có mặt tại quầy. Chọn thông tin cần đổi, nhập giá trị mới đúng như chứng từ. Kiểm soát viên duyệt bằng PIN thì hồ sơ mới thay đổi.",
    pick: "Thông tin cần đổi", current: "Hiện tại", newVal: "Giá trị mới", identity: "Định danh: cần CCCD mới",
    phoneNote: "Đổi số điện thoại: khách bị đăng xuất mọi nơi, SMS báo về cả số cũ và số mới.",
    docType: "Loại chứng từ", docImg: "Ảnh chứng từ", docPick: "Chụp hoặc chọn ảnh", docChange: "Đổi ảnh",
    reason: "Lý do", reasonPh: "Ví dụ: Khách đổi CCCD do hết hạn, mang CCCD gốc đến quầy.",
    idCheck: "Tôi đã đối chiếu CCCD gốc của khách, ảnh và thông tin khớp với người đến quầy",
    submit: "Gửi Kiểm soát viên duyệt", sent: (c: string) => `Đã gửi yêu cầu ${c}, chờ Kiểm soát viên duyệt.`,
    pending: "Đang có yêu cầu cập nhật chờ duyệt", history: "Yêu cầu cập nhật thông tin", withdraw: "Rút yêu cầu", withdrawn: "Đã rút yêu cầu.",
    noneSelected: "Chọn ít nhất một thông tin cần đổi",
  },
  // GD-12
  fc: {
    btn: "Đăng ký khuôn mặt", title: "Đăng ký khuôn mặt tại quầy",
    sub: "Dùng cho đăng nhập trên điện thoại mới và giao dịch lớn. Khách nhìn thẳng camera, không đeo kính râm, khẩu trang.",
    now: "Khuôn mặt hiện tại", none: "Chưa có", src: { EKYC: "eKYC khi mở tài khoản", VNEID: "VNeID", COUNTER: "Tại quầy" } as Record<string, string>,
    by: (n: string, t: string) => `${n} · ${t}`,
    idCheck: "Tôi đã đối chiếu CCCD gốc, người trước camera đúng là khách",
    start: "Bật camera", shoot: "Chụp", again: "Chụp lại", save: "Lưu khuôn mặt", shooting: "Đang chụp…", shootPose: (p: string) => `Chụp: ${p}`, pose: { STRAIGHT: "Nhìn thẳng", LEFT: "Quay trái", RIGHT: "Quay phải" } as Record<string, string>,
    noCam: "Không mở được camera. Kiểm tra quyền camera của trình duyệt hoặc cắm camera quầy.",
    done: "Đã lưu khuôn mặt cho khách.",
  },
  // KS-06 (đổi thông tin)
  ap: {
    title: "Duyệt cập nhật thông tin", sub: "Yêu cầu do Giao dịch viên lập tại quầy. Đối chiếu ảnh chứng từ với giá trị mới, rồi duyệt hoặc từ chối bằng PIN 6 số.",
    tabs: { PENDING: "Chờ duyệt", "": "Tất cả" } as Record<string, string>, none: "Không có yêu cầu nào.",
    by: (n: string, t: string) => `${n} lập lúc ${t}`, decided: (n: string, t: string) => `${n} xử lý lúc ${t}`,
    view: "Xem và duyệt", detail: (c: string) => `Yêu cầu ${c}`, old: "Hiện tại", nw: "Đề nghị đổi thành",
    approve: "Duyệt", reject: "Từ chối", note: "Ghi chú", notePh: "Bắt buộc khi từ chối", pin: "PIN 6 số của bạn", done: "Đã xử lý yêu cầu.",
    self: "Bạn không tự duyệt yêu cầu của chính mình.",
  },
  // KS-03
  q: {
    title: "Hàng chờ phê duyệt", sub: "Mọi việc đang chờ Kiểm soát viên: hồ sơ mở tài khoản, mở khóa, cập nhật thông tin, điều chỉnh sổ cái. Mở một mục để xử lý.",
    kinds: { "": "Tất cả", APPLICATION: "Mở tài khoản", UNLOCK: "Mở khóa", CHANGE: "Cập nhật thông tin", ADJUST: "Điều chỉnh sổ cái", LOAN: "Vay", CARD: "Thẻ tín dụng", CLOSE: "Đóng tài khoản", INTL: "Chuyển tiền quốc tế", ACCOUNT: "Mở thêm tài khoản", HOLD: "Giao dịch tạm giữ" } as Record<string, string>,
    score: (n: number) => `${n} điểm rủi ro`, viewing: (n: string) => `${n} đang xem`,
    adj: { CREDIT: "Ghi có", DEBIT: "Ghi nợ" } as Record<string, string>, approved: (n: number) => `đã duyệt ${n}/2`,
    search: "Tìm theo mã hoặc tên khách", sort: { old: "Chờ lâu nhất trước", new: "Mới nhất trước" } as Record<string, string>,
    cols: ["Loại", "Mã", "Khách hàng", "Nội dung", "Người đề xuất", "Đã chờ", ""], open: "Xử lý", none: "Không có việc nào đang chờ.",
    wait: (h: number) => h < 1 ? "< 1 giờ" : h < 24 ? `${Math.floor(h)} giờ` : `${Math.floor(h / 24)} ngày ${Math.floor(h % 24)} giờ`,
    late: "Quá 24 giờ", method: { EKYC: "Qua eKYC", VNEID: "Qua VNeID" } as Record<string, string>,
  },
  // Khiếu nại, tra soát (dùng chung khách và nhân viên)
  tk: {
    legal: (d: string) => `Sắp tới trần quy định ${d}`, legalMax: (d: string) => `Trần quy định ${d}`,
    cat: { INQUIRY: "Tra soát giao dịch", CARD: "Thẻ", ACCOUNT: "Tài khoản", APP: "Ứng dụng, web", SERVICE: "Thái độ phục vụ", OTHER: "Khác" } as Record<string, string>,
    st: { OPEN: "Mới", IN_PROGRESS: "Đang xử lý", WAITING_CUSTOMER: "Chờ khách bổ sung", FORWARDED: "Đã gửi ngân hàng nhận", RESOLVED: "Đã đóng" } as Record<string, string>,
    res: { ACCEPTED: "Khiếu nại đúng, đã khắc phục", REJECTED: "Không có sai sót", INFO: "Đã giải đáp" } as Record<string, string>,
    due: (d: string) => `Hạn xử lý ${d}`, overdue: "Quá hạn", sys: "DAIVI", me: "Bạn", bank: "DAIVI", cust: "Khách hàng",
    tx: "Giao dịch cần tra soát", unread: "Có tin mới",
  },
  // GD-09
  gs: {
    title: "Khiếu nại, tra soát", sub: "Phiếu khách gửi từ web, app. Nhận phiếu, trả lời, gửi ngân hàng nhận nếu là tra soát chuyển tiền đi, rồi đóng phiếu kèm kết quả.",
    tabs: { ACTIVE: "Đang mở", OPEN: "Mới", WAITING_CUSTOMER: "Chờ khách", OVERDUE: "Quá hạn", MINE: "Của tôi", RESOLVED: "Đã đóng" } as Record<string, string>,
    search: "Tìm theo mã phiếu, tên khách, tiêu đề", none: "Không có phiếu nào.",
    cols: ["Phiếu", "Khách hàng", "Loại", "Trạng thái", "Hạn xử lý", "Người xử lý"],
    take: "Nhận xử lý", takenBy: (n: string) => `${n} đang xử lý`, reply: "Trả lời khách", replyPh: "Nội dung gửi khách…",
    askMore: "Yêu cầu khách bổ sung", forward: "Gửi ngân hàng nhận", forwardAsk: "Gửi yêu cầu tra soát giao dịch này tới ngân hàng nhận qua NAPAS?",
    closeT: "Đóng phiếu", result: "Kết quả", resultBody: "Nội dung kết quả gửi khách", resultPh: "Ví dụ: Ngân hàng nhận đã ghi có cho người nhận lúc 10:20 ngày 26/11.",
    rated: (n: number) => `Khách đánh giá ${n}/5`, adjust: "Đề xuất điều chỉnh tiền", attach: "Ảnh", sent: "Đã gửi.", closed: "Đã đóng phiếu.",
  },
  // U-31
  cs: {
    menu: "Hỗ trợ", title: "Hỗ trợ, khiếu nại", sub: "Gửi tra soát giao dịch hoặc khiếu nại. DAIVI phản hồi trong hạn ghi trên phiếu, có thông báo khi có tin mới.",
    create: "Gửi yêu cầu mới", tabs: { "": "Tất cả", ACTIVE: "Đang xử lý", RESOLVED: "Đã đóng" } as Record<string, string>,
    none: "Bạn chưa gửi yêu cầu nào.", newTitle: "Gửi yêu cầu hỗ trợ",
    cat: "Loại vấn đề", subject: "Tiêu đề", subjectPh: "Ví dụ: Chuyển tiền chưa tới người nhận", pickTx: "Chọn giao dịch (60 ngày gần nhất)", noTx: "Không có giao dịch nào trong 60 ngày.",
    body: "Mô tả chi tiết", bodyPh: "Mô tả rõ vấn đề: thời gian, số tiền, điều bạn mong muốn…", count: (n: number) => `${n}/2000`,
    img: "Ảnh minh chứng (không bắt buộc)", imgPick: "Chọn ảnh", imgDel: "Bỏ ảnh",
    submit: "Gửi yêu cầu", sent: (c: string) => `Đã gửi phiếu ${c}.`, replyPh: "Nhập nội dung trả lời…", closedNote: "Phiếu đã đóng. Gửi yêu cầu mới nếu vấn đề chưa được giải quyết.",
    rate: "Đánh giá kết quả xử lý", rateNote: "Góp ý thêm (không bắt buộc)", rateSend: "Gửi đánh giá", thanks: "Cảm ơn bạn đã đánh giá.",
    waitMore: "DAIVI cần bạn bổ sung thông tin. Trả lời ngay bên dưới.",
  },
};

const en: typeof vi = {
  cancel: "Cancel", close: "Close", send: "Send", back: "Back", next: "Continue",
  field: {
    full_name: "Full name", id_number: "ID number", id_issue_date: "ID issue date", id_expiry: "ID expiry date", address: "Permanent address",
    current_address: "Current address", phone: "OTP phone number", email: "Email", occupation: "Occupation",
  },
  doc: { CCCD: "New citizen ID card", GIAY_XAC_NHAN: "Official confirmation letter", KHAC: "Other document" },
  rst: { PENDING: "Pending", APPROVED: "Approved", REJECTED: "Rejected", CANCELLED: "Withdrawn" },
  ch: {
    pin: "Your 6-digit PIN",
    btn: "Update details", title: "Update customer details",
    sub: "The customer is at the counter. Pick what changes and enter the new values exactly as on the document. Details change once a Supervisor approves with their PIN.",
    pick: "Details to change", current: "Current", newVal: "New value", identity: "Identity: needs a new ID card",
    phoneNote: "Changing the phone signs the customer out everywhere and texts both the old and new numbers.",
    docType: "Document type", docImg: "Document photo", docPick: "Take or choose a photo", docChange: "Change photo",
    reason: "Reason", reasonPh: "e.g. Customer renewed their expired ID card and brought it to the counter.",
    idCheck: "I checked the customer's original ID card; the photo and details match the person at the counter",
    submit: "Send for approval", sent: c => `Request ${c} sent for Supervisor approval.`,
    pending: "An update request is waiting for approval", history: "Detail update requests", withdraw: "Withdraw", withdrawn: "Request withdrawn.",
    noneSelected: "Pick at least one detail to change",
  },
  fc: {
    btn: "Register face", title: "Register face at the counter",
    sub: "Used for sign-in on a new phone and large transfers. The customer looks straight at the camera, no sunglasses or mask.",
    now: "Current face", none: "None", src: { EKYC: "eKYC at sign-up", VNEID: "VNeID", COUNTER: "At the counter" },
    by: (n, t) => `${n} · ${t}`,
    idCheck: "I checked the original ID card; the person on camera is the customer",
    start: "Turn on camera", shoot: "Capture", again: "Retake", save: "Save face", shooting: "Capturing…", shootPose: (p: string) => `Capture: ${p}`, pose: { STRAIGHT: "Look straight", LEFT: "Turn left", RIGHT: "Turn right" },
    noCam: "Could not open the camera. Check the browser's camera permission or plug in the counter camera.",
    done: "Face saved for the customer.",
  },
  ap: {
    title: "Approve detail updates", sub: "Requests made by Tellers at the counter. Compare the document photo with the new values, then approve or reject with your 6-digit PIN.",
    tabs: { PENDING: "Pending", "": "All" }, none: "No requests.",
    by: (n, t) => `${n} at ${t}`, decided: (n, t) => `${n} decided at ${t}`,
    view: "Review", detail: c => `Request ${c}`, old: "Current", nw: "Change to",
    approve: "Approve", reject: "Reject", note: "Note", notePh: "Required when rejecting", pin: "Your 6-digit PIN", done: "Request handled.",
    self: "You can't approve your own request.",
  },
  q: {
    title: "Approval queue", sub: "Everything waiting for a Supervisor: account applications, unlocks, detail updates, ledger adjustments. Open an item to handle it.",
    kinds: { "": "All", APPLICATION: "New account", UNLOCK: "Unlock", CHANGE: "Detail update", ADJUST: "Ledger adjustment", LOAN: "Loan", CARD: "Credit card", CLOSE: "Account closure", INTL: "International transfer", ACCOUNT: "Extra account", HOLD: "Held transfer" },
    score: (n: number) => `risk ${n}`, viewing: (n: string) => `${n} is viewing`,
    adj: { CREDIT: "Credit", DEBIT: "Debit" }, approved: n => `${n}/2 approved`,
    search: "Search code or customer name", sort: { old: "Oldest first", new: "Newest first" },
    cols: ["Type", "Code", "Customer", "Summary", "Requested by", "Waiting", ""], open: "Handle", none: "Nothing is waiting.",
    wait: h => h < 1 ? "< 1h" : h < 24 ? `${Math.floor(h)}h` : `${Math.floor(h / 24)}d ${Math.floor(h % 24)}h`,
    late: "Over 24 hours", method: { EKYC: "Via eKYC", VNEID: "Via VNeID" },
  },
  tk: {
    legal: (d: string) => `Legal limit soon: ${d}`, legalMax: (d: string) => `Legal limit ${d}`,
    cat: { INQUIRY: "Transaction inquiry", CARD: "Card", ACCOUNT: "Account", APP: "App, website", SERVICE: "Service", OTHER: "Other" },
    st: { OPEN: "New", IN_PROGRESS: "In progress", WAITING_CUSTOMER: "Waiting for customer", FORWARDED: "Sent to receiving bank", RESOLVED: "Closed" },
    res: { ACCEPTED: "Valid, fixed", REJECTED: "No error found", INFO: "Answered" },
    due: d => `Due ${d}`, overdue: "Overdue", sys: "DAIVI", me: "You", bank: "DAIVI", cust: "Customer",
    tx: "Transaction in question", unread: "New reply",
  },
  gs: {
    title: "Complaints & inquiries", sub: "Tickets customers send from web and app. Take a ticket, reply, send to the receiving bank for outgoing transfers, then close with a result.",
    tabs: { ACTIVE: "Open", OPEN: "New", WAITING_CUSTOMER: "Waiting", OVERDUE: "Overdue", MINE: "Mine", RESOLVED: "Closed" },
    search: "Search ticket code, customer, subject", none: "No tickets.",
    cols: ["Ticket", "Customer", "Type", "Status", "Due", "Handled by"],
    take: "Take ticket", takenBy: n => `${n} is handling`, reply: "Reply", replyPh: "Message to the customer…",
    askMore: "Ask for more info", forward: "Send to receiving bank", forwardAsk: "Send an inquiry for this transaction to the receiving bank via NAPAS?",
    closeT: "Close ticket", result: "Result", resultBody: "Result message to the customer", resultPh: "e.g. The receiving bank credited the recipient at 10:20 on 26/11.",
    rated: n => `Customer rated ${n}/5`, adjust: "Propose money adjustment", attach: "Photo", sent: "Sent.", closed: "Ticket closed.",
  },
  cs: {
    menu: "Support", title: "Support & complaints", sub: "File a transaction inquiry or a complaint. DAIVI replies by the due date on the ticket and notifies you of new replies.",
    create: "New request", tabs: { "": "All", ACTIVE: "In progress", RESOLVED: "Closed" },
    none: "You have no requests yet.", newTitle: "New support request",
    cat: "Issue type", subject: "Subject", subjectPh: "e.g. Transfer not received", pickTx: "Pick a transaction (last 60 days)", noTx: "No transactions in the last 60 days.",
    body: "Details", bodyPh: "Describe the issue: time, amount, what you expect…", count: n => `${n}/2000`,
    img: "Photo (optional)", imgPick: "Choose photo", imgDel: "Remove",
    submit: "Send request", sent: c => `Ticket ${c} sent.`, replyPh: "Type your reply…", closedNote: "This ticket is closed. Send a new request if the issue isn't solved.",
    rate: "Rate how we handled it", rateNote: "Comments (optional)", rateSend: "Send rating", thanks: "Thanks for your rating.",
    waitMore: "DAIVI needs more information. Reply below.",
  },
};

// Hook useR: lấy bộ chữ theo ngôn ngữ đang dùng
export function useR() {
  const { lang } = useT();
  return lang === "en" ? en : vi;
}
