"use client";
// KS-07: Sổ cái và đối soát (KSV). Chọn ngày: bảng cân đối phát sinh, 4 kiểm tra đối soát, bút toán trong ngày (10 dòng / trang),
// xuất file CSV, chốt đối soát bằng PIN (có chênh lệch thì bắt buộc giải trình).
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { staffCall } from "@/shared/auth/staff";
import { downloadExcel } from "@/shared/lib/excel";
import { useL } from "@/shared/i18n/ledger";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import {
  Alert,
  PageBar,
  PageBox,
  dmy,
  srvPg,
  useFmt,
  useErrToast,
} from "@/shared/ui/kit";
import { PinField } from "@/shared/ui/settings-kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import Tabs from "@/features/staff/layout/Tabs";
import "@/shared/ui/settings.css";
import { toast } from "@/shared/toast";
import Select from "@/shared/ui/Select";

// Kiểu GL: một tài khoản sổ cái
export type GL = {
  code: string;
  name: string;
  name_en: string;
  kind: string;
  adjustable: boolean;
};
// Kiểu Trial: một dòng bảng cân đối thử
type Trial = {
  code: string;
  opening: number;
  debit: number;
  credit: number;
  closing: number;
  entries: number;
};
// Kiểu Check: một mục kiểm tra cuối ngày
type Check = { code: string; ok: boolean; amount: number; items?: unknown };
// Kiểu Line: một bút toán
type Line = {
  id: number;
  entry_no: string;
  posted_at: string;
  gl_code: string;
  account_no: string | null;
  debit: number;
  credit: number;
  description: string;
  source: string;
};
// Kiểu Closing: thông tin khóa sổ
type Closing = {
  date: string;
  closed_by: string;
  balanced: boolean;
  issues: number;
  note: string | null;
  closed_at: string;
};
// Kiểu Day: dữ liệu sổ cái của một ngày
type Day = {
  date: string;
  accounts: GL[];
  trial: Trial[];
  total_debit: number;
  total_credit: number;
  checks: Check[];
  issues: number;
  entries: Line[];
  total: number;
  closing: Closing | null;
  recon_pending?: Recon[];
};
// Kiểu Recon: một khoản chờ đối soát mang sang từ ngày chốt còn lệch (KS-07 chốt 28/11)
type Recon = {
  id: number;
  close_date: string;
  check_code: string;
  amount: number;
  note: string;
  status: string;
  adjustment_code: string | null;
};

// Hàm todayVN: ngày hôm nay theo giờ Việt Nam
const todayVN = () =>
  new Date(Date.now() + 7 * 3600e3).toISOString().slice(0, 10);

// Component OpsLedger: trang sổ cái
export default function OpsLedger() {
  const L = useL().lg;
  return (
    <StaffShell need={["ledger.view"]} title={L.title} sub={L.sub}>
      <Body />
    </StaffShell>
  );
}

