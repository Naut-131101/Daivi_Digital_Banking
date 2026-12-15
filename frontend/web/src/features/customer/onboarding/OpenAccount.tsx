"use client";
// U-01 Mở tài khoản online trên web.
//   giới thiệu → liên hệ (SĐT, email) → OTP → xác thực danh tính (QR sang app điện thoại để eKYC, hoặc VNeID) → kiểm tra và gửi → đã gửi
// Tiến trình lưu trong sessionStorage để tải lại trang không bị mất (đóng tab thì mất).
import { isCaptcha, isEmail, isPhone } from "@/shared/lib/valid";
import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type FormEvent,
} from "react";
import { apiPost } from "@/shared/api/client";
import type { Identity, Progress } from "@/shared/api/types";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import {
  Alert,
  Captcha,
  CardHead,
  Check,
  Field,
  OtpBlock,
  QrImage,
  Shell,
  TopBar,
  dmy,
  mmss,
  useCaptcha,
  useCountdown,
  useErr,
  useErrToast,
} from "@/shared/ui/kit";
import Select from "@/shared/ui/Select";

export const ONB_KEY = "daivi-onb";
// Kiểu Saved: mã hồ sơ và token lưu trong sessionStorage
type Saved = { id: string; token: string; phone?: string };
// Kiểu OtpInfo: thông tin OTP vừa gửi
type OtpInfo = {
  phone: string;
  expires_in: number;
  resend_after: number;
  dev_otp?: string;
};
// Kiểu Step: các bước của trang mở tài khoản
type Step = "intro" | "contact" | "otp" | "ekyc" | "vneid" | "review" | "done";

// Hàm load: đọc hồ sơ đang làm dở trong sessionStorage (lỗi thì trả null)
const load = (): Saved | null => {
  try {
    return JSON.parse(sessionStorage.getItem(ONB_KEY) || "null");
  } catch {
    return null;
  }
};
// Hàm save: lưu (hoặc xóa khi s = null) hồ sơ đang làm vào sessionStorage
const save = (s: Saved | null) => {
  try {
    if (s) sessionStorage.setItem(ONB_KEY, JSON.stringify(s));
    else sessionStorage.removeItem(ONB_KEY);
  } catch {
    /* bỏ qua */
  }
};

// Component OpenAccount: trang mở tài khoản, chuyển qua lại giữa các bước
export default function OpenAccount() {
  const { t } = useT();
  const O = t.ui.open;
  const errText = useErr();
  const [step, setStep] = useState<Step>("intro");
  const [app, setApp] = useState<Saved | null>(null);
  const [otpInfo, setOtpInfo] = useState<OtpInfo | null>(null);
  const [identity, setIdentity] = useState<Identity | null>(null);
  const [done, setDone] = useState<{
    code: string;
    username: string;
    branch: string;
  } | null>(null);
  const [resumed, setResumed] = useState(false);

  // Vào lại trang thì làm tiếp hồ sơ đang làm dở
  useEffect(() => {
    const s = load();
    if (!s) return;
    const pendingOtp = sessionStorage.getItem(ONB_KEY + "-otp");
    if (pendingOtp) {
      sessionStorage.removeItem(ONB_KEY + "-otp");
      setApp(s);
      setOtpInfo(JSON.parse(pendingOtp));
      setResumed(true);
      setStep("otp");
      return;
    }
    apiPost<Progress>("/api/v1/onboarding/progress", {
      application_id: s.id,
      app_token: s.token,
    })
      .then((p) => {
        setApp(s);
        if (p.status === "PHONE_VERIFIED") setStep("ekyc");
        else if (p.status === "IDENTITY_VERIFIED" && p.identity) {
          setIdentity(p.identity);
          setStep("review");
        } else save(null);
      })
      .catch(() => save(null));
  }, []);

  const steps = O.steps;
  const idx = {
    intro: 0,
    contact: 0,
    otp: 1,
    ekyc: 2,
    vneid: 2,
    review: 3,
    done: 4,
  }[step];

  if (step === "intro") return <Intro onStart={() => setStep("contact")} />;
  if (step === "done" && done) return <Done d={done} />;

  const vneidSteps = steps.map((s, i) =>
    i === 2 && step === "vneid" ? t.ui.open.vnTitle : s,
  );
  return (
    <Shell
      title={O.wizTitle}
      sub={resumed ? O.resumeNote : O.wizSub}
      steps={vneidSteps}
      active={idx}
      step={[idx + 1, 4]}
    >
      {step === "contact" && (
        <Contact
          onSent={(a, o) => {
            setApp(a);
            save(a);
            setOtpInfo(o);
            setStep("otp");
          }}
        />
      )}
      {step === "otp" && app && otpInfo && (
        <Otp
          app={app}
          info={otpInfo}
          setInfo={setOtpInfo}
          back={() => {
            save(null);
            setStep("contact");
          }}
          onOk={() => setStep("ekyc")}
        />
      )}
      {step === "ekyc" && app && (
        <Ekyc
          app={app}
          onVneid={() => setStep("vneid")}
          onDone={(id) => {
            setIdentity(id);
            setStep("review");
          }}
          errText={errText}
        />
      )}
      {step === "vneid" && app && (
        <Vneid
          app={app}
          onEkyc={() => setStep("ekyc")}
          onDone={(id) => {
            setIdentity(id);
            setStep("review");
          }}
          errText={errText}
        />
      )}
      {step === "review" && app && identity && (
        <Review
          app={app}
          id={identity}
          back={() => setStep("ekyc")}
          onDone={(d) => {
            save(null);
            setDone(d);
            setStep("done");
          }}
          errText={errText}
        />
      )}
    </Shell>
  );
}

