// U-18 QR của tôi trên app (giống hộp "QR của tôi" trên web): mã VietQR nhận tiền vào tài khoản mặc định,
// có thể điền sẵn số tiền và nội dung. Người chuyển quét bằng app ngân hàng bất kỳ.
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:qr_flutter/qr_flutter.dart';

import '../../core/session/auth.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../../core/widgets/kit.dart';

class MyQrScreen extends StatefulWidget {
  const MyQrScreen({super.key});
  @override
  State<MyQrScreen> createState() => _MyQrScreenState();
}

class _MyQrScreenState extends State<MyQrScreen> {
  Map<String, dynamic>? _qr;
  final _amt = TextEditingController();
  final _note = TextEditingController();
  String _err = '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  // Hàm _load: lấy mã QR (kèm số tiền, nội dung nếu có)
  Future<void> _load() async {
    final a = digits(_amt.text);
    final q = <String>['account_no='];
    if (a > 0) q.add('amount=$a');
    if (_note.text.trim().isNotEmpty)
      q.add('note=${Uri.encodeQueryComponent(_note.text.trim())}');
    try {
      final r =
          await context.read<Auth>().call('/customer/my-qr?${q.join('&')}');
      if (mounted)
        setState(() {
          _qr = r;
          _err = '';
        });
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final q = _qr;
    return StepPage(
        title: tr(context, 'home.myQr'),
        onBack: () => Navigator.of(context).pop(),
        children: [
          Note(_err),
          Container(
            padding: const EdgeInsets.all(20),
            decoration: BoxDecoration(
                color: Colors.white,
                borderRadius: BorderRadius.circular(20),
                border: Border.all(color: C.line)),
            child: Column(children: [
              Image.asset('assets/images/logo-mark.png', height: 30),
              const SizedBox(height: 14),
              if (q == null)
                const Loading()
              else ...[
                QrImageView(
                  data: q['payload'] as String,
                  size: 230,
                  backgroundColor: Colors.white,
                  errorCorrectionLevel: QrErrorCorrectLevel
                      .H, // có logo ở giữa nên dùng mức sửa lỗi cao
                  embeddedImage: const AssetImage('assets/images/logo-d.png'),
                  embeddedImageStyle:
                      const QrEmbeddedImageStyle(size: Size(40, 40)),
                ),
                const SizedBox(height: 10),
                Text(q['holder_name'] as String,
                    style: const TextStyle(
                        fontWeight: FontWeight.w800, fontSize: 17)),
                Text('${q['bank_name']} · ${q['account_no']}',
                    style: const TextStyle(color: C.muted)),
                if ((q['amount'] as num? ?? 0) > 0)
                  Padding(
                      padding: const EdgeInsets.only(top: 6),
                      child: Text(money(q['amount'] as num),
                          style: const TextStyle(
                              color: C.primary,
                              fontSize: 20,
                              fontWeight: FontWeight.w800))),
              ],
            ]),
          ),
          const SizedBox(height: 16),
          Text(tr(context, 'tf.amount'),
              style:
                  const TextStyle(fontSize: 13, fontWeight: FontWeight.w600)),
          const SizedBox(height: 6),
          TextField(
              controller: _amt,
              keyboardType: TextInputType.number,
              inputFormatters: [MoneyFormatter()],
              decoration: InputDecoration(
                  suffixText: '₫', hintText: tr(context, 'qr.amountPh'))),
          const SizedBox(height: 12),
          Field(tr(context, 'tf.note'), _note, maxLength: 50),
          Btn(tr(context, 'qr.update'), onTap: _load),
        ]);
  }
}
