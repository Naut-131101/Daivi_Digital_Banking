"use client";
// Ô chọn tự vẽ thay cho <select> của trình duyệt (chốt 10/12): khung danh sách bo góc, có khoảng cách,
// dòng đang chọn có dấu tích, giống nhau trên Windows / Mac. Cách dùng giữ y như <select>:
//   <Select value={x} onChange={(e) => setX(e.target.value)}> <option value="a">A</option> ... </Select>
// Khung danh sách vẽ bằng portal ra <body> để không bị khung cha (bảng, hộp thoại) cắt mất.
import {
  Children,
  Fragment,
  isValidElement,
  type CSSProperties,
  type ReactElement,
  type ReactNode,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { createPortal } from "react-dom";
import Icon from "./Icon";

type Opt = {
  value: string;
  label: ReactNode;
  text: string;
  disabled?: boolean;
};

// Hàm flatten: lấy danh sách <option> từ children (kể cả mảng và Fragment)
function flatten(children: ReactNode, out: Opt[] = []): Opt[] {
  Children.forEach(children, (c) => {
    if (!isValidElement(c)) return;
    const el = c as ReactElement<{
      children?: ReactNode;
      value?: string | number;
      disabled?: boolean;
    }>;
    if (el.type === Fragment) return void flatten(el.props.children, out);
    if (el.type === "option") {
      const label = el.props.children;
      const text = Children.toArray(label).join("");
      out.push({
        value: String(el.props.value ?? text),
        label,
        text,
        disabled: el.props.disabled,
      });
    }
  });
  return out;
}

// Component Select: dùng thay <select>, onChange trả về { target: { value } } giống <select>
export default function Select({
  value,
  onChange,
  children,
  disabled,
  className,
  style,
  id,
  "aria-label": ariaLabel,
}: {
  value: string | number;
  onChange?: (e: { target: { value: string } }) => void;
  children: ReactNode;
  disabled?: boolean;
  className?: string;
  style?: CSSProperties;
  id?: string;
  "aria-label"?: string;
  required?: boolean;
  name?: string;
}) {
  const opts = flatten(children);
  const cur = String(value ?? "");
  const sel = opts.find((o) => o.value === cur);
  const [open, setOpen] = useState(false);
  const [hi, setHi] = useState(0);
  const [pos, setPos] = useState<CSSProperties>({});
  const btn = useRef<HTMLButtonElement>(null);
  const pop = useRef<HTMLDivElement>(null);

  // Hàm place: đặt khung danh sách ngay dưới ô (hết chỗ thì mở lên trên)
  const place = () => {
    const r = btn.current?.getBoundingClientRect();
    if (!r) return;
    const h = Math.min(300, opts.length * 40 + 12);
    const up = r.bottom + h + 8 > innerHeight && r.top > h + 8;
    setPos({
      left: r.left,
      minWidth: r.width,
      top: up ? r.top - h - 6 : r.bottom + 6,
    });
  };
  useLayoutEffect(() => {
    if (open) place();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  // Bấm ra ngoài, cuộn trang hoặc đổi cỡ cửa sổ thì đóng
  useEffect(() => {
    if (!open) return;
    const down = (e: MouseEvent) => {
      const t = e.target as Node;
      if (!btn.current?.contains(t) && !pop.current?.contains(t))
        setOpen(false);
    };
    const close = (e: Event) => {
      if (pop.current && pop.current.contains(e.target as Node)) return;
      setOpen(false);
    };
    addEventListener("mousedown", down);
    addEventListener("scroll", close, true);
    addEventListener("resize", close);
    return () => {
      removeEventListener("mousedown", down);
      removeEventListener("scroll", close, true);
      removeEventListener("resize", close);
    };
  }, [open]);

  // Hàm pick: chọn một dòng
  const pick = (o: Opt) => {
    if (o.disabled) return;
    setOpen(false);
    if (o.value !== cur) onChange?.({ target: { value: o.value } });
    btn.current?.focus();
  };
  // Hàm toggle: mở / đóng, khi mở thì tô sáng dòng đang chọn
  const toggle = () => {
    if (disabled) return;
    setHi(
      Math.max(
        0,
        opts.findIndex((o) => o.value === cur),
      ),
    );
    setOpen((v) => !v);
  };
  // Phím lên / xuống / Enter / Esc
  const onKey = (e: React.KeyboardEvent) => {
    if (disabled) return;
    if (!open && ["ArrowDown", "ArrowUp", "Enter", " "].includes(e.key)) {
      e.preventDefault();
      return toggle();
    }
    if (!open) return;
    if (e.key === "Escape") {
      e.preventDefault();
      setOpen(false);
    } else if (e.key === "ArrowDown") {
      e.preventDefault();
      setHi((h) => Math.min(opts.length - 1, h + 1));
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setHi((h) => Math.max(0, h - 1));
    } else if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      if (opts[hi]) pick(opts[hi]);
    } else if (e.key === "Tab") setOpen(false);
  };

  return (
    <>
      <button
        ref={btn}
        type="button"
        id={id}
        className={
          "dv-sel" + (open ? " on" : "") + (className ? " " + className : "")
        }
        style={style}
        disabled={disabled}
        aria-label={ariaLabel}
        aria-haspopup="listbox"
        aria-expanded={open}
        onClick={(e) => {
          // nằm trong <label>: chặn label bấm lại lần nữa
          e.preventDefault();
          toggle();
        }}
        onKeyDown={onKey}
      >
        <span>{sel ? sel.label : ""}</span>
        <Icon n="down" s={16} />
      </button>
      {open &&
        createPortal(
          <div ref={pop} className="dv-sel-pop" style={pos} role="listbox">
            {opts.map((o, i) => (
              <div
                key={o.value + i}
                role="option"
                aria-selected={o.value === cur}
                className={
                  (o.value === cur ? "on " : "") +
                  (i === hi ? "hi " : "") +
                  (o.disabled ? "off" : "")
                }
                onMouseEnter={() => setHi(i)}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => pick(o)}
              >
                <span>{o.label}</span>
                {o.value === cur && <Icon n="check" s={16} />}
              </div>
            ))}
          </div>,
          document.body,
        )}
    </>
  );
}
