"use client";
// Trang Cài đặt của khách (/settings): bảo mật (mật khẩu, PIN, khuôn mặt), thiết bị và phiên, lịch sử đăng nhập 30 ngày,
// bật / tắt thông báo, hạn mức chuyển tiền, thông tin cá nhân (tự đổi email, nơi ở, nghề nghiệp, tên đăng nhập), khóa khẩn cấp.
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useCustomer } from "@/shared/auth/customer";
import { useSet } from "@/shared/i18n/settings";
import {
  Alert,
  Field,
  OtpBoxes,
  PasswordField,
  QrImage,
  dmy,
  mmss,
  useCountdown,
  useErr,
  useFmt,
} from "@/shared/ui/kit";
import { useC4 } from "@/shared/i18n/cust4";
import { useTr } from "@/shared/i18n/transfer";
import { AvatarRow } from "@/features/customer/layout/AvatarEdit";
import CustomerShell from "@/features/customer/layout/CustomerShell";
import {
  Card,
  ConfirmModal,
  EventList,
  Modal,
  PasswordModal,
  PinField,
  PinModal,
  Row,
  SettingsPage,
  Toggle,
  fieldErrors,
  type LoginEvent,
  type Tab,
} from "@/shared/ui/settings-kit";
import { toast } from "@/shared/toast";
import { useTT } from "@/shared/i18n/toast";
import { useC3 } from "@/shared/i18n/cust3";

// Kiểu Settings: dữ liệu trang Cài đặt backend trả về
type Settings = {
  profile: Record<string, string | null>;
  security: {
    password_changed_at: string | null;
    has_pin: boolean;
    pin_updated_at: string | null;
    face_registered: boolean;
    face_source: string | null;
    face_required_from: number;
  };
  notify: { balance: boolean; news: boolean };
  limits: {
    per_tx: number;
    per_day: number;
    max_per_tx: number;
    max_per_day: number;
    custom: boolean;
  };
  editable?: { username_changed: boolean };
};
// Kiểu Device: một thiết bị của khách
type Device = {
  id: string;
  kind: "APP" | "BROWSER";
  name: string;
  trusted_until: string | null;
  last_seen_at: string;
  current: boolean;
  sessions: number;
  ip?: string | null;
};

const TABS: Tab[] = [
  { k: "security", icon: "lock" },
  { k: "devices", icon: "phone" },
  { k: "history", icon: "history" },
  { k: "notify", icon: "bell" },
  { k: "limits", icon: "sliders" },
  { k: "profile", icon: "user" },
  { k: "lock", icon: "alert", danger: true },
];

// Component CustomerSettingsPage: trang Cài đặt (bọc trong khung trang khách)
export default function CustomerSettingsPage() {
  return (
    <CustomerShell>
      <Inner />
    </CustomerShell>
  );
}

// Component Inner: nội dung trang Cài đặt, tải dữ liệu rồi chia thành các khối
function Inner() {
  const S = useSet();
  const { call } = useCustomer();
  const errText = useErr();
  const [data, setData] = useState<Settings | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => {
    call<Settings>("/api/v1/customer/settings")
      .then(setData)
      .catch((e) => setErr(errText(e)));
  }, [call, errText]);
  useEffect(() => {
    load();
  }, [load]);

  return (
    <SettingsPage title={S.title} sub={S.sub} tabs={TABS}>
      {(tab) => (
        <>
          {err && <Alert>{err}</Alert>}
          {!data ? (
            <span
              className="dv-sk"
              style={{ width: "100%", height: 220, borderRadius: 18 }}
            />
          ) : (
            <>
              {tab === "security" && <Security d={data} reload={load} />}
              {tab === "devices" && <Devices />}
              {tab === "history" && <History />}
              {tab === "notify" && <Notify d={data} />}
              {tab === "limits" && <Limits d={data} reload={load} />}
              {tab === "profile" && <Profile d={data} reload={load} />}
              {tab === "lock" && <EmergencyLock />}
            </>
          )}
        </>
      )}
    </SettingsPage>
  );
}

