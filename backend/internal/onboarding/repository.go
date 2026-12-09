package onboarding

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ mở tài khoản trực tuyến: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ mở tài khoản trực tuyến
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Hàm CIFExists: kiểm tra mã CIF đã có người dùng chưa
func (rp *Repository) CIFExists(cif string) (bool, error) {
	var n int
	err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM users WHERE cif = $1`, cif).Scan(&n)
	return n > 0, err
}

// Hàm AccountNoExists: kiểm tra số tài khoản đã có chưa
func (rp *Repository) AccountNoExists(no string) (bool, error) {
	var n int
	err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM accounts WHERE account_no = $1`, no).Scan(&n)
	return n > 0, err
}

// ===== Phần hồ sơ mở tài khoản (bảng applications) =====

const appColumns = `id, code, access_hash, phone, email, status, method, full_name, id_number, dob, gender,
	nationality, hometown, address, id_issue_date, id_expiry, face_match, occupation, purpose, branch,
	username, note, user_id, dev_temp_password, created_at, submitted_at, updated_at`

// Hàm scanApp: đọc một dòng kết quả SQL vào struct Application
func scanApp(row pgx.Row) (*models.Application, error) {
	var a models.Application
	err := row.Scan(&a.ID, &a.Code, &a.AccessHash, &a.Phone, &a.Email, &a.Status, &a.Method, &a.FullName, &a.IDNumber,
		&a.DOB, &a.Gender, &a.Nationality, &a.Hometown, &a.Address, &a.IDIssueDate, &a.IDExpiry, &a.FaceMatch,
		&a.Occupation, &a.Purpose, &a.Branch, &a.Username, &a.Note, &a.UserID, &a.DevTempPassword,
		&a.CreatedAt, &a.SubmittedAt, &a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &a, err
}

// Hàm CreateApplication: tạo hồ sơ mới với SĐT và email, trả về id
func (rp *Repository) CreateApplication(phone, email, accessHash string) (string, error) {
	var id string
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO applications (phone, email, access_hash) VALUES ($1, $2, $3) RETURNING id`,
		phone, email, accessHash).Scan(&id)
	return id, err
}

// Hàm FindApplication: tìm hồ sơ theo id
func (rp *Repository) FindApplication(id string) (*models.Application, error) {
	return scanApp(rp.db.QueryRow(shared.Ctx, `SELECT `+appColumns+` FROM applications WHERE id::text = $1`, id))
}

// Hàm FindApplicationForLookup: tìm hồ sơ theo mã hồ sơ hoặc số CCCD, số điện thoại phải khớp (U-02)
func (rp *Repository) FindApplicationForLookup(codeOrID, phone string) (*models.Application, error) {
	return scanApp(rp.db.QueryRow(shared.Ctx, `SELECT `+appColumns+` FROM applications
		WHERE (upper(code) = upper($1) OR id_number = $1) AND phone = $2 AND code IS NOT NULL
		ORDER BY submitted_at DESC LIMIT 1`, codeOrID, phone))
}

// Hàm SetApplicationStatus: đổi trạng thái hồ sơ
func (rp *Repository) SetApplicationStatus(id, status string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE applications SET status = $2, updated_at = now() WHERE id::text = $1`, id, status)
	return err
}

// Hàm SaveIdentity: lưu thông tin danh tính lấy từ eKYC hoặc VNeID, chuyển hồ sơ sang IDENTITY_VERIFIED
func (rp *Repository) SaveIdentity(id, method string, d map[string]string, faceMatch *float64) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE applications SET method = $2, full_name = $3, id_number = $4, dob = $5::date,
		gender = $6, nationality = $7, hometown = $8, address = $9, id_issue_date = NULLIF($10, '')::date,
		id_expiry = NULLIF($11, '')::date, face_match = $12, status = 'IDENTITY_VERIFIED', updated_at = now()
		WHERE id::text = $1`, id, method, d["full_name"], d["id_number"], d["dob"], d["gender"], d["nationality"],
		d["hometown"], d["address"], d["issue_date"], d["expiry"], faceMatch)
	return err
}

// Hàm SubmitApplication: gửi hồ sơ, lưu mã hồ sơ, tên đăng nhập dự kiến và chuyển sang PENDING_REVIEW
func (rp *Repository) SubmitApplicationRepo(id, code, username, occupation, purpose, branch string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE applications SET code = $2, username = $3, occupation = $4, purpose = $5,
		branch = $6, status = 'PENDING_REVIEW', note = NULL, submitted_at = now(), updated_at = now() WHERE id::text = $1`,
		id, code, username, occupation, purpose, branch)
	return err
}

