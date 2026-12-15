// Cài đặt của khách trên app (giống trang /settings của web):
// Tài khoản (thông tin cá nhân, tên đăng nhập, email), Bảo mật (mật khẩu, PIN, quên PIN, vân tay / khuôn mặt,
// thiết bị, lịch sử đăng nhập, khóa khẩn cấp), Hạn mức, Người thụ hưởng, Thông báo, Ngôn ngữ, Đăng xuất.
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:provider/provider.dart';

import '../../core/session/auth.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../../core/widgets/kit.dart';
import '../security/security_screen.dart';
import '../transfer/beneficiaries_screen.dart';
import 'limits_screen.dart';

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({super.key});
  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  Map<String, dynamic>? _s;
  String _err = '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final s = await context.read<Auth>().call('/customer/settings');
      if (mounted)
        setState(() {
          _s = s;
          _err = '';
        });
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  // Hàm _go: mở màn con, quay về thì tải lại
  Future<void> _go(Widget w) async {
    await Navigator.of(context).push(MaterialPageRoute(builder: (_) => w));
    _load();
  }

  bool get _hasPin => ((_s?['security'] as Map?)?['has_pin']) == true;

  @override
  Widget build(BuildContext context) {
    final p = (_s?['profile'] as Map<String, dynamic>?) ?? {};
    final sec = (_s?['security'] as Map<String, dynamic>?) ?? {};
    final notify = (_s?['notify'] as Map<String, dynamic>?) ?? {};
    final l = context.watch<L10n>();
    return Scaffold(
      appBar: AppBar(
          title: Text(tr(context, 'set.title'),
              style: const TextStyle(fontWeight: FontWeight.w700))),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 96),
            children: [
              Note(_err),
              if (_s == null && _err.isEmpty) const Loading(),
              if (_s != null) ...[
                Container(
                  padding: const EdgeInsets.all(18),
                  margin: const EdgeInsets.only(bottom: 14),
                  decoration: BoxDecoration(
                      gradient: C.blueGradient,
                      borderRadius: BorderRadius.circular(18)),
                  child: Row(children: [
                    CircleAvatar(
                        radius: 26,
                        backgroundColor: Colors.white,
                        child: Padding(
                            padding: const EdgeInsets.all(8),
                            child: Image.asset('assets/images/logo-d.png'))),
                    const SizedBox(width: 14),
                    Expanded(
                      child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(p['full_name'] as String? ?? '',
                                style: const TextStyle(
                                    color: Colors.white,
                                    fontSize: 17,
                                    fontWeight: FontWeight.w700)),
                            const SizedBox(height: 2),
                            Text('${p['username']} · CIF ${p['cif']}',
                                style: const TextStyle(
                                    color: Color(0xFFCFE2F5), fontSize: 12.5)),
                          ]),
                    ),
                  ]),
                ),
                _Group(tr(context, 'set.account'), [
                  _Item(Icons.badge_outlined, tr(context, 'set.profile'),
                      sub: p['phone'] as String?,
                      onTap: () => _go(ProfileScreen(s: _s!, hasPin: _hasPin))),
                  _Item(Icons.alternate_email, tr(context, 'set.email'),
                      sub: p['email'] as String?,
                      onTap: () => _go(const EmailScreen())),
                  if ((_s!['editable'] as Map?)?['username_changed'] != true)
                    _Item(Icons.person_outline, tr(context, 'set.username'),
                        sub: p['username'] as String?,
                        onTap: () => _go(const UsernameScreen())),
                ]),
                _Group(tr(context, 'set.security'), [
                  _Item(Icons.lock_outline, tr(context, 'set.password'),
                      onTap: () => _go(const PasswordScreen())),
                  _Item(
                      Icons.pin_outlined,
                      tr(context,
                          sec['has_pin'] == true ? 'set.pin' : 'set.pinNew'),
                      onTap: () => _go(PinScreen(hasPin: _hasPin))),
                  if (sec['has_pin'] == true)
                    _Item(Icons.help_outline, tr(context, 'set.pinForgot'),
                        onTap: () => _go(const ForgotPinScreen())),
                  _Item(Icons.fingerprint, tr(context, 'home.security'),
                      onTap: () => _go(const SecurityScreen())),
                  _Item(Icons.devices_other, tr(context, 'set.devices'),
                      onTap: () => _go(const DevicesScreen())),
                  _Item(Icons.history, tr(context, 'set.loginHistory'),
                      onTap: () => _go(const LoginHistoryScreen())),
                  _Item(Icons.gpp_bad_outlined, tr(context, 'set.lock'),
                      danger: true, onTap: _lock),
                ]),
                _Group(tr(context, 'set.services'), [
                  _Item(Icons.tune, tr(context, 'lim.title'),
                      onTap: () => _go(const LimitsScreen())),
                  _Item(Icons.people_outline, tr(context, 'ben.title'),
                      onTap: () => _go(const BeneficiariesScreen())),
                ]),
                _Group(tr(context, 'set.notify'), [
                  SwitchListTile(
                    value: notify['balance'] != false,
                    onChanged: (v) => _notify({...notify, 'balance': v}),
                    title: Text(tr(context, 'set.nBalance'),
                        style: const TextStyle(fontSize: 14.5)),
                  ),
                  SwitchListTile(
                    value: notify['news'] != false,
                    onChanged: (v) => _notify({...notify, 'news': v}),
                    title: Text(tr(context, 'set.nNews'),
                        style: const TextStyle(fontSize: 14.5)),
                  ),
                  ListTile(
                      dense: true,
                      title: Text(tr(context, 'set.nSecurity'),
                          style:
                              const TextStyle(color: C.muted, fontSize: 12.5))),
                ]),
                _Group(tr(context, 'set.other'), [
                  _Item(Icons.language, tr(context, 'set.lang'),
                      sub: l.lang == 'vi' ? 'Tiếng Việt' : 'English',
                      onTap: l.toggle),
                  _Item(Icons.logout, tr(context, 'home.logout'),
                      danger: true, onTap: () => context.read<Auth>().logout()),
                ]),
                const SizedBox(height: 8),
                const Center(
                    child: Text('© 2026 DAIVI Digital Banking',
                        style: TextStyle(color: C.muted, fontSize: 12))),
              ],
            ]),
      ),
    );
  }

  // Hàm _notify: bật / tắt thông báo biến động số dư, tin từ DAIVI
  Future<void> _notify(Map<String, dynamic> next) async {
    setState(() => _s = {..._s!, 'notify': next});
    try {
      await context
          .read<Auth>()
          .call('/customer/settings/notifications', method: 'PUT', body: next);
    } catch (e) {
      if (mounted) toast(context, errText(context, e), ok: false);
      _load();
    }
  }

  // Hàm _lock: U-32 khóa khẩn cấp tài khoản (hỏi lại, nhập mật khẩu)
  Future<void> _lock() async {
    if (!await confirmBox(
        context, trr(context, 'set.lock'), trr(context, 'set.lockText'),
        ok: trr(context, 'set.lockOk'), danger: true)) return;
    if (!mounted) return;
    final auth = context.read<Auth>();
    final ok = await askSecret(context,
        hasPin: false,
        submit: (pw) => auth.call('/customer/settings/emergency-lock',
            method: 'POST', body: {'password': pw}));
    if (ok) await auth.logout();
  }
}

