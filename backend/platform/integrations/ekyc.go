package integrations

import (
	"crypto/rand"
	"math/big"
)

// Phần kiểm tra eKYC (em giả lập vì không có nhà cung cấp thật).
// Nếu làm thật: gửi ảnh CCCD, dữ liệu chip và ảnh khuôn mặt sang nhà cung cấp eKYC
// và hệ thống C06 của Bộ Công an để đối chiếu.

// Hàm CheckChip: giả lập kiểm tra chip CCCD, số đọc từ chip phải giống số CCCD đã chụp
func CheckChip(idNumberOnCard, idNumberOnChip string) bool {
	return idNumberOnCard != "" && idNumberOnCard == idNumberOnChip
}

// Hàm MatchFace: giả lập so khuôn mặt với ảnh trong chip và kiểm tra có phải người thật không.
// Trả về % giống nhau (92–99) và kết quả người thật. Ảnh quá nhỏ (chụp lỗi) thì không đạt.
func MatchFace(faceImage []byte) (score float64, live bool) {
	if len(faceImage) < 2000 {
		return 0, false
	}
	n, _ := rand.Int(rand.Reader, big.NewInt(700))
	return 92 + float64(n.Int64())/100, true
}
