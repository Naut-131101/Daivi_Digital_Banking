// Các phần giao diện dùng chung thêm cho đợt làm app giống web (15/12):
// định dạng tiền / ngày, khung trắng có tiêu đề, hộp nhập PIN, logo ngân hàng, thông báo nổi, mở quét khuôn mặt.
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:intl/intl.dart';

import '../l10n/l10n.dart';
import '../network/api.dart';
import '../theme/app_theme.dart';
import 'common.dart';
import '../../features/security/face_check_screen.dart';

final _num = NumberFormat.decimalPattern('vi_VN');

// Hàm money: 1500000 → "1.500.000 ₫"
String money(num n) => '${_num.format(n)} ₫';

// Hàm numText: 1500000 → "1.500.000"
String numText(num n) => _num.format(n);

// Hàm toLocal: đọc chuỗi thời gian ISO của backend thành giờ trên máy
DateTime toLocal(String iso) => DateTime.parse(iso).toLocal();

// Hàm dmy: "2026-12-15T..." → "15/12/2026"
String dmy(String iso) => DateFormat('dd/MM/yyyy').format(toLocal(iso));

// Hàm dmyHm: "2026-12-15T20:22..." → "20:22 15/12/2026"
String dmyHm(String iso) => DateFormat('HH:mm dd/MM/yyyy').format(toLocal(iso));

// Hàm isoDate: ngày trên máy → "2026-12-15" (gửi lên API)
String isoDate(DateTime d) => DateFormat('yyyy-MM-dd').format(d);

// Hàm digits: bỏ hết ký tự không phải số ("1.500.000 ₫" → 1500000)
int digits(String s) => int.tryParse(s.replaceAll(RegExp(r'\D'), '')) ?? 0;

/// Lớp MoneyFormatter: ô nhập số tiền tự thêm dấu chấm ngăn cách khi gõ
class MoneyFormatter extends TextInputFormatter {
  @override
  TextEditingValue formatEditUpdate(
      TextEditingValue oldValue, TextEditingValue newValue) {
    final n = digits(newValue.text);
    final t = n == 0 ? '' : numText(n);
    return TextEditingValue(
        text: t, selection: TextSelection.collapsed(offset: t.length));
  }
}

// Hàm toast: thông báo nổi ở dưới màn hình (ok = xanh lá, còn lại = đỏ)
void toast(BuildContext context, String text, {bool ok = true}) {
  if (text.isEmpty) return;
  ScaffoldMessenger.of(context)
    ..hideCurrentSnackBar()
    ..showSnackBar(SnackBar(
      content: Text(text),
      behavior: SnackBarBehavior.floating,
      backgroundColor: ok ? C.ok : C.bad,
    ));
}

// Hàm confirmBox: hộp hỏi lại trước khi làm việc quan trọng (xóa, khóa...)
Future<bool> confirmBox(BuildContext context, String title, String text,
    {String? ok, bool danger = false}) async {
  final r = await showDialog<bool>(
    context: context,
    builder: (ctx) => AlertDialog(
      title: Text(title),
      content: Text(text),
      actions: [
        TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: Text(trr(ctx, 'k.cancel'))),
        FilledButton(
          style: danger
              ? FilledButton.styleFrom(
                  backgroundColor: C.bad, minimumSize: const Size(80, 44))
              : FilledButton.styleFrom(minimumSize: const Size(80, 44)),
          onPressed: () => Navigator.of(ctx).pop(true),
          child: Text(ok ?? trr(ctx, 'f.confirm')),
        ),
      ],
    ),
  );
  return r == true;
}

