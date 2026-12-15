"use client";
// Phần dùng chung của Chuyển tiền: kiểu dữ liệu, ô chọn ngân hàng, ô nhập số tiền, logo chữ của ngân hàng.
import { useEffect, useMemo, useRef, useState } from "react";
import { useCustomer } from "@/shared/auth/customer";
import { Alert, useErr, useErrToast } from "@/shared/ui/kit";
import Icon from "@/shared/ui/Icon";
import { useT } from "@/shared/i18n";
import { useTr } from "@/shared/i18n/transfer";
import { Modal } from "@/shared/ui/settings-kit";

// Các kiểu dữ liệu của phần chuyển tiền (giống dữ liệu backend trả về)
export type Bank = {
  code: string;
  bin: string;
  short_name: string;
  name: string;
  logo: string | null;
};
export type Rules = {
  per_tx: number;
  per_day: number;
  spent_today: number;
  remaining_today: number;
  face_from: number;
  face_daily: number;
  risk_warn: number;
  min: number;
};
export type BanksRes = { items: Bank[]; recent: string[]; rules: Rules };
export type Lookup = {
  bank_code: string;
  bank_name: string;
  bank_logo: string | null;
  account_no: string;
  holder_name: string;
  internal: boolean;
  card: boolean;
  saved: boolean;
};
export type Transfer = {
  id: string;
  ref: string;
  from_account_no: string;
  bank_code: string;
  bank_name: string;
  to_account_no: string;
  to_name: string;
  amount: number;
  fee: number;
  note: string;
  status: "DRAFT" | "HELD" | "DONE" | "CANCELLED" | "FAILED" | "EXPIRED";
  channel: string;
  otp_ok: boolean;
  face_required: boolean;
  face_ok: boolean;
  hold: boolean;
  release_at: string | null;
  save_beneficiary: boolean;
  fail_reason: string | null;
  created_at: string;
  expires_at: string;
  done_at: string | null;
  hold_reply: "ME" | "NOT_ME" | null; // khách đã trả lời "Có phải bạn?" chưa (lệnh bị tạm giữ, đợt 30/11)
};
export type OtpInfo = {
  phone: string;
  expires_in: number;
  resend_after: number;
  dev_otp?: string;
};
// risk chỉ có ở lúc tạo lệnh: điểm rủi ro và việc phải làm (PASS / FACE / HOLD), KS-08
export type TransferRes = {
  transfer: Transfer;
  internal: boolean;
  next: "" | "OTP" | "FACE" | "PIN";
  otp?: OtpInfo;
  risk?: { score: number; action: "PASS" | "FACE" | "HOLD" };
};
export type Beneficiary = {
  id: number;
  bank_code: string;
  bank_name: string;
  account_no: string;
  holder_name: string;
  nickname: string | null;
  created_at: string;
  last_used_at: string | null;
};

// Logo ngân hàng (ảnh từ VietQR). Chưa có ảnh / ảnh lỗi thì hiện chữ viết tắt trên nền màu.
const TONE: Record<string, string> = {
  DAIVI: "#1450A8",
  VCB: "#0E7A3B",
  BIDV: "#1B5E9E",
  CTG: "#C8102E",
  VBA: "#9B2335",
  TCB: "#E2231A",
  MB: "#1D3F94",
  ACB: "#1F4FB0",
  VPB: "#00A651",
  STB: "#0067AC",
  TPB: "#6B2C91",
  VIB: "#F28C00",
  HDB: "#E30613",
  SHB: "#F7941D",
  OCB: "#00843D",
};
const LOGO: Record<string, string> = {};
/** Hàm rememberBanks: ghi nhớ logo theo mã ngân hàng (gọi khi tải danh sách ngân hàng) để mọi nơi dùng BankMark đều hiện logo */
export function rememberBanks(list: Bank[]) {
  list.forEach((b) => {
    if (b.logo) LOGO[b.code] = b.logo;
  });
}
// Component BankMark: logo ngân hàng (không có ảnh thì hiện chữ viết tắt)
export function BankMark({ code, s = 36 }: { code: string; s?: number }) {
  const [bad, setBad] = useState(false);
  // DAIVI chưa có logo trong danh sách thì dùng logo chữ D của web
  const src =
    LOGO[code] ?? (code === "DAIVI" ? "/images/logo-d.png" : undefined);
  if (src && !bad)
    return (
      <i className="tf-bm img" style={{ width: s, height: s }}>
        <img src={src} alt={code} loading="lazy" onError={() => setBad(true)} />
      </i>
    );
  return (
    <i
      className="tf-bm"
      style={{
        width: s,
        height: s,
        background: TONE[code] ?? "#586A8A",
        fontSize: s * 0.3,
      }}
    >
      {code.slice(0, 3)}
    </i>
  );
}

