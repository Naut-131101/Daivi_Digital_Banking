// Trang chủ sau khi đăng nhập: số dư, tài khoản, giao dịch gần đây, lãi suất.
// Đợt 30/11 (U-05): cứ 4 giây hỏi máy chủ có yêu cầu đăng nhập web đang chờ không; có thì hiện hộp Cho phép / Từ chối.
import 'dart:async';

import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import 'package:provider/provider.dart';

import '../../core/network/api.dart';
import '../../core/session/auth.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../notifications/notifications_screen.dart';
import '../payment/scan_screen.dart';
import '../settings/limits_screen.dart';
import '../transfer/beneficiaries_screen.dart';
import '../transfer/my_qr_screen.dart';
import '../transfer/transfer_screen.dart';

// Màn HomeScreen: trang chủ của khách
class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});
  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

// State của HomeScreen: giữ dữ liệu trang chủ và nút ẩn số dư
class _HomeScreenState extends State<HomeScreen> {
  Map<String, dynamic>? _d;
  int _unread = 0; // số thông báo chưa đọc (chấm đỏ trên chuông)
  List<dynamic> _rates = [];
  String _err = '';
  bool _hide = false;
  Timer? _poll; // hẹn giờ hỏi yêu cầu đăng nhập web
  final Set<String> _asked = {}; // yêu cầu đã hiện hộp rồi thì không hiện lại

  @override
  void initState() {
    super.initState();
    _load();
    _poll =
        Timer.periodic(const Duration(seconds: 4), (_) => _checkApprovals());
  }

  @override
  void dispose() {
    _poll?.cancel();
    super.dispose();
  }

  // Hàm _checkApprovals (U-05): có yêu cầu đăng nhập web mới thì hỏi khách
  Future<void> _checkApprovals() async {
    try {
      final r = await context.read<Auth>().call('/customer/login-approvals');
      final items = (r['items'] as List?) ?? [];
      for (final it in items) {
        final a = it as Map<String, dynamic>;
        final id = a['id'] as String;
        if (_asked.contains(id) || !mounted) continue;
        _asked.add(id);
        final allow = await showDialog<bool>(
          context: context,
          barrierDismissible: false,
          builder: (ctx) => AlertDialog(
            title: Text(tr(ctx, 'ap.title')),
            content: Text(
                '${tr(ctx, 'ap.sub')}\n\n${a['browser']}${a['ip'] != null ? ' · IP ${a['ip']}' : ''}'),
            actions: [
              TextButton(
                  onPressed: () => Navigator.of(ctx).pop(false),
                  child: Text(tr(ctx, 'ap.deny'),
                      style: const TextStyle(color: Colors.red))),
              FilledButton(
                  onPressed: () => Navigator.of(ctx).pop(true),
                  child: Text(tr(ctx, 'ap.allow'))),
            ],
          ),
        );
        if (!mounted || allow == null) continue;
        try {
          await context.read<Auth>().call('/customer/login-approvals/$id',
              method: 'POST', body: {'allow': allow});
          if (mounted)
            ScaffoldMessenger.of(context).showSnackBar(SnackBar(
                content:
                    Text(tr(context, allow ? 'ap.allowed' : 'ap.denied'))));
        } catch (e) {
          if (mounted)
            ScaffoldMessenger.of(context)
                .showSnackBar(SnackBar(content: Text(errText(context, e))));
        }
      }
    } catch (_) {
      // lỗi mạng thì bỏ qua, 4 giây sau hỏi lại
    }
  }

  // Hàm _open: mở màn khác, quay về thì tải lại số dư / thông báo
  Future<void> _open(Widget w) async {
    await Navigator.of(context).push(MaterialPageRoute(builder: (_) => w));
    if (mounted) _load();
  }