// ---------- Giới thiệu: online hay đến quầy ----------
// Component Intro: giới thiệu, chọn mở online hay ra quầy
function Intro({ onStart }: { onStart: () => void }) {
  const { t } = useT();
  const O = t.ui.open;
  return (
    <div className="ux blue">
      <TopBar
        extra={
          <>
            <a className="chip" href="/application-lookup">
              <Icon n="search" s={15} />
              <span className="t">{t.ui.login.lookup}</span>
            </a>
            <a className="chip white" href="/login">
              {t.ui.login.submit}
            </a>
          </>
        }
      />
      <main style={{ flex: 1, padding: "10px 5vw 60px" }}>
        <div className="ctr">
          <h1>{O.title}</h1>
          <p>{O.sub}</p>
        </div>
        <div className="opts">
          <div className="card">
            <h3>
              {O.onlineTitle}
              <span className="tag s">{O.onlineTag}</span>
            </h3>
            <ol>
              {O.online.map(([b, s], i) => (
                <li key={b}>
                  <i>{i + 1}</i>
                  <div>
                    <b>{b}</b>
                    <span>{s}</span>
                  </div>
                </li>
              ))}
            </ol>
            <button className="b" onClick={onStart}>
              <Icon n="phone" s={18} />
              {O.start}
            </button>
          </div>
          <div className="card">
            <h3>
              {O.counterTitle}
              <span className="tag">{O.counterTag}</span>
            </h3>
            <ol>
              {O.counter.map(([b, s], i) => (
                <li key={b}>
                  <i>{i + 1}</i>
                  <div>
                    <b>{b}</b>
                    <span>{s}</span>
                  </div>
                </li>
              ))}
            </ol>
            <a className="b o" href="/#atm">
              <Icon n="pin" s={18} />
              {t.ui.lookup.branch}
            </a>
          </div>
        </div>
      </main>
      <footer className="foot">
        <span>© 2026 DAIVI Digital Banking</span>
      </footer>
    </div>
  );
}

