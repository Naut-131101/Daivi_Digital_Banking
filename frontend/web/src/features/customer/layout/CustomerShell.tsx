"use client";
// Khung chung của các trang khách sau khi đăng nhập: menu bên trái, thanh trên, hộp cảnh báo hết phiên.
// Bọc trong CustomerSession: chưa đăng nhập thì tự về /login, không thao tác quá lâu thì tự đăng xuất.
import { useEffect, useState, type ReactNode } from "react";
import { usePathname, useRouter } from "next/navigation";
import { CustomerSession, useCustomer } from "@/shared/auth/customer";
import { useT } from "@/shared/i18n";
import Icon, { type IconName } from "@/shared/ui/Icon";
import { DrumSpinner } from "@/shared/app/Loading";
import Rail from "@/shared/ui/Rail";
import NotifBell from "./NotifBell";
import TopAvatar from "./AvatarEdit";
import "@/shared/ui/ui.css";

// Menu của khách chia 3 nhóm (Tài chính / Giao dịch / Sản phẩm). Mục nào chưa làm thì để href trống, menu sẽ ẩn mục đó,
// làm xong chức năng nào thì điền href cho mục đó.
const MENU_ITEMS: { i: number; icon: IconName; g: number; href?: string }[] = [
  { i: 0, icon: "home", g: 0, href: "/dashboard" },
  { i: 1, icon: "bank", g: 0 },
  { i: 2, icon: "card", g: 0 },
  { i: 3, icon: "send", g: 1, href: "/transfer" },
  // Chốt 10/12: Người thụ hưởng và Hạn mức chuyển tiền đưa ra menu lớn (trước nằm trong Cài đặt)
  { i: 10, icon: "users", g: 1, href: "/beneficiaries" },
  { i: 11, icon: "sliders", g: 1, href: "/limits" },
  { i: 4, icon: "bill", g: 1 },
  { i: 5, icon: "save", g: 2 },
  { i: 6, icon: "loan", g: 2 },
  { i: 7, icon: "gift", g: 2 },
  { i: 8, icon: "chat", g: 1, href: "/support" },
  { i: 9, icon: "history", g: 1, href: "/history" },
];

// Component CustomerShell: khung trang khách (kiểm tra đăng nhập rồi hiện khung)
export default function CustomerShell({ children }: { children: ReactNode }) {
  return (
    <CustomerSession
      fallback={
        <div className="dv-center" style={{ minHeight: "100vh" }}>
          <DrumSpinner size={96} />
        </div>
      }
    >
      <Shell>{children}</Shell>
    </CustomerSession>
  );
}

// Component Shell: menu, thanh trên và nội dung trang
function Shell({ children }: { children: ReactNode }) {
  const { t, lang, setLang } = useT();
  const H = t.ui.home;
  const { customer, logout, idleLeft, stayActive, call } = useCustomer();
  const router = useRouter();
  const path = usePathname();
  const [navOpen, setNavOpen] = useState(false);
  const [dark, setDark] = useState(false);
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const h = document.documentElement;
    setDark(
      h.dataset.theme
        ? h.dataset.theme === "dark"
        : matchMedia("(prefers-color-scheme: dark)").matches,
    );
    const id = setInterval(() => setNow(new Date()), 15000);
    return () => clearInterval(id);
  }, []);

  const c = customer!;
  const short = c.full_name
    .split(" ")
    .slice(-2)
    .map((w) => w[0] + w.slice(1).toLowerCase())
    .join(" ");
  const loc = lang === "vi" ? "vi-VN" : "en-GB";
  const clock =
    now.toLocaleDateString(loc, {
      weekday: "long",
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
    }) +
    " · " +
    now.toLocaleTimeString(loc, { hour: "2-digit", minute: "2-digit" });
  // Hàm toggleTheme: đổi giao diện sáng / tối
  const toggleTheme = () => {
    const next = !dark;
    document.documentElement.dataset.theme = next ? "dark" : "light";
    setDark(next);
  };
  // Hàm go: đóng menu (trên điện thoại) rồi chuyển trang
  const go = (h: string) => {
    setNavOpen(false);
    router.push(h);
  };

  return (
    <div className="ux app">
      <Rail
        open={navOpen}
        onClose={() => setNavOpen(false)}
        onNav={go}
        items={MENU_ITEMS.filter((m) => m.href)
          .sort((a, b) => a.g - b.g)
          .map((m) => ({
            href: m.href,
            icon: m.icon,
            label: H.menu[m.i],
            group: H.groups[m.g],
            on: path === m.href,
          }))}
        bottom={
          <>
            {/* Cài đặt nằm ngay trên Đăng xuất */}
            <a
              href="/settings"
              className={"mi" + (path.startsWith("/settings") ? " on" : "")}
              title={H.settings}
              onClick={(e) => {
                e.preventDefault();
                go("/settings");
              }}
            >
              <i>
                <Icon n="gear" s={20} />
              </i>
              <span className="t">{H.settings}</span>
            </a>
            <button
              className="mi"
              onClick={() => logout("USER")}
              title={H.logout}
            >
              <i>
                <Icon n="logout" s={20} />
              </i>
              <span className="t">{H.logout}</span>
            </button>
          </>
        }
      />
      <div className="main">
        <header className="bar cx-bar">
          <button
            className="ib burger"
            onClick={() => setNavOpen(true)}
            aria-label="Menu"
          >
            <Icon n="menu" s={20} />
          </button>
          <div className="cx-left">
            <small>{clock}</small>
            <span className="cx-pill">{H.bank}</span>
          </div>
          <span className="sp" />
          <button
            className="ib"
            onClick={toggleTheme}
            aria-label={t.ui.shell.theme}
            title={t.ui.shell.theme}
          >
            <Icon n={dark ? "sun" : "moon"} s={19} />
          </button>
          <button
            className="ib"
            onClick={() => setLang(lang === "vi" ? "en" : "vi")}
            aria-label={t.ui.shell.lang}
            title={t.ui.shell.lang}
          >
            {lang.toUpperCase()}
          </button>
          <a
            className="ib"
            href="tel:1900xxxx"
            aria-label={t.ui.shell.support}
            title={t.ui.shell.support}
          >
            <Icon n="call" s={19} />
          </a>
          <NotifBell />
          <TopAvatar name={short} gender={c.gender} call={call} />
        </header>
        {children}
      </div>

      {idleLeft !== null && (
        <div className="mdl" role="dialog" aria-modal="true">
          <div>
            <div className="ico">
              <Icon n="clock" s={22} />
            </div>
            <h3>{t.ui.idle.title}</h3>
            <p>{t.ui.idle.text("00:" + String(idleLeft).padStart(2, "0"))}</p>
            <div className="row">
              <button className="b o" onClick={() => logout("USER")}>
                {t.ui.idle.logout}
              </button>
              <button className="b" onClick={stayActive}>
                {t.ui.idle.cont}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
