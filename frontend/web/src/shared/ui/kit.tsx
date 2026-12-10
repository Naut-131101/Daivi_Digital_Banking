"use client";
// Các thành phần giao diện dùng chung cho màn hình ứng dụng: khung trang, ô nhập, captcha, OTP, QR, thông báo lỗi.
import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type InputHTMLAttributes,
  type ReactNode,
} from "react";
import QRCode from "qrcode";
import Icon, { type IconName } from "./Icon";
import { api, ApiError } from "@/shared/api/client";
import { useT } from "@/shared/i18n";
import { toast } from "@/shared/toast";
import "./ui.css";

// ---------- Lỗi ----------

/** Hook useErr: trả về hàm đổi lỗi thành câu báo, tiếng Việt lấy câu của backend, tiếng Anh tra theo mã lỗi */
export function useErr() {
  const { t, lang } = useT();
  return useCallback(
    (e: unknown) => {
      if (e instanceof ApiError) {
        if (lang === "vi" || e.code === "") return e.message;
        return t.ui.err[e.code] ?? t.ui.err.INTERNAL_ERROR ?? e.message;
      }
      return lang === "vi"
        ? "Có lỗi xảy ra, vui lòng thử lại"
        : "Something went wrong, please try again";
    },
    [t, lang],
  );
}

// Component Alert: hộp thông báo (e lỗi, i thông tin, w cảnh báo, s thành công)
export function Alert({
  kind = "e",
  children,
}: {
  kind?: "e" | "i" | "w" | "s";
  children: ReactNode;
}) {
  if (!children) return null;
  const ic: IconName =
    kind === "s" ? "check" : kind === "i" ? "spark" : "shield";
  return (
    <div className={"al " + kind} role={kind === "e" ? "alert" : "status"}>
      <Icon n={ic} s={16} />
      <div>{children}</div>
    </div>
  );
}

// Hook useErrToast: dùng thay useState("") cho lỗi của form. Mỗi lần gọi setErr(chữ) thì hiện thông báo nổi
// góc trên phải (cả khi bấm lại ra đúng lỗi cũ); err vẫn giữ để trang biết đang có lỗi
export function useErrToast(): [string, (m: string) => void] {
  const [err, set] = useState("");
  const setErr = useCallback((m: string) => {
    set(m);
    if (m) toast.err(m);
  }, []);
  return [err, setErr];
}

// ---------- Khung trang ----------

// Biểu tượng mặt trăng / mặt trời, giống nút đổi giao diện ở landing
const MOON = "M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z";
const SUN =
  "M12 4V2M12 22v-2M4 12H2M22 12h-2M5.6 5.6 4.2 4.2M19.8 19.8l-1.4-1.4M5.6 18.4l-1.4 1.4M19.8 4.2l-1.4 1.4M12 17a5 5 0 1 0 0-10 5 5 0 0 0 0 10z";

// Hàm isDark: kiểm tra đang dùng giao diện tối không
function isDark() {
  const h = document.documentElement;
  return h.dataset.theme
    ? h.dataset.theme === "dark"
    : matchMedia("(prefers-color-scheme: dark)").matches;
}

// Hook useTheme: trả về [đang tối không, hàm đổi giao diện sáng / tối]
function useTheme(): [boolean, () => void] {
  const [dark, setDark] = useState(false);
  useEffect(() => setDark(isDark()), []);
  return [
    dark,
    () => {
      const next = !isDark();
      document.documentElement.dataset.theme = next ? "dark" : "light";
      setDark(next);
    },
  ];
}

