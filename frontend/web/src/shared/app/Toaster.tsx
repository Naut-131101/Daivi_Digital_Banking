"use client";
// Hiện các thông báo nổi ở góc trên phải màn hình. Không có nút X: bấm vào hộp để đóng, hoặc chờ thanh thời gian chạy hết.
import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { usePathname } from "next/navigation";
import { flushNext, toast, type ToastItem } from "@/shared/toast";
import "./toast.css";

const EMPTY: ToastItem[] = [];

// Component Toaster: danh sách các thông báo đang hiện
export default function Toaster() {
  const list = useSyncExternalStore(toast.subscribe, toast.get, () => EMPTY);
  const path = usePathname();
  useEffect(() => {
    flushNext();
  }, [path]);
  return (
    <div className="tst-wrap" aria-live="polite" role="status">
      {list.map((t) => (
        <Toast key={t.id} t={t} />
      ))}
    </div>
  );
}

// Component Toast: một hộp thông báo, tự đóng khi hết giờ (rê chuột vào thì dừng đếm)
function Toast({ t }: { t: ToastItem }) {
  const [paused, setPaused] = useState(false);
  const [out, setOut] = useState(false);
  const left = useRef(t.ms);
  const start = useRef(0);
  useEffect(() => {
    if (paused || out) return;
    start.current = Date.now();
    const h = setTimeout(() => setOut(true), left.current);
    return () => {
      clearTimeout(h);
      left.current -= Date.now() - start.current;
    };
  }, [paused, out]);
  useEffect(() => {
    if (!out) return;
    const h = setTimeout(() => toast.close(t.id), 220);
    return () => clearTimeout(h);
  }, [out, t.id]);
  return (
    <div
      className={"tst " + t.kind + (out ? " out" : "")}
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onClick={() => setOut(true)}
    >
      <i className="tst-ic" aria-hidden="true">
        <svg
          viewBox="0 0 24 24"
          width="16"
          height="16"
          fill="none"
          stroke="currentColor"
          strokeWidth="3"
          strokeLinecap="round"
          strokeLinejoin="round"
        >
          {t.kind === "ok" ? (
            <path d="M5 12.5l4.5 4.5L19 7.5" />
          ) : t.kind === "info" ? (
            <path d="M12 11v6M12 7.2v.1" />
          ) : (
            <path d="M12 6.5v7M12 17.3v.1" />
          )}
        </svg>
      </i>
      <p>{t.text}</p>
      <span
        className="tst-bar"
        style={{
          animationDuration: t.ms + "ms",
          animationPlayState: paused ? "paused" : "running",
        }}
      />
    </div>
  );
}
