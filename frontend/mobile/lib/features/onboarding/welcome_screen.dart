// Màn chào khi chưa đăng nhập: Đăng nhập, Mở tài khoản, Quét QR (eKYC cho web), Tra cứu hồ sơ.
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../auth/login_screen.dart';
import 'lookup_screen.dart';
import 'open_account_screen.dart';
import '../payment/scan_screen.dart';

// Màn WelcomeScreen: màn hình đầu tiên khi mở app
class WelcomeScreen extends StatelessWidget {
  const WelcomeScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final l = context.watch<L10n>();
    // Hàm go: mở một màn hình mới
    void go(Widget w) =>
        Navigator.of(context).push(MaterialPageRoute(builder: (_) => w));
    return Scaffold(
      body: Container(
        decoration: const BoxDecoration(gradient: C.blueGradient),
        child: SafeArea(
          child: Padding(
            padding: const EdgeInsets.fromLTRB(24, 12, 24, 20),
            child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Row(children: [
                    Image.asset('assets/images/logo-white.png', height: 34),
                    const Spacer(),
                    TextButton.icon(
                      onPressed: l.toggle,
                      icon: const Icon(Icons.language,
                          color: Colors.white, size: 18),
                      label: Text(l.lang.toUpperCase(),
                          style: const TextStyle(
                              color: Colors.white,
                              fontWeight: FontWeight.w600)),
                    ),
                  ]),
                  const Spacer(),
                  Text(l.t('app.slogan'),
                      style: const TextStyle(
                          color: Colors.white,
                          fontSize: 30,
                          fontWeight: FontWeight.w700,
                          height: 1.25)),
                  const SizedBox(height: 36),
                  FilledButton(
                    style: FilledButton.styleFrom(
                        backgroundColor: Colors.white, foregroundColor: C.deep),
                    onPressed: () => go(const LoginScreen()),
                    child: Text(l.t('welcome.login')),
                  ),
                  const SizedBox(height: 12),
                  OutlinedButton(
                    style: OutlinedButton.styleFrom(
                        foregroundColor: Colors.white,
                        side: const BorderSide(
                            color: Colors.white54, width: 1.4)),
                    onPressed: () => go(const OpenAccountScreen()),
                    child: Text(l.t('welcome.open')),
                  ),
                  const SizedBox(height: 18),
                  Row(children: [
                    Expanded(
                        child: _Small(Icons.qr_code_scanner,
                            l.t('welcome.scan'), () => go(const ScanScreen()))),
                    const SizedBox(width: 12),
                    Expanded(
                        child: _Small(Icons.search, l.t('welcome.lookup'),
                            () => go(const LookupScreen()))),
                  ]),
                  const SizedBox(height: 22),
                  TextButton(
                    onPressed: () => launchUrl(Uri.parse('tel:1900xxxx')),
                    child: Text(l.t('welcome.hotline'),
                        style: const TextStyle(color: Colors.white70)),
                  ),
                  const Text('© 2026 DAIVI Digital Banking System.',
                      textAlign: TextAlign.center,
                      style: TextStyle(color: Colors.white54, fontSize: 12)),
                ]),
          ),
        ),
      ),
    );
  }
}

// Widget _Small: nút nhỏ có biểu tượng phía trên chữ (Quét QR, Tra cứu hồ sơ)
class _Small extends StatelessWidget {
  final IconData icon;
  final String label;
  final VoidCallback onTap;
  const _Small(this.icon, this.label, this.onTap);
  @override
  Widget build(BuildContext context) => InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(14),
        child: Container(
          padding: const EdgeInsets.symmetric(vertical: 14),
          decoration: BoxDecoration(
              color: Colors.white.withValues(alpha: .12),
              borderRadius: BorderRadius.circular(14)),
          child: Column(children: [
            Icon(icon, color: Colors.white),
            const SizedBox(height: 6),
            Text(label,
                style: const TextStyle(
                    color: Colors.white,
                    fontWeight: FontWeight.w600,
                    fontSize: 13)),
          ]),
        ),
      );
}
