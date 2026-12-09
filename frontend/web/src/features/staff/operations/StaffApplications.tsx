"use client";
// GD-05 (mode="review"): Giao dịch viên thẩm định hồ sơ mở tài khoản, đề xuất duyệt / yêu cầu bổ sung / từ chối.
// KS-04 (mode="approve"): Kiểm soát viên duyệt hoặc từ chối hồ sơ đã được đề xuất. Duyệt xong hệ thống tạo khách hàng (GD-06).
import { useCallback, useEffect, useState } from "react";
import type { AppDetail, AppItem } from "@/shared/api/types";
import { staffCall } from "@/shared/auth/staff";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import { useS } from "@/shared/i18n/staff";
import { Alert, Pager, dmy, useFmt } from "@/shared/ui/kit";
import { PinField } from "@/shared/ui/settings-kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { toast } from "@/shared/toast";

// Component StaffApplications: trang hồ sơ mở tài khoản (GDV kiểm tra / KSV phê duyệt)
export default function StaffApplications({
  mode,
}: {
  mode: "review" | "approve";
}) {
  const { t } = useT();
  const S = t.ui.staff;
  return (
    <StaffShell
      need={[mode === "review" ? "application.review" : "application.approve"]}
      title={mode === "review" ? S.appsTitle : S.approveTitle}
      sub={mode === "review" ? S.appsSub : S.approveSub}
    >
      <Body mode={mode} />
    </StaffShell>
  );
}

