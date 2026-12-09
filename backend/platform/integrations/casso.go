package integrations

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

// Tra tên chủ tài khoản thật ở ngân hàng khác qua Casso Open Platform (dịch vụ tra cứu của VietQR).
// Chỉ tra tên thôi, KHÔNG chuyển tiền thật: tiền vẫn chỉ trừ trong DAIVI (NAPAS là giả lập).
// Cần đặt trong .env: CASSO_APP_ID, CASSO_APP_SECRET (tạo ứng dụng ở open.casso.vn, bật quyền paykit:lookup:read).
// Không có 2 biến này thì DAIVI chỉ dùng danh sách tài khoản mẫu.

var (
	ErrLookupOff      = errors.New("chưa cấu hình tra cứu tên")
	ErrLookupNotFound = errors.New("không tìm thấy tài khoản")
	ErrLookupBusy     = errors.New("dịch vụ tra cứu đang bận")
)

var cassoBase = "https://openapi.casso.vn"

var cassoHTTP = &http.Client{Timeout: 8 * time.Second}

var cassoTok struct {
	sync.Mutex
	token string
	exp   time.Time
}

// Hàm LookupEnabled: kiểm tra đã cấu hình khóa Casso chưa
func LookupEnabled() bool {
	return os.Getenv("CASSO_APP_ID") != "" && os.Getenv("CASSO_APP_SECRET") != ""
}

// Hàm cassoToken: lấy token đăng nhập của Casso (có rồi và còn hạn thì dùng lại)
func cassoToken() (string, error) {
	cassoTok.Lock()
	defer cassoTok.Unlock()
	if cassoTok.token != "" && time.Now().Before(cassoTok.exp) {
		return cassoTok.token, nil
	}
	body, _ := json.Marshal(map[string]string{"app_id": os.Getenv("CASSO_APP_ID"), "app_secret": os.Getenv("CASSO_APP_SECRET")})
	res, err := cassoHTTP.Post(cassoBase+"/oauth/token", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", ErrLookupBusy
	}
	defer res.Body.Close()
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&out) != nil || out.AccessToken == "" {
		return "", fmt.Errorf("%w: lấy token Casso lỗi HTTP %d", ErrLookupBusy, res.StatusCode)
	}
	ttl := time.Duration(out.ExpiresIn) * time.Second
	if ttl <= 0 || ttl > 15*time.Minute {
		ttl = 15 * time.Minute
	}
	cassoTok.token, cassoTok.exp = out.AccessToken, time.Now().Add(ttl-time.Minute)
	return cassoTok.token, nil
}

// Hàm LookupAccountName: tra tên chủ tài khoản (in hoa, không dấu) theo BIN ngân hàng và số tài khoản
func LookupAccountName(bin, accountNo string) (string, error) {
	if !LookupEnabled() {
		return "", ErrLookupOff
	}
	b, err := strconv.Atoi(bin)
	if err != nil {
		return "", ErrLookupNotFound
	}
	for try := 0; try < 2; try++ {
		tok, err := cassoToken()
		if err != nil {
			return "", err
		}
		body, _ := json.Marshal(map[string]any{"bin": b, "accountNumber": accountNo})
		req, _ := http.NewRequest("POST", cassoBase+"/paykit/v1/lookup", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		res, err := cassoHTTP.Do(req)
		if err != nil {
			return "", ErrLookupBusy
		}
		var out struct {
			Code string `json:"code"`
			Desc string `json:"desc"`
			Data struct {
				AccountName string `json:"accountName"`
			} `json:"data"`
		}
		json.NewDecoder(res.Body).Decode(&out)
		res.Body.Close()
		switch {
		case res.StatusCode == 401 && try == 0: // token hết hạn thì lấy token mới rồi thử lại một lần
			cassoTok.Lock()
			cassoTok.token = ""
			cassoTok.Unlock()
			continue
		case res.StatusCode == 400:
			return "", ErrLookupNotFound
		case res.StatusCode != 200:
			return "", fmt.Errorf("%w: HTTP %d", ErrLookupBusy, res.StatusCode)
		case out.Code == "00" && out.Data.AccountName != "":
			return out.Data.AccountName, nil
		case out.Code == "42" || out.Code == "21" || out.Code == "22":
			return "", ErrLookupNotFound
		default:
			return "", fmt.Errorf("%w: %s %s", ErrLookupBusy, out.Code, out.Desc)
		}
	}
	return "", ErrLookupBusy
}
