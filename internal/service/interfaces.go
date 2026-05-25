package service

import "example/org-svc/internal/model"

type DepartmentService interface {
	CreateDepartment(string, *int) (*model.Department, error)
	DeleteDepartment(int, string, *int) error
	GetDepartment(int, int, bool) (*model.DepartmentTree, error)
	UpdateDepartment(int, *string, *int) (*model.Department, error)
}

type EmployeeService interface {
	CreateEmployee(string, string, int) (*model.Employee, error)
	DeleteEmployee(int) error
	GetEmployee(int) (*model.Employee, error)
	UpdateEmployee(int, *string, *string, *int) error
}
