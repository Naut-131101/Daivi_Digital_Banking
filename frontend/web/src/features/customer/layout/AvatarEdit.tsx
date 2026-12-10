"use client";
// File ảnh đại diện (dùng cho cả khách và nhân viên):
// - TopAvatar: ảnh + tên trên thanh trên, chỉ để xem, bấm vào không làm gì.
// - AvatarRow: dòng "Ảnh đại diện" trong Cài đặt > Hồ sơ, bấm "Đổi ảnh" thì mở hộp chọn ảnh JPG/PNG
//   (cắt vuông, thu nhỏ còn 320px rồi mới gửi) hoặc quay về ảnh mặc định.
// Đổi ảnh xong thì phát sự kiện "dv-avatar" để ảnh trên thanh trên đổi theo luôn, không cần tải lại trang.
import { useEffect, useRef, useState } from "react";
import { useT } from "@/shared/i18n";
import Icon from "@/shared/ui/Icon";
import Avatar from "@/shared/ui/Avatar";
import { useErr, useErrToast } from "@/shared/ui/kit";
import { toast } from "@/shared/toast";
import { useTT } from "@/shared/i18n/toast";

// Kiểu Call: hàm gọi API (của khách hoặc của nhân viên)
type Call = <T>(
  path: string,
  opts?: { method?: string; body?: unknown },
) => Promise<T>;
const EV = "dv-avatar";

/** Hàm shrink: thu nhỏ ảnh còn tối đa 320x320 (cắt vuông ở giữa ảnh), trả về data URI dạng JPEG */
function shrink(file: File): Promise<string> {
  return new Promise((ok, bad) => {
    const img = new Image();
    img.onload = () => {
      const s = Math.min(img.width, img.height),
        n = Math.min(320, s);
      const cv = document.createElement("canvas");
      cv.width = cv.height = n;
      cv.getContext("2d")!.drawImage(
        img,
        (img.width - s) / 2,
        (img.height - s) / 2,
        s,
        s,
        0,
        0,
        n,
        n,
      );
      URL.revokeObjectURL(img.src);
      ok(cv.toDataURL("image/jpeg", 0.85));
    };
    img.onerror = bad;
    img.src = URL.createObjectURL(file);
  });
}

/** Hook useAvatar: đọc ảnh hiện tại và nghe sự kiện đổi ảnh */
function useAvatar(call: Call, endpoint: string) {
  const [img, setImg] = useState<string | null>(null);
  useEffect(() => {
    call<{ image: string | null }>(endpoint)
      .then((r) => setImg(r.image))
      .catch(() => {});
    // Hàm on: có sự kiện đổi ảnh thì cập nhật ảnh đang hiện
    const on = (e: Event) => setImg((e as CustomEvent<string | null>).detail);
    window.addEventListener(EV, on);
    return () => window.removeEventListener(EV, on);
  }, [call, endpoint]);
  return img;
}

// Component TopAvatar: ảnh đại diện + tên trên thanh trên cùng
export default function TopAvatar({
  name,
  gender,
  logo,
  call,
  endpoint = "/api/v1/customer/avatar",
  nameClass = "cx-name",
  className = "who cx-who",
  tag,
}: {
  name: string;
  tag?: string;
  gender?: string | null;
  logo?: boolean;
  call: Call;
  endpoint?: string;
  nameClass?: string;
  className?: string;
}) {
  const img = useAvatar(call, endpoint);
  return (
    <div className={className}>
      <Avatar gender={gender} image={img} logo={logo && !img} alt={name} />
      {tag ? (
        // Có nhãn (vai trò nhân viên): tên ở trên, viên thuốc vai trò ở dưới
        <div className="who-t">
          <b className={nameClass}>{name}</b>
          <span className="cx-pill who-tag">{tag}</span>
        </div>
      ) : (
        <b className={nameClass}>{name}</b>
      )}
    </div>
  );
}

// Component AvatarRow: dòng đổi ảnh đại diện trong trang Cài đặt
export function AvatarRow({
  name,
  gender,
  logo,
  call,
  endpoint = "/api/v1/customer/avatar",
}: {
  name: string;
  gender?: string | null;
  logo?: boolean;
  call: Call;
  endpoint?: string;
}) {
  const TT = useTT();
  const { t } = useT();
  const A = t.ui.home.av;
  const errText = useErr();
  const img = useAvatar(call, endpoint);
  const [open, setOpen] = useState(false);
  const [err, setErr] = useErrToast();
  const [busy, setBusy] = useState(false);
  const file = useRef<HTMLInputElement>(null);
  // Hàm set: báo cho các chỗ khác biết ảnh đã đổi
  const set = (v: string | null) =>
    window.dispatchEvent(new CustomEvent(EV, { detail: v }));

  // Hàm pick: chọn ảnh mới, thu nhỏ rồi gửi lên backend
  const pick = async (f?: File) => {
    if (!f) return;
    setErr("");
    if (!["image/jpeg", "image/png"].includes(f.type)) return setErr(A.badType);
    if (f.size > 10 << 20) return setErr(A.tooBig);
    setBusy(true);
    try {
      const data = await shrink(f);
      const r = await call<{ image: string }>(endpoint, {
        method: "PUT",
        body: { image: data },
      });
      set(r.image);
      setOpen(false);
      toast.ok(TT.avatarOk);
    } catch (e) {
      setErr(errText(e));
    } finally {
      setBusy(false);
      if (file.current) file.current.value = "";
    }
  };
  // Hàm reset: xóa ảnh, quay về ảnh mặc định
  const reset = async () => {
    setBusy(true);
    setErr("");
    try {
      await call(endpoint, { method: "DELETE" });
      set(null);
      setOpen(false);
      toast.ok(TT.avatarDel);
    } catch (e) {
      setErr(errText(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <div className="st-row">
        <Avatar
          gender={gender}
          image={img}
          logo={logo && !img}
          size={44}
          alt={name}
        />
        <div className="st-t">
          <b>{A.title}</b>
        </div>
        <div className="st-a">
          <button
            className="b o"
            onClick={() => {
              setErr("");
              setOpen(true);
            }}
          >
            {A.change}
          </button>
        </div>
      </div>
      {open && (
        <div
          className="mdl"
          role="dialog"
          aria-modal="true"
          onClick={() => setOpen(false)}
        >
          <div onClick={(e) => e.stopPropagation()}>
            <div style={{ display: "grid", justifyItems: "center", gap: 10 }}>
              <Avatar
                gender={gender}
                image={img}
                logo={logo && !img}
                size={112}
                alt={name}
              />
              <h3>{A.title}</h3>
            </div>
            <input
              ref={file}
              type="file"
              accept="image/jpeg,image/png"
              hidden
              onChange={(e) => pick(e.target.files?.[0])}
            />
            <div style={{ display: "grid", gap: 10, marginTop: 18 }}>
              <button
                className="b"
                disabled={busy}
                onClick={() => file.current?.click()}
              >
                <Icon n="plus" s={18} />
                {A.choose}
              </button>
              {img && (
                <button className="b o" disabled={busy} onClick={reset}>
                  {A.reset}
                </button>
              )}
              <button className="b o" onClick={() => setOpen(false)}>
                {A.close}
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
