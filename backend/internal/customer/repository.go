package customer

import (
	"errors"
	"time"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ khách hàng: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ khách hàng
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// ===== Phần ảnh đại diện của khách (bảng user_avatars) =====

// Hàm SaveAvatar: lưu (hoặc thay) ảnh đại diện của khách
func (rp *Repository) SaveAvatar(userID string, image []byte, mime string) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO user_avatars (user_id, image, mime) VALUES ($1::uuid, $2, $3)
		ON CONFLICT (user_id) DO UPDATE SET image = EXCLUDED.image, mime = EXCLUDED.mime, updated_at = now()`, userID, image, mime)
	return err
}

// Hàm GetAvatar: lấy ảnh đại diện và loại ảnh (jpeg, png...) của khách
func (rp *Repository) GetAvatar(userID string) (image []byte, mime string, err error) {
	err = rp.db.QueryRow(shared.Ctx, `SELECT image, mime FROM user_avatars WHERE user_id::text = $1`, userID).Scan(&image, &mime)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", nil
	}
	return
}

// Hàm DeleteAvatar: xóa ảnh đại diện của khách
func (rp *Repository) DeleteAvatar(userID string) error {
	_, err := rp.db.Exec(shared.Ctx, `DELETE FROM user_avatars WHERE user_id::text = $1`, userID)
	return err
}

// ===== Phần khách hàng (bảng users + profiles) =====

const customerColumns = `u.id, u.cif, u.username, u.password_hash, u.temp_password_expires_at, u.status, u.failed_login_count,
	u.locked_until, u.token_version, u.last_login_at, p.full_name, p.id_number, p.dob, p.gender, p.phone, p.email,
	p.address, p.current_address, p.occupation, p.branch, EXISTS (SELECT 1 FROM pins WHERE user_id = u.id)`

// Hàm scanCustomer: đọc một dòng kết quả SQL vào struct Customer
func scanCustomer(row pgx.Row) (*models.Customer, error) {
	var c models.Customer
	err := row.Scan(&c.ID, &c.CIF, &c.Username, &c.PasswordHash, &c.TempPasswordExpiresAt, &c.Status, &c.FailedLoginCount,
		&c.LockedUntil, &c.TokenVersion, &c.LastLoginAt, &c.FullName, &c.IDNumber, &c.DOB, &c.Gender, &c.Phone, &c.Email,
		&c.Address, &c.CurrentAddress, &c.Occupation, &c.Branch, &c.HasPIN)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &c, err
}

// Hàm FindCustomerByUsername: tìm khách theo tên đăng nhập
func (rp *Repository) FindCustomerByUsername(username string) (*models.Customer, error) {
	return scanCustomer(rp.db.QueryRow(shared.Ctx, `SELECT `+customerColumns+` FROM users u JOIN profiles p ON p.user_id = u.id
		WHERE lower(u.username) = lower($1)`, username))
}

// Hàm FindCustomerByID: tìm khách theo id
func (rp *Repository) FindCustomerByID(id string) (*models.Customer, error) {
	return scanCustomer(rp.db.QueryRow(shared.Ctx, `SELECT `+customerColumns+` FROM users u JOIN profiles p ON p.user_id = u.id
		WHERE u.id::text = $1`, id))
}

// Hàm CreateCustomer: tạo users + profiles + tài khoản thanh toán + ảnh khuôn mặt mẫu, tất cả trong một transaction
func (rp *Repository) CreateCustomer(n shared.NewCustomer) (userID string, err error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(shared.Ctx)

	var appID any
	if n.ApplicationID != "" {
		appID = n.ApplicationID
	}
	tempExp := "NULL"
	if n.TempPassword {
		tempExp = "now() + interval '24 hours'" // chốt 30/11: mật khẩu tạm của khách chỉ dùng được 24 giờ
	}
	if err = tx.QueryRow(shared.Ctx, `INSERT INTO users (cif, username, password_hash, temp_password_expires_at, status, application_id, password_changed_at)
		VALUES ($1, $2, $3, `+tempExp+`, $4, $5, now()) RETURNING id`, n.CIF, n.Username, n.PasswordHash, n.Status, appID).Scan(&userID); err != nil {
		return "", err
	}
	if _, err = tx.Exec(shared.Ctx, `INSERT INTO profiles (user_id, full_name, id_number, dob, gender, nationality, hometown, address,
		id_issue_date, id_expiry, phone, email, occupation, branch)
		VALUES ($1, $2, $3, $4::date, $5, $6, $7, $8, NULLIF($9, '')::date, NULLIF($10, '')::date, $11, $12, $13, $14)`,
		userID, n.FullName, n.IDNumber, n.DOB, n.Gender, n.Nationality, n.Hometown, n.Address, n.IssueDate, n.Expiry,
		n.Phone, n.Email, n.Occupation, n.Branch); err != nil {
		return "", err
	}
	if _, err = tx.Exec(shared.Ctx, `INSERT INTO user_password_history (user_id, password_hash) VALUES ($1, $2)`, userID, n.PasswordHash); err != nil {
		return "", err
	}
	if _, err = tx.Exec(shared.Ctx, `INSERT INTO accounts (account_no, user_id) VALUES ($1, $2)`, n.AccountNo, userID); err != nil {
		return "", err
	}
	if n.FaceImage != nil {
		if _, err = tx.Exec(shared.Ctx, `INSERT INTO face_templates (user_id, image, source) VALUES ($1, $2, $3)`, userID, n.FaceImage, n.FaceSource); err != nil {
			return "", err
		}
	}
	if n.ApplicationID != "" {
		if _, err = tx.Exec(shared.Ctx, `UPDATE applications SET user_id = $2, updated_at = now() WHERE id::text = $1`, n.ApplicationID, userID); err != nil {
			return "", err
		}
	}
	return userID, tx.Commit(shared.Ctx)
}

// Hàm GetRecentCustomerPasswords: lấy n mật khẩu gần nhất (để không cho đặt lại mật khẩu cũ)
func (rp *Repository) GetRecentCustomerPasswords(id string, n int) ([]string, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT password_hash FROM user_password_history WHERE user_id::text = $1 ORDER BY created_at DESC LIMIT $2`, id, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []string{}
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return nil, err
		}
		list = append(list, h)
	}
	return list, rows.Err()
}

