"use client";
// AD-15: Admin quản lý chương trình ưu đãi (thêm, sửa, dừng) và DAIVI Rewards: quy tắc tích điểm, quà đổi điểm, thời hạn điểm.
// Ưu đãi lưu ngay; quy tắc tích điểm và quà lưu cùng lúc, xác nhận bằng OTP (REWARDS_UPDATE).
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useP } from "@/shared/i18n/prod";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import {
  PageBar,
  PageBox,
  dmy,
  srvPg,
  useFmt,
  useErrToast,
} from "@/shared/ui/kit";
import { fieldErrors } from "@/shared/ui/settings-kit";
import ActionOtp from "@/features/staff/auth/ActionOtp";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import Tabs from "@/features/staff/layout/Tabs";
import { toast } from "@/shared/toast";

// Kiểu Offer: một ưu đãi
type Offer = {
  id: number;
  title: string;
  description: string;
  conditions: string | null;
  partner: string | null;
  from_date: string;
  to_date: string;
  status: string;
};
// Kiểu Rule: quy tắc cộng điểm
type Rule = {
  code: string;
  name: string;
  name_en: string;
  points: number;
  per_amount: number;
  enabled: boolean;
};
// Kiểu Reward: một quà đổi điểm
type Reward = {
  id: number;
  name: string;
  points: number;
  stock: number;
  status: string;
};
// Kiểu Cfg: cấu hình điểm thưởng
type Cfg = { rules: Rule[]; items: Reward[]; expiry_months: number };

// Component AdminRewards: trang ưu đãi và điểm thưởng của Admin
export default function AdminRewards() {
  const R = useP().rw;
  // 2 tab: chương trình ưu đãi / điểm thưởng, mỗi lần xem 1 phần cho gọn
  const [tab, setTab] = useState<"offers" | "points">("offers");
  return (
    <StaffShell need={["rewards.manage"]} title={R.title} sub={R.sub}>
      <Tabs
        items={[
          ["offers", R.offers],
          ["points", R.pointsTab],
        ]}
        value={tab}
        onChange={setTab}
      />
      {tab === "offers" ? <Offers /> : <Rewards />}
    </StaffShell>
  );
}

// Hàm todayVN: ngày hôm nay theo giờ Việt Nam
const todayVN = () =>
  new Date(Date.now() + 7 * 3600e3).toISOString().slice(0, 10);

// Hàm offerState: trạng thái ưu đãi (sắp diễn ra, đang chạy, đã hết, đã tắt)
function offerState(o: Offer) {
  const t = todayVN();
  if (o.status === "STOPPED") return "STOPPED";
  if (o.from_date.slice(0, 10) > t) return "UPCOMING";
  if (o.to_date.slice(0, 10) < t) return "ENDED";
  return "ACTIVE";
}

