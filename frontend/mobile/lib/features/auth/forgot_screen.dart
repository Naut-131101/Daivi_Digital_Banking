// U-08 Quên mật khẩu trên app: tên đăng nhập / SĐT + số CCCD + mã xác thực → OTP → mật khẩu mới.
// Đặt lại xong: máy chủ đăng xuất mọi nơi và tắt đăng nhập sinh trắc học, app xóa khóa sinh trắc học trên máy.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../../core/network/api.dart';
import '../../core/device/biometric.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import 'otp_screen.dart';

// Màn ForgotScreen: quên mật khẩu
class ForgotScreen extends StatefulWidget {
  const ForgotScreen({super.key});
  @override
  State<ForgotScreen> createState() => _ForgotScreenState();
}

// State của ForgotScreen: giữ các ô nhập, mã xác thực và bước hiện tại
class _ForgotScreenState extends State<ForgotScreen> {
  final _login = TextEditingController();
  final _id = TextEditingController();
  final _cap = TextEditingController();
  final _pw = TextEditingController();
  final _pw2 = TextEditingController();
  Map<String, dynamic>? _captcha;
  String? _token;
  bool _verified = false;
  String _err = '';
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _reload();
  }

  // Hàm _reload: lấy ảnh mã xác thực mới
  Future<void> _reload() async {
    try {
      final c = await Api.call('/public/captcha', method: 'GET');
      if (mounted)
        setState(() {
          _captcha = c;
          _cap.text = Api.devTools ? (c['dev_answer'] ?? '').toString() : '';
        });
    } catch (_) {}
  }

  // Hàm _start: gửi thông tin để nhận OTP
  Future<void> _start() async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final r = await Api.call('/customer/auth/forgot/start', body: {
        'login': _login.text.trim(),
        'id_number': _id.text.trim(),
        'captcha_id': _captcha?['captcha_id'],
        'captcha': _cap.text.trim(),
        'channel': 'APP',
      });
      _token = r['reset_token'] as String;
      if (!mounted) return;
      await Navigator.of(context).push(MaterialPageRoute(
          builder: (_) => OtpScreen(
                phone: r['phone']?.toString() ?? '',
                devOtp: r['dev_otp'] as String?,
                expiresIn: (r['expires_in'] as num?)?.toInt() ?? 300,
                onResend: () => Api.call('/customer/auth/forgot/resend-otp',
                    body: {'reset_token': _token}),
                onSubmit: (code) async {
                  await Api.call('/customer/auth/forgot/verify',
                      body: {'reset_token': _token, 'otp': code});
                  if (mounted) {
                    setState(() => _verified = true);
                    Navigator.of(context).pop();
                  }
                },
              )));
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
      _reload();
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  // Hàm _save: gửi OTP và mật khẩu mới
  Future<void> _save() async {
    if (_pw.text != _pw2.text)
      return setState(() => _err = trr(context, 'fp.mismatch'));
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await Api.call('/customer/auth/forgot/reset', body: {
        'reset_token': _token,
        'new_password': _pw.text,
        'confirm_password': _pw2.text
      });
      await Biometric.forget();
      if (!mounted) return;
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(trr(context, 'fp.done'))));
      Navigator.of(context).pop();
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_verified) {
      return StepPage(
          title: tr(context, 'fp.t3'),
          sub: tr(context, 'fp.rule'),
          onBack: () => Navigator.of(context).pop(),
          children: [
            PasswordField(tr(context, 'fp.newPw'), _pw),
            PasswordField(tr(context, 'fp.confirmPw'), _pw2),
            Note(tr(context, 'fp.note'), kind: 'info'),
            Note(_err),
            Btn(tr(context, 'fp.save'), busy: _busy, onTap: _save),
          ]);
    }
    final img = _captcha?['image']?.toString() ?? '';
    return StepPage(
        title: tr(context, 'fp.t1'),
        sub: tr(context, 'fp.s1'),
        onBack: () => Navigator.of(context).pop(),
        children: [
          Field(tr(context, 'fp.login'), _login, icon: Icons.person_outline),
          Field(tr(context, 'fp.id'), _id,
              icon: Icons.badge_outlined,
              keyboard: TextInputType.number,
              maxLength: 12),
          Row(children: [
            Expanded(
                child: Field(tr(context, 'fp.captcha'), _cap,
                    icon: Icons.verified_user_outlined)),
            const SizedBox(width: 10),
            if (img.contains(','))
              GestureDetector(
                  onTap: _reload,
                  child: ClipRRect(
                      borderRadius: BorderRadius.circular(10),
                      child: Container(
                          color: Colors.white,
                          child: SvgPicture.memory(
                              base64Decode(img.split(',').last),
                              height: 48,
                              width: 130)))),
          ]),
          Note(_err),
          Btn(tr(context, 'f.next'), busy: _busy, onTap: _start),
          const SizedBox(height: 10),
          Text(tr(context, 'fp.hint'),
              textAlign: TextAlign.center,
              style: const TextStyle(color: C.muted, fontSize: 12.5)),
        ]);
  }
}