/// Hàm askSecret: hộp nhập PIN 6 số (hasPin = false thì hỏi mật khẩu) để xác nhận thay đổi.
/// submit trả lỗi (ném ApiException) thì hộp hiện lỗi và cho nhập lại; thành công thì đóng hộp và trả true.
Future<bool> askSecret(BuildContext context,
    {required bool hasPin,
    required Future<void> Function(String secret) submit,
    String? title}) async {
  final r = await showModalBottomSheet<bool>(
    context: context,
    isScrollControlled: true,
    backgroundColor: Colors.white,
    shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(22))),
    builder: (_) => _SecretSheet(hasPin: hasPin, submit: submit, title: title),
  );
  return r == true;
}

// Widget _SecretSheet: nội dung hộp nhập PIN / mật khẩu
class _SecretSheet extends StatefulWidget {
  final bool hasPin;
  final Future<void> Function(String) submit;
  final String? title;
  const _SecretSheet({required this.hasPin, required this.submit, this.title});
  @override
  State<_SecretSheet> createState() => _SecretSheetState();
}

// State của _SecretSheet: giữ chữ đang nhập, lỗi và trạng thái đang gửi
class _SecretSheetState extends State<_SecretSheet> {
  final _c = TextEditingController();
  String _err = '';
  bool _busy = false;

  // Hàm _go: gửi PIN / mật khẩu
  Future<void> _go() async {
    final v = _c.text;
    if (widget.hasPin ? v.length != 6 : v.isEmpty) return;
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await widget.submit(v);
      if (mounted) Navigator.of(context).pop(true);
    } catch (e) {
      if (mounted) {
        setState(() {
          _err = errText(context, e);
          _busy = false;
        });
        _c.clear();
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: EdgeInsets.fromLTRB(
          22, 18, 22, 22 + MediaQuery.of(context).viewInsets.bottom),
      child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Center(
                child: Container(
                    width: 40,
                    height: 4,
                    decoration: BoxDecoration(
                        color: C.line,
                        borderRadius: BorderRadius.circular(4)))),
            const SizedBox(height: 16),
            Text(
                widget.title ??
                    tr(context, widget.hasPin ? 'k.pinTitle' : 'k.pwTitle'),
                style:
                    const TextStyle(fontSize: 19, fontWeight: FontWeight.w700)),
            const SizedBox(height: 14),
            Note(_err),
            TextField(
              controller: _c,
              autofocus: true,
              obscureText: true,
              keyboardType: widget.hasPin
                  ? TextInputType.number
                  : TextInputType.visiblePassword,
              maxLength: widget.hasPin ? 6 : 64,
              textAlign: widget.hasPin ? TextAlign.center : TextAlign.start,
              style: widget.hasPin
                  ? const TextStyle(
                      fontSize: 26,
                      letterSpacing: 14,
                      fontWeight: FontWeight.w700)
                  : null,
              inputFormatters: widget.hasPin
                  ? [FilteringTextInputFormatter.digitsOnly]
                  : null,
              decoration: InputDecoration(
                  counterText: '',
                  hintText:
                      widget.hasPin ? '••••••' : tr(context, 'f.password')),
              onChanged: (v) {
                if (widget.hasPin && v.length == 6) _go();
              },
              onSubmitted: (_) => _go(),
            ),
            const SizedBox(height: 14),
            Btn(tr(context, 'f.confirm'), busy: _busy, onTap: _go),
          ]),
    );
  }
}

/// Widget Panel: khung trắng bo góc, có tiêu đề (không bắt buộc)
class Panel extends StatelessWidget {
  final String? title;
  final Widget? trailing;
  final List<Widget> children;
  final EdgeInsets padding;
  const Panel(
      {super.key,
      this.title,
      this.trailing,
      required this.children,
      this.padding = const EdgeInsets.all(16)});
  @override
  Widget build(BuildContext context) => Container(
        margin: const EdgeInsets.only(bottom: 14),
        padding: padding,
        decoration: BoxDecoration(
            color: Colors.white,
            borderRadius: BorderRadius.circular(18),
            border: Border.all(color: C.line)),
        child:
            Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
          if (title != null)
            Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: Row(children: [
                Expanded(
                    child: Text(title!,
                        style: const TextStyle(
                            fontSize: 16, fontWeight: FontWeight.w700))),
                if (trailing != null) trailing!,
              ]),
            ),
          ...children,
        ]),
      );
}

