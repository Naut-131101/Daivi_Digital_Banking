// U-32 Khóa khẩn cấp khi chưa đăng nhập (mở từ màn chào), giống trang /emergency-lock của web:
// nhập SĐT + số CCCD + mã xác thực → OTP → khóa. Khóa xong: mọi phiên và điện thoại đã gắn bị gỡ, mở lại phải ra quầy.
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../../core/network/api.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../auth/otp_screen.dart';

// Màn EmergencyLockScreen: khóa khẩn cấp tài khoản
class EmergencyLockScreen extends StatefulWidget {
  const EmergencyLockScreen({super.key});
  @override
  State<EmergencyLockScreen> createState() => _EmergencyLockScreenState();
}

// State của EmergencyLockScreen: giữ các ô nhập, mã xác thực và kết quả
class _EmergencyLockScreenState extends State<EmergencyLockScreen> {
  final _phone = TextEditingController();
  final _id = TextEditingController();
  final _cap = TextEditingController();
  Map<String, dynamic>? _captcha;
  String _done = ''; // lời báo của máy chủ sau khi khóa xong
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

  // Hàm _start: gửi SĐT + CCCD để nhận OTP, rồi mở màn nhập OTP
  Future<void> _start() async {
    if (_phone.text.trim().isEmpty ||
        _id.text.trim().isEmpty ||
        _cap.text.trim().isEmpty) {
      return setState(() => _err = trr(context, 'f.required'));
    }
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final r = await Api.call('/customer/auth/emergency-lock/start', body: {
        'phone': _phone.text.trim(),
        'id_number': _id.text.trim(),
        'captcha_id': _captcha?['captcha_id'],
        'captcha': _cap.text.trim(),
      });
      final token = r['lock_token'] as String;
      if (!mounted) return;
      await Navigator.of(context).push(MaterialPageRoute(
          builder: (ctx) => OtpScreen(
                phone: r['phone']?.toString() ?? '',
                devOtp: r['dev_otp'] as String?,
                expiresIn: (r['expires_in'] as num?)?.toInt() ?? 300,
                onResend: () => Api.call(
                    '/customer/auth/emergency-lock/resend-otp',
                    body: {'lock_token': token}),
                onSubmit: (code) async {
                  final d = await Api.call(
                      '/customer/auth/emergency-lock/confirm',
                      body: {'lock_token': token, 'otp': code});
                  if (mounted)
                    setState(() => _done =
                        d['message']?.toString() ?? trr(context, 'el.done'));
                  if (ctx.mounted) Navigator.of(ctx).pop();
                },
              )));
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    } finally {
      _reload();
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_done.isNotEmpty) {
      return StepPage(
          title: tr(context, 'el.title'),
          onBack: () => Navigator.of(context).pop(),
          children: [
            const Icon(Icons.lock, size: 56, color: C.deep),
            const SizedBox(height: 12),
            Note(_done, kind: 'info'),
            Btn(tr(context, 'el.back'),
                onTap: () => Navigator.of(context).pop()),
          ]);
    }
    final img = _captcha?['image']?.toString() ?? '';
    return StepPage(
        title: tr(context, 'el.title'),
        sub: tr(context, 'el.sub'),
        onBack: () => Navigator.of(context).pop(),
        children: [
          Field(tr(context, 'f.phone'), _phone,
              icon: Icons.phone_android, keyboard: TextInputType.phone),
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
          Note(tr(context, 'el.note'), kind: 'info'),
          Note(_err),
          Btn(tr(context, 'el.btn'), busy: _busy, onTap: _start),
        ]);
  }
}
