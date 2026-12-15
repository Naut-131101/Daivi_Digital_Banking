"use client";
// Mục "Chuyển tiền": bước 1 nhập thông tin → bước 2 xác thực (OTP → khuôn mặt qua app nếu cần → PIN) → bước 3 biên lai.
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type FormEvent,
} from "react";
import { useRouter } from "next/navigation";
import { ApiError } from "@/shared/api/client";
import type { HomeData } from "@/shared/api/types";
import { useCustomer } from "@/shared/auth/customer";
import { useT } from "@/shared/i18n";
import { moneyWordsVi, useTr } from "@/shared/i18n/transfer";
import Icon from "@/shared/ui/Icon";
import {
  Alert,
  Check,
  Field,
  OtpBlock,
  QrImage,
  mmss,
  useCountdown,
  useErr,
  useFmt,
  useErrToast,
} from "@/shared/ui/kit";
import { PinField } from "@/shared/ui/settings-kit";
import { toast } from "@/shared/toast";
import {
  BankMark,
  BankSelect,
  HoldAsk,
  Line,
  MoneyInput,
  QuickAmounts,
  isCardNo,
  showAcc,
  type Beneficiary,
  type BanksRes,
  type Lookup,
  type OtpInfo,
  type TransferRes,
} from "./common";

// Kiểu Prefill: thông tin điền sẵn khi chuyển từ mục khác sang
export type Prefill = {
  bank_code: string;
  account_no: string;
  amount?: number;
  note?: string;
  key?: number;
};

// Hàm newKey: tạo khóa ngẫu nhiên để backend không tạo trùng giao dịch khi bấm 2 lần
const newKey = () =>
  Math.random().toString(36).slice(2) + Date.now().toString(36);

