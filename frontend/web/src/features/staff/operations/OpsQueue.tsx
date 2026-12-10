"use client";
// KS-03: hàng chờ phê duyệt của KSV. Gom hồ sơ mở tài khoản chờ duyệt, yêu cầu mở khóa, yêu cầu cập nhật thông tin.
// Lọc theo loại, tìm theo mã / tên khách, sắp chờ lâu nhất trước; bấm Xử lý để sang đúng trang duyệt.
import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { staffCall } from "@/shared/auth/staff";
import { useR } from "@/shared/i18n/req";
import { useP } from "@/shared/i18n/prod";
import Icon, { type IconName } from "@/shared/ui/Icon";
import { PageBar, PageBox, srvPg, useFmt, useErrToast } from "@/shared/ui/kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import Select from "@/shared/ui/Select";

// Kiểu Item: một việc đang chờ duyệt
type Item = {
  kind: string;
  id: string;
  code: string;
  customer: string;
  summary: string;
  requested_by: string;
  created_at: string;
  locked_by?: string;
}; // KS-03 chốt 28/11: "tên|id" của KSV đang mở hồ sơ
// Kiểu Res: kết quả hàng chờ
type Res = {
  items: Item[];
  total: number;
  counts: Record<string, number>;
  all: number;
};

const KIND_ICON: Record<string, IconName> = {
  APPLICATION: "bill",
  UNLOCK: "unlock",
  CHANGE: "edit",
  ADJUST: "calc",
  LOAN: "loan",
  CARD: "card",
  CLOSE: "lock",
  INTL: "globe",
  HOLD: "shield",
  ACCOUNT: "bank",
}; // chốt 28/11 thêm giao dịch tạm giữ (KS-08) và mở thêm tài khoản
const HREF: Record<string, (id: string) => string> = {
  APPLICATION: (id) => "/staff/approvals?id=" + id,
  UNLOCK: () => "/staff/unlocks",
  CHANGE: (id) => "/staff/profile-changes?id=" + id,
  ADJUST: (id) => "/staff/adjustments?id=" + id,
  LOAN: (id) => "/staff/product-approvals?id=" + id,
  CARD: (id) => "/staff/product-approvals?id=" + id,
  CLOSE: (id) => "/staff/product-approvals?id=" + id,
  INTL: (id) => "/staff/product-approvals?id=" + id,
  ACCOUNT: (id) => "/staff/product-approvals?id=" + id,
  HOLD: () => "/staff/supervision/alerts",
};

