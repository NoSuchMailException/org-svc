package repository

import "example/org-svc/internal/model"

type DepartmentRepository interface {
	Create(*model.Department) error
	GetAll() ([]model.Department, error)
	GetByID(int) (*model.Department, error)
	ExistsByName(string, *int, *int) (bool, error)
	GetChildren(int) ([]model.Department, error)
	Delete(int) error
	Update(*model.Department) error
	IsDescendant(int, int) (bool, error)
}

type EmployeeRepository interface {
	Create(*model.Employee) error
	Delete(int) error
	DeleteByDepartmentID(int) error
	GetAll() ([]model.Employee, error)
	GetByDepartmentID(int) ([]model.Employee, error)
	GetByID(int) (*model.Employee, error)
	ReassignEmployees(int, int) error
	Update(*model.Employee) error
}
