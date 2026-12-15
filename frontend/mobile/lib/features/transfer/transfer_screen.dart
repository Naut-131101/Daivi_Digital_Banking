// U-14 Chuyển tiền trên app (giống web): bước 1 nhập thông tin → bước 2 xác thực (OTP → khuôn mặt nếu cần → PIN) → bước 3 biên lai.
// Khác web: bước khuôn mặt quét ngay trên điện thoại này (web phải quét QR bằng app).
import 'dart:async';
import 'dart:math';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:provider/provider.dart';

import '../../core/network/api.dart';
import '../../core/session/auth.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../../core/widgets/kit.dart';
import 'bank_picker.dart';
import 'receipt.dart';

class TransferScreen extends StatefulWidget {
  final String? bankCode;
  final String? accountNo;
  const TransferScreen({super.key, this.bankCode, this.accountNo});
  @override
  State<TransferScreen> createState() => _TransferScreenState();
}

// Hàm newKey: khóa ngẫu nhiên để backend không tạo trùng lệnh khi bấm 2 lần
String _newKey() =>
    '${Random().nextInt(1 << 32).toRadixString(36)}${DateTime.now().millisecondsSinceEpoch.toRadixString(36)}';

class _TransferScreenState extends State<TransferScreen> {
  // dữ liệu tải về
  List<dynamic> _banks = [];
  Map<String, dynamic>? _rules;
  Map<String, dynamic>?
      _acct; // tài khoản nguồn (tài khoản thanh toán mặc định)
  List<dynamic> _bens = [];
  // bước 1
  String _mode = 'acc'; // acc = số tài khoản, card = số thẻ ATM nội địa
  String _bank = 'DAIVI';
  final _acc = TextEditingController();
  final _amt = TextEditingController();
  final _note = TextEditingController();
  final _nick = TextEditingController();
  bool _save = false;
  Map<String, dynamic>? _look;
  String _lookErr = '';
  bool _looking = false;
  Timer? _deb;
  String _idem = _newKey();
  // bước 2–3
  Map<String, dynamic>? _tr; // {transfer, next, otp, risk}
  Map<String, dynamic>? _otp;
  final _code = TextEditingController();
  final _pin = TextEditingController();
  bool _busy = false;
  bool _expired = false;
  String _err = '';
  final _rcKey = GlobalKey();

  @override
  void initState() {
    super.initState();
    if (widget.bankCode != null) _bank = widget.bankCode!;
    if (widget.accountNo != null) _acc.text = widget.accountNo!;
    _load();
    _acc.addListener(_onAcc);
    if (widget.accountNo != null) _onAcc();
  }

  @override
  void dispose() {
    _deb?.cancel();
    super.dispose();
  }

  Auth get _auth => context.read<Auth>();
  int get _amount => digits(_amt.text);
  Map<String, dynamic> get _t => _tr!['transfer'] as Map<String, dynamic>;