// ---------- Bước 1: liên hệ ----------
// Component Contact: bước 1, nhập SĐT và email
function Contact({ onSent }: { onSent: (a: Saved, o: OtpInfo) => void }) {
  const { t } = useT();
  const O = t.ui.open;
  const errText = useErr();
  const cap = useCaptcha();
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [agree, setAgree] = useState(false);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useErrToast();
  // Hàm submit: gửi SĐT, email, mã xác thực để nhận OTP
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    if (!phone || !email || !cap.text) return setErr(t.ui.f.required);
    setBusy(true);
    try {
      const r = await apiPost<
        OtpInfo & { application_id: string; app_token: string }
      >("/api/v1/onboarding/start", {
        phone,
        email,
        captcha_id: cap.id,
        captcha: cap.text,
        agree_terms: agree,
        channel: "WEB",
      });
      onSent({ id: r.application_id, token: r.app_token, phone: r.phone }, r);
    } catch (e) {
      setErr(errText(e));
      cap.reload();
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="card">
      <CardHead
        back={() => history.back()}
        progress={25}
        title={O.contactTitle}
      />
      <form onSubmit={submit}>
        <Field
          label={t.ui.f.phone}
          icon="phone"
          value={phone}
          onChange={(e) => setPhone(e.target.value)}
          placeholder={t.ui.f.phonePh}
          inputMode="tel"
          autoComplete="tel"
          autoFocus
        />
        <Field
          label={t.ui.f.email}
          icon="mail"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          placeholder={t.ui.f.emailPh}
          type="email"
          autoComplete="email"
        />
        <Captcha c={cap} />
        <Check checked={agree} onChange={setAgree}>
          {t.ui.f.agreePrivacy}{" "}
          <a
            href="/legal/chinh-sach-bao-mat.pdf"
            target="_blank"
            rel="noopener"
          >
            {t.ui.f.privacy}
          </a>
        </Check>
        <button
          className="b"
          disabled={
            busy ||
            !isPhone(phone) ||
            !isEmail(email) ||
            !isCaptcha(cap.text) ||
            !agree
          }
        >
          {O.sendOtp}
        </button>
      </form>
    </div>
  );
}

// ---------- Bước 2: OTP ----------
// Component Otp: bước 2, nhập OTP
function Otp({
  app,
  info,
  setInfo,
  back,
  onOk,
}: {
  app: Saved;
  info: OtpInfo;
  setInfo: (o: OtpInfo) => void;
  back: () => void;
  onOk: () => void;
}) {
  const { t } = useT();
  const errText = useErr();
  const [otp, setOtp] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useErrToast();
  const [sent, setSent] = useState(0);
  // Hàm verify: kiểm tra OTP (tự gọi khi nhập đủ 6 số)
  const verify = async (code = otp) => {
    if (code.length < 6) return;
    setBusy(true);
    setErr("");
    try {
      await apiPost("/api/v1/onboarding/verify-otp", {
        application_id: app.id,
        app_token: app.token,
        otp: code,
      });
      onOk();
    } catch (e) {
      setErr(errText(e));
      setOtp("");
    } finally {
      setBusy(false);
    }
  };
  // Hàm resend: gửi lại OTP
  const resend = async () => {
    try {
      setInfo(
        await apiPost<OtpInfo>("/api/v1/onboarding/resend-otp", {
          application_id: app.id,
          app_token: app.token,
        }),
      );
      setSent((s) => s + 1);
    } catch (e) {
      setErr(errText(e));
    }
  };
  return (
    <div className="card">
      <CardHead
        back={back}
        progress={50}
        title={t.ui.f.otpTitle}
        sub={t.ui.f.otpSent(info.phone)}
      />
      <form
        onSubmit={(e) => {
          e.preventDefault();
          verify();
        }}
      >
        <OtpBlock
          value={otp}
          onChange={setOtp}
          onDone={verify}
          expiresIn={info.expires_in}
          resendAfter={info.resend_after}
          sentKey={sent}
          onResend={resend}
          devOtp={info.dev_otp}
        />
        <button className="b" disabled={busy || otp.length < 6}>
          {t.ui.f.confirm}
        </button>
      </form>
    </div>
  );
}

/** Hook usePoll: cứ 2 giây hỏi trạng thái hồ sơ một lần (điện thoại làm eKYC / VNeID xong thì web tự chuyển bước) */
function usePoll(app: Saved, on: boolean, cb: (p: Progress) => void) {
  const ref = useRef(cb);
  ref.current = cb;
  useEffect(() => {
    if (!on) return;
    let stop = false;
    // Hàm tick: hỏi trạng thái 1 lần rồi gọi cb với kết quả
    const tick = async () => {
      try {
        const p = await apiPost<Progress>("/api/v1/onboarding/progress", {
          application_id: app.id,
          app_token: app.token,
        });
        if (!stop) ref.current(p);
      } catch {
        /* thử lại lần sau */
      }
      if (!stop) setTimeout(tick, 2000);
    };
    tick();
    return () => {
      stop = true;
    };
  }, [app, on]);
}

