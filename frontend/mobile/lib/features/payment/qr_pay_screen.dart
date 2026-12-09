// U-19 Quét QR thanh toán không cần đăng nhập trước (giống "Quét QR" ngoài màn đăng nhập của ACB ONE).
// 1. Quét VietQR (NAPAS 247) ngay từ màn chào / đăng nhập, app đọc sẵn số tài khoản, số tiền, nội dung để khách xem trước.
// 2. Muốn trả tiền thì đăng nhập (vân tay / khuôn mặt nếu đã bật, không thì mật khẩu).
// 3. Máy chủ tra tên người nhận → khách nhập / sửa số tiền → OTP → khuôn mặt (từ 10 triệu) → PIN → biên lai.
import 'dart:math';

import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import 'package:mobile_scanner/mobile_scanner.dart';
import 'package:provider/provider.dart';
import '../../core/device/screen_guard.dart';

import '../../core/session/auth.dart';
import '../../core/device/biometric.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/camera_capture.dart';
import '../../core/widgets/common.dart';
import '../home/home_screen.dart';
import '../auth/login_screen.dart';
import '../auth/otp_screen.dart';

/// Hàm _tlv: đọc chuỗi EMVCo TLV (2 số mã + 2 số độ dài + giá trị)
Map<String, String>? _tlv(String s) {
  final m = <String, String>{};
  var i = 0;
  while (i + 4 <= s.length) {
    final id = s.substring(i, i + 2);
    final n = int.tryParse(s.substring(i + 2, i + 4));
    if (n == null || i + 4 + n > s.length) return null;
    m[id] = s.substring(i + 4, i + 4 + n);
    i += 4 + n;
  }
  return i == s.length ? m : null;
}

/// Hàm parseVietQr: xem trước VietQR trên máy (chưa cần đăng nhập), lấy BIN ngân hàng, số tài khoản, số tiền, nội dung
Map<String, dynamic>? parseVietQr(String raw) {
  final top = _tlv(raw.trim());
  if (top == null || top['00'] != '01') return null;
  final mai = _tlv(top['38'] ?? '');
  if (mai == null || mai['00'] != 'A000000727') return null;
  final acc = _tlv(mai['01'] ?? '');
  if (acc == null || (acc['01'] ?? '').isEmpty) return null;
  return {
    'bin': acc['00'],
    'account_no': acc['01'],
    'amount': int.tryParse(top['54'] ?? '') ?? 0,
    'note': _tlv(top['62'] ?? '')?['08'] ?? '',
    'name': top['59'] ?? ''
  };
}

// Màn QrPayScreen: quét QR thanh toán
class QrPayScreen extends StatefulWidget {
  final String?
      payload; // đã quét ở màn khác (Quét QR trong app) thì bỏ qua bước quét
  const QrPayScreen({super.key, this.payload});
  @override
  State<QrPayScreen> createState() => _QrPayScreenState();
}

// State của QrPayScreen: giữ thông tin QR, số tiền và bước thanh toán
class _QrPayScreenState extends State<QrPayScreen> {
  final _cam = MobileScannerController(formats: const [BarcodeFormat.qrCode]);
  String? _raw;
  Map<String, dynamic>? _pre; // xem trước trên máy
  Map<String, dynamic>? _info; // máy chủ đã tra (sau đăng nhập)
  final _amount = TextEditingController();
  final _note = TextEditingController();
  String _err = '';
  bool _busy = false;
  bool _bio = false;
  Map<String, dynamic>? _done;
  final _idem =
      '${DateTime.now().microsecondsSinceEpoch}${Random().nextInt(1 << 20)}';

  @override
  void initState() {
    super.initState();
    ScreenProtector.preventScreenshotOff();
    Biometric.enabled().then((v) => mounted ? setState(() => _bio = v) : null);
    if (widget.payload != null)
      WidgetsBinding.instance
          .addPostFrameCallback((_) => _got(widget.payload!));
  }

  @override
  void dispose() {
    ScreenProtector.preventScreenshotOn();
    _cam.dispose();
    super.dispose();
  }

  // Hàm _got: quét được mã thì đọc thử, đúng VietQR thì hiện xem trước
  Future<void> _got(String raw) async {
    if (_raw != null) return;
    final p = parseVietQr(raw);
    if (p == null) return setState(() => _err = trr(context, 'qp.bad'));
    await _cam.stop();
    ScreenProtector.preventScreenshotOn();
    setState(() {
      _raw = raw;
      _pre = p;
      _err = '';
    });
    _amount.text = (p['amount'] as int) > 0
        ? NumberFormat.decimalPattern('vi_VN').format(p['amount'])
        : '';
    _note.text = p['note'] as String;
    if (context.read<Auth>().loggedIn) _lookup();
  }

