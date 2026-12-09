"use client";
// Phần dùng chung của trang Cài đặt (khách và nhân viên): khung có menu con bên trái, dòng cài đặt,
// công tắc bật/tắt, hộp đổi mật khẩu / PIN, hộp xác nhận bằng mật khẩu hoặc PIN, danh sách lịch sử đăng nhập.
import { useEffect, useState, type FormEvent, type ReactNode } from "react";
import { ApiError } from "@/shared/api/client";
import { useSet } from "@/shared/i18n/settings";
import Icon, { type IconName } from "./Icon";
import {
  Alert,
  OtpBoxes,
  PageBox,
  Pager,
  PasswordField,
  useErr,
  useFmt,
  usePage,
} from "./kit";
import "./settings.css";
import { toast } from "@/shared/toast";
import { useTT } from "@/shared/i18n/toast";

// Kiểu Tab: một mục trong menu con bên trái
export type Tab = { k: string; icon: IconName; danger?: boolean };

/** Component SettingsPage: khung trang có tiêu đề, menu con bên trái (nhớ mục đang mở trên thanh địa chỉ ?tab=), nội dung bên phải */
export function SettingsPage({
  title,
  sub,
  tabs,
  children,
  bare,
}: {
  title: string;
  sub: string;
  tabs: Tab[];
  children: (tab: string) => ReactNode;
  bare?: boolean; // bare: khung trang đã có tiêu đề (cổng nhân viên)
}) {
  const S = useSet();
  const [tab, setTab] = useState(tabs[0].k);
  useEffect(() => {
    const m = new URLSearchParams(location.search).get("tab");
    if (m && tabs.some((t) => t.k === m)) setTab(m);
  }, [tabs]);
  // Hàm pick: chọn mục trong menu con
  const pick = (k: string) => {
    setTab(k);
    history.replaceState(null, "", location.pathname + "?tab=" + k); // đổi địa chỉ nhưng không tải lại trang
  };
  const body = (
    <div className="st">
      <nav className="st-nav">
        {tabs.map((t) => (
          <button
            key={t.k}
            className={(tab === t.k ? "on" : "") + (t.danger ? " dg" : "")}
            onClick={() => pick(t.k)}
          >
            <Icon n={t.icon} s={18} />
            <span>{S.tabs[t.k]}</span>
          </button>
        ))}
      </nav>
      <div className="st-body">{children(tab)}</div>
    </div>
  );
  if (bare) return body;
  return (
    <div className="pg">
      <div className="hd">
        <div>
          <h1>{title}</h1>
          <p className="st-sub">{sub}</p>
        </div>
      </div>
      {body}
    </div>
  );
}

// Component Card: một khối có tiêu đề trong trang Cài đặt
export function Card({
  icon,
  title,
  sub,
  children,
  right,
}: {
  icon?: IconName;
  title: string;
  sub?: string;
  children: ReactNode;
  right?: ReactNode;
}) {
  return (
    <section className="pnl st-card">
      <h3>
        {icon && <Icon n={icon} s={18} />}
        {title}
        {right && <span className="st-r">{right}</span>}
      </h3>
      {sub && <p className="st-cs">{sub}</p>}
      {children}
    </section>
  );
}

// Component Row: một dòng cài đặt (biểu tượng, tên, mô tả, nút bên phải)
export function Row({
  icon,
  title,
  sub,
  right,
  tone,
}: {
  icon?: IconName;
  title: ReactNode;
  sub?: ReactNode;
  right?: ReactNode;
  tone?: "ok" | "bad" | "warn";
}) {
  return (
    <div className="st-row">
      {icon && (
        <i className={tone ?? ""}>
          <Icon n={icon} s={17} />
        </i>
      )}
      <div className="st-t">
        <b>{title}</b>
        {sub && <small>{sub}</small>}
      </div>
      {right && <div className="st-a">{right}</div>}
    </div>
  );
}

