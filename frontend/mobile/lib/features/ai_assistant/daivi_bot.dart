// Robot DAIVI AI có cử động (chốt 07/12), giống bản web (frontend/web/src/features/ai-assistant/DaiviBot.tsx + botFaces.ts).
// Robot ghép từ các lớp tách ra từ ảnh gốc: thân (đã bỏ hai tay và logo), logo D trên bụng, vỏ đầu (đã bỏ tấm kính), tấm kính mặt, một cánh tay (tay phải là tay
// trái lật lại), bóng dưới chân. Nét mặt vẽ bằng hình, phát sáng như mắt gốc.
// Cử động: xoay cả người qua trái, qua phải; 10 giây một lần người xoay một bên còn đầu quay ngược bên kia khoảng 3 giây; bay lên xuống, hai tay đung đưa, khoảng 5 giây vẫy tay chào một lần,
// 2,5 giây đổi nét mặt một lần (bình thường, cười híp mắt, ngạc nhiên, nháy mắt, mắt trái tim, cười tươi, suy nghĩ), xen kẽ chớp mắt.
// Nhấn giữ thì vẫy tay và nháy mắt. Máy bật "giảm chuyển động" thì robot đứng yên.
import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter/scheduler.dart';

const _waveEvery = 5.0, _waveS = 2.2, _faceEvery = 2.5;
const _eye = Color(0xFFB4EEF3), _cheek = Color(0xFFC98AAE);
double _rad(double d) => d * math.pi / 180;

// Lớp _P: một bộ phận trên mặt (cùng bộ số với botFaces.ts bên web)
class _P {
  final String k; // eye, arc, ring, heart, open, cheek
  final double x,
      y,
      a,
      b; // eye/cheek: rx, ry; arc/open: w, h; ring: r; heart: s
  const _P(this.k, this.x, this.y, this.a, [this.b = 0]);
}

const _cheeks = [_P('cheek', 151, 132, 8, 4), _P('cheek', 219, 129, 5.5, 3.5)];
const _eyeL = _P('eye', 170, 108, 9, 15),
    _eyeR = _P('eye', 206, 107, 7.5, 14.5);
const _happyL = _P('arc', 170, 111, 20, -8),
    _happyR = _P('arc', 206, 110, 16, -7);
const _faces = <String, List<_P>>{
  'binh-thuong': [_eyeL, _eyeR, _P('arc', 190, 136, 20, 5), ..._cheeks],
  'vui': [_happyL, _happyR, _P('arc', 190, 135, 22, 7), ..._cheeks],
  'ngac-nhien': [
    _P('eye', 170, 108, 10.5, 17),
    _P('eye', 206, 107, 9, 16.5),
    _P('ring', 190, 141, 5),
    ..._cheeks
  ],
  'nhay-mat': [_eyeL, _happyR, _P('arc', 190, 136, 22, 6), ..._cheeks],
  'tim': [
    _P('heart', 170, 109, 12),
    _P('heart', 206, 108, 10),
    _P('arc', 190, 137, 20, 6),
    ..._cheeks
  ],
  'cuoi-to': [_happyL, _happyR, _P('open', 190, 133, 24, 13), ..._cheeks],
  'suy-nghi': [
    _P('eye', 173, 102, 8, 13),
    _P('eye', 208, 101, 6.5, 12.5),
    _P('arc', 191, 139, 13, -1),
    ..._cheeks
  ],
};
const _cycle = [
  'binh-thuong',
  'vui',
  'ngac-nhien',
  'nhay-mat',
  'tim',
  'cuoi-to',
  'suy-nghi'
];

// Lớp _FacePainter: vẽ nét mặt trong tấm kính, có quầng sáng; blink = 1 là mở mắt, nhỏ dần là nhắm
class _FacePainter extends CustomPainter {
  final String face;
  final double blink, dx, dy;
  _FacePainter(this.face, this.blink, this.dx, this.dy);

