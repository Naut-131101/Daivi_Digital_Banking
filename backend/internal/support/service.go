package support

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ hỗ trợ khách hàng: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo             *Repository
	accountRepo      *account.Repository
	auditRepo        *audit.Repository
	notificationRepo *notification.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ hỗ trợ khách hàng
func NewService(repo *Repository, accountRepo *account.Repository, auditRepo *audit.Repository, notificationRepo *notification.Repository) *Service {
	return &Service{repo: repo, accountRepo: accountRepo, auditRepo: auditRepo, notificationRepo: notificationRepo}
}

// ============================================================
// Phần U-31: KHÁCH GỬI KHIẾU NẠI / TRA SOÁT; GD-09: GDV TIẾP NHẬN VÀ XỬ LÝ
// - Tra soát giao dịch: chọn giao dịch trong 60 ngày gần nhất, hạn xử lý 5 ngày.
// - Khiếu nại khác: hạn xử lý 3 ngày.
// - Mỗi khách có tối đa 5 phiếu chưa đóng. Ảnh đính kèm JPG/PNG tối đa 2 MB.
// - Phiếu đóng rồi thì khách đánh giá từ 1 đến 5 sao.
// ============================================================

var ticketCategories = map[string]int{"INQUIRY": 5, "CARD": 3, "ACCOUNT": 3, "APP": 3, "SERVICE": 3, "OTHER": 3}

var ErrTicketNotFound = utils.NewError(404, "TICKET_NOT_FOUND", "Không tìm thấy phiếu")

// Struct TicketInput: dữ liệu khách nhập khi tạo phiếu
type TicketInput struct {
	Category       string `json:"category"`
	Subject        string `json:"subject"`
	TransactionRef string `json:"transaction_ref"`
	Body           string `json:"body"`
	Image          string `json:"image"`
}

// Hàm CreateTicket: khách tạo phiếu khiếu nại / tra soát mới
func (sv *Service) CreateTicket(cur *models.CurrentCustomer, in TicketInput) (map[string]any, error) {
	fe := map[string]string{}
	days, ok := ticketCategories[in.Category]
	if !ok {
		fe["category"] = "Chọn loại vấn đề"
	}
	subject := strings.Join(strings.Fields(in.Subject), " ")
	if n := utf8.RuneCountInString(subject); n < 5 || n > 120 {
		fe["subject"] = "Tiêu đề từ 5 đến 120 ký tự"
	}
	body := strings.TrimSpace(in.Body)
	if n := utf8.RuneCountInString(body); n < 20 || n > 2000 {
		fe["body"] = "Mô tả rõ vấn đề, từ 20 đến 2.000 ký tự"
	}
	var ref *string
	if in.Category == "INQUIRY" {
		r := strings.TrimSpace(in.TransactionRef)
		if r == "" {
			fe["transaction_ref"] = "Chọn giao dịch cần tra soát"
		} else if t, err := sv.accountRepo.CustomerTransaction(cur.UserID, r); err != nil {
			fe["transaction_ref"] = "Không tìm thấy giao dịch"
		} else if time.Since(t.CreatedAt) > 60*24*time.Hour {
			fe["transaction_ref"] = "Chỉ tra soát giao dịch trong 60 ngày gần nhất"
		} else {
			ref = &r
		}
	}
	img, mime, err := shared.OptImage(in.Image)
	if err != nil {
		fe["image"] = err.(*utils.AppError).Message
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	if sv.repo.OpenTicketCount(cur.UserID) >= 5 {
		return nil, utils.NewError(429, "TOO_MANY_TICKETS", "Bạn đang có 5 phiếu chưa xử lý xong. Vui lòng chờ phản hồi trước khi gửi thêm.")
	}
	code := "KN" + shared.RandomDigits(6)
	// GD-09 (chốt 28/11): hạn nội bộ tính theo ngày làm việc (tra soát 5 ngày, loại khác 3 ngày)
	due := AddWorkdays(time.Now(), days)
	id, err := sv.repo.CreateTicketRepo(code, cur.UserID, in.Category, subject, ref, body, img, mime, due)
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("HE_THONG", "CUSTOMER", cur.UserID, "TICKET_CREATE", code, map[string]any{"category": in.Category}, "", "")
	return map[string]any{"id": id, "code": code, "due_at": due, "message": "Đã gửi phiếu " + code}, nil
}

// Hàm CustomerTickets: danh sách phiếu của khách
func (sv *Service) CustomerTickets(cur *models.CurrentCustomer, status string, page, size int) (map[string]any, error) {
	page, size = shared.PageSize(page, size)
	list, total, counts, err := sv.repo.ListTickets(TicketFilter{UserID: cur.UserID, Status: status, Side: "CUSTOMER", Limit: size, Offset: (page - 1) * size})
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].UserID, list[i].CustomerName, list[i].CIF, list[i].AssignedID, list[i].AssignedTo = "", "", "", nil, nil
	}
	return map[string]any{"items": list, "total": total, "page": page, "size": size, "counts": counts}, nil
}

