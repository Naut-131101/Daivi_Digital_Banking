"use client";
// Thành phần nhỏ dùng lại trong landing
import { useEffect, useRef, useState } from "react";
import gsap from "gsap";
import { useT } from "@/shared/i18n";

/** Component Chips: hàng nút lọc, nút đang chọn có class "on" */
export function Chips({
  items,
  value,
  onChange,
  className = "chp sm",
  id,
  style,
}: {
  items: string[];
  value: number;
  onChange: (i: number) => void;
  className?: string;
  id?: string;
  style?: React.CSSProperties;
}) {
  return (
    <div className={className} id={id} style={style}>
      {items.map((t, i) => (
        <button
          key={i}
          type="button"
          className={i === value ? "on" : undefined}
          onClick={() => onChange(i)}
        >
          {t}
        </button>
      ))}
    </div>
  );
}

/** Component AnimatedNumber: số tự chạy từ giá trị cũ sang giá trị mới (dùng GSAP) */
export function AnimatedNumber({
  value,
  digits = 0,
  unit = "",
  as: Tag = "b",
  ...rest
}: {
  value: number;
  digits?: number;
  unit?: string;
  as?: "b" | "span";
} & React.HTMLAttributes<HTMLElement>) {
  const { fmt } = useT();
  const [shown, setShown] = useState(value);
  const cur = useRef(value);
  useEffect(() => {
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      cur.current = value;
      setShown(value);
      return;
    }
    const o = { v: cur.current };
    const t = gsap.to(o, {
      v: value,
      duration: 0.6,
      ease: "power2.out",
      onUpdate: () => {
        cur.current = o.v;
        setShown(o.v);
      },
    });
    return () => {
      t.kill();
    };
  }, [value]);
  return <Tag {...rest}>{fmt(shown, digits, unit)}</Tag>;
}

/** Hàm onEnter: cho phần tử bấm được bằng phím Enter hoặc Space (giống nút) */
export function onEnter(fn: () => void) {
  return (e: React.KeyboardEvent) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      fn();
    }
  };
}
