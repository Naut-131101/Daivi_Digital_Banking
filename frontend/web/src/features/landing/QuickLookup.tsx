"use client";
// Thanh tra cứu nhanh bên trái màn hình: 3 nút (lãi suất, tỷ giá, ATM), bấm để mở bảng nhỏ.
// Đóng khi bấm Esc, bấm ra ngoài, hoặc bấm vào liên kết trong bảng.
import { useEffect, useRef, useState } from "react";
import Icon, { type IconName } from "@/shared/ui/Icon";
import { PROVINCES } from "./landing-data";
import { useT } from "@/shared/i18n";
import { useLanding } from "./LandingState";
import { AnimatedNumber, Chips } from "./ui";
import { atmPoints } from "./AtmFinder";
import { Skeleton } from "@/shared/app/Loading";

const TOOLS: [string, IconName][] = [
  ["k1", "percent"],
  ["k2", "coins"],
  ["k3", "pin"],
];

// Component QuickLookup: thanh tra cứu nhanh
export default function QuickLookup() {
  const { t, fmt, locale } = useT();
  const L = t.lookup;
  const { board, status, retry, province, setProvince } = useLanding();
  const [open, setOpen] = useState<string | null>(null);
  const [shown, setShown] = useState("k1"); // bảng đang hiển thị (giữ nguyên khi đóng để hiệu ứng trượt ra đẹp)
  const [term, setTerm] = useState(4); // mặc định kỳ hạn 12 tháng
  const [cur, setCur] = useState(0);
  const [amt, setAmt] = useState("100");
  const panel = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    // Hàm esc: bấm Esc thì đóng bảng
    const esc = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(null);
    };
    // Hàm out: bấm ra ngoài thì đóng bảng
    const out = (e: PointerEvent) => {
      if (!(e.target as Element).closest?.(".lkp,.pl2")) setOpen(null);
    };
    addEventListener("keydown", esc);
    document.addEventListener("pointerdown", out);
    return () => {
      removeEventListener("keydown", esc);
      document.removeEventListener("pointerdown", out);
    };
  }, [open]);

  // Hàm toggle: mở / đóng bảng tương ứng với nút
  const toggle = (k: string) => {
    setShown(k);
    setOpen((o) => (o === k ? null : k));
  };
  // Hàm close: đóng bảng
  const close = () => setOpen(null);

  // Số liệu lấy từ backend; chưa tải xong thì các ô số hiện khung xương, tải lỗi thì hiện dấu – và nút Thử lại
  const failed = status === "error";
  const wait = (w: number | string, h?: number) =>
    failed ? <span className="lk-na">–</span> : <Skeleton w={w} h={h} />;
  const errRow = failed ? (
    <p className="lk-err" role="alert">
      {t.rates.err}{" "}
      <button type="button" onClick={retry}>
        {t.rates.retry}
      </button>
    </p>
  ) : null;
  const deposits = board?.deposits ?? [];
  const fxs = board?.fx ?? [];
  const dep = deposits[Math.min(term, deposits.length - 1)];
  const q = fxs[Math.min(cur, fxs.length - 1)];
  const months = dep?.term_months ?? 0,
    rate = dep?.rate ?? 0;
  const code = q?.currency ?? "",
    buy = q?.buy ?? 0,
    sell = q?.sell ?? 0,
    dg = q && q.central < 1000 ? 2 : 0;
  const interest = (((100 * rate) / 100) * months) / 12;
  const count = atmPoints(province, PROVINCES[province][0], t.atm).length;

  return (
    <>
      <div className="pl2" role="toolbar" aria-label={L.aria}>
        {TOOLS.map(([k, ic], i) => (
          <button
            key={k}
            className={open === k ? "on" : undefined}
            aria-label={L.tools[i]}
            onClick={() => toggle(k)}
          >
            <span>
              <Icon n={ic} s={24} />
            </span>
            <span className="tip">{L.tools[i]}</span>
          </button>
        ))}
      </div>
      <div
        className={"lkp" + (open ? " open" : "")}
        ref={panel}
        role="dialog"
        aria-label={L.panel}
      >
        <div className={"lkc" + (shown === "k1" ? " on" : "")}>
          <div className="lkh">
            <span className="ic">
              <Icon n="percent" s={22} />
            </span>
            <div>
              <h3>{L.rateTitle}</h3>
              <small>{L.rateSub}</small>
            </div>
          </div>
          <div className="lbl">{L.chooseTerm}</div>
          <Chips
            className="chp sm g3"
            items={deposits.map((d) => t.rates.months(d.term_months))}
            value={term}
            onChange={setTerm}
          />
          <div className="rcard">
            <small>{L.rateCard}</small>
            <div className="rbig">
              {dep ? (
                <AnimatedNumber value={rate} digits={2} unit="%" />
              ) : (
                wait(110, 34)
              )}
              <span>{L.perYear}</span>
            </div>
            <p className="rhint">
              {dep
                ? L.hint(
                    months,
                    interest.toLocaleString(locale, {
                      maximumFractionDigits: 1,
                    }),
                  )
                : wait("90%")}
            </p>
          </div>
          {errRow}
          <a className="btn" href="#calculator" onClick={close}>
            {L.toCalc}
          </a>
        </div>
        <div className={"lkc" + (shown === "k2" ? " on" : "")}>
          <div className="lkh">
            <span className="ic">
              <Icon n="coins" s={22} />
            </span>
            <div>
              <h3>{L.fxTitle}</h3>
              <small>{L.fxSub}</small>
            </div>
          </div>
          <div className="lbl">{L.currency}</div>
          <select
            className="sel"
            aria-label={L.chooseCur}
            value={cur}
            onChange={(e) => setCur(+e.target.value)}
          >
            {fxs.map((f, i) => (
              <option key={f.currency} value={i}>
                {f.currency}
              </option>
            ))}
          </select>
          <div className="rpair">
            <div className="rcard">
              <small>{L.buy}</small>
              {q ? <AnimatedNumber value={buy} digits={dg} /> : wait(90, 22)}
              <span>{t.cur}</span>
            </div>
            <div className="rcard">
              <small>{L.sell}</small>
              {q ? <AnimatedNumber value={sell} digits={dg} /> : wait(90, 22)}
              <span>{t.cur}</span>
            </div>
          </div>
          {errRow}
          <div className="lbl">{L.convert}</div>
          <div className="qcv">
            <input
              type="number"
              min="0"
              inputMode="decimal"
              aria-label={L.qty}
              value={amt}
              onChange={(e) => setAmt(e.target.value)}
            />
            <em>{code}</em>
            <span>≈</span>
            <b>{fmt(Math.round((+amt || 0) * buy))}</b>
            <em>{t.cur}</em>
          </div>
          <a className="btn" href="#rates" onClick={close}>
            {L.toTable}
          </a>
        </div>
        <div className={"lkc" + (shown === "k3" ? " on" : "")}>
          <div className="lkh">
            <span className="ic">
              <Icon n="pin" s={22} />
            </span>
            <div>
              <h3>{L.atmTitle}</h3>
              <small>{L.atmSub}</small>
            </div>
          </div>
          <div className="lbl">{L.province}</div>
          <select
            className="sel"
            aria-label={L.chooseProv}
            value={province}
            onChange={(e) => setProvince(e.target.value)}
          >
            {Object.keys(PROVINCES).map((p) => (
              <option key={p}>{p}</option>
            ))}
          </select>
          <div className="rcard rrow">
            <b>{count}</b>
            <div>
              <strong>{L.near}</strong>
              <small>{L.nearSub}</small>
            </div>
          </div>
          <a className="btn" href="#atm" onClick={close}>
            {L.toMap}
          </a>
        </div>
      </div>
    </>
  );
}
