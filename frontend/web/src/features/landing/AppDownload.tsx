"use client";
// Mục tải ứng dụng: mã QR, nút App Store / Google Play và 3 điện thoại (Thẻ, Trang chủ, Tiết kiệm)
import Icon, { type IconName } from "@/shared/ui/Icon";
import QrCode from "./QrCode";
import StoreButtons from "./StoreButtons";
import { StatusBar } from "./PhoneChrome";

const CARD_ICONS: IconName[] = ["lock", "chart", "shield", "bill"];
const ACT_ICONS: IconName[] = ["send", "qr", "plus", "bill"];
const TAB_ICONS: IconName[] = ["home", "card", "qr", "save", "user"];
import { useT } from "@/shared/i18n";

// Component AppDownload: mục tải ứng dụng
export default function AppDownload() {
  const { t, fmt } = useT();
  const a = t.app;
  return (
    <section className="ap" id="app-download">
      <div>
        <h2>{a.title}</h2>
        <p>{a.sub}</p>
        <div
          style={{
            display: "flex",
            gap: "20px",
            alignItems: "center",
            flexWrap: "wrap",
          }}
        >
          <div className="qr" id="qrb">
            <QrCode label={a.qrAria} />
          </div>
          <StoreButtons />
        </div>
      </div>
      <div className="ph3">
        {/* Điện thoại trái: Thẻ */}
        <div className="mp3">
          <div className="mph">
            <StatusBar />
            <b className="mt">{a.myCards}</b>
            <div className="mcd">
              <img src="/images/card-logo-white.png" alt="" />
              <span>•••• 4821</span>
              <em>VISA</em>
            </div>
            <div className="mac">
              {a.cardActs.map((c, i) => (
                <span key={c}>
                  <i>
                    <Icon n={CARD_ICONS[i]} s={14} />
                  </i>
                  {c}
                </span>
              ))}
            </div>
            <div className="msp">
              <small>{a.spent}</small>
              <b>
                {fmt(8240000)} {t.curShort}
              </b>
              <div className="mbar2">
                <i style={{ width: "41%" }}></i>
              </div>
              <small>
                {a.limit} {fmt(20000000)} {t.curShort}
              </small>
            </div>
            <small className="mrt">{a.cardTx}</small>
            <div className="mtx">
              <div>
                <i className="out">
                  <Icon n="coins" s={12} />
                </i>
                <span>
                  <b>{a.cardTxs[0]}</b>
                  <small>{a.today}</small>
                </span>
                <em className="neg">−{fmt(65000)}</em>
              </div>
              <div>
                <i className="out">
                  <Icon n="card" s={12} />
                </i>
                <span>
                  <b>{a.cardTxs[1]}</b>
                  <small>{a.yesterday}</small>
                </span>
                <em className="neg">−{fmt(420000)}</em>
              </div>
            </div>
          </div>
        </div>
        {/* Điện thoại phải: Tiết kiệm */}
        <div className="mp3">
          <div className="mph">
            <StatusBar />
            <b className="mt">{a.m2}</b>
            <div className="mring">
              <svg viewBox="0 0 80 80">
                <circle cx="40" cy="40" r="32" />
                <circle
                  cx="40"
                  cy="40"
                  r="32"
                  className="on"
                  strokeDasharray="124.7 201"
                  transform="rotate(-90 40 40)"
                />
              </svg>
              <span>
                <b>62%</b>
                <small>{a.pot}</small>
              </span>
            </div>
            <small className="mcen">
              {fmt(18.6, 1)} {a.of} 30 {t.pots.unit}
            </small>
            {a.pots.map((n, i) => (
              <div className="mpot" key={n}>
                <span>{n}</span>
                <div className="mbar2">
                  <i style={{ width: i ? "24%" : "85%" }}></i>
                </div>
              </div>
            ))}
            <span className="mbtn">
              <Icon n="plus" s={13} />
              {a.addMoney}
            </span>
          </div>
        </div>
        {/* Điện thoại giữa: Trang chủ */}
        <div className="mp3">
          <div className="mph">
            <StatusBar />
            <div className="mhi">
              <span className="pav">NA</span>
              <div>
                <small>{a.hello}</small>
                <b>{a.user}</b>
              </div>
              <i>
                <Icon n="bell" s={15} />
              </i>
            </div>
            <div className="mbal">
              <small>{a.m3}</small>
              <b>
                {fmt(128450000)} {t.curShort}
              </b>
              <span>9001 4821 07</span>
            </div>
            <div className="mqa">
              {a.actions.map((c, i) => (
                <span key={c}>
                  <i>
                    <Icon n={ACT_ICONS[i]} s={15} />
                  </i>
                  {c}
                </span>
              ))}
            </div>
            <small className="mrt">{a.recent}</small>
            <div className="mtx">
              <div>
                <i className="out">
                  <Icon n="send" s={12} />
                </i>
                <span>
                  <b>{a.tx[0]}</b>
                  <small>{a.today}</small>
                </span>
                <em className="neg">−{fmt(15000000)}</em>
              </div>
              <div>
                <i className="in">
                  <Icon n="coins" s={12} />
                </i>
                <span>
                  <b>{a.tx[1]}</b>
                  <small>{a.yesterday}</small>
                </span>
                <em className="pos">+{fmt(32000000)}</em>
              </div>
              <div>
                <i className="out">
                  <Icon n="bill" s={12} />
                </i>
                <span>
                  <b>{a.tx[2]}</b>
                  <small>{a.yesterday}</small>
                </span>
                <em className="neg">−{fmt(845000)}</em>
              </div>
            </div>
            <div className="mtab">
              {TAB_ICONS.map((ic, i) => (
                <i key={ic} className={i === 0 ? "on" : undefined}>
                  <Icon n={ic} s={15} />
                </i>
              ))}
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
