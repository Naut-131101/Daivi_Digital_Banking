// Chữ của trang Quỹ và NAV (AD-17, chốt 28/11)
import { useT } from "@/shared/i18n";

const vi = {
  title: "Quỹ và NAV",
  sub: "Quỹ mở của đối tác DAIVI Capital. Mỗi ngày giao dịch nhập NAV/CCQ của ngày T, hệ thống khớp các lệnh mua / bán đã chốt sổ theo NAV đó và báo khách (AD-17).",
  kind: { BOND: "Trái phiếu", BALANCED: "Cân bằng", EQUITY: "Cổ phiếu" } as Record<string, string>,
  lastNav: "NAV gần nhất", noNav: "Chưa có NAV", pending: (n: number) => `${n} lệnh chờ khớp`, pendingAt: (d: string, n: number) => `${d}: ${n} lệnh`,
  enterNav: "Nhập NAV", navDate: "Ngày giao dịch (T)", nav: "NAV/CCQ (₫)", navHint: "Không lệch quá 10% so với NAV gần nhất. Lưu xong hệ thống khớp lệnh luôn.",
  save: "Lưu và khớp lệnh", cancel: "Hủy", history: "10 NAV gần nhất", cols: ["Ngày", "NAV/CCQ", "Lệnh đã khớp", "Người nhập"],
  rules: "Quy tắc giao dịch", editRules: "Sửa quy tắc", tradeDays: "Ngày giao dịch", cutoff: "Chốt sổ lệnh", cutoffV: (t: string) => `${t} ngày T-1`,
  minBuy: "Mua tối thiểu", minSell: "Bán tối thiểu", units: "CCQ", buyFee: "Phí mua", sellFee: "Phí bán theo thời gian nắm giữ",
  under: (d: number) => `Dưới ${d} ngày`, over: (d: number) => `Từ ${d} ngày`, sip: "Đầu tư định kỳ",
  sipV: { WEEKLY: "Hằng tuần", BIWEEKLY: "2 tuần", MONTHLY: "Hằng tháng" } as Record<string, string>,
  days: ["", "T2", "T3", "T4", "T5", "T6"], pendingRules: (d: string) => `Quy tắc mới áp dụng từ ${d}`,
  effFrom: "Ngày hiệu lực", effHint: "Từ ngày mai đến 6 tháng tới.", saved: "Đã hẹn quy tắc mới", step: "Bậc", pct: "%", daysLbl: "Số ngày",
};

const en: typeof vi = {
  title: "Funds & NAV",
  sub: "Open-ended funds of partner DAIVI Capital. On each trading day enter the NAV per unit for day T; orders cut off for that day are matched at that NAV and customers are notified (AD-17).",
  kind: { BOND: "Bond", BALANCED: "Balanced", EQUITY: "Equity" },
  lastNav: "Latest NAV", noNav: "No NAV yet", pending: n => `${n} order(s) waiting`, pendingAt: (d, n) => `${d}: ${n} order(s)`,
  enterNav: "Enter NAV", navDate: "Trading day (T)", nav: "NAV per unit (₫)", navHint: "Must be within 10% of the latest NAV. Orders are matched right after saving.",
  save: "Save and match", cancel: "Cancel", history: "Latest 10 NAVs", cols: ["Date", "NAV/unit", "Orders matched", "Entered by"],
  rules: "Trading rules", editRules: "Edit rules", tradeDays: "Trading days", cutoff: "Order cut-off", cutoffV: t => `${t} on T-1`,
  minBuy: "Minimum buy", minSell: "Minimum sell", units: "units", buyFee: "Buy fee", sellFee: "Sell fee by holding period",
  under: d => `Under ${d} days`, over: d => `${d} days or more`, sip: "Regular investing",
  sipV: { WEEKLY: "Weekly", BIWEEKLY: "Every 2 weeks", MONTHLY: "Monthly" },
  days: ["", "Mon", "Tue", "Wed", "Thu", "Fri"], pendingRules: d => `New rules from ${d}`,
  effFrom: "Effective from", effHint: "From tomorrow up to 6 months ahead.", saved: "New rules scheduled", step: "Step", pct: "%", daysLbl: "Days",
};

// Hook useFd: lấy bộ chữ theo ngôn ngữ đang dùng
export function useFd() {
  const { lang } = useT();
  return lang === "en" ? en : vi;
}
