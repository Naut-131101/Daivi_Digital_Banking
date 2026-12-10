"use client";
// U-02 Tra cứu hồ sơ: nhập mã hồ sơ (hoặc số CCCD) + số điện thoại đã đăng ký.
// Hồ sơ cần bổ sung thì xác thực lại số điện thoại rồi làm lại bước xác thực danh tính.
import { isCaptcha, isPhone } from "@/shared/lib/valid";
import { useEffect, useState, type FormEvent } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { apiPost } from "@/shared/api/client";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import {
  Alert,
  Captcha,
  CardHead,
  Field,
  Shell,
  useCaptcha,
  useErr,
  useFmt,
  useErrToast,
} from "@/shared/ui/kit";
import { ONB_KEY } from "./OpenAccount";

// Kiểu Result: kết quả tra cứu hồ sơ
type Result = {
  code: string;
  status: string;
  full_name: string;
  submitted_at: string;
  branch: string;
  note: string | null;
  steps: { key: string; done: boolean; method?: string }[];
  username?: string;
  dev_temp_password?: string;
};

// Component Lookup: trang tra cứu hồ sơ
export default function Lookup() {
  const { t } = useT();
  const K = t.ui.lookup;
  const q = useSearchParams();
  const router = useRouter();
  const errText = useErr();
  const f = useFmt();
  const cap = useCaptcha();
  const [query, setQuery] = useState("");
  const [phone, setPhone] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useErrToast();
  const [r, setR] = useState<Result | null>(null);

  useEffect(() => {
    const c = q.get("code");
    if (c) setQuery(c);
  }, [q]);

  // Hàm submit: gửi mã hồ sơ và SĐT để tra cứu
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    if (!query || !phone || !cap.text) return setErr(t.ui.f.required);
    setBusy(true);
    try {
      setR(
        await apiPost<Result>("/api/v1/onboarding/lookup", {
          query,
          phone,
          captcha_id: cap.id,
          captcha: cap.text,
          channel: "WEB",
        }),
      );
    } catch (e) {
      setErr(errText(e));
    } finally {
      setBusy(false);
      cap.reload();
    }
  };

  // Hàm resume: hồ sơ cần bổ sung thì xác thực lại SĐT để làm tiếp
  const resume = async () => {
    setErr("");
    if (!cap.text) return setErr(t.ui.f.required);
    setBusy(true);
    try {
      const x = await apiPost<{
        application_id: string;
        app_token: string;
        phone: string;
        expires_in: number;
        resend_after: number;
        dev_otp?: string;
      }>("/api/v1/onboarding/resume", {
        query: r?.code,
        phone,
        captcha_id: cap.id,
        captcha: cap.text,
        channel: "WEB",
      });
      sessionStorage.setItem(
        ONB_KEY,
        JSON.stringify({
          id: x.application_id,
          token: x.app_token,
          phone: x.phone,
        }),
      );
      sessionStorage.setItem(ONB_KEY + "-otp", JSON.stringify(x));
      router.push("/open-account");
    } catch (e) {
      setErr(errText(e));
      cap.reload();
    } finally {
      setBusy(false);
    }
  };

  if (!r) {
    return (
      <Shell
        title={K.heroTitle}
        sub={K.heroSub}
        bullets={[
          ["chart", K.bullets[0]],
          ["edit", K.bullets[1]],
          ["bell", K.bullets[2]],
        ]}
      >
        <div className="card">
          <CardHead back={() => history.back()} title={K.title} />
          <form onSubmit={submit}>
            <Field
              label={K.query}
              icon="id"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={K.queryPh}
              autoFocus
            />
            <Field
              label={K.phone}
              icon="phone"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              placeholder={t.ui.f.phonePh}
              inputMode="tel"
            />
            <Captcha c={cap} />
            <button
              className="b"
              disabled={
                busy || !query.trim() || !isPhone(phone) || !isCaptcha(cap.text)
              }
            >
              {K.submit}
            </button>
          </form>
        </div>
      </Shell>
    );
  }

  const tagKind =
    r.status === "APPROVED"
      ? "s"
      : r.status === "REJECTED"
        ? "e"
        : r.status === "NEEDS_INFO"
          ? "w"
          : "w";
  const cur = r.steps.findIndex((s) => !s.done);
  return (
    <Shell center>
      <div className="card">
        <button type="button" className="bk" onClick={() => setR(null)}>
          <Icon n="chev" s={15} />
          {K.again}
        </button>
        <div className="row2" style={{ marginBottom: 14 }}>
          <h2>{K.titleBy[r.status] ?? r.status}</h2>
          <span className={"tag " + tagKind}>
            {K.status[r.status] ?? r.status}
          </span>
        </div>
        <div className="kv">
          <div>
            <span>{K.code}</span>
            <b>{r.code}</b>
          </div>
          <div>
            <span>{K.customer}</span>
            <b>{r.full_name}</b>
          </div>
          <div>
            <span>{K.sentAt}</span>
            <b>{f.dt(r.submitted_at)}</b>
          </div>
          <div>
            <span>{K.branch}</span>
            <b>{r.branch.split(",")[0]}</b>
          </div>
          {r.status !== "APPROVED" && r.status !== "REJECTED" && (
            <div>
              <span>{K.expect}</span>
              <b>{K.expectVal}</b>
            </div>
          )}
          {r.username && (
            <div>
              <span>{t.ui.open.doneUser}</span>
              <b>{r.username}</b>
            </div>
          )}
        </div>
        <h3 style={{ margin: "18px 0 0", fontSize: 15 }}>{K.progress}</h3>
        <ol className="tl">
          {K.steps.map((s, i) => {
            const st = r.steps[i];
            const cls = st?.done ? "ok" : i === cur ? "on" : "";
            const sub =
              i === 1 && st?.method === "VNEID" ? K.viaVneid : K.stepsSub[i];
            return (
              <li key={s} className={cls}>
                <i>{st?.done ? <Icon n="check" s={12} /> : i + 1}</i>
                <div>
                  <b>{s}</b>
                  {sub && <span>{sub}</span>}
                </div>
              </li>
            );
          })}
        </ol>
        <div style={{ display: "grid", gap: 12, marginTop: 18 }}>
          {r.status === "NEEDS_INFO" && (
            <>
              <Alert kind="w">
                <b>{K.reason}:</b> {r.note}
              </Alert>
              <Captcha c={cap} />
              <button className="b" onClick={resume} disabled={busy}>
                {K.resume}
              </button>
            </>
          )}
          {r.status === "REJECTED" && (
            <Alert kind="e">
              {r.note ? (
                <>
                  <b>{K.reason}:</b> {r.note}.{" "}
                </>
              ) : null}
              {K.rejectedNote}
            </Alert>
          )}
          {r.status === "APPROVED" && (
            <>
              <Alert kind="s">{K.approvedNote}</Alert>
              {r.dev_temp_password && (
                <p className="dev">
                  {K.devPw} <b>{r.dev_temp_password}</b>
                </p>
              )}
              <a className="b" href="/login">
                {K.firstLogin}
              </a>
            </>
          )}
        </div>
      </div>
    </Shell>
  );
}
