"use client";
// Thanh tab đầu trang (chốt 10/12): trang có nhiều mục thì chia tab, mỗi lần chỉ hiện 1 mục cho gọn, không phải cuộn dài.
// Dùng lại kiểu nút lọc .flt sẵn có của cổng nhân viên.

// Component Tabs: các nút tab, bấm thì đổi mục đang xem
export default function Tabs<K extends string>({
  items,
  value,
  onChange,
  disabled,
}: {
  items: [K, string][];
  value: K;
  onChange: (k: K) => void;
  disabled?: boolean;
}) {
  return (
    <div className="flt sx-tabs" role="tablist">
      {items.map(([k, label]) => (
        <button
          key={k}
          type="button"
          role="tab"
          aria-selected={value === k}
          className={value === k ? "on" : ""}
          disabled={disabled && value !== k}
          onClick={() => onChange(k)}
        >
          {label}
        </button>
      ))}
    </div>
  );
}