// Component Body: danh sách và chi tiết hồ sơ
function Body({ mode }: { mode: "review" | "approve" }) {
  const { t } = useT();
  const S = t.ui.staff;
  const X = useS();
  const f = useFmt();
  const { fail: failText, reloadCounts } = useStaff();
  const [filter, setFilter] = useState(
    mode === "review" ? "PENDING_REVIEW" : "WAITING_APPROVAL",
  );
  const [list, setList] = useState<AppItem[] | null>(null);
  const [counts, setCounts] = useState<Record<string, number>>({});
  const [q, setQ] = useState("");
  const [pg, setPg] = useState(1);
  useEffect(() => {
    setPg(1);
  }, [q, filter]);
  const [sel, setSel] = useState<AppDetail | null>(null);
  const [zoom, setZoom] = useState("");
  const [loadingSel, setLoadingSel] = useState(false);
  const [decision, setDecision] = useState("PROPOSE_APPROVE");
  const [note, setNote] = useState("");
  const [pin, setPin] = useState(""); // KS-04 chốt 28/11: KSV xác nhận bằng PIN 6 số
  const [err, setErr] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const fail = useCallback((e: unknown) => setErr(failText(e)), [failText]);

  const load = useCallback(() => {
    setList(null);
    staffCall<{ items: AppItem[]; counts: Record<string, number> }>(
      "/api/v1/ops/applications?status=" + filter,
    )
      .then((r) => {
        setList(r.items);
        setCounts(r.counts);
      })
      .catch(fail);
  }, [filter, fail]);
  useEffect(() => {
    load();
  }, [load]);

  const open = useCallback(
    (id: string) => {
      setLoadingSel(true);
      setErr("");
      setMsg("");
      setNote("");
      setDecision(mode === "review" ? "PROPOSE_APPROVE" : "APPROVE");
      staffCall<AppDetail>("/api/v1/ops/applications/" + id)
        .then(setSel)
        .catch(fail)
        .finally(() => setLoadingSel(false));
    },
    [mode, fail],
  );

  // Mở thẳng hồ sơ khi đến từ trang tổng quan (?id=...)
  useEffect(() => {
    const id = new URLSearchParams(window.location.search).get("id");
    if (id) open(id);
  }, [open]);

  // Hàm submit: gửi quyết định cho hồ sơ
  const submit = async (dec = decision) => {
    if (!sel) return;
    setBusy(true);
    setErr("");
    setMsg("");
    try {
      if (mode === "review") {
        await staffCall("/api/v1/ops/applications/" + sel.id + "/review", {
          method: "POST",
          body: { decision: dec, note },
        });
        toast.ok(S.done);
      } else {
        const r = await staffCall<{ username?: string; account_no?: string }>(
          "/api/v1/ops/applications/" + sel.id + "/decide",
          { method: "POST", body: { decision: dec, note, pin } },
        );
        setMsg(
          dec === "APPROVE"
            ? S.approvedMsg(r.username ?? "", r.account_no ?? "")
            : S.done,
        );
      }
      setSel(null);
      load();
      reloadCounts();
      setPin("");
    } catch (e) {
      fail(e);
      setPin("");
    } finally {
      setBusy(false);
    }
  };

  const filters =
    mode === "review"
      ? [
          "PENDING_REVIEW",
          "NEEDS_INFO",
          "WAITING_APPROVAL",
          "APPROVED",
          "REJECTED",
          "",
        ]
      : ["WAITING_APPROVAL", "APPROVED", "REJECTED", ""];
  const canAct =
    sel &&
    ((mode === "review" && sel.status === "PENDING_REVIEW") ||
      (mode === "approve" && sel.status === "WAITING_APPROVAL"));
  const kw = q.trim().toLowerCase();
  const shown = list?.filter(
    (a) =>
      !kw ||
      [a.code, a.full_name, a.id_number].some((v) =>
        (v ?? "").toLowerCase().includes(kw),
      ),
  );
  // Chia trang 10 hồ sơ mỗi trang (lọc, tìm kiếm trên toàn bộ danh sách rồi mới chia)
  const pages = Math.max(1, Math.ceil((shown?.length ?? 0) / PER));
  const cur = Math.min(pg, pages);
  const pageRows = shown?.slice((cur - 1) * PER, cur * PER) ?? [];

  return (
    <>
      {msg && (
        <div style={{ marginBottom: 14 }}>
          <Alert kind="s">{msg}</Alert>
        </div>
      )}
      <div className="g2">
        <div className="pnl">
          <div className="tbar">
            <label className="inp">
              <Icon n="search" s={18} />
              <input
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder={X.apps.search}
              />
            </label>
          </div>
          <div className="flt">
            {filters.map((k) => (
              <button
                key={k}
                className={filter === k ? "on" : ""}
                onClick={() => {
                  setFilter(k);
                  setSel(null);
                }}
              >
                {S.filter[k]}
                {k && counts[k] ? ` · ${counts[k]}` : ""}
              </button>
            ))}
          </div>
          {!shown ? (
            <span
              className="dv-sk"
              style={{ width: "100%", height: 160, borderRadius: 12 }}
            />
          ) : shown.length === 0 ? (
            <div className="empty">{S.none}</div>
          ) : (
            <div className="scroll">
              <table className="tbl">
                <thead>
                  <tr>
                    {S.cols.map((c, i) => (
                      <th key={i}>{c}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {pageRows.map((a) => (
                    <tr
                      key={a.id}
                      className={sel?.id === a.id ? "on" : ""}
                      onClick={() => open(a.id)}
                    >
                      <td>
                        <b>{a.code}</b>
                      </td>
                      <td>{a.full_name}</td>
                      <td>{a.id_number}</td>
                      <td>
                        {a.method === "VNEID"
                          ? "VNeID"
                          : `${S.match} ${Math.round(a.face_match ?? 0)}%`}
                      </td>
                      {/* GD-04 (chốt 28/11): hồ sơ đang chờ quá 24 giờ thì tô đỏ, hiện đã chờ bao lâu */}
                      <td>
                        {f.dt(a.submitted_at)}
                        {(a.status === "PENDING_REVIEW" ||
                          a.status === "WAITING_APPROVAL") &&
                          (() => {
                            const h = Math.floor(
                              (Date.now() -
                                new Date(a.submitted_at).getTime()) /
                                3600000,
                            );
                            return (
                              <small
                                style={{
                                  display: "block",
                                  color: h >= 24 ? "var(--bad)" : "var(--mu)",
                                  fontWeight: h >= 24 ? 700 : 400,
                                }}
                              >
                                {S.waited(h)}
                              </small>
                            );
                          })()}
                      </td>
                      <td>
                        <span className="lk">
                          {canActFor(mode, a.status) ? S.open : S.view}
                        </span>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          {shown && shown.length > 0 && (
            <Pager
              page={cur}
              pages={pages}
              onPage={setPg}
              info={X.apps.pageInfo(
                (cur - 1) * PER + 1,
                (cur - 1) * PER + pageRows.length,
                shown.length,
              )}
            />
          )}
        </div>

        <div
          className="pnl"
          style={{ alignSelf: "start", position: "sticky", top: 96 }}
        >
          {loadingSel ? (
            <span
              className="dv-sk"
              style={{ width: "100%", height: 300, borderRadius: 12 }}
            />
          ) : !sel ? (
            <div className="empty">{S.select}</div>
          ) : (
            <>
              <h3>
                {S.detail} {sel.code}
                <span
                  className={
                    "tag " +
                    (sel.status === "APPROVED"
                      ? "s"
                      : sel.status === "REJECTED"
                        ? "e"
                        : "w")
                  }
                >
                  {t.ui.lookup.status[sel.status] ?? sel.status}
                </span>
              </h3>
              <div className="ph">
                {(["front", "back", "face"] as const).map((k, i) => (
                  <figure
                    key={k}
                    title={sel.images[k] ? X.apps.zoom : undefined}
                    onClick={() => sel.images[k] && setZoom(sel.images[k]!)}
                  >
                    {sel.images[k] ? (
                      <>
                        <img
                          src={sel.images[k]!}
                          alt={S.photos[i]}
                          onError={(e) => {
                            e.currentTarget.parentElement?.classList.add(
                              "noimg",
                            );
                          }}
                        />
                        <figcaption className="alt">{S.photos[i]}</figcaption>
                      </>
                    ) : (
                      <figcaption>
                        {sel.method === "VNEID" && i === 0
                          ? S.noPhoto
                          : S.photos[i]}
                      </figcaption>
                    )}
                  </figure>
                ))}
              </div>
              <div className="kv">
                <div>
                  <span>{t.ui.open.fName}</span>
                  <b>{sel.full_name}</b>
                </div>
                <div>
                  <span>{t.ui.open.fId}</span>
                  <b>{sel.id_number}</b>
                </div>
                <div>
                  <span>{t.ui.open.fDob}</span>
                  <b>{dmy(sel.dob)}</b>
                </div>
                <div>
                  <span>{t.ui.open.fGender}</span>
                  <b>{sel.gender}</b>
                </div>
                <div>
                  <span>{t.ui.open.fAddr}</span>
                  <b>{sel.address}</b>
                </div>
                <div>
                  <span>{t.ui.open.fExp}</span>
                  <b>{dmy(sel.expiry)}</b>
                </div>
                <div>
                  <span>{S.phoneM}</span>
                  <b>{sel.phone}</b>
                </div>
                <div>
                  <span>{S.occupation}</span>
                  <b>{sel.occupation}</b>
                </div>
                <div>
                  <span>{S.purpose}</span>
                  <b>{sel.purpose}</b>
                </div>
                <div>
                  <span>{t.ui.lookup.branch}</span>
                  <b>{sel.branch.split(",")[0]}</b>
                </div>
                <div>
                  <span>{S.username}</span>
                  <b>{sel.username}</b>
                </div>
              </div>
              <h3 style={{ marginTop: 16 }}>{S.checks}</h3>
              <ul className="sec">
                {sel.method === "VNEID" ? (
                  <li className="ok">
                    <Icon n="check" s={16} />
                    {S.vneidSig}
                  </li>
                ) : (
                  <>
                    <li className={sel.checks.chip_ok ? "ok" : "w"}>
                      <Icon n={sel.checks.chip_ok ? "check" : "close"} s={16} />
                      {S.chip}
                    </li>
                    <li className="ok">
                      <Icon n="face" s={16} />
                      {S.match} {Math.round(sel.face_match ?? 0)}%
                    </li>
                  </>
                )}
                <li className={sel.checks.duplicate_id ? "w" : "ok"}>
                  <Icon
                    n={sel.checks.duplicate_id ? "close" : "check"}
                    s={16}
                  />
                  {sel.checks.duplicate_id ? S.dupBad : S.dup}
                </li>
                {/* GD-05 (chốt 28/11): đối chiếu danh sách cảnh báo (dữ liệu mẫu), khớp thì cờ đỏ và không cho đề xuất duyệt */}
                <li className={sel.watchlist?.hit ? "w" : "ok"}>
                  <Icon n={sel.watchlist?.hit ? "alert" : "check"} s={16} />
                  {sel.watchlist?.hit ? S.wlBad(sel.watchlist.list) : S.wl}
                </li>
              </ul>
              {sel.decisions.length > 0 && (
                <>
                  <h3 style={{ marginTop: 16 }}>{S.history}</h3>
                  <ol className="tl" style={{ marginTop: 0 }}>
                    {sel.decisions.map((d, i) => (
                      <li key={i} className="ok">
                        <i>
                          <Icon n="check" s={12} />
                        </i>
                        <div>
                          <b>
                            {S.decisions[d.decision] ?? d.decision} · {d.staff}
                          </b>
                          <span>
                            {f.dt(d.created_at)}
                            {d.note ? " · " + d.note : ""}
                          </span>
                        </div>
                      </li>
                    ))}
                  </ol>
                </>
              )}
              {canAct && (
                <div style={{ display: "grid", gap: 12, marginTop: 16 }}>
                  {mode === "review" ? (
                    <>
                      <h3 style={{ margin: 0 }}>{S.result}</h3>
                      <div className="rad">
                        {(
                          [
                            ["PROPOSE_APPROVE", S.propose, S.proposeSub],
                            ["NEEDS_INFO", S.needs, S.needsSub],
                            ["REJECT", S.reject, S.rejectSub],
                          ] as const
                        ).map(([k, b, s]) => (
                          <label key={k} className={decision === k ? "on" : ""}>
                            <input
                              type="radio"
                              name="dec"
                              checked={decision === k}
                              onChange={() => setDecision(k)}
                            />
                            <div>
                              <b>{b}</b>
                              <span>{s}</span>
                            </div>
                          </label>
                        ))}
                      </div>
                      <label className="fl">
                        <span>{S.note}</span>
                        <textarea
                          value={note}
                          onChange={(e) => setNote(e.target.value)}
                          placeholder={S.notePh}
                        />
                      </label>
                      <Alert>{err}</Alert>
                      <button
                        className="b"
                        disabled={busy}
                        onClick={() => submit()}
                      >
                        {S.sendKsv}
                      </button>
                    </>
                  ) : (
                    <>
                      {sel.locked_by && (
                        <Alert kind="w">{S.lockedBy(sel.locked_by)}</Alert>
                      )}
                      <label className="fl">
                        <span>{S.decideNote}</span>
                        <textarea
                          value={note}
                          onChange={(e) => setNote(e.target.value)}
                          placeholder={S.decideNotePh}
                        />
                      </label>
                      <Alert kind="i">{S.pwNote}</Alert>
                      <PinField
                        label={S.pin6}
                        len={6}
                        value={pin}
                        onChange={setPin}
                        autoFocus={false}
                      />
                      <Alert>{err}</Alert>
                      {/* Duyệt / Yêu cầu bổ sung (trả về GDV) / Từ chối; 2 nút sau bắt buộc ghi nội dung */}
                      <div
                        style={{
                          display: "grid",
                          gridTemplateColumns: "1fr 1fr 1fr",
                          gap: 10,
                        }}
                      >
                        <button
                          className="b"
                          disabled={
                            busy ||
                            pin.length < 6 ||
                            !!sel.locked_by ||
                            !!sel.watchlist?.hit
                          }
                          onClick={() => submit("APPROVE")}
                        >
                          {S.approve}
                        </button>
                        <button
                          className="b o"
                          disabled={
                            busy ||
                            pin.length < 6 ||
                            !note.trim() ||
                            !!sel.locked_by
                          }
                          onClick={() => submit("RETURN")}
                        >
                          {S.returnGdv}
                        </button>
                        <button
                          className="b o"
                          disabled={
                            busy ||
                            pin.length < 6 ||
                            !note.trim() ||
                            !!sel.locked_by
                          }
                          onClick={() => submit("DENY")}
                        >
                          {S.deny}
                        </button>
                      </div>
                    </>
                  )}
                </div>
              )}
              {!canAct && err && (
                <div style={{ marginTop: 12 }}>
                  <Alert>{err}</Alert>
                </div>
              )}
            </>
          )}
        </div>
      </div>
      {zoom && (
        <div className="lbx" onClick={() => setZoom("")}>
          <span>{X.apps.close} ✕</span>
          <img src={zoom} alt="" />
        </div>
      )}
    </>
  );
}

const PER = 10;
// Hàm canActFor: kiểm tra hồ sơ ở trạng thái này có xử lý được không
const canActFor = (mode: string, status: string) =>
  mode === "review"
    ? status === "PENDING_REVIEW"
    : status === "WAITING_APPROVAL";