// Hàm SetApplicationReview: lưu trạng thái và ghi chú sau khi nhân viên xử lý
func (rp *Repository) SetApplicationReview(id, status string, note *string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE applications SET status = $2, note = $3, updated_at = now() WHERE id::text = $1`, id, status, note)
	return err
}

// Hàm ListApplications: danh sách hồ sơ cho GDV / KSV (để trống status thì lấy mọi hồ sơ đã gửi)
func (rp *Repository) ListApplications(status string) ([]models.Application, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+appColumns+` FROM applications
		WHERE code IS NOT NULL AND ($1 = '' OR status = $1)
		-- GD-04 (chốt 28/11): hồ sơ đang chờ xử lý thì chờ lâu nhất lên trước, còn lại mới nhất trước
		ORDER BY (status IN ('PENDING_REVIEW', 'WAITING_APPROVAL')) DESC,
			CASE WHEN status IN ('PENDING_REVIEW', 'WAITING_APPROVAL') THEN submitted_at END ASC, submitted_at DESC LIMIT 200`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.Application{}
	for rows.Next() {
		a, err := scanApp(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *a)
	}
	return list, rows.Err()
}

// Hàm CountApplications: đếm hồ sơ theo từng trạng thái (cho trang tổng quan nhân viên)
func (rp *Repository) CountApplications() (map[string]int, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT status, count(*) FROM applications WHERE code IS NOT NULL GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]int{}
	for rows.Next() {
		var s string
		var n int
		if err := rows.Scan(&s, &n); err != nil {
			return nil, err
		}
		m[s] = n
	}
	return m, rows.Err()
}

// Hàm CreateKyc: tạo phiên eKYC mới cho hồ sơ (mã trong QR đã băm)
func (rp *Repository) CreateKyc(appID, handoffHash string, ttl time.Duration) error {
	// mã QR cũ của hồ sơ này hết hiệu lực luôn
	rp.db.Exec(shared.Ctx, `UPDATE kyc_records SET expires_at = now() WHERE application_id::text = $1 AND status IN ('PENDING','SCANNED')`, appID)
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO kyc_records (application_id, handoff_hash, expires_at) VALUES ($1, $2, now() + $3::interval)`,
		appID, handoffHash, shared.Interval(ttl))
	return err
}

