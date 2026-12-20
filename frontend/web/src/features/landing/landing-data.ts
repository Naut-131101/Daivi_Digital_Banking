// Dữ liệu số, màu, icon của trang landing (không phụ thuộc ngôn ngữ).
// Chữ hiển thị nằm ở src/shared/i18n/vi.ts và en.ts, xếp cùng thứ tự với các mảng dưới đây.
// Sau này thay bằng dữ liệu lấy từ API backend Go.
import type { IconName } from "@/shared/ui/Icon";

/** Lãi suất tiền gửi online: [kỳ hạn (tháng), lãi suất %/năm] */
export const RATES: [number, number][] = [
  [1, 3.4],
  [3, 3.8],
  [6, 4.9],
  [9, 5.0],
  [12, 5.2],
  [24, 5.6],
];

/** Tỷ giá: [mã, mua, bán] */
export const FX: [string, number, number][] = [
  ["USD", 25120, 25490],
  ["EUR", 27450, 28900],
  ["JPY", 158, 171],
  ["AUD", 16100, 16900],
  ["SGD", 18600, 19400],
];

/** Tỉnh, thành phố và quận dùng cho tìm ATM (tên riêng, giữ nguyên ở cả hai ngôn ngữ) */
export const PROVINCES: Record<string, string[]> = {
  "Hà Nội": ["Ba Đình", "Cầu Giấy", "Đống Đa"],
  "TP. Hồ Chí Minh": ["Quận 1", "Quận 3", "Thủ Đức"],
  "Hải Phòng": ["Hồng Bàng", "Lê Chân", "Ngô Quyền"],
  "Đà Nẵng": ["Hải Châu", "Thanh Khê", "Sơn Trà"],
  "Cần Thơ": ["Ninh Kiều", "Cái Răng", "Bình Thủy"],
};

/** Tên đường thật theo quận, dùng làm địa chỉ ATM/chi nhánh */
export const STREETS: Record<string, string[]> = {
  "Ba Đình": ["Đội Cấn", "Kim Mã", "Liễu Giai", "Nguyễn Thái Học"],
  "Cầu Giấy": ["Xuân Thủy", "Trần Duy Hưng", "Cầu Giấy", "Nguyễn Phong Sắc"],
  "Đống Đa": ["Tây Sơn", "Thái Hà", "Láng Hạ", "Xã Đàn"],
  "Quận 1": ["Lê Lợi", "Nguyễn Huệ", "Hai Bà Trưng", "Lý Tự Trọng"],
  "Quận 3": [
    "Võ Văn Tần",
    "Cách Mạng Tháng 8",
    "Nam Kỳ Khởi Nghĩa",
    "Lê Văn Sỹ",
  ],
  "Thủ Đức": ["Võ Văn Ngân", "Kha Vạn Cân", "Phạm Văn Đồng", "Lê Văn Việt"],
  "Hồng Bàng": ["Hoàng Văn Thụ", "Điện Biên Phủ", "Minh Khai", "Hạ Lý"],
  "Lê Chân": ["Tô Hiệu", "Lạch Tray", "Nguyễn Văn Linh", "Hai Bà Trưng"],
  "Ngô Quyền": ["Lạch Tray", "Văn Cao", "Đà Nẵng", "Lê Lợi"],
  "Hải Châu": ["Bạch Đằng", "Trần Phú", "Lê Duẩn", "Nguyễn Văn Linh"],
  "Thanh Khê": ["Điện Biên Phủ", "Hàm Nghi", "Lê Độ", "Hà Huy Tập"],
  "Sơn Trà": ["Võ Nguyên Giáp", "Ngô Quyền", "Phạm Văn Đồng", "Hồ Nghinh"],
  "Ninh Kiều": ["Hòa Bình", "Nguyễn Trãi", "Trần Hưng Đạo", "30 Tháng 4"],
  "Cái Răng": ["Võ Nguyên Giáp", "Trần Hoàng Na", "Quang Trung", "Lê Bình"],
  "Bình Thủy": [
    "Cách Mạng Tháng 8",
    "Lê Hồng Phong",
    "Trần Quang Diệu",
    "Bùi Hữu Nghĩa",
  ],
};

/** Tâm bản đồ (vĩ độ, kinh độ) của từng quận; các điểm ATM / chi nhánh là điểm giả lập đặt quanh tâm này */
export const DISTRICT_CENTER: Record<string, [number, number]> = {
  "Ba Đình": [21.034, 105.819],
  "Cầu Giấy": [21.031, 105.794],
  "Đống Đa": [21.0125, 105.8265],
  "Quận 1": [10.7765, 106.701],
  "Quận 3": [10.7835, 106.686],
  "Thủ Đức": [10.85, 106.7715],
  "Hồng Bàng": [20.862, 106.678],
  "Lê Chân": [20.8505, 106.682],
  "Ngô Quyền": [20.858, 106.7005],
  "Hải Châu": [16.061, 108.2205],
  "Thanh Khê": [16.0655, 108.19],
  "Sơn Trà": [16.08, 108.2405],
  "Ninh Kiều": [10.0335, 105.7805],
  "Cái Răng": [10.0035, 105.7795],
  "Bình Thủy": [10.069, 105.7505],
};