// Component TopBar: thanh trên cùng của trang (logo, bước, nút đổi giao diện)
export function TopBar({
  step,
  extra,
  staff,
}: {
  step?: [number, number];
  extra?: ReactNode;
  staff?: boolean;
}) {
  const { t, lang, setLang } = useT();
  const [dark, toggle] = useTheme();
  return (
    <header className="top">
      <a className="logo" href="/" aria-label={t.ui.shell.home}>
        <img src="/images/logo-white.png" alt="DAIVI" />
      </a>
      <span className="sp" />
      {staff && (
        <span className="chip plain">
          <span className="t">{t.ui.shell.staff}</span>
        </span>
      )}
      {step && (
        <span className="chip plain">{t.ui.shell.step(step[0], step[1])}</span>
      )}
      <button
        type="button"
        className="chip"
        aria-label={t.ui.shell.lang}
        onClick={() => setLang(lang === "vi" ? "en" : "vi")}
      >
        <Icon n="globe" s={15} />
        {lang.toUpperCase()}
      </button>
      <button
        type="button"
        className="chip"
        aria-label={t.ui.shell.theme}
        onClick={toggle}
      >
        <svg
          width="15"
          height="15"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          strokeLinejoin="round"
        >
          <path d={dark ? SUN : MOON} />
        </svg>
      </button>
      <a className="chip" href="tel:1900xxxx" aria-label={t.ui.shell.support}>
        <Icon n="call" s={15} />
        <span className="t">1900 xxxx</span>
      </a>
      {extra}
    </header>
  );
}

/** Component Shell: trang nền xanh, bên trái tiêu đề + danh sách bước / gạch đầu dòng, bên phải thẻ trắng */
export function Shell({
  title,
  sub,
  steps,
  active,
  bullets,
  step,
  children,
  center,
  wide,
  staff,
  topExtra,
}: {
  title?: ReactNode;
  sub?: ReactNode;
  steps?: string[];
  active?: number;
  bullets?: [IconName, string][];
  step?: [number, number];
  children: ReactNode;
  center?: boolean;
  wide?: boolean;
  staff?: boolean;
  topExtra?: ReactNode;
}) {
  return (
    <div className="ux blue">
      <TopBar step={step} staff={staff} extra={topExtra} />
      <main
        className={"wrap" + (center ? " center" : "") + (wide ? " wide" : "")}
      >
        {!center && (
          <section className="hero">
            {title && <h1>{title}</h1>}
            {sub && <p>{sub}</p>}
            {steps && (
              <ol className="stp">
                {steps.map((s, i) => (
                  <li
                    key={s}
                    className={
                      i < (active ?? 0) ? "ok" : i === active ? "on" : ""
                    }
                  >
                    <b>
                      {i < (active ?? 0) ? <Icon n="check" s={14} /> : i + 1}
                    </b>
                    {s}
                  </li>
                ))}
              </ol>
            )}
            {bullets && (
              <ul className="bul">
                {bullets.map(([ic, s]) => (
                  <li key={s}>
                    <i>
                      <Icon n={ic} s={17} />
                    </i>
                    {s}
                  </li>
                ))}
              </ul>
            )}
          </section>
        )}
        <section>{children}</section>
      </main>
      <footer className="foot">
        <span>© 2026 DAIVI Digital Banking System.</span>
      </footer>
    </div>
  );
}

// Component CardHead: phần đầu thẻ trắng (nút quay lại, thanh tiến độ, tiêu đề)
export function CardHead({
  back,
  progress,
  icon,
  title,
  sub,
}: {
  back?: () => void;
  progress?: number;
  icon?: IconName;
  title: ReactNode;
  sub?: ReactNode;
}) {
  const { t } = useT();
  return (
    <>
      {back && (
        <button type="button" className="bk" onClick={back}>
          <Icon n="chev" s={15} />
          {t.ui.shell.back}
        </button>
      )}
      {progress !== undefined && (
        <div className="prog">
          <i style={{ width: progress + "%" }} />
        </div>
      )}
      {icon && (
        <div className="ico">
          <Icon n={icon} s={22} />
        </div>
      )}
      <h2>{title}</h2>
      {sub && <p className="sub">{sub}</p>}
    </>
  );
}

// ---------- Ô nhập ----------