// Component SendForm: form chuyển tiền 3 bước
export default function SendForm({
  banks,
  prefill,
  onChanged,
}: {
  banks: BanksRes | null;
  prefill: Prefill | null;
  onChanged: () => void;
}) {
  const L = useTr();
  const { lang } = useT();
  const f = useFmt();
  const { call, customer } = useCustomer();
  const errText = useErr();
  const [home, setHome] = useState<HomeData | null>(null);
  const [bens, setBens] = useState<Beneficiary[] | null>(null);
  // Bước 1: chuyển tới số tài khoản (chọn ngân hàng) hoặc tới số thẻ ATM nội địa (tự nhận ngân hàng theo 6 số đầu)
  const [mode, setMode] = useState<"acc" | "card">("acc");
  const [bank, setBank] = useState("DAIVI");
  const [acc, setAcc] = useState("");
  const [look, setLook] = useState<{
    busy: boolean;
    data: Lookup | null;
    err: string;
  }>({ busy: false, data: null, err: "" });
  const [amount, setAmount] = useState(0);
  const [note, setNote] = useState("");
  const [save, setSave] = useState(false);
  const [nick, setNick] = useState("");
  const [idem, setIdem] = useState(newKey);
  // Bước 2–3
  const [tr, setTr] = useState<TransferRes | null>(null);
  const [otp, setOtp] = useState<OtpInfo | null>(null);
  const [err, setErr] = useErrToast();
  const [busy, setBusy] = useState(false);
  // Ô tìm trong khung Người thụ hưởng bên phải
  const [bq, setBq] = useState("");

  const loadSide = useCallback(() => {
    call<HomeData>("/api/v1/customer/home")
      .then(setHome)
      .catch(() => {});
    call<{ items: Beneficiary[] }>("/api/v1/customer/beneficiaries")
      .then((r) => setBens(r.items))
      .catch(() => setBens([]));
  }, [call]);
  useEffect(() => {
    loadSide();
  }, [loadSide]);

  // Chọn từ danh sách người thụ hưởng / mục khác chuyển sang
  useEffect(() => {
    if (!prefill) return;
    setTr(null);
    setErr("");
    setMode("acc");
    setBank(prefill.bank_code);
    setAcc(prefill.account_no);
    if (prefill.amount) setAmount(prefill.amount);
    if (prefill.note) setNote(prefill.note);
  }, [prefill]);

  // Tra tên người nhận khi đã có ngân hàng và số tài khoản (chờ người dùng gõ xong 0,5 giây)
  useEffect(() => {
    const a = acc.replace(/\s/g, "");
    const ok =
      mode === "card"
        ? /^9704\d{12}(\d{3})?$/.test(a)
        : !!bank && /^\d{6,19}$/.test(a);
    if (!ok) {
      setLook({ busy: false, data: null, err: "" });
      return;
    }
    setLook({ busy: true, data: null, err: "" });
    const id = setTimeout(() => {
      call<Lookup>("/api/v1/customer/transfers/lookup", {
        method: "POST",
        body: { bank_code: mode === "card" ? "" : bank, account_no: a },
      })
        .then((d) => setLook({ busy: false, data: d, err: "" }))
        .catch((e) => setLook({ busy: false, data: null, err: errText(e) }));
    }, 500);
    return () => clearTimeout(id);
  }, [mode, bank, acc, call, errText]);
  // Số thẻ: nhận ngân hàng ngay từ 6 số đầu khi đang gõ
  const cardBank =
    mode === "card" && acc.length >= 6
      ? banks?.items.find((b) => b.bin === acc.slice(0, 6))
      : undefined;

  const acct = home?.accounts[0];
  const rules = banks?.rules;
  const amtErr = !amount
    ? ""
    : rules && amount < rules.min
      ? L.amountMin(f.money(rules.min))
      : acct && amount > acct.balance
        ? L.overBal
        : rules && amount > rules.per_tx
          ? L.overTx
          : rules && amount > rules.remaining_today
            ? L.overDay
            : "";
  const needFace =
    !!rules &&
    amount > 0 &&
    (amount >= rules.face_from ||
      rules.spent_today + amount > rules.face_daily);
  const myName = useMemo(
    () =>
      (customer?.full_name ?? "")
        .normalize("NFD")
        .replace(/[̀-ͯ]/g, "")
        .replace(/đ/g, "d")
        .replace(/Đ/g, "D")
        .toUpperCase(),
    [customer],
  );
  const canNext =
    !!look.data && amount > 0 && !amtErr && !busy && note.length <= 140;

  // Hàm create: bước 1, gửi thông tin chuyển tiền lên backend
  const create = async (e: FormEvent) => {
    e.preventDefault();
    if (!canNext || !look.data) return;
    setBusy(true);
    setErr("");
    try {
      const r = await call<TransferRes>("/api/v1/customer/transfers", {
        method: "POST",
        body: {
          bank_code: look.data.card ? "" : look.data.bank_code,
          account_no: look.data.account_no,
          amount,
          note: note.trim(),
          save_beneficiary: save && !look.data.saved && !look.data.card,
          nickname: save ? nick.trim() : "",
          idem_key: idem,
        },
      });
      setTr(r);
      setOtp(r.otp ?? null);
    } catch (x) {
      setErr(errText(x));
    }
    setBusy(false);
  };

  // Hàm reset: làm giao dịch mới (có thể giữ lại người nhận)
  const reset = (keepRecipient = false) => {
    setTr(null);
    setOtp(null);
    setErr("");
    setIdem(newKey());
    if (!keepRecipient) {
      setAcc("");
      setAmount(0);
      setNote("");
      setSave(false);
      setNick("");
    }
    loadSide();
    onChanged();
  };

  const step = !tr ? 0 : tr.transfer.status === "DRAFT" ? 1 : 2;
  // Sang bước mới: cuộn lên đầu trang; xong giao dịch thì tải lại số dư, hạn mức, người nhận gần đây
  const top = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = top.current;
    if (el && el.getBoundingClientRect().top < 0)
      window.scrollTo({
        top: window.scrollY + el.getBoundingClientRect().top - 90,
        behavior: "smooth",
      });
    if (step === 2) {
      loadSide();
      onChanged();
    }
  }, [step]);

  return (
    <div className="g2 tf-g" ref={top}>
      <div className="pnl tf-main">
        <ol className="tf-steps">
          {L.steps.map((s, i) => (
            <li key={s} className={i < step ? "ok" : i === step ? "on" : ""}>
              <i>{i < step ? <Icon n="check" s={14} /> : i + 1}</i>
              <span>{s}</span>
            </li>
          ))}
        </ol>

        {step === 0 && (
          <form onSubmit={create} className="tf-form">
            <div className="tf-mode" role="tablist">
              {(["acc", "card"] as const).map((m) => (
                <button
                  key={m}
                  type="button"
                  role="tab"
                  aria-selected={mode === m}
                  className={mode === m ? "on" : ""}
                  onClick={() => {
                    if (mode !== m) {
                      setMode(m);
                      setAcc("");
                    }
                  }}
                >
                  <Icon n={m === "acc" ? "bank" : "card"} s={16} />
                  {m === "acc" ? L.modeAcc : L.modeCard}
                </button>
              ))}
            </div>
            {mode === "acc" ? (
              <>
                <BankSelect
                  banks={banks?.items ?? []}
                  recent={banks?.recent}
                  value={bank}
                  onChange={(b) => {
                    setBank(b);
                  }}
                />
                <Field
                  label={L.accNo}
                  icon="card"
                  value={acc}
                  inputMode="numeric"
                  placeholder={L.accPh}
                  maxLength={19}
                  error={!!look.err}
                  onChange={(e) => setAcc(e.target.value.replace(/\D/g, ""))}
                  hint={look.busy ? L.looking : look.err || undefined}
                />
              </>
            ) : (
              <Field
                label={L.cardNo}
                icon="card"
                value={acc.replace(/(\d{4})(?=\d)/g, "$1 ")}
                inputMode="numeric"
                placeholder={L.cardPh}
                maxLength={23}
                error={!!look.err}
                onChange={(e) =>
                  setAcc(e.target.value.replace(/\D/g, "").slice(0, 19))
                }
                right={
                  cardBank ? (
                    <span className="tf-cb">
                      <BankMark code={cardBank.code} s={24} />
                    </span>
                  ) : undefined
                }
                hint={
                  look.busy
                    ? L.looking
                    : look.err ||
                      (cardBank
                        ? L.cardBank(cardBank.short_name)
                        : acc.length >= 6
                          ? L.cardUnknown
                          : undefined)
                }
              />
            )}
            <div className={"tf-holder" + (look.data ? " on" : "")}>
              {look.data ? (
                <>
                  <BankMark code={look.data.bank_code} s={34} />
                  <div>
                    <small>{L.holder}</small>
                    <b>{look.data.holder_name}</b>
                  </div>
                  <span className="tag">
                    {look.data.internal
                      ? L.internalTag
                      : look.data.card
                        ? L.cardTag
                        : L.napasTag}
                  </span>
                  {look.data.saved && (
                    <span className="tag s">{L.savedTag}</span>
                  )}
                </>
              ) : (
                <span className="tf-ph">{L.holder}</span>
              )}
            </div>
            <label className="fl">
              <span>{L.amount}</span>
              <MoneyInput
                value={amount}
                onChange={setAmount}
                placeholder={L.amountPh}
                error={!!amtErr}
              />
              <QuickAmounts value={amount} onPick={setAmount} />
              <small className={"hint" + (amtErr ? " tf-bad" : "")}>
                {amtErr ||
                  (lang === "vi" && amount
                    ? moneyWordsVi(amount)
                    : acct
                      ? `${L.balance}: ${f.money(acct.balance)}`
                      : " ")}
              </small>
            </label>
            <label className="fl">
              <span>{L.note}</span>
              <div className="inp">
                <Icon n="chat" s={18} />
                <input
                  value={note}
                  maxLength={140}
                  placeholder={L.notePh(myName)}
                  onChange={(e) => setNote(e.target.value)}
                />
                <em className="tf-cnt2">{L.noteCount(note.length)}</em>
              </div>
            </label>
            {look.data && !look.data.saved && !look.data.card && (
              <>
                <Check checked={save} onChange={setSave}>
                  {L.saveBen}
                </Check>
                {save && (
                  <Field
                    label={L.nick}
                    icon="user"
                    value={nick}
                    maxLength={40}
                    placeholder={L.nickPh}
                    onChange={(e) => setNick(e.target.value)}
                  />
                )}
              </>
            )}
            {needFace && rules && (
              <Alert kind="i">{L.needFace(f.money(rules.face_from))}</Alert>
            )}
            <button className="b" disabled={!canNext}>
              {L.next}
              <span className="tf-fw">
                <Icon n="chev" s={16} />
              </span>
            </button>
          </form>
        )}

        {step === 1 && tr && (
          <Verify
            tr={tr}
            otp={otp}
            setOtp={setOtp}
            onUpdate={setTr}
            onCancel={() => reset(true)}
          />
        )}
        {step === 2 && tr && (
          <Receipt
            tr={tr}
            onNew={() => reset(false)}
            onCancelled={() => reset(false)}
          />
        )}
      </div>

      <aside className="tf-side">
        <div className="pnl tf-src">
          <small>{L.from}</small>
          <b>
            {acct
              ? acct.account_no.replace(/(\d{4})(\d{4})(\d+)/, "$1 $2 $3")
              : "…"}
          </b>
          <div className="tf-bal">
            <span>{L.balance}</span>
            <em>{acct ? f.money(acct.balance) : "…"}</em>
          </div>
          {rules && (
            <div className="tf-lim">
              <div>
                <span>{L.perTx}</span>
                <b>{f.money(rules.per_tx)}</b>
              </div>
              <div>
                <span>{L.leftToday}</span>
                <b>{f.money(rules.remaining_today)}</b>
              </div>
              <div className="tf-limbar">
                <i
                  style={{
                    width:
                      Math.min(
                        100,
                        (rules.spent_today / Math.max(rules.per_day, 1)) * 100,
                      ) + "%",
                  }}
                />
              </div>
              <div>
                <span>{L.fee}</span>
                <b className="ok">{L.free}</b>
              </div>
            </div>
          )}
        </div>
        {/* Chốt 10/12: chọn người thụ hưởng ngay ở đây (bỏ mục riêng), bấm là điền sẵn vào form */}
        <div className="pnl tf-quick">
          <h3>{L.tabs.ben}</h3>
          {bens && bens.length > 5 && (
            <label className="inp tf-qs">
              <Icon n="search" s={16} />
              <input
                value={bq}
                onChange={(e) => setBq(e.target.value)}
                placeholder={L.benSearch}
              />
            </label>
          )}
          {!bens ? (
            <span
              className="dv-sk"
              style={{ width: "100%", height: 120, borderRadius: 12 }}
            />
          ) : bens.length === 0 ? (
            <p className="tf-mu">{L.noQuick}</p>
          ) : (
            <div className="tf-qlist">
              {bens
                .filter((b) => {
                  const k = bq.trim().toLowerCase();
                  return (
                    !k ||
                    [b.nickname, b.holder_name, b.account_no, b.bank_name].some(
                      (v) => (v ?? "").toLowerCase().includes(k),
                    )
                  );
                })
                .map((b) => (
                  <button
                    key={b.id}
                    className={
                      "tf-qi" +
                      (bank === b.bank_code &&
                      acc.replace(/\s/g, "") === b.account_no
                        ? " on"
                        : "")
                    }
                    disabled={step !== 0}
                    onClick={() => {
                      setMode("acc");
                      setBank(b.bank_code);
                      setAcc(b.account_no);
                      if (
                        top.current &&
                        top.current.getBoundingClientRect().top < 0
                      )
                        top.current.scrollIntoView({ behavior: "smooth" });
                    }}
                  >
                    <BankMark code={b.bank_code} s={34} />
                    <span>
                      <b>{b.nickname || b.holder_name}</b>
                      <small>
                        {b.bank_name} · {b.account_no}
                      </small>
                    </span>
                  </button>
                ))}
            </div>
          )}
        </div>
      </aside>
    </div>
  );
}

