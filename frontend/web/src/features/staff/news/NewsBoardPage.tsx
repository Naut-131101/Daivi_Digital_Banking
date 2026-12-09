"use client";
// AD-16 Bảng tin nội bộ: trang /staff/news.
// - Admin: lọc Đang hiện / Hết hạn / Đã gỡ, theo người nhận; đăng, sửa, ghim (tối đa 3), gỡ tin (không xóa); xem bao nhiêu người đã đọc.
// - GDV, KSV: chỉ thấy tin đang hiện gửi cho mình; tin chưa đọc có chấm xanh, bấm vào tin là đánh dấu đã đọc.
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { staffCall } from "@/shared/auth/staff";
import { useNews } from "@/shared/i18n/news";
import Icon from "@/shared/ui/Icon";
import { Alert, Field, PageBox, Pager, useFmt } from "@/shared/ui/kit";
import StaffShell, { useStaff } from "@/features/staff/layout/StaffShell";
import { toast } from "@/shared/toast";

// Kiểu News: một tin
export type News = {
  id: number;
  title: string;
  body: string | null;
  audience: string;
  author: string;
  created_at: string;
  state: "ACTIVE" | "EXPIRED" | "REMOVED";
  pinned: boolean;
  expires_at: string | null;
  updated_at: string | null;
  removed_at?: string | null;
  remove_reason?: string | null;
  read: boolean;
  reads: number;
  recipients: number;
};
// Kiểu NewsPage: một trang tin
export type NewsPage = {
  items: News[];
  total: number;
  page: number;
  size: number;
  total_pages: number;
  unread?: number;
};

// Component NewsBoardPage: trang bảng tin nội bộ
export default function NewsBoardPage() {
  const N = useNews();
  const [posting, setPosting] = useState(false);
  const [tick, setTick] = useState(0);
  return (
    <StaffShell
      title={N.title}
      sub={N.sub}
      actions={
        <AdminOnly>
          <button className="b s" onClick={() => setPosting(true)}>
            <Icon n="plus" s={18} />
            {N.post}
          </button>
        </AdminOnly>
      }
    >
      <Body tick={tick} />
      {posting && (
        <NewsForm
          onClose={() => setPosting(false)}
          onDone={() => {
            setPosting(false);
            setTick((t) => t + 1);
          }}
        />
      )}
    </StaffShell>
  );
}

// Component AdminOnly: chỉ hiện nội dung bên trong cho Admin
function AdminOnly({ children }: { children: React.ReactNode }) {
  const { me } = useStaff();
  return me.permissions.includes("announcement.manage") ? (
    <>{children}</>
  ) : null;
}

// Component Body: danh sách tin và các nút thao tác
function Body({ tick }: { tick: number }) {
  const N = useNews();
  const { me, fail, reloadNews } = useStaff();
  const admin = me.permissions.includes("announcement.manage");
  const [state, setState] = useState("ACTIVE");
  const [aud, setAud] = useState("");
  const [q, setQ] = useState("");
  const [kw, setKw] = useState("");
  const [page, setPage] = useState(1);
  const [data, setData] = useState<NewsPage | null>(null);
  const [err, setErr] = useState("");
  const [edit, setEdit] = useState<News | null>(null);
  const [remove, setRemove] = useState<News | null>(null);

  useEffect(() => {
    const id = setTimeout(() => setKw(q.trim()), 350);
    return () => clearTimeout(id);
  }, [q]);
  useEffect(() => {
    setPage(1);
  }, [state, aud, kw]);
  const load = useCallback(() => {
    const p = new URLSearchParams({
      page: String(page),
      size: "10",
      state,
      audience: aud,
      q: kw,
    });
    staffCall<NewsPage>("/api/v1/ops/announcements?" + p.toString())
      .then(setData)
      .catch((e) => setErr(fail(e)));
  }, [page, state, aud, kw, fail]);
  useEffect(() => {
    load();
  }, [load, tick]);

  // Hàm done: làm xong thì báo và tải lại
  const done = (m: string) => {
    toast.ok(m);
    load();
    reloadNews();
  };
  // Hàm pin: ghim / bỏ ghim tin
  const pin = async (n: News) => {
    try {
      await staffCall(`/api/v1/admin/announcements/${n.id}/pin`, {
        method: "POST",
        body: { pinned: !n.pinned },
      });
      done(n.pinned ? N.unpinnedOk : N.pinnedOk);
    } catch (x) {
      toast.err(fail(x));
    }
  };
  // Hàm read: đánh dấu đã đọc một tin
  const read = async (n: News) => {
    if (admin || n.read) return;
    try {
      await staffCall(`/api/v1/ops/announcements/${n.id}/read`, {
        method: "POST",
      });
      load();
      reloadNews();
    } catch {
      /* bỏ qua */
    }
  };
  // Hàm readAll: đánh dấu đã đọc hết
  const readAll = async () => {
    try {
      await staffCall("/api/v1/ops/announcements/read-all", { method: "POST" });
      load();
      reloadNews();
    } catch (x) {
      toast.err(fail(x));
    }
  };

  return (
    <div className="pnl nb">
      <div className="nb-bar">
        {admin && (
          <div className="flt">
            {["ACTIVE", "EXPIRED", "REMOVED"].map((k) => (
              <button
                key={k}
                className={state === k ? "on" : ""}
                onClick={() => setState(k)}
              >
                {N.states[k]}
              </button>
            ))}
          </div>
        )}
        <label className="inp nb-q">
          <Icon n="search" s={18} />
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder={N.search}
          />
        </label>
        {admin && (
          <select
            className="inp nb-aud"
            value={aud}
            onChange={(e) => setAud(e.target.value)}
          >
            {["", "ALL", "TELLER", "SUPERVISOR"].map((k) => (
              <option key={k} value={k}>
                {N.aud[k]}
              </option>
            ))}
          </select>
        )}
        {!admin && !!data?.unread && (
          <button className="b s o" onClick={readAll}>
            <Icon n="check" s={16} />
            {N.readAll}
          </button>
        )}
      </div>
      {err && <Alert>{err}</Alert>}
      {!data ? (
        <span
          className="dv-sk"
          style={{ width: "100%", height: 260, borderRadius: 14 }}
        />
      ) : data.total === 0 ? (
        <div className="empty">
          <b>{kw || aud ? N.noMatch : N.none}</b>
        </div>
      ) : (
        <>
          <PageBox
            multi={data.total_pages > 1}
            resetKey={`${state}|${aud}|${kw}`}
            className="nb-list"
          >
            {data.items.map((n) => (
              <NewsItem
                key={n.id}
                n={n}
                admin={admin}
                onOpen={() => read(n)}
                onPin={() => pin(n)}
                onEdit={() => setEdit(n)}
                onRemove={() => setRemove(n)}
              />
            ))}
          </PageBox>
          <Pager
            page={data.page}
            pages={data.total_pages}
            onPage={setPage}
            info={N.pageInfo(
              (data.page - 1) * data.size + 1,
              (data.page - 1) * data.size + data.items.length,
              data.total,
            )}
          />
        </>
      )}
      {edit && (
        <NewsForm
          item={edit}
          onClose={() => setEdit(null)}
          onDone={() => {
            setEdit(null);
            done(N.saved);
          }}
        />
      )}
      {remove && (
        <RemoveModal
          item={remove}
          onClose={() => setRemove(null)}
          onDone={() => {
            setRemove(null);
            done(N.removedOk);
          }}
        />
      )}
    </div>
  );
}

