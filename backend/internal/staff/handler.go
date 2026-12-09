package staff

import (
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ nhân viên: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc          *Service
	auditHandler *audit.Handler
}

// Hàm NewHandler: tạo Handler của nghiệp vụ nhân viên
func NewHandler(svc *Service, auditHandler *audit.Handler) *Handler {
	return &Handler{svc: svc, auditHandler: auditHandler}
}

// Hàm OrgLists: danh sách phòng ban, đơn vị cố định. Đường dẫn: GET /api/v1/admin/org
func HandleOrgLists(c *gin.Context) { utils.OK(c, 200, OrgLists()) }

// Hàm StaffCheckPIN: giống trên nhưng cho nhân viên. Đường dẫn: POST /api/v1/auth/settings/pin/check
func (hd *Handler) HandleStaffCheckPIN(c *gin.Context) {
	var in shared.PINCheckInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.StaffCheckPIN(shared.GetCurrentUser(c), in)
		shared.Reply(c, r, err)
	}
}

// Hàm ListStaff: danh sách nhân viên, lọc được theo vai trò. Đường dẫn: GET /api/v1/admin/staff?role=TELLER
func (hd *Handler) HandleListStaff(c *gin.Context) {
	list, err := hd.svc.ListStaff(c.Query("role"))
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, gin.H{"items": list, "total": len(list)})
}

// Hàm GetStaff: xem một nhân viên. Đường dẫn: GET /api/v1/admin/staff/:id
func (hd *Handler) HandleGetStaff(c *gin.Context) {
	staff, err := hd.svc.GetStaff(c.Param("id"))
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, staff)
}

// Hàm CreateStaff: Admin tạo nhân viên mới. Đường dẫn: POST /api/v1/admin/staff
func (hd *Handler) HandleCreateStaff(c *gin.Context) {
	var body CreateStaffInput
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.BadRequest(c, "Dữ liệu gửi lên không đúng định dạng JSON")
		return
	}
	result, err := hd.svc.CreateStaff(body)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	if s, ok := result["staff"].(*models.Staff); ok {
		hd.auditHandler.StaffAudit(c, "STAFF_CREATE", s.Username, map[string]string{"role": s.Role, "full_name": s.FullName})
	}
	utils.OK(c, 201, result)
}
