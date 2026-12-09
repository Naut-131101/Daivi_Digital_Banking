"use client";
// Nghiệp vụ tại quầy trong hộp chi tiết khách (GDV):
// - GD-08 ChangeForm: lập yêu cầu cập nhật thông tin, kèm ảnh chứng từ → KSV duyệt (KS-06).
// - GD-12 FaceForm: chụp khuôn mặt khách bằng camera quầy (3 ảnh liên tiếp) → lưu ngay.
import { useEffect, useRef, useState, type FormEvent } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useR } from "@/shared/i18n/req";
import Icon from "@/shared/ui/Icon";
import { Alert, Check, dmy, useFmt } from "@/shared/ui/kit";
import { fieldErrors, PinField } from "@/shared/ui/settings-kit";
import { useStaff } from "@/features/staff/layout/StaffShell";

// Kiểu FieldChange: giá trị cũ và mới của một ô
export type FieldChange = { old: string; new: string };
// Kiểu ChangeReq: một yêu cầu cập nhật thông tin khách
export type ChangeReq = {
  id: number;
  code: string;
  user_id: string;
  customer_name: string;
  cif: string;
  changes: Record<string, FieldChange>;
  doc_type: string;
  reason: string;
  status: string;
  requested_by: string;
  requested_by_id: string;
  decided_by: string | null;
  decision_note: string | null;
  created_at: string;
  decided_at: string | null;
  doc_image?: string;
};
// Kiểu FaceInfo: thông tin khuôn mặt đã đăng ký
export type FaceInfo = {
  source: string | null;
  updated_at: string | null;
  registered_by: string | null;
};
// Kiểu CounterProfile: dữ liệu hồ sơ khách ở quầy
export type CounterProfile = {
  current: Record<string, string>;
  requests: ChangeReq[];
  face: FaceInfo;
  pending: boolean;
};

const FIELDS = [
  "full_name",
  "id_number",
  "id_issue_date",
  "id_expiry",
  "address",
  "current_address",
  "phone",
  "email",
  "occupation",
];
const IDENTITY = new Set([
  "full_name",
  "id_number",
  "id_issue_date",
  "id_expiry",
  "address",
]);
const DATE = new Set(["id_issue_date", "id_expiry"]);

/** Hàm shrinkImage: thu nhỏ ảnh (cạnh dài tối đa 1600px, JPEG) để gửi lên dưới 2 MB */
export function shrinkImage(file: File, max = 1600): Promise<string> {
  return new Promise((ok, bad) => {
    const img = new Image();
    img.onload = () => {
      const k = Math.min(1, max / Math.max(img.width, img.height));
      const c = document.createElement("canvas");
      c.width = Math.round(img.width * k);
      c.height = Math.round(img.height * k);
      c.getContext("2d")!.drawImage(img, 0, 0, c.width, c.height);
      URL.revokeObjectURL(img.src);
      ok(c.toDataURL("image/jpeg", 0.85));
    };
    img.onerror = () => bad(new Error("bad image"));
    img.src = URL.createObjectURL(file);
  });
}

