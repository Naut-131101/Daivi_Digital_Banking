"use client";
// Mục "Lãi suất và tỷ giá": hai bảng có lọc, mũi tên tăng/giảm và biểu đồ nhỏ 7 kỳ.
// Số liệu lấy từ backend, tự hỏi lại mỗi phút (LandingState). Chưa có số liệu thì hiện khung xương, lỗi thì có nút "Thử lại".
import { useState } from "react";
import { useLanding } from "./LandingState";
import { AnimatedNumber, Chips } from "./ui";
import { useT } from "@/shared/i18n";
import Flag from "./Flag";
import { Skeleton } from "@/shared/app/Loading";

/** Component SkRows: các dòng khung xương khi bảng đang chờ dữ liệu */
function SkRows({ rows, cols }: { rows: number; cols: number }) {
  return (
    <>
      {Array.from({ length: rows }, (_, i) => (
        <tr key={i}>
          {Array.from({ length: cols }, (_, j) => (
            <td key={j} className={j && j < cols - 2 ? "n" : undefined}>
              <Skeleton
                w={j === cols - 1 ? 56 : j ? 52 : 70}
                h={j === cols - 1 ? 18 : 14}
              />
            </td>
          ))}
        </tr>
      ))}
    </>
  );
}

// Component Spark: biểu đồ đường nhỏ 7 kỳ
function Spark({ h: raw }: { h: number[] }) {
  // Chưa đủ 7 lần thay đổi thì lặp lại giá trị đầu cho đủ, đường sẽ nằm ngang ở phần đầu
  const h =
    raw.length >= 7
      ? raw.slice(-7)
      : [...Array(7 - raw.length).fill(raw[0] ?? 0), ...raw];
  const mn = Math.min(...h),
    mx = Math.max(...h),
    d = mx - mn || 1;
  const pts = h
    .map(
      (v, i) =>
        `${i * 10},${(mx === mn ? 10 : 18 - ((v - mn) / d) * 16).toFixed(1)}`,
    )
    .join(" ");
  return (
    <svg className="sk2" viewBox="0 0 60 20" aria-hidden="true">
      <polyline
        fill="none"
        stroke={mx === mn ? "#8A9BB8" : h[6] >= h[0] ? "#12835B" : "#C0392B"}
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
        points={pts}
      />
    </svg>
  );
}

// Component Change: mũi tên tăng / giảm và mức thay đổi
function Change({
  d,
  pct,
  digits = 0,
}: {
  d: number;
  pct?: boolean;
  digits?: number;
}) {
  const { fmt } = useT();
  if (!d) return <span className="ch">–</span>;
  return (
    <span className={"ch " + (d > 0 ? "u" : "d")}>
      {d > 0 ? "▲ " : "▼ "}
      {fmt(Math.abs(d), pct ? 2 : digits)}
      {pct ? "%" : ""}
    </span>
  );
}

