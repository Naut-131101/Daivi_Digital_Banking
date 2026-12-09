// Chữ của Sổ cái, đối soát (KS-07) và Điều chỉnh sổ cái (KS-05: GDV đề xuất, 2 KSV duyệt).
import { useT } from "@/shared/i18n";

const vi = {
  cancel: "Hủy", close: "Đóng", back: "Quay lại",
  kind: { ASSET: "Tài sản", LIABILITY: "Nợ phải trả", INCOME: "Thu nhập", EXPENSE: "Chi phí" } as Record<string, string>,
  src: { OPENING: "Số dư đầu kỳ", TXN: "Giao dịch", ADJUST: "Điều chỉnh" } as Record<string, string>,
  dir: { CREDIT: "Ghi có (hoàn tiền cho khách)", DEBIT: "Ghi nợ (thu hồi từ khách)" } as Record<string, string>,
  dirShort: { CREDIT: "Ghi có", DEBIT: "Ghi nợ" } as Record<string, string>,
  st: { PENDING: "Chờ duyệt", APPROVED: "Đã ghi sổ", REJECTED: "Từ chối", CANCELLED: "Đã rút" } as Record<string, string>,
  // KS-07
  lg: {
    title: "Sổ cái và đối soát", sub: "Bảng cân đối phát sinh theo ngày, kiểm tra tổng Nợ bằng tổng Có, đối chiếu số dư tài khoản khách, chốt đối soát bằng PIN. Sổ cái chỉ ghi thêm.",
    date: "Ngày", today: "Hôm nay", export: "Xuất file đối soát", closeDay: "Chốt đối soát ngày",
    tDebit: "Tổng phát sinh Nợ", tCredit: "Tổng phát sinh Có", diff: "Chênh lệch", status: "Trạng thái",
    ok: "Khớp", bad: "Lệch", closedBy: (n: string, t: string) => `Đã chốt bởi ${n} lúc ${t}`, notClosed: "Chưa chốt",
    reconTitle: (n: number) => `Chờ đối soát (${n})`, reconSub: "Khoản lệch của các ngày đã chốt, treo ở TK 4599. Xử lý bằng đề xuất điều chỉnh (KS-05), duyệt xong nhập mã đề xuất để đóng khoản.",
    reconCols: ["Ngày chốt", "Kiểm tra lệch", "Số tiền", "Giải trình", ""], reconResolve: "Đã xử lý", reconCode: "Mã đề xuất điều chỉnh đã duyệt", reconDone: "Đã đóng khoản chờ đối soát.",
    checks: {
      DAY_BALANCED: "Tổng Nợ bằng tổng Có trong ngày",
      ENTRIES_BALANCED: "Từng bút toán cân Nợ / Có",
      INTERNAL_ZERO: "Tài khoản 5191 (chuyển nội bộ) về 0 cuối ngày",
      SUBLEDGER: "Số dư tài khoản khách khớp sổ chi tiết 4211 (hiện tại)",
    } as Record<string, string>,
    checkTitle: "Kiểm tra đối soát", tb: "Bảng cân đối phát sinh",
    cols: ["Tài khoản", "Tên", "Loại", "Số dư đầu ngày", "Phát sinh Nợ", "Phát sinh Có", "Số dư cuối ngày"],
    dr: "Nợ", cr: "Có", sum: "Cộng", none: "Không có bút toán nào trong ngày.",
    entries: "Bút toán trong ngày", allGl: "Mọi tài khoản", search: "Tìm số bút toán, số tài khoản khách, diễn giải",
    ecols: ["Thời gian", "Số bút toán", "Tài khoản", "TK khách", "Nợ", "Có", "Diễn giải"],
    mm: (a: string, b: string, l: string) => `TK ${a}: số dư ${b}, sổ cái ${l}`,
    closeTitle: "Chốt đối soát", closeSub: (d: string) => `Xác nhận đã đối soát sổ cái ngày ${d}. Sau khi chốt không chốt lại được.`,
    closeIssues: (n: number) => `Còn ${n} mục lệch: ghi giải trình trước khi chốt.`,
    note: "Giải trình", notePh: "Nguyên nhân chênh lệch, hướng xử lý…", pin: "PIN 6 số của bạn", closed: "Đã chốt đối soát.",
  },
  // KS-05
  ad: {
    title: "Điều chỉnh sổ cái", subT: "Đề xuất ghi có / ghi nợ tài khoản khách khi xử lý khiếu nại, tra soát. Đến 50 triệu cần 1 Kiểm soát viên duyệt, trên 50 triệu cần 2 Kiểm soát viên khác nhau.",
    subV: "Đề xuất do Giao dịch viên lập. Đến 50 triệu 1 Kiểm soát viên duyệt bằng PIN, trên 50 triệu cần 2 người khác nhau; 1 người từ chối là đóng đề xuất.",
    create: "Đề xuất điều chỉnh", tabs: { PENDING: "Chờ duyệt", "": "Tất cả", APPROVED: "Đã ghi sổ", REJECTED: "Từ chối" } as Record<string, string>,
    none: "Không có đề xuất nào.", cols: ["Đề xuất", "Tài khoản khách", "Loại", "Số tiền", "Đối ứng", "Duyệt", "Trạng thái"],
    acc: "Số tài khoản khách", accPh: "Nhập số tài khoản", find: "Kiểm tra", holder: "Chủ tài khoản",
    direction: "Loại điều chỉnh", amount: "Số tiền", contra: "Tài khoản đối ứng", reason: "Lý do",
    reasonPh: "Ví dụ: Hoàn 150.000 ₫ phí thu nhầm theo phiếu KN123456, đã đối chiếu sao kê.",
    ticket: "Phiếu khiếu nại liên quan", doc: "Ảnh chứng từ (không bắt buộc)", pick: "Chọn ảnh",
    submit: "Gửi đề xuất", sent: (c: string) => `Đã gửi đề xuất ${c}.`,
    detail: (c: string) => `Đề xuất ${c}`, by: (n: string, t: string) => `${n} lập lúc ${t}`,
    steps: "Lượt duyệt", step: (i: number) => `Kiểm soát viên ${i}`, waiting: "Đang chờ", posted: (r: string) => `Đã ghi sổ, mã giao dịch ${r}`,
    approve: "Duyệt", reject: "Từ chối", note: "Ghi chú", notePh: "Bắt buộc khi từ chối", pin: "PIN 6 số của bạn",
    self: "Bạn là người lập đề xuất này, không được duyệt.", mine: "Bạn đã duyệt, cần Kiểm soát viên khác duyệt lượt thứ hai.",
    withdraw: "Rút đề xuất", withdrawn: "Đã rút đề xuất.", count: (n: number, m = 2) => `${n}/${m}`, view: "Xem",
  },
};