// Component Toggle: công tắc bật / tắt
export function Toggle({
  on,
  disabled,
  onChange,
  label,
}: {
  on: boolean;
  disabled?: boolean;
  onChange?: (v: boolean) => void;
  label: string;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      aria-label={label}
      disabled={disabled}
      className={"st-sw" + (on ? " on" : "")}
      onClick={() => onChange?.(!on)}
    />
  );
}

/** Hàm fieldErrors: lấy lỗi theo từng ô từ ApiError (details dạng {ô: lỗi} hoặc mảng lỗi mật khẩu) */
export function fieldErrors(e: unknown): Record<string, string> {
  if (
    e instanceof ApiError &&
    e.details &&
    typeof e.details === "object" &&
    !Array.isArray(e.details)
  ) {
    return Object.fromEntries(
      Object.entries(e.details as Record<string, unknown>).filter(
        ([, v]) => typeof v === "string",
      ),
    ) as Record<string, string>;
  }
  return {};
}
// Hàm detailList: lấy danh sách câu lỗi trong details (dùng cho lỗi mật khẩu)
function detailList(e: unknown): string[] {
  return e instanceof ApiError && Array.isArray(e.details)
    ? (e.details as string[])
    : [];
}

/** Component PasswordModal: hộp đổi mật khẩu */
export function PasswordModal({
  onClose,
  submit,
}: {
  onClose: () => void;
  submit: (b: Record<string, string>) => Promise<unknown>;
}) {
  const S = useSet();
  const errText = useErr();
  const [v, setV] = useState({
    current_password: "",
    new_password: "",
    confirm_password: "",
  });
  const [err, setErr] = useState("");
  const [list, setList] = useState<string[]>([]);
  const [busy, setBusy] = useState(false);
  const TT = useTT();
  // Hàm go: gửi mật khẩu cũ và mật khẩu mới lên backend
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    setList([]);
    try {
      await submit(v);
      toast.ok(TT.pwOk);
      onClose();
    } catch (x) {
      setErr(errText(x));
      setList(detailList(x));
      setBusy(false);
    }
  };
  return (
    <Modal title={S.changePw} onClose={onClose}>
      {
        <form onSubmit={go} className="st-form">
          <PasswordField
            label={S.curPw}
            value={v.current_password}
            onChange={(e) => setV({ ...v, current_password: e.target.value })}
            autoFocus
          />
          <PasswordField
            label={S.newPw}
            value={v.new_password}
            onChange={(e) => setV({ ...v, new_password: e.target.value })}
            autoComplete="new-password"
            hint={S.pwRule}
          />
          <PasswordField
            label={S.cfPw}
            value={v.confirm_password}
            onChange={(e) => setV({ ...v, confirm_password: e.target.value })}
            autoComplete="new-password"
          />
          {err && (
            <Alert>
              {err}
              {list.length > 0 && (
                <ul>
                  {list.map((l) => (
                    <li key={l}>{l}</li>
                  ))}
                </ul>
              )}
            </Alert>
          )}
          <div className="st-btns">
            <button type="button" className="b o" onClick={onClose}>
              {S.cancel}
            </button>
            <button className="b" disabled={busy}>
              {S.save}
            </button>
          </div>
        </form>
      }
    </Modal>
  );
}

/** Component PinModal: hộp đổi PIN (khách và nhân viên đều 6 số). noPin: khách chưa có PIN thì xác nhận bằng mật khẩu */
/**
 * Tạo / đổi PIN từng bước, mỗi lúc chỉ một hàng ô:
 * PIN hiện tại (hoặc mật khẩu nếu chưa có PIN) → PIN mới → nhập lại PIN mới (đủ số thì tự gửi).
 * Mỗi bước kiểm tra với backend ngay khi nhập đủ: sai PIN hiện tại báo lỗi ở bước 1, PIN mới yếu / trùng báo ở bước 2.
 */
