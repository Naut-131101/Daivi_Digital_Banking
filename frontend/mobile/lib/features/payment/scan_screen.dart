// Quét QR trên web DAIVI: mã eKYC (mở tài khoản trên máy tính) hoặc mã xác thực khuôn mặt (chuyển tiền trên web từ 10 triệu).
// Màn này được phép chụp màn hình (yêu cầu: chặn chụp màn hình trừ khi quét QR).
import 'package:flutter/material.dart';
import 'package:mobile_scanner/mobile_scanner.dart';
import '../../core/device/screen_guard.dart';

import '../../core/network/api.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../onboarding/ekyc_flow.dart';
import '../security/face_check_screen.dart';
import 'qr_pay_screen.dart';

// Màn ScanScreen: quét mã QR trên web DAIVI
class ScanScreen extends StatefulWidget {
  const ScanScreen({super.key});
  @override
  State<ScanScreen> createState() => _ScanScreenState();
}

// State của ScanScreen: giữ camera quét và trạng thái đang xử lý
class _ScanScreenState extends State<ScanScreen> {
  final _c = MobileScannerController(formats: const [BarcodeFormat.qrCode]);
  bool _handled = false;
  String _msg = '';

  @override
  void initState() {
    super.initState();
    ScreenProtector.preventScreenshotOff();
  }

  @override
  void dispose() {
    ScreenProtector.preventScreenshotOn();
    _c.dispose();
    super.dispose();
  }

  // Hàm _onDetect: camera đọc được mã thì xử lý (chỉ xử lý mã đầu tiên)
  Future<void> _onDetect(BarcodeCapture cap) async {
    if (_handled) return;
    final raw = cap.barcodes.isEmpty ? null : cap.barcodes.first.rawValue;
    if (raw == null) return;
    await _open(raw);
  }

  /// Hàm _devQr: máy ảo không quét được màn hình máy tính nên lấy mã QR web vừa tạo (API chỉ có khi backend chạy APP_ENV=dev).
  Future<void> _devQr([String kind = 'ekyc']) async {
    try {
      final d = await Api.call('/dev/$kind/latest-qr', method: 'GET');
      await _open(d['qr'].toString());
    } catch (_) {
      if (mounted) setState(() => _msg = trr(context, 'dev.qrNone'));
    }
  }

  // Hàm _open: xem mã là loại gì (eKYC, khuôn mặt, VietQR) rồi mở màn tương ứng
  Future<void> _open(String raw) async {
    if (_handled) return;
    // VietQR (NAPAS 247) của người nhận tiền: sang luồng thanh toán QR (U-19)
    if (parseVietQr(raw) != null) {
      _handled = true;
      await _c.stop();
      if (!mounted) return;
      await Navigator.of(context).pushReplacement(
          MaterialPageRoute(builder: (_) => QrPayScreen(payload: raw)));
      return;
    }
    final uri = Uri.tryParse(raw);
    final kind = (uri != null && uri.scheme == 'daivi') ? uri.host : '';
    final token =
        (kind == 'ekyc' || kind == 'face') ? uri!.queryParameters['t'] : null;
    if (token == null || token.isEmpty) {
      setState(() => _msg = trr(context, 'scan.bad'));
      return;
    }
    _handled = true;
    await _c.stop();
    if (!mounted) return;
    await Navigator.of(context).pushReplacement(MaterialPageRoute(
        builder: (_) => kind == 'face'
            ? FaceCheckScreen(token: token)
            : EkycFlow(token: token, fromWeb: true)));
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: Colors.black,
      appBar: AppBar(
          backgroundColor: Colors.black,
          foregroundColor: Colors.white,
          title: Text(tr(context, 'scan.title'))),
      body: Stack(children: [
        MobileScanner(controller: _c, onDetect: _onDetect),
        Center(
          child: Container(
            width: 250,
            height: 250,
            decoration: BoxDecoration(
                border: Border.all(color: C.primary, width: 3),
                borderRadius: BorderRadius.circular(20)),
          ),
        ),
        Positioned(
          left: 24,
          right: 24,
          bottom: 40,
          child: Column(children: [
            Text(tr(context, 'scan.sub'),
                textAlign: TextAlign.center,
                style: const TextStyle(color: Colors.white)),
            if (_msg.isNotEmpty)
              Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: Text(_msg,
                      style: const TextStyle(color: Color(0xFFFF9A9A)))),
            if (Api.devTools)
              Padding(
                padding: const EdgeInsets.only(top: 14),
                child: OutlinedButton.icon(
                  onPressed: _devQr,
                  icon: const Icon(Icons.developer_mode),
                  label: Text(tr(context, 'dev.qr')),
                  style: OutlinedButton.styleFrom(
                      foregroundColor: Colors.white,
                      side: const BorderSide(color: Colors.white54)),
                ),
              ),
            if (Api.devTools)
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: OutlinedButton.icon(
                  onPressed: () => _devQr('face'),
                  icon: const Icon(Icons.face_retouching_natural),
                  label: Text(tr(context, 'dev.faceQr')),
                  style: OutlinedButton.styleFrom(
                      foregroundColor: Colors.white,
                      side: const BorderSide(color: Colors.white54)),
                ),
              ),
          ]),
        ),
      ]),
    );
  }
}
