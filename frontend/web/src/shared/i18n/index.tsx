"use client";
// Song ngữ Việt / Anh cho web DAIVI.
// - useT() trả về: t (bộ chữ đang dùng), lang ("vi" | "en"), setLang, fmt (định dạng số theo ngôn ngữ)
// - Lựa chọn được nhớ trong trình duyệt (localStorage), lần sau vào trang vẫn đúng ngôn ngữ
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import vi, { type Dict } from "./vi";
import en from "./en";

// Kiểu Lang: ngôn ngữ (vi hoặc en)
export type Lang = "vi" | "en";
const DICTS: Record<Lang, Dict> = { vi, en };
const KEY = "daivi-lang";

// Kiểu Ctx: dữ liệu dùng chung về ngôn ngữ
type Ctx = {
  t: Dict;
  lang: Lang;
  locale: string;
  setLang: (l: Lang) => void;
  /** 1234567.8 → "1.234.568" (vi) hoặc "1,234,568" (en) */
  fmt: (n: number, digits?: number, unit?: string) => string;
  /** Đọc số người dùng gõ vào ô nhập theo đúng kiểu ngôn ngữ */
  parse: (s: string) => number;
};

const LangCtx = createContext<Ctx | null>(null);

// Hook useT: lấy bộ chữ và ngôn ngữ đang dùng
export function useT() {
  const v = useContext(LangCtx);
  if (!v) throw new Error("useT phải nằm trong LangProvider");
  return v;
}

// Component LangProvider: giữ ngôn ngữ đang chọn cho cả trang
export function LangProvider({ children }: { children: ReactNode }) {
  const [lang, setLangState] = useState<Lang>("vi");

  // Đọc lựa chọn cũ sau khi trang đã hiện (tránh lệch giữa server và trình duyệt)
  useEffect(() => {
    try {
      const saved = localStorage.getItem(KEY);
      if (saved === "vi" || saved === "en") setLangState(saved);
    } catch {
      /* trình duyệt chặn localStorage thì dùng tiếng Việt */
    }
  }, []);

  useEffect(() => {
    document.documentElement.lang = lang;
    document.documentElement.dataset.lang = lang;
    document.title = DICTS[lang].meta.title;
  }, [lang]);

  const setLang = useCallback((l: Lang) => {
    setLangState(l);
    try {
      localStorage.setItem(KEY, l);
    } catch {
      /* bỏ qua */
    }
  }, []);

  const locale = lang === "vi" ? "vi-VN" : "en-US";
  const fmt = useCallback(
    (n: number, digits = 0, unit = "") =>
      n.toLocaleString(locale, {
        minimumFractionDigits: digits,
        maximumFractionDigits: digits,
      }) + unit,
    [locale],
  );
  const parse = useCallback(
    (s: string) => {
      const clean =
        lang === "vi"
          ? s.replace(/\./g, "").replace(",", ".")
          : s.replace(/,/g, "");
      return parseFloat(clean) || 0;
    },
    [lang],
  );

  return (
    <LangCtx.Provider
      value={{ t: DICTS[lang], lang, locale, setLang, fmt, parse }}
    >
      {children}
    </LangCtx.Provider>
  );
}