/** Component NewsItem: một tin, dùng cho trang Bảng tin và khung trên Tổng quan */
export function NewsItem({
  n,
  admin,
  compact,
  onOpen,
  onPin,
  onEdit,
  onRemove,
}: {
  n: News;
  admin: boolean;
  compact?: boolean;
  onOpen?: () => void;
  onPin?: () => void;
  onEdit?: () => void;
  onRemove?: () => void;
}) {
  const N = useNews();
  const f = useFmt();
  const meta = [
    N.by(n.author, f.dt(n.created_at)),
    N.to(N.aud[n.audience] ?? n.audience),
    n.expires_at && n.state !== "REMOVED" && N.until(f.date(n.expires_at)),
    n.updated_at && N.edited(f.dt(n.updated_at)),
    admin && n.state !== "REMOVED" && N.reads(n.reads, n.recipients),
  ]
    .filter(Boolean)
    .join(" · ");
  const unread = !admin && !n.read;
  return (
    <article
      className={
        "nb-i" +
        (n.pinned ? " pin" : "") +
        (unread ? " new" : "") +
        (n.state !== "ACTIVE" ? " off" : "")
      }
      onClick={onOpen}
    >
      <div className="nb-t">
        <b>
          {n.pinned && (
            <span className="nb-pin" title={N.pinned}>
              <Icon n="tack" s={14} />
            </span>
          )}
          {unread && <i className="nb-dot" aria-label={N.unread} />}
          {n.title}
        </b>
        {n.body && <p className={compact ? "cl" : ""}>{n.body}</p>}
        <small>{meta}</small>
        {n.state === "REMOVED" && n.removed_at && (
          <small className="nb-rm">
            {N.removed(f.dt(n.removed_at))}
            {n.remove_reason ? " · " + N.reason(n.remove_reason) : ""}
          </small>
        )}
      </div>
      {admin && !compact && n.state !== "REMOVED" && (
        <div className="nb-a" onClick={(e) => e.stopPropagation()}>
          {n.state === "ACTIVE" && (
            <button className="b s o" onClick={onPin}>
              <Icon n="tack" s={15} />
              {n.pinned ? N.unpin : N.pin}
            </button>
          )}
          <button className="b s o" onClick={onEdit}>
            <Icon n="edit" s={15} />
            {N.edit}
          </button>
          <button className="b s o nb-del" onClick={onRemove}>
            {N.remove}
          </button>
        </div>
      )}
    </article>
  );
}

