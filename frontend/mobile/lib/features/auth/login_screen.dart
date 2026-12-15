// U-04 Đăng nhập trên app: tên đăng nhập + mật khẩu.
// Điện thoại lạ (U-05) hoặc đăng nhập lần đầu (U-03): OTP qua SMS rồi quét khuôn mặt; xong thì máy này được gắn với tài khoản.
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../core/session/auth.dart';
import '../../core/device/biometric.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/camera_capture.dart';
import '../../core/widgets/common.dart';
import 'activate_screen.dart';
import 'pin_setup_screen.dart';
import '../shell/main_shell.dart';
import 'forgot_screen.dart';
import 'otp_screen.dart';
import '../payment/qr_pay_screen.dart';

// Màn LoginScreen: đăng nhập
class LoginScreen extends StatefulWidget {
  final bool
      popOnDone; // mở từ luồng QR thanh toán: đăng nhập xong thì quay lại màn đó
  const LoginScreen({super.key, this.popOnDone = false});
  static const qrRoute = 'login-for-qr';
  @override
  State<LoginScreen> createState() => _LoginScreenState();
}

// State của LoginScreen: giữ các ô nhập và trạng thái đang xử lý
class _LoginScreenState extends State<LoginScreen> {
  final _user = TextEditingController();
  final _pw = TextEditingController();
  String _err = '';
  bool _busy = false;
  bool _bio = false;

  @override
  void initState() {
    super.initState();
    SharedPreferences.getInstance()
        .then((p) => _user.text = p.getString('username') ?? '');
    Biometric.enabled().then((v) => mounted ? setState(() => _bio = v) : null);
    // Vừa bị đăng nhập ở điện thoại khác: đã báo bằng popup, ở đây chỉ hiện thông báo nổi
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && context.read<Auth>().outReason == 'replaced') {
        ScaffoldMessenger.of(context).showSnackBar(SnackBar(
            content: Text(trr(context, 'out.replaced')),
            behavior: SnackBarBehavior.floating));
      }
    });
  }

  /// Hàm _loginBio: U-11 đăng nhập bằng vân tay / khuôn mặt
  Future<void> _loginBio() async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await context.read<Auth>().loginBiometric(trr(context, 'bio.reason'));
      _finish();
    } catch (e) {
      if (!mounted) return;
      setState(() => _err = errText(context, e));
      _bio = await Biometric.enabled();
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  // Hàm _login: đăng nhập bằng tên đăng nhập và mật khẩu, rồi đi tiếp bước OTP / khuôn mặt nếu cần
  Future<void> _login() async {
    if (_user.text.trim().isEmpty || _pw.text.isEmpty)
      return setState(() => _err = trr(context, 'f.required'));
    final auth = context.read<Auth>();
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final s = await auth.login(_user.text, _pw.text);
      (await SharedPreferences.getInstance())
          .setString('username', _user.text.trim());
      if (!mounted) return;
      if (s.next == 'OTP') {
        await Navigator.of(context).push(MaterialPageRoute(
          builder: (_) => OtpScreen(
            phone: s.data['phone'] as String? ?? '',
            devOtp: s.data['dev_otp'] as String?,
            expiresIn: (s.data['expires_in'] as num?)?.toInt() ?? 300,
            onResend: () => auth.resendOtp(s.mfaToken!),
            onSubmit: (code) async {
              final r = await auth.verifyOtp(s.mfaToken!, code);
              if (r.next == 'FACE') return _face(r.mfaToken!);
              _finish();
            },
          ),
        ));
      } else {
        _finish();
      }
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Hàm _face: U-05 quét khuôn mặt để gắn điện thoại này. Sai thì cho chụp lại.
  Future<void> _face(String mfa) async {
    final auth = context.read<Auth>();
    while (mounted) {
      final img = await CaptureScreen.open(context,
          face: true,
          title: trr(context, 'face.title'),
          hint: trr(context, 'face.sub'));
      if (img == null || !mounted) return;
      try {
        await auth.verifyFace(mfa, img);
        return _finish();
      } catch (e) {
        if (!mounted) return;
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(errText(context, e))));
      }
    }
  }

  // Hàm _finish: đăng nhập xong thì đóng các màn phía trên
  void _finish() {
    final auth = context.read<Auth>();
    if (widget.popOnDone &&
        !auth.mustActivate &&
        auth.customer?['has_pin'] != false) {
      Navigator.of(context).popUntil((r) =>
          r.settings.name ==
          LoginScreen.qrRoute); // đóng màn OTP / khuôn mặt phía trên
      Navigator.of(context).pop(true);
      return;
    }
    // Chưa có PIN (vừa kích hoạt xong) thì bắt tạo PIN trước khi vào trang chủ
    final noPin = auth.customer?['has_pin'] == false;
    final Widget next = auth.mustActivate
        ? ActivateScreen(tempPassword: _pw.text)
        : noPin
            ? PinSetupScreen(password: _pw.text)
            : const MainShell();
    Navigator.of(context).pushAndRemoveUntil(
        MaterialPageRoute(builder: (_) => next), (_) => false);
  }

  @override
  Widget build(BuildContext context) {
    final out = context.watch<Auth>().outReason;
    final info = switch (out) {
      'idle' => tr(context, 'out.idle'),
      'user' => tr(context, 'out.user'),
      'activated' => tr(context, 'out.activated'),
      _ => ''
    };
    return StepPage(
      title: tr(context, 'login.title'),
      sub: tr(context, 'login.sub'),
      onBack: Navigator.of(context).canPop()
          ? () => Navigator.of(context).pop()
          : null,
      children: [
        Note(info, kind: out == 'activated' ? 'ok' : 'info'),
        Field(tr(context, 'f.username'), _user, icon: Icons.person_outline),
        PasswordField(tr(context, 'f.password'), _pw),
        Align(
            alignment: Alignment.centerRight,
            child: TextButton(
                onPressed: () => Navigator.of(context).push(
                    MaterialPageRoute(builder: (_) => const ForgotScreen())),
                child: Text(tr(context, 'fp.link')))),
        Note(_err),
        Btn(tr(context, 'login.title'), busy: _busy, onTap: _login),
        if (_bio) ...[
          const SizedBox(height: 10),
          Btn(tr(context, 'bio.login'),
              outline: true,
              icon: Icons.fingerprint,
              busy: _busy,
              onTap: _loginBio)
        ],
        if (!widget.popOnDone) ...[
          const SizedBox(height: 10),
          Btn(tr(context, 'qp.fromLogin'),
              outline: true,
              icon: Icons.qr_code_scanner,
              onTap: () => Navigator.of(context)
                  .push(MaterialPageRoute(builder: (_) => const QrPayScreen())))
        ],
        const SizedBox(height: 14),
        Text(tr(context, 'login.firstHint'),
            textAlign: TextAlign.center,
            style: const TextStyle(color: C.muted, fontSize: 12.5)),
        const SizedBox(height: 6),
        Text(tr(context, 'login.newDevice'),
            textAlign: TextAlign.center,
            style: const TextStyle(color: C.muted, fontSize: 12.5)),
      ],
    );
  }
}
