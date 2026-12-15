// U-31 Hỗ trợ / khiếu nại trên app (giống web): danh sách phiếu (Tất cả · Đang xử lý · Đã đóng), gửi phiếu mới
// (tra soát giao dịch chọn giao dịch gần đây), xem trao đổi với nhân viên, trả lời, chấm sao khi phiếu đã đóng.
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../core/session/auth.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../../core/widgets/kit.dart';

const _cats = ['INQUIRY', 'CARD', 'ACCOUNT', 'APP', 'SERVICE', 'OTHER'];

// Hàm _stColor: màu nhãn trạng thái phiếu
Color _stColor(String s) => switch (s) {
      'RESOLVED' => C.ok,
      'WAITING_CUSTOMER' => C.warn,
      'OPEN' => C.primary,
      _ => C.muted
    };

class SupportScreen extends StatefulWidget {
  const SupportScreen({super.key});
  @override
  State<SupportScreen> createState() => _SupportScreenState();
}

class _SupportScreenState extends State<SupportScreen> {
  String _tab = '';
  List<dynamic>? _items;
  String _err = '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  // Hàm _load: tải danh sách phiếu theo tab
  Future<void> _load() async {
    try {
      final r = await context
          .read<Auth>()
          .call('/customer/tickets?status=$_tab&page=1&size=30');
      if (mounted)
        setState(() {
          _items = (r['items'] as List?) ?? [];
          _err = '';
        });
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  // Hàm _open: mở màn khác rồi tải lại danh sách khi quay về
  Future<void> _open(Widget w) async {
    await Navigator.of(context).push(MaterialPageRoute(builder: (_) => w));
    _load();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
          title: Text(tr(context, 'cs.title'),
              style: const TextStyle(fontWeight: FontWeight.w700))),
      floatingActionButton: FloatingActionButton.extended(
        heroTag: 'cs-new',
        onPressed: () => _open(const NewTicketScreen()),
        backgroundColor: C.primary,
        foregroundColor: Colors.white,
        icon: const Icon(Icons.edit_outlined),
        label: Text(tr(context, 'cs.new')),
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 110),
            children: [
              Seg(
                items: [
                  ('', tr(context, 'cs.all')),
                  ('ACTIVE', tr(context, 'cs.active')),
                  ('RESOLVED', tr(context, 'cs.closed'))
                ],
                value: _tab,
                onChanged: (v) {
                  setState(() {
                    _tab = v;
                    _items = null;
                  });
                  _load();
                },
              ),
              const SizedBox(height: 12),
              Note(_err),
              if (_items == null)
                const Loading()
              else if (_items!.isEmpty)
                Empty(tr(context, 'cs.none'), icon: Icons.support_agent)
              else
                Panel(
                    padding: const EdgeInsets.symmetric(vertical: 4),
                    children: [
                      for (final t in _items!.cast<Map<String, dynamic>>())
                        ListTile(
                          onTap: () =>
                              _open(TicketScreen(id: (t['id'] as num).toInt())),
                          leading: CircleAvatar(
                              backgroundColor: C.pale,
                              child: Icon(
                                  t['category'] == 'INQUIRY'
                                      ? Icons.search
                                      : Icons.chat_bubble_outline,
                                  color: C.primary,
                                  size: 20)),
                          title: Text(t['subject'] as String,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: TextStyle(
                                  fontWeight: t['unread'] == true
                                      ? FontWeight.w800
                                      : FontWeight.w600)),
                          subtitle: Text(
                              '${t['code']} · ${tr(context, 'cs.cat.${t['category']}')} · ${dmy(t['updated_at'] as String)}',
                              style: const TextStyle(fontSize: 12)),
                          trailing: _Tag(tr(context, 'cs.st.${t['status']}'),
                              _stColor(t['status'] as String)),
                        ),
                    ]),
            ]),
      ),
    );
  }
}

// Widget _Tag: nhãn trạng thái nhỏ
class _Tag extends StatelessWidget {
  final String text;
  final Color color;
  const _Tag(this.text, this.color);
  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
        decoration: BoxDecoration(
            color: color.withValues(alpha: .12),
            borderRadius: BorderRadius.circular(20)),
        child: Text(text,
            style: TextStyle(
                color: color, fontSize: 11.5, fontWeight: FontWeight.w700)),
      );
}

/// Màn NewTicketScreen: gửi yêu cầu hỗ trợ mới (category, ref điền sẵn khi khiếu nại từ Lịch sử giao dịch)
class NewTicketScreen extends StatefulWidget {
  final String category;
  final String? ref;
  const NewTicketScreen({super.key, this.category = 'INQUIRY', this.ref});
  @override
  State<NewTicketScreen> createState() => _NewTicketScreenState();
}