const en: typeof vi = {
  cancel: "Cancel", close: "Close", back: "Back",
  kind: { ASSET: "Asset", LIABILITY: "Liability", INCOME: "Income", EXPENSE: "Expense" },
  src: { OPENING: "Opening balance", TXN: "Transaction", ADJUST: "Adjustment" },
  dir: { CREDIT: "Credit (refund the customer)", DEBIT: "Debit (recover from the customer)" },
  dirShort: { CREDIT: "Credit", DEBIT: "Debit" },
  st: { PENDING: "Pending", APPROVED: "Posted", REJECTED: "Rejected", CANCELLED: "Withdrawn" },
  lg: {
    title: "Ledger & reconciliation", sub: "Daily trial balance, debit = credit check, customer balance vs sub-ledger, and a PIN-signed daily close. The ledger is append-only.",
    date: "Date", today: "Today", export: "Export reconciliation", closeDay: "Close the day",
    tDebit: "Total debits", tCredit: "Total credits", diff: "Difference", status: "Status",
    ok: "Balanced", bad: "Mismatch", closedBy: (n, t) => `Closed by ${n} at ${t}`, notClosed: "Not closed",
    reconTitle: (n: number) => `Pending reconciliation (${n})`, reconSub: "Differences from closed days, parked in GL 4599. Fix them with an adjustment (KS-05), then enter its code to close the item.",
    reconCols: ["Closed day", "Failed check", "Amount", "Explanation", ""], reconResolve: "Resolved", reconCode: "Approved adjustment code", reconDone: "Pending item closed.",
    checks: {
      DAY_BALANCED: "Total debits equal total credits",
      ENTRIES_BALANCED: "Every entry balances",
      INTERNAL_ZERO: "Account 5191 (internal transfers) nets to 0",
      SUBLEDGER: "Customer balances match the 4211 sub-ledger (now)",
    },
    checkTitle: "Reconciliation checks", tb: "Trial balance",
    cols: ["Account", "Name", "Type", "Opening", "Debits", "Credits", "Closing"],
    dr: "Dr", cr: "Cr", sum: "Total", none: "No entries on this day.",
    entries: "Entries of the day", allGl: "All accounts", search: "Search entry no., customer account, description",
    ecols: ["Time", "Entry no.", "Account", "Customer acc.", "Debit", "Credit", "Description"],
    mm: (a, b, l) => `Acc. ${a}: balance ${b}, ledger ${l}`,
    closeTitle: "Close reconciliation", closeSub: d => `Confirm the ledger for ${d} is reconciled. A closed day can't be closed again.`,
    closeIssues: n => `${n} check(s) failed: add an explanation before closing.`,
    note: "Explanation", notePh: "Cause of the difference, next steps…", pin: "Your 6-digit PIN", closed: "Day closed.",
  },
  ad: {
    title: "Ledger adjustments", subT: "Propose a credit / debit on a customer account when handling complaints or inquiries. Two different Supervisors must approve before posting.",
    subV: "Proposals filed by Tellers. Each needs two different Supervisors to approve with their PIN; one rejection closes it.",
    create: "New adjustment", tabs: { PENDING: "Pending", "": "All", APPROVED: "Posted", REJECTED: "Rejected" },
    none: "No proposals.", cols: ["Proposal", "Customer account", "Type", "Amount", "Contra", "Approvals", "Status"],
    acc: "Customer account number", accPh: "Enter account number", find: "Check", holder: "Account holder",
    direction: "Adjustment type", amount: "Amount", contra: "Contra account", reason: "Reason",
    reasonPh: "e.g. Refund a 150,000 ₫ fee charged by mistake, ticket KN123456, statement checked.",
    ticket: "Related ticket", doc: "Document photo (optional)", pick: "Choose photo",
    submit: "Send proposal", sent: c => `Proposal ${c} sent.`,
    detail: c => `Proposal ${c}`, by: (n, t) => `${n} at ${t}`,
    steps: "Approvals", step: i => `Supervisor ${i}`, waiting: "Waiting", posted: r => `Posted, transaction ${r}`,
    approve: "Approve", reject: "Reject", note: "Note", notePh: "Required when rejecting", pin: "Your 6-digit PIN",
    self: "You filed this proposal and can't approve it.", mine: "You already approved; a different Supervisor must approve next.",
    withdraw: "Withdraw", withdrawn: "Proposal withdrawn.", count: (n, m = 2) => `${n}/${m}`, view: "View",
  },
};

// Hook useL: lấy bộ chữ theo ngôn ngữ đang dùng
export function useL() {
  const { lang } = useT();
  return lang === "en" ? en : vi;
}