/** Hàm plain: bỏ dấu, đổi chữ thường để tìm "vietcom", "ngoai thuong", "970436" đều ra */
const plain = (s: string) =>
  s
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/đ/gi, "d")
    .toLowerCase();

/** Component BankSelect: bấm mở hộp có ô tìm (tên, tên viết tắt, mã BIN, không cần dấu); ngân hàng chuyển gần đây ở trên cùng */
export function BankSelect({
  banks,
  recent = [],
  value,
  onChange,
  disabled,
}: {
  banks: Bank[];
  recent?: string[];
  value: string;
  onChange: (code: string) => void;
  disabled?: boolean;
}) {
  const L = useTr();
  const [open, setOpen] = useState(false);
  const [q, setQ] = useState("");
  const b = banks.find((x) => x.code === value);
  const list = useMemo(() => {
    const k = plain(q.trim());
    return k
      ? banks.filter((x) =>
          plain(
            x.short_name + " " + x.name + " " + x.code + " " + x.bin,
          ).includes(k),
        )
      : banks;
  }, [banks, q]);
  const rec = recent
    .map((c) => banks.find((x) => x.code === c))
    .filter((x): x is Bank => !!x);
  // Hàm pick: chọn ngân hàng rồi đóng hộp
  const pick = (c: string) => {
    onChange(c);
    setOpen(false);
  };
  return (
    <div className="fl">
      <span>{L.bank}</span>
      <button
        type="button"
        className="inp tf-bsel"
        disabled={disabled}
        onClick={() => {
          setQ("");
          setOpen(true);
        }}
      >
        {b ? (
          <>
            <BankMark code={b.code} s={26} />
            <b>{b.short_name}</b>
            <small>{b.name}</small>
          </>
        ) : (
          <em>{L.pickBank}</em>
        )}
        <Icon n="down" s={18} />
      </button>
      {open && (
        <Modal title={L.pickBank} onClose={() => setOpen(false)}>
          <div className="inp tf-bq">
            <Icon n="search" s={18} />
            <input
              autoFocus
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder={L.searchBank}
            />
          </div>
          {!q && rec.length > 0 && (
            <>
              <h5 className="tf-bh">{L.recentBanks}</h5>
              <div className="tf-brec">
                {rec.map((x) => (
                  <button
                    key={x.code}
                    type="button"
                    className={x.code === value ? "on" : ""}
                    onClick={() => pick(x.code)}
                  >
                    <BankMark code={x.code} s={40} />
                    <small>{x.short_name}</small>
                  </button>
                ))}
              </div>
              <h5 className="tf-bh">{L.allBanks(banks.length)}</h5>
            </>
          )}
          <div className="tf-blist">
            {list.length === 0 ? (
              <p className="tf-mu" style={{ padding: 12 }}>
                {L.noBank}
              </p>
            ) : (
              list.map((x) => (
                <button
                  key={x.code}
                  type="button"
                  className={x.code === value ? "on" : ""}
                  onClick={() => pick(x.code)}
                >
                  <BankMark code={x.code} />
                  <span>
                    <b>{x.short_name}</b>
                    <small>{x.name}</small>
                  </span>
                </button>
              ))
            )}
          </div>
        </Modal>
      )}
    </div>
  );
}

/** Component QuickAmounts: gợi ý số tiền nhanh, chưa nhập thì các mức hay dùng; đang gõ số nhỏ thì nhân lên (5 → 50.000 / 500.000 / 5.000.000) */
export function QuickAmounts({
  value,
  onPick,
}: {
  value: number;
  onPick: (n: number) => void;
}) {
  const { fmt } = useT();
  const list = !value
    ? [100000, 200000, 500000, 1000000, 2000000, 5000000]
    : value < 10000
      ? [value * 1000, value * 10000, value * 100000, value * 1000000].filter(
          (n) => n >= 10000 && n <= 9999999999,
        )
      : [];
  if (!list.length) return null;
  return (
    <div className="tf-qa">
      {list.map((n) => (
        <button key={n} type="button" onClick={() => onPick(n)}>
          {fmt(n)}
        </button>
      ))}
    </div>
  );
}

