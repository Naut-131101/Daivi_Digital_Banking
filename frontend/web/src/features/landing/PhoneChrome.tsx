// Phần khung chung của các màn hình điện thoại minh họa: thanh trạng thái và thanh tiêu đề app
import Icon from "@/shared/ui/Icon";

/** Component StatusBar: thanh trạng thái (giờ, sóng, wifi, pin) */
export function StatusBar({ dark = false }: { dark?: boolean }) {
  return (
    <div className={"psb" + (dark ? " dk" : "")} aria-hidden="true">
      <b>9:41</b>
      <span>
        <svg viewBox="0 0 18 12">
          <rect x="0" y="8" width="3" height="4" rx="1" />
          <rect x="5" y="5" width="3" height="7" rx="1" />
          <rect x="10" y="2.5" width="3" height="9.5" rx="1" />
          <rect x="15" y="0" width="3" height="12" rx="1" />
        </svg>
        <svg viewBox="0 0 16 12">
          <path d="M8 11.5 5.6 9a3.4 3.4 0 0 1 4.8 0zM3.5 6.9a6.4 6.4 0 0 1 9 0l-1.4 1.4a4.4 4.4 0 0 0-6.2 0zM1.2 4.6a9.6 9.6 0 0 1 13.6 0l-1.4 1.4a7.6 7.6 0 0 0-10.8 0z" />
        </svg>
        <svg viewBox="0 0 26 12">
          <rect
            x=".5"
            y=".5"
            width="22"
            height="11"
            rx="3"
            fill="none"
            stroke="currentColor"
            opacity=".45"
          />
          <rect x="2.5" y="2.5" width="16" height="7" rx="1.6" />
          <rect x="23.5" y="4" width="2" height="4" rx="1" opacity=".45" />
        </svg>
      </span>
    </div>
  );
}

/** Component AppHeader: thanh tiêu đề (nút quay lại, tên màn, chỉ số bước) */
export function AppHeader({ title, step }: { title: string; step?: string }) {
  return (
    <div className="pah">
      <span className="pbk">
        <Icon n="chev" s={18} />
      </span>
      <b>{title}</b>
      {step ? <small>{step}</small> : <i />}
    </div>
  );
}
