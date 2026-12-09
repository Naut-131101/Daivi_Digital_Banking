package transfer

import (
	"errors"
	"fmt"
	"strings"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Hàm ListHolds (KS-08): danh sách lệnh tạm giữ cho KSV
func (sv *Service) ListHolds(status string) (map[string]any, error) {
	status = strings.ToUpper(status)
	if status == "" {
		status = "PENDING"
	}
	if status != "PENDING" && status != "RELEASED" && status != "CANCELLED" && status != "ALL" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "status không hợp lệ")
	}
	list, err := sv.repo.ListHoldsRepo(status, 100)
	return map[string]any{"items": list, "pending": sv.repo.CountPendingHolds()}, err
}

// Struct HoldDecideInput: KSV giải phóng hoặc hủy lệnh, có ghi chú và PIN
type HoldDecideInput struct {
	Action string `json:"action"` // RELEASE | CANCEL
	Note   string `json:"note"`
	PIN    string `json:"pin"`
}

// Hàm DecideHold (KS-08): KSV giải phóng (chuyển tiền đi) hoặc hủy (hoàn tiền cho khách). Xác nhận bằng PIN
func (sv *Service) DecideHold(user *models.CurrentUser, transferID string, in HoldDecideInput, ip, ua string) (map[string]any, error) {
	note := strings.TrimSpace(in.Note)
	if in.Action != "RELEASE" && in.Action != "CANCEL" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "action phải là RELEASE hoặc CANCEL")
	}
	if len([]rune(note)) > 300 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Ghi chú tối đa 300 ký tự")
	}
	st, err := sv.repo.HoldStatus(transferID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "HOLD_NOT_FOUND", "Không tìm thấy lệnh tạm giữ")
	}
	if err != nil {
		return nil, err
	}
	if st != "PENDING" {
		return nil, utils.NewError(409, "HOLD_DECIDED", "Lệnh này đã được xử lý")
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	t, err := sv.repo.FindTransferAny(transferID)
	if err != nil {
		return nil, err
	}
	if in.Action == "CANCEL" {
		ok, err := sv.repo.RefundHeldTransfer(t.ID, "Kiểm soát viên hủy lệnh tạm giữ", shared.NewRef("RF"), &user.StaffID, note)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, utils.NewError(409, "HOLD_DECIDED", "Lệnh này đã được xử lý")
		}
		sv.notificationRepo.Notify(t.UserID, "SECURITY", "Lệnh chuyển tiền đã bị hủy",
			fmt.Sprintf("Lệnh %s chuyển %s ₫ tới %s không được thực hiện sau khi kiểm tra. Tiền đã hoàn về tài khoản.", t.Ref, shared.MoneyText(t.Amount), t.ToName))
		sv.auditRepo.Audit("HE_THONG", "STAFF", user.StaffID, "RISK_CANCEL", t.Ref, map[string]any{"note": note}, ip, ua)
		return map[string]any{"status": "CANCELLED", "message": "Đã hủy lệnh và hoàn tiền cho khách"}, nil
	}
	if err := sv.execute(t, "HELD", shared.ClientInfo{IP: ip, UA: ua}); err != nil {
		return nil, err
	}
	sv.repo.MarkHoldReleased(t.ID, user.StaffID, note)
	sv.auditRepo.Audit("HE_THONG", "STAFF", user.StaffID, "RISK_RELEASE", t.Ref, map[string]any{"note": note}, ip, ua)
	return map[string]any{"status": "RELEASED", "message": "Đã giải phóng, lệnh đã được chuyển"}, nil
}