  // Hàm _load: tải dữ liệu trang chủ từ backend
  Future<void> _load() async {
    try {
      final d = await context.read<Auth>().call('/customer/home');
      if (mounted)
        setState(() {
          _d = d;
          _err = '';
        });
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
    try {
      final n = await context.read<Auth>().call('/customer/notifications');
      if (mounted)
        setState(() => _unread = (n['unread'] as num?)?.toInt() ?? 0);
    } catch (_) {}
    try {
      final r = await Api.call('/public/rates', method: 'GET');
      if (mounted)
        setState(() => _rates = (r['deposits'] as List)
            .where((x) => [1, 6, 12].contains(x['term_months']))
            .toList());
    } catch (_) {}
  }

  @override
  Widget build(BuildContext context) {
    final auth = context.watch<Auth>();
    final lang = context.watch<L10n>().lang;
    final money = NumberFormat.decimalPattern(lang == 'vi' ? 'vi_VN' : 'en_US');
    // Hàm vnd: hiện số tiền (đang ẩn thì hiện dấu chấm tròn)
    String vnd(num n) => _hide ? '••••••' : '${money.format(n)} ₫';
    final c = (_d?['customer'] ?? auth.customer ?? {}) as Map<String, dynamic>;
    final name = (c['full_name'] as String? ?? '')
        .split(' ')
        .where((w) => w.isNotEmpty)
        .toList();
    final short = name.length >= 2
        ? name
            .sublist(name.length - 2)
            .map((w) => w[0] + w.substring(1).toLowerCase())
            .join(' ')
        : '';
    final accounts = (_d?['accounts'] as List?) ?? [];
    final acc =
        accounts.isEmpty ? null : accounts.first as Map<String, dynamic>;
    final txs = (_d?['transactions'] as List?) ?? [];
    final month = (_d?['month'] as Map?) ?? {};

    return Scaffold(
      appBar: AppBar(
        title: Text('${tr(context, 'home.hello')}, $short',
            style: const TextStyle(fontWeight: FontWeight.w700)),
        actions: [
          IconButton(
            tooltip: tr(context, 'nt.title'),
            onPressed: () => _open(const NotificationsScreen()),
            icon: Badge(
                isLabelVisible: _unread > 0,
                label: Text(_unread > 99 ? '99+' : '$_unread'),
                child: const Icon(Icons.notifications_none)),
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 96),
            children: [
              // chừa chỗ cho nút DAIVI AI
              Note(_err),
              if (auth.firstTxFace)
                Note(tr(context, 'home.faceFirst'), kind: 'info'),
              Container(
                padding: const EdgeInsets.all(20),
                decoration: BoxDecoration(
                    gradient: C.blueGradient,
                    borderRadius: BorderRadius.circular(20)),
                child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(tr(context, 'home.total'),
                          style: const TextStyle(color: Color(0xFFCFE2F5))),
                      const SizedBox(height: 6),
                      Row(children: [
                        Expanded(
                          child: _d == null
                              ? const LinearProgressIndicator(
                                  color: Colors.white,
                                  backgroundColor: Colors.white24)
                              : Text(vnd(_d!['total_balance'] as num),
                                  style: const TextStyle(
                                      color: Colors.white,
                                      fontSize: 30,
                                      fontWeight: FontWeight.w700)),
                        ),
                        IconButton(
                            onPressed: () => setState(() => _hide = !_hide),
                            icon: Icon(
                                _hide ? Icons.visibility : Icons.visibility_off,
                                color: Colors.white)),
                      ]),
                      Text(
                          '${tr(context, 'home.acc')} · ${acc?['account_no'] ?? '…'}',
                          style: const TextStyle(
                              color: Color(0xFFCFE2F5), fontSize: 13)),
                      const SizedBox(height: 16),
                      Row(children: [
                        _Act(Icons.send, tr(context, 'home.transfer'),
                            onTap: () => _open(const TransferScreen())),
                        _Act(Icons.qr_code_scanner, tr(context, 'home.scan'),
                            onTap: () => _open(const ScanScreen())),
                        _Act(Icons.qr_code, tr(context, 'home.myQr'),
                            onTap: () => _open(const MyQrScreen())),
                        _Act(Icons.people_outline, tr(context, 'ben.short'),
                            onTap: () => _open(const BeneficiariesScreen())),
                      ]),
                    ]),
              ),
              const SizedBox(height: 14),
              Row(children: [
                Expanded(
                    child: _Stat(tr(context, 'home.monthIn'),
                        vnd((month['in'] as num?) ?? 0), C.ok)),
                const SizedBox(width: 10),
                Expanded(
                    child: _Stat(tr(context, 'home.monthOut'),
                        vnd((month['out'] as num?) ?? 0), C.primary)),
              ]),
              const SizedBox(height: 12),
              for (final c in ((_d?['cards'] as List?) ?? [])
                  .cast<Map<String, dynamic>>())
                InkWell(
                  onTap: () => _open(const LimitsScreen()),
                  borderRadius: BorderRadius.circular(14),
                  child: Container(
                    margin: const EdgeInsets.only(bottom: 8),
                    padding: const EdgeInsets.all(14),
                    decoration: BoxDecoration(
                        color: Colors.white,
                        borderRadius: BorderRadius.circular(14),
                        border: Border.all(color: C.line)),
                    child: Row(children: [
                      Container(
                        width: 46,
                        height: 30,
                        decoration: BoxDecoration(
                            gradient: C.blueGradient,
                            borderRadius: BorderRadius.circular(6)),
                        child: const Icon(Icons.credit_card,
                            color: Colors.white, size: 18),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                  '${tr(context, 'home.cards')} •••• ${c['last4']}',
                                  style: const TextStyle(
                                      fontWeight: FontWeight.w700)),
                              Text(
                                  '${tr(context, 'lim.spend')}: ${vnd((c['daily_limit'] as num?) ?? 0)}',
                                  style: const TextStyle(
                                      color: C.muted, fontSize: 12)),
                            ]),
                      ),
                      Text(tr(context, 'lim.title'),
                          style: const TextStyle(
                              color: C.primary,
                              fontWeight: FontWeight.w600,
                              fontSize: 12.5)),
                      const Icon(Icons.chevron_right, color: C.primary),
                    ]),
                  ),
                ),
              const SizedBox(height: 10),
              Text(tr(context, 'home.recent'),
                  style: const TextStyle(
                      fontSize: 17, fontWeight: FontWeight.w700)),
              const SizedBox(height: 8),
              Container(
                decoration: BoxDecoration(
                    color: Colors.white,
                    borderRadius: BorderRadius.circular(16),
                    border: Border.all(color: C.line)),
                child: _d == null
                    ? const Padding(
                        padding: EdgeInsets.all(30),
                        child: Center(child: CircularProgressIndicator()))
                    : txs.isEmpty
                        ? Padding(
                            padding: const EdgeInsets.all(26),
                            child: Column(children: [
                              Text(tr(context, 'home.empty'),
                                  style: const TextStyle(
                                      fontWeight: FontWeight.w700)),
                              const SizedBox(height: 4),
                              Text(tr(context, 'home.emptySub'),
                                  style: const TextStyle(color: C.muted),
                                  textAlign: TextAlign.center),
                            ]),
                          )
                        : Column(children: [
                            for (final t in txs)
                              _TxTile(t as Map<String, dynamic>, vnd, lang)
                          ]),
              ),
              const SizedBox(height: 18),
              Text(tr(context, 'home.rates'),
                  style: const TextStyle(
                      fontSize: 17, fontWeight: FontWeight.w700)),
              const SizedBox(height: 8),
              Row(children: [
                for (final r in _rates)
                  Expanded(
                    child: Container(
                      margin: const EdgeInsets.only(right: 8),
                      padding: const EdgeInsets.all(12),
                      decoration: BoxDecoration(
                          color: Colors.white,
                          borderRadius: BorderRadius.circular(14),
                          border: Border.all(color: C.line)),
                      child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                                '${r['term_months']} ${tr(context, 'home.months')}',
                                style: const TextStyle(
                                    color: C.muted, fontSize: 12)),
                            Text('${(r['rate'] as num).toStringAsFixed(1)}%',
                                style: const TextStyle(
                                    color: C.primary,
                                    fontSize: 18,
                                    fontWeight: FontWeight.w700)),
                          ]),
                    ),
                  ),
              ]),
            ]),
      ),
    );
  }
}

