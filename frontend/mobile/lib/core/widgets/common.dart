// Các thành phần giao diện dùng chung của app.
import 'dart:async';

import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../network/api.dart';
import '../l10n/l10n.dart';
import '../theme/app_theme.dart';

/// Hàm errText: câu báo lỗi, tiếng Việt dùng câu của backend, tiếng Anh dùng câu chung (trừ lỗi mạng)
String errText(BuildContext context, Object e) {
  final l = context.read<L10n>();
  if (e is ApiException) {
    if (e.code == 'NETWORK_ERROR') return l.t('err.network');
    // lỗi ô nhập: hiện câu của ô đầu tiên cho rõ (ví dụ "Tiêu đề từ 5 đến 120 ký tự")
    if (l.lang == 'vi' &&
        e.details.isNotEmpty &&
        e.details.values.first is String)
      return e.details.values.first as String;
    if (l.lang == 'vi' && e.message.isNotEmpty) return e.message;
    return e.message.isNotEmpty && l.lang == 'vi'
        ? e.message
        : '${l.t('err.generic')} (${e.code})';
  }
  return l.t('err.generic');
}

/// Widget Btn: nút chính, tự hiện vòng quay khi đang xử lý
class Btn extends StatelessWidget {
  final String label;
  final VoidCallback? onTap;
  final bool busy;
  final bool outline;
  final IconData? icon;
  const Btn(this.label,
      {super.key,
      this.onTap,
      this.busy = false,
      this.outline = false,
      this.icon});

  @override
  Widget build(BuildContext context) {
    final child = busy
        ? const SizedBox(
            width: 22,
            height: 22,
            child: CircularProgressIndicator(
                strokeWidth: 2.4, color: Colors.white))
        : Row(
            mainAxisAlignment: MainAxisAlignment.center,
            mainAxisSize: MainAxisSize.min,
            children: [
                if (icon != null) ...[
                  Icon(icon, size: 20),
                  const SizedBox(width: 8)
                ],
                Flexible(child: Text(label, textAlign: TextAlign.center)),
              ]);
    return outline
        ? OutlinedButton(onPressed: busy ? null : onTap, child: child)
        : FilledButton(onPressed: busy ? null : onTap, child: child);
  }
}

/// Widget Field: ô nhập có nhãn phía trên
class Field extends StatelessWidget {
  final String label;
  final TextEditingController controller;
  final IconData? icon;
  final bool obscure;
  final TextInputType? keyboard;
  final String? hint;
  final int? maxLength;
  final bool readOnly;
  final VoidCallback? onTap;
  final Widget? suffix;
  const Field(this.label, this.controller,
      {super.key,
      this.icon,
      this.obscure = false,
      this.keyboard,
      this.hint,
      this.maxLength,
      this.readOnly = false,
      this.onTap,
      this.suffix});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 14),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Text(label,
            style: const TextStyle(
                fontSize: 13, fontWeight: FontWeight.w600, color: C.text)),
        const SizedBox(height: 6),
        TextField(
          controller: controller,
          obscureText: obscure,
          keyboardType: keyboard,
          maxLength: maxLength,
          readOnly: readOnly,
          onTap: onTap,
          decoration: InputDecoration(
            prefixIcon:
                icon == null ? null : Icon(icon, color: C.muted, size: 20),
            hintText: hint,
            counterText: '',
            suffixIcon: suffix,
          ),
        ),
      ]),
    );
  }
}

/// Widget PasswordField: ô mật khẩu có nút hiện / ẩn
class PasswordField extends StatefulWidget {
  final String label;
  final TextEditingController controller;
  final TextInputType? keyboard;
  final int? maxLength;
  const PasswordField(this.label, this.controller,
      {super.key, this.keyboard, this.maxLength});
  @override
  State<PasswordField> createState() => _PasswordFieldState();
}

// State của PasswordField: nhớ đang hiện hay ẩn mật khẩu
class _PasswordFieldState extends State<PasswordField> {
  bool _show = false;
  @override
  Widget build(BuildContext context) => Field(widget.label, widget.controller,
      icon: Icons.lock_outline,
      obscure: !_show,
      keyboard: widget.keyboard,
      maxLength: widget.maxLength,
      suffix: IconButton(
          icon: Icon(
              _show ? Icons.visibility_off_outlined : Icons.visibility_outlined,
              color: C.muted),
          onPressed: () => setState(() => _show = !_show)));
}

/// Widget Note: hộp thông báo, kind = error | info | ok | warn
class Note extends StatelessWidget {
  final String text;
  final String kind;
  const Note(this.text, {super.key, this.kind = 'error'});
  @override
  Widget build(BuildContext context) {
    if (text.isEmpty) return const SizedBox.shrink();
    final (bg, fg, ic) = switch (kind) {
      'info' => (C.pale, C.primary, Icons.info_outline),
      'ok' => (C.okPale, C.ok, Icons.check_circle_outline),
      'warn' => (C.warnPale, C.warn, Icons.warning_amber_rounded),
      _ => (C.badPale, C.bad, Icons.error_outline),
    };
    return Container(
      margin: const EdgeInsets.only(bottom: 12),
      padding: const EdgeInsets.all(12),
      decoration:
          BoxDecoration(color: bg, borderRadius: BorderRadius.circular(12)),
      child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Icon(ic, color: fg, size: 18),
        const SizedBox(width: 8),
        Expanded(
            child: Text(text,
                style: TextStyle(color: fg, fontSize: 13, height: 1.4))),
      ]),
    );
  }
}