// ---------- Bước 2: OTP → khuôn mặt → PIN ----------

// Component Verify: bước 2 xác thực (OTP, khuôn mặt, PIN)
function Verify({
  tr,
  otp,
  setOtp,
  onUpdate,
  onCancel,
}: {
  tr: TransferRes;
  otp: OtpInfo | null;
  setOtp: (o: OtpInfo) => void;
  onUpdate: (t: TransferRes) => void;
  onCancel: () => void;
}) {
  const L = useTr();
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const t = tr.transfer;
  const [code, setCode] = useState("");
  const [pin, setPin] = useState("");
  const [err, setErr] = useErrToast();
  const [busy, setBusy] = useState(false);
  const [expired, setExpired] = useState(false);
  const [sent, setSent] = useState(0);
  const [face, setFace] = useState<{
    qr: string;
    exp: number;
    key: number;
  } | null>(null);
  const faceLeft = useCountdown(face?.exp ?? 0, face?.key ?? 0);

  // Hàm fail: hiện lỗi và tắt trạng thái đang xử lý
  const fail = (x: unknown) => {
    if (x instanceof ApiError && x.code === "TRANSFER_EXPIRED")
      setExpired(true);
    else setErr(errText(x));
  };

  // Hàm verifyOtp: gửi mã OTP
  const verifyOtp = async (v: string) => {
    setBusy(true);
    setErr("");
    try {
      onUpdate(
        await call<TransferRes>(`/api/v1/customer/transfers/${t.id}/otp`, {
          method: "POST",
          body: { otp: v },
        }),
      );
    } catch (x) {
      fail(x);
      setCode("");
    }
    setBusy(false);
  };
  // Hàm resend: gửi lại mã OTP
  const resend = async () => {
    setErr("");
    try {
      setOtp(
        await call<OtpInfo>(`/api/v1/customer/transfers/${t.id}/resend-otp`, {
          method: "POST",
        }),
      );
      setSent((s) => s + 1);
      setCode("");
    } catch (x) {
      fail(x);
    }
  };

  // Bước khuôn mặt: tạo QR, rồi hỏi trạng thái mỗi 2 giây đến khi app báo đã xác thực
  const startFace = useCallback(async () => {
    setErr("");
    try {
      const r = await call<{ qr: string; expires_in: number }>(
        `/api/v1/customer/transfers/${t.id}/face`,
        { method: "POST" },
      );
      setFace({ qr: r.qr, exp: r.expires_in, key: Date.now() });
    } catch (x) {
      fail(x);
    }
  }, [call, t.id]);
  const started = useRef(false);
  useEffect(() => {
    if (tr.next !== "FACE") return;
    if (!started.current) {
      started.current = true;
      startFace();
    }
    const id = setInterval(() => {
      call<TransferRes>(`/api/v1/customer/transfers/${t.id}`)
        .then((r) => {
          if (r.next !== "FACE") onUpdate(r);
          if (r.transfer.status === "EXPIRED") setExpired(true);
        })
        .catch(() => {});
    }, 2000);
    return () => clearInterval(id);
  }, [tr.next, t.id, call, onUpdate, startFace]);

  // Hàm confirm: gửi PIN để hoàn tất giao dịch
  const confirm = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setErr("");
    try {
      const r = await call<TransferRes>(
        `/api/v1/customer/transfers/${t.id}/confirm`,
        { method: "POST", body: { pin } },
      );
      onUpdate(r);
      if (r.transfer.status === "DONE") toast.ok(L.doneTitle);
      else if (r.transfer.status === "HELD") toast.warn(L.heldTitle);
    } catch (x) {
      fail(x);
      setPin("");
    }
    setBusy(false);
  };
  // Hàm cancel: hủy giao dịch đang làm
  const cancel = async () => {
    try {
      await call(`/api/v1/customer/transfers/${t.id}`, { method: "DELETE" });
    } catch {
      /* lệnh đã hết hạn thì bỏ qua */
    }
    onCancel();
  };

  return (
    <div className="tf-verify">
      <div className="tf-sum">
        <div className="tf-amt">
          <small>{L.amount}</small>
          <b>{f.money(t.amount)}</b>
        </div>
        <Line k={L.to} v={t.to_name} />
        <Line
          k={L.at}
          v={
            <span className="tf-bk">
              <BankMark code={t.bank_code} s={20} />
              {t.bank_name}
            </span>
          }
        />
        <Line
          k={isCardNo(t.to_account_no) ? L.cardNoShort : L.account}
          v={showAcc(t.to_account_no)}
        />
        <Line k={L.note} v={t.note} />
        <Line k={L.fee} v={L.free} />
      </div>

      {expired ? (
        <>
          <Alert kind="w">{L.expired}</Alert>
          <button className="b" onClick={onCancel}>
            {L.back}
          </button>
        </>
      ) : (
        <>
          {tr.risk?.action === "FACE" && (
            <Alert kind="w">{L.riskFace(tr.risk.score)}</Alert>
          )}
          <ol className="tf-auth">
            <li className={t.otp_ok ? "ok" : "on"}>
              <i>{t.otp_ok ? <Icon n="check" s={13} /> : "1"}</i>OTP
            </li>
            {t.face_required && (
              <li className={t.face_ok ? "ok" : tr.next === "FACE" ? "on" : ""}>
                <i>{t.face_ok ? <Icon n="check" s={13} /> : "2"}</i>
                {L.faceStep}
              </li>
            )}
            <li className={tr.next === "PIN" ? "on" : ""}>
              <i>{t.face_required ? "3" : "2"}</i>PIN
            </li>
          </ol>

          {tr.next === "OTP" && otp && (
            <div className="tf-box">
              <h4>{L.otpTitle}</h4>
              <p>{L.otpSub(otp.phone)}</p>
              <OtpBlock
                value={code}
                onChange={setCode}
                onDone={(v) => !busy && verifyOtp(v)}
                expiresIn={otp.expires_in}
                resendAfter={otp.resend_after}
                sentKey={sent}
                onResend={resend}
                devOtp={otp.dev_otp}
              />
            </div>
          )}

          {tr.next === "FACE" && (
            <div className="tf-box tf-face">
              <h4>
                <Icon n="face" s={18} />
                {L.faceTitle}
              </h4>
              <p>{L.faceSub}</p>
              {face && (
                <QrImage
                  text={face.qr}
                  dim={faceLeft === 0}
                  label={L.faceTitle}
                />
              )}
              {face && faceLeft > 0 && (
                <p className="tf-wait">
                  <span className="tf-dot" />
                  {L.faceWait} · {L.faceExp} <b>{mmss(faceLeft)}</b>
                </p>
              )}
              {face && faceLeft === 0 && (
                <button className="b o s" onClick={startFace}>
                  {L.faceNew}
                </button>
              )}
            </div>
          )}

          {tr.next === "PIN" && (
            <form className="tf-box" onSubmit={confirm}>
              {t.face_required && <Alert kind="s">{L.faceOk}</Alert>}
              {t.hold && <Alert kind="w">{L.riskHold}</Alert>}
              <h4>{L.pinTitle}</h4>
              <PinField
                label={L.pinSub}
                len={6}
                value={pin}
                onChange={setPin}
              />
              <button className="b" disabled={busy || pin.length < 6}>
                {t.hold ? L.holdSubmit : L.submit}
              </button>
            </form>
          )}
          <button className="b o tf-cancel" onClick={cancel}>
            {L.cancel}
          </button>
        </>
      )}
    </div>
  );
}

