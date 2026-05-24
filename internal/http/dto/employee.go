package dto

type CreateEmployeeRequest struct {
	FullName     string `json:"full_name"`
	Position     string `json:"position"`
	DepartmentID int    `json:"department_id"`
}

type UpdateEmployeeRequest struct {
	FullName     *string `json:"full_name"`
	Position     *string `json:"position"`
	DepartmentID *int    `json:"department_id"`
}