// ---------- Bước 3a: QR sang điện thoại để eKYC ----------
// Component Ekyc: bước 3a, hiện QR để điện thoại quét làm eKYC
function Ekyc({
  app,
  onVneid,
  onDone,
  errText,
}: {
  app: Saved;
  onVneid: () => void;
  onDone: (i: Identity) => void;
  errText: (e: unknown) => string;
}) {
  const { t } = useT();
  const O = t.ui.open;
  const [qr, setQr] = useState<{ qr: string; expires_in: number } | null>(null);
  const [n, setN] = useState(0);
  const [ek, setEk] = useState<Progress["ekyc"]>();
  const [err, setErr] = useErrToast();
  const left = useCountdown(qr?.expires_in ?? 0, n);
  const make = useCallback(async () => {
    setErr("");
    try {
      setQr(
        await apiPost("/api/v1/onboarding/ekyc/start", {
          application_id: app.id,
          app_token: app.token,
        }),
      );
      setN((x) => x + 1);
      setEk(undefined);
    } catch (e) {
      setErr(errText(e));
    }
  }, [app, errText]);
  useEffect(() => {
    make();
  }, [make]);
  usePoll(app, !!qr, (p) => {
    setEk(p.ekyc);
    if (p.status === "IDENTITY_VERIFIED" && p.identity) onDone(p.identity);
  });
  const scanned = ek?.status === "SCANNED";
  const expired = !!qr && left === 0 && !scanned;
  // Hàm st: trạng thái của từng bước nhỏ trên điện thoại (xong, đang làm, chưa tới)
  const st = (i: number) => {
    if (!scanned) return "";
    const cur = ek?.step === "ID_CARD" ? 0 : ek?.step === "CHIP" ? 1 : 2;
    return i < cur ? "ok" : i === cur ? "on" : "";
  };
  return (
    <div className="card">
      <CardHead
        back={() => history.back()}
        progress={75}
        title={O.qrTitle}
        sub={O.qrSub}
      />
      {qr && (
        <QrImage text={qr.qr} dim={expired || scanned} label={O.qrTitle} />
      )}
      {scanned && <Alert kind="i">{O.qrScanned}</Alert>}
      <ul className="qsl">
        {O.qrSteps.map(([b, s], i) => (
          <li key={b} className={st(i)}>
            <i>{st(i) === "ok" ? <Icon n="check" s={13} /> : i + 1}</i>
            <div>
              <b>{b}</b>
              <span>{s}</span>
            </div>
          </li>
        ))}
      </ul>
      <p className="tm" style={{ marginTop: 12 }}>
        {expired ? (
          O.qrExpired
        ) : (
          <>
            {O.qrExp} <b>{mmss(left)}</b>
          </>
        )}
      </p>
      <div style={{ display: "grid", gap: 10, marginTop: 12 }}>
        {expired && (
          <button className="b" onClick={make}>
            {O.qrNew}
          </button>
        )}
        <button className="b o" onClick={onVneid}>
          <Icon n="shield" s={18} />
          {O.noNfc}
        </button>
        <p className="hint" style={{ textAlign: "center" }}>
          {O.noApp}
        </p>
      </div>
    </div>
  );
}

