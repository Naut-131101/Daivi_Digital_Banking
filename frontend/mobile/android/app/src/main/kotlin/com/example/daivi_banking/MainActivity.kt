package com.example.daivi_banking

import android.view.WindowManager
import io.flutter.embedding.android.FlutterFragmentActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

// Lớp MainActivity: màn chính của app Android.
// - Thư viện local_auth (vân tay / khuôn mặt) cần FlutterFragmentActivity nên em dùng nó thay cho FlutterActivity
// - Kênh "daivi/secure": Dart gọi "on" / "off" để bật / tắt chặn chụp màn hình (FLAG_SECURE), xem lib/services/screen_guard.dart
class MainActivity : FlutterFragmentActivity() {
    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "daivi/secure").setMethodCallHandler { call, result ->
            when (call.method) {
                "on" -> {
                    window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
                    result.success(null)
                }
                "off" -> {
                    window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
                    result.success(null)
                }
                else -> result.notImplemented()
            }
        }
    }
}
