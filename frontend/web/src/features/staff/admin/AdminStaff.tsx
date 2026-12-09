"use client";
// AD-03 danh sách + khung chi tiết nhân viên, AD-04 tạo, AD-05 sửa, AD-06 khóa / mở khóa (lý do + OTP),
// AD-07 đặt lại mật khẩu hoặc đặt lại PIN (chốt 28/11).
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useS } from "@/shared/i18n/staff";
import Icon from "@/shared/ui/Icon";
import { Alert, Field, Pager, useFmt } from "@/shared/ui/kit";
import ActionOtp from "@/features/staff/auth/ActionOtp";
import { shortUA } from "@/shared/ui/settings-kit";
import Avatar from "@/shared/ui/Avatar";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { toast } from "@/shared/toast";
import { useOrg } from "@/shared/lib/org";

// Kiểu Row: một nhân viên trong danh sách
type Row = {
  id: string;
  username: string;
  full_name: string;
  email: string;
  phone: string;
  role: string;
  status: string;
  gender?: string | null;
  employee_code?: string | null;
  title?: string | null;
  department?: string | null;
  branch?: string | null;
  dob?: string | null;
  failed_login_count: number;
  locked_until?: string | null;
  lock_reason?: string | null;
  last_login_at: string | null;
  created_at: string;
};
// Kiểu Created: kết quả sau khi tạo nhân viên
type Created = {
  staff: Row;
  temp_password_expires_at: string;
  message: string;
  dev_temp_password?: string;
};

// Component AdminStaff: trang quản lý nhân viên của Admin
export default function AdminStaff() {
  const S = useS();
  const [create, setCreate] = useState(false);
  const [tick, setTick] = useState(0);
  return (
    <StaffShell
      need={["staff.view"]}
      title={S.st.title}
      sub={S.st.sub}
      actions={
        <button className="b s" onClick={() => setCreate(true)}>
          <Icon n="plus" s={18} />
          {S.st.create}
        </button>
      }
    >
      <Body
        create={create}
        closeCreate={() => setCreate(false)}
        tick={tick}
        bump={() => setTick((n) => n + 1)}
      />
    </StaffShell>
  );
}

