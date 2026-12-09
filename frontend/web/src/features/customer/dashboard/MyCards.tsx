"use client";
// Khối "Thẻ của tôi" trên trang chủ của khách: hiện mặt trước thẻ (dùng chung mặt thẻ BankCard của landing),
// bấm ‹ › hoặc dấu chấm để đổi thẻ; bên dưới là loại thẻ, trạng thái, hạn mức.
import { useRef, useState } from "react";
import type { CardView } from "@/shared/api/types";
import type { CardInfo } from "@/features/landing/landing-data";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import BankCard, { useCardTilt } from "@/features/landing/BankCard";
import { useFmt } from "@/shared/ui/kit";
import "@/features/landing/landing.css";

// Hàm toInfo: đổi dữ liệu thẻ của backend sang dạng mà BankCard cần
const toInfo = (c: CardView): CardInfo => ({
  k: c.design,
  logo: c.design === "k3" ? "card-logo-dark.png" : "card-logo-white.png",
  last: c.last4,
  exp: c.expiry,
  cvv: "",
  // tên hạng in trên thẻ (hạng mới chốt 28/11: Visa Debit, Visa Platinum Debit, Gold, Platinum, Signature)
  product:
    (
      {
        PLATINUM: "Platinum",
        VISA_PLATINUM: "Visa Platinum",
        VISA_DEBIT: "Visa",
        GOLD: "Gold",
        SIGNATURE: "Signature",
      } as Record<string, string>
    )[c.tier] ?? (c.product === "CREDIT" ? "Classic" : ""),
  debit: c.product === "DEBIT",
  physical: c.physical,
});

// Component MyCards: khối thẻ của tôi (cards = null là đang tải)
export default function MyCards({ cards }: { cards: CardView[] | null }) {
  const { t } = useT();
  const C = t.ui.home.cd;
  const f = useFmt();
  const [i, setI] = useState(0);
  const box = useRef<HTMLDivElement>(null);
  useCardTilt(box, [i, cards?.length]);
  if (!cards)
    return (
      <span
        className="dv-sk"
        style={{ width: "100%", height: 220, borderRadius: 18 }}
      />
    );
  if (cards.length === 0)
    return (
      <div className="empty">
        <Icon n="card" s={30} />
        <b>{t.ui.home.noCard}</b>
        {t.ui.home.noCardSub}
      </div>
    );
  const k = Math.min(i, cards.length - 1);
  const c = cards[k];
  const name =
    (c.product === "CREDIT"
      ? C.credit
      : c.tier === "PLATINUM" || c.tier === "VISA_PLATINUM"
        ? C.platinum
        : C.debit) + (c.physical ? "" : " · " + C.digital);
  return (
    <div className="mc">
      <div className="lp mc-card" ref={box}>
        <BankCard
          key={c.id}
          card={toInfo(c)}
          holder={c.holder_name}
          label={name + " · " + C.flip}
          accountNo={c.account_no}
          masked
        />
      </div>
      {cards.length > 1 && (
        <div className="mc-nav">
          <button
            onClick={() => setI((k - 1 + cards.length) % cards.length)}
            aria-label="‹"
          >
            ‹
          </button>
          {cards.map((x, j) => (
            <button
              key={x.id}
              className={"dot" + (j === k ? " on" : "")}
              onClick={() => setI(j)}
              aria-label={String(j + 1)}
            />
          ))}
          <button onClick={() => setI((k + 1) % cards.length)} aria-label="›">
            ›
          </button>
        </div>
      )}
      {/* Khung thông tin giữ chiều cao của thẻ nhiều dòng nhất để đổi thẻ không bị giật */}
      <div
        className="mc-kvw"
        style={{
          minHeight: cards.some((x) => x.credit_limit != null)
            ? 5 * 52 + 2
            : 4 * 52 + 2,
        }}
      >
        <div className="kv">
          <div>
            <span>{C.type}</span>
            <b>{name}</b>
          </div>
          <div>
            <span>{C.status}</span>
            <b
              style={{
                color: c.status === "ACTIVE" ? "var(--ok)" : "var(--bad)",
              }}
            >
              {c.status === "ACTIVE" ? C.active : C.locked}
            </b>
          </div>
          {c.credit_limit != null && (
            <div>
              <span>{C.creditLimit}</span>
              <b>{f.money(c.credit_limit)}</b>
            </div>
          )}
          <div>
            <span>{C.daily}</span>
            <b>{f.money(c.daily_limit)}</b>
          </div>
          <div>
            <span>{C.use}</span>
            <b>{c.physical ? C.usePhysical : C.useDigital}</b>
          </div>
        </div>
      </div>
    </div>
  );
}
