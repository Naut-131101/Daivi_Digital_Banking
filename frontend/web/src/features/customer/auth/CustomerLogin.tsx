"use client";
// Trang đăng nhập của khách trên web.
//   Bước 1. Tên đăng nhập + mật khẩu + mã xác thực
//   Bước 2. Trình duyệt chưa tin cậy hoặc đăng nhập lần đầu thì nhập OTP qua SMS (có thể tin cậy trình duyệt 30 ngày)
//   Bước 3 (chốt 28/11, U-05). Trình duyệt mới: chờ khách bấm Cho phép trên app ở điện thoại đã đăng ký (2 phút)
//   Bước 4. Lần đầu (mật khẩu tạm) thì sang /activate, còn lại thì vào /dashboard
import { isCaptcha } from "@/shared/lib/valid";
import { useEffect, useState, type FormEvent } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { apiPost } from "@/shared/api/client";
import type { LoginResult } from "@/shared/api/types";
import { deviceKey, deviceName } from "@/shared/lib/device";
import { useC4 } from "@/shared/i18n/cust4";
import { useT } from "@/shared/i18n";
import { toast, toastNext } from "@/shared/toast";
import { shortName, useTT } from "@/shared/i18n/toast";
import Icon from "@/shared/ui/Icon";
import {
  Alert,
  Captcha,
  CardHead,
  Check,
  Field,
  OtpBlock,
  PasswordField,
  Shell,
  useCaptcha,
  useErr,
  useErrToast,
} from "@/shared/ui/kit";

const USER_KEY = "daivi-user";
export const ACT_KEY = "daivi-act"; // key lưu phiên kích hoạt lần đầu (để trong sessionStorage, hết hạn sau 10 phút)

