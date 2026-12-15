#!/bin/bash
# Chuẩn bị thư mục ios cho app DAIVI (chạy trên máy Mac của Codemagic, xem codemagic.yaml).
# Repo không có sẵn thư mục ios (em không có Mac), nên mỗi lần build em tạo bằng "flutter create" rồi thêm:
#   - Bundle ID vn.io.daivi.banking, tên app "DAIVI"
#   - Quyền camera (chụp CCCD, khuôn mặt, quét QR), Face ID, NFC đọc chip CCCD
#   - Icon chữ D (tool/app-icon-1024.png) và màu nền màn khởi động trùng Android (#0F3D8A)
#   - iOS tối thiểu 15.5 (thư viện quét QR, camera yêu cầu)
set -e
cd "$(dirname "$0")/.."

if [ ! -d ios ]; then
  flutter create --platforms=ios --org vn.io.daivi --project-name daivi_banking .
fi

P=ios/Runner/Info.plist
# Hàm put: ghi (hoặc ghi đè) một khóa trong Info.plist
put() {
  /usr/libexec/PlistBuddy -c "Delete :$1" "$P" 2>/dev/null || true
  /usr/libexec/PlistBuddy -c "Add :$1 $2 $3" "$P"
}
put CFBundleDisplayName string "DAIVI"
put CFBundleName string "DAIVI"
put NSCameraUsageDescription string "DAIVI dùng camera để chụp CCCD, quét khuôn mặt và quét mã QR."
put NSFaceIDUsageDescription string "DAIVI dùng Face ID để đăng nhập nhanh."
put NFCReaderUsageDescription string "DAIVI đọc chip CCCD để xác minh danh tính khi mở tài khoản."
put ITSAppUsesNonExemptEncryption bool false
# Mã ứng dụng (AID) của chip CCCD gắn chip theo chuẩn hộ chiếu điện tử ICAO 9303
K=com.apple.developer.nfc.readersession.iso7816.select-identifiers
/usr/libexec/PlistBuddy -c "Delete :$K" "$P" 2>/dev/null || true
/usr/libexec/PlistBuddy -c "Add :$K array" "$P"
/usr/libexec/PlistBuddy -c "Add :$K:0 string A0000002471001" "$P"

# Quyền đọc NFC (entitlements) và Bundle ID
cat > ios/Runner/Runner.entitlements <<'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyLists-1.0.dtd">
<plist version="1.0">
<dict>
	<key>com.apple.developer.nfc.readersession.formats</key>
	<array>
		<string>TAG</string>
	</array>
</dict>
</plist>
EOF
PBX=ios/Runner.xcodeproj/project.pbxproj
if ! grep -q "CODE_SIGN_ENTITLEMENTS = Runner/Runner.entitlements" "$PBX"; then
  sed -i '' 's/PRODUCT_BUNDLE_IDENTIFIER = vn\.io\.daivi\.daiviBanking;/PRODUCT_BUNDLE_IDENTIFIER = vn.io.daivi.banking; CODE_SIGN_ENTITLEMENTS = Runner\/Runner.entitlements;/' "$PBX"
fi
sed -i '' 's/vn\.io\.daivi\.daiviBanking\.RunnerTests/vn.io.daivi.banking.RunnerTests/' "$PBX"

# iOS tối thiểu 15.5
if [ -f ios/Podfile ]; then
  sed -i '' "s/^# *platform :ios, .*/platform :ios, '15.5'/" ios/Podfile
fi
sed -i '' 's/IPHONEOS_DEPLOYMENT_TARGET = [0-9.]*;/IPHONEOS_DEPLOYMENT_TARGET = 15.5;/' "$PBX"

# Icon chữ D: thu nhỏ ảnh 1024 về đúng kích thước từng file icon có sẵn
ICONS=ios/Runner/Assets.xcassets/AppIcon.appiconset
for f in "$ICONS"/*.png; do
  s=$(sips -g pixelWidth "$f" | awk '/pixelWidth/ {print $2}')
  sips -z "$s" "$s" tool/app-icon-1024.png --out "$f" >/dev/null
done

# Màn khởi động: nền xanh #0F3D8A (logo do Flutter vẽ sau khi mở app)
LS=ios/Runner/Base.lproj/LaunchScreen.storyboard
sed -i '' 's/<color key="backgroundColor"[^>]*\/>/<color key="backgroundColor" red="0.059" green="0.239" blue="0.541" alpha="1" colorSpace="custom" customColorSpace="sRGB"\/>/g' "$LS"

echo "Đã chuẩn bị thư mục ios"
