"use client";
// KS-10: nhật ký hoạt động của Giao dịch viên (chỉ xem). Lọc theo GDV (?staff=id), tìm theo từ khóa, chia trang 10 dòng.
import { useCallback, useEffect, useState } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useO } from "@/shared/i18n/ops";
import Icon from "@/shared/ui/Icon";
import { Pager, useFmt, useErrToast } from "@/shared/ui/kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import Select from "@/shared/ui/Select";

// Kiểu Log: một dòng nhật ký của GDV
type Log = {
  id: number;
  action: string;
  actor: string | null;
  actor_name: string | null;
  target: string | null;
  detail: Record<string, unknown> | null;
  ip: string | null;
  created_at: string;
};
// Kiểu Teller: một GDV
type Teller = { id: string; full_name: string; username: string };

// Component SupTellerLog: trang nhật ký thao tác của GDV
export default function SupTellerLog() {
  const O = useO().lg;
  return (
    <StaffShell need={["teller.monitor"]} title={O.title} sub={O.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: chọn GDV, bộ lọc và bảng nhật ký
function Body() {
  const o = useO();
  const O = o.lg;
  const f = useFmt();
  const { fail } = useStaff();
  const [tellers, setTellers] = useState<Teller[]>([]);
  const [staff, setStaff] = useState("");
  const [q, setQ] = useState("");
  const [kw, setKw] = useState("");
  const [page, setPage] = useState(1);
  const [data, setData] = useState<{ items: Log[]; total: number } | null>(
    null,
  );
  const [err, setErr] = useErrToast();
  useEffect(() => {
    setStaff(new URLSearchParams(location.search).get("staff") ?? "");
    staffCall<{ items: Teller[] }>("/api/v1/ops/tellers?days=30")
      .then((r) => setTellers(r.items))
      .catch(() => {});
  }, []);
  useEffect(() => {
    const id = setTimeout(() => {
      setKw(q.trim());
      setPage(1);
    }, 400);
    return () => clearTimeout(id);
  }, [q]);
  const load = useCallback(() => {
    setData(null);
    staffCall<{ items: Log[]; total: number }>(
      `/api/v1/ops/teller-logs?page=${page}&size=10&staff_id=${staff}&q=${encodeURIComponent(kw)}`,
    )
      .then(setData)
      .catch((e) => setErr(fail(e)));
  }, [page, staff, kw, fail]);
  useEffect(() => {
    load();
  }, [load]);
  const pages = Math.max(1, Math.ceil((data?.total ?? 0) / 10));
  // Hàm detail: tóm tắt chi tiết một dòng nhật ký
  const detail = (l: Log) => {
    const d = l.detail ?? {};
    if (l.action === "APPLICATION_REVIEW")
      return [d.code, o.mr.dec[String(d.decision)] ?? d.decision]
        .filter(Boolean)
        .join(" · ");
    if (l.action === "CUSTOMER_VIEW" || l.action === "UNLOCK_REQUEST")
      return [d.name, d.cif && "CIF " + d.cif].filter(Boolean).join(" · ");
    return "";
  };

  return (
    <div className="pnl">
      <div className="tbar">
        <label className="inp">
          <Icon n="search" s={18} />
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder={O.search}
          />
        </label>
        <Select
          value={staff}
          onChange={(e) => {
            setStaff(e.target.value);
            setPage(1);
          }}
          aria-label={O.who}
        >
          <option value="">{O.who}</option>
          {tellers.map((t) => (
            <option key={t.id} value={t.id}>
              {t.full_name} ({t.username})
            </option>
          ))}
        </Select>
      </div>
      {!data ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 260, borderRadius: 12 }}
        />
      ) : data.items.length === 0 ? (
        <div className="empty">{o.none}</div>
      ) : (
        <>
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
                {data.items.map((l) => (
                  <tr key={l.id}>
                    <td>{f.dt(l.created_at)}</td>
                    <td>
                      <b>{l.actor_name}</b>
                      <small>{l.actor}</small>
                    </td>
                    <td>{O.act[l.action] ?? l.action}</td>
                    <td>
                      {detail(l) || (
                        <span style={{ color: "var(--mu)" }}>—</span>
                      )}
                    </td>
                    <td>{l.ip ?? "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Pager
            page={page}
            pages={pages}
            onPage={setPage}
            info={O.pageInfo(
              (page - 1) * 10 + 1,
              (page - 1) * 10 + data.items.length,
              data.total,
            )}
          />
        </>
      )}
    </div>
  );
}
