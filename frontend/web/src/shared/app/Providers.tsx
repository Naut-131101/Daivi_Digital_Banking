"use client";
// Những thứ dùng chung cho mọi trang: ngôn ngữ (Việt/Anh), hiệu ứng tải, thông báo nổi góc trên phải, bảo vệ nội dung
import type { ReactNode } from "react";
import { LangProvider } from "@/shared/i18n";
import Protect from "./Protect";
import { Splash, TopLoader } from "./Loading";
import Toaster from "./Toaster";
import ScrollUX from "./ScrollUX";

// Component Providers: bọc cả web trong các phần dùng chung ở trên
export default function Providers({ children }: { children: ReactNode }) {
  return (
    <LangProvider>
      <Splash />
      <TopLoader />
      <ScrollUX />
      {children}
      <Toaster />
      <Protect />
    </LangProvider>
  );
}