// Hàm scanKyc: đọc một dòng kết quả SQL vào struct KycRecord
func scanKyc(row pgx.Row) (*shared.KycRecord, error) {
	var k shared.KycRecord
	var raw []byte
	err := row.Scan(&k.ID, &k.ApplicationID, &k.Status, &raw, &k.ChipOK, &k.LivenessOK, &k.FaceMatch, &k.FailCount, &k.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	if err == nil && raw != nil {
		json.Unmarshal(raw, &k.IDData)
	}
	return &k, err
}

const kycColumns = `id, application_id, status, id_data, chip_ok, liveness_ok, face_match, fail_count, expires_at`

// Hàm FindKycByHandoff: tìm phiên eKYC còn hạn theo mã trong QR
func (rp *Repository) FindKycByHandoff(handoffHash string) (*shared.KycRecord, error) {
	return scanKyc(rp.db.QueryRow(shared.Ctx, `SELECT `+kycColumns+` FROM kyc_records WHERE handoff_hash = $1 AND expires_at > now()`, handoffHash))
}

// Hàm LatestKyc: phiên eKYC mới nhất của hồ sơ (web gọi để hỏi trạng thái)
func (rp *Repository) LatestKyc(appID string) (*shared.KycRecord, error) {
	return scanKyc(rp.db.QueryRow(shared.Ctx, `SELECT `+kycColumns+` FROM kyc_records WHERE application_id::text = $1 ORDER BY created_at DESC LIMIT 1`, appID))
}

// Hàm SetKycScanned: đánh dấu điện thoại đã quét QR
func (rp *Repository) SetKycScanned(id string) error {
	// điện thoại đã mở rồi thì cho thêm 10 phút để làm eKYC
	_, err := rp.db.Exec(shared.Ctx, `UPDATE kyc_records SET status = 'SCANNED', expires_at = greatest(expires_at, now() + interval '10 minutes')
		WHERE id::text = $1 AND status = 'PENDING'`, id)
	return err
}

// Hàm SaveKycIDCard: lưu ảnh 2 mặt và thông tin CCCD
func (rp *Repository) SaveKycIDCard(id string, front, back []byte, data map[string]string) error {
	b, _ := json.Marshal(data)
	_, err := rp.db.Exec(shared.Ctx, `UPDATE kyc_records SET front_image = $2, back_image = $3, id_data = $4, chip_ok = NULL WHERE id::text = $1`, id, front, back, b)
	return err
}

// Hàm SaveKycChip: lưu kết quả đọc chip
func (rp *Repository) SaveKycChip(id string, ok bool) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE kyc_records SET chip_ok = $2 WHERE id::text = $1`, id, ok)
	return err
}

// Hàm SaveKycFace: lưu ảnh khuôn mặt và kết quả so khớp
func (rp *Repository) SaveKycFace(id string, face []byte, match float64, live, done bool) error {
	status := "SCANNED"
	if done {
		status = "DONE"
	}
	_, err := rp.db.Exec(shared.Ctx, `UPDATE kyc_records SET face_image = $2, face_match = $3, liveness_ok = $4, status = $5,
		fail_count = fail_count + CASE WHEN $6 THEN 0 ELSE 1 END, completed_at = CASE WHEN $6 THEN now() END WHERE id::text = $1`,
		id, face, match, live, status, done)
	return err
}

// Hàm KycImages: lấy ảnh của lần eKYC thành công gần nhất (GDV xem khi thẩm định, và làm ảnh khuôn mặt mẫu)
func (rp *Repository) KycImages(appID string) (front, back, face []byte, err error) {
	err = rp.db.QueryRow(shared.Ctx, `SELECT front_image, back_image, face_image FROM kyc_records
		WHERE application_id::text = $1 AND status = 'DONE' ORDER BY completed_at DESC LIMIT 1`, appID).Scan(&front, &back, &face)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil, nil
	}
	return
}

// Hàm CreateVneid: tạo yêu cầu VNeID mới cho hồ sơ
func (rp *Repository) CreateVneid(appID, tokenHash string, ttl time.Duration) error {
	rp.db.Exec(shared.Ctx, `UPDATE vneid_requests SET status = 'EXPIRED' WHERE application_id::text = $1 AND status = 'PENDING'`, appID)
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO vneid_requests (application_id, token_hash, expires_at) VALUES ($1, $2, now() + $3::interval)`,
		appID, tokenHash, shared.Interval(ttl))
	return err
}

const vneidColumns = `id, application_id, CASE WHEN status = 'PENDING' AND expires_at < now() THEN 'EXPIRED' ELSE status END,
	auth_code_hash, signed_data, ref_no, expires_at`

