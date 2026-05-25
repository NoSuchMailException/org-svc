package handlers

import "example/org-svc/internal/model"

type mockDepartmentService struct{}

func (m *mockDepartmentService) CreateDepartment(name string, parentID *int) (*model.Department, error) {
	return &model.Department{ID: 1, Name: name}, nil
}

func (m *mockDepartmentService) DeleteDepartment(id int, mode string, newParent *int) error {
	return nil
}

func (m *mockDepartmentService) GetDepartment(id int, depth int, includeEmployees bool) (*model.DepartmentTree, error) {
	return &model.DepartmentTree{ID: id, Name: "IT"}, nil
}

func (m *mockDepartmentService) UpdateDepartment(id int, name *string, parentID *int) (*model.Department, error) {
	return &model.Department{ID: id, Name: "Updated"}, nil
}

type mockEmployeeService struct{}

func (m *mockEmployeeService) CreateEmployee(name string, position string, depID int) (*model.Employee, error) {
	return &model.Employee{ID: 10, FullName: name}, nil
}

func (m *mockEmployeeService) DeleteEmployee(id int) error { return nil }
func (m *mockEmployeeService) GetEmployee(id int) (*model.Employee, error) {
	return &model.Employee{ID: id, FullName: "John"}, nil
}
func (m *mockEmployeeService) UpdateEmployee(id int, name, pos *string, depID *int) error {
	return nil
}
