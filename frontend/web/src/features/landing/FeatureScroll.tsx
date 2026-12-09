"use client";
// Mục "Tính năng": 6 thẻ chạy ngang khi cuộn (máy tính), bấm để chọn một thẻ
import { useState } from "react";
import Icon from "@/shared/ui/Icon";
import { FEATURE_ICONS } from "./landing-data";
import { useT } from "@/shared/i18n";
import { onEnter } from "./ui";

// Component FeatureScroll: mục tính năng
export default function FeatureScroll() {
  const { t } = useT();
  const f = t.features;
  const [sel, setSel] = useState(-1);
  // Hàm pick: bấm thẻ đang chọn thì bỏ chọn, bấm thẻ khác thì chọn thẻ đó
  const pick = (i: number) => setSel((s) => (s === i ? -1 : i));
  return (
    <section className="hs" id="features">
      <div className="hd">
        {/* Mỗi chữ là một span để GSAP làm sáng dần khi cuộn */}
        <h2 className="lw">
          {f.title.split(" ").map((w, i) => (
            <span key={i}>
              <span className="w">{w}</span>{" "}
            </span>
          ))}
        </h2>
        <p>{f.sub}</p>
      </div>
      <div className="track">
        {f.items.map(([title, d], i) => (
          <div
            key={i}
            className={"fc" + (sel === i ? " on" : "")}
            tabIndex={0}
            onClick={() => pick(i)}
            onKeyDown={onEnter(() => pick(i))}
          >
            <div>
              <span className="ic">
                <Icon n={FEATURE_ICONS[i]} />
              </span>
              <h3>{title}</h3>
              <p>{d}</p>
            </div>
            <span className="n">{String(i + 1).padStart(2, "0")}</span>
          </div>
        ))}
      </div>
      <div className="pb">
        <i></i>
      </div>
    </section>
  );
}