// Hàm scanVneid: đọc một dòng kết quả SQL vào struct VneidRequest
func scanVneid(row pgx.Row) (*shared.VneidRequest, error) {
	var v shared.VneidRequest
	err := row.Scan(&v.ID, &v.ApplicationID, &v.Status, &v.AuthCodeHash, &v.SignedData, &v.RefNo, &v.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &v, err
}

// Hàm FindVneidByToken: tìm yêu cầu VNeID theo mã (đã băm)
func (rp *Repository) FindVneidByToken(tokenHash string) (*shared.VneidRequest, error) {
	return scanVneid(rp.db.QueryRow(shared.Ctx, `SELECT `+vneidColumns+` FROM vneid_requests WHERE token_hash = $1`, tokenHash))
}

// Hàm LatestVneid: yêu cầu VNeID mới nhất của hồ sơ
func (rp *Repository) LatestVneid(appID string) (*shared.VneidRequest, error) {
	return scanVneid(rp.db.QueryRow(shared.Ctx, `SELECT `+vneidColumns+` FROM vneid_requests WHERE application_id::text = $1 ORDER BY created_at DESC LIMIT 1`, appID))
}

// Hàm ApproveVneid: lưu kết quả khách đồng ý trên VNeID (dữ liệu đã ký)
func (rp *Repository) ApproveVneid(id, authCodeHash, refNo string, signed []byte) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE vneid_requests SET status = 'APPROVED', auth_code_hash = $2, ref_no = $3, signed_data = $4
		WHERE id::text = $1 AND status = 'PENDING' AND expires_at > now()`, id, authCodeHash, refNo, signed)
	return err
}

// Hàm SetVneidStatus: đổi trạng thái yêu cầu VNeID (từ chối, hết hạn...)
func (rp *Repository) SetVneidStatus(id, status string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE vneid_requests SET status = $2 WHERE id::text = $1`, id, status)
	return err
}

// ===== Phần thẩm định / duyệt hồ sơ (bảng review_decisions) =====

// Struct ReviewDecision: một lượt thẩm định / duyệt hồ sơ
type ReviewDecision struct {
	StaffUsername string    `json:"staff"`
	StaffName     string    `json:"staff_name"`
	Role          string    `json:"role"`
	Decision      string    `json:"decision"`
	Note          *string   `json:"note"`
	CreatedAt     time.Time `json:"created_at"`
}

