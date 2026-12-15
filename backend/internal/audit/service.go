package audit

import (
	"bytes"
	"encoding/csv"
	"encoding/json"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ nhật ký hệ thống: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo *Repository
}

// Hàm NewService: tạo Service của nghiệp vụ nhật ký hệ thống
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Hàm RecordStaffAction: ghi nhật ký hệ thống cho một thao tác của nhân viên
func (sv *Service) RecordStaffAction(staffID, action, target string, detail any, ip, device string) {
	sv.repo.Audit("HE_THONG", "STAFF", staffID, action, target, detail, ip, device)
}

// Hàm RecordStaffLogin: nhân viên đăng nhập thành công thì lưu IP, trình duyệt của phiên
// (để sau này xem và đăng xuất phiên từ xa) rồi ghi nhật ký đăng nhập
func (sv *Service) RecordStaffLogin(staffID, sessionID, ip, userAgent, device string) {
	if sessionID != "" {
		sv.repo.SetSessionClient(sessionID, ip, userAgent)
	}
	sv.repo.Audit("HE_THONG", "STAFF", staffID, "LOGIN", sessionID, nil, ip, device)
}

// Hàm AuditLogs: nhật ký loại HE_THONG, mới nhất trước, có chia trang (size từ 1 đến 100)
func (sv *Service) AuditLogs(group, q, fromS, toS string, page, size int) (map[string]any, error) {
	prefix, ok := shared.AuditGroups[group]
	if !ok {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "group phải là LOGIN, LOGOUT, STAFF, RBAC, RATES, ACTIVATE, ANNOUNCE, CONFIG, SESSION hoặc SECURITY")
	}
	if page < 1 || size < 1 || size > 100 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "page phải từ 1 trở lên, size từ 1 đến 100")
	}
	from, to, err := shared.AuditRange(fromS, toS)
	if err != nil {
		return nil, err
	}
	items, total, err := sv.repo.ListAuditLogs("HE_THONG", prefix, cutQ(q), from, to, size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": items, "page": page, "size": size, "total": total, "total_pages": (total + size - 1) / size}, nil
}

// Hàm cutQ: từ khóa tìm tối đa 50 ký tự
func cutQ(q string) string {
	if len([]rune(q)) > 50 {
		return string([]rune(q)[:50])
	}
	return q
}

// Hàm AuditCSV: AD-10 xuất CSV đúng các bản ghi theo bộ lọc đang chọn.
// Thêm BOM (EF BB BF) ở đầu để Excel đọc đúng tiếng Việt. Trả về nội dung file và số dòng.
func (sv *Service) AuditCSV(group, q, fromS, toS string) ([]byte, int, error) {
	head, rows, err := sv.AuditRows(group, q, fromS, toS)
	if err != nil {
		return nil, 0, err
	}
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(&buf)
	w.Write(head)
	w.WriteAll(rows)
	w.Flush()
	return buf.Bytes(), len(rows), w.Error()
}

// Hàm AuditRows: lấy dòng nhật ký theo bộ lọc dạng bảng chữ (web dùng để làm file Excel)
func (sv *Service) AuditRows(group, q, fromS, toS string) ([]string, [][]string, error) {
	prefix, ok := shared.AuditGroups[group]
	if !ok {
		return nil, nil, utils.NewError(400, "VALIDATION_ERROR", "group không hợp lệ")
	}
	from, to, err := shared.AuditRange(fromS, toS)
	if err != nil {
		return nil, nil, err
	}
	items, _, err := sv.repo.ListAuditLogs("HE_THONG", prefix, cutQ(q), from, to, 0, 0)
	if err != nil {
		return nil, nil, err
	}
	str := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	rows := [][]string{}
	for _, r := range items {
		detail := ""
		if r.Detail != nil {
			b, _ := json.Marshal(r.Detail)
			detail = string(b)
		}
		rows = append(rows, []string{r.CreatedAt.In(shared.VnZone).Format("02/01/2006 15:04:05"), str(r.Actor), str(r.ActorName), r.Action, str(r.Target), detail, str(r.IP), str(r.Device)})
	}
	return []string{"Thời gian", "Tên đăng nhập", "Họ tên", "Hành động", "Đối tượng", "Chi tiết", "IP", "Thiết bị"}, rows, nil
}
