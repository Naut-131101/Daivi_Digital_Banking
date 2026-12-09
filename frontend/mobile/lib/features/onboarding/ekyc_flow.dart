// eKYC trên điện thoại: chụp 2 mặt CCCD → kiểm tra thông tin → đọc chip NFC → quét khuôn mặt.
// Dùng cho cả hai trường hợp:
//   - mở tài khoản ngay trên app (fromWeb = false)
//   - quét QR trên web rồi làm eKYC bằng điện thoại (fromWeb = true): làm xong thì quay lại máy tính
// Kết quả đọc CCCD và so khuôn mặt do backend giả lập (integrations/ekyc.go).
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import 'package:nfc_manager/nfc_manager.dart';

import '../../core/network/api.dart';
import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/camera_capture.dart';
import '../../core/widgets/common.dart';

// Màn EkycFlow: các bước eKYC trên điện thoại
class EkycFlow extends StatefulWidget {
  final String token;
  final bool fromWeb;
  const EkycFlow({super.key, required this.token, this.fromWeb = false});
  @override
  State<EkycFlow> createState() => _EkycFlowState();
}

// State của EkycFlow: giữ bước hiện tại, ảnh đã chụp và thông tin đọc được
class _EkycFlowState extends State<EkycFlow> {
  int _step = 0; // 0 ảnh CCCD, 1 thông tin, 2 chip, 3 khuôn mặt, 4 xong
  String? _front, _back;
  final _id = TextEditingController(),
      _name = TextEditingController(),
      _home = TextEditingController(),
      _addr = TextEditingController();
  DateTime? _dob, _issue, _expiry;
  String _gender = 'Nam';
  String _err = '';
  bool _busy = false;
  bool _reading = false;
  bool _opened = false;

  @override
  void initState() {
    super.initState();
    _open();
  }

  @override
  void dispose() {
    if (_reading) NfcManager.instance.stopSession();
    super.dispose();
  }

  // Hàm _open: báo backend là điện thoại đã mở phiên eKYC
  Future<void> _open() async {
    try {
      await Api.call('/ekyc/open', body: {'token': widget.token});
      setState(() => _opened = true);
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    }
  }