// Hàm SavePIN: lưu PIN 6 số, dùng được 12 tháng (quá 12 tháng thì bắt đổi, U-10)
func (rp *Repository) SavePIN(userID, pinHash string) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO pins (user_id, pin_hash, expires_at, six_digits) VALUES ($1, $2, now() + interval '12 months', TRUE)
		ON CONFLICT (user_id) DO UPDATE SET pin_hash = EXCLUDED.pin_hash, failed_count = 0, locked_until = NULL,
		expires_at = EXCLUDED.expires_at, six_digits = TRUE, updated_at = now()`, userID, pinHash)
	return err
}

// Hàm HasActiveApp: kiểm tra khách đã gắn điện thoại nào chưa
func (rp *Repository) HasActiveApp(userID string) (bool, error) {
	var n int
	err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM devices WHERE user_id::text = $1 AND kind = 'APP' AND active`, userID).Scan(&n)
	return n > 0, err
}

// Hàm BindAppDevice: gắn điện thoại mới. Mỗi khách chỉ được 1 máy, máy cũ bị vô hiệu và đăng xuất (U-05).
// Trả về id thiết bị mới và số máy cũ đã bị gỡ.
func (rp *Repository) BindAppDevice(userID, key, name string) (string, int, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback(shared.Ctx)
	res, err := tx.Exec(shared.Ctx, `UPDATE devices SET active = FALSE WHERE user_id::text = $1 AND kind = 'APP' AND active AND device_key <> $2`, userID, key)
	if err != nil {
		return "", 0, err
	}
	removed := int(res.RowsAffected())
	if _, err = tx.Exec(shared.Ctx, `DELETE FROM user_sessions WHERE user_id::text = $1 AND channel = 'APP'`, userID); err != nil {
		return "", 0, err
	}
	var id string
	if err = tx.QueryRow(shared.Ctx, `INSERT INTO devices (user_id, device_key, kind, name, active) VALUES ($1, $2, 'APP', $3, TRUE)
		ON CONFLICT (user_id, device_key) DO UPDATE SET active = TRUE, name = EXCLUDED.name, last_seen_at = now() RETURNING id`,
		userID, key, name).Scan(&id); err != nil {
		return "", 0, err
	}
	return id, removed, tx.Commit(shared.Ctx)
}