class _NewTicketScreenState extends State<NewTicketScreen> {
  late String _cat = widget.category;
  late String _ref = widget.ref ?? '';
  final _subject = TextEditingController();
  final _body = TextEditingController();
  List<dynamic> _txs = [];
  String _err = '';
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    context
        .read<Auth>()
        .call('/customer/tickets/recent-transactions')
        .then((r) {
      if (mounted) setState(() => _txs = (r['items'] as List?) ?? []);
    }).catchError((_) {});
  }

  // Hàm _send: gửi phiếu
  Future<void> _send() async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      final r = await context
          .read<Auth>()
          .call('/customer/tickets', method: 'POST', body: {
        'category': _cat,
        'subject': _subject.text.trim(),
        'transaction_ref': _cat == 'INQUIRY' ? _ref : '',
        'body': _body.text.trim(),
        'image': '',
      });
      if (!mounted) return;
      toast(context, (r['message'] as String?) ?? trr(context, 'cs.sent'));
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
    return StepPage(
        title: tr(context, 'cs.new'),
        onBack: () => Navigator.of(context).pop(),
        children: [
          Note(_err),
          Text(tr(context, 'cs.cat'),
              style:
                  const TextStyle(fontSize: 13, fontWeight: FontWeight.w600)),
          const SizedBox(height: 6),
          Wrap(spacing: 8, runSpacing: 6, children: [
            for (final c in _cats)
              ChoiceChip(
                label: Text(tr(context, 'cs.cat.$c')),
                selected: _cat == c,
                showCheckmark: false,
                selectedColor: C.primary,
                labelStyle: TextStyle(
                    color: _cat == c ? Colors.white : C.text,
                    fontWeight: FontWeight.w600),
                onSelected: (_) => setState(() => _cat = c),
              ),
          ]),
          const SizedBox(height: 14),
          if (_cat == 'INQUIRY') ...[
            Text(tr(context, 'cs.pickTx'),
                style:
                    const TextStyle(fontSize: 13, fontWeight: FontWeight.w600)),
            const SizedBox(height: 6),
            Container(
              margin: const EdgeInsets.only(bottom: 14),
              decoration: BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.circular(14),
                  border: Border.all(color: C.line)),
              child: Column(children: [
                if (_txs.isEmpty)
                  Padding(
                      padding: const EdgeInsets.all(14),
                      child:
                          Text(_ref.isEmpty ? tr(context, 'hi.none') : _ref)),
                for (final t in _txs.take(8).cast<Map<String, dynamic>>())
                  RadioListTile<String>(
                    value: t['ref'] as String,
                    groupValue: _ref,
                    onChanged: (v) => setState(() => _ref = v ?? ''),
                    title: Text(
                        '${t['direction'] == 'CREDIT' ? '+' : '−'}${money(t['amount'] as num)}',
                        style: const TextStyle(
                            fontWeight: FontWeight.w700, fontSize: 14)),
                    subtitle: Text(
                        '${dmyHm(t['created_at'] as String)} · ${t['description'] ?? ''}',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(fontSize: 12)),
                  ),
              ]),
            ),
          ],
          Field(tr(context, 'cs.subject'), _subject, maxLength: 120),
          Text(tr(context, 'cs.body'),
              style:
                  const TextStyle(fontSize: 13, fontWeight: FontWeight.w600)),
          const SizedBox(height: 6),
          TextField(
              controller: _body,
              maxLines: 6,
              maxLength: 2000,
              decoration: InputDecoration(hintText: tr(context, 'cs.bodyPh'))),
          const SizedBox(height: 10),
          Btn(tr(context, 'cs.send'), busy: _busy, onTap: _send),
        ]);
  }
}

/// Màn TicketScreen: chi tiết một phiếu, trao đổi, trả lời, chấm sao
class TicketScreen extends StatefulWidget {
  final int id;
  const TicketScreen({super.key, required this.id});
  @override
  State<TicketScreen> createState() => _TicketScreenState();
}

class _TicketScreenState extends State<TicketScreen> {
  Map<String, dynamic>? _v;
  String _err = '';
  final _reply = TextEditingController();
  final _note = TextEditingController();
  int _stars = 0;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r =
          await context.read<Auth>().call('/customer/tickets/${widget.id}');
      if (mounted)
        setState(() {
          _v = r;
          _err = '';
        });
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  // Hàm _send: gửi trả lời
  Future<void> _send() async {
    if (_reply.text.trim().isEmpty) return;
    setState(() => _busy = true);
    try {
      await context.read<Auth>().call('/customer/tickets/${widget.id}/reply',
          method: 'POST', body: {'body': _reply.text.trim(), 'image': ''});
      _reply.clear();
      await _load();
    } catch (e) {
      if (mounted) toast(context, errText(context, e), ok: false);
    }
    if (mounted) setState(() => _busy = false);
  }