// ---------- Bước 3: biên lai / lệnh chờ ----------

// Component Receipt: bước 3, biên lai hoặc lệnh đang chờ
function Receipt({
  tr,
  onNew,
  onCancelled,
}: {
  tr: TransferRes;
  onNew: () => void;
  onCancelled: () => void;
}) {
  const L = useTr();
  const f = useFmt();
  const router = useRouter();
  const { call } = useCustomer();
  const errText = useErr();
  // khách bấm "Đúng, là tôi" thì hiện dòng đã xác nhận (không cần tải lại lệnh)
  const [replied, setReplied] = useState(false);
  const t = replied
    ? { ...tr.transfer, hold_reply: "ME" as const }
    : tr.transfer;
  const held = t.status === "HELD";
  const [err, setErr] = useErrToast();
  const canShare = typeof navigator !== "undefined" && !!navigator.share;
  // Hàm cancel: hủy lệnh đang chờ
  const cancel = async () => {
    try {
      await call(`/api/v1/customer/transfers/${t.id}`, { method: "DELETE" });
      toast.ok(L.cancelOrder);
      onCancelled();
    } catch (x) {
      setErr(errText(x));
    }
  };
  return (
    <div className="tf-rc">
      <div className={"tf-rc-ic" + (held ? " w" : "")}>
        <Icon n={held ? "clock" : "check"} s={30} />
      </div>
      <h2>{held ? L.heldTitle : L.doneTitle}</h2>
      <div className="tf-rc-amt">{f.money(t.amount)}</div>
      {held && <Alert kind="w">{L.heldSub}</Alert>}
      {held && <HoldAsk t={t} onReplied={() => setReplied(true)} />}
      <div className="tf-sum">
        <Line k={L.to} v={t.to_name} />
        <Line
          k={L.at}
          v={
            <span className="tf-bk">
              <BankMark code={t.bank_code} s={20} />
              {t.bank_name}
            </span>
          }
        />
        <Line
          k={isCardNo(t.to_account_no) ? L.cardNoShort : L.account}
          v={showAcc(t.to_account_no)}
        />
        <Line k={L.note} v={t.note} />
        <Line k={L.fee} v={L.free} />
        <Line k={L.ref} v={t.ref} />
        <Line k={L.time} v={f.dt(t.done_at ?? t.created_at)} />
      </div>
      {!held && (
        <div className="tf-rc-acts">
          <button
            className="b s o"
            onClick={() => receiptImage(t, L, f).then((b) => save(b, t.ref))}
          >
            <Icon n="download" s={16} />
            {L.dlReceipt}
          </button>
          {canShare && (
            <button
              className="b s o"
              onClick={() => receiptImage(t, L, f).then((b) => share(b, t.ref))}
            >
              <Icon n="send" s={16} />
              {L.shareReceipt}
            </button>
          )}
        </div>
      )}
      <div className="st-btns">
        {held ? (
          <button className="b o d" onClick={cancel}>
            {L.cancelOrder}
          </button>
        ) : (
          <button className="b o" onClick={() => router.push("/dashboard")}>
            {L.home}
          </button>
        )}
        <button className="b" onClick={onNew}>
          {L.newTx}
        </button>
      </div>
    </div>
  );
}