// Component CustomerLogin: form đăng nhập và bước nhập OTP
export default function CustomerLogin() {
  const { t } = useT();
  const L = t.ui.login;
  const K = useC4().lock;
  const TT = useTT();
  const router = useRouter();
  const q = useSearchParams();
  const errText = useErr();
  const cap = useCaptcha();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  // Hai ô tích để trống, người dùng tự tích (ô ghi nhớ chỉ tích sẵn khi lần trước họ đã chọn ghi nhớ)
  const [remember, setRemember] = useState(false);
  const [agree, setAgree] = useState(false);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useErrToast();
  const [otpStep, setOtpStep] = useState<LoginResult | null>(null);
  const [otp, setOtp] = useState("");
  const [trust, setTrust] = useState(false);
  const [sent, setSent] = useState(0);
  const [now, setNow] = useState("");
  const [wait, setWait] = useState<LoginResult | null>(null); // đang chờ Cho phép trên app
  const [left, setLeft] = useState(120);

  useEffect(() => {
    try {
      const u = localStorage.getItem(USER_KEY);
      if (u) {
        setUsername(u);
        setRemember(true);
      }
    } catch {
      /* bỏ qua */
    }
    setNow(new Date().toLocaleString());
  }, []);

  const out = q.get("out");
  // Tự đăng xuất hoặc kích hoạt xong thì hiện thông báo nổi góc trên phải; hết phiên, bị khóa thì hiện khung thông báo trong form
  const info =
    out === "idle"
      ? L.outIdle
      : out === "locked"
        ? L.outLocked
        : out === "expired"
          ? L.outExpired
          : "";
  const activated = !!q.get("activated");
  useEffect(() => {
    if (activated) toast.ok(TT.activatedOk);
    else if (out === "user") toast.info(TT.logoutOk);
    // đăng nhập ở thiết bị khác: đã báo bằng popup, ở đây chỉ hiện thông báo nổi góc phải
    else if (out === "replaced") toast.warn(L.outReplaced);
  }, [activated, out, TT, L]);

  // Hàm finish: đăng nhập xong thì lưu phiên rồi chuyển trang (lần đầu thì sang trang kích hoạt)
  const finish = (r: LoginResult) => {
    try {
      if (remember) localStorage.setItem(USER_KEY, username.trim());
      else localStorage.removeItem(USER_KEY);
    } catch {
      /* bỏ qua */
    }
    if (r.must_activate) {
      sessionStorage.setItem(
        ACT_KEY,
        JSON.stringify({
          token: r.access_token,
          temp: password,
          customer: r.customer,
          at: Date.now(),
        }),
      );
      router.push("/activate");
    } else {
      if (r.customer)
        toastNext("ok", TT.loginOk(shortName(r.customer.full_name)));
      router.push("/dashboard");
    }
  };

  // Hàm submit: gửi tên đăng nhập, mật khẩu, mã xác thực (bước 1)
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    if (!username.trim() || !password || !cap.text)
      return setErr(t.ui.f.required);
    if (!agree) return setErr(L.needAgree);
    setBusy(true);
    try {
      const r = await apiPost<LoginResult>("/api/v1/customer/auth/login", {
        username: username.trim(),
        password,
        captcha_id: cap.id,
        captcha: cap.text,
        channel: "WEB",
        device_key: deviceKey(),
        device_name: deviceName(),
      });
      if (r.next === "OTP") {
        setOtpStep(r);
        setOtp("");
        setSent((s) => s + 1);
      } else finish(r);
    } catch (e) {
      setErr(errText(e));
      cap.reload();
    } finally {
      setBusy(false);
    }
  };

  // Hàm verify: gửi OTP (bước 2), tự gọi khi nhập đủ 6 số
  const verify = async (code = otp) => {
    if (!otpStep || code.length < 6) return;
    setBusy(true);
    setErr("");
    try {
      const r = await apiPost<LoginResult>("/api/v1/customer/auth/login/otp", {
        mfa_token: otpStep.mfa_token,
        otp: code,
        trust_device: trust && !otpStep.first_login,
      });
      if (r.next === "APP_APPROVE") {
        setWait(r);
        setLeft(120);
      } else finish(r);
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
      const r = await apiPost<LoginResult>(
        "/api/v1/customer/auth/login/resend-otp",
        { mfa_token: otpStep?.mfa_token },
      );
      setOtpStep({ ...otpStep!, ...r });
      setSent((s) => s + 1);
    } catch (e) {
      setErr(errText(e));
    }
  };

  // Chờ Cho phép trên app: hỏi lại máy chủ mỗi 3 giây, hết 2 phút thì quay lại bước đăng nhập
  // eslint-disable-next-line react-hooks/rules-of-hooks
  useEffect(() => {
    if (!wait) return;
    const tick = setInterval(() => setLeft((n) => Math.max(0, n - 1)), 1000);
    const poll = setInterval(async () => {
      try {
        const r = await apiPost<LoginResult>(
          "/api/v1/customer/auth/login/approval",
          { mfa_token: wait.mfa_token },
        );
        if (r.status !== "PENDING") {
          clearInterval(poll);
          finish(r);
        }
      } catch (e) {
        clearInterval(poll);
        setErr(errText(e));
        setWait(null);
        setOtpStep(null);
        cap.reload();
      }
    }, 3000);
    return () => {
      clearInterval(tick);
      clearInterval(poll);
    };
  }, [wait]); // eslint-disable-line react-hooks/exhaustive-deps

  if (wait) {
    return (
      <Shell
        title={L.devHeroTitle}
        sub={L.devHeroSub}
        bullets={[
          ["shield", L.devBullets[0]],
          ["bell", L.devBullets[1]],
          ["lock", L.devBullets[2]],
        ]}
      >
        <div className="card">
          <CardHead title={L.appTitle} sub={L.appSub} />
          <div className="kv" style={{ marginTop: 14 }}>
            <div>
              <span>{L.devBrowser}</span>
              <b>{deviceName()}</b>
            </div>
            <div>
              <span>{L.appLeft}</span>
              <b>
                {Math.floor(left / 60)}:{String(left % 60).padStart(2, "0")}
              </b>
            </div>
          </div>
          {/* Bản dev không chạy được app nên có nút giả lập bấm Cho phép trên điện thoại */}
          {wait.dev_hint && (
            <button
              className="b o"
              style={{ marginTop: 14 }}
              onClick={() =>
                apiPost("/api/v1/customer/auth/login/approval/dev-allow", {
                  mfa_token: wait.mfa_token,
                }).catch(() => {})
              }
            >
              {L.appDev}
            </button>
          )}
          <button
            className="b o"
            style={{ marginTop: 10 }}
            onClick={() => {
              setWait(null);
              setOtpStep(null);
              cap.reload();
            }}
          >
            {L.appCancel}
          </button>
        </div>
      </Shell>
    );
  }

  if (otpStep) {
    return (
      <Shell
        title={L.devHeroTitle}
        sub={L.devHeroSub}
        bullets={[
          ["shield", L.devBullets[0]],
          ["bell", L.devBullets[1]],
          ["lock", L.devBullets[2]],
        ]}
      >
        <div className="card">
          <CardHead
            back={() => {
              setOtpStep(null);
              setErr("");
              cap.reload();
            }}
            title={otpStep.first_login ? L.devCardFirst : L.devCardTitle}
            sub={L.devCardSub(otpStep.phone ?? "")}
          />
          <form
            onSubmit={(e) => {
              e.preventDefault();
              verify();
            }}
          >
            <div className="kv">
              <div>
                <span>{L.devBrowser}</span>
                <b>{deviceName()}</b>
              </div>
              <div>
                <span>{L.devTime}</span>
                <b>{now}</b>
              </div>
            </div>
            <OtpBlock
              value={otp}
              onChange={setOtp}
              onDone={verify}
              expiresIn={otpStep.expires_in ?? 300}
              resendAfter={otpStep.resend_after ?? 60}
              sentKey={sent}
              onResend={resend}
              devOtp={otpStep.dev_otp}
            />
            {!otpStep.first_login && (
              <Check checked={trust} onChange={setTrust}>
                {L.trust}
              </Check>
            )}
            <button className="b" disabled={busy || otp.length < 6}>
              {t.ui.f.confirm}
            </button>
          </form>
        </div>
      </Shell>
    );
  }

  return (
    <Shell
      title={L.heroTitle}
      sub={L.heroSub}
      bullets={[
        ["face", L.bullets[0]],
        ["send", L.bullets[1]],
        ["lock", L.bullets[2]],
      ]}
    >
      <div className="card">
        <CardHead title={L.title} />
        <form onSubmit={submit}>
          {info && <Alert kind="i">{info}</Alert>}
          <Field
            label={t.ui.f.username}
            icon="user"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            placeholder={t.ui.f.usernamePh}
            autoComplete="username"
            autoFocus
          />
          <PasswordField
            label={t.ui.f.password}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder={t.ui.f.passwordPh}
          />
          <Captcha c={cap} />
          <div className="row2">
            <Check checked={remember} onChange={setRemember}>
              {L.remember}
            </Check>
            <a
              className="lk"
              href="/forgot-password"
              onClick={(e) => {
                e.preventDefault();
                router.push("/forgot-password");
              }}
              style={{ fontSize: 13 }}
            >
              {L.forgot}
            </a>
          </div>
          <Check checked={agree} onChange={setAgree}>
            {L.agree}{" "}
            <a
              href="/legal/dieu-khoan-su-dung.pdf"
              target="_blank"
              rel="noopener"
            >
              {L.terms}
            </a>
          </Check>
          {/* Chưa tích đồng ý điều khoản thì nút Đăng nhập mờ, chưa bấm được */}
          <button
            className="b"
            disabled={
              busy ||
              !username.trim() ||
              !password ||
              !isCaptcha(cap.text) ||
              !agree
            }
          >
            {L.submit}
          </button>
          <div className="or">{L.or}</div>
          <a className="b o" href="/open-account">
            <Icon n="user" s={18} />
            {L.open}
          </a>
          {/* Tra cứu hồ sơ và U-32 (khóa khẩn cấp khi mất điện thoại / bị lừa, không cần đăng nhập): để dạng liên kết nhỏ cho gọn */}
          <p className="hint lg-links">
            <a
              className="lk"
              href="/application-lookup"
              onClick={(e) => {
                e.preventDefault();
                router.push("/application-lookup");
              }}
            >
              <Icon n="search" s={14} /> {L.lookup}
            </a>
            <a
              className="lk"
              style={{ color: "var(--bad)" }}
              href="/emergency-lock"
              onClick={(e) => {
                e.preventDefault();
                router.push("/emergency-lock");
              }}
            >
              <Icon n="lock" s={14} /> {K.link}
            </a>
          </p>
        </form>
      </div>
    </Shell>
  );
}