// Component Security: khối bảo mật (đổi mật khẩu, đổi PIN, khuôn mặt)
function Security({ d, reload }: { d: Settings; reload: () => void }) {
  const S = useSet();
  const f = useFmt();
  const { call } = useCustomer();
  const [open, setOpen] = useState<"" | "pw" | "pin" | "fpin">("");
  const P = useC3().fpin;
  const sec = d.security;
  const src =
    sec.face_source === "VNEID"
      ? "VNeID"
      : sec.face_source === "COUNTER"
        ? "quầy giao dịch"
        : "eKYC";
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
      <Row
        icon="shield"
        title={S.pin}
        sub={sec.has_pin ? S.pinSub : S.pinNone}
        right={
          <div className="st-btns" style={{ margin: 0 }}>
            {sec.has_pin && (
              <button className="b o" onClick={() => setOpen("fpin")}>
                {P.link}
              </button>
            )}
            <button className="b o" onClick={() => setOpen("pin")}>
              {sec.has_pin ? S.changePin : S.setPin}
            </button>
          </div>
        }
      />
      <Row
        icon="face"
        tone={sec.face_registered ? "ok" : undefined}
        title={S.face}
        sub={
          <>
            {sec.face_registered ? S.faceOn(src) : S.faceOff}.{" "}
            {S.faceRule(f.money(sec.face_required_from))}
          </>
        }
        right={
          <span className={"st-tag" + (sec.face_registered ? "" : " mu")}>
            {sec.face_registered ? S.faceOnTag : S.faceOff}
          </span>
        }
      />
      {open === "pw" && (
        <PasswordModal
          onClose={() => {
            setOpen("");
            reload();
          }}
          submit={(b) =>
            call("/api/v1/customer/settings/password", {
              method: "POST",
              body: b,
            })
          }
        />
      )}
      {open === "pin" && (
        <PinModal
          len={6}
          cust
          noPin={!sec.has_pin}
          onClose={() => {
            setOpen("");
            reload();
          }}
          submit={(b) =>
            call("/api/v1/customer/settings/pin", { method: "POST", body: b })
          }
          check={(b) =>
            call("/api/v1/customer/settings/pin/check", {
              method: "POST",
              body: b,
            })
          }
        />
      )}
      {open === "fpin" && (
        <ForgotPinModal
          onClose={() => {
            setOpen("");
            reload();
          }}
        />
      )}
      <Biometric />
    </Card>
  );
}

/** Component ForgotPinModal: U-10 quên mã PIN, nhập mật khẩu → OTP qua SMS → PIN mới (mở luôn PIN đang bị khóa) */
function ForgotPinModal({ onClose }: { onClose: () => void }) {
  const P = useC3().fpin;
  const S = useSet();
  const { call } = useCustomer();
  const errText = useErr();
  const [pw, setPw] = useState("");
  const [sent, setSent] = useState<{ phone: string; dev_otp?: string } | null>(
    null,
  );
  const [otp, setOtp] = useState("");
  const [pin, setPin] = useState("");
  const [pin2, setPin2] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // Hàm run: chạy một việc gọi API, hiện đang xử lý và báo lỗi nếu có
  const run = async (fn: () => Promise<void>) => {
    setBusy(true);
    setErr("");
    try {
      await fn();
    } catch (x) {
      setErr(errText(x));
    } finally {
      setBusy(false);
    }
  };
  // Hàm start: kiểm tra mật khẩu và gửi OTP
  const start = (e: FormEvent) => {
    e.preventDefault();
    run(async () => {
      setSent(
        await call("/api/v1/customer/settings/pin/forgot/start", {
          method: "POST",
          body: { password: pw },
        }),
      );
    });
  };
  // Hàm save: gửi OTP và PIN mới
  const save = (e: FormEvent) => {
    e.preventDefault();
    run(async () => {
      await call("/api/v1/customer/settings/pin/forgot/reset", {
        method: "POST",
        body: { otp, new_pin: pin, confirm_pin: pin2 },
      });
      toast.ok(P.done);
      onClose();
    });
  };
  return (
    <Modal title={P.title} onClose={onClose}>
      {!sent ? (
        <form onSubmit={start} className="st-form">
          <p className="st-mt">{P.s1}</p>
          <PasswordField
            label={P.password}
            value={pw}
            onChange={(e) => setPw(e.target.value)}
            autoFocus
          />
          {err && <Alert>{err}</Alert>}
          <div className="st-btns">
            <button type="button" className="b o" onClick={onClose}>
              {S.cancel}
            </button>
            <button className="b" disabled={busy || !pw}>
              {P.sendOtp}
            </button>
          </div>
        </form>
      ) : (
        <form onSubmit={save} className="st-form">
          <p className="st-mt">{P.s2(sent.phone)}</p>
          <div className="fl st-pinf">
            <span>{P.otp}</span>
            <OtpBoxes value={otp} onChange={setOtp} label={P.otp} />
          </div>
          {sent.dev_otp && (
            <p className="dev">
              OTP: <b>{sent.dev_otp}</b>
            </p>
          )}
          <PinField
            label={P.newPin}
            len={6}
            value={pin}
            onChange={setPin}
            autoFocus={false}
          />
          <PinField
            label={P.confirmPin}
            len={6}
            value={pin2}
            onChange={setPin2}
            autoFocus={false}
            hint={P.rule}
          />
          {err && <Alert>{err}</Alert>}
          <div className="st-btns">
            <button type="button" className="b o" onClick={onClose}>
              {S.cancel}
            </button>
            <button
              className="b"
              disabled={
                busy || otp.length < 6 || pin.length < 4 || pin2.length < 4
              }
            >
              {P.save}
            </button>
          </div>
        </form>
      )}
    </Modal>
  );
}