/** Component MoneyInput: ô nhập số tiền có dấu chấm ngăn cách hàng nghìn */
export function MoneyInput({
  value,
  onChange,
  placeholder,
  autoFocus,
  error,
  id,
}: {
  value: number;
  onChange: (n: number) => void;
  placeholder?: string;
  autoFocus?: boolean;
  error?: boolean;
  id?: string;
}) {
  const { fmt } = useT();
  const ref = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (autoFocus) ref.current?.focus();
  }, [autoFocus]);
  return (
    <div className={"inp tf-money" + (error ? " err" : "")}>
      <input
        id={id}
        ref={ref}
        inputMode="numeric"
        value={value ? fmt(value) : ""}
        placeholder={placeholder}
        onChange={(e) => {
          const d = e.target.value.replace(/\D/g, "").slice(0, 13);
          onChange(d ? Number(d) : 0);
        }}
      />
      <em>₫</em>
    </div>
  );
}

/** Hàm isCardNo: kiểm tra có phải số thẻ ATM nội địa không (9704…, 16 / 19 số) */
export const isCardNo = (s: string) => /^9704\d{12}(\d{3})?$/.test(s);
// Hàm maskCard: hiện số thẻ dạng che 9704 36** **** 3456
export const maskCard = (s: string) =>
  `${s.slice(0, 4)} ${s.slice(4, 6)}** **** ${s.slice(-4)}`;
// Hàm showAcc: số thẻ thì che bớt, số tài khoản thì giữ nguyên
export const showAcc = (s: string) => (isCardNo(s) ? maskCard(s) : s);

/** Component Line: dòng nhãn – giá trị trong bảng tóm tắt giao dịch / biên lai */
export function Line({
  k,
  v,
  strong,
}: {
  k: string;
  v: React.ReactNode;
  strong?: boolean;
}) {
  return (
    <div className={"tf-line" + (strong ? " st" : "")}>
      <span>{k}</span>
      <b>{v}</b>
    </div>
  );
}

// Component HoldAsk: hỏi khách "Có phải bạn thực hiện giao dịch này?" khi lệnh bị tạm giữ (U-20 bước 7, U-48).
//   - Đúng là tôi: báo cho Kiểm soát viên biết, lệnh vẫn chờ KSV giải phóng
//   - Không phải tôi: hỏi lại cho chắc, rồi backend hoàn tiền mọi lệnh đang giữ và khóa khẩn cấp tài khoản (U-32)
export function HoldAsk({
  t,
  onReplied,
}: {
  t: Transfer;
  onReplied: () => void;
}) {
  const L = useTr();
  const { call, end } = useCustomer();
  const errText = useErr();
  const [ask, setAsk] = useState(false);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useErrToast();
  // Hàm reply: gửi câu trả lời của khách lên backend
  const reply = async (answer: "ME" | "NOT_ME") => {
    setBusy(true);
    setErr("");
    try {
      await call(`/api/v1/customer/transfers/${t.id}/reply`, {
        method: "POST",
        body: { answer },
      });
      if (answer === "NOT_ME") {
        end("locked");
        return;
      } // tài khoản đã khóa thì đưa về trang đăng nhập
      onReplied();
    } catch (x) {
      setErr(errText(x));
    }
    setBusy(false);
    setAsk(false);
  };
  if (t.hold_reply === "ME") return <Alert kind="i">{L.repliedMe}</Alert>;
  return (
    <div className="tf-ask">
      <b>{L.askMe}</b>
      <div className="st-btns">
        <button className="b s" disabled={busy} onClick={() => reply("ME")}>
          {L.me}
        </button>
        <button
          className="b s o d"
          disabled={busy}
          onClick={() => setAsk(true)}
        >
          {L.notMe}
        </button>
      </div>
      {ask && (
        <Modal title={L.notMe} danger onClose={() => setAsk(false)}>
          <p className="st-mt">{L.notMeAsk}</p>
          <div className="st-btns">
            <button className="b o" onClick={() => setAsk(false)}>
              {L.keep}
            </button>
            <button
              className="b d"
              disabled={busy}
              onClick={() => reply("NOT_ME")}
            >
              {L.notMeOk}
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}
