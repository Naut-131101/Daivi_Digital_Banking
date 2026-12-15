-- ============================================================
-- File tạo bảng cho đồ án DAIVI. Phần đầu là các bảng cho đăng nhập và phân quyền nhân viên.
-- ============================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;-- bật extension này để dùng được hàm gen_random_uuid()

-- Bảng roles: các vai trò ADMIN, TELLER (Giao dịch viên), SUPERVISOR (Kiểm soát viên)
CREATE TABLE IF NOT EXISTS roles (
    code          VARCHAR(20) PRIMARY KEY,
    name          VARCHAR(100) NOT NULL,
    editable      BOOLEAN NOT NULL DEFAULT TRUE,   -- FALSE: không ai được sửa quyền của vai trò này
    otp_on_login  BOOLEAN NOT NULL DEFAULT FALSE   -- TRUE: đăng nhập phải nhập thêm OTP
);

-- Bảng permissions: danh sách các quyền
CREATE TABLE IF NOT EXISTS permissions (
    code  VARCHAR(60) PRIMARY KEY,
    name  VARCHAR(200) NOT NULL
);

-- Bảng role_permissions: vai trò nào có quyền nào. Cặp nào có dòng ở đây thì mới được bật / tắt.
CREATE TABLE IF NOT EXISTS role_permissions (
    role_code       VARCHAR(20) NOT NULL REFERENCES roles(code),
    permission_code VARCHAR(60) NOT NULL REFERENCES permissions(code),
    enabled         BOOLEAN NOT NULL,
    locked          BOOLEAN NOT NULL DEFAULT FALSE,  -- TRUE: không được bật/tắt
    PRIMARY KEY (role_code, permission_code)
);

