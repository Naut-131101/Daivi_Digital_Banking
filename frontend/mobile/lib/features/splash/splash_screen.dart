// Màn khởi động khi mở app (chốt 15/12, tham khảo cách ACB ONE mở app: nền xanh thương hiệu, logo ở giữa rồi vào màn chào):
//   0,0 – 0,7 giây: logo chữ D sáng dần và phóng nhẹ lên
//   1,0 – 1,6 giây: chữ D mờ dần, logo đầy đủ "DAIVI Digital Banking" hiện dần ra
//   2,1 giây: chuyển mờ sang màn tiếp theo
// Màu nền trùng màu màn khởi động của Android (values/colors.xml: daivi_splash) để không bị nháy.
import 'package:flutter/material.dart';

class SplashScreen extends StatefulWidget {
  final Widget next;
  const SplashScreen({super.key, required this.next});
  static const bg = Color(0xFF0F3D8A);
  @override
  State<SplashScreen> createState() => _SplashScreenState();
}

// State của SplashScreen: một bộ đếm hoạt ảnh 2,1 giây chia thành các đoạn
class _SplashScreenState extends State<SplashScreen>
    with SingleTickerProviderStateMixin {
  late final AnimationController _c = AnimationController(
      vsync: this, duration: const Duration(milliseconds: 2100));
  // Đoạn 1: chữ D sáng dần, phóng từ 0,82 lên 1
  late final _dIn = CurvedAnimation(
      parent: _c, curve: const Interval(0, .33, curve: Curves.easeOutCubic));
  // Đoạn 2: chữ D mờ đi, logo đầy đủ hiện ra
  late final _swap = CurvedAnimation(
      parent: _c, curve: const Interval(.48, .76, curve: Curves.easeInOut));

  @override
  void initState() {
    super.initState();
    _c.forward().whenComplete(_go);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    // tải sẵn 2 ảnh để lúc chạy hoạt ảnh không bị giật
    precacheImage(const AssetImage('assets/images/splash-d.png'), context);
    precacheImage(const AssetImage('assets/images/splash-logo.png'), context);
  }

  // Hàm _go: hết hoạt ảnh thì chuyển mờ sang màn tiếp theo
  void _go() {
    if (!mounted) return;
    Navigator.of(context).pushReplacement(PageRouteBuilder(
      transitionDuration: const Duration(milliseconds: 450),
      pageBuilder: (_, __, ___) => widget.next,
      transitionsBuilder: (_, a, __, child) =>
          FadeTransition(opacity: a, child: child),
    ));
  }

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final w = MediaQuery.of(context).size.width;
    return Scaffold(
      backgroundColor: SplashScreen.bg,
      body: AnimatedBuilder(
        animation: _c,
        builder: (_, __) {
          final dOpacity = _dIn.value * (1 - _swap.value);
          final dScale = .82 + .18 * _dIn.value - .08 * _swap.value;
          return Stack(alignment: Alignment.center, children: [
            // quầng sáng nhẹ phía sau logo
            Opacity(
              opacity: .35 * _dIn.value,
              child: Container(
                width: w * .9,
                height: w * .9,
                decoration: const BoxDecoration(
                  shape: BoxShape.circle,
                  gradient: RadialGradient(
                      colors: [Color(0x553D7BE0), Color(0x000F3D8A)]),
                ),
              ),
            ),
            Opacity(
              opacity: dOpacity,
              child: Transform.scale(
                  scale: dScale,
                  child:
                      Image.asset('assets/images/splash-d.png', width: w * .3)),
            ),
            Opacity(
              opacity: _swap.value,
              child: Transform.scale(
                scale: .94 + .06 * _swap.value,
                child: Image.asset('assets/images/splash-logo.png',
                    width: w * .68),
              ),
            ),
          ]);
        },
      ),
    );
  }
}
