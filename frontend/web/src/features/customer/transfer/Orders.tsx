"use client";
// Mục "Lệnh chuyển": lệnh đang tạm giữ chờ Kiểm soát viên (hủy được, trả lời "Có phải bạn?"), đã thực hiện, đã hủy, không thành công.
// Đợt 30/11: bỏ kiểu chờ 24 giờ tự chạy, thay bằng tạm giữ theo điểm rủi ro (KS-08).
import { useCallback, useEffect, useState } from "react";
import { useCustomer } from "@/shared/auth/customer";
import { useTr } from "@/shared/i18n/transfer";
import Icon from "@/shared/ui/Icon";
import {
  Alert,
  PageBar,
  PageBox,
  useErr,
  useFmt,
  usePage,
} from "@/shared/ui/kit";
import { Modal } from "@/shared/ui/settings-kit";
import { toast } from "@/shared/toast";
import { BankMark, HoldAsk, showAcc, type Transfer } from "./common";

const FILTERS = ["HELD", "DONE", "CANCELLED", "FAILED"] as const;

// Component Orders: danh sách lệnh chuyển theo trạng thái
export default function Orders({ onChanged }: { onChanged: () => void }) {
  const L = useTr();
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const [st, setSt] = useState<(typeof FILTERS)[number]>("HELD");
  const [items, setItems] = useState<Transfer[] | null>(null);
  const [err, setErr] = useState("");
  const [ask, setAsk] = useState<Transfer | null>(null);

  const load = useCallback(() => {
    setItems(null);
    call<{ items: Transfer[] }>("/api/v1/customer/transfers?status=" + st)
      .then((r) => setItems(r.items))
      .catch((e) => setErr(errText(e)));
  }, [call, errText, st]);
  useEffect(() => {
    load();
  }, [load]);

  const pg = usePage(items, 10, st);
  // Hàm cancel: hủy lệnh đang chờ
  const cancel = async () => {
    if (!ask) return;
    try {
      await call(`/api/v1/customer/transfers/${ask.id}`, { method: "DELETE" });
      toast.ok(L.cancelOrder + " " + ask.ref);
      onChanged();
      load();
    } catch (x) {
      setErr(errText(x));
    }
    setAsk(null);
  };

  return (
    <div className="pnl tf-ord">
      <h3>{L.ordTitle}</h3>
      <div className="flt">
        {FILTERS.map((k) => (
          <button
            key={k}
            className={st === k ? "on" : ""}
            onClick={() => setSt(k)}
          >
            {L.flt[k]}
          </button>
        ))}
      </div>
      {err && <Alert>{err}</Alert>}
      <PageBox multi={pg.pages > 1} resetKey={st} className="tf-blist2">
        {!items ? (
          [0, 1].map((i) => (
            <span
              key={i}
              className="dv-sk"
              style={{ height: 72, borderRadius: 14 }}
            />
          ))
        ) : items.length === 0 ? (
          <div className="empty">
            <b>{L.noOrd}</b>
          </div>
        ) : (
          pg.rows!.map((t) => {
            return (
              <div key={t.id} className="tf-bi">
                <BankMark code={t.bank_code} s={40} />
                <div className="tf-bi-t">
                  <b>
                    {t.to_name} · {f.money(t.amount)}
                  </b>
                  <small>
                    {t.bank_name} · {showAcc(t.to_account_no)} · {t.ref}
                  </small>
                  <small className="tf-mu">
                    {t.status === "HELD"
                      ? L.heldAt(f.dt(t.created_at))
                      : t.status === "FAILED"
                        ? t.fail_reason
                        : f.dt(t.done_at ?? t.created_at)}
                  </small>
                  {t.status === "HELD" && <HoldAsk t={t} onReplied={load} />}
                </div>
                <div className="tf-bi-a">
                  {t.status === "HELD" ? (
                    <button className="b s o d" onClick={() => setAsk(t)}>
                      <Icon n="close" s={15} />
                      {L.cancelOrder}
                    </button>
                  ) : (
                    <span
                      className={
                        "tag " +
                        (t.status === "DONE"
                          ? "s"
                          : t.status === "FAILED"
                            ? "e"
                            : "")
                      }
                    >
                      {L.flt[t.status]}
                    </span>
                  )}
                </div>
              </div>
            );
          })
        )}
      </PageBox>
      <PageBar pg={pg} />
      {ask && (
        <Modal title={L.cancelOrder} danger onClose={() => setAsk(null)}>
          <p className="st-mt">
            {L.cancelAsk(f.money(ask.amount), ask.to_name)}
          </p>
          <div className="st-btns">
            <button className="b o" onClick={() => setAsk(null)}>
              {L.keep}
            </button>
            <button className="b d" onClick={cancel}>
              {L.cancelOrder}
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}
