"use client";
// Trang Cài đặt của nhân viên (/staff/settings): đổi mật khẩu, đổi PIN (KSV, Admin), xác thực 2 bước (GDV tự bật),
// phiên đăng nhập của tôi (đăng xuất máy khác), lịch sử đăng nhập 30 ngày, thông tin cá nhân.
import { useOrg } from "@/shared/lib/org";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useSet } from "@/shared/i18n/settings";
import {
  Alert,
  Field,
  OtpBoxes,
  PageBar,
  PasswordField,
  dmy,
  useFmt,
  usePage,
} from "@/shared/ui/kit";
import { AvatarRow } from "@/features/customer/layout/AvatarEdit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import {
  Card,
  ConfirmModal,
  EventList,
  Modal,
  PasswordModal,
  PinModal,
  Row,
  SettingsPage,
  Toggle,
  fieldErrors,
  shortUA,
  type LoginEvent,
  type Tab,
} from "@/shared/ui/settings-kit";
import { toast } from "@/shared/toast";
import { useTT } from "@/shared/i18n/toast";

// Kiểu Settings: dữ liệu trang Cài đặt
type Settings = {
  profile: Record<string, string | null>;
  security: {
    password_changed_at: string | null;
    pin_changed_at: string | null;
    has_pin: boolean;
    can_change_pin: boolean;
    mfa_enabled: boolean;
    mfa_forced: boolean;
    idle_minutes: number;
    idle_applies: boolean;
  };
};
// Kiểu Ses: một phiên đăng nhập
type Ses = {
  id: string;
  ip: string | null;
  user_agent: string | null;
  created_at: string;
  last_active_at: string;
  current: boolean;
};

const TABS: Tab[] = [
  { k: "security", icon: "lock" },
  { k: "sessions", icon: "globe" },
  { k: "history", icon: "history" },
  { k: "profile", icon: "user" },
];

// Component StaffSettings: trang Cài đặt của nhân viên
export default function StaffSettings() {
  const S = useSet();
  return (
    <StaffShell title={S.title} sub={S.subStaff}>
      <Inner />
    </StaffShell>
  );
}

// Component Inner: tải dữ liệu rồi chia thành các mục
function Inner() {
  const S = useSet();
  const { fail } = useStaff();
  const [d, setD] = useState<Settings | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => {
    staffCall<Settings>("/api/v1/auth/settings")
      .then(setD)
      .catch((e) => setErr(fail(e)));
  }, [fail]);
  useEffect(() => {
    load();
  }, [load]);
  return (
    <SettingsPage bare title={S.title} sub={S.subStaff} tabs={TABS}>
      {(tab) => (
        <>
          {err && <Alert>{err}</Alert>}
          {!d ? (
            <span
              className="dv-sk"
              style={{ width: "100%", height: 220, borderRadius: 18 }}
            />
          ) : (
            <>
              {tab === "security" && <Security d={d} reload={load} />}
              {tab === "sessions" && <Sessions />}
              {tab === "history" && <History />}
              {tab === "profile" && <Profile d={d} reload={load} />}
            </>
          )}
        </>
      )}
    </SettingsPage>
  );
}

