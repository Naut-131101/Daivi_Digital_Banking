// Màn chào khi chưa đăng nhập (chốt 16/12, kiểu B "nền xanh + robot", tham khảo bố cục ACB ONE):
//   trên cùng: đổi ngôn ngữ VI/EN (trái), logo (giữa), gọi tổng đài (phải)
//   giữa: robot DAIVI trong vòng tròn sáng
//   dưới: nút ĐĂNG NHẬP, hàng 3 nút Mở tài khoản / Quét mã QR / Tra cứu hồ sơ (không khung, ngăn bằng vạch mảnh),
//         cuối cùng là Khóa khẩn cấp chữ đỏ
// Lúc mở app, màn khởi động truyền "intro" vào để các phần hiện dần từ dưới lên khi logo bay lên.
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/l10n/l10n.dart';
import '../security/emergency_lock_screen.dart';
import '../auth/login_screen.dart';
import 'lookup_screen.dart';
import 'open_account_screen.dart';
import '../payment/scan_screen.dart';

// Màn WelcomeScreen: màn hình đầu tiên sau màn khởi động
class WelcomeScreen extends StatefulWidget {
  final Animation<double>?
      intro; // 0 → 1 khi đang chuyển từ màn khởi động, null = hiện ngay
  final GlobalKey? logoKey; // để màn khởi động biết logo nằm ở đâu
  final bool hideLogo; // ẩn logo khi logo của màn khởi động đang bay tới
  const WelcomeScreen(
      {super.key, this.intro, this.logoKey, this.hideLogo = false});
  static const deep = Color(0xFF0B2A6B);
  static const red = Color(0xFFFF6B6B);
  @override
  State<WelcomeScreen> createState() => _WelcomeScreenState();
}

// State của WelcomeScreen: hoạt ảnh robot nhấp nhô nhẹ
class _WelcomeScreenState extends State<WelcomeScreen>
    with SingleTickerProviderStateMixin {
  late final AnimationController _bob = AnimationController(
      vsync: this, duration: const Duration(milliseconds: 1500));

  @override
  void initState() {
    super.initState();
    if (widget.intro == null)
      _bob.repeat(reverse: true); // đang chuyển cảnh thì robot đứng yên
  }

  @override
  void dispose() {
    _bob.dispose();
    super.dispose();
  }

  // Hàm _rise: một phần của màn hiện dần và trồi lên 18px, bắt đầu ở mốc a, xong ở mốc b (0..1 của intro)
  Widget _rise(double a, double b, Widget child) {
    final intro = widget.intro;
    if (intro == null) return child;
    return AnimatedBuilder(
      animation: intro,
      child: child,
      builder: (_, c) {
        final t = Curves.easeOutCubic
            .transform(((intro.value - a) / (b - a)).clamp(0.0, 1.0));
        return Opacity(
            opacity: t,
            child:
                Transform.translate(offset: Offset(0, 18 * (1 - t)), child: c));
      },
    );
  }

  // Hàm _go: mở một màn hình mới
  void _go(Widget w) =>
      Navigator.of(context).push(MaterialPageRoute(builder: (_) => w));

  @override
  Widget build(BuildContext context) {
    final l = context.watch<L10n>();
    final w = MediaQuery.of(context).size.width;
    final robot = (w * .52).clamp(170.0, 230.0);
    return Scaffold(
      body: Container(
        decoration: const BoxDecoration(
          gradient: RadialGradient(
            center: Alignment(0, -.16),
            radius: 1.2,
            colors: [Color(0xFF1D63CF), Color(0xFF103F8F), Color(0xFF071C47)],
            stops: [0, .45, 1],
          ),
        ),
        child: Stack(children: [
          // 2 đốm sáng mờ ở nền
          Positioned(
              left: -80, top: -60, child: _blob(300, const Color(0x443D7BE0))),
          Positioned(
              right: -90, top: 320, child: _blob(280, const Color(0x337DB2FF))),
          SafeArea(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(18, 10, 18, 14),
              child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    // hàng trên cùng: ngôn ngữ, logo, tổng đài
                    SizedBox(
                      height: 44,
                      child: Stack(alignment: Alignment.center, children: [
                        Align(
                          alignment: Alignment.centerLeft,
                          child: _rise(
                              .55,
                              1,
                              _Chip(
                                  onTap: l.toggle,
                                  child: Row(
                                      mainAxisSize: MainAxisSize.min,
                                      children: [
                                        const Icon(Icons.language,
                                            color: Colors.white, size: 18),
                                        const SizedBox(width: 6),
                                        Text(l.lang.toUpperCase(),
                                            style: const TextStyle(
                                                color: Colors.white,
                                                fontWeight: FontWeight.w700,
                                                fontSize: 13)),
                                      ]))),
                        ),
                        Opacity(
                          opacity: widget.hideLogo ? 0 : 1,
                          child: Image.asset('assets/images/splash-logo.png',
                              key: widget.logoKey, width: 140),
                        ),
                        Align(
                          alignment: Alignment.centerRight,
                          child: _rise(
                              .55,
                              1,
                              _Chip(
                                round: true,
                                onTap: () =>
                                    launchUrl(Uri.parse('tel:19006868')),
                                child: const Icon(Icons.headset_mic_outlined,
                                    color: Colors.white, size: 19),
                              )),
                        ),
                      ]),
                    ),
                    const Spacer(flex: 3),
                    // robot trong vòng tròn sáng
                    _rise(
                        .1,
                        .7,
                        Center(
                          child: SizedBox(
                            width: robot * 1.32,
                            height: robot * 1.32,
                            child:
                                Stack(alignment: Alignment.center, children: [
                              Container(
                                decoration: BoxDecoration(
                                  shape: BoxShape.circle,
                                  gradient: const RadialGradient(colors: [
                                    Color(0x2EFFFFFF),
                                    Color(0x08FFFFFF),
                                    Color(0x00FFFFFF)
                                  ], stops: [
                                    0,
                                    .6,
                                    .7
                                  ]),
                                  border: Border.all(
                                      color: const Color(0x22FFFFFF)),
                                ),
                              ),
                              AnimatedBuilder(
                                animation: _bob,
                                builder: (_, c) => Transform.translate(
                                    offset: Offset(
                                        0,
                                        -8 *
                                            Curves.easeInOut
                                                .transform(_bob.value)),
                                    child: c),
                                child: Image.asset('assets/images/ai-vui.png',
                                    width: robot),
                              ),
                            ]),
                          ),
                        )),
                    const Spacer(flex: 4),
                    // nút đăng nhập
                    _rise(
                        .25,
                        .85,
                        SizedBox(
                          height: 56,
                          child: FilledButton(
                            style: FilledButton.styleFrom(
                              backgroundColor: Colors.white,
                              foregroundColor: WelcomeScreen.deep,
                              elevation: 6,
                              shadowColor: Colors.black45,
                              shape: const StadiumBorder(),
                            ),
                            onPressed: () => _go(const LoginScreen()),
                            child: Text(l.t('welcome.login').toUpperCase(),
                                style: const TextStyle(
                                    fontSize: 17,
                                    fontWeight: FontWeight.w800,
                                    letterSpacing: .6)),
                          ),
                        )),
                    const SizedBox(height: 18),
                    // hàng 3 nút: không khung, icon cạnh chữ, ngăn bằng vạch mảnh
                    _rise(
                        .35,
                        .95,
                        SizedBox(
                          height: 44,
                          child: Row(children: [
                            _Act(
                                Icons.person_add_alt_1_outlined,
                                l.t('welcome.open'),
                                () => _go(const OpenAccountScreen())),
                            const _Bar(),
                            _Act(Icons.qr_code_scanner, l.t('welcome.scan'),
                                () => _go(const ScanScreen())),
                            const _Bar(),
                            _Act(Icons.search, l.t('welcome.lookup'),
                                () => _go(const LookupScreen())),
                          ]),
                        )),
                    const Spacer(flex: 2),
                    // khóa khẩn cấp: chữ đỏ
                    _rise(
                        .45,
                        1,
                        Center(
                          child: TextButton.icon(
                            style: TextButton.styleFrom(
                                foregroundColor: WelcomeScreen.red),
                            onPressed: () => _go(const EmergencyLockScreen()),
                            icon: const Icon(Icons.lock_outline, size: 16),
                            label: Text(l.t('welcome.lock'),
                                style: const TextStyle(
                                    fontWeight: FontWeight.w700,
                                    fontSize: 13.5)),
                          ),
                        )),
                  ]),
            ),
          ),
        ]),
      ),
    );
  }

  // Hàm _blob: đốm sáng tròn mờ dần ra mép
  Widget _blob(double s, Color c) => IgnorePointer(
        child: Container(
          width: s,
          height: s,
          decoration: BoxDecoration(
              shape: BoxShape.circle,
              gradient: RadialGradient(colors: [c, c.withValues(alpha: 0)])),
        ),
      );
}

