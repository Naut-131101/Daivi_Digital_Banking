"use client";
// AD-11: Admin xem nhân viên đang đăng nhập và buộc đăng xuất một phiên. Tự tải lại mỗi 30 giây.
// Chốt 28/11: buộc đăng xuất phải nhập lý do (5–250 ký tự), nhân viên bị đăng xuất thấy lý do ở trang đăng nhập.
import { useCallback, useEffect, useState } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useO } from "@/shared/i18n/ops";
import Icon from "@/shared/ui/Icon";
import Avatar from "@/shared/ui/Avatar";
import { Alert, PageBar, PageBox, useFmt, usePage } from "@/shared/ui/kit";
import { shortUA } from "@/shared/ui/settings-kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { toast } from "@/shared/toast";

// Kiểu Ses: một phiên đăng nhập của nhân viên
type Ses = {
  id: string;
  username: string;
  full_name: string;
  role: string;
  gender: string | null;
  ip: string | null;
  user_agent: string | null;
  created_at: string;
  last_active_at: string;
  current: boolean;
};

// Component AdminSessions: trang phiên đăng nhập của nhân viên
export default function AdminSessions() {
  const O = useO().ss;
  return (
    <StaffShell need={["session.manage"]} title={O.title} sub={O.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: danh sách phiên và nút đăng xuất từ xa
function Body() {
  const o = useO();
  const O = o.ss;
  const f = useFmt();
  const { fail } = useStaff();
  const [rows, setRows] = useState<Ses[] | null>(null);
  const [ask, setAsk] = useState<Ses | null>(null);
  const [why, setWhy] = useState("");
  const [err, setErr] = useState("");
  const pg = usePage(rows);
  const load = useCallback(() => {
    staffCall<{ items: Ses[] }>("/api/v1/admin/sessions")
      .then((r) => setRows(r.items))
      .catch((e) => setErr(fail(e)));
  }, [fail]);
  useEffect(() => {
    load();
    const id = setInterval(load, 30000);
    return () => clearInterval(id);
  }, [load]);
  // Hàm kick: buộc phiên đang chọn đăng xuất
  const kick = async () => {
    if (!ask) return;
    try {
      await staffCall("/api/v1/admin/sessions/" + ask.id, {
        method: "DELETE",
        body: { reason: why },
      });
      toast.ok(O.done);
      load();
    } catch (e) {
      setErr(fail(e));
    }
    setAsk(null);
    setWhy("");
  };
  return (
    <>
      {err && (
        <div style={{ marginBottom: 14 }}>
          <Alert>{err}</Alert>
        </div>
      )}
      <div className="pnl">
        <h3>{rows ? O.count(rows.length) : "…"}</h3>
        {!rows ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 200, borderRadius: 12 }}
          />
        ) : rows.length === 0 ? (
          <div className="empty">{O.none}</div>
        ) : (
          <>
            <PageBox multi={pg.pages > 1}>
              <div className="scroll">
                <table className="tbl ro">
                  <thead>
                    <tr>
                      {O.cols.map((c, i) => (
                        <th key={i}>{c}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {pg.rows!.map((r) => (
                      <tr key={r.id}>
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
                                {r.username} · {o.role[r.role] ?? r.role}
                              </small>
                            </div>
                          </div>
                        </td>
                        <td>
                          {shortUA(r.user_agent)}
                          <small>{r.ip ? "IP " + r.ip : ""}</small>
                        </td>
                        <td>{f.dt(r.created_at)}</td>
                        <td>{f.dt(r.last_active_at)}</td>
                        <td style={{ textAlign: "right" }}>
                          {r.current ? (
                            <span className="tag s">{O.you}</span>
                          ) : (
                            <button
                              className="b s o"
                              style={{ color: "var(--bad)" }}
                              onClick={() => {
                                setAsk(r);
                              }}
                            >
                              <Icon n="logout" s={16} />
                              {O.kick}
                            </button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </PageBox>
            <PageBar pg={pg} />
          </>
        )}
      </div>
      {ask && (
        <div className="mdl" role="dialog" aria-modal="true">
          <div>
            <div
              className="ico"
              style={{ background: "var(--badl)", color: "var(--bad)" }}
            >
              <Icon n="logout" s={22} />
            </div>
            <h3>{O.kick}</h3>
            <p>{O.ask(ask.full_name)}</p>
            <label
              className="fl"
              style={{ textAlign: "left", marginBottom: 14 }}
            >
              <span>{O.why}</span>
              <textarea
                value={why}
                maxLength={250}
                onChange={(e) => setWhy(e.target.value)}
                placeholder={O.whyPh}
                autoFocus
              />
            </label>
            <div className="row">
              <button
                className="b o"
                onClick={() => {
                  setAsk(null);
                  setWhy("");
                }}
              >
                {o.cancel}
              </button>
              <button
                className="b d"
                disabled={why.trim().length < 5}
                onClick={kick}
              >
                {O.kick}
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
