// Trợ lý DAIVI AI trong app (thêm 06/12): nút nổi là cả con robot DAIVI AI (không có khung tròn).
// 07/12: robot có cử động (xoay người, bay, vẫy tay 5 giây một lần, 2,5 giây đổi nét mặt), xem daivi_bot.dart.
// Bấm vào thì mở khung chat từ dưới lên. Robot đổi nét mặt: chờ thì bình thường, đang trả lời thì suy nghĩ,
// trả lời xong thì cười 2 giây. Câu trả lời là mẫu cho câu hỏi thường gặp, giống bản web (sau này nối API trợ lý thật).
import 'dart:async';

import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import 'daivi_bot.dart';

// Hàm aiImg: đường dẫn ảnh robot theo nét mặt (vui, binh-thuong, suy-nghi, nhay-mat)
String aiImg(String mood) => 'assets/images/ai-$mood.png';

// Widget AiFab: hình robot DAIVI AI bấm được (AiOverlay dùng để đặt trên mọi màn)
class AiFab extends StatefulWidget {
  final VoidCallback? onTap; // null thì tự mở khung chat
  const AiFab({super.key, this.onTap});
  @override
  State<AiFab> createState() => _AiFabState();
}

// State của AiFab: nhấn giữ thì robot vẫy tay và nháy mắt
class _AiFabState extends State<AiFab> {
  bool _wink = false;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      label: tr(context, 'ai.open'),
      child: GestureDetector(
        onTapDown: (_) => setState(() => _wink = true),
        onTapCancel: () => setState(() => _wink = false),
        onTap: () {
          setState(() => _wink = false);
          if (widget.onTap != null) {
            widget.onTap!();
          } else {
            showAiChat(context);
          }
        },
        // cả con robot, không có nền tròn; nhấn giữ thì robot vẫy tay và nháy mắt
        child: SizedBox(width: 72, height: 90, child: DaiviBot(pressed: _wink)),
      ),
    );
  }
}

// Widget AiOverlay (06/12 tối): robot DAIVI AI nổi trên MỌI màn của app (gắn ở MaterialApp.builder trong main.dart).
// Mặc định góc phải dưới. Khách kéo (rê ngón tay) để dời robot sang chỗ khác cho khỏi che chữ; vị trí được lưu,
// lần sau mở app vẫn ở chỗ đó. Chạm đúp để đưa robot về góc cũ. Lúc khung chat đang mở thì ẩn robot.
class AiOverlay extends StatefulWidget {
  final GlobalKey<NavigatorState> navKey;
  const AiOverlay({super.key, required this.navKey});
  @override
  State<AiOverlay> createState() => _AiOverlayState();
}

class _AiOverlayState extends State<AiOverlay> {
  static const _w = 72.0, _h = 90.0;
  Offset? _pos; // góc trên trái của robot; null = góc mặc định
  bool _chat = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  // Hàm _load: đọc vị trí đã lưu (lưu theo tỉ lệ màn hình để đổi máy, xoay màn vẫn đúng chỗ)
  Future<void> _load() async {
    final p = await SharedPreferences.getInstance();
    final x = p.getDouble('ai_pos_x'), y = p.getDouble('ai_pos_y');
    if (x != null && y != null && mounted) {
      final s = MediaQuery.sizeOf(context);
      setState(() => _pos = Offset(x * s.width, y * s.height));
    }
  }

  // Hàm _save: lưu vị trí hoặc xóa (null) khi về góc mặc định
  Future<void> _save(Size s) async {
    final p = await SharedPreferences.getInstance();
    if (_pos == null) {
      await p.remove('ai_pos_x');
      await p.remove('ai_pos_y');
    } else {
      await p.setDouble('ai_pos_x', _pos!.dx / s.width);
      await p.setDouble('ai_pos_y', _pos!.dy / s.height);
    }
  }

  // Hàm _fit: giữ robot trong màn hình, chừa tai thỏ và thanh điều hướng
  Offset _fit(Offset o, Size s, EdgeInsets pad) => Offset(
        o.dx.clamp(8.0, s.width - _w - 8).toDouble(),
        o.dy.clamp(pad.top + 8, s.height - _h - pad.bottom - 8).toDouble(),
      );

  Future<void> _open() async {
    final ctx = widget.navKey.currentContext;
    if (ctx == null) return;
    setState(() => _chat = true);
    await showAiChat(ctx);
    if (mounted) setState(() => _chat = false);
  }