// Widget _Group: nhóm mục cài đặt có tiêu đề nhỏ
class _Group extends StatelessWidget {
  final String title;
  final List<Widget> children;
  const _Group(this.title, this.children);
  @override
  Widget build(BuildContext context) =>
      Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        Padding(
            padding: const EdgeInsets.fromLTRB(4, 4, 4, 8),
            child: Text(title.toUpperCase(),
                style: const TextStyle(
                    color: C.muted,
                    fontSize: 12,
                    fontWeight: FontWeight.w700,
                    letterSpacing: .6))),
        Panel(
            padding: const EdgeInsets.symmetric(vertical: 4),
            children: children),
      ]);
}

// Widget _Item: một dòng cài đặt
class _Item extends StatelessWidget {
  final IconData icon;
  final String title;
  final String? sub;
  final bool danger;
  final VoidCallback onTap;
  const _Item(this.icon, this.title,
      {this.sub, this.danger = false, required this.onTap});
  @override
  Widget build(BuildContext context) => ListTile(
        onTap: onTap,
        leading: Icon(icon, color: danger ? C.bad : C.primary),
        title: Text(title,
            style: TextStyle(
                fontWeight: FontWeight.w600,
                color: danger ? C.bad : C.text,
                fontSize: 14.5)),
        subtitle: sub == null
            ? null
            : Text(sub!, style: const TextStyle(fontSize: 12.5)),
        trailing: const Icon(Icons.chevron_right, color: C.muted),
      );
}

