"use client";
// Hộp xác nhận OTP cho thao tác quản trị (khóa/mở khóa nhân viên, đổi quyền, đổi lãi suất/tỷ giá).
// Mở hộp thì tự xin OTP: POST /api/v1/admin/otp {action}. Nhập đủ 6 số thì gọi onConfirm(otp).
import { useCallback, useEffect, useRef, useState } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useS } from "@/shared/i18n/staff";
import Icon from "@/shared/ui/Icon";
import { Alert, OtpBoxes, mmss, useCountdown } from "@/shared/ui/kit";
import { useStaff } from "@/features/staff/layout/StaffShell";

// Component ActionOtp: hộp nhập OTP để xác nhận một thao tác quan trọng của nhân viên
export default function ActionOtp({
  action,
  onConfirm,
  onClose,
}: {
  action:
    | "STAFF_LOCK"
    | "STAFF_UNLOCK"
    | "STAFF_RESET"
    | "RBAC_UPDATE"
    | "RATES_UPDATE"
    | "CONFIG_UPDATE"
    | "STAFF_UPDATE"
    | "PRICES_UPDATE"
    | "REWARDS_UPDATE"
    | "STAFF_PIN_RESET"
    | "FUND_NAV_UPDATE"
    | "FUND_RULES_UPDATE";
  onConfirm: (otp: string) => Promise<void>;
  onClose: () => void;
}) {
  const S = useS();
  const { fail } = useStaff();
  const [otp, setOtp] = useState("");
  const [dev, setDev] = useState("");
  const [sent, setSent] = useState(0);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const left = useCountdown(60, sent);

  const send = useCallback(() => {
    setErr("");
    setOtp("");
    staffCall<{ dev_otp?: string }>("/api/v1/admin/otp", {
      method: "POST",
      body: { action },
    })
      .then((r) => {
        setDev(r.dev_otp ?? "");
        setSent((n) => n + 1);
      })
      .catch((e) => setErr(fail(e)));
  }, [action, fail]);
  // Chỉ xin OTP 1 lần khi mở hộp. Khi chạy dev, React gọi useEffect 2 lần: nếu xin 2 mã thì mã hiện ra
  // có thể là mã cũ (backend chỉ giữ mã mới nhất) nên dùng ref để chặn lần gọi thứ hai.
  const asked = useRef(false);
  useEffect(() => {
    if (!asked.current) {
      asked.current = true;
      send();
    }
  }, [send]);

  // Hàm go: gửi mã OTP để xác nhận
  const go = async (code = otp) => {
    if (code.length < 6) return;
    setBusy(true);
    setErr("");
    try {
      await onConfirm(code);
    } catch (e) {
      setErr(fail(e));
      setOtp("");
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div>
        <span className="ico sx-ico">
          <Icon n="shield" s={26} />
        </span>
        <h3>{S.otp.title}</h3>
        <p>{S.otp.sub}</p>
        <OtpBoxes value={otp} onChange={setOtp} onDone={go} />
        {dev && (
          <p className="dev" style={{ margin: "10px 0 0" }}>
            {S.otp.dev} <b>{dev}</b>
          </p>
        )}
        <div style={{ margin: "10px 0 14px", fontSize: 13 }}>
          {left > 0 ? (
            <span style={{ color: "var(--mu)" }}>
              {S.otp.resend} · {mmss(left)}
            </span>
          ) : (
            <button className="sx-link" onClick={send}>
              {S.otp.resend}
            </button>
          )}
        </div>
        <Alert>{err}</Alert>
        <div className="row" style={{ marginTop: err ? 12 : 0 }}>
          <button className="b o" onClick={onClose} disabled={busy}>
            {S.otp.cancel}
          </button>
          <button
            className="b"
            onClick={() => go()}
            disabled={busy || otp.length < 6}
          >
            {S.otp.confirm}
          </button>
        </div>
      </div>
    </div>
  );
}