/// Widget DevCode: dòng hiện mã thử khi chạy dev
class DevCode extends StatelessWidget {
  final String label;
  final String? code;
  const DevCode(this.label, this.code, {super.key});
  @override
  Widget build(BuildContext context) {
    if (code == null || code!.isEmpty) return const SizedBox.shrink();
    return Container(
      margin: const EdgeInsets.only(bottom: 12),
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(
          color: C.pale,
          borderRadius: BorderRadius.circular(10),
          border: Border.all(color: C.line)),
      child: Text.rich(TextSpan(
          style: const TextStyle(fontSize: 12, color: C.muted),
          children: [
            TextSpan(text: '$label '),
            TextSpan(
                text: code,
                style: const TextStyle(
                    color: C.primary,
                    fontWeight: FontWeight.w700,
                    letterSpacing: 1.5)),
          ])),
    );
  }
}

/// Widget StepPage: khung trang trắng có tiêu đề, dùng cho các bước
class StepPage extends StatelessWidget {
  final String title;
  final String? sub;
  final List<Widget> children;
  final VoidCallback? onBack;
  const StepPage(
      {super.key,
      required this.title,
      this.sub,
      required this.children,
      this.onBack});
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
          leading: onBack == null ? null : BackButton(onPressed: onBack)),
      body: SafeArea(
        child: ListView(
            padding: const EdgeInsets.fromLTRB(20, 4, 20, 28),
            children: [
              Text(title,
                  style: const TextStyle(
                      fontSize: 24,
                      fontWeight: FontWeight.w700,
                      color: C.text)),
              if (sub != null)
                Padding(
                    padding: const EdgeInsets.only(top: 6, bottom: 4),
                    child: Text(sub!,
                        style: const TextStyle(color: C.muted, height: 1.45))),
              const SizedBox(height: 18),
              ...children,
            ]),
      ),
    );
  }
}

/// Widget Countdown: đếm ngược, builder nhận số giây còn lại
class Countdown extends StatefulWidget {
  final int seconds;
  final Widget Function(int left) builder;
  const Countdown({super.key, required this.seconds, required this.builder});
  @override
  State<Countdown> createState() => _CountdownState();
}

// State của Countdown: giữ thời điểm kết thúc và bộ đếm giờ
class _CountdownState extends State<Countdown> {
  late DateTime _end;
  Timer? _t;
  @override
  void initState() {
    super.initState();
    _start();
  }

  @override
  void didUpdateWidget(Countdown old) {
    super.didUpdateWidget(old);
    if (old.key != widget.key) _start();
  }

  // Hàm _start: tính thời điểm kết thúc rồi cứ nửa giây vẽ lại một lần
  void _start() {
    _end = DateTime.now().add(Duration(seconds: widget.seconds));
    _t?.cancel();
    _t = Timer.periodic(
        const Duration(milliseconds: 500), (_) => setState(() {}));
  }

  @override
  void dispose() {
    _t?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => widget.builder(
      _end.difference(DateTime.now()).inSeconds.clamp(0, widget.seconds));
}

// Hàm mmss: đổi số giây sang dạng mm:ss, ví dụ 125 → "02:05"
String mmss(int s) =>
    '${(s ~/ 60).toString().padLeft(2, '0')}:${(s % 60).toString().padLeft(2, '0')}';

/// Widget InfoTable: bảng thông tin dạng "nhãn — giá trị", có biểu tượng khóa nếu không sửa được
class InfoTable extends StatelessWidget {
  final List<(String, String)> rows;
  final bool locked;
  const InfoTable(this.rows, {super.key, this.locked = false});
  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.only(bottom: 14),
      decoration: BoxDecoration(
          color: Colors.white,
          borderRadius: BorderRadius.circular(14),
          border: Border.all(color: C.line)),
      child: Column(children: [
        for (var i = 0; i < rows.length; i++)
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 11),
            decoration: BoxDecoration(
                border: i == 0
                    ? null
                    : const Border(top: BorderSide(color: C.line))),
            child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text(rows[i].$1,
                  style: const TextStyle(color: C.muted, fontSize: 13)),
              const SizedBox(width: 12),
              Expanded(
                  child: Text(rows[i].$2,
                      textAlign: TextAlign.right,
                      style: const TextStyle(
                          fontWeight: FontWeight.w600, fontSize: 13))),
              if (locked)
                const Padding(
                    padding: EdgeInsets.only(left: 6),
                    child: Icon(Icons.lock_outline, size: 14, color: C.muted)),
            ]),
          ),
      ]),
    );
  }
}
