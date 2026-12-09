// Kiểu dữ liệu trả về từ backend (khớp với backend/models/rate.go)

// Kiểu DepositRate: lãi suất tiền gửi của một kỳ hạn
export type DepositRate = {
  term_months: number;
  rate: number;
  change: number;
  history: number[];
  updated_at: string;
};

// Kiểu FxQuote: tỷ giá của một ngoại tệ
export type FxQuote = {
  currency: string;
  rate_date: string;
  central: number;
  buy: number;
  sell: number;
  change: number;
  history: number[];
  buy_pct: number;
  sell_pct: number;
};

// Kiểu RateBoard: bảng lãi suất và tỷ giá
export type RateBoard = {
  deposits: DepositRate[];
  fx: FxQuote[];
  deposit_cap_short: number;
  fx_band_pct: number;
  updated_at: string;
  /** AD-13: tỷ giá hôm nay đã cập nhật mấy lần và lúc nào (0 là chưa cập nhật hôm nay) */ fx_version?: number;
  fx_updated_at?: string | null;
};

// ===== Khách hàng =====
// Kiểu CustomerView: thông tin khách backend trả về
export type CustomerView = {
  id: string;
  cif: string;
  username: string;
  full_name: string;
  phone: string;
  email: string;
  status: string;
  has_pin: boolean;
  last_login_at: string | null;
  id_number: string;
  dob: string;
  gender: string;
  address: string;
  current_address: string | null;
  branch: string | null;
};

/** Kiểu LoginResult: kết quả đăng nhập, next = OTP (cần nhập OTP), FACE (app), DONE (đã có token) */
export type LoginResult = {
  next: "OTP" | "FACE" | "DONE" | "APP_APPROVE"; // APP_APPROVE: chờ bấm Cho phép trên app (U-05 chốt 28/11)
  approval_id?: string;
  expires_at?: string;
  dev_hint?: string;
  status?: string;
  mfa_token?: string;
  phone?: string;
  expires_in?: number;
  resend_after?: number;
  dev_otp?: string;
  first_login?: boolean;
  access_token?: string;
  must_activate?: boolean;
  customer?: CustomerView;
};

// Kiểu Account: một tài khoản của khách
export type Account = {
  account_no: string;
  type: string;
  currency: string;
  balance: number;
  status: string;
  opened_at: string;
  is_default?: boolean;
};
// Kiểu TxPage: một trang lịch sử giao dịch
export type TxPage = {
  items: Txn[];
  page: number;
  size: number;
  total: number;
  total_pages: number;
};
// Kiểu Txn: một giao dịch
export type Txn = {
  ref: string;
  account_no: string;
  direction: "CREDIT" | "DEBIT";
  amount: number;
  balance_after: number;
  counterparty_name: string | null;
  counterparty_account: string | null;
  counterparty_bank: string | null;
  description: string;
  channel: string;
  created_at: string;
};
// Kiểu CardView: một thẻ của khách
export type CardView = {
  id: string;
  account_no: string;
  last4: string;
  holder_name: string;
  product: "DEBIT" | "CREDIT";
  tier: string;
  physical: boolean;
  design: string;
  status: string;
  expiry: string;
  daily_limit: number;
  credit_limit: number | null;
};
// Kiểu HomeData: dữ liệu trang chủ của khách
export type HomeData = {
  customer: CustomerView;
  accounts: Account[];
  total_balance: number;
  transactions: Txn[];
  cards: CardView[];
  month: { in: number; out: number };
  security: {
    face_registered: boolean;
    pin_set: boolean;
    pin_expires_at?: string | null;
  };
  /** U-13: trạng thái CCCD (OK | EXPIRING | EXPIRED) */
  id_card?: {
    status: "OK" | "EXPIRING" | "EXPIRED";
    expiry: string | null;
    days_left?: number;
  };
};

// Kiểu Identity: thông tin giấy tờ của hồ sơ mở tài khoản
export type Identity = {
  method: string;
  full_name: string;
  id_number: string;
  dob: string;
  gender: string;
  nationality: string;
  hometown: string;
  address: string;
  issue_date: string;
  expiry: string;
  face_match: number | null;
  phone: string;
  email: string;
};

// Kiểu Progress: tiến độ hồ sơ mở tài khoản
export type Progress = {
  status: string;
  code: string | null;
  username: string | null;
  ekyc?: { status: string; step: string; fail_count: number };
  vneid?: { status: string; expires_in: number };
  identity?: Identity;
};

// ===== Nhân viên =====
// Kiểu StaffView: thông tin nhân viên
export type StaffView = {
  id: string;
  username: string;
  full_name: string;
  email: string;
  phone: string;
  role: string;
  status: string;
  gender?: string | null;
  /** Admin vừa đặt lại PIN (AD-07): phải tạo PIN mới trước khi làm nghiệp vụ */ pin_required?: boolean;
};
// Kiểu AppItem: một hồ sơ trong danh sách duyệt
export type AppItem = {
  id: string;
  code: string;
  status: string;
  method: string;
  full_name: string;
  id_number: string;
  face_match: number | null;
  submitted_at: string;
  branch: string;
};
// Kiểu AppDetail: chi tiết một hồ sơ
export type AppDetail = Identity & {
  id: string;
  code: string;
  status: string;
  occupation: string;
  purpose: string;
  branch: string;
  username: string;
  note: string | null;
  submitted_at: string;
  images: { front: string | null; back: string | null; face: string | null };
  checks: {
    duplicate_id: boolean;
    chip_ok: boolean;
    vneid_signature_ok: boolean;
    watchlist_hit?: boolean;
  };
  watchlist?: { hit: boolean; list: string };
  locked_by?: string; // KS-03: KSV khác đang mở hồ sơ
  decisions: {
    staff: string;
    staff_name: string;
    role: string;
    decision: string;
    note: string | null;
    created_at: string;
  }[];
};
