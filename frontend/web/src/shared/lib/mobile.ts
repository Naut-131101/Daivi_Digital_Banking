// Chặn web trên điện thoại / máy tính bảng (chốt 10/12):
// - Khách hàng mở trên điện thoại hoặc iPad thì chỉ xem được trang chủ (landing). Mọi trang khác chuyển sang /app (tải ứng dụng)
// - Trang nhân viên (/staff/...) cũng chuyển sang /app, kèm ?from=staff để báo "chỉ dùng trên máy tính"
// - /legal/bieu-phi (biểu phí PDF) mở được để đọc từ chân trang landing
// - /vneid vẫn mở được: đây là màn VNeID giả lập, điện thoại mở nó khi quét QR ở bước mở tài khoản trên máy tính
// Dùng ở 2 chỗ: src/proxy.ts (máy chủ, xem User-Agent) và MOBILE_SCRIPT bên dưới (trình duyệt, bắt iPad đang giả làm máy Mac)

/** User-Agent của điện thoại hoặc máy tính bảng (iPad đời cũ ghi "iPad"; Android máy tính bảng ghi "Android" không có "Mobile") */
export const MOBILE_UA =
  /iPhone|iPod|iPad|Android|Mobile|Silk|Kindle|Opera Mini|IEMobile/i;

/** Trang vẫn mở được trên điện thoại */
const ALLOWED = ["/", "/app", "/vneid", "/legal/bieu-phi"];

/** Hàm mobileTarget: trả về địa chỉ cần chuyển tới (null là được ở lại trang) */
export function mobileTarget(path: string): string | null {
  const p = path.replace(/\/+$/, "") || "/";
  if (ALLOWED.includes(p)) return null;
  return p === "/staff" || p.startsWith("/staff/") ? "/app?from=staff" : "/app";
}

/** Chạy trước khi vẽ trang: iPad (iPadOS 13 trở đi) báo mình là "Macintosh" nên máy chủ không nhận ra,
 *  ở trình duyệt thì nhận ra nhờ màn hình cảm ứng (máy Mac không có cảm ứng) */
export const MOBILE_SCRIPT = `(function(){try{var n=navigator;if(!(/Macintosh/.test(n.userAgent)&&n.maxTouchPoints>1))return;var p=location.pathname.replace(/\\/+$/,"")||"/";if(${JSON.stringify(ALLOWED)}.indexOf(p)>=0)return;location.replace(p==="/staff"||p.indexOf("/staff/")===0?"/app?from=staff":"/app")}catch(e){}})();`;