// Component Security: đổi mật khẩu và PIN
function Security({ d, reload }: { d: Settings; reload: () => void }) {
  const TT = useTT();
  const S = useSet();
  const f = useFmt();
  const [open, setOpen] = useState<"" | "pw" | "pin" | "mfa">("");
  const sec = d.security;
  // Hàm post: tạo hàm gửi POST tới path
  const post = (path: string) => (b: Record<string, string>) =>
    staffCall(path, { method: "POST", body: b });
  return (
    <Card icon="lock" title={S.secTitle}>
      <Row
        icon="lock"
        title={S.password}
        sub={
          sec.password_changed_at
            ? S.pwChanged(f.date(sec.password_changed_at))
            : S.pwNever
        }
        right={
          <button className="b o" onClick={() => setOpen("pw")}>
            {S.changePw}
          </button>
        }
      />
      {sec.can_change_pin && (
        <Row
          icon="shield"
          title={S.pinStaff}
          sub={
            S.pinStaffSub +
            (sec.pin_changed_at
              ? " · " + S.pwChanged(f.date(sec.pin_changed_at))
              : "")
          }
          right={
            <button className="b o" onClick={() => setOpen("pin")}>
              {S.changePin}
            </button>
          }
        />
      )}
      <Row
        icon="phone"
        tone={sec.mfa_enabled ? "ok" : undefined}
        title={S.mfa}
        sub={sec.mfa_forced ? S.mfaSub + " · " + S.mfaForced : S.mfaSub}
        right={
          <Toggle
            label={S.mfa}
            on={sec.mfa_enabled}
            disabled={sec.mfa_forced}
            onChange={() => setOpen("mfa")}
          />
        }
      />
      <Row
        icon="clock"
        title={sec.idle_applies ? S.idle(sec.idle_minutes) : S.idleNone}
      />
      {open === "pw" && (
        <PasswordModal
          onClose={() => {
            setOpen("");
            reload();
          }}
          submit={post("/api/v1/auth/settings/password")}
        />
      )}
      {open === "pin" && (
        <PinModal
          len={6}
          onClose={() => {
            setOpen("");
            reload();
          }}
          submit={post("/api/v1/auth/settings/pin")}
          check={post("/api/v1/auth/settings/pin/check")}
        />
      )}
      {open === "mfa" && (
        <ConfirmModal
          title={S.mfa}
          text={S.mfaAsk(!sec.mfa_enabled)}
          kind="password"
          button={sec.mfa_enabled ? S.mfaOff : S.mfaOn}
          onClose={() => {
            setOpen("");
            reload();
          }}
          submit={async (pw) => {
            await staffCall("/api/v1/auth/settings/mfa", {
              method: "PUT",
              body: { enabled: !sec.mfa_enabled, password: pw },
            });
            toast.ok(sec.mfa_enabled ? TT.mfaOff : TT.mfaOn);
          }}
        />
      )}
    </Card>
  );
}

// Component Sessions: các phiên đang đăng nhập
function Sessions() {
  const TT = useTT();
  const S = useSet();
  const f = useFmt();
  const { fail } = useStaff();
  const [items, setItems] = useState<Ses[] | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => {
    staffCall<{ items: Ses[] }>("/api/v1/auth/settings/sessions")
      .then((r) => setItems(r.items))
      .catch((e) => setErr(fail(e)));
  }, [fail]);
  useEffect(() => {
    load();
  }, [load]);
  const pg = usePage(items, 10);
  // Hàm revoke: đăng xuất một phiên
  const revoke = async (id: string) => {
    try {
      await staffCall("/api/v1/auth/settings/sessions/" + id, {
        method: "DELETE",
      });
      toast.ok(TT.sessionOut);
      load();
    } catch (e) {
      setErr(fail(e));
    }
  };
  return (
    <Card icon="globe" title={S.sesTitle} sub={S.sesSub}>
      <Alert>{err}</Alert>
      {!items ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 120, borderRadius: 12 }}
        />
      ) : (
        pg.rows!.map((x) => (
          <Row
            key={x.id}
            icon="globe"
            tone={x.current ? "ok" : undefined}
            title={
              <>
                {shortUA(x.user_agent)}
                {x.current && (
                  <span className="st-tag" style={{ marginLeft: 8 }}>
                    {S.current}
                  </span>
                )}
              </>
            }
            sub={[
              x.ip && "IP " + x.ip,
              S.sesAt(f.dt(x.created_at)),
              S.sesActive(f.dt(x.last_active_at)),
            ]
              .filter(Boolean)
              .join(" · ")}
            right={
              !x.current && (
                <button
                  className="b o"
                  style={{ color: "var(--bad)" }}
                  onClick={() => revoke(x.id)}
                >
                  {S.revokeSes}
                </button>
              )
            }
          />
        ))
      )}
      {pg.pages > 1 && <PageBar pg={pg} />}
    </Card>
  );
}

// Component History: lịch sử đăng nhập
function History() {
  const S = useSet();
  const [items, setItems] = useState<LoginEvent[] | null>(null);
  useEffect(() => {
    staffCall<{ items: LoginEvent[] }>("/api/v1/auth/settings/login-history")
      .then((r) => setItems(r.items))
      .catch(() => setItems([]));
  }, []);
  return (
    <Card icon="history" title={S.hisTitle} sub={S.hisSub}>
      <EventList items={items} />
    </Card>
  );
}