  // Hàm _login: đăng nhập (bio = true thì dùng vân tay / khuôn mặt)
  Future<void> _login({required bool bio}) async {
    final auth = context.read<Auth>();
    setState(() {
      _err = '';
      _busy = true;
    });
    try {
      if (bio) {
        await auth.loginBiometric(trr(context, 'bio.reason'));
      } else {
        final ok = await Navigator.of(context).push<bool>(MaterialPageRoute(
            settings: const RouteSettings(name: LoginScreen.qrRoute),
            builder: (_) => const LoginScreen(popOnDone: true)));
        if (ok != true) return;
      }
      await _lookup();
    } catch (e) {
      if (mounted)
        setState(() {
          _err = errText(context, e);
          _bio = false;
        });
      Biometric.enabled()
          .then((v) => mounted ? setState(() => _bio = v) : null);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  // Hàm _lookup: nhờ máy chủ tra tên người nhận
  Future<void> _lookup() async {
    try {
      final r = await context
          .read<Auth>()
          .call('/customer/qr/parse', method: 'POST', body: {'payload': _raw});
      if (mounted) setState(() => _info = r);
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  // Hàm _amt: số tiền đang nhập (bỏ dấu chấm)
  int get _amt => int.tryParse(_amount.text.replaceAll(RegExp(r'\D'), '')) ?? 0;

  // Hàm _pay: thanh toán qua các bước OTP → khuôn mặt → PIN
  Future<void> _pay() async {
    final auth = context.read<Auth>();
    if (_amt <= 0) return setState(() => _err = trr(context, 'qp.noAmount'));
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      var r = await auth.call('/customer/transfers', method: 'POST', body: {
        'bank_code': _info!['bank_code'],
        'account_no': _info!['account_no'],
        'amount': _amt,
        'note': _note.text.trim(),
        'idem_key': _idem,
      });
      final id = (r['transfer'] as Map)['id'] as String;
      // Bước 1: OTP
      if (r['next'] == 'OTP' && mounted) {
        final otp = (r['otp'] as Map?) ?? {};
        Map<String, dynamic>? after;
        await Navigator.of(context).push(MaterialPageRoute(
            builder: (_) => OtpScreen(
                  phone: otp['phone']?.toString() ?? '',
                  devOtp: otp['dev_otp'] as String?,
                  expiresIn: (otp['expires_in'] as num?)?.toInt() ?? 300,
                  onResend: () => auth.call(
                      '/customer/transfers/$id/resend-otp',
                      method: 'POST'),
                  onSubmit: (code) async {
                    after = await auth.call('/customer/transfers/$id/otp',
                        method: 'POST', body: {'otp': code});
                    if (mounted) Navigator.of(context).pop();
                  },
                )));
        if (after == null) return;
        r = after!;
      }
      // Bước 2: khuôn mặt (giao dịch từ 10 triệu hoặc lần đầu trên máy mới)
      if (r['next'] == 'FACE' && mounted) {
        final f =
            await auth.call('/customer/transfers/$id/face', method: 'POST');
        final token = Uri.parse(f['qr'] as String).queryParameters['t']!;
        if (!mounted) return;
        final img = await CaptureScreen.open(context,
            face: true,
            title: trr(context, 'face.title'),
            hint: trr(context, 'face.sub'));
        if (img == null) return;
        await auth.call('/face-check/submit',
            method: 'POST', body: {'token': token, 'face_image': img});
        r = await auth.call('/customer/transfers/$id');
      }
      // Bước 3: PIN 6 số
      if (r['next'] == 'PIN' && mounted) {
        final pin = await _askPin();
        if (pin == null) return;
        r = await auth.call('/customer/transfers/$id/confirm',
            method: 'POST', body: {'pin': pin});
        if (mounted)
          setState(
              () => _done = (r['transfer'] as Map).cast<String, dynamic>());
      }
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  // Hàm _askPin: mở hộp nhập PIN 6 số
  Future<String?> _askPin() {
    final c = TextEditingController();
    return showDialog<String>(
        context: context,
        builder: (d) => AlertDialog(
              title: Text(trr(context, 'qp.pin')),
              content: TextField(
                  controller: c,
                  autofocus: true,
                  obscureText: true,
                  maxLength: 6,
                  keyboardType: TextInputType.number,
                  textAlign: TextAlign.center,
                  style: const TextStyle(fontSize: 26, letterSpacing: 18),
                  onChanged: (v) {
                    if (v.length == 6) Navigator.of(d).pop(v);
                  }),
              actions: [
                TextButton(
                    onPressed: () => Navigator.of(d).pop(),
                    child: Text(trr(context, 'qp.cancel')))
              ],
            ));
  }

  @override
  Widget build(BuildContext context) {
    final lang = context.watch<L10n>().lang;
    final money = NumberFormat.decimalPattern(lang == 'vi' ? 'vi_VN' : 'en_US');
    final auth = context.watch<Auth>();

    if (_raw == null) {
      return Scaffold(
        backgroundColor: Colors.black,
        appBar: AppBar(
            backgroundColor: Colors.black,
            foregroundColor: Colors.white,
            title: Text(tr(context, 'qp.title'))),
        body: Stack(children: [
          MobileScanner(
              controller: _cam,
              onDetect: (cap) {
                final v =
                    cap.barcodes.isEmpty ? null : cap.barcodes.first.rawValue;
                if (v != null) _got(v);
              }),
          Center(
              child: Container(
                  width: 250,
                  height: 250,
                  decoration: BoxDecoration(
                      border: Border.all(color: C.primary, width: 3),
                      borderRadius: BorderRadius.circular(20)))),
          Positioned(
              left: 24,
              right: 24,
              bottom: 40,
              child: Column(children: [
                Text(tr(context, 'qp.scanSub'),
                    textAlign: TextAlign.center,
                    style: const TextStyle(color: Colors.white)),
                if (_err.isNotEmpty)
                  Padding(
                      padding: const EdgeInsets.only(top: 8),
                      child: Text(_err,
                          style: const TextStyle(color: Color(0xFFFF9A9A)))),
              ])),
        ]),
      );
    }

    if (_done != null) {
      final d = _done!;
      final held = d['status'] == 'HELD';
      return StepPage(title: tr(context, 'qp.receipt'), children: [
        Center(
            child: CircleAvatar(
                radius: 36,
                backgroundColor: held ? C.pale : C.okPale,
                child: Icon(held ? Icons.schedule : Icons.check,
                    size: 40, color: held ? C.primary : C.ok))),
        const SizedBox(height: 12),
        Text(held ? tr(context, 'qp.held') : tr(context, 'qp.success'),
            textAlign: TextAlign.center,
            style: const TextStyle(fontSize: 20, fontWeight: FontWeight.w700)),
        Text('${money.format(d['amount'])} ₫',
            textAlign: TextAlign.center,
            style: const TextStyle(
                color: C.primary, fontSize: 30, fontWeight: FontWeight.w800)),
        const SizedBox(height: 12),
        InfoTable([
          (tr(context, 'fc.to'), d['to_name'].toString()),
          (tr(context, 'fc.bank'), d['bank_name'].toString()),
          (tr(context, 'fc.acc'), d['to_account_no'].toString()),
          (tr(context, 'qp.note'), d['note'].toString()),
          (tr(context, 'fc.ref'), d['ref'].toString()),
          (
            tr(context, 'qp.fee'),
            d['fee'] == 0
                ? tr(context, 'qp.free')
                : '${money.format(d['fee'])} ₫'
          ),
        ]),
        const SizedBox(height: 16),
        Btn(tr(context, 'qp.home'),
            onTap: () => Navigator.of(context).pushAndRemoveUntil(
                MaterialPageRoute(builder: (_) => const HomeScreen()),
                (_) => false)),
      ]);
    }

    final p = _pre!;
    final info = _info;
    return StepPage(
        title: tr(context, 'qp.title'),
        sub: info == null ? tr(context, 'qp.previewSub') : null,
        onBack: () => Navigator.of(context).pop(),
        children: [
          Container(
            padding: const EdgeInsets.all(16),
            margin: const EdgeInsets.only(bottom: 12),
            decoration: BoxDecoration(
                color: C.pale, borderRadius: BorderRadius.circular(14)),
            child:
                Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text(
                  info?['holder_name']?.toString() ??
                      (p['name'] as String)
                          .ifEmpty(tr(context, 'qp.nameAfter')),
                  style: const TextStyle(
                      fontSize: 18, fontWeight: FontWeight.w700)),
              const SizedBox(height: 4),
              Text(
                  '${info?['bank_name'] ?? 'BIN ${p['bin']}'} · ${p['account_no']}',
                  style: const TextStyle(color: C.muted)),
              if ((p['amount'] as int) > 0)
                Padding(
                    padding: const EdgeInsets.only(top: 8),
                    child: Text('${money.format(p['amount'])} ₫',
                        style: const TextStyle(
                            color: C.primary,
                            fontSize: 24,
                            fontWeight: FontWeight.w800))),
            ]),
          ),
          Note(_err),
          if (!auth.loggedIn) ...[
            Note(tr(context, 'qp.needLogin'), kind: 'info'),
            if (_bio) ...[
              Btn(tr(context, 'qp.bioLogin'),
                  icon: Icons.fingerprint,
                  busy: _busy,
                  onTap: () => _login(bio: true)),
              const SizedBox(height: 10)
            ],
            Btn(tr(context, 'qp.pwLogin'),
                outline: _bio,
                busy: _busy && !_bio,
                onTap: () => _login(bio: false)),
          ] else if (info == null && _err.isEmpty)
            const Padding(
                padding: EdgeInsets.all(24),
                child: Center(child: CircularProgressIndicator()))
          else if (info != null) ...[
            Field(tr(context, 'fc.amount'), _amount,
                icon: Icons.payments_outlined,
                keyboard: TextInputType.number,
                readOnly: (p['amount'] as int) > 0,
                suffix: const Text('₫  ')),
            Field(tr(context, 'qp.note'), _note,
                icon: Icons.notes, maxLength: 100),
            Btn(tr(context, 'qp.pay'),
                busy: _busy, icon: Icons.send, onTap: _pay),
          ],
        ]);
  }
}

extension on String {
  // Hàm ifEmpty: chuỗi rỗng thì dùng chuỗi khác
  String ifEmpty(String other) => isEmpty ? other : this;
}
