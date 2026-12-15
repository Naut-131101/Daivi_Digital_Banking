// Biên lai chuyển tiền trên app, cùng mẫu A đã chốt ở web (11/12):
// giấy trắng, logo DAIVI ở giữa, vòng tròn xanh lá có dấu tích, "Giao dịch thành công", số tiền, các dòng thông tin,
// đường kẻ đứt, chân trang "© 2026 DAIVI Digital Banking", mép dưới răng cưa. Chia sẻ được dưới dạng ảnh PNG.
import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:path_provider/path_provider.dart';
import 'package:share_plus/share_plus.dart';

import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/kit.dart';

/// Widget ReceiptCard: tờ biên lai (t là lệnh chuyển tiền backend trả về)
class ReceiptCard extends StatelessWidget {
  final Map<String, dynamic> t;
  const ReceiptCard(this.t, {super.key});

  @override
  Widget build(BuildContext context) {
    final held = t['status'] == 'HELD';
    final acc = t['to_account_no'] as String;
    final card = acc.length >= 16 && acc.startsWith('9704');
    final rows = <(String, String)>[
      (tr(context, 'tf.to'), t['to_name'] as String),
      (tr(context, 'tf.bank'), t['bank_name'] as String),
      (
        tr(context, card ? 'tf.cardNo' : 'tf.accNo'),
        card
            ? '${acc.substring(0, 6)} •••• ${acc.substring(acc.length - 4)}'
            : acc
      ),
      (tr(context, 'tf.from'), t['from_account_no'] as String),
      (tr(context, 'tf.note'), (t['note'] as String?) ?? ''),
      (
        tr(context, 'tf.fee'),
        (t['fee'] as num? ?? 0) == 0
            ? tr(context, 'tf.free')
            : money(t['fee'] as num)
      ),
      (tr(context, 'tf.ref'), t['ref'] as String),
      (
        tr(context, 'tf.time'),
        dmyHm((t['done_at'] ?? t['created_at']) as String)
      ),
    ];
    final tone = held ? C.warn : C.ok;
    return ClipPath(
      clipper: _Scallop(),
      child: Container(
        color: Colors.white,
        padding: const EdgeInsets.fromLTRB(22, 26, 22, 30),
        child: Column(mainAxisSize: MainAxisSize.min, children: [
          Image.asset('assets/images/logo-mark.png', height: 34),
          const SizedBox(height: 18),
          Container(
            width: 54,
            height: 54,
            decoration: BoxDecoration(color: tone, shape: BoxShape.circle),
            child: Icon(held ? Icons.schedule : Icons.check_rounded,
                color: Colors.white, size: 32),
          ),
          const SizedBox(height: 10),
          Text(tr(context, held ? 'tf.heldTitle' : 'tf.okTitle'),
              style: TextStyle(
                  color: tone, fontSize: 17, fontWeight: FontWeight.w700)),
          const SizedBox(height: 6),
          Text(money(t['amount'] as num),
              style: const TextStyle(
                  color: C.deep, fontSize: 32, fontWeight: FontWeight.w800)),
          const SizedBox(height: 16),
          const _Dash(),
          for (var i = 0; i < rows.length; i++)
            Container(
              padding: const EdgeInsets.symmetric(vertical: 10),
              decoration: BoxDecoration(
                  border: i == 0
                      ? null
                      : const Border(
                          top: BorderSide(color: Color(0xFFEEF1F6)))),
              child:
                  Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text(rows[i].$1,
                    style: const TextStyle(color: C.muted, fontSize: 13.5)),
                const SizedBox(width: 14),
                Expanded(
                    child: Text(rows[i].$2,
                        textAlign: TextAlign.right,
                        style: const TextStyle(
                            color: C.text,
                            fontWeight: FontWeight.w700,
                            fontSize: 13.5))),
              ]),
            ),
          const _Dash(),
          const SizedBox(height: 12),
          const Text('© 2026 DAIVI Digital Banking',
              style: TextStyle(color: Color(0xFF9AA6BC), fontSize: 11.5)),
        ]),
      ),
    );
  }
}

// Widget _Dash: đường kẻ đứt ngang
class _Dash extends StatelessWidget {
  const _Dash();
  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (_, c) => Row(
          children: List.generate(
              (c.maxWidth / 9).floor(),
              (_) => Container(
                  width: 5,
                  height: 1.4,
                  margin: const EdgeInsets.only(right: 4),
                  color: C.line)),
        ),
      );
}

// Lớp _Scallop: cắt mép dưới thành hình răng cưa tròn (vừa khít chiều ngang)
class _Scallop extends CustomClipper<Path> {
  @override
  Path getClip(Size s) {
    final n = (s.width / 20).round();
    final step = s.width / n;
    final r = step / 2;
    final p = Path()
      ..moveTo(0, 0)
      ..lineTo(s.width, 0)
      ..lineTo(s.width, s.height - r);
    for (var i = n - 1; i >= 0; i--) {
      p.arcToPoint(Offset(i * step, s.height - r),
          radius: Radius.circular(r), clockwise: true);
    }
    p.close();
    return p;
  }

  @override
  bool shouldReclip(covariant CustomClipper<Path> oldClipper) => false;
}

/// Hàm shareReceipt: chụp tờ biên lai (bọc trong RepaintBoundary có key) thành ảnh PNG rồi mở hộp chia sẻ
Future<void> shareReceipt(GlobalKey key, String ref) async {
  final box = key.currentContext?.findRenderObject() as RenderRepaintBoundary?;
  if (box == null) return;
  final img = await box.toImage(pixelRatio: 3);
  final data = await img.toByteData(format: ui.ImageByteFormat.png);
  if (data == null) return;
  final dir = await getTemporaryDirectory();
  final f = File('${dir.path}/bien-lai-$ref.png');
  await f.writeAsBytes(data.buffer.asUint8List());
  await SharePlus.instance.share(ShareParams(files: [XFile(f.path)]));
}
