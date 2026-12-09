"use client";
// Đăng nhập nhân viên: mật khẩu → (KSV, Admin) OTP → (lần đầu) đổi mật khẩu tạm và tạo PIN 6 số.
import { useEffect, useState, type FormEvent } from "react";
import { useS } from "@/shared/i18n/staff";
import { useRouter } from "next/navigation";
import { api, apiPost } from "@/shared/api/client";
import type { StaffView } from "@/shared/api/types";
import { getStaff, setStaff } from "@/shared/auth/staff";
import DesktopGate from "@/features/staff/layout/DesktopGate";
import { useT } from "@/shared/i18n";
import {
  Alert,
  CardHead,
  Field,
  OtpBoxes,
  PasswordField,
  PwMeter,
  Shell,
  useErr,
} from "@/shared/ui/kit";
import { toast, toastNext } from "@/shared/toast";
import { shortName, useTT } from "@/shared/i18n/toast";

// Kiểu LoginRes: kết quả đăng nhập
type LoginRes = {
  mfa_required?: boolean;
  mfa_token?: string;
  dev_otp?: string;
  message?: string;
  access_token?: string;
  refresh_token?: string;
  must_activate?: boolean;
  scope?: string;
  staff?: StaffView;
  permissions?: string[];
};

// Component StaffLogin: trang đăng nhập của nhân viên
export default function StaffLogin() {
  const { t } = useT();
  const S = t.ui.staff;
  const router = useRouter();
  const errText = useErr();
  const [u, setU] = useState("");
  const [p, setP] = useState("");
  const [mfa, setMfa] = useState<LoginRes | null>(null);
  const [otp, setOtp] = useState("");
  const [act, setAct] = useState<LoginRes | null>(null);
  const [np, setNp] = useState("");
  const [np2, setNp2] = useState("");
  const [pin, setPin] = useState("");
  const [pin2, setPin2] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const SI = useS().idle;
  const TT = useTT();
  const [outWhy, setOutWhy] = useState("");
  const [outMsg, setOutMsg] = useState("");
  useEffect(() => {
    // Trình duyệt này đã đăng nhập (ở tab khác) thì vào thẳng cổng nhân viên, không cho đăng nhập chồng
    const s = getStaff();
    if (s && s.scope === "full") {
      router.replace("/staff/dashboard");
      return;
    }
    setOutWhy(new URLSearchParams(location.search).get("out") ?? "");
    // lý do Admin nhập khi buộc đăng xuất (AD-11) hoặc báo đổi quyền (AD-08), đọc xong thì xóa
    try {
      setOutMsg(sessionStorage.getItem("daivi-out-msg") ?? "");
      sessionStorage.removeItem("daivi-out-msg");
    } catch {
      /* không có thì thôi */
    }
  }, [router]);

  // Hàm done: đăng nhập xong thì lưu phiên và vào trang chủ
  const done = (r: LoginRes) => {
    if (r.must_activate) {
      setAct(r);
      setMfa(null);
      return;
    }
    setStaff({
      access: r.access_token!,
      refresh: r.refresh_token,
      staff: r.staff!,
      permissions: r.permissions ?? [],
      scope: r.scope ?? "full",
    });
    toastNext("ok", TT.loginOk(shortName(r.staff!.full_name)));
    router.push("/staff/dashboard");
  };
  // Hàm run: chạy việc gọi API, hiện đang xử lý và báo lỗi
  const run = async (fn: () => Promise<void>) => {
    setErr("");
    setBusy(true);
    try {
      await fn();
    } catch (e) {
      setErr(errText(e));
    } finally {
      setBusy(false);
    }
  };

  // Hàm login: gửi tên đăng nhập và mật khẩu
  const login = (e: FormEvent) => {
    e.preventDefault();
    run(async () => {
      const r = await apiPost<LoginRes>("/api/v1/auth/login", {
        username: u.trim(),
        password: p,
      });
      if (r.mfa_required) {
        setMfa(r);
        setOtp("");
      } else done(r);
    });
  };
  // Hàm verify: gửi mã OTP
  const verify = (code = otp) =>
    run(async () =>
      done(
        await apiPost<LoginRes>("/api/v1/auth/login/verify-otp", {
          mfa_token: mfa?.mfa_token,
          otp: code,
        }),
      ),
    );
  // Hàm activate: đặt mật khẩu mới lần đầu
  const activate = (e: FormEvent) => {
    e.preventDefault();
    run(async () => {
      await api("/api/v1/auth/activate", {
        method: "POST",
        token: act?.access_token,
        body: {
          current_password: p,
          new_password: np,
          confirm_password: np2,
          pin,
          confirm_pin: pin2,
        },
      });
      setAct(null);
      setP("");
      toast.ok(S.actDone);
    });
  };

  return (
    <>
      <DesktopGate />
      <Shell
        staff
        title={S.portal}
        sub={S.heroSub}
        bullets={[
          ["lock", S.bullets[0]],
          ["shield", S.bullets[1]],
          ["eye", S.bullets[2]],
        ]}
      >
        <div className="card">
          {act ? (
            <>
              <CardHead icon="lock" title={S.actTitle} sub={S.actSub} />
              <form onSubmit={activate}>
                <PasswordField
                  label={t.ui.pw.newPw}
                  value={np}
                  onChange={(e) => setNp(e.target.value)}
                  autoComplete="new-password"
                />
                <PwMeter pw={np} temp={p} />
                <PasswordField
                  label={t.ui.pw.confirmPw}
                  value={np2}
                  onChange={(e) => setNp2(e.target.value)}
                  autoComplete="new-password"
                />
                <PasswordField
                  label={S.pin6}
                  value={pin}
                  onChange={(e) =>
                    setPin(e.target.value.replace(/\D/g, "").slice(0, 6))
                  }
                  inputMode="numeric"
                  autoComplete="off"
                />
                <PasswordField
                  label={S.pin6c}
                  value={pin2}
                  onChange={(e) =>
                    setPin2(e.target.value.replace(/\D/g, "").slice(0, 6))
                  }
                  inputMode="numeric"
                  autoComplete="off"
                />
                <Alert>{err}</Alert>
                <button className="b" disabled={busy}>
                  {t.ui.f.confirm}
                </button>
              </form>
            </>
          ) : mfa ? (
            <>
              <CardHead
                back={() => setMfa(null)}
                icon="shield"
                title={S.otpTitle}
                sub={S.otpSub}
              />
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  verify();
                }}
              >
                <OtpBoxes value={otp} onChange={setOtp} onDone={verify} />
                {mfa.dev_otp && (
                  <p className="dev">
                    {t.ui.f.devOtp} <b>{mfa.dev_otp}</b>
                  </p>
                )}
                <Alert>{err}</Alert>
                <button className="b" disabled={busy || otp.length < 6}>
                  {t.ui.f.confirm}
                </button>
              </form>
            </>
          ) : (
            <>
              <CardHead title={S.login} />
              <form onSubmit={login}>
                {outWhy && (
                  <Alert kind="i">
                    {(outWhy === "kicked" || outWhy === "role") && outMsg
                      ? outMsg
                      : outWhy === "replaced"
                        ? SI.replaced
                        : outWhy === "kicked"
                          ? SI.kicked
                          : SI.out}
                  </Alert>
                )}
                <Field
                  label={t.ui.f.username}
                  icon="user"
                  value={u}
                  onChange={(e) => setU(e.target.value)}
                  autoComplete="username"
                  autoFocus
                  placeholder="gdv.demo"
                />
                <PasswordField
                  label={t.ui.f.password}
                  value={p}
                  onChange={(e) => setP(e.target.value)}
                />
                <Alert>{err}</Alert>
                <button className="b" disabled={busy}>
                  {S.submit}
                </button>
                <p className="hint" style={{ textAlign: "center" }}>
                  {S.firstHint}
                </p>
              </form>
            </>
          )}
        </div>
      </Shell>
    </>
  );
}
