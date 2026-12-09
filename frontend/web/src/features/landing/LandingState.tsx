"use client";
// Dữ liệu dùng chung giữa nhiều mục của landing:
// - bảng lãi suất và tỷ giá lấy từ backend (GET /api/v1/public/rates), tự hỏi lại mỗi phút
//   và mỗi khi người dùng quay lại tab. Admin đổi số thì trang hiện số mới ở lần hỏi kế tiếp.
// - tỉnh/thành đang chọn (dùng ở mục ATM và thanh tra cứu nhanh)
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { PROVINCES } from "./landing-data";
import { apiGet } from "@/shared/api/client";
import type { RateBoard } from "@/shared/api/types";

const POLL_MS = 60_000;

// Kiểu Status: trạng thái tải dữ liệu
type Status = "loading" | "ok" | "error";
// Kiểu State: dữ liệu dùng chung của landing
type State = {
  board: RateBoard | null; // null = chưa có dữ liệu
  status: Status; // loading: đang tải lần đầu; error: lỗi và chưa có dữ liệu nào
  checkedAt: Date | null; // lần hỏi backend thành công gần nhất
  retry: () => void;
  province: string;
  setProvince: (p: string) => void;
};

const Ctx = createContext<State | null>(null);
// Hook useLanding: lấy dữ liệu dùng chung của landing
export const useLanding = () => {
  const v = useContext(Ctx);
  if (!v) throw new Error("useLanding phải nằm trong LandingStateProvider");
  return v;
};

// Component LandingStateProvider: tải dữ liệu và chia sẻ cho các mục bên trong
export function LandingStateProvider({ children }: { children: ReactNode }) {
  const [board, setBoard] = useState<RateBoard | null>(null);
  const [status, setStatus] = useState<Status>("loading");
  const [checkedAt, setCheckedAt] = useState<Date | null>(null);
  const [province, setProvince] = useState(Object.keys(PROVINCES)[0]);
  const hasData = useRef(false);

  const load = useCallback(async () => {
    try {
      const data = await apiGet<RateBoard>("/api/v1/public/rates");
      setBoard(data);
      setStatus("ok");
      setCheckedAt(new Date());
      hasData.current = true;
    } catch {
      // Đã có số liệu thì giữ nguyên số cũ, chỉ báo lỗi khi chưa có gì để hiện
      if (!hasData.current) setStatus("error");
    }
  }, []);

  const retry = useCallback(() => {
    setStatus("loading");
    load();
  }, [load]);

  useEffect(() => {
    load();
    const id = setInterval(load, POLL_MS);
    // Hàm onVisible: người dùng quay lại tab thì tải lại số liệu
    const onVisible = () => {
      if (document.visibilityState === "visible") load();
    };
    document.addEventListener("visibilitychange", onVisible);
    return () => {
      clearInterval(id);
      document.removeEventListener("visibilitychange", onVisible);
    };
  }, [load]);

  return (
    <Ctx.Provider
      value={{ board, status, checkedAt, retry, province, setProvince }}
    >
      {children}
    </Ctx.Provider>
  );
}
