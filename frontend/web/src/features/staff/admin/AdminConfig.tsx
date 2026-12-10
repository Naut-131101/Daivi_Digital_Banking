"use client";
// AD-09: cấu hình hệ thống. Sửa giá trị → Lưu → OTP của Admin → lưu và áp dụng ngay, ghi nhật ký (giá trị cũ → mới).
import { useCallback, useEffect, useState } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useO } from "@/shared/i18n/ops";
import { useFmt, useErrToast } from "@/shared/ui/kit";
import { fieldErrors } from "@/shared/ui/settings-kit";
import ActionOtp from "@/features/staff/auth/ActionOtp";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import Tabs from "@/features/staff/layout/Tabs";
import { toast } from "@/shared/toast";

// Kiểu Item: một tham số cấu hình
type Item = {
  key: string;
  value: number;
  min: number;
  max: number;
  updated_by: string | null;
  updated_at: string | null;
};
// Đợt 30/11: bỏ "mật khẩu tạm" (cố định 24 giờ) và "người nhận mới chờ 24 giờ"; thêm nhóm điểm rủi ro (KS-08)
const GROUPS: { g: "sec" | "money" | "risk"; keys: string[] }[] = [
  {
    g: "sec",
    keys: [
      "otp_ttl_seconds",
      "max_login_fails",
      "temp_lock_minutes",
      "staff_idle_minutes",
      "customer_idle_minutes",
    ],
  },
  {
    g: "money",
    keys: [
      "transfer_max_per_tx",
      "transfer_max_per_day",
      "face_required_from",
      "face_required_daily",
      "transfer_min",
    ],
  },
  {
    g: "risk",
    keys: [
      "risk_ip_new",
      "risk_ip_foreign",
      "risk_device_new",
      "risk_gps_far",
      "risk_amount_big",
      "risk_night",
      "risk_payee_new",
      "risk_login_fail",
      "risk_face_fail",
      "risk_warn_from",
      "risk_hold_from",
    ],
  },
];

// Component AdminConfig: trang tham số hệ thống của Admin
export default function AdminConfig() {
  const O = useO().cf;
  return (
    <StaffShell need={["config.manage"]} title={O.title} sub={O.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: bảng tham số và nút sửa
function Body() {
  const O = useO().cf;
  const f = useFmt();
  const { fail } = useStaff();
  const [items, setItems] = useState<Item[] | null>(null);
  // Mỗi nhóm cấu hình một tab cho gọn (số đang sửa ở tab khác vẫn được giữ lại)
  const [tab, setTab] = useState<string>(GROUPS[0].g);
  const [edit, setEdit] = useState<Record<string, string>>({});
  const [fe, setFe] = useState<Record<string, string>>({});
  const [otp, setOtp] = useState(false);
  const [err, setErr] = useErrToast();
  const load = useCallback(() => {
    staffCall<{ items: Item[] }>("/api/v1/admin/config")
      .then((r) => setItems(r.items))
      .catch((e) => setErr(fail(e)));
  }, [fail]);
  useEffect(() => {
    load();
  }, [load]);

  const byKey = Object.fromEntries((items ?? []).map((i) => [i.key, i]));
  // Hàm money: kiểm tra tham số có đơn vị là tiền không
  const money = (k: string) => O.keys[k]?.[1] === "₫";
  // Hàm num: lấy số trong chuỗi
  const num = (s: string) => Number(s.replace(/\D/g, ""));
  const changed = Object.entries(edit).filter(
    ([k, v]) => byKey[k] && num(v) !== byKey[k].value,
  );
  // Hàm save: lưu tham số mới (kèm OTP)
  const save = async (code: string) => {
    await staffCall("/api/v1/admin/config", {
      method: "PUT",
      body: {
        values: Object.fromEntries(changed.map(([k, v]) => [k, num(v)])),
        otp: code,
      },
    });
    setOtp(false);
    setEdit({});
    toast.ok(O.saved);
    load();
  };
  // Hàm start: bắt đầu sửa, chép giá trị hiện tại vào ô nhập
  const start = () => {
    setErr("");
    setFe({});
    // Kiểm tra nhanh trên máy trước khi xin OTP
    const bad: Record<string, string> = {};
    changed.forEach(([k, v]) => {
      const it = byKey[k];
      if (num(v) < it.min || num(v) > it.max)
        bad[k] = O.range(f.num(it.min), f.num(it.max));
    });
    if (Object.keys(bad).length) return setFe(bad);
    setOtp(true);
  };

  return (
    <>
      {!items ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 300, borderRadius: 18 }}
        />
      ) : (
        <>
          <Tabs
            items={GROUPS.map((g) => [g.g, O.groups[g.g]] as [string, string])}
            value={tab}
            onChange={setTab}
          />
          <div className="stk">
            {GROUPS.filter((g) => g.g === tab).map((g) => (
              <div className="pnl" key={g.g}>
                <h3>{O.groups[g.g]}</h3>
                {g.keys
                  .filter((k) => byKey[k])
                  .map((k) => {
                    const it = byKey[k];
                    const v = edit[k] ?? String(it.value);
                    const dirty = num(v) !== it.value;
                    return (
                      <div
                        className={"cf-row" + (dirty ? " dirty" : "")}
                        key={k}
                      >
                        <div className="cf-l">
                          <b>{O.keys[k]?.[0] ?? k}</b>
                          <small>
                            {fe[k] ? (
                              <span style={{ color: "var(--bad)" }}>
                                {fe[k]}
                              </span>
                            ) : (
                              O.range(f.num(it.min), f.num(it.max))
                            )}
                            {it.updated_by && it.updated_at && (
                              <> · {O.by(it.updated_by, f.dt(it.updated_at))}</>
                            )}
                          </small>
                        </div>
                        <label className={"inp cf-in" + (fe[k] ? " err" : "")}>
                          <input
                            inputMode="numeric"
                            value={money(k) ? (num(v) ? f.num(num(v)) : "") : v}
                            onChange={(e) =>
                              setEdit({
                                ...edit,
                                [k]: e.target.value
                                  .replace(/\D/g, "")
                                  .slice(0, 12),
                              })
                            }
                            aria-label={O.keys[k]?.[0]}
                          />
                          <span>{O.keys[k]?.[1]}</span>
                        </label>
                      </div>
                    );
                  })}
              </div>
            ))}
          </div>
        </>
      )}
      {changed.length > 0 && (
        <div className="cf-bar">
          <span>{O.changed(changed.length)}</span>
          <button
            className="b o"
            onClick={() => {
              setEdit({});
              setFe({});
            }}
          >
            {O.reset}
          </button>
          <button className="b" onClick={start}>
            {O.save}
          </button>
        </div>
      )}
      {otp && (
        <ActionOtp
          action="CONFIG_UPDATE"
          onClose={() => setOtp(false)}
          onConfirm={async (code) => {
            try {
              await save(code);
            } catch (e) {
              const x = fieldErrors(e);
              if (Object.keys(x).length) {
                setFe(x);
                setOtp(false);
              }
              throw e;
            }
          }}
        />
      )}
    </>
  );
}