// Component Profile: thông tin cá nhân
function Profile({ d, reload }: { d: Settings; reload: () => void }) {
  const S = useSet();
  const f = useFmt();
  const org = useOrg();
  const p = d.profile;
  const admin = p.role === "ADMIN";
  const [open, setOpen] = useState<"" | "name" | "email" | "phone">("");
  // Hàm done: đổi xong thì đóng hộp, báo và tải lại
  const done = (m: string) => {
    setOpen("");
    toast.ok(m);
    reload();
  };
  // Hàm val: hiện giá trị của một ô (vai trò, phòng ban, chi nhánh thì đổi sang tên)
  const val = (k: string) =>
    k === "role"
      ? S.role[p.role ?? ""]
      : k === "department"
        ? org.dept(p[k])
        : k === "branch"
          ? org.branch(p[k])
          : k === "created_at" || k === "last_login_at"
            ? f.dt(p[k])
            : k === "dob"
              ? dmy(p[k] ?? "")
              : p[k];
  // Hàm edit: tạo nút "Sửa" mở hộp tương ứng
  const edit = (k: "name" | "email" | "phone") => (
    <button className="b o" onClick={() => setOpen(k)}>
      {S.edit}
    </button>
  );
  return (
    <>
      <Card icon="user" title={S.pfEditTitle} sub={S.stEditSub}>
        <AvatarRow
          name={p.full_name ?? ""}
          gender={p.gender}
          logo={admin}
          call={staffCall}
          endpoint="/api/v1/auth/settings/avatar"
        />
        <Row
          icon="user"
          title={S.pf.full_name}
          sub={
            admin ? (
              p.full_name
            ) : (
              <>
                {p.full_name} · {S.nameByAdmin}
              </>
            )
          }
          right={
            admin ? (
              edit("name")
            ) : (
              <span className="st-tag mu">{S.byAdmin}</span>
            )
          }
        />
        <Row
          icon="mail"
          title={S.pf.email}
          sub={p.email || "—"}
          right={edit("email")}
        />
        <Row
          icon="call"
          title={S.pf.phone}
          sub={p.phone || "—"}
          right={edit("phone")}
        />
      </Card>
      <Card
        icon="id"
        title={S.stInfo}
        sub={admin ? S.stInfoAdmin : S.stInfoSub}
      >
        <div className="st-kv">
          {[
            "employee_code",
            "username",
            "role",
            "title",
            "department",
            "branch",
            "gender",
            "dob",
            "created_at",
            "last_login_at",
          ]
            .filter((k) => p[k])
            .map((k) => (
              <div key={k}>
                <span>{S.pf[k]}</span>
                <b>{val(k)}</b>
              </div>
            ))}
        </div>
      </Card>
      {open === "name" && (
        <NameModal
          current={p.full_name ?? ""}
          onClose={() => setOpen("")}
          onDone={() => done(S.nameDone)}
        />
      )}
      {open === "email" && (
        <ContactModal
          field="email"
          current={p.email ?? ""}
          onClose={() => setOpen("")}
          onDone={() => done(S.emDone)}
        />
      )}
      {open === "phone" && (
        <ContactModal
          field="phone"
          current={p.phone ?? ""}
          onClose={() => setOpen("")}
          onDone={() => done(S.phoneDone)}
        />
      )}
    </>
  );
}