  // Hàm _load: tải danh sách ngân hàng + hạn mức, tài khoản nguồn, người thụ hưởng
  Future<void> _load() async {
    try {
      final b = await _auth.call('/customer/banks');
      final h = await _auth.call('/customer/home');
      final be = await _auth.call('/customer/beneficiaries');
      if (!mounted) return;
      setState(() {
        _banks = (b['items'] as List?) ?? [];
        _rules = b['rules'] as Map<String, dynamic>?;
        final accs = (h['accounts'] as List?) ?? [];
        _acct = accs.isEmpty
            ? null
            : accs.cast<Map<String, dynamic>>().firstWhere(
                (a) => a['is_default'] == true,
                orElse: () => accs.first as Map<String, dynamic>);
        _bens = (be['items'] as List?) ?? [];
      });
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  Map<String, dynamic>? get _bankRow {
    for (final b in _banks) {
      if ((b as Map)['code'] == _bank) return b as Map<String, dynamic>;
    }
    return null;
  }

  // Hàm _onAcc: gõ số tài khoản / số thẻ xong 0,5 giây thì tra tên người nhận
  void _onAcc() {
    _deb?.cancel();
    final a = _acc.text.replaceAll(' ', '');
    final ok = _mode == 'card'
        ? RegExp(r'^9704\d{12}(\d{3})?$').hasMatch(a)
        : RegExp(r'^\d{6,19}$').hasMatch(a);
    if (!ok) {
      if (_look != null || _lookErr.isNotEmpty || _looking)
        setState(() {
          _look = null;
          _lookErr = '';
          _looking = false;
        });
      return;
    }
    setState(() {
      _looking = true;
      _look = null;
      _lookErr = '';
    });
    _deb = Timer(const Duration(milliseconds: 500), () async {
      try {
        final r = await _auth.call('/customer/transfers/lookup',
            method: 'POST',
            body: {'bank_code': _mode == 'card' ? '' : _bank, 'account_no': a});
        if (mounted)
          setState(() {
            _look = r;
            _looking = false;
          });
      } catch (e) {
        if (mounted)
          setState(() {
            _lookErr = errText(context, e);
            _looking = false;
          });
      }
    });
  }

  // Hàm _amtErr: kiểm tra số tiền theo hạn mức (giống web)
  String _amtErr() {
    final n = _amount;
    final r = _rules;
    if (n == 0 || r == null) return '';
    if (n < (r['min'] as num))
      return '${trr(context, 'tf.min')} ${money(r['min'] as num)}';
    if (_acct != null && n > (_acct!['balance'] as num))
      return trr(context, 'tf.overBal');
    if (n > (r['per_tx'] as num)) return trr(context, 'tf.overTx');
    if (n > (r['remaining_today'] as num)) return trr(context, 'tf.overDay');
    return '';
  }

  bool get _needFace {
    final r = _rules;
    if (r == null || _amount == 0) return false;
    return _amount >= (r['face_from'] as num) ||
        (r['spent_today'] as num) + _amount > (r['face_daily'] as num);
  }

  // Hàm _create: bước 1 → gửi lệnh lên backend
  Future<void> _create() async {
    final l = _look;
    if (l == null || _amount == 0 || _amtErr().isNotEmpty) return;
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final r = await _auth.call('/customer/transfers', method: 'POST', body: {
        'bank_code': l['card'] == true ? '' : l['bank_code'],
        'account_no': l['account_no'],
        'amount': _amount,
        'note': _note.text.trim(),
        'save_beneficiary': _save && l['saved'] != true && l['card'] != true,
        'nickname': _save ? _nick.text.trim() : '',
        'idem_key': _idem,
      });
      setState(() {
        _tr = r;
        _otp = r['otp'] as Map<String, dynamic>?;
      });
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
    if (mounted) setState(() => _busy = false);
  }

  // Hàm _fail: lệnh hết hạn thì báo riêng, lỗi khác hiện dòng đỏ
  void _fail(Object e) {
    if (e is ApiException && e.code == 'TRANSFER_EXPIRED') {
      setState(() => _expired = true);
    } else {
      setState(() => _err = errText(context, e));
    }
  }

  // Hàm _verifyOtp: gửi mã OTP
  Future<void> _verifyOtp() async {
    if (_code.text.length != 6 || _busy) return;
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final r = await _auth.call('/customer/transfers/${_t['id']}/otp',
          method: 'POST', body: {'otp': _code.text});
      setState(() => _tr = {..._tr!, ...r});
    } catch (e) {
      _fail(e);
      _code.clear();
    }
    if (mounted) setState(() => _busy = false);
  }

  // Hàm _resend: gửi lại OTP
  Future<void> _resend() async {
    try {
      final r = await _auth.call('/customer/transfers/${_t['id']}/resend-otp',
          method: 'POST');
      setState(() {
        _otp = r;
        _code.clear();
      });
    } catch (e) {
      _fail(e);
    }
  }

  // Hàm _face: tạo phiếu khuôn mặt, quét trên điện thoại này, xong thì tải lại lệnh để sang bước PIN
  Future<void> _face() async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final r = await _auth.call('/customer/transfers/${_t['id']}/face',
          method: 'POST');
      if (!mounted) return;
      final ok = await runFace(context, r['qr'] as String);
      if (ok) {
        final t = await _auth.call('/customer/transfers/${_t['id']}');
        if (mounted) setState(() => _tr = {..._tr!, ...t});
      }
    } catch (e) {
      _fail(e);
    }
    if (mounted) setState(() => _busy = false);
  }

  // Hàm _confirm: nhập PIN để hoàn tất
  Future<void> _confirm() async {
    if (_pin.text.length != 6 || _busy) return;
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final r = await _auth.call('/customer/transfers/${_t['id']}/confirm',
          method: 'POST', body: {'pin': _pin.text});
      setState(() => _tr = {..._tr!, ...r});
    } catch (e) {
      _fail(e);
      _pin.clear();
    }
    if (mounted) setState(() => _busy = false);
  }

  // Hàm _cancel: hủy lệnh đang làm (hoặc lệnh đang tạm giữ)
  Future<void> _cancel() async {
    try {
      await _auth.call('/customer/transfers/${_t['id']}', method: 'DELETE');
    } catch (_) {}
    if (!mounted) return;
    if (_t['status'] == 'HELD') toast(context, trr(context, 'tf.cancelled'));
    _reset();
  }

  // Hàm _reset: làm giao dịch mới
  void _reset() {
    setState(() {
      _tr = null;
      _otp = null;
      _expired = false;
      _err = '';
      _idem = _newKey();
      _code.clear();
      _pin.clear();
      _acc.clear();
      _amt.clear();
      _note.clear();
      _nick.clear();
      _save = false;
    });
    _load();
  }

  @override
  Widget build(BuildContext context) {
    final step = _tr == null ? 0 : (_t['status'] == 'DRAFT' ? 1 : 2);
    return Scaffold(
      appBar: AppBar(
          title: Text(tr(context, 'tf.title'),
              style: const TextStyle(fontWeight: FontWeight.w700))),
      body: SafeArea(
        child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 96),
            children: [
              _Steps(step),
              const SizedBox(height: 14),
              if (step == 0) ..._form(),
              if (step == 1) ..._verify(),
              if (step == 2) ..._result(),
            ]),
      ),
    );
  }

  // ---------- Bước 1 ----------
  List<Widget> _form() {
    final bank = _bankRow;
    final amtErr = _amtErr();
    final l = _look;
    final canNext = l != null && _amount > 0 && amtErr.isEmpty && !_busy;
    return [
      Note(_err),
      // tài khoản nguồn
      Container(
        padding: const EdgeInsets.all(16),
        margin: const EdgeInsets.only(bottom: 14),
        decoration: BoxDecoration(
            gradient: C.blueGradient, borderRadius: BorderRadius.circular(18)),
        child: Row(children: [
          const Icon(Icons.account_balance_wallet_outlined,
              color: Colors.white),
          const SizedBox(width: 12),
          Expanded(
            child:
                Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('${tr(context, 'tf.from')} · ${_acct?['account_no'] ?? '…'}',
                  style:
                      const TextStyle(color: Color(0xFFCFE2F5), fontSize: 13)),
              Text(_acct == null ? '…' : money(_acct!['balance'] as num),
                  style: const TextStyle(
                      color: Colors.white,
                      fontSize: 20,
                      fontWeight: FontWeight.w700)),
            ]),
          ),
        ]),
      ),
      Panel(children: [
        Seg(
          items: [
            ('acc', tr(context, 'tf.modeAcc')),
            ('card', tr(context, 'tf.modeCard'))
          ],
          value: _mode,
          onChanged: (v) {
            setState(() => _mode = v);
            _acc.clear();
          },
        ),
        const SizedBox(height: 14),
        if (_mode == 'acc') ...[
          Text(tr(context, 'tf.bank'),
              style:
                  const TextStyle(fontSize: 13, fontWeight: FontWeight.w600)),
          const SizedBox(height: 6),
          InkWell(
            borderRadius: BorderRadius.circular(12),
            onTap: () async {
              final b = await pickBank(context, _banks, _bank);
              if (b != null) {
                setState(() => _bank = b['code'] as String);
                _onAcc();
              }
            },
            child: Container(
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(color: C.line)),
              child: Row(children: [
                BankLogo(_bank, bank?['logo'] as String?, size: 36),
                const SizedBox(width: 10),
                Expanded(
                  child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text((bank?['short_name'] ?? _bank).toString(),
                            style:
                                const TextStyle(fontWeight: FontWeight.w700)),
                        if (bank != null)
                          Text(bank['name'] as String,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: const TextStyle(
                                  color: C.muted, fontSize: 12)),
                      ]),
                ),
                const Icon(Icons.expand_more, color: C.muted),
              ]),
            ),
          ),
          const SizedBox(height: 14),
        ],
        Field(tr(context, _mode == 'card' ? 'tf.cardNo' : 'tf.accNo'), _acc,
            keyboard: TextInputType.number,
            icon: _mode == 'card' ? Icons.credit_card : Icons.numbers,
            maxLength: 19),
        if (_looking)
          const Padding(
              padding: EdgeInsets.only(bottom: 10),
              child: LinearProgressIndicator()),
        Note(_lookErr),
        if (l != null)
          Container(
            margin: const EdgeInsets.only(bottom: 14),
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
                color: C.okPale, borderRadius: BorderRadius.circular(12)),
            child: Row(children: [
              BankLogo(l['bank_code'] as String, l['bank_logo'] as String?,
                  size: 34),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(l['holder_name'] as String,
                          style: const TextStyle(
                              fontWeight: FontWeight.w800, color: C.text)),
                      Text(l['bank_name'] as String,
                          style: const TextStyle(color: C.muted, fontSize: 12)),
                    ]),
              ),
              const Icon(Icons.verified, color: C.ok),
            ]),
          ),
        Text(tr(context, 'tf.amount'),
            style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w600)),
        const SizedBox(height: 6),
        TextField(
          controller: _amt,
          keyboardType: TextInputType.number,
          inputFormatters: [MoneyFormatter()],
          onChanged: (_) => setState(() {}),
          style: const TextStyle(fontSize: 20, fontWeight: FontWeight.w700),
          decoration: InputDecoration(
              suffixText: '₫',
              hintText: '0',
              errorText: amtErr.isEmpty ? null : amtErr),
        ),
        const SizedBox(height: 8),
        Wrap(spacing: 8, runSpacing: 6, children: [
          for (final n in const [
            100000,
            200000,
            500000,
            1000000,
            2000000,
            5000000
          ])
            ActionChip(
              label: Text(numText(n)),
              onPressed: () => setState(() => _amt.text = numText(n)),
            ),
        ]),
        if (_needFace && amtErr.isEmpty)
          Padding(
              padding: const EdgeInsets.only(top: 10),
              child: Note(tr(context, 'tf.faceNeed'), kind: 'info')),
        const SizedBox(height: 12),
        Field(tr(context, 'tf.note'), _note,
            maxLength: 140, hint: tr(context, 'tf.notePh')),
        if (l != null && l['saved'] != true && l['card'] != true) ...[
          CheckboxListTile(
            contentPadding: EdgeInsets.zero,
            value: _save,
            onChanged: (v) => setState(() => _save = v == true),
            title: Text(tr(context, 'tf.save'),
                style: const TextStyle(fontSize: 14)),
            controlAffinity: ListTileControlAffinity.leading,
          ),
          if (_save) Field(tr(context, 'tf.nick'), _nick, maxLength: 40),
        ],
        const SizedBox(height: 6),
        Btn(tr(context, 'f.next'),
            busy: _busy, onTap: canNext ? _create : null),
      ]),
      if (_bens.isNotEmpty)
        Panel(title: tr(context, 'tf.bens'), children: [
          for (final b in _bens.take(8).cast<Map<String, dynamic>>())
            ListTile(
              contentPadding: EdgeInsets.zero,
              leading: BankLogo(b['bank_code'] as String, null, size: 38),
              title: Text(
                  (b['nickname'] as String?)?.isNotEmpty == true
                      ? b['nickname'] as String
                      : b['holder_name'] as String,
                  style: const TextStyle(fontWeight: FontWeight.w700)),
              subtitle: Text('${b['bank_name']} · ${b['account_no']}',
                  style: const TextStyle(fontSize: 12)),
              onTap: () {
                setState(() {
                  _mode = 'acc';
                  _bank = b['bank_code'] as String;
                });
                _acc.text = b['account_no'] as String;
              },
            ),
        ]),
    ];
  }

  // ---------- Bước 2 ----------
  List<Widget> _verify() {
    final t = _t;
    final next = _tr!['next'] as String? ?? '';
    final risk = _tr!['risk'] as Map<String, dynamic>?;
    return [
      Panel(children: [
        Center(
            child: Text(tr(context, 'tf.amount'),
                style: const TextStyle(color: C.muted, fontSize: 13))),
        Center(
            child: Text(money(t['amount'] as num),
                style: const TextStyle(
                    color: C.primary,
                    fontSize: 28,
                    fontWeight: FontWeight.w800))),
        const SizedBox(height: 10),
        InfoTable([
          (tr(context, 'tf.to'), t['to_name'] as String),
          (tr(context, 'tf.bank'), t['bank_name'] as String),
          (tr(context, 'tf.accNo'), t['to_account_no'] as String),
          (tr(context, 'tf.note'), (t['note'] as String?) ?? ''),
          (tr(context, 'tf.fee'), tr(context, 'tf.free')),
        ]),
      ]),
      if (_expired) ...[
        Note(tr(context, 'tf.expired'), kind: 'warn'),
        Btn(tr(context, 'f.back'), onTap: _reset),
      ] else ...[
        if (risk?['action'] == 'FACE')
          Note(tr(context, 'tf.riskFace'), kind: 'warn'),
        Note(_err),
        if (next == 'OTP' && _otp != null)
          Panel(title: tr(context, 'tf.otpTitle'), children: [
            Text('${tr(context, 'tf.otpSub')} ${_otp!['phone']}',
                style: const TextStyle(color: C.muted)),
            const SizedBox(height: 12),
            DevCode(tr(context, 'f.devOtp'), _otp!['dev_otp'] as String?),
            TextField(
              controller: _code,
              keyboardType: TextInputType.number,
              maxLength: 6,
              textAlign: TextAlign.center,
              inputFormatters: [FilteringTextInputFormatter.digitsOnly],
              style: const TextStyle(
                  fontSize: 26, letterSpacing: 12, fontWeight: FontWeight.w700),
              decoration:
                  const InputDecoration(counterText: '', hintText: '------'),
              onChanged: (v) {
                if (v.length == 6) _verifyOtp();
              },
            ),
            Align(
                alignment: Alignment.centerRight,
                child: TextButton(
                    onPressed: _resend, child: Text(tr(context, 'tf.resend')))),
            Btn(tr(context, 'f.confirm'), busy: _busy, onTap: _verifyOtp),
          ]),
        if (next == 'FACE')
          Panel(title: tr(context, 'tf.faceTitle'), children: [
            Text(tr(context, 'tf.faceSub'),
                style: const TextStyle(color: C.muted)),
            const SizedBox(height: 14),
            Btn(tr(context, 'ekyc.face'),
                icon: Icons.face_retouching_natural, busy: _busy, onTap: _face),
          ]),
        if (next == 'PIN')
          Panel(title: tr(context, 'tf.pinTitle'), children: [
            if (t['face_required'] == true)
              Note(tr(context, 'tf.faceOk'), kind: 'ok'),
            if (t['hold'] == true)
              Note(tr(context, 'tf.riskHold'), kind: 'warn'),
            TextField(
              controller: _pin,
              obscureText: true,
              keyboardType: TextInputType.number,
              maxLength: 6,
              textAlign: TextAlign.center,
              inputFormatters: [FilteringTextInputFormatter.digitsOnly],
              style: const TextStyle(
                  fontSize: 26, letterSpacing: 14, fontWeight: FontWeight.w700),
              decoration:
                  const InputDecoration(counterText: '', hintText: '••••••'),
              onChanged: (v) {
                if (v.length == 6) _confirm();
              },
            ),
            const SizedBox(height: 12),
            Btn(tr(context, 'tf.submit'), busy: _busy, onTap: _confirm),
          ]),
        const SizedBox(height: 4),
        Btn(tr(context, 'tf.cancel'), outline: true, onTap: _cancel),
      ],
    ];
  }

  // ---------- Bước 3 ----------
  List<Widget> _result() {
    final t = _t;
    final held = t['status'] == 'HELD';
    final done = t['status'] == 'DONE' || held;
    if (!done) {
      return [
        Note((t['fail_reason'] as String?) ?? tr(context, 'tf.failed')),
        Btn(tr(context, 'tf.new'), onTap: _reset),
      ];
    }
    return [
      if (held) Note(tr(context, 'tf.heldSub'), kind: 'warn'),
      Container(
        decoration: BoxDecoration(boxShadow: [
          BoxShadow(
              color: Colors.black.withValues(alpha: .06),
              blurRadius: 18,
              offset: const Offset(0, 6))
        ]),
        child: RepaintBoundary(key: _rcKey, child: ReceiptCard(t)),
      ),
      const SizedBox(height: 16),
      Row(children: [
        Expanded(
            child: Btn(tr(context, 'tf.share'),
                outline: true,
                icon: Icons.ios_share,
                onTap: () => shareReceipt(_rcKey, t['ref'] as String))),
        const SizedBox(width: 10),
        Expanded(child: Btn(tr(context, 'tf.new'), onTap: _reset)),
      ]),
      if (held) ...[
        const SizedBox(height: 10),
        Btn(tr(context, 'tf.cancelOrder'), outline: true, onTap: _cancel)
      ],
      const SizedBox(height: 10),
      TextButton(
          onPressed: () => Navigator.of(context).maybePop(),
          child: Text(tr(context, 'tf.home'))),
    ];
  }
}

