// Gọi API backend Go. Đường dẫn bắt đầu bằng /api/v1, Next.js tự chuyển sang backend (xem next.config.ts).
// Backend trả { data } khi thành công, { error: { code, message, details } } khi lỗi.

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public details?: unknown,
  ) {
    super(message);
  }
}

// Kiểu Opts: tùy chọn khi gọi API
type Opts = {
  method?: string;
  body?: unknown;
  token?: string | null;
  timeoutMs?: number;
};

/** Hàm api: gọi một API. Lỗi mạng hoặc quá thời gian chờ (mặc định 15 giây) đều thành ApiError NETWORK_ERROR. */
export async function api<T>(
  path: string,
  { method = "GET", body, token, timeoutMs = 15000 }: Opts = {},
): Promise<T> {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), timeoutMs);
  const headers: Record<string, string> = { Accept: "application/json" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (token) headers.Authorization = "Bearer " + token;
  try {
    const res = await fetch(path, {
      method,
      headers,
      signal: ctrl.signal,
      cache: "no-store",
      credentials: "same-origin",
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    const data = await res.json().catch(() => null);
    if (!res.ok || !data || !("data" in data)) {
      throw new ApiError(
        res.status,
        data?.error?.code ?? "NETWORK_ERROR",
        data?.error?.message ?? "Không kết nối được máy chủ",
        data?.error?.details,
      );
    }
    return data.data as T;
  } catch (e) {
    if (e instanceof ApiError) throw e;
    throw new ApiError(0, "NETWORK_ERROR", "Không kết nối được máy chủ");
  } finally {
    clearTimeout(timer);
  }
}

/** Hàm apiGet: GET không cần đăng nhập (giữ lại cho các chỗ đang dùng) */
export function apiGet<T>(path: string, timeoutMs = 10000) {
  return api<T>(path, { timeoutMs });
}

// Hàm apiPost: POST, token có thì gửi kèm
export function apiPost<T>(path: string, body: unknown, token?: string | null) {
  return api<T>(path, { method: "POST", body, token });
}
