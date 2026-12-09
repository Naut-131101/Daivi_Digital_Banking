// Chữ của trang Chuyển tiền, Người thụ hưởng, Lệnh chờ và hộp QR của tôi.
import { useT } from "@/shared/i18n";

const vi = {
  title: "Chuyển tiền",
  sub: "Chuyển trong DAIVI và tới các ngân hàng khác qua NAPAS 24/7, miễn phí.",
  tabs: {
    send: "Chuyển tiền",
    ben: "Người thụ hưởng",
    orders: "Lệnh chuyển",
  } as Record<string, string>,
  steps: ["Thông tin chuyển", "Xác thực", "Hoàn tất"],
  // Bước 1
  from: "Tài khoản nguồn",
  balance: "Số dư khả dụng",
  bank: "Ngân hàng nhận",
  pickBank: "Chọn ngân hàng",
  searchBank: "Tìm tên ngân hàng, tên viết tắt hoặc mã BIN",
  accNo: "Số tài khoản nhận",
  accPh: "Nhập số tài khoản",
  looking: "Đang kiểm tra tài khoản…",
  holder: "Tên người nhận",
  amount: "Số tiền",
  amountPh: "0",
  words: (w: string) => w,
  note: "Nội dung chuyển tiền",
  notePh: (n: string) => `${n} chuyen tien`,
  noteCount: (n: number) => `${n}/140`,
  saveBen: "Lưu vào danh sách người thụ hưởng",
  nick: "Tên gợi nhớ (không bắt buộc)",
  nickPh: "Ví dụ: Mẹ, Chủ nhà…",
  savedTag: "Đã lưu",
  internalTag: "Trong DAIVI",
  napasTag: "Qua NAPAS 24/7",
  needFace: (n: string) =>
    `Giao dịch từ ${n} (hoặc tổng trong ngày vượt mức quy định) cần xác thực khuôn mặt bằng app DAIVI trên điện thoại.`,
  riskFace: (n: number) =>
    `Giao dịch có dấu hiệu khác thường (điểm rủi ro ${n}/100) nên cần xác thực khuôn mặt thêm.`,
  riskHold:
    "Giao dịch có dấu hiệu rủi ro cao. Sau khi bạn xác nhận, tiền được tạm giữ và Kiểm soát viên DAIVI sẽ kiểm tra trước khi chuyển.",
  limits: "Hạn mức của bạn",
  perTx: "Mỗi giao dịch",
  leftToday: "Còn lại hôm nay",
  fee: "Phí giao dịch",
  free: "Miễn phí",
  next: "Tiếp tục",
  amountMin: (n: string) => `Số tiền tối thiểu ${n}`,
  overBal: "Số tiền lớn hơn số dư khả dụng",
  overTx: "Vượt hạn mức mỗi giao dịch",
  overDay: "Vượt hạn mức còn lại trong ngày",
  modeAcc: "Số tài khoản",
  modeCard: "Số thẻ ATM",
  cardNo: "Số thẻ người nhận",
  cardNoShort: "Số thẻ",
  cardPh: "Nhập 16 hoặc 19 số trên thẻ",
  cardBank: (b: string) => `Thẻ của ${b}`,
  cardUnknown: "Chưa nhận ra ngân hàng phát hành thẻ",
  cardTag: "Chuyển tới thẻ",
  recentBanks: "Chuyển gần đây",
  allBanks: (n: number) => `Tất cả ngân hàng (${n})`,
  noBank: "Không tìm thấy ngân hàng.",
  dlReceipt: "Tải ảnh biên lai",
  shareReceipt: "Chia sẻ",
  receiptTitle: "BIÊN LAI CHUYỂN TIỀN",
  from2: "Tài khoản nguồn",
  quick: "Người nhận gần đây",
  noQuick:
    'Chưa có người thụ hưởng. Tick "Lưu vào danh sách" khi chuyển để lần sau chọn nhanh.',
  seeAll: "Xem tất cả",
  // Bước 2
  confirmTitle: "Xác nhận giao dịch",
  to: "Người nhận",
  at: "Ngân hàng",
  account: "Số tài khoản",
  otpTitle: "Nhập mã OTP",
  otpSub: (p: string) => `Mã OTP 6 số đã gửi tới số điện thoại ${p}.`,
  faceTitle: "Xác thực khuôn mặt trên điện thoại",
  faceSub:
    "Mở app DAIVI trên điện thoại, chọn Quét QR và quét mã này, rồi nhìn thẳng vào camera.",
  faceStep: "Khuôn mặt",
  faceWait: "Đang chờ xác thực trên điện thoại…",
  faceExp: "Mã QR hết hạn sau",
  faceNew: "Tạo mã mới",
  faceOk: "Đã xác thực khuôn mặt",
  pinTitle: "Nhập mã PIN giao dịch",
  pinSub: "PIN 6 số bạn đã tạo trong Cài đặt.",
  pin: "PIN giao dịch",
  submit: "Xác nhận chuyển tiền",
  holdSubmit: "Xác nhận (tạm giữ chờ kiểm tra)",
  cancel: "Hủy giao dịch",
  back: "Quay lại sửa",
  expired:
    "Phiên xác thực giao dịch đã hết hạn (10 phút). Vui lòng tạo lại giao dịch.",
  // Bước 3
  doneTitle: "Chuyển tiền thành công",
  heldTitle: "Lệnh đang tạm giữ chờ kiểm tra",
  heldSub:
    "Tiền đã được tạm giữ từ tài khoản của bạn. Kiểm soát viên DAIVI sẽ kiểm tra rồi chuyển tiếp hoặc hoàn tiền. Bạn có thể hủy lệnh bất cứ lúc nào trước đó.",
  askMe: "Có phải bạn thực hiện giao dịch này?",
  me: "Đúng, là tôi",
  notMe: "Không phải tôi",
  repliedMe:
    "Bạn đã xác nhận là mình thực hiện. Đang chờ Kiểm soát viên kiểm tra.",
  notMeAsk:
    "Bạn báo không phải mình thực hiện: DAIVI sẽ hoàn tiền mọi lệnh đang tạm giữ và khóa khẩn cấp tài khoản ngay. Muốn mở lại phải mang CCCD đến quầy. Tiếp tục?",
  notMeOk: "Khóa tài khoản và hoàn tiền",
  ref: "Mã giao dịch",
  time: "Thời gian",
  newTx: "Giao dịch mới",
  home: "Về trang chủ",
  cancelOrder: "Hủy lệnh",
  // Người thụ hưởng
  benTitle: "Danh sách người thụ hưởng",
  benSub: (n: number, m: number) => `${n}/${m} người`,
  addBen: "Thêm người thụ hưởng",
  benSearch: "Tìm theo tên, tên gợi nhớ, số tài khoản",
  noBen: "Chưa có người thụ hưởng nào.",
  noMatch: "Không tìm thấy người phù hợp.",
  send: "Chuyển tiền",
  editNick: "Đổi tên gợi nhớ",
  del: "Xóa",
  delAsk: (n: string) => `Xóa "${n}" khỏi danh sách người thụ hưởng?`,
  save: "Lưu",
  close: "Đóng",
  add: "Lưu người thụ hưởng",
  lastUsed: (d: string) => `Chuyển gần nhất ${d}`,
  never: "Chưa chuyển lần nào",
  // Lệnh chuyển
  ordTitle: "Lệnh chuyển tiền",
  flt: {
    HELD: "Đang tạm giữ",
    DONE: "Đã thực hiện",
    CANCELLED: "Đã hủy",
    FAILED: "Không thành công",
  } as Record<string, string>,
  noOrd: "Không có lệnh nào.",
  heldAt: (d: string) => `Tạm giữ lúc ${d} · chờ Kiểm soát viên`,
  cancelAsk: (a: string, n: string) =>
    `Hủy lệnh chuyển ${a} tới ${n}? Số tiền đang tạm giữ sẽ được hoàn lại vào tài khoản của bạn.`,
  keep: "Không hủy",
  // QR của tôi
  qrTitle: "QR của tôi",
  qrSub:
    "Người chuyển quét mã bằng app của bất kỳ ngân hàng nào (chuẩn VietQR).",
  qrAmount: "Số tiền (không bắt buộc)",
  qrNote: "Nội dung (không bắt buộc)",
  qrMake: "Tạo mã",
  qrDownload: "Tải ảnh QR",
  qrAny: "Người chuyển tự nhập số tiền",
  scanApp:
    "Quét QR để thanh toán chỉ có trên app DAIVI. Mở app trên điện thoại và chọn Quét QR.",
};

