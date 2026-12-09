"use client";
// Hộp "QR của tôi" (U-18): mã VietQR của tài khoản thanh toán, kèm số tiền và nội dung nếu muốn; tải ảnh QR về máy.
import { useCallback, useEffect, useState, type FormEvent } from "react";
import QRCode from "qrcode";
import { useCustomer } from "@/shared/auth/customer";
import { useTr } from "@/shared/i18n/transfer";
import Icon from "@/shared/ui/Icon";
import { Alert, QrImage, useErr, useFmt } from "@/shared/ui/kit";
import { Modal } from "@/shared/ui/settings-kit";
import { MoneyInput } from "./common";
import "./transfer.css";

// Kiểu MyQr: dữ liệu mã QR backend trả về
type MyQr = {
  payload: string;
  account_no: string;
  holder_name: string;
  bank_name: string;
  amount: number;
  note: string;
};

// Component MyQrModal: hộp "QR của tôi"
export default function MyQrModal({ onClose }: { onClose: () => void }) {
  const L = useTr();
  const f = useFmt();
  const { call } = useCustomer();
  const errText = useErr();
  const [qr, setQr] = useState<MyQr | null>(null);
  const [amount, setAmount] = useState(0);
  const [note, setNote] = useState("");
  const [err, setErr] = useState("");

  const load = useCallback(
    (a: number, n: string) => {
      setErr("");
      const q = new URLSearchParams();
      if (a) q.set("amount", String(a));
      if (n.trim()) q.set("note", n.trim());
      call<MyQr>("/api/v1/customer/my-qr?" + q.toString())
        .then(setQr)
        .catch((e) => setErr(errText(e)));
    },
    [call, errText],
  );
  useEffect(() => {
    load(0, "");
  }, [load]);

  // Hàm make: tạo lại mã QR với số tiền và nội dung đã nhập
  const make = (e: FormEvent) => {
    e.preventDefault();
    load(amount, note);
  };

  // Ảnh tải về: QR + tên chủ tài khoản + số tài khoản + số tiền
  const download = async () => {
    if (!qr) return;
    const W = 720,
      H = 980,
      c = document.createElement("canvas");
    c.width = W;
    c.height = H;
    const g = c.getContext("2d")!;
    g.fillStyle = "#fff";
    g.fillRect(0, 0, W, H);
    g.fillStyle = "#1450A8";
    g.fillRect(0, 0, W, 110);
    g.fillStyle = "#fff";
    g.font = "700 40px 'Be Vietnam Pro', sans-serif";
    g.textAlign = "center";
    g.fillText("DAIVI · VietQR", W / 2, 70);
    const img = new Image();
    img.src = await QRCode.toDataURL(qr.payload, {
      margin: 1,
      width: 560,
      color: { dark: "#0B1A3D", light: "#FFFFFF" },
      errorCorrectionLevel: "M",
    });
    await img.decode();
    g.drawImage(img, 80, 150, 560, 560);
    g.fillStyle = "#0B1A3D";
    g.font = "700 36px 'Be Vietnam Pro', sans-serif";
    g.fillText(qr.holder_name, W / 2, 780);
    g.fillStyle = "#586A8A";
    g.font = "500 30px 'Be Vietnam Pro', sans-serif";
    g.fillText(`${qr.bank_name} · ${qr.account_no}`, W / 2, 830);
    if (qr.amount) {
      g.fillStyle = "#1450A8";
      g.font = "700 34px 'Be Vietnam Pro', sans-serif";
      g.fillText(f.money(qr.amount), W / 2, 890);
    }
    if (qr.note) {
      g.fillStyle = "#586A8A";
      g.font = "500 26px 'Be Vietnam Pro', sans-serif";
      g.fillText(qr.note, W / 2, qr.amount ? 935 : 890);
    }
    const a = document.createElement("a");
    a.href = c.toDataURL("image/png");
    a.download = `DAIVI-QR-${qr.account_no}.png`;
    a.click();
  };

  return (
    <Modal title={L.qrTitle} onClose={onClose}>
      <div className="tf-myqr">
        <p className="st-mt">{L.qrSub}</p>
        <div className="tf-qrcard">
          {qr ? (
            <QrImage text={qr.payload} label={L.qrTitle} />
          ) : (
            <span
              className="dv-sk"
              style={{ width: 210, height: 210, borderRadius: 14 }}
            />
          )}
          <b>{qr?.holder_name ?? " "}</b>
          <small>{qr ? `${qr.bank_name} · ${qr.account_no}` : " "}</small>
          <em>{qr ? (qr.amount ? f.money(qr.amount) : L.qrAny) : " "}</em>
        </div>
        <form className="tf-qrf" onSubmit={make}>
          <label className="fl">
            <span>{L.qrAmount}</span>
            <MoneyInput value={amount} onChange={setAmount} placeholder="0" />
          </label>
          <label className="fl">
            <span>{L.qrNote}</span>
            <div className="inp">
              <input
                value={note}
                maxLength={50}
                onChange={(e) => setNote(e.target.value)}
              />
            </div>
          </label>
          {err && <Alert>{err}</Alert>}
          <div className="st-btns">
            <button type="submit" className="b o">
              {L.qrMake}
            </button>
            <button
              type="button"
              className="b"
              onClick={download}
              disabled={!qr}
            >
              <Icon n="download" s={17} />
              {L.qrDownload}
            </button>
          </div>
        </form>
      </div>
    </Modal>
  );
}