// Component Field: ô nhập có nhãn phía trên
export function Field({
  label,
  icon,
  hint,
  error,
  right,
  ...p
}: InputHTMLAttributes<HTMLInputElement> & {
  label: string;
  icon?: IconName;
  hint?: ReactNode;
  error?: boolean;
  right?: ReactNode;
}) {
  return (
    <label className="fl">
      <span>{label}</span>
      <div className={"inp" + (error ? " err" : "")}>
        {icon && <Icon n={icon} s={18} />}
        <input {...p} />
        {right}
      </div>
      {hint && <small className="hint">{hint}</small>}
    </label>
  );
}

// Component PasswordField: ô mật khẩu có nút hiện / ẩn
export function PasswordField(
  p: InputHTMLAttributes<HTMLInputElement> & {
    label: string;
    hint?: ReactNode;
  },
) {
  const { t } = useT();
  const [show, setShow] = useState(false);
  return (
    <Field
      {...p}
      icon="lock"
      placeholder={p.placeholder ?? t.ui.f.passwordPh}
      type={show ? "text" : "password"}
      autoComplete={p.autoComplete ?? "current-password"}
      right={
        <button
          type="button"
          className="eye"
          aria-label={show ? t.ui.f.hide : t.ui.f.show}
          onClick={() => setShow(!show)}
        >
          <Icon n={show ? "eye" : "eyeoff"} s={18} />
        </button>
      }
    />
  );
}

// Component Check: ô tích chọn
export function Check({
  checked,
  onChange,
  children,
}: {
  checked: boolean;
  onChange: (v: boolean) => void;
  children: ReactNode;
}) {
  return (
    <label className="chk">
      <input
        type="checkbox"
        checked={checked}
        onChange={(e) => onChange(e.target.checked)}
      />
      <span>{children}</span>
    </label>
  );
}

// ---------- Captcha ----------

// Kiểu CaptchaValue: mã captcha và chữ người dùng nhập
export type CaptchaValue = { id: string; text: string };

/** Hook useCaptcha: lấy ảnh mã xác thực do backend sinh, mỗi mã dùng 1 lần. Gọi reload() sau mỗi lần gửi form. */
export function useCaptcha() {
  const [img, setImg] = useState("");
  const [id, setId] = useState("");
  const [text, setText] = useState("");
  const reload = useCallback(async () => {
    setText("");
    try {
      const r = await api<{ captcha_id: string; image: string }>(
        "/api/v1/public/captcha",
      );
      setId(r.captcha_id);
      setImg(r.image);
    } catch {
      setImg("");
    }
  }, []);
  useEffect(() => {
    reload();
  }, [reload]);
  return { img, id, text, setText, reload };
}

// Component Captcha: ảnh mã xác thực và ô nhập
export function Captcha({ c }: { c: ReturnType<typeof useCaptcha> }) {
  const { t } = useT();
  return (
    <label className="fl">
      <span>{t.ui.f.captcha}</span>
      <div className="cap">
        <div className="inp">
          <Icon n="shield" s={18} />
          <input
            value={c.text}
            onChange={(e) => c.setText(e.target.value.toUpperCase())}
            maxLength={5}
            placeholder={t.ui.f.captchaPh}
            autoComplete="off"
          />
        </div>
        {c.img ? (
          <img src={c.img} alt={t.ui.f.captcha} />
        ) : (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 46, borderRadius: 11 }}
          />
        )}
        <button
          type="button"
          className="rf"
          onClick={c.reload}
          aria-label={t.ui.f.captchaNew}
        >
          <Icon n="clock" s={18} />
        </button>
      </div>
    </label>
  );
}

// ---------- OTP ----------