// Component Body: bảng cân đối, kiểm tra và bút toán trong ngày
function Body() {
  const X = useL();
  const L = X.lg;
  const f = useFmt();
  const { lang } = useT();
  const { fail } = useStaff();
  const [date, setDate] = useState(todayVN());
  // Chia 3 tab cho gọn: Đối soát (kiểm tra + bảng cân đối) / Bút toán trong ngày / Chờ đối soát
  const [tab, setTab] = useState<"check" | "entries" | "recon">("check");
  const [gl, setGl] = useState("");
  const [q, setQ] = useState("");
  const [kw, setKw] = useState("");
  const [page, setPage] = useState(1);
  const [d, setD] = useState<Day | null>(null);
  const [err, setErr] = useErrToast();
  const [closing, setClosing] = useState(false);
  useEffect(() => {
    const t = setTimeout(() => {
      setKw(q.trim());
      setPage(1);
    }, 300);
    return () => clearTimeout(t);
  }, [q]);
  const load = useCallback(() => {
    setErr("");
    staffCall<Day>(
      `/api/v1/ops/ledger?date=${date}&gl=${gl}&q=${encodeURIComponent(kw)}&page=${page}&size=10`,
    )
      .then(setD)
      .catch((e) => setErr(fail(e)));
  }, [date, gl, kw, page, fail]);
  useEffect(() => {
    load();
  }, [load]);

  // Hàm name: tên tài khoản sổ cái theo ngôn ngữ
  const name = (c: string) => {
    const g = d?.accounts.find((a) => a.code === c);
    return g ? (lang === "en" ? g.name_en : g.name) : c;
  };
  // Hàm bal: hiện số dư kèm Nợ / Có
  const bal = (n: number) =>
    n === 0 ? (
      "0"
    ) : (
      <>
        {f.num(Math.abs(n))}{" "}
        <small className="lg-dc">{n > 0 ? L.dr : L.cr}</small>
      </>
    );
  // Hàm dmy: đổi YYYY-MM-DD thành dd/mm/yyyy
  const dmy = (s: string) => s.split("-").reverse().join("/");
  // Hàm download: tải file Excel đối soát sổ cái (bảng cân đối, kết quả kiểm tra, bút toán trong ngày)
  const download = async () => {
    try {
      const x = await staffCall<{
        date: string;
        by: string;
        at: string;
        balance: (string | number)[][];
        debit: number;
        credit: number;
        checks: (string | number)[][];
        issues: number;
        lines: (string | number)[][];
      }>(`/api/v1/ops/ledger/export?format=json&date=${date}&gl=${gl}`);
      const w = (h: string, n: number, m = false) => ({ h, w: n, money: m });
      // Hàm side: số dư dương là dư Nợ, âm là dư Có (giống mẫu bảng cân đối số phát sinh), bằng 0 thì để trống
      const side = (v: number) =>
        v > 0 ? [v, null] : v < 0 ? [null, -v] : [null, null];
      const rows = x.balance.map((b) => [
        b[0],
        b[1],
        ...side(Number(b[2])),
        Number(b[3]),
        Number(b[4]),
        ...side(Number(b[5])),
      ]);
      // dòng Cộng: cộng từng cột số
      const sum = [2, 3, 4, 5, 6, 7].map((i) =>
        rows.reduce((a, r) => a + (Number(r[i]) || 0), 0),
      );
      await downloadExcel(`doi-soat-so-cai-${date}`, L.xTitle(x.date), [
        {
          kind: "info",
          rows: [
            [L.xBy, x.by],
            [L.xAt, x.at],
          ],
        },
        {
          kind: "table",
          groups: [
            [L.xCols[0], 1],
            [L.xCols[1], 1],
            [L.xCols[2], 2],
            [L.xGroup, 2],
            [L.xCols[5], 2],
          ],
          cols: [
            w(L.xCols[0], 14),
            w(L.xCols[1], 42),
            w(L.xNo, 19, true),
            w(L.xCo, 19, true),
            w(L.xNo, 18, true),
            w(L.xCo, 18, true),
            w(L.xNo, 19, true),
            w(L.xCo, 19, true),
          ],
          rows: rows,
          total: [L.xSum, "", ...sum],
        },
        {
          kind: "table",
          cols: [
            w(L.xCheck[0], 16),
            w(L.xCheck[1], 34),
            w(L.xCheck[2], 22, true),
          ],
          rows: x.checks,
          total: [L.xIssues, String(x.issues), null],
        },
        {
          kind: "table",
          cols: [
            w(L.xLine[0], 16),
            w(L.xLine[1], 34),
            w(L.xLine[2], 22),
            w(L.xLine[3], 20),
            w(L.xLine[4], 20, true),
            w(L.xLine[5], 22, true),
            w(L.xLine[6], 34),
            w(L.xLine[7], 16),
          ],
          rows: x.lines,
        },
      ]);
    } catch (e) {
      toast.err(fail(e));
    }
  };

  const diff = d ? d.total_debit - d.total_credit : 0;

  return (
    <>
      <div className="pnl lg-top">
        <label className="fl lg-date">
          <span>{L.date}</span>
          <div className="inp">
            <Icon n="clock" s={18} />
            <input
              type="date"
              value={date}
              max={todayVN()}
              onChange={(e) => {
                if (e.target.value) {
                  setDate(e.target.value);
                  setPage(1);
                }
              }}
            />
          </div>
        </label>
        <button
          className="b s o"
          onClick={() => {
            setDate(todayVN());
            setPage(1);
          }}
        >
          {L.today}
        </button>
        <span style={{ flex: 1 }} />
        <button className="b s o" onClick={download}>
          <Icon n="download" s={16} />
          {L.export}
        </button>
        {d && !d.closing && (
          <button className="b s" onClick={() => setClosing(true)}>
            <Icon n="check" s={16} />
            {L.closeDay}
          </button>
        )}
      </div>
      {!d ? (
        <span
          className="dv-sk"
          style={{
            display: "block",
            height: 420,
            borderRadius: 18,
            marginTop: 16,
          }}
        />
      ) : (
        <>
          <div className="lg-kpi">
            <div>
              <span>{L.tDebit}</span>
              <b>{f.money(d.total_debit)}</b>
            </div>
            <div>
              <span>{L.tCredit}</span>
              <b>{f.money(d.total_credit)}</b>
            </div>
            <div className={diff ? "bad" : ""}>
              <span>{L.diff}</span>
              <b>{f.money(Math.abs(diff))}</b>
            </div>
            <div className={d.issues ? "bad" : "ok"}>
              <span>{L.status}</span>
              <b>{d.issues ? `${L.bad} (${d.issues})` : L.ok}</b>
              <small>
                {d.closing
                  ? L.closedBy(d.closing.closed_by, f.dt(d.closing.closed_at))
                  : L.notClosed}
              </small>
            </div>
          </div>
          <Tabs
            items={[
              ["check", L.checkTitle],
              ["entries", L.entries],
              ...((d.recon_pending?.length ?? 0) > 0
                ? [
                    ["recon", L.reconTitle(d.recon_pending!.length)] as [
                      "recon",
                      string,
                    ],
                  ]
                : []),
            ]}
            value={tab}
            onChange={setTab}
          />
          {tab === "check" && (
            <div className="lg-grid">
              <div className="pnl">
                <h3>{L.checkTitle}</h3>
                <div className="lg-checks">
                  {d.checks.map((c) => (
                    <div key={c.code} className={c.ok ? "ok" : "bad"}>
                      <i>
                        <Icon n={c.ok ? "check" : "alert"} s={16} />
                      </i>
                      <div>
                        <b>{L.checks[c.code]}</b>
                        {!c.ok && c.amount !== 0 && (
                          <small>
                            {L.diff}: {f.money(Math.abs(c.amount))}
                          </small>
                        )}
                        {!c.ok &&
                          Array.isArray(c.items) &&
                          c.items.length > 0 && (
                            <small>
                              {c.code === "SUBLEDGER"
                                ? (
                                    c.items as {
                                      account_no: string;
                                      balance: number;
                                      ledger: number;
                                    }[]
                                  )
                                    .slice(0, 3)
                                    .map((m) =>
                                      L.mm(
                                        m.account_no,
                                        f.money(m.balance),
                                        f.money(m.ledger),
                                      ),
                                    )
                                    .join(" · ")
                                : (c.items as string[]).slice(0, 5).join(", ")}
                            </small>
                          )}
                      </div>
                    </div>
                  ))}
                </div>
                {d.closing?.note && (
                  <p className="dw-note">“{d.closing.note}”</p>
                )}
              </div>
              <div className="pnl">
                <h3>
                  {L.tb} · {dmy(d.date)}
                </h3>
                <div className="scroll">
                  <table className="tbl ro lg-tb">
                    <thead>
                      <tr>
                        {L.cols.map((c, i) => (
                          <th key={i}>{c}</th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {d.trial.map((r) => (
                        <tr
                          key={r.code}
                          className={gl === r.code ? "on" : ""}
                          onClick={() => {
                            setGl(gl === r.code ? "" : r.code);
                            setPage(1);
                          }}
                          style={{ cursor: "pointer" }}
                        >
                          <td>
                            <b>{r.code}</b>
                          </td>
                          <td>{name(r.code)}</td>
                          <td>
                            {
                              X.kind[
                                d.accounts.find((a) => a.code === r.code)
                                  ?.kind ?? ""
                              ]
                            }
                          </td>
                          <td>{bal(r.opening)}</td>
                          <td>{r.debit ? f.num(r.debit) : "—"}</td>
                          <td>{r.credit ? f.num(r.credit) : "—"}</td>
                          <td>
                            <b>{bal(r.closing)}</b>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                    <tfoot>
                      <tr>
                        <td colSpan={4}>
                          <b>{L.sum}</b>
                        </td>
                        <td>
                          <b>{f.num(d.total_debit)}</b>
                        </td>
                        <td>
                          <b>{f.num(d.total_credit)}</b>
                        </td>
                        <td />
                      </tr>
                    </tfoot>
                  </table>
                </div>
              </div>
            </div>
          )}
          {tab === "entries" && (
            <div className="pnl">
              <h3>{L.entries}</h3>
              <div className="tbar">
                <label className="inp">
                  <Icon n="search" s={18} />
                  <input
                    value={q}
                    onChange={(e) => setQ(e.target.value)}
                    placeholder={L.search}
                  />
                </label>
                <Select
                  className="inp nb-aud"
                  style={{ flex: "none", width: 260 }}
                  value={gl}
                  onChange={(e) => {
                    setGl(e.target.value);
                    setPage(1);
                  }}
                >
                  <option value="">{L.allGl}</option>
                  {d.accounts.map((a) => (
                    <option key={a.code} value={a.code}>
                      {a.code} · {lang === "en" ? a.name_en : a.name}
                    </option>
                  ))}
                </Select>
              </div>
              {d.entries.length === 0 ? (
                <div className="empty">{L.none}</div>
              ) : (
                <>
                  <PageBox multi={d.total > 10} resetKey={date + gl + kw}>
                    <div className="scroll">
                      <table className="tbl ro">
                        <thead>
                          <tr>
                            {L.ecols.map((c, i) => (
                              <th key={i}>{c}</th>
                            ))}
                          </tr>
                        </thead>
                        <tbody>
                          {d.entries.map((l) => (
                            <tr key={l.id}>
                              <td>{f.time(l.posted_at)}</td>
                              <td>
                                {l.entry_no}
                                <small>{X.src[l.source]}</small>
                              </td>
                              <td>{l.gl_code}</td>
                              <td>{l.account_no ?? "—"}</td>
                              <td>{l.debit ? f.num(l.debit) : ""}</td>
                              <td>{l.credit ? f.num(l.credit) : ""}</td>
                              <td className="q-sum">{l.description}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  </PageBox>
                  <PageBar
                    pg={srvPg(page, setPage, d.total, d.entries.length)}
                  />
                </>
              )}
            </div>
          )}
        </>
      )}
      {d && tab === "recon" && (d.recon_pending?.length ?? 0) > 0 && (
        <ReconList items={d.recon_pending!} onDone={load} />
      )}
      {closing && d && (
        <CloseModal
          d={d}
          onClose={() => setClosing(false)}
          onDone={() => {
            setClosing(false);
            toast.ok(L.closed);
            load();
          }}
        />
      )}
    </>
  );
}

// Component CloseModal: hộp khóa sổ cuối ngày
function CloseModal({
  d,
  onClose,
  onDone,
}: {
  d: Day;
  onClose: () => void;
  onDone: () => void;
}) {
  const X = useL();
  const L = X.lg;
  const { fail } = useStaff();
  const [note, setNote] = useState("");
  const [pin, setPin] = useState("");
  const [err, setErr] = useErrToast();
  const [busy, setBusy] = useState(false);
  // Hàm go: gửi yêu cầu khóa sổ
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      await staffCall("/api/v1/ops/ledger/close", {
        method: "POST",
        body: { date: d.date, note, pin },
      });
      onDone();
    } catch (x) {
      setErr(fail(x));
      setPin("");
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="wide" style={{ textAlign: "left" }}>
        <h3 style={{ display: "flex", justifyContent: "space-between" }}>
          {L.closeTitle}
          <button className="ib" onClick={onClose} aria-label={X.close}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        <p style={{ textAlign: "left" }}>
          {L.closeSub(d.date.split("-").reverse().join("/"))}
        </p>
        {d.issues > 0 && <Alert kind="w">{L.closeIssues(d.issues)}</Alert>}
        <form onSubmit={go} style={{ display: "grid", gap: 14, marginTop: 12 }}>
          <label className="fl">
            <span>{L.note}</span>
            <textarea
              value={note}
              maxLength={300}
              onChange={(e) => setNote(e.target.value)}
              placeholder={L.notePh}
            />
          </label>
          <PinField label={L.pin} len={6} value={pin} onChange={setPin} />
          <div
            style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}
          >
            <button type="button" className="b o" onClick={onClose}>
              {X.cancel}
            </button>
            <button className="b" disabled={busy || pin.length < 6}>
              {L.closeDay}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

// Component ReconList: danh sách Chờ đối soát (khoản lệch treo ở 4599) mang sang các ngày sau tới khi xử lý bằng
// đề xuất điều chỉnh (KS-05). KSV nhập mã đề xuất đã duyệt + PIN để đóng khoản.
function ReconList({ items, onDone }: { items: Recon[]; onDone: () => void }) {
  const L = useL().lg;
  const f = useFmt();
  const { fail } = useStaff();
  const [open, setOpen] = useState<Recon | null>(null);
  const [code, setCode] = useState("");
  const [pin, setPin] = useState("");
  const [err, setErr] = useErrToast();
  // Hàm go: gửi mã đề xuất điều chỉnh để đóng khoản chờ
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setErr("");
    try {
      await staffCall(`/api/v1/ops/ledger/pending/${open!.id}/resolve`, {
        method: "POST",
        body: { adjustment_code: code, pin },
      });
      setOpen(null);
      setCode("");
      setPin("");
      toast.ok(L.reconDone);
      onDone();
    } catch (x) {
      setErr(fail(x));
      setPin("");
    }
  };
  return (
    <div className="pnl">
      <h3>{L.reconTitle(items.length)}</h3>
      <div className="scroll">
        <table className="tbl ro">
          <thead>
            <tr>
              {L.reconCols.map((c, i) => (
                <th key={i}>{c}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {items.map((r) => (
              <tr key={r.id}>
                <td>{dmy(r.close_date)}</td>
                <td>{L.checks[r.check_code] ?? r.check_code}</td>
                <td>{r.amount ? f.money(Math.abs(r.amount)) : "—"}</td>
                <td className="q-sum">{r.note}</td>
                <td style={{ textAlign: "right" }}>
                  <button
                    className="b s o"
                    onClick={() => {
                      setOpen(r);
                      setErr("");
                    }}
                  >
                    {L.reconResolve}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {open && (
        <div
          className="mdl"
          role="dialog"
          aria-modal="true"
          onClick={() => setOpen(null)}
        >
          <form
            className="wide"
            onClick={(e) => e.stopPropagation()}
            onSubmit={go}
            style={{ display: "grid", gap: 14, textAlign: "left" }}
          >
            <h3>
              {L.reconResolve} · {dmy(open.close_date)}
            </h3>
            <label className="fl">
              <span>{L.reconCode}</span>
              <input
                className="inp"
                value={code}
                maxLength={12}
                onChange={(e) => setCode(e.target.value.toUpperCase())}
                placeholder="DC123456"
              />
            </label>
            <PinField
              label={L.pin}
              len={6}
              value={pin}
              onChange={setPin}
              autoFocus={false}
            />
            <button className="b" disabled={!code || pin.length < 6}>
              {L.reconResolve}
            </button>
          </form>
        </div>
      )}
    </div>
  );
}
