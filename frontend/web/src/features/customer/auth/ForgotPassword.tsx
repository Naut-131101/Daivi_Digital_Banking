"use client";
// U-08 Quên mật khẩu trên web (không cần đăng nhập):
//   Bước 1. Tên đăng nhập hoặc SĐT + số CCCD + mã xác thực → Bước 2. OTP gửi tới SĐT đã đăng ký → Bước 3. Mật khẩu mới (đủ mạnh, không trùng 3 mật khẩu gần nhất)
// Xong thì về trang đăng nhập. Máy chủ sẽ đăng xuất mọi thiết bị và tắt đăng nhập sinh trắc học.
import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { apiPost } from "@/shared/api/client";
import { useT } from "@/shared/i18n";
import { useC3 } from "@/shared/i18n/cust3";
import { toastNext } from "@/shared/toast";
import {
  Alert,
  Captcha,
  CardHead,
  Field,
  OtpBlock,
  PasswordField,
  PwMeter,
  Shell,
  pwChecks,
  useCaptcha,
  useErr,
} from "@/shared/ui/kit";
import { fieldErrors } from "@/shared/ui/settings-kit";

// Kiểu Sent: kết quả sau khi gửi OTP (mã đặt lại, SĐT đã che, thời hạn...)
type Sent = {
  reset_token?: string;
  phone: string;
  expires_in: number;
  resend_after: number;
  dev_otp?: string;
};

// Component ForgotPassword: trang quên mật khẩu 3 bước
export default function ForgotPassword() {
  const { t } = useT();
  const F = useC3().fp;
  const router = useRouter();
  const errText = useErr();
  const cap = useCaptcha();
  const [step, setStep] = useState<1 | 2 | 3>(1);
  const [login, setLogin] = useState("");
  const [idNo, setIdNo] = useState("");
  const [s, setS] = useState<Sent | null>(null);
  const [token, setToken] = useState("");
  const [sent, setSent] = useState(0);
  const [otp, setOtp] = useState("");
  const [user, setUser] = useState("");
  const [pw, setPw] = useState("");
  const [pw2, setPw2] = useState("");
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  // Hàm run: chạy một việc gọi API, hiện trạng thái đang xử lý và báo lỗi nếu có
  const run = async (fn: () => Promise<void>) => {
    setBusy(true);
    setErr("");
    setFe({});
    try {
      await fn();
    } catch (e) {
      setFe(fieldErrors(e));
      setErr(errText(e));
    } finally {
      setBusy(false);
    }
  };
  // Hàm start: bước 1, gửi thông tin để nhận OTP
  const start = (e: FormEvent) => {
    e.preventDefault();
    run(async () => {
      try {
        const r = await apiPost<Sent>("/api/v1/customer/auth/forgot/start", {
          login: login.trim(),
          id_number: idNo,
          captcha_id: cap.id,
          captcha: cap.text,
          channel: "WEB",
        });
        setS(r);
        setToken(r.reset_token!);
        setSent((n) => n + 1);
        setOtp("");
        setStep(2);
      } finally {
        cap.reload();
      }
    });
  };
  // Hàm verify: bước 2, kiểm tra OTP (đủ 6 số mới gửi)
  const verify = (code = otp) => {
    if (code.length < 6) return;
    run(async () => {
      try {
        const r = await apiPost<{ username: string }>(
          "/api/v1/customer/auth/forgot/verify",
          { reset_token: token, otp: code },
        );
        setUser(r.username);
        setStep(3);
      } catch (e) {
        setOtp("");
        throw e;
      }
    });
  };
  // Hàm resend: gửi lại OTP
  const resend = () =>
    run(async () => {
      setS(
        await apiPost<Sent>("/api/v1/customer/auth/forgot/resend-otp", {
          reset_token: token,
        }),
      );
      setSent((n) => n + 1);
    });
  // Hàm save: bước 3, lưu mật khẩu mới (2 ô phải giống nhau)
  const save = (e: FormEvent) => {
    e.preventDefault();
    if (pw !== pw2) return setFe({ confirm: F.mismatch });
    run(async () => {
      await apiPost("/api/v1/customer/auth/forgot/reset", {
        reset_token: token,
        new_password: pw,
        confirm_password: pw2,
      });
      toastNext("ok", F.done);
      router.push("/login");
    });
  };
  // Hàm back: quay về bước 1 và lấy mã xác thực mới
  const back = () => {
    setStep(1);
    setErr("");
    setOtp("");
    cap.reload();
  };

  return (
    <Shell
      title={F.heroTitle}
      sub={F.heroSub}
      bullets={[
        ["shield", F.bullets[0]],
        ["phone", F.bullets[1]],
        ["lock", F.bullets[2]],
      ]}
    >
      <div className="card">
        {step === 1 && (
          <>
            <CardHead
              back={() => router.push("/login")}
              icon="lock"
              title={F.t1}
              sub={F.s1}
            />
            <form onSubmit={start}>
              <Field
                label={F.login}
                icon="user"
                value={login}
                onChange={(e) => setLogin(e.target.value)}
                placeholder={F.loginPh}
                autoComplete="username"
                autoFocus
                error={!!fe.login}
                hint={fe.login}
              />
              <Field
                label={F.idNo}
                icon="id"
                value={idNo}
                inputMode="numeric"
                maxLength={12}
                onChange={(e) => setIdNo(e.target.value.replace(/\D/g, ""))}
                placeholder={F.idPh}
                error={!!fe.id_number}
                hint={fe.id_number}
              />
              <Captcha c={cap} />
              {err && !fe.login && !fe.id_number && <Alert>{err}</Alert>}
              <button
                className="b"
                disabled={
                  busy || !login.trim() || idNo.length < 12 || !cap.text
                }
              >
                {F.next}
              </button>
            </form>
          </>
        )}
        {step === 2 && s && (
          <>
            <CardHead
              back={back}
              icon="shield"
              title={F.t2}
              sub={F.s2(s.phone)}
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
                expiresIn={s.expires_in}
                resendAfter={s.resend_after}
                sentKey={sent}
                onResend={resend}
                devOtp={s.dev_otp}
              />
              <Alert>{err}</Alert>
              <button className="b" disabled={busy || otp.length < 6}>
                {t.ui.f.confirm}
              </button>
            </form>
          </>
        )}
        {step === 3 && (
          <>
            <CardHead icon="lock" title={F.t3} sub={F.s3(user)} />
            <form onSubmit={save}>
              <PasswordField
                label={F.newPw}
                value={pw}
                onChange={(e) => setPw(e.target.value)}
                autoComplete="new-password"
                autoFocus
              />
              <PwMeter pw={pw} />
              <PasswordField
                label={F.confirmPw}
                value={pw2}
                onChange={(e) => setPw2(e.target.value)}
                autoComplete="new-password"
                hint={fe.confirm}
              />
              <Alert kind="i">{F.note}</Alert>
              {err && <Alert>{err}</Alert>}
              <button
                className="b"
                disabled={busy || !pwChecks(pw).every(Boolean) || !pw2}
              >
                {F.save}
              </button>
            </form>
          </>
        )}
      </div>
    </Shell>
  );
}
