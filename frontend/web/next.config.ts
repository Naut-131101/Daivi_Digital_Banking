import type { NextConfig } from "next";

const BACKEND_URL = process.env.BACKEND_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  reactStrictMode: true,
  // Không tự tạo file AGENTS.md (dự án không để file hướng dẫn trong code)
  agentRules: false,
  // Cho phép mở web lúc chạy dev bằng địa chỉ mạng LAN (điện thoại quét QR VNeID mở trang /vneid trên máy tính)
  allowedDevOrigins: ["192.168.*.*", "10.*.*.*", "172.*.*.*"],
  // Mọi request /api/v1/... từ trình duyệt được chuyển sang backend Go (cùng tên miền với web, không vướng CORS)
  async rewrites() {
    return [
      { source: "/api/v1/:path*", destination: `${BACKEND_URL}/api/v1/:path*` },
    ];
  },
};

export default nextConfig;