  @override
  Widget build(BuildContext context) {
    if (_chat) return const SizedBox.shrink();
    final mq = MediaQuery.of(context);
    final s = mq.size;
    // góc mặc định: phải dưới, nằm trên thanh tab dưới cùng
    final def =
        Offset(s.width - _w - 16, s.height - _h - mq.padding.bottom - 84);
    final at = _fit(_pos ?? def, s, mq.padding);
    return Positioned(
      left: at.dx,
      top: at.dy,
      child: GestureDetector(
        onPanUpdate: (d) =>
            setState(() => _pos = _fit(at + d.delta, s, mq.padding)),
        onPanEnd: (_) => _save(s),
        onDoubleTap: () {
          setState(() => _pos = null);
          _save(s);
        },
        // lớp này nằm trên Navigator nên không dùng Tooltip (cần Overlay); gợi ý kéo thả đọc qua Semantics
        child:
            Semantics(hint: tr(context, 'ai.drag'), child: AiFab(onTap: _open)),
      ),
    );
  }
}

// Hàm showAiChat: mở khung chat DAIVI AI
Future<void> showAiChat(BuildContext context) => showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      backgroundColor: Colors.transparent,
      builder: (_) => const _AiChatSheet(),
    );

// Lớp _Msg: một tin nhắn (me = khách gửi, typing = robot đang soạn)
class _Msg {
  final bool me;
  final String text;
  final bool typing;
  const _Msg(this.me, this.text, {this.typing = false});
}

// Widget _AiChatSheet: khung chat
class _AiChatSheet extends StatefulWidget {
  const _AiChatSheet();
  @override
  State<_AiChatSheet> createState() => _AiChatSheetState();
}

// State của _AiChatSheet: danh sách tin nhắn và nét mặt robot
class _AiChatSheetState extends State<_AiChatSheet> {
  final _msgs = <_Msg>[];
  final _input = TextEditingController();
  final _scroll = ScrollController();
  String _mood = 'binh-thuong';
  Timer? _reply;
  Timer? _smile;

  @override
  void dispose() {
    _reply?.cancel();
    _smile?.cancel();
    _input.dispose();
    _scroll.dispose();
    super.dispose();
  }

  // Hàm _ask: gửi câu hỏi, 0,8 giây sau robot trả lời mẫu
  void _ask(String q) {
    q = q.trim();
    if (q.isEmpty) return;
    var answer = trr(context, 'ai.fallback');
    for (var i = 1; i <= 3; i++) {
      if (trr(context, 'ai.q$i') == q) answer = trr(context, 'ai.a$i');
    }
    _reply?.cancel();
    _smile?.cancel();
    setState(() {
      _msgs.removeWhere((m) => m.typing);
      _msgs.add(_Msg(true, q));
      _msgs.add(const _Msg(false, '', typing: true));
      _mood = 'suy-nghi';
    });
    _input.clear();
    _toBottom();
    _reply = Timer(const Duration(milliseconds: 800), () {
      if (!mounted) return;
      setState(() {
        _msgs.removeWhere((m) => m.typing);
        _msgs.add(_Msg(false, answer));
        _mood = 'vui';
      });
      _toBottom();
      _smile = Timer(const Duration(seconds: 2), () {
        if (mounted) setState(() => _mood = 'binh-thuong');
      });
    });
  }

  // Hàm _toBottom: cuộn xuống tin mới nhất
  void _toBottom() => WidgetsBinding.instance.addPostFrameCallback((_) {
        if (_scroll.hasClients) {
          _scroll.animateTo(_scroll.position.maxScrollExtent,
              duration: const Duration(milliseconds: 250),
              curve: Curves.easeOut);
        }
      });