/** Component Biometric: U-11 trạng thái đăng nhập sinh trắc học (bật trên app, web chỉ xem và tắt được) */
function Biometric() {
  const B = useC3().bio;
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  type Bio = {
    id: number;
    device_name: string;
    enabled_at: string;
    last_used_at: string | null;
  };
  const [items, setItems] = useState<Bio[] | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => {
    call<{ items: Bio[] }>("/api/v1/customer/settings/biometric")
      .then((r) => setItems(r.items))
      .catch((e) => setErr(errText(e)));
  }, [call, errText]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm off: tắt sinh trắc học trên một máy
  const off = async (id: number) => {
    try {
      await call(`/api/v1/customer/settings/biometric/${id}`, {
        method: "DELETE",
      });
      toast.ok(B.offOk);
      load();
    } catch (e) {
      setErr(errText(e));
    }
  };
  return (
    <>
      <Row
        icon="face"
        tone={items?.length ? "ok" : undefined}
        title={B.title}
        sub={
          <>
            {items?.length ? B.on(items.length) : B.none}. {B.sub}
          </>
        }
        right={
          !items?.length ? (
            <span className="st-tag mu">{B.appOnly}</span>
          ) : undefined
        }
      />
      {items?.map((b) => (
        <Row
          key={b.id}
          icon="phone"
          title={b.device_name}
          sub={`${B.since(f.date(b.enabled_at))} · ${b.last_used_at ? B.used(f.dt(b.last_used_at)) : B.never}`}
          right={
            <button className="b o" onClick={() => off(b.id)}>
              {B.off}
            </button>
          }
        />
      ))}
      {err && <Alert>{err}</Alert>}
    </>
  );
}

