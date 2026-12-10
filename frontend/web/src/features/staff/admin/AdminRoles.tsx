"use client";
// AD-08 Vai trò và phân quyền: bật/tắt quyền cho từng vai trò, lưu cần OTP.
import { useCallback, useEffect, useState } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useT } from "@/shared/i18n";
import { useS } from "@/shared/i18n/staff";
import Icon from "@/shared/ui/Icon";
import { useErrToast } from "@/shared/ui/kit";
import ActionOtp from "@/features/staff/auth/ActionOtp";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { toast } from "@/shared/toast";

// Kiểu Perm: một quyền
type Perm = { code: string; name: string; enabled: boolean; locked: boolean };
// Kiểu Role: một vai trò và các quyền của nó
type Role = {
  code: string;
  name: string;
  editable: boolean;
  otp_on_login: boolean;
  permissions: Perm[];
};

// Component AdminRoles: trang phân quyền của Admin
export default function AdminRoles() {
  const S = useS();
  return (
    <StaffShell need={["rbac.manage"]} title={S.rl.title} sub={S.rl.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: chọn vai trò và bật / tắt quyền
function Body() {
  const R = useS().rl;
  const { t } = useT();
  const { fail } = useStaff();
  const [roles, setRoles] = useState<Role[] | null>(null);
  const [cur, setCur] = useState("TELLER");
  const [draft, setDraft] = useState<Record<string, boolean>>({});
  const [otp, setOtp] = useState(false);
  const [err, setErr] = useErrToast();

  const load = useCallback(() => {
    staffCall<Role[]>("/api/v1/admin/roles")
      .then(setRoles)
      .catch((e) => setErr(fail(e)));
  }, [fail]);
  useEffect(() => {
    load();
  }, [load]);

  const role = roles?.find((r) => r.code === cur);
  const changes = role
    ? role.permissions.filter(
        (p) => p.code in draft && draft[p.code] !== p.enabled,
      )
    : [];
  // Hàm pick: chọn vai trò khác, bỏ các thay đổi chưa lưu
  const pick = (code: string) => {
    setCur(code);
    setDraft({});
    setErr("");
  };

  return (
    <>
      {!roles ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 300, borderRadius: 18 }}
        />
      ) : (
        <>
          <div className="rtabs">
            {roles.map((r) => (
              <button
                key={r.code}
                className={cur === r.code ? "on" : ""}
                onClick={() => pick(r.code)}
              >
                <b>{t.ui.staff.roles[r.code] ?? r.name}</b>
              </button>
            ))}
          </div>
          {role && (
            <div className="pnl">
              {/* Danh sách quyền chia 2 cột cho đỡ phải cuộn */}
              <div className="perm-grid">
                {role.permissions.map((p) => {
                  const on = p.code in draft ? draft[p.code] : p.enabled;
                  const dis = !role.editable || p.locked;
                  return (
                    <div
                      key={p.code}
                      className={"perm" + (on !== p.enabled ? " dirty" : "")}
                    >
                      <div>
                        <b>{p.name}</b>
                      </div>
                      <label
                        className={"sw" + (dis ? " lk" : "")}
                        aria-label={p.name}
                        title={dis ? R.lockedPerm : undefined}
                      >
                        <input
                          type="checkbox"
                          checked={on}
                          disabled={dis}
                          onChange={(e) => {
                            setDraft({ ...draft, [p.code]: e.target.checked });
                          }}
                        />
                        <span />
                        {dis && (
                          <i className="sw-lk">
                            <Icon n="lock" s={11} />
                          </i>
                        )}
                      </label>
                    </div>
                  );
                })}
              </div>
              {role.editable && (
                <div className="savebar">
                  <span>{changes.length ? R.changed(changes.length) : ""}</span>
                  <button
                    className="b o"
                    disabled={!changes.length}
                    onClick={() => setDraft({})}
                  >
                    {R.reset}
                  </button>
                  <button
                    className="b"
                    disabled={!changes.length}
                    onClick={() => {
                      setErr("");
                      setOtp(true);
                    }}
                  >
                    {R.save}
                  </button>
                </div>
              )}
            </div>
          )}
        </>
      )}
      {otp && role && (
        <ActionOtp
          action="RBAC_UPDATE"
          onClose={() => setOtp(false)}
          onConfirm={async (code) => {
            await staffCall(`/api/v1/admin/roles/${role.code}/permissions`, {
              method: "PATCH",
              body: {
                permissions: changes.map((p) => ({
                  code: p.code,
                  enabled: draft[p.code],
                })),
                otp: code,
              },
            });
            setOtp(false);
            setDraft({});
            toast.ok(R.saved);
            load();
          }}
        />
      )}
    </>
  );
}
