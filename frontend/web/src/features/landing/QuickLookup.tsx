"use client";
// Thanh tra cứu nhanh: 3 nút (lãi suất, tỷ giá, ATM), bấm để mở bảng nhỏ.
// Máy tính: thanh dọc bên trái, bảng mở cạnh thanh. Điện thoại: thanh ngang góc dưới trái, bảng trượt lên từ đáy màn hình.
// Đóng khi bấm Esc, bấm ra ngoài, bấm nút X hoặc bấm vào liên kết trong bảng.
import { useEffect, useState } from "react";
import Icon, { type IconName } from "@/shared/ui/Icon";
import { PROVINCES } from "./landing-data";
import { useT } from "@/shared/i18n";
import { useLanding } from "./LandingState";
import { AnimatedNumber, Chips } from "./ui";
import { atmPoints } from "./AtmFinder";
import Flag from "./Flag";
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

  useEffect(() => {
    if (!open) return;
    // Hàm esc: bấm Esc thì đóng bảng
    const esc = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(null);
    };
    // Hàm out: bấm ra ngoài thì đóng bảng
    const out = (e: PointerEvent) => {
      if (!(e.target as Element).closest?.(".qk,.pl2")) setOpen(null);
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
  // tiền lãi (triệu đồng) khi gửi 100 triệu: lãi đơn, trả cuối kỳ
  const interest = (((100 * rate) / 100) * months) / 12;
  const district = PROVINCES[province][0];
  const points = atmPoints(province, district, t.atm);

  // Hàm head: phần đầu bảng (icon, tiêu đề, nút đóng)
  const head = (ic: IconName, title: string, sub: string) => (
    <div className="qk-h">
      <span className="qk-ic">
        <Icon n={ic} s={22} />
      </span>
      <div>
        <h3>{title}</h3>
        <small>{sub}</small>
      </div>
      <button
        type="button"
        className="qk-x"
        aria-label={L.close}
        onClick={close}
      >
        <Icon n="close" s={18} />
      </button>
    </div>
  );
  // Hàm foot: nút dẫn tới mục chi tiết trên trang
  const foot = (href: string, text: string) => (
    <a className="btn qk-go" href={href} onClick={close}>
      {text} →
    </a>
  );

  return (
    <>
      <div className="pl2" role="toolbar" aria-label={L.aria}>
        {TOOLS.map(([k, ic], i) => (
          <button
            key={k}
            className={open === k ? "on" : undefined}
            aria-label={L.tools[i]}
            aria-expanded={open === k}
            onClick={() => toggle(k)}
          >
            <span>
              <Icon n={ic} s={24} />
            </span>
            <span className="tip">{L.tools[i]}</span>
          </button>
        ))}
      </div>
      <div className={"qk-bd" + (open ? " open" : "")} aria-hidden="true" />
      <div
        className={"qk" + (open ? " open" : "")}
        role="dialog"
        aria-label={L.panel}
      >
        {shown === "k1" && (
          <div className="qk-c">
            {head("percent", L.rateTitle, L.rateSub)}
            <div className="qk-l">{L.chooseTerm}</div>
            <Chips
              className="qk-chips"
              items={deposits.map((d) => t.rates.months(d.term_months))}
              value={term}
              onChange={setTerm}
            />
            <div className="qk-hero">
              <small>{L.rateCard}</small>
              <div className="qk-big">
                {dep ? (
                  <AnimatedNumber value={rate} digits={2} unit="%" />
                ) : (
                  wait(110, 34)
                )}
                <span>{L.perYear}</span>
              </div>
              <div className="qk-row">
                <span>
                  {L.deposit} · {dep ? t.rates.months(months) : "…"}
                </span>
                <span>
                  {L.earn}{" "}
                  <b>
                    {dep
                      ? L.million(
                          interest.toLocaleString(locale, {
                            maximumFractionDigits: 1,
                          }),
                        )
                      : "…"}
                  </b>
                </span>
              </div>
            </div>
            {errRow}
            {foot("#calculator", L.toCalc)}
          </div>
        )}
        {shown === "k2" && (
          <div className="qk-c">
            {head("coins", L.fxTitle, L.fxSub)}
            <div className="qk-l">{L.currency}</div>
            <div className="qk-sel">
              {code && <Flag code={code} />}
              <select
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
              <Icon n="down" s={18} />
            </div>
            <div className="qk-2">
              <div className="qk-tile">
                <small>{L.buy}</small>
                <b>
                  {q ? (
                    <AnimatedNumber value={buy} digits={dg} />
                  ) : (
                    wait(90, 22)
                  )}
                </b>
              </div>
              <div className="qk-tile">
                <small>{L.sell}</small>
                <b>
                  {q ? (
                    <AnimatedNumber value={sell} digits={dg} />
                  ) : (
                    wait(90, 22)
                  )}
                </b>
              </div>
            </div>
            {errRow}
            <div className="qk-l">{L.convert}</div>
            <div className="qk-cv">
              <label className="qk-in">
                <input
                  type="number"
                  min="0"
                  inputMode="decimal"
                  aria-label={L.qty}
                  value={amt}
                  onChange={(e) => setAmt(e.target.value)}
                />
                <em>{code}</em>
              </label>
              <span className="qk-eq">=</span>
              <b>
                {fmt(Math.round((+amt || 0) * buy))} <em>{t.cur}</em>
              </b>
            </div>
            {foot("#rates", L.toTable)}
          </div>
        )}
        {shown === "k3" && (
          <div className="qk-c">
            {head("pin", L.atmTitle, L.atmSub)}
            <div className="qk-l">{L.province}</div>
            <div className="qk-sel">
              <select
                aria-label={L.chooseProv}
                value={province}
                onChange={(e) => setProvince(e.target.value)}
              >
                {Object.keys(PROVINCES).map((p) => (
                  <option key={p}>{p}</option>
                ))}
              </select>
              <Icon n="down" s={18} />
            </div>
            <div className="qk-l">{L.near(points.length, district)}</div>
            <ul className="qk-list">
              {points.slice(0, 3).map((p) => (
                <li key={p.name}>
                  <span className={"qk-dot" + (p.branch ? " br" : "")}>
                    <Icon n={p.branch ? "bank" : "pin"} s={16} />
                  </span>
                  <div>
                    <b>{p.name}</b>
                    <small>{p.addr}</small>
                  </div>
                  <em className={p.hours === t.atm.open24 ? "ok" : undefined}>
                    {p.hours === t.atm.open24 ? "24/7" : p.hours}
                  </em>
                </li>
              ))}
            </ul>
            {foot("#atm", L.toMap)}
          </div>
        )}
      </div>
    </>
  );
}
