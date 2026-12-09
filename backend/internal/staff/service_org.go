package staff

import ()

// ============================================================
// Cơ cấu tổ chức cho hồ sơ nhân viên: phòng ban và đơn vị (hội sở / chi nhánh / phòng giao dịch).
// Trong bảng staff chỉ lưu mã (department, branch), web tự đổi mã ra tên theo ngôn ngữ.
// - Admin thuộc các khối ở Hội sở (Công nghệ thông tin, Ngân hàng số, Vận hành).
// - GDV, KSV thuộc Phòng Dịch vụ khách hàng hoặc Phòng Kế toán giao dịch ở chi nhánh / phòng giao dịch.
// ============================================================

// Struct OrgUnit: một phòng ban hoặc đơn vị (mã, tên và các vai trò được xếp vào)
type OrgUnit struct {
	Code  string   `json:"code"`
	Name  string   `json:"name"`
	Roles []string `json:"roles"` // những vai trò được xếp vào đây
}

var Departments = []OrgUnit{
	{"CNTT", "Khối Công nghệ thông tin", []string{"ADMIN"}},
	{"NHS", "Khối Ngân hàng số", []string{"ADMIN"}},
	{"VH", "Khối Vận hành", []string{"ADMIN"}},
	{"DVKH", "Phòng Dịch vụ khách hàng", []string{"TELLER", "SUPERVISOR"}},
	{"KTGD", "Phòng Kế toán giao dịch", []string{"TELLER", "SUPERVISOR"}},
}

var Branches = []OrgUnit{
	{"HS", "Hội sở (TP.HCM)", []string{"ADMIN"}},
	{"CN_HCM", "Chi nhánh TP.HCM", []string{"TELLER", "SUPERVISOR"}},
	{"CN_HN", "Chi nhánh Hà Nội", []string{"TELLER", "SUPERVISOR"}},
	{"CN_DN", "Chi nhánh Đà Nẵng", []string{"TELLER", "SUPERVISOR"}},
	{"PGD_TANDINH", "PGD Tân Định (CN TP.HCM)", []string{"TELLER", "SUPERVISOR"}},
	{"PGD_CAUGIAY", "PGD Cầu Giấy (CN Hà Nội)", []string{"TELLER", "SUPERVISOR"}},
}

// Hàm orgAllowed: kiểm tra mã có trong danh sách và có hợp với vai trò không
func orgAllowed(list []OrgUnit, code, role string) bool {
	for _, u := range list {
		if u.Code == code {
			for _, r := range u.Roles {
				if r == role {
					return true
				}
			}
		}
	}
	return false
}

// Hàm checkOrg: kiểm tra phòng ban, đơn vị có hợp với vai trò không; để trống thì lấy mặc định theo vai trò
func checkOrg(role, dept, branch string, fe map[string]string) (string, string) {
	if dept == "" {
		dept = map[bool]string{true: "CNTT", false: "DVKH"}[role == "ADMIN"]
	}
	if branch == "" {
		branch = map[bool]string{true: "HS", false: "CN_HCM"}[role == "ADMIN"]
	}
	if !orgAllowed(Departments, dept, role) {
		fe["department"] = "Phòng ban không hợp với vai trò"
	}
	if !orgAllowed(Branches, branch, role) {
		fe["branch"] = "Đơn vị không hợp với vai trò"
	}
	return dept, branch
}

// Hàm OrgLists: danh sách phòng ban và đơn vị cho web
func OrgLists() map[string]any {
	return map[string]any{"departments": Departments, "branches": Branches}
}