// ===================== Các màn con =====================

/// Màn ProfileScreen: thông tin cá nhân (phần theo CCCD chỉ xem; nơi ở hiện tại, nghề nghiệp tự sửa, xác nhận bằng PIN)
class ProfileScreen extends StatefulWidget {
  final Map<String, dynamic> s;
  final bool hasPin;
  const ProfileScreen({super.key, required this.s, required this.hasPin});
  @override
  State<ProfileScreen> createState() => _ProfileScreenState();
}

class _ProfileScreenState extends State<ProfileScreen> {
  late final Map<String, dynamic> p =
      widget.s['profile'] as Map<String, dynamic>;
  late final _addr =
      TextEditingController(text: (p['current_address'] as String?) ?? '');
  late final _job =
      TextEditingController(text: (p['occupation'] as String?) ?? '');

  Future<void> _save() async {
    final ok = await askSecret(context,
        hasPin: widget.hasPin,
        submit: (secret) => context
                .read<Auth>()
                .call('/customer/settings/profile', method: 'PUT', body: {
              'current_address': _addr.text.trim(),
              'occupation': _job.text.trim(),
              if (widget.hasPin) 'pin': secret else 'password': secret,
            }));
    if (ok && mounted) {
      toast(context, trr(context, 'k.saved'));
      Navigator.of(context).pop();
    }
  }

  @override
  Widget build(BuildContext context) {
    final card = widget.s['id_card'] as Map<String, dynamic>? ?? {};
    return StepPage(
        title: tr(context, 'set.profile'),
        onBack: () => Navigator.of(context).pop(),
        children: [
          Text(tr(context, 'set.byId'),
              style: const TextStyle(color: C.muted, fontSize: 12.5)),
          const SizedBox(height: 6),
          InfoTable([
            (tr(context, 'set.name'), p['full_name'] as String? ?? ''),
            (
              tr(context, 'set.dob'),
              (p['dob'] as String? ?? '').split('-').reversed.join('/')
            ),
            (tr(context, 'set.gender'), p['gender'] as String? ?? ''),
            (tr(context, 'set.idNo'), p['id_number'] as String? ?? ''),
            (
              tr(context, 'set.idExp'),
              (card['expiry'] as String? ?? '').split('-').reversed.join('/')
            ),
            (tr(context, 'set.addr'), p['address'] as String? ?? ''),
            (tr(context, 'f.phone'), p['phone'] as String? ?? ''),
            (tr(context, 'set.branch'), p['branch'] as String? ?? ''),
          ], locked: true),
          Field(tr(context, 'set.curAddr'), _addr, icon: Icons.home_outlined),
          Field(tr(context, 'set.job'), _job, icon: Icons.work_outline),
          Btn(tr(context, 'k.save'), onTap: _save),
        ]);
  }
}

/// Màn PasswordScreen: đổi mật khẩu đăng nhập
class PasswordScreen extends StatefulWidget {
  const PasswordScreen({super.key});
  @override
  State<PasswordScreen> createState() => _PasswordScreenState();
}

class _PasswordScreenState extends State<PasswordScreen> {
  final _cur = TextEditingController(),
      _new = TextEditingController(),
      _new2 = TextEditingController();
  String _err = '';
  bool _busy = false;

  Future<void> _go() async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await context
          .read<Auth>()
          .call('/customer/settings/password', method: 'POST', body: {
        'current_password': _cur.text,
        'new_password': _new.text,
        'confirm_password': _new2.text
      });
      if (!mounted) return;
      toast(context, trr(context, 'set.pwDone'));
      Navigator.of(context).pop();
    } catch (e) {
      if (mounted)
        setState(() {
          _err = errText(context, e);
          _busy = false;
        });
    }
  }

  @override
  Widget build(BuildContext context) => StepPage(
          title: tr(context, 'set.password'),
          sub: tr(context, 'set.pwRule'),
          onBack: () => Navigator.of(context).pop(),
          children: [
            Note(_err),
            PasswordField(tr(context, 'set.pwCur'), _cur),
            PasswordField(tr(context, 'set.pwNew'), _new),
            PasswordField(tr(context, 'set.pwNew2'), _new2),
            Btn(tr(context, 'k.save'), busy: _busy, onTap: _go),
          ]);
}

