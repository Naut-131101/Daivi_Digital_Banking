// Màu và kiểu chữ dùng chung, khớp với web DAIVI.
import 'package:flutter/material.dart';

// Lớp C: các màu dùng chung
class C {
  static const primary = Color(0xFF1450A8);
  static const deep = Color(0xFF0B2A6B);
  static const bg = Color(0xFFF3F6FB);
  static const text = Color(0xFF0B1A3D);
  static const muted = Color(0xFF586A8A);
  static const line = Color(0xFFD9E3F2);
  static const pale = Color(0xFFE8EFFA);
  static const ok = Color(0xFF1E9E62);
  static const okPale = Color(0xFFE3F6EC);
  static const warn = Color(0xFFB7791F);
  static const warnPale = Color(0xFFFFF4DC);
  static const bad = Color(0xFFC53030);
  static const badPale = Color(0xFFFDECEC);

  static const blueGradient = LinearGradient(
    begin: Alignment.topLeft,
    end: Alignment.bottomRight,
    colors: [deep, primary],
  );
}

// Hàm appTheme: giao diện chung của app (màu, nút, ô nhập)
ThemeData appTheme() {
  final base = ThemeData(
      useMaterial3: true,
      colorSchemeSeed: C.primary,
      scaffoldBackgroundColor: C.bg);
  return base.copyWith(
    appBarTheme: const AppBarTheme(
        backgroundColor: C.bg,
        foregroundColor: C.text,
        elevation: 0,
        centerTitle: false),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: Colors.white,
      contentPadding: const EdgeInsets.symmetric(horizontal: 14, vertical: 14),
      border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: const BorderSide(color: C.line)),
      enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: const BorderSide(color: C.line)),
      focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: const BorderSide(color: C.primary, width: 1.6)),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: C.primary,
        minimumSize: const Size.fromHeight(50),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
        textStyle: const TextStyle(fontSize: 16, fontWeight: FontWeight.w600),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        foregroundColor: C.primary,
        minimumSize: const Size.fromHeight(50),
        side: const BorderSide(color: C.line, width: 1.4),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
        textStyle: const TextStyle(fontSize: 16, fontWeight: FontWeight.w600),
      ),
    ),
  );
}