// Component ChangeForm: form cập nhật thông tin khách tại quầy
export function ChangeForm({
  id,
  name,
  data,
  onCancel,
  onDone,
}: {
  id: string;
  name: string;
  data: CounterProfile;
  onCancel: () => void;
  onDone: (code: string) => void;
}) {
  const R = useR();
  const C = R.ch;
  const { fail } = useStaff();
  const [on, setOn] = useState<Record<string, boolean>>({});
  const [val, setVal] = useState<Record<string, string>>({});
  const [doc, setDoc] = useState("CCCD");
  const [img, setImg] = useState("");
  const [reason, setReason] = useState("");
  const [checked, setChecked] = useState(false);
  const [pin, setPin] = useState(""); // GD-08 chốt 28/11: GDV xác nhận gửi yêu cầu bằng PIN 6 số
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);
  const picked = FIELDS.filter((f) => on[f]);
  const identity = picked.some((f) => IDENTITY.has(f));
  useEffect(() => {
    if (identity) setDoc("CCCD");
  }, [identity]);

  // Hàm send: gửi yêu cầu cập nhật lên backend
  const send = async (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    setFe({});
    if (!picked.length) return setErr(C.noneSelected);
    setBusy(true);
    try {
      const changes = Object.fromEntries(picked.map((f) => [f, val[f] ?? ""]));
      const r = await staffCall<{ code: string }>(
        `/api/v1/ops/customers/${id}/changes`,
        {
          method: "POST",
          body: {
            changes,
            doc_type: doc,
            doc_image: img,
            reason,
            id_checked: checked,
            pin,
          },
        },
      );
      onDone(r.code);
    } catch (x) {
      setFe(fieldErrors(x));
      setErr(fail(x));
    } finally {
      setBusy(false);
    }
  };
  // Hàm pick: chọn ảnh giấy tờ rồi thu nhỏ
  const pick = async (f?: File) => {
    if (f)
      try {
        setImg(await shrinkImage(f));
      } catch {
        setFe({ ...fe, doc_image: "JPG / PNG" });
      }
  };

  return (
    <form onSubmit={send} className="cu-form">
      <h4 className="cu-h4">
        {C.title} · {name}
      </h4>
      <p className="dw-note" style={{ margin: 0 }}>
        {C.sub}
      </p>
      <div className="cs-fields">
        <div className="cs-fh">
          <span>{C.pick}</span>
          <span>{C.current}</span>
          <span>{C.newVal}</span>
        </div>
        {FIELDS.map((f) => (
          <div
            key={f}
            className={"cs-f" + (on[f] ? " on" : "") + (fe[f] ? " err" : "")}
          >
            <label className="cs-l">
              <input
                type="checkbox"
                checked={!!on[f]}
                onChange={(e) => {
                  setOn({ ...on, [f]: e.target.checked });
                  if (e.target.checked && val[f] === undefined)
                    setVal({ ...val, [f]: "" });
                }}
              />
              <span>
                {R.field[f]}
                {IDENTITY.has(f) && <i title={C.identity}>CCCD</i>}
              </span>
            </label>
            <span className="cs-cur" title={data.current[f]}>
              {(DATE.has(f) ? dmy(data.current[f]) : data.current[f]) || "—"}
            </span>
            <div>
              <div className={"inp" + (fe[f] ? " err" : "")}>
                <input
                  disabled={!on[f]}
                  type={DATE.has(f) ? "date" : "text"}
                  inputMode={
                    f === "phone" || f === "id_number" ? "numeric" : undefined
                  }
                  value={val[f] ?? ""}
                  maxLength={f === "phone" ? 10 : f === "id_number" ? 12 : 300}
                  onChange={(e) =>
                    setVal({
                      ...val,
                      [f]:
                        f === "phone" || f === "id_number"
                          ? e.target.value.replace(/\D/g, "")
                          : e.target.value,
                    })
                  }
                />
              </div>
              {fe[f] && (
                <small className="hint" style={{ color: "var(--bad)" }}>
                  {fe[f]}
                </small>
              )}
            </div>
          </div>
        ))}
      </div>
      {on.phone && (
        <p className="dw-note" style={{ margin: 0 }}>
          <Icon n="alert" s={13} /> {C.phoneNote}
        </p>
      )}
      {fe.changes && (
        <small className="hint" style={{ color: "var(--bad)" }}>
          {fe.changes}
        </small>
      )}
      <div className="sx-2">
        <div className="fl">
          <span>{C.docType}</span>
          <div className="cs-docs">
            {Object.keys(R.doc).map((k) => (
              <label
                key={k}
                className={
                  (doc === k ? "on" : "") +
                  (identity && k !== "CCCD" ? " off" : "")
                }
              >
                <input
                  type="radio"
                  name="doc"
                  checked={doc === k}
                  disabled={identity && k !== "CCCD"}
                  onChange={() => setDoc(k)}
                />
                {R.doc[k]}
              </label>
            ))}
          </div>
          {fe.doc_type && (
            <small className="hint" style={{ color: "var(--bad)" }}>
              {fe.doc_type}
            </small>
          )}
        </div>
        <div className="fl">
          <span>{C.docImg}</span>
          <input
            ref={fileRef}
            type="file"
            accept="image/jpeg,image/png"
            capture="environment"
            hidden
            onChange={(e) => pick(e.target.files?.[0])}
          />
          <button
            type="button"
            className={"cs-img" + (fe.doc_image ? " err" : "")}
            onClick={() => fileRef.current?.click()}
          >
            {img ? (
              <img src={img} alt="" />
            ) : (
              <>
                <Icon n="id" s={22} />
                <span>{C.docPick}</span>
              </>
            )}
          </button>
          {img && (
            <button
              type="button"
              className="lnk"
              onClick={() => fileRef.current?.click()}
            >
              {C.docChange}
            </button>
          )}
          {fe.doc_image && (
            <small className="hint" style={{ color: "var(--bad)" }}>
              {fe.doc_image}
            </small>
          )}
        </div>
      </div>
      <label className="fl">
        <span>{C.reason}</span>
        <textarea
          value={reason}
          maxLength={300}
          onChange={(e) => setReason(e.target.value)}
          placeholder={C.reasonPh}
        />
        {fe.reason && (
          <small className="hint" style={{ color: "var(--bad)" }}>
            {fe.reason}
          </small>
        )}
      </label>
      <Check checked={checked} onChange={setChecked}>
        {C.idCheck}
      </Check>
      {fe.id_checked && (
        <small className="hint" style={{ color: "var(--bad)" }}>
          {fe.id_checked}
        </small>
      )}
      <PinField
        label={C.pin}
        len={6}
        value={pin}
        onChange={setPin}
        autoFocus={false}
      />
      {err && !Object.keys(fe).length && <Alert>{err}</Alert>}
      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}>
        <button type="button" className="b o" onClick={onCancel}>
          {R.cancel}
        </button>
        <button className="b" disabled={busy}>
          {C.submit}
        </button>
      </div>
    </form>
  );
}

