// Khung HTML chung cho cả web DAIVI (trang khách hàng và trang nội bộ)
import type { Metadata } from "next";
import "@fontsource/be-vietnam-pro/400.css";
import "@fontsource/be-vietnam-pro/500.css";
import "@fontsource/be-vietnam-pro/600.css";
import "@fontsource/be-vietnam-pro/700.css";
import "./globals.css";
import Providers from "@/shared/app/Providers";
import { SPLASH_SCRIPT } from "@/shared/app/Loading";

export const metadata: Metadata = {
  title: "Ngân hàng số DAIVI",
  description:
    "Ngân hàng số DAIVI: mở tài khoản online, chuyển tiền 24/7, thẻ, tiết kiệm và vay.",
};

// Component RootLayout: bọc chung mọi trang (children là nội dung của từng trang)
export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  // suppressHydrationWarning: vì thẻ <html> bị đổi data-theme / class khi chạy hiệu ứng ở trình duyệt nên tắt cảnh báo này
  return (
    <html lang="vi" suppressHydrationWarning>
      {/* chạy trước khi vẽ trang: quyết định có hiện màn chờ hay không (xem Splash trong shared/app/Loading.tsx) */}
      <head>
        <script dangerouslySetInnerHTML={{ __html: SPLASH_SCRIPT }} />
      </head>
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
