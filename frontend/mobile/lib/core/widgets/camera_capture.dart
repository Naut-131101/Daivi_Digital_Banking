// Màn chụp ảnh bằng camera: CCCD (camera sau, khung chữ nhật) hoặc khuôn mặt (camera trước, khung oval).
// Trả về ảnh JPEG dạng base64 qua Navigator.pop, hoặc null nếu khách bấm quay lại.
import 'dart:convert';

import 'package:camera/camera.dart';
import 'package:flutter/material.dart';

import '../l10n/l10n.dart';
import '../theme/app_theme.dart';

// Màn CaptureScreen: chụp ảnh (face = true là khuôn mặt, false là CCCD)
class CaptureScreen extends StatefulWidget {
  final bool face;
  final String title;
  final String hint;
  const CaptureScreen(
      {super.key, required this.face, required this.title, required this.hint});

  /// Hàm open: mở màn chụp, trả về base64 của ảnh (null nếu hủy)
  static Future<String?> open(BuildContext context,
          {required bool face, required String title, required String hint}) =>
      Navigator.of(context).push<String>(MaterialPageRoute(
          builder: (_) => CaptureScreen(face: face, title: title, hint: hint)));

  @override
  State<CaptureScreen> createState() => _CaptureScreenState();
}

// State của CaptureScreen: giữ camera và trạng thái
class _CaptureScreenState extends State<CaptureScreen> {
  CameraController? _c;
  String _err = '';
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _init();
  }

  // Hàm _init: mở camera trước (khuôn mặt) hoặc camera sau (CCCD)
  Future<void> _init() async {
    try {
      final cams = await availableCameras();
      final want =
          widget.face ? CameraLensDirection.front : CameraLensDirection.back;
      final cam = cams.firstWhere((c) => c.lensDirection == want,
          orElse: () => cams.first);
      final c = CameraController(cam, ResolutionPreset.medium,
          enableAudio: false, imageFormatGroup: ImageFormatGroup.jpeg);
      await c.initialize();
      if (!mounted) return c.dispose();
      setState(() => _c = c);
    } catch (_) {
      if (mounted) setState(() => _err = trr(context, 'face.noCamera'));
    }
  }

  @override
  void dispose() {
    _c?.dispose();
    super.dispose();
  }

  // Hàm _shoot: chụp ảnh, đổi sang base64 rồi đóng màn và trả ảnh về
  Future<void> _shoot() async {
    final c = _c;
    if (c == null || _busy) return;
    setState(() => _busy = true);
    try {
      final f = await c.takePicture();
      final bytes = await f.readAsBytes();
      if (mounted) Navigator.of(context).pop(base64Encode(bytes));
    } catch (_) {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = _c;
    return Scaffold(
      backgroundColor: Colors.black,
      appBar: AppBar(
          backgroundColor: Colors.black,
          foregroundColor: Colors.white,
          title: Text(widget.title)),
      body: Column(children: [
        Expanded(
          child: _err.isNotEmpty
              ? Center(
                  child: Padding(
                      padding: const EdgeInsets.all(24),
                      child: Text(_err,
                          style: const TextStyle(color: Colors.white),
                          textAlign: TextAlign.center)))
              : c == null
                  ? const Center(
                      child: CircularProgressIndicator(color: Colors.white))
                  : Stack(fit: StackFit.expand, children: [
                      FittedBox(
                        fit: BoxFit.cover,
                        child: SizedBox(
                            width: c.value.previewSize?.height ?? 720,
                            height: c.value.previewSize?.width ?? 1280,
                            child: CameraPreview(c)),
                      ),
                      CustomPaint(painter: _Frame(widget.face)),
                    ]),
        ),
        Container(
          color: Colors.black,
          padding: const EdgeInsets.fromLTRB(24, 16, 24, 28),
          child: Column(children: [
            Text(widget.hint,
                style: const TextStyle(color: Colors.white70, height: 1.4),
                textAlign: TextAlign.center),
            const SizedBox(height: 18),
            GestureDetector(
              onTap: _shoot,
              child: Container(
                width: 74,
                height: 74,
                decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    border: Border.all(color: Colors.white, width: 4)),
                child: Center(
                  child: _busy
                      ? const CircularProgressIndicator(color: Colors.white)
                      : Container(
                          width: 56,
                          height: 56,
                          decoration: const BoxDecoration(
                              shape: BoxShape.circle, color: Colors.white)),
                ),
              ),
            ),
          ]),
        ),
      ]),
    );
  }
}

/// Lớp _Frame: vẽ lớp tối với ô trống ở giữa, oval cho khuôn mặt, chữ nhật tỉ lệ thẻ cho CCCD
class _Frame extends CustomPainter {
  final bool face;
  _Frame(this.face);
  @override
  void paint(Canvas canvas, Size s) {
    final Rect hole;
    if (face) {
      final w = s.width * .68;
      hole = Rect.fromCenter(
          center: Offset(s.width / 2, s.height * .45),
          width: w,
          height: w * 1.3);
    } else {
      final w = s.width * .88;
      hole = Rect.fromCenter(
          center: Offset(s.width / 2, s.height / 2),
          width: w,
          height: w / 1.586);
    }
    final shape = face
        ? (Path()..addOval(hole))
        : (Path()
          ..addRRect(RRect.fromRectAndRadius(hole, const Radius.circular(16))));
    final dim = Path.combine(
        PathOperation.difference, Path()..addRect(Offset.zero & s), shape);
    canvas.drawPath(dim, Paint()..color = Colors.black.withValues(alpha: .55));
    canvas.drawPath(
        shape,
        Paint()
          ..color = C.primary
          ..style = PaintingStyle.stroke
          ..strokeWidth = 3);
  }

  @override
  bool shouldRepaint(_Frame old) => old.face != face;
}