// Hàm CustomerIDExpiry: ngày hết hạn CCCD của khách (U-13), chưa có thì trả nil
func (rp *Repository) CustomerIDExpiry(userID string) *time.Time {
	var t *time.Time
	rp.db.QueryRow(shared.Ctx, `SELECT id_expiry FROM profiles WHERE user_id::text = $1`, userID).Scan(&t)
	return t
}

// Hàm GetDashboardStats: tính các con số tổng. Thời điểm hồ sơ vào trạng thái hiện tại lấy theo updated_at.
func (rp *Repository) GetDashboardStats() (*shared.DashboardStats, error) {
	var s shared.DashboardStats
	err := rp.db.QueryRow(shared.Ctx, `SELECT
		(SELECT count(*) FROM users),
		(SELECT count(*) FROM users WHERE created_at > now() - interval '7 days'),
		COALESCE((SELECT round(100.0 * count(*) FILTER (WHERE method = 'VNEID') / NULLIF(count(*), 0), 1)
			FROM applications WHERE status = 'APPROVED'), 0)::float8,
		count(*) FILTER (WHERE status = 'PENDING_REVIEW'),
		count(*) FILTER (WHERE status = 'WAITING_APPROVAL'),
		count(*) FILTER (WHERE status = 'APPROVED' AND updated_at > now() - interval '7 days'),
		count(*) FILTER (WHERE status = 'REJECTED' AND updated_at > now() - interval '7 days'),
		count(*) FILTER (WHERE status = 'PENDING_REVIEW' AND updated_at < now() - interval '24 hours'),
		count(*) FILTER (WHERE status = 'WAITING_APPROVAL' AND updated_at < now() - interval '24 hours'),
		COALESCE(EXTRACT(EPOCH FROM now() - min(updated_at) FILTER (WHERE status IN ('PENDING_REVIEW','WAITING_APPROVAL'))), 0)::bigint
		FROM applications`).Scan(&s.CustomersTotal, &s.CustomersWeek, &s.VneidPercent, &s.PendingReview, &s.WaitingApproval,
		&s.ApprovedWeek, &s.RejectedWeek, &s.SlowReview, &s.SlowApproval, &s.OldestWaitSecond)
	return &s, err
}

// ===== Phần đổi thông tin cá nhân =====

// Hàm UpdateCustomerProfile: lưu nơi ở hiện tại và nghề nghiệp mới của khách
func (rp *Repository) UpdateCustomerProfile(userID, currentAddress, occupation string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE profiles SET current_address = NULLIF($2, ''), occupation = NULLIF($3, '') WHERE user_id = $1`,
		userID, currentAddress, occupation)
	return err
}

// Hàm UpdateCustomerEmail: lưu email mới của khách
func (rp *Repository) UpdateCustomerEmail(userID, email string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE profiles SET email = $2 WHERE user_id = $1`, userID, email)
	return err
}

