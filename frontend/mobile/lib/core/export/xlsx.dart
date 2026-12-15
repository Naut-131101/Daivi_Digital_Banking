// Tạo file Excel (.xlsx) trên app theo mẫu đã chốt ở web (11/12): Times New Roman cỡ 13, chữ căn giữa,
// bảng có viền đủ ô, đầu bảng xanh nhạt chữ đậm, dòng Tổng cộng nền vàng nhạt, không logo, không chân trang.
// File .xlsx thực chất là file zip chứa vài file XML, em tự ghép (không cần thư viện Excel).
import 'dart:convert';
import 'dart:typed_data';

import 'package:archive/archive.dart';

/// Lớp XCol: một cột của bảng (money = số tiền, hiện có dấu ngăn cách)
class XCol {
  final String h;
  final double w;
  final bool money;
  const XCol(this.h, this.w, {this.money = false});
}

// Hàm _esc: thay ký tự đặc biệt trong XML
String _esc(String s) => s
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;');

// Hàm _col: số thứ tự cột (bắt đầu từ 1) → chữ cột Excel (1 → A, 27 → AA)
String _col(int n) {
  var s = '';
  while (n > 0) {
    final m = (n - 1) % 26;
    s = String.fromCharCode(65 + m) + s;
    n = (n - 1) ~/ 26;
  }
  return s;
}