/** Component NameModal: Admin tự đổi họ tên, xác nhận bằng mật khẩu */
function NameModal({
  current,
  onClose,
  onDone,
}: {
  current: string;
  onClose: () => void;
  onDone: () => void;
}) {
  const S = useSet();
  const { fail } = useStaff();
  const [v, setV] = useState({ full_name: current, password: "" });
  const [err, setErr] = useState("");
  const [fe, setFe] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  // Hàm go: gửi họ tên mới
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    setFe({});
    try {
      await staffCall("/api/v1/auth/settings/name", { method: "PUT", body: v });
      onDone();
    } catch (x) {
      setFe(fieldErrors(x));
      setErr(fail(x));
      setV((o) => ({ ...o, password: "" }));
    } finally {
      setBusy(false);
    }
  };
  return (
    <Modal title={S.nameTitle} onClose={onClose}>
      <form onSubmit={go} className="st-form">
        <Field
          label={S.nameNew}
          icon="user"
          value={v.full_name}
          maxLength={100}
          error={!!fe.full_name}
          hint={fe.full_name}
          onChange={(e) => setV({ ...v, full_name: e.target.value })}
          autoFocus
        />
        <PasswordField
          label={S.curPw}
          value={v.password}
          onChange={(e) => setV({ ...v, password: e.target.value })}
        />
        {err && !fe.full_name && <Alert>{err}</Alert>}
        <div className="st-btns">
          <button type="button" className="b o" onClick={onClose}>
            {S.cancel}
          </button>
          <button
            className="b"
            disabled={busy || v.full_name.trim().length < 2 || !v.password}
          >
            {S.save}
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Component ContactModal: đổi email hoặc số điện thoại, nhập giá trị mới → OTP gửi tới số đang dùng → xác nhận */
function ContactModal({
  field,
  current,
  onClose,
  onDone,
}: {
  field: "email" | "phone";
  current: string;
  onClose: () => void;
  onDone: () => void;
}) {
  const S = useSet();
  const { fail } = useStaff();
  const [value, setValue] = useState("");
  const [sent, setSent] = useState<{
    sent_to: string;
    dev_otp?: string;
  } | null>(null);
  const [otp, setOtp] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const email = field === "email";
  const ok = email
    ? /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(value.trim())
    : /^0[35789]\d{8}$/.test(value);
  // Hàm start: gửi giá trị mới để nhận OTP
  const start = async (e?: FormEvent) => {
    e?.preventDefault();
    setBusy(true);
    setErr("");
    setOtp("");
    try {
      setSent(
        await staffCall("/api/v1/auth/settings/contact/start", {
          method: "POST",
          body: { field, value: value.trim() },
        }),
      );
    } catch (x) {
      setErr(fail(x));
    } finally {
      setBusy(false);
    }
  };
  // Hàm verify: gửi OTP để xác nhận
  const verify = async (code = otp) => {
    if (code.length < 6) return;
    setBusy(true);
    setErr("");
    try {
      await staffCall("/api/v1/auth/settings/contact/verify", {
        method: "POST",
        body: { otp: code },
      });
      onDone();
    } catch (x) {
      setErr(fail(x));
      setOtp("");
    } finally {
      setBusy(false);
    }
  };
  return (
    <Modal title={email ? S.emTitle : S.phoneTitle} onClose={onClose}>
      {!sent ? (
        <form onSubmit={start} className="st-form">
          <p className="st-mt">
            {email ? S.emNow(current) : S.phoneNow(current)}
          </p>
          {email ? (
            <Field
              label={S.emNew}
              icon="mail"
              type="email"
              value={value}
              maxLength={150}
              onChange={(e) => setValue(e.target.value)}
              autoFocus
            />
          ) : (
            <Field
              label={S.phoneNew}
              icon="call"
              inputMode="numeric"
              value={value}
              maxLength={10}
              onChange={(e) => setValue(e.target.value.replace(/\D/g, ""))}
              autoFocus
            />
          )}
          {err && <Alert>{err}</Alert>}
          <div className="st-btns">
            <button type="button" className="b o" onClick={onClose}>
              {S.cancel}
            </button>
            <button className="b" disabled={busy || !ok}>
              {S.emSend}
            </button>
          </div>
        </form>
      ) : (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            verify();
          }}
          className="st-form"
        >
          <p className="st-mt">{S.ctSent(sent.sent_to)}</p>
          <OtpBoxes value={otp} onChange={setOtp} onDone={verify} label="OTP" />
          {sent.dev_otp && (
            <small className="hint" style={{ textAlign: "center" }}>
              OTP: {sent.dev_otp}
            </small>
          )}
          {err && <Alert>{err}</Alert>}
          <div className="st-btns">
            <button
              type="button"
              className="b o"
              onClick={() => start()}
              disabled={busy}
            >
              {S.emResend}
            </button>
            <button className="b" disabled={busy || otp.length < 6}>
              {S.confirm}
            </button>
          </div>
        </form>
      )}
    </Modal>
  );
}