// Hàm ChangeUsernameOnce: đổi tên đăng nhập, chỉ được đổi nếu chưa đổi lần nào
func (rp *Repository) ChangeUsernameOnce(userID, username string) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE users SET username = $2, username_changed_at = now()
		WHERE id = $1 AND username_changed_at IS NULL`, userID, username)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Hàm UsernameChangedAt: lần đổi tên đăng nhập gần nhất (chưa đổi thì nil)
func (rp *Repository) UsernameChangedAt(userID string) (*time.Time, error) {
	var t *time.Time
	err := rp.db.QueryRow(shared.Ctx, `SELECT username_changed_at FROM users WHERE id = $1`, userID).Scan(&t)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return t, err
}

// Hàm IdentityInUse: kiểm tra số CCCD đã thuộc về khách khác hoặc một hồ sơ khác đang xử lý / đã duyệt chưa
func (rp *Repository) IdentityInUse(idNumber, exceptApp string) (bool, error) {
	var n int
	err := rp.db.QueryRow(shared.Ctx, `SELECT
		(SELECT count(*) FROM profiles WHERE id_number = $1) +
		(SELECT count(*) FROM applications WHERE id_number = $1 AND id::text <> $2
			AND status IN ('PENDING_REVIEW','WAITING_APPROVAL','APPROVED'))`, idNumber, exceptApp).Scan(&n)
	return n > 0, err
}

// Hàm PhoneInUse: kiểm tra số điện thoại đã là của một khách DAIVI chưa
func (rp *Repository) PhoneInUse(phone string) (bool, error) {
	var n int
	err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM profiles WHERE phone = $1`, phone).Scan(&n)
	return n > 0, err
}

// Hàm UsernameTaken: kiểm tra tên đăng nhập đã có người dùng chưa
func (rp *Repository) UsernameTaken(username string) (bool, error) {
	var n int
	err := rp.db.QueryRow(shared.Ctx, `SELECT
		(SELECT count(*) FROM users WHERE lower(username) = lower($1)) +
		(SELECT count(*) FROM applications WHERE lower(username) = lower($1) AND status IN ('PENDING_REVIEW','WAITING_APPROVAL'))
		+ (SELECT count(*) FROM staff WHERE lower(username) = lower($1))`, username).Scan(&n)
	return n > 0, err
}

// Hàm UsernameTakenByUser: kiểm tra tên đăng nhập đã thuộc về khách hoặc nhân viên nào chưa
func (rp *Repository) UsernameTakenByUser(username string) (bool, error) {
	var n int
	err := rp.db.QueryRow(shared.Ctx, `SELECT (SELECT count(*) FROM users WHERE lower(username) = lower($1)) +
		(SELECT count(*) FROM staff WHERE lower(username) = lower($1))`, username).Scan(&n)
	return n > 0, err
}

const customerRowCols = `u.id, u.cif, p.full_name, p.gender, p.id_number, p.phone,
	(SELECT account_no FROM accounts a WHERE a.user_id = u.id ORDER BY opened_at LIMIT 1),
	CASE WHEN u.status = 'ACTIVE' AND u.locked_until > now() THEN 'TEMP_LOCKED' ELSE u.status END,
	CASE WHEN u.status = 'ACTIVE' AND u.locked_until > now() THEN 'FAILED_LOGIN' ELSE u.lock_reason END,
	u.created_at, u.last_login_at,
	EXISTS (SELECT 1 FROM unlock_requests r WHERE r.user_id = u.id AND r.status = 'PENDING')`

// Hàm scanCustomerRow: đọc một dòng kết quả SQL vào struct CustomerRow
func scanCustomerRow(row pgx.Row) (*shared.CustomerRow, error) {
	var c shared.CustomerRow
	err := row.Scan(&c.ID, &c.CIF, &c.FullName, &c.Gender, &c.IDNumber, &c.Phone, &c.AccountNo, &c.Status, &c.LockReason,
		&c.CreatedAt, &c.LastLogin, &c.Pending)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &c, err
}