// Component Devices: danh sách thiết bị và phiên đang đăng nhập
function Devices() {
  const TT = useTT();
  const S = useSet();
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const [items, setItems] = useState<Device[] | null>(null);
  const [ask, setAsk] = useState<Device | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => {
    call<{ items: Device[] }>("/api/v1/customer/settings/devices")
      .then((r) => setItems(r.items))
      .catch((e) => setErr(errText(e)));
  }, [call, errText]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm revoke: gỡ thiết bị / đăng xuất trình duyệt đang chọn
  const revoke = async () => {
    if (!ask) return;
    try {
      await call("/api/v1/customer/settings/devices/" + ask.id, {
        method: "DELETE",
      });
      setAsk(null);
      toast.ok(TT.deviceOut);
      load();
    } catch (e) {
      setErr(errText(e));
      setAsk(null);
    }
  };
  return (
    <Card icon="phone" title={S.devTitle} sub={S.devSub}>
      <Alert>{err}</Alert>
      {!items ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 120, borderRadius: 12 }}
        />
      ) : (
        items
          .filter((x, i, all) => {
            // Cùng tên với thiết bị đang dùng (cùng máy, cùng trình duyệt, chỉ khác địa chỉ mở trang) thì gộp thành 1 dòng, không có nút đăng xuất
            const same =
              !x.current &&
              x.kind === "BROWSER" &&
              all.some((c) => c.current && c.name === x.name);
            return (
              !same ||
              all.findIndex(
                (y) => !y.current && y.kind === "BROWSER" && y.name === x.name,
              ) === i
            );
          })
          .map((x) => {
            const same =
              !x.current &&
              x.kind === "BROWSER" &&
              items.some((c) => c.current && c.name === x.name);
            return (
              <Row
                key={x.id}
                icon={x.kind === "APP" ? "phone" : "globe"}
                tone={x.current ? "ok" : undefined}
                title={
                  <>
                    {x.name}
                    {x.current && (
                      <span className="st-tag" style={{ marginLeft: 8 }}>
                        {S.current}
                      </span>
                    )}
                  </>
                }
                sub={
                  same
                    ? S.sameDev
                    : [
                        x.kind === "APP" ? S.app : S.browser,
                        S.lastSeen(f.dt(x.last_seen_at)),
                        x.ip && "IP " + x.ip,
                        x.trusted_until && S.trusted(f.date(x.trusted_until)),
                      ]
                        .filter(Boolean)
                        .join(" · ")
                }
                right={
                  !x.current &&
                  !same && (
                    <button
                      className="b o"
                      style={{ color: "var(--bad)" }}
                      onClick={() => setAsk(x)}
                    >
                      {x.kind === "APP" ? S.revokeApp : S.revokeWeb}
                    </button>
                  )
                }
              />
            );
          })
      )}
      {items && items.filter((x) => !x.current).length === 0 && (
        <p className="st-cs">{S.noDev}</p>
      )}
      {ask && (
        <div className="mdl" role="dialog" aria-modal="true">
          <div>
            <h3>{ask.kind === "APP" ? S.revokeApp : S.revokeWeb}</h3>
            <p>
              {ask.kind === "APP"
                ? S.revokeAppAsk(ask.name)
                : S.revokeAsk(ask.name)}
            </p>
            <div className="row">
              <button className="b o" onClick={() => setAsk(null)}>
                {S.cancel}
              </button>
              <button className="b d" onClick={revoke}>
                {S.confirm}
              </button>
            </div>
          </div>
        </div>
      )}
    </Card>
  );
}

// Component History: lịch sử đăng nhập 30 ngày
function History() {
  const S = useSet();
  const { call } = useCustomer();
  const [items, setItems] = useState<LoginEvent[] | null>(null);
  useEffect(() => {
    call<{ items: LoginEvent[] }>("/api/v1/customer/settings/login-history")
      .then((r) => setItems(r.items))
      .catch(() => setItems([]));
  }, [call]);
  return (
    <Card icon="history" title={S.hisTitle} sub={S.hisSub}>
      <EventList items={items} size={8} />
    </Card>
  );
}

// Component Notify: bật / tắt các loại thông báo
function Notify({ d }: { d: Settings }) {
  const S = useSet();
  const { call } = useCustomer();
  const errText = useErr();
  const [v, setV] = useState(d.notify);
  const [err, setErr] = useState("");
  // Hàm save: lưu cài đặt thông báo ngay khi bấm
  const save = async (next: typeof v) => {
    const old = v;
    setV(next);
    setErr("");
    try {
      await call("/api/v1/customer/settings/notifications", {
        method: "PUT",
        body: next,
      });
      d.notify = next;
      toast.ok(S.saved);
    } catch (e) {
      setV(old);
      setErr(errText(e));
    }
  };
  return (
    <Card icon="bell" title={S.ntTitle}>
      <Row
        icon="coins"
        title={S.ntBalance}
        sub={S.ntBalanceSub}
        right={
          <Toggle
            label={S.ntBalance}
            on={v.balance}
            onChange={(b) => save({ ...v, balance: b })}
          />
        }
      />
      <Row
        icon="shield"
        title={S.ntSec}
        sub={S.ntSecSub}
        right={<Toggle label={S.ntSec} on disabled />}
      />
      <Row
        icon="spark"
        title={S.ntNews}
        sub={S.ntNewsSub}
        right={
          <Toggle
            label={S.ntNews}
            on={v.news}
            onChange={(b) => save({ ...v, news: b })}
          />
        }
      />
      <Alert>{err}</Alert>
    </Card>
  );
}