// Widget _Chip: nút nhỏ nền trong mờ ở hàng trên cùng (ngôn ngữ, tổng đài)
class _Chip extends StatelessWidget {
  final Widget child;
  final VoidCallback onTap;
  final bool round;
  const _Chip({required this.child, required this.onTap, this.round = false});
  @override
  Widget build(BuildContext context) => Material(
        color: const Color(0x26FFFFFF),
        shape: const StadiumBorder(),
        child: InkWell(
          customBorder: const StadiumBorder(),
          onTap: onTap,
          child: SizedBox(
            height: 36,
            width: round ? 36 : null,
            child: Padding(
                padding: EdgeInsets.symmetric(horizontal: round ? 0 : 12),
                child: Center(child: child)),
          ),
        ),
      );
}

// Widget _Act: một nút trong hàng 3 nút (biểu tượng cạnh chữ)
class _Act extends StatelessWidget {
  final IconData icon;
  final String label;
  final VoidCallback onTap;
  const _Act(this.icon, this.label, this.onTap);
  @override
  Widget build(BuildContext context) => Expanded(
        child: InkWell(
          onTap: onTap,
          borderRadius: BorderRadius.circular(12),
          child: Center(
            // chữ dài (tiếng Anh, máy nhỏ) thì tự thu nhỏ cho vừa
            child: FittedBox(
              fit: BoxFit.scaleDown,
              child: Row(mainAxisSize: MainAxisSize.min, children: [
                Icon(icon, color: Colors.white, size: 18),
                const SizedBox(width: 6),
                Text(label,
                    style: const TextStyle(
                        color: Colors.white,
                        fontWeight: FontWeight.w700,
                        fontSize: 12.5)),
              ]),
            ),
          ),
        ),
      );
}

// Widget _Bar: vạch dọc mảnh ngăn các nút
class _Bar extends StatelessWidget {
  const _Bar();
  @override
  Widget build(BuildContext context) =>
      Container(width: 1, height: 22, color: const Color(0x55FFFFFF));
}