/// Màn PinScreen: đổi PIN giao dịch (đã có PIN: nhập PIN cũ; chưa có: nhập mật khẩu)
class PinScreen extends StatefulWidget {
  final bool hasPin;
  const PinScreen({super.key, required this.hasPin});
  @override
  State<PinScreen> createState() => _PinScreenState();
}

class _PinScreenState extends State<PinScreen> {
  final _cur = TextEditingController(),
      _new = TextEditingController(),
      _new2 = TextEditingController();
  String _err = '';
  bool _busy = false;

  Future<void> _go() async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await context
          .read<Auth>()
          .call('/customer/settings/pin', method: 'POST', body: {
        if (widget.hasPin)
          'current_pin': _cur.text
        else
          'current_password': _cur.text,
        'new_pin': _new.text,
        'confirm_pin': _new2.text,
      });
      if (!mounted) return;
      toast(context, trr(context, 'set.pinDone'));
      Navigator.of(context).pop();
    } catch (e) {
      if (mounted)
        setState(() {
          _err = errText(context, e);
          _busy = false;
        });
    }
  }

  @override
  Widget build(BuildContext context) {
    final num6 = [FilteringTextInputFormatter.digitsOnly];
    return StepPage(
        title: tr(context, widget.hasPin ? 'set.pin' : 'set.pinNew'),
        sub: tr(context, 'set.pinRule'),
        onBack: () => Navigator.of(context).pop(),
        children: [
          Note(_err),
          if (widget.hasPin)
            _PinBox(tr(context, 'set.pinCur'), _cur, num6)
          else
            PasswordField(tr(context, 'set.pwCur'), _cur),
          _PinBox(tr(context, 'set.pinNewL'), _new, num6),
          _PinBox(tr(context, 'set.pinNew2'), _new2, num6),
          Btn(tr(context, 'k.save'), busy: _busy, onTap: _go),
        ]);
  }
}

// Widget _PinBox: ô nhập 6 số PIN (ẩn)
class _PinBox extends StatelessWidget {
  final String label;
  final TextEditingController c;
  final List<TextInputFormatter> f;
  const _PinBox(this.label, this.c, this.f);
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.only(bottom: 14),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(label,
              style:
                  const TextStyle(fontSize: 13, fontWeight: FontWeight.w600)),
          const SizedBox(height: 6),
          TextField(
              controller: c,
              obscureText: true,
              maxLength: 6,
              keyboardType: TextInputType.number,
              inputFormatters: f,
              style: const TextStyle(letterSpacing: 10, fontSize: 20),
              decoration:
                  const InputDecoration(counterText: '', hintText: '••••••')),
        ]),
      );
}

/// Màn ForgotPinScreen: quên PIN (mật khẩu → OTP → PIN mới)
class ForgotPinScreen extends StatefulWidget {
  const ForgotPinScreen({super.key});
  @override
  State<ForgotPinScreen> createState() => _ForgotPinScreenState();
}

class _ForgotPinScreenState extends State<ForgotPinScreen> {
  final _pw = TextEditingController(),
      _otp = TextEditingController(),
      _new = TextEditingController(),
      _new2 = TextEditingController();
  Map<String, dynamic>? _sent;
  String _err = '';
  bool _busy = false;