// Component Limits: đặt hạn mức chuyển tiền mỗi lần và mỗi ngày
function Limits({ d, reload }: { d: Settings; reload: () => void }) {
  const S = useSet();
  const C4 = useC4().lim;
  const f = useFmt();
  const { call } = useCustomer();
  const L = d.limits;
  const [tx, setTx] = useState(String(L.per_tx));
  const [day, setDay] = useState(String(L.per_day));
  const [fe, setFe] = useState<Record<string, string>>({});
  const [ask, setAsk] = useState(false);
  const [face, setFace] = useState(false); // đang hiện hộp quét khuôn mặt (U-36 tăng hạn mức)
  const [faceId, setFaceId] = useState(0); // phiếu khuôn mặt đã khớp
  // Hàm num: lấy số trong chuỗi (bỏ dấu chấm, chữ)
  const num = (s: string) => Number(s.replace(/\D/g, "")) || 0;
  // Hàm show: hiện số có dấu chấm ngăn cách
  const show = (s: string) => (num(s) ? f.num(num(s)) : "");
  // Tăng hạn mức (mỗi lần hoặc mỗi ngày) thì phải quét khuôn mặt trước rồi mới nhập PIN; giảm thì chỉ cần PIN
  const raise = num(tx) > L.per_tx || num(day) > L.per_day;
  // Hàm submit: lưu hạn mức, xác nhận bằng PIN hoặc mật khẩu (tăng thì gửi kèm phiếu khuôn mặt)
  const submit = async (secret: string) => {
    setFe({});
    try {
      await call("/api/v1/customer/settings/limits", {
        method: "PUT",
        body: {
          per_tx: num(tx),
          per_day: num(day),
          ...(raise ? { face_check_id: faceId } : {}),
          ...(d.security.has_pin ? { pin: secret } : { password: secret }),
        },
      });
      toast.ok(S.limDone);
      setFaceId(0);
      reload();
    } catch (e) {
      setFe(fieldErrors(e));
      throw e;
    }
  };
  // Hàm save: bấm Lưu → tăng thì mở hộp khuôn mặt, giảm thì hỏi PIN luôn
  const save = () => {
    setFe({});
    if (raise && !faceId) setFace(true);
    else setAsk(true);
  };
  return (
    <Card icon="sliders" title={S.limTitle} sub={S.limSub}>
      <div className="st-lim">
        <label className="fl">
          <span>{S.perTx}</span>
          <div className={"inp" + (fe.per_tx ? " err" : "")}>
            <input
              inputMode="numeric"
              value={show(tx)}
              onChange={(e) => {
                setTx(e.target.value);
                setFaceId(0);
              }}
            />
            <b style={{ color: "var(--mu)" }}>₫</b>
          </div>
          <small
            className="hint"
            style={fe.per_tx ? { color: "var(--bad)" } : undefined}
          >
            {fe.per_tx ?? S.maxBank(f.money(L.max_per_tx))}
          </small>
        </label>
        <label className="fl">
          <span>{S.perDay}</span>
          <div className={"inp" + (fe.per_day ? " err" : "")}>
            <input
              inputMode="numeric"
              value={show(day)}
              onChange={(e) => {
                setDay(e.target.value);
                setFaceId(0);
              }}
            />
            <b style={{ color: "var(--mu)" }}>₫</b>
          </div>
          <small
            className="hint"
            style={fe.per_day ? { color: "var(--bad)" } : undefined}
          >
            {fe.per_day ?? S.maxBank(f.money(L.max_per_day))}
          </small>
        </label>
      </div>
      <p className="st-cs">{S.limNote}</p>
      {raise && <Alert kind="i">{C4.raiseNote}</Alert>}
      <div
        style={{ display: "flex", justifyContent: "flex-end", marginTop: 10 }}
      >
        <button className="b" style={{ width: "auto" }} onClick={save}>
          {S.limSave}
        </button>
      </div>
      {face && (
        <LimitFace
          body={{ per_tx: num(tx), per_day: num(day) }}
          onClose={() => setFace(false)}
          onOk={(id) => {
            setFaceId(id);
            setFace(false);
            setAsk(true);
          }}
          onErr={(m) => {
            setFace(false);
            setFe(m);
          }}
        />
      )}
      {ask && (
        <ConfirmModal
          title={S.limSave}
          text={d.security.has_pin ? S.limAskPin : S.limAskPw}
          kind={d.security.has_pin ? "pin" : "password"}
          pinLen={6}
          button={S.confirm}
          onClose={() => setAsk(false)}
          submit={submit}
        />
      )}
    </Card>
  );
}