  // Hàm _rate: chấm sao phiếu đã đóng
  Future<void> _rate() async {
    if (_stars == 0) return;
    setState(() => _busy = true);
    try {
      await context.read<Auth>().call('/customer/tickets/${widget.id}/rating',
          method: 'POST', body: {'rating': _stars, 'note': _note.text.trim()});
      await _load();
      if (mounted) toast(context, trr(context, 'cs.thanks'));
    } catch (e) {
      if (mounted) toast(context, errText(context, e), ok: false);
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final t = (_v?['ticket'] as Map<String, dynamic>?) ?? <String, dynamic>{};
    final msgs = (_v?['messages'] as List?) ?? [];
    final closed = t['status'] == 'RESOLVED';
    return Scaffold(
      appBar: AppBar(
          title: Text((t['code'] as String?) ?? '',
              style: const TextStyle(fontWeight: FontWeight.w700))),
      body: _v == null
          ? (_err.isEmpty
              ? const Loading()
              : Padding(padding: const EdgeInsets.all(16), child: Note(_err)))
          : ListView(
              padding: const EdgeInsets.fromLTRB(16, 4, 16, 40),
              children: [
                  Panel(children: [
                    Row(children: [
                      Expanded(
                          child: Text(t['subject'] as String,
                              style: const TextStyle(
                                  fontSize: 17, fontWeight: FontWeight.w700))),
                      _Tag(tr(context, 'cs.st.${t['status']}'),
                          _stColor(t['status'] as String)),
                    ]),
                    const SizedBox(height: 6),
                    Text(
                        '${tr(context, 'cs.cat.${t['category']}')}${t['transaction_ref'] != null ? ' · ${t['transaction_ref']}' : ''}',
                        style: const TextStyle(color: C.muted, fontSize: 12.5)),
                    if (!closed)
                      Text(
                          '${tr(context, 'cs.due')} ${dmyHm(t['due_at'] as String)}',
                          style:
                              const TextStyle(color: C.muted, fontSize: 12.5)),
                    if (t['result'] != null)
                      Padding(
                          padding: const EdgeInsets.only(top: 8),
                          child: Note(tr(context, 'cs.res.${t['result']}'),
                              kind: 'ok')),
                  ]),
                  for (final m in msgs.cast<Map<String, dynamic>>())
                    Align(
                      alignment: m['author'] == 'CUSTOMER'
                          ? Alignment.centerRight
                          : Alignment.centerLeft,
                      child: Container(
                        constraints: BoxConstraints(
                            maxWidth: MediaQuery.of(context).size.width * .8),
                        margin: const EdgeInsets.only(bottom: 10),
                        padding: const EdgeInsets.all(12),
                        decoration: BoxDecoration(
                            color: m['author'] == 'CUSTOMER'
                                ? C.pale
                                : Colors.white,
                            borderRadius: BorderRadius.circular(14),
                            border: Border.all(color: C.line)),
                        child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                  m['author'] == 'CUSTOMER'
                                      ? tr(context, 'cs.me')
                                      : (m['staff_name'] as String?) ?? 'DAIVI',
                                  style: const TextStyle(
                                      fontWeight: FontWeight.w700,
                                      fontSize: 12.5,
                                      color: C.primary)),
                              const SizedBox(height: 4),
                              Text(m['body'] as String,
                                  style: const TextStyle(height: 1.4)),
                              const SizedBox(height: 4),
                              Text(dmyHm(m['created_at'] as String),
                                  style: const TextStyle(
                                      color: C.muted, fontSize: 11)),
                            ]),
                      ),
                    ),
                  const SizedBox(height: 6),
                  if (!closed) ...[
                    TextField(
                        controller: _reply,
                        maxLines: 3,
                        decoration: InputDecoration(
                            hintText: tr(context, 'cs.replyPh'))),
                    const SizedBox(height: 10),
                    Btn(tr(context, 'cs.reply'), busy: _busy, onTap: _send),
                  ],
                  if (closed && t['rating'] == null)
                    Panel(title: tr(context, 'cs.rate'), children: [
                      Row(
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            for (var i = 1; i <= 5; i++)
                              IconButton(
                                  onPressed: () => setState(() => _stars = i),
                                  icon: Icon(
                                      i <= _stars
                                          ? Icons.star_rounded
                                          : Icons.star_outline_rounded,
                                      color: const Color(0xFFF5A623),
                                      size: 34)),
                          ]),
                      TextField(
                          controller: _note,
                          decoration: InputDecoration(
                              hintText: tr(context, 'cs.rateNote'))),
                      const SizedBox(height: 10),
                      Btn(tr(context, 'cs.send'),
                          busy: _busy, onTap: _stars == 0 ? null : _rate),
                    ]),
                  if (closed && t['rating'] != null)
                    Center(
                        child: Text(
                            '${tr(context, 'cs.rated')} ${'★' * (t['rating'] as num).toInt()}',
                            style: const TextStyle(
                                color: Color(0xFFF5A623),
                                fontWeight: FontWeight.w700))),
                ]),
    );
  }
}
