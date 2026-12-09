// Màn nhập OTP 6 số dùng chung (mở tài khoản, đăng nhập).
import 'package:flutter/material.dart';

import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';

// Màn OtpScreen: nhập OTP 6 số
class OtpScreen extends StatefulWidget {
  final String phone;
  final String? devOtp;
  final int expiresIn;
  final Future<void> Function(String code) onSubmit;
  final Future<Map<String, dynamic>> Function()? onResend;
  const OtpScreen(
      {super.key,
      required this.phone,
      this.devOtp,
      this.expiresIn = 300,
      required this.onSubmit,
      this.onResend});
  @override
  State<OtpScreen> createState() => _OtpScreenState();
}

// State của OtpScreen: giữ ô nhập, thời gian đếm ngược và lỗi
class _OtpScreenState extends State<OtpScreen> {
  final _code = TextEditingController();
  String _err = '';
  bool _busy = false;
  int _sent = 0;
  String? _dev;
  int _exp = 300;

  @override
  void initState() {
    super.initState();
    _dev = widget.devOtp;
    _exp = widget.expiresIn;
  }

  // Hàm _submit: gửi mã OTP
  Future<void> _submit() async {
    if (_code.text.length < 6 || _busy) return;
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await widget.onSubmit(_code.text);
    } catch (e) {
      if (mounted)
        setState(() {
          _err = errText(context, e);
          _code.clear();
        });
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  // Hàm _resend: gửi lại mã OTP
  Future<void> _resend() async {
    try {
      final r = await widget.onResend!();
      setState(() {
        _dev = r['dev_otp'] as String?;
        _exp = (r['expires_in'] as num?)?.toInt() ?? 300;
        _sent++;
        _err = '';
      });
    } catch (e) {
      setState(() => _err = errText(context, e));
    }
  }

  @override
  Widget build(BuildContext context) {
    return StepPage(
      title: tr(context, 'otp.title'),
      sub: '${tr(context, 'otp.sent')} ${widget.phone}.',
      onBack: () => Navigator.of(context).pop(),
      children: [
        TextField(
          controller: _code,
          autofocus: true,
          keyboardType: TextInputType.number,
          maxLength: 6,
          textAlign: TextAlign.center,
          style: const TextStyle(
              fontSize: 30, fontWeight: FontWeight.w700, letterSpacing: 14),
          decoration:
              const InputDecoration(counterText: '', hintText: '••••••'),
          onChanged: (v) {
            if (v.length == 6) _submit();
          },
        ),
        const SizedBox(height: 10),
        Countdown(
          key: ValueKey('exp$_sent'),
          seconds: _exp,
          builder: (left) => Text('${tr(context, 'otp.expires')} ${mmss(left)}',
              textAlign: TextAlign.center,
              style: const TextStyle(color: C.muted, fontSize: 13)),
        ),
        if (widget.onResend != null)
          Countdown(
            key: ValueKey('rs$_sent'),
            seconds: 60,
            builder: (left) => TextButton(
              onPressed: left > 0 ? null : _resend,
              child: Text(left > 0
                  ? '${tr(context, 'otp.resendIn')} ${left}s'
                  : tr(context, 'otp.resend')),
            ),
          ),
        DevCode(tr(context, 'f.devOtp'), _dev),
        Note(_err),
        Btn(tr(context, 'f.confirm'), busy: _busy, onTap: _submit),
      ],
    );
  }
}
