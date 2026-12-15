// File Excel dùng chung cho các nút "Xuất Excel" (sao kê, nhật ký hệ thống, sổ cái, báo cáo)
// Kiểu chốt 11/12: Times New Roman cỡ 13, chữ căn giữa, bảng có viền đủ ô, đầu bảng xanh nhạt, dòng tổng màu vàng nhạt

import type { Cell, Worksheet } from "exceljs";

const FONT = "Times New Roman";
const NAVY = "FF0B2A6B";
const BLUE = "FF1450A8";
const GREY = "FF586A8A";
const LINE = { style: "thin" as const, color: { argb: "FFC9D3E3" } };
const BOX = { top: LINE, left: LINE, bottom: LINE, right: LINE };

// Kiểu Col: một cột của bảng (money = số tiền, hiện có dấu phân cách)
export type Col = { h: string; w: number; money?: boolean };

// Kiểu Part: các phần của trang tính, xếp từ trên xuống
export type Part =
  | { kind: "info"; rows: [string, string][] }
  | { kind: "boxes"; items: [string, number][] }
  // head: thông tin bên trái, ô số liệu bên phải trên cùng các dòng (bảng từ 8 cột trở lên)
  | { kind: "head"; rows: [string, string][]; items: [string, number][] }
  | {
      kind: "table";
      cols: Col[];
      rows: (string | number | null)[][];
      total?: (string | number | null)[];
      // groups: đầu bảng 2 tầng, mỗi nhóm [tên, số cột]; nhóm 1 cột thì gộp dọc 2 tầng
      groups?: [string, number][];
    }
  | { kind: "gap" };

// Hàm fill: tô nền một ô
const fill = (c: Cell, argb: string) => {
  c.fill = { type: "pattern", pattern: "solid", fgColor: { argb } };
};

// Hàm money: định dạng số tiền cho ô
const money = (c: Cell) => {
  c.numFmt = "#,##0";
};

