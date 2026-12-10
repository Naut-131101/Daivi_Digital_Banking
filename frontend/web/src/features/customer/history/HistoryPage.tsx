"use client";
// U-16 Lịch sử giao dịch và sao kê (/history): lọc theo tài khoản, khoảng ngày (tối đa 12 tháng), tiền vào / ra, số tiền, từ khóa;
// máy chủ chia trang 10 dòng; bấm một dòng để xem chi tiết (có nút khiếu nại); tải sao kê PDF (dùng pdfmake) hoặc CSV (mở bằng Excel).
import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useCustomer } from "@/shared/auth/customer";
import { useC3 } from "@/shared/i18n/cust3";
import type { Txn } from "@/shared/api/types";
import Icon from "@/shared/ui/Icon";
import {
  PageBar,
  PageBox,
  dmy,
  srvPg,
  useErr,
  useFmt,
  useErrToast,
} from "@/shared/ui/kit";
import { fieldErrors } from "@/shared/ui/settings-kit";
import CustomerShell from "@/features/customer/layout/CustomerShell";
import "./history.css";
import Select from "@/shared/ui/Select";

// Kiểu Acc: một tài khoản trong ô chọn tài khoản
type Acc = { account_no: string; status: string; balance: number };
// Kiểu Page: một trang kết quả lịch sử giao dịch
type Page = {
  items: Txn[];
  total: number;
  total_in: number;
  total_out: number;
  from: string;
  to: string;
  accounts: Acc[];
};
// Kiểu Stmt: dữ liệu sao kê
type Stmt = {
  customer: string;
  cif: string;
  address: string;
  account_no: string;
  from: string;
  to: string;
  opening: number;
  closing: number;
  total_in: number;
  total_out: number;
  items: Txn[];
  generated_at: string;
};

// Hàm iso: đổi ngày sang dạng YYYY-MM-DD theo giờ Việt Nam
const iso = (d: Date) =>
  new Date(d.getTime() + 7 * 3600e3).toISOString().slice(0, 10);
// Hàm daysAgo: ngày cách đây n ngày (dạng YYYY-MM-DD)
const daysAgo = (n: number) => iso(new Date(Date.now() - n * 864e5));

// Component HistoryPage: trang lịch sử giao dịch (bọc trong khung trang khách)
export default function HistoryPage() {
  return (
    <CustomerShell>
      <Body />
    </CustomerShell>
  );
}

