// U-01 Mở tài khoản trên app: SĐT + email → OTP → chọn eKYC (CCCD gắn chip) hoặc VNeID → kiểm tra và gửi hồ sơ.
// resume: hồ sơ cần bổ sung (từ màn Tra cứu), đã xác thực lại OTP, đi thẳng tới bước chọn cách xác thực.
import 'dart:async';

import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/network/api.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import 'ekyc_flow.dart';
import '../auth/otp_screen.dart';

// Màn OpenAccountScreen: mở tài khoản trên app
class OpenAccountScreen extends StatefulWidget {
  final String? appId;
  final String? appToken;
  const OpenAccountScreen({super.key, this.appId, this.appToken});
  @override
  State<OpenAccountScreen> createState() => _OpenAccountScreenState();
}

const _purposes = [
  'Nhận lương',
  'Thanh toán, chuyển tiền',
  'Tiết kiệm',
  'Kinh doanh cá nhân'
];
const _branches = [
  'Chi nhánh Hà Nội, 12 Lê Lợi, Hoàn Kiếm',
  'Chi nhánh TP.HCM, 45 Nguyễn Huệ, Quận 1',
  'Chi nhánh Đà Nẵng, 88 Bạch Đằng, Hải Châu'
];

// State của OpenAccountScreen: giữ bước hiện tại và dữ liệu hồ sơ
class _OpenAccountScreenState extends State<OpenAccountScreen> {
  String _stage = 'contact'; // contact | method | vneid | review | done
  String? _id, _tok;
  final _phone = TextEditingController(),
      _email = TextEditingController(),
      _occ = TextEditingController();
  bool _agree = false, _agree2 = false, _busy = false;
  String _err = '';
  Map<String, dynamic>? _identity;
  Map<String, dynamic>? _done;
  int _purpose = 0, _branch = 0;
  Timer? _poll;
  String _vnStatus = 'PENDING';

  @override
  void initState() {
    super.initState();
    if (widget.appId != null) {
      _id = widget.appId;
      _tok = widget.appToken;
      _stage = 'method';
    }
  }

  @override
  void dispose() {
    _poll?.cancel();
    super.dispose();
  }

  Map<String, dynamic> get _ref => {'application_id': _id, 'app_token': _tok};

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

  // Bước 1: SĐT, email → OTP
  Future<void> _start() async {
    if (_phone.text.isEmpty || _email.text.isEmpty)
      return setState(() => _err = trr(context, 'f.required'));
    await _run(() async {
      final r = await Api.call('/onboarding/start', body: {
        'phone': _phone.text,
        'email': _email.text,
        'agree_terms': _agree,
        'channel': 'APP'
      });
      _id = r['application_id'] as String;
      _tok = r['app_token'] as String;
      if (!mounted) return;
      final ok = await Navigator.of(context).push<bool>(MaterialPageRoute(
        builder: (ctx) => OtpScreen(
          phone: r['phone'] as String,
          devOtp: r['dev_otp'] as String?,
          expiresIn: (r['expires_in'] as num).toInt(),
          onResend: () => Api.call('/onboarding/resend-otp', body: _ref),
          onSubmit: (code) async {
            await Api.call('/onboarding/verify-otp',
                body: {..._ref, 'otp': code});
            if (ctx.mounted) Navigator.of(ctx).pop(true);
          },
        ),
      ));
      if (ok == true) setState(() => _stage = 'method');
    });
  }

  // Bước 2a: eKYC ngay trên điện thoại này
  Future<void> _ekyc() => _run(() async {
        final r = await Api.call('/onboarding/ekyc/start', body: _ref);
        if (!mounted) return;
        final ok = await Navigator.of(context).push<bool>(MaterialPageRoute(
            builder: (_) => EkycFlow(token: r['handoff_token'] as String)));
        if (ok == true) await _loadIdentity();
      });

  // Bước 2b: VNeID (giả lập: mở trang VNeID trên trình duyệt điện thoại, chờ khách đồng ý)
  Future<void> _vneid() => _run(() async {
        final r = await Api.call('/onboarding/vneid/start', body: _ref);
        setState(() {
          _stage = 'vneid';
          _vnStatus = 'PENDING';
        });
        await launchUrl(
            Uri.parse(
                '${Api.web}/vneid?t=${Uri.encodeComponent(r['vneid_token'] as String)}'),
            mode: LaunchMode.externalApplication);
        _poll?.cancel();
        _poll =
            Timer.periodic(const Duration(seconds: 2), (_) => _checkVneid());
      });

