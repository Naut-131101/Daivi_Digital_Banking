package utils

import (
	"errors"
	"strings"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// Hàm HashPassword: băm mật khẩu (hoặc PIN) bằng bcrypt trước khi lưu vào database
func HashPassword(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), 12)
	return string(hash), err
}

// Hàm CheckPassword: so mật khẩu người dùng nhập với bản đã băm
func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// Hàm ValidatePassword: kiểm tra mật khẩu đủ mạnh chưa, trả về danh sách lỗi (rỗng là hợp lệ)
func ValidatePassword(password, username string) []string {
	var errs []string
	if len(password) < 8 || len(password) > 64 {
		errs = append(errs, "Mật khẩu phải dài từ 8 đến 64 ký tự")
	}
	hasUpper, hasLower, hasDigit, hasSpecial := false, false, false, false
	for _, ch := range password {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsDigit(ch):
			hasDigit = true
		default:
			hasSpecial = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
		errs = append(errs, "Mật khẩu phải có chữ hoa, chữ thường, chữ số và ký tự đặc biệt")
	}
	if strings.Contains(strings.ToLower(password), strings.ToLower(username)) {
		errs = append(errs, "Mật khẩu không được chứa tên đăng nhập")
	}
	return errs
}

// Hàm ValidatePIN: kiểm tra PIN nhân viên phải đủ 6 số và không dễ đoán
func ValidatePIN(pin, phone string) error {
	if len(pin) != 6 {
		return errors.New("PIN phải gồm đúng 6 chữ số")
	}
	for _, ch := range pin {
		if ch < '0' || ch > '9' {
			return errors.New("PIN phải gồm đúng 6 chữ số")
		}
	}
	// PIN kiểu 111111, 123456, 654321 là dễ đoán nên không cho đặt
	allSame, ascending, descending := true, true, true
	for i := 1; i < 6; i++ {
		if pin[i] != pin[0] {
			allSame = false
		}
		if pin[i] != pin[i-1]+1 {
			ascending = false
		}
		if pin[i] != pin[i-1]-1 {
			descending = false
		}
	}
	if allSame || ascending || descending {
		return errors.New("PIN quá dễ đoán (các số giống nhau hoặc liên tiếp)")
	}
	if strings.HasSuffix(phone, pin) {
		return errors.New("PIN không được trùng 6 số cuối số điện thoại")
	}
	return nil
}
