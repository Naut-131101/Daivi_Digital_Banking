// Phòng ban và đơn vị cố định của nhân viên (khớp backend internal/staff/service_org.go). Lưu mã, hiển thị tên theo ngôn ngữ.
import { useT } from "@/shared/i18n";

// Kiểu Unit: một phòng ban / đơn vị
type Unit = { code: string; vi: string; en: string; roles: string[] };

export const DEPARTMENTS: Unit[] = [
  {
    code: "CNTT",
    vi: "Khối Công nghệ thông tin",
    en: "IT Division",
    roles: ["ADMIN"],
  },
  {
    code: "NHS",
    vi: "Khối Ngân hàng số",
    en: "Digital Banking Division",
    roles: ["ADMIN"],
  },
  {
    code: "VH",
    vi: "Khối Vận hành",
    en: "Operations Division",
    roles: ["ADMIN"],
  },
  {
    code: "DVKH",
    vi: "Phòng Dịch vụ khách hàng",
    en: "Customer Service Dept.",
    roles: ["TELLER", "SUPERVISOR"],
  },
  {
    code: "KTGD",
    vi: "Phòng Kế toán giao dịch",
    en: "Transaction Accounting Dept.",
    roles: ["TELLER", "SUPERVISOR"],
  },
];

export const BRANCHES: Unit[] = [
  {
    code: "HS",
    vi: "Hội sở (TP.HCM)",
    en: "Head Office (HCMC)",
    roles: ["ADMIN"],
  },
  {
    code: "CN_HCM",
    vi: "Chi nhánh TP.HCM",
    en: "HCMC Branch",
    roles: ["TELLER", "SUPERVISOR"],
  },
  {
    code: "CN_HN",
    vi: "Chi nhánh Hà Nội",
    en: "Hanoi Branch",
    roles: ["TELLER", "SUPERVISOR"],
  },
  {
    code: "CN_DN",
    vi: "Chi nhánh Đà Nẵng",
    en: "Da Nang Branch",
    roles: ["TELLER", "SUPERVISOR"],
  },
  {
    code: "PGD_TANDINH",
    vi: "PGD Tân Định (CN TP.HCM)",
    en: "Tan Dinh Office (HCMC Branch)",
    roles: ["TELLER", "SUPERVISOR"],
  },
  {
    code: "PGD_CAUGIAY",
    vi: "PGD Cầu Giấy (CN Hà Nội)",
    en: "Cau Giay Office (Hanoi Branch)",
    roles: ["TELLER", "SUPERVISOR"],
  },
];

// Hook useOrg: lấy tên phòng ban, chi nhánh theo ngôn ngữ
export function useOrg() {
  const { lang } = useT();
  const name = (list: Unit[], code?: string | null) => {
    const u = list.find((x) => x.code === code);
    return u ? (lang === "en" ? u.en : u.vi) : (code ?? "");
  };
  return {
    dept: (c?: string | null) => name(DEPARTMENTS, c),
    branch: (c?: string | null) => name(BRANCHES, c),
    depts: (role: string) =>
      DEPARTMENTS.filter((u) => u.roles.includes(role)).map((u) => ({
        code: u.code,
        name: lang === "en" ? u.en : u.vi,
      })),
    branches: (role: string) =>
      BRANCHES.filter((u) => u.roles.includes(role)).map((u) => ({
        code: u.code,
        name: lang === "en" ? u.en : u.vi,
      })),
  };
}
