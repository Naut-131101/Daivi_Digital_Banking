"use client";
// Trang Chuyển tiền (/transfer): 3 mục Chuyển tiền / Người thụ hưởng / Lệnh chuyển (nhớ mục trên địa chỉ ?tab=).
import { useCallback, useEffect, useState } from "react";
import { useCustomer } from "@/shared/auth/customer";
import { useTr } from "@/shared/i18n/transfer";
import { Alert, useErr } from "@/shared/ui/kit";
import CustomerShell from "@/features/customer/layout/CustomerShell";
import SendForm, { type Prefill } from "./SendForm";
import Beneficiaries from "./Beneficiaries";
import Orders from "./Orders";
import { rememberBanks, type BanksRes } from "./common";
import "./transfer.css";

const TABS = ["send", "ben", "orders"] as const;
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
  const [err, setErr] = useState("");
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
    const m = new URLSearchParams(location.search).get("tab");
    if (m && (TABS as readonly string[]).includes(m)) setTab(m as Tab);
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
  // Hàm sendTo: điền sẵn người nhận rồi chuyển sang mục Chuyển tiền
  const sendTo = (p: Prefill) => {
    setPrefill({ ...p, key: Date.now() });
    pick("send");
  };

  return (
    <div className="pg tf">
      <div className="hd">
        <div>
          <h1>{L.title}</h1>
          <p className="st-sub">{L.sub}</p>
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
      {err && <Alert>{err}</Alert>}
      {tab === "send" && (
        <SendForm
          banks={banks}
          prefill={prefill}
          onChanged={() => {
            loadBanks();
            loadHeld();
          }}
          onSeeAll={() => pick("ben")}
        />
      )}
      {tab === "ben" && (
        <Beneficiaries banks={banks?.items ?? []} onSend={sendTo} />
      )}
      {tab === "orders" && <Orders onChanged={loadHeld} />}
    </div>
  );
}