export function PinModal({
  len,
  noPin,
  cust,
  onClose,
  submit,
  check,
}: {
  len: 6;
  noPin?: boolean;
  /** cust: hộp của khách thì hiện quy tắc PIN của khách (không trùng ngày sinh) */ cust?: boolean;
  onClose: () => void;
  submit: (b: Record<string, string>) => Promise<unknown>;
  /** Kiểm tra ngay từng bước (POST .../pin/check): bước 1 đúng PIN/mật khẩu hiện tại, bước 2 PIN mới đạt quy tắc */
  check: (b: Record<string, string>) => Promise<unknown>;
}) {
  const S = useSet();
  const errText = useErr();
  const TT = useTT();
  const [v, setV] = useState({
    current_pin: "",
    current_password: "",
    new_pin: "",
    confirm_pin: "",
  });
  const [step, setStep] = useState(0);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // Hàm to: chuyển sang bước n và xóa lỗi cũ
  const to = (n: number) => {
    setErr("");
    setStep(n);
  };
  // Bước 1 / bước 2: hỏi backend trước khi sang bước sau
  const verify = async (b: typeof v, stepName: "current" | "new") => {
    setBusy(true);
    setErr("");
    try {
      await check({
        step: stepName,
        current_pin: b.current_pin,
        current_password: b.current_password,
        new_pin: b.new_pin,
      });
      setBusy(false);
      to(stepName === "current" ? 1 : 2);
    } catch (x) {
      setBusy(false);
      setV((o) =>
        stepName === "current"
          ? {
              ...o,
              current_pin: "",
              current_password: noPin ? o.current_password : "",
            }
          : { ...o, new_pin: "" },
      );
      setErr(errText(x));
    }
  };

  // Hàm send: gửi PIN mới lên backend
  const send = async (b: typeof v) => {
    setBusy(true);
    setErr("");
    try {
      await submit(b);
      toast.ok(noPin ? TT.pinSetOk : TT.pinOk);
      onClose();
      return;
    } catch (x) {
      const code = x instanceof ApiError ? x.code : "";
      const first = [
        "PIN_INCORRECT",
        "PIN_LOCKED",
        "CURRENT_PASSWORD_INCORRECT",
        "INVALID_CREDENTIALS",
      ].includes(code);
      setV((o) =>
        first
          ? { ...o, current_pin: "", current_password: "", confirm_pin: "" }
          : { ...o, new_pin: "", confirm_pin: "" },
      );
      setStep(first ? 0 : 1);
      setErr(errText(x));
    }
    setBusy(false);
  };
  // Hàm onConfirm: nhập lại PIN mới, đủ số thì kiểm tra trùng khớp rồi gửi
  const onConfirm = (x: string) => {
    setV((o) => ({ ...o, confirm_pin: x }));
    if (x.length < len || busy) return;
    if (x !== v.new_pin) {
      setErr(S.pinMismatch);
      setV((o) => ({ ...o, confirm_pin: "" }));
      return;
    }
    send({ ...v, confirm_pin: x });
  };

  const labels = [noPin ? S.curPw : S.curPin, S.newPin, S.cfPin];
  return (
    <Modal title={noPin ? S.setPin : S.changePin} onClose={onClose}>
      <p className="st-steps" aria-label={`${step + 1}/3 · ${labels[step]}`}>
        {[0, 1, 2].map((i) => (
          <i key={i} className={i < step ? "ok" : i === step ? "on" : ""} />
        ))}
        <span>{S.stepOf(step + 1, 3)}</span>
      </p>
      <div className="st-form st-pinstep">
        {step === 0 &&
          (noPin ? (
            <form
              className="st-form"
              onSubmit={(e) => {
                e.preventDefault();
                if (v.current_password && !busy) verify(v, "current");
              }}
            >
              <PasswordField
                label={S.curPw}
                value={v.current_password}
                onChange={(e) =>
                  setV({ ...v, current_password: e.target.value })
                }
                autoFocus
              />
              {err && <Alert>{err}</Alert>}
              <div className="st-btns">
                <button type="button" className="b o" onClick={onClose}>
                  {S.cancel}
                </button>
                <button className="b" disabled={!v.current_password || busy}>
                  {S.next}
                </button>
              </div>
            </form>
          ) : (
            <>
              <PinField
                key="cur"
                label={S.curPin}
                len={len}
                value={v.current_pin}
                onChange={(x) => {
                  const nv = { ...v, current_pin: x };
                  setV(nv);
                  if (x.length === len && !busy) verify(nv, "current");
                }}
              />
              {err && <Alert>{err}</Alert>}
              <div className="st-btns">
                <button type="button" className="b o" onClick={onClose}>
                  {S.cancel}
                </button>
              </div>
            </>
          ))}
        {step === 1 && (
          <>
            <PinField
              key="new"
              label={S.newPin}
              len={len}
              value={v.new_pin}
              hint={cust ? S.pinRuleCust : S.pinRule6}
              onChange={(x) => {
                const nv = { ...v, new_pin: x, confirm_pin: "" };
                setV(nv);
                if (x.length === len && !busy) verify(nv, "new");
              }}
            />
            {err && <Alert>{err}</Alert>}
            <div className="st-btns">
              <button
                type="button"
                className="b o"
                onClick={() => {
                  setV({ ...v, new_pin: "", current_pin: "" });
                  to(0);
                }}
              >
                {S.back}
              </button>
            </div>
          </>
        )}
        {step === 2 && (
          <>
            <PinField
              key="cf"
              label={S.cfPin}
              len={len}
              value={v.confirm_pin}
              onChange={onConfirm}
            />
            {err && <Alert>{err}</Alert>}
            <div className="st-btns">
              <button
                type="button"
                className="b o"
                disabled={busy}
                onClick={() => {
                  setV({ ...v, new_pin: "", confirm_pin: "" });
                  to(1);
                }}
              >
                {S.back}
              </button>
            </div>
          </>
        )}
      </div>
    </Modal>
  );
}