/** Component OtpBoxes: ô nhập từng chữ số (OTP 6 số; PIN 6 số thì bật mask để che số) */
export function OtpBoxes({
  value,
  onChange,
  onDone,
  len = 6,
  mask,
  autoFocus = true,
  label = "OTP",
}: {
  value: string;
  onChange: (v: string) => void;
  onDone?: (v: string) => void;
  len?: number;
  mask?: boolean;
  autoFocus?: boolean;
  label?: string;
}) {
  const refs = useRef<(HTMLInputElement | null)[]>([]);
  // Hàm set: điền chữ số vào ô thứ i rồi nhảy sang ô kế tiếp
  const set = (i: number, d: string) => {
    const arr = value.padEnd(len, " ").split("");
    arr[i] = d || " ";
    const v = arr.join("").replace(/\s+$/, "");
    onChange(v);
    if (v.replace(/\s/g, "").length === len) onDone?.(v);
  };
  useEffect(() => {
    if (autoFocus) refs.current[0]?.focus();
  }, [autoFocus]);
  return (
    <div
      className={"otp" + (mask ? " pin" : "")}
      onPaste={(e) => {
        const d = e.clipboardData
          .getData("text")
          .replace(/\D/g, "")
          .slice(0, len);
        if (d) {
          e.preventDefault();
          onChange(d);
          if (d.length === len) onDone?.(d);
          refs.current[Math.min(d.length, len - 1)]?.focus();
        }
      }}
    >
      {Array.from({ length: len }, (_, i) => (
        <input
          key={i}
          ref={(el) => {
            refs.current[i] = el;
          }}
          inputMode="numeric"
          maxLength={1}
          aria-label={label + " " + (i + 1)}
          type={mask ? "password" : "text"}
          autoComplete="off"
          value={(value[i] ?? "").trim()}
          onChange={(e) => {
            const d = e.target.value.replace(/\D/g, "").slice(-1);
            set(i, d);
            if (d) refs.current[i + 1]?.focus();
          }}
          onKeyDown={(e) => {
            if (e.key === "Backspace" && !(value[i] ?? "").trim())
              refs.current[i - 1]?.focus();
          }}
        />
      ))}
    </div>
  );
}

/** Hook useCountdown: đếm ngược theo giây; đổi key để đếm lại từ đầu */
export function useCountdown(seconds: number, key: unknown) {
  const [left, setLeft] = useState(seconds);
  useEffect(() => {
    setLeft(seconds);
    const end = Date.now() + seconds * 1000;
    const id = setInterval(
      () => setLeft(Math.max(0, Math.round((end - Date.now()) / 1000))),
      500,
    );
    return () => clearInterval(id);
  }, [seconds, key]);
  return left;
}
// Hàm mmss: đổi số giây sang dạng mm:ss
export const mmss = (s: number) =>
  `${String(Math.floor(s / 60)).padStart(2, "0")}:${String(s % 60).padStart(2, "0")}`;

/** Component OtpBlock: phần OTP hoàn chỉnh (6 ô, thời gian hết hạn, gửi lại mã, mã thử khi chạy dev) */
export function OtpBlock({
  value,
  onChange,
  onDone,
  expiresIn,
  resendAfter,
  sentKey,
  onResend,
  devOtp,
}: {
  value: string;
  onChange: (v: string) => void;
  onDone?: (v: string) => void;
  expiresIn: number;
  resendAfter: number;
  sentKey: unknown;
  onResend: () => void;
  devOtp?: string;
}) {
  const { t } = useT();
  const exp = useCountdown(expiresIn, sentKey);
  const rs = useCountdown(resendAfter, sentKey);
  return (
    <>
      <OtpBoxes value={value} onChange={onChange} onDone={onDone} />
      <p className="tm">
        {t.ui.f.otpExp} <b>{mmss(exp)}</b> ·{" "}
        <button type="button" disabled={rs > 0} onClick={onResend}>
          {rs > 0 ? t.ui.f.resendIn(rs) : t.ui.f.resend}
        </button>
      </p>
      {devOtp && (
        <p className="dev">
          {t.ui.f.devOtp} <b>{devOtp}</b>
        </p>
      )}
    </>
  );
}

// ---------- QR ----------

