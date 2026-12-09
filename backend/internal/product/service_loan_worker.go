package product

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
)

// File loan_worker.go: điều chỉnh lãi khoản vay thả nổi (AD-14, KS-06, chốt 28/11)
//   - Khoản vay thế chấp hết thời gian ưu đãi thì cứ 6 tháng tính lại lãi = lãi tham chiếu tại kỳ điều chỉnh + biên độ trong hợp đồng
//   - Trước ngày điều chỉnh 7 ngày: báo khách lãi mới và số tiền phải trả kỳ sau
//   - Tới ngày điều chỉnh: đổi lãi, tính lại tiền lãi các kỳ chưa trả (gốc giữ nguyên), hẹn kỳ điều chỉnh sau

// Hàm StartLoanWorker: chạy nền, mỗi giờ kiểm tra một lần
func (sv *Service) StartLoanWorker() {
	go func() {
		for {
			sv.RunLoanResets(shared.DayVN())
			time.Sleep(time.Hour)
		}
	}()
}

// Hàm RunLoanResets: xử lý các khoản vay tới hạn báo / tới ngày điều chỉnh (tách riêng để gọi thử được)
func (sv *Service) RunLoanResets(today time.Time) (notified, reset int) {
	list, err := sv.repo.FloatingLoansDue(today, 7)
	if err != nil {
		log.Println("Lỗi đọc khoản vay thả nổi:", err)
		return
	}
	ref := sv.Price("LOAN_REF_RATE")
	for _, l := range list {
		newRate := math.Round((ref+l.Margin)*100) / 100
		sched, err := sv.repo.UnpaidSchedule(l.ID)
		if err != nil || len(sched) == 0 {
			continue
		}
		// tính lại lãi các kỳ chưa trả: dư nợ đầu kỳ × lãi mới / 12
		out := l.Outstanding
		for i := range sched {
			sched[i].Interest = int64(math.Round(float64(out) * newRate / 100 / 12))
			out -= sched[i].Principal
		}
		if !l.NextReset.After(today) {
			// tới ngày điều chỉnh
			if err := sv.repo.ApplyLoanReset(l.ID, newRate, sched, l.NextReset.AddDate(0, 6, 0)); err == nil {
				sv.notificationRepo.Notify(l.UserID, "BALANCE", "Khoản vay "+l.Code+" đã điều chỉnh lãi suất",
					fmt.Sprintf("Lãi suất mới %.2f%%/năm (lãi tham chiếu %.2f%% + biên độ %.2f%%) áp dụng từ %s. Kỳ tới phải trả %s ₫.",
						newRate, ref, l.Margin, l.NextReset.Format("02/01/2006"), shared.MoneyText(sched[0].Principal+sched[0].Interest)))
				reset++
			}
			continue
		}
		// còn trong 7 ngày trước ngày điều chỉnh: báo trước một lần
		if l.Notified == nil || !l.Notified.Equal(l.NextReset) {
			sv.notificationRepo.Notify(l.UserID, "BALANCE", "Khoản vay "+l.Code+" sắp điều chỉnh lãi suất",
				fmt.Sprintf("Từ %s lãi suất dự kiến %.2f%%/năm (lãi tham chiếu %.2f%% + biên độ %.2f%%, hiện tại %.2f%%). Kỳ sau dự kiến phải trả %s ₫.",
					l.NextReset.Format("02/01/2006"), newRate, ref, l.Margin, l.Rate, shared.MoneyText(sched[0].Principal+sched[0].Interest)))
			sv.repo.MarkResetNotified(l.ID, l.NextReset)
			notified++
		}
	}
	return
}
