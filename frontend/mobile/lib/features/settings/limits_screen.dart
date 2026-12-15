// U-36 Hạn mức chuyển tiền và U-23 hạn mức thẻ trên app (giống trang /limits của web).
// Tăng hạn mức thì quét khuôn mặt ngay trên điện thoại rồi nhập PIN; giảm thì chỉ cần PIN.
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../core/session/auth.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../../core/widgets/kit.dart';

class LimitsScreen extends StatefulWidget {
  const LimitsScreen({super.key});
  @override
  State<LimitsScreen> createState() => _LimitsScreenState();
}

class _LimitsScreenState extends State<LimitsScreen> {
  Map<String, dynamic>? _s; // dữ liệu /customer/settings
  List<dynamic> _cards = [];
  String _err = '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final s = await context.read<Auth>().call('/customer/settings');
      final c =
          await context.read<Auth>().call('/customer/settings/card-limits');
      if (mounted)
        setState(() {
          _s = s;
          _cards = (c['items'] as List?) ?? [];
          _err = '';
        });
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final s = _s;
    return Scaffold(
      appBar: AppBar(
          title: Text(tr(context, 'lim.title'),
              style: const TextStyle(fontWeight: FontWeight.w700))),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 96),
            children: [
              Note(_err),
              if (s == null)
                const Loading()
              else ...[
                _TransferLimits(
                    key: ValueKey('t${s['limits']}'), s: s, onSaved: _load),
                for (final c in _cards.cast<Map<String, dynamic>>())
                  _CardLimits(
                      key: ValueKey(
                          'c${c['id']}${c['daily_limit']}${c['atm_limit']}'),
                      c: c,
                      hasPin: (s['security'] as Map)['has_pin'] == true,
                      onSaved: _load),
              ],
            ]),
      ),
    );
  }
}

/// Hàm _faceThenPin: tăng hạn mức thì tạo phiếu khuôn mặt (POST url) và quét trên app, rồi hỏi PIN và gửi PUT.
/// Trả về true khi lưu xong.
Future<bool> _faceThenPin(BuildContext context,
    {required bool raise,
    required String faceUrl,
    required Map<String, dynamic> faceBody,
    required bool hasPin,
    required Future<void> Function(int? faceId, String secret) save}) async {
  final auth = context.read<Auth>();
  int? faceId;
  if (raise) {
    final r = await auth.call(faceUrl, method: 'POST', body: faceBody);
    if (!context.mounted) return false;
    final ok = await runFace(context, r['qr'] as String);
    if (!ok || !context.mounted) return false;
    faceId = (r['check_id'] as num).toInt();
  }
  return askSecret(context,
      hasPin: hasPin, submit: (secret) => save(faceId, secret));
}

// Widget _TransferLimits: hạn mức chuyển tiền mỗi lần / mỗi ngày
class _TransferLimits extends StatefulWidget {
  final Map<String, dynamic> s;
  final VoidCallback onSaved;
  const _TransferLimits({super.key, required this.s, required this.onSaved});
  @override
  State<_TransferLimits> createState() => _TransferLimitsState();
}

class _TransferLimitsState extends State<_TransferLimits> {
  late final Map<String, dynamic> L =
      widget.s['limits'] as Map<String, dynamic>;
  late final _tx = TextEditingController(text: numText(L['per_tx'] as num));
  late final _day = TextEditingController(text: numText(L['per_day'] as num));
  String _err = '';
  bool _busy = false;

