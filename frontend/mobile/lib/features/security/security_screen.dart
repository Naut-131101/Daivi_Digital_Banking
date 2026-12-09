// U-11 Bật / tắt đăng nhập bằng vân tay / khuôn mặt trên điện thoại này.
// Bật: mật khẩu → OTP qua SMS → quét vân tay / khuôn mặt → app tạo khóa và gửi khóa công khai lên máy chủ.
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import 'package:provider/provider.dart';

import '../../core/session/auth.dart';
import '../../core/device/biometric.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../auth/otp_screen.dart';

// Màn SecurityScreen: bật / tắt đăng nhập sinh trắc học
class SecurityScreen extends StatefulWidget {
  const SecurityScreen({super.key});
  @override
  State<SecurityScreen> createState() => _SecurityScreenState();
}

// State của SecurityScreen: giữ danh sách máy đã bật và trạng thái
class _SecurityScreenState extends State<SecurityScreen> {
  Map<String, dynamic>? _st;
  bool _hw = false;
  bool _local = false;
  String _err = '';
  bool _busy = false;
  final _pw = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  // Hàm _load: tải trạng thái sinh trắc học từ máy chủ
  Future<void> _load() async {
    _hw = await Biometric.available();
    try {
      final s = await context.read<Auth>().call('/customer/settings/biometric');
      final on = s['current_enabled'] == true;
      if (!on)
        await Biometric
            .forget(); // máy chủ đã tắt (đổi mật khẩu, 30 ngày) thì xóa khóa trên máy
      _local = on && await Biometric.enabled();
      if (mounted) setState(() => _st = s);
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  // Hàm _enable: bật sinh trắc học (mật khẩu → OTP → vân tay / khuôn mặt)
  Future<void> _enable() async {
    if (_pw.text.isEmpty)
      return setState(() => _err = trr(context, 'f.required'));
    final auth = context.read<Auth>();
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final s = await auth.call('/customer/settings/biometric/start',
          method: 'POST', body: {'password': _pw.text});
      if (!mounted) return;
      await Navigator.of(context).push(MaterialPageRoute(
          builder: (_) => OtpScreen(
                phone: s['phone'] as String? ?? '',
                devOtp: s['dev_otp'] as String?,
                expiresIn: (s['expires_in'] as num?)?.toInt() ?? 300,
                onSubmit: (code) async {
                  if (!await Biometric.prompt(trr(context, 'bio.reasonOn')))
                    throw Exception('cancel');
                  final (pub, seed) = await Biometric.newKey();
                  await auth.call('/customer/settings/biometric',
                      method: 'POST', body: {'otp': code, 'public_key': pub});
                  await Biometric.save(
                      seed, (auth.customer?['username'] ?? '').toString());
                  if (mounted) Navigator.of(context).pop();
                },
              )));
      _pw.clear();
      await _load();
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  // Hàm _disable: tắt sinh trắc học trên một máy
  Future<void> _disable(int id) async {
    try {
      await context
          .read<Auth>()
          .call('/customer/settings/biometric/$id', method: 'DELETE');
      await Biometric.forget();
      await _load();
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final dt = DateFormat('HH:mm dd/MM/yyyy');
    final items = (_st?['items'] as List?) ?? [];
    final mine = items
        .cast<Map<String, dynamic>>()
        .where((b) => b['current'] == true)
        .toList();
    return StepPage(
        title: tr(context, 'bio.title'),
        sub: tr(context, 'bio.sub'),
        onBack: () => Navigator.of(context).pop(),
        children: [
          Note(_err),
          if (_st == null && _err.isEmpty)
            const Padding(
                padding: EdgeInsets.all(30),
                child: Center(child: CircularProgressIndicator())),
          if (_st != null && !_hw) Note(tr(context, 'bio.noHw'), kind: 'info'),
          if (_st != null && mine.isNotEmpty && _local) ...[
            Container(
              padding: const EdgeInsets.all(16),
              decoration: BoxDecoration(
                  color: C.okPale, borderRadius: BorderRadius.circular(14)),
              child: Row(children: [
                const Icon(Icons.fingerprint, color: C.ok, size: 34),
                const SizedBox(width: 12),
                Expanded(
                    child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                      Text(tr(context, 'bio.on'),
                          style: const TextStyle(fontWeight: FontWeight.w700)),
                      Text(
                          mine.first['last_used_at'] == null
                              ? tr(context, 'bio.never')
                              : '${tr(context, 'bio.used')} ${dt.format(DateTime.parse(mine.first['last_used_at']).toLocal())}',
                          style:
                              const TextStyle(color: C.muted, fontSize: 12.5)),
                    ])),
              ]),
            ),
            const SizedBox(height: 14),
            Btn(tr(context, 'bio.off'),
                outline: true,
                onTap: () => _disable((mine.first['id'] as num).toInt())),
          ],
          if (_st != null && (mine.isEmpty || !_local) && _hw) ...[
            Text(tr(context, 'bio.howOn'),
                style: const TextStyle(color: C.muted)),
            const SizedBox(height: 12),
            PasswordField(tr(context, 'f.password'), _pw),
            Btn(tr(context, 'bio.enable'),
                busy: _busy, icon: Icons.fingerprint, onTap: _enable),
          ],
          const SizedBox(height: 14),
          Text(tr(context, 'bio.rules'),
              style: const TextStyle(color: C.muted, fontSize: 12.5)),
        ]);
  }
}