// Component LimitFace (U-36): hiện QR cho app DAIVI quét khuôn mặt, hỏi trạng thái mỗi 2 giây, khớp thì báo onOk
function LimitFace({
  body,
  onClose,
  onOk,
  onErr,
}: {
  body: { per_tx: number; per_day: number };
  onClose: () => void;
  onOk: (id: number) => void;
  onErr: (fe: Record<string, string>) => void;
}) {
  const TR = useTr();
  const errText = useErr();
  const { call } = useCustomer();
  const [q, setQ] = useState<{
    id: number;
    qr: string;
    exp: number;
    key: number;
  } | null>(null);
  const [err, setErr] = useState("");
  const left = useCountdown(q?.exp ?? 0, q?.key ?? 0);
  // Hàm start: tạo phiếu khuôn mặt mới (lần đầu và khi bấm Tạo mã mới)
  const start = useCallback(async () => {
    setErr("");
    try {
      const r = await call<{
        check_id: number;
        qr: string;
        expires_in: number;
      }>("/api/v1/customer/settings/limits/face", { method: "POST", body });
      setQ({ id: r.check_id, qr: r.qr, exp: r.expires_in, key: Date.now() });
    } catch (e) {
      const m = fieldErrors(e);
      if (Object.keys(m).length) onErr(m);
      else setErr(errText(e));
    }
  }, [call, body.per_tx, body.per_day]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    start();
  }, [start]);
  // Hỏi trạng thái mỗi 2 giây cho tới khi app báo khuôn mặt khớp
  useEffect(() => {
    if (!q) return;
    const id = setInterval(() => {
      call<{ ok: boolean }>(`/api/v1/customer/settings/limits/face/${q.id}`)
        .then((r) => {
          if (r.ok) onOk(q.id);
        })
        .catch(() => {});
    }, 2000);
    return () => clearInterval(id);
  }, [q, call, onOk]);
  return (
    <Modal title={TR.faceTitle} onClose={onClose}>
      <p className="st-mt">{TR.faceSub}</p>
      {q && (
        <div style={{ display: "grid", justifyItems: "center", gap: 8 }}>
          <QrImage text={q.qr} dim={left === 0} label={TR.faceTitle} />
          {left > 0 ? (
            <p className="st-cs">
              {TR.faceWait} · {TR.faceExp} <b>{mmss(left)}</b>
            </p>
          ) : (
            <button className="b o s" onClick={start}>
              {TR.faceNew}
            </button>
          )}
        </div>
      )}
      {err && <Alert>{err}</Alert>}
    </Modal>
  );
}

// Component Profile: thông tin cá nhân (khóa không sửa được) và các nút đổi
function Profile({ d, reload }: { d: Settings; reload: () => void }) {
  const S = useSet();
  const { call } = useCustomer();
  const p = d.profile;
  const [open, setOpen] = useState<"" | "home" | "email" | "user">("");
  // Hàm done: đổi xong thì đóng hộp, báo thành công và tải lại dữ liệu
  const done = (m: string) => {
    setOpen("");
    toast.ok(m);
    reload();
  };
  const once = d.editable?.username_changed;
  const fixed = [
    "full_name",
    "cif",
    "dob",
    "gender",
    "id_number",
    "phone",
    "address",
    "branch",
  ];
  // Hàm edit: tạo nút "Sửa" mở hộp tương ứng
  const edit = (k: "home" | "email" | "user") => (
    <button className="b o" onClick={() => setOpen(k)}>
      {S.edit}
    </button>
  );
  return (
    <>
      <Card icon="user" title={S.pfEditTitle} sub={S.pfEditSub}>
        <AvatarRow name={p.full_name || ""} gender={p.gender} call={call} />
        <Row
          icon="mail"
          title={S.pf.email}
          sub={p.email || "—"}
          right={edit("email")}
        />
        <Row
          icon="home"
          title={S.pf.current_address}
          sub={p.current_address || S.pfSameAddr}
          right={edit("home")}
        />
        <Row
          icon="brief"
          title={S.pf.occupation}
          sub={p.occupation || "—"}
          right={edit("home")}
        />
        <Row
          icon="user"
          title={S.pf.username}
          sub={
            <>
              {p.username} · {once ? S.userOnceDone : S.userOnce}
            </>
          }
          right={
            once ? (
              <span className="st-tag mu">{S.userLocked}</span>
            ) : (
              edit("user")
            )
          }
        />
      </Card>
      <Card icon="id" title={S.pfTitle} sub={S.pfNote}>
        <div className="st-kv">
          {fixed
            .filter((k) => p[k])
            .map((k) => (
              <div key={k}>
                <span>{S.pf[k]}</span>
                <b>{k === "dob" ? dmy(p[k]) : p[k]}</b>
              </div>
            ))}
        </div>
      </Card>
      {open === "home" && (
        <HomeModal
          d={d}
          onClose={() => setOpen("")}
          onDone={() => done(S.pfDone)}
        />
      )}
      {open === "email" && (
        <EmailModal
          current={p.email || ""}
          onClose={() => setOpen("")}
          onDone={() => done(S.emDone)}
        />
      )}
      {open === "user" && (
        <UserModal
          current={p.username || ""}
          onClose={() => setOpen("")}
          onDone={(u) => done(S.userDone(u))}
        />
      )}
    </>
  );
}

