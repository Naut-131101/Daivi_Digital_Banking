"use client";
// Mục "Hũ tiết kiệm": chọn hũ, xem vòng tiến độ và cột số dư 6 tháng qua + 3 tháng dự kiến.
// Nút +500.000 / +1 triệu / +2 triệu để thử góp thêm, "Đặt lại" để về số ban đầu. Đơn vị: triệu đồng.
import { useState } from "react";
import { POT_MONTHS, POTS, type Pot } from "./landing-data";
import { useT } from "@/shared/i18n";
import { onEnter } from "./ui";

const NOW = 5; // vị trí tháng hiện tại (T10/2026) trong POT_MONTHS
const BAR_H = 128;

// Hàm series: số dư của hũ qua các tháng (6 tháng qua + 3 tháng dự kiến)
function series(p: Pot) {
  const a = p.history.slice();
  a[NOW] = p.cur;
  for (let i = 1; i <= 3; i++) a.push(Math.min(p.goal, p.cur + p.monthly * i));
  return a;
}
/** Hàm eta: số tháng còn phải góp và tháng/năm dự kiến đạt (tính từ T10/2026) */
function eta(p: Pot) {
  if (p.cur >= p.goal) return null;
  const k = Math.ceil((p.goal - p.cur) / p.monthly - 1e-9);
  return {
    k,
    m: ((10 + k - 1) % 12) + 1,
    y: 2026 + Math.floor((10 + k - 1) / 12),
  };
}

// Component SavingsPots: mục hũ tiết kiệm
export default function SavingsPots() {
  const { t, locale } = useT();
  const s = t.pots;
  // Hàm f1: hiện số có tối đa 1 chữ số lẻ
  const f1 = (v: number) =>
    v.toLocaleString(locale, { maximumFractionDigits: 1 });
  // Hàm mName: tên tháng theo vị trí
  const mName = (i: number) => s.month(POT_MONTHS[i]);
  const [pots, setPots] = useState(POTS);
  const [pi, setPi] = useState(0);
  const [pm, setPm] = useState(NOW);
  const p = pots[pi],
    a = series(p),
    v = a[pm],
    proj = pm > NOW,
    e = eta(p);

  // Hàm choose: chọn hũ khác
  const choose = (i: number) => {
    setPi(i);
    setPm(NOW);
  };
  // Hàm add: góp thêm tiền thử vào hũ đang chọn (không vượt quá mục tiêu)
  const add = (x: number) => {
    setPots((ps) =>
      ps.map((q, i) =>
        i === pi
          ? { ...q, cur: Math.min(q.goal, Math.round((q.cur + x) * 10) / 10) }
          : q,
      ),
    );
    setPm(NOW);
  };
  // Hàm reset: về số ban đầu
  const reset = () => {
    setPots(POTS);
    setPm(NOW);
  };

  return (
    <section className="sec" id="savings">
      <div className="tk">
        <div>
          <h2
            className="rv2"
            style={{
              fontSize: "clamp(28px,3.4vw,46px)",
              lineHeight: 1.18,
              letterSpacing: "-.02em",
              maxWidth: "none",
            }}
          >
            {s.title}
          </h2>
          <p
            className="rv2"
            style={{ color: "var(--mu)", margin: "14px 0 24px" }}
          >
            {s.sub}
          </p>
          <div id="pots" role="listbox" aria-label={s.listAria}>
            {pots.map((q, i) => (
              <div
                key={i}
                className={"pot" + (i === pi ? " on" : "")}
                role="option"
                aria-selected={i === pi}
                tabIndex={0}
                onClick={() => choose(i)}
                onKeyDown={onEnter(() => choose(i))}
              >
                <div className="h">
                  <b>{s.names[i]}</b>
                  <span style={{ color: "var(--mu)" }}>{s.ends[i]}</span>
                </div>
                <div className="bar">
                  <i
                    style={{
                      width: Math.min(100, (q.cur / q.goal) * 100) + "%",
                    }}
                  ></i>
                </div>
                <div className="h">
                  <b>
                    {f1(q.cur)} / {f1(q.goal)} {s.unit}
                  </b>
                  <span style={{ color: "var(--mu)" }}>
                    {s.monthly(f1(q.monthly))}
                  </span>
                </div>
              </div>
            ))}
          </div>
          <a className="btn" href="#cta" style={{ marginTop: 10 }}>
            {s.create}
          </a>
        </div>
        <div className="dcs">
          <div className="dc">
            <svg
              className="dn2"
              viewBox="0 0 190 190"
              role="img"
              aria-label={s.ringAria}
            >
              <circle cx="95" cy="95" r="70" stroke="var(--pl)" />
              <circle
                id="pring"
                cx="95"
                cy="95"
                r="70"
                stroke="var(--pr)"
                strokeDasharray={`${Math.min(1, v / p.goal) * 439.8} 440`}
                transform="rotate(-90 95 95)"
              />
              <text
                x="95"
                y="97"
                textAnchor="middle"
                fontSize="30"
                fontWeight="700"
                fill="var(--tx)"
              >
                {Math.round((v / p.goal) * 100)}%
              </text>
              <text
                x="95"
                y="118"
                textAnchor="middle"
                fontSize="11"
                fill="var(--mu)"
              >
                {proj ? s.projected(mName(pm)) : pm === NOW ? s.now : mName(pm)}
              </text>
            </svg>
            <div className="lg2">
              <b>{s.names[pi]}</b>
              <div>
                <span>
                  <i style={{ background: "var(--pr)" }}></i>
                  {proj ? s.willSave : s.saved}
                </span>
                <b>
                  {f1(v)} {s.unitShort}
                </b>
              </div>
              <div>
                <span>
                  <i style={{ background: "var(--bd)" }}></i>
                  {s.missing}
                </span>
                <b>
                  {f1(Math.max(0, p.goal - v))} {s.unitShort}
                </b>
              </div>
              <div>
                <span>{s.perMonth}</span>
                <b>
                  {f1(p.monthly)} {s.unitShort}
                </b>
              </div>
              <div>
                <span>{s.eta}</span>
                <b>{e ? s.etaVal(e.m, e.y, e.k) : s.reached}</b>
              </div>
            </div>
          </div>
          <div className="dc" style={{ display: "block" }}>
            <div className="dch">
              <b>{s.chart}</b>
              <span className="qa3">
                <button type="button" onClick={() => add(0.5)}>
                  {s.add05}
                </button>
                <button type="button" onClick={() => add(1)}>
                  {s.add1}
                </button>
                <button type="button" onClick={() => add(2)}>
                  {s.add2}
                </button>
                <button type="button" className="rs" onClick={reset}>
                  {s.reset}
                </button>
              </span>
            </div>
            <div className="mbar" id="mbar">
              {a.map((x, i) => (
                <div
                  key={i}
                  tabIndex={0}
                  className={(i === pm ? "on" : "") + (i > NOW ? " pj" : "")}
                  onClick={() => setPm(i)}
                  onKeyDown={onEnter(() => setPm(i))}
                >
                  <b>{f1(x)}</b>
                  <i
                    style={{ height: Math.max(6, (x / p.goal) * BAR_H) + "px" }}
                  ></i>
                  <span>{mName(i)}</span>
                </div>
              ))}
            </div>
            <p className="pcap">
              {proj
                ? s.capProj(mName(pm), f1(v), f1(p.monthly))
                : s.capNow(mName(pm), f1(v))}
            </p>
          </div>
        </div>
      </div>
    </section>
  );
}