  Future<void> _start() async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final r = await context.read<Auth>().call(
          '/customer/settings/pin/forgot/start',
          method: 'POST',
          body: {'password': _pw.text});
      if (mounted) setState(() => _sent = r);
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _reset() async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await context.read<Auth>().call('/customer/settings/pin/forgot/reset',
          method: 'POST',
          body: {
            'otp': _otp.text,
            'new_pin': _new.text,
            'confirm_pin': _new2.text
          });
      if (!mounted) return;
      toast(context, trr(context, 'set.pinDone'));
      Navigator.of(context).pop();
    } catch (e) {
      if (mounted)
        setState(() {
          _err = errText(context, e);
          _busy = false;
        });
    }
  }

  @override
  Widget build(BuildContext context) {
    final num6 = [FilteringTextInputFormatter.digitsOnly];
    return StepPage(
        title: tr(context, 'set.pinForgot'),
        onBack: () => Navigator.of(context).pop(),
        children: [
          Note(_err),
          if (_sent == null) ...[
            PasswordField(tr(context, 'f.password'), _pw),
            Btn(tr(context, 'f.next'), busy: _busy, onTap: _start),
          ] else ...[
            Note('${tr(context, 'tf.otpSub')} ${_sent!['phone']}',
                kind: 'info'),
            DevCode(tr(context, 'f.devOtp'), _sent!['dev_otp'] as String?),
            _PinBox('OTP', _otp, num6),
            _PinBox(tr(context, 'set.pinNewL'), _new, num6),
            _PinBox(tr(context, 'set.pinNew2'), _new2, num6),
            Btn(tr(context, 'k.save'), busy: _busy, onTap: _reset),
          ],
        ]);
  }
}

/// Màn EmailScreen: đổi email (OTP gửi về số điện thoại đã đăng ký)
class EmailScreen extends StatefulWidget {
  const EmailScreen({super.key});
  @override
  State<EmailScreen> createState() => _EmailScreenState();
}

class _EmailScreenState extends State<EmailScreen> {
  final _email = TextEditingController(), _otp = TextEditingController();
  Map<String, dynamic>? _sent;
  String _err = '';
  bool _busy = false;

  Future<void> _start() async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final r = await context.read<Auth>().call(
          '/customer/settings/email/start',
          method: 'POST',
          body: {'email': _email.text.trim()});
      if (mounted) setState(() => _sent = r);
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _verify() async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await context.read<Auth>().call('/customer/settings/email/verify',
          method: 'POST',
          body: {'email': _email.text.trim(), 'otp': _otp.text});
      if (!mounted) return;
      toast(context, trr(context, 'k.saved'));
      Navigator.of(context).pop();
    } catch (e) {
      if (mounted)
        setState(() {
          _err = errText(context, e);
          _busy = false;
        });
    }
  }

  @override
  Widget build(BuildContext context) => StepPage(
          title: tr(context, 'set.email'),
          onBack: () => Navigator.of(context).pop(),
          children: [
            Note(_err),
            Field(tr(context, 'set.emailNew'), _email,
                icon: Icons.alternate_email,
                keyboard: TextInputType.emailAddress,
                readOnly: _sent != null),
            if (_sent == null)
              Btn(tr(context, 'f.next'), busy: _busy, onTap: _start)
            else ...[
              Note('${tr(context, 'tf.otpSub')} ${_sent!['sent_to']}',
                  kind: 'info'),
              DevCode(tr(context, 'f.devOtp'), _sent!['dev_otp'] as String?),
              Field('OTP', _otp, keyboard: TextInputType.number, maxLength: 6),
              Btn(tr(context, 'f.confirm'), busy: _busy, onTap: _verify),
            ],
          ]);
}

/// Màn UsernameScreen: đổi tên đăng nhập (chỉ được đổi 1 lần)
class UsernameScreen extends StatefulWidget {
  const UsernameScreen({super.key});
  @override
  State<UsernameScreen> createState() => _UsernameScreenState();
}

class _UsernameScreenState extends State<UsernameScreen> {
  final _u = TextEditingController(), _pw = TextEditingController();
  String _err = '';
  bool _busy = false;

  Future<void> _go() async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final r = await context.read<Auth>().call('/customer/settings/username',
          method: 'POST',
          body: {'username': _u.text.trim(), 'password': _pw.text});
      if (!mounted) return;
      toast(context, '${trr(context, 'k.saved')}: ${r['username']}');
      Navigator.of(context).pop();
    } catch (e) {
      if (mounted)
        setState(() {
          _err = errText(context, e);
          _busy = false;
        });
    }
  }

  @override
  Widget build(BuildContext context) => StepPage(
          title: tr(context, 'set.username'),
          sub: tr(context, 'set.userOnce'),
          onBack: () => Navigator.of(context).pop(),
          children: [
            Note(_err),
            Field(tr(context, 'set.userNew'), _u, icon: Icons.person_outline),
            PasswordField(tr(context, 'f.password'), _pw),
            Btn(tr(context, 'k.save'), busy: _busy, onTap: _go),
          ]);
}

