// Tạo mã PIN 6 số ở lần đầu đăng nhập trên app (chốt 10/12): kích hoạt không tạo PIN nữa,
// nên khách chưa có PIN thì app bắt tạo ở đây trước khi vào trang chủ. Đổi PIN về sau thì vào Cài đặt.
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../core/session/auth.dart';
import '../../core/l10n/l10n.dart';
import '../../core/widgets/common.dart';
import '../home/home_screen.dart';

// Màn PinSetupScreen: tạo PIN lần đầu
class PinSetupScreen extends StatefulWidget {
  final String
      password; // mật khẩu khách vừa đăng nhập, dùng để xác nhận tạo PIN
  const PinSetupScreen({super.key, required this.password});
  @override
  State<PinSetupScreen> createState() => _PinSetupScreenState();
}

// State của PinSetupScreen: giữ 2 ô PIN và trạng thái đang gửi
class _PinSetupScreenState extends State<PinSetupScreen> {
  final _pw = TextEditingController();
  final _pin = TextEditingController();
  final _pin2 = TextEditingController();
  String _err = '';
  bool _busy = false;

  // Hàm _submit: gửi PIN mới lên backend, xong thì vào trang chủ
  Future<void> _submit() async {
    final pw = widget.password.isNotEmpty ? widget.password : _pw.text;
    if (pw.isEmpty || _pin.text.length < 6 || _pin2.text.length < 6)
      return setState(() => _err = trr(context, 'f.required'));
    setState(() {
      _busy = true;
      _err = '';
    });
    final auth = context.read<Auth>();
    try {
      await auth.call('/customer/settings/pin', method: 'POST', body: {
        'current_password': pw,
        'new_pin': _pin.text,
        'confirm_pin': _pin2.text,
      });
      auth.customer?['has_pin'] = true;
      if (!mounted) return;
      Navigator.of(context).pushAndRemoveUntil(
          MaterialPageRoute(builder: (_) => const HomeScreen()), (_) => false);
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return StepPage(
      title: tr(context, 'pin.setTitle'),
      sub: tr(context, 'pin.setSub'),
      children: [
        if (widget.password.isEmpty)
          PasswordField(tr(context, 'f.password'), _pw),
        PasswordField(tr(context, 'act.pin'), _pin,
            keyboard: TextInputType.number, maxLength: 6),
        PasswordField(tr(context, 'act.pin2'), _pin2,
            keyboard: TextInputType.number, maxLength: 6),
        Note(_err),
        Btn(tr(context, 'f.confirm'), busy: _busy, onTap: _submit),
      ],
    );
  }
}
