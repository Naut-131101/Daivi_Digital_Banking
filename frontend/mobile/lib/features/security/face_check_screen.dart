// Xác thực khuôn mặt cho giao dịch chuyển tiền trên web: app quét QR "daivi://face?t=..." trên máy tính,
// hiện thông tin giao dịch để khách biết mình đang xác nhận giao dịch nào, rồi chụp khuôn mặt gửi lên.
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import 'package:provider/provider.dart';

import '../../core/network/api.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/camera_capture.dart';
import '../../core/widgets/common.dart';

// Màn FaceCheckScreen: xác thực khuôn mặt cho giao dịch trên web
class FaceCheckScreen extends StatefulWidget {
  final String token;
  final bool
      inApp; // true: giao dịch làm ngay trên app (quét xong thì quay lại màn trước)
  const FaceCheckScreen({super.key, required this.token, this.inApp = false});
  @override
  State<FaceCheckScreen> createState() => _FaceCheckScreenState();
}

// State của FaceCheckScreen: giữ thông tin giao dịch và trạng thái
class _FaceCheckScreenState extends State<FaceCheckScreen> {
  Map<String, dynamic>? _tx;
  String _err = '';
  bool _busy = false;
  bool _done = false;

  @override
  void initState() {
    super.initState();
    _open();
  }

  // Hàm _open: lấy thông tin giao dịch theo mã trong QR
  Future<void> _open() async {
    try {
      final d =
          await Api.call('/face-check/open', body: {'token': widget.token});
      if (mounted) setState(() => _tx = d);
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  // Hàm _scan: chụp khuôn mặt rồi gửi lên backend
  Future<void> _scan() async {
    final img = await CaptureScreen.open(context,
        face: true,
        title: trr(context, 'face.title'),
        hint: trr(context, 'face.sub'));
    if (img == null || !mounted) return;
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await Api.call('/face-check/submit',
          body: {'token': widget.token, 'face_image': img});
      if (!mounted) return;
      if (widget.inApp) {
        Navigator.of(context).pop(true);
        return;
      }
      setState(() => _done = true);
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final lang = context.watch<L10n>().lang;
    final money = NumberFormat.decimalPattern(lang == 'vi' ? 'vi_VN' : 'en_US');
    final tx = _tx;
    if (_done) {
      return StepPage(title: tr(context, 'fc.title'), children: [
        const Center(
            child: CircleAvatar(
                radius: 36,
                backgroundColor: C.okPale,
                child: Icon(Icons.check, size: 40, color: C.ok))),
        const SizedBox(height: 14),
        Text(tr(context, 'fc.doneTitle'),
            textAlign: TextAlign.center,
            style: const TextStyle(fontSize: 20, fontWeight: FontWeight.w700)),
        Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Text(tr(context, 'fc.doneSub'),
                textAlign: TextAlign.center,
                style: const TextStyle(color: C.muted))),
        const SizedBox(height: 20),
        Btn(tr(context, 'fc.close'), onTap: () => Navigator.of(context).pop()),
      ]);
    }
    return StepPage(
        title: tr(context, 'fc.title'),
        sub: tr(context, widget.inApp ? 'fc.subApp' : 'fc.sub'),
        children: [
          Note(_err),
          if (tx == null && _err.isEmpty)
            const Padding(
                padding: EdgeInsets.all(30),
                child: Center(child: CircularProgressIndicator())),
          // U-36: QR tăng hạn mức (không phải lệnh chuyển tiền) thì hiện hạn mức mới khách đang xin
          if (tx != null && tx['purpose'] == 'LIMIT_UP') ...[
            Container(
              padding: const EdgeInsets.symmetric(vertical: 16),
              margin: const EdgeInsets.only(bottom: 12),
              decoration: BoxDecoration(
                  color: C.pale, borderRadius: BorderRadius.circular(14)),
              child: Center(
                  child: Text(tr(context, 'fc.limitTitle'),
                      style: const TextStyle(
                          color: C.primary,
                          fontSize: 20,
                          fontWeight: FontWeight.w800))),
            ),
            InfoTable([
              (
                tr(context, 'fc.perTx'),
                '${money.format(tx['per_tx'] as num)} ₫'
              ),
              (
                tr(context, 'fc.perDay'),
                '${money.format(tx['per_day'] as num)} ₫'
              ),
              (tr(context, 'fc.owner'), tx['customer'].toString()),
            ]),
            const SizedBox(height: 6),
            Btn(tr(context, 'ekyc.face'),
                busy: _busy, icon: Icons.face_retouching_natural, onTap: _scan),
            const SizedBox(height: 10),
            Btn(tr(context, 'fc.notMe'),
                outline: true, onTap: () => Navigator.of(context).pop()),
          ],
          // U-23: QR tăng hạn mức thẻ thì hiện thẻ và hạn mức mới
          if (tx != null && tx['purpose'] == 'CARD_LIMIT_UP') ...[
            Container(
              padding: const EdgeInsets.symmetric(vertical: 16),
              margin: const EdgeInsets.only(bottom: 12),
              decoration: BoxDecoration(
                  color: C.pale, borderRadius: BorderRadius.circular(14)),
              child: Center(
                  child: Text(
                      '${tr(context, 'fc.cardTitle')} •••• ${tx['last4']}',
                      style: const TextStyle(
                          color: C.primary,
                          fontSize: 20,
                          fontWeight: FontWeight.w800))),
            ),
            InfoTable([
              (
                tr(context, 'fc.cardSpend'),
                '${money.format(tx['daily_limit'] as num)} ₫'
              ),
              (
                tr(context, 'fc.cardAtm'),
                '${money.format(tx['atm_limit'] as num)} ₫'
              ),
              (tr(context, 'fc.owner'), tx['customer'].toString()),
            ]),
            const SizedBox(height: 6),
            Btn(tr(context, 'ekyc.face'),
                busy: _busy, icon: Icons.face_retouching_natural, onTap: _scan),
            const SizedBox(height: 10),
            Btn(tr(context, 'fc.notMe'),
                outline: true, onTap: () => Navigator.of(context).pop()),
          ],
          if (tx != null &&
              tx['purpose'] != 'LIMIT_UP' &&
              tx['purpose'] != 'CARD_LIMIT_UP') ...[
            Container(
              padding: const EdgeInsets.symmetric(vertical: 16),
              margin: const EdgeInsets.only(bottom: 12),
              decoration: BoxDecoration(
                  color: C.pale, borderRadius: BorderRadius.circular(14)),
              child: Column(children: [
                Text(tr(context, 'fc.amount'),
                    style: const TextStyle(color: C.muted, fontSize: 13)),
                Text('${money.format(tx['amount'] as num)} ₫',
                    style: const TextStyle(
                        color: C.primary,
                        fontSize: 28,
                        fontWeight: FontWeight.w800)),
              ]),
            ),
            InfoTable([
              (tr(context, 'fc.to'), tx['to_name'].toString()),
              (tr(context, 'fc.bank'), tx['bank_name'].toString()),
              (tr(context, 'fc.acc'), tx['to_account_no'].toString()),
              (tr(context, 'fc.ref'), tx['ref'].toString()),
              (tr(context, 'fc.owner'), tx['customer'].toString()),
            ]),
            Note(tr(context, 'fc.warn'), kind: 'info'),
            const SizedBox(height: 6),
            Btn(tr(context, 'ekyc.face'),
                busy: _busy, icon: Icons.face_retouching_natural, onTap: _scan),
            const SizedBox(height: 10),
            Btn(tr(context, 'fc.notMe'),
                outline: true, onTap: () => Navigator.of(context).pop()),
          ],
        ]);
  }
}