/// Widget Empty: dòng báo danh sách trống
class Empty extends StatelessWidget {
  final String text;
  final IconData icon;
  const Empty(this.text, {super.key, this.icon = Icons.inbox_outlined});
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.symmetric(vertical: 34),
        child: Column(children: [
          Icon(icon, size: 40, color: C.line),
          const SizedBox(height: 8),
          Text(text,
              textAlign: TextAlign.center,
              style: const TextStyle(color: C.muted)),
        ]),
      );
}

/// Widget Loading: vòng quay giữa khung
class Loading extends StatelessWidget {
  const Loading({super.key});
  @override
  Widget build(BuildContext context) => const Padding(
      padding: EdgeInsets.all(36),
      child: Center(child: CircularProgressIndicator()));
}

/// Widget BankLogo: logo ngân hàng (ảnh VietQR); DAIVI dùng logo chữ D trong app; lỗi ảnh thì hiện chữ viết tắt
class BankLogo extends StatelessWidget {
  final String code;
  final String? logo;
  final double size;
  const BankLogo(this.code, this.logo, {super.key, this.size = 40});
  @override
  Widget build(BuildContext context) {
    final box = BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(size * .28),
        border: Border.all(color: C.line));
    Widget text() => Container(
          width: size,
          height: size,
          alignment: Alignment.center,
          decoration: BoxDecoration(
              color: C.primary,
              borderRadius: BorderRadius.circular(size * .28)),
          child: Text(code.length > 3 ? code.substring(0, 3) : code,
              style: TextStyle(
                  color: Colors.white,
                  fontWeight: FontWeight.w800,
                  fontSize: size * .3)),
        );
    Widget wrap(Widget img) => Container(
        width: size,
        height: size,
        padding: EdgeInsets.all(size * .1),
        decoration: box,
        child: img);
    if (code == 'DAIVI')
      return wrap(Image.asset('assets/images/logo-d.png', fit: BoxFit.contain));
    final l = logo;
    if (l == null || l.isEmpty) return text();
    final url = l.startsWith('/') ? '${Api.web}$l' : l;
    return wrap(Image.network(url,
        fit: BoxFit.contain, errorBuilder: (_, __, ___) => text()));
  }
}

/// Widget Seg: nút chọn một trong vài mục (giống tab nhỏ trên web)
class Seg extends StatelessWidget {
  final List<(String, String)> items; // (giá trị, chữ)
  final String value;
  final ValueChanged<String> onChanged;
  const Seg(
      {super.key,
      required this.items,
      required this.value,
      required this.onChanged});
  @override
  Widget build(BuildContext context) => SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        child: Row(children: [
          for (final it in items)
            Padding(
              padding: const EdgeInsets.only(right: 8),
              child: ChoiceChip(
                label: Text(it.$2),
                selected: value == it.$1,
                onSelected: (_) => onChanged(it.$1),
                selectedColor: C.primary,
                labelStyle: TextStyle(
                    color: value == it.$1 ? Colors.white : C.text,
                    fontWeight: FontWeight.w600),
                showCheckmark: false,
              ),
            ),
        ]),
      );
}

/// Hàm runFace: mở màn quét khuôn mặt cho mã QR "daivi://face?t=..." do backend tạo (chuyển tiền, tăng hạn mức).
/// Trả về true khi khuôn mặt đã khớp.
Future<bool> runFace(BuildContext context, String qr) async {
  final token = Uri.tryParse(qr)?.queryParameters['t'];
  if (token == null || token.isEmpty) return false;
  final r = await Navigator.of(context).push<bool>(MaterialPageRoute(
      builder: (_) => FaceCheckScreen(token: token, inApp: true)));
  return r == true;
}
