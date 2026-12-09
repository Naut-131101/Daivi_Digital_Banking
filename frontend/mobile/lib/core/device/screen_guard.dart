// Chặn chụp / quay màn hình (Android: cờ FLAG_SECURE của cửa sổ).
// Trước đây em dùng thư viện screen_protector, nhưng bản này không build được với Gradle 9
// (Android Studio mới) nên em tự viết: Dart gọi sang MainActivity.kt qua kênh "daivi/secure".
// Giữ tên ScreenProtector và 2 hàm như thư viện cũ để các màn hình không phải sửa nhiều.
import 'package:flutter/services.dart';

class ScreenProtector {
  static const _ch = MethodChannel('daivi/secure');

  // Hàm preventScreenshotOn: bật chặn chụp màn hình (màn hình chụp ra sẽ bị đen)
  static Future<void> preventScreenshotOn() async {
    try {
      await _ch.invokeMethod('on');
    } catch (_) {
      // chạy trên nền tảng không có kênh này (vd. iOS chưa làm) thì bỏ qua
    }
  }

  // Hàm preventScreenshotOff: tắt chặn (màn quét QR cần tắt để camera hiện bình thường)
  static Future<void> preventScreenshotOff() async {
    try {
      await _ch.invokeMethod('off');
    } catch (_) {}
  }
}