// Hàm ownTicket: lấy phiếu và kiểm tra có đúng là phiếu của khách này không
func (sv *Service) ownTicket(cur *models.CurrentCustomer, id int64) (*Ticket, error) {
	t, err := sv.repo.GetTicket(id, "CUSTOMER")
	if errors.Is(err, shared.ErrNotFound) || (err == nil && t.UserID != cur.UserID) {
		return nil, ErrTicketNotFound
	}
	return t, err
}

// Hàm ticketView: phiếu kèm các tin nhắn để trả về web
func (sv *Service) ticketView(t *Ticket, userID string) (map[string]any, error) {
	msgs, err := sv.repo.TicketMessages(t.ID)
	if err != nil {
		return nil, err
	}
	r := map[string]any{"ticket": t, "messages": msgs}
	if t.TransactionRef != nil {
		if tx, err := sv.accountRepo.CustomerTransaction(userID, *t.TransactionRef); err == nil {
			r["transaction"] = tx
		}
	}
	return r, nil
}

// Hàm CustomerTicket: khách xem một phiếu
func (sv *Service) CustomerTicket(cur *models.CurrentCustomer, id int64) (map[string]any, error) {
	t, err := sv.ownTicket(cur, id)
	if err != nil {
		return nil, err
	}
	uid := t.UserID
	t.UserID, t.CustomerName, t.CIF, t.AssignedID, t.AssignedTo = "", "", "", nil, nil
	r, err := sv.ticketView(t, uid)
	if err == nil {
		msgs := r["messages"].([]TicketMessage)
		for i := range msgs {
			msgs[i].StaffName = nil // khách chỉ thấy chữ "DAIVI", không thấy tên nhân viên
		}
	}
	return r, err
}

// Struct TicketReplyInput: nội dung trả lời và ảnh đính kèm
type TicketReplyInput struct {
	Body    string `json:"body"`
	Image   string `json:"image"`
	AskMore bool   `json:"ask_more"` // GDV yêu cầu khách bổ sung thêm
}

// Hàm checkReply: kiểm tra nội dung trả lời và ảnh đính kèm
func checkReply(in TicketReplyInput) (string, []byte, string, error) {
	body := strings.TrimSpace(in.Body)
	if n := utf8.RuneCountInString(body); n < 2 || n > 2000 {
		return "", nil, "", utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(map[string]string{"body": "Nội dung từ 2 đến 2.000 ký tự"})
	}
	img, mime, err := shared.OptImage(in.Image)
	if err != nil {
		return "", nil, "", utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(map[string]string{"image": err.(*utils.AppError).Message})
	}
	return body, img, mime, nil
}

// Hàm CustomerReplyTicket: khách trả lời trong phiếu
func (sv *Service) CustomerReplyTicket(cur *models.CurrentCustomer, id int64, in TicketReplyInput) (map[string]any, error) {
	t, err := sv.ownTicket(cur, id)
	if err != nil {
		return nil, err
	}
	if t.Status == "RESOLVED" {
		return nil, utils.NewError(409, "TICKET_CLOSED", "Phiếu đã đóng. Gửi phiếu mới nếu vấn đề chưa được giải quyết.")
	}
	body, img, mime, err := checkReply(in)
	if err != nil {
		return nil, err
	}
	if err := sv.repo.AddTicketMessage(id, "CUSTOMER", nil, body, img, mime); err != nil {
		return nil, err
	}
	if t.Status == "WAITING_CUSTOMER" {
		sv.repo.SetTicketState(id, "IN_PROGRESS", "", "")
	}
	return sv.CustomerTicket(cur, id)
}

// Struct RateInput: số sao và nhận xét
type RateInput struct {
	Rating int    `json:"rating"`
	Note   string `json:"note"`
}

// Hàm RateTicket: khách đánh giá phiếu đã đóng
func (sv *Service) RateTicket(cur *models.CurrentCustomer, id int64, in RateInput) (map[string]any, error) {
	t, err := sv.ownTicket(cur, id)
	if err != nil {
		return nil, err
	}
	if in.Rating < 1 || in.Rating > 5 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(map[string]string{"rating": "Chọn từ 1 đến 5 sao"})
	}
	if t.Status != "RESOLVED" || t.Rating != nil {
		return nil, utils.NewError(409, "TICKET_NOT_RATABLE", "Chỉ đánh giá được phiếu đã đóng và chưa đánh giá")
	}
	note := strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(note) > 300 {
		note = string([]rune(note)[:300])
	}
	if err := sv.repo.RateTicketRepo(id, in.Rating, note); err != nil {
		return nil, err
	}
	return sv.CustomerTicket(cur, id)
}

