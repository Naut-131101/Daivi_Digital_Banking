// U-16 Lịch sử giao dịch và sao kê trên app (giống web): lọc theo tài khoản, khoảng ngày (nút nhanh 7 ngày / 30 ngày / 3 / 6 tháng),
// tiền vào / ra, tìm nội dung; tổng vào / ra; bấm một dòng xem chi tiết và Khiếu nại; tải sao kê PDF hoặc Excel.
import 'dart:async';

import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../core/export/statement.dart';
import '../../core/session/auth.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../../core/widgets/kit.dart';
import '../support/support_screen.dart';

class HistoryScreen extends StatefulWidget {
  const HistoryScreen({super.key});
  @override
  State<HistoryScreen> createState() => _HistoryScreenState();
}

class _HistoryScreenState extends State<HistoryScreen> {
  int _days = 30;
  String _dir = ''; // '' tất cả, CREDIT tiền vào, DEBIT tiền ra
  String _acc = '';
  final _kw = TextEditingController();
  Timer? _deb;
  List<dynamic> _accounts = [];
  final List<dynamic> _items = [];
  int _page = 1;
  int _total = 0;
  num _in = 0, _out = 0;
  bool _loading = false;
  bool _exporting = false;
  String _err = '';

  @override
  void initState() {
    super.initState();
    _reload();
  }

  @override
  void dispose() {
    _deb?.cancel();
    super.dispose();
  }

  String get _from =>
      isoDate(DateTime.now().subtract(Duration(days: _days - 1)));
  String get _to => isoDate(DateTime.now());
  String _qs() =>
      'account_no=$_acc&from=$_from&to=$_to&direction=$_dir&q=${Uri.encodeQueryComponent(_kw.text.trim())}&min=0&max=0';

  // Hàm _reload: đổi bộ lọc thì tải lại từ trang 1
  Future<void> _reload() async {
    _page = 1;
    _items.clear();
    await _more();
  }