// Component Body: bộ lọc, danh sách giao dịch, nút tải sao kê
function Body() {
  const H = useC3().hs;
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const [acc, setAcc] = useState("");
  const [from, setFrom] = useState(daysAgo(29));
  const [to, setTo] = useState(iso(new Date()));
  const [dir, setDir] = useState("");
  const [q, setQ] = useState("");
  const [kw, setKw] = useState("");
  const [min, setMin] = useState("");
  const [max, setMax] = useState("");
  const [page, setPage] = useState(1);
  const [more, setMore] = useState(false);
  const [d, setD] = useState<Page | null>(null);
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useErrToast();
  const [open, setOpen] = useState<Txn | null>(null);
  const [busy, setBusy] = useState("");
  useEffect(() => {
    const t = setTimeout(() => {
      setKw(q.trim());
      setPage(1);
    }, 350);
    return () => clearTimeout(t);
  }, [q]);
  // Hàm num: lấy số trong chuỗi
  const num = (s: string) => Number(s.replace(/\D/g, "")) || 0;
  const qs = useCallback(
    (extra = "") =>
      `account_no=${acc}&from=${from}&to=${to}&direction=${dir}&q=${encodeURIComponent(kw)}&min=${num(min)}&max=${num(max)}${extra}`,
    [acc, from, to, dir, kw, min, max],
  );
  useEffect(() => {
    const t = setTimeout(() => {
      setErr("");
      setFe({});
      call<Page>(`/api/v1/customer/history?${qs(`&page=${page}&size=10`)}`)
        .then(setD)
        .catch((e) => {
          setFe(fieldErrors(e));
          setErr(errText(e));
        });
    }, 200);
    return () => clearTimeout(t);
  }, [qs, page, call, errText]);
  // Hàm reset: xóa hết bộ lọc, về mặc định 30 ngày gần nhất
  const reset = () => {
    setAcc("");
    setFrom(daysAgo(29));
    setTo(iso(new Date()));
    setDir("");
    setQ("");
    setMin("");
    setMax("");
    setPage(1);
  };
  // Hàm quick: chọn nhanh n ngày gần nhất
  const quick = (n: number) => {
    setFrom(daysAgo(n - 1));
    setTo(iso(new Date()));
    setPage(1);
  };

  // Hàm stmt: lấy dữ liệu sao kê theo bộ lọc đang chọn
  const stmt = () => call<Stmt>(`/api/v1/customer/history/statement?${qs()}`);
  // Hàm save: tải file về máy
  const save = (blob: Blob, name: string) => {
    const u = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = u;
    a.download = name;
    a.click();
    URL.revokeObjectURL(u);
  };
  // Hàm fname: đặt tên file sao kê theo số tài khoản và khoảng ngày
  const fname = (s: Stmt, ext: string) =>
    `SaoKe_${s.account_no}_${s.from.replace(/-/g, "")}_${s.to.replace(/-/g, "")}.${ext}`;
  // Hàm csv: tải sao kê dạng CSV
  const csv = async () => {
    setBusy("csv");
    setErr("");
    try {
      const s = await stmt();
      // Hàm esc: bọc giá trị trong dấu nháy kép cho đúng định dạng CSV
      const esc = (v: unknown) => `"${String(v ?? "").replace(/"/g, '""')}"`;
      const rows = [
        [
          H.stmt + " " + s.account_no,
          `${dmy(s.from)} - ${dmy(s.to)}`,
          `${H.holder}: ${s.customer}`,
        ],
        [
          H.opening,
          s.opening,
          H.tin,
          s.total_in,
          H.tout,
          s.total_out,
          H.closing,
          s.closing,
        ],
        [
          H.time,
          H.ref,
          H.dir.CREDIT,
          H.dir.DEBIT,
          H.balance,
          H.party,
          H.partyAcc,
          H.bank,
          H.content,
          H.channel,
        ],
        ...s.items.map((t) => [
          f.dt(t.created_at),
          t.ref,
          t.direction === "CREDIT" ? t.amount : "",
          t.direction === "DEBIT" ? t.amount : "",
          t.balance_after,
          t.counterparty_name,
          t.counterparty_account,
          t.counterparty_bank,
          t.description,
          H.ch[t.channel] ?? t.channel,
        ]),
      ];
      save(
        new Blob(
          ["\uFEFF" + rows.map((r) => r.map(esc).join(",")).join("\r\n")],
          { type: "text/csv;charset=utf-8" },
        ),
        fname(s, "csv"),
      );
    } catch (e) {
      setErr(errText(e));
    } finally {
      setBusy("");
    }
  };
  // Hàm pdf: tải sao kê dạng PDF (dùng thư viện pdfmake)
  const pdf = async () => {
    setBusy("pdf");
    setErr("");
    try {
      const s = await stmt();
      const [{ default: pdfMake }, fonts] = await Promise.all([
        import("pdfmake/build/pdfmake"),
        import("pdfmake/build/vfs_fonts"),
      ]);
      // vfs_fonts xuất thẳng bảng phông (module.exports = vfs); phông Roboto có đủ dấu tiếng Việt
      const vfs =
        (fonts as unknown as { default?: Record<string, string> }).default ??
        (fonts as unknown as Record<string, string>);
      (pdfMake as unknown as { vfs: unknown }).vfs = vfs;
      // Hàm m: số tiền có dấu chấm (0 thì để trống)
      const m = (n: number) => (n ? f.num(n) : "");
      pdfMake
        .createPdf({
          pageSize: "A4",
          pageOrientation: "landscape",
          pageMargins: [28, 28, 28, 36],
          defaultStyle: { fontSize: 8 },
          footer: (p: number, n: number) => ({
            text: `© 2026 DAIVI Digital Banking System. · ${p}/${n}`,
            alignment: "center",
            fontSize: 7,
            color: "#777",
          }),
          content: [
            {
              columns: [
                { text: "DAIVI", bold: true, fontSize: 20, color: "#0B2A6B" },
                {
                  text: H.stmt,
                  bold: true,
                  fontSize: 14,
                  alignment: "right",
                  margin: [0, 4, 0, 0],
                },
              ],
            },
            {
              margin: [0, 10, 0, 8],
              columns: [
                {
                  stack: [
                    `${H.holder}: ${s.customer}`,
                    `CIF: ${s.cif}`,
                    s.address,
                  ],
                },
                {
                  stack: [
                    `${H.account}: ${s.account_no}`,
                    `${H.period}: ${dmy(s.from)} - ${dmy(s.to)}`,
                    `${H.printed}: ${f.dt(s.generated_at)}`,
                  ],
                  alignment: "right",
                },
              ],
            },
            {
              table: {
                widths: ["*", "*", "*", "*"],
                body: [
                  [H.opening, H.tin, H.tout, H.closing].map((t) => ({
                    text: t,
                    bold: true,
                    fillColor: "#EEF2FA",
                  })),
                  [
                    m(s.opening) || "0",
                    m(s.total_in) || "0",
                    m(s.total_out) || "0",
                    m(s.closing) || "0",
                  ],
                ],
              },
              margin: [0, 0, 0, 10],
            },
            {
              table: {
                headerRows: 1,
                widths: [70, 90, "*", 70, 70, 75],
                body: [
                  H.pcols.map((t) => ({
                    text: t,
                    bold: true,
                    fillColor: "#0B2A6B",
                    color: "#fff",
                  })),
                  ...s.items
                    .slice()
                    .reverse()
                    .map((t) => [
                      f.dt(t.created_at),
                      t.ref,
                      t.description +
                        (t.counterparty_name
                          ? ` (${t.counterparty_name})`
                          : ""),
                      {
                        text: t.direction === "CREDIT" ? m(t.amount) : "",
                        alignment: "right",
                      },
                      {
                        text: t.direction === "DEBIT" ? m(t.amount) : "",
                        alignment: "right",
                      },
                      { text: m(t.balance_after) || "0", alignment: "right" },
                    ]),
                ],
              },
              layout: "lightHorizontalLines",
            },
          ],
        })
        .download(fname(s, "pdf"));
    } catch (e) {
      setErr(errText(e));
    } finally {
      setBusy("");
    }
  };

  // Số bộ lọc trong "Lọc thêm" đang khác mặc định (hiện số nhỏ trên nút)
  const extra =
    (acc ? 1 : 0) +
    (num(min) ? 1 : 0) +
    (num(max) ? 1 : 0) +
    (Object.keys(H.quick).some(
      (n) => from === daysAgo(Number(n) - 1) && to === iso(new Date()),
    )
      ? 0
      : 1);
  // Có lỗi ở ô trong "Lọc thêm" thì tự mở ra cho khách thấy
  useEffect(() => {
    if (fe.from || fe.to || fe.min || fe.max) setMore(true);
  }, [fe]);
  // Hàm bad: ô nào có lỗi thì thêm class err để tô đỏ
  const bad = (k: string) => (fe[k] ? " err" : "");
  return (
    <div className="pg hs">
      <div className="hs-top">
        <div>
          <h1>{H.title}</h1>
        </div>
        <div className="hs-dl">
          <button className="b o" onClick={csv} disabled={!!busy || !d?.total}>
            <Icon n="download" s={17} />
            {busy === "csv" ? H.making : H.csv}
          </button>
          <button className="b" onClick={pdf} disabled={!!busy || !d?.total}>
            <Icon n="download" s={17} />
            {busy === "pdf" ? H.making : H.pdf}
          </button>
        </div>
      </div>
      {/* Chốt 10/12: bộ lọc gọn 1 hàng; tài khoản, ngày cụ thể, khoảng số tiền nằm trong "Lọc thêm" */}
      <div className="pnl hs-flt">
        <div className="hs-row">
          <div className="flt">
            {Object.entries(H.dir).map(([k, v]) => (
              <button
                key={k}
                className={dir === k ? "on" : ""}
                onClick={() => {
                  setDir(k);
                  setPage(1);
                }}
              >
                {v}
              </button>
            ))}
          </div>
          <div className="flt">
            {Object.entries(H.quick).map(([n, v]) => (
              <button
                key={n}
                className={
                  from === daysAgo(Number(n) - 1) && to === iso(new Date())
                    ? "on"
                    : ""
                }
                onClick={() => quick(Number(n))}
              >
                {v}
              </button>
            ))}
          </div>
          <label className="inp hs-q">
            <Icon n="search" s={18} />
            <input
              value={q}
              maxLength={50}
              onChange={(e) => setQ(e.target.value)}
              placeholder={H.q}
            />
          </label>
          <button
            className={"b o s hs-more-b" + (more ? " on" : "")}
            style={{ width: "auto" }}
            onClick={() => setMore(!more)}
            aria-expanded={more}
          >
            <Icon n="sliders" s={16} />
            {H.more}
            {extra > 0 && <em className="hs-n">{extra}</em>}
          </button>
          <button className="b o s" style={{ width: "auto" }} onClick={reset}>
            {H.reset}
          </button>
        </div>
        {more && (
          <div className="hs-more">
            <label className="fl">
              <span>{H.acc}</span>
              <Select
                className="inp"
                value={acc}
                onChange={(e) => {
                  setAcc(e.target.value);
                  setPage(1);
                }}
              >
                <option value="">{H.all}</option>
                {d?.accounts.map((a) => (
                  <option key={a.account_no} value={a.account_no}>
                    {a.account_no}
                  </option>
                ))}
              </Select>
            </label>
            <label className="fl">
              <span>{H.from}</span>
              <input
                className={"inp" + bad("from")}
                type="date"
                value={from}
                max={to}
                onChange={(e) => {
                  setFrom(e.target.value);
                  setPage(1);
                }}
              />
            </label>
            <label className="fl">
              <span>{H.to}</span>
              <input
                className={"inp" + bad("to")}
                type="date"
                value={to}
                max={iso(new Date())}
                onChange={(e) => {
                  setTo(e.target.value);
                  setPage(1);
                }}
              />
            </label>
            <label className="fl">
              <span>{H.min}</span>
              <input
                className={"inp" + bad("min")}
                inputMode="numeric"
                value={num(min) ? f.num(num(min)) : ""}
                placeholder="0"
                onChange={(e) => {
                  setMin(e.target.value);
                  setPage(1);
                }}
              />
            </label>
            <label className="fl">
              <span>{H.max}</span>
              <input
                className="inp"
                inputMode="numeric"
                value={num(max) ? f.num(num(max)) : ""}
                placeholder="0"
                onChange={(e) => {
                  setMax(e.target.value);
                  setPage(1);
                }}
              />
            </label>
          </div>
        )}
      </div>
      <div className="hs-sum">
        <div>
          <span>{H.count(d?.total ?? 0)}</span>
          <b>{d ? `${dmy(d.from)} – ${dmy(d.to)}` : "…"}</b>
        </div>
        <div>
          <span>{H.tin}</span>
          <b className="in">+{f.money(d?.total_in ?? 0)}</b>
        </div>
        <div>
          <span>{H.tout}</span>
          <b>−{f.money(d?.total_out ?? 0)}</b>
        </div>
      </div>
      <div className="pnl">
        {!d ? (
          <span
            className="dv-sk"
            style={{ width: "100%", height: 300, borderRadius: 12 }}
          />
        ) : d.items.length === 0 ? (
          <div className="empty">{H.none}</div>
        ) : (
          <>
            <PageBox multi={d.total > 10} resetKey={qs()}>
              <div className="scroll">
                <table className="tbl ro hs-tbl">
                  <thead>
                    <tr>
                      {H.cols.map((c, i) => (
                        <th key={i} className={i >= 3 ? "num" : ""}>
                          {c}
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {d.items.map((t) => (
                      <tr key={t.ref} onClick={() => setOpen(t)}>
                        <td>
                          {f.dt(t.created_at)}
                          <small>{t.ref}</small>
                        </td>
                        <td className="hs-desc">
                          <b>{t.description}</b>
                          <small>
                            {[t.counterparty_name, t.counterparty_bank]
                              .filter(Boolean)
                              .join(" · ") ||
                              H.ch[t.channel] ||
                              t.channel}
                          </small>
                        </td>
                        <td>{t.account_no}</td>
                        <td
                          className={
                            "num " + (t.direction === "CREDIT" ? "in" : "out")
                          }
                        >
                          <b>
                            {t.direction === "CREDIT" ? "+" : "−"}
                            {f.money(t.amount)}
                          </b>
                        </td>
                        <td className="num">{f.money(t.balance_after)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </PageBox>
            <PageBar pg={srvPg(page, setPage, d.total, d.items.length)} />
          </>
        )}
      </div>
      {open && <Detail t={open} onClose={() => setOpen(null)} />}
    </div>
  );
}

// Component Detail: hộp xem chi tiết một giao dịch
function Detail({ t, onClose }: { t: Txn; onClose: () => void }) {
  const H = useC3().hs;
  const f = useFmt();
  const router = useRouter();
  const inflow = t.direction === "CREDIT";
  return (
    <div className="mdl" role="dialog" aria-modal="true" onClick={onClose}>
      <div
        className="st-m"
        onClick={(e) => e.stopPropagation()}
        style={{ textAlign: "left" }}
      >
        <h3>
          {H.detail}
          <button className="ib" onClick={onClose} aria-label={H.close}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        <div className={"hs-amt " + (inflow ? "in" : "")}>
          {inflow ? "+" : "−"}
          {f.money(t.amount)}
        </div>
        <div className="kv">
          <div>
            <span>{H.ref}</span>
            <b>{t.ref}</b>
          </div>
          <div>
            <span>{H.time}</span>
            <b>{f.dt(t.created_at)}</b>
          </div>
          <div>
            <span>{H.account}</span>
            <b>{t.account_no}</b>
          </div>
          {t.counterparty_name && (
            <div>
              <span>{H.party}</span>
              <b>{t.counterparty_name}</b>
            </div>
          )}
          {t.counterparty_account && (
            <div>
              <span>{H.partyAcc}</span>
              <b>{t.counterparty_account}</b>
            </div>
          )}
          {t.counterparty_bank && (
            <div>
              <span>{H.bank}</span>
              <b>{t.counterparty_bank}</b>
            </div>
          )}
          <div>
            <span>{H.content}</span>
            <b>{t.description}</b>
          </div>
          <div>
            <span>{H.channel}</span>
            <b>{H.ch[t.channel] ?? t.channel}</b>
          </div>
          <div>
            <span>{H.balance}</span>
            <b>{f.money(t.balance_after)}</b>
          </div>
        </div>
        <button
          className="b o"
          style={{ marginTop: 14 }}
          onClick={() => router.push("/support?ref=" + t.ref)}
        >
          <Icon n="chat" s={17} />
          {H.complain}
        </button>
      </div>
    </div>
  );
}
