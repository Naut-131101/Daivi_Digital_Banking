// Chạy ở máy chủ trước mỗi trang: mở bằng điện thoại / iPad thì chuyển sang trang tải ứng dụng (/app).
// Quy tắc trang nào được ở lại nằm ở shared/lib/mobile.ts
import { NextResponse, type NextRequest } from "next/server";
import { MOBILE_UA, mobileTarget } from "@/shared/lib/mobile";

// Hàm proxy: xem User-Agent, là điện thoại thì chuyển trang
export function proxy(req: NextRequest) {
  if (!MOBILE_UA.test(req.headers.get("user-agent") ?? ""))
    return NextResponse.next();
  const to = mobileTarget(req.nextUrl.pathname);
  if (!to) return NextResponse.next();
  return NextResponse.redirect(new URL(to, req.url));
}

// Bỏ qua API (chuyển sang backend Go), file của Next.js và mọi file tĩnh (có dấu chấm: ảnh, icon...)
export const config = {
  matcher: ["/((?!api/|_next/|.*\\..*).*)"],
};