// Component QrImage: vẽ mã QR từ chuỗi text
export function QrImage({
  text,
  dim,
  label,
}: {
  text: string;
  dim?: boolean;
  label: string;
}) {
  const [src, setSrc] = useState("");
  useEffect(() => {
    let ok = true;
    QRCode.toDataURL(text, {
      margin: 1,
      width: 420,
      color: { dark: "#0B1A3D", light: "#FFFFFF" },
      errorCorrectionLevel: "M",
    })
      .then((u) => ok && setSrc(u))
      .catch(() => setSrc(""));
    return () => {
      ok = false;
    };
  }, [text]);
  return (
    <div className={"qr" + (dim ? " dim" : "")}>
      {src ? (
        <img src={src} alt={label} />
      ) : (
        <span
          className="dv-sk"
          style={{ width: 210, height: 210, borderRadius: 14 }}
        />
      )}
    </div>
  );
}

// ---------- Mật khẩu mạnh ----------

// Hàm pwChecks: kiểm tra mật khẩu đạt từng điều kiện chưa
export function pwChecks(pw: string, temp = "") {
  return [
    pw.length >= 8,
    /[A-Z]/.test(pw) && /[a-z]/.test(pw) && /\d/.test(pw),
    /[^A-Za-z0-9]/.test(pw),
    !!pw && pw !== temp,
  ];
}

// Component PwMeter: thanh độ mạnh mật khẩu
export function PwMeter({ pw, temp }: { pw: string; temp?: string }) {
  const { t } = useT();
  const c = pwChecks(pw, temp);
  return (
    <>
      <div className="pwm">
        {c.map((ok, i) => (
          <i key={i} className={c.filter(Boolean).length > i ? "on" : ""} />
        ))}
      </div>
      <ul className="pwr">
        {t.ui.pw.rules.map((r, i) => (
          <li key={r} className={c[i] ? "on" : ""}>
            <Icon n="check" s={12} />
            {r}
          </li>
        ))}
      </ul>
    </>
  );
}

// ---------- Định dạng ----------

// Hook useFmt: các hàm định dạng tiền, số, ngày giờ theo ngôn ngữ đang dùng
export function useFmt() {
  const { lang, fmt } = useT();
  const loc = lang === "vi" ? "vi-VN" : "en-GB";
  return {
    money: (n: number) => fmt(n) + " ₫",
    num: (n: number, digits = 0) => fmt(n, digits),
    date: (s: string | null | undefined) =>
      s
        ? new Date(s).toLocaleDateString(loc, {
            day: "2-digit",
            month: "2-digit",
            year: "numeric",
          })
        : "",
    dt: (s: string | null | undefined) =>
      s
        ? new Date(s).toLocaleString(loc, {
            hour: "2-digit",
            minute: "2-digit",
            day: "2-digit",
            month: "2-digit",
            year: "numeric",
          })
        : "",
    time: (s: string) =>
      new Date(s).toLocaleTimeString(loc, {
        hour: "2-digit",
        minute: "2-digit",
      }),
  };
}

/** Hàm dmy: đổi "2026-05-12" thành "12/05/2026" (ngày trong giấy tờ, không đổi múi giờ) */
export const dmy = (s?: string | null) =>
  s ? s.slice(0, 10).split("-").reverse().join("/") : "";

// ---------- Chia trang ----------

/** Hàm pageList: dãy số trang 1 … 4 5 6 … 12 (luôn có trang đầu, trang cuối và 1 trang hai bên trang hiện tại) */
export function pageList(page: number, pages: number): (number | "…")[] {
  const set = new Set(
    [1, pages, page - 1, page, page + 1].filter((p) => p >= 1 && p <= pages),
  );
  if (page <= 3) [2, 3, 4].forEach((p) => p <= pages && set.add(p));
  if (page >= pages - 2)
    [pages - 1, pages - 2, pages - 3].forEach((p) => p >= 1 && set.add(p));
  const sorted = [...set].sort((a, b) => a - b);
  const out: (number | "…")[] = [];
  sorted.forEach((p, i) => {
    if (i && p - sorted[i - 1] > 1) out.push("…");
    out.push(p);
  });
  return out;
}

