"use client";
// Mục "Thẻ": bên trái là quyền lợi từng loại thẻ, bên phải là chồng 4 thẻ.
// Mặt thẻ ở BankCard.tsx. Rê chuột để thẻ nghiêng theo, bấm (hoặc Enter) để lật mặt sau.
// Hiệu ứng thẻ trượt chồng lên nhau khi cuộn nằm ở useLandingAnimations.
import { useRef } from "react";
import { CARDS } from "./landing-data";
import { useT } from "@/shared/i18n";
import BankCard, { useCardTilt } from "./BankCard";

// Component CardSection: mục thẻ
export default function CardSection() {
  const { t } = useT();
  const root = useRef<HTMLElement>(null);

  useCardTilt(root);

  return (
    <section className="sk" id="cards" ref={root}>
      <div className="in">
        <div>
          <h2>{t.cards.title}</h2>
          <div className="tx">
            {t.cards.items.map((c, n) => (
              <div key={n}>
                <h3>{c.title}</h3>
                <p>{c.desc}</p>
                <ul>
                  {c.items.map((x, j) => (
                    <li key={j}>{x}</li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </div>
        <div className="stage">
          {CARDS.map((c, i) => (
            <BankCard
              key={c.k}
              card={c}
              label={t.cards.flip(t.cards.items[i].title)}
            />
          ))}
        </div>
      </div>
    </section>
  );
}
