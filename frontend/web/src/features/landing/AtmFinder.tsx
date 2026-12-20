"use client";
// Mục "Tìm ATM và chi nhánh": chọn tỉnh, quận, lọc loại điểm; danh sách và bản đồ đồng bộ với nhau.
// Bản đồ thật (Leaflet + nền OpenStreetMap), còn các điểm ATM / chi nhánh là điểm giả lập: tên đường thật, số nhà và vị trí ghim do em đặt.
// Sau này sẽ lấy danh sách điểm từ API backend.
import { useEffect, useMemo, useRef, useState } from "react";
import type { Map as LMap, LayerGroup } from "leaflet";
import "leaflet/dist/leaflet.css";
import Icon from "@/shared/ui/Icon";
import { DISTRICT_CENTER, PROVINCES, STREETS } from "./landing-data";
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
  lat: number;
  lng: number;
};

// Độ lệch của 4 điểm so với tâm quận (độ), để các ghim không chồng lên nhau
const OFFSETS: [number, number][] = [
  [0, 0],
  [0.0042, 0.0051],
  [-0.0036, 0.0062],
  [0.0049, -0.0047],
];

// Hàm atmPoints: tạo danh sách điểm ATM / chi nhánh của một quận
export function atmPoints(
  province: string,
  district: string,
  a: Dict["atm"],
): AtmPoint[] {
  const streets = STREETS[district] ?? [];
  const [clat, clng] = DISTRICT_CENTER[district] ?? [21.028, 105.854];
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
    // vị trí ghim: cố định theo quận để lần nào mở cũng giống nhau
    lat: clat + OFFSETS[i][0],
    lng: clng + OFFSETS[i][1],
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
  const mapEl = useRef<HTMLDivElement>(null);
  const map = useRef<LMap | null>(null);
  const pins = useRef<LayerGroup | null>(null);
  const [ready, setReady] = useState(false);

  // Tạo bản đồ một lần (Leaflet chỉ chạy trên trình duyệt nên nạp động)
  useEffect(() => {
    let off = false;
    import("leaflet").then((L) => {
      if (off || !mapEl.current || map.current) return;
      const m = L.map(mapEl.current, {
        zoomControl: true,
        scrollWheelZoom: false,
        attributionControl: true,
      });
      m.attributionControl.setPrefix(false);
      // Có khóa CARTO (biến NEXT_PUBLIC_CARTO_KEY) thì dùng nền Voyager của CARTO, chưa có thì dùng nền OpenStreetMap (không cần khóa)
      const key = process.env.NEXT_PUBLIC_CARTO_KEY;
      L.tileLayer(
        key
          ? `https://basemaps.cartocdn.com/rastertiles/voyager/{z}/{x}/{y}{r}.png?key=${key}`
          : "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
        {
          maxZoom: 19,
          attribution: key
            ? "© OpenStreetMap contributors, © CARTO"
            : "© OpenStreetMap contributors",
        },
      ).addTo(m);
      pins.current = L.layerGroup().addTo(m);
      map.current = m;
      setReady(true);
    });
    return () => {
      off = true;
      map.current?.remove();
      map.current = null;
    };
  }, []);

  // Vẽ lại ghim khi đổi quận, bộ lọc hoặc điểm đang chọn
  useEffect(() => {
    if (!ready || !map.current || !pins.current) return;
    import("leaflet").then((L) => {
      const g = pins.current!;
      g.clearLayers();
      list.forEach((l, i) => {
        const icon = L.divIcon({
          className: "pnw",
          html: `<div class="pn${i === pick ? " on" : ""}${blink ? " blink" : ""}"><i></i></div>`,
          iconSize: [34, 34],
          iconAnchor: [17, 34],
        });
        L.marker([l.lat, l.lng], {
          icon,
          title: l.name,
          zIndexOffset: i === pick ? 1000 : 0,
        })
          .on("click", () => setPick(i))
          .addTo(g);
      });
    });
  }, [ready, list, pick, blink]);

  // Đổi quận / bộ lọc thì canh cho thấy hết các điểm; chọn điểm thì dời bản đồ tới điểm đó
  useEffect(() => {
    if (!ready || !map.current || !list.length) return;
    map.current.fitBounds(
      list.map((l) => [l.lat, l.lng] as [number, number]),
      { maxZoom: 16, paddingTopLeft: [50, 50], paddingBottomRight: [50, 130] },
    );
  }, [ready, list]);
  useEffect(() => {
    if (!ready || !map.current || !cur) return;
    // chỉ dời khi điểm đang chọn nằm sát mép hoặc ngoài khung nhìn
    if (!map.current.getBounds().pad(-0.2).contains([cur.lat, cur.lng]))
      map.current.panTo([cur.lat, cur.lng], { animate: true });
  }, [ready, cur]);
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
                  <small>{l.hours} · 1900 6868</small>
                  <a
                    className="btn o"
                    target="_blank"
                    rel="noopener"
                    href={
                      "https://www.google.com/maps/search/?api=1&query=" +
                      l.lat +
                      "," +
                      l.lng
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
          <div className="lmap" ref={mapEl} aria-label={a.map} />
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
