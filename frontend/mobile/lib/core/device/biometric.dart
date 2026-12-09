// U-11 Đăng nhập sinh trắc học trên điện thoại đã gắn.
// - Bật: app tạo cặp khóa Ed25519, khóa riêng (seed) cất trong bộ nhớ an toàn (Keystore / Keychain),
//   chỉ gửi khóa công khai lên máy chủ (sau khi khách nhập mật khẩu + OTP).
// - Đăng nhập: xin thử thách (nonce, hạn 2 phút) → quét vân tay / khuôn mặt → lấy khóa riêng ký nonce → gửi chữ ký.
// - Máy chủ tự tắt khi đổi / đặt lại mật khẩu, gỡ điện thoại hoặc 30 ngày không dùng; khi đó app xóa khóa trên máy.
import 'dart:convert';

import 'package:cryptography/cryptography.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:local_auth/local_auth.dart';

import 'device.dart';

// Lớp Biometric: các hàm đăng nhập sinh trắc học
class Biometric {
  static const _store = FlutterSecureStorage();
  static final _auth = LocalAuthentication();
  static final _algo = Ed25519();

  /// Hàm available: máy có cảm biến và đã cài vân tay / khuôn mặt chưa
  static Future<bool> available() async {
    try {
      return await _auth.canCheckBiometrics &&
          (await _auth.getAvailableBiometrics()).isNotEmpty;
    } catch (_) {
      return false;
    }
  }

  /// Hàm enabled: máy này đã bật đăng nhập sinh trắc học chưa (có khóa riêng trong bộ nhớ an toàn)
  static Future<bool> enabled() async =>
      (await _store.read(key: 'bio_seed')) != null;
  // Hàm user: tên đăng nhập đã bật sinh trắc học trên máy này
  static Future<String?> user() => _store.read(key: 'bio_user');

  /// Hàm prompt: hỏi vân tay / khuôn mặt của chủ máy
  static Future<bool> prompt(String reason) async {
    try {
      return await _auth.authenticate(
          localizedReason: reason,
          options: const AuthenticationOptions(
              biometricOnly: true, stickyAuth: true));
    } catch (_) {
      return false;
    }
  }

  /// Hàm newKey: tạo khóa mới, trả khóa công khai (base64) để gửi lên máy chủ. Lưu seed sau khi máy chủ nhận.
  static Future<(String pub, String seed)> newKey() async {
    final kp = await _algo.newKeyPair();
    final pub = await kp.extractPublicKey();
    final seed = await kp.extractPrivateKeyBytes();
    return (base64Encode(pub.bytes), base64Encode(seed));
  }

  // Hàm save: lưu khóa riêng và tên đăng nhập vào bộ nhớ an toàn
  static Future<void> save(String seed, String username) async {
    await _store.write(key: 'bio_seed', value: seed);
    await _store.write(key: 'bio_user', value: username);
  }

  // Hàm forget: xóa khóa trên máy
  static Future<void> forget() async {
    await _store.delete(key: 'bio_seed');
    await _store.delete(key: 'bio_user');
  }

  /// Hàm sign: ký nonce bằng khóa riêng (chỉ gọi sau khi prompt() thành công)
  static Future<String> sign(String nonce) async {
    final seed = await _store.read(key: 'bio_seed');
    if (seed == null) throw StateError('no key');
    final kp = await _algo.newKeyPairFromSeed(base64Decode(seed));
    final sig = await _algo.sign(utf8.encode(nonce), keyPair: kp);
    return base64Encode(sig.bytes);
  }

  static Future<Map<String, String>> device() async => {
        'device_key': await DeviceId.key(),
        'device_name': await DeviceId.name()
      };
}