// ---------- Bước 3b: VNeID ----------
// Component Vneid: bước 3b, hiện QR mở trang VNeID trên điện thoại
function Vneid({
  app,
  onEkyc,
  onDone,
  errText,
}: {
  app: Saved;
  onEkyc: () => void;
  onDone: (i: Identity) => void;
  errText: (e: unknown) => string;
}) {
  const { t } = useT();
  const O = t.ui.open;
  const [tok, setTok] = useState<{
    vneid_token: string;
    expires_in: number;
  } | null>(null);
  const [n, setN] = useState(0);
  const [status, setStatus] = useState("PENDING");
  const [err, setErr] = useErrToast();
  const completing = useRef(false);
  const left = useCountdown(tok?.expires_in ?? 0, n);
  const [origin, setOrigin] = useState("");
  useEffect(() => {
    setOrigin(location.origin);
  }, []);
  const make = useCallback(async () => {
    setErr("");
    setStatus("PENDING");
    completing.current = false;
    try {
      setTok(
        await apiPost("/api/v1/onboarding/vneid/start", {
          application_id: app.id,
          app_token: app.token,
        }),
      );
      setN((x) => x + 1);
    } catch (e) {
      setErr(errText(e));
    }
  }, [app, errText]);
  useEffect(() => {
    make();
  }, [make]);
  usePoll(app, !!tok && status === "PENDING", async (p) => {
    const s = p.vneid?.status ?? "PENDING";
    setStatus(s);
    if (s === "APPROVED" && !completing.current) {
      completing.current = true;
      try {
        await apiPost("/api/v1/onboarding/vneid/complete", {
          application_id: app.id,
          app_token: app.token,
        });
        const pr = await apiPost<Progress>("/api/v1/onboarding/progress", {
          application_id: app.id,
          app_token: app.token,
        });
        if (pr.identity) onDone(pr.identity);
      } catch (e) {
        setErr(errText(e));
        setStatus("FAILED");
      }
    }
  });
  const url = tok
    ? `${origin}/vneid?t=${encodeURIComponent(tok.vneid_token)}`
    : "";
  const local = /^(localhost|127\.)/.test(origin.replace(/^https?:\/\//, ""));
  const bad =
    status === "DENIED" ||
    status === "EXPIRED" ||
    status === "FAILED" ||
    (tok && left === 0 && status === "PENDING");
  return (
    <div className="card">
      <CardHead back={onEkyc} progress={75} title={O.vnTitle} sub={O.vnSub} />
      {url && <QrImage text={url} dim={!!bad} label={O.vnTitle} />}
      {local && <Alert kind="w">{O.lanWarn}</Alert>}
      <ul className="qsl">
        {O.vnSteps.map(([b, s], i) => (
          <li key={b} className={i === 0 ? "on" : ""}>
            <i>{i + 1}</i>
            <div>
              <b>{b}</b>
              <span>{s}</span>
            </div>
          </li>
        ))}
      </ul>
      <p className="tm" style={{ marginTop: 12 }}>
        {bad ? (
          ""
        ) : (
          <>
            {O.qrExp} <b>{mmss(left)}</b>
          </>
        )}
      </p>
      {!bad && <Alert kind="i">{O.vnWait}</Alert>}
      {bad && <Alert kind="w">{O.vnDenied}</Alert>}
      {url && (
        <p
          className="hint"
          style={{ wordBreak: "break-all", textAlign: "center", marginTop: 8 }}
        >
          {O.vnSim}{" "}
          <a className="lk" href={url} target="_blank" rel="noreferrer">
            {url.replace(/\?t=.*/, "?t=…")}
          </a>
        </p>
      )}
      <div style={{ display: "grid", gap: 10, marginTop: 12 }}>
        {bad && (
          <button className="b" onClick={make}>
            {O.retry}
          </button>
        )}
        <button className="b o" onClick={onEkyc}>
          <Icon n="card" s={18} />
          {O.useEkyc}
        </button>
      </div>
    </div>
  );
}

// ---------- Bước 4: kiểm tra và gửi ----------
// Component Review: bước 4, khách kiểm tra thông tin rồi gửi hồ sơ
function Review({
  app,
  id,
  back,
  onDone,
  errText,
}: {
  app: Saved;
  id: Identity;
  back: () => void;
  onDone: (d: { code: string; username: string; branch: string }) => void;
  errText: (e: unknown) => string;
}) {
  const { t, lang } = useT();
  const O = t.ui.open;
  const [occupation, setOcc] = useState("");
  const [purpose, setPurpose] = useState(0);
  const [branch, setBranch] = useState(0);
  const [agree, setAgree] = useState(false);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useErrToast();
  const lock = <Icon n="lock" s={13} />;
  const gender =
    lang === "en" ? (id.gender === "Nam" ? "Male" : "Female") : id.gender;
  // Hàm submit: gửi hồ sơ (nghề nghiệp, mục đích, chi nhánh)
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    if (!occupation.trim()) return setErr(t.ui.f.required);
    setBusy(true);
    try {
      // Lưu bằng tiếng Việt để nhân viên đọc cho thống nhất
      const vi = (await import("@/shared/i18n/app.vi")).default.open;
      onDone(
        await apiPost("/api/v1/onboarding/submit", {
          application_id: app.id,
          app_token: app.token,
          occupation: occupation.trim(),
          purpose: vi.purposes[purpose],
          branch: vi.branches[branch],
          agree_terms: agree,
        }),
      );
    } catch (e) {
      setErr(errText(e));
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="card">
      <CardHead
        back={back}
        progress={100}
        title={O.reviewTitle}
        sub={O.reviewSub}
      />
      <form onSubmit={submit}>
        <div className="kv">
          <div>
            <span>{O.fName}</span>
            <b>
              {id.full_name}
              {lock}
            </b>
          </div>
          <div>
            <span>{O.fDob}</span>
            <b>
              {dmy(id.dob)}
              {lock}
            </b>
          </div>
          <div>
            <span>{O.fGender}</span>
            <b>
              {gender}
              {lock}
            </b>
          </div>
          <div>
            <span>{O.fId}</span>
            <b>
              {id.id_number}
              {lock}
            </b>
          </div>
          <div>
            <span>{O.fNat}</span>
            <b>
              {id.nationality}
              {lock}
            </b>
          </div>
          <div>
            <span>{O.fAddr}</span>
            <b>
              {id.address}
              {lock}
            </b>
          </div>
          <div>
            <span>{O.fExp}</span>
            <b>
              {dmy(id.expiry)}
              {lock}
            </b>
          </div>
        </div>
        <div>
          {id.method === "VNEID" ? (
            <span className="tag s">
              <Icon n="shield" s={13} />
              {O.viaVneid}
            </span>
          ) : (
            <span className="tag s">
              <Icon n="face" s={13} />
              {O.match(Math.round(id.face_match ?? 0))}
            </span>
          )}
        </div>
        <Field
          label={O.occupation}
          icon="user"
          value={occupation}
          onChange={(e) => setOcc(e.target.value)}
          placeholder={O.occupationPh}
        />
        <label className="fl">
          <span>{O.purpose}</span>
          <div className="inp">
            <Icon n="spark" s={18} />
            <Select
              value={purpose}
              onChange={(e) => setPurpose(+e.target.value)}
            >
              {O.purposes.map((p, i) => (
                <option key={p} value={i}>
                  {p}
                </option>
              ))}
            </Select>
          </div>
        </label>
        <label className="fl">
          <span>{O.branch}</span>
          <div className="inp">
            <Icon n="pin" s={18} />
            <Select value={branch} onChange={(e) => setBranch(+e.target.value)}>
              {O.branches.map((p, i) => (
                <option key={p} value={i}>
                  {p}
                </option>
              ))}
            </Select>
          </div>
          <small className="hint">{O.cardNote}</small>
        </label>
        <Check checked={agree} onChange={setAgree}>
          {O.agreeOpen}{" "}
          <a
            href="/legal/dieu-khoan-mo-tai-khoan.pdf"
            target="_blank"
            rel="noopener"
          >
            {O.termsOpen}
          </a>
        </Check>
        <button className="b" disabled={busy || !occupation.trim() || !agree}>
          {O.submit}
        </button>
      </form>
    </div>
  );
}

// ---------- Đã gửi ----------
// Component Done: đã gửi hồ sơ, hiện mã hồ sơ và tên đăng nhập dự kiến
function Done({
  d,
}: {
  d: { code: string; username: string; branch: string };
}) {
  const { t } = useT();
  const O = t.ui.open;
  return (
    <Shell
      title={O.doneHeroTitle}
      sub={O.doneHeroSub}
      bullets={[
        ["shield", O.doneBullets[0]],
        ["card", O.doneBullets[1]],
      ]}
    >
      <div className="card tc">
        <div className="okc">
          <Icon n="check" s={30} />
        </div>
        <h2>{O.doneTitle}</h2>
        <p className="sub">{O.doneSub(d.code)}</p>
        <div className="kv" style={{ textAlign: "left" }}>
          <div>
            <span>{O.doneUser}</span>
            <b>{d.username}</b>
          </div>
          <div>
            <span>{O.donePw}</span>
            <b>{O.donePwVal}</b>
          </div>
          <div>
            <span>{O.doneCard}</span>
            <b>
              {O.doneCardVal} {d.branch.split(",")[0]}
            </b>
          </div>
        </div>
        <div style={{ display: "grid", gap: 10, marginTop: 16 }}>
          <a
            className="b"
            href={"/application-lookup?code=" + encodeURIComponent(d.code)}
          >
            {O.lookup}
          </a>
          <a className="b o" href="/login">
            {O.firstLogin}
          </a>
        </div>
      </div>
    </Shell>
  );
}