  // Hàm _more: tải thêm trang tiếp theo (10 dòng mỗi trang)
  Future<void> _more() async {
    if (_loading) return;
    setState(() {
      _loading = true;
      _err = '';
    });
    try {
      final r = await context
          .read<Auth>()
          .call('/customer/history?${_qs()}&page=$_page&size=10');
      if (!mounted) return;
      setState(() {
        _accounts = (r['accounts'] as List?) ?? _accounts;
        _items.addAll((r['items'] as List?) ?? []);
        _total = (r['total'] as num?)?.toInt() ?? 0;
        _in = (r['total_in'] as num?) ?? 0;
        _out = (r['total_out'] as num?) ?? 0;
        _page++;
      });
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
    if (mounted) setState(() => _loading = false);
  }

  // Hàm _labels: chữ dùng trong file sao kê (theo ngôn ngữ đang chọn)
  Map<String, String> _labels() => {
        for (final k in [
          'title',
          'owner',
          'acc',
          'period',
          'opening',
          'closing',
          'inSum',
          'outSum',
          'time',
          'ref',
          'debit',
          'credit',
          'bal',
          'party',
          'desc',
          'total'
        ])
          k: trr(context, 'st.$k'),
      };

  // Hàm _export: tải dữ liệu sao kê rồi tạo file PDF hoặc Excel và mở hộp chia sẻ
  Future<void> _export(bool pdf) async {
    setState(() => _exporting = true);
    try {
      final s = await context
          .read<Auth>()
          .call('/customer/history/statement?${_qs()}');
      if (!mounted) return;
      final L = _labels();
      final name = 'sao-ke-${s['account_no']}-$_to';
      if (pdf) {
        await shareFile(await statementPdf(s, L), '$name.pdf');
      } else {
        await shareFile(statementXlsx(s, L), '$name.xlsx');
      }
    } catch (e) {
      if (mounted) toast(context, errText(context, e), ok: false);
    }
    if (mounted) setState(() => _exporting = false);
  }

  // Hàm _detail: hộp chi tiết một giao dịch, có nút Khiếu nại giao dịch này
  void _detail(Map<String, dynamic> t) {
    final inflow = t['direction'] == 'CREDIT';
    showModalBottomSheet(
      context: context,
      backgroundColor: Colors.white,
      isScrollControlled: true,
      shape: const RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(top: Radius.circular(22))),
      builder: (ctx) => Padding(
        padding: const EdgeInsets.fromLTRB(20, 20, 20, 26),
        child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Center(
                  child: Text(
                      '${inflow ? '+' : '−'}${money(t['amount'] as num)}',
                      style: TextStyle(
                          fontSize: 28,
                          fontWeight: FontWeight.w800,
                          color: inflow ? C.ok : C.text))),
              const SizedBox(height: 14),
              InfoTable([
                (tr(ctx, 'tf.ref'), t['ref'] as String),
                (tr(ctx, 'tf.time'), dmyHm(t['created_at'] as String)),
                (
                  tr(ctx, 'hi.party'),
                  (t['counterparty_name'] as String?) ?? '—'
                ),
                if (t['counterparty_account'] != null)
                  (tr(ctx, 'tf.accNo'), t['counterparty_account'] as String),
                if (t['counterparty_bank'] != null)
                  (tr(ctx, 'tf.bank'), t['counterparty_bank'] as String),
                (tr(ctx, 'tf.note'), (t['description'] as String?) ?? ''),
                (tr(ctx, 'hi.account'), t['account_no'] as String),
                (tr(ctx, 'hi.after'), money(t['balance_after'] as num)),
              ]),
              Btn(tr(ctx, 'hi.complain'),
                  outline: true, icon: Icons.report_gmailerrorred, onTap: () {
                Navigator.of(ctx).pop();
                Navigator.of(context).push(MaterialPageRoute(
                    builder: (_) => NewTicketScreen(
                        category: 'INQUIRY', ref: t['ref'] as String)));
              }),
            ]),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final more = _items.length < _total;
    return Scaffold(
      appBar: AppBar(
        title: Text(tr(context, 'hi.title'),
            style: const TextStyle(fontWeight: FontWeight.w700)),
        actions: [
          if (_exporting)
            const Padding(
                padding: EdgeInsets.all(16),
                child: SizedBox(
                    width: 20,
                    height: 20,
                    child: CircularProgressIndicator(strokeWidth: 2))),
          if (!_exporting)
            PopupMenuButton<bool>(
              icon: const Icon(Icons.file_download_outlined),
              tooltip: tr(context, 'hi.export'),
              onSelected: _export,
              itemBuilder: (ctx) => [
                PopupMenuItem(
                    value: true,
                    child: Row(children: [
                      const Icon(Icons.picture_as_pdf_outlined, color: C.bad),
                      const SizedBox(width: 10),
                      Text(tr(ctx, 'hi.pdf'))
                    ])),
                PopupMenuItem(
                    value: false,
                    child: Row(children: [
                      const Icon(Icons.grid_on, color: C.ok),
                      const SizedBox(width: 10),
                      Text(tr(ctx, 'hi.xlsx'))
                    ])),
              ],
            ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _reload,
        child: NotificationListener<ScrollNotification>(
          onNotification: (n) {
            if (more &&
                !_loading &&
                n.metrics.pixels > n.metrics.maxScrollExtent - 200) _more();
            return false;
          },
          child: ListView(
              padding: const EdgeInsets.fromLTRB(16, 4, 16, 96),
              children: [
                Seg(
                  items: [
                    ('7', tr(context, 'hi.d7')),
                    ('30', tr(context, 'hi.d30')),
                    ('90', tr(context, 'hi.m3')),
                    ('180', tr(context, 'hi.m6'))
                  ],
                  value: '$_days',
                  onChanged: (v) {
                    setState(() => _days = int.parse(v));
                    _reload();
                  },
                ),
                const SizedBox(height: 8),
                Seg(
                  items: [
                    ('', tr(context, 'hi.all')),
                    ('CREDIT', tr(context, 'hi.in')),
                    ('DEBIT', tr(context, 'hi.out'))
                  ],
                  value: _dir,
                  onChanged: (v) {
                    setState(() => _dir = v);
                    _reload();
                  },
                ),
                if (_accounts.length > 1) ...[
                  const SizedBox(height: 8),
                  DropdownButtonFormField<String>(
                    initialValue: _acc,
                    items: [
                      DropdownMenuItem(
                          value: '', child: Text(tr(context, 'hi.allAcc'))),
                      for (final a in _accounts.cast<Map<String, dynamic>>())
                        DropdownMenuItem(
                            value: a['account_no'] as String,
                            child: Text(a['account_no'] as String)),
                    ],
                    onChanged: (v) {
                      setState(() => _acc = v ?? '');
                      _reload();
                    },
                  ),
                ],
                const SizedBox(height: 10),
                TextField(
                  controller: _kw,
                  decoration: InputDecoration(
                      prefixIcon: const Icon(Icons.search, color: C.muted),
                      hintText: tr(context, 'hi.search')),
                  onChanged: (_) {
                    _deb?.cancel();
                    _deb = Timer(const Duration(milliseconds: 450), _reload);
                  },
                ),
                const SizedBox(height: 12),
                Row(children: [
                  Expanded(
                      child: _Sum(
                          tr(context, 'hi.inSum'), '+${money(_in)}', C.ok)),
                  const SizedBox(width: 10),
                  Expanded(
                      child: _Sum(
                          tr(context, 'hi.outSum'), '−${money(_out)}', C.text)),
                ]),
                const SizedBox(height: 12),
                Note(_err),
                Text('$_total ${tr(context, 'hi.count')}',
                    style: const TextStyle(color: C.muted, fontSize: 12.5)),
                const SizedBox(height: 6),
                if (_items.isEmpty && _loading)
                  const Loading()
                else if (_items.isEmpty)
                  Empty(tr(context, 'hi.none'),
                      icon: Icons.receipt_long_outlined)
                else
                  Panel(
                      padding: const EdgeInsets.symmetric(vertical: 4),
                      children: [
                        for (final t in _items.cast<Map<String, dynamic>>())
                          _Row(t, onTap: () => _detail(t)),
                        if (more)
                          const Padding(
                              padding: EdgeInsets.all(12),
                              child:
                                  Center(child: CircularProgressIndicator())),
                      ]),
              ]),
        ),
      ),
    );
  }
}

// Widget _Sum: ô tổng tiền vào / ra
class _Sum extends StatelessWidget {
  final String label, value;
  final Color color;
  const _Sum(this.label, this.value, this.color);
  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
            color: Colors.white,
            borderRadius: BorderRadius.circular(14),
            border: Border.all(color: C.line)),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(label, style: const TextStyle(color: C.muted, fontSize: 12)),
          const SizedBox(height: 3),
          FittedBox(
              child: Text(value,
                  style: TextStyle(
                      color: color,
                      fontWeight: FontWeight.w700,
                      fontSize: 15))),
        ]),
      );
}

// Widget _Row: một dòng giao dịch
class _Row extends StatelessWidget {
  final Map<String, dynamic> t;
  final VoidCallback onTap;
  const _Row(this.t, {required this.onTap});
  @override
  Widget build(BuildContext context) {
    final inflow = t['direction'] == 'CREDIT';
    return ListTile(
      onTap: onTap,
      leading: CircleAvatar(
          backgroundColor: inflow ? C.okPale : C.pale,
          child: Icon(inflow ? Icons.south_west : Icons.north_east,
              color: inflow ? C.ok : C.primary, size: 20)),
      title: Text((t['description'] as String?) ?? '',
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 14)),
      subtitle: Text('${dmyHm(t['created_at'] as String)} · ${t['ref']}',
          style: const TextStyle(fontSize: 11.5)),
      trailing: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            Text('${inflow ? '+' : '−'}${money(t['amount'] as num)}',
                style: TextStyle(
                    fontWeight: FontWeight.w700,
                    color: inflow ? C.ok : C.text)),
            Text(money(t['balance_after'] as num),
                style: const TextStyle(color: C.muted, fontSize: 11)),
          ]),
    );
  }
}
