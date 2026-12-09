"use client";
// Mục tải ứng dụng: mã QR, nút App Store / Google Play và 3 điện thoại (Thẻ, Trang chủ, Tiết kiệm)
import Icon, { type IconName } from "@/shared/ui/Icon";
import QrCode from "./QrCode";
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
          <div className="sbs">
            <a className="sb" href="#top" aria-label={a.iosAria}>
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <path
                  fill="#fff"
                  d="M12.152 6.896c-.948 0-2.415-1.078-3.96-1.04-2.04.027-3.91 1.183-4.961 3.014-2.117 3.675-.546 9.103 1.519 12.09 1.013 1.454 2.208 3.09 3.792 3.039 1.52-.065 2.09-.987 3.935-.987 1.831 0 2.35.987 3.96.948 1.637-.026 2.676-1.48 3.676-2.948 1.156-1.688 1.636-3.325 1.662-3.415-.039-.013-3.182-1.221-3.22-4.857-.026-3.04 2.48-4.494 2.597-4.559-1.429-2.09-3.623-2.324-4.39-2.376-2-.156-3.675 1.09-4.61 1.09zM15.53 3.83c.843-1.012 1.4-2.427 1.245-3.83-1.207.052-2.662.805-3.532 1.818-.78.896-1.454 2.338-1.273 3.714 1.338.104 2.715-.688 3.559-1.701"
                />
              </svg>
              <span>
                <small>{a.iosSmall}</small>
                <b>App Store</b>
              </span>
            </a>
            <a className="sb" href="#top" aria-label={a.androidAria}>
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <path
                  fill="#FFD500"
                  d="M22.018 13.298l-3.919 2.218-3.515-3.493 3.543-3.521 3.891 2.202a1.49 1.49 0 0 1 0 2.594z"
                />
                <path
                  fill="#00B0FF"
                  d="M1.337.924a1.486 1.486 0 0 0-.112.568v21.017c0 .217.045.419.124.6l11.155-11.087L1.337.924z"
                />
                <path
                  fill="#00E676"
                  d="M13.544 10.989l3.258-3.238L3.45.195a1.466 1.466 0 0 0-.946-.179l11.04 10.973z"
                />
                <path
                  fill="#FF3D57"
                  d="M13.544 13.056l-11 10.933c.298.036.612-.016.906-.183l13.324-7.54-3.23-3.21z"
                />
              </svg>
              <span>
                <small>{a.androidSmall}</small>
                <b>Google Play</b>
              </span>
            </a>
          </div>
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
