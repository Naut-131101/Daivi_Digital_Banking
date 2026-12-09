// U-03 Kích hoạt lần đầu trên app: đổi mật khẩu tạm (và tên đăng nhập), bổ sung thông tin, tạo PIN 6 số.
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../core/session/auth.dart';
import '../../core/l10n/l10n.dart';
import '../../core/widgets/common.dart';
import 'login_screen.dart';

// Màn ActivateScreen: kích hoạt tài khoản lần đầu
class ActivateScreen extends StatefulWidget {
  final String tempPassword; // mật khẩu tạm khách vừa dùng để đăng nhập
  const ActivateScreen({super.key, required this.tempPassword});
  @override
  State<ActivateScreen> createState() => _ActivateScreenState();
}

// State của ActivateScreen: giữ các ô nhập và trạng thái đang gửi
class _ActivateScreenState extends State<ActivateScreen> {
  final _user = TextEditingController();
  final _pw = TextEditingController();
  final _pw2 = TextEditingController();
  final _email = TextEditingController();
  final _addr = TextEditingController();
  final _pin = TextEditingController();
  final _pin2 = TextEditingController();
  String _err = '';
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    final c = context.read<Auth>().customer ?? {};
    _user.text = c['username'] as String? ?? '';
    _email.text = c['email'] as String? ?? '';
  }

  // Hàm _submit: kiểm tra các ô rồi gửi thông tin kích hoạt lên backend
  Future<void> _submit() async {
    if ([_pw, _pw2, _pin, _pin2].any((c) => c.text.isEmpty))
      return setState(() => _err = trr(context, 'f.required'));
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await context.read<Auth>().activate({
        'current_password': widget.tempPassword,
        'new_username': _user.text.trim().toLowerCase(),
        'new_password': _pw.text,
        'confirm_password': _pw2.text,
        'email': _email.text.trim(),
        'current_address': _addr.text.trim(),
        'pin': _pin.text,
        'confirm_pin': _pin2.text,
      });
      (await SharedPreferences.getInstance())
          .setString('username', _user.text.trim().toLowerCase());
      if (!mounted) return;
      Navigator.of(context).pushAndRemoveUntil(
          MaterialPageRoute(builder: (_) => const LoginScreen()), (_) => false);
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return StepPage(
      title: tr(context, 'act.title'),
      sub: tr(context, 'act.sub'),
      children: [
        Field(tr(context, 'act.newUser'), _user, icon: Icons.person_outline),
        PasswordField(tr(context, 'act.newPw'), _pw),
        PasswordField(tr(context, 'act.newPw2'), _pw2),
        Note(tr(context, 'act.pwRule'), kind: 'info'),
        Field(tr(context, 'f.email'), _email,
            icon: Icons.mail_outline, keyboard: TextInputType.emailAddress),
        Field(tr(context, 'act.addr'), _addr, icon: Icons.place_outlined),
        PasswordField(tr(context, 'act.pin'), _pin,
            keyboard: TextInputType.number, maxLength: 6),
        PasswordField(tr(context, 'act.pin2'), _pin2,
            keyboard: TextInputType.number, maxLength: 6),
        Note(tr(context, 'act.pinRule'), kind: 'info'),
        Note(_err),
        Btn(tr(context, 'f.confirm'), busy: _busy, onTap: _submit),
      ],
    );
  }
}
