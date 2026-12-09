"use client";
// Trợ lý AI: nút nổi là cả con robot DAIVI AI (không có khung tròn), robot 3D có cử động (xoay người, vẫy tay, chớp mắt,
// đổi nét mặt theo lúc chờ, lúc suy nghĩ, lúc trả lời xong; xem DaiviBot.tsx) và khung chat.
// Robot nhỏ ở đầu khung chat và thẻ chào chỉ dựng khi khung chat đang mở để đỡ tốn tài nguyên.
// Em gắn ở layout khách hàng nên trang nào của khách cũng có (trừ trang VNeID giả lập).
// Mặc định robot ở góc phải dưới. Người dùng kéo thả (chuột hoặc ngón tay) sang chỗ khác cho khỏi che chữ,
// vị trí lưu trong trình duyệt nên lần sau mở lại vẫn ở chỗ đó; bấm đúp vào robot để đưa về góc cũ.
import {
  useEffect,
  useRef,
  useState,
  type CSSProperties,
  type PointerEvent as RPointerEvent,
} from "react";
import Icon from "@/shared/ui/Icon";
import { useT } from "@/shared/i18n";
import { onOpenAi } from "@/features/landing/events";
import DaiviBot, { type BotMood } from "./DaiviBot";
import "./ai.css";

// Kiểu Msg: một tin nhắn (u = người dùng, b = trợ lý). Tin id 0 là lời chào, luôn hiện theo ngôn ngữ đang chọn
type Msg = { id: number; who: "u" | "b"; text: string; typing?: boolean };
// Kiểu Mood: nét mặt của robot
type Mood = BotMood;
// Kiểu Pos: vị trí góc trên trái của robot sau khi kéo (null = góc mặc định)
type Pos = { x: number; y: number } | null;
const POS_KEY = "daivi-ai-pos";
// Hàm clamp: giữ robot nằm trong màn hình, cách mép 8px
const clamp = (p: { x: number; y: number }, w: number, h: number) => ({
  x: Math.min(Math.max(8, p.x), innerWidth - w - 8),
  y: Math.min(Math.max(8, p.y), innerHeight - h - 8),
});

