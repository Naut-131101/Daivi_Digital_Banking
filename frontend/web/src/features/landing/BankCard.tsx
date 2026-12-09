// Thẻ ngân hàng DAIVI (mặt trước + mặt sau), dùng ở landing và sau này ở trang Thẻ.
// Chữ in trên thẻ cố định bằng tiếng Anh giống thẻ thật, không đổi theo ngôn ngữ trang.
import { useEffect, type RefObject } from "react";
import type { CardInfo } from "./landing-data";

/** Hook useCardTilt: rê chuột thì thẻ nghiêng theo và có luồng sáng, bấm (hoặc Enter) để lật mặt sau.
 *  Gắn cho mọi thẻ .bc nằm trong root; đổi deps (ví dụ thẻ đang chọn) thì gắn lại. */
export function useCardTilt(
  root: RefObject<HTMLElement | null>,
  deps: unknown[] = [],
) {
  useEffect(() => {
    const offs: (() => void)[] = [];
    root.current?.querySelectorAll<HTMLElement>(".bc").forEach((c) => {
      const d = c.querySelector<HTMLElement>(".cd");
      if (!d) return;
      let rx = 0,
        ry = 0,
        f = 0;
      // Hàm apply: xoay thẻ theo góc hiện tại
      const apply = () => {
        d.style.transform = `rotateX(${rx}deg) rotateY(${ry + f}deg)`;
      };
      // Hàm flip: lật thẻ sang mặt kia
      const flip = () => {
        f = f ? 0 : 180;
        apply();
      };
      // Hàm move: tính góc nghiêng theo vị trí chuột
      const move = (e: PointerEvent) => {
        const r = c.getBoundingClientRect(),
          x = (e.clientX - r.left) / r.width - 0.5,
          y = (e.clientY - r.top) / r.height - 0.5;
        ry = x * 18;
        rx = -y * 14;
        c.style.setProperty("--mx", (x + 0.5) * 100 + "%");
        c.style.setProperty("--my", (y + 0.5) * 100 + "%");
        apply();
      };
      // Hàm leave: chuột rời thẻ thì thẻ trở về thẳng
      const leave = () => {
        rx = 0;
        ry = 0;
        apply();
      };
      // Hàm key: bấm Enter hoặc Space để lật thẻ
      const key = (e: KeyboardEvent) => {
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault();
          flip();
        }
      };
      // Hàm reset: đưa thẻ về mặt trước, nằm thẳng (landing gọi khi người dùng cuộn qua khỏi mục Thẻ)
      const reset = () => {
        f = 0;
        rx = 0;
        ry = 0;
        apply();
      };
      c.addEventListener("dv-card-reset", reset);
      c.addEventListener("pointermove", move);
      c.addEventListener("pointerleave", leave);
      c.addEventListener("click", flip);
      c.addEventListener("keydown", key);
      offs.push(() => {
        c.removeEventListener("dv-card-reset", reset);
        c.removeEventListener("pointermove", move);
        c.removeEventListener("pointerleave", leave);
        c.removeEventListener("click", flip);
        c.removeEventListener("keydown", key);
      });
    });
    return () => offs.forEach((f) => f());
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);
}

/** Component Drum: hoa văn trống đồng (dùng cho cả hai mặt thẻ và ô số dư ở Tổng quan) */
export function Drum({ className = "dr" }: { className?: string }) {
  return (
    <svg className={className} viewBox="0 0 120 120" aria-hidden="true">
      <circle cx="60" cy="60" r="56" />
      <circle cx="60" cy="60" r="48" strokeDasharray="2 4" />
      <circle cx="60" cy="60" r="40" />
      <circle cx="60" cy="60" r="34" strokeWidth="5" strokeDasharray="3 3" />
      <circle cx="60" cy="60" r="28" />
      <path
        d="M86 60L70.2 64.2L78.4 78.4L64.2 70.2L60 86L55.8 70.2L41.6 78.4L49.8 64.2L34 60L49.8 55.8L41.6 41.6L55.8 49.8L60 34L64.2 49.8L78.4 41.6L70.2 55.8Z"
        fill="currentColor"
        fillOpacity=".25"
      />
      <circle cx="60" cy="60" r="6" fill="currentColor" />
    </svg>
  );
}

// Component BankCard: thẻ ngân hàng có mặt trước và mặt sau
export default function BankCard({
  card,
  holder = "NGUYEN VAN AN",
  label,
  accountNo,
  masked,
}: {
  card: CardInfo;
  holder?: string;
  label: string;
  accountNo?: string; // số tài khoản thật (trang khách); bỏ trống thì dùng số mẫu của landing
  masked?: boolean; // trang khách: mặt sau che số thẻ và CVV
}) {
  const c = card;
  return (
    <div className="bc" tabIndex={0} aria-label={label}>
      <div className={"cd " + c.k}>
        <div className="fr">
          <Drum />
          <div className="r">
            <img src={"/images/" + c.logo} alt="DAIVI" />
          </div>
          {/* Thẻ phi vật lý không có chip và biểu tượng thanh toán không chạm */}
          <div className="crw">
            {c.physical && <div className="chip"></div>}
            {c.physical && (
              <svg className="ctl" viewBox="0 0 24 24" aria-hidden="true">
                <path d="M7 8.5c1.6 2.2 1.6 4.8 0 7M10.5 6.5c2.6 3.4 2.6 7.6 0 11M14 4.5c3.6 4.6 3.6 10.4 0 15" />
              </svg>
            )}
          </div>
          <div>
            <div className="no">•••• •••• •••• {c.last}</div>
            <div className="nm">
              <div>
                <span>{holder}</span>
                <em>VALID THRU {c.exp}</em>
              </div>
              <div className="vs">
                {c.product && <small>{c.product.toUpperCase()}</small>}
                <b>VISA</b>
                {c.debit && <i className="dbt">DEBIT</i>}
              </div>
            </div>
          </div>
        </div>
        <div className="bk">
          <Drum />
          <div className="mg"></div>
          <div className="sgr">
            <div className="sg">AUTHORIZED SIGNATURE</div>
            <div className="cvv">
              <small>CVV</small>
              <b>{masked ? "•••" : c.cvv}</b>
            </div>
          </div>
          <div className="bi">
            <div className="wide">
              <small>CARD NUMBER</small>
              <b>
                {masked ? "•••• •••• •••• " : "4000 0012 3456 "}
                {c.last}
              </b>
            </div>
            <div>
              <small>CARDHOLDER</small>
              <b>{holder}</b>
            </div>
            <div>
              <small>ACCOUNT NO.</small>
              <b>
                {accountNo
                  ? accountNo.replace(/(\d{4})(\d{4})(\d+)/, "$1 $2 $3")
                  : `9001 ${c.last} 07`}
              </b>
            </div>
            <div>
              <small>VALID THRU</small>
              <b>{c.exp}</b>
            </div>
          </div>
          <div className="bf">
            <span>24/7 HOTLINE 1900 xxxx · daivi.io.vn</span>
            <span>ISSUED BY DAIVI</span>
          </div>
        </div>
      </div>
    </div>
  );
}