// Hàm sheet: dựng trang tính theo tiêu đề và các phần
function sheet(ws: Worksheet, title: string, parts: Part[]) {
  const n = Math.max(
    4,
    ...parts.map((p) => (p.kind === "table" ? p.cols.length : 4)),
  );
  // độ rộng cột lấy theo bảng rộng nhất
  const widest = parts.find(
    (p): p is Extract<Part, { kind: "table" }> =>
      p.kind === "table" && p.cols.length === n,
  );
  ws.columns = Array.from({ length: n }, (_, i) => ({
    width: widest?.cols[i]?.w ?? 22,
  }));
  ws.views = [{ showGridLines: false }];
  ws.pageSetup = {
    orientation: "landscape",
    fitToPage: true,
    fitToWidth: 1,
    fitToHeight: 0,
  };
  // bảng hẹp thì phần đầu tách thành thông tin rồi tới ô số liệu bên dưới
  const list: Part[] = parts.flatMap((p): Part[] =>
    p.kind === "head" && n - p.items.length < 4
      ? [
          { kind: "info", rows: p.rows },
          { kind: "boxes", items: p.items },
        ]
      : [p],
  );
  let r = 1;
  ws.mergeCells(r, 1, r, n);
  const t = ws.getCell(r, 1);
  t.value = title;
  t.font = { name: FONT, size: 18, bold: true, color: { argb: NAVY } };
  t.alignment = { horizontal: "center", vertical: "middle" };
  ws.getRow(r).height = 32;
  r += 2;
  for (const p of list) {
    if (p.kind === "gap") {
      r++;
      continue;
    }
    if (p.kind === "info") {
      p.rows.forEach(([k, v]) => {
        ws.mergeCells(r, 2, r, Math.min(n, 4));
        const a = ws.getCell(r, 1);
        a.value = k;
        a.font = { name: FONT, size: 13, color: { argb: GREY } };
        const b = ws.getCell(r, 2);
        b.value = v;
        b.font = { name: FONT, size: 13, bold: true };
        ws.getRow(r).height = 22;
        r++;
      });
      r++;
      continue;
    }
    if (p.kind === "head") {
      const start = n - p.items.length;
      p.rows.forEach(([k, v], i) => {
        const a = ws.getCell(r + i, 1);
        a.value = k;
        a.font = { name: FONT, size: 13, color: { argb: GREY } };
        const b = ws.getCell(r + i, 2);
        b.value = v;
        b.font = { name: FONT, size: 13, bold: true };
        ws.getRow(r + i).height = 22;
      });
      p.items.forEach(([k, v], i) => {
        const a = ws.getCell(r, start + i);
        a.value = k;
        a.font = { name: FONT, size: 13, color: { argb: GREY } };
        const b = ws.getCell(r + 1, start + i);
        b.value = v;
        b.font = { name: FONT, size: 15, bold: true, color: { argb: BLUE } };
        money(b);
        for (const x of [a, b]) {
          fill(x, "FFEEF4FF");
          x.border = BOX;
          x.alignment = {
            horizontal: "center",
            vertical: "middle",
            wrapText: true,
          };
        }
      });
      ws.getRow(r + 1).height = 26;
      r += Math.max(p.rows.length, 2) + 1;
      continue;
    }
    if (p.kind === "boxes") {
      // mỗi ô số liệu chiếm đều một phần chiều ngang
      const span = Math.floor(n / p.items.length);
      p.items.forEach(([k, v], i) => {
        const c1 = 1 + i * span,
          c2 = i === p.items.length - 1 ? n : c1 + span - 1;
        ws.mergeCells(r, c1, r, c2);
        ws.mergeCells(r + 1, c1, r + 1, c2);
        const a = ws.getCell(r, c1);
        a.value = k;
        a.font = { name: FONT, size: 13, color: { argb: GREY } };
        const b = ws.getCell(r + 1, c1);
        b.value = v;
        b.font = { name: FONT, size: 15, bold: true, color: { argb: BLUE } };
        money(b);
        for (const rr of [r, r + 1])
          for (let c = c1; c <= c2; c++) {
            const x = ws.getCell(rr, c);
            fill(x, "FFEEF4FF");
            x.border = BOX;
            x.alignment = { horizontal: "center", vertical: "middle" };
          }
      });
      ws.getRow(r).height = 22;
      ws.getRow(r + 1).height = 26;
      r += 3;
      continue;
    }
    // bảng: dòng đầu xanh nhạt, chữ đậm
    const head = r;
    const th = (x: Cell, v: string) => {
      x.value = v;
      x.font = { name: FONT, size: 13, bold: true, color: { argb: NAVY } };
      fill(x, "FFDCE6F7");
    };
    if (p.groups) {
      let c = 1;
      for (const [g, span] of p.groups) {
        for (let i = c; i < c + span; i++) {
          th(ws.getCell(r, i), g);
          th(ws.getCell(r + 1, i), span === 1 ? g : p.cols[i - 1].h);
        }
        if (span === 1) ws.mergeCells(r, c, r + 1, c);
        else ws.mergeCells(r, c, r, c + span - 1);
        c += span;
      }
      ws.getRow(r).height = 24;
      ws.getRow(r + 1).height = 24;
      r += 2;
    } else {
      p.cols.forEach((c, i) => th(ws.getCell(r, i + 1), c.h));
      ws.getRow(r).height = 36;
      r++;
    }
    const body = p.total ? [...p.rows, p.total] : p.rows;
    body.forEach((row, ri) => {
      const isTotal = !!p.total && ri === body.length - 1;
      row.forEach((v, i) => {
        const x = ws.getCell(r, i + 1);
        x.value = v ?? "";
        x.font = { name: FONT, size: 13, bold: isTotal };
        if (p.cols[i]?.money && typeof v === "number") money(x);
        if (isTotal) fill(x, "FFFFF4D6");
      });
      // ước lượng số dòng chữ bị xuống dòng để đặt chiều cao (Excel không tự giãn khi mở file)
      const lines = Math.max(
        1,
        ...row.map((v, i) =>
          Math.ceil(
            String(v ?? "").length / Math.max(1, (p.cols[i]?.w ?? 20) * 0.85),
          ),
        ),
      );
      ws.getRow(r).height = Math.max(24, lines * 18 + 6);
      r++;
    });
    // viền đủ ô và căn giữa cho cả bảng
    for (let rr = head; rr < r; rr++)
      for (let c = 1; c <= p.cols.length; c++) {
        const x = ws.getCell(rr, c);
        x.border = BOX;
        x.alignment = {
          horizontal: "center",
          vertical: "middle",
          wrapText: true,
        };
      }
    r++;
  }
}

// Hàm downloadExcel: tạo file .xlsx rồi tải về máy (thư viện exceljs chỉ tải khi bấm nút)
export async function downloadExcel(
  name: string,
  title: string,
  parts: Part[],
) {
  const { Workbook } = await import("exceljs");
  const wb = new Workbook();
  wb.creator = "DAIVI";
  // tên trang tính không được chứa / \\ ? * [ ] : và tối đa 31 ký tự
  const tab = title.replace(/[\\/?*[\]:]/g, "-").slice(0, 31);
  sheet(wb.addWorksheet(tab), title, parts);
  const buf = await wb.xlsx.writeBuffer();
  const url = URL.createObjectURL(
    new Blob([buf], {
      type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    }),
  );
  const a = document.createElement("a");
  a.href = url;
  a.download = name.endsWith(".xlsx") ? name : name + ".xlsx";
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
