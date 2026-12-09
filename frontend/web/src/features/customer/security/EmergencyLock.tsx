"use client";
// U-32 Khóa khẩn cấp KHÔNG cần đăng nhập: /emergency-lock
// Có 2 cách vào trang này:
//   1. Bấm "Khóa khẩn cấp" ở trang đăng nhập: nhập SĐT + CCCD + mã xác thực → OTP → khóa
//   2. Bấm "Không phải tôi" trong thông báo / SMS đăng nhập lạ (U-09): link có ?t=<mã>, chỉ cần bấm gửi OTP → nhập OTP → khóa
// Khóa xong: mọi phiên, điện thoại đã gắn bị gỡ, lệnh đang tạm giữ được hoàn tiền; mở lại phải ra quầy.
import { useState, type FormEvent } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { apiPost, ApiError } from "@/shared/api/client";
import { useC4 } from "@/shared/i18n/cust4";
import {
  Alert,
  Captcha,
  CardHead,
  Field,
  OtpBlock,
  Shell,
  useCaptcha,
  useErr,
} from "@/shared/ui/kit";
import { fieldErrors } from "@/shared/ui/settings-kit";

// Kiểu Sent: kết quả sau khi gửi OTP
type Sent = {
  lock_token?: string;
  phone: string;
  expires_in: number;
  resend_after: number;
  dev_otp?: string;
  device?: string;
};

// Component EmergencyLock: trang khóa khẩn cấp
export default function EmergencyLock() {
  const K = useC4().lock;
  const router = useRouter();
  const params = useSearchParams();
  const linkToken = params.get("t") || ""; // có mã trong link = đi từ nút "Không phải tôi"
  const errText = useErr();
  const cap = useCaptcha();
  // step: "form" nhập SĐT + CCCD | "notme" bấm gửi OTP từ link | "otp" nhập OTP | "done" đã khóa
  const [step, setStep] = useState<"form" | "notme" | "otp" | "done">(
    linkToken ? "notme" : "form",
  );
  const [phone, setPhone] = useState("");
  const [idNo, setIdNo] = useState("");
  const [token, setToken] = useState(linkToken);
  const [s, setS] = useState<Sent | null>(null);
  const [sent, setSent] = useState(0);
  const [otp, setOtp] = useState("");
  const [msg, setMsg] = useState("");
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
  // Hàm start: cách 1, gửi SĐT + CCCD để nhận OTP
  const start = (e: FormEvent) => {
    e.preventDefault();
    run(async () => {
      try {
        const r = await apiPost<Sent>(
          "/api/v1/customer/auth/emergency-lock/start",
          { phone, id_number: idNo, captcha_id: cap.id, captcha: cap.text },
        );
        setS(r);
        setToken(r.lock_token!);
        setSent((n) => n + 1);
        setOtp("");
        setStep("otp");
      } finally {
        cap.reload();
      }
    });
  };
  // Hàm notMe: cách 2, bấm gửi OTP từ link "Không phải tôi"
  const notMe = () =>
    run(async () => {
      try {
        const r = await apiPost<Sent>(
          "/api/v1/customer/auth/emergency-lock/not-me",
          { lock_token: token },
        );
        setS(r);
        setSent((n) => n + 1);
        setOtp("");
        setStep("otp");
      } catch (e) {
        // link hết hạn / đã dùng: chuyển sang cách 1 (nhập SĐT + CCCD)
        if (e instanceof ApiError && e.code === "LOCK_EXPIRED") {
          setStep("form");
          setErr(K.noToken);
          return;
        }
        throw e;
      }
    });
  // Hàm resend: gửi lại OTP
  const resend = () =>
    run(async () => {
      const r = await apiPost<Sent>(
        "/api/v1/customer/auth/emergency-lock/resend-otp",
        { lock_token: token },
      );
      setS((o) => ({ ...o!, ...r }));
      setSent((n) => n + 1);
    });
  // Hàm confirm: nhập đủ 6 số OTP thì khóa
  const confirm = (code = otp) => {
    if (code.length < 6) return;
    run(async () => {
      try {
        const r = await apiPost<{ message: string }>(
          "/api/v1/customer/auth/emergency-lock/confirm",
          { lock_token: token, otp: code },
        );
        setMsg(r.message);
        setStep("done");
      } catch (e) {
        setOtp("");
        throw e;
      }
    });
  };

  return (
    <Shell
      title={K.heroTitle}
      sub={K.heroSub}
      bullets={[
        ["phone", K.bullets[0]],
        ["shield", K.bullets[1]],
        ["lock", K.bullets[2]],
      ]}
    >
      <div className="card">
        {step === "form" && (
          <>
            <CardHead
              back={() => router.push("/login")}
              icon="lock"
              title={K.t1}
              sub={K.s1}
            />
            <form onSubmit={start}>
              <Field
                label={K.phone}
                icon="phone"
                value={phone}
                inputMode="numeric"
                maxLength={10}
                onChange={(e) => setPhone(e.target.value.replace(/\D/g, ""))}
                placeholder={K.phonePh}
                autoFocus
                error={!!fe.phone}
                hint={fe.phone}
              />
              <Field
                label={K.idNo}
                icon="id"
                value={idNo}
                inputMode="numeric"
                maxLength={12}
                onChange={(e) => setIdNo(e.target.value.replace(/\D/g, ""))}
                placeholder={K.idPh}
                error={!!fe.id_number}
                hint={fe.id_number}
              />
              <Captcha c={cap} />
              <Alert kind="i">{K.warn}</Alert>
              {err && !fe.phone && !fe.id_number && <Alert>{err}</Alert>}
              <button
                className="b d"
                disabled={
                  busy || phone.length < 10 || idNo.length < 12 || !cap.text
                }
              >
                {K.next}
              </button>
            </form>
          </>
        )}
        {step === "notme" && (
          <>
            <CardHead
              back={() => router.push("/login")}
              icon="shield"
              title={K.notMeTitle}
              sub={K.notMeSub(s?.device || "")}
            />
            <Alert kind="i">{K.warn}</Alert>
            {err && <Alert>{err}</Alert>}
            <button className="b d" disabled={busy} onClick={notMe}>
              {K.sendOtp}
            </button>
          </>
        )}
        {step === "otp" && s && (
          <>
            <CardHead
              icon="shield"
              title={K.t2}
              sub={(s.device ? s.device + " · " : "") + K.s2(s.phone)}
            />
            <form
              onSubmit={(e) => {
                e.preventDefault();
                confirm();
              }}
            >
              <OtpBlock
                value={otp}
                onChange={setOtp}
                onDone={confirm}
                expiresIn={s.expires_in}
                resendAfter={s.resend_after}
                sentKey={sent}
                onResend={resend}
                devOtp={s.dev_otp}
              />
              <Alert>{err}</Alert>
              <button className="b d" disabled={busy || otp.length < 6}>
                {K.confirm}
              </button>
            </form>
          </>
        )}
        {step === "done" && (
          <>
            <CardHead icon="lock" title={K.doneTitle} sub={msg} />
            <Alert kind="i">{K.hotline}</Alert>
            <button className="b" onClick={() => router.push("/login")}>
              {K.back}
            </button>
          </>
        )}
      </div>
    </Shell>
  );
}
