"use client";
// Trang Chuyển tiền (/transfer): 2 mục Chuyển tiền / Lệnh chuyển (nhớ mục trên địa chỉ ?tab=).
// Chốt 10/12: bỏ mục Người thụ hưởng, chọn người nhận ngay trong form; quản lý người thụ hưởng ở Cài đặt.
// Từ Cài đặt bấm "Chuyển" thì mở /transfer?bank=...&acc=... để điền sẵn người nhận.
import { useCallback, useEffect, useState } from "react";
import { useCustomer } from "@/shared/auth/customer";
import { useTr } from "@/shared/i18n/transfer";
import { useErr, useErrToast } from "@/shared/ui/kit";
import CustomerShell from "@/features/customer/layout/CustomerShell";
import SendForm, { type Prefill } from "./SendForm";
import Orders from "./Orders";
import { rememberBanks, type BanksRes } from "./common";
import "./transfer.css";

const TABS = ["send", "orders"] as const;
// Kiểu Tab: tên các mục của trang
type Tab = (typeof TABS)[number];

// Component TransferPage: trang chuyển tiền (bọc trong khung trang khách)
export default function TransferPage() {
  return (
    <CustomerShell>
      <Inner />
    </CustomerShell>
  );
}

// Component Inner: thanh chọn mục và nội dung mục đang chọn
function Inner() {
  const L = useTr();
  const { call } = useCustomer();
  const errText = useErr();
  const [tab, setTab] = useState<Tab>("send");
  const [banks, setBanks] = useState<BanksRes | null>(null);
  const [err, setErr] = useErrToast();
  const [prefill, setPrefill] = useState<Prefill | null>(null);
  const [held, setHeld] = useState(0);

  const loadBanks = useCallback(() => {
    call<BanksRes>("/api/v1/customer/banks")
      .then((r) => {
        rememberBanks(r.items);
        setBanks(r);
      })
      .catch((e) => setErr(errText(e)));
  }, [call, errText]);
  const loadHeld = useCallback(() => {
    call<{ items: unknown[] }>("/api/v1/customer/transfers?status=HELD")
      .then((r) => setHeld(r.items.length))
      .catch(() => {});
  }, [call]);
  useEffect(() => {
    loadBanks();
    loadHeld();
  }, [loadBanks, loadHeld]);
  useEffect(() => {
    const q = new URLSearchParams(location.search);
    const m = q.get("tab");
    if (m && (TABS as readonly string[]).includes(m)) setTab(m as Tab);
    // Mở từ Cài đặt > Người thụ hưởng: điền sẵn ngân hàng và số tài khoản
    const bank = q.get("bank");
    const acc = q.get("acc");
    if (bank && acc) {
      setPrefill({ bank_code: bank, account_no: acc, key: Date.now() });
      history.replaceState(null, "", location.pathname);
    }
  }, []);
  // Hàm pick: chọn mục và ghi lên thanh địa chỉ
  const pick = (k: Tab) => {
    setTab(k);
    history.replaceState(
      null,
      "",
      location.pathname + (k === "send" ? "" : "?tab=" + k),
    );
  };
  return (
    <div className="pg tf">
      <div className="hd">
        <div>
          <h1>{L.title}</h1>
        </div>
      </div>
      <div className="tabs tf-tabs">
        {TABS.map((k) => (
          <button
            key={k}
            className={tab === k ? "on" : ""}
            onClick={() => pick(k)}
          >
            {L.tabs[k]}
            {k === "orders" && held > 0 && <em className="tf-cnt">{held}</em>}
          </button>
        ))}
      </div>
      {tab === "send" && (
        <SendForm
          banks={banks}
          prefill={prefill}
          onChanged={() => {
            loadBanks();
            loadHeld();
          }}
        />
      )}
      {tab === "orders" && <Orders onChanged={loadHeld} />}
    </div>
  );
}