  @override
  Widget build(BuildContext context) {
    final size = MediaQuery.of(context).size;
    return Padding(
      padding:
          EdgeInsets.only(bottom: MediaQuery.of(context).viewInsets.bottom),
      child: Container(
        height: size.height * 0.78,
        clipBehavior: Clip.antiAlias,
        decoration: const BoxDecoration(
            color: Colors.white,
            borderRadius: BorderRadius.vertical(top: Radius.circular(24))),
        child: Column(children: [
          // đầu khung: ảnh robot đổi nét mặt, tên, trạng thái
          Container(
            padding: const EdgeInsets.fromLTRB(16, 14, 8, 14),
            decoration: const BoxDecoration(gradient: C.blueGradient),
            child: Row(children: [
              SizedBox(width: 40, height: 50, child: DaiviBot(mood: _mood)),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      const Text('DAIVI AI',
                          style: TextStyle(
                              color: Colors.white,
                              fontSize: 16,
                              fontWeight: FontWeight.w700)),
                      const SizedBox(height: 2),
                      Row(children: [
                        Container(
                            width: 8,
                            height: 8,
                            decoration: const BoxDecoration(
                                color: Color(0xFF3EC99A),
                                shape: BoxShape.circle)),
                        const SizedBox(width: 6),
                        Text(tr(context, 'ai.online'),
                            style: const TextStyle(
                                color: Color(0xFFCFE2F5), fontSize: 12)),
                      ]),
                    ]),
              ),
              IconButton(
                tooltip: tr(context, 'ai.close'),
                onPressed: () => Navigator.of(context).pop(),
                icon: const Icon(Icons.close, color: Colors.white),
              ),
            ]),
          ),
          Expanded(
            child: ListView(
                controller: _scroll,
                padding: const EdgeInsets.fromLTRB(16, 14, 16, 8),
                children: [
                  // thẻ chào: robot vẫy tay
                  Container(
                    padding: const EdgeInsets.all(12),
                    decoration: BoxDecoration(
                        color: C.pale,
                        borderRadius: BorderRadius.circular(18),
                        border: Border.all(color: C.line)),
                    child: Row(children: [
                      const SizedBox(width: 72, height: 92, child: DaiviBot()),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              const Text('DAIVI AI',
                                  style: TextStyle(
                                      fontWeight: FontWeight.w700,
                                      fontSize: 15,
                                      color: C.text)),
                              const SizedBox(height: 2),
                              Text(tr(context, 'ai.hello'),
                                  style: const TextStyle(
                                      height: 1.4, color: C.text)),
                            ]),
                      ),
                    ]),
                  ),
                  for (final m in _msgs) _bubble(context, m),
                ]),
          ),
          // câu hỏi gợi ý
          SizedBox(
            height: 48,
            child: ListView(
                scrollDirection: Axis.horizontal,
                padding: const EdgeInsets.symmetric(horizontal: 16),
                children: [
                  for (var i = 1; i <= 3; i++)
                    Padding(
                      padding: const EdgeInsets.only(right: 8),
                      child: ActionChip(
                        label: Text(tr(context, 'ai.q$i')),
                        labelStyle:
                            const TextStyle(color: C.primary, fontSize: 13),
                        backgroundColor: Colors.white,
                        side: const BorderSide(color: C.line),
                        onPressed: () => _ask(trr(context, 'ai.q$i')),
                      ),
                    ),
                ]),
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 6, 16, 4),
            child: Row(children: [
              Expanded(
                child: TextField(
                  controller: _input,
                  textInputAction: TextInputAction.send,
                  onSubmitted: _ask,
                  decoration:
                      InputDecoration(hintText: tr(context, 'ai.placeholder')),
                ),
              ),
              const SizedBox(width: 10),
              IconButton.filled(
                  tooltip: tr(context, 'ai.send'),
                  onPressed: () => _ask(_input.text),
                  icon: const Icon(Icons.send)),
            ]),
          ),
          SafeArea(
            top: false,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(16, 2, 16, 10),
              child: Text(tr(context, 'ai.note'),
                  textAlign: TextAlign.center,
                  style: const TextStyle(color: C.muted, fontSize: 11)),
            ),
          ),
        ]),
      ),
    );
  }

  // Hàm _bubble: một bong bóng tin nhắn (khách bên phải, robot bên trái)
  Widget _bubble(BuildContext context, _Msg m) => Align(
        alignment: m.me ? Alignment.centerRight : Alignment.centerLeft,
        child: Container(
          margin: const EdgeInsets.symmetric(vertical: 5),
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
          constraints: BoxConstraints(
              maxWidth: MediaQuery.of(context).size.width * 0.78),
          decoration: BoxDecoration(
            color: m.me ? C.primary : C.pale,
            borderRadius: BorderRadius.only(
              topLeft: const Radius.circular(16),
              topRight: const Radius.circular(16),
              bottomLeft: Radius.circular(m.me ? 16 : 4),
              bottomRight: Radius.circular(m.me ? 4 : 16),
            ),
          ),
          child: m.typing
              ? const SizedBox(
                  width: 40,
                  height: 18,
                  child: Center(child: LinearProgressIndicator(minHeight: 3)))
              : Text(m.text,
                  style: TextStyle(
                      color: m.me ? Colors.white : C.text, height: 1.4)),
        ),
      );
}
