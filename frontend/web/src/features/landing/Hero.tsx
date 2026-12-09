"use client";
// Phần đầu trang: tiêu đề lớn và điện thoại xác thực khuôn mặt
import Icon from "@/shared/ui/Icon";
import { useT } from "@/shared/i18n";

// Component Hero: phần đầu trang
export default function Hero() {
  const { t, fmt } = useT();
  const h = t.hero;
  return (
    <header className="hero">
      <span className="orb o1"></span>
      <span className="orb o2"></span>
      <div>
        <h1 className="rv">{h.title}</h1>
        <p className="rv">{h.sub}</p>
        <div className="bt rv">
          <a className="btn w" href="/open-account">
            {h.open}
          </a>
          <a className="btn g" href="#features">
            {h.explore}
          </a>
        </div>
      </div>
      <div className="pw">
        <div className="phone">
          <div className="scr">
            <small>{h.confirm}</small>
            <b>
              {fmt(15000000)} {t.curShort}
            </b>
            <small>{h.to}</small>
            <div className="fid" role="img" aria-label="Face ID">
              <i className="b tl"></i>
              <i className="b tr"></i>
              <i className="b bl"></i>
              <i className="b br"></i>
              <div className="ring"></div>
              <div className="face">
                <Icon n="face" s={56} />
              </div>
              <div className="ok">
                <Icon n="check" s={56} />
              </div>
              <span className="scan"></span>
            </div>
            <small className="stt">
              <span className="s1">{h.look}</span>
              <span className="s2">{h.done}</span>
            </small>
            <a className="btn" href="#cta">
              {h.faceBtn}
            </a>
          </div>
        </div>
      </div>
      <a className="scue" href="#features" aria-label={h.scroll}>
        <i></i>
        <span>{h.scroll}</span>
      </a>
    </header>
  );
}