const en: typeof vi = {
  title: "Transfer",
  sub: "Send within DAIVI and to other banks via NAPAS 24/7, free of charge.",
  tabs: { send: "Transfer", ben: "Recipients", orders: "Orders" },
  steps: ["Details", "Verify", "Done"],
  from: "From account",
  balance: "Available balance",
  bank: "Recipient bank",
  pickBank: "Choose a bank",
  searchBank: "Search bank name, short name or BIN",
  accNo: "Recipient account number",
  accPh: "Enter account number",
  looking: "Checking account…",
  holder: "Recipient name",
  amount: "Amount",
  amountPh: "0",
  words: (w) => w,
  note: "Message",
  notePh: (n) => `${n} chuyen tien`,
  noteCount: (n) => `${n}/140`,
  saveBen: "Save to my recipients",
  nick: "Nickname (optional)",
  nickPh: "e.g. Mom, Landlord…",
  savedTag: "Saved",
  internalTag: "Within DAIVI",
  napasTag: "Via NAPAS 24/7",
  needFace: (n) =>
    `Transfers from ${n} (or when today's total passes the limit) need face verification in the DAIVI phone app.`,
  riskFace: (n) =>
    `This transfer looks unusual (risk score ${n}/100), so we also need face verification.`,
  riskHold:
    "This transfer shows high-risk signs. After you confirm, the money is held and a DAIVI supervisor checks it before it is sent.",
  limits: "Your limits",
  perTx: "Per transfer",
  leftToday: "Left today",
  fee: "Fee",
  free: "Free",
  next: "Continue",
  amountMin: (n) => `Minimum amount is ${n}`,
  overBal: "Amount is more than your available balance",
  overTx: "Over your per-transfer limit",
  overDay: "Over today's remaining limit",
  modeAcc: "Account number",
  modeCard: "ATM card number",
  cardNo: "Recipient card number",
  cardNoShort: "Card number",
  cardPh: "Enter the 16 or 19 card digits",
  cardBank: (b) => `${b} card`,
  cardUnknown: "Card issuer not recognised yet",
  cardTag: "To card",
  recentBanks: "Recently used",
  allBanks: (n) => `All banks (${n})`,
  noBank: "No bank found.",
  dlReceipt: "Download receipt",
  shareReceipt: "Share",
  receiptTitle: "TRANSFER RECEIPT",
  from2: "From account",
  quick: "Recent recipients",
  noQuick:
    'No saved recipients yet. Tick "Save to my recipients" when sending to pick them faster next time.',
  seeAll: "See all",
  confirmTitle: "Confirm transfer",
  to: "Recipient",
  at: "Bank",
  account: "Account number",
  otpTitle: "Enter OTP",
  otpSub: (p) => `A 6-digit OTP was sent to ${p}.`,
  faceTitle: "Verify your face on your phone",
  faceSub:
    "Open the DAIVI app on your phone, tap Scan QR, scan this code and look at the camera.",
  faceStep: "Face",
  faceWait: "Waiting for verification on your phone…",
  faceExp: "QR expires in",
  faceNew: "New code",
  faceOk: "Face verified",
  pinTitle: "Enter transaction PIN",
  pinSub: "The 6-digit PIN you set in Settings.",
  pin: "Transaction PIN",
  submit: "Confirm transfer",
  holdSubmit: "Confirm (held for review)",
  cancel: "Cancel transfer",
  back: "Edit details",
  expired:
    "This transfer's verification expired (10 minutes). Please start again.",
  doneTitle: "Transfer successful",
  heldTitle: "Transfer held for review",
  heldSub:
    "The money is held from your account. A DAIVI supervisor will check it, then send it on or refund it. You can cancel the order any time before that.",
  askMe: "Did you make this transfer?",
  me: "Yes, it was me",
  notMe: "It wasn't me",
  repliedMe: "You confirmed it was you. Waiting for a supervisor to check it.",
  notMeAsk:
    "You say it wasn't you: DAIVI will refund every held order and lock your account right away. To unlock it you'll need to bring your ID card to a branch. Continue?",
  notMeOk: "Lock account and refund",
  ref: "Reference",
  time: "Time",
  newTx: "New transfer",
  home: "Back to overview",
  cancelOrder: "Cancel order",
  benTitle: "Recipients",
  benSub: (n, m) => `${n}/${m}`,
  addBen: "Add recipient",
  benSearch: "Search name, nickname, account",
  noBen: "No recipients yet.",
  noMatch: "No matching recipients.",
  send: "Send",
  editNick: "Edit nickname",
  del: "Delete",
  delAsk: (n) => `Remove "${n}" from your recipients?`,
  save: "Save",
  close: "Close",
  add: "Save recipient",
  lastUsed: (d) => `Last sent ${d}`,
  never: "Never sent",
  ordTitle: "Transfer orders",
  flt: {
    HELD: "Held",
    DONE: "Completed",
    CANCELLED: "Cancelled",
    FAILED: "Failed",
  },
  noOrd: "No orders.",
  heldAt: (d) => `Held at ${d} · waiting for a supervisor`,
  cancelAsk: (a, n) =>
    `Cancel the ${a} transfer to ${n}? The held money will be returned to your account.`,
  keep: "Keep it",
  qrTitle: "My QR",
  qrSub: "Anyone can scan this code with any bank app (VietQR standard).",
  qrAmount: "Amount (optional)",
  qrNote: "Message (optional)",
  qrMake: "Create code",
  qrDownload: "Download QR",
  qrAny: "Sender enters the amount",
  scanApp:
    "Scan-to-pay is only in the DAIVI app. Open the app on your phone and tap Scan QR.",
};

