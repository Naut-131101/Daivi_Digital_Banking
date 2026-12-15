// Song ngữ Việt / Anh cho app. Dùng: tr(context, 'login.title').
// Ngôn ngữ đã chọn được lưu lại cho lần mở app sau.
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'l10n_more.dart';

// Lớp L10n: giữ ngôn ngữ đang chọn
class L10n extends ChangeNotifier {
  String lang = 'vi';

  // Hàm load: đọc ngôn ngữ đã lưu
  Future<void> load() async {
    final p = await SharedPreferences.getInstance();
    lang = p.getString('lang') ?? 'vi';
    notifyListeners();
  }

  // Hàm toggle: đổi Việt / Anh và lưu lại
  Future<void> toggle() async {
    lang = lang == 'vi' ? 'en' : 'vi';
    notifyListeners();
    (await SharedPreferences.getInstance()).setString('lang', lang);
  }

  // Hàm t: lấy chữ theo khóa (không có bản tiếng Anh thì dùng tiếng Việt)
  String t(String key) =>
      (_s[lang] ?? _s['vi']!)[key] ??
      more[lang]?[key] ??
      _s['vi']![key] ??
      more['vi']![key] ??
      key;
}

// Hàm tr: lấy chữ và vẽ lại khi đổi ngôn ngữ (dùng trong build)
String tr(BuildContext context, String key) => context.watch<L10n>().t(key);
// Hàm trr: lấy chữ một lần (dùng ngoài build)
String trr(BuildContext context, String key) => context.read<L10n>().t(key);

