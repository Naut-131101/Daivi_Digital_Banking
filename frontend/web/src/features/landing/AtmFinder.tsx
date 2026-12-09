"use client";
// Mục "Tìm ATM và chi nhánh": chọn tỉnh, quận, lọc loại điểm; danh sách và bản đồ đồng bộ với nhau.
// Dữ liệu các điểm được em tạo từ tên quận + tên đường thật. Sau này sẽ lấy từ API backend.
import { useEffect, useMemo, useState } from "react";
import Icon from "@/shared/ui/Icon";
import { PROVINCES, STREETS } from "./landing-data";
import { useLanding } from "./LandingState";
import { useT } from "@/shared/i18n";
import type { Dict } from "@/shared/i18n/vi";
import { Chips, onEnter } from "./ui";

// Kiểu AtmPoint: một điểm ATM hoặc chi nhánh
export type AtmPoint = {
  branch: boolean;
  type: string;
  name: string;
  addr: string;
  hours: string;
  x: number;
  y: number;
};

// Hàm atmPoints: tạo danh sách điểm ATM / chi nhánh của một quận
export function atmPoints(
  province: string,
  district: string,
  a: Dict["atm"],
): AtmPoint[] {
  const streets = STREETS[district] ?? [];
  return [0, 1, 2, 3].map((i) => ({
    branch: i === 0,
    type: i === 0 ? a.branch : a.atm,
    name: i === 0 ? a.branchName(district) : a.atmName(district, i),
    addr: a.addr(
      12 + i * 17,
      streets[i % streets.length] ?? "",
      district,
      province,
    ),
    hours: i === 1 ? a.open24 : a.hours,
    // vị trí ghim trên bản đồ: cố định theo tên để lần nào mở cũng giống nhau
    x: 16 + ((province.length * 7 + i * 31) % 66),
    y: 22 + ((district.length * 13 + i * 29) % 56),
  }));
}

// Component AtmFinder: mục tìm ATM và chi nhánh
export default function AtmFinder() {
  const { t } = useT();
  const a = t.atm;
  const { province, setProvince } = useLanding();
  const [district, setDistrict] = useState(PROVINCES[province][0]);
  const [filter, setFilter] = useState(0);
  const [pick, setPick] = useState(0);
  const [blink, setBlink] = useState(false);

  // Đổi tỉnh (kể cả từ thanh tra cứu nhanh) thì về quận đầu tiên
  useEffect(() => {
    setDistrict(PROVINCES[province][0]);
    setPick(0);
  }, [province]);
  // Ghim nhấp nháy 2 giây sau mỗi lần đổi bộ lọc
  useEffect(() => {
    if (!blink) return;
    const t = setTimeout(() => setBlink(false), 2000);
    return () => clearTimeout(t);
  }, [blink]);

  const list = useMemo(
    () =>
      atmPoints(province, district, a).filter(
        (l) => filter === 0 || (filter === 1 ? !l.branch : l.branch),
      ),
    [province, district, filter, a],
  );
  const cur = list[pick] ?? list[0];
  // Hàm changed: đổi bộ lọc thì chọn lại điểm đầu tiên và cho ghim nhấp nháy
  const changed = () => {
    setPick(0);
    setBlink(true);
  };

  return (
    <section className="sec" id="atm">
      <h2 className="rv2">{a.title}</h2>
      <div className="am">
        <div>
          <div style={{ display: "flex", gap: 12, flexWrap: "wrap" }}>
            <select
              className="sel"
              aria-label={a.province}
              value={province}
              onChange={(e) => {
                setProvince(e.target.value);
                setBlink(true);
              }}
            >
              {Object.keys(PROVINCES).map((p) => (
                <option key={p}>{p}</option>
              ))}
            </select>
            <select
              className="sel"
              aria-label={a.district}
              value={district}
              onChange={(e) => {
                setDistrict(e.target.value);
                changed();
              }}
            >
              {PROVINCES[province].map((d) => (
                <option key={d}>{d}</option>
              ))}
            </select>
          </div>
          <Chips
            items={a.filters}
            value={filter}
            onChange={(i) => {
              setFilter(i);
              changed();
            }}
            style={{ marginTop: 14 }}
          />
          <div className="lc" style={{ marginTop: 16 }}>
            {list.map((l, i) => (
              <div
                key={i}
                className={"li" + (i === pick ? " on" : "")}
                tabIndex={0}
                onClick={() => setPick(i)}
                onKeyDown={onEnter(() => setPick(i))}
              >
                <span className="ic">
                  <Icon n="pin" s={20} />
                </span>
                <div>
                  <b>{l.name}</b>
                  <small>
                    {l.type} · {l.addr}
                  </small>
                  <small>{l.hours} · 1900 xxxx</small>
                  <a
                    className="btn o"
                    target="_blank"
                    rel="noopener"
                    href={
                      "https://www.google.com/maps/search/?api=1&query=" +
                      encodeURIComponent(l.addr)
                    }
                  >
                    {a.directions}
                  </a>
                </div>
              </div>
            ))}
          </div>
        </div>
        <div className="mp">
          <svg
            className="rd"
            viewBox="0 0 400 300"
            preserveAspectRatio="none"
            aria-hidden="true"
          >
            <rect
              x="20"
              y="30"
              width="90"
              height="60"
              rx="6"
              fill="#cfe8d5"
              opacity=".7"
            />
            <rect
              x="250"
              y="190"
              width="110"
              height="70"
              rx="6"
              fill="#cfe8d5"
              opacity=".7"
            />
            <path
              d="M0 220C80 200 140 250 220 230S340 150 400 170"
              fill="none"
              stroke="#bfe0f5"
              strokeWidth="22"
              opacity=".8"
            />
            <g fill="none" stroke="var(--card)" strokeLinecap="round">
              <path d="M0 120H400" strokeWidth="9" />
              <path d="M130 0V300" strokeWidth="9" />
              <path d="M0 40L400 260" strokeWidth="7" />
              <path d="M290 0V300" strokeWidth="6" />
              <path d="M0 190H260" strokeWidth="5" />
              <path d="M200 0L260 300" strokeWidth="5" />
            </g>
          </svg>
          {list.map((l, i) => (
            <div
              key={i}
              className={
                "pn" + (i === pick ? " on" : "") + (blink ? " blink" : "")
              }
              style={{ left: l.x + "%", top: l.y + "%" }}
              onClick={() => setPick(i)}
            >
              <i></i>
            </div>
          ))}
          <div className="tp">
            {cur && (
              <>
                <b>{cur.name}</b>
                <br />
                {cur.type} · {cur.addr}
                <br />
                {cur.hours}
              </>
            )}
          </div>
        </div>
      </div>
    </section>
  );
}
