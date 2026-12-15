// U-15 Người thụ hưởng trên app (giống web): xem danh sách, thêm, đổi tên gợi nhớ, xóa, bấm để chuyển tiền.
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../core/session/auth.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../../core/widgets/kit.dart';
import 'bank_picker.dart';
import 'transfer_screen.dart';

class BeneficiariesScreen extends StatefulWidget {
  const BeneficiariesScreen({super.key});
  @override
  State<BeneficiariesScreen> createState() => _BeneficiariesScreenState();
}

class _BeneficiariesScreenState extends State<BeneficiariesScreen> {
  List<dynamic>? _items;
  int _max = 50;
  String _q = '';
  String _err = '';
  List<dynamic> _banks = [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  Auth get _auth => context.read<Auth>();

  // Hàm _load: tải danh sách người thụ hưởng và ngân hàng
  Future<void> _load() async {
    try {
      final r = await _auth.call('/customer/beneficiaries');
      if (_banks.isEmpty)
        _banks =
            ((await _auth.call('/customer/banks'))['items'] as List?) ?? [];
      if (mounted)
        setState(() {
          _items = (r['items'] as List?) ?? [];
          _max = (r['max'] as num?)?.toInt() ?? 50;
          _err = '';
        });
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  String? _logo(String code) {
    for (final b in _banks) {
      if ((b as Map)['code'] == code) return b['logo'] as String?;
    }
    return null;
  }

  // Hàm _add: hộp thêm người thụ hưởng (chọn ngân hàng, số tài khoản, tên gợi nhớ)
  Future<void> _add() async {
    final ok = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      backgroundColor: Colors.white,
      shape: const RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(top: Radius.circular(22))),
      builder: (_) => _AddSheet(banks: _banks),
    );
    if (ok == true) {
      _load();
      if (mounted) toast(context, trr(context, 'ben.added'));
    }
  }

  // Hàm _rename: đổi tên gợi nhớ
  Future<void> _rename(Map<String, dynamic> b) async {
    final c = TextEditingController(text: (b['nickname'] as String?) ?? '');
    final v = await showDialog<String>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(tr(ctx, 'ben.rename')),
        content: TextField(
            controller: c,
            maxLength: 40,
            autofocus: true,
            decoration: InputDecoration(hintText: tr(ctx, 'tf.nick'))),
        actions: [
          TextButton(
              onPressed: () => Navigator.of(ctx).pop(),
              child: Text(tr(ctx, 'k.cancel'))),
          FilledButton(
              style: FilledButton.styleFrom(minimumSize: const Size(80, 44)),
              onPressed: () => Navigator.of(ctx).pop(c.text.trim()),
              child: Text(tr(ctx, 'k.save'))),
        ],
      ),
    );
    if (v == null) return;
    try {
      await _auth.call('/customer/beneficiaries/${b['id']}',
          method: 'PUT', body: {'nickname': v});
      _load();
    } catch (e) {
      if (mounted) toast(context, errText(context, e), ok: false);
    }
  }

  // Hàm _delete: xóa người thụ hưởng (hỏi lại trước)
  Future<void> _delete(Map<String, dynamic> b) async {
    if (!await confirmBox(context, trr(context, 'ben.delTitle'),
        '${b['holder_name']} · ${b['account_no']}',
        ok: trr(context, 'k.delete'), danger: true)) return;
    try {
      await _auth.call('/customer/beneficiaries/${b['id']}', method: 'DELETE');
      _load();
    } catch (e) {
      if (mounted) toast(context, errText(context, e), ok: false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final q = plain(_q.trim());
    final list = (_items ?? [])
        .cast<Map<String, dynamic>>()
        .where((b) =>
            q.isEmpty ||
            plain('${b['holder_name']} ${b['nickname'] ?? ''} ${b['account_no']} ${b['bank_name']}')
                .contains(q))
        .toList();
    return Scaffold(
      appBar: AppBar(
          title: Text(tr(context, 'ben.title'),
              style: const TextStyle(fontWeight: FontWeight.w700))),
      floatingActionButton: FloatingActionButton.extended(
        heroTag: 'ben-add',
        onPressed: (_items?.length ?? 0) >= _max ? null : _add,
        backgroundColor: C.primary,
        foregroundColor: Colors.white,
        icon: const Icon(Icons.person_add_alt_1),
        label: Text(tr(context, 'ben.add')),
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 110),
            children: [
              Note(_err),
              TextField(
                  onChanged: (v) => setState(() => _q = v),
                  decoration: InputDecoration(
                      prefixIcon: const Icon(Icons.search, color: C.muted),
                      hintText: tr(context, 'ben.search'))),
              const SizedBox(height: 6),
              Text('${_items?.length ?? 0}/$_max',
                  style: const TextStyle(color: C.muted, fontSize: 12)),
              const SizedBox(height: 8),
              if (_items == null)
                const Loading()
              else if (list.isEmpty)
                Empty(tr(context, 'ben.none'), icon: Icons.people_outline)
              else
                Panel(
                    padding: const EdgeInsets.symmetric(vertical: 4),
                    children: [
                      for (final b in list)
                        ListTile(
                          leading: BankLogo(b['bank_code'] as String,
                              _logo(b['bank_code'] as String),
                              size: 40),
                          title: Text(
                              (b['nickname'] as String?)?.isNotEmpty == true
                                  ? b['nickname'] as String
                                  : b['holder_name'] as String,
                              style:
                                  const TextStyle(fontWeight: FontWeight.w700)),
                          subtitle: Text(
                              '${b['holder_name']}\n${b['bank_name']} · ${b['account_no']}',
                              style: const TextStyle(fontSize: 12)),
                          isThreeLine: true,
                          onTap: () => Navigator.of(context).push(
                              MaterialPageRoute(
                                  builder: (_) => TransferScreen(
                                      bankCode: b['bank_code'] as String,
                                      accountNo: b['account_no'] as String))),
                          trailing: PopupMenuButton<String>(
                            onSelected: (v) =>
                                v == 'edit' ? _rename(b) : _delete(b),
                            itemBuilder: (ctx) => [
                              PopupMenuItem(
                                  value: 'edit',
                                  child: Text(tr(ctx, 'ben.rename'))),
                              PopupMenuItem(
                                  value: 'del',
                                  child: Text(tr(ctx, 'k.delete'),
                                      style: const TextStyle(color: C.bad))),
                            ],
                          ),
                        ),
                    ]),
            ]),
      ),
    );
  }
}

