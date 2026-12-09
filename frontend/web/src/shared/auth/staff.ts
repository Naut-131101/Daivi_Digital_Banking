// Phiên đăng nhập của NHÂN VIÊN trên web: lưu trong localStorage nên mọi tab của cùng trình duyệt dùng chung 1 phiên
// (đang đăng nhập thì mở tab mới vào trang đăng nhập sẽ được chuyển thẳng vào cổng; đăng xuất ở 1 tab thì các tab khác cũng thoát).
// Muốn đăng nhập tài khoản khác cùng lúc thì dùng cửa sổ ẩn danh. Máy chủ chỉ giữ 1 phiên cho mỗi nhân viên.
import { api, ApiError } from "@/shared/api/client";
import type { StaffView } from "@/shared/api/types";

const KEY = "daivi-staff";
// Kiểu StaffSession: phiên đăng nhập của nhân viên
export type StaffSession = {
  access: string;
  refresh?: string;
  staff: StaffView;
  permissions: string[];
  scope: string;
};

// Hàm getStaff: đọc phiên nhân viên trong localStorage
export function getStaff(): StaffSession | null {
  try {
    return JSON.parse(localStorage.getItem(KEY) || "null");
  } catch {
    return null;
  }
}
// Hàm setStaff: lưu phiên nhân viên (null là xóa)
export function setStaff(s: StaffSession | null) {
  try {
    if (s) localStorage.setItem(KEY, JSON.stringify(s));
    else localStorage.removeItem(KEY);
  } catch {
    /* bỏ qua */
  }
}

/** Hàm staffCall: gọi API nhân viên, access token hết hạn thì dùng refresh token lấy token mới rồi gọi lại */
export async function staffCall<T>(
  path: string,
  opts: { method?: string; body?: unknown } = {},
): Promise<T> {
  const s = getStaff();
  if (!s) throw new ApiError(401, "UNAUTHENTICATED", "Chưa đăng nhập");
  try {
    return await api<T>(path, { ...opts, token: s.access });
  } catch (e) {
    if (e instanceof ApiError && e.code === "TOKEN_EXPIRED" && s.refresh) {
      // Nhiều tab cùng hết hạn token: khóa để chỉ 1 tab làm mới, các tab sau dùng luôn token mới (refresh token chỉ dùng được 1 lần)
      const renew = async () => {
        const cur = getStaff();
        if (!cur) throw new ApiError(401, "UNAUTHENTICATED", "Chưa đăng nhập");
        if (cur.access !== s.access) return cur.access;
        const r = await api<{ access_token: string; refresh_token: string }>(
          "/api/v1/auth/refresh",
          { method: "POST", body: { refresh_token: cur.refresh } },
        );
        setStaff({ ...cur, access: r.access_token, refresh: r.refresh_token });
        return r.access_token;
      };
      const token =
        typeof navigator !== "undefined" && navigator.locks
          ? await navigator.locks.request("daivi-staff-refresh", renew)
          : await renew();
      return api<T>(path, { ...opts, token });
    }
    throw e;
  }
}

/** Hàm staffDownload: tải một file (ví dụ CSV nhật ký, AD-10) bằng token nhân viên rồi lưu về máy.
 *  Token hết hạn thì gọi staffCall một API nhẹ để làm mới rồi tải lại. */
export async function staffDownload(path: string, filename: string) {
  const get = async () => {
    const s = getStaff();
    if (!s) throw new ApiError(401, "UNAUTHENTICATED", "Chưa đăng nhập");
    return fetch(path, {
      headers: { Authorization: "Bearer " + s.access },
      cache: "no-store",
    });
  };
  let res = await get();
  if (res.status === 401) {
    await staffCall("/api/v1/auth/me");
    res = await get();
  }
  if (!res.ok) {
    const d = await res.json().catch(() => null);
    throw new ApiError(
      res.status,
      d?.error?.code ?? "NETWORK_ERROR",
      d?.error?.message ?? "Không tải được file",
      d?.error?.details,
    );
  }
  const url = URL.createObjectURL(await res.blob());
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
