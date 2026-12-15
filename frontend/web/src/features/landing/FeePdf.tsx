"use client";
// Biểu phí dạng PDF: lấy biểu phí đang áp dụng từ /api/v1/public/prices rồi dựng file bằng pdfmake, hiện ngay trong trang
import { useEffect, useState } from "react";

type Item = {
  code: string;
  group: string;
  name: string;
  unit: string;
  current: number;
  since: string;
};

// tên nhóm theo thứ tự hiện trong file
const GROUPS: [string, string][] = [
  ["FEE", "Phí dịch vụ"],
  ["CARD", "Thẻ"],
  ["LOAN", "Lãi suất cho vay"],
  ["REF", "Lãi suất tham chiếu"],
  ["SAV", "Tiết kiệm"],
];

// Hàm val: viết mức phí theo đơn vị
function val(i: Item) {
  const n = i.current;
  const num = (x: number) => x.toLocaleString("vi-VN");
  if (i.unit === "VND") return n ? num(n) + " ₫" : "Miễn phí";
  if (i.unit === "USD") return num(n) + " USD";
  if (i.unit === "PCT_YEAR") return num(n) + " %/năm";
  return num(n) + " %";
}

// Hàm dmy: đổi ngày ISO thành dd/mm/yyyy
const dmy = (s: string) => s.slice(0, 10).split("-").reverse().join("/");

// Component FeePdf: hiện file PDF biểu phí chiếm cả trang
export default function FeePdf() {
  const [url, setUrl] = useState("");
  const [err, setErr] = useState(false);
  useEffect(() => {
    let u = "";
    (async () => {
      try {
        const r = await fetch("/api/v1/public/prices", { cache: "no-store" });
        const items: Item[] = (await r.json()).data.items;
        const [{ default: pdfMake }, fonts] = await Promise.all([
          import("pdfmake/build/pdfmake"),
          import("pdfmake/build/vfs_fonts"),
        ]);
        const vfs =
          (fonts as unknown as { default?: Record<string, string> }).default ??
          (fonts as unknown as Record<string, string>);
        (pdfMake as unknown as { vfs: unknown }).vfs = vfs;
        const logo = await fetch("/images/logo-mark.png")
          .then((x) => x.blob())
          .then(
            (b) =>
              new Promise<string>((ok) => {
                const fr = new FileReader();
                fr.onload = () => ok(String(fr.result));
                fr.readAsDataURL(b);
              }),
          );
        const NAVY = "#0B2A6B",
          LINE = "#DCE3EE";
        const content: unknown[] = [
          { image: logo, width: 140, alignment: "center" },
          {
            text: "BIỂU PHÍ",
            bold: true,
            fontSize: 18,
            color: NAVY,
            alignment: "center",
            margin: [0, 12, 0, 2],
          },
          {
            text:
              "Mức đang áp dụng ngày " + new Date().toLocaleDateString("vi-VN"),
            alignment: "center",
            color: "#8090A8",
            fontSize: 9,
            margin: [0, 0, 0, 14],
          },
        ];
        for (const [g, title] of GROUPS) {
          const rows = items.filter((i) => i.group === g);
          if (!rows.length) continue;
          content.push({
            text: title,
            bold: true,
            fontSize: 12,
            color: NAVY,
            margin: [0, 10, 0, 6],
          });
          content.push({
            table: {
              headerRows: 1,
              widths: ["*", 110, 80],
              body: [
                ["Nội dung", "Mức áp dụng", "Từ ngày"].map((t) => ({
                  text: t,
                  bold: true,
                  color: NAVY,
                  fillColor: "#DCE6F7",
                  alignment: "center",
                })),
                ...rows.map((i) => [
                  i.name,
                  { text: val(i), alignment: "center", bold: true },
                  { text: dmy(i.since), alignment: "center" },
                ]),
              ],
            },
            layout: {
              hLineColor: () => LINE,
              vLineColor: () => LINE,
              paddingTop: () => 5,
              paddingBottom: () => 5,
            },
          });
        }
        pdfMake
          .createPdf({
            pageSize: "A4",
            pageMargins: [50, 46, 50, 50],
            info: { title: "Biểu phí - DAIVI" },
            defaultStyle: { fontSize: 10, color: "#14213D" },
            footer: () => ({
              text: "© 2026 DAIVI Digital Banking",
              alignment: "center",
              fontSize: 8,
              color: "#9AA6BC",
              margin: [0, 16, 0, 0],
            }),
            content: content as never,
          })
          .getBlob((b: Blob) => {
            u = URL.createObjectURL(b);
            setUrl(u);
          });
      } catch {
        setErr(true);
      }
    })();
    return () => {
      if (u) URL.revokeObjectURL(u);
    };
  }, []);
  if (err)
    return (
      <p style={{ padding: 40, textAlign: "center" }}>
        Chưa tải được biểu phí, vui lòng thử lại sau.
      </p>
    );
  if (!url)
    return (
      <p style={{ padding: 40, textAlign: "center", color: "#586A8A" }}>
        Đang tạo biểu phí…
      </p>
    );
  return (
    <iframe
      src={url}
      title="Biểu phí"
      style={{
        position: "fixed",
        inset: 0,
        width: "100%",
        height: "100%",
        border: 0,
      }}
    />
  );
}