// Hàm CustomerRecentTransactions: giao dịch gần đây để khách chọn khi tra soát
func (sv *Service) CustomerRecentTransactions(cur *models.CurrentCustomer) (map[string]any, error) {
	list, err := sv.accountRepo.TicketableTransactions(cur.UserID, 30)
	return map[string]any{"items": list}, err
}

// ---------- Phần GD-09 dành cho GDV ----------

// Hàm StaffTickets: danh sách phiếu cho GDV, có lọc theo trạng thái, tìm kiếm và "phiếu của tôi"
func (sv *Service) StaffTickets(user *models.CurrentUser, status, q string, mine bool, page, size int) (map[string]any, error) {
	page, size = shared.PageSize(page, size)
	f := TicketFilter{Status: status, Q: strings.TrimSpace(q), Side: "STAFF", StaffID: user.StaffID, Limit: size, Offset: (page - 1) * size}
	if mine {
		f.Mine = user.StaffID
	}
	list, total, counts, err := sv.repo.ListTickets(f)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": list, "total": total, "page": page, "size": size, "counts": counts}, nil
}

// Hàm staffTicket: lấy phiếu cho nhân viên xem
func (sv *Service) staffTicket(id int64) (*Ticket, error) {
	t, err := sv.repo.GetTicket(id, "STAFF")
	if errors.Is(err, shared.ErrNotFound) {
		return nil, ErrTicketNotFound
	}
	return t, err
}

// Hàm StaffTicket: GDV xem một phiếu (có ghi nhật ký)
func (sv *Service) StaffTicket(user *models.CurrentUser, id int64, ip, ua string) (map[string]any, error) {
	t, err := sv.staffTicket(id)
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "TICKET_VIEW", t.UserID, map[string]any{"code": t.Code}, ip, ua)
	r, err := sv.ticketView(t, t.UserID)
	if err == nil {
		r["account_no"] = sv.repo.MainAccountNo(t.UserID) // để GDV đề xuất điều chỉnh sổ cái (KS-05)
	}
	return r, err
}

// Hàm TakeTicket: GDV nhận phiếu mới để xử lý
func (sv *Service) TakeTicket(user *models.CurrentUser, id int64, ip, ua string) (map[string]any, error) {
	t, err := sv.staffTicket(id)
	if err != nil {
		return nil, err
	}
	if t.Status == "RESOLVED" {
		return nil, utils.NewError(409, "TICKET_CLOSED", "Phiếu đã đóng")
	}
	if t.AssignedID != nil && *t.AssignedID != user.StaffID {
		return nil, utils.NewError(409, "TICKET_TAKEN", "Phiếu đang do "+shared.Strv(t.AssignedTo)+" xử lý")
	}
	st := t.Status
	if st == "OPEN" {
		st = "IN_PROGRESS"
	}
	if err := sv.repo.SetTicketState(id, st, user.StaffID, ""); err != nil {
		return nil, err
	}
	if t.Status == "OPEN" {
		sv.repo.AddTicketMessage(id, "SYSTEM", &user.StaffID, "Phiếu đã được tiếp nhận và đang xử lý.", nil, "")
		sv.notificationRepo.Notify(t.UserID, "SUPPORT", "Phiếu "+t.Code+" đã được tiếp nhận", "Hạn xử lý trước "+t.DueAt.In(shared.VnZone).Format("15:04 02/01/2006")+".")
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "TICKET_TAKE", t.UserID, map[string]any{"code": t.Code}, ip, ua)
	return sv.StaffTicket(user, id, ip, ua)
}

// Hàm mustOwn: chỉ GDV đang giữ phiếu mới được thao tác
func mustOwn(user *models.CurrentUser, t *Ticket) error {
	if t.Status == "RESOLVED" {
		return utils.NewError(409, "TICKET_CLOSED", "Phiếu đã đóng")
	}
	if t.AssignedID == nil || *t.AssignedID != user.StaffID {
		return utils.NewError(409, "TICKET_NOT_MINE", "Bấm Nhận xử lý trước khi trả lời phiếu này")
	}
	return nil
}