/** Component PinField: ô nhập PIN dạng ô vuông (che số), dùng chung mọi nơi nhập PIN */
export function PinField({
  label,
  len,
  value,
  onChange,
  hint,
  autoFocus = true,
}: {
  label: string;
  len: number;
  value: string;
  onChange: (v: string) => void;
  hint?: string;
  autoFocus?: boolean;
}) {
  return (
    <div className="fl st-pinf">
      <span>{label}</span>
      <OtpBoxes
        len={len}
        mask
        value={value}
        onChange={onChange}
        autoFocus={autoFocus}
        label={label}
      />
      {hint && <small className="hint">{hint}</small>}
    </div>
  );
}

/** Component ConfirmModal: hộp xác nhận bằng mật khẩu hoặc PIN */
export function ConfirmModal({
  title,
  text,
  kind,
  pinLen = 4,
  danger,
  button,
  onClose,
  submit,
}: {
  title: string;
  text: string;
  kind: "password" | "pin";
  pinLen?: number;
  danger?: boolean;
  button: string;
  onClose: () => void;
  submit: (value: string) => Promise<unknown>;
}) {
  const S = useSet();
  const errText = useErr();
  const [val, setVal] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // Hàm go: gửi mật khẩu / PIN để xác nhận
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      await submit(val);
      onClose();
    } catch (x) {
      setErr(errText(x));
      setBusy(false);
    }
  };
  return (
    <Modal title={title} onClose={onClose} danger={danger}>
      <p className="st-mt">{text}</p>
      <form onSubmit={go} className="st-form">
        {kind === "password" ? (
          <PasswordField
            label={S.curPw}
            value={val}
            onChange={(e) => setVal(e.target.value)}
            autoFocus
          />
        ) : (
          <PinField
            label={S.curPin}
            len={pinLen}
            value={val}
            onChange={setVal}
            autoFocus
          />
        )}
        {err && <Alert>{err}</Alert>}
        <div className="st-btns">
          <button type="button" className="b o" onClick={onClose}>
            {S.cancel}
          </button>
          <button
            className={"b" + (danger ? " d" : "")}
            disabled={busy || !val || (kind === "pin" && val.length < pinLen)}
          >
            {button}
          </button>
        </div>
      </form>
    </Modal>
  );
}

