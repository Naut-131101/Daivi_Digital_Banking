package integrations

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// Phần VNeID (giả lập). Nếu làm thật: DAIVI phải đăng ký với Bộ Công an để được cấp khóa,
// dữ liệu công dân trả về có chữ ký số của Bộ Công an, DAIVI phải kiểm tra chữ ký rồi mới dùng.
// Ở đây em dùng HMAC với một khóa giả lập để thay cho chữ ký số.

var vneidKey = []byte("vneid-gia-lap-khoa-bo-cong-an")

// Struct CitizenData: thông tin công dân mà VNeID chia sẻ cho ngân hàng
type CitizenData struct {
	IDNumber    string `json:"id_number"`
	FullName    string `json:"full_name"`
	DOB         string `json:"dob"`
	Gender      string `json:"gender"`
	Nationality string `json:"nationality"`
	Hometown    string `json:"hometown"`
	Address     string `json:"address"`
	IssueDate   string `json:"issue_date"`
	Expiry      string `json:"expiry"`
	Level       int    `json:"level"` // mức định danh 1 hoặc 2
}

// Hàm SignCitizen: giả lập phía VNeID ký dữ liệu công dân
func SignCitizen(d CitizenData) string {
	b, _ := json.Marshal(d)
	m := hmac.New(sha256.New, vneidKey)
	m.Write(b)
	return hex.EncodeToString(m.Sum(nil))
}

// Hàm VerifyCitizen: kiểm tra chữ ký của dữ liệu VNeID có đúng không
func VerifyCitizen(d CitizenData, signature string) bool {
	return hmac.Equal([]byte(SignCitizen(d)), []byte(signature))
}
