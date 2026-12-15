// Phiên đăng nhập của khách trên app.
// - Access token giữ trong bộ nhớ; refresh token lưu trong bộ nhớ an toàn của máy (Keystore / Keychain).
// - Không chạm màn hình 4 phút 30 giây thì hỏi "Phiên sắp hết hạn", đủ 5 phút thì tự đăng xuất (U-06).
// - App bị đưa xuống nền quá 5 phút thì cũng đăng xuất khi mở lại.
import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../network/api.dart';
import '../device/biometric.dart';
import '../device/device.dart';

/// Lớp LoginStep: kết quả từng bước đăng nhập, next = OTP | FACE | DONE
class LoginStep {
  final Map<String, dynamic> data;
  LoginStep(this.data);
  // Bước tiếp theo backend yêu cầu (không có thì coi như xong)
  String get next => data['next'] as String? ?? 'DONE';
  String? get mfaToken => data['mfa_token'] as String?;
  // Đăng nhập lần đầu bằng mật khẩu tạm thì phải kích hoạt
  bool get mustActivate => data['must_activate'] == true;
}

// Lớp Auth: trạng thái đăng nhập của khách (dùng chung cả app qua Provider)
class Auth extends ChangeNotifier {
  static const idleLimit = Duration(minutes: 5);
  static const idleWarn = Duration(seconds: 270);
  final _store = const FlutterSecureStorage();

  String? _access;
  Map<String, dynamic>? customer;
  bool mustActivate = false;
  bool firstTxFace = false;
  bool warning = false; // đang hiện hộp "Phiên sắp hết hạn"
  String?
      outReason; // idle | user | activated | replaced: để màn đăng nhập hiện thông báo
  bool replaced =
      false; // tài khoản vừa đăng nhập trên điện thoại khác: đang hiện popup trước khi về màn đăng nhập
  Timer? _sess; // hẹn giờ hỏi máy chủ phiên còn sống không
  DateTime _lastActive = DateTime.now();
  Timer? _timer;
  DateTime _lastPing = DateTime.now();

  // Đã đăng nhập xong chưa (có token và không phải kích hoạt)
  bool get loggedIn => _access != null && !mustActivate;
  String? get token => _access;

  // Hàm login: đăng nhập bằng tên đăng nhập + mật khẩu
  Future<LoginStep> login(String username, String password) async {
    final r = await Api.call('/customer/auth/login', body: {
      'username': username.trim(),
      'password': password,
      'channel': 'APP',
      'device_key': await DeviceId.key(),
      'device_name': await DeviceId.name(),
    });
    return _handle(r);
  }

  /// Hàm loginBiometric: U-11 đăng nhập bằng vân tay / khuôn mặt (điện thoại đã gắn và đã bật). Máy chủ báo đã tắt thì xóa khóa trên máy.
  Future<LoginStep> loginBiometric(String reason) async {
    final dev = await Biometric.device();
    try {
      final ch =
          await Api.call('/customer/auth/biometric/challenge', body: dev);
      if (!await Biometric.prompt(reason))
        throw ApiException(401, 'BIOMETRIC_CANCELLED', '');
      return _handle(await Api.call('/customer/auth/biometric/login', body: {
        ...dev,
        'challenge_id': ch['challenge_id'],
        'signature': await Biometric.sign(ch['nonce'] as String),
      }));
    } on ApiException catch (e) {
      if (['BIOMETRIC_UNAVAILABLE', 'BIOMETRIC_EXPIRED', 'BIOMETRIC_INVALID']
          .contains(e.code)) await Biometric.forget();
      rethrow;
    }
  }

  // Hàm verifyOtp: gửi mã OTP của bước đăng nhập
  Future<LoginStep> verifyOtp(String mfa, String otp) async =>
      _handle(await Api.call('/customer/auth/login/otp',
          body: {'mfa_token': mfa, 'otp': otp}));

  // Hàm resendOtp: gửi lại OTP đăng nhập
  Future<Map<String, dynamic>> resendOtp(String mfa) =>
      Api.call('/customer/auth/login/resend-otp', body: {'mfa_token': mfa});

  // Hàm verifyFace: gửi ảnh khuôn mặt của bước đăng nhập trên máy mới
  Future<LoginStep> verifyFace(String mfa, String faceBase64) async =>
      _handle(await Api.call('/customer/auth/login/face',
          body: {'mfa_token': mfa, 'face_image': faceBase64}));

  // Hàm _handle: xử lý kết quả đăng nhập, tới bước DONE thì lưu token và bắt đầu theo dõi thao tác
  Future<LoginStep> _handle(Map<String, dynamic> r) async {
    final step = LoginStep(r);
    if (step.next == 'DONE') {
      _access = r['access_token'] as String?;
      customer = r['customer'] as Map<String, dynamic>?;
      mustActivate = r['must_activate'] == true;
      firstTxFace = r['first_transaction_face'] == true;
      final rt = r['refresh_token'] as String?;
      if (rt != null) await _store.write(key: 'refresh_token', value: rt);
      outReason = null;
      replaced = false;
      if (!mustActivate) {
        _startIdle();
        _startSession();
      }
      notifyListeners();
    }
    return step;
  }

  // Hàm activate: kích hoạt tài khoản, xong thì phải đăng nhập lại
  Future<void> activate(Map<String, dynamic> body) async {
    await Api.call('/customer/auth/activate', body: body, token: _access);
    _access = null;
    mustActivate = false;
    outReason = 'activated';
    notifyListeners();
  }

