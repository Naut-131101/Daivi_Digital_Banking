// Sao kê tài khoản trên app: file PDF (cùng phong cách biên lai: logo, 4 ô số dư, bảng, dòng Tổng cộng, chân trang ©)
// và file Excel (mẫu x2). Dữ liệu lấy từ GET /customer/history/statement. Xong thì mở hộp chia sẻ / lưu file của điện thoại.
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/services.dart';
import 'package:path_provider/path_provider.dart';
import 'package:pdf/pdf.dart';
import 'package:pdf/widgets.dart' as pw;
import 'package:share_plus/share_plus.dart';

import '../widgets/kit.dart';
import 'xlsx.dart';

// Hàm shareFile: ghi file vào thư mục tạm rồi mở hộp chia sẻ (lưu vào Tệp, gửi Zalo, email...)
Future<void> shareFile(Uint8List bytes, String name) async {
  final dir = await getTemporaryDirectory();
  final f = File('${dir.path}/$name');
  await f.writeAsBytes(bytes);
  await SharePlus.instance.share(ShareParams(files: [XFile(f.path)]));
}

// Hàm _rows: các dòng giao dịch của sao kê (Thời gian, Mã GD, Ghi nợ, Ghi có, Số dư sau, Đối tác, Nội dung)
List<List<Object?>> _rows(List<dynamic> items) => [
      for (final t in items.cast<Map<String, dynamic>>())
        [
          dmyHm(t['created_at'] as String),
          t['ref'],
          t['direction'] == 'DEBIT' ? t['amount'] : null,
          t['direction'] == 'CREDIT' ? t['amount'] : null,
          t['balance_after'],
          [t['counterparty_name'], t['counterparty_bank']]
              .where((x) => x != null && '$x'.isNotEmpty)
              .join(' · '),
          t['description'],
        ]
    ];

// Hàm _period: "2026-11-16", "2026-12-15" → "16/11/2026 - 15/12/2026"
String _period(Map<String, dynamic> s) {
  String d(String x) => x.split('-').reversed.join('/');
  return '${d(s['from'] as String)} - ${d(s['to'] as String)}';
}

/// Hàm statementXlsx: file Excel sao kê
Uint8List statementXlsx(Map<String, dynamic> s, Map<String, String> L) =>
    buildXlsx(
      title: L['title']!,
      info: [
        (L['owner']!, s['customer'] as String),
        (L['acc']!, s['account_no'] as String),
        (L['period']!, _period(s)),
        (L['opening']!, numText(s['opening'] as num)),
        (L['closing']!, numText(s['closing'] as num)),
      ],
      cols: [
        XCol(L['time']!, 20),
        XCol(L['ref']!, 22),
        XCol(L['debit']!, 18, money: true),
        XCol(L['credit']!, 18, money: true),
        XCol(L['bal']!, 19, money: true),
        XCol(L['party']!, 26),
        XCol(L['desc']!, 36),
      ],
      rows: _rows(s['items'] as List),
      total: [
        L['total']!,
        '',
        s['total_out'],
        s['total_in'],
        s['closing'],
        '',
        ''
      ],
    );