const _s = <String, Map<String, String>>{
  'vi': {
    'app.slogan': 'Ngân hàng số an toàn, xác thực bằng khuôn mặt',
    'welcome.login': 'Đăng nhập',
    'welcome.open': 'Mở tài khoản',
    'welcome.scan': 'Quét QR',
    'welcome.lookup': 'Tra cứu hồ sơ',
    'welcome.hotline': 'Hotline 1900 xxxx',
    'f.username': 'Tên đăng nhập',
    'f.password': 'Mật khẩu',
    'f.phone': 'Số điện thoại',
    'f.email': 'Email',
    'f.next': 'Tiếp tục',
    'f.confirm': 'Xác nhận',
    'f.required': 'Vui lòng nhập đủ thông tin',
    'f.retry': 'Thử lại',
    'f.back': 'Quay lại',
    'f.devOtp': 'Mã thử (chỉ hiện khi chạy dev):',
    'f.devPw': 'Mật khẩu tạm (chỉ hiện khi chạy dev):',
    'login.title': 'Đăng nhập',
    'login.sub': 'Dành cho khách hàng cá nhân của DAIVI.',
    'login.firstHint':
        'Mới được duyệt hồ sơ? Đăng nhập bằng mật khẩu tạm nhận qua SMS.',
    'login.newDevice':
        'Đăng nhập trên điện thoại mới cần OTP và quét khuôn mặt. Điện thoại cũ sẽ bị gỡ.',
    'out.idle': 'Bạn đã được đăng xuất vì không thao tác quá 5 phút.',
    'out.user': 'Bạn đã đăng xuất an toàn.',
    'out.activated': 'Kích hoạt thành công. Đăng nhập bằng mật khẩu mới.',
    'otp.title': 'Xác thực OTP',
    'otp.sent': 'Nhập mã gồm 6 số vừa gửi đến',
    'otp.expires': 'Mã hết hạn sau',
    'otp.resend': 'Gửi lại mã',
    'otp.resendIn': 'Gửi lại sau',
    'face.title': 'Quét khuôn mặt',
    'face.sub':
        'Đưa khuôn mặt vào khung, nhìn thẳng, đủ sáng, không đeo kính râm hay khẩu trang.',
    'face.capture': 'Chụp',
    'face.noCamera':
        'Không mở được camera. Hãy cho phép DAIVI dùng camera trong Cài đặt.',
    'act.title': 'Kích hoạt tài khoản',
    'act.sub': 'Đổi mật khẩu tạm và bổ sung thông tin.',
    'act.newUser': 'Tên đăng nhập (có thể đổi)',
    'act.newPw': 'Mật khẩu mới',
    'act.newPw2': 'Nhập lại mật khẩu mới',
    'act.pwRule': 'Từ 8 ký tự, có chữ hoa, chữ thường, số và ký tự đặc biệt.',
    'act.addr': 'Địa chỉ liên hệ hiện tại',
    'act.pin': 'PIN 6 số',
    'act.pin2': 'Nhập lại PIN',
    'act.pinRule':
        'PIN dùng chung cho thẻ và bước cuối của giao dịch. Không dùng số giống nhau, liên tiếp hay năm sinh.',
    'act.done': 'Kích hoạt thành công',
    'pin.setTitle': 'Tạo mã PIN',
    'pin.setSub': 'Dùng cho thẻ và xác nhận giao dịch.',
    'home.hello': 'Xin chào',
    'home.total': 'Tổng số dư khả dụng',
    'home.acc': 'Tài khoản thanh toán',
    'home.transfer': 'Chuyển tiền',
    'home.scan': 'Quét QR',
    'home.myQr': 'QR của tôi',
    'home.cards': 'Thẻ',
    'home.soon': 'Sắp có',
    'home.recent': 'Giao dịch gần đây',
    'home.empty': 'Chưa có giao dịch nào',
    'home.emptySub': 'Tài khoản mới mở, số dư 0 ₫.',
    'home.rates': 'Lãi suất tiết kiệm online',
    'home.months': 'tháng',
    'home.monthIn': 'Tiền vào tháng này',
    'home.monthOut': 'Tiền ra tháng này',
    'home.logout': 'Đăng xuất',
    'home.faceFirst':
        'Giao dịch đầu tiên trên điện thoại này sẽ cần quét khuôn mặt.',
    'home.today': 'Hôm nay',
    'home.yesterday': 'Hôm qua',
    'idle.title': 'Phiên sắp hết hạn',
    'idle.text':
        'Bạn không thao tác gần 5 phút. DAIVI sẽ tự đăng xuất để bảo vệ tài khoản.',
    'idle.cont': 'Tiếp tục',
    'open.title': 'Mở tài khoản online',
    'open.sub':
        'Cần CCCD gắn chip và điện thoại có NFC, hoặc tài khoản VNeID mức 2.',
    'open.agree':
        'Tôi đồng ý cho DAIVI xử lý dữ liệu cá nhân theo chính sách bảo mật.',
    'open.sendOtp': 'Gửi mã OTP',
    'open.method': 'Chọn cách xác thực danh tính',
    'open.ekyc': 'CCCD gắn chip (eKYC)',
    'open.ekycSub': 'Chụp hai mặt CCCD, đọc chip NFC, quét khuôn mặt.',
    'open.vneid': 'Xác thực qua VNeID',
    'open.vneidSub':
        'Dùng khi điện thoại không có NFC. Cần VNeID định danh mức 2.',
    'open.vnWait': 'Đang chờ bạn đồng ý chia sẻ trên VNeID…',
    'open.vnOpen': 'Mở VNeID',
    'open.vnDenied':
        'VNeID chưa được chia sẻ (bị từ chối, hết hạn hoặc chưa định danh mức 2).',
    'open.review': 'Kiểm tra và gửi hồ sơ',
    'open.reviewSub': 'Thông tin lấy từ chip CCCD hoặc VNeID, không sửa được.',
    'open.occupation': 'Nghề nghiệp',
    'open.purpose': 'Mục đích mở tài khoản',
    'open.branch': 'Chi nhánh nhận thẻ',
    'open.agreeTerms':
        'Tôi đã đọc và đồng ý Điều khoản mở và sử dụng tài khoản.',
    'open.submit': 'Gửi hồ sơ',
    'open.done': 'Đã gửi hồ sơ',
    'open.doneSub':
        'DAIVI duyệt trong 1 ngày làm việc. Mật khẩu tạm gửi qua SMS khi được duyệt.',
    'open.code': 'Mã hồ sơ',
    'open.user': 'Tên đăng nhập',
    'open.match': 'Khớp khuôn mặt',
    'open.viaVneid': 'Đã xác thực qua VNeID',
    'ekyc.front': 'Chụp mặt trước CCCD',
    'ekyc.back': 'Chụp mặt sau CCCD',
    'ekyc.frameHint': 'Đặt thẻ vừa khung, đủ sáng, không lóa.',
    'ekyc.check': 'Kiểm tra thông tin trên CCCD',
    'ekyc.checkSub':
        'Đối chiếu và sửa nếu đọc sai. Số CCCD, ngày sinh, ngày hết hạn dùng để mở khóa chip.',
    'ekyc.id': 'Số CCCD',
    'ekyc.name': 'Họ và tên',
    'ekyc.dob': 'Ngày sinh',
    'ekyc.gender': 'Giới tính',
    'ekyc.male': 'Nam',
    'ekyc.female': 'Nữ',
    'ekyc.home': 'Quê quán',
    'ekyc.addr': 'Nơi thường trú',
    'ekyc.issue': 'Ngày cấp',
    'ekyc.expiry': 'Có giá trị đến',
    'ekyc.pick': 'Chọn ngày',
    'ekyc.nfc': 'Đọc chip CCCD',
    'ekyc.nfcSub': 'Đặt CCCD sát mặt lưng điện thoại và giữ yên đến khi xong.',
    'ekyc.nfcStart': 'Bắt đầu đọc chip',
    'ekyc.nfcReading': 'Đang chờ thẻ… giữ CCCD sát lưng điện thoại',
    'ekyc.noNfc':
        'Điện thoại không có NFC hoặc NFC đang tắt. Hãy bật NFC, hoặc quay lại chọn xác thực qua VNeID.',
    'ekyc.face': 'Quét khuôn mặt',
    'ekyc.doneTitle': 'Đã xác thực danh tính',
    'ekyc.doneWeb': 'Quay lại màn hình máy tính để kiểm tra và gửi hồ sơ.',
    'scan.title': 'Quét mã QR',
    'scan.sub':
        'Quét mã QR trên web DAIVI để làm eKYC hoặc xác thực khuôn mặt cho giao dịch chuyển tiền.',
    'dev.faceQr': 'Lấy mã QR khuôn mặt trên web (máy ảo)',
    'fc.title': 'Xác thực giao dịch',
    'fc.sub':
        'Kiểm tra đúng giao dịch bạn đang làm trên máy tính rồi quét khuôn mặt.',
    'fc.amount': 'Số tiền chuyển',
    // Đợt 30/11 U-05: cho phép đăng nhập web trên app
    'ap.title': 'Yêu cầu đăng nhập web',
    'ap.sub':
        'Có người đang đăng nhập DAIVI trên trình duyệt bằng tài khoản của bạn. Nếu không phải bạn, bấm Từ chối.',
    'ap.allow': 'Cho phép',
    'ap.deny': 'Từ chối',
    'ap.allowed': 'Đã cho phép đăng nhập web',
    'ap.denied': 'Đã từ chối đăng nhập web',
    // Đợt 30/11 U-36: quét khuôn mặt để tăng hạn mức chuyển tiền
    'fc.limitTitle': 'Tăng hạn mức chuyển tiền',
    'fc.cardTitle': 'Tăng hạn mức thẻ',
    'fc.cardSpend': 'Chi tiêu mỗi ngày',
    'fc.cardAtm': 'Rút ATM mỗi ngày',
    'fc.perTx': 'Mỗi lần',
    'fc.perDay': 'Mỗi ngày',
    'fc.to': 'Người nhận',
    'fc.bank': 'Ngân hàng',
    'fc.acc': 'Số tài khoản',
    'fc.ref': 'Mã giao dịch',
    'fc.owner': 'Chủ tài khoản',
    'fc.warn':
        'DAIVI không bao giờ yêu cầu bạn quét khuôn mặt cho giao dịch người khác đặt giúp. Nếu không phải bạn, bấm "Không phải tôi".',
    'fc.notMe': 'Không phải tôi',
    'fc.doneTitle': 'Đã xác thực khuôn mặt',
    'fc.doneSub': 'Quay lại máy tính và nhập mã PIN để hoàn tất giao dịch.',
    'fc.close': 'Xong',
    'scan.bad': 'Mã QR không phải của DAIVI.',
    'dev.qr': 'Lấy mã QR đang hiện trên web (máy ảo)',
    'dev.qrNone':
        'Web chưa tạo mã QR hoặc mã đã hết hạn. Trên máy tính, bấm tạo mã QR rồi thử lại.',
    'dev.chip': 'Dùng CCCD giả lập (không đọc chip thật)',
    'lookup.title': 'Tra cứu hồ sơ',
    'lookup.query': 'Mã hồ sơ hoặc số CCCD',
    'lookup.btn': 'Tra cứu',
    'lookup.reason': 'Lý do',
    'lookup.resume': 'Bổ sung hồ sơ',
    'lookup.firstLogin': 'Đăng nhập lần đầu',
    'st.PENDING_REVIEW': 'Đang kiểm tra',
    'st.WAITING_APPROVAL': 'Chờ phê duyệt',
    'st.APPROVED': 'Đã duyệt',
    'st.NEEDS_INFO': 'Cần bổ sung',
    'st.REJECTED': 'Chưa được chấp thuận',
    'err.network':
        'Không kết nối được máy chủ. Kiểm tra API_URL trong file .env và mạng Wi-Fi.',
    'bio.title': 'Vân tay / khuôn mặt',
    'bio.sub': 'Đăng nhập nhanh trên điện thoại này bằng vân tay hoặc Face ID.',
    'bio.enable': 'Bật đăng nhập sinh trắc học',
    'bio.howOn':
        'Nhập mật khẩu đăng nhập, sau đó nhập OTP gửi qua SMS và quét vân tay / khuôn mặt để bật.',
    'bio.login': 'Đăng nhập bằng vân tay / khuôn mặt',
    'bio.never': 'Chưa dùng lần nào',
    'bio.used': 'Dùng lần cuối',
    'bio.noHw':
        'Điện thoại chưa cài vân tay hoặc khuôn mặt. Vào Cài đặt của máy để thêm rồi quay lại.',
    'bio.off': 'Tắt trên điện thoại này',
    'bio.on': 'Đang bật trên điện thoại này',
    'bio.reason': 'Xác thực để đăng nhập DAIVI',
    'bio.reasonOn': 'Xác thực để bật đăng nhập sinh trắc học',
    'bio.rules':
        'Tự tắt khi bạn đổi hoặc đặt lại mật khẩu, gỡ điện thoại khỏi tài khoản, hoặc 30 ngày không dùng. Khóa bí mật chỉ nằm trong bộ nhớ an toàn của máy, DAIVI không lưu vân tay / khuôn mặt của bạn.',
    'fp.link': 'Quên mật khẩu?',
    'fp.t1': 'Quên mật khẩu',
    'fp.s1': 'Nhập tên đăng nhập hoặc số điện thoại và số CCCD đã đăng ký.',
    'fp.login': 'Tên đăng nhập hoặc số điện thoại',
    'fp.id': 'Số CCCD',
    'fp.captcha': 'Mã xác thực',
    'fp.hint': 'Bấm vào ảnh để đổi mã khác.',
    'fp.t3': 'Đặt mật khẩu mới',
    'fp.rule':
        'Ít nhất 8 ký tự, có chữ hoa, chữ thường, số và ký tự đặc biệt; không trùng 3 mật khẩu gần nhất.',
    'fp.newPw': 'Mật khẩu mới',
    'fp.confirmPw': 'Nhập lại mật khẩu mới',
    'fp.note':
        'Sau khi đặt lại, mọi thiết bị đăng xuất và đăng nhập sinh trắc học sẽ tắt.',
    'fp.save': 'Đặt lại mật khẩu',
    'fp.done': 'Đã đặt lại mật khẩu. Hãy đăng nhập bằng mật khẩu mới.',
    'fp.mismatch': 'Mật khẩu nhập lại chưa khớp',
    'qp.title': 'Quét QR thanh toán',
    'qp.scanSub': 'Đưa mã VietQR của người nhận vào khung. Chưa cần đăng nhập.',
    'qp.bad': 'Không phải mã VietQR chuyển tiền.',
    'qp.previewSub':
        'Kiểm tra thông tin người nhận, rồi đăng nhập để thanh toán.',
    'qp.nameAfter': 'Tên người nhận hiện sau khi đăng nhập',
    'qp.needLogin': 'Đăng nhập để tra tên người nhận và thanh toán.',
    'qp.bioLogin': 'Thanh toán bằng vân tay / khuôn mặt',
    'qp.pwLogin': 'Đăng nhập bằng mật khẩu',
    'qp.noAmount': 'Nhập số tiền',
    'qp.note': 'Nội dung',
    'qp.pay': 'Thanh toán',
    'qp.pin': 'Nhập mã PIN 6 số',
    'qp.cancel': 'Hủy',
    'qp.receipt': 'Biên lai',
    'qp.success': 'Thanh toán thành công',
    'qp.held': 'Lệnh đang chờ 24 giờ theo cài đặt an toàn',
    'qp.fee': 'Phí',
    'qp.free': 'Miễn phí',
    'qp.home': 'Về trang chủ',
    'qp.fromLogin': 'Quét QR thanh toán',
    'home.security': 'Bảo mật',
    'err.generic': 'Có lỗi xảy ra, vui lòng thử lại.',
    'ai.open': 'Mở trợ lý DAIVI AI',
    'ai.drag': 'Chạm để hỏi, kéo để dời chỗ, chạm đúp để về góc cũ',
    'ai.online': 'Trực tuyến',
    'ai.close': 'Đóng trợ lý',
    'ai.hello':
        'Xin chào! Mình là DAIVI AI, trợ lý của DAIVI. Cần gì, hỏi mình nhé, 24/7!',
    'ai.q1': 'Mở tài khoản cần gì?',
    'ai.a1':
        'Bạn cần căn cước công dân gắn chip (điện thoại có NFC) hoặc tài khoản VNeID mức 2, cùng số điện thoại chính chủ. Mở tài khoản mất khoảng 5 phút.',
    'ai.q2': 'Khi nào cần Face ID?',
    'ai.a2':
        'Khi chuyển trên 10 triệu đồng mỗi lần hoặc tổng trên 20 triệu đồng mỗi ngày, theo quy định của Ngân hàng Nhà nước.',
    'ai.q3': 'Mất điện thoại thì sao?',
    'ai.a3':
        'Bấm Khóa khẩn cấp trên web hoặc gọi tổng đài 1900 xxxx. Bạn tự khóa thì tự mở lại trên app bằng khuôn mặt và OTP.',
    'ai.fallback':
        'Mình đã ghi nhận câu hỏi. Bạn có thể gọi tổng đài 1900 xxxx để được tư vấn chi tiết.',
    'ai.placeholder': 'Nhập câu hỏi của bạn...',
    'ai.send': 'Gửi',
    'ai.note':
        'Trả lời tự động cho câu hỏi thường gặp. Cần hỗ trợ thêm, gọi 1900 xxxx.',
  },
  'en': {
    'app.slogan': 'Safe digital banking, verified by your face',
    'welcome.login': 'Sign in',
    'welcome.open': 'Open an account',
    'welcome.scan': 'Scan QR',
    'welcome.lookup': 'Track application',
    'welcome.hotline': 'Hotline 1900 xxxx',
    'f.username': 'Username',
    'f.password': 'Password',
    'f.phone': 'Phone number',
    'f.email': 'Email',
    'f.next': 'Continue',
    'f.confirm': 'Confirm',
    'f.required': 'Please fill in all fields',
    'f.retry': 'Try again',
    'f.back': 'Back',
    'f.devOtp': 'Test code (dev only):',
    'f.devPw': 'Temporary password (dev only):',
    'login.title': 'Sign in',
    'login.sub': 'For DAIVI personal customers.',
    'login.firstHint':
        'Application just approved? Sign in with the temporary password sent by SMS.',
    'login.newDevice':
        'Signing in on a new phone needs an OTP and a face scan. Your old phone will be removed.',
    'out.idle': 'You were signed out after 5 minutes of inactivity.',
    'out.user': 'You have signed out safely.',
    'out.activated': 'Activation complete. Sign in with your new password.',
    'otp.title': 'OTP verification',
    'otp.sent': 'Enter the 6-digit code sent to',
    'otp.expires': 'Code expires in',
    'otp.resend': 'Resend code',
    'otp.resendIn': 'Resend in',
    'face.title': 'Face scan',
    'face.sub':
        'Fit your face in the frame, look straight, good light, no sunglasses or mask.',
    'face.capture': 'Capture',
    'face.noCamera':
        'Cannot open the camera. Allow DAIVI to use the camera in Settings.',
    'act.title': 'Activate your account',
    'act.sub': 'Change the temporary password and add your details.',
    'act.newUser': 'Username (you may change it)',
    'act.newPw': 'New password',
    'act.newPw2': 'Repeat new password',
    'act.pwRule':
        'At least 8 characters with upper case, lower case, a number and a special character.',
    'act.addr': 'Current contact address',
    'act.pin': '6-digit PIN',
    'act.pin2': 'Repeat PIN',
    'act.pinRule':
        'One PIN for your card and the last step of payments. No repeated or sequential digits or birth year.',
    'act.done': 'Activation complete',
    'pin.setTitle': 'Create your PIN',
    'pin.setSub': 'Used for your card and to confirm payments.',
    'home.hello': 'Hello',
    'home.total': 'Total available balance',
    'home.acc': 'Payment account',
    'home.transfer': 'Transfer',
    'home.scan': 'Scan QR',
    'home.myQr': 'My QR',
    'home.cards': 'Cards',
    'home.soon': 'Soon',
    'home.recent': 'Recent transactions',
    'home.empty': 'No transactions yet',
    'home.emptySub': 'New account, balance 0 ₫.',
    'home.rates': 'Online savings rates',
    'home.months': 'months',
    'home.monthIn': 'Money in this month',
    'home.monthOut': 'Money out this month',
    'home.logout': 'Sign out',
    'home.faceFirst': 'Your first payment on this phone will need a face scan.',
    'home.today': 'Today',
    'home.yesterday': 'Yesterday',
    'idle.title': 'Session about to expire',
    'idle.text':
        "You've been inactive for almost 5 minutes. DAIVI will sign you out to protect your account.",
    'idle.cont': 'Continue',
    'open.title': 'Open an account online',
    'open.sub':
        'You need a chip ID card and an NFC phone, or a level-2 VNeID account.',
    'open.agree':
        'I agree that DAIVI processes my personal data under the privacy policy.',
    'open.sendOtp': 'Send OTP',
    'open.method': 'Choose how to verify your identity',
    'open.ekyc': 'Chip ID card (eKYC)',
    'open.ekycSub': 'Capture both sides, read the NFC chip, scan your face.',
    'open.vneid': 'Verify with VNeID',
    'open.vneidSub':
        'For phones without NFC. Requires a level-2 VNeID account.',
    'open.vnWait': 'Waiting for your consent on VNeID…',
    'open.vnOpen': 'Open VNeID',
    'open.vnDenied': 'VNeID was not shared (declined, expired or not level 2).',
    'open.review': 'Review and submit',
    'open.reviewSub':
        'Details come from the ID chip or VNeID and cannot be edited.',
    'open.occupation': 'Occupation',
    'open.purpose': 'Purpose of the account',
    'open.branch': 'Card collection branch',
    'open.agreeTerms':
        'I have read and agree to the account opening and use terms.',
    'open.submit': 'Submit application',
    'open.done': 'Application submitted',
    'open.doneSub':
        'DAIVI reviews it within 1 working day. Your temporary password is sent by SMS once approved.',
    'open.code': 'Application code',
    'open.user': 'Username',
    'open.match': 'Face match',
    'open.viaVneid': 'Verified via VNeID',
    'ekyc.front': 'Capture the front of your ID',
    'ekyc.back': 'Capture the back of your ID',
    'ekyc.frameHint': 'Fit the card in the frame, good light, no glare.',
    'ekyc.check': 'Check the ID card details',
    'ekyc.checkSub':
        'Compare and fix any misread field. ID number, birth date and expiry unlock the chip.',
    'ekyc.id': 'ID number',
    'ekyc.name': 'Full name',
    'ekyc.dob': 'Date of birth',
    'ekyc.gender': 'Sex',
    'ekyc.male': 'Male',
    'ekyc.female': 'Female',
    'ekyc.home': 'Place of origin',
    'ekyc.addr': 'Permanent address',
    'ekyc.issue': 'Issued on',
    'ekyc.expiry': 'Valid until',
    'ekyc.pick': 'Pick a date',
    'ekyc.nfc': 'Read the ID chip',
    'ekyc.nfcSub':
        'Hold the ID card against the back of the phone until it finishes.',
    'ekyc.nfcStart': 'Start reading',
    'ekyc.nfcReading': 'Waiting for the card… hold it against the phone',
    'ekyc.noNfc':
        'This phone has no NFC or NFC is off. Turn NFC on, or go back and verify with VNeID.',
    'ekyc.face': 'Face scan',
    'ekyc.doneTitle': 'Identity verified',
    'ekyc.doneWeb':
        'Go back to your computer to review and submit the application.',
    'scan.title': 'Scan QR code',
    'scan.sub':
        'Scan the QR on the DAIVI website for eKYC or to verify your face for a transfer.',
    'dev.faceQr': 'Use the face QR shown on the website (emulator)',
    'fc.title': 'Verify transfer',
    'fc.sub':
        'Check this is the transfer you are making on your computer, then scan your face.',
    'fc.amount': 'Amount',
    'ap.title': 'Web sign-in request',
    'ap.sub':
        'Someone is signing in to DAIVI in a browser with your account. If it isn\'t you, tap Deny.',
    'ap.allow': 'Allow',
    'ap.deny': 'Deny',
    'ap.allowed': 'Web sign-in allowed',
    'ap.denied': 'Web sign-in denied',
    'fc.limitTitle': 'Raise transfer limits',
    'fc.cardTitle': 'Raise card limits',
    'fc.cardSpend': 'Daily spending',
    'fc.cardAtm': 'Daily ATM withdrawal',
    'fc.perTx': 'Per transaction',
    'fc.perDay': 'Per day',
    'fc.to': 'Recipient',
    'fc.bank': 'Bank',
    'fc.acc': 'Account number',
    'fc.ref': 'Reference',
    'fc.owner': 'Account holder',
    'fc.warn':
        'DAIVI never asks you to scan your face for a transfer someone else set up for you. If this is not you, tap "Not me".',
    'fc.notMe': 'Not me',
    'fc.doneTitle': 'Face verified',
    'fc.doneSub': 'Go back to your computer and enter your PIN to finish.',
    'fc.close': 'Done',
    'scan.bad': 'This QR code is not from DAIVI.',
    'dev.qr': 'Use the QR shown on the website (emulator)',
    'dev.qrNone':
        'The website has no QR yet or it expired. Create a QR on the computer and try again.',
    'dev.chip': 'Use a simulated ID card (no real chip)',
    'lookup.title': 'Track application',
    'lookup.query': 'Application code or ID number',
    'lookup.btn': 'Track',
    'lookup.reason': 'Reason',
    'lookup.resume': 'Update application',
    'lookup.firstLogin': 'First sign-in',
    'st.PENDING_REVIEW': 'Under review',
    'st.WAITING_APPROVAL': 'Awaiting approval',
    'st.APPROVED': 'Approved',
    'st.NEEDS_INFO': 'More information needed',
    'st.REJECTED': 'Not accepted',
    'err.network':
        'Cannot reach the server. Check API_URL in the .env file and your Wi-Fi.',
    'bio.title': 'Fingerprint / face',
    'bio.sub':
        'Sign in quickly on this phone with your fingerprint or Face ID.',
    'bio.enable': 'Turn on biometric sign-in',
    'bio.howOn':
        'Enter your password, then the SMS OTP and scan your fingerprint / face to turn it on.',
    'bio.login': 'Sign in with fingerprint / face',
    'bio.never': 'Never used',
    'bio.used': 'Last used',
    'bio.noHw':
        'No fingerprint or face is set up on this phone. Add one in the phone settings and come back.',
    'bio.off': 'Turn off on this phone',
    'bio.on': 'On for this phone',
    'bio.reason': 'Authenticate to sign in to DAIVI',
    'bio.reasonOn': 'Authenticate to turn on biometric sign-in',
    'bio.rules':
        'Turns off when you change or reset your password, unlink the phone, or after 30 days unused. The secret key stays in the phone secure storage; DAIVI never stores your fingerprint or face.',
    'fp.link': 'Forgot password?',
    'fp.t1': 'Forgot password',
    'fp.s1':
        'Enter your username or phone number and your registered ID number.',
    'fp.login': 'Username or phone number',
    'fp.id': 'ID number',
    'fp.captcha': 'Verification code',
    'fp.hint': 'Tap the image for a new code.',
    'fp.t3': 'Set a new password',
    'fp.rule':
        'At least 8 characters with upper and lower case, a digit and a symbol; not one of your last 3 passwords.',
    'fp.newPw': 'New password',
    'fp.confirmPw': 'Repeat new password',
    'fp.note':
        'After the reset every device is signed out and biometric sign-in is turned off.',
    'fp.save': 'Reset password',
    'fp.done': 'Password reset. Sign in with your new password.',
    'fp.mismatch': 'Passwords do not match',
    'qp.title': 'Scan to pay',
    'qp.scanSub': 'Point at the payee VietQR code. No sign-in needed yet.',
    'qp.bad': 'This is not a VietQR payment code.',
    'qp.previewSub': 'Check the payee, then sign in to pay.',
    'qp.nameAfter': 'Payee name appears after sign-in',
    'qp.needLogin': 'Sign in to look up the payee and pay.',
    'qp.bioLogin': 'Pay with fingerprint / face',
    'qp.pwLogin': 'Sign in with password',
    'qp.noAmount': 'Enter an amount',
    'qp.note': 'Details',
    'qp.pay': 'Pay',
    'qp.pin': 'Enter your 6-digit PIN',
    'qp.cancel': 'Cancel',
    'qp.receipt': 'Receipt',
    'qp.success': 'Payment successful',
    'qp.held': 'Held for 24 hours by your safety setting',
    'qp.fee': 'Fee',
    'qp.free': 'Free',
    'qp.home': 'Go to home',
    'qp.fromLogin': 'Scan to pay',
    'home.security': 'Security',
    'err.generic': 'Something went wrong, please try again.',
    'ai.open': 'Open DAIVI AI assistant',
    'ai.drag': 'Tap to ask, drag to move, double-tap to reset',
    'ai.online': 'Online',
    'ai.close': 'Close assistant',
    'ai.hello':
        "Hi! I'm DAIVI AI, your DAIVI assistant. Ask me anything, 24/7!",
    'ai.q1': 'What do I need to open an account?',
    'ai.a1':
        'A chip ID card (with an NFC phone) or a VNeID level 2 account, plus a phone number in your name. It takes about 5 minutes.',
    'ai.q2': 'When is Face ID needed?',
    'ai.a2':
        'For transfers over 10 million VND each or over 20 million VND a day, under State Bank of Vietnam rules.',
    'ai.q3': 'What if I lose my phone?',
    'ai.a3':
        'Use Emergency lock on the web or call 1900 xxxx. If you locked it yourself, you can unlock it in the app with your face and an OTP.',
    'ai.fallback':
        "Thanks, I've noted your question. You can call 1900 xxxx for detailed advice.",
    'ai.placeholder': 'Type your question...',
    'ai.send': 'Send',
    'ai.note':
        'Automatic answers to common questions. For more help, call 1900 xxxx.',
  },
};