  /// Hàm call: gọi API cần đăng nhập; access token hết hạn thì dùng refresh token lấy token mới rồi gọi lại.
  Future<Map<String, dynamic>> call(String path,
      {String method = 'GET', Map<String, dynamic>? body}) async {
    try {
      return await Api.call(path, method: method, body: body, token: _access);
    } on ApiException catch (e) {
      if (e.code == 'TOKEN_EXPIRED') {
        await _refresh();
        return Api.call(path, method: method, body: body, token: _access);
      }
      if (e.code == 'SESSION_REPLACED') _replaced();
      if ([
        'SESSION_IDLE_TIMEOUT',
        'SESSION_REVOKED',
        'TOKEN_INVALID',
        'ACCOUNT_LOCKED'
      ].contains(e.code)) {
        await _clear(e.code == 'SESSION_IDLE_TIMEOUT' ? 'idle' : 'user');
      }
      rethrow;
    }
  }

  // Hàm _refresh: lấy access token mới bằng refresh token
  Future<void> _refresh() async {
    final rt = await _store.read(key: 'refresh_token');
    if (rt == null) throw ApiException(401, 'SESSION_REVOKED', '');
    try {
      // U-12: gửi kèm mã thiết bị, máy chủ kiểm tra token có đúng của máy này không
      final r = await Api.call('/customer/auth/refresh',
          body: {'refresh_token': rt, 'device_key': await DeviceId.key()});
      _access = r['access_token'] as String?;
      await _store.write(
          key: 'refresh_token', value: r['refresh_token'] as String);
    } on ApiException catch (e) {
      if (e.code == 'SESSION_REPLACED') {
        _replaced();
      } else {
        await _clear('user');
      }
      rethrow;
    }
  }

  // Hàm logout: đăng xuất (USER = khách bấm, IDLE = hết thời gian không thao tác)
  Future<void> logout({String reason = 'USER'}) async {
    try {
      await Api.call('/customer/auth/logout',
          body: {'reason': reason}, token: _access);
    } catch (_) {}
    await _clear(reason == 'IDLE' ? 'idle' : 'user');
  }

  // Hàm _clear: xóa phiên trên máy và báo cho giao diện
  Future<void> _clear(String reason) async {
    _timer?.cancel();
    _sess?.cancel();
    replaced = false;
    _access = null;
    customer = null;
    warning = false;
    mustActivate = false;
    outReason = reason;
    await _store.delete(key: 'refresh_token');
    notifyListeners();
  }

  // ---------- Theo dõi thao tác ----------

  /// Hàm touch: gọi mỗi khi khách chạm màn hình
  void touch() {
    if (!loggedIn || warning) return;
    _lastActive = DateTime.now();
    // Đang thao tác: mỗi phút báo máy chủ một lần để phiên phía máy chủ không hết hạn
    if (DateTime.now().difference(_lastPing) > const Duration(minutes: 1)) {
      _lastPing = DateTime.now();
      call('/customer/me').catchError((_) => <String, dynamic>{});
    }
  }

  // Hàm stayActive: khách bấm "Tiếp tục" trên hộp "Phiên sắp hết hạn"
  void stayActive() {
    warning = false;
    _lastActive = DateTime.now();
    _lastPing = DateTime.now();
    notifyListeners();
    call('/customer/me').catchError((_) => <String, dynamic>{});
  }

  /// Hàm resumed: app quay lại từ nền, quá 5 phút thì đăng xuất
  void resumed() {
    if (loggedIn && DateTime.now().difference(_lastActive) >= idleLimit) {
      logout(reason: 'IDLE');
    } else {
      _checkSession();
    }
  }

  // ---------- Phiên bị thay (đăng nhập trên điện thoại khác) ----------

  // Hàm _startSession: cứ 5 giây hỏi máy chủ phiên còn sống không (không tính là thao tác, không gia hạn phiên)
  void _startSession() {
    _sess?.cancel();
    _sess = Timer.periodic(const Duration(seconds: 5), (_) => _checkSession());
  }

  // Hàm _checkSession: hỏi GET /session/status; phiên bị thay thì hiện popup, bị thu hồi / khóa thì về màn đăng nhập
  Future<void> _checkSession() async {
    if (_access == null || replaced) return;
    try {
      await Api.call('/session/status', method: 'GET', token: _access);
    } on ApiException catch (e) {
      if (e.code == 'SESSION_REPLACED') {
        _replaced();
      } else if (e.code == 'SESSION_REVOKED' || e.code == 'ACCOUNT_LOCKED') {
        await _clear('user');
      }
    }
  }

  // Hàm _replaced: dừng theo dõi và bật popup "Phiên đăng nhập đã kết thúc"
  void _replaced() {
    if (replaced) return;
    replaced = true;
    warning = false;
    _timer?.cancel();
    _sess?.cancel();
    notifyListeners();
  }

  /// Hàm endReplaced: popup hết 3 giây hoặc khách bấm "Đăng nhập lại" thì xóa phiên và về màn đăng nhập
  Future<void> endReplaced() => _clear('replaced');

  // Hàm _startIdle: mỗi giây kiểm tra thời gian không thao tác
  void _startIdle() {
    _lastActive = DateTime.now();
    _timer?.cancel();
    _timer = Timer.periodic(const Duration(seconds: 1), (_) {
      final idle = DateTime.now().difference(_lastActive);
      if (idle >= idleLimit) {
        logout(reason: 'IDLE');
      } else if (idle >= idleWarn && !warning) {
        warning = true;
        notifyListeners();
      }
    });
  }

  // Số giây còn lại trước khi tự đăng xuất (0 đến 300)
  int get idleLeft => (idleLimit - DateTime.now().difference(_lastActive))
      .inSeconds
      .clamp(0, 300);
}