// Component AiChat: nút trợ lý AI và khung chat; raised = true thì nút nằm cao hơn
export default function AiChat({ raised = false }: { raised?: boolean }) {
  const { t } = useT();
  const a = t.ai;
  const [open, setOpen] = useState(false);
  const [msgs, setMsgs] = useState<Msg[]>([{ id: 0, who: "b", text: "" }]);
  const [text, setText] = useState("");
  const list = useRef<HTMLDivElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const btn = useRef<HTMLButtonElement>(null);
  const nextId = useRef(1);
  const [mood, setMood] = useState<Mood>("binh-thuong");
  const moodTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const [pos, setPos] = useState<Pos>(null);
  const drag = useRef<{
    dx: number;
    dy: number;
    sx: number;
    sy: number;
    moved: boolean;
  } | null>(null);
  const justDragged = useRef(false);

  // Lấy vị trí đã lưu; đổi cỡ cửa sổ thì kéo robot vào lại trong màn hình
  useEffect(() => {
    try {
      const v = localStorage.getItem(POS_KEY);
      if (v && btn.current) {
        const r = btn.current.getBoundingClientRect();
        setPos(clamp(JSON.parse(v), r.width, r.height));
      }
    } catch {
      /* trình duyệt chặn lưu thì dùng góc mặc định */
    }
    const fit = () =>
      setPos((p) =>
        p && btn.current
          ? clamp(p, btn.current.offsetWidth, btn.current.offsetHeight)
          : p,
      );
    addEventListener("resize", fit);
    return () => removeEventListener("resize", fit);
  }, []);
  const save = (p: Pos) => {
    try {
      if (p) localStorage.setItem(POS_KEY, JSON.stringify(p));
      else localStorage.removeItem(POS_KEY);
    } catch {
      /* bỏ qua */
    }
  };

  // Kéo thả: nhấn giữ rồi di chuyển quá 6px mới tính là kéo, thả ra thì lưu vị trí; chỉ nhấn rồi thả thì vẫn là bấm mở chat
  const onDown = (e: RPointerEvent<HTMLButtonElement>) => {
    if (e.button !== 0 || !btn.current) return;
    const r = btn.current.getBoundingClientRect();
    drag.current = {
      dx: e.clientX - r.left,
      dy: e.clientY - r.top,
      sx: e.clientX,
      sy: e.clientY,
      moved: false,
    };
    btn.current.setPointerCapture(e.pointerId);
  };
  const onMove = (e: RPointerEvent<HTMLButtonElement>) => {
    const d = drag.current;
    if (!d || !btn.current) return;
    if (!d.moved && Math.hypot(e.clientX - d.sx, e.clientY - d.sy) < 6) return;
    d.moved = true;
    setPos(
      clamp(
        { x: e.clientX - d.dx, y: e.clientY - d.dy },
        btn.current.offsetWidth,
        btn.current.offsetHeight,
      ),
    );
  };
  const onUp = () => {
    const d = drag.current;
    drag.current = null;
    if (d?.moved) {
      justDragged.current = true;
      setPos((p) => {
        save(p);
        return p;
      });
    }
  };

  // Khung chat mở cạnh robot: robot ở nửa trái thì khung canh trái, robot ở nửa dưới thì khung nằm phía trên robot
  let panel: CSSProperties | undefined;
  if (pos && btn.current && typeof window !== "undefined") {
    const w = btn.current.offsetWidth,
      h = btn.current.offsetHeight;
    const left = pos.x + w / 2 < innerWidth / 2;
    const low = pos.y + h / 2 > innerHeight / 2;
    panel = {
      left: left ? Math.max(16, pos.x) : "auto",
      right: left ? "auto" : Math.max(16, innerWidth - pos.x - w),
      bottom: low ? innerHeight - pos.y + 12 : "auto",
      top: low ? "auto" : pos.y + h + 12,
      transformOrigin: (left ? "0% " : "100% ") + (low ? "100%" : "0%"),
    };
  }

  useEffect(() => onOpenAi(() => setOpen(true)), []);
  useEffect(() => {
    if (!open) return;
    const t = setTimeout(() => input.current?.focus(), 250);
    // Hàm esc: bấm phím Esc thì đóng khung chat và đưa con trỏ về nút
    const esc = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        setOpen(false);
        btn.current?.focus();
      }
    };
    addEventListener("keydown", esc);
    return () => {
      clearTimeout(t);
      removeEventListener("keydown", esc);
    };
  }, [open]);
  useEffect(() => {
    if (list.current) list.current.scrollTop = list.current.scrollHeight;
  }, [msgs]);

  // Hàm ask: gửi câu hỏi, 0,8 giây sau trả lời mẫu (sau này sẽ gọi API trợ lý thật)
  const ask = (q: string) => {
    q = q.trim();
    if (!q) return;
    const u = nextId.current++,
      b = nextId.current++;
    setMsgs((m) => [
      ...m,
      { id: u, who: "u", text: q },
      { id: b, who: "b", text: "", typing: true },
    ]);
    setMood("suy-nghi");
    setTimeout(() => {
      setMsgs((m) =>
        m.map((x) =>
          x.id === b
            ? {
                ...x,
                typing: false,
                text: a.quick.find((x) => x[0] === q)?.[1] ?? a.fallback,
              }
            : x,
        ),
      );
      // trả lời xong thì robot cười 2 giây rồi về nét mặt bình thường
      setMood("vui");
      clearTimeout(moodTimer.current);
      moodTimer.current = setTimeout(() => setMood("binh-thuong"), 2000);
    }, 800);
  };

  return (
    <div className={"aiw" + (raised ? " up" : "")}>
      <button
        ref={btn}
        className={"ai" + (open ? " on" : "") + (pos ? " moved" : "")}
        id="ai"
        aria-label={a.open}
        aria-expanded={open}
        aria-controls="aip"
        title={a.drag}
        style={
          pos
            ? { left: pos.x, top: pos.y, right: "auto", bottom: "auto" }
            : undefined
        }
        onPointerDown={onDown}
        onPointerMove={onMove}
        onPointerUp={onUp}
        onPointerCancel={onUp}
        onDoubleClick={() => {
          setPos(null);
          save(null);
        }}
        onClick={() => {
          if (justDragged.current) {
            justDragged.current = false;
            return;
          }
          setOpen((o) => !o);
        }}
      >
        <DaiviBot mood={open ? mood : "binh-thuong"} />
        <span className="tip">{a.tip}</span>
      </button>
      <section
        className={"aip" + (open ? " open" : "")}
        id="aip"
        role="dialog"
        aria-label={a.panel}
        style={panel}
      >
        <header>
          <span className="av">{open && <DaiviBot mood={mood} />}</span>
          <div>
            <b>{a.name}</b>
            <small>
              <i></i>
              {a.online}
            </small>
          </div>
          <button
            aria-label={a.close}
            onClick={() => {
              setOpen(false);
              btn.current?.focus();
            }}
          >
            <Icon n="close" s={20} />
          </button>
        </header>
        <div className="ml" ref={list} aria-live="polite">
          {/* thẻ chào: robot DAIVI AI vẫy tay */}
          <div className="hi">
            {open ? <DaiviBot /> : <span className="dbot" />}
            <div>
              <b>{a.name}</b>
              <span>{a.hello}</span>
            </div>
          </div>
          {msgs
            .filter((m) => m.id !== 0)
            .map((m) => (
              <div key={m.id} className={"m " + m.who + (m.typing ? " t" : "")}>
                {m.typing ? (
                  <>
                    <i></i>
                    <i></i>
                    <i></i>
                  </>
                ) : (
                  m.text
                )}
              </div>
            ))}
        </div>
        <div className="qs">
          {a.quick.map(([q]) => (
            <button key={q} onClick={() => ask(q)}>
              {q}
            </button>
          ))}
        </div>
        <form
          id="aif"
          onSubmit={(e) => {
            e.preventDefault();
            ask(text);
            setText("");
          }}
        >
          <input
            ref={input}
            placeholder={a.placeholder}
            autoComplete="off"
            aria-label={a.inputAria}
            value={text}
            onChange={(e) => setText(e.target.value)}
          />
          <button aria-label={a.send}>
            <Icon n="send" s={20} />
          </button>
        </form>
        <p className="nt">{a.note}</p>
      </section>
    </div>
  );
}
