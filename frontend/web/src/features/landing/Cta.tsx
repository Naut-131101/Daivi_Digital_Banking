"use client";
// Khối kêu gọi mở tài khoản cuối trang

import { useT } from "@/shared/i18n";

// Component Cta: khối mời mở tài khoản
export default function Cta() {
  const { t } = useT();
  return (
    <section className="cta" id="cta">
      <h2 className="rv2">{t.cta.title}</h2>
      <a className="btn w" href="/open-account">
        {t.cta.btn}
      </a>
    </section>
  );
}