/** Component NewsForm: hộp đăng tin mới / sửa tin */
export function NewsForm({
  item,
  onClose,
  onDone,
}: {
  item?: News;
  onClose: () => void;
  onDone: () => void;
}) {
  const N = useNews();
  const { fail } = useStaff();
  // Hàm day: lấy phần ngày của thời điểm (YYYY-MM-DD)
  const day = (iso: string | null) => {
    if (!iso) return "";
    const d = new Date(iso);
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
  };
  const [v, setV] = useState({
    title: item?.title ?? "",
    body: item?.body ?? "",
    audience: item?.audience ?? "ALL",
    expires_at: day(item?.expires_at ?? null),
    pinned: item?.pinned ?? false,
  });
  const [fe, setFe] = useState<Record<string, string>>({});
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // Hàm submit: gửi tin lên backend
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    setFe({});
    try {
      if (item)
        await staffCall("/api/v1/admin/announcements/" + item.id, {
          method: "PUT",
          body: v,
        });
      else {
        await staffCall("/api/v1/admin/announcements", {
          method: "POST",
          body: v,
        });
        toast.ok(N.posted);
      }
      onDone();
    } catch (x) {
      const d = (x as { details?: Record<string, string> }).details;
      if (d && typeof d === "object") setFe(d);
      setErr(fail(x));
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div className="wide">
        <h3>
          {item ? N.editTitle : N.newTitle}
          <button className="ib" onClick={onClose} aria-label={N.cancel}>
            <Icon n="close" s={18} />
          </button>
        </h3>
        <p style={{ textAlign: "left", margin: "6px 0 16px" }}>{N.formSub}</p>
        <form onSubmit={submit} style={{ textAlign: "left" }}>
          <Field
            label={N.fTitle}
            icon="news"
            value={v.title}
            maxLength={120}
            onChange={(e) => setV({ ...v, title: e.target.value })}
            error={!!fe.title}
            hint={fe.title}
            placeholder={N.fTitlePh}
            autoFocus
          />
          <label className="fl">
            <span>{N.fBody}</span>
            <textarea
              value={v.body}
              maxLength={1000}
              onChange={(e) => setV({ ...v, body: e.target.value })}
            />
          </label>
          {fe.body && (
            <small className="hint" style={{ color: "var(--bad)" }}>
              {fe.body}
            </small>
          )}
          <div className="fl">
            <span>{N.fAud}</span>
          </div>
          <div className="sx-seg dw-aud">
            {["ALL", "TELLER", "SUPERVISOR"].map((k) => (
              <label key={k} className={v.audience === k ? "on" : ""}>
                <input
                  type="radio"
                  name="aud"
                  checked={v.audience === k}
                  onChange={() => setV({ ...v, audience: k })}
                />
                {N.aud[k]}
              </label>
            ))}
          </div>
          <div className="sx-2" style={{ marginTop: 14, alignItems: "end" }}>
            <Field
              label={N.fExp}
              icon="clock"
              type="date"
              value={v.expires_at}
              onChange={(e) => setV({ ...v, expires_at: e.target.value })}
              error={!!fe.expires_at}
              hint={fe.expires_at ?? N.fExpHint}
            />
            <label className="nb-chk">
              <input
                type="checkbox"
                checked={v.pinned}
                onChange={(e) => setV({ ...v, pinned: e.target.checked })}
              />
              <span>{N.fPin}</span>
            </label>
          </div>
          {err && !Object.keys(fe).length && <Alert>{err}</Alert>}
          <div
            className="row"
            style={{
              display: "grid",
              gridTemplateColumns: "1fr 1fr",
              gap: 10,
              marginTop: 14,
            }}
          >
            <button type="button" className="b o" onClick={onClose}>
              {N.cancel}
            </button>
            <button className="b" disabled={busy}>
              {item ? N.save : N.post}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

/** Component RemoveModal: gỡ tin, hỏi xác nhận và nhập lý do (không bắt buộc). Tin không bị xóa hẳn. */
function RemoveModal({
  item,
  onClose,
  onDone,
}: {
  item: News;
  onClose: () => void;
  onDone: () => void;
}) {
  const N = useNews();
  const { fail } = useStaff();
  const [reason, setReason] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // Hàm go: gửi yêu cầu gỡ tin
  const go = async () => {
    setBusy(true);
    setErr("");
    try {
      await staffCall(`/api/v1/admin/announcements/${item.id}/remove`, {
        method: "POST",
        body: { reason },
      });
      onDone();
    } catch (x) {
      setErr(fail(x));
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="mdl" role="dialog" aria-modal="true">
      <div>
        <div
          className="ico"
          style={{ background: "var(--warnl)", color: "var(--warn)" }}
        >
          <Icon n="news" s={22} />
        </div>
        <h3>{N.removeTitle}</h3>
        <p>{N.removeAsk(item.title)}</p>
        <label className="fl" style={{ textAlign: "left" }}>
          <span>{N.removeReason}</span>
          <div className="inp">
            <input
              value={reason}
              maxLength={200}
              onChange={(e) => setReason(e.target.value)}
            />
          </div>
        </label>
        <Alert>{err}</Alert>
        <div className="row" style={{ marginTop: 12 }}>
          <button className="b o" onClick={onClose}>
            {N.cancel}
          </button>
          <button className="b d" disabled={busy} onClick={go}>
            {N.remove}
          </button>
        </div>
      </div>
    </div>
  );
}
