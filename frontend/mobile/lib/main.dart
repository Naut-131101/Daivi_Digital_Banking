// Điểm bắt đầu của app DAIVI.
// - Đọc cấu hình từ file .env (API_URL, WEB_URL)
// - Chặn chụp / quay màn hình toàn app (trừ màn quét QR) theo yêu cầu bảo mật của ngân hàng
// - Theo dõi thao tác: không chạm màn hình 5 phút thì tự đăng xuất (U-06)
import 'package:flutter/material.dart';
import 'package:flutter_dotenv/flutter_dotenv.dart';
import 'package:provider/provider.dart';
import 'core/device/screen_guard.dart';

import 'features/auth/login_screen.dart';
import 'features/onboarding/welcome_screen.dart';
import 'core/session/auth.dart';
import 'core/l10n/l10n.dart';
import 'core/theme/app_theme.dart';
import 'core/widgets/common.dart';
import 'features/ai_assistant/ai_assistant.dart';
import 'features/splash/splash_screen.dart';

final navKey = GlobalKey<NavigatorState>();

// Hàm main: chuẩn bị cấu hình, ngôn ngữ, phiên đăng nhập rồi chạy app
Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await dotenv.load(fileName: '.env');
  try {
    await ScreenProtector
        .preventScreenshotOn(); // Android: FLAG_SECURE; iOS: ẩn nội dung khi chụp / quay
  } catch (_) {}
  final l10n = L10n();
  await l10n.load();
  runApp(MultiProvider(
    providers: [
      ChangeNotifierProvider.value(value: l10n),
      ChangeNotifierProvider(create: (_) => Auth()),
    ],
    child: const DaiviApp(),
  ));
}

// Widget DaiviApp: widget gốc của app
class DaiviApp extends StatefulWidget {
  const DaiviApp({super.key});
  @override
  State<DaiviApp> createState() => _DaiviAppState();
}

// State của DaiviApp: theo dõi app ra / vào nền và chuyển màn khi đăng xuất
class _DaiviAppState extends State<DaiviApp> with WidgetsBindingObserver {
  bool _wasIn = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    context.read<Auth>().addListener(_onAuth);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) context.read<Auth>().resumed();
  }

  /// Hàm _onAuth: vừa đăng xuất (bấm nút hoặc hết phiên) thì về màn đăng nhập, xóa các màn phía sau
  void _onAuth() {
    final auth = context.read<Auth>();
    if (_wasIn && !auth.loggedIn && auth.outReason != 'activated') {
      navKey.currentState?.pushAndRemoveUntil(
        MaterialPageRoute(builder: (_) => const LoginScreen()),
        (r) => r.isFirst,
      );
    }
    _wasIn = auth.loggedIn;
  }

  @override
  Widget build(BuildContext context) {
    final auth = context.watch<Auth>();
    return Listener(
      onPointerDown: (_) => auth.touch(),
      child: MaterialApp(
        navigatorKey: navKey,
        title: 'DAIVI',
        debugShowCheckedModeBanner: false,
        theme: appTheme(),
        home: const SplashScreen(
            next: WelcomeScreen()), // màn logo khi mở app rồi mới tới màn chào
        builder: (context, child) => Stack(children: [
          child!,
          AiOverlay(
              navKey: navKey), // robot DAIVI AI trên mọi màn, kéo thả được
          if (auth.warning) const _IdleDialog(),
          if (auth.replaced) const _ReplacedDialog(),
        ]),
      ),
    );
  }
}

/// Widget _IdleDialog: hộp "Phiên sắp hết hạn" hiện trên mọi màn hình
class _IdleDialog extends StatelessWidget {
  const _IdleDialog();
  @override
  Widget build(BuildContext context) {
    final auth = context.watch<Auth>();
    return Material(
      color: Colors.black54,
      child: Center(
        child: Container(
          margin: const EdgeInsets.all(28),
          padding: const EdgeInsets.all(22),
          decoration: BoxDecoration(
              color: Colors.white, borderRadius: BorderRadius.circular(20)),
          child: Column(mainAxisSize: MainAxisSize.min, children: [
            const CircleAvatar(
                backgroundColor: C.pale,
                child: Icon(Icons.timer_outlined, color: C.primary)),
            const SizedBox(height: 12),
            Text(tr(context, 'idle.title'),
                style:
                    const TextStyle(fontSize: 18, fontWeight: FontWeight.w700)),
            const SizedBox(height: 8),
            Text(tr(context, 'idle.text'),
                textAlign: TextAlign.center,
                style: const TextStyle(color: C.muted)),
            Countdown(
                seconds: auth.idleLeft,
                builder: (s) => Padding(
                    padding: const EdgeInsets.only(top: 8),
                    child: Text(mmss(s),
                        style: const TextStyle(
                            fontSize: 22,
                            fontWeight: FontWeight.w700,
                            color: C.primary)))),
            const SizedBox(height: 16),
            Row(children: [
              Expanded(
                  child: Btn(tr(context, 'home.logout'),
                      outline: true, onTap: () => auth.logout())),
              const SizedBox(width: 10),
              Expanded(
                  child: Btn(tr(context, 'idle.cont'), onTap: auth.stayActive)),
            ]),
          ]),
        ),
      ),
    );
  }
}

/// Widget _ReplacedDialog: tài khoản vừa đăng nhập trên điện thoại khác → popup giữa màn hình,
/// 3 giây sau tự về màn đăng nhập (bấm "Đăng nhập lại" thì về ngay)
class _ReplacedDialog extends StatefulWidget {
  const _ReplacedDialog();
  @override
  State<_ReplacedDialog> createState() => _ReplacedDialogState();
}

// State của _ReplacedDialog: hẹn giờ 3 giây
class _ReplacedDialogState extends State<_ReplacedDialog> {
  @override
  void initState() {
    super.initState();
    Future.delayed(const Duration(seconds: 3), _go);
  }

  // Hàm _go: kết thúc phiên trên máy (main._onAuth sẽ đưa về màn đăng nhập)
  void _go() {
    if (mounted) context.read<Auth>().endReplaced();
  }

  @override
  Widget build(BuildContext context) => Material(
        color: Colors.black54,
        child: Center(
          child: Container(
            margin: const EdgeInsets.all(28),
            padding: const EdgeInsets.all(22),
            decoration: BoxDecoration(
                color: Colors.white, borderRadius: BorderRadius.circular(20)),
            child: Column(mainAxisSize: MainAxisSize.min, children: [
              const CircleAvatar(
                  backgroundColor: C.pale,
                  child: Icon(Icons.lock_outline, color: C.primary)),
              const SizedBox(height: 12),
              Text(tr(context, 'bye.title'),
                  textAlign: TextAlign.center,
                  style: const TextStyle(
                      fontSize: 18, fontWeight: FontWeight.w700)),
              const SizedBox(height: 8),
              Text(tr(context, 'bye.text'),
                  textAlign: TextAlign.center,
                  style: const TextStyle(color: C.muted)),
              const SizedBox(height: 16),
              Btn(tr(context, 'bye.go'), onTap: _go),
            ]),
          ),
        ),
      );
}