// Widget _Act: nút thao tác nhanh (biểu tượng + chữ)
class _Act extends StatelessWidget {
  final IconData icon;
  final String label;
  final VoidCallback? onTap;
  const _Act(this.icon, this.label, {this.onTap});
  @override
  Widget build(BuildContext context) => Expanded(
        child: InkWell(
          onTap: onTap ??
              () => ScaffoldMessenger.of(context).showSnackBar(
                  SnackBar(content: Text(trr(context, 'home.soon')))),
          child: Column(children: [
            Container(
              width: 46,
              height: 46,
              decoration: BoxDecoration(
                  color: Colors.white.withValues(alpha: .14),
                  borderRadius: BorderRadius.circular(14)),
              child: Icon(icon, color: Colors.white),
            ),
            const SizedBox(height: 6),
            Text(label,
                style: const TextStyle(color: Colors.white, fontSize: 12),
                textAlign: TextAlign.center),
          ]),
        ),
      );
}

// Widget _Stat: ô thống kê nhỏ (tên + số)
class _Stat extends StatelessWidget {
  final String label, value;
  final Color color;
  const _Stat(this.label, this.value, this.color);
  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
            color: Colors.white,
            borderRadius: BorderRadius.circular(14),
            border: Border.all(color: C.line)),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(label, style: const TextStyle(color: C.muted, fontSize: 12)),
          const SizedBox(height: 4),
          Text(value,
              style: TextStyle(
                  color: color, fontWeight: FontWeight.w700, fontSize: 15)),
        ]),
      );
}

// Widget _TxTile: một dòng giao dịch gần đây
class _TxTile extends StatelessWidget {
  final Map<String, dynamic> t;
  final String Function(num) vnd;
  final String lang;
  const _TxTile(this.t, this.vnd, this.lang);
  @override
  Widget build(BuildContext context) {
    final inflow = t['direction'] == 'CREDIT';
    final at = DateTime.parse(t['created_at'] as String).toLocal();
    final now = DateTime.now();
    final day = DateUtils.isSameDay(at, now)
        ? tr(context, 'home.today')
        : DateUtils.isSameDay(at, now.subtract(const Duration(days: 1)))
            ? tr(context, 'home.yesterday')
            : DateFormat('dd/MM').format(at);
    final icon = switch (t['channel']) {
      'QR' => Icons.qr_code,
      'CARD' => Icons.credit_card,
      'COUNTER' => Icons.account_balance,
      _ => inflow ? Icons.south_west : Icons.north_east
    };
    return ListTile(
      leading: CircleAvatar(
          backgroundColor: inflow ? C.okPale : C.pale,
          child: Icon(icon, color: inflow ? C.ok : C.primary, size: 20)),
      title: Text(t['description'] as String,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 14)),
      subtitle: Text(
          '$day, ${DateFormat('HH:mm').format(at)}${t['counterparty_bank'] != null ? ' · ${t['counterparty_bank']}' : ''}',
          style: const TextStyle(fontSize: 12)),
      trailing: Text('${inflow ? '+' : '−'}${vnd(t['amount'] as num)}',
          style: TextStyle(
              fontWeight: FontWeight.w700, color: inflow ? C.ok : C.text)),
    );
  }
}
