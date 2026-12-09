package support

import (
	"errors"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ hỗ trợ khách hàng: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ hỗ trợ khách hàng
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Hàm MainAccountNo: lấy tài khoản thanh toán đầu tiên của khách
func (rp *Repository) MainAccountNo(userID string) string {
	var n string
	rp.db.QueryRow(shared.Ctx, `SELECT account_no FROM accounts WHERE user_id::text = $1 ORDER BY is_default DESC, opened_at LIMIT 1`, userID).Scan(&n)
	return n
}

// ============================================================
// Phần U-31 / GD-09: PHIẾU KHIẾU NẠI, TRA SOÁT
// ============================================================

// Struct Ticket: một phiếu khiếu nại / tra soát
type Ticket struct {
	ID             int64      `json:"id"`
	Code           string     `json:"code"`
	UserID         string     `json:"user_id,omitempty"`
	CustomerName   string     `json:"customer_name,omitempty"`
	CIF            string     `json:"cif,omitempty"`
	Category       string     `json:"category"`
	Subject        string     `json:"subject"`
	TransactionRef *string    `json:"transaction_ref"`
	Status         string     `json:"status"`
	AssignedTo     *string    `json:"assigned_to"`
	AssignedID     *string    `json:"assigned_id,omitempty"`
	Result         *string    `json:"result"`
	Rating         *int       `json:"rating"`
	RatingNote     *string    `json:"rating_note"`
	DueAt          time.Time  `json:"due_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	ClosedAt       *time.Time `json:"closed_at"`
	Unread         bool       `json:"unread"` // tin nhắn mới nhất là của phía bên kia (chưa đọc)
	// GD-09 (chốt 28/11): trần theo quy định 30 ngày làm việc (TT 23/2014, sửa bởi TT 02/2019),
	// thẻ quốc tế 105 ngày làm việc; còn 5 ngày làm việc thì cảnh báo
	LegalDueAt time.Time `json:"legal_due_at"`
	LegalWarn  bool      `json:"legal_warn"`
	Overdue    bool      `json:"overdue"` // quá hạn nội bộ (5 ngày làm việc tra soát, 3 ngày loại khác)
}

// Hàm AddWorkdays: cộng n ngày làm việc (bỏ thứ 7, chủ nhật; đồ án chưa tính ngày lễ)
func AddWorkdays(t time.Time, n int) time.Time {
	for n > 0 {
		t = t.AddDate(0, 0, 1)
		if wd := t.Weekday(); wd != time.Saturday && wd != time.Sunday {
			n--
		}
	}
	return t
}

// Hàm WorkdaysBetween: số ngày làm việc từ a tới b
func WorkdaysBetween(a, b time.Time) int {
	n := 0
	for a.Before(b) {
		a = a.AddDate(0, 0, 1)
		if wd := a.Weekday(); wd != time.Saturday && wd != time.Sunday && !a.After(b) {
			n++
		}
	}
	return n
}

// Struct TicketMessage: một tin nhắn trong phiếu
type TicketMessage struct {
	ID        int64     `json:"id"`
	Author    string    `json:"author"` // CUSTOMER, STAFF hoặc SYSTEM
	StaffName *string   `json:"staff_name"`
	Body      string    `json:"body"`
	Image     *string   `json:"image"`
	CreatedAt time.Time `json:"created_at"`
}

const ticketCols = `t.id, t.code, t.user_id, p.full_name, u.cif, t.category, t.subject, t.transaction_ref, t.status, s.full_name, t.assigned_to::text,
	t.result, t.rating, t.rating_note, t.due_at, t.created_at, t.updated_at, t.closed_at,
	COALESCE((SELECT m.author FROM ticket_messages m WHERE m.ticket_id = t.id ORDER BY m.id DESC LIMIT 1), '')
	FROM tickets t JOIN users u ON u.id = t.user_id JOIN profiles p ON p.user_id = u.id LEFT JOIN staff s ON s.id = t.assigned_to`

// Hàm scanTicket: đọc một dòng kết quả SQL vào struct Ticket
func scanTicket(row pgx.Row, side string) (*Ticket, error) {
	var t Ticket
	var last string
	err := row.Scan(&t.ID, &t.Code, &t.UserID, &t.CustomerName, &t.CIF, &t.Category, &t.Subject, &t.TransactionRef, &t.Status, &t.AssignedTo, &t.AssignedID,
		&t.Result, &t.Rating, &t.RatingNote, &t.DueAt, &t.CreatedAt, &t.UpdatedAt, &t.ClosedAt, &last)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	t.Unread = last != "" && last != side && last != "SYSTEM" && t.Status != "RESOLVED"
	legal := 30
	if t.Category == "CARD" {
		legal = 105
	}
	t.LegalDueAt = AddWorkdays(t.CreatedAt, legal)
	open := t.Status != "RESOLVED"
	t.Overdue = open && time.Now().After(t.DueAt)
	t.LegalWarn = open && WorkdaysBetween(time.Now(), t.LegalDueAt) <= 5
	return &t, err
}

// Hàm CreateTicket: tạo phiếu khiếu nại mới (kèm tin nhắn đầu tiên và ảnh nếu có), trả về id
func (rp *Repository) CreateTicketRepo(code, userID, category, subject string, txRef *string, body string, img []byte, mime string, due time.Time) (int64, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(shared.Ctx)
	var id int64
	if err := tx.QueryRow(shared.Ctx, `INSERT INTO tickets (code, user_id, category, subject, transaction_ref, due_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		code, userID, category, subject, txRef, due).Scan(&id); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(shared.Ctx, `INSERT INTO ticket_messages (ticket_id, author, body, image, image_mime) VALUES ($1, 'CUSTOMER', $2, $3, NULLIF($4, ''))`,
		id, body, img, mime); err != nil {
		return 0, err
	}
	return id, tx.Commit(shared.Ctx)
}

// Hàm OpenTicketCount: đếm số phiếu chưa đóng của khách (để chặn gửi quá nhiều)
func (rp *Repository) OpenTicketCount(userID string) int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM tickets WHERE user_id::text = $1 AND status <> 'RESOLVED'`, userID).Scan(&n)
	return n
}

// Struct TicketFilter: điều kiện lọc danh sách phiếu
type TicketFilter struct {
	UserID  string // khách xem phiếu của mình
	Status  string // OPEN, ACTIVE (chưa đóng), WAITING_CUSTOMER, FORWARDED, RESOLVED hoặc OVERDUE
	Mine    string // staffID: phiếu tôi đang xử lý
	Q       string
	Side    string // CUSTOMER hoặc STAFF
	StaffID string // nhân viên đang xem (để đếm phiếu của tôi)
	Limit   int
	Offset  int
}

// Hàm ListTickets: danh sách phiếu theo bộ lọc, trả thêm số phiếu theo từng trạng thái
func (rp *Repository) ListTickets(f TicketFilter) ([]Ticket, int, map[string]int, error) {
	where := ` WHERE ($1 = '' OR t.user_id::text = $1)
		AND ($2 = '' OR ($2 = 'ACTIVE' AND t.status <> 'RESOLVED') OR ($2 = 'OVERDUE' AND t.status <> 'RESOLVED' AND t.due_at < now()) OR t.status = $2)
		AND ($3 = '' OR t.assigned_to::text = $3)
		AND ($4 = '' OR t.code ILIKE '%' || $4 || '%' OR unaccent_vi(p.full_name) LIKE '%' || unaccent_vi($4) || '%' OR t.subject ILIKE '%' || $4 || '%')`
	args := []any{f.UserID, f.Status, f.Mine, f.Q}
	var total int
	if err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM tickets t JOIN profiles p ON p.user_id = t.user_id`+where, args...).Scan(&total); err != nil {
		return nil, 0, nil, err
	}
	counts := map[string]int{}
	var open, overdue, waiting, mine int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FILTER (WHERE status = 'OPEN'), count(*) FILTER (WHERE status <> 'RESOLVED' AND due_at < now()),
		count(*) FILTER (WHERE status = 'WAITING_CUSTOMER'), count(*) FILTER (WHERE status <> 'RESOLVED' AND assigned_to::text = $2)
		FROM tickets WHERE ($1 = '' OR user_id::text = $1)`, f.UserID, f.StaffID).Scan(&open, &overdue, &waiting, &mine)
	counts["OPEN"], counts["OVERDUE"], counts["WAITING_CUSTOMER"], counts["MINE"] = open, overdue, waiting, mine
	order := ` ORDER BY t.status = 'RESOLVED', t.due_at ASC`
	if f.Side == "CUSTOMER" {
		order = ` ORDER BY t.status = 'RESOLVED', t.updated_at DESC`
	}
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+ticketCols+where+order+` LIMIT $5 OFFSET $6`, append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, nil, err
	}
	defer rows.Close()
	list := []Ticket{}
	for rows.Next() {
		t, err := scanTicket(rows, f.Side)
		if err != nil {
			return nil, 0, nil, err
		}
		list = append(list, *t)
	}
	return list, total, counts, rows.Err()
}

// Hàm GetTicket: lấy một phiếu theo id
func (rp *Repository) GetTicket(id int64, side string) (*Ticket, error) {
	return scanTicket(rp.db.QueryRow(shared.Ctx, `SELECT `+ticketCols+` WHERE t.id = $1`, id), side)
}

// Hàm TicketMessages: các tin nhắn của phiếu
func (rp *Repository) TicketMessages(id int64) ([]TicketMessage, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT m.id, m.author, s.full_name, m.body, m.image, m.image_mime, m.created_at
		FROM ticket_messages m LEFT JOIN staff s ON s.id = m.staff_id WHERE m.ticket_id = $1 ORDER BY m.id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []TicketMessage{}
	for rows.Next() {
		var m TicketMessage
		var img []byte
		var mime *string
		if err := rows.Scan(&m.ID, &m.Author, &m.StaffName, &m.Body, &img, &mime, &m.CreatedAt); err != nil {
			return nil, err
		}
		if img != nil && mime != nil {
			s := "data:" + *mime + ";base64," + shared.B64(img)
			m.Image = &s
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

// Hàm AddTicketMessage: thêm tin nhắn vào phiếu
func (rp *Repository) AddTicketMessage(ticketID int64, author string, staffID *string, body string, img []byte, mime string) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO ticket_messages (ticket_id, author, staff_id, body, image, image_mime) VALUES ($1, $2, $3::uuid, $4, $5, NULLIF($6, ''))`,
		ticketID, author, staffID, body, img, mime)
	if err == nil {
		rp.db.Exec(shared.Ctx, `UPDATE tickets SET updated_at = now() WHERE id = $1`, ticketID)
	}
	return err
}

// Hàm SetTicketState: đổi trạng thái phiếu; assign khác rỗng thì giao cho nhân viên đó; result khác rỗng thì ghi kết quả và đóng phiếu
func (rp *Repository) SetTicketState(id int64, status, assign, result string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE tickets SET status = $2::varchar, updated_at = now(),
		assigned_to = COALESCE(NULLIF($3::text, '')::uuid, assigned_to), result = COALESCE(NULLIF($4::varchar, ''), result),
		closed_at = CASE WHEN $2::varchar = 'RESOLVED' THEN now() ELSE closed_at END WHERE id = $1`, id, status, assign, result)
	return err
}

// Hàm RateTicket: lưu đánh giá của khách
func (rp *Repository) RateTicketRepo(id int64, rating int, note string) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE tickets SET rating = $2, rating_note = NULLIF($3, '') WHERE id = $1 AND status = 'RESOLVED' AND rating IS NULL`,
		id, rating, note)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}