// ---------- Ảnh biên lai (vẽ trên canvas, tải về hoặc chia sẻ) ----------

// Kiểu Fmt: các hàm định dạng lấy từ useFmt
type Fmt = ReturnType<typeof useFmt>;
// Hàm receiptImage: vẽ ảnh biên lai lên canvas rồi trả về file ảnh PNG
// Mẫu chốt 11/12: tờ giấy trắng có logo, dấu tích xanh, số tiền, các dòng thông tin, mép dưới răng cưa
async function receiptImage(
  t: TransferRes["transfer"],
  L: ReturnType<typeof useTr>,
  f: Fmt,
): Promise<Blob> {
  const rows: [string, string][] = [
    [L.to, t.to_name],
    [L.at, t.bank_name],
    [
      isCardNo(t.to_account_no) ? L.cardNoShort : L.account,
      showAcc(t.to_account_no),
    ],
    [L.from2, t.from_account_no],
    [L.note, t.note],
    [L.fee, L.free],
    [L.ref, t.ref],
    [L.time, f.dt(t.done_at ?? t.created_at)],
  ];
  const FONT = '"Be Vietnam Pro", Arial, sans-serif';
  // Hàm font: tạo chuỗi phông chữ cho canvas
  const font = (w: number, s: number) => `${w} ${s}px ${FONT}`;
  // chờ phông và logo tải xong rồi mới vẽ
  await Promise.all([
    document.fonts?.load(font(700, 20)),
    document.fonts?.load(font(400, 20)),
  ]).catch(() => null);
  const logo = await new Promise<HTMLImageElement | null>((ok) => {
    const im = new Image();
    im.onload = () => ok(im);
    im.onerror = () => ok(null);
    im.src = "/images/logo-mark.png";
  });
  const S = 2; // vẽ gấp đôi cho ảnh nét
  const W = 720,
    X = 44, // lề trái tờ giấy
    PW = W - X * 2, // chiều rộng tờ giấy
    ROW = 47,
    top = 40,
    listY = 320,
    H = listY + rows.length * ROW + 120;
  const c = document.createElement("canvas");
  c.width = W * S;
  c.height = H * S;
  const g = c.getContext("2d")!;
  g.scale(S, S);
  g.fillStyle = "#E8EDF5";
  g.fillRect(0, 0, W, H);
  // tờ giấy trắng, mép dưới răng cưa
  const bottom = H - 40;
  g.fillStyle = "#fff";
  g.beginPath();
  g.roundRect(X, top, PW, bottom - top, [18, 18, 0, 0]);
  g.fill();
  const n = Math.round(PW / 20),
    step = PW / n;
  for (let i = 0; i < n; i++) {
    g.beginPath();
    g.arc(X + step * (i + 0.5), bottom, step / 2, 0, Math.PI);
    g.fill();
  }
  // logo
  if (logo) {
    const lh = 52,
      lw = (logo.width / logo.height) * lh;
    g.drawImage(logo, (W - lw) / 2, top + 36, lw, lh);
  } else {
    g.fillStyle = "#0B2A6B";
    g.font = font(700, 34);
    g.textAlign = "center";
    g.fillText("DAIVI", W / 2, top + 76);
  }
  // dấu tích xanh lá
  const cy = top + 136;
  g.fillStyle = "#13A05A";
  g.beginPath();
  g.arc(W / 2, cy, 27, 0, Math.PI * 2);
  g.fill();
  g.strokeStyle = "#fff";
  g.lineWidth = 3.4;
  g.lineCap = "round";
  g.lineJoin = "round";
  g.beginPath();
  g.moveTo(W / 2 - 10, cy + 1);
  g.lineTo(W / 2 - 3, cy + 8);
  g.lineTo(W / 2 + 11, cy - 7);
  g.stroke();
  g.textAlign = "center";
  g.fillStyle = "#13A05A";
  g.font = font(600, 17);
  g.fillText(L.receiptOk, W / 2, cy + 52);
  g.fillStyle = "#0B2A6B";
  g.font = font(700, 44);
  g.fillText(f.money(t.amount), W / 2, cy + 106);
  // Hàm dash: kẻ đường nét đứt ngang hết tờ giấy
  const dash = (y: number) => {
    g.save();
    g.strokeStyle = "#D5DDEA";
    g.lineWidth = 2;
    g.setLineDash([6, 5]);
    g.beginPath();
    g.moveTo(X, y);
    g.lineTo(X + PW, y);
    g.stroke();
    g.restore();
  };
  dash(listY - 12);
  rows.forEach(([k, v], i) => {
    const y = listY + i * ROW + 26;
    if (i) {
      g.strokeStyle = "#EEF1F6";
      g.lineWidth = 1;
      g.beginPath();
      g.moveTo(X + 40, listY + i * ROW);
      g.lineTo(X + PW - 40, listY + i * ROW);
      g.stroke();
    }
    g.textAlign = "left";
    g.fillStyle = "#6B7690";
    g.font = font(400, 16);
    g.fillText(k, X + 40, y);
    g.textAlign = "right";
    g.fillStyle = "#14213D";
    g.font = font(600, 16);
    let s = v || "";
    while (g.measureText(s).width > 360 && s.length > 4) s = s.slice(0, -2);
    g.fillText(s === v ? v : s + "…", X + PW - 40, y);
  });
  const end = listY + rows.length * ROW + 10;
  dash(end);
  g.textAlign = "center";
  g.fillStyle = "#9AA6BC";
  g.font = font(400, 12);
  g.fillText("© 2026 DAIVI Digital Banking", W / 2, end + 38);
  return new Promise((ok) => c.toBlob((b) => ok(b!), "image/png"));
}
// Hàm save: tải ảnh biên lai về máy
function save(b: Blob, ref: string) {
  const url = URL.createObjectURL(b),
    a = document.createElement("a");
  a.href = url;
  a.download = `bien-lai-${ref}.png`;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
// Hàm share: chia sẻ ảnh biên lai (trên điện thoại)
async function share(b: Blob, ref: string) {
  const file = new File([b], `bien-lai-${ref}.png`, { type: "image/png" });
  try {
    if (navigator.canShare?.({ files: [file] }))
      await navigator.share({ files: [file], title: "DAIVI" });
    else save(b, ref);
  } catch {
    /* người dùng đóng hộp chia sẻ */
  }
}