-- Bảng staff: thông tin nhân viên
CREATE TABLE IF NOT EXISTS staff (
    id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username                 VARCHAR(30) NOT NULL UNIQUE,
    full_name                VARCHAR(150) NOT NULL,
    email                    VARCHAR(150) NOT NULL UNIQUE,
    phone                    VARCHAR(15) NOT NULL UNIQUE,
    role_code                VARCHAR(20) NOT NULL REFERENCES roles(code),
    status                   VARCHAR(20) NOT NULL DEFAULT 'PENDING_ACTIVATE', -- PENDING_ACTIVATE | ACTIVE | LOCKED
    password_hash            TEXT NOT NULL,
    temp_password_expires_at TIMESTAMPTZ,          -- khác NULL: đang dùng mật khẩu tạm
    pin_hash                 TEXT,                 -- PIN 6 số
    failed_login_count       INT NOT NULL DEFAULT 0,
    locked_until             TIMESTAMPTZ,          -- khóa tạm do sai mật khẩu nhiều lần
    lock_reason              TEXT,                 -- lý do Admin khóa
    token_version            INT NOT NULL DEFAULT 1, -- tăng lên thì mọi token cũ mất hiệu lực
    last_login_at            TIMESTAMPTZ,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng password_history: lưu mật khẩu cũ để không cho dùng lại 3 mật khẩu gần nhất
CREATE TABLE IF NOT EXISTS password_history (
    id            BIGSERIAL PRIMARY KEY,
    staff_id      UUID NOT NULL REFERENCES staff(id),
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng sessions: phiên đăng nhập của nhân viên. Xóa dòng ở đây là đăng xuất / thu hồi phiên.
CREATE TABLE IF NOT EXISTS sessions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    staff_id    UUID NOT NULL REFERENCES staff(id),
    scope       VARCHAR(20) NOT NULL,           -- full | activation
    permissions TEXT[] NOT NULL DEFAULT '{}',   -- quyền chụp lại lúc đăng nhập
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at  TIMESTAMPTZ NOT NULL
);

-- Bảng refresh_tokens: lưu refresh token (chỉ lưu mã băm). used = TRUE là đã đổi lấy token mới rồi.
CREATE TABLE IF NOT EXISTS refresh_tokens (
    token_hash  TEXT PRIMARY KEY,
    session_id  UUID NOT NULL,
    used        BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at  TIMESTAMPTZ NOT NULL
);

-- Bảng otp_codes: mã OTP của nhân viên (chỉ lưu mã băm).
-- purpose: LOGIN (bước 2 khi đăng nhập), STAFF_LOCK, STAFF_UNLOCK, RBAC_UPDATE (Admin xác nhận thao tác)
CREATE TABLE IF NOT EXISTS otp_codes (
    id          BIGSERIAL PRIMARY KEY,
    staff_id    UUID NOT NULL REFERENCES staff(id),
    purpose     VARCHAR(20) NOT NULL,
    mfa_token   TEXT,                   -- chỉ dùng cho purpose = LOGIN
    code_hash   TEXT NOT NULL,
    attempts    INT NOT NULL DEFAULT 0, -- số lần nhập sai
    used        BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at  TIMESTAMPTZ NOT NULL
);

-- Thêm dữ liệu mẫu để thử phân quyền
CREATE TABLE IF NOT EXISTS demo_customers (
    id          INT PRIMARY KEY,
    full_name   VARCHAR(150) NOT NULL,
    account_no  VARCHAR(20) NOT NULL,
    phone       VARCHAR(15) NOT NULL,
    status      VARCHAR(20) NOT NULL
);

CREATE TABLE IF NOT EXISTS demo_approvals (
    id       INT PRIMARY KEY,
    type     VARCHAR(50) NOT NULL,
    summary  TEXT NOT NULL,
    maker    VARCHAR(30) NOT NULL,
    status   VARCHAR(20) NOT NULL DEFAULT 'PENDING'
);

-- ============================================================
-- Phần lãi suất tiền gửi và tỷ giá niêm yết của DAIVI
-- Em làm giống cách ngân hàng thật:
--   * Tỷ giá: mỗi sáng nhập tỷ giá trung tâm (NHNN công bố), hệ thống tự tính giá mua/bán
--     theo chênh lệch (%) của từng ngoại tệ, không cho vượt biên độ ±5% quanh tỷ giá trung tâm.
--   * Lãi suất: DAIVI tự đặt; kỳ hạn dưới 6 tháng không được vượt trần của NHNN.
-- ============================================================

-- Bảng deposit_rates: lãi suất gửi online đang áp dụng, mỗi kỳ hạn một dòng
CREATE TABLE IF NOT EXISTS deposit_rates (
    term_months INT PRIMARY KEY CHECK (term_months BETWEEN 1 AND 60),
    rate        NUMERIC(5,2) NOT NULL CHECK (rate >= 0 AND rate < 20),
    updated_by  VARCHAR(30) NOT NULL DEFAULT 'system',
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng lịch sử đổi lãi suất (để vẽ biểu đồ nhỏ "7 kỳ" và để xem lại ai đổi lúc nào)
CREATE TABLE IF NOT EXISTS deposit_rate_history (
    id          BIGSERIAL PRIMARY KEY,
    term_months INT NOT NULL,
    rate        NUMERIC(5,2) NOT NULL,
    changed_by  VARCHAR(30) NOT NULL,
    changed_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_deposit_rate_history ON deposit_rate_history (term_months, changed_at DESC);

-- Bảng ngoại tệ DAIVI niêm yết và chênh lệch giá so với tỷ giá trung tâm (%, có thể âm)
--   giá mua = trung tâm × (1 + buy_pct/100); giá bán = trung tâm × (1 + sell_pct/100)
CREATE TABLE IF NOT EXISTS fx_spreads (
    currency    CHAR(3) PRIMARY KEY,
    buy_pct     NUMERIC(5,3) NOT NULL CHECK (buy_pct BETWEEN -5 AND 5),
    sell_pct    NUMERIC(5,3) NOT NULL CHECK (sell_pct BETWEEN -5 AND 5),
    sort_order  INT NOT NULL DEFAULT 0,
    updated_by  VARCHAR(30) NOT NULL DEFAULT 'system',
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (buy_pct < sell_pct)
);

-- Bảng tỷ giá trung tâm theo ngày (USD là tỷ giá trung tâm của NHNN, ngoại tệ khác là tỷ giá tính chéo)
CREATE TABLE IF NOT EXISTS fx_central_rates (
    currency    CHAR(3) NOT NULL,
    rate_date   DATE NOT NULL,
    central     NUMERIC(14,4) NOT NULL CHECK (central > 0),
    entered_by  VARCHAR(30) NOT NULL,
    entered_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (currency, rate_date)
);

-- Bảng thông số quy định: trần lãi suất kỳ hạn ngắn, biên độ tỷ giá
CREATE TABLE IF NOT EXISTS rate_settings (
    key    VARCHAR(50) PRIMARY KEY,
    value  NUMERIC(8,3) NOT NULL,
    note   TEXT NOT NULL
);

-- ============================================================
-- Thêm dữ liệu mặc định
-- ============================================================
INSERT INTO roles (code, name, editable, otp_on_login) VALUES
    ('ADMIN',      'Quản trị hệ thống', FALSE, TRUE),
    ('TELLER',     'Giao dịch viên',    TRUE,  FALSE),
    ('SUPERVISOR', 'Kiểm soát viên',    TRUE,  TRUE)
ON CONFLICT (code) DO NOTHING;

INSERT INTO permissions (code, name) VALUES
    ('staff.view',              'Xem danh sách nhân viên'),
    ('staff.create',            'Tạo tài khoản nhân viên (AD-04)'),
    ('staff.lock',              'Khóa / mở khóa nhân viên (AD-06)'),
    ('rbac.manage',             'Quản lý vai trò và phân quyền (AD-08)'),
    ('customer.data.view',      'Xem số dư và dữ liệu khách hàng'),
    ('customer.search',         'Tra cứu khách hàng, dữ liệu đã che (GD-07)'),
    ('customer.unlock_request', 'Đề xuất mở khóa cho khách (GD-10)'),
    ('counter.transaction',     'Giao dịch nộp/rút tại quầy'),
    ('approval.view',           'Xem hàng chờ phê duyệt (KS-03)'),
    ('approval.decide',         'Duyệt / từ chối yêu cầu (KS-06)'),
    ('rates.manage',            'Quản lý lãi suất tiền gửi và tỷ giá niêm yết')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_code, permission_code, enabled, locked) VALUES
    ('ADMIN',      'staff.view',              TRUE,  TRUE),
    ('ADMIN',      'staff.create',            TRUE,  TRUE),
    ('ADMIN',      'staff.lock',              TRUE,  TRUE),
    ('ADMIN',      'rbac.manage',             TRUE,  TRUE),
    ('ADMIN',      'customer.data.view',      FALSE, TRUE), -- Admin luôn bị tắt quyền này
    ('ADMIN',      'rates.manage',            TRUE,  TRUE),
    ('TELLER',     'customer.search',         TRUE,  FALSE),
    ('TELLER',     'customer.unlock_request', TRUE,  FALSE),
    ('TELLER',     'counter.transaction',     TRUE,  FALSE),
    ('SUPERVISOR', 'customer.search',         TRUE,  FALSE),
    ('SUPERVISOR', 'approval.view',           TRUE,  FALSE),
    ('SUPERVISOR', 'approval.decide',         TRUE,  FALSE)
ON CONFLICT (role_code, permission_code) DO NOTHING;

INSERT INTO demo_customers (id, full_name, account_no, phone, status) VALUES
    (1, 'Nguyễn Văn An',  '1023456789', '0912345678', 'ACTIVE'),
    (2, 'Trần Thị Bình',  '1029876543', '0987654321', 'LOCKED'),
    (3, 'Lê Hoàng Cường', '1031122334', '0933112233', 'ACTIVE')
ON CONFLICT (id) DO NOTHING;

INSERT INTO demo_approvals (id, type, summary, maker) VALUES
    (1, 'UNLOCK_CUSTOMER',  'Mở khóa tài khoản khách Trần Thị Bình', 'gdv0001'),
    (2, 'COUNTER_WITHDRAW', 'Rút tiền tại quầy 250.000.000đ',      'gdv0001')
ON CONFLICT (id) DO NOTHING;

-- Thông số quy định (NHNN): trần lãi suất tiền gửi kỳ hạn dưới 6 tháng, biên độ tỷ giá
INSERT INTO rate_settings (key, value, note) VALUES
    ('deposit_cap_short', 4.75, 'Trần lãi suất tiền gửi kỳ hạn dưới 6 tháng (%/năm)'),
    ('fx_band_pct',       5.00, 'Biên độ giá mua/bán so với tỷ giá trung tâm (±%)')
ON CONFLICT (key) DO NOTHING;

-- Lãi suất tiền gửi online ban đầu (Admin sửa lại được)
INSERT INTO deposit_rates (term_months, rate) VALUES
    (1, 3.40), (3, 3.80), (6, 4.90), (9, 5.00), (12, 5.20), (24, 5.60)
ON CONFLICT (term_months) DO NOTHING;
INSERT INTO deposit_rate_history (term_months, rate, changed_by)
SELECT term_months, rate, 'system' FROM deposit_rates
WHERE NOT EXISTS (SELECT 1 FROM deposit_rate_history);

-- Ngoại tệ niêm yết và chênh lệch mặc định
INSERT INTO fx_spreads (currency, buy_pct, sell_pct, sort_order) VALUES
    ('USD',  0.600, 2.200, 1),
    ('EUR', -1.500, 1.500, 2),
    ('JPY', -1.500, 1.500, 3),
    ('AUD', -1.500, 1.500, 4),
    ('SGD', -1.500, 1.500, 5)
ON CONFLICT (currency) DO NOTHING;

-- Tỷ giá trung tâm mẫu cho 7 ngày gần nhất (chỉ tạo khi bảng còn trống).
-- Đây chỉ là số MẪU để chạy thử, sáng nào Admin cũng nhập số thật qua API.
INSERT INTO fx_central_rates (currency, rate_date, central, entered_by)
SELECT c.currency, (now() AT TIME ZONE 'Asia/Ho_Chi_Minh')::date - g.d, round(c.base * (1 + ((g.d * 7 + c.seed) % 5 - 2) * 0.0015), 4), 'system'
FROM (VALUES ('USD', 25640.0, 1), ('EUR', 29850.0, 2), ('JPY', 172.3, 3), ('AUD', 16850.0, 4), ('SGD', 19900.0, 5)) AS c(currency, base, seed)
CROSS JOIN generate_series(0, 6) AS g(d)
WHERE NOT EXISTS (SELECT 1 FROM fx_central_rates);

-- ============================================================
-- Phần KHÁCH HÀNG: mở tài khoản online, đăng nhập, trang chủ
--   U-01 mở tài khoản (eKYC / VNeID), U-02 tra cứu hồ sơ,
--   GD-05 GDV thẩm định, KS-04 KSV duyệt, GD-06 tạo tài khoản,
--   U-03 đăng nhập lần đầu, U-04 đăng nhập, U-05 thiết bị mới, U-06 đăng xuất, U-12 làm mới token
-- ============================================================

-- Bảng applications: hồ sơ mở tài khoản.
-- status: DRAFT (chưa xác thực SĐT) → PHONE_VERIFIED → IDENTITY_VERIFIED (đã eKYC/VNeID)
--         → PENDING_REVIEW (đã gửi, chờ GDV) → WAITING_APPROVAL (GDV đề xuất duyệt, chờ KSV)
--         → APPROVED | NEEDS_INFO | REJECTED
CREATE TABLE IF NOT EXISTS applications (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code              VARCHAR(20) UNIQUE,              -- mã hồ sơ HS-xxxxxx, sinh lúc gửi
    access_hash       TEXT NOT NULL,                   -- mã băm của app_token (chỉ người tạo hồ sơ mới gọi tiếp được)
    phone             VARCHAR(15) NOT NULL,
    email             VARCHAR(150) NOT NULL,
    status            VARCHAR(20) NOT NULL DEFAULT 'DRAFT',
    method            VARCHAR(10),                     -- EKYC | VNEID
    full_name         VARCHAR(150),
    id_number         VARCHAR(12),
    dob               DATE,
    gender            VARCHAR(10),
    nationality       VARCHAR(50),
    hometown          VARCHAR(200),
    address           VARCHAR(300),                    -- nơi thường trú theo CCCD
    id_issue_date     DATE,
    id_expiry         DATE,
    face_match        NUMERIC(5,2),                    -- % khớp khuôn mặt
    occupation        VARCHAR(100),
    purpose           VARCHAR(200),
    branch            VARCHAR(150),
    username          VARCHAR(30),                     -- tên đăng nhập dự kiến, cấp khi duyệt
    note              TEXT,                            -- lý do bổ sung / từ chối
    user_id           UUID,
    dev_temp_password TEXT,                            -- CHỈ lưu khi APP_ENV=dev để demo
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    submitted_at      TIMESTAMPTZ,
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng otp_challenges: mã OTP gửi cho khách (chỉ lưu mã băm). ref là id hồ sơ hoặc mfa_token đăng nhập
-- purpose: ONBOARDING | LOGIN
CREATE TABLE IF NOT EXISTS otp_challenges (
    id          BIGSERIAL PRIMARY KEY,
    ref         TEXT NOT NULL,
    purpose     VARCHAR(20) NOT NULL,
    phone       VARCHAR(15) NOT NULL,
    code_hash   TEXT NOT NULL,
    attempts    INT NOT NULL DEFAULT 0,
    used        BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at  TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng captchas: mã xác thực ở form đăng nhập, mở tài khoản, tra cứu hồ sơ
CREATE TABLE IF NOT EXISTS captchas (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    answer      VARCHAR(10) NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL
);

-- Bảng kyc_records: kết quả eKYC gồm ảnh CCCD hai mặt, đọc chip NFC, khuôn mặt.
-- handoff_hash: mã băm của mã trong QR (web hiện QR, app điện thoại quét rồi làm eKYC).
-- status: PENDING (chờ quét) → SCANNED (điện thoại đã mở) → DONE | FAILED
CREATE TABLE IF NOT EXISTS kyc_records (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications(id),
    handoff_hash   TEXT NOT NULL UNIQUE,
    status         VARCHAR(10) NOT NULL DEFAULT 'PENDING',
    front_image    BYTEA,
    back_image     BYTEA,
    face_image     BYTEA,
    id_data        JSONB,              -- thông tin đọc được từ CCCD
    chip_ok        BOOLEAN,            -- dữ liệu chip khớp C06 (giả lập)
    liveness_ok    BOOLEAN,            -- người thật (giả lập)
    face_match     NUMERIC(5,2),
    fail_count     INT NOT NULL DEFAULT 0,
    expires_at     TIMESTAMPTZ NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at   TIMESTAMPTZ
);

-- Bảng vneid_requests: phiên xác thực qua VNeID (giả lập). Hết hạn sau 5 phút, mã ủy quyền chỉ dùng 1 lần.
-- status: PENDING → APPROVED (khách đồng ý chia sẻ) | DENIED | EXPIRED → EXCHANGED (máy chủ đã lấy dữ liệu)
CREATE TABLE IF NOT EXISTS vneid_requests (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications(id),
    token_hash     TEXT NOT NULL UNIQUE,  -- mã trong QR
    status         VARCHAR(10) NOT NULL DEFAULT 'PENDING',
    auth_code_hash TEXT,                  -- mã ủy quyền VNeID trả về, dùng 1 lần
    signed_data    JSONB,                 -- dữ liệu công dân kèm chữ ký số (giả lập)
    ref_no         VARCHAR(30),           -- mã tham chiếu VNeID, lưu vào nhật ký
    expires_at     TIMESTAMPTZ NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng review_decisions: kết quả thẩm định của GDV và quyết định của KSV
-- decision: PROPOSE_APPROVE | NEEDS_INFO | REJECT (GDV); APPROVE | DENY (KSV)
CREATE TABLE IF NOT EXISTS review_decisions (
    id             BIGSERIAL PRIMARY KEY,
    application_id UUID NOT NULL REFERENCES applications(id),
    staff_id       UUID NOT NULL REFERENCES staff(id),
    role_code      VARCHAR(20) NOT NULL,
    decision       VARCHAR(20) NOT NULL,
    note           TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng users: khách hàng (tài khoản đăng nhập)
CREATE TABLE IF NOT EXISTS users (
    id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cif                      VARCHAR(10) NOT NULL UNIQUE,   -- mã khách hàng
    username                 VARCHAR(30) NOT NULL UNIQUE,
    password_hash            TEXT NOT NULL,
    temp_password_expires_at TIMESTAMPTZ,                   -- khác NULL: đang dùng mật khẩu tạm (30 ngày)
    status                   VARCHAR(20) NOT NULL DEFAULT 'PENDING_ACTIVATE', -- PENDING_ACTIVATE | ACTIVE | LOCKED
    failed_login_count       INT NOT NULL DEFAULT 0,
    locked_until             TIMESTAMPTZ,
    token_version            INT NOT NULL DEFAULT 1,
    password_changed_at      TIMESTAMPTZ,
    last_login_at            TIMESTAMPTZ,
    application_id           UUID REFERENCES applications(id),
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng profiles: thông tin định danh của khách (lấy từ CCCD / VNeID, không cho sửa online)
CREATE TABLE IF NOT EXISTS profiles (
    user_id         UUID PRIMARY KEY REFERENCES users(id),
    full_name       VARCHAR(150) NOT NULL,
    id_number       VARCHAR(12) NOT NULL UNIQUE,
    dob             DATE NOT NULL,
    gender          VARCHAR(10) NOT NULL,
    nationality     VARCHAR(50) NOT NULL,
    hometown        VARCHAR(200),
    address         VARCHAR(300) NOT NULL,
    id_issue_date   DATE,
    id_expiry       DATE,
    phone           VARCHAR(15) NOT NULL UNIQUE,
    email           VARCHAR(150) NOT NULL,
    current_address VARCHAR(300),
    occupation      VARCHAR(100),
    branch          VARCHAR(150)
);

-- Bảng lịch sử mật khẩu của khách: không cho dùng lại 3 mật khẩu gần nhất
CREATE TABLE IF NOT EXISTS user_password_history (
    id            BIGSERIAL PRIMARY KEY,
    user_id       UUID NOT NULL REFERENCES users(id),
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng PIN 4 số của khách, dùng chung cho thẻ và bước cuối khi giao dịch (dùng được 12 tháng)
CREATE TABLE IF NOT EXISTS pins (
    user_id      UUID PRIMARY KEY REFERENCES users(id),
    pin_hash     TEXT NOT NULL,
    failed_count INT NOT NULL DEFAULT 0,
    locked_until TIMESTAMPTZ,
    expires_at   TIMESTAMPTZ NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng devices: thiết bị của khách.
-- APP: điện thoại cài app, mỗi khách chỉ 1 máy đang hoạt động (active = TRUE).
-- BROWSER: trình duyệt web, được tin cậy 30 ngày sau khi nhập OTP.
CREATE TABLE IF NOT EXISTS devices (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES users(id),
    device_key    VARCHAR(100) NOT NULL,   -- mã thiết bị do app/web tự sinh (không dùng IMEI)
    kind          VARCHAR(10) NOT NULL,    -- APP | BROWSER
    name          VARCHAR(150) NOT NULL,
    active        BOOLEAN NOT NULL DEFAULT TRUE,
    trusted_until TIMESTAMPTZ,             -- chỉ dùng cho BROWSER
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, device_key)
);

-- Bảng face_templates: ảnh khuôn mặt mẫu của khách (lấy từ eKYC, dùng để so khi đăng nhập trên máy mới)
CREATE TABLE IF NOT EXISTS face_templates (
    user_id    UUID PRIMARY KEY REFERENCES users(id),
    image      BYTEA,
    source     VARCHAR(10) NOT NULL,       -- EKYC | VNEID | COUNTER
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng user_sessions: phiên đăng nhập của khách. Không thao tác 5 phút thì phiên hết (U-06).
-- refresh token của khách dùng chung bảng refresh_tokens (session_id trỏ vào bảng này).
CREATE TABLE IF NOT EXISTS user_sessions (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users(id),
    device_id      UUID REFERENCES devices(id),
    channel        VARCHAR(10) NOT NULL,   -- WEB | APP
    scope          VARCHAR(20) NOT NULL,   -- full | activation
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_active_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at     TIMESTAMPTZ NOT NULL
);

-- Bảng accounts: tài khoản thanh toán
CREATE TABLE IF NOT EXISTS accounts (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_no VARCHAR(20) NOT NULL UNIQUE,
    user_id    UUID NOT NULL REFERENCES users(id),
    type       VARCHAR(20) NOT NULL DEFAULT 'PAYMENT',
    currency   VARCHAR(3) NOT NULL DEFAULT 'VND',
    balance    NUMERIC(18,0) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    status     VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    opened_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng transactions: giao dịch trên tài khoản. direction: CREDIT (tiền vào) hoặc DEBIT (tiền ra)
CREATE TABLE IF NOT EXISTS transactions (
    id                   BIGSERIAL PRIMARY KEY,
    ref                  VARCHAR(20) NOT NULL UNIQUE,
    account_id           UUID NOT NULL REFERENCES accounts(id),
    direction            VARCHAR(6) NOT NULL,
    amount               NUMERIC(18,0) NOT NULL CHECK (amount > 0),
    balance_after        NUMERIC(18,0) NOT NULL,
    counterparty_name    VARCHAR(150),
    counterparty_account VARCHAR(30),
    counterparty_bank    VARCHAR(100),
    description          VARCHAR(250) NOT NULL,
    channel              VARCHAR(20) NOT NULL,   -- TRANSFER | QR | CARD | COUNTER | SYSTEM
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transactions_account ON transactions (account_id, created_at DESC);

-- Bảng login_attempts: lượt đăng nhập đang chờ bước 2 (OTP, rồi khuôn mặt nếu là điện thoại mới).
-- stage: OTP → FACE (chỉ app) → DONE
CREATE TABLE IF NOT EXISTS login_attempts (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mfa_hash     TEXT NOT NULL UNIQUE,
    user_id      UUID NOT NULL REFERENCES users(id),
    channel      VARCHAR(10) NOT NULL,
    device_key   VARCHAR(100) NOT NULL,
    device_name  VARCHAR(150) NOT NULL,
    stage        VARCHAR(10) NOT NULL DEFAULT 'OTP',
    trust_device BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at   TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng audit_logs: nhật ký, 1 bảng dùng cho 3 loại. Chỉ được ghi thêm, không sửa, không xóa.
-- log_type: HE_THONG (Admin xem) | NGHIEP_VU (KSV xem) | KHACH_HANG (GDV tra khi khiếu nại)
CREATE TABLE IF NOT EXISTS audit_logs (
    id         BIGSERIAL PRIMARY KEY,
    log_type   VARCHAR(12) NOT NULL,
    actor_type VARCHAR(10) NOT NULL,   -- STAFF | CUSTOMER | GUEST | SYSTEM
    actor_id   TEXT,
    action     VARCHAR(50) NOT NULL,
    target     TEXT,
    detail     JSONB,
    ip         VARCHAR(45),
    device     VARCHAR(150),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Quyền thẩm định / duyệt hồ sơ mở tài khoản
INSERT INTO permissions (code, name) VALUES
    ('application.review',  'Thẩm định hồ sơ mở tài khoản (GD-05)'),
    ('application.approve', 'Phê duyệt / từ chối hồ sơ mở tài khoản (KS-04)')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_code, permission_code, enabled, locked) VALUES
    ('TELLER',     'application.review',  TRUE, FALSE),
    ('SUPERVISOR', 'application.approve', TRUE, FALSE)
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- ============================================================
-- Bảng notifications: thông báo cho khách (cái chuông trên thanh trên): biến động số dư, đăng nhập máy mới, tin từ ngân hàng
-- kind: BALANCE | SECURITY | NEWS
-- ============================================================
CREATE TABLE IF NOT EXISTS notifications (
    id         BIGSERIAL PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users(id),
    kind       VARCHAR(10) NOT NULL,
    title      VARCHAR(200) NOT NULL,
    body       VARCHAR(300),
    read_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notifications_user ON notifications (user_id, created_at DESC);

-- Nhật ký hệ thống: Admin xem các thao tác quản trị (đăng nhập, khóa nhân viên, đổi quyền, đổi lãi suất...)
CREATE INDEX IF NOT EXISTS idx_audit_logs_type ON audit_logs (log_type, created_at DESC);

INSERT INTO permissions (code, name) VALUES
    ('audit.view', 'Xem nhật ký hệ thống')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_code, permission_code, enabled, locked) VALUES
    ('ADMIN', 'audit.view', TRUE, TRUE)
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- ============================================================
-- Giới tính nhân viên (để hiện avatar hình người theo giới tính). Admin để trống: avatar là logo D.
-- ============================================================
ALTER TABLE staff ADD COLUMN IF NOT EXISTS gender VARCHAR(10);

-- Ảnh đại diện khách tự tải lên (chưa có thì web/app hiện hình người theo giới tính trên CCCD)
CREATE TABLE IF NOT EXISTS user_avatars (
    user_id    UUID PRIMARY KEY REFERENCES users(id),
    image      BYTEA NOT NULL,          -- ảnh JPEG/PNG, tối đa 2 MB
    mime       VARCHAR(20) NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng cards: thẻ của khách. Mở tài khoản là có luôn thẻ phi vật lý (physical = FALSE), thẻ vật lý thì nhận tại quầy.
-- product: DEBIT | CREDIT ; tier: CLASSIC | PLATINUM ; design: mẫu mặt thẻ trên web/app (k1..k4)
CREATE TABLE IF NOT EXISTS cards (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id),
    account_id   UUID NOT NULL REFERENCES accounts(id),
    last4        CHAR(4) NOT NULL,
    holder_name  VARCHAR(60) NOT NULL,     -- tên in trên thẻ, không dấu
    product      VARCHAR(10) NOT NULL,
    tier         VARCHAR(10) NOT NULL DEFAULT 'CLASSIC',
    physical     BOOLEAN NOT NULL,
    design       VARCHAR(4) NOT NULL,
    status       VARCHAR(12) NOT NULL DEFAULT 'ACTIVE',  -- ACTIVE | LOCKED
    expiry       CHAR(5) NOT NULL,         -- MM/YY
    daily_limit  NUMERIC(18,0) NOT NULL,
    credit_limit NUMERIC(18,0),            -- chỉ thẻ tín dụng
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_cards_user ON cards (user_id);

-- Nhân viên GDV, KSV không thao tác 15 phút thì hết phiên (Admin không giới hạn)
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS last_active_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- ============================================================
-- Bảng announcements: bảng tin nội bộ, Admin đăng thông báo cho nhân viên (lịch bảo trì, quy định mới...)
-- audience: ALL (tất cả nhân viên) | TELLER (Giao dịch viên) | SUPERVISOR (Kiểm soát viên)
-- ============================================================
CREATE TABLE IF NOT EXISTS announcements (
    id         BIGSERIAL PRIMARY KEY,
    title      VARCHAR(120) NOT NULL,
    body       TEXT,
    audience   VARCHAR(12) NOT NULL DEFAULT 'ALL',
    created_by UUID NOT NULL REFERENCES staff(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_announcements_created ON announcements(created_at DESC);

INSERT INTO permissions (code, name) VALUES
    ('announcement.manage', 'Đăng bảng tin nội bộ'),
    ('dashboard.stats', 'Xem thống kê khách hàng và hồ sơ (chỉ số tổng)')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_code, permission_code, enabled, locked) VALUES
    ('ADMIN', 'announcement.manage', TRUE, TRUE),
    ('ADMIN', 'dashboard.stats', TRUE, TRUE)
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- ============================================================
-- Cài đặt, mở khóa khách, cấu hình hệ thống (24/11/2026)
-- ============================================================
-- Khách tự khóa khẩn cấp (SELF) hoặc bị khóa do lý do khác; mở lại qua GDV đề xuất, KSV duyệt (GD-10)
ALTER TABLE users ADD COLUMN IF NOT EXISTS lock_reason VARCHAR(20);
ALTER TABLE users ADD COLUMN IF NOT EXISTS locked_at TIMESTAMPTZ;
-- GDV tự bật xác thực 2 bước (OTP khi đăng nhập); KSV, Admin luôn bắt buộc
ALTER TABLE staff ADD COLUMN IF NOT EXISTS mfa_enabled BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE staff ADD COLUMN IF NOT EXISTS password_changed_at TIMESTAMPTZ;
ALTER TABLE staff ADD COLUMN IF NOT EXISTS pin_changed_at TIMESTAMPTZ;
-- Máy đăng nhập của phiên nhân viên (để xem và đăng xuất từ xa)
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS ip VARCHAR(45);
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS user_agent VARCHAR(200);

-- Bảng tùy chọn của khách: bật / tắt thông báo, hạn mức chuyển tiền tự đặt (NULL là theo mức của ngân hàng)
CREATE TABLE IF NOT EXISTS customer_prefs (
    user_id        UUID PRIMARY KEY REFERENCES users(id),
    notify_balance BOOLEAN NOT NULL DEFAULT TRUE,
    notify_news    BOOLEAN NOT NULL DEFAULT TRUE,
    limit_per_tx   NUMERIC(18,0),
    limit_per_day  NUMERIC(18,0),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng yêu cầu mở khóa tài khoản khách: GDV lập, KSV duyệt (GD-10, KS-06)
CREATE TABLE IF NOT EXISTS unlock_requests (
    id            BIGSERIAL PRIMARY KEY,
    user_id       UUID NOT NULL REFERENCES users(id),
    requested_by  UUID NOT NULL REFERENCES staff(id),
    reason        TEXT NOT NULL,
    status        VARCHAR(10) NOT NULL DEFAULT 'PENDING', -- PENDING | APPROVED | REJECTED
    decided_by    UUID REFERENCES staff(id),
    decision_note TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    decided_at    TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_unlock_requests_status ON unlock_requests(status, created_at);

-- Bảng system_configs: cấu hình hệ thống Admin chỉnh trên web (AD-09). Giá trị là số nguyên, đơn vị ghi trong tên khóa.
CREATE TABLE IF NOT EXISTS system_configs (
    key        VARCHAR(50) PRIMARY KEY,
    value      BIGINT NOT NULL,
    updated_by UUID REFERENCES staff(id),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO system_configs (key, value) VALUES
    ('otp_ttl_seconds', 120),
    ('max_login_fails', 5),
    ('temp_lock_minutes', 30),
    ('staff_idle_minutes', 15),
    ('customer_idle_minutes', 5),
    ('temp_password_hours', 72),
    ('transfer_max_per_tx', 500000000),
    ('transfer_max_per_day', 1000000000),
    ('face_required_from', 10000000)
ON CONFLICT (key) DO NOTHING;

INSERT INTO permissions (code, name) VALUES
    ('staff.reset_password', 'Đặt lại mật khẩu nhân viên (AD-07)'),
    ('session.manage', 'Xem và buộc đăng xuất phiên nhân viên (AD-11)'),
    ('config.manage', 'Cấu hình hệ thống (AD-09)'),
    ('customer.unlock.request', 'Lập yêu cầu mở khóa tài khoản khách (GD-10)'),
    ('customer.unlock.approve', 'Duyệt yêu cầu mở khóa tài khoản khách (KS-06)'),
    ('review.history', 'Xem hồ sơ mình đã xử lý'),
    ('teller.monitor', 'Xem nhật ký và hiệu suất Giao dịch viên (KS-09, KS-10)'),
    ('alert.view', 'Xem cảnh báo bất thường (KS-08)'),
    ('report.view', 'Xem báo cáo tổng hợp (KS-11)')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_code, permission_code, enabled, locked) VALUES
    ('ADMIN', 'staff.reset_password', TRUE, TRUE),
    ('ADMIN', 'session.manage', TRUE, TRUE),
    ('ADMIN', 'config.manage', TRUE, TRUE),
    ('TELLER', 'customer.unlock.request', TRUE, FALSE),
    ('TELLER', 'review.history', TRUE, FALSE),
    ('SUPERVISOR', 'customer.unlock.approve', TRUE, FALSE),
    ('SUPERVISOR', 'review.history', TRUE, FALSE),
    ('SUPERVISOR', 'teller.monitor', TRUE, FALSE),
    ('SUPERVISOR', 'alert.view', TRUE, FALSE),
    ('SUPERVISOR', 'report.view', TRUE, FALSE)
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- Hàm bỏ dấu tiếng Việt để tìm tên khách mà không cần gõ dấu (GD-07)
CREATE OR REPLACE FUNCTION unaccent_vi(t TEXT) RETURNS TEXT LANGUAGE sql IMMUTABLE AS $$
    SELECT translate(t, 'àáảãạăằắẳẵặâầấẩẫậèéẻẽẹêềếểễệìíỉĩịòóỏõọôồốổỗộơờớởỡợùúủũụưừứửữựỳýỷỹỵđÀÁẢÃẠĂẰẮẲẴẶÂẦẤẨẪẬÈÉẺẼẸÊỀẾỂỄỆÌÍỈĨỊÒÓỎÕỌÔỒỐỔỖỘƠỜỚỞỠỢÙÚỦŨỤƯỪỨỬỮỰỲÝỶỸỴĐABCDEFGHIJKLMNOPQRSTUVWXYZ', 'aaaaaaaaaaaaaaaaaeeeeeeeeeeeiiiiiooooooooooooooooouuuuuuuuuuuyyyyydaaaaaaaaaaaaaaaaaeeeeeeeeeeeiiiiiooooooooooooooooouuuuuuuuuuuyyyyydabcdefghijklmnopqrstuvwxyz')
$$;

-- Lý do phiên kết thúc trước hạn: REPLACED (đăng nhập ở nơi khác), KICKED (Admin buộc đăng xuất), USER (tự đăng xuất máy khác)
-- Mỗi nhân viên chỉ có 1 phiên: đăng nhập mới thì phiên cũ kết thúc.
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS ended_reason VARCHAR(20);

-- Khách tự đổi tên đăng nhập 1 lần duy nhất (Cài đặt > Thông tin cá nhân)
ALTER TABLE users ADD COLUMN IF NOT EXISTS username_changed_at TIMESTAMPTZ;

-- Bảng mục tiêu tiết kiệm của khách (chỉ để theo dõi, không trừ tiền tài khoản)
CREATE TABLE IF NOT EXISTS saving_goals (
    id         BIGSERIAL PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users(id),
    name       VARCHAR(60) NOT NULL,
    target     NUMERIC(18,0) NOT NULL CHECK (target > 0),
    saved      NUMERIC(18,0) NOT NULL DEFAULT 0 CHECK (saved >= 0),
    deadline   DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_saving_goals_user ON saving_goals(user_id);

-- Một tài khoản khách chỉ một phiên: đăng nhập nơi khác thì phiên cũ bị đóng, ghi lại lý do để báo cho máy cũ
CREATE TABLE IF NOT EXISTS user_session_ends (
    session_id UUID PRIMARY KEY,
    reason     VARCHAR(20) NOT NULL,           -- REPLACED
    ended_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ============================================================
-- Phần CHUYỂN TIỀN (U-20), NGƯỜI THỤ HƯỞNG (U-21), QR CỦA TÔI (U-18), XÁC THỰC GIAO DỊCH (U-34)
-- ============================================================

-- Bảng banks: danh sách ngân hàng nhận tiền. BIN theo chuẩn VietQR/NAPAS, DAIVI dùng BIN riêng của đồ án.
CREATE TABLE IF NOT EXISTS banks (
    code       VARCHAR(20) PRIMARY KEY,
    bin        VARCHAR(6) NOT NULL UNIQUE,
    short_name VARCHAR(30) NOT NULL,
    name       VARCHAR(150) NOT NULL,
    sort       INT NOT NULL DEFAULT 100
);
INSERT INTO banks (code, bin, short_name, name, sort) VALUES
    ('DAIVI', '970999', 'DAIVI', 'Ngân hàng số DAIVI', 0),
    ('VCB',   '970436', 'Vietcombank', 'Ngân hàng TMCP Ngoại thương Việt Nam', 1),
    ('BIDV',  '970418', 'BIDV', 'Ngân hàng TMCP Đầu tư và Phát triển Việt Nam', 2),
    ('CTG',   '970415', 'VietinBank', 'Ngân hàng TMCP Công thương Việt Nam', 3),
    ('VBA',   '970405', 'Agribank', 'Ngân hàng Nông nghiệp và Phát triển Nông thôn Việt Nam', 4),
    ('TCB',   '970407', 'Techcombank', 'Ngân hàng TMCP Kỹ thương Việt Nam', 5),
    ('MB',    '970422', 'MB Bank', 'Ngân hàng TMCP Quân đội', 6),
    ('ACB',   '970416', 'ACB', 'Ngân hàng TMCP Á Châu', 7),
    ('VPB',   '970432', 'VPBank', 'Ngân hàng TMCP Việt Nam Thịnh Vượng', 8),
    ('STB',   '970403', 'Sacombank', 'Ngân hàng TMCP Sài Gòn Thương Tín', 9),
    ('TPB',   '970423', 'TPBank', 'Ngân hàng TMCP Tiên Phong', 10),
    ('VIB',   '970441', 'VIB', 'Ngân hàng TMCP Quốc tế Việt Nam', 11),
    ('HDB',   '970437', 'HDBank', 'Ngân hàng TMCP Phát triển TP. Hồ Chí Minh', 12),
    ('SHB',   '970443', 'SHB', 'Ngân hàng TMCP Sài Gòn - Hà Nội', 13),
    ('OCB',   '970448', 'OCB', 'Ngân hàng TMCP Phương Đông', 14)
ON CONFLICT (code) DO NOTHING;

-- Bảng NAPAS giả lập: tài khoản ở ngân hàng khác để tra tên người nhận khi chuyển liên ngân hàng.
CREATE TABLE IF NOT EXISTS napas_accounts (
    bank_code   VARCHAR(20) NOT NULL REFERENCES banks(code),
    account_no  VARCHAR(20) NOT NULL,
    holder_name VARCHAR(150) NOT NULL,
    PRIMARY KEY (bank_code, account_no)
);
INSERT INTO napas_accounts (bank_code, account_no, holder_name) VALUES
    ('VCB', '0071000123456', 'NGUYEN THI LAN'),
    ('VCB', '1012345678', 'TRAN MINH QUAN'),
    ('BIDV', '21510001234567', 'LE VAN HUNG'),
    ('BIDV', '12010009876543', 'PHAM THU HA'),
    ('CTG', '101870123456', 'HOANG DUC ANH'),
    ('VBA', '1500205123456', 'VO THI MAI'),
    ('TCB', '19036512345678', 'DANG QUOC BAO'),
    ('TCB', '19033388889999', 'BUI NGOC TRAM'),
    ('MB', '0901234567', 'NGO THANH TUNG'),
    ('MB', '9704229999', 'DO THI HUONG'),
    ('ACB', '12345678', 'TRUONG GIA HUY'),
    ('ACB', '20251126', 'LY MY LINH'),
    ('VPB', '123456789', 'PHAN VAN KHOA'),
    ('STB', '060123456789', 'HUYNH THI NGOC'),
    ('TPB', '00001234567', 'DINH CONG MINH'),
    ('VIB', '601704060012345', 'CAO THI YEN'),
    ('HDB', '068704070001234', 'LAM QUANG VINH'),
    ('SHB', '1012345678901', 'TA THI THANH'),
    ('OCB', '0100100012345', 'MAI XUAN TRUONG')
ON CONFLICT DO NOTHING;

-- Bảng người thụ hưởng khách đã lưu
CREATE TABLE IF NOT EXISTS beneficiaries (
    id           BIGSERIAL PRIMARY KEY,
    user_id      UUID NOT NULL REFERENCES users(id),
    bank_code    VARCHAR(20) NOT NULL REFERENCES banks(code),
    account_no   VARCHAR(20) NOT NULL,
    holder_name  VARCHAR(150) NOT NULL,
    nickname     VARCHAR(40),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at TIMESTAMPTZ,
    UNIQUE (user_id, bank_code, account_no)
);

-- Bảng transfers: lệnh chuyển tiền. status: DRAFT (chờ xác thực), HELD (chờ 24 giờ), DONE, CANCELLED, FAILED, EXPIRED
CREATE TABLE IF NOT EXISTS transfers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ref             VARCHAR(20) NOT NULL UNIQUE,
    user_id         UUID NOT NULL REFERENCES users(id),
    from_account_id UUID NOT NULL REFERENCES accounts(id),
    bank_code       VARCHAR(20) NOT NULL REFERENCES banks(code),
    to_account_no   VARCHAR(20) NOT NULL,
    to_name         VARCHAR(150) NOT NULL,
    to_account_id   UUID REFERENCES accounts(id),      -- có khi người nhận cũng ở DAIVI
    amount          NUMERIC(18,0) NOT NULL CHECK (amount > 0),
    fee             NUMERIC(18,0) NOT NULL DEFAULT 0,
    note            VARCHAR(140) NOT NULL,
    status          VARCHAR(12) NOT NULL DEFAULT 'DRAFT',
    channel         VARCHAR(10) NOT NULL DEFAULT 'WEB',
    otp_ok          BOOLEAN NOT NULL DEFAULT FALSE,
    face_required   BOOLEAN NOT NULL DEFAULT FALSE,
    face_ok         BOOLEAN NOT NULL DEFAULT FALSE,
    face_hash       VARCHAR(64),
    face_expires_at TIMESTAMPTZ,
    hold            BOOLEAN NOT NULL DEFAULT FALSE,
    release_at      TIMESTAMPTZ,
    save_beneficiary BOOLEAN NOT NULL DEFAULT FALSE,
    nickname        VARCHAR(40),
    idem_key        VARCHAR(64),
    fail_reason     VARCHAR(200),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ NOT NULL DEFAULT now() + interval '10 minutes',
    done_at         TIMESTAMPTZ,
    UNIQUE (user_id, idem_key)
);
CREATE INDEX IF NOT EXISTS idx_transfers_user ON transfers (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_transfers_held ON transfers (release_at) WHERE status = 'HELD';
CREATE INDEX IF NOT EXISTS idx_transfers_face ON transfers (face_hash) WHERE face_hash IS NOT NULL;

INSERT INTO system_configs (key, value) VALUES
    ('face_required_daily', 20000000),   -- tổng chuyển trong ngày vượt mức này thì cũng phải xác thực khuôn mặt
    ('transfer_hold_from', 400000000)    -- chuyển tới người nhận mới từ mức này: chờ 24 giờ mới thực hiện
ON CONFLICT (key) DO NOTHING;

-- Tài khoản ngân hàng khác: MAU = danh sách mẫu; THAT = tên thật tra qua Casso/VietQR, lưu lại 7 ngày để đỡ tốn lượt tra
ALTER TABLE napas_accounts ADD COLUMN IF NOT EXISTS source VARCHAR(6) NOT NULL DEFAULT 'MAU';
ALTER TABLE napas_accounts ADD COLUMN IF NOT EXISTS looked_up_at TIMESTAMPTZ;

INSERT INTO system_configs (key, value) VALUES
    ('transfer_min', 10000)   -- số tiền tối thiểu mỗi lần chuyển
ON CONFLICT (key) DO NOTHING;

-- ============================================================
-- Phần HỒ SƠ NHÂN VIÊN (AD-05 và Cài đặt > Thông tin cá nhân)
-- ============================================================
CREATE SEQUENCE IF NOT EXISTS staff_code_seq START 1;
ALTER TABLE staff ADD COLUMN IF NOT EXISTS employee_code VARCHAR(12) UNIQUE DEFAULT 'NV' || lpad(nextval('staff_code_seq')::text, 5, '0');
ALTER TABLE staff ADD COLUMN IF NOT EXISTS title VARCHAR(60);        -- chức danh
ALTER TABLE staff ADD COLUMN IF NOT EXISTS department VARCHAR(100);  -- phòng ban / chi nhánh
ALTER TABLE staff ADD COLUMN IF NOT EXISTS dob DATE;

-- Mã NV tự cấp (NV00001...). Chức danh, phòng ban chưa có thì lấy theo vai trò
UPDATE staff SET employee_code = 'NV' || lpad(nextval('staff_code_seq')::text, 5, '0') WHERE employee_code IS NULL;
UPDATE staff SET title = CASE role_code WHEN 'ADMIN' THEN 'Quản trị hệ thống' WHEN 'SUPERVISOR' THEN 'Kiểm soát viên' ELSE 'Giao dịch viên' END WHERE title IS NULL;
UPDATE staff SET department = CASE role_code WHEN 'ADMIN' THEN 'Phòng Công nghệ thông tin' WHEN 'SUPERVISOR' THEN 'Phòng Kiểm soát nội bộ' ELSE 'Phòng Dịch vụ khách hàng số' END WHERE department IS NULL;

-- Bảng ảnh đại diện nhân viên
CREATE TABLE IF NOT EXISTS staff_avatars (
    staff_id   UUID PRIMARY KEY REFERENCES staff(id),
    image      BYTEA NOT NULL,
    mime       VARCHAR(20) NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Bảng đổi email / số điện thoại của chính mình: lưu giá trị mới, chờ xác nhận OTP
CREATE TABLE IF NOT EXISTS staff_contact_changes (
    staff_id   UUID PRIMARY KEY REFERENCES staff(id),
    field      VARCHAR(10) NOT NULL,  -- email | phone
    new_value  VARCHAR(150) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO permissions (code, name) VALUES ('staff.update', 'Cập nhật thông tin nhân viên (AD-05)') ON CONFLICT (code) DO NOTHING;
INSERT INTO role_permissions (role_code, permission_code, enabled, locked) VALUES ('ADMIN', 'staff.update', TRUE, TRUE)
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- ============================================================
-- BẢNG TIN NỘI BỘ (AD-16): gỡ tin thay vì xóa, hết hạn, ghim, sửa, đã đọc
-- ============================================================
ALTER TABLE announcements ADD COLUMN IF NOT EXISTS status VARCHAR(10) NOT NULL DEFAULT 'ACTIVE'; -- ACTIVE | REMOVED
ALTER TABLE announcements ADD COLUMN IF NOT EXISTS pinned BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE announcements ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ;        -- hết hạn thì tự ẩn với nhân viên
ALTER TABLE announcements ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ;        -- khác NULL: tin đã sửa
ALTER TABLE announcements ADD COLUMN IF NOT EXISTS removed_at TIMESTAMPTZ;
ALTER TABLE announcements ADD COLUMN IF NOT EXISTS removed_by UUID REFERENCES staff(id);
ALTER TABLE announcements ADD COLUMN IF NOT EXISTS remove_reason VARCHAR(200);

-- Bảng nhân viên đã đọc tin nào
CREATE TABLE IF NOT EXISTS announcement_reads (
    announcement_id BIGINT NOT NULL REFERENCES announcements(id),
    staff_id        UUID NOT NULL REFERENCES staff(id),
    read_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (announcement_id, staff_id)
);

-- ============================================================
-- PHÒNG BAN / CHI NHÁNH CỐ ĐỊNH (lưu mã, ví dụ DVKH, CN_HCM)
-- ============================================================
ALTER TABLE staff ADD COLUMN IF NOT EXISTS branch VARCHAR(20);
UPDATE staff SET department = CASE role_code WHEN 'ADMIN' THEN 'CNTT' ELSE 'DVKH' END
 WHERE department IS NULL OR department NOT IN ('CNTT', 'NHS', 'VH', 'DVKH', 'KTGD');
UPDATE staff SET branch = CASE WHEN role_code = 'ADMIN' THEN 'HS' ELSE 'CN_HCM' END
 WHERE branch IS NULL OR branch NOT IN ('HS', 'CN_HCM', 'CN_HN', 'CN_DN', 'PGD_TANDINH', 'PGD_CAUGIAY');
UPDATE staff SET title = 'Kiểm soát viên' WHERE role_code = 'SUPERVISOR' AND title IS NULL;

-- ============================================================
-- GD-08 / KS-06: YÊU CẦU CẬP NHẬT THÔNG TIN KHÁCH (GDV lập tại quầy, KSV duyệt)
-- changes: {"phone": {"old": "...", "new": "..."}, ...}
-- ============================================================
CREATE TABLE IF NOT EXISTS change_requests (
    id            BIGSERIAL PRIMARY KEY,
    code          VARCHAR(12) NOT NULL UNIQUE,         -- YC + 6 số
    user_id       UUID NOT NULL REFERENCES users(id),
    requested_by  UUID NOT NULL REFERENCES staff(id),
    changes       JSONB NOT NULL,
    doc_type      VARCHAR(20) NOT NULL,                -- CCCD | GIAY_XAC_NHAN | KHAC
    doc_image     BYTEA NOT NULL,                      -- ảnh chứng từ
    doc_mime      VARCHAR(30) NOT NULL,
    reason        VARCHAR(300) NOT NULL,
    status        VARCHAR(10) NOT NULL DEFAULT 'PENDING', -- PENDING | APPROVED | REJECTED | CANCELLED
    decided_by    UUID REFERENCES staff(id),
    decision_note VARCHAR(300),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    decided_at    TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_change_requests_status ON change_requests(status, created_at);

-- ============================================================
-- U-31 / GD-09: PHIẾU KHIẾU NẠI, TRA SOÁT
-- status: OPEN (mới) → IN_PROGRESS (GDV đã nhận) ↔ WAITING_CUSTOMER (chờ khách bổ sung)
--         → FORWARDED (đã gửi ngân hàng nhận, chỉ phiếu tra soát) → RESOLVED (đã đóng)
-- ============================================================
CREATE TABLE IF NOT EXISTS tickets (
    id            BIGSERIAL PRIMARY KEY,
    code          VARCHAR(12) NOT NULL UNIQUE,         -- KN + 6 số
    user_id       UUID NOT NULL REFERENCES users(id),
    category      VARCHAR(20) NOT NULL,                -- INQUIRY (tra soát giao dịch) | CARD | ACCOUNT | APP | SERVICE | OTHER
    subject       VARCHAR(120) NOT NULL,
    transaction_ref VARCHAR(20),                       -- giao dịch cần tra soát
    status        VARCHAR(20) NOT NULL DEFAULT 'OPEN',
    assigned_to   UUID REFERENCES staff(id),
    result        VARCHAR(10),                         -- ACCEPTED (khách đúng) | REJECTED (không có sai sót) | INFO (đã giải đáp)
    rating        SMALLINT,                            -- 1..5, khách đánh giá sau khi đóng
    rating_note   VARCHAR(300),
    due_at        TIMESTAMPTZ NOT NULL,                -- hạn xử lý
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    closed_at     TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_tickets_user ON tickets(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_tickets_status ON tickets(status, due_at);

-- Bảng trao đổi trong phiếu: của khách, GDV, hoặc ghi chú của hệ thống
CREATE TABLE IF NOT EXISTS ticket_messages (
    id         BIGSERIAL PRIMARY KEY,
    ticket_id  BIGINT NOT NULL REFERENCES tickets(id),
    author     VARCHAR(10) NOT NULL,                   -- CUSTOMER | STAFF | SYSTEM
    staff_id   UUID REFERENCES staff(id),
    body       TEXT NOT NULL,
    image      BYTEA,                                  -- ảnh đính kèm (không bắt buộc)
    image_mime VARCHAR(30),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ticket_messages ON ticket_messages(ticket_id, id);

-- GD-12: ghi ai đăng ký khuôn mặt tại quầy
ALTER TABLE face_templates ADD COLUMN IF NOT EXISTS registered_by UUID REFERENCES staff(id);
ALTER TABLE face_templates ADD COLUMN IF NOT EXISTS mime VARCHAR(30);

INSERT INTO permissions (code, name) VALUES
    ('customer.change.request', 'Lập yêu cầu cập nhật thông tin khách (GD-08)'),
    ('customer.change.approve', 'Duyệt cập nhật thông tin khách (KS-06)'),
    ('ticket.handle', 'Xử lý khiếu nại, tra soát (GD-09)'),
    ('customer.face.register', 'Đăng ký khuôn mặt cho khách tại quầy (GD-12)')
ON CONFLICT (code) DO NOTHING;
INSERT INTO role_permissions (role_code, permission_code, enabled, locked) VALUES
    ('TELLER', 'customer.change.request', TRUE, FALSE),
    ('SUPERVISOR', 'customer.change.approve', TRUE, FALSE),
    ('TELLER', 'ticket.handle', TRUE, FALSE),
    ('TELLER', 'customer.face.register', TRUE, FALSE)
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- ============================================================
-- Phần SỔ CÁI KÉP (KS-07) VÀ ĐIỀU CHỈNH SỔ CÁI (KS-05)
-- Mỗi giao dịch trên tài khoản khách sinh 2 dòng bút toán: tài khoản 4211 (tiền gửi của khách, chi tiết theo tài khoản)
-- và tài khoản đối ứng. Sổ cái chỉ ghi thêm: không sửa, không xóa; sai thì ghi bút toán điều chỉnh mới.
-- ============================================================
CREATE TABLE IF NOT EXISTS gl_accounts (
    code       VARCHAR(10) PRIMARY KEY,
    name       VARCHAR(120) NOT NULL,
    name_en    VARCHAR(120) NOT NULL,
    kind       VARCHAR(10) NOT NULL,          -- ASSET | LIABILITY | INCOME | EXPENSE
    adjustable BOOLEAN NOT NULL DEFAULT FALSE -- được chọn làm tài khoản đối ứng khi điều chỉnh
);
INSERT INTO gl_accounts (code, name, name_en, kind, adjustable) VALUES
    ('1011', 'Tiền mặt tại quầy', 'Cash at counter', 'ASSET', FALSE),
    ('1113', 'Thanh toán bù trừ NAPAS', 'NAPAS clearing', 'ASSET', TRUE),
    ('4211', 'Tiền gửi thanh toán của khách hàng', 'Customer current deposits', 'LIABILITY', FALSE),
    ('4599', 'Các khoản chờ thanh toán (treo tra soát)', 'Suspense pending inquiry', 'LIABILITY', TRUE),
    ('5191', 'Thanh toán chuyển tiền nội bộ', 'Internal transfer clearing', 'ASSET', FALSE),
    ('7990', 'Thu nhập khác', 'Other income', 'INCOME', TRUE),
    ('8822', 'Chi phí bồi hoàn sai sót cho khách', 'Customer compensation expense', 'EXPENSE', TRUE)
ON CONFLICT (code) DO NOTHING;

-- Tài khoản đối ứng chỉ định riêng (bút toán điều chỉnh). NULL = theo kênh giao dịch.
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS gl_contra VARCHAR(10);

CREATE TABLE IF NOT EXISTS ledger_entries (
    id          BIGSERIAL PRIMARY KEY,
    entry_no    VARCHAR(24) NOT NULL,          -- số bút toán, 2 dòng cùng số
    posted_at   TIMESTAMPTZ NOT NULL,
    gl_code     VARCHAR(10) NOT NULL REFERENCES gl_accounts(code),
    account_id  UUID REFERENCES accounts(id),  -- chi tiết tài khoản khách (chỉ với 4211)
    debit       NUMERIC(18,0) NOT NULL DEFAULT 0 CHECK (debit >= 0),
    credit      NUMERIC(18,0) NOT NULL DEFAULT 0 CHECK (credit >= 0),
    description VARCHAR(250) NOT NULL,
    source      VARCHAR(10) NOT NULL,          -- OPENING (số dư đầu kỳ) | TXN (giao dịch) | ADJUST (điều chỉnh)
    txn_id      BIGINT                         -- dòng giao dịch sinh ra bút toán
);
CREATE INDEX IF NOT EXISTS idx_ledger_posted ON ledger_entries (posted_at);
CREATE INDEX IF NOT EXISTS idx_ledger_gl ON ledger_entries (gl_code, posted_at);
CREATE INDEX IF NOT EXISTS idx_ledger_account ON ledger_entries (account_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_ledger_txn ON ledger_entries (txn_id, gl_code) WHERE txn_id IS NOT NULL;

-- Tài khoản đối ứng: ghi sẵn trong giao dịch (chuyển trong DAIVI → 5191, điều chỉnh → tài khoản KSV duyệt);
-- không ghi thì theo kênh: quầy → 1011; ngân hàng khác, thẻ, QR → 1113
CREATE OR REPLACE FUNCTION ledger_contra(t transactions) RETURNS VARCHAR LANGUAGE sql IMMUTABLE AS $$
    SELECT COALESCE(t.gl_contra, CASE WHEN t.channel = 'COUNTER' THEN '1011' ELSE '1113' END)
$$;

-- Trigger tự ghi sổ khi có giao dịch mới
CREATE OR REPLACE FUNCTION ledger_post_txn() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE c VARCHAR := ledger_contra(NEW); src VARCHAR := CASE WHEN NEW.channel = 'ADJUST' THEN 'ADJUST' ELSE 'TXN' END;
BEGIN
    INSERT INTO ledger_entries (entry_no, posted_at, gl_code, account_id, debit, credit, description, source, txn_id) VALUES
        ('BT' || NEW.ref, NEW.created_at, '4211', NEW.account_id,
         CASE WHEN NEW.direction = 'DEBIT' THEN NEW.amount ELSE 0 END, CASE WHEN NEW.direction = 'CREDIT' THEN NEW.amount ELSE 0 END,
         left(NEW.description, 250), src, NEW.id),
        ('BT' || NEW.ref, NEW.created_at, c, NULL,
         CASE WHEN NEW.direction = 'CREDIT' THEN NEW.amount ELSE 0 END, CASE WHEN NEW.direction = 'DEBIT' THEN NEW.amount ELSE 0 END,
         left(NEW.description, 250), src, NEW.id)
    ON CONFLICT DO NOTHING;
    RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS trg_ledger_post ON transactions;
CREATE TRIGGER trg_ledger_post AFTER INSERT ON transactions FOR EACH ROW EXECUTE FUNCTION ledger_post_txn();

-- Không cho sửa / xóa sổ cái (chỉ được ghi thêm)
CREATE OR REPLACE FUNCTION ledger_append_only() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'Sổ cái chỉ ghi thêm, không sửa / xóa bút toán (ghi bút toán điều chỉnh mới)'; END $$;
DROP TRIGGER IF EXISTS trg_ledger_lock ON ledger_entries;
CREATE TRIGGER trg_ledger_lock BEFORE UPDATE OR DELETE ON ledger_entries FOR EACH ROW EXECUTE FUNCTION ledger_append_only();

-- Không cho sửa / xóa giao dịch của khách và nhật ký: sai thì ghi giao dịch điều chỉnh mới, không sửa dòng cũ
CREATE OR REPLACE FUNCTION append_only() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'Bảng % chỉ được ghi thêm, không sửa / xóa', TG_TABLE_NAME; END $$;
DROP TRIGGER IF EXISTS trg_transactions_lock ON transactions;
CREATE TRIGGER trg_transactions_lock BEFORE UPDATE OR DELETE ON transactions FOR EACH ROW EXECUTE FUNCTION append_only();
DROP TRIGGER IF EXISTS trg_audit_logs_lock ON audit_logs;
CREATE TRIGGER trg_audit_logs_lock BEFORE UPDATE OR DELETE ON audit_logs FOR EACH ROW EXECUTE FUNCTION append_only();

-- Ghi sổ số dư đầu kỳ (phần số dư không đến từ giao dịch nào) và các giao dịch có trước khi có sổ cái
INSERT INTO ledger_entries (entry_no, posted_at, gl_code, account_id, debit, credit, description, source)
SELECT 'DK' || a.account_no, a.opened_at, g.code, CASE WHEN g.code = '4211' THEN a.id END,
       CASE WHEN g.code = '1011' THEN x.opening ELSE 0 END, CASE WHEN g.code = '4211' THEN x.opening ELSE 0 END,
       'Số dư đầu kỳ ' || a.account_no, 'OPENING'
FROM accounts a
CROSS JOIN LATERAL (SELECT a.balance - COALESCE((SELECT sum(CASE WHEN t.direction = 'CREDIT' THEN t.amount ELSE -t.amount END)
                    FROM transactions t WHERE t.account_id = a.id), 0) AS opening) x
CROSS JOIN (VALUES ('4211'), ('1011')) g(code)
WHERE x.opening > 0 AND NOT EXISTS (SELECT 1 FROM ledger_entries l WHERE l.entry_no = 'DK' || a.account_no);

INSERT INTO ledger_entries (entry_no, posted_at, gl_code, account_id, debit, credit, description, source, txn_id)
SELECT 'BT' || t.ref, t.created_at, s.gl, CASE WHEN s.gl = '4211' THEN t.account_id END,
       CASE WHEN (s.gl = '4211') = (t.direction = 'DEBIT') THEN t.amount ELSE 0 END,
       CASE WHEN (s.gl = '4211') = (t.direction = 'CREDIT') THEN t.amount ELSE 0 END,
       left(t.description, 250), CASE WHEN t.channel = 'ADJUST' THEN 'ADJUST' ELSE 'TXN' END, t.id
FROM transactions t CROSS JOIN LATERAL (VALUES ('4211'), (ledger_contra(t))) s(gl)
WHERE NOT EXISTS (SELECT 1 FROM ledger_entries l WHERE l.txn_id = t.id);

-- Bảng đề xuất điều chỉnh (KS-05, GDV lập), cần 2 KSV khác nhau duyệt
CREATE TABLE IF NOT EXISTS adjustments (
    id            BIGSERIAL PRIMARY KEY,
    code          VARCHAR(12) NOT NULL UNIQUE,      -- DC + 6 số
    account_id    UUID NOT NULL REFERENCES accounts(id),
    direction     VARCHAR(6) NOT NULL,              -- CREDIT (ghi có, hoàn tiền) | DEBIT (ghi nợ, thu hồi)
    amount        NUMERIC(18,0) NOT NULL CHECK (amount > 0),
    contra_gl     VARCHAR(10) NOT NULL REFERENCES gl_accounts(code),
    reason        VARCHAR(500) NOT NULL,
    ticket_id     BIGINT REFERENCES tickets(id),    -- phiếu khiếu nại / tra soát liên quan (GD-09)
    doc_image     BYTEA,
    doc_mime      VARCHAR(30),
    status        VARCHAR(10) NOT NULL DEFAULT 'PENDING', -- PENDING | APPROVED | REJECTED | CANCELLED
    requested_by  UUID NOT NULL REFERENCES staff(id),
    txn_ref       VARCHAR(20),                      -- mã giao dịch khi đã ghi sổ
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    decided_at    TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_adjustments_status ON adjustments (status, created_at);

CREATE TABLE IF NOT EXISTS adjustment_approvals (
    adjustment_id BIGINT NOT NULL REFERENCES adjustments(id),
    staff_id      UUID NOT NULL REFERENCES staff(id),
    decision      VARCHAR(10) NOT NULL,             -- APPROVE | REJECT
    note          VARCHAR(300),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (adjustment_id, staff_id)
);

-- Bảng khóa sổ từng ngày (KS-07, KSV ký bằng PIN)
CREATE TABLE IF NOT EXISTS ledger_closings (
    close_date  DATE PRIMARY KEY,
    closed_by   UUID NOT NULL REFERENCES staff(id),
    balanced    BOOLEAN NOT NULL,
    total_debit NUMERIC(18,0) NOT NULL,
    total_credit NUMERIC(18,0) NOT NULL,
    issues      INT NOT NULL DEFAULT 0,
    note        VARCHAR(300),
    closed_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO permissions (code, name) VALUES
    ('adjustment.request', 'Đề xuất điều chỉnh sổ cái (GD-09 → KS-05)'),
    ('adjustment.approve', 'Duyệt điều chỉnh sổ cái, cần 2 KSV (KS-05)'),
    ('ledger.view', 'Xem sổ cái, đối soát, chốt ngày (KS-07)')
ON CONFLICT (code) DO NOTHING;
INSERT INTO role_permissions (role_code, permission_code, enabled, locked) VALUES
    ('TELLER', 'adjustment.request', TRUE, FALSE),
    ('SUPERVISOR', 'adjustment.approve', TRUE, FALSE),
    ('SUPERVISOR', 'ledger.view', TRUE, FALSE)
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- ============================================================
-- DANH SÁCH NGÂN HÀNG ĐẦY ĐỦ (76 ngân hàng / ví theo VietQR, nguồn: gói npm "vietqr" giấy phép MIT,
-- cùng dữ liệu với api.vietqr.io/v2/banks). Giữ nguyên mã cũ của 15 ngân hàng đã có (người thụ hưởng, lệnh chuyển đang dùng),
-- thêm logo và mã VietQR; ngân hàng mới dùng luôn mã VietQR. sort < 100: ngân hàng phổ biến đứng đầu.
-- ============================================================
ALTER TABLE banks ADD COLUMN IF NOT EXISTS logo VARCHAR(200);
ALTER TABLE banks ADD COLUMN IF NOT EXISTS vietqr_code VARCHAR(20);
UPDATE banks b SET logo = v.logo, vietqr_code = v.code FROM (VALUES
    ('970415', 'https://cdn.vietqr.io/img/ICB.png', 'ICB'),
    ('970436', 'https://cdn.vietqr.io/img/VCB.png', 'VCB'),
    ('970418', 'https://cdn.vietqr.io/img/BIDV.png', 'BIDV'),
    ('970405', 'https://cdn.vietqr.io/img/VBA.png', 'VBA'),
    ('970448', 'https://cdn.vietqr.io/img/OCB.png', 'OCB'),
    ('970422', 'https://cdn.vietqr.io/img/MB.png', 'MB'),
    ('970407', 'https://cdn.vietqr.io/img/TCB.png', 'TCB'),
    ('970416', 'https://cdn.vietqr.io/img/ACB.png', 'ACB'),
    ('970432', 'https://cdn.vietqr.io/img/VPB.png', 'VPB'),
    ('970423', 'https://cdn.vietqr.io/img/TPB.png', 'TPB'),
    ('970403', 'https://cdn.vietqr.io/img/SACOMBANK.png', 'STB'),
    ('970437', 'https://cdn.vietqr.io/img/HDB.png', 'HDB'),
    ('970441', 'https://cdn.vietqr.io/img/VIB.png', 'VIB'),
    ('970443', 'https://cdn.vietqr.io/img/SHB.png', 'SHB')
) v(bin, logo, code) WHERE b.bin = v.bin AND b.logo IS NULL;
-- DAIVI dùng logo chữ D của web (đường dẫn tương đối, app tự ghép địa chỉ web)
UPDATE banks SET logo = '/images/logo-d.png' WHERE code = 'DAIVI' AND logo IS NULL;
INSERT INTO banks (code, bin, short_name, name, sort, logo, vietqr_code) VALUES
    ('VCCB', '970454', 'VietCapitalBank', 'Ngân hàng TMCP Bản Việt', 100, 'https://cdn.vietqr.io/img/VCCB.png', 'VCCB'),
    ('SCB', '970429', 'SCB', 'Ngân hàng TMCP Sài Gòn', 100, 'https://cdn.vietqr.io/img/SCB.png', 'SCB'),
    ('EIB', '970431', 'Eximbank', 'Ngân hàng TMCP Xuất Nhập khẩu Việt Nam', 100, 'https://cdn.vietqr.io/img/EIB.png', 'EIB'),
    ('MSB', '970426', 'MSB', 'Ngân hàng TMCP Hàng Hải', 100, 'https://cdn.vietqr.io/img/MSB.png', 'MSB'),
    ('CAKE', '546034', 'CAKE', 'TMCP Việt Nam Thịnh Vượng - Ngân hàng số CAKE by VPBank', 100, 'https://cdn.vietqr.io/img/CAKE.png', 'CAKE'),
    ('Ubank', '546035', 'Ubank', 'TMCP Việt Nam Thịnh Vượng - Ngân hàng số Ubank by VPBank', 100, 'https://cdn.vietqr.io/img/Ubank.png', 'Ubank'),
    ('TIMO', '963388', 'Timo', 'Ngân hàng số Timo by Ban Viet Bank (Timo by Ban Viet Bank)', 100, 'https://cdn.vietqr.io/img/TIMO.png', 'TIMO'),
    ('VTLMONEY', '971005', 'ViettelMoney', 'Tổng Công ty Dịch vụ số Viettel - Chi nhánh tập đoàn công nghiệp viễn thông Quân Đội', 100, 'https://cdn.vietqr.io/img/VTLMONEY.png', 'VTLMONEY'),
    ('VNPTMONEY', '971011', 'VNPTMoney', 'Trung tâm dịch vụ tài chính số VNPT- Chi nhánh Tổng công ty truyền thông (VNPT Fintech)', 100, 'https://cdn.vietqr.io/img/VNPTMONEY.png', 'VNPTMONEY'),
    ('SGICB', '970400', 'SaigonBank', 'Ngân hàng TMCP Sài Gòn Công Thương', 100, 'https://cdn.vietqr.io/img/SGICB.png', 'SGICB'),
    ('BAB', '970409', 'BacABank', 'Ngân hàng TMCP Bắc Á', 100, 'https://cdn.vietqr.io/img/BAB.png', 'BAB'),
    ('PVDB', '971133', 'PVcomBank Pay', 'Ngân hàng số PVcomBank', 100, 'https://cdn.vietqr.io/img/PVCB%20Pay.png', 'PVDB'),
    ('momo', '971025', 'MoMo', 'CTCP Dịch Vụ Di Động Trực Tuyến', 100, 'https://cdn.vietqr.io/img/momo.png', 'momo'),
    ('PVCB', '970412', 'PVcomBank', 'Ngân hàng TMCP Đại Chúng Việt Nam', 100, 'https://cdn.vietqr.io/img/PVCB.png', 'PVCB'),
    ('MBV', '970414', 'MBV', 'Ngân hàng TNHH MTV Việt Nam Hiện Đại', 100, 'https://cdn.vietqr.io/img/MBV.png', 'MBV'),
    ('NCB', '970419', 'NCB', 'Ngân hàng TMCP Quốc Dân', 100, 'https://cdn.vietqr.io/img/NCB.png', 'NCB'),
    ('SHBVN', '970424', 'ShinhanBank', 'Ngân hàng TNHH MTV Shinhan Việt Nam', 100, 'https://cdn.vietqr.io/img/SHBVN.png', 'SHBVN'),
    ('ABB', '970425', 'ABBANK', 'Ngân hàng TMCP An Bình', 100, 'https://cdn.vietqr.io/img/ABB.png', 'ABB'),
    ('VAB', '970427', 'VietABank', 'Ngân hàng TMCP Việt Á', 100, 'https://cdn.vietqr.io/img/VAB.png', 'VAB'),
    ('NAB', '970428', 'NamABank', 'Ngân hàng TMCP Nam Á', 100, 'https://cdn.vietqr.io/img/NAB.png', 'NAB'),
    ('PGB', '970430', 'PGBank', 'Ngân hàng TMCP Thịnh vượng và Phát triển', 100, 'https://cdn.vietqr.io/img/PGB.png', 'PGB'),
    ('VIETBANK', '970433', 'VietBank', 'Ngân hàng TMCP Việt Nam Thương Tín', 100, 'https://cdn.vietqr.io/img/VIETBANK.png', 'VIETBANK'),
    ('BVB', '970438', 'BaoVietBank', 'Ngân hàng TMCP Bảo Việt', 100, 'https://cdn.vietqr.io/img/BVB.png', 'BVB'),
    ('SEAB', '970440', 'SeABank', 'Ngân hàng TMCP Đông Nam Á', 100, 'https://cdn.vietqr.io/img/SEAB.png', 'SEAB'),
    ('COOPBANK', '970446', 'COOPBANK', 'Ngân hàng Hợp tác xã Việt Nam', 100, 'https://cdn.vietqr.io/img/COOPBANK.png', 'COOPBANK'),
    ('LPB', '970449', 'LPBank', 'Ngân hàng TMCP Lộc Phát Việt Nam', 100, 'https://cdn.vietqr.io/img/LPBANK.png', 'LPB'),
    ('KLB', '970452', 'KienLongBank', 'Ngân hàng TMCP Kiên Long', 100, 'https://cdn.vietqr.io/img/KLB.png', 'KLB'),
    ('KBank', '668888', 'KBank', 'Ngân hàng Đại chúng TNHH Kasikornbank', 100, 'https://cdn.vietqr.io/img/KBank.png', 'KBank'),
    ('KEBHANAHCM', '970466', 'KEBHanaHCM', 'Ngân hàng KEB Hana – Chi nhánh Thành phố Hồ Chí Minh', 100, 'https://cdn.vietqr.io/img/KEBHANAHCM.png', 'KEBHANAHCM'),
    ('KEBHANAHN', '970467', 'KEBHANAHN', 'Ngân hàng KEB Hana – Chi nhánh Hà Nội', 100, 'https://cdn.vietqr.io/img/KEBHANAHN.png', 'KEBHANAHN'),
    ('MAFC', '977777', 'MAFC', 'Công ty Tài chính TNHH MTV Mirae Asset (Việt Nam) ', 100, 'https://cdn.vietqr.io/img/MAFC.png', 'MAFC'),
    ('VBSP', '999888', 'VBSP', 'Ngân hàng Chính sách Xã hội', 100, 'https://cdn.vietqr.io/img/VBSP.png', 'VBSP'),
    ('BNP HN', '963668', 'BNP HN', 'Ngân hàng BNP Paribas – Chi nhánh Hà Nội', 100, 'https://cdn.vietqr.io/img/BNP.png', 'BNP HN'),
    ('BIDC', '555666', 'BIDC', 'Ngân hàng Đầu Tư Và Phát Triển Campuchia - Chi nhánh Hà Nội', 100, 'https://cdn.vietqr.io/img/BIDC.png', 'BIDC'),
    ('BNP HCM', '963666', 'BNP HCM', 'Ngân hàng BNP Paribas – Chi nhánh Thành phố Hồ Chí Minh', 100, 'https://cdn.vietqr.io/img/BNP.png', 'BNP HCM'),
    ('ZALOPAY', '971101', 'ZaloPay', 'Ví điện tử ZaloPay', 100, 'https://cdn.vietqr.io/img/ZALOPAY.png', 'ZALOPAY'),
    ('BOCHK', '963688', 'BOCHK', 'Ngân hàng Bank of China (Hong Kong) Limited – Chi nhánh Hồ Chí Minh', 100, 'https://cdn.vietqr.io/img/BOCHK.png', 'BOCHK'),
    ('BSP', '970465', 'BSP', 'Ngân hàng SinoPac - Chi nhánh Thành phố Hồ Chí Minh', 100, 'https://cdn.vietqr.io/img/BSP.png', 'BSP'),
    ('CUBHCM', '168999', 'CUBHCM', 'Ngân hàng Cathay United Bank – Chi nhánh Hồ Chí Minh', 100, 'https://cdn.vietqr.io/img/CUB.png', 'CUBHCM'),
    ('ESUN', '963686', 'ESUN', 'Ngân hàng Thương mại TNHH E.SUN – Chi nhánh Đồng Nai (ESUNBANK)', 100, 'https://cdn.vietqr.io/img/ESUN.png', 'ESUN'),
    ('ICBC', '963669', 'ICBC', 'Ngân hàng Công thương Trung Quốc – Chi nhánh thành phố Hà Nội', 100, 'https://cdn.vietqr.io/img/ICBC.png', 'ICBC'),
    ('MVAS', '971032', 'MVAS', 'Trung tâm Dịch vụ số Mobifone – Chi nhánh Tổng Công ty viễn thông Mobifone', 100, 'https://cdn.vietqr.io/img/MVAS.png', 'MVAS'),
    ('TNEX', '963326', 'TNEX', 'TNEX by MSB', 100, 'https://cdn.vietqr.io/img/TNEX.png', 'TNEX'),
    ('HSBC', '458761', 'HSBC', 'Ngân hàng TNHH MTV HSBC (Việt Nam)', 100, 'https://cdn.vietqr.io/img/HSBC.png', 'HSBC'),
    ('HLBVN', '970442', 'HongLeong', 'Ngân hàng TNHH MTV Hong Leong Việt Nam', 100, 'https://cdn.vietqr.io/img/HLBVN.png', 'HLBVN'),
    ('IBK - HN', '970455', 'IBKHN', 'Ngân hàng Công nghiệp Hàn Quốc - Chi nhánh Hà Nội', 100, 'https://cdn.vietqr.io/img/IBK.png', 'IBK - HN'),
    ('IBK - HCM', '970456', 'IBKHCM', 'Ngân hàng Công nghiệp Hàn Quốc - Chi nhánh TP. Hồ Chí Minh', 100, 'https://cdn.vietqr.io/img/IBK.png', 'IBK - HCM'),
    ('IVB', '970434', 'IndovinaBank', 'Ngân hàng TNHH Indovina', 100, 'https://cdn.vietqr.io/img/IVB.png', 'IVB'),
    ('Vikki', '970406', 'Vikki', 'Ngân hàng TNHH Một thành viên số Vikki', 100, 'https://cdn.vietqr.io/img/DOB.png', 'Vikki'),
    ('NHB HN', '801011', 'Nonghyup', 'Ngân hàng Nonghyup - Chi nhánh Hà Nội', 100, 'https://cdn.vietqr.io/img/NHB%20HN.png', 'NHB HN'),
    ('DBS', '796500', 'DBSBank', 'DBS Bank Ltd - Chi nhánh Thành phố Hồ Chí Minh', 100, 'https://cdn.vietqr.io/img/DBS.png', 'DBS'),
    ('PBVN', '970439', 'PublicBank', 'Ngân hàng TNHH MTV Public Việt Nam', 100, 'https://cdn.vietqr.io/img/PBVN.png', 'PBVN'),
    ('SCVN', '970410', 'StandardChartered', 'Ngân hàng TNHH MTV Standard Chartered Bank Việt Nam', 100, 'https://cdn.vietqr.io/img/SCVN.png', 'SCVN'),
    ('CITIBANK', '533948', 'Citibank', 'Ngân hàng Citibank, N.A. - Chi nhánh Hà Nội', 100, 'https://cdn.vietqr.io/img/CITIBANK.png', 'CITIBANK'),
    ('CIMB', '422589', 'CIMB', 'Ngân hàng TNHH MTV CIMB Việt Nam', 100, 'https://cdn.vietqr.io/img/CIMB.png', 'CIMB'),
    ('UOB', '970458', 'UnitedOverseas', 'Ngân hàng United Overseas - Chi nhánh TP. Hồ Chí Minh', 100, 'https://cdn.vietqr.io/img/UOB.png', 'UOB'),
    ('CBB', '970444', 'CBBank', 'Ngân hàng Thương mại trách nhiệm hữu hạn một thành viên Ngoại thương Công nghệ số (Vietcombank Neo Limited)', 100, 'https://cdn.vietqr.io/img/VCBNeo.png', 'CBB'),
    ('GPB', '970408', 'GPBank', 'Ngân hàng Thương mại TNHH MTV Dầu Khí Toàn Cầu', 100, 'https://cdn.vietqr.io/img/GPB.png', 'GPB'),
    ('VRB', '970421', 'VRB', 'Ngân hàng Liên doanh Việt - Nga', 100, 'https://cdn.vietqr.io/img/VRB.png', 'VRB'),
    ('WVN', '970457', 'Woori', 'Ngân hàng TNHH MTV Woori Việt Nam', 100, 'https://cdn.vietqr.io/img/WVN.png', 'WVN'),
    ('KBHN', '970462', 'KookminHN', 'Ngân hàng Kookmin - Chi nhánh Hà Nội', 100, 'https://cdn.vietqr.io/img/KB.png', 'KBHN'),
    ('KBHCM', '970463', 'KookminHCM', 'Ngân hàng Kookmin - Chi nhánh Thành phố Hồ Chí Minh', 100, 'https://cdn.vietqr.io/img/KB.png', 'KBHCM')
ON CONFLICT DO NOTHING;

-- NAPAS giả lập: thẻ ATM nội địa ở ngân hàng khác (6 số đầu là BIN ngân hàng) để tra tên chủ thẻ khi chuyển tới số thẻ
CREATE TABLE IF NOT EXISTS napas_cards (
    card_no     VARCHAR(19) PRIMARY KEY,
    bank_code   VARCHAR(20) NOT NULL REFERENCES banks(code),
    holder_name VARCHAR(150) NOT NULL
);
INSERT INTO napas_cards (card_no, bank_code, holder_name) VALUES
    ('9704366800123456', 'VCB', 'NGUYEN THI LAN'),
    ('9704180012345678', 'BIDV', 'LE VAN HUNG'),
    ('9704151234567890', 'CTG', 'HOANG DUC ANH'),
    ('9704050098765432', 'VBA', 'VO THI MAI'),
    ('9704071234567891', 'TCB', 'DANG QUOC BAO'),
    ('9704229876543210', 'MB', 'NGO THANH TUNG'),
    ('9704160011223344', 'ACB', 'TRUONG GIA HUY'),
    ('9704321122334455', 'VPB', 'PHAN VAN KHOA'),
    ('9704031234123412', 'STB', 'HUYNH THI NGOC'),
    ('9704231111222233', 'TPB', 'DINH CONG MINH')
ON CONFLICT DO NOTHING;

-- ============================================================
-- AD-14: LÃI SUẤT VAY, LÃI SUẤT THẺ, BIỂU PHÍ (lưu theo phiên bản, có ngày hiệu lực)
-- Giá trị đang áp dụng = phiên bản mới nhất có effective_from <= hôm nay. Khoản vay / sổ đã mở giữ lãi suất cũ.
-- ============================================================
CREATE TABLE IF NOT EXISTS price_items (
    code       VARCHAR(30) PRIMARY KEY,
    group_code VARCHAR(10) NOT NULL,          -- LOAN (lãi vay) | CARD (thẻ) | FEE (phí)
    name       VARCHAR(150) NOT NULL,
    name_en    VARCHAR(150) NOT NULL,
    unit       VARCHAR(10) NOT NULL,          -- PCT_YEAR (%/năm) | PCT (%) | VND
    min_value  NUMERIC(18,4) NOT NULL DEFAULT 0,
    max_value  NUMERIC(18,4) NOT NULL,
    sort       INT NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS price_versions (
    id             BIGSERIAL PRIMARY KEY,
    item_code      VARCHAR(30) NOT NULL REFERENCES price_items(code),
    value          NUMERIC(18,4) NOT NULL,
    effective_from DATE NOT NULL,
    created_by     VARCHAR(30) NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (item_code, effective_from)
);
INSERT INTO price_items (code, group_code, name, name_en, unit, min_value, max_value, sort) VALUES
    ('LOAN_THE_CHAP',   'LOAN', 'Vay có tài sản thế chấp (nhà đất, ô tô)', 'Secured loan (property, car)', 'PCT_YEAR', 3, 30, 1),
    ('LOAN_CAM_CO_STK', 'LOAN', 'Vay cầm cố sổ tiết kiệm', 'Loan secured by savings book', 'PCT_YEAR', 3, 30, 2),
    ('LOAN_TIN_CHAP',   'LOAN', 'Vay tiêu dùng tín chấp', 'Unsecured consumer loan', 'PCT_YEAR', 5, 40, 3),
    ('LOAN_THAU_CHI',   'LOAN', 'Thấu chi tài khoản', 'Overdraft', 'PCT_YEAR', 5, 40, 4),
    ('CARD_CREDIT_RATE','CARD', 'Lãi suất thẻ tín dụng', 'Credit card interest', 'PCT_YEAR', 10, 40, 1),
    ('CARD_MIN_PAY',    'CARD', 'Tỷ lệ thanh toán tối thiểu thẻ tín dụng', 'Credit card minimum payment', 'PCT', 1, 100, 2),
    ('CARD_LATE_FEE',   'CARD', 'Phí chậm thanh toán thẻ tín dụng (trên số tiền chậm)', 'Late payment fee', 'PCT', 0, 10, 3),
    ('CARD_FX_FEE',     'CARD', 'Phí giao dịch ngoại tệ bằng thẻ', 'Card foreign transaction fee', 'PCT', 0, 5, 4),
    ('CARD_INSTALLMENT','CARD', 'Phí chuyển đổi trả góp', 'Installment conversion fee', 'PCT', 0, 10, 5),
    ('FEE_CARD_DEBIT',  'FEE',  'Phí phát hành thẻ ghi nợ', 'Debit card issuance fee', 'VND', 0, 1000000, 1),
    ('FEE_CARD_CREDIT', 'FEE',  'Phí thường niên thẻ tín dụng', 'Credit card annual fee', 'VND', 0, 5000000, 2),
    ('FEE_CARD_REISSUE','FEE',  'Phí cấp lại thẻ', 'Card reissue fee', 'VND', 0, 1000000, 3),
    ('FEE_TRANSFER',    'FEE',  'Phí chuyển tiền trong nước', 'Domestic transfer fee', 'VND', 0, 100000, 4),
    ('FEE_INTL_PCT',    'FEE',  'Phí chuyển tiền quốc tế (trên số tiền)', 'International transfer fee', 'PCT', 0, 2, 5),
    ('FEE_INTL_MIN',    'FEE',  'Phí chuyển tiền quốc tế tối thiểu', 'International transfer minimum fee', 'VND', 0, 5000000, 6),
    ('FEE_SWIFT',       'FEE',  'Phí điện SWIFT', 'SWIFT message fee', 'VND', 0, 2000000, 7),
    ('FEE_ATM_ABROAD',  'FEE',  'Phí rút tiền ATM nước ngoài', 'ATM withdrawal abroad', 'VND', 0, 500000, 8),
    ('FEE_LOAN_PREPAY', 'FEE',  'Phí trả nợ vay trước hạn (trên số tiền trả trước)', 'Loan prepayment fee', 'PCT', 0, 5, 9)
ON CONFLICT (code) DO NOTHING;
INSERT INTO price_versions (item_code, value, effective_from, created_by)
SELECT v.code, v.val, DATE '2026-01-01', 'system' FROM (VALUES
    ('LOAN_THE_CHAP', 9.5), ('LOAN_CAM_CO_STK', 7.5), ('LOAN_TIN_CHAP', 14.0), ('LOAN_THAU_CHI', 13.0),
    ('CARD_CREDIT_RATE', 28.0), ('CARD_MIN_PAY', 5), ('CARD_LATE_FEE', 4), ('CARD_FX_FEE', 2.5), ('CARD_INSTALLMENT', 1.5),
    ('FEE_CARD_DEBIT', 50000), ('FEE_CARD_CREDIT', 299000), ('FEE_CARD_REISSUE', 50000), ('FEE_TRANSFER', 0),
    ('FEE_INTL_PCT', 0.2), ('FEE_INTL_MIN', 200000), ('FEE_SWIFT', 150000), ('FEE_ATM_ABROAD', 100000), ('FEE_LOAN_PREPAY', 2)
) v(code, val) WHERE NOT EXISTS (SELECT 1 FROM price_versions p WHERE p.item_code = v.code);

-- ============================================================
-- AD-15: ƯU ĐÃI VÀ ĐIỂM THƯỞNG (DAIVI Rewards, không có hạng thành viên)
-- ============================================================
CREATE TABLE IF NOT EXISTS offers (
    id          BIGSERIAL PRIMARY KEY,
    title       VARCHAR(120) NOT NULL,
    description VARCHAR(1000) NOT NULL,
    conditions  VARCHAR(1000),
    partner     VARCHAR(100),
    from_date   DATE NOT NULL,
    to_date     DATE NOT NULL,
    status      VARCHAR(10) NOT NULL DEFAULT 'ACTIVE',  -- ACTIVE | STOPPED
    created_by  UUID REFERENCES staff(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ
);
CREATE TABLE IF NOT EXISTS point_rules (
    code       VARCHAR(20) PRIMARY KEY,               -- OPEN_ACCOUNT | SAVING_AVG | SERVICE_FEE | CARD_SPEND
    name       VARCHAR(150) NOT NULL,
    name_en    VARCHAR(150) NOT NULL,
    points     INT NOT NULL,                          -- số điểm được cộng
    per_amount NUMERIC(18,0) NOT NULL DEFAULT 0,      -- cho mỗi bao nhiêu đồng (0 = cộng một lần)
    enabled    BOOLEAN NOT NULL DEFAULT TRUE,
    sort       INT NOT NULL DEFAULT 0
);
INSERT INTO point_rules (code, name, name_en, points, per_amount, sort) VALUES
    ('OPEN_ACCOUNT', 'Mở tài khoản thành công', 'Account opened', 500, 0, 1),
    ('SAVING_AVG', 'Số dư tiết kiệm bình quân tháng', 'Average monthly savings balance', 1, 1000000, 2),
    ('SERVICE_FEE', 'Phí dịch vụ đã trả', 'Service fees paid', 1, 10000, 3),
    ('CARD_SPEND', 'Chi tiêu bằng thẻ', 'Card spending', 1, 20000, 4)
ON CONFLICT (code) DO NOTHING;
CREATE TABLE IF NOT EXISTS reward_items (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(120) NOT NULL,
    points     INT NOT NULL CHECK (points > 0),
    stock      INT NOT NULL DEFAULT 0 CHECK (stock >= 0),
    status     VARCHAR(10) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE | STOPPED
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO reward_items (name, points, stock)
SELECT * FROM (VALUES ('Voucher di chuyển 50.000 ₫', 500, 200), ('Thẻ quà tặng cà phê 100.000 ₫', 1000, 100), ('Giảm 50% phí thường niên thẻ tín dụng', 2000, 50)) v(n, p, s)
WHERE NOT EXISTS (SELECT 1 FROM reward_items);
INSERT INTO offers (title, description, conditions, partner, from_date, to_date)
SELECT * FROM (VALUES
    ('Hoàn 10% khi thanh toán ăn uống bằng thẻ DAIVI', 'Hoàn tối đa 50.000 ₫ mỗi tháng khi thanh toán ăn uống bằng thẻ ghi nợ hoặc thẻ tín dụng DAIVI.', 'Giao dịch từ 100.000 ₫. Mỗi khách tối đa 5 lần mỗi tháng.', NULL, DATE '2026-11-01', DATE '2026-12-31'),
    ('Cộng 0,3%/năm khi gửi tiết kiệm online kỳ hạn 12 tháng', 'Áp dụng cho sổ mở mới trên web / app DAIVI.', 'Số tiền gửi từ 50.000.000 ₫.', NULL, DATE '2026-11-15', DATE '2027-01-31')
) v(t, d, c, p, f, e) WHERE NOT EXISTS (SELECT 1 FROM offers);
INSERT INTO system_configs (key, value) VALUES ('points_expiry_months', 12) ON CONFLICT (key) DO NOTHING;

-- ============================================================
-- ĐỢT 3: SẢN PHẨM TẠI QUẦY (GD-13 tiết kiệm, vay; GD-14 thẻ; GD-15 đóng tài khoản; KS-13 chuyển tiền quốc tế)
-- GDV lập khi khách có mặt tại quầy (đã đối chiếu CCCD gốc); vay, thẻ tín dụng, đóng TK, chuyển quốc tế cần KSV duyệt bằng PIN.
-- ============================================================
INSERT INTO gl_accounts (code, name, name_en, kind, adjustable) VALUES
    ('1311', 'Tiền gửi tại ngân hàng nước ngoài (Nostro)', 'Nostro accounts', 'ASSET', FALSE),
    ('2111', 'Cho vay khách hàng', 'Customer loans', 'ASSET', FALSE),
    ('4232', 'Tiền gửi tiết kiệm có kỳ hạn', 'Term savings deposits', 'LIABILITY', FALSE),
    ('7110', 'Thu phí dịch vụ', 'Service fee income', 'INCOME', FALSE),
    ('8010', 'Chi trả lãi tiền gửi', 'Deposit interest expense', 'EXPENSE', FALSE),
    ('7020', 'Thu lãi cho vay', 'Loan interest income', 'INCOME', FALSE)
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS counter_requests (
    id            BIGSERIAL PRIMARY KEY,
    code          VARCHAR(12) NOT NULL UNIQUE,      -- VY (vay) / TH (thẻ) / DT (đóng TK) / QT (quốc tế) + 6 số
    kind          VARCHAR(10) NOT NULL,             -- LOAN | CARD | CLOSE | INTL
    user_id       UUID NOT NULL REFERENCES users(id),
    account_id    UUID NOT NULL REFERENCES accounts(id),
    payload       JSONB NOT NULL,                   -- nội dung hồ sơ theo loại
    doc_image     BYTEA,
    doc_mime      VARCHAR(30),
    status        VARCHAR(10) NOT NULL DEFAULT 'PENDING', -- PENDING | APPROVED | REJECTED | CANCELLED
    requested_by  UUID NOT NULL REFERENCES staff(id),
    decided_by    UUID REFERENCES staff(id),
    decision_note VARCHAR(300),
    result        JSONB,                            -- kết quả khi duyệt (mã khoản vay, thẻ, điện SWIFT…)
    delivered_by  UUID REFERENCES staff(id),        -- thẻ: GDV bàn giao tại quầy
    delivered_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    decided_at    TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_counter_requests ON counter_requests (kind, status, created_at);

CREATE TABLE IF NOT EXISTS savings_deposits (
    id            BIGSERIAL PRIMARY KEY,
    code          VARCHAR(14) NOT NULL UNIQUE,      -- STK + số
    user_id       UUID NOT NULL REFERENCES users(id),
    account_id    UUID NOT NULL REFERENCES accounts(id),
    principal     NUMERIC(18,0) NOT NULL CHECK (principal > 0),
    term_months   INT NOT NULL,
    rate          NUMERIC(6,2) NOT NULL,            -- giữ lãi suất lúc mở
    instruction   VARCHAR(20) NOT NULL,             -- ROLL_PRINCIPAL (tái tục gốc) | ROLL_ALL (tái tục gốc + lãi) | PAYOUT (tất toán về TK)
    channel       VARCHAR(10) NOT NULL,             -- COUNTER | ONLINE
    status        VARCHAR(10) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE | PLEDGED (đang cầm cố) | CLOSED
    opened_by     UUID REFERENCES staff(id),
    opened_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    maturity_date DATE NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_savings_user ON savings_deposits (user_id);

CREATE TABLE IF NOT EXISTS loans (
    id           BIGSERIAL PRIMARY KEY,
    code         VARCHAR(14) NOT NULL UNIQUE,       -- HD + số hợp đồng
    request_id   BIGINT REFERENCES counter_requests(id),
    user_id      UUID NOT NULL REFERENCES users(id),
    account_id   UUID NOT NULL REFERENCES accounts(id),
    product      VARCHAR(20) NOT NULL,              -- LOAN_THE_CHAP | LOAN_CAM_CO_STK
    principal    NUMERIC(18,0) NOT NULL,
    outstanding  NUMERIC(18,0) NOT NULL,
    rate         NUMERIC(6,2) NOT NULL,             -- giữ lãi suất lúc giải ngân
    term_months  INT NOT NULL,
    collateral   JSONB NOT NULL,
    status       VARCHAR(10) NOT NULL DEFAULT 'ACTIVE', -- ACTIVE | CLOSED
    disbursed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS loan_schedules (
    loan_id   BIGINT NOT NULL REFERENCES loans(id),
    period    INT NOT NULL,
    due_date  DATE NOT NULL,
    principal NUMERIC(18,0) NOT NULL,
    interest  NUMERIC(18,0) NOT NULL,
    paid      BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (loan_id, period)
);
ALTER TABLE cards ADD COLUMN IF NOT EXISTS request_id BIGINT REFERENCES counter_requests(id);
ALTER TABLE cards ADD COLUMN IF NOT EXISTS replaced_by UUID REFERENCES cards(id);
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS closed_at TIMESTAMPTZ;

INSERT INTO permissions (code, name) VALUES
    ('counter.product', 'Lập hồ sơ tại quầy: tiết kiệm, vay, thẻ, đóng TK, chuyển quốc tế (GD-13, GD-14, GD-15)'),
    ('product.approve', 'Duyệt vay, thẻ tín dụng, đóng tài khoản (KS-06)'),
    ('intl.approve', 'Duyệt chuyển tiền quốc tế (KS-13)'),
    ('rewards.manage', 'Quản lý ưu đãi và điểm thưởng (AD-15)')
ON CONFLICT (code) DO NOTHING;
INSERT INTO role_permissions (role_code, permission_code, enabled, locked) VALUES
    ('TELLER', 'counter.product', TRUE, FALSE),
    ('SUPERVISOR', 'product.approve', TRUE, FALSE),
    ('SUPERVISOR', 'intl.approve', TRUE, FALSE),
    ('ADMIN', 'rewards.manage', TRUE, TRUE)
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- ============================================================
-- U-08 QUÊN MẬT KHẨU (không cần đăng nhập): tên đăng nhập / SĐT + CCCD + captcha → OTP → đặt mật khẩu mới
-- ============================================================
CREATE TABLE IF NOT EXISTS password_resets (
    id         BIGSERIAL PRIMARY KEY,
    token_hash TEXT NOT NULL UNIQUE,
    user_id    UUID NOT NULL REFERENCES users(id),
    stage      VARCHAR(10) NOT NULL DEFAULT 'OTP',   -- OTP → VERIFIED → DONE
    channel    VARCHAR(10) NOT NULL,                  -- WEB | APP
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ============================================================
-- U-11 ĐĂNG NHẬP SINH TRẮC HỌC (app): mỗi điện thoại đã gắn giữ một cặp khóa Ed25519 trong bộ nhớ an toàn;
-- vân tay / Face ID mở khóa riêng để ký chuỗi thử thách do máy chủ cấp. Máy chủ chỉ lưu khóa công khai.
-- ============================================================
CREATE TABLE IF NOT EXISTS biometric_keys (
    id           BIGSERIAL PRIMARY KEY,
    user_id      UUID NOT NULL REFERENCES users(id),
    device_id    UUID NOT NULL REFERENCES devices(id),
    public_key   TEXT NOT NULL,                       -- Ed25519, base64
    active       BOOLEAN NOT NULL DEFAULT TRUE,
    enabled_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at TIMESTAMPTZ,
    disabled_at  TIMESTAMPTZ,
    disabled_reason VARCHAR(20)                       -- USER | PASSWORD_CHANGED | UNUSED_30D | DEVICE_REVOKED
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_biometric_device ON biometric_keys (device_id) WHERE active;
CREATE TABLE IF NOT EXISTS biometric_challenges (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_key VARCHAR(100) NOT NULL,
    nonce      TEXT NOT NULL,
    used       BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMPTZ NOT NULL
);

-- ============================================================
-- ĐỢT 30/11/2026: sửa theo bản chốt 28–30/11 (Danh sách Function 30/11)
-- Em viết thêm ở cuối file và chỉ dùng IF NOT EXISTS / ON CONFLICT, nên chạy lại trên CSDL cũ vẫn được.
-- ============================================================

-- Cấu hình: mật khẩu tạm cố định 24 giờ nên bỏ ô chỉnh; bỏ quy tắc giữ 24 giờ cho người nhận mới (thay bằng chấm điểm KS-08)
DELETE FROM system_configs WHERE key IN ('temp_password_hours', 'transfer_hold_from');
-- Hạn mức chung mới (AD-09): 500 triệu mỗi lần, 1,5 tỷ mỗi ngày. Chỉ đổi khi CSDL còn giữ số mặc định cũ
UPDATE system_configs SET value = 1500000000, updated_at = now() WHERE key = 'transfer_max_per_day' AND value = 1000000000;

-- Điểm rủi ro (KS-08, AD-09). Mỗi dấu hiệu cộng một số điểm; tổng 40–69 thì bắt quét khuôn mặt, từ 70 thì tạm giữ chờ KSV
INSERT INTO system_configs (key, value) VALUES
    ('risk_ip_new', 20),          -- IP chưa từng thấy của khách
    ('risk_ip_foreign', 20),      -- IP nước ngoài hoặc VPN / proxy (U-48)
    ('risk_device_new', 25),      -- thiết bị mới gắn chưa tới 24 giờ
    ('risk_gps_far', 15),         -- vị trí GPS (app gửi lên) cách lần trước trên 100 km
    ('risk_amount_big', 20),      -- số tiền từ 5 lần trung bình 30 ngày
    ('risk_night', 10),           -- giao dịch từ 0h đến 5h
    ('risk_payee_new', 10),       -- người nhận mới
    ('risk_login_fail', 10),      -- đăng nhập sai từ 3 lần trong 24 giờ
    ('risk_face_fail', 15),       -- khuôn mặt sai từ 2 lần trong 24 giờ
    ('risk_warn_from', 40),       -- từ mức này: cảnh báo + bắt quét khuôn mặt
    ('risk_hold_from', 70)        -- từ mức này: tạm giữ, chờ Kiểm soát viên
ON CONFLICT (key) DO NOTHING;

-- PIN khách đổi sang 6 số (U-10). PIN cũ đặt trước đợt này là 4 số nên em đánh dấu FALSE để bắt khách đặt lại.
-- Thêm cột với mặc định FALSE (dòng cũ thành FALSE), rồi đổi mặc định sang TRUE cho PIN mới
ALTER TABLE pins ADD COLUMN IF NOT EXISTS six_digits BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE pins ALTER COLUMN six_digits SET DEFAULT TRUE;

-- Bảng risk_scores: mỗi lần chấm điểm (đăng nhập hoặc giao dịch) lưu một dòng để KSV xem lại
CREATE TABLE IF NOT EXISTS risk_scores (
    id              BIGSERIAL PRIMARY KEY,
    user_id         UUID NOT NULL REFERENCES users(id),
    event           VARCHAR(12) NOT NULL,            -- LOGIN | TRANSFER
    transaction_ref VARCHAR(20),                     -- mã lệnh chuyển tiền (nếu là giao dịch)
    score           INT NOT NULL,
    action          VARCHAR(8) NOT NULL,             -- PASS | FACE | HOLD
    reasons         JSONB NOT NULL DEFAULT '[]',     -- [{code, label, points}]
    ip              VARCHAR(45),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_risk_scores_user ON risk_scores (user_id, created_at DESC);

-- Bảng transfer_holds: lệnh bị tạm giữ chờ KSV (thay cho kiểu giữ 24 giờ tự chạy)
CREATE TABLE IF NOT EXISTS transfer_holds (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transfer_id    UUID NOT NULL UNIQUE REFERENCES transfers(id),
    risk_score_id  BIGINT REFERENCES risk_scores(id),
    status         VARCHAR(12) NOT NULL DEFAULT 'PENDING',  -- PENDING | RELEASED | CANCELLED
    customer_reply VARCHAR(8),                              -- ME (đúng là tôi) | NOT_ME (không phải tôi)
    replied_at     TIMESTAMPTZ,
    decided_by     UUID REFERENCES staff(id),
    note           VARCHAR(300),
    decided_at     TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transfer_holds_status ON transfer_holds (status, created_at);

-- Bảng suspicious_accounts: tài khoản nhận nghi ngờ (giả lập danh sách SIMO của NHNN). Chuyển tới đây là tạm giữ ngay
CREATE TABLE IF NOT EXISTS suspicious_accounts (
    id         BIGSERIAL PRIMARY KEY,
    account_no VARCHAR(20) NOT NULL,
    bank_code  VARCHAR(20) NOT NULL,
    source     VARCHAR(20) NOT NULL DEFAULT 'SIMO',
    reason     VARCHAR(200),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (account_no, bank_code)
);
-- 2 tài khoản mẫu ở ngân hàng khác (thêm vào danh sách tra tên để demo được) rồi đưa vào danh sách nghi ngờ
INSERT INTO napas_accounts (bank_code, account_no, holder_name) VALUES
    ('VCB', '0999000111', 'NGUYEN VAN LUA'),
    ('TCB', '1999000222', 'TRAN THI MUON')
ON CONFLICT DO NOTHING;
INSERT INTO suspicious_accounts (account_no, bank_code, reason) VALUES
    ('0999000111', 'VCB', 'Bị báo lừa đảo nhiều lần (dữ liệu mẫu)'),
    ('1999000222', 'TCB', 'Tài khoản thuê mượn (dữ liệu mẫu)')
ON CONFLICT DO NOTHING;

-- Bảng watchlist: danh sách cảnh báo phòng chống rửa tiền (GD-05, giả lập). Trùng số CCCD thì cờ đỏ
CREATE TABLE IF NOT EXISTS watchlist (
    id         BIGSERIAL PRIMARY KEY,
    id_number  VARCHAR(12) NOT NULL UNIQUE,
    full_name  VARCHAR(150) NOT NULL,
    list_name  VARCHAR(50) NOT NULL DEFAULT 'PCRT',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO watchlist (id_number, full_name, list_name) VALUES
    ('079099000666', 'NGUYEN VAN CANH BAO', 'PCRT (dữ liệu mẫu)')
ON CONFLICT DO NOTHING;

-- Tạm giữ tiền khi lệnh bị giữ (U-20, KS-08): trừ tiền khách ngay, để ở tài khoản 4590; KSV giải phóng thì chuyển đi, hủy thì hoàn lại
INSERT INTO gl_accounts (code, name, name_en, kind, adjustable) VALUES
    ('4590', 'Tiền tạm giữ chờ kiểm tra rủi ro', 'Funds held for risk review', 'LIABILITY', FALSE)
ON CONFLICT (code) DO NOTHING;
ALTER TABLE transfers ADD COLUMN IF NOT EXISTS funds_held BOOLEAN NOT NULL DEFAULT FALSE;
-- Vị trí GPS app gửi lên khi chuyển tiền (web không có) để chấm dấu hiệu "cách xa lần trước trên 100 km"
ALTER TABLE risk_scores ADD COLUMN IF NOT EXISTS lat DOUBLE PRECISION;
ALTER TABLE risk_scores ADD COLUMN IF NOT EXISTS lng DOUBLE PRECISION;

-- Quyền mới (đợt 30/11): KSV giải phóng / hủy lệnh tạm giữ (KS-08)
INSERT INTO permissions (code, name) VALUES ('hold.decide', 'Giải phóng / hủy lệnh chuyển tiền tạm giữ (KS-08)') ON CONFLICT (code) DO NOTHING;
INSERT INTO role_permissions (role_code, permission_code, enabled, locked) VALUES ('SUPERVISOR', 'hold.decide', TRUE, FALSE)
ON CONFLICT DO NOTHING;

-- AD-11 (chốt 28/11): Admin buộc đăng xuất phải ghi lý do, nhân viên bị đăng xuất thấy lý do này.
-- AD-08: đổi quyền của vai trò thì đóng phiên của nhân viên vai trò đó (ended_reason = 'ROLE_CHANGED').
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS end_note VARCHAR(250);

-- KS-12 / GD-11 (chốt 28/11): PIN nhân viên sai 5 lần thì khóa, Admin đặt lại ở AD-07
ALTER TABLE staff ADD COLUMN IF NOT EXISTS pin_failed INT NOT NULL DEFAULT 0;
ALTER TABLE staff ADD COLUMN IF NOT EXISTS pin_locked BOOLEAN NOT NULL DEFAULT FALSE;

-- AD-13 (chốt 28/11): tỷ giá trung tâm nhập được nhiều lần trong ngày, mỗi lần lưu là một bản (version) có số thứ tự và giờ.
-- Bảng fx_central_rates vẫn giữ bản cuối của mỗi ngày (biểu đồ 7 ngày lấy lần cập nhật cuối của mỗi ngày).
CREATE TABLE IF NOT EXISTS fx_central_versions (
    id          BIGSERIAL PRIMARY KEY,
    currency    CHAR(3) NOT NULL,
    rate_date   DATE NOT NULL,
    version_no  INT NOT NULL,               -- lần thứ mấy trong ngày (1, 2, 3...)
    central     NUMERIC(14,4) NOT NULL CHECK (central > 0),
    entered_by  VARCHAR(30) NOT NULL,
    entered_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (currency, rate_date, version_no)
);
-- dữ liệu cũ: mỗi ngày đã có coi như lần 1
INSERT INTO fx_central_versions (currency, rate_date, version_no, central, entered_by, entered_at)
SELECT currency, rate_date, 1, central, entered_by, entered_at FROM fx_central_rates
ON CONFLICT DO NOTHING;

-- AD-14 (chốt 28/11):
--   + Lãi tham chiếu và biên độ thả nổi (vay thế chấp: nhà cố định 24 tháng, ô tô 12 tháng, sau đó 6 tháng tính lại = tham chiếu + biên độ)
--   + Biên cộng thêm khi gửi tiết kiệm online
--   + Phí đóng tài khoản 20.000 ₫ (GD-15), phí chuyển tiền quốc tế theo ACB (KS-13): du học 0,20%, mục đích khác 0,25%,
--     tối thiểu 8 USD, điện SWIFT 8 USD, chọn phí OUR thêm 25 USD
INSERT INTO price_items (code, group_code, name, name_en, unit, min_value, max_value, sort) VALUES
    ('LOAN_REF_RATE',      'REF',  'Lãi suất tham chiếu', 'Reference rate', 'PCT_YEAR', 3, 15, 1),
    ('LOAN_MARGIN',        'REF',  'Biên độ thả nổi (cộng vào lãi tham chiếu)', 'Floating margin', 'PCT_YEAR', 3, 4.5, 2),
    ('SAV_ONLINE_BONUS',   'SAV',  'Lãi cộng thêm khi gửi tiết kiệm online', 'Online savings bonus', 'PCT_YEAR', 0, 1, 1),
    ('FEE_CLOSE_ACC',      'FEE',  'Phí đóng tài khoản thanh toán (mở online thì miễn)', 'Account closing fee (free if opened online)', 'VND', 0, 200000, 10),
    ('FEE_INTL_PCT_OTHER', 'FEE',  'Phí chuyển tiền quốc tế mục đích khác (trên số tiền)', 'International transfer fee, other purposes', 'PCT', 0, 2, 6),
    ('FEE_INTL_OUR',       'FEE',  'Phí thêm khi chọn người chuyển chịu phí nước ngoài (OUR)', 'OUR charge option', 'USD', 0, 100, 8)
ON CONFLICT (code) DO NOTHING;
UPDATE price_items SET name = 'Phí chuyển tiền quốc tế du học (trên số tiền)', name_en = 'International transfer fee, study abroad' WHERE code = 'FEE_INTL_PCT';
UPDATE price_items SET unit = 'USD', max_value = 100, name = 'Phí chuyển tiền quốc tế tối thiểu', name_en = 'International transfer minimum fee' WHERE code = 'FEE_INTL_MIN' AND unit = 'VND';
UPDATE price_items SET unit = 'USD', max_value = 100 WHERE code = 'FEE_SWIFT' AND unit = 'VND';
-- giá trị cũ đang tính bằng đồng thì đổi sang USD (8 USD)
UPDATE price_versions SET value = 8 WHERE item_code IN ('FEE_INTL_MIN', 'FEE_SWIFT') AND value > 100;
INSERT INTO price_versions (item_code, value, effective_from, created_by)
SELECT v.code, v.val, DATE '2026-01-01', 'system' FROM (VALUES
    ('LOAN_REF_RATE', 6.0), ('LOAN_MARGIN', 3.5), ('SAV_ONLINE_BONUS', 0.2), ('FEE_CLOSE_ACC', 20000), ('FEE_INTL_PCT_OTHER', 0.25), ('FEE_INTL_OUR', 25)
) v(code, val) WHERE NOT EXISTS (SELECT 1 FROM price_versions p WHERE p.item_code = v.code);
UPDATE price_versions SET value = 0.20 WHERE item_code = 'FEE_INTL_PCT' AND effective_from = DATE '2026-01-01' AND created_by = 'system';

-- KS-13 (chốt 28/11): ảnh thứ 2 của hồ sơ tại quầy (trợ cấp thân nhân phải có giấy tờ chứng minh quan hệ)
ALTER TABLE counter_requests ADD COLUMN IF NOT EXISTS doc_image2 BYTEA;
ALTER TABLE counter_requests ADD COLUMN IF NOT EXISTS doc_mime2 VARCHAR(30);

-- AD-15 (chốt 28/11): thời hạn điểm cố định 12 tháng, bỏ cấu hình 6–36 tháng
UPDATE system_configs SET value = 12 WHERE key = 'points_expiry_months' AND value <> 12;

-- ============================================================
-- AD-17 (chốt 28/11): QUỸ MỞ CỦA ĐỐI TÁC DAIVI CAPITAL VÀ NAV
-- Quy tắc giao dịch theo quỹ mở kiểu ACBC-AGF: giao dịch thứ 2 – thứ 6, chốt sổ lệnh 14:30 ngày T-1,
-- mua tối thiểu 100.000 ₫, bán tối thiểu 10 chứng chỉ quỹ (CCQ), phí mua 0%,
-- phí bán theo thời gian nắm giữ (dưới 365 ngày 1,5%; 365–730 ngày 0,5%; trên 730 ngày 0%).
-- ============================================================
CREATE TABLE IF NOT EXISTS funds (
    code            VARCHAR(10) PRIMARY KEY,           -- DVBF, DVBAL, DVEF
    name            VARCHAR(120) NOT NULL,
    kind            VARCHAR(10) NOT NULL,              -- BOND (trái phiếu) | BALANCED (cân bằng) | EQUITY (cổ phiếu)
    manager         VARCHAR(80) NOT NULL DEFAULT 'DAIVI Capital',
    rules           JSONB NOT NULL,                    -- quy tắc đang áp dụng
    pending_rules   JSONB,                             -- quy tắc mới đã hẹn ngày
    pending_from    DATE,
    status          VARCHAR(10) NOT NULL DEFAULT 'ACTIVE',
    sort            INT NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS fund_navs (
    fund_code   VARCHAR(10) NOT NULL REFERENCES funds(code),
    nav_date    DATE NOT NULL,                         -- ngày giao dịch T
    nav         NUMERIC(14,2) NOT NULL CHECK (nav > 0), -- giá trị tài sản ròng trên 1 CCQ (đồng)
    entered_by  VARCHAR(30) NOT NULL,
    entered_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    matched     INT NOT NULL DEFAULT 0,                -- số lệnh đã khớp theo NAV này
    PRIMARY KEY (fund_code, nav_date)
);
-- Lệnh mua / bán CCQ của khách (khách đặt ở U-49). Mua thì tạm giữ tiền ngay (Nợ 4211 / Có 4597).
CREATE TABLE IF NOT EXISTS fund_orders (
    id              BIGSERIAL PRIMARY KEY,
    code            VARCHAR(12) NOT NULL UNIQUE,       -- CQ + 6 số
    user_id         UUID NOT NULL REFERENCES users(id),
    account_id      UUID NOT NULL REFERENCES accounts(id),
    fund_code       VARCHAR(10) NOT NULL REFERENCES funds(code),
    side            VARCHAR(4) NOT NULL,               -- BUY | SELL
    amount          BIGINT,                            -- lệnh mua: số tiền
    units           NUMERIC(18,2),                     -- lệnh bán: số CCQ
    trade_date      DATE NOT NULL,                     -- ngày giao dịch T sẽ khớp
    status          VARCHAR(10) NOT NULL DEFAULT 'PENDING', -- PENDING | MATCHED | CANCELLED
    hold_ref        VARCHAR(20),
    nav             NUMERIC(14,2),
    matched_units   NUMERIC(18,2),
    matched_amount  BIGINT,
    fee             BIGINT NOT NULL DEFAULT 0,
    note            VARCHAR(200),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    matched_at      TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_fund_orders_trade ON fund_orders (fund_code, trade_date, status);
-- Lô CCQ khách đang nắm giữ (để tính phí bán theo thời gian nắm giữ, bán theo lô mua trước bán trước)
CREATE TABLE IF NOT EXISTS fund_lots (
    id          BIGSERIAL PRIMARY KEY,
    user_id     UUID NOT NULL REFERENCES users(id),
    fund_code   VARCHAR(10) NOT NULL REFERENCES funds(code),
    units_left  NUMERIC(18,2) NOT NULL,
    buy_date    DATE NOT NULL,
    nav         NUMERIC(14,2) NOT NULL,
    order_id    BIGINT REFERENCES fund_orders(id)
);
CREATE INDEX IF NOT EXISTS idx_fund_lots_user ON fund_lots (user_id, fund_code, buy_date);
INSERT INTO gl_accounts (code, name, name_en, kind, adjustable) VALUES
    ('4597', 'Tiền chờ khớp lệnh mua chứng chỉ quỹ', 'Fund purchase money awaiting matching', 'LIABILITY', FALSE)
ON CONFLICT (code) DO NOTHING;
INSERT INTO funds (code, name, kind, rules, sort) VALUES
    ('DVBF',  'Quỹ Đầu tư Trái phiếu DAIVI Capital', 'BOND', '{}', 1),
    ('DVBAL', 'Quỹ Đầu tư Cân bằng DAIVI Capital', 'BALANCED', '{}', 2),
    ('DVEF',  'Quỹ Đầu tư Cổ phiếu DAIVI Capital', 'EQUITY', '{}', 3)
ON CONFLICT (code) DO NOTHING;
UPDATE funds SET rules = '{"trade_days":[1,2,3,4,5],"cutoff":"14:30","min_buy":100000,"min_sell_units":10,"buy_fee_pct":0,
  "sell_fee":[{"under_days":365,"pct":1.5},{"under_days":730,"pct":0.5},{"under_days":0,"pct":0}],"sip":["WEEKLY","BIWEEKLY","MONTHLY"]}'::jsonb
WHERE rules = '{}'::jsonb;
-- NAV mẫu của 7 ngày giao dịch gần nhất (để có NAV gần nhất mà so lệch 10%)
INSERT INTO fund_navs (fund_code, nav_date, nav, entered_by)
SELECT f.code, d::date, round((CASE f.code WHEN 'DVBF' THEN 12850 WHEN 'DVBAL' THEN 18420 ELSE 24760 END) * (1 + 0.001 * (row_number() OVER (PARTITION BY f.code ORDER BY d)))::numeric, 2), 'system'
FROM funds f, generate_series(current_date - 10, current_date - 1, interval '1 day') d
WHERE extract(isodow FROM d) < 6 AND NOT EXISTS (SELECT 1 FROM fund_navs n WHERE n.fund_code = f.code) -- chỉ tạo NAV mẫu lần đầu
ON CONFLICT DO NOTHING;
INSERT INTO permissions (code, name) VALUES ('fund.manage', 'Quản lý quỹ và NAV (AD-17)') ON CONFLICT (code) DO NOTHING;
INSERT INTO role_permissions (role_code, permission_code, enabled, locked) VALUES ('ADMIN', 'fund.manage', TRUE, TRUE) ON CONFLICT DO NOTHING;

-- GD-01 / GD-11 (chốt 28/11): Giao dịch viên luôn phải nhập OTP khi đăng nhập, bỏ công tắc bật / tắt 2 bước
UPDATE roles SET otp_on_login = TRUE WHERE code = 'TELLER' AND otp_on_login = FALSE;

-- GD-13 / KS-06 / AD-14 (chốt 28/11): lãi thả nổi và cách trả gốc
--   rate_type: FIXED (tín chấp, cầm cố sổ: cố định cả kỳ hạn) | FLOATING (thế chấp: ưu đãi cố định rồi 6 tháng tính lại)
--   fixed_months: số tháng ưu đãi (nhà 24, ô tô 12); margin: biên độ ghi trong hợp đồng (cộng vào lãi tham chiếu)
--   method: EQUAL (gốc đều) | STEP10 / STEP15 / STEP20 (gốc tăng dần 10 / 15 / 20% mỗi năm, giống ACB)
--   next_reset: ngày điều chỉnh lãi kế tiếp; notified_reset: đã báo khách trước 7 ngày cho kỳ điều chỉnh nào
ALTER TABLE loans ADD COLUMN IF NOT EXISTS rate_type VARCHAR(10) NOT NULL DEFAULT 'FIXED';
ALTER TABLE loans ADD COLUMN IF NOT EXISTS fixed_months INT NOT NULL DEFAULT 0;
ALTER TABLE loans ADD COLUMN IF NOT EXISTS margin NUMERIC(5,2);
ALTER TABLE loans ADD COLUMN IF NOT EXISTS method VARCHAR(8) NOT NULL DEFAULT 'EQUAL';
ALTER TABLE loans ADD COLUMN IF NOT EXISTS next_reset DATE;
ALTER TABLE loans ADD COLUMN IF NOT EXISTS notified_reset DATE;
-- GD-13: tất toán sổ tiết kiệm trước hạn hưởng 0,05%/năm (giống ACB)
INSERT INTO rate_settings (key, value, note) VALUES ('savings_early_rate', 0.05, 'Lãi tất toán trước hạn (%/năm)') ON CONFLICT (key) DO NOTHING;

-- KS-07 (chốt 28/11): chốt sổ khi còn lệch thì khoản lệch treo ở 4599 và vào danh sách Chờ đối soát,
-- mang sang các ngày sau cho tới khi xử lý bằng đề xuất điều chỉnh (KS-05)
CREATE TABLE IF NOT EXISTS recon_pending (
    id              BIGSERIAL PRIMARY KEY,
    close_date      DATE NOT NULL REFERENCES ledger_closings(close_date),
    check_code      VARCHAR(20) NOT NULL,             -- DAY_BALANCED | ENTRIES_BALANCED | INTERNAL_ZERO | SUBLEDGER
    amount          NUMERIC(18,0) NOT NULL DEFAULT 0, -- số tiền lệch (treo ở 4599)
    detail          JSONB,                            -- chi tiết (bút toán lệch, số tài khoản lệch...)
    note            VARCHAR(300) NOT NULL,            -- giải trình lúc chốt
    status          VARCHAR(10) NOT NULL DEFAULT 'OPEN', -- OPEN | RESOLVED
    adjustment_code VARCHAR(12),                      -- mã đề xuất điều chỉnh đã xử lý (DCxxxxxx)
    resolved_by     UUID REFERENCES staff(id),
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- KS-03 (chốt 28/11): hồ sơ đang được một KSV mở thì khóa 10 phút, KSV khác thấy "KSV A đang xem" và không xử lý trùng
CREATE TABLE IF NOT EXISTS review_locks (
    kind        VARCHAR(12) NOT NULL,   -- APPLICATION | COUNTER | CHANGE | UNLOCK | ADJUST | HOLD
    ref_id      VARCHAR(40) NOT NULL,
    staff_id    UUID NOT NULL REFERENCES staff(id),
    expires_at  TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (kind, ref_id)
);

-- U-56 / GD-13 / KS-06 (chốt 28/11): phí chọn số tài khoản đẹp theo Biểu phí (AD-14)
INSERT INTO price_items (code, group_code, name, name_en, unit, min_value, max_value, sort) VALUES
    ('FEE_VANITY_34', 'FEE', 'Phí số tài khoản đẹp (3–4 số lặp / tiến)', 'Vanity number fee (3–4 repeating / ascending digits)', 'VND', 0, 10000000, 11),
    ('FEE_VANITY_5',  'FEE', 'Phí số tài khoản đẹp (từ 5 số lặp / tiến, trùng ngày sinh / SĐT)', 'Vanity number fee (5+ digits, birthday / phone)', 'VND', 0, 50000000, 12)
ON CONFLICT (code) DO NOTHING;
INSERT INTO price_versions (item_code, value, effective_from, created_by)
SELECT v.code, v.val, DATE '2026-01-01', 'system' FROM (VALUES ('FEE_VANITY_34', 500000), ('FEE_VANITY_5', 2000000)) v(code, val)
WHERE NOT EXISTS (SELECT 1 FROM price_versions p WHERE p.item_code = v.code);

-- U-05 (chốt 28/11): đăng nhập web trên trình duyệt mới phải được cho phép trên ứng dụng ở điện thoại đã đăng ký
-- (giống ACB SafeKey). Chờ tối đa 2 phút.
CREATE TABLE IF NOT EXISTS login_approvals (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    attempt_id  UUID NOT NULL,
    user_id     UUID NOT NULL REFERENCES users(id),
    browser     VARCHAR(100) NOT NULL,
    ip          VARCHAR(45),
    status      VARCHAR(10) NOT NULL DEFAULT 'PENDING', -- PENDING | ALLOWED | DENIED
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at  TIMESTAMPTZ NOT NULL,
    decided_at  TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_login_approvals_user ON login_approvals (user_id, status);

-- ============================================================
-- Đợt 30/11 - U-12 làm mới token: ghi thêm lúc token được dùng và chủ của token
-- used_at: biết token cũ bị gửi lại sau bao lâu (vài giây thì là 2 tab cùng làm mới, lâu hơn thì nghi bị đánh cắp)
-- user_id: phiên đã bị xóa thì vẫn biết token của khách nào để báo khách
-- ============================================================
ALTER TABLE refresh_tokens ADD COLUMN IF NOT EXISTS used_at TIMESTAMPTZ;
ALTER TABLE refresh_tokens ADD COLUMN IF NOT EXISTS user_id UUID;

-- ============================================================
-- Đợt 30/11 - U-32 khóa khẩn cấp không cần đăng nhập và nút "Không phải tôi" (U-09)
-- source: LOGIN_PAGE (khách nhập SĐT + CCCD ở trang đăng nhập) | NOT_ME (bấm từ thông báo đăng nhập lạ)
-- stage: NEW (chưa gửi OTP) → OTP (đã gửi) → DONE (đã khóa)
-- ============================================================
CREATE TABLE IF NOT EXISTS emergency_locks (
    id         BIGSERIAL PRIMARY KEY,
    token_hash TEXT NOT NULL UNIQUE,
    user_id    UUID NOT NULL REFERENCES users(id),
    source     VARCHAR(20) NOT NULL,
    stage      VARCHAR(10) NOT NULL DEFAULT 'NEW',
    note       VARCHAR(200),             -- tên thiết bị đăng nhập lạ (để trang Không phải tôi hiện cho khách xem)
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Thông báo có thể kèm 1 nút bấm (vd. "Không phải tôi" mở trang khóa khẩn cấp)
ALTER TABLE notifications ADD COLUMN IF NOT EXISTS action_url VARCHAR(300);
ALTER TABLE notifications ADD COLUMN IF NOT EXISTS action_label VARCHAR(50);

-- ============================================================
-- Đợt 30/11 - U-15 tài khoản mặc định: nhận tiền qua QR, trừ phí dịch vụ, nhận số dư khi đóng tài khoản phụ
-- Mỗi khách đúng 1 tài khoản mặc định; khách cũ chưa có thì lấy tài khoản mở sớm nhất
-- ============================================================
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS is_default BOOLEAN NOT NULL DEFAULT FALSE;
UPDATE accounts a SET is_default = TRUE
WHERE a.id = (SELECT b.id FROM accounts b WHERE b.user_id = a.user_id AND b.type = 'PAYMENT' AND b.status = 'ACTIVE' ORDER BY b.opened_at LIMIT 1)
  AND NOT EXISTS (SELECT 1 FROM accounts c WHERE c.user_id = a.user_id AND c.is_default);
CREATE UNIQUE INDEX IF NOT EXISTS uq_accounts_default ON accounts (user_id) WHERE is_default;

-- ============================================================
-- Đợt 30/11 - U-36 tăng hạn mức phải quét khuôn mặt: phiếu xác thực khuôn mặt không gắn với lệnh chuyển tiền.
-- Web hiện QR daivi://face?t=..., app quét (dùng chung màn hình quét của chuyển tiền), khớp thì ghi ok_at.
-- purpose: LIMIT_UP (tăng hạn mức); payload: hạn mức mới khách xin (để không dùng phiếu cho mức khác)
-- ============================================================
CREATE TABLE IF NOT EXISTS face_checks (
    id         BIGSERIAL PRIMARY KEY,
    token_hash TEXT NOT NULL UNIQUE,
    user_id    UUID NOT NULL REFERENCES users(id),
    purpose    VARCHAR(20) NOT NULL,
    payload    JSONB,
    expires_at TIMESTAMPTZ NOT NULL,   -- hạn quét QR (5 phút)
    ok_at      TIMESTAMPTZ,            -- lúc khuôn mặt khớp
    used_at    TIMESTAMPTZ,            -- lúc đã dùng để lưu hạn mức (mỗi phiếu dùng 1 lần)
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ============================================================
-- Đợt 09/12 - Đổi email của tài khoản mẫu từ @daivi.vn (tên miền không thuộc dự án) sang @example.com
-- (tên miền dành cho thử nghiệm, backend không gửi thư tới). Chạy lại nhiều lần không sao: lần sau không còn dòng nào khớp.
-- Email đã đổi sang địa chỉ thật (ví dụ admin) không bị ảnh hưởng.
-- ============================================================
UPDATE staff        SET email = regexp_replace(email, '@daivi\.vn$', '@example.com') WHERE email ILIKE '%@daivi.vn'
    AND NOT EXISTS (SELECT 1 FROM staff s2 WHERE s2.email = regexp_replace(staff.email, '@daivi\.vn$', '@example.com'));
UPDATE profiles     SET email = regexp_replace(email, '@daivi\.vn$', '@example.com') WHERE email ILIKE '%@daivi.vn';
UPDATE applications SET email = regexp_replace(email, '@daivi\.vn$', '@example.com') WHERE email ILIKE '%@daivi.vn';

-- Chốt 10/12: tên quyền hiện trên trang Vai trò không kèm mã chức năng (GD-xx, KS-xx, AD-xx). Chạy lại nhiều lần không sao.
UPDATE permissions SET name = btrim(regexp_replace(name, '\s*\((GD|KS|AD|U)-[^)]*\)', '', 'g'))
    WHERE name ~ '\((GD|KS|AD|U)-';

-- Đổi tên ưu đãi / quà mẫu cũ có tên thương hiệu thật (CSDL đã tạo từ trước vẫn còn dữ liệu cũ)
UPDATE reward_items SET name = 'Voucher di chuyển 50.000 ₫' WHERE name = 'Voucher Grab 50.000 ₫';
UPDATE reward_items SET name = 'Thẻ quà tặng cà phê 100.000 ₫' WHERE name = 'Thẻ quà tặng Highlands 100.000 ₫';
UPDATE offers SET title = 'Hoàn 10% khi thanh toán ăn uống bằng thẻ DAIVI',
    description = 'Hoàn tối đa 50.000 ₫ mỗi tháng khi thanh toán ăn uống bằng thẻ ghi nợ hoặc thẻ tín dụng DAIVI.',
    partner = NULL
    WHERE title = 'Hoàn 10% khi thanh toán Grab bằng thẻ DAIVI';

-- Hạn mức rút tiền ATM mỗi ngày của từng thẻ (chốt 10/12). NULL = chưa đặt, dùng mức tối đa theo hạng thẻ
ALTER TABLE cards ADD COLUMN IF NOT EXISTS atm_limit NUMERIC(18,0);