/** Component ChangeHistory: danh sách yêu cầu cập nhật của một khách (trong hộp chi tiết khách) */
export function ChangeHistory({
  items,
  onWithdraw,
}: {
  items: ChangeReq[];
  onWithdraw?: (r: ChangeReq) => void;
}) {
  const R = useR();
  const f = useFmt();
  const { me } = useStaff();
  if (!items.length) return null;
  return (
    <>
      <h4 className="cu-h4">{R.ch.history}</h4>
      <div className="cu-ul">
        {items.map((r) => (
          <div key={r.id}>
            <span
              className={
                "tag " +
                (r.status === "APPROVED"
                  ? "s"
                  : r.status === "REJECTED"
                    ? "e"
                    : r.status === "PENDING"
                      ? "w"
                      : "")
              }
            >
              {R.rst[r.status]}
            </span>
            <div style={{ flex: 1 }}>
              <b>
                {r.code} ·{" "}
                {Object.keys(r.changes)
                  .map((k) => R.field[k])
                  .join(", ")}
              </b>
              <small>
                {R.ap.by(r.requested_by, f.dt(r.created_at))}
                {r.decided_by && r.decided_at && (
                  <> · {R.ap.decided(r.decided_by, f.dt(r.decided_at))}</>
                )}
                {r.decision_note && <> · “{r.decision_note}”</>}
              </small>
            </div>
            {onWithdraw &&
              r.status === "PENDING" &&
              r.requested_by_id === me.staff.id && (
                <button className="b s o" onClick={() => onWithdraw(r)}>
                  {R.ch.withdraw}
                </button>
              )}
          </div>
        ))}
      </div>
    </>
  );
}