  // Hàm _checkVneid: hỏi backend khách đã đồng ý trên VNeID chưa
  Future<void> _checkVneid() async {
    try {
      final p = await Api.call('/onboarding/progress', body: _ref);
      final st = (p['vneid'] as Map?)?['status'] as String? ?? 'PENDING';
      if (!mounted) return;
      setState(() => _vnStatus = st);
      if (st == 'APPROVED') {
        _poll?.cancel();
        await _run(() async {
          await Api.call('/onboarding/vneid/complete', body: _ref);
          await _loadIdentity();
        });
      } else if (st != 'PENDING') {
        _poll?.cancel();
      }
    } catch (_) {}
  }

  // Hàm _loadIdentity: lấy thông tin giấy tờ đã xác thực để khách kiểm tra
  Future<void> _loadIdentity() async {
    final p = await Api.call('/onboarding/progress', body: _ref);
    setState(() {
      _identity = p['identity'] as Map<String, dynamic>?;
      _stage = 'review';
    });
  }

  // Bước 3: gửi hồ sơ
  Future<void> _submit() async {
    if (_occ.text.trim().isEmpty)
      return setState(() => _err = trr(context, 'f.required'));
    await _run(() async {
      final r = await Api.call('/onboarding/submit', body: {
        ..._ref,
        'occupation': _occ.text.trim(),
        'purpose': _purposes[_purpose],
        'branch': _branches[_branch],
        'agree_terms': _agree2,
      });
      setState(() {
        _done = r;
        _stage = 'done';
      });
    });
  }

  // Hàm _dmy: đổi yyyy-MM-dd thành dd/MM/yyyy
  String _dmy(String? s) => (s == null || s.length < 10)
      ? ''
      : s.substring(0, 10).split('-').reversed.join('/');

  // Hàm _doc: mở file PDF điều khoản / chính sách trên web DAIVI
  void _doc(String name) => launchUrl(Uri.parse('${Api.web}/legal/$name.pdf'),
      mode: LaunchMode.externalApplication);