// Hàm AddReviewDecision: lưu một lượt thẩm định / duyệt của nhân viên
func (rp *Repository) AddReviewDecision(appID, staffID, role, decision string, note *string) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO review_decisions (application_id, staff_id, role_code, decision, note) VALUES ($1, $2, $3, $4, $5)`,
		appID, staffID, role, decision, note)
	return err
}

// Hàm ListReviewDecisions: các lượt thẩm định / duyệt của hồ sơ
func (rp *Repository) ListReviewDecisions(appID string) ([]ReviewDecision, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT s.username, s.full_name, r.role_code, r.decision, r.note, r.created_at
		FROM review_decisions r JOIN staff s ON s.id = r.staff_id WHERE r.application_id::text = $1 ORDER BY r.created_at`, appID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []ReviewDecision{}
	for rows.Next() {
		var d ReviewDecision
		if err := rows.Scan(&d.StaffUsername, &d.StaffName, &d.Role, &d.Decision, &d.Note, &d.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

// Hàm SetApplicationAccess: đổi app_token (khi khách quay lại bổ sung hồ sơ)
func (rp *Repository) SetApplicationAccess(id, accessHash string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE applications SET access_hash = $2, updated_at = now() WHERE id::text = $1`, id, accessHash)
	return err
}

// Hàm SetApplicationApproved: KSV duyệt, lưu tên đăng nhập chính thức (và mật khẩu tạm khi chạy dev để demo)
func (rp *Repository) SetApplicationApproved(id, username string, devTemp *string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE applications SET status = 'APPROVED', username = $2, dev_temp_password = $3, note = NULL,
		updated_at = now() WHERE id::text = $1`, id, username, devTemp)
	return err
}

// Hàm ListMyReviews: các quyết định của chính nhân viên trên mọi loại hồ sơ (mở tài khoản, vay, thẻ, đóng tài khoản,
// cập nhật thông tin, mở khóa, chuyển tiền quốc tế), lọc theo quyết định, loại hồ sơ, khoảng ngày, chia trang
func (rp *Repository) ListMyReviews(staffID string, f shared.ReviewFilter, limit, offset int) ([]shared.MyReview, int, error) {
	// mỗi nhánh UNION trả về cùng một dạng cột; người lập (GDV) có quyết định REQUEST, người duyệt có APPROVE / DENY
	src := `
		SELECT 'APPLICATION' AS kind, a.id::text AS id, a.code, a.full_name, a.method, r.decision, r.note, r.created_at AS at, a.status,
			nx.full_name AS next_by, nx.decision AS next_decision, nx.note AS next_note
		FROM review_decisions r JOIN applications a ON a.id = r.application_id
		LEFT JOIN LATERAL (SELECT s.full_name, d.decision, d.note FROM review_decisions d JOIN staff s ON s.id = d.staff_id
			WHERE d.application_id = r.application_id AND d.created_at > r.created_at ORDER BY d.created_at LIMIT 1) nx ON TRUE
		WHERE r.staff_id::text = $1
		UNION ALL
		SELECT c.kind, c.id::text, c.code, p.full_name, NULL, 'REQUEST', NULL, c.created_at, c.status,
			ds.full_name, CASE c.status WHEN 'APPROVED' THEN 'APPROVE' WHEN 'REJECTED' THEN 'DENY' END, c.decision_note
		FROM counter_requests c JOIN profiles p ON p.user_id = c.user_id LEFT JOIN staff ds ON ds.id = c.decided_by
		WHERE c.requested_by::text = $1 AND c.decided_by IS DISTINCT FROM c.requested_by
		UNION ALL
		SELECT c.kind, c.id::text, c.code, p.full_name, NULL, CASE c.status WHEN 'APPROVED' THEN 'APPROVE' ELSE 'DENY' END, c.decision_note, c.decided_at, c.status,
			NULL, NULL, NULL
		FROM counter_requests c JOIN profiles p ON p.user_id = c.user_id
		WHERE c.decided_by::text = $1 AND c.decided_at IS NOT NULL AND c.requested_by::text <> $1
		UNION ALL
		SELECT 'CHANGE', c.id::text, c.code, p.full_name, NULL, 'REQUEST', c.reason, c.created_at, c.status,
			ds.full_name, CASE c.status WHEN 'APPROVED' THEN 'APPROVE' WHEN 'REJECTED' THEN 'DENY' END, c.decision_note
		FROM change_requests c JOIN profiles p ON p.user_id = c.user_id LEFT JOIN staff ds ON ds.id = c.decided_by
		WHERE c.requested_by::text = $1
		UNION ALL
		SELECT 'CHANGE', c.id::text, c.code, p.full_name, NULL, CASE c.status WHEN 'APPROVED' THEN 'APPROVE' ELSE 'DENY' END, c.decision_note, c.decided_at, c.status,
			NULL, NULL, NULL
		FROM change_requests c JOIN profiles p ON p.user_id = c.user_id
		WHERE c.decided_by::text = $1 AND c.decided_at IS NOT NULL
		UNION ALL
		SELECT 'UNLOCK', u.id::text, NULL, p.full_name, NULL, 'REQUEST', u.reason, u.created_at, u.status,
			ds.full_name, CASE u.status WHEN 'APPROVED' THEN 'APPROVE' WHEN 'REJECTED' THEN 'DENY' END, u.decision_note
		FROM unlock_requests u JOIN profiles p ON p.user_id = u.user_id LEFT JOIN staff ds ON ds.id = u.decided_by
		WHERE u.requested_by::text = $1
		UNION ALL
		SELECT 'UNLOCK', u.id::text, NULL, p.full_name, NULL, CASE u.status WHEN 'APPROVED' THEN 'APPROVE' ELSE 'DENY' END, u.decision_note, u.decided_at, u.status,
			NULL, NULL, NULL
		FROM unlock_requests u JOIN profiles p ON p.user_id = u.user_id
		WHERE u.decided_by::text = $1 AND u.decided_at IS NOT NULL`
	where := ` WHERE ($2 = '' OR x.decision = $2) AND ($3 = '' OR x.kind = $3)
		AND ($4::timestamptz IS NULL OR x.at >= $4) AND ($5::timestamptz IS NULL OR x.at < $5)`
	var total int
	if err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM (`+src+`) x`+where, staffID, f.Decision, f.Kind, f.From, f.To).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := rp.db.Query(shared.Ctx, `SELECT x.kind, x.id, x.code, x.full_name, x.method, x.decision, x.note, x.at, x.status, x.next_by, x.next_decision, x.next_note
		FROM (`+src+`) x`+where+` ORDER BY x.at DESC LIMIT $6 OFFSET $7`, staffID, f.Decision, f.Kind, f.From, f.To, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []shared.MyReview{}
	for rows.Next() {
		var x shared.MyReview
		if err := rows.Scan(&x.Kind, &x.ApplicationID, &x.Code, &x.FullName, &x.Method, &x.Decision, &x.Note, &x.DecidedAt, &x.Status,
			&x.NextBy, &x.NextDecision, &x.NextNote); err != nil {
			return nil, 0, err
		}
		list = append(list, x)
	}
	return list, total, rows.Err()
}

// Hàm Report: lập báo cáo hồ sơ từ ngày from tới ngày to
func (rp *Repository) Report(from, to time.Time) (*shared.ReportSummary, error) {
	rows, err := rp.db.Query(shared.Ctx, `WITH d AS (SELECT generate_series($1::date, $2::date, interval '1 day')::date AS day)
		SELECT to_char(d.day, 'YYYY-MM-DD'),
			(SELECT count(*) FROM applications a WHERE a.submitted_at::date = d.day),
			(SELECT count(*) FROM review_decisions r WHERE r.decision = 'APPROVE' AND r.created_at::date = d.day),
			(SELECT count(*) FROM review_decisions r WHERE r.decision IN ('REJECT', 'DENY') AND r.created_at::date = d.day),
			(SELECT count(*) FROM review_decisions r WHERE r.decision = 'NEEDS_INFO' AND r.created_at::date = d.day),
			(SELECT count(*) FROM applications a WHERE a.submitted_at::date = d.day AND a.method = 'EKYC'),
			(SELECT count(*) FROM applications a WHERE a.submitted_at::date = d.day AND a.method = 'VNEID'),
			(SELECT count(*) FROM loans l WHERE l.disbursed_at::date = d.day),
			(SELECT count(*) FROM cards c WHERE c.created_at::date = d.day),
			(SELECT count(*) FROM savings_deposits v WHERE v.opened_at::date = d.day),
			(SELECT count(*) FROM tickets t WHERE t.created_at::date = d.day),
			(SELECT count(*) FROM tickets t WHERE t.due_at::date = d.day AND (t.closed_at IS NULL OR t.closed_at > t.due_at)),
			(SELECT count(*) FROM transfer_holds h WHERE h.created_at::date = d.day)
		FROM d ORDER BY d.day`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	s := shared.ReportSummary{Days: []shared.ReportDay{}}
	for rows.Next() {
		var x shared.ReportDay
		if err := rows.Scan(&x.Day, &x.Submitted, &x.Approved, &x.Rejected, &x.NeedsInfo, &x.Ekyc, &x.Vneid, &x.Loans, &x.Cards, &x.Savings, &x.Tickets, &x.Late, &x.Holds); err != nil {
			return nil, err
		}
		s.Days = append(s.Days, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	err = rp.db.QueryRow(shared.Ctx, `SELECT
		round(avg(EXTRACT(EPOCH FROM r.created_at - a.submitted_at) / 3600)::numeric, 1)::float8
		FROM review_decisions r JOIN applications a ON a.id = r.application_id
		WHERE r.decision = 'APPROVE' AND r.created_at::date BETWEEN $1::date AND $2::date`, from, to).Scan(&s.AvgHours)
	if err != nil {
		return nil, err
	}
	var ok, no int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FILTER (WHERE decision = 'APPROVE'), count(*) FILTER (WHERE decision IN ('REJECT', 'DENY'))
		FROM review_decisions WHERE created_at::date BETWEEN $1::date AND $2::date`, from, to).Scan(&ok, &no)
	if ok+no > 0 {
		r := float64(ok*1000/(ok+no)) / 10
		s.ApproveRate = &r
	}
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FILTER (WHERE status = 'APPROVED'), count(*) FILTER (WHERE status = 'REJECTED')
		FROM unlock_requests WHERE decided_at::date BETWEEN $1::date AND $2::date`, from, to).Scan(&s.UnlockApproved, &s.UnlockRejected)
	return &s, nil
}
