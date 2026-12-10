"use client";
// Trang chủ của khách sau khi đăng nhập: số dư, tài khoản, giao dịch gần đây. Tài khoản và thẻ nằm ở khung ẩn bên phải (CardDrawer).
// Phần khung trang (menu, thanh trên, hết phiên) nằm ở CustomerShell.
import { useCallback, useEffect, useRef, useState } from "react";
import { apiGet } from "@/shared/api/client";
import type { HomeData, Txn, TxPage } from "@/shared/api/types";
import { useCustomer } from "@/shared/auth/customer";
import { useT } from "@/shared/i18n";
import Icon, { type IconName } from "@/shared/ui/Icon";
import { Alert, Pager, useErr, useFmt, useErrToast } from "@/shared/ui/kit";
import CardDrawer from "./CardDrawer";
import MyAccounts from "./MyAccounts";
import { useC4 } from "@/shared/i18n/cust4";
import Spending from "./Spending";
import CustomerShell from "@/features/customer/layout/CustomerShell";
import { Drum } from "@/features/landing/BankCard";
import MyQrModal from "@/features/customer/transfer/MyQrModal";
import { useRouter } from "next/navigation";
import { toast } from "@/shared/toast";
import { useTr } from "@/shared/i18n/transfer";
import "@/shared/ui/ui.css";

// Component Home: trang tổng quan (bọc trong khung trang khách)
export default function Home() {
  return (
    <CustomerShell>
      <HomeInner />
    </CustomerShell>
  );
}

// Component HomeInner: nội dung trang tổng quan
function HomeInner() {
  const { t, lang } = useT();
  const H = t.ui.home;
  const { customer, call } = useCustomer();
  const errText = useErr();
  const f = useFmt();
  const [data, setData] = useState<HomeData | null>(null);
  const [err, setErr] = useErrToast();
  // Mặc định ẩn số dư (mắt gạch chéo), khách tự bấm mắt để xem
  const [hide, setHide] = useState(true);
  const [tab, setTab] = useState(0);
  const [qrOpen, setQrOpen] = useState(false);
  const router = useRouter();
  const TR = useTr();
  const C4 = useC4();
  // Lịch sử giao dịch có chia trang: mỗi trang 5 giao dịch, gọi GET /customer/transactions
  const [page, setPage] = useState(1);
  const [txp, setTxp] = useState<TxPage | null>(null);
  const txH = useRef(0); // nhớ chiều cao lớn nhất của danh sách đã hiện (trang đủ 5 dòng)
  useEffect(() => {
    call<TxPage>(`/api/v1/customer/transactions?page=${page}&size=5`)
      .then(setTxp)
      .catch((e) => setErr(errText(e)));
  }, [call, errText, page]);

  // Hàm loadHome: tải dữ liệu trang chủ (gọi lại khi đổi tài khoản mặc định)
  const loadHome = useCallback(() => {
    call<HomeData>("/api/v1/customer/home")
      .then(setData)
      .catch((e) => setErr(errText(e)));
  }, [call, errText]);
  useEffect(() => {
    loadHome();
  }, [loadHome]);

  const c = data?.customer ?? customer!;
  const short = c.full_name
    .split(" ")
    .slice(-2)
    .map((w) => w[0] + w.slice(1).toLowerCase())
    .join(" ");
  // Tài khoản hiện trên thẻ số dư: tài khoản mặc định (U-15), backend đã xếp lên đầu
  const acc = data?.accounts.find((a) => a.is_default) ?? data?.accounts[0];
  const idc = data?.id_card;
  const pinExp = data?.security.pin_expires_at
    ? new Date(data.security.pin_expires_at)
    : null;
  // Hàm money: nút con mắt chỉ ẩn số dư tổng, còn giao dịch và thống kê vẫn hiện số
  const money = (n: number) => (hide ? "••••••" : f.money(n));

  return (
    <>
      <div className="pg home-pg">
        <div className="hd">
          <div>
            <h1>{H.hello(short)}</h1>
          </div>
          {data?.security.face_registered && (
            <span className="tag s">
              <Icon n="shield" s={13} />
              {H.verified}
            </span>
          )}
        </div>
        {/* U-13: CCCD sắp hết hạn (còn ≤ 30 ngày) hoặc đã hết hạn (tạm dừng chuyển tiền) */}
        {idc?.status === "EXPIRING" && (
          <Alert kind="w">
            {C4.idc.expiring(idc.days_left ?? 0, f.date(idc.expiry!))}
          </Alert>
        )}
        {idc?.status === "EXPIRED" && (
          <Alert>{C4.idc.expired(f.date(idc.expiry!))}</Alert>
        )}
        {/* U-10: PIN có hiệu lực 12 tháng, báo trước 7 ngày; quá hạn thì phải đổi PIN trước khi giao dịch */}
        {pinExp && pinExp.getTime() < Date.now() && (
          <Alert>{C4.pin.expired}</Alert>
        )}
        {pinExp &&
          pinExp.getTime() >= Date.now() &&
          pinExp.getTime() - Date.now() <= 7 * 86400000 && (
            <Alert kind="w">{C4.pin.soon(f.date(pinExp.toISOString()))}</Alert>
          )}
        {/* Trang chủ chỉ còn số dư và giao dịch; tài khoản và thẻ ở khung ẩn bên phải */}
        <div>
          <div>
            <div className="bal">
              <Drum className="drum" />
              <small>{H.total}</small>
              <div className="amt">
                {data ? (
                  money(data.total_balance)
                ) : (
                  <span
                    className="dv-sk"
                    style={{ width: 240, height: 40, borderRadius: 10 }}
                  />
                )}
                <button
                  onClick={() => setHide(!hide)}
                  aria-label={hide ? H.show : H.hide}
                >
                  <Icon n={hide ? "eyeoff" : "eye"} s={18} />
                </button>
              </div>
              <div className="acc">
                {H.payAcc} ·{" "}
                {acc
                  ? acc.account_no.replace(/(\d{4})(\d{4})(\d+)/, "$1 $2 $3")
                  : "…"}
              </div>
              <div className="acts">
                <button className="w" onClick={() => router.push("/transfer")}>
                  <Icon n="send" s={17} />
                  {H.transfer}
                </button>
                <button onClick={() => toast.info(TR.scanApp, 5000)}>
                  <Icon n="phone" s={17} />
                  {H.scan}
                </button>
                <button onClick={() => setQrOpen(true)}>
                  <Icon n="qr" s={17} />
                  {H.myQr}
                </button>
              </div>
            </div>

            <div className="tabs">
              <button
                className={tab === 0 ? "on" : ""}
                onClick={() => setTab(0)}
              >
                {H.tabTx}
              </button>
              <button
                className={tab === 1 ? "on" : ""}
                onClick={() => setTab(1)}
              >
                {H.tabSpend}
              </button>
            </div>
            {tab === 0 ? (
              <div className="pnl">
                <h3
                  style={{
                    display: "flex",
                    justifyContent: "space-between",
                    alignItems: "center",
                  }}
                >
                  {H.recent}
                  <a
                    className="lk"
                    style={{ fontSize: 13 }}
                    href="/history"
                    onClick={(e) => {
                      e.preventDefault();
                      router.push("/history");
                    }}
                  >
                    {lang === "en" ? "View all" : "Xem tất cả"}
                  </a>
                </h3>
                {!txp ? (
                  <Sk />
                ) : txp.total === 0 ? (
                  <div className="empty">
                    <b>{H.empty}</b>
                    {H.emptySub}
                  </div>
                ) : (
                  <>
                    {/* Giữ chiều cao đủ 1 trang (5 dòng) để đổi trang không làm trang bị kéo lên xuống */}
                    <div
                      className="tx-box"
                      ref={(el) => {
                        if (el && el.offsetHeight > txH.current) {
                          txH.current = el.offsetHeight;
                        }
                      }}
                      style={{
                        minHeight:
                          txp.total_pages > 1 && txH.current
                            ? txH.current
                            : undefined,
                      }}
                    >
                      {txp.items.map((x) => (
                        <TxRow key={x.ref} x={x} money={f.money} />
                      ))}
                    </div>
                    <Pager
                      page={txp.page}
                      pages={txp.total_pages}
                      onPage={setPage}
                      info={H.pageInfo(
                        (txp.page - 1) * txp.size + 1,
                        (txp.page - 1) * txp.size + txp.items.length,
                        txp.total,
                      )}
                    />
                  </>
                )}
              </div>
            ) : (
              <Spending monthIn={data?.month.in} monthOut={data?.month.out} />
            )}
          </div>
        </div>
      </div>
      <CardDrawer cards={data ? (data.cards ?? []) : null}>
        <MyAccounts hide={hide} onChanged={loadHome} />
      </CardDrawer>
      {qrOpen && <MyQrModal onClose={() => setQrOpen(false)} />}
    </>
  );
}

