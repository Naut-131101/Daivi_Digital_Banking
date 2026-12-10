"use client";
// Hồ sơ tôi đã xử lý: GDV xem hồ sơ mình đã thẩm định (và KSV đã duyệt / từ chối ra sao), KSV xem hồ sơ mình đã phê duyệt.
// Chia trang 10 hồ sơ, gọi GET /ops/my-reviews. Bấm mã hồ sơ mở trang hồ sơ (?id=).
// Chốt 28/11 (GD-16, KS-14): gồm mọi loại hồ sơ (mở tài khoản, vay, thẻ, đóng TK, cập nhật thông tin, mở khóa, quốc tế),
// lọc thêm theo loại hồ sơ và khoảng ngày.
import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { staffCall } from "@/shared/auth/staff";
import { useO } from "@/shared/i18n/ops";
import { Pager, useFmt, useErrToast } from "@/shared/ui/kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import Select from "@/shared/ui/Select";

// Kiểu Item: một hồ sơ mình đã xử lý
type Item = {
  kind: string;
  application_id: string;
  code: string | null;
  full_name: string | null;
  method: string | null;
  decision: string;
  note: string | null;
  decided_at: string;
  status: string;
  next_by: string | null;
  next_decision: string | null;
  next_note: string | null;
};

// Component OpsMyReviews: trang hồ sơ đã xử lý
export default function OpsMyReviews() {
  const O = useO().mr;
  return (
    <StaffShell need={["review.history"]} title={O.title} sub={O.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: danh sách hồ sơ
function Body() {
  const o = useO();
  const O = o.mr;
  const f = useFmt();
  const { me, fail } = useStaff();
  const [dec, setDec] = useState("");
  const [page, setPage] = useState(1);
  const [kind, setKind] = useState("");
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [data, setData] = useState<{ items: Item[]; total: number } | null>(
    null,
  );
  const [err, setErr] = useErrToast();
  const load = useCallback(() => {
    setData(null);
    setErr("");
    const qs = new URLSearchParams({
      page: String(page),
      size: "10",
      decision: dec,
      kind,
      from,
      to,
    });
    staffCall<{ items: Item[]; total: number }>(`/api/v1/ops/my-reviews?${qs}`)
      .then(setData)
      .catch((e) => {
        setErr(fail(e));
        setData({ items: [], total: 0 });
      });
  }, [page, dec, kind, from, to, fail]);
  useEffect(() => {
    load();
  }, [load]);
  const sup = me.staff.role === "SUPERVISOR";
  const filters = Object.entries(O.filters).filter(
    ([k]) =>
      !k ||
      (sup
        ? ["APPROVE", "DENY"].includes(k)
        : !["APPROVE", "DENY"].includes(k)),
  );
  // Hàm linkOf: mỗi loại hồ sơ mở ở trang tương ứng
  const linkOf = (x: Item) =>
    x.kind === "APPLICATION"
      ? `${page2}?id=${x.application_id}`
      : x.kind === "CHANGE"
        ? "/staff/profile-changes"
        : x.kind === "UNLOCK"
          ? "/staff/unlocks"
          : sup
            ? "/staff/product-approvals"
            : "/staff/product-counter";
  const page2 = sup ? "/staff/approvals" : "/staff/applications";
  // Hàm tone: chọn màu theo kết quả
  const tone = (s: string) =>
    s === "APPROVED" || s === "APPROVE" || s === "PROPOSE_APPROVE"
      ? "s"
      : s === "REJECTED" || s === "REJECT" || s === "DENY"
        ? "e"
        : "w";
  const pages = Math.max(1, Math.ceil((data?.total ?? 0) / 10));

  return (
    <div className="pnl">
      {/* Tab bên trái, bộ lọc loại hồ sơ / ngày bên phải, chung 1 hàng */}
      <div className="row-lr">
        <div className="flt" style={{ margin: 0 }}>
          {filters.map(([k, v]) => (
            <button
              key={k}
              className={dec === k ? "on" : ""}
              onClick={() => {
                setDec(k);
                setPage(1);
              }}
            >
              {v}
            </button>
          ))}
        </div>
        <div className="tbar" style={{ margin: 0 }}>
          <Select
            value={kind}
            onChange={(e) => {
              setKind(e.target.value);
              setPage(1);
            }}
            aria-label={O.kindL}
          >
            {Object.entries(O.kinds).map(([k, v]) => (
              <option key={k} value={k}>
                {v}
              </option>
            ))}
          </Select>
          <label className="rp-d">
            {O.from}
            <input
              type="date"
              value={from}
              max={to || undefined}
              onChange={(e) => {
                setFrom(e.target.value);
                setPage(1);
              }}
            />
          </label>
          <label className="rp-d">
            {O.to}
            <input
              type="date"
              value={to}
              min={from || undefined}
              onChange={(e) => {
                setTo(e.target.value);
                setPage(1);
              }}
            />
          </label>
        </div>
      </div>
      {!data ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 220, borderRadius: 12 }}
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
                {data.items.map((x) => (
                  <tr
                    key={x.kind + x.application_id + x.decision + x.decided_at}
                  >
                    <td>
                      <Link href={linkOf(x)} className="lk">
                        {x.code ?? "—"}
                      </Link>
                      <small>
                        {O.kinds[x.kind] ?? x.kind} · {x.full_name}
                        {x.kind === "APPLICATION"
                          ? ` · ${x.method === "VNEID" ? "VNeID" : "eKYC"}`
                          : ""}
                      </small>
                    </td>
                    <td>
                      <span className={"tag " + tone(x.decision)}>
                        {O.dec[x.decision] ?? x.decision}
                      </span>
                      {x.note && <small>“{x.note}”</small>}
                    </td>
                    <td>{f.dt(x.decided_at)}</td>
                    <td>
                      <span className={"tag " + tone(x.status)}>
                        {O.st[x.status] ?? x.status}
                      </span>
                    </td>
                    <td>
                      {x.next_decision ? (
                        <>
                          <span className={"tag " + tone(x.next_decision)}>
                            {O.dec[x.next_decision] ?? x.next_decision}
                          </span>
                          <small>
                            {x.next_by}
                            {x.next_note && <> · “{x.next_note}”</>}
                          </small>
                        </>
                      ) : (
                        <span style={{ color: "var(--mu)" }}>
                          {x.status === "APPROVED" || x.status === "REJECTED"
                            ? "—"
                            : O.waiting}
                        </span>
                      )}
                    </td>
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