// Hook useTr: lấy bộ chữ theo ngôn ngữ đang dùng
export function useTr() {
  const { lang } = useT();
  return lang === "en" ? en : vi;
}

// Đọc số tiền bằng chữ tiếng Việt: 1250000 → "Một triệu hai trăm năm mươi nghìn đồng"
const DIG = [
  "không",
  "một",
  "hai",
  "ba",
  "bốn",
  "năm",
  "sáu",
  "bảy",
  "tám",
  "chín",
];
// Hàm read3: đọc một nhóm 3 chữ số (full = true thì đọc đủ "không trăm")
function read3(n: number, full: boolean): string {
  const h = Math.floor(n / 100),
    t = Math.floor((n % 100) / 10),
    u = n % 10;
  const out: string[] = [];
  if (full || h > 0) out.push(DIG[h] + " trăm");
  if (t > 1) out.push(DIG[t] + " mươi");
  else if (t === 1) out.push("mười");
  else if (u > 0 && (full || h > 0)) out.push("lẻ");
  if (u > 0)
    out.push(
      u === 1 && t > 1
        ? "mốt"
        : u === 5 && t > 0
          ? "lăm"
          : u === 4 && t > 1
            ? "tư"
            : DIG[u],
    );
  return out.join(" ");
}
// Hàm moneyWordsVi: đọc số tiền bằng chữ
export function moneyWordsVi(n: number): string {
  if (!n || n < 0) return "";
  const units = ["", " nghìn", " triệu", " tỷ", " nghìn tỷ", " triệu tỷ"];
  const parts: string[] = [];
  let i: number,
    x = Math.floor(n);
  const groups: number[] = [];
  while (x > 0) {
    groups.push(x % 1000);
    x = Math.floor(x / 1000);
  }
  for (i = groups.length - 1; i >= 0; i--) {
    const g = groups[i];
    if (g === 0) continue;
    parts.push(read3(g, i < groups.length - 1) + units[i]);
  }
  const s = parts.join(" ").replace(/\s+/g, " ").trim() + " đồng";
  return s.charAt(0).toUpperCase() + s.slice(1);
}