// Hàm SearchCustomersReal: tìm khách theo họ tên (gõ không dấu cũng được), SĐT, CCCD, số tài khoản hoặc mã CIF
func (rp *Repository) SearchCustomersReal(q string, limit int) ([]shared.CustomerRow, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+customerRowCols+`
		FROM users u JOIN profiles p ON p.user_id = u.id
		WHERE $1 <> '' AND (
			unaccent_vi(p.full_name) ILIKE '%' || unaccent_vi($1) || '%'
			OR p.phone = $1 OR p.id_number = $1 OR u.cif = upper($1) OR u.username = lower($1)
			OR EXISTS (SELECT 1 FROM accounts a WHERE a.user_id = u.id AND a.account_no = $1))
		ORDER BY p.full_name LIMIT $2`, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.CustomerRow{}
	for rows.Next() {
		c, err := scanCustomerRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *c)
	}
	return list, rows.Err()
}

// Hàm LockedCustomers: danh sách khách đang bị khóa (để GDV thấy ngay ai cần mở khóa)
func (rp *Repository) LockedCustomers(limit int) ([]shared.CustomerRow, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+customerRowCols+`
		FROM users u JOIN profiles p ON p.user_id = u.id
		WHERE u.status = 'LOCKED' OR u.locked_until > now()
		ORDER BY COALESCE(u.locked_at, u.locked_until) DESC NULLS LAST LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.CustomerRow{}
	for rows.Next() {
		c, err := scanCustomerRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *c)
	}
	return list, rows.Err()
}

// Hàm GetCustomerRow: lấy một khách theo id
func (rp *Repository) GetCustomerRow(id string) (*shared.CustomerRow, error) {
	return scanCustomerRow(rp.db.QueryRow(shared.Ctx, `SELECT `+customerRowCols+`
		FROM users u JOIN profiles p ON p.user_id = u.id WHERE u.id::text = $1`, id))
}

// Hàm GetCustomerExtra: lấy thông tin thêm của khách
func (rp *Repository) GetCustomerExtra(id string) (*shared.CustomerExtra, error) {
	var x shared.CustomerExtra
	err := rp.db.QueryRow(shared.Ctx, `SELECT p.dob, p.email, p.address, p.branch, a.method, a.code,
		(SELECT count(*) FROM devices d WHERE d.user_id = u.id AND ((d.kind = 'APP' AND d.active) OR d.trusted_until > now())),
		(SELECT count(*) FROM cards c WHERE c.user_id = u.id), u.locked_at, u.failed_login_count, u.locked_until
		FROM users u JOIN profiles p ON p.user_id = u.id LEFT JOIN applications a ON a.id = u.application_id
		WHERE u.id::text = $1`, id).Scan(&x.DOB, &x.Email, &x.Address, &x.Branch, &x.Method, &x.AppCode, &x.Devices, &x.Cards,
		&x.LockedAt, &x.FailCount, &x.LockedTill)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &x, err
}

// Hàm ProfileSnapshot: lấy giá trị hiện tại của các trường trên (ngày dạng YYYY-MM-DD, trống là "")
func (rp *Repository) ProfileSnapshot(userID string) (map[string]string, error) {
	var v [9]*string
	err := rp.db.QueryRow(shared.Ctx, `SELECT full_name, id_number, to_char(id_issue_date, 'YYYY-MM-DD'), to_char(id_expiry, 'YYYY-MM-DD'),
		address, current_address, phone, email, occupation FROM profiles WHERE user_id::text = $1`, userID).
		Scan(&v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6], &v[7], &v[8])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	m := map[string]string{}
	for i, f := range shared.ProfileFields {
		if v[i] != nil {
			m[f] = *v[i]
		} else {
			m[f] = ""
		}
	}
	return m, err
}

// Hàm ProfileValueTaken: kiểm tra CCCD / SĐT đã thuộc về khách khác chưa
func (rp *Repository) ProfileValueTaken(field, value, exceptUser string) bool {
	if field != "id_number" && field != "phone" {
		return false
	}
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM profiles WHERE `+field+` = $1 AND user_id::text <> $2`, value, exceptUser).Scan(&n)
	return n > 0
}

// ============================================================
// Phần GD-12: ĐĂNG KÝ KHUÔN MẶT TẠI QUẦY
// ============================================================