  Future<void> _save() async {
    final tx = digits(_tx.text), day = digits(_day.text);
    final raise = tx > (L['per_tx'] as num) || day > (L['per_day'] as num);
    final hasPin = (widget.s['security'] as Map)['has_pin'] == true;
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final ok = await _faceThenPin(context,
          raise: raise,
          faceUrl: '/customer/settings/limits/face',
          faceBody: {'per_tx': tx, 'per_day': day},
          hasPin: hasPin,
          save: (faceId, secret) => context
                  .read<Auth>()
                  .call('/customer/settings/limits', method: 'PUT', body: {
                'per_tx': tx,
                'per_day': day,
                if (faceId != null) 'face_check_id': faceId,
                if (hasPin) 'pin': secret else 'password': secret,
              }));
      if (ok && mounted) {
        toast(context, trr(context, 'lim.done'));
        widget.onSaved();
      }
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    return Panel(title: tr(context, 'lim.transfer'), children: [
      Note(_err),
      _MoneyField(tr(context, 'lim.perTx'), _tx,
          '${tr(context, 'lim.max')} ${money(L['max_per_tx'] as num)}'),
      _MoneyField(tr(context, 'lim.perDay'), _day,
          '${tr(context, 'lim.max')} ${money(L['max_per_day'] as num)}'),
      Note(tr(context, 'lim.hint'), kind: 'info'),
      Btn(tr(context, 'k.save'), busy: _busy, onTap: _save),
    ]);
  }
}

// Widget _CardLimits: hạn mức một thẻ (chi tiêu mỗi ngày, rút ATM mỗi ngày)
class _CardLimits extends StatefulWidget {
  final Map<String, dynamic> c;
  final bool hasPin;
  final VoidCallback onSaved;
  const _CardLimits(
      {super.key,
      required this.c,
      required this.hasPin,
      required this.onSaved});
  @override
  State<_CardLimits> createState() => _CardLimitsState();
}

class _CardLimitsState extends State<_CardLimits> {
  Map<String, dynamic> get c => widget.c;
  late final _spend =
      TextEditingController(text: numText(c['daily_limit'] as num));
  late final _atm = TextEditingController(text: numText(c['atm_limit'] as num));
  String _err = '';
  bool _busy = false;

  Future<void> _save() async {
    final spend = digits(_spend.text);
    final atm = (c['atm_max'] as num) > 0 ? digits(_atm.text) : 0;
    if (spend % 100000 != 0 || atm % 100000 != 0) {
      setState(() => _err = trr(context, 'lim.step'));
      return;
    }
    final raise =
        spend > (c['daily_limit'] as num) || atm > (c['atm_limit'] as num);
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final ok = await _faceThenPin(context,
          raise: raise,
          faceUrl: '/customer/settings/card-limits/${c['id']}/face',
          faceBody: {'daily_limit': spend, 'atm_limit': atm},
          hasPin: widget.hasPin,
          save: (faceId, secret) => context.read<Auth>().call(
                  '/customer/settings/card-limits/${c['id']}',
                  method: 'PUT',
                  body: {
                    'daily_limit': spend,
                    'atm_limit': atm,
                    if (faceId != null) 'face_check_id': faceId,
                    if (widget.hasPin) 'pin': secret else 'password': secret,
                  }));
      if (ok && mounted) {
        toast(context, trr(context, 'lim.done'));
        widget.onSaved();
      }
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final active = c['status'] == 'ACTIVE';
    final kind = c['product'] == 'CREDIT'
        ? tr(context, 'lim.credit')
        : (c['physical'] == true
            ? tr(context, 'lim.debit')
            : tr(context, 'lim.digital'));
    return Panel(title: '$kind •••• ${c['last4']}', children: [
      if (!active) Note(tr(context, 'lim.inactive'), kind: 'warn'),
      Note(_err),
      _MoneyField(tr(context, 'lim.spend'), _spend,
          '${tr(context, 'lim.max')} ${money(c['daily_max'] as num)}',
          enabled: active),
      if ((c['atm_max'] as num) > 0)
        _MoneyField(tr(context, 'lim.atm'), _atm,
            '${tr(context, 'lim.max')} ${money(c['atm_max'] as num)}',
            enabled: active),
      Btn(tr(context, 'k.save'), busy: _busy, onTap: active ? _save : null),
    ]);
  }
}

// Widget _MoneyField: ô nhập số tiền có dòng gợi ý mức tối đa
class _MoneyField extends StatelessWidget {
  final String label;
  final TextEditingController c;
  final String hint;
  final bool enabled;
  const _MoneyField(this.label, this.c, this.hint, {this.enabled = true});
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
            enabled: enabled,
            keyboardType: TextInputType.number,
            inputFormatters: [MoneyFormatter()],
            decoration: InputDecoration(suffixText: '₫', helperText: hint),
          ),
        ]),
      );
}