// Component Modal: hộp thoại dùng chung (có nút đóng)
export function Modal({
  title,
  onClose,
  danger,
  children,
}: {
  title: string;
  onClose: () => void;
  danger?: boolean;
  children: ReactNode;
}) {
  const S = useSet();
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="st-m">
        <h3 className={danger ? "dg" : ""}>
          {title}
          <button className="ib" onClick={onClose} aria-label={S.close}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        {children}
      </div>
    </div>
  );
}

// Kiểu LoginEvent: một dòng lịch sử đăng nhập
export type LoginEvent = {
  action: string;
  ip: string | null;
  device: string | null;
  created_at: string;
  detail?: unknown;
};

/** Component EventList: lịch sử đăng nhập (30 ngày), chia trang (mặc định 10 dòng, khách 8 dòng theo U-09); các dòng xếp từ trên, khung giữ chiều cao một trang đầy để đổi trang không bị giật */
export function EventList({
  items,
  size = 10,
}: {
  items: LoginEvent[] | null;
  size?: number;
}) {
  const S = useSet();
  const f = useFmt();
  const pg = usePage(items, size);
  if (!items)
    return (
      <span
        className="dv-sk"
        style={{ width: "100%", height: 160, borderRadius: 12 }}
      />
    );
  if (items.length === 0) return <div className="empty">{S.noHis}</div>;
  // Hàm tone: chọn màu theo loại sự kiện (đăng nhập được thì xanh, lỗi thì đỏ)
  const tone = (a: string) =>
    a === "LOGIN"
      ? "ok"
      : a.startsWith("LOGIN_") || a === "EMERGENCY_LOCK"
        ? "bad"
        : a === "DEVICE_BOUND" || a.endsWith("_CHANGED")
          ? "warn"
          : "";
  const ic = (a: string): IconName =>
    a === "LOGIN"
      ? "check"
      : a.startsWith("LOGIN_")
        ? "alert"
        : a.startsWith("LOGOUT")
          ? "logout"
          : a === "DEVICE_BOUND"
            ? "phone"
            : "lock";
  return (
    <>
      <PageBox multi={pg.pages > 1} className="st-ev">
        {pg.rows!.map((e, i) => (
          <div key={i}>
            <i className={tone(e.action)}>
              <Icon n={ic(e.action)} s={15} />
            </i>
            <div>
              <b>{S.ev[e.action] ?? e.action}</b>
              <small>
                {[e.device && shortUA(e.device), e.ip && "IP " + e.ip]
                  .filter(Boolean)
                  .join(" · ")}
              </small>
            </div>
            <time>{f.dt(e.created_at)}</time>
          </div>
        ))}
      </PageBox>
      {pg.pages > 1 && (
        <Pager
          page={pg.page}
          pages={pg.pages}
          onPage={pg.setPage}
          info={S.hisInfo(pg.from, pg.to, pg.total)}
        />
      )}
    </>
  );
}

/** Hàm shortUA: rút gọn chuỗi trình duyệt, ví dụ "Chrome · Windows" */
export function shortUA(ua: string | null | undefined) {
  if (!ua) return "—";
  if (!/^Mozilla\//.test(ua)) return ua.slice(0, 40);
  const b = /Edg\//.test(ua)
    ? "Edge"
    : /OPR\//.test(ua)
      ? "Opera"
      : /Chrome\//.test(ua)
        ? "Chrome"
        : /Firefox\//.test(ua)
          ? "Firefox"
          : /Safari\//.test(ua)
            ? "Safari"
            : "Trình duyệt";
  const o = /Windows/.test(ua)
    ? "Windows"
    : /Android/.test(ua)
      ? "Android"
      : /iPhone|iPad/.test(ua)
        ? "iOS"
        : /Mac OS/.test(ua)
          ? "macOS"
          : /Linux/.test(ua)
            ? "Linux"
            : "";
  return o ? `${b} · ${o}` : b;
}