// Component Sk: khung xương khi đang tải giao dịch
function Sk() {
  return (
    <>
      {[0, 1, 2, 3].map((i) => (
        <div className="tx" key={i}>
          <i />
          <div>
            <span className="dv-sk" style={{ width: "60%", height: 14 }} />
          </div>
        </div>
      ))}
    </>
  );
}

// Component TxRow: một dòng giao dịch gần đây
function TxRow({ x, money }: { x: Txn; money: (n: number) => string }) {
  const { t, lang } = useT();
  const H = t.ui.home;
  const d = new Date(x.created_at);
  const now = new Date();
  const y = new Date(now);
  y.setDate(now.getDate() - 1);
  // Hàm same: kiểm tra 2 thời điểm có cùng ngày không
  const same = (a: Date, b: Date) => a.toDateString() === b.toDateString();
  const loc = lang === "vi" ? "vi-VN" : "en-GB";
  const when =
    (same(d, now)
      ? H.today
      : same(d, y)
        ? H.yesterday
        : d.toLocaleDateString(loc, { day: "2-digit", month: "2-digit" })) +
    ", " +
    d.toLocaleTimeString(loc, { hour: "2-digit", minute: "2-digit" });
  const inflow = x.direction === "CREDIT";
  const ic: IconName =
    x.channel === "QR"
      ? "qr"
      : x.channel === "CARD"
        ? "card"
        : x.channel === "COUNTER"
          ? "bank"
          : inflow
            ? "up"
            : "send";
  return (
    <div className="tx">
      <i className={inflow ? "in" : ""}>
        <Icon n={ic} s={18} />
      </i>
      <div>
        <b>{x.description}</b>
        <span>
          {when}
          {x.counterparty_bank ? " · " + x.counterparty_bank : ""}
        </span>
      </div>
      <em className={inflow ? "in" : ""}>
        {inflow ? "+" : "−"}
        {money(x.amount)}
      </em>
    </div>
  );
}
