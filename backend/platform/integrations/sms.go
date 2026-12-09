package integrations

import (
	"log"
)

// Package integrations gom các dịch vụ bên ngoài mà DAIVI cần gọi.
// Trong đồ án em GIẢ LẬP các dịch vụ này, khi làm thật chỉ cần thay phần thân hàm.
// Hàm SendSMS: giả lập gửi tin nhắn bằng cách in nội dung ra màn hình server.
// Nếu đã cấu hình SMTP thì gửi thêm nội dung đó tới email của chủ số điện thoại (xem email.go).
func SendSMS(phone, content string) {
	log.Printf("[SMS] → %s: %s", phone, content)
	mailFromSMS(phone, content)
}
