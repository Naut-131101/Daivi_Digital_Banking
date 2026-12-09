"use client";
// Mục "Người thụ hưởng": danh sách đã lưu, tìm kiếm, thêm (tra tên qua NAPAS giả lập), đổi tên gợi nhớ, xóa, bấm Chuyển để chuyển ngay.
import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  type FormEvent,
} from "react";
import { useCustomer } from "@/shared/auth/customer";
import { useTr } from "@/shared/i18n/transfer";
import Icon from "@/shared/ui/Icon";
import {
  Alert,
  Field,
  PageBar,
  PageBox,
  useErr,
  useFmt,
  usePage,
} from "@/shared/ui/kit";
import { Modal } from "@/shared/ui/settings-kit";
import { toast } from "@/shared/toast";
import {
  BankMark,
  BankSelect,
  type Bank,
  type Beneficiary,
  type Lookup,
} from "./common";
import type { Prefill } from "./SendForm";

// Component Beneficiaries: danh sách người thụ hưởng
export default function Beneficiaries({
  banks,
  onSend,
}: {
  banks: Bank[];
  onSend: (p: Prefill) => void;
}) {
  const L = useTr();
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const [items, setItems] = useState<Beneficiary[] | null>(null);
  const [max, setMax] = useState(50);
  const [q, setQ] = useState("");
  const [err, setErr] = useState("");
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<Beneficiary | null>(null);
  const [deleting, setDeleting] = useState<Beneficiary | null>(null);

  const load = useCallback(() => {
    call<{ items: Beneficiary[]; max: number }>(
      "/api/v1/customer/beneficiaries",
    )
      .then((r) => {
        setItems(r.items);
        setMax(r.max);
      })
      .catch((e) => setErr(errText(e)));
  }, [call, errText]);
  useEffect(() => {
    load();
  }, [load]);

  const list = useMemo(() => {
    const k = q.trim().toLowerCase();
    if (!items || !k) return items;
    return items.filter((b) =>
      (
        b.holder_name +
        " " +
        (b.nickname ?? "") +
        " " +
        b.account_no +
        " " +
        b.bank_name
      )
        .toLowerCase()
        .includes(k),
    );
  }, [items, q]);

  const pg = usePage(list, 10, q);
  // Hàm del: xóa người thụ hưởng đang chọn
  const del = async () => {
    if (!deleting) return;
    try {
      await call(`/api/v1/customer/beneficiaries/${deleting.id}`, {
        method: "DELETE",
      });
      toast.ok(L.del + ": " + (deleting.nickname || deleting.holder_name));
      setDeleting(null);
      load();
    } catch (x) {
      setErr(errText(x));
      setDeleting(null);
    }
  };

  return (
    <div className="pnl tf-ben">
      <h3>
        {L.benTitle}
        <span className="tf-mu">
          {items ? L.benSub(items.length, max) : ""}
        </span>
      </h3>
      <div className="tf-bentop">
        <div className="inp">
          <Icon n="search" s={18} />
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder={L.benSearch}
          />
        </div>
        <button
          className="b s"
          onClick={() => setAdding(true)}
          disabled={!!items && items.length >= max}
        >
          <Icon n="plus" s={16} />
          {L.addBen}
        </button>
      </div>
      {err && <Alert>{err}</Alert>}
      <PageBox multi={pg.pages > 1} resetKey={q} className="tf-blist2">
        {!list ? (
          [0, 1, 2].map((i) => (
            <span
              key={i}
              className="dv-sk"
              style={{ height: 64, borderRadius: 14 }}
            />
          ))
        ) : list.length === 0 ? (
          <div className="empty">
            <b>{items?.length ? L.noMatch : L.noBen}</b>
          </div>
        ) : (
          pg.rows!.map((b) => (
            <div key={b.id} className="tf-bi">
              <BankMark code={b.bank_code} s={40} />
              <div className="tf-bi-t">
                <b>{b.nickname || b.holder_name}</b>
                <small>
                  {b.nickname ? b.holder_name + " · " : ""}
                  {b.bank_name} · {b.account_no}
                </small>
                <small className="tf-mu">
                  {b.last_used_at
                    ? L.lastUsed(f.date(b.last_used_at))
                    : L.never}
                </small>
              </div>
              <div className="tf-bi-a">
                <button
                  className="b s"
                  onClick={() =>
                    onSend({ bank_code: b.bank_code, account_no: b.account_no })
                  }
                >
                  <Icon n="send" s={15} />
                  {L.send}
                </button>
                <button
                  className="ib"
                  title={L.editNick}
                  aria-label={L.editNick}
                  onClick={() => setEditing(b)}
                >
                  <Icon n="edit" s={17} />
                </button>
                <button
                  className="ib tf-del"
                  title={L.del}
                  aria-label={L.del}
                  onClick={() => setDeleting(b)}
                >
                  <Icon n="trash" s={17} />
                </button>
              </div>
            </div>
          ))
        )}
      </PageBox>
      <PageBar pg={pg} />

      {adding && (
        <AddModal
          banks={banks}
          onClose={() => setAdding(false)}
          onDone={() => {
            setAdding(false);
            load();
          }}
        />
      )}
      {editing && (
        <NickModal
          b={editing}
          onClose={() => setEditing(null)}
          onDone={() => {
            setEditing(null);
            load();
          }}
        />
      )}
      {deleting && (
        <Modal title={L.del} danger onClose={() => setDeleting(null)}>
          <p className="st-mt">
            {L.delAsk(deleting.nickname || deleting.holder_name)}
          </p>
          <div className="st-btns">
            <button className="b o" onClick={() => setDeleting(null)}>
              {L.close}
            </button>
            <button className="b d" onClick={del}>
              {L.del}
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}

// Component AddModal: hộp thêm người thụ hưởng
function AddModal({
  banks,
  onClose,
  onDone,
}: {
  banks: Bank[];
  onClose: () => void;
  onDone: () => void;
}) {
  const L = useTr();
  const { call } = useCustomer();
  const errText = useErr();
  const [bank, setBank] = useState("DAIVI");
  const [acc, setAcc] = useState("");
  const [nick, setNick] = useState("");
  const [look, setLook] = useState<{
    busy: boolean;
    data: Lookup | null;
    err: string;
  }>({ busy: false, data: null, err: "" });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    if (!/^\d{6,19}$/.test(acc)) {
      setLook({ busy: false, data: null, err: "" });
      return;
    }
    setLook({ busy: true, data: null, err: "" });
    const id = setTimeout(() => {
      call<Lookup>("/api/v1/customer/transfers/lookup", {
        method: "POST",
        body: { bank_code: bank, account_no: acc },
      })
        .then((d) => setLook({ busy: false, data: d, err: "" }))
        .catch((e) => setLook({ busy: false, data: null, err: errText(e) }));
    }, 500);
    return () => clearTimeout(id);
  }, [bank, acc, call, errText]);
  // Hàm go: gửi người thụ hưởng mới lên backend
  const go = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      await call("/api/v1/customer/beneficiaries", {
        method: "POST",
        body: { bank_code: bank, account_no: acc, nickname: nick },
      });
      toast.ok(L.add + ": " + look.data?.holder_name);
      onDone();
    } catch (x) {
      setErr(errText(x));
      setBusy(false);
    }
  };
  return (
    <Modal title={L.addBen} onClose={onClose}>
      <form className="st-form" onSubmit={go}>
        <BankSelect banks={banks} value={bank} onChange={setBank} />
        <Field
          label={L.accNo}
          icon="card"
          value={acc}
          inputMode="numeric"
          maxLength={19}
          placeholder={L.accPh}
          error={!!look.err}
          onChange={(e) => setAcc(e.target.value.replace(/\D/g, ""))}
          hint={look.busy ? L.looking : look.err || undefined}
        />
        <div className={"tf-holder" + (look.data ? " on" : "")}>
          {look.data ? (
            <>
              <BankMark code={look.data.bank_code} s={30} />
              <div>
                <small>{L.holder}</small>
                <b>{look.data.holder_name}</b>
              </div>
            </>
          ) : (
            <span className="tf-ph">{L.holder}</span>
          )}
        </div>
        <Field
          label={L.nick}
          icon="user"
          value={nick}
          maxLength={40}
          placeholder={L.nickPh}
          onChange={(e) => setNick(e.target.value)}
        />
        {err && <Alert>{err}</Alert>}
        <div className="st-btns">
          <button type="button" className="b o" onClick={onClose}>
            {L.close}
          </button>
          <button className="b" disabled={busy || !look.data}>
            {L.add}
          </button>
        </div>
      </form>
    </Modal>
  );
}