/// Màn DevicesScreen: thiết bị đã đăng nhập, gỡ thiết bị
class DevicesScreen extends StatefulWidget {
  const DevicesScreen({super.key});
  @override
  State<DevicesScreen> createState() => _DevicesScreenState();
}

class _DevicesScreenState extends State<DevicesScreen> {
  List<dynamic>? _items;
  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await context.read<Auth>().call('/customer/settings/devices');
      if (mounted) setState(() => _items = (r['items'] as List?) ?? []);
    } catch (e) {
      if (mounted) toast(context, errText(context, e), ok: false);
    }
  }

  Future<void> _remove(Map<String, dynamic> d) async {
    if (!await confirmBox(
        context, trr(context, 'set.devRemove'), d['name'] as String,
        ok: trr(context, 'k.delete'), danger: true)) return;
    try {
      if (!mounted) return;
      await context
          .read<Auth>()
          .call('/customer/settings/devices/${d['id']}', method: 'DELETE');
      _load();
    } catch (e) {
      if (mounted) toast(context, errText(context, e), ok: false);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
        appBar: AppBar(
            title: Text(tr(context, 'set.devices'),
                style: const TextStyle(fontWeight: FontWeight.w700))),
        body: ListView(padding: const EdgeInsets.all(16), children: [
          Note(tr(context, 'set.devHint'), kind: 'info'),
          if (_items == null)
            const Loading()
          else
            Panel(padding: const EdgeInsets.symmetric(vertical: 4), children: [
              for (final d in _items!.cast<Map<String, dynamic>>())
                ListTile(
                  leading: Icon(
                      d['kind'] == 'BROWSER'
                          ? Icons.laptop_mac
                          : Icons.phone_android,
                      color: C.primary),
                  title: Text(d['name'] as String,
                      style: const TextStyle(fontWeight: FontWeight.w600)),
                  subtitle: Text(
                      '${d['current'] == true ? '${tr(context, 'set.devThis')} · ' : ''}${tr(context, 'set.devLast')} ${dmyHm(d['last_seen_at'] as String)}',
                      style: const TextStyle(fontSize: 12)),
                  trailing: d['current'] == true
                      ? null
                      : IconButton(
                          icon: const Icon(Icons.delete_outline, color: C.bad),
                          onPressed: () => _remove(d)),
                ),
            ]),
        ]),
      );
}

/// Màn LoginHistoryScreen: lịch sử đăng nhập gần đây
class LoginHistoryScreen extends StatefulWidget {
  const LoginHistoryScreen({super.key});
  @override
  State<LoginHistoryScreen> createState() => _LoginHistoryScreenState();
}

class _LoginHistoryScreenState extends State<LoginHistoryScreen> {
  List<dynamic>? _items;
  @override
  void initState() {
    super.initState();
    context.read<Auth>().call('/customer/settings/login-history').then((r) {
      if (mounted) setState(() => _items = (r['items'] as List?) ?? []);
    }).catchError((_) {
      if (mounted) setState(() => _items = []);
    });
  }

  @override
  Widget build(BuildContext context) => Scaffold(
        appBar: AppBar(
            title: Text(tr(context, 'set.loginHistory'),
                style: const TextStyle(fontWeight: FontWeight.w700))),
        body: _items == null
            ? const Loading()
            : ListView(padding: const EdgeInsets.all(16), children: [
                if (_items!.isEmpty) Empty(tr(context, 'hi.none')),
                if (_items!.isNotEmpty)
                  Panel(
                      padding: const EdgeInsets.symmetric(vertical: 4),
                      children: [
                        for (final e in _items!.cast<Map<String, dynamic>>())
                          ListTile(
                            leading: Icon(
                                e['action'] == 'LOGIN'
                                    ? Icons.login
                                    : Icons.logout,
                                color: e['action'] == 'LOGIN' ? C.ok : C.muted),
                            title: Text(e['device'] as String? ?? '',
                                style: const TextStyle(
                                    fontWeight: FontWeight.w600, fontSize: 14)),
                            subtitle: Text(
                                '${dmyHm(e['created_at'] as String)} · IP ${e['ip'] ?? ''}',
                                style: const TextStyle(fontSize: 12)),
                          ),
                      ]),
              ]),
      );
}
