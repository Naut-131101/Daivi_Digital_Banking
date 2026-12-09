"use client";
// Câu hỏi thường gặp: mỗi lúc chỉ mở một câu, mở/đóng có hiệu ứng mượt.
// Khung giữ sẵn chiều cao cho câu trả lời dài nhất nên mở câu khác không làm trang dãn ra, kéo lên xuống.
import { useEffect, useRef, useState } from "react";
import { useT } from "@/shared/i18n";

// Component Faq: mục câu hỏi thường gặp
export default function Faq() {
  const { t } = useT();
  const [open, setOpen] = useState(0);
  const box = useRef<HTMLDivElement>(null);
  const [minH, setMinH] = useState<number>();

  // Chiều cao khung = tất cả câu hỏi đóng + câu trả lời cao nhất
  useEffect(() => {
    // Hàm measure: đo chiều cao để đặt cho khung
    const measure = () => {
      const el = box.current;
      if (!el) return;
      const items = Array.from(el.querySelectorAll<HTMLElement>(".fq-i"));
      const closed = items.reduce(
        (s, it) =>
          s + (it.querySelector<HTMLElement>(".fq-q")?.offsetHeight ?? 0) + 14,
        0,
      );
      const tallest = Math.max(
        0,
        ...items.map(
          (it) => it.querySelector<HTMLElement>(".fq-a p")?.scrollHeight ?? 0,
        ),
      );
      setMinH(closed + tallest + 4);
    };
    measure();
    window.addEventListener("resize", measure);
    return () => window.removeEventListener("resize", measure);
  }, [t]);

  return (
    <section className="sec" id="faq">
      <h2
        className="rv2"
        style={{ fontSize: "clamp(28px,3.4vw,46px)", letterSpacing: "-.02em" }}
      >
        {t.faq.title}
      </h2>
      <div className="fq" ref={box} style={{ minHeight: minH }}>
        {t.faq.items.map(([q, a], i) => (
          <div key={i} className={"fq-i" + (open === i ? " on" : "")}>
            <button
              type="button"
              className="fq-q"
              aria-expanded={open === i}
              onClick={() => setOpen(open === i ? -1 : i)}
            >
              {q}
            </button>
            <div className="fq-a" aria-hidden={open !== i}>
              <p>{a}</p>
            </div>
          </div>
        ))}
      </div>
    </section>
  );
}