// Icon của các mục Tính năng, Mẹo an toàn, Dịch vụ, Huy hiệu (cùng thứ tự với chữ trong vi.ts)
export const FEATURE_ICONS: IconName[] = [
  "send",
  "bill",
  "save",
  "chart",
  "face",
  "bell",
];
export const TIP_ICONS: IconName[] = ["lock", "shield", "eye", "call"];
export const SERVICE_ICONS: IconName[] = ["heart", "globe", "gift"];
export const BADGE_ICONS: IconName[] = ["face", "shield", "card", "globe"];

/** Ưu đãi: cat là mã nhóm (tên nhóm hiển thị: t.promos.cats) */
export const PROMOS: { a: string; b: string; cat: string; icon: IconName }[] = [
  { a: "#1f66c8", b: "#0B2A6B", cat: "cashback", icon: "bill" },
  { a: "#2FA4B8", b: "#1450A8", cat: "card", icon: "card" },
  { a: "#7B8EE0", b: "#0B2A6B", cat: "saving", icon: "save" },
  { a: "#12835B", b: "#0B2A6B", cat: "cashback", icon: "chart" },
  { a: "#d9822b", b: "#8a3b12", cat: "loan", icon: "loan" },
  { a: "#3B6FD0", b: "#0B2A6B", cat: "service", icon: "globe" },
];
// Mã các nhóm ưu đãi (dùng cho nút lọc)
export const PROMO_CATS = [
  "all",
  "cashback",
  "card",
  "saving",
  "loan",
  "service",
] as const;

/** Tin tức: ngày theo dạng năm-tháng-ngày, hiển thị theo ngôn ngữ */
export const NEWS: {
  date: string;
  cat: string;
  a: string;
  b: string;
  icon: IconName;
}[] = [
  {
    date: "2026-10-28",
    cat: "guide",
    a: "#1f66c8",
    b: "#0B2A6B",
    icon: "face",
  },
  {
    date: "2026-10-20",
    cat: "alert",
    a: "#d9822b",
    b: "#8a3b12",
    icon: "shield",
  },
  {
    date: "2026-10-12",
    cat: "feature",
    a: "#2FA4B8",
    b: "#1450A8",
    icon: "save",
  },
  {
    date: "2026-10-05",
    cat: "notice",
    a: "#7B8EE0",
    b: "#0B2A6B",
    icon: "bell",
  },
  {
    date: "2026-09-30",
    cat: "guide",
    a: "#12835B",
    b: "#0B2A6B",
    icon: "lock",
  },
  {
    date: "2026-09-22",
    cat: "feature",
    a: "#3B6FD0",
    b: "#0B2A6B",
    icon: "card",
  },
];
// Mã các nhóm tin tức (dùng cho nút lọc)
export const NEWS_CATS = [
  "all",
  "guide",
  "alert",
  "feature",
  "notice",
] as const;

/** Đáp án câu đố: 1 = lừa đảo, 0 = bình thường (câu hỏi: t.fraud.quiz) */
export const QUIZ_ANSWERS = [1, 0, 1];

/** Hũ tiết kiệm mẫu (đơn vị: triệu đồng; tên hũ: t.pots.names) */
// Kiểu Pot: một hũ tiết kiệm mẫu
export type Pot = {
  goal: number;
  cur: number;
  monthly: number;
  history: number[];
};
export const POTS: Pot[] = [
  { goal: 30, cur: 18.6, monthly: 3.8, history: [0, 3.4, 7.2, 11, 14.8, 18.6] },
  { goal: 100, cur: 85, monthly: 1, history: [79, 80, 81, 83, 84, 85] },
  { goal: 200, cur: 48, monthly: 8, history: [8, 16, 24, 32, 40, 48] },
];
/** Tháng của biểu đồ hũ: từ T5/2026 đến T1/2027 (số tháng 1-12) */
export const POT_MONTHS = [5, 6, 7, 8, 9, 10, 11, 12, 1];

/** Thẻ ở mục "Thẻ". Mặt thẻ in giống thẻ Visa thật, không đổi theo ngôn ngữ:
 *  - product: hạng thẻ in cạnh logo VISA (Classic, Platinum...). Để trống thì chỉ có chữ VISA
 *  - debit: thẻ ghi nợ có thêm chữ DEBIT (quy định của Visa); thẻ tín dụng không in CREDIT
 *  - physical: false = thẻ phi vật lý, chỉ có trong app nên không có chip và biểu tượng không chạm */
export type CardInfo = {
  k: string;
  logo: string;
  last: string;
  exp: string;
  cvv: string;
  product: string;
  debit: boolean;
  physical: boolean;
};
export const CARDS: CardInfo[] = [
  {
    k: "k1",
    logo: "card-logo-white.png",
    last: "4821",
    exp: "09/29",
    cvv: "482",
    product: "",
    debit: true,
    physical: true,
  },
  {
    k: "k2",
    logo: "card-logo-white.png",
    last: "7305",
    exp: "03/30",
    cvv: "715",
    product: "Classic",
    debit: false,
    physical: true,
  },
  {
    k: "k3",
    logo: "card-logo-dark.png",
    last: "1198",
    exp: "12/29",
    cvv: "306",
    product: "Platinum",
    debit: true,
    physical: true,
  },
  {
    k: "k4",
    logo: "card-logo-white.png",
    last: "6642",
    exp: "06/28",
    cvv: "159",
    product: "",
    debit: true,
    physical: false,
  },
];