/// Hàm buildXlsx: dựng file Excel gồm tiêu đề, khối thông tin (nhãn – giá trị) và một bảng có dòng tổng.
Uint8List buildXlsx({
  required String title,
  required List<(String, String)> info,
  required List<XCol> cols,
  required List<List<Object?>> rows,
  List<Object?>? total,
}) {
  final n = cols.length;
  final sb = StringBuffer();
  var r = 1;
  // Hàm cell: một ô (chữ hoặc số) với kiểu s (xem styles.xml bên dưới)
  String cell(int c, int row, Object? v, int s) {
    final ref = '${_col(c)}$row';
    if (v == null || (v is String && v.isEmpty)) return '<c r="$ref" s="$s"/>';
    if (v is num) return '<c r="$ref" s="$s"><v>$v</v></c>';
    return '<c r="$ref" s="$s" t="inlineStr"><is><t xml:space="preserve">${_esc(v.toString())}</t></is></c>';
  }

  // Dòng 1: tiêu đề gộp ngang cả bảng
  sb.write('<row r="1" ht="32" customHeight="1">${cell(1, 1, title, 1)}</row>');
  r = 3;
  for (final (k, v) in info) {
    sb.write(
        '<row r="$r" ht="22" customHeight="1">${cell(1, r, k, 2)}${cell(2, r, v, 3)}</row>');
    r++;
  }
  if (info.isNotEmpty) r++;
  // Đầu bảng
  final head = r;
  sb.write('<row r="$r" ht="36" customHeight="1">');
  for (var i = 0; i < n; i++) {
    sb.write(cell(i + 1, r, cols[i].h, 4));
  }
  sb.write('</row>');
  r++;
  // Các dòng dữ liệu, ước lượng số dòng chữ bị xuống dòng để đặt chiều cao (Excel không tự giãn khi mở file)
  final body = [...rows, if (total != null) total];
  for (var ri = 0; ri < body.length; ri++) {
    final isTotal = total != null && ri == body.length - 1;
    final row = body[ri];
    var lines = 1;
    for (var i = 0; i < n && i < row.length; i++) {
      final len = (row[i] ?? '').toString().length;
      final l = (len / (cols[i].w * .85)).ceil();
      if (l > lines) lines = l;
    }
    final ht = lines * 18 + 6 < 24 ? 24 : lines * 18 + 6;
    sb.write('<row r="$r" ht="$ht" customHeight="1">');
    for (var i = 0; i < n; i++) {
      final v = i < row.length ? row[i] : null;
      final isMoney = cols[i].money && v is num;
      sb.write(
          cell(i + 1, r, v, isTotal ? (isMoney ? 8 : 7) : (isMoney ? 6 : 5)));
    }
    sb.write('</row>');
    r++;
  }
  final last = _col(n);
  final colsXml = StringBuffer('<cols>');
  for (var i = 0; i < n; i++) {
    colsXml.write(
        '<col min="${i + 1}" max="${i + 1}" width="${cols[i].w}" customWidth="1"/>');
  }
  colsXml.write('</cols>');
  final sheet = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
      '<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">'
      '<sheetPr><pageSetUpPr fitToPage="1"/></sheetPr>'
      '<dimension ref="A1:$last${r - 1}"/>'
      '<sheetViews><sheetView workbookViewId="0" showGridLines="0"/></sheetViews>'
      '<sheetFormatPr defaultRowHeight="20"/>'
      '$colsXml'
      '<sheetData>$sb</sheetData>'
      '<mergeCells count="1"><mergeCell ref="A1:${last}1"/></mergeCells>'
      '<pageMargins left="0.4" right="0.4" top="0.5" bottom="0.5" header="0.3" footer="0.3"/>'
      '<pageSetup paperSize="9" orientation="landscape" fitToWidth="1" fitToHeight="0"/>'
      '</worksheet>';
  // 9 kiểu ô: 0 thường, 1 tiêu đề, 2 nhãn xám, 3 giá trị đậm, 4 đầu bảng, 5 ô chữ, 6 ô tiền, 7 ô tổng chữ, 8 ô tổng tiền
  const styles = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
      '<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">'
      '<numFmts count="1"><numFmt numFmtId="164" formatCode="#,##0"/></numFmts>'
      '<fonts count="5">'
      '<font><sz val="13"/><name val="Times New Roman"/></font>'
      '<font><b/><sz val="13"/><name val="Times New Roman"/></font>'
      '<font><b/><sz val="18"/><color rgb="FF0B2A6B"/><name val="Times New Roman"/></font>'
      '<font><b/><sz val="13"/><color rgb="FF0B2A6B"/><name val="Times New Roman"/></font>'
      '<font><sz val="13"/><color rgb="FF586A8A"/><name val="Times New Roman"/></font>'
      '</fonts>'
      '<fills count="4">'
      '<fill><patternFill patternType="none"/></fill>'
      '<fill><patternFill patternType="gray125"/></fill>'
      '<fill><patternFill patternType="solid"><fgColor rgb="FFDCE6F7"/><bgColor indexed="64"/></patternFill></fill>'
      '<fill><patternFill patternType="solid"><fgColor rgb="FFFFF4D6"/><bgColor indexed="64"/></patternFill></fill>'
      '</fills>'
      '<borders count="2">'
      '<border><left/><right/><top/><bottom/><diagonal/></border>'
      '<border><left style="thin"><color rgb="FFC9D3E3"/></left><right style="thin"><color rgb="FFC9D3E3"/></right>'
      '<top style="thin"><color rgb="FFC9D3E3"/></top><bottom style="thin"><color rgb="FFC9D3E3"/></bottom><diagonal/></border>'
      '</borders>'
      '<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>'
      '<cellXfs count="9">'
      '<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>'
      '<xf numFmtId="0" fontId="2" fillId="0" borderId="0" xfId="0" applyFont="1" applyAlignment="1"><alignment horizontal="center" vertical="center"/></xf>'
      '<xf numFmtId="0" fontId="4" fillId="0" borderId="0" xfId="0" applyFont="1" applyAlignment="1"><alignment vertical="center"/></xf>'
      '<xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1" applyAlignment="1"><alignment vertical="center"/></xf>'
      '<xf numFmtId="0" fontId="3" fillId="2" borderId="1" xfId="0" applyFont="1" applyFill="1" applyBorder="1" applyAlignment="1"><alignment horizontal="center" vertical="center" wrapText="1"/></xf>'
      '<xf numFmtId="0" fontId="0" fillId="0" borderId="1" xfId="0" applyBorder="1" applyAlignment="1"><alignment horizontal="center" vertical="center" wrapText="1"/></xf>'
      '<xf numFmtId="164" fontId="0" fillId="0" borderId="1" xfId="0" applyNumberFormat="1" applyBorder="1" applyAlignment="1"><alignment horizontal="center" vertical="center"/></xf>'
      '<xf numFmtId="0" fontId="1" fillId="3" borderId="1" xfId="0" applyFont="1" applyFill="1" applyBorder="1" applyAlignment="1"><alignment horizontal="center" vertical="center" wrapText="1"/></xf>'
      '<xf numFmtId="164" fontId="1" fillId="3" borderId="1" xfId="0" applyNumberFormat="1" applyFont="1" applyFill="1" applyBorder="1" applyAlignment="1"><alignment horizontal="center" vertical="center"/></xf>'
      '</cellXfs>'
      '<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles>'
      '</styleSheet>';
  final sheetName = _esc(title.length > 31 ? title.substring(0, 31) : title)
      .replaceAll(RegExp(r'[\\/?*\[\]:]'), '-');
  final files = <String, String>{
    '[Content_Types].xml': '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
        '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">'
        '<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>'
        '<Default Extension="xml" ContentType="application/xml"/>'
        '<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>'
        '<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>'
        '<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>'
        '</Types>',
    '_rels/.rels': '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
        '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">'
        '<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>'
        '</Relationships>',
    'xl/workbook.xml': '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
        '<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">'
        '<sheets><sheet name="$sheetName" sheetId="1" r:id="rId1"/></sheets></workbook>',
    'xl/_rels/workbook.xml.rels': '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
        '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">'
        '<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>'
        '<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>'
        '</Relationships>',
    'xl/styles.xml': styles,
    'xl/worksheets/sheet1.xml': sheet,
  };
  final a = Archive();
  files.forEach((name, text) {
    final b = utf8.encode(text);
    a.addFile(ArchiveFile(name, b.length, b));
  });
  // archive 3.x trả List<int>?, 4.x trả Uint8List: ép kiểu chung về List để chạy được cả hai bản
  final zipped = ZipEncoder().encode(a) as List;
  return Uint8List.fromList(List<int>.from(zipped));
}
