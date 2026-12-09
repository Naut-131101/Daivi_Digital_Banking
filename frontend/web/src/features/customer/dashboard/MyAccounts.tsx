"use client";
// U-15 Danh sách tài khoản và số dư (nằm ở cột phải trang tổng quan).
// - Hiện số tài khoản, loại, trạng thái, số dư (ẩn / hiện theo nút con mắt của trang)
// - Tài khoản mặc định có nhãn "Mặc định"; bấm "Đặt mặc định" ở tài khoản khác thì hỏi PIN (PUT /customer/accounts/default)
// - Tối đa 5 tài khoản thanh toán; nút "Mở thêm tài khoản" hướng dẫn ra quầy (đủ 5 thì khóa nút)
import { useCallback, useEffect, useState } from "react";
import { useCustomer } from "@/shared/auth/customer";
import { useC4 } from "@/shared/i18n/cust4";
import type { Account } from "@/shared/api/types";
import Icon from "@/shared/ui/Icon";
import { Alert, useErr, useFmt } from "@/shared/ui/kit";
import { ConfirmModal } from "@/shared/ui/settings-kit";
import { toast } from "@/shared/toast";

// Kiểu AccList: kết quả GET /customer/accounts
type AccList = {
  items: (Account & { is_default: boolean })[];
  payment_count: number;
  payment_max: number;
};

// Component MyAccounts: khung "Tài khoản của tôi"
export default function MyAccounts({
  hide,
  onChanged,
}: {
  hide: boolean;
  onChanged?: () => void;
}) {
  const A = useC4().acc;
  const f = useFmt();
  const errText = useErr();
  const { call } = useCustomer();
  const [data, setData] = useState<AccList | null>(null);
  const [err, setErr] = useState("");
  const [pick, setPick] = useState<string | null>(null); // số tài khoản đang chờ nhập PIN để đặt mặc định

  const load = useCallback(() => {
    setErr("");
    call<AccList>("/api/v1/customer/accounts")
      .then(setData)
      .catch((e) => setErr(errText(e)));
  }, [call, errText]);
  useEffect(() => {
    load();
  }, [load]);

  // Hàm nice: tách số tài khoản thành nhóm 4 số cho dễ đọc
  const nice = (n: string) => n.replace(/(\d{4})(\d{4})(\d+)/, "$1 $2 $3");
  const full = !!data && data.payment_count >= data.payment_max;

  return (
    <div className="pnl">
      <h3
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
        }}
      >
        {A.title}
        {data && (
          <small style={{ fontSize: 12, fontWeight: 500, color: "var(--mu)" }}>
            {A.count(data.payment_count, data.payment_max)}
          </small>
        )}
      </h3>
      {/* Không lấy được dữ liệu thì báo lỗi và cho tải lại */}
      {err && (
        <>
          <Alert>{err}</Alert>
          <button className="b o s" onClick={load}>
            ↻
          </button>
        </>
      )}
      {!data && !err && (
        <span
          className="dv-sk"
          style={{ display: "block", height: 56, borderRadius: 12 }}
        />
      )}
      {data && (
        <div className="macc">
          {data.items.map((a) => (
            <div
              key={a.account_no}
              className={"macc-i" + (a.is_default ? " def" : "")}
            >
              <div>
                <b>
                  {nice(a.account_no)}
                  {a.is_default && (
                    <span className="tag s" style={{ marginLeft: 8 }}>
                      {A.def}
                    </span>
                  )}
                </b>
                <span>
                  {A.type[a.type] ?? a.type} ·{" "}
                  <em className={a.status === "ACTIVE" ? "" : "bad"}>
                    {A.st[a.status] ?? a.status}
                  </em>
                </span>
              </div>
              <div style={{ textAlign: "right" }}>
                <b>{hide ? "••••••" : f.money(a.balance)}</b>
                {!a.is_default &&
                  a.status === "ACTIVE" &&
                  a.type === "PAYMENT" && (
                    <button
                      className="lk"
                      onClick={() => setPick(a.account_no)}
                    >
                      {A.setDef}
                    </button>
                  )}
              </div>
            </div>
          ))}
        </div>
      )}
      {data && (
        <button
          className="b o"
          style={{ marginTop: 12 }}
          disabled={full}
          title={full ? A.full : undefined}
          onClick={() => toast.info(A.openInfo, 6000)}
        >
          <Icon n="plus" s={17} />
          {full ? A.full : A.open}
        </button>
      )}
      {pick && (
        <ConfirmModal
          title={A.defTitle}
          text={A.defText(nice(pick))}
          kind="pin"
          pinLen={6}
          button={A.setDef}
          onClose={() => setPick(null)}
          submit={async (pin) => {
            await call("/api/v1/customer/accounts/default", {
              method: "PUT",
              body: { account_no: pick, pin },
            });
            toast.ok(A.defOk(nice(pick)));
            load();
            onChanged?.();
          }}
        />
      )}
    </div>
  );
}
