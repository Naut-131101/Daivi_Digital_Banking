"use client";
// Mục "Chuyển tiền": bên trái là 5 bước, bên phải điện thoại đổi màn theo cuộn trang (GSAP).
// Thứ tự đã chốt: nhập thông tin → OTP → khuôn mặt (khi vượt ngưỡng) → PIN thẻ → hoàn tất.
// Mỗi màn (.sx) ứng với một bước (li) cùng vị trí; useLandingAnimations tô sáng bước theo màn đang hiện.
import Icon from "@/shared/ui/Icon";
import { useT } from "@/shared/i18n";
import { AppHeader, StatusBar } from "./PhoneChrome";

const STEPS = 4; // số bước cần thao tác trước khi ra biên lai

// Component TransferSteps: mục chuyển tiền
export default function TransferSteps() {
  const { t, fmt } = useT();
  const x = t.transfer;
  // Hàm money: hiện số tiền kèm đơn vị
  const money = (n: number) => `${fmt(n)} ${t.curShort}`;
  // Hàm keypad: vẽ bàn phím số (hot là phím đang được bấm)
  const keypad = (hot?: string) => (
    <div className="pkp">
      {["1", "2", "3", "4", "5", "6", "7", "8", "9", "", "0", "⌫"].map(
        (k, i) => (
          <span
            key={i}
            className={(k === "" ? "e" : "") + (k === hot ? " hot" : "")}
          >
            {k === "⌫" ? <Icon n="back" s={18} /> : k}
          </span>
        ),
      )}
    </div>
  );

  return (
    <section className="tf" id="transfer">
      <div className="in">
        <div>
          <h2 className="rv2">{x.title}</h2>
          <ol className="ts">
            {x.steps.map((s, i) => (
              <li key={i} className={i === 0 ? "on" : undefined}>
                <b>{s.t}</b>
                {s.tag && <em>{s.tag}</em>}
                <p>{s.d}</p>
              </li>
            ))}
          </ol>
        </div>
        <div className="pw2">
          <div className="phone">
            <div className="scr2">
              {/* Màn 1: nhập thông tin */}
              <div className="sx app">
                <StatusBar />
                <AppHeader title={x.screen} step={x.stepOf(1, STEPS)} />
                <div className="pbd">
                  <div className="pacc">
                    <small>{x.fromAcc}</small>
                    <div>
                      <b>{x.accName}</b>
                      <span>9001 4821 07</span>
                    </div>
                    <small>
                      {x.balance} <b>{money(128450000)}</b>
                    </small>
                  </div>
                  <div className="prc">
                    <span className="pav">TM</span>
                    <div>
                      <b>{x.toName}</b>
                      <small>{x.toBank} · 1903 4455 6677</small>
                    </div>
                  </div>
                  <small className="pok">
                    <Icon n="check" s={13} />
                    {x.verified}
                  </small>
                  <div className="pamt">
                    <small>{x.amount}</small>
                    <b>{money(15000000)}</b>
                    <small>{x.words}</small>
                  </div>
                  <div className="pqk">
                    {x.quick.map((q) => (
                      <span key={q}>{q}</span>
                    ))}
                  </div>
                  <div className="pnt">
                    <small>{x.note}</small>
                    <span>{x.noteVal}</span>
                  </div>
                  <div className="pfee">
                    <span>
                      {x.fee}: <b>{x.free}</b>
                    </span>
                    <span>{x.napas}</span>
                  </div>
                  <span className="pbtn2">{x.next}</span>
                </div>
              </div>

              {/* Màn 2: OTP */}
              <div className="sx app">
                <StatusBar />
                <AppHeader title={x.otpHead} step={x.stepOf(2, STEPS)} />
                <div className="pbd cen">
                  <span className="pic">
                    <Icon n="chat" s={26} />
                  </span>
                  <b className="ptl">{x.otpTitle}</b>
                  <small className="psub">{x.otpSent}</small>
                  <div className="otpb">
                    <i>4</i>
                    <i>8</i>
                    <i>2</i>
                    <i>9</i>
                    <i className="f"></i>
                    <i></i>
                  </div>
                  <small className="psub">{x.resend}</small>
                  {keypad("1")}
                </div>
              </div>

              {/* Màn 3: khuôn mặt */}
              <div className="sx app">
                <StatusBar />
                <AppHeader title={x.faceHead} step={x.stepOf(3, STEPS)} />
                <div className="pbd cen">
                  <div className="psum">
                    <b>{money(15000000)}</b>
                    <small>→ {x.toName}</small>
                  </div>
                  <small className="pwarn">
                    <Icon n="shield" s={14} />
                    {x.faceNeed}
                  </small>
                  <div className="pcam">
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
                  </div>
                  <small className="stt">
                    <span className="s1">{x.look}</span>
                    <span className="s2">{x.done}</span>
                  </small>
                  <div className="ptips">
                    {x.tips.map((tp) => (
                      <span key={tp}>
                        <Icon n="check" s={12} />
                        {tp}
                      </span>
                    ))}
                  </div>
                </div>
              </div>

              {/* Màn 4: PIN thẻ */}
              <div className="sx app">
                <StatusBar />
                <AppHeader title={x.pinHead} step={x.stepOf(4, STEPS)} />
                <div className="pbd cen">
                  <span className="pic">
                    <Icon n="lock" s={24} />
                  </span>
                  <b className="ptl">{x.pinTitle}</b>
                  <small className="psub">{x.pinSub}</small>
                  <div className="pind p4">
                    <i className="f"></i>
                    <i className="f"></i>
                    <i className="f"></i>
                    <i></i>
                  </div>
                  {keypad("7")}
                </div>
              </div>

              {/* Màn 5: biên lai */}
              <div className="sx rcp">
                <div className="rh">
                  <span className="rt0">09:41</span>
                  <img src="/images/logo-white.png" alt="DAIVI" />
                </div>
                <div className="rbd">
                  <span className="rok">
                    <Icon n="check" s={26} />
                  </span>
                  <b className="rtt">{x.success}</b>
                  <div className="ra">{money(15000000)}</div>
                  <small className="rw">{x.words}</small>
                  <dl className="rl">
                    <div>
                      <dt>{x.from}</dt>
                      <dd>
                        <b>NGUYEN VAN AN</b>
                        <small>DAIVI · ••••• 4821</small>
                      </dd>
                    </div>
                    <div>
                      <dt>{x.to}</dt>
                      <dd>
                        <b>TRAN THI MAI</b>
                        <small>{x.toBank} · 1903 4455 6677</small>
                      </dd>
                    </div>
                    <div>
                      <dt>{x.at}</dt>
                      <dd>
                        <b>{x.atVal}</b>
                      </dd>
                    </div>
                    <div>
                      <dt>{x.fee}</dt>
                      <dd>
                        <b>{x.free}</b>
                      </dd>
                    </div>
                    <div>
                      <dt>{x.txId}</dt>
                      <dd>
                        <b>DV2611280001</b>
                      </dd>
                    </div>
                    <div className="nd">
                      <dt>{x.note}</dt>
                      <dd>{x.content}</dd>
                    </div>
                  </dl>
                </div>
                <div className="rf">
                  <span>{x.close}</span>
                  <span className="shr">
                    <i>
                      <Icon n="send" s={16} />
                    </i>
                    {x.share}
                  </span>
                </div>
              </div>
            </div>
          </div>
          <div className="toasts">
            <div className="tt">
              <span className="ic">
                <Icon n="bell" s={18} />
              </span>
              <div>
                <b>{x.toast1}</b>
                <br />−{money(15000000)} {x.toast1v}
              </div>
            </div>
            <div className="tt">
              <span className="ic">
                <Icon n="save" s={18} />
              </span>
              <div>
                <b>{x.toast2}</b>
                <br />
                {money(113450000)}
              </div>
            </div>
            <div className="tt">
              <span className="ic">
                <Icon n="face" s={18} />
              </span>
              <div>
                <b>{x.toast3}</b>
                <br />
                {x.toast3v}
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
