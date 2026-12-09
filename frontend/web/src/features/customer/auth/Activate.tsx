"use client";
// U-03 Kích hoạt lần đầu trên web: đổi mật khẩu tạm (và tên đăng nhập nếu muốn) → bổ sung thông tin → xong.
// Chốt 28/11: web cũng tạo PIN 6 số ở bước 2 (dùng chung cho thẻ và bước cuối giao dịch), xong thì báo hạn mức chung.
import { useEffect, useState, type FormEvent } from "react";
import { api } from "@/shared/api/client";
import type { CustomerView } from "@/shared/api/types";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import {
  Alert,
  CardHead,
  Field,
  PasswordField,
  PwMeter,
  Shell,
  dmy,
  pwChecks,
  useErr,
} from "@/shared/ui/kit";
import { ACT_KEY } from "./CustomerLogin";
import { PinField } from "@/shared/ui/settings-kit";

// Kiểu Act: phiên kích hoạt lưu tạm (token, mật khẩu tạm, thông tin khách, lúc tạo)
type Act = { token: string; temp: string; customer: CustomerView; at: number };

// Component Activate: trang kích hoạt tài khoản 2 bước
export default function Activate() {
  const { t, lang } = useT();
  const A = t.ui.act;
  const errText = useErr();
  const [act, setAct] = useState<Act | null>(null);
  const [missing, setMissing] = useState(false);
  const [step, setStep] = useState(1);
  const [user, setUser] = useState("");
  const [pw, setPw] = useState("");
  const [pw2, setPw2] = useState("");
  const [email, setEmail] = useState("");
  const [addr, setAddr] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const [doneUser, setDoneUser] = useState("");
  const [pin, setPin] = useState("");
  const [pin2, setPin2] = useState("");
  const [limits, setLimits] = useState<{
    per_tx: number;
    per_day: number;
  } | null>(null);

  useEffect(() => {
    try {
      const a: Act | null = JSON.parse(
        sessionStorage.getItem(ACT_KEY) || "null",
      );
      if (!a || Date.now() - a.at > 10 * 60 * 1000) {
        setMissing(true);
        return;
      }
      setAct(a);
      setUser(a.customer.username);
      setEmail(a.customer.email);
    } catch {
      setMissing(true);
    }
  }, []);

  if (missing) {
    return (
      <Shell center>
        <div className="card tc">
          <div className="ico" style={{ margin: "0 auto 12px" }}>
            <Icon n="clock" s={22} />
          </div>
          <h2>{A.heroTitle}</h2>
          <p className="sub">{A.noSession}</p>
          <a className="b" href="/login" style={{ marginTop: 16 }}>
            {A.login}
          </a>
        </div>
      </Shell>
    );
  }
  if (!act)
    return (
      <Shell center>
        <div className="card">
          <span className="dv-sk" style={{ width: "100%", height: 200 }} />
        </div>
      </Shell>
    );

  // Hàm next: kiểm tra bước 1 (tên đăng nhập, mật khẩu mới) rồi sang bước 2
  const next = (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    if (!pwChecks(pw, act.temp).every(Boolean))
      return setErr(t.ui.err.WEAK_PASSWORD ?? "");
    if (pw !== pw2) return setErr(t.ui.pw.mismatch);
    setStep(2);
  };

  // Hàm finish: gửi thông tin kích hoạt lên backend, xong thì về trang đăng nhập
  const finish = async (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    setBusy(true);
    try {
      const r = await api<{
        username: string;
        limits?: { per_tx: number; per_day: number };
      }>("/api/v1/customer/auth/activate", {
        method: "POST",
        token: act.token,
        body: {
          current_password: act.temp,
          new_username: user.trim().toLowerCase(),
          new_password: pw,
          confirm_password: pw2,
          email,
          current_address: addr,
          pin,
          confirm_pin: pin2,
        },
      });
      setLimits(r.limits ?? null);
      sessionStorage.removeItem(ACT_KEY);
      try {
        localStorage.setItem("daivi-user", r.username);
      } catch {
        /* bỏ qua */
      }
      setDoneUser(r.username);
      setStep(3);
    } catch (e) {
      setErr(errText(e));
      // Lỗi ở PIN thì ở lại bước 2, lỗi ở tên đăng nhập / mật khẩu thì quay lại bước 1 để sửa
      const code = (e as { code?: string }).code ?? "";
      if (!code.includes("PIN")) setStep(1);
      else {
        setPin("");
        setPin2("");
      }
    } finally {
      setBusy(false);
    }
  };

  const c = act.customer;
  const lock = <Icon n="lock" s={13} />;
  if (step === 3) {
    return (
      <Shell title={A.doneHero} sub={A.doneHeroSub} steps={A.steps} active={4}>
        <div className="card tc">
          <div className="okc">
            <Icon n="check" s={30} />
          </div>
          <h2>{A.doneTitle}</h2>
          <p className="sub">{A.doneSub}</p>
          <div className="kv" style={{ textAlign: "left", marginTop: 14 }}>
            <div>
              <span>{A.newUserLabel}</span>
              <b>{doneUser}</b>
            </div>
            {limits && (
              <div>
                <span>{A.limitLabel}</span>
                <b>
                  {A.limitVal(
                    limits.per_tx.toLocaleString("vi-VN"),
                    limits.per_day.toLocaleString("vi-VN"),
                  )}
                </b>
              </div>
            )}
          </div>
          <div className="sms" style={{ textAlign: "left" }}>
            <Icon n="phone" s={18} />
            <span>
              <b>{A.todo}:</b> {A.todoText}
            </span>
          </div>
          <div className="kv" style={{ textAlign: "left", padding: 14 }}>
            <b style={{ fontSize: 14 }}>{A.cardTitle}</b>
            <ol className="tl">
              {A.card.map(([b, s], i) => (
                <li key={b}>
                  <i>{i + 1}</i>
                  <div>
                    <b>{b}</b>
                    <span>{s}</span>
                  </div>
                </li>
              ))}
            </ol>
          </div>
          <a className="b" href="/login?activated=1" style={{ marginTop: 16 }}>
            {A.login}
          </a>
        </div>
      </Shell>
    );
  }

  return (
    <Shell
      title={A.heroTitle}
      sub={A.heroSub}
      steps={A.steps}
      active={step}
      step={[step + 1, 4]}
    >
      <div className="card">
        {step === 1 && (
          <>
            <CardHead progress={50} title={A.pwTitle} sub={A.pwSub} />
            <form onSubmit={next}>
              <Field
                label={A.newUser}
                icon="user"
                value={user}
                onChange={(e) => setUser(e.target.value.toLowerCase())}
                hint={A.newUserHint}
                autoComplete="username"
              />
              <PasswordField
                label={t.ui.pw.newPw}
                value={pw}
                onChange={(e) => setPw(e.target.value)}
                autoComplete="new-password"
                autoFocus
              />
              <PwMeter pw={pw} temp={act.temp} />
              <PasswordField
                label={t.ui.pw.confirmPw}
                value={pw2}
                onChange={(e) => setPw2(e.target.value)}
                autoComplete="new-password"
              />
              <Alert>{err}</Alert>
              <button className="b">{t.ui.f.next}</button>
            </form>
          </>
        )}
        {step === 2 && (
          <>
            <CardHead
              back={() => setStep(1)}
              progress={75}
              title={A.infoTitle}
              sub={A.infoSub}
            />
            <form onSubmit={finish}>
              <div className="kv">
                <div>
                  <span>{t.ui.open.fName}</span>
                  <b>
                    {c.full_name}
                    {lock}
                  </b>
                </div>
                <div>
                  <span>{t.ui.open.fDob}</span>
                  <b>
                    {dmy(c.dob)}
                    {lock}
                  </b>
                </div>
                <div>
                  <span>{t.ui.open.fGender}</span>
                  <b>
                    {lang === "en"
                      ? c.gender === "Nam"
                        ? "Male"
                        : "Female"
                      : c.gender}
                    {lock}
                  </b>
                </div>
                <div>
                  <span>{t.ui.open.fId}</span>
                  <b>
                    {c.id_number}
                    {lock}
                  </b>
                </div>
                <div>
                  <span>{t.ui.open.fAddr}</span>
                  <b>
                    {c.address}
                    {lock}
                  </b>
                </div>
              </div>
              <Alert kind="i">{A.locked}</Alert>
              <Field
                label={t.ui.f.email}
                icon="mail"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
              />
              <Field
                label={A.curAddr}
                icon="pin"
                value={addr}
                onChange={(e) => setAddr(e.target.value)}
                placeholder={A.curAddrPh}
              />
              <PinField
                label={A.pinNew}
                len={6}
                value={pin}
                onChange={setPin}
                autoFocus={false}
              />
              <PinField
                label={A.pinConfirm}
                len={6}
                value={pin2}
                onChange={setPin2}
                autoFocus={false}
              />
              <p className="hint">{A.pinNote}</p>
              <Alert>{err}</Alert>
              <button
                className="b"
                disabled={busy || pin.length < 6 || pin2.length < 6}
              >
                {A.finish}
              </button>
            </form>
          </>
        )}
      </div>
    </Shell>
  );
}
