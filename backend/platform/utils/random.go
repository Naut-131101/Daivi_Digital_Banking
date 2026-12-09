package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
)

// Hàm randomInt: sinh số ngẫu nhiên an toàn từ 0 đến n-1
func randomInt(n int) int {
	v, _ := rand.Int(rand.Reader, big.NewInt(int64(n)))
	return int(v.Int64())
}

// Hàm RandomOTP: sinh mã OTP 6 số, ví dụ "048213"
func RandomOTP() string {
	return fmt.Sprintf("%06d", randomInt(1000000))
}

// Hàm RandomToken: sinh chuỗi ngẫu nhiên dài, dùng làm refresh token, mfa token
func RandomToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Hàm SHA256: băm chuỗi, dùng để lưu OTP và refresh token (không lưu bản gốc)
func SHA256(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// Hàm TempPassword: sinh mật khẩu tạm 12 ký tự, có đủ chữ hoa, chữ thường, số và ký tự đặc biệt
func TempPassword() string {
	upper, lower, digits, special := "ABCDEFGHJKLMNPQRSTUVWXYZ", "abcdefghijkmnpqrstuvwxyz", "23456789", "@#$%&*!"
	all := upper + lower + digits + special
	pw := []byte{upper[randomInt(len(upper))], lower[randomInt(len(lower))], digits[randomInt(len(digits))], special[randomInt(len(special))]}
	for len(pw) < 12 {
		pw = append(pw, all[randomInt(len(all))])
	}
	// xáo trộn vị trí các ký tự cho ngẫu nhiên
	for i := len(pw) - 1; i > 0; i-- {
		j := randomInt(i + 1)
		pw[i], pw[j] = pw[j], pw[i]
	}
	return string(pw)
}

// Hàm MaskPhone: che bớt số điện thoại, ví dụ 0912345678 -> 091****678
func MaskPhone(phone string) string {
	if len(phone) < 7 {
		return phone
	}
	return phone[:3] + "****" + phone[len(phone)-3:]
}

// Hàm MaskAccount: che bớt số tài khoản, ví dụ 1023456789 -> ******6789
func MaskAccount(acc string) string {
	if len(acc) <= 4 {
		return acc
	}
	masked := ""
	for i := 0; i < len(acc)-4; i++ {
		masked += "*"
	}
	return masked + acc[len(acc)-4:]
}
