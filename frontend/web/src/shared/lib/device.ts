// Mã thiết bị của trình duyệt: sinh ngẫu nhiên một lần, lưu trong trình duyệt.
// Backend dùng mã này để biết trình duyệt đã được tin cậy chưa (không dùng thông tin phần cứng).
const KEY = "daivi-device";

// Hàm deviceKey: lấy mã thiết bị (chưa có thì tạo mới)
export function deviceKey(): string {
  try {
    let k = localStorage.getItem(KEY);
    if (!k) {
      const b = new Uint8Array(16);
      crypto.getRandomValues(b);
      k =
        "web-" + Array.from(b, (x) => x.toString(16).padStart(2, "0")).join("");
      localStorage.setItem(KEY, k);
    }
    return k;
  } catch {
    return "web-tam-thoi-" + Date.now().toString(16).padStart(16, "0");
  }
}

/** Hàm deviceName: tên dễ đọc của trình duyệt, ví dụ "Chrome · Windows" */
export function deviceName(): string {
  const ua = typeof navigator === "undefined" ? "" : navigator.userAgent;
  const br = /Edg\//.test(ua)
    ? "Edge"
    : /OPR\//.test(ua)
      ? "Opera"
      : /Chrome\//.test(ua)
        ? "Chrome"
        : /Firefox\//.test(ua)
          ? "Firefox"
          : /Safari\//.test(ua)
            ? "Safari"
            : "Trình duyệt";
  const os = /Windows/.test(ua)
    ? "Windows"
    : /Mac OS X/.test(ua)
      ? "macOS"
      : /Android/.test(ua)
        ? "Android"
        : /iPhone|iPad/.test(ua)
          ? "iOS"
          : /Linux/.test(ua)
            ? "Linux"
            : "";
  return os ? `${br} · ${os}` : br;
}