  @override
  void paint(Canvas c, Size size) {
    c.save();
    // cắt theo tấm kính (elip nghiêng 30 độ)
    c.translate(177.5, 117.4);
    c.rotate(_rad(30));
    c.clipPath(Path()
      ..addOval(Rect.fromCenter(center: Offset.zero, width: 91, height: 105)));
    c.rotate(-_rad(30));
    c.translate(-177.5 + dx, -117.4 + dy);
    for (final glow in [true, false]) {
      final fill = Paint()..color = _eye;
      final line = Paint()
        ..color = _eye
        ..style = PaintingStyle.stroke
        ..strokeCap = StrokeCap.round
        ..strokeWidth = 4.2;
      if (glow) {
        fill.maskFilter = const MaskFilter.blur(BlurStyle.normal, 3);
        line.maskFilter = const MaskFilter.blur(BlurStyle.normal, 3);
      }
      for (final p in _faces[face]!) {
        switch (p.k) {
          case 'eye':
            final r = Rect.fromCenter(
                center: Offset(p.x, p.y),
                width: p.a * 2,
                height: p.b * 2 * blink);
            c.drawOval(r, fill);
            if (!glow && blink > 0.5) {
              c.drawOval(
                  Rect.fromCenter(
                      center: Offset(p.x - p.a * .32, p.y - p.b * .42),
                      width: p.a * .56,
                      height: p.b * .4),
                  Paint()..color = Colors.white.withValues(alpha: .85));
            }
          case 'arc':
            c.drawPath(
                Path()
                  ..moveTo(p.x - p.a / 2, p.y)
                  ..quadraticBezierTo(p.x, p.y + p.b * 2, p.x + p.a / 2, p.y),
                line);
          case 'ring':
            c.drawOval(
                Rect.fromCenter(
                    center: Offset(p.x, p.y),
                    width: p.a * 2,
                    height: p.a * 2.3),
                line..strokeWidth = 3.6);
          case 'heart':
            final s = p.a, x = p.x, y = p.y;
            c.drawPath(
                Path()
                  ..moveTo(x, y + s * .9)
                  ..cubicTo(
                      x - s * 1.4, y, x - s * .9, y - s * 1.1, x, y - s * .45)
                  ..cubicTo(
                      x + s * .9, y - s * 1.1, x + s * 1.4, y, x, y + s * .9),
                fill);
          case 'open':
            c.drawArc(
                Rect.fromCenter(
                    center: Offset(p.x, p.y), width: p.a, height: p.b * 2),
                0,
                math.pi,
                true,
                fill);
          case 'cheek':
            if (!glow) {
              c.drawOval(
                  Rect.fromCenter(
                      center: Offset(p.x, p.y),
                      width: p.a * 2,
                      height: p.b * 2),
                  Paint()
                    ..color = _cheek.withValues(alpha: .75)
                    ..maskFilter =
                        const MaskFilter.blur(BlurStyle.normal, 1.5));
            }
        }
      }
    }
    c.restore();
  }

  @override
  bool shouldRepaint(_FacePainter o) =>
      o.face != face || o.blink != blink || o.dx != dx || o.dy != dy;
}

// Widget DaiviBot: vẽ robot trong khung 282 x 360 (theo ảnh gốc), co giãn vừa ô chứa
class DaiviBot extends StatefulWidget {
  final String mood; // binh-thuong (tự đổi nét mặt), vui, suy-nghi, nhay-mat
  final bool pressed; // đang nhấn giữ: vẫy tay và nháy mắt
  const DaiviBot({super.key, this.mood = 'binh-thuong', this.pressed = false});
  @override
  State<DaiviBot> createState() => _DaiviBotState();
}