/** Component HomeModal: đổi nơi ở hiện tại + nghề nghiệp, xác nhận bằng PIN (chưa có PIN thì bằng mật khẩu) */
function HomeModal({
  d,
  onClose,
  onDone,
}: {
  d: Settings;
  onClose: () => void;
  onDone: () => void;
}) {
  const S = useSet();
  const { call } = useCustomer();
  const errText = useErr();
  const pin = d.security.has_pin;
  const [v, setV] = useState({
    current_address: d.profile.current_address || "",
    occupation: d.profile.occupation || "",
    secret: "",
  });
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // Hàm go: gửi thông tin mới lên backend
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    setFe({});
    try {
      await call("/api/v1/customer/settings/profile", {
        method: "PUT",
        body: {
          current_address: v.current_address,
          occupation: v.occupation,
          ...(pin ? { pin: v.secret } : { password: v.secret }),
        },
      });
      onDone();
    } catch (x) {
      setFe(fieldErrors(x));
      setErr(errText(x));
      setV((o) => ({ ...o, secret: "" }));
    } finally {
      setBusy(false);
    }
  };
  return (
    <Modal title={S.pfHomeTitle} onClose={onClose}>
      <form onSubmit={go} className="st-form">
        <Field
          label={S.pf.current_address}
          icon="home"
          value={v.current_address}
          maxLength={300}
          error={!!fe.current_address}
          hint={fe.current_address}
          onChange={(e) => setV({ ...v, current_address: e.target.value })}
          autoFocus
          placeholder={S.pfAddrPh}
        />
        <Field
          label={S.pf.occupation}
          icon="brief"
          value={v.occupation}
          maxLength={100}
          error={!!fe.occupation}
          hint={fe.occupation}
          onChange={(e) => setV({ ...v, occupation: e.target.value })}
        />
        {pin ? (
          <PinField
            label={S.curPin}
            len={6}
            value={v.secret}
            onChange={(x) => setV({ ...v, secret: x })}
            autoFocus={false}
          />
        ) : (
          <PasswordField
            label={S.curPw}
            value={v.secret}
            onChange={(e) => setV({ ...v, secret: e.target.value })}
          />
        )}
        {err && !Object.keys(fe).length && <Alert>{err}</Alert>}
        <div className="st-btns">
          <button type="button" className="b o" onClick={onClose}>
            {S.cancel}
          </button>
          <button
            className="b"
            disabled={busy || !v.secret || (pin && v.secret.length < 4)}
          >
            {S.save}
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Component EmailModal: đổi email, nhập email mới → OTP gửi về SĐT đã đăng ký → xác nhận */
function EmailModal({
  current,
  onClose,
  onDone,
}: {
  current: string;
  onClose: () => void;
  onDone: () => void;
}) {
  const S = useSet();
  const { call } = useCustomer();
  const errText = useErr();
  const [email, setEmail] = useState("");
  const [sent, setSent] = useState<{
    sent_to: string;
    expires_in: number;
    dev_otp?: string;
  } | null>(null);
  const [otp, setOtp] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // Hàm start: gửi email mới để nhận OTP
  const start = async (e?: FormEvent) => {
    e?.preventDefault();
    setBusy(true);
    setErr("");
    setOtp("");
    try {
      setSent(
        await call("/api/v1/customer/settings/email/start", {
          method: "POST",
          body: { email },
        }),
      );
    } catch (x) {
      setErr(errText(x));
    } finally {
      setBusy(false);
    }
  };
  // Hàm verify: gửi OTP để xác nhận email mới
  const verify = async (code = otp) => {
    if (code.length < 6) return;
    setBusy(true);
    setErr("");
    try {
      await call("/api/v1/customer/settings/email/verify", {
        method: "POST",
        body: { email, otp: code },
      });
      onDone();
    } catch (x) {
      setErr(errText(x));
      setOtp("");
    } finally {
      setBusy(false);
    }
  };
  return (
    <Modal title={S.emTitle} onClose={onClose}>
      {!sent ? (
        <form onSubmit={start} className="st-form">
          <p className="st-mt">{S.emNow(current)}</p>
          <Field
            label={S.emNew}
            icon="mail"
            type="email"
            value={email}
            maxLength={150}
            onChange={(e) => setEmail(e.target.value)}
            autoFocus
          />
          {err && <Alert>{err}</Alert>}
          <div className="st-btns">
            <button type="button" className="b o" onClick={onClose}>
              {S.cancel}
            </button>
            <button className="b" disabled={busy || !email.includes("@")}>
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
          <p className="st-mt">{S.emSent(sent.sent_to)}</p>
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

/** Component UserModal: đổi tên đăng nhập (chỉ được 1 lần), xác nhận bằng mật khẩu */
function UserModal({
  current,
  onClose,
  onDone,
}: {
  current: string;
  onClose: () => void;
  onDone: (u: string) => void;
}) {
  const S = useSet();
  const { call } = useCustomer();
  const errText = useErr();
  const [v, setV] = useState({ username: "", password: "" });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // Hàm go: gửi tên đăng nhập mới và mật khẩu
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      const r = await call<{ username: string }>(
        "/api/v1/customer/settings/username",
        { method: "POST", body: v },
      );
      onDone(r.username);
    } catch (x) {
      setErr(errText(x));
    } finally {
      setBusy(false);
    }
  };
  return (
    <Modal title={S.userTitle} onClose={onClose}>
      <form onSubmit={go} className="st-form">
        <Alert kind="w">{S.userWarn(current)}</Alert>
        <Field
          label={S.userNew}
          icon="user"
          value={v.username}
          maxLength={20}
          autoComplete="off"
          hint={S.userRule}
          onChange={(e) =>
            setV({
              ...v,
              username: e.target.value.toLowerCase().replace(/\s/g, ""),
            })
          }
          autoFocus
        />
        <PasswordField
          label={S.curPw}
          value={v.password}
          onChange={(e) => setV({ ...v, password: e.target.value })}
        />
        {err && <Alert>{err}</Alert>}
        <div className="st-btns">
          <button type="button" className="b o" onClick={onClose}>
            {S.cancel}
          </button>
          <button
            className="b"
            disabled={busy || v.username.length < 6 || !v.password}
          >
            {S.save}
          </button>
        </div>
      </form>
    </Modal>
  );
}

// Component EmergencyLock: khách tự khóa khẩn cấp tài khoản
function EmergencyLock() {
  const S = useSet();
  const { call, end } = useCustomer();
  const [ask, setAsk] = useState(false);
  return (
    <section className="pnl st-card st-danger">
      <h3 style={{ color: "var(--bad)" }}>{S.lkTitle}</h3>
      <p className="st-cs">{S.lkSub}</p>
      <div className="st-steps">{S.lkHow}</div>
      <button className="b d" onClick={() => setAsk(true)}>
        {S.lkBtn}
      </button>
      {ask && (
        <ConfirmModal
          danger
          title={S.lkTitle}
          text={S.lkAsk}
          kind="password"
          button={S.lkBtn}
          onClose={() => setAsk(false)}
          submit={async (pw) => {
            await call("/api/v1/customer/settings/emergency-lock", {
              method: "POST",
              body: { password: pw },
            });
            end("locked");
          }}
        />
      )}
    </section>
  );
}