// Component Pager: thanh chuyển trang
export function Pager({
  page,
  pages,
  onPage,
  info,
}: {
  page: number;
  pages: number;
  onPage: (p: number) => void;
  info: ReactNode;
}) {
  if (pages <= 1)
    return (
      <div className="pgr">
        <span>{info}</span>
      </div>
    );
  return (
    <div className="pgr">
      <span>{info}</span>
      <nav>
        <button
          disabled={page <= 1}
          onClick={() => onPage(page - 1)}
          aria-label="‹"
        >
          ‹
        </button>
        {pageList(page, pages).map((p, i) =>
          p === "…" ? (
            <em key={"e" + i}>…</em>
          ) : (
            <button
              key={p}
              className={p === page ? "on" : ""}
              onClick={() => onPage(p)}
              aria-current={p === page ? "page" : undefined}
            >
              {p}
            </button>
          ),
        )}
        <button
          disabled={page >= pages}
          onClick={() => onPage(page + 1)}
          aria-label="›"
        >
          ›
        </button>
      </nav>
    </div>
  );
}

// ---------- Chia trang phía trình duyệt (danh sách đã tải hết) ----------

/** Hook usePage: chia danh sách thành trang (mặc định 10 dòng). `reset` đổi (bộ lọc, ô tìm) thì quay về trang 1. */
export function usePage<T>(
  items: T[] | null | undefined,
  per = 10,
  reset?: unknown,
) {
  const [page, setPage] = useState(1);
  useEffect(() => {
    setPage(1);
  }, [reset]);
  const total = items?.length ?? 0;
  const pages = Math.max(1, Math.ceil(total / per));
  const p = Math.min(page, pages);
  const rows = items ? items.slice((p - 1) * per, p * per) : null;
  return {
    rows,
    page: p,
    pages,
    setPage,
    total,
    from: (p - 1) * per + 1,
    to: (p - 1) * per + (rows?.length ?? 0),
  };
}

/** Component PageBar: thanh chuyển trang kèm dòng "Hiển thị a–b trên n" */
export function PageBar({
  pg,
  unit = "",
}: {
  pg: {
    page: number;
    pages: number;
    setPage: (p: number) => void;
    total: number;
    from: number;
    to: number;
  };
  unit?: string;
}) {
  const { lang } = useT();
  if (pg.total === 0) return null;
  const info =
    lang === "vi"
      ? `Hiển thị ${pg.from}–${pg.to} trên ${pg.total}${unit ? " " + unit : ""}`
      : `Showing ${pg.from}–${pg.to} of ${pg.total}${unit ? " " + unit : ""}`;
  return (
    <Pager page={pg.page} pages={pg.pages} onPage={pg.setPage} info={info} />
  );
}

/**
 * Component PageBox: khung giữ chiều cao lớn nhất đã hiện (một trang đầy) khi có nhiều trang,
 * để sang trang cuối ít dòng hơn thì thanh chuyển trang không nhảy lên, trang không bị giật.
 * Đổi `resetKey` (bộ lọc khác) thì đo lại từ đầu.
 */
export function PageBox({
  multi,
  resetKey,
  className,
  children,
}: {
  multi: boolean;
  resetKey?: unknown;
  className?: string;
  children: ReactNode;
}) {
  const max = useRef(0);
  const key = useRef(resetKey);
  if (key.current !== resetKey) {
    key.current = resetKey;
    max.current = 0;
  }
  return (
    <div
      className={"pg-box" + (className ? " " + className : "")}
      style={{ minHeight: multi && max.current ? max.current : undefined }}
      ref={(el) => {
        if (el && el.offsetHeight > max.current) max.current = el.offsetHeight;
      }}
    >
      {children}
    </div>
  );
}

/** Hàm srvPg: thông tin trang khi máy chủ chia trang (dùng với PageBar). */
export function srvPg(
  page: number,
  setPage: (p: number) => void,
  total: number,
  shown: number,
  per = 10,
) {
  const pages = Math.max(1, Math.ceil(total / per));
  return {
    page,
    pages,
    setPage,
    total,
    from: (page - 1) * per + 1,
    to: (page - 1) * per + shown,
  };
}
