"use client";
// Chân trang
import Icon, { type IconName } from "@/shared/ui/Icon";
import { useT } from "@/shared/i18n";

const SOCIAL: IconName[] = ["mail", "call", "pin"];
const HREFS = [
  ["#features", "#cards", "#savings", "#features"],
  ["#faq", "#cta", "#atm", "#security"],
  [
    "/legal/dieu-khoan-su-dung.pdf",
    "/legal/chinh-sach-bao-mat.pdf",
    "/legal/bieu-phi",
    "/legal/quy-dinh-sinh-trac-hoc.pdf",
  ],
];

// Component Footer: chân trang
export default function Footer() {
  const { t } = useT();
  const f = t.footer;
  return (
    <footer className="ft">
      <div className="ftw">
        <div className="fa">
          <img
            src="/images/logo-white.png"
            alt="DAIVI"
            style={{ height: 46, width: "auto" }}
          />
          <p style={{ marginTop: 14, maxWidth: "22em" }}>{f.about}</p>
          <div className="so">
            {SOCIAL.map((ic, i) => (
              <a key={ic} href="#top" aria-label={f.social[i]}>
                <Icon n={ic} s={20} />
              </a>
            ))}
          </div>
        </div>
        {f.cols.map((c, i) => (
          <div key={i}>
            <h4>{c.h}</h4>
            <ul>
              {c.links.map((l, j) => (
                <li key={j}>
                  {/* cột Pháp lý mở file PDF ở tab mới */}
                  <a
                    href={HREFS[i][j]}
                    {...(i === 2 ? { target: "_blank", rel: "noopener" } : {})}
                  >
                    {l}
                  </a>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
      <div className="fb">
        <span>© 2026 DAIVI Digital Banking</span>
      </div>
    </footer>
  );
}