// Component Offers: danh sách ưu đãi
function Offers() {
  const X = useP();
  const R = X.rw;
  const { fail } = useStaff();
  const [page, setPage] = useState(1);
  const [d, setD] = useState<{ items: Offer[]; total: number } | null>(null);
  const [form, setForm] = useState<Offer | "new" | null>(null);
  const [err, setErr] = useErrToast();
  const load = useCallback(() => {
    staffCall<{ items: Offer[]; total: number }>(
      `/api/v1/admin/offers?page=${page}&size=10`,
    )
      .then(setD)
      .catch((e) => setErr(fail(e)));
  }, [page, fail]);
  useEffect(() => {
    load();
  }, [load]);
  // Hàm toggle: bật / tắt ưu đãi
  const toggle = async (o: Offer) => {
    try {
      await staffCall(`/api/v1/admin/offers/${o.id}`, {
        method: "PUT",
        body: {
          ...o,
          from_date: o.from_date.slice(0, 10),
          to_date: o.to_date.slice(0, 10),
          conditions: o.conditions ?? "",
          partner: o.partner ?? "",
          status: o.status === "ACTIVE" ? "STOPPED" : "ACTIVE",
        },
      });
      toast.ok(R.offerSaved);
      load();
    } catch (e) {
      setErr(fail(e));
    }
  };
  // Hàm tone: chọn màu theo trạng thái
  const tone = (s: string) =>
    s === "ACTIVE" ? "ok" : s === "UPCOMING" ? "warn" : "";
  return (
    <div className="pnl">
      <h3>
        {R.offers}
        <button onClick={() => setForm("new")}>
          <Icon n="plus" s={16} /> {R.newOffer}
        </button>
      </h3>
      {!d ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 160, borderRadius: 12 }}
        />
      ) : d.items.length === 0 ? (
        <div className="empty">{R.noOffer}</div>
      ) : (
        <>
          <PageBox multi={d.total > 10}>
            <div className="scroll">
              <table className="tbl ro">
                <thead>
                  <tr>
                    {R.offerCols.map((c, i) => (
                      <th key={i}>{c}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {d.items.map((o) => {
                    const s = offerState(o);
                    return (
                      <tr key={o.id}>
                        <td style={{ maxWidth: 420 }}>
                          <b>{o.title}</b>
                          <small className="rw-desc">{o.description}</small>
                        </td>
                        <td>{o.partner ?? "—"}</td>
                        <td>
                          {dmy(o.from_date)} – {dmy(o.to_date)}
                        </td>
                        <td>
                          <span className={"tag " + tone(s)}>{R.oSt[s]}</span>
                        </td>
                        <td
                          style={{ textAlign: "right", whiteSpace: "nowrap" }}
                        >
                          <button
                            className="b s o"
                            style={{ width: "auto" }}
                            onClick={() => setForm(o)}
                          >
                            {X.edit}
                          </button>{" "}
                          {s !== "ENDED" && (
                            <button
                              className="b s o"
                              style={{ width: "auto" }}
                              onClick={() => toggle(o)}
                            >
                              {o.status === "ACTIVE" ? R.stop : R.resume}
                            </button>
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
      {form && (
        <OfferForm
          o={form === "new" ? null : form}
          onClose={() => setForm(null)}
          onDone={() => {
            setForm(null);
            toast.ok(R.offerSaved);
            load();
          }}
        />
      )}
    </div>
  );
}

// Component OfferForm: hộp thêm / sửa ưu đãi
function OfferForm({
  o,
  onClose,
  onDone,
}: {
  o: Offer | null;
  onClose: () => void;
  onDone: () => void;
}) {
  const X = useP();
  const R = X.rw;
  const { fail } = useStaff();
  const [v, setV] = useState({
    title: o?.title ?? "",
    description: o?.description ?? "",
    conditions: o?.conditions ?? "",
    partner: o?.partner ?? "",
    from_date: o?.from_date.slice(0, 10) ?? todayVN(),
    to_date: o?.to_date.slice(0, 10) ?? "",
    status: o?.status ?? "ACTIVE",
  });
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useErrToast();
  const [busy, setBusy] = useState(false);
  // Hàm set: tạo hàm cập nhật ô k khi gõ
  const set = (k: keyof typeof v) => (e: { target: { value: string } }) =>
    setV({ ...v, [k]: e.target.value });
  // Hàm send: gửi ưu đãi lên backend
  const send = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setFe({});
    setErr("");
    try {
      await staffCall(
        o ? `/api/v1/admin/offers/${o.id}` : "/api/v1/admin/offers",
        { method: o ? "PUT" : "POST", body: v },
      );
      onDone();
    } catch (x) {
      setFe(fieldErrors(x));
      setErr(fail(x));
    } finally {
      setBusy(false);
    }
  };
  // Hàm bad: hiện câu lỗi dưới ô có lỗi
  const bad = (k: string) =>
    fe[k] ? (
      <small className="hint" style={{ color: "var(--bad)" }}>
        {fe[k]}
      </small>
    ) : null;
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="wide cu-m">
        <h3>
          {o ? o.title : R.newOffer}
          <button className="ib" onClick={onClose} aria-label={X.close}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        <form onSubmit={send} className="cu-form" style={{ marginTop: 10 }}>
          <label className="fl">
            <span>{R.oTitle}</span>
            <input
              className={"inp" + (fe.title ? " err" : "")}
              maxLength={120}
              value={v.title}
              onChange={set("title")}
            />
            {bad("title")}
          </label>
          <label className="fl">
            <span>{R.oDesc}</span>
            <textarea
              maxLength={1000}
              value={v.description}
              onChange={set("description")}
            />
            {bad("description")}
          </label>
          <label className="fl">
            <span>{R.oCond}</span>
            <textarea
              maxLength={1000}
              value={v.conditions}
              onChange={set("conditions")}
            />
            {bad("conditions")}
          </label>
          <div className="sx-2">
            <label className="fl">
              <span>{R.oPartner}</span>
              <input
                className="inp"
                maxLength={100}
                value={v.partner}
                onChange={set("partner")}
              />
              {bad("partner")}
            </label>
            <div />
            <label className="fl">
              <span>{R.oFrom}</span>
              <input
                className={"inp" + (fe.from_date ? " err" : "")}
                type="date"
                value={v.from_date}
                onChange={set("from_date")}
              />
              {bad("from_date")}
            </label>
            <label className="fl">
              <span>{R.oTo}</span>
              <input
                className={"inp" + (fe.to_date ? " err" : "")}
                type="date"
                value={v.to_date}
                onChange={set("to_date")}
              />
              {bad("to_date")}
            </label>
          </div>
          <div
            style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}
          >
            <button type="button" className="b o" onClick={onClose}>
              {X.cancel}
            </button>
            <button className="b" disabled={busy}>
              {X.save}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

// Component Rewards: quy tắc điểm và danh sách quà
function Rewards() {
  const X = useP();
  const R = X.rw;
  const f = useFmt();
  const { lang } = useT();
  const { fail } = useStaff();
  const [c, setC] = useState<Cfg | null>(null);
  const [otp, setOtp] = useState(false);
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useErrToast();
  useEffect(() => {
    staffCall<Cfg>("/api/v1/admin/rewards")
      .then(setC)
      .catch((e) => setErr(fail(e)));
  }, [fail]);
  if (!c)
    return err ? null : (
      <span
        className="dv-sk"
        style={{ width: "100%", height: 240, borderRadius: 18 }}
      />
    );
  // Hàm rule: sửa một quy tắc
  const rule = (i: number, k: keyof Rule, val: number | boolean) =>
    setC({
      ...c,
      rules: c.rules.map((r, j) => (j === i ? { ...r, [k]: val } : r)),
    });
  // Hàm item: sửa một quà
  const item = (i: number, k: keyof Reward, val: string | number) =>
    setC({
      ...c,
      items: c.items.map((r, j) => (j === i ? { ...r, [k]: val } : r)),
    });
  // Hàm n: lấy số trong chuỗi (không có thì 0)
  const n = (s: string) => Number(s.replace(/\D/g, "")) || 0;
  // Hàm save: lưu cấu hình điểm (kèm OTP)
  const save = async (code: string) => {
    try {
      setC(
        await staffCall<Cfg>("/api/v1/admin/rewards", {
          method: "PUT",
          body: { ...c, otp: code },
        }),
      );
      setOtp(false);
      setFe({});
      toast.ok(R.saved);
    } catch (e) {
      const x = fieldErrors(e);
      if (Object.keys(x).length) {
        setFe(x);
        setOtp(false);
        setErr(fail(e));
        return;
      }
      throw e;
    }
  };
  // Hàm bad: ô có lỗi thì thêm class bad
  const bad = (k: string) => (fe[k] ? " bad" : "");
  return (
    <div className="g2">
      <div className="pnl" style={{ alignSelf: "start" }}>
        <h3>{R.rules}</h3>
        <div className="scroll">
          <table className="tbl ro">
            <thead>
              <tr>
                {R.ruleCols.map((h, i) => (
                  <th key={i} className={i === 1 || i === 2 ? "num" : ""}>
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {c.rules.map((r, i) => (
                <tr key={r.code}>
                  <td>
                    <b>{lang === "en" ? r.name_en : r.name}</b>
                  </td>
                  <td className="num">
                    <input
                      className={"cell" + bad(`rules.${i}.points`)}
                      inputMode="numeric"
                      value={f.num(r.points)}
                      onChange={(e) => rule(i, "points", n(e.target.value))}
                    />
                  </td>
                  <td className="num">
                    {r.code === "OPEN_ACCOUNT" ? (
                      <small>{R.once}</small>
                    ) : (
                      <input
                        className={"cell" + bad(`rules.${i}.per_amount`)}
                        style={{ width: 120 }}
                        inputMode="numeric"
                        value={f.num(r.per_amount)}
                        onChange={(e) =>
                          rule(i, "per_amount", n(e.target.value))
                        }
                      />
                    )}
                  </td>
                  <td>
                    <input
                      type="checkbox"
                      checked={r.enabled}
                      onChange={(e) => rule(i, "enabled", e.target.checked)}
                    />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        {/* Chốt 28/11 (AD-15): thời hạn điểm cố định 12 tháng (giống ACB Rewards), Admin không chỉnh nữa nên chỉ hiện */}
        <div className="kv" style={{ marginTop: 14 }}>
          <div>
            <span>{R.expiry}</span>
            <b>{R.expiryFixed}</b>
          </div>
        </div>
      </div>
      <div className="pnl" style={{ alignSelf: "start" }}>
        <h3>
          {R.items}
          <button
            onClick={() =>
              setC({
                ...c,
                items: [
                  ...c.items,
                  {
                    id: 0,
                    name: "",
                    points: 500,
                    stock: 100,
                    status: "ACTIVE",
                  },
                ],
              })
            }
          >
            <Icon n="plus" s={16} /> {R.addItem}
          </button>
        </h3>
        <div className="scroll">
          <table className="tbl ro">
            <thead>
              <tr>
                {R.itemCols.map((h, i) => (
                  <th key={i} className={i === 1 || i === 2 ? "num" : ""}>
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {c.items.map((r, i) => (
                <tr key={i}>
                  <td>
                    <input
                      className={"cell" + bad(`items.${i}.name`)}
                      style={{ width: "100%", textAlign: "left" }}
                      maxLength={120}
                      value={r.name}
                      onChange={(e) => item(i, "name", e.target.value)}
                    />
                  </td>
                  <td className="num">
                    <input
                      className={"cell" + bad(`items.${i}.points`)}
                      inputMode="numeric"
                      value={f.num(r.points)}
                      onChange={(e) => item(i, "points", n(e.target.value))}
                    />
                  </td>
                  <td className="num">
                    <input
                      className={"cell" + bad(`items.${i}.stock`)}
                      inputMode="numeric"
                      value={f.num(r.stock)}
                      onChange={(e) => item(i, "stock", n(e.target.value))}
                    />
                  </td>
                  <td>
                    <input
                      type="checkbox"
                      checked={r.status === "ACTIVE"}
                      onChange={(e) =>
                        item(
                          i,
                          "status",
                          e.target.checked ? "ACTIVE" : "STOPPED",
                        )
                      }
                    />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <div className="savebar">
          <button
            className="b"
            onClick={() => {
              setErr("");
              setOtp(true);
            }}
          >
            {R.saveRw}
          </button>
        </div>
      </div>
      {otp && (
        <ActionOtp
          action="REWARDS_UPDATE"
          onClose={() => setOtp(false)}
          onConfirm={save}
        />
      )}
    </div>
  );
}
