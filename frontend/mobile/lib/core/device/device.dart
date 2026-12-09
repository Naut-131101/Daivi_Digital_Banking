// Mã thiết bị (app tự sinh ngẫu nhiên một lần, không dùng IMEI) và tên điện thoại.
import 'dart:io';
import 'dart:math';

import 'package:device_info_plus/device_info_plus.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

// Lớp DeviceId: mã và tên của điện thoại
class DeviceId {
  static const _store = FlutterSecureStorage();
  static String? _key;
  static String? _name;

  // Hàm key: lấy mã thiết bị (chưa có thì tạo mới và lưu lại)
  static Future<String> key() async {
    if (_key != null) return _key!;
    var k = await _store.read(key: 'device_key');
    if (k == null) {
      final r = Random.secure();
      k = 'app-${List.generate(16, (_) => r.nextInt(256).toRadixString(16).padLeft(2, '0')).join()}';
      await _store.write(key: 'device_key', value: k);
    }
    return _key = k;
  }

  // Hàm name: tên điện thoại (hãng + đời máy)
  static Future<String> name() async {
    if (_name != null) return _name!;
    final info = DeviceInfoPlugin();
    try {
      if (Platform.isAndroid) {
        final a = await info.androidInfo;
        _name = '${a.manufacturer} ${a.model}';
      } else if (Platform.isIOS) {
        final i = await info.iosInfo;
        _name = i.utsname.machine;
      }
    } catch (_) {}
    return _name ??= 'Điện thoại';
  }
}