  @override
  Widget build(BuildContext context) {
    final back = () => Navigator.of(context).pop();
    switch (_stage) {
      case 'method':
        return StepPage(
            title: tr(context, 'open.method'),
            onBack: back,
            children: [
              _Choice(Icons.nfc, tr(context, 'open.ekyc'),
                  tr(context, 'open.ekycSub'), _busy ? null : _ekyc),
              _Choice(Icons.verified_user_outlined, tr(context, 'open.vneid'),
                  tr(context, 'open.vneidSub'), _busy ? null : _vneid),
              Note(_err),
            ]);
      case 'vneid':
        final bad = _vnStatus != 'PENDING' && _vnStatus != 'APPROVED';
        return StepPage(
            title: tr(context, 'open.vneid'),
            onBack: () {
              _poll?.cancel();
              setState(() => _stage = 'method');
            },
            children: [
              if (!bad) ...[
                const Center(child: CircularProgressIndicator()),
                const SizedBox(height: 16),
                Note(tr(context, 'open.vnWait'), kind: 'info'),
              ],
              if (bad) Note(tr(context, 'open.vnDenied'), kind: 'warn'),
              Note(_err),
              Btn(bad ? tr(context, 'f.retry') : tr(context, 'open.vnOpen'),
                  outline: !bad, onTap: _vneid),
            ]);
      case 'review':
        final id = _identity ?? {};
        final match = id['face_match'];
        return StepPage(
            title: tr(context, 'open.review'),
            sub: tr(context, 'open.reviewSub'),
            onBack: () => setState(() => _stage = 'method'),
            children: [
              InfoTable([
                (tr(context, 'ekyc.name'), '${id['full_name'] ?? ''}'),
                (tr(context, 'ekyc.dob'), _dmy(id['dob'] as String?)),
                (tr(context, 'ekyc.gender'), '${id['gender'] ?? ''}'),
                (tr(context, 'ekyc.id'), '${id['id_number'] ?? ''}'),
                (tr(context, 'ekyc.addr'), '${id['address'] ?? ''}'),
                (tr(context, 'ekyc.expiry'), _dmy(id['expiry'] as String?)),
              ], locked: true),
              Note(
                  match == null
                      ? tr(context, 'open.viaVneid')
                      : '${tr(context, 'open.match')} ${(match as num).round()}%',
                  kind: 'ok'),
              Field(tr(context, 'open.occupation'), _occ,
                  icon: Icons.work_outline),
              _Drop(tr(context, 'open.purpose'), _purposes, _purpose,
                  (v) => setState(() => _purpose = v)),
              _Drop(tr(context, 'open.branch'), _branches, _branch,
                  (v) => setState(() => _branch = v)),
              CheckboxListTile(
                value: _agree2,
                onChanged: (v) => setState(() => _agree2 = v ?? false),
                contentPadding: EdgeInsets.zero,
                controlAffinity: ListTileControlAffinity.leading,
                title: Text(tr(context, 'open.agreeTerms'),
                    style: const TextStyle(fontSize: 13)),
                // bấm biểu tượng tài liệu để đọc file PDF trên web
                secondary: IconButton(
                    icon: const Icon(Icons.description_outlined,
                        color: C.primary),
                    onPressed: () => _doc('dieu-khoan-mo-tai-khoan')),
              ),
              Note(_err),
              Btn(tr(context, 'open.submit'), busy: _busy, onTap: _submit),
            ]);
      case 'done':
        return StepPage(
            title: tr(context, 'open.done'),
            sub: tr(context, 'open.doneSub'),
            children: [
              const Center(
                  child: CircleAvatar(
                      radius: 36,
                      backgroundColor: C.okPale,
                      child: Icon(Icons.check, size: 40, color: C.ok))),
              const SizedBox(height: 18),
              InfoTable([
                (tr(context, 'open.code'), '${_done?['code']}'),
                (tr(context, 'open.user'), '${_done?['username']}')
              ]),
              Btn(tr(context, 'f.next'),
                  onTap: () =>
                      Navigator.of(context).popUntil((r) => r.isFirst)),
            ]);
      default:
        return StepPage(
            title: tr(context, 'open.title'),
            sub: tr(context, 'open.sub'),
            onBack: back,
            children: [
              Field(tr(context, 'f.phone'), _phone,
                  icon: Icons.phone_android,
                  keyboard: TextInputType.phone,
                  hint: '0912 345 678'),
              Field(tr(context, 'f.email'), _email,
                  icon: Icons.mail_outline,
                  keyboard: TextInputType.emailAddress),
              CheckboxListTile(
                value: _agree,
                onChanged: (v) => setState(() => _agree = v ?? false),
                contentPadding: EdgeInsets.zero,
                controlAffinity: ListTileControlAffinity.leading,
                title: Text(tr(context, 'open.agree'),
                    style: const TextStyle(fontSize: 13)),
                // bấm biểu tượng tài liệu để đọc file PDF trên web
                secondary: IconButton(
                    icon: const Icon(Icons.description_outlined,
                        color: C.primary),
                    onPressed: () => _doc('chinh-sach-bao-mat')),
              ),
              Note(_err),
              Btn(tr(context, 'open.sendOtp'), busy: _busy, onTap: _start),
            ]);
    }
  }
}

// Widget _Choice: ô chọn cách xác thực (eKYC hoặc VNeID)
class _Choice extends StatelessWidget {
  final IconData icon;
  final String title, sub;
  final VoidCallback? onTap;
  const _Choice(this.icon, this.title, this.sub, this.onTap);
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.only(bottom: 12),
        child: Material(
          color: Colors.white,
          shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(16),
              side: const BorderSide(color: C.line)),
          child: ListTile(
            contentPadding: const EdgeInsets.all(14),
            leading: CircleAvatar(
                backgroundColor: C.pale, child: Icon(icon, color: C.primary)),
            title: Text(title,
                style: const TextStyle(fontWeight: FontWeight.w700)),
            subtitle: Text(sub),
            trailing: const Icon(Icons.chevron_right),
            onTap: onTap,
          ),
        ),
      );
}

// Widget _Drop: ô chọn từ danh sách
class _Drop extends StatelessWidget {
  final String label;
  final List<String> items;
  final int value;
  final ValueChanged<int> onChanged;
  const _Drop(this.label, this.items, this.value, this.onChanged);
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.only(bottom: 14),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(label,
              style:
                  const TextStyle(fontSize: 13, fontWeight: FontWeight.w600)),
          const SizedBox(height: 6),
          DropdownButtonFormField<int>(
            value: value,
            isExpanded: true,
            items: [
              for (var i = 0; i < items.length; i++)
                DropdownMenuItem(
                    value: i,
                    child: Text(items[i], overflow: TextOverflow.ellipsis))
            ],
            onChanged: (v) => onChanged(v ?? 0),
          ),
        ]),
      );
}
