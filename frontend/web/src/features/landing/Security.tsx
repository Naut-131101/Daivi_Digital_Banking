"use client";
// Mục "Bảo mật": thẻ Smart OTP chạy thử (đổi mã mỗi 30 giây), 4 con số nổi bật, các tab chuẩn bảo mật.
// Thẻ OTP tách thành component riêng để mỗi giây chỉ nó vẽ lại, không đụng tới các con số GSAP đang đếm.
import { useEffect, useState } from "react";
import Icon from "@/shared/ui/Icon";
import { BADGE_ICONS } from "./landing-data";
import { useT } from "@/shared/i18n";

// Component OtpCard: thẻ Smart OTP chạy thử
function OtpCard() {
  const { t } = useT();
  const s = t.security;
  const [code, setCode] = useState("······");
  const [rem, setRem] = useState(30);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    let win = -1;
    // Hàm tick: đổi mã khi hết 30 giây và cập nhật thời gian còn lại
    const tick = () => {
      const s = Math.floor(Date.now() / 1000),
        w = Math.floor(s / 30);
      if (w !== win) {
        win = w;
        setCode(String(Math.floor(100000 + Math.random() * 900000)));
      }
      setRem(30 - (s % 30));
    };
    tick();
    const id = setInterval(tick, 1000);
    return () => clearInterval(id);
  }, []);

  // Hàm copy: sao chép mã OTP
  const copy = () => {
    navigator.clipboard?.writeText(code).catch(() => {});
    setCopied(true);
    setTimeout(() => setCopied(false), 1600);
  };

  return (
    <div className="otpc">
      <div className="oh">
        <span className="ic">
          <Icon n="lock" s={22} />
        </span>
        <div>
          <b>{s.otp}</b>
          <small>{s.otpSub}</small>
        </div>
        <span className="tmr">
          <b>{rem}</b>
          <small>{s.sec}</small>
        </span>
      </div>
      {/* key = code để các ô số chạy lại hiệu ứng mỗi khi đổi mã */}
      <div className="od" aria-live="off" key={code}>
        {code.split("").map((c, i) => (
          <span key={i} style={{ display: "contents" }}>
            <i className="fl" style={{ animationDelay: i * 40 + "ms" }}>
              {c}
            </i>
            {i === 2 && <em></em>}
          </span>
        ))}
      </div>
      <div className="ob">
        <i style={{ width: (rem / 30) * 100 + "%" }}></i>
      </div>
      <div className="of">
        <small>{s.otpNote}</small>
        <button className="cpb" type="button" onClick={copy}>
          {copied ? s.copied : s.copy}
        </button>
      </div>
    </div>
  );
}

// Component Security: mục bảo mật
export default function Security() {
  const { t } = useT();
  const s = t.security;
  const [tab, setTab] = useState(0);
  return (
    <section className="sec sv" id="security">
      <h2 className="rv2">{s.title}</h2>
      <p
        className="rv2"
        style={{ color: "var(--mu)", margin: "12px 0 0", maxWidth: "42em" }}
      >
        {s.sub}
      </p>
      <div className="sg2">
        <OtpCard />
        <div className="cn">
          {s.stats.map((x, i) => (
            <div key={i} className="c rv2">
              <div className="num">
                {x.pre}
                <span data-n={x.n}>{x.n}</span>
                {x.post}
              </div>
              <p>{x.d}</p>
            </div>
          ))}
        </div>
      </div>
      <div className="bgs" role="tablist" aria-label={s.tabsAria}>
        {s.badges.map(([name], i) => (
          <button
            key={i}
            className={"bgb" + (i === tab ? " on" : "")}
            role="tab"
            aria-selected={i === tab}
            onClick={() => setTab(i)}
          >
            <span className="ic">
              <Icon n={BADGE_ICONS[i]} s={20} />
            </span>
            {name}
          </button>
        ))}
        <div className="bgp" role="tabpanel">
          {s.badges[tab][1]}
        </div>
      </div>
    </section>
  );
}