// Component OpsQueue: trang hàng chờ duyệt
export default function OpsQueue() {
  const Q = useR().q;
  return (
    <StaffShell need={["approval.view"]} title={Q.title} sub={Q.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: bộ lọc và danh sách việc chờ
function Body() {
  const R = useR();
  const Q = R.q;
  const P = useP();
  const f = useFmt();
  const router = useRouter();
  const { me, fail } = useStaff();
  const [kind, setKind] = useState("");
  const [sort, setSort] = useState("old");
  const [q, setQ] = useState("");
  const [kw, setKw] = useState("");
  const [page, setPage] = useState(1);
  const [d, setD] = useState<Res | null>(null);
  const [err, setErr] = useErrToast();
  useEffect(() => {
    const t = setTimeout(() => {
      setKw(q.trim());
      setPage(1);
    }, 300);
    return () => clearTimeout(t);
  }, [q]);
  const load = useCallback(() => {
    staffCall<Res>(
      `/api/v1/ops/approvals?kind=${kind}&sort=${sort}&q=${encodeURIComponent(kw)}&page=${page}&size=10`,
    )
      .then(setD)
      .catch((e) => setErr(fail(e)));
  }, [kind, sort, kw, page, fail]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm hours: đã chờ bao nhiêu giờ
  const hours = (t: string) => (Date.now() - new Date(t).getTime()) / 36e5;
  // Hàm summary: tóm tắt nội dung việc chờ
  const summary = (x: Item) =>
    x.kind === "ADJUST"
      ? (([d, a, n]) =>
          `${Q.adj[d] ?? d} ${f.money(Number(a))} · ${Q.approved(Number(n))}`)(
          x.summary.split(":"),
        )
      : x.kind === "CHANGE"
        ? x.summary
            .split(",")
            .map((k) => R.field[k] ?? k)
            .join(", ")
        : x.kind === "APPLICATION"
          ? (Q.method[x.summary] ?? x.summary)
          : x.kind === "LOAN"
            ? (([p, a, t]) =>
                `${P.product[p] ?? p} · ${f.money(Number(a))} · ${P.ct.months(Number(t))}`)(
                x.summary.split(":"),
              )
            : x.kind === "CARD"
              ? (([, p, tier, l]) =>
                  `${P.product[p] ?? p} ${tier}${l ? " · " + f.money(Number(l)) : ""}`)(
                  x.summary.split(":"),
                )
              : x.kind === "CLOSE"
                ? (([m, b]) => `${P.payout[m] ?? m} · ${f.money(Number(b))}`)(
                    x.summary.split(":"),
                  )
                : x.kind === "INTL"
                  ? (([c, a, v]) =>
                      `${f.num(Number(a), 2)} ${c} · ${f.money(Number(v))}`)(
                      x.summary.split(":"),
                    )
                  : x.kind === "HOLD"
                    ? (([a, sc]) =>
                        `${f.money(Number(a))} · ${Q.score(Number(sc))}`)(
                        x.summary.split(":"),
                      )
                    : x.kind === "ACCOUNT"
                      ? (([no, fee]) =>
                          `${no}${Number(fee) ? " · " + f.money(Number(fee)) : ""}`)(
                          x.summary.split(":"),
                        )
                      : x.summary;
  // Hàm lockedBy: tên KSV khác đang mở hồ sơ (chính mình mở thì không tính)
  const lockedBy = (x: Item) => {
    const [n, id] = (x.locked_by ?? "").split("|");
    return n && id !== me.staff.id ? n : "";
  };

  return (
    <>
      <div className="pnl">
        <div className="flt" style={{ marginBottom: 12 }}>
          {/* Chỉ hiện tab loại việc đang có hồ sơ chờ (và tab đang chọn) cho gọn, "Tất cả" luôn hiện */}
          {Object.entries(Q.kinds)
            .filter(([k]) => !k || k === kind || (d?.counts[k] ?? 0) > 0)
            .map(([k, v]) => (
              <button
                key={k}
                className={kind === k ? "on" : ""}
                onClick={() => {
                  setKind(k);
                  setPage(1);
                }}
              >
                {v}
                <em className="q-n">
                  {k ? (d?.counts[k] ?? 0) : (d?.all ?? 0)}
                </em>
              </button>
            ))}
        </div>
        <div className="tbar">
          <label className="inp">
            <Icon n="search" s={18} />
            <input
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={Q.search}
            />
          </label>
          <Select
            className="inp nb-aud"
            style={{ flex: "none", width: 220 }}
            value={sort}
            onChange={(e) => {
              setSort(e.target.value);
              setPage(1);
            }}
          >
            {Object.entries(Q.sort).map(([k, v]) => (
              <option key={k} value={k}>
                {v}
              </option>
            ))}
          </Select>
        </div>
        {!d ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 200, borderRadius: 12 }}
          />
        ) : d.items.length === 0 ? (
          <div className="empty">{Q.none}</div>
        ) : (
          <>
            <PageBox multi={d.total > 10} resetKey={kind + kw + sort}>
              <div className="scroll">
                <table className="tbl ro">
                  <thead>
                    <tr>
                      {Q.cols.map((c, i) => (
                        <th key={i}>{c}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {d.items.map((x) => {
                      const h = hours(x.created_at);
                      return (
                        <tr
                          key={x.kind + x.id}
                          onClick={() =>
                            !lockedBy(x) && router.push(HREF[x.kind](x.id))
                          }
                          style={{
                            cursor: lockedBy(x) ? "not-allowed" : "pointer",
                            opacity: lockedBy(x) ? 0.6 : 1,
                          }}
                        >
                          <td>
                            <span className="q-kind">
                              <Icon n={KIND_ICON[x.kind]} s={16} />
                              {Q.kinds[x.kind]}
                            </span>
                          </td>
                          <td>{x.code || "—"}</td>
                          <td>
                            <b>{x.customer || "—"}</b>
                          </td>
                          <td className="q-sum">{summary(x)}</td>
                          <td>{x.requested_by || "—"}</td>
                          <td>
                            <span
                              className={h >= 24 ? "q-late" : ""}
                              title={f.dt(x.created_at)}
                            >
                              {Q.wait(h)}
                            </span>
                            {h >= 24 && <small>{Q.late}</small>}
                          </td>
                          <td style={{ textAlign: "right" }}>
                            {lockedBy(x) ? (
                              <small className="q-late">
                                {Q.viewing(lockedBy(x))}
                              </small>
                            ) : (
                              <button className="b s">{Q.open}</button>
                            )}
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            </PageBox>
            <PageBar pg={srvPg(page, setPage, d.total, d.items.length)} />
          </>
        )}
      </div>
    </>
  );
}