// Widget _Steps: thanh 3 bước Nhập thông tin · Xác thực · Hoàn tất
class _Steps extends StatelessWidget {
  final int step;
  const _Steps(this.step);
  @override
  Widget build(BuildContext context) {
    final names = [
      tr(context, 'tf.s1'),
      tr(context, 'tf.s2'),
      tr(context, 'tf.s3')
    ];
    return Row(children: [
      for (var i = 0; i < 3; i++) ...[
        CircleAvatar(
          radius: 13,
          backgroundColor: i <= step ? C.primary : C.line,
          child: i < step
              ? const Icon(Icons.check, size: 15, color: Colors.white)
              : Text('${i + 1}',
                  style: TextStyle(
                      fontSize: 12,
                      color: i <= step ? Colors.white : C.muted,
                      fontWeight: FontWeight.w700)),
        ),
        const SizedBox(width: 6),
        Flexible(
            child: Text(names[i],
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: i == step ? FontWeight.w700 : FontWeight.w500,
                    color: i <= step ? C.text : C.muted))),
        if (i < 2)
          Expanded(
              child: Container(
                  height: 1.4,
                  margin: const EdgeInsets.symmetric(horizontal: 6),
                  color: i < step ? C.primary : C.line)),
      ],
    ]);
  }
}