// Component NickModal: hộp đổi tên gợi nhớ
function NickModal({
  b,
  onClose,
  onDone,
}: {
  b: Beneficiary;
  onClose: () => void;
  onDone: () => void;
}) {
  const L = useTr();
  const { call } = useCustomer();
  const errText = useErr();
  const [nick, setNick] = useState(b.nickname ?? "");
  const [err, setErr] = useState("");
  // Hàm go: lưu tên gợi nhớ mới
  const go = async (e: FormEvent) => {
    e.preventDefault();
    try {
      await call(`/api/v1/customer/beneficiaries/${b.id}`, {
        method: "PUT",
        body: { nickname: nick },
      });
      toast.ok(L.editNick);
      onDone();
    } catch (x) {
      setErr(errText(x));
    }
  };
  return (
    <Modal title={L.editNick} onClose={onClose}>
      <form className="st-form" onSubmit={go}>
        <p className="st-mt">
          {b.holder_name} · {b.bank_name} · {b.account_no}
        </p>
        <Field
          label={L.nick}
          icon="user"
          value={nick}
          maxLength={40}
          placeholder={L.nickPh}
          onChange={(e) => setNick(e.target.value)}
          autoFocus
        />
        {err && <Alert>{err}</Alert>}
        <div className="st-btns">
          <button type="button" className="b o" onClick={onClose}>
            {L.close}
          </button>
          <button className="b">{L.save}</button>
        </div>
      </form>
    </Modal>
  );
}