// Hàm SaveCounterFace: lưu (hoặc thay) ảnh khuôn mặt mẫu chụp tại quầy
func (rp *Repository) SaveCounterFace(userID string, img []byte, mime, staffID string) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO face_templates (user_id, image, mime, source, registered_by, updated_at)
		VALUES ($1::uuid, $2, $3, 'COUNTER', $4::uuid, now())
		ON CONFLICT (user_id) DO UPDATE SET image = EXCLUDED.image, mime = EXCLUDED.mime, source = 'COUNTER',
		registered_by = EXCLUDED.registered_by, updated_at = now()`, userID, img, mime, staffID)
	return err
}

// Struct FaceInfo: ảnh khuôn mặt mẫu của khách lấy từ đâu, lúc nào
type FaceInfo struct {
	Source    *string    `json:"source"` // EKYC, VNEID hoặc COUNTER; nil là chưa có
	UpdatedAt *time.Time `json:"updated_at"`
	By        *string    `json:"registered_by"`
}

// Hàm GetFaceInfo: lấy thông tin ảnh khuôn mặt mẫu của khách
func (rp *Repository) GetFaceInfo(userID string) FaceInfo {
	var f FaceInfo
	rp.db.QueryRow(shared.Ctx, `SELECT f.source, f.updated_at, s.full_name FROM face_templates f LEFT JOIN staff s ON s.id = f.registered_by
		WHERE f.user_id::text = $1 AND f.image IS NOT NULL`, userID).Scan(&f.Source, &f.UpdatedAt, &f.By)
	return f
}

// Hàm DeviceCreatedAt: thời điểm thiết bị được gắn
func (rp *Repository) DeviceCreatedAt(deviceID string) (time.Time, error) {
	var t time.Time
	err := rp.db.QueryRow(shared.Ctx, `SELECT created_at FROM devices WHERE id::text = $1`, deviceID).Scan(&t)
	return t, err
}

// Struct CustomerSecurity: thông tin bảo mật hiện trên trang Cài đặt của khách
type CustomerSecurity struct {
	PasswordChangedAt *time.Time `json:"password_changed_at"`
	PinUpdatedAt      *time.Time `json:"pin_updated_at"`
	PinExpiresAt      *time.Time `json:"pin_expires_at"`
	FaceSource        *string    `json:"face_source"` // EKYC, VNEID hoặc COUNTER; NULL là chưa đăng ký khuôn mặt
	FaceUpdatedAt     *time.Time `json:"face_updated_at"`
}

// Hàm GetCustomerSecurity: lấy thông tin bảo mật của khách
func (rp *Repository) GetCustomerSecurity(userID string) (*CustomerSecurity, error) {
	var s CustomerSecurity
	err := rp.db.QueryRow(shared.Ctx, `SELECT u.password_changed_at, p.updated_at, p.expires_at, f.source, f.updated_at
		FROM users u LEFT JOIN pins p ON p.user_id = u.id LEFT JOIN face_templates f ON f.user_id = u.id
		WHERE u.id = $1`, userID).Scan(&s.PasswordChangedAt, &s.PinUpdatedAt, &s.PinExpiresAt, &s.FaceSource, &s.FaceUpdatedAt)
	return &s, err
}

// Hàm GetPINHash: lấy PIN đã băm của khách
func (rp *Repository) GetPINHash(userID string) (string, error) {
	var h string
	err := rp.db.QueryRow(shared.Ctx, `SELECT pin_hash FROM pins WHERE user_id = $1`, userID).Scan(&h)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", shared.ErrNotFound
	}
	return h, err
}

// Hàm GetPINState: hạn của PIN và PIN đã là loại 6 số chưa (PIN 4 số đặt trước 30/11 thì six_digits = false)
func (rp *Repository) GetPINState(userID string) (expires time.Time, sixDigits bool, err error) {
	err = rp.db.QueryRow(shared.Ctx, `SELECT expires_at, six_digits FROM pins WHERE user_id = $1`, userID).Scan(&expires, &sixDigits)
	if errors.Is(err, pgx.ErrNoRows) {
		err = shared.ErrNotFound
	}
	return
}

// Hàm UpdateCustomerPassword: đổi mật khẩu, lưu lịch sử, xóa các phiên khác (giữ lại phiên đang dùng)
func (rp *Repository) UpdateCustomerPassword(userID, hash, keepSessionID string) error {
	if _, err := rp.db.Exec(shared.Ctx, `UPDATE users SET password_hash = $2, password_changed_at = now() WHERE id = $1`, userID, hash); err != nil {
		return err
	}
	rp.db.Exec(shared.Ctx, `INSERT INTO user_password_history (user_id, password_hash) VALUES ($1, $2)`, userID, hash)
	rp.db.Exec(shared.Ctx, `UPDATE biometric_keys SET active = FALSE, disabled_at = now(), disabled_reason = 'PASSWORD_CHANGED' WHERE user_id = $1 AND active`, userID)
	_, err := rp.db.Exec(shared.Ctx, `DELETE FROM user_sessions WHERE user_id = $1 AND id::text <> $2`, userID, keepSessionID)
	return err
}

// Hàm RevokeCustomerDevice: trình duyệt thì bỏ tin cậy, điện thoại thì gỡ gắn; xóa hết phiên trên thiết bị đó
func (rp *Repository) RevokeCustomerDevice(userID, deviceID string) (string, string, error) {
	var kind, name string
	err := rp.db.QueryRow(shared.Ctx, `UPDATE devices SET active = FALSE, trusted_until = NULL
		WHERE id::text = $2 AND user_id = $1 RETURNING kind, name`, userID, deviceID).Scan(&kind, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", shared.ErrNotFound
	}
	if err != nil {
		return "", "", err
	}
	rp.db.Exec(shared.Ctx, `UPDATE biometric_keys SET active = FALSE, disabled_at = now(), disabled_reason = 'DEVICE_REVOKED' WHERE device_id::text = $1 AND active`, deviceID)
	_, err = rp.db.Exec(shared.Ctx, `DELETE FROM user_sessions WHERE device_id::text = $1`, deviceID)
	return kind, name, err
}

// Hàm PINLockedUntil: PIN của khách bị khóa tới lúc nào (nil là không bị khóa)
func (rp *Repository) PINLockedUntil(userID string) (*time.Time, error) {
	var t *time.Time
	err := rp.db.QueryRow(shared.Ctx, `SELECT locked_until FROM pins WHERE user_id = $1`, userID).Scan(&t)
	return t, err
}

// Hàm IncreasePINFail: cộng số lần sai PIN, đủ max lần thì khóa PIN trong lockFor. Trả về số lần sai.
func (rp *Repository) IncreasePINFail(userID string, max int, lockFor time.Duration) int {
	var n int
	rp.db.QueryRow(shared.Ctx, `UPDATE pins SET failed_count = failed_count + 1,
		locked_until = CASE WHEN failed_count + 1 >= $2 THEN now() + $3::interval ELSE locked_until END
		WHERE user_id = $1 RETURNING failed_count`, userID, max, lockFor.String()).Scan(&n)
	return n
}

// Hàm ResetPINFail: nhập đúng PIN thì đưa số lần sai về 0
func (rp *Repository) ResetPINFail(userID string) {
	rp.db.Exec(shared.Ctx, `UPDATE pins SET failed_count = 0, locked_until = NULL WHERE user_id = $1`, userID)
}

// ===== Phần U-08 quên mật khẩu =====

// Hàm FindCustomerForReset: tìm khách theo tên đăng nhập hoặc SĐT, số CCCD phải khớp
func (rp *Repository) FindCustomerForReset(login, idNumber string) (string, error) {
	var id string
	err := rp.db.QueryRow(shared.Ctx, `SELECT u.id::text FROM users u JOIN profiles p ON p.user_id = u.id
		WHERE (lower(u.username) = lower($1) OR p.phone = $1) AND p.id_number = $2 LIMIT 1`, login, idNumber).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", shared.ErrNotFound
	}
	return id, err
}
