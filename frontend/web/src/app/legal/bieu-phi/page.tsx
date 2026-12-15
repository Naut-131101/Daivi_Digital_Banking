import type { Metadata } from "next";
import FeePdf from "@/features/landing/FeePdf";

export const metadata: Metadata = { title: "Biểu phí - DAIVI" };

// Trang /legal/bieu-phi: biểu phí dạng PDF, lấy số liệu đang áp dụng (Admin đổi ở AD-14 thì file đổi theo)
export default function Page() {
  return <FeePdf />;
}