// Widget _AddSheet: hộp thêm người thụ hưởng
class _AddSheet extends StatefulWidget {
  final List<dynamic> banks;
  const _AddSheet({required this.banks});
  @override
  State<_AddSheet> createState() => _AddSheetState();
}

class _AddSheetState extends State<_AddSheet> {
  String _bank = 'DAIVI';
  final _acc = TextEditingController();
  final _nick = TextEditingController();
  String _err = '';
  bool _busy = false;

  // Hàm _go: gửi lên backend (backend tự tra tên chủ tài khoản)
  Future<void> _go() async {
    if (_acc.text.trim().isEmpty) {
      setState(() => _err = trr(context, 'f.required'));
      return;
    }
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await context
          .read<Auth>()
          .call('/customer/beneficiaries', method: 'POST', body: {
        'bank_code': _bank,
        'account_no': _acc.text.replaceAll(' ', ''),
        'nickname': _nick.text.trim()
      });
      if (mounted) Navigator.of(context).pop(true);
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
    Map<String, dynamic>? bank;
    for (final b in widget.banks) {
      if ((b as Map)['code'] == _bank) bank = b as Map<String, dynamic>;
    }
    return Padding(
      padding: EdgeInsets.fromLTRB(
          20, 18, 20, 20 + MediaQuery.of(context).viewInsets.bottom),
      child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(tr(context, 'ben.add'),
                style:
                    const TextStyle(fontSize: 19, fontWeight: FontWeight.w700)),
            const SizedBox(height: 14),
            Note(_err),
            InkWell(
              onTap: () async {
                final b = await pickBank(context, widget.banks, _bank);
                if (b != null) setState(() => _bank = b['code'] as String);
              },
              child: Container(
                padding: const EdgeInsets.all(10),
                margin: const EdgeInsets.only(bottom: 14),
                decoration: BoxDecoration(
                    borderRadius: BorderRadius.circular(12),
                    border: Border.all(color: C.line)),
                child: Row(children: [
                  BankLogo(_bank, bank?['logo'] as String?, size: 34),
                  const SizedBox(width: 10),
                  Expanded(
                      child: Text((bank?['short_name'] ?? _bank).toString(),
                          style: const TextStyle(fontWeight: FontWeight.w700))),
                  const Icon(Icons.expand_more, color: C.muted),
                ]),
              ),
            ),
            Field(tr(context, 'tf.accNo'), _acc,
                keyboard: TextInputType.number,
                icon: Icons.numbers,
                maxLength: 19),
            Field(tr(context, 'tf.nick'), _nick, maxLength: 40),
            Btn(tr(context, 'k.save'), busy: _busy, onTap: _go),
          ]),
    );
  }
}