  // Hàm _run: chạy một việc gọi API, hiện vòng quay và báo lỗi nếu có
  Future<void> _run(Future<void> Function() f) async {
    setState(() {
      _busy = true;
      _err = '';
    });
    try {
      await f();
    } catch (e) {
      if (mounted) setState(() => _err = errText(context, e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  // Hàm _ymd: đổi ngày sang dạng yyyy-MM-dd để gửi backend
  String _ymd(DateTime? d) =>
      d == null ? '' : DateFormat('yyyy-MM-dd').format(d);

  // Hàm _capture: chụp mặt trước (front = true) hoặc mặt sau CCCD
  Future<void> _capture(bool front) async {
    final img = await CaptureScreen.open(context,
        face: false,
        title: trr(context, front ? 'ekyc.front' : 'ekyc.back'),
        hint: trr(context, 'ekyc.frameHint'));
    if (img == null) return;
    setState(() => front ? _front = img : _back = img);
    if (_front != null && _back != null) setState(() => _step = 1);
  }

  // Hàm _sendCard: gửi 2 ảnh CCCD lên backend để đọc thông tin
  Future<void> _sendCard() async {
    if (_id.text.isEmpty ||
        _name.text.isEmpty ||
        _addr.text.isEmpty ||
        _dob == null ||
        _expiry == null) {
      return setState(() => _err = trr(context, 'f.required'));
    }
    await _run(() async {
      await Api.call('/ekyc/id-card', body: {
        'token': widget.token,
        'front_image': _front,
        'back_image': _back,
        'id_number': _id.text.replaceAll(' ', ''),
        'full_name': _name.text,
        'dob': _ymd(_dob),
        'gender': _gender,
        'nationality': 'Việt Nam',
        'hometown': _home.text,
        'address': _addr.text,
        'issue_date': _ymd(_issue),
        'expiry': _ymd(_expiry),
      });
      setState(() => _step = 2);
    });
  }

  /// Hàm _readChip: chờ CCCD chạm vào lưng điện thoại. Dữ liệu chip được giả lập bằng số CCCD đã kiểm tra.
  Future<void> _readChip() async {
    setState(() => _err = '');
    if (!await NfcManager.instance.isAvailable()) {
      return setState(() => _err = trr(context, 'ekyc.noNfc'));
    }
    setState(() => _reading = true);
    NfcManager.instance.startSession(
      alertMessage: trr(context, 'ekyc.nfcSub'),
      onDiscovered: (NfcTag tag) async {
        await NfcManager.instance.stopSession();
        if (!mounted) return;
        setState(() => _reading = false);
        await _sendChip();
      },
    );
  }

  // Hàm _sendChip: gửi dữ liệu chip (giả lập) lên backend
  Future<void> _sendChip() => _run(() async {
        await Api.call('/ekyc/chip', body: {
          'token': widget.token,
          'chip_id_number': _id.text.replaceAll(' ', '')
        });
        setState(() => _step = 3);
      });

  // Hàm _face: chụp khuôn mặt rồi gửi lên backend để so với ảnh CCCD
  Future<void> _face() async {
    final img = await CaptureScreen.open(context,
        face: true,
        title: trr(context, 'face.title'),
        hint: trr(context, 'face.sub'));
    if (img == null) return;
    await _run(() async {
      await Api.call('/ekyc/face',
          body: {'token': widget.token, 'face_image': img});
      setState(() => _step = 4);
    });
  }

  // Hàm _pick: mở lịch để chọn ngày (ngày sinh, ngày cấp, ngày hết hạn)
  Future<void> _pick(String which) async {
    final now = DateTime.now();
    final init = which == 'dob'
        ? DateTime(now.year - 25)
        : which == 'issue'
            ? DateTime(now.year - 2)
            : DateTime(now.year + 10);
    final d = await showDatePicker(
        context: context,
        initialDate: init,
        firstDate: DateTime(1940),
        lastDate: DateTime(now.year + 60));
    if (d == null) return;
    setState(() {
      if (which == 'dob') _dob = d;
      if (which == 'issue') _issue = d;
      if (which == 'expiry') _expiry = d;
    });
  }

  // Hàm _date: ô ngày, bấm vào thì mở lịch
  Widget _date(String label, DateTime? v, String which) => Field(
        label,
        TextEditingController(
            text: v == null ? '' : DateFormat('dd/MM/yyyy').format(v)),
        icon: Icons.event,
        readOnly: true,
        hint: trr(context, 'ekyc.pick'),
        onTap: () => _pick(which),
      );

  @override
  Widget build(BuildContext context) {
    final steps = [
      tr(context, 'ekyc.front'),
      tr(context, 'ekyc.check'),
      tr(context, 'ekyc.nfc'),
      tr(context, 'ekyc.face')
    ];
    final List<Widget> body;
    switch (_step) {
      case 0:
        body = [
          _Shot(
              tr(context, 'ekyc.front'), _front != null, () => _capture(true)),
          _Shot(tr(context, 'ekyc.back'), _back != null, () => _capture(false)),
        ];
      case 1:
        body = [
          Note(tr(context, 'ekyc.checkSub'), kind: 'info'),
          Field(tr(context, 'ekyc.id'), _id,
              icon: Icons.badge_outlined,
              keyboard: TextInputType.number,
              maxLength: 12),
          Field(tr(context, 'ekyc.name'), _name, icon: Icons.person_outline),
          _date(tr(context, 'ekyc.dob'), _dob, 'dob'),
          Padding(
            padding: const EdgeInsets.only(bottom: 14),
            child: SegmentedButton<String>(
              segments: [
                ButtonSegment(
                    value: 'Nam', label: Text(tr(context, 'ekyc.male'))),
                ButtonSegment(
                    value: 'Nữ', label: Text(tr(context, 'ekyc.female')))
              ],
              selected: {_gender},
              onSelectionChanged: (s) => setState(() => _gender = s.first),
            ),
          ),
          Field(tr(context, 'ekyc.home'), _home, icon: Icons.home_outlined),
          Field(tr(context, 'ekyc.addr'), _addr, icon: Icons.place_outlined),
          _date(tr(context, 'ekyc.issue'), _issue, 'issue'),
          _date(tr(context, 'ekyc.expiry'), _expiry, 'expiry'),
          Btn(tr(context, 'f.next'), busy: _busy, onTap: _sendCard),
        ];
      case 2:
        body = [
          const Center(child: Icon(Icons.nfc, size: 96, color: C.primary)),
          const SizedBox(height: 12),
          Text(tr(context, _reading ? 'ekyc.nfcReading' : 'ekyc.nfcSub'),
              textAlign: TextAlign.center,
              style: const TextStyle(color: C.muted)),
          const SizedBox(height: 20),
          Btn(tr(context, 'ekyc.nfcStart'),
              busy: _busy || _reading, onTap: _readChip),
          // Hiện khi DEV_TOOLS=true (máy ảo không có NFC) hoặc CHIP_SIM=true (người thử không muốn đọc CCCD thật)
          if (Api.chipSim) ...[
            const SizedBox(height: 10),
            Btn(tr(context, 'dev.chip'),
                outline: true,
                busy: _busy || _reading,
                icon: Icons.developer_mode,
                onTap: _sendChip),
          ],
        ];
      case 3:
        body = [
          const Center(
              child: Icon(Icons.face_retouching_natural,
                  size: 96, color: C.primary)),
          const SizedBox(height: 12),
          Text(tr(context, 'face.sub'),
              textAlign: TextAlign.center,
              style: const TextStyle(color: C.muted)),
          const SizedBox(height: 20),
          Btn(tr(context, 'ekyc.face'), busy: _busy, onTap: _face),
        ];
      default:
        body = [
          const Center(
              child: CircleAvatar(
                  radius: 36,
                  backgroundColor: C.okPale,
                  child: Icon(Icons.check, size: 40, color: C.ok))),
          const SizedBox(height: 14),
          Text(tr(context, 'ekyc.doneTitle'),
              textAlign: TextAlign.center,
              style:
                  const TextStyle(fontSize: 20, fontWeight: FontWeight.w700)),
          if (widget.fromWeb)
            Padding(
                padding: const EdgeInsets.only(top: 8),
                child: Text(tr(context, 'ekyc.doneWeb'),
                    textAlign: TextAlign.center,
                    style: const TextStyle(color: C.muted))),
          const SizedBox(height: 20),
          Btn(tr(context, 'f.next'),
              onTap: () => Navigator.of(context).pop(true)),
        ];
    }
    return StepPage(
      title: _step < 4 ? steps[_step] : tr(context, 'ekyc.doneTitle'),
      onBack: _step == 4 ? null : () => Navigator.of(context).pop(false),
      children: [
        if (_step < 4)
          Padding(
            padding: const EdgeInsets.only(bottom: 18),
            child: Row(children: [
              for (var i = 0; i < 4; i++)
                Expanded(
                    child: Container(
                        height: 4,
                        margin: const EdgeInsets.only(right: 4),
                        decoration: BoxDecoration(
                            color: i <= _step ? C.primary : C.pale,
                            borderRadius: BorderRadius.circular(4)))),
            ]),
          ),
        Note(_err),
        if (_opened || _step > 0)
          ...body
        else if (_err.isEmpty)
          const Center(child: CircularProgressIndicator()),
      ],
    );
  }
}

// Widget _Shot: ô hiện ảnh CCCD đã chụp (chưa chụp thì hiện nút chụp)
class _Shot extends StatelessWidget {
  final String label;
  final bool done;
  final VoidCallback onTap;
  const _Shot(this.label, this.done, this.onTap);
  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.only(bottom: 12),
        child: InkWell(
          onTap: onTap,
          borderRadius: BorderRadius.circular(16),
          child: Container(
            height: 150,
            decoration: BoxDecoration(
              color: done ? C.okPale : Colors.white,
              borderRadius: BorderRadius.circular(16),
              border: Border.all(color: done ? C.ok : C.line, width: 1.4),
            ),
            child:
                Column(mainAxisAlignment: MainAxisAlignment.center, children: [
              Icon(done ? Icons.check_circle : Icons.photo_camera_outlined,
                  size: 40, color: done ? C.ok : C.primary),
              const SizedBox(height: 8),
              Text(label,
                  style: TextStyle(
                      fontWeight: FontWeight.w600,
                      color: done ? C.ok : C.text)),
            ]),
          ),
        ),
      );
}