// Component Rates: mục lãi suất và tỷ giá
export default function Rates() {
  const { t, locale } = useT();
  const r = t.rates;
  const { board, status, retry } = useLanding();
  const [f1, setF1] = useState(0); // 0 tất cả, 1 ngắn hạn (dưới 6 tháng), 2 dài hạn (từ 6 tháng)
  const [f2, setF2] = useState(0); // 0 tất cả, 1 tăng, 2 giảm
  const ready = status === "ok" && board;
  const when = ready ? new Date(board.updated_at) : null;
  // Hàm dateOf: đổi ngày sang dạng dd/mm/yyyy
  const dateOf = (iso: string) =>
    new Date(iso + "T00:00:00").toLocaleDateString(locale, {
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
    });

  return (
    <section className="sec" id="rates">
      <div className="hd2">
        <div>
          <h2 className="rv2">{r.title}</h2>
          <p style={{ color: "var(--mu)", marginTop: 8 }}>
            {when
              ? r.updated(
                  when.toLocaleTimeString(locale, {
                    hour: "2-digit",
                    minute: "2-digit",
                  }),
                  when.toLocaleDateString(locale),
                )
              : "\u00a0"}
          </p>
          {/* AD-13: tỷ giá cập nhật nhiều lần trong ngày thì hiện "Tỷ giá cập nhật lúc hh:mm, lần n" */}
          {ready && board.fx_version && board.fx_updated_at ? (
            <p style={{ color: "var(--mu)", fontSize: 13, marginTop: 2 }}>
              {r.fxVer(
                new Date(board.fx_updated_at).toLocaleTimeString(locale, {
                  hour: "2-digit",
                  minute: "2-digit",
                }),
                board.fx_version,
              )}
            </p>
          ) : null}
        </div>
        <span className="live">
          <i></i>
          {r.live}
        </span>
      </div>
      {status === "error" ? (
        <div className="rt-err" role="alert">
          <p>{r.err}</p>
          <button className="btn" onClick={retry}>
            {r.retry}
          </button>
        </div>
      ) : (
        <div className="rt">
          <div className="tb">
            <div className="tbh">
              <h3>{r.depTitle}</h3>
              <Chips items={r.depFilters} value={f1} onChange={setF1} />
            </div>
            <table>
              <thead>
                <tr>
                  <th>{r.term}</th>
                  <th className="n">{r.rate}</th>
                  <th>{r.change}</th>
                  <th>{r.spark}</th>
                </tr>
              </thead>
              <tbody>
                {!ready && <SkRows rows={6} cols={4} />}
                {ready &&
                  board.deposits.map((d) => {
                    if (
                      (f1 === 1 && d.term_months >= 6) ||
                      (f1 === 2 && d.term_months < 6)
                    )
                      return null;
                    return (
                      <tr key={d.term_months}>
                        <td>{r.months(d.term_months)}</td>
                        <td className="n">
                          <AnimatedNumber
                            as="span"
                            value={d.rate}
                            digits={2}
                            unit="%"
                          />
                        </td>
                        <td>
                          <Change d={d.change} pct />
                        </td>
                        <td>
                          <Spark h={d.history} />
                        </td>
                      </tr>
                    );
                  })}
              </tbody>
            </table>
          </div>
          <div className="tb">
            <div className="tbh">
              <h3>{r.fxTitle}</h3>
              <Chips items={r.fxFilters} value={f2} onChange={setF2} />
            </div>
            <table>
              <thead>
                <tr>
                  <th>{r.currency}</th>
                  <th className="n">{r.buy}</th>
                  <th className="n">{r.sell}</th>
                  <th>{r.change}</th>
                  <th>{r.spark}</th>
                </tr>
              </thead>
              <tbody>
                {!ready && <SkRows rows={5} cols={5} />}
                {ready &&
                  board.fx.map((q) => {
                    if (
                      (f2 === 1 && q.change <= 0) ||
                      (f2 === 2 && q.change >= 0)
                    )
                      return null;
                    const dg = q.central < 1000 ? 2 : 0;
                    return (
                      <tr key={q.currency}>
                        <td>
                          <span className="fl2">
                            <Flag code={q.currency} />
                            <b>{q.currency}</b>
                          </span>
                        </td>
                        <td className="n">
                          <AnimatedNumber as="span" value={q.buy} digits={dg} />
                        </td>
                        <td className="n">
                          <AnimatedNumber
                            as="span"
                            value={q.sell}
                            digits={dg}
                          />
                        </td>
                        <td>
                          <Change d={q.change} digits={dg} />
                        </td>
                        <td>
                          <Spark h={q.history} />
                        </td>
                      </tr>
                    );
                  })}
              </tbody>
            </table>
            {ready && board.fx[0] && (
              <p className="rt-note">
                {r.fxDate(dateOf(board.fx[0].rate_date))}
              </p>
            )}
          </div>
        </div>
      )}
    </section>
  );
}
