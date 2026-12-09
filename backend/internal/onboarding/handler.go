package onboarding

import (
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ mở tài khoản trực tuyến: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ mở tài khoản trực tuyến
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Hàm OnboardingStart: bước đầu mở tài khoản (nhập SĐT, email). Đường dẫn: POST /api/v1/onboarding/start
func (hd *Handler) OnboardingStart(c *gin.Context) {
	var in StartInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.StartOnboarding(in, c.ClientIP())
	shared.Reply(c, r, err)
}

// Hàm OnboardingResendOTP: gửi lại OTP mở tài khoản. Đường dẫn: POST /api/v1/onboarding/resend-otp
func (hd *Handler) OnboardingResendOTP(c *gin.Context) {
	var in shared.AppRef
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.ResendOnboardingOTP(in.ApplicationID, in.AppToken)
	shared.Reply(c, r, err)
}

// Hàm OnboardingVerifyOTP: kiểm tra OTP mở tài khoản. Đường dẫn: POST /api/v1/onboarding/verify-otp
func (hd *Handler) OnboardingVerifyOTP(c *gin.Context) {
	var in struct {
		shared.AppRef
		OTP string `json:"otp"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.VerifyOnboardingOTP(in.ApplicationID, in.AppToken, in.OTP)
	shared.Reply(c, r, err)
}

// Hàm OnboardingProgress: xem hồ sơ đang làm tới bước nào. Đường dẫn: POST /api/v1/onboarding/progress
func (hd *Handler) HandleOnboardingProgress(c *gin.Context) {
	var in shared.AppRef
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.OnboardingProgress(in.ApplicationID, in.AppToken)
	shared.Reply(c, r, err)
}

// Hàm OnboardingEkycStart: bắt đầu eKYC, tạo mã QR cho điện thoại quét. Đường dẫn: POST /api/v1/onboarding/ekyc/start
func (hd *Handler) OnboardingEkycStart(c *gin.Context) {
	var in shared.AppRef
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.StartEkyc(in.ApplicationID, in.AppToken)
	shared.Reply(c, r, err)
}

// Hàm OnboardingVneidStart: bắt đầu xác thực bằng VNeID. Đường dẫn: POST /api/v1/onboarding/vneid/start
func (hd *Handler) OnboardingVneidStart(c *gin.Context) {
	var in shared.AppRef
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.StartVneid(in.ApplicationID, in.AppToken)
	shared.Reply(c, r, err)
}

// Hàm OnboardingVneidComplete: lấy thông tin sau khi khách đồng ý trên VNeID. Đường dẫn: POST /api/v1/onboarding/vneid/complete
func (hd *Handler) OnboardingVneidComplete(c *gin.Context) {
	var in shared.AppRef
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.CompleteVneid(in.ApplicationID, in.AppToken)
	shared.Reply(c, r, err)
}

// Hàm OnboardingSubmit: gửi hồ sơ mở tài khoản. Đường dẫn: POST /api/v1/onboarding/submit
func (hd *Handler) OnboardingSubmit(c *gin.Context) {
	var in SubmitInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.SubmitApplication(in, c.ClientIP())
	shared.Reply(c, r, err)
}

// Hàm OnboardingLookup: tra cứu trạng thái hồ sơ. Đường dẫn: POST /api/v1/onboarding/lookup
func (hd *Handler) OnboardingLookup(c *gin.Context) {
	var in LookupInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.LookupApplication(in)
	shared.Reply(c, r, err)
}

// Hàm OnboardingResume: làm tiếp hồ sơ cần bổ sung. Đường dẫn: POST /api/v1/onboarding/resume
func (hd *Handler) OnboardingResume(c *gin.Context) {
	var in LookupInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.ResumeApplication(in)
	shared.Reply(c, r, err)
}

// ===== Phần eKYC trên điện thoại (dùng mã trong QR) =====

// Hàm EkycOpen: điện thoại quét QR xong thì mở phiên eKYC. Đường dẫn: POST /api/v1/ekyc/open
func (hd *Handler) EkycOpen(c *gin.Context) {
	var in struct {
		Token string `json:"token"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.OpenEkyc(in.Token)
	shared.Reply(c, r, err)
}

// Hàm EkycIDCard: nhận ảnh 2 mặt và thông tin CCCD. Đường dẫn: POST /api/v1/ekyc/id-card
func (hd *Handler) EkycIDCard(c *gin.Context) {
	var in IDCardInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.SubmitIDCard(in)
	shared.Reply(c, r, err)
}

// Hàm EkycChip: nhận kết quả đọc chip CCCD. Đường dẫn: POST /api/v1/ekyc/chip
func (hd *Handler) EkycChip(c *gin.Context) {
	var in struct {
		Token        string `json:"token"`
		ChipIDNumber string `json:"chip_id_number"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.SubmitChip(in.Token, in.ChipIDNumber)
	shared.Reply(c, r, err)
}

// Hàm EkycFace: nhận ảnh khuôn mặt để so với ảnh CCCD. Đường dẫn: POST /api/v1/ekyc/face
func (hd *Handler) EkycFace(c *gin.Context) {
	var in struct {
		Token     string `json:"token"`
		FaceImage string `json:"face_image"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.SubmitFace(in.Token, in.FaceImage)
	shared.Reply(c, r, err)
}

// ===== Phần VNeID giả lập (trang mở trên điện thoại) =====

// Hàm VneidSimRequest: trang VNeID giả lập lấy thông tin yêu cầu. Đường dẫn: POST /api/v1/vneid-sim/request
func (hd *Handler) VneidSimRequest(c *gin.Context) {
	var in struct {
		Token string `json:"token"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.VneidRequestInfo(in.Token)
	shared.Reply(c, r, err)
}

// Hàm VneidSimApprove: khách bấm đồng ý trên VNeID giả lập. Đường dẫn: POST /api/v1/vneid-sim/approve
func (hd *Handler) VneidSimApprove(c *gin.Context) {
	var in struct {
		Token string `json:"token"`
		integrations.CitizenData
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.VneidApprove(in.Token, in.CitizenData)
	shared.Reply(c, r, err)
}

// Hàm VneidSimDeny: khách bấm từ chối trên VNeID giả lập. Đường dẫn: POST /api/v1/vneid-sim/deny
func (hd *Handler) VneidSimDeny(c *gin.Context) {
	var in struct {
		Token string `json:"token"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	err := hd.svc.VneidDeny(in.Token)
	shared.Reply(c, gin.H{"status": "DENIED"}, err)
}

// ===== Phần GD-05, KS-04: nhân viên xử lý hồ sơ mở tài khoản =====

// Hàm ListApplications: danh sách hồ sơ theo trạng thái. Đường dẫn: GET /api/v1/ops/applications?status=PENDING_REVIEW
func (hd *Handler) HandleListApplications(c *gin.Context) {
	r, err := hd.svc.ListApplicationsForStaff(c.Query("status"))
	shared.Reply(c, r, err)
}

// Hàm GetApplication: xem chi tiết một hồ sơ. Đường dẫn: GET /api/v1/ops/applications/:id
func (hd *Handler) GetApplication(c *gin.Context) {
	r, err := hd.svc.ApplicationDetail(c.Param("id"))
	// KS-03 (chốt 28/11): KSV mở hồ sơ chờ duyệt thì khóa cho mình; KSV khác mở thấy "đang được ... xem"
	if u := shared.GetCurrentUser(c); err == nil && u.Role == "SUPERVISOR" && r["status"] == "WAITING_APPROVAL" {
		if who, ok := hd.svc.LockForReview(c.Param("id"), u.StaffID); !ok {
			r["locked_by"] = who
		}
	}
	shared.Reply(c, r, err)
}

// Hàm ReviewApplication: giao dịch viên kiểm tra hồ sơ. Đường dẫn: POST /api/v1/ops/applications/:id/review
func (hd *Handler) HandleReviewApplication(c *gin.Context) {
	var in ReviewInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.ReviewApplication(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP())
	shared.Reply(c, r, err)
}

// Hàm DecideApplication: kiểm soát viên duyệt hoặc từ chối hồ sơ. Đường dẫn: POST /api/v1/ops/applications/:id/decide
func (hd *Handler) HandleDecideApplication(c *gin.Context) {
	var in DecideInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.DecideApplication(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP())
	shared.Reply(c, r, err)
}

// Hàm DevLatestQR: lấy mã QR eKYC vừa tạo để test trên máy ảo (chỉ có khi APP_ENV=dev). Đường dẫn: GET /api/v1/dev/ekyc/latest-qr
func HandleDevLatestQR(c *gin.Context) {
	r, err := DevLatestQR()
	shared.Reply(c, r, err)
}

// Hàm OpsOpenAccount: GD-13 mở thêm tài khoản tại quầy. Đường dẫn: POST /api/v1/ops/customers/:id/accounts
func (hd *Handler) OpsOpenAccount(c *gin.Context) {
	var in OpenAccountInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.OpenAccountRequest(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP(), shared.Device(c))
		shared.Created(c, r, err)
	}
}