// State của DaiviBot: mỗi khung hình tính lại tư thế và nét mặt
class _DaiviBotState extends State<DaiviBot>
    with SingleTickerProviderStateMixin {
  late final Ticker _ticker;
  final _rnd = math.Random();
  double _t = 0,
      _waveFrom = 0.6 - _waveEvery,
      _nextWave = 0.6,
      _blinkAt = 1.6,
      _blinkEnd = 0;

  @override
  void initState() {
    super.initState();
    _ticker = createTicker((d) => setState(() => _t = d.inMicroseconds / 1e6))
      ..start();
  }

  @override
  void didUpdateWidget(DaiviBot old) {
    super.didUpdateWidget(old);
    if (widget.pressed && !old.pressed && _t - _waveFrom > _waveS) {
      _waveFrom = _t;
      _nextWave = _t + _waveEvery;
    }
  }

  @override
  void dispose() {
    _ticker.dispose();
    super.dispose();
  }

  // Hàm _arm: một cánh tay, xoay quanh vai; mirror = true là tay phải (lật ảnh tay trái)
  Widget _arm(double angle, {bool mirror = false}) {
    Widget img = Image.asset('assets/images/ai-tay.png',
        width: 33, height: 74, fit: BoxFit.fill);
    if (mirror) img = Transform.flip(flipX: true, child: img);
    // vai nằm ở điểm (28, 4) của ảnh tay (ảnh lật thì là (5, 4)); origin tính từ tâm ảnh
    return Transform.rotate(
        angle: _rad(angle),
        origin: Offset(mirror ? -11.5 : 11.5, -33),
        child: img);
  }

  @override
  Widget build(BuildContext context) {
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    final t = _t;
    if (!still) {
      if (t > _nextWave) {
        _waveFrom = t;
        _nextWave = t + _waveEvery;
      }
      if (t > _blinkAt) {
        _blinkEnd = t + 0.16;
        _blinkAt = t + 2.2 + _rnd.nextDouble() * 2;
      }
    }
    final w = t - _waveFrom, waving = !still && w >= 0 && w < _waveS;
    final env = waving ? math.sin(w / _waveS * math.pi) : 0.0;
    final b = still
        ? 0.0
        : math.sin(t *
            1.5); // hướng của người: -1 trái ... 1 phải, chu kỳ khoảng 4,2 giây
    // đầu: bình thường quay cùng hướng người; 10 giây một lần quay ngược hướng người khoảng 3 giây
    double ease(double x) => 0.5 - 0.5 * math.cos(math.pi * x.clamp(0.0, 1.0));
    final ph = t % 10;
    final c = still
        ? 1.0
        : ph < 6
            ? 1.0
            : ph < 7
                ? 1 - 2 * ease(ph - 6)
                : ph < 9
                    ? -1.0
                    : -1 + 2 * ease(ph - 9);
    final h = b * c, rel = h - b;
    final bob = still ? 0.0 : math.sin(t * 2.2) * 5;
    final tilt = b * 4 + env * math.sin(w * 7) * 1.5;
    final rest = -148 + (still ? 0 : math.sin(t * 1.7) * 5),
        wave = -128 + math.sin(w * math.pi * 2 * 1.8) * 26;
    final armR = rest * (1 - env) + wave * env;
    final armL =
        still ? 0.0 : math.sin(t * 1.7 + 1.2) * 6 + env * math.sin(w * 9) * 5;
    final face = widget.pressed
        ? 'nhay-mat'
        : widget.mood != 'binh-thuong'
            ? widget.mood
            : still
                ? 'binh-thuong'
                : _cycle[(t / _faceEvery).floor() % _cycle.length];
    final blink = (!still && t < _blinkEnd) ? 0.12 : 1.0;
    final s = 1 - bob * 0.012;
    // thứ tự giống bản web: xoay quanh chân (146, 300), dời ngang nhẹ, bay lên xuống
    final body = Matrix4.identity()
      ..translate(b * 3, bob)
      ..translate(146.0, 300.0)
      ..rotateZ(_rad(tilt))
      ..translate(-146.0, -300.0);
    // Robot tròn nên khi xoay viền thân và đầu không hẹp lại; chỉ logo D và tấm kính mặt trượt theo mặt cầu
    // (vị trí theo sin, bề ngang co theo cos) giống vật 3D thật. Ảnh gốc hơi quay sang phải nên lấy 10 độ làm tư thế nghỉ,
    // quay đều hai bên quanh đó: thân dưới từ -20 tới 40 độ, đầu từ -12 tới 32 độ.
    // 07/12 (10:20): bản web đã chuyển sang robot 3D thật; bản app tạm KHÔNG giả xoay (giả xoay làm méo mặt và chữ D),
    // chỉ nghiêng người, bay, vẫy tay, đổi nét mặt. Robot 3D cho app làm ở bước sau.
    final logo = Matrix4.identity();
    final head = Matrix4.identity()
      ..translate(rel * 2, 0.0)
      ..translate(146.0, 190.0)
      ..rotateZ(_rad(rel * 3))
      ..translate(-146.0, -190.0);
    final visor = Matrix4.identity();
    return FittedBox(
      child: SizedBox(
        width: 282,
        height: 360,
        child: Stack(clipBehavior: Clip.none, children: [
          Positioned(
            left: 13 + b * 6,
            top: 296,
            width: 179,
            height: 56,
            child: Opacity(
              opacity: (0.9 - bob * 0.03).clamp(0, 1),
              child: Transform.scale(
                  scale: s,
                  child: Image.asset('assets/images/ai-bong.png',
                      fit: BoxFit.fill)),
            ),
          ),
          Positioned.fill(
            child: Transform(
              transform: body,
              child: Stack(clipBehavior: Clip.none, children: [
                Positioned(
                    left: 91 - 28,
                    top: 211 - 4,
                    width: 33,
                    height: 74,
                    child: _arm(armL)),
                Positioned(
                    left: 211 - 5,
                    top: 211 - 4,
                    width: 33,
                    height: 74,
                    child: _arm(armR, mirror: true)),
                Positioned.fill(
                    child: Image.asset('assets/images/ai-than.png',
                        fit: BoxFit.fill)),
                Positioned.fill(
                    child: Transform(
                        transform: logo,
                        child: Image.asset('assets/images/ai-logo.png',
                            fit: BoxFit.fill))),
                Positioned.fill(
                  child: Transform(
                    transform: head,
                    child: Stack(children: [
                      Positioned.fill(
                          child: Image.asset('assets/images/ai-dau.png',
                              fit: BoxFit.fill)),
                      Positioned.fill(
                        child: Transform(
                          transform: visor,
                          child: Stack(children: [
                            Positioned.fill(
                                child: Image.asset('assets/images/ai-kinh.png',
                                    fit: BoxFit.fill)),
                            Positioned.fill(
                              child: AnimatedSwitcher(
                                duration: const Duration(milliseconds: 250),
                                child: CustomPaint(
                                    key: ValueKey(face),
                                    painter:
                                        _FacePainter(face, blink, h * 3, 0)),
                              ),
                            ),
                          ]),
                        ),
                      ),
                    ]),
                  ),
                ),
              ]),
            ),
          ),
        ]),
      ),
    );
  }
}
