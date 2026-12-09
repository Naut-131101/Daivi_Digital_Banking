"use client";
// Đặt nút trợ lý AI cho các trang khách hàng. Trang chủ có thêm nút "lên đầu trang" nên nút AI phải nằm cao hơn.
import { usePathname } from "next/navigation";
import AiChat from "./AiChat";

// Component CustomerAi: xem đang ở trang nào để quyết định có hiện nút AI và hiện ở vị trí nào
export default function CustomerAi() {
  const path = usePathname();
  if (path.startsWith("/vneid")) return null; // trang này giả làm ứng dụng VNeID, không phải trang của DAIVI nên không hiện
  return <AiChat raised={path === "/"} />;
}