// Component Body: bộ lọc và bảng nhân viên
function Body({
  create,
  closeCreate,
  tick,
  bump,
}: {
  create: boolean;
  closeCreate: () => void;
  tick: number;
  bump: () => void;
}) {
  const S = useS().st;
  const f = useFmt();
  const org = useOrg();
  const { me, fail } = useStaff();
  const [rows, setRows] = useState<Row[] | null>(null);
  const [q, setQ] = useState("");
  const [role, setRole] = useState("");
  const [status, setStatus] = useState("");
  const [pg, setPg] = useState(1);
  useEffect(() => {
    setPg(1);
  }, [q, role, status]);
  const [err, setErr] = useState("");
  const [lockFor, setLockFor] = useState<{ row: Row; unlock: boolean } | null>(
    null,
  );
  const [resetFor, setResetFor] = useState<{
    row: Row;
    kind: "pw" | "pin";
  } | null>(null);
  const [viewFor, setViewFor] = useState<Row | null>(null);
  const [editFor, setEditFor] = useState<Row | null>(null);

  const load = useCallback(() => {
    staffCall<{ items: Row[] }>("/api/v1/admin/staff")
      .then((r) => setRows(r.items))
      .catch((e) => setErr(fail(e)));
  }, [fail]);
  useEffect(() => {
    load();
  }, [load, tick]);

  const now = Date.now();
  // Hàm temp: kiểm tra nhân viên đang bị khóa tạm không
  const temp = (r: Row) =>
    !!r.locked_until && new Date(r.locked_until).getTime() > now;
  // Hàm stOf: trạng thái hiện ra (khóa hẳn, khóa tạm hoặc trạng thái gốc)
  const stOf = (r: Row) =>
    r.status === "LOCKED" ? "LOCKED" : temp(r) ? "TEMP" : r.status;
  const kw = q.trim().toLowerCase();
  const shown = rows?.filter(
    (r) =>
      (!role || r.role === role) &&
      (!status || stOf(r) === status) &&
      (!kw ||
        [r.full_name, r.username, r.email].some((v) =>
          v.toLowerCase().includes(kw),
        )),
  );
  const canLock = me.permissions.includes("staff.lock");
  const canReset = me.permissions.includes("staff.reset_password");
  const canEdit = me.permissions.includes("staff.update");
  const pages = Math.max(1, Math.ceil((shown?.length ?? 0) / 10));
  const cur = Math.min(pg, pages);
  const pageRows = shown?.slice((cur - 1) * 10, cur * 10) ?? [];
  const tone: Record<string, string> = {
    ACTIVE: "s",
    PENDING_ACTIVATE: "w",
    LOCKED: "e",
    TEMP: "e",
  };

  return (
    <>
      {err && (
        <div style={{ marginBottom: 14 }}>
          <Alert>{err}</Alert>
        </div>
      )}
      <div className="pnl">
        <div className="tbar">
          <label className="inp">
            <Icon n="search" s={18} />
            <input
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={S.search}
            />
          </label>
          <select
            value={role}
            onChange={(e) => setRole(e.target.value)}
            aria-label={S.fRole}
          >
            {Object.entries(S.role).map(([k, v]) => (
              <option key={k} value={k}>
                {v}
              </option>
            ))}
          </select>
          <select
            value={status}
            onChange={(e) => setStatus(e.target.value)}
            aria-label="status"
          >
            {Object.entries(S.status).map(([k, v]) => (
              <option key={k} value={k}>
                {v}
              </option>
            ))}
          </select>
        </div>
        {!shown ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 200, borderRadius: 12 }}
          />
        ) : shown.length === 0 ? (
          <div className="empty">{S.none}</div>
        ) : (
          <div className="scroll">
            <table className="tbl ro">
              <thead>
                <tr>
                  {S.cols.map((c, i) => (
                    <th key={i}>{c}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {pageRows.map((r) => {
                  const st = stOf(r);
                  const lockable =
                    canLock && r.role !== "ADMIN" && r.id !== me.staff.id;
                  return (
                    <tr
                      key={r.id}
                      className="sx-click"
                      onClick={() => setViewFor(r)}
                    >
                      <td>
                        <div className="sx-person">
                          <Avatar
                            gender={r.gender}
                            logo={r.role === "ADMIN"}
                            size={34}
                            alt={r.full_name}
                          />
                          <div>
                            <b>{r.full_name}</b>
                            <small>
                              {[r.employee_code, r.title, org.branch(r.branch)]
                                .filter(Boolean)
                                .join(" · ")}
                            </small>
                            <small>
                              {r.email} · {r.phone}
                            </small>
                          </div>
                        </div>
                      </td>
                      <td>{r.username}</td>
                      <td>{S.role[r.role] ?? r.role}</td>
                      <td>
                        <span className={"tag " + (tone[st] ?? "")}>
                          {S.status[st] ?? st}
                        </span>
                        {st === "TEMP" && (
                          <small>{S.tempLocked(f.dt(r.locked_until))}</small>
                        )}
                        {st === "LOCKED" && r.lock_reason && (
                          <small>{r.lock_reason}</small>
                        )}
                      </td>
                      <td>
                        {r.last_login_at ? (
                          f.dt(r.last_login_at)
                        ) : (
                          <span style={{ color: "var(--mu)" }}>{S.never}</span>
                        )}
                      </td>
                      <td
                        style={{ textAlign: "right" }}
                        onClick={(e) => e.stopPropagation()}
                      >
                        <div className="sx-acts">
                          {canEdit && r.role !== "ADMIN" && (
                            <button
                              className="b s o"
                              onClick={() => setEditFor(r)}
                            >
                              <Icon n="edit" s={16} />
                              {S.edit}
                            </button>
                          )}
                          {lockable && canReset && st !== "LOCKED" && (
                            <button
                              className="b s o"
                              title={S.resetTitle(r.username)}
                              onClick={() => {
                                setResetFor({ row: r, kind: "pw" });
                              }}
                            >
                              <Icon n="history" s={16} />
                              {S.reset}
                            </button>
                          )}
                          {lockable && canReset && st === "ACTIVE" && (
                            <button
                              className="b s o"
                              title={S.pinTitle(r.username)}
                              onClick={() => {
                                setResetFor({ row: r, kind: "pin" });
                              }}
                            >
                              <Icon n="lock" s={16} />
                              {S.resetPin}
                            </button>
                          )}
                          {lockable &&
                            (st === "LOCKED" || st === "TEMP" ? (
                              <button
                                className="b s o"
                                onClick={() => {
                                  setLockFor({ row: r, unlock: true });
                                }}
                              >
                                <Icon n="unlock" s={16} />
                                {S.unlock}
                              </button>
                            ) : (
                              <button
                                className="b s o"
                                onClick={() => {
                                  setLockFor({ row: r, unlock: false });
                                }}
                              >
                                <Icon n="lock" s={16} />
                                {S.lock}
                              </button>
                            ))}
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
        {shown && shown.length > 0 && (
          <Pager
            page={cur}
            pages={pages}
            onPage={setPg}
            info={S.pageInfo(
              (cur - 1) * 10 + 1,
              (cur - 1) * 10 + pageRows.length,
              shown.length,
            )}
          />
        )}
      </div>
      {create && (
        <CreateModal
          onClose={closeCreate}
          onDone={() => {
            bump();
          }}
        />
      )}
      {editFor && (
        <EditModal
          row={editFor}
          onClose={() => setEditFor(null)}
          onDone={() => {
            setEditFor(null);
            toast.ok(S.updated);
            load();
          }}
        />
      )}
      {resetFor && (
        <ResetModal
          row={resetFor.row}
          kind={resetFor.kind}
          onClose={() => setResetFor(null)}
          onDone={() => load()}
        />
      )}
      {viewFor && (
        <DetailModal row={viewFor} onClose={() => setViewFor(null)} />
      )}
      {lockFor && (
        <LockModal
          row={lockFor.row}
          unlock={lockFor.unlock}
          onClose={() => setLockFor(null)}
          onDone={(m) => {
            setLockFor(null);
            toast.ok(m);
            load();
          }}
        />
      )}
    </>
  );
}

// Component CreateModal: hộp tạo nhân viên mới
function CreateModal({
  onClose,
  onDone,
}: {
  onClose: () => void;
  onDone: () => void;
}) {
  const S = useS().st;
  const { fail } = useStaff();
  const f = useFmt();
  const org = useOrg();
  const [v, setV] = useState({
    full_name: "",
    email: "",
    phone: "",
    role: "TELLER",
    gender: "",
    title: "",
    department: "DVKH",
    branch: "CN_HCM",
  });
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [res, setRes] = useState<Created | null>(null);

  // Hàm submit: gửi thông tin nhân viên mới (kèm OTP)
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    setFe({});
    try {
      const r = await staffCall<Created>("/api/v1/admin/staff", {
        method: "POST",
        body: v,
      });
      setRes(r);
      onDone();
    } catch (x) {
      const d = (x as { details?: Record<string, string> }).details;
      if (d && typeof d === "object" && !("field" in d)) setFe(d);
      setErr(fail(x));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="wide">
        {res ? (
          <>
            <span
              className="ico sx-ico"
              style={{ background: "var(--okl)", color: "var(--ok)" }}
            >
              <Icon n="check" s={26} />
            </span>
            <h3 style={{ marginTop: 12 }}>{S.created}</h3>
            <p style={{ textAlign: "left" }}>{S.createdSub(res.staff.email)}</p>
            <div className="kv" style={{ marginBottom: 16 }}>
              <div>
                <span>{S.fName}</span>
                <b>{res.staff.full_name}</b>
              </div>
              <div>
                <span>{S.fRole}</span>
                <b>{S.role[res.staff.role]}</b>
              </div>
              <div>
                <span>{S.username}</span>
                <b>{res.staff.username}</b>
              </div>
              {res.dev_temp_password && (
                <div>
                  <span>{S.tempPw}</span>
                  <b style={{ color: "var(--pr)", letterSpacing: ".05em" }}>
                    {res.dev_temp_password}
                  </b>
                </div>
              )}
              {res.temp_password_expires_at && (
                <div>
                  <span>{S.expires}</span>
                  <b>{f.dt(res.temp_password_expires_at)}</b>
                </div>
              )}
            </div>
            <button className="b" onClick={onClose}>
              OK
            </button>
          </>
        ) : (
          <>
            <h3>
              {S.create}
              <button className="ib" onClick={onClose} aria-label={S.cancel}>
                <Icon n="close" s={18} />
              </button>
            </h3>
            <p style={{ textAlign: "left", margin: "6px 0 16px" }}>
              {S.createSub}
            </p>
            <form onSubmit={submit}>
              <Field
                label={S.fName}
                icon="user"
                value={v.full_name}
                onChange={(e) => setV({ ...v, full_name: e.target.value })}
                error={!!fe.full_name}
                hint={fe.full_name}
                autoFocus
              />
              <Field
                label={S.fEmail}
                icon="mail"
                type="email"
                value={v.email}
                onChange={(e) => setV({ ...v, email: e.target.value })}
                error={!!fe.email}
                hint={fe.email}
                placeholder="ten@daivi.io.vn"
              />
              <Field
                label={S.fPhone}
                icon="phone"
                inputMode="numeric"
                value={v.phone}
                onChange={(e) =>
                  setV({
                    ...v,
                    phone: e.target.value.replace(/\D/g, "").slice(0, 10),
                  })
                }
                error={!!fe.phone}
                hint={fe.phone}
                placeholder="0912345678"
              />
              <div className="fl">
                <span>{S.fGender}</span>
                <div className="sx-seg">
                  {(["Nam", "Nữ"] as const).map((g) => (
                    <label key={g} className={v.gender === g ? "on" : ""}>
                      <input
                        type="radio"
                        name="gender"
                        checked={v.gender === g}
                        onChange={() => setV({ ...v, gender: g })}
                      />
                      <Avatar gender={g} size={28} />
                      {S.genders[g]}
                    </label>
                  ))}
                </div>
                {fe.gender && (
                  <small className="hint" style={{ color: "var(--bad)" }}>
                    {fe.gender}
                  </small>
                )}
              </div>
              <div className="fl">
                <span>{S.fRole}</span>
              </div>
              <div className="rad">
                {(["TELLER", "SUPERVISOR"] as const).map((k) => (
                  <label key={k} className={v.role === k ? "on" : ""}>
                    <input
                      type="radio"
                      name="role"
                      checked={v.role === k}
                      onChange={() => setV({ ...v, role: k })}
                    />
                    <div>
                      <b>{S.role[k]}</b>
                    </div>
                  </label>
                ))}
              </div>
              <div className="sx-2" style={{ marginTop: 12 }}>
                <OrgSelect
                  label={S.fDept}
                  value={v.department}
                  opts={org.depts(v.role)}
                  onChange={(x) => setV({ ...v, department: x })}
                  error={fe.department}
                />
                <OrgSelect
                  label={S.fBranch}
                  value={v.branch}
                  opts={org.branches(v.role)}
                  onChange={(x) => setV({ ...v, branch: x })}
                  error={fe.branch}
                />
              </div>
              <Field
                label={S.fTitle}
                icon="brief"
                value={v.title}
                maxLength={60}
                placeholder={S.fTitlePh}
                onChange={(e) => setV({ ...v, title: e.target.value })}
                error={!!fe.title}
                hint={fe.title}
              />
              <Alert>{err}</Alert>
              <div
                className="row"
                style={{
                  display: "grid",
                  gridTemplateColumns: "1fr 1fr",
                  gap: 10,
                }}
              >
                <button type="button" className="b o" onClick={onClose}>
                  {S.cancel}
                </button>
                <button className="b" disabled={busy}>
                  {S.create}
                </button>
              </div>
            </form>
          </>
        )}
      </div>
    </div>
  );
}

// Component LockModal: hộp khóa / mở khóa nhân viên
function LockModal({
  row,
  unlock,
  onClose,
  onDone,
}: {
  row: Row;
  unlock: boolean;
  onClose: () => void;
  onDone: (m: string) => void;
}) {
  const S = useS().st;
  const [reason, setReason] = useState("");
  const [err, setErr] = useState("");
  const [otp, setOtp] = useState(false);

  if (otp)
    return (
      <ActionOtp
        action={unlock ? "STAFF_UNLOCK" : "STAFF_LOCK"}
        onClose={onClose}
        onConfirm={async (code) => {
          await staffCall(
            `/api/v1/admin/staff/${row.id}/${unlock ? "unlock" : "lock"}`,
            { method: "POST", body: { reason: reason.trim(), otp: code } },
          );
          onDone(unlock ? S.unlocked : S.locked);
        }}
      />
    );
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="wide">
        <h3>
          {unlock ? S.unlockTitle(row.username) : S.lockTitle(row.username)}
          <button className="ib" onClick={onClose} aria-label={S.cancel}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        <p style={{ textAlign: "left", margin: "6px 0 16px" }}>
          {unlock ? S.unlockSub : S.lockSub}
        </p>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (reason.trim().length < 5) return setErr(S.reason);
            setOtp(true);
          }}
        >
          <label className="fl">
            <span>{S.reason}</span>
            <textarea
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              placeholder={S.reasonPh}
              autoFocus
            />
          </label>
          <Alert>{err}</Alert>
          <div
            style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}
          >
            <button type="button" className="b o" onClick={onClose}>
              {S.cancel}
            </button>
            <button className={"b" + (unlock ? "" : " d")}>{S.next}</button>
          </div>
        </form>
      </div>
    </div>
  );
}

// AD-07: đặt lại mật khẩu (mật khẩu tạm 24 giờ gửi SMS, nhân viên kích hoạt lại) hoặc đặt lại PIN
// (chốt 28/11: dùng khi PIN bị khóa do sai 5 lần, nhân viên tạo PIN mới ở lần đăng nhập sau). Cả 2 cần OTP của Admin.
function ResetModal({
  row,
  kind,
  onClose,
  onDone,
}: {
  row: Row;
  kind: "pw" | "pin";
  onClose: () => void;
  onDone: () => void;
}) {
  const S = useS().st;
  const f = useFmt();
  const [step, setStep] = useState<"ask" | "otp" | "done">("ask");
  const [res, setRes] = useState<{
    message: string;
    dev_temp_password?: string;
    temp_password_expires_at?: string;
  } | null>(null);
  if (step === "otp")
    return (
      <ActionOtp
        action={kind === "pin" ? "STAFF_PIN_RESET" : "STAFF_RESET"}
        onClose={onClose}
        onConfirm={async (code) => {
          const r = await staffCall<{
            message: string;
            dev_temp_password?: string;
            temp_password_expires_at?: string;
          }>(
            `/api/v1/admin/staff/${row.id}/${kind === "pin" ? "reset-pin" : "reset-password"}`,
            { method: "POST", body: { otp: code } },
          );
          setRes(r);
          setStep("done");
          onDone();
        }}
      />
    );
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="wide">
        <h3>
          {kind === "pin"
            ? S.pinTitle(row.username)
            : S.resetTitle(row.username)}
          <button className="ib" onClick={onClose} aria-label={S.cancel}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        {step === "ask" ? (
          <>
            <p style={{ textAlign: "left", margin: "6px 0 16px" }}>
              {kind === "pin" ? S.pinSub : S.resetSub}
            </p>
            <div
              style={{
                display: "grid",
                gridTemplateColumns: "1fr 1fr",
                gap: 10,
              }}
            >
              <button className="b o" onClick={onClose}>
                {S.cancel}
              </button>
              <button className="b" onClick={() => setStep("otp")}>
                {S.next}
              </button>
            </div>
          </>
        ) : (
          res && (
            <>
              <Alert kind="s">{res.message}</Alert>
              <div className="kv" style={{ margin: "14px 0" }}>
                <div>
                  <span>{S.username}</span>
                  <b>{row.username}</b>
                </div>
                {res.dev_temp_password && (
                  <div>
                    <span>{S.tempPw}</span>
                    <b>{res.dev_temp_password}</b>
                  </div>
                )}
                <div>
                  <span>{S.expires}</span>
                  <b>{f.dt(res.temp_password_expires_at)}</b>
                </div>
              </div>
              <button className="b" onClick={onClose}>
                OK
              </button>
            </>
          )
        )}
      </div>
    </div>
  );
}

/** Component EditModal: AD-05 Admin sửa thông tin GDV/KSV. Bấm Tiếp tục thì gửi thử không kèm OTP để backend kiểm tra dữ liệu trước, hợp lệ mới hỏi OTP. */
function EditModal({
  row,
  onClose,
  onDone,
}: {
  row: Row;
  onClose: () => void;
  onDone: () => void;
}) {
  const S = useS().st;
  const { fail } = useStaff();
  const org = useOrg();
  const [v, setV] = useState({
    full_name: row.full_name,
    email: row.email,
    phone: row.phone,
    gender: row.gender ?? "",
    title: row.title ?? "",
    dob: row.dob ?? "",
  }); // không gửi phòng ban / chi nhánh nữa (AD-05)
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [otp, setOtp] = useState(false);
  const [busy, setBusy] = useState(false);
  // Hàm put: gửi thông tin đã sửa kèm mã OTP
  const put = (code: string) =>
    staffCall(`/api/v1/admin/staff/${row.id}`, {
      method: "PUT",
      body: { ...v, otp: code },
    });
  // Hàm next: bấm Tiếp tục, kiểm tra dữ liệu trước khi hỏi OTP
  const next = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    setFe({});
    try {
      await put("");
      onDone();
    } catch (x) {
      const code = (x as { code?: string }).code;
      if (code === "OTP_REQUIRED") setOtp(true);
      else {
        const d = (x as { details?: Record<string, string> }).details;
        if (d && typeof d === "object" && !("field" in d)) setFe(d);
        setErr(fail(x));
      }
    } finally {
      setBusy(false);
    }
  };
  if (otp)
    return (
      <ActionOtp
        action="STAFF_UPDATE"
        onClose={onClose}
        onConfirm={async (code) => {
          await put(code);
          onDone();
        }}
      />
    );
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="wide">
        <h3>
          {S.editTitle(row.username)}
          <button className="ib" onClick={onClose} aria-label={S.cancel}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        <p style={{ textAlign: "left", margin: "6px 0 16px" }}>{S.editSub}</p>
        <form onSubmit={next}>
          <Field
            label={S.fName}
            icon="user"
            value={v.full_name}
            maxLength={100}
            onChange={(e) => setV({ ...v, full_name: e.target.value })}
            error={!!fe.full_name}
            hint={fe.full_name}
            autoFocus
          />
          <Field
            label={S.fTitle}
            icon="brief"
            value={v.title}
            maxLength={60}
            onChange={(e) => setV({ ...v, title: e.target.value })}
            error={!!fe.title}
            hint={fe.title}
          />
          {/* Chốt 28/11 (AD-05): vai trò, phòng ban, chi nhánh chỉ chọn lúc tạo, ở đây chỉ xem */}
          <div className="kv sx-lock" style={{ margin: "0 0 14px" }}>
            <div>
              <span>{S.fRole}</span>
              <b>{S.role[row.role] ?? row.role}</b>
            </div>
            <div>
              <span>{S.fDept}</span>
              <b>{org.dept(row.department) || "—"}</b>
            </div>
            <div>
              <span>{S.fBranch}</span>
              <b>{org.branch(row.branch) || "—"}</b>
            </div>
          </div>
          <p
            className="hint"
            style={{
              margin: "-6px 0 14px",
              textAlign: "left",
              fontSize: 12.5,
              color: "var(--mu)",
            }}
          >
            <Icon n="lock" s={12} /> {S.orgLocked}
          </p>
          <div className="sx-2">
            <Field
              label={S.fEmail}
              icon="mail"
              type="email"
              value={v.email}
              onChange={(e) => setV({ ...v, email: e.target.value })}
              error={!!fe.email}
              hint={fe.email}
            />
            <Field
              label={S.fPhone}
              icon="phone"
              inputMode="numeric"
              value={v.phone}
              onChange={(e) =>
                setV({
                  ...v,
                  phone: e.target.value.replace(/\D/g, "").slice(0, 10),
                })
              }
              error={!!fe.phone}
              hint={fe.phone}
            />
          </div>
          <div className="sx-2">
            <div className="fl">
              <span>{S.fGender}</span>
              <div className="sx-seg">
                {(["Nam", "Nữ"] as const).map((g) => (
                  <label key={g} className={v.gender === g ? "on" : ""}>
                    <input
                      type="radio"
                      name="egender"
                      checked={v.gender === g}
                      onChange={() => setV({ ...v, gender: g })}
                    />
                    <Avatar gender={g} size={28} />
                    {S.genders[g]}
                  </label>
                ))}
              </div>
              {fe.gender && (
                <small className="hint" style={{ color: "var(--bad)" }}>
                  {fe.gender}
                </small>
              )}
            </div>
            <Field
              label={S.fDob}
              icon="clock"
              type="date"
              value={v.dob}
              onChange={(e) => setV({ ...v, dob: e.target.value })}
              error={!!fe.dob}
              hint={fe.dob}
            />
          </div>
          {err && !Object.keys(fe).length && <Alert>{err}</Alert>}
          <div
            style={{
              display: "grid",
              gridTemplateColumns: "1fr 1fr",
              gap: 10,
              marginTop: 6,
            }}
          >
            <button type="button" className="b o" onClick={onClose}>
              {S.cancel}
            </button>
            <button className="b" disabled={busy}>
              {S.next}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

// Component OrgSelect: ô chọn phòng ban / chi nhánh
function OrgSelect({
  label,
  value,
  opts,
  onChange,
  error,
}: {
  label: string;
  value: string;
  opts: { code: string; name: string }[];
  onChange: (v: string) => void;
  error?: string;
}) {
  return (
    <label className="fl">
      <span>{label}</span>
      <div className={"inp" + (error ? " err" : "")}>
        <Icon n="bank" s={18} />
        <select
          value={opts.some((o) => o.code === value) ? value : ""}
          onChange={(e) => onChange(e.target.value)}
        >
          <option value="" disabled>
            —
          </option>
          {opts.map((o) => (
            <option key={o.code} value={o.code}>
              {o.name}
            </option>
          ))}
        </select>
      </div>
      {error && (
        <small className="hint" style={{ color: "var(--bad)" }}>
          {error}
        </small>
      )}
    </label>
  );
}

// Kiểu Overview: khung chi tiết nhân viên (AD-03)
type Overview = {
  staff: Row;
  sessions: {
    id: string;
    ip: string | null;
    user_agent: string | null;
    created_at: string;
    last_active_at: string;
  }[];
  activities: {
    id: number;
    action: string;
    target: string | null;
    ip: string | null;
    created_at: string;
  }[];
  pin: { set: boolean; failed: number; locked: boolean };
};

// Component DetailModal: AD-03 bấm một nhân viên thì mở khung chi tiết: thông tin, phiên đang mở, 10 hoạt động gần nhất
function DetailModal({ row, onClose }: { row: Row; onClose: () => void }) {
  const S = useS().st;
  const f = useFmt();
  const org = useOrg();
  const { fail } = useStaff();
  const [d, setD] = useState<Overview | null>(null);
  const [err, setErr] = useState("");
  useEffect(() => {
    staffCall<Overview>(`/api/v1/admin/staff/${row.id}/overview`)
      .then(setD)
      .catch((e) => setErr(fail(e)));
  }, [row.id, fail]);
  const s = d?.staff ?? row;
  return (
    <div className="mdl" role="dialog" aria-modal="true" onClick={onClose}>
      <div className="wide cu-m" onClick={(e) => e.stopPropagation()}>
        <h3>
          {S.detail}
          <button className="ib" onClick={onClose} aria-label={S.cancel}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        <div className="sx-person" style={{ margin: "6px 0 14px" }}>
          <Avatar
            gender={s.gender}
            logo={s.role === "ADMIN"}
            size={44}
            alt={s.full_name}
          />
          <div style={{ display: "grid", gap: 2 }}>
            <b>{s.full_name}</b>
            <small>
              {[s.username, s.employee_code, S.role[s.role]]
                .filter(Boolean)
                .join(" · ")}
            </small>
          </div>
        </div>
        <div className="kv">
          <div>
            <span>{S.fTitle}</span>
            <b>{s.title || "—"}</b>
          </div>
          <div>
            <span>{S.fDept}</span>
            <b>{org.dept(s.department) || "—"}</b>
          </div>
          <div>
            <span>{S.fBranch}</span>
            <b>{org.branch(s.branch) || "—"}</b>
          </div>
          <div>
            <span>{S.fEmail}</span>
            <b>{s.email}</b>
          </div>
          <div>
            <span>{S.fPhone}</span>
            <b>{s.phone}</b>
          </div>
          <div>
            <span>{S.fGender}</span>
            <b>{s.gender ? (S.genders[s.gender] ?? s.gender) : "—"}</b>
          </div>
          <div>
            <span>{S.fDob}</span>
            <b>{s.dob ? f.date(s.dob) : "—"}</b>
          </div>
          <div>
            <span>{S.cols[3]}</span>
            <b>
              {S.status[s.status] ?? s.status}
              {s.lock_reason ? ` · ${s.lock_reason}` : ""}
            </b>
          </div>
          {d && s.role !== "ADMIN" && (
            <div>
              <span>PIN</span>
              <b>
                {!d.pin.set
                  ? S.pinNone
                  : d.pin.locked
                    ? S.pinLocked
                    : S.pinOk(d.pin.failed)}
              </b>
            </div>
          )}
          <div>
            <span>{S.cols[4]}</span>
            <b>{s.last_login_at ? f.dt(s.last_login_at) : S.never}</b>
          </div>
        </div>
        {err && <Alert>{err}</Alert>}
        {!d ? (
          <span
            className="dv-sk"
            style={{
              width: "100%",
              height: 160,
              borderRadius: 12,
              marginTop: 14,
            }}
          />
        ) : (
          <>
            <h4 className="cu-h4">{S.sessions(d.sessions.length)}</h4>
            {d.sessions.length === 0 ? (
              <p className="empty" style={{ padding: 10 }}>
                {S.noSessions}
              </p>
            ) : (
              <ul className="sx-mini">
                {d.sessions.map((x) => (
                  <li key={x.id}>
                    <b>{shortUA(x.user_agent)}</b>
                    <small>
                      {[
                        x.ip && "IP " + x.ip,
                        S.since(f.dt(x.created_at)),
                        S.lastActive(f.dt(x.last_active_at)),
                      ]
                        .filter(Boolean)
                        .join(" · ")}
                    </small>
                  </li>
                ))}
              </ul>
            )}
            <h4 className="cu-h4">{S.recent}</h4>
            {d.activities.length === 0 ? (
              <p className="empty" style={{ padding: 10 }}>
                {S.noActs}
              </p>
            ) : (
              <ul className="sx-mini">
                {d.activities.map((a) => (
                  <li key={a.id}>
                    <b>{a.action}</b>
                    <small>
                      {[f.dt(a.created_at), a.target, a.ip && "IP " + a.ip]
                        .filter(Boolean)
                        .join(" · ")}
                    </small>
                  </li>
                ))}
              </ul>
            )}
          </>
        )}
      </div>
    </div>
  );
}