// Component FaceForm: chụp lại khuôn mặt khách bằng webcam
export function FaceForm({
  id,
  name,
  face,
  onCancel,
  onDone,
}: {
  id: string;
  name: string;
  face: FaceInfo;
  onCancel: () => void;
  onDone: () => void;
}) {
  const R = useR();
  const F = R.fc;
  const f = useFmt();
  const { fail } = useStaff();
  const video = useRef<HTMLVideoElement>(null);
  const stream = useRef<MediaStream | null>(null);
  const [live, setLive] = useState(false);
  const [frames, setFrames] = useState<string[]>([]);
  const [shooting, setShooting] = useState(false);
  const [checked, setChecked] = useState(false);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  // Hàm stop: tắt webcam
  const stop = () => {
    stream.current?.getTracks().forEach((t) => t.stop());
    stream.current = null;
    setLive(false);
  };
  useEffect(() => stop, []);
  // Hàm start: bật webcam
  const start = async () => {
    setErr("");
    setFrames([]);
    try {
      const s = await navigator.mediaDevices.getUserMedia({
        video: { width: 640, height: 480, facingMode: "user" },
      });
      stream.current = s;
      if (video.current) {
        video.current.srcObject = s;
        await video.current.play();
      }
      setLive(true);
    } catch {
      setErr(F.noCam);
    }
  };
  // Hàm grab: chụp một khung hình từ webcam
  const grab = () => {
    const v = video.current!;
    const c = document.createElement("canvas");
    c.width = v.videoWidth || 640;
    c.height = v.videoHeight || 480;
    c.getContext("2d")!.drawImage(v, 0, 0, c.width, c.height);
    return c.toDataURL("image/jpeg", 0.9);
  };
  // GD-12 (chốt 28/11): khách làm theo hướng dẫn nhìn thẳng → quay trái → quay phải, mỗi tư thế GDV bấm chụp một ảnh
  const POSES = ["STRAIGHT", "LEFT", "RIGHT"] as const;
  // Hàm shoot: chụp ảnh cho tư thế hiện tại, đủ 3 tư thế thì tắt webcam
  const shoot = async () => {
    setShooting(true);
    await new Promise((r) => setTimeout(r, 300)); // chờ khách giữ yên tư thế một chút
    const out = [...frames, grab()];
    setFrames(out);
    setShooting(false);
    if (out.length === 3) stop();
  };
  // Hàm save: gửi ảnh khuôn mặt mới lên backend
  const save = async () => {
    setBusy(true);
    setErr("");
    try {
      await staffCall(`/api/v1/ops/customers/${id}/face`, {
        method: "POST",
        body: { frames, poses: POSES, id_checked: checked },
      });
      onDone();
    } catch (x) {
      setErr(fail(x));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="cu-form">
      <h4 className="cu-h4">
        {F.title} · {name}
      </h4>
      <p className="dw-note" style={{ margin: 0 }}>
        {F.sub}
      </p>
      <div className="kv">
        <div>
          <span>{F.now}</span>
          <b>
            {face.source ? (
              <>
                {F.src[face.source] ?? face.source}
                {face.updated_at && (
                  <small
                    style={{
                      display: "block",
                      color: "var(--mu)",
                      fontWeight: 400,
                    }}
                  >
                    {F.by(face.registered_by ?? "", f.dt(face.updated_at))}
                  </small>
                )}
              </>
            ) : (
              F.none
            )}
          </b>
        </div>
      </div>
      <div className="fc-cam">
        <video
          ref={video}
          muted
          playsInline
          style={{ display: live ? "block" : "none" }}
        />
        {!live && frames.length > 0 && <img src={frames[0]} alt="" />}
        {!live && !frames.length && (
          <button type="button" className="fc-start" onClick={start}>
            <Icon n="face" s={40} />
            <span>{F.start}</span>
          </button>
        )}
        {live && <i className="fc-oval" aria-hidden="true" />}
        {live && (
          <b className="fc-pose">
            {F.pose[POSES[frames.length]]} ({frames.length + 1}/3)
          </b>
        )}
      </div>
      {frames.length > 0 && (
        <div className="fc-thumbs">
          {frames.map((x, i) => (
            <figure key={i} style={{ margin: 0 }}>
              <img src={x} alt="" />
              <figcaption
                style={{
                  fontSize: 12,
                  color: "var(--mu)",
                  textAlign: "center",
                }}
              >
                {F.pose[POSES[i]]}
              </figcaption>
            </figure>
          ))}
        </div>
      )}
      <Check checked={checked} onChange={setChecked}>
        {F.idCheck}
      </Check>
      {err && <Alert>{err}</Alert>}
      <div
        style={{
          display: "grid",
          gridTemplateColumns:
            !live && frames.length ? "1fr 1fr 1.4fr" : "1fr 1fr",
          gap: 10,
        }}
      >
        <button
          type="button"
          className="b o"
          onClick={() => {
            stop();
            onCancel();
          }}
        >
          {R.cancel}
        </button>
        {live ? (
          <button
            type="button"
            className="b"
            disabled={shooting}
            onClick={shoot}
          >
            <Icon n="face" s={18} />
            {shooting ? F.shooting : F.shootPose(F.pose[POSES[frames.length]])}
          </button>
        ) : frames.length ? (
          <>
            <button type="button" className="b o" onClick={start}>
              {F.again}
            </button>
            <button
              type="button"
              className="b"
              disabled={busy || !checked}
              onClick={save}
            >
              {F.save}
            </button>
          </>
        ) : (
          <button type="button" className="b" onClick={start}>
            {F.start}
          </button>
        )}
      </div>
    </div>
  );
}
