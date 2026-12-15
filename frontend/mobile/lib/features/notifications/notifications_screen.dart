// Thông báo của khách trên app (giống chuông trên web): biến động số dư, đăng nhập thiết bị mới, tin từ DAIVI.
// Có nút "Đánh dấu đã đọc"; thông báo có nút hành động (ví dụ "Không phải tôi") thì mở trang tương ứng trên web.
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/network/api.dart';
import '../../core/session/auth.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/common.dart';
import '../../core/widgets/kit.dart';

class NotificationsScreen extends StatefulWidget {
  const NotificationsScreen({super.key});
  @override
  State<NotificationsScreen> createState() => _NotificationsScreenState();
}

class _NotificationsScreenState extends State<NotificationsScreen> {
  List<dynamic>? _items;
  int _unread = 0;
  String _err = '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await context.read<Auth>().call('/customer/notifications');
      if (mounted)
        setState(() {
          _items = (r['items'] as List?) ?? [];
          _unread = (r['unread'] as num?)?.toInt() ?? 0;
          _err = '';
        });
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  // Hàm _readAll: đánh dấu tất cả đã đọc
  Future<void> _readAll() async {
    try {
      await context
          .read<Auth>()
          .call('/customer/notifications/read', method: 'POST', body: {});
      _load();
    } catch (e) {
      if (mounted) toast(context, errText(context, e), ok: false);
    }
  }

  IconData _icon(String kind) => switch (kind) {
        'SECURITY' => Icons.shield_outlined,
        'BALANCE' => Icons.account_balance_wallet_outlined,
        'PROMO' => Icons.local_offer_outlined,
        _ => Icons.notifications_none
      };

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text(tr(context, 'nt.title'),
            style: const TextStyle(fontWeight: FontWeight.w700)),
        actions: [
          if (_unread > 0)
            TextButton(
                onPressed: _readAll, child: Text(tr(context, 'nt.readAll')))
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 40),
            children: [
              Note(_err),
              if (_items == null)
                const Loading()
              else if (_items!.isEmpty)
                Empty(tr(context, 'nt.none'), icon: Icons.notifications_none)
              else
                for (final n in _items!.cast<Map<String, dynamic>>())
                  Container(
                    margin: const EdgeInsets.only(bottom: 10),
                    padding: const EdgeInsets.all(14),
                    decoration: BoxDecoration(
                      color: n['read_at'] == null
                          ? Colors.white
                          : const Color(0xFFF8FAFD),
                      borderRadius: BorderRadius.circular(16),
                      border: Border.all(
                          color: n['read_at'] == null
                              ? C.primary.withValues(alpha: .35)
                              : C.line),
                    ),
                    child: Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          CircleAvatar(
                              radius: 18,
                              backgroundColor: C.pale,
                              child: Icon(_icon(n['kind'] as String? ?? ''),
                                  color: C.primary, size: 19)),
                          const SizedBox(width: 12),
                          Expanded(
                            child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(n['title'] as String,
                                      style: TextStyle(
                                          fontWeight: n['read_at'] == null
                                              ? FontWeight.w800
                                              : FontWeight.w600)),
                                  const SizedBox(height: 3),
                                  Text((n['body'] as String?) ?? '',
                                      style: const TextStyle(
                                          color: C.muted,
                                          fontSize: 13,
                                          height: 1.35)),
                                  const SizedBox(height: 4),
                                  Text(dmyHm(n['created_at'] as String),
                                      style: const TextStyle(
                                          color: C.muted, fontSize: 11)),
                                  if (n['action_url'] != null &&
                                      n['action_label'] != null)
                                    Padding(
                                      padding: const EdgeInsets.only(top: 6),
                                      child: OutlinedButton(
                                        style: OutlinedButton.styleFrom(
                                            minimumSize: const Size(0, 36),
                                            foregroundColor: C.bad),
                                        onPressed: () => launchUrl(
                                            Uri.parse(
                                                '${Api.web}${n['action_url']}'),
                                            mode:
                                                LaunchMode.externalApplication),
                                        child:
                                            Text(n['action_label'] as String),
                                      ),
                                    ),
                                ]),
                          ),
                        ]),
                  ),
            ]),
      ),
    );
  }
}