/// Hàm statementPdf: file PDF sao kê khổ A4 ngang
Future<Uint8List> statementPdf(
    Map<String, dynamic> s, Map<String, String> L) async {
  final font =
      pw.Font.ttf(await rootBundle.load('assets/fonts/Roboto-Regular.ttf'));
  final bold =
      pw.Font.ttf(await rootBundle.load('assets/fonts/Roboto-Medium.ttf'));
  final logo = pw.MemoryImage(
      (await rootBundle.load('assets/images/logo-mark.png'))
          .buffer
          .asUint8List());
  const navy = PdfColor.fromInt(0xFF0B2A6B);
  const head = PdfColor.fromInt(0xFFDCE6F7);
  const box = PdfColor.fromInt(0xFFEEF4FF);
  const tot = PdfColor.fromInt(0xFFFFF4D6);
  const line = PdfColor.fromInt(0xFFC9D3E3);
  const grey = PdfColor.fromInt(0xFF586A8A);
  // Hàm cellText: một ô trong bảng
  pw.Widget c(String t, {bool b = false}) => pw.Padding(
        padding: const pw.EdgeInsets.symmetric(horizontal: 4, vertical: 5),
        child: pw.Text(t,
            textAlign: pw.TextAlign.center,
            style: pw.TextStyle(
                fontSize: 8.5,
                fontWeight: b ? pw.FontWeight.bold : pw.FontWeight.normal,
                color: b ? navy : null)),
      );
  String m(Object? v) => v is num ? numText(v) : '';
  final rows = _rows(s['items'] as List);
  final doc = pw.Document(theme: pw.ThemeData.withFont(base: font, bold: bold));
  doc.addPage(pw.MultiPage(
    pageFormat: PdfPageFormat.a4.landscape,
    margin: const pw.EdgeInsets.fromLTRB(28, 24, 28, 28),
    footer: (_) => pw.Center(
        child: pw.Text('© 2026 DAIVI Digital Banking',
            style: const pw.TextStyle(
                fontSize: 8, color: PdfColor.fromInt(0xFF9AA6BC)))),
    build: (_) => [
      pw.Center(child: pw.Image(logo, height: 30)),
      pw.SizedBox(height: 8),
      pw.Center(
          child: pw.Text(L['title']!,
              style: pw.TextStyle(
                  fontSize: 16, fontWeight: pw.FontWeight.bold, color: navy))),
      pw.SizedBox(height: 12),
      pw.Row(crossAxisAlignment: pw.CrossAxisAlignment.start, children: [
        pw.Expanded(
          flex: 4,
          child: pw.Column(
              crossAxisAlignment: pw.CrossAxisAlignment.start,
              children: [
                for (final (k, v) in [
                  (L['owner']!, s['customer'] as String),
                  (L['acc']!, s['account_no'] as String),
                  (L['period']!, _period(s)),
                ])
                  pw.Padding(
                    padding: const pw.EdgeInsets.only(bottom: 3),
                    child: pw.Row(children: [
                      pw.SizedBox(
                          width: 80,
                          child: pw.Text(k,
                              style: const pw.TextStyle(
                                  fontSize: 9, color: grey))),
                      pw.Text(v,
                          style: pw.TextStyle(
                              fontSize: 9, fontWeight: pw.FontWeight.bold)),
                    ]),
                  ),
              ]),
        ),
        for (final (k, v) in [
          (L['opening']!, s['opening'] as num),
          (L['inSum']!, s['total_in'] as num),
          (L['outSum']!, s['total_out'] as num),
          (L['closing']!, s['closing'] as num),
        ])
          pw.Expanded(
            flex: 2,
            child: pw.Container(
              margin: const pw.EdgeInsets.only(left: 6),
              padding:
                  const pw.EdgeInsets.symmetric(vertical: 7, horizontal: 6),
              decoration: pw.BoxDecoration(
                  color: box, borderRadius: pw.BorderRadius.circular(6)),
              child: pw.Column(children: [
                pw.Text(k, style: const pw.TextStyle(fontSize: 8, color: grey)),
                pw.SizedBox(height: 3),
                pw.Text(numText(v),
                    style: pw.TextStyle(
                        fontSize: 11,
                        fontWeight: pw.FontWeight.bold,
                        color: navy)),
              ]),
            ),
          ),
      ]),
      pw.SizedBox(height: 12),
      pw.Table(
        border: pw.TableBorder.all(color: line, width: .6),
        columnWidths: const {
          0: pw.FlexColumnWidth(1.4),
          1: pw.FlexColumnWidth(1.6),
          2: pw.FlexColumnWidth(1.2),
          3: pw.FlexColumnWidth(1.2),
          4: pw.FlexColumnWidth(1.3),
          5: pw.FlexColumnWidth(1.8),
          6: pw.FlexColumnWidth(2.6),
        },
        children: [
          pw.TableRow(
            decoration: const pw.BoxDecoration(color: head),
            repeat: true,
            children: [
              for (final k in [
                'time',
                'ref',
                'debit',
                'credit',
                'bal',
                'party',
                'desc'
              ])
                c(L[k]!, b: true)
            ],
          ),
          for (final r in rows)
            pw.TableRow(children: [
              c('${r[0]}'),
              c('${r[1]}'),
              c(m(r[2])),
              c(m(r[3])),
              c(m(r[4])),
              c('${r[5]}'),
              c('${r[6] ?? ''}')
            ]),
          pw.TableRow(
            decoration: const pw.BoxDecoration(color: tot),
            children: [
              c(L['total']!, b: true),
              c(''),
              c(m(s['total_out']), b: true),
              c(m(s['total_in']), b: true),
              c(m(s['closing']), b: true),
              c(''),
              c('')
            ],
          ),
        ],
      ),
    ],
  ));
  return doc.save();
}
