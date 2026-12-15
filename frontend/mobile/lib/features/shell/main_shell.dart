// Khung chính sau khi đăng nhập: thanh menu dưới cùng giống các app ngân hàng
// Trang chủ · Lịch sử · Quét QR (nút giữa) · Hỗ trợ · Cài đặt. Các mục khác (Chuyển tiền, Người thụ hưởng, Hạn mức, Thông báo)
// mở từ trang chủ. Ứng với menu khách trên web (Tổng quan, Chuyển tiền, Người thụ hưởng, Hạn mức, Hỗ trợ, Lịch sử, Cài đặt).
import 'package:flutter/material.dart';

import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../history/history_screen.dart';
import '../home/home_screen.dart';
import '../payment/scan_screen.dart';
import '../settings/settings_screen.dart';
import '../support/support_screen.dart';

class MainShell extends StatefulWidget {
  const MainShell({super.key});
  @override
  State<MainShell> createState() => MainShellState();
}

// State của MainShell: nhớ đang ở mục nào (public để trang con gọi chuyển mục)
class MainShellState extends State<MainShell> {
  int _i = 0;

  // Hàm go: chuyển sang mục thứ i (0 Trang chủ, 1 Lịch sử, 3 Hỗ trợ, 4 Cài đặt)
  void go(int i) => setState(() => _i = i);

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: IndexedStack(index: _i, children: const [
        HomeScreen(),
        HistoryScreen(),
        SizedBox.shrink(), // chỗ của nút Quét QR
        SupportScreen(),
        SettingsScreen(),
      ]),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _i,
        backgroundColor: Colors.white,
        indicatorColor: C.pale,
        height: 66,
        labelBehavior: NavigationDestinationLabelBehavior.alwaysShow,
        onDestinationSelected: (i) {
          if (i == 2) {
            Navigator.of(context)
                .push(MaterialPageRoute(builder: (_) => const ScanScreen()));
            return;
          }
          go(i);
        },
        destinations: [
          NavigationDestination(
              icon: const Icon(Icons.home_outlined),
              selectedIcon: const Icon(Icons.home, color: C.primary),
              label: tr(context, 'nav.home')),
          NavigationDestination(
              icon: const Icon(Icons.receipt_long_outlined),
              selectedIcon: const Icon(Icons.receipt_long, color: C.primary),
              label: tr(context, 'nav.history')),
          NavigationDestination(
            icon: Container(
              width: 46,
              height: 46,
              decoration: const BoxDecoration(
                  gradient: C.blueGradient, shape: BoxShape.circle),
              child: const Icon(Icons.qr_code_scanner, color: Colors.white),
            ),
            label: tr(context, 'nav.qr'),
          ),
          NavigationDestination(
              icon: const Icon(Icons.support_agent_outlined),
              selectedIcon: const Icon(Icons.support_agent, color: C.primary),
              label: tr(context, 'nav.support')),
          NavigationDestination(
              icon: const Icon(Icons.settings_outlined),
              selectedIcon: const Icon(Icons.settings, color: C.primary),
              label: tr(context, 'nav.settings')),
        ],
      ),
    );
  }
}
