// Màn khởi động khi mở app (chốt 16/12: kiểu 1 "Vệt sáng" + chuyển cảnh kiểu 1 "Logo bay lên"), tổng khoảng 2,6 giây:
//   0,00 – 0,60 giây: chữ D hiện rõ dần (từ mờ nhòe sang nét), phóng nhẹ lên
//   0,60 – 1,05 giây: một vệt sáng quét chéo qua chữ D
//   1,00 – 1,55 giây: chữ D trượt sang trái, chữ "DAIVI Digital Banking System" chạy ra bên phải
//   1,85 – 2,60 giây: logo thu nhỏ bay lên đúng chỗ logo của màn chào, nền xanh mờ đi,
//                     các phần của màn chào hiện dần từ dưới lên
// Màn chào nằm sẵn bên dưới, hết hoạt ảnh thì thay hẳn bằng màn chào (không có hiệu ứng nên không thấy giật).
import 'dart:ui' as ui;

import 'package:flutter/material.dart';

import '../onboarding/welcome_screen.dart';

class SplashScreen extends StatefulWidget {
  const SplashScreen({super.key});
  static const bg = Color(0xFF0F3D8A);
  @override
  State<SplashScreen> createState() => _SplashScreenState();
}

// State của SplashScreen: một bộ đếm hoạt ảnh 2,6 giây chia thành các đoạn
class _SplashScreenState extends State<SplashScreen>
    with SingleTickerProviderStateMixin {
  static const total = 2600; // mili giây
  late final AnimationController _c = AnimationController(
      vsync: this, duration: const Duration(milliseconds: total));

  // Hàm _seg: tạo một đoạn hoạt ảnh từ giây a tới giây b
  Animation<double> _seg(int a, int b, [Curve curve = Curves.easeOut]) =>
      CurvedAnimation(
          parent: _c, curve: Interval(a / total, b / total, curve: curve));

  late final _glow = _seg(100, 1100);
  late final _dIn = _seg(0, 600, Curves.easeOutCubic);
  late final _shine = _seg(600, 1050, Curves.easeInOut);
  late final _slide = _seg(1000, 1450, Curves.easeInOutCubic);
  late final _wipe = _seg(1050, 1550, Curves.easeInOutCubic);
  late final _fly = _seg(1850, 2450, Curves.easeInOutCubic);
  late final _bgOut = _seg(2100, 2600, Curves.easeOut);
  // đoạn màn chào hiện dần (0 → 1), đưa xuống cho WelcomeScreen tự chia cho từng phần
  late final _intro = _seg(2000, 2600, Curves.linear);

  final _logoKey =
      GlobalKey(); // vị trí logo trên màn chào, để logo bay tới đúng chỗ
  Rect? _to; // khung logo trên màn chào, đo sau khung hình đầu tiên

  @override
  void initState() {
    super.initState();
    _c.forward().whenComplete(_go);
    // đo chỗ logo của màn chào sau khi vẽ xong khung hình đầu
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final box = _logoKey.currentContext?.findRenderObject() as RenderBox?;
      if (box != null && box.hasSize)
        _to = box.localToGlobal(Offset.zero) & box.size;
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    // tải sẵn ảnh để lúc chạy hoạt ảnh không bị giật
    for (final f in [
      'splash-wm-d',
      'splash-wm-text',
      'splash-logo',
      'ai-vui'
    ]) {
      precacheImage(AssetImage('assets/images/$f.png'), context);
    }
  }

  // Hàm _go: hết hoạt ảnh thì thay bằng màn chào thật (không hiệu ứng)
  void _go() {
    if (!mounted) return;
    Navigator.of(context).pushReplacement(PageRouteBuilder(
      transitionDuration: Duration.zero,
      pageBuilder: (_, __, ___) => const WelcomeScreen(),
    ));
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  // Hàm _target: lấy khung logo trên màn chào (nếu chưa đo được thì đoán ở giữa phía trên)
  Rect _target(Size size) {
    if (_to != null) return _to!;
    final top = MediaQuery.of(context).padding.top;
    return Rect.fromLTWH(
        (size.width - 140) / 2, top + 10, 140, 140 * 313 / 1050);
  }

  @override
  Widget build(BuildContext context) {
    final size = MediaQuery.of(context).size;
    final w = size.width;
    // cụm logo lúc ở giữa màn: rộng 64% màn hình, tỉ lệ đúng ảnh splash-logo (1050 x 313)
    final gw = w * .64, gh = gw * 313 / 1050;
    final dW = gh; // nửa chữ D là ảnh vuông
    final tW = gw - dW;
    final center = Rect.fromCenter(
        center: size.center(Offset.zero), width: gw, height: gh);
    return Scaffold(
      backgroundColor: const Color(0xFF071C47),
      body: AnimatedBuilder(
        animation: _c,
        builder: (_, __) {
          final box = Rect.lerp(center, _target(size), _fly.value)!;
          final k = box.width / gw; // tỉ lệ thu nhỏ khi bay lên
          final blur = 8 * (1 - _dIn.value);
          final p =
              -.3 + 1.6 * _shine.value; // vị trí vệt sáng chạy từ trái qua phải
          return Stack(children: [
            // màn chào nằm sẵn bên dưới
            Positioned.fill(
                child: WelcomeScreen(
                    intro: _intro, logoKey: _logoKey, hideLogo: true)),
            // nền xanh của màn khởi động, mờ dần khi chuyển cảnh
            if (_bgOut.value < 1)
              Positioned.fill(
                child: Opacity(
                  opacity: 1 - _bgOut.value,
                  child: Container(
                    decoration: const BoxDecoration(
                      gradient: RadialGradient(
                        center: Alignment(0, -.16),
                        radius: 1.2,
                        colors: [
                          Color(0xFF1D63CF),
                          Color(0xFF103F8F),
                          Color(0xFF071C47)
                        ],
                        stops: [0, .45, 1],
                      ),
                    ),
                    child: Center(
                      // quầng sáng phía sau logo
                      child: Opacity(
                        opacity: _glow.value * (1 - _fly.value),
                        child: Container(
                          width: w * 1.08,
                          height: w * 1.08,
                          decoration: const BoxDecoration(
                            shape: BoxShape.circle,
                            gradient: RadialGradient(
                                colors: [Color(0xAA4C8DF0), Color(0x004C8DF0)],
                                stops: [0, .65]),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            // cụm logo: chữ D + chữ DAIVI, bay từ giữa lên chỗ logo của màn chào
            Positioned.fromRect(
              rect: box,
              child: Stack(clipBehavior: Clip.none, children: [
                // chữ chạy ra từ sau chữ D (cắt dần từ trái qua phải)
                Positioned(
                  left: (gw - tW) * k,
                  top: 0,
                  child: ClipRect(
                    child: Align(
                      alignment: Alignment.centerLeft,
                      widthFactor: _wipe.value,
                      child: Image.asset('assets/images/splash-wm-text.png',
                          width: tW * k),
                    ),
                  ),
                ),
                // chữ D: lúc đầu ở giữa cụm, sau trượt về bên trái
                Positioned(
                  left: ((gw - dW) / 2) * (1 - _slide.value) * k,
                  top: 0,
                  width: dW * k,
                  height: gh * k,
                  child: Opacity(
                    opacity: _dIn.value,
                    child: Transform.scale(
                      scale: .8 + .2 * _dIn.value,
                      child: ImageFiltered(
                        imageFilter:
                            ui.ImageFilter.blur(sigmaX: blur, sigmaY: blur),
                        // vệt sáng chỉ hiện trên phần chữ D (ShaderMask kiểu srcATop)
                        child: ShaderMask(
                          blendMode: BlendMode.srcATop,
                          shaderCallback: (r) => LinearGradient(
                            begin: const Alignment(-1, -.35),
                            end: const Alignment(1, .35),
                            colors: const [
                              Color(0x00FFFFFF),
                              Color(0x00FFFFFF),
                              Color(0xDDFFFFFF),
                              Color(0x00FFFFFF),
                              Color(0x00FFFFFF)
                            ],
                            stops: [
                              0.0,
                              (p - .14).clamp(0.0, 1.0).toDouble(),
                              p.clamp(0.0, 1.0).toDouble(),
                              (p + .14).clamp(0.0, 1.0).toDouble(),
                              1.0
                            ],
                          ).createShader(r),
                          child: Image.asset('assets/images/splash-wm-d.png',
                              width: dW * k),
                        ),
                      ),
                    ),
                  ),
                ),
              ]),
            ),
          ]);
        },
      ),
    );
  }
}
