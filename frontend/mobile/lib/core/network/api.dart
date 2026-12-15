// Gọi API backend Go. Backend trả {"data": ...} khi thành công, {"error": {"code", "message"}} khi lỗi.
import 'dart:convert';

import 'package:flutter_dotenv/flutter_dotenv.dart';
import 'package:http/http.dart' as http;

// Lớp ApiException: lỗi trả về từ API (mã HTTP, mã lỗi, câu báo lỗi)
class ApiException implements Exception {
  final int status;
  final String code;
  final String message;
  final Map<String, dynamic>
      details; // lỗi từng ô nhập (VALIDATION_ERROR), ví dụ {"subject": "Tiêu đề từ 5 đến 120 ký tự"}
  ApiException(this.status, this.code, this.message, [this.details = const {}]);
  @override
  String toString() => message;
}

// Lớp Api: các hàm gọi API dùng chung
class Api {
  // Hàm base: địa chỉ backend (bỏ dấu / ở cuối)
  static String get base =>
      (dotenv.maybeGet('API_URL') ?? 'http://10.0.2.2:8080')
          .replaceAll(RegExp(r'/+$'), '');

  /// Hàm devTools: DEV_TOOLS=true trong .env thì hiện lối phụ để test trên máy ảo (chip giả lập, lấy mã QR web). Demo điện thoại thật thì đặt false.
  static bool get devTools =>
      (dotenv.maybeGet('DEV_TOOLS') ?? 'false').toLowerCase() == 'true';

  /// Hàm chipSim: CHIP_SIM=true thì ở bước đọc chip CCCD có thêm nút dùng chip giả lập (cho người thử không muốn đưa CCCD thật)
  static bool get chipSim =>
      devTools ||
      (dotenv.maybeGet('CHIP_SIM') ?? 'false').toLowerCase() == 'true';
  // Hàm web: địa chỉ trang web DAIVI (dùng để mở trang VNeID giả lập)
  static String get web =>
      (dotenv.maybeGet('WEB_URL') ?? 'http://10.0.2.2:3000')
          .replaceAll(RegExp(r'/+$'), '');

  /// Hàm call: gọi API, method là GET, POST, PUT hoặc DELETE, body là Map (tự chuyển JSON), token là access token nếu cần đăng nhập.
  static Future<Map<String, dynamic>> call(String path,
      {String method = 'POST',
      Map<String, dynamic>? body,
      String? token}) async {
    final uri = Uri.parse('$base/api/v1$path');
    final headers = {
      'Content-Type': 'application/json',
      'Accept': 'application/json'
    };
    if (token != null) headers['Authorization'] = 'Bearer $token';
    http.Response res;
    try {
      res = switch (method) {
        'GET' => await http
            .get(uri, headers: headers)
            .timeout(const Duration(seconds: 20)),
        'DELETE' => await http
            .delete(uri, headers: headers)
            .timeout(const Duration(seconds: 20)),
        'PUT' => await http
            .put(uri, headers: headers, body: jsonEncode(body ?? {}))
            .timeout(const Duration(seconds: 30)),
        _ => await http
            .post(uri, headers: headers, body: jsonEncode(body ?? {}))
            .timeout(const Duration(seconds: 30)),
      };
    } catch (_) {
      throw ApiException(0, 'NETWORK_ERROR', '');
    }
    Map<String, dynamic>? json;
    try {
      json = jsonDecode(utf8.decode(res.bodyBytes)) as Map<String, dynamic>;
    } catch (_) {}
    if (res.statusCode >= 400 || json == null || json['data'] == null) {
      final e = (json?['error'] as Map<String, dynamic>?) ?? {};
      final det = e['details'];
      throw ApiException(
          res.statusCode,
          (e['code'] ?? 'INTERNAL_ERROR').toString(),
          (e['message'] ?? '').toString(),
          det is Map<String, dynamic> ? det : const {});
    }
    final d = json['data'];
    return d is Map<String, dynamic> ? d : {'value': d};
  }
}
