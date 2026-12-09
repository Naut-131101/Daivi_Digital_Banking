// U-02 Tra cứu hồ sơ mở tài khoản. Hồ sơ cần bổ sung: xác thực lại OTP rồi làm lại bước xác thực danh tính.
import 'package:flutter/material.dart';

import '../../core/network/api.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../auth/login_screen.dart';
import 'open_account_screen.dart';
import '../auth/otp_screen.dart';

// Màn LookupScreen: tra cứu hồ sơ mở tài khoản
class LookupScreen extends StatefulWidget {
  const LookupScreen({super.key});
  @override
  State<LookupScreen> createState() => _LookupScreenState();
}

// State của LookupScreen: giữ ô nhập và kết quả tra cứu
class _LookupScreenState extends State<LookupScreen> {
  final _q = TextEditingController(), _phone = TextEditingController();
  Map<String, dynamic>? _r;
  String _err = '';
  bool _busy = false;

  // Hàm _run: chạy một việc gọi API, hiện vòng quay và báo lỗi nếu có
  Future<void> _run(Future<void> Function() f) async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await f();
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  // Hàm _lookup: gửi mã hồ sơ để tra cứu
  Future<void> _lookup() async {
    if (_q.text.isEmpty || _phone.text.isEmpty)
      return setState(() => _err = trr(context, 'f.required'));
    await _run(() async {
      final r = await Api.call('/onboarding/lookup', body: {
        'query': _q.text.trim(),
        'phone': _phone.text.trim(),
        'channel': 'APP'
      });
      setState(() => _r = r);
    });
  }

  // Hàm _resume: hồ sơ cần bổ sung thì xác thực lại OTP rồi làm tiếp
  Future<void> _resume() => _run(() async {
        final r = await Api.call('/onboarding/resume', body: {
          'query': _r!['code'],
          'phone': _phone.text.trim(),
          'channel': 'APP'
        });
        final id = r['application_id'] as String,
            tok = r['app_token'] as String;
        final ref = {'application_id': id, 'app_token': tok};
        if (!mounted) return;
        final ok = await Navigator.of(context).push<bool>(MaterialPageRoute(
          builder: (ctx) => OtpScreen(
            phone: r['phone'] as String,
            devOtp: r['dev_otp'] as String?,
            onResend: () => Api.call('/onboarding/resend-otp', body: ref),
            onSubmit: (code) async {
              await Api.call('/onboarding/verify-otp',
                  body: {...ref, 'otp': code});
              if (ctx.mounted) Navigator.of(ctx).pop(true);
            },
          ),
        ));
        if (ok == true && mounted) {
          await Navigator.of(context).pushReplacement(MaterialPageRoute(
              builder: (_) => OpenAccountScreen(appId: id, appToken: tok)));
        }
      });

  @override
  Widget build(BuildContext context) {
    final r = _r;
    if (r == null) {
      return StepPage(
          title: tr(context, 'lookup.title'),
          onBack: () => Navigator.of(context).pop(),
          children: [
            Field(tr(context, 'lookup.query'), _q,
                icon: Icons.badge_outlined, hint: 'HS-2611-12345'),
            Field(tr(context, 'f.phone'), _phone,
                icon: Icons.phone_android, keyboard: TextInputType.phone),
            Note(_err),
            Btn(tr(context, 'lookup.btn'), busy: _busy, onTap: _lookup),
          ]);
    }
    final st = r['status'] as String;
    final kind = st == 'APPROVED'
        ? 'ok'
        : st == 'REJECTED'
            ? 'error'
            : 'warn';
    return StepPage(
        title: tr(context, 'lookup.title'),
        onBack: () => setState(() => _r = null),
        children: [
          Note(tr(context, 'st.$st'), kind: kind),
          InfoTable([
            (tr(context, 'open.code'), '${r['code']}'),
            (tr(context, 'ekyc.name'), '${r['full_name']}'),
            if (r['username'] != null)
              (tr(context, 'open.user'), '${r['username']}'),
          ]),
          if (st == 'NEEDS_INFO') ...[
            Note('${tr(context, 'lookup.reason')}: ${r['note'] ?? ''}',
                kind: 'warn'),
            Btn(tr(context, 'lookup.resume'), busy: _busy, onTap: _resume),
          ],
          if (st == 'REJECTED' && r['note'] != null)
            Note('${tr(context, 'lookup.reason')}: ${r['note']}'),
          if (st == 'APPROVED') ...[
            DevCode(tr(context, 'f.devPw'), r['dev_temp_password'] as String?),
            Btn(tr(context, 'lookup.firstLogin'),
                onTap: () => Navigator.of(context).pushReplacement(
                    MaterialPageRoute(builder: (_) => const LoginScreen()))),
          ],
          Note(_err),
          const SizedBox(height: 8),
          const Text('Hotline 1900 xxxx',
              textAlign: TextAlign.center, style: TextStyle(color: C.muted)),
        ]);
  }
}
