// Hộp chọn ngân hàng nhận (giống web): tìm theo tên, tên viết tắt hoặc mã BIN, không phân biệt dấu.
import 'package:flutter/material.dart';

import '../../core/l10n/l10n.dart';
import '../../core/theme/app_theme.dart';
import '../../core/widgets/kit.dart';

// Hàm plain: bỏ dấu, đổi chữ thường để "vietcom", "ngoai thuong", "970436" đều tìm ra
String plain(String s) {
  const a =
      'àáạảãâầấậẩẫăằắặẳẵèéẹẻẽêềếệểễìíịỉĩòóọỏõôồốộổỗơờớợởỡùúụủũưừứựửữỳýỵỷỹđ';
  const b =
      'aaaaaaaaaaaaaaaaaeeeeeeeeeeeiiiiiooooooooooooooooouuuuuuuuuuuyyyyyd';
  final low = s.toLowerCase();
  final out = StringBuffer();
  for (final ch in low.split('')) {
    final i = a.indexOf(ch);
    out.write(i >= 0 ? b[i] : ch);
  }
  return out.toString();
}

/// Hàm pickBank: mở hộp chọn ngân hàng, trả về ngân hàng đã chọn (null nếu đóng)
Future<Map<String, dynamic>?> pickBank(
    BuildContext context, List<dynamic> banks, String current) {
  return showModalBottomSheet<Map<String, dynamic>>(
    context: context,
    isScrollControlled: true,
    backgroundColor: Colors.white,
    shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(22))),
    builder: (_) => FractionallySizedBox(
        heightFactor: .88, child: _BankList(banks: banks, current: current)),
  );
}

// Widget _BankList: ô tìm và danh sách ngân hàng
class _BankList extends StatefulWidget {
  final List<dynamic> banks;
  final String current;
  const _BankList({required this.banks, required this.current});
  @override
  State<_BankList> createState() => _BankListState();
}

// State của _BankList: giữ chữ đang tìm
class _BankListState extends State<_BankList> {
  String _q = '';
  @override
  Widget build(BuildContext context) {
    final q = plain(_q.trim());
    final list = widget.banks.cast<Map<String, dynamic>>().where((b) {
      if (q.isEmpty) return true;
      return plain('${b['short_name']} ${b['name']} ${b['code']}')
              .contains(q) ||
          (b['bin'] as String).startsWith(q);
    }).toList();
    return Padding(
      padding: const EdgeInsets.fromLTRB(18, 16, 18, 0),
      child: Column(children: [
        Row(children: [
          Expanded(
              child: Text(tr(context, 'tf.pickBank'),
                  style: const TextStyle(
                      fontSize: 20, fontWeight: FontWeight.w700))),
          IconButton(
              onPressed: () => Navigator.of(context).pop(),
              icon: const Icon(Icons.close, color: C.primary)),
        ]),
        const SizedBox(height: 8),
        TextField(
          autofocus: false,
          onChanged: (v) => setState(() => _q = v),
          decoration: InputDecoration(
              prefixIcon: const Icon(Icons.search, color: C.muted),
              hintText: tr(context, 'tf.bankSearch')),
        ),
        const SizedBox(height: 8),
        Expanded(
          child: list.isEmpty
              ? Empty(tr(context, 'tf.bankNone'), icon: Icons.search_off)
              : ListView.builder(
                  itemCount: list.length,
                  itemBuilder: (_, i) {
                    final b = list[i];
                    final on = b['code'] == widget.current;
                    return Container(
                      margin: const EdgeInsets.only(bottom: 4),
                      decoration: BoxDecoration(
                          color: on ? C.pale : null,
                          borderRadius: BorderRadius.circular(14)),
                      child: ListTile(
                        onTap: () => Navigator.of(context).pop(b),
                        leading: BankLogo(
                            b['code'] as String, b['logo'] as String?,
                            size: 42),
                        title: Text(b['short_name'] as String,
                            style:
                                const TextStyle(fontWeight: FontWeight.w700)),
                        subtitle: Text(b['name'] as String,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: const TextStyle(fontSize: 12.5)),
                      ),
                    );
                  },
                ),
        ),
      ]),
    );
  }
}