// Hàm StaffReplyTicket: GDV trả lời khách (có thể yêu cầu khách bổ sung)
func (sv *Service) StaffReplyTicket(user *models.CurrentUser, id int64, in TicketReplyInput, ip, ua string) (map[string]any, error) {
	t, err := sv.staffTicket(id)
	if err != nil {
		return nil, err
	}
	if err := mustOwn(user, t); err != nil {
		return nil, err
	}
	body, img, mime, err := checkReply(in)
	if err != nil {
		return nil, err
	}
	if err := sv.repo.AddTicketMessage(id, "STAFF", &user.StaffID, body, img, mime); err != nil {
		return nil, err
	}
	st, title := "IN_PROGRESS", "Phiếu "+t.Code+" có phản hồi mới"
	if t.Status == "FORWARDED" {
		st = "FORWARDED"
	}
	if in.AskMore {
		st, title = "WAITING_CUSTOMER", "Phiếu "+t.Code+" cần bạn bổ sung thông tin"
	}
	if err := sv.repo.SetTicketState(id, st, "", ""); err != nil {
		return nil, err
	}
	sv.notificationRepo.Notify(t.UserID, "SUPPORT", title, "Mở Hỗ trợ để xem và trả lời.")
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "TICKET_REPLY", t.UserID, map[string]any{"code": t.Code, "ask_more": in.AskMore}, ip, ua)
	return sv.StaffTicket(user, id, ip, ua)
}

// Hàm ForwardTicket: phiếu tra soát chuyển tiền tới ngân hàng khác → gửi yêu cầu tra soát cho ngân hàng nhận qua NAPAS (giả lập)
func (sv *Service) ForwardTicket(user *models.CurrentUser, id int64, ip, ua string) (map[string]any, error) {
	t, err := sv.staffTicket(id)
	if err != nil {
		return nil, err
	}
	if err := mustOwn(user, t); err != nil {
		return nil, err
	}
	if t.Category != "INQUIRY" || t.TransactionRef == nil {
		return nil, utils.NewError(409, "NOT_INQUIRY", "Chỉ phiếu tra soát giao dịch mới gửi được cho ngân hàng nhận")
	}
	tx, err := sv.accountRepo.CustomerTransaction(t.UserID, *t.TransactionRef)
	if err != nil {
		return nil, err
	}
	if tx.Bank == nil || *tx.Bank == "" || strings.Contains(strings.ToUpper(*tx.Bank), "DAIVI") {
		return nil, utils.NewError(409, "INTERNAL_TX", "Giao dịch trong DAIVI, tự tra soát không cần gửi ngân hàng khác")
	}
	if t.Status == "FORWARDED" {
		return nil, utils.NewError(409, "ALREADY_FORWARDED", "Đã gửi yêu cầu cho ngân hàng nhận")
	}
	sv.repo.AddTicketMessage(id, "SYSTEM", &user.StaffID, "Đã gửi yêu cầu tra soát giao dịch "+tx.Ref+" tới "+*tx.Bank+" qua NAPAS. Ngân hàng nhận thường phản hồi trong 3 ngày làm việc.", nil, "")
	sv.repo.SetTicketState(id, "FORWARDED", "", "")
	sv.notificationRepo.Notify(t.UserID, "SUPPORT", "Phiếu "+t.Code+" đã chuyển ngân hàng nhận", "DAIVI đã gửi yêu cầu tra soát tới "+*tx.Bank+".")
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "TICKET_FORWARD", t.UserID, map[string]any{"code": t.Code, "bank": *tx.Bank}, ip, ua)
	return sv.StaffTicket(user, id, ip, ua)
}

// Struct CloseTicketInput: kết quả xử lý và ghi chú khi đóng phiếu
type CloseTicketInput struct {
	Result string `json:"result"` // ACCEPTED, REJECTED hoặc INFO
	Body   string `json:"body"`
}

// Hàm CloseTicket: GDV đóng phiếu và ghi kết quả
func (sv *Service) CloseTicket(user *models.CurrentUser, id int64, in CloseTicketInput, ip, ua string) (map[string]any, error) {
	t, err := sv.staffTicket(id)
	if err != nil {
		return nil, err
	}
	if err := mustOwn(user, t); err != nil {
		return nil, err
	}
	fe := map[string]string{}
	if in.Result != "ACCEPTED" && in.Result != "REJECTED" && in.Result != "INFO" {
		fe["result"] = "Chọn kết quả xử lý"
	}
	body := strings.TrimSpace(in.Body)
	if n := utf8.RuneCountInString(body); n < 10 || n > 2000 {
		fe["body"] = "Ghi kết quả gửi khách (10 đến 2.000 ký tự)"
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	sv.repo.AddTicketMessage(id, "STAFF", &user.StaffID, body, nil, "")
	if err := sv.repo.SetTicketState(id, "RESOLVED", "", in.Result); err != nil {
		return nil, err
	}
	sv.notificationRepo.Notify(t.UserID, "SUPPORT", "Phiếu "+t.Code+" đã xử lý xong", "Mở Hỗ trợ để xem kết quả và đánh giá.")
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "TICKET_CLOSE", t.UserID, map[string]any{"code": t.Code, "result": in.Result}, ip, ua)
	return sv.StaffTicket(user, id, ip, ua)
}
