"use client";
// Mục "Máy tính lãi": hai chế độ Tiết kiệm và Vay tiêu dùng.
// Tiết kiệm: lãi = gốc × lãi suất/100 × số tháng/12 (lãi đơn, trả cuối kỳ)
// Vay: trả góp đều hằng tháng (dư nợ giảm dần) = gốc × q / (1 − (1+q)^−n), q = lãi suất/1200
import { useState } from "react";
import { AnimatedNumber, Chips } from "./ui";
import { useT } from "@/shared/i18n";

// Kiểu Mode: sv = tiết kiệm, ln = vay
type Mode = "sv" | "ln";
// Kiểu Range: giới hạn của thanh kéo [nhỏ nhất, lớn nhất, bước nhảy, giá trị ban đầu]
type Range = [min: number, max: number, step: number, init: number];
const CONFIG: Record<Mode, { a: Range; t: Range; r: Range; quick: number[] }> =
  {
    sv: {
      a: [10e6, 2e9, 1e6, 100e6],
      t: [1, 36, 1, 12],
      r: [2, 9, 0.1, 5.2],
      quick: [50e6, 100e6, 200e6, 500e6],
    },
    ln: {
      a: [50e6, 5e9, 10e6, 500e6],
      t: [12, 240, 12, 120],
      r: [6, 14, 0.1, 9.5],
      quick: [100e6, 300e6, 500e6, 1e9],
    },
  };
const KEYS = ["a", "t", "r"] as const;
// Kiểu Key: tên các ô nhập (số tiền, lãi suất, số tháng)
type Key = (typeof KEYS)[number];
const INPUT_MODE: Record<Key, "numeric" | "decimal"> = {
  a: "numeric",
  t: "numeric",
  r: "decimal",
};

// Component Calculator: mục máy tính lãi
export default function Calculator() {
  const { t: tr, fmt, parse } = useT();
  const c = tr.calc;
  const LABEL: Record<Key, [string, string]> = {
    a: [c.amount, tr.cur],
    t: [c.term, c.months],
    r: [c.rate, c.perYear],
  };
  // Hàm short: viết gọn số tiền (tỷ, triệu)
  const short = (v: number) =>
    v >= 1e9 ? `${fmt(v / 1e9)} ${c.billion}` : `${fmt(v / 1e6)} ${c.million}`;
  // Hàm show: hiện giá trị của một ô (lãi suất có 1 số lẻ)
  const show = (k: Key, v: number) => (k === "r" ? fmt(v, 1) : fmt(v));
  const [mode, setMode] = useState<Mode>("sv");
  const [val, setVal] = useState({
    a: CONFIG.sv.a[3],
    t: CONFIG.sv.t[3],
    r: CONFIG.sv.r[3],
  });
  const [quick, setQuick] = useState(-1);
  const [editing, setEditing] = useState<{ k: Key; text: string } | null>(null);
  const cfg = CONFIG[mode];

  // Hàm changeMode: đổi giữa tiết kiệm và vay
  const changeMode = (m: Mode) => {
    setMode(m);
    setVal({ a: CONFIG[m].a[3], t: CONFIG[m].t[3], r: CONFIG[m].r[3] });
    setQuick(-1);
  };
  // Hàm clamp: giữ giá trị trong khoảng cho phép
  const clamp = (k: Key, v: number) => {
    const [min, max, step] = cfg[k];
    return Math.min(max, Math.max(min, Math.round(v / step) * step));
  };

  const { a, t, r } = val;
  let x: number, y: number;
  if (mode === "sv") {
    x = (((a * r) / 100) * t) / 12;
    y = a + x;
  } else {
    const q = r / 1200;
    x = (a * q) / (1 - Math.pow(1 + q, -t));
    y = x * t - a;
  }
  const interest = mode === "sv" ? x : y;
  const pg = Math.round((a / (a + interest)) * 100);

  return (
    <section className="sec" id="calculator">
      <h2 className="rv2">{c.title}</h2>
      <div className="qt" style={{ marginTop: 24 }}>
        <button
          className={mode === "sv" ? "on" : undefined}
          onClick={() => changeMode("sv")}
        >
          {c.saving}
        </button>
        <button
          className={mode === "ln" ? "on" : undefined}
          onClick={() => changeMode("ln")}
        >
          {c.loan}
        </button>
      </div>
      <div className="cl">
        <div className="cp">
          <Chips
            className="chp sm qa2"
            items={cfg.quick.map(short)}
            value={quick}
            onChange={(i) => {
              setQuick(i);
              setVal((v) => ({ ...v, a: cfg.quick[i] }));
            }}
          />
          {KEYS.map((k) => {
            const [min, max, step] = cfg[k];
            const [label, unit] = LABEL[k];
            return (
              <div className="rg" key={k}>
                <div className="h">
                  <span>{label}</span>
                  <span className="ni">
                    <input
                      inputMode={INPUT_MODE[k]}
                      aria-label={label}
                      value={editing?.k === k ? editing.text : show(k, val[k])}
                      onFocus={() => setEditing({ k, text: show(k, val[k]) })}
                      onChange={(e) => {
                        setEditing({ k, text: e.target.value });
                        setVal((v) => ({
                          ...v,
                          [k]: clamp(k, parse(e.target.value)),
                        }));
                      }}
                      onBlur={() => setEditing(null)}
                    />
                    <em>{unit}</em>
                  </span>
                </div>
                <input
                  type="range"
                  aria-label={label}
                  min={min}
                  max={max}
                  step={step}
                  value={val[k]}
                  style={
                    {
                      "--p": ((val[k] - min) / (max - min)) * 100 + "%",
                    } as React.CSSProperties
                  }
                  onChange={(e) =>
                    setVal((v) => ({ ...v, [k]: +e.target.value }))
                  }
                />
              </div>
            );
          })}
          <p style={{ color: "var(--mu)", fontSize: 13, margin: 0 }}>
            {c.note}
          </p>
        </div>
        <div className="cr">
          <small>{mode === "sv" ? c.svA : c.lnA}</small>
          <AnimatedNumber value={x} unit={" " + tr.cur} />
          <hr />
          <small>{mode === "sv" ? c.svB : c.lnB}</small>
          <AnimatedNumber
            value={y}
            unit={" " + tr.cur}
            style={{ fontSize: "clamp(22px,2.6vw,34px)" }}
          />
          <div className="stk">
            <i style={{ background: "#9ED0FF", width: pg + "%" }}></i>
            <i style={{ background: "#F2A93B", width: 100 - pg + "%" }}></i>
          </div>
          <div className="lgd">
            <span>
              <i style={{ background: "#9ED0FF" }}></i>
              <em style={{ fontStyle: "normal" }}>
                {c.principal} {pg}%
              </em>
            </span>
            <span>
              <i style={{ background: "#F2A93B" }}></i>
              <em style={{ fontStyle: "normal" }}>
                {c.interest} {100 - pg}%
              </em>
            </span>
          </div>
          <a
            className="btn w"
            href="/open-account"
            style={{ marginTop: 18, alignSelf: "flex-start" }}
          >
            {c.open}
          </a>
        </div>
      </div>
    </section>
  );
}
