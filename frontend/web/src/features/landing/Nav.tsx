"use client";
// Thanh điều hướng trên cùng: logo, liên kết mục, ô tìm dịch vụ, đổi ngôn ngữ, đổi sáng/tối, hỗ trợ
// Kèm thanh tiến độ cuộn trang (.spb) ở mép trên.
import { useEffect, useRef, useState } from "react";
import Icon from "@/shared/ui/Icon";
import { useT } from "@/shared/i18n";

const LINKS = ["features", "cards", "rates", "security", "atm"];
const MOON = "M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z";
const SUN =
  "M12 4V2M12 22v-2M4 12H2M22 12h-2M5.6 5.6 4.2 4.2M19.8 19.8l-1.4-1.4M5.6 18.4l-1.4 1.4M19.8 4.2l-1.4 1.4M12 17a5 5 0 1 0 0-10 5 5 0 0 0 0 10z";

// Hàm isDark: kiểm tra đang dùng giao diện tối không
function isDark() {
  const h = document.documentElement;
  return h.dataset.theme
    ? h.dataset.theme === "dark"
    : matchMedia("(prefers-color-scheme: dark)").matches;
}

// Component Nav: thanh điều hướng trên cùng
export default function Nav() {
  const { t, lang, setLang } = useT();
  const n = t.nav;
  const [scrolled, setScrolled] = useState(false);
  const [menu, setMenu] = useState(false);
  const [active, setActive] = useState("");
  const [dark, setDark] = useState(false);
  const bar = useRef<HTMLElement>(null);

  // Cuộn trang: đổi nền thanh điều hướng và chạy thanh tiến độ
  useEffect(() => {
    // Hàm onScroll: cập nhật nền thanh điều hướng và thanh tiến độ
    const onScroll = () => {
      setScrolled(window.scrollY > 40);
      const h = document.documentElement.scrollHeight - innerHeight;
      if (bar.current)
        bar.current.style.transform = `scaleX(${h > 0 ? Math.min(1, window.scrollY / h) : 0})`;
    };
    onScroll();
    addEventListener("scroll", onScroll, { passive: true });
    return () => removeEventListener("scroll", onScroll);
  }, []);

  // Tô đậm liên kết của mục đang xem
  useEffect(() => {
    const io = new IntersectionObserver(
      (es) =>
        es.forEach((e) => {
          if (e.isIntersecting) setActive(e.target.id);
        }),
      { rootMargin: "-45% 0px -50% 0px" },
    );
    LINKS.forEach((id) => {
      const e = document.getElementById(id);
      if (e) io.observe(e);
    });
    return () => io.disconnect();
  }, []);

  useEffect(() => setDark(isDark()), []);

  // Hàm toggleTheme: đổi giao diện sáng / tối
  const toggleTheme = () => {
    const next = !isDark();
    document.documentElement.dataset.theme = next ? "dark" : "light";
    setDark(next);
  };
  // Hàm toggleLang: đổi ngôn ngữ Việt / Anh
  const toggleLang = () => setLang(lang === "en" ? "vi" : "en");

  return (
    <>
      <div className="spb">
        <i ref={bar}></i>
      </div>
      <nav
        className={"nav" + (scrolled || menu ? " s" : "") + (menu ? " o" : "")}
        id="nav"
      >
        {/* Trái: logo + liên kết mục */}
        <div className="nleft">
          <a className="lg" href="#top">
            <img
              className="lw"
              src="/images/logo-white.png"
              alt="DAIVI Digital Banking System"
            />
            <img className="lc" src="/images/logo-mark.png" alt="" />
          </a>
          <div className="nl">
            {LINKS.map((id, i) => (
              <a
                key={id}
                href={"#" + id}
                className={active === id ? "a" : undefined}
              >
                {n.links[i]}
              </a>
            ))}
          </div>
        </div>
        {/* Phải: ngôn ngữ, giao diện, hotline, nút tài khoản */}
        <div className="nr">
          <button
            className="tpl"
            type="button"
            aria-label={n.lang}
            onClick={toggleLang}
          >
            <span>
              <Icon n="globe" s={18} />
            </span>
            <b>{lang.toUpperCase()}</b>
          </button>
          <button
            className="tpl"
            type="button"
            aria-label={n.theme}
            onClick={toggleTheme}
          >
            <svg
              width="18"
              height="18"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <path d={dark ? SUN : MOON} />
            </svg>
          </button>
          <a className="tpl" href="tel:1900xxxx" aria-label={n.support}>
            <span>
              <Icon n="call" s={18} />
            </span>
            <span className="hl">1900 xxxx</span>
          </a>
          <a className="btn o" href="/open-account">
            {n.open}
          </a>
          <a className="btn" href="/login">
            {n.login}
          </a>
        </div>
        <button
          className="mb"
          id="mb"
          aria-label={n.menu}
          onClick={() => setMenu((m) => !m)}
        >
          <Icon n="menu" s={28} />
        </button>
      </nav>
    </>
  );
}
